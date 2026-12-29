//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp3 ·gcasmH3
#define Hp347 ·gcasmH347
#define Hp35 ·gcasmH35
#define Hp400 ·gcasmH400
#define Hp5 ·gcasmH5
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
#define Ty13 ·gcasmType13
#define Ty14 ·gcasmType14
#define Ty15 ·gcasmType15
#define Ty16 ·gcasmType16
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
#define C MOVLQSX
#define D NO_LOCAL_POINTERS
#define a (SP)
#define E AX
#define F CX
#define G DX
#define H LEAL
#define I BX
#define J SI
#define K CMPL
#define L CALL
#define M TESTL
#define N DI
#define O RET
#define P ADDL
#define Q XORL
#define R MOVBLZX
#define S R8
#define T JNE
#define U JMP
#define V JEQ
#define W R10
#define X R11
#define Y R9
#define Z SP
#define c TESTB
#define d ADDQ
#define f CMPQ
#define g R12
#define j R13
#define k SUBL
#define l XCHGL
#define n MOVB
#define q MOVSD
#define r R15
#define s SHLQ
#define t BYTE
#define u ANDL
#define v CMOVLNE
#define w JLS
#define y JGE
#define z MOVWLZX
#define AA INCL
#define AB JHI
#define AC SHLL
#define AD MOVBQSX
#define AE UCOMISD
#define AF SETNE
#define AG SHRL
#define AH CMOVLGT
#define AI DECL
#define AJ JCS
#define AK JCC
#define AM SARL
#define AN IMULL
#define AO CMOVLLT
#define AP LONG
#define AQ LEAQ
#define AR ORL
#define AS ROLL
#define AT JGT
#define AU SETEQ
#define AV XORPS
#define AW MOVW
#define AY JLE
#define AZ SHRQ
#define Aa CMOVLEQ
#define Ac ADJSP
#define Ad BTL
#define Af CMOVLHI
#define Ag NEGL
#define Ah IMUL3L
#define Aj MOVUPS
#define Ak IMULQ
#define Al TESTQ
#define Am JLT
#define An MOVWQSX
#define Aq SETGT
#define Ar CVTSQ2SD
#define As CMOVLLE
#define At CMOVLCC
#define Au CMOVLCS
#define Av DIVSD
#define Aw ADDSD
#define Ay CVTSL2SD
#define Az CVTTSD2SL
#define BA IMUL3Q
#define BB SETCS
#define BC CMOVLLS
#define BD SARQ
#define BE SUBQ
#define BF SETHI
#define BG SETGE
#define BH CMOVLGE
#define BI POPCNTL
TEXT ·Fn10013(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A$16,(G)(J*1);H	32(I),J;A(J)(G*1),J;H	4(I),N;A	J,(G)(N*1);H	8(I),J;A	J,60a;A(J)(G*1),I;M	I,I;V	a0;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l1+12(FP),F
a0:A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	E,48a;H	1(E),I;A	I,56a
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;M	E,E;V	a1;A	48a,J;K	J,$-1;V	a1;A	E,52a;B	G,64a;A	E,I;A	56a,N;B	F,E
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	52a,E;B	64a,G;a1:A	60a,F;A	E,(G)(F*1)
O

TEXT ·Fn10021(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A(G)(F*1),G;M	G,G;V	a0;A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn9893(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),I
a0:H	12(I),G;A(G)(F*1),G;A	G,36a;P$4,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
A	l0+8(FP),F
A	F,F
B	m+0(FP),E
d	32(E),F;A(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O
a1:
O

TEXT ·Fn10029(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,J;A(J)(G*1),J;H	12(J),S;A(S)(G*1),S;A	S,Y;A(Y)(G*1),N;M	N,N;V	a0;B	G,56a;A	J,52a;H	4(S),J;A(J)(G*1),I;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB)
B	m+0(FP),E
B	56a,G;A	52a,J;a0:H	16(J),F;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn9892(SB)
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:
O

TEXT ·Fn10031(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);B E,(Z);L ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),G
A	l1+12(FP),J
H	8(J),S;A$775,(G)(S*1);A	J,S;A	E,(G)(S*1);B	·_consts+672(SB),S;A(G)(S*1),I;M	I,I;V	a1;B	F,E;A	J,F;A$7691,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9890(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn10039(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,J;B	·_consts+680(SB),N;R(N)(G*1),N;A(G)(J*1),S;M	N,N;T	a1
B	E,m+0(FP)
H	24(S),J;R(J)(G*1),G;A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9916(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A E,r0+16(FP)
O
a1:H	28(S),F;A	F,(G)(J*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn10044(SB),$48-8
D
B m+0(FP),E
B	32(E),F;B	·_consts+688(SB),G;R(F)(G*1),G;K	G,$1;T	a0
B	E,m+0(FP)
B	·_consts+696(SB),G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),F
B	32(F),F;a0:B	·_consts+704(SB),E;B$0,(F)(E*1);B	·_consts+688(SB),E;n$0,(F)(E*1)
O

TEXT ·Fn10047(SB),$24-8
D
B m+0(FP),E
B	32(E),F;B	·_consts+712(SB),G;R(G)(F*1),G;Ad$2,G;AK	a0;B	·_consts+720(SB),G;A(F)(G*1),G;K	G,$2;T	a0;B	·_consts+688(SB),G;R(G)(F*1),F;Ad$0,F;AJ	a0
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn10045(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn10061(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;B	·_consts+712(SB),G;R(E)(G*1),G;Ad$2,G;AK	a0;B	·_consts+728(SB),G;n$1,(E)(G*1);B	·_consts+736(SB),G;A$1,(E)(G*1);A$3,G;U	a1;a0:A$2,G;a1:P$8,F;A	G,(E)(F*1)
O

TEXT ·Fn10092(SB),$128-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	F,F;d	32(E),F;A(F),F;A	F,76a;A$24,I;B E,(Z);A I,8a;L ·gcasmFwdFn38022(SB);C 16a,E;A	E,96a
B	m+0(FP),F
B	32(F),G;H	4(E),J;B$0,(G)(J*1);A	E,J;A$8479533,(G)(J*1);H	12(E),J;B$0,(G)(J*1);H	20(E),J;A$0,(G)(J*1);A	76a,J;H	4(J),N;P$8,J;A	80(F),S;A	S,60a;H-16(S),Y;H-4(S),W;A	W,108a;A(N)(G*1),N;A(J)(G*1),I;A	I,92a;A	Y,80(F);A$0,(G)(W*1);R	Popcnt(SB),J;M	J,J;V	a0;Q	J,J;BI	N,J;U	a1;a0:B	G,112a;A	N,72a;A	N,E;A E,(Z);L ·gcasmBitsOnesCount32(SB);B 8a,E
B	m+0(FP),F
B	112a,G;A	92a,I;A	72a,N;A	60a,S;A	108a,W;B	E,J;A	96a,E;a1:K	J,$1;T	a6;BTSQ$32,N;BSFQ	N,J;K	J,$1;AY	a3;H-2(J),N;K	N,$1;w	a2;K	J,$4;T	a6;B	·_consts+744(SB),J;A(J)(G*1),G;A	G,100a;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	60a,J;P$-4,J;A	100a,I;A	92a,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn9889(SB);C 24a,E
B	m+0(FP),E
B	32(E),G;A	96a,E
B	m+0(FP),F
A	60a,S;A	108a,W;U	a6;a2:B	·_consts+752(SB),J;A(J)(G*1),G;A	G,104a;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	60a,J;P$-4,J;A	104a,I;A	92a,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn9889(SB);C 24a,E
B	m+0(FP),E
B	32(E),G;A	96a,E
B	m+0(FP),F
A	60a,S;A	108a,W;U	a6;a3:B	F,E;B E,(Z);L ·gcasmFwdFn9867(SB);C 8a,E;A	E,84a;A$9582906,I;A	92a,F;A	E,N;A$-1,J
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn9870(SB)
B	m+0(FP),E
B	32(E),F;B	·_consts+760(SB),G;A(F)(G*1),G;A(G)(F*1),G;M	G,G;V	a4;A	G,68a;A	84a,G;P$4,G;A(G)(F*1),G;A	G,64a;P$4,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn37968(SB);C 16a,E;A	E,56a
B	m+0(FP),F
B	32(F),G;A	68a,J;U	aa;a4:Q	G,G;a5:A	108a,J;A	G,(F)(J*1);A	84a,I;B E,(Z);A I,8a;L ·gcasmFwdFn9868(SB)
B	m+0(FP),E
B	32(E),G;A	96a,E
B	m+0(FP),F
A	60a,S;A	108a,W;a6:A(G)(W*1),G;A	S,80(F);A	E,I;B	F,E;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn10076(SB)
B	m+0(FP),G
K	40(G),$0;T	a7;B	32(G),E
A	l0+8(FP),F
P$12,F;U	a9;a7:
O
a8:H	16(G),F;a9:A	F,F;A(F)(E*1),G;M	G,G;T	a8;A	96a,G;A	G,(E)(F*1)
O
aa:A	J,S;A(S)(G*1),S;H	32(S),Y;A(G)(Y*1),Y;K	Y,E;T	ab;A	J,80a;A	S,88a;H	28(S),J;A(J)(G*1),I;A	64a,J;A	J,J;A(J)(G*1),J;H	16(I),S;A(S)(G*1),N;P$20,I;B	F,E;A	J,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),J;M	E,E;V	ac;A	56a,E;B	G,F;A	88a,S;B	J,G;A	80a,J;ab:P$8,J;A(G)(J*1),J;M	J,J;T	aa;B	F,E;B	G,F;A	S,G;U	a5;ac:B	G,E;A	88a,G;B	J,F;U	a5

TEXT ·Fn10172(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),F;A	F,40a;H-64(F),J;A	J,44a;H-56(F),J;H-80(F),N;A	N,80(E);B	·_consts+768(SB),S;R(G)(S*1),S;A	J,J;n	R8B,(G)(J*1);B	·_consts+776(SB),J;z(G)(J*1),J;H-55(F),S;AW	J,(G)(S*1);B	·_consts+784(SB),J;B(J)(G*1),J;H-52(F),S;A	S,52a;B	J,(G)(S*1);B	·_consts+792(SB),J;A(G)(J*1),J;H-44(F),S;A	J,(G)(S*1);B	·_consts+800(SB),J;B(J)(G*1),J;H-40(F),S;B	J,(G)(S*1);H-72(F),J;A	J,48a;B$0,(G)(J*1);A	N,J;B	J,56a;B$0,(G)(J*1);A$26781864,I;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37733(SB);C 16a,E
B	m+0(FP),G
B	32(G),J;A	48a,N;d	J,N;C(N),N;B	56a,S;B(S)(J*1),S;B	·_consts+808(SB),Y;B(Y)(J*1),Y;A	40a,W;H-24(W),X;B	Y,(J)(X*1);B	·_consts+816(SB),Y;B(Y)(J*1),Y;H-16(W),X;B	Y,(J)(X*1);B	·_consts+824(SB),Y;B(Y)(J*1),Y;H-8(W),X;B	Y,(J)(X*1);B	·_consts+832(SB),Y;H-32(W),X;BA$1000000000,S,S;d	S,N;BE(J)(Y*1),N;B	N,(J)(X*1);A	44a,N;A	N,80(G)
A	l1+12(FP),N
H	8(N),S;A$4,(J)(S*1);A	52a,S;A(J)(S*1),S;A	N,N;B	S,(J)(N*1);A	W,80(G)
O

TEXT ·Fn10173(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),F;A	F,44a;H-64(F),J;A	J,48a;H-56(F),J;H-80(F),N;A	N,80(E);B	·_consts+768(SB),S;R(G)(S*1),S;A	J,J;n	R8B,(G)(J*1);B	·_consts+776(SB),J;z(G)(J*1),J;H-55(F),S;AW	J,(G)(S*1);B	·_consts+784(SB),J;B(J)(G*1),J;H-52(F),S;B	J,(G)(S*1);B	·_consts+792(SB),J;A(G)(J*1),J;H-44(F),S;A	J,(G)(S*1);B	·_consts+800(SB),J;B(J)(G*1),J;H-40(F),S;B	J,(G)(S*1);H-72(F),J;A	J,52a;B$0,(G)(J*1);A	N,J;B	J,56a;B$0,(G)(J*1);A$26781864,I;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37733(SB);C 16a,E
B	m+0(FP),G
B	32(G),J;A	52a,N;d	J,N;C(N),N;B	56a,S;B(S)(J*1),S;B	·_consts+808(SB),Y;B(Y)(J*1),Y;A	44a,W;H-24(W),X;B	Y,(J)(X*1);B	·_consts+816(SB),Y;B(Y)(J*1),Y;H-16(W),X;B	Y,(J)(X*1);B	·_consts+824(SB),Y;B(Y)(J*1),Y;H-8(W),X;B	Y,(J)(X*1);B	·_consts+832(SB),Y;H-32(W),X;BA$1000000000,S,S;d	S,N;BE(J)(Y*1),N;B	N,(J)(X*1);A	48a,N;A	N,80(G)
A	l1+12(FP),N
H	8(N),S;A$4,(J)(S*1);H-48(W),S;A(J)(S*1),S;A	N,N;B	S,(J)(N*1);A	W,80(G)
O

TEXT ·Fn10184(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);A$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn38022(SB);C 16a,E;A	E,60a
B	m+0(FP),E
A	l0+8(FP),I
A	l1+12(FP),F
A	l2+16(FP),N
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn10209(SB);C 24a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G;A	60a,I;A	I,J;A	E,(G)(J*1);M	E,E;T	a0;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);Q	I,I;a0:A	I,E
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn10196(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;B	G,40a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn9883(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F;B	40a,G;A(G)(F*1),G;A	G,36a;H	8(G),J;A$0,(F)(J*1);A	G,J;B$0,(F)(J*1);P$12,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;B	40a,G;A$0,(F)(G*1)
A	l0+8(FP),I
H	8(I),G;A(G)(F*1),F;M	F,F;V	a2;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn9893(SB)
B	m+0(FP),E
K	40(E),$0;V	a1;a0:
O
a1:
A	l0+8(FP),I
a2:B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O

TEXT ·Fn10217(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,J;A(J)(G*1),J;P$16,J;A(J)(G*1),J;H-1(J),N;K	N,$11;AB	a0;B	·_consts+840(SB),N;H(N)(J*4),J;H-4(J),J;A	J,J;A(J)(G*1),G;U	a1;a0:A$9844351,G;a1:
B	E,m+0(FP)
A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn10215(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;Q	E,E
A E,r0+16(FP)
O
a2:
A E,r0+16(FP)
O

TEXT ·Fn10287(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;H	8(F),S;B(S)(G*1),Y;Al	Y,Y;T	a0;A	S,68a;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),G;A	68a,F;B(F)(G*1),Y
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
a0:B	·_consts+848(SB),S;A(S)(G*1),S;B	·_consts+856(SB),W;A(W)(G*1),W;AR	Y,W;H(S)(W*4),W;A	W,W;A(W)(G*1),W;K	W,$-1;V	a1;H(S)(W*1),X;H	24(X),X;A	X,X;A(X)(G*1),X;P	S,W;K	F,X;V	a6;A	S,60a;B	Y,72a;U	a7;a1:Q	S,S;a2:M	S,S;V	a4;M	J,J;V	a3;H	8(J),F;A$0,(G)(F*1);A	J,F;B$0,(G)(F*1);a3:Q	E,E
A E,r0+24(FP)
O
a4:B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn13568(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a5
A E,r0+24(FP)
O
a5:Q	E,E
A E,r0+24(FP)
O
a6:A	W,S;U	a2;a7:H	16(W),g;B(G)(g*1),g;f	g,Y;T	a8;M	X,X;V	a8;H	16(X),g;A(G)(g*1),g;H	16(F),j;A(G)(j*1),j;K	j,g;T	a8;A	W,64a;H	20(X),I;P$20,F;A	g,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),J;M	E,E;V	aa;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),N
A	60a,S;B	72a,Y;A	64a,W;B	J,G
A	l3+20(FP),J
a8:P$12,W;A(W)(G*1),W;K	W,$-1;V	a9;H(W)(S*1),X;H	24(X),X;A	X,X;A(G)(X*1),X;P	S,W;K	F,X;T	a7;U	a6;a9:Q	S,S;U	a2;aa:B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l2+16(FP),N
B	J,G;A	64a,W
A	l3+20(FP),J
U	a6

TEXT ·Fn10291(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8678770,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn10327(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H-8(I),G;A	G,G;A(F)(G*1),F;M	F,F;V	a0
A	I,l0+8(FP)
B	G,32a;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn16088(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),I
H-4(I),G;A	G,G;A$0,(F)(G*1);B	32a,G;A$0,(F)(G*1);a0:B E,(Z);A I,8a;L ·gcasmFwdFn13601(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a1:
O

TEXT ·Fn10328(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8658477,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn1034(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A(F),F;A	F,G;AG$8,F;u$983055,F;u$983055,G;P	G,G;H(G)(G*4),G;P	G,F;R	CL,G;Ah$100,G,G;AG$16,F;H(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn10390(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;H	32(I),S;A(S)(G*1),S;P$12,J;A(J)(G*1),J;P$100,J;A(J)(G*1),J;P$68,J;A(J)(G*1),J;P$8,J;A(G)(J*1),J;K	J,S;V	a0
A	F,l1+12(FP)
A	N,l2+16(FP)
H	4(N),J;A(G)(J*1),J;A(J)(G*1),F;A$1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn15415(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A	l1+12(FP),F
A	l2+16(FP),N
A	E,I;B	G,E;a0:B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1735(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
O
a1:
O

TEXT ·Fn10449(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,S;A(S)(G*1),S;M	S,S;T	a0;Q	E,E;U	a6;a0:A	S,S;A(S)(G*1),J;M	J,J;T	a1;Q	E,E;U	a6;a1:
A	F,l1+12(FP)
A	80(E),S;H-16(S),Y;A	Y,80(E);H	36(J),Y;A(Y)(G*1),Y;M	Y,Y;T	a2;H	32(J),W;A(W)(G*1),Y;a2:
B	E,m+0(FP)
A	S,60a;H-4(S),F;P$8,J;A	Y,I;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37517(SB);C 24a,E
A	l1+12(FP),G
M	G,G;T	a3
B	m+0(FP),F
A	60a,J;U	a5;a3:M	E,E;T	a4
B	m+0(FP),F
A	60a,J;U	a5;a4:
B	m+0(FP),F
B	32(F),I;A	60a,J;H-4(J),N;A(N)(I*1),N;A	G,G;A	N,(I)(G*1);a5:A	J,80(F);a6:
A E,r0+16(FP)
O

TEXT ·Fn1045(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),I;M	I,I;V	a2;H	12(I),J;A(J)(F*1),N;H-1(N),S;A	S,(F)(J*1);K	N,$1;T	a0
B	E,m+0(FP)
B	G,32a;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;B	32a,G;a0:A$0,(F)(G*1);U	a2;a1:
O
a2:
O

TEXT ·Fn10552(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A$1,E;A$23656528,G;U	a1;a0:A	J,E;a1:K	I,E;V	a2;P$28,G;A	G,J;A(F)(J*1),J;M	J,J;T	a0;Q	G,G;a2:A	G,E
A E,r0+16(FP)
O

TEXT ·Fn10577(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	513(I),G;A$0,(F)(G*1);A	I,G;n$0,(F)(G*1);H	520(I),G;A$0,(F)(G*1);H	517(I),G;AW$0,(F)(G*1);P$524,I;B E,(Z);A I,8a;L ·gcasmFwdFn13518(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O

TEXT ·Fn10583(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	844(I),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn10589(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	860(I),N;A(J)(N*1),N;P$40,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn10594(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	860(I),N;A(J)(N*1),N;P$24,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn10595(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	860(I),N;A(J)(N*1),N;P$12,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn10598(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	860(I),N;A(J)(N*1),N;P$4,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn10606(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	860(I),N;A(J)(N*1),N;P$16,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn10616(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	860(I),N;A(J)(N*1),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn10645(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$840,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn10666(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	16(I),F;B(F)(E*1),F;B	·_consts+864(SB),G;B	F,(E)(G*1);H	8(I),F;B(F)(E*1),F;B	·_consts+872(SB),G;B	F,(E)(G*1);A	I,F;B(F)(E*1),F;B	·_consts+880(SB),G;B	F,(E)(G*1)
O

TEXT ·Fn10674(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	16(I),F;A(E)(F*1),F;B	·_consts+888(SB),G;A	F,(E)(G*1);H	8(I),F;B(F)(E*1),F;B	·_consts+896(SB),G;B	F,(E)(G*1);A	I,F;B(F)(E*1),F;B	·_consts+904(SB),G;B	F,(E)(G*1)
O

TEXT ·Fn10676(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	16(I),F;B(F)(E*1),F;B	·_consts+912(SB),G;B	F,(E)(G*1);H	8(I),F;B(F)(E*1),F;B	·_consts+920(SB),G;B	F,(E)(G*1);A	I,F;B(F)(E*1),F;B	·_consts+928(SB),G;B	F,(E)(G*1)
O

TEXT ·Fn10699(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,60a;H-16(G),S;H-4(G),Y;d	32(E),Y;A	S,80(E);A	F,(Y);H-4(G),F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn15024(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G);M	E,E;AF	CL;R	CL,E
A E,r0+24(FP)
O

TEXT ·Fn10766(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A(F)(G*1),J;H	12(I),N;A(F)(N*1),N;K	N,J;w	a0;H	1(J),N;A	N,(F)(G*1);A	I,G;Ah$112,J,I;P(F)(G*1),I;U	a1;a0:Q	I,I;a1:A	I,E
A E,r0+16(FP)
O

TEXT ·Fn10875(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;P$20,F;U	a1;a0:A	I,F;a1:H	1(F),I;A	F,J;d	G,J;AD(J),J;R	SIB,N;K	N,$32;T	a2;A	I,F;U	a1;a2:H-14(J),S;K	S,$-6;AB	a0;K	N,$43;T	a3;A$1,E;U	a4;a3:K	N,$45;T	a5;Q	E,E;a4:A	I,N;d	G,N;AD(N),J;U	a6;a5:A	F,I;A$1,E;a6:H-48(J),F;K	F,$9;AB	a7;AA	I;Q	J,J;U	ac;a7:Q	F,F;a8:B	F,I;NEGQ	F;M	E,E;CMOVQNE	F,I;f	I,$4096;Am	a9;B	·_consts+936(SB),F;B	I,(G)(F*1);Q	E,E;U	aa;a9:A$-1,E;aa:
A E,r0+32(FP)
O
ab:AA	I;A	N,F;ac:d	J,J;AQ(J)(J*4),J;A	I,N;d	G,N;AD(N),N;P$-48,N;A	F,F;BE	F,J;K	N,$10;AJ	ab;B	J,F;U	a8

TEXT ·Fn1091(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8466440,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn10926(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;M	F,F;T	a0;Q	F,F;U	a7;a0:
A	F,l1+12(FP)
H	16(F),S;A	S,60a;A(S)(G*1),G;K	G,$4;T	a1;H	20(F),I;A$4,F;A$8879606,N;A	F,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),G
B	32(G),S;M	E,E;V	a6;A	60a,Y;A(Y)(S*1),S;B	G,E
A	l1+12(FP),F
A	l3+20(FP),J
A	l2+16(FP),N
A	S,G;A	Y,S;a1:K	G,$3;T	a2;H	20(F),I;A$3,F;A$8578816,N;A	F,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),G
B	32(G),S;M	E,E;V	a5;A	60a,Y;A(Y)(S*1),S;B	G,E
A	l1+12(FP),F
A	l3+20(FP),J
A	l2+16(FP),N
A	S,G;a2:K	G,$2;T	a3;H	20(F),I;A$2,F;A$8746113,N;A	F,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn13678(SB);C 24a,E;M	E,E;V	a4
B	m+0(FP),E
A	l1+12(FP),F
a3:H	20(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;M	E,E;AF	SIB;R	SIB,J;B	F,E
A	l2+16(FP),N
A	J,F
A	l3+20(FP),J
U	a7;a4:
B	m+0(FP),E
B	32(E),G
A	l3+20(FP),J
A	l2+16(FP),N
A$1,F;U	a7;a5:B	G,E
A	l3+20(FP),J
A	l2+16(FP),N
A$1,F;B	S,G;U	a7;a6:B	G,E
A	l3+20(FP),J
A	l2+16(FP),N
A$1,F;B	S,G;a7:M	F,F;T	a8;A	F,56a;Q	I,I;A$8192,F;A$9045354,N;A	I,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;T	a9;B	32(G),G;A	56a,F
A	l3+20(FP),J
A	l2+16(FP),N
a8:H(J)(N*1),I;A	I,I;n	CL,(G)(I*1);Q	E,E
A E,r0+32(FP)
O
a9:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn10939(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);M	F,F;V	a1
A	Y,l5+28(FP)
B	32(E),G;H	16(F),J;A(G)(J*1),G;A	G,44a;H	20(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	44a,F;K	E,F;V	a0;A$-1,F;U	a2;a0:
A	l5+28(FP),Y
a1:K	Y,$32;A$0,F;A$-1,G;Aa	G,F;a2:A	F,E
A E,r0+32(FP)
O

TEXT ·Fn10997(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(G)(J*1),J;A(G)(J*1),J;H	4(J),N;R(G)(N*1),N;Ad$6,N;AJ	a0;A	J,N;AA(G)(N*1);a0:
B	E,m+0(FP)
A	F,I;A	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11570(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn10999(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),F;A	F,44a;P$-16,F;A	I,G;d	32(E),G;A	F,80(E);A(G),I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11000(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;B	32(G),J
A	l1+12(FP),N
A	N,N;A(J)(N*1),I;A	E,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13301(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	44a,F;A	F,80(G);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn11029(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),F;A	F,36a;H-16(F),J;A	J,80(E);H-4(F),J;A$0,(G)(J*1);H-8(F),J;A	I,(G)(J*1);P$-8,F;A$28086332,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13516(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	36a,E;A	E,80(G)
O

TEXT ·Fn11030(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),N;A	N,52a;H-16(N),G;H-4(N),J;d	32(E),J;A	G,80(E);A	I,(J);P$-4,N;A$28086332,I;A$8512,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13523(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn11031(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	F,N;H	4(I),S;A	I,Y;d	J,Y;C(Y),Y;B	64(E),W;A(J)(N*1),I;A(S)(J*1),F;f	W,Y;w	a3;B	56(E),J;s$4,Y;B(J)(Y*1),N;B	8(J)(Y*1),G;B	Ty3(SB),J;f	N,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	N,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn11033(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+944(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn11054(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),I;H	4(I),G;R(F)(G*1),G;Ad$6,G;AJ	a0;A	I,G;A(G)(F*1),J;H-1(J),N;A	N,(F)(G*1);K	J,$1;T	a0
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn11062(SB),$104-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;Q	J,J;U	a1;a0:AA	J;a1:H(J)(I*1),N;A	N,S;R(S)(G*1),S;K	S,$32;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
M	J,J;V	a3;A	N,76a;A	N,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,$-1;T	a2;B	F,E
A	l1+12(FP),F
A	l0+8(FP),I
U	a3;a2:B	G,80a;H	1(E),N;B	F,E
A	l0+8(FP),I
A	76a,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
B	m+0(FP),E
A	l1+12(FP),F
A	l0+8(FP),I
B	80a,G;a3:A	I,J;U	a5;a4:AA	I;a5:A	I,N;R(G)(N*1),S;K	S,$32;V	a6;H-33(S),Y;K	Y,$12;w	a4;K	S,$46;T	a7;a6:n$95,(G)(N*1);U	a4;a7:K	S,$91;A$0,N;v	S,N;M	N,N;T	a4;A	J,I;A$91,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37988(SB);C 16a,E;M	E,E;V	a8
B	m+0(FP),G
B	32(G),J;U	ad;a8:
B	m+0(FP),E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A$28086272,I
A	l0+8(FP),F
A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,E;M	E,E;V	a9
B	m+0(FP),F
B	32(F),F;U	aa;a9:
B	m+0(FP),E
A	l0+8(FP),I
A	l1+12(FP),F
A$28086440,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn11035(SB)
B	m+0(FP),G
K	40(G),$0;T	ab;B	32(G),F;aa:d	·_consts+952(SB),F;K(F),$0;AU	CL;R	CL,E
A E,r0+16(FP)
O
ab:Q	E,E
A E,r0+16(FP)
O
ac:A	G,E
B	m+0(FP),G
ad:A	E,60a;Q	F,F;U	af;ae:H	1(S),F;af:A	F,72a;H(F)(E*1),I;H	1(I),I;A	I,N;R(J)(N*1),N;P$-9,N;K	N,$23;AB	ag;C	N,N;A	F,S;B	N,F;A$1,Y;AC	F,Y;M$8388627,Y;T	ae;ag:A	I,68a;B	G,E;A$93,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37988(SB);C 16a,E;M	E,E;V	ah
B	m+0(FP),G
B	32(G),J;H	1(E),N;B	G,E;A	60a,F;A	N,G;A	72a,N;U	ai;ah:
B	m+0(FP),E
A	68a,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	60a,F;H(F)(E*1),G
B	m+0(FP),E
B	32(E),J;A	72a,N;H(G)(N*1),G;H	1(G),G;ai:M	N,N;V	ak;A	G,64a;A	68a,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,$-1;V	aj;B	G,88a;A	60a,I;AA	I;H	1(E),N;B	F,E;A	68a,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
B	m+0(FP),F
B	88a,G;aj:A	64a,N;A	72a,S;k	S,N;B	F,E;B	G,J;A	N,G;ak:A	G,N;R(J)(N*1),S;K	S,$91;V	ac;n$0,(J)(N*1);U	a8

TEXT ·Fn11077(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;B	·_consts+960(SB),G;R(E)(G*1),G;K	G,$1;T	a0;B	·_consts+968(SB),G;A(E)(G*1),G;M	G,G;T	a1;a0:B	·_consts+976(SB),G;A	F,(E)(G*1);B	·_consts+984(SB),F;A	I,(E)(F*1);a1:
O

TEXT ·Fn11088(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,60a;H-16(G),S;P$-4,G;d	32(E),G;A	S,80(E);A	J,(G);B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn11087(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn11101(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	20(I),G;A(G)(F*1),G;M	G,G;T	a0;A$-1,F;U	a2;a0:A	G,G;A(G)(F*1),G;M	G,G;T	a1;A$-1,F;U	a2;a1:P$24,G;A(G)(F*1),F;K	F,$1;A$1,G;BC	G,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn11106(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),J;M	F,F;Am	a1;H	16(I),N;R(J)(N*1),N;Ad$0,N;AK	a1;A	I,N;A(J)(N*1),N;P$24,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a0
O
a0:
O
a1:H	8(I),E;A$3,(J)(E*1)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn11114(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;A$-1,E;U	a3;a0:B	32(E),J;A	I,N;A(N)(J*1),N;M	N,N;T	a1;A$-1,E;U	a3;a1:A	N,N;A(N)(J*1),J;M	J,J;T	a2;A$-1,E;U	a3;a2:B	64(E),N;C	J,J;f	N,J;w	a6;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a5
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;T	a4;a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O
a5:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a6:L	Tbnd(SB);l	E,E

TEXT ·Fn11138(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),N
C l3+28(FP),J
B	32(E),F;H	4(I),G;A(G)(F*1),G;M	G,G;V	a0;H	48(G),J;A$0,(F)(J*1);P$56,G;A(G)(F*1),I;M	I,I;V	a0
B	E,m+0(FP)
A	G,36a;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;A	36a,G;A$0,(F)(G*1);a0:Q	E,E
A E,r0+32(FP)
O
a1:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn11154(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(I),J;A(J)(G*1),J;M	J,J;T	a0;A$-1,E;U	a2;a0:A	J,J;A(J)(G*1),I;M	I,I;T	a1;A$-1,E;U	a2;a1:
B	E,m+0(FP)
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11219(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn11202(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	156(F),G;A	I,(E)(G*1);H	80(F),G;z(E)(G*1),I;AR$16,I;AW	I,(E)(G*1);P$100,F;AR$128,(E)(F*1)
O

TEXT ·Fn11210(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
C l6+32(FP),W
c	AL,(E);M	I,I;V	a0;B	32(E),g;A	I,j;A(g)(j*1),j;M	j,j;V	a0;A	j,j;d	j,g;C(g),g;B	64(E),j;f	j,g;w	a3;B	56(E),j;s$4,g;B(j)(g*1),r;B	8(j)(g*1),G;B	Ty5(SB),g;f	r,g;T	a2
B	E,m+0(FP)
B(G),g;Q	X,X;L	g
B	m+0(FP),g
K	40(g),$0;T	a1;a0:
O
a1:
O
a2:B	r,E;B	g,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn11226(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),S;A	I,Y;A(Y)(S*1),Y;P$32,Y;A(Y)(S*1),S;M	S,S;V	a1;B	64(E),Y;C	S,S;M	F,F;A$1,N;A$2,W;v	W,N;f	Y,S;w	a4;B	56(E),Y;s$4,S;B(Y)(S*1),W;B	8(Y)(S*1),G;B	Ty6(SB),S;f	W,S;T	a3
B	E,m+0(FP)
B(G),S;A$14,F;Q	J,J;L	S
B	m+0(FP),S
K	40(S),$0;T	a0;K	E,$-2;T	a2;U	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A$-2,E;a2:
A E,r0+16(FP)
O
a3:B	W,E;B	S,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn1123(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8562609,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn11244(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
H	8(I),G;d	32(E),G;A(G),G;A	G,60a;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	60a,I
A	l1+12(FP),F
A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,E;M	E,E;T	a0;Q	E,E
A E,r0+24(FP)
O
a0:
B	m+0(FP),F
B	32(F),G;A	E,J;A(G)(J*1),G;A	G,56a;B	F,E
A	l2+16(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	56a,I
A	l2+16(FP),F
A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,E
A E,r0+24(FP)
O

TEXT ·Fn11371(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	9(I),G;R(F)(G*1),G;M	G,G;V	a0;A	I,G;A(F)(G*1),J;A(J)(F*1),N;H-1(N),S;A	S,(F)(J*1);K	N,$1;T	a0
B	E,m+0(FP)
A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn13802(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn11375(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	8(F),J;R(G)(J*1),J;K	J,$6;T	a0;A	F,F;A(G)(F*1),F;P$16,F;A(G)(F*1),F;H	8(I),J;A$4,(G)(J*1);A	I,I;B	F,(G)(I*1);Q	E,E;U	a1;a0:A$-1,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn1142(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);K	N,$4;V	a1
B	E,m+0(FP)
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13564(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:
A E,r0+24(FP)
O
a1:B	32(E),G;P$8,I;A(G)(I*1),I;H	8(F),J;A$4,(G)(J*1);A	F,F;B	I,(G)(F*1);Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn11515(SB),$80-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;A	80(E),Y;A	Y,68a;H-16(Y),W;A	W,80(E);P$-4,Y;A	J,(G)(Y*1);B	·_consts+992(SB),Y;A(G)(Y*1),G;A	J,S;A	N,J;A	F,N;A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn11512(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	68a,E;A	E,80(G)
O

TEXT ·Fn11534(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,60a;H-16(G),S;H-4(G),Y;d	32(E),Y;A	S,80(E);A	N,(Y);H-4(G),N;A$2,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn11535(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn11538(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,60a;H-16(G),S;H-4(G),Y;d	32(E),Y;A	S,80(E);A	N,(Y);H-4(G),N;Q	J,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn11535(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn11558(SB),$88-32
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
B l2+24(FP),N
B	32(E),G;A	80(E),J;A	J,76a;H-16(J),S;A	S,80(E);P$-8,J;A$4,(G)(J*1);A	S,J;B	N,(G)(J*1);A	I,J;A(G)(J*1),I;A	S,N;B E,(Z);A I,8a;B F,16a;A N,24a;L ·gcasmFwdFn13303(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	76a,E;A	E,80(G)
O

TEXT ·Fn11560(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),N
B	32(E),G;A	80(E),J;A	J,76a;H-16(J),S;A	S,80(E);P$-8,J;A	I,Y;M	N,N;A$2,W;A$3,X;v	X,W;A	W,(G)(J*1);A(G)(Y*1),I;A	S,N;B E,(Z);A I,8a;B F,16a;A N,24a;L ·gcasmFwdFn13303(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	76a,E;A	E,80(G)
O

TEXT ·Fn11561(SB),$88-32
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
q l2+24(FP),X0
B	32(E),G;A	80(E),N;A	N,76a;H-16(N),J;A	J,80(E);H-8(N),S;A$5,(G)(S*1);A	J,S;q	X0,(G)(S*1);A	I,S;A(G)(S*1),I;A	J,N;B E,(Z);A I,8a;B F,16a;A N,24a;L ·gcasmFwdFn13303(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	76a,E;A	E,80(G)
O

TEXT ·Fn11565(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
B	32(E),G;A	80(E),J;A	J,44a;H-16(J),N;A	N,80(E);P$-8,J;A$4,(G)(J*1);A	N,J;B	F,(G)(J*1);A	I,J;A(G)(J*1),I;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13301(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	44a,E;A	E,80(G)
O

TEXT ·Fn11567(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,44a;H-16(J),N;A	N,80(E);P$-8,J;A	I,S;M	F,F;A$2,Y;A$3,W;v	W,Y;A	Y,(G)(J*1);A(G)(S*1),I;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13301(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	44a,E;A	E,80(G)
O

TEXT ·Fn11568(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,44a;H-16(J),N;A	N,80(E);P$-8,J;A$265,(G)(J*1);A	N,J;A	F,(G)(J*1);A	I,J;A(G)(J*1),I;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13301(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	44a,E;A	E,80(G)
O

TEXT ·Fn11569(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),I
q l1+16(FP),X0
B	32(E),G;A	80(E),F;A	F,44a;H-16(F),J;A	J,80(E);H-8(F),N;A$5,(G)(N*1);A	J,N;q	X0,(G)(N*1);A	I,N;A(G)(N*1),I;A	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13301(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	44a,E;A	E,80(G)
O

TEXT ·Fn11593(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,I;A(G)(I*1),I;A	I,J;R(G)(J*1),J;K	J,$1;T	a0;P$60,I;A(G)(I*1),G;K	G,F;T	a0;A$1,E;U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn11623(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,60a;H-16(J),S;A	S,80(E);H	8(F),Y;A(G)(Y*1),Y;P$-8,J;A	Y,(G)(J*1);A	F,J;B(G)(J*1),J;A	S,Y;B	J,(G)(Y*1);A	S,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn11612(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	60a,E;A	E,80(G)
O

TEXT ·Fn11624(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;A	80(E),Y;A	Y,76a;H-16(Y),W;A	W,80(E);A	W,X;B$0,(G)(X*1);H-8(Y),X;B$0,(G)(X*1);A$1,J;Q	S,S;A	W,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn11611(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	76a,E;A	E,80(G)
O

TEXT ·Fn11628(SB),$64-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B l3+24(FP),J
B	32(E),G;A	80(E),S;A	S,52a;H-16(S),Y;A	Y,80(E);P$-8,S;A$4,(G)(S*1);A	Y,S;B	J,(G)(S*1);A	Y,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn11627(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn11629(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,52a;H-16(G),S;P$-8,G;d	32(E),G;A	S,80(E);M	J,J;A$2,Y;A$3,W;v	W,Y;A	Y,(G);A	S,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn11627(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn11642(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;M	F,F;V	a0;B	·_consts+1000(SB),G;B(E)(G*1),G;A	F,F;ROLQ$32,G;B	G,(E)(F*1);a0:B	·_consts+1000(SB),F;A	I,(E)(F*1);B	·_consts+1008(SB),F;A$1,(E)(F*1)
O

TEXT ·Fn11659(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	G,44a;H-16(G),J;H-4(G),N;d	32(E),N;A	J,80(E);A	F,(N);z	I,I;H-4(G),F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11658(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	44a,F;A	F,80(G)
A E,r0+16(FP)
O

TEXT ·Fn11722(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
B	·_consts+608(SB),F;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn11416(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$4,(F)(I*1);A	G,G;A	E,E;B	E,(F)(G*1)
O

TEXT ·Fn11723(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),J;H	28(I),N;A(J)(N*1),N;M	N,N;T	a0;B	·_consts+1016(SB),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty7(SB),I;f	S,I;T	a3
A	F,l1+12(FP)
B(G),F;Ac$-8;L	F;Ac$8
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$4,(F)(I*1);A	G,G;C	E,E;B	E,(F)(G*1)
O
a0:B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn11823(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),J;A	I,N;B	·_consts+1024(SB),S;d	J,S;C(S),S;B	64(E),Y;A(J)(N*1),J;f	Y,S;w	a3;B	56(E),Y;s$4,S;B(Y)(S*1),W;B	8(Y)(S*1),G;B	Ty0(SB),S;f	W,S;T	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B	N,24a;B(G),F;A	J,I;L	F
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;B	24a,G;A	E,(F)(G*1);P$4,E;R(F)(E*1),E;Ad$6,E;AK	a0
A	l0+8(FP),E
P$9,E;n$0,(F)(E*1);a0:
O
a1:
O
a2:B	W,E;B	S,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn11835(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),J;A	J,44a;H-16(J),N;A	N,80(E);A	I,N;B(G)(N*1),N;H-8(J),S;B	N,(G)(S*1);H-8(J),I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11832(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	44a,F;A	F,80(G)
A E,r0+16(FP)
O

TEXT ·Fn1196(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	8(I),J;R(J)(G*1),J;K	J,$8;V	a0;Q	F,F;U	a2;a0:H	8(F),J;R(J)(G*1),J;K	J,$8;V	a1;Q	F,F;U	a2;a1:A	I,I;A(G)(I*1),I;A	F,F;A(G)(F*1),F;K	F,I;AU	CL;R	CL,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn11997(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	28(I),N;A(J)(N*1),J;M	J,J;V	a1;B	64(E),N;C	J,J;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty8(SB),I;f	S,I;T	a3
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn12004(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	32(I),N;A(J)(N*1),J;M	J,J;V	a1;B	64(E),N;C	J,J;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty8(SB),I;f	S,I;T	a3
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn12013(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a3;a0:M	F,F;T	a1;Q	F,F;U	a3;a1:B	32(E),G;H	20(I),J;A(G)(J*1),J;K	J,F;AK	a2;Q	F,F;U	a3;a2:P$28,I;H(F)(F*4),F;AC$2,F;P(G)(I*1),F;P$-20,F;A	F,F;A(G)(F*1),F;P$20,F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn12019(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),N;A	N,60a;H-16(N),G;H-1(N),J;d	32(E),J;A	G,80(E);n$0,(J);AI	N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn12018(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+16(FP)
O

TEXT ·Fn12032(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
A	l0+8(FP),I
A	E,F;Q	N,N
A	l1+12(FP),J
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn12031(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;d	·_consts+1032(SB),G;A(G),I;M	I,I;V	a1;A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11966(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn12033(SB),$32-16
D
B m+0(FP),E
B l0+8(FP),I
B	32(E),G;B	·_consts+1040(SB),J;B	I,(G)(J*1);Al	I,I;AY	a0
B	E,m+0(FP)
B	120(E),G;B	128(E),J;B	416(G),G;f	I,$2147483647;A$2147483647,N;CMOVQCC	N,I;B	I,F;B	E,I;B	J,E;L	G
B	m+0(FP),G
B	32(G),G;a0:d	·_consts+1048(SB),G;n$0,(G)
O

TEXT ·Fn12053(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),N;A	N,52a;H-16(N),J;A	J,80(E);H-12(N),S;A	F,(G)(S*1);A	J,S;A	I,(G)(S*1);Q	I,I;A$8610604,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn12065(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;R	Popcnt(SB),J;M	J,J;V	a0;Q	J,J;BI	I,J;U	a1;a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
B	G,24a;A	I,E;A E,(Z);L ·gcasmBitsOnesCount32(SB);B 8a,E
A	l1+12(FP),F
B	24a,G
A	l0+8(FP),I
A	l2+16(FP),N
B	E,J;a1:K	J,$1;V	a2;Q	N,N;U	a4;a2:BTSQ$32,I;BSFQ	I,I;M	I,I;V	a5;K	I,$3;AT	a3;A	F,F;P(G)(F*1),N;U	a4;a3:Q	N,N;a4:A	N,E
A E,r0+24(FP)
O
a5:A	F,F;A(G)(F*1),E
A E,r0+24(FP)
O

TEXT ·Fn12107(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;R(F)(G*1),G;Ad$6,G;AJ	a0;A	I,G;A(F)(G*1),J;H-1(J),N;A	N,(F)(G*1);K	J,$1;T	a0
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn13315(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn1211(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
B	·_consts+176(SB),J;A(J)(G*1),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l1+12(FP),G
A	G,G;A(G)(F*1),F;A	F,44a;B E,(Z);L ·gcasmFwdFn24442(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F;A	44a,G;P$-8,G;A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn12142(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,S;B	S,72a;A	F,(G)(S*1);B	·_consts+1056(SB),S;A(S)(G*1),I;Q	F,F;A$8698476,N;Q	J,J;B E,(Z);A I,8a;B F,16a;A N,24a;A J,28a;L ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F
A	l1+12(FP),G
P$12,G;A(G)(F*1),G
A	l0+8(FP),I
H(I)(G*1),G;H	8(G),G;A	G,G;A$0,(F)(G*1);B	72a,G;A(G)(F*1),E
A E,r0+16(FP)
O

TEXT ·Fn1234(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(J)(G*1),I;B	·_consts+184(SB),J;P	I,J;A(G)(J*1),J;M	J,J;V	a0;A$-1,F;U	a1;a0:
B	E,m+0(FP)
H	16(F),J;A(J)(G*1),N;P$20,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1288(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;K	E,$1;A$0,F;A$-1,G;v	G,F;a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn12347(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;H	8(I),S;R(S)(G*1),S;K	S,$6;T	a1;H	26(N),S;R(S)(G*1),G;M	G,G;T	a0;B E,(Z);L ·gcasmFwdFn12288(SB)
B	m+0(FP),F
K	40(F),$0;T	a2
O
a0:A	F,I;A$2,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13168(SB);B 24a,E
B	m+0(FP),E
K	40(E),$0;T	a2;B E,(Z);L ·gcasmFwdFn12066(SB)
B	m+0(FP),F
K	40(F),$0;T	a2
O
a1:B E,(Z);L ·gcasmFwdFn12279(SB)
B	m+0(FP),F
K	40(F),$0;V	a3;a2:
O
a3:
O

TEXT ·Fn12375(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A(J)(G*1),J;H(J)(I*1),N;A	N,N;B(G)(N*1),N;H	12(F),S;A(S)(G*1),S;H(S)(I*1),Y;H(J)(I*1),J;H	8(J),J;A	J,J;A(G)(J*1),J;H(S)(I*1),I;H	8(I),I;A	I,I;A	J,(G)(I*1);A	Y,I;B	N,(G)(I*1);H	28(F),E
A E,r0+16(FP)
O

TEXT ·Fn1240(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),G;H	16(G),J;A(J)(F*1),J;M	J,J;V	a0
A	I,l0+8(FP)
A	G,36a;A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),F;A	36a,G
A	l0+8(FP),I
a0:H	40(I),J;R(F)(J*1),F;Ad$5,F;AJ	a1;A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a2
O
a1:A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O
a2:
O

TEXT ·Fn12524(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,I;A	F,(G)(I*1);P$12,F;A(G)(F*1),F;A	F,28a;B E,(Z);L ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(F),F;A	28a,G
A	l0+8(FP),I
H(I)(G*1),J;H(I)(G*1),G;H	8(G),G;A	G,G;A$775,(F)(G*1);A	J,G;A	E,(F)(G*1)
A	l1+12(FP),E
P$28,E
A E,r0+16(FP)
O

TEXT ·Fn12582(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;B	J,32a;A	F,(G)(J*1);H	4(F),J;A(J)(G*1),I;H	8(F),J;A(J)(G*1),F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11496(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F
A	l1+12(FP),G
P$12,G;A(G)(F*1),G
A	l0+8(FP),I
H(I)(G*1),G;H	8(G),G;A	G,G;A$1,(F)(G*1);B	32a,G;A(G)(F*1),E;P$28,E
A E,r0+16(FP)
O

TEXT ·Fn12605(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,Y;B	Y,64a;A	F,(G)(Y*1);H	4(F),Y;A(Y)(G*1),Y;H	8(F),W;A(W)(G*1),G;P	I,Y;P	I,G;A$8,N;A	F,J;A	I,S;A	Y,I;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn12598(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;P$28,E
A E,r0+16(FP)
O

TEXT ·Fn12626(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,Y;B	Y,64a;A	F,(G)(Y*1);H	4(F),Y;A(Y)(G*1),Y;H	8(F),W;A(W)(G*1),G;P	I,Y;P	I,G;A$8,N;A	F,J;A	I,S;A	Y,I;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn12619(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;P$28,E
A E,r0+16(FP)
O

TEXT ·Fn12648(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,Y;B	Y,64a;A	F,(G)(Y*1);H	4(F),Y;A(Y)(G*1),Y;H	8(F),W;A(W)(G*1),G;P	I,Y;P	I,G;A$8,N;A	F,J;A	I,S;A	Y,I;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn12640(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;P$28,E
A E,r0+16(FP)
O

TEXT ·Fn12651(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A	F,(G)(J*1);H	8(F),N;A(N)(G*1),N;H(N)(I*1),N;H	8(N),N;A	N,N;R(G)(N*1),N;M	N,N;T	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B	J,32a;B E,(Z);A I,8a;L ·gcasmFwdFn12086(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G
A	l1+12(FP),F
A	l0+8(FP),I
B	32a,J;a0:P$12,F;A(F)(G*1),F;H(F)(I*1),F;H	8(F),F;A	F,F;A$1,(G)(F*1);A(G)(J*1),E;P$28,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn12705(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,Y;B	Y,64a;A	F,(G)(Y*1);H	4(F),Y;A(Y)(G*1),Y;H	8(F),W;A(W)(G*1),G;P	I,Y;P	I,G;A$8,N;A	F,J;A	I,S;A	Y,I;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn12700(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;P$28,E
A E,r0+16(FP)
O

TEXT ·Fn12721(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,Y;B	Y,64a;A	F,(G)(Y*1);H	4(F),Y;A(Y)(G*1),Y;H	8(F),W;A(W)(G*1),G;P	I,Y;P	I,G;A$8,N;A	F,J;A	I,S;A	Y,I;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn12716(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;B	64a,G;A(F)(G*1),E;P$28,E
A E,r0+16(FP)
O

TEXT ·Fn12726(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+1064(SB),J;R(G)(J*1),J;M	J,J;T	a0
B	E,m+0(FP)
A	I,J;B	J,48a;A	F,(G)(J*1);A$8791,F;A	I,N;A$28093036,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13523(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),G;B	48a,I;A(G)(I*1),F;a0:H	28(F),E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn12727(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	44(I),N;A(J)(N*1),J;M	J,J;V	a1;B	64(E),N;C	J,J;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),I;f	S,I;T	a3
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn12728(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+1064(SB),J;R(G)(J*1),J;M	J,J;T	a0
B	E,m+0(FP)
A	I,J;B	J,48a;A	F,(G)(J*1);A$8792,F;A	I,N;A$28093036,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13523(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),G;B	48a,I;A(G)(I*1),F;a0:H	28(F),E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn12729(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	48(I),N;A(J)(N*1),J;M	J,J;V	a1;B	64(E),N;C	J,J;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),I;f	S,I;T	a3
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn12730(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+1064(SB),J;R(G)(J*1),J;M	J,J;T	a0
B	E,m+0(FP)
A	I,J;B	J,48a;A	F,(G)(J*1);A$8793,F;A	I,N;A$28093036,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13523(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),G;B	48a,I;A(G)(I*1),F;a0:H	28(F),E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn12731(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	52(I),N;A(J)(N*1),J;M	J,J;V	a1;B	64(E),N;C	J,J;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),I;f	S,I;T	a3
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn12741(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;B	J,40a;A	F,(G)(J*1);H	4(F),J;A(J)(G*1),F;Q	I,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn12035(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F
A	l1+12(FP),G
P$12,G;A(G)(F*1),G
A	l0+8(FP),I
P	I,G;A	G,G;A	E,(F)(G*1);B	40a,G;A(G)(F*1),E;P$28,E
A E,r0+16(FP)
O

TEXT ·Fn1293(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;B	G,32a;A(G)(F*1),J;M	J,J;V	a0
A	I,l0+8(FP)
A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),F;B	32a,G
A	l0+8(FP),I
a0:H	4(I),J;A(J)(F*1),I;M	I,I;V	a1;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),F;B	32a,G;a1:B$0,(F)(G*1)
O
a2:
O

TEXT ·Fn13025(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(I),J;A(J)(G*1),J;H	27(J),N;R(G)(N*1),N;Ad$2,N;AK	a0
B	E,m+0(FP)
A	I,N;B	N,40a;A	F,(G)(N*1);A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn12110(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G;B	40a,I;A(G)(I*1),F;a0:H	28(F),E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn13026(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A$28089216,I;A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13345(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F
A	l1+12(FP),G
H	12(G),I
A	l0+8(FP),J
P(F)(I*1),J;H	8(J),I;A$775,(F)(I*1);A	J,I;A	E,(F)(I*1);H	28(G),E
A E,r0+16(FP)
O

TEXT ·Fn13049(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A(J)(G*1),J;P	I,J;A	J,J;A(G)(J*1),J;P$24,J;A(G)(J*1),J;H	12(F),N;A(N)(G*1),N;H(N)(I*1),S;H(N)(I*1),I;H	8(I),I;A	I,I;A$4,(G)(I*1);A	S,I;B	J,(G)(I*1);H	28(F),E
A E,r0+16(FP)
O

TEXT ·Fn13072(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;B(G)(N*1),N;H	8(F),S;A(G)(S*1),S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$2,F;A$3,J;Aa	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13075(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;B(G)(N*1),N;H	8(F),S;A(S)(G*1),S;P	I,S;A	S,S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$2,F;A$3,J;Aa	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13078(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X0;H	8(F),N;A(G)(N*1),N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X1,X0;A$2,F;A$3,J;A	J,N;v	F,N;CMOVLPC	N,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13081(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X0;H	8(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X1,X0;A$2,F;A$3,J;A	J,N;v	F,N;CMOVLPC	N,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13084(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;B(G)(N*1),N;H	8(F),S;A(G)(S*1),S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$3,F;A$2,J;Aa	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13085(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;B(G)(N*1),N;H	8(F),S;A(S)(G*1),S;P	I,S;A	S,S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$3,F;A$2,J;Aa	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13086(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X0;H	8(F),N;A(G)(N*1),N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X1,X0;A$2,F;A$3,J;v	J,F;CMOVLPS	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13087(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X0;H	8(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X1,X0;A$2,F;A$3,J;v	J,F;CMOVLPS	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13098(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(G)(N*1),N;B(G)(N*1),N;H	8(F),S;A(S)(G*1),S;P	I,S;A	S,S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$2,F;A$3,J;AH	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13101(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;B(G)(N*1),N;H	8(F),S;A(G)(S*1),S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$2,F;A$3,J;AH	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13104(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;B(G)(N*1),N;H	8(F),S;A(S)(G*1),S;P	I,S;A	S,S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$2,F;A$3,J;AH	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13107(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(G)(N*1),N;q(G)(N*1),X0;H	8(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X0,X1;A$2,F;A$3,J;Af	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13110(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X0;H	8(F),N;A(G)(N*1),N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X0,X1;A$2,F;A$3,J;Af	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13113(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X0;H	8(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X0,X1;A$2,F;A$3,J;Af	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13116(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(G)(N*1),N;B(G)(N*1),N;H	8(F),S;A(S)(G*1),S;P	I,S;A	S,S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$3,F;A$2,J;AO	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13119(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;B(G)(N*1),N;H	8(F),S;A(G)(S*1),S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$3,F;A$2,J;AO	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13122(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;B(G)(N*1),N;H	8(F),S;A(S)(G*1),S;P	I,S;A	S,S;B(G)(S*1),S;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;f	S,N;A$3,F;A$2,J;AO	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13125(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(G)(N*1),N;q(G)(N*1),X0;H	8(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X0,X1;A$2,F;A$3,J;At	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13128(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X0;H	8(F),N;A(G)(N*1),N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X0,X1;A$2,F;A$3,J;At	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn1313(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;M	I,I;T	a0;Q	J,J;U	a2;a0:A	I,J;A(J)(G*1),J;M	J,J;T	a1;Q	J,J;U	a2;a1:A	J,J;A(J)(G*1),J;a2:
B	E,m+0(FP)
M	J,J;T	a3;A$11,I;A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;T	a4;A$-1,E
A E,r0+16(FP)
O
a3:A	F,S;A(S)(G*1),F;H	16(F),S;A(S)(G*1),N;P$20,F;A	J,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn15428(SB)
B	m+0(FP),G
K	40(G),$0;V	a5;a4:Q	E,E
A E,r0+16(FP)
O
a5:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn13131(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(F),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X0;H	8(F),N;A(N)(G*1),N;P	I,N;A	N,N;q(G)(N*1),X1;H(J)(I*1),I;H	8(I),I;A	I,I;H	28(F),E;AE	X0,X1;A$2,F;A$3,J;At	J,F;A	F,(G)(I*1)
A E,r0+16(FP)
O

TEXT ·Fn13146(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A(G)(J*1),J;B(G)(J*1),J;H	12(F),N;P(G)(N*1),I;H	8(I),N;A$4,(G)(N*1);A	I,I;B	J,(G)(I*1);H	28(F),E
A E,r0+16(FP)
O

TEXT ·Fn13147(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A(J)(G*1),J;P	I,J;A	J,J;B(G)(J*1),J;H	12(F),N;A(N)(G*1),N;H(N)(I*1),S;H(N)(I*1),I;H	8(I),I;A	I,I;A$4,(G)(I*1);A	S,I;B	J,(G)(I*1);H	28(F),E
A E,r0+16(FP)
O

TEXT ·Fn13148(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A(G)(J*1),J;q(G)(J*1),X0;H	12(F),J;P(G)(J*1),I;H	8(I),J;A$5,(G)(J*1);A	I,I;q	X0,(G)(I*1);H	28(F),E
A E,r0+16(FP)
O

TEXT ·Fn13149(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A(J)(G*1),J;P	I,J;A	J,J;q(G)(J*1),X0;H	12(F),J;A(J)(G*1),J;H(J)(I*1),N;H(J)(I*1),I;H	8(I),I;A	I,I;A$5,(G)(I*1);A	N,I;q	X0,(G)(I*1);H	28(F),E
A E,r0+16(FP)
O

TEXT ·Fn13150(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A(J)(G*1),J;A	J,N;B(G)(N*1),N;H	12(F),S;P(G)(S*1),I;P$8,J;A(J)(G*1),J;H	8(I),S;A	J,(G)(S*1);A	I,I;B	N,(G)(I*1);H	28(F),E
A E,r0+16(FP)
O

TEXT ·Fn13159(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A(J)(G*1),J;A	J,N;B(G)(N*1),N;P$4,I;A(I)(G*1),I;H	12(F),S;P(G)(S*1),I;P$8,J;A(G)(J*1),J;H	8(I),S;A	J,(G)(S*1);A	I,I;B	N,(G)(I*1);H	28(F),E
A E,r0+16(FP)
O

TEXT ·Fn13165(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	I,$150;V	a0;B	32(E),E;B	·_consts+1072(SB),G;H(G)(I*4),G;A	G,G;A	F,(E)(G*1);B	·_consts+1080(SB),G;P	I,G;M	F,F;A$-106,F;v	F,I;n	BL,(E)(G*1);a0:
O

TEXT ·Fn13174(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A$28093036,F;U	a1;a0:
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),I
A	44a,F;a1:A	F,J;A(J)(G*1),J;M	J,J;V	a2;A	J,44a;P$8,J;A(J)(G*1),G;A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;T	a0;A	44a,E;P$8,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn13201(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),N;A	N,52a;P$-16,N;A	N,80(E);H	16(I),J;A(J)(G*1),J;P$16,J;A(J)(G*1),J;P$4,J;A(J)(G*1),J;A	N,S;A	J,(G)(S*1);Q	I,I;A$9040018,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn13212(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;A(F)(G*1),F;M	F,F;T	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,44a;A$4096,I;B E,(Z);A I,8a;L ·gcasmFwdFn11454(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G;H	4(E),I;A$0,(G)(I*1);A	E,I
A	l0+8(FP),J
A	J,(G)(I*1);A	44a,I;A	E,(G)(I*1);A	E,F;a0:A	F,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn13239(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);L ·gcasmFwdFn11448(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,52a;B	32(F),G;B	G,56a;A	E,I;A$208,N;B	F,E;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);A	52a,I;H	140(I),G;B	56a,J;A$0,(J)(G*1);H	128(I),G;A$0,(J)(G*1);H	112(I),G;B$-1,(J)(G*1)
B	m+0(FP),E
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	52a,E
A E,r0+16(FP)
O

TEXT ·Fn1334(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;M	I,I;T	a0;Q	J,J;U	a2;a0:A	I,J;A(J)(G*1),J;M	J,J;T	a1;Q	J,J;U	a2;a1:A	J,J;A(J)(G*1),J;a2:M	J,J;T	a4
B	E,m+0(FP)
A$11,I;A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;V	a3;Q	E,E
A E,r0+16(FP)
O
a3:A$-1,E
A E,r0+16(FP)
O
a4:H	40(J),I;A(G)(I*1),I;P$8,F;M	I,I;A$2,I;A$3,J;AH	J,I;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn13413(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;d	·_consts+1088(SB),G;A(G),G;A	F,N;A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,E;M	E,E;V	a0
B	m+0(FP),F
B	32(F),F;A	E,G;A(G)(F*1),G;P$20,G;A(G)(F*1),F;U	a1;a0:Q	F,F;a1:H	20(F),G;M	F,F;A$0,E;v	G,E
A E,r0+16(FP)
O

TEXT ·Fn13416(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;B	·_consts+1088(SB),J;H	8(I),S;B(S)(G*1),Y;A(J)(G*1),J;Al	Y,Y;T	a0;A	J,56a;A	S,68a;B E,(Z);A I,8a;L ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),G;A	68a,F;B(F)(G*1),Y
A	l0+8(FP),I
A	56a,J;a0:H	16(J),S;A(G)(S*1),S;P$12,J;A(J)(G*1),J;AR	Y,J;H(S)(J*4),J;A	J,J;A(J)(G*1),J;K	J,$-1;V	a1;H(S)(J*1),W;H	24(W),W;A	W,W;A(W)(G*1),W;P	S,J;K	I,W;V	a4;A	S,60a;B	Y,72a;U	a5;a1:Q	E,E;a2:M	E,E;T	a3;Q	E,E
A E,r0+16(FP)
O
a3:A	E,F;A(G)(F*1),F;P$20,F;A(G)(F*1),F;B	·_consts+1096(SB),I;A(G)(I*1),E;M	F,F;v	F,E
A E,r0+16(FP)
O
a4:A	J,E;U	a2;a5:H	16(J),X;B(G)(X*1),X;f	X,Y;T	a6;M	W,W;V	a6;H	16(W),X;A(G)(X*1),N;H	16(I),X;A(G)(X*1),X;K	X,N;T	a6;A	J,64a;H	20(W),G;H	20(I),F;A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),J;M	E,E;V	a8;B	G,E
A	l0+8(FP),I
A	60a,S;B	72a,Y;B	J,G;A	64a,J;a6:P$12,J;A(J)(G*1),J;K	J,$-1;V	a7;H(J)(S*1),W;H	24(W),W;A	W,W;A(G)(W*1),W;P	S,J;K	I,W;T	a5;U	a4;a7:Q	E,E;U	a2;a8:B	J,G;A	64a,J;U	a4

TEXT ·Fn13462(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	64(I),N;A(J)(N*1),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn13491(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	15(I),G;R(G)(F*1),G;Ad$6,G;AK	a2;H	8(I),G;B	·_consts+1104(SB),I;R(I)(F*1),I;A(G)(F*1),G;Ad$2,I;AJ	a0;B	·_consts+1112(SB),I;A(F)(I*1),I;B	·_consts+1120(SB),J;A(J)(F*1),J;AR	G,J;H(I)(J*4),J;A	J,J;A(J)(F*1),J;K	J,$-1;T	a5;Q	G,G;U	a4;a0:B	·_consts+1128(SB),I;A(F)(I*1),I;f	I,G;w	a1;B	·_consts+1112(SB),I;AC$4,G;P(F)(I*1),G;H	8(G),I;R(I)(F*1),I;M	I,I;T	a4;a1:Q	E,E;U	a3;a2:A	I,E
A E,r0+16(FP)
O
a3:A	E,G;A(F)(G*1),G;A(G)(F*1),I;U	a2;a4:A	G,E;U	a3;a5:H(J)(I*1),N;H	16(N),N;A	N,N;B(F)(N*1),N;H(J)(I*1),S;f	N,G;T	a6;H(J)(I*1),N;H	24(N),N;A	N,N;A(F)(N*1),N;M	N,N;V	a7;a6:H(J)(I*1),J;H	12(J),J;A	J,J;A(J)(F*1),J;K	J,$-1;T	a5;Q	G,G;U	a4;a7:A	S,E;U	a3

TEXT ·Fn13499(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,J;A(G)(J*1),N;H-1(N),S;A	S,(G)(J*1);K	N,$1;T	a0
B	E,m+0(FP)
H	8(I),J;B(G)(J*1),F;A$28089512,I;B E,(Z);A I,8a;B F,16a;L ·gcasmFwdFn13312(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn13510(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(J)(G*1),N;H	12(N),J;A(J)(G*1),J;A	F,S;A(G)(S*1),G;K	G,J;V	a0;Q	E,E;U	a1;a0:
B	E,m+0(FP)
P$16,N;A$28089568,I;A$9885,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13319(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;A$1,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn13527(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;H	24(I),F;a0:B	32(E),G;A	F,F;A(F)(G*1),I;M	I,I;T	a1;Q	E,E
A E,r0+16(FP)
O
a1:A	I,I;A(I)(G*1),I;A	I,(G)(F*1);H	8(I),F;M	I,I;A$0,E;v	F,E
A E,r0+16(FP)
O

TEXT ·Fn13540(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	12(I),G;A(F)(G*1),G;K	G,$1073741824;AK	a1;H	24(I),G;A(F)(G*1),F;M	F,F;T	a0;B E,(Z);A I,8a;L ·gcasmFwdFn13538(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a2;A	E,F;a0:A	F,E
A E,r0+16(FP)
O
a1:B E,(Z);A I,8a;L ·gcasmFwdFn13497(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:
A E,r0+16(FP)
O

TEXT ·Fn13565(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),N;A	N,52a;P$-16,N;A	N,80(E);H	4(I),J;A(G)(J*1),J;A	N,S;A	J,(G)(S*1);Q	I,I;A$8422468,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn13617(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	56(I),N;A(J)(N*1),J;M	J,J;V	a1;B	64(E),N;C	J,J;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),I;f	S,I;T	a3
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn13622(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	60(I),N;A(J)(N*1),J;M	J,J;V	a1;B	64(E),N;C	J,J;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),I;f	S,I;T	a3
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn13632(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	40(I),N;A(J)(N*1),J;M	J,J;V	a1;B	64(E),N;C	J,J;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),I;f	S,I;T	a3
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn13643(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A	G,36a;R(F)(G*1),J;K	J,$5;T	a1;A	I,J;q(F)(J*1),X0;AE	X0,X0;T	a0;JPC	a1;a0:
A	I,l0+8(FP)
A$1,I;B E,(Z);A I,8a;L ·Fn13644(SB)
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),I
a1:B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;V	a3;a2:
O
a3:B	32(F),E;A	36a,F;A$1,(E)(F*1)
O

TEXT ·Fn13644(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),N;A	N,52a;P$-16,N;A	N,80(E);B	·_consts+1136(SB),J;H(J)(I*4),J;A	J,J;A(G)(J*1),J;A	N,S;A	J,(G)(S*1);A$2,I;A$8614774,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13870(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn13648(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn13649(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;M	E,E;V	a2;A	E,44a;B	F,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:B	32(F),F
A	l0+8(FP),G
A	G,I;A	44a,J;A	J,(F)(I*1);H	4(J),I;A(F)(I*1),I;P$8,G;M$64,I;A$262,I;A$6,N;v	N,I;A	I,(F)(G*1);M	J,J;a2:AF	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn13652(SB),$64-16
D
B m+0(FP),E
q l0+8(FP),X0
B	32(E),G;A	80(E),N;A	N,52a;H-16(N),J;A	J,80(E);H-8(N),S;q	X0,(G)(S*1);A	J,S;A$-1,(G)(S*1);A$8192,I;A$8745268,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13870(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn13653(SB),$64-16
D
B m+0(FP),E
q l0+8(FP),X0
B	32(E),G;A	80(E),N;A	N,52a;H-16(N),J;A	J,80(E);H-8(N),S;q	X0,(G)(S*1);A	J,S;A$-1,(G)(S*1);A$2,I;A$9049688,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13870(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn13679(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);K	N,I;V	a1;K	J,F;A	J,G;Af	F,J;M	J,J;V	a0;B	32(E),S;U	a5;a0:Q	E,E;U	a2;a1:Q	E,E
A E,r0+24(FP)
O
a2:M	E,E;T	a3;K	G,F;BF	CL;BB	DL;R	CL,F;R	DL,E;k	F,E;a3:
A E,r0+24(FP)
O
a4:AI	J;AA	I;AA	N;a5:A	I,Y;R(Y)(S*1),Y;A	N,W;R(W)(S*1),W;K	W,Y;T	a6;K	J,$1;T	a4;Q	E,E;U	a2;a6:k	W,Y;A	Y,E;U	a2

TEXT ·Fn13703(SB),$96-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H	20(I),X;d	G,X;AD(X),X;K	X,$57;AY	a0;Q	E,E;U	a1;a0:
B	E,m+0(FP)
H	16(I),X;A(G)(X*1),G;P$20,I;A	N,J;Q	S,S;A	S,Y;A	S,W;A	F,N;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;L ·gcasmFwdFn13637(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;T	a2;a1:
A E,r0+24(FP)
O
a2:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn13710(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;V	a0;B	32(E),E;A	I,G;U	a1;a0:
O
a1:A	I,J;R(E)(J*1),N;B	·_consts+1144(SB),S;P	S,N;R(E)(N*1),N;n	DIB,(E)(J*1);AA	I;H(F)(G*1),J;K	I,J;AJ	a1;U	a0

TEXT ·Fn13747(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),J;A	80(E),S;H-16(S),Y;A	Y,80(E);H-4(S),Y;A	N,(J)(Y*1);B	·_consts+1152(SB),Y;d	Y,J;C(J),J;B	64(E),Y;f	Y,J;w	a2;B	56(E),Y;s$4,J;B(Y)(J*1),W;B	8(Y)(J*1),G;B	Ty9(SB),J;f	W,J;T	a1
B	E,m+0(FP)
A	S,28a;B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a0
O
a0:A	28a,E;A	E,80(J)
O
a1:B	W,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a2:L	Tbnd(SB);l	E,E

TEXT ·Fn13805(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	9(I),G;R(F)(G*1),G;M	G,G;V	a0;A	I,G;A(G)(F*1),I;A	I,G;A(G)(F*1),J;H-1(J),N;A	N,(F)(G*1);K	J,$1;T	a0;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);a0:
O

TEXT ·Fn13833(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-32,E;A	E,E;A(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn13844(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	48(I),G;A(G)(F*1),G;B	·_consts+1160(SB),J;P$80,I;A(I)(F*1),I;H-36(G),N;H(I)(I*2),I;AC$2,I;P(F)(J*1),I;P$4,I;A	I,I;H-48(G),J;A(J)(F*1),J;u$4,J;A(N)(F*1),N;A(F)(I*1),I;M	J,J;T	a0;K	I,N;AK	a5;H-40(G),S;A	I,Y;AC$5,Y;P(F)(S*1),Y;H	8(Y),S;U	a9;a0:K	I,N;AK	a1;H-40(G),S;A	I,Y;AC$4,Y;P(F)(S*1),Y;H	8(Y),S;U	a4;a1:A$3,E;a2:K	E,$3;A$0,E;A$-1,F;Aa	F,E
A E,r0+16(FP)
O
a3:P$16,S;a4:A	S,Y;R(Y)(F*1),Y;M	Y,Y;T	a5;AA	I;K	N,I;T	a3;A$3,E;U	a2;a5:K	I,N;A$2,S;A$3,Y;At	Y,S;M	J,J;V	a6;A	S,E;U	a2;a6:K	I,N;AJ	a7;A	S,E;U	a2;a7:P$-40,G;AC$5,I;P(F)(G*1),I;H	24(I),G;A(F)(G*1),F;M	F,F;A$2,E;A$1,F;v	F,E;U	a2;a8:P$32,S;a9:A	S,Y;R(Y)(F*1),Y;M	Y,Y;T	a5;AA	I;K	N,I;T	a8;A$3,E;U	a2

TEXT ·Fn13892(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;P$20,F;U	a1;a0:A	I,F;a1:H	1(F),I;A	F,J;d	G,J;AD(J),J;R	SIB,N;K	N,$32;T	a2;A	I,F;U	a1;a2:H-14(J),S;K	S,$-6;AB	a0;K	N,$43;T	a3;A$1,E;U	a4;a3:K	N,$45;T	a5;Q	E,E;a4:A	I,N;d	G,N;AD(N),J;U	a6;a5:A	F,I;A$1,E;a6:H-48(J),F;K	F,$9;AB	a7;AA	I;Q	J,J;U	ac;a7:Q	F,F;a8:B	F,I;NEGQ	F;M	E,E;CMOVQNE	F,I;f	I,$1000000;AB	a9;B	·_consts+1168(SB),F;B	I,(G)(F*1);Q	E,E;U	aa;a9:A$-1,E;aa:
A E,r0+32(FP)
O
ab:AA	I;A	N,F;ac:d	J,J;AQ(J)(J*4),J;A	I,N;d	G,N;AD(N),N;P$-48,N;A	F,F;BE	F,J;K	N,$10;AJ	ab;B	J,F;U	a8

TEXT ·Fn13902(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),F;A	F,44a;P$-16,F;A	F,80(E);A	I,J;A(G)(J*1),J;A	F,N;A	J,(G)(N*1);A$9742251,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn10895(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	44a,E;A	E,80(G)
O

TEXT ·Fn13904(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,I;A(I)(G*1),I;A(I)(G*1),I;H	20(I),J;P$16,I;A	F,F;A(F)(G*1),F;A(F)(G*1),F;H	20(F),N;P$16,F;A(I)(G*1),I;A(F)(G*1),F;K	N,J;V	a1;K	F,I;A	F,S;Af	I,F;M	F,F;V	a0;U	a5;a0:K	S,I;U	a3;a1:Q	E,E;a2:
A E,r0+16(FP)
O
a3:BF	CL;BB	DL;R	CL,F;R	DL,E;k	F,E;U	a2;a4:AI	F;AA	J;AA	N;a5:A	J,Y;R(Y)(G*1),Y;B	·_consts+1176(SB),W;P	W,Y;R(Y)(G*1),Y;A	N,X;R(X)(G*1),X;P	X,W;R(W)(G*1),W;K	W,Y;T	a6;K	F,$1;T	a4;K	S,I;U	a3;a6:k	W,Y;A	Y,E;U	a2

TEXT ·Fn13906(SB),$48-12
D
B m+0(FP),E
B	32(E),F;d	·_consts+1184(SB),F;A(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn37926(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;d	·_consts+1192(SB),F;A(F),I;M	I,I;V	a0;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;d	·_consts+1192(SB),F;A$0,(F);a0:Q	E,E
A E,r0+8(FP)
O
a1:Q	E,E
A E,r0+8(FP)
O

TEXT ·Fn13910(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),N;A	N,60a;P$-16,N;A	N,80(E);A	N,J;A	I,(G)(J*1);B	·_consts+1200(SB),J;A(G)(J*1),I;A$9742251,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37939(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	60a,E;A	E,80(G)
O

TEXT ·Fn13912(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
B	·_consts+1208(SB),F;A(G)(F*1),I;P$168,I;B E,(Z);A I,8a;L ·gcasmFwdFn13279(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$775,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn13913(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	28(I),G;d	32(E),G;K(G),$0;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
B E,(Z);L ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G
A	l1+12(FP),N
H	8(N),J;A$775,(G)(J*1);A	N,J;A	E,(G)(J*1);B	F,E;A$28087216,I;A$10021,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13523(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn13917(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
B	32(E),F;H	4(I),G;A(F)(G*1),G;M	G,G;Am	a1;B	·_consts+1216(SB),G;R(F)(G*1),F;M	F,F;T	a0;B E,(Z);L ·gcasmFwdFn11074(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),E;d	·_consts+1216(SB),E;n$1,(E);a0:
O
a1:B E,(Z);L ·gcasmFwdFn10920(SB)
B	m+0(FP),F
K	40(F),$0;V	a3;a2:
O
a3:
O

TEXT ·Fn13922(SB),$64-12
D
B m+0(FP),E
B	32(E),G;d	·_consts+1208(SB),G;A(G),I;P$112,I;A$8957663,F;A$6,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,E;M	E,E;V	a0
B	m+0(FP),F
B	32(F),F;A	E,G;A(F)(G*1),F;P$20,F;U	a1;a0:Q	F,F;a1:A	F,E
A E,r0+8(FP)
O

TEXT ·Fn13940(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),I;H	4(I),G;R(F)(G*1),G;Ad$6,G;AJ	a0;A	I,G;A(G)(F*1),J;H-1(J),N;A	N,(F)(G*1);K	J,$1;T	a0;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);a0:
O

TEXT ·Fn13953(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,60a;H-16(J),S;A	S,80(E);P$-4,J;A	F,(G)(J*1);B	·_consts+1200(SB),J;A(G)(J*1),G;A	F,N;A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn38011(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	60a,E;A	E,80(G)
O

TEXT ·Fn13971(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	28(I),G;d	32(E),G;K(G),$0;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
B E,(Z);L ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G
A	l1+12(FP),N
H	8(N),J;A$775,(G)(J*1);A	N,J;A	E,(G)(J*1);B	F,E;A$28087216,I;A$10057,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13523(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn14093(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	J,60a;H-16(J),G;A	G,80(E);P$-4,J;Q	F,F;A	I,N;A$4,I;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn14090(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;B	·_consts+160(SB),I;A	E,(F)(I*1);A	60a,I;H-4(I),J;A(F)(J*1),E;A	I,80(G)
A E,r0+16(FP)
O

TEXT ·Fn14112(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),I
B	120(I),F;B	128(I),G;B	48(F),F;A	E,N;A$1,J
A	l1+12(FP),S
A	l2+16(FP),Y
A$65536,W;B	G,E;B	F,G
A	l0+8(FP),F
Ac$-24;L	G;Ac$24;M	E,E;Am	a0
A E,r0+24(FP)
O
a0:
B	m+0(FP),F
B	32(F),F;d	·_consts+1224(SB),F;Ag	E;A	E,(F);A$-1,E
A E,r0+24(FP)
O

TEXT ·Fn14134(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),N
B	120(E),G;B	128(E),S;B	440(G),G;B	F,Y;BD$63,F;ORQ	F,Y;A	I,F;A	N,J;B	E,I;B	Y,N;B	S,E;L	G;M	E,E;Am	a0
A E,r0+32(FP)
O
a0:
B	m+0(FP),F
B	32(F),F;d	·_consts+160(SB),F;Ag	E;A	E,(F);A$-1,E
A E,r0+32(FP)
O

TEXT ·Fn1420(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;A	F,G;A(E)(G*1),J;H	4(F),N;A(N)(E*1),N;K	N,J;AT	a1;P$8,F;A(F)(E*1),G;M	G,G;T	a0;A	I,(E)(F*1);a0:
O
a1:H	1(J),F;A	F,(E)(G*1)
O

TEXT ·Fn14375(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	60(I),G;A	F,(E)(G*1);H	52(I),G;A	F,(E)(G*1);H	44(I),G;A$10120,(E)(G*1);H	56(I),G;P	N,F;A	F,(E)(G*1);H	48(I),F;A	I,(E)(F*1)
O

TEXT ·Fn14430(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	16(I),G;A(G)(F*1),J;H	8(I),N;A(F)(N*1),N;K	N,J;w	a0;H	1(J),N;A	N,(F)(G*1);H	4(I),G;A(G)(F*1),G;P	J,G;A	G,G;R(F)(G*1),F;U	a1;a0:A$-1,F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn14435(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	12(I),G;A	N,(E)(G*1);H	4(I),G;A	F,(E)(G*1);H	16(I),F;A$0,(E)(F*1);H	8(I),F;A	N,(E)(F*1);A	I,F;A(E)(F*1),G;M	G,G;T	a0;A$27832196,(E)(F*1);a0:
O

TEXT ·Fn14448(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;R(G)(F*1),G;M	G,G;V	a0;A	I,E;U	a2;a0:A	I,E
A E,r0+16(FP)
O
a1:A	G,J;A	I,G;A	J,I;a2:AD	DL,G;K	G,$127;AB	a3;B	·_consts+1232(SB),J;H(J)(G*4),J;A	J,J;A(F)(J*1),J;H	32(G),N;M$64,J;Aa	G,N;A	N,G;a3:A	I,J;n	DL,(F)(J*1);H	1(I),G;A	G,I;R(I)(F*1),I;M	I,I;T	a1;A	E,I;U	a0

TEXT ·Fn14472(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);H-1(I),F;K	F,$12;w	a0;Q	F,F;U	a2;a0:C	F,F;A$8175,G;Ad	F,G;AJ	a1;Q	F,F;U	a2;a1:B	32(E),F;B	·_consts+1240(SB),G;H(G)(I*4),G;H-4(G),G;A	G,G;A(G)(F*1),G;P$4,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn14578(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	20(F),J;A(J)(G*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
U	a2;a0:
O
a1:B	32(E),S
A	l1+12(FP),F
A	l0+8(FP),I
A	G,J;B	S,G;a2:A	J,S;A(S)(G*1),G;A	G,52a;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn14639(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;A	52a,G;M	G,G;T	a1;U	a0;a3:
O

TEXT ·Fn14585(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	G,G;U	a2;a0:B	32(E),F;H	28(I),G;A(G)(F*1),G;M	G,G;T	a1;Q	G,G;U	a2;a1:A	G,G;A(G)(F*1),F;H-40(F),G;P$-39,F;K	G,$6;A$0,G;Au	F,G;a2:A	G,E
A E,r0+16(FP)
O

TEXT ·Fn14612(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),S;A	S,68a;P$-16,S;A	S,G;d	32(E),G;A	S,80(E);A	F,(G);Q	F,F;A	F,N;A$633,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn14607(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	68a,E;A	E,80(G)
O

TEXT ·Fn14613(SB),$80-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;A	80(E),S;A	S,68a;H-16(S),Y;A	Y,80(E);H-12(S),W;A	J,(G)(W*1);A	Y,W;A	N,(G)(W*1);Q	N,N;A	F,J;A	Y,S;A	N,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn14607(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	68a,E;A	E,80(G)
O

TEXT ·Fn14614(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),S;A	S,68a;H-16(S),Y;A	Y,80(E);H-12(S),W;A$0,(G)(W*1);A	Y,W;A	F,(G)(W*1);Q	F,F;A	F,N;A$571,J;A	Y,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn14607(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	68a,E;A	E,80(G)
O

TEXT ·Fn14616(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),S;A	S,68a;P$-16,S;A	S,G;d	32(E),G;A	S,80(E);A	F,(G);Q	F,F;A	F,N;A$636,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn14607(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	68a,E;A	E,80(G)
O

TEXT ·Fn14635(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a3;a0:B	32(E),F;H	28(I),G;A(G)(F*1),G;M	G,G;T	a1;Q	F,F;U	a3;a1:A	G,G;A(F)(G*1),G;H-1(G),I;K	I,$63;w	a2;Q	F,F;U	a3;a2:B	·_consts+1248(SB),I;H(I)(G*1),G;H-1(G),G;A	G,G;R(F)(G*1),F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn14726(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),F;H	12(I),G;A(G)(F*1),G;M	G,G;T	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:H	44(G),I;A(F)(I*1),I;K	I,$1;V	a2;P$8,G;A(G)(F*1),G;M	G,G;T	a1;U	a0;a2:A	G,E
A E,r0+16(FP)
O

TEXT ·Fn14728(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),F;H	12(I),G;A(G)(F*1),G;M	G,G;T	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:H	44(G),I;A(F)(I*1),I;K	I,$13;V	a2;P$8,G;A(G)(F*1),G;M	G,G;T	a1;U	a0;a2:A	G,E
A E,r0+16(FP)
O

TEXT ·Fn14743(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	20(I),G;A(G)(E*1),G;M	G,G;T	a1;H	20(I),G;A	G,G;A	F,(E)(G*1)
O
a0:A	I,G;a1:A	G,G;A(G)(E*1),I;M	I,I;T	a0;A	F,(E)(G*1)
O

TEXT ·Fn14778(SB),$104-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,92a;H-16(G),X;P$-4,G;d	32(E),G;A	X,80(E);A	J,(G);Q	S,S;A	N,Y;A	J,W;A	F,N;A	S,J;A	J,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;L ·gcasmFwdFn14779(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	92a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn15085(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a0;M	F,F;V	a0;B	32(E),E;A	I,G;A(G)(E*1),G;H	16(F),J;A	G,(E)(J*1);H	12(F),J;A	G,(E)(J*1);P$8,I;A(I)(E*1),I;P$20,F;P	I,G;A	G,(E)(F*1);a0:
O

TEXT ·Fn15166(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+1256(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn15182(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	4(F),S;A	F,Y;d	J,Y;C(Y),Y;B	64(E),W;A(J)(S*1),F;f	W,Y;w	a3;B	56(E),J;s$4,Y;B(J)(Y*1),S;B	8(J)(Y*1),G;B	Ty9(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn15258(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),E;H	212(I),F;A$2,(E)(F*1);H	84(I),F;A(E)(F*1),G;M	G,G;T	a0;H	388(I),G;A$111,(E)(G*1);A$111,(E)(F*1);H	12(I),F;A$0,(E)(F*1);a0:
O

TEXT ·Fn15311(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+1264(SB),G;A(F)(G*1),E;A	I,(F)(G*1);M	I,I;T	a0;B	·_consts+1272(SB),G;A$1,(F)(G*1);a0:
A E,r0+16(FP)
O

TEXT ·Fn15418(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),F;H	12(I),G;A(G)(F*1),G;M	G,G;T	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:H	4(G),I;A(F)(I*1),I;K	I,$1;V	a2;P$24,G;A(G)(F*1),G;M	G,G;T	a1;U	a0;a2:A	G,E
A E,r0+16(FP)
O

TEXT ·Fn15426(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),N;A	N,60a;H-16(N),G;A	G,80(E);P$-4,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn15425(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;A	60a,I;H-4(I),J;A(F)(J*1),E;A	I,80(G)
A E,r0+16(FP)
O

TEXT ·Fn15433(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),N;A	N,60a;H-16(N),G;A	G,80(E);P$-4,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn15405(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;A	60a,I;H-4(I),J;A(F)(J*1),E;A	I,80(G)
A E,r0+16(FP)
O

TEXT ·Fn15434(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),N;A	N,60a;H-16(N),G;A	G,80(E);P$-4,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn15414(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;A	60a,I;H-4(I),J;A(F)(J*1),E;A	I,80(G)
A E,r0+16(FP)
O

TEXT ·Fn15468(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),N;A	N,60a;H-16(N),G;A	G,80(E);P$-4,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn15467(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;A	60a,I;H-4(I),J;A(F)(J*1),E;A	I,80(G)
A E,r0+16(FP)
O

TEXT ·Fn15509(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a0;M	F,F;V	a0;B	32(E),G;H	48(F),J;A(J)(G*1),J;M	J,J;V	a0;H	64(I),S;A(S)(G*1),I;M	I,I;V	a0
B	E,m+0(FP)
P$4,J;A(J)(G*1),F;A$10361,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn15185(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn15554(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	J,60a;H-16(J),G;A	G,80(E);P$-4,J;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn15552(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;A	60a,I;H-4(I),J;A(F)(J*1),E;A	I,80(G)
A E,r0+16(FP)
O

TEXT ·Fn15561(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);M	I,I;T	a0;Q	E,E;U	a2;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn15549(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;M	E,E;T	a1;Q	E,E;U	a2;a1:B	32(F),F;H	8(E),G
A	l1+12(FP),I
A	I,(F)(G*1);H	4(E),G
A	l0+8(FP),I
A	I,(F)(G*1);A	E,G
A	l2+16(FP),I
A	I,(F)(G*1);a2:
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn15564(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+1256(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F);Q	E,E
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn15567(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);M	I,I;T	a0;Q	E,E;U	a2;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn15547(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;M	E,E;T	a1;Q	E,E;U	a2;a1:B	32(F),F;H	8(E),G
A	l1+12(FP),I
A	I,(F)(G*1);H	4(E),G
A	l0+8(FP),I
A	I,(F)(G*1);A	E,G
A	l2+16(FP),I
A	I,(F)(G*1);a2:
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn15607(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,I;V	a3;M	I,I;V	a2;M	F,F;V	a1;B	32(E),G;P$12,I;A(I)(G*1),I;P$12,F;A(F)(G*1),F;K	F,I;V	a4;M	I,I;V	a0;M	F,F;T	a7;A$1,E;U	a5;a0:A$-1,E;U	a5;a1:A$1,E
A E,r0+16(FP)
O
a2:A$-1,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O
a4:Q	E,E;a5:
A E,r0+16(FP)
O
a6:AA	I;AA	F;a7:A	I,J;R(J)(G*1),J;A	F,N;R(N)(G*1),N;k	N,J;M	J,J;T	a8;M	N,N;T	a6;U	a4;a8:A	J,E;U	a5

TEXT ·Fn1574(SB),$96-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	N,N;A$9844351,I;v	N,I;A	I,84a;M	F,F;A$9844351,I;v	F,I;A	I,80a;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	E,76a
B	m+0(FP),E
A	84a,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
A	l0+8(FP),I
A	80a,F;A	76a,N;A	84a,J;A	E,S
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn1575(SB);C 32a,E
B	m+0(FP),F
K	40(F),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:
A E,r0+24(FP)
O

TEXT ·Fn16059(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);B E,(Z);L ·gcasmFwdFn16049(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a4
A	l0+8(FP),G
M	G,G;V	a3;M	E,E;Am	a2;B	32(F),W;B	·_consts+1280(SB),X;A(X)(W*1),I;A	80(F),Y;H-16(Y),X;A	X,80(F);M	I,I;V	a1;H	4(I),X;A(X)(W*1),X;M	X,X;V	a0;H	16(I),X;A(X)(W*1),X;A	G,g;R(g)(W*1),g;A	X,j;Q$15104,X;AS$15,j;M	g,g;V	a7;H	1(G),r;U	ae;a0:Q	E,E;U	a6;a1:Q	E,E;U	a6;a2:Q	E,E;U	a5;a3:Q	E,E;U	a5;a4:Q	E,E
A E,r0+16(FP)
O
a5:
A E,r0+16(FP)
O
a6:A	Y,80(F);U	a5;a7:H(X)(X*8),X;H(X)(j*1),g;AS$7,g;H(g)(g*4),g
A	l1+12(FP),N
M	N,N;V	a8;A	N,j;R(j)(W*1),j;M	j,j;V	a8;H	1(N),r;U	ac;a8:A	Y,72a;H(X)(X*8),W;H(W)(g*1),X;H-4(Y),g;H-4(Y),j;A	j,76a;AS$7,X;H(X)(X*4),X;Q	X,W;A	X,j;AS$14,X;P	X,W;Q	W,j;A	W,X;AS$26,W;P	j,W;Q	W,X;A	W,j;AS$5,W;P	X,W;Q	W,j;AS$24,W;H(W)(j*1),S;B	F,E;A	G,F;Q	J,J;A	g,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn15170(SB);C 32a,E
B	m+0(FP),G
B	32(G),W;A	76a,X;A(X)(W*1),X;M	X,X;T	a9;Q	F,F;U	aa;a9:H	16(E),F;A(F)(W*1),F;aa:A	72a,Y;A	F,E;B	G,F;U	a6;ab:AA	r;ac:R	R13B,j;P	j,X;H(X)(X*8),X;P	X,g;A	r,j;R(j)(W*1),j;AS$7,g;H(g)(g*4),g;M	j,j;T	ab;U	a8;ad:AA	r;A	j,E;A	g,j;A	E,g;ae:R	R12B,g;P	g,X;H(X)(X*8),X;H(X)(j*1),g;A	r,j;R(j)(W*1),j;AS$7,g;H(g)(g*4),g;M	j,j;T	ad;A	g,j;U	a7

TEXT ·Fn16083(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,I;V	a3;M	I,I;V	a2;M	F,F;V	a1;B	32(E),G;A	I,I;A(I)(G*1),I;A	F,F;A(F)(G*1),F;K	F,I;V	a4;M	I,I;V	a0;M	F,F;T	a7;A$1,E;U	a5;a0:A$-1,E;U	a5;a1:A$1,E
A E,r0+16(FP)
O
a2:A$-1,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O
a4:Q	E,E;a5:
A E,r0+16(FP)
O
a6:AA	I;AA	F;a7:A	I,J;R(J)(G*1),J;A	F,N;R(N)(G*1),N;k	N,J;M	J,J;T	a8;M	N,N;T	a6;U	a4;a8:A	J,E;U	a5

TEXT ·Fn161(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;B	·_consts(SB),G;A(F)(G*1),I;M	I,I;V	a0
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;a0:B	·_consts+8(SB),G;A$0,(F)(G*1);B	·_consts(SB),G;B$0,(F)(G*1);Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn16117(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	44(I),Y;B$8589934593,W;B	W,(G)(Y*1);H	40(I),Y;AA(G)(Y*1);H	76(I),Y;A(Y)(G*1),Y;H	80(I),W;A(W)(G*1),N;A	Y,I;Q	F,F;A$11,J;A	F,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn15147(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:
O

TEXT ·Fn16244(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),N;A	N,56a;H-16(N),S;A	S,80(E);H-4(N),S;A	S,60a;A$0,(G)(S*1);P$-4,N;Q	J,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn16245(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;A	60a,I;A(F)(I*1),E;A	56a,F;A	F,80(G)
A E,r0+16(FP)
O

TEXT ·Fn16304(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A$16,I;A$9131120,F;A$20,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	12(E),G;A$0,(F)(G*1);H	8(E),G
A	l1+12(FP),I
A	I,(F)(G*1)
A	l0+8(FP),G
A	G,G;B(F)(G*1),G;A	E,I;B	G,(F)(I*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn16312(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),G;M	G,G;V	a0;Q	E,E;U	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:AA	E;P$12,G;A(G)(F*1),G;M	G,G;T	a1
A E,r0+16(FP)
O

TEXT ·Fn16320(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
K	N,$257;V	a3
B	E,m+0(FP)
A	F,l1+12(FP)
C	N,G;A	F,I;B	G,F;A$1,N;B E,(Z);A I,8a;B F,16a;A N,24a;L ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a2;B	G,E
A	l1+12(FP),I
A$3,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18859(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+24(FP)
O
a1:M	E,E;AF	CL;R	CL,E
A E,r0+24(FP)
O
a2:Q	E,E
A E,r0+24(FP)
O
a3:A$1,E
A E,r0+24(FP)
O

TEXT ·Fn16328(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;T	a0;Q	E,E;U	a2;a0:B	32(E),G;A	I,J;A(G)(J*1),J;M	J,J;V	a1;Q	E,E;U	a2;a1:
B	E,m+0(FP)
H	2692(I),J;A(G)(J*1),I;A$9134262,F;A$3947,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18840(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn16339(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	E,E;U	a2;a0:B	32(E),F;A	I,G;A(G)(F*1),G;M	G,G;V	a1;Q	E,E;U	a2;a1:H	56(I),G;A(G)(F*1),G;M	G,G;V	a3;H	320(I),G;A$1,(F)(G*1);A$1,E;a2:
A E,r0+16(FP)
O
a3:A$1,E
A E,r0+16(FP)
O

TEXT ·Fn16354(SB),$48-12
D
B m+0(FP),E
c	AL,(E);A$28160816,I;A$10570,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19032(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a0;A$-1,F;U	a2;a0:B	32(G),F;B	·_consts+1288(SB),G;A(F)(G*1),G;M	G,G;T	a1;A$-1,F;U	a2;a1:B	·_consts+1296(SB),G;A(F)(G*1),F;a2:A	F,E
A E,r0+8(FP)
O
a3:Q	E,E
A E,r0+8(FP)
O

TEXT ·Fn16355(SB),$80-8
D
B m+0(FP),E
c	AL,(E);A$5,I;A$8811605,F;Q	N,N;A	N,J;A	J,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn18783(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:B	32(G),F;B	·_consts+1296(SB),G;A	E,(F)(G*1);B	·_consts+1296(SB),E;A(F)(E*1),E;B	·_consts+1288(SB),G;NOTL	E;AG$31,E;A	E,(F)(G*1)
O

TEXT ·Fn16362(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
H	112(N),G;d	32(E),G;A(G),J;H	1(J),S;A	S,(G);M	J,J;AT	a0;Q	E,E;U	a4;a0:
B	E,m+0(FP)
A	N,l2+16(FP)
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn16361(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a1;A$1,E;U	a4;a1:B	G,E
A	l2+16(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn20024(SB)
B	m+0(FP),F
K	40(F),$0;V	a3;a2:Q	E,E
A E,r0+24(FP)
O
a3:Q	E,E;a4:
A E,r0+24(FP)
O

TEXT ·Fn16372(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:H-32(Y),J;A	J,80(E);B	64(E),J;C	N,N;f	J,N;w	a3;B	56(E),J;s$4,N;B(J)(N*1),S;B	8(J)(N*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn16374(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:H-32(Y),J;A	J,80(E);B	64(E),J;C	N,N;f	J,N;w	a3;B	56(E),J;s$4,N;B(J)(N*1),S;B	8(J)(N*1),G;B	Ty3(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn16392(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;H	608(I),J;A(J)(F*1),J;A(G)(F*1),G;M	J,J;T	a0;A$-1,N;U	a2;a0:H	52(J),N;P$12,I;A(I)(F*1),I;P$116,I;A(I)(F*1),I;P$40,I;R(F)(I*1),I;A(N)(F*1),N;Ad$2,I;AK	a1;K	N,$2313;T	a2;A$1028,N;U	a2;a1:H	16(J),I;z(F)(I*1),I;M$456,I;V	a2;K	N,$1285;T	a2;A$2313,N;a2:R	DIB,I;K	I,$14;AB	a3;H(G)(I*4),G;H	840(G),G;A	G,G;A(G)(F*1),F;U	a4;a3:Q	F,F;a4:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn16404(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),J;H	12(I),S;A(J)(S*1),S;P$92,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a4;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty0(SB),I;f	Y,I;T	a3
B	E,m+0(FP)
A	N,l2+16(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:
A	l2+16(FP),G
M	G,G;T	a1;B	32(F),F;A	E,G;A(F)(G*1),F;M	F,F;T	a1;Q	E,E;a1:
A E,r0+24(FP)
O
a2:Q	E,E
A E,r0+24(FP)
O
a3:B	Y,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn16407(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,$8;AB	a3;B	32(E),G;H	992(I),J;A(J)(G*1),J;P$9,J;K	F,J;AK	a0;AC$3,F;P$24110704,F;U	a1;a0:Q	F,F;a1:M	F,F;T	a2;A$1,E
A E,r0+16(FP)
O
a2:P$1012,I;A(I)(G*1),I;P$4,F;A(F)(G*1),F;M	F,I;AF	CL;R	CL,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn16435(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),G;H	4(I),J;A(J)(G*1),I;A$9133944,F;A$163,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
P$12,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn18570(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
A$9133944,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn16440(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a2;a0:B	32(E),F;A	I,G;A(F)(G*1),G;M	G,G;V	a1;Q	F,F;U	a2;a1:H	48(I),G;A(G)(F*1),G;M	G,G;T	a3;H	44(I),G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
O
a3:P$44,G;A(G)(F*1),E
A E,r0+16(FP)
O

TEXT ·Fn1648(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);K	F,I;V	a0;M	N,N;V	a2;B	32(E),F;U	a4;a0:A$1,E;a1:
A E,r0+24(FP)
O
a2:Q	E,E;U	a1;a3:A	G,N;a4:K	I,N;V	a5;H	20(N),G;A(F)(G*1),G;M	G,G;T	a3;U	a2;a5:A$1,E;U	a1

TEXT ·Fn16482(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a3;a0:B	32(E),F;A	I,G;A(F)(G*1),G;M	G,G;V	a1;Q	F,F;U	a3;a1:H	1784(I),G;A(G)(F*1),G;M	G,G;T	a2;Q	F,F;U	a3;a2:A	G,G;A(F)(G*1),G;A(G)(F*1),F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn16483(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a3;a0:B	32(E),F;A	I,G;A(F)(G*1),G;M	G,G;V	a1;Q	F,F;U	a3;a1:H	1784(I),G;A(G)(F*1),G;M	G,G;T	a2;Q	F,F;U	a3;a2:A	G,G;A(F)(G*1),G;P$4,G;A(G)(F*1),F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn16484(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a3;a0:B	32(E),F;A	I,G;A(F)(G*1),G;M	G,G;V	a1;Q	F,F;U	a3;a1:H	1896(I),G;A(G)(F*1),G;M	G,G;V	a2;P$716,G;A(G)(F*1),F;M	F,F;T	a3;a2:Q	F,F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn16491(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;K	N,$512;AB	a1;M	N,N;V	a0
A	I,l0+8(FP)
A	N,l2+16(FP)
B	G,48a;P$72,I;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);B	48a,G
A	l0+8(FP),I
A	l2+16(FP),N
a0:H	4(I),F;A	N,(G)(F*1);A$1,E;U	a2;a1:Q	E,E;a2:
A E,r0+24(FP)
O

TEXT ·Fn16507(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	1896(I),J;A(J)(G*1),J;M	J,J;V	a0;P$768,J;R(G)(J*1),J;H-1(J),N;R	DIB,N;K	N,$3;w	a1;a0:H	2044(I),F;A(F)(G*1),E
A E,r0+16(FP)
O
a1:C	J,F;A$256,E;AC	F,E
A E,r0+16(FP)
O

TEXT ·Fn16512(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	16(I),S;A(S)(G*1),S;M	S,S;V	a0;A	S,I;Q	N,N;A	F,J;A$98,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn16434(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;U	a1;a0:H	12(I),S;A(S)(G*1),I;Q	N,N;A	F,J;A$98,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn16463(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:M	E,E;Aq	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn16513(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	16(I),S;A(S)(G*1),S;M	S,S;V	a0;A	S,I;Q	N,N;A	F,J;A$102,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn16434(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;U	a1;a0:H	12(I),S;A(S)(G*1),I;Q	N,N;A	F,J;A$102,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn16463(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:M	E,E;Aq	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn16514(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	16(I),S;A(S)(G*1),S;M	S,S;V	a0;A	S,I;Q	N,N;A	F,J;A$92,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn16434(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;U	a1;a0:H	12(I),S;A(S)(G*1),I;Q	N,N;A	F,J;A$92,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn16463(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:M	E,E;Aq	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn16516(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(I),J;A(J)(G*1),J;M	J,J;T	a0;A$1,J;U	a1;a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	J,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn16466(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),J
A	l1+12(FP),F
A	l0+8(FP),I
B	J,G;A	E,J
B	m+0(FP),E
a1:H	16(I),N;A(N)(G*1),I;M	I,I;V	a2;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn16467(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;A	E,J;a2:M	J,J;Aq	CL;R	CL,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn16517(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(I),J;A(J)(G*1),J;M	J,J;T	a0;A$1,J;U	a1;a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	J,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn16393(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),J
A	l1+12(FP),F
A	l0+8(FP),I
B	J,G;A	E,J
B	m+0(FP),E
a1:H	16(I),N;A(N)(G*1),I;M	I,I;V	a2;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn16397(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;A	E,J;a2:M	J,J;Aq	CL;R	CL,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn16523(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;V	a1
B	E,m+0(FP)
B	32(E),G;H	52(I),Y;A$27,(G)(Y*1);H	48(I),Y;A$24117616,(G)(Y*1);A$1,N;A$10609,J;A	I,S;A	F,I;A$44,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn17613(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A E,r0+16(FP)
O
a1:A$-3,E
A E,r0+16(FP)
O

TEXT ·Fn16524(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;V	a1
B	E,m+0(FP)
B	32(E),G;H	52(I),Y;A$6,(G)(Y*1);H	48(I),Y;A$24118272,(G)(Y*1);A$1,N;A$10609,J;A	I,S;A	F,I;A$44,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn17613(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A E,r0+16(FP)
O
a1:A$-3,E
A E,r0+16(FP)
O

TEXT ·Fn16533(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	56(I),J;A(G)(J*1),G;M	G,G;T	a1
A	F,l1+12(FP)
A	J,44a;B E,(Z);L ·gcasmFwdFn19435(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),G;M	E,E;V	a0;H	24(E),J;A$10610,(G)(J*1);M	E,E;a0:A	44a,J;A	E,(G)(J*1);V	a4
A	l1+12(FP),F
A	E,G
B	m+0(FP),E
a1:A	G,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn16375(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn16534(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	56(I),J;A(G)(J*1),G;M	G,G;T	a1
A	F,l1+12(FP)
A	J,44a;B E,(Z);L ·gcasmFwdFn19435(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),G;M	E,E;V	a0;H	24(E),J;A$10610,(G)(J*1);M	E,E;a0:A	44a,J;A	E,(G)(J*1);V	a4
A	l1+12(FP),F
A	E,G
B	m+0(FP),E
a1:A	G,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn16377(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn1661(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),N;A	N,52a;P$-16,N;A	N,80(E);H	16(I),J;A(J)(G*1),J;P$16,J;A(J)(G*1),J;P$4,J;A(J)(G*1),J;A	N,S;A	J,(G)(S*1);Q	I,I;A$9080080,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn16613(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,56a;P$-64,F;A	F,60a;A	F,80(E);A$50,N;Q	J,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn18592(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;AT	a0;Q	E,E;U	a3;a0:B	G,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn19066(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	F,G;a3:A	56a,F;A	F,80(G)
A E,r0+16(FP)
O

TEXT ·Fn16623(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;A	I,J;A(J)(G*1),J;M	J,J;T	a1;H	4(I),J;A(J)(G*1),I;M	I,I;V	a0;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18690(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2
A E,r0+24(FP)
O
a0:Q	E,E
A E,r0+24(FP)
O
a1:A	J,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18463(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+24(FP)
O
a3:
A E,r0+24(FP)
O

TEXT ·Fn1666(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),F;A(G)(F*1),I;P$-16,I;B E,(Z);A I,8a;L ·gcasmFwdFn1671(SB);B 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$4,(F)(I*1);A	G,G;B	E,(F)(G*1)
O

TEXT ·Fn16670(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),J;H	92(I),N;A(N)(J*1),N;H	88(I),S;A(J)(S*1),S;K	S,N;AB	a1;H	20(I),N;H	12(I),S;A(S)(J*1),S;P$12,S;d	J,S;C(S),S;B	64(E),Y;A(N)(J*1),I;f	Y,S;w	a4;B	56(E),J;s$4,S;B(J)(S*1),N;B	8(J)(S*1),G;B	Ty0(SB),J;f	N,J;T	a3
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;T	a0;M	E,E;AF	CL;R	CL,F;U	a2;a0:Q	E,E
A E,r0+16(FP)
O
a1:A$1,F;a2:A	F,E
A E,r0+16(FP)
O
a3:B	N,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn16699(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,52a;H-16(G),S;P$-4,G;d	32(E),G;A	S,80(E);A$0,(G);A$20,I;A	N,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17931(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:B	32(G),E
A	l0+8(FP),F
P$2460,F
A	l1+12(FP),I
A	I,(E)(F*1);A	52a,E;A	E,80(G)
O

TEXT ·Fn16729(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	2684(I),N;A(J)(N*1),N;P$12,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn1675(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),G;M	G,G;T	a0;Q	G,G;U	a2;a0:A	G,G;A(G)(F*1),G;M	G,G;T	a1;Q	G,G;U	a2;a1:A	G,G;A(G)(F*1),G;a2:M	G,G;V	a4;P$44,G;A(G)(F*1),G;M	G,G;V	a3;Q	E,E;U	a7;a3:Q	E,E;U	a5;a4:Q	E,E;a5:
B E,r0+16(FP)
O
a6:B	I,E;a7:AQ	1(E),I;P$24,G;A(G)(F*1),G;M	G,G;T	a6;B	I,E;U	a5

TEXT ·Fn16756(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	60(I),J;A(G)(J*1),J;M	J,J;V	a0
B	E,m+0(FP)
H	2576(I),J;A$0,(G)(J*1);H	2092(I),J;A	J,52a;A(G)(J*1),I;A$9123030,F;A$1216,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),F;A	52a,G;A$0,(F)(G*1);a0:A$1,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn1688(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,J;A(J)(G*1),J;M	J,J;T	a0;Q	J,J;U	a2;a0:A	J,J;A(J)(G*1),J;M	J,J;T	a1;Q	J,J;U	a2;a1:A	J,J;A(J)(G*1),J;a2:M	J,J;V	a6;H	4(J),N;A(G)(N*1),N;K	N,$5;T	a4
B	E,m+0(FP)
A	J,44a;H	32(J),N;A(N)(G*1),I;P$8,J;A(J)(G*1),F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn15112(SB);C 16a,E
B	m+0(FP),G
B	32(G),G;A	44a,J;H	16(J),N;A	E,(G)(N*1);H	12(J),N;A	E,(G)(N*1);M	E,E;T	a3;H	40(J),F;A$0,(G)(F*1);U	a4;a3:H	40(E),F;A(F)(G*1),F;H	40(J),I;A	F,(G)(I*1);a4:H	12(J),F;A(G)(F*1),F;M	F,F;V	a5;Q	E,E;U	a9;a5:Q	E,E;U	a7;a6:Q	E,E;a7:
B E,r0+16(FP)
O
a8:B	I,E;a9:AQ	1(E),I;P$24,F;A(F)(G*1),F;M	F,F;T	a8;B	I,E;U	a7

TEXT ·Fn16902(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	2232(I),G;A(G)(F*1),G;K	G,$1;V	a0;Q	F,F;U	a3;a0:H	60(I),G;A(G)(F*1),G;M	G,G;T	a1;Q	F,F;U	a3;a1:H	116(I),G;A(G)(F*1),G;K	G,$50;V	a2;Q	F,F;U	a3;a2:H	1856(I),G;A(G)(F*1),F;K	F,$2;AF	CL;R	CL,F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn16907(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	52(I),S;A	S,60a;A$2,(G)(S*1);H	44(I),S;A(G)(S*1),I;A$11,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17205(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;AY	a0;B	32(G),F;A	60a,G;A$1,(F)(G*1);a0:Aq	CL;R	CL,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn1693(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),N
B	32(E),G;H	16(I),J;A(J)(G*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+24(FP)
A	J,I;B E,(Z);A I,8a;B F,16a;L ·gcasmFwdFn1419(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),J;M	E,E;T	a1
A	l2+24(FP),N
B	J,G;a0:H	8(N),E;A$1,(G)(E*1)
O
a1:
A	l0+8(FP),S
A	S,S;A(S)(J*1),N;A	E,I
A	l2+24(FP),F
B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1735(SB)
B	m+0(FP),G
K	40(G),$0;V	a3;a2:
O
a3:
O

TEXT ·Fn16945(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	1896(I),G;A(G)(F*1),G;H	668(G),J;A(J)(F*1),J;M	J,J;T	a0;P$672,G;A(G)(F*1),I;M	I,I;V	a2
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn19828(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;A	E,J;a0:A	J,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn1697(SB),$96-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H	16(I),S;A(S)(G*1),S;M	S,S;V	a2;K	F,$-20;V	a1;H	4(S),Y;A(Y)(G*1),Y;M	Y,Y;V	a0;H	20(F),W;H	16(S),X;A(X)(G*1),X;A	W,g;R(g)(G*1),g;A	X,j;Q$15104,X;AS$15,j;M	g,g;V	a9;H	21(F),r;U	an;a0:Q	F,F;U	a3;a1:Q	F,F;U	a3;a2:Q	F,F;a3:M	F,F;V	a8;A	I,S;A(G)(S*1),S;M	S,S;T	a4;Q	S,S;U	a6;a4:A	S,S;A(G)(S*1),S;M	S,S;T	a5;Q	S,S;U	a6;a5:A	S,S;A(G)(S*1),S;a6:A	F,Y;A(G)(Y*1),Y;H	4(F),W;A(G)(W*1),N;H	8(F),W;A(G)(W*1),J;A	S,I;A	Y,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn1418(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a7;Q	E,E
A E,r0+24(FP)
O
a7:
A E,r0+24(FP)
O
a8:Q	E,E
A E,r0+24(FP)
O
a9:A	S,g;A(g)(G*1),g;H(X)(X*8),X;H(X)(X*8),r;P	j,X;AI	Y;AS$7,X;H(X)(X*4),X;P	r,X;AS$7,X;H(X)(X*4),X;Q	X,r;A	X,j;AS$14,X;P	r,X;Q	X,j;A	X,r;AS$26,X;P	j,X;Q	X,r;A	X,j;AS$5,X;P	r,X;Q	X,j;AS$24,X;P	j,X;A	Y,j;u	X,Y;H(Y)(Y*4),r;H(g)(r*4),r;A	r,F;A(F)(G*1),F;M	F,F;V	aa
A	I,l0+8(FP)
A	S,64a;A	W,60a;A	g,80a;A	X,76a;A	j,84a;A	Y,72a;Q	J,J;U	ac;aa:Q	F,F;U	a3;ab:A	r,F;A	X,r;A	N,X;ac:A	X,N;AR$-2147483648,X;K	F,X;T	ag;A	r,68a;A	J,56a;H	4(r),X;H	12(S),F;A(G)(F*1),F;A(G)(X*1),X;M	F,F;V	ad;K	X,W;T	ad;H	8(r),F;A(G)(F*1),F;M	F,F;T	ad;H	12(r),F;A(G)(F*1),F;M	F,F;V	al;ad:A	X,I;A	W,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),J;M	E,E;V	ae;B	G,E
A	l0+8(FP),I
A	76a,N;A	64a,S;A	72a,Y;A	60a,W;A	80a,g;A	84a,j;A	68a,r;B	J,G;A	56a,J;U	ag;ae:A	68a,S;H	8(S),Y;A(Y)(J*1),Y;M	Y,Y;V	af;B	G,E
A	l0+8(FP),I
A	76a,N;A	72a,Y;A	60a,W;A	80a,g;A	84a,j;A	S,r;B	J,G;A	56a,J;A	64a,S;U	ag;af:H	12(S),Y;A(Y)(J*1),Y;M	Y,Y;V	ak;B	G,E
A	l0+8(FP),I
A	76a,N;A	72a,Y;A	60a,W;A	80a,g;A	84a,j;A	S,r;B	J,G;A	56a,J;A	64a,S;ag:H(Y)(J*1),X;H	1(X),X;H(Y)(J*1),F;M	X,j;V	ah;H	20(r),X;U	ai;ah:A	g,X;ai:A	X,r;A(G)(r*1),r;M	r,r;V	aj;AA	J;k	r,F;AA	F;u	j,F;K	F,J;AK	ab;Q	F,F;U	a3;aj:Q	F,F;U	a3;ak:B	G,E
A	l0+8(FP),I
A	S,r;B	J,G;al:H	16(r),S;A(G)(S*1),F;U	a3;am:AA	r;A	g,F;A	j,g;A	F,j;an:R	R12B,g;P	g,X;H(X)(X*8),X;H(X)(j*1),g;A	r,j;R(j)(G*1),j;AS$7,g;H(g)(g*4),g;M	j,j;T	am;A	g,j;U	a9

TEXT ·Fn17021(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(G)(F*1),J;A	I,N;AS$16,I;Q	N,I;u$-16711936,I;AG$8,I;AS$24,N;Q	N,I;A	I,(G)(J*1);P$4,(G)(F*1);A$1,E
A E,r0+16(FP)
O

TEXT ·Fn17023(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(G)(F*1),J;M	J,J;V	a0;K	I,$127;AB	a1;A	J,J;n	BL,(G)(J*1);A$1,E;U	aa;a0:K	I,$128;AJ	a9;a1:K	I,$2047;AB	a3;M	J,J;T	a2;A$2,E;U	aa;a2:A	I,N;u$63,I;AR$128,I;H	1(J),S;n	BL,(G)(S*1);AG$6,N;AR$192,N;A	J,I;n	DIB,(G)(I*1);A$2,E;U	aa;a3:K	I,$65535;AB	a6;A	I,N;u$63488,I;K	I,$55296;T	a4;A$-2,E;U	aa;a4:M	J,J;T	a5;A$3,E;U	aa;a5:A	N,I;u$63,N;AR$128,N;H	2(J),S;n	DIB,(G)(S*1);A	I,N;AG$12,I;AR$224,I;A	J,S;n	BL,(G)(S*1);AG$6,N;u$63,N;AR$128,N;H	1(J),I;n	DIB,(G)(I*1);A$3,E;U	aa;a6:K	I,$1114111;w	a7;A$-2,E;U	aa;a7:M	J,J;T	a8;A$4,E;U	aa;a8:A	I,N;u$63,I;AR$128,I;H	3(J),S;n	BL,(G)(S*1);A	N,I;AG$18,N;AR$240,N;A	J,S;n	DIB,(G)(S*1);A	I,N;AG$6,I;u$63,I;AR$128,I;H	2(J),S;n	BL,(G)(S*1);AG$12,N;u$63,N;AR$128,N;H	1(J),I;n	DIB,(G)(I*1);A$4,E;U	aa;a9:A$1,E;aa:M	E,E;Am	ab;P	E,(G)(F*1);A$1,E;ab:
A E,r0+16(FP)
O

TEXT ·Fn17035(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(F)(G*1),G;K	G,$1;V	a0;K	G,$5;V	a0;P$4,I;A(F)(I*1),F;M	F,F;A$0,F;v	G,F;A	F,G;a0:A	G,E
A E,r0+16(FP)
O

TEXT ·Fn17040(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	E,E;U	a3;a0:B	32(E),G;A	F,J;A(G)(J*1),J;K	J,$16;V	a1;Q	E,E;U	a3;a1:H	4(F),J;A(G)(J*1),G;M	G,G;T	a2;Q	E,E;U	a3;a2:
B	E,m+0(FP)
A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn17061(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4;a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn1705(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),F;A	F,48a;P$-16,F;A	F,52a;H	4(N),G;d	32(E),G;A	F,80(E);A(G),N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1735(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l2+16(FP),J
A	J,J;A(G)(J*1),I;A	52a,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13302(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+24(FP)
O
a1:A	48a,F;A	F,80(G);Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn17059(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A	I,F;u$-9,I;K	I,$258;T	a0;u$10,F;a0:K	F,$30;AB	a1;B	32(E),G;B	·_consts+1304(SB),I;H(I)(F*4),F;A	F,F;A(G)(F*1),F;U	a2;a1:A$9524458,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn17092(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A	F,N;P$4,I;A(I)(G*1),E;P$4,F;A(F)(G*1),F;A(J)(G*1),I;A(N)(G*1),J;K	F,E;A	F,N;AH	E,F;M	F,F;T	a2;Q	F,F;a0:k	N,E;M	F,F;v	F,E
A E,r0+16(FP)
O
a1:AI	F;AA	I;AA	J;a2:A	I,S;R(S)(G*1),S;A	J,Y;R(Y)(G*1),Y;K	Y,S;T	a3;K	F,$1;T	a1;Q	F,F;U	a0;a3:k	Y,S;A	S,F;U	a0

TEXT ·Fn17176(SB),$48-12
D
B m+0(FP),E
c	AL,(E);A$256,I;B E,(Z);B I,8a;L ·gcasmFwdFn18804(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;Q	F,F;U	a4;a0:B	F,E;A$4,I;A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19019(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+8(FP)
O
a2:M	E,E;T	a3;Q	F,F;U	a4;a3:B	32(G),F;H	4(E),G;A(F)(G*1),F;a4:A	F,E
A E,r0+8(FP)
O

TEXT ·Fn17218(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,60a;H-16(G),S;H-4(G),Y;d	32(E),Y;A	S,80(E);A	J,(Y);H-4(G),J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17205(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn17223(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a2
B	E,m+0(FP)
B	32(E),F;U	a1;a0:B	32(E),G;A	F,I;B	G,F;a1:H	44(I),G;A(F)(G*1),G;A	G,40a;H	52(I),G;A(F)(G*1),F;A	F,44a;B E,(Z);A I,8a;L ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a3;A	44a,F;K	F,$1;AT	a2;A	40a,F;M	F,F;T	a0;a2:
O
a3:
O

TEXT ·Fn1723(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;A(F)(G*1),G;P$-5,G;K	G,$13;AB	a0;C	G,G;A$16035,J;Ad	G,J;AK	a0;A$1,F;U	a1;a0:H	32(I),G;A(F)(G*1),F;M	F,F;AU	CL;R	CL,F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn17237(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,60a;H-16(G),J;P$-4,G;d	32(E),G;A	J,80(E);A	N,(G);B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17238(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn17239(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,60a;H-16(G),S;P$-4,G;d	32(E),G;A	S,80(E);A	J,(G);B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37964(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A	l1+12(FP),F
K	E,F;A$-1,F;At	F,E
A E,r0+24(FP)
O

TEXT ·Fn17251(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	F,F;T	a0;Q	F,F;U	a2;a0:B	32(E),G;H	20(I),S;A(G)(S*1),S;M	S,S;T	a1;Q	F,F;U	a2;a1:
B	E,m+0(FP)
A	N,l2+16(FP)
H	40(I),S;A(G)(S*1),J;A	F,I;A	N,F;A$1,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37951(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;A$0,F
A	l2+16(FP),G
v	G,F;a2:A	F,E
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn17254(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;A	F,J;B	J,56a;n$0,(G)(J*1);H	40(I),J;A(G)(J*1),G;A	F,I;A	N,F;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37931(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a0;Q	E,E;U	a2;a0:B	32(G),F;B	56a,J;R(F)(J*1),F;M	F,F;T	a1;Q	E,E;U	a2;a1:B	G,E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;a2:
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn17275(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	36(I),J;A$0,(G)(J*1);H	20(I),J;A$0,(G)(J*1);H	28(I),J;A$0,(G)(J*1);A$128,I;A$9128018,F;A$84,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F
A	l0+8(FP),G
P$40,G;A	E,(F)(G*1);M	E,E;AF	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn17314(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a2;B	32(E),G;A	I,J;A(J)(G*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
H	8(I),N;A(N)(G*1),F;AC$2,F;A	J,I;B E,(Z);A I,8a;A F,12a;L ·Fn18832(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),G
A	l0+8(FP),I
a0:H	4(I),E;A$0,(G)(E*1);H	12(I),E;A$0,(G)(E*1);U	a2;a1:
O
a2:
O

TEXT ·Fn17343(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;A	F,G;B(E)(G*1),G;A	I,J;B	G,(E)(J*1);H	8(F),G;B(G)(E*1),G;H	8(I),J;B	G,(E)(J*1);P$16,F;A(F)(E*1),F;H	16(I),G;A(G)(E*1),I;u$-4,F;u$1,I;AR	F,I;AR$6,I;A	I,(E)(G*1)
O

TEXT ·Fn17361(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn17385(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a5;M	E,E;V	a4
A	l2+16(FP),N
M	N,N;A$0,J
A	l0+8(FP),F
v	F,J;M	J,J;V	a1;B	32(G),J;H	12(F),S;A(J)(S*1),S;H	12(N),Y;A(J)(Y*1),Y;M	S,S;A$1,E;A$-1,W;v	W,E;K	Y,S;T	a8;H	4(F),Y;A(Y)(J*1),Y;H	4(N),X;A(X)(J*1),X;K	X,Y;Am	a8;M	S,S;A$1,S;v	S,W;K	X,Y;AT	a9;M	Y,Y;AY	a0;A	F,X;A(X)(J*1),X;A	N,g;A(g)(J*1),g;H(X)(Y*4),X;H-4(X),X;H(g)(Y*4),g;H-4(g),g;AA	Y;U	ab;a0:Q	J,J;U	a6;a1:M	F,F;V	a2;A$-1,J;U	a3;a2:M	N,N;AF	SIB;R	SIB,J;a3:A$1,S;U	a6;a4:Q	E,E
A E,r0+24(FP)
O
a5:Q	E,E
A E,r0+24(FP)
O
a6:M	J,J;Am	a7;B	G,E;A	F,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17351(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a5
A E,r0+24(FP)
O
a7:A	S,E
A E,r0+24(FP)
O
a8:A$1,S;A	E,J;U	a6;a9:A	W,E;U	a8;aa:P$-4,X;P$-4,g;ab:A	X,j;A(j)(J*1),j;A	g,r;A(r)(J*1),r;K	r,j;AJ	a8;AB	a9;AI	Y;K	Y,$2;y	aa;Q	J,J;U	a6

TEXT ·Fn17453(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	44(I),J;A(J)(G*1),G;a1:M	G,G;V	a3
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17207(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;Q	E,E
A E,r0+24(FP)
O
a2:B	32(G),F
A	l0+8(FP),G
H	28(G),I;u$-16,(F)(I*1);H	44(G),J;A(J)(F*1),J;H	32(J),N;A(N)(F*1),N;P$32,G;A	N,(F)(G*1);H	28(J),G;A(G)(F*1),G;u$15,G;AR	G,(F)(I*1)
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn17455(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	44(I),J;A(J)(G*1),G;a1:M	G,G;V	a3
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17214(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;Q	E,E
A E,r0+24(FP)
O
a2:B	32(G),F
A	l0+8(FP),G
H	28(G),I;u$-16,(F)(I*1);H	44(G),J;A(J)(F*1),J;H	32(J),N;A(N)(F*1),N;P$32,G;A	N,(F)(G*1);H	28(J),G;A(G)(F*1),G;u$15,G;AR	G,(F)(I*1)
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn17471(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(J)(G*1),J;A(J)(G*1),I;A	F,J;A(J)(G*1),J;A(J)(G*1),F;M	F,F;A$0,G;v	I,G;M	G,G;T	a0;M	F,F;AF	CL;R	CL,F;M	I,I;AF	DL;R	DL,E;k	F,E
A E,r0+16(FP)
O
a0:B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E
A E,r0+16(FP)
O

TEXT ·Fn17475(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
A	I,G;d	32(E),G;A(G),I;A$9131723,F;A$1009,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),J
P$4,J;A(G)(J*1),I;A$9131723,F;A$1010,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A$9131723,F;A$1011,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn17536(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(J)(G*1),I;H	28(F),J;A(J)(G*1),F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19817(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;V	a0;A	E,F;U	a2;a0:B	32(G),J
A	l0+8(FP),N
P$4,N;A(N)(J*1),I;H	4(I),N;A(N)(J*1),N;u$256,N
A	l1+12(FP),F
H	8(F),S;A(S)(J*1),J;u$256,J;K	J,N;V	a1;M	N,N;A$1,F;A$-1,G;v	G,F;U	a2;a1:A	N,44a;P$4,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn17056(SB);C 16a,E;A	E,F;Ag	E;A	44a,G;M	G,G;v	E,F;a2:A	F,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn1758(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn1764(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,44a;B	F,E;A$1,I;A$64,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11470(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:B	32(G),F;H	52(E),G;A$10399848,(F)(G*1);H	8(E),G;B$-1,(F)(G*1);A	44a,G;A	G,I;A	E,(F)(I*1);H	16(G),E
A E,r0+16(FP)
O

TEXT ·Fn17611(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn17629(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),J
P$4,J;A(G)(J*1),I;A$9132328,F;A$527,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A$9132328,F;A$528,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn17626(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	60(I),J;A$0,(G)(J*1);H	56(I),J;A	F,(G)(J*1);H-1(F),J;K	J,$2;AB	a0;B	·_consts+1312(SB),J;H(J)(F*1),F;H-1(F),F;A	F,F;R(G)(F*1),F;P$52,I;A	F,(G)(I*1);a0:A$1,E
A E,r0+16(FP)
O

TEXT ·Fn1769(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G
A	l0+8(FP),J
A	J,J;A(J)(G*1),N
A	l2+16(FP),F
H	32(F),J;A(J)(G*1),G;P$-16,N;A	N,52a;M	G,G;V	a0;A	N,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn445(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l2+16(FP),F
A	52a,N;a0:A	N,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn443(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+24(FP)
O
a2:A	52a,E
A E,r0+24(FP)
O

TEXT ·Fn17709(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	F,F;V	a2;M	N,N;V	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
B	32(E),F;A	I,G;B	G,40a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn17305(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$4,G;A	G,36a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn17305(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E;A	36a,F
A	l2+16(FP),G
A	G,(E)(F*1);B	40a,F
A	l1+12(FP),G
A	G,(E)(F*1);a2:
O

TEXT ·Fn17719(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),G;H	44(I),J;A(G)(J*1),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn17788(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,44a
A	l0+8(FP),I
A	E,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn17742(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,40a;B	G,E;A	44a,I;B E,(Z);A I,8a;L ·gcasmFwdFn17755(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	40a,F;M	F,F;AF	CL;R	CL,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn17751(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A(G)(F*1),G;M	G,G;T	a0;Q	F,F;U	a2;a0:A	G,G;A(G)(F*1),G;M	G,G;T	a1;Q	F,F;U	a2;a1:A	G,G;A(G)(F*1),F;NOTL	F;AG$2,F;u$1,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn17763(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$36,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn17837(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn17777(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;A$1,E;U	a3;a0:B	32(G),J
A	l1+12(FP),S
P$12,S;A(S)(J*1),N;H	4(N),S;A(J)(S*1),S;M	S,S;T	a1;A$1,E;U	a3;a1:
A	l0+8(FP),S
P$40,S;A(S)(J*1),F;B	G,E;A	N,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17349(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+24(FP)
O
a3:
A E,r0+24(FP)
O

TEXT ·Fn17875(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,I;A(I)(G*1),I;H	24(I),J;A(J)(G*1),E;A	F,F;A(F)(G*1),F;H	24(F),J;A(J)(G*1),J;K	J,E;T	a0;P$20,I;A(G)(I*1),E;P$20,F;k(G)(F*1),E
A E,r0+16(FP)
O
a0:k	J,E
A E,r0+16(FP)
O

TEXT ·Fn17883(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a2
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9128999,I;A$463,F;A$8676911,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$60,I;A$786690,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(E),F;A	I,G;A(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn17884(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a2
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9128999,I;A$484,F;A$8593673,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$60,I;A$786690,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(E),F;H	16(I),G;A(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn17888(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	4(N),S;A	N,N;d	J,N;C(N),N;B	64(E),Y;A(J)(S*1),J;f	Y,N;w	a3;B	56(E),S;s$4,N;B(S)(N*1),Y;B	8(S)(N*1),G;B	Ty3(SB),I;f	Y,I;T	a2
B	E,m+0(FP)
B(G),N;A	F,I;A	J,F;L	N
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	Y,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn1800(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$72,I;A(I)(G*1),I;M	I,I;V	a2;H	8(I),J;R(J)(G*1),J;A	F,F;ROLQ$60,F;Ad$2,J;AJ	a0;H	16(I),J;A(G)(J*1),J;P$12,I;A(I)(G*1),I;AR	F,I;H(J)(I*4),I;A	I,I;A(I)(G*1),I;K	I,$-1;T	a7;Q	F,F;U	a6;a0:H	20(I),J;A(G)(J*1),J;f	J,F;w	a1;P$16,I;AC$4,F;P(G)(I*1),F;H	8(F),I;R(I)(G*1),I;M	I,I;T	a6;a1:Q	E,E;U	a4;a2:Q	E,E;a3:
A E,r0+16(FP)
O
a4:M	E,E;T	a5;Q	E,E;U	a3;a5:A	E,F;A(F)(G*1),E;U	a3;a6:A	F,E;U	a4;a7:H(I)(J*1),N;H	16(N),N;A	N,N;B(G)(N*1),N;H(I)(J*1),S;f	N,F;T	a8;H(I)(J*1),N;H	24(N),N;A	N,N;A(G)(N*1),N;M	N,N;V	a9;a8:H(I)(J*1),I;H	12(I),I;A	I,I;A(I)(G*1),I;K	I,$-1;T	a7;Q	F,F;U	a6;a9:A	S,E;U	a4

TEXT ·Fn18058(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);M	I,I;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	40(I),S;A(G)(S*1),G;a1:
B	E,m+0(FP)
A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn18764(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a4
A	l0+8(FP),G
M	G,G;V	a2
A	l1+12(FP),G
U	a3;a2:A	E,44a;A	E,I;B	F,E
A	l2+16(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18763(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4;B	G,F;A	E,G;A	44a,E;a3:A	G,40a;A	E,I;B	F,E
A	l3+20(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18763(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a5;a4:Q	E,E
A E,r0+24(FP)
O
a5:A	40a,F;K	E,F;AU	CL;R	CL,E
A E,r0+24(FP)
O

TEXT ·Fn18065(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	36(F),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn18081(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a2
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9133708,I;A$787,F;A$8870195,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$6,I;A$159,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A$-1,E
A E,r0+16(FP)
O
a2:B	32(E),F;H	20(I),G;A(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn18082(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a2
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9133708,I;A$796,F;A$8869861,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$6,I;A$159,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A$-1,E
A E,r0+16(FP)
O
a2:B	32(E),F;H	8(I),G;A(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn18107(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a2
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9128963,I;A$469,F;A$8676884,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$59,I;A$786690,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(E),F;A	I,G;A(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn18168(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(G)(J*1),I;M	I,I;V	a4
B	E,m+0(FP)
B	J,32a;P$20,F;R(G)(F*1),F;Ad$0,F;AK	a0;B E,(Z);A I,8a;L ·gcasmFwdFn17305(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),E;U	a3;a0:B E,(Z);A I,8a;L ·gcasmFwdFn17307(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),E;a3:B	32a,F;A$0,(E)(F*1);a4:
O

TEXT ·Fn18198(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(I),J;H	8(I),N;A(G)(N*1),N;A(G)(J*1),I;K	N,$24179644;T	a0;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18177(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+16(FP)
O
a0:B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18175(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:
A E,r0+16(FP)
O

TEXT ·Fn18251(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);Q	I,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18234(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;T	a0;Q	E,E;U	a3;a0:B	32(G),J;H	104(E),S;AA(J)(S*1)
A	l0+8(FP),I
A$116,F;A	E,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18579(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+24(FP)
O
a2:A$1,E;a3:
A E,r0+24(FP)
O

TEXT ·Fn18253(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	12(I),G;A(F)(G*1),G;M	G,G;T	a0;A$1,F;U	a3;a0:H	8(G),I;A(I)(F*1),I;M	I,I;T	a1;A$1,F;U	a3;a1:H	12(G),I;A(I)(F*1),I;M	I,I;T	a2;A$1,F;U	a3;a2:P$16,G;A(G)(F*1),F;M	F,F;AU	CL;R	CL,F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn18376(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
A$1087,I;B E,(Z);A I,8a;L ·gcasmFwdFn19055(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0
A	l3+20(FP),I
A$-1,N;Q	J,J;A	E,G;B	F,E;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17141(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l4+24(FP),F
M	F,F;V	a1;A$1087,I;B E,(Z);A I,8a;L ·gcasmFwdFn19055(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0
A	l4+24(FP),I
A$-1,N;Q	J,J;A	E,G;B	F,E;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17141(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:A$3,E
A E,r0+32(FP)
O

TEXT ·Fn18380(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
A$1088,I;B E,(Z);A I,8a;L ·gcasmFwdFn19055(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0
A	l3+20(FP),I
A$-1,N;Q	J,J;A	E,G;B	F,E;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17141(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l4+24(FP),F
M	F,F;V	a1;A$1088,I;B E,(Z);A I,8a;L ·gcasmFwdFn19055(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0
A	l4+24(FP),I
A$-1,N;Q	J,J;A	E,G;B	F,E;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17141(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:A$3,E
A E,r0+32(FP)
O

TEXT ·Fn18429(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a3;B	32(E),J;H	92(I),N;A(N)(J*1),N;M	N,N;V	a1;B	64(E),J;C	N,N;f	J,N;w	a5;B	56(E),J;s$4,N;B(J)(N*1),S;B	8(J)(N*1),G;B	Ty0(SB),J;f	S,J;T	a4
B	E,m+0(FP)
A	I,l0+8(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;T	a0;M	E,E;T	a2;B	32(F),J
A	l0+8(FP),I
U	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:H	12(I),F;A(F)(J*1),E;a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O
a4:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a5:L	Tbnd(SB);l	E,E

TEXT ·Fn18439(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	36(I),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),I;f	S,I;T	a2
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn18472(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a1
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;A	I,G;B	G,56a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn19057(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,I
A	l0+8(FP),N
B	F,E;A$2,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn19044(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a1;B	32(G),F;B	56a,J;A(J)(F*1),I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn19058(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,I
A	l0+8(FP),N
B	F,E;A$2,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn19044(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn18490(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	84(F),G;d	32(E),G;A(G),J;H	1(J),S;A	S,(G);M	J,J;AT	a0;Q	E,E;U	a3;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	F,N;A$6,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18579(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;T	a3;B	G,E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn19369(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:Q	E,E;a3:
A E,r0+16(FP)
O

TEXT ·Fn18582(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	80(F),G;d	32(E),G;A(G),J;H	1(J),S;A	S,(G);M	J,J;AT	a0;Q	E,E;U	a4;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	F,N;A$116,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18579(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a1;A$1,E;U	a4;a1:B	G,E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn18226(SB)
B	m+0(FP),F
K	40(F),$0;V	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:Q	E,E;a4:
A E,r0+16(FP)
O

TEXT ·Fn18588(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a3
B	E,m+0(FP)
B	32(E),G;H	48(I),J;A(J)(G*1),J;M	J,J;T	a0;A	I,J;A(J)(G*1),G;A	G,44a;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn18586(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;A	44a,F;K	E,F;AU	CL;R	CL,E
A E,r0+16(FP)
O
a0:A	J,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18436(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn18603(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(G)(F*1),G;M	G,G;T	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B	F,40a;B E,(Z);A I,8a;L ·gcasmFwdFn19060(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),G;B	40a,J;A	E,(G)(J*1);M	E,E;T	a2;B	F,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn19061(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),F;B	40a,G;A	E,(F)(G*1);a2:
O

TEXT ·Fn18618(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	4(I),S;A	I,Y;d	J,Y;C(Y),Y;B	64(E),W;A(J)(S*1),F;f	W,Y;w	a3;B	56(E),J;s$4,Y;B(J)(Y*1),S;B	8(J)(Y*1),G;B	Ty2(SB),I;f	S,I;T	a2
B	E,m+0(FP)
B(G),J;A	N,I;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn1867(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn13600(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),I
H-16(I),G;A	G,J;A(F)(J*1),F;M	F,F;V	a0;A	G,44a;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn16180(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	44a,I;B E,(Z);A I,8a;L ·gcasmFwdFn446(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
a0:P$-40,I;B E,(Z);A I,8a;L ·gcasmFwdFn1857(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn18670(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;M	F,F;V	a0;A	I,G;A(E)(G*1),G;A	F,F;A	G,(E)(F*1);a0:M	N,N;V	a1;H	4(I),F;A(F)(E*1),F;A	N,G;A	F,(E)(G*1);a1:M	J,J;V	a2;H	8(I),F;A(F)(E*1),F;A	J,G;A	F,(E)(G*1);a2:
O

TEXT ·Fn18676(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;M	F,F;V	a0;H	16(I),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);a0:M	N,N;V	a1;H	20(I),F;A(F)(E*1),F;A	N,G;A	F,(E)(G*1);a1:M	J,J;V	a2;H	24(I),F;A(F)(E*1),F;A	J,G;A	F,(E)(G*1);a2:
O

TEXT ·Fn1874(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(J)(G*1),J;M	J,J;V	a0;A	J,J;A(J)(G*1),G;M	G,G;V	a0;A	I,N;A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1735(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;Q	E,E
A E,r0+16(FP)
O
a0:A$11,I;A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn1428(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:A$-1,E
A E,r0+16(FP)
O

TEXT ·Fn18785(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$4,I;A(I)(G*1),I;M	I,I;T	a0;Q	F,F;U	a4;a0:A	I,J;A(G)(J*1),J;K	J,F;AT	a1;Q	F,F;U	a4;a1:M	F,F;y	a2;Q	F,F;U	a4;a2:K	J,F;AT	a3;Q	F,F;U	a4;a3:P$4,I;A(I)(G*1),I;H(I)(F*4),F;A	F,F;A(G)(F*1),F;a4:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn18832(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);d	·_consts+1320(SB),J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;A	F,N;Q	F,F;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn18855(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18856(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;T	a0;Q	E,E
A E,r0+24(FP)
O
a0:B	32(G),F
A	l0+8(FP),G
H	12(G),I
A	l1+12(FP),J
P	J,(F)(I*1);P$8,G;P	J,(F)(G*1);A$1,E
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn18875(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	F,F;U	a2;a0:B	32(E),G;H	20(I),J;A(J)(G*1),J;M	J,J;V	a1;P$12,I;A(I)(G*1),I;H	12(J),N;A	F,F;k(G)(N*1),I;A	I,(G)(F*1);M	J,J;a1:AF	CL;R	CL,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn18888(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);M	I,I;T	a0;M	F,F;V	a4;M	N,N;V	a4;B	32(E),G;A	F,S;A(S)(G*1),G;M	G,G;V	a4
A	N,l2+16(FP)
A	J,l3+20(FP)
U	a3;a0:A	N,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18879(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O
a2:
A	l2+16(FP),N
A	J,F;a3:A	F,60a;A	N,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;V	a5
B	m+0(FP),E
B	32(E),G;A	60a,J;P$20,J;A	J,N;A(N)(G*1),G;M	G,G;T	a2
A	l3+20(FP),J
a4:Q	F,F;U	a6;a5:
B	m+0(FP),E
A	l3+20(FP),J
A	60a,F;a6:M	F,F;V	a7;A	F,I;A	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18897(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+24(FP)
O
a7:A$1,E
A E,r0+24(FP)
O

TEXT ·Fn18889(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);M	I,I;T	a0;M	F,F;V	a4;M	N,N;V	a4;B	32(E),G;A	F,S;A(S)(G*1),G;M	G,G;V	a4
A	N,l2+16(FP)
A	J,l3+20(FP)
U	a3;a0:A	N,F;A	J,N;Q	J,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn18885(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O
a2:
A	l2+16(FP),N
A	J,F;a3:A	F,60a;A	N,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;V	a5
B	m+0(FP),E
B	32(E),G;A	60a,J;P$20,J;A	J,N;A(N)(G*1),G;M	G,G;T	a2
A	l3+20(FP),J
a4:Q	F,F;U	a6;a5:
B	m+0(FP),E
A	l3+20(FP),J
A	60a,F;a6:M	F,F;V	a7;A	F,I;A	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18915(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+24(FP)
O
a7:A$1,E
A E,r0+24(FP)
O

TEXT ·Fn18890(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
c	AL,(E);M	I,I;T	a0;M	F,F;V	a4;M	N,N;V	a4;B	32(E),G;A	F,Y;A(Y)(G*1),G;M	G,G;V	a4
A	N,l2+16(FP)
A	J,l3+20(FP)
A	S,l4+24(FP)
U	a3;a0:A	N,F;A	J,N;A	S,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn18886(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+32(FP)
O
a1:Q	E,E
A E,r0+32(FP)
O
a2:
A	l2+16(FP),N
A	J,F;a3:A	F,60a;A	N,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;V	a5
B	m+0(FP),E
B	32(E),G;A	60a,J;P$20,J;A	J,S;A(S)(G*1),G;M	G,G;T	a2
A	l3+20(FP),J
A	l4+24(FP),S
a4:Q	F,F;U	a6;a5:
B	m+0(FP),E
A	l3+20(FP),J
A	l4+24(FP),S
A	60a,F;a6:M	F,F;V	a7;A	F,I;A	J,F;A	S,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18917(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+32(FP)
O
a7:A$1,E
A E,r0+32(FP)
O

TEXT ·Fn18891(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);M	I,I;T	a0;M	F,F;V	a4;M	N,N;V	a4;B	32(E),G;A	F,S;A(S)(G*1),G;M	G,G;V	a4
A	N,l2+16(FP)
A	J,l3+20(FP)
U	a3;a0:A	N,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18882(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O
a2:
A	l2+16(FP),N
A	J,F;a3:A	F,60a;A	N,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;V	a5
B	m+0(FP),E
B	32(E),G;A	60a,J;P$20,J;A	J,N;A(N)(G*1),G;M	G,G;T	a2
A	l3+20(FP),J
a4:Q	F,F;U	a6;a5:
B	m+0(FP),E
A	l3+20(FP),J
A	60a,F;a6:M	F,F;V	a7;A	F,I;A	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18910(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;Aq	CL;R	CL,E
A E,r0+24(FP)
O
a7:A$1,E
A E,r0+24(FP)
O

TEXT ·Fn18914(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,76a;H-16(G),Y;H-4(G),W;d	32(E),W;A	Y,80(E);A	N,(W);H-4(G),N;A$5,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn18913(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	76a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn18957(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
A	I,G;d	32(E),G;A(G),I;A$9131519,F;A$252,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),J
P$4,J;A(G)(J*1),I;A$9131519,F;A$253,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A$9131519,F;A$254,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn18972(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
M	I,I;V	a4
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,N;A$1,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18961(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;y	a0;Q	E,E;U	a3;a0:V	a1;A$1,E;U	a3;a1:B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn18962(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn19047(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;A	I,G;A(G)(E*1),G;A	F,J;A(E)(J*1),J;K	J,G;T	a0;H	4(F),G;A(G)(E*1),J;H	1(J),N;A	N,(E)(G*1);P$8,F;A(F)(E*1),F;H(F)(J*4),F;A	F,F;A	I,(E)(F*1);a0:
O

TEXT ·Fn19168(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	8(I),G;d	32(E),G;A(G),I;A	I,60a;A$-1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn19807(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;y	a0;Q	E,E;U	a2;a0:A	60a,I;A	E,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19808(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;A	E,I;Q	F,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19816(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:
A E,r0+16(FP)
O

TEXT ·Fn19227(SB),$72-24
D
B m+0(FP),E
B l0+8(FP),I
C l1+16(FP),F
C l2+20(FP),N
c	AL,(E);A	F,I;A$12,F;A$9118368,N;A$627,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn18843(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a1;A	E,56a;B	32(G),F;H	4(E),J;A	J,60a;A(F)(J*1),I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn19434(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),G;A	60a,J;A	E,(G)(J*1);B	F,E
A	l2+20(FP),I
A	56a,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn19286(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$5,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18739(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a0;Q	F,F;U	a2;a0:B	32(G),F;A	E,G;A(F)(G*1),G;A(F)(G*1),G;K	G,$1;T	a1;H	4(E),G;A(F)(G*1),F;U	a2;a1:Q	F,F;a2:A	F,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn19295(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	28(I),G;A(G)(F*1),G;H	32(I),J;A(J)(F*1),J;K	J,G;AB	a0;H	4(I),J;A(J)(F*1),J;P$16,I;A(I)(F*1),F;K	F,J;A$0,F;BC	G,F;U	a1;a0:Q	F,F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn19378(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;M	F,F;V	a0;H	36(I),G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);a0:M	N,N;V	a1;H	40(I),F;A(F)(E*1),F;A	N,G;A	F,(E)(G*1);a1:M	J,J;V	a2;H	44(I),F;A(F)(E*1),F;A	J,G;A	F,(E)(G*1);a2:
O

TEXT ·Fn19393(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn17305(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$4,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn17305(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$8,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn17305(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$12,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn17305(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A$9124828,F;A$19,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn19432(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	16(I),J;A(G)(J*1),E;K	F,E;V	a0;A	I,N;A(G)(N*1),N;K	N,$2;Am	a0;P$8,I;A$0,(G)(I*1);a0:A	F,(G)(J*1)
A E,r0+16(FP)
O

TEXT ·Fn19453(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a3;a0:M	F,F;y	a1;Q	F,F;U	a3;a1:B	32(E),G;A	I,J;A(G)(J*1),J;K	J,F;AT	a2;Q	F,F;U	a3;a2:P$4,I;A(I)(G*1),I;H(I)(F*4),F;A	F,F;A(G)(F*1),F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn19475(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a2
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9129079,I;A$413,F;A$8676938,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$44,I;A$786690,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(E),F;H	44(I),G;A(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn19496(SB),$80-8
D
B m+0(FP),E
c	AL,(E);A$14,I;Q	F,F;A$11949,N;A$11950,J;A$11951,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn18783(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:B	32(G),F;B	·_consts+1328(SB),G;n$1,(F)(G*1);B	·_consts+1336(SB),G;A	E,(F)(G*1)
O

TEXT ·Fn19498(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;A	N,S;A(G)(S*1),I;M	I,I;V	a0
B	E,m+0(FP)
B	S,56a;A$8,F;A$9127807,N;A$74,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn18843(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),F;B	56a,G;A	E,(F)(G*1);M	E,E;V	a0;A$1,E;U	a1;a0:Q	E,E;a1:
A E,r0+32(FP)
O
a2:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn19591(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;A	F,F;A(F)(G*1),F;K	I,$1;V	a2;K	I,$3;T	a0
B	E,m+0(FP)
P$8,F;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn19982(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:A$1,E
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O
a2:P$8,F;A$0,(G)(F*1);A$1,E
A E,r0+24(FP)
O

TEXT ·Fn1962(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),N
c	AL,(E);Al	F,F;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),G;U	a2;a0:
O
a1:B	32(E),J;AQ-1(G),F;A	52a,N;P$16,N
A	l0+8(FP),I
B	J,G;a2:A	N,52a;B	F,56a;A	I,J;A(G)(J*1),I;A	N,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1955(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	56a,G;f	G,$1;T	a1;U	a0;a3:
O

TEXT ·Fn19625(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	F,G;d	32(E),G;A(G),F;A	N,I;A	J,N;A$8557655,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn19626(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a2;B	32(G),S
A	l1+12(FP),Y
P$4,Y;A(S)(Y*1),F;B	G,E
A	l2+16(FP),I
A	l3+20(FP),N
A$8555279,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn19626(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+24(FP)
O
a1:
A E,r0+24(FP)
O
a2:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn1973(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),I;H	24(I),J;A(J)(F*1),N;M	N,N;V	a0
B	E,m+0(FP)
B	G,40a;H-1(N),G;A	G,(F)(J*1);B E,(Z);A I,8a;L ·gcasmFwdFn1939(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;B	40a,G;A	E,(F)(G*1);a0:
O
a1:
O

TEXT ·Fn19791(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),F;M	E,E;V	a1
A	l0+8(FP),G
A	G,I;R(I)(F*1),I;M	I,I;V	a0;H	1(G),J;H-1(E),N
A	l1+12(FP),S
U	a6;a0:Q	I,I
A	l1+12(FP),J
U	a4;a1:Q	G,G;a2:M	G,G;T	a3
A	l0+8(FP),I
P	E,I;A	I,I;R(I)(F*1),F;K	F,$46;AF	BL;R	BL,G;M	F,F;AF	CL;R	CL,F;u	F,G;a3:A	G,E
A E,r0+16(FP)
O
a4:A	J,J;R(J)(F*1),J;k	J,I;A	I,G;U	a2;a5:AA	J;AI	N;a6:A	S,Y;R(Y)(F*1),Y;K	I,Y;T	a7;M	Y,Y;V	a7;M	N,N;V	a7;A	J,I;R(I)(F*1),I;AA	S;M	I,I;T	a5;Q	I,I;a7:A	S,J;U	a4

TEXT ·Fn19815(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a2
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9120913,I;A$417,F;A$8520313,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$11,I;A$786690,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(E),F;A	I,G;A(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn19834(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
M	F,F;T	a0;Q	F,F;U	a4;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
A	J,l3+20(FP)
A$27911152,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19854(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a1;Q	F,F;U	a4;a1:A	E,I;A$1,F
A	l1+12(FP),N
A	F,J
A	l2+16(FP),S
A	l3+20(FP),Y
B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn19845(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+24(FP)
O
a3:M	E,E;Aq	CL;R	CL,F;a4:A	F,E
A E,r0+24(FP)
O

TEXT ·Fn19835(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
M	F,F;T	a0;Q	F,F;U	a4;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A$27911104,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19854(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a1;Q	F,F;U	a4;a1:A	E,I;A$2,F
A	l1+12(FP),N
A$1,J;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn19846(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:M	E,E;Aq	CL;R	CL,F;a4:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn19836(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
M	F,F;T	a0;Q	F,F;U	a4;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
A	J,l3+20(FP)
A$27911200,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19854(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a1;Q	F,F;U	a4;a1:A	E,I;A$3,F
A	l1+12(FP),N
Q	J,J
A	l2+16(FP),S
A	l3+20(FP),Y
B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn19845(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+24(FP)
O
a3:M	E,E;AF	CL;R	CL,F;a4:A	F,E
A E,r0+24(FP)
O

TEXT ·Fn19891(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a1
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;A	I,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn19889(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),G
A	l0+8(FP),J
H	4(J),N;A(N)(G*1),I;M	I,I;V	a0;H	24(I),N;A$12236,(G)(N*1);a0:A$12237,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19451(SB)
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),I
A$9131921,F;A$186,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;a1:
O
a2:
O

TEXT ·Fn19895(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,J;A(G)(J*1),J;M	J,J;V	a0;A	J,J;R(G)(J*1),G;Ad$3,G;AK	a0
B	E,m+0(FP)
A$9132025,F;A$625,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn19935(SB),$64-12
D
B m+0(FP),E
c	AL,(E);A$88,I;A$9126223,F;A$356,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	36(E),G;A$-1,(F)(G*1);H	28(E),G;B$-4294967296,I;B	I,(F)(G*1);a0:
A E,r0+8(FP)
O
a1:Q	E,E
A E,r0+8(FP)
O

TEXT ·Fn19970(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;A	F,F;A(F)(G*1),F;M	F,F;V	a1;K	I,$5;T	a1;P$24,F;A(F)(G*1),F;M	F,F;V	a1;H	16(F),I;A(I)(G*1),J;K	J,$12263;V	a0;A	F,J;A(J)(G*1),J;K	J,$2;Am	a0;P$8,F;A$0,(G)(F*1);a0:A$12263,(G)(I*1);a1:A$1,E
A E,r0+24(FP)
O

TEXT ·Fn20018(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);K	I,$1;V	a0;A$1,E;U	a3;a0:
B	E,m+0(FP)
B	32(E),G;A	F,F;A(G)(F*1),F;A	F,28a;B E,(Z);L ·gcasmFwdFn19435(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),F;M	E,E;V	a1;H	24(E),G;A$12288,(F)(G*1);a1:A	28a,G;P$24,G;A	E,(F)(G*1);M	E,E;V	a2;A$1,E;U	a3;a2:Q	E,E;a3:
A E,r0+24(FP)
O
a4:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn20146(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$376,I;A$9126805,F;A$28,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	108(E),G;A$24403520,(F)(G*1);H	16(E),G;A$-1,(F)(G*1);H	4(E),G;B$51539607560,I;B	I,(F)(G*1);H	12(E),G;A$16,(F)(G*1);A	E,G;R(F)(G*1),I;u$225,I;n	BL,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20148(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	E,E;U	a2;a0:
B	E,m+0(FP)
A$376,F;A$9126805,N;A$44,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn18843(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a1;Q	E,E;U	a2;a1:B	32(G),F;H	100(E),G;H	128(E),I;A	I,(F)(G*1);a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20150(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$376,I;A$9126805,F;A$28,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	108(E),G;A$24403520,(F)(G*1);H	16(E),G;A$-1,(F)(G*1);H	4(E),G;B$51539607560,I;B	I,(F)(G*1);H	12(E),G;A$24,(F)(G*1);A	E,G;R(F)(G*1),I;u$225,I;n	BL,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20152(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$376,I;A$9126805,F;A$28,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	108(E),G;A$24403520,(F)(G*1);H	16(E),G;A$-1,(F)(G*1);H	4(E),G;B$51539607560,I;B	I,(F)(G*1);H	12(E),G;A$32,(F)(G*1);A	E,G;R(F)(G*1),I;u$225,I;n	BL,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20160(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	I,G;d	32(E),G;R(G),G;AG$2,G;u$14,G;P$2,G;K	N,G;V	a0;Q	E,E;U	a1;a0:
A	N,l2+16(FP)
H	16(I),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
A	l2+16(FP),E
a1:
A E,r0+24(FP)
O

TEXT ·Fn20164(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$904,I;A$9126598,F;A$28,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	F,F;U	a1;a0:A	E,60a;B	32(G),F;H	20(E),J;A$-1,(F)(J*1);A	E,J;A$6,(F)(J*1);H	8(E),J;B$-4294967284,N;B	N,(F)(J*1);H	204(E),J;A$24404032,(F)(J*1);H	4(E),J;A$16,(F)(J*1);H	52(E),J;R(F)(J*1),N;AR$2,N;n	DIB,(F)(J*1);B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn2675(SB);C 16a,E;A	60a,F;H	200(F),G
B	m+0(FP),J
d	32(J),G;A	E,(G);a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20168(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$904,I;A$9126598,F;A$28,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	F,F;U	a1;a0:A	E,60a;B	32(G),F;H	20(E),J;A$-1,(F)(J*1);A	E,J;A$6,(F)(J*1);H	8(E),J;B$-4294967284,N;B	N,(F)(J*1);H	204(E),J;A$24404032,(F)(J*1);H	4(E),J;A$24,(F)(J*1);H	52(E),J;R(F)(J*1),N;AR$2,N;n	DIB,(F)(J*1);B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn2675(SB);C 16a,E;A	60a,F;H	200(F),G
B	m+0(FP),J
d	32(J),G;A	E,(G);a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20170(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$904,I;A$9126598,F;A$28,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	F,F;U	a1;a0:A	E,60a;B	32(G),F;H	20(E),J;A$-1,(F)(J*1);A	E,J;A$6,(F)(J*1);H	8(E),J;B$-4294967284,N;B	N,(F)(J*1);H	204(E),J;A$24404032,(F)(J*1);H	4(E),J;A$32,(F)(J*1);H	52(E),J;R(F)(J*1),N;AR$2,N;n	DIB,(F)(J*1);B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn2675(SB);C 16a,E;A	60a,F;H	200(F),G
B	m+0(FP),J
d	32(J),G;A	E,(G);a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20208(SB),$72-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
M	Y,Y;V	a0;A$12432,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn20206(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
O
a0:A$12492,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn20207(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn20336(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$392,I;A$9126909,F;A$25,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	108(E),G;A$24415200,(F)(G*1);H	16(E),G;A$-1,(F)(G*1);H	4(E),G;B$51539607560,I;B	I,(F)(G*1);H	12(E),G;A$16,(F)(G*1);A	E,G;R(F)(G*1),I;u$225,I;n	BL,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20339(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$392,I;A$9126909,F;A$25,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	108(E),G;A$24415200,(F)(G*1);H	16(E),G;A$-1,(F)(G*1);H	4(E),G;B$51539607560,I;B	I,(F)(G*1);H	12(E),G;A$24,(F)(G*1);A	E,G;R(F)(G*1),I;u$225,I;n	BL,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20340(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$392,I;A$9126909,F;A$25,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	108(E),G;A$24415200,(F)(G*1);H	16(E),G;A$-1,(F)(G*1);H	4(E),G;B$51539607560,I;B	I,(F)(G*1);H	12(E),G;A$32,(F)(G*1);A	E,G;R(F)(G*1),I;u$225,I;n	BL,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20344(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$928,I;A$9126702,F;A$23,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	F,F;U	a1;a0:A	E,60a;B	32(G),F;H	20(E),J;A$-1,(F)(J*1);A	E,J;A$6,(F)(J*1);H	8(E),J;B$-4294967284,N;B	N,(F)(J*1);H	204(E),J;A$24415608,(F)(J*1);H	4(E),J;A$16,(F)(J*1);H	52(E),J;R(F)(J*1),N;AR$2,N;n	DIB,(F)(J*1);B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn2675(SB);C 16a,E;A	60a,F;H	200(F),G
B	m+0(FP),J
d	32(J),G;A	E,(G);a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20347(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$928,I;A$9126702,F;A$23,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	F,F;U	a1;a0:A	E,60a;B	32(G),F;H	20(E),J;A$-1,(F)(J*1);A	E,J;A$6,(F)(J*1);H	8(E),J;B$-4294967284,N;B	N,(F)(J*1);H	204(E),J;A$24415608,(F)(J*1);H	4(E),J;A$24,(F)(J*1);H	52(E),J;R(F)(J*1),N;AR$2,N;n	DIB,(F)(J*1);B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn2675(SB);C 16a,E;A	60a,F;H	200(F),G
B	m+0(FP),J
d	32(J),G;A	E,(G);a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20348(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$928,I;A$9126702,F;A$23,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	F,F;U	a1;a0:A	E,60a;B	32(G),F;H	20(E),J;A$-1,(F)(J*1);A	E,J;A$6,(F)(J*1);H	8(E),J;B$-4294967284,N;B	N,(F)(J*1);H	204(E),J;A$24415608,(F)(J*1);H	4(E),J;A$32,(F)(J*1);H	52(E),J;R(F)(J*1),N;AR$2,N;n	DIB,(F)(J*1);B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn2675(SB);C 16a,E;A	60a,F;H	200(F),G
B	m+0(FP),J
d	32(J),G;A	E,(G);a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20383(SB),$72-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
M	Y,Y;V	a0;A$12720,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn20206(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
O
a0:A$12721,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn20207(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn20398(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	80(I),G;R(F)(G*1),G;Ad$2,G;AK	a0;A	I,G;B(G)(F*1),G;H	160(I),J;B	G,(F)(J*1);H	8(I),G;B(G)(F*1),G;H	168(I),J;B	G,(F)(J*1);a0:H	240(I),G;A$0,(F)(G*1);A$1,E
A E,r0+16(FP)
O

TEXT ·Fn20441(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$240,I;A$9126961,F;A$25,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	108(E),G;A$24430032,(F)(G*1);H	16(E),G;A$-1,(F)(G*1);H	4(E),G;B$51539607560,I;B	I,(F)(G*1);H	12(E),G;A$16,(F)(G*1);A	E,G;R(F)(G*1),I;u$225,I;n	BL,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20448(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$776,I;A$9126754,F;A$25,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	F,F;U	a1;a0:A	E,60a;B	32(G),F;H	20(E),J;A$-1,(F)(J*1);A	E,J;A$6,(F)(J*1);H	8(E),J;B$-4294967284,N;B	N,(F)(J*1);H	204(E),J;A$24430184,(F)(J*1);H	4(E),J;A$16,(F)(J*1);H	52(E),J;R(F)(J*1),N;AR$2,N;n	DIB,(F)(J*1);B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn2675(SB);C 16a,E;A	60a,F;H	200(F),G
B	m+0(FP),J
d	32(J),G;A	E,(G);a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20454(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$416,I;A$9122646,F;A$80,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	112(E),G;A$24430440,(F)(G*1);H	56(E),G;A$65537,(F)(G*1);H	64(E),G;A$16,(F)(G*1);H	60(E),G;A$32,(F)(G*1);H	68(E),G;A$1,(F)(G*1);H	80(E),G;R(F)(G*1),I;AR$1,I;n	BL,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2046(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;P$-8,I;A	I,I;A(I)(G*1),I;A	I,J;A(J)(G*1),J;A	F,F;A	J,(G)(F*1);H	16(I),F;B(G)(F*1),F;Al	F,F;T	a0;A$32,E;U	a1;a0:A$8,E;a1:H(E)(I*1),F;A	F,F;B(G)(F*1),F;A	N,I;A	F,(G)(I*1);Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn20472(SB),$72-52
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B l5+32(FP),Y
C l6+40(FP),W
c	AL,(E);A$520,I;A$9125554,F;A$30,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;V	a1;B	32(G),F
B	l5+32(FP),J
Ad$9,J;AK	a0;H	80(E),N;R(F)(N*1),S;AR$64,S;n	R8B,(F)(N*1);a0:H	112(E),N
A	l6+40(FP),S
A	S,(F)(N*1);H	56(E),N
A	l1+12(FP),S
A	S,(F)(N*1);H	64(E),N
A	l4+24(FP),S
AG$3,S;A	S,(F)(N*1);H	60(E),N
A	l2+16(FP),S
AG$3,S;A	S,(F)(N*1);H	68(E),N
A	l3+20(FP),S
AG$3,S;A	S,(F)(N*1);H	80(E),N;R(F)(N*1),S;AG$3,J;u$32,J;AR	S,J;AR$1,J;n	SIB,(F)(N*1)
A	l0+8(FP),I
M	I,I;V	a2;A	E,60a;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn2675(SB);C 16a,E;A	60a,F;H	120(F),G
B	m+0(FP),J
d	32(J),G;A	E,(G);A	F,E;U	a2;a1:Q	E,E;a2:
A E,r0+48(FP)
O
a3:Q	E,E
A E,r0+48(FP)
O

TEXT ·Fn20533(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),G;H	92(I),J;A(G)(J*1),J;M	J,J;V	a0
B	E,m+0(FP)
H	88(I),J;A	J,52a;A(G)(J*1),I;A$9125473,F;A$145,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),E;A	52a,F;B$0,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn20577(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$152,I;A$9120355,F;A$192,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$152,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20588(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$296,I;A$9120355,F;A$193,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$296,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2060(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;M	F,F;T	a0
A	N,l2+16(FP)
H-8(I),F;A	F,F;B	F,48a;A(F)(G*1),I;B E,(Z);A I,8a;L ·Fn1973(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G;B	48a,J;A(J)(G*1),I
A	l2+16(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn1961(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
O
a0:B	·_consts+192(SB),J;A(J)(G*1),I;A$9029339,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1920(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn20625(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;B	G,48a;P$16,I;Q	F,F;A$76,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB)
A	l0+8(FP),G
H	8(G),J;B$1167088121787636990,S;B	48a,Y;B	S,(Y)(J*1);A	G,G;B$-1167088121787636991,J;B	J,(Y)(G*1);A$1,E
A E,r0+16(FP)
O

TEXT ·Fn2064(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;H-8(I),G;A	G,G;B	G,56a;A(G)(F*1),I;B E,(Z);A I,8a;L ·Fn1973(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),G;B	56a,J;A(G)(J*1),J
A	l1+12(FP),S
H	8(S),Y;R(G)(Y*1),Y;A(J)(G*1),I;K	Y,$10;T	a0;A	S,J;A(J)(G*1),F;P$8,F;U	a1;a0:A	S,F;a1:Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1956(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:
O
a3:
O

TEXT ·Fn2065(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H-8(I),J;A	J,J;A(G)(J*1),J;H	8(F),S;R(G)(S*1),S;A(J)(G*1),I;K	S,$10;T	a0;A	F,J;A(J)(G*1),F;P$8,F;a0:
B	E,m+0(FP)
M	N,N;AF	DL;R	DL,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1945(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:
A E,r0+24(FP)
O

TEXT ·Fn20671(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;H	8(I),G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn17981(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
P$12,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn17981(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn20670(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
A$9118877,F;A$144,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn20672(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M$3,F;T	a0;Q	E,E;U	a3;a0:B	32(E),G;H	144(I),J;A(J)(G*1),J;M	J,J;T	a1;Q	E,E;U	a3;a1:Ad$0,F;AK	a2;H	148(I),F;A(F)(G*1),F;M	F,F;T	a2;Q	E,E;U	a3;a2:A$1,E;a3:
A E,r0+16(FP)
O

TEXT ·Fn20719(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
M$7,F;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
P$80,I;A	I,52a;A$128,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
B	m+0(FP),E
A	l0+8(FP),I
A	52a,F;a0:A$1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn20716(SB)
O

TEXT ·Fn20723(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$96,I;A$9120449,F;A$287,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$96,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20731(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$112,I;A$9120449,F;A$294,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$112,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20740(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$112,I;A$9120449,F;A$301,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$112,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20746(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$112,I;A$9120449,F;A$307,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$112,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20752(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$216,I;A$9120449,F;A$313,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$216,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20761(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$216,I;A$9120449,F;A$320,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$216,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20767(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$216,I;A$9120449,F;A$327,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$216,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20773(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$216,I;A$9120449,F;A$334,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$216,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20792(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$400,I;A$9120309,F;A$528,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$400,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2080(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-8,E;A	E,E;A(G)(E*1),E;P$8,E;B(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn20828(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;H	392(I),S;A(G)(S*1),S;M	S,S;T	a0;Q	E,E;U	a3;a0:M	J,J;T	a1;A$1,E;U	a2;a1:
B	E,m+0(FP)
A	N,l2+16(FP)
A	J,l3+20(FP)
A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn20784(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),G
A	l3+20(FP),J
A	l2+16(FP),N
a2:M	N,N;V	a3;A	N,F;A	J,(G)(F*1);a3:
A E,r0+24(FP)
O
a4:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn20862(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	24(F),G;B(E)(G*1),G;H	24(I),J;B	G,(E)(J*1);H	16(F),G;B(E)(G*1),G;H	16(I),J;B	G,(E)(J*1);H	8(F),G;B(G)(E*1),G;H	8(I),J;B	G,(E)(J*1);A	F,F;B(E)(F*1),F;A	I,G;B	F,(E)(G*1)
O

TEXT ·Fn20897(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M$3,F;T	a0;Q	E,E;U	a3;a0:B	32(E),G;H	128(I),J;A(J)(G*1),J;M	J,J;T	a1;Q	E,E;U	a3;a1:Ad$0,F;AK	a2;H	140(I),F;A(F)(G*1),F;M	F,F;T	a2;Q	E,E;U	a3;a2:A$1,E;a3:
A E,r0+16(FP)
O

TEXT ·Fn20930(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24450784,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20937(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24450888,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20939(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24450940,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2094(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-8,E;A	E,E;A(E)(G*1),E;P$32,E;B(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn20941(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24450992,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20942(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451044,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20943(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451096,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20944(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451148,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20945(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451200,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20946(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451252,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20947(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451304,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20948(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451356,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20950(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451408,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20951(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451460,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20952(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451512,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20953(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451564,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20955(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451616,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20956(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451668,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20957(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451720,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20958(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451772,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20959(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451824,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20960(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451876,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20961(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451928,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20962(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24451980,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20963(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452032,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20964(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452084,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20965(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452136,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20966(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452188,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20967(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452240,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20968(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452292,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20969(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452344,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20970(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452396,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20971(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452448,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20972(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452500,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20973(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452552,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20974(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452604,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20975(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452656,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20976(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452708,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20977(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452760,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20978(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452812,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20979(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452864,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20980(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452916,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20981(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24452968,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20982(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453020,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20983(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453072,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20984(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453124,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20985(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453176,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20986(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453364,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20987(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453416,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20988(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453468,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20989(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453520,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20990(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453572,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20991(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453624,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20992(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453676,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20993(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453728,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20994(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453780,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20995(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453832,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20996(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453884,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20997(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453936,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20998(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24453988,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn20999(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454040,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21001(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454092,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21002(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454144,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21003(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454196,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21004(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454248,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21005(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454300,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21006(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454352,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21007(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454404,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21008(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454456,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21009(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$272,I;A$9118978,F;A$165,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24454508,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21018(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$32,I;A(I)(G*1),I;P$260,F;A(F)(G*1),F;P$12,F;A(F)(G*1),F;Ad$2,I;AK	a0;K	F,$1172;AU	DL;R	DL,E;K	F,$408;AU	CL;R	CL,F;AR	F,E
A E,r0+16(FP)
O
a0:K	F,$1172;AF	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn21057(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$12,I;A$9119092,F;A$66,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	4(E),G;A$24454752,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21061(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$12,I;A$9119092,F;A$66,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	4(E),G;A$24454780,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21068(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$268,I;A$9119035,F;A$73,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24455344,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21075(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$268,I;A$9119035,F;A$73,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	260(E),G;A$24455416,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2108(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),F;A(F)(G*1),F;P$-8,F;A	F,F;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn1994(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$776,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn21083(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);P$16,I;B E,(Z);A I,8a;L ·gcasmFwdFn18937(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$12,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn18028(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),J
P$40,J;A(J)(G*1),I;A$9118415,F;A$1147,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A$9118415,F;A$1148,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn2116(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-8,E;A	E,E;A(G)(E*1),E;A(E)(G*1),E;P$16,E;A(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn2131(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-8,E;A	E,E;A(G)(E*1),E;A(E)(G*1),E;P$12,E;A(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn2132(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(J)(G*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-8,E;A	E,E;A(G)(E*1),E;A(E)(G*1),E;P$12,E;A(E)(G*1),E;P$8,F;M	E,E;A$3,E;A$2,I;v	I,E;A	E,(G)(F*1)
O

TEXT ·Fn2135(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),F;A(F)(G*1),F;P$-8,F;A	F,F;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn2016(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$776,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn21463(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;U	a1;a0:P$8,I;a1:A	I,G;A(G)(F*1),G;M	G,G;V	a2;K	G,$42;T	a0;H	4(I),G;A	G,G;A(G)(F*1),E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21471(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$40,I;A$9129468,F;A$98,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a4;M	E,E;V	a2;B	32(G),F
A	l0+8(FP),G
M	G,G;T	a0;Q	G,G;U	a1;a0:P$4,G;A(F)(G*1),G;a1:H	16(E),I;A$0,(F)(I*1);A	E,I;A	G,(F)(I*1);U	a3;a2:Q	E,E;a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21504(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	F,F;T	a0;Q	E,E;U	a2;a0:M	I,I;T	a1;Q	E,E;U	a2;a1:
B	E,m+0(FP)
B	32(E),G;H	4(F),J;AA(G)(J*1);H	8(I),J;A	F,(G)(J*1);H	4(I),J;A(G)(J*1),I;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn18404(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;a2:
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn21510(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9284550,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18405(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18409(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18407(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn21511(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9284550,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18405(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18408(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18407(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn21513(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9286569,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18405(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18409(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18407(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn21514(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9286569,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18405(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18408(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18407(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn21516(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9186290,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18405(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18409(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18407(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn21517(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9186290,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18405(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18408(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18407(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn2162(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),F;A(F)(G*1),F;P$-8,F;A	F,F;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn1999(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$776,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn21670(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$76,I;A$9131015,F;A$351,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	72(E),G;A$1,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21680(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$40,I;A$9126502,F;A$197,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;V	a2;B	32(G),F
A	l0+8(FP),G
M	G,G;T	a0;Q	G,G;U	a1;a0:P$4,G;A(F)(G*1),G;a1:H	16(E),I;A$1,(F)(I*1);H	8(E),I;A	G,(F)(I*1);a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21696(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$40,I;A$9126375,F;A$161,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;V	a2;B	32(G),F
A	l0+8(FP),G
M	G,G;T	a0;Q	G,G;U	a1;a0:P$4,G;A(F)(G*1),G;a1:H	16(E),I;A$1,(F)(I*1);H	8(E),I;A	G,(F)(I*1);a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21709(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$48,I;A$9126436,F;A$52,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	44(E),G;A$0,(F)(G*1);H	36(E),G;B$0,(F)(G*1);A	E,G;A$0,(F)(G*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21717(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$12,I;A$9126335,F;A$51,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;V	a2;B	32(G),F
A	l0+8(FP),G
M	G,G;T	a0;Q	G,G;U	a1;a0:P$4,G;A(F)(G*1),G;a1:H	4(E),I;B$0,(F)(I*1);A	E,I;A	G,(F)(I*1);a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn21724(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$12,I;A$9126541,F;A$100,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a4;M	E,E;V	a2;B	32(G),F
A	l0+8(FP),G
M	G,G;T	a0;Q	G,G;U	a1;a0:P$4,G;A(F)(G*1),G;a1:H	8(E),I;A$0,(F)(I*1);A	E,I;A	G,(F)(I*1);U	a3;a2:Q	E,E;a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2185(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-80,E;A	E,E;A(E)(G*1),E;P$4,E;A(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn21863(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),G;H	4(I),J;A(G)(J*1),S;H-1(S),Y;A	Y,(G)(J*1);K	S,$1;AT	a0
B	E,m+0(FP)
A$9121610,F;A$61,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn21865(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$8,I;A$9121610,F;A$36,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a4;M	E,E;V	a2;B	32(G),F;H	4(E),G;A$1,(F)(G*1)
A	l0+8(FP),G
M	G,G;T	a0;Q	G,G;U	a1;a0:P$4,G;A(F)(G*1),G;a1:A	E,I;A	G,(F)(I*1);U	a3;a2:Q	E,E;a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2187(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a3
O
a0:
A	F,l1+12(FP)
H	16(I),F;A(F)(G*1),I;A	I,48a;P$-80,I;A	I,52a;B E,(Z);A I,8a;L ·gcasmFwdFn1984(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),G;A	52a,J;A	J,J;A	48a,S;H-4(S),Y;R(G)(Y*1),Y;A(J)(G*1),I;K	Y,$1;T	a1;H-32(S),J;B(J)(G*1),J;B	·_consts+200(SB),Y;B	J,(G)(Y*1);H-40(S),J;B(J)(G*1),J;B	·_consts+208(SB),Y;B	J,(G)(Y*1);H-48(S),J;B(J)(G*1),J;B	·_consts+216(SB),Y;B	J,(G)(Y*1);H-56(S),J;B(J)(G*1),J;B	·_consts+224(SB),Y;B	J,(G)(Y*1);H-64(S),J;B(J)(G*1),J;B	·_consts+232(SB),Y;B	J,(G)(Y*1);H-72(S),J;B(J)(G*1),J;B	·_consts+240(SB),Y;B	J,(G)(Y*1);H-24(S),J;B(J)(G*1),J;B	·_consts+248(SB),Y;B	J,(G)(Y*1);H-16(S),J;B(J)(G*1),J;B	·_consts+256(SB),Y;B	J,(G)(Y*1);H-8(S),J;A(J)(G*1),J;B	·_consts+264(SB),S;A	J,(G)(S*1);A$1263,F;U	a2;a1:A$1262,F;a2:A	F,N
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn1988(SB)
B	m+0(FP),G
K	40(G),$0;V	a4;a3:
O
a4:
O

TEXT ·Fn2189(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-80,E;A	E,E;A(G)(E*1),E;P$8,E;A(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn21907(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
P$8,I;A$32,F;B E,(Z);A I,8a;A F,12a;L ·Fn18832(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G
A	l0+8(FP),J
P$4,J;A(G)(J*1),I;A$9121993,F;A$548,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
A$9121993,F;A$549,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn2192(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),F;A(G)(F*1),I;P$-80,I;B E,(Z);A I,8a;L ·gcasmFwdFn2011(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$776,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn21996(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,$4;V	a0;Q	I,I;U	a2;a0:B	32(E),F;A	I,G;A(G)(F*1),I;H	88(I),J;A(J)(F*1),J;u$61440,J;K	J,$4096;V	a1;Q	I,I;U	a2;a1:A$0,(F)(G*1);a2:A	I,E
A E,r0+16(FP)
O

TEXT ·Fn22013(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
P$12,I;A$96,F;B E,(Z);A I,8a;A F,12a;L ·Fn18832(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G
A	l0+8(FP),J
P$8,J;A(G)(J*1),I;A$9122042,F;A$430,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
A$9122042,F;A$431,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn22037(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$360,I;A$9127607,F;A$51,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	232(E),G;H	236(E),I;B$0,(F)(I*1);A	G,G;A$16842816,(F)(G*1);H	244(E),G;B$0,(F)(G*1);H	252(E),G;B$0,(F)(G*1);H	260(E),G;B$0,(F)(G*1);H	268(E),G;B$0,(F)(G*1);H	276(E),G;B$0,(F)(G*1);H	284(E),G;B$0,(F)(G*1);H	292(E),G;A$0,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn22038(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$360,I;A$9127607,F;A$67,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$360,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn22047(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$184,I;A$9127607,F;A$51,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F;H	120(E),G;H	124(E),I;B$0,(F)(I*1);A	G,G;A$16842784,(F)(G*1);H	132(E),G;B$0,(F)(G*1);H	140(E),G;B$0,(F)(G*1);H	148(E),G;A$0,(F)(G*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn22048(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$184,I;A$9127607,F;A$67,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$184,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2206(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	I,N;A$10429760,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13406(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$28088176,I;A$8846784,F;A$8,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,E;M	E,E;AF	DL;R	DL,N
B	m+0(FP),E
A$9280733,I;A$17,F;A$1,J
A	l1+12(FP),S
B E,(Z);A I,8a;A F,12a;B N,16a;A J,24a;A S,28a;L ·gcasmFwdFn11936(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2207(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A	I,G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13408(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F;d	·_consts+272(SB),F;A(F),I;M	I,I;V	a2;B E,(Z);A I,8a;L ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:B	32(E),F;d	·_consts+272(SB),F;A(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn22106(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$256,I;A$9120172,F;A$73,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$256,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn22118(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
A$144,I;A$9119813,F;A$82,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;A	E,I
A	l0+8(FP),F
A$144,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn22143(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a1;a0:B	32(E),F;H	12(I),G;A(F)(G*1),F;AG$1,F;u$1,F;a1:M	F,F;V	a4
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$9130260,I;A$1021,F;A$8464291,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$57,I;A$183,F;Q	N,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O
a4:A$1,E
A E,r0+16(FP)
O

TEXT ·Fn22211(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);A$48,I;A$9129765,F;A$62,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	8(E),G;A$0,(F)(G*1);A	E,G
A	l0+8(FP),I
A	I,(F)(G*1);H	16(E),G;A$2147483647,(F)(G*1);a0:
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn22306(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;T	a0;Q	E,E;U	a3;a0:B	32(E),G;H	336(I),J;A(G)(J*1),J;M	J,J;T	a1;Q	E,E;U	a3;a1:H	16(I),S;R(G)(S*1),G;Ad$0,G;AK	a2;Q	E,E;U	a3;a2:
B	E,m+0(FP)
A	J,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17992(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a4;a3:
A E,r0+24(FP)
O
a4:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn22361(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A$532,I;A$9129973,F;A$176,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a4;M	E,E;V	a2;B	32(G),F
A	l0+8(FP),G
M	G,G;T	a0;Q	G,G;U	a1;a0:P$4,G;A(F)(G*1),G;a1:A	E,I;A	G,(F)(I*1);U	a3;a2:Q	E,E;a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn22399(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
H	4(I),G;d	32(E),G;A(G),I;A$9129874,F;A$198,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$12,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn18459(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$8,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn21866(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A$9129874,F;A$201,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn22402(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9324027,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18468(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18471(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18470(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn22405(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9274984,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18468(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18471(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18470(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn22407(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9388296,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18468(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18471(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18470(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn22409(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;Q	G,G;U	a1;a0:B	32(E),G;H	4(F),J;A(G)(J*1),G;a1:
B	E,m+0(FP)
A	G,I;A$9324086,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18468(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,60a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn18471(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,56a;B	F,E;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn18470(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:Q	E,E
A E,r0+16(FP)
O
a4:A	56a,E;a5:
A E,r0+16(FP)
O

TEXT ·Fn22418(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;A	I,g;A(g)(G*1),g;H	576(I),j;A(j)(G*1),j;H	264(I),r;A(r)(G*1),Y;H	304(I),r;A(r)(G*1),W;A	N,56a;H	8(I),G;A	g,I;A	J,N;A	S,J;A	G,S;A	F,X;A	j,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;A X,36a;A 56a,g;A g,40a;L ·gcasmFwdFn20680(SB);C 48a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+32(FP)
O
a0:
A E,r0+32(FP)
O

TEXT ·Fn22449(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);M	I,I;T	a0;Q	E,E;U	a2;a0:B	32(E),G;H	16(I),S;R(S)(G*1),G;Ad$0,G;AK	a1;Q	E,E;U	a2;a1:
B	E,m+0(FP)
A	S,60a;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn22437(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),F;A	60a,G;R(F)(G*1),I;AR$2,I;n	BL,(F)(G*1);a2:
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn22569(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;H	332(I),Y;A(Y)(G*1),Y;M	Y,Y;V	a0;K	S,Y;V	a0;Q	E,E;U	a1;a0:
B	E,m+0(FP)
H	8(I),Y;A(Y)(G*1),G;A	J,I;A	N,J;A	F,N;A	S,F;A	G,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn22564(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a2;a1:
A E,r0+32(FP)
O
a2:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn22572(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a5;a0:B	32(E),G;H	328(I),J;A(G)(J*1),G;M	G,G;T	a1;Q	F,F;U	a5;a1:
B	E,m+0(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
A	J,60a;B E,(Z);A I,8a;L ·gcasmFwdFn22573(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;M	E,E;T	a2;Q	F,F;U	a5;a2:B	32(F),G;A	60a,J;A(G)(J*1),I;B	F,E
A	l1+12(FP),F
A	l2+16(FP),N
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn17992(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a4;a3:Q	E,E
A E,r0+24(FP)
O
a4:M	E,E;AF	CL;R	CL,F;a5:A	F,E
A E,r0+24(FP)
O

TEXT ·Fn22598(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	4(N),S;A	N,N;d	J,N;C(N),N;B	64(E),Y;A(J)(S*1),J;f	Y,N;w	a3;B	56(E),S;s$4,N;B(S)(N*1),Y;B	8(S)(N*1),G;B	Ty2(SB),I;f	Y,I;T	a2
B	E,m+0(FP)
B(G),N;A	F,I;A	J,F;L	N
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn2273(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;P$-16,J;A	J,80(E);A	J,S;A	F,(G)(S*1);B	·_consts+160(SB),S;A(G)(S*1),F;A$8581527,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn2270(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn22756(SB),$72-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
M	Y,Y;V	a0;A$15512,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn20206(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
O
a0:A$15513,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn20207(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn22779(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	24(F),G;B(E)(G*1),G;H	24(I),J;B	G,(E)(J*1);H	16(F),G;B(E)(G*1),G;H	16(I),J;B	G,(E)(J*1);H	8(F),G;B(G)(E*1),G;H	8(I),J;B	G,(E)(J*1);A	F,F;B(E)(F*1),F;A	I,G;B	F,(E)(G*1)
O

TEXT ·Fn22997(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
B	32(E),G;A	I,J;A(G)(J*1),I;H	17(I),J;R(G)(J*1),J;M$144,J;V	a1
B	E,m+0(FP)
B E,(Z);A I,8a;B F,16a;L ·gcasmFwdFn22916(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:
O
a1:H	16(I),E;AW$4,(G)(E*1);A	I,E;B	F,(G)(E*1)
O

TEXT ·Fn23042(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,60a;H-16(G),J;P$-4,G;d	32(E),G;A	J,80(E);A	N,(G);B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn22929(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn23107(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);A	J,S;A	N,J;A$1,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn23101(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a0;B	32(G),J
A	l0+8(FP),I
H	87(I),N;R(J)(N*1),J;M	J,J;T	a1;Q	E,E;U	a3;a0:
A	l0+8(FP),I
a1:A	E,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn22912(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+24(FP)
O
a3:
A E,r0+24(FP)
O

TEXT ·Fn23167(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	72(I),G;A(G)(F*1),I;H	20(I),G;A(G)(F*1),F;A	F,36a;B E,(Z);A I,8a;L ·gcasmFwdFn22906(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F;A	36a,I;H	228(I),G;A(G)(F*1),G;P$16,G;B(F)(G*1),F;Al	F,F;T	a1;B E,(Z);A I,8a;L ·gcasmFwdFn22970(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn23229(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	148(I),J;n$2,(G)(J*1);H	36(I),J;A$787,(G)(J*1);A$9058580,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn22915(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F
A	l0+8(FP),G
P$150,G;d	G,F;AD(F),F;M	F,F;A$787,E;A$1,F;BH	F,E
A E,r0+16(FP)
O

TEXT ·Fn23289(SB),$40-24
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn23008(SB)
B	m+0(FP),F
K	40(F),$0;V	a0;Q	E,E
B E,r0+16(FP)
O
a0:B	32(F),F
A	l0+8(FP),G
H	20(G),I;A(I)(F*1),I;P$36,I;A(I)(F*1),I;H	116(G),J;A(J)(F*1),J;H	4(J),N;A(N)(F*1),N;P$40,G;A(G)(F*1),G;P$56,J;DECQ	N;Ak	N,I;k(F)(J*1),G;C	G,F;AQ(I)(F*1),E
B E,r0+16(FP)
O

TEXT ·Fn23293(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A(F)(G*1),G;A	G,J;R(F)(J*1),N;M	N,N;V	a0;n$0,(F)(J*1);H	32(I),J;A(F)(J*1),F;K	F,$2;Am	a0
B	E,m+0(FP)
A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn23221(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn23320(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	4(I),J;A(J)(G*1),J;A	I,N;A(N)(G*1),N;P$4,J;A	N,(G)(J*1);Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn22948(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;T	a1;B	G,E
A	l0+8(FP),I
Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn22947(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A E,r0+16(FP)
O

TEXT ·Fn23335(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;H	16(I),W;A	F,X;A(G)(X*1),g;A(G)(W*1),G;M	g,g;T	a0
A	N,l2+16(FP)
A	J,l3+20(FP)
A	G,60a;B	X,64a;A	Y,I;A	S,F;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn23281(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G;B	64a,S;A$1,(G)(S*1);A	60a,G
A	l3+20(FP),J
A	l2+16(FP),N
a0:A	J,I;A	N,F;A	G,N;Q	J,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn23267(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+32(FP)
O
a1:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn23345(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,60a;P$-16,G;A	G,S;d	32(E),S;A	G,80(E);A	F,(S);A	N,I;A	J,F;A$8635152,N;A	G,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn22878(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G);Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn23346(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	20(I),N;A(J)(N*1),I;H	40(I),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn23349(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	20(I),N;A(J)(N*1),I;H	52(I),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty3(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn23351(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	20(I),N;A(J)(N*1),I;H	60(I),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn23353(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	20(I),N;A(J)(N*1),I;H	72(I),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn23405(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn23400(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;T	a0;B	32(G),E
A	l0+8(FP),F
H	16(F),G;B(E)(G*1),I;AQ	1(I),J;B	J,(E)(G*1);P$4,F;A(E)(F*1),F;P	I,F;A	F,F
A	l1+12(FP),G
n	DL,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn23529(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,J;R(J)(G*1),J;K	J,$169;T	a0;P$16,I;P$2,F;R(F)(G*1),J;A(G)(I*1),I;K	I,J;AT	a0;H	1(J),I;n	BL,(G)(F*1);a0:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2353(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),N
C l3+28(FP),J
B	32(E),F;A	I,G;B	G,48a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn9324(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,44a;B	F,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:B	32(F),F;B	48a,G;A	44a,I;A	I,(F)(G*1);H	4(I),G;A(G)(F*1),G
A	l0+8(FP),I
P$8,I;M$64,G;A$262,G;A$6,J;v	J,G;A	G,(F)(I*1);Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn23558(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
c	AL,(E);K	F,$1;V	a0;B	32(E),G;A	I,Y;A(Y)(G*1),Y;P$16,Y;A	F,W;AC$4,W;P(G)(Y*1),W;H	4(W),Y;A(Y)(G*1),Y;P$9,Y;R(G)(Y*1),G;M	G,G;V	a0
B	E,m+0(FP)
B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn23638(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn23562(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;V	a1;B	32(E),G;H	528(I),J;A(G)(J*1),J;M	J,J;T	a0;H	24(F),J;A(G)(J*1),N;H-1(N),S;A	S,(G)(J*1);K	N,$1;T	a1;a0:
B	E,m+0(FP)
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn22849(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;a1:
O
a2:
O

TEXT ·Fn23672(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,J;R(J)(G*1),J;K	J,$172;T	a0;H	7(F),J;R(J)(G*1),J;Ad$0,J;AK	a0
B	E,m+0(FP)
H	24(I),J;A(J)(G*1),I;H	44(F),J;A(J)(G*1),F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn23674(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn23778(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),I;A(I)(G*1),J;Ad$12,J;AK	a0;P$20,F;A(F)(G*1),F;P$7,F;R(G)(F*1),F;Ad$5,F;AK	a0;AR$64,J;A	J,(G)(I*1);a0:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn23800(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;A	N,Y;A(Y)(G*1),Y;P$16,Y;z(G)(Y*1),Y;u$63,Y;B	·_consts+1344(SB),W;P	W,Y;R(G)(Y*1),Y;B	·_consts+1352(SB),W;H(W)(Y*4),Y;A	Y,Y;A(Y)(G*1),F;A$-1,N;A$1,J;Q	S,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn22991(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:
O

TEXT ·Fn23851(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),F;A	I,G;A(F)(G*1),I;H	17(I),G;R(F)(G*1),G;M$144,G;V	a0
B	E,m+0(FP)
A	I,36a;B E,(Z);A I,8a;L ·gcasmFwdFn22918(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;A	36a,I;a0:H	16(I),E;AW$8,(F)(E*1);A	I,E;B$4614256656552045848,G;B	G,(F)(E*1)
O
a1:
O

TEXT ·Fn23878(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H	8(I),J;A(J)(G*1),J;H	16(J),N;d	G,N;An(N),N;M	N,N;y	a0;H	8(J),E;A(E)(G*1),E;U	a1;a0:
B	E,m+0(FP)
A$24,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn23012(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),G;a1:M	E,E;V	a2;P$8,E;B$1,(G)(E*1);a2:
O
a3:
O

TEXT ·Fn23884(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H	8(I),J;A(J)(G*1),J;H	16(J),N;d	G,N;An(N),N;M	N,N;y	a0;H	8(J),E;A(E)(G*1),E;U	a1;a0:
B	E,m+0(FP)
A$24,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn23012(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;a1:P$8,E;INCQ(G)(E*1)
O
a2:
O

TEXT ·Fn23888(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H	8(I),J;A(J)(G*1),J;H	16(J),N;d	G,N;An(N),N;M	N,N;y	a0;H	8(J),E;A(E)(G*1),E;U	a1;a0:
B	E,m+0(FP)
A$24,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn23012(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;a1:P$16,E;INCQ(G)(E*1)
O
a2:
O

TEXT ·Fn23958(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	20(I),G;A(F)(G*1),G;M	G,G;V	a0
B	E,m+0(FP)
A	I,G;A(G)(F*1),G;P$4,G;A	G,36a;A(G)(F*1),J;A	J,32a;A$0,(F)(G*1);B E,(Z);A I,8a;L ·gcasmFwdFn23952(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),E;A	36a,F;A	32a,G;A	G,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn24043(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	32(I),J;A(G)(J*1),G;H	1(F),N;K	G,N;AT	a0;Q	E,E;U	a1;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	J,44a;B E,(Z);A I,8a;L ·gcasmFwdFn24012(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a2;M	E,E;T	a1;B	32(F),F;A	44a,G
A	l1+12(FP),I
A	I,(F)(G*1);Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn24124(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	36(I),S;A$0,(G)(S*1);H	28(I),S;A(S)(G*1),S;H	44(I),Y;A(Y)(G*1),N;H	32(I),J;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn24141(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:B	32(G),E
A	l1+12(FP),F
P$88,F;B(F)(E*1),F
A	l0+8(FP),G
A	G,I;B	F,(E)(I*1);H	32(G),F;B(F)(E*1),F;P$8,G;B	F,(E)(G*1)
O

TEXT ·Fn24140(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);M	J,J;AY	a0
A	J,l3+20(FP)
B	32(E),G;B	G,56a;A	F,S;A(G)(S*1),I;H	4(F),S;A	S,52a;P(G)(S*1),I;A	N,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	52a,G
A	l3+20(FP),J
B	56a,S;P	J,(S)(G*1);a0:
O

TEXT ·Fn24150(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;y	a0;Q	F,F;U	a2;a0:B	32(E),G;P$52,I;A(I)(G*1),I;H	16(I),J;A(G)(J*1),J;K	J,F;AT	a1;Q	F,F;U	a2;a1:P$20,I;A(I)(G*1),I;H(I)(F*4),F;A	F,F;A(F)(G*1),F;P$16,F;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn24151(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	60(I),J;R(G)(J*1),J;Ad$3,J;AK	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn24152(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a2;M	E,E;T	a1;B	32(F),G
A	l1+12(FP),F
A	l0+8(FP),I
a0:P$112,I;A(G)(I*1),I;A	F,F;A	I,(G)(F*1);Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn24246(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;H	24(I),G;A	G,44a;H	72(I),J;R(F)(G*1),N;n	DIB,43a;n$0,(F)(G*1);A(F)(J*1),I;A$0,(F)(J*1);B E,(Z);A I,8a;L ·gcasmFwdFn23062(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(F),F;A	44a,G;R	43a,I;n	BL,(F)(G*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn24273(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;H	16(I),G;A$0,(E)(G*1);H	8(I),G;B$0,(E)(G*1);A	I,G;B$0,(E)(G*1);H	24(I),G;A	F,(E)(G*1);H	28(I),F;A	J,(E)(F*1);H	20(I),F;A	N,(E)(F*1)
O

TEXT ·Fn24274(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	16(I),G;A$0,(E)(G*1);H	8(I),G;B$0,(E)(G*1);A	I,G;B$0,(E)(G*1);H	24(I),G;A	F,(E)(G*1);H	28(I),F;A$0,(E)(F*1);H	20(I),F;A	N,(E)(F*1)
O

TEXT ·Fn24278(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),G;M	G,G;V	a0;Q	E,E;U	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:H	12(G),I;H	8(G),J;P(F)(I*1),E;k(F)(J*1),E;A	G,G;A(G)(F*1),G;M	G,G;T	a1
A E,r0+16(FP)
O

TEXT ·Fn24339(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a0;K	F,$-1;V	a0;B	32(E),G;P$16,I;A(G)(I*1),I;M	I,I;V	a0;P$220,I;A(G)(I*1),G;K	G,F;T	a0;A$1,E;U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn24399(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;AC$4,F;H(F)(I*1),J;H	224(J),J;A	J,J;B(G)(J*1),J;Al	J,J;AT	a0;H(F)(I*1),F;H	232(F),F;A	F,F;A(G)(F*1),F;M	F,F;Aq	CL;R	CL,F;U	a1;a0:A$1,F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn24404(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;K	F,$1;T	a0;H	24(I),F;A(F)(G*1),F;M	F,F;T	a2;A$20,E;U	a1;a0:H	16(I),F;A(F)(G*1),F;M	F,F;T	a2;A$12,E;a1:P	E,I;A	I,I;A(I)(G*1),F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn24406(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	440(I),F;A(F)(E*1),G;Ad$14,G;AJ	a0;AR$16384,G;A	G,(E)(F*1);H	8(I),F;A(F)(E*1),F;M	F,F;V	a0;P$488,F;z(E)(F*1),G;AR$4,G;AW	G,(E)(F*1);a0:
O

TEXT ·Fn24416(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	20(I),G;A$0,(E)(G*1);H	12(I),G;A$16150,(E)(G*1);H	8(I),G;A$16149,(E)(G*1);H	4(I),G;A$16148,(E)(G*1);A	I,G;A$0,(E)(G*1);H	16(I),G;A	N,(E)(G*1);H	64(I),G;A	F,(E)(G*1);H	68(I),F;R(E)(F*1),G;AR$2,G;n	DL,(E)(F*1)
O

TEXT ·Fn24417(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+1360(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn24503(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	16(I),F;A$0,(E)(F*1);A	I,F;B$0,(E)(F*1);H	8(I),F;A$0,(E)(F*1);H	24(I),F;A$0,(E)(F*1);H	20(I),F;A$1048576,(E)(F*1);H	12(I),F;A$0,(E)(F*1)
O

TEXT ·Fn24512(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),J;H	4(I),N;A(N)(J*1),N;M	N,N;V	a0;A	I,S;A(S)(J*1),S;M	S,S;V	a0;B	64(E),J;C	S,S;f	J,S;w	a3;B	56(E),J;s$4,S;B(J)(S*1),Y;B	8(J)(S*1),G;B	Ty4(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B(G),F;A	N,I;L	F
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),J
A	l0+8(FP),I
a0:H	8(I),E;A$0,(J)(E*1);A	I,E;B$0,(J)(E*1)
O
a1:
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn24515(SB),$32-12
D
B m+0(FP),E
B	32(E),J;d	·_consts+1368(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),I;f	S,I;T	a2
B	E,m+0(FP)
B(G),J;A$1,I;A$24,F;L	J
B	m+0(FP),J
K	40(J),$0;T	a1;M	E,E;V	a0;B	32(J),F;H	4(E),G;H	12(E),I;A$0,(F)(I*1);H	16(E),I;A$0,(F)(I*1);A	G,G;B$0,(F)(G*1);H	20(E),G;A$24,(F)(G*1);a0:
A E,r0+8(FP)
O
a1:Q	E,E
A E,r0+8(FP)
O
a2:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn24531(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),E;H	20(I),G;A$0,(E)(G*1);H	12(I),G;A	S,(E)(G*1);H	8(I),G;A	J,(E)(G*1);H	4(I),G;A	N,(E)(G*1);A	I,G;A$0,(E)(G*1);H	16(I),G;A	F,(E)(G*1)
O

TEXT ·Fn24555(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+1360(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),I;f	S,I;T	a2
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn24556(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);d	·_consts+1368(SB),J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty2(SB),I;f	Y,I;T	a2
B	E,m+0(FP)
B(G),J;A	F,I;A	N,F;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn24602(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;A	I,G;B	G,32a;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn24597(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
P$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn25153(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),E;B	32a,F;A$0,(E)(F*1)
A	l0+8(FP),F
P$36,F;R(E)(F*1),G;u$254,G;n	DL,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn24639(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+1376(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn24640(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+1360(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn24641(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+1368(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn24642(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+1384(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn24645(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	G,36a;H-16(G),J;P$-4,G;d	32(E),G;A	J,80(E);A	F,(G);B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn24631(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	36a,I;P$-4,I;B E,(Z);A I,8a;L ·gcasmFwdFn25180(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	36a,E;A	E,80(F)
O

TEXT ·Fn24652(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	8(I),F;B$0,(E)(F*1);H	32(I),F;n$0,(E)(F*1);H	16(I),F;H	28(I),G;A$4096,(E)(G*1);H	24(I),G;A$0,(E)(G*1);A	F,F;B$0,(E)(F*1);H	50(I),F;R(E)(F*1),G;u$252,G;AR$3,G;n	DL,(E)(F*1)
O

TEXT ·Fn24653(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	8(I),F;B$0,(E)(F*1);H	32(I),F;n$0,(E)(F*1);H	20(I),F;A(E)(F*1),G;M	G,G;V	a0;H	16(I),G;A	G,G;A(E)(G*1),G;n$0,(E)(G*1);a0:A$0,(E)(F*1);H	50(I),F;R(E)(F*1),G;u$254,G;AR$1,G;n	DL,(E)(F*1)
O

TEXT ·Fn24731(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,60a;H-16(G),S;P$-4,G;d	32(E),G;A	S,80(E);A	N,(G);A	N,J;A	F,N;A$16283,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn24723(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	60a,E;A	E,80(G)
O

TEXT ·Fn24733(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	F,F;T	a0;A$2,Y;U	a2;a0:M	N,N;T	a1;A$2,Y;U	a2;a1:
B	E,m+0(FP)
A	80(E),G;A	G,76a;P$-16,G;A	G,80(E);A	F,I;A$-1,F;A	F,J;Q	S,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn37913(SB);C 32a,E;A	76a,G
B	m+0(FP),Y
A	G,80(Y);K	E,$1;A$2,G;A$1,Y;Aa	Y,G;M	E,E;A$0,Y;v	G,Y;a2:A	Y,E
A E,r0+24(FP)
O

TEXT ·Fn24736(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),J;A	I,N;B	N,48a;A(N)(J*1),I;M	I,I;V	a0;A	I,44a;H	16(I),F;A(F)(J*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn24732(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),J;A	44a,I;B	48a,N;a0:d	·_consts+1360(SB),J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty4(SB),J;f	Y,J;T	a2;B(G),F;Ac$-16;L	F;Ac$16
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),E;B	48a,F;A$0,(E)(F*1)
O
a1:
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn24771(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	277(I),G;d	32(E),G;z(G),J;u$61439,J;AW	J,(G);A$7,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn24812(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),I
H	199(I),J;R(G)(J*1),G;Ad$1,G;AJ	a1;A$9,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn24812(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn24786(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);L ·gcasmFwdFn37763(SB)
B	m+0(FP),E
A	l0+8(FP),I
A$61,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),F
B	32(F),G
A	l0+8(FP),I
K	E,I;V	a3;A	E,J;R(J)(G*1),J;k	I,E;M	J,J;T	a2;B	·_consts+1392(SB),J;A(J)(G*1),J;M	J,J;V	a1;A	J,S;A(S)(G*1),S;M	S,S;V	a0;A	E,68a;H	4(J),G;U	ac;a0:Q	E,E;U	a4;a1:Q	E,E;U	a4;a2:Q	E,E;U	a4;a3:Q	E,E;a4:M	E,E;T	a5;Q	E,E;U	a7;a5:A	E,J;R(G)(J*1),J;M	J,J;T	a6;Q	E,E;U	a7;a6:B	·_consts+1400(SB),J;d	G,J;C(J),J;B	64(F),N;f	N,J;w	aa;B	56(F),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),I;f	S,I;T	a9;B(G),J;A	E,I;B	F,E;Ac$-32;L	J;Ac$32
B	m+0(FP),F
K	40(F),$0;T	a8;a7:
A E,r0+16(FP)
O
a8:Q	E,E
A E,r0+16(FP)
O
a9:B	S,E;B	Ty1(SB),F;L	Tsig(SB);aa:L	Tbnd(SB);ab:H	4(S),J;A	N,E;B	G,F
A	l0+8(FP),I
A	Y,S;A	J,G;ac:A	S,64a;A	G,60a;A	E,N;B	F,E;A	S,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn38000(SB);C 24a,E
B	m+0(FP),G
B	32(G),J;M	E,E;T	ad;A	64a,S;A	68a,N;H(N)(S*1),Y;A	Y,Y;R(Y)(J*1),Y;K	Y,$61;T	ae;U	af;ad:A	68a,N;ae:A	60a,S;A	S,Y;A(Y)(J*1),Y;M	Y,Y;T	ab;U	ag;af:H(N)(S*1),E;H	1(E),E;B	G,F;B	J,G;U	a4;ag:B	G,F;B	J,G;Q	E,E;U	a4

TEXT ·Fn24790(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn25153(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),J
A	l0+8(FP),N
H	16(N),S;B	·_consts+1360(SB),Y;d	J,Y;C(Y),Y;B	64(E),W;A(J)(S*1),I;f	W,Y;w	a3;B	56(E),J;s$4,Y;B(J)(Y*1),W;B	8(J)(Y*1),G;B	Ty4(SB),J;f	W,J;T	a2;A	S,44a;B(G),F;Ac$-16;L	F;Ac$16
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E;A	44a,F;A$0,(E)(F*1)
A	l0+8(FP),F
P$20,F;R(E)(F*1),G;u$254,G;n	DL,(E)(F*1)
O
a2:B	W,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn24833(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,60a;H-16(G),S;P$-4,G;d	32(E),G;A	S,80(E);A	J,(G);B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn24832(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn24880(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	16(I),G;d	32(E),G;A(G),G;A	G,60a;A$1,N;A	F,J;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn24405(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),F;M	E,E;V	a0;A	60a,G;M	G,G;V	a0;P$440,G;AR$4,(F)(G*1);a0:
A	l1+12(FP),G
A	G,G;n$1,(F)(G*1)
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn24913(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);d	·_consts+1360(SB),J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty4(SB),I;f	Y,I;T	a2
B	E,m+0(FP)
B(G),F;A	N,I;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	Y,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn24948(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;R(G)(F*1),G;B	·_consts+1408(SB),J;P	J,G;R(G)(F*1),G;K	G,$119;T	a0;H	1(I),G;R(G)(F*1),G;P	J,G;R(G)(F*1),F;K	F,$115;T	a0;A$24604600,E;U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn24954(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;H-8(E),F;K	F,$-6;AJ	a0
B	m+0(FP),J
B	32(J),N;B	·_consts+1416(SB),S;H(S)(E*4),S;A	S,S;d	S,N;C(N),N;B	64(J),S;f	S,N;w	a3;B	56(J),S;s$4,N;B(S)(N*1),E;B	8(S)(N*1),G;B	Ty0(SB),I;f	E,I;T	a2;B(G),F;B	J,E
A	l0+8(FP),I
Ac$-24;L	F;Ac$24
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn24988(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	8(I),G;B$0,(E)(G*1);A	I,I;B$0,(E)(I*1);M	F,F;V	a0;M	N,N;V	a0;A	N,(E)(G*1);A	F,(E)(I*1);a0:
O

TEXT ·Fn24990(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),J;H	12(I),N;R(J)(N*1),N;Ad$0,N;AK	a1;A	I,N;B	·_consts+1360(SB),S;d	J,S;C(S),S;B	64(E),Y;A(J)(N*1),J;f	Y,S;w	a3;B	56(E),N;s$4,S;B(N)(S*1),Y;B	8(N)(S*1),G;B	Ty4(SB),N;f	Y,N;T	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B(G),F;A	J,I;L	F
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),J
A	l0+8(FP),I
U	a1;a0:
O
a1:H	8(I),E;B$0,(J)(E*1);A	I,E;B$0,(J)(E*1)
O
a2:B	Y,E;B	N,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn24993(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	24(I),F;AW$0,(E)(F*1);H	16(I),F;B$-1,(E)(F*1);H	8(I),F;B$8589934592,G;B	G,(E)(F*1);H	4(I),F;H	24(I),G;A	G,(E)(F*1);A	I,F;H	16(I),G;A	G,(E)(F*1)
O

TEXT ·Fn25023(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$200,I;A(I)(G*1),I;M	I,I;V	a0;Q	E,E;U	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:H	12(I),J;A(G)(J*1),J;P$4,I;A(I)(G*1),I;K	J,F;AU	SIB;R	SIB,J;P	J,E;M	I,I;T	a1
A E,r0+16(FP)
O

TEXT ·Fn25025(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	200(I),J;A(J)(G*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	F,l1+12(FP)
U	a2;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A	l1+12(FP),F
a2:A	J,44a;A	J,J;A(G)(J*1),J;A(J)(G*1),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;V	a3
B	m+0(FP),E
B	32(E),G;A	44a,J;P$4,J;A(J)(G*1),J;M	J,J;T	a1;U	a0;a3:A	44a,E
A E,r0+16(FP)
O

TEXT ·Fn25026(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$200,I;A(I)(G*1),I;M	I,I;T	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	I,J;A(G)(J*1),J;K	J,F;V	a2;P$4,I;A(I)(G*1),I;M	I,I;T	a1;U	a0;a2:A	I,E
A E,r0+16(FP)
O

TEXT ·Fn25040(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	208(I),G;A(G)(F*1),G;M	G,G;T	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	G,I;A(F)(I*1),I;K	I,$24600860;V	a2;P$4,G;A(G)(F*1),G;M	G,G;T	a1;U	a0;a2:A	G,E
A E,r0+16(FP)
O

TEXT ·Fn25093(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;A(G)(F*1),G;K	G,$-1;V	a0
A	I,l0+8(FP)
A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),I
a0:A	I,G;A(G)(F*1),I;K	I,$-1;V	a1;B	G,40a;B E,(Z);A I,8a;L ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),F
B	32(F),F;B	40a,G;a1:B$-1,(F)(G*1)
O

TEXT ·Fn25126(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
H	16(I),G;d	32(E),G;A(G),I;A$8746177,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,44a;B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn24803(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+24(FP)
O
a1:M	E,E;T	a5;A	44a,G;M	G,G;V	a4;B	32(F),F;P$272,G;A(F)(G*1),G;H	100(G),I;K	I,$107;AB	a2;B	·_consts+1424(SB),I;P	I,G;R(F)(G*1),F;U	a3;a2:A$42,F;a3:A	F,E
A E,r0+24(FP)
O
a4:Q	E,E
A E,r0+24(FP)
O
a5:A$42,E
A E,r0+24(FP)
O

TEXT ·Fn25146(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;H	16(I),Y;A(Y)(G*1),Y;P$456,Y;d	G,Y;AD(Y),Y;H	736(I),W;A(W)(G*1),G;K	N,G;Af	G,N;A	J,S;A	N,J;A	F,N;A	Y,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn24340(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:
A E,r0+24(FP)
O

TEXT ·Fn25151(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	16(I),G;A(G)(F*1),G;M	G,G;V	a0;P$440,G;R(F)(G*1),G;Ad$1,G;AK	a0;Q	F,F;U	a1;a0:H	1580(I),G;A(F)(G*1),G;A(G)(F*1),G;P$24,G;A(G)(F*1),F;a1:u$1,F;A	F,E
A E,r0+16(FP)
O

TEXT ·Fn25154(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	4(I),J;A(J)(G*1),N;M	N,N;V	a1;AC$3,N;M	N,N;V	a0
A	I,l0+8(FP)
B	G,48a;A	I,J;A(J)(G*1),I;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);B	48a,G
A	l0+8(FP),I
a0:H	8(I),E;A$-1,(G)(E*1);a1:
O

TEXT ·Fn25156(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;A	F,G;AG$6,F;H	4(I),J;A(E)(J*1),J;K	J,F;w	a0;A	I,I;A(E)(I*1),I;H(I)(F*8),I;A	I,I;A	G,F;B$-2,G;ROLQ	F,G;ANDQ	G,(E)(I*1);a0:
O

TEXT ·Fn25157(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,J;AG$6,F;H	4(I),N;A(G)(N*1),N;K	N,F;w	a0;A	I,I;A(G)(I*1),I;H(I)(F*8),I;A	I,I;B(G)(I*1),G;A	J,F;AZ	F,G;u$1,G;U	a1;a0:Q	G,G;a1:A	G,E
A E,r0+16(FP)
O

TEXT ·Fn25168(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
M	N,N;T	a0;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn25165(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;Q	E,E
A E,r0+24(FP)
O
a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	N,I;A	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn25405(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a3
A	l0+8(FP),I
A	l1+12(FP),F
A	E,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn25164(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+24(FP)
O
a2:
A E,r0+24(FP)
O
a3:A$27,E
A E,r0+24(FP)
O

TEXT ·Fn25255(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	J,I;A$8696367,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn24524(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a2
A	l1+12(FP),N
A	l2+16(FP),J
AN	J,N;A	N,60a;H	276(E),I;B	G,E
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn25394(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+24(FP)
O
a1:M	E,E;A	60a,E;A$0,F;v	F,E
A E,r0+24(FP)
O
a2:A$-1,E
A E,r0+24(FP)
O

TEXT ·Fn25262(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);H-1(F),G;R	DL,G;K	G,$2;AJ	a1;M	I,I;V	a0;B	32(E),G;P$20,I;A(G)(I*1),I;P$488,I;z(G)(I*1),G;M$1,G;A$1,F;A$3,G;v	G,F;U	a1;a0:A$1,E
A E,r0+16(FP)
O
a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn25271(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);R	BL,F;K	F,$121;AB	a0;B	32(E),F;u$127,I;B	·_consts+1432(SB),G;H(G)(I*4),G;A	G,G;A(F)(G*1),F;U	a1;a0:A$8707918,F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn25368(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;B	32(E),N;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:H-32(S),J;A	J,80(E);M	I,I;V	a1;d	·_consts+1360(SB),N;C(N),J;B	64(E),N;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a3
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn25403(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;K	J,F;AK	a1;M	J,J;V	a0
A	I,l0+8(FP)
A	J,l3+20(FP)
B	G,48a;A	N,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);B	48a,G
A	l0+8(FP),I
A	l3+20(FP),J
a0:H(I)(J*1),E;A	E,E;n$0,(G)(E*1)
O
a1:M	F,F;V	a2;A	I,E;n$0,(G)(E*1);a2:
O

TEXT ·Fn25404(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),J;d	·_consts+1376(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
B(G),J;A	F,I;Ac$-24;L	J;Ac$24
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;V	a0
A	l1+12(FP),N
M	N,N;V	a0;A	E,52a;A	E,I;B	F,E
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	52a,E;a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn25413(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,I;A(G)(I*1),J;A	J,N;R(G)(N*1),N;R	CL,F;K	N,F;T	a0;H	1(J),F;A	F,(G)(I*1);Q	E,E;U	a1;a0:A$5,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn25414(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(F)(G*1),I;A	I,J;R(F)(J*1),J;K	J,$32;T	a0;AA	I;A	I,(F)(G*1);Q	E,E;U	a1;a0:A$5,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn25419(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;A	I,F;A(E)(F*1),G;U	a1;a0:AA	G;A	G,(E)(F*1);a1:A	G,I;R(E)(I*1),I;K	I,$32;AF	SIB;R	SIB,J;K	I,$9;AF	BL;R	BL,I;M	J,I;V	a0
O

TEXT ·Fn25421(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;T	a0;B	32(E),G;Q	E,E;U	a1;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G
A	l1+12(FP),F
A	l0+8(FP),I
a1:H	4(I),J;A(G)(J*1),J;K	J,E;T	a3;A	I,I;A(G)(I*1),I;M	I,I;V	a2;M	F,F;V	a2;A	I,J;R(J)(G*1),J;M	E,E;V	a6;M	J,J;V	a6;AA	I;U	a9;a2:AR	F,I;M	I,I;AU	CL;R	CL,F;M	E,E;AF	DL;R	DL,G;u	G,F;U	a5;a3:Q	E,E;a4:
A E,r0+16(FP)
O
a5:M	F,F;AF	CL;R	CL,E;U	a4;a6:M	E,E;T	a7;A$1,F;U	a5;a7:B	·_consts+1440(SB),I;P	I,J;R(J)(G*1),J;A	F,N;R(N)(G*1),N;P	N,I;R(I)(G*1),G;K	G,J;AU	DL;R	DL,F;U	a5;a8:AA	I;A	N,E;a9:B	·_consts+1440(SB),N;P	N,J;R(J)(G*1),J;A	F,S;R(S)(G*1),S;P	S,N;R(N)(G*1),N;K	N,J;T	ab;A	I,J;R(J)(G*1),J;AA	F;H-1(E),N;M	J,J;V	aa;K	E,$1;T	a8;A	N,E;U	a6;aa:A	N,E;U	a6;ab:Q	F,F;U	a5

TEXT ·Fn25428(SB),$72-28
D
B m+0(FP),E
B l0+8(FP),I
C l1+16(FP),F
B	32(E),G;A	80(E),J;A	J,60a;H-16(J),N;A	N,80(E);H-8(J),N;B	I,(G)(N*1);P$-8,J;A	J,J;B(G)(J*1),I;B E,(Z);B I,8a;A F,16a;L ·gcasmFwdFn37813(SB);C 24a,E
B	m+0(FP),G
B	32(G),J;M	E,E;y	a0;B	·_consts+160(SB),I;A$61,(J)(I*1);Q	F,F;U	a1;a0:
A	l1+16(FP),F
H	40(F),I;A$26783640,(J)(I*1);H	32(F),I;B$0,(J)(I*1);a1:A	60a,I;A	I,80(G);M	F,F;A$43,E;A$0,F;v	F,E
A E,r0+24(FP)
O

TEXT ·Fn25432(SB),$0-28
D
B m+0(FP),E
B l0+8(FP),I
C l1+16(FP),F
Al	I,I;Am	a1;A$4294967295,G;f	I,G;AB	a0;K	F,I;Af	I,F;U	a2;a0:A	F,E
A E,r0+24(FP)
O
a1:Q	F,F;a2:A	F,E
A E,r0+24(FP)
O

TEXT ·Fn25439(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),G;M	G,G;V	a0;Q	E,E;U	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:H	16(G),I;H	12(G),J;P(F)(I*1),E;k(F)(J*1),E;A	G,G;A(G)(F*1),G;M	G,G;T	a1
A E,r0+16(FP)
O

TEXT ·Fn25445(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	F,F;d	32(E),F;A(F),I;AC$8,I;B E,(Z);A I,8a;L ·gcasmFwdFn2322(SB);C 16a,E
B	m+0(FP),F
B	32(F),G
A	l0+8(FP),J
A	J,N;A	E,(G)(N*1)
A	l1+12(FP),N
H	8(N),S;R(S)(G*1),S;H	3(J),Y;n	R8B,(G)(Y*1);H	9(N),S;R(S)(G*1),S;P$4,J;n	R8B,(G)(J*1);H	4(N),J;A(G)(J*1),I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn2322(SB);C 16a,E
A	l0+8(FP),F
P$5,F;A	F,F
B	m+0(FP),G
d	32(G),F;A	E,(F)
O

TEXT ·Fn25451(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	16(I),G;n$0,(E)(G*1);H	12(I),G;A	N,(E)(G*1);H	10(I),G;AW$0,(E)(G*1);H	9(I),G;n$0,(E)(G*1);H	8(I),G;n$8,(E)(G*1);H	4(I),G;A	F,(E)(G*1);A	I,F;A$4,(E)(F*1)
O

TEXT ·Fn25457(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
AC$3,F;M	F,F;T	a0;Q	E,E;U	a2;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,52a;A	N,I;B E,(Z);A I,8a;A F,12a;L ·Fn25565(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a1;Q	E,E;U	a2;a1:A	E,48a;A	E,I
A	l0+8(FP),F
A	52a,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	48a,E;a2:
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn25466(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	8(I),S;A(G)(S*1),S;M	S,S;T	a1
B	E,m+0(FP)
A$8823940,I;A$9124524,F;A$118,N;A$8689699,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;T	a0;L Hp35(SB);U	a2;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	I,F;A(G)(F*1),F;A(G)(F*1),E
A E,r0+16(FP)
O
a2:U	a2

TEXT ·Fn25471(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	48(I),S;A(G)(S*1),S;M	S,S;T	a1
B	E,m+0(FP)
A$8778601,I;A$9127041,F;A$89,N;A$8778565,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;T	a0;L Hp35(SB);U	a2;a0:
O
a1:H	92(I),E;R(G)(E*1),I;NOTL	F;u	F,I;n	BL,(G)(E*1)
O
a2:U	a2

TEXT ·Fn25479(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	20(F),J;B(J)(G*1),J;H	20(I),N;B(N)(G*1),N;f	N,J;T	a0;P$28,I;B(G)(I*1),I;P$28,F;B(G)(F*1),F;f	F,I;BF	CL;R	CL,E
A E,r0+16(FP)
O
a0:BE	N,J;f	J,$16777216;BB	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn25496(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	1528(I),g;A(g)(G*1),J;H	1625(I),g;R(G)(g*1),S;H	1532(I),g;A(g)(G*1),X;H	1524(I),G;H	1520(I),N;Q	Y,Y;A	F,W;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;A X,36a;L ·gcasmFwdFn25517(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A E,r0+16(FP)
O

TEXT ·Fn25523(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	24(I),J;A(J)(G*1),J;M	J,J;V	a0;H	4(I),J;A(J)(G*1),J;H	16(I),N;B(G)(N*1),N;H	28(I),S;A(S)(G*1),S;H-64(S),Y;Ag	Y;C	F,W;XORQ	W,N;B	N,X;AZ$33,N;XORQ	N,X;B$-49064778989728563,N;Ak	X,N;B	N,X;AZ$33,N;XORQ	N,X;B$-4265267296055464877,N;Ak	X,N;B	N,X;AZ$33,N;XORQ	N,X;A	Y,F;AZ	F,X;H(J)(X*4),N;A	N,N;A(N)(G*1),N;M	N,N;V	a0;A	I,N;A(N)(G*1),N;A$1,E;U	a6;a0:Q	E,E;a1:M	E,E;T	a2;A$-1,F;U	a4;a2:H	92(E),F;R(G)(F*1),F;Ad$1,F;AK	a3;A$-1,F;U	a4;a3:H	76(E),F;A(F)(G*1),F;a4:A	F,E
A E,r0+16(FP)
O
a5:A	g,X;A	Y,E;a6:H(N)(X*8),Y;A	Y,Y;B(G)(Y*1),Y;f	Y,W;V	a7;H	1(E),Y;AA	X;C	S,F;A$-1,g;AC	F,g;C	g,g;NOTQ	g;u	X,g;H(J)(g*4),X;A	X,X;A(X)(G*1),X;K	X,Y;AK	a5;U	a0;a7:H	8(I),F;A(F)(G*1),F;H(F)(X*4),F;A	F,F;A(F)(G*1),E;U	a1

TEXT ·Fn25565(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;H	4(I),S;d	J,S;C(S),S;B	64(E),Y;A(J)(N*1),J;f	Y,S;w	a3;B	56(E),N;s$4,S;B(N)(S*1),Y;B	8(N)(S*1),G;B	Ty2(SB),I;f	Y,I;T	a2
B	E,m+0(FP)
B(G),N;A	F,I;A	J,F;L	N
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	Y,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn25566(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;H	8(I),S;d	J,S;C(S),S;B	64(E),Y;A(J)(N*1),J;f	Y,S;w	a3;B	56(E),N;s$4,S;B(N)(S*1),Y;B	8(N)(S*1),G;B	Ty3(SB),I;f	Y,I;T	a2
B	E,m+0(FP)
B(G),N;A	F,I;A	J,F;L	N
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	Y,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn25567(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);A	I,S;H	12(I),Y;d	J,Y;C(Y),Y;B	64(E),W;A(J)(S*1),J;f	W,Y;w	a3;B	56(E),S;s$4,Y;B(S)(Y*1),W;B	8(S)(Y*1),G;B	Ty10(SB),I;f	W,I;T	a2
B	E,m+0(FP)
B(G),S;A	F,I;A	N,F;A	J,N;L	S
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	W,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn25592(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;A	G,60a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,$-1;T	a1
A	l0+8(FP),J
A	J,J;A(J)(G*1),I;B	F,E;A$-13,F;A$8511428,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn25714(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A E,r0+16(FP)
O
a1:A	60a,F;A$-1,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn25616(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
A	l1+12(FP),N
AI	N
B	m+0(FP),F
B	32(F),G;K	E,N;AO	E,N;M	N,N;V	a0;B	G,56a;A	N,52a;B	F,E
A	l0+8(FP),I
A	l3+20(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);B	56a,G;A	52a,N;a0:
A	l0+8(FP),F
P	N,F;A	F,F;n$0,(G)(F*1);A	N,E
A E,r0+24(FP)
O

TEXT ·Fn25651(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);K	N,$20;AK	a0;A$-1,E;U	a1;a0:
B	E,m+0(FP)
B	32(E),G;A	Y,W;A(G)(W*1),I;H	20(F),G;H-20(N),W;A$64,F;A	G,N;A	S,Y;A	J,S;A	W,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn25612(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a2;a1:
A E,r0+32(FP)
O
a2:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn25654(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);K	N,$20;AK	a0;A$-1,E;U	a1;a0:
B	E,m+0(FP)
B	32(E),G;A	Y,W;A(G)(W*1),I;H	20(F),G;H-20(N),W;A$32,F;A	G,N;A	S,Y;A	J,S;A	W,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn25612(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a2;a1:
A E,r0+32(FP)
O
a2:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn25672(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	12(I),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty3(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;A	I,N;A	F,I;A	N,F;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn25673(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	4(I),S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty2(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;AN	N,F;A	I,N;A	F,I;A	N,F;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn25718(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;A	I,G;A(E)(G*1),I;A	F,J;AS$16,F;Q	J,F;u$-16711936,F;AG$8,F;AS$24,J;Q	J,F;A	F,(E)(I*1);P$4,(E)(G*1)
O

TEXT ·Fn2575(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
R	CL,G;A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;L ·Fn2645(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),G
AG$8,G;R	DL,I
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;L ·Fn2645(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),G
AG$16,G;R	DL,I
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;L ·Fn2645(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),I
AG$24,I
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;L ·Fn2645(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn25789(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
M	I,I;T	a0;Q	E,E;U	a2;a0:
B	E,m+0(FP)
A$276,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn25827(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;T	a1;Q	E,E;U	a2;a1:A	E,52a;A	E,I;Q	F,F;A$276,N;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);A	52a,E;a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn25812(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;H-224(G),J;B	32(E),N;A	J,80(E);M	I,I;V	ac;H	388(I),S;A(N)(S*1),S;A	S,Y;AG$24,S;H-123(S),W;H-91(S),X;K	W,$-58;SETCC	R10B;R	R10B,W;K	X,$5;BF	R11B;R	R11B,X;M	W,X;T	a0;H-221(G),W;A	W,W;n$93,(N)(W*1);u$15,S;B	·_consts+1448(SB),W;P	S,W;R(N)(W*1),W;H-222(G),X;A	X,X;n	R10B,(N)(X*1);A	Y,W;AG$28,Y;B	·_consts+1448(SB),X;P	X,Y;R(Y)(N*1),Y;H-223(G),X;A	X,X;n	R9B,(N)(X*1);A$91,S;A$4,Y;U	a1;a0:A	Y,W;A$1,Y;a1:A	J,X;n	R8B,(N)(X*1);A	W,S;AG$16,W;R	R10B,X;H-123(X),g;K	g,$-58;AJ	a2;P$-91,X;K	X,$6;AK	a3;a2:H(Y)(G*1),X;H-224(X),X;A	X,X;n$91,(N)(X*1);H(Y)(G*1),X;H-221(X),X;A	X,X;n$93,(N)(X*1);u$15,W;B	·_consts+1448(SB),X;P	X,W;R(N)(W*1),W;H(Y)(G*1),X;H-222(X),X;A	X,X;n	R10B,(N)(X*1);A	S,W;AG$20,S;u$15,S;B	·_consts+1448(SB),X;P	X,S;R(N)(S*1),S;H(Y)(G*1),X;H-223(X),X;A	X,X;n	R8B,(N)(X*1);H	4(Y),S;U	a4;a3:H(Y)(G*1),X;H-224(X),X;A	X,X;n	R10B,(N)(X*1);AA	Y;A	S,W;A	Y,S;a4:A	W,Y;AG$8,W;R	R10B,X;H-123(X),g;K	g,$-58;AJ	a5;P$-91,X;K	X,$6;AK	a6;a5:H(S)(G*1),X;H-224(X),X;A	X,X;n$91,(N)(X*1);H(S)(G*1),X;H-221(X),X;A	X,X;n$93,(N)(X*1);u$15,W;B	·_consts+1448(SB),X;P	X,W;R(N)(W*1),W;H(S)(G*1),X;H-222(X),X;A	X,X;n	R10B,(N)(X*1);A	Y,W;AG$12,Y;u$15,Y;B	·_consts+1448(SB),X;P	X,Y;R(N)(Y*1),Y;H(S)(G*1),X;H-223(X),X;A	X,X;n	R9B,(N)(X*1);P$4,S;U	a7;a6:H(S)(G*1),X;H-224(X),X;A	X,X;n	R10B,(N)(X*1);AA	S;A	Y,W;a7:R	R10B,Y;H-123(Y),X;K	X,$-58;AJ	a8;P$-91,Y;K	Y,$6;AK	a9;a8:H(S)(G*1),Y;H-224(Y),Y;A	Y,Y;n$91,(N)(Y*1);H(S)(G*1),Y;H-221(Y),Y;A	Y,Y;n$93,(N)(Y*1);A	W,Y;u$15,W;B	·_consts+1448(SB),X;P	X,W;R(N)(W*1),W;H(S)(G*1),X;H-222(X),X;A	X,X;n	R10B,(N)(X*1);AG$4,Y;u$15,Y;B	·_consts+1448(SB),W;P	W,Y;R(N)(Y*1),Y;H(S)(G*1),W;H-223(W),W;A	W,W;n	R9B,(N)(W*1);P$4,S;U	aa;a9:H(S)(G*1),Y;H-224(Y),Y;A	Y,Y;n	R10B,(N)(Y*1);AA	S;aa:H(S)(G*1),Y;H(S)(G*1),W;H-224(W),W;M	F,F;V	ab;A	W,W;AW$8250,(N)(W*1);A$-195,W;U	ai;ab:A	W,G;n$0,(N)(G*1);U	af;ac:Q	I,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn25806(SB)
B	m+0(FP),G
K	40(G),$0;T	ad;L Hp35(SB);U	ae;ad:
O
ae:U	ae;af:A	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn25806(SB)
B	m+0(FP),G
K	40(G),$0;T	ad;L Hp35(SB);ag:l	E,E;U	ag;ah:P$3,W;ai:H(W)(F*1),X;H	195(X),X;A	X,X;R(N)(X*1),X;M	X,X;V	al;H(W)(Y*1),g;H-27(g),g;A	g,g;n	R11B,(N)(g*1);H(W)(F*1),X;H	196(X),X;A	X,X;R(N)(X*1),X;M	X,X;V	ak;H(W)(Y*1),g;H-26(g),g;A	g,g;n	R11B,(N)(g*1);H(W)(F*1),X;H	197(X),X;A	X,X;R(N)(X*1),X;M	X,X;V	aj;H(W)(Y*1),g;H-25(g),g;A	g,g;n	R11B,(N)(g*1);K	W,$-3;T	ah;P$197,S;U	am;aj:H(W)(S*1),S;H	199(S),S;U	am;ak:H(W)(S*1),S;H	198(S),S;U	am;al:H(W)(S*1),S;H	197(S),S;am:H(S)(G*1),G;H-224(G),G;A	G,G;n$0,(N)(G*1);U	af

TEXT ·Fn25820(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a3;a0:M	F,F;T	a1;Q	F,F;U	a3;a1:B	32(E),G;K	N,$16;T	a2;P$432,I;z(G)(I*1),I;M	I,I;T	a2;Q	F,F;U	a3;a2:P$8,F;A(G)(F*1),F;u	N,F;a3:A	F,E
A E,r0+24(FP)
O

TEXT ·Fn25837(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+16(FP)
B	32(E),G;H	196(I),S;A(G)(S*1),J;A	F,I;A$1,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37944(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2
A	l2+16(FP),J
K	E,J;T	a1;a0:
O
a1:B	G,E
A	l0+8(FP),I
A$8650411,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn25806(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;L Hp35(SB);U	a3;a2:
O
a3:U	a3

TEXT ·Fn25862(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
H	216(I),G;d	32(E),G;AR$24,(G);M	N,N;V	a0
A	I,l0+8(FP)
A	N,l2+16(FP)
A$9018971,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn25816(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
A	l2+16(FP),N
a0:A	N,F;A$1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn25846(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;A$3,E
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn25894(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),E;H	440(I),F;R(E)(F*1),F;K	F,$7;AB	a0;H	441(I),F;n$8,(E)(F*1);H	224(I),F;AR$4,(E)(F*1);a0:
O

TEXT ·Fn25895(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;A$1,E;U	a2;a0:B	32(E),F;H	436(I),G;R(F)(G*1),G;M	G,G;T	a1;A$1,E;U	a2;a1:H	224(I),G;AR$2,(F)(G*1);A$7,E;a2:
A E,r0+16(FP)
O

TEXT ·Fn25903(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+16(FP)
B	32(E),G;H	196(I),S;A(G)(S*1),J;A	F,I;A$1,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37951(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2
A	l2+16(FP),J
K	E,J;T	a1;a0:
O
a1:B	G,E
A	l0+8(FP),I
A$8650259,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn25806(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;L Hp35(SB);U	a3;a2:
O
a3:U	a3

TEXT ·Fn25940(SB),$8-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
M	F,F;T	a0
A	I,l0+8(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
A	J,l3+20(FP)
L ·gcasmH331(SB)
A	l1+12(FP),E
M	E,E;A	E,F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
a0:V	a5;A	N,E;Q	G,G;DIVL	F;K	E,I;AK	a1;A$1,E;U	a4;a1:M	J,J;V	a3;K	J,I;AK	a2;A$1,E;U	a4;a2:K	J,F;AK	a3;A$1,E;U	a4;a3:Q	E,E;a4:
A E,r0+24(FP)
O
a5:L	Tdiv(SB);l	E,E

TEXT ·Fn26016(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),G;H	4(G),J;A(F)(J*1),N;H	4(I),S;A(S)(F*1),S;K	N,S;V	a1;M	S,S;T	a0
B	E,m+0(FP)
A	G,G;B	G,32a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	32a,G;B$0,(F)(G*1);U	a1;a0:A	S,(F)(J*1)
O
a1:
O

TEXT ·Fn26030(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	8(I),J;A(J)(G*1),S;AI	S;A	S,(G)(J*1);H	4(I),J;A(J)(G*1),N;M	N,N;V	a0;A	I,J;AN	N,S;P(G)(J*1),S;A	S,I;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);a0:
O

TEXT ·Fn2608(SB),$0-32
D
B m+0(FP),E
q l0+8(FP),X0
q l1+16(FP),X1
AE	X0,X1;w	a0;q	·gcf64_3ff0000000000000(SB),X2;U	a1;a0:AV	X2,X2;a1:B	X1,E;BTCQ$63,E;B	E,X1;AE	X0,X1;w	a2;AV	X2,X2;a2:Aj	X2,X0
q X0,r0+24(FP)
O

TEXT ·Fn26093(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a3;a0:B	32(E),F;H	8(I),G;A(F)(G*1),G;M	G,G;T	a1;Q	F,F;U	a3;a1:H	24(I),G;A(G)(F*1),G;M	G,G;T	a2;H	12(I),G;a2:A	G,G;A(G)(F*1),F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn26124(SB),$72-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
U	a1;a0:P	F,I;P	J,N;AI	Y;a1:M	Y,Y;AY	a2;M	S,S;V	a0;A	I,60a;A	N,56a;A	Y,52a;A	I,F;A	N,I;A	S,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
B	m+0(FP),E
A	l1+12(FP),F
A	60a,I
A	l3+20(FP),J
A	56a,N
A	l4+24(FP),S
A	52a,Y;U	a0;a2:
O

TEXT ·Fn26221(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn26218(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),F;B	·_consts+1456(SB),G
A	l0+8(FP),J
P	J,G;A(F)(G*1),G;M	G,G;V	a0;P$-4,G;A	G,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),J
a0:B	·_consts+1456(SB),G;P	J,G;A$0,(F)(G*1);B	·_consts+1464(SB),G;P	J,G;A(F)(G*1),G;M	G,G;V	a1;P$-4,G;A	G,G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),J
a1:B	·_consts+1464(SB),E;P	J,E;A$0,(F)(E*1)
O
a2:
O

TEXT ·Fn2630(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;H-16(J),S;A	S,80(E);H-1(J),S;n	CL,(G)(S*1);H	32(I),S;A(G)(S*1),I;H-1(J),F;A$1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn2637(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn26403(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;A$16,G;U	a1;a0:H	8(N),J;B(J)(E*1),J;H	8(I),S;B	J,(E)(S*1);A	N,J;B(E)(J*1),J;A	I,S;B	J,(E)(S*1);P	F,I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26405(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A$64,G;U	a1;a0:A	I,52a;A	G,48a;A	N,F;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	52a,G
A	l1+12(FP),F
H(F)(G*1),I;A	48a,G;AI	G
B	m+0(FP),E
A	l2+16(FP),N
a1:M	G,G;T	a0
O

TEXT ·Fn26406(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),E;A$4,G;U	a1;a0:A	N,J;B(E)(J*1),J;A	I,S;B	J,(E)(S*1);H(I)(F*2),I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26409(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A$32,G;U	a1;a0:A	I,52a;A	G,48a;A	N,F;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
A	l1+12(FP),F
A	52a,G;H(G)(F*2),I;A	48a,G;AI	G
B	m+0(FP),E
A	l2+16(FP),N
a1:M	G,G;T	a0
O

TEXT ·Fn26410(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A$64,G;U	a1;a0:A	I,52a;A	G,48a;A	N,F;A$128,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
A	l1+12(FP),F
A	52a,G;H(G)(F*2),I;A	48a,G;AI	G
B	m+0(FP),E
A	l2+16(FP),N
a1:M	G,G;T	a0
O

TEXT ·Fn26414(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;A$8,G;U	a1;a0:H	8(N),J;B(J)(E*1),J;H	8(I),S;B	J,(E)(S*1);A	N,J;B(E)(J*1),J;A	I,S;B	J,(E)(S*1);P	F,I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26415(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;A$32,G;U	a1;a0:H	8(N),J;B(J)(E*1),J;H	8(I),S;B	J,(E)(S*1);A	N,J;B(E)(J*1),J;A	I,S;B	J,(E)(S*1);P	F,I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26420(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;A$4,G;U	a1;a0:H	8(N),J;B(J)(E*1),J;H	8(I),S;B	J,(E)(S*1);A	N,J;B(E)(J*1),J;A	I,S;B	J,(E)(S*1);P	F,I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26423(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;A$64,G;U	a1;a0:H	8(N),J;B(J)(E*1),J;H	8(I),S;B	J,(E)(S*1);A	N,J;B(E)(J*1),J;A	I,S;B	J,(E)(S*1);P	F,I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26425(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),E;A$8,G;U	a1;a0:A	N,J;B(E)(J*1),J;A	I,S;B	J,(E)(S*1);H(I)(F*2),I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26430(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A$16,G;U	a1;a0:A	I,52a;A	G,48a;A	N,F;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
A	l1+12(FP),F
A	52a,G;H(G)(F*2),I;A	48a,G;AI	G
B	m+0(FP),E
A	l2+16(FP),N
a1:M	G,G;T	a0
O

TEXT ·Fn26431(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A$64,G;U	a1;a0:A	I,52a;A	G,48a;A	N,F;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
A	l1+12(FP),F
A	52a,G;H(G)(F*2),I;A	48a,G;AI	G
B	m+0(FP),E
A	l2+16(FP),N
a1:M	G,G;T	a0
O

TEXT ·Fn26432(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A$32,G;U	a1;a0:A	I,52a;A	G,48a;A	N,F;A$128,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
A	l1+12(FP),F
A	52a,G;H(G)(F*2),I;A	48a,G;AI	G
B	m+0(FP),E
A	l2+16(FP),N
a1:M	G,G;T	a0
O

TEXT ·Fn26433(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),E;A$16,G;U	a1;a0:A	N,J;B(E)(J*1),J;A	I,S;B	J,(E)(S*1);H(I)(F*2),I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26436(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A$8,G;U	a1;a0:A	I,52a;A	G,48a;A	N,F;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
A	l1+12(FP),F
A	52a,G;H(G)(F*2),I;A	48a,G;AI	G
B	m+0(FP),E
A	l2+16(FP),N
a1:M	G,G;T	a0
O

TEXT ·Fn26438(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A$16,G;U	a1;a0:A	I,52a;A	G,48a;A	N,F;A$128,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
A	l1+12(FP),F
A	52a,G;H(G)(F*2),I;A	48a,G;AI	G
B	m+0(FP),E
A	l2+16(FP),N
a1:M	G,G;T	a0
O

TEXT ·Fn26443(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;B	G,56a;Q	N,N;U	a1;a0:A	I,48a;A	N,52a;P	N,J;A	J,J;R(G)(J*1),F;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);A	48a,G
A	l1+12(FP),F
H(F)(G*1),I;A	52a,N;AA	N
B	m+0(FP),E
B	56a,G
A	l3+20(FP),J
a1:K	N,$64;T	a0
O

TEXT ·Fn2645(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	8(F),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty3(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;A	I,N;A	F,I;A	N,F;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn26457(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;B	G,56a;Q	N,N;U	a1;a0:A	I,48a;A	N,52a;P	N,J;A	J,J;R(G)(J*1),F;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);A	48a,G
A	l1+12(FP),F
H(F)(G*1),I;A	52a,N;AA	N
B	m+0(FP),E
B	56a,G
A	l3+20(FP),J
a1:K	N,$32;T	a0
O

TEXT ·Fn26463(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;B	G,56a;Q	N,N;U	a1;a0:A	I,48a;A	N,52a;P	N,J;A	J,J;R(G)(J*1),F;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);A	48a,G
A	l1+12(FP),F
H(F)(G*1),I;A	52a,N;AA	N
B	m+0(FP),E
B	56a,G
A	l3+20(FP),J
a1:K	N,$16;T	a0
O

TEXT ·Fn2648(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn2654(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	12(N),S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;A	I,S;A	N,I;A	F,Y;A	S,F;A	Y,N;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn2655(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	4(N),S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;A	I,S;A	N,I;A	F,Y;A	S,F;A	Y,N;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn26640(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;A$8,G;U	a1;a0:A	I,J;B$-9187201950435737472,N;B	N,(E)(J*1);P	F,I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26643(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A$64,G;U	a1;a0:A	I,52a;A	G,48a;A$128,F;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);A	52a,G
A	l1+12(FP),F
H(F)(G*1),I;A	48a,G;AI	G
B	m+0(FP),E
a1:M	G,G;T	a0
O

TEXT ·Fn26651(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;A$4,G;U	a1;a0:A	I,J;B$-9187201950435737472,N;B	N,(E)(J*1);P	F,I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26652(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;A$16,G;U	a1;a0:A	I,J;B$-9187201950435737472,N;B	N,(E)(J*1);P	F,I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26660(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;A$32,G;U	a1;a0:A	I,J;B$-9187201950435737472,N;B	N,(E)(J*1);P	F,I;AI	G;a1:M	G,G;T	a0
O

TEXT ·Fn26777(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);H-1(I),F;K	F,$89;AJ	a1;H-91(I),F;K	F,$88;w	a0;A$1,F;U	a2;a0:P$-180,I;Ag	I;a1:B	32(E),F;B	·_consts+1472(SB),G;H(G)(I*2),G;A	G,G;d	G,F;An(F),F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn2692(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);K	F,$3;V	a0;AB	a0;B	32(E),E;B	·_consts+280(SB),G;P	I,G;A	F,(E)(G*1);B	·_consts+288(SB),F;P	I,F;K	N,$10;A$0,G;BC	N,G;A	G,(E)(F*1);a0:
O

TEXT ·Fn26923(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;B	·_consts+1480(SB),G;P	I,G;A(G)(E*1),I;K	I,$1;T	a0;B	·_consts+1488(SB),I;P	F,I;A(I)(E*1),I;M	I,I;T	a0;B	·_consts+1496(SB),I;P	I,F;R(E)(F*1),F;M$253,F;T	a0;A$0,(E)(G*1);a0:
O

TEXT ·Fn26933(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;H	380(I),J;A	F,(G)(J*1);B	·_consts+1504(SB),J;P	J,I;A(I)(G*1),I;M	I,I;V	a0;P$16,I;A(G)(I*1),I;B	·_consts+1512(SB),J;P(G)(I*1),J;A	J,I;A	F,(G)(I*1);a0:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn26944(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;H	384(I),J;A	F,(G)(J*1);B	·_consts+1504(SB),J;P	J,I;A(I)(G*1),I;M	I,I;V	a0;P$16,I;A(G)(I*1),I;B	·_consts+1520(SB),J;P(G)(I*1),J;A	J,I;A	F,(G)(I*1);a0:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn26947(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;M	F,F;V	a1;B	·_consts+1504(SB),J;P	J,I;A(I)(G*1),I;M	I,I;T	a0;A$1,E
A E,r0+16(FP)
O
a0:P$16,I;A(G)(I*1),I;B	·_consts+1528(SB),J;P(G)(I*1),J;A	J,I;A(I)(G*1),I;A	F,F;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O
a1:A$8,E
A E,r0+16(FP)
O

TEXT ·Fn26948(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;M	F,F;V	a1;B	·_consts+1504(SB),J;P	J,I;A(I)(G*1),I;M	I,I;T	a0;A$1,E
A E,r0+16(FP)
O
a0:P$16,I;A(G)(I*1),I;B	·_consts+1536(SB),J;P(G)(I*1),J;A	J,I;A(I)(G*1),I;A	F,F;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O
a1:A$8,E
A E,r0+16(FP)
O

TEXT ·Fn26967(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;M	F,F;V	a1;B	·_consts+1504(SB),J;P	J,I;A(I)(G*1),I;M	I,I;T	a0;A$1,E
A E,r0+16(FP)
O
a0:P$16,I;A(G)(I*1),I;B	·_consts+1544(SB),J;P(G)(I*1),J;A	J,I;A(I)(G*1),I;A	F,F;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O
a1:A$8,E
A E,r0+16(FP)
O

TEXT ·Fn26969(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;M	F,F;V	a1;B	·_consts+1504(SB),J;P	J,I;A(I)(G*1),I;M	I,I;T	a0;A$1,E
A E,r0+16(FP)
O
a0:P$16,I;A(G)(I*1),I;B	·_consts+1552(SB),J;P(G)(I*1),J;A	J,I;A(I)(G*1),I;A	F,F;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O
a1:A$8,E
A E,r0+16(FP)
O

TEXT ·Fn26970(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;M	F,F;V	a1;B	·_consts+1504(SB),J;P	J,I;A(I)(G*1),I;M	I,I;T	a0;A$1,E
A E,r0+16(FP)
O
a0:P$16,I;A(G)(I*1),I;B	·_consts+1560(SB),J;P(G)(I*1),J;A	J,I;A(I)(G*1),I;A	F,F;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O
a1:A$8,E
A E,r0+16(FP)
O

TEXT ·Fn27022(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;B	G,48a;B	·_consts+1456(SB),J;P	I,J;A(G)(J*1),I;P$11912,I;A$25060224,F;A$286,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);B	·_consts+1456(SB),G
A	l0+8(FP),J
P	J,G;B	48a,J;A(J)(G*1),I;P$12198,I
B	m+0(FP),E
A$25060224,F;A$286,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
O

TEXT ·Fn27052(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;Q	G,G;U	a1;a0:H(G)(I*1),J;A	J,J;A(E)(J*1),J;H(G)(F*1),N;A	N,N;P	J,J;A	J,(E)(N*1);P$4,G;a1:K	G,$32;T	a0
O

TEXT ·Fn27054(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;Q	G,G;U	a1;a0:H(G)(I*1),J;A	J,J;A(E)(J*1),J;H(G)(F*1),N;A	N,N;AC$2,J;A	J,(E)(N*1);P$4,G;a1:K	G,$128;T	a0
O

TEXT ·Fn27067(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	8(F),G;d	32(E),G;A(G),G;A	G,44a;u$7,G;P$-8,G;Ag	G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn26910(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;A	44a,F;u$7,F;A$128,I;AG	F,I;K	E,I;V	a0;B	32(G),F;B	·_consts+1568(SB),G
A	l0+8(FP),I
P	I,G;A$7,(F)(G*1);A$-1,E;U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn27071(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;H	16(F),G;A$17311,(E)(G*1);H	8(F),G;A$0,(E)(G*1);H	4(F),G;A	J,(E)(G*1);A	F,G;A	N,(E)(G*1);P$12,F;H	11232(I),G;A	G,(E)(F*1)
O

TEXT ·Fn27154(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+1576(SB),G;P	I,G;R(G)(F*1),G;B	·_consts+1584(SB),J;P	I,J;R(J)(F*1),J;P	J,G;B	·_consts+1592(SB),J;P	I,J;R(J)(F*1),J;B	·_consts+1600(SB),N;P	N,I;R(I)(F*1),F;P	J,F;K	F,G;A$0,E;A$2,F;BC	F,E;A$1,F;Aa	F,E
A E,r0+16(FP)
O

TEXT ·Fn27168(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);Ah$390,N,G;P	I,G;A	G,68a;Ah$30,J,J;A	J,64a;H(G)(J*1),G;H	12838(G),G;A	G,56a;Q$1,N;H-14(N),J;Ag	J;R	SIB,N;A	N,60a;H	8(F),I;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn27039(SB);C 24a,E
B	m+0(FP),G
B	32(G),G
A	l1+12(FP),J
P$32,J;R(G)(J*1),J;A	68a,S;A	64a,Y;P	Y,S;M	J,J;V	a0;A	60a,I;H-1(I),J;H(S)(I*2),N;H	12838(N),N;A	N,N;z(G)(N*1),S;A	S,Y;AG$4,S;K	J,$1;A$1,W;As	W,J;K	I,$3;Aq	BL;R	BL,I;H(I)(S*1),I;H	4(I),I;A	56a,S;Q	F,F;U	a2;a0:R	AL,E
A E,r0+24(FP)
O
a1:P$2,S;A	W,F;a2:A	S,W;AD	AL,X;z(G)(W*1),g;K	F,X;y	a3;H-32768(g),X;Ag	X;C	I,j;A	F,r;B	j,F;AM	F,X;P	g,X;U	a4;a3:C	I,j;A	F,X;B	j,F;A	g,r;AG	F,g;k	g,r;A	r,F;A	X,r;A	F,X;a4:AW	X,(G)(W*1);H	1(r),W;K	J,W;T	a1;z(G)(N*1),F;K	Y,$32;BB	BL;R	BL,I;P	I,F;AW	F,(G)(N*1);U	a0

TEXT ·Fn27191(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	20(I),G;A(G)(F*1),J;M	J,J;V	a0;A	G,36a;H-4(J),G;A	G,G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,G
A	l0+8(FP),I
a0:B$0,(F)(G*1);H	36(I),G;A(G)(F*1),J;M	J,J;V	a1;A	G,36a;H-4(J),G;A	G,G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,G
A	l0+8(FP),I
a1:B$0,(F)(G*1);H	48(I),G;A(G)(F*1),J;M	J,J;V	a2;A	G,36a;H-4(J),G;A	G,G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;A	36a,G;a2:A$0,(F)(G*1)
O

TEXT ·Fn27192(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	44(I),J;A(J)(G*1),N;H	12(I),J;A(J)(G*1),J;P$31,J;u$1073741792,J;AN	J,N;AC$2,N;M	N,N;V	a0;H	36(I),J;A(J)(G*1),I;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);a0:
O

TEXT ·Fn27202(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+1608(SB),J;P	I,J;A(J)(G*1),J;M	J,J;T	a0;A$-1,E
A E,r0+16(FP)
O
a0:H(I)(J*4),J;B	·_consts+1616(SB),S;P	S,J;A(J)(G*1),G;P$1228,G;A	F,I;A	G,F;A$148,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn27207(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	8(I),J;A	J,60a;Q	N,N;U	a1;a0:BB	DL;R	DL,G;A	G,48a;k	W,S;A	J,I;A	S,F;A	X,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn27038(SB);A	56a,G;C	G,N
B	m+0(FP),E
B	32(E),G;A	52a,J;AI	J;C	J,F;A	48a,S;AC	F,S;C	S,S;ORQ	S,N
A	l0+8(FP),I
A	J,F;A	60a,J;a1:M	F,F;AY	a2;A	N,56a;A	F,52a;H	24(I),S;A(G)(S*1),S;H	28(I),Y;z(G)(Y*1),G;A	G,Y;u$-256,G;AG$1,G;H	4(G),W;A	W,X;AC$16,W;K	S,W;A$0,g;A	W,j;Au	g,W;AJ	a0;k	G,Y;H-4(Y),G;K	S,j;A	G,X;U	a0;a2:A	N,E
A E,r0+16(FP)
O

TEXT ·Fn27215(SB),$0-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;B	·_consts+1624(SB),J;H(J)(I*4),I;A	I,I;A(I)(G*1),I;M	N,N;V	a0;A$25341648,E;U	a1;a0:A$25341808,E;a1:H(E)(F*4),F;A	F,F;A(F)(G*1),F;AN	F,I;C	I,F;BA$1000,F,E
B E,r0+24(FP)
O

TEXT ·Fn27221(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;U	a1;a0:AI	F;a1:M	F,F;V	a2;H(F)(I*1),J;H-1(J),J;A	J,J;R(G)(J*1),E;M	E,E;V	a0
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn27223(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;U	a1;a0:B	32(E),G
A	l1+12(FP),F
A	l0+8(FP),I
a1:H	8(F),J;R(G)(J*1),G;M$7,G;V	a4;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn26909(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;M	E,E;T	a2;B	32(F),G;B	F,E
A	l1+12(FP),F
A	l0+8(FP),I
U	a1;a2:B	F,E
A	l0+8(FP),I
A$7,F;A$8541521,N;Q	J,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn26098(SB)
B	m+0(FP),E
K	40(E),$0;V	a0;a3:
O
a4:
O

TEXT ·Fn27249(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	204(I),J;A(J)(G*1),J;H-1(J),S;K	S,$65535;AB	dm;H	208(I),S;A(G)(S*1),S;H-1(S),Y;K	Y,$65535;AB	dl;H	216(I),Y;A(Y)(G*1),Y;K	Y,$65536;AB	dk;H	220(I),W;A(W)(G*1),W;K	W,$65536;AB	dj;M	Y,Y;V	a0;K	Y,J;AJ	di;a0:M	W,W;V	a1;K	W,S;AJ	dh;M	W,W;a1:v	W,S;M	Y,Y;v	Y,J;A	S,S;A	J,J;Ak	J,S;f	S,$1073741824;AB	dg;H	236(I),J;A(J)(G*1),J;AI	J;K	J,$999999999;AB	df;H	232(I),J;A(J)(G*1),J;AI	J;K	J,$999999999;AB	de;H	200(I),J;A(J)(G*1),J;K	J,$2;AB	dd;H	308(I),S;A(S)(G*1),S;K	S,$2000000;AB	dc;H	316(I),S;A(S)(G*1),S;K	S,$63;AB	db;H	312(I),Y;A(Y)(G*1),Y;K	Y,S;AB	da;H	120(F),S;A(S)(G*1),S;K	S,$1;AB	d9;H	192(F),Y;R(Y)(G*1),Y;K	Y,$3;AB	d8;H	193(F),W;R(W)(G*1),W;K	W,$6;AB	d7;H	200(F),W;A(G)(W*1),W;K	W,$1;AT	d6;H	204(F),W;A(G)(W*1),W;K	W,$1;AB	d5;H	192(I),W;A	W,W;A(W)(G*1),W;K	W,$2;AB	d4;H	196(I),X;A(X)(G*1),X;K	X,$64;AB	d3;H	288(I),X;A(X)(G*1),X;K	X,$3;AB	d2;H	320(I),g;A(g)(G*1),g;K	g,$100;AB	d1;H	324(I),g;A(g)(G*1),g;K	g,$100;AB	d0;H	340(I),g;A(g)(G*1),g;K	g,$100;AB	cz;H	356(I),g;A(g)(G*1),g;K	g,$1;AB	cy;H	252(I),g;A(g)(G*1),g;K	g,$100;AB	cx;H	244(I),g;A(G)(g*1),g;K	g,$3;AB	cw;H	248(I),j;A(j)(G*1),j;K	j,$48;AB	cv;K	W,$2;T	a2;M	j,j;T	cu;H	364(I),j;A(j)(G*1),j;M	j,j;T	ct;a2:H	64(F),j;A(j)(G*1),j;K	j,$47;AB	cs;H	68(F),r;A(r)(G*1),r;K	r,$47;AB	cr;M	r,r;T	a3;A	S,N;U	a4;a3:K	j,$2;A	S,N;A$2,S;BC	S,j;K	r,j;AJ	cq;a4:H	72(F),S;A(S)(G*1),S;K	S,$5;AB	cp;H	76(F),j;A(j)(G*1),j;K	j,$5;AB	co;K	j,S;AJ	cn;H	256(I),j;A(j)(G*1),j;K	j,$3;AB	cm;H	260(I),j;A(j)(G*1),j;P$-8,j;K	j,$8;AB	cl;H	264(I),j;A(G)(j*1),j;P$-8,j;K	j,$8;AB	ck;H	268(I),j;A(j)(G*1),j;K	j,$4;AB	cj;H	272(I),j;A(j)(G*1),j;P$-8,j;K	j,$8;AB	ci;H	276(I),j;A(j)(G*1),j;P$-8,j;K	j,$8;AB	ch;H	280(I),j;A(j)(G*1),j;AI	j;K	j,$62;AB	cg;H	284(I),j;A(j)(G*1),j;AI	j;K	j,$62;AB	cf;H	268(F),j;A(j)(G*1),j;K	j,$2;AB	ce;H	264(F),j;A(G)(j*1),j;K	j,$2;AB	cd;H	528(F),j;A(j)(G*1),j;K	j,$1;AB	cc;H	524(F),j;A(j)(G*1),j;K	j,$1;AB	cb;H	4(F),j;A(j)(G*1),j;K	j,$1;AB	ca;H	8(F),j;A(j)(G*1),j;K	j,$2;AB	c9;A	F,j;A(j)(G*1),j;M	j,j;Am	c8;K	W,$1;A$9,W;A$12,r;Aa	r,W;K	j,W;AB	c7;H	12(F),W;A(W)(G*1),W;K	W,$6;AB	c6;H	240(F),W;A(W)(G*1),W;K	W,$2;AB	c5;H	376(I),W;A(W)(G*1),W;K	W,$1;AB	c4;H	244(F),j;A(G)(j*1),j;K	j,$1;AB	c3;H	92(F),j;A(j)(G*1),j;K	j,$1;AB	c2;H	28(F),j;A(j)(G*1),j;K	j,$1;AB	c1;H	32(F),j;A(j)(G*1),j;K	j,$1;AB	c0;H	36(F),j;A(j)(G*1),j;K	j,$6;AB	bz;H	40(F),j;A(j)(G*1),j;K	j,$6;AB	by;H	44(F),j;A(j)(G*1),j;K	j,$1;AB	bx;H	380(I),j;A(j)(G*1),j;K	j,$1;AB	bw;M	Y,Y;V	a5;M	W,W;T	bv;a5:H	16(F),W;A(W)(G*1),W;K	W,$7;AB	bu;H	20(F),W;A(W)(G*1),W;K	W,$1;AB	bt;A	Y,52a;H	56(F),W;A(W)(G*1),W;K	W,$15;AB	bs;H	60(F),W;A(W)(G*1),W;K	W,$6;AB	br;H	104(F),W;A(W)(G*1),W;K	W,$63;AB	bq;H	224(I),W;A(W)(G*1),W;H-8(W),r;K	r,$4;AB	bp;A	S,48a;H	228(I),r;A(G)(r*1),r;H-8(r),S;K	S,$4;AB	bo;K	r,W;AB	bn;H	208(F),S;A(G)(S*1),S;K	S,$2;AB	bm;K	g,$2;AJ	ab;H	296(I),S;A(S)(G*1),S;H	292(I),r;A(r)(G*1),r;A	S,E;A$2290649225,Y;Ak	Y,E;M	r,r;V	bl;AZ$39,E;Ah$240,E,Y;K	S,Y;T	bk;K	S,$480;AJ	bj;H(Y)(r*1),S;H-56(S),S;A	S,S;d	G,S;q	·gcf64_3fe0000000000000(SB),X0;Aw(S),X0;AE	X0,X0;T	a6;JPC	a7;a6:Q	S,S;U	aa;a7:q	·gcf64_c1e0000000000000(SB),X1;AE	X0,X1;AJ	a8;A$-2147483648,S;U	aa;a8:q	·gcf64_41e0000000000000(SB),X1;AE	X1,X0;AJ	a9;A$2147483647,S;U	aa;a9:Az	X0,S;aa:H-1(E),Y;K	S,Y;T	bi
B	m+0(FP),E
A	52a,Y;ab:H	532(F),S;A(S)(G*1),S;K	S,$-1;V	ad;M	g,g;T	ac;K	S,$1;T	bh;ac:K	S,g;Am	bg;ad:K	J,$1;T	af;M	j,j;T	ae;K	W,$10;w	ag;U	bf;ae:A$9426267,J;U	dn;af:K	J,$2;V	ag;K	W,$10;AB	bf;ag:H	912(I),J;A(J)(G*1),J;K	X,$3;T	ah;K	J,$3;AJ	ai;A$9163431,J;U	dn;ah:M	J,J;T	be;ai:H	212(F),J;A(J)(G*1),J;AI	J;K	J,$21;AB	bd;H	216(F),J;A(J)(G*1),J;AI	J;K	J,$17;AB	bc;H	220(F),J;A(J)(G*1),J;K	J,$17;AB	bb;H	228(F),S;A(G)(S*1),S;K	S,$1;AB	ba;H	464(F),S;AR	X,g;A(S)(G*1),S;M	g,g;T	aj;K	S,$10001;AJ	ak;A$9161164,J;U	dn;aj:M	S,S;T	b9;ak:H	80(F),S;A(S)(G*1),S;K	S,$8;V	b8;A	S,W;u$-4,S;K	S,$4;V	b7;K	W,$11;AB	b6;H	100(F),S;A(S)(G*1),S;K	S,$1;AB	b5;H	176(F),S;A(S)(G*1),S;K	S,$2;AB	b4;H	256(F),S;A(S)(G*1),S;K	S,$16;AB	b3;M	N,N;V	al;M	Y,Y;T	b2;H	188(F),S;A(S)(G*1),S;M	S,S;T	b1;al:H	316(F),S;A(S)(G*1),S;P$-3,S;K	S,$4;AB	b0;H	320(F),S;A(S)(G*1),S;K	S,$1;AB	az;H	428(F),S;A(S)(G*1),S;K	S,$1;AB	ay;H	432(F),S;A(S)(G*1),S;K	S,$1;AB	ax;H	436(F),Y;A(Y)(G*1),Y;K	Y,$1;AB	aw;M	J,J;T	am;AR	S,Y;M	Y,Y;T	av;am:H	140(F),J;A(J)(G*1),J;K	J,$3;AB	au;H	508(F),J;A(J)(G*1),J;K	J,$3;AB	at;H	512(F),J;A(J)(G*1),J;K	J,$3;AB	as;H	516(F),J;A(J)(G*1),J;K	J,$3;AB	ar;H	520(F),J;A(J)(G*1),J;K	J,$3;AB	aq;H	284(F),J;A(J)(G*1),J;H-4(J),S;K	S,$124;AB	ap;H	288(F),S;A(S)(G*1),S;H-4(S),Y;K	Y,$124;AB	ao;K	S,J;AJ	an;Q	J,J;U	ds;an:A$9160137,J;U	dn;ao:A$9162115,J;U	dn;ap:A$9162156,J;U	dn;aq:A$9163124,J;U	dn;ar:A$9163087,J;U	dn;as:A$9163201,J;U	dn;at:A$9163161,J;U	dn;au:A$9162977,J;U	dn;av:A$9480299,J;U	dn;aw:A$9163686,J;U	dn;ax:A$9163726,J;U	dn;ay:A$9164229,J;U	dn;az:A$9164277,J;U	dn;b0:A$9162226,J;U	dn;b1:A$9489142,J;U	dn;b2:A$9489203,J;U	dn;b3:A$9162420,J;U	dn;b4:A$9161720,J;U	dn;b5:A$9161422,J;U	dn;b6:A$9163240,J;U	dn;b7:A$9457555,J;U	dn;b8:A$9457428,J;U	dn;b9:A$9475399,J;U	dn;ba:A$9164326,J;U	dn;bb:A$9161642,J;U	dn;bc:A$9161797,J;U	dn;bd:A$9162905,J;U	dn;be:A$8686526,J;U	dn;bf:A$9413262,J;U	dn;bg:A$9451091,J;U	dn;bh:A$9489493,J;U	dn;bi:
B	m+0(FP),E
A$8513686,J;U	dn;bj:
B	m+0(FP),E
A$9448833,J;U	dn;bk:
B	m+0(FP),E
A$9448184,J;U	dn;bl:
B	m+0(FP),E
A$9448101,J;U	dn;bm:A$9164962,J;U	dn;bn:A$8822483,J;U	dn;bo:A$9163349,J;U	dn;bp:A$9163298,J;U	dn;bq:A$9162791,J;U	dn;br:A$9162562,J;U	dn;bs:A$9162595,J;U	dn;bt:A$9163899,J;U	dn;bu:A$9162197,J;U	dn;bv:A$9467908,J;U	dn;bw:A$9164131,J;U	dn;bx:A$9163944,J;U	dn;by:A$9162501,J;U	dn;bz:A$9162530,J;U	dn;c0:A$9163874,J;U	dn;c1:A$9163848,J;U	dn;c2:A$9163974,J;U	dn;c3:A$9164052,J;U	dn;c4:A$9164161,J;U	dn;c5:A$9161890,J;U	dn;c6:A$9162464,J;U	dn;c7:A$9162042,J;U	dn;c8:A$9162042,J;U	dn;c9:A$9163471,J;U	dn;ca:A$9164092,J;U	dn;cb:A$9164018,J;U	dn;cc:A$9163806,J;U	dn;cd:A$9163388,J;U	dn;ce:A$9163510,J;U	dn;cf:A$9162861,J;U	dn;cg:A$9162820,J;U	dn;ch:A$9164435,J;U	dn;ci:A$9164358,J;U	dn;cj:A$9161538,J;U	dn;ck:A$9164515,J;U	dn;cl:A$9164593,J;U	dn;cm:A$9164913,J;U	dn;cn:A$8504267,J;U	dn;co:A$9162631,J;U	dn;cp:A$9162668,J;U	dn;cq:A$9165682,J;U	dn;cr:A$9164763,J;U	dn;cs:A$9164816,J;U	dn;ct:A$9165563,J;U	dn;cu:A$9165594,J;U	dn;cv:A$9161330,J;U	dn;cw:A$9161273,J;U	dn;cx:A$9165353,J;U	dn;cy:A$9161590,J;U	dn;cz:A$9165310,J;U	dn;d0:A$9165233,J;U	dn;d1:A$9165271,J;U	dn;d2:A$9161495,J;U	dn;d3:A$9161379,J;U	dn;d4:A$9161976,J;U	dn;d5:A$9163766,J;U	dn;d6:A$9164197,J;U	dn;d7:A$9164668,J;U	dn;d8:A$9164720,J;U	dn;d9:A$8767191,J;U	dn;da:A$9159059,J;U	dn;db:A$9162754,J;U	dn;dc:A$9165432,J;U	dn;dd:A$9164869,J;U	dn;de:A$9165519,J;U	dn;df:A$9165475,J;U	dn;dg:A$9165196,J;U	dn;dh:A$9158142,J;U	dn;di:A$9159946,J;U	dn;dj:A$9162267,J;U	dn;dk:A$9162316,J;U	dn;dl:A$9162392,J;U	dn;dm:A$9162364,J;dn:A	I,S;A	J,(G)(S*1);A$8,G;do:M	G,G;T	dp
A	I,l0+8(FP)
P$1076,I;A$588,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
B	m+0(FP),E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn27256(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	dq;A	E,G;dp:A	G,E
A E,r0+16(FP)
O
dq:Q	E,E
A E,r0+16(FP)
O
dr:AA	J;ds:K	J,$32;V	dt;H(J)(F*1),S;H	468(S),S;A	S,S;R(G)(S*1),S;K	S,$31;V	dr;K	S,$32;V	dr;H-12(S),Y;R	R9B,Y;A	S,W;u$250,S;H-28(W),X;R	R11B,X;K	W,$28;BB	R10B;R	R10B,W;K	Y,$254;BB	R9B;R	R9B,Y;u	Y,W;K	S,$2;AF	R8B;R	R8B,S;u	W,S;K	X,$248;BB	R9B;R	R9B,Y;M	Y,S;T	dr;A$9017900,J;U	dn;dt:H	196(F),J;A(J)(G*1),J;K	J,$1000;w	du;A$9165394,J;U	dn;du:H	540(F),J;A(J)(G*1),J;K	J,$3;w	dv;A$9163018,J;U	dn;dv:H	544(F),J;A(J)(G*1),J;K	J,$1;w	dw;A$8767246,J;U	dn;dw:H	548(F),J;A(J)(G*1),J;K	J,$1;w	dx;A$8767367,J;U	dn;dx:H	124(F),J;A(J)(G*1),J;K	J,$3;w	dy;A$9163056,J;U	dn;dy:H	560(F),J;A(J)(G*1),J;K	J,$1;w	dz;A$8767287,J;U	dn;dz:H	564(F),J;A(J)(G*1),J;K	J,$1;w	e0;A$8767325,J;U	dn;e0:H	572(F),J;A(J)(G*1),J;K	J,$1;w	e1;A$8767217,J;U	dn;e1:H	568(F),J;A(J)(G*1),J;H	1(J),S;K	S,$6;w	e2;A$9162705,J;U	dn;e2:K	J,$-1;V	e3;A	48a,S;K	J,S;Am	e5;e3:H	576(F),J;A(J)(G*1),J;AI	J;K	J,$2;AK	e4;Q	G,G;U	do;e4:A$9163545,J;U	dn;e5:A$8504418,J;U	dn

TEXT ·Fn27251(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$2824,I;A(I)(G*1),I;P$228,I;A	F,F;A(F)(G*1),F;A(I)(G*1),I;K	F,$127;AT	a0;B	·_consts+1632(SB),J;P	J,I;A	F,(G)(I*1);a0:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn27394(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;M	F,F;y	a0;A$8,E
A E,r0+16(FP)
O
a0:P$2824,I;A(I)(G*1),I;P$228,I;A(I)(G*1),I;B	·_consts+1640(SB),J;P	I,J;A	F,(G)(J*1);B	·_consts+1648(SB),F;P	I,F;A$0,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn27397(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;K	F,$1;AB	a0;P$2824,I;A(I)(G*1),I;P$228,I;B	·_consts+1656(SB),J;P(G)(I*1),J;A	J,I;A	F,(G)(I*1);Q	E,E;U	a1;a0:A$8,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn27398(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),F;M	F,F;y	a0;A$8,E
A E,r0+16(FP)
O
a0:H	1908(I),J;A	F,(G)(J*1);H	2824(I),F;A(F)(G*1),F;P$228,F;B	·_consts+1648(SB),I;P(G)(F*1),I;A	I,F;A$0,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn27417(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,J;A(J)(G*1),J;M	J,J;T	a0;A$8,E
A E,r0+16(FP)
O
a0:H	2824(I),S;A(S)(G*1),S;P$228,S;A(S)(G*1),F;P$257952,F;A	J,I;A$64,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2744(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),E;B	·_consts+296(SB),G;P	I,G;A(G)(E*1),G;A	F,F;A	G,(E)(F*1);B	·_consts+304(SB),F;P	I,F;A(F)(E*1),F;A	N,G;A	F,(E)(G*1);B	·_consts+312(SB),F;P	I,F;A(F)(E*1),F;A	J,G;A	F,(E)(G*1);B	·_consts+320(SB),F;P	I,F;A(F)(E*1),F;A	S,G;A	F,(E)(G*1)
O

TEXT ·Fn27463(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;B	·_consts+1664(SB),S;P	I,S;A$-1,(G)(S*1);B	·_consts+1672(SB),S;P	I,S;A(G)(S*1),S;A(G)(S*1),S;P$155,S;z(G)(S*1),N;H	86064(I),F;u$7,N;A$1,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn27462(SB)
O

TEXT ·Fn2747(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);A$24,I;B E,(Z);A I,8a;L ·gcasmFwdFn11474(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;V	a0;B	32(F),F;H	20(E),G
A	l3+20(FP),I
A	I,(F)(G*1);H	16(E),G
A	l2+16(FP),I
A	I,(F)(G*1);H	12(E),G
A	l1+12(FP),I
A	I,(F)(G*1);H	4(E),G
A	l0+8(FP),I
A	I,(F)(G*1);A	E,G;A$0,(F)(G*1);a0:
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn27471(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;P	I,F;U	a1;a0:AI	F;a1:A	F,G;R(E)(G*1),I;AA	I;n	BL,(E)(G*1);R	BL,G;K	G,I;T	a0
O

TEXT ·Fn27485(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
H(F)(F*1),G;K	I,G;AJ	a3;K	N,G;w	a0;A	N,F;U	a2;a0:K	N,F;AJ	a1;k	F,N;H(N)(N*1),F;U	a2;a1:k	N,F;H(F)(F*1),F;H-1(F),F;a2:z	F,E
A E,r0+24(FP)
O
a3:A	I,G;k	F,I;H-1(I),F;z	F,F;k	N,G;AI	G;z	G,G;H(F)(F*1),I;K	G,I;w	a4;A	G,F;U	a6;a4:K	G,F;AJ	a5;k	F,G;H(G)(G*1),F;U	a6;a5:k	G,F;H(F)(F*1),F;H-1(F),F;a6:z	F,E
A E,r0+24(FP)
O

TEXT ·Fn27489(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
H(I)(I*1),G;H-1(G),G;z	G,G;A	G,60a;H(F)(I*1),J;H-1(J),J;z	J,F;H(N)(I*1),J;H-1(J),J;z	J,N;A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·Fn27485(SB);C 24a,E;A	60a,G;Q	F,F;Q	I,I;A$-1,J;U	a1;a0:H	1(Y),F;a1:C	I,N;H	2(F),S;M	F,F;A$3,Y;v	S,Y;C	Y,S;A	F,Y;B	S,F;A$3,W;AC	F,W;C	W,W;d	N,W;K	G,W;AY	a2;A$1,I;AC	F,I;C	I,I;d	N,I;AA	J;K	E,I;y	a0;K	J,$1;A$1,F;BC	F,J;H(J)(Y*1),F;H	3(F),F;U	a5;a2:k	I,G;z	G,J;K	J,$2;AJ	a3;k	I,E;z	E,I;z	G,G;AQ(G)(G*1),G;AQ	1(G),G;BSRQ	G,G;d$-32,G;NEGQ	G;Q$31,G;C	G,F;A$2,N;AC	F,N;k	J,N;K	I,N;BG	BL;R	BL,I;P	I,G;U	a4;a3:Q	G,G;a4:H(G)(Y*1),F;a5:A	F,E
A E,r0+24(FP)
O

TEXT ·Fn27499(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	436(I),G;A(F)(G*1),G;M	G,G;V	a2;H	450(I),G;R(G)(F*1),G;K	G,$1;T	a0;A	I,G;R(G)(F*1),F;M	F,F;AU	CL;R	CL,F;U	a1;a0:A$1,F;a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn27510(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),F;A	F,44a;H-16(F),G;P$-4,F;d	32(E),F;A	G,80(E);A$0,(F);A	I,I;B	I,48a;B E,(Z);B I,8a;L ·gcasmFwdFn26906(SB);C 16a,E;K	E,$8;AB	a3;A	44a,F;K	F,$4;V	a2
A	l1+12(FP),G
M	G,G;V	a1;K	E,$4;AB	a0
B	m+0(FP),J
B	32(J),N;B	48a,I;Q	S,S;U	a6;a0:A$-1,E;U	a4;a1:A$-1,E;U	a4;a2:A$-1,E;U	a4;a3:A$-1,E;a4:A	44a,F
B	m+0(FP),G
A	F,80(G);M	E,E;AF	CL;R	CL,E
A E,r0+16(FP)
O
a5:B	I,Y;u$127,Y;H(S)(G*1),W;A	W,W;AZ$7,I;AA	S;Al	I,I;A$-128,X;A$0,g;Aa	g,X;AR	X,Y;n	R9B,(N)(W*1);a6:K	E,S;T	a5;H-4(F),G;A	G,G;A	E,(N)(G*1);Q	E,E;U	a4

TEXT ·Fn27563(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+1680(SB),G;P	I,G;A(G)(F*1),G;K	G,$1;w	a0;Q	F,F;U	a2;a0:B	·_consts+1688(SB),G;P	I,G;A(G)(F*1),G;K	G,$1;w	a1;Q	F,F;U	a2;a1:B	·_consts+1696(SB),G;P	I,G;A(G)(F*1),F;K	F,$2;BB	CL;R	CL,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn27567(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
R	Popcnt(SB),G;M	G,G;V	a0;Q	G,G;BI	I,G;U	a1;a0:
A	I,l0+8(FP)
A	I,E;A E,(Z);L ·gcasmBitsOnesCount32(SB);B 8a,E
A	l0+8(FP),I
B	E,G;a1:K	G,$1;V	a2;Q	G,G;U	a4;a2:BTSQ$32,I;BSFQ	I,G;K	G,$7;w	a3;Q	G,G;U	a4;a3:AC$3,G;A	G,F;B$1084251531714232320,G;AZ	F,G;a4:R	DL,E
A E,r0+16(FP)
O

TEXT ·Fn27568(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+1704(SB),G;P	I,G;A(G)(F*1),G;M	G,G;T	a1;A	I,G;B	·_consts+1712(SB),J;P(F)(G*1),J;A	J,G;A(F)(G*1),G;M	G,G;T	a0;A$1,E
A E,r0+16(FP)
O
a0:B	·_consts+1720(SB),G;P	I,G;R(F)(G*1),F;K	F,$1;AU	CL;R	CL,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn2761(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8467207,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn27628(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;A	N,S;Q	Y,Y;Q	W,W;U	a1;a0:H	32768(X),Y;Ag	Y;P$2,N;AA	W
B	m+0(FP),E
A	l1+12(FP),F
a1:A	N,X;z(X)(G*1),X;H(Y)(X*1),Y;H	32768(Y),Y;Ag	Y;z	Y,Y;K	Y,$4;AB	a2;A$4,Y;a2:K	Y,$32767;AJ	a3;A$32767,Y;a3:B	·_consts+1728(SB),g;H(I)(W*4),j;A	j,j;A	Y,r;AQ(r)(r*1),r;AQ	1(r),r;BSRQ	r,r;d$-32,r;NEGQ	r;Q$31,r;P$-14,r;Ag	r;C	r,E;B	E,F;AC	F,Y;AC$8,Y;P$16384,Y;AG$15,Y;H-255(Y),E;Ag	E;AG$23,E;AR	Y,E;R	AL,Y;H(g)(Y*2),Y;A	Y,Y;z(Y)(G*1),Y;AC$9,r;P	r,Y;A	Y,(G)(j*1);M	X,X;T	a0;A	S,52a
A	J,l3+20(FP)
A	l1+12(FP),Y
A	Y,Y;A(G)(Y*1),I;H	10(S),F
B	m+0(FP),E
A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn27624(SB)
A	l1+12(FP),G
P$4,G
B	m+0(FP),E
d	32(E),G;A(G),I;A	52a,F;P$148,F
A	l3+20(FP),N
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn27624(SB)
O

TEXT ·Fn27924(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;A	80(E),X;A	X,84a;H-16(X),g;A	g,88a;H-32(X),g;A	g,80(E);H-24(X),j;A	j,92a;B$0,(G)(j*1);A	g,j;B	j,96a;B$0,(G)(j*1);H-24(X),W;A$8,S;A	S,Y;A	g,X;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;A X,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),G
B	32(G),g;A	92a,j;B(j)(g*1),j;d$8,j;AZ$4,j
A	l4+24(FP),r
A	r,r;A	j,(g)(r*1);B	96a,j;B(j)(g*1),j;d$2,j;AZ$2,j;B	r,E;A	84a,r;H-4(r),F;A	F,F;A	j,(g)(F*1);A	88a,j;A	j,80(G);A(g)(E*1),E;A	r,80(G)
A E,r0+32(FP)
O

TEXT ·Fn27925(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;A	80(E),X;A	X,84a;H-16(X),g;A	g,88a;H-32(X),g;A	g,80(E);H-24(X),j;A	j,92a;B$0,(G)(j*1);A	g,j;B	j,96a;B$0,(G)(j*1);H-24(X),W;A$8,S;A	S,Y;A	g,X;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;A X,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),G
B	32(G),g;A	92a,j;B(j)(g*1),j;BE$-128,j;AZ$8,j
A	l4+24(FP),r
A	r,r;A	j,(g)(r*1);B	96a,j;B(j)(g*1),j;d$8,j;AZ$4,j;B	r,E;A	84a,r;H-4(r),F;A	F,F;A	j,(g)(F*1);A	88a,j;A	j,80(G);A(g)(E*1),E;A	r,80(G)
A E,r0+32(FP)
O

TEXT ·Fn28204(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$128,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28210(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$128,S;A$64,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28216(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$64,S;A$128,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28222(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$64,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28228(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$64,S;A$32,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28234(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$32,S;A$64,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28240(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$32,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28246(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$32,S;A$16,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28252(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A$32,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28258(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28263(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A$8,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28268(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$8,S;A$16,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28273(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$8,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28276(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$8,S;A$4,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28279(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$4,S;A$8,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28282(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$4,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28286(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$4,S;A$16,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28289(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A$4,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28293(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$8,S;A$32,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28297(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$32,S;A$8,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28301(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A$64,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28306(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$64,S;A$16,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28201(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28318(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$128,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28324(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$128,S;A$64,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28330(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$64,S;A$128,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28336(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$64,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28342(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$64,S;A$32,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28348(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$32,S;A$64,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28354(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$32,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28360(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$32,S;A$16,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28366(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A$32,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28372(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28377(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A$8,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28382(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$8,S;A$16,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28387(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$8,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28390(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$8,S;A$4,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28393(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$4,S;A$8,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28396(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$4,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28400(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$4,S;A$16,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28403(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A$4,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28407(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$8,S;A$32,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28411(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$32,S;A$8,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28415(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$16,S;A$64,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28420(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;Q	Y,Y;U	a1;a0:A	Y,76a;H(Y)(N*1),W;A	W,W;A(G)(W*1),N;A$64,S;A$16,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28315(SB);C 32a,E
B	m+0(FP),G
B	32(G),W
A	l4+24(FP),S
A	76a,Y;H(Y)(S*1),X;A	X,X;A	E,(W)(X*1);P$4,Y;B	G,E
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
B	W,G;a1:K	Y,$16;T	a0
O

TEXT ·Fn28521(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;A	I,G;MOVSS(E)(G*1),X0;H(I)(N*4),G;A	G,G;MOVSS(E)(G*1),X1;A	F,G;H(F)(N*4),F;A	F,F;Aj	X0,X2;ADDSS	X1,X0;SUBSS	X1,X2;MOVSS	X0,(E)(G*1);MOVSS	X2,(E)(F*1)
O

TEXT ·Fn28551(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;B	G,40a;A(G)(F*1),J;M	J,J;V	a0;H-4(J),G;A	G,G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;B	40a,G
A	l0+8(FP),I
a0:H	4(I),J;A(J)(F*1),J;M	J,J;V	a1;H-4(J),G;A	G,G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;B	40a,G
A	l0+8(FP),I
a1:H	8(I),J;A(J)(F*1),N;M	N,N;V	a2;A	J,36a;H-4(N),G;A	G,G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	40a,G;A	36a,J;a2:B$0,(F)(J*1);B$0,(F)(G*1)
O

TEXT ·Fn28570(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;B	G,40a;A(G)(F*1),J;U	a1;a0:H	664(J),G;P$-4,J;A	J,J;A(F)(J*1),I;A(F)(G*1),F;A	F,36a;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;B	40a,G;A	36a,J;a1:M	J,J;T	a0;B$0,(F)(G*1)
O

TEXT ·Fn28571(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;Q	E,E;U	a1;a0:AI	F;P$2,I;a1:A	I,J;d	G,J;An(J),J;AN	J,J;A	J,J;d	J,E;K	F,$1;T	a0
B E,r0+16(FP)
O

TEXT ·Fn28579(SB),$160-40
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;H	40(I),J;H	32(I),N;A(N)(G*1),N;A	N,120a;AN	S,N;P(G)(J*1),N;A	N,132a;H	40(F),J;P$32,F;A(F)(G*1),F;A	F,116a;AN	F,S;P(G)(J*1),S;A	S,128a;A	Y,E;A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,96a
A	l3+20(FP),E
A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,88a;A	96a,F;A	F,G;AC$4,F;A	E,J;AC$4,E
A	l3+20(FP),S
A	S,N;k	E,N
A	l2+16(FP),Y
A	132a,W;P	Y,W;A	W,104a;A	128a,X;P	X,Y;A	Y,100a
A	l5+28(FP),X
A	X,g;k	F,X;M	N,N;AT	a0;Q	E,E;U	a1;a0:A	X,92a;A	N,108a;k	N,S;H(W)(S*1),I;H(Y)(S*1),G
B	m+0(FP),E
A	120a,F;A	116a,J;A	N,S;A	g,Y;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28574(SB);B 32a,E;A	96a,G;A	88a,J;A	108a,N
A	l3+20(FP),S
A	100a,Y;A	104a,W;A	92a,X
A	l5+28(FP),g
a1:M	X,X;AY	a2;B	E,144a;k	X,g;A	120a,F;A	g,G;AN	F,g;H(g)(W*1),I;A	116a,J;AN	J,G;P	Y,G;k	N,S
B	m+0(FP),E
A	G,N;A	X,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28574(SB);B 32a,E;B	144a,G;d	G,E;A	96a,G;A	88a,J;A	100a,Y;A	104a,W;a2:M	G,G;A$0,X;AH	G,X;A	X,72a;M	J,J;A$0,G;AH	J,G;A	G,124a;A	116a,J
B	m+0(FP),g
A	120a,F;Q	I,I;U	a4;a3:A	F,r;AC$4,r;A	J,G;AC$4,G;P	r,W;P	G,Y;AA	I;A	j,G;a4:K	I,X;V	a7;A	Y,80a;A	W,84a;A	I,76a;Q	N,N;U	a6;a5:B	E,136a;A	N,112a;H(N)(W*1),I;P	Y,N;B	g,E;A$16,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28574(SB);B 32a,E;B	136a,G;d	G,E;A	112a,N;P$16,N;A	120a,F;A	124a,G;A	76a,I;A	116a,J;A	80a,Y;A	84a,W;A	72a,X
B	m+0(FP),g
a6:A	G,j;AC$4,G;K	N,G;T	a5;U	a3;a7:
B E,r0+32(FP)
O

TEXT ·Fn28582(SB),$160-40
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;H	44(I),J;H	36(I),N;A(N)(G*1),N;A	N,120a;AN	S,N;P(G)(J*1),N;A	N,132a;H	44(F),J;P$36,F;A(F)(G*1),F;A	F,116a;AN	F,S;P(G)(J*1),S;A	S,128a;A	Y,E;A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,96a
A	l3+20(FP),E
A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,88a;A	96a,F;A	F,G;AC$4,F;A	E,J;AC$4,E
A	l3+20(FP),S
A	S,N;k	E,N
A	l2+16(FP),Y
A	132a,W;P	Y,W;A	W,104a;A	128a,X;P	X,Y;A	Y,100a
A	l5+28(FP),X
A	X,g;k	F,X;M	N,N;AT	a0;Q	E,E;U	a1;a0:A	X,92a;A	N,108a;k	N,S;H(W)(S*1),I;H(Y)(S*1),G
B	m+0(FP),E
A	120a,F;A	116a,J;A	N,S;A	g,Y;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28574(SB);B 32a,E;A	96a,G;A	88a,J;A	108a,N
A	l3+20(FP),S
A	100a,Y;A	104a,W;A	92a,X
A	l5+28(FP),g
a1:M	X,X;AY	a2;B	E,144a;k	X,g;A	120a,F;A	g,G;AN	F,g;H(g)(W*1),I;A	116a,J;AN	J,G;P	Y,G;k	N,S
B	m+0(FP),E
A	G,N;A	X,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28574(SB);B 32a,E;B	144a,G;d	G,E;A	96a,G;A	88a,J;A	100a,Y;A	104a,W;a2:M	G,G;A$0,X;AH	G,X;A	X,72a;M	J,J;A$0,G;AH	J,G;A	G,124a;A	116a,J
B	m+0(FP),g
A	120a,F;Q	I,I;U	a4;a3:A	F,r;AC$4,r;A	J,G;AC$4,G;P	r,W;P	G,Y;AA	I;A	j,G;a4:K	I,X;V	a7;A	Y,80a;A	W,84a;A	I,76a;Q	N,N;U	a6;a5:B	E,136a;A	N,112a;H(N)(W*1),I;P	Y,N;B	g,E;A$16,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28574(SB);B 32a,E;B	136a,G;d	G,E;A	112a,N;P$16,N;A	120a,F;A	124a,G;A	76a,I;A	116a,J;A	80a,Y;A	84a,W;A	72a,X
B	m+0(FP),g
a6:A	G,j;AC$4,G;K	N,G;T	a5;U	a3;a7:
B E,r0+32(FP)
O

TEXT ·Fn28583(SB),$160-40
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;H	48(I),J;H	36(I),N;A(N)(G*1),N;A	N,120a;AN	S,N;P(G)(J*1),N;A	N,132a;H	48(F),J;P$36,F;A(F)(G*1),F;A	F,116a;AN	F,S;P(G)(J*1),S;A	S,128a;A	Y,E;A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,96a
A	l3+20(FP),E
A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,88a;A	96a,F;A	F,G;AC$4,F;A	E,J;AC$4,E
A	l3+20(FP),S
A	S,N;k	E,N
A	l2+16(FP),Y
A	132a,W;P	Y,W;A	W,104a;A	128a,X;P	X,Y;A	Y,100a
A	l5+28(FP),X
A	X,g;k	F,X;M	N,N;AT	a0;Q	E,E;U	a1;a0:A	X,92a;A	N,108a;k	N,S;H(W)(S*1),I;H(Y)(S*1),G
B	m+0(FP),E
A	120a,F;A	116a,J;A	N,S;A	g,Y;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28574(SB);B 32a,E;A	96a,G;A	88a,J;A	108a,N
A	l3+20(FP),S
A	100a,Y;A	104a,W;A	92a,X
A	l5+28(FP),g
a1:M	X,X;AY	a2;B	E,144a;k	X,g;A	120a,F;A	g,G;AN	F,g;H(g)(W*1),I;A	116a,J;AN	J,G;P	Y,G;k	N,S
B	m+0(FP),E
A	G,N;A	X,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28574(SB);B 32a,E;B	144a,G;d	G,E;A	96a,G;A	88a,J;A	100a,Y;A	104a,W;a2:M	G,G;A$0,X;AH	G,X;A	X,72a;M	J,J;A$0,G;AH	J,G;A	G,124a;A	116a,J
B	m+0(FP),g
A	120a,F;Q	I,I;U	a4;a3:A	F,r;AC$4,r;A	J,G;AC$4,G;P	r,W;P	G,Y;AA	I;A	j,G;a4:K	I,X;V	a7;A	Y,80a;A	W,84a;A	I,76a;Q	N,N;U	a6;a5:B	E,136a;A	N,112a;H(N)(W*1),I;P	Y,N;B	g,E;A$16,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28574(SB);B 32a,E;B	136a,G;d	G,E;A	112a,N;P$16,N;A	120a,F;A	124a,G;A	76a,I;A	116a,J;A	80a,Y;A	84a,W;A	72a,X
B	m+0(FP),g
a6:A	G,j;AC$4,G;K	N,G;T	a5;U	a3;a7:
B E,r0+32(FP)
O

TEXT ·Fn28587(SB),$160-40
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;H	40(I),J;H	32(I),N;A(N)(G*1),N;A	N,120a;AN	S,N;P(G)(J*1),N;A	N,132a;H	40(F),J;P$32,F;A(F)(G*1),F;A	F,116a;AN	F,S;P(G)(J*1),S;A	S,128a;A	Y,E;A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,96a
A	l3+20(FP),E
A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,88a;A	96a,F;A	F,G;AC$4,F;A	E,J;AC$4,E
A	l3+20(FP),S
A	S,N;k	E,N
A	l2+16(FP),Y
A	132a,W;P	Y,W;A	W,104a;A	128a,X;P	X,Y;A	Y,100a
A	l5+28(FP),X
A	X,g;k	F,X;M	N,N;AT	a0;Q	E,E;U	a1;a0:A	X,92a;A	N,108a;k	N,S;H(W)(S*1),I;H(Y)(S*1),G
B	m+0(FP),E
A	120a,F;A	116a,J;A	N,S;A	g,Y;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28589(SB);B 32a,E;A	96a,G;A	88a,J;A	108a,N
A	l3+20(FP),S
A	100a,Y;A	104a,W;A	92a,X
A	l5+28(FP),g
a1:M	X,X;AY	a2;B	E,144a;k	X,g;A	120a,F;A	g,G;AN	F,g;H(g)(W*1),I;A	116a,J;AN	J,G;P	Y,G;k	N,S
B	m+0(FP),E
A	G,N;A	X,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28589(SB);B 32a,E;B	144a,G;d	G,E;A	96a,G;A	88a,J;A	100a,Y;A	104a,W;a2:M	G,G;A$0,X;AH	G,X;A	X,72a;M	J,J;A$0,G;AH	J,G;A	G,124a;A	116a,J
B	m+0(FP),g
A	120a,F;Q	I,I;U	a4;a3:A	F,r;AC$4,r;A	J,G;AC$4,G;P	r,W;P	G,Y;AA	I;A	j,G;a4:K	I,X;V	a7;A	Y,80a;A	W,84a;A	I,76a;Q	N,N;U	a6;a5:B	E,136a;A	N,112a;H(N)(W*1),I;P	Y,N;B	g,E;A$16,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28575(SB);B 32a,E;B	136a,G;d	G,E;A	112a,N;P$16,N;A	120a,F;A	124a,G;A	76a,I;A	116a,J;A	80a,Y;A	84a,W;A	72a,X
B	m+0(FP),g
a6:A	G,j;AC$4,G;K	N,G;T	a5;U	a3;a7:
B E,r0+32(FP)
O

TEXT ·Fn28591(SB),$160-40
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;H	44(I),J;H	36(I),N;A(N)(G*1),N;A	N,120a;AN	S,N;P(G)(J*1),N;A	N,132a;H	44(F),J;P$36,F;A(F)(G*1),F;A	F,116a;AN	F,S;P(G)(J*1),S;A	S,128a;A	Y,E;A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,96a
A	l3+20(FP),E
A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,88a;A	96a,F;A	F,G;AC$4,F;A	E,J;AC$4,E
A	l3+20(FP),S
A	S,N;k	E,N
A	l2+16(FP),Y
A	132a,W;P	Y,W;A	W,104a;A	128a,X;P	X,Y;A	Y,100a
A	l5+28(FP),X
A	X,g;k	F,X;M	N,N;AT	a0;Q	E,E;U	a1;a0:A	X,92a;A	N,108a;k	N,S;H(W)(S*1),I;H(Y)(S*1),G
B	m+0(FP),E
A	120a,F;A	116a,J;A	N,S;A	g,Y;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28589(SB);B 32a,E;A	96a,G;A	88a,J;A	108a,N
A	l3+20(FP),S
A	100a,Y;A	104a,W;A	92a,X
A	l5+28(FP),g
a1:M	X,X;AY	a2;B	E,144a;k	X,g;A	120a,F;A	g,G;AN	F,g;H(g)(W*1),I;A	116a,J;AN	J,G;P	Y,G;k	N,S
B	m+0(FP),E
A	G,N;A	X,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28589(SB);B 32a,E;B	144a,G;d	G,E;A	96a,G;A	88a,J;A	100a,Y;A	104a,W;a2:M	G,G;A$0,X;AH	G,X;A	X,72a;M	J,J;A$0,G;AH	J,G;A	G,124a;A	116a,J
B	m+0(FP),g
A	120a,F;Q	I,I;U	a4;a3:A	F,r;AC$4,r;A	J,G;AC$4,G;P	r,W;P	G,Y;AA	I;A	j,G;a4:K	I,X;V	a7;A	Y,80a;A	W,84a;A	I,76a;Q	N,N;U	a6;a5:B	E,136a;A	N,112a;H(N)(W*1),I;P	Y,N;B	g,E;A$16,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28575(SB);B 32a,E;B	136a,G;d	G,E;A	112a,N;P$16,N;A	120a,F;A	124a,G;A	76a,I;A	116a,J;A	80a,Y;A	84a,W;A	72a,X
B	m+0(FP),g
a6:A	G,j;AC$4,G;K	N,G;T	a5;U	a3;a7:
B E,r0+32(FP)
O

TEXT ·Fn28592(SB),$160-40
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;H	48(I),J;H	36(I),N;A(N)(G*1),N;A	N,120a;AN	S,N;P(G)(J*1),N;A	N,132a;H	48(F),J;P$36,F;A(F)(G*1),F;A	F,116a;AN	F,S;P(G)(J*1),S;A	S,128a;A	Y,E;A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,96a
A	l3+20(FP),E
A$16,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,88a;A	96a,F;A	F,G;AC$4,F;A	E,J;AC$4,E
A	l3+20(FP),S
A	S,N;k	E,N
A	l2+16(FP),Y
A	132a,W;P	Y,W;A	W,104a;A	128a,X;P	X,Y;A	Y,100a
A	l5+28(FP),X
A	X,g;k	F,X;M	N,N;AT	a0;Q	E,E;U	a1;a0:A	X,92a;A	N,108a;k	N,S;H(W)(S*1),I;H(Y)(S*1),G
B	m+0(FP),E
A	120a,F;A	116a,J;A	N,S;A	g,Y;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28589(SB);B 32a,E;A	96a,G;A	88a,J;A	108a,N
A	l3+20(FP),S
A	100a,Y;A	104a,W;A	92a,X
A	l5+28(FP),g
a1:M	X,X;AY	a2;B	E,144a;k	X,g;A	120a,F;A	g,G;AN	F,g;H(g)(W*1),I;A	116a,J;AN	J,G;P	Y,G;k	N,S
B	m+0(FP),E
A	G,N;A	X,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28589(SB);B 32a,E;B	144a,G;d	G,E;A	96a,G;A	88a,J;A	100a,Y;A	104a,W;a2:M	G,G;A$0,X;AH	G,X;A	X,72a;M	J,J;A$0,G;AH	J,G;A	G,124a;A	116a,J
B	m+0(FP),g
A	120a,F;Q	I,I;U	a4;a3:A	F,r;AC$4,r;A	J,G;AC$4,G;P	r,W;P	G,Y;AA	I;A	j,G;a4:K	I,X;V	a7;A	Y,80a;A	W,84a;A	I,76a;Q	N,N;U	a6;a5:B	E,136a;A	N,112a;H(N)(W*1),I;P	Y,N;B	g,E;A$16,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn28575(SB);B 32a,E;B	136a,G;d	G,E;A	112a,N;P$16,N;A	120a,F;A	124a,G;A	76a,I;A	116a,J;A	80a,Y;A	84a,W;A	72a,X
B	m+0(FP),g
a6:A	G,j;AC$4,G;K	N,G;T	a5;U	a3;a7:
B E,r0+32(FP)
O

TEXT ·Fn28598(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
Q	E,E;U	a1;a0:AA	E;a1:K	E,$8;V	a2;C	E,F;Ad	F,I;AK	a0;U	a3;a2:A$-1,E;a3:
A E,r0+16(FP)
O

TEXT ·Fn28608(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+1704(SB),G;P	I,G;A(G)(F*1),G;M	G,G;V	a0;Q	F,F;U	a2;a0:B	·_consts+1736(SB),G;P	I,G;A(G)(F*1),G;M	G,G;AT	a1;Q	F,F;U	a2;a1:B	·_consts+1720(SB),G;P	I,G;R(F)(G*1),F;K	F,$1;AU	CL;R	CL,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn2862(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	3(F),G;R(E)(G*1),G;A	I,J;n	DL,(E)(J*1);H	2(F),G;R(E)(G*1),G;H	1(I),J;n	DL,(E)(J*1);H	1(F),G;R(G)(E*1),G;H	2(I),J;n	DL,(E)(J*1);A	F,F;R(E)(F*1),F;H	3(I),G;n	CL,(E)(G*1)
O

TEXT ·Fn29148(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
R	Popcnt(SB),G;M	G,G;V	a0;Q	G,G;BI	I,G;U	a1;a0:
A	I,l0+8(FP)
A	I,E;A E,(Z);L ·gcasmBitsOnesCount32(SB);B 8a,E
A	l0+8(FP),I
B	E,G;a1:K	G,$1;V	a2;A$6,G;U	a4;a2:BTSQ$32,I;BSFQ	I,G;K	G,$6;w	a3;A$6,G;U	a4;a3:AC$3,G;A	G,F;B$3387621145314822,G;AZ	F,G;a4:R	DL,E
A E,r0+16(FP)
O

TEXT ·Fn29162(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,J;A(J)(G*1),J;B	·_consts+1744(SB),N;P	J,N;A(N)(G*1),N;P$12,N;A(N)(G*1),N;M	N,N;V	a1;B	·_consts+1712(SB),S;P	J,S;A(G)(S*1),S;M	S,S;T	a1;P$244,J;A(J)(G*1),I;A	80(E),F;H-176(F),J;A	J,80(E);H-156(F),J;A$240,(G)(J*1);H-160(F),J;A	N,(G)(J*1);H-168(F),J;A$1,(G)(J*1);M	I,I;V	a0
B	E,m+0(FP)
A	F,36a;P$-168,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn26103(SB)
B	m+0(FP),E
A	36a,F;a0:A	F,80(E);a1:
O

TEXT ·Fn29179(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;A	I,G;A(E)(G*1),I;M	I,I;V	a0;A	I,I;AI(E)(I*1);a0:A	F,(E)(G*1);A	F,F;AA(E)(F*1)
O

TEXT ·Fn29230(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;Q	G,G;U	a1;a0:H(G)(I*1),J;A	J,J;A(E)(J*1),J;H(G)(F*1),N;A	N,N;P	J,J;A	J,(E)(N*1);P$4,G;a1:K	G,$32;T	a0
O

TEXT ·Fn2925(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	24(I),F;A$0,(E)(F*1);H	16(I),F;A$3285377520,G;B	G,(E)(F*1);H	8(I),F;B$1167088121787636990,G;B	G,(E)(F*1);A	I,F;B$-1167088121787636991,G;B	G,(E)(F*1)
O

TEXT ·Fn29251(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),J;H	1(J),N;A	I,S;A(S)(G*1),S;P$40,I;Ah$176,J,E;K	S,N;A$0,N;As	S,N;k	N,J;AA	J;A	J,(G)(F*1);P(G)(I*1),E
A E,r0+16(FP)
O

TEXT ·Fn29262(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
K	I,$16;A$16,G;As	G,I;A$-1,E;U	a1;a0:A	G,I;a1:AA	E;C	E,F;A	I,G;AC	F,I;K	I,$1023;Am	a0;K	E,$9;A$9,F;At	F,E
A E,r0+16(FP)
O

TEXT ·Fn29276(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;H	8(I),S;A	I,Y;H	12(I),W;P$4,I;A(S)(G*1),S;A	F,X;k	J,F;A(Y)(G*1),Y;A	N,g;k	J,N;P	J,X;A(W)(G*1),W;P	g,J;A(I)(G*1),G;K	S,F;SETLE	CL;R	CL,E;K	Y,N;SETLE	CL;R	CL,F;u	F,E;K	W,X;BG	CL;R	CL,F;u	F,E;K	G,J;BG	CL;R	CL,F;u	F,E
A E,r0+24(FP)
O

TEXT ·Fn29286(SB),$96-44
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
C l6+32(FP),W
C l7+36(FP),X
M	X,X;V	a0;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;L ·gcasmFwdFn29289(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+40(FP)
O
a0:A	N,F;A	J,N;A	S,J;A	Y,S;A	W,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn29290(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+40(FP)
O
a2:
A E,r0+40(FP)
O

TEXT ·Fn29335(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
M	I,I;T	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	I,G;AQ(G)(G*1),G;AQ	1(G),G;BSRQ	G,E;d$-32,E;NEGQ	E;P$-32,E;Ag	E;A	E,G;AC$9,G;C	E,J;A	F,E;B	J,F;A$1,N;AC	F,N;k	I,N;H-512(G),I;K	E,N;AO	I,G;A	G,E
A E,r0+16(FP)
O

TEXT ·Fn29353(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,$255;T	a0;A$255,F;U	a8;a0:K	I,$3;AT	a1;M	I,I;V	a6;H-1(I),G;K	G,$1;w	a5;K	I,$3;T	a3;A$1,I;U	a6;a1:K	I,$6;AT	a2;K	I,$5;AY	a5;K	I,$6;T	a3;A$2,I;U	a6;a2:K	I,$8;AY	a5;K	I,$9;T	a3;A$3,I;U	a6;a3:K	I,$12;T	a4;A$4,I;U	a6;a4:K	I,$15;T	a5;A$5,I;U	a6;a5:A$6,I;a6:K	I,$5;w	a7;A$255,F;U	a8;a7:B	32(E),G;P	F,F;H(F)(F*2),F;P	I,F;B	·_consts+1752(SB),I;P	I,F;R(G)(F*1),F;a8:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn29363(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);K	N,$1;AT	a0;A$1,N;a0:H-1(N),G;R	DL,G;B	32(E),E;K	G,$7;AB	a1;H(I)(N*4),G;H	216(G),G;A	G,G;A(E)(G*1),G;K	G,$-1;T	a2;a1:Q	G,G;U	a3;a2:AC$4,G;H(G)(I*1),G;H	268(G),G;a3:B	·_consts+1760(SB),N;P	F,N;A	G,(E)(N*1);K	J,$1;AT	a4;A$1,J;a4:H-1(J),G;R	DL,G;K	G,$7;AB	a5;H(I)(J*4),G;H	216(G),G;A	G,G;A(E)(G*1),G;K	G,$-1;T	a6;a5:Q	G,G;U	a7;a6:AC$4,G;H(G)(I*1),G;H	268(G),G;a7:B	·_consts+1768(SB),I;P	I,F;A	G,(E)(F*1)
O

TEXT ·Fn29364(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4048(I),J;A(G)(J*1),J;A(G)(J*1),J;P$155,J;z(G)(J*1),J;u$7,J;H(I)(J*4),I;B	·_consts+1776(SB),J;P	J,I;A(G)(I*1),I;M	I,I;V	a0;Q	F,F;U	a1;a0:B	·_consts+1784(SB),I;P	I,F;R(G)(F*1),F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn29367(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;T	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(E),G;B	·_consts+1792(SB),J;P	J,F;R(F)(G*1),F;B	·_consts+1784(SB),J;P	J,I;R(I)(G*1),E;B	·_consts+1800(SB),I;P	E,I;R(I)(G*1),G;K	G,F;Af	F,E
A E,r0+16(FP)
O

TEXT ·Fn29389(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+1808(SB),J;P	F,J;H	4092(I),N;A(N)(G*1),N;R(G)(J*1),J;M	N,N;y	a0;P$24,I;A(I)(G*1),G;P$3,G;C	G,F;AM	F,N;P	N,J;a0:AM$2,J;A	J,E
A E,r0+16(FP)
O

TEXT ·Fn29390(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+1816(SB),J;P	F,J;H	4084(I),N;A(N)(G*1),N;R(G)(J*1),J;M	N,N;y	a0;P$20,I;A(I)(G*1),G;P$3,G;C	G,F;AM	F,N;P	N,J;a0:AM$2,J;A	J,E
A E,r0+16(FP)
O

TEXT ·Fn29405(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	F,G;AG$31,F;P	G,F;u$-2,F;A	G,J;k	F,G;M	N,N;T	a0
A	I,l0+8(FP)
A	J,36a
A	N,l2+16(FP)
A	G,28a;L ·gcasmH331(SB);A	28a,G
A	l0+8(FP),I
A	36a,J
A	l2+16(FP),N
a0:K	N,$-1;T	a1;A	G,F;Q	G,G;U	a3;a1:M	N,N;V	a4;A	I,E;A	G,F;K	N,$-1;T	a2;Ag	E;Q	G,G;U	a3;a2:CDQ;IDIVL	N;a3:AI	J;A	J,36a;M	G,G;v	G,N;H(N)(F*1),E;H-1(E),E;A$2,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	E,32a;A	36a,E;A$2,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	32a,F;K	E,F;AH	F,E
A E,r0+24(FP)
O
a4:L	Tdiv(SB);l	E,E

TEXT ·Fn29450(SB),$24-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;M	N,N;A$0,G;AH	N,G;A	G,4a;Q	J,J;U	a1;a0:AA	J;A	4a,G;a1:K	J,G;V	ab;Ah$56,J,N;H(N)(F*1),S;H(F)(N*1),Y;H	40(Y),Y;A	Y,Y;B$0,(E)(Y*1);H(F)(N*1),W;H	32(W),W;A	W,W;B$0,(E)(W*1);H(F)(N*1),X;H	24(X),X;A	X,X;B$0,(E)(X*1);H(F)(N*1),g;H	16(g),g;A	g,g;B$0,(E)(g*1);H(F)(N*1),j;H	4(j),j;A	j,j;A(j)(E*1),j;A	S,S;A(S)(E*1),S;A	j,r;k	S,j;AA	j;Ah$240,S,G;H(I)(G*1),G;H-208(G),G;AV	X0,X0;Ay	j,X0;A	S,j;AV	X1,X1;AV	X2,X2;AV	X3,X3;AV	X4,X4;U	a3;a2:Av	X0,X2;Aw	X2,X5;q	X5,(E)(I*1);A	8a,S;AA	S
A	l0+8(FP),I
A	12a,G;Aj	X3,X2;Aj	X4,X3;Aj	X6,X4;a3:K	S,r;AT	a0;A	S,8a;H	240(G),I;A	I,12a;A	I,I;q(E)(I*1),X5;M	J,J;AU	BL;R	BL,I;K	S,j;SETLE	R8B;R	R8B,S;M	I,S;T	a8;H	248(G),I;A	I,I;A	G,S;q(E)(S*1),X6;q(E)(I*1),X7;AE	X6,X5;w	a4;Aj	X5,X6;U	a5;a4:Aj	X6,X8;Aj	X5,X6;Aj	X8,X5;a5:q	·gcf64_3f50624dd2f1a9fc(SB),X8;AE	X8,X5;w	a6;M	J,J;U	a7;a6:M	J,J;q	·gcf64_3f50624dd2f1a9fc(SB),X5;a7:AF	BL;R	BL,I;k	j,I;P	r,I;Av	X5,X7;AV	X5,X5;Ay	I,X5;Av	X5,X7;Aw	X7,X1;q	X1,(E)(X*1);U	a9;a8:Aj	X5,X6;q	·gcf64_3f50624dd2f1a9fc(SB),X8;a9:H	224(G),I;A	I,I;H	424(G),S;A	S,S;Av	X0,X6;Aw	X4,X6;q	X6,(E)(Y*1);q(E)(I*1),X4;Av	X0,X4;Aw	X3,X4;q	X4,(E)(W*1);q(E)(S*1),X3;AE	X8,X3;AB	aa;q	·gcf64_3f50624dd2f1a9fc(SB),X3;aa:H(F)(N*1),I;H	8(I),I;A	I,I;P$416,G;A	G,G;Av	X0,X3;Aw	X2,X3;q	X3,(E)(g*1);q(E)(G*1),X2;q(E)(I*1),X5;AE	X8,X2;AB	a2;q	·gcf64_3f50624dd2f1a9fc(SB),X2;U	a2;ab:
O

TEXT ·Fn29487(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
q l2+16(FP),X0
B	32(E),G;B	·_consts+1824(SB),J;P	I,J;B	·_consts+1832(SB),N;P	I,N;R(G)(N*1),N;A	N,60a;B	·_consts+1840(SB),N;P	I,N;B	·_consts+1848(SB),S;P	I,S;A(S)(G*1),S;A	S,56a;B	·_consts+1856(SB),S;P	I,S;A(S)(G*1),S;P$72,S;A(S)(G*1),S;A	S,48a;A(G)(J*1),J;A	J,44a;A(N)(G*1),G;A	G,52a;A	F,I;A	S,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn29485(SB);q 16a,X0
B	m+0(FP),G
B	32(G),G;B	·_consts+1864(SB),J
A	l0+8(FP),N
P	N,J;A(J)(G*1),J;A	56a,S;M	S,S;A	60a,Y;M	Y,Y;A$1000000,W;A$750000,X;v	X,W;A$2000000,X;A$1500000,g;v	g,X;M	S,S;v	W,X;M	Y,Y;V	a1;A	52a,I;M	I,I;T	a0;M	Y,Y;U	a1;a0:K	J,$1;V	aa;M	Y,Y;a1:T	at;K	J,$1;T	at;A	48a,I;K	I,$8;T	at;B	·_consts+1872(SB),I;P	N,I;A(I)(G*1),I;M	I,I;V	at;B	·_consts+1880(SB),I;P	N,I;A(I)(G*1),I;M	I,I;V	at;B	·_consts+1888(SB),I;P	N,I;A(I)(G*1),I;M	I,I;T	at;B	·_consts+1896(SB),I;P	N,I;A(I)(G*1),I;K	I,$70;AT	at;B	·_consts+1904(SB),J;P	N,J;A(J)(G*1),J;M	J,J;V	a6;B	·_consts+1912(SB),S;P	N,S;A(S)(G*1),S;B	·_consts+1920(SB),Y;P	N,Y;A(Y)(G*1),Y;K	Y,S;AT	a6;B	·_consts+1928(SB),I;P	N,I;A(I)(G*1),I;A	I,S;AC$2,I;K	J,I;AY	a2;B	·_consts+1936(SB),I;P	N,I;B(G)(I*1),I;f	I,$501;AK	a5;a2:H(S)(S*1),I;K	J,I;AY	a3;B	·_consts+1936(SB),I;P	N,I;B(G)(I*1),G;f	G,$201;AK	a4;a3:K	S,J;SETLT	DL;R	DL,G;C	G,F;AC	F,X;U	at;a4:AC$2,X;U	at;a5:AC$3,X;U	at;a6:B	·_consts+1936(SB),J;P	N,J;B(G)(J*1),G;f	G,$1000;AB	a9;f	G,$501;AJ	a7;M	I,I;V	a9;K	I,$9;AY	a8;a7:f	G,$400;BF	DL;R	DL,G;C	G,F;AC	F,X;U	at;a8:AC$2,X;U	at;a9:AC$3,X;U	at;aa:B	·_consts+1944(SB),F;P	N,F;B(F)(G*1),F;f	F,$-1;V	at;B	·_consts+1824(SB),I;P	N,I;A(G)(I*1),I;Al	F,F;Am	ab;AV	X1,X1;Ar	F,X1;U	ac;ab:B	F,J;u$1,F;AZ$1,J;ORQ	F,J;AV	X1,X1;Ar	J,X1;Aw	X1,X1;ac:SQRTSD	X1,X1;AE	X1,X1;T	ad;JPC	ae;ad:Q	F,F;U	ah;ae:q	·gcf64_c1e0000000000000(SB),X2;AE	X1,X2;AJ	af;A$-2147483648,F;U	ah;af:q	·gcf64_41e0000000000000(SB),X3;AE	X3,X1;AJ	ag;A$2147483647,F;U	ah;ag:Az	X1,F;ah:AC$9,F;B	·_consts+1952(SB),J;P	N,J;A(J)(G*1),G;AV	X1,X1;Ay	F,X1;AV	X2,X2;Ay	I,X2;Av	X2,X1;M	G,G;T	an;q	·gcf64_41124f8000000000(SB),X2;Av	X1,X2;AE	X2,X2;T	ai;JPC	aj;ai:Q	F,F;U	am;aj:q	·gcf64_c1e0000000000000(SB),X3;AE	X2,X3;AJ	ak;A$-2147483648,F;U	am;ak:q	·gcf64_41e0000000000000(SB),X4;AE	X4,X2;AJ	al;A$2147483647,F;U	am;al:Az	X2,F;am:A	F,G;an:AV	X2,X2;Ay	G,X2;MULSD	X2,X1;AE	X1,X1;T	ao;JPC	ap;ao:Q	F,F;U	as;ap:q	·gcf64_c1e0000000000000(SB),X2;AE	X1,X2;AJ	aq;A$-2147483648,F;U	as;aq:q	·gcf64_41e0000000000000(SB),X3;AE	X3,X1;AJ	ar;A$2147483647,F;U	as;ar:Az	X1,F;as:K	F,$20000;A$20000,G;As	G,F;K	F,$170000;A$170000,G;BH	G,F;A	F,X;at:A	X,F;AV	X1,X1;Ar	F,X1
q	l2+16(FP),X2
MULSD	X1,X2;Av	X0,X2;AE	X2,X2;T	au;JPC	av;au:Q	F,F;U	ay;av:q	·gcf64_c1e0000000000000(SB),X0;AE	X2,X0;AJ	aw;A$-2147483648,F;U	ay;aw:q	·gcf64_41e0000000000000(SB),X0;AE	X0,X2;AJ	ax;A$2147483647,F;U	ay;ax:Az	X2,F;ay:A	44a,E;AN	F,E;AM$9,E;K	E,$200;A$200,F;As	F,E
A E,r0+24(FP)
O

TEXT ·Fn29494(SB),$80-44
D
B m+0(FP),E
C l0+8(FP),I
q l1+16(FP),X0
q l2+24(FP),X1
C l3+32(FP),F
B	32(E),G;H	584(I),J;A	J,68a;H	580(I),N;A	N,64a;A(J)(G*1),S;A(N)(G*1),Y;U	a1;a0:A	Y,52a;H(S)(Y*1),I;AM$1,I;A	I,44a;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn29485(SB);q 16a,X0;A	44a,Y;H	1(Y),G
B	m+0(FP),E
B	32(E),J
q	l1+16(FP),X1
AE	X0,X1;A	60a,S;Af	G,S;A	52a,G;Af	G,Y
A	l3+32(FP),F
A	64a,N;Aj	X1,X0
q	l2+24(FP),X1
B	J,G;A	68a,J;a1:A	S,60a;K	S,Y;Am	a0;A(G)(J*1),J;A(G)(N*1),G;U	a3;a2:A	G,48a;A	J,56a;H(J)(G*1),I;AM$1,I;A	I,40a;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn29485(SB);q 16a,X0;A	40a,G;H	1(G),J
q	l2+24(FP),X1
AE	X0,X1;A	56a,N;Af	J,N;A	48a,J;Af	J,G
B	m+0(FP),E
A	l3+32(FP),F
A	60a,S;A	N,J;a3:K	J,G;Am	a2;k	S,J;A	J,E
A E,r0+40(FP)
O

TEXT ·Fn29529(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+1960(SB),J;P	F,J;H	196616(F),S;A	S,(G)(J*1);B	·_consts+1968(SB),J;P	F,J;H	65548(F),S;A	S,(G)(J*1);Q	N,N;A	I,G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn27620(SB);B	·_consts+1968(SB),G
A	l1+12(FP),J
P	J,G
B	m+0(FP),E
d	32(E),G;A(G),I
A	l0+8(FP),F
P$10,F;A$-1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn27624(SB);B	·_consts+1960(SB),G
A	l1+12(FP),J
P	J,G
B	m+0(FP),E
d	32(E),G;A(G),I
A	l0+8(FP),F
P$148,F;A$-1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn27624(SB)
O

TEXT ·Fn29531(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);K	I,$13;AK	a2;K	I,$9;AB	a0;B	32(E),F;B	·_consts+1976(SB),G;H(G)(I*4),G;A	G,G;A(F)(G*1),F;U	a1;a0:A$-1,F;a1:A	F,E
A E,r0+16(FP)
O
a2:H-13(I),E
A E,r0+16(FP)
O

TEXT ·Fn29549(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	75(I),G;n	CL,(E)(G*1);H	155(I),G;z(E)(G*1),I;u$64767,I;K	F,$1;A$0,F;A$512,J;v	J,F;A$0,J;A$256,N;Af	N,J;AR	J,F;AR	F,I;AW	I,(E)(G*1)
O

TEXT ·Fn29583(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;Q	G,G;U	a1;a0:H(I)(I*8),J;P	F,J;P	G,J;A	J,J;n$1,(E)(J*1);AA	G;a1:K	G,$9;T	a0
O

TEXT ·Fn29584(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;Q	F,F;U	a1;a0:H(F)(I*1),G;H	9(G),G;A	G,G;n$1,(E)(G*1);AA	F;a1:K	F,$9;T	a0;Q	F,F;U	a3;a2:H(F)(I*1),G;H	18(G),G;A	G,G;n$1,(E)(G*1);AA	F;a3:K	F,$9;T	a2;Q	F,F;U	a5;a4:H(F)(I*1),G;H	27(G),G;A	G,G;n$1,(E)(G*1);AA	F;a5:K	F,$9;T	a4;Q	F,F;U	a7;a6:H(F)(I*1),G;H	36(G),G;A	G,G;n$1,(E)(G*1);AA	F;a7:K	F,$9;T	a6;Q	F,F;U	a9;a8:H(F)(I*1),G;H	45(G),G;A	G,G;n$1,(E)(G*1);AA	F;a9:K	F,$9;T	a8;Q	F,F;U	ab;aa:H(F)(I*1),G;H	54(G),G;A	G,G;n$1,(E)(G*1);AA	F;ab:K	F,$9;T	aa
O

TEXT ·Fn29642(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);K	I,$13;AK	a2;K	I,$9;AB	a0;B	32(E),F;B	·_consts+1984(SB),G;H(G)(I*4),G;A	G,G;A(F)(G*1),F;U	a1;a0:A$-1,F;a1:A	F,E
A E,r0+16(FP)
O
a2:H-13(I),E
A E,r0+16(FP)
O

TEXT ·Fn29675(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+1992(SB),G;P	I,G;A(G)(F*1),G;K	G,$4;V	a0;Q	F,F;U	a2;a0:B	·_consts+2000(SB),G;P	I,G;R(F)(G*1),G;K	G,$2;T	a1;Q	F,F;U	a2;a1:B	·_consts+2008(SB),G;P	I,G;A(G)(F*1),F;K	F,$1;Aq	CL;R	CL,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn29697(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;A	80(E),J;A	J,20a;H-32(J),S;A	S,80(E);H-8(J),Y;B$0,(G)(Y*1);H-16(J),W;B$0,(G)(W*1);H-24(J),W;A	W,44a;B$0,(G)(W*1);A	S,S;B	S,48a;B$0,(G)(S*1);H-4(J),X;Ah$1336,F,g;H(I)(g*1),j;H	352(j),j;A	j,j;H-12(J),r;H(I)(g*1),E;H	248(E),E;A	E,E;H(I)(g*1),g;H	244(g),g;A	g,g;d	G,g;d	G,E;M	F,F;A$25872,W;A$26992,S;v	S,W;A$9944,S;A$10574,J;v	J,S;H(I)(W*1),J;A	J,(G)(X*1);B	·_consts+2016(SB),J;P	I,J;P(G)(J*1),S;A	S,(G)(Y*1);A(G)(j*1),J;A	J,(G)(r*1);B	·_consts+2024(SB),J;P	I,J;A(G)(J*1),J;A(J)(G*1),J;H(F)(J*1),J;H	130(J),J;A	J,J;B	·_consts+2032(SB),S;P	I,S;B	·_consts+2040(SB),Y;P	Y,I;B	·_consts+2048(SB),Y;P	N,Y;R(Y)(G*1),Y;C(g),W;A	F,j;B	W,F;A	Y,W;AG	F,Y;R(G)(J*1),J;A(S)(G*1),S;A(I)(G*1),I;K	Y,$4;AK	a0;M	j,j;A$2,F;U	a1;a0:M	j,j;A$0,F;a1:AT	a2;Q	F,F;a2:A	X,40a;A	r,36a;B	g,56a;C(E),r;A	20a,X;H-20(X),g;P	F,Y;A	Y,(G)(g*1);B	·_consts+2056(SB),Y;P	Y,N;R(N)(G*1),N;A	F,Y;B	r,F;A	N,r;AG	F,N;C(E),F;A	I,E;AM$31,I;u	E,I;AM$3,I;P	r,I;AM	F,I;A	S,r;AM$31,S;u	r,S;AM$3,S;P	W,S;H-28(X),W;K	N,$4;A$0,N;A$2,r;Au	r,N;M	j,j;A$0,j;AH	N,j;P	j,I;B	48a,N;A	I,(G)(N*1);A	44a,I;A	J,(G)(I*1);B	56a,J;C(J),F;AM	F,S;H(Y)(S*1),J;A	J,(G)(W*1);A(G)(N*1),N;A	N,32a;H(N)(J*1),J;H-1(J),J
B	m+0(FP),W
A	80(W),j;A(I)(G*1),I;H(Y)(S*1),S;H-1(S),S;A	S,4a;A	40a,Y;A(G)(Y*1),Y;A(g)(G*1),g;A	g,12a;A	36a,r;A(r)(G*1),r;A	r,8a;K	J,$1;A	Y,E;A$1,Y;As	Y,J;A	J,28a;Q	F,F;U	a4;a3:A	16a,Y;AA	Y
B	m+0(FP),W
A	20a,X;a4:K	Y,J;V	at;A	Y,16a;k	N,Y;A	16a,W;K	W,S;Am	a5;A	S,W;a5:A	Y,24a;U	a7;a6:H(I)(I*4),Y;AC$5,Y;P	E,Y;AC$5,N;P	Y,N;H(N)(S*4),N;H-320(N),N;A	N,N;P(G)(N*1),F;AI	W;A	32a,N;A	4a,S;A	X,Y;A	20a,X;a7:AM$31,Y;A	24a,X;AR	X,Y;K	W,Y;AY	a3;A	16a,Y;k	W,Y;M	W,W;AF	R8B;R	R8B,S;M	Y,Y;Aq	DIB;R	DIB,N;K	S,N;V	ac;M	Y,Y;AY	a8;H-1(Y),N;AN	g,N;P	r,N;AN	g,Y;P	W,N;U	a9;a8:AN	g,Y;H(r)(Y*1),S;H(W)(S*1),N;H-1(N),N;a9:A	N,N;R(N)(G*1),N;H(r)(Y*1),S;P	W,S;A	S,S;R(S)(G*1),S;K	S,N;AJ	ab;T	aa;Q	S,S;aa:Q	N,N;U	a6;ab:AA	S;Q	N,N;U	a6;ac:A	F,0a;A	Y,N;AN	g,Y;H(r)(Y*1),S;H(W)(S*1),Y;H-1(Y),Y;A	Y,Y;R(G)(Y*1),Y;H-3(j),J;n	R9B,(G)(J*1);AI	N;AN	g,N;P	r,N;H-2(j),r;H(W)(N*1),g;H-1(g),g;A	g,g;P	W,N;A	N,N;R(G)(N*1),N;n	DIB,(G)(r*1);R(G)(g*1),g;H-1(j),X;n	R12B,(G)(X*1);B	·_consts+2064(SB),X;R(X)(G*1),X;H-4(j),F;n	R11B,(G)(F*1);B	·_consts+2072(SB),F;z(G)(F*1),F;H-6(j),X;AW	F,(G)(X*1);H(W)(S*1),F;K	N,Y;T	ae;n$4,(G)(X*1);n$-1,(G)(r*1);K	g,Y;T	ad;n$5,(G)(X*1);A$1,S;U	al;ad:n	R12B,(G)(r*1);H-5(j),J;n$1,(G)(J*1);A$2,S;U	al;ae:K	g,Y;V	ah;K	g,N;T	ag;K	N,$255;T	af;A$2,S;U	ak;af:A$3,S;A$2,g;U	aj;ag:A$3,S;U	ai;ah:n$3,(G)(X*1);A$2,S;ai:K	N,$255;V	ak;K	N,Y;AK	al;K	g,Y;V	al;A	S,g;A$2,S;aj:n	DIB,(G)(J*1);n	R8B,(G)(X*1);H-5(j),J;n$2,(G)(J*1);n	R9B,(G)(r*1);A	g,S;U	al;ak:n	R12B,(G)(r*1);H-5(j),J;n$1,(G)(J*1);al:A	F,F;R(F)(G*1),F;A	F,J;Q	N,N;U	an;am:AA	N;an:K	N,S;V	ap;H(N)(j*1),Y;H-3(Y),Y;A	Y,Y;R(Y)(G*1),Y;K	Y,J;w	ao;AA	F;U	am;ao:T	am;U	aq;ap:A	F,N;aq:Q	F,F;Q	J,J;U	as;ar:B	·_consts+2080(SB),Y;P	F,Y;R(Y)(G*1),Y;H(F)(j*1),X;H-6(X),X;A	X,X;R(X)(G*1),X;AN	X,Y;P	Y,J;AA	F;as:K	F,S;T	ar;R	SIB,F;P$-9,F;Ag	F;A	28a,J;A	24a,X;A	12a,g;A	8a,r;A	N,S;A	F,N;A	0a,F;U	a6;at:A	X,80(W);A	F,E
A E,r0+24(FP)
O

TEXT ·Fn29708(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,$95;AY	a0;Q	F,F;U	a2;a0:B	32(E),G;A	I,J;A(G)(J*1),J;M	J,J;T	a1;Q	F,F;U	a2;a1:B	·_consts+2088(SB),J;P	J,I;H(F)(F*4),F;AC$4,F;P(G)(I*1),F;A	F,F;R(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn29712(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	F,F;V	a0;K	I,$6;V	a2;K	I,$7;T	a1;a0:A$1,E
A E,r0+24(FP)
O
a1:K	I,$1;A$1,F;As	F,I;A	I,N;a2:A	N,E
A E,r0+24(FP)
O

TEXT ·Fn29723(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+2096(SB),J;P	F,J;H	4084(I),N;A(N)(G*1),N;R(G)(J*1),J;M	N,N;y	a0;P$20,I;A(I)(G*1),G;P$3,G;C	G,F;AM	F,N;P	N,J;a0:AM$2,J;A	J,E
A E,r0+16(FP)
O

TEXT ·Fn29724(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+2104(SB),J;P	F,J;H	4092(I),N;A(N)(G*1),N;R(G)(J*1),J;M	N,N;y	a0;P$24,I;A(I)(G*1),G;P$3,G;C	G,F;AM	F,N;P	N,J;a0:AM$2,J;A	J,E
A E,r0+16(FP)
O

TEXT ·Fn29730(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+2112(SB),J;P	I,J;A	I,I;B	·_consts+2104(SB),N;P	F,N;R(N)(G*1),N;B	·_consts+2096(SB),S;P	F,S;R(S)(G*1),S;AN	S,N;A(J)(G*1),J;A(I)(G*1),I;P	N,N;A$4294967295,E;U	a1;a0:A	I,S;R(S)(G*1),S;R	AL,Y;Q	S,Y;H(J)(Y*4),S;H	16968(S),S;A	S,S;A(S)(G*1),S;AZ$8,E;XORQ	S,E;AI	N;AA	I;a1:M$7,I;A$0,S;v	N,S;M	S,S;T	a0;U	a3;a2:A	I,S;B(G)(S*1),S;XORQ	S,E;B	E,S;AG$6,E;u$1020,E;H(E)(J*1),Y;H	23112(Y),Y;A	Y,Y;A(Y)(G*1),Y;R	R8B,W;H(J)(W*4),W;H	24136(W),W;A	W,W;B	S,X;AG$14,S;u$1020,S;H(S)(J*1),S;H	22088(S),S;A	S,S;B	X,g;AG$22,X;u$1020,X;H(X)(J*1),X;H	21064(X),X;A	X,X;B	g,j;AZ$32,g;R	R12B,g;H(J)(g*4),g;H	20040(g),g;A	g,g;B	j,r;AZ$40,j;R	R13B,j;H(J)(j*4),j;H	19016(j),j;A	j,j;B	r,E;AZ$48,r;R	R15B,r;H(J)(r*4),r;H	17992(r),r;A	r,r;AZ$56,E;H(J)(E*4),E;H	16968(E),E;A	E,E;Q(G)(W*1),Y;Q(G)(S*1),Y;Q(G)(X*1),Y;Q(G)(g*1),Y;Q(G)(j*1),Y;Q(G)(r*1),Y;Q(G)(E*1),Y;A	Y,E;P$8,I;P$-8,N;a3:K	N,$7;AB	a2;Q	S,S;U	a5;a4:H(S)(I*1),Y;A	Y,Y;R(Y)(G*1),Y;R	AL,W;Q	Y,W;H(J)(W*4),Y;H	16968(Y),Y;A	Y,Y;A(Y)(G*1),Y;AZ$8,E;XORQ	Y,E;AA	S;a5:K	N,S;T	a4;NOTL	E;AC$5,E;P	F,E
A E,r0+16(FP)
O

TEXT ·Fn29742(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;T	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(E),G;B	·_consts+2120(SB),J;P	J,F;R(F)(G*1),F;B	·_consts+2128(SB),J;P	J,I;R(I)(G*1),E;B	·_consts+2136(SB),I;P	E,I;R(I)(G*1),G;K	G,F;Af	F,E
A E,r0+16(FP)
O

TEXT ·Fn29763(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;M	F,F;AF	SIB;R	SIB,J;H(I)(J*2),I;A	I,I;d	G,I;An(I),I;M	N,N;V	a0;P	N,F;A	F,F;R(G)(F*1),F;AN	F,I;P$16,I;AM$5,I;a0:A	I,E
A E,r0+24(FP)
O

TEXT ·Fn29767(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	I,$15;AJ	a0;A$15,G;U	a1;a0:A	I,G;a1:B	32(E),J;H(F)(G*4),F;H-12(F),F;A	F,F;A(J)(F*1),F;K	I,$14;w	a2;H-14(I),G;A	G,G;AQ(G)(G*1),G;AQ	1(G),G;BSRQ	G,G;d$-32,G;NEGQ	G;AC$10,G;Q$32256,G;U	a3;a2:Q	G,G;a3:H(G)(F*1),E
A E,r0+16(FP)
O

TEXT ·Fn29810(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	8(I),G;A(E)(G*1),G;H	8(N),J;AA	G;A	G,(E)(J*1);H	4(F),G;A(G)(E*1),G;H	4(I),J;H	4(N),S;P(E)(J*1),G;A	G,(E)(S*1);A	F,F;A(E)(F*1),F;A	I,G;A	N,I;P(E)(G*1),F;A	F,(E)(I*1)
O

TEXT ·Fn29813(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A(G)(F*1),G;P$12,I;A(I)(F*1),F;H(F)(F*1),I;K	G,I;AT	a1;K	F,G;y	a0;A$2,E
A E,r0+16(FP)
O
a0:AM$1,F;K	G,F;Aq	CL;R	CL,E
A E,r0+16(FP)
O
a1:A$3,E
A E,r0+16(FP)
O

TEXT ·Fn29882(SB),$120-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),E;B	·_consts+2144(SB),G;B	·_consts+2152(SB),W;B	·_consts+2160(SB),X;B	·_consts+2168(SB),g;A	N,j;AC$2,N;A	N,0a;H(j)(j*1),r;A(G)(E*1),G;A	G,36a;A(W)(E*1),W;A	W,16a;A(X)(E*1),X;A	X,8a;A(g)(E*1),g;A	g,24a;H(I)(j*4),I;B	E,104a;A$9,E;A	E,52a;B	104a,E;U	a1;a0:AA	G;A	0a,N
A	l4+24(FP),S
A	l5+28(FP),Y
A	8a,X;A	W,j;A	G,I;A	F,52a
A	l1+12(FP),F
A	36a,G;A	16a,W;a1:A	I,32a;k	r,I;A	I,I;B	I,96a;R(I)(E*1),I;A	I,68a;A	32a,W;H(j)(W*1),X;A	X,X;B	X,88a;R(X)(E*1),X;k	X,I;A	I,48a;H(I)(g*1),G;A	G,G;R(G)(E*1),G;k	j,W;A	W,W;B	W,80a;R(W)(E*1),W;A	W,64a;A	32a,I;A	I,F;B	F,72a;R(F)(E*1),F;k	F,W;P	g,W;A	W,W;R(W)(E*1),W;H(J)(J*1),Y;AR$1,Y;A	Y,60a;H(G)(W*4),G;K	G,Y;AY	a2;A	I,G;A	16a,I;A	8a,N
A	l5+28(FP),S
A	j,W;U	aa;a2:A	I,G;k	N,I;A	I,I;R(I)(E*1),I;A	j,W;Ag	j;H(j)(j*2),j;P	G,j;A	j,j;R(j)(E*1),j;k	j,I;P	g,I;A	I,I;R(I)(E*1),I;K	S,I;y	a3;A	16a,I;A	8a,N
A	l5+28(FP),S
U	aa;a3:A	68a,I;k	I,j;P	g,j;A	j,j;R(j)(E*1),j;K	S,j;AK	a4;A	16a,I;A	8a,N
A	l5+28(FP),S
U	aa;a4:A	64a,j;k	j,I;P	g,I;A	I,I;R(I)(E*1),I;K	S,I;AK	a5;A	16a,I;A	8a,N
A	l5+28(FP),S
U	aa;a5:H(W)(W*2),Y;P	G,Y;A	Y,Y;R(Y)(E*1),Y;H(G)(W*2),N;A	N,N;R(E)(N*1),N;k	N,Y;P	g,Y;A	Y,Y;R(Y)(E*1),Y;K	S,Y;AK	a6;A	16a,I;A	8a,N
A	l5+28(FP),S
U	aa;a6:k	X,N;P	g,N;A	N,N;R(N)(E*1),N;K	S,N;AK	a7;A	16a,I;A	8a,N
A	l5+28(FP),S
U	aa;a7:A	X,N;k	F,X;H(X)(g*1),Y;A	Y,Y;R(Y)(E*1),Y;K	S,Y;AK	a8;A	16a,I;A	8a,N
A	l5+28(FP),S
U	aa;a8:A	F,X;k	j,F
A	l5+28(FP),S
K	S,I;BG	BL;R	BL,I;K	S,Y;SETCC	R9B;R	R9B,Y;M	I,Y;T	a9;H(F)(F*2),F;A	48a,I;A	36a,N;P	N,I;A	I,I;d	E,I;AD(I),I;H(F)(I*1),Y;H	4(Y),Y;AM$3,Y;A	8a,N;P	N,Y;A	Y,Y;d	E,Y;AD(Y),Y;H(F)(I*1),F;H	3(F),F;AM$3,F;P	N,F;A	F,F;d	E,F;AD(F),F;A	16a,I;P	I,j;P	j,F;A	F,F;R(E)(F*1),F;B	80a,j;n	CL,(E)(j*1);k	Y,X;H(X)(I*1),F;A	F,F;R(E)(F*1),F;B	72a,Y;n	CL,(E)(Y*1);U	aa;a9:H(F)(F*2),I;H	3(I),I;AM$3,I;A	8a,Y;P	Y,I;A	I,I;d	E,I;AD(I),I;H(F)(F*2),F;H	4(F),F;AM$3,F;P	Y,F;A	F,F;d	E,F;AD(F),F;H	1(F),Y;AM$1,Y;A	16a,S;H(S)(Y*1),J;A	68a,g;P	g,J;A	J,J;R(E)(J*1),J;B	96a,g;n	SIB,(E)(g*1);H(j)(S*1),J;P	J,I;A	I,I;R(E)(I*1),I;B	80a,J;n	BL,(E)(J*1);k	F,X;H(X)(S*1),F;A	F,F;R(E)(F*1),F;B	72a,I;n	CL,(E)(I*1);k	Y,N;H(S)(N*1),F;A	F,F;R(E)(F*1),F;B	88a,I;n	CL,(E)(I*1);A	S,I
A	l3+20(FP),J
A	8a,N
A	l5+28(FP),S
A	24a,g;aa:A	52a,F;AI	F;K	F,$1;AB	a0;A	W,68a;B	·_consts+2144(SB),F;B	·_consts+2152(SB),G;B	·_consts+2160(SB),I;B	·_consts+2168(SB),J;A(F)(E*1),F;A	F,40a;A(G)(E*1),G;A	G,12a;A(I)(E*1),I;A	I,4a;A(J)(E*1),J;A	J,20a
A	l1+12(FP),N
H(N)(W*4),N;A	60a,Y
A	l4+24(FP),X
A	0a,g;A$9,j;U	ac;ab:AA	F;A	S,I;A	X,S;A	60a,Y;A	N,W
A	l4+24(FP),X
A	0a,g;A	F,N;A	G,j;A	40a,F;A	12a,G;ac:A	N,28a;k	r,N;A	N,N;B	N,96a;R(N)(E*1),N;A	N,64a;A	28a,G;H(W)(G*1),I;A	I,I;B	I,88a;R(I)(E*1),I;k	I,N;A	N,44a;H(N)(J*1),F;A	F,F;R(F)(E*1),F;k	W,G;A	G,G;B	G,80a;R(G)(E*1),G;A	G,56a;A	28a,N;A	N,S;B	S,72a;R(S)(E*1),S;k	S,G;P	J,G;A	G,G;R(G)(E*1),G;H(F)(G*4),F;K	F,Y;AY	ad;A	N,F;A	12a,I;A	W,N;A	4a,S
A	l5+28(FP),X
U	al;ad:A	N,F;k	g,N;A	N,G;R(G)(E*1),G;A	W,N;Ag	W;H(W)(W*2),W;P	F,W;A	W,W;R(W)(E*1),W;k	W,G;P	J,G;A	G,G;R(G)(E*1),G;K	X,G;y	ae;A	12a,I;A	4a,S
A	l5+28(FP),X
U	al;ae:A	64a,G;k	G,W;P	J,W;A	W,W;R(W)(E*1),W;K	X,W;AK	af;A	12a,I;A	4a,S
A	l5+28(FP),X
U	al;af:A	56a,W;k	W,G;P	J,G;A	G,G;R(G)(E*1),G;K	X,G;AK	ag;A	12a,I;A	4a,S
A	l5+28(FP),X
U	al;ag:H(N)(N*2),g;P	F,g;A	g,g;R(g)(E*1),g;H(F)(N*2),Y;A	Y,Y;R(E)(Y*1),Y;k	Y,g;P	J,g;A	g,g;R(g)(E*1),g;K	X,g;AK	ah;A	12a,I;A	4a,S
A	l5+28(FP),X
U	al;ah:k	I,Y;P	J,Y;A	Y,Y;R(Y)(E*1),Y;K	X,Y;AK	ai;A	12a,I;A	4a,S
A	l5+28(FP),X
U	al;ai:A	I,Y;k	S,I;P	J,I;A	I,I;R(I)(E*1),I;K	X,I;AK	aj;A	12a,I;A	4a,S
A	l5+28(FP),X
U	al;aj:A	S,g;k	W,S
A	l5+28(FP),X
K	X,G;BG	DL;R	DL,G;K	X,I;SETCC	BL;R	BL,I;M	G,I;T	ak;H(S)(S*2),G;A	44a,I;A	40a,S;P	S,I;A	I,I;d	E,I;AD(I),I;H(G)(I*1),Y;H	4(Y),Y;AM$3,Y;A	4a,S;P	S,Y;A	Y,Y;d	E,Y;AD(Y),Y;H(G)(I*1),G;H	3(G),G;AM$3,G;P	S,G;A	G,G;d	E,G;AD(G),G;A	12a,I;P	I,W;P	W,G;A	G,G;R(E)(G*1),G;B	80a,W;n	DL,(E)(W*1);k	Y,g;H(g)(I*1),G;A	G,G;R(E)(G*1),G;B	72a,Y;n	DL,(E)(Y*1);U	al;ak:H(S)(S*2),G;H	3(G),G;AM$3,G;A	4a,I;P	I,G;A	G,G;d	E,G;AD(G),G;H(S)(S*2),S;H	4(S),S;AM$3,S;P	I,S;A	S,S;d	E,S;AD(S),S;H	1(S),I;AM$1,I;A	12a,X;H(X)(I*1),J;A	64a,N;P	N,J;A	J,J;R(E)(J*1),J;B	96a,N;n	SIB,(E)(N*1);H(X)(W*1),J;P	J,G;A	G,G;R(E)(G*1),G;B	80a,J;n	DL,(E)(J*1);k	S,g;H(g)(X*1),G;A	G,G;R(E)(G*1),G;B	72a,J;n	DL,(E)(J*1);k	I,Y;H(X)(Y*1),G;A	G,G;R(E)(G*1),G;B	88a,I;n	DL,(E)(I*1);A	X,I;A	20a,J;A	68a,N;A	4a,S
A	l5+28(FP),X
al:H-1(j),G;K	G,$1;AB	ab
O

TEXT ·Fn29889(SB),$88-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),E;B	·_consts+2144(SB),G;B	·_consts+2152(SB),W;B	·_consts+2160(SB),X;B	·_consts+2168(SB),g;A(E)(G*1),G;A	G,28a;A(E)(W*1),W;A	W,16a;A(E)(X*1),X;A	X,8a;A(E)(g*1),g;A	g,20a;P$4,I;A$9,j;U	a1;a0:P	N,I;A	28a,G
A	l3+20(FP),J
A	16a,W;A	8a,X;A	F,j
A	l1+12(FP),F
a1:H-2(I),r;A	r,r;B	r,72a;R(r)(E*1),r;A	r,44a;H	1(I),W;A	W,W;B	W,64a;R(W)(E*1),W;k	W,r;A	r,32a;H(r)(g*1),F;A	F,F;R(F)(E*1),F;H-1(I),X;A	X,X;B	X,56a;R(X)(E*1),X;A	X,40a;A	I,G;B	G,48a;R(G)(E*1),G;k	G,X;P	g,X;A	X,X;R(X)(E*1),X;H(J)(J*1),r;AR$1,r;A	r,36a;H(F)(X*4),F;K	F,r;AY	a2;A	8a,G;A	16a,J;U	aa;a2:H-4(I),F;A	F,F;R(F)(E*1),F;H-3(I),X;A	X,X;R(X)(E*1),X;k	X,F;P	g,F;A	F,F;R(F)(E*1),F;K	S,F;y	a3;A	8a,G;A	16a,J;U	aa;a3:A	44a,F;k	F,X;P	g,X;A	X,X;R(X)(E*1),X;K	S,X;AK	a4;A	8a,G;A	16a,J;U	aa;a4:A	40a,X;k	X,F;P	g,F;A	F,F;R(F)(E*1),F;K	S,F;AK	a5;A	8a,G;A	16a,J;U	aa;a5:H	3(I),r;A	r,r;R(r)(E*1),r;H	2(I),J;A	J,J;R(J)(E*1),J;k	J,r;P	g,r;A	r,r;R(r)(E*1),r;K	S,r;AK	a6;A	8a,G;A	16a,J;U	aa;a6:k	W,J;P	g,J;A	J,J;R(J)(E*1),J;K	S,J;AK	a7;A	8a,G;A	16a,J;U	aa;a7:A	W,J;k	G,W;P	g,W;A	W,W;R(W)(E*1),W;K	S,W;AK	a8;A	8a,G;A	16a,J;U	aa;a8:A	G,r;k	X,G;K	Y,F;BG	CL;R	CL,F;K	Y,W;SETCC	R10B;R	R10B,W;M	F,W;T	a9;H(G)(G*2),F;A	28a,G;A	32a,J;P	G,J;A	J,J;d	E,J;AD(J),J;H(J)(F*1),W;H	4(W),W;AM$3,W;A	8a,G;P	G,W;A	W,W;d	E,W;AD(W),W;H(J)(F*1),F;H	3(F),F;AM$3,F;P	G,F;A	F,F;d	E,F;AD(F),F;A	16a,J;P	J,X;P	X,F;A	F,F;R(E)(F*1),F;B	56a,X;n	CL,(E)(X*1);k	W,r;H(r)(J*1),F;A	F,F;R(E)(F*1),F;B	48a,W;n	CL,(E)(W*1);U	aa;a9:H(G)(G*2),F;H	3(F),F;AM$3,F;A	8a,W;P	W,F;A	F,F;d	E,F;AD(F),F;H(G)(G*2),G;H	4(G),G;AM$3,G;P	W,G;A	G,G;d	E,G;AD(G),G;H	1(G),W;AM$1,W;A	16a,Y;H(Y)(W*1),S;A	44a,g;P	g,S;A	S,S;R(E)(S*1),S;B	72a,g;n	R8B,(E)(g*1);H(X)(Y*1),S;P	S,F;A	F,F;R(E)(F*1),F;B	56a,S;n	CL,(E)(S*1);k	G,r;H(r)(Y*1),F;A	F,F;R(E)(F*1),F;B	48a,G;n	CL,(E)(G*1);k	W,J;H(J)(Y*1),F;A	F,F;R(E)(F*1),F;B	64a,G;n	CL,(E)(G*1);A	8a,G;A	Y,J
A	l4+24(FP),S
A	l5+28(FP),Y
A	20a,g;aa:H-1(j),F;K	F,$1;AB	a0
A	N,l2+16(FP)
B	·_consts+2144(SB),F;B	·_consts+2152(SB),G;B	·_consts+2160(SB),I;B	·_consts+2168(SB),J;A(E)(F*1),F;A	F,24a;A(E)(G*1),G;A	G,12a;A(E)(I*1),I;A	I,4a;A(E)(J*1),J
A	l1+12(FP),W
P$4,W;A	36a,X;A$9,g;U	ac;ab:
A	l2+16(FP),j
P	j,W;A	N,G;A	r,I;A	j,N;A	36a,X;A	F,g;A	24a,F;ac:H-2(W),j;A	j,j;B	j,72a;R(j)(E*1),r;A	r,44a;H	1(W),j;A	j,j;B	j,64a;R(j)(E*1),j;k	j,r;H(r)(J*1),G;A	G,G;R(G)(E*1),G;H-1(W),I;A	I,I;B	I,56a;R(I)(E*1),I;A	I,40a;A	W,F;B	F,48a;R(F)(E*1),F;k	F,I;P	J,I;A	I,I;R(I)(E*1),I;H(G)(I*4),G;K	G,X;AY	ad;A	24a,G;A	12a,N;A	4a,r;U	al;ad:H-4(W),G;A	G,G;R(G)(E*1),G;H-3(W),I;A	I,I;R(I)(E*1),I;k	I,G;P	J,G;A	G,G;R(G)(E*1),G;K	S,G;y	ae;A	24a,G;A	12a,N;A	4a,r;U	al;ae:A	44a,G;k	G,I;P	J,I;A	I,I;R(I)(E*1),I;K	S,I;AK	af;A	24a,G;A	12a,N;A	4a,r;U	al;af:A	40a,I;k	I,G;P	J,G;A	G,G;R(G)(E*1),G;K	S,G;AK	ag;A	24a,G;A	12a,N;A	4a,r;U	al;ag:H	3(W),X;A	X,X;R(X)(E*1),X;H	2(W),N;A	N,N;R(N)(E*1),N;k	N,X;P	J,X;A	X,X;R(X)(E*1),X;K	S,X;AK	ah;A	24a,G;A	12a,N;A	4a,r;U	al;ah:k	j,N;P	J,N;A	N,N;R(N)(E*1),N;K	S,N;AK	ai;A	24a,G;A	12a,N;A	4a,r;U	al;ai:A	j,N;k	F,j;H(j)(J*1),X;A	X,X;R(X)(E*1),X;K	S,X;AK	aj;A	24a,G;A	12a,N;A	4a,r;U	al;aj:A	F,j;k	I,F;K	Y,G;BG	DL;R	DL,G;K	Y,X;SETCC	R11B;R	R11B,X;M	G,X;T	ak;H(F)(F*2),F;A	24a,G;H(G)(r*1),N;A	N,N;d	E,N;AD(N),N;H(N)(F*1),X;H	4(X),X;AM$3,X;A	4a,r;P	r,X;A	X,X;d	E,X;AD(X),X;H(N)(F*1),F;H	3(F),F;AM$3,F;P	r,F;A	F,F;d	E,F;AD(F),F;A	12a,N;P	N,I;P	I,F;A	F,F;R(E)(F*1),F;B	56a,I;n	CL,(E)(I*1);k	X,j;H(j)(N*1),F;A	F,F;R(E)(F*1),F;B	48a,I;n	CL,(E)(I*1);U	al;ak:H(F)(F*2),G;H	3(G),G;AM$3,G;A	4a,X;P	X,G;A	G,G;d	E,G;AD(G),G;H(F)(F*2),F;H	4(F),F;AM$3,F;P	X,F;A	F,F;d	E,F;AD(F),F;H	1(F),r;AM$1,r;A	12a,X;H(X)(r*1),Y;A	44a,S;P	Y,S;A	S,S;R(E)(S*1),S;B	72a,Y;n	R8B,(E)(Y*1);P	X,I;P	I,G;A	G,G;R(E)(G*1),G;B	56a,I;n	DL,(E)(I*1);k	F,j;H(j)(X*1),F;A	F,F;R(E)(F*1),F;B	48a,G;n	CL,(E)(G*1);k	r,N;H(N)(X*1),F;A	F,F;R(E)(F*1),F;B	64a,G;n	CL,(E)(G*1);A	24a,G;A	X,N
A	l4+24(FP),S
A	l5+28(FP),Y
A	4a,r;al:H-1(g),F;K	F,$1;AB	ab
O

TEXT ·Fn30007(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0
A	I,l0+8(FP)
B	32(E),G;B	G,48a;Q	F,F;A$172,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB)
A	l0+8(FP),G
H	72(G),J;B	48a,S;A$18957,(S)(J*1);P$92,G;A(S)(G*1),J;M	J,J;T	a0;A$0,(S)(G*1);a0:A$1,E
A E,r0+16(FP)
O

TEXT ·Fn3003(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),N
c	AL,(E);f	F,$2;V	a0;A$-1,E;U	a2;a0:B	32(E),G;A	I,J;A(J)(G*1),J;P$28,J;A(J)(G*1),G;M	G,G;T	a1;A$-1,E;U	a2;a1:A	N,F;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3001(SB);C 24a,E;a2:
A E,r0+32(FP)
O

TEXT ·Fn30036(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;A	I,G;A(E)(G*1),G;A	F,J;A	G,(E)(J*1);H	32(I),G;A(G)(E*1),G;H	32(F),J;A	G,(E)(J*1);H	64(I),G;A(E)(G*1),G;H	64(F),J;A	G,(E)(J*1);H	96(I),G;A(E)(G*1),G;P$96,F;A	G,(E)(F*1)
O

TEXT ·Fn30102(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	12(I),G;B$0,(E)(G*1);H	20(I),J;A$0,(E)(J*1);H	4(I),J;B$0,(E)(J*1);H	8(I),J;A	J,(E)(G*1);A	I,G;K	F,$256;A$256,I;As	I,F;A	F,(E)(G*1)
O

TEXT ·Fn30164(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;H	16(I),G;A	G,36a;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
H	24(G),J;B$0,(F)(J*1);A	36a,J;B$0,(F)(J*1);H	8(G),J;B$0,(F)(J*1);A	G,G;B$0,(F)(G*1);a0:
O

TEXT ·Fn30168(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;A	I,G;B(E)(G*1),G;A	F,J;B	G,(E)(J*1);H	20(I),G;A(E)(G*1),G;H	20(F),J;A	G,(E)(J*1);H	8(F),G;H	12(I),J;A(E)(J*1),J;P$8,I;P$12,F;k(E)(I*1),J;P(E)(G*1),J;A	J,(E)(F*1)
O

TEXT ·Fn30172(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C	F,G;A	F,J;B	G,F;A$1,N;AC	F,N;C	N,G;B	G,S;s$2,G;B	E,F;A$2147418112,E;B	G,Y;Q	G,G;DIVQ	S;B	32(F),G;A$4294967295,S;f	S,Y;AK	a0;Q	E,E;U	a2;a0:f	E,$4;AK	a1;Q	E,E;U	a2;a1:B	F,48a
A	I,l0+8(FP)
A	J,44a;B	F,E;A	N,I;A$4,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38024(SB);C 16a,E;B	48a,G;B	32(G),G
A	l0+8(FP),I
A	44a,J;a2:A	I,F;A	E,(G)(F*1);M	E,E;T	a3;Q	E,E
A E,r0+16(FP)
O
a3:H	8(I),F;A	J,(G)(F*1);H	4(I),F;H-32(J),I;Ag	I;A	I,(G)(F*1);A$1,E
A E,r0+16(FP)
O

TEXT ·Fn30652(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),E;A	J,G;P$324,I;P$80,F;A(E)(F*1),F;A(E)(F*1),F;A	N,J;z(E)(J*1),J;AN	J,F;P$4,F;AG$3,F;u$1023,F;P(E)(I*1),F;k$-128,F;R(E)(F*1),F;P(E)(G*1),S;A	S,G;n	CL,(E)(G*1)
O

TEXT ·Fn30730(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;B	32(E),N;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:H-32(S),J;A	J,80(E);M	F,F;V	a1;H	8(I),J;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty3(SB),J;f	S,J;T	a3
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a2
O
a1:B	E,J;a2:P$32,80(J)
O
a3:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn30737(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(J)(G*1),I;A	I,J;R(J)(G*1),J;A	F,N;A(N)(G*1),F;A	F,N;R(N)(G*1),G;K	G,J;T	a0;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A$1,E
A E,r0+16(FP)
O

TEXT ·Fn30741(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A(F),F;R	CL,G;A	G,I;AC$5,G;k	I,G;A	F,I;AG$8,F;R	CL,F;P	G,F;A	F,G;AC$5,F;k	G,F;A	I,G;AG$16,I;R	BL,I;P	I,F;A	F,I;AC$5,F;k	I,F;AG$24,G;H(G)(F*1),E
A E,r0+16(FP)
O

TEXT ·Fn30774(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a0;B	32(E),G;A	I,I;A(I)(G*1),I;M	I,I;T	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:H	8(I),J;A(G)(J*1),J;K	J,F;V	a2;P$4,I;A(I)(G*1),I;M	I,I;T	a1;U	a0;a2:A	I,E
A E,r0+16(FP)
O

TEXT ·Fn30812(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A	I,G;d	32(E),G;A(G),I;A	N,F;A$9437387,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn30847(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;T	a0;A$64,E
A E,r0+32(FP)
O
a0:B	32(G),F
A	l4+24(FP),G
A	G,G;A$0,(F)(G*1)
A	l3+20(FP),G
A	G,G;A	E,(F)(G*1);Q	E,E
A E,r0+32(FP)
O
a1:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn30813(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A	I,G;d	32(E),G;A(G),I;A	N,F;A$9437534,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn30847(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;T	a0;A$64,E
A E,r0+32(FP)
O
a0:B	32(G),F
A	l4+24(FP),G
A	G,G;A$0,(F)(G*1)
A	l3+20(FP),G
A	G,G;A	E,(F)(G*1);Q	E,E
A E,r0+32(FP)
O
a1:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn30824(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	36(I),G;P$32,I;A(F)(I*1),J;A(F)(G*1),G;H	1(J),N;K	G,N;AB	a0;Q	G,G;U	a1;a0:A	J,G;z(F)(G*1),G;P$2,J;a1:A	J,(F)(I*1);A	G,E
A E,r0+16(FP)
O

TEXT ·Fn30835(SB),$16-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;H-16(J),N;A	N,80(E);H-4(J),N;A	F,(G)(N*1);H-8(J),N;A	I,(G)(N*1);K	J,$8;V	a5;H-8(J),I;A	I,I;B(G)(I*1),G;B	G,I;AZ$32,G;M	I,I;V	a4;B	I,N;AM$31,I;B	N,S;Q	I,N;k	I,N;Al	G,G;V	a7;B	G,I;AM$31,G;B	I,Y;Q	G,I;k	G,I;AR	N,I;A	I,G;AQ(G)(G*1),G;AQ	1(G),G;BSRQ	G,G;d$-32,G;NEGQ	G;H-2(G),N;K	I,$1073741823;AB	a0;C	N,F;AC	F,Y;AC	F,S;U	a1;a0:A	N,W;Ag	N;C	N,F;AM	F,Y;AM	F,S;A	W,N;a1:A	Y,W;Ag	Y;A	S,X;Ag	S;K	X,W;y	a2;K	W,S;AH	S,Y;AH	W,S;U	a3;a2:K	W,S;AO	X,W;AO	Y,X;A	W,Y;A	X,S;a3:A	J,0a;A$1,F;A$1,W;U	a9;a4:B	G,F;AM$31,G;Q	G,F;k	G,F;U	a6;a5:Q	F,F;a6:A	J,80(E);A	F,E
A E,r0+16(FP)
O
a7:A	N,F;U	a6;a8:H(r)(J*1),Y;P$2,W;AC$2,j;A	0a,J;A	j,F;a9:H(S)(F*1),X;C	W,g;A	F,j;B	g,F;AM	F,X;A	X,4a;H(Y)(j*1),r;AM	F,r;A	r,g;Ag	r;H	1(W),F;C	F,F;Ag	X;M	Y,Y;A	4a,J;AH	X,J;AH	g,r;P	Y,J;P	r,S;H(S)(j*2),Y;AM	F,Y;H(J)(j*2),X;AM	F,X;A	X,g;Ag	X;A	Y,r;Ag	Y;M	J,J;AH	g,X;AH	Y,r;P	X,S;K	W,$21;T	a8;A	S,J;AM$31,S;A	S,Y;Q	J,S;k	Y,S;A	S,S;A$3688454934,Y;Ak	Y,S;d$1073741824,S;AZ$32,S;B	S,Y;Ag	S;M	J,J;AO	S,Y;K	I,$536870911;AB	aa;C	Y,I;P$-3,G;C	G,F;A$1,G;AC	F,G;C	G,G;AQ(I)(G*1),F;C	N,G;B	F,I;B	G,F;AM	F,I;A	0a,J;A	I,F;U	a6;aa:Ag	N;C	N,F;AC	F,Y;A	0a,J;A	Y,N;U	a7

TEXT ·Fn30850(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a2;M	F,F;V	a1
B	E,m+0(FP)
A	F,l1+12(FP)
B	32(E),G;A	I,J;A(J)(G*1),I;H	12(F),J;A(J)(G*1),F;B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:B	32(G),E
A	l1+12(FP),F
H	16(F),G;B$0,(E)(G*1);H	8(F),G;B$0,(E)(G*1);A	F,F;B$0,(E)(F*1)
O
a1:
O
a2:
O

TEXT ·Fn30857(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,S;A(S)(G*1),S;H	22(I),Y;A	Y,68a;z(Y)(G*1),Y;H	20(I),W;z(W)(G*1),N;H	20(F),J;A	J,64a;A	S,I;A	Y,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn30795(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a4;M	E,E;T	a3
A	l0+8(FP),J
K	J,$-20;V	a3
A	l1+12(FP),S
K	S,$-20;V	a3;B	32(G),Y;A	68a,W;z(Y)(W*1),N;H	22(S),X;z(X)(Y*1),X;K	X,N;T	a3;H	20(J),X;A	X,g;z(g)(Y*1),j;A	64a,r;A	r,F;z(F)(Y*1),F;K	F,j;T	a3;K	X,r;V	a3;A	E,60a;B	Y,80a;M	N,N;V	a1;B	g,72a;AC$3,N;P$24,S;A(S)(Y*1),I;P$24,J;A(J)(Y*1),F;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);B	80a,G;A	68a,J;z(J)(G*1),N;M	N,N;V	a0
A	l1+12(FP),J
P$28,J;A(J)(G*1),I
A	l0+8(FP),J
P$28,J;A(J)(G*1),F
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);B	80a,G;a0:B	72a,J;z(J)(G*1),j;A	60a,E
B	m+0(FP),G
A	l0+8(FP),J
A	l1+12(FP),S
B	80a,Y;a1:M	j,j;V	a2;H(j)(j*1),N;P$32,S;A(S)(Y*1),I;P$32,J;A(J)(Y*1),F;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	60a,E
A	l0+8(FP),J
A	l1+12(FP),S
B	80a,Y;a2:H	36(J),F;A(F)(Y*1),F;H	36(S),G;A(G)(Y*1),I;u$-2,F;u$1,I;AR	I,F;A	F,(Y)(G*1);a3:
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn30858(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;M	F,F;V	a0;K	I,$-20;V	a0;H	24(I),G;A(E)(G*1),G;M	G,G;V	a0;H	22(I),J;z(E)(J*1),J;M	J,J;V	a0
A	I,l0+8(FP)
A	N,l2+16(FP)
H	12(F),S;d	E,S;H	8(F),Y;d	E,Y;H	4(F),W;d	E,W;A	F,F;d	E,F;C(S),S;C(Y),Y;B	Y,24a;C(W),W;B	W,16a;C(F),F;A	G,X;U	a8;a0:M	N,N;V	a1;A	N,F;H	4(N),G;A(E)(F*1),F;A(E)(G*1),G;K	I,$-20;V	a1;H	22(I),J;z(E)(J*1),J;M	J,J;V	a1;P$24,I;A	J,N;u$3,J;A(E)(I*1),I;K	N,$4;AJ	a2;Q	S,S;U	a6;a1:
O
a2:Q	N,N;U	a4;a3:P$8,I;a4:A	I,S;P	F,(E)(S*1);H	4(I),S;A	S,S;P	G,(E)(S*1);AA	N;z	N,S;K	S,J;T	a3;U	a1;a5:A	W,N;a6:A	I,Y;P	F,(E)(Y*1);H	4(I),Y;A	Y,Y;P	G,(E)(Y*1);H	8(I),Y;A	Y,Y;P	F,(E)(Y*1);H	12(I),Y;A	Y,Y;P	G,(E)(Y*1);H	16(I),Y;A	Y,Y;P	F,(E)(Y*1);H	20(I),Y;A	Y,Y;P	G,(E)(Y*1);H	24(I),Y;A	Y,Y;P	F,(E)(Y*1);H	28(I),Y;A	Y,Y;P	G,(E)(Y*1);P$32,I;P$4,S;z	S,Y;A	N,W;u$65532,N;K	Y,N;T	a5;M	J,J;T	a2;U	a1;a7:
A	l0+8(FP),I
A	l2+16(FP),N
B	r,S;B	24a,Y;B	16a,W;a8:H	4(G),g;A	g,g;AQ(g)(E*1),j;C(j),j;B	S,r;Ak	j,S;B	S,8a;A	G,I;BD$63,S;B	8a,N;AQ(N)(S*1),N;AQ	32768(N),N;AZ$16,N;Ak	W,j;AQ(I)(E*1),S;C(S),S;Ak	S,Y;B	Y,0a;BD$63,Y;B	0a,W;AQ(W)(Y*1),Y;AQ	32768(Y),Y;AZ$16,Y;P	Y,N;A	N,(E)(g*1);Ak	F,S;B	j,N;BD$63,j;AQ(N)(j*1),N;AQ	32768(N),N;AZ$16,N;B	S,Y;BD$63,S;AQ(Y)(S*1),S;AQ	32768(S),S;AZ$16,S;P	S,N;A	N,(E)(I*1);P$8,G;H(X)(J*8),I;K	I,G;AB	a7
A	l0+8(FP),I
A	l2+16(FP),N
U	a0

TEXT ·Fn30866(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a2
B	E,m+0(FP)
B	32(E),J;A	I,N;A(J)(N*1),N;H	4(I),S;A(S)(J*1),S;P$12,S;A(S)(J*1),S;A(N)(J*1),J;M	S,S;V	a0;B	64(E),N;C	S,S;f	N,S;w	a4;B	56(E),N;s$4,S;B(N)(S*1),Y;B	8(N)(S*1),G;B	Ty4(SB),N;f	Y,N;T	a3
A	I,l0+8(FP)
A	J,44a;B(G),F;Ac$-16;L	F;Ac$16
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
A	44a,J;a0:A	I,F;A	J,I;B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O
a3:B	Y,E;B	N,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn30875(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
H	24(I),G;d	32(E),G;A(G),I;A	I,44a;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn30803(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;T	a2;B	G,E;A	44a,I
A	l3+20(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn30819(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+24(FP)
O
a1:M	E,E;T	a2;B	32(G),F;A	44a,G;P$32,G;B(F)(G*1),G
A	l0+8(FP),I
P$176,I;B	G,(F)(I*1);Q	E,E;a2:
A E,r0+24(FP)
O

TEXT ·Fn30902(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	F,F;Am	a0;P	N,F;M	F,F;A$0,E;AH	F,E;u$2147483584,E
A E,r0+24(FP)
O
a0:k	F,N;u$-64,N;Ag	N;A	N,E;AM$31,E;u	N,E
A E,r0+24(FP)
O

TEXT ·Fn30917(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	784(I),J;A(G)(J*1),J;M	J,J;T	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn30911(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;T	a1;B	32(G),G
A	l1+12(FP),F
A	l0+8(FP),I
a0:P$800,I;A(G)(I*1),I;A	F,F;A	I,(G)(F*1);Q	E,E;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn30922(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	100(I),J;A(J)(G*1),I;A	I,32a;H	8(F),J;A	J,36a;A(J)(G*1),F;B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	36a,J;A$0,(G)(J*1)
A	l1+12(FP),J
P$4,J;A	J,36a;A(J)(G*1),F;A	32a,I;B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:B	32(G),E;A	36a,F;A$0,(E)(F*1)
O

TEXT ·Fn30935(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	8(I),N;H	32(F),S;d	J,S;C(S),S;B	64(E),Y;A(J)(N*1),I;f	Y,S;w	a3;B	56(E),J;s$4,S;B(J)(S*1),N;B	8(J)(S*1),G;B	Ty4(SB),J;f	N,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F);Q	E,E
A E,r0+16(FP)
O
a2:B	N,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn30988(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	156(I),J;B(J)(G*1),J;H	24(F),N;B	J,(G)(N*1);H	148(I),J;B(J)(G*1),J;H	16(F),N;B	J,(G)(N*1);H	140(I),J;B(J)(G*1),J;H	8(F),N;B	J,(G)(N*1);P$132,I;B(I)(G*1),I;A	F,F;B	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31043(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	588(I),S;A(J)(S*1),S;P$8,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31044(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	588(I),S;A(J)(S*1),S;P$12,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31045(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	588(I),N;A(J)(N*1),N;P$16,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31046(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	588(I),S;A(J)(S*1),S;P$20,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31047(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	588(I),S;A(J)(S*1),S;P$24,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31048(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	588(I),N;A(J)(N*1),N;P$28,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31049(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	588(I),N;A(J)(N*1),N;P$32,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31050(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	588(I),S;A(J)(S*1),S;P$36,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31051(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	588(I),S;A(J)(S*1),S;P$40,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31052(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	588(I),N;A(J)(N*1),N;P$44,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31054(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	588(I),S;A(J)(S*1),S;P$52,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31056(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	588(I),N;A(J)(N*1),N;P$60,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty3(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31057(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	588(I),N;A(J)(N*1),N;P$64,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty3(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31060(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	592(I),S;A(J)(S*1),S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31061(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	592(I),N;A(J)(N*1),N;P$28,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31075(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$760,I;A(G)(I*1),I;A	F,F;n$0,(G)(F*1);M	I,I;V	a0;P$1500,I;A(G)(I*1),I;K	I,$65535;V	a0;n$1,(G)(F*1);a0:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31107(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	188(I),J;B(J)(G*1),J;H	24(F),N;B	J,(G)(N*1);H	180(I),J;B(J)(G*1),J;H	16(F),N;B	J,(G)(N*1);H	172(I),J;B(J)(G*1),J;H	8(F),N;B	J,(G)(N*1);P$164,I;B(I)(G*1),I;A	F,F;B	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31109(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;M	F,F;V	a0;H	152(I),S;A(S)(G*1),S;A	F,F;A	S,(G)(F*1);a0:M	N,N;V	a1;H	156(I),F;A(F)(G*1),F;A	N,N;A	F,(G)(N*1);a1:M	J,J;V	a2;H	160(I),F;A(F)(G*1),F;A	J,I;A	F,(G)(I*1);a2:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn3113(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	40(I),F;B$0,(E)(F*1);H	32(I),F;B$0,(E)(F*1);H	24(I),F;B$0,(E)(F*1);H	16(I),F;B$0,(E)(F*1);H	8(I),F;B$0,(E)(F*1);A	I,F;B$0,(E)(F*1)
O

TEXT ·Fn31142(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),G;P$504,G;A(G)(F*1),G;H	44(I),J;A(J)(F*1),I;K	G,$-108;V	a0;P$108,G;A	G,G;A(G)(F*1),G;M	G,G;T	a4;a0:Q	F,F;a1:M	F,F;V	a2
B	E,m+0(FP)
A	J,36a;B E,(Z);A I,8a;L ·gcasmFwdFn30776(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;B	32(F),E;A	36a,F;A$0,(E)(F*1);a2:
O
a3:
O
a4:H	8(G),N;A(F)(N*1),N;K	N,I;V	a5;P$4,G;A(G)(F*1),G;M	G,G;T	a4;U	a0;a5:A	G,F;U	a1

TEXT ·Fn31161(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;A	I,G;A(G)(F*1),G;P$132,G;A(G)(F*1),G;H	104(G),J;R(J)(F*1),J;H	16(I),N;A	J,(F)(N*1);P$105,G;R(G)(F*1),G;P$20,I;k	J,G;AA	G;A	G,(F)(I*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn3121(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn13600(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),I
H-8(I),G;A	G,G;A(F)(G*1),F;M	F,F;V	a0;B	G,32a;A	F,I;B E,(Z);A I,8a;L ·Fn32794(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),I
a0:P$-16,I;B E,(Z);A I,8a;L ·gcasmFwdFn3096(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn31227(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A$8,(G)(J*1);P$16,I;A(I)(G*1),I;P$8,I;A(I)(G*1),I;A	F,F;A	I,J;AS$16,I;Q	J,I;u$-16711936,I;AG$8,I;AS$24,J;Q	J,I;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31231(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A$10,(G)(J*1);P$16,I;A(I)(G*1),I;P$8,I;A(I)(G*1),I;A	F,F;A	I,J;AS$16,I;Q	J,I;u$-16711936,I;AG$8,I;AS$24,J;Q	J,I;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31233(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;H-16(J),N;A	N,80(E);H-4(J),N;A	F,(G)(N*1);H	16(I),F;A(F)(G*1),F;H	12(F),I;A(I)(G*1),I;A	I,N;AS$16,I;Q	N,I;u$-16711936,I;AG$8,I;AS$24,N;Q	I,N;M	N,N;V	a0;H-4(J),I;A	I,I;A(I)(G*1),I;Q	S,S;U	a2;a0:Q	F,F;a1:A	J,80(E);A	F,E
A E,r0+16(FP)
O
a2:H(S)(N*1),Y;AG$1,Y;H(Y)(Y*2),W;H(F)(W*4),X;H	20(X),X;A	X,X;H(F)(W*4),g;H	16(g),g;A	g,g;A(g)(G*1),g;A	g,j;AS$16,g;Q	j,g;u$-16711936,g;AG$8,g;AS$24,j;Q	g,j;A(X)(G*1),X;K	I,j;AJ	a3;A	X,S;AS$16,X;Q	S,X;u$-16711936,X;AG$8,X;AS$24,S;Q	X,S;K	I,S;w	a5;H	1(Y),S;U	a4;a3:A	Y,N;a4:K	N,S;AB	a2;U	a6;a5:H(F)(W*4),F;H	24(F),F;A	F,F;A(F)(G*1),F;k	j,I;A	I,G;NOTL	I;A	F,N;AS$16,F;Q	N,F;u$-16711936,F;AG$8,F;AS$24,N;Q	F,N;H(G)(N*1),F;K	I,N;A$0,G;At	F,G;U	a7;a6:Q	G,G;a7:A	G,F;U	a1

TEXT ·Fn31238(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A$12,(G)(J*1);P$16,I;A(I)(G*1),I;P$8,I;A(I)(G*1),I;A	F,F;A	I,J;AS$16,I;Q	J,I;u$-16711936,I;AG$8,I;AS$24,J;Q	J,I;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31239(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;H-16(J),N;A	N,80(E);H-4(J),N;A	F,(G)(N*1);H	16(I),F;A(F)(G*1),F;H	12(F),I;A(I)(G*1),I;A	I,N;AS$16,I;Q	N,I;u$-16711936,I;AG$8,I;AS$24,N;Q	N,I;M	I,I;V	a0;H-4(J),N;A	N,N;A(N)(G*1),N;Q	S,S;U	a2;a0:Q	F,F;a1:A	J,80(E);A	F,E
A E,r0+16(FP)
O
a2:H(S)(I*1),Y;AG$1,Y;H(Y)(Y*2),W;H(F)(W*4),X;H	20(X),X;A	X,X;H(F)(W*4),g;H	16(g),g;A	g,g;A(g)(G*1),g;A	g,j;AS$16,g;Q	j,g;u$-16711936,g;AG$8,g;AS$24,j;Q	j,g;A(X)(G*1),X;K	N,g;AJ	a3;A	X,S;AS$16,X;Q	S,X;u$-16711936,X;AG$8,X;AS$24,S;Q	S,X;K	N,X;w	a5;H	1(Y),S;U	a4;a3:A	Y,I;a4:K	I,S;AB	a2;U	a6;a5:H(F)(W*4),F;H	24(F),F;A	F,F;A(F)(G*1),F;A	F,G;AS$16,F;Q	G,F;u$-16711936,F;AG$8,F;AS$24,G;Q	G,F;U	a1;a6:Q	F,F;U	a1

TEXT ·Fn31244(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(F),J;A$13,(G)(J*1);P$16,I;A(I)(G*1),I;P$8,I;A(I)(G*1),I;A	F,F;A	I,J;AS$16,I;Q	J,I;u$-16711936,I;AG$8,I;AS$24,J;Q	J,I;A	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31246(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	36(I),J;A$0,(G)(J*1);H	44(I),J;A(J)(G*1),J;M	J,J;V	a0;H	40(I),N;A(N)(G*1),F;M	F,F;V	a0
B	E,m+0(FP)
A	N,36a;A	J,I;B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),E;A	36a,F;A$0,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn31259(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),N;A	N,56a;H-16(N),J;A	J,80(E);H-4(N),J;A	J,60a;A$0,(G)(J*1);P$-4,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn31298(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;A	60a,I;A(F)(I*1),E;A	56a,F;A	F,80(G)
A E,r0+16(FP)
O

TEXT ·Fn31260(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(N)(J*1),N;P$584,N;A(N)(J*1),N;P$8,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31261(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(N)(J*1),N;P$584,N;A(N)(J*1),N;P$12,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn3129(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;d	·_consts+328(SB),G;A(G),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn3130(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;K	E,$-1;T	a2;B	G,E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E
A	l1+12(FP),F
P$8,F;A$1,(E)(F*1);a2:
O

TEXT ·Fn31310(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	924(I),J;A(J)(G*1),F;M	F,F;V	a0
B	E,m+0(FP)
A	F,36a;H	100(I),J;H	104(I),N;A(N)(G*1),I;P$12,F;A(J)(G*1),G;A	G,32a;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn30820(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	32a,I;A	36a,F;B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn31326(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	932(I),J;A(J)(G*1),F;M	F,F;V	a0
B	E,m+0(FP)
A	F,36a;H	100(I),J;H	104(I),N;A(N)(G*1),I;P$8,F;A(J)(G*1),G;A	G,32a;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn30820(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	32a,I;A	36a,F;B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn31378(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	20(F),J;B(G)(J*1),J;H	24(I),S;B	J,(G)(S*1);A	F,J;A(G)(J*1),J;H	4(I),S;A	J,(G)(S*1);Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn31379(SB)
B	m+0(FP),E
A	l0+8(FP),I
A	l1+12(FP),F
A$1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn31379(SB)
O

TEXT ·Fn31380(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	36(I),J;A(G)(J*1),J;A(J)(G*1),J;P$100,J;H	40(I),N;A(N)(G*1),F;A(J)(G*1),I;M	F,F;V	a0;A	I,32a;A	F,36a;A	I,G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn30742(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	36a,F;A	32a,I;a0:B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
O
a1:
O

TEXT ·Fn31408(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	76(I),F;A$0,(E)(F*1);H	64(I),F;A$0,(E)(F*1);H	52(I),F;A$0,(E)(F*1);H	40(I),F;A$0,(E)(F*1);H	28(I),F;A$0,(E)(F*1);H	12(I),F;B$1,(E)(F*1);H	4(I),F;A$0,(E)(F*1)
O

TEXT ·Fn31414(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	76(I),F;A$0,(E)(F*1);H	64(I),F;A$0,(E)(F*1);H	52(I),F;A$0,(E)(F*1);H	40(I),F;A$0,(E)(F*1);H	28(I),F;A$0,(E)(F*1);H	12(I),F;B$2,(E)(F*1);H	4(I),F;A$0,(E)(F*1)
O

TEXT ·Fn31431(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	8(N),G;B$0,(E)(G*1);A	N,J;B$0,(E)(J*1);H	72(F),S;A(S)(E*1),S;P$16,I;A(E)(I*1),I;K	I,S;T	a2;K	F,$-108;V	a2;M	N,N;V	a2;H	110(F),I;z(E)(I*1),I;M	I,I;V	a1;P$112,F;A(F)(E*1),F;H	4(F),S;A	F,Y;A(S)(E*1),S;A(Y)(E*1),Y;K	I,$1;V	a0
A	N,l2+16(FP)
H	8(F),W;A	Y,X;A	S,g;U	a6;a0:A	S,F;A	Y,I;U	a4;a1:Q	F,F;Q	I,I;Q	S,S;Q	Y,Y;U	a3;a2:
O
a3:A	F,(E)(G*1);A	I,(E)(J*1);H	12(N),F;A	S,(E)(F*1);H	4(N),F;A	Y,(E)(F*1);U	a2;a4:A	F,W;A	I,F;A	Y,I;A	S,Y;A	W,S;U	a3;a5:
A	l2+16(FP),N
a6:H	4(W),j;A	j,j;A(j)(E*1),j;A	W,r;A(r)(E*1),r;P$8,W;H(F)(I*8),N;K	g,j;AO	j,g;K	S,j;AH	j,S;K	X,r;AO	r,X;K	Y,r;AH	r,Y;K	N,W;AB	a5
A	l2+16(FP),N
A	g,F;A	X,I;U	a4

TEXT ·Fn31466(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);A	F,I;A$8572267,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;V	a0;A$12,E;U	a1;a0:
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
H	76(G),I;B(I)(F*1),I
A	l2+16(FP),J
H	8(J),N;B	I,(F)(N*1);P$68,G;B(G)(F*1),G;A	J,I;B	G,(F)(I*1);Q	E,E;a1:
A E,r0+24(FP)
O

TEXT ·Fn31518(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	8(I),F;A(F)(E*1),F;M	F,F;V	a0;H	16(I),G;A(G)(E*1),G;H	16(G),I;A(I)(E*1),I;H	124(F),J;A	I,(E)(J*1);H	8(G),I;B(I)(E*1),I;H	116(F),J;B	I,(E)(J*1);A	G,G;B(G)(E*1),G;P$108,F;B	G,(E)(F*1);a0:
O

TEXT ·Fn31530(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),G;A	I,J;A(J)(G*1),J;A	J,32a;H	108(I),N;A	N,36a;A(N)(G*1),F;A	J,I;B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G;A	36a,J;A$0,(G)(J*1)
A	l0+8(FP),J
P$116,J;A	J,36a;A(J)(G*1),F;A	32a,I;B E,(Z);A I,8a;A F,12a;L ·Fn30730(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),E;A	36a,F;A$0,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn31554(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;A	I,G;A(G)(F*1),G;H	376(G),J;A(J)(F*1),J;H	16(I),N;A	J,(F)(N*1);H	384(G),N;A(N)(F*1),N;H	24(I),S;A	N,(F)(S*1);P$380,G;A(G)(F*1),G;P$20,I;k	J,G;A	G,(F)(I*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31556(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	16(I),J;A(J)(G*1),J;K	F,J;AK	a0;Q	F,F;U	a2;a0:H	20(I),N;A(N)(G*1),N;P	N,J;K	F,J;AJ	a1;Q	F,F;U	a2;a1:P$24,I;P	F,F;P(G)(I*1),F;A	F,F;z(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn31560(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(N)(J*1),N;P$488,N;A(N)(J*1),N;P$8,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31561(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(N)(J*1),N;P$488,N;A(N)(J*1),N;P$12,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31567(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	12(I),J;A(G)(J*1),I;H	22(I),J;z(J)(G*1),J;H	58(I),S;z(S)(G*1),S;H	4(I),Y;A(G)(Y*1),G;P	F,J;P	S,J;K	G,J;AJ	a0;Q	E,E;U	a1;a0:
B	E,m+0(FP)
Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn30733(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31608(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$32,I;B E,(Z);A I,8a;L ·gcasmFwdFn14150(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F
A	l0+8(FP),G
H	12(G),I;A	E,(F)(I*1);M	E,E;T	a0;A$-2,E
A E,r0+16(FP)
O
a0:H	8(G),I;A$0,(F)(I*1);A	G,G;B$137438953472,I;B	I,(F)(G*1);Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31612(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	F,G;d	32(E),G;A(G),F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn31610(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;T	a2;B	G,E
A	l1+12(FP),I
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn31601(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a3;A	E,44a;B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn31597(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	44a,E;a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn31648(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2176(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28246908,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn31649(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28246908,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2184(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn31650(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2176(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28246908,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn31649(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28246908,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2192(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn3168(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	28(I),G;d	32(E),G;K(G),$0;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
Q	I,I;B E,(Z);A I,8a;L ·gcasmFwdFn3098(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
A	G,I;A	E,(F)(I*1);P$4,E;A(F)(E*1),E;P$8,G;M$64,E;A$262,E;A$6,I;v	I,E;A	E,(F)(G*1)
O

TEXT ·Fn31700(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),S;A	96(E),Y;A	S,W;k	Y,S;K	S,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),S;H-32(W),Y;A	Y,80(E);A	I,Y;A(S)(Y*1),Y;P$36,Y;d	Y,S;C(S),S;B	64(E),Y;f	Y,S;w	a3;B	56(E),Y;s$4,S;B(Y)(S*1),W;B	8(Y)(S*1),G;B	Ty11(SB),S;f	W,S;T	a2
B	E,m+0(FP)
B(G),S;L	S
B	m+0(FP),S
K	40(S),$0;V	a1
O
a1:P$32,80(S)
O
a2:B	W,E;B	S,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31706(SB),$40-36
D
B m+0(FP),E
C l0+8(FP),I
q l1+16(FP),X0
C l2+24(FP),F
C l3+28(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);A	I,S;A(J)(S*1),S;P$44,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty12(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+32(FP)
O
a1:P$32,80(J)
A E,r0+32(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31712(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);A	I,S;A(J)(S*1),S;P$156,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;Q	N,N;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31713(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);A	I,S;A(J)(S*1),S;P$156,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;A$3,N;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31714(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);A	I,S;A(J)(S*1),S;P$156,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;A$1,N;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31715(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);A	I,S;A(J)(S*1),S;P$156,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;A$2,N;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31755(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn31754(SB)
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
H	32(G),J;q(F)(J*1),X0;P$16,G;d	G,F;SUBSD(F),X0;q	·gcf64_401921fb54442d18(SB),X1;Aj	X0,X2;Av	X1,X2;R	Sse41(SB),F;M	F,F;V	a0;ROUNDSD$1,X2,X1;U	a1;a0:q	X0,32a;Aj	X2,X0;q X0,(Z);L ·gcasmMathFloor(SB);q 8a,X0;Aj	X0,X1;q	32a,X0;a1:q	·gcf64_c01921fb54442d18(SB),X2;MULSD	X2,X1;Aw	X1,X0
q X0,r0+16(FP)
O

TEXT ·Fn31761(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn31754(SB)
B	m+0(FP),F
B	32(F),F
A	l1+12(FP),G
H	32(G),J;q(F)(J*1),X0;P$16,G;d	G,F;SUBSD(F),X0;q	·gcf64_401921fb54442d18(SB),X1;Aj	X0,X2;Av	X1,X2;R	Sse41(SB),F;M	F,F;V	a0;ROUNDSD$1,X2,X1;U	a1;a0:q	X0,32a;Aj	X2,X0;q X0,(Z);L ·gcasmMathFloor(SB);q 8a,X0;Aj	X0,X1;q	32a,X0;a1:q	·gcf64_c01921fb54442d18(SB),X2;MULSD	X2,X1;Aw	X1,X0
q X0,r0+16(FP)
O

TEXT ·Fn31780(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),S;A	96(E),Y;A	S,W;k	Y,S;K	S,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),S;H-32(W),Y;A	Y,80(E);A	I,Y;A(S)(Y*1),Y;P$28,Y;d	Y,S;C(S),S;B	64(E),Y;f	Y,S;w	a3;B	56(E),Y;s$4,S;B(Y)(S*1),W;B	8(Y)(S*1),G;B	Ty11(SB),S;f	W,S;T	a2
B	E,m+0(FP)
B(G),S;L	S
B	m+0(FP),S
K	40(S),$0;V	a1
O
a1:P$32,80(S)
O
a2:B	W,E;B	S,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31784(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2200(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28246972,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn31785(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28246972,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2208(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn31786(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2200(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28246972,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn31785(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28246972,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2216(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn31815(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2224(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28246996,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn31816(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28246996,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2232(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn31817(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2224(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28246996,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn31816(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28246996,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2240(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn31844(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;B	G,40a;A$25837528,(F)(G*1);P$48,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F;B	40a,G;A$25837944,(F)(G*1)
A	l0+8(FP),I
P$12,I;B E,(Z);A I,8a;L ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A	l0+8(FP),E
A E,r0+16(FP)
O

TEXT ·Fn31845(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;B	G,40a;A$25837528,(F)(G*1);P$48,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F;B	40a,G;A$25837944,(F)(G*1)
A	l0+8(FP),I
P$12,I;B E,(Z);A I,8a;L ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn31875(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;K	N,$2;AK	a2;H	84(I),J;A(G)(J*1),S;M	N,N;V	a0;C	F,N;A	F,E;B	N,F;A$1,Y;AC	F,Y;U	a1;a0:A	F,E;Q	Y,Y;a1:u$31,E;B	E,F;A$-2,N;AS	F,N;u	S,N;AR	Y,N;A	N,(G)(J*1);A	I,E
A E,r0+24(FP)
O
a2:A	J,F;A$1,(G)(F*1);A	I,E
A E,r0+24(FP)
O

TEXT ·Fn31893(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	J,G;d	32(E),G;K(G),$0;AT	a1;M	N,N;V	a0;AC$6,F;H(I)(F*1),E;H	2040(E),E
A E,r0+24(FP)
O
a0:AC$6,F;H(I)(F*1),E;H	2232(E),E
A E,r0+24(FP)
O
a1:H	1860(I),E
A E,r0+24(FP)
O

TEXT ·Fn31904(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	I,F;d	32(E),F;A(F),F;A	F,48a;A$64,I;B E,(Z);A I,8a;L ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;V	a0;A	E,52a;A	E,I;B	F,E
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1;A	52a,E
B	m+0(FP),F
a0:A	48a,I
A	l2+16(FP),N
A	l3+20(FP),J
A	E,G;B	F,E;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn35252(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn3195(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;T	a2;H	16(I),E;A(G)(E*1),E;K	E,$8;V	a0;P$-8,E;U	a1;a0:A$27981276,E;a1:P$4,E;d	G,E;C(E),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O
a2:
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a3
O
a3:
O

TEXT ·Fn31974(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),S;A	96(E),Y;A	S,W;k	Y,S;K	S,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),S;H-32(W),Y;A	Y,80(E);A	I,Y;A(S)(Y*1),Y;P$284,Y;d	Y,S;C(S),S;B	64(E),Y;f	Y,S;w	a3;B	56(E),Y;s$4,S;B(Y)(S*1),W;B	8(Y)(S*1),G;B	Ty9(SB),S;f	W,S;T	a2
B	E,m+0(FP)
B(G),S;A	J,N;L	S
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	W,E;B	S,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn31976(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),S;A	96(E),Y;A	S,W;k	Y,S;K	S,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),S;H-32(W),Y;A	Y,80(E);A	I,Y;A(S)(Y*1),Y;P$292,Y;d	Y,S;C(S),S;B	64(E),Y;f	Y,S;w	a3;B	56(E),Y;s$4,S;B(Y)(S*1),W;B	8(Y)(S*1),G;B	Ty9(SB),S;f	W,S;T	a2
B	E,m+0(FP)
B(G),S;A	J,N;L	S
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	W,E;B	S,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32009(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25840696,(F);A$3140,F;U	a1;a0:P$-64,F
A	l0+8(FP),I
a1:A	F,44a;P	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a2;A	44a,F;K	F,$4;T	a0
A	l0+8(FP),E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn32010(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25840696,(F);A$3140,F;U	a1;a0:P$-64,F
A	l0+8(FP),I
a1:A	F,44a;P	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a2;A	44a,F;K	F,$4;T	a0
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;T	a2
O
a2:
O

TEXT ·Fn32024(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2248(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247120,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32025(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247120,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2256(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn32026(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2248(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247120,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32025(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247120,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2264(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn32054(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn32040(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
P$24,G;A$3,(F)(G*1);A$64,I;B E,(Z);A I,8a;L ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:A	E,44a;A	E,I;B	F,E
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:B	32(G),F;A	44a,E;a3:
A	l0+8(FP),G
P$8,G;A	E,(F)(G*1)
O

TEXT ·Fn32060(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25842204,(F);B E,(Z);L ·gcasmFwdFn34415(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a0
A	l0+8(FP),I
P$4,I;A	E,G;B	F,E;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn34402(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn34415(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a0
A	l0+8(FP),I
P$40,I;A	E,G;B	F,E;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn34402(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A	l0+8(FP),E
A E,r0+16(FP)
O

TEXT ·Fn32087(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A$25842336,(F)(G*1);H	148(I),G;R(F)(G*1),G;M	G,G;V	a0;H	140(I),G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
a0:P$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn32069(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
A	l0+8(FP),E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn32129(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$56,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32133(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;A	J,S;A(S)(G*1),S;M	S,S;AY	a0;Q	E,E;U	a1;a0:
B	E,m+0(FP)
H	4(I),S;A(S)(G*1),S;H-1(F),Y;Ag	Y;H	100(I),W;d	W,G;AD(G),G;M	S,S;v	F,Y;M	G,G;AH	Y,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn31730(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;a1:
A E,r0+24(FP)
O
a2:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn32136(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2272(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247132,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32137(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247132,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2280(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn32138(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2272(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247132,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32137(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247132,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2288(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn32163(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2296(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247148,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32164(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247148,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2304(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn32165(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2296(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247148,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32164(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247148,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2312(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn32167(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A	F,N;A$2,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn31686(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),F
A	l1+12(FP),G
A	G,G;A(F)(G*1),G;M	G,G;AT	a0;B	·_consts+2320(SB),G;H(G)(E*4),G;A	G,G;A(F)(G*1),F;U	a1;a0:Q	F,F;a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn32180(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2328(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247160,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32181(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247160,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2336(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn32182(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2328(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247160,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32181(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247160,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2344(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn32193(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);H(F)(F*2),G;A	G,44a;H(N)(G*4),I;H-11(I),I;A	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn32190(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,40a;A	44a,J
A	l2+16(FP),N
H(N)(J*4),I;H-12(I),I;B	G,E
A	l3+20(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn32190(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+24(FP)
O
a1:B	32(G),F
A	l3+20(FP),G
A	G,G;A(F)(G*1),F;A	40a,G;k	E,G;M	F,F;A$0,E;As	G,E
A E,r0+24(FP)
O

TEXT ·Fn32201(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2352(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247188,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32202(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247188,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2360(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn32203(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2352(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28247188,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32202(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28247188,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2368(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn32208(SB),$64-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C	F,F;B	F,48a;AQ(F)(F*4),G;AQ(F)(G*2),E;AQ	3(E),E;Al	E,E;Am	a0;A$30,I;B E,(Z);B I,8a;L Hp400(SB);B 16a,E;U	a1;a0:AQ(F)(G*2),E;AQ	4(E),E;A$30,I;B E,(Z);B I,8a;L Hp400(SB);B 16a,E;DECQ	E;a1:
A	l2+16(FP),F
AV	X0,X0;Ay	F,X0;q	·gcf64_403d800000000000(SB),X1;MULSD	X1,X0;R	Sse41(SB),F;M	F,F;V	a2;ROUNDSD$2,X0,X0;U	a3;a2:B	E,40a;q X0,(Z);L ·gcasmMathCeil(SB);q 8a,X0;B	40a,E;a3:B	48a,F;BA$354,F,F;d$-354,F;AV	X1,X1;Ar	F,X1;Aw	X1,X0;AV	X1,X1;Ar	E,X1;Aw	X1,X0;AE	X0,X0;T	a4;JPC	a5;a4:Q	F,F;U	a8;a5:q	·gcf64_c3e0000000000000(SB),X1;AE	X0,X1;AJ	a6;B$-9223372036854775808,F;U	a8;a6:q	·gcf64_43e0000000000000(SB),X1;AE	X1,X0;AJ	a7;B$9223372036854775807,F;U	a8;a7:CVTTSD2SQ	X0,F;a8:B	F,E
B E,r0+24(FP)
O

TEXT ·Fn32209(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
H	1(N),G;AG$31,G;H(N)(G*1),G;H	1(G),G;u$-2,G;A	N,I;k	G,N;H	30(N),G;K	I,$11;T	a0;H(F)(F*4),I;H(F)(I*2),J;H(F)(I*2),F;H	14(F),F;C	F,F;B	F,I;BD$63,F;A$2290649225,N;Ak	N,I;BD$36,I;k	F,I;Ah$30,I,F;k	F,J;H	14(J),F;K	F,$11;A$30,F;AO	F,G;a0:A	G,E
A E,r0+24(FP)
O

TEXT ·Fn32221(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);A	I,S;A(J)(S*1),S;P$240,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a3;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn3223(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;d	·_consts+336(SB),G;A(G),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn3224(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;K	E,$-1;T	a2;B	G,E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E
A	l1+12(FP),F
P$8,F;A$1,(E)(F*1);a2:
O

TEXT ·Fn32259(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),J;H	140(I),N;A(N)(J*1),N;M	N,N;V	a0;A	N,S;A(S)(J*1),S;P$4,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a4;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty4(SB),J;f	Y,J;T	a3;B(G),F;A	N,I;Ac$-24;L	F;Ac$24
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
a0:P$72,I;B E,(Z);A I,8a;L ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
P$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:
A	l0+8(FP),E
A E,r0+16(FP)
O
a3:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn32293(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	4(F),G;A(E)(G*1),J;H	4(I),N;A	J,(E)(N*1);A	I,J;A$25849780,(E)(J*1);H	8(F),J;z(E)(J*1),J;H	8(I),N;AW	J,(E)(N*1);P$10,F;R(E)(F*1),F;P$10,I;n	CL,(E)(I*1);A$0,(E)(G*1)
O

TEXT ·Fn3238(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;d	·_consts+344(SB),G;A(G),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn3239(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;K	E,$-1;T	a2;B	G,E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E
A	l1+12(FP),F
P$8,F;A$1,(E)(F*1);a2:
O

TEXT ·Fn32395(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	56(I),J;AW$0,(G)(J*1);H	44(I),J;A$0,(G)(J*1);H	36(I),J;B$0,(G)(J*1);H	4(I),J;n$0,(G)(J*1);A	I,J;A$25855028,(G)(J*1);B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn32396(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A E,r0+16(FP)
O

TEXT ·Fn32498(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	F,N;A(J)(N*1),N;P$16,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),I;f	S,I;T	a2
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F);M	E,E;AU	CL;R	CL,E
A E,r0+16(FP)
O
a2:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32503(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;K	F,$999;AB	a0;H	4(I),G;n$0,(E)(G*1);H	2(I),G;AW$-1,(E)(G*1);A	I,G;AW	F,(E)(G*1);H	8(I),F;n$0,(E)(F*1)
O
a0:H	8(I),F;n$1,(E)(F*1);A	I,F;A$65810,(E)(F*1)
O

TEXT ·Fn32544(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	148(F),G;d	32(E),G;R(G),G;Ad$0,G;AJ	a0;P$144,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1
O
a0:P$16,F;A$3,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn35508(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn32551(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	N,G;u$768,N;M$512,G;A$68,J;A$196,S;v	S,J;M$256,G;A$4,G;v	G,J;K	N,$768;A$132,G;Aa	G,J;P	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:
O

TEXT ·Fn32561(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	1324(I),N;A(J)(N*1),N;P$24,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;P$1324,I;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32562(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	1324(I),N;A(J)(N*1),N;P$28,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;P$1324,I;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32563(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	1324(I),N;A(J)(N*1),N;P$32,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;P$1324,I;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32564(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	1324(I),N;A(J)(N*1),N;P$20,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;P$1324,I;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32566(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	1324(I),N;A(J)(N*1),N;P$40,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;P$1324,I;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32567(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	1324(I),N;A(J)(N*1),N;P$44,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;P$1324,I;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32628(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25858084,(F);P$352,I;B E,(Z);A I,8a;L ·gcasmFwdFn32393(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
P$288,I;B E,(Z);A I,8a;L ·gcasmFwdFn32393(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
B E,(Z);A I,8a;L ·Fn32087(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn3266(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;d	·_consts+352(SB),G;A(G),G;M	G,G;T	a0
A	I,l0+8(FP)
Q	F,F;A	F,N;A	I,J;A	F,I;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn34893(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),J;d	·_consts+352(SB),J;A	E,(J)
A	l0+8(FP),I
A	E,G
B	m+0(FP),E
a0:A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn33843(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn32662(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H(N)(N*4),J;H(I)(J*4),J;H(J)(F*4),J;H	8(J),J;A	J,J;A(J)(G*1),J;K	N,$5;V	a0;M	J,J;T	a0;H(I)(F*4),F;H	108(F),F;A	F,F;A(F)(G*1),J;a0:A	J,E
A E,r0+24(FP)
O

TEXT ·Fn32680(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25858952,(F);P$288,I;B E,(Z);A I,8a;L ·gcasmFwdFn32393(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
k$-128,I;B E,(Z);A I,8a;L ·gcasmFwdFn32393(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
P$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A	l0+8(FP),E
A E,r0+16(FP)
O

TEXT ·Fn32685(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25858952,(F);P$288,I;B E,(Z);A I,8a;L ·gcasmFwdFn32393(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
k$-128,I;B E,(Z);A I,8a;L ·gcasmFwdFn32393(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
P$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn32689(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	24(I),G;A$0,(E)(G*1);H	16(I),G;B$0,(E)(G*1);H	12(I),G;A$-1,(E)(G*1);H	10(I),G;AW	N,(E)(G*1);H	8(I),G;AW	F,(E)(G*1);A	I,F;A$2,(E)(F*1)
O

TEXT ·Fn32690(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	24(I),G;A$0,(E)(G*1);H	16(I),G;B$0,(E)(G*1);H	14(I),G;AW	N,(E)(G*1);H	12(I),G;AW	F,(E)(G*1);H	8(I),F;A$-1,(E)(F*1);A	I,F;A$3,(E)(F*1)
O

TEXT ·Fn32694(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	32(I),F;B$0,(E)(F*1);H	24(I),F;B$0,(E)(F*1);H	16(I),F;B$0,(E)(F*1);H	8(I),F;B$0,(E)(F*1);A	I,F;B$0,(E)(F*1);H	36(I),F;n$1,(E)(F*1)
O

TEXT ·Fn32772(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),S;A	96(E),Y;A	S,W;k	Y,S;K	S,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),S;H-32(W),Y;A	Y,80(E);A	I,Y;A(S)(Y*1),Y;P$80,Y;d	Y,S;C(S),S;B	64(E),Y;f	Y,S;w	a3;B	56(E),Y;s$4,S;B(Y)(S*1),W;B	8(Y)(S*1),G;B	Ty11(SB),S;f	W,S;T	a2
B	E,m+0(FP)
B(G),S;L	S
B	m+0(FP),S
K	40(S),$0;V	a1
O
a1:P$32,80(S)
O
a2:B	W,E;B	S,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn32785(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	80(I),G;P$84,I;K	F,$2000000000;A$2000000000,J;AO	F,J;M	J,J;A$0,F;AO	F,J;A	J,(E)(G*1);A(E)(I*1),F;K	F,J;AY	a0;A	J,(E)(I*1);a0:
O

TEXT ·Fn32786(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	84(I),G;P$80,I;K	F,$127;A$127,J;AO	F,J;M	J,J;A$0,F;AO	F,J;A	J,(E)(G*1);A(E)(I*1),F;K	F,J;y	a0;A	J,(E)(I*1);a0:
O

TEXT ·Fn32787(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	88(I),G;P$92,I;K	F,$2000000000;A$2000000000,J;AO	F,J;M	J,J;A$0,F;AO	F,J;A	J,(E)(G*1);A(E)(I*1),F;K	F,J;AY	a0;A	J,(E)(I*1);a0:
O

TEXT ·Fn32788(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	92(I),G;P$88,I;K	F,$127;A$127,J;AO	F,J;M	J,J;A$0,F;AO	F,J;A	J,(E)(G*1);A(E)(I*1),F;K	F,J;y	a0;A	J,(E)(I*1);a0:
O

TEXT ·Fn32789(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;A	N,G;A(E)(G*1),G;M	G,G;AT	a1;H	98(I),G;M	F,F;V	a0;A$3,J;U	a3;a0:A	G,F;AW$0,(E)(F*1);a1:
O
a2:P$2,G;P$2,F;AI	J;a3:A	F,N;z(E)(N*1),N;A	G,S;AW	N,(E)(S*1);M	N,N;V	a4;K	J,$1;AB	a2;a4:H	104(I),F;AW$0,(E)(F*1)
O

TEXT ·Fn3279(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;T	a2;H	16(I),E;A(G)(E*1),E;K	E,$16;V	a0;P$-16,E;U	a1;a0:A$27981276,E;a1:P$4,E;d	G,E;C(E),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O
a2:
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a3
O
a3:
O

TEXT ·Fn32794(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;B	32(E),N;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:H-32(S),J;A	J,80(E);M	I,I;V	a1;A	I,J;A(N)(J*1),J;P$4,J;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a3
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn32795(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H	4(I),W;R(G)(W*1),X;AQ(G)(W*1),g;Ad$0,X;AK	a0;AW$2,(G)(W*1);a0:
B	E,m+0(FP)
H	8(I),W;A(G)(W*1),G;An(g),W;A	W,X;AG$5,W;M	X,X;AO	G,W;A	F,J;Q	S,S;A	N,Y;A	S,F;A	W,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn35518(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a1
O
a1:
O

TEXT ·Fn32796(SB),$80-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;H	4(I),W;R(G)(W*1),X;AQ(G)(W*1),g;Ad$0,X;AK	a0;AW$2,(G)(W*1);a0:
B	E,m+0(FP)
H	8(I),W;A(G)(W*1),G;An(g),W;A	W,X;AG$5,W;M	X,X;AO	G,W;A	N,S;A	J,Y;A	W,N;A	F,J;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn35558(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a1
O
a1:
O

TEXT ·Fn32800(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	F,N;A(J)(N*1),N;P$16,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),I;f	S,I;T	a2
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn3281(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H-8(I),G;A	G,G;A(F)(G*1),F;M	F,F;V	a0;B	G,40a;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn32900(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;B	40a,G;A$0,(F)(G*1)
A	l0+8(FP),I
a0:P$-16,I;B E,(Z);A I,8a;L ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13600(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a1:
O

TEXT ·Fn32813(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	28(I),G;A$0,(F)(G*1);H	12(I),G;n$0,(F)(G*1);H	8(I),G;A$3,(F)(G*1);H	4(I),G;H	16(I),J;A	J,(F)(G*1);A	I,G;A$25862932,(F)(G*1);A	I,E
A E,r0+16(FP)
O

TEXT ·Fn32832(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;A$25863196,(F)(G*1);A	I,G;A$25863172,(F)(G*1);H	16(I),G;R(F)(G*1),G;M	G,G;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
H	8(I),G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
a0:B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O
a1:
O

TEXT ·Fn32833(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A$25863196,(F)(G*1);H-4(I),G;A	G,J;A$25863172,(F)(J*1);H	12(I),J;R(F)(J*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	G,36a;H	4(I),G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;A	36a,G;a0:A	G,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn32834(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A$25863196,(F)(G*1);H-4(I),G;A	G,J;A$25863172,(F)(J*1);H	12(I),J;R(F)(J*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	G,36a;H	4(I),G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	36a,G;a0:A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O
a1:
O

TEXT ·Fn32856(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;R(F)(G*1),G;K	G,$1;V	a0;A$1,F;U	a2;a0:H	68(I),G;A(F)(G*1),F;Ad$6,F;AK	a1;A$1,F;U	a2;a1:u$128,F;AG$7,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn32886(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	76(F),G;R(G)(E*1),G;Ad$0,G;AJ	a0;H	140(F),G;R(G)(E*1),G;Ad$0,G;AK	a1;a0:P$68,F;AR$256,(E)(F*1);a1:
O

TEXT ·Fn32890(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;P$68,F;A(E)(F*1),G;M$192,G;T	a0;P$4,I;R(E)(I*1),I;A	G,J;AG$5,G;u$1,G;K	I,G;V	a0;AR$256,J;A	J,(E)(F*1);a0:
O

TEXT ·Fn32949(SB),$48-12
D
B m+0(FP),E
B	32(E),F;B	·_consts+2376(SB),G;A(F)(G*1),I;M	I,I;V	a0
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn35414(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;B	·_consts+2376(SB),G;A$0,(F)(G*1);a0:d	·_consts+2384(SB),F;A$0,(F);A$1,E
A E,r0+8(FP)
O
a1:Q	E,E
A E,r0+8(FP)
O

TEXT ·Fn32954(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2392(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28248156,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32955(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28248156,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2400(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn32956(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2392(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28248156,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn32955(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28248156,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2408(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn32966(SB),$88-40
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),N
C l3+28(FP),J
C l4+32(FP),S
C l5+36(FP),Y
c	AL,(E);K	S,$64;y	a2
B	E,m+0(FP)
B	F,l1+16(FP)
A	N,l2+24(FP)
A	J,l3+28(FP)
A	S,l4+32(FP)
A	Y,l5+36(FP)
B E,(Z);A I,8a;B F,16a;L ·gcasmFwdFn32967(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a1
A	l4+32(FP),S
AA	S;A	E,I
B	l1+16(FP),F
A	l2+24(FP),N
A	l3+28(FP),J
A	l5+36(FP),Y
B	G,E;B E,(Z);A I,8a;B F,16a;A N,24a;A J,28a;A S,32a;A Y,36a;L ·gcasmFwdFn33079(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O
a2:B	32(E),E;A	Y,F;A$27,(E)(F*1)
O

TEXT ·Fn32969(SB),$88-40
D
B m+0(FP),E
C l0+8(FP),I
q l1+16(FP),X0
C l2+24(FP),F
C l3+28(FP),N
C l4+32(FP),J
C l5+36(FP),S
c	AL,(E);K	J,$64;y	a2
B	E,m+0(FP)
q	X0,l1+16(FP)
A	F,l2+24(FP)
A	N,l3+28(FP)
A	J,l4+32(FP)
A	S,l5+36(FP)
B E,(Z);A I,8a;q X0,16a;L ·gcasmFwdFn32970(SB);C 24a,E
B	m+0(FP),F
K	40(F),$0;T	a0;M	E,E;V	a1
A	l4+32(FP),J
AA	J;A	E,I
q	l1+16(FP),X0
A	l3+28(FP),N
A	l5+36(FP),S
B	F,E
A	l2+24(FP),F
B E,(Z);A I,8a;q X0,16a;A F,24a;A N,28a;A J,32a;A S,36a;L ·gcasmFwdFn33080(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O
a2:B	32(E),E;A	S,F;A$27,(E)(F*1)
O

TEXT ·Fn33090(SB),$96-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;A	S,Y;A(G)(Y*1),W;M	W,W;AT	a4;H	24(F),W;A(G)(W*1),W;f	W,$6;AK	a0;s$3,W;A	F,X;B	W,F;B$1099511693568,g;AZ	F,g;U	a1;a0:A	F,X;Q	g,g;a1:Ad$0,g;AJ	a2;A$1,(G)(Y*1);U	a4;a2:
B	E,m+0(FP)
H	8(X),Y;q(G)(Y*1),X0;A	X,F;B E,(Z);A I,8a;A F,12a;q X0,16a;A N,24a;A J,28a;A S,32a;L ·gcasmFwdFn33091(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;T	a3
A E,r0+32(FP)
O
a3:Q	E,E
A E,r0+32(FP)
O
a4:A	N,E
A E,r0+32(FP)
O

TEXT ·Fn33096(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$12,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J);Q$1,E
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn33160(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A$25875200,(F)(G*1);H	52(I),G;A(F)(G*1),F;M	F,F;V	a0;A	G,44a;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn34825(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;A	44a,G;A$0,(F)(G*1)
A	l0+8(FP),I
a0:P$16,I;B E,(Z);A I,8a;L ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1
A	l0+8(FP),E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn33170(SB),$40-12
D
B m+0(FP),E
B	32(E),F;B	·_consts+2416(SB),G;A(F)(G*1),I;M	I,I;V	a0
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn34825(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;B	·_consts+2416(SB),G;A$0,(F)(G*1);a0:d	·_consts+2424(SB),F;A$0,(F);A$1,E
A E,r0+8(FP)
O
a1:Q	E,E
A E,r0+8(FP)
O

TEXT ·Fn33176(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$20,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn33183(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	F,F;d	32(E),F;K(F),$0;AY	a0;Q	E,E;U	a3;a0:
B	E,m+0(FP)
A$152,I;B E,(Z);A I,8a;L ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a2;M	E,E;T	a1;Q	E,E;U	a3;a1:A	E,I;A$1114111,N;B	F,E;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn35403(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:
A E,r0+16(FP)
O

TEXT ·Fn33193(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	F,N;A(J)(N*1),N;P$20,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),I;f	S,I;T	a2
B	E,m+0(FP)
B(G),J;A	F,I;L	J
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn3323(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);Q	I,I;B E,(Z);A I,8a;L ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$28,G;A(F)(G*1),F;M	F,F;V	a2;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O
a2:A	80(E),I;A	I,40a;P$-16,I;A	I,44a;A	I,80(E);B E,(Z);A I,8a;L ·gcasmFwdFn37732(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;B	G,56a;A	44a,J;A	J,J;B(J)(G*1),J;B	J,48a;A	40a,J;H-8(J),N;B(N)(G*1),E;A	J,80(F);A$1000,I;B E,(Z);B I,8a;L Hp400(SB);B 16a,E
A	l1+12(FP),F
H	8(F),G;B	56a,J;A$5,(J)(G*1);A	F,F;B	48a,G;BA$1000,G,G;d	E,G;AV	X0,X0;Ar	G,X0;q	X0,(J)(F*1)
O

TEXT ·Fn33277(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25879640,(F);B E,(Z);A I,8a;L ·gcasmFwdFn33276(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
P$196,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
k$-128,I;B E,(Z);A I,8a;L ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn32061(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A E,r0+16(FP)
O

TEXT ·Fn33298(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	184(I),J;n	CL,(G)(J*1);M	F,F;T	a2;H	164(I),F;A(G)(F*1),I;M	I,I;V	a2
B	E,m+0(FP)
A	F,44a;B E,(Z);A I,8a;L ·gcasmFwdFn33366(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E;A	44a,F;A$0,(E)(F*1);a2:
O

TEXT ·Fn33330(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;H	72(I),G;A(G)(F*1),G;M	G,G;V	a0;P$4,G;A(G)(F*1),G;U	a1;a0:Q	G,G;a1:P$76,I;A(I)(F*1),I;M	I,I;V	a2;P$4,I;A(I)(F*1),F;P	F,G;a2:A	G,E
A E,r0+16(FP)
O

TEXT ·Fn33352(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	J,G;d	32(E),G;K(G),$0;AT	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+16(FP)
P$96,I;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn35515(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
P$160,I
A	l2+16(FP),F
Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn35515(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn33353(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	92(I),N;A(N)(J*1),I;A	I,N;A(N)(J*1),N;P$136,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn3341(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;H-16(J),S;A	S,80(E);A	S,Y;B$4294967384,W;B	W,(G)(Y*1);P$-8,J;B	W,(G)(J*1);A	F,N;A	I,F;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3326(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn33413(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,44a;H-16(F),G;H-4(F),J;d	32(E),J;A	G,80(E);A$0,(J);P$24,I;P$-4,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn33958(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	44a,F;A	F,80(G)
A E,r0+16(FP)
O

TEXT ·Fn33416(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,44a;H-16(F),G;H-4(F),J;d	32(E),J;A	G,80(E);A$0,(J);P$24,I;P$-4,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn33838(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	44a,F;A	F,80(G)
A E,r0+16(FP)
O

TEXT ·Fn3342(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;H-16(J),S;A	S,80(E);A	S,Y;B$4294967380,W;B	W,(G)(Y*1);P$-8,J;B	W,(G)(J*1);A	F,N;A	I,F;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3326(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn3345(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;H-16(J),S;A	S,80(E);A	S,Y;B$4294967368,W;B	W,(G)(Y*1);P$-8,J;B	W,(G)(J*1);A	F,N;A	I,F;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3346(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn3347(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;H-16(J),S;A	S,80(E);A	S,Y;B$4294967376,W;B	W,(G)(Y*1);P$-8,J;B	W,(G)(J*1);A	F,N;A	I,F;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3346(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn3349(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;H-16(J),S;A	S,80(E);A	S,Y;B$4294967360,W;B	W,(G)(Y*1);P$-8,J;B	W,(G)(J*1);A	F,N;A	I,F;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3346(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn3351(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;H-16(J),S;A	S,80(E);A	S,Y;B$4294967352,W;B	W,(G)(Y*1);P$-8,J;B	W,(G)(J*1);A	F,N;A	I,F;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3346(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn33535(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,J;A(G)(J*1),N;M	N,N;AY	a0;A$5,E;U	ah;a0:A	I,N;R(N)(G*1),N;H-48(N),S;H	1(I),Y;K	S,$54;AT	a5;K	S,$1;AT	a2;K	N,$48;T	a1;A	Y,F;R(G)(F*1),F;M	F,F;T	ae;A$6,E;U	ag;a1:K	N,$49;T	ae;A	Y,F;R(G)(F*1),F;M	F,F;T	ae;A$7,E;U	ag;a2:K	N,$61;T	a4;A	Y,F;R(G)(F*1),F;K	F,$48;T	a3;H	2(I),F;R(G)(F*1),F;M	F,F;T	ae;A$6,E;U	ag;a3:K	F,$49;T	ae;H	2(I),F;R(G)(F*1),F;M	F,F;T	ae;A$7,E;U	ag;a4:K	N,$102;T	ae;A	Y,F;R(G)(F*1),F;K	F,$101;T	ae;H	2(I),F;R(G)(F*1),F;K	F,$119;T	ae;H	3(I),F;R(G)(F*1),F;M	F,F;T	ae;A$3,E;U	ag;a5:
B	E,m+0(FP)
B	J,48a;K	S,$63;AT	ac;K	N,$109;V	aa;K	N,$111;T	ae
A	I,l0+8(FP)
A	Y,44a;A	Y,I;A$8666875,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),G;M	E,E;T	a6;B	48a,J;A$5,E;U	ag;a6:A	44a,F;A	F,F;R(G)(F*1),F;K	F,$110;V	a7;B	48a,J;U	ae;a7:
A	l0+8(FP),F
H	2(F),I;R(I)(G*1),I;K	I,$101;V	a8;B	48a,J;U	ae;a8:P$3,F;R(F)(G*1),F;M	F,F;V	a9;B	48a,J;U	ae;a9:B	48a,J;A$1,E;U	ag;aa:A	Y,I;A$8406301,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),G;M	E,E;V	ab;B	48a,J;U	ae;ab:B	48a,J;A$4,E;U	ag;ac:K	N,$116;T	ad;A	Y,F;R(G)(F*1),F;K	F,$119;T	ae;H	2(I),F;R(G)(F*1),F;K	F,$111;T	ae;H	3(I),F;R(G)(F*1),F;M	F,F;T	ae;A$2,E;U	ag;ad:K	N,$122;T	ae;A	Y,I;A$8698945,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),G;M	E,E;V	af;B	48a,J;ae:A$-1,E;U	ag;af:B	48a,J;Q	E,E;ag:M	E,E;y	ah;A$1,(G)(J*1);A$5,E;ah:
A E,r0+16(FP)
O

TEXT ·Fn33536(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(G)(F*1),G;M	G,G;AY	a0;A$5,E;U	a1;a0:
B	E,m+0(FP)
B	F,40a;B E,(Z);A I,8a;L ·gcasmFwdFn33534(SB);C 16a,E;M	E,E;y	a1
B	m+0(FP),F
B	32(F),F;B	40a,G;A$1,(F)(G*1);A$5,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn33558(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2432(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28248492,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn33559(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28248492,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:AV	X0,X0
q X0,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2440(SB),F;q(F),X0
q X0,r0+16(FP)
O

TEXT ·Fn33560(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2432(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28248492,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn33559(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28248492,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:B	32(F),F;a3:d	·_consts+2448(SB),F;A(F),E
A E,r0+16(FP)
O

TEXT ·Fn33646(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25886168,(F);A$28249012,I;B E,(Z);A I,8a;L ·gcasmFwdFn35368(SB)
B	m+0(FP),E
K	40(E),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(E),F
A	l0+8(FP),G
P$4,G;A(G)(F*1),G;P$4,G;AI(F)(G*1);B	·_consts+2456(SB),G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn37808(SB)
A	l0+8(FP),E
A E,r0+16(FP)
O

TEXT ·Fn33650(SB),$40-12
D
B m+0(FP),E
B	32(E),F;B	·_consts+2464(SB),G;A(F)(G*1),I;M	I,I;V	a0
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn35245(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;B	·_consts+2464(SB),G;A$0,(F)(G*1);a0:d	·_consts+2472(SB),F;n$0,(F);A$1,E
A E,r0+8(FP)
O
a1:Q	E,E
A E,r0+8(FP)
O

TEXT ·Fn33655(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$8,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J);Q$1,E
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn33657(SB),$40-12
D
B m+0(FP),E
B	32(E),F;B	·_consts+2480(SB),G;A(F)(G*1),I;M	I,I;V	a0
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn35245(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;B	·_consts+2480(SB),G;A$0,(F)(G*1);a0:d	·_consts+2488(SB),F;n$0,(F);A$1,E
A E,r0+8(FP)
O
a1:Q	E,E
A E,r0+8(FP)
O

TEXT ·Fn33660(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,I;V	a3
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,I;A$25886384,F;A$25886424,N;Q	J,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn15043(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a2;M	E,E;V	a0;B	32(G),F
A	l0+8(FP),G
P$4,G;A(F)(G*1),G;H	4(E),I;A(F)(I*1),F;K	F,G;AU	CL;R	CL,F;U	a1;a0:Q	F,F;a1:A	F,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O
a3:A$1,E
A E,r0+16(FP)
O

TEXT ·Fn33684(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	8(I),J;B$0,(G)(J*1);H	4(I),J;n$1,(G)(J*1);H	16(I),J;B$0,(G)(J*1);H	28(I),J;A	F,(G)(J*1);H	24(I),F;n$1,(G)(F*1);A	I,F;A$25886556,(G)(F*1);A	I,E
A E,r0+16(FP)
O

TEXT ·Fn33702(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);K	I,$25886724;V	a1;M	I,I;V	a1
B	E,m+0(FP)
B	32(E),F;H	29(I),G;R(F)(G*1),G;M	G,G;V	a0
A	I,l0+8(FP)
A	I,G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),I
a0:B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;a1:
O
a2:
O

TEXT ·Fn33747(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$16,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J);Q$1,E
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn33751(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;A	I,J;B	J,40a;A$25887556,(G)(J*1);P$4,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:B	32(G),F
A	l0+8(FP),E
H	72(E),G
A	l3+20(FP),I
A	I,(F)(G*1);H	68(E),G
A	l2+16(FP),I
A	I,(F)(G*1);B	40a,G;A$25887608,(F)(G*1)
A E,r0+24(FP)
O

TEXT ·Fn33793(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);Q	I,I;B E,(Z);A I,8a;L ·gcasmFwdFn35368(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;B	·_consts+2496(SB),G;A$21916,(F)(G*1)
A	l0+8(FP),G
K	G,$38;AB	a0;B	·_consts+2504(SB),J;H(J)(G*4),G;A	G,G
A	l1+12(FP),J
A	J,(F)(G*1);a0:B	·_consts+2512(SB),G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn37808(SB)
O
a1:
O

TEXT ·Fn33796(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;T	a0;Q	E,E;U	a2;a0:B	32(E),J;A	F,N;A(J)(N*1),N;M	N,N;AY	a1;Q	E,E;U	a2;a1:A	I,N;A(J)(N*1),N;P$120,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a5;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a4
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;T	a3;a2:
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O
a4:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a5:L	Tbnd(SB);l	E,E

TEXT ·Fn33798(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;T	a0;A$-1,E;U	a2;a0:B	32(E),J;A	N,S;A(J)(S*1),S;M	S,S;AY	a1;A$-1,E;U	a2;a1:A	I,S;A(J)(S*1),S;P$96,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a5;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty10(SB),J;f	Y,J;T	a4
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;T	a3;a2:
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O
a4:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a5:L	Tbnd(SB);l	E,E

TEXT ·Fn33816(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$48,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn33821(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;T	a1;B	32(E),F;A	N,G;A(F)(G*1),I;M	I,I;AY	a0;Q	E,E;U	a2;a0:A$1,(F)(G*1);Q	E,E
A E,r0+24(FP)
O
a1:
B	E,m+0(FP)
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn32066(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a3;a2:
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn33824(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	376(I),N;A(J)(N*1),I;H	24(I),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;A$1,F;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn33829(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	F,F;AY	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),G;U	a1;a0:B	32(F),J;H-1(G),N;B	F,E
A	l0+8(FP),I
B	J,G;A	N,F;a1:A	F,44a;H	376(I),F;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn35276(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;M	E,E;Am	a2;A	44a,G;K	G,$1;AT	a0;a2:
O
a3:
O

TEXT ·Fn33830(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	F,F;AY	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),G;U	a1;a0:B	32(F),J;H-1(G),N;B	F,E
A	l0+8(FP),I
B	J,G;A	N,F;a1:A	F,44a;H	376(I),F;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn35277(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;M	E,E;Am	a2;A	44a,G;K	G,$1;AT	a0;a2:
O
a3:
O

TEXT ·Fn33840(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	F,F;AY	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+16(FP)
U	a1;a0:H-1(J),F;B	G,E
A	l0+8(FP),I
A	l2+16(FP),N
a1:A	F,44a;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn33838(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;Am	a2;A	44a,J;K	J,$1;AT	a0;a2:
O
a3:
O

TEXT ·Fn33841(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	F,F;AY	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+16(FP)
U	a1;a0:H-1(J),F;B	G,E
A	l0+8(FP),I
A	l2+16(FP),N
a1:A	F,44a;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn33839(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;Am	a2;A	44a,J;K	J,$1;AT	a0;a2:
O
a3:
O

TEXT ·Fn33897(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	24(I),G;H	20(I),J;H	16(I),N;H	12(I),S;H	8(I),Y;A	I,W;A(F)(W*1),W;P$4,I;AR(F)(I*1),W;AR(F)(Y*1),W;AR(F)(S*1),W;AR(F)(N*1),W;AR(F)(J*1),W;AR(F)(G*1),W;M	W,W;AU	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn33916(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),J;M	J,J;AT	a2;M	I,I;V	a0;H	4(I),J;A(J)(G*1),J;K	J,$657779934;V	a3;A$3,E;U	a1;a0:A$1,E;a1:A	E,(G)(F*1);a2:Q	I,I;a3:A	I,E
A E,r0+16(FP)
O

TEXT ·Fn33919(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(J)(G*1),J;P$-4,J;A	J,J;A(J)(G*1),J;P$4,J;A(G)(J*1),J;A	F,N;A(N)(G*1),N;P$-4,N;A	N,N;A(N)(G*1),N;P$4,N;A(G)(N*1),N;K	N,J;T	a5;H	16(I),J;A(J)(G*1),J;H	16(F),N;A(N)(G*1),N;K	N,J;T	a4;H	360(I),N;A(G)(N*1),N;H	360(F),S;A(G)(S*1),S;K	S,N;T	a3;H	368(I),N;A(G)(N*1),N;H	368(F),S;A(G)(S*1),S;K	S,N;T	a2;H	372(I),N;R(N)(G*1),N;H	372(F),S;R(S)(G*1),S;K	S,N;T	a1;M	J,J;AY	a0;H	24(F),N;H	24(I),S;A(N)(G*1),N;A(S)(G*1),S;AI	J;U	aa;a0:A$1,E;U	a6;a1:Q	E,E;U	a6;a2:Q	E,E;U	a6;a3:Q	E,E;U	a6;a4:Q	E,E;U	a6;a5:Q	E,E;a6:M	E,E;V	a7;H	380(I),J;A(J)(G*1),J;P$376,I;H	380(F),N;A(N)(G*1),N;P$376,F;k(G)(I*1),J;k(G)(F*1),N;K	N,J;AU	CL;R	CL,F;U	a8;a7:Q	F,F;a8:A	F,E
A E,r0+16(FP)
O
a9:P$8,S;P$8,N;AI	J;aa:A	S,Y;B(Y)(G*1),Y;A	N,W;B(W)(G*1),W;f	W,Y;AU	R9B;R	R9B,Y;T	ab;M	J,J;T	a9;A	Y,E;U	a6;ab:A	Y,E;U	a6

TEXT ·Fn3392(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;d	·_consts+360(SB),G;A(G),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn3393(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;K	E,$-1;T	a2;B	G,E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E
A	l1+12(FP),F
P$8,F;A$1,(E)(F*1);a2:
O

TEXT ·Fn33924(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	384(I),G;A(G)(F*1),J;M	J,J;T	a0;P$380,I;A(I)(F*1),N;P$-2,N;A	N,(F)(G*1);A	N,(F)(I*1);M	J,J;a0:AU	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn33936(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	384(I),G;A(G)(F*1),J;M	J,J;T	a0;H	380(I),N;A(N)(F*1),S;P$-2,S;P$400,I;A	S,(F)(I*1);A	S,(F)(N*1);A	S,(F)(G*1);M	J,J;a0:AU	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn33939(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	F,F;AY	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+16(FP)
U	a1;a0:H-1(J),F;B	G,E
A	l0+8(FP),I
A	l2+16(FP),N
a1:A	F,44a;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn33937(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;Am	a2;A	44a,J;K	J,$1;AT	a0;a2:
O
a3:
O

TEXT ·Fn33940(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	F,F;AY	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+16(FP)
U	a1;a0:H-1(J),F;B	G,E
A	l0+8(FP),I
A	l2+16(FP),N
a1:A	F,44a;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn33938(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;Am	a2;A	44a,J;K	J,$1;AT	a0;a2:
O
a3:
O

TEXT ·Fn33944(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	384(I),G;A(F)(G*1),J;M	J,J;y	a0;P$380,I;A(F)(I*1),N;AI	N;A	N,(F)(G*1);A	N,(F)(I*1);M	J,J;a0:SETLT	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn33960(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	F,F;AY	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+16(FP)
U	a1;a0:H-1(J),F;B	G,E
A	l0+8(FP),I
A	l2+16(FP),N
a1:A	F,44a;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn33958(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;Am	a2;A	44a,J;K	J,$1;AT	a0;a2:
O
a3:
O

TEXT ·Fn33961(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
M	F,F;AY	a2
B	E,m+0(FP)
A	I,l0+8(FP)
A	N,l2+16(FP)
U	a1;a0:H-1(J),F;B	G,E
A	l0+8(FP),I
A	l2+16(FP),N
a1:A	F,44a;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn33959(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;M	E,E;Am	a2;A	44a,J;K	J,$1;AT	a0;a2:
O
a3:
O

TEXT ·Fn33968(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
M	I,I;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
P$132,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
P$68,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
P$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn34002(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A$25890396,(F)(G*1);H-4(I),G;A	G,44a;A	G,G;A$25890348,(F)(G*1);P$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A	44a,I;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn34013(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A$25890616,(F)(G*1);H	4(I),G;A$25890584,(F)(G*1);A	I,G;A$25890520,(F)(G*1);P$12,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A	l0+8(FP),E
A E,r0+16(FP)
O

TEXT ·Fn34014(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;A$25890616,(F)(G*1);A	I,G;A$25890584,(F)(G*1);H-4(I),G;A	G,44a;A	G,G;A$25890520,(F)(G*1);P$8,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	44a,E
A E,r0+16(FP)
O

TEXT ·Fn34016(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A$25890616,(F)(G*1);H	4(I),G;A$25890584,(F)(G*1);A	I,G;A$25890520,(F)(G*1);P$12,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn34076(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A$25891384,(F)(G*1);H	80(I),G;R(F)(G*1),G;M	G,G;V	a0;H	76(I),G;A(F)(G*1),F;M	F,F;V	a0
A	I,l0+8(FP)
A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn33994(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
a0:B E,(Z);A I,8a;L ·gcasmFwdFn34167(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:
A E,r0+16(FP)
O

TEXT ·Fn34083(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),J;H	132(I),N;A(N)(J*1),N;M	N,N;V	a0;A	N,S;A(S)(J*1),S;P$4,S;d	S,J;C(J),J;B	64(E),S;f	S,J;w	a4;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty4(SB),J;f	Y,J;T	a3;B(G),F;A	N,I;Ac$-24;L	F;Ac$24
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
a0:P$68,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
P$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:
A	l0+8(FP),E
A E,r0+16(FP)
O
a3:B	Y,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn3413(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;d	·_consts+368(SB),G;A(G),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn3414(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;K	E,$-1;T	a2;B	G,E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E
A	l1+12(FP),F
P$8,F;A$1,(E)(F*1);a2:
O

TEXT ·Fn34159(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$80,I;B E,(Z);A I,8a;L ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;M	E,E;V	a2;A	E,44a;A	E,I;B	F,E
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn34168(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:B	32(G),F;A	E,G;A$25894088,(F)(G*1)
A	l0+8(FP),G
P$76,G;A(F)(G*1),G;H	76(E),I;A	G,(F)(I*1);A	44a,E;a2:
A E,r0+16(FP)
O

TEXT ·Fn34163(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A$25894216,(F)(G*1);H	76(I),G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn35245(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
P$80,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn34167(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn34174(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),G;A	80(E),Y;A	Y,64a;H-64(Y),W;A	W,80(E);H-60(Y),X;AW$2,(G)(X*1);A	W,g;A$26254004,(G)(g*1);K	J,$65535;AB	a0;A$6,g;A$34,j;U	a1;a0:K	J,$1114111;AB	a2;A	J,g;AG$10,g;P$-10304,g;H-58(Y),j;AW	g,(G)(j*1);u$1023,J;AR$-9216,J;A$8,g;A$66,j;a1:H(g)(Y*1),g;H-64(g),g;A	g,g;AW	J,(G)(g*1);AW	j,(G)(X*1);a2:
B	E,m+0(FP)
A	W,68a;A	W,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn34173(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;A	68a,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a4;a3:
O
a4:A	64a,E;A	E,80(F)
O

TEXT ·Fn34188(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	J,52a;H-16(J),G;H-4(J),S;d	32(E),S;A	G,80(E);A$0,(S);P$-4,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn33971(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn34201(SB),$48-12
D
B m+0(FP),E
B	32(E),F;B	·_consts+2520(SB),G;A(F)(G*1),G;K	G,$2;V	a3
B	E,m+0(FP)
A$28249700,I;B E,(Z);A I,8a;L ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;B	32(F),F;U	a3;a0:B	F,E;B E,(Z);L ·gcasmFwdFn34202(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$28249700,I;B E,(Z);A I,8a;L ·Fn35371(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+8(FP)
O
a2:B	32(F),F;a3:d	·_consts+2528(SB),F;A(F),E
A E,r0+8(FP)
O

TEXT ·Fn34215(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25894868,(F);P$76,I;B E,(Z);A I,8a;L ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
P$40,I;B E,(Z);A I,8a;L ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
P$4,I;B E,(Z);A I,8a;L ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A	l0+8(FP),E
A E,r0+16(FP)
O

TEXT ·Fn34217(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;A	J,I;A(G)(I*1),J;M	J,J;AT	a2;M	N,N;AT	a0;A$15,(G)(I*1);U	a1;a0:A	F,F;A$0,(G)(F*1);a1:A$1,E;U	a3;a2:Q	E,E;a3:
A E,r0+24(FP)
O

TEXT ·Fn34224(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;A	80(E),J;A	J,60a;H-16(J),S;A	S,80(E);H-4(J),S;A$0,(G)(S*1);H	4(I),S;A(G)(S*1),I;P$-4,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn34270(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	60a,E;A	E,80(G)
O

TEXT ·Fn34226(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H	12(I),J;B$0,(G)(J*1);H	4(I),J;A	F,(G)(J*1);H	20(I),F;n$0,(G)(F*1);A	I,F;A$25895356,(G)(F*1);H	8(I),F;M	N,N;A$0,J;AH	N,J;A	J,(G)(F*1);A	I,E
A E,r0+24(FP)
O

TEXT ·Fn34241(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H	8(I),J;A(G)(J*1),J;P$12,I;A(I)(G*1),I;H(I)(F*8),F;A	F,F;A(F)(G*1),F;A	F,I;AM$31,F;Q	F,I;k	F,I;P(G)(J*1),I;H(N)(I*1),F;H	1(F),F;A	F,F;R(G)(F*1),E
A E,r0+24(FP)
O

TEXT ·Fn34247(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,I;V	a7;B	32(E),G;A	I,J;A(J)(G*1),J;P$-4,J;A	J,J;A(J)(G*1),J;P$4,J;A(G)(J*1),J;A	F,N;A(N)(G*1),N;P$-4,N;A	N,N;A(N)(G*1),N;P$4,N;A(G)(N*1),N;K	N,J;V	a0;Q	J,J;U	a5;a0:H	4(I),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;K	N,J;V	a1;Q	J,J;U	a5;a1:H	12(I),J;R(J)(G*1),J;H	12(F),N;R(N)(G*1),N;K	N,J;V	a2;Q	J,J;U	a5;a2:M	J,J;V	a3;H	16(I),J;A(J)(G*1),J;H	16(F),N;A(N)(G*1),N;K	N,J;V	a3;Q	J,J;U	a5;a3:H	20(I),J;A(G)(J*1),J;H	20(F),N;A(G)(N*1),N;K	N,J;V	a4;Q	J,J;U	a5;a4:H	24(I),J;A(G)(J*1),J;H	24(F),N;A(G)(N*1),N;K	N,J;AU	SIB;R	SIB,J;a5:M	J,J;V	a6;H	28(I),J;P$28,F;P$20,I;A(G)(I*1),I;A(J)(G*1),J;A(F)(G*1),F;M	I,I;T	aa;Q	E,E;U	a8;a6:Q	E,E
A E,r0+16(FP)
O
a7:A$1,E
A E,r0+16(FP)
O
a8:M	E,E;AU	CL;R	CL,E
A E,r0+16(FP)
O
a9:AI	I;AA	J;AA	F;aa:A	J,N;R(N)(G*1),N;A	F,S;R(S)(G*1),S;K	S,N;T	ab;K	I,$1;T	a9;Q	E,E;U	a8;ab:k	S,N;A	N,E;U	a8

TEXT ·Fn34272(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	52(I),J;A(G)(J*1),N;M	F,F;A$0,S;AH	F,S;K	N,S;AY	a0;A	S,(G)(J*1);A	I,F;A(G)(F*1),F;P	S,F;A	F,F;n$0,(G)(F*1);a0:A	I,E
A E,r0+16(FP)
O

TEXT ·Fn34289(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	E,52a;H	1(E),I;A	I,60a
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;V	a0;A	52a,G;K	G,$-1;V	a0;A	E,56a;A	E,I;A	60a,N;B	F,E
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	56a,E;a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn34306(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	116(I),N;A(N)(J*1),I;A	I,N;A(N)(J*1),N;P$40,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn3431(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	112(I),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34312(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	116(I),N;A(N)(J*1),I;A	I,N;A(N)(J*1),N;P$44,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34320(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	116(I),N;A(N)(J*1),I;A	I,N;A(N)(J*1),N;P$20,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34325(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	116(I),N;A(N)(J*1),I;A	I,N;A(N)(J*1),N;P$56,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34359(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	J,G;d	32(E),G;K(G),$0;AT	a1;M	N,N;V	a0;K	N,$1;V	a2;A$1,(G);U	a1;a0:A	F,E
A E,r0+24(FP)
O
a1:
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn34415(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a3;A	E,I;a2:A	I,E
A E,r0+24(FP)
O
a3:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn34395(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;R(F)(G*1),G;K	G,$2;T	a1;H	24(I),G;A(G)(F*1),G;M	G,G;V	a1
B	E,m+0(FP)
A	G,36a;P$8,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F;A	36a,G;P$4,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	36a,I;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn34423(SB),$8-20
D
B m+0(FP),E
C l0+8(FP),I
H	4(I),F;d	32(E),F;R(F),F;M	F,F;V	a2;K	F,$1;V	a1;K	F,$2;V	a0;L Hp35(SB);U	a4;a0:H	23(I),E
A E,r0+16(FP)
O
a1:H	14(I),F;U	a3;a2:A$9844351,F;a3:A	F,E
A E,r0+16(FP)
O
a4:U	a4

TEXT ·Fn34424(SB),$8-20
D
B m+0(FP),E
C l0+8(FP),I
H	4(I),F;d	32(E),F;R(F),F;M	F,F;V	a2;K	F,$1;V	a1;K	F,$2;V	a0;L Hp35(SB);U	a4;a0:H	5(I),E
A E,r0+16(FP)
O
a1:H	5(I),F;U	a3;a2:A$9844351,F;a3:A	F,E
A E,r0+16(FP)
O
a4:U	a4

TEXT ·Fn34425(SB),$8-20
D
B m+0(FP),E
C l0+8(FP),I
H	4(I),F;d	32(E),F;R(F),F;M	F,F;V	a2;K	F,$1;V	a1;K	F,$2;V	a0;L Hp35(SB);U	a4;a0:H	17(I),E
A E,r0+16(FP)
O
a1:H	9(I),F;U	a3;a2:A$9844351,F;a3:A	F,E
A E,r0+16(FP)
O
a4:U	a4

TEXT ·Fn34475(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	92(I),F;A$0,(E)(F*1);H	80(I),F;A$0,(E)(F*1);H	95(I),F;A$0,(E)(F*1);H	12(I),F;z(E)(F*1),G;A	G,I;u$30,G;M$1,I;A$2,I;v	I,G;AW	G,(E)(F*1)
O

TEXT ·Fn3451(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;H-16(J),S;A	S,80(E);A	S,Y;B$4294967356,W;B	W,(G)(Y*1);P$-8,J;B	W,(G)(J*1);A	F,N;A	I,F;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3449(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn3452(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,52a;H-16(J),S;A	S,80(E);A	S,Y;B$4294967360,W;B	W,(G)(Y*1);P$-8,J;B	W,(G)(J*1);A	F,N;A	I,F;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3449(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn34538(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	J,G;d	32(E),G;K(G),$0;AT	a2;K	N,F;T	a0;A$1,(G);U	a2;a0:
B	E,m+0(FP)
A	N,l2+16(FP)
A	N,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn35527(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A	l2+16(FP),E
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O
a2:A	N,E
A E,r0+24(FP)
O

TEXT ·Fn3456(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);Q	I,I;B E,(Z);A I,8a;L ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
H	28(G),I;A(F)(I*1),I;M	I,I;V	a2;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O
a2:H	16(G),E;A(F)(E*1),E;P$-36,E;A	E,E;d	F,E;C(E),E
A	l1+12(FP),G
H	8(G),I;A$4,(F)(I*1);A	G,G;B	E,(F)(G*1)
O

TEXT ·Fn34640(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A$25985324,(F)(G*1);H	4(I),G;A(F)(G*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,44a;A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn35414(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;A	44a,G
A	l0+8(FP),I
a0:A$0,(F)(G*1);A	I,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn34641(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A$25985324,(F)(G*1);H	4(I),G;A(F)(G*1),J;M	J,J;V	a0
A	I,l0+8(FP)
A	G,44a;A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn35414(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;A	44a,G
A	l0+8(FP),I
a0:A$0,(F)(G*1);B E,(Z);A I,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a1:
O

TEXT ·Fn34744(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$16,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34767(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	F,F;T	a0;Q	E,E;U	a5;a0:B	32(E),G;A	N,J;A(G)(J*1),G;M	G,G;AY	a1;Q	E,E;U	a5;a1:
B	E,m+0(FP)
A	F,l1+12(FP)
A$68,I;B E,(Z);A I,8a;L ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a3;M	E,E;T	a2;Q	E,E;U	a5;a2:A	E,44a;A	E,I;B	F,E
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn34740(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a4;a3:Q	E,E
A E,r0+24(FP)
O
a4:A	44a,E;a5:
A E,r0+24(FP)
O

TEXT ·Fn3477(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),J;H	112(I),N;A(N)(J*1),I;H	40(I),N;A(J)(N*1),N;H	28(I),S;A(J)(S*1),S;K	S,N;y	a1;H	52(I),N;A(N)(J*1),N;P$40,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty13(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A E,r0+16(FP)
O
a1:H	32(I),F;A	N,E;d(J)(F*1),E
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn34770(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	F,N;A(J)(N*1),N;P$12,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty3(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;A	I,N;A	F,I;A	N,F;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34772(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A$25987840,(F);P$200,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
P$136,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
P$72,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn34741(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A E,r0+16(FP)
O

TEXT ·Fn34806(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	F,F;A(F)(G*1),J;M	J,J;AT	a1;H	108(I),J;A(J)(G*1),J;P$72,J;A(J)(G*1),J;H	112(I),N;A(N)(G*1),N;K	N,J;T	a0;H	120(I),F;A(F)(G*1),F;U	a2;a0:A$25,(G)(F*1);Q	E,E
A E,r0+16(FP)
O
a1:Q	F,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn34881(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;H	4(I),S;d	J,S;C(S),S;B	64(E),Y;A(J)(N*1),I;f	Y,S;w	a3;B	56(E),J;s$4,S;B(J)(S*1),N;B	8(J)(S*1),G;B	Ty3(SB),J;f	N,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J);A$1,E
A E,r0+24(FP)
O
a2:B	N,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34897(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$52,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34900(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$60,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34901(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$68,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn34956(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,I;V	a7;B	32(E),G;A	I,J;A(J)(G*1),J;P$-4,J;A	J,J;A(J)(G*1),J;P$4,J;A(G)(J*1),J;A	F,N;A(N)(G*1),N;P$-4,N;A	N,N;A(N)(G*1),N;P$4,N;A(G)(N*1),N;K	N,J;V	a0;Q	J,J;U	a5;a0:H	4(I),J;A(J)(G*1),J;H	4(F),N;A(N)(G*1),N;K	N,J;V	a1;Q	J,J;U	a5;a1:H	12(I),J;R(J)(G*1),J;H	12(F),N;R(N)(G*1),N;K	N,J;V	a2;Q	J,J;U	a5;a2:M	J,J;V	a3;H	16(I),J;A(J)(G*1),J;H	16(F),N;A(N)(G*1),N;K	N,J;V	a3;Q	J,J;U	a5;a3:H	20(I),J;A(G)(J*1),J;H	20(F),N;A(G)(N*1),N;K	N,J;V	a4;Q	J,J;U	a5;a4:H	24(I),J;A(G)(J*1),J;H	24(F),N;A(G)(N*1),N;K	N,J;AU	SIB;R	SIB,J;a5:M	J,J;V	a6;H	28(I),J;P$28,F;P$20,I;A(G)(I*1),I;A(J)(G*1),J;A(F)(G*1),F;M	I,I;AY	a8;A	J,E;U	ab;a6:Q	E,E
A E,r0+16(FP)
O
a7:A$1,E
A E,r0+16(FP)
O
a8:Q	E,E;a9:M	E,E;AU	CL;R	CL,E
A E,r0+16(FP)
O
aa:P$2,F;ab:A	J,N;z(N)(G*1),N;A	F,S;z(S)(G*1),S;k	S,N;M	N,N;T	ac;P$2,J;H(E)(I*2),N;K	N,J;AB	aa;U	a8;ac:A	N,E;U	a9

TEXT ·Fn34977(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	12(I),G;A(F)(G*1),G;H	8(I),J;A	G,(F)(J*1);H	16(I),J;A(F)(J*1),J;K	J,G;AY	a0;P$20,I;P	G,G;P(F)(I*1),G;A	G,G;z(F)(G*1),F;U	a1;a0:A$65535,F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn34997(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),E;H	8(I),G;B$0,(E)(G*1);A	F,F;A(E)(F*1),F;H	20(I),G;A	F,(E)(G*1);H	16(I),G;P$4,I;M	N,N;A$0,J;AH	N,J;M	F,F;A$0,F;v	J,F;A	F,(E)(G*1);A	F,(E)(I*1)
O

TEXT ·Fn34998(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),J;A	J,56a;P$-64,J;A	J,80(E);H	20(I),S;A(S)(G*1),F;H	4(I),S;A(S)(G*1),N;A	J,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn35508(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,60a
A	l1+12(FP),I
A	E,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn35529(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A	60a,I;B E,(Z);A I,8a;L ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	56a,E;A	E,80(F)
O

TEXT ·Fn35032(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),F;H	17(I),G;R(F)(G*1),F;M	F,F;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A$28251048,I;B E,(Z);A I,8a;L ·gcasmFwdFn35368(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),G
P$4,G;AA(F)(G*1);B	·_consts+2536(SB),G;A(F)(G*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn37808(SB);a0:
O
a1:
O

TEXT ·Fn35038(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
B	32(E),E;A	S,G;A(E)(G*1),S;M	S,S;AT	a2;H	4(I),S;H	16(I),Y;H	20(I),W;A	Y,Y;A(S)(E*1),S;A(W)(E*1),W;A(Y)(E*1),X;K	I,$-24;V	a0;P$24,I;A	I,I;A(I)(E*1),g;M	g,g;T	a1;a0:M	N,N;AY	a4;K	X,W;AK	a4;U	af;a1:M	N,N;AY	a3;K	X,W;AJ	ac;U	a3;a2:
O
a3:A	g,(E)(I*1);a4:A	X,(E)(Y*1);M	N,N;AY	a2;M	S,S;V	a5;H	63(S),I;n	DIB,(E)(I*1);A	N,I;u$7,N;H	76(S),J;M	N,N;T	a7;A	I,N;U	a8;a5:A$15,(E)(G*1);U	a2;a6:AI	N;a7:A	F,S;R(E)(S*1),S;A	J,Y;n	R8B,(E)(Y*1);AA	J;AA	F;K	N,$1;T	a6;A	I,N;u$-8,N;A	N,S;A	I,N;A	S,I;a8:K	N,$8;AJ	a5;P$8,I;U	aa;a9:P$8,F;P$8,J;aa:A	F,N;R(E)(N*1),N;A	J,S;n	DIB,(E)(S*1);H	1(F),N;A	N,N;R(E)(N*1),N;H	1(J),S;A	S,S;n	DIB,(E)(S*1);H	2(F),N;A	N,N;R(E)(N*1),N;H	2(J),S;A	S,S;n	DIB,(E)(S*1);H	3(F),N;A	N,N;R(E)(N*1),N;H	3(J),S;A	S,S;n	DIB,(E)(S*1);H	4(F),N;A	N,N;R(E)(N*1),N;H	4(J),S;A	S,S;n	DIB,(E)(S*1);H	5(F),N;A	N,N;R(E)(N*1),N;H	5(J),S;A	S,S;n	DIB,(E)(S*1);H	6(F),N;A	N,N;R(E)(N*1),N;H	6(J),S;A	S,S;n	DIB,(E)(S*1);H	7(F),N;A	N,N;R(E)(N*1),N;H	7(J),S;A	S,S;n	DIB,(E)(S*1);P$-8,I;K	I,$8;AT	a9;U	a5;ab:A	j,N;ac:A	F,j;R(E)(j*1),j;A	X,r;n	R13B,(E)(r*1);A	g,j;A	J,(E)(j*1);H-1(N),j;P$4,g;AA	X;AA	F;K	N,$2;AJ	ad;K	W,X;AB	ab;A	j,N;U	a3;ad:A	j,N;U	a3;ae:A	J,X;A	I,N;af:A	F,I;R(E)(I*1),I;A	X,J;n	BL,(E)(J*1);H-1(N),I;H	1(X),J;AA	F;K	N,$2;AJ	ag;K	W,J;AB	ae;A	I,N;A	J,X;U	a4;ag:A	I,N;A	J,X;U	a4

TEXT ·Fn35134(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A(G)(F*1),J;M	J,J;V	a3
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,36a;A	J,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn35002(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$34,G;R(F)(G*1),G;M	G,G;T	a2;A	36a,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn34280(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),F;a2:A	36a,E;A$0,(F)(E*1);a3:
O

TEXT ·Fn35151(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	8(I),J;A(G)(J*1),N;P$12,I;A(G)(I*1),I;K	I,N;w	a0;H	1(N),F;A	F,(G)(J*1);A	N,F;R(G)(F*1),E
A E,r0+16(FP)
O
a0:A	F,F;A$8,(G)(F*1);A$65535,E
A E,r0+16(FP)
O

TEXT ·Fn35152(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);A	F,S;H	8(F),Y;d	J,Y;C(Y),Y;B	64(E),W;A(J)(S*1),I;f	W,Y;w	a3;B	56(E),J;s$4,Y;B(J)(Y*1),S;B	8(J)(Y*1),G;B	Ty9(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;Q	F,F;A$255,N;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn35156(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);A	F,S;H	8(F),Y;d	J,Y;C(Y),Y;B	64(E),W;A(J)(S*1),I;f	W,Y;w	a3;B	56(E),J;s$4,Y;B(J)(Y*1),S;B	8(J)(Y*1),G;B	Ty9(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;Q	F,F;A$127,N;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn35173(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	24(I),G;P$28,I;R(F)(I*1),I;A(G)(F*1),G;Ad$4,I;AK	a0;H	216(G),I;A(I)(F*1),I;M	I,I;T	a1;a0:P$12,G;A(G)(F*1),I;P$4,I;a1:A	I,E
A E,r0+16(FP)
O

TEXT ·Fn35294(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,J;A(J)(G*1),J;A	J,60a;H	4(I),S;A(S)(G*1),N;A	J,I;A$64,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37982(SB);C 24a,E;A	60a,G;A	E,J;k	G,E;M	J,J;A$-1,J;v	E,J;P	J,G;K	J,$-1;A$0,E;v	G,E
A E,r0+16(FP)
O

TEXT ·Fn35366(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty8(SB),I;f	S,I;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn35371(SB),$80-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;d	·_consts+2544(SB),F;A(F),I;A	I,44a;B E,(Z);A I,8a;L ·gcasmFwdFn35364(SB)
B	m+0(FP),E
K	40(E),$0;T	a9;B	32(E),G
A	l0+8(FP),J
A	J,J;A$2,(G)(J*1);A	44a,J;A	J,N;A(N)(G*1),N;A	N,S;u$128,N;M$15,S;T	a0;Q	F,F;Q	I,I;U	a5;a0:B	·_consts+2552(SB),Y;A(Y)(G*1),Y;K	Y,$28255056;V	a1;A	S,60a;A	N,52a;B E,(Z);L ·gcasmFwdFn37797(SB)
B	m+0(FP),E
B	32(E),G;A	44a,J;A	52a,N;A	60a,S;a1:B	·_consts+2560(SB),Y;H	4(J),W;A(G)(W*1),W;A(Y)(G*1),Y;A	W,X;u$1073741823,W;K	Y,W;T	a7;A	S,Y;u$3,S;K	S,$1;T	a2;H	20(J),S;A(G)(S*1),W;M	W,W;T	a6;a2:M	N,N;V	a3;B	·_consts+2576(SB),S;H	16(J),W;A	W,(G)(S*1);a3:H(X)(X*1),S;A	Y,W;AC$29,Y;u	Y,S;AM$31,S;H	12(J),Y;A(G)(Y*1),Y;H	16(J),X;A(G)(X*1),X;A	Y,g;A	X,(G)(g*1);u$2147483647,S;K	X,$28255128;T	a4;A	S,F;A$28255056,I;A	W,S;U	a5;a4:P$-4,X;A	X,X;A	Y,(G)(X*1);A	S,F;A$28255056,I;A	W,S;a5:P$4,J;A	J,J;A	F,(G)(J*1);M$15,S;V	a7;M	N,N;V	a7;H	80(I),J;A$0,(G)(J*1);U	a7;a6:H-1(W),J;A	J,(G)(S*1);a7:B	·_consts+2568(SB),J;A(J)(G*1),I;A	I,J;A(G)(J*1),J;M	J,J;T	a8;A	80(E),J;A	J,48a;H-16(J),N;A	N,80(E);H	32(I),N;A(N)(G*1),S;H-4(J),Y;A	Y,56a;H	32(I),W;M	S,S;A$1,X;v	S,X;A	X,(G)(N*1);A$0,(G)(Y*1);V	ad;A	I,40a;A	W,36a;A	W,N;B	N,64a;A(G)(N*1),S;K	S,$1;A$2,F;Aa	F,S;A	S,(G)(N*1);U	ac;a8:H	12(I),E;A(G)(E*1),E;M	E,E;V	aa;H	8(I),E;A	E,E;AA(G)(E*1);U	aa;a9:
O
aa:
O
ab:A$2,F;A	36a,W;ac:A	W,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37801(SB)
B	m+0(FP),E
B	32(E),G;B	64a,J;A(J)(G*1),N;M	N,N;A$2,F;v	N,F;A	F,(G)(J*1);T	ab;A	40a,I;A	48a,J;A	56a,Y;A	36a,W;ad:H	20(I),N;A(G)(N*1),S;M	S,S;V	ae;Q	F,F;A$-1,X;U	an;ae:Q	F,F;Q	X,X;af:M	F,F;V	ah;H	4(S),g;A(G)(g*1),j;M	j,j;V	ag;A	j,j;A$0,(G)(j*1);ag:A$0,(G)(g*1);U	ai;ah:H	4(I),g;A$0,(G)(g*1);ai:A	S,(G)(N*1);A	W,N;A$0,(G)(N*1);A(G)(Y*1),N;M	N,N;V	aj;A	X,32a;U	am;aj:M	X,X;V	ak;H	12(X),F;A	F,F;A$0,(G)(F*1);ak:A	J,80(E);U	aa;al:A	48a,J;am:H-4(J),I;A	N,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37801(SB)
B	m+0(FP),E
B	32(E),G;A	56a,J;A(J)(G*1),N;M	N,N;T	al;A	48a,J;A	32a,X;U	aj;an:H	8(S),g;A(g)(G*1),j;M	j,j;A$1,r;v	j,r;A	r,(G)(g*1);V	ao;H	16(S),g;H-4(J),j;A	j,(G)(g*1);AA(G)(Y*1);U	ap;ao:AI	X;M	F,F;A	S,g;v	F,S;A	S,F;A	g,S;ap:A	S,S;A(G)(S*1),S;M	S,S;AF	R12B;R	R12B,g;M	X,X;V	aq;M	S,S;T	an;A	F,X;A	g,F;U	af;aq:A	F,X;A	g,F;U	af

TEXT ·Fn3538(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;d	·_consts+376(SB),G;A(G),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),I
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn3537(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;K	E,$-1;T	a2;B	G,E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E
A	l1+12(FP),F
P$8,F;A$1,(E)(F*1);a2:
O

TEXT ·Fn35388(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(N)(J*1),I;A	I,N;A(N)(J*1),N;P$12,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn35393(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;d	·_consts+2584(SB),F;A(F),I;A	I,40a;B E,(Z);A I,8a;L ·gcasmFwdFn35364(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),I
H	16(I),G;AI(F)(G*1);B E,(Z);A I,8a;L ·gcasmFwdFn35394(SB)
B	m+0(FP),E
K	40(E),$0;V	a1;a0:
O
a1:B	32(E),F;A	40a,G;A	G,I;A(I)(F*1),I;A	I,J;u$128,I;M$15,J;T	a2;Q	E,E;Q	N,N;U	a7;a2:B	·_consts+2552(SB),N;A(N)(F*1),N;K	N,$28255056;V	a3;A	J,44a;A	I,36a;B E,(Z);L ·gcasmFwdFn37797(SB)
B	m+0(FP),F
B	32(F),F;A	40a,G;A	36a,I;A	44a,J;a3:B	·_consts+2560(SB),E;H	4(G),N;A(N)(F*1),N;A(E)(F*1),E;A	N,S;u$1073741823,N;K	E,N;T	a9;A	J,E;u$3,J;K	J,$1;T	a4;H	20(G),J;A(J)(F*1),N;M	N,N;T	a8;a4:M	I,I;V	a5;B	·_consts+2576(SB),J;H	16(G),N;A	N,(F)(J*1);a5:H(S)(S*1),J;A	E,N;AC$29,E;u	E,J;AM$31,J;H	12(G),E;A(E)(F*1),E;H	16(G),S;A(S)(F*1),S;A	E,Y;A	S,(F)(Y*1);u$2147483647,J;K	S,$28255128;T	a6;A	J,E;A	N,J;A$28255056,N;U	a7;a6:P$-4,S;A	S,S;A	E,(F)(S*1);A	J,E;A	N,J;A$28255056,N;a7:P$4,G;A	G,G;A	E,(F)(G*1);M$15,J;V	a9;M	I,I;V	a9;H	80(N),E;A$0,(F)(E*1);U	a9;a8:H-1(N),E;A	E,(F)(J*1);a9:
O

TEXT ·Fn35460(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	12(I),G;A(G)(F*1),G;M	G,G;V	a0;Q	F,F;U	a1;a0:H	4(I),G;A(G)(F*1),G;P$4,G;A	I,I;A(I)(F*1),I;H	8(I),J;A(J)(F*1),J;P$4,I;d	F,I;An(I),I;A	I,N;AG$5,I;A(F)(G*1),F;M	N,N;AO	J,I;K	F,I;AU	CL;R	CL,F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn3548(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H-8(I),J;A	J,J;A(G)(J*1),J;M	J,J;T	a1
B	E,m+0(FP)
P$-16,I;A$1,F;A$8948204,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3102(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A$-1,E
A E,r0+16(FP)
O
a1:H	108(J),I;d	G,I;C(I),I;A	F,F;B	I,(G)(F*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn35569(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(I),W;A(W)(G*1),I;H	8(I),W;A(W)(G*1),W;H	4(I),X;d	X,G;An(G),G;A	G,X;AG$5,G;M	X,X;AO	W,G;P	G,F;A$-1,N;A$1,J;Q	S,S;A	S,Y;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn35509(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A E,r0+16(FP)
O

TEXT ·Fn3557(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	104(I),G;R(F)(G*1),J;M	J,J;V	a0
A	I,l0+8(FP)
A	G,36a;P$96,I;B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),I
a0:H	112(I),G;A(F)(G*1),I;M	I,I;V	a1;A	G,36a;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),E;A	36a,F;A$0,(E)(F*1);a1:
O
a2:
O

TEXT ·Fn35583(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,$75;AB	a0;B	32(E),J;H(F)(F*2),S;B	·_consts+2592(SB),Y;H(Y)(S*4),Y;A	Y,Y;d	Y,J;C(J),J;B	64(E),Y;f	Y,J;w	a3;B	56(E),Y;s$4,J;B(Y)(J*1),W;B	8(Y)(J*1),G;B	Ty10(SB),J;f	W,J;T	a2
B	E,m+0(FP)
AC$2,S;B(G),J;P$26254256,S;A	F,N;A	I,F;A	S,I;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a0:Q	E,E;a1:
A E,r0+16(FP)
O
a2:B	W,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn35669(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	F,F;V	a3;B	32(E),G;A	F,F;A(G)(F*1),J;M	J,J;AT	a1;M	I,I;V	a0;H	4(I),F;A(G)(F*1),F;A(G)(F*1),F;U	a2;a0:A$1,(G)(F*1);Q	E,E
A E,r0+16(FP)
O
a1:Q	F,F;a2:A	F,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn35680(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;T	a0;B	32(E),G;A	N,Y;A(G)(Y*1),W;M	W,W;AY	a2;a0:
B	E,m+0(FP)
A$2,J;A	N,S;A	F,N;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn35657(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a1
O
a1:
O
a2:A$1,(G)(Y*1)
O

TEXT ·Fn35737(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;A	N,J;A(G)(J*1),G;M	G,G;AT	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	J,40a;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn35791(SB);B 16a,E
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),F;f	E,$2147483647;AY	a1;B	40a,E;A$8,(F)(E*1);a0:
O
a1:
A	l0+8(FP),G
P$112,G;A	E,(F)(G*1)
O
a2:
O

TEXT ·Fn35749(SB),$96-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);M	S,S;V	a0;B	32(E),G;U	a1;a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
A	J,l3+20(FP)
A	Y,l5+28(FP)
B E,(Z);L ·gcasmFwdFn34392(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	bt;B	32(F),G
A	l1+12(FP),F
A	l0+8(FP),I
A	l3+20(FP),J
A	l2+16(FP),N
A	l5+28(FP),Y
A	E,S
B	m+0(FP),E
a1:A	S,X;R(G)(X*1),X;M	X,X;V	br;K	X,$122;T	a2;A$1,G;U	bs;a2:K	X,$101;T	a7;H	1(S),X;R(G)(X*1),X;u$223,X;K	X,$76;T	bq;H	2(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$76;T	a3;H	3(S),g;R(G)(g*1),X;U	a4;a3:A	g,X;a4:R	R11B,G;M	G,G;T	a5;A$4,G;U	bs;a5:K	G,$45;T	a6;A$4,G;U	bs;a6:K	G,$95;T	bq;A$4,G;U	bs;a7:AD	R11B,g;K	g,$97;Am	aw;H-97(X),g;K	g,$7;AT	ah;K	X,$97;T	ac;H	1(S),X;R(G)(X*1),X;u$223,X;K	X,$90;T	bq;H	2(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$69;T	a8;H	3(S),g;R(G)(g*1),X;U	a9;a8:A	g,X;a9:R	R11B,G;M	G,G;T	aa;A$2,G;U	bs;aa:K	G,$45;T	ab;A$2,G;U	bs;ab:K	G,$95;T	bq;A$2,G;U	bs;ac:K	X,$104;T	bq;H	1(S),X;R(G)(X*1),X;u$223,X;K	X,$89;T	bq;H	2(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$69;T	ad;H	3(S),g;R(G)(g*1),X;U	ae;ad:A	g,X;ae:R	R11B,G;M	G,G;T	af;A$6,G;U	bs;af:K	G,$45;T	ag;A$6,G;U	bs;ag:K	G,$95;T	bq;A$6,G;U	bs;ah:K	X,$108;T	am;H	1(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$73;V	ai;H	2(S),j;U	aj;ai:H	2(S),g;R(G)(g*1),X;H	3(S),j;A	X,g;aj:u$223,g;K	g,$84;T	bq;A	j,X;R(X)(G*1),G;M	G,G;T	ak;A$3,G;U	bs;ak:K	G,$45;T	al;A$3,G;U	bs;al:K	G,$95;T	bq;A$3,G;U	bs;am:K	X,$110;T	ar;H	1(S),X;R(G)(X*1),X;u$223,X;K	X,$76;T	bq;H	2(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$68;T	an;H	3(S),g;R(G)(g*1),X;U	ao;an:A	g,X;ao:R	R11B,G;M	G,G;T	ap;A$5,G;U	bs;ap:K	G,$45;T	aq;A$5,G;U	bs;aq:K	G,$95;T	bq;A$5,G;U	bs;ar:K	X,$116;T	bq;H	1(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$85;V	as;H	2(S),j;U	at;as:H	2(S),g;R(G)(g*1),X;H	3(S),j;A	X,g;at:u$223,g;K	g,$82;T	bq;A	j,X;R(X)(G*1),G;M	G,G;T	au;A$2,G;U	bs;au:K	G,$45;T	av;A$2,G;U	bs;av:K	G,$95;T	bq;A$2,G;U	bs;aw:H-65(X),g;K	g,$7;AT	bb;K	X,$65;T	b1;H	1(S),X;R(G)(X*1),X;u$223,X;K	X,$90;T	bq;H	2(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$69;T	ax;H	3(S),g;R(G)(g*1),X;U	ay;ax:A	g,X;ay:R	R11B,G;M	G,G;T	az;A$2,G;U	bs;az:K	G,$45;T	b0;A$2,G;U	bs;b0:K	G,$95;T	bq;A$2,G;U	bs;b1:K	X,$69;T	b6;H	1(S),X;R(G)(X*1),X;u$223,X;K	X,$76;T	bq;H	2(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$76;T	b2;H	3(S),g;R(G)(g*1),X;U	b3;b2:A	g,X;b3:R	R11B,G;M	G,G;T	b4;A$4,G;U	bs;b4:K	G,$45;T	b5;A$4,G;U	bs;b5:K	G,$95;T	bq;A$4,G;U	bs;b6:K	X,$72;T	bq;H	1(S),X;R(G)(X*1),X;u$223,X;K	X,$89;T	bq;H	2(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$69;T	b7;H	3(S),g;R(G)(g*1),X;U	b8;b7:A	g,X;b8:R	R11B,G;M	G,G;T	b9;A$6,G;U	bs;b9:K	G,$45;T	ba;A$6,G;U	bs;ba:K	G,$95;T	bq;A$6,G;U	bs;bb:K	X,$76;T	bg;H	1(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$73;V	bc;H	2(S),j;U	bd;bc:H	2(S),g;R(G)(g*1),X;H	3(S),j;A	X,g;bd:u$223,g;K	g,$84;T	bq;A	j,X;R(X)(G*1),G;M	G,G;T	be;A$3,G;U	bs;be:K	G,$45;T	bf;A$3,G;U	bs;bf:K	G,$95;T	bq;A$3,G;U	bs;bg:K	X,$78;T	bl;H	1(S),X;R(G)(X*1),X;u$223,X;K	X,$76;T	bq;H	2(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$68;T	bh;H	3(S),g;R(G)(g*1),X;U	bi;bh:A	g,X;bi:R	R11B,G;M	G,G;T	bj;A$5,G;U	bs;bj:K	G,$45;T	bk;A$5,G;U	bs;bk:K	G,$95;T	bq;A$5,G;U	bs;bl:K	X,$84;T	bq;H	1(S),X;R(G)(X*1),X;A	X,g;u$223,X;K	X,$85;V	bm;H	2(S),j;U	bn;bm:H	2(S),g;R(G)(g*1),X;H	3(S),j;A	X,g;bn:u$223,g;K	g,$82;T	bq;A	j,X;R(X)(G*1),G;M	G,G;T	bo;A$2,G;U	bs;bo:K	G,$45;T	bp;A$2,G;U	bs;bp:K	G,$95;T	bq;A$2,G;U	bs;bq:A$1,G;U	bs;br:A$1,G;bs:A	J,S;A	Y,W;A	N,J;A$22934,Y;A	F,N;A	I,F;A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;L ·gcasmFwdFn35746(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;T	bt
A E,r0+32(FP)
O
bt:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn35750(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	104(I),G;A$32,(F)(G*1);H	8(I),G;AW$2,(F)(G*1);H	100(I),G;H	68(I),J;A	J,(F)(G*1);H	4(I),G;A$26254004,(F)(G*1);A	I,G;A$26274720,(F)(G*1);A	I,E
A E,r0+16(FP)
O

TEXT ·Fn35755(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);A	I,N;A(J)(N*1),N;P$36,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J);Q$1,E
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn35792(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),J;H	40(I),N;A(N)(J*1),N;H	28(I),S;A(J)(S*1),S;K	S,N;y	a1;H	52(I),N;A(N)(J*1),N;P$40,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty13(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a0;Q	E,E
B E,r0+16(FP)
O
a0:
B E,r0+16(FP)
O
a1:H	32(I),F;C	N,E;d(J)(F*1),E
B E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);l	E,E

TEXT ·Fn35962(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),F;A$-1,E;U	a2;a0:Q	E,E
A E,r0+16(FP)
O
a1:P$4,I;a2:AA	E;A	I,G;A(F)(G*1),G;M	G,G;T	a1
A E,r0+16(FP)
O

TEXT ·Fn36021(SB),$40-8
D
B m+0(FP),E
B	32(E),F;d	·_consts+2600(SB),F;A(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn17227(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;d	·_consts+2608(SB),G;A(G),I;M	I,I;V	a2;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn36083(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:B	32(G),E;d	·_consts+2608(SB),E;A$0,(E);a2:
O

TEXT ·Fn36057(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),F;A	F,44a;H-16(F),G;A	G,80(E);P$-8,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn36056(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;A	44a,I;H-8(I),J;A(F)(J*1),J
A	l1+12(FP),N
A	N,N;A	J,(F)(N*1);A	I,80(G)
A E,r0+16(FP)
O

TEXT ·Fn36072(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$44,I;B E,(Z);A I,8a;L ·gcasmFwdFn36088(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;V	a0;B	32(F),F;H	8(E),G;A$-1,(F)(G*1);A	E,G;AW$2,(F)(G*1);H	2(E),G
A	l0+8(FP),I
AW	I,(F)(G*1);B	·_consts+2616(SB),G;A(F)(G*1),G;H	4(E),I;A	G,(F)(I*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn36080(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
M	N,N;V	a1;M	F,I;V	a0;A	N,I;A	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn36081(SB)
B	m+0(FP),G
K	40(G),$0;T	a2
O
a0:
O
a1:A$9260908,I;A$9121416,F;A$169,N;A$8479259,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;L Hp35(SB);U	a3;a2:
O
a3:U	a3

TEXT ·Fn36087(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;T	a0;Q	E,E;U	a7;a0:M	F,F;T	a1;Q	E,E;U	a7;a1:A	I,G;AR	F,I;A	G,G;A	F,F;Ak	F,G;K	I,$65536;AJ	a2;B	G,F;AZ$32,F;M	F,F;A$-1,F;v	F,G;a2:
B	E,m+0(FP)
A	G,52a;A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn38022(SB);C 16a,E;M	E,E;T	a3
B	m+0(FP),G
U	a6;a3:
B	m+0(FP),G
B	32(G),J;H-4(E),S;A	S,S;R(J)(S*1),J;M$3,J;T	a4;M	E,E;U	a6;a4:A	52a,N;M	N,N;T	a5;M	E,E;U	a6;a5:A	E,48a;A	E,I;Q	F,F;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);A	48a,G;M	G,G;A	G,E
B	m+0(FP),G
a6:T	a7;B	G,E;B E,(Z);L ·gcasmFwdFn36077(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a8;B	32(F),F;A	E,G;A$2,(F)(G*1);Q	E,E;a7:
A E,r0+16(FP)
O
a8:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn36106(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a1;M	F,F;V	a0;B	32(E),G;P$4,I;A(I)(G*1),I;A	F,F;A(F)(G*1),F;P$12,I;A	F,(G)(I*1);a0:Q	E,E
A E,r0+16(FP)
O
a1:
B	E,m+0(FP)
A$9260818,I;A$9130324,F;A$552,N;A$8687120,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;L Hp35(SB);U	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:U	a3

TEXT ·Fn36110(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a1;M	F,F;V	a0;B	32(E),G;P$4,I;A(I)(G*1),I;A	F,F;A(F)(G*1),F;P$12,I;A	F,(G)(I*1);a0:Q	E,E
A E,r0+16(FP)
O
a1:
B	E,m+0(FP)
A$9260818,I;A$9130324,F;A$766,N;A$8687151,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;L Hp35(SB);U	a3;a2:Q	E,E
A E,r0+16(FP)
O
a3:U	a3

TEXT ·Fn36261(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
H	20(I),J;d	32(E),J;C(J),J;B	64(E),S;f	S,J;w	a4;B	56(E),S;s$4,J;B(S)(J*1),Y;B	8(S)(J*1),G;B	Ty2(SB),I;f	Y,I;T	a3
B	E,m+0(FP)
B(G),J;A	F,I;A	N,F;L	J
B	m+0(FP),J
K	40(J),$0;T	a2;K	E,$127;AB	a0;B	32(J),F;B	·_consts+2624(SB),G;H(G)(E*2),G;A	G,G;z(F)(G*1),F;AG$12,F;u$1,F;U	a1;a0:Q	F,F;a1:A	F,E
A E,r0+24(FP)
O
a2:Q	E,E
A E,r0+24(FP)
O
a3:B	Y,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn36343(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;M$65280,I;V	a0;A	I,J;AG$8,I;A	F,N;n	BL,(G)(N*1);H	1(F),I;U	a1;a0:A	I,J;A	F,I;a1:A	I,N;n	SIB,(G)(N*1);k	F,I;H	1(I),E
A E,r0+16(FP)
O

TEXT ·Fn36445(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	ao
B	E,m+0(FP)
K	I,$-8;V	ak;C	F,G;B	32(E),Y;f	G,$12;AB	aj
A	I,l0+8(FP)
H	8(I),W;A	W,76a;AQ ·Fn36445_jt72(SB),F;U(F)(G*8);t$0x0F;t$0x1F;t$0x80;AP$0xABBCDF23;t$0x0F;t$0x1F;t$0x80;AP$0x544320DC;U a0;t$0x0F;t$0x1F;t$0x80;AP$0xABB9CC66;t$0x0F;t$0x1F;t$0x80;AP$0x54463399;U a1;t$0x0F;t$0x1F;t$0x80;AP$0xF50597EE;t$0x0F;t$0x1F;t$0x80;AP$0x0AFA6811;U a2;t$0x0F;t$0x1F;t$0x80;AP$0xF508AAAB;t$0x0F;t$0x1F;t$0x80;AP$0x0AF75554;U a3;t$0x0F;t$0x1F;t$0x80;AP$0xF51A391A;t$0x0F;t$0x1F;t$0x80;AP$0x0AE5C6E5;U a5;t$0x0F;t$0x1F;t$0x80;AP$0x0307D906;t$0x0F;t$0x1F;t$0x80;AP$0xFCF826F9;U a7;t$0x0F;t$0x1F;t$0x80;AP$0x03104C21;t$0x0F;t$0x1F;t$0x80;AP$0xFCEFB3DE;U a8;t$0x0F;t$0x1F;t$0x80;AP$0x030D3298;t$0x0F;t$0x1F;t$0x80;AP$0xFCF2CD67;U a9;t$0x0F;t$0x1F;t$0x80;AP$0xFE1FAE2D;t$0x0F;t$0x1F;t$0x80;AP$0x01E051D2;U ab;t$0x0F;t$0x1F;t$0x80;AP$0xFE0E2171;t$0x0F;t$0x1F;t$0x80;AP$0x01F1DE8E;U ad;t$0x0F;t$0x1F;t$0x80;AP$0xFE0E2324;t$0x0F;t$0x1F;t$0x80;AP$0x01F1DCDB;U ae;t$0x0F;t$0x1F;t$0x80;AP$0x0D81FF88;t$0x0F;t$0x1F;t$0x80;AP$0xF27E0077;U ah;t$0x0F;t$0x1F;t$0x80;AP$0x0D7EE7B2;t$0x0F;t$0x1F;t$0x80;AP$0xF281184D;U ai;a0:A$23360,F;U	af;a1:A$23351,F;U	af;a2:A$23361,F;U	af;a3:A$3,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	a4
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23352,F;U	af;a4:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;a5:A$3,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	a6
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23353,F;U	af;a6:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;a7:A$23354,F;U	af;a8:A$23355,F;U	af;a9:A$7,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	aa
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23356,F;U	af;aa:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;ab:A$8,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	ac
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23358,F;U	af;ac:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;ad:A$23359,F;U	af;ae:A$10,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	ag
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23357,F;af:A	W,G;A	F,(Y)(G*1);U	aj;ag:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;ah:A$4,F;U	al;ai:A	W,G;A$23360,(Y)(G*1);A$3,F;U	al;aj:H	12(I),G;A$0,(Y)(G*1);Q	F,F;U	al;ak:A$4,F;al:M	F,F;V	an;A$38,F;A$9429548,N;A$9552413,J;A$26,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn36456(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	am;Q	E,E
A E,r0+16(FP)
O
am:
A E,r0+16(FP)
O
an:Q	E,E
A E,r0+16(FP)
O
ao:A$38,E
A E,r0+16(FP)
O

TEXT ·Fn36446(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	ao
B	E,m+0(FP)
K	I,$-16;V	ak;C	F,G;B	32(E),Y;f	G,$12;AB	aj
A	I,l0+8(FP)
H	16(I),W;A	W,76a;AQ ·Fn36446_jt72(SB),F;U(F)(G*8);t$0x0F;t$0x1F;t$0x80;AP$0x65442576;t$0x0F;t$0x1F;t$0x80;AP$0x9ABBDA89;U a0;t$0x0F;t$0x1F;t$0x80;AP$0x65465EB3;t$0x0F;t$0x1F;t$0x80;AP$0x9AB9A14C;U a1;t$0x0F;t$0x1F;t$0x80;AP$0x3EEE2A29;t$0x0F;t$0x1F;t$0x80;AP$0xC111D5D6;U a2;t$0x0F;t$0x1F;t$0x80;AP$0x3EEB4034;t$0x0F;t$0x1F;t$0x80;AP$0xC114BFCB;U a3;t$0x0F;t$0x1F;t$0x80;AP$0x3EF06BE5;t$0x0F;t$0x1F;t$0x80;AP$0xC10F941A;U a5;t$0x0F;t$0x1F;t$0x80;AP$0x42BDD5B9;t$0x0F;t$0x1F;t$0x80;AP$0xBD422A46;U a7;t$0x0F;t$0x1F;t$0x80;AP$0x42B4BF7E;t$0x0F;t$0x1F;t$0x80;AP$0xBD4B4081;U a8;t$0x0F;t$0x1F;t$0x80;AP$0x42B7B03F;t$0x0F;t$0x1F;t$0x80;AP$0xBD484FC0;U a9;t$0x0F;t$0x1F;t$0x80;AP$0x47A614F6;t$0x0F;t$0x1F;t$0x80;AP$0xB859EB09;U ab;t$0x0F;t$0x1F;t$0x80;AP$0x47B6C166;t$0x0F;t$0x1F;t$0x80;AP$0xB8493E99;U ad;t$0x0F;t$0x1F;t$0x80;AP$0x47B6C67F;t$0x0F;t$0x1F;t$0x80;AP$0xB8493980;U ae;t$0x0F;t$0x1F;t$0x80;AP$0x4CE12A73;t$0x0F;t$0x1F;t$0x80;AP$0xB31ED58C;U ah;t$0x0F;t$0x1F;t$0x80;AP$0x4CE44249;t$0x0F;t$0x1F;t$0x80;AP$0xB31BBDB6;U ai;a0:A$23360,F;U	af;a1:A$23351,F;U	af;a2:A$23361,F;U	af;a3:A$3,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	a4
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23352,F;U	af;a4:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;a5:A$3,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	a6
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23353,F;U	af;a6:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;a7:A$23354,F;U	af;a8:A$23355,F;U	af;a9:A$7,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	aa
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23356,F;U	af;aa:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;ab:A$8,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	ac
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23358,F;U	af;ac:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;ad:A$23359,F;U	af;ae:A$10,I;B E,(Z);A I,8a;L ·gcasmFwdFn36571(SB);C 16a,E;M	E,E;V	ag
B	m+0(FP),E
B	32(E),Y
A	l0+8(FP),I
A	76a,W;A$23357,F;af:A	W,G;A	F,(Y)(G*1);U	aj;ag:
B	m+0(FP),E
A	l0+8(FP),I
A$4,F;U	al;ah:A$4,F;U	al;ai:A	W,G;A$23360,(Y)(G*1);A$3,F;U	al;aj:H	20(I),G;A$0,(Y)(G*1);Q	F,F;U	al;ak:A$4,F;al:M	F,F;V	an;A$38,F;A$9375539,N;A$9552413,J;A$26,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn36456(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	am;Q	E,E
A E,r0+16(FP)
O
am:
A E,r0+16(FP)
O
an:Q	E,E
A E,r0+16(FP)
O
ao:A$38,E
A E,r0+16(FP)
O

TEXT ·Fn36450(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
M	I,I;V	a3
B	E,m+0(FP)
M	F,F;T	a0;Q	F,F;A	F,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn36515(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A E,r0+16(FP)
O
a0:
A	I,l0+8(FP)
A	F,l1+12(FP)
A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
A	l0+8(FP),I
A	l1+12(FP),F
A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn36515(SB);C 24a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:
A E,r0+16(FP)
O
a3:A$38,E
A E,r0+16(FP)
O

TEXT ·Fn3646(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),E;H	64(I),G;A	J,(E)(G*1);A	I,G;A	F,(E)(G*1);H	32(I),G;B$1,(E)(G*1);H	60(I),G;A$0,(E)(G*1);H	28(I),G;A	F,(E)(G*1);H	8(I),G;P	N,F;A	F,(E)(G*1)
O

TEXT ·Fn36497(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn36529(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;M	E,E;T	a0;A$1,E;U	a2;a0:B	32(F),G
A	l0+8(FP),I
H	80(I),J;AA(G)(J*1);B	F,E;A$2,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn36495(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:
A E,r0+16(FP)
O

TEXT ·Fn3652(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8466500,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn36531(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;M	I,I;T	a0;Q	J,J;U	a1;a0:H	36(I),J;A(J)(G*1),J;a1:M	J,J;V	a2
B	E,m+0(FP)
A	I,l0+8(FP)
M	I,I;A$0,F;U	a4;a2:
O
a3:M	J,J;A	J,I;A	S,F;a4:A	F,36a;T	a5;Q	N,N;U	a6;a5:H	40(I),J;Ah$16800,F,N;P(G)(J*1),N;a6:A	N,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn36530(SB)
B	m+0(FP),E
K	40(E),$0;T	a9;B	32(E),G
A	l0+8(FP),J
M	J,J;T	a7;Q	N,N;U	a8;a7:H	36(J),N;A(N)(G*1),N;a8:A	36a,S;AA	S;K	N,S;AB	a3;U	a2;a9:
O

TEXT ·Fn36537(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	16(I),F;A$0,(E)(F*1);H	36(I),F;H	40(I),G;A(E)(G*1),G;A	F,F;A	G,(E)(F*1);H	24(I),F;B$0,(E)(F*1);A	I,F;A$0,(E)(F*1);H	56(I),F;B$-1,(E)(F*1);H	8(I),F;B$0,(E)(F*1)
O

TEXT ·Fn36567(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(Y),S;A	S,80(E);H	4(I),S;A	I,Y;d	J,Y;C(Y),Y;B	64(E),W;A(J)(S*1),J;f	W,Y;w	a3;B	56(E),S;s$4,Y;B(S)(Y*1),W;B	8(S)(Y*1),G;B	Ty10(SB),I;f	W,I;T	a2
B	E,m+0(FP)
B(G),S;A	F,I;A	N,F;A	J,N;L	S
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	W,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn36572(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;M	I,I;V	a0;H	20(I),G;A(F)(G*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,36a;A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),I
a0:H	17(I),G;R(F)(G*1),F;Ad$0,F;AK	a1;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);a1:
O

TEXT ·Fn36604(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),N;A	N,60a;P$-16,N;A	N,80(E);A	N,J;A	F,(G)(J*1);B	·_consts+1200(SB),J;A(G)(J*1),I;A$8635152,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn36870(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	60a,E;A	E,80(G)
O

TEXT ·Fn3661(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	28(I),G;d	32(E),G;K(G),$0;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
A$27982960,I;B E,(Z);A I,8a;L ·gcasmFwdFn3656(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
A	G,I;A	E,(F)(I*1);P$4,E;A(F)(E*1),E;P$8,G;M$64,E;A$262,E;A$6,I;v	I,E;A	E,(F)(G*1)
O

TEXT ·Fn36618(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;A$4,F;U	a3;a0:B	32(E),F;H	256(I),G;A(G)(F*1),G;M	G,G;V	a1;A$4,F;U	a3;a1:H	260(I),G;A(G)(F*1),G;M	G,G;V	a2;A$1,F;U	a3;a2:H	264(I),G;A(F)(G*1),F;a3:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn36621(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a1;B	32(E),F;H	892(I),G;A(F)(G*1),G;M	G,G;T	a0;A$9722635,E
A E,r0+16(FP)
O
a0:H	884(I),G;A(F)(G*1),E
A E,r0+16(FP)
O
a1:A$9775526,E
A E,r0+16(FP)
O

TEXT ·Fn36624(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	I,I;V	a1;B	32(E),G;H	236(I),J;A(G)(J*1),E;M	F,F;V	a0;P$240,I;A	N,(G)(I*1);A	F,(G)(J*1);a0:
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn36632(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	840(I),G;A	G,36a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn36628(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
H	844(G),J;n$0,(F)(J*1);A	36a,J;A$0,(F)(J*1);P$848,G;A	G,36a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn36628(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E;A	36a,F;A$0,(E)(F*1)
O

TEXT ·Fn36647(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;Q	F,F;U	a2;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn36719(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;B	32(F),F
A	l0+8(FP),G
H	260(G),I;A(I)(F*1),I;K	I,$1;V	a1;Q	F,F;U	a2;a1:P$256,G;A(G)(F*1),F;K	F,$1;AF	CL;R	CL,F;a2:A	F,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn3668(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H-20(I),J;A	J,J;A(G)(J*1),G;M	G,G;V	a0;B	J,32a;A	G,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn36070(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;B	32a,G;A$0,(F)(G*1)
A	l0+8(FP),I
a0:P$-16,I;B E,(Z);A I,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn13600(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a1:
O

TEXT ·Fn36715(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B$-1,J;A	I,G;A	N,I;A	F,S;A	G,F;A	S,N;B E,(Z);A I,8a;A F,12a;A N,16a;B J,24a;L ·gcasmFwdFn36712(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;Am	a4;V	a0;Q	E,E;U	a3;a0:B	G,E
A	l2+16(FP),I
A$9051967,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn36713(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+24(FP)
O
a2:A$1,E;a3:
A E,r0+24(FP)
O
a4:A$-1,E
A E,r0+24(FP)
O

TEXT ·Fn36716(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B l3+24(FP),J
A	I,G;A	N,I;A	F,S;A	G,F;A	S,N;B E,(Z);A I,8a;A F,12a;A N,16a;B J,24a;L ·gcasmFwdFn36712(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;Am	a4;V	a0;Q	E,E;U	a3;a0:B	G,E
A	l2+16(FP),I
A$9051967,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn36713(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:Q	E,E
A E,r0+32(FP)
O
a2:A$1,E;a3:
A E,r0+32(FP)
O
a4:A$-1,E
A E,r0+32(FP)
O

TEXT ·Fn36733(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a2;B	32(E),F;H	220(I),G;A(F)(G*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,44a;A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn37926(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;A	44a,E;A$0,(F)(E*1)
A	l0+8(FP),I
a0:H	224(I),E;A$0,(F)(E*1);U	a2;a1:
O
a2:
O

TEXT ·Fn36741(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(F)(G*1),J;K	J,$26626304;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
B	G,32a;A	J,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;B	32a,G
A	l0+8(FP),I
a0:H	4(I),E;B$0,(F)(E*1);A$26626304,(F)(G*1)
O

TEXT ·Fn36768(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	212(I),G;A(G)(F*1),I;M	I,I;V	a1
B	E,m+0(FP)
A	G,52a;A	I,48a;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;M	E,E;V	a0;B	G,56a;A	48a,I;A	E,N;B	F,E;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB)
B	m+0(FP),F
B	56a,G;a0:A	52a,J;A(J)(G*1),I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;A	52a,G;A$0,(F)(G*1);a1:
O

TEXT ·Fn36806(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;R(F),F;K	F,$142;T	a0;A$2,F;U	a1;a0:K	F,$143;V	a2;AD	CL,F;M	F,F;A$2,F;A$1,G;BH	G,F;a1:A	F,E
A E,r0+16(FP)
O
a2:A$3,E
A E,r0+16(FP)
O

TEXT ·Fn36812(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;AD(F),F;M	F,F;y	a0;A$2,E
A E,r0+16(FP)
O
a0:K	F,$127;A$1,G;A$-1,I;Aa	I,G;K	F,$32;Au	I,G;M	F,F;A$0,E;v	G,E
A E,r0+16(FP)
O

TEXT ·Fn36816(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;R(F),F;K	F,$142;T	a0;A$4,F;U	a1;a0:K	F,$143;V	a2;AD	CL,F;M	F,F;A$2,F;A$1,G;BH	G,F;a1:A	F,E
A E,r0+16(FP)
O
a2:A$3,E
A E,r0+16(FP)
O

TEXT ·Fn36836(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;d	F,G;AD(G),G;M	G,G;y	a0;H	1(I),G;R(F)(G*1),F;P$-48,F;R	CL,F;K	F,$10;A$2,F;A$4,G;Au	G,F;U	a1;a0:A$1,F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn36926(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;B	G,48a;Q	F,F;A$200,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB)
A	l0+8(FP),G
H	236(G),J;A	J,J;B	48a,S;n$0,(S)(J*1);H	232(G),J;A	J,J;A$32,(S)(J*1);P$224,G;A	G,G;B$584115552256,J;B	J,(S)(G*1)
O

TEXT ·Fn36941(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+2632(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn36943(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+2640(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn36997(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+2648(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn37003(SB),$64-52
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),N
C l3+24(FP),J
B l4+32(FP),S
C l5+40(FP),Y
c	AL,(E);B$4294967296,W;f	N,W;AK	a0;B	32(E),W;d	·_consts+2656(SB),W;C(W),W;B	64(E),X;f	X,W;w	a4;B	56(E),X;s$4,W;B(X)(W*1),g;B	8(X)(W*1),G;B	Ty14(SB),W;f	g,W;T	a3;B(G),W;Ac$-8;L	W;Ac$8
A E,r0+48(FP)
O
a0:
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn37036(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;L Hp35(SB);U	a2;a1:Q	E,E
A E,r0+48(FP)
O
a2:U	a2;a3:B	g,E;B	W,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn37005(SB),$56-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),N
C l3+24(FP),J
C l4+28(FP),S
c	AL,(E);B$4294967296,W;f	N,W;AK	a0;B	32(E),W;d	·_consts+2664(SB),W;C(W),W;B	64(E),X;f	X,W;w	a4;B	56(E),X;s$4,W;B(X)(W*1),g;B	8(X)(W*1),G;B	Ty15(SB),W;f	g,W;T	a3;B(G),W;A	S,Y;A$1,S;Ac$-8;L	W;Ac$8
O
a0:
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn37036(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;L Hp35(SB);U	a2;a1:
O
a2:U	a2;a3:B	g,E;B	W,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);l	E,E

TEXT ·Fn37019(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	G,48a;Q	F,F;A$200,N;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB)
A	l0+8(FP),G
H	229(G),J;A	J,J
A	l1+12(FP),S
B	48a,Y;n	R8B,(Y)(J*1);H	228(G),J;A	J,J;n$0,(Y)(J*1);P$224,G;A	G,G;A$0,(Y)(G*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn37059(SB),$56-12
D
B m+0(FP),E
A	80(E),I;A	I,44a;H-16(I),G;A	G,80(E);P$-4,I;A$4,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37754(SB);C 16a,E;M	E,E;V	a0;L Hp35(SB);U	a1;a0:
B	m+0(FP),F
B	32(F),G;A	44a,I;H-4(I),J;A(G)(J*1),E;A	I,80(F)
A E,r0+8(FP)
O
a1:U	a1

TEXT ·Fn37061(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
M	I,I;V	a1;K	I,$1;T	a0;A$8821380,E
A E,r0+16(FP)
O
a0:K	I,$2;A$0,E;A$9021124,F;Aa	F,E
A E,r0+16(FP)
O
a1:A$9091247,E
A E,r0+16(FP)
O

TEXT ·Fn37078(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
K	I,$10;AJ	a0;A$1,E;U	a3;a0:A$1,E;a1:
A E,r0+16(FP)
O
a2:AZ$35,G;B	G,I;A	F,E;a3:H	1(E),F;A	I,G;A$3435973837,J;Ak	J,G;K	I,$99;AB	a2;A	F,E;U	a1

TEXT ·Fn37170(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;B	32(E),N;K	J,$65536;y	a0;L Hp35(SB);U	a5;a0:H-32(S),J;A	J,80(E);M	I,I;V	a1;d	·_consts+1256(SB),N;C(N),J;B	64(E),N;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a3
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a2
O
a1:B	E,F;a2:P$32,80(F)
O
a3:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:l	E,E;U	a5

TEXT ·Fn37177(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+1256(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1
O
a1:P$32,80(F)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn37186(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),F;H	8(I),G;A(G)(F*1),G;M	G,G;V	a3;U	a1;a0:Q	G,G;a1:A	G,E
A E,r0+16(FP)
O
a2:A	G,I;a3:H	4(I),G;A(G)(F*1),G;M	G,G;T	a1;A	I,G;A(G)(F*1),G;M	G,G;T	a2;U	a0

TEXT ·Fn37208(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;M	I,I;T	a0;Q	E,E;U	a5;a0:A	I,J;R(G)(J*1),J;M	J,J;T	a1;A	I,S;U	a4;a1:AD	SIB,N;H	1(I),S;M	N,N;y	a4;Ad$6,J;AK	a4;U	a3;a2:P	J,J;A	N,S;a3:A	S,N;R(N)(G*1),N;M	N,N;V	a4;H	1(S),N;Ad$5,J;AJ	a2;A	N,S;a4:k	I,S;M	S,S;A$0,E;AH	S,E;a5:M	E,E;AY	a8;M	I,I;V	a7;K	F,I;V	a9;M	F,F;V	a6;H-1(E),J;U	ac;a6:A$1,E;U	aa;a7:M	F,F;A$0,E;A$-1,F;v	F,E
A E,r0+16(FP)
O
a8:A$-1,E
A E,r0+16(FP)
O
a9:Q	E,E;aa:
A E,r0+16(FP)
O
ab:AA	I;AA	F;AI	J;ac:A	I,N;R(N)(G*1),N;A	F,S;R(S)(G*1),S;k	S,N;M	N,N;T	ad;M	J,J;V	a9;M	S,S;T	ab;U	a9;ad:A	N,E;U	aa

TEXT ·Fn37347(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,$1;V	a0;A$12,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
A	l0+8(FP),E
M	E,E;V	a2;B	32(G),F;P$8,E;A$12,(F)(E*1)
O
a0:A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37345(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37346(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn3735(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;B	·_consts+384(SB),G;A$2671,(F)(G*1);B	·_consts+392(SB),G;A$2670,(F)(G*1);B	·_consts+400(SB),G;A$2672,(F)(G*1);B	·_consts+408(SB),G;A$2673,(F)(G*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn37373(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$8,F;H	8(I),J;A(J)(G*1),J;A(F)(G*1),F;M	J,J;V	a2;M	F,F;V	a1
B	E,m+0(FP)
A	J,N;R(N)(G*1),N;M	N,N;V	a0;AA	J;U	a5;a0:Q	G,G;U	a3;a1:A$1,E
A E,r0+16(FP)
O
a2:M	F,F;A$0,E;A$-1,F;v	F,E
A E,r0+16(FP)
O
a3:A	F,56a;A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	E,44a;A	56a,F;A	F,F
B	m+0(FP),E
d	32(E),F;R(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	44a,F;k	E,F;A	F,E
A E,r0+16(FP)
O
a4:AA	J;a5:A	F,S;R(G)(S*1),S;M	S,S;V	a8;K	N,S;V	a6;A	F,64a;A	S,68a;A	J,52a;A	N,60a;A	N,I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	E,48a
B	m+0(FP),E
A	68a,I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	48a,F;K	E,F;T	a7
B	m+0(FP),E
B	32(E),G;A	64a,F;A	52a,J;a6:A	J,N;R(G)(N*1),N;AA	F;M	N,N;T	a4;Q	G,G;U	a3;a7:
B	m+0(FP),E
A	60a,G;A	64a,F;U	a3;a8:A	N,G;U	a3

TEXT ·Fn37384(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	40(I),G;B(G)(F*1),G;A$4294967294,J;f	G,J;w	a0;A$1,F;U	a1;a0:H	32(I),G;B(G)(F*1),F;f	F,J;BF	CL;R	CL,F;a1:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn37395(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),G;M	G,G;y	a0;Q	F,F;U	a2;a0:B	·_consts+2672(SB),I;A(F)(I*1),I;K	I,G;AT	a1;Q	F,F;U	a2;a1:B	·_consts+2680(SB),I;H(I)(G*8),G;A	G,G;A(G)(F*1),F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn37400(SB),$0-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),N
c	AL,(E);f	N,$8;AJ	a0;B	32(E),G;A	I,J;A(G)(J*1),J;A	F,N;A	J,(G)(N*1);P$4,I;A(I)(G*1),I;P$4,F;A	I,(G)(F*1);A$8,E;U	a1;a0:B$-1,E;a1:
B E,r0+24(FP)
O

TEXT ·Fn37412(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;H	12(I),G;A(G)(F*1),G;M	G,G;V	a0;A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn37479(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),I
a0:A	I,G;A(G)(F*1),G;A	G,32a;H	8(I),G;A	G,36a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,G;A$0,(F)(G*1)
A	l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);A	32a,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O
a2:A$18,E
A E,r0+16(FP)
O

TEXT ·Fn37413(SB),$96-32
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);M	N,N;A$0,G;v	F,G;M	G,G;T	a1;K	I,$-8;V	a0;B	32(E),F;H	8(I),G;P$12,I;A$0,(F)(I*1);A	G,G;A$18,(F)(G*1);a0:B$-1,E
B E,r0+24(FP)
O
a1:
B	E,m+0(FP)
A	J,S;A	N,J;A	F,N;B$-1,F;B E,(Z);A I,8a;B F,16a;A N,24a;A J,28a;A S,32a;L ·gcasmFwdFn37418(SB);B 40a,E
B	m+0(FP),G
K	40(G),$0;V	a2;Q	E,E
B E,r0+24(FP)
O
a2:
B E,r0+24(FP)
O

TEXT ·Fn37428(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H-257(I),G;K	G,$3;AJ	a1;K	I,$1;V	a0;Q	F,F;U	a2;a0:M	F,F;A$23621,E;A$23620,F;v	F,E
A E,r0+16(FP)
O
a1:M	F,F;A$23623,F;A$23622,G;v	G,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn37429(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
C l2+24(FP),N
B	32(E),G;H	48(I),S;B(G)(S*1),S;H	8(I),J;f	S,F;AB	a0;A$18,F;U	a4;a0:H	64(I),S;A	N,Y;u$8,Y;A(S)(G*1),S;M	Y,Y;T	a1;B	F,W;AC$4,F;H(S)(F*1),X;H	4(X),X;A	X,X;A(X)(G*1),X;M	X,X;T	a5;U	a2;a1:B	F,W;a2:AC$4,W;H(S)(W*1),X;A	X,X;A(X)(G*1),X;M	X,X;T	a3;A$18,F;U	a4;a3:M	Y,Y;T	a5;H(S)(W*1),S;H	12(S),S;A	S,S;R(G)(S*1),S;Ad$0,S;AK	a5;A$23,F;a4:
B	E,m+0(FP)
A	J,60a;A	J,I;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37398(SB)
B	m+0(FP),E
B	32(E),G;A	60a,J
A	l2+24(FP),N
Q	X,X;a5:M	X,X;T	a6;Q	E,E
A E,r0+32(FP)
O
a6:H	48(X),S;A(G)(S*1),I;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37517(SB);C 24a,E
A E,r0+32(FP)
O

TEXT ·Fn37436(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
c	AL,(E);B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn37435(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a5;M	E,E;V	a4
A	l2+16(FP),F
M	F,F;T	a0;Q	F,F;U	a3;a0:A	E,72a;B	G,E;A$20,I;B E,(Z);A I,8a;L ·gcasmFwdFn38022(SB);C 16a,E;M	E,E;T	a1
B	m+0(FP),E
A	l4+24(FP),I
A$14,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37398(SB);A	72a,E
B	m+0(FP),G
Q	F,F;U	a3;a1:A	E,84a
A	l2+16(FP),I
AA	I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	84a,I;A	I,J;A	E,(G)(J*1);M	E,E;T	a2;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);A	72a,E
B	m+0(FP),G
Q	F,F;U	a3;a2:A	E,76a;B	G,88a;A	E,I
A	l2+16(FP),N
B	F,E;A	72a,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	84a,E;H	16(E),G;B	88a,J;A$0,(J)(G*1);H	8(E),G;B$0,(J)(G*1);H	4(E),G
A	l2+16(FP),S
AW	S,(J)(G*1);A	76a,G;P	S,G;A	G,G;n$0,(J)(G*1);A	72a,E
B	m+0(FP),G
A	84a,F;a3:A	F,80a;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);A	80a,E
A E,r0+32(FP)
O
a4:Q	E,E
A E,r0+32(FP)
O
a5:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn37459(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;R(F)(G*1),G;K	G,$1;T	a1;H	8(I),G;A(F)(G*1),F;K	F,$3;y	a0;A$4,E
A E,r0+16(FP)
O
a0:K	F,$7;A$0,E;A$2,F;Af	F,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn3746(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A(G)(F*1),E;M	E,E;T	a0;Q	E,E
A E,r0+16(FP)
O
a0:AI	E;A	E,(F)(G*1);A	I,G;P$12,I;A(I)(F*1),I;AN	I,E;P(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn37476(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),N
C l3+24(FP),J
c	AL,(E);A	F,I;B	N,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37948(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;y	a0;B	32(G),F;B	·_consts+160(SB),G;A(F)(G*1),G
A	l0+8(FP),I
M	I,I;V	a0;H	4(I),J;A	G,(F)(J*1);A	I,G;A$4,(F)(G*1);a0:NOTL	E;AG$31,E
A E,r0+32(FP)
O
a1:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn37498(SB),$88-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,S;A(G)(S*1),S;M	S,S;T	a0;H	36(I),S;A(G)(S*1),G;AI	G;K	G,$1;AB	a0
B	E,m+0(FP)
A	S,76a;Q	F,F;Q	N,N;A$10,J;B E,(Z);A I,8a;A F,12a;B N,16a;A J,24a;L ·gcasmFwdFn37455(SB);B 32a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),E;A	76a,F;A$0,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn3750(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	8(I),G;A(G)(F*1),J;M	J,J;T	a0;Q	E,E
A E,r0+16(FP)
O
a0:H-1(J),N;A	N,(F)(G*1);A	I,G;A(G)(F*1),G;H(G)(J*4),G;H-4(G),G;A	G,G;A(G)(F*1),E
A E,r0+16(FP)
O

TEXT ·Fn37511(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	16(I),F;B$-1,(E)(F*1);H	8(I),F;A$0,(E)(F*1);A	I,F;B$0,(E)(F*1);H	48(I),F;B$0,(E)(F*1);H	40(I),F;B$-1,(E)(F*1);H	24(I),F;B$0,(E)(F*1);H	32(I),F;B$0,(E)(F*1)
O

TEXT ·Fn37523(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	40(I),G;R(F)(G*1),J;K	J,$1;T	a1;H	36(I),J;A(J)(F*1),N;M	N,N;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	G,44a;A	J,40a;A	N,36a;A	N,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);A	36a,F;P$12,F
B	m+0(FP),E
d	32(E),F;A(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),F;A	44a,G
A	l0+8(FP),I
A	40a,J;a0:n$0,(F)(G*1);A$0,(F)(J*1);a1:H	20(I),G;A(G)(F*1),G;P$24,I;A	G,(F)(I*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn37578(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),N
C l3+24(FP),J
C l4+28(FP),S
c	AL,(E);M	J,J;V	a1
B	E,m+0(FP)
B	32(E),G;H	16(I),Y;A$23679,(G)(Y*1);H	4(I),Y;A$23680,(G)(Y*1);B E,(Z);A I,8a;A F,12a;B N,16a;A J,24a;A S,28a;L ·gcasmFwdFn37576(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+32(FP)
O
a0:
A E,r0+32(FP)
O
a1:A$11,E
A E,r0+32(FP)
O

TEXT ·Fn37579(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B l2+16(FP),N
c	AL,(E);f	N,$6;AJ	a0;B	32(E),G;H	2707(I),J;n$0,(G)(J*1);H	480(I),J;A	F,(G)(J*1);H	472(I),F;B	N,(G)(F*1);Q	E,E;U	a1;a0:A$10,E;a1:
A E,r0+24(FP)
O

TEXT ·Fn3760(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;A	I,G;B	G,48a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn3775(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),G;B	48a,J;A	E,(G)(J*1)
A	l0+8(FP),J
P$4,J;A	J,44a;A(J)(G*1),I;B	F,E;A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn3743(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;B	32(G),F;A	44a,J;A	E,(F)(J*1);B	G,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·Fn4330(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn37605(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A(F),F;K	F,$349525;AB	a0;A$1048576,G;U	a1;a0:A	F,G;AQ(G)(G*2),G;a1:P$-4096,F;K	F,$1610608641;B$-1,F;CMOVQCC	F,G;B	G,E
B E,r0+16(FP)
O

TEXT ·Fn37610(SB),$96-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);A$23697,J;A$4,S;A$5,Y;A$1,W;A	W,X;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;A X,36a;L ·gcasmFwdFn37606(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
A	G,G;A(F)(G*1),G;P$56,G;A(F)(G*1),G;A$0,(F)(G*1);a0:
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn37612(SB),$96-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);A$23697,J;A$4,S;A$5,Y;A$1,W;Q	X,X;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;A X,36a;L ·gcasmFwdFn37606(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;T	a0;B	32(G),F
A	l0+8(FP),G
A	G,G;A(F)(G*1),G;P$56,G;A(F)(G*1),G;A$0,(F)(G*1);a0:
A E,r0+24(FP)
O
a1:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn37638(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;T	a0;B$-1,F;U	a2;a0:B	32(E),F;A	I,G;A(F)(G*1),G;M	G,G;V	a1;B$-1,F;U	a2;a1:H	4(I),G;A(F)(G*1),F;P$-257,F;K	F,$-256;A$312,F;B$-1,G;CMOVQCS	G,F;a2:B	F,E
B E,r0+16(FP)
O

TEXT ·Fn3769(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
A	I,F;d	32(E),F;A(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn3759(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
P$4,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·Fn3777(SB)
B	m+0(FP),E
K	40(E),$0;V	a1;a0:
O
a1:B	32(E),G
A	l0+8(FP),J
H	12(J),S;A(S)(G*1),N;AC$2,N;M	N,N;V	a2;P$8,J;A(J)(G*1),I;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);a2:
O

TEXT ·Fn37766(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);K	F,$256;w	a0;B	32(E),F;A$29,E;U	a1;a0:
B	E,m+0(FP)
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37754(SB);C 16a,E;M	E,E;V	a2
B	m+0(FP),G
B	32(G),F;a1:d	·_consts+160(SB),F;A	E,(F);A$-1,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn3777(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a3
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;A	I,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn3774(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F
A	l0+8(FP),G
H	4(G),J;A(J)(F*1),J;M	J,J;V	a2;A	J,36a;A	J,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn3759(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),F;A	36a,E;P$4,E;B$0,(F)(E*1)
A	l0+8(FP),G
a2:H	8(G),E;A$0,(F)(E*1);a3:
O

TEXT ·Fn37781(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A	F,F;s$2,F;B	F,G;AZ$32,G;Al	G,G;V	a0;B	32(E),F;d	·_consts+160(SB),F;A$48,(F);Q	E,E
A E,r0+16(FP)
O
a0:B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38025(SB);C 16a,E
A E,r0+16(FP)
O

TEXT ·Fn3780(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn3779(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),J;H-4(E),S;A	S,S;A(J)(S*1),N;M	N,N;V	a0;A	E,52a;A	E,I;Q	F,F;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);A	52a,E;a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn37814(SB),$152-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;B(G)(J*1),E;B$-67908586878892801,J;d	E,J;B$-135817173789408001,N;f	N,J;AB	a6
A	F,l1+12(FP)
B	G,136a;B	E,80a;d$-951868800,E;A$86400,I;B E,(Z);B I,8a;L Hp400(SB);B 16a,E;B	E,72a;BA$86400,E,F;B	80a,G;BE	F,G;AQ-951868800(G),F;B	F,104a;BD$63,F;B	F,128a;d	F,E;B	E,96a;A$146097,I;B E,(Z);B I,8a;L Hp400(SB);B 16a,E;B	E,88a;BA$146097,E,F;B	96a,G;B	G,J;BE	F,G;B	G,112a;H	146097(G),F;B	128a,N;B	72a,S;AQ(S)(N*1),N;AQ	3(N),N;B	N,S;BD$63,N;B$5270498306774157605,E;B	G,I;Ak	S;BD$1,G;BE	N,G;AQ(G)(G*2),N;AQ(G)(N*2),G;BE	G,J;B	J,128a;Al	I,I;AO	F,I;A	I,60a;H-146096(I),F;A	I,G;AZ$1,G;A$3853287931,J;Ak	J,G;AZ$46,G;K	F,$36524;A$3,F;Au	F,G;A	G,56a;Ah$-36524,G,F;A	F,68a;H(F)(I*1),E;A	E,48a;A$1461,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	68a,F;A	60a,G;H(G)(F*1),F;H-36525(F),F;K	F,$1461;A$24,F;Au	F,E;A	E,52a;Ah$-1461,E,F;A	F,68a;A	48a,G;H(F)(G*1),E;A	E,44a;A$365,I;A E,(Z);A I,4a;L Hp347(SB);C 8a,E;A	68a,F;A	48a,G;H(G)(F*1),F;H-1460(F),F;K	F,$365;A$3,F;Au	F,E;Ah$-365,E,F;A	44a,G;H(F)(G*1),J;B	112a,N;Al	N,N;y	a0;B	88a,I;s$32,I;B$-4294967296,N;d	N,I;BD$32,I;U	a1;a0:B	88a,I;a1:M	E,E;V	a2;A	52a,N;A	56a,S;Q	Y,Y;U	a4;a2:A	52a,N;M	N,N;V	a3;A	56a,S;A$1,Y;U	a4;a3:A	56a,S;M	S,S;AU	R9B;R	R9B,Y;a4:K	J,$31;Am	a5;B	136a,W;A	J,X;Q	g,g;A$31,j;U	af;a5:A	J,W;Q	X,X;U	a9;a6:A$-1,E;a7:M	E,E;y	a8;B	·_consts+160(SB),F;A$61,(G)(F*1);Q	E,E
A E,r0+16(FP)
O
a8:H	40(F),I;A$26783640,(G)(I*1);H	32(F),I;B$0,(G)(I*1);A	F,E
A E,r0+16(FP)
O
a9:Ah$100,S,S;H(S)(N*4),N;P	E,N;BA$400,I,I;C	N,N;d	N,I;K	X,$9;BF	DIB;R	DIB,N;AQ(N)(I*1),S;AQ-2147483548(S),S;d	N,I;B$-4294967296,N;f	S,N;AK	aa;B	136a,S;A$-1,E;U	ad;aa:K	W,$306;y	ab;H(Y)(W*1),F;H	59(F),F;K	X,$9;U	ac;ab:H(F)(G*1),F;H-306(F),F;K	X,$9;ac:A$2,G;A$-10,N;Af	N,G
A	l1+12(FP),E
H	28(E),N;B	136a,S;A	F,(S)(N*1);H	24(E),F;H	12(E),N;AA	J;B	104a,Y;H	86400(Y),W;H	8(E),g;H	20(E),j;P$100,I;H	4(E),r;A	r,64a;H	16(E),r;P	X,G;A	E,X;B	X,120a;B	128a,X;d$3,X;H	7(X),E;Al	X,X;AO	E,X;A	X,(S)(F*1);A	J,(S)(N*1);Al	Y,Y;AO	W,Y;A	Y,F;A$2443359173,J;Ak	F,J;AZ$43,J;A	J,(S)(g*1);A	I,(S)(j*1);A$2290649225,I;Ak	I,F;AZ$37,F;Ah$60,F,J;k	J,Y;Ak	F,I;AZ$37,I;Ah$60,I,I;k	I,F;A	64a,I;A	F,(S)(I*1);A	G,(S)(r*1);B	120a,F;A	Y,(S)(F*1);Q	E,E;ad:
A	l1+12(FP),F
B	S,G;U	a7;ae:A	g,j;A	r,g;af:H	1(g),r;k	j,J;B	·_consts+2688(SB),j;P	j,g;d	W,g;AD(g),g;K	g,J;AY	ae;A	X,W;A	r,X;U	a9

TEXT ·Fn3782(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(I),S;A(S)(G*1),I;H-4(F),S;A	S,S;A(S)(G*1),N;H	4(I),G;A	F,J;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn3753(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F
A	l0+8(FP),G
P$8,G;AI(F)(G*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn37822(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
B	32(E),G;d	·_consts+560(SB),G;A(G),Y;M	Y,Y;T	a0;A$28255024,(G);A$28255024,Y;a0:
B	E,m+0(FP)
A	Y,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn37821(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:
A E,r0+24(FP)
O

TEXT ·Fn3786(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;M	F,F;V	a0
A	F,l1+12(FP)
A	N,l2+16(FP)
B	G,48a;A	N,J;A(G)(J*1),J;H	4(N),S;P(G)(S*1),J;A	F,N;A	I,F;A	J,I;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB)
A	l1+12(FP),F
B	48a,G
A	l2+16(FP),N
a0:H	4(N),I;P	F,(G)(I*1);Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn37904(SB),$0-12
D
B m+0(FP),E
B	32(E),F;d	·_consts+2696(SB),F;B(F),E;B$6364136223846793005,G;Ak	G,E;INCQ	E;B	E,(F);AZ$33,E
A E,r0+8(FP)
O

TEXT ·Fn37921(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
H	68(I),F;A	F,F;d	32(E),F;A$0,(F)
O

TEXT ·Fn37930(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;A(F)(G*1),J;H	8(I),N;A(F)(N*1),N;K	N,J;T	a1
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn37929(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:
A E,r0+16(FP)
O
a1:H	1(J),I;A	I,(F)(G*1);A	J,G;R(F)(G*1),E
A E,r0+16(FP)
O

TEXT ·Fn37952(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+2704(SB),G;A(F)(G*1),G;H	52(I),J;A	G,(F)(J*1);M	G,G;V	a0;P$48,G;A	I,(F)(G*1);a0:B	·_consts+2704(SB),G;A	I,(F)(G*1);A	I,E
A E,r0+16(FP)
O

TEXT ·Fn37954(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	G,60a;H-16(G),J;P$-4,G;d	32(E),G;A	J,80(E);A	F,(G);A	F,N;A	I,F;A$27963360,I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn38011(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	60a,E;A	E,80(G)
O

TEXT ·Fn37958(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
A	80(E),G;A	G,60a;H-16(G),S;P$-4,G;d	32(E),G;A	S,80(E);A	J,(G);B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37964(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn37959(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,60a;H-16(G),S;P$-4,G;d	32(E),G;A	S,80(E);A	N,(G);A	N,J;A	F,N;A$2147483647,F;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn37964(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+24(FP)
O
a0:A	60a,F;A	F,80(G)
A E,r0+24(FP)
O

TEXT ·Fn37993(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E;A	E,52a;H	1(E),I;A	I,60a
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn38022(SB);C 16a,E;M	E,E;V	a0;A	52a,G;K	G,$-1;V	a0;A	E,56a;A	E,I
A	l0+8(FP),F
A	60a,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	56a,E;a0:
A E,r0+16(FP)
O

TEXT ·Fn37995(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37982(SB);C 24a,E
A	l0+8(FP),G
A	E,J;k	G,E;M	J,J
A	l2+16(FP),J
A	J,S;v	E,J;K	S,J;V	ad;k	J,S;H(J)(G*1),F;M	S,S;V	ac
A	l1+12(FP),N
A	F,Y;Q	N,F
B	m+0(FP),E
B	32(E),W;H-1(S),X;M$3,F;T	ai;M$3,N;V	a0;K	S,$1;T	a1;a0:K	S,$1;AF	DL;R	DL,G;U	ab;a1:A	N,F;R(W)(F*1),F;A	Y,g;n	CL,(W)(g*1);M	F,F;V	ak;H	1(N),F;H(J)(G*1),Y;H	1(Y),Y;H-2(S),X;K	S,$2;AF	R12B;R	R12B,g;M$3,F;T	a2;A	g,G;A	F,N;U	ab;a2:K	S,$2;T	a3;A	g,G;A	F,N;U	ab;a3:A	F,g;R(W)(g*1),g;A	Y,j;n	R12B,(W)(j*1);M	g,g;T	a4;A	F,N;U	ak;a4:H	2(N),F;H(J)(G*1),Y;H	2(Y),Y;H-3(S),X;K	S,$3;AF	R12B;R	R12B,g;M$3,F;T	a5;A	g,G;A	F,N;U	ab;a5:K	S,$3;T	a6;A	g,G;A	F,N;U	ab;a6:A	F,g;R(W)(g*1),g;A	Y,j;n	R12B,(W)(j*1);M	g,g;T	a7;A	F,N;U	ak;a7:H	3(N),F;H(J)(G*1),Y;H	3(Y),Y;H-4(S),X;K	S,$4;AF	R12B;R	R12B,g;M$3,F;T	a8;A	g,G;A	F,N;U	ab;a8:K	S,$4;T	a9;A	g,G;A	F,N;U	ab;a9:A	F,g;R(W)(g*1),g;A	Y,j;n	R12B,(W)(j*1);M	g,g;T	aa;A	F,N;U	ak;aa:H-5(S),X;H(J)(G*1),Y;H	4(Y),Y;H	4(N),F;K	S,$5;AF	DL;R	DL,g;A	g,G;A	F,N;ab:M	G,G;V	af;A	N,F;R(W)(F*1),F;M	F,F;V	ai;K	X,$4;AJ	ai;U	ah;ac:
A	l1+12(FP),E
U	ae;ad:
B	m+0(FP),E
A	l1+12(FP),I
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
O
ae:A	E,I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
O
af:A	Y,F;n$0,(W)(F*1);A	N,E;U	ae;ag:A	J,N;A	G,Y;A	F,X;ah:A	N,F;A(W)(F*1),F;H-16843008(F),G;Ag	G;AR	F,G;u$-2139062144,G;K	G,$-2139062144;T	ak;A	Y,G;A	F,(W)(G*1);H-4(X),F;H	4(Y),G;H	4(N),J;K	F,$3;AB	ag;A	F,X;A	J,N;A	G,Y;ai:M	X,X;T	ak;U	af;aj:AI	X;A	G,N;A	F,Y;ak:A	N,F;R(W)(F*1),F;A	Y,G;n	CL,(W)(G*1);M	F,F;V	af;H	1(Y),F;H	1(N),G;K	X,$1;T	aj;A	F,Y;A	G,N;U	af

TEXT ·Fn3815(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	164(I),J;A	J,60a;A$12,(G)(J*1);A$21370726,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn3910(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;T	a0;B	32(G),E
A	l0+8(FP),F
P$160,F;n$0,(E)(F*1);A	60a,F;A$2,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn3832(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	40(I),G;A(E)(G*1),J;M	J,J;V	a0;H	44(J),N;A	F,(E)(N*1);a0:H	40(F),N;A	J,(E)(N*1);H	44(F),J;A	I,(E)(J*1);A	F,(E)(G*1)
O

TEXT ·Fn3936(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
H	64(I),F;d	32(E),F;A(F),F;A	F,40a;B E,(Z);A I,8a;L ·gcasmFwdFn3941(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;A	40a,F;M	F,F;V	a0;B	32(E),G;U	a2;a0:Q	E,E
A E,r0+16(FP)
O
a1:B	32(E),G;a2:H	68(F),J;A(G)(J*1),G;A	G,44a;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn3920(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a3;A	44a,F;M	F,F;T	a1;U	a0;a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn4029(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;A	F,F;A(G)(F*1),I;A	I,J;AQ(G)(J*1),N;AD(N),N;AA	I;A	I,(G)(F*1);R(G)(J*1),E;A	E,F;AR$63232,F;M	N,N;AO	F,E
A E,r0+24(FP)
O

TEXT ·Fn405(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,68a;H-16(G),W;P$-4,G;d	32(E),G;A	W,80(E);A	N,(G);A	N,J;Q	S,S;A	S,Y;A	F,N;A	I,F;A	S,I;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn421(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	68a,E;A	E,80(G)
O

TEXT ·Fn409(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;B	·_consts+16(SB),G;R(F)(G*1),G;M	G,G;T	a0;B	·_consts+24(SB),G;A$0,(F)(G*1);B	·_consts+32(SB),G;A$172,(F)(G*1);B	·_consts+40(SB),G;A$173,(F)(G*1);B	·_consts+48(SB),G;A$174,(F)(G*1);a0:B	·_consts+56(SB),G;n$0,(F)(G*1);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn412(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;H	28(I),F;B$0,(E)(F*1);H	24(I),F;A$0,(E)(F*1);H	16(I),F;A$0,(E)(F*1);H	8(I),F;A$0,(E)(F*1);H	36(I),F;B$0,(E)(F*1);H	44(I),F;A$0,(E)(F*1)
O

TEXT ·Fn4121(SB),$104-20
D
B m+0(FP),E
C l0+8(FP),I
H	84(I),G;d	32(E),G;A(G),I;A$124,F;B E,(Z);A I,8a;A F,12a;L ·Fn3780(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a2;A	E,92a;A	E,I
A	l0+8(FP),F
A$2750,N;A$2751,J;A$2752,S;Q	Y,Y;A	Y,W;B	G,E;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;A W,32a;L ·gcasmFwdFn3931(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	92a,E;a2:
A E,r0+16(FP)
O

TEXT ·Fn4124(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
H	84(I),G;d	32(E),G;A(G),I;A$72,F;B E,(Z);A I,8a;A F,12a;L ·Fn3780(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	52(E),G;A$16,(F)(G*1);H	44(E),G;A$10,(F)(G*1)
A	l0+8(FP),G
P$16,G;A(F)(G*1),G;H	16(E),I;A	G,(F)(I*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn4125(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
H	84(I),G;d	32(E),G;A(G),I;A$96,F;B E,(Z);A I,8a;A F,12a;L ·Fn3780(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	44(E),G;A$1,(F)(G*1)
A	l0+8(FP),G
H	16(G),I;A(F)(I*1),I;H	16(E),J;K	G,I;Aa	G,I;A	I,(F)(J*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn4134(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
H	84(I),G;d	32(E),G;A(G),I;A$92,F;B E,(Z);A I,8a;A F,12a;L ·Fn3780(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),F;H	44(E),G;A$1,(F)(G*1)
A	l0+8(FP),G
H	16(G),I;A(F)(I*1),I;H	16(E),J;K	G,I;Aa	G,I;A	I,(F)(J*1);a0:
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn4142(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	4(I),J;A(G)(J*1),J;K	J,$165;V	a0;Q	F,F;U	a2;a0:H	12(I),J;A(G)(J*1),J;K	J,$2;T	a1;A	F,F;A	I,(G)(F*1);a1:AU	CL;R	CL,F;a2:A	F,E
A E,r0+16(FP)
O

TEXT ·Fn4147(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a2
B	E,m+0(FP)
A	I,l0+8(FP)
B	32(E),F;A	I,G;B	G,48a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn4157(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),G;B	48a,J;A	E,(G)(J*1)
A	l0+8(FP),J
P$4,J;A	J,44a;A(J)(G*1),I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn4261(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),G;A	44a,J;A	E,(G)(J*1);B	F,E
A	l0+8(FP),I
B E,(Z);A I,8a;L ·Fn4330(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O
a2:
O

TEXT ·Fn4264(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	60(I),G;A(F)(G*1),J;M	J,J;T	a0;A$16,(F)(G*1);a0:H	16(I),G;A(G)(F*1),G;P$8,G;A$0,(F)(G*1);H	4(I),G;A(G)(F*1),G;P$144,G;A$3,(F)(G*1);A$1,E
A E,r0+16(FP)
O

TEXT ·Fn4327(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+392(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn4328(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+384(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn4329(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+400(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn4330(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+408(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty4(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F);Q	E,E
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn4337(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a3
B	E,m+0(FP)
B	32(E),G;H	12(I),J;A(G)(J*1),G;M	G,G;V	a0
A	I,l0+8(FP)
A	F,l1+12(FP)
A	J,44a;A	G,I;B E,(Z);A I,8a;L ·Fn4330(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),G;A	44a,J;A	E,(G)(J*1);B	F,E
A	l1+12(FP),F
A	l0+8(FP),I
a0:M	F,F;V	a1;B E,(Z);A I,8a;L ·Fn4330(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a2;A	E,I;a1:A	I,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn440(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(J)(G*1),J;M	J,J;T	a1;B	·_consts+64(SB),J;A(J)(G*1),J;M	J,J;V	a0;A$27964156,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11609(SB)
B	m+0(FP),G
K	40(G),$0;T	a2
O
a0:H	8(F),E;A$1,(G)(E*1)
O
a1:B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a3;a2:
O
a3:
O

TEXT ·Fn4451(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	9(I),G;R(F)(G*1),G;M	G,G;V	a0;A	I,G;A(F)(G*1),J;A(J)(F*1),N;H-1(N),S;A	S,(F)(J*1);K	N,$1;T	a0
B	E,m+0(FP)
A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn4518(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$28,I;A(G)(I*1),I;M	I,I;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:B	·_consts+416(SB),E;A(G)(E*1),E;P$92,E;A(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn462(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),F;A	F,40a;H-16(F),J;A	J,80(E);H-4(F),J;A	J,44a;A$0,(G)(J*1);P$-4,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn459(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:B	32(G),F;A	44a,I;A(F)(I*1),E;A	40a,F;A	F,80(G)
A E,r0+16(FP)
O

TEXT ·Fn4747(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	24(F),N;H	16(F),S;d	J,S;C(S),S;B	64(E),Y;A(J)(N*1),F;f	Y,S;w	a3;B	56(E),J;s$4,S;B(J)(S*1),N;B	8(J)(S*1),G;B	Ty2(SB),J;f	N,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	N,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn4860(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
H	16(F),G;d	32(E),G;K(G),$0;V	a0
B	E,m+0(FP)
H	20(F),I;A$8508919,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;V	a0
B	m+0(FP),E
Q	I,I;A$8192,F;A$8595235,N;A	I,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;a0:A$-1,E
A E,r0+32(FP)
O
a1:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn4885(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),I;A	I,48a;H-16(I),F;A	F,80(E);P$-4,I;A	I,52a;B E,(Z);A I,8a;L ·gcasmFwdFn4889(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	48a,J;P$-4,J;A(G)(J*1),N
A	l0+8(FP),I
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn4891(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	52a,I;B E,(Z);A I,8a;L ·Fn4890(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	48a,E;A	E,80(F)
O

TEXT ·Fn4890(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+424(SB),G;A(G)(F*1),J;H-1(J),N;A	N,(F)(G*1);K	J,$1;T	a0
B	E,m+0(FP)
A	I,G;B	G,32a;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;B	32a,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn11459(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn5021(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	N,N;V	a0;A$-1,E;U	a1;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A$8192,I;A$9041281,F;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13870(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),F
A	l1+12(FP),G
H	8(G),I;A$4,(F)(I*1);A	G,G;B$101009,(F)(G*1);Q	E,E;a1:
A E,r0+24(FP)
O
a2:Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn5089(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	J,52a;P$-16,J;A	J,G;d	32(E),G;A	J,80(E);A	N,(G);A$8635152,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn5024(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn5104(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);H	8(I),N;A(J)(N*1),N;P$12,N;d	N,J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;A$1,F;L	J
B	m+0(FP),J
K	40(J),$0;V	a1
O
a1:P$32,80(J)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn5129(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
B	32(E),G;P$20,F;U	a1;a0:A	I,F;a1:H	1(F),I;A	F,J;d	G,J;AD(J),J;R	SIB,N;K	N,$32;T	a2;A	I,F;U	a1;a2:H-14(J),S;K	S,$-6;AB	a0;K	N,$43;T	a3;A$1,E;U	a4;a3:K	N,$45;T	a5;Q	E,E;a4:A	I,N;d	G,N;AD(N),J;U	a6;a5:A	F,I;A$1,E;a6:H-48(J),F;K	F,$9;AB	a7;AA	I;Q	J,J;U	ac;a7:Q	F,F;a8:B	F,I;NEGQ	F;M	E,E;CMOVQNE	F,I;f	I,$65535;AB	a9;B	·_consts+432(SB),F;AW	I,(G)(F*1);Q	E,E;U	aa;a9:A$-1,E;aa:
A E,r0+32(FP)
O
ab:AA	I;A	N,F;ac:d	J,J;AQ(J)(J*4),J;A	I,N;d	G,N;AD(N),N;P$-48,N;A	F,F;BE	F,J;K	N,$10;AJ	ab;B	J,F;U	a8

TEXT ·Fn5162(SB),$64-12
D
B m+0(FP),E
B E,(Z);L ·gcasmFwdFn11451(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,52a;A	E,I;A$360,N;B	F,E;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);A	52a,I;P$160,I
B	m+0(FP),E
Q	F,F;A$3882,N;A	F,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn13253(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	52a,I;P$216,I;Q	F,F;A$3883,N;A	F,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn13253(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+8(FP)
O
a1:A	52a,E
A E,r0+8(FP)
O

TEXT ·Fn5203(SB),$40-8
D
B m+0(FP),E
B	32(E),F;d	·_consts+440(SB),F;A(F),I;M	I,I;V	a0
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;d	·_consts+440(SB),F;A(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),E;d	·_consts+440(SB),E;A$0,(E);a0:
O
a1:
O

TEXT ·Fn5222(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;d	·_consts+448(SB),G;A(G),J;H	7(F),S;u$-8,S;P	J,S;A	S,(G);M	F,F;V	a0;A	J,52a;A	F,N;A	I,F;A	J,I;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp3(SB);A	52a,J;a0:A	J,E
A E,r0+16(FP)
O

TEXT ·Fn5226(SB),$88-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),N;A	N,76a;H-16(N),J;A	J,80(E);H-8(N),S;A$13,(G)(S*1);A	J,S;A	F,(G)(S*1);A	I,F;ROLQ$61,F;A$27990280,I;A	J,N;B E,(Z);A I,8a;B F,16a;A N,24a;L ·gcasmFwdFn13300(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	76a,E;A	E,80(G)
O

TEXT ·Fn5231(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;B	·_consts+456(SB),G;q(F)(G*1),X0;B	·_consts+464(SB),G;A(F)(G*1),G;P$12,G;A(F)(G*1),G;B	·_consts+472(SB),J;B(F)(J*1),F;AV	X1,X1;Ar	G,X1;AV	X2,X2;Ar	F,X2;Av	X2,X1;AE	X0,X1;AJ	a0
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn5232(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O

TEXT ·Fn5252(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	I,G;d	32(E),G;A(G),I;A$8958481,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E;M	E,E;T	a0
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
H	40(G),I;A$0,(F)(I*1);H	28(G),I;B$0,(F)(I*1);P$20,G;A$0,(F)(G*1);a0:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn5254(SB),$56-8
D
B m+0(FP),E
B	32(E),G;B	·_consts+480(SB),J;A(J)(G*1),I;M	I,I;V	a0;B	·_consts+488(SB),J;A(J)(G*1),N;M	N,N;V	a0;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L Hp5(SB);a0:
O

TEXT ·Fn5286(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8466630,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn5451(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);M	F,F;V	a0;A	F,G;U	a1;a0:A	F,G;A	I,F;a1:B	32(E),J;H	4(F),S;A(S)(J*1),S;M	G,G;V	a2;A$12,F;U	a3;a2:A$8,F;a3:H(S)(F*1),G;H	8(G),G;A	G,G;A(G)(J*1),G;M	G,G;V	a4
B	E,m+0(FP)
A	N,l2+16(FP)
A	S,48a;A	F,52a;A	G,F;A	N,I;B E,(Z);A I,8a;B F,16a;L ·Fn11565(SB)
B	m+0(FP),E
K	40(E),$0;T	a5;B	32(E),G;A	52a,J;A	48a,N;H(N)(J*1),J;H	12(J),J;A	J,J;A(J)(G*1),F
A	l2+16(FP),I
B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11571(SB)
B	m+0(FP),G
K	40(G),$0;T	a5;a4:
O
a5:
O

TEXT ·Fn5545(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	4(I),Y;A(G)(Y*1),Y;A(G)(Y*1),I;A$9192587,F;Q	N,N;A	N,J;A	J,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn22904(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a2;A	E,76a;B	G,E
A	l0+8(FP),I
Q	F,F;A$9124219,N;A$277,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn5529(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	76a,F;M	F,F;a2:AU	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn5546(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	4(I),Y;A(G)(Y*1),Y;A(G)(Y*1),I;A$9269103,F;Q	N,N;A	N,J;A	J,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn22904(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a2;A	E,76a;B	G,E
A	l0+8(FP),I
Q	F,F;A$9124219,N;A$288,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn5529(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:A	76a,F;M	F,F;a2:AU	CL;R	CL,E
A E,r0+16(FP)
O

TEXT ·Fn5706(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	24(I),J;A(J)(G*1),I;H	20(I),J;H	16(I),S;H	24(F),Y;A(Y)(G*1),F;H	20(F),Y;H	16(F),W;A(S)(G*1),S;A(W)(G*1),N;K	Y,J;T	a0;Q	E,E;U	a1;a0:A	S,60a;A	N,56a;K	N,S;A	N,G;Af	S,G;A	J,I;A	Y,F;A	G,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn37983(SB);C 24a,E;M	E,E;T	a1;A	56a,F;A	60a,G;K	F,G;BF	CL;BB	DL;R	CL,F;R	DL,E;k	F,E;a1:M	E,E;Aq	CL;SETLT	DL;R	DL,G;R	CL,E;k	G,E
A E,r0+16(FP)
O

TEXT ·Fn571(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),J;A	96(E),S;A	J,Y;k	S,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:H-32(Y),J;A	J,80(E);B	64(E),J;C	I,S;f	J,S;w	a3;B	56(E),J;s$4,S;B(J)(S*1),Y;B	8(J)(S*1),G;B	Ty2(SB),I;f	Y,I;T	a2
B	E,m+0(FP)
B(G),J;A	F,I;A	N,F;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+24(FP)
O
a1:P$32,80(J)
A E,r0+24(FP)
O
a2:B	Y,E;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn5742(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;H	28(I),G;A(F)(G*1),G;M	G,G;T	a1;B	·_consts+496(SB),E;R(F)(E*1),E;M	E,E;T	a0;B	·_consts+504(SB),E;B$0,(F)(E*1);a0:B	·_consts+512(SB),E;n$1,(F)(E*1)
O
a1:
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a2
O
a2:
O

TEXT ·Fn5822(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,I;A(G)(I*1),I;P$268,I;z(G)(I*1),J;Ad$7,J;AJ	a0;A	F,F;R(G)(F*1),F;u$65403,J;M	F,F;A$4,F;A$0,E;v	E,F;AR	F,J;AW	J,(G)(I*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn5861(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),G;H	269(I),J;R(G)(J*1),J;Ad$0,J;AK	a0;B	·_consts+520(SB),J;H	264(I),S;A(S)(G*1),S;H(S)(S*2),S;AC$2,S;P(G)(J*1),S;U	a1;a0:H	220(I),S;a1:
B	E,m+0(FP)
A	S,J;A(J)(G*1),I;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn11211(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;Q	E,E
A E,r0+24(FP)
O
a2:
A E,r0+24(FP)
O

TEXT ·Fn590(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19043(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;T	a1;B	32(G),J;B	·_consts+72(SB),S;A(S)(J*1),I;B	·_consts+80(SB),S;A(S)(J*1),N;B	G,E
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18003(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A E,r0+16(FP)
O

TEXT ·Fn5912(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8466854,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn593(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$2,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn19043(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;T	a1;B	32(G),J;B	·_consts+72(SB),S;A(S)(J*1),I;B	·_consts+80(SB),S;A(S)(J*1),N;B	G,E
A	l0+8(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn18049(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:
A E,r0+16(FP)
O

TEXT ·Fn5971(SB),$88-40
D
B m+0(FP),E
C l0+8(FP),I
B l1+16(FP),F
B l2+24(FP),N
B	32(E),G;A	80(E),J;A	J,72a;H-16(J),S;A	S,80(E);H-8(J),S;A	S,76a;B$0,(G)(S*1);H-8(J),G;B	F,I;B	N,F;A	G,N;B E,(Z);B I,8a;B F,16a;A N,24a;L ·gcasmFwdFn5952(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
B E,r0+32(FP)
O
a0:B	32(G),F;A	76a,I;B(F)(I*1),E;A	72a,F;A	F,80(G)
B E,r0+32(FP)
O

TEXT ·Fn5987(SB),$24-12
D
B m+0(FP),E
B	32(E),F;B	·_consts+528(SB),G;R(F)(G*1),G;M	G,G;T	a0
B	E,m+0(FP)
B	·_consts+536(SB),G;A$0,(F)(G*1);B E,(Z);L ·gcasmFwdFn5958(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),F;d	·_consts+528(SB),F;n$1,(F);a0:A$27992992,E
A E,r0+8(FP)
O
a1:Q	E,E
A E,r0+8(FP)
O

TEXT ·Fn6054(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);A I,8a;L ·gcasmFwdFn13600(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),J
P$-8,J;A	J,J;A(J)(G*1),I;M	I,I;V	a1;B	J,56a;Q	F,F;A$1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn6490(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),F;B	56a,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn6596(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn612(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+88(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty0(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),F;L	F
B	m+0(FP),F
K	40(F),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(F)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn614(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),J;A	96(E),N;A	J,S;k	N,J;K	J,$65536;y	a0;L Hp35(SB);U	a4;a0:B	32(E),J;H-32(S),N;A	N,80(E);d	·_consts+96(SB),J;C(J),J;B	64(E),N;f	N,J;w	a3;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty2(SB),J;f	S,J;T	a2
B	E,m+0(FP)
B(G),J;L	J
B	m+0(FP),J
K	40(J),$0;V	a1;Q	E,E
A E,r0+16(FP)
O
a1:P$32,80(J)
A E,r0+16(FP)
O
a2:B	S,E;B	J,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn640(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);C	N,G;C	F,F;Ak	F,G;A$4294967295,F;f	F,G;Am	a0;B	32(E),F;A	I,I;A	G,(F)(I*1);a0:SETLT	CL;R	CL,E
A E,r0+24(FP)
O

TEXT ·Fn6530(SB),$40-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
A	80(E),Y;A	96(E),W;A	Y,X;k	W,Y;K	Y,$65536;y	a0;L Hp35(SB);U	a4;a0:H-32(X),Y;A	Y,80(E);B	64(E),Y;C	S,W;f	Y,W;w	a3;B	56(E),Y;s$4,W;B(Y)(W*1),X;B	8(Y)(W*1),G;B	Ty16(SB),Y;f	X,Y;T	a2
B	E,m+0(FP)
B(G),Y;L	Y
B	m+0(FP),Y
K	40(Y),$0;V	a1;Q	E,E
A E,r0+32(FP)
O
a1:P$32,80(Y)
A E,r0+32(FP)
O
a2:B	X,E;B	Y,I;B	Ty1(SB),F;L	Tsig(SB);a3:L	Tbnd(SB);a4:l	E,E;U	a4

TEXT ·Fn6555(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H	8(I),J;R(G)(J*1),J;K	J,$6;V	a0;K	J,$7;T	a2;A	I,J;A(G)(J*1),I;A$4918,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13318(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;Q	E,E
A E,r0+16(FP)
O
a0:B E,(Z);A I,8a;L ·gcasmFwdFn13642(SB)
B	m+0(FP),F
K	40(F),$0;V	a2;a1:Q	E,E
A E,r0+16(FP)
O
a2:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn6603(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,E;M	E,E;V	a3
B	m+0(FP),F
B	32(F),G;H	8(E),J;R(G)(J*1),J;K	J,$5;T	a0;A	E,E;q(G)(E*1),X0;U	a1;a0:A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn13654(SB);q 16a,X0
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),G;a1:
A	l3+20(FP),E
A	E,E;q	X0,(G)(E*1);U	a3;a2:
O
a3:
O

TEXT ·Fn6607(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,E;M	E,E;V	a3
B	m+0(FP),G
B	32(G),J;H	8(E),N;R(J)(N*1),N;K	N,$4;T	a0;A	E,E;B(J)(E*1),E;U	a1;a0:A	E,I;Q	F,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),J;a1:
A	l3+20(FP),F
A	F,F;B	E,(J)(F*1);U	a3;a2:
O
a3:
O

TEXT ·Fn6608(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,E;M	E,E;V	a3
B	m+0(FP),G
B	32(G),J;H	8(E),N;R(J)(N*1),N;K	N,$4;T	a0;A	E,E;B(J)(E*1),E;U	a1;a0:A	E,I;Q	F,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),J;a1:
A	l3+20(FP),F
A	F,F;A	E,(J)(F*1);U	a3;a2:
O
a3:
O

TEXT ·Fn6701(SB),$88-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);B E,(Z);L ·gcasmFwdFn11435(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,76a;B	32(F),G;H	8(E),W;A$3,(G)(W*1)
A	l0+8(FP),I
A$9194607,N;A$4,J;A	E,S;A$4983,Y;B	F,E
A	l1+12(FP),F
B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn6702(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a0;K	E,$-1;T	a2;B	G,E;A	76a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:B	32(F),E
A	l1+12(FP),F
P$8,F;A$2,(E)(F*1);a2:
O

TEXT ·Fn694(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn691(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),F
A	l1+12(FP),G
M	G,G;V	a2;M	E,E;V	a0;H	16(E),I;A(I)(F*1),I;U	a1;a0:Q	I,I;a1:A	G,G;A	I,(F)(G*1);a2:M	E,E;T	a3;Q	E,E
A E,r0+16(FP)
O
a3:A	E,G;A(F)(G*1),E
A E,r0+16(FP)
O
a4:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn7049(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;H-8(I),J;A	J,J;A(J)(G*1),G;M	G,G;V	a0
A	I,l0+8(FP)
B	J,56a;A	G,I;Q	F,F;A$1,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn6490(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),F;B	56a,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn6596(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),I
a0:B E,(Z);A I,8a;L ·gcasmFwdFn13600(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a1:
O

TEXT ·Fn7151(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	80(E),N;A	N,60a;H-16(N),J;A	J,80(E);H	28(I),S;A(G)(S*1),I;A	J,S;H-1(N),Y;A	Y,(G)(S*1);A$9140555,F;A	J,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·Fn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	60a,E;A	E,80(G)
O

TEXT ·Fn7341(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8724577,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn739(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn13426(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),F;B	·_consts+104(SB),G;A(G)(F*1),G;M	G,G;V	a0;B	·_consts+112(SB),I;A(I)(F*1),I;P$36,G;A	I,(F)(G*1);a0:Q	E,E
A E,r0+32(FP)
O
a1:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn7392(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$28,I;A(I)(G*1),I;M	I,I;T	a2;B	·_consts+544(SB),I;A(I)(G*1),I;K	I,$2;V	a0;A$2,E;U	a1;a0:
A	F,l1+12(FP)
B E,(Z);L ·gcasmFwdFn7368(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a3;B	32(F),G;M	E,E;A$3,E;A$2,F;v	F,E
A	l1+12(FP),F
a1:P$8,F;A	E,(G)(F*1)
O
a2:B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a4;a3:
O
a4:
O

TEXT ·Fn740(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;A Y,28a;L ·gcasmFwdFn13426(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),F;B	·_consts+104(SB),G;A(G)(F*1),G;M	G,G;V	a0;B	·_consts+120(SB),I;A(I)(F*1),I;P$40,G;A	I,(F)(G*1);a0:Q	E,E
A E,r0+32(FP)
O
a1:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn7408(SB),$64-8
D
B m+0(FP),E
A$9190769,I;A$38,F;A$1,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn11072(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A$8896590,I;A$50,F;A$1,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn11072(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A$8958494,I;A$16,F;A$1,N;A	N,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn11072(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn7452(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8466457,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn7459(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),J;A(G)(J*1),I;A$1,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn7460(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:B	32(G),F
A	l1+12(FP),G
H	8(G),I;A$775,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn7620(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),I;A	I,36a;A	I,G;A(G)(F*1),G;M	G,G;V	a0;A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),F;A	36a,I;a0:H	4(I),G;A(G)(F*1),F;M	F,F;V	a1;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A	36a,I;a1:B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a2
O
a2:
O

TEXT ·Fn7629(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),I;A	I,36a;A	I,G;A(G)(F*1),G;M	G,G;V	a0;A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,I;a0:H	4(I),G;A(G)(F*1),F;M	F,F;V	a1;A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,I;a1:B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O

TEXT ·Fn763(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
B	32(E),F;H	4(I),G;A(G)(F*1),G;P$8,G;A(G)(F*1),F;A	F,68a;B E,(Z);A I,8a;L ·gcasmFwdFn23011(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),G;H	16(E),Y;INCQ(G)(Y*1);A	68a,I;P$32,I;B	F,E
A	l1+12(FP),F
A	l2+16(FP),N
A	l0+8(FP),J
A$1,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn761(SB)
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn7768(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8467272,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn7769(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;K	I,$-10001;AT	a1;H	10001(I),F;Ag	F;K	F,$3;AB	a0;B	·_consts+552(SB),I;H(I)(F*4),F;A	F,F;A(G)(F*1),F;U	a4;a0:A$8646096,F;U	a4;a1:B	·_consts+560(SB),J;A(J)(G*1),N;M	N,N;T	a2;A$28255024,(G)(J*1);A$28255024,N;a2:K	I,$76;w	a3;Q	I,I;a3:B	·_consts+568(SB),J;H(J)(I*2),J;A	J,J;z(G)(J*1),I;H	20(N),J;A(J)(G*1),F;P$26781896,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37851(SB);C 16a,E;A	E,F;a4:M	F,F;A$9844351,E;v	F,E
A E,r0+16(FP)
O

TEXT ·Fn7818(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,68a;H-16(G),Y;P$-4,G;d	32(E),G;A	Y,80(E);A	N,(G);H	56(I),G;H	72(I),Y;A	G,I;A	F,J;A	N,S;A	Y,F;A$8661596,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn7819(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	68a,E;A	E,80(G)
O

TEXT ·Fn7834(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	80(E),G;A	G,68a;H-16(G),Y;P$-4,G;d	32(E),G;A	Y,80(E);A	N,(G);H	56(I),G;H	72(I),Y;A	G,I;A	F,J;A	N,S;A	Y,F;A$8876484,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn7819(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	68a,E;A	E,80(G)
O

TEXT ·Fn7873(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),N;A	N,52a;P$-16,N;A	N,80(E);H	16(I),J;A(J)(G*1),J;P$4,J;A(J)(G*1),J;A	N,S;P$20,J;A	J,(G)(S*1);Q	I,I;A$9085315,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	52a,F;A	F,80(G);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn7875(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),N;A	N,52a;P$-16,N;A	N,80(E);H	16(I),J;A(J)(G*1),J;P$4,J;A(J)(G*1),J;A	N,S;P$20,J;A	J,(G)(S*1);Q	I,I;A$9085472,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	52a,F;A	F,80(G);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn7876(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),N;A	N,52a;P$-16,N;A	N,80(E);H	16(I),J;A(J)(G*1),J;P$4,J;A(J)(G*1),J;A	N,S;P$20,J;A	J,(G)(S*1);Q	I,I;A$9085234,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	52a,F;A	F,80(G);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn7877(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	80(E),N;A	N,52a;P$-16,N;A	N,80(E);H	16(I),J;A(J)(G*1),J;P$4,J;A(J)(G*1),J;A	N,S;P$20,J;A	J,(G)(S*1);Q	I,I;A$9085391,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a0;Q	E,E
A E,r0+16(FP)
O
a0:A	52a,F;A	F,80(G);Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn800(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;A	I,G;A(G)(F*1),G;M	G,G;V	a0;H	8(G),J;R(F)(J*1),N;K	N,$1;T	a0
B	E,m+0(FP)
A	J,44a;A	G,G;A(G)(F*1),I;B E,(Z);A I,8a;L ·gcasmFwdFn22907(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),E;A	44a,F;n$0,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn8052(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),F;A(F)(G*1),I;P$-56,I;B E,(Z);A I,8a;L ·gcasmFwdFn8039(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G;A	E,J;A(J)(G*1),I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn13279(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$775,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn8057(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-32,E;A	E,E;z(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8060(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),J;A(J)(G*1),F;H-4(F),J;A	J,J;A(J)(G*1),I;Q	N,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn8061(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:B	32(G),F
A	l1+12(FP),G
H	8(G),I;A$776,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn8062(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),F;A(G)(F*1),I;P$-56,I;B E,(Z);A I,8a;L ·gcasmFwdFn8063(SB);B 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
H	8(G),I;A$4,(F)(I*1);A	G,G;B	E,(F)(G*1)
O

TEXT ·Fn8082(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	16(I),F;d	32(E),F;A(F),I;P$-56,I;A	I,44a;B E,(Z);A I,8a;L ·gcasmFwdFn8039(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G
A	l0+8(FP),J
P$28,J;A(G)(J*1),J;M	J,J;V	a0;B	F,E;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:A	E,J;A(G)(J*1),G;B	F,E;A	44a,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn8079(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn8159(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-4144,E;A	E,E;B(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;u$32752,E;B	E,(G)(F*1)
O

TEXT ·Fn8179(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-4088,E;A	E,E;B(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8182(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-4144,E;A	E,E;B(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;u$15,E;B	E,(G)(F*1)
O

TEXT ·Fn8184(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-4092,E;A	E,E;A(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8225(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-24,E;A	E,E;A(G)(E*1),E;P$8,E;d	G,E;C(E),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8229(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-12,E;A	E,E;d	G,E;C(E),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8234(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-16,E;A	E,E;d	G,E;C(E),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8235(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),S;A(G)(S*1),S;M	S,S;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:H	16(I),S;A(S)(G*1),I;H-24(I),S;A	S,S;A(S)(G*1),N;H-12(I),S;A	S,S;A(S)(G*1),J;H-20(I),G;H-16(I),F;Q$2,J;A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn8236(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn8237(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),S;A(G)(S*1),S;M	S,S;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:H	16(I),S;A(S)(G*1),I;H-24(I),S;A	S,S;A(S)(G*1),N;H-12(I),S;A	S,S;A(S)(G*1),J;H-20(I),G;H-16(I),F;A	G,I;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn8236(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn8263(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-32,E;A	E,E;B(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8286(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	80(I),G;B(F)(G*1),G;Al	G,G;Am	a0;P$48,I;A(F)(I*1),I;P$-32,I;A	I,I;B(F)(I*1),F;f	F,G;AY	a0;Q	E,E;U	a1;a0:A$-1,E;a1:
A E,r0+16(FP)
O

TEXT ·Fn8292(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-16,E;A	E,E;A(G)(E*1),E;P$16,E;A(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8307(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-16,E;A	E,E;A(E)(G*1),E;P$20,E;u$-2,(G)(E*1);H	8(F),E;A$3,(G)(E*1)
O

TEXT ·Fn8314(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(E)(G*1),E;P$-16,E;A	E,E;A(G)(E*1),E;P$16,E;A(E)(G*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;AI	E;A	E,E;B	E,(G)(F*1)
O

TEXT ·Fn8319(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
B	·_consts+576(SB),J;A(J)(G*1),J;H	16(I),N;A(N)(G*1),F;A	J,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn8320(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:B	32(G),F
A	l1+12(FP),G
H	8(G),I;A$775,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn8321(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
B	·_consts+584(SB),J;A(J)(G*1),J;H	16(I),N;A(N)(G*1),F;A	J,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn8320(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:B	32(G),F
A	l1+12(FP),G
H	8(G),I;A$775,(F)(I*1);A	G,G;A	E,(F)(G*1)
O

TEXT ·Fn8355(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-84,E;A	E,E;d	G,E;C(E),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn847(SB),$24-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;B	·_consts+128(SB),G;A$0,(F)(G*1);B	·_consts+136(SB),G;R(F)(G*1),G;M	G,G;T	a0
B	E,m+0(FP)
B	·_consts+144(SB),G;B(F)(G*1),G;B	·_consts+152(SB),I;B	G,(F)(I*1);B E,(Z);L ·gcasmFwdFn848(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn8483(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;H	28(I),G;A(F)(G*1),G;M	G,G;T	a3;H	16(I),E;A(E)(F*1),E;H-68(E),G;H-80(E),I;R(I)(F*1),I;H-24(E),J;A(G)(F*1),G;Ad$2,I;AK	a1;M	G,G;V	a0;H-72(E),I;A(F)(I*1),I;P$8,I;Q	N,N;U	ab;a0:A	J,G;A$0,(F)(G*1);U	a5;a1:M	G,G;V	a2;H-72(E),I;A(F)(I*1),I;P$8,I;Q	N,N;U	a7;a2:A	J,G;A$0,(F)(G*1);U	a5;a3:
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a4
O
a4:
O
a5:P$-32,E;A	E,E;B$0,(F)(E*1)
O
a6:P$32,I;a7:A	I,S;R(S)(F*1),S;M	S,S;T	a8;AA	N;K	G,N;T	a6;U	a9;a8:A	J,G;A	N,(F)(G*1);U	a5;a9:A	G,N;U	a8;aa:P$16,I;ab:A	I,S;R(S)(F*1),S;M	S,S;T	a8;AA	N;K	G,N;T	aa;U	a9

TEXT ·Fn8484(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(J)(G*1),J;M	J,J;T	a2;H	16(I),E;A(E)(G*1),E;H-68(E),I;H-24(E),J;A	J,J;H-80(E),N;A(N)(G*1),N;u$4,N;A(I)(G*1),I;A(G)(J*1),J;M	N,N;T	a0;K	J,I;AK	a7;H-72(E),S;A	J,Y;AC$5,Y;P(G)(S*1),Y;H	8(Y),S;U	ab;a0:K	J,I;AK	a1;H-72(E),S;A	J,Y;AC$4,Y;P(G)(S*1),Y;H	8(Y),S;U	a6;a1:A$3,E;U	a4;a2:
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a3
O
a3:
O
a4:P$8,F;K	E,$3;A$3,E;A$2,I;Aa	I,E;A	E,(G)(F*1)
O
a5:P$16,S;a6:A	S,Y;R(Y)(G*1),Y;M	Y,Y;T	a7;AA	J;K	I,J;T	a5;A$3,E;U	a4;a7:K	J,I;A$2,S;A$3,Y;At	Y,S;M	N,N;V	a8;A	S,E;U	a4;a8:K	J,I;AJ	a9;A	S,E;U	a4;a9:H-72(E),I;AC$5,J;P(G)(I*1),J;H	24(J),I;A(I)(G*1),I;M	I,I;A$2,E;A$1,I;v	I,E;U	a4;aa:P$32,S;ab:A	S,Y;R(Y)(G*1),Y;M	Y,Y;T	a7;AA	J;K	I,J;T	aa;A$3,E;U	a4

TEXT ·Fn8496(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-16,E;A	E,E;B(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8501(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:H	16(I),E;A(G)(E*1),E;P$-64,E;A	E,E;A(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;B	E,(G)(F*1)
O

TEXT ·Fn8737(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;P$28,I;A(G)(I*1),I;M	I,I;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:B	·_consts+592(SB),E;z(G)(E*1),E;H	8(F),I;A$4,(G)(I*1);A	F,F;u$1,E;B	E,(G)(F*1)
O

TEXT ·Fn8847(SB),$64-12
D
B m+0(FP),E
A	80(E),F;A	F,44a;P$-16,F;A	F,52a;A	F,80(E);B E,(Z);L ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,48a;B	32(F),G;A	44a,J;P$-8,J;A$1,(G)(J*1);A	E,I;B	F,E;A	52a,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13302(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:Q	E,E
A E,r0+8(FP)
O
a1:A	44a,F;A	F,80(G);A	48a,E
A E,r0+8(FP)
O

TEXT ·Fn8897(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	32(I),G;A(F)(G*1),G;M	G,G;V	a0;H	12(I),G;A(F)(G*1),G;M	G,G;V	a0;H	36(I),J;R(F)(J*1),F;K	F,$1;V	a2
B	E,m+0(FP)
A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O
a2:A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O

TEXT ·Fn8904(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	28(I),G;A(F)(G*1),G;M	G,G;V	a0;H	12(I),G;A(F)(G*1),G;M	G,G;V	a0;H	32(I),J;R(F)(J*1),F;K	F,$1;V	a2
B	E,m+0(FP)
A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O
a2:A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O

TEXT ·Fn8908(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),F;H	8(I),G;A(F)(G*1),I;M	I,I;V	a0;H	16(I),G;R(F)(G*1),F;K	F,$1;V	a2
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O
a2:B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O

TEXT ·Fn8912(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a0;B	32(E),F;H	8(I),G;A(F)(G*1),I;M	I,I;V	a0;H	8(I),G;R(F)(G*1),F;K	F,$1;V	a2
B	E,m+0(FP)
B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;a0:
O
a1:
O
a2:B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
O

TEXT ·Fn8946(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	28(I),G;d	32(E),G;K(G),$0;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
B E,(Z);L ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G
A	l1+12(FP),N
H	8(N),J;A$775,(G)(J*1);A	N,J;A	E,(G)(J*1);B	F,E;A$28087216,I;A$7257,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13523(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn8979(SB),$88-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
c	AL,(E);M	I,I;V	a0;B	32(E),G;A	I,J;A(G)(J*1),I;M	I,I;V	a0
B	E,m+0(FP)
B	J,72a;A	F,F;A$1,N;B E,(Z);A I,8a;B F,16a;A N,24a;L ·gcasmFwdFn11225(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a1;M	E,E;V	a0;B	32(G),E;B	72a,F;A$0,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn9013(SB),$48-8
D
B m+0(FP),E
B	32(E),G;d	·_consts+600(SB),G;K(G),$0;T	a1
B	E,m+0(FP)
A$9782698,I;A$11,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;d	·_consts+600(SB),G;K(G),$0;T	a1;A$9783798,I;A$9,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;V	a1;a0:
O
a1:
O

TEXT ·Fn9030(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:
A	F,l1+12(FP)
H	16(I),F;A(F)(G*1),F;P$-8,F;A	F,F;A(F)(G*1),I;P$-2,I;B E,(Z);A I,8a;L ·gcasmFwdFn11102(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a2;a1:
O
a2:B	32(F),F
A	l1+12(FP),G
P$8,G;M	E,E;A$2,E;A$3,I;v	I,E;A	E,(F)(G*1)
O

TEXT ·Fn9062(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;A(G)(F*1),I;M	I,I;V	a2
B	E,m+0(FP)
A	G,36a;A	I,J;A(J)(F*1),F;M	F,F;V	a0;A	I,32a;A	F,I;B E,(Z);A I,8a;L ·Fn13499(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	32a,I;a0:B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),E;A	36a,F;A$0,(E)(F*1);U	a2;a1:
O
a2:
O

TEXT ·Fn9107(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	28(I),G;d	32(E),G;K(G),$2;V	a0;A$2,I;A	I,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$1,I;Q	F,F;A	F,N;A	F,J;A	F,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
O
a0:H	48(I),G;H	64(I),N;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13662(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn9152(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
H	28(I),G;d	32(E),G;K(G),$0;V	a1;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:
A	F,l1+12(FP)
B E,(Z);L ·gcasmFwdFn14000(SB);C 8a,E
B	m+0(FP),F
B	32(F),F;M	E,E;y	a2
A	l1+12(FP),E
P$8,E;A$2,(F)(E*1)
O
a2:
A	l1+12(FP),G
H	8(G),I;A$4,(F)(I*1);A	G,G;A	E,E;B	E,(F)(G*1)
O

TEXT ·Fn922(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),G;A	I,S;n$0,(G)(S*1);H	20(I),S;A(S)(G*1),S;H	12(I),Y;A(Y)(G*1),Y;H-8(S),W;A	W,W;A(G)(W*1),W;K	W,Y;V	a0;B	·_consts+160(SB),S;A$28,(G)(S*1);A$-1,F;U	a1;a0:H-24(S),I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
Q	F,F;a1:M	F,F;y	a2;Q	I,I;A$2,F;A$9060049,N;A	I,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;a2:
O
a3:
O

TEXT ·Fn925(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	4(I),G;A(G)(F*1),G;M	G,G;V	a0
A	I,l0+8(FP)
U	a3;a0:B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a1:
O
a2:B	32(E),J;A	F,G;B	J,F;a3:H	16(G),J;A(J)(F*1),F;A	F,36a;A	G,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	36a,F;M	F,F;T	a2
A	l0+8(FP),I
U	a0

TEXT ·Fn926(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);B E,(Z);L ·gcasmFwdFn11435(SB);C 8a,E
B	m+0(FP),F
K	40(F),$0;T	a0;A	E,44a;B	32(F),G;H	8(E),J;A$0,(G)(J*1);H	4(E),J
A	l0+8(FP),N
M	N,N;A$10,I;v	N,I;A	I,(G)(J*1);AC$2,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:B	32(F),F;A	44a,G;A	G,I;A	E,(F)(I*1);A	G,E
A E,r0+16(FP)
O

TEXT ·Fn9452(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
A	N,G;d	32(E),G;A(G),N;Q	J,J;A$1,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn9453(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),E
A	l0+8(FP),F
A	F,F;A(F)(E*1),F;M	F,F;V	a0;H	16(F),G;A(G)(E*1),G;H(F)(G*1),F;H	20(F),F;A	F,F;n$0,(E)(F*1);a0:
O
a1:
O

TEXT ·Fn9465(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),F;H	28(I),G;A(F)(G*1),G;M	G,G;V	a1
B	E,m+0(FP)
B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;V	a0
O
a0:
O
a1:B	·_consts+608(SB),E;A(E)(F*1),E;H	140(E),G;A(G)(F*1),G;H	144(E),I;A	G,(F)(I*1);H	8(E),G;A(G)(F*1),G;P$12,E;A	G,(F)(E*1)
O

TEXT ·Fn9483(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8466748,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn9494(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8466614,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn9503(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8466598,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn9515(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),J;A	J,52a;P$-16,J;A	J,G;d	32(E),G;A	J,80(E);A	I,(G);Q	I,I;A$1,F;A$9523011,N;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;V	a0
O
a0:A	52a,E;A	E,80(G)
O

TEXT ·Fn9522(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;d	·_consts+616(SB),G;R(G),G;K	G,$1;T	a1
B	E,m+0(FP)
A$8663296,I;A$14,F;A$7388,N;Q	J,J;A$112,S;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;A S,24a;L ·gcasmFwdFn10974(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a1;A	E,I;B	G,E;B E,(Z);A I,8a;L ·gcasmFwdFn10975(SB);C 16a,E
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn9573(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),I
A	80(E),F;A	F,32a;P$-16,F;A	F,36a;A	F,80(E);B E,(Z);L ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	32a,J;P$-12,J;A$9066992,(G)(J*1);A	36a,F;A	F,J;A$8467302,(G)(J*1);A$2,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B E,(Z);L ·gcasmFwdFn9008(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:
O
a1:A	32a,E;A	E,80(F)
O

TEXT ·Fn9604(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:H	16(I),J;A(J)(G*1),J;P$-4,J;A	J,J;A(J)(G*1),I;A	F,N;A$1,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9677(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;K	E,$-1;T	a2;B	G,E;Q	I,I;A$9027041,F;A	I,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn9605(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	28(I),J;A(G)(J*1),J;M	J,J;V	a0;B E,(Z);L ·gcasmFwdFn11501(SB)
B	m+0(FP),F
K	40(F),$0;T	a1
O
a0:H	16(I),J;A(J)(G*1),J;P$-4,J;A	J,J;A(J)(G*1),I;A	F,N;Q	F,F;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9677(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a1;K	E,$-1;T	a2;B	G,E;Q	I,I;A$9027041,F;A	I,N;B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;V	a2;a1:
O
a2:
O

TEXT ·Fn9686(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);A$1,I;A$176,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11470(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,44a;B	32(G),J;H	172(E),N;n$0,(J)(N*1);A	E,I
A	l0+8(FP),F
B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9752(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;M	E,E;V	a2;B	G,E;A	44a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;V	a1;a0:Q	E,E
A E,r0+16(FP)
O
a1:Q	E,E
A E,r0+16(FP)
O
a2:A	44a,E
A E,r0+16(FP)
O

TEXT ·Fn9743(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
c	AL,(E);M	I,I;V	a3;B	32(E),F;H	16(I),G;A(G)(F*1),G;M	G,G;V	a0;A$1,F;U	a2;a0:H	24(I),G;A(G)(F*1),G;M	G,G;V	a1;A$1,F;U	a2;a1:H	28(I),G;A(G)(F*1),F;M	F,F;AF	CL;R	CL,F;a2:A	F,E
A E,r0+16(FP)
O
a3:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn9762(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
c	AL,(E);A	N,G;A	J,J;Ak	J,G;M	N,N;T	a0;B	G,J;U	a1;a0:B	G,J;AZ$32,G;Al	G,G;T	a2;a1:A	F,I;B	J,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38025(SB);C 16a,E
A E,r0+24(FP)
O
a2:B	32(E),F;d	·_consts+160(SB),F;A$48,(F);Q	E,E
A E,r0+24(FP)
O

TEXT ·Fn9770(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;B	·_consts+624(SB),S;A(S)(G*1),S;M	S,S;T	a0;Q	G,G;U	a4;a0:B	·_consts+632(SB),S;A(S)(G*1),S;M	S,S;T	a1;Q	G,G;U	a4;a1:B	·_consts+640(SB),S;A(S)(G*1),S;M	S,S;T	a2;Q	G,G;U	a4;a2:B	·_consts+648(SB),S;A(S)(G*1),S;M	S,S;T	a3;Q	G,G;U	a4;a3:B	·_consts+656(SB),S;A(S)(G*1),G;M	G,G;AF	DL;R	DL,G;a4:K	G,$1;V	a5;A$10,E;U	a6;a5:
B	E,m+0(FP)
Q	N,N;A$23633176,J;B E,(Z);A I,8a;A F,12a;A N,16a;A J,20a;L ·gcasmFwdFn9765(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;T	a7;a6:
A E,r0+16(FP)
O
a7:Q	E,E
A E,r0+16(FP)
O

TEXT ·Fn9825(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);A$28082236,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9925(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),I
M	I,I;V	a2;B	32(E),G;H	16(I),J;A(G)(J*1),F;P$20,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11472(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,56a;A	E,I;A$9510910,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:
B	m+0(FP),E
A	56a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a0;a2:Q	E,E
A E,r0+32(FP)
O
a3:A	E,60a;A	E,I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	60a,I;A	I,J;U	a5;a4:A	N,I;a5:H	1(I),N;A	I,S;R(S)(G*1),S;K	S,$9;T	a6;A	N,I;U	a5;a6:K	S,$32;V	a4;H(J)(E*1),S;H-1(S),S;P	E,J;K	I,S;AJ	a9;a7:A	J,J;n$0,(G)(J*1);B	F,E;B E,(Z);A I,8a;L ·Fn37993(SB);C 16a,E;A$28082236,I;Q	F,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9923(SB);C 24a,E
B	m+0(FP),E
Q	I,I;A$9510910,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a8:A	J,S;a9:A	S,J;R(J)(G*1),J;K	J,$32;AF	R9B;R	R9B,Y;K	J,$9;AF	SIB;R	SIB,J;M	Y,J;T	aa;H-1(S),J;K	I,J;AJ	a8;A	N,J;U	a7;aa:H	1(S),J;U	a7

TEXT ·Fn9826(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);A$28082268,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9925(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),I
M	I,I;V	a2;B	32(E),G;H	16(I),J;A(G)(J*1),F;P$20,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11472(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,56a;A	E,I;A$9510910,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:
B	m+0(FP),E
A	56a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a0;a2:Q	E,E
A E,r0+32(FP)
O
a3:A	E,60a;A	E,I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	60a,I;A	I,J;U	a5;a4:A	N,I;a5:H	1(I),N;A	I,S;R(S)(G*1),S;K	S,$9;T	a6;A	N,I;U	a5;a6:K	S,$32;V	a4;H(J)(E*1),S;H-1(S),S;P	E,J;K	I,S;AJ	a9;a7:A	J,J;n$0,(G)(J*1);B	F,E;B E,(Z);A I,8a;L ·Fn37993(SB);C 16a,E;A$28082268,I;Q	F,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9923(SB);C 24a,E
B	m+0(FP),E
Q	I,I;A$9510910,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a8:A	J,S;a9:A	S,J;R(J)(G*1),J;K	J,$32;AF	R9B;R	R9B,Y;K	J,$9;AF	SIB;R	SIB,J;M	Y,J;T	aa;H-1(S),J;K	I,J;AJ	a8;A	N,J;U	a7;aa:H	1(S),J;U	a7

TEXT ·Fn9827(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);A$28082252,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9925(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),I
M	I,I;V	a2;B	32(E),G;H	16(I),J;A(G)(J*1),F;P$20,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11472(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,56a;A	E,I;A$9510910,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:
B	m+0(FP),E
A	56a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a0;a2:Q	E,E
A E,r0+32(FP)
O
a3:A	E,60a;A	E,I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	60a,I;A	I,J;U	a5;a4:A	N,I;a5:H	1(I),N;A	I,S;R(S)(G*1),S;K	S,$9;T	a6;A	N,I;U	a5;a6:K	S,$32;V	a4;H(J)(E*1),S;H-1(S),S;P	E,J;K	I,S;AJ	a9;a7:A	J,J;n$0,(G)(J*1);B	F,E;B E,(Z);A I,8a;L ·Fn37993(SB);C 16a,E;A$28082252,I;Q	F,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9923(SB);C 24a,E
B	m+0(FP),E
Q	I,I;A$9510910,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a8:A	J,S;a9:A	S,J;R(J)(G*1),J;K	J,$32;AF	R9B;R	R9B,Y;K	J,$9;AF	SIB;R	SIB,J;M	Y,J;T	aa;H-1(S),J;K	I,J;AJ	a8;A	N,J;U	a7;aa:H	1(S),J;U	a7

TEXT ·Fn9828(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);A$28082204,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9925(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),I
M	I,I;V	a2;B	32(E),G;H	16(I),J;A(G)(J*1),F;P$20,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11472(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,56a;A	E,I;A$9510910,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:
B	m+0(FP),E
A	56a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a0;a2:Q	E,E
A E,r0+32(FP)
O
a3:A	E,60a;A	E,I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	60a,I;A	I,J;U	a5;a4:A	N,I;a5:H	1(I),N;A	I,S;R(S)(G*1),S;K	S,$9;T	a6;A	N,I;U	a5;a6:K	S,$32;V	a4;H(J)(E*1),S;H-1(S),S;P	E,J;K	I,S;AJ	a9;a7:A	J,J;n$0,(G)(J*1);B	F,E;B E,(Z);A I,8a;L ·Fn37993(SB);C 16a,E;A$28082204,I;Q	F,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9923(SB);C 24a,E
B	m+0(FP),E
Q	I,I;A$9510910,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a8:A	J,S;a9:A	S,J;R(J)(G*1),J;K	J,$32;AF	R9B;R	R9B,Y;K	J,$9;AF	SIB;R	SIB,J;M	Y,J;T	aa;H-1(S),J;K	I,J;AJ	a8;A	N,J;U	a7;aa:H	1(S),J;U	a7

TEXT ·Fn9829(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);A$28082220,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9925(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),I
M	I,I;V	a2;B	32(E),G;H	16(I),J;A(G)(J*1),F;P$20,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11472(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,56a;A	E,I;A$9510910,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:
B	m+0(FP),E
A	56a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a0;a2:Q	E,E
A E,r0+32(FP)
O
a3:A	E,60a;A	E,I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	60a,I;A	I,J;U	a5;a4:A	N,I;a5:H	1(I),N;A	I,S;R(S)(G*1),S;K	S,$9;T	a6;A	N,I;U	a5;a6:K	S,$32;V	a4;H(J)(E*1),S;H-1(S),S;P	E,J;K	I,S;AJ	a9;a7:A	J,J;n$0,(G)(J*1);B	F,E;B E,(Z);A I,8a;L ·Fn37993(SB);C 16a,E;A$28082220,I;Q	F,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9923(SB);C 24a,E
B	m+0(FP),E
Q	I,I;A$9510910,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a8:A	J,S;a9:A	S,J;R(J)(G*1),J;K	J,$32;AF	R9B;R	R9B,Y;K	J,$9;AF	SIB;R	SIB,J;M	Y,J;T	aa;H-1(S),J;K	I,J;AJ	a8;A	N,J;U	a7;aa:H	1(S),J;U	a7

TEXT ·Fn9830(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);A$28082284,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9925(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),I
M	I,I;V	a2;B	32(E),G;H	16(I),J;A(G)(J*1),F;P$20,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11472(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,56a;A	E,I;A$9510910,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:
B	m+0(FP),E
A	56a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a0;a2:Q	E,E
A E,r0+32(FP)
O
a3:A	E,60a;A	E,I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	60a,I;A	I,J;U	a5;a4:A	N,I;a5:H	1(I),N;A	I,S;R(S)(G*1),S;K	S,$9;T	a6;A	N,I;U	a5;a6:K	S,$32;V	a4;H(J)(E*1),S;H-1(S),S;P	E,J;K	I,S;AJ	a9;a7:A	J,J;n$0,(G)(J*1);B	F,E;B E,(Z);A I,8a;L ·Fn37993(SB);C 16a,E;A$28082284,I;Q	F,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9923(SB);C 24a,E
B	m+0(FP),E
Q	I,I;A$9510910,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a8:A	J,S;a9:A	S,J;R(J)(G*1),J;K	J,$32;AF	R9B;R	R9B,Y;K	J,$9;AF	SIB;R	SIB,J;M	Y,J;T	aa;H-1(S),J;K	I,J;AJ	a8;A	N,J;U	a7;aa:H	1(S),J;U	a7

TEXT ·Fn9831(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);A$28082188,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9925(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),I
M	I,I;V	a2;B	32(E),G;H	16(I),J;A(G)(J*1),F;P$20,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11472(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,56a;A	E,I;A$9510910,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:
B	m+0(FP),E
A	56a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a0;a2:Q	E,E
A E,r0+32(FP)
O
a3:A	E,60a;A	E,I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	60a,I;A	I,J;U	a5;a4:A	N,I;a5:H	1(I),N;A	I,S;R(S)(G*1),S;K	S,$9;T	a6;A	N,I;U	a5;a6:K	S,$32;V	a4;H(J)(E*1),S;H-1(S),S;P	E,J;K	I,S;AJ	a9;a7:A	J,J;n$0,(G)(J*1);B	F,E;B E,(Z);A I,8a;L ·Fn37993(SB);C 16a,E;A$28082188,I;Q	F,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9923(SB);C 24a,E
B	m+0(FP),E
Q	I,I;A$9510910,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a8:A	J,S;a9:A	S,J;R(J)(G*1),J;K	J,$32;AF	R9B;R	R9B,Y;K	J,$9;AF	SIB;R	SIB,J;M	Y,J;T	aa;H-1(S),J;K	I,J;AJ	a8;A	N,J;U	a7;aa:H	1(S),J;U	a7

TEXT ·Fn9832(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
c	AL,(E);A$28082300,I;Q	F,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn9925(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),I
M	I,I;V	a2;B	32(E),G;H	16(I),J;A(G)(J*1),F;P$20,I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn11472(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,56a;A	E,I;A$9510910,F;B	G,E;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a0:Q	E,E
A E,r0+32(FP)
O
a1:
B	m+0(FP),E
A	56a,I;B E,(Z);A I,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),F
K	40(F),$0;T	a0;a2:Q	E,E
A E,r0+32(FP)
O
a3:A	E,60a;A	E,I
B	m+0(FP),E
B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	60a,I;A	I,J;U	a5;a4:A	N,I;a5:H	1(I),N;A	I,S;R(S)(G*1),S;K	S,$9;T	a6;A	N,I;U	a5;a6:K	S,$32;V	a4;H(J)(E*1),S;H-1(S),S;P	E,J;K	I,S;AJ	a9;a7:A	J,J;n$0,(G)(J*1);B	F,E;B E,(Z);A I,8a;L ·Fn37993(SB);C 16a,E;A$28082300,I;Q	F,F;A	E,N
B	m+0(FP),E
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn9923(SB);C 24a,E
B	m+0(FP),E
Q	I,I;A$9510910,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn38007(SB);C 16a,E;M	E,E;T	a3;U	a1;a8:A	J,S;a9:A	S,J;R(J)(G*1),J;K	J,$32;AF	R9B;R	R9B,Y;K	J,$9;AF	SIB;R	SIB,J;M	Y,J;T	aa;H-1(S),J;K	I,J;AJ	a8;A	N,J;U	a7;aa:H	1(S),J;U	a7

TEXT ·Fn9843(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
A	80(E),G;A	96(E),J;A	G,N;k	J,G;K	G,$65536;y	a0;L Hp35(SB);U	a5;a0:
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,l1+12(FP)
H-32(N),F;A	F,80(E);B E,(Z);L ·gcasmFwdFn10175(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),J;d	·_consts+664(SB),J;C(J),J;B	64(E),N;f	N,J;w	a4;B	56(E),N;s$4,J;B(N)(J*1),S;B	8(N)(J*1),G;B	Ty3(SB),I;f	S,I;T	a3;B(G),J
A	l0+8(FP),I
A	l1+12(FP),F
Ac$-8;L	J;Ac$8
B	m+0(FP),J
K	40(J),$0;V	a2;a1:
O
a2:P$32,80(J)
O
a3:B	S,E;B	Ty1(SB),F;L	Tsig(SB);a4:L	Tbnd(SB);a5:U	a5

TEXT ·Fn9855(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
H	72(I),G;d	32(E),G;A(G),G;M	G,G;T	a0;Q	E,E;U	a4;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
A	G,52a;A	N,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;M	E,E;V	a1
A	l2+16(FP),J
A	J,N;R(N)(G*1),N;A	52a,S;P$20,S;M	N,N;V	a5;AA	J;H-1(E),Y;U	a8;a1:Q	E,E;a2:M	E,E;V	a3;Q	E,E;U	a4;a3:
A	l1+12(FP),F
A	F,F;n$0,(G)(F*1);A$1,E;a4:
A E,r0+24(FP)
O
a5:Q	E,E;a6:A	S,64a;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	E,44a;A	64a,F;A	F,F
B	m+0(FP),E
d	32(E),F;R(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	44a,F;k	E,F;A	F,E;U	a2;a7:AA	J;AI	Y;a8:A	S,W;R(G)(W*1),W;M	W,W;V	ac;M	Y,Y;V	ab;K	N,W;V	a9;A	S,72a;A	J,60a;A	W,76a;A	N,68a;A	Y,56a;B	F,E;A	N,I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	E,48a
B	m+0(FP),E
A	76a,I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	48a,F;K	E,F;T	aa
B	m+0(FP),E
B	32(E),G;B	E,F;A	60a,J;A	72a,S;A	56a,Y;a9:A	J,N;R(G)(N*1),N;AA	S;M	N,N;T	a7;U	a5;aa:
B	m+0(FP),F
A	68a,E;A	72a,S;U	a6;ab:A	N,E;U	a6;ac:A	N,E;U	a6

TEXT ·Fn9856(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
H	72(I),G;d	32(E),G;A(G),G;M	G,G;T	a0;Q	E,E;U	a4;a0:
B	E,m+0(FP)
A	F,l1+12(FP)
A	N,l2+16(FP)
A	G,52a;A	N,I;B E,(Z);A I,8a;L ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;M	E,E;V	a1
A	l2+16(FP),J
A	J,N;R(N)(G*1),N;A	52a,S;P$20,S;M	N,N;V	a5;AA	J;H-1(E),Y;U	a8;a1:Q	E,E;a2:M	E,E;V	a3;Q	E,E;U	a4;a3:
A	l1+12(FP),F
A	F,F;n$1,(G)(F*1);A$1,E;a4:
A E,r0+24(FP)
O
a5:Q	E,E;a6:A	S,64a;A	E,I;B	F,E;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	E,44a;A	64a,F;A	F,F
B	m+0(FP),E
d	32(E),F;R(F),I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	44a,F;k	E,F;A	F,E;U	a2;a7:AA	J;AI	Y;a8:A	S,W;R(G)(W*1),W;M	W,W;V	ac;M	Y,Y;V	ab;K	N,W;V	a9;A	S,72a;A	J,60a;A	W,76a;A	N,68a;A	Y,56a;B	F,E;A	N,I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	E,48a
B	m+0(FP),E
A	76a,I;B E,(Z);A I,8a;L ·gcasmFwdFn37838(SB);C 16a,E;A	48a,F;K	E,F;T	aa
B	m+0(FP),E
B	32(E),G;B	E,F;A	60a,J;A	72a,S;A	56a,Y;a9:A	J,N;R(G)(N*1),N;AA	S;M	N,N;T	a7;U	a5;aa:
B	m+0(FP),F
A	68a,E;A	72a,S;U	a6;ab:A	N,E;U	a6;ac:A	N,E;U	a6

TEXT ·Fn989(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
c	AL,(E);K	N,$18;T	a2;B	32(E),G;P$-8,I;A	I,I;A(I)(G*1),I;B	·_consts+168(SB),J;A(G)(J*1),J;K	J,I;V	a1;A	I,J;A(J)(G*1),J;H	4(I),N;P(G)(N*1),J;M	J,J;V	a0;P$8,I;A(G)(I*1),I;AI	J;U	a6;a0:A$1,E;U	a4;a1:A$1,E;U	a4;a2:
B	E,m+0(FP)
B E,(Z);A I,8a;A F,12a;A N,16a;L ·gcasmFwdFn13564(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;V	a3;Q	E,E
A E,r0+24(FP)
O
a3:
A E,r0+24(FP)
O
a4:P$8,F;M	E,E;A$3,I;A$2,J;v	J,I;A	I,(G)(F*1);Q	E,E
A E,r0+24(FP)
O
a5:AA	I;AI	J;a6:A	I,N;R(G)(N*1),N;M	N,N;AU	DIB;R	DIB,N;T	a7;M	J,J;T	a5;A	N,E;U	a4;a7:A	N,E;U	a4

TEXT ·Fn993(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
C l2+16(FP),N
C l3+20(FP),J
C l4+24(FP),S
C l5+28(FP),Y
A	I,G;d	32(E),G;A(G),G;A	F,I;A	G,F;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn13420(SB);B 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;f	E,$2147483647;AB	a0;B	32(G),F
A	l3+20(FP),G
A	l2+16(FP),I
P	I,G;A	G,G;A	E,(F)(G*1);Q	E,E;U	a1;a0:A$-1,E;a1:
A E,r0+32(FP)
O
a2:Q	E,E
A E,r0+32(FP)
O

TEXT ·Fn9938(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;A	I,J;A(G)(J*1),J;K	J,F;w	a0;P$4,I;A	F,J;AG$3,J;P(G)(I*1),J;A	J,I;R(G)(I*1),G;u$7,F;A$1,I;AC	F,I;u	G,I;U	a1;a0:Q	I,I;a1:A	I,E
A E,r0+16(FP)
O

TEXT ·Fn9950(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),E;A	I,F;A(F)(E*1),G;K	G,$2;AJ	a0;H-2(G),J;A	J,(E)(F*1);H	8(I),F;A(F)(E*1),F;H(G)(F*1),F;H-2(F),F;A	F,F;n$0,(E)(F*1);a0:
O

TEXT ·Fn9957(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),I
B	32(E),F;H	12(I),G;A(G)(F*1),J;H-1(J),N;A	N,(F)(G*1);K	J,$1;T	a1;H	8(I),G;A(G)(F*1),F;M	F,F;V	a0
B	E,m+0(FP)
A	I,l0+8(FP)
A	F,I;B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),I
a0:B E,(Z);A I,8a;L ·gcasmFwdFn38023(SB);a1:
O

TEXT ·Fn9993(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),G;H	8(I),J;A(J)(G*1),J;M	J,J;V	a0
B	E,m+0(FP)
A	F,l1+12(FP)
U	a2;a0:Q	E,E
A E,r0+16(FP)
O
a1:B	G,E
A	l1+12(FP),F
B	J,G;A	N,J;a2:A	J,44a;A	J,J;A(J)(G*1),I;B E,(Z);A I,8a;A F,12a;L ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),G
B	32(G),J;M	E,E;V	a3;A	44a,N;P$12,N;A(N)(J*1),N;M	N,N;T	a1;U	a0;a3:A	44a,F;P$8,F;A(F)(J*1),E
A E,r0+16(FP)
O

TEXT ·Fn9994(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),I
C l1+12(FP),F
B	32(E),E;H	12(I),G;U	a1;a0:H	16(I),G;a1:A	G,G;A(E)(G*1),I;M	I,I;T	a0;A	F,(E)(G*1)
O

DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f50624dd2f1a9fc+0(SB)/8,$0x3f50624dd2f1a9fc
GLOBL ·gcf64_3f50624dd2f1a9fc(SB),RODATA|NOPTR,$8
DATA ·gcf64_41124f8000000000+0(SB)/8,$0x41124f8000000000
GLOBL ·gcf64_41124f8000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_401921fb54442d18+0(SB)/8,$0x401921fb54442d18
GLOBL ·gcf64_401921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_c01921fb54442d18+0(SB)/8,$0xc01921fb54442d18
GLOBL ·gcf64_c01921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_403d800000000000+0(SB)/8,$0x403d800000000000
GLOBL ·gcf64_403d800000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn36445_jtpc(SB),NOSPLIT,$0-8
AQ ·Fn36445(SB),E
B E,ret+0(FP)
O
TEXT ·Fn36446_jtpc(SB),NOSPLIT,$0-8
AQ ·Fn36446(SB),E
B E,ret+0(FP)
O
