//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp111 ·gcasmH111
#define Hp2 ·gcasmH2
#define Hp273 ·gcasmH273
#define Hp294 ·gcasmH294
#define Hp5 ·gcasmH5
#define Hp77 ·gcasmH77
#define Popcnt runtime·x86HasPOPCNT
#define Sse41 runtime·x86HasSSE41
#define Tbnd ·gcasmTrapBounds
#define Tdiv ·gcasmTrapDivZero
#define Tsig ·gcasmTrapIndirectSig
#define Ty0 ·gcasmType0
#define Ty1 ·gcasmType1
#define Ty10 ·gcasmType10
#define Ty11 ·gcasmType11
#define Ty12 ·gcasmType12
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
#define D LEAL
#define E AX
#define F CX
#define G DX
#define H SI
#define I BX
#define J TESTL
#define K CMPL
#define L NO_LOCAL_POINTERS
#define M DI
#define N R10
#define O CALL
#define P R8
#define Q JMP
#define R R11
#define S JNE
#define T ADDL
#define U MOVBLZX
#define V R9
#define W XORL
#define X R12
#define Y BYTE
#define Z JEQ
#define c RET
#define d R13
#define f SP
#define g R15
#define j CMPQ
#define k LONG
#define l MOVSD
#define n ADJSP
#define q ANDL
#define r ADDQ
#define s MOVWLZX
#define t MOVB
#define u SUBL
#define v CMOVLNE
#define w INCL
#define y SHLQ
#define z SHLL
#define AA JLS
#define AB SHRL
#define AC DECL
#define AD JCC
#define AE XCHGL
#define AF JGE
#define AG UCOMISD
#define AH JCS
#define AI BTL
#define AJ TESTB
#define AK MOVW
#define AM ADDSD
#define AN JHI
#define AO MULSD
#define AP MOVBQSX
#define AQ TESTQ
#define AR XORPS
#define AS JLE
#define AT JLT
#define AU JGT
#define AV SETEQ
#define AW LEAQ
#define AY ORL
#define AZ CMOVLGT
#define Aa MOVUPS
#define Ac SETNE
#define Ad CMOVLEQ
#define Af MOVWQSX
#define Ag IMULQ
#define Ah CVTSQ2SD
#define Aj SHRQ
#define Ak DIVSD
#define Al NEGL
#define Am ROLL
#define An CMOVLLT
#define Aq IMULL
#define Ar CVTSL2SD
#define As CMOVLCS
#define At MOVSS
#define Au SARL
#define Av IMUL3L
#define Aw SUBQ
#define Ay XORQ
#define Az CMOVLHI
#define BA SARQ
#define BB CMOVLCC
#define BC CVTTSD2SL
#define BD SUBSD
#define BE CMOVLLS
#define BF SETCS
#define BG SETGT
#define BH CMOVLLE
TEXT ·Fn10081(SB),$120-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+600(SB),H;A(H)(G*1),H;J	F,F;Z	a0;D-1(H),M;K	M,$1;AN	a0;B	·_consts+608(SB),M;U(G)(M*1),G;AI$0,G;AD	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A$24,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;A	E,76a
B	m+0(FP),F
B	32(F),G;D	4(E),H;A	H,92a;B$0,(G)(H*1);A	E,H;B	H,96a;A$8783558,(G)(H*1);D	12(E),H;A	H,88a;B$0,(G)(H*1);D	20(E),H;A	H,84a;A$0,(G)(H*1);B	F,E;A$20,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;A	E,72a
B	m+0(FP),F
B	32(F),G;D	4(E),H;A$5,(G)(H*1);A	E,H;A$8565601,(G)(H*1);B	F,E;A$9413470,I;A$24,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn9952(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	72a,H;D	16(H),M;A$0,(G)(M*1);D	12(H),M;A$0,(G)(M*1);D	8(H),M;A	E,(G)(M*1);A	76a,M;D	8(M),P;A	P,E;Q	a2;a0:K	H,$1;A$0,E;A$-1,F;Az	F,E
A E,r0+16(FP)
c
a1:D	12(V),P;a2:A	P,P;A(P)(G*1),V;J	V,V;S	a1;A	E,80a;A	H,(G)(P*1);B	F,E;A$20,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;A	E,68a
B	m+0(FP),F
B	32(F),G;D	4(E),H;A$12,(G)(H*1);A	E,H;A$8835609,(G)(H*1);B	F,E;A$8835622,I;A$30,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn9952(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	68a,H;D	16(H),M;A$0,(G)(M*1);D	12(H),M;A$0,(G)(M*1);D	8(H),M;A	E,(G)(M*1);A	80a,M;A	M,E;Q	a4;a3:D	12(P),M;a4:A	M,M;A(M)(G*1),P;J	P,P;S	a3;A	H,(G)(M*1);B	F,E;A$20,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;A	E,64a
B	m+0(FP),F
B	32(F),G;D	4(E),H;A$4,(G)(H*1);A	E,H;A$8922776,(G)(H*1);B	F,E;A$8453718,I;A$6,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn9952(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	64a,H;D	16(H),M;A$0,(G)(M*1);D	12(H),M;A$0,(G)(M*1);D	8(H),M;A	E,(G)(M*1);A	80a,M;Q	a6;a5:D	12(P),M;a6:A	M,M;A(M)(G*1),P;J	P,P;S	a5;A	H,(G)(M*1)
A	l1+12(FP),I
w	I;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;A	E,56a;J	E,E;Z	a7
B	m+0(FP),G
B	32(G),H;B	H,104a;A	E,I
A	l0+8(FP),F
A	l1+12(FP),M
B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	56a,G
A	l1+12(FP),H
D(H)(G*1),P;A	P,P;B	104a,V;t$0,(V)(P*1);a7:
B	m+0(FP),E
A$16,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;D	8(E),H;A$1,(G)(H*1);D	4(E),H;A$1,(G)(H*1);A	92a,H;A(H)(G*1),I;J	I,I;Z	a9;A	E,60a;D	4(I),M;A(G)(M*1),M;J	M,M;Z	a8;A	I,M;A(M)(G*1),G;J	G,G;Z	a8;A	I,52a;B	F,E;A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
A	52a,I;a8:B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	60a,E
B	m+0(FP),F
A	92a,H;a9:D	12(E),M
A	l1+12(FP),P
A	P,(G)(M*1);A	E,M;A	56a,P;A	P,(G)(M*1);A	E,(G)(H*1);B	F,E;A$28082012,I;A	76a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn10068(SB)
B	m+0(FP),E
K	40(E),$0;S	ah;A	80(E),F;A	96(E),G;A	F,H;u	G,F;K	F,$65536;AF	aa;O Hp5(SB);Q	ai;aa:B	32(E),F;D-32(H),G;A	G,80(E);A	76a,I;D	16(I),G;A(G)(F*1),G;J	G,G;Z	ab;A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn9997(SB)
B	m+0(FP),E
B	32(E),F;A	76a,I;ab:A	88a,G;A(F)(G*1),G;J	G,G;Z	ac;A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn9997(SB)
B	m+0(FP),E
B	32(E),F;A	76a,I;ac:D	8(I),G;A(G)(F*1),G;J	G,G;Z	ad;A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn9998(SB)
B	m+0(FP),E
B	32(E),F;A	76a,I;ad:A	84a,G;A(F)(G*1),G;J	G,G;Z	ae;B	96a,G;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	76a,I;ae:A	92a,G;A(F)(G*1),G;J	G,G;Z	ag;D	4(G),H;A(F)(H*1),H;J	H,H;Z	af;A	G,H;A(F)(H*1),F;J	F,F;Z	af;A	G,48a;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	48a,G;af:A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	76a,I;ag:B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;T$32,80(F);r	·_consts+600(SB),G;A(G),H;Q	a0;ah:W	E,E
A E,r0+16(FP)
c
ai:Q	ai

TEXT ·Fn10229(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	240(I),H;U(H)(G*1),H;J	H,H;Z	a5;D	232(I),H;A(H)(G*1),M;D	16(M),P;U(P)(G*1),V;K	V,$7;S	a5
B	E,m+0(FP)
A	I,l0+8(FP)
T$8,M;A(G)(M*1),V;A	V,N;A(G)(N*1),R;K	R,$2;AH	a1
A	F,l1+12(FP)
A	H,68a;A	P,64a;A	M,60a;A	V,56a;B	N,72a;A	V,I;B E,(f);A I,8a;O ·gcasmFwdFn13279(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;A	64a,H;A$775,(G)(H*1);A	60a,H;A	E,(G)(H*1);A	56a,H;T$4,H;U(H)(G*1),H;AI$6,H;AD	a0;B	F,E
A	l1+12(FP),F
A	68a,H;Q	a1;a0:B	72a,H;AC(G)(H*1);B	F,E
A	l1+12(FP),F
A	68a,H;a1:A(G)(H*1),H;T$8,H;A(G)(H*1),I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13290(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),H;D	8(E),M;U(M)(H*1),P;K	P,$1;S	a2;A	E,52a;A	M,68a;B	G,E;B E,(f);O ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),H;A	68a,G;A$775,(H)(G*1);A	52a,I;A	I,G;A	E,(H)(G*1);A	I,E;B	F,G;a2:
A	l0+8(FP),M
T$256,M;A	M,68a;r	M,H;C(H),F;A	E,I;B	G,E;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:
c
a4:B	32(G),E;A	68a,F;w(E)(F*1);a5:
c

TEXT ·Fn10349(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,60a;D-32(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(G)(N*1),N;B	·_consts+616(SB),R;A(R)(G*1),R;D-28(H),X;A	R,(G)(X*1);A	P,R;D-12(H),X;A	X,(G)(R*1);D-24(H),R;D-4(H),X;A	X,(G)(R*1);D-20(H),R;D-8(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$8603560,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;Z	a3;B	32(G),H;A	60a,P;D-12(P),V;A(H)(V*1),V;A(V)(H*1),V;T$-8,V;A	V,V;A(V)(H*1),I;J	I,I;S	a0;B	G,E;W	I,I;A$8520852,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a1;Q	a3;a0:D-4(P),M;A(M)(H*1),F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn16099(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;Z	a2;a1:
c
a2:B	32(G),F
A	l1+12(FP),I
T$8,I;K	E,$-1;A$3,E;A$2,H;Ad	H,E;A	E,(F)(I*1);a3:A	60a,E;A	E,80(G)
c

TEXT ·Fn10385(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;D	24(I),G;A	G,52a;A(G)(F*1),G;D	16(I),H;A(H)(F*1),F;NOTL	F;AB$30,F;q$1,F;u	F,G;z$4,G;D	104(G),I;B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;A	E,44a;B	32(F),G;D	48(E),H;B$0,(G)(H*1);D	40(E),H;A	H,48a;B$0,(G)(H*1);D	32(E),H;B$0,(G)(H*1);D	16(E),H;B$0,(G)(H*1);D	8(E),H;B$0,(G)(H*1);A	E,H;B$0,(G)(H*1);D	24(E),H;B$44,(G)(H*1);D	56(E),I;A	I,40a;B	F,E
A	l0+8(FP),F
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13598(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),F;A	44a,G;D	80(G),I;A$0,(F)(I*1);A	52a,I;A(I)(F*1),I;J	I,I;Z	a4
A	l0+8(FP),H
D	19(H),M;U(M)(F*1),M;AI$1,M;AD	a0;D	216(H),M;A(M)(F*1),M;J	M,M;S	a1;a0:D	32(H),M;Q	a2;a1:B	·_consts+136(SB),P;A(P)(F*1),P;T	M,P;A	P,P;A(P)(F*1),M;a2:A	M,M;A(M)(F*1),M;A	I,P;z$4,I;A	H,H;U(H)(F*1),H;D	88(G),V;T	M,I;K	H,$1;S	ab;A	P,H;q$3,P;J	P,P;S	a9;Q	a5;a3:W	E,E
A E,r0+16(FP)
c
a4:B E,(f);O ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),F;A	44a,G;D	4(G),I;A	E,(F)(I*1);A	48a,I;A$0,(F)(I*1);D	32(G),I;A	I,I;B$0,(F)(I*1);D	128(G),I;A$4,(F)(I*1);D	144(G),I;A$4,(F)(I*1);B	·_consts+624(SB),I;r	F,I;C(I),I;D	120(G),H;B	I,(F)(H*1);B	·_consts+632(SB),I;r	F,I;C(I),I;T$136,G;B	I,(F)(G*1);A	40a,E
A E,r0+16(FP)
c
a5:AC	H;q$268435455,H;K	H,$3;AD	a7;Q	a4;a6:T$64,V;A	H,M;a7:D	8(M),H;B(H)(F*1),H;D	8(V),P;B	H,(F)(P*1);A	M,H;B(H)(F*1),H;A	V,P;B	H,(F)(P*1);D	24(M),H;A	H,H;B(H)(F*1),H;D	24(V),P;A	P,P;B	H,(F)(P*1);D	16(M),H;A	H,H;B(H)(F*1),H;D	16(V),P;A	P,P;B	H,(F)(P*1);D	40(M),H;A	H,H;B(H)(F*1),H;D	40(V),P;A	P,P;B	H,(F)(P*1);D	32(M),H;A	H,H;B(H)(F*1),H;D	32(V),P;A	P,P;B	H,(F)(P*1);D	48(M),H;A	H,H;B(H)(F*1),H;D	48(V),P;A	P,P;B	H,(F)(P*1);D	56(M),H;A	H,H;B(H)(F*1),H;D	56(V),P;A	P,P;B	H,(F)(P*1);D	64(M),H;K	H,I;S	a6;Q	a4;a8:AC	P;a9:D	8(M),N;B(N)(F*1),N;D	8(V),R;B	N,(F)(R*1);A	M,N;B(N)(F*1),N;A	V,R;B	N,(F)(R*1);T$16,V;T$16,M;K	P,$1;S	a8;Q	a5;aa:T$16,V;A	H,M;ab:D	4(M),H;A	H,H;A(H)(F*1),H;A	M,P;A(P)(F*1),P;D	8(M),N;A	N,N;A(N)(F*1),N;D	8(V),R;A	R,R;A	N,(F)(R*1);D	4(V),R;A	R,R;A	H,(F)(R*1);A	V,H;A	P,(F)(H*1);J$65280,N;Z	ac;A	P,H;w(F)(H*1);ac:D	12(M),H;A	H,H;A(H)(F*1),H;D	12(V),P;A	P,P;A	H,(F)(P*1);D	16(M),H;K	H,I;S	aa;Q	a4

TEXT ·Fn10396(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-32(M),H;A	H,80(E);D-4(M),P;A	P,76a;A$0,(G)(P*1);D	16(I),P;A(P)(G*1),P;T$-56,P;A	P,68a;A	P,P;D	28(I),V;A(V)(G*1),I;D-24(M),V;D-8(M),N;D-28(M),R;D-12(M),X;A	H,d;D-4(M),g;A(P)(G*1),P;A	P,64a;A	N,(G)(V*1);A	X,(G)(R*1);A	g,(G)(d*1);A$8690233,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;Z	a4;B	32(G),P;A	76a,V;A(V)(P*1),H
A	l0+8(FP),I
T$16,I;B	G,E;A	68a,F;A	64a,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10394(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),H;J	E,E;S	a0;B$-1,E;Q	a3;a0:A	E,72a;A	60a,P;T$-12,P;A(P)(H*1),I;A	E,F;A	64a,M;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37110(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;A	E,56a;B	G,E;A	72a,I;B E,(f);A I,8a;O ·gcasmFwdFn15366(SB)
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),H;A	56a,E;C	E,E;B	F,G;a3:
A	l1+12(FP),F
D	8(F),I;A$4,(H)(I*1);A	F,F;B	E,(H)(F*1);a4:A	60a,E;A	E,80(G)
c

TEXT ·Fn10444(SB),$80-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(E),F;A	F,56a;T$-16,F;A	F,68a;A	F,80(E);B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;r	·_consts+640(SB),G;C(G),G;B	64(F),H;j	H,G;AA	a8;B	56(F),H;y$4,G;B(H)(G*1),P;B	8(H)(G*1),G;B	Ty0(SB),I;j	P,I;S	a7;B(G),H
A	l0+8(FP),I
A$1,M;A	E,P;B	F,E;A	P,F;n$-32;O	H;n$32
B	m+0(FP),H
K	40(H),$0;S	a1;A	E,64a;B	32(H),G;A	56a,P;T$-8,P;A$13,(G)(P*1);A	68a,M;A	M,P;A$0,(G)(P*1);A$28085840,I;A	E,F;B	H,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13284(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),F;J	E,E;Z	a4;A	E,60a;B	·_consts+648(SB),H;U(H)(F*1),F;AI$7,F;AD	a0;B	G,E;A$12,I;B E,(f);A I,8a;O ·gcasmFwdFn11413(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a1;B	32(F),G;Q	a3;a0:B	G,E;B E,(f);O ·gcasmFwdFn11435(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),G;a3:A	60a,H;A	H,H;A	E,(G)(H*1);D	8(E),H
A	l3+20(FP),M
A	M,(G)(H*1);D	4(E),H
A	l2+16(FP),M
A	M,(G)(H*1);A	E,H
A	l1+12(FP),M
A	M,(G)(H*1);Q	a5;a4:B	F,G
B	m+0(FP),F
a5:A	64a,I;D	4(I),H;U(H)(G*1),H;AI$6,H;AH	a6;A	I,H;A(G)(H*1),M;D-1(M),P;A	P,(G)(H*1);K	M,$1;S	a6;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
a6:A	56a,E;A	E,80(F)
c
a7:B	P,E;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);AE	E,E

TEXT ·Fn10504(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-16(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),I;A	H,P;D-8(M),V;A	V,(G)(P*1);A$8805266,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;K	E,$-1;S	a0;A	60a,M;Q	a6;a0:B	32(G),H
A	l0+8(FP),P
T$16,P;A(P)(H*1),P;T$-32,P;A	P,P;A(P)(H*1),P;J	P,P;Z	a3;A	P,V;A(V)(H*1),I;J	I,I;Z	a3;T$14,P;U(H)(P*1),P;K	P,$1;Z	a2;A	60a,M;D-8(M),P;B(H)(P*1),F;AQ	F,F;AF	a1
A	l1+12(FP),E
T$8,E;A$2,(H)(E*1);Q	a6;a1:B	G,E;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn37376(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),F
A	l1+12(FP),I
T$8,I;J	E,E;A$3,E;A$2,H;v	H,E;A	E,(F)(I*1);A	60a,M;Q	a6;a2:B	G,E;W	I,I;A$9049254,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;A	60a,M;Q	a6;a3:B	G,E;A$8521288,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13880(SB)
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:
c
a5:A	60a,M;a6:A	M,80(G)
c

TEXT ·Fn10508(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-16(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),I;A	H,P;D-8(M),V;A	V,(G)(P*1);A$8805266,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;K	E,$-1;S	a0;A	60a,P;Q	a6;a0:B	32(G),H;A	60a,P;D-8(P),V;B(H)(V*1),F;AQ	F,F;AF	a1
A	l1+12(FP),E
T$8,E;A$2,(H)(E*1);Q	a6;a1:
A	l0+8(FP),V
T$16,V;A(V)(H*1),V;T$-32,V;A	V,V;A(V)(H*1),V;J	V,V;Z	a3;A	V,N;A(N)(H*1),I;J	I,I;Z	a3;T$14,V;U(H)(V*1),H;K	H,$1;S	a2;B	G,E;W	I,I;A$9049254,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;A	60a,P;Q	a6;a2:B	G,E;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn37521(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),F
A	l1+12(FP),I
T$8,I;J	E,E;A$3,E;A$2,H;v	H,E;A	E,(F)(I*1);A	60a,P;Q	a6;a3:B	G,E;A$8521288,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13880(SB)
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:
c
a5:A	60a,P;a6:A	P,80(G)
c

TEXT ·Fn10525(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;A	80(E),H;D-16(H),P;A	P,80(E);D	4(I),V;A(V)(G*1),V;D	4(V),N;A(N)(G*1),G;J	G,G;S	a0;W	F,F;Q	a5;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,60a;A	P,72a;A	V,68a;A	N,76a;A	M,M;A	G,I;B E,(f);A I,8a;A F,12a;B M,16a;O ·gcasmFwdFn37425(SB);B 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),F;J	E,E;AT	a2
A	l2+16(FP),I
K	E,I;A$0,I;CMOVLGE	E,I;J	I,I;S	a1
A	l0+8(FP),I
T$80,I;s(F)(I*1),H;AY$8,H;AK	H,(F)(I*1);A	60a,H;B	E,F;B	G,E;Q	a5;a1:A	68a,I;T$8,I;T	E,(F)(I*1);A	60a,H;B	E,F;B	G,E;Q	a5;a2:A	76a,H;A(H)(F*1),I;A	I,64a
A	l0+8(FP),H
T$80,H;s(F)(H*1),M;AY$8,M;AK	M,(F)(H*1);B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn37402(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;A	72a,H;A	H,P;A	E,(G)(P*1);B	F,E;W	I,I;A$2,F;A$8623502,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),E
K	40(E),$0;Z	a4;a3:W	E,E
A E,r0+24(FP)
c
a4:B	32(E),F;A	64a,G;T$8,G;A	G,76a;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;A	76a,H;A$0,(G)(H*1);B	F,E;A	60a,H;A$-1,F;a5:A	H,80(E);A	F,E
A E,r0+24(FP)
c

TEXT ·Fn10557(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),X;A	96(E),d;A	X,g;u	d,X;K	X,$65536;AF	a0;O Hp5(SB);Q	aa;a0:B	32(E),X;D-32(g),d;A	d,80(E);D	8(I),d;A	d,68a;A(d)(X*1),g;D	76(g),G;r	X,G;A	F,H;T$4,F;D	136(I),M;D	88(I),P;A	P,64a;D	788(I),V;D	864(I),N;A(N)(X*1),N;T$180,N;D	72(g),R;r	X,R;C(R),R;B	64(E),d;C(G),G;B	G,72a;A(H)(X*1),H;A(F)(X*1),F;A(M)(X*1),G;A(P)(X*1),P;A(V)(X*1),V;A(N)(X*1),X;j	d,R;AA	a9;B	56(E),d;y$4,R;B(R)(d*1),N;B	8(R)(d*1),d;A	g,R;B	Ty2(SB),g;j	N,g;S	a8
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,60a;B(d),g;A	V,0a;A	X,4a;A	I,8a;D	700(I),V;A	R,I;A	H,M;A	F,H;A	G,N;A	P,R;B	d,G;A$2,F;W	P,P;O	g
B	m+0(FP),X
K	40(X),$0;S	a2;B	32(X),d;J	E,E;S	a1;B	64(X),g;B	X,E;A	68a,X;A(X)(d*1),I;A	60a,X;A(X)(d*1),V;A	64a,X;A(X)(d*1),N;B	72a,d;j	g,d;AA	a7;B	56(E),g;y$4,d;B(d)(g*1),F;B	8(d)(g*1),G;B	Ty3(SB),d;j	F,d;S	a6;B(G),X
A	l0+8(FP),R
u$-128,R;A$4,F;W	M,M;A$2,H;A$1,P;O	X
B	m+0(FP),X
K	40(X),$0;S	a2;B	32(X),d;a1:A	64a,H;A(d)(H*1),I;D	24(I),H;A(H)(d*1),H;T$4,H;r	d,H;C(H),H;B	64(X),M;j	M,H;AA	a5;B	56(X),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty4(SB),H;j	P,H;S	a4;A	E,56a;B(G),F;B	X,E;O	F
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:T$32,80(F);A	56a,E
A E,r0+16(FP)
c
a4:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:B	F,E;B	d,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	N,E;B	g,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:AE	E,E;Q	aa

TEXT ·Fn10558(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),X;A	96(E),d;A	X,g;u	d,X;K	X,$65536;AF	a0;O Hp5(SB);Q	aa;a0:B	32(E),X;D-32(g),d;A	d,80(E);D	8(I),d;A(d)(X*1),g;D	76(g),F;r	X,F;D	136(I),G;D	88(I),H;D	788(I),M;D	864(I),P;A(P)(X*1),P;T$180,P;D	72(g),V;r	X,V;C(V),V;B	64(E),N;C(F),F;B	F,72a;A(G)(X*1),R;A(H)(X*1),F;A(M)(X*1),M;A(P)(X*1),X;j	N,V;AA	a9;B	56(E),P;y$4,V;B(V)(P*1),N;B	8(V)(P*1),P;A	d,V;B	Ty2(SB),d;j	N,d;S	a8
B	E,m+0(FP)
A	I,l0+8(FP)
A	V,68a;A	G,64a;A	H,60a;B(P),d;A	M,0a;A	X,4a;A	I,8a;D	700(I),V;A	g,I;W	M,M;A	M,H;A	R,N;A	F,R;B	P,G;A$14,F;A$1,P;O	d
B	m+0(FP),X
K	40(X),$0;S	a2;B	32(X),d;J	E,E;S	a1;B	64(X),g;B	X,E;A	68a,X;A(X)(d*1),I;A	64a,X;A(X)(d*1),V;A	60a,X;A(X)(d*1),N;B	72a,d;j	g,d;AA	a7;B	56(E),g;y$4,d;B(d)(g*1),F;B	8(d)(g*1),G;B	Ty3(SB),d;j	F,d;S	a6;B(G),X
A	l0+8(FP),R
u$-128,R;A$4,F;A$1,M;A$14,H;A	M,P;O	X
B	m+0(FP),X
K	40(X),$0;S	a2;B	32(X),d;a1:A	60a,H;A(d)(H*1),I;D	24(I),H;A(H)(d*1),H;T$4,H;r	d,H;C(H),H;B	64(X),M;j	M,H;AA	a5;B	56(X),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty4(SB),H;j	P,H;S	a4;A	E,56a;B(G),F;B	X,E;O	F
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:T$32,80(F);A	56a,E
A E,r0+16(FP)
c
a4:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:B	F,E;B	d,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	N,E;B	d,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:AE	E,E;Q	aa

TEXT ·Fn10578(SB),$72-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(E),P;A	96(E),V;A	P,N;u	V,P;K	P,$65536;AT	ab
B	E,m+0(FP)
A	N,52a;D-16(N),P;B	32(E),V;A	P,80(E);J	F,F;Z	aa
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,48a;D	520(I),G;A	F,(V)(G*1);D-8(N),G;A$0,(V)(G*1);A	P,G;B	G,56a;B$0,(V)(G*1);D	513(I),R;A	R,X;W	M,R;J$3,R;Z	a0;A	M,R;A$5,d;Q	aj;a0:J$3,M;S	a1;A	M,R;A$5,d;Q	a9;a1:A	M,R;U(R)(V*1),R;A	X,d;t	R11B,(V)(d*1);J	R,R;S	a2;A	M,R;A$5,d;Q	am;a2:D	1(M),R;D	514(I),X;J$3,R;S	a3;A	R,M;A$4,d
A	l2+16(FP),R
Q	a9;a3:A	R,d;U(d)(V*1),d;A	X,g;t	R13B,(V)(g*1);J	d,d;S	a4;A	R,M;A$4,d
A	l2+16(FP),R
Q	am;a4:D	2(M),R;D	515(I),X;J$3,R;S	a5;A	R,M;A$3,d
A	l2+16(FP),R
Q	a9;a5:A	R,d;U(d)(V*1),d;A	X,g;t	R13B,(V)(g*1);J	d,d;S	a6;A	R,M;A$3,d
A	l2+16(FP),R
Q	am;a6:D	3(M),R;D	516(I),X;J$3,R;S	a7;A	R,M;A$2,d
A	l2+16(FP),R
Q	a9;a7:A	R,d;U(d)(V*1),d;A	X,g;t	R13B,(V)(g*1);J	d,d;S	a8;A	R,M;A$2,d
A	l2+16(FP),R
Q	am;a8:D	517(I),X;D	4(M),R;A	R,M;A$1,d
A	l2+16(FP),R
a9:A	M,g;U(g)(V*1),g;J	g,g;Z	aj;K	d,$4;AH	aj;Q	ai;aa:D	556(I),H;A(V)(H*1),H;r	V,H;C(H),H;B	64(E),M;j	M,H;AA	ag;B	56(E),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty4(SB),H;j	P,H;S	af;B(G),F;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;S	ae;Q	ad;ab:O Hp5(SB);ac:AE	E,E;Q	ac;ad:A	52a,E;A	E,80(F)
c
ae:
c
af:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ag:O	Tbnd(SB);ah:A	G,d;B	56a,G;ai:A	M,g;A(g)(V*1),g;D-16843008(g),G;Al	G;AY	g,G;q$-2139062144,G;K	G,$-2139062144;S	ak;A	X,G;A	g,(V)(G*1);D-4(d),G;T$4,X;T$4,M;K	G,$3;AN	ah;A	G,d;B	56a,G;aj:J	d,d;S	am;Q	an;ak:B	56a,G;Q	am;al:AC	d;A	G,X;B	56a,G;am:A	M,g;U(g)(V*1),g;A	X,G;t	R15B,(V)(G*1);J	g,g;Z	an;D	1(X),G;w	M;K	d,$1;S	al;A	G,X;an:A	X,F;t$0,(V)(F*1);A	M,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
A	l3+20(FP),F
A	l0+8(FP),G
A	F,H;W	G,F
B	m+0(FP),E
B	32(E),M;J$3,F;Z	ao;A	H,F;A	G,I;A$512,P;Q	az;ao:J$3,H;S	ap;A	H,F;A	G,I;A$512,P;Q	ax;ap:A	H,F;U(F)(M*1),F;A	G,P;t	CL,(M)(P*1);J	F,F;S	aq;A	H,F;A	G,I;A$512,P;Q	b1;aq:D	1(H),F;D	1(G),P;J$3,F;S	ar;A	G,I;A	F,H;A	P,G;A$511,P
A	l3+20(FP),F
Q	ax;ar:A	F,V;U(V)(M*1),V;A	P,N;t	R9B,(M)(N*1);J	V,V;S	as;A	G,I;A	F,H;A	P,G
A	l3+20(FP),F
A$511,P;Q	b1;as:D	2(H),F;D	2(G),P;J$3,F;S	at;A	G,I;A	F,H;A	P,G;A$510,P
A	l3+20(FP),F
Q	ax;at:A	F,V;U(V)(M*1),V;A	P,N;t	R9B,(M)(N*1);J	V,V;S	au;A	G,I;A	F,H;A	P,G
A	l3+20(FP),F
A$510,P;Q	b1;au:D	3(H),F;D	3(G),P;J$3,F;S	av;A	G,I;A	F,H;A	P,G;A$509,P
A	l3+20(FP),F
Q	ax;av:A	F,V;U(V)(M*1),V;A	P,N;t	R9B,(M)(N*1);J	V,V;S	aw;A	G,I;A	F,H;A	P,G
A	l3+20(FP),F
A$509,P;Q	b1;aw:D	4(G),P;D	4(H),F;A	G,I;A	F,H;A	P,G;A$508,P
A	l3+20(FP),F
ax:A	H,V;U(V)(M*1),V;J	V,V;Z	az;ay:A	H,V;A(V)(M*1),V;D-16843008(V),N;Al	N;AY	V,N;q$-2139062144,N;K	N,$-2139062144;S	b1;A	G,N;A	V,(M)(N*1);T$-4,P;T$4,G;T$4,H;K	P,$3;AN	ay;az:J	P,P;S	b1;Q	b2;b0:AC	P;b1:A	H,V;U(V)(M*1),V;A	G,N;t	R9B,(M)(N*1);J	V,V;Z	b2;w	G;w	H;K	P,$1;S	b0;b2:A	G,F;t$0,(M)(F*1);A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),E
B	32(E),F;A	52a,G;D-4(G),H
A	l1+12(FP),M
A	M,(F)(H*1);A	48a,H;A	H,M;AY$4,H
A	l2+16(FP),P
A	H,V;W	P,H;J$3,H;Z	b3;A$5,I;Q	bf;b3:J$3,P;S	b4;A$5,I;Q	bc;b4:A	P,H;U(H)(F*1),H;A	V,N;t	SIB,(F)(N*1);J	H,H;S	b5;A$5,I;Q	bh;b5:D	1(P),H;D	1(V),N;J$3,H;S	b6;A	H,P;A$4,I;A	N,V;Q	bc;b6:A	H,R;U(R)(F*1),R;A	N,X;t	R11B,(F)(X*1);J	R,R;S	b7;A	H,P;A$4,I;A	N,V;Q	bh;b7:D	2(P),H;D	2(V),N;J$3,H;S	b8;A	H,P;A$3,I;A	N,V;Q	bc;b8:A	H,R;U(R)(F*1),R;A	N,X;t	R11B,(F)(X*1);J	R,R;S	b9;A	H,P;A$3,I;A	N,V;Q	bh;b9:D	3(P),H;D	3(V),N;J$3,H;S	ba;A	H,P;A$2,I;A	N,V;Q	bc;ba:A	H,R;U(R)(F*1),R;A	N,X;t	R11B,(F)(X*1);J	R,R;S	bb;A	H,P;A$2,I;A	N,V;Q	bh;bb:D	4(V),N;D	4(P),H;A	H,P;A$1,I;A	N,V;bc:A	P,H;U(H)(F*1),H;J	H,H;Z	bf;K	I,$4;AH	bf;Q	be;bd:A	H,I;be:A	P,H;A(H)(F*1),H;D-16843008(H),N;Al	N;AY	H,N;q$-2139062144,N;K	N,$-2139062144;S	bh;A	V,N;A	H,(F)(N*1);D-4(I),H;T$4,V;T$4,P;K	H,$3;AN	bd;A	H,I;bf:J	I,I;S	bh;Q	bi;bg:AC	I;A	H,V;bh:A	P,H;U(H)(F*1),H;A	V,N;t	SIB,(F)(N*1);J	H,H;Z	bi;D	1(V),H;w	P;K	I,$1;S	bg;A	H,V;bi:A	V,G;t$0,(F)(G*1);A	P,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),E
B	32(E),F;r	·_consts+656(SB),F;C(F),F;B	64(E),G;j	G,F;AA	bl;B	56(E),H;y$4,F;B(F)(H*1),M;B	8(F)(H*1),G;B	Ty5(SB),I;j	M,I;S	bk;B(G),H
A	l3+20(FP),I
A$1,F;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;S	ae;B	32(H),G;B	56a,M;A	E,(G)(M*1);J	E,E;S	bj;B	H,F;Q	ad;bj:
A	l0+8(FP),I
T$524,I;B	H,E;A	48a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13516(SB)
B	m+0(FP),G
K	40(G),$0;S	ae;B	G,F;Q	ad;bk:B	M,E;B	Ty1(SB),F;O	Tsig(SB);bl:O	Tbnd(SB);AE	E,E

TEXT ·Fn10759(SB),$40-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;A	96(E),M;A	H,P;u	M,H;B	32(E),M;K	H,$65536;AF	a0;O Hp5(SB);Q	ak;a0:D-32(P),H;A	H,80(E);J	I,I;S	a1;A$1,F;Q	aa;a1:A	I,H;A(H)(M*1),H;J	H,H;S	a2;A$1,F;Q	aa;a2:A	H,P;A(P)(M*1),P;J	P,P;S	a3;A$1,F;Q	aa;a3:D	8(H),P;B(M)(P*1),P;AQ	P,P;S	a4;W	F,F;Q	aa;a4:
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,24a;Q	a6;a5:B	32(F),M;B	F,E
A	l0+8(FP),I
A	24a,H;a6:D	24(H),P;A(M)(P*1),V;K	V,$3;S	a7;D	656(H),V;r	V,M;C(M),M;B	64(E),V;j	V,M;AA	aj;B	56(E),V;y$4,M;B(M)(V*1),N;B	8(M)(V*1),G;B	Ty6(SB),M;j	N,M;S	ai;A	P,28a;B(G),F;O	F
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),M;A	28a,H;A$5,(M)(H*1)
A	l0+8(FP),I
A	24a,H;a7:D	28(H),P;A(M)(P*1),P;J	P,P;Z	a8;D	64(P),V;r	V,M;C(M),M;B	64(E),V;j	V,M;AA	ah;B	56(E),V;y$4,M;B(M)(V*1),N;B	8(M)(V*1),G;B	Ty4(SB),M;j	N,M;S	ag;B(G),F;A	P,I;O	F
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),M
A	l0+8(FP),I
A	24a,H;a8:D	4(I),P;A(P)(M*1),V;T$24,V;r	V,M;C(M),M;B	64(E),V;j	V,M;AA	af;B	56(E),V;y$4,M;B(M)(V*1),N;B	8(M)(V*1),G;B	Ty6(SB),M;j	N,M;S	ae;A	P,28a;B(G),F;O	F
B	m+0(FP),F
K	40(F),$0;S	ab;J	E,E;Z	a9;B	32(F),H;A	28a,M;A(M)(H*1),M;T$28,M;r	M,H;C(H),H;B	64(F),M;j	M,H;AA	ad;B	56(F),M;y$4,H;B(H)(M*1),E;B	8(H)(M*1),G;B	Ty6(SB),I;j	E,I;S	ac;B(G),H;B	F,E
A	l0+8(FP),I
O	H
B	m+0(FP),F
K	40(F),$0;S	ab;J	E,E;Z	a5;B	F,E;W	F,F;Q	aa;a9:B	F,E;W	F,F;aa:T$32,80(E);A	F,E
A E,r0+16(FP)
c
ab:W	E,E
A E,r0+16(FP)
c
ac:B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	N,E;B	M,I;B	Ty1(SB),F;O	Tsig(SB);af:O	Tbnd(SB);ag:B	N,E;B	M,I;B	Ty1(SB),F;O	Tsig(SB);ah:O	Tbnd(SB);ai:B	N,E;B	M,I;B	Ty1(SB),F;O	Tsig(SB);aj:O	Tbnd(SB);ak:Q	ak

TEXT ·Fn10907(SB),$40-8
L
B m+0(FP),E
B	32(E),F;B	·_consts+664(SB),G;A(F)(G*1),I;J	I,I;Z	a2;D	4(I),G;A(G)(F*1),G;AI$6,G;AH	a1;A	I,H;A(H)(F*1),M;D-1(M),P;A	P,(F)(H*1);K	M,$1;S	a1;AI$7,G;AD	a0;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;Q	a1;a0:B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),F;a1:B	·_consts+664(SB),G;A$0,(F)(G*1);a2:B	·_consts+672(SB),G;A(G)(F*1),I;J	I,I;Z	a7;D	4(I),G;A(F)(G*1),G;AI$6,G;AH	a6;A	I,H;A(F)(H*1),M;D-1(M),P;A	P,(F)(H*1);K	M,$1;S	a6;AI$7,G;AD	a3;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;Q	a6;a3:B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;Z	a5;a4:
c
a5:B	32(F),F;a6:r	·_consts+672(SB),F;A$0,(F);a7:
c

TEXT ·Fn1103(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,72a;D-64(M),H;A	H,76a;A	H,80(E);D	28(I),H;A(G)(H*1),I;D-40(M),H;D-8(M),P;A	P,(G)(H*1);D-44(M),H;D-24(M),P;A	P,(G)(H*1);D-48(M),H;D-16(M),P;A	P,(G)(H*1);T$-48,M;A$8794555,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a0;K	E,$-1;Z	a2;B	32(G),H;A	72a,P;D-8(P),V;B(V)(H*1),I;AW-2147483648(I),V;B$-4294967297,N;j	N,V;AH	a1;A	76a,M;A	M,P;B$9223372034707292160,V;B	V,(H)(P*1);B	G,E;A$3,I;A$9101494,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),G
K	40(G),$0;Z	a2;a0:
c
a1:D-16(P),V;B(V)(H*1),F;T$-24,P;B(P)(H*1),M;B	G,E;B E,(f);B I,8a;B F,16a;B M,24a;O ·gcasmFwdFn1114(SB);B 32a,E
B	m+0(FP),G
B	32(G),H
A	l1+12(FP),P
D	8(P),V;A$4,(H)(V*1);A	P,P;B	E,(H)(P*1);a2:A	72a,E;A	E,80(G)
c

TEXT ·Fn11063(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	16(I),H;A(G)(H*1),H;D	16(F),M;A(G)(M*1),M;K	M,H;S	a2;J	H,H;Z	a1;K	H,$1;Z	a0;W	E,E;W	M,M;Q	a6;a0:W	E,E;W	H,H;Q	a3;a1:W	E,E
A E,r0+16(FP)
c
a2:A$-1,E
A E,r0+16(FP)
c
a3:D(E)(I*1),I;D	20(I),I;A	I,I;U(I)(G*1),I;D(E)(F*1),F;D	20(F),F;A	F,F;U(F)(G*1),F;W	F,I;AY	I,H;a4:A	H,E
A E,r0+16(FP)
c
a5:A	V,H;A	P,E;a6:D(E)(I*1),P;D	20(P),P;A	P,P;U(P)(G*1),P;D(E)(F*1),V;D	20(V),V;A	V,V;U(V)(G*1),V;D(E)(I*1),N;D	21(N),N;A	N,N;U(N)(G*1),N;D(E)(F*1),R;D	21(R),R;A	R,R;U(R)(G*1),R;W	V,P;AY	P,M;W	R,N;AY	N,M;D	2(E),P;A	H,V;q$-2,H;K	H,P;S	a5;AI$0,V;AH	a7;A	M,H;Q	a4;a7:A	P,E;A	M,H;Q	a3

TEXT ·Fn1116(SB),$0-28
L
B m+0(FP),E
B l0+8(FP),I
C l1+16(FP),F
C l2+20(FP),M
C l3+24(FP),H
AJ	AL,(E);B$-784368370350,G;r	I,G;B$-784368370349,P;j	P,G;AN	a0;y$2,I;AW	128331(I),G;B	E,P;B$7411525510792270225,E;B	G,V;MULQ	G;r	V,G;RCRQ$1,G;Aj$10,G;IMUL3Q	$1461,G,V;Aw	V,I;r$128331,I;B	I,V;Aj$2,I;D(I)(I*4),N;D(I)(I*4),I;D	2(I),I;s	I,I;B	I,R;y$32,I;A$2891383213,X;Ag	R,X;r	X,I;RCRQ$1,I;Aj$39,I;Av$153,I,R;u	R,N;T$2,N;U	R10B,N;A$3435973837,R;Ag	R,N;Aj$34,N;w	N;j	V,$1223;SETHI	R9B;A$3,R;A$-9,X;Az	X,R;U	R9B,V;T	V,G;T	R,I;K	G,$4801;A$-4800,V;A$-4801,R;As	R,V;T	V,G;Q	a1;a0:B	E,P;W	G,G;W	I,I;W	N,N;a1:B	32(P),E;A	F,F;A	G,(E)(F*1);A	M,F;A	I,(E)(F*1);A	H,F;A	N,(E)(F*1)
c

TEXT ·Fn11362(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;A	80(E),P;D-16(P),V;A	V,80(E);D	5(I),V;U(V)(G*1),V;AI$5,V;AD	a0
A	I,l0+8(FP)
A	M,l2+16(FP)
D	28(I),V;A(V)(G*1),V;J	H,H;S	a1;D-9(V),H;A	H,H;U(H)(G*1),H;AI$5,H;AD	a1;a0:A	F,H;A$0,(G)(H*1);W	H,H;A$-520094722,V;Q	a2;a1:
B	E,m+0(FP)
A	F,l1+12(FP)
A	P,60a;D-16(V),H;A	H,H;B(G)(H*1),H;D-8(P),V;B	H,(G)(V*1);D-8(P),G;W	I,I;A	F,M;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11355(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),F
A	l1+12(FP),I
J	I,I;Ac	SIB;U	SIB,H
A	l2+16(FP),M
A	60a,P;A	E,V;B	G,E;B	F,G;A	I,F
A	l0+8(FP),I
a2:A	M,M;t	SIB,(G)(M*1);T$4,I;A(I)(G*1),I;q$16781312,I;K	I,$4096;S	a3;t$0,(G)(M*1);A	F,F;A$0,(G)(F*1);AY$1024,V;a3:A	P,80(E);A	V,E
A E,r0+24(FP)
c
a4:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn11395(SB),$104-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	64(I),H;A(H)(G*1),H;J	H,H;Z	a0
B	E,m+0(FP)
A	F,l1+12(FP)
A	H,60a;D	68(I),P;A(P)(G*1),P;A	P,56a;A	P,I;Q	a1;a0:
c
a1:D	24(P),V;A	V,V;U(G)(V*1),V;K	V,$61;S	aa;A	P,72a;D	4(F),V;D	8(P),N;A	N,N;A(G)(N*1),N;A(N)(G*1),N;A	N,76a;D	8(N),R;B(R)(G*1),X;A(V)(G*1),V;AQ	X,X;S	a2;A	V,80a;A	R,84a;A	N,I;B E,(f);A I,8a;O ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),G;A	84a,F;B(F)(G*1),X
A	l1+12(FP),F
A	56a,I;A	60a,H;A	72a,P;A	80a,V;A	76a,N;a2:D	176(V),R;A(R)(G*1),R;T$172,V;A(V)(G*1),V;AY	X,V;D(R)(V*4),V;A	V,V;A(V)(G*1),V;K	V,$-1;S	a3;W	V,V;Q	a8;a3:D(R)(V*1),d;D	24(d),d;A	d,d;A(d)(G*1),d;T	R,V;K	d,N;Z	a8;A	R,64a;B	X,88a;a4:D	16(V),g;B(G)(g*1),g;j	g,X;S	a5;J	d,d;Z	a5;D	16(d),g;A(g)(G*1),M;D	16(N),g;A(G)(g*1),g;K	g,M;S	a5;A	V,68a;D	20(d),I;D	20(N),F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	a7;B	G,E
A	l1+12(FP),F
A	56a,I;A	72a,P;A	68a,V;A	76a,N;A	64a,R;B	88a,X;B	H,G;A	60a,H;a5:T$12,V;A(V)(G*1),V;K	V,$-1;Z	a6;D(V)(R*1),d;D	24(d),d;A	d,d;A(G)(d*1),d;T	R,V;K	d,N;S	a4;Q	a8;a6:W	V,V;Q	a8;a7:B	G,E
A	l1+12(FP),F
A	56a,I;A	72a,P;B	H,G;A	68a,V;A	60a,H;a8:J	V,V;Z	aa;D	16(P),N;A	N,N;A(G)(N*1),N;A	V,V;A(G)(V*1),V;D	44(V),R;A(G)(R*1),R;A	V,X;U(G)(X*1),X;D(R)(N*1),d;D(N)(R*1),R;D	3(R),R;K	X,$1;Z	a9;D	60(V),X;T$20,V;A(G)(V*1),V;T(G)(X*1),d;K	V,N;As	V,N;u	N,d;D	3(d),R;a9:D	4(P),V;A	V,V;z$4,R;A	R,(G)(V*1);aa:T$28,P;Av$28,H,V;T	I,V;K	P,V;AH	a1;Q	a0

TEXT ·Fn11574(SB),$88-32
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B l3+24(FP),H
B	32(E),F;A	80(E),G;A	G,52a;D-16(G),P;A	P,56a;A	P,80(E);T$-8,G;A$4,(F)(G*1);A	P,G;B	H,(F)(G*1);D	28(M),I;q$-8,I;B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a1;A	E,60a;B	32(F),P;D	16(E),V
A	l2+16(FP),M
A	M,(P)(V*1);D	8(E),V;B$0,(P)(V*1);A	E,V;B	V,64a;B$94489280513,N;B	N,(P)(V*1);J	M,M;Z	a0;B	P,72a;D	20(E),I;B	F,E
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	60a,E
B	m+0(FP),F
A	l2+16(FP),M
B	72a,P;B	64a,V;a0:D(E)(M*1),N;D	20(N),N;A	N,N;t$0,(P)(N*1)
A	l0+8(FP),N
A	N,N;A(N)(P*1),I;D	20(I),N;A(N)(P*1),N;T$24,N;r	N,P;C(P),P;B	64(F),N;j	N,P;AA	a5;B	56(F),N;y$4,P;B(N)(P*1),R;B	8(N)(P*1),G;B	Ty7(SB),P;j	R,P;S	a4;B(G),P;A	56a,M;W	H,H;A	E,V;B	F,E;A	V,F;n$-24;O	P;n$24
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),F;A	60a,I;D	4(I),G;U(F)(G*1),G;AI$6,G;AH	a3;B	64a,G;A(G)(F*1),H;D-1(H),M;A	M,(F)(G*1);K	H,$1;S	a3;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	F,E;a3:A	52a,F;A	F,80(E)
c
a4:B	R,E;B	P,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);AE	E,E

TEXT ·Fn11591(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;A	80(E),V;D-48(V),N;A	N,80(E);D	28(M),R;D(I)(I*4),X;z$2,X;T(G)(R*1),X;D	8(X),R;A(R)(G*1),R;J$33554431,R;Z	a2;J	P,R;S	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,l3+20(FP)
A	V,64a;A	N,68a;D-4(V),H;A	P,(G)(H*1);D-8(V),H;A$0,(G)(H*1);T$4,F;T$8,M;A	X,P;B(G)(H*1),H;D-16(V),N;D-16(V),I;A(F)(G*1),F;A	F,60a;A(M)(G*1),F;A	F,56a;A(P)(G*1),F;A	F,52a;B	H,(G)(N*1);B E,(f);A I,8a;O ·gcasmFwdFn11835(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a0;B	32(F),G;A	64a,H;D-32(H),P;A	P,P;A	E,(G)(P*1);D-36(H),P;A	52a,V;A	V,(G)(P*1);D-40(H),P
A	l0+8(FP),V
w	V;A	V,(G)(P*1);T$-44,H;A	56a,P;A	P,(G)(H*1);A	68a,M;A	M,H;A	60a,P;A	P,(G)(H*1);B	F,E
A	l3+20(FP),I
A$9053051,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),G
K	40(G),$0;Z	a1;a0:
c
a1:B	G,E;A	64a,V;a2:A	V,80(E)
c

TEXT ·Fn11620(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	G,56a;T$-16,G;A	G,68a;A	G,80(E);A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,64a;D	28(E),I;q$-8,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),G;D	16(E),H;A	64a,M;A	M,(G)(H*1);D	8(E),H;B$0,(G)(H*1);A	E,H;B$94489280513,P;B	P,(G)(H*1);J	M,M;Z	a0;A	E,60a;B	G,72a;D	20(E),I;B	F,E
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	60a,E
B	m+0(FP),F
B	72a,G;A	64a,M;a0:D(E)(M*1),H;D	20(H),H;A	H,H;t$0,(G)(H*1);A	56a,H;D-8(H),P;A$262,(G)(P*1);A	68a,P;A	P,V;A	E,(G)(V*1);B	·_consts+680(SB),V;A(V)(G*1),V;T$32,V;A(V)(G*1),V;J	V,V;S	a1;W	G,G;Q	a3;a1:T$12,V;A(V)(G*1),V;J	V,V;S	a2;W	G,G;Q	a3;a2:T$4,V;A(V)(G*1),G;AB$31,G;a3:B	F,E
A	l0+8(FP),I
A	P,F;A	G,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11612(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:
c
a5:A	56a,E;A	E,80(G)
c

TEXT ·Fn11647(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+688(SB),G;A(F)(G*1),G;D	4(G),H;A(H)(F*1),H;A	G,M;A(M)(F*1),P;A	H,V;u	P,H;K	H,$32;AH	a0;D	32(P),G;A	G,(F)(M*1);Q	a1;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,44a;u	G,V;K	V,$48;A$48,F;BE	F,V;A	V,40a;A	V,I;B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),F;D	8(E),G;A	44a,I;A	I,(F)(G*1);B	·_consts+688(SB),G;A	E,(F)(G*1);D	4(E),G;A	40a,I;T	E,I;A	I,(F)(G*1);A	E,G;D	48(E),I;A	I,(F)(G*1);D	16(E),P
A	l0+8(FP),I
a1:A	P,G;A$67,(F)(G*1);B	·_consts+696(SB),G;A(G)(F*1),G;D	4(P),H;A	G,(F)(H*1);D	16(I),G;B(F)(G*1),G;D	24(P),H;B	G,(F)(H*1);D	8(I),G;B(F)(G*1),G;D	16(P),H;B	G,(F)(H*1);A	I,G;B(F)(G*1),G;D	8(P),I;B	G,(F)(I*1);A	P,E
A E,r0+16(FP)
c
a2:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn11650(SB),$64-20
L
B m+0(FP),E
B l0+8(FP),I
B	32(E),F;B	·_consts+696(SB),G;B	·_consts+688(SB),H;A(F)(H*1),H;D	4(H),M;A(M)(F*1),M;A	H,P;A(P)(F*1),V;A	M,N;u	V,M;A(G)(F*1),G;K	M,$24;AH	a0;D	24(V),H;A	H,(F)(P*1);Q	a1;a0:
B	E,m+0(FP)
B	I,l0+8(FP)
A	G,44a;A	H,52a;u	H,N;K	N,$40;A$40,F;BE	F,N;A	N,48a;A	N,I;B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),F;D	8(E),G;A	52a,I;A	I,(F)(G*1);B	·_consts+688(SB),G;A	E,(F)(G*1);D	4(E),G;A	48a,I;T	E,I;A	I,(F)(G*1);A	E,G;D	40(E),I;A	I,(F)(G*1);D	16(E),V;A	44a,G
B	l0+8(FP),I
a1:D	20(V),H;A	G,(F)(H*1);D	16(V),G;A$4,(F)(G*1);D	8(V),G;A	I,(F)(G*1);A	V,G;A$64,(F)(G*1);Aj$32,I;D	12(V),G;A	I,(F)(G*1);A	V,E
A E,r0+16(FP)
c
a2:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn11683(SB),$104-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;D	8(F),P;A(P)(G*1),V;J	V,V;Z	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,76a;D	12(F),V;W	F,F;Q	a2;a0:
c
a1:A	68a,N;T$4,N
A	l0+8(FP),I
A	l3+20(FP),H
A	l2+16(FP),M
A	P,F;A	N,V;A	76a,P;a2:A	F,64a;A	V,68a;J	F,F;Z	a7;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,72a
B	m+0(FP),F
B	32(F),G
A	l0+8(FP),I
A	I,H;B	H,80a;A(H)(G*1),M;J	M,M;Z	a3;D	16(M),P;A(P)(G*1),P;D(E)(P*1),V;D	4(I),N;A(N)(G*1),N;K	N,V;AN	a5;Q	a4;a3:A	E,V;a4:A	V,60a;B	F,E;A	V,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13743(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;S	a8;B	32(E),G;B	80a,N;A(N)(G*1),M;D	16(M),R;A(R)(G*1),P;A	72a,E
B	m+0(FP),F
A	l0+8(FP),I
B	N,H;A	60a,V;a5:J	E,E;Z	a6;A	V,56a;B	G,88a;D(M)(P*1),I;D	20(I),I;A	E,M;B	F,E
A	l3+20(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB)
B	m+0(FP),F
B	88a,G
A	l0+8(FP),I
B	80a,H;A	56a,V;a6:A(G)(H*1),P;T$16,P;A	V,(G)(P*1);B	F,E
A	l2+16(FP),M
A	68a,V;a7:A	V,P;A(G)(P*1),F;A	M,H;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11687(SB)
B	m+0(FP),E
K	40(E),$0;S	a8;B	32(E),G;A	64a,P;w	P;A	76a,V;A(V)(G*1),N;K	N,P;AN	a1;Q	a0;a8:
c

TEXT ·Fn11715(SB),$32-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),F;B	·_consts+704(SB),G;A(F)(G*1),G;J	G,G;Z	a1
B	E,m+0(FP)
B E,(f);O ·gcasmFwdFn11442(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;Z	a0;W	E,E
A E,r0+24(FP)
c
a0:B	32(F),F;D	16(E),G;A$49,(F)(G*1);D	8(E),G;B$0,(F)(G*1);A	E,G;B$94489280513,I;B	I,(F)(G*1);D	69(E),G;t$0,(F)(G*1);B	·_consts+712(SB),G;B(G)(F*1),G;D	20(E),I;B	G,(F)(I*1);B	·_consts+720(SB),G;B(G)(F*1),G;D	28(E),I;B	G,(F)(I*1);B	·_consts+728(SB),G;B(G)(F*1),G;D	36(E),I;B	G,(F)(I*1);B	·_consts+736(SB),G;B(G)(F*1),G;D	44(E),I;B	G,(F)(I*1);B	·_consts+744(SB),G;B(G)(F*1),G;D	52(E),I;B	G,(F)(I*1);B	·_consts+752(SB),G;B(G)(F*1),G;D	60(E),I;B	G,(F)(I*1);B	·_consts+760(SB),G;U(F)(G*1),G;D	68(E),I;t	DL,(F)(I*1)
A E,r0+24(FP)
c
a1:B	·_consts+768(SB),G;A(F)(G*1),G;T$4,G;AY$536870912,(F)(G*1);W	E,E
A E,r0+24(FP)
c

TEXT ·Fn11763(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(G)(H*1),H;K	H,$1;S	a5
A	F,l1+12(FP)
D	56(I),H;U(H)(G*1),H;T$48,I;K	H,$6;S	a0;A	I,H;A(H)(G*1),H;Q	a1;a0:A	I,68a;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;Z	a4;B	32(G),H
A	l1+12(FP),F
B	H,G;A	E,H
B	m+0(FP),E
a1:B	·_consts+776(SB),P;D	20(H),V;U(V)(G*1),V;A(P)(G*1),I;K	V,$92;S	a2;D	16(H),P;A(P)(G*1),M;D	21(H),F;AC	M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13250(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;B	32(G),F;Q	a3;a2:A	H,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13252(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a7;B	32(G),F;a3:
A	l1+12(FP),G
T$8,G;J	E,E;A$2,E;A$3,I;v	I,E;A	E,(F)(G*1)
c
a4:B	G,E;A$9,F;A$1,G;A$4,I;A	68a,H;Q	a6;a5:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A$1,F;W	G,G;W	I,I;W	H,H;a6:W	M,M;A	H,P;A	I,H;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a7
c
a7:
c

TEXT ·Fn11880(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	96(E),H;A	G,M;u	H,G;K	G,$65536;AT	a1;B	32(E),G;D-32(M),H;A	H,80(E);A	F,H;A(H)(G*1),M;D	24(I),P;A(P)(G*1),V;K	V,M;AN	a0;u	V,M;A	M,(G)(H*1);D	20(I),M;A(M)(G*1),V;J	V,V;Z	a4
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B	H,88a;A	P,84a;A	M,80a;D	8(I),N;A	N,76a;D	16(I),R;A	R,72a;A(R)(G*1),X;A(N)(G*1),d;A	d,48a;T$8,X;Q	a6;a0:W	F,F;Q	a3;a1:O Hp5(SB);a2:AE	E,E;Q	a2;a3:T$32,80(E);A	F,E
A E,r0+16(FP)
c
a4:A$1,F;Q	a3;a5:A	d,g;z$2,g;q$16,g;u	g,X;T$32,X;AC	V;a6:A	X,g;U(G)(g*1),g;K	g,$7;AH	a8;S	aa;A	80(E),g;A	g,44a;A	96(E),F;u	F,g;K	g,$65536;AT	a9;A	44a,g;T$-32,g;A	g,80(E);A(G)(H*1),g;A(G)(P*1),F;K	F,g;AA	a7;W	F,F;Q	ad;a7:u	F,g;A	g,(G)(H*1);A(G)(M*1),g;J	g,g;Z	ac;A	X,64a;A	V,56a;A(G)(R*1),F;A(G)(N*1),N;A	N,68a;T$8,F;Q	ag;a8:K	V,$1;S	a5;Q	a4;a9:O Hp5(SB);Q	ab;aa:W	F,F;Q	a3;ab:Q	ab;ac:A$1,F;ad:T$32,80(E);J	F,F;Z	ae
A	l1+12(FP),F
Q	a8;ae:W	F,F;Q	a3;af:A	N,R;z$2,R;q$16,R;u	R,F;T$32,F;AC	g;A	72a,R;ag:A	F,R;U(G)(R*1),R;K	R,$7;AH	ah;S	aj;A	F,60a;A	g,52a
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;O ·Fn11880(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	ai;B	G,E;A	60a,F
A	l0+8(FP),I
A	80a,M;A	84a,P;A	56a,V;A	68a,N;A	64a,X;A	48a,d;A	52a,g;B	H,G;B	88a,H;ah:K	g,$1;S	af;Q	ak;ai:B	G,E
A	l0+8(FP),I
A	80a,M;A	84a,P;A	56a,V;A	76a,N;A	72a,R;A	64a,X;A	48a,d;W	F,F;B	H,G;B	88a,H;Q	ad;aj:A	76a,N;A	72a,R;W	F,F;Q	ad;ak:A	76a,N;A	72a,R;Q	ac

TEXT ·Fn11970(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),M
AJ	AL,(E);J	F,F;S	a0;W	F,F;B E,(f);A I,8a;A F,12a;B M,16a;O ·gcasmFwdFn11971(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2
A E,r0+24(FP)
c
a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
B	M,l2+16(FP)
A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,64a;D	28(E),I;q$-8,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;A	E,68a;B	32(F),G;D	16(E),H;A	64a,M;A	M,(G)(H*1);D	8(E),H;B$0,(G)(H*1);A	E,H;B	H,72a;B$94489280513,P;B	P,(G)(H*1);J	M,M;Z	a1;B	G,80a;D	20(E),I;B	F,E
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	68a,E
B	m+0(FP),F
B	80a,G;A	64a,M;a1:D(E)(M*1),H;D	20(H),H;A	H,H;t$0,(G)(H*1)
A	l0+8(FP),I
B	l2+16(FP),M
A	E,G;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;B M,16a;O ·gcasmFwdFn11971(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;B	32(G),F;A	68a,I;D	4(I),H;A(H)(F*1),H;AI$6,H;AH	a4;B	72a,M;A(M)(F*1),P;D-1(P),V;A	V,(F)(M*1);K	P,$1;S	a4;A	E,60a;AI$7,H;AH	a5;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:W	E,E
A E,r0+24(FP)
c
a3:A	60a,E;a4:
A E,r0+24(FP)
c
a5:B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB);A	60a,E
A E,r0+24(FP)
c

TEXT ·Fn11978(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),P;A	P,76a;D-16(P),V;A	V,80(E);D	28(I),N;A(N)(G*1),N;J	N,N;S	a1
A	F,l1+12(FP)
D	16(I),N;A(N)(G*1),N;D	16(N),R;A(R)(G*1),R;B	·_consts+784(SB),X;A(X)(G*1),X;K	X,R;Z	a4;D	16(X),d;U(d)(G*1),d;AI$0,d;AD	a7;D	312(R),d;A(d)(G*1),d;J	d,d;Z	a0;T$328,R;A(R)(G*1),R;AC	d;Q	ac;a0:W	d,d;Q	a8;a1:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:
c
a3:A	76a,E;A	E,80(F)
c
a4:B	·_consts+72(SB),R;A(R)(G*1),R;T$4,R;A(R)(G*1),M;A	X,I;A	N,F;W	H,H;A	V,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11639(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a2;B	32(G),H;D	8(E),M;U(M)(H*1),M;K	M,$4;S	a5;A	E,E;B(H)(E*1),E;Q	a6;a5:A	E,I;W	F,F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),G
K	40(G),$0;S	a2;B	32(G),H;a6:
A	l1+12(FP),I
D	8(I),M;A$4,(H)(M*1);A	I,I;B	E,(H)(I*1);B	G,F;Q	a3;a7:T$8,R;A(R)(G*1),R;K	R,X;AV	R13B;U	R13B,d;Z	a8;J	R,R;S	a7;a8:AI$0,d;AD	a9;A$28091028,I;Q	aa;a9:A$28091152,I;aa:A	I,R;A(R)(G*1),X;Q	a4;ab:T$4,R;AC	d;ac:A	R,g;A(g)(G*1),g;K	g,X;AV	R15B;U	R15B,g;Z	ad;J	d,d;S	ab;A	g,d;Q	a8;ad:A	g,d;Q	a8

TEXT ·Fn12370(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);A$8,I;A$8990185,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G;B	·_consts+304(SB),V;A(V)(G*1),V;J	V,V;S	a8
A	l1+12(FP),F
D	9(F),V;U(G)(V*1),V;J	V,V;Z	a0;A	F,V;A(G)(V*1),V;w(G)(V*1);a0:
A	l0+8(FP),I
D	9(I),V;U(G)(V*1),V;J	V,V;S	a1;A	I,H;Q	a7;a1:D	8(I),V;U(V)(G*1),V;K	V,$10;S	a5;A	I,V;A(V)(G*1),V;D	24(V),N;A(N)(G*1),N;J	N,N;S	a2;D	17(V),I;U(I)(G*1),I;D	8(V),H;J	I,I;Z	a7;Q	a6;a2:
A	l3+20(FP),V
T$12,V;A(V)(G*1),V;T$4,V;A(V)(G*1),H;AB$31,H;A$2,M
A	l2+16(FP),P
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn12092(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+24(FP)
c
a4:
A E,r0+24(FP)
c
a5:A	I,H;a6:A	H,M;A(M)(G*1),M
A	l2+16(FP),P
A	P,P;A	M,(G)(P*1);a7:A	F,I;B(G)(I*1),I;T$8,F;A(F)(G*1),F;D	8(H),M;A	F,(G)(M*1);A	H,F;B	I,(G)(F*1);A	H,E
A E,r0+24(FP)
c
a8:A$28089048,E
A E,r0+24(FP)
c

TEXT ·Fn12385(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,V;A	F,(G)(V*1);D	4(F),N;A(N)(G*1),R;D(R)(I*1),X;D	8(X),X;A	X,X;U(X)(G*1),X;T	I,R;K	X,$12;S	a0;A	R,X;A(X)(G*1),R;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
B	V,72a;A	N,68a;D	8(F),X;A(X)(G*1),X;D(X)(I*1),d;D	8(d),d;A	d,d;U(d)(G*1),d;D(X)(I*1),g;J	d,d;S	a1
A	F,l1+12(FP)
A	R,64a;A	I,F;A	X,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn12090(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G
A	l1+12(FP),F
A	l0+8(FP),I
B	72a,V;A	68a,N;A	64a,R;A$28089048,g;a1:D	32(F),X;A(X)(G*1),X;D(X)(I*1),d;D	8(d),d;A	d,d;U(G)(d*1),H;D(X)(I*1),M;J	H,H;S	a2;A$1,(G)(d*1);a2:A	F,H;A	I,P;A	R,I;A	g,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn12382(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),F;A	68a,G;A(G)(F*1),G
A	l0+8(FP),H
D(H)(G*1),M;D	9(M),M;A	M,M;U(M)(F*1),M;T	H,G;J	M,M;Z	a3;A	G,G;A(F)(G*1),H;A(H)(F*1),M;D-1(M),P;A	P,(F)(H*1);K	M,$1;S	a3;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),F;a3:B	72a,G;A(F)(G*1),E;T$56,E
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn12389(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,V;B	V,72a;A	F,(G)(V*1);D	8(F),N;A	N,68a;D	32(F),R;A	R,64a;A(R)(G*1),X;D(X)(I*1),d;D	8(d),d;A	d,d;U(d)(G*1),d;A(N)(G*1),g;T	I,X;K	d,$12;S	a0;A	X,d;A(d)(G*1),X;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
D	16(I),G;D(g)(I*1),V;A	X,M;A	F,H;A	I,P;A	G,I;A	V,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn12390(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),F;A	68a,G;A(G)(F*1),G
A	l0+8(FP),H
D(G)(H*1),M;D	9(M),M;A	M,M;U(M)(F*1),M;T	H,G;J	M,M;Z	a1;A	G,G;A(G)(F*1),M;A(M)(F*1),P;D-1(P),V;A	V,(F)(M*1);K	P,$1;S	a1;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),F
A	l0+8(FP),H
a1:A	64a,G;A(F)(G*1),G;D(G)(H*1),M;D	9(M),M;A	M,M;U(F)(M*1),M;T	H,G;J	M,M;Z	a4;A	G,G;A(F)(G*1),H;A(F)(H*1),M;D-1(M),P;A	P,(F)(H*1);K	M,$1;S	a4;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:B	32(F),F;a4:B	72a,G;A(F)(G*1),E;T$56,E
A E,r0+16(FP)
c

TEXT ·Fn12485(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-16(M),P;A	P,80(E);A	I,P;B	P,64a;A	F,(G)(P*1);D	8(F),P;A(P)(G*1),P;A(P)(G*1),P;D	40(I),V;A(V)(G*1),H;D	12(F),V;T$4,I;T$-4,M;T(G)(V*1),H;A	P,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn12109(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a0;B	32(G),F;J	E,E;S	a3
A	l1+12(FP),H
T$4,H;A(F)(H*1),H
A	l0+8(FP),M
D(M)(H*1),P;D	9(P),P;A	P,P;U(F)(P*1),P;T	M,H;J	P,P;Z	a2;A	H,H;A(H)(F*1),M;A(M)(F*1),P;D-1(P),V;A	V,(F)(M*1);K	P,$1;S	a2;A(H)(F*1),I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;Z	a1;a0:W	E,E
A E,r0+16(FP)
c
a1:B	32(F),G;B	G,E;B	F,G;B	E,F;a2:B	64a,I;A(F)(I*1),F;Q	a4;a3:
A	l1+12(FP),I
D	4(I),H;A(F)(H*1),H
A	l0+8(FP),M
D(M)(H*1),P;A	P,P;B(F)(P*1),P;D(M)(H*1),H;D	8(H),H;A	H,H;A(H)(F*1),H;D	8(E),M;A	H,(F)(M*1);A	E,H;B	P,(F)(H*1);D	28(I),F;a4:A	60a,I;A	I,80(G);A	F,E
A E,r0+16(FP)
c

TEXT ·Fn12557(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a7;a0:
B	E,m+0(FP)
B	32(E),H;D-32(V),P;A	P,80(E);A	I,P;B	P,40a;A	F,(H)(P*1);D	8(F),V;D	4(F),N;A(N)(H*1),N;D(I)(N*1),R;D	8(R),R;A	R,R;U(R)(H*1),R;A(H)(V*1),V;T	I,N;K	R,$8;Z	a1;K	R,$10;S	a3;A	N,N;A(N)(H*1),N;D	16(N),R;U(R)(H*1),R;J	R,R;Z	a2;K	R,$8;S	a3;T$8,N;a1:A	N,N;A(N)(H*1),N;D	40(I),R;D	16(F),X;D	20(N),d;A(d)(H*1),d;T$44,d;r	H,d;C(d),d;B	64(E),g;A(V)(H*1),F;A(R)(H*1),V;A(X)(H*1),H;j	g,d;AA	a6;B	56(E),R;y$4,d;B(R)(d*1),X;B	8(R)(d*1),G;B	Ty8(SB),I;j	X,I;S	a5;B(G),P;D(V)(H*1),M;A	N,I;n$-16;O	P;n$16
B	m+0(FP),H
K	40(H),$0;S	a4;B	32(H),F;B	H,E;B	40a,P;B	F,H;Q	a3;a2:B E,(f);A I,8a;O ·gcasmFwdFn12084(SB)
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),H;B	F,E;B	40a,P;a3:A(H)(P*1),F;T$32,80(E);D	28(F),E
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c
a5:B	X,E;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn12665(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,H;B	H,48a;A	F,(G)(H*1);W	I,I;A$8449593,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),F
A	l1+12(FP),G
D	26(G),H;U(H)(F*1),H;J$6,H;S	a0
A	l0+8(FP),M
Q	a1;a0:D	8(G),H;A(H)(F*1),H
A	l0+8(FP),M
D(H)(M*1),P;D	9(P),P;A	P,P;U(P)(F*1),P;T	M,H;J	P,P;Z	a1;A	H,H;A(H)(F*1),P;A(P)(F*1),V;D-1(V),N;A	N,(F)(P*1);K	V,$1;S	a1;A(H)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),M
a1:D	25(G),H;U(H)(F*1),H;J$6,H;Z	a4;D	4(G),H;A(H)(F*1),H;D(H)(M*1),P;D	9(P),P;A	P,P;U(F)(P*1),P;T	M,H;J	P,P;Z	a4;A	H,H;A(F)(H*1),P;A(P)(F*1),V;D-1(V),N;A	N,(F)(P*1);K	V,$1;S	a4;A(F)(H*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:B	32(F),F
A	l1+12(FP),G
A	l0+8(FP),M
a4:T$12,G;A(G)(F*1),G;D(G)(M*1),G;D	8(G),G;A	G,G;A$0,(F)(G*1);B	48a,G;A(F)(G*1),E
A E,r0+16(FP)
c

TEXT ·Fn12668(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,H;B	H,48a;A	F,(G)(H*1);W	I,I;A$8859304,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),F
A	l1+12(FP),G
D	26(G),H;U(H)(F*1),H;J$6,H;S	a0
A	l0+8(FP),M
Q	a1;a0:D	8(G),H;A(H)(F*1),H
A	l0+8(FP),M
D(H)(M*1),P;D	9(P),P;A	P,P;U(P)(F*1),P;T	M,H;J	P,P;Z	a1;A	H,H;A(H)(F*1),P;A(P)(F*1),V;D-1(V),N;A	N,(F)(P*1);K	V,$1;S	a1;A(H)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),M
a1:D	25(G),H;U(H)(F*1),H;J$6,H;Z	a4;D	4(G),H;A(H)(F*1),H;D(H)(M*1),P;D	9(P),P;A	P,P;U(F)(P*1),P;T	M,H;J	P,P;Z	a4;A	H,H;A(F)(H*1),P;A(P)(F*1),V;D-1(V),N;A	N,(F)(P*1);K	V,$1;S	a4;A(F)(H*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:B	32(F),F
A	l1+12(FP),G
A	l0+8(FP),M
a4:T$12,G;A(G)(F*1),G;D(G)(M*1),G;D	8(G),G;A	G,G;A$0,(F)(G*1);B	48a,G;A(F)(G*1),E
A E,r0+16(FP)
c

TEXT ·Fn12740(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,H;B	H,56a;A	F,(G)(H*1);D	8(F),P;A	P,52a;A(P)(G*1),V;D(V)(I*1),N;D	8(N),N;A	N,N;U(N)(G*1),N;T	I,V;K	N,$6;Z	a1;K	N,$8;S	a0;T$12,F;A(F)(G*1),F;A	V,M;A(G)(M*1),M;T$16,M;A(M)(G*1),M;T	I,F;A	F,F;A	M,(G)(F*1);Q	a2;a0:W	I,I;A$8849976,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G
A	l0+8(FP),I
B	56a,H;A	52a,P;Q	a2;a1:
A	F,l1+12(FP)
A	V,H;A(G)(H*1),I;D	4(F),H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn12035(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),F
A	l1+12(FP),H
T$12,H;A(H)(F*1),H
A	l0+8(FP),M
T	M,H;A	H,H;A	E,(F)(H*1);B	G,E;A	M,I;B	56a,H;A	52a,P;B	F,G;a2:A(G)(P*1),F;D(I)(F*1),M;D	9(M),M;A	M,M;U(G)(M*1),M;T	I,F;J	M,M;Z	a5;A	F,F;A(G)(F*1),M;A(G)(M*1),P;D-1(P),V;A	V,(G)(M*1);K	P,$1;S	a5;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:B	32(F),G;B	56a,H;a5:A(G)(H*1),E;T$28,E
A E,r0+16(FP)
c

TEXT ·Fn12742(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,H;B	H,48a;A	F,(G)(H*1);D	8(F),P;A(P)(G*1),P;T	I,P;Q	a1;a0:A	P,V;A(G)(V*1),P;T$8,P;a1:D	8(P),V;U(G)(V*1),V;K	V,$6;AS	a3;K	V,$8;Z	a2;K	V,$10;Z	a0;Q	a5;a2:T$12,F;A(F)(G*1),F;A	P,M;A(G)(M*1),M;T$16,M;A(M)(G*1),M;T	I,F;A	F,F;A	M,(G)(F*1);Q	a8;a3:J	V,V;Z	a4;K	V,$6;S	a5
A	I,l0+8(FP)
A	F,l1+12(FP)
A	P,H;A(G)(H*1),I;D	4(F),H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn12035(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;B	32(G),G
A	l1+12(FP),F
T$12,F;A(F)(G*1),F
A	l0+8(FP),I
T	I,F;A	F,F;A	E,(G)(F*1);B	48a,H;Q	a8;a4:B E,(f);A I,8a;O ·gcasmFwdFn12086(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),G;B	·_consts+304(SB),H;A(G)(H*1),H;J	H,H;S	a9;a5:W	I,I;A$8849976,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;Z	a7;a6:W	E,E
A E,r0+16(FP)
c
a7:B	32(G),G;B	48a,H;a8:A(G)(H*1),E;T$28,E
A E,r0+16(FP)
c
a9:B	48a,F;A(F)(G*1),E
A E,r0+16(FP)
c

TEXT ·Fn12750(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,H;A	F,(G)(H*1);D	8(I),H;A(H)(G*1),G;A	G,56a;A$8,I;A$8990128,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),G
A	l1+12(FP),H
D	4(H),M;A(M)(G*1),M
A	l0+8(FP),I
D(I)(M*1),P;A	56a,F;J	F,F;S	a0;D(I)(M*1),M;D	9(M),M;A	M,M;U(G)(M*1),M;J	M,M;Z	a1;A	P,M;A(G)(M*1),P;A(P)(G*1),V;D-1(V),N;A	N,(G)(P*1);K	V,$1;S	a1;A(M)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;A	56a,F
A	l0+8(FP),I
Q	a1;a0:A	M,52a;A	P,60a;B E,(f);O ·gcasmFwdFn11437(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),G;A	E,H;B$111669149697,M;B	M,(G)(H*1);D	24(E),H;A$0,(G)(H*1);A	52a,H
A	l0+8(FP),I
D(I)(H*1),H;D	8(H),H;A	H,H;A(H)(G*1),H;D	16(E),M;A	H,(G)(M*1);A	60a,H;A	H,H;B(G)(H*1),H;D	8(E),M;B	H,(G)(M*1);A	56a,H;D	8(H),M;A$778,(G)(M*1);A	H,M;A	E,(G)(M*1);B	F,E;A	H,F;a1:B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn12748(SB)
B	m+0(FP),E
K	40(E),$0;S	a2
A	l0+8(FP),I
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn12476(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:
A E,r0+16(FP)
c

TEXT ·Fn12803(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	4(I),H;A(H)(G*1),H;D	12(F),M;D	4(F),P;A(P)(G*1),P;D(I)(P*1),V;D	8(V),V;A	V,V;A(V)(G*1),V;T(G)(M*1),H;D(I)(P*1),M;J	V,V;Z	a4;J$65280,V;S	a0;A	M,I;Q	a3;a0:U	R9B,I;K	I,$10;S	a1;A	M,I;A(I)(G*1),I;D	17(I),M;U(G)(M*1),M;T$8,I;J	M,M;Z	a3;Q	a2;a1:A	M,I;a2:A	I,P;A(G)(P*1),P;w(G)(P*1);a3:A	I,M;B(G)(M*1),M;T$8,I;A(I)(G*1),I;D	8(H),P;A	I,(G)(P*1);A	H,I;B	M,(G)(I*1);Q	a5;a4:
B	E,m+0(FP)
A	H,36a;A	I,H;B	H,40a;A	F,(G)(H*1);B E,(f);A I,8a;O ·gcasmFwdFn12084(SB)
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),G;A	36a,I;T$8,I;A$1,(G)(I*1);B	40a,I;A(I)(G*1),F;a5:D	28(F),E
A E,r0+16(FP)
c
a6:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn1284(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
D	28(I),G;r	32(E),G;K(G),$0;Z	a0;B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;S	a1
c
a0:
A	F,l1+12(FP)
B E,(f);O ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a1;B	32(F),G
A	l1+12(FP),I
D	8(I),H;A$775,(G)(H*1);A	I,H;A	E,(G)(H*1);B	·_consts+80(SB),H;A(H)(G*1),H;J	H,H;Z	a2;B	·_consts+88(SB),P;A(P)(G*1),P;z$5,H;Q	a4;a1:
c
a2:
c
a3:T$-32,H;T$32,P;a4:D	8(P),V;A	V,V;U(G)(V*1),V;J	V,V;Z	a6;A	P,V;A(V)(G*1),V;D-8(V),N;A	N,N;A(N)(G*1),N;J	N,N;Z	a6;A	P,68a;A	H,64a;T$8,V;T$4,N;A(G)(N*1),M;D	4(M),N;U(G)(N*1),N;A(G)(V*1),V;AI$6,N;AH	a5;A	M,N;w(G)(N*1);a5:B	F,E;B	V,F;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn11562(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G;B	E,F
A	l1+12(FP),I
A	64a,H;A	68a,P;a6:K	H,$32;S	a3;Q	a2

TEXT ·Fn12941(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,H;A	F,(G)(H*1);D	8(I),H;D	4(F),M;A(M)(G*1),M;D(I)(M*1),P;D	8(P),P;A	P,P;U(P)(G*1),P;A(H)(G*1),H;D(I)(M*1),V;J	P,P;S	a0
A	I,l0+8(FP)
A	H,36a;A	I,F;A	M,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn12090(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),G
A	l0+8(FP),I
A	36a,H;A$28089048,V;a0:D	8(V),M;A(M)(G*1),M;J$65280,M;S	a1;A	V,M;Q	a4;a1:U	DIB,M;K	M,$10;S	a2;A	V,M;A(G)(M*1),M;D	17(M),P;U(P)(G*1),P;T$8,M;J	P,P;Z	a4;Q	a3;a2:A	V,M;a3:A	M,P;A(G)(P*1),P;w(G)(P*1);a4:A	M,P;B(G)(P*1),P;T$8,M;A(M)(G*1),M;D	96(H),V;A	M,(G)(V*1);D	88(H),M;B	P,(G)(M*1);D	32(I),M;A(M)(G*1),M;B	·_consts+680(SB),P;A	M,(G)(P*1);A	H,I;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13221(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;A$1,E
A E,r0+16(FP)
c
a5:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn13236(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(H)(G*1),H;J	H,H;S	a3;D	16(I),H;A(H)(G*1),I;D	64(I),H;U(H)(G*1),H;J	H,H;S	a0;D	48(I),H;A(H)(G*1),H;J	H,H;Z	a0;D	136(I),H;A(H)(G*1),H;J	H,H;S	a0
A	F,l1+12(FP)
A	I,60a;B E,(f);A I,8a;O ·gcasmFwdFn13228(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G;A	60a,H;D	204(H),P;U(P)(G*1),V;AY$4,V;t	R9B,(G)(P*1)
A	l1+12(FP),F
A	H,I;a0:B	·_consts+304(SB),H;A(H)(G*1),H;J	H,H;S	a1;D	96(I),H;U(H)(G*1),P;J	P,P;Z	a2;D	88(I),E;A(E)(G*1),E;T$92,I;A(I)(G*1),I;A(H)(G*1),H;D	8(F),M;A	H,(G)(M*1);D	4(F),M;A	I,(G)(M*1);A	F,F;A	E,(G)(F*1);J$65280,H;Z	a1;A	E,E;w(G)(E*1);a1:
c
a2:W	I,I;A$9054217,F;W	M,M;B E,(f);A I,8a;A F,12a;B M,16a;O ·Fn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4
c
a3:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a5;a4:
c
a5:
c

TEXT ·Fn13246(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;D	48(I),G;A(G)(F*1),I;D	64(I),G;U(G)(F*1),G;J	G,G;S	a0;D	48(I),G;A(G)(F*1),G;J	G,G;Z	a0;D	136(I),G;A(G)(F*1),G;J	G,G;S	a0;A	I,44a;B E,(f);A I,8a;O ·gcasmFwdFn13228(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),F;A	44a,I;D	204(I),G;U(G)(F*1),H;AY$4,H;t	SIB,(F)(G*1);a0:D	136(I),G;A(F)(G*1),G;J	G,G;Z	a2;D	148(I),H;A(H)(F*1),M;J	M,M;Z	a6;Q	a3;a1:W	E,E
A E,r0+16(FP)
c
a2:D	56(I),E
A E,r0+16(FP)
c
a3:D	48(M),G;A(G)(F*1),F;J	F,F;Z	a4;A	M,I;Q	a2;a4:B E,(f);A I,8a;O ·gcasmFwdFn13227(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a1;A	E,I;Q	a2;a5:A	M,G;a6:D	136(G),M;A(M)(F*1),M;J	M,M;S	a5;D	148(G),M;A(M)(F*1),P;J	P,P;Z	a7;T$148,P;A$0,(F)(P*1);A$0,(F)(M*1);a7:A	I,(F)(M*1);A	G,(F)(H*1);A	G,M;Q	a3

TEXT ·Fn13372(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	80(E),G;A	G,76a;D-16(G),H;A	H,84a;A	H,80(E);B	·_consts+792(SB),M;A(F)(M*1),M;J	M,M;S	a0;B E,(f);O ·gcasmFwdFn11440(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),G;r	·_consts+792(SB),G;A	E,(G);A	E,I;A$9841,M;W	H,H;B	F,E;A	H,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13253(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),F;B	·_consts+792(SB),G;A(F)(G*1),M;A	76a,G
A	l0+8(FP),I
A	84a,H;a0:D	8(M),P;U(F)(P*1),P;A	I,V;AI$2,P;AH	a1;D	16(M),P;A(F)(P*1),P;T$12,M;A(F)(M*1),M;AY	I,M;D(P)(M*4),M;A	M,M;A(F)(M*1),M;K	M,$-1;S	a9;W	M,M;Q	a8;a1:D	20(M),P;A(F)(P*1),P;j	P,V;AA	a2;T$16,M;A	I,P;z$4,I;T(F)(M*1),I;D	8(I),M;U(F)(M*1),M;J	M,M;Z	a3;A	I,M;A	P,I;Q	a8;a2:A	I,P;a3:W	I,I;Q	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:J	I,I;Z	a6;A	I,I;A(F)(I*1),F;Q	a7;a6:B	V,88a;B E,(f);O ·gcasmFwdFn11440(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a4;A	E,80a;A	E,I;A$9842,M;W	H,H;B	F,E;A	H,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13253(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G;B	·_consts+792(SB),H;A(G)(H*1),I;A	76a,H;T$-8,H;A$13,(G)(H*1);A	84a,M;A	M,H;A	80a,P;A	P,(G)(H*1);B	88a,F;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn13300(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),F
A	l0+8(FP),I
T$16,I;AY$524288,(F)(I*1);B	G,E;A	76a,G;A	80a,F;a7:A	G,80(E);A	F,E
A E,r0+16(FP)
c
a8:A	I,P;A	M,I;Q	a5;a9:D(M)(P*1),N;D	16(N),N;A	N,N;B(F)(N*1),N;D(M)(P*1),R;j	N,V;S	aa;D(M)(P*1),N;D	24(N),N;A	N,N;A(F)(N*1),N;J	N,N;Z	ab;aa:D(M)(P*1),M;D	12(M),M;A	M,M;A(F)(M*1),M;K	M,$-1;S	a9;W	M,M;Q	a8;ab:A	I,P;A	R,I;Q	a5

TEXT ·Fn13670(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),P;A	96(E),V;A	P,N;u	V,P;K	P,$65536;AF	a0;O Hp5(SB);Q	af;a0:B	32(E),P;D-32(N),V;A	V,80(E);D	8(F),V;U(V)(P*1),V;K	V,$3;AD	a1;A$3,G;Q	ab;a1:S	a2;A$2,G;Q	ab;a2:K	V,$10;S	a5;A	F,V;A(V)(P*1),V;D	16(V),N;U(N)(P*1),N;K	N,$3;AD	a3;A$3,G;Q	ab;a3:S	a4;A$2,G;Q	ab;a4:D	8(V),F;Q	a6;a5:A	V,N;a6:
B	E,m+0(FP)
A	I,l0+8(FP)
K	N,$8;S	a8;A	F,V;A(V)(P*1),V;T$20,V;A(V)(P*1),V;T$92,V;A(V)(P*1),P;J	P,P;Z	a8;B	64(E),V;C	P,P;j	V,P;AA	ae;B	56(E),V;y$4,P;B(V)(P*1),N;B	8(V)(P*1),G;B	Ty7(SB),P;j	N,P;S	ad;A	F,52a;B(G),P;A	F,M;W	H,H;A	I,F;A$14,I;n$-24;O	P;n$24
B	m+0(FP),P
K	40(P),$0;S	a9;J	E,E;S	a7;B	P,E;Q	ac;a7:B	P,E;A	52a,F;a8:A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn13668(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	aa;a9:W	E,E
A E,r0+16(FP)
c
aa:B	32(F),P;J	E,E;A$3,G;A$2,I;v	I,G;B	F,E
A	l0+8(FP),I
ab:D	8(I),F;A	G,(P)(F*1);ac:T$32,80(E);W	E,E
A E,r0+16(FP)
c
ad:B	N,E;B	P,I;B	Ty1(SB),F;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn13999(SB),$96-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;r	·_consts+800(SB),G;A(G),G;J	G,G;AF	a0
A	F,l1+12(FP)
B	120(E),F;B	128(E),G;B	688(F),F;B	E,I;B	G,E;n$-40;O	F;n$40
B	m+0(FP),I
B	32(I),F;r	·_consts+800(SB),F;A	E,(F)
A	l1+12(FP),F
A	E,G;B	I,E;a0:B	120(E),H;B	128(E),M;B	32(H),H;NOTL	G;q	G,F;q$4095,F;B	E,I;B	M,E;n$-40;O	H;n$40
B	m+0(FP),E
A	80(E),F;A	F,72a;D-16(F),G;A	G,80(E);T$-4,F
A	l0+8(FP),I
A$28254700,M;A$28254704,H;A$1,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn14097(SB);C 32a,E
B	m+0(FP),I
B	32(I),G;K	E,$-1;S	a1;B	·_consts+168(SB),H;A$44,(G)(H*1);A$-1,E;Q	a3;a1:A	E,84a;B	·_consts+808(SB),F;A(G)(F*1),F;A	F,80a;B	I,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),I
B	104(I),F;B	112(I),G;B	192(F),F;A	80a,M;A	E,H;B	G,E;B	F,G;A	84a,F;n$-40;O	G;n$40;s	E,F;J	F,F;Z	a2
B	m+0(FP),I
B	32(I),G;r	·_consts+168(SB),G;A	F,(G);A$-1,E;Q	a3;a2:
B	m+0(FP),I
W	E,E;a3:A	E,76a;A	72a,G;A	G,80(I);B	120(I),G;B	128(I),E;B	32(G),G;A$-1,F;n$-40;O	G;n$40;A	76a,E
A E,r0+16(FP)
c

TEXT ·Fn14069(SB),$40-28
L
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
B	32(E),G;J	I,I;AT	a0;B	·_consts+816(SB),H;A(G)(H*1),H;K	H,I;AU	a1;J	I,I;a0:AF	a3;A$-1,E
A E,r0+24(FP)
c
a1:B	·_consts+824(SB),H;A(H)(G*1),H;J	H,H;Z	a3;D(I)(I*4),P;D(H)(P*4),V;A	V,V;A(V)(G*1),V;J	V,V;AT	a2;A	V,I;Q	a3;a2:D(H)(P*4),H;D	8(H),H;A	H,H;U(G)(H*1),H;K	H,$1;Z	a8;a3:AQ	F,F;AF	a4;A$28,E;Q	a5;a4:
B	E,m+0(FP)
B	104(E),G;B	112(E),H;B	104(G),G;B	F,M;A	I,F;B	E,I;B	H,E;O	G;s	E,G;J	G,G;Z	a6
B	m+0(FP),F
B	32(F),F;A	G,E;B	F,G;a5:r	·_consts+168(SB),G;A	E,(G);A$-1,E;Q	a7;a6:W	E,E;a7:
A E,r0+24(FP)
c
a8:B	·_consts+168(SB),F;A$8,(G)(F*1);A$-1,E
A E,r0+24(FP)
c

TEXT ·Fn14073(SB),$112-20
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);A$8511363,I;A$67108864,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14064(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;AF	a0;A$-1,E;Q	ae;a0:A	E,80a;B	G,E;A$8511363,I;A$67108864,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14064(SB);C 24a,E
B	m+0(FP),I
K	40(I),$0;S	a3;J	E,E;AT	a2;A	E,76a;B	32(I),G;B	·_consts+832(SB),H;A(G)(H*1),H;A	80a,F;K	F,H;AF	a1;B	·_consts+840(SB),H;A(G)(H*1),H;Q	a8;a1:J	H,H;A$64,M;v	H,M;Q	a5;a2:B	I,E;A	80a,I;B E,(f);A I,8a;O ·gcasmFwdFn37744(SB);C 16a,E;A$-1,E
A E,r0+16(FP)
c
a3:W	E,E
A E,r0+16(FP)
c
a4:T	M,M;a5:K	F,M;AF	a4;A	M,72a;B	·_consts+840(SB),H;A(G)(H*1),G;D(M)(M*2),F;z$2,F;B	I,E;A	G,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn38025(SB);C 16a,E
B	m+0(FP),I
B	32(I),G;J	E,E;S	a6;A	76a,E;A	80a,F;B$12884901888,N;W	H,H;Q	a9;a6:B	·_consts+832(SB),H;A(G)(H*1),H;A	72a,P;A	P,V;u	H,P;D(P)(P*2),M;z$2,M;J	M,M;Z	a7;A	E,64a;B	G,88a;D(H)(H*2),G;D(E)(G*4),G;B	I,E;A	G,I;W	F,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	64a,E;B	88a,G
B	m+0(FP),I
A	72a,V;a7:B	·_consts+832(SB),H;A	V,(G)(H*1);B	·_consts+840(SB),H;A	E,(G)(H*1);A	80a,F;A	E,H;A	76a,E;a8:D(F)(F*2),P;D(H)(P*4),V;A	V,V;B$12884901888,N;B	N,(G)(V*1);D(H)(P*4),R;D	8(R),R;A	R,R;A$6,(G)(R*1);D(H)(P*4),H;D	2(H),H;A	H,H;t$1,(G)(H*1);t$1,(G)(V*1);A$1,H;a9:J	H,H;Z	ab;B	·_consts+832(SB),H;A(G)(H*1),H;K	E,H;AT	aa;J	H,H;A$64,M;v	H,M;Q	ah;aa:B	·_consts+840(SB),H;A(G)(H*1),H;Q	ac;ab:B	I,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),E
A	76a,I;B E,(f);A I,8a;O ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),F
B	32(F),F;r	·_consts+168(SB),F;A$48,(F);A$-1,E
A E,r0+16(FP)
c
ac:D(E)(E*2),P;D(H)(P*4),V;A	V,V;B	N,(G)(V*1);D(H)(P*4),N;D	8(N),N;A	N,N;A$6,(G)(N*1);D(H)(P*4),H;D	2(H),H;A	H,H;t$1,(G)(H*1);t$1,(G)(V*1);A$1,G;ad:J	G,G;Z	ab;B	120(I),G;B	128(I),H;B	336(G),G;A	E,M;B	H,E;n$-32;O	G;n$32;J	E,E;S	af
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
D	4(G),I;A	76a,H;A	H,(F)(I*1);A	G,G;A	80a,I;A	I,(F)(G*1);W	E,E;ae:
A E,r0+16(FP)
c
af:A	E,84a
B	m+0(FP),E
A	80a,I;B E,(f);A I,8a;O ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),E
A	76a,I;B E,(f);A I,8a;O ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),F
B	32(F),F;r	·_consts+168(SB),F;A	84a,G;A	G,(F);A$-1,E
A E,r0+16(FP)
c
ag:T	M,M;ah:K	E,M;AF	ag;A	M,68a;B	·_consts+840(SB),H;A(G)(H*1),G;D(M)(M*2),F;z$2,F;B	I,E;A	G,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn38025(SB);C 16a,E;J	E,E;S	ai;A	76a,E;A	80a,F
B	m+0(FP),I
W	G,G;Q	ad;ai:
B	m+0(FP),I
B	32(I),G;B	·_consts+832(SB),H;A(G)(H*1),H;A	68a,P;A	P,V;u	H,P;D(P)(P*2),M;z$2,M;J	M,M;Z	aj;A	E,60a;B	G,96a;D(H)(H*2),G;D(E)(G*4),G;B	I,E;A	G,I;W	F,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	60a,E;B	96a,G
B	m+0(FP),I
A	68a,V;aj:B	·_consts+832(SB),P;A	V,(G)(P*1);B	·_consts+840(SB),P;A	E,(G)(P*1);A	80a,F;B$12884901888,N;A	E,H;A	76a,E;Q	ac

TEXT ·Fn14328(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	80(E),G;A	G,68a;T$-32,G;A	G,64a;A	G,80(E);D	16(I),G;A	G,76a;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn13602(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;A	76a,H;A(H)(G*1),P;D	24(E),V;A$0,(G)(V*1);D	24(P),V;A(V)(G*1),V;J	V,V;Z	a7;D	19(P),N;U(N)(G*1),N;AI$1,N;AD	a0;D	216(P),N;A(N)(G*1),N;J	N,N;S	a1;a0:D	32(P),N;Q	a2;a1:B	·_consts+136(SB),R;A(R)(G*1),R;T	N,R;A	R,R;A(R)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	V,R;z$4,V;A	P,P;U(P)(G*1),P;D	32(E),X;T	N,V;K	P,$1;S	ak;A	R,P;q$3,R;J	R,R;S	ai;Q	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:AC	P;q$268435455,P;K	P,$3;AH	a7;Q	a6;a5:T$64,X;A	P,N;a6:D	8(N),P;B(P)(G*1),P;D	8(X),R;B	P,(G)(R*1);A	N,P;B(P)(G*1),P;A	X,R;B	P,(G)(R*1);D	24(N),P;A	P,P;B(P)(G*1),P;D	24(X),R;A	R,R;B	P,(G)(R*1);D	16(N),P;A	P,P;B(P)(G*1),P;D	16(X),R;A	R,R;B	P,(G)(R*1);D	40(N),P;A	P,P;B(P)(G*1),P;D	40(X),R;A	R,R;B	P,(G)(R*1);D	32(N),P;A	P,P;B(P)(G*1),P;D	32(X),R;A	R,R;B	P,(G)(R*1);D	48(N),P;A	P,P;B(P)(G*1),P;D	48(X),R;A	R,R;B	P,(G)(R*1);D	56(N),P;A	P,P;B(P)(G*1),P;D	56(X),R;A	R,R;B	P,(G)(R*1);D	64(N),P;K	P,V;S	a5;a7:A	E,60a;B	·_consts+848(SB),P;A(P)(G*1),P;J	P,P;Z	aa
A	l0+8(FP),V
D	8(V),N;D	8(P),R;U(R)(G*1),R;A(N)(G*1),N;AI$2,R;AH	a8;D	16(P),R;A(G)(R*1),R;T$12,P;A(P)(G*1),P;AY	N,P;D(R)(P*4),P;A	P,P;A(P)(G*1),P;K	P,$-1;S	ae;W	N,N;Q	ad;a8:D	20(P),R;A(G)(R*1),R;j	R,N;AA	a9;T$16,P;z$4,N;T(G)(P*1),N;D	8(N),P;U(P)(G*1),P;J	P,P;S	ad;a9:W	I,I;Q	ac;aa:A(G)(H*1),H;T$4,H;A(H)(G*1),H;A	64a,M;A	M,P;T$20,H;A	H,(G)(P*1);B	F,E;W	I,I;A$9037217,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;ab:A	68a,F;A	F,80(G);A	60a,E
A E,r0+16(FP)
c
ac:J	I,I;Z	aa;A	I,H;B(H)(G*1),H;A	68a,I;D-8(I),M;B$0,(G)(M*1);T$-8,I;A	I,72a;B	F,E;B	H,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn14317(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A	68a,M;T$-24,M;A$-1,I;A	72a,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14307(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	ab;B	32(G),H;A	68a,M;T$-24,M;B(M)(H*1),F;B	G,E;A	60a,I;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn14324(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;S	a3;A	60a,I
A	l0+8(FP),F
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13604(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;Q	ab;ad:A	N,I;Q	ac;ae:D(P)(R*1),X;D	16(X),X;A	X,X;B(G)(X*1),X;D(P)(R*1),d;j	X,N;S	af;D(P)(R*1),X;D	24(X),X;A	X,X;A(X)(G*1),X;J	X,X;Z	ag;af:D(P)(R*1),P;D	12(P),P;A	P,P;A(P)(G*1),P;K	P,$-1;S	ae;W	N,N;Q	ad;ag:A	d,I;Q	ac;ah:AC	R;ai:D	8(N),d;B(d)(G*1),d;D	8(X),g;B	d,(G)(g*1);A	N,d;B(d)(G*1),d;A	X,g;B	d,(G)(g*1);T$16,X;T$16,N;K	R,$1;S	ah;Q	a4;aj:T$16,X;A	P,N;ak:D	4(N),P;A	P,P;A(P)(G*1),P;A	N,R;A(R)(G*1),R;D	8(N),d;A	d,d;A(d)(G*1),d;D	8(X),g;A	g,g;A	d,(G)(g*1);D	4(X),g;A	g,g;A	P,(G)(g*1);A	X,P;A	R,(G)(P*1);J$65280,d;Z	al;A	R,P;w(G)(P*1);al:D	12(N),P;A	P,P;A(P)(G*1),P;D	12(X),R;A	R,R;A	P,(G)(R*1);D	16(N),P;K	P,V;S	aj;Q	a7

TEXT ·Fn14334(SB),$104-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,H;A(H)(G*1),H;T$16,H;A(H)(G*1),H;A	H,84a;T$4,H;A(H)(G*1),F;D	16(F),H;A(H)(G*1),M;T$20,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14319(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;S	a1
A	l1+12(FP),I
W	F,F;A	F,M;A	F,H;A	F,P;A	F,V;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn11607(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),H;B	·_consts+480(SB),P;A(P)(H*1),P;A	84a,V;K	P,V;Z	a2;D	16(P),N;U(H)(N*1),N;AI$0,N;AD	a7;D	312(V),N;A(N)(H*1),N;J	N,N;Z	a0;T$328,V;A(V)(H*1),V;AC	N;Q	aa;a0:W	N,N;Q	a8;a1:
c
a2:AY$2,E;a3:A	E,76a
A	l0+8(FP),I
A	I,P;B	P,88a;A(P)(H*1),V;J	V,V;S	a4;A$1,N;Q	a5;a4:D	16(V),N;A(N)(H*1),N;w	N;D	4(I),R;A(R)(H*1),R;K	R,N;AN	a6;a5:A	N,80a;B	G,E;A	N,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13743(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),H;B	88a,E;A(E)(H*1),V;B	E,P;A	80a,N;A	76a,E;a6:D(N)(V*1),F;D	19(F),F;A	F,F;t	AL,(H)(F*1);A(H)(P*1),E;T$16,E;A	N,(H)(E*1)
c
a7:T$8,V;A(V)(H*1),V;K	V,P;AV	R10B;U	R10B,N;Z	a8;J	V,V;S	a7;a8:J	N,N;Z	a3;Q	a2;a9:T$4,V;AC	N;aa:A	V,R;A(R)(H*1),R;K	R,P;AV	R11B;U	R11B,R;Z	ab;J	N,N;S	a9;A	R,N;Q	a8;ab:A	R,N;Q	a8

TEXT ·Fn14349(SB),$96-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,64a;D-32(H),M;A	M,80(E);D	4(I),M;A(M)(G*1),M;A	M,68a;D-8(H),P;B$0,(G)(P*1);A	M,M;B	M,80a;B(M)(G*1),F;D-8(H),I;A	I,76a;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn14317(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G;A	68a,P;D	20(P),V;A(V)(G*1),N;J	N,N;Z	a0;D	24(P),R;A(G)(R*1),R;D	24(N),X;A	R,(G)(X*1);Q	a1;a0:D	24(P),R;B	·_consts+856(SB),X;A(G)(X*1),d;A(G)(R*1),R;K	d,P;S	a1;A	R,(G)(X*1);a1:J	R,R;Z	a2;T$20,R;A	N,(G)(R*1);a2:B$0,(G)(V*1);A	64a,H;T$-24,H;A	H,72a
A	l0+8(FP),I
A$-6,F;A	76a,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn14347(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;A	E,60a;B	G,E;A	72a,I;B E,(f);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),I
K	40(I),$0;S	a3;B	32(I),G;B	80a,H;B(H)(G*1),F;B	120(I),G;B	128(I),E;B	272(G),G;n$-32;O	G;n$32
B	m+0(FP),E
A	68a,I;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:A	64a,F;A	F,80(G);A	60a,E;AC	E
A E,r0+16(FP)
c

TEXT ·Fn1438(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AJ	AL,(E);J	I,I;S	a0;W	G,G;Q	a2;a0:B	32(E),G;A	I,H;A(H)(G*1),H;J	H,H;S	a1;W	G,G;Q	a2;a1:A	H,H;A(H)(G*1),G;a2:
B	E,m+0(FP)
J	G,G;S	a3;A$11,I;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;A$-1,E
A E,r0+24(FP)
c
a3:
A	F,l1+12(FP)
A	G,I;A	M,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15439(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a5;J	E,E;Z	a7;A	E,52a;A	E,I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,60a;D	28(E),I;q$-8,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a5;B	32(F),H;D	16(E),P;A	60a,M;A	M,(H)(P*1);D	8(E),P;B$0,(H)(P*1);A	E,P;B$94489280513,V;B	V,(H)(P*1);J	M,M;Z	a4;A	E,56a;B	H,64a;D	20(E),I;B	F,E;A	52a,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	56a,E
B	m+0(FP),F
B	64a,H;A	60a,M;a4:
A	l1+12(FP),P
A	P,V;A	E,(H)(V*1);D(E)(M*1),M;D	20(M),M;A	M,M;t$0,(H)(M*1);D	8(P),M;A$262,(H)(M*1);B	·_consts+96(SB),M;r	M,H;C(H),H;B	64(F),M;j	M,H;AA	a9;B	56(F),M;y$4,H;B(M)(H*1),E;B	8(M)(H*1),G;B	Ty4(SB),I;j	E,I;S	a8;B(G),H;B	F,E;A	52a,I;n$-24;O	H;n$24
B	m+0(FP),F
K	40(F),$0;Z	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:W	E,E
A E,r0+24(FP)
c
a7:B	32(G),F
A	l1+12(FP),G
D	8(G),I;A$6,(F)(I*1);B	·_consts+104(SB),I;A(I)(F*1),I;A	G,G;A	I,(F)(G*1);W	E,E
A E,r0+24(FP)
c
a8:B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);AE	E,E

TEXT ·Fn14528(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;A$27832384,V;Q	a1;a0:T$256,V;a1:D-96(V),N;A	N,R;A(R)(G*1),R;K	R,M;Z	a2;D-64(V),N;A	N,R;A(R)(G*1),R;K	R,M;Z	a4;D-32(V),N;A	N,R;A(R)(G*1),R;K	R,M;Z	a4;A	V,N;A(N)(G*1),N;K	N,M;Z	a3;D	32(V),N;A	N,R;A(R)(G*1),R;K	R,M;Z	a4;D	64(V),N;A	N,R;A(R)(G*1),R;K	R,M;Z	a4;D	96(V),N;A	N,R;A(R)(G*1),R;K	R,M;Z	a4;D	128(V),N;A	N,R;A(R)(G*1),R;K	R,M;Z	a4;D	160(V),N;K	N,$27837152;AH	a0;W	N,N;Q	a4;a2:A	N,V;a3:A	V,N;a4:
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,72a;A	N,H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn14731(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a5;A	E,68a
A	l4+24(FP),V
J	V,V;A$627,H;A$628,V;v	V,H
A	l3+20(FP),V
J	V,V;A$617,V;v	V,H
A	l0+8(FP),I
A	l1+12(FP),F
A	E,M;W	P,P;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn14607(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),H;B	·_consts+864(SB),M
A	l0+8(FP),P
T	P,M;A(M)(H*1),I;A	68a,M;D	32(M),V;A	I,N;A(N)(H*1),N;T$8,N;r	H,N;C(N),N;B	64(E),R;A(V)(H*1),F;j	R,N;AA	ac;B	56(E),H;y$4,N;B(N)(H*1),V;B	8(N)(H*1),G;B	Ty9(SB),H;j	V,H;S	ab;B(G),H;n$-32;O	H;n$32
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),H;B	·_consts+864(SB),M
A	l0+8(FP),P
T	P,M;A(M)(H*1),I;A	I,M;A(M)(H*1),M;T$8,M;r	M,H;C(H),H;B	64(E),M;j	M,H;AA	aa;B	56(E),M;y$4,H;B(H)(M*1),V;B	8(H)(M*1),G;B	Ty9(SB),H;j	V,H;S	a9;B(G),H;A	68a,F;n$-32;O	H;n$32
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),H
A	l1+12(FP),M
D	60(M),P;A$1,(H)(P*1);D	44(M),P;A$5,(H)(P*1);D	28(M),P;A(P)(H*1),V;A	72a,N;A	N,(H)(P*1);D	24(M),P;A	V,(H)(P*1);B	·_consts+864(SB),P
A	l0+8(FP),V
T	V,P;A(P)(H*1),I;T$32,M;A	I,P;A(P)(H*1),P;T$8,P;r	H,P;C(P),P;B	64(E),R;A(M)(H*1),F;j	R,P;AA	a8;B	56(E),H;y$4,P;B(P)(H*1),R;B	8(P)(H*1),G;B	Ty9(SB),H;j	R,H;S	a7;A	M,76a;B(G),H;n$-32;O	H;n$32
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),G;B	·_consts+864(SB),H
A	l0+8(FP),M
T	M,H;A(H)(G*1),I;A	72a,H;T$4,H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn14437(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:
c
a6:B	32(G),F;A	76a,G;A	E,(F)(G*1)
c
a7:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);AE	E,E

TEXT ·Fn14683(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;B	32(E),M;K	H,$65536;AT	a0;D-32(P),H;A	H,80(E);J	F,F;Z	a2
B	E,m+0(FP)
A	I,l0+8(FP)
Q	a4;a0:O Hp5(SB);a1:AE	E,E;Q	a1;a2:T$32,80(E)
c
a3:A	H,F;a4:A	F,48a;D	28(F),H;A(H)(M*1),P;J	P,P;Z	ac;A	P,P;A(P)(M*1),P;K	P,$49;S	a5;A$33,G;Q	a6;a5:K	P,$8;S	ac;A$102,G;a6:A$27832384,P;Q	a8;a7:T$256,P;a8:D-96(P),V;A	V,N;A(N)(M*1),N;K	N,G;Z	a9;D-64(P),V;A	V,N;A(N)(M*1),N;K	N,G;Z	ab;D-32(P),V;A	V,N;A(N)(M*1),N;K	N,G;Z	ab;A	P,V;A(V)(M*1),V;K	V,G;Z	aa;D	32(P),V;A	V,N;A(N)(M*1),N;K	N,G;Z	ab;D	64(P),V;A	V,N;A(N)(M*1),N;K	N,G;Z	ab;D	96(P),V;A	V,N;A(N)(M*1),N;K	N,G;Z	ab;D	128(P),V;A	V,N;A(N)(M*1),N;K	N,G;Z	ab;D	160(P),V;K	V,$27837152;AH	a7;W	V,V;Q	ab;a9:A	V,P;aa:A	P,V;ab:B	·_consts+864(SB),P;T	I,P;A(M)(P*1),P;D	32(F),N;A	P,R;A(R)(M*1),R;T$8,R;r	M,R;C(R),R;B	64(E),X;A(N)(M*1),M;j	X,R;AA	ag;B	56(E),X;y$4,R;B(X)(R*1),d;B	8(X)(R*1),G;B	Ty9(SB),R;j	d,R;S	af;A	H,60a;A	N,56a;A	V,52a;B(G),H;A	P,I;A	M,F;n$-24;O	H;n$24
B	m+0(FP),E
K	40(E),$0;S	ae;B	32(E),G;B	·_consts+864(SB),H
A	l0+8(FP),M
T	M,H;A(H)(G*1),I;A	52a,H;T$4,H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn14437(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	ae;B	32(G),M;A	60a,H;A	52a,P;A	P,(M)(H*1);A	56a,H;A	E,(M)(H*1);B	G,E;A	48a,F
A	l0+8(FP),I
ac:D	12(F),H;A(H)(M*1),H;J	H,H;Z	ad;A	H,F;B E,(f);A I,8a;A F,12a;O ·Fn14683(SB)
B	m+0(FP),E
K	40(E),$0;S	ae;B	32(E),M;A	48a,F
A	l0+8(FP),I
ad:D	8(F),H;A(H)(M*1),H;J	H,H;S	a3;Q	a2;ae:
c
af:B	d,E;B	R,I;B	Ty1(SB),F;O	Tsig(SB);ag:O	Tbnd(SB);AE	E,E

TEXT ·Fn14686(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	96(E),H;A	G,M;u	H,G;B	32(E),H;K	G,$65536;AT	a0;D-32(M),G;A	G,80(E);J	F,F;Z	a2
B	E,m+0(FP)
A	I,l0+8(FP)
D	68(I),G;A(G)(H*1),G;A	G,40a;Q	a4;a0:O Hp5(SB);a1:AE	E,E;Q	a1;a2:T$32,80(E)
c
a3:B	32(G),H;A	40a,G
A	l0+8(FP),I
A	E,F
B	m+0(FP),E
a4:D	44(F),M;A(H)(M*1),M;K	M,$9;S	a7;D	84(G),M;D	36(F),P;A(P)(H*1),P;T(H)(M*1),P;J	P,P;S	a5;A$-1,M;Q	ab;a5:A	P,M;U(H)(M*1),M;B	·_consts+872(SB),V;U(V)(H*1),V;K	V,M;S	a6;D	1(P),V;A$2,N;A$8866694,R;Q	aq;a6:A$2,N;Q	a9;a7:D	12(F),M;A(M)(H*1),M;J	M,M;Z	a8;A	F,44a;A	M,F;B E,(f);A I,8a;A F,12a;O ·Fn14686(SB)
B	m+0(FP),E
K	40(E),$0;S	af;B	32(E),H;A	44a,F;A	40a,G
A	l0+8(FP),I
a8:D	8(F),M;A(M)(H*1),M;J	M,M;Z	a2;A	M,F;Q	a4;a9:J	N,N;S	aa;W	M,M;Q	ab;aa:AP	R9B,V;AP	DIB,M;K	M,V;A$-1,M;A$1,V;AZ	V,M;ab:J	M,M;S	ae;J	P,P;Z	ad;A	P,M;U(H)(M*1),M;B	·_consts+880(SB),V;U(V)(H*1),V;K	V,M;S	ac;w	P;A$7,V;A$8792071,N;Q	am;ac:A$7,H;Q	aj;ad:A$-1,H;Q	ah;ae:B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn14530(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	af;J	E,E;S	a3;Q	ag;af:
c
ag:B	G,E;Q	a2;ah:J	H,H;Z	ae;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn14687(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	af;J	E,E;Z	ai;B	32(G),H;A	40a,G
A	l0+8(FP),I
A	E,F
B	m+0(FP),E
Q	a4;ai:B	G,E;Q	a2;aj:J	H,H;S	ak;W	H,H;Q	ah;ak:AP	R9B,H;AP	DIB,M;K	M,H;A$-1,H;A$1,M;AZ	M,H;Q	ah;al:w	P;w	N;A	R,M;am:J	M,M;Z	ao;J	V,V;Z	an;A	N,M;U(M)(H*1),M;A	P,R;U(R)(H*1),R;AC	V;K	R,M;Z	al;A	V,H;A	M,V;A	R,M;Q	aj;an:A$1,M;W	H,H;Q	ah;ao:A$1,M;W	H,H;Q	ah;ap:w	V;w	R;A	X,M;aq:J	M,M;Z	as;J	N,N;Z	ar;A	R,M;U(M)(H*1),M;A	V,X;U(X)(H*1),X;AC	N;K	X,M;Z	ap;A	M,V;A	X,M;Q	a9;ar:A$1,V;W	M,M;Q	ab;as:A$1,V;W	M,M;Q	ab

TEXT ·Fn14690(SB),$136-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;J	I,I;Z	a2;D	12(I),H;A(G)(H*1),H;J	H,H;Z	a2;a0:D	28(H),M;A(M)(G*1),M;J	M,M;Z	a1;A	M,M;A(M)(G*1),M;K	M,$48;Z	a3;a1:T$8,H;A(H)(G*1),H;J	H,H;S	a0;a2:W	H,H;a3:
B	E,m+0(FP)
J	H,H;S	a4;J	I,I;Q	a7;a4:T$20,H;A(H)(G*1),H;J	H,H;Z	a5
A	I,l0+8(FP)
Q	bi;a5:W	F,F;a6:J	F,F;S	a8;J	I,I;a7:Z	ac;D	12(I),F;A(G)(F*1),F;J	F,F;Z	ac;Q	a9;a8:A$1,E
A E,r0+16(FP)
c
a9:D	28(F),H;A(G)(H*1),H;J	H,H;Z	aa;A	H,H;A(G)(H*1),H;K	H,$48;Z	ab;aa:T$8,F;A(G)(F*1),F;J	F,F;S	a9;Q	ac;ab:T$12,F;A(G)(F*1),F;J	F,F;S	bg;ac:W	F,F;ad:J	F,F;Z	ae;T$12,F;A(G)(F*1),F;J	F,F;Z	ae;Q	af;ae:W	E,E
A E,r0+16(FP)
c
af:D	28(F),H;A(G)(H*1),H;J	H,H;Z	b1;A	H,H;A(H)(G*1),H;K	H,$68;S	b1;D	20(F),H;A(H)(G*1),M;J	M,M;S	bd;ag:W	I,I;ah:J	I,I;Z	b1;D	24(I),M;A(G)(M*1),M;J	M,M;Z	b1;A	F,80a;A	H,124a;A	M,72a;A	M,F;r	G,F;AP(F),I;A	I,120a;B E,(f);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,E;A	E,104a
B	m+0(FP),E
B	32(E),F;r	·_consts+888(SB),F;AP(F),I;B E,(f);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	104a,H;K	E,H;S	ai;A	120a,E;A$8642778,I;A	72a,H;Q	bb;ai:A	72a,E;A$8642778,I;aj:A	E,H;r	G,H;AP(H),H;A	I,M;r	G,M;AP(M),M;K	M,H;A$-1,H;A$1,E;An	E,H;ak:J	H,H;Z	al;B	F,E;A	80a,F;Q	b1;al:A	124a,H;A(G)(H*1),H;J	H,H;S	b7;am:W	I,I;an:J	I,I;S	ao;B	F,E;A	80a,F;Q	b1;ao:D	24(I),H;A(G)(H*1),I;J	I,I;S	ap;B	F,E;A	80a,F;Q	b1;ap:A	I,84a;A	I,H;U(G)(H*1),H;J	H,H;S	aq;W	H,H;Q	ar;aq:w	I;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;D	1(E),H;A$1,E;A	84a,I;ar:B	·_consts+896(SB),M;U(M)(G*1),M;J	M,M;S	as;W	M,M;Q	at;as:A	H,60a;B	F,E;A$8504968,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;D	1(E),H;A$1,E;A	84a,I;A	H,M;A	60a,H;at:u	M,H;J	H,H;AF	au;W	I,I;Q	b0;au:A	M,68a;A	H,88a;D	1(I),P;W	E,E;Q	aw;av:A	56a,P;w	P;A	84a,I;A	H,E;aw:A	E,52a;A	P,56a;D(E)(I*1),H;A	H,64a;A	H,H;r	H,G;AP(G),I;A	I,120a;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,E;A	E,96a
B	m+0(FP),E
B	32(E),F;r	·_consts+896(SB),F;AP(F),I;B E,(f);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	96a,H;K	E,H;S	ax;A	120a,E;A	68a,I;A$8504968,H;A	56a,M;Q	b4;ax:A	68a,E;ay:J	E,E;Z	az;A	52a,H;w	H;A	88a,M;D	1(M),P;K	P,H;S	av;A$1,E;W	I,I;Q	b0;az:A$1,E;A	64a,I;b0:J	I,I;S	b2;B	F,E;A	80a,F;b1:T$8,F;A(F)(G*1),F;J	F,F;S	af;Q	ae;b2:
A E,r0+16(FP)
c
b3:A	44a,M;w	M;A	116a,P;w	P;A	120a,E;A	F,I;B	H,G;A	P,H
B	m+0(FP),F
b4:U	AL,P;J	P,P;Z	b6;J	I,I;Z	b5;A	H,116a;A	M,44a;A	I,48a;A	M,H;r	H,G;AP(G),I;A	I,120a;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,E;A	E,92a;A	116a,F;A	F,F
B	m+0(FP),E
r	32(E),F;AP(F),I;B E,(f);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,E;A	48a,F;AC	F
B	m+0(FP),G
B	32(G),H;A	92a,M;K	E,M;Z	b3;A	F,E;B	H,G
B	m+0(FP),F
Q	ay;b5:A$1,E;A	64a,I;Q	b0;b6:A$1,E;A	64a,I;Q	b0;b7:D	4(H),M;A(G)(M*1),M;J	M,M;Z	b8;A	M,M;A(G)(M*1),M;K	M,$36;Z	b9;b8:A	H,H;A(G)(H*1),H;J	H,H;S	b7;Q	am;b9:A	H,I;Q	an;ba:A	120a,E;A	108a,I;A	112a,H;bb:U	AL,M;J	M,M;Z	bc;A	I,108a;w	H;A	H,112a;A	H,H;r	H,G;AP(G),I;A	I,120a;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,E;A	E,100a;A	108a,F;w	F;A	F,108a;A	F,F
B	m+0(FP),E
r	32(E),F;AP(F),I;B E,(f);A I,8a;O ·gcasmFwdFn14713(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	100a,H;K	E,H;Z	ba;A	112a,E;A	108a,I;Q	aj;bc:A$1,E;W	H,H;Q	ak;bd:D	4(M),P;A(P)(G*1),P;J	P,P;Z	be;A	P,P;A(P)(G*1),P;K	P,$87;Z	bf;be:A	M,M;A(G)(M*1),M;J	M,M;S	bd;Q	ag;bf:A	M,I;Q	ah;bg:D	28(F),H;A(G)(H*1),H;J	H,H;Z	bh;A	H,H;A(G)(H*1),H;K	H,$46;Z	ad;bh:T$8,F;A(G)(F*1),F;J	F,F;S	bg;Q	ac;bi:D	20(H),M;A(M)(G*1),M;J	M,M;Z	bj;A	H,76a;A	M,I;A$8707415,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn14443(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	bk;B	G,E
A	l0+8(FP),I
B	H,G;A	76a,H;bj:A	H,H;A(G)(H*1),H;J	H,H;S	bi;Q	a5;bk:B	G,E
A	l0+8(FP),I
A	76a,F;B	H,G;Q	a6

TEXT ·Fn14764(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),G;A	96(E),P;A	G,V;u	P,G;B	32(E),P;K	G,$65536;AF	a0;O Hp5(SB);Q	ac;a0:D-32(V),G;A	G,80(E);J	I,I;S	a1;W	F,F;Q	a9;a1:J	F,F;S	a2;W	F,F;Q	a9;a2:J	M,M;S	a3;W	F,F;Q	a9;a3:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
D	312(I),G;A(G)(P*1),G;D	300(I),V;A(V)(P*1),H;A	M,F;A	G,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn14470(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;A	E,60a;B	32(G),P;B	·_consts+904(SB),V
A	l0+8(FP),I
T	I,V;A	E,(P)(V*1);D	472(I),V;A(V)(P*1),V;J	V,V;Z	a4;D	464(I),V;A(V)(P*1),P;J	P,P;Z	a5;a4:B	G,E;W	F,F;A	F,M
A	l1+12(FP),H
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn14484(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;Q	a6;a5:B	G,E;W	F,F;A	F,M
A	l1+12(FP),H
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn14503(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;a6:
A	l0+8(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn14481(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;B	32(E),H;B	·_consts+904(SB),M
A	l0+8(FP),P
T	P,M;A$0,(H)(M*1);B	·_consts+864(SB),M;T	P,M;A(M)(H*1),I;A	I,M;A(M)(H*1),M;T$8,M;r	M,H;C(H),H;B	64(E),M;j	M,H;AA	ab;B	56(E),M;y$4,H;B(M)(H*1),P;B	8(M)(H*1),G;B	Ty9(SB),H;j	P,H;S	aa;B(G),H;A	60a,F;n$-32;O	H;n$32
B	m+0(FP),H
K	40(H),$0;Z	a8;a7:W	E,E
A E,r0+24(FP)
c
a8:B	H,E;A$1,F;a9:T$32,80(E);A	F,E
A E,r0+24(FP)
c
aa:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn14800(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;D	1(I),H;U(H)(G*1),H;K	M,H;AN	a1;J	M,M;Z	a0;D	8(I),H;A	F,E;W	P,P;W	V,V;Q	a6;a0:W	E,E;W	H,H;Q	a3;a1:W	E,E;a2:
A E,r0+24(FP)
c
a3:D(F)(E*4),F;A	F,F;A(F)(G*1),F;D(I)(E*4),I;D	4(I),I;A	I,I;U(I)(G*1),G;J	F,F;Ac	CL;U	CL,F;J	G,G;AV	DL;U	DL,G;q	F,G;AY	G,H;a4:J	H,H;AV	CL;U	CL,E;Q	a2;a5:T$8,H;T$8,F;A	N,V;a6:A	H,N;U(N)(G*1),N;D	4(F),R;A	R,R;A(R)(G*1),R;D-4(H),X;A	X,X;U(X)(G*1),X;A	F,d;A(d)(G*1),d;T$2,P;D	1(M),g;q$-2,g;J	R,R;Ac	R11B;U	R11B,R;J	d,d;Ac	R13B;U	R13B,d;J	N,N;AV	R10B;U	R10B,N;q	R,N;J	X,X;AV	R11B;U	R11B,R;q	d,R;AY	R,V;AY	V,N;K	g,P;S	a5;AI$0,M;AD	a7;A	N,H;Q	a4;a7:A	E,F;A	P,E;A	N,H;Q	a3

TEXT ·Fn15010(SB),$40-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;A	96(E),M;A	H,P;u	M,H;B	32(E),M;K	H,$65536;AF	a0;O Hp5(SB);Q	af;a0:D-32(P),H;A	H,80(E);J	I,I;S	a1;A$-2,F;Q	aa;a1:D	32(I),H;A(H)(M*1),H;J	H,H;S	a2;A$-2,F;Q	aa;a2:D	36(I),H;A(H)(M*1),P;J	P,P;S	a3;A$-2,F;Q	aa;a3:D	28(I),V;A(V)(M*1),N;J	N,N;S	a4;A$-2,F;Q	aa;a4:A	N,R;A(R)(M*1),R;K	R,I;Z	a5;A$-2,F;Q	aa;a5:D	4(N),R;A(R)(M*1),R;T$-16180,R;K	R,$31;AA	a6;A$-2,F;Q	aa;a6:
B	E,m+0(FP)
A	V,28a;D	56(N),R;A(R)(M*1),F;J	F,F;Z	a7;D	40(I),N;B	64(E),R;C	P,P;A(N)(M*1),M;j	R,P;AA	ae;B	56(E),N;y$4,P;B(P)(N*1),R;B	8(P)(N*1),G;B	Ty9(SB),P;j	R,P;S	ad
A	I,l0+8(FP)
A	H,24a;B(G),H;A	M,I;O	H
B	m+0(FP),E
K	40(E),$0;S	a8;B	32(E),M;A	24a,H;A(H)(M*1),P;A	28a,H;A(H)(M*1),N
A	l0+8(FP),I
A	H,V;a7:D	40(I),H;B	64(E),R;C	P,P;A(M)(H*1),I;j	R,P;AA	ac;B	56(E),H;y$4,P;B(P)(H*1),M;B	8(P)(H*1),G;B	Ty9(SB),H;j	M,H;S	ab;B(G),H;A	N,F;O	H
B	m+0(FP),H
K	40(H),$0;Z	a9;a8:W	E,E
A E,r0+16(FP)
c
a9:B	32(H),F;A	28a,G;A$0,(F)(G*1);B	H,E;W	F,F;aa:T$32,80(E);A	F,E
A E,r0+16(FP)
c
ab:B	M,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:B	R,E;B	P,I;B	Ty1(SB),F;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn15015(SB),$0-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;B	·_consts+912(SB),F;T	I,F;A(E)(F*1),F;K	F,$16;S	a0;D	20(I),F;A(E)(F*1),G;D	1(G),H;A	H,(E)(F*1);B	·_consts+920(SB),H;T	I,H;U(H)(E*1),H;D	8(I),M;A(E)(M*1),P;T	P,G;A	G,G;t	SIB,(E)(G*1);A(E)(F*1),G;D	1(G),H;A	H,(E)(F*1);A(E)(M*1),F;B	·_consts+928(SB),H;T	I,H;U(E)(H*1),H;T	G,F;A	F,F;t	SIB,(E)(F*1);B	·_consts+920(SB),F;T	I,F;AK$0,(E)(F*1);W	F,F;Q	a1;a0:K	F,$8;AT	a2;D	20(I),F;A(E)(F*1),G;D	1(G),H;A	H,(E)(F*1);D	8(I),F;A(E)(F*1),F;B	·_consts+920(SB),H;T	I,H;U(H)(E*1),H;T	G,F;A	F,F;t	SIB,(E)(F*1);B	·_consts+928(SB),F;T	I,F;U(E)(F*1),F;B	·_consts+920(SB),G;T	I,G;AK	F,(E)(G*1);B	·_consts+912(SB),F;T	I,F;A(E)(F*1),F;T$-8,F;a1:B	·_consts+912(SB),G;T	I,G;A	F,(E)(G*1);a2:
c

TEXT ·Fn15107(SB),$96-8
L
B m+0(FP),E
A	80(E),G;A	G,76a;T$-16,G;A	G,80a;A	G,80(E);A$28159900,I;A$8,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37754(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	a0;B	·_consts+168(SB),P;A	E,(H)(P*1);A$-1,E;Q	a1;a0:W	E,E;a1:J	E,E;S	a3;a2:A	76a,E;A	E,80(G)
c
a3:B	·_consts+168(SB),P;A(H)(P*1),P;K	P,$27;S	a5;B	G,E;A$28159900,I;A$8,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37754(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	a4;B	·_consts+168(SB),P;A	E,(H)(P*1);a4:S	a3;Q	a2;a5:K	P,$52;S	a6;A	80(G),M;A	M,72a;D-16(M),P;A	P,80(G);D-8(M),P;A	P,84a;B$0,(H)(P*1);T$-8,M;B	G,E;W	I,I;A$1000000000,F;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn37745(SB);C 32a,E
B	m+0(FP),G
B	32(G),H;A	84a,P;B(H)(P*1),P;A	76a,V;D-4(V),N;Am$24,N;W$-1348992595,N;Aj$1,P;B$-8543223759426509416,E;B	G,F;MULQ	P;Aj$28,G;W$2635520,G;A	72a,P;A	P,80(F);B	·_consts+936(SB),P;A	N,(H)(P*1);B	·_consts+944(SB),P;A	G,(H)(P*1);B	F,G;Q	a2;a6:A	80a,F;A	F,M;A	P,(H)(M*1);A	80(G),M;D-16(M),P;A	P,80(G);T$-4,M;A	F,(H)(M*1);B	G,E;A$9771960,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15161(SB)
B	m+0(FP),G
K	40(G),$0;S	a7;O Hp5(SB);Q	a8;a7:
c
a8:Q	a8

TEXT ·Fn15288(SB),$112-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;D-16(G),H;B	32(E),M;A	H,80(E);J	I,I;Z	dl
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,96a;A	H,100a;D	36(I),G;A(M)(G*1),I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15287(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	dm;B	32(G),X;K	E,$1524;Z	a2;D-1525(E),d;K	d,$17;AA	a1;K	E,$1543;S	a0
A	l0+8(FP),I
A$2,d;Q	a3;a0:J	E,E;Z	dk;K	E,$1500;Z	a2;a1:
A	l0+8(FP),I
A$3,d;Q	a3;a2:
A	l0+8(FP),I
D	104(I),d;A(X)(d*1),d;J	d,d;A$1,d;A$2,g;v	g,d;a3:D-1(E),g;C	g,g;j	g,$117;AN	bv;AW ·Fn15288_jt203(SB),F;Q(F)(g*8);Y$0x0F;Y$0x1F;Y$0x80;k$0x91776052;Y$0x0F;Y$0x1F;Y$0x80;k$0x6E889FAD;Q a4;Y$0x0F;Y$0x1F;Y$0x80;k$0x3992F600;Y$0x0F;Y$0x1F;Y$0x80;k$0xC66D09FF;Q di;Y$0x0F;Y$0x1F;Y$0x80;k$0x91746712;Y$0x0F;Y$0x1F;Y$0x80;k$0x6E8B98ED;Q a5;Y$0x0F;Y$0x1F;Y$0x80;k$0x917150EF;Y$0x0F;Y$0x1F;Y$0x80;k$0x6E8EAF10;Q a6;Y$0x0F;Y$0x1F;Y$0x80;k$0x916E3400;Y$0x0F;Y$0x1F;Y$0x80;k$0x6E91CBFF;Q a7;Y$0x0F;Y$0x1F;Y$0x80;k$0x9168E806;Y$0x0F;Y$0x1F;Y$0x80;k$0x6E9717F9;Q a8;Y$0x0F;Y$0x1F;Y$0x80;k$0x9165D1E3;Y$0x0F;Y$0x1F;Y$0x80;k$0x6E9A2E1C;Q a9;Y$0x0F;Y$0x1F;Y$0x80;k$0x91915444;Y$0x0F;Y$0x1F;Y$0x80;k$0x6E6EABBB;Q aa;Y$0x0F;Y$0x1F;Y$0x80;k$0x918E3ABB;Y$0x0F;Y$0x1F;Y$0x80;k$0x6E71C544;Q ab;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C35713D;Y$0x0F;Y$0x1F;Y$0x80;k$0x73CA8EC2;Q ac;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C388094;Y$0x0F;Y$0x1F;Y$0x80;k$0x73C77F6B;Q ad;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C3B7155;Y$0x0F;Y$0x1F;Y$0x80;k$0x73C48EAA;Q ae;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C3E79E0;Y$0x0F;Y$0x1F;Y$0x80;k$0x73C1861F;Q af;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C29E7FF;Y$0x0F;Y$0x1F;Y$0x80;k$0x73D61800;Q ag;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C2CFABC;Y$0x0F;Y$0x1F;Y$0x80;k$0x73D30543;Q ah;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C300A13;Y$0x0F;Y$0x1F;Y$0x80;k$0x73CFF5EC;Q ai;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C33349A;Y$0x0F;Y$0x1F;Y$0x80;k$0x73CCCB65;Q aj;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C4D0177;Y$0x0F;Y$0x1F;Y$0x80;k$0x73B2FE88;Q ak;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C50179A;Y$0x0F;Y$0x1F;Y$0x80;k$0x73AFE865;Q al;Y$0x0F;Y$0x1F;Y$0x80;k$0x86F1143E;Y$0x0F;Y$0x1F;Y$0x80;k$0x790EEBC1;Q am;Y$0x0F;Y$0x1F;Y$0x80;k$0x86F739B8;Y$0x0F;Y$0x1F;Y$0x80;k$0x7908C647;Q an;Y$0x0F;Y$0x1F;Y$0x80;k$0x86F42395;Y$0x0F;Y$0x1F;Y$0x80;k$0x790BDC6A;Q ao;Y$0x0F;Y$0x1F;Y$0x80;k$0x86FC934A;Y$0x0F;Y$0x1F;Y$0x80;k$0x79036CB5;Q ap;Y$0x0F;Y$0x1F;Y$0x80;k$0x86FA5A0D;Y$0x0F;Y$0x1F;Y$0x80;k$0x7905A5F2;Q aq;Y$0x0F;Y$0x1F;Y$0x80;k$0x87029362;Y$0x0F;Y$0x1F;Y$0x80;k$0x78FD6C9D;Q ar;Y$0x0F;Y$0x1F;Y$0x80;k$0x86FF7673;Y$0x0F;Y$0x1F;Y$0x80;k$0x7900898C;Q as;Y$0x0F;Y$0x1F;Y$0x80;k$0x8708C9DA;Y$0x0F;Y$0x1F;Y$0x80;k$0x78F73625;Q at;Y$0x0F;Y$0x1F;Y$0x80;k$0x8705B3B7;Y$0x0F;Y$0x1F;Y$0x80;k$0x78FA4C48;Q au;Y$0x0F;Y$0x1F;Y$0x80;k$0x8209B54D;Y$0x0F;Y$0x1F;Y$0x80;k$0x7DF64AB2;Q av;Y$0x0F;Y$0x1F;Y$0x80;k$0x820BE7BE;Y$0x0F;Y$0x1F;Y$0x80;k$0x7DF41841;Q aw;Y$0x0F;Y$0x1F;Y$0x80;k$0x82037809;Y$0x0F;Y$0x1F;Y$0x80;k$0x7DFC87F6;Q ax;Y$0x0F;Y$0x1F;Y$0x80;k$0x82068760;Y$0x0F;Y$0x1F;Y$0x80;k$0x7DF9789F;Q ay;Y$0x0F;Y$0x1F;Y$0x80;k$0x81FD7125;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E028EDA;Q az;Y$0x0F;Y$0x1F;Y$0x80;k$0x82006C18;Y$0x0F;Y$0x1F;Y$0x80;k$0x7DFF93E7;Q b0;Y$0x0F;Y$0x1F;Y$0x80;k$0x81F81793;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E07E86C;Q b1;Y$0x0F;Y$0x1F;Y$0x80;k$0x81F1F219;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E0E0DE6;Q b2;Y$0x0F;Y$0x1F;Y$0x80;k$0x81F5083C;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E0AF7C3;Q b3;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E36DBD0;Y$0x0F;Y$0x1F;Y$0x80;k$0x81C9242F;Q b4;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E33F8A7;Y$0x0F;Y$0x1F;Y$0x80;k$0x81CC0758;Q b5;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E30DBB8;Y$0x0F;Y$0x1F;Y$0x80;k$0x81CF2447;Q b6;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E2DCC61;Y$0x0F;Y$0x1F;Y$0x80;k$0x81D2339E;Q b7;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E4261A8;Y$0x0F;Y$0x1F;Y$0x80;k$0x81BD9E57;Q b8;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E3F591D;Y$0x0F;Y$0x1F;Y$0x80;k$0x81C0A6E2;Q b9;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E3C2E96;Y$0x0F;Y$0x1F;Y$0x80;k$0x81C3D169;Q ba;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E391BD9;Y$0x0F;Y$0x1F;Y$0x80;k$0x81C6E426;Q bb;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E1F5FFA;Y$0x0F;Y$0x1F;Y$0x80;k$0x81E0A005;Q bc;Y$0x0F;Y$0x1F;Y$0x80;k$0x7E1C3573;Y$0x0F;Y$0x1F;Y$0x80;k$0x81E3CA8C;Q bd;Y$0x0F;Y$0x1F;Y$0x80;k$0x78F1CAB3;Y$0x0F;Y$0x1F;Y$0x80;k$0x870E354C;Q be;Y$0x0F;Y$0x1F;Y$0x80;k$0x78F4E0D6;Y$0x0F;Y$0x1F;Y$0x80;k$0x870B1F29;Q bf;Y$0x0F;Y$0x1F;Y$0x80;k$0x78F7FDC5;Y$0x0F;Y$0x1F;Y$0x80;k$0x8708023A;Q bg;Y$0x0F;Y$0x1F;Y$0x80;k$0x78FE080F;Y$0x0F;Y$0x1F;Y$0x80;k$0x8701F7F0;Q bh;Y$0x0F;Y$0x1F;Y$0x80;k$0x790044B2;Y$0x0F;Y$0x1F;Y$0x80;k$0x86FFBB4D;Q bi;Y$0x0F;Y$0x1F;Y$0x80;k$0x790361A1;Y$0x0F;Y$0x1F;Y$0x80;k$0x86FC9E5E;Q bj;Y$0x0F;Y$0x1F;Y$0x80;k$0x79067B2A;Y$0x0F;Y$0x1F;Y$0x80;k$0x86F984D5;Q bk;Y$0x0F;Y$0x1F;Y$0x80;k$0x78DAF8C9;Y$0x0F;Y$0x1F;Y$0x80;k$0x87250736;Q bl;Y$0x0F;Y$0x1F;Y$0x80;k$0x78DE0820;Y$0x0F;Y$0x1F;Y$0x80;k$0x8721F7DF;Q bm;Y$0x0F;Y$0x1F;Y$0x80;k$0x73ADA0AE;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C525F51;Q bn;Y$0x0F;Y$0x1F;Y$0x80;k$0x73AA8A8B;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C557574;Q bo;Y$0x0F;Y$0x1F;Y$0x80;k$0x73B39D60;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C4C629F;Q bp;Y$0x0F;Y$0x1F;Y$0x80;k$0x73B0916F;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C4F6E90;Q bq;Y$0x0F;Y$0x1F;Y$0x80;k$0x73A21E3C;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C5DE1C3;Q br;Y$0x0F;Y$0x1F;Y$0x80;k$0x26304E69;Y$0x0F;Y$0x1F;Y$0x80;k$0xD9CFB196;Q cb;Y$0x0F;Y$0x1F;Y$0x80;k$0x739F0EE5;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C60F11A;Q bs;Y$0x0F;Y$0x1F;Y$0x80;k$0x73A84050;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C57BFAF;Q bt;Y$0x0F;Y$0x1F;Y$0x80;k$0x73A5455D;Y$0x0F;Y$0x1F;Y$0x80;k$0x8C5ABAA2;Q bu;a4:A$8647430,F;Q	dj;a5:A$8394469,F;Q	dj;a6:A$8488001,F;Q	dj;a7:A$8883099,F;Q	dj;a8:A$8883134,F;Q	dj;a9:A$8884539,F;Q	dj;aa:A$8661031,F;Q	dj;ab:A$8487946,F;Q	dj;ac:A$8836601,F;Q	dj;ad:A$8836639,F;Q	dj;ae:A$8507920,F;Q	dj;af:A$9577189,F;Q	dj;ag:A$8938179,F;Q	dj;ah:A$9577214,F;Q	dj;ai:A$8857146,F;Q	dj;aj:A$9599145,F;Q	dj;ak:A$9581444,F;Q	dj;al:A$9039009,F;Q	dj;am:A$8580054,F;Q	dj;an:A$9039038,F;Q	dj;ao:A$9038932,F;Q	dj;ap:A$9038962,F;Q	dj;aq:A$8937370,F;Q	dj;ar:A$8913724,F;Q	dj;as:A$8731552,F;Q	dj;at:A$8730778,F;Q	dj;au:A$8730860,F;Q	dj;av:A$9038819,F;Q	dj;aw:A$9038897,F;Q	dj;ax:A$9038859,F;Q	dj;ay:A$9051539,F;Q	dj;az:A$9038780,F;Q	dj;b0:A$9048598,F;Q	dj;b1:A$8507841,F;Q	dj;b2:A$9039574,F;Q	dj;b3:A$8482982,F;Q	dj;b4:A$8939402,F;Q	dj;b5:A$8730820,F;Q	dj;b6:A$9038742,F;Q	dj;b7:A$8845402,F;Q	dj;b8:A$8845089,F;Q	dj;b9:A$9576873,F;Q	dj;ba:A$9002826,F;Q	dj;bb:A$9576886,F;Q	dj;bc:A$9572346,F;Q	dj;bd:A$8938641,F;Q	dj;be:A$9525911,F;Q	dj;bf:A$8856671,F;Q	dj;bg:A$8926623,F;Q	dj;bh:A$9038705,F;Q	dj;bi:A$9051353,F;Q	dj;bj:A$9076110,F;Q	dj;bk:A$8807405,F;Q	dj;bl:A$8507878,F;Q	dj;bm:A$8690002,F;Q	dj;bn:A$9023870,F;Q	dj;bo:A$9038396,F;Q	dj;bp:A$8741849,F;Q	dj;bq:A$8842295,F;Q	dj;br:A$9074777,F;Q	dj;bs:A$8597662,F;Q	dj;bt:A$8396496,F;Q	dj;bu:A$8507981,F;Q	dj;bv:D-1500(E),g;C	g,g;j	g,$57;AN	di;AW ·Fn15288_jt909(SB),F;Q(F)(g*8);Y$0x0F;Y$0x1F;Y$0x80;k$0x4DBCE5F3;Y$0x0F;Y$0x1F;Y$0x80;k$0xB2431A0C;Q bw;Y$0x0F;Y$0x1F;Y$0x80;k$0x4DBA0117;Y$0x0F;Y$0x1F;Y$0x80;k$0xB245FEE8;Q bx;Y$0x0F;Y$0x1F;Y$0x80;k$0x4DC313EC;Y$0x0F;Y$0x1F;Y$0x80;k$0xB23CEC13;Q by;Y$0x0F;Y$0x1F;Y$0x80;k$0x4DC00495;Y$0x0F;Y$0x1F;Y$0x80;k$0xB23FFB6A;Q bz;Y$0x0F;Y$0x1F;Y$0x80;k$0x4DC86A18;Y$0x0F;Y$0x1F;Y$0x80;k$0xB23795E7;Q c0;Y$0x0F;Y$0x1F;Y$0x80;k$0x4DC63B0D;Y$0x0F;Y$0x1F;Y$0x80;k$0xB239C4F2;Q c1;Y$0x0F;Y$0x1F;Y$0x80;k$0x4DA00B72;Y$0x0F;Y$0x1F;Y$0x80;k$0xB25FF48D;Q c2;Y$0x0F;Y$0x1F;Y$0x80;k$0x4D9DD235;Y$0x0F;Y$0x1F;Y$0x80;k$0xB2622DCA;Q c3;Y$0x0F;Y$0x1F;Y$0x80;k$0xFA90CF0A;Y$0x0F;Y$0x1F;Y$0x80;k$0x056F30F5;Q c4;Y$0x0F;Y$0x1F;Y$0x80;k$0xFA8E7E03;Y$0x0F;Y$0x1F;Y$0x80;k$0x057181FC;Q c5;Y$0x0F;Y$0x1F;Y$0x80;k$0xFA8B78DE;Y$0x0F;Y$0x1F;Y$0x80;k$0x05748721;Q c6;Y$0x0F;Y$0x1F;Y$0x80;k$0xFA8862BB;Y$0x0F;Y$0x1F;Y$0x80;k$0x05779D44;Q c7;Y$0x0F;Y$0x1F;Y$0x80;k$0xFA9D0234;Y$0x0F;Y$0x1F;Y$0x80;k$0x0562FDCB;Q c8;Y$0x0F;Y$0x1F;Y$0x80;k$0xFA96F7EA;Y$0x0F;Y$0x1F;Y$0x80;k$0x05690815;Q c9;Y$0x0F;Y$0x1F;Y$0x80;k$0xFA93E1C7;Y$0x0F;Y$0x1F;Y$0x80;k$0x056C1E38;Q ca;Y$0x0F;Y$0x1F;Y$0x80;k$0xFAA84AE0;Y$0x0F;Y$0x1F;Y$0x80;k$0x0557B51F;Q cb;Y$0x0F;Y$0x1F;Y$0x80;k$0xFAA567B7;Y$0x0F;Y$0x1F;Y$0x80;k$0x055A9848;Q cc;Y$0x0F;Y$0x1F;Y$0x80;k$0xF54C67D9;Y$0x0F;Y$0x1F;Y$0x80;k$0x0AB39826;Q cd;Y$0x0F;Y$0x1F;Y$0x80;k$0xF54F7730;Y$0x0F;Y$0x1F;Y$0x80;k$0x0AB088CF;Q ce;Y$0x0F;Y$0x1F;Y$0x80;k$0xF55290B9;Y$0x0F;Y$0x1F;Y$0x80;k$0x0AAD6F46;Q cf;Y$0x0F;Y$0x1F;Y$0x80;k$0xF555B474;Y$0x0F;Y$0x1F;Y$0x80;k$0x0AAA4B8B;Q cg;Y$0x0F;Y$0x1F;Y$0x80;k$0xF557EA4B;Y$0x0F;Y$0x1F;Y$0x80;k$0x0AA815B4;Q ch;Y$0x0F;Y$0x1F;Y$0x80;k$0xF55AFD08;Y$0x0F;Y$0x1F;Y$0x80;k$0x0AA502F7;Q ci;Y$0x0F;Y$0x1F;Y$0x80;k$0xF55DF12F;Y$0x0F;Y$0x1F;Y$0x80;k$0x0AA20ED0;Q cj;Y$0x0F;Y$0x1F;Y$0x80;k$0xF5610086;Y$0x0F;Y$0x1F;Y$0x80;k$0x0A9EFF79;Q ck;Y$0x0F;Y$0x1F;Y$0x80;k$0xF5641343;Y$0x0F;Y$0x1F;Y$0x80;k$0x0A9BECBC;Q cl;Y$0x0F;Y$0x1F;Y$0x80;k$0xF5664FE6;Y$0x0F;Y$0x1F;Y$0x80;k$0x0A99B019;Q cm;Y$0x0F;Y$0x1F;Y$0x80;k$0x03A88D76;Y$0x0F;Y$0x1F;Y$0x80;k$0xFC577289;Q cn;Y$0x0F;Y$0x1F;Y$0x80;k$0x03ADBE40;Y$0x0F;Y$0x1F;Y$0x80;k$0xFC5241BF;Q co;Y$0x0F;Y$0x1F;Y$0x80;k$0x03AADE7D;Y$0x0F;Y$0x1F;Y$0x80;k$0xFC552182;Q cp;Y$0x0F;Y$0x1F;Y$0x80;k$0x03B3F152;Y$0x0F;Y$0x1F;Y$0x80;k$0xFC4C0EAD;Q cq;Y$0x0F;Y$0x1F;Y$0x80;k$0x03B0DE95;Y$0x0F;Y$0x1F;Y$0x80;k$0xFC4F216A;Q cr;Y$0x0F;Y$0x1F;Y$0x80;k$0x03B94E4A;Y$0x0F;Y$0x1F;Y$0x80;k$0xFC46B1B5;Q cs;Y$0x0F;Y$0x1F;Y$0x80;k$0x03B70ADB;Y$0x0F;Y$0x1F;Y$0x80;k$0xFC48F524;Q ct;Y$0x0F;Y$0x1F;Y$0x80;k$0x0390E572;Y$0x0F;Y$0x1F;Y$0x80;k$0xFC6F1A8D;Q cu;Y$0x0F;Y$0x1F;Y$0x80;k$0x038EA8CF;Y$0x0F;Y$0x1F;Y$0x80;k$0xFC715730;Q cv;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFD5D5F5;Y$0x0F;Y$0x1F;Y$0x80;k$0x002A2A0A;Q cw;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFD80866;Y$0x0F;Y$0x1F;Y$0x80;k$0x0027F799;Q cx;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFCFCF11;Y$0x0F;Y$0x1F;Y$0x80;k$0x003030EE;Q cy;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFD2DE68;Y$0x0F;Y$0x1F;Y$0x80;k$0x002D2197;Q cz;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFC9ACFD;Y$0x0F;Y$0x1F;Y$0x80;k$0x00365302;Q d0;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFCCC16D;Y$0x0F;Y$0x1F;Y$0x80;k$0x00333E92;Q d1;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFC44939;Y$0x0F;Y$0x1F;Y$0x80;k$0x003BB6C6;Q d2;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFC75DA9;Y$0x0F;Y$0x1F;Y$0x80;k$0x0038A256;Q d3;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFC76B41;Y$0x0F;Y$0x1F;Y$0x80;k$0x003894BE;Q d4;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFECB8DD;Y$0x0F;Y$0x1F;Y$0x80;k$0x00134722;Q d5;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFEFCD4D;Y$0x0F;Y$0x1F;Y$0x80;k$0x001032B2;Q d6;Y$0x0F;Y$0x1F;Y$0x80;k$0xFFEFBA9C;Y$0x0F;Y$0x1F;Y$0x80;k$0x00104563;Q d7;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E312A91;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1CED56E;Q d8;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E2E12BB;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1D1ED44;Q d9;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E2AFAE5;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1D5051A;Q da;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E2AEF00;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1D510FF;Q db;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E28B410;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1D74BEF;Q dc;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E25A4B9;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1DA5B46;Q dd;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E25AD38;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1DA52C7;Q de;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E22B3F8;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1DD4C07;Q df;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E1F9F88;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1E06077;Q dg;Y$0x0F;Y$0x1F;Y$0x80;k$0x0E1C8B18;Y$0x0F;Y$0x1F;Y$0x80;k$0xF1E374E7;Q dh;bw:A$8649245,F;Q	dj;bx:A$9067831,F;Q	dj;by:A$8953029,F;Q	dj;bz:A$8638062,F;Q	dj;c0:A$8965354,F;Q	dj;c1:A$8398486,F;Q	dj;c2:A$9065352,F;Q	dj;c3:A$8586881,F;Q	dj;c4:A$9074315,F;Q	dj;c5:A$8646801,F;Q	dj;c6:A$8533453,F;Q	dj;c7:A$8545393,F;Q	dj;c8:A$8959873,F;Q	dj;c9:A$8544986,F;Q	dj;ca:A$8796114,F;Q	dj;cb:A$8487519,F;Q	dj;cc:A$8644837,F;Q	dj;cd:A$8401125,F;Q	dj;ce:A$8592207,F;Q	dj;cf:A$8572677,F;Q	dj;cg:A$8825046,F;Q	dj;ch:A$8842196,F;Q	dj;ci:A$8778210,F;Q	dj;cj:A$8992791,F;Q	dj;ck:A$8400506,F;Q	dj;cl:A$8645244,F;Q	dj;cm:A$8954023,F;Q	dj;cn:A$8994910,F;Q	dj;co:A$8992767,F;Q	dj;cp:A$9035292,F;Q	dj;cq:A$8400999,F;Q	dj;cr:A$8394202,F;Q	dj;cs:A$9032687,F;Q	dj;ct:A$8730351,F;Q	dj;cu:A$8545182,F;Q	dj;cv:A$9027454,F;Q	dj;cw:A$8925436,F;Q	dj;cx:A$8959337,F;Q	dj;cy:A$8778283,F;Q	dj;cz:A$8808976,F;Q	dj;d0:A$8546509,F;Q	dj;d1:A$8453898,F;Q	dj;d2:A$8807967,F;Q	dj;d3:A$8396465,F;Q	dj;d4:A$8645848,F;Q	dj;d5:A$8647644,F;Q	dj;d6:A$8647964,F;Q	dj;d7:A$8452425,F;Q	dj;d8:A$8794115,F;Q	dj;d9:A$8647886,F;Q	dj;da:A$8512433,F;Q	dj;db:A$9039155,F;Q	dj;dc:A$9045684,F;Q	dj;dd:A$8806164,F;Q	dj;de:A$8901802,F;Q	dj;df:A$8901728,F;Q	dj;dg:A$8409473,F;Q	dj;dh:A$8787806,F;Q	dj;di:A$8965022,F;dj:A	96a,g;T$-12,g;A$0,(X)(g*1);A	100a,g;A	g,H;A	F,(X)(H*1);A$9742251,48a;A	g,52a;A$8,F;A	E,M;A	d,H;W	P,P;A	P,V;A	P,N;A	P,R;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;A R,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;O ·gcasmFwdFn15275(SB)
B	m+0(FP),G
K	40(G),$0;S	dm;B	G,E;A	96a,G;Q	dl;dk:B	G,E;A	96a,G;dl:A	G,80(E)
c
dm:
c

TEXT ·Fn15347(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);J	F,F;Z	a2;B	32(E),G;A	F,H;A$0,(G)(H*1);J	I,I;Z	a1;A	I,M;U(M)(G*1),M;K	M,$58;Z	a0;A$1,F;Q	a5;a0:W	E,E;Q	a3;a1:W	E,E;Q	a3;a2:W	E,E;a3:
A E,r0+16(FP)
c
a4:D(F)(I*1),P;A	P,P;U(G)(P*1),M;w	F;a5:U	DIB,M;J	M,M;Z	ab;K	M,$58;S	a4;D(F)(I*1),M;A	M,P;U(G)(P*1),G;J	G,G;S	a6;W	E,E;Q	a3;a6:
B	E,m+0(FP)
B	H,56a;A	M,52a;AC	F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15577(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a9;B	32(G),F;B	56a,H;A	E,(F)(H*1);J	E,E;S	a7;W	E,E;Q	a3;a7:B	G,E;A	52a,I;B E,(f);A I,8a;O ·gcasmFwdFn15578(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a9;J	E,E;S	a3;B	32(F),H;B	56a,M;A(H)(M*1),I;J	I,I;S	a8;W	E,E;Q	a3;a8:B	·_consts+96(SB),P;r	P,H;C(H),H;B	64(F),P;j	P,H;AA	ad;B	56(F),P;y$4,H;B(P)(H*1),E;B	8(P)(H*1),G;B	Ty4(SB),H;j	E,H;S	ac;B(G),H;B	F,E;n$-24;O	H;n$24
B	m+0(FP),F
K	40(F),$0;Z	aa;a9:W	E,E
A E,r0+16(FP)
c
aa:B	32(F),F;B	56a,G;A$0,(F)(G*1);W	E,E;Q	a3;ab:W	E,E;Q	a3;ac:B	H,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);AE	E,E

TEXT ·Fn15350(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);J	I,I;Z	a0;B	32(E),G;J	F,F;Z	a3;Q	a2;a0:A$-1,E
A E,r0+16(FP)
c
a1:w	I;A	M,F;a2:A	I,H;U(H)(G*1),H;T$-9,H;K	H,$23;AN	a3;C	H,H;A	F,M;B	H,F;A$1,P;z	F,P;J$8388627,P;S	a1;A	M,F;a3:
B	E,m+0(FP)
A	F,l1+12(FP)
A	I,52a;A	80(E),H;A	H,56a;D-16(H),M;A	M,80(E);A	I,M;r	G,M;AP(M),M;J	M,M;AT	a5;U	DIB,M;K	M,$58;S	a4;A	I,M;Q	ah;a4:D-4(H),P;A$1,(G)(P*1);Q	a7;a5:D-4(H),M;A$4,(G)(M*1);D-4(H),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15595(SB);C 16a,E;J	E,E;AF	a6
B	m+0(FP),H
B	32(H),G;B	H,E
A	l1+12(FP),F
A	56a,H;A	52a,M;A	M,I;Q	ah;a6:A	E,M
B	m+0(FP),E
a7:A	M,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15206(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	a8;B	G,E
A	l1+12(FP),F
A	52a,M;A	M,I;B	H,G;A	56a,H;Q	ah;a8:A	56a,F;D-4(F),M;A	M,60a;A(M)(H*1),P;D	1(P),V;A	52a,N;T	N,P;Al	V;Q	aa;a9:A	48a,R;T	P,R;u	P,V;A	56a,F;A	52a,N;A	R,P;aa:A	P,48a;A	V,44a;A	P,R;r	H,R;AP(R),R;J	R,R;AT	ab;U	R11B,R;K	R,$58;Z	ad;A$1,(H)(M*1);Q	ac;ab:A$4,(H)(M*1);T$-4,F;B	G,E;A	P,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15595(SB);C 16a,E;J	E,E;AT	ag
B	m+0(FP),G
A	E,R;ac:B	G,E;A	R,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15205(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	af;A	60a,M;A(M)(H*1),P;A	44a,V;K	V,P;AD	a9;Q	ae;ad:B	G,E;A	N,M;A	P,I;B	H,G;A	F,H
A	l1+12(FP),F
Q	ah;ae:B	G,E
A	l1+12(FP),F
A	52a,M;W	I,I;B	H,G;A	56a,H;Q	ah;af:B	G,E
A	l1+12(FP),F
A	52a,M;A	48a,I;B	H,G;A	56a,H;Q	ah;ag:
B	m+0(FP),H
B	32(H),G;B	H,E
A	l1+12(FP),F
A	56a,H;A	52a,M;A	48a,I;ah:A	H,80(E);J	I,I;Z	aj;K	I,M;Z	ai;J	F,F;S	an;A	I,F;U(G)(F*1),F;Q	al;ai:A$1,E;Q	ak;aj:A$1,E;ak:
A E,r0+16(FP)
c
al:U	CL,F;J	F,F;Ac	CL;U	CL,E;Q	ak;am:w	I;an:A	I,H;U(G)(H*1),H;D-9(H),M;K	M,$23;AN	ao;C	M,F;A$1,M;z	F,M;J$8388627,M;S	am;A	H,F;Q	al;ao:A	H,F;Q	al

TEXT ·Fn15352(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);J	I,I;Z	a0;B	32(E),G;J	F,F;Z	a3;Q	a2;a0:A$-1,E
A E,r0+16(FP)
c
a1:w	I;A	M,F;a2:A	I,H;U(H)(G*1),H;T$-9,H;K	H,$23;AN	a3;C	H,H;A	F,M;B	H,F;A$1,P;z	F,P;J$8388627,P;S	a1;A	M,F;a3:
B	E,m+0(FP)
A	F,l1+12(FP)
A	I,52a;A	80(E),H;A	H,56a;D-16(H),M;A	M,80(E);A	I,M;r	G,M;AP(M),M;J	M,M;AT	a5;U	DIB,M;J	M,M;S	a4;A	I,M;Q	ah;a4:D-4(H),P;A$1,(G)(P*1);Q	a7;a5:D-4(H),M;A$4,(G)(M*1);D-4(H),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15595(SB);C 16a,E;J	E,E;AF	a6
B	m+0(FP),H
B	32(H),G;B	H,E
A	l1+12(FP),F
A	56a,H;A	52a,M;A	M,I;Q	ah;a6:A	E,M
B	m+0(FP),E
a7:A	M,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15206(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	a8;B	G,E
A	l1+12(FP),F
A	52a,M;A	M,I;B	H,G;A	56a,H;Q	ah;a8:A	56a,F;D-4(F),M;A	M,60a;A(M)(H*1),P;D	1(P),V;A	52a,N;T	N,P;Al	V;Q	aa;a9:A	48a,R;T	P,R;u	P,V;A	56a,F;A	52a,N;A	R,P;aa:A	P,48a;A	V,44a;A	P,R;r	H,R;AP(R),R;J	R,R;AT	ab;U	R11B,R;J	R,R;Z	ad;A$1,(H)(M*1);Q	ac;ab:A$4,(H)(M*1);T$-4,F;B	G,E;A	P,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15595(SB);C 16a,E;J	E,E;AT	ag
B	m+0(FP),G
A	E,R;ac:B	G,E;A	R,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15205(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	af;A	60a,M;A(M)(H*1),P;A	44a,V;K	V,P;AD	a9;Q	ae;ad:B	G,E;A	N,M;A	P,I;B	H,G;A	F,H
A	l1+12(FP),F
Q	ah;ae:B	G,E
A	l1+12(FP),F
A	52a,M;W	I,I;B	H,G;A	56a,H;Q	ah;af:B	G,E
A	l1+12(FP),F
A	52a,M;A	48a,I;B	H,G;A	56a,H;Q	ah;ag:
B	m+0(FP),H
B	32(H),G;B	H,E
A	l1+12(FP),F
A	56a,H;A	52a,M;A	48a,I;ah:A	H,80(E);J	I,I;Z	aj;K	I,M;Z	ai;J	F,F;S	an;A	I,F;U(G)(F*1),F;Q	al;ai:A$1,E;Q	ak;aj:A$1,E;ak:
A E,r0+16(FP)
c
al:U	CL,F;J	F,F;Ac	CL;U	CL,E;Q	ak;am:w	I;an:A	I,H;U(G)(H*1),H;D-9(H),M;K	M,$23;AN	ao;C	M,F;A$1,M;z	F,M;J$8388627,M;S	am;A	H,F;Q	al;ao:A	H,F;Q	al

TEXT ·Fn15504(SB),$40-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;B	32(E),M;K	H,$65536;AT	a3;D-32(P),H;A	H,80(E);J	I,I;Z	a5;D	20(I),H;A(H)(M*1),H;J	H,H;Z	a0;T$80,H;A(H)(M*1),H;Q	a1;a0:W	H,H;a1:
B	E,m+0(FP)
A	I,l0+8(FP)
D	4(I),P;A(P)(M*1),P;J	P,P;Z	a2;B	·_consts+96(SB),V;r	V,M;C(M),M;B	64(E),V;j	V,M;AA	an;B	56(E),V;y$4,M;B(M)(V*1),N;B	8(M)(V*1),G;B	Ty4(SB),M;j	N,M;S	am;A	H,28a;B(G),F;A	P,I;O	F
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),M
A	l0+8(FP),I
A	28a,H;a2:D	12(I),P;A(P)(M*1),P;J	P,P;Z	a7;J	H,H;S	ae;Q	ab;a3:O Hp5(SB);a4:AE	E,E;Q	a4;a5:T$32,80(E)
c
a6:
c
a7:D	8(I),H;A(H)(M*1),H;J	H,H;Z	a8;D	40(H),P;A$0,(M)(P*1);T$48,H;A$0,(M)(H*1);a8:B	·_consts+96(SB),H;r	M,H;C(H),H;B	64(E),M;j	M,H;AA	aa;B	56(E),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty4(SB),H;j	P,H;S	a9;B(G),F;O	F
B	m+0(FP),F
K	40(F),$0;S	a6;B	F,E;Q	a5;a9:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	·_consts+96(SB),H;r	M,H;C(H),H;B	64(E),M;j	M,H;AA	ad;B	56(E),M;y$4,H;B(H)(M*1),V;B	8(H)(M*1),G;B	Ty4(SB),H;j	V,H;S	ac;B(G),F;A	P,I;O	F
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),M
A	l0+8(FP),I
Q	a7;ac:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:J	H,H;Z	ag;D	16(H),V;A(V)(M*1),V;J	V,V;S	aj;af:T$20,H;A(M)(H*1),H;J	H,H;S	ae;Q	ai;ag:A$-1,F;ah:J	F,F;S	a7;Q	ab;ai:W	F,F;Q	ah;aj:D	20(V),N;K	P,N;AH	ak;D	4(V),N;A(M)(N*1),N;K	N,P;AD	al;ak:A	V,V;A(V)(M*1),V;J	V,V;S	aj;Q	af;al:A$1,F;Q	ah;am:B	N,E;B	M,I;B	Ty1(SB),F;O	Tsig(SB);an:O	Tbnd(SB);AE	E,E

TEXT ·Fn15576(SB),$56-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(E),P;A	96(E),V;A	P,N;u	V,P;B	32(E),V;K	P,$65536;AF	a0;O Hp5(SB);Q	ae;a0:D-32(N),P;A	P,80(E);J	M,M;S	a1;W	F,F;Q	a9;a1:
B	E,m+0(FP)
A	M,M;B	M,32a;A(V)(M*1),P;J	P,P;AS	a5;K	P,$1000000000;AT	a2;W	F,F;Q	a9;a2:J	F,F;S	a3
A	I,l0+8(FP)
A	F,l1+12(FP)
B	V,40a;A	P,28a;O Hp111(SB)
A	l1+12(FP),F
J	F,F
B	m+0(FP),E
A	l0+8(FP),I
B	32a,M;A	28a,P;B	40a,V;a3:Z	ad;B	E,G;A$2147483647,E;B	G,H;W	G,G;DIVL	F;K	E,P;AD	a4;B	H,E;W	F,F;Q	a9;a4:D	1(P),N;AB$1,N;D-1000000000(N),R;Al	R;T	P,N;K	P,R;A$1000000000,P;AZ	P,N;Q	a7;a5:J	H,H;AF	a6;W	F,F;Q	a9;a6:A	H,N;B	E,H;a7:B	·_consts+952(SB),P;r	V,P;C(P),P;B	64(H),V;j	V,P;AA	ac;B	56(H),V;y$4,P;B(V)(P*1),E;B	8(V)(P*1),G;B	Ty5(SB),P;j	E,P;S	ab;A	N,24a;B(G),M;Aq	N,F;B	H,E;O	M
B	m+0(FP),H
K	40(H),$0;S	aa;J	E,E;S	a8;B	H,E;W	F,F;Q	a9;a8:B	32(H),F;B	32a,G;A	24a,I;A	I,(F)(G*1);A	E,F;B	H,E;a9:T$32,80(E);A	F,E
A E,r0+24(FP)
c
aa:W	E,E
A E,r0+24(FP)
c
ab:B	P,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:O	Tdiv(SB);ae:Q	ae

TEXT ·Fn1568(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,56a;D-32(M),H;A	H,80(E);D-4(M),P;A	P,60a;A$0,(G)(P*1);D	28(I),P;A(P)(G*1),I;D-24(M),P;D-12(M),V;A	V,(G)(P*1);D-28(M),P;D-4(M),V;A	V,(G)(P*1);A	H,P;D-8(M),V;A	V,(G)(P*1);A$9223057,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;K	E,$-1;Z	a6;B	32(G),P
A	l0+8(FP),V
T$16,V;A(V)(P*1),V;T$-16,V;A	V,V;A(V)(P*1),I;J	I,I;Z	a6;A	60a,V;A(P)(V*1),V;J	V,V;Z	a0;A	56a,V;Q	a4;a0:A	I,V;A(V)(P*1),V;J	V,V;S	a1;A	56a,V;Q	a4;a1:T$4,V;A(V)(P*1),V;J	V,V;S	a2;A	56a,V;Q	a4;a2:T$24,V;U(P)(V*1),V;K	V,$2;Z	a3;A	56a,V;Q	a4;a3:A	56a,V;D-8(V),N;A$0,(P)(N*1);a4:D-12(V),N;A(N)(P*1),F;T$-8,V;A(V)(P*1),M;B	G,E
A	l1+12(FP),H
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn1674(SB)
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:
c
a6:A	56a,E;A	E,80(G)
c

TEXT ·Fn15689(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);J	I,I;Z	a0;B	32(E),F;Q	a2;a0:A$-1,E
A E,r0+16(FP)
c
a1:A	G,I;a2:D	16(I),G;A(G)(F*1),H;D	28(I),M;A(M)(F*1),P;K	P,H;S	a3;A$-1,(F)(M*1);a3:J	H,H;S	a4;W	H,H;Q	a5;a4:AC	H;A	H,(F)(G*1);a5:D	8(I),G;A(G)(F*1),M;J	M,M;AS	a8;D	20(I),P;A(P)(F*1),P;D-1(M),V;D(P)(M*8),M;D-4(M),M;Q	a7;a6:AC	V;T$-8,M;a7:A	M,P;A(F)(P*1),P;K	P,H;AS	a8;A	V,(F)(G*1);D	1(V),P;K	P,$1;AN	a6;a8:A	I,G;A(F)(G*1),G;J	G,G;S	a1;W	E,E
A E,r0+16(FP)
c

TEXT ·Fn15723(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);J	I,I;S	a0;W	H,H;Q	a4;a0:B	32(E),G;D	64(I),H;A(H)(G*1),H;J	H,H;S	a1;W	H,H;Q	a4;a1:D	68(I),P;A(P)(G*1),P;J	P,P;S	a2;A	H,P;a2:D	4(P),H;A(H)(G*1),H;D-1(H),V;K	V,$1;AN	a3;D	8(P),F;A(F)(G*1),F;A	F,H;Q	a4;a3:
B	E,m+0(FP)
K	H,$18;S	a8;D	12(P),H;A(H)(G*1),H;J	H,H;S	a4
A	I,l0+8(FP)
D	88(I),H;A(H)(G*1),I;A$8565601,F;A$-1,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15102(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a9;J	E,E;Z	a5;A	E,H;a4:A	H,E
A E,r0+16(FP)
c
a5:B	32(G),V
A	l0+8(FP),N
D	20(N),R;A(R)(V*1),I;J	I,I;Z	a6;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn15273(SB)
B	m+0(FP),F
K	40(F),$0;S	a9;B	32(F),F;Q	a7;a6:B	G,E;W	I,I;A	I,F;A	F,M;A$1,H;A	F,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),G
K	40(G),$0;S	a9;B	32(G),F;a7:
A	l0+8(FP),G
D	16(G),I;A$6,(F)(I*1);A	G,G;A$2,(F)(G*1);W	E,E
A E,r0+16(FP)
c
a8:B E,(f);A I,8a;O ·gcasmFwdFn15724(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	aa;a9:W	E,E
A E,r0+16(FP)
c
aa:
A E,r0+16(FP)
c

TEXT ·Fn15755(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	96(E),H;A	G,M;u	H,G;K	G,$65536;AT	a0;B	32(E),G;D-32(M),H;A	H,80(E);D	56(I),H;A(H)(G*1),M;D(M)(F*4),M;A	M,M;A(M)(G*1),M;J	M,M;Z	a2;D	4(M),P;A(P)(G*1),V;K	V,$2;AH	a2;A$0,(G)(P*1);D	24(M),P;A(P)(G*1),V;J	V,V;AS	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,68a;A	M,56a;A	P,64a;A$4,F;W	N,N;Q	a4;a0:O Hp5(SB);a1:AE	E,E;Q	a1;a2:T$32,80(E)
c
a3:T$20,F;a4:D	28(M),R;A(G)(R*1),R;D(R)(F*1),X;A	X,X;A(G)(X*1),X;J	X,X;AT	a9;D(F)(R*1),R;D-4(R),R;A	R,R;A(G)(R*1),R;J	R,R;S	a9;A	80(E),V;A	96(E),R;A	V,d;u	R,V;K	V,$65536;AT	aa;D-32(d),V;A	V,80(E);A(G)(H*1),V;D(V)(X*4),V;A	V,V;A(G)(V*1),V;J	V,V;Z	a8;D	4(V),R;A(G)(R*1),X;K	X,$2;AH	a8;A$0,(G)(R*1);D	24(V),R;A(G)(R*1),X;J	X,X;AS	a8;A	F,48a;A	V,52a;A	R,60a;A	N,40a;A$4,d;W	g,g;Q	a6;a5:T$20,d;A	60a,R;A	H,g;A	68a,H;a6:D	28(V),R;A(G)(R*1),R;D(R)(d*1),H;A	H,H;A(G)(H*1),H;J	H,H;AT	a7;D(d)(R*1),R;D-4(R),R;A	R,R;A(G)(R*1),R;J	R,R;S	a7;A	d,44a;A	g,36a;A	H,F;B E,(f);A I,8a;A F,12a;O ·Fn15755(SB)
B	m+0(FP),E
B	32(E),G;A	60a,H;A(H)(G*1),X;A	48a,F
A	l0+8(FP),I
A	56a,M;A	64a,P;A	52a,V;A	40a,N;A	44a,d;A	36a,g;a7:D	1(g),H;K	X,H;AU	a5;A	68a,H;a8:T$32,80(E);A(G)(P*1),V;a9:w	N;K	V,N;AU	a3;Q	a2;aa:O Hp5(SB);ab:AE	E,E;Q	ab

TEXT ·Fn15853(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;D	51(I),N;U(N)(G*1),N;AI$0,N;AH	a5
B	E,m+0(FP)
D	24(F),N;A(N)(G*1),N;J	N,N;Z	a4;D	24(I),R;A(R)(G*1),R;J	R,R;S	a3;T$24,N;A(N)(G*1),N;J	N,N;Z	a2;J	M,M;S	a0;W	N,N;Q	ak;a0:D	4(N),R;A(R)(G*1),R;J	R,R;S	a1;W	N,N;Q	ak;a1:D	16(N),X;A(X)(G*1),X;A	M,d;U(d)(G*1),d;A	X,g;W$15104,X;Am$15,g;J	d,d;Z	a7;D	1(M),H;Q	ao;a2:D	4(I),N;A(G)(N*1),G;A	F,I;A	G,F;A$9744377,H;A	M,P;W	V,V;A$1101,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn15809(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;Q	a5;a3:D	4(I),N;A(G)(N*1),G;A	F,I;A	G,F;A$9738660,H;A	M,P;W	V,V;A$1,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn15809(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a4:D	4(I),N;A(G)(N*1),G;A	F,I;A	G,F;A$9738720,H;A	M,P;W	V,V;A$1,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn15809(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a5:
c
a6:
c
a7:A	N,d;A(d)(G*1),d;D(X)(X*8),X;D(X)(X*8),H;T	g,X;AC	R;Am$7,X;D(X)(X*4),X;T	H,X;Am$7,X;D(X)(X*4),X;W	X,H;A	X,g;Am$14,X;T	H,X;W	X,g;A	X,H;Am$26,X;T	g,X;W	X,H;A	X,g;Am$5,X;T	H,X;W	X,g;Am$24,X;T	g,X;A	R,g;q	X,R;D(R)(R*4),H;D(d)(H*4),H;A	H,P;A(P)(G*1),P;J	P,P;S	a8;W	N,N;Q	ak;a8:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,72a;A	d,88a;A	X,84a;A	g,92a;A	R,80a;W	V,V;Q	aa;a9:A	H,P;A	X,H;A	84a,X;aa:AY$-2147483648,X;K	P,X;S	ae;A	H,76a;A	V,68a;D	4(H),X;D	12(N),P;A(G)(P*1),P;A(G)(X*1),X;J	P,P;Z	ab;K	M,X;S	ab;D	8(H),P;A(G)(P*1),P;J	P,P;S	ab;D	12(H),P;A(G)(P*1),P;J	P,P;Z	aj;ab:A	X,I;A	M,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	ac;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),M
A	68a,V;A	72a,N;A	80a,R;A	88a,d;A	92a,g;B	H,G;A	76a,H;Q	ae;ac:A	76a,N;D	8(N),R;A(R)(H*1),R;J	R,R;Z	ad;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),M
A	68a,V;A	80a,R;A	88a,d;A	92a,g;B	H,G;A	N,H;A	72a,N;Q	ae;ad:D	12(N),R;A(R)(H*1),R;J	R,R;Z	ai;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),M
A	68a,V;A	80a,R;A	88a,d;A	92a,g;B	H,G;A	N,H;A	72a,N;ae:D(R)(V*1),X;D	1(X),X;D(R)(V*1),P;J	X,g;Z	af;D	20(H),X;Q	ag;af:A	d,X;ag:A	X,H;A(G)(H*1),H;J	H,H;Z	ah;w	V;u	H,P;w	P;q	g,P;K	P,V;AD	a9;W	N,N;Q	ak;ah:W	N,N;Q	ak;ai:B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),M
B	H,G;A	N,H;aj:D	16(H),N;A(G)(N*1),N;ak:J	N,N;S	am;D	4(I),N;A(G)(N*1),G;A	F,I;A	G,F;A$9744377,H;A	M,P;W	V,V;A$1101,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn15809(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
al:A	E,I;am:D	24(I),E;A	N,(G)(E*1);D	44(I),E;A(G)(E*1),E;J	E,E;S	al;Q	a5;an:w	H;A	d,P;A	g,d;A	P,g;ao:U	R13B,d;T	d,X;D(X)(X*8),X;D(X)(g*1),d;A	H,g;U(g)(G*1),g;Am$7,d;D(d)(d*4),d;J	g,g;S	an;A	d,g;Q	a7

TEXT ·Fn15952(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),H;r	·_consts+960(SB),H;C(H),H;B	64(E),M;j	M,H;AA	a8;B	56(E),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty6(SB),H;j	P,H;S	a7
B	E,m+0(FP)
A	I,l0+8(FP)
B(G),F;A$204,I;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;S	a3;J	E,E;S	a0;B	F,E;W	I,I;A	I,F;A	F,M;A$17,H;A	F,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;W	E,E
A E,r0+16(FP)
c
a0:A	E,68a;B	32(F),G;B	G,72a;D	4(E),I;B	F,E;W	F,F;A$200,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	68a,G;A	G,G;B	72a,H;A$2,(H)(G*1)
B	m+0(FP),E
B E,(f);O ·gcasmFwdFn15095(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),H;A	68a,I;D	156(I),M;A	E,(H)(M*1);J	E,E;Z	a2;B	·_consts+960(SB),M;r	M,H;C(H),H;B	64(G),M;j	M,H;AA	a6;B	56(G),M;y$4,H;B(H)(M*1),E;B	8(H)(M*1),H;B	Ty6(SB),M;j	E,M;S	a5;B(H),F;B	G,E;A$12,I;B	H,G;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;S	a3;J	E,E;S	a1;B	F,E;W	I,I;A	I,F;A	F,M;A$16,H;A	F,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),F;A	68a,I;D	180(I),G;A$0,(F)(G*1);B E,(f);A I,8a;O ·gcasmFwdFn15886(SB)
B	m+0(FP),F
K	40(F),$0;S	a3;W	E,E
A E,r0+16(FP)
c
a1:B	32(F),F;D	8(E),G;A$0,(F)(G*1);A	E,G;B$0,(F)(G*1);A	68a,G;D	20(G),I
A	l0+8(FP),H
A	H,(F)(I*1);D	180(G),I;A	E,(F)(I*1);A	G,E
A E,r0+16(FP)
c
a2:B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn15886(SB)
B	m+0(FP),F
K	40(F),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c
a5:B	M,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);AE	E,E

TEXT ·Fn1605(SB),$40-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;J	I,I;S	a0;W	H,H;Q	a2;a0:A	I,H;A(H)(G*1),H;J	H,H;S	a1;W	H,H;Q	a2;a1:A	H,H;A(H)(G*1),H;a2:J	H,H;Z	a5;D	4(H),M;A(G)(M*1),M;K	M,$18;S	ac;T$-8,I;A	I,I;A(I)(G*1),I;J	I,I;Z	a7;A	I,I;A(I)(G*1),I;J	I,I;S	a3;W	I,I;Q	a4;a3:A	I,I;A(I)(G*1),I;a4:J	I,I;S	a9;Q	a7;a5:
B	E,m+0(FP)
A$11,I;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;A$-1,E
A E,r0+16(FP)
c
a6:W	E,E
A E,r0+16(FP)
c
a7:A$2,E;a8:T$8,F;A	E,(G)(F*1);W	E,E
A E,r0+16(FP)
c
a9:D	4(I),H;A(H)(G*1),H;K	H,$9;Z	aa;K	H,$13;Z	aa;T$20,I;A(I)(G*1),I;J	I,I;S	a9;Q	a7;aa:A$3,E;Q	a8;ab:A	I,H;ac:D	4(H),I;A(I)(G*1),I;K	I,$9;Z	ad;K	I,$13;Z	ad;D	20(H),I;A(I)(G*1),I;J	I,I;S	ab;A$2,E;Q	ae;ad:A$3,E;ae:T$8,F;A	E,(G)(F*1);W	E,E
A E,r0+16(FP)
c

TEXT ·Fn1615(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;J	I,I;S	a0;W	H,H;Q	a2;a0:A	I,H;A(H)(G*1),H;J	H,H;S	a1;W	H,H;Q	a2;a1:A	H,H;A(H)(G*1),H;a2:
B	E,m+0(FP)
J	H,H;Z	a8;D	4(I),M;A(M)(G*1),M;J	M,M;Z	a3;T$8,M;A(M)(G*1),P;K	P,$-1;Z	a3;w	P;A	P,(G)(M*1);a3:D	8(F),M;U(G)(M*1),M;K	M,$1;S	a4;A$9844351,M;W	P,P;Q	a5;a4:A	F,M;A(M)(G*1),M;D	16(M),P;A(P)(G*1),P;T$20,M;a5:D	4(H),V;A(V)(G*1),G;K	G,$11;AN	a6;C	G,F;A$1,G;z	F,G;J$2054,G;S	a7;a6:A	H,I;A	M,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15427(SB)
B	m+0(FP),G
K	40(G),$0;S	a9;W	E,E
A E,r0+16(FP)
c
a7:A	H,68a;A	P,60a;A	M,64a;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn1784(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G;A	68a,H;T$32,H;A(H)(G*1),I;A	64a,F;A	60a,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15386(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a9;A	68a,I;A	E,F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15399(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a9;W	E,E
A E,r0+16(FP)
c
a8:A$11,I;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;Z	aa;a9:W	E,E
A E,r0+16(FP)
c
aa:A$-1,E
A E,r0+16(FP)
c

TEXT ·Fn16236(SB),$112-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;D-16(H),G;B	32(E),P;A	G,80(E);J	I,I;S	a0;W	F,F;Q	aa;a0:A	I,V;A(V)(P*1),N;J	N,N;S	a1;W	F,F;Q	aa;a1:
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,88a;A	G,72a;B	V,96a;A	N,80a;D-32(H),R;A	R,80(E);A	N,R;r	P,R;AP(R),R;J	R,R;AT	a2;U	R11B,R;K	R,$58;Z	a6;D-20(H),M;A$1,(P)(M*1);Q	a3;a2:D-20(H),G;A$4,(P)(G*1);D-20(H),F;A	N,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15595(SB);C 16a,E;J	E,E;AT	a5;A	E,R
B	m+0(FP),E
a3:A	R,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15206(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	a4;B	G,E;A	72a,G
A	l0+8(FP),I
B	96a,V;A	80a,N;B	H,P;A	88a,H;Q	a6;a4:A	88a,F;D-20(F),P;A(P)(H*1),V;K	V,$50000;AN	ai;A	P,92a;D-50000(V),N;A	80a,R;T	R,V;Al	N;Q	ad;a5:
B	m+0(FP),E
B	32(E),P;A	72a,G
A	l0+8(FP),I
A	88a,H;B	96a,V;A	80a,N;a6:A	G,80(E);J	N,N;Z	a9;A(P)(V*1),G;K	N,G;S	a7;W	F,F;Q	aa;a7:A	N,84a;A	N,F;u	G,F;A	G,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15577(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	ab;B	32(G),V;J	E,E;S	a8
A	l0+8(FP),N
D	8(N),R;A$15,(V)(R*1);T$12,N;A(N)(V*1),P;J	P,P;Z	a8;A	E,64a;D	132(P),N;A(N)(V*1),I;D	128(P),N;A(N)(V*1),M;T$136,P;B	G,E;W	F,F;A$12,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),G
K	40(G),$0;S	ab;B	32(G),V;A	64a,E;a8:B	96a,F;A	84a,I;A	I,(V)(F*1);A	88a,H;A	E,F;B	G,E;Q	aa;a9:A	G,V;A$8738576,(P)(V*1);A$7,F;A$9742251,M;A	G,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn16140(SB)
B	m+0(FP),G
K	40(G),$0;S	ab;B	G,E;A	88a,H;W	F,F;aa:A	H,80(E);A	F,E
A E,r0+16(FP)
c
ab:W	E,E
A E,r0+16(FP)
c
ac:A	76a,R;T	V,R;u	V,N;A	88a,F;A	R,V;ad:A	V,76a;A	N,68a;A	V,R;r	H,R;AP(R),R;J	R,R;AT	ae;U	R11B,R;K	R,$58;Z	ag;A$1,(H)(P*1);Q	af;ae:A$4,(H)(P*1);T$-20,F;B	G,E;A	V,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15595(SB);C 16a,E;J	E,E;AT	ak
B	m+0(FP),G
A	E,R;af:B	G,E;A	R,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15205(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	aj;A	92a,P;A(P)(H*1),V;A	68a,N;K	N,V;AD	ac;Q	ah;ag:B	G,E;A	72a,G
A	l0+8(FP),I
B	96a,V;A	76a,N;B	H,P;A	F,H;Q	a6;ah:A	88a,F;ai:B	G,E;A	72a,G
A	l0+8(FP),I
B	96a,V;W	N,N;B	H,P;A	F,H;Q	a6;aj:B	G,E;A	72a,G
A	l0+8(FP),I
B	96a,V;A	76a,N;B	H,P;A	88a,H;Q	a6;ak:
B	m+0(FP),E
B	32(E),P;A	72a,G
A	l0+8(FP),I
A	88a,H;B	96a,V;A	76a,N;Q	a6

TEXT ·Fn16237(SB),$112-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;D-16(H),G;B	32(E),P;A	G,80(E);J	I,I;S	a0;W	F,F;Q	aa;a0:A	I,V;A(V)(P*1),N;J	N,N;S	a1;W	F,F;Q	aa;a1:
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,88a;A	G,72a;B	V,96a;A	N,80a;D-32(H),R;A	R,80(E);A	N,R;r	P,R;AP(R),R;J	R,R;AT	a2;U	R11B,R;J	R,R;Z	a6;D-20(H),M;A$1,(P)(M*1);Q	a3;a2:D-20(H),G;A$4,(P)(G*1);D-20(H),F;A	N,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15595(SB);C 16a,E;J	E,E;AT	a5;A	E,R
B	m+0(FP),E
a3:A	R,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15206(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	a4;B	G,E;A	72a,G
A	l0+8(FP),I
B	96a,V;A	80a,N;B	H,P;A	88a,H;Q	a6;a4:A	88a,F;D-20(F),P;A(P)(H*1),V;K	V,$50000;AN	ai;A	P,92a;D-50000(V),N;A	80a,R;T	R,V;Al	N;Q	ad;a5:
B	m+0(FP),E
B	32(E),P;A	72a,G
A	l0+8(FP),I
A	88a,H;B	96a,V;A	80a,N;a6:A	G,80(E);J	N,N;Z	a9;A(P)(V*1),G;K	N,G;S	a7;W	F,F;Q	aa;a7:A	N,84a;A	N,F;u	G,F;A	G,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15577(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	ab;B	32(G),V;J	E,E;S	a8
A	l0+8(FP),N
D	8(N),R;A$15,(V)(R*1);T$12,N;A(N)(V*1),P;J	P,P;Z	a8;A	E,64a;D	132(P),N;A(N)(V*1),I;D	128(P),N;A(N)(V*1),M;T$136,P;B	G,E;W	F,F;A$12,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),G
K	40(G),$0;S	ab;B	32(G),V;A	64a,E;a8:B	96a,F;A	84a,I;A	I,(V)(F*1);A	88a,H;A	E,F;B	G,E;Q	aa;a9:A	G,V;A$8738576,(P)(V*1);A$7,F;A$9742251,M;A	G,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn16140(SB)
B	m+0(FP),G
K	40(G),$0;S	ab;B	G,E;A	88a,H;W	F,F;aa:A	H,80(E);A	F,E
A E,r0+16(FP)
c
ab:W	E,E
A E,r0+16(FP)
c
ac:A	76a,R;T	V,R;u	V,N;A	88a,F;A	R,V;ad:A	V,76a;A	N,68a;A	V,R;r	H,R;AP(R),R;J	R,R;AT	ae;U	R11B,R;J	R,R;Z	ag;A$1,(H)(P*1);Q	af;ae:A$4,(H)(P*1);T$-20,F;B	G,E;A	V,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15595(SB);C 16a,E;J	E,E;AT	ak
B	m+0(FP),G
A	E,R;af:B	G,E;A	R,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15205(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	aj;A	92a,P;A(P)(H*1),V;A	68a,N;K	N,V;AD	ac;Q	ah;ag:B	G,E;A	72a,G
A	l0+8(FP),I
B	96a,V;A	76a,N;B	H,P;A	F,H;Q	a6;ah:A	88a,F;ai:B	G,E;A	72a,G
A	l0+8(FP),I
B	96a,V;W	N,N;B	H,P;A	F,H;Q	a6;aj:B	G,E;A	72a,G
A	l0+8(FP),I
B	96a,V;A	76a,N;B	H,P;A	88a,H;Q	a6;ak:
B	m+0(FP),E
B	32(E),P;A	72a,G
A	l0+8(FP),I
A	88a,H;B	96a,V;A	76a,N;Q	a6

TEXT ·Fn16721(SB),$88-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;A	P,P;A$0,(G)(P*1);D	12(M),P;D	2492(I),V;A	H,H;A(P)(G*1),P;A	P,72a;A(G)(V*1),G;A	G,76a;A	F,I;B	H,F;A$1,M;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a2;B	32(G),H
A	l2+16(FP),P
T$4,P;A(H)(P*1),F;B	G,E
A	l1+12(FP),I
A$2,M;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a2;B	G,E
A	l1+12(FP),I
A$2,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn18859(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a2;B	32(G),H
A	l0+8(FP),P
D	2484(P),V;A(V)(H*1),F;J	F,F;Z	a0;B	G,E
A	l1+12(FP),I
W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18855(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a2
A	l0+8(FP),P
a0:A	72a,F;D	1024(F),H;A	76a,V;J	V,V;v	H,F;J	F,F;S	a1;A$1,E;Q	a5;a1:B	G,E
A	l1+12(FP),I
A	l4+24(FP),M
B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18856(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a2;A$1,E;Q	a5;a2:B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$9125522,I;A$1578,F;A$8496847,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a3
A	l0+8(FP),I
A$80,F;A$786691,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn16699(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+32(FP)
c
a4:W	E,E;a5:
A E,r0+32(FP)
c

TEXT ·Fn16793(SB),$88-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;D	2252(I),H;U(G)(H*1),P;J	P,P;Z	a6
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,76a;K	M,$128;S	a0;D	60(I),P;A(P)(G*1),P;J	P,P;S	a0;D	2284(I),P;A(P)(G*1),P;J	P,P;Z	a0;D	2436(I),P;A(P)(G*1),G;J	G,G;S	a0;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn16749(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;K	E,$2;AH	a5;B	G,E
A	l1+12(FP),F
a0:A	F,I;A$1,F;A$2,M;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a2;B	G,E
A	l1+12(FP),I
A$2,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn18859(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a2;B	32(G),H;A	76a,P;U(H)(P*1),F;B	G,E
A	l1+12(FP),I
A$1,M;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a2;B	G,E
A	l1+12(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn18860(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;J	E,E;Z	a1;A$1,E;Q	a5;a1:B	F,G;a2:B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$9121362,I;A$148,F;A$8762476,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a3
A	l0+8(FP),I
A$80,F;A$786691,M;W	H,H;A	H,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+32(FP)
c
a4:W	E,E;a5:
A E,r0+32(FP)
c
a6:A$2,E
A E,r0+32(FP)
c

TEXT ·Fn1689(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),M
B	32(E),G;A	80(E),P;D-16(P),V;A	V,80(E);A	I,N;A(N)(G*1),R;J	R,R;S	a0;W	R,R;Q	a2;a0:A	R,R;A(R)(G*1),R;J	R,R;S	a1;W	R,R;Q	a2;a1:A	R,R;A(R)(G*1),R;a2:AQ	F,F;AT	a9;J	R,R;Z	a9
B	E,m+0(FP)
A	I,l0+8(FP)
B	F,l1+16(FP)
A	M,l2+24(FP)
A	P,64a;A	V,68a;B	N,80a;A	R,76a;A	R,M;B	F,H;A	I,F;A	V,I;B E,(f);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn1681(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;B	32(E),G;A	68a,H;A	H,H;A(H)(G*1),H;J	H,H;S	a6;A	76a,H;D	4(H),P;A(G)(P*1),P;K	P,$5;S	a5;D	32(H),M;A(M)(G*1),I;T$8,H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn15112(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;A	76a,M;D	16(M),P;A	E,(H)(P*1);D	12(M),P;A	E,(H)(P*1);J	E,E;S	a3;D	40(M),P;A$0,(H)(P*1);Q	a4;a3:D	40(E),P;A(P)(H*1),P;D	40(M),V;A	P,(H)(V*1);a4:B	G,E;B	H,G;A	M,H;a5:D	12(H),P;A(G)(P*1),H;a6:A	64a,P;D-8(P),V;B(G)(V*1),V;AQ	V,V;AS	a8;J	H,H;S	ad;Q	a8;a7:
c
a8:J	H,H;S	aa
A	l2+24(FP),M
a9:D	8(M),F;A$1,(G)(F*1);Q	ab;aa:A	H,72a;B	80a,P;A(G)(P*1),M;A	H,I
A	l2+24(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn1735(SB)
B	m+0(FP),E
K	40(E),$0;S	a7
A	l0+8(FP),I
A	72a,F
B	l1+16(FP),M
A	l2+24(FP),H
B E,(f);A I,8a;A F,12a;B M,16a;A H,24a;O ·gcasmFwdFn1682(SB)
B	m+0(FP),G
K	40(G),$0;S	a7;B	G,E;A	64a,P;ab:A	P,80(E)
c
ac:DECQ	V;ad:T$24,H;A(H)(G*1),H;j	V,$2;AH	a8;J	H,H;S	ac;Q	a8

TEXT ·Fn16951(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;D	2636(I),H;A(G)(H*1),G;J	G,G;S	a5
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,68a;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn16317(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a1;J	E,E;Z	a4;B	G,E;B E,(f);O ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a1;B	32(F),G;A	68a,H;A	E,(G)(H*1);J	E,E;S	a0;B	F,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;A$9133899,I;A$2823,F;A$9153441,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a1
A	l0+8(FP),I
A$80,F;A$786691,M;W	H,H;A	H,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),G
K	40(G),$0;S	a1;W	E,E
A E,r0+16(FP)
c
a0:
A	l0+8(FP),H
T$296,H;A(H)(G*1),G;A	E,I;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17999(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a1;J	E,E;S	a3;B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;A$9133899,I;A$2828,F;A$9153441,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a1
A	l0+8(FP),I
A$80,F;A$786691,M;W	H,H;A	H,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),F;A	68a,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn17985(SB)
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:B	32(F),F;A	68a,G;A$0,(F)(G*1);W	E,E
A E,r0+16(FP)
c
a3:A$1,E
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c
a5:A$1,E
A E,r0+16(FP)
c

TEXT ·Fn17012(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;A	80(E),H;A	H,72a;D-16(H),V;A	V,80(E);A	F,N;B	N,88a;A(N)(G*1),N;D-4(H),R;A	R,84a;A	N,(G)(R*1);D-4(H),I;A	I,80a;D-8(H),F;D-12(H),G;A	V,H;A	M,P;A	G,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn17043(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a3;AI$7,E;AD	a0;A$102,E;Q	a1;a0:B	32(G),H;A	72a,P;D-12(P),V;A(H)(V*1),V;K	V,$6;Z	a2;A$116,E;a1:A	E,76a;B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$9122547,I;A$242,F;A$9197158,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$13,I;A	76a,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;W	E,E;Q	a6;a2:T$-8,P;A(P)(H*1),M;B	G,E
A	l0+8(FP),I
A	80a,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17013(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+24(FP)
c
a4:J	E,E;S	a5;W	E,E;Q	a6;a5:B	32(G),F;A	84a,I;A(I)(F*1),I;B	88a,H;A	I,(F)(H*1);a6:A	72a,F;A	F,80(G)
A E,r0+24(FP)
c

TEXT ·Fn17142(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AJ	AL,(E);B E,(f);A I,8a;O ·gcasmFwdFn19055(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;J	E,E;Z	a7;A	E,52a;B	F,E;A$24126696,I;B E,(f);A I,8a;O ·gcasmFwdFn17099(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;J	E,E;Z	a4;A	E,56a;B	32(F),G
A	l1+12(FP),H
K	H,$-1;Z	a3;D	4(E),M;A	M,60a;A(G)(M*1),P;J	P,P;S	a1;B	F,E;A$24126376,I;B E,(f);A I,8a;O ·gcasmFwdFn17099(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),G;A	60a,H;A	E,(G)(H*1);J	E,E;S	a0;A	56a,I;A	I,H;A$0,(G)(H*1);Q	a5;a0:A	56a,E;a1:A	E,H;B	H,64a;A(G)(H*1),I;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn17014(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),G;B	64a,H;A	52a,P;A	P,(G)(H*1)
A	l1+12(FP),F
J	F,F;Z	a2;A	60a,H;A(H)(G*1),I
A	l2+16(FP),M
B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17036(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;A	56a,E
A E,r0+24(FP)
c
a2:A	56a,E
A E,r0+24(FP)
c
a3:A	E,H;B	H,64a;A(H)(G*1),I;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn17014(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),F;B	64a,G;A	52a,H;A	H,(F)(G*1);A	56a,G;T$4,G;A	G,60a;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn17124(SB)
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),F;A	60a,G;A$0,(F)(G*1);A	56a,E
A E,r0+24(FP)
c
a4:A	E,I;a5:B	F,E;A$24126696,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17094(SB)
B	m+0(FP),G
K	40(G),$0;Z	a7;a6:W	E,E
A E,r0+24(FP)
c
a7:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn17182(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);A$32,I;A$9130557,F;A$47,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;J	E,E;S	a0;W	E,E;Q	a2;a0:A	E,56a;B	32(G),H;A	E,P;A$4096,(H)(P*1);B	G,E;A$4096,I;A$9130557,F;A$52,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),H;A	56a,I;D	8(I),P;A	E,(H)(P*1);J	E,E;S	a1;B	G,E;A$9130557,F;A$54,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;W	E,E
A E,r0+16(FP)
c
a1:A	P,60a;D	4(I),P;A$4096,(H)(P*1);B	G,E;A$4096,I;A$9130557,F;A$58,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),H;A	56a,P;D	20(P),V;A	E,(H)(V*1);J	E,E;Z	a3
A	l0+8(FP),F
D	40(F),G;A	P,(H)(G*1);D	20(F),G;A$1,(H)(G*1);T$28,F;A$0,(H)(F*1);A$1,E;a2:
A E,r0+16(FP)
c
a3:A	60a,P;A(H)(P*1),I;B	G,E;A$9130557,F;A$60,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A	56a,I;A$9130557,F;A$61,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn17258(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);J	I,I;Z	a2
A	I,l0+8(FP)
J	F,F;AF	a0;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,F
B	m+0(FP),E
a0:A	F,52a;A$24127388,I;B E,(f);A I,8a;O ·gcasmFwdFn17197(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;J	E,E;S	a1;W	E,E
A E,r0+16(FP)
c
a1:B	32(F),F;D	40(E),G;A(G)(F*1),G;A	G,I;A(F)(I*1),I;D	8(I),H;A	52a,M;A	M,(F)(H*1);D	4(I),P
A	l0+8(FP),V
A	V,(F)(P*1);T$4,G;A	I,I;A	M,(F)(I*1);A(F)(G*1),G;B(F)(H*1),H;D	8(G),M;B	H,(F)(M*1);B(F)(I*1),I;A	G,G;B	I,(F)(G*1);D	36(E),G;A$0,(F)(G*1);D	28(E),G;AY$512,(F)(G*1)
A E,r0+16(FP)
c
a2:B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$9126314,I;A$90,F;A$8863616,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$32,I;A$786690,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn17449(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),H;D-16(H),P;A	P,80(E);B	64(E),P;C	I,V;j	P,V;AA	ac;B	56(E),P;B	V,N;y$4,V;B(V)(P*1),R;B	8(V)(P*1),G;B	Ty5(SB),I;j	R,I;S	ab
B	E,m+0(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,56a;B	N,88a;B	V,80a;B(G),H;A	M,I;W	F,F;n$-32;O	H;n$32
B	m+0(FP),H
K	40(H),$0;S	a5;J	E,E;AU	a0;W	E,E;Q	a4;a0:A	E,76a;A	E,I;A$9124952,F;A$44,M;B	H,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;J	E,E;S	a1;B	G,H;W	E,E;Q	a4;a1:B	32(G),H;A	56a,F;D-4(F),M;A	E,(H)(M*1);B	64(G),H;B	88a,M;j	H,M;AA	aa;B	56(G),H;B	80a,M;B(M)(H*1),P;B	8(M)(H*1),H;B	Ty5(SB),I;j	P,I;S	a9;A	E,72a;B(H),M;T$-4,F;B	G,E
A	l2+16(FP),I
B	H,G;n$-32;O	M;n$32
B	m+0(FP),E
K	40(E),$0;S	a5
A	l1+12(FP),I
A	72a,F;A	76a,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17210(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;A	76a,H;K	E,H;Z	a2;W	F,F;Q	a7;a2:A$1,E;a3:A	E,60a;B	G,E;A	72a,I;A$9124952,F;A$62,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;B	G,H;A	60a,E;a4:A	56a,F;A	F,80(H)
A E,r0+24(FP)
c
a5:W	E,E
A E,r0+24(FP)
c
a6:A	68a,F;a7:J	E,E;AS	a8;D(F)(E*1),P;A	P,68a;u	E,H;A	H,64a;A	72a,V;D(P)(V*1),F;B	G,E
A	l1+12(FP),I
A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17210(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;A	64a,H;K	E,H;S	a6;Q	a2;a8:W	E,E;Q	a3;a9:B	P,E;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	R,E;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);AE	E,E

TEXT ·Fn17563(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AJ	AL,(E);A$128,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17205(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;J	E,E;AT	a0;B	32(G),P
A	l2+16(FP),V
A	V,V;B	V,72a;A$0,(P)(V*1)
A	l1+12(FP),N
A	N,N;B	N,64a;A$0,(P)(N*1);W	E,E;Q	a2;a0:A$-1,E
A E,r0+24(FP)
c
a1:B	72a,V;B	64a,N;A	F,E;a2:A	E,60a;A(P)(V*1),F;T$10240,F;A	F,(P)(V*1);A(P)(N*1),I;B	G,E;A$9132289,M;A$965,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18828(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),H;J	E,E;Z	a4;B	64a,P;A	E,(H)(P*1);A	60a,H;D(H)(E*1),F;B	G,E
A	l0+8(FP),I
A$10240,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17207(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;J	E,E;AS	a3;A	E,56a;B	G,E
A	l0+8(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn17216(SB);C 16a,E;A	56a,F;A	60a,G;T	G,F
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),P;K	E,$1;S	a1;B	72a,G;A	F,(P)(G*1);A$1,E
A E,r0+24(FP)
c
a3:B	32(G),H;a4:B	64a,P;A(H)(P*1),I;B	G,E;A$9132289,F;A$980,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),F;B	64a,G;A$0,(F)(G*1);Q	a0;a5:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn1757(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;D	24(I),G;A	G,84a;A(G)(F*1),G;D	16(I),H;A(H)(F*1),F;NOTL	F;AB$30,F;q$1,F;u	F,G;z$4,G;D	72(G),I;B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a0;B	32(F),G;D	16(E),H;B$0,(G)(H*1);D	8(E),P;B$0,(G)(P*1);A	E,P;B$0,(G)(P*1);B	·_consts+112(SB),P;A(P)(G*1),P
A	l0+8(FP),I
A	I,M;Q	a2;a0:W	E,E
A E,r0+16(FP)
c
a1:A	V,I;a2:A	I,V;U(V)(G*1),V;K	V,$1;S	a3;D	364(I),V;A(V)(G*1),V;T$84,V;A(V)(G*1),V;K	V,P;Z	a4;a3:D	8(I),V;A(V)(G*1),V;J	V,V;S	a1;a4:A	E,68a;A	H,80a;D	4(I),P;A(P)(G*1),I;A	I,72a;D	8(I),P;B(P)(G*1),V;AQ	V,V;S	a5;A	P,76a;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),G;A	76a,F;B(F)(G*1),V;A	68a,E
B	m+0(FP),F
A	72a,I;A	80a,H
A	l0+8(FP),M
a5:B	·_consts+120(SB),P;A(P)(G*1),P;B	·_consts+128(SB),N;A(N)(G*1),N;AY	V,N;D(P)(N*4),N;A	N,N;A(N)(G*1),N;K	N,$-1;Z	a6;D(P)(N*1),R;D	24(R),R;A	R,R;A(R)(G*1),R;T	P,N;K	R,I;Z	am;A	P,60a;B	V,88a;Q	an;a6:W	I,I;a7:J	I,I;Z	a8;A	I,P;A(G)(P*1),P;Q	a9;a8:W	P,P;a9:A	P,(G)(H*1);D	24(E),I;A	I,56a;B	F,E;A	M,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;S	a0;B	32(G),F;A	68a,G;D	48(G),I;A$0,(F)(I*1);A	84a,I;A(I)(F*1),I;J	I,I;Z	ad
A	l0+8(FP),H
D	19(H),M;U(M)(F*1),M;AI$1,M;AD	aa;D	216(H),M;A(M)(F*1),M;J	M,M;S	ab;aa:D	32(H),M;Q	ac;ab:B	·_consts+136(SB),P;A(P)(F*1),P;T	M,P;A	P,P;A(P)(F*1),M;ac:A	M,M;A(M)(F*1),M;A	I,P;z$4,I;A	H,H;U(H)(F*1),H;T$56,G;T	M,I;K	H,$1;S	ak;A	P,H;q$3,P;J	P,P;S	ai;Q	ae;ad:A	56a,E
A E,r0+16(FP)
c
ae:AC	H;q$268435455,H;K	H,$3;AD	ag;Q	ad;af:T$64,G;A	H,M;ag:D	8(M),H;B(H)(F*1),H;D	8(G),P;B	H,(F)(P*1);A	M,H;B(H)(F*1),H;A	G,P;B	H,(F)(P*1);D	24(M),H;A	H,H;B(H)(F*1),H;D	24(G),P;A	P,P;B	H,(F)(P*1);D	16(M),H;A	H,H;B(H)(F*1),H;D	16(G),P;A	P,P;B	H,(F)(P*1);D	40(M),H;A	H,H;B(H)(F*1),H;D	40(G),P;A	P,P;B	H,(F)(P*1);D	32(M),H;A	H,H;B(H)(F*1),H;D	32(G),P;A	P,P;B	H,(F)(P*1);D	48(M),H;A	H,H;B(H)(F*1),H;D	48(G),P;A	P,P;B	H,(F)(P*1);D	56(M),H;A	H,H;B(H)(F*1),H;D	56(G),P;A	P,P;B	H,(F)(P*1);D	64(M),H;K	H,I;S	af;Q	ad;ah:AC	P;ai:D	8(M),V;B(V)(F*1),V;D	8(G),N;B	V,(F)(N*1);A	M,V;B(V)(F*1),V;A	G,N;B	V,(F)(N*1);T$16,G;T$16,M;K	P,$1;S	ah;Q	ae;aj:T$16,G;A	H,M;ak:D	4(M),H;A	H,H;A(H)(F*1),H;A	M,P;A(P)(F*1),P;D	8(M),V;A	V,V;A(V)(F*1),V;D	8(G),N;A	N,N;A	V,(F)(N*1);D	4(G),N;A	N,N;A	H,(F)(N*1);A	G,H;A	P,(F)(H*1);J$65280,V;Z	al;A	P,H;w(F)(H*1);al:D	12(M),H;A	H,H;A(H)(F*1),H;D	12(G),P;A	P,P;A	H,(F)(P*1);D	16(M),H;K	H,I;S	aj;Q	ad;am:A	N,I;Q	a7;an:D	16(N),X;B(G)(X*1),X;j	X,V;S	ao;J	R,R;Z	ao;D	16(R),X;A(G)(X*1),X;D	16(I),d;A(G)(d*1),d;K	d,X;S	ao;A	N,64a;D	20(R),G;D	20(I),H;B	F,E;A	G,I;A	H,F;A	X,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	aq;A	68a,E;B	G,F;A	72a,I
A	l0+8(FP),M
A	60a,P;B	88a,V;A	64a,N;B	H,G;A	80a,H;ao:T$12,N;A(N)(G*1),N;K	N,$-1;Z	ap;D(N)(P*1),R;D	24(R),R;A	R,R;A(G)(R*1),R;T	P,N;K	R,I;S	an;Q	am;ap:W	I,I;Q	a7;aq:A	68a,E;B	G,F
A	l0+8(FP),M
B	H,G;A	64a,N;A	80a,H;Q	am

TEXT ·Fn17673(SB),$56-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
AJ	AL,(E);B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17777(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;S	a2;B	32(G),H
A	l1+12(FP),M
D	16(M),P;A(P)(H*1),P;J	P,P;Z	a1;D	12(P),V;A(V)(H*1),V;B	·_consts+968(SB),N;A(H)(N*1),N;J	V,V;A$1,E;A$-1,R;v	R,E;K	N,V;S	aa;D	4(P),N;A(N)(H*1),N;B	·_consts+976(SB),X;A(X)(H*1),X;K	X,N;AT	aa;J	V,V;A$1,V;v	V,R;K	X,N;AU	ab;J	N,N;AS	a0;A	P,P;A(P)(H*1),P;B	·_consts+984(SB),X;A(X)(H*1),X;D(P)(N*4),P;D-4(P),P;D(X)(N*4),X;D-4(X),X;w	N;Q	ad;a0:W	E,E;Q	a4;a1:A$1,V;A$1,E;Q	a4;a2:B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$9127586,I;A$326,F;A$8586123,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$16,I;A$106,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;W	E,E
A E,r0+32(FP)
c
a3:W	E,E
A E,r0+32(FP)
c
a4:J	E,E;S	a9
A	l2+16(FP),I
J	I,I;Z	a5;T$8,M;A(M)(H*1),F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a8;B	32(G),H
A	l2+16(FP),M
T$12,M;A$0,(H)(M*1)
A	l1+12(FP),M
A$1,V;a5:
A	l3+20(FP),I
J	I,I;Z	a6;T$12,M;A(H)(M*1),F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a7;B	32(G),F
A	l3+20(FP),G
T$12,G;A$0,(F)(G*1);A$1,V;a6:A	V,E
A E,r0+32(FP)
c
a7:W	E,E
A E,r0+32(FP)
c
a8:W	E,E
A E,r0+32(FP)
c
a9:B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$9127586,I;A$331,F;A$8586123,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$16,I;A$786689,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;W	E,E
A E,r0+32(FP)
c
aa:A$1,V;Q	a4;ab:A	R,E;Q	aa;ac:T$-4,P;T$-4,X;ad:A	P,d;A(d)(H*1),d;A	X,g;A(g)(H*1),g;K	g,d;AH	aa;AN	ab;AC	N;K	N,$2;AF	ac;W	E,E;Q	a4

TEXT ·Fn17724(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;A	80(E),H;D-16(H),P;A	P,80(E);D-4(H),V;A$0,(G)(V*1);D-4(H),V;K	H,$4;Z	a0;D	8(I),N;A(N)(G*1),R;T$8,R;A(R)(G*1),R;A	V,X;A	R,(G)(X*1);A(G)(N*1),N;A(N)(G*1),N;D-8(H),R;A	R,R;A	N,(G)(R*1);a0:A	H,60a;A	V,64a;K	H,$16;Z	a1;D	4(I),N;A(N)(G*1),N;A	P,R;A	N,(G)(R*1);a1:
B	E,m+0(FP)
A	P,H;A(H)(G*1),I;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17723(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),H;A	60a,I;D-12(I),P;A	E,(H)(P*1);J	E,E;S	a2;W	F,F;Q	a4;a2:A	P,68a;D-8(I),P;A(P)(H*1),M;T$-12,I;B	G,E;A	64a,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17699(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;J	E,E;Z	a3;B	32(G),F;A	68a,I;A(I)(F*1),F;Q	a7;a3:B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;A$9132419,I;A$833,F;A$9365942,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;A$16,I;A$142,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),F;A	68a,G;A(G)(F*1),F;B	E,G;a4:B	G,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn17726(SB)
B	m+0(FP),F
K	40(F),$0;Z	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:B	F,G;W	F,F;a7:A	60a,I;A	I,80(G);A	F,E
A E,r0+24(FP)
c

TEXT ·Fn18169(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
AJ	AL,(E);J	M,M;Z	a6;B	32(E),G;A	F,H;r	G,H;AP(H),H;J	H,H;AT	a6
A	V,l5+28(FP)
A	I,H;B	H,64a;A(H)(G*1),G;A	G,60a;J	G,G;S	a0
A	F,l1+12(FP)
A	M,l2+16(FP)
B E,(f);O ·gcasmFwdFn17308(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a7;B	32(F),G;B	64a,H;A	E,(G)(H*1);J	E,E;Z	a5
A	l1+12(FP),F
A	l2+16(FP),M
A	E,G
B	m+0(FP),E
a0:A	F,I;A	M,F;A	G,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17317(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;A	60a,F;AY	E,F;J	F,F;S	a4;B	32(G),F;B	64a,H;A(H)(F*1),I;J	I,I;Z	a3
A	l5+28(FP),M
T$20,M;U(F)(M*1),F;AI$0,F;AD	a1;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn17305(SB)
B	m+0(FP),F
K	40(F),$0;S	a7;B	32(F),F;Q	a2;a1:B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn17307(SB)
B	m+0(FP),F
K	40(F),$0;S	a7;B	32(F),F;a2:B	64a,G;A$0,(F)(G*1);a3:W	E,E
A E,r0+32(FP)
c
a4:J	E,E;Ac	CL;U	CL,E
A E,r0+32(FP)
c
a5:W	E,E
A E,r0+32(FP)
c
a6:B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A$9126178,I;A$122,F;A$8821490,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A$13,I;A$219,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;Z	a8;a7:W	E,E
A E,r0+32(FP)
c
a8:W	E,E
A E,r0+32(FP)
c

TEXT ·Fn1820(SB),$104-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),V;A	V,68a;D-16(V),N;A	N,80(E);D	28(I),R;D	27(I),X;U(G)(X*1),X;A(R)(G*1),F;AI$3,X;AD	a0;A$10,I;W	M,M;A	M,H;A	H,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;Z	a2;Q	a3;a0:
A	I,l0+8(FP)
A	N,92a;A	F,88a;D	48(I),G;A	G,76a;J	F,F;A$0,I;v	G,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn1821(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a2;B	32(G),F
A	l0+8(FP),H
T$16,H;A(H)(F*1),I;T$-80,I;A	I,84a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn1813(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A	88a,G;J	G,G;Z	a1;B	32(E),H;A	76a,F;Q	a5;a1:A	84a,I;B E,(f);A I,8a;O ·gcasmFwdFn1822(SB)
B	m+0(FP),F
K	40(F),$0;S	a3;B	F,G;a2:A	68a,E;A	E,80(G)
c
a3:
c
a4:B	32(E),H;AC	G;A	80a,F;T$16,F;a5:A	F,80a;A	G,72a;A	F,G;A(H)(G*1),F;A	92a,M;A	M,G;A	F,(H)(G*1);D	4(F),G;A(G)(H*1),G;A	68a,P;T$-8,P;J$64,G;A$262,G;A$6,V;v	V,G;A	G,(H)(P*1);A	84a,I;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13284(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;S	a3;A	72a,G;K	G,$1;S	a4;Q	a1

TEXT ·Fn18340(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
B	32(E),G;A	80(E),N;D-32(N),R;A	R,80(E);B	·_consts+992(SB),R;U(G)(R*1),R;D-8(N),X;t	R11B,(G)(X*1);B	·_consts+1000(SB),R;B(G)(R*1),R;D-16(N),X;B	R,(G)(X*1);K	P,$255;AA	a0;W	F,F;Q	a8;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
A	N,60a;D-17(N),H;t	R8B,(G)(H*1);D-18(N),H;r	H,G;J	M,M;Ac(G);A$9376737,F;A	V,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18003(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;S	a1;B	G,E;A	60a,N;W	F,F;Q	a8;a1:A	E,64a
A	l1+12(FP),I
A	E,F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17991(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;S	a2;W	F,F;Q	a5;a2:A	60a,F;T$-16,F;B	G,E
A	l1+12(FP),I
A$8,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17992(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;S	a3;W	F,F;Q	a5;a3:A	60a,F;T$-18,F;B	G,E
A	l1+12(FP),I
A$2,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17992(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;S	a4;W	F,F;Q	a5;a4:B	G,E
A	l1+12(FP),I
A	l3+20(FP),F
A	l4+24(FP),M
B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17992(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;A$0,F;A$-1,H;v	H,F;a5:A	F,68a;B	G,E;A	64a,I;B E,(f);A I,8a;O ·gcasmFwdFn17981(SB)
B	m+0(FP),F
K	40(F),$0;Z	a7;a6:W	E,E
A E,r0+32(FP)
c
a7:B	F,E;A	60a,N;A	68a,F;a8:A	N,80(E);A	F,E
A E,r0+32(FP)
c

TEXT ·Fn18367(SB),$96-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
A	80(E),G;A	96(E),H;A	G,P;u	H,G;K	G,$65536;AF	a0;O Hp5(SB);Q	ac;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
B	32(E),F;D-32(P),G;A	G,80(E);D	12(I),G;A(G)(F*1),F;A	F,76a;B E,(f);O ·gcasmFwdFn18877(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a7;J	E,E;S	a1;W	E,E;Q	a9;a1:A	E,80a;B	32(F),G;A	76a,M;D	72(M),P;A	P,84a;A(P)(G*1),H;T$9,M;A	E,I;B	F,E;A$9137268,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18886(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;S	a2;W	E,E;W	F,F;Q	a6;a2:B	32(G),P;A	76a,V;T$68,V;A(V)(P*1),M;J	M,M;S	a3;A$2,E;Q	a5;a3:A	84a,V;A(V)(P*1),H;B	G,E;A	80a,I;A$8438167,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18886(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;S	a4;W	E,E;W	F,F;Q	a6;a4:A$3,E;a5:A	E,64a;B	G,E;A	80a,I;B E,(f);A I,8a;O ·gcasmFwdFn18887(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a7;B	64(F),H
A	l2+16(FP),P
C	P,P;j	H,P;AA	ab;B	56(F),H;y$4,P;B(H)(P*1),V;B	8(H)(P*1),G;B	Ty0(SB),I;j	V,I;S	aa;A	E,60a;B(G),H
A	l1+12(FP),I
A	E,M;B	F,E;A	64a,F;n$-32;O	H;n$32
B	m+0(FP),H
K	40(H),$0;S	a7;B	H,G;A	E,F;A	60a,E;a6:A	F,68a;A	E,72a;B	G,E;A	80a,I;B E,(f);A I,8a;O ·gcasmFwdFn18878(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A	72a,I;B E,(f);A I,8a;O ·gcasmFwdFn18935(SB)
B	m+0(FP),F
K	40(F),$0;Z	a8;a7:W	E,E
A E,r0+32(FP)
c
a8:A	68a,E;a9:T$32,80(F)
A E,r0+32(FP)
c
aa:B	V,E;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn18556(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),F;D	24(M),G;A	G,60a;A(G)(F*1),I;A	I,56a;B E,(f);A I,8a;O ·gcasmFwdFn18585(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;K	E,$408;S	a1;B	F,E;A	56a,I;B E,(f);A I,8a;O ·gcasmFwdFn18493(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;J	E,E;Z	a0;B	32(F),G;D	8(E),H;A(H)(G*1),I;J	I,I;Z	a0;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn17770(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),G
A	l2+16(FP),M
D	32(M),H;A(H)(G*1),H;T$4,H;A(G)(H*1),H;K	H,$1;S	a3;A	60a,H;A$0,(G)(H*1);D	20(M),H;A	E,(G)(H*1);B	F,E
A	l0+8(FP),I
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18495(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2
A E,r0+24(FP)
c
a0:B	F,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;A$9131175,I;A$1852,F;A$8967593,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;A$6,I;A$163,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;S	a2;W	E,E
A E,r0+24(FP)
c
a1:B	F,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;A$9131175,I;A$1859,F;A$8967593,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;A$6,I;A$224,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;Z	a3;a2:W	E,E
A E,r0+24(FP)
c
a3:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn18613(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	96(E),H;A	G,M;u	H,G;K	G,$65536;AF	a0;O Hp5(SB);Q	al;a0:B	32(E),G;D-16(M),H;A	H,80(E);D-4(M),H;A$-1,(G)(H*1);D-8(M),P;A$-1,(G)(P*1);D	48(F),V;A(G)(V*1),N;J	N,N;S	a1;A$1,F;Q	ai;a1:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,68a;A	H,64a;A	P,60a;A	V,56a;J	I,I;Z	a4;A	I,N;A(N)(G*1),G;J	G,G;Z	a4;Q	a3;a2:A	H,I;a3:A	I,52a;A$8803965,I;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;Z	a5
B	m+0(FP),E
B	32(E),G;A	52a,H;T$20,H;A	H,M;A(M)(G*1),G;J	G,G;S	a2
A	l1+12(FP),F
A	l0+8(FP),I
A	64a,H;A	68a,M;A	60a,P;A	56a,V;a4:W	G,G;Q	a6;a5:
B	m+0(FP),E
A	l1+12(FP),F
A	l0+8(FP),I
A	64a,H;A	68a,M;A	60a,P;A	56a,V;A	52a,G;a6:J	G,G;S	a7;W	F,F;Q	ai;a7:D-4(M),F;A	G,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn18895(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	ag;J	E,E;S	a8;B	G,E;A	68a,M;W	F,F;Q	ai;a8:
A	l0+8(FP),H
J	H,H;Z	ab;B	32(G),M;A	H,P;A(P)(M*1),M;J	M,M;Z	ab;Q	aa;a9:A	G,M;B	E,G;aa:A	H,48a;B	G,E;A$8730247,I;A	M,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;Z	ac
B	m+0(FP),E
B	32(E),G;A	48a,H;T$20,H;A	H,M;A(M)(G*1),G;J	G,G;S	a9;B	E,G;ab:W	E,E;Q	ad;ac:
B	m+0(FP),G
A	48a,E;ad:J	E,E;S	ae;B	G,E;A	68a,M;W	F,F;Q	ai;ae:A	68a,F;T$-8,F;A	E,I;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn18895(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	ag;J	E,E;S	af;B	G,E;A	68a,M;W	F,F;Q	ai;af:B	32(G),H
A	l1+12(FP),I
D	52(I),M;A(M)(H*1),M;A	64a,P;A(P)(H*1),P;A	M,V;A	P,(H)(V*1);A	60a,P;A(P)(H*1),P;T$4,M;A	P,(H)(M*1);A	56a,M;r	M,H;C(H),H;B	64(G),M;j	M,H;AA	ak;B	56(G),M;y$4,H;B(M)(H*1),E;B	8(M)(H*1),H;B	Ty6(SB),M;j	E,M;S	aj;B(H),F;B	G,E;B	H,G;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;Z	ah;ag:W	E,E
A E,r0+16(FP)
c
ah:A	68a,M;A	E,G;B	F,E;A	G,F;ai:A	M,80(E);A	F,E
A E,r0+16(FP)
c
aj:B	M,I;B	Ty1(SB),F;O	Tsig(SB);ak:O	Tbnd(SB);al:Q	al

TEXT ·Fn18779(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);C	I,G;j	G,$10;AN	ab;AW ·Fn18779_jt42(SB),F;Q(F)(G*8);Y$0x0F;Y$0x1F;Y$0x80;k$0x9CFE39B9;Y$0x0F;Y$0x1F;Y$0x80;k$0x6301C646;Q a0;Y$0x0F;Y$0x1F;Y$0x80;k$0x9CF5237E;Y$0x0F;Y$0x1F;Y$0x80;k$0x630ADC81;Q a1;Y$0x0F;Y$0x1F;Y$0x80;k$0x9CF83488;Y$0x0F;Y$0x1F;Y$0x80;k$0x6307CB77;Q a2;Y$0x0F;Y$0x1F;Y$0x80;k$0x9CEFCD52;Y$0x0F;Y$0x1F;Y$0x80;k$0x631032AD;Q a3;Y$0x0F;Y$0x1F;Y$0x80;k$0x9CF2D790;Y$0x0F;Y$0x1F;Y$0x80;k$0x630D286F;Q a4;Y$0x0F;Y$0x1F;Y$0x80;k$0xD795EDF3;Y$0x0F;Y$0x1F;Y$0x80;k$0x286A120C;Q a5;Y$0x0F;Y$0x1F;Y$0x80;k$0xD793B669;Y$0x0F;Y$0x1F;Y$0x80;k$0x286C4996;Q a6;Y$0x0F;Y$0x1F;Y$0x80;k$0xD79C1BEC;Y$0x0F;Y$0x1F;Y$0x80;k$0x2863E413;Q a7;Y$0x0F;Y$0x1F;Y$0x80;k$0xD78AA1E1;Y$0x0F;Y$0x1F;Y$0x80;k$0x28755E1E;Q a8;Y$0x0F;Y$0x1F;Y$0x80;k$0xC93DD842;Y$0x0F;Y$0x1F;Y$0x80;k$0x36C227BD;Q aa;a0:A$9381857,E;Q	ac;a1:A$24244720,E
A E,r0+16(FP)
c
a2:A$9320600,E
A E,r0+16(FP)
c
a3:A$9407537,E
A E,r0+16(FP)
c
a4:A$9594737,E
A E,r0+16(FP)
c
a5:A$9332461,E
A E,r0+16(FP)
c
a6:A$9402502,E
A E,r0+16(FP)
c
a7:A$9584027,E
A E,r0+16(FP)
c
a8:
B	E,m+0(FP)
A$28161360,I;A$11625,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19032(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;Z	a9;W	E,E
A E,r0+16(FP)
c
a9:B	32(G),F;r	·_consts+1008(SB),F;U(F),F;J	F,F;A$9332477,E;A$28161104,F;v	F,E
A E,r0+16(FP)
c
aa:A$9055262,E
A E,r0+16(FP)
c
ab:A$8953921,E;ac:
A E,r0+16(FP)
c

TEXT ·Fn18823(SB),$64-8
L
B m+0(FP),E
AJ	AL,(E);A$8,I;A$9132944,F;A$61,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),F;B	·_consts+1016(SB),I;A	E,(F)(I*1);J	E,E;S	a0;W	E,E;Q	a5;a0:B	G,E;B E,(f);O ·gcasmFwdFn19435(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;J	E,E;Z	a1;D	24(E),I;A$11642,(G)(I*1);a1:B	·_consts+1016(SB),I;A(G)(I*1),I;A	E,(G)(I*1);B	F,E;B E,(f);O ·gcasmFwdFn19029(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;B	·_consts+1016(SB),H;A(G)(H*1),H;D	4(H),M;A	E,(G)(M*1);A	H,H;A(H)(G*1),I;J	I,I;Z	a2;J	E,E;Z	a2;A$1,E;B	G,F;Q	a5;a2:B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn19439(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),F;B	·_consts+1016(SB),G;A(F)(G*1),G;T$4,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn19031(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G;r	·_consts+1016(SB),G;A(G),I;A$9132944,F;A$70,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:
c
a4:B	32(G),F;B	·_consts+1016(SB),E;A$0,(F)(E*1);W	E,E;a5:r	·_consts+1024(SB),F;A	E,(F)
c

TEXT ·Fn18916(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;D	4(I),P;A(P)(G*1),P;K	P,H;S	a3;D	16(I),P;A	M,(G)(P*1);D	8(I),P;A(P)(G*1),V;J	V,V;Z	a1;D	12(I),N;A(N)(G*1),R;K	R,M;AH	a2;J	M,M;Z	a0
A	M,l2+16(FP)
A	H,l3+20(FP)
B	G,56a;A	P,52a;A	N,48a;A	V,I;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);B	56a,G
A	l3+20(FP),H
A	l2+16(FP),M
A	52a,P;A	48a,N;a0:K	H,$4;S	a1;A(N)(G*1),F;K	F,M;AA	a1;A(P)(G*1),F;T	M,F;A	F,F;t$0,(G)(F*1);a1:A$1,E
A E,r0+24(FP)
c
a2:B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$9123201,I;A$1429,F;A$8802288,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$15,I;A$116,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;W	E,E
A E,r0+24(FP)
c
a3:B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$9123201,I;A$1422,F;A$8802288,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$15,I;A$129,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn18926(SB),$120-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;A	80(E),H;D-16(H),V;A	V,80(E);D-8(H),V;A$0,(G)(V*1);D-12(H),N;A$0,(G)(N*1);J	I,I;S	a0;A$-1,F;Q	a7;a0:
B	E,m+0(FP)
A	H,76a;D	8(I),R;A(R)(G*1),R;J	R,R;S	a1;W	V,V;W	N,N;Q	a4;a1:D	12(I),R;A(R)(G*1),R;J	R,R;S	a2;W	V,V;W	N,N;Q	a4;a2:
A	F,l1+12(FP)
A	M,l2+16(FP)
A	V,92a;A	N,88a;D-4(H),V;A$0,(G)(V*1);D-8(H),F;D-4(H),M;T$-12,H;A$5,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn18913(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a5;J	E,E;S	a3;B	G,E;A	76a,H;W	F,F;Q	a7;a3:B	32(G),P;A	88a,V;A(V)(P*1),V;A	92a,N;A(N)(P*1),N;B	G,E
A	l1+12(FP),F
A	l2+16(FP),M
B	P,G;a4:A	N,80a;A	V,84a;A	F,P;B	P,104a;A(P)(G*1),I;A	M,P;B	P,96a;A(P)(G*1),F;A$9123201,M;A$1580,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:B	32(G),F;B	96a,I;A	84a,H;A	H,(F)(I*1);B	104a,I;A	80a,H;A	H,(F)(I*1);B	G,E;A	76a,H;A$1,F;a7:A	H,80(E);A	F,E
A E,r0+24(FP)
c

TEXT ·Fn18930(SB),$56-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
AJ	AL,(E);J	F,F;A$0,G;v	I,G;J	G,G;Z	a4;B	32(E),G;D	4(I),V;A(V)(G*1),V;K	H,V;S	a1;J	M,M;Z	a0;D	12(I),H;A(G)(H*1),H;A	M,M;A	H,(G)(M*1);a0:T$8,I;A(G)(I*1),I;A(I)(G*1),I;A	F,F;A	I,(G)(F*1);A$1,E
A E,r0+32(FP)
c
a1:K	P,V;S	a3;J	M,M;Z	a2;D	12(I),H;A(G)(H*1),H;A	M,M;A	H,(G)(M*1);a2:T$8,I;A(G)(I*1),I;A	F,F;A	I,(G)(F*1);A$1,E
A E,r0+32(FP)
c
a3:B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;A$9123201,I;A$1684,F;A$8802086,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;A$15,I;A$129,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;W	E,E
A E,r0+32(FP)
c
a4:B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;A$9123201,I;A$1676,F;A$8802086,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;A$15,I;A$786690,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:W	E,E
A E,r0+32(FP)
c
a6:W	E,E
A E,r0+32(FP)
c

TEXT ·Fn19021(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);J	I,I;Z	aa
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),G;A	I,H;A(H)(G*1),H;J	H,H;Z	a0;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn19014(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G
A	l0+8(FP),I
a0:D	4(I),H;A(H)(G*1),H;J	H,H;Z	a1;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn19014(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G
A	l0+8(FP),I
a1:D	8(I),H;A(H)(G*1),H;J	H,H;Z	a2;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn19014(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G
A	l0+8(FP),I
a2:D	12(I),H;A(H)(G*1),H;J	H,H;Z	a3;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn19014(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G
A	l0+8(FP),I
a3:D	16(I),H;A(H)(G*1),H;J	H,H;Z	a4;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn19014(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G
A	l0+8(FP),I
a4:D	20(I),H;A(H)(G*1),H;J	H,H;Z	a5;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn19014(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G
A	l0+8(FP),I
a5:D	24(I),H;A(H)(G*1),H;J	H,H;Z	a6;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn19014(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G
A	l0+8(FP),I
a6:D	28(I),H;A(H)(G*1),H;J	H,H;Z	a7;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn19014(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G
A	l0+8(FP),I
a7:D	32(I),H;A(H)(G*1),G;J	G,G;Z	a8;A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn19014(SB)
B	m+0(FP),E
K	40(E),$0;S	a9
A	l0+8(FP),I
a8:A$9125609,F;A$202,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;Z	aa;a9:
c
aa:
c

TEXT ·Fn1914(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,40a;D-48(H),M;A	M,44a;A	M,80(E);A	F,P;B(P)(G*1),P;D	8(F),V;A(V)(G*1),V;A	I,N;B(N)(G*1),N;D	8(I),R;A(R)(G*1),R;B	·_consts+144(SB),X;A$2,(G)(X*1);B	·_consts+152(SB),X;A	M,(G)(X*1);B	·_consts+160(SB),M;D-32(H),X;A	X,(G)(M*1);D-24(H),M;A	R,(G)(M*1);D-32(H),M;B	N,(G)(M*1);D-8(H),M;A	V,(G)(M*1);T$-16,H;B	P,(G)(H*1);A$27975176,I;A$27975224,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn12021(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a1;J	E,E;S	a3;B	32(G),H;A	40a,M;D-40(M),P;U(H)(P*1),P;K	P,$4;S	a0;A	44a,F;A	F,F;B(F)(H*1),F;Q	a4;a0:B	G,E;A	44a,I;W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),G
K	40(G),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:A	40a,M;B	E,F;Q	a4;a3:A	40a,M;W	F,F;a4:A	M,80(G);A	F,E
A E,r0+16(FP)
c

TEXT ·Fn19285(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);J	I,I;Z	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;A	I,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn19031(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),F
A	l0+8(FP),G
T$8,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn19264(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),F
A	l0+8(FP),G
T$4,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn19264(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G
A	l0+8(FP),H
T$16,H;A(H)(G*1),I;A$9134113,F;A$493,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G
A	l0+8(FP),H
T$20,H;A(H)(G*1),I;A$9134113,F;A$495,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G
A	l0+8(FP),H
T$24,H;A(H)(G*1),I;A$9134113,F;A$496,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G
A	l0+8(FP),H
T$28,H;A(H)(G*1),I;A$9134113,F;A$497,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G
A	l0+8(FP),H
T$32,H;A(H)(G*1),I;A$9134113,F;A$498,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G
A	l0+8(FP),H
T$36,H;A(H)(G*1),I;A$9134113,F;A$499,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G
A	l0+8(FP),H
T$40,H;A(H)(G*1),I;A$9134113,F;A$500,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a1
A	l0+8(FP),I
A$9134113,F;A$502,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;S	a1;a0:
c
a1:
c

TEXT ·Fn19292(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);A$36,I;A$9127656,F;A$24,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;J	E,E;Z	a4;A	E,60a;B	32(G),H;D	16(E),P
A	l2+16(FP),V
A	V,(H)(P*1);D	20(E),P;D	24(E),N
A	l3+20(FP),I
K	I,$12288;A$12288,R;BB	R,I;A	I,(H)(P*1)
A	l1+12(FP),P
J	P,P;A$48,R;A$16,X;v	X,R;K	V,R;Az	V,R;K	I,R;Az	R,I;A	I,(H)(N*1);J	P,P;Z	a0;B	G,E;A$9127656,F;A$37,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;B	32(G),H;Q	a1;a0:B	G,E;A$9127656,F;A$39,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;B	32(G),H;a1:A	60a,I;A	I,P;A	E,(H)(P*1);J	E,E;S	a3;B	G,E;A$9127656,F;A$49,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a2:W	E,E
A E,r0+24(FP)
c
a3:D	12(I),F
A	l1+12(FP),G
A	G,(H)(F*1);D	32(I),F
A	l0+8(FP),G
A	G,(H)(F*1);A	I,E
A E,r0+24(FP)
c
a4:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn19309(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;D-16(G),H;B	32(E),P;A	H,80(E);D-4(G),H;K	G,$4;Z	a0;D	4(F),V;A(V)(P*1),V;D	8(V),N;A(N)(P*1),N;A	H,R;A	N,(P)(R*1);A	V,V;A(V)(P*1),V;D-8(G),N;A	N,N;A	V,(P)(N*1);a0:
A	I,l0+8(FP)
K	G,$12;Z	a1;D-12(G),V;A	F,N;A(N)(P*1),N;A	V,V;A	N,(P)(V*1);a1:
B	E,m+0(FP)
A	G,56a;T$-8,G;A(G)(P*1),M;W	I,I;A	H,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn19341(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;S	a2;W	E,E;Q	a9;a2:A	E,60a;B	32(G),H;A	56a,M;T$-12,M;A(M)(H*1),F;A	E,I;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19354(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;Z	a6;B	32(G),H;A	60a,M;D	88(M),P;A(P)(H*1),V;q$-61441,V;A	V,(H)(P*1)
A	l0+8(FP),I
D	8(I),N;A(N)(H*1),R;A(R)(H*1),R;K	R,$6;S	a3;W	E,E;Q	a4;a3:K	R,$912;S	a5;A$4096,E;a4:AY	E,V;A	V,(H)(P*1);a5:A(N)(H*1),P;A(P)(H*1),F;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18579(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;Z	a6;A$1,E;Q	a9;a6:B	G,E;A	60a,I;B E,(f);A I,8a;O ·gcasmFwdFn19369(SB)
B	m+0(FP),F
K	40(F),$0;Z	a8;a7:W	E,E
A E,r0+16(FP)
c
a8:B	F,G;W	E,E;a9:A	56a,F;A	F,80(G)
A E,r0+16(FP)
c

TEXT ·Fn19384(SB),$64-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);J	I,I;Z	a3;B	32(E),G;D	28(I),P;A(P)(G*1),G;J	G,G;Z	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G
A	l0+8(FP),H
T$32,H;A(H)(G*1),F
A	l1+12(FP),I
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G
A	l0+8(FP),H
T$36,H;A(H)(G*1),F
A	l2+16(FP),I
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G
A	l0+8(FP),H
T$40,H;A(H)(G*1),F
A	l2+16(FP),I
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G
A	l0+8(FP),H
T$44,H;A(H)(G*1),F
A	l3+20(FP),I
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G
A	l0+8(FP),H
T$72,H;A(H)(G*1),M;J	M,M;S	a0;A$-1,M;Q	a1;a0:A	M,M;A(M)(G*1),M;a1:J	M,M;AS	a4;A	H,52a;A	M,40a;W	F,F;Q	a6;a2:
c
a3:
c
a4:
c
a5:B	32(E),P;A	52a,H;A	40a,M;A	G,F;B	P,G;a6:A	F,44a;A(G)(H*1),P;J	P,P;S	a7;W	P,P;Q	aa;a7:J	F,F;AF	a8;W	P,P;Q	aa;a8:A	P,V;A(G)(V*1),V;K	V,F;AU	a9;W	P,P;Q	aa;a9:T$4,P;A(P)(G*1),P;D(P)(F*4),P;A	P,P;A(P)(G*1),P;aa:A	P,48a;A	P,H;A(H)(G*1),F
A	l1+12(FP),I
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G;A	48a,H;T$4,H;A(H)(G*1),F
A	l2+16(FP),I
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G;A	48a,H;T$8,H;A(H)(G*1),F
A	l3+20(FP),I
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	ab;A	44a,G;w	G;A	40a,H;K	H,G;S	a5;Q	a4;ab:
c

TEXT ·Fn19444(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);J	I,I;Z	a0;B	32(E),G;A	I,H;A(H)(G*1),P;J	P,P;AS	a0;D	4(I),V;A	P,N;z$2,P;A(V)(G*1),V;T$-4,P;W	M,M;Q	a2;a0:W	E,E
A E,r0+16(FP)
c
a1:T$4,V;T$-4,P;A	R,M;a2:A	V,R;A(R)(G*1),R;K	F,R;Z	a3;D	1(M),R;K	N,R;S	a1;Q	a0;a3:D-1(N),X;K	M,X;Z	a5;J	P,P;Z	a4
A	I,l0+8(FP)
B	G,64a;B	H,56a;A	R,52a;D	4(V),F;A	V,I;A	P,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);B	64a,G
A	l0+8(FP),I
B	56a,H;A	52a,R;a4:A(G)(H*1),M;D-1(M),F;Q	a6;a5:A	M,F;A	N,M;a6:A	F,(G)(H*1);D	8(I),F;A(G)(F*1),I;J	I,I;Ac	BL;U	BL,I;K	M,$3;SETLT	SIB;U	SIB,H;AY	H,I;A	I,(G)(F*1);A	R,E
A E,r0+16(FP)
c

TEXT ·Fn19681(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;D-16(H),M;A	M,80(E);D	8(I),P;A(G)(P*1),P;K	P,$2;Z	a0;W	F,F;Q	aa;a0:D	16(I),P;A(G)(P*1),P;U(G)(P*1),P;K	P,$48;Ac	R9B;U	R9B,V;K	P,$4;Ac	R8B;U	R8B,P;J	V,P;Z	a1;W	F,F;Q	aa;a1:
B	E,m+0(FP)
A	F,l1+12(FP)
A	H,56a;A	M,68a;A	I,F;A(F)(G*1),F;A	F,72a;A$82,I;B E,(f);A I,8a;O ·gcasmFwdFn19055(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a8;A	E,64a;B	F,E;A$90,I;B E,(f);A I,8a;O ·gcasmFwdFn19055(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a8;B	32(F),G;A	72a,H;D	12(H),P;A(P)(G*1),M;A	64a,V;D	12(V),N;A(N)(G*1),N;A	M,R;u	N,R;J	R,R;S	a3;J	M,M;S	a2;W	R,R;Q	a3;a2:A	E,60a;A	P,76a;T$16,H;A(G)(H*1),I;D	16(V),H;A(H)(G*1),G;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;B	G,F;A	76a,P;B	H,G;A	E,R;A	60a,E;A	72a,H;a3:J	R,R;Z	a6;A(G)(P*1),M;D	12(E),P;A(G)(P*1),P;A	M,V;u	P,V;J	V,V;S	a5;J	M,M;S	a4;W	V,V;Q	a5;a4:T$16,H;A(G)(H*1),I;D	16(E),H;A(G)(H*1),G;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),F
A	72a,H;A	E,V;a5:J	V,V;Z	a6;B	F,E;A	56a,H;W	F,F;Q	aa;a6:
A	l1+12(FP),G
AI$4,G;AD	a7;B	F,E;A	56a,H;A$1,F;Q	aa;a7:B	F,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a8;A$9134241,I;A$157,F;A$8743927,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a8;B	32(E),G;A	72a,P;A	P,P;A(P)(G*1),P;A	68a,H;A	H,V;A	P,(G)(V*1);A$11,I;A$146,F;A$8744233,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;Z	a9;a8:W	E,E
A E,r0+16(FP)
c
a9:B	G,E;A	56a,H;A$1,F;aa:A	H,80(E);A	F,E
A E,r0+16(FP)
c

TEXT ·Fn19894(SB),$72-12
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);J	I,I;Z	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;D	20(I),G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn19439(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G
A	l0+8(FP),H
T$24,H;A(H)(G*1),I;A$12240,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19451(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G
A	l0+8(FP),H
D	12(H),M;A(M)(G*1),P;J	P,P;AS	a0;A	M,60a;D	8(H),F;A(F)(G*1),F;W	I,I;Q	a5;a0:D	16(H),M;A(M)(G*1),I;J	I,I;Z	a1;D	24(I),M;A$12242,(G)(M*1);a1:A$12237,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19451(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G
A	l0+8(FP),H
T$8,H;A(H)(G*1),I;A$9132025,F;A$646,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a3
A	l0+8(FP),I
A$9132025,F;A$647,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;a2:
c
a3:
c
a4:A	56a,F;T$16,F;A	H,I;a5:A	F,56a;A	I,52a;A	F,F;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn20024(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G;A	56a,H;T$4,H;A	H,H;A(H)(G*1),I;A$12241,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn19451(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),F;A	56a,G;T$8,G;A	G,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn19888(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G;A	52a,H;w	H;A	60a,M;A(M)(G*1),P;K	P,H;AU	a4
A	l0+8(FP),H
Q	a0

TEXT ·Fn19986(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);A$20,I;A$9131762,F;A$92,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;J	E,E;Z	a6;A	E,68a;B	G,E;B E,(f);O ·gcasmFwdFn19435(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;J	E,E;Z	a0;D	24(E),I;A$12272,(G)(I*1);J	E,E;a0:A	68a,I;A	I,H;B	H,72a;A	E,(G)(H*1);S	a1;A$524303,E;A$97,G;Q	a2;a1:B	F,E;B E,(f);O ·gcasmFwdFn17400(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;A	68a,I;D	8(I),H;A	E,(G)(H*1);J	E,E;S	a5;A$524295,E;A$101,G;a2:A	E,64a;A	G,60a;B	F,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$9131762,I;A	60a,F;A$8436178,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A$13,I;A	64a,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),F;B	72a,G;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn19439(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A	68a,I;A$9131762,F;A$111,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c
a5:
A	l0+8(FP),F
A	F,F;A	I,(G)(F*1);D	4(I),F;A$1,(G)(F*1);A$1,E
A E,r0+16(FP)
c
a6:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn201(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),V;A	V,68a;D-16(V),N;A	N,80(E);D	28(I),N;A(G)(N*1),N;K	N,$1;S	a1;D	56(I),N;U(G)(N*1),N;D	48(I),R;K	N,$7;Z	a0;A$9,F;A$1,G;A$6,I;Q	a2;a0:
A	F,l1+12(FP)
A	R,H;B	·_consts(SB),M;A(M)(G*1),M;A(H)(G*1),G;A	G,64a;A	F,I;A	M,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G
A	l1+12(FP),H
A	H,H;A(H)(G*1),H;A	68a,I;D-4(I),M;T$-8,H;A	H,(G)(M*1);T$-4,I;A	64a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn202(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;J	E,E;S	a3;B	G,E;W	I,I;A$8522032,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;Q	a3;a1:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$1,F;W	G,G;W	I,I;W	R,R;a2:W	M,M;A	I,H;A	R,P;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;a3:A	68a,E;A	E,80(G)
c
a4:
c

TEXT ·Fn20209(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;D	128(I),H;D	116(I),P;A	H,(G)(P*1);D	56(I),P;A	P,76a;A(P)(G*1),V;AC	V;K	V,$1;AN	a0;D	80(I),V;U(V)(G*1),V;AI$1,V;AD	ac;a0:J	F,F;Z	ab;K	I,$-128;Z	aa;z$3,M;K	M,$128;Z	a2;K	M,$256;S	a1;K	M,$128;Q	a2;a1:K	M,$192;S	a9;K	M,$128;a2:S	a3;D	368(I),V;A$10,(G)(V*1);Q	a5;a3:K	M,$192;S	a4;D	368(I),V;A$12,(G)(V*1);Q	a5;a4:D	368(I),V;A$14,(G)(V*1);a5:A	F,V;A(V)(G*1),V;A	V,56a;A	H,H;D	4(F),N;D	132(I),R;D	8(F),X;D	136(I),d;D	12(F),g;D	140(I),E;Am$16,V;A	56a,P;W	P,V;q$-16711936,V;AB$8,V;Am$24,P;W	V,P;A	P,(G)(H*1);A(N)(G*1),H;A	H,V;Am$16,H;W	V,H;q$-16711936,H;AB$8,H;Am$24,V;W	H,V;A	V,(G)(R*1);A(X)(G*1),H;A	H,N;Am$16,H;W	N,H;q$-16711936,H;AB$8,H;Am$24,N;W	H,N;A	N,(G)(d*1);A(g)(G*1),H;A	H,R;Am$16,H;W	R,H;q$-16711936,H;AB$8,H;Am$24,R;W	H,R;A	R,(G)(E*1);K	M,$128;S	a6;A$-160,E;A$24399120,F;Q	ao;a6:D	16(F),H;A(H)(G*1),H;D	144(I),X;D	20(F),d;D	148(I),g;A	H,E;Am$16,H;W	E,H;q$-16711936,H;AB$8,H;Am$24,E;W	H,E;A	E,(G)(X*1);A(d)(G*1),H;A	H,X;Am$16,H;W	X,H;q$-16711936,H;AB$8,H;Am$24,X;W	H,X;A	X,(G)(g*1);K	M,$192;S	a7;A$-168,E;A$24399120,F;Q	al;a7:D	24(F),H;A(H)(G*1),H;D	152(I),X;T$28,F;D	156(I),d;A	H,g;Am$16,H;W	g,H;q$-16711936,H;AB$8,H;Am$24,g;W	H,g;A	g,(G)(X*1);A(F)(G*1),F;A	F,H;Am$16,F;W	H,F;q$-16711936,F;AB$8,F;Am$24,H;W	F,H;A	H,(G)(d*1);K	M,$256;S	a8;A$-192,E;A$24399120,F;Q	aj;a8:
B	m+0(FP),E
A	76a,P;W	F,F;Q	ah;a9:A$-2,F;Q	ah;aa:A$-1,F;Q	ah;ab:A$-1,F;Q	ah;ac:z$3,M;A	F,I;A	M,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn20155(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;A$12492,F;ad:
A	l0+8(FP),I
D	48(I),M;A	F,(H)(M*1);A	76a,F;A(H)(F*1),F;T$52,I;K	F,$2;A$0,F;A$12493,M;Ad	M,F;A	F,(H)(I*1);J	E,E;AT	ae;A$1,E;Q	af;ae:B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	ag;A$9119439,I;A$121,F;A$8411816,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	ag;A$57,I;A$101,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;S	ag;W	E,E;af:
A E,r0+24(FP)
c
ag:W	E,E
A E,r0+24(FP)
c
ah:B	G,H;A	F,E;A$12432,F
B	m+0(FP),G
Q	ad;ai:U	R11B,M;B	·_consts+1032(SB),X;D(X)(M*4),M;A	M,M;U(M)(G*1),M;D(E)(I*1),X;D	336(X),X;A	X,X;A	R,d;AB$22,d;q$1020,d;B	·_consts+1040(SB),g;T	g,d;U(d)(G*1),d;A	R,g;AB$14,g;q$1020,g;B	·_consts+1048(SB),F;T	F,g;U(G)(g*1),g;A	R,F;AB$6,F;q$1020,F;B	·_consts+1056(SB),P;T	P,F;U(F)(G*1),F;z$24,d;W(G)(X*1),d;z$16,g;W	d,g;z$8,F;W	F,g;W	M,g;D(I)(E*1),M;D	368(M),M;A	M,M;A	g,(G)(M*1);D(E)(I*1),M;D	340(M),M;A	M,M;A(M)(G*1),M;W	g,M;D(I)(E*1),X;D	372(X),X;A	X,X;A	M,(G)(X*1);D(I)(E*1),X;D	344(X),X;A	X,X;A(X)(G*1),X;W	X,M;D(I)(E*1),X;D	376(X),X;A	X,X;A	M,(G)(X*1);A	60a,X;W	M,X;D(I)(E*1),M;D	380(M),M;A	M,M;A	X,(G)(M*1);T$32,E;A	68a,F;T$4,F;A	H,P;A	X,H;aj:A	F,68a;A	H,60a;A	F,M;A	H,X;AB$22,H;q$1020,H;B	·_consts+1032(SB),d;T	d,H;U(G)(H*1),H;A	X,d;AB$14,X;q$1020,X;B	·_consts+1040(SB),g;T	g,X;U(G)(X*1),X;A	d,g;AB$6,d;q$1020,d;B	·_consts+1048(SB),F;T	d,F;U(G)(F*1),F;U	R15B,d;B	·_consts+1056(SB),g;D(g)(d*4),d;A	d,d;U(d)(G*1),d;z$24,X;W	P,X;z$16,F;W	F,X;z$8,d;W	d,X;W	X,H;W(G)(M*1),H;D(I)(E*1),F;D	352(F),F;A	F,F;A	H,(G)(F*1);W	H,V;D(I)(E*1),F;D	356(F),F;A	F,F;A	V,(G)(F*1);W	V,N;D(I)(E*1),F;D	360(F),F;A	F,F;A	N,(G)(F*1);W	N,R;D(I)(E*1),F;D	364(F),F;A	F,F;A	R,(G)(F*1);J	E,E;S	ai
B	m+0(FP),E
A	76a,P;W	F,F;Q	ah;ak:D(E)(I*1),H;D	312(H),H;A	H,H;A(H)(G*1),X;W	R,X;D(E)(I*1),H;D	336(H),H;A	H,H;A	X,(G)(H*1);A	64a,H;W	H,X;D(E)(I*1),H;D	340(H),H;A	H,H;A	X,(G)(H*1);T$24,E;A	72a,F;T$4,F;al:A	F,72a;A	X,64a;A	F,H;A	X,M;AB$22,X;q$1020,X;B	·_consts+1032(SB),d;T	d,X;U(G)(X*1),X;A	M,d;AB$14,M;q$1020,M;B	·_consts+1040(SB),g;T	g,M;U(G)(M*1),M;A	d,g;AB$6,d;q$1020,d;B	·_consts+1048(SB),F;T	d,F;U(G)(F*1),F;U	R15B,d;B	·_consts+1056(SB),g;D(g)(d*4),d;A	d,d;U(d)(G*1),d;z$24,M;W	M,P;z$16,F;W	F,P;z$8,d;W	d,P;W	X,P;W(G)(H*1),P;D(I)(E*1),F;D	320(F),F;A	F,F;A	P,(G)(F*1);W	P,V;D(I)(E*1),F;D	324(F),F;A	F,F;A	V,(G)(F*1);W	V,N;D(I)(E*1),F;D	328(F),F;A	F,F;A	N,(G)(F*1);W	N,R;D(I)(E*1),F;D	332(F),F;A	F,F;A	R,(G)(F*1);J	E,E;S	ak;am:
B	m+0(FP),E
A	76a,P;W	F,F;Q	ah;an:T$16,E;T$4,F;A	M,P;ao:A	F,H;D(I)(E*1),M;D	300(M),M;A	M,M;A(M)(G*1),M;A	M,V;AB$14,M;q$1020,M;B	·_consts+1040(SB),N;T	N,M;U(G)(M*1),M;A	V,N;AB$6,V;q$1020,V;B	·_consts+1048(SB),R;T	R,V;U(G)(V*1),V;U	R10B,R;B	·_consts+1056(SB),X;D(X)(R*4),R;A	R,R;U(R)(G*1),R;A	N,X;AB$22,N;q$1020,N;B	·_consts+1032(SB),d;T	d,N;U(G)(N*1),N;z$24,M;W	P,M;z$16,V;W	V,M;z$8,R;W	R,M;W	N,M;W(G)(H*1),M;D(I)(E*1),H;D	304(H),H;A	H,H;A	M,(G)(H*1);D(I)(E*1),H;D	292(H),H;A	H,H;A(H)(G*1),H;W	M,H;D(I)(E*1),P;D	308(P),P;A	P,P;A	H,(G)(P*1);D(I)(E*1),P;D	296(P),P;A	P,P;A(P)(G*1),P;W	P,H;D(E)(I*1),P;D	312(P),P;A	P,P;A	H,(G)(P*1);D(I)(E*1),P;D	316(P),P;A	P,P;W	X,H;A	H,(G)(P*1);K	E,$-16;S	an;Q	am

TEXT ·Fn203(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),V;A	V,68a;D-16(V),N;A	N,80(E);D	28(I),N;A(G)(N*1),N;K	N,$1;S	a1;D	56(I),N;U(G)(N*1),N;D	48(I),R;K	N,$7;Z	a0;A$9,F;A$1,G;A$6,I;Q	a2;a0:
A	F,l1+12(FP)
A	R,H;B	·_consts+8(SB),M;A(M)(G*1),M;A(H)(G*1),G;A	G,64a;A	F,I;A	M,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G
A	l1+12(FP),H
A	H,H;A(H)(G*1),H;A	68a,I;D-4(I),M;T$-8,H;A	H,(G)(M*1);T$-4,I;A	64a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn202(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;J	E,E;S	a3;B	G,E;W	I,I;A$8522120,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;Q	a3;a1:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$1,F;W	G,G;W	I,I;W	R,R;a2:W	M,M;A	I,H;A	R,P;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;a3:A	68a,E;A	E,80(G)
c
a4:
c

TEXT ·Fn20479(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn20545(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;Z	a0;B	32(G),P
A	l1+12(FP),V
J	V,V;Z	a3;A	V,N;A(N)(P*1),N;J	N,N;Z	a3;Q	a2;a0:W	E,E
A E,r0+16(FP)
c
a1:A	V,N;A	P,V;a2:A	V,60a;B	G,E;A$8412610,I;A	N,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	a4;A	60a,P;T$20,P;A	P,V;A(V)(H*1),V;J	V,V;S	a1;B	H,P;a3:W	E,E;Q	a5;a4:A	60a,E;B	H,P;a5:J	E,E;Z	ad
A	l0+8(FP),V
D	60(V),N;A(P)(N*1),M;J	M,M;Z	a6;A	M,64a;T$120,V;A(P)(V*1),I;D	8(E),V;A(P)(V*1),F;A	F,68a;B	G,E;W	H,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn19278(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;AU	a9;a6:B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A$9125554,I;A$161,F;A$8568740,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A$57,I;A$121,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;Z	a8;a7:W	E,E
A E,r0+16(FP)
c
a8:W	E,E;Q	ab;a9:B	32(G),F;B	·_consts+1064(SB),G;A	68a,I;A	I,H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);B	·_consts+1064(SB),G;D	1(I),H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);B	·_consts+1064(SB),G;D	2(I),H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);D	3(I),G;U(G)(F*1),H;B	·_consts+1064(SB),M;T	M,H;U(H)(F*1),H;t	SIB,(F)(G*1);B	·_consts+1064(SB),G;D	4(I),H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);B	·_consts+1064(SB),G;D	5(I),H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);B	·_consts+1064(SB),G;D	6(I),H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);B	·_consts+1064(SB),G;D	7(I),H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);A	64a,G;K	G,$16;AD	aa;A$1,E;Q	ab;aa:D	8(I),H;B	·_consts+1064(SB),M;A	H,H;U(H)(F*1),P;T	P,M;U(M)(F*1),M;t	DIB,(F)(H*1);D	9(I),H;U(H)(F*1),M;B	·_consts+1064(SB),P;T	P,M;U(M)(F*1),M;t	DIB,(F)(H*1);D	10(I),H;U(H)(F*1),M;B	·_consts+1064(SB),P;T	P,M;U(M)(F*1),M;t	DIB,(F)(H*1);B	·_consts+1064(SB),H;D	11(I),M;U(M)(F*1),P;T	P,H;U(H)(F*1),H;t	SIB,(F)(M*1);D	12(I),H;U(H)(F*1),M;B	·_consts+1064(SB),P;T	P,M;U(M)(F*1),M;t	DIB,(F)(H*1);B	·_consts+1064(SB),H;D	13(I),M;U(M)(F*1),P;T	P,H;U(H)(F*1),H;t	SIB,(F)(M*1);B	·_consts+1064(SB),H;D	14(I),M;U(M)(F*1),P;T	P,H;U(H)(F*1),H;t	SIB,(F)(M*1);B	·_consts+1064(SB),H;D	15(I),M;U(M)(F*1),P;T	P,H;U(H)(F*1),H;t	SIB,(F)(M*1);K	G,$24;AD	ac;A$1,E;ab:
A E,r0+16(FP)
c
ac:D	16(I),G;A	G,G;U(G)(F*1),H;B	·_consts+1064(SB),M;T	M,H;U(H)(F*1),H;t	SIB,(F)(G*1);D	17(I),G;U(G)(F*1),H;B	·_consts+1064(SB),M;T	M,H;U(H)(F*1),H;t	SIB,(F)(G*1);B	·_consts+1064(SB),G;D	18(I),H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);D	19(I),G;U(G)(F*1),H;B	·_consts+1064(SB),M;T	M,H;U(H)(F*1),H;t	SIB,(F)(G*1);D	20(I),G;U(G)(F*1),H;B	·_consts+1064(SB),M;T	M,H;U(H)(F*1),H;t	SIB,(F)(G*1);B	·_consts+1064(SB),G;D	21(I),H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);B	·_consts+1064(SB),G;D	22(I),H;U(H)(F*1),M;T	M,G;U(G)(F*1),G;t	DL,(F)(H*1);B	·_consts+1064(SB),G;T$23,I;U(I)(F*1),H;T	H,G;U(G)(F*1),G;t	DL,(F)(I*1);A$1,E
A E,r0+16(FP)
c
ad:A$1,E
A E,r0+16(FP)
c

TEXT ·Fn2051(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),F;A	F,64a;T$-16,F;A	F,80(E);T$-8,I;A	I,72a;B E,(f);A I,8a;O ·gcasmFwdFn1922(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),G;A	72a,H;A	H,H;A	64a,F;D-8(F),P
A	l1+12(FP),V
D	8(V),N;A(H)(G*1),I;B$0,(G)(P*1);U(N)(G*1),H;K	H,$10;S	a0;A	V,V;A(V)(G*1),V;D	16(V),N;U(N)(G*1),H;T$8,V;a0:U	SIB,H;K	H,$4;S	a1;A	V,H;B(H)(G*1),H;B	H,(G)(P*1);Q	a3;a1:A	I,68a;A	P,76a;T$-8,F;A	V,I;A$1,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11526(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;S	a2;B	G,E;A	64a,F;Q	a8;a2:B	32(G),P;A	76a,V;B(V)(P*1),H;B	G,E;A	64a,F;A	68a,I;B	P,G;A	V,P;a3:AQ	H,H;AF	a4;W	H,H;Q	a5;a4:D	32(I),V;B(G)(V*1),V;j	V,H;BG	SIB;U	SIB,H;a5:J	H,H;Z	a8;B(G)(P*1),F;W	M,M;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn1928(SB)
B	m+0(FP),G
K	40(G),$0;Z	a7;a6:
c
a7:B	G,E;A	64a,F;a8:A	F,80(E)
c

TEXT ·Fn206(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),V;A	V,68a;D-16(V),N;A	N,80(E);D	28(I),N;A(G)(N*1),N;K	N,$1;S	a2;D	56(I),N;U(G)(N*1),N;D	48(I),R;K	N,$7;Z	a0;A$9,F;A$1,G;A$6,I;Q	a3;a0:D	16(I),H;A	H,76a;A	H,H;A(G)(H*1),H;D-4(V),M;T$-8,H;A	H,(G)(M*1);A	R,H;A(G)(H*1),F;A	F,72a;D-4(V),I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn202(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a5;J	E,E;S	a1;B	G,E;W	I,I;A$8522032,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;Q	a4;a1:B	G,E;A	76a,I;A	72a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn207(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;Q	a4;a2:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;A$1,F;W	G,G;W	I,I;W	R,R;a3:W	M,M;A	I,H;A	R,P;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;a4:A	68a,E;A	E,80(G)
c
a5:
c

TEXT ·Fn20657(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),M;A	M,60a;D-16(M),G;A	G,80(E);T$-4,M;A	F,I;A$128,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18855(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;J	E,E;Z	a0;B	32(G),F
A	l0+8(FP),I
A	60a,H;W	E,E;Q	a4;a0:W	E,E;Q	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:A	60a,F;A	F,80(G)
A E,r0+16(FP)
c
a3:T$16,E;a4:D-4(H),M;A(M)(F*1),P;D	1(P),V;A	V,(F)(M*1);D(E)(I*1),V;D(E)(I*1),N;D	4(N),N;A	N,N;A(F)(N*1),N;A	V,V;z$4,N;AY(F)(V*1),N;A	P,P;t	R10B,(F)(P*1);A(M)(F*1),P;D	1(P),V;A	V,(F)(M*1);D(E)(I*1),M;D	8(M),M;A	M,M;D(E)(I*1),V;D	12(V),V;A	V,V;A(F)(V*1),V;z$4,V;AY(F)(M*1),V;A	P,M;t	R9B,(F)(M*1);D	8(E),M;K	M,$1016;AH	a3;A$1,E;Q	a2

TEXT ·Fn209(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),V;A	V,68a;D-16(V),N;A	N,80(E);D	28(I),N;A(G)(N*1),N;K	N,$1;S	a2;D	56(I),N;U(G)(N*1),N;D	48(I),R;K	N,$7;Z	a0;A$9,F;A$1,G;A$6,I;Q	a3;a0:D	16(I),H;A	H,76a;A	H,H;A(G)(H*1),H;D-4(V),M;T$-8,H;A	H,(G)(M*1);A	R,H;A(G)(H*1),F;A	F,72a;D-4(V),I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn202(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a5;J	E,E;S	a1;B	G,E;W	I,I;A$8522120,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;Q	a4;a1:B	G,E;A	76a,I;A	72a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn207(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;Q	a4;a2:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;A$1,F;W	G,G;W	I,I;W	R,R;a3:W	M,M;A	I,H;A	R,P;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;a4:A	68a,E;A	E,80(G)
c
a5:
c

TEXT ·Fn21041(SB),$136-44
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
C l6+32(FP),N
B	32(E),G;A	80(E),H;A	H,104a;D-16(H),M;A	M,80(E);T$-4,H;A	H,116a;A$0,(G)(H*1);A	I,H;B	H,120a;A(H)(G*1),I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn20062(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;J	E,E;S	a0;W	E,E;Q	a6;a0:A	E,112a;A	104a,F;T$-4,F;A	E,I;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17446(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;A	E,100a;B	G,E;A	112a,I;B E,(f);A I,8a;O ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a4;A	100a,G;J	G,G;AF	a1;B	E,G;A$1,E;Q	a6;a1:B	32(E),G;A	116a,H;A(H)(G*1),I;A	I,H;D	4(I),P;A(H)(G*1),H;A	H,96a;A(P)(G*1),G;A	G,108a;A$9128616,F;A$111,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G;B	120a,X;A(X)(G*1),X;J	X,X;S	a2;W	G,G;Q	a3;a2:T$4,X;A(X)(G*1),G;a3:
A	l0+8(FP),R
T$4,R;A	108a,I;A	96a,F
A	l3+20(FP),M
A	l4+24(FP),H
A	l5+28(FP),P
A	l6+32(FP),V
A	G,N;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;A R,36a;O ·gcasmFwdFn21038(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;S	a4;A	E,92a;B	G,E;A	108a,I;A$9128616,F;A$116,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:W	E,E
A E,r0+40(FP)
c
a5:A	92a,E;a6:A	104a,F;A	F,80(G)
A E,r0+40(FP)
c

TEXT ·Fn21146(SB),$64-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
AJ	AL,(E);B E,(f);O ·gcasmFwdFn17051(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a4;J	E,E;Z	a3;A	E,52a;D	8(E),G
A	l1+12(FP),H
K	H,$920;S	a0;B	F,E
A	l0+8(FP),I
A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn18177(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),F;Q	a1;a0:B	F,E
A	l0+8(FP),I
A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn18175(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),F;a1:A	52a,I;A	I,H;A	E,(F)(H*1);J	E,E;AU	a2;B	G,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$9118415,I;A$477,F;A$8569717,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$57,I;A$524301,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A	52a,I;B E,(f);A I,8a;O ·gcasmFwdFn17052(SB)
B	m+0(FP),F
K	40(F),$0;S	a4;W	E,E
A E,r0+32(FP)
c
a2:D	4(I),G;A$16,(F)(G*1)
A	l3+20(FP),G
A	G,G;A	I,(F)(G*1)
A	l4+24(FP),G
A	G,G;A$16,(F)(G*1);A$1,E
A E,r0+32(FP)
c
a3:B	F,E;B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$9118415,I;A$467,F;A$8569717,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A$57,I;A$524301,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:W	E,E
A E,r0+32(FP)
c
a5:W	E,E
A E,r0+32(FP)
c

TEXT ·Fn2152(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-16(M),H;A	H,80(E);D-4(M),P;A	P,76a;A$0,(G)(P*1);D	28(I),P;A(P)(G*1),I;A	H,P;D-4(M),V;A	V,(G)(P*1);A$8391991,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;Z	a2;B	32(G),H
A	l0+8(FP),M
T$16,M;A(M)(H*1),M;T$-8,M;A	M,M;A(H)(M*1),M;A(M)(H*1),M;D	8(M),P;A(P)(H*1),P;A	76a,V;A(V)(H*1),I;J	P,P;Z	a0;A	I,56a;A	P,68a;A	M,M;A(M)(H*1),M;A	M,64a;A	M,E;Q	a5;a0:W	E,E;Q	a3;a1:
c
a2:A	60a,E;A	E,80(G)
c
a3:
A	l1+12(FP),F
T$8,F;J	E,E;A$2,E;A$3,I;v	I,E;A	E,(H)(F*1);Q	a2;a4:A	V,P;a5:D	8(M),V;A	V,V;U(H)(V*1),V;J	V,V;Z	a6;A	M,72a;D	16(M),F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13691(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),H;J	E,E;S	a7;A	64a,E;A	56a,I;A	72a,M;A	68a,P;a6:T$32,M;A	P,V;z$5,P;T	E,P;K	M,P;AH	a4;W	E,E;Q	a3;a7:A	72a,E;Q	a3

TEXT ·Fn21746(SB),$40-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a4;a0:B	32(E),H;D-112(V),P;A	P,80(E);D-8(V),P;A	F,(H)(P*1);D-4(V),P;A	I,(H)(P*1);T$4,M;A(M)(H*1),M;D-80(V),I;D-68(V),P;B$-4294967292,N;B	N,(H)(P*1);D-72(V),P;D-4(V),R;A	R,(H)(P*1);D-76(V),P;A$1,(H)(P*1);A	I,P;A$8803965,(H)(P*1);D-100(V),P;D-88(V),R;B	N,(H)(R*1);D-92(V),N;D-8(V),R;A	R,(H)(N*1);D-96(V),R;A$1,(H)(R*1);A	P,P;A$8730247,(H)(P*1);D-24(V),P;A$0,(H)(P*1);D-32(V),P;B$0,(H)(P*1);D-40(V),P;B$0,(H)(P*1);D-100(V),P;B(P)(H*1),P;D-60(V),R;B	P,(H)(R*1);B(H)(N*1),P;D-52(V),N;B	P,(H)(N*1);D-84(V),P;A(P)(H*1),P;D-44(V),N;A	P,(H)(N*1);D	68(M),P;T$64,M;r	H,M;C(M),M;B	64(E),N;A(P)(H*1),F;j	N,M;AA	a3;B	56(E),H;y$4,M;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty5(SB),H;j	P,H;S	a2
B	E,m+0(FP)
A	V,28a;B(G),H;O	H
B	m+0(FP),H
K	40(H),$0;Z	a1;W	E,E
A E,r0+24(FP)
c
a1:A	28a,F;A	F,80(H)
A E,r0+24(FP)
c
a2:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a3:O	Tbnd(SB);a4:AE	E,E;Q	a4

TEXT ·Fn21755(SB),$48-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;J$3,M;Z	a9;AI$1,M;AD	a0;D	68(F),H;D	68(I),P;A(P)(G*1),P;A(H)(G*1),H;J	P,P;Z	a0;J	H,H;S	a6;a0:AI$0,M;AD	a5;D	72(F),H;D	72(I),P;A(P)(G*1),P;A(H)(G*1),H;J	P,P;Z	a4;J	H,H;Z	a3;J	P,P;Z	a2;D	12(P),V;A(V)(G*1),V;D	12(H),N;A(N)(G*1),N;J	V,V;A$1,R;A$-1,X;v	X,R;K	N,V;S	an;D	4(P),N;A(N)(G*1),N;D	4(H),d;A(d)(G*1),d;K	d,N;AT	an;J	V,V;A$1,V;v	V,X;K	d,N;AU	ao;J	N,N;AS	a1;A	P,P;A(P)(G*1),P;A	H,H;A(H)(G*1),H;D(P)(N*4),P;D-4(P),P;D(H)(N*4),H;D-4(H),H;D	1(N),V;Q	aq;a1:W	H,H;Q	am;a2:A$-1,H;Q	am;a3:W	H,H;Q	aa;a4:W	H,H;Q	aa;a5:W	H,H;Q	aa;a6:J	P,P;Z	a8;D	12(P),V;A(V)(G*1),V;D	12(H),N;A(N)(G*1),N;J	V,V;A$1,R;A$-1,X;v	X,R;K	N,V;S	ai;D	4(P),N;A(N)(G*1),N;D	4(H),d;A(d)(G*1),d;K	d,N;AT	ai;J	V,V;A$1,V;v	V,X;K	d,N;AU	aj;J	N,N;AS	a7;A	P,P;A(P)(G*1),P;A	H,H;A(H)(G*1),H;D(P)(N*4),P;D-4(P),P;D(H)(N*4),H;D-4(H),H;D	1(N),V;Q	al;a7:W	H,H;Q	ah;a8:A$-1,H;Q	ah;a9:A$1,H;aa:AI$2,M;AD	ag;J	H,H;S	ab;W	F,F;Q	af;ab:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
D	8(I),H;D	8(F),M;A	H,H;A(H)(G*1),I;A	M,H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17326(SB);C 16a,E;J	E,E;Z	ac;W	E,E;Q	ae;ac:
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),H
T$16,H;A(H)(G*1),I
A	l1+12(FP),H
T$16,H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17326(SB);C 16a,E;J	E,E;Z	ad;W	E,E;Q	ae;ad:A$1,E;ae:J	E,E;Ac	CL;U	CL,F;af:A	F,E
A E,r0+24(FP)
c
ag:A	H,E
A E,r0+24(FP)
c
ah:J	H,H;AV	R8B;U	R8B,H;Q	aa;ai:A	R,H;Q	ah;aj:A	X,R;Q	ai;ak:T$-4,P;T$-4,H;al:A	P,N;A(N)(G*1),N;A	H,d;A(d)(G*1),d;K	d,N;AH	ai;AN	aj;AC	V;K	V,$2;AF	ak;W	H,H;Q	ah;am:J	H,H;AV	R8B;U	R8B,H;Q	aa;an:A	R,H;Q	am;ao:A	X,R;Q	an;ap:T$-4,P;T$-4,H;aq:A	P,N;A(N)(G*1),N;A	H,d;A(d)(G*1),d;K	d,N;AH	an;AN	ao;AC	V;K	V,$2;AF	ap;W	H,H;Q	am

TEXT ·Fn21769(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;D-16(H),P;A	P,80(E);D-4(H),P;A$0,(G)(P*1);J	I,I;S	a0;W	V,V;Q	a1;a0:D	4(I),V;A(V)(G*1),V;a1:
B	E,m+0(FP)
A	H,64a;J	F,F;Z	a9;A	P,76a;A	V,72a;A	F,N;A(N)(G*1),G;J	G,G;Z	a4;Q	a3;a2:A	H,F;a3:A	F,68a;A$8520368,I;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;Z	a5
B	m+0(FP),E
B	32(E),G;A	68a,H;T$20,H;A	H,P;A(P)(G*1),G;J	G,G;S	a2;A	64a,H;A	76a,P;A	72a,V;a4:W	F,F;Q	a6;a5:
B	m+0(FP),E
A	64a,H;A	76a,P;A	72a,V;A	68a,F;a6:J	F,F;Z	a9;D-4(H),G;A	F,I;A	G,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18922(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	aa;B	32(G),F;A	76a,H;A(H)(F*1),M;J	E,E;Z	a8;J	M,M;Z	a8;D	100(M),H;A(H)(F*1),I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn18732(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	aa;A	E,60a;B	F,E;A	72a,I;B E,(f);A I,8a;O ·gcasmFwdFn18732(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	aa;B	32(F),G;A	60a,H;K	E,H;Z	a7;A	76a,H;A$0,(G)(H*1);B	F,E;A	72a,V;Q	a9;a7:A	76a,H;A(H)(G*1),M;T$80,M;A(M)(G*1),P;D	1(P),V;A	V,(G)(M*1);J	P,P;AS	ac;A(H)(G*1),M;B	F,G;a8:J	M,M;S	ad;B	G,E;A	72a,V;a9:A	V,I;B E,(f);A I,8a;O ·gcasmFwdFn18225(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	ab;aa:W	E,E
A E,r0+16(FP)
c
ab:B	F,G;A	E,M;Q	ad;ac:B	F,G;W	M,M;ad:A	64a,F;A	F,80(G);A	M,E
A E,r0+16(FP)
c

TEXT ·Fn21775(SB),$40-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a4;a0:B	32(E),H;D-112(V),P;A	P,80(E);D-8(V),P;A	F,(H)(P*1);D-4(V),P;A	I,(H)(P*1);T$4,M;A(M)(H*1),M;D-80(V),I;D-68(V),P;B$-4294967292,N;B	N,(H)(P*1);D-72(V),P;D-4(V),R;A	R,(H)(P*1);D-76(V),P;A$1,(H)(P*1);A	I,P;A$8803965,(H)(P*1);D-100(V),P;D-88(V),R;B	N,(H)(R*1);D-92(V),N;D-8(V),R;A	R,(H)(N*1);D-96(V),R;A$1,(H)(R*1);A	P,P;A$8730247,(H)(P*1);D-24(V),P;A$0,(H)(P*1);D-32(V),P;B$0,(H)(P*1);D-40(V),P;B$0,(H)(P*1);D-100(V),P;B(P)(H*1),P;D-60(V),R;B	P,(H)(R*1);B(H)(N*1),P;D-52(V),N;B	P,(H)(N*1);D-84(V),P;A(P)(H*1),P;D-44(V),N;A	P,(H)(N*1);D	56(M),P;T$52,M;r	H,M;C(M),M;B	64(E),N;A(P)(H*1),F;j	N,M;AA	a3;B	56(E),H;y$4,M;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty5(SB),H;j	P,H;S	a2
B	E,m+0(FP)
A	V,28a;B(G),H;O	H
B	m+0(FP),H
K	40(H),$0;Z	a1;W	E,E
A E,r0+24(FP)
c
a1:A	28a,F;A	F,80(H)
A E,r0+24(FP)
c
a2:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a3:O	Tbnd(SB);a4:AE	E,E;Q	a4

TEXT ·Fn21781(SB),$48-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;J$3,M;Z	a9;AI$1,M;AD	a0;D	64(F),H;D	64(I),P;A(P)(G*1),P;A(H)(G*1),H;J	P,P;Z	a0;J	H,H;S	a6;a0:AI$0,M;AD	a5;D	68(F),H;D	68(I),P;A(P)(G*1),P;A(H)(G*1),H;J	P,P;Z	a4;J	H,H;Z	a3;J	P,P;Z	a2;D	12(P),V;A(V)(G*1),V;D	12(H),N;A(N)(G*1),N;J	V,V;A$1,R;A$-1,X;v	X,R;K	N,V;S	an;D	4(P),N;A(N)(G*1),N;D	4(H),d;A(d)(G*1),d;K	d,N;AT	an;J	V,V;A$1,V;v	V,X;K	d,N;AU	ao;J	N,N;AS	a1;A	P,P;A(P)(G*1),P;A	H,H;A(H)(G*1),H;D(P)(N*4),P;D-4(P),P;D(H)(N*4),H;D-4(H),H;D	1(N),V;Q	aq;a1:W	H,H;Q	am;a2:A$-1,H;Q	am;a3:W	H,H;Q	aa;a4:W	H,H;Q	aa;a5:W	H,H;Q	aa;a6:J	P,P;Z	a8;D	12(P),V;A(V)(G*1),V;D	12(H),N;A(N)(G*1),N;J	V,V;A$1,R;A$-1,X;v	X,R;K	N,V;S	ai;D	4(P),N;A(N)(G*1),N;D	4(H),d;A(d)(G*1),d;K	d,N;AT	ai;J	V,V;A$1,V;v	V,X;K	d,N;AU	aj;J	N,N;AS	a7;A	P,P;A(P)(G*1),P;A	H,H;A(H)(G*1),H;D(P)(N*4),P;D-4(P),P;D(H)(N*4),H;D-4(H),H;D	1(N),V;Q	al;a7:W	H,H;Q	ah;a8:A$-1,H;Q	ah;a9:A$1,H;aa:AI$2,M;AD	ag;J	H,H;S	ab;W	F,F;Q	af;ab:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
D	8(I),H;D	8(F),M;A	H,H;A(H)(G*1),I;A	M,H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17326(SB);C 16a,E;J	E,E;Z	ac;W	E,E;Q	ae;ac:
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),H
T$16,H;A(H)(G*1),I
A	l1+12(FP),H
T$16,H;A(H)(G*1),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn17326(SB);C 16a,E;J	E,E;Z	ad;W	E,E;Q	ae;ad:A$1,E;ae:J	E,E;Ac	CL;U	CL,F;af:A	F,E
A E,r0+24(FP)
c
ag:A	H,E
A E,r0+24(FP)
c
ah:J	H,H;AV	R8B;U	R8B,H;Q	aa;ai:A	R,H;Q	ah;aj:A	X,R;Q	ai;ak:T$-4,P;T$-4,H;al:A	P,N;A(N)(G*1),N;A	H,d;A(d)(G*1),d;K	d,N;AH	ai;AN	aj;AC	V;K	V,$2;AF	ak;W	H,H;Q	ah;am:J	H,H;AV	R8B;U	R8B,H;Q	aa;an:A	R,H;Q	am;ao:A	X,R;Q	an;ap:T$-4,P;T$-4,H;aq:A	P,N;A(N)(G*1),N;A	H,d;A(d)(G*1),d;K	d,N;AH	an;AN	ao;AC	V;K	V,$2;AF	ap;W	H,H;Q	am

TEXT ·Fn21839(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(E),G;A	96(E),P;A	G,V;u	P,G;K	G,$65536;AF	a0;O Hp5(SB);Q	ad;a0:D-32(V),G;A	G,80(E);J$3,F;S	a1;W	F,F;Q	aa;a1:J	I,I;S	a2;W	F,F;Q	aa;a2:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B E,(f);O ·gcasmFwdFn18877(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a8;J	E,E;S	a3;B	F,E;W	F,F;Q	aa;a3:A	E,88a;B	32(F),G
A	l0+8(FP),H
D	72(H),V;A	V,92a;A(V)(G*1),P;T$9,H;A	E,I;A$9137268,M;B	F,E;W	F,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn18890(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a8;J	E,E;S	a4;W	E,E;Q	a7;a4:
A	l1+12(FP),V
AI$0,V;AD	a5;B	32(G),V
A	l0+8(FP),N
T$68,N;A(N)(V*1),H;J	H,H;Z	a5;A	92a,N;A(N)(V*1),P;B	G,E;A	88a,I;W	F,F;A$8438167,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn18890(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a8;J	E,E;S	a5;W	E,E;Q	a7;a5:B	G,E;A	88a,I;B E,(f);A I,8a;O ·gcasmFwdFn18887(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a8;J	E,E;S	a6;B	F,G;W	E,E;Q	a7;a6:B	64(F),H
A	l2+16(FP),M
C	M,M;j	H,M;AA	ac;B	56(F),H;y$4,M;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty5(SB),I;j	P,I;S	ab;A	E,80a;B(G),H;A	E,I;B	F,E
A	l3+20(FP),F
n$-40;O	H;n$40
B	m+0(FP),H
K	40(H),$0;S	a8;A	E,76a;B	H,E;A	80a,I;B E,(f);A I,8a;O ·gcasmFwdFn18936(SB)
B	m+0(FP),E
K	40(E),$0;S	a8;B	E,G;A	76a,E;a7:A	E,84a;B	G,E;A	88a,I;B E,(f);A I,8a;O ·gcasmFwdFn18878(SB)
B	m+0(FP),F
K	40(F),$0;Z	a9;a8:W	E,E
A E,r0+24(FP)
c
a9:B	F,E;A	84a,F;aa:T$32,80(E);A	F,E
A E,r0+24(FP)
c
ab:B	P,E;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn21877(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(E),G;A	96(E),P;A	G,V;u	P,G;K	G,$65536;AF	a0;O Hp5(SB);Q	af;a0:D-32(V),G;A	G,80(E);AI$0,F;AH	a1;W	F,F;Q	ac;a1:J	I,I;S	a2;W	F,F;Q	ac;a2:
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B E,(f);O ·gcasmFwdFn18877(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	aa;J	E,E;S	a3;B	F,E;W	F,F;Q	ac;a3:A	E,84a;B	32(F),G
A	l0+8(FP),V
D	8(V),N;A(N)(G*1),H;J	H,H;Z	a5;T$12,V;A(V)(G*1),P;A	E,I;A$8438167,M;B	F,E;W	F,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn18890(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	aa;J	E,E;S	a4;W	E,E;Q	a9;a4:B	32(G),F;A	84a,E
A	l0+8(FP),V
B	F,G
B	m+0(FP),F
a5:D	16(V),H;A(H)(G*1),I;J	I,I;Z	a7;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn18079(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	aa;A	84a,I;A$8667458,M;A	E,H;B	F,E;W	F,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18889(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	aa;J	E,E;S	a6;W	E,E;Q	a9;a6:A	84a,E;B	G,F;a7:A	E,I;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn18887(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	aa;J	E,E;S	a8;B	F,G;W	E,E;Q	a9;a8:B	64(F),H
A	l2+16(FP),M
C	M,M;j	H,M;AA	ae;B	56(F),H;y$4,M;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty5(SB),I;j	P,I;S	ad;A	E,76a;B(G),H;A	E,I;B	F,E
A	l3+20(FP),F
n$-40;O	H;n$40
B	m+0(FP),H
K	40(H),$0;S	aa;A	E,72a;B	H,E;A	76a,I;B E,(f);A I,8a;O ·gcasmFwdFn18936(SB)
B	m+0(FP),E
K	40(E),$0;S	aa;B	E,G;A	72a,E;a9:A	E,80a;B	G,E;A	84a,I;B E,(f);A I,8a;O ·gcasmFwdFn18878(SB)
B	m+0(FP),F
K	40(F),$0;Z	ab;aa:W	E,E
A E,r0+24(FP)
c
ab:B	F,E;A	80a,F;ac:T$32,80(E);A	F,E
A E,r0+24(FP)
c
ad:B	P,E;B	Ty1(SB),F;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn21979(SB),$40-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a4;a0:B	32(E),H;D-112(V),P;A	P,80(E);D-8(V),P;A	F,(H)(P*1);D-4(V),P;A	I,(H)(P*1);T$4,M;A(M)(H*1),M;D-80(V),I;D-68(V),P;B$-4294967292,N;B	N,(H)(P*1);D-72(V),P;D-4(V),R;A	R,(H)(P*1);D-76(V),P;A$1,(H)(P*1);A	I,P;A$8803965,(H)(P*1);D-100(V),P;D-88(V),R;B	N,(H)(R*1);D-92(V),N;D-8(V),R;A	R,(H)(N*1);D-96(V),R;A$1,(H)(R*1);A	P,P;A$8730247,(H)(P*1);D-24(V),P;A$0,(H)(P*1);D-32(V),P;B$0,(H)(P*1);D-40(V),P;B$0,(H)(P*1);D-100(V),P;B(P)(H*1),P;D-60(V),R;B	P,(H)(R*1);B(H)(N*1),P;D-52(V),N;B	P,(H)(N*1);D-84(V),P;A(P)(H*1),P;D-44(V),N;A	P,(H)(N*1);D	52(M),P;T$48,M;r	H,M;C(M),M;B	64(E),N;A(P)(H*1),F;j	N,M;AA	a3;B	56(E),H;y$4,M;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty5(SB),H;j	P,H;S	a2
B	E,m+0(FP)
A	V,28a;B(G),H;O	H
B	m+0(FP),H
K	40(H),$0;Z	a1;W	E,E
A E,r0+24(FP)
c
a1:A	28a,F;A	F,80(H)
A E,r0+24(FP)
c
a2:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a3:O	Tbnd(SB);a4:AE	E,E;Q	a4

TEXT ·Fn21986(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;D	20(I),H;A(H)(G*1),H;D	20(F),P;A(P)(G*1),P;J	P,P;A$0,E;v	H,E;J	E,E;S	a1;J	H,H;Z	a0;A$-1,H;Q	a9;a0:J	P,P;Ac	SIB;U	SIB,H;Q	a9;a1:D	12(H),V;A(V)(G*1),V;D	12(P),N;A(N)(G*1),N;J	V,V;A$1,R;A$-1,X;v	X,R;K	N,V;Z	a2;A$1,V;A	R,X;Q	a8;a2:D	4(H),N;A(N)(G*1),N;D	4(P),d;A(d)(G*1),d;K	d,N;AF	a3;A$1,V;A	R,X;Q	a8;a3:J	V,V;A$1,V;v	V,X;K	d,N;AU	a8;J	N,N;AU	a4;W	H,H;Q	a9;a4:A	H,H;A(H)(G*1),H;A	P,P;A(P)(G*1),P;D(H)(N*4),H;D-4(H),H;D(P)(N*4),P;D-4(P),P;w	N;Q	a6;a5:T$-4,H;T$-4,P;a6:A	H,d;A(d)(G*1),d;A	P,g;A(g)(G*1),g;K	g,d;AH	a7;AN	a8;AC	N;K	N,$2;AF	a5;W	H,H;Q	a9;a7:A	R,X;a8:A	X,H;a9:J$3,M;Z	am;AI$1,M;AD	ae;D	16(I),P;A(P)(G*1),P;D	16(F),V;A(V)(G*1),V;J	P,P;Ac	R10B;U	R10B,N;J	V,V;Ac	R11B;U	R11B,R;q	R,N;J	N,N;Z	aa;J	H,H;Z	ab;aa:q$1,M;W$1,M;U	DIB,M;AY	M,N;J	N,N;Z	af;W	E,E;Q	an;ab:J	V,V;A$0,F;v	P,F;J	F,F;Z	ad;D	12(P),F;A(F)(G*1),F;D	12(V),I;A(I)(G*1),I;J	F,F;A$1,H;A$-1,M;v	M,H;K	I,F;S	au;D	4(P),I;A(I)(G*1),I;D	4(V),N;A(N)(G*1),N;K	N,I;AT	au;J	F,F;A$1,F;v	F,M;K	N,I;AU	av;J	I,I;AS	ac;A	P,F;A(F)(G*1),F;A	V,P;A(P)(G*1),P;D(F)(I*4),F;D-4(F),F;D(P)(I*4),P;D-4(P),P;w	I;Q	ax;ac:W	R,R;Q	at;ad:J	P,P;Z	at;A$-1,R;Q	at;ae:AI$0,M;AD	al;af:T$24,F;T$24,I;A(I)(G*1),I;A(F)(G*1),F;J	I,I;Z	ak;J	F,F;Z	aj;J	H,H;S	ai;J	I,I;Z	ah;D	12(I),H;A(H)(G*1),H;D	12(F),M;A(M)(G*1),M;J	H,H;A$1,P;A$-1,V;v	V,P;K	M,H;S	ap;D	4(I),M;A(M)(G*1),M;D	4(F),N;A(N)(G*1),N;K	N,M;AT	ap;J	H,H;A$1,H;v	H,V;K	N,M;AU	aq;J	M,M;AS	ag;A	I,I;A(I)(G*1),I;A	F,F;A(F)(G*1),F;D(I)(M*4),I;D-4(I),I;D(F)(M*4),F;D-4(F),F;D	1(M),H;Q	as;ag:W	E,E;Q	ao;ah:A$-1,E;Q	ao;ai:W	E,E;Q	an;aj:W	E,E
A E,r0+24(FP)
c
ak:W	E,E
A E,r0+24(FP)
c
al:W	E,E
A E,r0+24(FP)
c
am:J	H,H;AV	CL;U	CL,E
A E,r0+24(FP)
c
an:
A E,r0+24(FP)
c
ao:J	E,E;AV	CL;U	CL,E;Q	an;ap:A	P,E;Q	ao;aq:A	V,P;Q	ap;ar:T$-4,I;T$-4,F;as:A	I,M;A(M)(G*1),M;A	F,N;A(N)(G*1),N;K	N,M;AH	ap;AN	aq;AC	H;K	H,$2;AF	ar;W	E,E;Q	ao;at:J	R,R;AV	CL;U	CL,E
A E,r0+24(FP)
c
au:A	H,R;Q	at;av:A	M,H;Q	au;aw:T$-4,F;T$-4,P;ax:A	F,V;A(V)(G*1),V;A	P,N;A(N)(G*1),N;K	N,V;AH	au;AN	av;AC	I;K	I,$2;AF	aw;W	R,R;Q	at

TEXT ·Fn220(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),P;A(G)(P*1),P;K	P,$1;S	a3
A	F,l1+12(FP)
D	56(I),P;U(G)(P*1),P;D	48(I),V;K	P,$6;S	a0;A	V,P;A(P)(G*1),P;Q	a1;a0:
A	I,l0+8(FP)
A	V,68a;A	V,I;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;Z	a2;B	32(G),P
A	l0+8(FP),I
B	P,G;A	E,P
B	m+0(FP),E
a1:T$16,I;A	I,64a;D	16(P),V;A(V)(G*1),M;D	20(P),F;A$1,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn219(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;Z	a5;B	32(G),E;A	64a,F;A	F,F;A(F)(E*1),F;A	F,G;w(E)(G*1)
A	l1+12(FP),G
D	8(G),I;A$776,(E)(I*1);A	G,G;A	F,(E)(G*1);Q	a5;a2:B	G,E;A$9,F;A$1,G;A$4,I;A	68a,H;Q	a4;a3:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;A$1,F;W	G,G;W	I,I;W	H,H;a4:W	M,M;A	H,P;A	I,H;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;a5:
c
a6:
c

TEXT ·Fn22236(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),F;D-80(F),H;A	H,80(E);D-68(F),H;A$0,(G)(H*1);J	I,I;S	a0;W	G,G;Q	a8;a0:D	340(I),P;A(P)(G*1),G;J	G,G;S	a1;W	G,G;Q	a8;a1:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,80a;A	H,92a;D-64(F),H;A	H,88a;D-68(F),M;A	G,I;A	H,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17994(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;S	a2;B	G,E;A	80a,F;W	G,G;Q	a8;a2:B	32(G),V
A	l0+8(FP),N
D	348(N),R;D	344(N),X;D	336(N),d;A(d)(V*1),I;A(R)(V*1),H;A(X)(V*1),M;A	92a,R;A(R)(V*1),F;J	I,I;S	a3;W	E,E;Q	a4;a3:A	H,76a;A	M,72a;A	F,84a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn18082(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),V;J	E,E;A$0,G;AZ	E,G;A	84a,F;A	76a,H;A	72a,M
A	l0+8(FP),N
A	G,E
B	m+0(FP),G
a4:K	E,F;A$0,R;v	E,R;J	R,R;Z	a5;B	G,E;A	80a,F;W	G,G;Q	a8;a5:T$8,N;A(V)(N*1),P;B	G,E;A	88a,I;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn18217(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;Z	a7;a6:W	E,E
A E,r0+16(FP)
c
a7:A	80a,F;A	E,I;B	G,E;A	I,G;a8:A	F,80(E);A	G,E
A E,r0+16(FP)
c

TEXT ·Fn2239(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),G;A	G,76a;D-160(G),H;A	H,92a;A	H,80(E);D	20(F),I;A	I,80a;D-4(G),F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11236(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	aa;J	E,E;S	a0;W	E,E;Q	ac;a0:B	G,E;A	80a,I;A$9137603,F;A$8,M;W	H,H
A	l2+16(FP),P
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11241(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	aa;J	E,E;S	a1;W	E,E;Q	ac;a1:A	E,88a;A	76a,F;T$-152,F;A	E,I;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11219(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	aa;J	E,E;S	a2;B	32(G),H;A	76a,M;D-127(M),P;U(P)(H*1),H;AI$6,H;AD	a2;A$8401602,E;Q	a9;a2:B	G,E
A	l0+8(FP),I
A	88a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn2289(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	aa;J	E,E;S	a9;B	32(G),P
A	l0+8(FP),V
J	V,V;S	a3;A$28,N;Q	a5;a3:D	44(V),N;U(P)(N*1),N;AI$0,N;AH	a4;J	V,V;A$0,N;Q	a5;a4:D	36(V),N;A(N)(P*1),N;J	V,V;a5:S	a6;A$8761856,V;Q	a8;a6:D	44(V),R;U(P)(R*1),R;AI$0,R;AH	a7;W	V,V;Q	a8;a7:T$16,V;A(V)(P*1),V;a8:A	76a,R;T$-156,R;A	V,(P)(R*1);A	92a,H;A	H,V;A	N,(P)(V*1);B	G,E;W	I,I;A$2,F;A$8609405,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),E
K	40(E),$0;S	aa;B	E,G;W	E,E;a9:A	E,84a;B	G,E;A	88a,I;A$3,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11207(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;Z	ab;aa:W	E,E
A E,r0+24(FP)
c
ab:A	84a,E;ac:A	76a,F;A	F,80(G)
A E,r0+24(FP)
c

TEXT ·Fn224(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,56a;D-32(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(G)(N*1),N;B	·_consts(SB),R;A(R)(G*1),R;D-28(H),X;A	R,(G)(X*1);B	·_consts+16(SB),R;A(R)(G*1),R;D-20(H),X;A	R,(G)(X*1);A	P,R;D-4(H),X;A	X,(G)(R*1);D-24(H),R;D-8(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$9241041,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a0;K	E,$-1;Z	a2;B	32(G),H;A	56a,P;D-4(P),V;A	V,60a;A(V)(H*1),I;T$-8,P;A(P)(H*1),F;B	G,E;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn225(SB)
B	m+0(FP),G
K	40(G),$0;Z	a1;a0:
c
a1:B	32(G),E;A	60a,F;A(E)(F*1),F;A(F)(E*1),F;A	F,I;w(E)(I*1)
A	l1+12(FP),I
D	8(I),H;A$776,(E)(H*1);A	I,I;A	F,(E)(I*1);a2:A	56a,E;A	E,80(G)
c

TEXT ·Fn22437(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;A	80(E),P;D-80(P),N;A	N,80(E);D-68(P),N;A$0,(G)(N*1);J	I,I;S	a0;W	F,F;Q	a6;a0:D	24(I),R;A(R)(G*1),R;J	R,R;S	a1;W	F,F;Q	a6;a1:
B	E,m+0(FP)
A	P,76a;D	16(I),X;U(X)(G*1),G;AI$4,G;AD	a5;J	F,F;S	a2;W	N,N;Q	a4;a2:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,84a;A	X,80a;D-64(P),F;D-68(P),M;A	R,I;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17994(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;S	a3;B	G,E;A	76a,P;W	F,F;Q	a6;a3:B	32(G),N;A	80a,R;U(R)(N*1),X;q$199,X;t	R12B,(N)(R*1);A	84a,R;A(R)(N*1),N;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),H
A	l2+16(FP),M
A	76a,P;a4:T$-64,P;A	N,V;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn22438(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a7;A	76a,P;A	E,F;B	G,E;Q	a6;a5:B E,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A$9129927,I;A$867,F;A$8803161,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A$57,I;A$237,F;W	M,M;A	M,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;S	a7;B	G,E;A	76a,P;W	F,F;a6:A	P,80(E);A	F,E
A E,r0+24(FP)
c
a7:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn226(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,56a;D-32(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(G)(N*1),N;B	·_consts(SB),R;A(R)(G*1),R;D-28(H),X;A	R,(G)(X*1);B	·_consts+16(SB),R;A(R)(G*1),R;D-20(H),X;A	R,(G)(X*1);A	P,R;D-4(H),X;A	X,(G)(R*1);D-24(H),R;D-8(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$9241041,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a0;K	E,$-1;Z	a2;B	32(G),H;A	56a,P;D-4(P),V;A	V,60a;A(V)(H*1),I;T$-8,P;A(P)(H*1),F;B	G,E;A$1,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn225(SB)
B	m+0(FP),G
K	40(G),$0;Z	a1;a0:
c
a1:B	32(G),E;A	60a,F;A(E)(F*1),F;A(F)(E*1),F;A	F,I;w(E)(I*1)
A	l1+12(FP),I
D	8(I),H;A$776,(E)(H*1);A	I,I;A	F,(E)(I*1);a2:A	56a,E;A	E,80(G)
c

TEXT ·Fn22766(SB),$120-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;A	80(E),V;D-16(V),X;A	X,80(E);D	108(I),X;A(X)(G*1),d;D-4(V),g;A	d,(G)(g*1);J	H,H;Z	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	V,84a;A	X,108a;A	g,104a;K	H,$1073741824;A$1073741824,d;A	H,P;BB	d,P;Q	a2;a0:A	d,(G)(X*1);A	V,80(E);A$1,E
A E,r0+24(FP)
c
a1:A	X,F;A	96a,X;T	g,X;A	X,I;A	92a,X;D(g)(X*1),M;A	84a,V;A	F,P;A	I,F;A	G,H
A	l0+8(FP),I
B	d,G;a2:A	M,92a;A	F,96a;A	P,100a;A	H,88a;D	80(I),X;U(G)(X*1),N;D	128(I),H;D	32(I),G;T$-4,V;AB$1,N;q$1,N;A	M,I;A	P,M;A	G,P;A$15512,R;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;A R,36a;O ·gcasmFwdFn22759(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A	88a,G;A	100a,X;u	X,G;B	32(E),d;K	X,G;A	X,g;Az	G,X;J	G,G;S	a1;A	104a,F;A(F)(d*1),F;A	84a,V;A	108a,X;B	d,G;A	F,d;Q	a0;a3:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn2278(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;D-16(H),M;A	M,80(E);D	8(I),P;A(G)(P*1),V;K	V,F;AA	a0;T$12,I;A(I)(G*1),I;Q	a3;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,48a;A	M,56a;D	20(F),V;A	V,(G)(P*1);D	12(I),P;A	P,60a;A(P)(G*1),G;z$4,V;A	V,52a;J	G,G;S	a1;A	V,I;B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a5;B	32(F),G;Q	a2;a1:A	G,I;A	V,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11463(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),P;B	G,F;B	P,G;a2:A	60a,P;A	E,(G)(P*1);J	E,E;Z	a4;A	48a,H;A	E,I;B	F,E
A	l1+12(FP),F
a3:z$4,F;D(I)(F*1),M;D	12(M),M;A	M,M;A$0,(G)(M*1);D(I)(F*1),F;D	4(F),F;A	F,F;B$0,(G)(F*1);W	F,F;Q	a7;a4:A	56a,H;A	H,P;A	52a,V;A	V,(G)(P*1);B	·_consts+168(SB),P;A(P)(G*1),G;B	F,E
A	l0+8(FP),I
A	G,F;A$8581527,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn2270(SB)
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:W	E,E
A E,r0+16(FP)
c
a6:B	G,E;A	48a,H;A$-1,F;a7:A	H,80(E);A	F,E
A E,r0+16(FP)
c

TEXT ·Fn22806(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
A	I,F;r	32(E),F;A(F),I;B E,(f);A I,8a;O ·gcasmFwdFn22805(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a7;J	E,E;Z	a8;A	E,56a;B	32(F),G
A	l0+8(FP),P
D	12(P),V;A(V)(G*1),I;T$16,P;A(P)(G*1),G;D	12(E),M;D	16(E),H;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn20074(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;S	a0;A	56a,I;Q	a6;a0:B	32(G),P
A	l0+8(FP),V
D	4(V),N;A(N)(P*1),I;T$8,V;A(V)(P*1),F;A	56a,M;D	4(M),P;D	8(M),H;B	G,E;A	P,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn20074(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;S	a1;A	56a,I;Q	a6;a1:B	32(G),F
A	l0+8(FP),H
D	24(H),M;A(M)(F*1),I;J	I,I;S	a2;W	E,E;Q	a3;a2:A	M,60a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn17989(SB);C 16a,E;J	E,E;Z	a4
B	m+0(FP),E
B	32(E),F;A	60a,G;A(G)(F*1),G
A	l0+8(FP),H
A	G,E
B	m+0(FP),G
a3:A	56a,I;D	20(I),M;T$20,H;D	24(I),P;A	E,(F)(P*1);A	H,H;A(F)(H*1),H;A	M,M;A	H,(F)(M*1);A$1,E;Q	a5;a4:
B	m+0(FP),G
A	56a,I;W	E,E;a5:J	E,E;S	a9;a6:T$20,I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn20067(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;B	32(E),G;A	56a,H;T$12,H;A(H)(G*1),I;A$9130771,F;A$62,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;B	32(E),G;A	56a,P;D	4(P),V;A(V)(G*1),I;T$8,P;A(P)(G*1),F;A$9130771,M;A$63,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A	56a,I;A$28,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn18832(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A	56a,I;A$9130771,F;A$73,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;Z	a8;a7:W	E,E
A E,r0+16(FP)
c
a8:W	E,E
A E,r0+16(FP)
c
a9:A	I,E
A E,r0+16(FP)
c

TEXT ·Fn22821(SB),$48-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	aa;a0:B	32(E),H;D-48(V),P;A	P,80(E);D-4(V),N;A$0,(H)(N*1);D-16(V),R;B$0,(H)(R*1);D-24(V),R;B$0,(H)(R*1);D-32(V),R;B$0,(H)(R*1);J	I,I;Z	a6;A	I,X;A(X)(H*1),X;J	X,X;Z	a6;D	12(I),d;A(d)(H*1),d;J	d,d;Z	a6;D-36(V),g;A	N,G;B$-4294967292,N;B	N,(H)(g*1);D-44(V),N;A$6,(H)(N*1);A	P,N;A	F,(H)(N*1);D-40(V),N;D-4(V),g;A	g,(H)(N*1);B	64(E),H;C	d,N;j	H,N;AA	a9;B	56(E),H;y$4,N;B(H)(N*1),d;B	8(H)(N*1),H;B	Ty5(SB),I;j	d,I;S	a8
B	E,m+0(FP)
A	M,l2+16(FP)
A	V,36a;A	G,32a;A	R,28a;B(H),M;A	X,I;A	P,F;B	H,G;O	M
B	m+0(FP),H
K	40(H),$0;S	a7;J	E,E;S	a1;B	H,E
A	l2+16(FP),M
A	36a,V;Q	a6;a1:B	32(H),F;A	36a,G;K	G,$48;S	a2;W	I,I;Q	a3;a2:A	28a,I;A(F)(I*1),I;K	I,$-1;Ac	BL;U	BL,I;a3:J	I,I;S	a4;B	H,E
A	l2+16(FP),M
A	G,V;Q	a6;a4:A	32a,I;A(I)(F*1),F;J	F,F;Z	a5;B	H,E;A	G,V;A	F,M;Q	a6;a5:B	H,E
A	l2+16(FP),M
A	G,V;a6:A	V,80(E);A	M,E
A E,r0+24(FP)
c
a7:W	E,E
A E,r0+24(FP)
c
a8:B	d,E;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:AE	E,E;Q	aa

TEXT ·Fn229(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,56a;D-32(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(G)(N*1),N;B	·_consts(SB),R;A(R)(G*1),R;D-28(H),X;A	R,(G)(X*1);B	·_consts+24(SB),R;A(R)(G*1),R;D-20(H),X;A	R,(G)(X*1);A	P,R;D-4(H),X;A	X,(G)(R*1);D-24(H),R;D-8(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$9241041,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a0;K	E,$-1;Z	a2;B	32(G),H;A	56a,M;D-4(M),P;A	P,60a;A(P)(H*1),I;T$-8,M;A(M)(H*1),F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn230(SB)
B	m+0(FP),G
K	40(G),$0;Z	a1;a0:
c
a1:B	32(G),E;A	60a,F;A(E)(F*1),F;A(F)(E*1),F;A	F,I;w(E)(I*1)
A	l1+12(FP),I
D	8(I),H;A$776,(E)(H*1);A	I,I;A	F,(E)(I*1);a2:A	56a,E;A	E,80(G)
c

TEXT ·Fn2296(SB),$96-36
L
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),M
A	80(E),H;A	H,72a;D-64(H),G;B	32(E),P;A	G,80(E);AI$1,M;AD	a0
A	M,l2+24(FP)
D-56(H),I;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn2261(SB)
B	m+0(FP),E
B	32(E),P;A	72a,F;D-56(F),G;B(G)(P*1),G
A	l0+8(FP),I
A	F,H
A	l2+24(FP),M
B	G,F;a0:D-8(H),G;B	F,(P)(G*1);B$253402318799,G;j	F,G;AU	a7;AI$0,M;AD	a3;D-8(H),G;A	G,G;B(P)(G*1),G;B$-67908586878892801,V;r	G,V;B$-135817173789408001,N;j	N,V;AN	a2;B	G,80a;D-56(H),G;A	G,60a;D-24(H),I;D-20(H),F;T$-16,H;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37816(SB);A	72a,G;T$-20,G
B	m+0(FP),E
r	32(E),G;C(G),G;B	80a,P;AW(G)(P*1),I;A	60a,F;B E,(f);B I,8a;A F,16a;O ·gcasmFwdFn37813(SB);C 24a,E
B	m+0(FP),G
B	32(G),P;J	E,E;AT	a1;B	G,E
A	l0+8(FP),I
A	72a,H;A	60a,F;Q	a6;a1:B	G,E
A	l0+8(FP),I
A	72a,H;a2:B	·_consts+168(SB),M;A$61,(P)(M*1);W	F,F;Q	a6;a3:D-56(H),F;A	F,64a;D-8(H),G;A	G,G;B(P)(G*1),I;B E,(f);B I,8a;A F,16a;O ·gcasmFwdFn37813(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;J	E,E;AF	a4;B	·_consts+168(SB),M;A$61,(H)(M*1);W	E,E;Q	a5;a4:A	72a,M;D-16(M),P;A$26783640,(H)(P*1);D-24(M),P;B$0,(H)(P*1);A	64a,E;a5:
A	l0+8(FP),I
A	E,F;B	H,P;B	G,E;A	72a,H;a6:J	F,F;Z	a7;A	I,G;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37810(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	ac;B	32(G),H;J	E,E;S	aa;B	G,E
A	l0+8(FP),I
B	H,P;A	72a,H;a7:A	I,F;W$9511032,I;J$3,I;Z	a8;A	F,G;A$25,M;A$9511032,V;Q	al;a8:B	·_consts+184(SB),G;U(P)(G*1),G;J	G,G;S	a9;A	F,G;A$25,M;A$9511032,V;Q	al;a9:A	F,G;A$9511032,I;A$25,M;Q	ak;aa:A	E,68a;A	80(G),M;A	M,76a;D-32(M),P;A	P,80(G);B	·_consts+176(SB),V;U(V)(H*1),V;J	V,V;Z	ab;B	·_consts+192(SB),N;U(N)(H*1),N;J	N,N;Z	ab;D-8(M),I;B$0,(H)(I*1);D-16(M),I;B$0,(H)(I*1);D-24(M),I;B$0,(H)(I*1);A	P,I;B$0,(H)(I*1);A$9843599,F;Q	ag;ab:AP	R9B,F;A	E,I;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;Q	ad;ac:W	E,E
A E,r0+32(FP)
c
ad:A	76a,F;A	F,80(G);A	E,F;t$0,(H)(F*1);A	68a,E;ae:A	72a,F;A	F,80(G)
A E,r0+32(FP)
c
af:D	1(N),F;A	I,V;ag:A	V,I;AB$3,V;q$28,V;D(V)(M*1),P;D-32(P),P;A	P,P;AW(H)(P*1),V;C(V),V;C	I,I;A	F,N;B	I,F;A$1,R;z	F,R;C	R,I;ORQ	I,V;A	V,(H)(P*1);A	N,I;U(I)(H*1),I;J	I,I;S	af;A	E,F;U(F)(H*1),F;J	F,F;Z	ad;A	E,I;Q	ai;ah:A	F,E;A	P,F;ai:A	F,P;AB$3,F;q$28,F;D(F)(M*1),F;D-32(F),F;A	F,F;A(F)(H*1),F;C	P,P;AI	P,F;AH	ad;D	1(E),F;A	F,P;U(P)(H*1),P;J	P,P;S	ah;A	F,E;Q	ad;aj:A	V,I;ak:A	I,V;A(P)(V*1),V;D-16843008(V),N;Al	N;AY	V,N;q$-2139062144,N;K	N,$-2139062144;S	am;A	F,N;A	V,(P)(N*1);T$-4,M;T$4,F;D	4(I),V;K	M,$3;AN	aj;al:J	M,M;S	ao;Q	ap;am:A	I,V;Q	ao;an:AC	M;ao:A	V,N;U(P)(N*1),N;A	F,R;t	R10B,(P)(R*1);J	N,N;Z	ap;w	F;w	V;K	M,$1;S	an;ap:A	F,F;t$0,(P)(F*1);A	V,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),G
A	l0+8(FP),E
Q	ae

TEXT ·Fn22964(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;Q	a1;a0:A	H,I;a1:K	M,I;Z	a7;J	F,F;Z	a2;D	64(I),H;A(G)(H*1),H;K	H,F;S	a7;a2:A	I,40a;A	I,H;U(G)(H*1),P;J	P,P;Z	a3;K	P,$2;S	a6;a3:D	1(I),V;U(G)(V*1),N;AI$6,N;AH	a9;B	H,48a;A	V,44a;K	P,$2;S	a4;t$0,(G)(H*1);Q	a5;a4:D	4(I),P;A$0,(G)(P*1);a5:B E,(f);A I,8a;O ·gcasmFwdFn23214(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	ab;J	E,E;S	a8;B	F,E;A	40a,I;B E,(f);A I,8a;O ·gcasmFwdFn23215(SB)
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G;B	48a,F;t$3,(G)(F*1);A	44a,F;U(F)(G*1),H;q$241,H;t	SIB,(G)(F*1)
A	l1+12(FP),F
A	40a,I
A	l2+16(FP),M
Q	a7;a6:B E,(f);A I,8a;O ·gcasmFwdFn23215(SB)
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G
A	l1+12(FP),F
A	40a,I
A	l2+16(FP),M
a7:D	24(I),H;A(G)(H*1),H;J	H,H;S	a0;Q	aa;a8:B	32(F),F;A	44a,G;U(G)(F*1),I;q$241,I;t	BL,(F)(G*1)
A E,r0+24(FP)
c
a9:A$2835,E
A E,r0+24(FP)
c
aa:W	E,E
A E,r0+24(FP)
c
ab:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn23094(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),F;A	96(E),G;A	F,H;u	G,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a9;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,72a;B	32(E),G;T$-16,F;A	F,80(E);D	4(I),H;A(H)(G*1),H;T$8,H;A(H)(G*1),H;A	F,M;A	H,(G)(M*1);A$8449862,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn22877(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a2;A	E,76a;B	32(G),V
A	l0+8(FP),N
D	20(N),R;A$1,(V)(R*1);A	N,N;A(N)(V*1),I;A	E,F;B$-1,M;A$1,H;A$-1,P;B	G,E;B E,(f);A I,8a;A F,12a;B M,16a;A H,24a;A P,28a;O ·gcasmFwdFn22917(SB);C 32a,E
B	m+0(FP),E
K	40(E),$0;S	a2;A	76a,I;J	I,I;Z	a3;B	32(E),H;B	·_consts+1072(SB),M;A(H)(M*1),M;J	M,M;Z	a1;B	·_consts+1088(SB),M;r	M,H;C(H),H;B	64(E),M;j	M,H;AA	a8;B	56(E),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty6(SB),H;j	P,H;S	a7;B(G),F;n$-40;O	F;n$40
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),H;B	·_consts+1096(SB),M;u	E,(H)(M*1);B	·_consts+1104(SB),M;AC(H)(M*1);B	F,E;A	76a,I;a1:r	·_consts+1080(SB),H;C(H),H;B	64(E),M;j	M,H;AA	a6;B	56(E),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty4(SB),H;j	P,H;S	a5;B(G),F;n$-40;O	F;n$40
B	m+0(FP),F
K	40(F),$0;Z	a4;a2:
c
a3:B	E,F;a4:A	72a,E;A	E,80(F)
c
a5:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn23160(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	8(I),H;A(H)(G*1),M;K	F,M;AS	a8;T$4,I;A(I)(G*1),I;K	F,$2;AT	a0;D	36(I),P;U(G)(P*1),P;AI$2,P;AH	a7;a0:K	F,$1;S	a2;D	44(I),M;A(G)(M*1),M;J	M,M;AU	a1;T$40,I;w(G)(I*1);Q	a5;a1:A$5,E
A E,r0+16(FP)
c
a2:D-2(F),P;K	P,$1;AN	a4;K	M,$1;S	a5;T$44,I;A(G)(I*1),M;J	M,M;AU	a3;A$1,(G)(I*1);Q	a5;a3:A$5,E
A E,r0+16(FP)
c
a4:D	40(I),P;A(G)(P*1),P;K	P,$1;AU	a6;K	M,$1;S	a5;T$44,I;A$1,(G)(I*1);a5:A	F,(G)(H*1);Q	a8;a6:A$5,E
A E,r0+16(FP)
c
a7:A$8,E
A E,r0+16(FP)
c
a8:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn23283(SB),$80-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;D	16(I),P;s(P)(G*1),V;J$36,V;Z	a0;A	I,E;B(E)(G*1),E;Q	aa;a0:AI$3,V;AD	a7;A	I,E;l(G)(E*1),X0;l	·gcf64_c3dfffffffffffff(SB),X1;AG	X0,X1;AA	a1;B$-9223372036854775808,E;Q	aa;a1:l	·gcf64_43dfffffffffffff(SB),X1;AG	X1,X0;AA	a2;B$9223372036854775807,E;Q	aa;a2:AG	X0,X0;S	a3;JPC	a4;a3:W	E,E;Q	aa;a4:l	·gcf64_c3e0000000000000(SB),X1;AG	X0,X1;AH	a5;B$-9223372036854775808,E;Q	aa;a5:l	·gcf64_43e0000000000000(SB),X1;AG	X1,X0;AH	a6;B$9223372036854775807,E;Q	aa;a6:CVTTSD2SQ	X0,E;Q	aa;a7:J$18,V;S	a8;W	E,E;Q	aa;a8:D	8(I),N;A(G)(N*1),R;J	R,R;S	a9;W	E,E;Q	aa;a9:
B	E,m+0(FP)
A	I,l0+8(FP)
A	P,68a;A	80(E),F;A	F,60a;D-16(F),P;A	P,80(E);D-8(F),P;A	P,64a;B$0,(G)(P*1);A(N)(G*1),P;D	12(I),V;A(V)(G*1),M;D	18(I),V;U(G)(V*1),H;T$-8,F;A	P,I;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn23037(SB);C 24a,E
B	m+0(FP),G
B	32(G),P;A	64a,V;B(V)(P*1),V;A	60a,N;A	N,80(G);A	68a,G;s(G)(P*1),N
A	l0+8(FP),I
B	V,E;A	N,V;B	P,F;A	G,P;B	F,G;aa:A	I,F;B	E,(G)(F*1);q$62016,V;AY$4,V;AK	V,(G)(P*1)
c

TEXT ·Fn2346(SB),$64-36
L
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),M
C l3+28(FP),H
A	80(E),I;A	I,48a;D-256(I),G;A	G,52a;A	G,80(E);T$-224,I;W	F,F;A$224,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB)
B	m+0(FP),E
A	l0+8(FP),I
B	l1+16(FP),F
B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn2343(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G;A	48a,I;D-194(I),H;t$1,(G)(H*1);D-218(I),H;AK$257,(G)(H*1);D-196(I),H;t$1,(G)(H*1);D-222(I),H;t$1,(G)(H*1);A	52a,F;A	F,H;B$72340172838076673,P;B	P,(G)(H*1);D-248(I),H;B	P,(G)(H*1);D-240(I),H;B	P,(G)(H*1);D-232(I),H;B	P,(G)(H*1)
B	l1+16(FP),G
AI$5,G;AD	a0;T$-129,I;A$1,F;A$129,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB)
B	m+0(FP),E
A	52a,F;a0:
A	l0+8(FP),I
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn2344(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;Z	a2;a1:W	E,E
A E,r0+32(FP)
c
a2:A	48a,F;A	F,80(G);W	E,E
A E,r0+32(FP)
c

TEXT ·Fn23834(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;D	8(I),H;A(H)(G*1),H;D	16(H),M;r	G,M;Af(M),M;J	M,M;AF	a0;D	8(H),F;A(F)(G*1),F;Q	a1;a0:
A	I,l0+8(FP)
W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn23012(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a8;B	32(G),H
A	l0+8(FP),I
A	E,F;B	H,G
B	m+0(FP),E
a1:J	F,F;S	a2;AR	X1,X1;Q	a4;a2:D	32(F),H;U(G)(H*1),H;J	H,H;Z	a3;A	F,H;T$8,F;l(G)(F*1),X0;B	X0,F;r	F,F;l(G)(H*1),X1;B$-9007199254740992,H;j	H,F;AA	a4;AM	X0,X1;Q	a4;a3:T$16,F;B(G)(F*1),F;AR	X1,X1;Ah	F,X1;a4:A	I,F;A(G)(F*1),I;D	17(I),F;U(G)(F*1),F;J$144,F;S	a5;D	16(I),E;AK$1,(G)(E*1);Q	a6;a5:A	I,44a;l	X1,48a;B E,(f);A I,8a;O ·gcasmFwdFn22918(SB)
B	m+0(FP),F
K	40(F),$0;S	a8;B	32(F),G;A	44a,I;l	48a,X1;a6:AG	X1,X1;S	a7;JPS	a7;D	16(I),E;AK$8,(G)(E*1);A	I,E;l	X1,(G)(E*1);a7:
c
a8:
c

TEXT ·Fn23864(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,H;U(G)(H*1),H;K	H,$168;S	a0;D	7(F),H;U(H)(G*1),H;J$3,H;S	a0;D	24(I),H;A(H)(G*1),H;D	12(H),M;A(M)(G*1),M;D	44(F),P;A(P)(G*1),P;K	P,M;S	a0;A	I,I;A(G)(I*1),I;D	280(I),M;A(M)(G*1),M;J	M,M;Z	a0;T$44,F;A	M,P;A(P)(G*1),P;K	P,F;S	a3;D	280(I),F;Q	a1;a0:W	E,E
A E,r0+16(FP)
c
a1:D	12(M),I;A(I)(G*1),P;A	F,F;A	P,(G)(F*1);D	4(H),F;w(G)(F*1);A	H,F;A(G)(F*1),H;A	H,(G)(I*1);A	M,(G)(F*1);W	E,E
A E,r0+16(FP)
c
a2:A	I,M;a3:D	12(M),I;A(I)(G*1),I;J	I,I;Z	a0;A	I,P;A(P)(G*1),P;K	P,F;S	a2;J	H,H;Z	a0;D	12(M),F;A	I,M;Q	a1

TEXT ·Fn2399(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-32(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),I;B	·_consts+200(SB),P;A(P)(G*1),P;D-28(M),V;A	P,(G)(V*1);A	H,P;D-4(M),V;A	V,(G)(P*1);D-24(M),P;D-8(M),V;A	V,(G)(P*1);D-20(M),P;D-12(M),V;A	V,(G)(P*1);A$8696296,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;Z	a3;B	32(G),H;A	60a,P;D-4(P),V;A(H)(V*1),V;A(V)(H*1),V;T$-8,V;A	V,V;A(V)(H*1),I;J	I,I;S	a0;B	·_consts+208(SB),P;A(P)(H*1),I;B	G,E;A$9048492,F;W	M,M;B E,(f);A I,8a;A F,12a;B M,16a;O ·Fn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;Q	a3;a0:D-8(P),V;A(V)(H*1),F;T$-12,P;A(P)(H*1),M;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn2426(SB);B 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a2;a1:
c
a2:B	32(G),F
A	l1+12(FP),I
D	8(I),H;A$4,(F)(H*1);A	I,I;B	E,(F)(I*1);a3:A	60a,E;A	E,80(G)
c

TEXT ·Fn2410(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);J	I,I;Z	a7
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;B	·_consts+216(SB),G;T	I,G;A(G)(F*1),F;J	F,F;Z	a0;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn16556(SB)
B	m+0(FP),E
K	40(E),$0;S	a6
A	l0+8(FP),I
a0:B E,(f);A I,8a;O ·gcasmFwdFn2411(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),G;B	·_consts+224(SB),H
A	l0+8(FP),I
T	I,H;A(H)(G*1),H;J	H,H;Z	a1;B	·_consts+232(SB),M;T	I,M;U(M)(G*1),M;K	M,$1;S	a1;A	H,I;A$3,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11207(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),G
A	l0+8(FP),I
a1:A	I,H;A(H)(G*1),M;K	M,$-1;Z	a3;B	·_consts+256(SB),P;T	I,P;U(P)(G*1),P;K	P,$1;S	a2;B	H,40a;B	·_consts+264(SB),H;T	I,H;A(H)(G*1),F;A	M,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn2412(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),F;B	40a,G;A(G)(F*1),M;a2:A	M,I;B E,(f);A I,8a;O ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),I
a3:B	·_consts+240(SB),F;T	I,F;A(G)(F*1),F;J	F,F;Z	a4;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),G;B	·_consts+240(SB),F
A	l0+8(FP),I
T	I,F;A$0,(G)(F*1);a4:B	·_consts+248(SB),F;T	I,F;A(G)(F*1),F;J	F,F;Z	a5;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),F;B	·_consts+248(SB),G
A	l0+8(FP),I
T	I,G;A$0,(F)(G*1);a5:B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;Z	a7;a6:
c
a7:
c

TEXT ·Fn24148(SB),$88-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
A	80(E),X;A	96(E),d;A	X,g;u	d,X;K	X,$65536;AF	a0;O Hp5(SB);Q	ac;a0:B	32(E),X;D-32(g),d;A	d,80(E);A	I,d;A(d)(X*1),d;T$12,d;A(d)(X*1),I;D	100(I),g;B$0,(X)(g*1);J	F,F;S	a1;W	F,F;Q	a7;a1:
B	E,m+0(FP)
A	d,76a;D	76(I),G;A(X)(G*1),V;J	V,V;S	a3
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
A	I,64a;A	g,72a;A	G,68a;B E,(f);A I,8a;O ·gcasmFwdFn24023(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a5;B	32(F),X;J	E,E;Z	a2;A	76a,d;A	E,G;B	F,E;A	G,F;Q	a7;a2:B	F,E
A	l1+12(FP),F
A	68a,G;A	64a,I
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),P
A	76a,d;A	72a,g;a3:D	84(I),V;A(V)(X*1),V;J	V,V;Z	a4;D	8(V),N;r	X,N;C(N),N;B	64(E),R;A(X)(G*1),I;j	R,N;AA	ab;B	56(E),R;y$4,N;B(N)(R*1),X;B	8(N)(R*1),G;B	Ty10(SB),N;j	X,N;S	aa;B(G),N;A	P,V;A	M,P;A$8,M;A	F,R;A	H,F;A	R,H;n$-24;O	N;n$24
B	m+0(FP),N
K	40(N),$0;S	a5;B	32(N),X;A	76a,d;A	E,F;B	N,E;Q	a7;a4:D	104(I),V;T$80,I;A(I)(X*1),I;T$12,I;r	X,I;C(I),I;B	64(E),N;A(X)(G*1),G;A(X)(g*1),g;A(V)(X*1),X;j	N,I;AA	a9;B	56(E),V;y$4,I;B(I)(V*1),N;B	8(I)(V*1),I;B	Ty3(SB),d;j	N,d;S	a8;B(I),d;A	g,V;A	X,N;A	P,R;A	M,P;A$8,M;B	I,X;A	G,I;A	F,g;A	H,F;A	g,H;B	X,G;n$-24;O	d;n$24
B	m+0(FP),X
K	40(X),$0;Z	a6;a5:W	E,E
A E,r0+32(FP)
c
a6:B	32(X),F;A	76a,d;A	E,G;B	X,E;B	F,X;A	G,F;a7:A(X)(d*1),G;T$100,G;B$0,(X)(G*1);T$32,80(E);A	F,E
A E,r0+32(FP)
c
a8:B	N,E;B	d,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	X,E;B	N,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:Q	ac

TEXT ·Fn24327(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),V;A	80(E),P;A	P,56a;D-16(P),N;A	N,80(E);D-4(P),N;A	N,60a;A$0,(V)(N*1);J	F,F;Z	a0;D	1075(F),R;U(V)(R*1),R;AI$6,R;AD	a0;D	2064(F),R;A(R)(V*1),R;J	R,R;Z	a1;J	I,I;Z	a0;T$4,R;A(R)(V*1),R;J	R,R;AU	a2;a0:J	I,I;S	a3;W	F,F;Q	a7;a1:J	I,I;Z	a6;a2:A	I,R;A(R)(V*1),R;T$8,R;A(R)(V*1),R;J	R,R;AS	a3
A	I,l0+8(FP)
A	F,l1+12(FP)
A$9243814,M;W	H,H;A	I,G;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn24491(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),V
A	l1+12(FP),F
A	l0+8(FP),I
A	56a,P;A	60a,N;a3:A	I,R;A(V)(R*1),R;T$52,R;r	R,V;C(V),V;B	64(E),R;j	R,V;AA	a9;B	56(E),R;y$4,V;B(R)(V*1),X;B	8(R)(V*1),G;B	Ty11(SB),V;j	X,V;S	a8;B(G),V;T$-4,P;A$15,M;W	H,H;n$-24;O	V;n$24
B	m+0(FP),V
K	40(V),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:B	32(V),F;A	60a,G;A(G)(F*1),F;J	E,E;A$0,G;v	G,F;B	V,E;A	56a,P;Q	a7;a6:W	F,F;a7:A	P,80(E);A	F,E
A E,r0+16(FP)
c
a8:B	X,E;B	V,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);AE	E,E

TEXT ·Fn24423(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),M
B	32(E),G;A	80(E),H;D-16(H),P;A	P,80(E);D-12(H),P;D-8(H),V;B$0,(G)(V*1);A	P,P;A	I,(G)(P*1);A	I,N;A(N)(G*1),N;J	N,N;Z	a3;D-4(H),R;A(G)(R*1),X;J	X,X;Z	a0;A	X,X;A(X)(G*1),X;A	X,(G)(R*1);J	X,X;S	a5;a0:A(V)(G*1),X;D	16(I),d;A(G)(d*1),d;K	d,X;AA	a3;D(N)(X*4),N;Q	a2;a1:T$4,N;a2:A	N,g;A(G)(g*1),g;J	g,g;S	a4;w	X;K	d,X;S	a1;a3:W	X,X;Q	a5;a4:A	g,(G)(R*1);D	1(X),N;A	N,(G)(V*1);A	g,X;a5:J	X,X;Z	a6
B	E,m+0(FP)
A	F,l1+12(FP)
B	M,l2+16(FP)
B	G,72a;A	H,40a;A	V,44a;B	P,64a;B$-1,I;W	N,N;Q	a9;a6:W	F,F;a7:A	H,80(E);A	F,E
A E,r0+24(FP)
c
a8:A	g,X;a9:D	4(X),R;A(G)(R*1),R;A(R)(G*1),R;J	R,R;S	ah;aa:A(P)(G*1),R;A	R,X;A(X)(G*1),X;J	X,X;Z	ae;D-4(H),d;A(G)(d*1),g;J	g,g;Z	ab;A	g,g;A(g)(G*1),g;A	g,(G)(d*1);J	g,g;S	ag;ab:A(V)(G*1),g;T$16,R;A(G)(R*1),R;K	R,g;AA	ae;D(X)(g*4),X;Q	ad;ac:T$4,X;ad:A	X,E;A(G)(E*1),E;J	E,E;S	af;w	g;K	R,g;S	ac
B	m+0(FP),E
ae:W	g,g;Q	ag;af:A	E,(G)(d*1);D	1(g),R;A	R,(G)(V*1);A	E,g
B	m+0(FP),E
ag:J	g,g;S	a8;A	N,F;Q	a7;ah:D	4(R),X;A(X)(G*1),X;D	444(X),d;A(G)(d*1),d;J	d,d;S	al;D	440(X),d;U(G)(d*1),d;J$5,d;S	al;D	120(X),d;A	F,g;B(G)(g*1),g;A	d,d;Aw(G)(d*1),g;B$9223372036854774,d;j	d,g;AF	ai;B$9223372036854775807,g;Q	ak;ai:B$-9223372036854774,V;j	V,g;AS	aj;A	44a,V;B$-9223372036854775808,g;Q	ak;aj:A	R,28a;A	X,32a;B	g,56a;A	N,36a;B	I,48a;T$8,F;A(F)(G*1),E;D	128(X),F;u(G)(F*1),E;A$1000,I;A E,(f);A I,4a;O Hp273(SB);C 8a,E;B	56a,F;IMUL3Q	$1000,F,F;C	E,G;r	G,F;B	72a,G;B	48a,I;A	40a,H
B	l2+16(FP),M
B	64a,P;A	44a,V;A	36a,N;A	28a,R;A	32a,X;B$9223372036854774,d;B	F,g
A	l1+12(FP),F
ak:j	g,I;BG	AL;U	AL,E;j	M,g;SETLE	R9B;U	R9B,V;J	E,V;CMOVQNE	g,I;v	X,N
B	m+0(FP),E
A	44a,V;al:T$12,R;A(R)(G*1),R;J	R,R;S	ah;Q	aa

TEXT ·Fn24484(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;A	80(E),V;D-16(V),N;A	N,80(E);A	H,R;A$0,(G)(R*1);J	I,I;S	a0;A$2,F;Q	a7;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
A	V,72a;A	N,84a;B	R,88a;D	4(I),V;A(V)(G*1),V;D	8(I),N;A(N)(G*1),N;T$4,N;A(G)(N*1),G;A	G,76a;A	V,I;A	H,P;A	M,H;A	F,M;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn24312(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a5;A	76a,I;J	I,I;S	a1;A	72a,V;A	E,F;B	G,E;Q	a7;a1:B	32(G),P;D	1075(I),V;U(P)(V*1),V;AI$6,V;AH	a2;A	72a,V;A	E,F;B	G,E;Q	a7;a2:D	2064(I),V;A(V)(P*1),V;J	V,V;Z	a3;T$4,V;A(P)(V*1),V;J	V,V;AU	a3;A	72a,V;A	E,F;B	G,E;Q	a7;a3:
A	l0+8(FP),F
A	F,V;A(V)(P*1),V;T$8,V;A(V)(P*1),V;J	V,V;AU	a4;A	72a,V;A	E,F;B	G,E;Q	a7;a4:A	E,80a;B	88a,V;A(P)(V*1),V;A	72a,N;D-8(N),R;A	V,(P)(R*1);D-12(N),V;A	E,(P)(V*1);A	84a,H;A	H,V
A	l2+16(FP),N
A	N,(P)(V*1);B	G,E;A$8441209,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn24491(SB)
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:B	G,E;A	72a,V;A	80a,F;a7:A	V,80(E);A	F,E
A E,r0+24(FP)
c

TEXT ·Fn24494(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),G;D-16(G),N;B	32(E),R;A	N,80(E);J	I,I;Z	a5;D	1075(I),N;U(R)(N*1),N;AI$6,N;AD	a5;D	2064(I),N;A(N)(R*1),N;J	N,N;Z	a0;T$4,N;A(N)(R*1),N;J	N,N;AS	a5;B	·_consts+1112(SB),N;A(R)(N*1),N;J	N,N;AU	a1;Q	a5;a0:B	·_consts+1112(SB),N;A(R)(N*1),N;J	N,N;AS	a5;a1:D	80(I),N;B(R)(N*1),N;AQ	N,N;AF	a2;W	N,N;Q	a4;a2:D	8(I),N;A(N)(R*1),N;K	N,$15;AA	a3;A$9335841,N;Q	a4;a3:B	·_consts+1120(SB),X;D(X)(N*4),N;A	N,N;A(N)(R*1),N;a4:
B	E,m+0(FP)
A	G,68a;T$-4,G;A	M,(R)(G*1);W	H,H;A	F,P;A	M,V;A$27921240,F;A	N,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn24490(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;B	G,E;A	68a,G;a5:A	G,80(E)
c
a6:
c

TEXT ·Fn24544(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B l4+24(FP),P
AJ	AL,(E);J	M,M;Z	ac;B	32(E),V;D(M)(F*1),N;D-1(N),N;A	N,N;U(N)(V*1),N;K	N,$46;S	a0;K	M,$1;Z	ac;AC	M;a0:B	·_consts+1128(SB),N;r	N,V;C(V),V;B	64(E),N;j	N,V;AA	ah;B	56(E),N;y$4,V;B(V)(N*1),R;B	8(V)(N*1),G;B	Ty5(SB),V;j	R,V;S	ag
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,l3+20(FP)
B	P,l4+24(FP)
A	M,52a;B(G),H;D	32(M),F;A$1,I;n$-24;O	H;n$24
B	m+0(FP),H
B	32(H),M;K	40(H),$0;S	a2;J	E,E;Z	ad;A	E,56a;A	52a,G;J	G,G;Z	a1;B	M,64a;D	25(E),I;B	H,E
A	l1+12(FP),F
A	G,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	56a,E
B	m+0(FP),H
B	64a,M;a1:D	16(E),F
B	l4+24(FP),G
B	G,(M)(F*1);D	24(E),F;U(F)(M*1),G;q$254,G
A	l3+20(FP),P
AY	P,G;t	DL,(M)(F*1)
A	l0+8(FP),F
D	12(F),G;A(M)(G*1),P;K	P,$10000;S	a4;A	G,60a;A	F,F;A(F)(M*1),I;D	4(I),F;A(F)(M*1),F;A	F,48a;B	H,E;B E,(f);A I,8a;O ·gcasmFwdFn24677(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),H;r	·_consts+1136(SB),H;C(H),H;B	64(E),M;j	M,H;AA	af;B	56(E),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty4(SB),I;j	P,I;S	ae;B(G),F;A	48a,I;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:W	E,E
A E,r0+32(FP)
c
a3:B	32(F),M;A	56a,E
A	l0+8(FP),F
A	60a,G;a4:D	4(E),I;A	E,(M)(I*1);A	E,I;A	F,(M)(I*1);A(M)(G*1),I;J	I,I;S	a5;D	8(E),H;B$0,(M)(H*1);A	F,H;A	E,(M)(H*1);T$4,F;A	E,(M)(F*1);Q	ab;a5:D	4(F),H;A(M)(H*1),P;D	12(P),V;J	P,P;Z	a6;A	V,N;Q	a7;a6:A	V,N;A	F,V;a7:A	V,V;A(M)(V*1),V;D	8(E),R;A	P,(M)(R*1);D	12(E),R;A	V,(M)(R*1);J	P,P;Z	aa;A	N,F;A(F)(M*1),P;J	P,P;S	a8;A	E,(M)(H*1);Q	a9;a8:D	8(P),H;A	E,(M)(H*1);a9:A	E,(M)(F*1);Q	ab;aa:A	F,F;A(M)(F*1),H;T$8,H;A	E,(M)(H*1);A	E,(M)(F*1);ab:D	1(I),F;A	F,(M)(G*1);ac:W	E,E
A E,r0+32(FP)
c
ad:A$27,E
A E,r0+32(FP)
c
ae:B	P,E;B	Ty1(SB),F;O	Tsig(SB);af:O	Tbnd(SB);ag:B	R,E;B	V,I;B	Ty1(SB),F;O	Tsig(SB);ah:O	Tbnd(SB);AE	E,E

TEXT ·Fn24581(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;D	1724(I),H;U(H)(G*1),P;q$253,P;t	R8B,(G)(H*1);D	1740(I),H;U(H)(G*1),P;q$253,P;t	R8B,(G)(H*1);D	16(I),H;D	1604(I),P;A(P)(G*1),V;A(H)(G*1),H;A	H,64a;D	1600(I),N;J	V,V;Z	a0
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	N,60a;A	P,68a;A	N,H;A(H)(G*1),F;A	V,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn24582(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;S	a7;B	32(E),G
A	l1+12(FP),F
A	l0+8(FP),I
A	64a,H
A	l2+16(FP),M
A	68a,P;A	60a,N;a0:A(G)(P*1),V;J	V,V;Z	a1;A	N,V;A(G)(V*1),V;t$0,(G)(V*1);a1:A$0,(G)(P*1);J	F,F;S	a6;J	M,M;S	a6;D	441(H),P;U(P)(G*1),P;AI$0,P;AD	a2;W	F,F;Q	a6;a2:D	1072(I),P;U(P)(G*1),P;AI$0,P;AD	a3;W	F,F;Q	a6;a3:D	184(I),P;A(P)(G*1),P;D	136(I),V;D	176(I),N;A(N)(G*1),N;r(G)(V*1),N;j	P,N;AF	a4;W	F,F;Q	a6;a4:A$8654116,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn24486(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;A	64a,I;J	I,I;Z	a5;B E,(f);A I,8a;O ·gcasmFwdFn24323(SB);C 16a,E;J	E,E;S	a5
B	m+0(FP),F
B	32(F),F;A	64a,G;T$440,G;AY$4,(F)(G*1);a5:A$52,F;a6:A	F,E
A E,r0+24(FP)
c
a7:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn24676(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),E;D	4(M),G;A	F,(E)(G*1);A	M,F;A	I,(E)(F*1);D	12(I),F;A(E)(F*1),G;J	G,G;S	a0;D	8(M),H;B$0,(E)(H*1);A	I,H;A	M,(E)(H*1);T$4,I;A	M,(E)(I*1);Q	a6;a0:D	4(I),H;A(E)(H*1),P;D	12(P),V;J	P,P;Z	a1;A	V,N;Q	a2;a1:A	V,N;A	I,V;a2:A	V,V;A(E)(V*1),V;D	8(M),R;A	P,(E)(R*1);D	12(M),R;A	V,(E)(R*1);J	P,P;Z	a5;A	N,I;A(I)(E*1),P;J	P,P;S	a3;A	M,(E)(H*1);Q	a4;a3:D	8(P),H;A	M,(E)(H*1);a4:A	M,(E)(I*1);Q	a6;a5:A	I,I;A(E)(I*1),H;T$8,H;A	M,(E)(H*1);A	M,(E)(I*1);a6:w	G;A	G,(E)(F*1)
c

TEXT ·Fn24693(SB),$40-44
L
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),M
C l3+28(FP),H
C l4+32(FP),P
C l5+36(FP),V
AJ	AL,(E);J	I,I;Z	a3;B	32(E),N;D	28(I),R;A(R)(N*1),X;J	X,X;Z	a1;D	32(I),d;B	64(E),g;C	X,X;A(d)(N*1),N;j	g,X;AA	a5;B	56(E),d;y$4,X;B(d)(X*1),g;B	8(d)(X*1),G;B	Ty4(SB),X;j	g,X;S	a4
B	E,m+0(FP)
A	I,l0+8(FP)
B	F,l1+16(FP)
A	M,l2+24(FP)
A	H,l3+28(FP)
A	P,l4+32(FP)
A	V,l5+36(FP)
A	R,28a;B(G),F;A	N,I;O	F
B	m+0(FP),F
K	40(F),$0;S	a0;B	32(F),N
B	l1+16(FP),F
A	l0+8(FP),I
A	l3+28(FP),H
A	l2+24(FP),M
A	l4+32(FP),P
A	l5+36(FP),V
A	28a,R;Q	a1;a0:W	E,E
A E,r0+40(FP)
c
a1:D	24(I),G;B$0,(N)(G*1);D	16(I),X;B$0,(N)(X*1);D	100(I),X;A$0,(N)(X*1);D	92(I),X;B$0,(N)(X*1);D	64(I),X;B$0,(N)(X*1);D	36(I),d;A$0,(N)(d*1);D	8(I),d;A$0,(N)(d*1);D	360(I),g;A$1,(N)(g*1);D	72(I),g;A$0,(N)(g*1);D	12(I),g;q$-5,(N)(g*1);D	32(I),g;A	I,(N)(g*1);J	M,M;Z	a2;B	F,(N)(X*1);A	V,(N)(g*1);A	P,(N)(R*1);A	H,(N)(G*1);D	20(I),F;A	M,(N)(F*1);A$3,(N)(d*1);a2:W	E,E
A E,r0+40(FP)
c
a3:A$43,E
A E,r0+40(FP)
c
a4:B	g,E;B	X,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);AE	E,E

TEXT ·Fn24744(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),H;A	80(E),M;D-16(M),P;A	P,80(E);D	8(I),V;A(V)(H*1),N;K	F,N;Z	a7
B	E,m+0(FP)
A	M,52a;D	1075(I),R;U(H)(R*1),R;AI$6,R;AD	a4;D	2064(I),R;A(R)(H*1),R;J	R,R;Z	a0;T$4,R;A(R)(H*1),R;J	R,R;AS	a4;B	·_consts+1112(SB),R;A(H)(R*1),R;J	R,R;AU	a1;Q	a4;a0:B	·_consts+1112(SB),R;A(H)(R*1),R;J	R,R;AS	a4;a1:
A	F,l1+12(FP)
A	V,60a;A	N,56a;K	F,$15;AN	a2;B	·_consts+1120(SB),G;D(G)(F*4),G;A	G,G;A(G)(H*1),G;Q	a3;a2:A$9335841,G;a3:
A	I,l0+8(FP)
A	P,V;A	G,(H)(V*1);A$9158803,F;A	P,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·Fn24494(SB)
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),H
A	l1+12(FP),F
A	l0+8(FP),I
A	52a,M;A	60a,V;A	56a,N;a4:A	F,(H)(V*1);C	F,P;A	F,G;B	P,F;A$1,V;z	F,V;J$39927,V;S	a7;B	·_consts+1144(SB),P;D(P)(G*4),P;A	P,P;r	P,H;C(H),H;B	64(E),P;j	P,H;AA	a9;B	56(E),P;y$4,H;B(P)(H*1),V;B	8(P)(H*1),G;B	Ty9(SB),H;j	V,H;S	a8;B(G),H;A	N,F;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;Z	a6;a5:
c
a6:B	H,E;A	52a,M;a7:A	M,80(E)
c
a8:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);AE	E,E

TEXT ·Fn25177(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AT	a0;B	32(E),H;D-32(P),M;A	M,80(E);D	1(F),M;D	8(I),P;A(P)(H*1),P;K	P,M;Az	M,P;K	F,P;AD	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	P,32a;A	F,M;z$2,M;Q	a4;a0:O Hp5(SB);a1:AE	E,E;Q	a1;a2:T$32,80(E)
c
a3:T$4,M;A	V,F;a4:A	I,V;A(V)(H*1),N;D(N)(M*1),R;A	R,R;A(R)(H*1),R;J	R,R;Z	a6;D	4(I),X;A(X)(H*1),X;J	X,X;Z	a5;B	64(E),H;C	X,N;j	H,N;AA	a9;B	56(E),H;y$4,N;B(H)(N*1),X;B	8(H)(N*1),G;B	Ty9(SB),H;j	X,H;S	a8;B	V,40a;A	M,36a;A	F,28a;B(G),H;A	F,I;A	R,F;O	H
B	m+0(FP),E
K	40(E),$0;S	a7;B	32(E),H;B	40a,M;A(M)(H*1),N;A	28a,F
A	l0+8(FP),I
A	36a,M;A	32a,P;a5:D(N)(M*1),V;A	V,V;A$0,(H)(V*1);D	12(I),V;AC(H)(V*1);a6:D	1(F),V;K	P,V;S	a3;Q	a2;a7:
c
a8:B	X,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);AE	E,E

TEXT ·Fn25187(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;J	F,F;S	a0;D	2164(I),H;A(H)(G*1),H;Q	a1;a0:D	440(F),H;q$-65,(G)(H*1);D	2164(I),H;A(H)(G*1),H;AI$7,H;AD	a1;D	36(F),M;A(M)(G*1),M;T$25,M;U(M)(G*1),M;A	H,P;q$-129,P;J$16,M;v	H,P;A	P,H;a1:D	2164(I),M;q$-2049,H;A	H,(G)(M*1);D	1072(I),H;A(H)(G*1),H;A	H,M;AB$29,H;q$1,H;D	279(I),P;U(P)(G*1),V;q$254,V;AY	V,H;t	SIB,(G)(P*1);AI$29,M;AD	a2;D	2163(I),H;t$5,(G)(H*1);a2:
B	E,m+0(FP)
A	I,l0+8(FP)
D	120(I),G;A	I,F;A	G,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn24967(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;J	E,E;S	a3;B	32(G),F
A	l0+8(FP),G
D	1128(G),I;B$0,(F)(I*1);D	1240(G),I;B$0,(F)(I*1);D	1136(G),I;B$0,(F)(I*1);D	1232(G),I;B$0,(F)(I*1);D	1560(G),I;A$0,(F)(I*1);D	1584(G),I;B$0,(F)(I*1);D	1336(G),I;B$0,(F)(I*1);D	1592(G),I;B$0,(F)(I*1);T$1564,G;U(G)(F*1),I;q$249,I;t	BL,(F)(G*1);a3:
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn25304(SB),$56-12
L
B m+0(FP),E
B	32(E),F;B	·_consts+1152(SB),G;A(F)(G*1),G;K	G,$24609188;S	a2;B	·_consts+1160(SB),G;A(F)(G*1),G;J	G,G;Z	a2
B	E,m+0(FP)
A$9311892,I;B E,(f);A I,8a;O ·gcasmFwdFn24786(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a0;B	32(F),H;B	·_consts+1160(SB),M;A(H)(M*1),M;J	E,E;Z	a1;J	M,M;Z	a1;A	M,G;A$27921684,I;Q	a6;a0:W	E,E
A E,r0+8(FP)
c
a1:B	·_consts+1152(SB),P;A	M,(H)(P*1);B	·_consts+1136(SB),M;r	M,H;C(H),H;B	64(F),M;j	M,H;AA	a4;B	56(F),M;y$4,H;B(M)(H*1),P;B	8(M)(H*1),G;B	Ty4(SB),I;j	P,I;S	a3;B(G),H;A	E,I;B	F,E;n$-24;O	H;n$24
B	m+0(FP),F
K	40(F),$0;S	a0;B	32(F),F;a2:B	·_consts+1152(SB),G;A(F)(G*1),G;A(G)(F*1),E
A E,r0+8(FP)
c
a3:B	P,E;B	Ty1(SB),F;O	Tsig(SB);a4:O	Tbnd(SB);a5:A	M,I;A	P,M;a6:T$4,M;A(M)(H*1),M;J	M,M;S	a7;AY	E,M;J	M,M;AV	DIB;U	DIB,M;Q	a9;a7:A	E,P;U(P)(H*1),P;J	P,P;Z	a8;D	1(E),V;Q	ac;a8:A	M,P;U(P)(H*1),P;J	P,P;AV	R8B;U	R8B,M;a9:J	M,M;S	aa;D	4(I),M;A	M,P;A(P)(H*1),P;J	P,P;S	a5;A	G,M;Q	a1;aa:A	I,P;A(P)(H*1),M;Q	a1;ab:w	V;ac:B	·_consts+1168(SB),N;T	N,P;U(P)(H*1),P;A	M,R;U(R)(H*1),R;T	R,N;U(N)(H*1),N;K	N,P;S	ad;A	V,P;U(P)(H*1),P;w	M;J	P,P;S	ab;Q	a8;ad:W	M,M;Q	a9

TEXT ·Fn25369(SB),$112-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;A	80(E),H;A	H,80a;D-16(H),V;A	V,80(E);A	P,P;A(P)(G*1),P;J	P,P;Z	a0;K	I,$-1;Z	a0;D	16(P),V;A(G)(V*1),V;J	V,V;Z	a0;T$220,V;A(G)(V*1),V;K	V,I;S	a0;A$1,I;Q	a1;a0:W	I,I;a1:
B	E,m+0(FP)
A	P,88a;A	I,84a;D	16(P),H;A(G)(H*1),H;D(H)(I*4),M;D	200(M),M;A	M,M;B	M,96a;A(M)(G*1),G;A	G,76a;A	H,I;A$8746260,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a5;J	E,E;S	a2;A$-1,F;Q	a7;a2:B	32(G),V;D	68(E),N;A(N)(V*1),N;B	96a,R;A	N,(V)(R*1);A	80a,P;T$-4,P;B	G,E;A	88a,I;A	84a,F
A	l1+12(FP),M
A	l2+16(FP),H
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn24340(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),P;B	96a,V;A	76a,N;A	N,(P)(V*1);J	E,E;Z	a4;K	E,$81;S	a3;A$-6,F;Q	a7;a3:A$-1,F;Q	a7;a4:A	80a,V;T$-4,V;A	V,92a;A(V)(P*1),H;B	G,E;A	88a,I;A$3,F
A	l1+12(FP),M
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn24485(SB)
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:W	E,E
A E,r0+32(FP)
c
a6:B	32(G),F;A	92a,I;A(I)(F*1),F;a7:A	80a,I;A	I,80(G);A	F,E
A E,r0+32(FP)
c

TEXT ·Fn25375(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	G,60a;T$-16,G;D	16(I),H;r	32(E),H;A	G,80(E);A(H),I;A$8746260,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a8;A	E,68a;B	G,E
A	l0+8(FP),I
A$8398643,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn24524(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a8;A	68a,F;J	F,F;S	a0;A	60a,H;A$2,E;Q	a7;a0:J	E,E;S	a1;A	60a,H;A$2,E;Q	a7;a1:A	E,64a;Q	a3;a2:A	64a,E;a3:A	60a,H;AC	H
A	l0+8(FP),I
A	E,M;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn25364(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a8;B	32(G),P;A	68a,F;D	16(F),V;A(P)(V*1),V
A	l1+12(FP),N
A	N,R;r	P,R;A	60a,H;D-1(H),X;J	V,V;AV(R);U(P)(X*1),R;J	E,E;S	a4;J	V,V;Z	a4;AI$0,R;AD	a2;a4:AI$0,R;AD	a5;D	52(F),I;A(I)(P*1),I;T$360,I;A(I)(P*1),I;q$3,I;Q	a6;a5:W	I,I;a6:T$44,F;A	I,(P)(F*1);a7:A	H,80(G)
A E,r0+16(FP)
c
a8:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn25492(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);J	F,F;Z	am;B	32(E),G;D	1624(I),H;U(H)(G*1),H;AI$0,H;AD	a0;A$-530,F;Q	al;a0:D	492(I),M;A(M)(G*1),M;K	M,$15;S	a1;A$-530,F;Q	al;a1:AI$1,H;AH	a4;D	24(I),M;A(M)(G*1),M;D	1452(I),P;A(P)(G*1),P;K	P,M;S	ak;D	1623(I),M;U(M)(G*1),M;A	H,P;q$8,H;AY	H,M;J	M,M;S	a2;D	56(I),H;A(G)(H*1),H;J	H,H;S	a3;a2:J$12,P;Z	ak;AI$1,P;Q	a4;a3:D	1548(I),H;A(G)(H*1),H;D	1432(I),M;A(G)(M*1),M;K	M,H;AH	ak;AI$2,P;AD	ak;AI$1,P;a4:AD	a5;W	I,I;Q	aj;a5:D	328(I),H;A(H)(G*1),H;J	H,H;Z	a6;A$1,I;Q	aj;a6:D	32(I),H;A(H)(G*1),H;J	H,H;Z	a7;A$1,I;Q	aj;a7:D	44(I),H;A(H)(G*1),H;J	H,H;Z	a8;A$1,I;Q	aj;a8:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
T$72,I;B E,(f);A I,8a;O ·gcasmFwdFn25468(SB);C 16a,E;J	E,E;S	a9
B	m+0(FP),F
B	32(F),F;Q	ag;a9:
A	l0+8(FP),I
T$104,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn25468(SB);C 16a,E;J	E,E;S	aa
B	m+0(FP),G
B	32(G),F;Q	ag;aa:
A	l0+8(FP),I
T$136,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn25468(SB);C 16a,E;J	E,E;S	ab
B	m+0(FP),G
B	32(G),F;Q	ag;ab:
A	l0+8(FP),I
T$168,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn25468(SB);C 16a,E;J	E,E;S	ac
B	m+0(FP),G
B	32(G),F;Q	ag;ac:
A	l0+8(FP),I
T$200,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn25468(SB);C 16a,E;J	E,E;S	ad
B	m+0(FP),G
B	32(G),F;Q	ag;ad:
A	l0+8(FP),I
T$232,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn25468(SB);C 16a,E;J	E,E;S	ae
B	m+0(FP),G
B	32(G),F;Q	ag;ae:
A	l0+8(FP),I
T$264,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn25468(SB);C 16a,E;J	E,E;S	af
B	m+0(FP),G
B	32(G),F;Q	ag;af:
A	l0+8(FP),I
T$296,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn25468(SB);C 16a,E
B	m+0(FP),F
B	32(F),F;J	E,E;Z	ag
A	l0+8(FP),G
Q	ah;ag:
A	l0+8(FP),G
D	1516(G),I;A(I)(F*1),I;J	I,I;AS	ah;A$1,I;B	F,G
A	l1+12(FP),F
Q	aj;ah:D	56(G),I;A(F)(I*1),I;J	I,I;S	ai;W	I,I;B	F,G
A	l1+12(FP),F
Q	aj;ai:D	1548(G),I;A(F)(I*1),I;D	1432(G),H;A(F)(H*1),H;K	H,I;BF	BL;U	BL,I;B	F,G
A	l1+12(FP),F
aj:J	I,I;S	ak;A$-530,F;Q	al;ak:T$93,F;U(F)(G*1),F;z$30,F;Au$31,F;q$-512,F;al:A	F,E
A E,r0+16(FP)
c
am:A$-510,E
A E,r0+16(FP)
c

TEXT ·Fn25516(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AJ	AL,(E);J	F,F;Z	a2;B	32(E),G;D	1604(I),X;U(X)(G*1),X;AI$0,X;AD	a1
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
D	1528(I),X;A(X)(G*1),H;D	1625(I),X;U(X)(G*1),P;D	1532(I),X;A(X)(G*1),R;D	1524(I),F;D	1520(I),G;W	V,V;A	M,N;A	G,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;A R,36a;O ·gcasmFwdFn25517(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;S	a3;K	E,$-900;AT	a4;B	32(G),X
A	l0+8(FP),I
D	24(I),d;A(d)(X*1),d;J	d,d;Z	a0;D	4(I),d;A(d)(X*1),d;D	16(I),g;B(X)(g*1),g;D	28(I),E;A(E)(X*1),E;D-64(E),F;Al	F;B	G,H
A	l1+12(FP),G
C	G,G;Ay	G,g;B	g,M;Aj$33,g;Ay	g,M;B$-49064778989728563,g;Ag	M,g;B	g,M;Aj$33,g;Ay	g,M;B$-4265267296055464877,g;Ag	M,g;B	g,M;Aj$33,g;Ay	g,M;A	F,F;Aj	F,M;D(d)(M*4),g;A	g,g;A(g)(X*1),g;J	g,g;Z	a5;A	I,g;A(g)(X*1),g;A$1,F;Q	aa;a0:B	G,H;Q	a5;a1:A$-519,E
A E,r0+24(FP)
c
a2:A$-501,E
A E,r0+24(FP)
c
a3:W	E,E
A E,r0+24(FP)
c
a4:
A E,r0+24(FP)
c
a5:W	E,E;a6:J	E,E;Z	a8;D	92(E),G;U(G)(X*1),G;AI$1,G;AD	a7;W	E,E;Q	a4;a7:D	72(E),G;A(G)(X*1),G;D	95(E),d;U(d)(X*1),P;D	56(E),d;A(d)(X*1),V;D	76(E),d;A(d)(X*1),R;D	68(E),F;D	64(E),M;B	H,E;A	G,H
A	l2+16(FP),N
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;A R,36a;O ·gcasmFwdFn25517(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;S	a3;K	E,$-901;A$0,F;BH	E,F;A	F,E;Q	a4;a8:W	E,E
A E,r0+24(FP)
c
a9:A	G,M;A	V,F;B	N,G;aa:D(g)(M*8),P;A	P,P;B(X)(P*1),P;j	P,G;Z	ab;w	F;w	M;C	E,P;A	F,V;B	P,F;B	G,N;A$-1,G;z	F,G;C	G,G;NOTQ	G;q	M,G;D(d)(G*4),F;A	F,F;A(F)(X*1),F;K	F,V;AD	a9;Q	a5;ab:D	8(I),G;A(G)(X*1),G;D(G)(M*4),G;A	G,G;A(G)(X*1),E;Q	a6

TEXT ·Fn25571(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	88(I),H;A(G)(H*1),M;A	M,P;q$32896,M;K	M,$128;S	a1;A	P,M;q$11,P;K	P,$1;Z	a0;A$-1,E;Q	aa;a0:D	8(I),P;B$-1,(G)(P*1);Q	a8;a1:A	P,M;q$14,P;K	P,$14;Z	a2;A$-1,E;Q	aa;a2:J$17,M;S	a3;A$-1,E;Q	aa;a3:AI$15,M;AD	a5;A	M,P;q$129,M;K	M,$129;Z	a4;A$-1,E;Q	aa;a4:D	8(I),M;B$-1,(G)(M*1);Q	a6;a5:A	M,P;a6:A	P,M;q$10240,P;K	P,$8192;S	a8;A	M,P;q$4608,M;K	M,$4608;Z	a7;A$-1,E;Q	aa;a7:A	P,M;a8:T$8,F;U(G)(F*1),F;K	F,$5;Z	a9;W	E,E;Q	aa;a9:D	8(I),F;B$-1,(G)(F*1);q$1920,M;A	M,(G)(H*1);W	E,E;aa:
A E,r0+16(FP)
c

TEXT ·Fn25803(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
D	440(I),G;r	32(E),G;U(G),G;D-1(F),I;K	G,$8;S	a5;K	I,$253;AN	a4;A	F,F;AR	X0,X0;Ah	F,X0;l	·gcf64_406fe00000000000(SB),X2;Ak	X2,X0;AR	X1,X1;Ar	M,X1;l	·gcf64_3ee4f8b588e368f1(SB),X2;AO	X2,X1;B E,(f);l X0,8a;l X1,16a;O ·gcasmFwdFn37887(SB);l 24a,X0;l	·gcf64_406fe00000000000(SB),X2;AO	X2,X0;l	·gcf64_3fe0000000000000(SB),X2;AM	X2,X0;U	Sse41(SB),F;J	F,F;Z	a0;ROUNDSD$1,X0,X0;Q	a1;a0:l X0,(f);O ·gcasmMathFloor(SB);l 8a,X0;a1:AR	X1,X1;AG	X1,X0;AA	a3;l	·gcf64_41f0000000000000(SB),X1;AG	X1,X0;AH	a2;A$-1,F;Q	a4;a2:CVTTSD2SQ	X0,F;Q	a4;a3:W	F,F;a4:U	CL,F;Q	aa;a5:K	I,$65533;AN	aa;A	F,F;AR	X0,X0;Ah	F,X0;l	·gcf64_40efffe000000000(SB),X2;Ak	X2,X0;AR	X1,X1;Ar	M,X1;l	·gcf64_3ee4f8b588e368f1(SB),X2;AO	X2,X1;B E,(f);l X0,8a;l X1,16a;O ·gcasmFwdFn37887(SB);l 24a,X0;l	·gcf64_40efffe000000000(SB),X2;AO	X2,X0;l	·gcf64_3fe0000000000000(SB),X2;AM	X2,X0;U	Sse41(SB),F;J	F,F;Z	a6;ROUNDSD$1,X0,X0;Q	a7;a6:l X0,(f);O ·gcasmMathFloor(SB);l 8a,X0;a7:AR	X1,X1;AG	X1,X0;AA	a9;l	·gcf64_41f0000000000000(SB),X1;AG	X1,X0;AH	a8;A$-1,F;Q	aa;a8:CVTTSD2SQ	X0,F;Q	aa;a9:W	F,F;aa:s	F,E
A E,r0+24(FP)
c

TEXT ·Fn25881(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),G;A	G,60a;D-16(G),H;A	H,80(E);J	I,I;Z	a2;D-1(G),F;A	F,68a;A$1,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25836(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;B	32(E),G
A	l0+8(FP),I
D	220(I),H;D	391(I),P;U(P)(G*1),P;A(H)(G*1),H;AI$5,P;AD	a0;q$768,H;K	H,$768;Ac	SIB;U	SIB,H;Q	a1;a0:AI$11,H;SETCC	R8B;U	R8B,H;a1:J	H,H;Z	a2;D	416(I),H;A	H,64a;A(H)(G*1),I;A	68a,F;A$1,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn14991(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;A	64a,P;A	E,(H)(P*1);B	G,E
A	l0+8(FP),I
a2:W	F,F;A	F,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn25846(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;Z	a3;A	60a,M;W	E,E;Q	a9;a3:B	32(G),H;A	60a,M;D-1(M),P;U(P)(H*1),P;K	P,$4;AD	a6
A	l0+8(FP),F
J	F,F;Z	a4
A	l1+12(FP),I
J	I,I;Z	a4;D	272(I),V;A	P,(H)(V*1);T$8,I;AY$2048,(H)(I*1);a4:D	356(F),I;U(I)(H*1),I;AI$7,I;AD	a5;D	536(F),I;A(H)(I*1),I;J	I,I;Z	a5;A$3,E;Q	a9;a5:T$536,F;A$45455,(H)(F*1);A$3,E;Q	a9;a6:B	G,E
A	l0+8(FP),I
A$9018971,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn25816(SB)
B	m+0(FP),G
K	40(G),$0;Z	a8;a7:W	E,E
A E,r0+24(FP)
c
a8:A	60a,M;W	E,E;a9:A	M,80(G)
A E,r0+24(FP)
c

TEXT ·Fn26029(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;D	8(I),H;A(H)(G*1),M;D	12(I),P;A(G)(P*1),V;K	V,M;S	a6;D	4(I),V;A(V)(G*1),V;Aq	M,V;AY	V,M;J	M,M;AF	a0;W	I,I;Q	a7;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,60a;A	P,56a;A	V,52a;A	I,N;B	N,64a;D(V)(V*1),R;A(N)(G*1),F;A	F,48a;J	R,R;S	a1;W	M,M;Q	a2;a1:A	R,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	48a,F
A	l0+8(FP),I
A	60a,H;A	56a,P;A	52a,V;B	64a,N;A	E,M
B	m+0(FP),E
a2:J	M,M;S	a3;W	I,I;Q	a7;a3:B	G,72a;A	M,(G)(N*1);J	V,V;Z	a4;D(M)(V*1),I;W	F,F;A	V,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	52a,M;J	M,M
B	m+0(FP),E
A	48a,F;B	72a,G
A	l0+8(FP),I
A	60a,H;A	56a,P;A	M,V;B	64a,N;a4:Z	a5;A(G)(N*1),I;A	V,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB)
B	m+0(FP),E
A	48a,F;B	72a,G;A	56a,P;a5:A(G)(P*1),H;T	H,H;A	H,(G)(P*1);A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;A	60a,F;A(F)(G*1),M
A	l0+8(FP),I
A	F,H;a6:D	1(M),F;A	F,(G)(H*1);A	I,F;T$4,I;A(G)(I*1),I;Aq	M,I;T(G)(F*1),I;a7:A	I,E
A E,r0+16(FP)
c

TEXT ·Fn26034(SB),$240-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;B	G,208a;A	I,H;B	H,200a;AW(H)(G*1),P;B	P,224a;C(P),E;B	E,V;BA$63,V;B	E,N;Ay	V,N;D	4(I),R;A	R,60a;A(R)(G*1),X;Aw	V,N;C	X,V;B	V,80a;J	X,X;Z	a3;A	X,44a;B	E,192a;B	V,d;BA$63,V;B	d,g;Ay	V,d;Aw	V,d;Q	a1;a0:B	I,E;B	d,N;B	G,d;B	V,G;a1:AQ	d,d;S	a2;B	d,128a;B	N,168a;O Hp111(SB);B	128a,E;AQ	E,E;B	192a,E
A	l1+12(FP),F
B	208a,G;B	200a,H
A	l2+16(FP),M
B	224a,P;B	168a,N;A	60a,R;A	44a,X;B	128a,d;B	80a,g;a2:Z	aq;B	E,I;B	N,E;B	G,V;W	G,G;DIVQ	d;AQ	G,G;S	a0;B	I,E;B	V,G;B	g,V;B	d,N;a3:j	N,$2;AH	a4;B	N,120a;B	N,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;B	200a,F;B	208a,G;A	E,(G)(F*1);B	80a,E;B	120a,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;A	60a,F;B	208a,G;A	E,(G)(F*1)
A	l1+12(FP),F
B	200a,H
A	l2+16(FP),M
B	224a,P;A	60a,R;B	E,X;a4:A	F,V;B	V,184a;A(G)(V*1),N;T$4,F;A	F,56a;A(F)(G*1),d;C	N,g;B	g,72a;B	g,E;BA$63,g;Ay	g,E;AW(V)(G*1),I;B	I,216a;Aw	g,E;C	d,g;J	d,d;Z	a8;A	N,48a;A	d,40a;B	g,64a;A	X,52a;BA$63,g;B	64a,F;Ay	g,F;Aw	g,F;Q	a6;a5:B	F,E;B	G,F;B	g,G;a6:AQ	F,F;S	a7;B	F,112a;B	E,160a;O Hp111(SB);B	112a,E;AQ	E,E;B	160a,E;B	112a,F;B	208a,G;B	216a,I;B	200a,H
A	l2+16(FP),M
B	224a,P;B	184a,V;A	48a,N;A	60a,R;A	52a,X;A	40a,d;a7:Z	ap;B	G,g;W	G,G;DIVQ	F;AQ	G,G;S	a5;B	g,G;B	64a,g;B	F,E;A	56a,F;a8:j	E,$2;AH	a9;B	E,104a;B	E,I;B	g,E;B E,(f);B I,8a;O Hp294(SB);B 16a,E;B	E,144a;A	56a,F;B	208a,G;A	E,(G)(F*1);B	72a,E;B	104a,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;B	184a,F;B	208a,G;A	E,(G)(F*1);A	60a,H;A(H)(G*1),X;B	216a,I
A	l2+16(FP),M
B	224a,P;B	F,V;A	H,R;B	144a,d;B	E,N;A	56a,F;B	200a,H;a9:K	d,X;S	aa;A$1,H;Q	af;aa:C(P),g;C	d,d;Ag	d,g;A$2147483648,F;AW(F)(g*1),E;A$4294967295,M;j	M,E;AD	ab;W	H,H;Q	ae;ab:C	X,X;Ag	X,d;AW(d)(F*1),E;j	M,E;AD	ac;W	H,H;Q	ae;ac:C	N,N;Ag	X,N;AW(N)(F*1),X;j	M,X;AH	ad;A	g,(G)(H*1);A	d,(G)(R*1);A	N,(G)(V*1);A	56a,H;A	d,(G)(H*1);ad:SETCC	SIB;U	SIB,H;ae:
A	l2+16(FP),M
af:J	H,H;Z	ah;C(I),F;C(P),H;r	H,F;A$2147483648,H;r	F,H;A$4294967295,P;j	P,H;AH	ag;B	F,136a;A	M,H;B	H,200a;A	F,(G)(H*1);A(R)(G*1),P;T$4,M;A	M,60a;A	P,(G)(M*1);B	F,V;BA$63,F;B	V,N;Ay	F,V;Aw	F,V;C	P,E;J	P,P;Z	aj;B	E,176a;B	E,F;BA$63,E;B	F,P;Ay	E,F;Aw	E,F;Q	am;ag:W	E,E;Q	ai;ah:W	E,E;ai:
A E,r0+24(FP)
c
aj:j	V,$2;AH	ak;B	V,88a;B	V,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;A	60a,F;B	208a,G;A	E,(G)(F*1);B	136a,E;B	88a,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;B	200a,F;B	208a,G;A	E,(G)(F*1);ak:A$1,E;Q	ai;al:B	F,V;B	G,F;B	I,G;am:AQ	F,F;S	an;B	F,96a;B	V,152a;O Hp111(SB);B	96a,E;AQ	E,E;B	E,F;B	208a,G;B	200a,H;A	60a,M;B	176a,P;B	152a,V;B	136a,N;an:Z	ao;B	V,E;B	G,I;W	G,G;DIVQ	F;AQ	G,G;S	al;B	P,E;B	I,G;B	F,V;Q	aj;ao:O	Tdiv(SB);ap:O	Tdiv(SB);aq:O	Tdiv(SB);AE	E,E

TEXT ·Fn26035(SB),$240-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;B	G,208a;A	I,H;B	H,200a;AW(H)(G*1),P;B	P,224a;C(P),E;B	E,V;BA$63,V;B	E,N;Ay	V,N;D	4(I),R;A	R,60a;A(R)(G*1),X;Aw	V,N;C	X,V;B	V,80a;J	X,X;Z	a3;A	X,44a;B	E,192a;B	V,d;BA$63,V;B	d,g;Ay	V,d;Aw	V,d;Q	a1;a0:B	I,E;B	d,N;B	G,d;B	V,G;a1:AQ	d,d;S	a2;B	d,128a;B	N,168a;O Hp111(SB);B	128a,E;AQ	E,E;B	192a,E
A	l1+12(FP),F
B	208a,G;B	200a,H
A	l2+16(FP),M
B	224a,P;B	168a,N;A	60a,R;A	44a,X;B	128a,d;B	80a,g;a2:Z	aq;B	E,I;B	N,E;B	G,V;W	G,G;DIVQ	d;AQ	G,G;S	a0;B	I,E;B	V,G;B	g,V;B	d,N;a3:j	N,$2;AH	a4;B	N,120a;B	N,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;B	200a,F;B	208a,G;A	E,(G)(F*1);B	80a,E;B	120a,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;A	60a,F;B	208a,G;A	E,(G)(F*1)
A	l1+12(FP),F
B	200a,H
A	l2+16(FP),M
B	224a,P;A	60a,R;B	E,X;a4:A	F,V;B	V,184a;A(G)(V*1),N;T$4,F;A	F,56a;A(F)(G*1),d;C	N,g;B	g,72a;B	g,E;BA$63,g;Ay	g,E;AW(V)(G*1),I;B	I,216a;Aw	g,E;C	d,g;J	d,d;Z	a8;A	N,48a;A	d,40a;B	g,64a;A	X,52a;BA$63,g;B	64a,F;Ay	g,F;Aw	g,F;Q	a6;a5:B	F,E;B	G,F;B	g,G;a6:AQ	F,F;S	a7;B	F,112a;B	E,160a;O Hp111(SB);B	112a,E;AQ	E,E;B	160a,E;B	112a,F;B	208a,G;B	216a,I;B	200a,H
A	l2+16(FP),M
B	224a,P;B	184a,V;A	48a,N;A	60a,R;A	52a,X;A	40a,d;a7:Z	ap;B	G,g;W	G,G;DIVQ	F;AQ	G,G;S	a5;B	g,G;B	64a,g;B	F,E;A	56a,F;a8:j	E,$2;AH	a9;B	E,104a;B	E,I;B	g,E;B E,(f);B I,8a;O Hp294(SB);B 16a,E;B	E,144a;A	56a,F;B	208a,G;A	E,(G)(F*1);B	72a,E;B	104a,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;B	184a,F;B	208a,G;A	E,(G)(F*1);A	60a,H;A(H)(G*1),X;B	216a,I
A	l2+16(FP),M
B	224a,P;B	F,V;A	H,R;B	144a,d;B	E,N;A	56a,F;B	200a,H;a9:K	d,X;S	aa;A$1,H;Q	af;aa:C(P),g;C	d,d;Ag	d,g;A$2147483648,F;AW(F)(g*1),E;A$4294967295,M;j	M,E;AD	ab;W	H,H;Q	ae;ab:C	X,X;Ag	X,d;AW(d)(F*1),E;j	M,E;AD	ac;W	H,H;Q	ae;ac:C	N,N;Ag	X,N;AW(N)(F*1),X;j	M,X;AH	ad;A	g,(G)(H*1);A	d,(G)(R*1);A	N,(G)(V*1);A	56a,H;A	d,(G)(H*1);ad:SETCC	SIB;U	SIB,H;ae:
A	l2+16(FP),M
af:J	H,H;Z	ah;C(P),F;C(I),H;Aw	H,F;A$2147483648,H;r	F,H;A$4294967295,P;j	P,H;AH	ag;B	F,136a;A	M,H;B	H,200a;A	F,(G)(H*1);A(R)(G*1),P;T$4,M;A	M,60a;A	P,(G)(M*1);B	F,V;BA$63,F;B	V,N;Ay	F,V;Aw	F,V;C	P,E;J	P,P;Z	aj;B	E,176a;B	E,F;BA$63,E;B	F,P;Ay	E,F;Aw	E,F;Q	am;ag:W	E,E;Q	ai;ah:W	E,E;ai:
A E,r0+24(FP)
c
aj:j	V,$2;AH	ak;B	V,88a;B	V,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;A	60a,F;B	208a,G;A	E,(G)(F*1);B	136a,E;B	88a,I;B E,(f);B I,8a;O Hp294(SB);B 16a,E;B	200a,F;B	208a,G;A	E,(G)(F*1);ak:A$1,E;Q	ai;al:B	F,V;B	G,F;B	I,G;am:AQ	F,F;S	an;B	F,96a;B	V,152a;O Hp111(SB);B	96a,E;AQ	E,E;B	E,F;B	208a,G;B	200a,H;A	60a,M;B	176a,P;B	152a,V;B	136a,N;an:Z	ao;B	V,E;B	G,I;W	G,G;DIVQ	F;AQ	G,G;S	al;B	P,E;B	I,G;B	F,V;Q	aj;ao:O	Tdiv(SB);ap:O	Tdiv(SB);aq:O	Tdiv(SB);AE	E,E

TEXT ·Fn26047(SB),$136-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;A	80(E),V;A	V,100a;D-16(V),N;A	N,80(E);D	82(M),N;s(N)(G*1),R;J	R,R;S	a0;D	84(M),R;s(R)(G*1),R;J	R,R;Z	at;a0:
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
A	N,116a;J	P,P;Z	a1;D	16(P),R;D	20(P),X;B$0,(G)(X*1);A	R,R;D	28(P),X;A	X,(G)(R*1);a1:
A	I,l0+8(FP)
T$-4,V;A$8816850,F;W	M,M;A$-1,H;A	M,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn26018(SB);C 32a,E;J	E,E;S	a2
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),H
D	8(H),P;A	P,112a;A	116a,V;s(V)(G*1),V;A	V,108a;A(G)(P*1),N;A$16,F;Q	a4;a2:A	100a,F
B	m+0(FP),G
A	F,80(G)
A E,r0+32(FP)
c
a3:A	V,N;A	I,F;A	g,V;a4:D	4(H),R;A	R,116a;A(G)(R*1),X;J	N,N;S	a6;K	X,$-1;Z	aa;A	H,N;A(G)(N*1),I;D	4(I),d;A(G)(d*1),d;K	d,X;AN	a5;D	1(X),d;q$1048575,d;D-1048576(d),g;Al	g;J	d,d;A$0,d;v	g,d;A	d,g;NOTL	d;K	X,d;AD	a9;B	N,120a;A	F,84a;D(X)(g*1),F;D	1(F),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn25954(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	a8;A	116a,P;A(H)(P*1),X;B	120a,V;A(V)(H*1),I;B	G,E;A	84a,F;A	112a,P;A	108a,V;A	116a,R;B	H,G
A	l0+8(FP),H
a5:A	I,d;T(G)(d*1),X;A	X,d;t$0,(G)(d*1);A(G)(R*1),X;w	X;A	X,(G)(R*1);A(G)(P*1),N;a6:D-8(N),d;Al	d;A	H,g;K	F,d;As	F,d;D(d)(N*1),I;A	I,(G)(P*1);A(G)(g*1),g;T(G)(g*1),X;AC	X;u	d,F;C	d,g;A	F,I;B	g,F;A	R,M;A$-1,R;z	F,R;C	R,R;NOTQ	R;C	I,F;A	V,g;AB	F,V;q	R,V;D(N)(d*1),N;D-8(N),N;Al	N;C	N,F;z	F,V;C	V,V;A	X,N;U(G)(N*1),R;C	R,R;ORQ	V,R;t	R11B,(G)(N*1);A(G)(P*1),V;K	V,$8;S	a7;A$0,(G)(P*1);W	V,V;a7:J	I,I;S	a3;Q	ab;a8:A	112a,P;A	116a,R;A	E,F;B	H,G
B	m+0(FP),E
A	l0+8(FP),H
Q	ac;a9:A$26,F;Q	ac;aa:A$26,F;Q	ac;ab:A	M,R;W	F,F;ac:J	F,F;S	ad
A	l2+16(FP),V
T$84,V;s(G)(V*1),V;A	V,108a;A(G)(P*1),N;A$16,F;Q	af;ad:A	F,E;Q	a2;ae:A	g,V;A	H,N;A	I,F;A	M,H;af:A(G)(R*1),X;J	N,N;S	ah;K	X,$-1;Z	al;A	H,N;A(G)(N*1),I;D	4(I),d;A(G)(d*1),d;K	d,X;AN	ag;D	1(X),d;q$1048575,d;D-1048576(d),g;Al	g;J	d,d;A$0,d;v	g,d;A	d,g;NOTL	d;K	X,d;AD	ak;B	N,120a;A	F,80a;D(X)(g*1),F;D	1(F),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn25954(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	aj;A	116a,P;A(H)(P*1),X;B	120a,V;A(V)(H*1),I;B	G,E;A	80a,F;A	112a,P;A	108a,V;A	116a,R;B	H,G
A	l0+8(FP),H
ag:A	I,d;T(G)(d*1),X;A	X,d;t$0,(G)(d*1);A(G)(R*1),X;w	X;A	X,(G)(R*1);A(G)(P*1),N;ah:D-8(N),d;Al	d;A	H,g;K	F,d;As	F,d;D(d)(N*1),I;A	I,(G)(P*1);A(G)(g*1),g;T(G)(g*1),X;AC	X;u	d,F;C	d,g;A	F,I;B	g,F;A	H,M;A$-1,H;z	F,H;C	H,H;NOTQ	H;C	I,F;A	V,g;AB	F,V;q	H,V;D(N)(d*1),H;D-8(H),H;Al	H;C	H,F;z	F,V;C	V,H;A	X,V;U(G)(V*1),N;C	N,N;ORQ	H,N;t	R10B,(G)(V*1);A(G)(P*1),H;K	H,$8;S	ai;A$0,(G)(P*1);W	H,H;ai:J	I,I;S	ae;Q	am;aj:A	116a,R;A	E,F;B	H,G
B	m+0(FP),E
A	l0+8(FP),H
Q	an;ak:A$26,F;Q	an;al:A$26,F;Q	an;am:A	M,H;W	F,F;an:J	F,F;S	aq;A	100a,P;D-4(P),V;A(G)(V*1),V;A(G)(R*1),I;u	V,I;K	I,$8;AD	ao
A	l4+24(FP),I
J	I,I;A$29,F;Q	ap;ao:A	V,96a;B E,(f);A I,8a;O ·gcasmFwdFn2322(SB);C 16a,E
B	m+0(FP),F
B	32(F),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),H;A(H)(G*1),H;A	96a,M;T	M,H;A	H,H;A	E,(G)(H*1)
A	l4+24(FP),I
J	I,I;B	F,E;A	100a,P;A$0,F;ap:Z	ar;J	F,F;S	ar;D	20(I),H;D	8(I),V;A(G)(V*1),V;A(G)(H*1),M;A	M,76a;J	V,V;Z	au;A	I,H;A(G)(H*1),H;Q	b3;aq:A	F,E;Q	a2;ar:J	F,F;Z	as;A	F,E;Q	a2;as:A	P,V;at:W	E,E;Q	a2;au:B E,(f);A I,8a;O ·Fn26029(SB);C 16a,E;J	E,E;S	av
B	m+0(FP),G
A$26,E;Q	b1;av:
B	m+0(FP),G
B	32(G),H
A	l4+24(FP),P
D	36(P),V;U(V)(H*1),N;K	N,$126;AA	aw;A$24,E;Q	b1;aw:D	8(E),R;A	76a,M;A	M,(H)(R*1);w	N;A	E,R;B	R,120a;t	R10B,(H)(R*1);t	R10B,(H)(V*1)
A	l1+12(FP),I
D	4(I),V;A(V)(H*1),V;D	4(E),N;A	V,(H)(N*1);T$28,P;A(P)(H*1),F;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn26017(SB);C 24a,E;J	E,E;Z	ax
B	m+0(FP),F
Q	b0;ax:
B	m+0(FP),E
B	32(E),F;B	120a,G;U(G)(F*1),F;ay:A	F,104a
A	l3+20(FP),I
B E,(f);A I,8a;O ·Fn26029(SB);C 16a,E;J	E,E;S	az
B	m+0(FP),G
A$26,E;Q	b1;az:
B	m+0(FP),F
B	32(F),G;D	4(E),I;A$0,(G)(I*1);A	E,I;A	104a,H;t	SIB,(G)(I*1);W	E,E;b0:B	F,G;b1:A	100a,P;A	E,F;B	G,E;Q	ar;b2:AC	V;T$12,H;b3:D	8(H),N;A	N,N;A(G)(N*1),N;K	N,M;S	b4;A	H,88a;A	V,92a
A	l1+12(FP),P
A	P,P;A(G)(P*1),P;A(G)(P*1),P;T$4,H;A	H,H;D	28(I),V;A(G)(V*1),F;T(G)(H*1),P;A	P,I;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	b5;B	G,E
A	l4+24(FP),I
A	76a,M;A	100a,P;A	92a,V;B	H,G;A	88a,H;b4:K	V,$1;S	b2;Q	au;b5:A	88a,F;A	F,F;U(F)(H*1),F;J	F,F;Z	b6;B	G,E;Q	ay;b6:A$29,E;Q	b1

TEXT ·Fn26149(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),E;D	20(M),G;A(E)(G*1),G;J	G,G;Z	a0;D	36(I),G;r	E,G;C(G),I;C	F,H;A	F,P;B	I,F;A$1,V;z	F,V;C	V,V;r	V,H;AC	H;Au	F,H;D	28(M),I;r	E,I;C(I),F;C	H,I;A$1,V;z	F,V;C	V,V;r	V,I;AC	I;Au	F,I;D	320(M),V;W	F,F;W	N,N;Q	a4;a0:D	4(M),G;A(E)(G*1),G;A$-1,F;Q	a2;a1:A	I,F;a2:D	1(F),I;C	I,F;A$1,H;z	F,H;K	G,H;AU	a1;D	28(M),F;A	I,(E)(F*1)
c
a3:A	V,R;A	F,(E)(R*1);T	I,F;T$4,V;w	N;a4:K	F,H;AT	a3;D	4(M),R;A	N,(E)(R*1);A	V,V;A	H,(E)(V*1);C(G),F;z	F,I;D	36(M),G;K	P,I;AZ	I,P;A	P,(E)(G*1)
c

TEXT ·Fn26367(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;A	80(E),R;A	R,80a;D-16(R),X;A	X,80(E);D-8(R),X;A	X,84a;A	M,(G)(X*1);D-4(R),d;A	F,(G)(d*1);D	44(I),g;D	28(I),V;C	P,P;A	F,N;B	P,F;A$1,X;z	F,X;A(g)(G*1),g;A(V)(G*1),F;J$196615,X;Z	a2;A	I,X;A(G)(X*1),X;D	4(I),P;A(P)(G*1),P;AI$0,X;AD	a0;B	·_consts+1176(SB),X;T	I,X;A(X)(G*1),X;J	X,X;Z	a0;D-4(R),X;A	X,X;w(G)(X*1);a0:AI$0,P;AD	a1;B	·_consts+1184(SB),X;T	I,X;A(X)(G*1),X;J	X,X;Z	a1;D-8(R),X;A	X,X;w(G)(X*1);a1:A(d)(G*1),X;A	84a,d;A(d)(G*1),d;Q	a3;a2:A	M,d;A	N,X;a3:
B	E,m+0(FP)
B	·_consts+1192(SB),R;T	I,R;A(R)(G*1),R;T$140,R;A(R)(G*1),G;T$6876,I;Aq	g,N;D(N)(M*1),R;D(F)(R*4),F;AB$3,G;q$1,G;A	g,M;A	d,P;A	H,V;A	G,N;A	X,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;O ·gcasmFwdFn26369(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4
c
a4:A	80a,E;A	E,80(G)
c

TEXT ·Fn26861(SB),$16-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
D-9(F),G;B	32(E),E;Al	G;J	F,F;BG	SIB;U	SIB,H;W	M,M;A$4,P;Q	a1;a0:D	24(I),V;A	V,V;D	16(I),N;A	N,N;A	I,R;D	8(I),X;T$48,I;A	I,4a;D	1(M),d;D	2(P),g;K	F,$4;BG	BL;U	BL,I;T	H,I;C	I,I;B	I,F;AB	F,M;K	G,M;A	G,F;AZ	M,F;A	d,I
A	l1+12(FP),d
J	d,d;AZ	F,M;K	M,$1;A	d,F;A$1,d;BH	d,M;T	M,P;A	M,M;B$72340172838076673,d;Ag	d,M;B	M,(E)(V*1);B	M,(E)(N*1);A	P,V;Ag	d,V;B	V,(E)(R*1);B	V,(E)(X*1);A	I,M;A	4a,I;A	g,P;a1:K	M,$64;S	a0
c

TEXT ·Fn27021(SB),$0-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;D	8(I),F;A$1,G;Q	a1;a0:A	F,H;AK$0,(E)(H*1);AC	G;T$10,F;a1:J	G,G;S	a0;W	F,F;Q	a3;a2:T$138,F;a3:K	F,$276;Z	ak;D(F)(I*1),G;D	32(G),G;A$1,H;Q	a5;a4:A	G,M;AK$0,(E)(M*1);AC	H;T$24,G;a5:J	H,H;S	a4;D(F)(I*1),G;D	42(G),G;A$2,H;Q	a7;a6:A	G,M;AK$0,(E)(M*1);AC	H;T$10,G;a7:J	H,H;S	a6;D(F)(I*1),G;D	62(G),G;A$1,H;Q	a9;a8:A	G,M;AK$0,(E)(M*1);AC	H;T$10,G;a9:J	H,H;S	a8;D(F)(I*1),G;D	68(G),G;A$1,H;Q	ab;aa:A	G,M;AK$0,(E)(M*1);AC	H;T$6,G;ab:J	H,H;S	aa;D(F)(I*1),G;D	74(G),G;A$1,H;Q	ad;ac:A	G,M;AK$0,(E)(M*1);AC	H;T$6,G;ad:J	H,H;S	ac;D(F)(I*1),G;D	80(G),G;A$1,H;Q	af;ae:A	G,M;AK$0,(E)(M*1);AC	H;T$6,G;af:J	H,H;S	ae;D(F)(I*1),G;D	86(G),G;A$1,H;Q	ah;ag:A	G,M;AK$0,(E)(M*1);AC	H;T$6,G;ah:J	H,H;S	ag;D(F)(I*1),G;D	92(G),G;A$10,H;Q	aj;ai:A	G,M;AK$0,(E)(M*1);AC	H;T$6,G;aj:J	H,H;S	ai;Q	a2;ak:
c

TEXT ·Fn27090(SB),$0-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;D	4(I),G;D	4(F),H;W	M,M;Q	a1;a0:w	M;T$16,G;T$16,H;a1:K	M,$8;Z	a4;D(F)(M*4),P;D	132(P),P;A	P,P;A(E)(P*1),P;D(I)(M*4),V;D	132(V),V;A	V,V;A	P,(E)(V*1);W	P,P;Q	a3;a2:D(P)(H*1),V;A	V,V;s(E)(V*1),V;D(P)(G*1),N;A	N,N;AK	V,(E)(N*1);T$2,P;a3:K	P,$16;S	a2;Q	a0;a4:D	168(F),G;U(E)(G*1),G;D	168(I),H;t	DL,(E)(H*1);T$164,F;A(E)(F*1),F;D	164(I),G;A	F,(E)(G*1)
c

TEXT ·Fn27488(SB),$48-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
D(M)(M*1),G;K	I,G;AH	a0;A	M,I;A	H,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn27480(SB);C 16a,E;Q	a1;a0:A	I,G;u	M,I;D-1(I),M;s	M,I;u	H,G;AC	G;s	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn27480(SB);C 16a,E;a1:
A	l1+12(FP),G
A	l0+8(FP),I
W	F,F;W	H,H;A$-1,M;Q	a3;a2:D	1(V),F;a3:J	F,F;Z	a4;D(G)(F*1),P;D-1(P),P;Q	a5;a4:A	G,P;a5:C	P,P;A	F,V;B	P,F;A$3,N;z	F,N;C	N,N;C	H,R;r	R,N;K	I,N;AS	a6;A$1,H;z	F,H;C	H,H;r	R,H;w	M;K	E,H;AF	a2;K	M,$1;A$1,F;BE	F,M;D(M)(G*1),F;D(F)(V*1),E
A E,r0+24(FP)
c
a6:u	H,I;s	I,G;K	G,$2;AH	a7;u	H,E;s	E,H;s	I,I;AW(I)(I*1),I;AW	1(I),I;BSRQ	I,I;r$-32,I;NEGQ	I;W$31,I;C	I,F;A$2,M;z	F,M;u	G,M;K	H,M;SETGE	DL;U	DL,G;T	I,G;Q	a8;a7:W	G,G;a8:D(G)(V*1),E
A E,r0+24(FP)
c

TEXT ·Fn27491(SB),$72-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;J	F,F;AU	a0;A$32768,P;Q	a1;a0:D(M)(F*2),P;D-2(P),P;A	P,P;s(P)(G*1),P;a1:
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
D	40(I),V;s(V)(G*1),V;D(M)(F*2),N;A	N,N;D	32(I),R;A	V,X;AB$8,V;s(N)(G*1),N;B(G)(R*1),G;K	P,$32767;AN	a2;A	H,R;u	F,H;AB$6,P;Aq	V,P;AB$1,P;D(P)(H*4),H;u	R,F;D	1(F),d;z$2,d;AB$6,N;Aq	N,V;AB$1,V;u	V,d;u	H,X;A	X,V;T	d,H;r	V,G;Q	a3;a2:u	H,F;D(X)(F*4),R;D	4(R),R;AB$6,N;Aq	N,V;AB$1,V;u	V,R;A	R,H;a3:
B	E,m+0(FP)
A	I,l0+8(FP)
T$16,I;B	G,F;A	H,M;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn27470(SB)
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),H
T$48,H;U(G)(H*1),H;J	H,H;Z	a4
A	l3+20(FP),E
D-1(E),I
A	l2+16(FP),M
D(M)(E*2),H;A	H,H;s(H)(G*1),P;A	P,V;AB$4,P;K	I,$1;A$1,N;BH	N,I;K	E,$3;BG	AL;U	AL,E;D(E)(P*1),E;D	4(E),E
A	l1+12(FP),P
W	F,F;Q	a6;a4:
c
a5:T$2,M;A	N,F;a6:A	M,N;AP	R8B,R;s(N)(G*1),X;K	F,R;AF	a7;D-32768(X),R;Al	R;C	E,d;A	F,g;B	d,F;Au	F,R;T	X,R;Q	a8;a7:C	E,d;A	F,R;B	d,F;A	X,g;AB	F,X;u	X,g;A	g,F;A	R,g;A	F,R;a8:AK	R,(G)(N*1);D	1(g),N;K	I,N;S	a5;s(H)(G*1),E;K	V,$32;BF	CL;U	CL,F;T	F,E;AK	E,(G)(H*1);Q	a4

TEXT ·Fn27583(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;B	·_consts+1200(SB),H;T	I,H;B	·_consts+1208(SB),P;T	I,P;A(G)(P*1),P;A(H)(G*1),H;K	P,$2;AH	a8;B	·_consts+1216(SB),P;T	I,P;A(P)(G*1),P;J	P,P;AF	a0;A$1,E;Q	ac;a0:A	I,I;B	·_consts+1224(SB),V;T(G)(I*1),V;A	V,I;A(I)(G*1),I;A	I,V;A(V)(G*1),V;J	V,V;S	a1;A$1,E;Q	ac;a1:Av$240,P,P;D(P)(V*1),N;T$4,I;A(I)(G*1),I;K	I,N;AD	a2;A$1,E;Q	ac;a2:D(P)(V*1),I;D	96(I),I;A	I,I;r	I,G;l	·gcf64_4010000000000000(SB),X0;AO(G),X0;AG	X0,X0;S	a3;JPC	a4;a3:W	G,G;Q	a7;a4:l	·gcf64_c1e0000000000000(SB),X1;AG	X0,X1;AH	a5;A$-2147483648,G;Q	a7;a5:l	·gcf64_41e0000000000000(SB),X1;AG	X1,X0;AH	a6;A$2147483647,G;Q	a7;a6:BC	X0,G;a7:u	G,H;K	G,H;A	G,I;An	H,I;Q	a9;a8:W	G,G;A	H,I;a9:D(M)(F*1),H;K	G,H;SETLT	DIB;U	DIB,M;K	F,G;SETLE	DL;U	DL,G;J	M,G;S	ab;K	F,I;AS	aa;W	E,E;Q	ac;aa:K	I,H;AT	ab;W	E,E;Q	ac;ab:A$1,E;ac:
A E,r0+24(FP)
c

TEXT ·Fn27584(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;B	·_consts+1232(SB),H;T	I,H;B	·_consts+1208(SB),P;T	I,P;A(G)(P*1),P;A(H)(G*1),H;K	P,$2;AH	a8;B	·_consts+1216(SB),P;T	I,P;A(P)(G*1),P;J	P,P;AF	a0;A$1,E;Q	ac;a0:A	I,I;B	·_consts+1224(SB),V;T(G)(I*1),V;A	V,I;A(I)(G*1),I;A	I,V;A(V)(G*1),V;J	V,V;S	a1;A$1,E;Q	ac;a1:Av$240,P,P;D(P)(V*1),N;T$4,I;A(I)(G*1),I;K	I,N;AD	a2;A$1,E;Q	ac;a2:D(P)(V*1),I;D	104(I),I;A	I,I;r	I,G;l	·gcf64_4010000000000000(SB),X0;AO(G),X0;AG	X0,X0;S	a3;JPC	a4;a3:W	G,G;Q	a7;a4:l	·gcf64_c1e0000000000000(SB),X1;AG	X0,X1;AH	a5;A$-2147483648,G;Q	a7;a5:l	·gcf64_41e0000000000000(SB),X1;AG	X1,X0;AH	a6;A$2147483647,G;Q	a7;a6:BC	X0,G;a7:u	G,H;K	G,H;A	G,I;An	H,I;Q	a9;a8:W	G,G;A	H,I;a9:D(M)(F*1),H;K	G,H;SETLT	DIB;U	DIB,M;K	F,G;SETLE	DL;U	DL,G;J	M,G;S	ab;K	F,I;AS	aa;W	E,E;Q	ac;aa:K	I,H;AT	ab;W	E,E;Q	ac;ab:A$1,E;ac:
A E,r0+24(FP)
c

TEXT ·Fn27597(SB),$16-40
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
C l6+32(FP),N
C l7+36(FP),R
B	32(E),E;D(N)(N*1),G;T	P,P;J	I,I;A$0,N;AZ	I,N;J	F,F;A$0,I;AZ	F,I;A	I,4a;W	F,F;Q	a1;a0:D(M)(H*2),M;D(G)(R*2),G;D(P)(V*2),P;w	F;A	X,I;a1:K	F,N;Z	a4;A	I,X;W	d,d;Q	a3;a2:D(d)(P*1),g;A	g,g;s(g)(E*1),g;D(d)(G*1),X;A	X,X;s(X)(E*1),X;u	X,g;D(d)(M*1),X;A	X,X;AK	g,(E)(X*1);T$2,d;AC	I;A	4a,X;a3:J	I,I;S	a2;Q	a0;a4:
c

TEXT ·Fn27617(SB),$0-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),E;D	4076(I),G;A(G)(E*1),G;Aq	G,F;T$4072,I;A(I)(E*1),P;T	F,P;T	M,P;A	P,P;t$0,(E)(P*1);C	H,P;A	F,V;B	P,F;A$1,N;z	F,N;J$399376,N;Z	a0;B	·_consts+1240(SB),F;D(F)(H*4),F;A	F,F;B	·_consts+1248(SB),P;D(P)(H*4),H;A	H,H;A(F)(E*1),F;A(H)(E*1),H;T	V,M;W	P,P;Q	a2;a0:
c
a1:D(M)(G*4),M;T$4,P;a2:K	P,F;AF	a0;W	V,V;Q	a4;a3:A(I)(E*1),N;T	M,N;T	V,N;A	N,N;t$0,(E)(N*1);T$4,V;a4:K	V,H;AT	a3;Q	a1

TEXT ·Fn28520(SB),$112-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
A	80(E),V;A	96(E),N;A	V,R;u	N,V;K	V,$65536;AT	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
D-32(R),V;B	32(E),N;A	V,80(E);W	G,G;W	V,V;Q	a3;a0:O Hp5(SB);a1:AE	E,E;Q	a1;a2:B	32(E),N;A	60a,V;T$4,V;A	44a,G;w	G
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),P
a3:K	H,G;AS	a4;B	64(E),N;C	P,R;j	N,R;AA	b2;B	56(E),N;y$4,R;B(R)(N*1),X;B	8(R)(N*1),N;B	Ty8(SB),R;j	X,R;S	b1;A	G,44a;A	V,60a;B(N),P;T	V,I;D(V)(M*1),F;A	H,M;B	N,G;n$-16;O	P;n$16
B	m+0(FP),E
K	40(E),$0;Z	a2;Q	ac;a4:J	H,H;A$0,V;AZ	H,V;A	M,G;A	F,I;W	R,R;Q	a6;a5:D(d)(X*4),F;D	4(g),M;w	R;A	X,H;a6:K	R,V;Z	a9;A	H,X;A	F,d;A	M,g;Q	a8;a7:A	M,G;At(N)(G*1),X0;A	F,G;At	X0,(N)(G*1);D(M)(X*4),M;AC	H;T$4,F
A	l2+16(FP),G
a8:J	H,H;S	a7;Q	a5;a9:A	V,80a;W	F,F;W	M,M;Q	ab;aa:B	32(E),N;A	56a,M;T$4,M;A	40a,F;w	F
A	l2+16(FP),G
A	l1+12(FP),I
A	l3+20(FP),H
A	l4+24(FP),P
A	80a,V;ab:K	H,F;AS	ad;B	64(E),N;C	P,R;j	N,R;AA	b0;B	56(E),N;y$4,R;B(R)(N*1),X;B	8(R)(N*1),N;B	Ty8(SB),R;j	X,R;S	az;A	F,40a;A	M,56a;B(N),P;T	M,I;D(M)(G*1),F;A	H,M;B	N,G;n$-16;O	P;n$16
B	m+0(FP),E
K	40(E),$0;Z	aa;ac:
c
ad:A	G,F;A	I,M;W	P,P;Q	af;ae:D(X)(R*4),I;D	4(d),G;w	P;A	R,H;af:K	P,V;Z	ai;A	H,R;A	I,X;A	G,d;Q	ah;ag:A	G,g;At(N)(g*1),X0;A	I,g;At	X0,(N)(g*1);D(G)(R*4),G;AC	H;T$4,I;ah:J	H,H;S	ag;Q	ae;ai:B	N,96a;A	H,E;A$2,I;A E,(f);A I,4a;O Hp273(SB);C 8a,E;A	E,68a
A	l3+20(FP),F
A	F,G;z$2,F;D	1(E),H;T$4,F;A	G,M;Aq	G,G;Aq	E,F;A	M,P;z$3,M;A	M,72a;A	E,V;Aq	P,E
A	l2+16(FP),N
D(N)(G*8),G;J	H,H;A$0,R;AZ	H,R;A	R,76a;B	96a,X
A	l1+12(FP),d
W	I,I;Q	ak;aj:D(R)(P*4),d;A	88a,g;D(g)(P*8),N;A	84a,G;u	M,G;w	I;A	68a,V;A	76a,R;ak:K	I,R;Z	ay;A	I,64a;A	N,88a;A	G,84a;A	d,92a;D(I)(V*1),g;J	I,I;Ac	R11B;U	R11B,R;K	P,g;BG	R15B;U	R15B,g;q	R,g;A	d,R;W	R,R;A	R,52a;A	d,R;Q	am;al:T$4,d;w	G;T$8,I;T$8,N;w	V;A	72a,M;A	92a,R;A	G,52a;A	I,G;A	64a,I;am:A	G,48a;A	52a,G;K	G,H;Z	aj;A	d,I;At(X)(I*1),X0;J	G,G;Ac	DIB;U	DIB,M;K	P,V;BG	R11B;U	R11B,R;q	M,R;J	R,g;Z	an;D(d)(F*1),M;A	M,M;At(X)(M*1),X1;Q	ao;an:AR	X1,X1;ao:A	N,M;SUBSS	X1,X0;At	X0,(X)(M*1);J	g,g;Z	ap;D(d)(E*4),M;A	M,M;At(X)(M*1),X0;Q	aq;ap:AR	X0,X0;aq:J	R,R;Z	ar;A	68a,M;D(d)(M*4),M;A	M,M;At(X)(M*1),X1;Q	as;ar:AR	X1,X1;as:D	4(N),M;A	M,M;ADDSS	X1,X0;At	X0,(X)(M*1);J	g,g;Z	ax;At(X)(I*1),X0;J	R,g;Z	at;D(d)(F*1),I;A	I,I;At(X)(I*1),X1;J	R,R;Q	au;at:J	R,R;AR	X1,X1;au:A	48a,I;A	I,M;D(d)(E*4),R;A	R,R;ADDSS	X0,X1;At	X1,(X)(M*1);At(X)(R*1),X0;Z	av;A	68a,M;D(d)(M*4),R;A	R,R;At(X)(R*1),X1;Q	aw;av:A	68a,M;AR	X1,X1;aw:D	4(I),R;A	R,R;SUBSS	X0,X1;At	X1,(X)(R*1);Q	al;ax:A	48a,I;A	68a,M;Q	al;ay:
B	m+0(FP),E
T$32,80(E)
c
az:B	X,E;B	R,I;B	Ty1(SB),F;O	Tsig(SB);b0:O	Tbnd(SB);b1:B	X,E;B	R,I;B	Ty1(SB),F;O	Tsig(SB);b2:O	Tbnd(SB);AE	E,E

TEXT ·Fn28560(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),G;A	G,56a;T$-16,G;A	G,60a;A	G,80(E);B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn28549(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a2;B	32(G),H;J	E,E;Z	a1
A	l0+8(FP),I
D	64(I),M;A$0,(H)(M*1);D	72(I),M;B$4607182418800017408,P;B	P,(H)(M*1);K	I,$-16;S	a0;W	E,E;Q	a4;a0:D	16(I),M;D	24(I),P;B$0,(H)(P*1);A	M,P;B$0,(H)(P*1);D	48(I),P;A$20,(H)(P*1);D	56(I),P;B$0,(H)(P*1);D	32(I),P;B$0,(H)(P*1);D	52(I),P;A$0,(H)(P*1);D	40(I),P
A	l2+16(FP),V
C	V,F;A$-1,V;z	F,V;C	V,V;NOTQ	V;A	V,V;AR	X0,X0;Ah	V,X0;l	X0,(H)(P*1);B	G,E;A	M,I;A$20,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn28549(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a2;Q	a4;a1:A	60a,M;A	M,P
A	l1+12(FP),V
A	V,(H)(P*1);B	·_consts+1256(SB),P;A(H)(P*1),I;B	G,E;A$9771189,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37939(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a3;a2:W	E,E
A E,r0+24(FP)
c
a3:W	E,E;a4:A	56a,F;A	F,80(G)
A E,r0+24(FP)
c

TEXT ·Fn28564(SB),$0-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;D	12(I),G;A(G)(E*1),G;J	G,G;A$0,H;AZ	G,H;W	M,M;W	P,P;Q	a1;a0:D	4(I),R;A(R)(E*1),R;D(R)(M*8),R;D	4(F),X;A(X)(E*1),X;D(X)(M*8),X;A	X,X;l(E)(X*1),X0;A	R,R;AW(R)(E*1),X;AM(X),X0;l	X0,(E)(R*1);D(N)(V*8),P;w	M;A	V,G;a1:K	M,H;Z	a4;A	G,V;A	P,N;Q	a3;a2:A	I,R;A(R)(E*1),R;T	P,R;A	F,X;A(X)(E*1),X;T	P,X;A	X,X;l(E)(X*1),X0;A	R,R;AW(E)(R*1),X;AM(X),X0;l	X0,(E)(R*1);T$8,P;AC	G;a3:J	G,G;S	a2;Q	a0;a4:
c

TEXT ·Fn28589(SB),$0-40
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
B	32(E),G;T	M,M;T	I,I;J	V,V;A$0,N;AZ	V,N;J	P,P;A$0,V;AZ	P,V;W	E,E;W	P,P;Q	a1;a0:D(M)(H*2),M;D(I)(F*2),I;w	E;A	R,V;a1:K	E,N;Z	a4;A	V,R;W	X,X;Q	a3;a2:D(I)(X*1),d;A	d,d;s(d)(G*1),d;D(X)(M*1),g;A	g,g;s(g)(G*1),g;u	g,d;Aq	d,d;A	d,d;r	d,P;AC	V;T$2,X;a3:J	V,V;S	a2;Q	a0;a4:B	P,E
B E,r0+32(FP)
c

TEXT ·Fn29421(SB),$0-32
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
l l2+16(FP),X0
l l3+24(FP),X1
B	32(E),E;D	64(I),G;l(E)(G*1),X2;D	160(I),G;l(E)(G*1),X3;D	72(F),G;D	80(F),H;D	88(F),M;AW(M)(E*1),P;AO	X2,X3;B	X3,V;BTRQ$63,V;B	V,X4;l	X3,(E)(G*1);l(E)(H*1),X5;AM	X3,X5;l	X5,(E)(H*1);AM(P),X4;l	X4,(E)(M*1);l	·gcf64_3fa999999999999a(SB),X3;AG	X3,X2;AA	a2;D	136(I),G;l(E)(G*1),X3;D	128(I),G;l(E)(G*1),X4;AO	X3,X0;B	X3,G;BTRQ$63,G;B	G,X3;B	X4,G;BTRQ$63,G;B	G,X4;l	·gcf64_3eb0c6f7a0b5ed8d(SB),X5;AM	X5,X4;Ak	X4,X3;AG	X3,X0;AN	a0;Aa	X0,X3;a0:D	120(I),G;l(E)(G*1),X0;D	112(I),G;l(E)(G*1),X4;AO	X0,X1;B	X0,G;BTRQ$63,G;B	G,X0;B	X4,G;BTRQ$63,G;B	G,X4;AM	X5,X4;Ak	X4,X0;AG	X0,X1;AN	a1;Aa	X1,X0;a1:T$32,F;AW(F)(E*1),G;AO	X2,X3;AO	X2,X0;AM(G),X0;AM	X0,X3;l	X3,(E)(F*1);a2:
c

TEXT ·Fn29439(SB),$80-48
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
l l4+24(FP),X0
l l5+32(FP),X1
AJ	AL,(E);J	F,F;Z	a9;B	32(E),G;D	32(F),P;r	G,P;D	8(F),V;l(G)(V*1),X2;T$184,F;l(G)(F*1),X3;D	88(M),F;l(G)(F*1),X4;D	96(M),F;l(G)(F*1),X5;D	16(I),F;A(G)(F*1),F;Ak	X3,X2;AO(P),X2;l	·gcf64_3fe0000000000000(SB),X6;AO	X6,X4;AM	X5,X5;AR	X7,X7;Ar	F,X7;Ak	X7,X5;AM	X5,X4;l	·gcf64_3ff0000000000000(SB),X5;BD	X4,X5;Ak	X3,X2;l	·gcf64_3ff0000000000000(SB),X3;AG	X3,X5;AA	a0;l	·gcf64_3ff0000000000000(SB),X3;Q	a1;a0:Aa	X5,X3;a1:AG	X5,X6;AA	a2;l	·gcf64_3fe0000000000000(SB),X3;a2:l	·gcf64_fff0000000000000(SB),X4;AG	X4,X3;S	a3;JPS	a3;l	·gcf64_7ff0000000000000(SB),X3;Q	a4;a3:SQRTSD	X3,X3;B	X3,F;BTRQ$63,F;B	F,X3;a4:
l	X0,l4+24(FP)
l	X1,l5+32(FP)
l	X3,56a;D	32(M),F;D	8(M),I;l(G)(F*1),X4;l(G)(I*1),X5;AR	X6,X6;AG	X2,X6;AA	a5;l	·gcf64_beb0c6f7a0b5ed8d(SB),X6;Q	a6;a5:l	·gcf64_3eb0c6f7a0b5ed8d(SB),X6;a6:l	X2,64a;AO	X5,X4;AM	X2,X6;Ak	X6,X4;AR	X1,X1;Ar	H,X1;l	·gcf64_4059000000000000(SB),X2;Ak	X2,X1;Aa	X4,X0;B E,(f);l X0,8a;l X1,16a;O ·gcasmFwdFn37887(SB);l 24a,X0;l	64a,X2;AO	X2,X0;l	56a,X2;AO	X0,X2
l	l5+32(FP),X3
AG	X3,X2;AN	a7;Aa	X2,X3;a7:
l	l4+24(FP),X1
AG	X2,X1;AN	a8;Aa	X3,X1;a8:Aa	X1,X0
l X0,r0+40(FP)
c
a9:AR	X0,X0
l X0,r0+40(FP)
c

TEXT ·Fn29496(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
B	32(E),G;D	192(M),N;T$196,M;A(M)(G*1),M;A	M,R;q$-2,M;A(N)(G*1),N;K	M,$2;Z	a0;A	N,F;Q	ab;a0:D-3(P),M;K	M,$1;AN	a3;K	V,$8;Z	a3;J	H,H;Z	a1;T$44,I;A(G)(I*1),I;K	I,$2;A$0,I;A$-2,H;CMOVLGE	H,I;Q	a2;a1:W	I,I;a2:D-8(V),H;Aq	H,I;T	N,I;J	I,I;A$0,N;AZ	I,N;a3:K	R,$2;Z	a4;A	N,F;Q	ab;a4:B	·_consts+1264(SB),I;T	F,I;B(I)(G*1),I;AQ	I,I;AU	a5;A	N,F;Q	ab;a5:B	·_consts+1272(SB),H;T	H,F;B(F)(G*1),F;AR	X0,X0;Ah	F,X0;AR	X1,X1;Ah	I,X1;Ak	X1,X0;l	·gcf64_3fb999999999999a(SB),X1;AG	X0,X1;AA	aa;AR	X2,X2;Ar	N,X2;AO	X2,X0;Ak	X1,X0;AG	X0,X0;S	a6;JPC	a7;a6:W	F,F;Q	ab;a7:l	·gcf64_c1e0000000000000(SB),X1;AG	X0,X1;AH	a8;A$-2147483648,F;Q	ab;a8:l	·gcf64_41e0000000000000(SB),X1;AG	X1,X0;AH	a9;A$2147483647,F;Q	ab;a9:BC	X0,F;Q	ab;aa:A	N,F;ab:A	F,E
A E,r0+32(FP)
c

TEXT ·Fn29502(SB),$40-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
AJ	AL,(E);K	M,$8;S	a0;A	P,G;z$11,P;K	H,$1;SETHI	SIB;U	SIB,H;z$10,H;AY	P,H;D	28170640(H),M;T$28174736,H;Q	a3;a0:K	M,$10;S	a1;A	P,M;z$11,M;K	H,$1;SETHI	DL;U	DL,H;z$10,H;AY	H,M;D	28192144(M),G;D	28196240(M),H;A	G,M;A	P,G;Q	a3;a1:K	M,$12;S	a2;A	P,M;z$11,M;K	H,$1;SETHI	DL;U	DL,H;z$10,H;AY	H,M;D	28213648(M),G;D	28217744(M),H;A	G,M;A	P,G;Q	a3;a2:A	P,G;W	H,H;W	M,M;a3:B	32(E),P;D	8(I),V;A(V)(P*1),V;J	G,G;A$8000,I;A$5000,G;v	G,I;A$553,G;A$400,N;v	N,G;K	V,I;AS	a4;D(M)(F*4),F;A	F,F;A(P)(F*1),F;Q	a6;a4:K	V,G;AF	a5;D(H)(F*4),F;A	F,F;A(P)(F*1),F;Q	a6;a5:D(H)(F*4),H;A	H,H;A(P)(H*1),H;D(M)(F*4),F;A	F,F;A(P)(F*1),F;A	F,28a;A	I,M;u	G,M;u	F,H;u	V,I;Aq	I,H;A	M,I;AB$1,M;D(M)(H*1),E;A E,(f);A I,4a;O Hp273(SB);C 8a,E;A	28a,F;T	E,F;a6:A	F,E
A E,r0+32(FP)
c

TEXT ·Fn29592(SB),$0-44
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),M
B l3+24(FP),H
C l4+32(FP),P
B	32(E),G;K	P,$2;AU	a0;B	·_consts+1280(SB),V;T	I,V;A(G)(V*1),V;D(V)(V*1),V;D-638(V),V;Al	V;Au$8,V;K	V,$1;A$1,N;BH	N,V;z$2,V;Q	a1;a0:A$4,V;a1:B	·_consts+1288(SB),N;T	I,N;A(N)(G*1),N;B	·_consts+1296(SB),R;T	F,R;U(G)(R*1),R;T$7,R;C	R,F;z	F,N;A	N,N;j	M,N;AS	a2;B	·_consts+1280(SB),F;T	I,F;A(G)(F*1),F;B	·_consts+1304(SB),I;D(I)(P*4),I;A	I,I;A(G)(I*1),I;K	I,F;AS	a3;a2:K	P,$1;AU	a4;AB$2,V;D(V)(V*1),F;D(F)(F*2),V;Q	a4;a3:B	·_consts+1312(SB),F;D(F)(P*4),F;A	F,F;A(G)(F*1),F;Aq	F,V;a4:C	V,F;Ag	M,F;BA$2,F;B$9223372036854775807,G;j	M,G;AV	DL;U	DL,E;j	H,F;SETLE	CL;U	CL,F;AY	F,E
A E,r0+40(FP)
c

TEXT ·Fn29593(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),M
B l3+24(FP),H
C l4+32(FP),P
AJ	AL,(E);j	H,M;Z	a2;J	P,P;Z	a2;C	F,G;A	F,V;B	G,F;A$1,N;z	F,N;J$196615,N;Z	a0;K	V,$17;SETLS	CL;U	CL,F;Q	a1;a0:W	F,F;a1:J	F,F;S	a2;B	32(E),E;Av$112,V,F;T	I,F;B	·_consts+1320(SB),G;T	F,G;A(E)(G*1),I;K	I,$6399;AU	a2;w	I;A	I,(E)(G*1);B	·_consts+1328(SB),G;T	F,G;AW(G)(E*1),I;B	M,V;Aw	H,M;AR	X0,X0;Ah	H,X0;AM(I),X0;AR	X1,X1;Ah	V,X1;Aa	X1,X2;AO	X1,X1;AR	X3,X3;Ah	M,X3;AR	X4,X4;Ar	P,X4;Ak	X4,X3;Aa	X3,X4;AO	X2,X3;l	X0,(E)(G*1);B	·_consts+1336(SB),G;T	F,G;l(E)(G*1),X0;AM	X2,X0;l	X0,(E)(G*1);B	·_consts+1344(SB),G;T	F,G;AW(G)(E*1),I;AM(I),X1;l	X1,(E)(G*1);B	·_consts+1352(SB),G;T	F,G;l(E)(G*1),X0;AM	X4,X0;l	X0,(E)(G*1);B	·_consts+1360(SB),G;T	G,F;AW(F)(E*1),G;AM(G),X3;l	X3,(E)(F*1);a2:
c

TEXT ·Fn29643(SB),$0-32
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
AJ	AL,(E);K	M,$9;A$9,G;A	M,N;BB	G,M;K	N,$3;AN	a0;A$3,N;a0:B	32(E),E;K	V,$13;AH	a1;D-13(V),G;Q	a3;a1:K	V,$9;AN	a2;B	·_consts+1368(SB),G;D(G)(V*4),G;A	G,G;A(E)(G*1),G;Q	a3;a2:A$-1,G;a3:D(G)(H*4),G;B	·_consts+1376(SB),H;T	H,G;U(E)(G*1),G;D	253(N),H;Q	a5;a4:A	R,(E)(V*1);T$3,H;a5:U	SIB,H;D	6(M),V;K	H,V;AN	a7;D(F)(G*4),V;Av$676,H,N;D(N)(V*1),V;D	97212(V),V;A	V,V;A(E)(V*1),N;K	P,G;Z	a6;w	N;B	·_consts+1384(SB),R;T	I,R;A(R)(E*1),R;z$6,R;K	R,N;AZ	N,R;Q	a4;a6:A	N,R;Au$4,N;u	N,R;Q	a4;a7:
c

TEXT ·Fn29722(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);J	H,H;Z	a5;B	32(E),G;B	·_consts+1392(SB),P;D(P)(H*4),P;A	P,P;A	F,V;B	·_consts+1400(SB),N;D(N)(H*4),N;A	N,N;A	I,I;B	·_consts+1408(SB),R;T	M,R;U(R)(G*1),R;B	·_consts+1416(SB),X;T	X,M;U(M)(G*1),E;U(P)(G*1),M;U(V)(G*1),P;U(N)(G*1),V;U(I)(G*1),I;K	E,R;As	R,E;U	Popcnt(SB),N;J	N,N;Z	a0;W	N,N;POPCNTL	E,N;Q	a1;a0:
A	H,l3+20(FP)
B	G,48a;A	E,28a;A	V,44a;A	P,40a;A	I,36a;A	M,32a;A E,(f);O ·gcasmBitsOnesCount32(SB);B 8a,E;B	48a,G;A	36a,I
A	l3+20(FP),H
A	32a,M;A	40a,P;A	44a,V;B	E,N;A	28a,E;a1:K	N,$1;Z	a2;A$63,G;Q	a4;a2:BTSQ$32,E;BSFQ	E,N;D-3(N),R;K	R,$4;AA	a3;A$63,G;Q	a4;a3:B	·_consts+1424(SB),X;T	X,H;U(G)(H*1),G;z$3,R;A	R,F;B$17247175169,H;Aj	F,H;B	H,R;q$7,H;T	R,R;K	N,$3;Ac	R10B;U	R10B,N;K	G,H;Ac	DL;U	DL,G;q	G,N;u	R,N;D(N)(N*2),G;D	24(G),G;U	DL,G;a4:K	I,V;BF	CL;U	CL,F;K	P,M;BF	BL;U	BL,I;T	I,F;D(G)(F*1),E
A E,r0+24(FP)
c
a5:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn29728(SB),$16-48
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
C l6+32(FP),N
B	32(E),G;J	M,M;A$0,R;AZ	M,R;W	E,E;W	M,M;Q	a1;a0:A	P,X;r	G,X;Af(X),X;T	H,X;A	X,X;U(G)(X*1),X;A	I,d;A(d)(G*1),d;A	d,4a;A	F,g;A(g)(G*1),g;u	g,d;C	d,d;Ag	X,d;Ag	d,d;r$512,d;Aj$10,d;A	4a,g;C	g,g;Ag	g,X;Ag	X,X;r$512,X;Aj$10,X;r	X,M;r	d,E;T$4,I;T$4,F;AC	R;T$2,P;a1:J	R,R;S	a0;D(N)(N*1),I;D-16(I),I;C	I,F;A$1,H;z	F,H;AB$1,H;A	V,P;r	H,M;r	H,E;A	I,F;Aj	F,M;Aj	F,E;B	M,(G)(P*1)
B E,r0+40(FP)
c

TEXT ·Fn29737(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;B	·_consts+1432(SB),V;T	P,V;B	·_consts+1440(SB),N;T	P,N;A(N)(G*1),R;A(V)(G*1),X;K	R,$7;AU	a0;D	1(R),V;A	V,(G)(N*1);T	R,X;A	X,V;Au$31,V;AB$29,V;T	X,V;q$-8,V;u	V,X;Q	a1;a0:D	1(X),N;Au$31,N;AB$29,N;D(X)(N*1),N;D	1(N),N;q$-8,N;A	X,R;u	N,R;D	1(R),N;A	N,(G)(V*1);a1:Av$2120,X,V;D(V)(P*1),N;D(P)(V*1),R;D	2112(R),R;A	R,R;A	F,(G)(R*1);B	·_consts+1448(SB),R;T	M,R;A(G)(R*1),R;A(R)(G*1),R;D	133(R),X;U(G)(X*1),X;A	N,N;t	R12B,(G)(N*1);D	142(R),N;B(N)(G*1),N;D(P)(V*1),X;D	9(X),X;A	X,X;B	N,(G)(X*1);D	134(R),N;B(N)(G*1),N;D(P)(V*1),R;D	1(R),R;A	R,R;B	N,(G)(R*1);J	I,I;Z	a2
B	E,m+0(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
A	V,52a;B	·_consts+1456(SB),H;T	M,H;A(G)(H*1),F;D(P)(V*1),G;D	1041(G),G;A	I,M;A	G,I;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB)
B	m+0(FP),E
A	l3+20(FP),H
A	l4+24(FP),P
A	52a,V;a2:D(P)(V*1),I;D	2072(I),I;A	H,F;A$40,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB)
c

TEXT ·Fn29744(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	4048(F),H;A(G)(H*1),H;A(H)(G*1),H;D	155(H),M;s(G)(M*1),M;q$7,M;D(F)(M*4),M;B	·_consts+1464(SB),P;T	P,M;A(G)(M*1),M;J	M,M;Z	a0;W	F,F;Q	a6;a0:J	I,I;S	a1;D	133(H),F;U(F)(G*1),F;Q	a6;a1:A	H,H;U(H)(G*1),H;Av$1336,I,I;D(I)(F*1),M;D	20(M),M;A	M,M;A(M)(G*1),M;D(I)(F*1),F;D	24(F),F;A	F,F;A(F)(G*1),F;D(M)(M*1),I;D(I)(H*4),I;D(I)(F*1),F;D	24791040(F),F;A	F,F;U(F)(G*1),F;B	·_consts+1472(SB),I;T	I,F;U(F)(G*1),F;D-11(F),G;K	G,$5;AU	a3;K	G,$1;AN	a2;A$3,F;Q	a6;a2:K	G,$2;AF	a6;Q	a5;a3:K	F,$17;S	a4;A$9,F;Q	a6;a4:K	F,$18;S	a5;A$10,F;Q	a6;a5:K	F,$4;S	a6;A$3,F;a6:U	CL,E
A E,r0+16(FP)
c

TEXT ·Fn29751(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),E;D	4076(I),G;A(G)(E*1),G;Aq	G,F;T$4072,I;A(I)(E*1),V;T	F,V;T	M,V;A	V,V;t	R8B,(E)(V*1);C	H,V;A	F,N;B	V,F;A$1,R;z	F,R;J$399376,R;Z	a0;B	·_consts+1480(SB),F;D(F)(H*4),F;A	F,F;B	·_consts+1488(SB),V;D(V)(H*4),H;A	H,H;A(F)(E*1),F;A(H)(E*1),H;T	N,M;W	V,V;Q	a2;a0:
c
a1:D(M)(G*4),M;T$4,V;a2:K	V,F;AF	a0;W	N,N;Q	a4;a3:A(I)(E*1),R;T	M,R;T	N,R;A	R,R;t	R8B,(E)(R*1);T$4,N;a4:K	N,H;AT	a3;Q	a1

TEXT ·Fn29773(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;B	G,56a;A	80(E),I;A	I,52a;T$-256,I;A	I,80(E);W	F,F;A$256,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB)
A	l3+20(FP),G
A	G,G;B	56a,H;A$0,(H)(G*1);A	52a,P
A	l2+16(FP),V
A	l0+8(FP),N
W	E,E;W	F,F;Q	a1;a0:
A	l1+12(FP),M
D(M)(I*1),N;w	E;a1:K	E,$16;Z	a4;A	N,I;A$16,M;Q	a3;a2:AC	M;w	N;a3:J	M,M;Z	a0;A	N,R;U(R)(H*1),R;D(P)(R*1),R;D-256(R),R;A	R,R;U(R)(H*1),X;J	X,X;S	a2;t$1,(H)(R*1);D	1(F),R;A	R,(H)(G*1);K	V,F;AS	a5;A	R,F;Q	a2;a4:
B	m+0(FP),F
A	P,80(F);SETGE	CL;U	CL,E
A E,r0+24(FP)
c
a5:K	E,$16;Q	a4

TEXT ·Fn29814(SB),$0-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;D	48(I),G;A$-3,(E)(G*1);D	16(I),G;A$3,(E)(G*1);D	52(I),G;D-3(F),H;A	H,(E)(G*1);D	44(I),G;A	F,M;Al	F;D(F)(F*2),P;D	32(I),V;D	20(I),N;Al	H;D	12(I),R;D	3(M),X;A	X,d;Al	X;A	X,(E)(G*1);A	P,(E)(V*1);A	H,(E)(N*1);A	d,(E)(R*1);D(M)(M*2),G;A	I,H;A	G,(E)(H*1);D	60(I),G;D(M)(M*2),H;D-1(H),H;A	H,(E)(G*1);D(M)(M*1),G;D	56(I),H;D(M)(M*1),P;D-2(P),P;A	P,(E)(H*1);D	40(I),H;W$-2,G;A	G,(E)(H*1);D	36(I),G;D(F)(F*2),H;D-1(H),H;A	H,(E)(G*1);D	28(I),G;D(F)(F*2),F;D	1(F),F;A	F,(E)(G*1);D	24(I),F;Al	P;A	P,(E)(F*1);D	8(I),F;D(M)(M*1),G;D	2(G),G;A	G,(E)(F*1);D	4(I),F;D(M)(M*2),G;D	1(G),G;A	G,(E)(F*1)
c

TEXT ·Fn29978(SB),$0-8
L
B m+0(FP),E
B	32(E),E;B	·_consts+1496(SB),F;A(E)(F*1),F;B	·_consts+1504(SB),G;A(E)(G*1),G;K	G,F;Z	a0;B	·_consts+1512(SB),G;A$18931,(E)(G*1);B	·_consts+1520(SB),G;A$18932,(E)(G*1);B	·_consts+1528(SB),G;A$18931,(E)(G*1);B	·_consts+1536(SB),G;A$18932,(E)(G*1);B	·_consts+1544(SB),G;A$18933,(E)(G*1);B	·_consts+1552(SB),G;A$18934,(E)(G*1);B	·_consts+1560(SB),G;A$18935,(E)(G*1);B	·_consts+1568(SB),G;A$18933,(E)(G*1);B	·_consts+1576(SB),G;A$18934,(E)(G*1);B	·_consts+1584(SB),G;A$18936,(E)(G*1);B	·_consts+1592(SB),G;A$18937,(E)(G*1);B	·_consts+1504(SB),G;A	F,(E)(G*1);a0:
c

TEXT ·Fn3011(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),M;A	96(E),G;A	M,H;u	G,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a6;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	M,60a;B	32(E),G;D-32(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),I;B	·_consts+272(SB),P;A(P)(G*1),P;D-28(M),V;A	P,(G)(V*1);A	H,P;D-4(M),V;A	V,(G)(P*1);D-24(M),P;D-8(M),V;A	V,(G)(P*1);A$9211129,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;K	E,$-1;Z	a3;B	32(G),H;A	60a,P;D-4(P),V;A(H)(V*1),V;A(V)(H*1),V;D-20(V),N;A	N,N;A(N)(H*1),I;J	I,I;Z	a1;D-8(P),N;A(N)(H*1),F;D	16(F),N;T$-24,V;A	V,V;A(V)(H*1),V;T$8,V;r	H,V;C(V),V;B	64(G),R;A(N)(H*1),M;j	R,V;AA	a5;B	56(G),H;y$4,V;B(H)(V*1),E;B	8(H)(V*1),H;B	Ty8(SB),V;j	E,V;S	a4;B(H),P;T$20,F;B	G,E;B	H,G;n$-32;O	P;n$32
B	m+0(FP),H
K	40(H),$0;S	a2;B	32(H),E
A	l1+12(FP),F
T$8,F;A$3,(E)(F*1);B	H,G;Q	a3;a1:B	G,E;A$1,I;A$8450104,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),G
K	40(G),$0;Z	a3;a2:
c
a3:A	60a,E;A	E,80(G)
c
a4:B	V,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:Q	a6

TEXT ·Fn3015(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),M;A	96(E),G;A	M,H;u	G,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a8;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	M,60a;B	32(E),G;D-16(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),I;B	·_consts+272(SB),P;A(P)(G*1),P;D-12(M),V;A	P,(G)(V*1);A	H,P;D-4(M),V;A	V,(G)(P*1);A$9242667,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;K	E,$-1;S	a1;B	G,F;Q	a5;a1:B	32(G),H;A	60a,P;D-4(P),V;A(H)(V*1),V;A(V)(H*1),I;D-20(I),V;A	V,V;A(V)(H*1),V;J	V,V;Z	a2;D	20(I),M;A(M)(H*1),M;T$12,M;r	M,H;C(H),H;B	64(G),M;j	M,H;AA	a7;B	56(G),M;y$4,H;B(M)(H*1),E;B	8(M)(H*1),H;B	Ty6(SB),M;j	E,M;S	a6;B(H),F;B	G,E;B	H,G;n$-32;O	F;n$32
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G
A	l1+12(FP),H
D	8(H),P;A$776,(G)(P*1);A	H,H;A	E,(G)(H*1);D-20(E),H;A	H,H;A(H)(G*1),G;J	G,G;S	a5;B	F,E;W	I,I;A$8829905,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;B	G,F;Q	a5;a2:B	G,E;A$1,I;A$8450104,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:
c
a4:B	G,F;a5:A	60a,E;A	E,80(F)
c
a6:B	M,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn30604(SB),$96-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;D	312(I),P;A(P)(G*1),V;J	V,V;AS	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
B	G,80a;A	P,76a;A	H,H;A(G)(H*1),H;A	H,68a;W	F,F;W	V,V;Q	a2;a0:
c
a1:w	V;A	N,F;a2:D	112(I),N;A(N)(G*1),N;J	N,N;Z	a3;D(H)(F*4),R;A	R,R;D(M)(V*4),X;A	X,X;A(R)(G*1),R;A(X)(G*1),X;A	R,d;Q	a8;a3:A	V,64a;A	F,72a;A	F,R;AY$1,F;T	N,N;A	N,52a;D(H)(F*4),X;D(H)(R*4),d;A$1,F;Q	a5;a4:AC	F;T$4,X;T$4,d;a5:J	N,N;Z	a6;A	d,56a;A	X,60a;A	F,48a;A	X,H;A(H)(G*1),I;A	d,H;A(H)(G*1),F;A	N,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB)
B	m+0(FP),E
A	48a,F;B	80a,G
A	l0+8(FP),I
A	68a,H
A	l2+16(FP),M
A	76a,P;A	64a,V;A	52a,N;A	72a,R;A	60a,X;A	56a,d;a6:K	F,$1;S	a4;D	2(R),N;A(P)(G*1),R;K	R,N;AU	a1;Q	a0;a7:T$2,X
A	l2+16(FP),M
a8:A	X,g;s(G)(g*1),g;D	2(R),M;A	M,M;AK	g,(G)(M*1);A	R,M;AK	g,(G)(M*1);T$4,R;D(d)(N*2),g;K	g,R;AN	a7
A	l2+16(FP),M
Q	a3

TEXT ·Fn30662(SB),$72-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
A	80(E),N;A	96(E),R;A	N,X;u	R,N;K	N,$65536;AF	a0;O Hp5(SB);Q	a7;a0:
B	E,m+0(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
A	V,l5+28(FP)
B	32(E),N;D-32(X),R;A	R,80(E);D	4(I),R;A(R)(N*1),R;A	R,60a;K	F,$1;Z	a1;A	I,X;A(X)(N*1),d;D	24(d),g;A	F,(N)(g*1);T$20,d;A$14,(N)(d*1);A(N)(X*1),X;r	X,N;C(N),N;B	64(E),X;j	X,N;AA	a6;B	56(E),X;y$4,N;B(X)(N*1),d;B	8(X)(N*1),G;B	Ty4(SB),N;j	d,N;S	a5
A	I,l0+8(FP)
A	F,l1+12(FP)
B(G),F;n$-32;O	F;n$32
B	m+0(FP),E
K	40(E),$0;S	a3
A	l0+8(FP),I
A	l1+12(FP),F
Q	a2;a1:A$1,F;a2:A$128,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn30667(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+32(FP)
c
a4:B	32(G),F;D	40(E),I;A$0,(F)(I*1);D	32(E),I
A	l2+16(FP),H
A	H,(F)(I*1);D	12(E),I
A	l5+28(FP),H
A	H,(F)(I*1);D	8(E),I
A	l3+20(FP),H
A	H,(F)(I*1);D	4(E),I
A	l4+24(FP),H
A	H,(F)(I*1);A	E,I;A$0,(F)(I*1);A	60a,I;T$72,I;A(I)(F*1),H;A	E,(F)(I*1);D	44(E),I;A	H,(F)(I*1);T$32,80(G)
A E,r0+32(FP)
c
a5:B	d,E;B	N,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn30663(SB),$72-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
A	80(E),N;A	96(E),R;A	N,X;u	R,N;K	N,$65536;AF	a0;O Hp5(SB);Q	a7;a0:
B	E,m+0(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
A	V,l5+28(FP)
B	32(E),N;D-32(X),R;A	R,80(E);D	4(I),R;A(R)(N*1),R;A	R,60a;K	F,$1;Z	a1;A	I,X;A(X)(N*1),d;D	24(d),g;A	F,(N)(g*1);T$20,d;A$14,(N)(d*1);A(N)(X*1),X;r	X,N;C(N),N;B	64(E),X;j	X,N;AA	a6;B	56(E),X;y$4,N;B(X)(N*1),d;B	8(X)(N*1),G;B	Ty4(SB),N;j	d,N;S	a5
A	I,l0+8(FP)
A	F,l1+12(FP)
B(G),F;n$-32;O	F;n$32
B	m+0(FP),E
K	40(E),$0;S	a3
A	l0+8(FP),I
A	l1+12(FP),F
Q	a2;a1:A$1,F;a2:A$128,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn30667(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+32(FP)
c
a4:B	32(G),F;D	40(E),I;A$0,(F)(I*1);D	32(E),I
A	l2+16(FP),H
A	H,(F)(I*1);D	12(E),I
A	l5+28(FP),H
A	H,(F)(I*1);D	8(E),I
A	l3+20(FP),H
A	H,(F)(I*1);D	4(E),I
A	l4+24(FP),H
A	H,(F)(I*1);A	E,I;A$0,(F)(I*1);A	60a,I;T$68,I;A(I)(F*1),H;A	E,(F)(I*1);D	44(E),I;A	H,(F)(I*1);T$32,80(G)
A E,r0+32(FP)
c
a5:B	d,E;B	N,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn30691(SB),$0-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);J	H,H;AS	a0;B	32(E),E;D	112(I),G;A(G)(E*1),G;J	G,G;Z	a0;T$460,I;A(I)(E*1),I;T$28,I;A(I)(E*1),I;W	M,M;Q	a2;a0:
c
a1:A	G,M;A	V,G;a2:D(F)(M*4),P;A	P,P;A(E)(P*1),P;A	G,V;Q	a4;a3:AC	G;T$3,P;a4:A	P,N;U(N)(E*1),N;AB$1,N;q$124,N;T	I,N;A	N,N;D	1(P),R;A	R,R;U(R)(E*1),R;D	2(P),X;A	X,X;U(X)(E*1),X;z$4,R;q$4032,R;T(E)(N*1),R;AB$2,X;q$62,X;D(X)(R*1),N;A	N,N;s(E)(N*1),R;D	1(R),X;s	X,d;K	d,X;v	R,X;AK	X,(E)(N*1);K	G,$1;S	a3;D	1(M),G;K	H,G;S	a1;Q	a0

TEXT ·Fn30698(SB),$0-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);J	H,H;AS	a0;B	32(E),E;D	112(I),G;A(G)(E*1),G;J	G,G;Z	a0;T$460,I;A(I)(E*1),I;T$28,I;A(I)(E*1),I;W	M,M;Q	a2;a0:
c
a1:A	G,M;A	V,G;a2:D(F)(M*4),P;A	P,P;A(E)(P*1),P;A	G,V;Q	a4;a3:AC	G;T$6,P;a4:A	P,N;r	E,N;Af(N),N;Au$7,N;D(I)(N*4),N;A	N,N;D	2(P),R;A	R,R;r	E,R;Af(R),R;D	4(P),X;A	X,X;r	E,X;Af(X),X;q$-64,R;T(E)(N*1),R;Au$7,X;D(R)(X*2),N;A	N,N;s(E)(N*1),R;D	1(R),X;s	X,d;K	d,X;v	R,X;AK	X,(E)(N*1);K	G,$1;S	a3;D	1(M),G;K	H,G;S	a1;Q	a0

TEXT ·Fn30800(SB),$48-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AJ	AL,(E);A	F,I;A$8552139,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;S	a0
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
D	36(G),I;A(I)(F*1),I
A	l2+16(FP),H
A	H,M;A	I,(F)(M*1);D	40(G),I;A(I)(F*1),I;D	4(H),M;A	I,(F)(M*1);D	44(G),I;A(I)(F*1),I;D	8(H),M;A	I,(F)(M*1);D	48(G),I;A(I)(F*1),I;D	12(H),M;A	I,(F)(M*1);D	52(G),I;A(I)(F*1),I;D	16(H),M;A	I,(F)(M*1);D	56(G),I;A(I)(F*1),I;D	20(H),M;A	I,(F)(M*1);D	60(G),I;A(I)(F*1),I;D	24(H),M;A	I,(F)(M*1);T$64,G;A(G)(F*1),G;D	28(H),I;A	G,(F)(I*1);Q	a3;a0:
B	m+0(FP),E
A	l1+12(FP),I
A$8928551,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;S	a1
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
T$28,G;A(G)(F*1),G
A	l2+16(FP),I
A	I,I;A	G,(F)(I*1);Q	a3;a1:
B	m+0(FP),E
A	l1+12(FP),I
A$8853346,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;Z	a2;A$12,E;Q	a4;a2:
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
T$32,G;U(F)(G*1),G
A	l2+16(FP),I
A	I,I;t	DL,(F)(I*1);a3:W	E,E;a4:
A E,r0+24(FP)
c

TEXT ·Fn30811(SB),$72-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
A	80(E),F;A	96(E),G;A	F,V;u	G,F;K	F,$65536;AF	a0;O Hp5(SB);Q	ab;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
D-32(V),F;A	F,80(E);A	M,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,52a
B	m+0(FP),F
B	32(F),G;K	E,$-5;AT	a3
A	l0+8(FP),H
A	H,H;A(H)(G*1),I;D	4(I),H;r	G,H;C(H),H;B	64(F),M;j	M,H;AA	aa;B	56(F),M;y$4,H;B(M)(H*1),P;B	8(M)(H*1),G;B	Ty5(SB),H;j	P,H;S	a9;D	6(E),H;B(G),M;B	F,E;A	H,F;n$-24;O	M;n$24
B	m+0(FP),H
K	40(H),$0;S	a2;J	E,E;Z	a1;B	32(H),G;B	H,F;A	E,I;A	52a,E;Q	a5;a1:A$64,E;Q	a8;a2:W	E,E
A E,r0+32(FP)
c
a3:K	E,$-6;Z	a4;A$6,E;Q	a7;a4:W	I,I;a5:J	E,E;Z	a6;B	G,56a;A	I,48a;A	E,M;B	F,E
A	l2+16(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	52a,E
B	m+0(FP),F
B	56a,G;A	48a,I;a6:D(I)(E*1),H;B	·_consts+1600(SB),M;s(G)(M*1),M;D(I)(E*1),P;D	4(P),P;A	P,P;AK	M,(G)(P*1);B	·_consts+1608(SB),M;A(G)(M*1),M;A	H,H;A	M,(G)(H*1)
A	l3+20(FP),H
A	H,H;A	I,(G)(H*1)
A	l4+24(FP),I
A	I,I;A$0,(G)(I*1);W	E,E;a7:B	F,H;a8:T$32,80(H)
A E,r0+32(FP)
c
a9:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:Q	ab

TEXT ·Fn30830(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),M;A	96(E),P;A	M,V;u	P,V;K	V,$65536;AF	a0;O Hp5(SB);Q	ab;a0:B	32(E),P;D-16(M),V;A	V,80(E);D	4(I),V;D	8(I),N;A(N)(P*1),R;A(P)(V*1),V;D	3(R),X;K	V,X;AN	a1;A$85,I;W	G,G;Q	a8;a1:D	20(I),V;A(V)(P*1),V;J	V,V;Z	a4;B	64(E),P;C	V,V;j	P,V;AA	aa;B	56(E),P;y$4,V;B(P)(V*1),X;B	8(P)(V*1),G;B	Ty7(SB),P;j	X,P;S	a9
B	E,m+0(FP)
A	F,l1+12(FP)
A	M,28a;A	N,36a;B(G),P;T$-4,M;A	M,32a;A	R,F;A$4,H;O	P
B	m+0(FP),P
K	40(P),$0;S	a3;B	32(P),F;K	E,$4;Z	a2;B	P,E;A	28a,M;A$85,I;B	F,P;W	G,G
A	l1+12(FP),F
Q	a8;a2:A	36a,G;A(G)(F*1),R;B	P,E;A	28a,M;A	G,N;B	F,P;A	32a,G
A	l1+12(FP),F
Q	a6;a3:W	E,E
A E,r0+16(FP)
c
a4:A	I,G;A(G)(P*1),G;J	G,G;S	a5;W	G,G;Q	a7;a5:T	R,G;a6:A	G,G;A(P)(G*1),G;a7:D	4(R),I;A	I,(P)(N*1);W	I,I;a8:A	F,F;A	I,(P)(F*1);A	M,80(E);A	G,E
A E,r0+16(FP)
c
a9:B	X,E;B	P,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:AE	E,E;Q	ab

TEXT ·Fn3092(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;A	80(E),N;D-16(N),R;A	R,80(E);D-8(N),R;A$0,(G)(R*1);J	M,M;AF	a0;B	E,G;A	N,X;Q	a4;a0:K	M,F;AS	a1;B	E,G;A	N,X;Q	a4;a1:A	R,92a;J	M,M;S	a2;W	M,M;Q	a3;a2:K	M,F;AF	a3;D(I)(M*2),X;D-2(X),X;A	X,X;s(X)(G*1),X;q$64512,X;D(I)(M*2),d;K	X,$55296;S	a3;A	d,X;s(X)(G*1),G;q$64512,G;K	G,$56320;AV	DL;U	DL,G;u	G,M;a3:
B	E,m+0(FP)
A	N,84a;A	M,88a;D-4(N),G;T$-8,N;W	F,F;A	I,H;A	M,P;A$-1,V;A	F,I;A	G,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;O ·gcasmFwdFn35786(SB)
B	m+0(FP),G
B	32(G),R;A	84a,X;D-4(X),d;A(d)(R*1),M;A	92a,d;A(d)(R*1),R;J	R,R;A	88a,d;A	M,g;AZ	d,g;K	R,$15;v	g,M;a4:A	X,80(G);A	M,E
A E,r0+24(FP)
c

TEXT ·Fn30949(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	340(I),H;A(H)(G*1),H;D(H)(F*4),F;A	F,F;r	G,F;D	220(I),H;A(H)(G*1),M;C(F),F;J	M,M;S	a3;D	250(I),M;r	G,M;Af(M),M;AQ	M,M;S	a0;T$212,I;A(I)(G*1),I;Q	a2;a0:D	248(I),P;r	G,P;Af(P),P;AQ	P,P;S	a1;T$216,I;A(I)(G*1),I;Q	a2;a1:
B	E,m+0(FP)
A	H,44a;B	F,48a;D	212(I),F;r	G,F;C(F),F;Ag	F,P;D	216(I),F;r	G,F;C(F),F;Ag	F,M;A	80(E),I;A	I,40a;D-16(I),F;A	F,80(E);D-4(I),F;B	M,H;BA$63,M;AW(M)(H*1),H;AW	8192(H),H;Aj$14,H;A	H,(G)(F*1);D-8(I),F;B	P,H;BA$63,P;AW(P)(H*1),H;AW	8192(H),H;Aj$14,H;A	H,(G)(F*1);T$-8,I;B E,(f);A I,8a;O ·gcasmFwdFn30833(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	40a,H;A	H,80(F);B	48a,F;A	44a,H;A	E,I;a2:A	I,(G)(H*1);Q	a4;a3:A	M,I;a4:C	I,G;Ag	F,G;B	G,F;BA$63,G;AW(G)(F*1),E;AW	32768(E),E;Aj$16,E
A E,r0+16(FP)
c

TEXT ·Fn30969(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),G;A	G,44a;T$-16,G;A	G,80(E);W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn30803(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;Z	a0;A	44a,M;A	E,H;Q	a8;a0:A	44a,F;T$-4,F;A	F,60a;B	G,E
A	l0+8(FP),I
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn30802(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a7;B	32(G),H;A	44a,M;D-4(M),P;A(P)(H*1),H;J	H,H;S	a8;D	32767(E),H;s	H,H;K	H,$2;AD	a2;A	E,48a;A	P,56a;B	G,E
A	l0+8(FP),I
A	60a,F;B E,(f);A I,8a;A F,12a;O ·Fn30830(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a7;B	32(E),G;A	56a,H;A(H)(G*1),G;J	G,G;Z	a1;A	44a,M;A	G,H;B	E,G;Q	a8;a1:A	48a,G;K	G,$32769;Z	a4;B	E,G;a2:B	G,E
A	l0+8(FP),I
W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn30803(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;Z	a3;A	44a,M;A	E,H;Q	a8;a3:B	G,E;a4:
A	l0+8(FP),I
A	l2+16(FP),F
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn30819(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;S	a6;B	32(G),F
A	l0+8(FP),I
D	32(I),H;A(H)(F*1),H
A	l2+16(FP),M
J	M,M;Z	a5
A	l1+12(FP),P
Q	ab;a5:W	E,E;Q	a9;a6:A	44a,M;A	E,H;Q	a8;a7:W	E,E
A E,r0+24(FP)
c
a8:A	M,80(G);A	H,E
A E,r0+24(FP)
c
a9:A	E,52a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn30821(SB)
B	m+0(FP),F
K	40(F),$0;S	a7;A	52a,I;J	I,I;A$0,H;A$2,I;v	I,H;B	F,G;A	44a,M;Q	a8;aa:AC	M;w	H;w	P;ab:A	H,V;U(V)(F*1),V;A	P,N;U(N)(F*1),N;K	N,V;S	ac;K	M,$1;S	aa;W	E,E;Q	a9;ac:u	N,V;A	V,E;Q	a9

TEXT ·Fn30980(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;A	H,P;B$0,(G)(P*1);D	496(I),V;A(V)(G*1),V;J	V,V;Z	a1;D	40(V),N;A(N)(G*1),N;J	N,N;S	a0;W	F,F;Q	a6;a0:
A	H,l3+20(FP)
B	G,48a;B	P,40a;z$16,F;T$36,V;A(V)(G*1),V;z$4,N;AY	F,M;A	M,36a;D(N)(V*1),F;D-16(F),F;Q	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:A	F,28a;A	V,32a;A	F,E;u	V,E;Au$4,E;A$2,I;A E,(f);A I,4a;O Hp273(SB);C 8a,E;z$4,E;A	32a,F;D(E)(F*1),G;A	G,G;B	48a,H;A(G)(H*1),G;D(E)(F*1),M;D	4(M),M;A	M,M;z$16,G;AY(H)(M*1),G;A	36a,M;K	G,M;Z	a5;AD	a3;D(E)(F*1),V;D	16(V),V;Q	a4;a3:A	F,V;a4:D(E)(F*1),F;D-16(F),F;A	28a,G;As	G,F;K	V,F;AA	a2;B	H,G
A	l3+20(FP),H
W	F,F;Q	a6;a5:D(E)(F*1),G;D	8(G),G;A	G,G;A(G)(H*1),G;B	40a,I;A	G,(H)(I*1);D(E)(F*1),F;D	12(F),F;A	F,F;A(H)(F*1),F;B	H,G
A	l3+20(FP),H
a6:D	4(H),I;A	F,(G)(I*1);Q	a1

TEXT ·Fn31028(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;D-16(M),P;A	P,80(E);D	36(I),P;A(P)(G*1),P;J	P,P;S	a0;W	F,F;Q	a8;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,60a;T$28,P;T$36,I;A	I,64a;D-4(M),V;A	V,84a;D-8(M),H;A(P)(G*1),G;A	G,56a;A	V,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn31039(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;B	32(G),H;A	60a,M;D-12(M),P;A	E,(H)(P*1);J	E,E;Z	a1;B	G,E;W	F,F;Q	a8;a1:D-4(M),V;A(V)(H*1),N;J	N,N;S	a2;B	G,E;W	F,F;Q	a8;a2:A	P,80a;A	V,76a;D-8(M),P;A(P)(H*1),F;A	F,72a;w	F;T$-12,M;B	G,E;A	56a,I;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn30775(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;A	E,68a;B	32(G),H;A	80a,P;A(P)(H*1),P;J	P,P;S	a4;A	72a,M;J	M,M;Z	a3;B	H,88a;A	76a,P;A(P)(H*1),F;A	E,I;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	68a,E
B	m+0(FP),G
B	88a,H;A	72a,M;a3:T	E,M;A	M,M;t$0,(H)(M*1);a4:
A	l0+8(FP),M
T$68,M;A(M)(H*1),M;J	M,M;Z	a5;B	G,E;A	60a,M;A	68a,F;Q	a8;a5:A	64a,M;A	M,M;A(M)(H*1),I;B	G,E;A	84a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn30820(SB)
B	m+0(FP),G
K	40(G),$0;Z	a7;a6:W	E,E
A E,r0+16(FP)
c
a7:B	G,E;A	60a,M;A	68a,F;a8:A	M,80(E);A	F,E
A E,r0+16(FP)
c

TEXT ·Fn31143(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),F;A	F,44a;D-16(F),H;A	H,80(E);D	4(I),H;A(H)(G*1),H;D	504(H),M;D	100(H),P;T$84,H;A(G)(H*1),H;A(M)(G*1),M;A(P)(G*1),P;A	P,40a;J	H,H;S	a0;D	84(M),H;A(H)(G*1),H;Q	a2;a0:T$-4,F;A	M,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn30756(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),F;J	E,E;Z	a1
A	l0+8(FP),H
D	160(H),M;A(M)(F*1),M;B	F,G;A	M,H;A	E,M
B	m+0(FP),E
Q	a3;a1:A	44a,M;D-4(M),P;A(P)(F*1),H;B	G,E
A	l0+8(FP),I
A	40a,P;B	F,G;A	M,F;a2:D	160(I),M;A	H,(G)(M*1);W	M,M;a3:A	M,48a;D	156(H),F;A(G)(F*1),F;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn30731(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G
A	l0+8(FP),H
T$160,H;A	H,52a;A(H)(G*1),H;T$156,H;A(G)(H*1),F;A	40a,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn30730(SB)
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:B	32(G),F;A	52a,I;A(I)(F*1),I
A	l0+8(FP),H
T$156,H;T$156,I;A$0,(F)(I*1);A(H)(F*1),H;A	H,(F)(I*1);A	44a,F;A	F,80(G);A	48a,E
A E,r0+16(FP)
c

TEXT ·Fn31191(SB),$56-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;D	140(I),H;A(H)(G*1),H;J	H,H;S	a0;A$6,E;Q	aa;a0:J	F,F;S	a1;A$6,E;Q	aa;a1:D	68(H),P;A(G)(P*1),P;J	P,P;S	a2;A$6,E;Q	aa;a2:A	F,P;U(G)(P*1),P;J	P,P;S	a3;A$6,E;Q	aa;a3:
B	E,m+0(FP)
A	M,l2+16(FP)
A	H,44a;T$88,H;A(H)(G*1),G;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn30744(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	ab;J	E,E;S	a4;A$6,E;Q	aa;a4:B	32(G),F;A	44a,G;T$76,G;A(G)(F*1),G;J	G,G;S	a5;A$6,E;Q	aa;a5:A	E,I;A(I)(F*1),I;z$4,I;D(G)(I*1),H;D	4(H),H;A	H,H;A(H)(F*1),H;K	H,$1;S	a6
A	l2+16(FP),H
A	H,M;A$1,(F)(M*1);D(I)(G*1),G;D	12(G),G;A	G,G;A(G)(F*1),G;D	4(H),I;A	G,(F)(I*1);Q	a8;a6:K	H,$2;S	a7
A	l2+16(FP),H
A	H,M;A$2,(F)(M*1);D(I)(G*1),G;D	12(G),G;A	G,G;A(G)(F*1),G;D	4(H),I;A	G,(F)(I*1);Q	a8;a7:K	H,$3;S	a9
A	l2+16(FP),H
A	H,M;A$3,(F)(M*1);D(I)(G*1),G;D	12(G),G;A	G,G;A(G)(F*1),G;D	4(H),I;A	G,(F)(I*1);a8:W	E,E;Q	aa;a9:A$6,E;aa:
A E,r0+24(FP)
c
ab:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn31449(SB),$0-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),E;A	I,G;r	E,G;C(G),G;A	F,P;B	G,F;Au	F,M;Au	F,H;J	M,M;AT	a0;D	104(I),G;A(E)(G*1),G;K	G,M;AF	a1;a0:J	H,H;AT	a5;D	104(I),V;A(E)(V*1),G;Q	a4;a1:J	H,H;AF	a2;A	M,H;Q	a4;a2:K	G,H;AF	a3;A	M,H;Q	a4;a3:D	116(I),V;D	112(I),N;A(E)(N*1),N;A	P,F;Au$3,P;T(E)(V*1),P;Aq	N,H;u	H,P;A	P,H;U(H)(E*1),H;A	F,P;q$7,P;A	F,V;B	P,F;z	F,H;AI$7,H;AH	a5;A	V,P;A	M,H;a4:K	H,G;AU	a5;D	116(I),G;T$112,I;A(E)(I*1),I;A	P,F;Au$3,P;T(E)(G*1),P;Aq	H,I;u	I,P;A	P,G;U(G)(E*1),I;q$7,F;A$128,H;AB	F,H;AY	H,I;t	BL,(E)(G*1);a5:
c

TEXT ·Fn31495(SB),$104-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),V;A	V,72a;D-16(V),N;A	N,80(E);D	28(I),N;A(N)(G*1),N;D	8(I),R;A	R,84a;A(R)(G*1),M;D	4(I),R;A(R)(G*1),H;A	H,76a;A	I,R;B	R,88a;A(R)(G*1),P;A	P,80a;T$-4,V;A	N,I;A$1,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn30732(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a0;B	32(G),F;B	88a,I;A	E,(F)(I*1);A	72a,H;D-4(H),M;A(F)(M*1),M;J	M,M;S	a1;A	80a,M;J	M,M;Z	a2;K	E,M;Z	a2
A	l0+8(FP),E
D	16(E),P;A(P)(F*1),P;J	P,P;AS	a2;T$20,E;A(E)(F*1),E;A	E,V;Q	a3;a0:
c
a1:A	H,80(G)
c
a2:A	84a,E;A	76a,I;A	I,(F)(E*1);Q	a1;a3:A	E,N;A(N)(F*1),R;J	R,R;Z	a4;u	M,R;T(F)(I*1),R;A	R,(F)(N*1);a4:T$4,E;D(V)(P*4),N;K	N,E;AN	a3;Q	a2

TEXT ·Fn31617(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;J	F,F;AU	a1;A	M,H;A$0,(G)(H*1);D	8(M),H;A$0,(G)(H*1);D	4(M),H;A(H)(G*1),H;J	H,H;AS	a0;z$2,H;J	H,H;Z	a0;D	12(M),P;A(P)(G*1),I;W	F,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);a0:W	E,E
A E,r0+24(FP)
c
a1:
B	E,m+0(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	I,H;A(H)(G*1),G;A	G,48a;A	M,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn31601(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;A	48a,H;Av$28,H,H
A	l1+12(FP),P
K	P,H;AF	a5;J	E,E;S	a5;B	32(G),H
A	l2+16(FP),V
A	V,N;A(N)(H*1),M;A	P,R;Aj$1,R;A$2454267027,X;Ag	X,R;Aj$35,R;Av$28,R,X;u	X,P;J	P,P;Ac	R12B;U	R12B,X;T	R,X;u	X,M;J	M,M;AS	a2;z$2,M;J	M,M;Z	a2;B	H,72a;B	N,64a;A	P,52a;B	R,56a;D	12(V),P;A(P)(H*1),H;D(H)(X*4),I;B	G,E;W	F,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);B	72a,H;A	52a,P
A	l2+16(FP),V
B	64a,N;B	56a,R;a2:D	12(V),G;A(G)(H*1),I;D(I)(R*4),I;A	I,I;C	P,F;A$-1,M;z	F,M;C	M,M;NOTQ	M;q	M,(H)(I*1);A(N)(H*1),I;J	I,I;AS	a3;A(G)(H*1),F;D(F)(I*4),F;D-4(F),F;D	1(I),G;Q	a9;a3:S	a7;Q	a6;a4:W	E,E
A E,r0+24(FP)
c
a5:
A E,r0+24(FP)
c
a6:D	8(V),F;A$0,(H)(F*1);a7:W	E,E;Q	a5;a8:T$-4,F;a9:A	F,I;A(H)(I*1),I;J	I,I;S	a7;D-2(G),I;A	I,(H)(N*1);AC	G;K	G,$1;AU	a8;Q	a6

TEXT ·Fn3214(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;A	80(E),G;A	G,56a;D-16(G),H;A	H,64a;A	H,80(E);T$-4,G;A	G,68a;A$0,(F)(G*1);W	I,I;B E,(f);A I,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G
A	l0+8(FP),P
D	28(P),V;A(V)(G*1),I;D	24(P),V;U(G)(V*1),V;B	·_consts+280(SB),N;A(N)(G*1),N;A	56a,R;D-12(R),X;A	N,(G)(X*1);A	64a,H;A	H,N;T$-4,R;A	R,(G)(N*1);D	16(P),G;K	V,$8;A$0,F;Ad	G,F;A$9242667,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;Z	a3;B	32(G),F;A	68a,H;A(F)(H*1),H;A(H)(F*1),I;A	I,60a;T$-32,I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G;A	60a,H;T$-24,H;A	H,H;A(H)(G*1),I;J	I,I;S	a0;W	I,I;A$8656298,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a1;Q	a3;a0:B E,(f);A I,8a;O ·gcasmFwdFn33816(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),G
A	l1+12(FP),I
T$8,I;J	E,E;A$2,E;A$3,H;v	H,E;A	E,(G)(I*1);B	F,G;a3:A	56a,E;A	E,80(G)
c

TEXT ·Fn32431(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;A	80(E),H;A	H,52a;D-112(H),P;A	P,80(E);D	56(I),P;U(P)(G*1),V;K	V,$1;S	a0
A	F,l1+12(FP)
A	P,60a;D	48(I),F;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),G;A	60a,H;t$0,(G)(H*1)
A	l1+12(FP),F
A	l0+8(FP),I
A	52a,H
A	l2+16(FP),M
a0:D	44(I),P;A$0,(G)(P*1);D	32(I),P;A$0,(G)(P*1);D	24(I),P;B$0,(G)(P*1);D	48(I),P;B$0,(G)(P*1);D	8(I),P;B$0,(G)(P*1);D	16(I),P;AK$0,(G)(P*1);D-88(H),I;A	I,56a;D-80(H),P;A	P,60a;t$0,(G)(P*1);D-84(H),P;A$34,(G)(P*1);A	I,P;B	P,64a;D-76(H),V;A	V,(G)(P*1);D-28(H),P;D-4(H),V;t$0,(G)(V*1);D-12(H),V;B$8927,(G)(V*1);D-20(H),N;B$11884901889,R;B	R,(G)(N*1);A	P,P;B$4294967291705032713,N;B	N,(G)(P*1);D-16(H),P;A$3,(G)(P*1);A$0,(G)(V*1);A	F,P;B(G)(P*1),P;D-96(H),V;B	P,(G)(V*1);D-104(H),V;B	P,(G)(V*1);D-104(H),F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32751(SB)
B	m+0(FP),E
K	40(E),$0;S	a2
A	l0+8(FP),I
A	56a,F
A	l2+16(FP),M
B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32411(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),F;A	60a,G;U(G)(F*1),G;J	G,G;Z	a1;B	64a,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;S	a2;B	F,E;a1:A	52a,F;A	F,80(E)
c
a2:
c

TEXT ·Fn32533(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a9;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),H;D-32(P),M;A	M,80(E);D	4(I),M;A$25856612,(H)(M*1);A	I,M;A$25856588,(H)(M*1);D	264(I),M;A(M)(H*1),M;J	M,M;Z	a1;A	M,P;A(P)(H*1),P;T$4,P;r	P,H;C(H),H;B	64(E),P;j	P,H;AA	a8;B	56(E),P;y$4,H;B(P)(H*1),V;B	8(P)(H*1),G;B	Ty4(SB),H;j	V,H;S	a7;B(G),F;A	M,I;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a4
A	l0+8(FP),I
a1:T$24,I;B E,(f);A I,8a;O ·gcasmFwdFn32448(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),F
A	l0+8(FP),G
D	20(G),H;A(H)(F*1),I;J	I,I;Z	a2;D-4(I),H;A	H,M;A(M)(F*1),F;J	F,F;Z	a3;A	I,60a;A	H,52a;z$6,F;D(F)(I*1),F;D-64(F),F;Q	a6;a2:T$32,80(E);A	G,E
A E,r0+16(FP)
c
a3:A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;S	a4;B	F,E
A	l0+8(FP),G
Q	a2;a4:W	E,E
A E,r0+16(FP)
c
a5:A	56a,H;T$-64,H;B	F,E;A	H,F;a6:A	F,56a;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;A	60a,G;K	E,G;S	a5;B	F,E;A	52a,H;Q	a3;a7:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn32534(SB),$72-12
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a9;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),H;D-32(P),M;A	M,80(E);D	4(I),M;A$25856612,(H)(M*1);A	I,M;A$25856588,(H)(M*1);D	264(I),M;A(M)(H*1),M;J	M,M;Z	a1;A	M,P;A(P)(H*1),P;T$4,P;r	P,H;C(H),H;B	64(E),P;j	P,H;AA	a8;B	56(E),P;y$4,H;B(P)(H*1),V;B	8(P)(H*1),G;B	Ty4(SB),H;j	V,H;S	a7;B(G),F;A	M,I;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a3
A	l0+8(FP),I
a1:T$24,I;B E,(f);A I,8a;O ·gcasmFwdFn32448(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),F
A	l0+8(FP),I
D	20(I),G;A(G)(F*1),G;J	G,G;Z	a2;D-4(G),H;A	H,M;A(M)(F*1),F;J	F,F;Z	a4;A	G,60a;A	H,52a;z$6,F;D(F)(G*1),F;D-64(F),F;Q	a6;a2:B E,(f);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;S	a3;T$32,80(F)
c
a3:
c
a4:A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;S	a3
A	l0+8(FP),I
Q	a2;a5:A	56a,H;T$-64,H;B	F,E;A	H,F;a6:A	F,56a;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;A	60a,G;K	E,G;S	a5;B	F,E;A	52a,H;Q	a4;a7:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn32535(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a9;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),H;D-32(P),M;A	M,80(E);A	I,M;A$25856612,(H)(M*1);D-4(I),M;A	M,52a;A	M,P;A$25856588,(H)(P*1);D	260(I),P;A(P)(H*1),P;J	P,P;Z	a1;A	P,V;A(V)(H*1),V;T$4,V;r	V,H;C(H),H;B	64(E),V;j	V,H;AA	a8;B	56(E),V;y$4,H;B(V)(H*1),N;B	8(V)(H*1),G;B	Ty4(SB),H;j	N,H;S	a7;B(G),F;A	P,I;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a4
A	l0+8(FP),I
a1:T$20,I;B E,(f);A I,8a;O ·gcasmFwdFn32448(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),F
A	l0+8(FP),G
T$16,G;A(G)(F*1),I;J	I,I;Z	a2;D-4(I),G;A	G,H;A(H)(F*1),F;J	F,F;Z	a3;A	I,60a;A	G,48a;z$6,F;D(F)(I*1),F;D-64(F),F;Q	a6;a2:T$32,80(E);A	52a,E
A E,r0+16(FP)
c
a3:A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;S	a4;B	F,E;Q	a2;a4:W	E,E
A E,r0+16(FP)
c
a5:A	56a,H;T$-64,H;B	F,E;A	H,F;a6:A	F,56a;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;A	60a,G;K	E,G;S	a5;B	F,E;A	48a,G;Q	a3;a7:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn32645(SB),$136-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),X;A	X,88a;D-16(X),d;A	d,80(E);D-4(X),d;A$0,(G)(d*1);D	16(I),d;A	d,124a;D	24(I),g;A	g,120a;A(g)(G*1),F;D	252(I),H;A	H,116a;A(d)(G*1),M;A(H)(G*1),P;K	F,$2;AU	a0;J	F,F;Z	a1;K	F,$1;Z	a2;K	F,$2;S	ag;W	F,F;Q	a6;a0:K	F,$4;AU	a3;K	F,$3;S	a2;a1:K	P,$4;AD	ag;A$25859076,F;Q	a5;a2:K	P,$4;AD	ag;A$25859080,F;Q	a5;a3:K	F,$6;AU	a4;K	P,$4;AD	ag;A$25859084,F;Q	a5;a4:T$-7,F;K	F,$1;AN	ag;K	P,$4;AD	ag;A$25859088,F;a5:T	P,F;A	F,F;U(F)(G*1),F;a6:
B	E,m+0(FP)
A	I,l0+8(FP)
D	29(I),X;A	X,112a;U(X)(G*1),H;D	256(I),X;A	X,108a;A(X)(G*1),P;D	28(I),X;A	X,104a;U(X)(G*1),V;D	264(I),R;A	R,96a;A	M,I;A	F,M;W	N,N;A$1,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;A R,36a;O ·gcasmFwdFn32683(SB)
B	m+0(FP),E
K	40(E),$0;S	af
A	l0+8(FP),F
T$8,F;A	F,92a;A	88a,M;T$-4,M;A	M,100a;A	96a,I;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32358(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	af;A	E,84a;B	32(G),X;A	120a,d;A(d)(X*1),d;A	124a,g;A(g)(X*1),I;A	116a,g;A(g)(X*1),g;K	d,$2;AU	a7;J	d,d;Z	a8;K	d,$1;Z	a9;K	d,$2;S	ae;W	d,d;Q	ad;a7:K	d,$4;AU	aa;K	d,$3;S	a9;a8:K	g,$4;AD	ae;A$25859076,F;Q	ac;a9:K	g,$4;AD	ae;A$25859080,F;Q	ac;aa:K	d,$6;AU	ab;K	g,$4;AD	ae;A$25859084,F;Q	ac;ab:T$-7,d;K	d,$1;AN	ae;K	g,$4;AD	ae;A$25859088,F;ac:D(F)(g*1),d;A	d,d;U(d)(X*1),d;ad:A	112a,g;U(g)(X*1),H;A	108a,g;A(g)(X*1),P;A	104a,g;U(g)(X*1),V;B	G,E;W	F,F;A	d,M;A	F,N;A	96a,R;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;A R,36a;O ·gcasmFwdFn32683(SB)
B	m+0(FP),E
K	40(E),$0;S	af;A	96a,I;A	92a,F;A	100a,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn32358(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	af;A	88a,F;A	F,80(G);A	84a,F;T	F,E
A E,r0+16(FP)
c
ae:O Hp5(SB);Q	ai;af:W	E,E
A E,r0+16(FP)
c
ag:O Hp5(SB);ah:AE	E,E;Q	ah;ai:Q	ai

TEXT ·Fn3268(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,56a;D-16(H),P;A	P,80(E);D-4(H),P;A	P,76a;A$0,(G)(P*1);B	·_consts+288(SB),V;A(G)(V*1),G;J	G,G;S	a0;T$-4,H;W	I,I;A	I,F;A	F,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·Fn34893(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),H;r	·_consts+288(SB),H;A	E,(H);A	56a,H;A	E,G
B	m+0(FP),E
a0:D-4(H),F;A	F,72a;A	G,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn33843(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),P;A	76a,V;A(P)(V*1),P;J	P,P;AS	a1;A$-1,E;Q	a5;a1:A	E,68a;A	E,I
A	l0+8(FP),F
A	l1+12(FP),M
A	72a,H;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn34894(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A	68a,I;B E,(f);A I,8a;O ·gcasmFwdFn34897(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;K	E,$-1;Z	a2;W	E,E;Q	a7;a2:W	E,E;Q	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:A	E,60a;B	F,E;A	68a,I;B E,(f);A I,8a;O ·gcasmFwdFn32794(SB)
B	m+0(FP),F
K	40(F),$0;S	a3;B	F,G;A	60a,E;a5:A	56a,F;A	F,80(G)
A E,r0+16(FP)
c
a6:A	G,E;a7:A	E,64a;B	F,E;A	68a,I;B E,(f);A I,8a;O ·gcasmFwdFn34897(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;A	64a,G;w	G;K	E,$-1;S	a6;A	G,E;Q	a4

TEXT ·Fn32819(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	32(I),H;A(H)(G*1),M;D	12(I),P;A(G)(P*1),V;K	V,M;AU	a5;J	M,M;AS	a5
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,76a;A	M,60a;A	P,72a;A	M,I;z$3,I;B E,(f);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),G;J	E,E;S	a0
A	l1+12(FP),F
A	l0+8(FP),I
A	76a,H;Q	a5;a0:A	E,56a
A	l0+8(FP),H
D	8(H),P;A	P,68a;A	72a,V;A(V)(G*1),N;A	60a,R;D(R)(R*1),M;A	M,52a;A(P)(G*1),I;K	N,R;AZ	R,N;K	N,M;A	M,R;An	N,R;z$2,R;J	R,R;Z	a1;B	G,80a;A	I,48a;A	R,M;A	E,G;B	F,E;A	I,H;A	G,I;A	H,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	56a,E
B	m+0(FP),F
B	80a,G;A	48a,I
A	l0+8(FP),H
A	52a,M;A	68a,P;A	72a,V;a1:D	16(H),N;U(G)(N*1),R;J	R,R;Z	a4;A	N,64a;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:
c
a3:B	32(F),G;A	56a,E
A	l0+8(FP),H
A	52a,M;A	68a,P;A	72a,V;A	64a,N;a4:t$1,(G)(N*1);A	M,(G)(V*1);A	E,(G)(P*1)
A	l1+12(FP),F
A	H,I;A	76a,H;a5:A(G)(H*1),E;D	1(E),M;A	M,(G)(H*1);T$8,I;A(G)(I*1),I;D(I)(E*4),E;A	E,E;A	F,(G)(E*1)
c

TEXT ·Fn32820(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(H)(G*1),M;D	8(I),P;A(G)(P*1),V;K	V,M;AU	a5;J	M,M;AS	a5
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,76a;A	M,60a;A	P,72a;A	M,I;z$3,I;B E,(f);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),G;J	E,E;S	a0
A	l1+12(FP),F
A	l0+8(FP),I
A	76a,H;Q	a5;a0:A	E,56a
A	l0+8(FP),H
D	4(H),P;A	P,68a;A	72a,V;A(V)(G*1),N;A	60a,R;D(R)(R*1),M;A	M,52a;A(P)(G*1),I;K	N,R;AZ	R,N;K	N,M;A	M,R;An	N,R;z$2,R;J	R,R;Z	a1;B	G,80a;A	I,48a;A	R,M;A	E,G;B	F,E;A	I,H;A	G,I;A	H,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	56a,E
B	m+0(FP),F
B	80a,G;A	48a,I
A	l0+8(FP),H
A	52a,M;A	68a,P;A	72a,V;a1:D	12(H),N;U(G)(N*1),R;J	R,R;Z	a4;A	N,64a;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:
c
a3:B	32(F),G;A	56a,E
A	l0+8(FP),H
A	52a,M;A	68a,P;A	72a,V;A	64a,N;a4:t$1,(G)(N*1);A	M,(G)(V*1);A	E,(G)(P*1)
A	l1+12(FP),F
A	H,I;A	76a,H;a5:A(G)(H*1),E;D	1(E),M;A	M,(G)(H*1);T$4,I;A(G)(I*1),I;D(I)(E*4),E;A	E,E;A	F,(G)(E*1)
c

TEXT ·Fn32849(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	8(I),H;A(H)(G*1),M;D	16(I),P;A(G)(P*1),V;K	V,M;AU	a5;J	M,M;AS	a5
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	H,76a;A	M,60a;A	P,72a;A	M,I;z$3,I;B E,(f);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),G;J	E,E;S	a0
A	l1+12(FP),F
A	l0+8(FP),I
A	76a,H;Q	a5;a0:A	E,56a
A	l0+8(FP),H
D	12(H),P;A	P,68a;A	72a,V;A(V)(G*1),N;A	60a,R;D(R)(R*1),M;A	M,52a;A(P)(G*1),I;K	N,R;AZ	R,N;K	N,M;A	M,R;An	N,R;z$2,R;J	R,R;Z	a1;B	G,80a;A	I,48a;A	R,M;A	E,G;B	F,E;A	I,H;A	G,I;A	H,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	56a,E
B	m+0(FP),F
B	80a,G;A	48a,I
A	l0+8(FP),H
A	52a,M;A	68a,P;A	72a,V;a1:D	20(H),N;U(G)(N*1),R;J	R,R;Z	a4;A	N,64a;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:
c
a3:B	32(F),G;A	56a,E
A	l0+8(FP),H
A	52a,M;A	68a,P;A	72a,V;A	64a,N;a4:t$1,(G)(N*1);A	M,(G)(V*1);A	E,(G)(P*1)
A	l1+12(FP),F
A	H,I;A	76a,H;a5:A(G)(H*1),E;D	1(E),M;A	M,(G)(H*1);T$12,I;A(G)(I*1),I;D(I)(E*4),E;A	E,E;A	F,(G)(E*1)
c

TEXT ·Fn32948(SB),$64-12
L
B m+0(FP),E
B	32(E),F;A	80(E),G;D-160(G),H;A	H,80(E);B	·_consts+1616(SB),H;A(F)(H*1),H;K	H,$2;Z	a3
B	E,m+0(FP)
A	G,44a;A$28248148,I;B E,(f);A I,8a;O ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),G;J	E,E;S	a0;B	F,E;B	G,F;A	44a,G;Q	a3;a0:B	·_consts+1624(SB),H;t$1,(G)(H*1);A	44a,I;D-152(I),H;A	H,52a;D-128(I),M;B$0,(G)(M*1);D-132(I),M;t$0,(G)(M*1);D-140(I),M;B$4294967321,P;B	P,(G)(M*1);D-120(I),M;B$0,(G)(M*1);D-112(I),M;B$0,(G)(M*1);D-104(I),M;B$4785074604081152,P;B	P,(G)(M*1);D-144(I),M;D-100(I),P;A	P,(G)(M*1);D-148(I),M;A$26253776,(G)(M*1);A	H,M;A$26253720,(G)(M*1);A$-156,E;Q	a2;a1:B	32(E),M;D	2(G),P;B	E,F;A	52a,H;A	P,E;B	M,G;a2:A	E,48a;B	·_consts+1632(SB),M;T	E,M;r	M,G;Af(G),G;B	F,E;A	H,I;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35407(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a4;A	48a,G;K	G,$-2;S	a1;A	52a,I;B E,(f);A I,8a;O ·gcasmFwdFn35419(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;A	E,I;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn35455(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),G;r	·_consts+1640(SB),G;A	E,(G);B	F,E;A$13,I;A$21295,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn33793(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A	52a,I;B E,(f);A I,8a;O ·gcasmFwdFn35414(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a4;A$28248148,I;B E,(f);A I,8a;O ·gcasmFwdFn35371(SB)
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),G;B	F,E;B	G,F;A	44a,G;a3:r	·_consts+1640(SB),F;A(F),F;A	G,80(E);A	F,E
A E,r0+8(FP)
c
a4:W	E,E
A E,r0+8(FP)
c

TEXT ·Fn32960(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AJ	AL,(E);A$52,I;B E,(f);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),G;J	E,E;Z	a2
A	l1+12(FP),H
A	H,P;A(G)(P*1),V;A	E,N;A	V,(G)(N*1);D	4(H),R;A(R)(G*1),X;D	4(E),d;A	X,(G)(d*1);D	8(H),d;U(G)(d*1),g;D	8(E),I;t	R15B,(G)(I*1);D	12(H),g;K	V,g;S	a0;D	12(E),I;A	I,(G)(N*1);D(X)(X*2),M;z$2,M;J	M,M;Z	a1;A	E,52a;B	G,56a;B	F,E;A	g,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	52a,E;B	56a,G
A	l1+12(FP),H
Q	a1;a0:t$0,(G)(d*1);A$3,(G)(R*1);A	g,(G)(P*1);a1:
A	l0+8(FP),F
A	F,F;A	E,(G)(F*1);D	48(H),F;A(G)(F*1),F;T$48,E;A	F,(G)(E*1)
c
a2:
A	l0+8(FP),E
A	E,E;A$0,(G)(E*1)
A	l2+16(FP),E
A	E,E;A(G)(E*1),F;J	F,F;AU	a3;A$7,(G)(E*1);a3:
c
a4:
c

TEXT ·Fn33010(SB),$56-32
L
B m+0(FP),E
C l0+8(FP),I
l l1+16(FP),X0
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	ai;a0:
B	E,m+0(FP)
B	32(E),H;D-32(P),M;A	M,80(E);D	8(I),M;A(H)(M*1),M;J	M,M;S	a8
A	I,l0+8(FP)
l	X0,l1+16(FP)
D	24(I),M;A	M,44a;A(M)(H*1),P;D	80(P),V;A(V)(H*1),V;J	V,V;Z	a1;A	V,N;A(N)(H*1),N;T$56,N;r	N,H;C(H),H;B	64(E),N;j	N,H;AA	ah;B	56(E),N;y$4,H;B(H)(N*1),R;B	8(H)(N*1),G;B	Ty6(SB),H;j	R,H;S	ag;A	P,40a;B(G),F;A	V,I;n$-16;O	F;n$16
B	m+0(FP),F
K	40(F),$0;S	a5;B	32(F),H;J	E,E;S	a3;B	F,E
A	l0+8(FP),I
A	44a,M;A	40a,P
l	l1+16(FP),X0
a1:T$84,P;A(P)(H*1),P;J	P,P;S	a2;W	F,F;Q	a4;a2:A	P,V;A(H)(V*1),V;T$56,V;r	V,H;C(H),H;B	64(E),V;j	V,H;AA	af;B	56(E),V;y$4,H;B(H)(V*1),N;B	8(H)(V*1),G;B	Ty6(SB),H;j	N,H;S	ae;B(G),F;A	P,I;n$-16;O	F;n$16
B	m+0(FP),F
K	40(F),$0;S	a5;B	32(F),H
A	l0+8(FP),I
A	44a,M
l	l1+16(FP),X0
A	E,F
B	m+0(FP),E
Q	a4;a3:B	F,E
A	l0+8(FP),I
A	44a,M
l	l1+16(FP),X0
A$1,F;a4:J	F,F;S	a8;A(H)(M*1),M;T$88,M;A(H)(M*1),M;A	M,P;A(H)(P*1),P;T$136,P;r	P,H;C(H),H;B	64(E),P;j	P,H;AA	ad;B	56(E),P;y$4,H;B(H)(P*1),V;B	8(H)(P*1),G;B	Ty6(SB),H;j	V,H;S	ac;B(G),F;A	M,I;n$-16;O	F;n$16
B	m+0(FP),F
K	40(F),$0;Z	a6;a5:AR	X0,X0
l X0,r0+24(FP)
c
a6:B	32(F),G;K	E,$1;Z	a7
A	l0+8(FP),E
T$16,E;B(E)(G*1),E;AR	X1,X1;Ah	E,X1
l	l1+16(FP),X2
Ak	X1,X2;Q	ab;a7:B	F,E
A	l0+8(FP),I
l	l1+16(FP),X0
B	G,H;a8:D	16(I),F;B(H)(F*1),F;AR	X1,X1;Ah	F,X1;Ak	X1,X0;U	Sse41(SB),F;J	F,F;Z	a9;ROUNDSD$1,X0,X1;Q	aa;a9:l X0,(f);O ·gcasmMathFloor(SB);l 8a,X0
B	m+0(FP),E
Aa	X0,X1;aa:B	E,F;Aa	X1,X2;ab:T$32,80(F);Aa	X2,X0
l X0,r0+24(FP)
c
ac:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);af:O	Tbnd(SB);ag:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ah:O	Tbnd(SB);ai:Q	ai

TEXT ·Fn33053(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
A	80(E),G;A	G,52a;T$-64,G;A	G,64a;A	G,80(E);T$12,I;A	I,60a;A	M,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35527(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),G
A	l0+8(FP),H
D	20(H),M;A(M)(G*1),M;T$16,H;A	H,68a;r	H,G;Af(G),F;A	F,G;AB$5,G;J	F,F;An	M,G;A	60a,I;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35564(SB)
B	m+0(FP),E
K	40(E),$0;S	a6
A	l4+24(FP),G
A	G,H;q$192,G;B	32(E),P;K	G,$192;S	a3;A	H,G;q$15,H;K	H,$10;S	a0
A	l1+12(FP),H
D	4(H),V;AB$11,G;q$2097148,G;T(P)(V*1),G;A	G,G;A(G)(P*1),G;Q	a4;a0:K	H,$11;S	a1
A	l1+12(FP),H
D	4(H),V;A(P)(V*1),V;A(V)(P*1),G;Q	a4;a1:K	H,$13;S	a2;A$-1,H;Q	a3;a2:A	G,H;a3:A	H,G
A	l1+12(FP),H
a4:A	G,M;q$207,G;K	G,$201;S	a5;D	12(H),G;AB$12,M;q$1048574,M;T(P)(G*1),M;T$4,M
A	l0+8(FP),I
A	l3+20(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn33052(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),P;a5:
A	l0+8(FP),G
T$8,G;A(G)(P*1),G;A	G,48a;A	64a,I;A	60a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;A	E,56a;A	E,I
A	l3+20(FP),F
B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35532(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;A	48a,I;A	E,F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35440(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;A	56a,I;B E,(f);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a7;a6:
c
a7:B	32(F),E;A	68a,G;s(E)(G*1),I;A	I,H;q$30,I;J$1,H;A$2,H;v	H,I;AK	I,(E)(G*1);A	52a,E;A	E,80(F)
c

TEXT ·Fn33068(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),M
B	32(E),G;D	8(I),H;A$10,(G)(H*1);A	I,P;B	F,(G)(P*1);AQ	F,F;AS	a6
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,l2+24(FP)
A	H,52a;B	P,64a;AR	X0,X0;Ah	F,X0;B E,(f);l X0,8a;O ·gcasmFwdFn37880(SB);l 16a,X0;l	X0,56a
B	m+0(FP),E
B	32(E),F;A	52a,G;A(G)(F*1),F;AR	X0,X0;Ar	F,X0;B E,(f);l X0,8a;O ·gcasmFwdFn37880(SB);l 16a,X0;l	56a,X1;Ak	X0,X1;AG	X1,X1;S	a0;JPC	a1;a0:W	P,P;Q	a4;a1:l	·gcf64_c1e0000000000000(SB),X0;AG	X1,X0;AH	a2;A$-2147483648,P;Q	a4;a2:l	·gcf64_41e0000000000000(SB),X0;AG	X0,X1;AH	a3;A$2147483647,P;Q	a4;a3:BC	X1,P;a4:
B	m+0(FP),E
B	32(E),V;A	52a,N;A(N)(V*1),R;D	1(P),X;J	R,R;Z	a5;s	X,d;AB$1,d;A	R,R;J$1,X;A$1,g;CMOVQNE	R,g;J	d,d;S	ai;Q	ag;a5:W	F,F;Q	a8;a6:D	12(I),E;AK$0,(G)(E*1);a7:
c
a8:B	64a,R;B(V)(R*1),R
A	l0+8(FP),d
D	12(d),g;D	80(d),G;j	R,F;An	P,X;AK	X,(V)(g*1);A(G)(V*1),I;J	I,I;Z	a9;A	I,P;A(P)(V*1),P;T$16,P;r	V,P;C(P),P;B	64(E),R;A(N)(V*1),F;j	R,P;AA	af;B	56(E),V;y$4,P;B(P)(V*1),R;B	8(P)(V*1),G;B	Ty12(SB),P;j	R,P;S	ae;A	g,48a;B(G),P;Af	X,M
A	l2+24(FP),H
n$-24;O	P;n$24
B	m+0(FP),E
K	40(E),$0;S	aa;B	32(E),V;A	52a,N
A	l0+8(FP),d
A	48a,g;a9:D	84(d),P;A(P)(V*1),I;J	I,I;Z	a7;A	I,P;A(V)(P*1),P;T$16,P;r	V,P;C(P),P;B	64(E),R;A(V)(N*1),F;r	g,V;j	R,P;AA	ad;B	56(E),N;y$4,P;B(P)(N*1),R;B	8(P)(N*1),G;B	Ty12(SB),P;j	R,P;S	ac;Af(V),M;B(G),P
A	l2+24(FP),H
n$-24;O	P;n$24
B	m+0(FP),P
K	40(P),$0;Z	ab;aa:
c
ab:
c
ac:B	R,E;B	P,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	R,E;B	P,I;B	Ty1(SB),F;O	Tsig(SB);af:O	Tbnd(SB);ag:B	g,F;Q	a8;ah:A	F,N;ai:Ag	R,R;A	d,F;AB$1,d;q$32767,d;J$1,F;A	N,F;A$1,N;CMOVQNE	R,N;Ag	N,g;J	d,d;S	ah;A	F,N;Q	ag

TEXT ·Fn33144(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,48a;D-16(M),H;A	H,80(E);D	28(F),H;A(H)(G*1),H;D	16(F),P;B(G)(P*1),P;D	48(I),V;A$0,(G)(V*1);D	40(I),V;B$0,(G)(V*1);D	32(I),V;B$0,(G)(V*1);D	12(I),V;A$0,(G)(V*1);D	4(I),V;B$0,(G)(V*1);D	24(I),V;A$0,(G)(V*1);A	I,V;A$25875116,(G)(V*1);D	16(I),V;B	P,(G)(V*1);D	28(I),P;A	H,(G)(P*1);D	52(F),H;A(H)(G*1),H;D	52(I),P;A	P,52a;A	H,(G)(P*1);D-4(M),H;A$0,(G)(H*1);T$-4,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn33145(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G;A	52a,H;A(G)(H*1),G;J	G,G;AT	a0
A	l0+8(FP),I
T$56,I
A	l1+12(FP),F
T$56,F;A$768,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB)
B	m+0(FP),E
a0:A	48a,F;A	F,80(E)
A	l0+8(FP),E
A E,r0+16(FP)
c
a1:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn33312(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	af;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),H;D-32(P),M;A	M,80(E);A	I,M;A$25880088,(H)(M*1);D	80(I),M;A(M)(H*1),P;J	P,P;Z	a1;A	P,V;A(V)(H*1),V;T$4,V;r	V,H;C(H),H;B	64(E),V;j	V,H;AA	ae;B	56(E),V;y$4,H;B(H)(V*1),N;B	8(H)(V*1),G;B	Ty4(SB),H;j	N,H;S	ad;A	M,52a;B(G),F;A	P,I;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),H
A	l0+8(FP),I
A	52a,M;a1:A$0,(H)(M*1);D	68(I),M;A(M)(H*1),P;J	P,P;Z	a2;A	P,V;A(H)(V*1),V;T$4,V;r	V,H;C(H),H;B	64(E),V;j	V,H;AA	ac;B	56(E),V;y$4,H;B(H)(V*1),N;B	8(H)(V*1),G;B	Ty4(SB),H;j	N,H;S	ab;A	M,52a;B(G),F;A	P,I;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),H
A	l0+8(FP),I
A	52a,M;a2:A$0,(H)(M*1);D	72(I),M;A(M)(H*1),P;J	P,P;Z	a3;A	P,V;A(H)(V*1),V;T$4,V;r	V,H;C(H),H;B	64(E),V;j	V,H;AA	aa;B	56(E),V;y$4,H;B(H)(V*1),N;B	8(H)(V*1),G;B	Ty4(SB),H;j	N,H;S	a9;A	M,52a;B(G),F;A	P,I;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),H;A	52a,M;A$0,(H)(M*1)
A	l0+8(FP),I
a3:D	76(I),M;A(M)(H*1),P;J	P,P;Z	a4;A	P,V;A(H)(V*1),V;T$4,V;r	V,H;C(H),H;B	64(E),V;j	V,H;AA	a8;B	56(E),V;y$4,H;B(H)(V*1),N;B	8(H)(V*1),G;B	Ty4(SB),H;j	N,H;S	a7;A	M,52a;B(G),F;A	P,I;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),F;A	52a,G;A$0,(F)(G*1)
A	l0+8(FP),I
a4:B E,(f);A I,8a;O ·gcasmFwdFn33564(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a6;a5:W	E,E
A E,r0+16(FP)
c
a6:T$32,80(F)
A E,r0+16(FP)
c
a7:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn334(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	12(F),H;D	12(I),M;U(M)(G*1),M;U(H)(G*1),H;K	M,$1;S	a4;AI$0,H;AH	a0;A$-1,F;Q	a8;a0:A	F,H;B(G)(H*1),H;A	I,M;B(G)(M*1),M;j	M,H;AA	a1;A$-1,F;Q	a8;a1:AD	a2;A$1,F;Q	a8;a2:T$8,F;A(G)(F*1),F;T$8,I;A(G)(I*1),G;K	G,F;AA	a3;A$-1,F;Q	a8;a3:BF	CL;U	CL,E
A E,r0+16(FP)
c
a4:AI$0,H;AD	a5;A$1,F;Q	a8;a5:A	I,H;B(G)(H*1),H;A	F,M;B(G)(M*1),M;j	M,H;AN	a9;AD	a6;A$1,F;Q	a8;a6:T$8,I;A(G)(I*1),I;T$8,F;A(G)(F*1),F;K	F,I;AA	a7;A$-1,F;Q	a8;a7:BF	CL;U	CL,F;a8:A	F,E
A E,r0+16(FP)
c
a9:A$-1,E
A E,r0+16(FP)
c

TEXT ·Fn33539(SB),$0-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;D	4(I),F;A(F)(E*1),G;A	I,H;A(E)(H*1),H;D	8(H),M;A(E)(M*1),M;D	4(H),P;r	E,P;Af(P),P;A	P,V;AB$5,P;J	V,V;An	M,P;K	G,P;AH	a0;A$65535,R;Q	a3;a0:D	16(H),M;A(M)(E*1),M;AI$1,V;AD	a1;D	6(H),N;Q	a2;a1:A	M,N;a2:D(N)(G*2),N;A	N,N;s(N)(E*1),N;A	N,R;q$64512,N;K	N,$55296;S	a3;T$8,I;A(E)(I*1),I;D	1(G),N;K	I,N;AU	a4;a3:A	R,I;q$63488,R;K	R,$55296;A$-1,H;Ad	H,I;Q	a9;a4:K	G,P;AH	a5;A$65535,H;Q	a8;a5:AI$1,V;AD	a6;D	6(H),M;a6:D(M)(G*2),I;A	I,I;s(I)(E*1),I;A	I,H;q$63488,I;K	I,$55296;S	a8;AI$10,H;AH	a7;K	P,N;Z	a8;D(M)(G*2),I;D	2(I),I;A	I,I;s(I)(E*1),I;A	I,M;q$64512,I;K	I,$56320;S	a8;z$10,H;D(H)(M*1),I;D-56613888(I),I;Q	a9;a7:J	G,G;AS	a8;D(M)(G*2),I;D-2(I),I;A	I,I;s(I)(E*1),I;A	I,M;q$64512,I;K	I,$55296;S	a8;z$10,M;D(M)(H*1),I;D-56613888(I),I;A	I,H;a8:A	H,I;a9:K	I,$65536;A$2,I;A$1,H;As	H,I;T	I,G;A	G,(E)(F*1)
c

TEXT ·Fn3357(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;A	80(E),G;A	G,56a;D-16(G),H;A	H,64a;A	H,80(E);T$-4,G;A	G,68a;A$0,(F)(G*1);W	I,I;B E,(f);A I,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G
A	l0+8(FP),P
D	28(P),V;A(V)(G*1),I;D	24(P),V;U(V)(G*1),V;B	·_consts+296(SB),N;A(N)(G*1),N;A	56a,R;D-12(R),X;A	N,(G)(X*1);A	64a,H;A	H,N;T$-4,R;A	R,(G)(N*1);D	16(P),G;K	V,$8;A$0,F;Ad	G,F;A$9242667,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;Z	a2;B	32(G),F;A	68a,H;A(F)(H*1),H;A(H)(F*1),I;A	I,60a;T$-16,I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G;A	60a,H;T$-8,H;A	H,H;A(H)(G*1),H;J	H,H;Z	a0;D	140(H),F;U(F)(G*1),F;AB$4,F
A	l1+12(FP),I
T$8,I;J$1,F;A$2,F;A$3,H;v	H,F;A	F,(G)(I*1);B	E,G;Q	a2;a0:W	I,I;A$8684739,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;Z	a2;a1:
c
a2:A	56a,E;A	E,80(G)
c

TEXT ·Fn33582(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
AJ	AL,(E);W	I,I;A$9393026,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn35679(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	ab;A	E,76a;A	E,I;A$8591141,F;W	M,M
A	l2+16(FP),H
B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35666(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	ab;A	E,72a;A	E,I
A	l0+8(FP),F
A	l2+16(FP),M
B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn33583(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	ab;A	E,64a;K	E,$-1;Z	a0
A	l2+16(FP),H
Q	a1;a0:B	32(G),P
A	l2+16(FP),H
A	H,V;A(V)(P*1),N;J	N,N;AS	a2;a1:B	G,E;A	76a,I;A$8588758,F;A	72a,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35666(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	ab;A	E,60a;A	E,I;A	64a,F
A	l1+12(FP),M
A	l2+16(FP),H
B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35653(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;S	ab;B	E,G;A	60a,E;Q	a3;a2:A$2,(P)(V*1);A	72a,E;a3:A	E,I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn35641(SB)
B	m+0(FP),E
K	40(E),$0;S	ab;B	32(E),G
A	l1+12(FP),P
J	P,P;S	a4;A$-1,V;Q	a5;a4:D	88(P),V;A(G)(V*1),V;AB$28,V;B	·_consts+1648(SB),N;T	N,V;r	G,V;AP(V),V;a5:K	V,$7;S	ac
A	l2+16(FP),H
J	H,H;S	a6;A$-1,R;Q	aa;a6:A	H,V;A(V)(G*1),N;J	N,N;AS	a7;A$-1,R;Q	aa;a7:J	P,P;S	a8;A$1,(G)(V*1);A$-1,R;Q	aa;a8:D	88(P),N;A(G)(N*1),N;A	N,R;q$-268435456,N;K	N,$1879048192;Z	a9;A$17,(G)(V*1);A$-1,R;Q	aa;a9:z$4,R;Au$4,R;aa:A	R,68a;A	76a,I;A$8588758,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35666(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	ab;A	E,56a;A	E,I;A	68a,F
A	l1+12(FP),M
A	l2+16(FP),H
B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35653(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;S	ab;A	56a,I;B E,(f);A I,8a;O ·gcasmFwdFn35641(SB)
B	m+0(FP),F
K	40(F),$0;Z	ac;ab:W	E,E
A E,r0+24(FP)
c
ac:A	76a,E
A E,r0+24(FP)
c

TEXT ·Fn33780(SB),$0-44
L
B m+0(FP),E
C l0+8(FP),I
l l1+16(FP),X0
C l2+24(FP),F
C l3+28(FP),M
C l4+32(FP),H
C l5+36(FP),P
B	32(E),G;D	80(I),V;A(V)(G*1),V;J	V,V;AS	a0;D	84(I),N;A(N)(G*1),N;T$76,I;A(I)(G*1),I;D(N)(V*8),N;D-8(N),N;A	V,E;Q	a2;a0:W	E,E
A E,r0+40(FP)
c
a1:AC	V;T$-8,N;a2:A	N,R;l(G)(R*1),X1;K	I,$2;Z	a3;AR	X2,X2;Ar	F,X2;BD	X2,X1;a3:J	I,I;S	a4;AR	X2,X2;Ar	M,X2;BD	X2,X1;a4:AG	X1,X0;AN	a5;AV	R12B;SETPC	R11B;q	R,X;U	R12B,R;J	H,H;AV	R12B;U	R12B,X;J	X,R;S	a5;A	P,R;l	X1,(G)(R*1);K	V,$1;AN	a1;W	V,V;a5:K	V,E;Ac	CL;U	CL,E
A E,r0+40(FP)
c

TEXT ·Fn33931(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,H;A(H)(G*1),H;T$-4,H;A	H,H;A(H)(G*1),H;T$4,H;A(G)(H*1),H;A	F,M;A(M)(G*1),M;T$-4,M;A	M,M;A(M)(G*1),M;T$4,M;A(G)(M*1),M;K	M,H;S	a5;D	16(I),H;A(H)(G*1),H;D	16(F),M;A(M)(G*1),M;K	M,H;S	a4;D	360(I),M;A(G)(M*1),M;D	360(F),P;A(G)(P*1),P;K	P,M;S	a3;D	368(I),M;A(G)(M*1),M;D	368(F),P;A(G)(P*1),P;K	P,M;S	a2;D	372(I),M;U(M)(G*1),M;D	372(F),P;U(P)(G*1),P;K	P,M;S	a1;J	H,H;AS	a0;D	24(F),M;D	24(I),P;A(M)(G*1),M;A(P)(G*1),P;AC	H;Q	ae;a0:A$1,E;Q	a6;a1:W	E,E;Q	a6;a2:W	E,E;Q	a6;a3:W	E,E;Q	a6;a4:W	E,E;Q	a6;a5:W	E,E;a6:J	E,E;S	a7;W	F,F;Q	ab;a7:D	472(I),H;U(H)(G*1),H;D	472(F),M;U(M)(G*1),M;K	M,H;Z	a8;W	F,F;Q	ab;a8:J	H,H;S	ac;D	376(I),H;A(H)(G*1),H;D	392(I),M;A(M)(G*1),M;D	376(F),P;A(P)(G*1),P;D	392(F),V;A(V)(G*1),V;K	M,H;AV	R10B;U	R10B,N;K	V,P;Ac	R11B;U	R11B,R;K	N,R;S	a9;W	F,F;Q	ab;a9:K	M,H;Z	ac;D	388(I),N;A(G)(N*1),N;D	388(F),R;A(G)(R*1),R;u	N,M;u	R,V;K	V,M;Z	aa;W	F,F;Q	ab;aa:T$380,I;A(G)(I*1),I;T$380,F;A(G)(F*1),F;u	H,I;u	P,F;K	F,I;AV	CL;U	CL,F;ab:A	F,E
A E,r0+16(FP)
c
ac:D	380(I),H;A(G)(H*1),H;T$388,I;D	380(F),M;A(G)(M*1),M;T$388,F;u(G)(I*1),H;u(G)(F*1),M;K	M,H;AV	CL;U	CL,E
A E,r0+16(FP)
c
ad:T$8,P;T$8,M;AC	H;ae:A	P,V;B(V)(G*1),V;A	M,N;B(N)(G*1),N;j	N,V;AV	R9B;U	R9B,V;S	af;J	H,H;S	ad;A	V,E;Q	a6;af:A	V,E;Q	a6

TEXT ·Fn34094(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;A	80(E),I;A	I,80a;D-144(I),H;A	H,80(E);D-60(I),H;AK$2,(G)(H*1);D-64(I),H;A$26254004,(G)(H*1);T$-128,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a1;A	E,84a;B	32(G),P;D	8(E),V;A(V)(P*1),V;D	4(E),N;r	P,N;Af(N),N;A	N,R;AB$5,N;J	R,R;An	V,N;J	N,N;S	a0;A	80a,M;D-132(M),V;A	V,92a;A$25891524,(P)(V*1);T$-132,M;A	E,I;A$1,F;A$3,H;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35513(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G;A	92a,P;A(P)(G*1),P;A	80a,H;D-136(H),V;A	P,(G)(V*1);B	E,G;a0:A	80a,H;T$-64,H;A	H,88a;B	G,E
A	l1+12(FP),I
A	l2+16(FP),F
A	l3+20(FP),M
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn33970(SB)
B	m+0(FP),E
K	40(E),$0;S	a1
A	l0+8(FP),I
A	88a,F;A	84a,M
A	l2+16(FP),H
A	l3+20(FP),P
A	l4+24(FP),V
W	N,N;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;O ·gcasmFwdFn34092(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;A	84a,I;B E,(f);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a1;A	88a,I;B E,(f);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:A	80a,E;A	E,80(F)
c

TEXT ·Fn34249(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
AJ	AL,(E);A$32,I;B E,(f);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;J	E,E;Z	a5;B	32(F),F
A	l0+8(FP),G
D	8(G),H;A(F)(H*1),H;T$12,G;A(F)(G*1),G
A	l1+12(FP),M
D(G)(M*8),G;A	G,G;A(F)(G*1),G;A	G,M;Au$31,G;W	G,M;u	G,M;T(F)(H*1),M
A	l2+16(FP),G
D(M)(G*1),H;D(M)(G*1),G;D	1(G),G
A	l4+24(FP),M
J	M,M;Z	a0;D	4(M),P;A(F)(P*1),P;Q	a1;a0:W	P,P;a1:D	24(E),V;A	M,(F)(V*1);D	20(E),M
A	l3+20(FP),V
A	V,(F)(M*1);D	16(E),M;A$0,(F)(M*1);D	12(E),M;t$0,(F)(M*1);D	8(E),M;A$0,(F)(M*1);D	28(E),M;A	G,(F)(M*1);A	E,M;A$25895552,(F)(M*1);D(V)(V*8),M;D(V)(M*4),M;D(P)(M*1),N;D	298634171(N),N;D	4(E),R;A	N,(F)(R*1);T	P,M;K	H,$-1;Z	a3;J	V,V;AS	a2;A	E,48a;B	F,64a;A	H,60a;A	G,44a;A	M,56a;A	R,52a;D-32(V),E;A$32,I;A E,(f);A I,4a;O Hp273(SB);C 8a,E
A	l3+20(FP),F
B	64a,G;A	60a,H;A	44a,M;W	I,I;Q	a7;a2:W	G,G;Q	a6;a3:W	G,G;Q	a6;a4:W	E,E
A E,r0+32(FP)
c
a5:
A E,r0+32(FP)
c
a6:D(M)(M*8),I;D(M)(I*4),I;D(G)(I*1),G;D-1835437561(G),G;A	G,(F)(R*1);Q	a5;a7:A	M,P;U(G)(P*1),P;D(I)(I*8),V;D(I)(V*4),I;T	P,I;D(M)(E*1),M;D	1(M),M;D(H)(F*1),P;D	1(P),P;K	P,M;AN	a7;A	48a,E;B	G,F;A	56a,M;A	52a,R;A	I,G;Q	a6

TEXT ·Fn34309(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	ab;a0:B	32(E),H;D-16(P),M;A	M,80(E);D	116(I),M;A(M)(H*1),V;A	V,N;A(N)(H*1),N;T$68,N;r	N,H;C(H),H;B	64(E),N;j	N,H;AA	aa;B	56(E),N;y$4,H;B(H)(N*1),R;B	8(H)(N*1),G;B	Ty5(SB),H;j	R,H;S	a9
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	P,60a;A	M,56a;B(G),H;A	V,I;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;S	a4;J	E,E;S	a1;W	E,E;Q	a6;a1:B	32(H),P
A	l0+8(FP),V
D	112(V),N;A(N)(P*1),N;T$8,N;A(P)(N*1),N;J	N,N;S	a2;A$1,E;Q	a6;a2:D	120(V),N;A	60a,M;D-4(M),R;A(N)(P*1),F;A$0,(P)(N*1);A$0,(P)(R*1);A	56a,R;A(R)(P*1),I;A	I,R;A(R)(P*1),R;T$24,R;r	R,P;C(P),P;B	64(H),R;j	R,P;AA	a8;B	56(H),R;y$4,P;B(P)(R*1),E;B	8(P)(R*1),G;B	Ty0(SB),P;j	E,P;S	a7;A	N,56a;B(G),P;T$-4,M;B	H,E;n$-24;O	P;n$24
B	m+0(FP),H
K	40(H),$0;S	a4;B	32(H),G;A	56a,M;A(M)(G*1),I;J	I,I;Z	a3;A	E,52a;B	H,E;B E,(f);A I,8a;O ·gcasmFwdFn35801(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G;A	52a,E
B	m+0(FP),H
A	56a,M;a3:A	E,(G)(M*1);B	H,E
A	l0+8(FP),I
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn34303(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:W$1,E;B	G,H;a6:A	60a,F;A	F,80(H)
A E,r0+16(FP)
c
a7:B	P,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:AE	E,E;Q	ab

TEXT ·Fn34403(SB),$8-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;A	I,G;A$25897020,(E)(G*1);D	4(I),G;A	G,G;t$0,(E)(G*1);D	4(F),H;A	H,H;U(E)(H*1),M;J	M,M;Z	a2;K	M,$1;Z	a1;K	M,$2;Z	a0;O Hp5(SB);Q	a3;a0:t$2,(E)(G*1);D	28(F),G;A(E)(G*1),G;D	28(I),M;A	G,(E)(M*1);t$0,(E)(H*1);D	13(F),G;A(E)(G*1),G;D	13(I),H;A	G,(E)(H*1);D	5(F),G;B(E)(G*1),G;D	5(I),H;B	G,(E)(H*1);D	21(F),G;s(E)(G*1),G;D	21(I),H;AK	G,(E)(H*1);D	17(F),G;A(E)(G*1),G;D	17(I),H;A	G,(E)(H*1);T$23,F;A(E)(F*1),F;D	23(I),G;A	F,(E)(G*1);Q	a2;a1:D	28(F),M;B(E)(M*1),M;D	28(I),P;B	M,(E)(P*1);D	20(F),M;B(E)(M*1),M;D	20(I),P;B	M,(E)(P*1);T$12,F;B(E)(F*1),F;T$12,I;B	F,(E)(I*1);B(E)(H*1),F;B	F,(E)(G*1);a2:
c
a3:Q	a3

TEXT ·Fn34490(SB),$72-32
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
A	80(E),F;A	96(E),G;A	F,N;u	G,N;K	N,$65536;AF	a0;O Hp5(SB);Q	a7;a0:B	32(E),G;D-144(F),N;A	N,80(E);A	V,R;A(G)(R*1),X;J	X,X;AU	a4;J	P,P;Z	a1;A$16,(G)(R*1);Q	a4;a1:
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,l3+20(FP)
A	V,l5+28(FP)
A	F,52a;A	M,H;B(G)(H*1),H;D-72(F),M;B	H,(G)(M*1);A	N,M;B	H,(G)(M*1);D-64(F),I;A	I,60a;A	N,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35523(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),P;A	52a,M;D-132(M),V;AK$2,(P)(V*1);D-136(M),V;A$26254004,(P)(V*1)
A	l0+8(FP),I
A	I,V;A(P)(V*1),V;T$12,V;r	V,P;C(P),P;B	64(E),V;j	V,P;AA	a6;B	56(E),V;y$4,P;B(V)(P*1),N;B	8(V)(P*1),G;B	Ty7(SB),P;j	N,P;S	a5;B(G),P;T$-136,M;A	M,56a;A	60a,F
A	l5+28(FP),H
n$-24;O	P;n$24
B	m+0(FP),E
K	40(E),$0;S	a2;A	56a,I
A	l3+20(FP),F
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35547(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;A	56a,I;B E,(f);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a2;A	60a,I;B E,(f);A I,8a;O ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:
c
a3:B	F,E;A	52a,F;a4:A	F,80(E)
c
a5:B	N,E;B	P,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:Q	a7

TEXT ·Fn34494(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),H;A	F,M;A(H)(M*1),P;J	P,P;AS	a0;J	I,I;Z	a2;A	I,M;A(M)(H*1),M;T$4,M;r	M,H;C(H),H;B	64(E),M;j	M,H;AA	a7;B	56(E),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty4(SB),H;j	P,H;S	a6;B(G),F;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;S	a1;W	E,E
A E,r0+16(FP)
c
a0:
A	I,l0+8(FP)
B	M,48a;A$44,I;B E,(f);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a1;B	32(F),H;J	E,E;S	a3;B	48a,M;A$7,(H)(M*1)
A	l0+8(FP),I
J	I,I;Z	a2;A	I,M;A(M)(H*1),M;T$4,M;r	M,H;C(H),H;B	64(F),M;j	M,H;AA	a5;B	56(F),M;y$4,H;B(H)(M*1),E;B	8(H)(M*1),G;B	Ty4(SB),H;j	E,H;S	a4;B(G),H;B	F,E;n$-24;O	H;n$24
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:W	E,E
A E,r0+16(FP)
c
a3:D	8(E),F
A	l0+8(FP),G
A	G,(H)(F*1);A	E,F;A	G,(H)(F*1);D	20(E),F;A	G,(H)(F*1);D	12(E),F;t$0,(H)(F*1);D	4(E),F;A$25915012,(H)(F*1);D	28(E),F;A	G,(H)(F*1);D	16(E),F;A$25914872,(H)(F*1);D	36(E),F;A	G,(H)(F*1);D	24(E),F;A$25915152,(H)(F*1);D	40(E),F;t$1,(H)(F*1);D	32(E),F;A$25915012,(H)(F*1)
A E,r0+16(FP)
c
a4:B	H,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);a6:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);AE	E,E

TEXT ·Fn34521(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;T$4,I;A	F,H;q$-1024,F;A(I)(G*1),I;K	F,$55296;Z	a8;D	32(I),M;A(M)(G*1),M;D	4(M),P;A(P)(G*1),P;K	H,$65535;AN	a0;A	M,F;A	H,M;AB$5,H;q$134217726,H;T(G)(F*1),H;A	H,F;s(F)(G*1),F;q$63,M;T	M,F;Q	a7;a0:K	H,$1114111;AN	a6;D	16(M),V;A(G)(V*1),V;K	V,H;AU	a1;D	12(M),F;A(G)(F*1),F;T$-2,F;Q	a7;a1:A	M,V;T$22,M;U(G)(M*1),M;A(G)(V*1),V;J	M,M;Z	a2;A$128,E;Q	a3;a2:A$2040,E;a3:A	H,M;AB$14,H;D(V)(H*2),H;T	E,H;A	H,H;s(H)(G*1),H;A	M,N;AB$8,M;q$62,M;T	V,M;D(M)(H*2),H;A	H,H;r	G,H;Af(H),H;J	H,H;AT	a4;s	H,F;A	N,H;AB$3,N;q$62,N;D(N)(V*1),M;D(M)(F*2),F;A	F,F;s(F)(G*1),F;Q	a5;a4:A	N,M;AB$4,N;q$31,N;q$32767,H;D(V)(H*2),H;AB$2,N;q$6,N;A	M,V;AB$3,M;A	M,R;q$48,M;T	M,H;T	N,H;A	H,M;s(M)(G*1),F;q$14,R;D(R)(H*1),H;D	2(H),H;A	H,H;s(H)(G*1),H;D	2(R),M;C	M,M;A	F,E;B	M,F;z	F,E;q$196608,E;AY	H,E;A	V,H;A	E,F;a5:q$15,H;T	H,F;Q	a7;a6:D	12(M),H;A(G)(H*1),F;AC	F;a7:D(P)(F*2),F;A	F,F;s(F)(G*1),F;Q	a9;a8:A$1,F;a9:s	F,F;D	10(I),H;s(H)(G*1),H;T$30,I;s(I)(G*1),G;K	H,F;SETHI	BL;U	BL,E;K	G,F;SETLS	CL;U	CL,F;AY	F,E
A E,r0+16(FP)
c

TEXT ·Fn34553(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),E;D	32(F),G;A(G)(E*1),G;D	4(I),V;AK	G,(E)(V*1);D	36(F),G;A(E)(G*1),G;D	6(I),V;AK	G,(E)(V*1);D	72(F),G;A(G)(E*1),G;D	8(I),V;AK	G,(E)(V*1);D	40(F),G;A(E)(G*1),G;D	10(I),V;AK	G,(E)(V*1);D	56(F),G;A(G)(E*1),G;D	12(I),V;AK	G,(E)(V*1);D	44(F),G;A(G)(E*1),G;D	14(I),V;AK	G,(E)(V*1);D	60(F),G;A(G)(E*1),G;D	16(I),V;AK	G,(E)(V*1);D	64(F),G;A(G)(E*1),G;D	18(I),V;AK	G,(E)(V*1);D	68(F),G;A(G)(E*1),G;D	20(I),V;AK	G,(E)(V*1);D	48(F),G;A(G)(E*1),G;D	22(I),V;AK	G,(E)(V*1);D	32(I),G;A	M,(E)(G*1);D	36(I),G;A	H,(E)(G*1);D	40(I),G;A	P,(E)(G*1);D	80(F),G;s(E)(G*1),G;D	26(I),H;AK	G,(E)(H*1);D	84(F),H;A(H)(E*1),H;D	28(I),M;AK	H,(E)(M*1);T$52,F;A(F)(E*1),F;D	30(I),H;AK	F,(E)(H*1);AB$3,G;D-65(G),F;D	24(I),G;AK	F,(E)(G*1)
c

TEXT ·Fn34598(SB),$48-12
L
B m+0(FP),E
B	32(E),F;B	·_consts+1656(SB),G;A(F)(G*1),I;J	I,I;Z	a0;A	I,G;U(G)(F*1),G;J	G,G;Z	a0;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),F;a0:B	·_consts+1664(SB),G;A$0,(F)(G*1);B	·_consts+1656(SB),G;A$0,(F)(G*1);B	·_consts+1672(SB),G;A(F)(G*1),I;J	I,I;Z	a2;D	8(I),G;U(G)(F*1),G;J	G,G;Z	a1;A	I,36a;A	I,G;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A	36a,I;a1:B E,(f);A I,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),F;a2:B	·_consts+1680(SB),G;A$0,(F)(G*1);B	·_consts+1672(SB),G;A$0,(F)(G*1);B	·_consts+1688(SB),G;A(F)(G*1),I;J	I,I;Z	a5;B	·_consts+1696(SB),G;U(F)(G*1),F;AI$0,F;AD	a5;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;Z	a4;a3:W	E,E
A E,r0+8(FP)
c
a4:B	32(F),F;B	·_consts+1696(SB),G;t$0,(F)(G*1);B	·_consts+1688(SB),G;A$0,(F)(G*1);a5:A$1,E
A E,r0+8(FP)
c

TEXT ·Fn34605(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn35792(SB);B 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),X
A	l0+8(FP),P
D	8(P),d;A(X)(d*1),g;K	g,E;Z	a1;A	E,(X)(d*1)
A	l2+16(FP),I
A	I,d;A(d)(X*1),d;T$8,d;r	d,X;C(X),X;B	64(F),d;j	d,X;AA	a7;B	56(F),d;y$4,X;B(d)(X*1),g;B	8(d)(X*1),G;B	Ty3(SB),X;j	g,X;S	a6;B	E,64a;B(G),X
A	l3+20(FP),M
u	E,M;D	20(P),d;D	100(P),V;D	4(P),R;B	F,E
A	l1+12(FP),F
A$20,H;A	d,P;W	N,N;n$-24;O	X;n$24
B	m+0(FP),X
K	40(X),$0;S	a3;B	32(X),G
A	l0+8(FP),H
A	H,M;A	E,(G)(M*1);J	E,E;AS	a0;B	X,F;A	H,P;B	G,X;A	E,G;B	64a,E;Q	a2;a0:B	64a,G;C	G,F;B	X,E
A	l1+12(FP),I
B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn35793(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),X;B	64a,E
B	m+0(FP),F
A	l0+8(FP),P
a1:A	P,G;A(X)(G*1),G;J	G,G;AS	a5;a2:D(P)(G*4),G;D	16(G),G;A	G,G;A(X)(G*1),G;T	E,G;C	G,G;B	F,E
A	l1+12(FP),I
B	G,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn35793(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:W	E,E
A E,r0+24(FP)
c
a4:B	32(G),X
A	l0+8(FP),F
A	F,I;A(I)(X*1),G;A	F,P;a5:D-1(G),F;D	12(P),I;A	F,(X)(I*1);D	16(P),I;A	F,(X)(I*1);A	G,E
A E,r0+24(FP)
c
a6:B	g,E;B	X,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);AE	E,E

TEXT ·Fn34618(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	aa;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),H;D-32(P),M;A	M,80(E);A	I,M;B	M,48a;A$25983800,(H)(M*1);D	612(I),P;A(P)(H*1),P;J	P,P;Z	a1;A	P,V;A(V)(H*1),V;T$4,V;r	V,H;C(H),H;B	64(E),V;j	V,H;AA	a9;B	56(E),V;y$4,H;B(H)(V*1),N;B	8(H)(V*1),G;B	Ty4(SB),H;j	N,H;S	a8;B(G),F;A	P,I;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),H
A	l0+8(FP),I
B	48a,M;a1:D	620(I),P;A(P)(H*1),P;J	P,P;Z	a2;A	P,V;A(H)(V*1),V;T$4,V;r	V,H;C(H),H;B	64(E),V;j	V,H;AA	a7;B	56(E),V;y$4,H;B(H)(V*1),N;B	8(H)(V*1),G;B	Ty4(SB),H;j	N,H;S	a6;B(G),F;A	P,I;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),H
A	l0+8(FP),I
B	48a,M;a2:D	628(I),F;A(F)(H*1),F;J	F,F;Z	a3;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn35245(SB)
B	m+0(FP),E
K	40(E),$0;S	a4
A	l0+8(FP),I
a3:T$460,I;B E,(f);A I,8a;O ·gcasmFwdFn35414(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a4
A	l0+8(FP),I
T$308,I;B E,(f);A I,8a;O ·gcasmFwdFn35414(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a4
A	l0+8(FP),I
T$156,I;B E,(f);A I,8a;O ·gcasmFwdFn35414(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),F;B	48a,G;A$25983124,(F)(G*1)
A	l0+8(FP),I
T$4,I;B E,(f);A I,8a;O ·gcasmFwdFn35414(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:T$32,80(F)
A	l0+8(FP),E
A E,r0+16(FP)
c
a6:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa

TEXT ·Fn34866(SB),$48-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	ad;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B	32(E),H;D-32(P),M;A	M,80(E);D	24(I),M;D	20(I),P;A	P,28a;A(P)(H*1),V;D	8(V),N;A(N)(H*1),N;A(M)(H*1),R;J	N,N;AF	a2;D	8(R),X;A(X)(H*1),X;K	X,N;AU	a1;D	12(I),X;A(X)(H*1),X;K	X,N;AF	a2;a1:A	V,N;A(N)(H*1),N;T$20,N;r	N,H;C(H),H;B	64(E),N;j	N,H;AA	ac;B	56(E),N;y$4,H;B(H)(N*1),R;B	8(H)(N*1),G;B	Ty9(SB),H;j	R,H;S	ab;A	M,24a;B(G),H;A	V,I;O	H
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),H;A	24a,M;A(M)(H*1),R
A	l1+12(FP),F
A	l0+8(FP),I
A	28a,P;a2:A	R,M;A(H)(M*1),M;T$20,M;r	M,H;C(H),H;B	64(E),M;j	M,H;AA	aa;B	56(E),M;y$4,H;B(H)(M*1),V;B	8(H)(M*1),G;B	Ty9(SB),H;j	V,H;S	a9;B(G),H;A	R,I;O	H
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),H;A	28a,M;A(M)(H*1),M;T$8,M
A	l1+12(FP),I
A	I,P;A(P)(H*1),V;T$76,V;r	H,V;C(V),V;B	64(E),N;A(M)(H*1),F;j	N,V;AA	a8;B	56(E),H;y$4,V;B(V)(H*1),M;B	8(V)(H*1),G;B	Ty5(SB),H;j	M,H;S	a7;B	P,32a;B(G),H;O	H
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),H
A	l0+8(FP),M
D	16(M),P;B	32a,V;A(V)(H*1),V;T$60,V;r	H,V;C(V),V;B	64(E),N;s(H)(P*1),F;j	N,V;AA	a6;B	56(E),H;y$4,V;B(V)(H*1),P;B	8(V)(H*1),G;B	Ty5(SB),I;j	P,I;S	a5;B(G),H
A	l1+12(FP),I
O	H
B	m+0(FP),H
K	40(H),$0;Z	a4;a3:
c
a4:B	32(H),F
A	l0+8(FP),G
T$8,G;A	E,(F)(G*1);T$32,80(H)
c
a5:B	P,E;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	M,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn34867(SB),$48-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	af;a0:B	32(E),H;D-32(P),M;A	M,80(E);D	24(I),M;A(M)(H*1),M;A	M,P;A(P)(H*1),P;T$20,P;r	P,H;C(H),H;B	64(E),P;j	P,H;AA	ae;B	56(E),P;y$4,H;B(H)(P*1),V;B	8(H)(P*1),G;B	Ty9(SB),H;j	V,H;S	ad
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B(G),H;A	M,I;O	H
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),H
A	l0+8(FP),M
D	20(M),P
A	l1+12(FP),I
A	I,V;A(V)(H*1),N;T$48,N;r	H,N;C(N),N;B	64(E),R;A(P)(H*1),H;j	R,N;AA	ac;B	56(E),R;y$4,N;B(N)(R*1),X;B	8(N)(R*1),G;B	Ty6(SB),N;j	X,N;S	ab;A	P,28a;A	H,24a;B	V,32a;B(G),F;O	F
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),P;A	24a,V;K	E,V;AT	a1
A	l0+8(FP),V
D	12(V),N;D	16(V),R;B	32a,X;A(P)(X*1),X;T$72,X;r	P,X;C(X),X;B	64(F),d;r	P,N;A(R)(P*1),M;A	28a,R;A(P)(R*1),H;j	d,X;AA	aa;B	56(F),P;y$4,X;B(X)(P*1),E;B	8(X)(P*1),G;B	Ty7(SB),I;j	E,I;S	a9;AP(N),P;B(G),V;AC	H;B	F,E
A	l1+12(FP),I
A	P,F;O	V
B	m+0(FP),P
K	40(P),$0;S	a2;B	32(P),F
A	l0+8(FP),G
T$8,G;A	E,(F)(G*1);Q	a4;a1:B	32a,H;A(P)(H*1),M;T$60,M;r	P,M;C(M),M;B	64(F),V;A	28a,N;A(P)(N*1),P;j	V,M;AA	a8;B	56(F),V;y$4,M;B(M)(V*1),E;B	8(M)(V*1),G;B	Ty5(SB),I;j	E,I;S	a7;B(G),H;D-1(P),M;B	F,E
A	l1+12(FP),I
A	M,F;O	H
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),P
A	l0+8(FP),V
D	12(V),N;D	16(V),R;B	32a,X;A(X)(P*1),X;T$72,X;r	P,X;C(X),X;B	64(E),d;r	P,N;A(R)(P*1),M;j	d,X;AA	a6;B	56(E),P;y$4,X;B(X)(P*1),R;B	8(X)(P*1),G;B	Ty7(SB),I;j	R,I;S	a5;AP(N),F;B(G),P
A	l1+12(FP),I
W	H,H;O	P
B	m+0(FP),P
K	40(P),$0;Z	a3;a2:
c
a3:B	32(P),F
A	l0+8(FP),G
T$8,G;A	E,(F)(G*1);a4:T$32,80(P)
c
a5:B	R,E;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	X,E;B	N,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ae:O	Tbnd(SB);af:AE	E,E;Q	af

TEXT ·Fn34882(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;K	I,$55295;AN	a0;A	I,G;AB$4,I;q$268435454,I;B	·_consts+1704(SB),H;T	H,I;s(I)(F*1),I;q$31,G;D(G)(I*4),G;Q	a5;a0:K	I,$65535;AN	a3;K	I,$56320;AD	a1;A$640,E;Q	a2;a1:W	E,E;a2:A	I,G;AB$4,I;q$268435454,I;T	E,I;B	·_consts+1704(SB),H;T	H,I;s(I)(F*1),I;q$31,G;D(G)(I*4),G;Q	a5;a3:K	I,$1114111;AA	a4;A$3796,G;Q	a5;a4:A	I,G;AB$10,I;q$4194302,I;B	·_consts+1712(SB),H;T	H,I;s(I)(F*1),I;A	G,H;AB$4,G;q$126,G;D(G)(I*2),G;B	·_consts+1704(SB),I;T	I,G;s(G)(F*1),G;q$31,H;D(H)(G*4),G;a5:B	·_consts+1704(SB),I;D(I)(G*2),G;A	G,G;s(G)(F*1),E;q$31,E
A E,r0+16(FP)
c

TEXT ·Fn34885(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;K	I,$55295;AN	a0;A	I,G;AB$4,I;q$268435454,I;B	·_consts+1704(SB),H;T	H,I;s(I)(F*1),I;q$31,G;D(G)(I*4),G;Q	a5;a0:K	I,$65535;AN	a3;K	I,$56320;AD	a1;A$640,E;Q	a2;a1:W	E,E;a2:A	I,G;AB$4,I;q$268435454,I;T	E,I;B	·_consts+1704(SB),H;T	H,I;s(I)(F*1),I;q$31,G;D(G)(I*4),G;Q	a5;a3:K	I,$1114111;AA	a4;A$3796,G;Q	a5;a4:A	I,G;AB$10,I;q$4194302,I;B	·_consts+1712(SB),H;T	H,I;s(I)(F*1),I;A	G,H;AB$4,G;q$126,G;D(G)(I*2),G;B	·_consts+1704(SB),I;T	I,G;s(G)(F*1),G;q$31,H;D(H)(G*4),G;a5:B	·_consts+1704(SB),I;D(I)(G*2),G;A	G,G;s(G)(F*1),E;AB$5,E;q$7,E
A E,r0+16(FP)
c

TEXT ·Fn34886(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;K	I,$55295;AN	a0;A	I,G;AB$4,I;q$268435454,I;B	·_consts+1704(SB),H;T	H,I;s(I)(F*1),I;q$31,G;D(G)(I*4),G;Q	a5;a0:K	I,$65535;AN	a3;K	I,$56320;AD	a1;A$640,E;Q	a2;a1:W	E,E;a2:A	I,G;AB$4,I;q$268435454,I;T	E,I;B	·_consts+1704(SB),H;T	H,I;s(I)(F*1),I;q$31,G;D(G)(I*4),G;Q	a5;a3:K	I,$1114111;AA	a4;A$3796,G;Q	a5;a4:A	I,G;AB$10,I;q$4194302,I;B	·_consts+1712(SB),H;T	H,I;s(I)(F*1),I;A	G,H;AB$4,G;q$126,G;D(G)(I*2),G;B	·_consts+1704(SB),I;T	I,G;s(G)(F*1),G;q$31,H;D(H)(G*4),G;a5:B	·_consts+1720(SB),I;D(I)(G*2),G;A	G,G;U(F)(G*1),E;q$3,E
A E,r0+16(FP)
c

TEXT ·Fn34893(SB),$112-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;A	80(E),V;D-112(V),N;A	N,80(E);A	H,R;A(R)(G*1),G;J	G,G;AS	a0;W	P,P;Q	a6;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	V,72a;A	N,84a;B	R,88a;A	I,F;W	M,M;A	M,H;A	H,P;A	N,I;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn34401(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a3;A	E,76a;A	E,I
A	l3+20(FP),F
B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn34211(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;A	E,80a;B	G,E;A	76a,I;B E,(f);A I,8a;O ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G;B	88a,H;A(H)(G*1),P;J	P,P;AS	a1;A	72a,V;W	P,P;Q	a6;a1:A	80a,P;J	P,P;S	a2;A$7,(G)(H*1);A	72a,V;W	P,P;Q	a6;a2:
A	l1+12(FP),H
J	H,H;Z	a5;B	G,96a;A	84a,I;W	F,F;A$112,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	72a,G;T$-100,G;B	96a,H;A$112,(H)(G*1);A	84a,I;A	I,G;A$878368812,(H)(G*1)
A	l2+16(FP),G
C	G,M
B	m+0(FP),E
A	l1+12(FP),F
A	l3+20(FP),H
B E,(f);A I,8a;A F,12a;B M,16a;A H,24a;O ·gcasmFwdFn35804(SB);C 32a,E
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),H;A	80a,I;A	I,P;A(H)(P*1),P;T$32,P;r	P,H;C(H),H;B	64(E),P;j	P,H;AA	a8;B	56(E),P;y$4,H;B(P)(H*1),V;B	8(P)(H*1),G;B	Ty8(SB),H;j	V,H;S	a7;B(G),H;A	84a,F
A	l3+20(FP),M
n$-40;O	H;n$40
B	m+0(FP),H
K	40(H),$0;Z	a4;a3:W	E,E
A E,r0+24(FP)
c
a4:B	H,E;A	80a,P;a5:A	72a,V;a6:A	V,80(E);A	P,E
A E,r0+24(FP)
c
a7:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);AE	E,E

TEXT ·Fn34915(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;K	I,$55295;AN	a0;A	I,G;AB$4,I;q$268435454,I;B	·_consts+1728(SB),H;T	H,I;s(I)(F*1),I;q$31,G;D(G)(I*4),G;Q	a5;a0:K	I,$65535;AN	a3;K	I,$56320;AD	a1;A$640,E;Q	a2;a1:W	E,E;a2:A	I,G;AB$4,I;q$268435454,I;T	E,I;B	·_consts+1728(SB),H;T	H,I;s(I)(F*1),I;q$31,G;D(G)(I*4),G;Q	a5;a3:K	I,$1114111;AA	a4;A$4756,G;Q	a5;a4:A	I,G;AB$10,I;q$4194302,I;B	·_consts+1736(SB),H;T	H,I;s(I)(F*1),I;A	G,H;AB$4,G;q$126,G;D(G)(I*2),G;B	·_consts+1728(SB),I;T	I,G;s(G)(F*1),G;q$31,H;D(H)(G*4),G;a5:B	·_consts+1728(SB),I;D(I)(G*2),G;A	G,G;s(G)(F*1),E;q$31,E
A E,r0+16(FP)
c

TEXT ·Fn34962(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a9;a0:
B	E,m+0(FP)
A	V,60a;D-16(V),H;B	32(E),P;A	H,80(E);K	F,$16383;AN	a1;A	I,H;A(P)(H*1),H;T$60,H;r	P,H;C(H),H;B	64(E),P;j	P,H;AA	a8;B	56(E),P;y$4,H;B(P)(H*1),N;B	8(P)(H*1),G;B	Ty5(SB),H;j	N,H;S	a7;B(G),H;z$15,M;AY	M,F;n$-32;O	H;n$32
B	m+0(FP),H
K	40(H),$0;Z	a6;Q	a4;a1:A	F,G;AB$16,F;K	G,$1073676288;AH	a2;D-2(V),H;AK	G,(P)(H*1);A$32767,G;A$3,H;Q	a3;a2:AY$16384,F;A$2,H;A	F,N;A	G,F;A	N,G;a3:D-4(V),N;AK	F,(P)(N*1);z$15,M;AY	G,M;D-6(V),G;AK	M,(P)(G*1);D-6(V),F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn34958(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:B	G,H;a6:A	60a,F;A	F,80(H)
A E,r0+24(FP)
c
a7:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn35147(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;A	H,H;A(H)(G*1),H;J	H,H;AU	a1;A	M,H;A(H)(G*1),M;J	M,M;Z	a0;T$8,I;A(G)(I*1),I;A	I,H;B(G)(H*1),H;D	8(I),M;B(M)(G*1),M;D	16(I),P;B(P)(G*1),P;D	24(I),V;B(V)(G*1),V;D	32(I),N;B(N)(G*1),N;T$40,I;B(I)(G*1),I;D	34(F),R;t$1,(G)(R*1);D	300(F),R;B	I,(G)(R*1);D	292(F),I;B	N,(G)(I*1);D	284(F),I;B	V,(G)(I*1);D	276(F),I;B	P,(G)(I*1);D	268(F),I;B	M,(G)(I*1);D	260(F),I;B	H,(G)(I*1);D	8(F),I;D	260(F),H;A	H,(G)(I*1);Q	a2;a0:A$308,(G)(H*1);W	E,E
A E,r0+24(FP)
c
a1:W	F,F;a2:A	F,E
A E,r0+24(FP)
c

TEXT ·Fn35185(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+1744(SB),G;A(G)(F*1),G;A	I,H;u	G,I;K	I,$128;AH	a6;B	·_consts+1752(SB),G;A(G)(F*1),G;A	H,I;u	G,H;K	H,$128;AH	a5;B	·_consts+1760(SB),G;A(G)(F*1),G;A	I,H;u	G,I;K	I,$128;AH	a4;B	·_consts+1768(SB),G;A(G)(F*1),G;A	H,I;u	G,H;K	H,$128;AH	a3;B	·_consts+1776(SB),G;A(G)(F*1),G;A	I,H;u	G,I;K	I,$128;AH	a2;B	·_consts+1784(SB),G;A(G)(F*1),G;A	H,I;u	G,H;K	H,$128;AH	a1;B	·_consts+1792(SB),G;A(G)(F*1),G;A	I,H;u	G,I;K	I,$128;AD	a0;A$6,E
A E,r0+16(FP)
c
a0:B	·_consts+1800(SB),G;A(G)(F*1),F;u	F,H;K	H,$128;A$-1,E;A$7,F;As	F,E
A E,r0+16(FP)
c
a1:A$5,E
A E,r0+16(FP)
c
a2:A$4,E
A E,r0+16(FP)
c
a3:A$3,E
A E,r0+16(FP)
c
a4:A$2,E
A E,r0+16(FP)
c
a5:A$1,E
A E,r0+16(FP)
c
a6:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn35202(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;D	160(I),G;D	164(I),H;A(H)(F*1),H;A(G)(F*1),G;J	H,H;AS	a0;A	G,44a;D	12(G),M;Q	a7;a0:A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),F
A	l0+8(FP),G
D	168(G),H;D	172(G),M;A(M)(F*1),M;A(H)(F*1),I;J	M,M;AS	a2;A	I,36a;D	12(I),H;Q	a4;a1:
c
a2:B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;S	a1
A	l0+8(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;S	a1
c
a3:AC	M;T$16,H;a4:A	H,P;U(F)(P*1),P;AI$0,P;AD	a5;A	H,48a;A	M,32a;D-8(H),G;A	G,G;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),F
A	l0+8(FP),G
A	36a,I;A	48a,H;A	32a,M;a5:K	M,$1;S	a3;Q	a2;a6:AC	H;T$16,M;a7:A	M,P;U(F)(P*1),P;AI$0,P;AD	a8;A	M,52a;A	H,40a;D-8(M),G;A	G,G;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),F;A	44a,G
A	l0+8(FP),I
A	40a,H;A	52a,M;a8:K	H,$1;S	a6;Q	a0

TEXT ·Fn35219(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),H;J	H,H;AU	a1;B	·_consts+1816(SB),H;A(H)(F*1),H;K	H,$2;Z	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	G,56a;A$28251372,I;B E,(f);A I,8a;O ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;J	E,E;S	a2;B	32(F),F;B	56a,G;a0:B	·_consts+1824(SB),I;A(I)(F*1),I;J	I,I;AS	a1;A	I,(F)(G*1);a1:r	·_consts+1808(SB),F;A(F),E
A E,r0+16(FP)
c
a2:B	F,E;A$20633,I;A$20634,F;W	M,M
A	l0+8(FP),H
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn35240(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),H;B	·_consts+1808(SB),M;A	E,(H)(M*1);B	56a,M;A(M)(H*1),P;J	P,P;AU	a3;D	20(E),M;A$22842,(H)(M*1);B	G,E;A$23,I;A$22841,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn34999(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),H;B	56a,F;A(F)(H*1),P;B	E,G;a3:r	·_consts+1824(SB),H;A	P,(H);B	G,E;A$28251372,I;B E,(f);A I,8a;O ·gcasmFwdFn35371(SB)
B	m+0(FP),F
K	40(F),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:B	32(F),F;r	·_consts+1808(SB),F;A(F),E
A E,r0+16(FP)
c

TEXT ·Fn35288(SB),$56-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);J	F,F;Z	a0;J	I,I;Z	a0;B	32(E),G;A	H,H;A(G)(H*1),G;J	G,G;AS	a1;a0:J	M,M;Z	a8;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;S	a2
c
a1:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
B	H,40a;A$16,I;B E,(f);A I,8a;O ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),G;J	E,E;S	a5
A	l2+16(FP),H
J	H,H;Z	a4;B	F,E
A	l1+12(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:
c
a3:B	32(F),G;a4:B	40a,E;A$7,(G)(E*1)
c
a5:D	12(E),F
A	l2+16(FP),I
t	BL,(G)(F*1);A	E,F
A	l1+12(FP),I
A	I,(G)(F*1);D	4(E),F;A$0,(G)(F*1)
A	l0+8(FP),F
D	12(F),I;A(I)(G*1),H;J	H,H;S	a6;D	8(F),M;A	E,(G)(M*1);T$4,F;A	E,(G)(F*1);T$8,E;A$0,(G)(E*1);Q	a7;a6:T$8,F;A(F)(G*1),M;D	8(E),P;A	M,(G)(P*1);T$4,M;A	E,(G)(M*1);A	E,(G)(F*1);a7:D	1(H),E;A	E,(G)(I*1);a8:
c

TEXT ·Fn3535(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,H;U(H)(G*1),H;J	H,H;Z	a0;D	1(F),P;A$8891405,F;A$6,M;Q	aa;a0:A$8891405,F;W	H,H;a1:A	F,P;U(P)(G*1),P;K	H,P;S	a8
B	E,m+0(FP)
A	I,H;B	H,64a;A(H)(G*1),P;J	P,P;S	a2;A$1,N;Q	a3;a2:D	16(P),V;A(V)(G*1),V;D	1(V),N;D	4(I),R;A(R)(G*1),R;K	R,N;AN	a4;a3:
A	I,l0+8(FP)
A	N,60a;A	N,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13743(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;S	a5;B	32(E),G;B	64a,H;A(H)(G*1),P;D	16(P),R;A(R)(G*1),V
A	l0+8(FP),I
A	60a,N;a4:D(P)(V*1),P;D	20(P),P;A	P,P;t$95,(G)(P*1);A(G)(H*1),P;D	16(P),V;A	N,(G)(V*1);D	1(N),F;D	4(I),V;A(G)(V*1),V;K	V,F;AN	a7;A	F,56a;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13743(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:
c
a6:B	32(G),G;B	64a,E;A(E)(G*1),P;D	16(P),F;A(F)(G*1),N;A	56a,F;B	E,H;a7:D(P)(N*1),E;D	20(E),E;A	E,E;t$120,(G)(E*1);A(G)(H*1),E;T$16,E;A	F,(G)(E*1);a8:
c
a9:w	P;AC	M;A	V,F;aa:A	F,V;U(V)(G*1),V;K	H,V;S	ad;J	V,V;Z	ac;J	M,M;Z	ab;A	P,H;U(H)(G*1),H;D	1(F),V;J	H,H;S	a9;W	H,H;Q	ae;ab:A	F,V;Q	ae;ac:A	F,V;Q	ae;ad:A	F,V;ae:A	V,F;Q	a1

TEXT ·Fn35360(SB),$80-12
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);A$28251444,I;B E,(f);A I,8a;O ·gcasmFwdFn37806(SB);C 16a,E
B	m+0(FP),E
B	32(E),F;B	·_consts+1832(SB),G;A(G)(F*1),G;K	G,$1;Z	b9;a0:B	·_consts+1832(SB),G;A(G)(F*1),H;J	H,H;S	aj;A$1,(F)(G*1);B	·_consts+1840(SB),G;A(G)(F*1),G;A	G,H;q$128,G;J$15,H;S	a1;A$0,H;A$0,I;Q	a6;a1:B	·_consts+1848(SB),M;A(M)(F*1),M;K	M,$28255056;Z	a2;A	H,68a;A	G,60a;B E,(f);O ·gcasmFwdFn37797(SB)
B	m+0(FP),E
B	32(E),F;A	60a,G;A	68a,H;a2:B	·_consts+1856(SB),M;B	·_consts+1864(SB),P;A(F)(P*1),P;A(M)(F*1),M;A	P,V;q$1073741823,P;K	M,P;S	a8;A	H,M;q$3,H;K	H,$1;S	a3;B	·_consts+1872(SB),H;A(F)(H*1),P;J	P,P;S	a7;a3:J	G,G;Z	a4;B	·_consts+1920(SB),H;A$28251460,(F)(H*1);a4:D(V)(V*1),H;A	M,P;z$29,M;q	M,H;Au$31,H;B	·_consts+1904(SB),M;A(F)(M*1),M;B	·_consts+1912(SB),V;A(F)(V*1),V;A	M,N;A	V,(F)(N*1);q$2147483647,H;K	V,$28255128;S	a5;J$15,P;A$28255056,I;Q	a6;a5:T$-4,V;A	V,V;A	M,(F)(V*1);J$15,P;A$28255056,I;a6:B	·_consts+1864(SB),M;A	H,(F)(M*1);Z	a8;J	G,G;Z	a8;D	80(I),G;A$0,(F)(G*1);Q	a8;a7:D-1(P),G;A	G,(F)(H*1);a8:
A	l0+8(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn35366(SB)
B	m+0(FP),E
K	40(E),$0;S	ai;A$28251444,I;B E,(f);A I,8a;O ·gcasmFwdFn37806(SB);C 16a,E
B	m+0(FP),E
B	32(E),F;B	·_consts+1832(SB),G;A$-1,(F)(G*1);B	·_consts+1840(SB),G;A(G)(F*1),G;A	G,H;q$128,G;J$15,H;S	a9;A$0,H;A$0,I;Q	ae;a9:B	·_consts+1848(SB),M;A(M)(F*1),M;K	M,$28255056;Z	aa;A	H,68a;A	G,56a;B E,(f);O ·gcasmFwdFn37797(SB)
B	m+0(FP),E
B	32(E),F;A	56a,G;A	68a,H;aa:B	·_consts+1856(SB),M;B	·_consts+1864(SB),P;A(F)(P*1),P;A(M)(F*1),M;A	P,V;q$1073741823,P;K	M,P;S	ag;A	H,M;q$3,H;K	H,$1;S	ab;B	·_consts+1872(SB),H;A(F)(H*1),P;J	P,P;S	af;ab:J	G,G;Z	ac;B	·_consts+1920(SB),H;A$28251460,(F)(H*1);ac:D(V)(V*1),H;A	M,P;z$29,M;q	M,H;Au$31,H;B	·_consts+1904(SB),M;A(F)(M*1),M;B	·_consts+1912(SB),V;A(F)(V*1),V;A	M,N;A	V,(F)(N*1);q$2147483647,H;K	V,$28255128;S	ad;J$15,P;A$28255056,I;Q	ae;ad:T$-4,V;A	V,V;A	M,(F)(V*1);J$15,P;A$28255056,I;ae:B	·_consts+1864(SB),M;A	H,(F)(M*1);Z	ag;J	G,G;Z	ag;D	80(I),G;A$0,(F)(G*1);Q	ag;af:D-1(P),G;A	G,(F)(H*1);ag:B	·_consts+1880(SB),G;A(G)(F*1),G;J	G,G;S	ah;A	80(E),I;A	I,52a;D-16(I),G;A	G,80(E);B	·_consts+1928(SB),G;A(F)(G*1),H;D-4(I),M;A	M,64a;J	H,H;A$1,P;v	H,P;A	P,(F)(G*1);A$0,(F)(M*1);Z	av;B	·_consts+1928(SB),G;A(F)(G*1),H;K	H,$1;A$2,P;Ad	P,H;A	H,(F)(G*1);Q	au;ah:B	·_consts+1888(SB),E;A(E)(F*1),E;J	E,E;Z	as;B	·_consts+1896(SB),E;w(F)(E*1);Q	as;ai:
c
aj:B	·_consts+1840(SB),G;A(G)(F*1),G;A	G,I;q$128,G;J$15,I;S	ak;A$0,I;A$0,E;Q	ap;ak:B	·_consts+1848(SB),H;A(H)(F*1),H;K	H,$28255056;Z	al;A	I,68a;A	G,48a;B E,(f);O ·gcasmFwdFn37797(SB)
B	m+0(FP),F
B	32(F),F;A	48a,G;A	68a,I;al:B	·_consts+1856(SB),E;B	·_consts+1864(SB),H;A(F)(H*1),H;A(E)(F*1),E;A	H,M;q$1073741823,H;K	E,H;S	ar;A	I,E;q$3,I;K	I,$1;S	am;B	·_consts+1872(SB),I;A(F)(I*1),H;J	H,H;S	aq;am:J	G,G;Z	an;B	·_consts+1920(SB),I;A$28251460,(F)(I*1);an:D(M)(M*1),I;A	E,H;z$29,E;q	E,I;Au$31,I;B	·_consts+1904(SB),E;A(F)(E*1),E;B	·_consts+1912(SB),M;A(F)(M*1),M;A	E,P;A	M,(F)(P*1);q$2147483647,I;K	M,$28255128;S	ao;J$15,H;A$28255056,E;Q	ap;ao:T$-4,M;A	M,M;A	E,(F)(M*1);J$15,H;A$28255056,E;ap:B	·_consts+1864(SB),H;A	I,(F)(H*1);Z	ar;J	G,G;Z	ar;T$80,E;A$0,(F)(E*1);Q	ar;aq:D-1(H),E;A	E,(F)(I*1);ar:
c
as:
c
at:A$2,P;au:A$28251500,I;A	P,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37801(SB)
B	m+0(FP),E
B	32(E),G;B	·_consts+1928(SB),H;A(G)(H*1),M;J	M,M;A$2,F;v	M,F;A	F,(G)(H*1);S	at;A	52a,I;A	64a,M;B	G,F;av:B	·_consts+1936(SB),G;A(F)(G*1),G;J	G,G;Z	aw;W	H,H;A$-1,P;Q	b5;aw:W	H,H;W	P,P;ax:J	H,H;Z	az;D	4(G),H;A(H)(F*1),V;J	V,V;Z	ay;A	V,V;A$0,(F)(V*1);ay:A$0,(F)(H*1);Q	b0;az:B	·_consts+1944(SB),H;A$0,(F)(H*1);b0:B	·_consts+1936(SB),H;A	G,(F)(H*1);B	·_consts+1928(SB),G;A$0,(F)(G*1);A(F)(M*1),G;J	G,G;Z	b1;A	P,44a;Q	b4;b1:J	P,P;Z	b2;D	12(P),G;A	G,G;A$0,(F)(G*1);b2:A	I,80(E);Q	as;b3:A	52a,I;A	M,G;b4:T$-4,I;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37801(SB)
B	m+0(FP),E
B	32(E),G;A	64a,H;A(G)(H*1),M;J	M,M;S	b3;A	52a,I;A	44a,P;B	G,F;Q	b1;b5:D	8(G),V;A(V)(F*1),N;J	N,N;A$1,R;v	N,R;A	R,(F)(V*1);Z	b6;D	16(G),V;D-4(I),N;A	N,(F)(V*1);w(F)(M*1);Q	b7;b6:AC	P;J	H,H;A	G,V;v	H,G;A	G,H;A	V,G;b7:A	G,G;A(G)(F*1),G;J	G,G;Ac	R9B;U	R9B,V;J	P,P;Z	b8;J	G,G;S	b5;A	H,P;A	V,H;Q	ax;b8:A	H,P;A	V,H;Q	ax;b9:A$28251468,I;A$28251444,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37805(SB);C 16a,E
B	m+0(FP),E
B	32(E),G;B	·_consts+1832(SB),H;A(H)(G*1),H;K	H,$1;Z	b9;B	G,F;Q	a0

TEXT ·Fn35362(SB),$88-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,H;A(H)(G*1),H;J	H,H;Z	a0;D	12(I),H;A(H)(G*1),H;J	H,H;Z	a0;D	12(I),H;A	H,P;AY$-2147483648,(G)(P*1);D	8(I),V;A	V,V;w(G)(V*1);A(P)(G*1),V;J$2147483647,V;Z	a0
B	E,m+0(FP)
A	H,68a;B	P,72a;Q	a1;a0:
c
a1:A	80(E),N;D-16(N),R;A	R,80(E);A$-100,F;Q	a3;a2:T$2,F;a3:A(G)(P*1),R;K	R,V;S	a4;D-4(N),R;A$0,(G)(R*1);A(G)(P*1),X;K	X,V;S	a4;A$0,(G)(R*1);K	F,$-2;S	a2;A(G)(P*1),R;K	R,V;S	a4;A	N,60a;A	V,64a;Q	a6;a4:A	N,80(E);A(G)(P*1),V;J$2147483647,V;S	a1;Q	a0;a5:A	68a,H;A	F,V;a6:A	H,I;A	V,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn38010(SB);C 24a,E
B	m+0(FP),E
B	32(E),G;B	72a,H;A(H)(G*1),P;A	64a,F;K	P,F;Z	a5;A	68a,H;B	72a,P;A	60a,N;Q	a4

TEXT ·Fn35544(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
A	80(E),G;D-16(G),V;B	32(E),N;A	V,80(E);J	P,P;AT	aa;A$1,V;v	H,V;J	V,V;Z	a9;D	8(I),V;D	4(I),R;r	N,R;Af(R),R;A(V)(N*1),V;J	R,R;AT	a0;A	R,V;AB$5,V;a0:K	F,V;AF	a1;A	F,X;Q	a2;a1:A	F,X;A	V,F;a2:J	X,X;AF	a3;W	F,F;a3:u	F,V;K	M,V;An	M,V;J	M,M;A$0,M;CMOVLGE	V,M;K	P,M;AT	ac;D	16(I),V;A(V)(N*1),V;AI$1,R;AD	a4;D	6(I),V;a4:D(V)(F*2),I;J	M,M;AS	ac;AI$0,M;AD	a7;A	I,I;s(N)(I*1),I;K	I,$127;AN	a5;A	I,R;AB$3,I;q$8188,I;B	·_consts+1952(SB),X;T	X,I;A(N)(I*1),I;C	R,X;AI	X,I;AH	a6;a5:W	R,R;a6:A	H,X;t	R11B,(N)(X*1);D(V)(F*2),I;D	2(I),I;D	1(H),F;D-1(M),V;Q	a8;a7:A	M,V;A	H,F;a8:K	M,$1;Z	ac;T$2,V;Q	ah;a9:W	F,F;Q	ab;aa:W	F,F;ab:A	G,80(E);A	F,E
A E,r0+32(FP)
c
ac:D-4(G),F;A$0,(N)(F*1);K	G,$4;Z	af;J	M,M;AT	af;D-4(G),F;A	F,F;A(N)(F*1),I;J	I,I;AU	af;K	P,M;AS	ad;D(M)(H*1),I;A	I,I;t$0,(N)(I*1);A(N)(F*1),I;K	I,$-124;S	af;W	I,I;Q	ae;ad:A$15,I;A$-124,H;Ad	H,I;ae:A	I,(N)(F*1);af:A	M,F;Q	ab;ag:T$4,I;T$2,F;ah:A	I,R;s(N)(R*1),R;K	R,$127;AN	ai;A	R,X;AB$3,R;q$8188,R;B	·_consts+1952(SB),d;T	d,R;A(N)(R*1),R;C	X,d;AI	d,R;AH	aj;ai:W	X,X;aj:A	F,R;t	R12B,(N)(R*1);D	2(I),R;A	R,R;s(N)(R*1),R;K	R,$127;AN	ak;A	R,X;AB$3,R;q$8188,R;B	·_consts+1952(SB),d;T	d,R;A(N)(R*1),R;C	X,d;AI	d,R;AH	al;ak:W	X,X;al:D	1(F),R;A	R,R;t	R12B,(N)(R*1);T$-2,V;K	V,$2;AU	ag;Q	ac

TEXT ·Fn35595(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;K	F,$55295;AN	a0;A	F,I;AB$4,F;q$268435454,F;B	·_consts+1704(SB),H;T	H,F;s(F)(G*1),F;q$31,I;D(I)(F*4),F;Q	a5;a0:K	F,$65535;AN	a3;K	F,$56320;AD	a1;A$640,E;Q	a2;a1:W	E,E;a2:A	F,I;AB$4,F;q$268435454,F;T	E,F;B	·_consts+1704(SB),H;T	H,F;s(F)(G*1),F;q$31,I;D(I)(F*4),F;Q	a5;a3:K	F,$1114111;AA	a4;A$3796,F;Q	a5;a4:A	F,I;AB$10,F;q$4194302,F;B	·_consts+1712(SB),H;T	H,F;s(F)(G*1),F;A	I,H;AB$4,I;q$126,I;D(I)(F*2),F;B	·_consts+1704(SB),I;T	I,F;s(F)(G*1),F;q$31,H;D(H)(F*4),F;a5:B	·_consts+1704(SB),I;D(I)(F*2),F;A	F,F;s(F)(G*1),E;AB$11,E;q$1,E
A E,r0+24(FP)
c

TEXT ·Fn35598(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;K	F,$55295;AN	a0;A	F,I;AB$4,F;q$268435454,F;B	·_consts+1704(SB),H;T	H,F;s(F)(G*1),F;q$31,I;D(I)(F*4),F;Q	a5;a0:K	F,$65535;AN	a3;K	F,$56320;AD	a1;A$640,E;Q	a2;a1:W	E,E;a2:A	F,I;AB$4,F;q$268435454,F;T	E,F;B	·_consts+1704(SB),H;T	H,F;s(F)(G*1),F;q$31,I;D(I)(F*4),F;Q	a5;a3:K	F,$1114111;AA	a4;A$3796,F;Q	a5;a4:A	F,I;AB$10,F;q$4194302,F;B	·_consts+1712(SB),H;T	H,F;s(F)(G*1),F;A	I,H;AB$4,I;q$126,I;D(I)(F*2),F;B	·_consts+1704(SB),I;T	I,F;s(F)(G*1),F;q$31,H;D(H)(F*4),F;a5:B	·_consts+1704(SB),I;D(I)(F*2),F;A	F,F;s(F)(G*1),E;AB$10,E;q$1,E
A E,r0+24(FP)
c

TEXT ·Fn35754(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	aq;a0:B	32(E),H;D-16(V),P;A	P,80(E);A	I,P;A(P)(H*1),P;T$20,P;r	P,H;C(H),H;B	64(E),P;j	P,H;AA	ap;B	56(E),P;y$4,H;B(P)(H*1),N;B	8(P)(H*1),G;B	Ty0(SB),H;j	N,H;S	ao
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	V,60a;B(G),H;D-4(V),P;A	F,M;A	P,F;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;S	a6;J	E,E;S	a1;W	E,E;Q	a7;a1:B	32(H),G
A	l1+12(FP),M
A	M,M;A(G)(M*1),P;J	P,P;AS	a2;W	E,E;Q	a7;a2:A	E,48a;B	M,64a;A	60a,P;D-4(P),V;A(V)(G*1),G;J	G,G;AF	a3;A	E,I;B	H,E;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
A	E,G;a3:A	G,56a
A	l0+8(FP),I
T$4,I;A	I,52a;D	1(G),F;B	H,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn35525(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;B	32(G),F;J	E,E;Z	a5;A	56a,I;J	I,I;AS	ae;A	I,H;q$7,I;J	I,I;S	a4;A	H,I;A	E,P;A	P,V;A	48a,M;Q	aa;a4:A	48a,M;A	E,P;Q	a9;a5:B	64a,H;A$7,(F)(H*1);B	G,H;W	E,E;Q	a7;a6:W	E,E
A E,r0+16(FP)
c
a7:A	60a,F;A	F,80(H)
A E,r0+16(FP)
c
a8:AC	I;A	V,E;a9:A	M,V;U(V)(F*1),V;A	E,N;AK	V,(F)(N*1);D	2(E),V;w	M;K	I,$1;S	a8;A	H,I;q$-8,H;aa:K	I,$8;AD	ab;A	P,E;Q	ae;ab:T$8,H;Q	ad;ac:T$8,M;T$16,V;ad:A	M,N;U(N)(F*1),N;A	V,R;AK	N,(F)(R*1);D	1(M),N;A	N,N;U(N)(F*1),N;D	2(V),R;A	R,R;AK	N,(F)(R*1);D	2(M),N;A	N,N;U(N)(F*1),N;D	4(V),R;A	R,R;AK	N,(F)(R*1);D	3(M),N;A	N,N;U(N)(F*1),N;D	6(V),R;A	R,R;AK	N,(F)(R*1);D	4(M),N;A	N,N;U(N)(F*1),N;D	8(V),R;A	R,R;AK	N,(F)(R*1);D	5(M),N;A	N,N;U(N)(F*1),N;D	10(V),R;A	R,R;AK	N,(F)(R*1);D	6(M),N;A	N,N;U(N)(F*1),N;D	12(V),R;A	R,R;AK	N,(F)(R*1);D	7(M),N;A	N,N;U(N)(F*1),N;D	14(V),R;A	R,R;AK	N,(F)(R*1);T$-8,H;K	H,$8;AU	ac;A	P,E;ae:D(E)(I*2),H;A	H,H;AK$0,(F)(H*1);K	I,$-1;AT	ai
A	l0+8(FP),H
D	8(H),M;s(M)(F*1),P;AI$4,P;AD	ai;D	16(H),V;A(V)(F*1),V;J$2,P;A$29,N;v	N,V;K	I,$-1;S	ah;D	20(H),I;A(I)(F*1),I;AI$1,P;AD	af;D	10(H),I;af:J	V,V;AS	ag;A	I,E;Q	an;ag:A	I,E;Q	am;ah:K	I,V;An	I,V;Q	aj;ai:B	G,H;A	52a,E;Q	a7;aj:K	V,$1023;AU	ak;q$31,P;z$5,V;AY	V,P;Q	al;ak:D	12(H),I;A	V,(F)(I*1);AY$-32,P;al:q$65519,P;AK	P,(F)(M*1);Q	ai;am:u	E,I;Au$1,I;A	I,V;Q	aj;an:A	I,N;s(N)(F*1),N;J	N,N;Z	am;T$2,I;D(E)(V*2),N;K	N,I;AN	an;Q	am;ao:B	N,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ap:O	Tbnd(SB);aq:AE	E,E;Q	aq

TEXT ·Fn3581(SB),$120-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),G;A	80(E),V;A	V,84a;D-48(V),X;A	X,80(E);D-8(V),d;A$4,(G)(d*1);D-24(V),d;A$4,(G)(d*1);D-40(V),d;A$4,(G)(d*1);D-16(V),d;D-32(V),g;A	X,P;A	I,N;A	H,H;C	M,M;C	F,F;B	H,(G)(d*1);B	M,(G)(g*1);B	F,(G)(P*1);A(N)(G*1),d;D	6(d),g;U(g)(G*1),g;AI$2,g;AD	a1
A	I,l0+8(FP)
A	X,92a;B	N,96a;B E,(f);O ·gcasmFwdFn11446(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a2;A	E,88a;B	32(F),G;B	G,104a;B	96a,H;A(H)(G*1),G;A	E,I;A$156,M;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	88a,G;D	8(G),H;B	104a,P;A(H)(P*1),H;D	4(H),V;U(V)(P*1),V;AI$6,V;AD	a0
B	m+0(FP),E
A	l0+8(FP),I
A	92a,X;B	P,G;A	88a,d;Q	a1;a0:A	H,X;w(P)(X*1)
B	m+0(FP),E
A	l0+8(FP),I
A	92a,X;B	P,G;A	88a,d;a1:D	12(I),g;A(g)(G*1),F;D	8(I),g;A(g)(G*1),M;A	d,I;W	H,H;A$3,P;A	X,V;A	H,N;A	H,R;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;A N,32a;A R,36a;O ·gcasmFwdFn12023(SB)
B	m+0(FP),G
K	40(G),$0;Z	a3;a2:W	E,E
A E,r0+24(FP)
c
a3:B	32(G),F;r	·_consts+304(SB),F;K(F),$0;A	84a,F;A	F,80(G);AV	CL;U	CL,E
A E,r0+24(FP)
c

TEXT ·Fn36000(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;B	·_consts+1960(SB),P;s(G)(P*1),P;K	P,$1;Z	a0
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
W	I,I;B E,(f);A I,8a;O ·gcasmFwdFn35994(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),G;B	·_consts+1960(SB),P;s(G)(P*1),P;K	P,$1;S	a3
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),M
a0:J	I,I;S	a1;B	·_consts+1968(SB),E;A	F,(G)(E*1);A$27933216,E;Q	a2;a1:A	I,P;A(G)(P*1),V;D	48(V),N;s(G)(N*1),N;K	N,$2;S	a5;T$148,V;A	F,(G)(V*1);A(G)(P*1),P;D	48(P),V;s(G)(V*1),V;K	V,$2;S	a4;D	48(P),E;a2:T$104,E;A	M,(G)(E*1);a3:
c
a4:A$9560263,I;A$9122989,F;A$484,M;A$8713527,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;O Hp5(SB);Q	a8;a5:A$9560263,I;A$9122989,F;A$484,M;A$8713527,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;O Hp5(SB);Q	a7;a6:
c
a7:Q	a7;a8:Q	a8

TEXT ·Fn36026(SB),$104-12
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),I;A	I,76a;D-288(I),G;A	G,80a;A	G,80(E);D-260(I),G;A	G,92a;D-264(I),F;A	F,88a;A	G,I;W	M,M;A	M,H;A	H,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn17919(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a4;J	E,E;Z	a0;Q	a1;a0:A	76a,E;A	E,80(G)
c
a1:A	76a,F;T$-256,F;A	F,84a;A	E,I;A$256,M;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17924(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G
A	l0+8(FP),I
A	I,V;U(G)(V*1),V;J	V,V;S	a2;A	84a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37985(SB);C 16a,E
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),I
a2:B	·_consts+1976(SB),V;A(G)(V*1),V;J	V,V;Z	a3;A	76a,H;D-260(H),P;A(P)(G*1),P;D-284(H),V;A	P,(G)(V*1);D-264(H),P;A(P)(G*1),P;T$-280,H;A	P,(G)(H*1);A	80a,M;A	M,H;A	84a,P;A	P,(G)(H*1);A$-1,I;A$9770216,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36001(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;a3:A	92a,I;A	88a,F;W	M,M;A	M,H;A	H,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn17919(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a4;J	E,E;S	a1;Q	a0;a4:
c

TEXT ·Fn36034(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(E),I;A	I,56a;D-272(I),G;A	G,64a;A	G,80(E);T$-256,I;A	I,68a;W	F,F;A$256,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB)
B	m+0(FP),E
B E,(f);O ·gcasmFwdFn17920(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;S	a7;J	E,E;S	a0;W	E,E;Q	a9;a0:A	E,60a;A	E,I;A	68a,F;A$256,M;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn17924(SB)
B	m+0(FP),E
K	40(E),$0;S	a7;B	32(E),G;A	60a,P;K	P,$167772294;S	a5
A	l0+8(FP),P
J	P,P;S	a1;W	P,P;Q	a3;a1:A	P,V;A(G)(V*1),V;J	V,V;Z	a2;W	P,P;Q	a3;a2:T$1992,P;A(P)(G*1),P;a3:K	P,$103;AN	a4;B	·_consts+1984(SB),V;D(V)(P*4),P;A	P,P;A(G)(P*1),P;Q	a6;a4:A$8646597,P;Q	a6;a5:W	P,P;a6:A	56a,V;D-260(V),N;D-264(V),R;T$-268,V;A	64a,H;A	H,X;J	P,P;A$9844351,d;A$9560404,g;v	g,d;A	d,(G)(N*1);A$9844351,N;v	P,N;A	N,(G)(R*1);A$9844351,P;A$9560758,N;v	N,P;A	P,(G)(V*1);A	68a,P;A	P,(G)(X*1)
A	l2+16(FP),I
A	l3+20(FP),F
A$8605786,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37958(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a8;a7:W	E,E
A E,r0+24(FP)
c
a8:
A	l2+16(FP),E
a9:A	56a,F;A	F,80(G)
A E,r0+24(FP)
c

TEXT ·Fn36039(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;J	I,I;S	a0;W	H,H;Q	a2;a0:A	I,H;A(G)(H*1),H;J	H,H;Z	a1;W	H,H;Q	a2;a1:D	952(I),H;A(H)(G*1),H;a2:B	G,64a;A	F,P;B	P,56a;D	4(F),V;A(P)(G*1),N;A(V)(G*1),V;J	M,M;AV	R11B;U	R11B,R;K	H,R;Z	a6;J	I,I;S	a3;W	M,M;Q	a5;a3:A	I,H;A(G)(H*1),H;J	H,H;Z	a4;W	M,M;Q	a5;a4:D	464(I),H;A(H)(G*1),M;K	M,N;A	M,H;Az	N,H;J	H,H;Z	a5;A	M,52a;D	336(I),F;A	V,I;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);B	64a,G;A	52a,M;B	56a,P;a5:A	M,(G)(P*1);A	M,E
A E,r0+24(FP)
c
a6:J	I,I;S	a7;W	M,M;Q	a9;a7:A	I,H;A(G)(H*1),H;J	H,H;Z	a8;W	M,M;Q	a9;a8:D	596(I),H;A(H)(G*1),M;K	M,N;A	M,H;Az	N,H;J	H,H;Z	a9;A	M,48a;D	468(I),F;A	V,I;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);B	64a,G;A	48a,M;B	56a,P;a9:A	M,(G)(P*1);A	M,E
A E,r0+24(FP)
c

TEXT ·Fn36090(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);J	I,I;Z	a6
B	E,m+0(FP)
B	32(E),P;D	4(I),V;A(V)(P*1),V;J	V,V;Z	a2
A	I,l0+8(FP)
A	F,l1+12(FP)
J	F,F;Z	a1;B	·_consts+1992(SB),N;A(P)(N*1),N;J	N,N;Z	a1;T$12,N;A(P)(N*1),P;J	P,P;Z	a0;B	64(E),H;C	P,M;j	H,M;AA	ac;B	56(E),H;y$4,M;B(M)(H*1),P;B	8(M)(H*1),G;B	Ty9(SB),H;j	P,H;S	ab;B(G),H;A	V,I;n$-24;O	H;n$24
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),P
A	l1+12(FP),F
A	l0+8(FP),I
Q	a2;a0:A$9436563,I;A$9118406,F;A$157,M;A$8431971,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;O Hp5(SB);Q	aa;a1:A	V,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),P
A	l1+12(FP),F
A	l0+8(FP),I
a2:J	F,F;Z	a5;B	·_consts+1992(SB),V;A(P)(V*1),V;J	V,V;Z	a5;T$12,V;A(P)(V*1),P;J	P,P;Z	a3;B	64(E),H;C	P,M;j	H,M;AA	a9;B	56(E),H;y$4,M;B(M)(H*1),P;B	8(M)(H*1),G;B	Ty9(SB),H;j	P,H;S	a8;B(G),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;S	a4;Q	a6;a3:A$9436563,I;A$9118406,F;A$157,M;A$8431971,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;O Hp5(SB);Q	a7;a4:
c
a5:B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
c
a6:
c
a7:Q	a7;a8:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a9:O	Tbnd(SB);aa:Q	aa;ab:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);AE	E,E

TEXT ·Fn36165(SB),$128-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),G;A	96(E),H;A	G,P;u	H,G;K	G,$65536;AT	ap;D-32(P),G;A	G,80(E);J	F,F;AS	ao
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A$56,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;A	E,104a
B	m+0(FP),F
B	32(F),G;J	E,E;Z	a0;D-4(E),H;A	H,H;U(G)(H*1),H;J$3,H;Z	a0;B	G,112a;A	E,I;A$56,M;B	F,E;W	F,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	104a,E
B	m+0(FP),F
B	112a,G;a0:
A	l1+12(FP),H
K	H,$1;Z	al;J	E,E;Z	ak;A	80(F),G;A	96(F),M;A	G,P;u	M,G;K	G,$65536;AF	a1;O Hp5(SB);Q	ax;a1:D-32(P),G;A	G,80(F);B	F,E;A$1,I;A$56,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn38024(SB);C 16a,E
A	l2+16(FP),M
D	4(M),G
B	m+0(FP),H
B	32(H),P
A	l1+12(FP),F
K	F,$2;S	a3;J	E,E;S	a2
A	l0+8(FP),V
W	E,E;Q	a6;a2:A	E,F
A	l0+8(FP),V
A	V,(P)(F*1);A	G,F;A(F)(P*1),F;D	12(E),G;A	F,(P)(G*1);Q	a6;a3:J	E,E;S	a4
A	l0+8(FP),V
W	E,E;Q	a6;a4:A	G,56a;A	E,100a;T$-2,F;T$8,M;B	H,E
A	l0+8(FP),I
B E,(f);A I,8a;A F,12a;A M,16a;O ·Fn36165(SB);C 24a,E;J	E,E;Z	a5
B	m+0(FP),F
B	32(F),P;A	100a,G;A	G,H
A	l0+8(FP),M
A	M,(P)(H*1);D	16(G),H;A	E,(P)(H*1);A	56a,H;A	H,H;A(H)(P*1),H;D	12(G),V;A	H,(P)(V*1);A	G,E;B	F,H;A	M,V
A	l2+16(FP),M
Q	a6;a5:
B	m+0(FP),E
A	100a,I;B E,(f);A I,8a;O ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	100a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),P;B	E,H
A	l2+16(FP),M
A	l0+8(FP),V
W	E,E;a6:A	80(H),F;D	32(F),G;A	G,80(H);J	E,E;S	aj;A	96(H),G;A	F,M;u	G,F;T$32,F;K	F,$65536;AT	ai;A	M,80(H);A	104a,I;A	I,F;A(P)(F*1),F;K	F,$3;AS	ae;K	F,$5;AS	aa;K	F,$6;Z	a8;K	F,$8;AU	at;D	12(I),F;A(P)(F*1),F;J	F,F;Z	a7;A	F,88a;B	H,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	88a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),P;A	104a,I;B	E,H;a7:D	16(I),F;A(P)(F*1),F;J	F,F;S	av;Q	at;a8:D	12(I),F;A(P)(F*1),F;J	F,F;Z	a9;A	F,64a;B	H,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	64a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),P;A	104a,I;B	E,H;a9:D	32(I),F;A(F)(P*1),F;J	F,F;Z	at;A	F,60a;B	H,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn36136(SB)
B	m+0(FP),H
A	60a,F;Q	ah;aa:K	F,$4;S	ab;D	12(I),F;A(P)(F*1),F;J	F,F;Z	at;A	F,68a;B	H,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn36136(SB)
B	m+0(FP),H
A	68a,F;Q	ah;ab:D	12(I),F;A(P)(F*1),F;J	F,F;Z	ac;A	F,80a;B	H,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	80a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),P;A	104a,I;B	E,H;ac:D	16(I),F;A(P)(F*1),F;K	F,$3;S	at;D	20(I),F;A(F)(P*1),F;J	F,F;Z	ad;A	F,76a;B	H,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	76a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),P;A	104a,I;B	E,H;ad:D	24(I),F;A(F)(P*1),F;J	F,F;Z	at;A	F,72a;B	H,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn36136(SB)
B	m+0(FP),H
A	72a,F;Q	ah;ae:J	F,F;S	af;D	48(I),F;A(P)(F*1),F;J	F,F;Z	at;D	12(I),F;A(P)(F*1),F;J	F,F;Z	at;D	24(I),G;K	F,G;S	ah;Q	at;af:K	F,$1;S	ag;D	48(I),F;A(P)(F*1),F;J	F,F;Z	at;A	F,G;A(P)(G*1),G;J	G,G;Z	ah;A	F,92a;B	H,E;A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),H
A	92a,F;Q	ah;ag:K	F,$3;S	at;D	40(I),F;A(P)(F*1),F;J	F,F;Z	at;ah:B	H,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB);A	104a,I
B	m+0(FP),H
Q	at;ai:O Hp5(SB);Q	as;aj:A	104a,F;A	F,G;A	V,(P)(G*1);D	16(F),G;A	E,(P)(G*1);A	M,G;A(P)(G*1),G;D	12(F),I;A	G,(P)(I*1);Q	an;ak:W	E,E;Q	ar;al:J	E,E;S	am;W	E,E;Q	ar;am:A	E,I
A	l0+8(FP),H
A	H,(G)(I*1)
A	l2+16(FP),I
A	I,I;A(I)(G*1),I;D	12(E),H;A	I,(G)(H*1);B	F,H;A	E,F;an:B	H,F;A	104a,E;Q	ar;ao:B	E,F;W	E,E;Q	ar;ap:O Hp5(SB);aq:AE	E,E;Q	aq;ar:T$32,80(F)
A E,r0+24(FP)
c
as:Q	as;at:T$32,80(H);B	H,E;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
W	E,E;Q	ar;au:
B	m+0(FP),H
B	32(H),P;A	104a,I;av:D	16(F),G;A(G)(P*1),G;A	G,96a;D	12(F),M;A(M)(P*1),M;J	M,M;Z	aw;A	F,108a;A	M,84a;B	H,E;A	M,I;B E,(f);A I,8a;O ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	84a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB);A	108a,F
B	m+0(FP),H
aw:B	H,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB);A	96a,F;J	F,F;S	au;A	104a,I
B	m+0(FP),H
Q	at;ax:Q	ax

TEXT ·Fn36337(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;B	32(E),M;K	H,$65536;AT	a0;D-32(P),H;A	H,80(E);K	F,I;AA	a2;W	G,G;A$-1,H;Q	a4;a0:O Hp5(SB);a1:AE	E,E;Q	a1;a2:T$32,80(E);A	F,E
A E,r0+16(FP)
c
a3:w	H;AC	G;a4:D(F)(G*1),P;K	I,P;AD	a5;A	P,V;U(M)(V*1),V;T$95,V;U	R9B,V;K	V,$94;AH	a3;a5:B	·_consts+2000(SB),V;r	V,M;C(M),M;B	64(E),V;j	V,M;AA	aa;B	56(E),V;y$4,M;B(V)(M*1),N;B	8(V)(M*1),M;B	Ty6(SB),I;j	N,I;S	a9
B	E,m+0(FP)
A	F,l1+12(FP)
A	H,32a;A	G,36a;A	P,28a;B(M),F;A	P,I;B	M,G;O	F
B	m+0(FP),F
K	40(F),$0;S	a8;A	28a,G;D(E)(G*1),I
A	l1+12(FP),H
K	H,I;AH	a6;A	32a,G;u	E,G;w	G;q$-2,G;T	E,G;T	H,G;A	36a,I;D(G)(I*1),P;Q	a7;a6:A	G,P;a7:B	F,E;A	P,F;Q	a2;a8:W	E,E
A E,r0+16(FP)
c
a9:B	N,E;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);AE	E,E

TEXT ·Fn36408(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;B	32(E),M;K	H,$65536;AT	a0;D-32(P),H;A	H,80(E);K	F,I;AA	a2;W	G,G;A$-1,H;Q	a4;a0:O Hp5(SB);a1:AE	E,E;Q	a1;a2:T$32,80(E);A	F,E
A E,r0+16(FP)
c
a3:w	H;AC	G;a4:D(F)(G*1),P;K	I,P;AD	a5;A	P,V;U(M)(V*1),V;T$95,V;U	R9B,V;K	V,$94;AH	a3;a5:B	·_consts+2008(SB),V;r	V,M;C(M),M;B	64(E),V;j	V,M;AA	aa;B	56(E),V;y$4,M;B(V)(M*1),N;B	8(V)(M*1),M;B	Ty6(SB),I;j	N,I;S	a9
B	E,m+0(FP)
A	F,l1+12(FP)
A	H,32a;A	G,36a;A	P,28a;B(M),F;A	P,I;B	M,G;O	F
B	m+0(FP),F
K	40(F),$0;S	a8;A	28a,G;D(E)(G*1),I
A	l1+12(FP),H
K	H,I;AH	a6;A	32a,G;u	E,G;w	G;q$-2,G;T	E,G;T	H,G;A	36a,I;D(G)(I*1),P;Q	a7;a6:A	G,P;a7:B	F,E;A	P,F;Q	a2;a8:W	E,E
A E,r0+16(FP)
c
a9:B	N,E;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);AE	E,E

TEXT ·Fn36417(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;B	32(E),M;K	H,$65536;AT	a0;D-32(P),H;A	H,80(E);K	F,I;AA	a2;W	G,G;A$-1,H;Q	a4;a0:O Hp5(SB);a1:AE	E,E;Q	a1;a2:T$32,80(E);A	F,E
A E,r0+16(FP)
c
a3:w	H;AC	G;a4:D(F)(G*1),P;K	I,P;AD	a5;A	P,V;U(M)(V*1),V;T$95,V;U	R9B,V;K	V,$94;AH	a3;a5:B	·_consts+2016(SB),V;r	V,M;C(M),M;B	64(E),V;j	V,M;AA	aa;B	56(E),V;y$4,M;B(V)(M*1),N;B	8(V)(M*1),M;B	Ty6(SB),I;j	N,I;S	a9
B	E,m+0(FP)
A	F,l1+12(FP)
A	H,32a;A	G,36a;A	P,28a;B(M),F;A	P,I;B	M,G;O	F
B	m+0(FP),F
K	40(F),$0;S	a8;A	28a,G;D(E)(G*1),I
A	l1+12(FP),H
K	H,I;AH	a6;A	32a,G;u	E,G;w	G;q$-2,G;T	E,G;T	H,G;A	36a,I;D(G)(I*1),P;Q	a7;a6:A	G,P;a7:B	F,E;A	P,F;Q	a2;a8:W	E,E
A E,r0+16(FP)
c
a9:B	N,E;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);AE	E,E

TEXT ·Fn36590(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),F;A	F,56a;T$-16,F;A	F,80(E);A$124,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;A	E,76a
B	m+0(FP),F
B	32(F),G;J	E,E;Z	a1;D-4(E),H;A	H,H;U(G)(H*1),H;J$3,H;S	a0;J	E,E;Q	a1;a0:B	G,80a;A	E,I;A$124,M;B	F,E;W	F,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	76a,G;J	G,G;A	G,E
B	m+0(FP),F
B	80a,G;a1:S	a2;B	F,G;A	56a,I;W	E,E;Q	ac;a2:D	4(E),H
A	l0+8(FP),M
A	M,(G)(H*1);D	16(E),H;B$137438953475,M;B	M,(G)(H*1);B	F,E
A	l2+16(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,52a;D	1(E),I;A	I,64a
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;A	E,72a
B	m+0(FP),F
B	32(F),G;J	E,E;Z	a3;A	52a,H;K	H,$-1;Z	a3;B	G,80a;A	E,I;A	64a,M;B	F,E
A	l2+16(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	72a,E
B	m+0(FP),F
B	80a,G;a3:A	76a,I;D	12(I),H;A	E,(G)(H*1);J	E,E;Z	ab
A	l1+12(FP),G
J	G,G;S	a4;B	F,G;A	56a,I;A	76a,E;Q	ac;a4:A	56a,H;T$-4,H;B	F,E;A	G,I;A	H,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn36788(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	ad;K	E,$-1;Z	aa;J	E,E;S	a5;B	32(G),F;A	56a,I;D-4(I),H;A(F)(H*1),H;Q	a8;a5:B	G,E
A	l1+12(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,48a;D	1(E),I;A	I,60a
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;J	E,E;Z	a7;A	48a,H;K	H,$-1;S	a6;J	E,E;Q	a7;a6:A	E,68a;B	G,88a;A	E,I;A	60a,M;B	F,E
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	68a,G;J	G,G;A	G,E
B	m+0(FP),F
B	88a,G;a7:Z	a9;A	56a,I;A	E,H;B	G,M;B	F,G;B	M,F;a8:A	76a,E;D	8(E),M;A	H,(F)(M*1);Q	ac;a9:B	F,G;aa:B	G,E;A	72a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
A	76a,I;ab:B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),G
A	56a,I;W	E,E;ac:A	I,80(G)
A E,r0+24(FP)
c
ad:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn36599(SB),$96-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;D	184(I),H;A	H,76a;U(H)(G*1),M;J	M,M;S	a2;D	332(I),M;A(M)(G*1),M;K	M,$-1;Z	a2;D	256(I),M;A(M)(G*1),M;J	M,M;S	a2;D	820(I),H;A	H,72a;A(H)(G*1),G;A	G,48a;T$5,G;A	G,44a;A	I,F;A	G,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn36699(SB);C 16a,E;J	E,E;Z	a0
B	m+0(FP),E
A	l0+8(FP),I
Q	a1;a0:
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),I
D	812(I),G;A(G)(F*1),G;A	72a,H;T(F)(H*1),G;A	G,G;t$88,(F)(G*1);D	828(I),G;A	44a,H;A	H,(F)(G*1);D	824(I),G;A	48a,H;w	H;A	H,(F)(G*1);a1:B E,(f);A I,8a;O ·gcasmFwdFn36709(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a9
A	l0+8(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn36714(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),G
A	l0+8(FP),I
a2:D	275(I),H;t$0,(G)(H*1);A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn36594(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),F
A	l0+8(FP),I
D	276(I),G;A$0,(F)(G*1);D	264(I),G;A$0,(F)(G*1);D	256(I),G;B$1,(F)(G*1);D	212(I),G;A(G)(F*1),F;J	F,F;Z	a3;A	G,72a;A	F,60a;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	60a,I;A	E,F
B	m+0(FP),E
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn30705(SB)
B	m+0(FP),E
B	32(E),F;A	72a,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	72a,G;A$0,(F)(G*1)
A	l0+8(FP),I
a3:B E,(f);A I,8a;O ·gcasmFwdFn36632(SB)
B	m+0(FP),E
K	40(E),$0;S	a9;B	32(E),F
A	l0+8(FP),G
K	G,$-884;Z	a7;D	884(G),H;A	H,H;A(H)(F*1),M;K	M,$26626304;Z	a4;D	888(G),H;A$0,(F)(H*1);A	M,H;t$0,(F)(H*1);Q	a7;a4:B	H,80a;A$256,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;B	80a,H;A	E,(G)(H*1);J	E,E;S	a5;A$26626304,(G)(H*1);W	E,E;Q	a6;a5:A	E,H;t$0,(G)(H*1);A$256,E;a6:
A	l0+8(FP),H
D	888(H),M;A$0,(G)(M*1);D	892(H),M;A	E,(G)(M*1);B	F,E;B	G,F;A	H,G;a7:D	896(G),H;A$0,(F)(H*1);A	76a,H;U(F)(H*1),M;J	M,M;S	a8;D	696(G),M;A(M)(F*1),I;J	I,I;Z	a8;A	M,72a;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	72a,G;A$0,(F)(G*1)
A	l0+8(FP),G
A	76a,H;a8:D	296(G),M;A(M)(F*1),P;J	P,P;Z	aa;A	M,72a;Q	ah;a9:
c
aa:B$0,(F)(M*1);D	740(G),M;A(M)(F*1),M;J	M,M;S	af;ab:D	740(G),H;A	H,H;B$0,(F)(H*1);D	752(G),H;B$0,(F)(H*1);D	748(G),H;t$0,(F)(H*1);D	860(G),H;A$4096,(F)(H*1);D	628(G),H;A$0,(F)(H*1);D	660(G),H;A	H,72a;D	268(G),H;A	H,68a;T$768,G;A	G,64a;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	72a,G;t$0,(F)(G*1);A	68a,G;t$0,(F)(G*1);A	64a,G;A$0,(F)(G*1)
A	l0+8(FP),G
D	638(G),H;t$0,(F)(H*1);D	632(G),H;A$0,(F)(H*1);D	216(G),H;A	H,72a;T$640,G;A	G,68a;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	72a,G;t$0,(F)(G*1);A	68a,G;A$0,(F)(G*1);A	76a,G;U(G)(F*1),G;J	G,G;S	ad
A	l0+8(FP),G
D	728(G),H;A$0,(F)(H*1);D	736(G),H;A(H)(F*1),I;J	I,I;Z	ac;A	H,76a;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;A	76a,G;A$0,(F)(G*1)
A	l0+8(FP),G
ac:D	732(G),E;A$0,(F)(E*1);ad:
c
ae:A	G,M;af:A	M,G;A(F)(G*1),F;A	F,52a;A	M,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	52a,G;J	G,G;S	ae
A	l0+8(FP),G
Q	ab;ag:A	G,P;ah:D	12(P),G;A(G)(F*1),F;A	F,56a;A	P,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	56a,G;J	G,G;S	ag
A	l0+8(FP),G
A	76a,H;A	72a,M;Q	aa

TEXT ·Fn36691(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
A	80(E),F;A	F,72a;T$-48,F;A	F,80(E);B E,(f);A I,8a;O ·gcasmFwdFn36688(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;J	E,E;AF	a0;A	72a,I;A$-1,G;Q	a6;a0:
A	l3+20(FP),G
J	G,G;AF	a1;B	F,E
A	l0+8(FP),I
A$8960555,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn36713(SB)
B	m+0(FP),G
K	40(G),$0;S	a4;B	G,F;A	72a,I;A$-1,G;Q	a6;a1:B	32(F),N;A	72a,M;D-16(M),R;A$0,(N)(R*1);D-24(M),R
A	l1+12(FP),X
A	X,(N)(R*1);D-32(M),R;B$4294967300,X;B	X,(N)(R*1);D-12(M),R
A	l2+16(FP),X
A	X,(N)(R*1);D-20(M),R;A	G,(N)(R*1)
A	l0+8(FP),I
D	768(I),G;A(G)(N*1),G;T$48,G;A(G)(N*1),G;D-40(M),N;D-36(M),H;D-32(M),P;B	F,E;A	G,F;A	N,M;A$2,V;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn36661(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a4;J	E,E;S	a2;A$7,F;Q	a3;a2:B	32(G),F;D	28(E),H;A(H)(F*1),F;a3:A	F,76a;A	E,I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn36628(SB)
B	m+0(FP),F
K	40(F),$0;Z	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:B	32(F),G;A	72a,I;D-40(I),H;A(H)(G*1),G;A	76a,H;K	H,$1;A$-1,H;v	H,G;a6:A	I,80(F);A	G,E
A E,r0+24(FP)
c

TEXT ·Fn37022(SB),$112-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B l3+24(FP),H
B	32(E),G;B	G,96a;A	80(E),I;A	I,72a;T$-240,I;A	I,64a;A	I,80(E);W	F,F;A$200,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	72a,F;D-12(F),G;B	96a,H;AK$7936,(H)(G*1);D-16(F),G;A$0,(H)(G*1)
B	l3+24(FP),P
J	P,P;Z	a0;A	G,76a
A	l2+16(FP),V
W	E,E;W	I,I;Q	aa;a0:
B	m+0(FP),E
A	80(E),G;D-16(G),P;A	P,80(E);D-12(F),P;A	P,P;U(P)(H*1),V;J	V,V;S	a4;B	P,88a;D-16(F),V;A	V,V;B	V,80a;A(H)(V*1),N;K	N,$135;S	a1;D-11(F),N;A	N,N;U(N)(H*1),N;W$-128,N;Q	a3;a1:A	G,68a;K	N,$136;S	a2;A	64a,I;B E,(f);A I,8a;O ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),F;B	80a,G;A$0,(F)(G*1);A	72a,F;W	N,N;a2:T$-11,F;A	64a,I;A	N,M;A$1,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn36923(SB)
B	m+0(FP),E
B	32(E),H;A	68a,G;A$128,N;a3:D-1(G),P;t	R10B,(H)(P*1);D-1(G),F;A	64a,I;A$135,M;A$1,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn36923(SB)
B	m+0(FP),E
A	64a,I;B E,(f);A I,8a;O ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),H;B	88a,G;t$1,(H)(G*1);B	80a,G;A$0,(H)(G*1);A	72a,F;a4:
A	l1+12(FP),G
J	G,G;Z	a5;D-16(F),P;A	P,P;B	P,88a;A(H)(P*1),V;W	I,I;Q	a7;a5:A	F,80(E);W	E,E
A E,r0+32(FP)
c
a6:A	72a,F;A	G,I;A	H,G;a7:A	I,56a;K	V,$136;S	a8;A	64a,I;B E,(f);A I,8a;O ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),F;B	88a,G;A$0,(F)(G*1)
A	l1+12(FP),G
A	56a,I;W	V,V;a8:D-136(V),P;Al	P;A	G,H;u	I,H
A	l0+8(FP),G
D(G)(I*1),F;K	P,H;As	P,H;A	H,52a;A	64a,I;A	V,M;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn36924(SB)
B	m+0(FP),E
B	32(E),G;B	88a,P;A(P)(G*1),V;A	52a,N;T	N,V;A	V,(G)(P*1);A	56a,G;T	N,G
A	l1+12(FP),H
K	H,G;AN	a6;A	72a,F;Q	a5;a9:A	P,E;A	N,I;B	R,P;aa:K	E,$136;S	ab;A	I,60a
B	m+0(FP),E
A	64a,I;B E,(f);A I,8a;O ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),H;A	76a,F;A$0,(H)(F*1);A	72a,F;A	76a,G;A	60a,I
B	l3+24(FP),P
A	l2+16(FP),V
W	E,E;ab:D-136(E),N;Al	N;B	P,R;u	I,P;D(V)(I*1),X;K	N,P;AH	ac;A	P,N;ac:J	N,N;Z	ah;A	N,P;q$3,N;K	P,$4;AH	ad;W	M,M;Q	aj;ad:W	M,M;ae:D(M)(E*1),d;D(d)(F*1),d;D-240(d),d;T	M,X;Q	ag;af:AC	N;w	d;w	X;ag:A	X,g;U(H)(g*1),g;A	d,E;U(H)(E*1),M;W	g,M;t	DIB,(H)(E*1);K	N,$1;S	af;A	P,N;ah:A(H)(G*1),P;T	N,P;A	P,(H)(G*1);T	I,N;K	R,N;AN	a9;Q	a0;ai:A	R,P
B	l3+24(FP),R
A	V,M
A	l2+16(FP),V
aj:D(E)(F*1),d;D(d)(M*1),g;D-240(g),g;A	g,g;U(H)(g*1),V;D(M)(X*1),R;A	R,R;U(H)(R*1),R;W	R,V;t	R9B,(H)(g*1);D(d)(M*1),V;D-239(V),V;A	V,V;U(H)(V*1),R;D(M)(X*1),g;D	1(g),g;A	g,g;U(H)(g*1),g;W	g,R;t	R11B,(H)(V*1);D(d)(M*1),V;D-238(V),V;D(M)(X*1),R;D	2(R),R;A	R,R;U(H)(R*1),R;A	V,V;U(H)(V*1),g;W	R,g;t	R15B,(H)(V*1);D(d)(M*1),V;D-237(V),V;D(M)(X*1),R;D	3(R),R;A	R,R;U(H)(R*1),R;A	V,V;U(H)(V*1),d;W	R,d;t	R13B,(H)(V*1);D	4(M),V;A	P,R;q$-4,P;K	P,V;S	ai;J	N,N;S	ak
A	l2+16(FP),V
A	R,N
B	l3+24(FP),R
Q	ah;ak:A	R,P
B	l3+24(FP),R
A	V,M
A	l2+16(FP),V
Q	ae

TEXT ·Fn37029(SB),$24-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);K	H,$2147483646;AN	a1;D(H)(H*1),G;K	F,G;AA	a1;B	32(E),E;J	H,H;Z	a0;A	I,F;Q	a6;a0:W	F,F;Q	a4;a1:
B	E,m+0(FP)
B E,(f);O ·gcasmFwdFn37036(SB)
B	m+0(FP),F
K	40(F),$0;S	a2;O Hp5(SB);Q	a3;a2:
c
a3:Q	a3;a4:T	I,F;A	F,F;t$0,(E)(F*1)
c
a5:AC	H;T$2,I;w	M;a6:A	M,P;U(E)(P*1),P;A	P,V;q$15,P;A	P,N;z$8,P;T$65526,N;q$55552,N;D(N)(P*1),P;D	22272(P),P;AB$8,P;D	1(I),N;A	N,N;t	R8B,(E)(N*1);AB$4,V;D	65526(V),P;AB$8,P;q$217,P;D(P)(V*1),P;D	87(P),P;A	I,V;t	R8B,(E)(V*1);K	H,$1;S	a5;A	F,I;A	G,F;Q	a4

TEXT ·Fn37037(SB),$0-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),E;T$-4,E;A	I,(G)(E*1);J	F,F;Z	a1;A	F,I;q$3,F;K	I,$4;AH	a0;W	H,H;Q	a5;a0:W	I,I;Q	a3;a1:
c
a2:AC	F;w	I;a3:A(E)(G*1),H;T	I,H;A	H,H;t$0,(G)(H*1);K	F,$1;S	a2;Q	a1;a4:A	M,I;a5:A(E)(G*1),M;T	H,M;A	M,M;t$0,(G)(M*1);A(E)(G*1),M;D(M)(H*1),M;D	1(M),M;A	M,M;t$0,(G)(M*1);A(E)(G*1),M;D(M)(H*1),M;D	2(M),M;A	M,M;t$0,(G)(M*1);A(E)(G*1),M;D(M)(H*1),M;D	3(M),M;A	M,M;t$0,(G)(M*1);T$4,H;A	I,M;q$-4,I;K	I,H;S	a4;J	F,F;Z	a1;A	H,I;Q	a3

TEXT ·Fn37081(SB),$32-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),H;D	4(I),M;A(M)(H*1),M;D	8(I),P;A(P)(H*1),P;K	P,M;AU	a1;B	·_consts+952(SB),M;r	M,H;C(H),H;B	64(E),M;j	M,H;AA	a5;B	56(E),M;y$4,H;B(M)(H*1),V;B	8(M)(H*1),G;B	Ty5(SB),H;j	V,H;S	a4
B	E,m+0(FP)
A	F,l1+12(FP)
B(G),H;z$2,P;D	64(P),F;O	H
B	m+0(FP),H
K	40(H),$0;S	a3;J	E,E;S	a0;W	I,I;Q	a2;a0:B	32(H),H;D	4(E),F;A(F)(H*1),G;D(E)(G*4),I;D	56(I),I;A	I,I;B$0,(H)(I*1);D(E)(G*4),I;D	48(I),I;A	I,I;B$0,(H)(I*1);D(E)(G*4),I;D	40(I),I;A	I,I;B$0,(H)(I*1);D(E)(G*4),I;D	32(I),I;A	I,I;B$0,(H)(I*1);D(E)(G*4),G;D	24(G),G;A	G,G;B$0,(H)(G*1);D	8(E),G;T$10,(H)(G*1);A(F)(H*1),M
A	l1+12(FP),F
A	E,I;a1:D	4(I),G;D	1(M),P;A	P,(H)(G*1);D(I)(M*4),G;D	24(G),G;A	G,G;A	F,(H)(G*1);a2:A	I,E
A E,r0+16(FP)
c
a3:W	E,E
A E,r0+16(FP)
c
a4:B	V,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a5:O	Tbnd(SB);AE	E,E

TEXT ·Fn37258(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),P;A	H,V;u	P,H;B	32(E),P;K	H,$65536;AF	a0;O Hp5(SB);Q	ae;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
D-32(V),H;A	H,80(E);K	F,$1;S	a7;J	I,I;S	a1;W	V,V;Q	a5;a1:D	20(I),H;A(H)(P*1),V;J	V,V;AU	a2;W	V,V;Q	a5;a2:D-1(V),N;A	N,(P)(H*1);D	28(I),H;A(H)(P*1),H;K	V,$1;Z	a3;D(H)(V*4),N;D-8(N),N;A	N,N;A(N)(P*1),N;Q	a4;a3:W	N,N;a4:D	16(I),R;A	N,(P)(R*1);D(H)(V*4),H;D-4(H),H;A	H,H;A(H)(P*1),V;A$0,(P)(H*1);a5:A	V,52a;A	V,H;A(H)(P*1),H;D-1(H),N;C	N,F;A$399,R;AB	F,R;K	N,$8;SETLS	R10B;U	R10B,N;q	R,N;AI$0,N;AH	a6;B	·_consts+2024(SB),H;B	·_consts+2032(SB),N;r	P,N;C(N),N;B	64(E),R;A(H)(P*1),H;j	R,N;AA	ad;B	56(E),P;y$4,N;B(P)(N*1),R;B	8(P)(N*1),G;B	Ty8(SB),P;j	R,P;S	ac;B(G),P;A	H,I;A$9755685,F;W	M,M;n$-24;O	P;n$24
B	m+0(FP),E
K	40(E),$0;S	a8;B	32(E),F
A	l0+8(FP),G
T$8,G;A$11,(F)(G*1);A	52a,I;B E,(f);A I,8a;O ·gcasmFwdFn16142(SB)
B	m+0(FP),F
K	40(F),$0;S	a8;Q	ab;a6:B	·_consts+2040(SB),F;D(F)(H*4),F;D-4(F),F;A	F,F;A(F)(P*1),I;B E,(f);A I,8a;O ·gcasmFwdFn16175(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a8;A	E,48a;B	F,E;A	52a,I;B E,(f);A I,8a;O ·gcasmFwdFn16142(SB)
B	m+0(FP),E
K	40(E),$0;S	a8
A	l0+8(FP),I
A	48a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn16145(SB)
B	m+0(FP),G
K	40(G),$0;S	a8;B	G,F;Q	ab;a7:A$12,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn16139(SB)
B	m+0(FP),G
K	40(G),$0;Z	a9;a8:
c
a9:
A	l0+8(FP),E
J	E,E;S	aa;B	G,F;Q	ab;aa:B	32(G),F;T$8,E;A$12,(F)(E*1);B	G,F;ab:T$32,80(F)
c
ac:B	R,E;B	P,I;B	Ty1(SB),F;O	Tsig(SB);ad:O	Tbnd(SB);ae:Q	ae

TEXT ·Fn37381(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
AJ	AL,(E);A$104,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;J	E,E;Z	a2
B	m+0(FP),G
B	32(G),H
A	l0+8(FP),F
J	F,F;S	a0;D	32(E),F;B$0,(H)(F*1);D	20(E),F;B$0,(H)(F*1);D	16(E),F;A$-1,(H)(F*1);D	12(E),F;AK$0,(H)(F*1);D	8(E),F;A$656191,(H)(F*1);D	6(E),F;AK$1,(H)(F*1);D	4(E),F;t$0,(H)(F*1);D	40(E),F;B$0,(H)(F*1);D	48(E),F;B$0,(H)(F*1);D	56(E),F;B$0,(H)(F*1);D	64(E),F;AK$0,(H)(F*1);D	88(E),F;A$0,(H)(F*1);D	84(E),F;AK$0,(H)(F*1);D	80(E),F;A$0,(H)(F*1);D	72(E),F;B$0,(H)(F*1);D	68(E),F;A$-2118778880,(H)(F*1);Q	a1;a0:A	E,52a;B	H,56a;A	E,I;A$104,M;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	52a,E;B	56a,H;a1:D	5(E),F;t$1,(H)(F*1);A	E,F;A$0,(H)(F*1);a2:
A E,r0+16(FP)
c

TEXT ·Fn37545(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	ad;a0:B	32(E),H;D-32(P),M;A	M,80(E);D	16(I),M;A(H)(M*1),M;J	M,M;Z	a7
B	E,m+0(FP)
A	I,l0+8(FP)
A	I,M;B	M,48a;D	24(I),P;A	P,44a;A(H)(P*1),V;A(M)(H*1),N;J	V,V;Z	a1;B	64(E),H;C	V,V;j	H,V;AA	ac;B	56(E),H;y$4,V;B(V)(H*1),R;B	8(V)(H*1),G;B	Ty9(SB),H;j	R,H;S	ab;B(G),H;A	N,I;n$-16;O	H;n$16
B	m+0(FP),H
K	40(H),$0;S	a4;B	32(H),E;B	H,F;Q	a6;a1:J	F,F;Z	a2;D	4(F),V;A(V)(H*1),V;J	V,V;S	a3;a2:A	N,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),E;Q	a6;a3:D	8(F),R;B	64(E),X;C	V,V;A(R)(H*1),H;j	X,V;AA	aa;B	56(E),R;y$4,V;B(V)(R*1),X;B	8(V)(R*1),G;B	Ty9(SB),V;j	X,V;S	a9;B(G),M;A	H,I;A	N,F;n$-16;O	M;n$16
B	m+0(FP),H
K	40(H),$0;Z	a5;a4:
c
a5:B	32(H),E;B	H,F;a6:
A	l0+8(FP),G
D	16(G),I;D	8(G),H;B$-1,(E)(H*1);B	48a,H;B$0,(E)(H*1);A	I,I;B$0,(E)(I*1);A	44a,I;B$0,(E)(I*1);D	32(G),I;B$0,(E)(I*1);T$40,G;B$0,(E)(G*1);Q	a8;a7:B	E,F;a8:T$32,80(F)
c
a9:B	X,E;B	V,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:Q	ad

TEXT ·Fn37553(SB),$0-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;D	60(I),F;A(F)(E*1),F;D	84(I),G;A(G)(E*1),H;NOTL	F;J	H,H;Z	a0;D	48(I),H;A(H)(E*1),H;W	M,M;Q	a5;a0:D	88(I),G;A(G)(E*1),H;J	H,H;Z	a1;D	52(I),H;A(H)(E*1),H;W	M,M;Q	a3;a1:D	16(I),G;u	F,(E)(G*1)
c
a2:T$4,H;a3:A	H,P;A(E)(P*1),V;A	V,N;u	F,V;w	M;K	N,V;A$0,N;BB	V,N;A	N,(E)(P*1);A(G)(E*1),P;K	P,M;AN	a2;Q	a1;a4:T$4,H;a5:A	H,P;A(E)(P*1),V;A	V,N;u	F,V;w	M;K	N,V;A$0,N;BB	V,N;A	N,(E)(P*1);A(G)(E*1),P;K	P,M;AN	a4;Q	a0

TEXT ·Fn37592(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;D	16(I),H;A(G)(H*1),P;K	P,$23687;Z	a0
A	F,l1+12(FP)
A	H,44a;B E,(f);A I,8a;A F,12a;O ·Fn37545(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),G
A	l1+12(FP),F
A	l0+8(FP),I
A	44a,H
A	l2+16(FP),M
a0:A$23687,(G)(H*1);J	M,M;Z	a3;A	I,H;A(G)(H*1),P;J	P,P;S	a1;B	H,48a;A$288,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37541(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),F;B	48a,G;A	E,(F)(G*1);J	E,E;Z	a2
A	l0+8(FP),I
D	24(I),H;A$23688,(F)(H*1);T$20,I;A$23689,(F)(I*1)
A	l2+16(FP),M
A	E,P;B	F,G;a1:D	264(P),F;A$0,(G)(F*1);D	256(P),F;A$0,(G)(F*1);D	248(P),F;A$0,(G)(F*1);D	240(P),F;A$0,(G)(F*1);D	232(P),F;A	M,(G)(F*1);D	280(P),F;B$0,(G)(F*1);D	4(P),F;A	M,(G)(F*1);A	P,F;A$0,(G)(F*1);W	E,E
A E,r0+24(FP)
c
a2:A$5,E
A E,r0+24(FP)
c
a3:A$11,E
A E,r0+24(FP)
c
a4:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn37637(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;A	I,H;A(H)(G*1),P;J	P,P;S	a0
A	I,l0+8(FP)
B	H,64a;A$312,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37541(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a4;J	E,E;Z	a6;B	32(G),H
A	l0+8(FP),V
T$24,V;A$23706,(H)(V*1);B	64a,V;A	E,(H)(V*1);D	8(E),V;B$-1,(H)(V*1);D	16(E),V;B$0,(H)(V*1);A	E,V;B$0,(H)(V*1);D	24(E),V;B$0,(H)(V*1);D	32(E),V;B$0,(H)(V*1);D	40(E),V;B$0,(H)(V*1)
A	l1+12(FP),F
A	l2+16(FP),M
B	H,G;A	E,P
B	m+0(FP),E
a0:D	12(M),H;A(H)(G*1),H;J	H,H;S	a1;A$8,E;Q	a5;a1:A	H,V;A(G)(V*1),V;J	V,V;Z	a2;A$8,E;Q	a5;a2:T$4,H;A(H)(G*1),H;D-257(H),V;K	V,$-256;AD	a3;A$8,E;Q	a5;a3:A	P,60a;D	48(P),V;A	H,(G)(V*1);D	52(P),I;W	F,F;A$257,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB)
A	l2+16(FP),M
T$16,M
B	m+0(FP),E
A	60a,I
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37544(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:
A E,r0+24(FP)
c
a6:A$5,E
A E,r0+24(FP)
c

TEXT ·Fn3773(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
AJ	AL,(E);J	I,I;Z	a7;J	F,F;Z	a6
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),G;D	3(F),H;q$-4,H;A	H,44a;D	8(I),M;A	M,52a;A	H,(G)(M*1);A$1,I;A$20,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn4329(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),F;J	E,E;Z	a5;A	E,48a;D	4(E),H;A$0,(F)(H*1);A	52a,H;A(F)(H*1),I;A	44a,H;A	H,M;NOTL	H;D	8(E),P;K	I,H;A$0,H;BE	I,H;T	M,H;K	I,M;As	H,I;A	I,(F)(P*1);B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn4327(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a1;B	32(F),G;A	48a,I;A	I,H;A	E,(G)(H*1);J	E,E;Z	a0
A	l0+8(FP),F
A	F,H;A	I,(G)(H*1);Q	a3;a0:B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn4330(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:B	32(F),F
A	l0+8(FP),G
A	G,I;A	E,(F)(I*1);J	E,E;Z	a4;A	E,I;B	F,H;A	G,F;B	H,G;a3:D	4(F),H;A	I,(G)(H*1);T$12,F;A$1,(G)(F*1);W	E,E
A E,r0+16(FP)
c
a4:A$2,E
A E,r0+16(FP)
c
a5:
A	l0+8(FP),G
A	G,G;A$0,(F)(G*1);A$2,E
A E,r0+16(FP)
c
a6:A$9,E
A E,r0+16(FP)
c
a7:A$3,E
A E,r0+16(FP)
c

TEXT ·Fn37764(SB),$80-8
L
B m+0(FP),E
A	80(E),F;A	F,52a;D-16(F),G;A	G,80(E);B	104(E),G;B	112(E),H;B	56(G),G;D-4(F),P;D-8(F),M;B	E,I;A	P,F;B	H,E;n$-24;O	G;n$24;s	E,G;J	G,G;S	ab
B	m+0(FP),E
B	32(E),F;A	52a,G;D-4(G),H;A(H)(F*1),H;J	H,H;Z	a9;K	H,$-1;Z	a6;A	H,56a;T$-8,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;J	E,E;S	a0
B	m+0(FP),E
Q	a6;a0:A	E,60a;A	56a,F;w	F;A	F,G;AY$4,F;A	G,G;y$2,G;K	F,$65536;AH	a1;B	G,F;Aj$32,F;J	F,F;A$-1,F;v	F,G;a1:A	G,64a
B	m+0(FP),E
A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E;A	E,68a;J	E,E;S	a2
B	m+0(FP),I
Q	a5;a2:
B	m+0(FP),I
B	32(I),G;D-4(E),H;A	H,H;U(G)(H*1),G;J$3,G;S	a3;J	E,E;Q	a5;a3:A	64a,M;J	M,M;S	a4;J	E,E;Q	a5;a4:W	F,F;A	E,G;B	I,E;A	G,I;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	68a,F;J	F,F;A	F,E
B	m+0(FP),I
a5:S	a7;B	I,E;A	60a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
a6:A$70,I;B E,(f);A I,8a;O ·gcasmFwdFn37753(SB);O Hp5(SB);Q	ad;a7:B	104(I),G;B	112(I),H;B	48(G),G;A	E,F;A	60a,M;B	H,E;n$-24;O	G;n$24;s	E,G;J	G,G;Z	a8
B	m+0(FP),E
A	60a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	68a,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB);Q	ab;a8:
B	m+0(FP),G
B	32(G),F;B	G,E;A	52a,G;A	68a,I;Q	aa;a9:A$28254692,I;aa:r	·_consts+360(SB),F;A	I,(F);A	G,80(E)
c
ab:
B	m+0(FP),E
A$71,I;B E,(f);A I,8a;O ·gcasmFwdFn37753(SB);O Hp5(SB);ac:AE	E,E;Q	ac;ad:Q	ad

TEXT ·Fn37772(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
A	80(E),F;A	F,84a;D-16(F),G;A	G,80(E);T$-4,F;A$28254700,M;A$28254704,H;A$1,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn14097(SB);C 32a,E
B	m+0(FP),G
B	32(G),V;K	E,$-1;S	a0;B	·_consts+168(SB),F;A$44,(V)(F*1);A$-1,I;Q	a3;a0:A	E,92a;B	·_consts+808(SB),F;A(F)(V*1),I;A	I,88a;A	80(G),F;A	F,80a;T$-16,F;A	F,80(G);B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),I
B	104(I),F;B	112(I),G;B	232(F),F;A	80a,N;T$-4,N;A	88a,M;A	E,H
A	l1+12(FP),P
A	l2+16(FP),V
B	G,E;B	F,G;A	92a,F;n$-40;O	G;n$40;s	E,F
B	m+0(FP),G
B	32(G),H;J	F,F;Z	a1;B	·_consts+168(SB),I;A	F,(H)(I*1);A	80a,F;A$-1,I;Q	a2;a1:A	80a,F;D-4(F),I;A(I)(H*1),I;a2:A	F,80(G);a3:A	84a,F;A	F,80(G);A	I,E
A E,r0+24(FP)
c

TEXT ·Fn37792(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2048(SB),G;U(G)(F*1),G;J	G,G;Z	a0;A$-1,E;Q	a6;a0:B	·_consts+2056(SB),G;A(F)(G*1),H;J	H,H;S	a1;A$28254756,(F)(G*1);A$28254756,H;a1:B	·_consts+2064(SB),G;A(F)(G*1),G;K	G,$32;S	a5
B	E,m+0(FP)
A	I,l0+8(FP)
A$260,I;B E,(f);A I,8a;O ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;J	E,E;Z	a3;D-4(E),H;A	H,H;U(H)(G*1),H;J$3,H;S	a2;J	E,E;Q	a3;a2:A	E,52a;B	G,56a;A	E,I;A$260,M;B	F,E;W	F,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	52a,G;J	G,G;A	G,E;B	56a,G;a3:S	a4;A$-1,E;Q	a6;a4:B	·_consts+2056(SB),I;A(G)(I*1),I;A	E,M;A	I,(G)(M*1);B	·_consts+2056(SB),I;A	E,(G)(I*1)
A	l0+8(FP),I
B	G,F;A	E,H;W	G,G;a5:B	·_consts+2064(SB),M;D	1(G),P;A	P,(F)(M*1);D(H)(G*4),M;D	132(M),M;A	M,M;A$0,(F)(M*1);D(H)(G*4),G;D	4(G),G;A	G,G;A	I,(F)(G*1);W	E,E;a6:
A E,r0+16(FP)
c

TEXT ·Fn37859(SB),$56-24
L
B m+0(FP),E
l l0+8(FP),X0
B	X0,F;B	F,40a;B	F,G;Aj$52,F;q$2047,F;B	G,I;BTRQ$63,G;B	G,X1;K	F,$1049;AD	ac;K	F,$1024;AD	ab;K	F,$997;AD	a0;Aa	X1,X0;Q	ad;a0:AO	X0,X0;l	·gcf64_3ff0000000000000(SB),X2;AM	X0,X2;SQRTSD	X2,X2;l	·gcf64_3ff0000000000000(SB),X3;AM	X3,X2;Ak	X2,X0;AM	X1,X0;B	X0,E;B$4601133429810003967,F;j	E,F;AU	a3;B$-4616189618054758400,F;j	E,F;AH	a2;l	·gcf64_bff0000000000000(SB),X1;AG	X1,X0;S	a1;JPS	a1;l	·gcf64_fff0000000000000(SB),X7;Q	aa;a1:BD	X0,X0;AR	X1,X1;Ak	X1,X0;Q	ad;a2:B	E,F;Aj$31,E;K	E,$2034237440;AH	ad;B$-4624424114038243328,E;j	F,E;AD	a4;AR	X2,X2;AR	X1,X1;Q	a9;a3:B$9218868437227405311,F;j	E,F;AN	ad;a4:AM	X0,X3;B	X3,E;B	E,F;Aj$32,E;T$614242,E;K	E,$1129316351;AN	a7;K	E,$1074790399;AA	a5;BD	X3,X0;l	·gcf64_3ff0000000000000(SB),X1;AM	X0,X1;Q	a6;a5:l	·gcf64_bff0000000000000(SB),X2;AM	X3,X2;BD	X2,X0;Aa	X0,X1;a6:Ak	X3,X1;Q	a8;a7:AR	X1,X1;a8:A	E,G;AB$20,E;T$-1023,E;A$4294967295,H;ANDQ	H,F;q$1048575,G;T$1072079006,G;AR	X2,X2;Ar	E,X2;A	G,E;y$32,E;ORQ	E,F;l	·gcf64_3dea39ef35793c76(SB),X3;AO	X2,X3;AM	X3,X1;B	F,X0;l	·gcf64_bff0000000000000(SB),X3;AM	X3,X0;a9:l	·gcf64_4000000000000000(SB),X3;AM	X0,X3;Aa	X0,X4;Ak	X3,X0;l	·gcf64_3fe0000000000000(SB),X3;AO	X4,X3;AO	X4,X3;Aa	X0,X5;AO	X0,X0;Aa	X0,X6;AO	X0,X0;l	·gcf64_3fe62e42fee00000(SB),X7;AO	X2,X7;l	·gcf64_3fc39a09d078c69f(SB),X2;AO	X0,X2;l	·gcf64_3fcc71c51d8e78af(SB),X8;AM	X2,X8;AO	X0,X8;l	·gcf64_3fd999999997fa04(SB),X2;AM	X8,X2;AO	X0,X2;l	·gcf64_3fc2f112df3e5244(SB),X8;AO	X0,X8;l	·gcf64_3fc7466496cb03de(SB),X9;AM	X8,X9;AO	X0,X9;l	·gcf64_3fd2492494229359(SB),X8;AM	X9,X8;AO	X0,X8;l	·gcf64_3fe5555555555593(SB),X9;AM	X8,X9;AO	X6,X9;AM	X9,X2;AM	X3,X2;AO	X2,X5;AM	X5,X1;BD	X3,X1;AM	X1,X4;AM	X4,X7;aa:Aa	X7,X0;Q	ad;ab:Aa	X1,X2;AM	X1,X1;AO	X0,X0;l	·gcf64_3ff0000000000000(SB),X3;AM	X3,X0;SQRTSD	X0,X4;AM	X2,X4;Ak	X4,X3;AM	X1,X3;Aa	X3,X0;B E,(f);l X0,8a;O ·gcasmFwdFn37880(SB);l 16a,X0;B	40a,I;Q	ad;ac:Aa	X1,X0;B E,(f);l X0,8a;O ·gcasmFwdFn37880(SB);l 16a,X0;l	·gcf64_3fe62e42fefa39ef(SB),X1;AM	X0,X1;B	40a,I;Aa	X1,X0;ad:AQ	I,I;AF	ae;B	X0,E;BTCQ$63,E;B	E,X0;ae:
l X0,r0+16(FP)
c

TEXT ·Fn37878(SB),$72-32
L
B m+0(FP),E
l l0+8(FP),X0
C l1+16(FP),I
A	80(E),F;A	96(E),G;A	F,H;u	G,F;B	32(E),G;K	F,$65536;AT	a8;D-32(H),F;A	F,80(E);B	X0,F;B	F,M;Aj$52,F;q$2047,F;K	F,$2047;Z	a7;J	F,F;S	a6;AR	X1,X1;AG	X0,X1;S	a0;JPC	a5;a0:A	96(E),F;A	H,M;u	F,H;D-32(H),F;l	·gcf64_43f0000000000000(SB),X2;AO	X2,X0;K	F,$65536;AF	a1;O Hp5(SB);Q	aa;a1:D-64(M),F;A	F,80(E);B	X0,F;B	F,H;Aj$52,F;q$2047,F;K	F,$2047;Z	a4;J	F,F;Z	a2;A	I,M;T$-1022,F;A	F,(G)(M*1);B$-9218868437227405313,F;ANDQ	F,H;B$4602678819172646912,F;ORQ	F,H;B	H,X0;Q	a4;a2:AG	X0,X1;S	a3;JPS	a3;A	I,F;A$0,(G)(F*1);Q	a4;a3:
B	E,m+0(FP)
A	I,l1+16(FP)
A	I,F;B	F,56a;AO	X2,X0;B E,(f);l X0,8a;A I,16a;O ·Fn37878(SB);l 24a,X0
B	m+0(FP),F
B	32(F),G;B	56a,H;T$-64,(G)(H*1);B	F,E
A	l1+16(FP),I
a4:T$32,80(E);A	I,F;T$-64,(G)(F*1);Q	a7;a5:A	I,F;A$0,(G)(F*1);Q	a7;a6:A	I,I;T$-1022,F;A	F,(G)(I*1);B$-9218868437227405313,F;ANDQ	M,F;B$4602678819172646912,G;ORQ	F,G;B	G,X0;a7:T$32,80(E)
l X0,r0+24(FP)
c
a8:O Hp5(SB);a9:AE	E,E;Q	a9;aa:Q	aa

TEXT ·Fn37889(SB),$0-24
L
B m+0(FP),E
l l0+8(FP),X0
B	X0,E;B	E,F;Aj$52,E;q$2047,E;K	E,$1074;AN	a3;K	E,$1021;AA	a2;B	F,E;BTRQ$63,F;B	F,X1;l	·gcf64_4330000000000000(SB),X2;AM	X1,X2;l	·gcf64_c330000000000000(SB),X3;AM	X2,X3;BD	X1,X3;l	·gcf64_3fe0000000000000(SB),X2;AG	X2,X3;AA	a0;AM	X1,X3;l	·gcf64_bff0000000000000(SB),X1;AM	X3,X1;Q	a1;a0:AM	X3,X1;l	·gcf64_bfe0000000000000(SB),X2;AG	X3,X2;AH	a1;l	·gcf64_3ff0000000000000(SB),X2;AM	X2,X1;a1:AQ	E,E;AF	a4;B	X1,E;BTCQ$63,E;B	E,X1;Q	a4;a2:AR	X1,X1;AO	X1,X0
l X0,r0+16(FP)
c
a3:Aa	X0,X1;a4:Aa	X1,X0
l X0,r0+16(FP)
c

TEXT ·Fn37891(SB),$0-32
L
B m+0(FP),E
l l0+8(FP),X0
C l1+16(FP),I
K	I,$1024;AT	a1;l	·gcf64_7fe0000000000000(SB),X1;AO	X1,X0;K	I,$2047;AD	a0;D-1023(I),E;Q	a4;a0:AO	X1,X0;K	I,$3069;A$3069,F;BB	F,I;D-2046(I),E;Q	a4;a1:K	I,$-1023;AS	a2;A	I,E;Q	a4;a2:l	·gcf64_0360000000000000(SB),X1;AO	X1,X0;K	I,$-1992;AA	a3;D	969(I),E;Q	a4;a3:AO	X1,X0;K	I,$-2960;A$-2960,F;BE	F,I;D	1938(I),E;a4:T$1023,E;A	E,E;y$52,E;B	E,X1;AO	X1,X0
l X0,r0+24(FP)
c

TEXT ·Fn37906(SB),$0-12
L
B m+0(FP),E
B	32(E),F;B	·_consts+2072(SB),G;B	·_consts+2080(SB),I;A(I)(F*1),I;A(G)(F*1),G;J	I,I;S	a0;A	G,G;A(G)(F*1),I;Av$1103515245,I,E;T$12345,E;q$2147483647,E;A	E,(F)(G*1)
A E,r0+8(FP)
c
a0:B	·_consts+2088(SB),H;A(F)(H*1),H;D(G)(H*4),M;A	M,M;A(F)(M*1),E;B	·_consts+2096(SB),P;A(F)(P*1),P;D(G)(P*4),G;A	G,G;T(F)(G*1),E;A	E,(F)(M*1);D	1(P),G;B	·_consts+2096(SB),M;w	H;AB$1,E;K	I,G;A$0,P;v	G,P;A	P,(F)(M*1);B	·_consts+2088(SB),G;K	I,H;A$0,I;v	H,I;A	I,(F)(G*1)
A E,r0+8(FP)
c

TEXT ·Fn37941(SB),$40-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	ac;a0:B	32(E),H;D-16(V),P;A	P,80(E);D-1(V),P;t	CL,(H)(P*1);D	16(I),N;A(N)(H*1),R;J	R,R;S	a4;D	64(I),R;A(R)(H*1),X;D-1(X),d;AY	d,X;A	X,(H)(R*1);A	I,R;A(R)(H*1),X;AI$3,X;AD	a1;AY$32,X;A	X,(H)(R*1);A$-1,G;Q	a2;a1:D	4(I),R;B$0,(H)(R*1);D	40(I),R;A(R)(H*1),R;D	24(I),X;A	R,(H)(X*1);D	20(I),X;A	R,(H)(X*1);D	44(I),X;A(X)(H*1),X;T	X,R;A	R,(H)(N*1);W	G,G;a2:J	G,G;Z	a3;A$-1,R;Q	a9;a3:A(N)(H*1),R;a4:D	20(I),N;A(N)(H*1),X;K	R,X;Z	a5;U	CL,R;D	72(I),d;A(H)(d*1),d;K	d,R;S	a8;a5:D	32(I),N;r	N,H;C(H),H;B	64(E),N;j	N,H;AA	ab;B	56(E),N;y$4,H;B(N)(H*1),R;B	8(N)(H*1),G;B	Ty0(SB),H;j	R,H;S	aa
B	E,m+0(FP)
A	V,28a;A	P,24a;B(G),H;D-1(V),F;A$1,M;O	H
B	m+0(FP),H
K	40(H),$0;S	a7;K	E,$1;Z	a6;B	H,E;A	28a,V;A$-1,R;Q	a9;a6:B	32(H),F;A	24a,G;U(F)(G*1),R;B	H,E;A	28a,V;Q	a9;a7:W	E,E
A E,r0+16(FP)
c
a8:D	1(X),G;A	G,(H)(N*1);A	X,G;t	CL,(H)(G*1);a9:A	V,80(E);A	R,E
A E,r0+16(FP)
c
aa:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ab:O	Tbnd(SB);ac:AE	E,E;Q	ac

TEXT ·Fn4159(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;D	16(I),G;A(G)(F*1),H;J	H,H;S	a0;A	G,44a;B E,(f);O ·gcasmFwdFn3767(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;A	44a,H;A	E,(G)(H*1);A	E,I;B	F,E;A$256,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn3768(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),F
A	l0+8(FP),H
D	124(H),M;A	E,(F)(M*1);J	E,E;S	a5;D	120(H),M;AY$1,(F)(M*1);B	G,E;A	H,I;a0:D	20(I),G;A(G)(F*1),H;J	H,H;S	a1;A	G,44a;B E,(f);O ·gcasmFwdFn3767(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;A	44a,H;A	E,(G)(H*1);A	E,I;B	F,E;A$256,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn3768(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),F
A	l0+8(FP),H
D	124(H),M;A	E,(F)(M*1);J	E,E;S	a5;D	120(H),M;AY$2,(F)(M*1);B	G,E;A	H,I;a1:D	24(I),G;A(G)(F*1),H;J	H,H;S	a2;D	28(I),H;A(H)(F*1),H;A	H,(F)(G*1);D	120(I),G;AY$4,(F)(G*1);a2:D	36(I),G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn3761(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:B	32(F),F
A	l0+8(FP),G
T$32,G;A	E,(F)(G*1);J	E,E;A$2,E;A$0,F;v	F,E;a5:
A E,r0+16(FP)
c

TEXT ·Fn4276(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),E;D	16(I),G;A(G)(E*1),I;D	8(I),H;A(E)(H*1),H;J	H,H;S	a1;a0:
c
a1:A	I,P;A(P)(E*1),P;D(P)(H*4),H;D-4(H),H;A	H,H;A(H)(E*1),H;D	4(H),P;A(P)(E*1),P;D-113(P),V;K	V,$30;AU	a2;K	P,$113;Z	a5;D-114(P),N;K	N,$27;AA	a0;K	V,$29;AF	a5;Q	a4;a2:K	V,$32;AU	a3;K	P,$144;Z	a0;K	P,$145;Z	a5;Q	a4;a3:K	V,$40;AS	a0;D-154(P),V;K	V,$3;AA	a5;a4:K	P,$44;Z	a5;K	P,$53;S	a0;a5:K	F,P;S	a6;T$12,H;A(E)(H*1),H;K	H,M;Z	a0;a6:T$8,I;A(I)(E*1),H;J	H,H;Z	a7;AC	H;A	H,(E)(I*1);a7:A(G)(E*1),I;D	8(I),H;A(E)(H*1),H;J	H,H;S	a1;Q	a0

TEXT ·Fn4476(SB),$88-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
A	80(E),M;A	M,72a;D-16(M),G;B	32(E),N;A	G,80(E);J	F,F;S	a1;B	·_consts+312(SB),F;A(N)(F*1),I;J	I,I;Z	a0;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),N;B	F,E;A	72a,M;a0:r	·_consts+312(SB),N;B$0,(N);W	F,F;Q	a8;a1:
A	V,l5+28(FP)
D	16(F),G;A(G)(N*1),G;D	20(F),I;D-4(M),N;D-8(M),H;A	G,F;A	N,M;A$1,P;W	V,V;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn4408(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a6;K	E,$-1;S	a2;B	G,E;A	72a,M;A$-1,F;Q	a8;a2:B	32(G),F;A	72a,H;D-8(H),M;A(M)(F*1),M;J	M,M;S	a3;B	G,E;A	H,M;A$-1,F;Q	a8;a3:B	·_consts+312(SB),P;A(F)(P*1),I;J	I,I;Z	a4;A	M,76a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;B	E,G;A	72a,H;A	76a,M;a4:B	·_consts+320(SB),I;A	M,(F)(I*1);D-4(H),I;A(I)(F*1),I;B	·_consts+312(SB),M;A	I,(F)(M*1)
A	l5+28(FP),F
K	F,$16;Z	a5;B	G,E;A	H,M;W	F,F;Q	a8;a5:B	G,E;B E,(f);O ·gcasmFwdFn4395(SB)
B	m+0(FP),F
K	40(F),$0;Z	a7;a6:W	E,E
A E,r0+32(FP)
c
a7:B	F,E;A	72a,M;W	F,F;a8:A	M,80(E);A	F,E
A E,r0+32(FP)
c

TEXT ·Fn4530(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	af;a0:
B	E,m+0(FP)
B	32(E),H;D-32(P),M;A	M,80(E);D	32(I),M;D	28(I),P;A(P)(H*1),V;A(M)(H*1),M;B$0,(H)(P*1);K	V,$2;AT	a4;D	24(I),P;D	16(I),N;AW(N)(H*1),R;C(R),R;B	64(E),X;A(P)(H*1),F;j	X,R;AA	ae;B	56(E),H;y$4,R;B(R)(H*1),X;B	8(R)(H*1),G;B	Ty5(SB),H;j	X,H;S	ad
A	I,l0+8(FP)
A	M,28a;A	V,24a;A	P,36a;A	N,32a;B(G),H;AB$16,M;U	DIB,I;O	H
B	m+0(FP),H
K	40(H),$0;S	a6;J	E,E;AF	a1;A$-1,E;Q	a8;a1:B	32(H),M;A	24a,P;K	P,$2;S	a2;B	H,E
A	l0+8(FP),I
B	M,H;Q	a4;a2:A	32a,P;r	M,P;C(P),P;B	64(H),V;A	36a,N;A(N)(M*1),F;j	V,P;AA	ac;B	56(H),M;y$4,P;B(P)(M*1),E;B	8(P)(M*1),G;B	Ty5(SB),I;j	E,I;S	ab;B(G),M;A	28a,P;AB$8,P;U	R8B,I;B	H,E;O	M
B	m+0(FP),H
K	40(H),$0;S	a6;J	E,E;AF	a3;A$-1,E;Q	a8;a3:B	32(H),M;B	H,E
A	l0+8(FP),I
B	M,H;a4:D	20(I),M;A(M)(H*1),M;J	M,M;S	a5;B	E,H;W	E,E;Q	a8;a5:D	24(I),P;B	64(E),V;C	M,M;A(H)(P*1),I;j	V,M;AA	aa;B	56(E),H;y$4,M;B(M)(H*1),P;B	8(M)(H*1),G;B	Ty6(SB),H;j	P,H;S	a9;B(G),F;O	F
B	m+0(FP),F
K	40(F),$0;Z	a7;a6:W	E,E
A E,r0+16(FP)
c
a7:B	F,H;W	E,E;a8:T$32,80(H)
A E,r0+16(FP)
c
a9:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	Ty1(SB),F;O	Tsig(SB);ac:O	Tbnd(SB);ad:B	X,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);ae:O	Tbnd(SB);af:Q	af

TEXT ·Fn460(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,H;U(H)(G*1),H;T$-48,H;U	SIB,H;K	H,$9;AN	a0;w	I;Q	a3;a0:W	E,E;a1:
A E,r0+16(FP)
c
a2:w	I;a3:A	I,H;U(H)(G*1),M;J	M,M;Z	a4;D-48(M),P;U	R8B,P;K	P,$10;AH	a2;q$223,M;T$-65,M;U	DIB,M;K	M,$25;AA	a4;W	E,E;Q	a1;a4:A	F,F;A	I,(G)(F*1);U(H)(G*1),F;J	F,F;Z	a5;w	I;Q	a7;a5:A$1,E;Q	a1;a6:w	I;A	H,F;a7:q$223,F;T$-65,F;U	CL,F;K	F,$26;BF	CL;U	CL,F;AD	a8;A	I,H;U(H)(G*1),H;J	H,H;S	a6;A	F,E;Q	a1;a8:A	F,E;Q	a1

TEXT ·Fn4906(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	16(I),H;B(G)(H*1),H;AQ	H,H;Z	a0
A	I,l0+8(FP)
A	F,l1+12(FP)
B	·_consts+328(SB),H;T	I,H;A(G)(H*1),H;J	H,H;S	a8;W	G,G;Q	a2;a0:A	I,I;A(I)(G*1),I;a1:A	F,F;A	I,(G)(F*1);D	8(I),F;A$1,(G)(F*1);W	E,E
A E,r0+16(FP)
c
a2:
B	E,m+0(FP)
A	G,44a;A$16400,I;B E,(f);A I,8a;O ·gcasmFwdFn11454(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a5;B	32(F),F;D	8(E),G;A$0,(F)(G*1);A	E,G;B$0,(F)(G*1);B	·_consts+336(SB),G
A	l0+8(FP),I
T	I,G;A(F)(G*1),H;J	H,H;S	a3;A	E,(F)(G*1);Q	a4;a3:A	44a,G;T$8,G;A	E,(F)(G*1);a4:B	·_consts+328(SB),G;T	I,G;A	E,(F)(G*1);W	G,G;Q	a6;a5:W	E,E
A E,r0+16(FP)
c
a6:A	E,H;AW	1(G),M;B	M,(F)(H*1);z$4,G;D(G)(E*1),I;D	16(I),I;B	F,G
A	l1+12(FP),F
Q	a1;a7:A	M,H;a8:A	H,M;B(G)(M*1),M;j	M,$1024;S	a9;D	8(H),M;A(M)(G*1),M;J	M,M;S	a7;A	H,G;Q	a2;a9:A	H,E;B	G,F;B	M,G;Q	a6

TEXT ·Fn4907(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	16(I),H;B(G)(H*1),H;AQ	H,H;Z	a0
A	I,l0+8(FP)
A	F,l1+12(FP)
B	·_consts+328(SB),H;T	I,H;A(G)(H*1),H;J	H,H;S	a8;W	G,G;Q	a2;a0:A	I,I;A(I)(G*1),I;a1:A	F,F;A	I,(G)(F*1);D	8(I),F;A$3,(G)(F*1);W	E,E
A E,r0+16(FP)
c
a2:
B	E,m+0(FP)
A	G,44a;A$16400,I;B E,(f);A I,8a;O ·gcasmFwdFn11454(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a5;B	32(F),F;D	8(E),G;A$0,(F)(G*1);A	E,G;B$0,(F)(G*1);B	·_consts+336(SB),G
A	l0+8(FP),I
T	I,G;A(F)(G*1),H;J	H,H;S	a3;A	E,(F)(G*1);Q	a4;a3:A	44a,G;T$8,G;A	E,(F)(G*1);a4:B	·_consts+328(SB),G;T	I,G;A	E,(F)(G*1);W	G,G;Q	a6;a5:W	E,E
A E,r0+16(FP)
c
a6:A	E,H;AW	1(G),M;B	M,(F)(H*1);z$4,G;D(G)(E*1),I;D	16(I),I;B	F,G
A	l1+12(FP),F
Q	a1;a7:A	M,H;a8:A	H,M;B(G)(M*1),M;j	M,$1024;S	a9;D	8(H),M;A(M)(G*1),M;J	M,M;S	a7;A	H,G;Q	a2;a9:A	H,E;B	G,F;B	M,G;Q	a6

TEXT ·Fn4908(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	16(I),H;B(G)(H*1),H;AQ	H,H;Z	a0
A	I,l0+8(FP)
A	F,l1+12(FP)
B	·_consts+328(SB),H;T	I,H;A(G)(H*1),H;J	H,H;S	a8;W	G,G;Q	a2;a0:A	I,I;A(I)(G*1),I;a1:A	F,F;A	I,(G)(F*1);D	8(I),F;A$2,(G)(F*1);W	E,E
A E,r0+16(FP)
c
a2:
B	E,m+0(FP)
A	G,44a;A$16400,I;B E,(f);A I,8a;O ·gcasmFwdFn11454(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a5;B	32(F),F;D	8(E),G;A$0,(F)(G*1);A	E,G;B$0,(F)(G*1);B	·_consts+336(SB),G
A	l0+8(FP),I
T	I,G;A(F)(G*1),H;J	H,H;S	a3;A	E,(F)(G*1);Q	a4;a3:A	44a,G;T$8,G;A	E,(F)(G*1);a4:B	·_consts+328(SB),G;T	I,G;A	E,(F)(G*1);W	G,G;Q	a6;a5:W	E,E
A E,r0+16(FP)
c
a6:A	E,H;AW	1(G),M;B	M,(F)(H*1);z$4,G;D(G)(E*1),I;D	16(I),I;B	F,G
A	l1+12(FP),F
Q	a1;a7:A	M,H;a8:A	H,M;B(G)(M*1),M;j	M,$1024;S	a9;D	8(H),M;A(M)(G*1),M;J	M,M;S	a7;A	H,G;Q	a2;a9:A	H,E;B	G,F;B	M,G;Q	a6

TEXT ·Fn4952(SB),$104-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	G,88a;A	80(E),H;A	H,48a;T$-560,H;A	H,60a;A	H,80(E);A	I,P;B	P,80a;A(P)(G*1),P;A	P,56a;A	P,P;A(P)(G*1),P;T$88,P;A(P)(G*1),F;A	F,52a;A	H,I;A$560,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	52a,G;D	532(G),H;B	88a,P;A$0,(P)(H*1);T$524,G;B$0,(P)(G*1)
A	l1+12(FP),G
A	G,G;A(G)(P*1),H;A(H)(P*1),H;T$88,H;A(H)(P*1),H;T$8,H;A	56a,I;D	4(I),V;A(V)(P*1),V;T$48,V;r	P,V;C(V),V
B	m+0(FP),E
B	64(E),N;B(P)(H*1),H;j	N,V;AA	a3;B	56(E),M;y$4,V;B(M)(V*1),P;B	8(M)(V*1),M;B	Ty5(SB),V;j	P,V;S	a2;B	G,72a;B	H,64a;B(M),H;W	F,F;B	M,G;n$-24;O	H;n$24
B	m+0(FP),E
K	40(E),$0;S	a0;B	32(E),F;B	80a,G;A$0,(F)(G*1)
A	l0+8(FP),I
B E,(f);A I,8a;O ·gcasmFwdFn5106(SB)
B	m+0(FP),E
K	40(E),$0;S	a0;B	32(E),F;B	72a,G;A(G)(F*1),G;A(G)(F*1),G;T$136,G;A(G)(F*1),I;T$524,I;B E,(f);A I,8a;O ·gcasmFwdFn13518(SB)
B	m+0(FP),E
K	40(E),$0;Z	a1;a0:
c
a1:B	32(E),G;B	G,88a;B	72a,H;A(H)(G*1),H;A(H)(G*1),H;T$136,H;A(H)(G*1),I;A	60a,F;A$560,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);B	88a,G;B	72a,H;A(H)(G*1),H;A(H)(G*1),H;T$88,H;A(H)(G*1),H;T$8,H;B	64a,P;B	P,(G)(H*1);A	48a,G
B	m+0(FP),H
A	G,80(H)
c
a2:B	P,E;B	V,I;B	Ty1(SB),F;O	Tsig(SB);a3:O	Tbnd(SB);AE	E,E

TEXT ·Fn5138(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	8(F),H;B(G)(H*1),M;AQ	M,M;S	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,44a;D	16(F),H;A(H)(G*1),G;D	20(F),I;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13773(SB);B 16a,E
B	m+0(FP),G
B	32(G),G;A	44a,H;B	E,(G)(H*1)
A	l1+12(FP),F
A	l0+8(FP),I
B	E,M;a0:A	I,H;B	·_consts+344(SB),P;T$12,I;A(G)(I*1),I;A(G)(H*1),H;Ay(G)(P*1),M;AQ	I,I;S	a1;B	G,64a;A	H,40a;B	M,48a;B	I,56a;O Hp111(SB);B	56a,E;AQ	E,E
A	l1+12(FP),F
B	64a,G;B	E,I;A	40a,H;B	48a,M;a1:Z	ad;B	M,E;B	G,P;W	G,G;DIVQ	I;D(H)(G*4),G;A	G,G;A(P)(G*1),G;J	G,G;S	a3;W	E,E;a2:
A E,r0+16(FP)
c
a3:A	G,I;B(P)(I*1),I;j	I,M;S	a9;D	8(G),I;A(I)(P*1),I;K	F,I;Z	aa;D	16(I),H;A(H)(P*1),H;D	16(F),V;A(P)(V*1),V;K	V,H;S	a9;J	H,H;S	a4;W	N,N;Q	a8;a4:T$20,I;D	20(F),V;Q	a6;a5:AC	H;w	I;w	V;a6:A	I,N;U(N)(P*1),N;A	V,R;U(R)(P*1),R;K	R,N;S	a7;K	H,$1;S	a5;W	N,N;Q	a8;a7:u	R,N;a8:J	N,N;Z	aa;a9:T$12,G;A(P)(G*1),G;J	G,G;S	a3;Q	ac;aa:D	16(G),F;T$20,G;U(G)(P*1),G;A(F)(P*1),F;K	G,$1;Z	ab;A	F,E;Q	a2;ab:T$16,F;A(F)(P*1),E
A E,r0+16(FP)
c
ac:W	E,E;Q	a2;ad:O	Tdiv(SB);AE	E,E

TEXT ·Fn5331(SB),$192-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
D	28(I),G;r	32(E),G;K(G),$0;Z	a1;B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;S	a0
c
a0:
c
a1:
A	F,l1+12(FP)
B E,(f);O ·gcasmFwdFn37763(SB)
B	m+0(FP),E
A$9317794,I;A$61,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,$9317794;Z	a5;B	·_consts+352(SB),H;D(H)(E*1),H;D-9317794(H),H;A	H,H;U(H)(G*1),H;J	H,H;S	a4;B	·_consts+360(SB),H;A(H)(G*1),H;J	H,H;Z	a3;A	H,P;A(P)(G*1),P;J	P,P;Z	a2;A	E,140a;D-9317794(E),M;A	M,68a;D	4(H),G;Q	bj;a2:W	E,E;Q	a6;a3:W	E,E;Q	a6;a4:W	E,E;Q	a6;a5:W	E,E;a6:J	E,E;Z	ac;A	E,112a;A	E,I;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,$1;Z	ab;K	E,$2;S	a8;A	112a,H;A	H,M;U(G)(M*1),M;J	M,M;Z	a7;w	H;A$8746113,E;A$1,I;Q	bd;a7:A$8746113,E;Q	b9;a8:K	E,$3;S	aa;A	112a,H;A	H,M;B	M,176a;U(G)(M*1),P;J	P,P;Z	a9;D	1(H),V;A$8866974,E;A$2,I;Q	b4;a9:A$8866974,E;Q	aq;aa:A$2,E;Q	ao;ab:A	112a,E;A	E,E;U(G)(E*1),E;K	E,$49;AV	CL;U	CL,F;K	E,$121;AV	AL;U	AL,E;AY	E,F;J	F,F;S	ap;A$2,E;Q	ao;ac:r	·_consts+368(SB),G;A(G),I;B	F,E;A$9066081,F;A$12,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13251(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	ad;W	P,P;Q	ae;ad:A	E,P;A(P)(H*1),P;T$20,P;A	P,P;A(P)(H*1),P;B	·_consts+104(SB),V;A(V)(H*1),V;J	P,P;S	ae;A	V,P;ae:J	P,P;S	af;W	F,F;Q	am;af:A	P,108a;D	16(P),V;A	V,172a;A(V)(H*1),N;K	N,$4;S	ag;D	20(P),I;B	G,E;A$4,F;A$8879606,M;A	F,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),G
B	32(G),P;J	E,E;Z	al;A	172a,V;A(V)(P*1),N;A	108a,P;ag:K	N,$3;S	ah;D	20(P),I;B	G,E;A$3,F;A$8578816,M;A	F,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),G
B	32(G),P;J	E,E;Z	ak;A	172a,V;A(V)(P*1),N;A	108a,P;ah:K	N,$2;S	ai;D	20(P),I;B	G,E;A$2,F;A$8746113,M;A	F,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn13678(SB);C 24a,E;J	E,E;Z	aj
B	m+0(FP),G
A	108a,P;ai:D	20(P),I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),F
B	32(F),H;J	E,E;Ac	CL;U	CL,F;Q	am;aj:
B	m+0(FP),E
B	32(E),H;A$1,F;Q	am;ak:A$1,F;B	P,H;Q	am;al:A$1,F;B	P,H;am:J	F,F;Z	an;B	H,G;Q	ap;an:A$2,E;B	H,G;ao:
A	l1+12(FP),F
T$8,F;A	E,(G)(F*1)
c
ap:A$3,E;Q	ao;aq:W	G,G;ar:A	E,80a;B	F,E;A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E;A	E,116a;A	80a,F;A	F,F
B	m+0(FP),E
r	32(E),F;U(F),I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	116a,H;K	E,H;Z	at;B	176a,H;U(H)(G*1),H;J	H,H;Z	as;A	112a,M;w	M;A$8578816,E;A$2,I;Q	ay;as:A$8578816,E;Q	au;at:A$2,E;Q	ao;au:W	G,G;av:A	E,76a;B	F,E;A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E;A	E,132a;A	76a,F;A	F,F
B	m+0(FP),E
r	32(E),F;U(F),I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E
B	m+0(FP),F
B	32(F),F;A	132a,G;K	E,G;S	aw;B	F,G;Q	ap;aw:A$2,E;B	F,G;Q	ao;ax:w	M;AC	I;A	P,E;ay:A	E,P;U(G)(P*1),P;J	P,P;Z	b2;J	I,I;Z	b1;K	H,P;Z	az;A	E,96a;A	M,156a;A	H,92a;A	I,152a;A	P,168a;B	F,E;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E;A	E,136a
B	m+0(FP),E
A	168a,I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E;A	136a,F;K	E,F;S	b0
B	m+0(FP),E
B	32(E),G;A	96a,E
B	m+0(FP),F
A	152a,I;A	156a,M;az:A	M,H;U(G)(H*1),H;D	1(E),P;J	H,H;S	ax;A	P,E;Q	au;b0:
B	m+0(FP),F
A	92a,G;A	96a,E;Q	av;b1:A	H,G;Q	av;b2:A	H,G;Q	av;b3:w	V;AC	I;A	N,E;b4:A	E,N;U(G)(N*1),N;J	N,N;Z	b8;J	I,I;Z	b7;K	P,N;Z	b5;A	E,104a;A	N,168a;A	V,164a;A	P,100a;A	I,160a;B	F,E;A	P,I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E;A	E,120a
B	m+0(FP),E
A	168a,I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E;A	120a,F;K	E,F;S	b6
B	m+0(FP),E
B	32(E),G;A	104a,E
B	m+0(FP),F
A	160a,I;A	112a,H;B	176a,M;A	164a,V;b5:A	V,P;U(G)(P*1),P;D	1(E),N;J	P,P;S	b3;A	N,E;Q	aq;b6:
B	m+0(FP),F
A	100a,G;A	104a,E;Q	ar;b7:A	P,G;Q	ar;b8:A	P,G;Q	ar;b9:W	G,G;ba:A	E,72a;B	F,E;A	G,I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E;A	E,124a;A	72a,F;A	F,F
B	m+0(FP),E
r	32(E),F;U(F),I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E
B	m+0(FP),F
B	32(F),F;A	124a,G;K	E,G;Z	bb;A$2,E;B	F,G;Q	ao;bb:B	F,G;Q	ap;bc:w	H;AC	I;A	P,E;bd:A	E,P;U(G)(P*1),P;J	P,P;Z	bh;J	I,I;Z	bg;K	M,P;Z	be;A	P,168a;A	E,88a;A	H,148a;A	M,84a;A	I,144a;B	F,E;A	M,I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E;A	E,128a
B	m+0(FP),E
A	168a,I;B E,(f);A I,8a;O ·gcasmFwdFn37838(SB);C 16a,E;A	128a,F;K	E,F;S	bf
B	m+0(FP),E
B	32(E),G;A	88a,E
B	m+0(FP),F
A	144a,I;A	148a,H;be:A	H,M;U(G)(M*1),M;D	1(E),P;J	M,M;S	bc;A	P,E;Q	b9;bf:
B	m+0(FP),F
A	84a,G;A	88a,E;Q	ba;bg:A	M,G;Q	ba;bh:A	M,G;Q	ba;bi:D	4(V),H;B	G,F;A	68a,M;A	N,P;A	H,G;bj:A	P,64a;A	G,60a;B	F,E;A$9317794,I;A	P,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn38000(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	bk;A	140a,P;A	64a,V;D(V)(P*1),N;D-9317794(N),N;A	N,N;U(N)(H*1),N;K	N,$61;S	bl;Q	bm;bk:A	140a,P;bl:A	60a,V;A	V,N;A(N)(H*1),N;J	N,N;S	bi;Q	bn;bm:D(V)(P*1),E;D-9317793(E),E;B	G,F;B	H,G;Q	a6;bn:B	G,F;B	H,G;W	E,E;Q	a6

TEXT ·Fn556(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-16(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),I;A	H,P;D-4(M),V;A	V,(G)(P*1);A$9223099,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;K	E,$-1;Z	a6;B	32(G),F;A	60a,H;D-4(H),M;A(M)(F*1),I;D	16(I),M;A(F)(M*1),F;J	F,F;S	a0;B	G,E;A$1,I;B E,(f);A I,8a;O ·gcasmFwdFn11516(SB)
B	m+0(FP),F
K	40(F),$0;S	a2;B	F,G;Q	a6;a0:T$20,I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn593(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;J	E,E;S	a1;B	F,E;W	I,I;A$2,F;A$8776033,M;A	I,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;S	a2;B	32(G),E;B$-1,F;Q	a4;a1:B	32(F),G;D	12(E),H;r	H,G;C(G),G;B	G,64a;A	E,I;B	F,E;B E,(f);A I,8a;O ·gcasmFwdFn595(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:
c
a3:B	32(F),E;B	F,G;B	64a,F;a4:j	F,$-1;S	a5
A	l1+12(FP),F
T$8,F;A$2,(E)(F*1);Q	a6;a5:
A	l1+12(FP),I
D	8(I),H;A$4,(E)(H*1);A	I,I;B	F,(E)(I*1);a6:A	60a,E;A	E,80(G)
c

TEXT ·Fn568(SB),$72-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;D	8(I),V;U(V)(G*1),N;K	N,$8;S	a0;A	I,N;A(N)(G*1),N;T$16,N;A(N)(G*1),N;B	·_consts+32(SB),R;A(G)(R*1),R;K	R,N;AV	R10B;U	R10B,N;Q	a1;a0:W	N,N;a1:J	N,N;S	a9
B	E,m+0(FP)
A	F,N;t$1,(G)(N*1);U(V)(G*1),V;K	V,$6;S	a2;A	I,V;A(V)(G*1),V;D	4(V),N;U(N)(G*1),N;AI$6,N;AH	a3;A	V,N;w(G)(N*1);Q	a3;a2:
A	M,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
B E,(f);A I,8a;O ·gcasmFwdFn13649(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;J	E,E;Z	a8
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),P
A	E,V;B	F,E;a3:A	V,60a;A	V,I;A	M,F;A	H,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn566(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;B	32(G),F;A	60a,I;D	4(I),H;A(H)(F*1),H;AI$6,H;AH	a6;A	I,M;A(M)(F*1),P;D-1(P),V;A	V,(F)(M*1);K	P,$1;S	a6;A	E,56a;AI$7,H;AH	a7;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;Z	a5;a4:W	E,E
A E,r0+32(FP)
c
a5:A	56a,E;a6:
A E,r0+32(FP)
c
a7:B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB);A	56a,E
A E,r0+32(FP)
c
a8:W	E,E
A E,r0+32(FP)
c
a9:A	F,F;t$0,(G)(F*1);A	I,F;A(G)(F*1),F;T$-8,F;A	F,F;A(F)(G*1),E
A E,r0+32(FP)
c

TEXT ·Fn5743(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,72a;D-48(M),H;A	H,76a;A	H,80(E);D-4(M),H;A	H,84a;A$0,(G)(H*1);D-8(M),H;A	H,80a;A$0,(G)(H*1);D	28(I),H;A(H)(G*1),I;D-28(M),H;D-8(M),P;A	P,(G)(H*1);D-32(M),H;D-4(M),P;A	P,(G)(H*1);T$-32,M;A$9602938,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;K	E,$-1;S	a0;A	72a,V;Q	a4;a0:B	32(G),H;A	84a,P;A(P)(H*1),I;A	80a,P;A(P)(H*1),F;A	72a,M;T$-12,M;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn5854(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;B	32(G),P;A	72a,V;D-12(V),N;A(N)(P*1),R;J	R,R;S	a1
A	l1+12(FP),F
D	8(F),I;A$262,(P)(I*1);A	F,F;A	E,(P)(F*1);Q	a4;a1:A	N,84a;A	76a,H;A	H,V;A	R,(P)(V*1);B	·_consts+376(SB),V;A(V)(P*1),I;B	G,E;W	F,F;A$8635152,M;B E,(f);A I,8a;B F,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),F;A	84a,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;Z	a3;a2:
c
a3:B	F,G;A	72a,V;a4:A	V,80(G)
c

TEXT ·Fn5745(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,76a;D-48(M),H;A	H,80a;A	H,80(E);D-8(M),H;A	H,84a;A$0,(G)(H*1);D	28(I),H;A(H)(G*1),I;D-28(M),H;D-8(M),P;A	P,(G)(H*1);D-32(M),H;D-4(M),P;A	P,(G)(H*1);T$-32,M;A$9602884,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;S	a0;A	76a,N;Q	a3;a0:B	G,E;B E,(f);O ·gcasmFwdFn5844(SB)
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),G;A	76a,V;D-4(V),N;A(N)(G*1),I;D	16(I),N;A(N)(G*1),F;A	84a,N;A(N)(G*1),M;T$20,I;T$-12,V;A$8,H;W	P,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn5825(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),P
A	l1+12(FP),V
T$8,V;A	76a,N;D-12(N),R;J	E,E;A$3,X;A$2,d;v	d,X;A	X,(P)(V*1);A(R)(P*1),V;J	V,V;Z	a3;A	R,84a;A	80a,H;A	H,N;A	V,(P)(N*1);B	·_consts+376(SB),V;A(V)(P*1),I;B	G,E;W	F,F;A$8635152,M;B E,(f);A I,8a;B F,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),E
K	40(E),$0;S	a1;B	32(E),F;A	84a,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	F,G;A	76a,N;a3:A	N,80(G)
c

TEXT ·Fn5766(SB),$104-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),P;A(G)(P*1),P;J	P,P;S	a3;D	16(I),P;A(P)(G*1),P;D	20(P),V;A(G)(V*1),V;A(V)(G*1),V;u	V,P;A	P,P;A(P)(G*1),P;J	P,P;Z	a2;D	12(P),H;A(H)(G*1),H;J	H,H;Z	a1
A	F,l1+12(FP)
A	H,76a;D	16(P),F;A(F)(G*1),I;A	I,84a;T$28,I;q$-8,I;B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),G;D	16(E),H;A	84a,M;A	M,(G)(H*1);D	8(E),H;B$0,(G)(H*1);A	E,H;B$94489280513,P;B	P,(G)(H*1);J	M,M;Z	a0;A	E,80a;B	G,88a;D	20(E),I;B	F,E;A	76a,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	80a,E;B	88a,G;A	84a,M;a0:
A	l1+12(FP),F
D	8(F),I;A$262,(G)(I*1);A	F,F;A	E,(G)(F*1);D(E)(M*1),E;D	20(E),E;A	E,E;t$0,(G)(E*1);a1:
c
a2:B	·_consts+384(SB),P;A(P)(G*1),I;W	F,F;A$8520894,M;W	H,H;B E,(f);A I,8a;B F,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a4
c
a3:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a5;a4:
c
a5:
c

TEXT ·Fn5875(SB),$112-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;D	4(I),H;A(H)(G*1),H;D	24(H),P;A(P)(G*1),P;D	108(P),V;A(G)(V*1),V;J	V,V;Z	a0;A	H,80a;A	P,I;B E,(f);A I,8a;O ·gcasmFwdFn5884(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),G
A	l1+12(FP),F
A	l0+8(FP),I
A	80a,H
A	l2+16(FP),M
A	E,P
B	m+0(FP),E
a0:D	122(P),V;U(G)(V*1),V;AI$2,V;AH	a1;A	P,76a;D	4(H),P;A	P,92a;A(P)(G*1),I;D	16(H),P;A	P,88a;B(P)(G*1),F;T$8,H;A	H,84a;r(G)(H*1),F;W	M,M;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn11225(SB);C 32a,E
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),G;A	92a,H;A(H)(G*1),I;A	76a,H;A	H,H;B	H,96a;A(H)(G*1),M;A	84a,H;u(G)(H*1),M
A	l2+16(FP),G
K	G,M;As	G,M
A	l1+12(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11211(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;B	32(G),F;A	92a,G;A(G)(F*1),G;T$120,G;B(G)(F*1),G;A	88a,I;Aw(F)(I*1),G;A	84a,I;B	G,(F)(I*1)
A	l0+8(FP),I
T$80,I;s(I)(F*1),H;B	96a,M;A(F)(M*1),M;q$65527,H;j	M,G;A$0,G;A$8,M;Ad	M,G;AY	H,G;AK	G,(F)(I*1)
A E,r0+24(FP)
c
a1:D	80(I),F;s(G)(F*1),I;AY$8,I;AK	I,(G)(F*1);A$-1,E
A E,r0+24(FP)
c
a2:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn5878(SB),$96-36
L
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),M
C l3+28(FP),H
B	32(E),G;D	4(I),P;A(P)(G*1),P;A	P,76a;D	24(P),V;A(V)(G*1),I;D	108(I),V;A(G)(V*1),V;J	V,V;Z	a0
B	F,l1+16(FP)
A	M,l2+24(FP)
B E,(f);A I,8a;O ·gcasmFwdFn5884(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a8;B	32(F),G
B	l1+16(FP),F
A	l3+28(FP),H
A	l2+24(FP),M
A	76a,P;A	E,I
B	m+0(FP),E
a0:D	16(P),V;B(V)(G*1),N;J	M,M;S	a1;AW(N)(F*1),R;Q	a4;a1:K	M,$1;S	a2;D	8(P),X;AW(N)(F*1),R;r(G)(X*1),R;Q	a4;a2:K	M,$2;S	a3;A	I,X;A(G)(X*1),X;AW(N)(F*1),d;AW(d)(X*1),R;Q	a4;a3:W	R,R;a4:j	R,N;AF	a5;A$-1,E;Q	a7;a5:A	I,X;A(G)(X*1),X;r	X,N;j	R,N;AS	a6;A$-1,E;Q	a7;a6:A	V,84a;D	4(P),H;A	H,80a;A(H)(G*1),I;B	R,F;W	M,M;B E,(f);A I,8a;B F,16a;A M,24a;O ·gcasmFwdFn11225(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a8;B	32(G),F;A	80a,G;A(G)(F*1),G;T$120,G;B(G)(F*1),G;A	84a,I;Aw(F)(I*1),G
A	l3+28(FP),I
A	I,I;B	G,(F)(I*1);A	76a,I;T$8,I;B	G,(F)(I*1);a7:
A E,r0+32(FP)
c
a8:W	E,E
A E,r0+32(FP)
c

TEXT ·Fn5933(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,52a;D-4096(H),M;A	M,80(E);D	28(I),P;A(G)(P*1),P;J	P,P;S	a6
A	F,l1+12(FP)
A	M,68a;B	·_consts+392(SB),P;A(P)(G*1),I;K	H,$4096;S	a0;B E,(f);A I,8a;O ·gcasmFwdFn37993(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;J	E,E;S	a2;B	·_consts+168(SB),H;A$48,(G)(H*1);B	F,E;W	F,F;Q	a3;a0:A	I,56a;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;D	1(E),F;K	F,$4096;AA	a1
B	m+0(FP),E
B	32(E),G;B	·_consts+168(SB),F;A$68,(G)(F*1);W	F,F;Q	a3;a1:
B	m+0(FP),E
A	68a,I;A	56a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37991(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;B	G,F;B	H,G;a2:A	E,F
B	m+0(FP),E
a3:J	F,F;S	a4
A	l1+12(FP),F
T$8,F;A$2,(G)(F*1);B	·_consts+168(SB),F;A(G)(F*1),F;B	·_consts+400(SB),I;A	F,(G)(I*1);Q	a7;a4:A	68a,I;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,64a;D	28(E),I;q$-8,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a8;B	32(F),G;D	16(E),H;A	64a,M;A	M,(G)(H*1);D	8(E),H;B$0,(G)(H*1);A	E,H;B$94489280513,P;B	P,(G)(H*1);J	M,M;Z	a5;A	E,60a;B	G,72a;D	20(E),I;B	F,E;A	68a,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	60a,E
B	m+0(FP),F
B	72a,G;A	64a,M;a5:
A	l1+12(FP),I
D	8(I),H;A$262,(G)(H*1);A	I,I;A	E,(G)(I*1);D(E)(M*1),E;D	20(E),E;A	E,E;t$0,(G)(E*1);B	F,E;Q	a7;a6:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;S	a8;B	F,E;a7:A	52a,F;A	F,80(E)
c
a8:
c

TEXT ·Fn5937(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(G)(H*1),H;K	H,$1;S	a4
A	F,l1+12(FP)
D	56(I),H;U(G)(H*1),H;T$48,I;K	H,$6;S	a0;A	I,H;A(H)(G*1),G;Q	a1;a0:A	I,68a;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;Z	a3;A	E,G
B	m+0(FP),E
a1:D	20(G),I;B E,(f);A I,8a;O ·gcasmFwdFn14093(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;J	E,E;Z	a2;A	E,64a;B	F,E;B E,(f);O ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),G
A	l1+12(FP),H
D	8(H),M;A$775,(G)(M*1);A	H,M;A	E,(G)(M*1);B	F,E;A	64a,I;A	H,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn5938(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a2:B	32(F),E
A	l1+12(FP),F
T$8,F;A$2,(E)(F*1);B	·_consts+168(SB),F;A(F)(E*1),F;B	·_consts+400(SB),G;A	F,(E)(G*1)
c
a3:B	G,E;A$9,F;A$1,G;A$4,I;A	68a,H;Q	a5;a4:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;A$1,F;W	G,G;W	I,I;W	H,H;a5:W	M,M;A	H,P;A	I,H;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a6:
c

TEXT ·Fn5940(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(G)(H*1),H;K	H,$1;S	a4
A	F,l1+12(FP)
D	56(I),H;U(G)(H*1),H;T$48,I;K	H,$6;S	a0;A	I,H;A(H)(G*1),G;Q	a1;a0:A	I,68a;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;Z	a3;A	E,G
B	m+0(FP),E
a1:D	20(G),I;B E,(f);A I,8a;O ·gcasmFwdFn14092(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;J	E,E;Z	a2;A	E,64a;B	F,E;B E,(f);O ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),G
A	l1+12(FP),H
D	8(H),M;A$775,(G)(M*1);A	H,M;A	E,(G)(M*1);B	F,E;A	64a,I;A	H,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn5941(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a2:B	32(F),E
A	l1+12(FP),F
T$8,F;A$2,(E)(F*1);B	·_consts+168(SB),F;A(F)(E*1),F;B	·_consts+400(SB),G;A	F,(E)(G*1)
c
a3:B	G,E;A$9,F;A$1,G;A$4,I;A	68a,H;Q	a5;a4:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;A$1,F;W	G,G;W	I,I;W	H,H;a5:W	M,M;A	H,P;A	I,H;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a6:
c

TEXT ·Fn5947(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,64a;D-16(H),P;A	P,80(E);D	28(I),P;A(G)(P*1),P;K	P,$1;S	ac
A	F,l1+12(FP)
D	56(I),P;U(P)(G*1),P;T$48,I;K	P,$4;S	a0;A	I,P;B(P)(G*1),P;D-8(H),V;B	P,(G)(V*1);Q	a1;a0:A	I,68a;D-8(H),F;A$1,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11526(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	af;J	E,E;Z	ab;B	32(G),H;A	64a,V;D-8(V),N;B(N)(H*1),P;B	G,E
A	l1+12(FP),F
B	H,G;A	V,H;a1:K	P,$4;S	a3;B	·_consts+408(SB),P;U(G)(P*1),P;J	P,P;Z	a2;B	·_consts+424(SB),I;A(G)(I*1),I;Q	aa;a2:B	G,72a;A$28118064,I;A$255,F;A$256,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);B	·_consts+416(SB),G;B	72a,H;B$1024,(H)(G*1);B	·_consts+424(SB),G;B$1024,(H)(G*1);B	·_consts+432(SB),G;B$8388608,(H)(G*1);B	·_consts+440(SB),G;B$8388608,(H)(G*1);B	·_consts+408(SB),G;t$1,(H)(G*1)
B	m+0(FP),E
A	l1+12(FP),F
B	H,G;A	64a,H;A$1024,I;Q	aa;a3:K	P,$250;AN	a9;B	·_consts+448(SB),I;D(I)(P*2),I;A	I,I;r	G,I;Af(I),I;J	I,I;Z	a9;K	I,$-2;AU	aa;U	BL,M;D-1(M),P;K	P,$3;AU	a6;K	M,$1;S	a4;A$200809,I;Q	aa;a4:K	M,$2;S	a5;A$131072,I;Q	aa;a5:K	M,$4;S	aa;A$65536,I;Q	aa;a6:D-6(M),P;K	P,$1;AN	a7;A$1,I;Q	aa;a7:K	M,$10;S	a8;W	I,I;Q	aa;a8:K	M,$11;S	aa;A$2147483647,I;Q	aa;a9:B	·_consts+168(SB),M;A$28,(G)(M*1);A$-1,I;aa:D	8(F),M;A$4,(G)(M*1);A	F,F;C	I,I;B	I,(G)(F*1);Q	ae;ab:B	G,E;A$9,F;A$1,G;A	68a,I;Q	ad;ac:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	af;A$1,F;W	G,G;W	I,I;ad:W	M,M;A	M,H;A	I,P;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	af;B	G,E;A	64a,H;ae:A	H,80(E)
c
af:
c

TEXT ·Fn6010(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a9;a0:
B	E,m+0(FP)
A	P,52a;B	32(E),H;D-16(P),M;A	M,80(E);D	28(I),V;A(V)(H*1),V;J	V,V;S	a1
A	F,l1+12(FP)
A	M,48a;D	16(I),V;A(V)(H*1),V;D-12(V),N;A	N,N;T$-16,V;A	V,V;A(N)(H*1),N;A	N,40a;A(V)(H*1),V;A	V,36a;W	G,G;W	I,I;Q	a5;a1:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;S	a3;a2:A	52a,E;A	E,80(F)
c
a3:
c
a4:
A	l1+12(FP),F
A	N,P;A	40a,N;A	V,G;B	M,I;A	48a,M;A	36a,V;a5:D	4(V),R;r	R,H;C(H),H;B	64(E),R;j	R,H;AA	a8;B	56(E),R;y$4,H;B(R)(H*1),X;B	8(R)(H*1),H;B	Ty9(SB),R;j	X,R;S	a7;B	I,56a;A	G,44a;B(H),P;A	M,I;A	N,F;B	H,G;n$-8;O	P;n$8
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),H;B	·_consts+304(SB),M;A(M)(H*1),M;J	M,M;S	a6;A	48a,I;A	I,M;B(H)(M*1),M;A	44a,P;A	P,V;z$3,P;A	52a,N;D-8(N),R;A(R)(H*1),R;T	R,V;A	P,F;y	F,M;B	56a,P;ORQ	P,M;K	V,$8;AH	a4
A	l1+12(FP),G
D	8(G),I;A$5,(H)(I*1);A	G,G;Aj$11,M;AR	X0,X0;Ah	M,X0;l	·gcf64_3ca0000000000000(SB),X1;AO	X1,X0;l	X0,(H)(G*1);B	E,F;Q	a2;a6:B	E,F;Q	a2;a7:B	X,E;B	R,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:Q	a9

TEXT ·Fn6037(SB),$112-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),M;A	M,76a;D-32(M),V;A	V,88a;A	V,80(E);D-24(M),N;A$1,(G)(N*1);J	I,I;S	a0;A$1,F;Q	a2;a0:
A	I,l0+8(FP)
B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E;A	E,84a;D	28(E),I;q$-8,I
B	m+0(FP),E
B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;D	16(E),V;A	84a,M;A	M,(G)(V*1);D	8(E),V;B$0,(G)(V*1);A	E,V;B$94489280513,N;B	N,(G)(V*1);J	M,M;Z	a1;A	E,80a;B	G,96a;D	20(E),I;B	F,E
A	l0+8(FP),F
B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	80a,E
B	m+0(FP),F
B	96a,G;A	84a,M;a1:D(E)(M*1),V;D	20(V),V;A	V,V;t$0,(G)(V*1);A	76a,P;D-16(P),V;A	E,(G)(V*1);B	F,E;A	P,M;A	88a,V;A$262,F;a2:D-8(M),N;A	F,(G)(N*1);D-16(M),P;A	P,92a;W	I,I;A$27996072,F;A	V,M;A$1,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn12020(SB);C 32a,E
B	m+0(FP),E
K	40(E),$0;S	a3;A	92a,I;B E,(f);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A	88a,I;B E,(f);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;Z	a4;a3:
c
a4:A	76a,E;A	E,80(F)
c

TEXT ·Fn6065(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,56a;D-16(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(N)(G*1),N;B	·_consts+456(SB),R;A(R)(G*1),R;D-12(H),X;A	R,(G)(X*1);A	P,R;D-4(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$9242667,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;K	E,$-1;S	a0;W	E,E;Q	a4;a0:B	32(G),H;A	56a,P;D-4(P),V;A(V)(H*1),V;D	8(V),N;U(N)(H*1),N;K	N,$8;Z	a1;W	E,E;Q	a4;a1:A	V,V;A(V)(H*1),V;T$-8,V;A	V,V;A(V)(H*1),I;J	I,I;S	a2;W	E,E;Q	a4;a2:A	I,60a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn6590(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a5;J	E,E;AF	a3;B	F,G;W	E,E;Q	a4;a3:B	32(F),G;A	60a,H;D	88(H),P;A(G)(P*1),G;J	G,G;A$0,G;AZ	H,G;A	G,E;B	F,G;a4:A	E,I;A$1,F;A	F,M;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn6490(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:
c
a6:B	32(G),F
A	l1+12(FP),I
T$8,I;J	E,E;A$3,E;A$2,H;v	H,E;A	E,(F)(I*1);A	56a,E;A	E,80(G)
c

TEXT ·Fn6290(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,56a;D-16(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(N)(G*1),N;B	·_consts+456(SB),R;A(R)(G*1),R;D-12(H),X;A	R,(G)(X*1);A	P,R;D-4(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$9242667,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),F;K	E,$-1;S	a0;A	56a,H;Q	a4;a0:A	56a,H;D-4(H),M;A(M)(F*1),M;D	8(M),P;U(P)(F*1),P;K	P,$8;S	a4;A	M,M;A(M)(F*1),M;T$-8,M;A	M,M;A(M)(F*1),I;J	I,I;Z	a4;A	I,60a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn6590(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),G;J	E,E;AF	a3;A	56a,H;B	G,E;B	F,G;B	E,F;Q	a4;a3:A	60a,E;D	88(E),I;A(G)(I*1),I;J	I,I;AU	a5;A	56a,H;B	G,E;B	F,G;B	E,F;a4:A$2,E;Q	a6;a5:T$12,E;r	G,E;C(E),E
A	l1+12(FP),I
A	I,H;B	E,(G)(H*1);A	56a,H;A$4,E;B	G,M;B	F,G;B	M,F;a6:
A	l1+12(FP),I
T$8,I;A	E,(F)(I*1);A	H,80(G)
c

TEXT ·Fn6293(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,56a;D-16(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(N)(G*1),N;B	·_consts+456(SB),R;A(R)(G*1),R;D-12(H),X;A	R,(G)(X*1);A	P,R;D-4(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$9242667,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),F;K	E,$-1;S	a0;A	56a,H;Q	a4;a0:A	56a,H;D-4(H),M;A(M)(F*1),M;D	8(M),P;U(P)(F*1),P;K	P,$8;S	a4;A	M,M;A(M)(F*1),M;T$-8,M;A	M,M;A(M)(F*1),I;J	I,I;Z	a4;A	I,60a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn6590(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),G;J	E,E;AF	a3;A	56a,H;B	G,E;B	F,G;B	E,F;Q	a4;a3:A	60a,E;D	88(E),I;A(G)(I*1),I;J	I,I;AU	a5;A	56a,H;B	G,E;B	F,G;B	E,F;a4:A$2,E;Q	a6;a5:u$-128,E;B(G)(E*1),E
A	l1+12(FP),I
A	I,H;B	E,(G)(H*1);A	56a,H;A$4,E;B	G,M;B	F,G;B	M,F;a6:
A	l1+12(FP),I
T$8,I;A	E,(F)(I*1);A	H,80(G)
c

TEXT ·Fn6296(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,56a;D-16(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(N)(G*1),N;B	·_consts+456(SB),R;A(R)(G*1),R;D-12(H),X;A	R,(G)(X*1);A	P,R;D-4(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$9242667,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),F;K	E,$-1;S	a0;A	56a,H;Q	a4;a0:A	56a,H;D-4(H),M;A(M)(F*1),M;D	8(M),P;U(P)(F*1),P;K	P,$8;S	a4;A	M,M;A(M)(F*1),M;T$-8,M;A	M,M;A(M)(F*1),I;J	I,I;Z	a4;A	I,60a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn6590(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),G;J	E,E;AF	a3;A	56a,H;B	G,E;B	F,G;B	E,F;Q	a4;a3:A	60a,E;D	88(E),I;A(G)(I*1),I;J	I,I;AU	a5;A	56a,H;B	G,E;B	F,G;B	E,F;a4:A$2,E;Q	a6;a5:T$24,E;l(G)(E*1),X0
A	l1+12(FP),E
A	E,I;l	X0,(G)(I*1);A	56a,H;A$5,E;B	G,I;B	F,G;B	I,F;a6:
A	l1+12(FP),I
T$8,I;A	E,(F)(I*1);A	H,80(G)
c

TEXT ·Fn6297(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,56a;D-16(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(N)(G*1),N;B	·_consts+456(SB),R;A(R)(G*1),R;D-12(H),X;A	R,(G)(X*1);A	P,R;D-4(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$9242667,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;B	32(G),F;K	E,$-1;S	a0;A	56a,H;Q	a4;a0:A	56a,H;D-4(H),M;A(M)(F*1),M;D	8(M),P;U(P)(F*1),P;K	P,$8;S	a4;A	M,M;A(M)(F*1),M;T$-8,M;A	M,M;A(M)(F*1),I;J	I,I;Z	a4;A	I,60a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn6590(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),G;J	E,E;AF	a3;A	56a,H;B	G,E;B	F,G;B	E,F;Q	a4;a3:A	60a,E;D	88(E),I;A(G)(I*1),I;J	I,I;AU	a5;A	56a,H;B	G,E;B	F,G;B	E,F;a4:A$2,E;Q	a6;a5:T$32,E;l(G)(E*1),X0
A	l1+12(FP),E
A	E,I;l	X0,(G)(I*1);A	56a,H;A$5,E;B	G,I;B	F,G;B	I,F;a6:
A	l1+12(FP),I
T$8,I;A	E,(F)(I*1);A	H,80(G)
c

TEXT ·Fn6360(SB),$88-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
B	32(E),G;A	80(E),M;A	M,72a;D-80(M),H;A	H,76a;A	H,80(E);D	28(I),H;A(H)(G*1),I;D-36(M),H;D-24(M),P;A	P,(G)(H*1);D-40(M),H;D-16(M),P;A	P,(G)(H*1);D-44(M),H;D-8(M),P;A	P,(G)(H*1);D-48(M),H;D-4(M),P;A	P,(G)(H*1);T$-48,M;A$8794247,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;S	a0;A$-1,E;Q	a3;a0:B	32(G),N;A	72a,R;D-24(R),X;B(X)(N*1),X;D-64(R),d;A	d,d;B	X,(N)(d*1);D-4(R),X;A(X)(N*1),X;A	76a,V;A	V,d;A	X,(N)(d*1);D-8(R),X;A(X)(N*1),X;D-76(R),d;A	X,(N)(d*1);D-16(R),X;B(X)(N*1),X;T$-72,R;B	X,(N)(R*1);B	G,E
A	l1+12(FP),I
A	l5+28(FP),F
A	l3+20(FP),M
A	l2+16(FP),H
A$8794559,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn6514(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;Z	a2;a1:W	E,E
A E,r0+32(FP)
c
a2:B	32(G),F
A	l4+24(FP),I
A	I,I;A	E,(F)(I*1);W	E,E;a3:A	72a,F;A	F,80(G)
A E,r0+32(FP)
c

TEXT ·Fn6401(SB),$88-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;A	80(E),M;A	M,72a;D-48(M),H;A	H,76a;A	H,80(E);D	28(I),H;A(H)(G*1),I;D-20(M),H;D-16(M),P;A	P,(G)(H*1);D-24(M),H;D-8(M),P;A	P,(G)(H*1);D-28(M),H;D-12(M),P;A	P,(G)(H*1);D-32(M),H;D-4(M),P;A	P,(G)(H*1);T$-32,M;A$8549570,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;S	a0;A$-1,E;Q	a3;a0:B	32(G),N;A	72a,R;D-4(R),X;A(X)(N*1),X;A	76a,V;A	V,d;A	X,(N)(d*1);D-12(R),X;A(X)(N*1),X;D-44(R),d;A	X,(N)(d*1);D-8(R),X;A(X)(N*1),X;D-40(R),d;A	X,(N)(d*1);D-16(R),X;A(X)(N*1),X;T$-36,R;A	X,(N)(R*1);B	G,E
A	l1+12(FP),I
A	l4+24(FP),F
A	l2+16(FP),M
A$9250459,H;A$8573340,P;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;A V,28a;O ·gcasmFwdFn6514(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;Z	a2;a1:W	E,E
A E,r0+32(FP)
c
a2:B	32(G),F
A	l3+20(FP),I
A	I,I;A	E,(F)(I*1);W	E,E;a3:A	72a,F;A	F,80(G)
A E,r0+32(FP)
c

TEXT ·Fn6510(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),F;A	F,48a;D-32(F),G;A	G,80(E);T$-24,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn6499(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;AF	a0;B	32(G),I
A	l1+12(FP),H
T$8,H;A$1,(I)(H*1);B	G,F;A	48a,P;W	H,H;Q	a5;a0:B	G,E;B E,(f);O ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),G
A	l1+12(FP),H
D	8(H),M;A$775,(G)(M*1);A	H,M;A	E,(G)(M*1);A	48a,P;D-24(P),V;A(V)(G*1),G;J	G,G;AS	a5;B	M,64a;Q	a2;a1:AC	G;B	E,F;A	48a,P;a2:A	G,52a;D-20(P),G;B	F,E
A	l0+8(FP),I
A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn6501(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;S	a3;B	G,E
A	l1+12(FP),I
W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11567(SB)
B	m+0(FP),E
K	40(E),$0;Z	a4;Q	a6;a3:A	E,56a;B	32(G),P;A	48a,H;D-20(H),V;A(V)(P*1),M;T$-16,H;A	H,60a
A	l0+8(FP),I
A	E,F;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn6502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),G;B	64a,H;A(H)(G*1),I;A	60a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13302(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;S	a6;A	56a,I;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;a4:A	52a,G;K	G,$1;S	a1;B	E,F;A	48a,P
A	l1+12(FP),H
a5:A	P,80(F);A	H,E
A E,r0+16(FP)
c
a6:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn6570(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
B	32(E),G;A	80(E),F;A	F,56a;D-32(F),H;A	H,80(E);D-8(F),H;A	H,68a;B$0,(G)(H*1);D-16(F),H;A	H,64a;B$0,(G)(H*1);T$-20,F;A	M,I;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn6499(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),P;J	E,E;AT	a0;A	56a,H;D-20(H),V;A(V)(P*1),F;T$-16,H;A	H,60a
A	l4+24(FP),P
K	P,$-559038242;AV	R8B;U	R8B,M;B	G,E
A	l2+16(FP),I
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn6569(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),H;J	E,E;AF	a3;B	H,P;a0:
A	l2+16(FP),H
T$148,H;s(P)(H*1),H;J	H,H;S	a1
A	l1+12(FP),F
T$8,F;A$2,(P)(F*1);Q	a2;a1:B	G,E
A	l3+20(FP),I
W	F,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11567(SB)
B	m+0(FP),G
K	40(G),$0;S	a5;a2:A$-1,E;Q	a7;a3:
A	l2+16(FP),M
T$148,M;s(M)(H*1),M;J	M,M;S	a4;A	68a,F;A(F)(H*1),F
A	l1+12(FP),I
D	8(I),M;A	F,(H)(M*1);A	64a,F;B(H)(F*1),F;A	I,I;B	F,(H)(I*1);W	E,E;Q	a7;a4:
A	l3+20(FP),M
A	M,M;A(M)(H*1),I;B	G,E;A	60a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13302(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:W	E,E
A E,r0+32(FP)
c
a6:W	E,E;a7:A	56a,F;A	F,80(G)
A E,r0+32(FP)
c

TEXT ·Fn6599(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	136(I),H;A(H)(G*1),H;J	H,H;S	a1;D	4(F),I;U(G)(I*1),I;AI$6,I;AD	a0;A	F,E
A E,r0+16(FP)
c
a0:A	F,I;w(G)(I*1);A	F,E
A E,r0+16(FP)
c
a1:
B	E,m+0(FP)
A	F,l1+12(FP)
A	H,56a;T$16,F;A	F,68a;A(F)(G*1),I;D	16(H),F;A	F,64a;T(G)(F*1),I;A	I,52a;T$28,I;q$-8,I;B E,(f);A I,8a;O ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;A	E,60a;B	32(F),G;B	G,72a;D	16(E),H;A	52a,P;A	P,(G)(H*1);D	8(E),H;B$0,(G)(H*1);A	E,H;B$94489280513,V;B	V,(G)(H*1);A	64a,H;A(H)(G*1),M;J	M,M;Z	a2;A	M,48a;D	20(E),I;A	56a,G;T$20,G;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	60a,E
B	m+0(FP),F
B	72a,G;A	48a,M;A	52a,P;a2:A	68a,H;A(H)(G*1),H;J	H,H;Z	a3;D(M)(E*1),I;D	20(I),I
A	l1+12(FP),G
T$20,G;B	F,E;A	G,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O Hp2(SB);A	60a,E;B	72a,G;A	52a,P;a3:D(E)(P*1),F;D	20(F),F;A	F,F;t$0,(G)(F*1)
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn6615(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),I;J	I,I;Z	a1
B	E,m+0(FP)
B	G,80a;D	16(I),H;A(H)(F*1),H;J	H,H;Z	a2;A	I,56a;T$20,H;A	I,M;B	M,72a;A(M)(F*1),P;A(H)(F*1),H;J	P,P;S	a0;B	F,88a;A	H,40a;A	P,48a;O Hp111(SB);A	48a,E;J	E,E
B	m+0(FP),E
B	88a,F;B	80a,G;A	56a,I;A	40a,H;B	72a,M;A	48a,P;a0:Z	a9;B	E,V;A	H,E;B	G,H;W	G,G;DIVL	P;A	G,60a;A	I,E;W	N,N;Q	a5;a1:W	E,E
A E,r0+16(FP)
c
a2:B E,(f);A I,8a;O ·gcasmFwdFn6614(SB)
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),F;B	80a,G;A$0,(F)(G*1);Q	a1;a3:W	E,E
A E,r0+16(FP)
c
a4:A	R,I;a5:D	8(I),R;A(R)(F*1),R;K	G,N;AH	a6;D	4(R),X;A(F)(X*1),X;T	N,X;K	G,X;AD	a6;A	R,44a;A	N,52a;A	R,G;B	G,64a;A(F)(G*1),I;B	V,E;B E,(f);A I,8a;O ·gcasmFwdFn6590(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;J	E,E;Z	a7;B	72a,H;A(G)(H*1),P;A	56a,E;B	80a,H;B	72a,M;B	F,V;A	52a,N;A	44a,R;B	G,F;A	60a,G;a6:D	4(R),X;A(F)(X*1),X;T	X,N;K	P,N;AN	a4;A	E,I;B	V,E;Q	a2;a7:B	64a,H;A(G)(H*1),I;J	I,I;S	a8;B	F,E;A	56a,I;Q	a2;a8:A	56a,G;T$12,G;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn6616(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;A	56a,I;Q	a2;a9:O	Tdiv(SB);AE	E,E

TEXT ·Fn7083(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-16(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),P;D	16(I),V;B	·_consts+464(SB),N;A(G)(N*1),N;D-12(M),R;A	H,X;D-4(M),d;A(V)(G*1),V;A	V,68a;A	N,(G)(R*1);A	d,(G)(X*1);A	P,I;A$9242667,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a0;K	E,$-1;Z	a3;B	32(G),F;A	68a,I;D-12(I),H;A	H,H;A(F)(H*1),M;D-32(I),P;J	M,M;Z	a2;A	P,64a;B	H,72a;B	G,E;A	P,I;B E,(f);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;Z	a1;a0:
c
a1:B	32(F),E;B	F,G;A	68a,I;B	72a,H;A	64a,P;B	E,F;a2:D-8(I),E;A	E,E;A$2,(F)(E*1);A	60a,E;D-4(E),M;A(F)(M*1),M;A(M)(F*1),M;A	M,V;w(F)(V*1);T$-24,I;A	I,I;A$776,(F)(I*1);A	P,I;A	M,(F)(I*1);B	·_consts+464(SB),I;A(F)(I*1),I;A	I,(F)(H*1);Q	a4;a3:A	60a,E;a4:A	E,80(G)
c

TEXT ·Fn7208(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-16(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),I;A	H,P;D-4(M),V;A	V,(G)(P*1);A$8707474,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;K	E,$-1;Z	a4;B	32(G),H
A	l0+8(FP),P
T$16,P;A(P)(H*1),P;T$-16,P;A	P,P;A(P)(H*1),P;J	P,P;Z	a1;A	60a,E;D-4(E),F;A(H)(F*1),F;A(F)(H*1),F;T$16,F;A(F)(H*1),F;K	F,P;Z	a5;D	16(P),I;U(H)(I*1),I;AI$0,I;AD	a7;D	312(F),I;A(I)(H*1),I;J	I,I;Z	a0;T$328,F;A(F)(H*1),F;AC	I;Q	aa;a0:W	I,I;Q	a8;a1:B	·_consts+304(SB),P;A(P)(H*1),P;J	P,P;Z	a2;T$16,P;A(P)(H*1),P;B	·_consts+472(SB),V;A(V)(H*1),H;K	H,P;Z	a4;a2:B	G,E;W	I,I;A$8521472,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;Z	a4;a3:
c
a4:A	60a,E;A	E,80(G)
c
a5:A$3,F;a6:
A	l1+12(FP),I
T$8,I;A	F,(H)(I*1);Q	a4;a7:T$8,F;A(F)(H*1),F;K	F,P;AV	BL;U	BL,I;Z	a8;J	F,F;S	a7;a8:J	I,I;S	a5;A$2,F;Q	a6;a9:T$4,F;AC	I;aa:A	F,M;A(M)(H*1),M;K	M,P;AV	DIB;U	DIB,M;Z	ab;J	I,I;S	a9;A	M,I;Q	a8;ab:A	M,I;Q	a8

TEXT ·Fn7229(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(H)(G*1),H;J	H,H;S	a5;D	16(I),H;A(H)(G*1),H;T$-16,H;A	H,H;A(G)(H*1),H;J	H,H;Z	a3;D	16(H),E;U(E)(G*1),E;J$83,E;S	a2;D	296(H),E;A(E)(G*1),E;K	E,$3895;A$0,I;v	E,I;J	I,I;S	a1;B	·_consts+480(SB),E;A(E)(G*1),E;K	E,H;Z	aa;D	16(E),I;U(I)(G*1),I;AI$0,I;AD	ac;D	312(H),I;A(I)(G*1),I;J	I,I;Z	a0;T$328,H;A(H)(G*1),H;AC	I;Q	af;a0:W	H,H;Q	ad;a1:A$3,E;Q	a9;a2:D	8(F),E;A$2,(G)(E*1)
c
a3:B	·_consts+304(SB),H;A(H)(G*1),H;J	H,H;Z	a4;T$16,H;A(H)(G*1),H;B	·_consts+472(SB),P;A(P)(G*1),G;K	G,H;Z	a8;a4:W	I,I;A$8521472,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a5:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a7;a6:
c
a7:
c
a8:
c
a9:T$8,F;A	E,(G)(F*1);Q	a8;aa:A$3,E;Q	a9;ab:A	I,H;ac:D	8(H),I;A(G)(I*1),I;K	I,E;AV	SIB;U	SIB,H;Z	ad;J	I,I;S	ab;ad:J	H,H;S	aa;A$2,E;Q	a9;ae:T$4,H;AC	I;af:A	H,M;A(G)(M*1),M;K	M,E;AV	DIB;U	DIB,M;Z	ag;J	I,I;S	ae;A	M,H;Q	ad;ag:A	M,H;Q	ad

TEXT ·Fn7311(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,56a;D-16(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),I;A	H,P;D-4(M),V;A	V,(G)(P*1);A$9223099,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a4;K	E,$-1;Z	a5;B	32(G),H
A	l0+8(FP),P
T$16,P;A(P)(H*1),P;T$-16,P;A	P,P;A(P)(H*1),P;J	P,P;Z	a2;A	56a,V;D-4(V),N;A(N)(H*1),F;A	F,72a;D	8(F),N;B(N)(H*1),R;AQ	R,R;S	a0;A	P,60a;A	N,76a;B	G,E;A	F,I;B E,(f);A I,8a;O ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),H;A	76a,F;B(F)(H*1),R;A	72a,F;B	E,G;A	60a,P;A	56a,V;a0:D	176(P),N;A(N)(H*1),N;T$172,P;A(P)(H*1),P;AY	R,P;D(N)(P*4),P;A	P,P;A(P)(H*1),P;K	P,$-1;Z	a1;D(N)(P*1),X;D	24(X),X;A	X,X;A(X)(H*1),X;T	N,P;K	X,F;Z	a8;A	N,64a;B	R,80a;Q	a9;a1:W	E,E;Q	a6;a2:B	·_consts+304(SB),P;A(P)(H*1),P;J	P,P;Z	a3;T$16,P;A(P)(H*1),P;B	·_consts+472(SB),V;A(V)(H*1),H;K	H,P;Z	a5;a3:B	G,E;W	I,I;A$8521472,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;Z	a5;a4:
c
a5:A	56a,E;A	E,80(G)
c
a6:J	E,E;S	a7
A	l1+12(FP),E
T$8,E;A$2,(H)(E*1);Q	a5;a7:A	E,E;A(H)(E*1),E;T$12,E;A(H)(E*1),E
A	l1+12(FP),F
T$8,F;J$64,E;A$2,E;A$3,I;v	I,E;A	E,(H)(F*1);Q	a5;a8:A	P,E;Q	a6;a9:D	16(P),d;B(H)(d*1),d;j	d,R;S	aa;J	X,X;Z	aa;D	16(X),d;A(H)(d*1),M;D	16(F),d;A(H)(d*1),d;K	d,M;S	aa;A	P,68a;D	20(X),I;T$20,F;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	ac;A	72a,F;A	68a,P;A	56a,V;A	64a,N;B	80a,R;aa:T$12,P;A(H)(P*1),P;K	P,$-1;Z	ab;D(P)(N*1),X;D	24(X),X;A	X,X;A(H)(X*1),X;T	N,P;K	X,F;S	a9;Q	a8;ab:W	E,E;Q	a6;ac:A	56a,V;A	68a,P;Q	a8

TEXT ·Fn7497(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	8(I),H;U(H)(G*1),H;K	H,$8;S	a7;D	8(F),H;U(H)(G*1),H;K	H,$8;S	a7;A	I,H;A(H)(G*1),H;D	20(H),M;A(M)(G*1),M;T$96,M;A(G)(M*1),M;A	F,P;A(P)(G*1),P;D	20(P),V;A(V)(G*1),V;T$96,V;A(G)(V*1),V;K	V,M;S	a7;D-72(P),F;A	F,F;D-72(H),I;A	I,I;A(I)(G*1),I;A(F)(G*1),F;J	I,I;Z	a1;J	F,F;Z	a0;K	I,F;Ac	CL;U	CL,E
A E,r0+16(FP)
c
a0:A$1,E
A E,r0+16(FP)
c
a1:J	F,F;Z	a2;A$1,E;Q	a6;a2:D-68(H),F;A	F,F;A(F)(G*1),F;J	F,F;S	a3;A$1,E;Q	a6;a3:D-68(P),I;A	I,I;A(I)(G*1),I;J	I,I;S	a4;A$1,E;Q	a6;a4:A	F,F;A(G)(F*1),F;A	I,I;A(G)(I*1),G;K	G,F;Z	a5;A$1,E;Q	a6;a5:W	E,E;a6:
A E,r0+16(FP)
c
a7:
B	E,m+0(FP)
B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13586(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;Z	a8;W	E,E
A E,r0+16(FP)
c
a8:
A E,r0+16(FP)
c

TEXT ·Fn7663(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),H;D-16(H),M;A	M,80(E);D	36(I),P;A(P)(G*1),V;J	V,V;S	a0;A$1,F;Q	a2;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	H,48a;A	M,52a;A	P,60a;D	8(V),H;A(G)(H*1),I;A$9437354,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;Z	a1
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),H
T$44,H;A(H)(G*1),H;J	H,H;S	ac;Q	a3;a1:
B	m+0(FP),E
A	48a,H;A$1,F;a2:A	H,80(E);A	F,E
A E,r0+16(FP)
c
a3:W	F,F;a4:J	F,F;S	a5;A	48a,H;W	F,F;Q	a2;a5:D	12(F),H;A(G)(H*1),H;J	H,H;S	a6;A	48a,H;W	F,F;Q	a2;a6:T$40,H;A(G)(H*1),I;J	I,I;S	a7;A	48a,H;W	F,F;Q	a2;a7:A	I,H;U(G)(H*1),H;K	H,$49;S	a8;D	1(I),H;U(G)(H*1),H;J	H,H;Z	aa;a8:A$8879606,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;Z	a9
B	m+0(FP),E
A	48a,H;W	F,F;Q	a2;a9:
B	m+0(FP),E
B	32(E),G;aa:A	60a,H;A(G)(H*1),H;T$8,H;A(G)(H*1),H;A	52a,M;A	M,P;A	H,(G)(P*1);A$1,I;A$9566562,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),G
K	40(G),$0;S	ab;B	G,E;A	48a,H;W	F,F;Q	a2;ab:W	E,E
A E,r0+16(FP)
c
ac:D	8(H),P;A(P)(G*1),I;J	I,I;Z	af;A	H,56a;A$9051564,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	ad;B	G,E;B	H,G;A	56a,H;Q	af;ad:A	56a,P;D	36(P),V;A(V)(H*1),V;J	V,V;S	ae;B	G,E;B	H,G;A	P,H;Q	af;ae:D	8(V),M;A(H)(M*1),I;B	G,E;A$9437354,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;Z	ag;B	G,E;B	H,G;A	56a,H;af:T$24,H;A(H)(G*1),H;J	H,H;S	ac;Q	a3;ag:B	G,E;A	56a,F;B	H,G;Q	a4

TEXT ·Fn7824(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;A	80(E),H;A	H,60a;D-16(H),P;A	P,80(E);D-8(H),V;A	F,(G)(V*1);D	8(I),V;U(G)(V*1),V;K	V,$7;S	a1;A	I,P;A(P)(G*1),P;T$24,P;A(P)(G*1),G;J	G,G;Z	a2
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	G,64a;A	G,I;A$8,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11465(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a3;B	32(G),H;A	60a,F;D-4(F),P;A	P,68a;A	E,(H)(P*1);A	64a,M;A	M,H;z$3,H;J	H,H;Z	a0;A	E,I;W	F,F;A	H,M;B	G,E;B E,(f);A I,8a;A F,12a;A M,16a;O Hp77(SB);A	60a,F
B	m+0(FP),G
a0:
A	l2+16(FP),I
T$100,I;T$-4,F;B	G,E;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn13516(SB)
B	m+0(FP),E
K	40(E),$0;S	a3;B	32(E),G;A	68a,P;A(P)(G*1),P
A	l1+12(FP),V
D	12(V),N;A	64a,R;A	R,(G)(N*1);T$8,V;A	P,(G)(V*1);A	60a,M;T$-8,M
A	l0+8(FP),I
A$5911,F
A	l2+16(FP),H
B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn7826(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;B	G,E;A	60a,H;Q	a2;a1:A	P,H;A$8913584,(G)(H*1);A	M,I;A$8635152,F;A	P,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn7818(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;B	G,E;A	60a,H;a2:A	H,80(E)
c
a3:
c

TEXT ·Fn812(SB),$72-12
L
B m+0(FP),E
B	32(E),G;B	·_consts+40(SB),H;A(G)(H*1),H;J	H,H;S	a8;B	·_consts+48(SB),H;U(H)(G*1),H;K	H,$1;Z	a0;W	F,F;Q	a9;a0:
B	E,m+0(FP)
B	·_consts+56(SB),H;U(H)(G*1),H;K	H,$7;Z	a1;B	·_consts+72(SB),F;A(F)(G*1),F;T$292,F;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn11840(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a3;B	32(F),G;J	E,E;Z	a8;B	F,E;a1:r	·_consts+64(SB),G;A(G),I;A$9281942,F;A$20,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13251(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	a2;B	H,G;Q	a8;a2:D	8(E),M;U(M)(H*1),M;K	M,$6;Z	a5;A	E,60a;A	E,I;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn13646(SB)
B	m+0(FP),E
K	40(E),$0;Z	a4;a3:W	E,E
A E,r0+8(FP)
c
a4:B	32(E),H;A	60a,E
B	m+0(FP),G
a5:A	E,M;A(M)(H*1),I;T$20,I;A	I,56a;B	G,E;A$8692068,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn38006(SB);C 16a,E;J	E,E;Z	a6
B	m+0(FP),F
B	32(F),F;A$31,E;Q	a7;a6:
B	m+0(FP),E
A	56a,I;A$8894581,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn38006(SB);C 16a,E
B	m+0(FP),G
B	32(G),G;J	E,E;Z	a8;B	G,F;A$15,E;a7:B	·_consts+40(SB),I;A	E,(F)(I*1);B	F,G;a8:r	·_consts+40(SB),G;A(G),F;a9:A	F,E
A E,r0+8(FP)
c

TEXT ·Fn8123(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-16(M),H;A	H,80(E);D	16(I),P;D-4(M),V;A	V,76a;D-8(M),N;A	N,72a;D	28(I),R;A	H,X;D-4(M),d;D-12(M),g;D-8(M),F;A(P)(G*1),P;A	P,68a;A$0,(G)(V*1);A$0,(G)(N*1);A(R)(G*1),I;A	d,(G)(X*1);A	F,(G)(g*1);A$8527539,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;Z	a3;B	32(G),H;A	68a,I;D-4128(I),P;A	P,P;A(H)(P*1),H;J	H,H;S	a0;B	G,E;W	I,I;A$9022530,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a1;Q	a3;a0:T$-4100,I;A	I,64a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	76a,H;A(H)(G*1),M;A	72a,H;A(H)(G*1),H;A	64a,I;A	E,G;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn9274(SB);C 24a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),G
A	l1+12(FP),I
A	I,H;A	E,(G)(H*1);T$4,E;A(E)(G*1),E;T$8,I;J$64,E;A$262,E;A$6,H;v	H,E;A	E,(G)(I*1);B	F,G;a3:A	60a,E;A	E,80(G)
c

TEXT ·Fn8203(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(H)(G*1),H;J	H,H;S	a4;T$16,I;A	I,H;A(H)(G*1),H;D-4128(H),P;A	P,P;A(P)(G*1),P;J	P,P;Z	a3;D-4096(H),M;A	M,M;A(M)(G*1),P;J	P,P;S	a0
A	F,l1+12(FP)
B	M,48a;D-4168(H),F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn8172(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),F;K	E,$-1;Z	a2;B	48a,E;A(E)(F*1),P;B	F,G
A	l1+12(FP),F
a0:A	F,E;A	P,(G)(E*1);D	4(P),E;U(G)(E*1),E;AI$6,E;AD	a1;D	8(F),E;A$6,(G)(E*1)
c
a1:A	P,E;w(G)(E*1);D	8(F),E;A$262,(G)(E*1)
c
a2:
A	l1+12(FP),E
D	8(E),G;A$6,(F)(G*1);B	·_consts+104(SB),G;A(G)(F*1),G;A	E,E;A	G,(F)(E*1)
c
a3:W	I,I;A$9022530,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a5
c
a4:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a6;a5:
c
a6:
c

TEXT ·Fn8223(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(G)(H*1),H;J	H,H;S	a5;D	16(I),H;A(H)(G*1),H;T$-24,H;A	H,H;A(H)(G*1),H;T$4,H;A(H)(G*1),H;J	H,H;Z	a4;D	16(H),P;U(G)(P*1),V;J	V,V;Z	a4;A(P)(G*1),E;D	8(H),I;J$65280,E;S	a0;A	I,E;Q	a3;a0:U	AL,E;K	E,$10;S	a1;A	I,E;A(E)(G*1),E;D	17(E),I;U(I)(G*1),I;T$8,E;J	I,I;Z	a3;Q	a2;a1:A	I,E;a2:A	E,H;A(G)(H*1),H;w(G)(H*1);a3:A	E,I;B(G)(I*1),I;T$8,E;A(E)(G*1),E;D	8(F),H;A	E,(G)(H*1);A	F,E;B	I,(G)(E*1)
c
a4:B	·_consts+488(SB),H;A(H)(G*1),I;A$8908336,F;W	M,M;B E,(f);A I,8a;A F,12a;B M,16a;O ·Fn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6
c
a5:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a7;a6:
c
a7:
c

TEXT ·Fn8224(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(G)(H*1),H;J	H,H;S	a5;D	16(I),H;A(H)(G*1),H;T$-24,H;A	H,H;A(H)(G*1),H;A(G)(H*1),H;J	H,H;Z	a4;D	16(H),P;U(P)(G*1),V;J	V,V;Z	a4;A(P)(G*1),E;D	8(H),I;J$65280,E;S	a0;A	I,E;Q	a3;a0:U	AL,E;K	E,$10;S	a1;A	I,E;A(G)(E*1),E;D	17(E),I;U(I)(G*1),I;T$8,E;J	I,I;Z	a3;Q	a2;a1:A	I,E;a2:A	E,H;A(H)(G*1),H;w(G)(H*1);a3:A	E,I;B(G)(I*1),I;T$8,E;A(E)(G*1),E;D	8(F),H;A	E,(G)(H*1);A	F,E;B	I,(G)(E*1)
c
a4:B	·_consts+488(SB),H;A(H)(G*1),I;A$8908336,F;W	M,M;B E,(f);A I,8a;A F,12a;B M,16a;O ·Fn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6
c
a5:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a7;a6:
c
a7:
c

TEXT ·Fn8239(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;D	28(I),G;A(F)(G*1),G;J	G,G;S	a4;D	16(I),G;A(G)(F*1),G;D-12(G),H;A	H,H;D-24(G),M;A	M,M;D-20(G),P;A	P,P;A(P)(F*1),V;A(H)(F*1),H;A(M)(F*1),M;J	V,V;Z	a0;T$20,V;A(V)(F*1),N;D-1(N),R;A	R,(F)(V*1);K	N,$1;S	a0;A	G,44a;A	H,36a;A	M,40a;B	P,48a;A(P)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;S	a5;B	32(F),F;A	44a,G;A	36a,H;A	40a,M;B	48a,P;a0:AI$1,H;AD	a1;D	8(M),E;A(F)(E*1),E;AC	E;T$4,M;Q	a2;a1:W	E,E;a2:T$-16,G;A	G,G;A	E,(F)(G*1);A	M,E;A(F)(E*1),E;A	E,(F)(P*1);J	E,E;Z	a3;T$20,E;w(F)(E*1);a3:
c
a4:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a6;a5:
c
a6:
c

TEXT ·Fn8267(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,56a;D-16(M),H;A	H,80(E);D	28(I),P;A(P)(G*1),I;A	H,P;D-4(M),V;A	V,(G)(P*1);A$8391991,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;Z	a7;B	32(G),F
A	l0+8(FP),H
T$16,H;A	56a,M;D-4(M),P;A(P)(F*1),I;D	8(I),P;U(P)(F*1),P;A(H)(F*1),H;K	P,$4;S	a0;A	I,E;B(F)(E*1),E;Q	a3;a0:A	H,60a;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn8268(SB);B 16a,E
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),G;B	·_consts+304(SB),I;A(G)(I*1),I;J	I,I;S	a5;A	60a,H;A	56a,M;B	G,I;B	F,G;B	I,F;a3:D-32(H),I;A	I,I;B(F)(I*1),I;j	I,E;AN	a4;A$2,E;Q	a6;a4:D-24(H),I;A	I,I;z$4,E;T(F)(I*1),E;T$8,E;U(E)(F*1),E;K	E,$1;A$3,E;A$2,I;Ad	I,E;Q	a6;a5:A	56a,M;A$2,E;B	G,I;B	F,G;B	I,F;a6:
A	l1+12(FP),I
T$8,I;A	E,(F)(I*1);Q	a8;a7:A	56a,M;a8:A	M,80(G)
c

TEXT ·Fn8357(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(G)(H*1),H;J	H,H;S	a3;D	16(I),H;A(H)(G*1),H;D-88(H),P;A	P,P;A(P)(G*1),P;J	P,P;Z	a2;D-84(H),E;A	E,E;A(E)(G*1),E;D(E)(E*4),E;D(P)(E*8),I;D	16(I),I;A	I,I;A(I)(G*1),I;D(P)(E*8),E;D	8(E),E;J$65280,I;Z	a1;U	BL,I;K	I,$10;S	a0;A	E,E;A(E)(G*1),E;D	17(E),I;U(G)(I*1),I;T$8,E;J	I,I;Z	a1;a0:A	E,I;A(G)(I*1),I;w(G)(I*1);a1:A	E,I;B(G)(I*1),I;T$8,E;A(E)(G*1),E;D	8(F),H;A	E,(G)(H*1);A	F,E;B	I,(G)(E*1)
c
a2:W	I,I;A$9057933,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a4
c
a3:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a5;a4:
c
a5:
c

TEXT ·Fn8366(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,60a;D-16(M),H;A	H,80(E);D	16(I),P;D	28(I),V;A(V)(G*1),I;A	H,V;D-4(M),N;A(P)(G*1),P;A	P,56a;A	N,(G)(V*1);A$9223099,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a1;K	E,$-1;Z	a5;B	32(G),F;A	56a,H;T$-8,H;A	H,H;A(H)(F*1),I;D	4(I),M;A(M)(F*1),M;AI$6,M;AH	a3;A	I,P;A(P)(F*1),V;D-1(V),N;A	N,(F)(P*1);K	V,$1;S	a3;B	H,64a;AI$7,M;AD	a0;B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),G;B	64a,H;B	G,E;B	F,G;B	E,F;Q	a3;a0:B	G,E;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;Z	a2;a1:
c
a2:B	32(F),E;B	F,G;B	64a,H;B	E,F;a3:A	60a,E;D-4(E),I;A(I)(F*1),I;D	4(I),M;U(F)(M*1),M;AI$6,M;AH	a4;A	I,M;w(F)(M*1);a4:A	I,(F)(H*1);Q	a6;a5:A	60a,E;a6:A	E,80(G)
c

TEXT ·Fn8426(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(H)(G*1),H;J	H,H;S	a6;D	16(I),H;A(H)(G*1),H;D-56(H),P;A	P,P;A(G)(P*1),P;K	P,$-1;Z	a5;D-24(H),E;A	E,E;U(G)(E*1),I;J	I,I;Z	a4;A(E)(G*1),E;D-32(H),I;J$65280,E;S	a0;A	I,E;Q	a3;a0:U	AL,E;K	E,$10;S	a1;A	I,E;A(E)(G*1),E;D	17(E),I;U(I)(G*1),I;T$8,E;J	I,I;Z	a3;Q	a2;a1:A	I,E;a2:A	E,H;A(G)(H*1),H;w(G)(H*1);a3:A	E,I;B(G)(I*1),I;T$8,E;A(E)(G*1),E;D	8(F),H;A	E,(G)(H*1);A	F,E;B	I,(G)(E*1)
c
a4:D	8(F),E;A$1,(G)(E*1)
c
a5:W	I,I;A$9057933,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a7
c
a6:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;Z	a8;a7:
c
a8:
c

TEXT ·Fn8443(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	ab;a0:
B	E,m+0(FP)
B	32(E),H;D-32(V),P;A	P,80(E);D	28(I),P;A(P)(H*1),P;J	P,P;S	a4;D	16(I),P;A(P)(H*1),I;D-56(I),P;A	P,P;A(P)(H*1),P;K	P,$-1;Z	a3;D-104(I),M;A	M,M;A(M)(H*1),P;D-128(I),V;J	P,P;Z	a2;D	64(P),N;A(N)(H*1),N;T$4,N;r	N,H;C(H),H;B	64(E),N;j	N,H;AA	aa;B	56(E),N;y$4,H;B(H)(N*1),R;B	8(H)(N*1),G;B	Ty6(SB),H;j	R,H;S	a9;A	I,52a;A	V,48a;B	M,56a;B(G),F;A	P,I;n$-24;O	F;n$24
B	m+0(FP),F
K	40(F),$0;S	a6;J	E,E;Z	a1;B	F,E;A	48a,V;Q	a2;a1:B	F,E;A	48a,I;B E,(f);A I,8a;O ·gcasmFwdFn8376(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),H;B	56a,M;A(M)(H*1),I;D	64(I),M;A(M)(H*1),M;T$16,M;r	M,H;C(H),H;B	64(E),M;j	M,H;AA	a8;B	56(E),M;y$4,H;B(H)(M*1),P;B	8(H)(M*1),G;B	Ty4(SB),H;j	P,H;S	a7;B(G),F;n$-24;O	F;n$24
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),F;A	52a,G;T$-64,G;A	G,G;INCQ(F)(G*1);A	48a,V;a2:A	V,I;B E,(f);A I,8a;O ·gcasmFwdFn8440(SB)
B	m+0(FP),F
K	40(F),$0;S	a6;Q	a5;a3:W	I,I;A$9057933,F;A	I,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;B	G,F;Q	a5;a4:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;S	a6;a5:T$32,80(F)
c
a6:
c
a7:B	P,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);ab:Q	ab

TEXT ·Fn858(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;D	4(I),H;A(G)(H*1),H;B	H,80a;W	P,P;Q	a1;a0:A	64a,R;D(R)(E*1),F;B	G,E;A	V,M;B	H,G;A	N,P;B	80a,H;a1:A	M,76a;A	P,60a;A	F,64a;A(H)(G*1),I;K	M,$2147483647;A$2147483647,G;A	M,H;BB	G,H;A	H,72a;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn15028(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a9;B	32(G),H;B	80a,P;A(P)(H*1),V;J	V,V;S	a2;W	V,V;Q	a4;a2:D	16(V),N;A(H)(N*1),N;K	N,$7247;Z	a3;W	V,V;Q	a4;a3:T$76,V;A(V)(H*1),V;a4:J	V,V;Z	a5
A	l0+8(FP),I
D	80(I),V;s(H)(V*1),N;AY$8,N;AK	N,(H)(V*1);Q	a6;a5:
A	l0+8(FP),I
a6:J	E,E;AT	a8;A	76a,V;A	72a,N;u	N,V;A	60a,N;T	E,N;J	V,V;Z	a7;D	80(I),R;U(H)(R*1),R;AI$3,R;AD	a0;a7:A	N,E
A E,r0+24(FP)
c
a8:A	E,68a;B	G,E;A	72a,F;A$9090479,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn857(SB)
B	m+0(FP),G
K	40(G),$0;S	a9;A	68a,E
A E,r0+24(FP)
c
a9:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn8736(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(H)(G*1),H;D-3(H),M;K	M,$-3;AA	a4
A	F,l1+12(FP)
D	48(I),M;K	H,$1;Z	a0;D	72(I),H;U(G)(H*1),G;K	G,$3;Z	a3;K	G,$2;Z	a0;A	M,68a;T$64,I;A	I,64a;A$2,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11523(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;S	a1;B	G,E;A	68a,M;a0:A	M,I;B E,(f);A I,8a;O ·gcasmFwdFn13856(SB)
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),E
A	l1+12(FP),F
T$8,F;A$3,(E)(F*1)
c
a1:K	E,$2;S	a2;A	E,F;A$9,G;A	64a,I
B	m+0(FP),E
Q	a5;a2:B	G,E;A	68a,M;a3:A	M,I;B E,(f);A I,8a;O ·gcasmFwdFn13853(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),F
A	l1+12(FP),G
A	G,I;A	E,(F)(I*1);T$4,E;A(E)(F*1),E;T$8,G;J$64,E;A$262,E;A$6,I;v	I,E;A	E,(F)(G*1)
c
a4:A$1,I;A$2,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;W	F,F;A$1,G;W	I,I;a5:W	M,M;A	F,H;A	I,P;A	G,I;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a6:
c

TEXT ·Fn9020(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,68a;D-16(H),P;A	P,80(E);D-8(H),P;A$4294967295,V;B	V,(G)(P*1);D	28(I),V;A(V)(G*1),V;K	V,$2;AD	a3
A	F,l1+12(FP)
A	P,76a;J	V,V;Z	a1;D	56(I),V;U(G)(V*1),V;T$48,I;K	V,$4;S	a0;A	I,I;B(G)(I*1),I;B	I,(G)(P*1);Q	a1;a0:A	I,72a;D-8(H),F;A$1,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11526(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;Z	a2;B	G,E;a1:B E,(f);O ·gcasmFwdFn10972(SB);C 8a,E
B	m+0(FP),E
K	40(E),$0;S	a6;B	32(E),F;A	76a,G;A(G)(F*1),I;B E,(f);A I,8a;O ·gcasmFwdFn9011(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;B E,(f);O ·gcasmFwdFn10966(SB)
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),E
A	l1+12(FP),G
T$8,G;A$3,(E)(G*1);Q	a5;a2:B	G,E;A$9,F;A$1,G;A	72a,I;Q	a4;a3:W	I,I;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;A$1,F;W	G,G;W	I,I;a4:W	M,M;A	M,H;A	I,P;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;B	G,F;a5:A	68a,E;A	E,80(F)
c
a6:
c

TEXT ·Fn9160(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	16(F),P;A(G)(P*1),P;K	P,$60;Z	a0;A$-1,E;Q	a9;a0:D	20(F),P;U(P)(G*1),P;K	P,$36;Z	a1;A$-1,E;Q	a9;a1:D	21(F),P;U(P)(G*1),P;K	P,$50;Z	a2;A$-1,E;Q	a9;a2:D	22(F),P;U(P)(G*1),P;K	P,$121;Z	a3;A$-1,E;Q	a9;a3:D	23(F),P;U(P)(G*1),P;K	P,$36;Z	a4;A$-1,E;Q	a9;a4:D	24(F),P;U(P)(G*1),P;D-48(P),V;U	R9B,V;K	V,$9;AA	a5;A$-1,E;Q	a9;a5:D	25(F),V;U(V)(G*1),V;T$-48,V;U	R9B,N;K	N,$9;AA	a6;A$-1,E;Q	a9;a6:D	26(F),N;U(N)(G*1),G;K	G,$36;Z	a7;A$-1,E;Q	a9;a7:D(P)(P*1),G;D(G)(G*4),G;D	32(G),G;A	V,P;U	R8B,P;A	G,G;q$254,G;AW(P)(G*1),V;AW-4(V),V;AW(P)(G*1),H;j	V,$27;AA	a8;A$-1,E;Q	a9;a8:
B	E,m+0(FP)
A$8455750,F;A$4,M;B E,(f);A I,8a;A F,12a;A M,16a;B H,24a;O ·gcasmFwdFn11550(SB)
B	m+0(FP),G
K	40(G),$0;S	aa;W	E,E;a9:
A E,r0+16(FP)
c
aa:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn9217(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),V;A(G)(V*1),V;K	V,$2;S	a4;D	56(I),V;U(V)(G*1),V;D	48(I),N;K	V,$9;Z	a0;A$9,F;A$1,G;A$14,I;Q	a5;a0:D	72(I),V;U(V)(G*1),V;D	64(I),R;K	V,$7;Z	a1;A$9,F;A$2,G;A$6,I;A	R,N;Q	a5;a1:
A	F,l1+12(FP)
A	R,F;A(G)(F*1),F;A	F,68a;A	N,I;B E,(f);A I,8a;O ·gcasmFwdFn9214(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;J	E,E;S	a2;B	F,E;A$1,I;A$8448226,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a2:A	E,I;B	F,E;A	68a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn9216(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;K	E,$-1;Z	a3;B	32(G),E
A	l1+12(FP),F
T$8,F;A$3,(E)(F*1);a3:
c
a4:A$2,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;A$1,F;W	G,G;W	I,I;W	N,N;a5:W	M,M;A	I,H;A	N,P;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a6:
c

TEXT ·Fn9218(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),V;A(G)(V*1),V;K	V,$2;S	a4;D	56(I),V;U(V)(G*1),V;D	48(I),N;K	V,$9;Z	a0;A$9,F;A$1,G;A$14,I;Q	a5;a0:D	72(I),V;U(V)(G*1),V;D	64(I),R;K	V,$7;Z	a1;A$9,F;A$2,G;A$6,I;A	R,N;Q	a5;a1:
A	F,l1+12(FP)
A	R,F;A(G)(F*1),F;A	F,68a;A	N,I;B E,(f);A I,8a;O ·gcasmFwdFn9214(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;J	E,E;S	a2;B	F,E;A$1,I;A$8448226,F;W	M,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11510(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a2:A	E,I;B	F,E;A	68a,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn9219(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;K	E,$-1;Z	a3;B	32(G),E
A	l1+12(FP),F
T$8,F;A$3,(E)(F*1);a3:
c
a4:A$2,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;A$1,F;W	G,G;W	I,I;W	N,N;a5:W	M,M;A	I,H;A	N,P;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a6:
c

TEXT ·Fn9221(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;D	8(I),G;A	G,44a;A(G)(F*1),I;A	I,36a;D	12(I),H;A(H)(F*1),H;J	H,H;Z	a1;A	H,M;A(M)(F*1),P;D-1(P),V;A	V,(F)(M*1);K	P,$1;Z	a0;D	4(H),M;A(M)(F*1),F;J$-1008,F;S	a1;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn13207(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A	36a,I;Q	a1;a0:A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn13596(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;A	36a,I;a1:B E,(f);A I,8a;O ·gcasmFwdFn11603(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),F;A	36a,G;D	16(G),H;A(H)(F*1),I;J	I,I;Z	a3;A	H,40a;A	I,M;A(M)(F*1),P;D-1(P),V;A	V,(F)(M*1);K	P,$1;Z	a2;D	4(I),M;A(M)(F*1),M;J$-1008,M;S	a3;B E,(f);A I,8a;O ·gcasmFwdFn13207(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),F;A	36a,G;A	40a,H;Q	a3;a2:B E,(f);A I,8a;O ·gcasmFwdFn13596(SB)
B	m+0(FP),E
K	40(E),$0;S	a4;B	32(E),F;A	36a,G;A	40a,H;a3:A$0,(F)(H*1);D	8(G),H;B$0,(F)(H*1);A	G,G;B$0,(F)(G*1);A	44a,G;A(F)(G*1),I;B E,(f);A I,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),E;A	44a,F;A$0,(E)(F*1)
c
a4:
c

TEXT ·Fn9304(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),P;A(G)(P*1),P;K	P,$1;S	a4
A	F,l1+12(FP)
D	56(I),P;U(G)(P*1),P;T$48,I;K	P,$6;S	a0;A	I,P;A(P)(G*1),P;Q	a1;a0:A	I,68a;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;Z	a3;B	32(G),P
A	l1+12(FP),F
B	P,G;A	E,P
B	m+0(FP),E
a1:D	16(P),V;A(V)(G*1),V;K	V,$1;Z	a2;A	P,64a;J	V,V;A$9043824,M;A$9083963,G;v	G,M;W	I,I;A$8192,F;A	I,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;S	a6;B	32(G),G
A	l1+12(FP),F
A	64a,P;a2:D	20(P),E;U(G)(E*1),E;D	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
c
a3:B	G,E;A$9,F;A$1,G;A$4,I;A	68a,H;Q	a5;a4:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;A$1,F;W	G,G;W	I,I;W	H,H;a5:W	M,M;A	H,P;A	I,H;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a6:
c

TEXT ·Fn9323(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	28(I),H;A(H)(G*1),H;K	H,$1;S	a4
A	F,l1+12(FP)
D	56(I),H;U(G)(H*1),H;T$48,I;K	H,$6;S	a0;A	I,H;A(H)(G*1),H;Q	a1;a0:A	I,68a;A$1,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11520(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;Z	a3;B	32(G),F;B	F,G;A	E,H
B	m+0(FP),E
A	l1+12(FP),F
a1:D	16(H),M;A(M)(G*1),M;J	M,M;Z	a2;A	H,I;B E,(f);A I,8a;O ·gcasmFwdFn9324(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a6;B	32(F),F
A	l1+12(FP),G
A	G,I;A	E,(F)(I*1);T$4,E;A(E)(F*1),E;T$8,G;J$64,E;A$262,E;A$6,I;v	I,E;A	E,(F)(G*1)
c
a2:D	8(F),E;A$6,(G)(E*1);B	·_consts+104(SB),E;A(E)(G*1),E;A	F,F;A	E,(G)(F*1)
c
a3:B	G,E;A$9,F;A$1,G;A$4,I;A	68a,H;Q	a5;a4:A$1,I;A	I,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;S	a6;A$1,F;W	G,G;W	I,I;W	H,H;a5:W	M,M;A	H,P;A	I,H;A	F,I;A	G,F;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;A P,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;S	a6
c
a6:
c

TEXT ·Fn9432(SB),$48-12
L
B m+0(FP),E
B	32(E),F;B	·_consts+496(SB),G;A(F)(G*1),G;J	G,G;S	a0;B	·_consts+504(SB),G;A(G)(F*1),G;J	G,G;Z	a0;B	·_consts+512(SB),I;A(F)(I*1),I;w	G;Q	a2;a0:
B	E,m+0(FP)
A$4136,I;B E,(f);A I,8a;O ·gcasmFwdFn11454(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;S	a4;B	32(F),F;D	24(E),G;B$0,(F)(G*1);D	4(E),G;B$0,(F)(G*1);D	12(E),G;B$0,(F)(G*1);D	56(E),G;A$0,(F)(G*1);D	48(E),G;B$0,(F)(G*1);D	40(E),G;t$0,(F)(G*1);A	E,G;D	48(E),I;A	I,(F)(G*1);B	·_consts+520(SB),G;B(F)(G*1),G;D	32(E),I;B	G,(F)(I*1);B	·_consts+496(SB),G;A(F)(G*1),G;J	G,G;Z	a1;A	E,I;Q	a3;a1:B	·_consts+512(SB),I;A	E,(F)(I*1);A$1,G;A	E,I;a2:r	·_consts+504(SB),F;A	G,(F);a3:A	I,E
A E,r0+8(FP)
c
a4:W	E,E
A E,r0+8(FP)
c

TEXT ·Fn9542(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),H;A	H,60a;D-16(H),P;A	P,80(E);D	28(I),V;A(V)(G*1),V;D	24(I),N;U(G)(N*1),N;B	·_consts+528(SB),R;A(R)(G*1),R;D-12(H),X;A	R,(G)(X*1);A	P,R;D-4(H),X;A	X,(G)(R*1);D	16(I),G;K	N,$8;A$0,F;Ad	G,F;A	V,I;A$9242667,M;A	P,H;B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn11539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a6;J	E,E;S	a4;B	32(G),E;A	60a,F;D-4(F),I;A(I)(E*1),I;A(I)(E*1),I;T$-4,I;A	I,I;A(I)(E*1),I;A(I)(E*1),I;J	I,I;S	a0;A$-28,I;Q	a3;a0:B	·_consts+536(SB),H;T	I,H;A(H)(E*1),H;J	H,H;Z	a1;A$2,I;Q	a3;a1:B	·_consts+544(SB),H;T	I,H;A(H)(E*1),H;J	H,H;Z	a2;A$1,I;Q	a3;a2:B	·_consts+552(SB),H;T	H,I;A(I)(E*1),I;J	I,I;Ac	BL;U	BL,I;a3:
A	l1+12(FP),H
D	8(H),M;A$4,(E)(M*1);A	H,H;C	I,I;B	I,(E)(H*1);Q	a5;a4:A	60a,F;a5:A	F,80(G)
c
a6:
c

TEXT ·Fn9628(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a8;a0:
B	E,m+0(FP)
A	V,84a;B	32(E),H;D-16(V),P;A	P,80(E);D	28(I),N;A(N)(H*1),N;J	N,N;S	a3;D	16(I),N;A(N)(H*1),N;D-4(N),R;A	R,R;D-8(N),X;A	X,X;A(X)(H*1),X;T$12,X;r	H,X;C(X),X;B	64(E),d;A(R)(H*1),I;j	d,X;AA	a7;B	56(E),H;y$4,X;B(H)(X*1),R;B	8(H)(X*1),G;B	Ty0(SB),H;j	R,H;S	a6
A	F,l1+12(FP)
A	P,80a;A	N,76a;B(G),H;W	F,F;A	F,M;n$-40;O	H;n$40
B	m+0(FP),H
K	40(H),$0;S	a5;B	32(H),G;J	E,E;S	a2;B	·_consts+560(SB),P;A(P)(G*1),P;J	P,P;Z	a1;B	H,E;B E,(f);O ·gcasmFwdFn11491(SB)
B	m+0(FP),F
K	40(F),$0;S	a5;Q	a4;a1:A	76a,P;T$16,P;A(P)(G*1),P;T$4,P;A(P)(G*1),P;A	80a,V;A	V,N;A	P,(G)(N*1);B	·_consts+568(SB),P;A(P)(G*1),I;B	H,E;W	F,F;A$8850072,M;A	V,H;B E,(f);A I,8a;B F,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	G,F;Q	a4;a2:
A	l1+12(FP),F
A	F,I;A	E,(G)(I*1);T$4,E;A(E)(G*1),E;T$8,F;J$64,E;A$262,E;A$6,I;v	I,E;A	E,(G)(F*1);B	H,F;Q	a4;a3:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;S	a5;a4:A	84a,E;A	E,80(F)
c
a5:
c
a6:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn9629(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a8;a0:
B	E,m+0(FP)
A	V,84a;B	32(E),H;D-16(V),P;A	P,80(E);D	28(I),N;A(N)(H*1),N;J	N,N;S	a3;D	16(I),N;A(N)(H*1),N;D-4(N),R;A	R,R;D-8(N),X;A	X,X;A(X)(H*1),X;T$12,X;r	H,X;C(X),X;B	64(E),d;A(R)(H*1),I;j	d,X;AA	a7;B	56(E),H;y$4,X;B(H)(X*1),R;B	8(H)(X*1),G;B	Ty0(SB),H;j	R,H;S	a6
A	F,l1+12(FP)
A	P,80a;A	N,76a;B(G),H;A$2,F;W	M,M;n$-40;O	H;n$40
B	m+0(FP),H
K	40(H),$0;S	a5;B	32(H),G;J	E,E;S	a2;B	·_consts+560(SB),P;A(P)(G*1),P;J	P,P;Z	a1;B	H,E;B E,(f);O ·gcasmFwdFn11491(SB)
B	m+0(FP),F
K	40(F),$0;S	a5;Q	a4;a1:A	76a,P;T$16,P;A(P)(G*1),P;T$4,P;A(P)(G*1),P;A	80a,V;A	V,N;A	P,(G)(N*1);B	·_consts+568(SB),P;A(P)(G*1),I;B	H,E;W	F,F;A$8850072,M;A	V,H;B E,(f);A I,8a;B F,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	G,F;Q	a4;a2:
A	l1+12(FP),F
A	F,I;A	E,(G)(I*1);T$4,E;A(E)(G*1),E;T$8,F;J$64,E;A$262,E;A$6,I;v	I,E;A	E,(G)(F*1);B	H,F;Q	a4;a3:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;S	a5;a4:A	84a,E;A	E,80(F)
c
a5:
c
a6:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn9641(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),P;A	H,V;u	P,H;K	H,$65536;AF	a0;O Hp5(SB);Q	a8;a0:
B	E,m+0(FP)
A	V,84a;B	32(E),H;D-16(V),P;A	P,80(E);D	28(I),N;A(N)(H*1),N;J	N,N;S	a3;D	16(I),N;A(N)(H*1),N;D-4(N),R;A	R,R;D-8(N),X;A	X,X;A(X)(H*1),X;T$12,X;r	H,X;C(X),X;B	64(E),d;A(R)(H*1),I;j	d,X;AA	a7;B	56(E),H;y$4,X;B(H)(X*1),R;B	8(H)(X*1),G;B	Ty0(SB),H;j	R,H;S	a6
A	F,l1+12(FP)
A	P,80a;A	N,76a;B(G),H;A$1,F;W	M,M;n$-40;O	H;n$40
B	m+0(FP),H
K	40(H),$0;S	a5;B	32(H),G;J	E,E;S	a2;B	·_consts+560(SB),P;A(P)(G*1),P;J	P,P;Z	a1;B	H,E;B E,(f);O ·gcasmFwdFn11491(SB)
B	m+0(FP),F
K	40(F),$0;S	a5;Q	a4;a1:A	76a,P;T$16,P;A(P)(G*1),P;T$4,P;A(P)(G*1),P;A	80a,V;A	V,N;A	P,(G)(N*1);B	·_consts+568(SB),P;A(P)(G*1),I;B	H,E;W	F,F;A$8850072,M;A	V,H;B E,(f);A I,8a;B F,16a;A M,24a;A H,28a;O ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	G,F;Q	a4;a2:
A	l1+12(FP),F
A	F,I;A	E,(G)(I*1);T$4,E;A(E)(G*1),E;T$8,F;J$64,E;A$262,E;A$6,I;v	I,E;A	E,(G)(F*1);B	H,F;Q	a4;a3:B E,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;S	a5;a4:A	84a,E;A	E,80(F)
c
a5:
c
a6:B	R,E;B	H,I;B	Ty1(SB),F;O	Tsig(SB);a7:O	Tbnd(SB);a8:Q	a8

TEXT ·Fn9675(SB),$64-24
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
B	32(E),P;A	80(E),V;D-16(V),N;A	N,80(E);D	16(I),R;A(R)(P*1),I;D	20(I),R;A(R)(P*1),R;T$12,R;r	R,P;C(P),P;B	64(E),R;j	R,P;AA	a8;B	56(E),R;y$4,P;B(P)(R*1),X;B	8(P)(R*1),G;B	Ty6(SB),P;j	X,P;S	a7
B	E,m+0(FP)
A	F,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	V,44a;A	N,52a;A	I,48a;B(G),F;n$-16;O	F;n$16
B	m+0(FP),F
K	40(F),$0;S	a2;J	E,E;S	a0;B	F,H;Q	a4;a0:B	32(F),H
A	l1+12(FP),P
D	8(P),V;A$776,(H)(V*1);A	P,P;A	E,(H)(P*1);A	48a,P;D-8(P),V;A	V,V;A(V)(H*1),V
A	l2+16(FP),N
D(V)(N*8),V;D	24(V),V;A	V,V;A(V)(H*1),V;J	V,V;Z	a1;A	44a,P;D-8(P),N;A$0,(H)(N*1);D-4(E),N;A	N,N;B	64(F),R;C	V,V;A(N)(H*1),I;j	R,V;AA	a6;B	56(F),H;y$4,V;B(V)(H*1),E;B	8(V)(H*1),G;B	Ty0(SB),H;j	E,H;S	a5;B(G),H;B	F,E
A	l3+20(FP),F
A	52a,M;n$-16;O	H;n$16
B	m+0(FP),H
K	40(H),$0;S	a2;K	E,$-1;S	a4;B	H,E;A	52a,I;B E,(f);A I,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;S	a2;B	F,H;Q	a4;a1:D	16(P),G;A(G)(H*1),G;T$4,G;A(G)(H*1),I;B	·_consts+72(SB),G;B	·_consts+576(SB),M;T	N,M;U(H)(M*1),M;T(H)(G*1),M;A	M,G;A(G)(H*1),G;T$20,I;T$20,G;B	F,E;A	G,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn12053(SB)
B	m+0(FP),G
K	40(G),$0;Z	a3;a2:
c
a3:B	G,H;a4:A	44a,E;A	E,80(H)
c
a5:B	H,I;B	Ty1(SB),F;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	X,E;B	P,I;B	Ty1(SB),F;O	Tsig(SB);a8:O	Tbnd(SB);AE	E,E

TEXT ·Fn9678(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;D	8(F),H;U(G)(H*1),H;K	H,$1;S	a0;W	F,F;A	F,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn9808(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),H;Q	a1;a0:A	F,H;A(H)(G*1),F;D	20(F),H;D	16(F),P;A(P)(G*1),G;D(F)(G*1),M;D	20(M),M;A	H,F;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn9808(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;B	32(G),H;a1:J	E,E;Z	a7;K	E,$1;Z	a4;K	E,$12;Z	a3;B	·_consts+560(SB),P;A(H)(P*1),P;J	P,P;Z	a2;B	G,E;B E,(f);O ·gcasmFwdFn11491(SB)
B	m+0(FP),F
K	40(F),$0;S	a5;Q	a6;a2:B	·_consts+568(SB),P;A(H)(P*1),I;B	G,E;A$8701541,F;W	M,M;B E,(f);A I,8a;A F,12a;B M,16a;O ·Fn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;Q	a6;a3:B	·_consts+584(SB),P;A(H)(P*1),I;B	G,E;A$8455531,F;W	M,M;B E,(f);A I,8a;A F,12a;B M,16a;O ·Fn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a5;Q	a6;a4:B	·_consts+584(SB),P;A(H)(P*1),I;B	G,E;A$9057240,F;W	M,M;B E,(f);A I,8a;A F,12a;B M,16a;O ·Fn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;Z	a6;a5:W	E,E
A E,r0+16(FP)
c
a6:A$-1,E;a7:
A E,r0+16(FP)
c

TEXT ·Fn968(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),M;A	M,56a;D-16(M),H;A	H,80(E);D-1(M),P;A	P,60a;t$0,(G)(P*1);D	28(I),P;A(G)(P*1),I;A	H,P;D-1(M),V;A	V,(G)(P*1);A$9136266,F;A	H,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	a2;K	E,$-1;Z	a3;B	G,E;B E,(f);O ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;S	a2;B	32(F),G
A	l1+12(FP),I
D	8(I),H;A$775,(G)(H*1);A	I,H;A	E,(G)(H*1);A	60a,H;U(H)(G*1),G;J	G,G;S	a1;B	F,E;A$50,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	32(E),G;A	60a,H;U(H)(G*1),G;J	G,G;Z	a0;B	E,F
A	l1+12(FP),I
Q	a1;a0:
A	l1+12(FP),I
A$60,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),E
K	40(E),$0;S	a2;B	E,F
A	l1+12(FP),I
a1:B	F,E;A$70,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),E
K	40(E),$0;S	a2
A	l1+12(FP),I
A$80,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),E
K	40(E),$0;S	a2
A	l1+12(FP),I
A$85,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),E
K	40(E),$0;S	a2
A	l1+12(FP),I
A$90,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),E
K	40(E),$0;S	a2
A	l1+12(FP),I
A$100,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),E
K	40(E),$0;S	a2
A	l1+12(FP),I
A$110,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),E
K	40(E),$0;S	a2
A	l1+12(FP),I
A$120,F;B E,(f);A I,8a;B F,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),G
K	40(G),$0;Z	a3;a2:
c
a3:A	56a,E;A	E,80(G)
c

TEXT ·Fn9786(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
AJ	AL,(E);K	M,F;AA	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	32(E),G;Q	a2;a0:A	M,E
A E,r0+24(FP)
c
a1:A	P,F;a2:A	F,P;U(G)(P*1),P;D-33(P),V;K	V,$28;AU	a4;K	V,$13;AS	a3;K	P,$47;Z	a5;D-48(P),G;K	G,$11;AA	a8;K	P,$61;Z	a8;Q	ac;a3:K	P,$33;Z	a8;K	V,$3;AF	a8;Q	ac;a4:K	V,$57;AU	a7;K	P,$63;S	a6;a5:D	1(F),P;Q	a9;a6:K	V,$31;AF	a8;Q	ac;a7:K	P,$95;Z	a8;D-97(P),G;K	G,$25;AA	a8;K	P,$126;S	ac;a8:B E,(f);A I,8a;A F,12a;A M,16a;A H,20a;O ·gcasmFwdFn9785(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;S	ab;J	E,E;Z	aa;B	32(G),V
A	l0+8(FP),I
A	l3+20(FP),H
A	l2+16(FP),M
A	E,P;B	V,G
B	m+0(FP),E
a9:K	M,P;AN	a1;Q	a0;aa:W	E,E
A E,r0+24(FP)
c
ab:W	E,E
A E,r0+24(FP)
c
ac:A	F,M;Q	a0

TEXT ·Fn9823(SB),$56-36
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),V
AJ	AL,(E);J	F,F;Z	a8
B	E,m+0(FP)
A	F,l1+12(FP)
D	20(F),I;A	I,44a;A$8497425,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;S	a0
B	m+0(FP),F
B	32(F),F;A$1,E;Q	a6;a0:
B	m+0(FP),E
A	44a,I;A$8578816,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;J	E,E;S	a1;A$2,E;B	H,F;Q	a6;a1:A	44a,I;A	I,M;U(M)(H*1),M;J	M,M;S	a2;A$3,E;B	H,F;Q	a6;a2:K	M,$110;Z	a3;K	M,$49;S	a4
A	l1+12(FP),M
T$21,M;U(H)(M*1),M;J	M,M;S	a4;A$2,E;B	H,F;Q	a6;a3:
A	l1+12(FP),M
D	21(M),P;U(H)(P*1),P;K	P,$111;S	a4;T$22,M;U(M)(H*1),M;J	M,M;S	a4;A$3,E;B	H,F;Q	a6;a4:B	G,E;A$8667964,F;B E,(f);A I,8a;A F,12a;O ·gcasmFwdFn37990(SB);C 16a,E;J	E,E;Z	a5;W	E,E;Q	a7;a5:
B	m+0(FP),G
B	32(G),F;A$4,E;a6:r	·_consts+592(SB),F;A	E,(F);A$1,E;a7:J	E,E;A$-1,E;A$0,F;v	F,E
A E,r0+32(FP)
c
a8:A$-1,E
A E,r0+32(FP)
c

TEXT ·Fn983(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),M
B	32(E),G;A	80(E),H;A	H,52a;D-16(H),P;A	P,80(E);B	·_consts+72(SB),V;A(V)(G*1),V;T$92,V;A(V)(G*1),V;K	F,V;Z	a1;D	16(F),N;A(N)(G*1),N;D	16(V),R;A(G)(R*1),R;K	R,N;S	a4;J	N,N;Z	a0;D	20(F),R;T$20,V;A	N,X;Q	a8;a0:W	V,V;Q	a6;a1:D	16(I),V;A(V)(G*1),V;T$4,V;A(V)(G*1),V;T$-12,H;A	F,(G)(H*1);A	P,H;A	V,(G)(H*1);W	I,I;A$9199481,F;A	P,M;B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;a2:A	52a,E;A	E,80(G)
c
a3:
c
a4:K	N,$5;S	a5;D	20(F),V;A(V)(G*1),V;D	24(F),N;A	N,N;U(N)(G*1),N;W$1818321779,V;W$101,N;AY	N,V;J	V,V;Z	a1;a5:B E,(f);A I,8a;A F,12a;A M,16a;O ·gcasmFwdFn13569(SB)
B	m+0(FP),G
K	40(G),$0;S	a3;Q	a2;a6:J	V,V;Z	a1;Q	a4;a7:AC	N;w	R;w	V;a8:A	R,d;U(d)(G*1),d;A	V,g;U(g)(G*1),g;K	g,d;S	a9;K	N,$1;S	a7;A	X,N;W	V,V;Q	a6;a9:u	g,d;A	X,N;A	d,V;Q	a6

TEXT ·Fn9925(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),H;A	96(E),M;A	H,P;u	M,H;K	H,$65536;AT	a0;B	32(E),H;D-32(P),M;A	M,80(E);D	12(I),M;A(M)(H*1),P;J	P,P;Z	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	M,44a;Q	a4;a0:O Hp5(SB);a1:AE	E,E;Q	a1;a2:T$32,80(E)
c
a3:
A	l0+8(FP),I
A	G,M;B	F,H
A	l1+12(FP),F
a4:D	4(I),P;A(P)(H*1),P;J	P,P;Z	a2;D	8(P),V;A	I,N;A(H)(N*1),R;A(H)(V*1),V;K	R,P;S	a5;A	V,(H)(N*1);W	N,N;Q	a6;a5:D	4(P),N;A(N)(H*1),N;D	8(N),R;A	V,(H)(R*1);a6:D	8(I),R;J	V,V;v	V,I;D	4(I),V;A	N,(H)(V*1);A(H)(R*1),V;J	V,V;Z	a7;A	P,N;B	64(E),R;C	V,V;A(H)(N*1),H;j	R,V;AA	aa;B	56(E),N;y$4,V;B(N)(V*1),R;B	8(N)(V*1),G;B	Ty9(SB),I;j	R,I;S	a9;A	P,40a;B(G),M;A	F,I;A	H,F;n$-16;O	M;n$16
B	m+0(FP),E
K	40(E),$0;S	a8;A	40a,P;a7:A	P,I;B E,(f);A I,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	44a,G;A(G)(F*1),H;D-1(H),M;A	M,(F)(G*1);K	H,$1;S	a3;Q	a2;a8:
c
a9:B	R,E;B	Ty1(SB),F;O	Tsig(SB);aa:O	Tbnd(SB);AE	E,E

DATA ·gcf64_c3dfffffffffffff+0(SB)/8,$0xc3dfffffffffffff
GLOBL ·gcf64_c3dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_43dfffffffffffff+0(SB)/8,$0x43dfffffffffffff
GLOBL ·gcf64_43dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_406fe00000000000+0(SB)/8,$0x406fe00000000000
GLOBL ·gcf64_406fe00000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ee4f8b588e368f1+0(SB)/8,$0x3ee4f8b588e368f1
GLOBL ·gcf64_3ee4f8b588e368f1(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41f0000000000000+0(SB)/8,$0x41f0000000000000
GLOBL ·gcf64_41f0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_40efffe000000000+0(SB)/8,$0x40efffe000000000
GLOBL ·gcf64_40efffe000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4010000000000000+0(SB)/8,$0x4010000000000000
GLOBL ·gcf64_4010000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fa999999999999a+0(SB)/8,$0x3fa999999999999a
GLOBL ·gcf64_3fa999999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_fff0000000000000+0(SB)/8,$0xfff0000000000000
GLOBL ·gcf64_fff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_beb0c6f7a0b5ed8d+0(SB)/8,$0xbeb0c6f7a0b5ed8d
GLOBL ·gcf64_beb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb999999999999a+0(SB)/8,$0x3fb999999999999a
GLOBL ·gcf64_3fb999999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3dea39ef35793c76+0(SB)/8,$0x3dea39ef35793c76
GLOBL ·gcf64_3dea39ef35793c76(SB),RODATA|NOPTR,$8
DATA ·gcf64_4000000000000000+0(SB)/8,$0x4000000000000000
GLOBL ·gcf64_4000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe62e42fee00000+0(SB)/8,$0x3fe62e42fee00000
GLOBL ·gcf64_3fe62e42fee00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc39a09d078c69f+0(SB)/8,$0x3fc39a09d078c69f
GLOBL ·gcf64_3fc39a09d078c69f(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fcc71c51d8e78af+0(SB)/8,$0x3fcc71c51d8e78af
GLOBL ·gcf64_3fcc71c51d8e78af(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fd999999997fa04+0(SB)/8,$0x3fd999999997fa04
GLOBL ·gcf64_3fd999999997fa04(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc2f112df3e5244+0(SB)/8,$0x3fc2f112df3e5244
GLOBL ·gcf64_3fc2f112df3e5244(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc7466496cb03de+0(SB)/8,$0x3fc7466496cb03de
GLOBL ·gcf64_3fc7466496cb03de(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fd2492494229359+0(SB)/8,$0x3fd2492494229359
GLOBL ·gcf64_3fd2492494229359(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe5555555555593+0(SB)/8,$0x3fe5555555555593
GLOBL ·gcf64_3fe5555555555593(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe62e42fefa39ef+0(SB)/8,$0x3fe62e42fefa39ef
GLOBL ·gcf64_3fe62e42fefa39ef(SB),RODATA|NOPTR,$8
DATA ·gcf64_43f0000000000000+0(SB)/8,$0x43f0000000000000
GLOBL ·gcf64_43f0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4330000000000000+0(SB)/8,$0x4330000000000000
GLOBL ·gcf64_4330000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c330000000000000+0(SB)/8,$0xc330000000000000
GLOBL ·gcf64_c330000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfe0000000000000+0(SB)/8,$0xbfe0000000000000
GLOBL ·gcf64_bfe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7fe0000000000000+0(SB)/8,$0x7fe0000000000000
GLOBL ·gcf64_7fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_0360000000000000+0(SB)/8,$0x0360000000000000
GLOBL ·gcf64_0360000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ca0000000000000+0(SB)/8,$0x3ca0000000000000
GLOBL ·gcf64_3ca0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn15288_jtpc(SB),NOSPLIT,$0-8
AW ·Fn15288(SB),E
B E,ret+0(FP)
c
TEXT ·Fn18779_jtpc(SB),NOSPLIT,$0-8
AW ·Fn18779(SB),E
B E,ret+0(FP)
c
