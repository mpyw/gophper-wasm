//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp120 ·gcasmH120
#define Hp161 ·gcasmH161
#define Hp4 ·gcasmH4
#define Hp7 ·gcasmH7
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
#define C LEAL
#define D MOVLQSX
#define E AX
#define F DX
#define G CX
#define H NO_LOCAL_POINTERS
#define I SI
#define J BX
#define K R10
#define L CMPL
#define M TESTL
#define N R8
#define O DI
#define P R11
#define Q MOVBLZX
#define R CALL
#define S ADDL
#define T R9
#define U JMP
#define V JNE
#define W XORL
#define X R12
#define Y R15
#define Z R13
#define c JEQ
#define d RET
#define f MOVWLZX
#define g SP
#define j CMPQ
#define k ADDQ
#define l BYTE
#define n INCL
#define q IMULL
#define r SHRL
#define s ADJSP
#define t ANDL
#define u MOVW
#define v DECL
#define w MOVB
#define y MOVSD
#define z SUBL
#define AA SHLQ
#define AB MOVBQSX
#define AC CMOVLNE
#define AD TESTB
#define AE JLS
#define AF LONG
#define AG SHRQ
#define AH UCOMISD
#define AI LEAQ
#define AJ SHLL
#define AK JGE
#define AM JCC
#define AN TESTQ
#define AO IMULQ
#define AP XCHGL
#define AQ BTL
#define AR JCS
#define AS MULSD
#define AT ADDSD
#define AU JGT
#define AV MOVUPS
#define AW SETNE
#define AY ANDQ
#define AZ JHI
#define Aa ORL
#define Ac CMOVLEQ
#define Ad JLE
#define Af MOVWQSX
#define Ag SUBQ
#define Ah XORPS
#define Aj NEGL
#define Ak JLT
#define Al SETEQ
#define Am SETCS
#define An SARL
#define Aq IMUL3Q
#define Ar SETHI
#define As ORQ
#define At MOVSS
#define Au CMOVLLT
#define Av CVTTSD2SL
#define Aw IMUL3L
#define Ay CVTSL2SD
#define Az CVTSQ2SD
#define BA CMOVLGE
#define BB CMOVLGT
#define BC SUBSD
#define BD SETCC
#define BE CMOVLHI
#define BF CMOVLLE
#define BG ADDSS
#define BH XORQ
#define BI CMOVLLS
#define BJ SETLT
#define BK SETGE
#define BM NOTL
#define BN DIVSD
#define BO SUBSS
TEXT ·Fn10127(SB),$112-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;M	G,G;V	a0;C	8(J),I;A(F)(I*1),I;M	I,I;V	au;U	ah;a0:L	G,$1;V	a1;C	8(J),I;A(F)(I*1),I;M	I,I;V	af;U	a2;a1:
d
a2:W	G,G;a3:M	G,G;V	a4;A$20,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E;A	E,64a
B	m+0(FP),G
B	32(G),F;C	4(E),I;A$12,(F)(I*1);A	E,I;A$8515948,(F)(I*1);B	G,E;A$9053691,J;A$7,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn9952(SB);D 16a,E
B	m+0(FP),G
B	32(G),G;A	64a,F;C	16(F),I;A$0,(G)(I*1);C	12(F),I;A$0,(G)(I*1);C	8(F),I;A	E,(G)(I*1)
A	l0+8(FP),I
S$8,I;U	ad;a4:C	4(G),I;A	I,84a;A(F)(I*1),O;M	O,O;c	a5;A	G,N;A(F)(N*1),N;M	N,N;c	a5;C-1(O),T;C	1(N),K;L	K,T;AE	a6;a5:A	G,76a;C	8(G),I;A	I,80a;A(F)(I*1),J;C	1025(O),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;A	80a,O;A	E,(I)(O*1);A	84a,O;S$1025,(I)(O*1);A	76a,N;A	N,T;A(T)(I*1),T;M	T,T;V	a7;A	E,G;w$0,(I)(G*1);W	T,T;U	a7;a6:C	8(G),O;A(F)(O*1),O;B	F,I;A	O,E;A	N,T
B	m+0(FP),F
A	G,N;a7:C(E)(T*1),G;A	G,G;w$32,(I)(G*1);C	8(N),G;A	G,80a;A(I)(G*1),G;A	N,O;B	O,88a;S(I)(O*1),G;n	G;A	G,G;w$0,(I)(G*1);n(I)(O*1);B	F,E;A$9053691,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,68a
B	m+0(FP),G
B	32(G),F;A	84a,I;A(I)(F*1),O;M	O,O;c	a8;B	88a,N;A(N)(F*1),T;M	T,T;c	a8;C-1(O),K;C(E)(T*1),P;L	K,P;AM	a9;a8:A	80a,I;A(F)(I*1),J;C(O)(E*1),F;C	1024(F),F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;A	80a,O;A	E,(I)(O*1);A	84a,N;A(N)(I*1),T;A	68a,K;C(T)(K*1),T;C	1024(T),T;A	T,(I)(N*1);B	88a,N;A(N)(I*1),T;M	T,T;V	aa;A	E,P;w$0,(I)(P*1);W	T,T;U	aa;a9:A	80a,I;A(F)(I*1),K;A	I,O;B	F,I;A	K,E;B	G,F;A	68a,K;aa:M	K,K;c	ab;B	I,96a;C(E)(T*1),J;B	F,E;A$9053691,G;A	K,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);B	96a,I;A	80a,O;B	88a,N;A	68a,K;ab:A(I)(O*1),E;S(I)(N*1),E;S	K,E;A	E,E;w$0,(I)(E*1);S	K,(I)(N*1)
d
ac:C	12(J),I;ad:A	I,E;A(E)(G*1),J;M	J,J;V	ac;A	F,(G)(E*1)
d
ae:B	F,E;B	I,F;A	O,I;af:A	I,52a;A	I,I;A(F)(I*1),J;A$8515948,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;M	E,E;c	ag;A	52a,O;S$12,O;A(O)(I*1),O;M	O,O;V	ae;B	F,E
A	l0+8(FP),J
B	I,F;U	a2;ag:A	52a,O;S$8,O;A(O)(I*1),G;B	F,E
A	l0+8(FP),J
B	I,F;U	a3;ah:W	G,G;ai:M	G,G;V	aj;A$20,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E;A	E,56a
B	m+0(FP),G
B	32(G),F;C	4(E),I;A$12,(F)(I*1);A	E,I;A$8515948,(F)(I*1);B	G,E;A$9053814,J;A$6,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn9952(SB);D 16a,E
B	m+0(FP),G
B	32(G),G;A	56a,F;C	16(F),I;A$0,(G)(I*1);C	12(F),I;A$0,(G)(I*1);C	8(F),I;A	E,(G)(I*1)
A	l0+8(FP),I
S$8,I;U	as;aj:C	4(G),I;A	I,84a;A(F)(I*1),O;M	O,O;c	ak;A	G,N;A(F)(N*1),N;M	N,N;c	ak;C-1(O),T;C	1(N),K;L	K,T;AE	al;ak:A	G,72a;C	8(G),I;A	I,80a;A(F)(I*1),J;C	1025(O),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;A	80a,O;A	E,(I)(O*1);A	84a,O;S$1025,(I)(O*1);A	72a,N;A	N,T;A(T)(I*1),T;M	T,T;V	am;A	E,G;w$0,(I)(G*1);W	T,T;U	am;al:C	8(G),O;A(F)(O*1),O;B	F,I;A	O,E;A	N,T
B	m+0(FP),F
A	G,N;am:C(E)(T*1),G;A	G,G;w$32,(I)(G*1);C	8(N),G;A	G,80a;A(I)(G*1),G;A	N,O;B	O,88a;S(I)(O*1),G;n	G;A	G,G;w$0,(I)(G*1);n(I)(O*1);B	F,E;A$9053814,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a
B	m+0(FP),G
B	32(G),F;A	84a,I;A(I)(F*1),O;M	O,O;c	an;B	88a,N;A(N)(F*1),T;M	T,T;c	an;C-1(O),K;C(E)(T*1),P;L	K,P;AM	ao;an:A	80a,I;A(F)(I*1),J;C(O)(E*1),F;C	1024(F),F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;A	80a,O;A	E,(I)(O*1);A	84a,N;A(N)(I*1),T;A	60a,K;C(T)(K*1),T;C	1024(T),T;A	T,(I)(N*1);B	88a,N;A(N)(I*1),T;M	T,T;V	ap;A	E,P;w$0,(I)(P*1);W	T,T;U	ap;ao:A	80a,I;A(F)(I*1),K;A	I,O;B	F,I;A	K,E;B	G,F;A	60a,K;ap:M	K,K;c	aq;B	I,96a;C(E)(T*1),J;B	F,E;A$9053814,G;A	K,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);B	96a,I;A	80a,O;B	88a,N;A	60a,K;aq:A(I)(O*1),E;S(I)(N*1),E;S	K,E;A	E,E;w$0,(I)(E*1);S	K,(I)(N*1)
d
ar:C	12(J),I;as:A	I,E;A(E)(G*1),J;M	J,J;V	ar;A	F,(G)(E*1);U	a1;at:B	F,E;B	I,F;A	O,I;au:A	I,48a;A	I,I;A(F)(I*1),J;A$8515948,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;M	E,E;c	av;A	48a,O;S$12,O;A(O)(I*1),O;M	O,O;V	at;B	F,E
A	l0+8(FP),J
B	I,F;U	ah;av:A	48a,O;S$8,O;A(O)(I*1),G;B	F,E
A	l0+8(FP),J
B	I,F;U	ai

TEXT ·Fn10183(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;B	·_consts+712(SB),I;Q(F)(I*1),I;L	I,$1;c	a0;A$2,E;U	a3;a0:B	·_consts+720(SB),I;A(F)(I*1),J;M	J,J;V	a1;A$2,E;U	a3;a1:
B	E,m+0(FP)
A	G,l1+12(FP)
A	J,52a;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;t$-8,J
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a4;B	32(G),F;C	16(E),I;A	60a,O;A	O,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B$94489280513,N;B	N,(F)(I*1);M	O,O;c	a2;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	56a,E;B	64a,F;A	60a,O;a2:
A	l1+12(FP),G
A	G,J;A	E,(F)(J*1);C(E)(O*1),E;C	20(E),E;A	E,E;w$0,(F)(E*1);A$262,E;a3:S$8,G;A	E,(F)(G*1)
d
a4:
d

TEXT ·Fn10186(SB),$80-12
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),O;A	96(E),F;A	O,I;z	F,I;L	I,$65536;AK	a0;R Hp7(SB);U	a3;a0:
B	E,m+0(FP)
A	O,52a;B	32(E),F;C-32(O),I;A	I,60a;A	I,80(E);A	J,I;B	I,64a;A(I)(F*1),J;C-16(O),I;A$8438485,(F)(I*1);S$-16,O;A$9740579,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9881(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),F;B	64a,I;A(I)(F*1),J;A$9793217,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9881(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B E,(g);R ·gcasmFwdFn9959(SB);B 8a,E
B	m+0(FP),G
L	40(G),$0;V	a1;B	E,J;B	G,E;B E,(g);B J,8a;R ·gcasmFwdFn9960(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a1;A	E,56a;B	32(G),F;B	64a,I;A(I)(F*1),J;A	60a,O;A	O,I;A	E,(F)(I*1);B	G,E;A$9774181,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9881(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A	56a,J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;B	64a,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn9882(SB)
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:A	52a,E;A	E,80(G)
d
a3:U	a3

TEXT ·Fn1024(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	28(J),I;A(F)(I*1),I;M	I,I;c	a0;B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a4
d
a0:
A	G,l1+12(FP)
C	16(J),I;A(I)(F*1),I;S$-8,I;A	I,I;A(I)(F*1),J;A	O,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1041(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a4;A	E,52a;B	32(F),G;B	·_consts+152(SB),I;A(I)(G*1),I;A	I,48a;C	24(I),O;A	O,60a;A(O)(G*1),J;S$16,I;A(I)(G*1),G;BM	G;r$30,G;t$1,G;z	G,J;AJ$4,J;S$64,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a4;A	E,44a;B	32(G),F;C	8(E),I;A	I,56a;B$0,(F)(I*1);A	E,I;B$0,(F)(I*1);C	16(E),J;A	J,40a;B	G,E;A	48a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13598(SB)
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),E;A	44a,G;C	40(G),F;A$0,(E)(F*1);A	60a,F;A(F)(E*1),F;M	F,F;c	a5;A	48a,J;C	19(J),I;Q(I)(E*1),I;AQ$1,I;AM	a1;C	216(J),I;A(I)(E*1),I;M	I,I;V	a2;a1:C	32(J),I;U	a3;a2:B	·_consts+160(SB),O;A(O)(E*1),O;S	I,O;A	O,O;A(O)(E*1),I;a3:A	I,I;A(I)(E*1),I;A	F,O;AJ$4,F;A	J,J;Q(J)(E*1),J;C	48(G),N;S	I,F;L	J,$1;V	ac;A	O,J;t$3,O;M	O,O;V	aa;U	a6;a4:
d
a5:S$4,G;A$0,(E)(G*1);A	56a,G;A	52a,F;A	F,(E)(G*1)
A	l1+12(FP),G
C	8(G),F;A$776,(E)(F*1);A	G,G;A	40a,F;A	F,(E)(G*1)
d
a6:v	J;t$268435455,J;L	J,$3;AM	a8;U	a5;a7:S$64,N;A	J,I;a8:C	8(I),J;B(J)(E*1),J;C	8(N),O;B	J,(E)(O*1);A	I,J;B(J)(E*1),J;A	N,O;B	J,(E)(O*1);C	24(I),J;A	J,J;B(J)(E*1),J;C	24(N),O;A	O,O;B	J,(E)(O*1);C	16(I),J;A	J,J;B(J)(E*1),J;C	16(N),O;A	O,O;B	J,(E)(O*1);C	40(I),J;A	J,J;B(J)(E*1),J;C	40(N),O;A	O,O;B	J,(E)(O*1);C	32(I),J;A	J,J;B(J)(E*1),J;C	32(N),O;A	O,O;B	J,(E)(O*1);C	48(I),J;A	J,J;B(J)(E*1),J;C	48(N),O;A	O,O;B	J,(E)(O*1);C	56(I),J;A	J,J;B(J)(E*1),J;C	56(N),O;A	O,O;B	J,(E)(O*1);C	64(I),J;L	J,F;V	a7;U	a5;a9:v	O;aa:C	8(I),T;B(T)(E*1),T;C	8(N),K;B	T,(E)(K*1);A	I,T;B(T)(E*1),T;A	N,K;B	T,(E)(K*1);S$16,N;S$16,I;L	O,$1;V	a9;U	a6;ab:S$16,N;A	J,I;ac:C	4(I),J;A	J,J;A(J)(E*1),J;A	I,O;A(O)(E*1),O;C	8(I),T;A	T,T;A(T)(E*1),T;C	8(N),K;A	K,K;A	T,(E)(K*1);C	4(N),K;A	K,K;A	J,(E)(K*1);A	N,J;A	O,(E)(J*1);M$65280,T;c	ad;A	O,J;n(E)(J*1);ad:C	12(I),J;A	J,J;A(J)(E*1),J;C	12(N),O;A	O,O;A	J,(E)(O*1);C	16(I),J;L	J,F;V	ab;U	a5

TEXT ·Fn10273(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),N;A	I,T;z	N,T;L	T,$65536;AK	a0;R Hp7(SB);U	a9;a0:
B	E,m+0(FP)
A	I,64a;B	32(E),N;C-16(I),T;A	T,80(E);C	20(J),K;A(K)(N*1),K;M	K,K;V	a1;C	36(J),F;A(N)(F*1),K;M	K,K;c	a4
A	J,l0+8(FP)
A	F,76a;A	T,F;A	G,(N)(F*1);C-4(I),J;W	G,G;A$9337663,O;A	T,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn13850(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G
A	l0+8(FP),F
S$8,F;A	64a,I;S$-4,I;A	I,72a;A(I)(G*1),J;A	J,68a;A(F)(G*1),G;A	G,60a;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	76a,I;k	I,F;D(F),F;B	64(G),I;j	I,F;AE	a8;B	56(G),I;AA$4,F;B(F)(I*1),N;B	8(F)(I*1),F;B	Ty0(SB),J;j	N,J;V	a7;B(F),I;A	60a,J;A	E,O;B	G,E;A	68a,G;s$-32;R	I;s$32
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;A	72a,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;V	a2;B	G,E;A	64a,I;U	a4;a1:C	8(J),O;B	64(E),T;D	K,K;A(O)(N*1),J;j	T,K;AE	a6;B	56(E),O;AA$4,K;B(K)(O*1),N;B	8(K)(O*1),F;B	Ty1(SB),O;j	N,O;V	a5;B(F),I;s$-32;R	I;s$32
B	m+0(FP),I
L	40(I),$0;c	a3;a2:
d
a3:B	I,E;A	64a,I;a4:A	I,80(E)
d
a5:B	N,E;B	O,J;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:U	a9

TEXT ·Fn10473(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;A	I,76a;C-16(I),T;A	T,80(E);C	28(J),K;A(F)(K*1),K;L	K,$1;V	a1;C	56(J),K;Q(F)(K*1),K;L	K,$7;c	a0;C	48(J),F;A$9,G;A$1,J;A$6,O;U	a2;a0:C	16(J),N;A(N)(F*1),N;S$16,N;A(N)(F*1),N;S$4,N;A(N)(F*1),N;A	T,K;A	N,(F)(K*1);W	J,J;W	G,G;A$8503161,O;A	T,I;B E,(g);A J,8a;B G,16a;A O,24a;A I,28a;R ·gcasmFwdFn11991(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a4;U	a3;a1:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;A$1,G;W	J,J;W	O,O;W	F,F;a2:A	O,I;A	F,N;W	O,O;A	J,F;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;V	a4;a3:A	76a,E;A	E,80(F)
d
a4:
d

TEXT ·Fn10547(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);L	J,$16;A$16,G;A	J,F;BI	G,F;A	F,40a;A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a1;B	32(G),F;C	8(E),J;A$0,(F)(J*1);C	4(E),J;A	40a,I;S	E,I;A	I,(F)(J*1);C	16(E),J;A	E,I;A	J,(F)(I*1)
A	l0+8(FP),O
L	O,$32;AR	a0;C	32(E),G;A	G,(F)(I*1);U	a3;a0:A	E,44a;B	G,E;B E,(g);R ·gcasmFwdFn11437(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:W	E,E
A E,r0+16(FP)
d
a2:B	32(G),F;C	8(E),G;A	44a,I;A	I,(F)(G*1);C	32(E),G;C	4(E),I;A	G,(F)(I*1);A	E,I;A	G,(F)(I*1);C	16(E),J;a3:C	8(J),G;A$8129,(F)(G*1);C	4(J),G;A$0,(F)(G*1);C	16(E),G;A	E,(F)(G*1);A	J,E
A E,r0+16(FP)
d

TEXT ·Fn10604(SB),$96-24
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;A	80(E),G;C-16(G),I;A	I,80(E);C	32(J),I;A(I)(F*1),J;C-4(G),I;A	J,(F)(I*1);M	J,J;V	a0;W	F,F;U	a1;a0:
B	E,m+0(FP)
A	G,60a;A	I,68a;S$-4,G;A	G,64a;A$10,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37979(SB);B 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;B	E,80a;B	32(F),I;A	68a,N;A(N)(I*1),J;n	J;A	J,(I)(N*1);B	F,E;A	64a,G;A$10,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37979(SB);B 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;B	E,72a;B	32(F),I;A	68a,N;A(N)(I*1),J;n	J;A	J,(I)(N*1);B	F,E;A	64a,G;A$10,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37979(SB);B 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;B	72a,G;Aq$100,G,G;B	80a,J;Aq$10000,J,J;k	J,G;k	E,G;B	F,E;B	G,F;A	60a,G;a1:A	G,80(E);B	F,E
B E,r0+16(FP)
d
a2:W	E,E
B E,r0+16(FP)
d

TEXT ·Fn10821(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
B l1+16(FP),G
B	32(E),F;j	G,$250;AE	a2;j	G,$65535;AE	a1;j	G,$16777215;AZ	a0;C	1(J),I;w	CL,(F)(I*1);A	J,I;w$-3,(F)(I*1);B	G,I;AG$16,G;C	3(J),O;w	CL,(F)(O*1);AG$8,I;C	2(J),G;w	SIB,(F)(G*1);C	4(J),E
A E,r0+24(FP)
d
a0:C	1(J),I;B	G,(F)(I*1);A	J,G;w$-2,(F)(G*1);C	9(J),E
A E,r0+24(FP)
d
a1:C	1(J),I;w	CL,(F)(I*1);A	J,I;w$-4,(F)(I*1);AG$8,G;C	2(J),I;w	CL,(F)(I*1);C	3(J),E
A E,r0+24(FP)
d
a2:A	J,I;w	CL,(F)(I*1);C	1(J),E
A E,r0+24(FP)
d

TEXT ·Fn1086(SB),$56-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a5;B	32(E),G;C	8(J),F;A(F)(G*1),J;M	J,J;c	a5
B	E,m+0(FP)
A	J,40a;C	66(J),F;Q(F)(G*1),F;L	F,$1;V	a0;B E,(g);A J,8a;R ·gcasmFwdFn15065(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),G;A	40a,J;a0:C	48(J),F;C	64(J),I;A	I,44a;Q(I)(G*1),O;A(F)(G*1),G;L	O,$1;V	a1;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;U	a2;a1:A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),G;a2:A	40a,F;C	52(F),I;A	44a,O;Q(G)(O*1),N;A(I)(G*1),J;L	N,$1;V	a3;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;U	a4;a3:B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),G;a4:A	44a,F;Q(G)(F*1),G;L	G,$1;c	a6;A	40a,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;V	a7;a5:
d
a6:A	40a,J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
d
a7:
d

TEXT ·Fn10982(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),I;A	80(E),N;C-16(N),T;A	T,80(E);B	·_consts+728(SB),K;A(I)(K*1),K;M	K,K;c	a1;B	·_consts+736(SB),K;k	K,I;D(I),I;B	64(E),K;j	K,I;AE	a5;B	56(E),K;AA$4,I;B(K)(I*1),P;B	8(K)(I*1),F;B	Ty3(SB),I;j	P,I;V	a4
A	O,l2+16(FP)
A	N,60a;A	T,68a;B(F),I;A$1,O;s$-32;R	I;s$32
B	m+0(FP),I
L	40(I),$0;V	a2;A	E,64a;B	32(I),F;A	60a,N;S$-8,N;A$13,(F)(N*1);A	68a,O;A	O,N
A	l2+16(FP),T
A	T,(F)(N*1);A$28086712,J;A	E,G;B	I,E;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13286(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;A	64a,J;C	4(J),F;Q(G)(F*1),F;AQ$6,F;AR	a0;A	J,F;A(G)(F*1),I;C-1(I),O;A	O,(G)(F*1);L	I,$1;V	a0;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
a0:A	60a,G;A	G,80(E)
d
a1:A$1,J;A$9192424,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13872(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;R Hp7(SB);U	a3;a2:
d
a3:U	a3;a4:B	P,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);AP	E,E

TEXT ·Fn10983(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),I;A	80(E),N;C-16(N),T;A	T,80(E);B	·_consts+728(SB),K;A(I)(K*1),K;M	K,K;c	a1;B	·_consts+736(SB),K;k	K,I;D(I),I;B	64(E),K;j	K,I;AE	a5;B	56(E),K;AA$4,I;B(K)(I*1),P;B	8(K)(I*1),F;B	Ty3(SB),I;j	P,I;V	a4
A	O,l2+16(FP)
A	N,60a;A	T,68a;B(F),I;A$1,O;s$-32;R	I;s$32
B	m+0(FP),I
L	40(I),$0;V	a2;A	E,64a;B	32(I),F;A	60a,N;S$-8,N;A$13,(F)(N*1);A	68a,O;A	O,N
A	l2+16(FP),T
A	T,(F)(N*1);A$28086656,J;A	E,G;B	I,E;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13286(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;A	64a,J;C	4(J),F;Q(G)(F*1),F;AQ$6,F;AR	a0;A	J,F;A(G)(F*1),I;C-1(I),O;A	O,(G)(F*1);L	I,$1;V	a0;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
a0:A	60a,G;A	G,80(E)
d
a1:A$1,J;A$9192484,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13872(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;R Hp7(SB);U	a3;a2:
d
a3:U	a3;a4:B	P,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);AP	E,E

TEXT ·Fn11119(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	96(E),I;A	F,O;z	I,F;L	F,$65536;AK	a0;R Hp7(SB);U	a6;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,68a;C-16(O),G;A	G,64a;A	G,80(E);B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;k	·_consts+736(SB),F;D(F),F;B	64(G),I;j	I,F;AE	a5;B	56(G),I;AA$4,F;B(I)(F*1),N;B	8(I)(F*1),F;B	Ty3(SB),J;j	N,J;V	a4;B(F),I
A	l0+8(FP),J
A$1,O;A	E,N;B	G,E;A	N,G;s$-32;R	I;s$32
B	m+0(FP),I
L	40(I),$0;V	a1;A	E,60a;B	32(I),F;A	68a,N;S$-8,N;A$13,(F)(N*1);A	64a,O;A	O,N
A	l1+12(FP),T
A	T,(F)(N*1);A$28087776,J;A	E,G;B	I,E;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13284(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a2;a1:W	E,E
A E,r0+16(FP)
d
a2:B	32(F),G;A	60a,J;C	4(J),I;Q(G)(I*1),I;AQ$6,I;AR	a3;A	J,I;A(G)(I*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;V	a3;A	E,56a;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB);A	56a,E
B	m+0(FP),F
a3:A	68a,G;A	G,80(F);M	E,E;A$-1,E;A$0,G;AC	G,E
A E,r0+16(FP)
d
a4:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);a6:U	a6

TEXT ·Fn11178(SB),$136-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;A	80(E),N;A	N,120a;C-272(N),T;A	T,96a;A	T,80(E);A	G,K;Q(K)(F*1),K;M	K,K;c	a0;C	1(G),P;A$9439286,X;A$6,Z;U	ab;a0:A$9439286,F;a1:W	K,K;a2:A	F,92a;A	K,J;B E,(g);A J,8a;R ·gcasmFwdFn37838(SB);D 16a,E;A	E,112a;A	92a,G;A	G,G
B	m+0(FP),E
k	32(E),G;Q(G),J;B E,(g);A J,8a;R ·gcasmFwdFn37838(SB);D 16a,E;A	112a,G;L	E,G;A$7,G;A$0,F;AC	F,G
A	l1+12(FP),F
C(G)(F*1),J;A	J,80a
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn10881(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a7;M	E,E;c	a3;W	E,E;U	a9;a3:A	80(G),F;A	F,108a;C-16(F),T;A	T,80(G);S$-4,F;B	G,E;A	80a,J;A	F,G;A$28254700,O;A$28254704,I;A$1,N;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn14097(SB);D 32a,E
B	m+0(FP),F
B	32(F),T;L	E,$-1;V	a4;B	·_consts+752(SB),I;A$44,(T)(I*1);A$-1,E;U	a5;a4:B	·_consts+744(SB),I;A(T)(I*1),G;A	E,J;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37761(SB);D 16a,E
B	m+0(FP),F
B	32(F),T;a5:A	108a,I;A	I,80(F);M	E,E;AK	a6;k	·_consts+752(SB),T;A(T),J;A	120a,G;S$-256,G;B	F,E;A$256,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn10949(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a7;B	32(F),X;A	96a,P;A	P,Z;A	E,(X)(Z*1);B	F,E
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),O
A$2,I;A$1,N;A$27,T;A$8635152,K;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn11192(SB)
B	m+0(FP),F
L	40(F),$0;V	a7;B	F,G;W	E,E;U	a9;a6:B	F,E;A$1,J;W	G,G;A	G,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn8856(SB)
B	m+0(FP),F
L	40(F),$0;c	a8;a7:W	E,E
A E,r0+24(FP)
d
a8:B	F,G;A$1,E;a9:A	120a,F;A	F,80(G)
A E,r0+24(FP)
d
aa:n	P;v	Z;ab:A	X,Y;Q(F)(Y*1),Y;M	Y,Y;c	af;M	Z,Z;c	ae;L	K,Y;c	ac;A	X,104a;A	Y,124a;A	P,88a;A	K,100a;A	Z,84a;A	K,J;B E,(g);A J,8a;R ·gcasmFwdFn37838(SB);D 16a,E;A	E,116a
B	m+0(FP),E
A	124a,J;B E,(g);A J,8a;R ·gcasmFwdFn37838(SB);D 16a,E;A	116a,G;L	E,G;V	ad
B	m+0(FP),E
B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),O
A	120a,N;A	96a,T;A	88a,P;A	104a,X;A	84a,Z;ac:A	P,K;Q(F)(K*1),K;n	X;M	K,K;V	aa;A	X,F;U	a1;ad:
B	m+0(FP),E
A	100a,K;A	104a,F;U	a2;ae:A	X,F;U	a2;af:A	X,F;U	a2

TEXT ·Fn11213(SB),$40-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),N;A	96(E),T;A	N,K;z	T,N;L	N,$65536;AK	a0;R Hp7(SB);U	a8;a0:B	32(E),N;C-32(K),T;A	T,80(E);C	144(J),T;B(N)(T*1),T;C	136(J),K;B(N)(K*1),K;j	K,T;Ak	a4;C	80(J),T;f(T)(N*1),K;AQ$3,K;AR	a2;A	J,P;A(P)(N*1),P;S$32,P;A(P)(N*1),N;M	N,N;c	a2;B	64(E),K;D	N,N;j	K,N;AE	a7;B	56(E),K;AA$4,N;B(K)(N*1),P;B	8(K)(N*1),F;B	Ty4(SB),N;j	P,N;V	a6
B	E,m+0(FP)
A	T,28a;B(F),N;A$12,G;W	O,O;A	O,I;R	N
B	m+0(FP),N
L	40(N),$0;V	a3;B	32(N),G;A	28a,F;f(F)(G*1),J;L	E,$-1;c	a1;B	N,E;A	J,K;U	a2;a1:Aa$8,J;u	J,(G)(F*1);B	N,E;A	J,K;a2:t$8,K;r$3,K;U	a5;a3:W	E,E
A E,r0+16(FP)
d
a4:W	K,K;a5:S$32,80(E);A	K,E
A E,r0+16(FP)
d
a6:B	P,E;B	N,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:AP	E,E;U	a8

TEXT ·Fn11328(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(J),I;Q(I)(F*1),O;L	O,$253;AW	R8B;Q	R8B,N;L	O,$7;AW	DIB;Q	DIB,O;M	N,O;c	a0;A$-1,E;U	a6;a0:C	8(G),O;Q(O)(F*1),F;L	F,$253;AW	DIB;Q	DIB,O;L	F,$7;AW	DL;Q	DL,F;M	O,F;c	a1;A$-1,E;U	a6;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,52a;B E,(g);R ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a3;A	E,48a;B	32(G),F
A	l0+8(FP),I
A	I,I;B	I,56a;A(I)(F*1),I
A	l1+12(FP),N
A	N,N;A(N)(F*1),O;A	E,J;B	G,E;A	I,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11330(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G
A	l0+8(FP),F
S$9,F;Q(F)(G*1),F;M	F,F;V	a2;B	56a,F;U	a5;a2:B	56a,F;A(G)(F*1),I;A(I)(G*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;V	a5;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:B	32(G),G;B	56a,F;a5:A	52a,J;A$509,(G)(J*1);A	48a,J;A	J,(G)(F*1);W	E,E;a6:
A E,r0+16(FP)
d

TEXT ·Fn11454(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	a9;a0:
B	E,m+0(FP)
B	32(E),I;C-32(N),O;A	O,80(E);B	·_consts+760(SB),O;A(O)(I*1),O;A	O,N;A(I)(N*1),N;M	N,N;c	a1;S$216,O;k	O,I;D(I),I;B	64(E),O;j	O,I;AE	a8;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty5(SB),I;j	N,I;V	a7;B(F),G;s$-24;R	G;s$24
B	m+0(FP),G
L	40(G),$0;c	a6;U	a2;a1:A	O,52a;C	4095(J),G;A	G,48a;A	G,F;r$12,F;A	O,J;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11455(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:M	E,E;c	a4;B	32(F),G;A	52a,J;C	8(J),I;A	48a,O;t$-4096,O;S(G)(I*1),O;A	O,(G)(I*1);S$12,J;A(J)(G*1),I;L	I,O;BE	I,O;A	O,(G)(J*1);U	a5;a4:W	E,E;a5:B	F,G;a6:S$32,80(G)
A E,r0+16(FP)
d
a7:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:U	a9

TEXT ·Fn11476(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	80(E),I;A	I,52a;C-16(I),N;A	N,80(E);B	·_consts+760(SB),T;A(F)(T*1),T;S$172,T;A	O,K;A	G,P;A	J,X;AO	X,P;k	P,K;Q(F)(T*1),P;w	R11B,51a;w$1,(F)(T*1);B$4294967296,T;j	T,K;AZ	a0;C-8(I),T;A	O,(F)(T*1);S$-12,I;A	G,(F)(I*1);A	N,I;A	J,(F)(I*1);A$1,J;A$9513995,G;A	N,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11410(SB)
B	m+0(FP),F
L	40(F),$0;V	a1;B	32(F),G;W	E,E;U	a3;a0:B	K,J;B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:W	E,E
A E,r0+24(FP)
d
a2:B	32(G),F;B	F,J;B	G,F;B	J,G;a3:B	·_consts+760(SB),J;A(G)(J*1),J;S$172,J;Q	51a,I;w	SIB,(G)(J*1);A	52a,G;A	G,80(F)
A E,r0+24(FP)
d

TEXT ·Fn11496(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,52a;C-16(O),I;A	I,80(E);C	8(G),N;Q(N)(F*1),N;L	N,$6;V	a0;A	G,N;A(N)(F*1),N;W	G,G;U	a1;a0:
A	J,l0+8(FP)
A	I,56a;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn13655(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	al;B	32(G),F
A	l0+8(FP),J
A	56a,I;A	52a,O;A	E,N;A	N,G
B	m+0(FP),E
a1:C	8(J),T;Q(F)(T*1),T;L	T,$10;V	a2;A	J,K;A(K)(F*1),J;C	16(J),K;Q(F)(K*1),T;S$8,J;a2:A	G,60a;Q	R9B,T;S$-2,T;D	T,T;j	T,$17;AZ	ai;AI ·Fn11496_jt188(SB),K;U(K)(T*8);l$0x0F;l$0x1F;l$0x80;AF$0x11BFD0F5;l$0x0F;l$0x1F;l$0x80;AF$0xEE402F0A;U a3;l$0x0F;l$0x1F;l$0x80;AF$0x157DE231;l$0x0F;l$0x1F;l$0x80;AF$0xEA821DCE;U a4;l$0x0F;l$0x1F;l$0x80;AF$0x1580F854;l$0x0F;l$0x1F;l$0x80;AF$0xEA7F07AB;U a5;l$0x0F;l$0x1F;l$0x80;AF$0x1578AC4E;l$0x0F;l$0x1F;l$0x80;AF$0xEA8753B1;U a6;l$0x0F;l$0x1F;l$0x80;AF$0x157AEAA4;l$0x0F;l$0x1F;l$0x80;AF$0xEA85155B;U a7;l$0x0F;l$0x1F;l$0x80;AF$0x15727CA2;l$0x0F;l$0x1F;l$0x80;AF$0xEA8D835D;U a8;l$0x0F;l$0x1F;l$0x80;AF$0x15727423;l$0x0F;l$0x1F;l$0x80;AF$0xEA8D8BDC;U a9;l$0x0F;l$0x1F;l$0x80;AF$0x156F6EFE;l$0x0F;l$0x1F;l$0x80;AF$0xEA909101;U aa;l$0x0F;l$0x1F;l$0x80;AF$0x1ABFFD74;l$0x0F;l$0x1F;l$0x80;AF$0xE540028B;U af;l$0x0F;l$0x1F;l$0x80;AF$0x159592B4;l$0x0F;l$0x1F;l$0x80;AF$0xEA6A6D4B;U ab;l$0x0F;l$0x1F;l$0x80;AF$0x1597D10A;l$0x0F;l$0x1F;l$0x80;AF$0xEA682EF5;U ac;l$0x0F;l$0x1F;l$0x80;AF$0x1AC236B1;l$0x0F;l$0x1F;l$0x80;AF$0xE53DC94E;U ad;l$0x0F;l$0x1F;l$0x80;AF$0x1AC23864;l$0x0F;l$0x1F;l$0x80;AF$0xE53DC79B;U ae;l$0x0F;l$0x1F;l$0x80;AF$0x1AC8387C;l$0x0F;l$0x1F;l$0x80;AF$0xE537C783;U ag;l$0x0F;l$0x1F;l$0x80;AF$0x1AC54CD4;l$0x0F;l$0x1F;l$0x80;AF$0xE53AB32B;U ah;a3:A$8905609,J;U	aj;a4:A$8879606,J;U	aj;a5:A$8482294,J;U	aj;a6:A$8524692,J;U	aj;a7:A$8850815,J;U	aj;a8:A$8423666,J;U	aj;a9:A	J,T;A(T)(F*1),T;S$16,T;A(F)(T*1),T;S$4,T;A(T)(F*1),T;S$20,T;A	T,J;U	aj;aa:A$8987399,J;U	aj;ab:A$8952984,J;U	aj;ac:A$8952703,J;U	aj;ad:A$9017202,J;U	aj;ae:A$9023364,J;U	aj;af:R Hp7(SB);U	am;ag:A$8787396,J;U	aj;ah:A$8524527,J;U	aj;ai:A$8793884,J;aj:C-12(O),T;A	J,(F)(T*1);A	I,T;A	N,(F)(T*1);A$2,J;A$8615814,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13870(SB)
B	m+0(FP),E
L	40(E),$0;V	al;A	60a,J;M	J,J;c	ak;B	32(E),G;C	4(J),F;Q(F)(G*1),F;AQ$6,F;AR	ak;A	J,F;A(F)(G*1),I;C-1(I),O;A	O,(G)(F*1);L	I,$1;V	ak;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;V	al;B	G,E;ak:A	52a,G;A	G,80(E)
d
al:
d
am:U	am

TEXT ·Fn11551(SB),$88-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	80(E),I;A	I,76a;C-32(I),N;A	N,80(E);C-16(I),N;A$1,(F)(N*1);A	J,N;A	G,T;AI(T)(F*1),K;AB(K),K;A(F)(N*1),J;L	K,$57;AU	a3;L	K,$47;AU	a0;L	K,$45;V	a3;C	1(G),N;Q(N)(F*1),N;S$-58,N;Q	R8B,N;L	N,$246;AR	a3;a0:Q(F)(T*1),N;L	N,$45;Al	R10B;Q	R10B,K;C(K)(G*1),P;A	P,P;k	F,P;AB(P),P;L	O,$1;Ar	R12B;Q	R12B,X;j	P,$48;Al	R13B;Q	R13B,Z;M	X,Z;V	a2;A	O,X;z	K,X;L	X,$19;AU	a1;L	N,$45;A$1,N;A$2,X;Ac	X,N;C-8(I),X;k$-48,P;A	X,X;B	P,(F)(X*1);L	O,N;c	a7;A	K,N;BM	K;S	O,K;C(N)(G*1),N;C	1(N),N;U	ac;a1:W	N,N;U	a6;a2:W	N,N;U	a6;a3:S$-24,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn13293(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a5;a4:A	76a,E;A	E,80(F)
d
a5:
d
a6:M	N,N;c	a3;C-8(I),N;B(F)(N*1),G;C-24(I),O;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn13303(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a5;U	a4;a7:Q(F)(T*1),N;L	N,$45;V	a9;AI-1(P),N;AN	N,N;AK	a8;W	N,N;U	a6;a8:NEGQ	P;B	P,(F)(X*1);U	aa;a9:AN	P,P;AK	aa;W	N,N;U	a6;aa:A$1,N;U	a6;ab:v	K;n	N;ac:A	N,Z;Q(F)(Z*1),Z;S$-48,Z;Q	R13B,Y;L	Y,$9;AZ	ad;k	P,P;AI(P)(P*4),P;A	Z,Z;Q	R13B,Z;k	Z,P;B	P,(F)(X*1);L	K,$1;V	ab;U	a7;ad:W	N,N;U	a6

TEXT ·Fn11666(SB),$96-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
AD	AL,(E);M	O,O;c	a2;B	32(E),F;B	·_consts+768(SB),T;C	360(O),K;A(K)(F*1),K;A	G,P;A(F)(T*1),X;A	X,76a;A	K,(F)(T*1);B	·_consts+776(SB),T;f(F)(P*1),K;t$65534,K;B(F)(T*1),P;B	P,80a;L	K,$64;V	a0;A$20,K;U	a1;a0:A$4,K;a1:S	G,K;A	K,K;A(F)(K*1),K;B	K,(F)(T*1);B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11667(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),G;B	·_consts+776(SB),F;B	80a,J;B	J,(G)(F*1);B	·_consts+768(SB),F;A	76a,J;A	J,(G)(F*1)
A E,r0+32(FP)
d
a2:W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11667(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+32(FP)
d
a4:
A E,r0+32(FP)
d

TEXT ·Fn11704(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);M	J,J;c	a0;B	32(E),F;C	20(J),N;A(F)(N*1),N;M	N,N;c	a0;S$16,J;A(F)(J*1),J;AJ$4,N;U	a3;a0:W	E,E;a1:
A E,r0+24(FP)
d
a2:S$-16,N;S$16,J;a3:C	8(J),T;A	T,T;Q(T)(F*1),T;M	T,T;c	a9;A	J,T;A(F)(T*1),T;C	20(T),K;A(F)(K*1),K;C	1(I),P;L	K,P;V	a9;C	4(T),K;A(K)(F*1),K;C	16(K),P;A(F)(P*1),P;L	P,O;V	a9;M	O,O;V	a4;W	X,X;U	a8;a4:S$20,K;A	G,E;A	O,P;U	a6;a5:v	O;n	K;n	G;a6:A	K,X;Q(X)(F*1),X;A	G,Z;Q(Z)(F*1),Z;L	Z,X;V	a7;L	O,$1;V	a5;A	E,G;A	P,O;W	X,X;U	a8;a7:z	Z,X;A	E,G;A	P,O;a8:M	X,X;c	aa;a9:L	N,$16;V	a2;U	a0;aa:A	T,E;U	a1

TEXT ·Fn11713(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	80(E),I;A	I,60a;C-16(I),N;A	N,80(E);C	16(O),T;A(T)(F*1),K;AQ$1,K;AM	a0;A$9200801,G;U	a4;a0:AQ$0,K;AM	a1;A$9204501,G;U	a4;a1:AQ$16,K;AM	a2;A$9200997,G;U	a4;a2:AQ$28,K;AR	a3;Aa$32768,K;A	K,(F)(T*1);W	G,G;U	a5;a3:A$9202623,G;a4:
B	E,m+0(FP)
C	4(O),I;A(I)(F*1),I;A	N,T;A	I,(F)(T*1);W	J,J;A	N,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13852(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6;A	60a,I;A	E,G;B	F,E;a5:A	I,80(E);A	G,E
A E,r0+24(FP)
d
a6:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn11876(SB),$80-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;A	80(E),I;C-32(I),O;A	O,80(E);B	·_consts+784(SB),N;A(F)(N*1),N;L	N,O;AM	a3;A	I,60a;B	·_consts+792(SB),O;C	8(J),N;A(N)(F*1),G;A	G,64a;C-24(I),J;A	J,68a;A(O)(F*1),F;A	F,56a;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11891(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;A	56a,J;A	68a,G;A	64a,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11892(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),F;A	60a,N;C-24(N),T;Q(F)(T*1),F;L	F,$1;c	a1;L	F,$2;c	a0;L	F,$4;V	a2;a0:W	J,J;A$70,G;A	68a,O;A	J,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11847(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),G;S$16,E;A$4,(G)(E*1);B	F,E;A	60a,N;U	a2;a1:A	68a,J;B E,(g);A J,8a;R ·gcasmFwdFn11878(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;B	G,E;A	60a,N;a2:A	N,80(E)
d
a3:B E,(g);R ·gcasmFwdFn11863(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;R Hp7(SB);U	a5;a4:
d
a5:U	a5

TEXT ·Fn11922(SB),$80-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	80(E),I;C-32(I),N;A	N,80(E);C	8(G),T;A(T)(F*1),T;L	T,$1;V	a5
B	E,m+0(FP)
B	·_consts+784(SB),T;A(T)(F*1),T;L	T,N;AR	a0;B E,(g);R ·gcasmFwdFn11863(SB)
B	m+0(FP),G
L	40(G),$0;V	a1;R Hp7(SB);U	a7;a0:
A	J,l0+8(FP)
A	O,l2+16(FP)
A	I,60a;B	·_consts+792(SB),O;C	12(G),N;A(N)(F*1),G;A	G,64a;C-24(I),J;A	J,68a;A(O)(F*1),F;A	F,56a;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11891(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A	56a,J;A	68a,G;A	64a,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11892(SB)
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
A$123,G;A	68a,O;W	I,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11887(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a2;a1:W	E,E
A E,r0+24(FP)
d
a2:
A	l2+16(FP),J
L	J,$18;V	a3;A$12,J;U	a4;a3:D	J,G;A$1,J;AJ	G,J;a4:B	32(F),G;C	16(E),I;A	J,(G)(I*1);B	F,E;A	60a,I;W	G,G;U	a6;a5:A$-1,G;a6:A	I,80(E);A	G,E
A E,r0+24(FP)
d
a7:U	a7

TEXT ·Fn11939(SB),$72-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
A	80(E),F;A	96(E),T;A	F,K;z	T,F;L	F,$65536;AK	a0;R Hp7(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	N,l4+24(FP)
A	K,60a;C-32(K),G;A	G,56a;A	G,80(E);A	O,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;k	·_consts+736(SB),F;D(F),F;B	64(G),I;j	I,F;AE	a6;B	56(G),I;AA$4,F;B(F)(I*1),N;B	8(F)(I*1),F;B	Ty3(SB),J;j	N,J;V	a5
A	l3+20(FP),O
A	O,I;t$1,I;A	I,52a;B(F),N
A	l2+16(FP),J
A	I,O;A	E,I;B	G,E;A	I,G;s$-24;R	N;s$24
B	m+0(FP),I
L	40(I),$0;V	a1;B	32(I),N;A	56a,T;A	T,K;A	E,(N)(K*1);A	60a,K;C-20(K),P
A	l3+20(FP),X
Q	R12B,X
A	l4+24(FP),Z
AJ$8,Z;Aa	Z,X;A	X,(N)(P*1);C	4(E),P;A(N)(P*1),P;C-24(K),X;M$64,P;A$262,P;A$6,Z;AC	Z,P;A	P,(N)(X*1);B	·_consts+736(SB),P;k	P,N;D(N),N;B	64(I),P;j	P,N;AE	a4;B	56(I),P;AA$4,N;B(N)(P*1),E;B	8(N)(P*1),F;B	Ty3(SB),J;j	E,J;V	a3;B(F),N;B	I,E
A	l0+8(FP),J
A	l1+12(FP),G
A	52a,O;s$-24;R	N;s$24
B	m+0(FP),I
L	40(I),$0;V	a1;B	32(I),G;A	60a,F;S$-16,F;A	E,(G)(F*1);B	I,E;A	56a,J;B E,(g);A J,8a;R ·gcasmFwdFn11933(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:W	E,E
A E,r0+32(FP)
d
a2:A	60a,F;A	F,80(G)
A E,r0+32(FP)
d
a3:B	Ty2(SB),G;R	Tsig(SB);a4:R	Tbnd(SB);a5:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn11974(SB),$96-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,72a;C-48(O),I;A	I,80(E);C-4(O),N;A	N,84a;A$0,(F)(N*1);C-16(O),N;A	N,80a;B$0,(F)(N*1);C-20(O),N;A	N,76a;A$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;B	·_consts+800(SB),N;A(N)(F*1),N;C-36(O),T;A	N,(F)(T*1);C-40(O),N;C-20(O),T;A	T,(F)(N*1);C-44(O),N;C-16(O),T;A	T,(F)(N*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$9602963,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a0;L	E,$-1;c	a1;B	32(F),N;A	84a,T;A(T)(N*1),G;A	80a,T;B(N)(T*1),O;A	76a,T;A(T)(N*1),I;B	F,E
A	l0+8(FP),J
B E,(g);A J,8a;A G,12a;B O,16a;A I,24a;R ·gcasmFwdFn11972(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:A	72a,E;A	E,80(F)
d

TEXT ·Fn12008(SB),$0-12
H
B m+0(FP),E
B	32(E),G;B	·_consts+808(SB),F;A(F)(G*1),F;M	F,F;V	a0;W	G,G;U	a4;a0:C	12(F),J;A(J)(G*1),J;A	J,I;Q(I)(G*1),I;L	I,$1;c	a2;A	F,F;A(F)(G*1),F;C	24(F),O;Q(O)(G*1),O;t$252,O;L	O,$204;V	a1;B	·_consts+816(SB),O;A(O)(G*1),O;S$16,F;A(F)(G*1),F;C(O)(F*4),F;A	F,F;A(F)(G*1),J;A	J,F;Q(F)(G*1),I;a1:L	I,$1;V	a3;a2:C	8(J),F;A(F)(G*1),G;S$20,G;U	a4;a3:L	I,$2;c	a5;W	G,G;a4:A	G,E
A E,r0+8(FP)
d
a5:C	8(J),F;A(F)(G*1),G;C	20(G),F;M	G,G;A$8749315,E;AC	F,E
A E,r0+8(FP)
d

TEXT ·Fn12135(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,I;B	I,64a;A	G,(F)(I*1);C	4(G),N;A	N,60a;C	8(G),T;A(T)(F*1),T;C(T)(J*1),K;C	8(K),K;A	K,K;Q(K)(F*1),K;A(N)(F*1),P;C(T)(J*1),X;M	K,K;V	a0
A	G,l1+12(FP)
A	P,56a;A	J,G;A	T,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn12090(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	56a,P;A$28089048,X;a0:C	12(G),I;A(I)(F*1),F;S	J,F;C(P)(J*1),G;A	F,J;A	X,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13664(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;A	60a,F;A(F)(G*1),F
A	l0+8(FP),I
C(I)(F*1),O;C	9(O),O;A	O,O;Q(O)(G*1),O;S	I,F;M	O,O;c	a1;A	F,F;A(G)(F*1),I;A(I)(G*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;V	a1;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),G;a1:B	64a,F;A(G)(F*1),E;S$28,E
A E,r0+16(FP)
d
a2:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn12180(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,I;B	I,64a;A	G,(F)(I*1);C	4(G),N;A	N,60a;C	8(G),T;A(T)(F*1),T;C(T)(J*1),K;C	8(K),K;A	K,K;Q(K)(F*1),K;A(N)(F*1),P;C(T)(J*1),X;M	K,K;V	a0
A	G,l1+12(FP)
A	P,56a;A	J,G;A	T,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn12090(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	56a,P;A$28089048,X;a0:C	12(G),I;A(I)(F*1),F;S	J,F;C(P)(J*1),G;A	F,J;A	X,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13662(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;A	60a,F;A(F)(G*1),F
A	l0+8(FP),I
C(I)(F*1),O;C	9(O),O;A	O,O;Q(O)(G*1),O;S	I,F;M	O,O;c	a1;A	F,F;A(G)(F*1),I;A(I)(G*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;V	a1;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),G;a1:B	64a,F;A(G)(F*1),E;S$28,E
A E,r0+16(FP)
d
a2:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn12278(SB),$32-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
A	80(E),T;A	96(E),K;A	T,P;z	K,T;L	T,$65536;AK	a0;R Hp7(SB);U	a5;a0:B	32(E),T;C-32(P),K;A	K,80(E);C	20(J),K;A(K)(T*1),K;S$32,K;k	K,T;D(T),T;B	64(E),K;j	K,T;AE	a4;B	56(E),K;AA$4,T;B(K)(T*1),P;B	8(K)(T*1),F;B	Ty0(SB),T;j	P,T;V	a3
B	E,m+0(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	N,l4+24(FP)
B(F),I;R	I
B	m+0(FP),I
L	40(I),$0;V	a2;B	32(I),E
A	l3+20(FP),G
C	27(G),F;Q(E)(F*1),F;M	F,F;c	a1
A	l2+16(FP),F
A	F,J;A(J)(E*1),J;C	4(F),O;A(O)(E*1),O;S$12,G
A	l4+24(FP),N
S(E)(G*1),N;C	8(F),G;A(G)(E*1),G;C	8(N),F;A	G,(E)(F*1);C	4(N),F;A	O,(E)(F*1);A	N,F;A	J,(E)(F*1);M$65280,G;c	a1;A	J,G;n(E)(G*1);a1:S$32,80(I)
d
a2:
d
a3:B	P,E;B	T,J;B	Ty2(SB),G;R	Tsig(SB);a4:R	Tbnd(SB);a5:AP	E,E;U	a5

TEXT ·Fn12358(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),T;A	80(E),K;A	K,56a;C-16(K),P;A	P,80(E);S$16,I;A(I)(T*1),I;L	I,$8;V	a0;C	8(G),X;Q(T)(X*1),X;L	X,$6;c	a2;a0:B	·_consts+824(SB),X;C(X)(I*4),I;A	I,I;k	T,I;D(I),I;B	64(E),T;j	T,I;AE	a7;B	56(E),T;AA$4,I;B(T)(I*1),X;B	8(T)(I*1),F;B	Ty3(SB),I;j	X,I;V	a6
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l4+24(FP)
A	P,60a;B(F),I;A	P,J;s$-32;R	I;s$32
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l4+24(FP),I
S$12,I;A(I)(F*1),I;S$4,I;A(I)(F*1),O;r$31,O
A	l0+8(FP),J
A	60a,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn12057(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a1;B	F,E
A	l1+12(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),E;A	56a,F;C-8(F),J;A(J)(E*1),J
A	l1+12(FP),I
C	8(I),O;A	J,(E)(O*1);A	60a,J;A	J,J;B(E)(J*1),J;A	I,I;B	J,(E)(I*1);U	a5;a1:B	F,E;A	60a,J;B E,(g);A J,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),G
L	40(G),$0;V	a3;A	56a,F;U	a5;a2:A	G,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13677(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a4;a3:
d
a4:B	F,G;A	56a,F;a5:A	F,80(G)
d
a6:B	X,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);AP	E,E

TEXT ·Fn12397(SB),$88-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,T;B	T,72a;A	G,(F)(T*1);C	8(G),K;A	K,68a;C	4(G),P;C	32(G),X;A(X)(F*1),X;C(X)(J*1),Z;C	8(Z),Z;A	Z,Z;Q(Z)(F*1),Y;A(K)(F*1),I;A(P)(F*1),P;C(X)(J*1),O;M	Y,Y;V	a0;A$1,(F)(Z*1);a0:
B	E,m+0(FP)
A	J,l0+8(FP)
C(P)(J*1),F;C(I)(J*1),T;A	G,I;A	J,N;A	F,J;A	T,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn12382(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),G;A	68a,F;A(F)(G*1),F
A	l0+8(FP),I
C(I)(F*1),O;C	9(O),O;A	O,O;Q(O)(G*1),O;S	I,F;M	O,O;c	a3;A	F,F;A(G)(F*1),I;A(I)(G*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;V	a3;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
L	40(G),$0;c	a2;a1:W	E,E
A E,r0+16(FP)
d
a2:B	32(G),G;a3:B	72a,F;A(G)(F*1),E;S$56,E
A E,r0+16(FP)
d

TEXT ·Fn12407(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	4(G),I;A(I)(F*1),I;C(I)(J*1),O;C	8(O),O;A	O,O;Q(F)(O*1),N;S	J,I;L	N,$4;V	a2;A	I,I;B(F)(I*1),N;AI	1(N),T;j	N,T;Ad	a0;A$5,(F)(O*1);B$4890909195324358656,T;A$5,O;U	a1;a0:A(F)(O*1),O;a1:B	T,(F)(I*1);C	12(G),I;A(I)(F*1),I;C(I)(J*1),N;C(I)(J*1),K;C	8(K),K;A	K,K;A	O,(F)(K*1);B	T,O;AG$32,T;C(I)(J*1),J;C	4(J),J;A	J,J;A	T,(F)(J*1);A	N,J;A	O,(F)(J*1);C	28(G),E
A E,r0+16(FP)
d
a2:
B	E,m+0(FP)
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn12406(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a3;W	E,E
A E,r0+16(FP)
d
a3:
A E,r0+16(FP)
d

TEXT ·Fn12413(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	4(G),I;A(I)(F*1),I;C(I)(J*1),O;C	8(O),O;A	O,O;Q(F)(O*1),N;S	J,I;L	N,$4;V	a2;A	I,I;B(F)(I*1),N;AI-1(N),T;j	N,T;AU	a0;A$5,(F)(O*1);B$-4332462841530417152,T;A$5,O;U	a1;a0:A(F)(O*1),O;a1:B	T,(F)(I*1);C	12(G),I;A(I)(F*1),I;C(I)(J*1),N;C(I)(J*1),K;C	8(K),K;A	K,K;A	O,(F)(K*1);B	T,O;AG$32,T;C(I)(J*1),J;C	4(J),J;A	J,J;A	T,(F)(J*1);A	N,J;A	O,(F)(J*1);C	28(G),E
A E,r0+16(FP)
d
a2:
B	E,m+0(FP)
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn12412(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a3;W	E,E
A E,r0+16(FP)
d
a3:
A E,r0+16(FP)
d

TEXT ·Fn12459(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	12(G),I;A(I)(F*1),I;C	8(G),O;A(O)(F*1),N;C(N)(J*1),T;C	8(T),T;A	T,T;Q(T)(F*1),T;S	J,I;S	J,N;L	T,$6;V	a0;A	N,J;A(J)(F*1),J;A	I,I;A	J,(F)(I*1);U	a4;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,40a;A	O,44a;A	J,I;B	I,48a;A	G,(F)(I*1);A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn13655(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a1;B	32(G),F;A	40a,I;A	I,I;A	E,(F)(I*1);A	44a,I;A(I)(F*1),I
A	l0+8(FP),O
C(O)(I*1),N;C	9(N),N;A	N,N;Q(N)(F*1),N;S	O,I;M	N,N;c	a3;A	I,I;A(F)(I*1),O;A(O)(F*1),N;C-1(N),T;A	T,(F)(O*1);L	N,$1;V	a3;A(I)(F*1),J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
L	40(G),$0;c	a2;a1:W	E,E
A E,r0+16(FP)
d
a2:B	32(G),F;a3:B	48a,J;A(F)(J*1),G;a4:C	28(G),E
A E,r0+16(FP)
d

TEXT ·Fn1253(SB),$104-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),N;A	N,84a;C-16(N),T;A	T,80(E);A	J,T;C-1(N),K;A(F)(T*1),T;w$0,(F)(K*1);M	G,G;V	a0;W	J,J;A$2,G;A$9068725,O;A	J,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
L	40(F),$0;V	a1;W	E,E;U	a5;a0:A	T,80a;A	K,92a;C-12(N),J;A	J,88a;S$20,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1296(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A	84a,N;v	N;A	80a,J;A	88a,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn1301(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a1;A	E,76a;B	F,E;A	88a,J;B E,(g);A J,8a;R ·gcasmFwdFn1293(SB)
B	m+0(FP),G
L	40(G),$0;c	a2;a1:W	E,E
A E,r0+16(FP)
d
a2:B	32(G),F;A	92a,J;Q(F)(J*1),F;A	76a,J;L	J,$-1;V	a3;A$-1,F;U	a4;a3:W$1,F;Aj	F;a4:A	F,E;B	G,F;a5:A	84a,G;A	G,80(F)
A E,r0+16(FP)
d

TEXT ·Fn1255(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;A(G)(F*1),J;C	16(J),F;A(F)(G*1),F;M	F,F;V	a0;C	20(J),F;A(F)(G*1),G;M	G,G;c	a5;a0:
B	E,m+0(FP)
A	J,52a;B E,(g);A J,8a;R ·gcasmFwdFn1300(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;M	E,E;c	a4;A	52a,J;S$16,J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn1297(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;A	E,48a;A	E,J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;t$-8,J
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;A	E,56a;B	32(G),F;C	16(E),I;A	60a,O;A	O,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B$94489280513,N;B	N,(F)(I*1);M	O,O;c	a1;B	F,64a;C	20(E),J;B	G,E;A	48a,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	56a,E
B	m+0(FP),G
B	64a,F;A	60a,O;a1:C(E)(O*1),I;C	20(I),I;A	I,I;w$0,(F)(I*1);B	G,E;A	48a,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:A	56a,E
A E,r0+16(FP)
d
a4:W	E,E
A E,r0+16(FP)
d
a5:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn12732(SB),$40-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	a7;a0:B	32(E),I;C-32(N),O;A	O,80(E);B	·_consts+832(SB),O;A(I)(O*1),N;n	N;A	N,(I)(O*1);C	16(G),O;A(O)(I*1),T;L	T,N;AE	a1;A	G,F;B	E,G;U	a3;a1:B	·_consts+832(SB),N;A$0,(I)(N*1);B	·_consts+840(SB),N;A(I)(N*1),N;M	N,N;V	a2;A	G,F;B	E,G;U	a3;a2:A	J,N;A	G,(I)(N*1);B	·_consts+848(SB),T;n(I)(T*1);B	·_consts+840(SB),T;k	I,T;D(T),T;B	64(E),K;A(O)(I*1),J;j	K,T;AE	a6;B	56(E),I;AA$4,T;B(I)(T*1),O;B	8(I)(T*1),F;B	Ty6(SB),I;j	O,I;V	a5
B	E,m+0(FP)
B	N,24a;B(F),G;R	G
B	m+0(FP),G
L	40(G),$0;V	a4;B	32(G),F;B	·_consts+848(SB),J;v(F)(J*1);B	24a,J;A(J)(F*1),F;a3:S$32,80(G);C	28(F),E
A E,r0+16(FP)
d
a4:W	E,E
A E,r0+16(FP)
d
a5:B	O,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:AP	E,E;U	a7

TEXT ·Fn12796(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	4(J),N;A(N)(F*1),N;C	12(G),T;A(F)(T*1),T;C	12(N),K;A(F)(K*1),K;A(K)(F*1),K;C	8(G),P;A(P)(F*1),O;C(O)(O*1),P;C	6(P),P;D	P,P;C(N)(T*1),I;AQ	P,K;AR	a1;C	4(G),J;A(J)(F*1),J;A	J,O;A(F)(O*1),O;C	4(J),K;A(K)(F*1),K;S$8,J;A(J)(F*1),J;C(N)(T*1),P;C	8(P),P;A	P,P;A	J,(F)(P*1);C(N)(T*1),N;C	4(N),N;A	N,N;A	K,(F)(N*1);A	I,I;A	O,(F)(I*1);M$65280,J;c	a0;A	O,J;n(F)(J*1);a0:C	28(G),E
A E,r0+16(FP)
d
a1:
B	E,m+0(FP)
B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn12794(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a2;W	E,E
A E,r0+16(FP)
d
a2:
A E,r0+16(FP)
d

TEXT ·Fn12829(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,52a;C-16(O),I;A	I,80(E);A	J,N;B	N,56a;A	G,(F)(N*1);C	8(G),T;A(T)(F*1),T;C	8(T),K;Q(K)(F*1),K;L	K,$7;c	ag;L	K,$10;V	a0;A	T,P;A(F)(P*1),T;C	16(T),P;Q(P)(F*1),K;S$8,T;a0:Q	R10B,K;S$-2,K;D	K,K;j	K,$17;AZ	ae;AI ·Fn12829_jt126(SB),G;U(G)(K*8);l$0x0F;l$0x1F;l$0x80;AF$0x1B5FC6AE;l$0x0F;l$0x1F;l$0x80;AF$0xE4A03951;U ac;l$0x0F;l$0x1F;l$0x80;AF$0x1F3BAC34;l$0x0F;l$0x1F;l$0x80;AF$0xE0C453CB;U a1;l$0x0F;l$0x1F;l$0x80;AF$0x1F4A211A;l$0x0F;l$0x1F;l$0x80;AF$0xE0B5DEE5;U a2;l$0x0F;l$0x1F;l$0x80;AF$0x1F4C58A4;l$0x0F;l$0x1F;l$0x80;AF$0xE0B3A75B;U a3;l$0x0F;l$0x1F;l$0x80;AF$0x1F4C4CBF;l$0x0F;l$0x1F;l$0x80;AF$0xE0B3B340;U a4;l$0x0F;l$0x1F;l$0x80;AF$0x1F43E223;l$0x0F;l$0x1F;l$0x80;AF$0xE0BC1DDC;U a5;l$0x0F;l$0x1F;l$0x80;AF$0x1F2A29AA;l$0x0F;l$0x1F;l$0x80;AF$0xE0D5D655;U a6;l$0x0F;l$0x1F;l$0x80;AF$0x1B62E39D;l$0x0F;l$0x1F;l$0x80;AF$0xE49D1C62;U ab;l$0x0F;l$0x1F;l$0x80;AF$0x1B6B1473;l$0x0F;l$0x1F;l$0x80;AF$0xE494EB8C;U a7;l$0x0F;l$0x1F;l$0x80;AF$0x1B68DCE9;l$0x0F;l$0x1F;l$0x80;AF$0xE4972316;U a8;l$0x0F;l$0x1F;l$0x80;AF$0x1B68E8CE;l$0x0F;l$0x1F;l$0x80;AF$0xE4971731;U a9;l$0x0F;l$0x1F;l$0x80;AF$0x1B65EDDB;l$0x0F;l$0x1F;l$0x80;AF$0xE49A1224;U aa;l$0x0F;l$0x1F;l$0x80;AF$0x1B5CAB72;l$0x0F;l$0x1F;l$0x80;AF$0xE4A3548D;U ad;a1:A$8482294,G;U	af;a2:A$8524692,G;U	af;a3:A$8850815,G;U	af;a4:A$8423666,G;U	af;a5:A	T,T;A(T)(F*1),T;S$16,T;A(F)(T*1),T;S$4,T;A(T)(F*1),T;S$20,T;A	T,G;U	af;a6:A$8987399,G;U	af;a7:A$8952984,G;U	af;a8:A$8952703,G;U	af;a9:A$9017202,G;U	af;aa:A$9023364,G;U	af;ab:R Hp7(SB);U	al;ac:A$8787396,G;U	af;ad:A$8524527,G;U	af;ae:A$8793884,G;af:A	I,N;A	G,(F)(N*1);W	J,J;A$8952886,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	ah;B	32(F),G;B	56a,J;A(J)(G*1),G;U	ak;ag:
A	J,l0+8(FP)
A	T,I;A(F)(I*1),J;C	16(G),I;A(I)(F*1),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn12830(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	ai;ah:W	E,E
A E,r0+16(FP)
d
ai:B	32(F),G;M	E,E;V	aj;B	56a,J;A(J)(G*1),G;U	ak;aj:
A	l0+8(FP),J
S$4,J;A(J)(G*1),I;C	32(E),O;A	I,(G)(O*1);A	E,(G)(J*1);B	56a,J;A(J)(G*1),G;S$28,G;ak:A	52a,J;A	J,80(F);A	G,E
A E,r0+16(FP)
d
al:U	al

TEXT ·Fn1292(SB),$88-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	80(E),I;A	I,60a;C-32(I),N;A	N,80(E);A	J,N;B	N,72a;B$0,(F)(N*1);A	O,O;B(F)(O*1),O;C-24(I),N;B	O,(F)(N*1);C-24(I),F;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1290(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;c	a3;B	32(F),N
A	l1+12(FP),T
S$8,T;A	T,68a;A(T)(N*1),J;A	60a,G;S$-16,G;A	G,64a;B	F,E;A$16,O;W	I,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11221(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;B	32(F),I;M	E,E;c	a0;A	64a,G;U	a5;a0:B	72a,E;A$0,(I)(E*1);W	E,E;U	a2;a1:
d
a2:
A	l0+8(FP),G
S$4,G;A	E,(I)(G*1);a3:A	60a,E;A	E,80(F)
d
a4:A	N,G;a5:C	1(G),N;A	G,T;k	I,T;AB(T),T;Q	R9B,K;L	K,$32;V	a6;A	N,G;U	a5;a6:C-14(T),P;L	P,$-6;AZ	a4;L	K,$43;V	a7;A$1,E;U	a8;a7:L	K,$45;V	a9;W	E,E;a8:A	N,K;k	I,K;AB(K),T;U	aa;a9:A	G,N;A$1,E;aa:S$-48,T;L	T,$9;AZ	ab;n	N;W	G,G;U	ae;ab:W	G,G;ac:A	G,J;Aj	G;M	E,E;AC	G,J;A	J,56a;B	F,E;A$1,G;A	G,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11465(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;B	32(F),I;B	72a,N;A	E,(I)(N*1);A	68a,N;A(N)(I*1),J;A	E,G;A	56a,O;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11211(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;B	32(F),I;U	a2;ad:n	N;A	K,G;ae:C(G)(G*1),K;C(K)(K*4),K;z	T,K;A	N,T;k	I,T;AB(T),T;S$-48,T;L	T,$10;AR	ad;A	K,G;U	ac

TEXT ·Fn12959(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,I;B	I,64a;A	G,(F)(I*1);C	4(G),N;A	N,60a;C	8(G),T;A(T)(F*1),T;C(T)(J*1),K;C	8(K),K;A	K,K;Q(K)(F*1),K;A(N)(F*1),P;C(T)(J*1),X;M	K,K;V	a0
A	G,l1+12(FP)
A	P,56a;A	J,G;A	T,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn12090(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	56a,P;A$28089048,X;a0:C	12(G),I;A(I)(F*1),F;S	J,F;C(P)(J*1),G;A	F,J;A	X,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13684(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;A	60a,F;A(F)(G*1),F
A	l0+8(FP),I
C(I)(F*1),O;C	9(O),O;A	O,O;Q(O)(G*1),O;S	I,F;M	O,O;c	a1;A	F,F;A(G)(F*1),I;A(I)(G*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;V	a1;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),G;a1:B	64a,F;A(G)(F*1),E;S$28,E
A E,r0+16(FP)
d
a2:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn13001(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,I;B	I,48a;A	G,(F)(I*1);C	4(G),O;A(O)(F*1),O;C	8(O),N;Q(F)(N*1),N;v	N;D	N,N;j	N,$8;AZ	a9;AI ·Fn13001_jt74(SB),T;U(T)(N*8);l$0x0F;l$0x1F;l$0x80;AF$0x412061DF;l$0x0F;l$0x1F;l$0x80;AF$0xBEDF9E20;U a0;l$0x0F;l$0x1F;l$0x80;AF$0xD61FF938;l$0x0F;l$0x1F;l$0x80;AF$0x29E006C7;U a1;l$0x0F;l$0x1F;l$0x80;AF$0xD616E14A;l$0x0F;l$0x1F;l$0x80;AF$0x29E91EB5;U a2;l$0x0F;l$0x1F;l$0x80;AF$0xD6253E66;l$0x0F;l$0x1F;l$0x80;AF$0x29DAC199;U a3;l$0x0F;l$0x1F;l$0x80;AF$0xD6061EC3;l$0x0F;l$0x1F;l$0x80;AF$0x29F9E13C;U a4;l$0x0F;l$0x1F;l$0x80;AF$0xDB5E1FBF;l$0x0F;l$0x1F;l$0x80;AF$0x24A1E040;U a5;l$0x0F;l$0x1F;l$0x80;AF$0xDB58F5C1;l$0x0F;l$0x1F;l$0x80;AF$0x24A70A3E;U a6;l$0x0F;l$0x1F;l$0x80;AF$0xDB52D1FA;l$0x0F;l$0x1F;l$0x80;AF$0x24AD2E05;U a7;a0:B	·_consts+144(SB),O;A(F)(O*1),O;S$168,O;A(O)(F*1),O;U	aa;a1:B	·_consts+144(SB),N;A(F)(N*1),N;S$172,N;A(N)(F*1),O;U	aa;a2:B	·_consts+144(SB),N;A(F)(N*1),N;S$176,N;A(N)(F*1),O;U	aa;a3:B	·_consts+144(SB),N;A(F)(N*1),N;S$180,N;A(N)(F*1),O;U	aa;a4:B	·_consts+144(SB),N;A(F)(N*1),N;S$120,N;A(N)(F*1),O;U	aa;a5:B	·_consts+144(SB),N;A(F)(N*1),N;S$184,N;A(N)(F*1),O;U	aa;a6:B	·_consts+144(SB),N;A(F)(N*1),N;S$16,N;A(N)(F*1),O;U	aa;a7:
A	G,l1+12(FP)
A	O,G;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn13513(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;B	·_consts+144(SB),I;A(F)(I*1),I;M	E,E;c	a8;C	188(I),J;A(J)(F*1),O;B	G,E
A	l1+12(FP),G
A	l0+8(FP),J
B	48a,I;U	aa;a8:C	192(I),J;A(J)(F*1),J;B	G,E
A	l1+12(FP),G
B	48a,I;A	J,O
A	l0+8(FP),J
U	aa;a9:W	O,O;aa:S$12,G;A(G)(F*1),G;M	O,O;c	ab;A$6,E;U	ac;ab:A	G,44a;B E,(g);R ·gcasmFwdFn11438(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	ad;B	32(G),F;C	16(E),G;A$12,(F)(G*1);C	8(E),G;B$0,(F)(G*1);A	E,G;B$94489280513,J;B	J,(F)(G*1);C	32(E),G;w$0,(F)(G*1);B	·_consts+856(SB),G;B(F)(G*1),G;C	20(E),J;B	G,(F)(J*1);B	·_consts+864(SB),G;A(G)(F*1),G;C	28(E),J;A	G,(F)(J*1);A	44a,G
A	l0+8(FP),J
B	48a,I;A	E,O;A$262,E;ac:C(J)(G*1),N;C(J)(G*1),G;C	8(G),G;A	G,G;A	E,(F)(G*1);A	N,G;A	O,(F)(G*1);A(F)(I*1),E;S$28,E
A E,r0+16(FP)
d
ad:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn1312(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C-4(O),N;A	N,68a;A$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;C-12(O),N;C-8(O),T;A	T,(F)(N*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$8635180,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a5;L	E,$-1;c	a6;B	32(F),I;A	68a,N;A(N)(I*1),G;A	56a,N;S$-8,N;A(N)(I*1),O;B	F,E;W	J,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn15388(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a5;M	E,E;c	a4;B	32(F),I
A	l0+8(FP),N
S$16,N;A(N)(I*1),O;C-16(O),J;L	O,$16;V	a0;W	I,I;U	a2;a0:A	J,N;A(N)(I*1),N;M	N,N;V	a1;W	I,I;U	a2;a1:A	N,N;A(N)(I*1),I;a2:M	I,I;c	a3;A	E,60a;A	J,64a;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn448(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A	60a,E
B	m+0(FP),F
A	64a,J;a3:A	E,G;A	J,O;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn443(SB)
B	m+0(FP),F
L	40(F),$0;V	a5;U	a6;a4:B	F,E;A$11,J;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1428(SB)
B	m+0(FP),F
L	40(F),$0;c	a6;a5:
d
a6:A	56a,E;A	E,80(F)
d

TEXT ·Fn13163(SB),$0-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),E;C	24(J),G;Q(G)(E*1),G;B	·_consts+872(SB),F;S	G,F;B	·_consts+880(SB),I;A(I)(E*1),I;C(I)(G*4),G;C	2(G),G;A	G,G;Q(E)(G*1),G;Q(F)(E*1),F;AQ$7,G;AM	a0;C	25(J),G;Q(E)(G*1),O;C	26(J),N;Q(E)(N*1),T;L	T,O;AE	a0;w	R9B,(E)(G*1);w	DIB,(E)(N*1);C	4(J),G;B(E)(G*1),O;ROLQ$32,O;B	O,(E)(G*1);a0:B	·_consts+888(SB),G;C(I)(F*4),F;A	F,F;A(F)(E*1),F;A(G)(E*1),G;AQ$16,F;AM	a1;C	25(J),I;Q(E)(I*1),I;B	·_consts+896(SB),O;C(O)(I*4),I;A	I,I;A(E)(I*1),I;U	a2;a1:W	I,I;a2:AQ$17,F;AM	a3;C	26(J),O;Q(E)(O*1),O;B	·_consts+896(SB),N;C(N)(O*4),O;A	O,O;C(I)(I*4),I;S(E)(O*1),I;a3:L	F,$262144;AM	a4;A	F,N;U	af;a4:AQ$19,F;AM	a7;C	27(J),O;Q(E)(O*1),O;S	I,I;B	·_consts+904(SB),N;A(E)(N*1),N;M	O,O;AW	DIB;Q	DIB,O;Aa	I,O;L	N,$-1;c	a5;C	2(O),I;U	a6;a5:A	O,I;a6:A	F,N;t$33554432,F;r$25,F;M	F,F;V	af;A	O,I;U	af;a7:AQ$20,F;AM	a8;C	8(J),O;A(O)(E*1),O;S	I,I;L	O,$13;Am	DIB;Q	DIB,O;Aa	I,O;A	O,I;U	ae;a8:AQ$18,F;AM	a9;C	53(J),O;Q(O)(E*1),O;B	·_consts+896(SB),N;C(N)(O*4),O;A	O,O;C(I)(I*4),I;S(E)(O*1),I;U	ae;a9:AQ$24,F;AM	aa;C	16(J),O;A(O)(E*1),O;t$1,O;S	I,I;Aa	I,O;A	O,I;U	ae;aa:AQ$21,F;AM	ad;C	27(J),O;Q(E)(O*1),O;L	O,$18;V	ab;C(I)(I*2),I;C	1(I),I;U	ae;ab:L	O,$34;V	ac;C(I)(I*2),I;C	2(I),I;U	ae;ac:C(I)(I*2),I;U	ae;ad:AQ$25,F;AM	ae;B	·_consts+904(SB),O;A(E)(O*1),O;S	I,I;L	O,$-1;AW	DIB;Q	DIB,O;Aa	O,I;ae:A	F,N;af:f	N,F;S	I,F;C(G)(F*4),G;A	G,G;A(G)(E*1),G;A	J,F;A	G,(E)(F*1)
d

TEXT ·Fn1317(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-32(O),I;A	I,60a;A	I,80(E);C	28(J),I;A(I)(F*1),J;C-12(O),I;C-8(O),N;A	N,(F)(I*1);C-16(O),I;C-4(O),N;A	N,(F)(I*1);S$-16,O;A$8635180,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a2;B	32(F),I
A	l0+8(FP),N
S$16,N;A(N)(I*1),N;C-16(N),T;A	T,T;A(T)(I*1),T;M	T,T;V	a0;S$16,N;A(N)(I*1),N;S$4,N;A(N)(I*1),N;A	60a,O;A	O,T;A	N,(I)(T*1);B	F,E;W	J,J;A$9202913,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a1;U	a2;a0:A	T,N;A(N)(I*1),J;A	56a,N;C-4(N),T;A(T)(I*1),G;S$-8,N;A(N)(I*1),O;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn15445(SB)
B	m+0(FP),F
L	40(F),$0;c	a2;a1:
d
a2:A	56a,E;A	E,80(F)
d

TEXT ·Fn13410(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);A$24,J;B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a0;A	E,56a;B	32(G),F;C	16(E),N;A$1,(F)(N*1);C	8(E),N;B$0,(F)(N*1);C	4(E),N;A	N,60a;A$22,(F)(N*1);A	E,N;B	N,64a;A$1,(F)(N*1)
A	l1+12(FP),N
A	N,N;Q(F)(N*1),N;C	20(E),T;A	T,T;w	R8B,(F)(T*1);C	21(E),N;A	N,N;w$0,(F)(N*1)
A	l0+8(FP),J
A$1,O;A$16,I;A	E,F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn13409(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),G;A	60a,F;A(F)(G*1),F;AQ$6,F;AR	a1;B	64a,I;A(I)(G*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;V	a1;AQ$7,F;AR	a2;A	56a,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;c	a1;a0:
d
a1:
d
a2:A	56a,J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
d

TEXT ·Fn13420(SB),$88-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),O;A	O,60a;C-16(O),F;A	F,68a;A	F,80(E);S$-4,O;W	G,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13419(SB);B 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),I;A	60a,N;C-4(N),T;A(T)(I*1),T;M	T,T;c	a5;B	E,72a;A	T,64a;A	68a,O;A	O,K
A	l1+12(FP),P
A	P,(I)(K*1);S$-12,N;A	T,(I)(N*1);B	F,E;A$2,J;A$9204944,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13870(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G;A	64a,J;C	4(J),F;A(F)(G*1),F;AQ$6,F;AM	a0;B	E,F;A	60a,N;B	72a,E;U	a5;a0:A	J,I;A(I)(G*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;c	a1;B	E,F;A	60a,N;B	72a,E;U	a5;a1:AQ$7,F;AM	a2;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB);B	72a,E
B	m+0(FP),F
A	60a,N;U	a5;a2:B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
B E,r0+16(FP)
d
a4:B	72a,E;B	G,F;A	60a,N;a5:A	N,80(F)
B E,r0+16(FP)
d

TEXT ·Fn13421(SB),$88-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),O;A	O,60a;C-16(O),F;A	F,68a;A	F,80(E);S$-4,O;A$1,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13419(SB);B 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),I;A	60a,N;C-4(N),T;A(T)(I*1),T;M	T,T;c	a5;B	E,72a;A	T,64a;A	68a,O;A	O,K
A	l1+12(FP),P
A	P,(I)(K*1);S$-12,N;A	T,(I)(N*1);B	F,E;A$2,J;A$9204944,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13870(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G;A	64a,J;C	4(J),F;A(F)(G*1),F;AQ$6,F;AM	a0;B	E,F;A	60a,N;B	72a,E;U	a5;a0:A	J,I;A(I)(G*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;c	a1;B	E,F;A	60a,N;B	72a,E;U	a5;a1:AQ$7,F;AM	a2;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB);B	72a,E
B	m+0(FP),F
A	60a,N;U	a5;a2:B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
B E,r0+16(FP)
d
a4:B	72a,E;B	G,F;A	60a,N;a5:A	N,80(F)
B E,r0+16(FP)
d

TEXT ·Fn13608(SB),$40-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	12(J),I;A(I)(F*1),I;C	4(I),O;A(O)(F*1),O;AQ$24,O;AR	a2;B	·_consts+904(SB),N;A(N)(F*1),N;L	N,$-1;c	a2;AQ$18,O;AR	a2;C	36(I),O;A(O)(F*1),O;M	O,O;c	a2;AQ$0,O;AM	a0;B	·_consts+160(SB),T;A(T)(F*1),T;S	O,T;A	T,T;A(T)(F*1),O;a0:B	·_consts+912(SB),T;A	I,I;Q(F)(I*1),I;A(T)(F*1),T;L	I,$1;c	a1;A	N,T;a1:C(O)(T*4),G;A	G,I;A(F)(I*1),F;L	F,$3;c	a2
B	E,m+0(FP)
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13607(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;a2:
d
a3:
d

TEXT ·Fn13738(SB),$40-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);S$136,J;B E,(g);A J,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),G
A	l0+8(FP),F
C	144(F),I;A$0,(G)(I*1);C	129(F),I;Q(I)(G*1),I;M	I,I;c	a0;C	120(F),I;A(G)(I*1),O;A(O)(G*1),N;C-1(N),T;A	T,(G)(O*1);L	N,$1;V	a0;A(I)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;B	32(G),G
A	l0+8(FP),F
a0:C	128(F),E;A$0,(G)(E*1);C	88(F),E;A(E)(G*1),E;C	20(E),J;C	8(E),I;Q(I)(G*1),I;C	32(E),O;A(J)(G*1),J;AQ$2,I;AM	a2;M	J,J;c	a1;C	16(E),I;A(G)(I*1),I;S$8,I;W	N,N;U	ab;a1:A	O,J;A$0,(G)(J*1);U	a5;a2:M	J,J;c	a3;C	16(E),I;A(G)(I*1),I;S$8,I;W	N,N;U	a7;a3:A	O,J;A$0,(G)(J*1);U	a5;a4:
d
a5:C	104(F),J;w$0,(G)(J*1);S$24,E;A(G)(E*1),E;C	81(F),J;k	G,J;C	112(F),I;S$108,F;M	E,E;Al(J);B	·_consts+632(SB),E;A(I)(G*1),J;A(F)(G*1),F;C(J)(J*2),J;AJ$2,J;S(G)(E*1),J;C	4(J),E;A	F,(G)(E*1)
d
a6:S$32,I;a7:A	I,T;Q(T)(G*1),T;M	T,T;V	a8;n	N;L	J,N;V	a6;U	a9;a8:A	O,J;A	N,(G)(J*1);U	a5;a9:A	J,N;U	a8;aa:S$16,I;ab:A	I,T;Q(T)(G*1),T;M	T,T;V	a8;n	N;L	J,N;V	aa;U	a9

TEXT ·Fn13806(SB),$0-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),E;C	9(J),G;Q(G)(E*1),G;M	G,G;c	a1;A	J,G;A(G)(E*1),F;A	F,I;C	8(J),O;Q(O)(E*1),N;A(E)(I*1),I;L	N,$10;V	a0;L	I,$1;V	a0;C	8(F),I;A(I)(E*1),I;C	12(F),N;A(N)(E*1),N;S$16,F;A(F)(E*1),F;A	F,(E)(O*1);S$4,J;A	N,(E)(J*1);A	I,(E)(G*1);M$65280,F;c	a1;A	I,G;A(E)(G*1),G;A	I,F;A	G,I;a0:A	F,G;C	1(I),F;A	F,(E)(G*1);a1:
d

TEXT ·Fn13883(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;A	80(E),I;C-16(I),N;A	N,80(E);B	·_consts+920(SB),T;Q(T)(F*1),T;M	T,T;V	a2;B	·_consts+808(SB),T;A(T)(F*1),T;M	T,T;c	a1;B	·_consts+768(SB),K;A(K)(F*1),K;M	K,K;V	a9;M	T,T;V	a0;W	K,K;U	a9;a0:A	T,G;U	a5;a1:W	K,K;A$8707961,T;U	a3;a2:B	·_consts+928(SB),T;A(T)(F*1),T;B	·_consts+936(SB),K;A(K)(F*1),K;S$20,T;a3:
B	E,m+0(FP)
A	I,60a;C-8(I),P;A	J,(F)(P*1);C-12(I),P;A	K,(F)(P*1);A	N,K;A	T,(F)(K*1);C-4(I),J;W	G,G;A$8633298,O;A	N,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn13850(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a4;W	E,E
A E,r0+16(FP)
d
a4:B	32(F),G;A	60a,J;C-4(J),I;A(I)(G*1),E;A	J,80(F)
A E,r0+16(FP)
d
a5:C	12(T),K;A(K)(F*1),K;M	K,K;c	a6;A	K,P;Q(P)(F*1),P;L	P,$1;V	a7;a6:S$32,T;A(T)(F*1),T;M	T,T;V	a5;U	a8;a7:C	104(K),T;A(T)(F*1),K;A	G,T;U	a9;a8:A	G,T;W	K,K;a9:B	·_consts+776(SB),P;B(F)(P*1),P;C	20(K),X;M	K,K;A$9160371,K;AC	X,K;j	P,$-1;V	aa;M	T,T;V	ac;W	G,G;U	ab;aa:A	K,T;A	P,K;U	a3;ab:A	G,P;U	aa;ac:C	12(T),P;A(P)(F*1),P;M	P,P;c	ad;A	P,X;Q(X)(F*1),X;L	X,$1;V	ae;ad:S$32,T;A(T)(F*1),T;M	T,T;V	ac;U	ai;ae:A	T,T;A(T)(F*1),T;M	T,T;V	af;C	68(P),T;A(T)(F*1),T;S$20,T;A(T)(F*1),P;U	aa;af:B	·_consts+488(SB),P;A(P)(F*1),P;M	P,P;c	ag;C	24(T),P;Q(P)(F*1),P;L	P,$149;V	ag;C	20(T),P;A(P)(F*1),P;M	P,P;V	ag;B	·_consts+944(SB),P;A(P)(F*1),P;M	P,P;V	ah;ag:S$20,T;A(F)(T*1),G;U	ab;ah:C	20(P),T;A(T)(F*1),P;U	aa;ai:W	G,G;U	ab

TEXT ·Fn14176(SB),$64-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	F,52a;S$-32,F;A	F,80(E);A	J,F;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn31601(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a1;L	E,$-2;V	a0;B	F,E;A$9722699,J;B E,(g);A J,8a;R ·gcasmFwdFn14149(SB)
B	m+0(FP),G
L	40(G),$0;V	a3;R Hp7(SB);U	a6;a0:B	F,E;B E,(g);R ·gcasmFwdFn14151(SB)
B	m+0(FP),G
L	40(G),$0;V	a3;R Hp7(SB);U	a5;a1:B	32(F),I
A	l0+8(FP),G
A	G,N;A(N)(I*1),N;M	N,N;c	a2;C	8(G),N;A(N)(I*1),T;L	T,$1;AW	R9B;Q	R9B,T;A	T,(I)(N*1);a2:A	52a,O;C-4(O),N;A$0,(I)(N*1);C-12(O),N;B$1,(I)(N*1);C-20(O),N;A$1,(I)(N*1);C-28(O),N;B$12884901889,T;B	T,(I)(N*1);C-16(O),N;C-12(O),T;A	T,(I)(N*1);S$-28,O;B	F,E;A	G,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn14156(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:
d
a4:A	52a,E;A	E,80(F)
d
a5:U	a5;a6:U	a6

TEXT ·Fn1419(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
B l1+16(FP),G
A	80(E),O;C-16(O),F;B	32(E),I;A	F,80(E);AN	G,G;AK	a0;W	G,G;U	a6;a0:
B	E,m+0(FP)
A	O,48a;A$2147483648,N;j	G,N;AM	a5;M	J,J;V	a1;A$-1,F;U	a2;a1:C	8(J),F;A(F)(I*1),F;a2:M	F,F;AU	a3;W	G,G;U	a6;a3:A	F,F;j	G,F;AR	a4;W	G,G;U	a6;a4:C-4(O),F;A	F,52a;A$0,(I)(F*1);C-8(O),F;A	G,(I)(F*1);C-12(O),F;A$0,(I)(F*1);S$-12,O;A$827,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn15180(SB)
B	m+0(FP),F
L	40(F),$0;V	a7;B	32(F),G;A	52a,J;A(J)(G*1),G;B	F,E;A	48a,O;U	a6;a5:A	F,O;A$2147483647,(I)(O*1);A$9102204,J;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13880(SB)
B	m+0(FP),F
L	40(F),$0;V	a7;B	F,E;A	48a,O;W	G,G;a6:A	O,80(E);A	G,E
A E,r0+24(FP)
d
a7:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn14315(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(J),I;Q(F)(I*1),O;M	O,O;V	a0;C	4(J),O;A(O)(F*1),N;A	J,T;A(F)(T*1),K;z	K,N;L	N,$4;AR	a0;A	K,N;A(N)(F*1),N;C	4(K),P;A	P,(F)(T*1);A(O)(F*1),O;z	K,O;S$-4,O;L	N,O;AM	a0;W	E,E;U	a1;a0:w$1,(F)(I*1);W	N,N;A$1,E;a1:M	G,G;c	a2;A	G,G;A	N,(F)(G*1);a2:M	E,E;V	a3;A	J,G;A(F)(G*1),J;C(N)(J*1),I;C	1(I),I;A	I,(F)(G*1);U	a4;a3:A$9844351,J;a4:A	J,E
A E,r0+16(FP)
d

TEXT ·Fn14350(SB),$72-36
H
B m+0(FP),E
D l0+8(FP),J
B l1+16(FP),G
D l2+24(FP),O
D l3+28(FP),I
B	32(E),F;A	80(E),I;A	I,56a;C-32(I),O;A	O,80(E);C-8(I),O;B$0,(F)(O*1);C	4(J),O;A(F)(O*1),O;B(F)(O*1),G;C-8(I),J;A	J,60a;B E,(g);A J,8a;B G,16a;R ·gcasmFwdFn14317(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;A	60a,J
B	l1+16(FP),G
B E,(g);A J,8a;B G,16a;R ·gcasmFwdFn14317(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;A	60a,J
A	l2+24(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn14316(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;A	56a,I;S$-24,I
A	l0+8(FP),J
A$-5,G;A	60a,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn14347(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:W	E,E
A E,r0+32(FP)
d
a1:M	E,E;V	a2;A	56a,J;A$-1,E;U	a9;a2:B	32(F),G;A	56a,J;C-16(J),I;Q(G)(I*1),I;L	I,$5;c	a3;A$-1,E;U	a9;a3:C-24(J),I;y(G)(I*1),X0;AH	X0,X0;V	a4;JPC	a5;a4:W	I,I;U	a8;a5:y	·gcf64_c3e0000000000000(SB),X1;AH	X0,X1;AR	a6;B$-9223372036854775808,I;U	a8;a6:y	·gcf64_43e0000000000000(SB),X1;AH	X1,X0;AR	a7;B$9223372036854775807,I;U	a8;a7:CVTTSD2SQ	X0,I;a8:
A	l3+28(FP),O
A	O,O;B	I,(G)(O*1)
A	l0+8(FP),I
S$80,I;f(G)(I*1),O;t$65527,O;u	O,(G)(I*1);W	E,E;a9:A	J,80(F)
A E,r0+32(FP)
d

TEXT ·Fn14370(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	O,I;A(I)(F*1),O;A	J,N;A(N)(F*1),J;z	J,O;L	O,$1073741822;Ad	a0;W	G,G;U	a4;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
B	I,48a;B	N,40a;C(O)(O*1),F;L	F,$1;A$1,O;BI	O,F;M	J,J;c	a1;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;U	a2;a1:A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;a2:M	E,E;c	a3
A	l1+12(FP),G
A	G,G;A(F)(G*1),J;B	40a,I;z(F)(I*1),J;S	E,J;A	J,(F)(G*1);B	48a,G;A(F)(G*1),J;z(F)(I*1),J;C(E)(J*2),J;A	J,(F)(G*1);A	E,(F)(I*1);M	E,E;a3:AW	CL;Q	CL,G;a4:A	G,E
A E,r0+24(FP)
d

TEXT ·Fn14425(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	ab;a0:
B	E,m+0(FP)
A	N,68a;B	32(E),I;C-16(N),O;A	O,64a;A	O,80(E);k	·_consts+952(SB),I;A(I),I;M	I,I;c	a1;B	64(E),T;D	I,I;j	T,I;AE	aa;B	56(E),T;AA$4,I;B(I)(T*1),K;B	8(I)(T*1),F;B	Ty5(SB),J;j	K,J;V	a9;B(F),I;A	G,J;s$-32;R	I;s$32
B	m+0(FP),G
L	40(G),$0;V	a4;B	32(G),I;U	a2;a1:A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),G
B	32(G),I;a2:M	E,E;V	a5;B	·_consts+960(SB),N;A(I)(N*1),N;M	N,N;c	a3;B	64(G),I;D	N,O;j	I,O;AE	a8;B	56(G),I;AA$4,O;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty6(SB),J;j	N,J;V	a7;A	E,60a;B(F),I;B	G,E;A$9599258,J;s$-32;R	I;s$32
B	m+0(FP),G
L	40(G),$0;V	a4;A	60a,E;U	a5;a3:A	64a,O;A	O,F;A$9599258,(I)(F*1);B	·_consts+968(SB),F;A(I)(F*1),J;B	G,E;A$9740230,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37939(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a4;A$2,J;B E,(g);A J,8a;R ·gcasmFwdFn37793(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;R Hp7(SB);U	a6;a4:W	E,E
A E,r0+16(FP)
d
a5:A	68a,F;A	F,80(G)
A E,r0+16(FP)
d
a6:U	a6;a7:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	K,E;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:U	ab

TEXT ·Fn14545(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;M	G,G;V	a0;W	J,J;U	a2;a0:C	28(G),J;A(J)(F*1),J;M	J,J;V	a1;W	J,J;U	a2;a1:A	J,J;A(F)(J*1),J;a2:C	8(O),I;A(I)(F*1),I;L	I,J;V	a3;M	J,J;V	a5;C	32(G),J;A(J)(F*1),J;M	J,J;c	a3;C	12(O),I;A(I)(F*1),I;M	I,I;c	a3;S$32,I;A(I)(F*1),I;M	I,I;c	a3;A	I,N;Q(N)(F*1),N;A	J,T;Q(T)(F*1),T;L	T,N;V	a6;n	I;n	J;U	a9;a3:C	4(O),J;A(J)(F*1),J;M	J,J;c	a4;C	16(O),I;A(I)(F*1),I;L	I,G;V	a4;A	J,G;A$1,(F)(G*1);a4:A$4,E
A E,r0+24(FP)
d
a5:A	O,J;A	G,(F)(J*1);A$5,E
A E,r0+24(FP)
d
a6:AB	R9B,J;AB	R8B,I;L	I,J;A$-1,J;A$1,I;BB	I,J;a7:M	J,J;V	a3;U	a5;a8:n	I;n	J;A	T,N;a9:M	N,N;c	aa;A	J,N;Q(N)(F*1),N;A	I,T;Q(T)(F*1),T;L	T,N;c	a8;A	T,E;A	N,T;A	E,N;U	a6;aa:W	J,J;U	a7

TEXT ·Fn14587(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	20(G),I;A(I)(F*1),I;M	I,I;c	a0;A	I,O;U	ai;a0:A$0,O;a1:c	a2;A	I,N;U	af;a2:A$0,N;a3:c	a4;A	I,T;U	ac;a4:A$0,T;a5:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	T,48a;A	N,52a;c	a6;A	O,56a;U	ab;a6:M	O,O;V	a7;C	76(J),I;A(F)(I*1),I;M	I,I;V	a7;B	·_consts+976(SB),I;S	J,I;Aa$2,(F)(I*1);A$8498094,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn14615(SB)
B	m+0(FP),E
L	40(E),$0;V	a9
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,N;A	48a,T;a7:Aa	T,N;M	N,N;V	a8;A$8867711,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn14615(SB)
B	m+0(FP),F
L	40(F),$0;V	a9;a8:
d
a9:
d
aa:
A	l1+12(FP),G
A	l0+8(FP),J
ab:A	I,N;A(F)(N*1),F;A	F,60a;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn14639(SB)
B	m+0(FP),E
L	40(E),$0;V	a9;B	32(E),F;A	60a,I;M	I,I;V	aa
A	l1+12(FP),G
A	l0+8(FP),J
A	56a,O;A	52a,N;A	48a,T;U	a6;ac:C	4(I),K;A(K)(F*1),K;M	K,K;c	ad;A	K,K;A(K)(F*1),K;L	K,$88;c	ae;ad:A	I,I;A(I)(F*1),I;M	I,I;V	ac;M	T,T;A	T,I;U	a4;ae:M	T,T;A	I,K;A	T,I;A	K,T;U	a5;af:C	4(I),T;A(T)(F*1),T;M	T,T;c	ag;A	T,T;A(T)(F*1),T;L	T,$60;c	ah;ag:A	I,I;A(I)(F*1),I;M	I,I;V	af;M	N,N;A	N,I;U	a2;ah:M	N,N;A	I,T;A	N,I;A	T,N;U	a3;ai:C	4(I),N;A(N)(F*1),N;M	N,N;c	aj;A	N,N;A(N)(F*1),N;L	N,$10;c	ak;aj:A	I,I;A(I)(F*1),I;M	I,I;V	ai;M	O,O;A	O,I;U	a0;ak:M	O,O;A	I,N;A	O,I;A	N,O;U	a1

TEXT ·Fn14637(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),I;C	24(G),N;A	N,60a;A(N)(I*1),T;M	T,T;V	a0;W	F,F;U	a2;a0:A	T,K;Q(K)(I*1),K;M	K,K;V	a1;W	F,F;U	a2;a1:C	1(T),J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),I;C	1(E),F;B	G,E
A	l0+8(FP),J
A	l2+16(FP),O
A	60a,N;a2:M	O,O;V	a3;W	G,G;U	a5;a3:A	O,T;Q(I)(T*1),T;M	T,T;V	a4;W	G,G;U	a5;a4:A	F,52a;C	1(O),J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),I;C	1(E),F;B	G,E
A	l0+8(FP),J
A	l2+16(FP),O
A	60a,N;A	F,G;A	52a,F;a5:B	·_consts+984(SB),T;S	J,T;A(I)(T*1),T;A	T,K;A(I)(K*1),K;k	K,I;D(I),I;B	64(E),K;j	K,I;AE	al;B	56(E),K;AA$4,I;B(I)(K*1),P;B	8(I)(K*1),I;B	Ty7(SB),K;j	P,K;V	ak;B(I),O;C(F)(G*1),G;C	2(G),G;A	T,J;B	I,F;s$-24;R	O;s$24
B	m+0(FP),I
L	40(I),$0;V	a6;A	E,56a;B	32(I),G;A	E,F;w$0,(G)(F*1);A	60a,O;A(O)(G*1),N;M	N,N;c	a7;A	N,T;Q(T)(G*1),T;w	R9B,(G)(F*1);M	T,T;c	ae;W	F,F;U	aj;a6:
d
a7:A	E,J;B	I,E;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	56a,I;C(E)(I*1),O
A	l2+16(FP),N
A	N,T;Q(T)(F*1),T;A	O,K;w	R9B,(F)(K*1);M	T,T;c	a8;W	E,E;U	ad;a8:A	60a,O;A(O)(F*1),N;M	N,N;c	a9;B	·_consts+984(SB),T
A	l0+8(FP),K
S	K,T;A(T)(F*1),J;A	J,T;A(T)(F*1),T;S$8,T;k	F,T;D(T),T;B	64(G),K;j	K,T;AE	ab;B	56(G),K;AA$4,T;B(T)(K*1),E;B	8(T)(K*1),F;B	Ty1(SB),T;j	E,T;V	aa;B(F),I;B	G,E;A	N,G;s$-24;R	I;s$24
B	m+0(FP),I
L	40(I),$0;V	a6;B	32(I),F;A	56a,I;A	60a,O;a9:A	I,(F)(O*1)
d
aa:B	T,J;B	Ty2(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:n	E;ad:C(E)(N*1),T;C	1(T),T;A	T,T;Q(T)(F*1),T;C(E)(O*1),K;C	1(K),K;A	K,K;w	R9B,(F)(K*1);M	T,T;V	ac;U	a8;ae:A	E,J;B	I,E;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	56a,J;C(E)(J*1),I;B	·_consts+992(SB),O;Q(O)(F*1),O;A	I,N;w	DIB,(F)(N*1);M	O,O;c	af;W	E,E;U	ah;af:A	J,E;B	G,I;U	a7;ag:n	E;ah:B	·_consts+1000(SB),O;S	E,O;Q(O)(F*1),O;C(E)(I*1),N;C	1(N),N;A	N,N;w	DIB,(F)(N*1);M	O,O;V	ag;U	af;ai:n	F;aj:C(F)(N*1),T;C	1(T),T;A	T,T;Q(T)(G*1),T;C(F)(E*1),K;C	1(K),K;A	K,K;w	R9B,(G)(K*1);M	T,T;V	ai;U	ae;ak:B	P,E;B	K,J;B	Ty2(SB),G;R	Tsig(SB);al:R	Tbnd(SB);AP	E,E

TEXT ·Fn14640(SB),$88-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M	O,O;c	a0;B	32(E),F;C	24(O),N;A(N)(F*1),T;M	T,T;c	a0;A	T,K;Q(K)(F*1),K;M	K,K;c	a0;n	T;U	a2;a0:
d
a1:n	T;a2:AB	R10B,K;L	K,$127;AZ	a3;B	·_consts+1008(SB),P;C(P)(K*4),K;A	K,K;A(K)(F*1),K;r$6,K;t$1,K;U	a4;a3:W	K,K;a4:M	K,K;V	a5;A	T,K;Q(K)(F*1),K;M	K,K;V	a1;U	a0;a5:
B	E,m+0(FP)
A	N,60a;C	68(J),T;A(T)(F*1),T;S$28,T;A(T)(F*1),K;M	K,K;c	a7
A	J,l0+8(FP)
A	T,56a;A$550,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn14611(SB)
B	m+0(FP),E
L	40(E),$0;V	a9;B	32(E),G;A	56a,F;A(F)(G*1),F;M	F,F;c	a6;A	60a,N;B	G,F;U	a8;a6:
A	l0+8(FP),J
A	60a,N;B	G,F;a7:C	256(J),G;A(G)(F*1),G;M	G,G;c	a0;a8:A(F)(N*1),G;A	G,I;Q(F)(I*1),I;M	I,I;c	aa;A	G,52a;U	ac;a9:
d
aa:A	G,(F)(N*1);U	a0;ab:B	G,E;A	48a,G;ac:A	G,F;B	F,72a;n	G;A	G,48a;A	G,G;B	G,64a;AB	SIB,J;B E,(g);A J,8a;R ·gcasmFwdFn14713(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;B	72a,I;w	AL,(F)(I*1);B	64a,I;Q(I)(F*1),I;M	I,I;V	ab;A	52a,G;A	60a,N;U	aa

TEXT ·Fn14966(SB),$72-12
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;B	32(E),O;L	I,$65536;AK	a0;R Hp7(SB);U	ae;a0:C-32(N),I;A	I,80(E);M	J,J;c	a6
B	E,m+0(FP)
B	·_consts+1016(SB),I;S	J,I;B	·_consts+1024(SB),N;S	J,N;A	J,T;A(T)(O*1),G;A(I)(O*1),I;A(N)(O*1),O;M	G,G;c	a2
A	J,l0+8(FP)
M	O,O;c	a1;B	64(E),N;D	O,O;j	N,O;AE	ad;B	56(E),N;B	O,T;AA$4,O;B(O)(N*1),K;B	8(O)(N*1),F;B	Ty1(SB),N;j	K,N;V	ac;A	I,44a;B	T,56a;B	O,48a;B(F),O;A	I,J;s$-16;R	O;s$16
B	m+0(FP),E
L	40(E),$0;V	a5;B	64(E),I;B	56a,O;j	I,O;AE	ab;B	56(E),I;B	48a,O;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty1(SB),J;j	N,J;V	aa;B(F),I;A	44a,J
A	l0+8(FP),G
s$-16;R	I;s$16
B	m+0(FP),I
L	40(I),$0;c	a7;U	a5;a1:A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),J
U	a3;a2:M	O,O;V	a4;a3:B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),I
U	a7;a4:B	64(E),N;D	O,O;j	N,O;AE	a9;B	56(E),N;AA$4,O;B(O)(N*1),T;B	8(O)(N*1),F;B	Ty1(SB),O;j	T,O;V	a8;B(F),O;A	J,G;A	I,J;s$-16;R	O;s$16
B	m+0(FP),I
L	40(I),$0;c	a7;a5:
d
a6:B	E,I;a7:S$32,80(I)
d
a8:B	T,E;B	O,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	N,E;B	Ty2(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:B	K,E;B	N,J;B	Ty2(SB),G;R	Tsig(SB);ad:R	Tbnd(SB);ae:U	ae

TEXT ·Fn1502(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(F)(N*1),N;M	N,N;V	a1;C	16(J),N;A(N)(F*1),N;C-16(N),T;A	T,K;A(K)(F*1),K;M	K,K;V	a0;S$16,N;A(N)(F*1),N;S$4,N;A(N)(F*1),N;A	I,T;A	N,(F)(T*1);W	J,J;A$9202913,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;U	a2;a0:
A	G,l1+12(FP)
A	T,60a;A	K,G;C-12(N),J;A(J)(F*1),J;S$12,J;A(G)(F*1),G;A	G,52a;A(J)(F*1),G;A	G,48a;B E,(g);R ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F
A	l1+12(FP),N
C	8(N),T;A$775,(F)(T*1);A	N,N;A	E,(F)(N*1);A	48a,J;S$8,J;A	52a,O;A	60a,I;A	E,F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn1503(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;U	a2;a1:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a3;B	G,F;a2:A	56a,E;A	E,80(F)
d
a3:
d

TEXT ·Fn15044(SB),$0-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),E;C	4(J),F;A(F)(E*1),F;C	8(G),J;A(J)(E*1),J;S$4,J;A(J)(E*1),J;L	J,F;V	a2;C	36(G),F;A(F)(E*1),J;M	J,J;c	a4;C	20(G),N;A(E)(N*1),N;C	56(G),T;A(E)(T*1),T;L	T,N;V	a0;C	16(G),N;A(E)(N*1),N;L	N,O;c	a1;a0:C	54(G),I;w$1,(E)(I*1);S$24,G;A$2,(E)(G*1);C	1(J),G;A	G,(E)(F*1);U	a2;a1:S$24,G;A(E)(G*1),F;L	F,$2;c	a3;a2:
d
a3:A	I,(E)(G*1)
d
a4:C	24(G),J;A	I,(E)(J*1);C	16(G),J;A	O,(E)(J*1);A$1,(E)(F*1);C	56(G),F;A(E)(F*1),F;S$20,G;A	F,(E)(G*1)
d

TEXT ·Fn15083(SB),$80-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M	J,J;V	a0;A$-1,E;U	a5;a0:B	32(E),F;C	20(J),I;Q(F)(I*1),I;M$7,I;c	a1;A$-1,E;U	a5;a1:M	O,O;c	a7;M	G,G;V	a2;A$-1,E;U	a5;a2:
A	O,l2+16(FP)
C	12(J),I;A(I)(F*1),I;C	8(J),N;A	N,52a;A(N)(F*1),T;z	T,I;L	O,I;AE	a4
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15076(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;AK	a3;A$-1,E;U	a5;a3:B	32(F),I;A	52a,N;A(N)(I*1),T;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
B	I,F;a4:B	F,64a;A	J,I;B	I,56a;S(F)(I*1),T;A	T,J;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	52a,F;B	64a,I;A(I)(F*1),N
A	l2+16(FP),T
S	T,N;A	N,(I)(F*1);B	56a,F;A(I)(F*1),F;S	N,F;A	F,F;w$0,(I)(F*1);W	E,E;a5:
A E,r0+24(FP)
d
a6:W	E,E
A E,r0+24(FP)
d
a7:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn15087(SB),$40-12
H
B m+0(FP),E
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	ac;a0:B	32(E),I;C-32(N),O;A	O,80(E);k	·_consts+1032(SB),I;D(I),I;B	64(E),O;j	O,I;AE	ab;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty5(SB),J;j	N,J;V	aa
B	E,m+0(FP)
B(F),G;A$20,J;R	G
B	m+0(FP),G
L	40(G),$0;V	a2;M	E,E;c	a4;B	32(G),I;C	12(E),O;A$3,(I)(O*1);C	4(E),O;B$1099511627776,N;B	N,(I)(O*1);B	·_consts+1032(SB),O;k	O,I;D(I),I;B	64(G),O;j	O,I;AE	a9;B	56(G),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty5(SB),J;j	N,J;V	a8;A	E,28a;B(F),I;B	G,E;A$256,J;R	I
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),I;A	28a,J;C	16(J),O;A	E,(I)(O*1);M	E,E;c	a1;A	J,F;A	E,(I)(F*1);A	E,F;w$0,(I)(F*1);U	a5;a1:B	·_consts+1040(SB),O;k	O,I;D(I),I;B	64(G),O;j	O,I;AE	a7;B	56(G),O;AA$4,I;B(I)(O*1),E;B	8(I)(O*1),F;B	Ty6(SB),I;j	E,I;V	a6;B(F),I;B	G,E;R	I
B	m+0(FP),G
L	40(G),$0;c	a3;a2:W	E,E
A E,r0+8(FP)
d
a3:W	J,J;U	a5;a4:W	J,J;a5:S$32,80(G);A	J,E
A E,r0+8(FP)
d
a6:B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	N,E;B	Ty2(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:AP	E,E;U	ac

TEXT ·Fn15349(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	J,J;c	a1;M	G,G;c	a0;B	32(E),F;A	G,I;A$0,(F)(I*1);A	J,O;Q(O)(F*1),O;L	O,$58;c	a3;A$1,G;U	a5;a0:W	E,E;U	a2;a1:W	E,E;a2:
A E,r0+16(FP)
d
a3:A	J,E;U	a2;a4:C(G)(J*1),N;A	N,N;Q(F)(N*1),O;n	G;a5:Q	DIB,O;M	O,O;c	a3;L	O,$58;V	a4;C(G)(J*1),O;A	O,N;Q(F)(N*1),F;M	F,F;c	a3
B	E,m+0(FP)
B	I,48a;A	O,44a;v	G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15577(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a7;M	E,E;V	a6;W	E,E
A E,r0+16(FP)
d
a6:B	32(F),G;B	48a,F;A	E,(G)(F*1);A	44a,E
A E,r0+16(FP)
d
a7:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn154(SB),$96-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;A	80(E),N;C-16(N),T;A	T,80(E);C	16(G),K;A(K)(F*1),K;C-3(K),P;L	P,$4;AU	a5;L	K,$3;V	a1;C	20(G),K;f(F)(K*1),K;C	22(G),P;A	P,P;Q(P)(F*1),P;W$28261,K;W$100,P;Aa	K,P;M	P,P;c	a0;W	K,K;U	ac;a0:A$1,K;U	ac;a1:L	K,$5;V	a3;C	20(G),K;A(F)(K*1),K;C	24(G),P;A	P,P;Q(P)(F*1),P;W$1918989427,K;W$116,P;Aa	K,P;M	P,P;c	a2;W	K,K;U	ac;a2:A$1,K;U	ac;a3:L	K,$7;V	ab;C	20(G),K;A(F)(K*1),K;C	23(G),P;A	P,P;A(P)(F*1),P;W$1920103779,K;W$1953391986,P;Aa	K,P;M	P,P;c	a4;W	K,K;U	ac;a4:A$1,K;U	ac;a5:L	P,$8;AU	a9;L	K,$8;V	a7;C	20(G),K;B(F)(K*1),K;B$7809653462537629289,P;j	K,P;c	a6;W	K,K;U	ac;a6:A$1,K;U	ac;a7:L	K,$11;V	ab;C	20(G),K;C	23(G),P;A	P,P;B$7954890152741135730,X;BH(F)(K*1),X;B$8315161612809040501,K;BH(F)(P*1),K;As	X,K;AN	K,K;c	a8;W	K,K;U	ac;a8:A$1,K;U	ac;a9:L	K,$16;V	aa;C	20(G),K;B(F)(K*1),K;C	28(G),P;A	P,P;B$6874010861743337065,X;BH	K,X;B$7310575178854198885,K;BH(F)(P*1),K;As	X,K;AN	K,K;Al	R10B;Q	R10B,K;U	ac;aa:L	K,$18;V	ab;C	20(G),K;B(F)(K*1),K;C	28(G),P;A	P,P;C	36(G),X;A	X,X;f(F)(X*1),X;B$6874010861743337065,Z;BH	K,Z;B$7017839073089909875,K;BH(F)(P*1),K;As	Z,K;BH$25972,X;As	K,X;AN	X,X;Al	R10B;Q	R10B,K;U	ac;ab:W	K,K;ac:
B	E,m+0(FP)
A	N,76a;M	K,K;c	ah;C-8(J),K;A	K,K;Q(K)(F*1),F;M	F,F;V	ad;L	O,$2;Al	CL;Q	CL,G;U	ai;ad:L	O,$2;V	ae;A$1,G;U	ai;ae:
A	O,l2+16(FP)
A$3,O;A	T,N;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn158(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	aj
A	l2+16(FP),G
L	G,$1;c	af;B	32(F),G;C	8(E),I;Q(I)(G*1),G;L	G,$1;AW	CL;Q	CL,G;U	ag;af:A	E,84a;A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	aj;B	G,F;A	E,G;A	84a,E;ag:A	G,80a;A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),G
L	40(G),$0;V	aj;B	G,E;A	76a,N;A	80a,G;U	ai;ah:B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn13588(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	aj;A	76a,N;A	E,G;B	F,E;ai:A	N,80(E);A	G,E
A E,r0+24(FP)
d
aj:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn15491(SB),$48-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),G;A	96(E),F;A	G,I;z	F,G;L	G,$65536;AK	a0;R Hp7(SB);U	ac;a0:C-32(I),G;A	G,80(E);M	J,J;c	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B E,(g);A J,8a;R ·gcasmFwdFn15401(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),F
A	l0+8(FP),I
C	32(I),O;A(O)(F*1),J;S$40,I;A(I)(F*1),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15488(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),I
A	l0+8(FP),J
C	8(J),O;A(O)(I*1),O;M	O,O;c	a1;B	·_consts+1040(SB),N;k	N,I;D(I),I;B	64(E),N;j	N,I;AE	ab;B	56(E),N;AA$4,I;B(I)(N*1),T;B	8(I)(N*1),F;B	Ty6(SB),I;j	T,I;V	aa;B(F),G;A	O,J;s$-16;R	G;s$16
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),I
A	l0+8(FP),J
a1:C	48(J),O;A(O)(I*1),O;M	O,O;c	a2;B	·_consts+1040(SB),N;k	N,I;D(I),I;B	64(E),N;j	N,I;AE	a9;B	56(E),N;AA$4,I;B(I)(N*1),T;B	8(I)(N*1),F;B	Ty6(SB),I;j	T,I;V	a8;B(F),G;A	O,J;s$-16;R	G;s$16
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),I
A	l0+8(FP),J
a2:C	52(J),O;A(O)(I*1),O;M	O,O;c	a3;A	O,J;B E,(g);A J,8a;R ·gcasmFwdFn15766(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),I
A	l0+8(FP),J
a3:k	·_consts+1040(SB),I;D(I),I;B	64(E),O;j	O,I;AE	a7;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty6(SB),I;j	N,I;V	a6;B(F),G;s$-16;R	G;s$16
B	m+0(FP),G
L	40(G),$0;V	a5;B	G,E;a4:S$32,80(E)
d
a5:
d
a6:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:B	T,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	T,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn15548(SB),$56-12
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;B	32(E),O;L	I,$65536;AK	a0;R Hp7(SB);U	ac;a0:C-32(N),I;A	I,80(E);M	J,J;c	a6
B	E,m+0(FP)
A	J,l0+8(FP)
C	20(J),I;A(I)(O*1),N;M	N,N;c	a1;A	I,44a;A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn15073(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),O;A	44a,I;A$0,(O)(I*1)
A	l0+8(FP),J
a1:C	12(J),I;A(I)(O*1),I;M	I,I;c	a2;A	I,J;B E,(g);A J,8a;R ·gcasmFwdFn15129(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),O
A	l0+8(FP),J
a2:C	8(J),I;A(I)(O*1),I;M	I,I;c	a3;A	J,N;B	64(E),T;D	I,I;A(N)(O*1),O;j	T,I;AE	ab;B	56(E),N;AA$4,I;B(I)(N*1),T;B	8(I)(N*1),F;B	Ty5(SB),I;j	T,I;V	aa;B(F),G;A	O,J;s$-16;R	G;s$16
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),O
A	l0+8(FP),J
a3:C	16(J),I;A(I)(O*1),N;M	N,N;c	a4;A	I,44a;A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn15073(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),O;A	44a,I;A$0,(O)(I*1)
A	l0+8(FP),J
a4:k	·_consts+1040(SB),O;D(O),I;B	64(E),O;j	O,I;AE	a9;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty6(SB),I;j	N,I;V	a8;B(F),G;s$-16;R	G;s$16
B	m+0(FP),G
L	40(G),$0;c	a7;a5:
d
a6:B	E,G;a7:S$32,80(G)
d
a8:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	T,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn156(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	F,44a;C-16(F),I;B	32(E),O;A	I,80(E);M	G,G;V	a0;C	16(J),I;A(O)(I*1),I;S$268,I;A(I)(O*1),I;M	I,I;V	a1;a0:
A	J,l0+8(FP)
B E,(g);A J,8a;R ·gcasmFwdFn13540(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;A	E,J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn13279(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),F
A	l0+8(FP),J
C-8(J),I;A	I,I;Q(I)(F*1),F;L	F,$1;V	a7;A	E,48a;S$-32,J;A	E,F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn290(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;B	F,G;A	48a,E;U	a7;a1:C-4(F),I;A	I,52a;A$0,(O)(I*1);C-4(F),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13543(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:M	E,E;V	a4;B	F,G;U	a7;a4:B	32(F),G;A	52a,J;A(J)(G*1),J;M	J,J;c	a5;B	F,G;U	a7;a5:C	4(E),J;Q(J)(G*1),J;AQ$6,J;AM	a6;B	F,G;U	a7;a6:A	E,J;n(G)(J*1);B	F,G;a7:A	44a,F;A	F,80(G)
A E,r0+16(FP)
d

TEXT ·Fn15679(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);A	G,J;A$11,G;A$9608194,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn15539(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),I
A	I,I;A(I)(F*1),G
A	l1+12(FP),J
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15573(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),I
C	4(I),N;A(N)(F*1),F;M	F,F;c	a0;A	N,60a
A	l1+12(FP),J
A$8,G;A$9609296,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn15539(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;A	60a,I;A(I)(F*1),G
A	l1+12(FP),J
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15574(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),I
C	8(I),N;A(N)(F*1),F;M	F,F;c	a2
A	l1+12(FP),J
A$1,G;A$9718121,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn15539(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),I
S$8,I;U	a1;a0:
A	l1+12(FP),J
A$8,G;A$9608263,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn15539(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),I
S$8,I;a1:A	I,I;A(F)(I*1),G
A	l1+12(FP),J
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15574(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;a2:
A	l1+12(FP),J
A$3,G;A$9791109,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn15539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a4;a3:
d
a4:
d

TEXT ·Fn15709(SB),$40-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	ab;a0:B	32(E),I;C-32(T),N;A	N,80(E);C	272(J),N;A(N)(I*1),N;M	N,N;c	a8;C	32(N),T;A(T)(I*1),T;M	T,T;c	a6;B	64(E),I;D	T,T;j	I,T;AE	aa;B	56(E),I;AA$4,T;B(I)(T*1),K;B	8(I)(T*1),F;B	Ty0(SB),I;j	K,I;V	a9
B	E,m+0(FP)
A	J,l0+8(FP)
A	N,28a;B(F),I;R	I
B	m+0(FP),I
L	40(I),$0;V	a7;B	32(I),E
A	l0+8(FP),G
C	52(G),F;A(F)(E*1),F;M	F,F;V	a1;A	28a,N;B	E,G;B	I,E;B	G,I;U	a6;a1:S$36,G;A(G)(E*1),G;M	G,G;V	a2;A	28a,N;B	E,G;B	I,E;B	G,I;U	a6;a2:S$16,G;A(G)(E*1),G;M	G,G;V	a3;A	28a,N;B	E,G;B	I,E;B	G,I;U	a6;a3:A	G,J;Q(J)(E*1),J;L	J,$47;c	a4;A	28a,N;B	E,G;B	I,E;B	G,I;U	a6;a4:n	G;Q(G)(E*1),G;L	G,$62;c	a5;A	28a,N;B	E,G;B	I,E;B	G,I;U	a6;a5:C	58(F),G;u$1,(E)(G*1);A	28a,N;B	E,G;B	I,E;B	G,I;a6:C	16(N),G;A$1,(I)(G*1);U	a8;a7:
d
a8:S$32,80(E)
d
a9:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:AP	E,E;U	ab

TEXT ·Fn15761(SB),$72-12
H
B m+0(FP),E
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:B	32(E),I;C-32(N),O;A	O,80(E);k	·_consts+1032(SB),I;D(I),I;B	64(E),O;j	O,I;AE	a7;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty5(SB),J;j	N,J;V	a6
B	E,m+0(FP)
B(F),G;A$88,J;s$-24;R	G;s$24
B	m+0(FP),G
L	40(G),$0;V	a3;M	E,E;V	a1;W	J,J;U	a5;a1:A	E,52a;B	32(G),F;B	F,56a;A	E,J;A$88,O;B	G,E;W	G,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);A	52a,J;C	72(J),F;B	56a,I;A$-1,(I)(F*1)
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn15747(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),G;A	52a,J;C	28(J),I;A	E,(G)(I*1);M	E,E;c	a2;C	24(J),I;A$0,(G)(I*1);C	20(J),I;A	E,(G)(I*1);A	E,I;A$1,(G)(I*1);C	80(J),I;A$0,(G)(I*1);B	F,G;U	a5;a2:B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn15751(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
A E,r0+8(FP)
d
a4:W	J,J;a5:S$32,80(G);A	J,E
A E,r0+8(FP)
d
a6:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:AP	E,E;U	a8

TEXT ·Fn15810(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);B E,(g);R ·gcasmFwdFn15305(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a5;B	32(G),F
A	l0+8(FP),T
C	12(T),K;A(K)(F*1),J;M	E,E;V	a2;M	J,J;V	a0;C	4(T),K;A(K)(F*1),K;U	a1;a0:W	K,K;a1:C	36(T),P;n(F)(P*1);A	T,T;A(F)(T*1),O;B	G,E;A	K,G;A$18,I;W	N,N;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn15147(SB)
B	m+0(FP),F
L	40(F),$0;V	a5;W	E,E
A E,r0+16(FP)
d
a2:M	J,J;c	a3;A	T,I;A(F)(I*1),I;C	500(E),N;A	I,(F)(N*1);C	496(E),I;A	J,(F)(I*1);a3:C	152(T),I;A(I)(F*1),I;M	I,I;c	a4;C	156(T),N;A(N)(F*1),N;C	508(E),T;A	N,(F)(T*1);C	504(E),N;A	I,(F)(N*1);a4:A	E,68a;A	E,J;W	O,O;B	G,E
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn15268(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a5;A	E,64a;B	F,E;A	68a,J;B E,(g);A J,8a;R ·gcasmFwdFn15304(SB)
B	m+0(FP),G
L	40(G),$0;c	a6;a5:W	E,E
A E,r0+16(FP)
d
a6:A	64a,E
A E,r0+16(FP)
d

TEXT ·Fn15901(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;A(F)(G*1),F;C-2(F),I;D	I,I;j	I,$24;AZ	a7;AI ·Fn15901_jt21(SB),E;U(E)(I*8);l$0x0F;l$0x1F;l$0x80;AF$0xC3C21B3C;l$0x0F;l$0x1F;l$0x80;AF$0x3C3DE4C3;U a5;l$0x0F;l$0x1F;l$0x80;AF$0xC3C52DF9;l$0x0F;l$0x1F;l$0x80;AF$0x3C3AD206;U a4;l$0x0F;l$0x1F;l$0x80;AF$0xC3B3A2F0;l$0x0F;l$0x1F;l$0x80;AF$0x3C4C5D0F;U a1;l$0x0F;l$0x1F;l$0x80;AF$0xC3B3B23B;l$0x0F;l$0x1F;l$0x80;AF$0x3C4C4DC4;U a0;l$0x0F;l$0x1F;l$0x80;AF$0xC3C84AE8;l$0x0F;l$0x1F;l$0x80;AF$0x3C37B517;U a2;l$0x0F;l$0x1F;l$0x80;AF$0xC3C53678;l$0x0F;l$0x1F;l$0x80;AF$0x3C3AC987;U a3;l$0x0F;l$0x1F;l$0x80;AF$0xC3BF06CC;l$0x0F;l$0x1F;l$0x80;AF$0x3C40F933;U a6;l$0x0F;l$0x1F;l$0x80;AF$0xC3A53170;l$0x0F;l$0x1F;l$0x80;AF$0x3C5ACE8F;U a8;a0:A$16,E;U	a9;a1:A$36,E;U	a9;a2:A$52,E;U	a9;a3:A$32,E;U	a9;a4:W	G,G;U	aa;a5:A$12,E;U	a9;a6:A$24,E;U	a9;a7:L	F,$2000;c	a8;W	G,G;U	aa;a8:A$20,E;a9:C(E)(J*1),F;A	F,F;A(F)(G*1),G;aa:A	G,E
A E,r0+16(FP)
d

TEXT ·Fn16090(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	ab;B	32(E),F;C	4(J),I;A(I)(F*1),O;M	O,O;V	a0;W	O,O;U	a1;a0:A	O,O;A(F)(O*1),O;A(O)(F*1),O;a1:M	O,O;V	a2;W	E,E;U	a8;a2:S$8,O;A(O)(F*1),O;M	O,O;V	a3;W	E,E;U	a8;a3:S$4,O;A(O)(F*1),O;t$-2,O;L	O,$4;V	aa
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,52a;A	J,I;B	I,56a;A(I)(F*1),J;A$9357749,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15573(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;Ak	a9;B	32(F),I
A	l0+8(FP),O
S$16,O;A(I)(O*1),O;M	O,O;c	a5;A	E,48a;B	56a,O;A(O)(I*1),J;B	F,E;A$9843598,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15573(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;AK	a4;A$-1,E;U	a8;a4:B	32(F),I;A	48a,G;S	G,E;a5:A	E,44a;A	52a,G;A(I)(G*1),J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn15479(SB)
B	m+0(FP),G
L	40(G),$0;c	a7;a6:W	E,E
A E,r0+16(FP)
d
a7:A	44a,E;a8:
A E,r0+16(FP)
d
a9:A$-1,E
A E,r0+16(FP)
d
aa:A$-1,E
A E,r0+16(FP)
d
ab:A$-1,E
A E,r0+16(FP)
d

TEXT ·Fn16412(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);A$8,J;A$9131380,G;A$67,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a0;M	E,E;c	a4;B	32(F),N
A	l0+8(FP),T
A	T,T;B(N)(T*1),J;A	E,T;B	J,(N)(T*1);C	4(E),T;A$0,(N)(T*1);A$4294901760,N;AN	J,N;c	a3;A	E,56a;A	T,60a;B	J,G;AG$32,J;r$16,G;B	F,E;A$9131380,O;A$74,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18843(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a0;B	32(F),I;A	60a,N;A	E,(I)(N*1);M	E,E;V	a2;B	F,E;W	J,J;A$9131380,G;A$60,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;A	56a,J;A$9131380,G;A$61,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
L	40(F),$0;c	a1;a0:W	E,E
A E,r0+16(FP)
d
a1:W	E,E
A E,r0+16(FP)
d
a2:A	56a,E
A E,r0+16(FP)
d
a3:
A E,r0+16(FP)
d
a4:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn16418(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	292(J),N;A	N,60a;A(N)(F*1),F;M	F,F;c	a1;A	F,J;A$1,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17205(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a5;M	E,E;Ak	a0;B	32(F),G;U	a2;a0:W	E,E;U	a7;a1:A$24127388,J;B E,(g);A J,8a;R ·gcasmFwdFn17197(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a5;B	32(G),F;A	60a,N;A	E,(F)(N*1);M	E,E;c	a8;A	E,J;A$1,O;W	I,I;B	G,E;A$9,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17205(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),G;B	E,F;a2:
A	l0+8(FP),I
S$296,I;A	I,56a;A(I)(G*1),J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn17985(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),F;A	56a,I;A$0,(F)(I*1)
A	l1+12(FP),G
M	G,G;V	a3;A$1,E;U	a7;a3:
A	l2+16(FP),O
M	O,O;V	a4;A$1,E;U	a7;a4:A	60a,I;A(I)(F*1),J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17210(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a6;a5:W	E,E
A E,r0+24(FP)
d
a6:A$1,E;a7:
A E,r0+24(FP)
d
a8:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn16430(SB),$56-12
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),N;A	I,T;z	N,I;B	32(E),N;L	I,$65536;AK	a0;R Hp7(SB);U	a7;a0:C-32(T),I;A	I,80(E);M	J,J;c	a4;C	16(J),I;A(I)(N*1),T;C-1(T),K;A	K,(N)(I*1);L	T,$1;AU	a4
B	E,m+0(FP)
A	J,l0+8(FP)
C	12(J),I;A(I)(N*1),I;M	I,I;c	a1;S$20,I;k	N,I;D(I),I;B	64(E),O;j	O,I;AE	a6;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty6(SB),I;j	N,I;V	a5;B(F),G;s$-24;R	G;s$24
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
a1:C	24(J),O;A	J,G;W	J,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18789(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G
A	l0+8(FP),F
S$4,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn16427(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G
A	l0+8(FP),F
S$20,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn19031(SB)
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
A$9133944,G;A$1489,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
L	40(F),$0;c	a3;a2:
d
a3:B	F,E;a4:S$32,80(E)
d
a5:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn16441(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	J,F;k	32(E),F;L(F),$129;V	a0;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;A$9133944,J;A$1773,G;A$9021743,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;A$20,J;A$356,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;W	E,E
A E,r0+16(FP)
d
a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A$24127568,J;B E,(g);A J,8a;R ·gcasmFwdFn17197(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;M	E,E;V	a1;B	G,E;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;A$9133944,J;A$1780,G;A$9021743,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;A$20,J;A$524295,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;W	E,E
A E,r0+16(FP)
d
a1:A	E,60a;A	E,J;W	O,O
A	l1+12(FP),I
B	G,E;A$104,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17218(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
A	60a,G;A	G,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn16438(SB)
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:A$1,E
A E,r0+16(FP)
d

TEXT ·Fn16615(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	748(J),I;A	I,60a;B$0,(F)(I*1);C	752(J),F;A	J,G;A	F,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn16616(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l0+8(FP),G
C	756(G),F;C	760(G),O;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn16940(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:W	E,E
A E,r0+16(FP)
d
a1:M	E,E;c	a2;W	E,E;U	a6;a2:B	32(F),G
A	l0+8(FP),F
C	1972(F),J;A(G)(J*1),J;M	J,J;V	a3;C	752(F),J;Aa$16,(G)(J*1);A	60a,J;Aa$456,(G)(J*1);U	a4;a3:A	60a,J;a4:C	2700(F),I;Q(G)(I*1),I;AQ$5,I;AM	a5;A$1,E;U	a6;a5:S$752,F;Aa$64,(G)(F*1);Aa$32,(G)(J*1);A$1,E;a6:
A E,r0+16(FP)
d

TEXT ·Fn16659(SB),$80-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	68(J),I;A(I)(F*1),I;C	4(I),N;A(N)(F*1),T;A(T)(F*1),K;M	K,K;c	a0;C	12(K),P;A(P)(F*1),P;A	P,(F)(T*1);M	K,K;a0:c	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,60a;A	N,68a;U	a3;a1:A(F)(N*1),E;A	I,G;B$0,(F)(G*1);A	E,(F)(N*1)
d
a2:
A	l0+8(FP),J
A	60a,I;A	68a,N;A	T,K;a3:A	K,56a;C	8(K),T;A	T,64a;A	J,P;A(F)(P*1),P;S$2008,P;Q(F)(P*1),P;A(T)(F*1),X;AQ$1,P;AM	a4;A	X,52a;C	16(X),I;A(F)(I*1),J;C	20(X),I;A(I)(F*1),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn18832(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),F;A	52a,X;a4:C	16(X),I;A(F)(I*1),J;A$9135660,G;A$65,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),F;A	64a,I;A(I)(F*1),J;A$9135660,G;A$66,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;A	56a,J;B E,(g);A J,8a;R ·gcasmFwdFn16305(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),F;A	68a,I;A(I)(F*1),N;A(N)(F*1),T;M	T,T;c	a5;C	12(T),K;A(K)(F*1),K;A	K,(F)(N*1);M	T,T;a5:V	a2;A	I,N;A	60a,I;U	a1;a6:
d

TEXT ·Fn16748(SB),$96-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);M	J,J;V	a0;W	E,E;U	ab;a0:B	32(E),F;C	2572(J),N;A(N)(F*1),N;M	N,N;V	a1;W	E,E;U	ab;a1:S$620,N;A(N)(F*1),N;M	N,N;V	a2;W	E,E;U	ab;a2:
B	E,m+0(FP)
A	I,l3+20(FP)
Aw$28,O,T;C(N)(T*1),K;A	K,K;A(K)(F*1),P;M	P,P;c	a3;C(N)(T*1),N;C	8(N),N;A	N,N;A(N)(F*1),F;M	F,F;V	a5;a3:A	G,G;A	I,J;A$2,O;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a7;M	E,E;V	a4;W	E,E;U	ab;a4:B	F,E
A	l3+20(FP),J
W	G,G;A$2,O;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a7;M	E,E;V	a9;W	E,E;U	ab;a5:B	K,80a;B	N,72a;A	G,G;A	I,J;A$2,O;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a7;M	E,E;V	a6;W	E,E;U	ab;a6:B	32(F),N;B	80a,T;A(T)(N*1),G;B	72a,T;A(T)(N*1),O;B	F,E
A	l3+20(FP),J
A$2,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18873(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a8;a7:W	E,E
A E,r0+24(FP)
d
a8:M	E,E;c	aa;a9:A$1,E;U	ab;aa:W	E,E;ab:
A E,r0+24(FP)
d

TEXT ·Fn16869(SB),$88-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),F;C	1896(J),I;A(I)(F*1),N;S$768,N;Q(F)(N*1),F;v	F;Q	DL,F;L	F,$3;AE	a0;A$2,E;U	a5;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,76a;A	G,J;A$1,G;A$2,O;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a2;B	F,E
A	l1+12(FP),J
A$2,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn18859(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a2;B	32(F),I;A	76a,N;A(N)(I*1),N;S$768,N;Q(I)(N*1),G;B	F,E
A	l1+12(FP),J
A$1,O;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a2;B	F,E
A	l1+12(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn18860(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;M	E,E;c	a1;A$1,E;U	a5;a1:B	G,F;a2:B	F,E;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$9123752,J;A$1644,G;A$8762540,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a3
A	l0+8(FP),J
A$80,G;A$786691,O;W	I,I;A	I,N;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+32(FP)
d
a4:W	E,E;a5:
A E,r0+32(FP)
d

TEXT ·Fn16875(SB),$88-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),F;C	908(J),I;A(F)(I*1),F;M	F,F;c	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,76a;A	G,J;A$16,G;A$2,O;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a2;M	E,E;c	a1;B	F,E
A	l1+12(FP),J
A$2,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn18859(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a2;M	E,E;c	a1;B	F,E
A	l1+12(FP),J
A$2,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn18859(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a2;M	E,E;c	a1;B	32(F),N;A	76a,T;A(T)(N*1),G
A	l0+8(FP),T
S$912,T;A(T)(N*1),O;B	F,E
A	l1+12(FP),J
A$1,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18873(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;M	E,E;c	a1;B	F,E
A	l1+12(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn18860(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;M	E,E;V	a0;B	G,F;U	a1;a0:B	G,E
A	l1+12(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn18860(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;M	E,E;V	a4;B	G,F;a1:B	F,E;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;A$9123752,J;A$1846,G;A$8710189,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
A$80,G;A$786691,O;W	I,I;A	I,N;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+32(FP)
d
a3:W	E,E
A E,r0+32(FP)
d
a4:A$1,E
A E,r0+32(FP)
d
a5:A$2,E
A E,r0+32(FP)
d

TEXT ·Fn16898(SB),$56-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:B	32(E),I;C-32(T),N;A	N,80(E);C	128(J),N;A(N)(I*1),T;M	T,T;c	a1;C	96(J),T;A(T)(I*1),T;L	T,$1;c	a5;a1:
B	E,m+0(FP)
A$1,(I)(N*1);C	2720(J),N;A(N)(I*1),N;M	N,N;c	a2;S$64,N;A(N)(I*1),N;M	N,N;c	a2;C	2728(J),O;B	64(E),T;D	N,N;A(O)(I*1),I;j	T,N;AE	a7;B	56(E),O;AA$4,N;B(O)(N*1),T;B	8(O)(N*1),F;B	Ty1(SB),O;j	T,O;V	a6
A	J,l0+8(FP)
A	G,l1+12(FP)
B(F),O;A	I,J;A$1,G;s$-24;R	O;s$24
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),I
A	l1+12(FP),G
A	l0+8(FP),J
a2:C	96(J),F;A$1,(I)(F*1);L	G,$-1;c	a5;C	2724(J),F;A(F)(I*1),F;M	F,F;c	a5;A	G,O;A$2,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn16348(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:
d
a4:B	F,E;a5:S$32,80(E)
d
a6:B	T,E;B	O,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn16968(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	60(J),F;A(F)(G*1),F;M	F,F;c	a3;M	J,J;V	a0;W	F,F;U	a2;a0:A	J,F;A(G)(F*1),F;M	F,F;c	a1;W	F,F;U	a2;a1:C	2000(J),F;A(F)(G*1),F;M	F,F;V	a2;C	4(J),I;A(G)(I*1),I;S$184,I;A(I)(G*1),F;a2:M	F,F;c	a3;A	F,I;A(I)(G*1),I;M	I,I;V	a6;a3:M	J,J;V	a4;W	F,F;U	a6;a4:A	J,F;A(G)(F*1),F;M	F,F;c	a5;W	F,F;U	a6;a5:C	1996(J),F;A(F)(G*1),F;M	F,F;V	a6;S$4,J;A(G)(J*1),J;S$180,J;A(J)(G*1),F;a6:A	F,E
A E,r0+16(FP)
d

TEXT ·Fn17004(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	4(J),I;A(I)(F*1),I;t$-257,I;L	O,I;c	a0;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$9121468,J;A$524,G;A$8765807,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$13,J;A$225,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;W	E,E
A E,r0+24(FP)
d
a0:
A	J,l0+8(FP)
C	8(J),I;A(I)(F*1),I;A	J,N;A(N)(F*1),F;A	I,J;A	G,O;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17317(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a2;B	32(F),G
A	l0+8(FP),F
S$5,F;Q(G)(F*1),F;AQ$0,F;AM	a1;C	4(E),F;A(G)(F*1),F;C	12(E),J;M	F,F;AW	DL;Q	DL,F;A	F,(G)(J*1);a1:
A E,r0+24(FP)
d
a2:B	F,E;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$9121468,J;A$530,G;A$8765807,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$13,J;A$105,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+24(FP)
d
a4:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn17014(SB),$72-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),F;C	20(J),I;A	I,52a;A(I)(F*1),N;AQ$2,N;AM	a0;A	J,I;B	I,56a;A(I)(F*1),J;A$9122547,G;A$369,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),I
S$4,I;A(I)(F*1),J;A$9122547,G;A$370,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;B	56a,I;B$0,(F)(I*1);A	52a,I;A(I)(F*1),N
A	l0+8(FP),J
a0:AQ$3,N;AM	a1;C	16(J),I;A(F)(I*1),J;A$9122547,G;A$375,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),J
C	12(J),I;B$0,(F)(I*1);A	52a,I;A(I)(F*1),N;a1:AQ$0,N;AM	a2;A$9122547,G;A$380,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;a2:
d
a3:
d

TEXT ·Fn17152(SB),$64-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;A	J,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn20024(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G
A	l0+8(FP),F
S$4,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn19968(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),I
C	8(I),N;A(N)(F*1),N;M	N,N;c	a1;A	N,52a;C	4(N),G;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn17140(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G;A	52a,F;S$8,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn17052(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G;A	52a,F;S$12,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn18570(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;A	52a,J;C	24(J),I;A(F)(I*1),I;M	I,I;c	a0;C	20(J),I;A(I)(F*1),J;A$9118582,G;A$44,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A	52a,J;a0:A$9118582,G;A$45,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),I
a1:S$36,I;A(I)(F*1),J;A$9125212,G;A$35,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a3
A	l0+8(FP),J
A$9125212,G;A$36,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;a2:
d
a3:
d

TEXT ·Fn1747(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),F;A	96(E),I;A	F,O;z	I,F;L	F,$65536;AK	a0;R Hp7(SB);U	a9;a0:
A	J,l0+8(FP)
B	32(E),F;C-16(O),I;A	I,80(E);C	8(G),I;Q(F)(I*1),I;L	I,$10;V	a1;A	G,I;A(I)(F*1),G;S$8,G;a1:
B	E,m+0(FP)
A	O,52a;A	G,48a;C-8(O),F;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1766(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;M	E,E;c	a2
A	l0+8(FP),N
S$-16,N;A	N,N;A(N)(I*1),J;A	48a,N;A	N,N;C	52(J),T;A(T)(I*1),T;S$12,T;k	I,T;D(T),T;B	64(F),K;A(N)(I*1),G;j	K,T;AE	a8;B	56(F),I;AA$4,T;B(I)(T*1),E;B	8(I)(T*1),I;B	Ty3(SB),N;j	E,N;V	a7;B(I),N;B	F,E;W	O,O;B	I,F;s$-24;R	N;s$24
B	m+0(FP),I
L	40(I),$0;V	a4;A	52a,G;B	I,F;U	a6;a2:A	52a,G;C-8(G),O;B(I)(O*1),I;AN	I,I;AK	a3;W	E,E;U	a6;a3:B	I,56a
A	l0+8(FP),J
S$-16,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn1564(SB);B 16a,E
B	m+0(FP),G
L	40(G),$0;c	a5;a4:W	E,E
A E,r0+24(FP)
d
a5:B	56a,F;j	E,F;SETGT	DL;Q	DL,E;B	G,F;A	52a,G;a6:A	G,80(F)
A E,r0+24(FP)
d
a7:B	N,J;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:U	a9

TEXT ·Fn17484(SB),$184-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;B	F,168a;A	80(E),I;A	I,60a;C-16(I),N;A	N,80(E);C	20(J),N;A	N,92a;A(N)(F*1),T;D	T,K;AI	1900(K),P;j	P,$9999;AE	a0;W	T,T;U	ac;a0:C	12(J),X;A(F)(X*1),X;M	X,X;AU	a1;W	T,T;U	ac;a1:C	16(J),Z;A(F)(Z*1),Z;D	Z,Y;AI	1(Y),N;j	N,$12;AE	a2;A	92a,N;W	T,T;U	ac;a2:
A	G,l1+12(FP)
A	O,l2+16(FP)
B	K,96a;A	Z,44a;A	J,K;C	4(J),Z;S$8,J;B	N,G;A$1,O;AA	G,O;A(F)(K*1),N;A(F)(Z*1),K;A(F)(J*1),Z;AN$5546,O;c	a3;A$31,P;U	a6;a3:AN$2640,O;V	a5;j	Y,$1;c	a4
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	92a,N;W	T,T;U	ac;a4:f	P,G;Aw$-1030792151,G,G;A	G,O;ROLL$30,G;ROLL$28,O;L	G,$42949672;A$28,G;A$29,P;CMOVQHI	P,G;M$3,T;A$28,T;CMOVQNE	T,G;L	O,$10737418;CMOVQHI	G,P;U	a6;a5:A$30,P;a6:D	X,G;j	P,G;AM	a7
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	92a,N;W	T,T;U	ac;a7:L	N,$59;Ad	a8
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	92a,N;W	T,T;U	ac;a8:L	K,$59;Ad	a9
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	92a,N;W	T,T;U	ac;a9:L	Z,$23;Ad	aa
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	92a,N;W	T,T;U	ac;aa:D	N,O;D	K,N;D	Z,T;B	T,K;As	N,T;As	O,T;AN	T,T;AK	ab
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	92a,N;W	T,T;U	ac;ab:C-8(I),F;A	F,F;B	F,160a;Aq$3600,K,F;Aq$60,N,I;k	I,F;k	O,F;B	F,152a;A	44a,F;L	F,$1;A$9,I;A$65533,O;CMOVQGT	O,I;AI(I)(Y*1),I;AI	1(I),I;Aw$153,I,I;S$2,I;f	I,I;A$3435973837,O;AO	O,I;AG$34,I;k	I,G;B	G,144a;L	F,$2;BJ	CL;Q	CL,G;B	96a,F;Ag	G,F;B	F,136a;AI	1900(F),G;k$67037,F;AN	G,G;CMOVQLT	F,G;Af	G,E;A$400,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	E,G;Af	G,G;Aq$-400,G,F;B	136a,I;AI(F)(I*1),O;AI(I)(F*1),F;AI	1900(F),F;Aq$146097,G,G;B	144a,I;k	I,G;Aq$365,O,I;k	I,G;B	G,144a;Af	F,E;A	E,72a;A$4,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	E,56a;A	72a,E;A$-100,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	56a,G;A	G,G;Af	G,G;B	144a,F;k	F,G;A	E,F;Af	F,F;k	F,G;Aq$86400,G,G;B	152a,F;k	F,G;B$-2243721600,F;k	F,G;B	160a,F;B	168a,I;B	G,(I)(F*1)
B	m+0(FP),E
A	l1+12(FP),G
B	I,F
A	l0+8(FP),J
A	60a,I
A	l2+16(FP),O
A	92a,N;A$1,T;ac:M	T,T;V	ad;W	G,G;U	ah;ad:C-8(I),T;D	G,G;Aq$86400,G,G;k(F)(T*1),G;AN	G,G;Ad	ae;B$9223372036854775807,T;BH	G,T;D	O,O;j	O,T;Ad	af;W	G,G;U	ah;ae:D	O,O;c	af;B$-9223372036854775808,T;Ag	G,T;j	O,T;AK	af;W	G,G;U	ah;af:k	O,G;C	40(J),O;B$0,(F)(O*1);C	32(J),T;B$0,(F)(T*1);C	24(J),K;B$0,(F)(K*1);C	16(J),P;B$0,(F)(P*1);C	8(J),X;B$0,(F)(X*1);A	J,Z;B$0,(F)(Z*1);B$-253402300800,Y;k	G,Y;B$-315569520000,N;j	N,Y;AE	ag;W	G,G;U	ah;ag:B	G,112a;A	P,88a;A	X,84a;B	Z,160a;B$0,(F)(K*1);B$0,(F)(T*1);B$0,(F)(O*1);B	G,E;A$86400,J;B E,(g);B J,8a;R ·gcasmH162(SB);B 16a,E;Aq$86400,E,G;B	112a,F;Ag	G,F
A	l0+8(FP),G
C	4(G),I;B	F,O;SARQ$63,F;AI(F)(E*1),N;B	N,104a;AI(F)(E*1),T;AI	719468(T),T;AI(F)(E*1),E;AI	573372(E),E;S$12,G;A	G,80a;AI	86400(O),G;AN	O,O;CMOVQLT	G,O;A	O,G;A$2443359173,F;AO	G,F;AG$43,F;A	84a,G;B	168a,K;A	F,(K)(G*1);Aw$3600,F,G;z	G,O;f	O,G;A$2290649225,F;AO	F,G;AG$37,G;Aw$60,G,F;z	F,O;f	O,F;A	G,(K)(I*1);B	160a,G;A	F,(K)(G*1);j	N,$-719468;CMOVQGT	T,E;A$146097,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;Aw$400,E,G;A	G,76a;D	E,G;Aq$-146097,G,G;B	104a,F;AI(G)(F*1),E;AI	719468(E),E;B	E,128a;k	F,G;B	G,152a;A$-1460,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	E,52a;B	128a,E;A$36524,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	E,48a;B	128a,E;A$-146096,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;B	128a,G;A	52a,F;S	F,G;A	48a,F;S	F,G;S	G,E;A	E,40a;A$-1460,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	E,68a;A	40a,E;A$36500,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	E,64a;A	40a,E;A$365,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	76a,G;S	E,G;A	G,76a;A	68a,G;D	G,G;B	152a,F;k	F,G;A	64a,F;D	F,F;k	F,G;D	E,F;Aq$-365,F,F;AI(F)(G*1),G;AI	719468(G),G;B	G,120a;C(G)(G*4),E;C	2(E),E;A$153,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;Aw$153,E,G;S$2,G;B	120a,F;j	F,$306;A$-9,F;A$3,I;Au	I,F;C(F)(E*1),I;C(F)(E*1),F;C-1(F),F;A	88a,O;B	168a,N;A	F,(N)(O*1);L	I,$3;BJ	DL;Q	DL,F;A	76a,I;C(F)(I*1),F;C-1900(F),F;A	92a,I;A	F,(N)(I*1);A	G,E;A$-5,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;B	120a,G;C(E)(G*1),G;C	1(G),G;A	80a,F;B	168a,I;A	G,(I)(F*1)
B	m+0(FP),E
A	60a,I;A$1,G;ah:A	I,80(E);A	G,E
A E,r0+24(FP)
d

TEXT ·Fn17500(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(J),I;A(F)(I*1),I;L	I,$5;c	a0;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;A$9128453,J;A$55,G;A$8412449,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;A$46,J;A$197,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;V	a6
d
a0:
A	G,l1+12(FP)
C	4(J),G;A(G)(F*1),G;S$4,G;A(F)(G*1),G;A	G,64a;S$36,G;A	G,68a;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn18622(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),F;A	68a,I;A$0,(F)(I*1)
A	l1+12(FP),G
M	G,G;c	a9;A	64a,N;S$44,N;A(N)(F*1),N;M	N,N;V	a1;A$0,T;U	a2;a1:A	N,T;A(T)(F*1),T;a2:V	a3;W	F,F;U	a4;a3:S$4,N;A(F)(N*1),F;a4:A	T,J;A	F,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18623(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;c	a5;A	E,60a;A	E,J;W	G,G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn18415(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;AU	a8;A	60a,E;a5:A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn18622(SB)
B	m+0(FP),G
L	40(G),$0;c	a7;a6:
d
a7:
d
a8:B	32(F),E;A	68a,G;A	60a,F;A	F,(E)(G*1)
d
a9:
d

TEXT ·Fn17559(SB),$88-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M	O,O;AU	a0;W	F,F;U	a2;a0:
A	G,l1+12(FP)
A	O,l2+16(FP)
A$2,J;B E,(g);A J,8a;R ·gcasmFwdFn17054(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a9;M	E,E;c	a3;A	E,68a;A	E,J;B	G,E
A	l2+16(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn17000(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a9;M	E,E;V	a1;B	F,G;A	68a,E;U	a3;a1:B	F,E
A	l1+12(FP),G
A	68a,F;a2:A	F,64a;M	F,F;A$-1,I;A$2,N;AC	N,I;A	G,J;A	I,G;A	F,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17142(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a9;M	E,E;V	a4;B	F,G;A	64a,E;a3:A	E,J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn17052(SB)
B	m+0(FP),G
L	40(G),$0;V	a9;U	aa;a4:A	E,60a;B	32(F),I
A	l0+8(FP),O
A	O,O;A(I)(O*1),I;M	I,I;V	a6;B	O,72a;B	F,E;B E,(g);R ·gcasmFwdFn19435(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a9;B	32(G),F;M	E,E;c	a5;C	24(E),I;A$11089,(F)(I*1);M	E,E;a5:B	72a,I;A	E,(F)(I*1);c	a8;B	G,F;A	E,I;A	60a,E;a6:A	I,J;A	E,G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn19448(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a9;M	E,E;c	a7;A$1,E;U	ab;a7:B	F,G;a8:B	G,E;A	60a,J;B E,(g);A J,8a;R ·gcasmFwdFn17140(SB)
B	m+0(FP),G
L	40(G),$0;c	aa;a9:W	E,E
A E,r0+24(FP)
d
aa:W	E,E;ab:
A E,r0+24(FP)
d

TEXT ·Fn17584(SB),$0-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),E;C	4(J),F;A(E)(F*1),F;C-1(G),J;U	a1;a0:A	I,J;a1:C	1(J),I;A	I,O;k	E,O;AB(O),O;M	O,O;Ak	a0;C(F)(O*2),O;A	O,O;Q(O)(E*1),O;AQ$3,O;AM	a0;U	a3;a2:v	J;a3:L	G,J;AZ	a4;A	J,I;k	E,I;AB(I),I;M	I,I;Ak	a4;C(F)(I*2),I;A	I,I;Q(I)(E*1),I;AQ$4,I;AR	a2;a4:C	1(J),G;A	G,G;w$0,(E)(G*1)
d

TEXT ·Fn17666(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	G,G;c	a0;W	F,F;U	a1;a0:B E,(g);R ·gcasmFwdFn17282(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a9;M	E,E;c	a4;A	E,G;A	G,F
B	m+0(FP),E
a1:A	G,68a;A	F,64a;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn17286(SB)
B	m+0(FP),E
L	40(E),$0;V	a9;A	68a,J;B E,(g);A J,8a;R ·gcasmFwdFn17288(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a9;B	32(G),F;M	E,E;V	a2;B	G,E;A	68a,G;W	I,I;A	64a,J;U	a5;a2:A	E,56a
A	l0+8(FP),O
C	72(O),I;A(I)(F*1),F;S$44,O;A	E,J;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17653(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a9;B	32(F),G;M	E,E;V	a3;B	F,E;B	G,F;W	I,I;A	64a,J;A	68a,G;U	a5;a3:A	56a,I;S$4,I;A(G)(I*1),I;M	I,I;AW	SIB;Q	SIB,I;B	F,E;B	G,F;A	64a,J;A	68a,G;U	a5;a4:B	G,E;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a9;A$9127586,J;A$189,G;A$8494992,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a9;A$16,J;A$524291,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),E
L	40(E),$0;V	a9;B	32(E),F;W	G,G;W	I,I;W	J,J;a5:A	I,60a;M	G,G;c	aa;C	36(G),O;A(F)(O*1),N;M	N,N;V	a8;C	24(G),O;A(F)(O*1),N;C-1(N),T;A	T,(F)(O*1);C	32(G),O;A(F)(O*1),T;C	20(G),K;A(F)(K*1),K;C(K)(N*4),N;C-4(N),N;A	N,N;A(F)(N*1),N;L	N,T;AM	ab;C	12(G),K;A(F)(K*1),P;A	T,X;z	N,T;A	P,Z;z	T,P;A	P,(F)(K*1);C-1(Z),K;t$15,K;AQ$0,T;AM	a7;v	T;M	K,K;c	a6;v	K;U	a7;a6:C	4(G),P;A(F)(P*1),Z;S$320,Z;A(F)(Z*1),Z;A	Z,(F)(P*1);A$15,K;a7:C	1(N),P;L	X,P;V	ad;U	ab;a8:C-1(N),G;A	G,(F)(O*1);U	aa;a9:W	E,E
A E,r0+16(FP)
d
aa:B E,(g);A J,8a;R ·gcasmFwdFn17285(SB)
B	m+0(FP),G
L	40(G),$0;V	a9;A	60a,E
A E,r0+16(FP)
d
ab:S$40,G;A$0,(F)(G*1);A	N,(F)(O*1);U	aa;ac:S$-2,T;ad:M	K,K;V	ae;C	4(G),K;A(F)(K*1),P;S$320,P;A(F)(P*1),P;A	P,(F)(K*1);A$15,K;U	af;ae:v	K;af:M	K,K;c	ag;v	K;U	ah;ag:C	4(G),P;A(F)(P*1),X;S$320,X;A(F)(X*1),X;A	X,(F)(P*1);A$15,K;ah:L	T,$2;V	ac;U	ab

TEXT ·Fn17737(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a5;B	32(E),G;C	8(J),F;A(F)(G*1),F;M	F,F;c	a4;S$16,J;A(J)(G*1),J;M	J,J;c	a3;C	12(J),I;A(G)(I*1),I;B	·_consts+1048(SB),O;A(O)(G*1),O;M	I,I;A$1,N;A$-1,T;AC	T,N;L	O,I;c	a0;A$1,P;A	N,T;U	ac;a0:C	4(J),O;A(G)(O*1),O;B	·_consts+1056(SB),K;A(K)(G*1),K;L	K,O;AK	a1;A$1,P;A	N,T;U	ac;a1:M	I,I;A$1,P;AC	P,T;L	K,O;AU	ac;M	O,O;AU	a2;W	T,T;U	ac;a2:A	J,K;A(G)(K*1),K;B	·_consts+1064(SB),X;A(X)(G*1),X;C(K)(O*4),K;C-4(K),K;C(X)(O*4),X;C-4(X),X;n	O;U	aa;a3:A$533,G;A$786690,F;U	a6;a4:A$533,G;A$786690,F;U	a6;a5:A$533,G;A$786690,F;a6:
B	E,m+0(FP)
A	F,52a;A	G,48a;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;A$9118823,J;A	48a,G;A$8810293,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;A$16,J;A	52a,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;c	a8;a7:W	E,E
A E,r0+16(FP)
d
a8:W	E,E
A E,r0+16(FP)
d
a9:S$-4,K;S$-4,X;aa:A	K,Z;A(Z)(G*1),Z;A	X,Y;A(Y)(G*1),Y;L	Y,Z;AR	ab;AZ	ac;v	O;L	O,$2;AK	a9;W	T,T;U	ac;ab:A	N,T;ac:M	T,T;Ak	af;S$8,F;A(F)(G*1),F;M	F,F;A$0,O;AC	J,O;M	O,O;c	ae;C	12(F),O;A(G)(O*1),O;L	O,I;V	ai;C	4(J),O;A(G)(O*1),O;C	4(F),T;A(T)(G*1),T;L	T,O;Ak	ai;M	I,I;A$-1,I;AC	P,I;L	T,O;AU	aj;M	O,O;Ad	ad;A	J,J;A(G)(J*1),J;A	F,F;A(F)(G*1),F;C(J)(O*4),J;C-4(J),J;C(F)(O*4),F;C-4(F),F;n	O;U	al;ad:W	G,G;U	ag;ae:A$-1,G;U	ag;af:A$538,G;A$123,F;U	a6;ag:M	G,G;Ak	ah;A$538,G;A$123,F;U	a6;ah:A	P,E
A E,r0+16(FP)
d
ai:A	N,G;U	ag;aj:A	I,N;U	ai;ak:S$-4,J;S$-4,F;al:A	J,T;A(T)(G*1),T;A	F,K;A(K)(G*1),K;L	K,T;AR	ai;AZ	aj;v	O;L	O,$2;AK	ak;W	G,G;U	ag

TEXT ·Fn18183(SB),$72-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),F;A	80(E),T;C-16(T),K;A	K,80(E);C-4(T),K;A$0,(F)(K*1);C-8(T),P;A$0,(F)(P*1);M	J,J;V	a0;W	G,G;U	a9;a0:L	T,$8;c	a1;C-8(T),X;C	68(J),Z;A(Z)(F*1),Z;A	X,X;A	Z,(F)(X*1);a1:L	T,$4;c	a2;C-4(T),X;C	72(J),Z;A(Z)(F*1),Z;A	X,X;A	Z,(F)(X*1);a2:
B	E,m+0(FP)
A	T,56a;M	N,N;c	a4;A(K)(F*1),N;M	N,N;c	a4
A	G,l1+12(FP)
A	O,l2+16(FP)
A	P,60a;A	G,J;A	I,G;A$8438167,O;A	N,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18891(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a5;M	E,E;V	a3;B	F,E;A	56a,T;W	G,G;U	a9;a3:B	32(F),N;B	F,E
A	l1+12(FP),G
A	l2+16(FP),O
A	56a,T;A	60a,P;B	N,F;a4:A(F)(P*1),I;M	I,I;c	a8;A	G,J;A	O,G;A$9137268,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18891(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a6;a5:W	E,E
A E,r0+32(FP)
d
a6:M	E,E;V	a7;B	F,E;A	56a,T;W	G,G;U	a9;a7:B	F,E;A	56a,T;a8:A$1,G;a9:A	T,80(E);A	G,E
A E,r0+32(FP)
d

TEXT ·Fn18322(SB),$224-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;B	F,208a;A	80(E),I;A	I,4a;C-64(I),O;A	O,80(E);A	J,N;B(F)(N*1),N;A	G,T;Ag(F)(T*1),N;B$144115188075855870,T;k	T,N;B	N,104a;C	8(J),K;C	8(G),P;C-56(I),X;A	X,68a;C	16(J),Z;C	16(G),Y;C	24(J),E;A	E,64a;C	24(G),E;A	E,60a;C	32(J),E;A	E,56a;C	32(G),E;A	E,52a;C	40(J),E;A	E,48a;C	40(G),E;A	E,44a;C	48(J),E;A	E,40a;C	48(G),E;S$56,G;A	G,36a;S$56,J;A	J,32a;C-40(I),G;A	G,28a;AG$56,N;B	N,200a;C-48(I),N;A	N,24a;C-8(I),J;A	J,20a;B$72057594037927935,J;B	104a,G;AY	G,J;B	J,192a;C-16(I),J;A	J,16a;C-24(I),J;A	J,12a;S$-32,I;A	I,8a;A	O,O;B	O,184a;B	G,(F)(O*1);B(F)(K*1),G;Ag(F)(P*1),G;k	T,G;B	G,96a;B	G,(F)(X*1);B(F)(Z*1),K;Ag(F)(Y*1),K;k	T,K;B	K,(F)(N*1);A	64a,P;B(F)(P*1),P;A	60a,Z;Ag(F)(Z*1),P;k	T,P;B	P,88a;A	28a,Z;B	P,(F)(Z*1);A	56a,Y;B(F)(Y*1),Y;A	52a,O;Ag(F)(O*1),Y;B	Y,176a;B$144115188075855868,O;k	Y,O;B	O,(F)(I*1);A	48a,O;B(F)(O*1),O;A	44a,I;Ag(F)(I*1),O;AI(O)(T*1),I;B	I,(F)(J*1);A	40a,O;B(F)(O*1),O;Ag(F)(E*1),O;k	T,O;A	J,E;A	16a,J;B	O,(F)(J*1);A	32a,J;B(F)(J*1),J;B$72057594037927935,Y;AY	K,Y;AG$56,G;k	Y,G;B$72057594037927935,Y;AY	P,Y;AG$56,K;k	Y,K;B	K,120a;B	G,Y;AG$56,G;B$72057594037927935,P;AY	K,P;k	P,G;B$72057594037927935,P;B	96a,K;AY	P,K;B	200a,X;k	X,K;AY	P,Y;B	K,X;AG$56,K;k	Y,K;AY	O,P;B	I,Y;AG$56,I;k	P,I;A	36a,P;Ag(F)(P*1),J;B	G,(F)(Z*1);B	K,(F)(N*1);AI(J)(T*1),G;AG$56,O;B$72057594037927935,J;AY	G,J;k	O,J;B	I,O;AG$56,I;B$72057594037927935,T;AY	J,T;k	T,I;A	20a,T;B	I,(F)(T*1);AG$56,G;B	192a,I;k	G,I;B$72057594037927935,K;AY	K,X;B	I,P;AG$56,I;k	X,I;A	68a,X;B	I,(F)(X*1);AG$56,J;AY	K,P;AI(P)(J*1),I;B	184a,P;B	I,(F)(P*1);B	176a,I;k	I,G;B$144115188075855868,I;k	I,G;AY	K,Y;B	G,I;AG$56,G;k	Y,G;AY	K,O;B	G,Y;AG$56,G;k	O,G;A	16a,O;B	G,(F)(O*1);AY	K,I;B	88a,G;AG$56,G;k	I,G;k	J,G;AY	K,Y;B	G,J;AG$56,G;k	Y,G;B	G,(F)(E*1);AY	K,J;B	120a,G;AG$56,G;k	J,G;A	8a,J;B	G,(F)(J*1);B(T)(F*1),I;B	I,Y;AG$56,I;B(P)(F*1),O;AY	O,K;k	I,K;B$-72057594037927935,Z;AI(Z)(K*1),E;B	E,80a;B$72057594037927935,N;AY	E,N;B	N,112a;AG$56,E;A	4a,X;C-56(X),T;A	T,T;B	T,168a;B(T)(F*1),J;B$72057594037927935,T;AY	J,T;AG$56,O;k	T,O;C-48(X),T;A	T,T;B	T,160a;B(T)(F*1),T;AG$56,J;B$72057594037927935,P;AY	T,P;k	P,J;C-40(X),P;A	P,P;B	P,152a;B(P)(F*1),P;B$72057594037927935,N;AY	P,N;AG$56,T;k	T,N;k	I,G;AG$56,P;B$72057594037927935,I;AY	G,I;k	P,I;C-24(X),T;A	T,T;B	T,144a;B(T)(F*1),P;AG$56,G;B$72057594037927935,T;AY	P,T;k	T,G;C-16(X),T;A	T,T;B	T,136a;B(T)(F*1),X;B$72057594037927935,T;AY	X,T;AG$56,P;k	P,T;B$72057594037927935,P;AY	P,Y;AG$56,X;k	Y,X;B	80a,Y;j	Y,K;Am	R10B;Q	R10B,K;AI-1(K),Y;AA$8,Y;As	Y,E;k	E,O;AI(Z)(O*1),Y;B	Y,72a;AG$56,Y;B	72a,F;AY	F,P;j	E,O;Ar	AL;Q	AL,E;k	E,K;j	F,O;Am	DL;Q	DL,F;AI(F)(K*1),F;AI-2(F),F;B	F,O;AA$8,F;As	Y,F;k	F,J;AI(Z)(J*1),K;SARQ$56,O;B	K,Y;AG$56,K;B	P,E;B$72057594037927935,P;AY	Y,P;j	F,J;Ar	DL;Q	DL,F;k	O,F;j	Y,J;Am	BL;Q	BL,J;AI(F)(J*1),F;AI-1(F),F;B	F,J;AA$8,F;As	F,K;AI(N)(K*1),F;AI(Z)(F*1),O;SARQ$56,J;B	O,N;AG$56,O;B$72057594037927935,Y;AY	N,Y;j	K,F;Ar	R10B;Q	R10B,K;k	K,J;j	N,F;Am	DL;Q	DL,F;AI(J)(F*1),F;AI-1(F),F;B	F,J;AA$8,F;As	F,O;AI(I)(O*1),F;B$-72057594037927934,I;k	F,I;SARQ$56,J;B	I,N;AG$56,I;B$72057594037927935,K;AY	N,K;j	O,F;Ar	DIB;Q	DIB,O;k	O,J;j	N,F;Am	DL;Q	DL,F;AI(F)(J*1),F;AI-1(F),F;B	F,J;AA$8,F;As	F,I;k	I,G;AI(Z)(G*1),F;SARQ$56,J;B	F,O;AG$56,F;B$72057594037927935,N;AY	O,N;j	I,G;Ar	SIB;Q	SIB,I;k	I,J;j	O,G;Am	CL;Q	CL,G;AI(J)(G*1),G;AI-1(G),G;B	G,J;AA$8,G;As	G,F;AI(T)(F*1),G;AI(Z)(G*1),I;SARQ$56,J;B	I,O;AG$56,I;B$72057594037927935,T;AY	O,T;j	F,G;Ar	DL;Q	DL,F;k	J,F;j	O,G;Am	CL;Q	CL,G;AI(F)(G*1),G;AI-1(G),G;B	G,F;AA$8,G;As	G,I;AI(X)(I*1),G;B	G,128a;AI(Z)(G*1),J;SARQ$56,F;B	J,O;AG$56,J;j	I,G;Ar	SIB;Q	SIB,I;k	I,F;j	O,G;Am	SIB;Q	SIB,I;k	I,F;AA$8,F;As	J,F;B	F,192a;AI-256(F),J;B$72057594037927935,I;AY	J,I;B	112a,O;AI(O)(I*1),X;B$72057594037927935,Z;AY	X,Z;B	184a,F;B	208a,G;B	Z,(G)(F*1);B	X,Z;AG$56,X;B$72057594037927934,F;AY	F,J;j	O,Z;Ar	DL;Q	DL,F;AA$8,F;As	F,X;AI(X)(E*1),F;AI(F)(I*1),O;B$72057594037927935,Z;AY	O,Z;B	T,E;B	168a,T;B	Z,(G)(T*1);B	O,T;AG$56,O;j	X,F;Ar	R12B;Q	R12B,X;j	T,F;Am	DL;Q	DL,F;k	X,F;AA$8,F;As	F,O;AI(O)(P*1),F;AI(F)(I*1),T;B$72057594037927935,P;AY	T,P;B	160a,X;B	P,(G)(X*1);B	T,P;AG$56,T;j	O,F;Ar	DIB;Q	DIB,O;j	P,F;Am	DL;Q	DL,F;k	O,F;AA$8,F;As	F,T;AI(Y)(T*1),F;AI(F)(I*1),O;B$72057594037927935,P;AY	O,P;B	152a,X;B	P,(G)(X*1);B	O,P;AG$56,O;j	T,F;Ar	R9B;Q	R9B,T;j	P,F;Am	DL;Q	DL,F;k	T,F;AA$8,F;As	F,O;AI(K)(O*1),F;k	F,J;B$72057594037927935,T;AY	J,T;A	8a,K;B	T,(G)(K*1);B	J,T;AG$56,J;j	O,F;Ar	DIB;Q	DIB,O;j	T,F;Am	DL;Q	DL,F;k	O,F;AA$8,F;As	F,J;AI(N)(J*1),F;AI(F)(I*1),O;B$72057594037927935,N;AY	O,N;B	144a,T;B	N,(G)(T*1);B	O,N;AG$56,O;j	J,F;Ar	BL;Q	BL,J;j	N,F;Am	DL;Q	DL,F;k	J,F;AA$8,F;As	F,O;AI(O)(E*1),F;AI(F)(I*1),J;B$72057594037927935,I;AY	J,I;B	136a,N;B	I,(G)(N*1);B	J,I;AG$56,J;j	O,F;Ar	DIB;Q	DIB,O;j	I,F;Am	DL;Q	DL,F;k	O,F;AA$8,F;As	F,J;B	128a,F;k	J,F;B	192a,J;k	J,F;B$-72057594037928191,J;k	J,F;B$72057594037927935,J;AY	J,F;A	20a,J;B	F,(G)(J*1);B	184a,J;B(G)(J*1),J;A	68a,I;As(G)(I*1),J;A	24a,I;As(G)(I*1),J;A	28a,I;As(G)(I*1),J;As(G)(K*1),J;A	12a,I;As(G)(I*1),J;A	16a,I;As(G)(I*1),J;A	4a,G
B	m+0(FP),I
A	G,80(I);As	J,F;AN	F,F;A$0,E;B$-1,G;CMOVQEQ	G,E
B E,r0+16(FP)
d

TEXT ·Fn18375(SB),$72-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
A	80(E),G;C-16(G),F;B	32(E),O;A	F,80(E);L	G,$4;c	a0;C-4(G),F;A	I,N;A(N)(O*1),N;A	F,F;A	N,(O)(F*1);a0:
A	J,l0+8(FP)
A	T,l5+28(FP)
L	G,$8;c	a2;C	4(I),F;A(F)(O*1),F;C-8(G),I;M	F,F;V	a1;A	I,F;A$-1,(O)(F*1);U	a2;a1:A	F,F;A(F)(O*1),F;A	I,I;A	F,(O)(I*1);a2:
B	E,m+0(FP)
A	G,60a;S$-4,G;A(G)(O*1),J;B E,(g);A J,8a;R ·gcasmFwdFn19065(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a4;C-1089(E),F;L	F,$-2;AR	a3;B	32(G),F;A	60a,N;C-8(N),T;A(F)(T*1),F;L	F,$-1;V	a3;B	G,E
A	l0+8(FP),J
W	G,G;A	G,O
A	l5+28(FP),I
B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18451(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;M	E,E;A$0,G;A$2,J;AC	J,G;U	a6;a3:B	G,E;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;A$9128858,J;A$554,G;A$8410685,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;A$16,J;A$102,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;c	a5;a4:W	E,E
A E,r0+32(FP)
d
a5:W	G,G;a6:A	60a,J;A	J,80(F);A	G,E
A E,r0+32(FP)
d

TEXT ·Fn18517(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	24(O),I;C	32(O),N;A(I)(F*1),T;A$0,(F)(I*1);A(N)(F*1),N;S$4,N;A(F)(N*1),F;L	F,$2;c	a0;W	E,E;U	a4;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,60a;A	T,56a;A	T,J;B E,(g);A J,8a;R ·gcasmFwdFn18585(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a5;L	E,$408;c	a2;L	E,$28;V	a1;B	G,E;A	56a,J;B E,(g);A J,8a;R ·gcasmFwdFn18583(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a5;B	32(G),F;C	72(E),I;A(I)(F*1),I;U	a3;a1:B	G,E;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$9131175,J;A$1588,G;A$8413816,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$6,J;A$224,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;V	a5;W	E,E
A E,r0+24(FP)
d
a2:B	G,E;A	56a,J;B E,(g);A J,8a;R ·gcasmFwdFn18493(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a5;B	32(G),F;C	16(E),N;A(N)(F*1),I;a3:A	60a,N;A	I,(F)(N*1);B	G,E
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),O
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18495(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a5;a4:
A E,r0+24(FP)
d
a5:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn18557(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;B	32(E),O;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
C-32(N),I;A	I,80(E);M	J,J;c	a2;C	68(J),I;C	8(J),N;A(N)(O*1),N;A(I)(O*1),I;M	N,N;c	a1;S$52,N;A(N)(O*1),O;M	O,O;c	a1;B	64(E),I;D	O,O;j	I,O;AE	a7;B	56(E),I;AA$4,O;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty5(SB),I;j	N,I;V	a6;B(F),G;s$-24;R	G;s$24
B	m+0(FP),G
L	40(G),$0;V	a3;A	E,I;B	G,E;a1:M	I,I;AU	a5;a2:B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$9133819,J;A$70,G;A$8541299,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$6,J;A$166,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:B	F,E;W	I,I;a5:S$32,80(E);A	I,E
A E,r0+16(FP)
d
a6:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn18558(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;B	32(E),O;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
C-32(N),I;A	I,80(E);M	J,J;c	a2;C	72(J),I;C	8(J),N;A(N)(O*1),N;A(I)(O*1),I;M	N,N;c	a1;S$56,N;A(N)(O*1),O;M	O,O;c	a1;B	64(E),I;D	O,O;j	I,O;AE	a7;B	56(E),I;AA$4,O;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty5(SB),I;j	N,I;V	a6;B(F),G;s$-24;R	G;s$24
B	m+0(FP),G
L	40(G),$0;V	a3;A	E,I;B	G,E;a1:M	I,I;AU	a5;a2:B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$9133819,J;A$86,G;A$8541242,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$6,J;A$168,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:B	F,E;W	I,I;a5:S$32,80(E);A	I,E
A E,r0+16(FP)
d
a6:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn18600(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;B	32(E),O;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
C-32(N),I;A	I,80(E);M	J,J;c	a2;C	80(J),I;C	8(J),N;A(N)(O*1),N;A(I)(O*1),I;M	N,N;c	a1;S$48,N;A(N)(O*1),O;M	O,O;c	a1;B	64(E),I;D	O,O;j	I,O;AE	a7;B	56(E),I;AA$4,O;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty5(SB),I;j	N,I;V	a6;B(F),G;s$-24;R	G;s$24
B	m+0(FP),G
L	40(G),$0;V	a3;A	E,I;B	G,E;a1:M	I,I;AU	a5;a2:B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$9133819,J;A$1784,G;A$8869843,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$6,J;A$167,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:B	F,E;W	I,I;a5:S$32,80(E);A	I,E
A E,r0+16(FP)
d
a6:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn18713(SB),$80-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a0;B	32(E),F;C	28(J),I;A(I)(F*1),N;M	N,N;c	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,60a;A	J,T;B	T,64a;A(T)(F*1),K;W	G,G;U	a3;a0:
d
a1:C	52(J),E;A$0,(F)(E*1);U	a0;a2:A	P,G;a3:C(K)(G*4),P;A	P,P;A(P)(F*1),P;M	P,P;c	a6;A	G,56a;U	a5;a4:A	I,P;a5:C	4(P),I;A(I)(F*1),F;A	F,52a;A	P,J;A$9129249,G;A$108,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),F;A	52a,I;M	I,I;V	a4;A	60a,I;A(I)(F*1),N;B	64a,T;A(T)(F*1),K;A	56a,G
A	l0+8(FP),J
a6:C(K)(G*4),P;A	P,P;A$0,(F)(P*1);C	1(G),P;L	N,P;AZ	a2;U	a1;a7:
d

TEXT ·Fn18717(SB),$48-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),O;A	I,N;z	O,I;B	32(E),O;L	I,$65536;Ak	a0;C-32(N),I;A	I,80(E);M	J,J;c	a2;C	28(J),I;A(I)(O*1),I;v	I;M	I,I;Ak	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C	20(J),N;k	O,N;D(N),N;B	N,32a;U	a4;a0:R Hp7(SB);a1:AP	E,E;U	a1;a2:S$32,80(E)
d
a3:v	I;a4:A	J,T;A(T)(O*1),T;C(T)(I*4),T;A	T,T;A(T)(O*1),T;M	T,T;c	a7;A	I,28a;U	a6;a5:
A	l1+12(FP),G
A	l0+8(FP),J
B	32a,N;A	O,T;B	I,O;A	28a,I;a6:C	4(T),K;A(K)(O*1),K;A	T,T;B	64(E),P;A(O)(T*1),O;j	P,N;AE	aa;B	56(E),T;AA$4,N;B(T)(N*1),X;B	8(T)(N*1),F;B	Ty1(SB),N;j	X,N;V	a9;A	K,24a;B(F),I;A	O,J;R	I
B	m+0(FP),E
L	40(E),$0;V	a8;B	32(E),I;A	24a,O;M	O,O;V	a5
A	l1+12(FP),G
A	l0+8(FP),J
B	32a,N;B	I,O;A	28a,I;a7:M	I,I;AU	a3;U	a2;a8:
d
a9:B	X,E;B	N,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);AP	E,E

TEXT ·Fn18718(SB),$40-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
A	80(E),N;A	96(E),T;A	N,K;z	T,N;B	32(E),T;L	N,$65536;Ak	a0;C-32(K),N;A	N,80(E);M	J,J;c	a2;C	28(J),N;A(N)(T*1),N;v	N;M	N,N;Ak	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
U	a4;a0:R Hp7(SB);a1:AP	E,E;U	a1;a2:S$32,80(E)
d
a3:v	N;a4:A	J,K;A(K)(T*1),K;C(K)(N*4),K;A	K,K;A(K)(T*1),K;M	K,K;c	a7;A	N,28a;U	a6;a5:
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	28a,N;A	24a,K;B	I,T
A	l3+20(FP),I
a6:C	4(K),P;A(P)(T*1),P;A	K,K;B	64(E),X;D	G,Z;A(T)(K*1),T;j	X,Z;AE	aa;B	56(E),K;AA$4,Z;B(K)(Z*1),X;B	8(K)(Z*1),F;B	Ty0(SB),K;j	X,K;V	a9;A	P,24a;B(F),N;A	T,J;A	I,G;R	N
B	m+0(FP),E
L	40(E),$0;V	a8;B	32(E),I;A	24a,N;M	N,N;V	a5
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	28a,N;B	I,T
A	l3+20(FP),I
a7:M	N,N;AU	a3;U	a2;a8:
d
a9:B	X,E;B	K,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);AP	E,E

TEXT ·Fn18719(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a1;B	32(E),F;A	J,I;Q(I)(F*1),I;M	I,I;c	a0;n	J;W	E,E;A$256,G;U	a4;a0:W	E,E;U	a2;a1:W	E,E;a2:
A E,r0+16(FP)
d
a3:n	J;C	256(T),G;A	N,E;A	P,I;a4:A	I,O;t$223,I;A	I,N;r$2,I;W	I,O;A	O,I;t$15,O;t$15,I;A	G,T;B	I,G;A	E,K;AJ	G,E;D	E,I;S$-32,O;Aj	O;A	J,P;Q(P)(F*1),P;AB	R8B,N;Aa	T,N;q	N,N;A	K,K;A	O,G;AG	G,K;D	K,O;As	O,I;W	I,N;M	P,P;V	a3;A	N,E;r$16,E;W	N,E;U	a2

TEXT ·Fn18729(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a0;B	32(E),G;U	af;a0:
B	E,m+0(FP)
A$28161076,J;A$11602,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn19032(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),I;M	E,E;V	a1;W	F,F;U	a9;a1:B	·_consts+1080(SB),O;A(O)(I*1),O;M	O,O;V	a2;W	F,F;U	a9;a2:B	F,E;A$28161084,J;A$11603,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn19032(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:B	32(F),G;M	E,E;V	a5;B	G,I;W	F,F;U	a9;a5:B	·_consts+1088(SB),F;A(F)(G*1),F;M	F,F;V	a6;B	G,I;W	F,F;U	a9;a6:B	·_consts+1096(SB),F;A(F)(G*1),F;L	F,$255;AZ	a7;B	·_consts+1104(SB),J;C(J)(F*8),F;A	F,F;A(F)(G*1),F;U	a8;a7:W	F,F;a8:B	G,I;a9:B	·_consts+1072(SB),G;Q(I)(G*1),G;t$1,G;M	G,G;c	aa;A$28160908,E;U	ab;aa:A	F,E;ab:M	F,F;V	ac;A	E,F;ac:c	ad;B	I,G;A	F,J;U	af;ad:M	G,G;V	ae;W	G,G;U	ag;ae:B	I,G;A	F,J;af:A	J,F;A(G)(F*1),F;A(G)(F*1),G;L	G,$1;Al	CL;Q	CL,G;ag:A	G,E
A E,r0+16(FP)
d

TEXT ·Fn18737(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);A$28161076,J;A$11602,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn19032(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a2;B	32(F),I;M	E,E;V	a0;W	F,F;U	a8;a0:B	·_consts+1080(SB),O;A(O)(I*1),O;M	O,O;V	a1;W	F,F;U	a8;a1:B	F,E;A$28161084,J;A$11603,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn19032(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:B	32(F),G;M	E,E;V	a4;W	F,F;B	G,I;U	a8;a4:B	·_consts+1088(SB),F;A(F)(G*1),F;M	F,F;V	a5;W	F,F;B	G,I;U	a8;a5:B	·_consts+1096(SB),F;A(G)(F*1),F;L	F,$255;AZ	a6;B	·_consts+1104(SB),J;C(J)(F*8),F;A	F,F;A(F)(G*1),F;U	a7;a6:W	F,F;a7:B	G,I;a8:B	·_consts+1072(SB),G;Q(I)(G*1),G;M$1,G;A$28160908,G;A	F,E;AC	G,E;M	F,F;AC	F,E
A	l0+8(FP),G
M	G,G;c	a9;M	E,E;c	a9;B	·_consts+1096(SB),F;A(I)(F*1),F;L	G,$28160908;A$0,J;AC	G,J;L	F,$255;AZ	a9;B	·_consts+1104(SB),G;C(G)(F*8),G;A	G,G;A	J,(I)(G*1);a9:
A E,r0+16(FP)
d

TEXT ·Fn18742(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a0;B	32(E),G;U	af;a0:
B	E,m+0(FP)
A$28161076,J;A$11602,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn19032(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),I;M	E,E;V	a1;W	F,F;U	a9;a1:B	·_consts+1080(SB),O;A(O)(I*1),O;M	O,O;V	a2;W	F,F;U	a9;a2:B	F,E;A$28161084,J;A$11603,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn19032(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:B	32(F),G;M	E,E;V	a5;B	G,I;W	F,F;U	a9;a5:B	·_consts+1088(SB),F;A(F)(G*1),F;M	F,F;V	a6;B	G,I;W	F,F;U	a9;a6:B	·_consts+1096(SB),F;A(F)(G*1),F;L	F,$255;AZ	a7;B	·_consts+1104(SB),J;C(J)(F*8),F;A	F,F;A(F)(G*1),F;U	a8;a7:W	F,F;a8:B	G,I;a9:B	·_consts+1072(SB),G;Q(I)(G*1),G;t$1,G;M	G,G;c	aa;A$28160908,E;U	ab;aa:A	F,E;ab:M	F,F;V	ac;A	E,F;ac:c	ad;A	F,J;B	I,G;U	af;ad:M	G,G;V	ae;W	G,G;U	ag;ae:A	F,J;B	I,G;af:C	160(J),F;A(F)(G*1),G;ag:A	G,E
A E,r0+16(FP)
d

TEXT ·Fn18773(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M	O,O;c	a1;B	32(E),F;L	O,$1;c	a0;W	E,E;W	I,I;U	a5;a0:W	E,E;W	I,I;U	a2;a1:W	E,E
A E,r0+24(FP)
d
a2:S	E,J;A	J,J;Q(J)(F*1),J;S	E,G;A	G,G;Q(G)(F*1),G;W	J,G;Aa	G,I;a3:A	I,E
A E,r0+24(FP)
d
a4:A	T,O;A	N,E;a5:C(J)(E*1),N;A	N,N;Q(N)(F*1),N;C(G)(E*1),T;A	T,T;Q(T)(F*1),T;C(E)(J*1),K;C	1(K),K;A	K,K;Q(K)(F*1),K;C(E)(G*1),P;C	1(P),P;A	P,P;Q(P)(F*1),P;W	T,N;Aa	N,I;W	P,K;Aa	K,I;C	2(E),N;A	O,T;t$-2,O;L	O,N;V	a4;AQ$0,T;AM	a3;A	N,E;U	a2

TEXT ·Fn18844(SB),$56-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;L	O,$2;AR	a0;C-1(O),I;W	O,O;U	a5;a0:M	O,O;V	a1;W	I,I;U	a3;a1:W	I,I;a2:A	J,O;w$0,(F)(O*1);a3:A	I,44a;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	44a,G;S	G,E
A E,r0+24(FP)
d
a4:A	N,O;a5:C(O)(G*1),N;A	N,T;Q(F)(T*1),T;C(O)(J*1),K;M	T,T;c	a6;A	K,N;w	R9B,(F)(N*1);C	1(O),N;L	N,I;V	a4;C(O)(J*1),J;C	1(J),J;C(O)(G*1),G;C	1(G),G;U	a2;a6:A	K,J;A	N,G;A	O,I;U	a2

TEXT ·Fn1889(SB),$80-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;C	32(J),I;C	4(O),N;A(N)(F*1),N;A(I)(F*1),I;M	N,N;c	a0;A	N,N;A(N)(F*1),N;L	N,I;c	a1;a0:C-16(O),N;A	N,N;A(N)(F*1),N;M	N,N;c	a1;C	20(N),T;A(T)(F*1),T;M	T,T;c	a1
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,56a;S$16,N;A(N)(F*1),N;AJ$4,T;U	a4;a1:B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn1735(SB)
B	m+0(FP),F
L	40(F),$0;c	a2
d
a2:
d
a3:S$-16,T;S$16,N;a4:C	8(N),K;A	K,K;Q(F)(K*1),K;M	K,K;c	a7;A	80(E),K;A	96(E),P;A	K,X;z	P,K;L	K,$65536;Ak	a8;C-32(X),K;A	K,80(E);C	8(N),K;Q(F)(K*1),K;L	K,$7;V	a5;A	N,K;A(F)(K*1),K;C	20(K),P;A(F)(P*1),P;M	P,P;c	ab;A	N,64a;A	T,52a;C	8(K),X;S$16,K;A(F)(X*1),X;A	X,68a;A(F)(K*1),K;U	ad;a5:L	K,$8;V	a6;A	N,K;A(F)(K*1),K;C-12(K),P;A	P,P;A(P)(F*1),P;M	P,P;c	ab;A	P,P;A(F)(P*1),P;L	P,I;V	ab;S$-16,K;U	aa;a6:W	K,K;U	aa;a7:L	T,$16;V	a3;U	a1;a8:R Hp7(SB);a9:AP	E,E;U	a9;aa:S$32,80(E);M	K,K;c	a7;A	K,O;U	a1;ab:W	K,K;U	aa;ac:A	X,Z;AJ$2,Z;t$16,Z;z	Z,K;S$32,K;v	P;ad:C	8(K),Z;A	Z,Z;Q(F)(Z*1),Z;M	Z,Z;c	ae;A	K,60a;A	P,48a;A	K,J;A	I,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1880(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;M	E,E;V	af;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	64a,N;A	52a,T;A	60a,K;A	48a,P;A	68a,X;B	I,F;A	56a,I;ae:L	P,$1;V	ac;U	ab;af:
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	64a,N;A	52a,T;B	I,F;A	E,K
B	m+0(FP),E
A	56a,I;U	aa

TEXT ·Fn18943(SB),$88-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;A	80(E),K;A	K,72a;C-48(K),P;A	P,80(E);C-4(K),X;A	X,76a;A$0,(F)(X*1);B	·_consts+1112(SB),X;B(X)(F*1),X;C-40(K),Z;B	X,(F)(Z*1);B	·_consts+1120(SB),X;B(X)(F*1),X;C-16(K),Y;B	X,(F)(Y*1);B	·_consts+1128(SB),X;B(X)(F*1),X;C-24(K),Y;B	X,(F)(Y*1);B	·_consts+1136(SB),X;B(X)(F*1),X;C-32(K),Y;B	X,(F)(Y*1);B	·_consts+1144(SB),X;B(X)(F*1),X;A	P,Y;B	X,(F)(Y*1);A$9254522,(F)(Z*1);C-4(K),F;A	O,N;A	I,T;A	F,O;A	P,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;R ·gcasmFwdFn18942(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;c	a0;W	E,E
A E,r0+24(FP)
d
a0:B	32(F),G;A	76a,J;A(G)(J*1),G;A	72a,J;A	J,80(F);M	E,E;A$-1,E;AC	G,E
A E,r0+24(FP)
d

TEXT ·Fn18944(SB),$88-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;A	80(E),K;A	K,72a;C-48(K),P;A	P,80(E);C-4(K),X;A	X,76a;A$0,(F)(X*1);B	·_consts+1112(SB),X;B(X)(F*1),X;C-40(K),Z;B	X,(F)(Z*1);B	·_consts+1120(SB),X;B(X)(F*1),X;C-16(K),Y;B	X,(F)(Y*1);B	·_consts+1128(SB),X;B(X)(F*1),X;C-24(K),Y;B	X,(F)(Y*1);B	·_consts+1136(SB),X;B(X)(F*1),X;C-32(K),Y;B	X,(F)(Y*1);B	·_consts+1144(SB),X;B(X)(F*1),X;A	P,Y;B	X,(F)(Y*1);A$9266115,(F)(Z*1);C-4(K),F;A	O,N;A	I,T;A	F,O;A	P,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;R ·gcasmFwdFn18942(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;c	a0;W	E,E
A E,r0+24(FP)
d
a0:B	32(F),G;A	76a,J;A(G)(J*1),G;A	72a,J;A	J,80(F);M	E,E;A$-1,E;AC	G,E
A E,r0+24(FP)
d

TEXT ·Fn19039(SB),$96-16
H
B m+0(FP),E
A	80(E),O;C-32(O),F;B	32(E),I;A	F,80(E);C-16(O),F;L	O,$16;c	a0
B	E,m+0(FP)
A	O,76a;A	F,80a;C-24(O),F;A	F,84a;B$0,(I)(F*1);S$-24,O;W	J,J;A$1000,G;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn37745(SB);D 32a,E
B	m+0(FP),F
B	32(F),I;A	84a,N;B(I)(N*1),N;A	80a,T;A	T,K;A	76a,P;C-8(P),X;B	N,Z;AG$1,N;B$-8543223759426509416,E;B	F,G;MULQ	N;AG$28,F;Aq$1000000000,F,N;Ag	N,Z;A	Z,N;A$2199023256,Z;AO	Z,N;AG$41,N;B	F,(I)(K*1);B	N,(I)(X*1);B	G,E;A	T,F;A	P,O;a0:A	F,80(E);A	F,G;B(I)(G*1),G;AN	G,G;AU	a1;C-8(O),G;B(I)(G*1),G;AN	G,G;A$0,F;CMOVQGT	G,F;U	a2;a1:C-8(O),J;Aq$1000000,G,F;k(I)(J*1),F;a2:A	O,80(E);Aq$1000,F,E
B E,r0+8(FP)
d

TEXT ·Fn19042(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	af;a0:B	32(E),I;C-32(N),O;A	O,80(E);A	J,O;A(O)(I*1),O;A	G,N;A(N)(I*1),N;A	O,T;z	N,O;M	O,O;c	a1;A	O,F;U	ae;a1:
B	E,m+0(FP)
B	·_consts+1152(SB),O;A(O)(I*1),O;M	O,O;c	a2;A	O,N;A(I)(N*1),N;L	N,T;AU	a3;a2:C	8(J),F;S$8,G;A(I)(F*1),F;A(I)(G*1),G;U	ab;a3:M	T,T;AK	a4;W	O,O;U	a6;a4:L	N,T;AU	a5;W	O,O;U	a6;a5:S$4,O;A(O)(I*1),O;C(O)(T*4),O;A	O,O;A(O)(I*1),O;a6:C	8(J),N;C	8(G),T;S$4,O;k	I,O;D(O),O;B	64(E),K;A(I)(N*1),J;A(I)(T*1),G;j	K,O;AE	a9;B	56(E),I;AA$4,O;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty7(SB),I;j	N,I;V	a8;B(F),I;s$-24;R	I;s$24
B	m+0(FP),I
L	40(I),$0;c	a7;W	E,E
A E,r0+16(FP)
d
a7:S$32,80(I)
A E,r0+16(FP)
d
a8:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:A	60a,O;n	O;A	56a,G;n	G;B	F,I;A	O,F;ab:A	F,60a;A	G,56a;A	F,G;B	G,64a;k	I,G;AB(G),J;B E,(g);A J,8a;R ·gcasmFwdFn18778(SB);D 16a,E;A	E,52a;A	56a,G;A	G,G
B	m+0(FP),E
k	32(E),G;AB(G),J;B E,(g);A J,8a;R ·gcasmFwdFn18778(SB);D 16a,E;A	52a,G;L	E,G;V	ac
B	m+0(FP),E
B	32(E),F;B	64a,I;Q(F)(I*1),I;M	I,I;V	aa;A	G,F;U	ad;ac:A	G,F;A	E,G
B	m+0(FP),E
ad:z	G,F;ae:B	E,I;A	F,E;U	a7;af:U	af

TEXT ·Fn19251(SB),$72-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;A	J,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn19031(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l0+8(FP),I
C	4(I),O;A(O)(F*1),J;M	J,J;c	a0;A	O,60a;A	J,56a;A$11846,G;B E,(g);A J,8a;A G,12a;R ·Fn18717(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A	56a,J;B E,(g);A J,8a;R ·gcasmFwdFn18712(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;A	60a,I;A$0,(F)(I*1)
A	l0+8(FP),I
a0:C	8(I),O;A(O)(F*1),J;M	J,J;c	a1;A	O,60a;A	J,52a;A$11846,G;B E,(g);A J,8a;A G,12a;R ·Fn18717(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A	52a,J;B E,(g);A J,8a;R ·gcasmFwdFn18712(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;A	60a,G;A$0,(F)(G*1)
A	l0+8(FP),I
a1:C	20(I),G;A	G,60a;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn19439(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G
A	l0+8(FP),F
S$24,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn19439(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;A	60a,I;B$0,(F)(I*1)
A	l0+8(FP),J
C	12(J),I;B$0,(F)(I*1);A$9129808,G;A$93,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;a2:
d
a3:
d

TEXT ·Fn19379(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;S$72,J;A(J)(F*1),I;M	I,I;V	a0;A$-1,I;U	a1;a0:A	I,I;A(F)(I*1),I;a1:M	I,I;Ad	a2;A	G,N;Aa	O,G;M	G,G;c	a3;A	O,E;A	N,G;W	T,T;U	a5;a2:W	E,E
A E,r0+24(FP)
d
a3:A$1,E
A E,r0+24(FP)
d
a4:S$4,N;S$4,O;a5:A(J)(F*1),K;M	K,K;V	a6;W	K,K;U	a9;a6:M	T,T;AK	a7;W	K,K;U	a9;a7:A	K,P;A(F)(P*1),P;L	P,T;AU	a8;W	K,K;U	a9;a8:S$4,K;A(K)(F*1),K;C(K)(T*4),K;A	K,K;A(F)(K*1),K;a9:M	G,G;c	aa;C	4(K),P;A(P)(F*1),P;A	N,X;A	P,(F)(X*1);aa:M	E,E;c	ab;S$8,K;A(K)(F*1),K;A	O,P;A	K,(F)(P*1);ab:n	T;L	I,T;V	a4;U	a3

TEXT ·Fn19445(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	J,J;V	a0;W	P,P;U	a6;a0:M	G,G;AK	a1;W	P,P;U	a6;a1:B	32(E),F;A	J,I;A(I)(F*1),N;L	G,N;Ak	a2;W	P,P;U	a6;a2:C	4(J),T;A(T)(F*1),T;C(T)(G*4),K;A	K,P;C-1(N),X;A(P)(F*1),P;L	G,X;c	a4;A	G,X;BM	G;C(G)(N*1),O;AJ$2,O;M	O,O;c	a3
A	J,l0+8(FP)
B	F,64a;B	I,56a;A	P,52a;C(T)(X*4),G;C	4(G),G;A	K,J;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);B	64a,F
A	l0+8(FP),J
B	56a,I;A	52a,P;a3:A(F)(I*1),G;C-1(G),O;U	a5;a4:A	G,O;A	N,G;a5:A	O,(F)(I*1);S$8,J;A(F)(J*1),I;M	I,I;AW	SIB;Q	SIB,I;L	G,$3;BJ	CL;Q	CL,G;Aa	G,I;A	I,(F)(J*1);a6:A	P,E
A E,r0+16(FP)
d

TEXT ·Fn19709(SB),$88-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	80(E),J;C-176(J),I;A	I,80(E);C-4(J),N;A	O,(F)(N*1);M	G,G;V	a0;A$-1,T;U	a1;a0:A	G,T;A(T)(F*1),T;a1:M	T,T;Ad	a2
B	E,m+0(FP)
A	G,l1+12(FP)
A	J,56a;A	I,68a;A	N,76a;M	G,G;A$0,O;U	a4;a2:A	J,80(E);A	O,E
A E,r0+24(FP)
d
a3:M	I,I;A	I,G;A	56a,J;A	68a,I;A	76a,N;A	T,O;a4:A	O,64a;V	a5;W	T,T;U	a8;a5:M	O,O;AK	a6;W	T,T;U	a8;a6:A	G,T;A(F)(T*1),T;L	T,O;AU	a7;W	T,T;U	a8;a7:C	4(G),T;A(F)(T*1),T;C(T)(O*4),T;A	T,T;A(F)(T*1),T;a8:A	T,60a;A	T,I;A(F)(I*1),O;S$-96,J;A	J,72a;A$80,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17010(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	ab;B	32(E),F;A	60a,I;S$4,I;A(I)(F*1),O;A	68a,J;A$80,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17010(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	ab;A	56a,O;S$-4,O;A	72a,J;A	68a,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn19780(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	ab;B	32(E),F
A	l1+12(FP),I
M	I,I;V	a9;A$-1,N;U	aa;a9:A	I,N;A(N)(F*1),N;aa:A	64a,T;n	T;L	N,T;AU	a3;A	76a,G;A(G)(F*1),O;A	56a,J;U	a2;ab:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn1975(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	J,F;B	F,56a;A(F)(G*1),F;S$12,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn13257(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a0;B	32(G),F
A	l1+12(FP),I
C	8(I),O;A$775,(F)(O*1);A	I,I;A	E,(F)(I*1);B	56a,O;A(F)(O*1),O;C	8(O),N;A(N)(F*1),N;M	N,N;c	a1;B	I,56a;A	N,48a;A	O,O;A(O)(F*1),O;A	O,44a;A	O,E;U	a3;a0:
d
a1:
d
a2:A	T,N;a3:C	8(O),T;A	T,T;Q(F)(T*1),T;M	T,T;c	a5;A	O,52a;A(F)(I*1),J;B	G,E;A	O,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13301(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F;A	52a,I;C	9(I),O;A	O,O;Q(O)(F*1),O;M	O,O;V	a4;A	44a,E
B	m+0(FP),G
A	I,O;A	48a,N;B	56a,I;U	a5;a4:A	I,O;A(F)(O*1),O;n(F)(O*1);A	44a,E
B	m+0(FP),G
A	I,O;A	48a,N;B	56a,I;a5:S$32,O;A	N,T;AJ$5,N;S	E,N;L	O,N;AR	a2;U	a1

TEXT ·Fn20054(SB),$48-12
H
B m+0(FP),E
AD	AL,(E);A$1049,J;A$8658159,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn17226(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a2;M	E,E;c	a0;B	32(F),G;C	8(E),F;A$12316,(G)(F*1);C	12(E),F;A$0,(G)(F*1);C	16(E),F;A$12317,(G)(F*1);C	20(E),F;A$0,(G)(F*1);C	24(E),F;A$12318,(G)(F*1);C	28(E),F;A$12319,(G)(F*1);C	32(E),F;A$12320,(G)(F*1);C	36(E),F;A$12321,(G)(F*1);C	40(E),F;A$12322,(G)(F*1);U	a1;a0:B	F,E;W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn17227(SB)
B	m+0(FP),G
L	40(G),$0;V	a2;W	E,E;a1:
A E,r0+8(FP)
d
a2:W	E,E
A E,r0+8(FP)
d

TEXT ·Fn20243(SB),$56-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
A	80(E),K;A	96(E),P;A	K,X;z	P,K;B	32(E),P;L	K,$65536;AK	a0;R Hp7(SB);U	aa;a0:
B	E,m+0(FP)
C-32(X),K;A	K,80(E);M	G,G;c	a1;L	T,I;AZ	a4;a1:C	80(J),K;A(P)(K*1),K;S$4,K;k	P,K;D(K),K;B	64(E),P;j	P,K;AE	a9;B	56(E),P;AA$4,K;B(P)(K*1),X;B	8(P)(K*1),F;B	Ty4(SB),K;j	X,K;V	a8
A	O,l2+16(FP)
A	T,l5+28(FP)
B(F),K;A	N,O;A	T,I;s$-24;R	K;s$24
B	m+0(FP),N
L	40(N),$0;V	a5;M	E,E;Ad	a3
A	l2+16(FP),G
M	G,G;c	a2;B	32(N),F;A	G,G
A	l5+28(FP),J
A	J,(F)(G*1);a2:A$1,E;U	a7;a3:W	E,E;U	a7;a4:B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$9120612,J;A$123,G;A$8666963,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$57,J;A$106,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;c	a6;a5:W	E,E
A E,r0+32(FP)
d
a6:B	F,N;W	E,E;a7:S$32,80(N)
A E,r0+32(FP)
d
a8:B	X,E;B	K,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:U	aa

TEXT ·Fn20470(SB),$0-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),E;A	J,G;Q(G)(E*1),F;B	·_consts+1160(SB),I;S	I,F;Q(E)(F*1),F;w	DL,(E)(G*1);B	·_consts+1160(SB),G;C	1(J),F;Q(F)(E*1),I;S	I,G;Q(E)(G*1),G;w	CL,(E)(F*1);C	2(J),G;Q(G)(E*1),F;B	·_consts+1160(SB),I;S	I,F;Q(E)(F*1),F;w	DL,(E)(G*1);C	3(J),G;Q(G)(E*1),F;B	·_consts+1160(SB),I;S	I,F;Q(E)(F*1),F;w	DL,(E)(G*1);C	4(J),G;Q(G)(E*1),F;B	·_consts+1160(SB),I;S	I,F;Q(E)(F*1),F;w	DL,(E)(G*1);C	5(J),G;Q(G)(E*1),F;B	·_consts+1160(SB),I;S	I,F;Q(E)(F*1),F;w	DL,(E)(G*1);B	·_consts+1160(SB),G;C	6(J),F;Q(F)(E*1),I;S	I,G;Q(E)(G*1),G;w	CL,(E)(F*1);B	·_consts+1160(SB),G;C	7(J),F;Q(F)(E*1),J;S	J,G;Q(E)(G*1),G;w	CL,(E)(F*1)
d

TEXT ·Fn20879(SB),$80-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);A$112,J;A$9129270,G;A$484,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;V	a0;W	E,E;U	a1;a0:A	E,60a;B	F,E;A$216,J;A$9129270,G;A$490,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),I
A	l0+8(FP),N
C	16(N),T;A	E,(I)(T*1);M	E,E;c	a2;B	I,64a;S$20,N;A$216,(I)(N*1);A	60a,J;S$32,J;B	F,E;W	G,G;A$76,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);A	60a,J;C	108(J),F;B	64a,I;A$32,(I)(F*1);C	24(J),F;B$6620516960021240235,N;B	N,(I)(F*1);C	16(J),F;B$-7276294671082564993,N;B	N,(I)(F*1);C	8(J),F;B$-6534734903820487822,N;B	N,(I)(F*1);A	J,F;B$-4942790177982912921,N;B	N,(I)(F*1)
B	m+0(FP),E
A	l1+12(FP),G
A	l2+16(FP),O
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn20708(SB);D 24a,E
A	l2+16(FP),O
S$-64,O;Aj	O
B	m+0(FP),E
A	60a,J;A$24445264,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn20708(SB);D 24a,E
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),I
C	12(I),N;A$112,(F)(N*1);S$8,I;A	60a,N;A	N,(F)(I*1);A$1,E;a1:
A E,r0+24(FP)
d
a2:B	F,E;A	60a,J;A$9129270,G;A$491,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+24(FP)
d
a4:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn2121(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;C-4(O),N;A	N,60a;A$0,(F)(N*1);B	·_consts+168(SB),N;A(N)(F*1),N;C-12(O),T;A	N,(F)(T*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$9242667,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a4;B	32(F),I
A	l0+8(FP),O
S$16,O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),J;A	60a,O;A(I)(O*1),O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1968(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;V	a0;B	32(F),E;B	F,G
A	l1+12(FP),J
B	E,F;A$1,E;U	a3;a0:A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn2014(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),F
A	l1+12(FP),J
A	J,I;A	E,(F)(I*1);A$776,E;a3:S$8,J;A	E,(F)(J*1);B	G,F;a4:A	56a,E;A	E,80(F)
d

TEXT ·Fn2122(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;C-4(O),N;A	N,60a;A$0,(F)(N*1);B	·_consts+168(SB),N;A(N)(F*1),N;C-12(O),T;A	N,(F)(T*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$9242667,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a4;B	32(F),I
A	l0+8(FP),O
S$16,O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),J;A	60a,O;A(I)(O*1),O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1969(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;V	a0;B	32(F),E;B	F,G
A	l1+12(FP),J
B	E,F;A$1,E;U	a3;a0:A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn2014(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),F
A	l1+12(FP),J
A	J,I;A	E,(F)(I*1);A$776,E;a3:S$8,J;A	E,(F)(J*1);B	G,F;a4:A	56a,E;A	E,80(F)
d

TEXT ·Fn2123(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;C-4(O),N;A	N,60a;A$0,(F)(N*1);B	·_consts+168(SB),N;A(N)(F*1),N;C-12(O),T;A	N,(F)(T*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$9242667,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a4;B	32(F),I
A	l0+8(FP),O
S$16,O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),J;A	60a,O;A(I)(O*1),O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1970(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;V	a0;B	32(F),E;B	F,G
A	l1+12(FP),J
B	E,F;A$1,E;U	a3;a0:A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn2014(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),F
A	l1+12(FP),J
A	J,I;A	E,(F)(I*1);A$776,E;a3:S$8,J;A	E,(F)(J*1);B	G,F;a4:A	56a,E;A	E,80(F)
d

TEXT ·Fn2124(SB),$64-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(I)(F*1),I;M	I,I;V	a1;C	16(J),I;A(I)(F*1),I;S$-8,I;A	I,I;A(F)(I*1),I;A(I)(F*1),I;C	12(I),N;A(N)(F*1),N;M	N,N;c	a3;C	8(I),T;A(T)(F*1),T;L	T,N;c	a0;C	20(I),N;A(N)(F*1),N;M	N,N;V	a0;M	T,T;c	a3;A	I,I;A(F)(I*1),I;A	I,J;W	O,O;U	a8;a0:A	I,I;A(F)(I*1),I;U	a4;a1:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a2
d
a2:
d
a3:W	I,I;a4:M	I,I;V	a5
A	G,l1+12(FP)
A	I,52a;B	·_consts+176(SB),I;A(I)(F*1),J;A$8891695,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn1920(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;B	32(F),F;A	52a,E;M	E,E
A	l1+12(FP),G
A	E,I;a5:c	a6;A	I,E;A(F)(E*1),E;C	4(I),J;A(F)(J*1),J;S$8,I;A(F)(I*1),I;C	8(G),O;A	I,(F)(O*1);C	4(G),O;A	J,(F)(O*1);A	G,G;A	E,(F)(G*1);M$65280,I;c	a6;A	E,E;n(F)(E*1);a6:
d
a7:A	N,T;a8:C	8(I),N;A	N,N;Q(F)(N*1),N;M	N,N;c	a9;M	O,O;c	a4;n	O;a9:S$32,I;A	T,N;AJ$5,T;S	J,T;L	I,T;AR	a7;U	a3

TEXT ·Fn2128(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;C-4(O),N;A	N,60a;A$0,(F)(N*1);B	·_consts+168(SB),N;A(N)(F*1),N;C-12(O),T;A	N,(F)(T*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$9242667,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a4;B	32(F),I
A	l0+8(FP),O
S$16,O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),J;A	60a,O;A(I)(O*1),O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1971(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;V	a0;B	32(F),E;B	F,G
A	l1+12(FP),J
B	E,F;A$1,E;U	a3;a0:A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn2014(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),F
A	l1+12(FP),J
A	J,I;A	E,(F)(I*1);A$776,E;a3:S$8,J;A	E,(F)(J*1);B	G,F;a4:A	56a,E;A	E,80(F)
d

TEXT ·Fn2149(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;C-4(O),N;A	N,60a;A$0,(F)(N*1);B	·_consts+184(SB),N;A(N)(F*1),N;C-12(O),T;A	N,(F)(T*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$9242667,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a4;B	32(F),I
A	l0+8(FP),O
S$16,O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),J;A	60a,O;A(I)(O*1),O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1969(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;V	a0;B	32(F),E;B	F,G
A	l1+12(FP),J
B	E,F;A$1,E;U	a3;a0:A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn1997(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),F
A	l1+12(FP),J
A	J,I;A	E,(F)(I*1);A$776,E;a3:S$8,J;A	E,(F)(J*1);B	G,F;a4:A	56a,E;A	E,80(F)
d

TEXT ·Fn21518(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);A$104,J;A$9135325,G;A$954,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a2;B	32(F),I;B	I,64a
A	l0+8(FP),N
M	N,N;V	a0;W	N,N;U	a1;a0:S$4,N;A(I)(N*1),N;a1:A	E,60a;A	N,56a;A	E,J;W	G,G;A$104,O;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);A	60a,E;C	64(E),F;B	64a,I;A$1,(I)(F*1);C	56(E),F;A$19,(I)(F*1);C	48(E),F;B$4294967297,N;B	N,(I)(F*1);C	40(E),F;B$34359738371,N;B	N,(I)(F*1);C	4(E),F;A$64,(I)(F*1);C	88(E),F;A	56a,N;A	N,(I)(F*1)
A E,r0+16(FP)
d
a2:B	F,E;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$9135325,J;A$956,G;A$8436282,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$57,J;A$786688,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn21528(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);A$104,J;A$9135325,G;A$973,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a2;B	32(F),I;B	I,64a
A	l0+8(FP),N
M	N,N;V	a0;W	N,N;U	a1;a0:S$4,N;A(I)(N*1),N;a1:A	E,60a;A	N,56a;A	E,J;W	G,G;A$104,O;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);A	60a,E;C	64(E),F;B	64a,I;A$2,(I)(F*1);C	56(E),F;A$19,(I)(F*1);C	48(E),F;B$4294967297,N;B	N,(I)(F*1);C	40(E),F;B$34359738371,N;B	N,(I)(F*1);C	4(E),F;A$64,(I)(F*1);C	88(E),F;A	56a,N;A	N,(I)(F*1)
A E,r0+16(FP)
d
a2:B	F,E;B E,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$9135325,J;A$975,G;A$8436422,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$57,J;A$786688,G;W	O,O;A	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn2153(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;C-4(O),N;A	N,60a;A$0,(F)(N*1);B	·_consts+184(SB),N;A(N)(F*1),N;C-12(O),T;A	N,(F)(T*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$9242667,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a4;B	32(F),I
A	l0+8(FP),O
S$16,O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),J;A	60a,O;A(I)(O*1),O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1968(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;V	a0;B	32(F),E;B	F,G
A	l1+12(FP),J
B	E,F;A$1,E;U	a3;a0:A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn1997(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),F
A	l1+12(FP),J
A	J,I;A	E,(F)(I*1);A$776,E;a3:S$8,J;A	E,(F)(J*1);B	G,F;a4:A	56a,E;A	E,80(F)
d

TEXT ·Fn21602(SB),$64-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),F;C	4(J),I;A(I)(F*1),J;A$9121190,G;A$86,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),G
A	l0+8(FP),F
S$56,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn17981(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),F
A	l0+8(FP),I
S$16,I;A	I,52a;A(I)(F*1),J;A$9121190,G;A$97,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),F;A	52a,N;A$0,(F)(N*1)
A	l0+8(FP),N
C	8(N),T;A	T,52a;A(T)(F*1),J;S$12,N;A(N)(F*1),G;A$9121190,O;A$99,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18831(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),F
A	l0+8(FP),J
C	48(J),I;B$1074790400,(F)(I*1);C	40(J),I;B$1,(F)(I*1);C	32(J),I;B$8,(F)(I*1);C	24(J),I;B$1048576,(F)(I*1);A	52a,I;A$0,(F)(I*1);A$9121190,G;A$89,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
L	40(F),$0;V	a1;a0:
d
a1:
d

TEXT ·Fn21622(SB),$80-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;B	F,64a;S$4,J;A(F)(G*1),G;A	G,48a;B E,(g);A J,8a;R ·gcasmFwdFn20064(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	12(N),T;A	T,60a;A(T)(F*1),J;S$16,N;A(N)(F*1),G;A$9130689,O;A$134,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18831(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	28(N),T;A	T,56a;A(T)(F*1),J;S$32,N;A(N)(F*1),G;A$9130689,O;A$135,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18831(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	20(N),T;A	T,52a;A(T)(F*1),J;S$24,N;A(N)(F*1),G;A$9130689,O;A$136,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn18831(SB)
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:B	32(F),E
A	l0+8(FP),G
C	44(G),F;A$0,(E)(F*1);C	36(G),F;B$0,(E)(F*1);A	56a,F;B$0,(E)(F*1);A	52a,F;B$0,(E)(F*1);A	60a,F;B$0,(E)(F*1);S$4,G;B$0,(E)(G*1);B	64a,G;A	48a,F;A	F,(E)(G*1)
d

TEXT ·Fn2172(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;C-4(O),N;A	N,60a;A$0,(F)(N*1);B	·_consts+184(SB),N;A(N)(F*1),N;C-12(O),T;A	N,(F)(T*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$9242667,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a4;B	32(F),I
A	l0+8(FP),O
S$16,O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),J;A	60a,O;A(I)(O*1),O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1971(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;V	a0;B	32(F),E;B	F,G
A	l1+12(FP),J
B	E,F;A$1,E;U	a3;a0:A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn1997(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),F
A	l1+12(FP),J
A	J,I;A	E,(F)(I*1);A$776,E;a3:S$8,J;A	E,(F)(J*1);B	G,F;a4:A	56a,E;A	E,80(F)
d

TEXT ·Fn2174(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;C-4(O),N;A	N,60a;A$0,(F)(N*1);B	·_consts+184(SB),N;A(N)(F*1),N;C-12(O),T;A	N,(F)(T*1);A	I,N;C-4(O),T;A	T,(F)(N*1);A$9242667,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a4;B	32(F),I
A	l0+8(FP),O
S$16,O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),J;A	60a,O;A(I)(O*1),O;A(O)(I*1),O;S$-8,O;A	O,O;A(O)(I*1),G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn1970(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;V	a0;B	32(F),E;B	F,G
A	l1+12(FP),J
B	E,F;A$1,E;U	a3;a0:A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn1997(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),F
A	l1+12(FP),J
A	J,I;A	E,(F)(I*1);A$776,E;a3:S$8,J;A	E,(F)(J*1);B	G,F;a4:A	56a,E;A	E,80(F)
d

TEXT ·Fn2182(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,60a;C-16(O),I;A	I,80(E);C-4(O),N;A	N,76a;A$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;A	I,N;C-4(O),T;A	T,(F)(N*1);A$8391991,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;L	E,$-1;c	a3;B	32(F),I
A	l0+8(FP),N
S$16,N;A	76a,T;A(T)(I*1),T;A(T)(I*1),J;A(N)(I*1),I;A	I,72a;B	F,E;A$8418371,G;A$3,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13251(SB);D 24a,E;A	E,68a
B	m+0(FP),E
B	32(E),F;A	76a,I;A(I)(F*1),I;A(I)(F*1),J;A$8884994,G;A$5,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13251(SB);D 24a,E;A	68a,G;M	G,G;c	a0;A	E,64a
B	m+0(FP),E
A	72a,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2004(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;A	64a,E;a0:M	E,E;V	a1
B	m+0(FP),F
U	a3;a1:A	72a,J;A	E,G
B	m+0(FP),E
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2005(SB)
B	m+0(FP),F
L	40(F),$0;c	a3;a2:
d
a3:A	60a,E;A	E,80(F)
d

TEXT ·Fn21922(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M$3,O;c	a3;B	32(E),F;C	32(G),I;C	32(J),O;A(O)(F*1),O;A(I)(F*1),I;M	O,O;c	a0;M	I,I;V	a1;M	O,O;a0:AW	CL;Q	CL,G;M	I,I;Al	DL;Q	DL,F;Aa	G,F;W	F,G;U	a2;a1:S$28,J;A(J)(F*1),J;A	J,I;C	28(G),O;A(O)(F*1),O;A	O,N;B(N)(F*1),N;C	8(J),T;A	T,T;B(T)(F*1),T;C	8(O),K;A	K,K;C	16(J),P;A	P,P;B(F)(P*1),P;C	16(O),X;A	X,X;S$24,J;A	J,J;S$24,O;A	O,O;B(F)(O*1),O;BH(F)(I*1),N;BH(F)(K*1),T;As	N,T;BH(F)(X*1),P;BH(F)(J*1),O;As	P,O;As	O,T;AN	T,T;Al	DL;Q	DL,G;a2:A	G,E
A E,r0+24(FP)
d
a3:A$1,E
A E,r0+24(FP)
d

TEXT ·Fn2194(SB),$96-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;A	I,56a;C-16(I),O;A	O,80(E);C	28(J),N;A(N)(F*1),N;M	N,N;c	a0;B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;U	a5;a0:
A	G,l1+12(FP)
A	O,72a;C	16(J),G;A(G)(F*1),G;A	G,52a;S$-80,G;A	G,G;A(G)(F*1),G;A	G,64a;S$8,G;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn13257(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a5;B	32(G),F
A	l1+12(FP),I
C	8(I),O;A$775,(F)(O*1);A	I,I;B	I,80a;A	E,(F)(I*1);B	G,E;A	64a,J;B E,(g);A J,8a;R ·gcasmFwdFn1983(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a5;B	32(G),F;A	52a,I;C-4(I),N;Q(F)(N*1),N;L	N,$1;V	a1;C-32(I),N;B(N)(F*1),N;B	·_consts+192(SB),T;B	N,(F)(T*1);C-40(I),N;B(N)(F*1),N;B	·_consts+200(SB),T;B	N,(F)(T*1);C-48(I),N;B(N)(F*1),N;B	·_consts+208(SB),T;B	N,(F)(T*1);C-56(I),N;B(N)(F*1),N;B	·_consts+216(SB),T;B	N,(F)(T*1);C-64(I),N;B(N)(F*1),N;B	·_consts+224(SB),T;B	N,(F)(T*1);C-72(I),N;B(N)(F*1),N;B	·_consts+232(SB),T;B	N,(F)(T*1);C-24(I),N;B(N)(F*1),N;B	·_consts+240(SB),T;B	N,(F)(T*1);C-16(I),N;B(N)(F*1),N;B	·_consts+248(SB),T;B	N,(F)(T*1);S$-8,I;A(I)(F*1),I;B	·_consts+256(SB),N;A	I,(F)(N*1);A$1263,J;U	a2;a1:A$1262,J;a2:C	8(E),I;A(I)(F*1),F;M	F,F;c	a3;A	E,68a;A	I,76a;A	J,60a;U	a7;a3:A	E,J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn1985(SB)
B	m+0(FP),G
L	40(G),$0;V	a5;a4:A	56a,E;A	E,80(G)
d
a5:
d
a6:A	68a,E
B	m+0(FP),G
A	60a,J;a7:A	J,O;A	E,J;B	G,E;A	72a,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn1988(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),F;B	80a,I;A(I)(F*1),J;A	72a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13301(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),F;A	76a,I;A(I)(F*1),F;M	F,F;V	a6;A	68a,E
B	m+0(FP),G
U	a3

TEXT ·Fn21975(SB),$80-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);M	J,J;V	a0;W	F,F;U	a1;a0:B	32(E),F;C	4(J),N;A(N)(F*1),F;a1:M$3,G;c	a5
B	E,m+0(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	F,60a;A$64,J;A$9121947,G;A$523,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;c	a4;A	E,64a;B	32(F),G;A	E,J;A	60a,I;A	I,(G)(J*1);B	F,E;B E,(g);R ·gcasmFwdFn17308(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a6;B	32(G),F;A	64a,I;C	16(I),O;A	E,(F)(O*1);M	E,E;c	a3;A	O,68a;A	E,J;B	G,E;A$65537,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn17316(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a6;B	32(F),I;M	E,E;V	a2;B	F,G;A	68a,O;B	I,F;U	a3;a2:A	64a,J;C	20(J),O;A$2,(I)(O*1);C	12(J),O;A$2048,(I)(O*1);C	8(J),O
A	l2+16(FP),N
A	N,(I)(O*1);B	F,E
A	l3+20(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn21976(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;V	a7;B	32(F),G;A	68a,O;B	G,F
B	m+0(FP),G
a3:A(F)(O*1),J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn17307(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;A	64a,E
B	m+0(FP),F
a4:A	E,J;A$9121947,G;A$543,O;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
L	40(F),$0;V	a6;a5:W	E,E
A E,r0+24(FP)
d
a6:W	E,E
A E,r0+24(FP)
d
a7:A	64a,E
A E,r0+24(FP)
d

TEXT ·Fn2204(SB),$80-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
A	80(E),F;C-16(F),N;B	32(E),T;A	N,80(E);M	G,G;c	a3;C	16(G),K;A(K)(T*1),K;M	K,K;c	a3
B	E,m+0(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	F,60a;A	N,68a;C	20(G),J;A	J,64a;C-4(F),O;C-8(F),I;A	K,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn13534(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;B	32(F),N;L	E,$-1;V	a0;A	68a,I;A	I,T;A	64a,K;A	K,(N)(T*1);B	F,E;W	J,J;A$2,G;A$9571327,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
L	40(F),$0;V	a1;B	F,E;A	60a,F;A$-1,G;U	a4;a0:A	60a,G;S$-4,G;A(G)(N*1),J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;c	a2;a1:W	E,E
A E,r0+32(FP)
d
a2:B	32(G),T;B	G,E
A	l1+12(FP),G
A	60a,F
A	l3+20(FP),I
A	l2+16(FP),O
a3:C(I)(O*1),J;A	J,J;C	20(G),I;M	G,G;A$0,G;AC	I,G;A	G,(T)(J*1);W	G,G;a4:A	F,80(E);A	G,E
A E,r0+32(FP)
d

TEXT ·Fn22240(SB),$96-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
A	80(E),N;C-80(N),F;B	32(E),K;A	F,80(E);M	J,J;V	a0;W	G,G;U	a9;a0:C	16(J),F;Q(F)(K*1),P;AQ$0,P;AM	a1;W	G,G;U	a9;a1:C-68(N),P;A$0,(K)(P*1);C	340(J),X;A(X)(K*1),X;M	X,X;V	a2;W	G,G;U	a8;a2:
B	E,m+0(FP)
A	N,76a;A	F,84a;M	G,G;V	a3;W	K,K;U	a5;a3:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	P,80a;C-64(N),G;C-68(N),O;A	X,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17994(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6;B	32(F),K;M	E,E;V	a4;B	F,E;A	84a,F;A	76a,N;W	G,G;U	a8;a4:A	80a,P;A(P)(K*1),K;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),O
A	76a,N;a5:S$-64,N;A	K,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;R ·gcasmFwdFn22232(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;c	a7;a6:W	E,E
A E,r0+24(FP)
d
a7:B	32(F),K;A	76a,N;A	E,G;B	F,E;A	84a,F;a8:Q(K)(F*1),J;Aa$2,J;w	BL,(K)(F*1);a9:A	N,80(E);A	G,E
A E,r0+24(FP)
d

TEXT ·Fn22254(SB),$88-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
AD	AL,(E);A	O,I;A$15018,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn22230(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;V	a0;W	E,E;U	a8;a0:B	F,E
A	l0+8(FP),J
A	l3+20(FP),G
W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn22247(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;V	a1;W	E,E;U	a8;a1:B	32(F),I
A	l0+8(FP),N
C	16(N),T;Q(I)(T*1),K;t$252,K;Aa$1,K;w	R10B,(I)(T*1);C	340(N),T;A	T,76a;A(T)(I*1),K;M	K,K;V	a2;B	F,E;B E,(g);R ·gcasmFwdFn17984(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a6;B	32(G),F;A	76a,I;A	E,(F)(I*1);M	E,E;c	a4
A	l0+8(FP),N
A	E,K;B	F,I;B	G,F;a2:S$336,N;A(N)(I*1),G;B	F,E;A	K,J
A	l2+16(FP),O
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17987(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;c	a3;A$1,E;U	a8;a3:B	32(F),G;A	76a,I;A(I)(G*1),G;U	a5;a4:B	G,F;W	G,G;a5:B	F,E;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn17985(SB)
B	m+0(FP),G
L	40(G),$0;c	a7;a6:W	E,E
A E,r0+32(FP)
d
a7:B	32(G),G;A	76a,F;A$0,(G)(F*1);W	E,E;a8:
A E,r0+32(FP)
d

TEXT ·Fn22307(SB),$96-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
A	80(E),N;C-80(N),F;B	32(E),K;A	F,80(E);M	J,J;V	a0;W	G,G;U	a9;a0:C	16(J),F;Q(F)(K*1),P;AQ$0,P;AM	a1;W	G,G;U	a9;a1:C-68(N),P;A$0,(K)(P*1);C	336(J),X;A(X)(K*1),X;M	X,X;V	a2;W	G,G;U	a8;a2:
B	E,m+0(FP)
A	N,76a;A	F,84a;M	G,G;V	a3;W	K,K;U	a5;a3:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	P,80a;C-64(N),G;C-68(N),O;A	X,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17994(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6;B	32(F),K;M	E,E;V	a4;B	F,E;A	84a,F;A	76a,N;W	G,G;U	a8;a4:A	80a,P;A(P)(K*1),K;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),O
A	76a,N;a5:S$-64,N;A	K,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;R ·gcasmFwdFn22299(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;c	a7;a6:W	E,E
A E,r0+24(FP)
d
a7:B	32(F),K;A	76a,N;A	E,G;B	F,E;A	84a,F;a8:Q(K)(F*1),J;Aa$2,J;w	BL,(K)(F*1);a9:A	N,80(E);A	G,E
A E,r0+24(FP)
d

TEXT ·Fn22321(SB),$88-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
AD	AL,(E);A	O,I;A$15080,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn22297(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;V	a0;W	E,E;U	a8;a0:B	F,E
A	l0+8(FP),J
A	l3+20(FP),G
W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn22314(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;V	a1;W	E,E;U	a8;a1:B	32(F),I
A	l0+8(FP),N
C	16(N),T;Q(I)(T*1),K;t$252,K;Aa$1,K;w	R10B,(I)(T*1);C	336(N),T;A	T,76a;A(T)(I*1),K;M	K,K;V	a2;B	F,E;B E,(g);R ·gcasmFwdFn17984(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a6;B	32(G),F;A	76a,I;A	E,(F)(I*1);M	E,E;c	a4
A	l0+8(FP),N
A	E,K;B	F,I;B	G,F;a2:S$332,N;A(N)(I*1),G;B	F,E;A	K,J
A	l2+16(FP),O
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn17987(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6;M	E,E;c	a3;A$1,E;U	a8;a3:B	32(F),G;A	76a,I;A(I)(G*1),G;U	a5;a4:B	G,F;W	G,G;a5:B	F,E;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn17985(SB)
B	m+0(FP),G
L	40(G),$0;c	a7;a6:W	E,E
A E,r0+32(FP)
d
a7:B	32(G),G;A	76a,F;A$0,(G)(F*1);W	E,E;a8:
A E,r0+32(FP)
d

TEXT ·Fn2234(SB),$80-12
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),J;A	96(E),F;A	J,I;z	F,J;L	J,$65536;AK	a0;R Hp7(SB);U	a3;a0:
B	E,m+0(FP)
A	I,68a;B	32(E),F;C-64(I),N;A	N,60a;A	N,80(E);C-32(I),N;A$5,(F)(N*1);C-28(I),N;A$48,(F)(N*1);C-15(I),J;A	J,64a;S$-32,I;A$15,G;A$9095303,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11088(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a1;B E,(g);R ·gcasmFwdFn9005(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),F;A	68a,G;C-44(G),I;A$9066992,(F)(I*1);C-48(G),I;A$8466483,(F)(I*1);S$-48,G;A$2,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn9007(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),F;A	60a,G;A	G,I;A$9114501,(F)(I*1);A	68a,I;S$-60,I;A	64a,O;A	O,(F)(I*1);A$2,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn9007(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B E,(g);R ·gcasmFwdFn9008(SB)
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:A	68a,E;A	E,80(G)
d
a3:U	a3

TEXT ·Fn22590(SB),$40-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
A	80(E),N;A	96(E),T;A	N,K;z	T,N;B	32(E),T;L	N,$65536;AK	a0;R Hp7(SB);U	a7;a0:C-80(K),N;A	N,80(E);AQ$1,G;AR	a1;W	G,G;U	a3;a1:M	J,J;V	a2;W	G,G;U	a3;a2:C-48(K),N;C	8(J),P;A(P)(T*1),P;C	12(J),X;A(X)(T*1),X;C-32(K),Z;A$-1,(T)(Z*1);C-36(K),Z;A	X,(T)(Z*1);C-40(K),X;A	P,(T)(X*1);C-44(K),P;A$5,(T)(P*1);A	N,P;A$8581150,(T)(P*1);C-68(K),P;C-52(K),X;A$0,(T)(X*1);C-60(K),Z;B$0,(T)(Z*1);A	P,P;B$0,(T)(P*1);A(T)(X*1),P;C-12(K),X;A	P,(T)(X*1);B(T)(Z*1),P;C-20(K),X;B	P,(T)(X*1);C-68(K),P;B(P)(T*1),P;C-28(K),X;B	P,(T)(X*1);B	64(E),T;D	O,O;j	T,O;AE	a6;B	56(E),T;AA$4,O;B(T)(O*1),P;B	8(T)(O*1),F;B	Ty7(SB),J;j	P,J;V	a5
B	E,m+0(FP)
A	K,28a;B(F),O;A	N,J;A	I,G;R	O
B	m+0(FP),I
L	40(I),$0;V	a4;A	28a,K;A	E,G;B	I,E;a3:A	K,80(E);A	G,E
A E,r0+24(FP)
d
a4:W	E,E
A E,r0+24(FP)
d
a5:B	P,E;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:AP	E,E;U	a7

TEXT ·Fn22602(SB),$112-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
A	80(E),F;A	F,92a;S$-16,F;A	J,I;k	32(E),I;A	F,80(E);A(I),J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn20062(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a2;B	32(F),G;A	92a,J;C-4(J),I;A$0,(G)(I*1);M	E,E;V	a0;W	E,E;U	a4;a0:A	E,96a;A	I,100a;B	F,E;B E,(g);R ·gcasmFwdFn17932(SB);D 8a,E
B	m+0(FP),E
L	40(E),$0;V	a2;A	92a,G;S$-4,G;A	96a,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn17446(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a2;A	E,88a;B	F,E;B E,(g);R ·gcasmFwdFn17933(SB);D 8a,E
B	m+0(FP),E
L	40(E),$0;V	a2;A	88a,G;M	G,G;AK	a1;B	32(E),G;A	100a,F;A(F)(G*1),J;M	J,J;c	a1;B E,(g);A J,8a;R ·gcasmFwdFn17401(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;A	100a,F;A$0,(G)(F*1);a1:A	96a,J;B E,(g);A J,8a;R ·gcasmFwdFn17198(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F;A	100a,P;A(P)(F*1),N
A	l0+8(FP),J
W	G,G;A	G,O;A	G,I
A	l3+20(FP),T
A	l4+24(FP),K
B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;R ·gcasmFwdFn22603(SB);D 40a,E
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+40(FP)
d
a3:A	92a,J;a4:A	J,80(F)
A E,r0+40(FP)
d

TEXT ·Fn22667(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;C	68(J),N;A(F)(N*1),N;L	I,N;AR	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	N,52a;W	T,T;U	a2;a0:A$1,E
A E,r0+24(FP)
d
a1:
A	l0+8(FP),J
A	l2+16(FP),O
a2:A	T,56a;C	80(J),I;Q(F)(I*1),I;A	80(E),N;A	N,48a;C-16(N),K;A	K,80(E);S	O,T;A	T,T;B(F)(T*1),T;C-8(N),K;A	K,60a;B	T,(F)(K*1);C-8(N),F;C	128(J),G;r$1,I;t$1,I;A	F,J;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn20497(SB)
B	m+0(FP),E
B	32(E),F;A	60a,I;B(I)(F*1),I
A	l1+12(FP),N
A	56a,T;C(T)(N*1),K;A	K,K;B	I,(F)(K*1);A	48a,I;A	I,80(E);A	52a,I;S	I,T
A	l3+20(FP),K
z	I,K;L	K,T;AM	a1;U	a0

TEXT ·Fn22776(SB),$128-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);L	I,$16;AR	a3;B	32(E),F;A	J,I;A(I)(F*1),I;C	28(J),N;A(N)(F*1),N;M	I,I;Al	R9B;Q	R9B,T;L	N,$2;AW	R10B;Q	R10B,K;M	T,K;V	a2;L	N,$2;V	a0;C(J)(I*1),N;C	4(N),N;A	N,N;w$-128,(F)(N*1);n	I;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
C-8(I),N;Aj	N;M	N,N;c	a1;B	F,112a;C(I)(J*1),J;C	4(J),J;W	G,G;A	N,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB)
B	m+0(FP),E
B	112a,F
A	l0+8(FP),J
a1:A	80(E),G;A	G,48a;C-144(G),I;A	I,68a;A	I,80(E);C	20(J),I;A	I,56a;C	12(J),I;A	I,52a;C	20(J),O;A	O,108a;Q(O)(F*1),N;C	12(J),T;A	T,104a;Q(T)(F*1),K;C	4(J),P;C	8(J),X;A	X,X;A(X)(F*1),X;A	X,64a;A	P,P;A(P)(F*1),P;A	P,60a;t$159,K;Aa$64,K;w	R10B,(F)(T*1);t$159,N;Aa$32,N;w	R8B,(F)(O*1);C-16(G),O;A	O,100a;A	P,(F)(O*1);C-12(G),O;A	O,96a;C-8(G),N;A	N,92a;C-16(G),N;A	N,88a;C-4(G),N;A	N,84a;C	24(J),T;A	T,80a;C	16(J),T;A	T,76a;S$-8,G;A	G,72a;A	P,(F)(G*1);A	X,(F)(O*1);A	X,(F)(N*1);A	I,J;B E,(g);A J,8a;R ·Fn20470(SB)
B	m+0(FP),E
A	52a,J;A	68a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn20471(SB)
B	m+0(FP),E
A	92a,J;A	68a,G;A$1,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn20497(SB)
B	m+0(FP),E
A	56a,J;B E,(g);A J,8a;R ·Fn20470(SB)
B	m+0(FP),E
A	56a,J;A	68a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn20471(SB)
B	m+0(FP),E
A	88a,J;A	68a,G;A$1,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn20497(SB)
B	m+0(FP),G
B	32(G),F;A	84a,I;A(I)(F*1),I;A	64a,O;W	O,I;A	80a,N;A	I,(F)(N*1);A	100a,I;A(I)(F*1),I;A	60a,N;W	N,I;A	108a,T;A	I,(F)(T*1);A	96a,I;A(I)(F*1),I;W	O,I;A	76a,O;A	I,(F)(O*1);A	72a,I;A(I)(F*1),I;W	N,I;A	104a,O;A	I,(F)(O*1);A	48a,I;A	I,80(G)
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
a2:C	12(J),I;B(F)(I*1),I;A	G,N;B	I,(F)(N*1);S$20,J;B(F)(J*1),J;S$8,G;B	J,(F)(G*1);A	O,G;A$16,(F)(G*1);A$1,E;U	a4;a3:W	E,E;a4:
A E,r0+24(FP)
d

TEXT ·Fn2281(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;W	I,I;W	O,O;U	a1;a0:n	N;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
B	I,F;A	N,I;a1:A	I,44a;B	O,48a;C(I)(G*1),N;A	N,N;Q(F)(N*1),F;C-65(F),N;Q	R8B,T;L	T,$25;AZ	a2;A	F,T;Aa$32,F;L	N,$26;CMOVLCS	F,T;Q	R9B,F;M	F,F;V	a3;U	a4;a2:M	F,F;c	a9;A	F,T;a3:A	T,40a;A$26961536,J;A	T,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37989(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;A	E,O;Q(O)(I*1),O;A	40a,N;Q	R8B,N;L	O,N;A$0,O;Ac	E,O;M	O,O;c	a7;L	O,$26961535;c	a6;S$-26961536,O;B	48a,N;AA$4,N;A	O,O;As	N,O;A	44a,N;L	N,$1;V	a0;U	a5;a4:W	E,E
A E,r0+16(FP)
d
a5:
A	l0+8(FP),G
A	G,G;w	DIB,(I)(G*1);A$1,E;U	a8;a6:W	E,E;U	a8;a7:W	E,E;a8:
A E,r0+16(FP)
d
a9:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn22881(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M	J,J;c	a1;M	G,G;c	a0;M	O,O;Ad	a2;B	32(E),F;C	1(O),I;U	a4;a0:A$1,E
A E,r0+24(FP)
d
a1:M	G,G;A$0,E;A$-1,G;AC	G,E
A E,r0+24(FP)
d
a2:W	E,E
A E,r0+24(FP)
d
a3:n	J;n	G;a4:A	J,O;Q(O)(F*1),O;M	O,O;c	a5;B	·_consts+1168(SB),N;S	N,O;Q(O)(F*1),O;A	G,T;Q(F)(T*1),T;S	T,N;Q(F)(N*1),N;L	N,O;V	a6;v	I;L	I,$1;AZ	a3;U	a2;a5:W	O,O;a6:A	G,G;Q(F)(G*1),G;B	·_consts+1168(SB),J;S	J,G;Q(F)(G*1),G;z	G,O;A	O,E
A E,r0+24(FP)
d

TEXT ·Fn22921(SB),$48-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	a9;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),I;C-32(T),N;A	N,80(E);C	292(J),N;A(N)(I*1),N;M	N,N;c	a2;C	17(N),T;Q(I)(T*1),T;M$144,T;V	a1;S$16,N;u$1,(I)(N*1);U	a2;a1:
A	G,l1+12(FP)
A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn22918(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),I
A	l1+12(FP),G
A	l0+8(FP),J
a2:L	G,$3082;c	a5;t$251,G;L	G,$10;V	a5;A	J,N;A(I)(N*1),N;C	68(N),T;A(I)(T*1),T;M	T,T;c	a3;B	64(E),I;D	T,T;j	I,T;AE	a8;B	56(E),I;AA$4,T;B(I)(T*1),K;B	8(I)(T*1),F;B	Ty3(SB),I;j	K,I;V	a7;B(F),I;A	N,J;W	G,G;A	G,O;s$-16;R	I;s$16
B	m+0(FP),I
L	40(I),$0;V	a6;B	32(I),G
A	l0+8(FP),J
A	E,F;B	I,E;B	G,I;A	F,G;U	a4;a3:W	G,G;a4:C	76(J),F;A	G,(I)(F*1);a5:S$32,80(E)
d
a6:
d
a7:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:U	a9

TEXT ·Fn23016(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	J,J;c	a5
A	J,l0+8(FP)
B	32(E),F;C	120(J),I;A(I)(F*1),I;M	I,I;c	a0;C	144(J),O;f(F)(O*1),O;L	G,O;AR	a1;a0:A	J,I;A(I)(F*1),J;C	64(J),I;A$25,(F)(I*1);A$25,G;B E,(g);A J,8a;A G,12a;R ·Fn22921(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;A$24564760,G;U	a2;a1:C(G)(G*4),G;C(I)(G*8),G;a2:A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn22979(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a6;A	E,40a;B	32(G),F
A	l0+8(FP),I
A	I,O;S$36,I;A	I,44a;A(I)(F*1),N;A(O)(F*1),J;M	N,N;V	a3;C	87(J),O;Q(F)(O*1),O;M	O,O;V	a3;W	G,G;U	a4;a3:B	G,E;A	N,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn22912(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a6;B	32(F),F;A	44a,I;A	E,G;A	40a,E;a4:A	G,(F)(I*1)
A E,r0+16(FP)
d
a5:A$24564760,J;B E,(g);A J,8a;R ·gcasmFwdFn22979(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a7;a6:W	E,E
A E,r0+16(FP)
d
a7:
A E,r0+16(FP)
d

TEXT ·Fn23020(SB),$104-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
AD	AL,(E);v	G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn23021(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;V	a2
A	l2+16(FP),G
M	G,G;c	a1;B	32(F),T
A	l0+8(FP),K
S$100,K
A	l1+12(FP),P
C(P)(P*4),J;AJ$3,J;S(T)(K*1),J;A	J,84a;S$-40,J
A	l3+20(FP),T
D	T,O;B	F,E;W	I,I
A	l4+24(FP),N
B E,(g);A J,8a;A G,12a;B O,16a;A I,24a;A N,28a;R ·gcasmFwdFn22917(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),I
A	l0+8(FP),O
A	O,O;A(O)(I*1),J;C	84(J),N;Q(I)(N*1),N;A	84a,T;S$-22,T;w	R8B,(I)(T*1);M	E,E;V	a0;W	E,E;U	a5;a0:A	E,80a;B	O,88a;C	64(J),O;A	E,(I)(O*1);A	E,G;B	F,E;B E,(g);A J,8a;A G,12a;R ·Fn22921(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;B	88a,I;A(I)(F*1),J;A	80a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn22912(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3
A E,r0+32(FP)
d
a1:W	E,E
A E,r0+32(FP)
d
a2:
A	l4+24(FP),I
C-1(I),O;L	O,$-3;AZ	a5;B	64(F),O;D	I,I;j	O,I;AE	a7;B	56(F),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),I;B	Ty6(SB),J;j	N,J;V	a6;A	E,76a;B(I),G;B	F,E
A	l2+16(FP),J
B	I,F;s$-40;R	G;s$40
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
A E,r0+32(FP)
d
a4:A	76a,E;a5:
A E,r0+32(FP)
d
a6:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);AP	E,E

TEXT ·Fn23027(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	G,G;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
A	l0+8(FP),G
M	G,G;c	a0
B	m+0(FP),F
B	32(F),F;z$-128,G;A(G)(F*1),G;M	G,G;c	a0;C	4(G),J;t$1073741823,E;A(J)(F*1),J
A	l1+12(FP),I
A$2,O;U	a1;a0:W	E,E
A E,r0+16(FP)
d
a1:C(G)(O*4),N;C(G)(O*4),T;C	8(T),T;M	E,E;V	a2;W	K,K;U	a8;a2:A	T,T;Q(T)(F*1),T;M	T,T;V	a3;A	I,T;W	K,K;U	a7;a3:C(G)(O*4),K;C	9(K),K;C-1(E),P;A	I,X;U	a5;a4:n	K;v	P;a5:A	I,Z;Q(Z)(F*1),Z;L	T,Z;V	a6;M	Z,Z;c	a6;M	P,P;c	a6;A	K,T;Q(T)(F*1),T;n	I;M	T,T;V	a4;W	T,T;a6:A	T,K;A	X,T;a7:A	I,I;Q(I)(F*1),I;z	I,K;A	T,I;a8:M	K,K;V	a9;C(E)(N*1),T;C	8(T),T;A	T,T;Q(T)(F*1),T;M	T,T;c	aa;a9:C(G)(O*4),N;C	4(N),N;A	N,N;A(N)(F*1),N;S	N,O;L	J,O;AU	a1;U	a0;aa:A	N,G;A(G)(F*1),E
A E,r0+16(FP)
d

TEXT ·Fn23175(SB),$40-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),N;A	80(E),T;C-16(T),K;A	K,80(E);A	J,K;A(K)(N*1),K;C	220(K),P;k	P,N;D(N),N;B	64(E),P;j	P,N;AE	a5;B	56(E),P;AA$4,N;B(P)(N*1),X;B	8(P)(N*1),F;B	Ty4(SB),N;j	X,N;V	a4
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	T,28a;B(F),N;C-4(T),O;A	K,J;W	I,I;R	N
B	m+0(FP),N
L	40(N),$0;V	a3;M	E,E;V	a1;B	32(N),G;A	28a,F;C-4(F),J;A(J)(G*1),J;C	8(J),I;A(I)(G*1),I;C	4(I),O;A(G)(O*1),T
A	l1+12(FP),K
L	T,K;c	a0;C	72(I),T;A	J,(G)(T*1);C	52(I),T
A	l0+8(FP),P
A	P,(G)(T*1);A	K,(G)(O*1);S$4,J;A(J)(G*1),J;C	56(I),O;A	J,(G)(O*1);C	9(I),J;L	K,$1;A$0,O;A$100,T;Ac	T,O;w	DIB,(G)(J*1);a0:
A	l2+16(FP),J
A	J,J;A	I,(G)(J*1);U	a2;a1:A	28a,F;a2:A	F,80(N)
A E,r0+24(FP)
d
a3:W	E,E
A E,r0+24(FP)
d
a4:B	X,E;B	N,J;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);AP	E,E

TEXT ·Fn23241(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	24(J),I;A(F)(I*1),I;L	I,$32;Ak	a0;C	32(J),I;A(I)(F*1),I;C	8(J),N;A	I,(F)(N*1);C	16(J),N;f(N)(F*1),T;t$45,T;u	T,(F)(N*1);U	a1;a0:A$32,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn22914(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;B	32(F),I;M	E,E;V	a4
A	l0+8(FP),G
C	8(G),O;A(O)(I*1),I;B	F,E;A	G,J;a1:A	J,G;A	I,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn23240(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l0+8(FP),J
C	18(J),I;w$1,(F)(I*1);C	16(J),I;f(I)(F*1),O;Aa$514,O;A	O,N;t$65491,O
A	l2+16(FP),T
M	T,T;AC	O,N;u	N,(F)(I*1)
A	l1+12(FP),G
L	G,$1;c	a3;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn22994(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+24(FP)
d
a3:W	E,E
A E,r0+24(FP)
d
a4:
A	l0+8(FP),G
S$18,G;w$0,(I)(G*1);A$7,E
A E,r0+24(FP)
d

TEXT ·Fn23393(SB),$96-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	35(J),I;Q(F)(I*1),O;M	O,O;c	a0;W	E,E;U	a3;a0:C	8(J),O;A(F)(O*1),N;M	N,N;c	a1;A$1,E;U	a3;a1:
B	E,m+0(FP)
A	I,76a;A	O,72a;A	J,I;B	I,80a;C	16(J),O;C	4(J),N;A	N,68a;A(I)(F*1),T;A	T,60a;A$0,(F)(I*1);A(O)(F*1),J;S(F)(N*1),G;C	100(G),F;L	G,$100;A$100,I;BI	I,F;A	F,64a;A	F,G;B E,(g);A J,8a;B G,16a;R ·gcasmFwdFn22872(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a5;B	32(F),I;M	E,E;c	a4;A	72a,N;A	64a,T;A	T,(I)(N*1);B	80a,N;A	E,(I)(N*1);A	68a,N;A(N)(I*1),O;M	O,O;V	a2;A$1,E;U	a3;a2:A	E,J;A	60a,G;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A$1,E;a3:
A E,r0+16(FP)
d
a4:A	76a,G;w$1,(I)(G*1);W	E,E
A E,r0+16(FP)
d
a5:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn23506(SB),$72-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),K;A	J,P;A(P)(K*1),P;C	364(P),X;A(X)(K*1),X;M	X,X;V	a0;W	E,E;U	a7;a0:C	181(P),Z;Q(Z)(K*1),Z;M	Z,Z;c	a1;W	E,E;U	a7;a1:C	220(J),Z;Q(Z)(K*1),Z;M	Z,Z;c	a2;W	E,E;U	a7;a2:S$368,P;C	260(J),Z;B	64(E),Y;D	X,X;A(P)(K*1),P;A(Z)(K*1),T;j	Y,X;AE	a9;B	56(E),K;AA$4,X;B(K)(X*1),Z;B	8(K)(X*1),F;B	Ty8(SB),K;j	Z,K;V	a8
B	E,m+0(FP)
A	J,l0+8(FP)
B(F),K;A	P,J;s$-24;R	K;s$24
B	m+0(FP),K
L	40(K),$0;V	a5;L	E,$1;V	a3;A$9021922,E;A$23,G;U	a4;a3:M$-3,E;c	a7;A$8720278,E;A$1,G;a4:A	G,60a
A	l0+8(FP),J
A	E,G;W	O,O;B	K,E;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn22913(SB)
B	m+0(FP),F
L	40(F),$0;c	a6;a5:W	E,E
A E,r0+32(FP)
d
a6:B	32(F),G
A	l0+8(FP),F
S$12,F;A	60a,J;A	J,(G)(F*1);A$1,E;a7:
A E,r0+32(FP)
d
a8:B	Z,E;B	K,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);AP	E,E

TEXT ·Fn23549(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;L	G,$1;V	a1;C	19(J),G;Q(F)(G*1),I;M	I,I;V	a0;C	48(J),G;A(F)(G*1),E;n	E;A	E,(F)(G*1)
A E,r0+16(FP)
d
a0:v	I;w	SIB,(F)(G*1);Q	SIB,G;C(J)(G*4),G;C	136(G),G;A	G,G;A(G)(F*1),E
A E,r0+16(FP)
d
a1:C	32(J),I;A(I)(F*1),O;L	G,O;AU	a2;z	G,O;A	O,(F)(I*1);S$36,J;A(J)(F*1),E;S	E,G;A	G,(F)(J*1)
A E,r0+16(FP)
d
a2:S$48,J;A(F)(J*1),E;S	E,G;A	G,(F)(J*1);n	E
A E,r0+16(FP)
d

TEXT ·Fn23552(SB),$0-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	J,J;c	a0;B	32(E),E;U	a2;a0:
d
a1:A	F,J;a2:C	4(J),F;A(F)(E*1),I;M$532480,I;c	a5;AQ$19,I;AM	a3;C	20(J),F;A(F)(E*1),F;S$8,F;U	a4;a3:A	J,O;Q(E)(O*1),O;L	O,$114;V	a6;C	12(J),F;a4:A	F,F;A(E)(F*1),F;M	F,F;V	a1;U	a0;a5:A	J,N;Q(E)(N*1),O;a6:L	O,$176;c	a0;C	28(J),N;A	G,(E)(N*1);A	J,G;w$-80,(E)(G*1);C	2(J),G;w	DIB,(E)(G*1);t$-8193,I;A	I,(E)(F*1);U	a0

TEXT ·Fn2411(SB),$64-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;B	·_consts+264(SB),I;S	J,I;A(F)(I*1),I;M	I,I;c	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,40a;A	I,O;A(O)(F*1),N;L	N,$-1;c	a1;B	·_consts+272(SB),T;S	I,T;A(F)(T*1),T;M	T,T;c	a0;B	O,48a;B	·_consts+280(SB),O;S	O,I;A(F)(I*1),G;A	N,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2412(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),G;B	·_consts+272(SB),F;A	40a,I;S	I,F;A$0,(G)(F*1);B	48a,F;A(G)(F*1),N;a0:A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn14042(SB);D 16a,E
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),J
A	40a,I;a1:C	4(I),O;A(O)(F*1),N;L	N,$-1;c	a3;B	·_consts+272(SB),T;S	I,T;A(F)(T*1),T;M	T,T;c	a2;A	O,44a;B	·_consts+280(SB),O;S	O,I;A(F)(I*1),G;A	N,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2412(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),G;B	·_consts+272(SB),F;A	40a,I;S	I,F;A$0,(G)(F*1);A	44a,F;A(G)(F*1),N;a2:A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn14042(SB);D 16a,E
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),J
A	40a,I;a3:B	·_consts+264(SB),G;S	J,G;A$0,(F)(G*1);A	I,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;c	a5;a4:
d
a5:
d

TEXT ·Fn24194(SB),$32-12
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;B	32(E),O;L	I,$65536;AK	a0;R Hp7(SB);U	ac;a0:C-32(N),I;A	I,80(E);M	J,J;c	a4
B	E,m+0(FP)
A	J,l0+8(FP)
C	16(J),I;A(O)(I*1),I;M	I,I;c	a1;C	8(J),N;k	N,O;D(O),O;B	64(E),N;j	N,O;AE	ab;B	56(E),N;AA$4,O;B(O)(N*1),T;B	8(O)(N*1),F;B	Ty6(SB),O;j	T,O;V	aa;B(F),G;A	I,J;R	G
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),O
A	l0+8(FP),J
a1:B	·_consts+1176(SB),I;A(O)(I*1),I;M	I,I;c	a2;B	·_consts+1184(SB),I;k	O,I;D(I),I;B	64(E),O;j	O,I;AE	a9;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty5(SB),I;j	N,I;V	a8;B(F),G;R	G
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),O;B	·_consts+1200(SB),I;z	E,(O)(I*1);B	·_consts+1208(SB),I;v(O)(I*1);B	G,E
A	l0+8(FP),J
a2:k	·_consts+1192(SB),O;D(O),I;B	64(E),O;j	O,I;AE	a7;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty6(SB),I;j	N,I;V	a6;B(F),G;R	G
B	m+0(FP),G
L	40(G),$0;c	a5;a3:
d
a4:B	E,G;a5:S$32,80(G)
d
a6:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	T,E;B	O,J;B	Ty2(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn24263(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),G;A	96(E),F;A	G,I;z	F,G;L	G,$65536;AK	a0;R Hp7(SB);U	a9;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
C-32(I),G;A	G,80(E);B E,(g);A J,8a;R ·gcasmFwdFn24264(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G
A	l0+8(FP),F
S$4,F;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn22907(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),I;B	·_consts+1176(SB),O;A(I)(O*1),O;M	O,O;c	a1;B	·_consts+1184(SB),O;k	O,I;D(I),I;B	64(E),O;j	O,I;AE	a8;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty5(SB),J;j	N,J;V	a7;B(F),G
A	l0+8(FP),J
s$-24;R	G;s$24
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),I;B	·_consts+1200(SB),O;z	E,(I)(O*1);B	·_consts+1208(SB),O;v(I)(O*1);U	a2;a1:B	E,G;a2:k	·_consts+1192(SB),I;D(I),I;B	64(G),O;j	O,I;AE	a6;B	56(G),O;AA$4,I;B(I)(O*1),E;B	8(I)(O*1),F;B	Ty6(SB),J;j	E,J;V	a5;B(F),I;B	G,E
A	l0+8(FP),J
s$-24;R	I;s$24
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:S$32,80(G);W	E,E
A E,r0+16(FP)
d
a5:B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:U	a9

TEXT ·Fn24384(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),I;A	80(E),O;C-16(O),N;A	N,80(E);C-4(O),N;A$0,(I)(N*1);B	·_consts+1216(SB),T;k	T,I;D(I),I;B	64(E),T;j	T,I;AE	a9;B	56(E),T;AA$4,I;B(I)(T*1),K;B	8(I)(T*1),F;B	Ty7(SB),I;j	K,I;V	a8
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,56a;A	N,68a;B(F),I;A$1,J;A$12,G;s$-32;R	I;s$32
B	m+0(FP),I
L	40(I),$0;V	a2;M	E,E;V	a0;A$27,E;U	a3;a0:A	E,64a;B	32(I),F;C	8(E),N
A	l1+12(FP),T
w	R9B,(F)(N*1);C	4(E),N;A$1,(F)(N*1);A	E,N;A$0,(F)(N*1);A	56a,J;S$-4,J;A$27920952,G;A	E,O;B	I,E;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn24308(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;B	32(F),I;M	E,E;V	a1;A	68a,G;A(G)(I*1),G
A	l0+8(FP),J
C	4(J),O;C	16(J),N;S$12,J;A(O)(I*1),T;A	G,(I)(O*1);Q(I)(N*1),O;A(J)(I*1),J;U	a7;a1:B	·_consts+1224(SB),O;k	O,I;D(I),I;B	64(F),O;j	O,I;AE	a5;B	56(F),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),I;B	Ty6(SB),J;j	N,J;V	a4;A	E,60a;B(I),G;B	F,E;A	64a,J;B	I,F;s$-32;R	G;s$32
B	m+0(FP),G
L	40(G),$0;V	a2;B	G,I;A	60a,E;U	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:A	56a,G;A	G,80(I)
A E,r0+16(FP)
d
a4:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);a6:A	N,G;a7:C	16(G),N;w	DIB,(I)(N*1);C	12(G),N;A	J,(I)(N*1);S$4,G;A(G)(I*1),N;M	N,N;V	a6;A	T,(I)(G*1);B	F,I;W	E,E;U	a3;a8:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);AP	E,E

TEXT ·Fn24419(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	68(G),I;A	I,O;A(O)(F*1),O;M	O,O;c	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,68a;A	O,64a;S$100,G;A(G)(F*1),J;A	J,60a;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;C	1(E),O
B	m+0(FP),E
A	l0+8(FP),J
A	60a,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn24535(SB);D 24a,E
B	m+0(FP),G
L	40(G),$0;V	a0;A	64a,F;L	E,F;V	a3;A	E,72a;B	G,E;A	68a,J;B E,(g);A J,8a;R ·gcasmFwdFn24677(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l1+12(FP),I
S$440,I;t$-8388609,(F)(I*1);A	72a,G;C	12(G),N;A(F)(N*1),N;M	N,N;V	a2;A	I,76a;C	16(G),I;A(I)(F*1),O;S$20,G
A	l0+8(FP),J
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn24534(SB)
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:B	32(F),F;A	76a,I;a2:t$-8388609,(F)(I*1)
A	l0+8(FP),E
S$24,E;v(F)(E*1);a3:
d

TEXT ·Fn24442(SB),$80-12
H
B m+0(FP),E
B	32(E),I;k	·_consts+1216(SB),I;D(I),I;B	64(E),O;j	O,I;AE	a6;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty7(SB),J;j	N,J;V	a5
B	E,m+0(FP)
B(F),I;A$1,J;A$168,G;s$-32;R	I;s$32
B	m+0(FP),I
L	40(I),$0;V	a3;M	E,E;V	a0;W	J,J;U	a1;a0:A	E,68a;B	32(I),F;A	E,T;A$2115074590,(F)(T*1);C	4(E),T;Aa$2,(F)(T*1);C	12(E),T;A	80(I),K;C-24(K),P;B$0,(F)(P*1);A	T,T;B$0,(F)(T*1);C-16(K),T;B$0,(F)(T*1);C	20(E),T;B$0,(F)(T*1);C-8(K),T;B$0,(F)(T*1);C	28(E),T;B$0,(F)(T*1);C	8(E),T;A$1,(F)(T*1);C	128(E),J;B	I,E;A$23,G;A$16148,O;A$16149,I;A$16479,N;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn24531(SB)
B	m+0(FP),E
B E,(g);R ·gcasmFwdFn24520(SB);D 8a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),G;A	68a,J;C	52(J),I;A	E,(G)(I*1);M	E,E;c	a2;C	4(E),F;A$0,(G)(F*1);C	2164(E),F;Aa$131072,(G)(F*1);a1:A	J,E
A E,r0+8(FP)
d
a2:B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn24443(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
A E,r0+8(FP)
d
a4:W	E,E
A E,r0+8(FP)
d
a5:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);AP	E,E

TEXT ·Fn24588(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);A	G,J;W	G,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37982(SB);D 24a,E;M	E,E;c	a0;A$8678093,E;U	a7;a0:
A	l2+16(FP),O
L	O,$3;AM	a1
B	m+0(FP),E
B	32(E),F;U	a2;a1:S$-2,O
B	m+0(FP),E
A	l1+12(FP),J
A$13,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37982(SB);D 24a,E;M	E,E;V	a6
B	m+0(FP),E
B	32(E),F
A	l2+16(FP),O
a2:
A	l0+8(FP),I
C	188(I),N;A(F)(N*1),N;L	N,$2;AK	a3;W	E,E;U	a8;a3:AW	R8B
A	l1+12(FP),J
A	J,T;Q(F)(T*1),F;Q	R8B,N;L	F,$32;AW	R9B;Q	R9B,T;L	F,$9;AW	DL;Q	DL,F;M	T,F;Al	DL;Q	DL,F;M	F,N;c	a4;W	E,E;U	a8;a4:A$58,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37982(SB);D 24a,E;M	E,E;c	a5;W	E,E;U	a8;a5:A$8712013,E;U	a7;a6:A$8678112,E;a7:
A	l0+8(FP),J
A	E,G;W	O,O
B	m+0(FP),E
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn24486(SB)
B	m+0(FP),F
L	40(F),$0;V	a9;A$8,E;a8:
A E,r0+24(FP)
d
a9:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn24649(SB),$96-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
AD	AL,(E);A	G,O;A	J,G;A$24605240,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn24648(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;M	E,E;c	a4;B	32(F),I;C	4(E),N;A	E,T;A(T)(I*1),K;S$4,K;k	I,K;D(K),K;B	64(F),P;A(N)(I*1),J;j	P,K;AE	ae;B	56(F),I;AA$4,K;B(K)(I*1),P;B	8(K)(I*1),I;B	Ty0(SB),K;j	P,K;V	ad;A	E,68a;A	N,76a;B	T,80a;B(I),N;B	F,E
A	l2+16(FP),G
A	l3+20(FP),O
B	I,F;s$-32;R	N;s$32
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),I;B	80a,O;A(O)(I*1),O
A	l4+24(FP),N
M	N,N;V	a0;A	68a,T;C	8(T),K;A(I)(K*1),N;C	12(O),K;S(I)(K*1),N;U	a1;a0:A	68a,T;a1:C	8(O),K;AI(K)(I*1),P;D(P),P;B	64(E),X;A	76a,Z;A(Z)(I*1),G;j	X,P;AE	ac;B	56(E),I;AA$4,P;B(P)(I*1),X;B	8(P)(I*1),F;B	Ty1(SB),J;j	X,J;V	ab;A	O,64a;A	K,76a;A	N,60a;B(F),I;A	N,J;s$-32;R	I;s$32
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),I;A	68a,N;C	8(N),T;A	64a,K;C	20(K),P;S$4,K;k	I,K;D(K),K;B	64(E),X;A(I)(T*1),J;A(P)(I*1),O;j	X,K;AE	aa;B	56(E),I;AA$4,K;B(K)(I*1),P;B	8(K)(I*1),F;B	Ty0(SB),I;j	P,I;V	a9;A	T,72a;B(F),I;A	60a,G;s$-32;R	I;s$32
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),I;A	76a,O;k	I,O;D(O),O;B	64(E),N;A	72a,T;A(I)(T*1),G;j	N,O;AE	a8;B	56(E),I;AA$4,O;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty1(SB),J;j	N,J;V	a7;B(F),I;A	60a,J;s$-32;R	I;s$32
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),I;k	·_consts+1224(SB),I;D(I),I;B	64(E),O;j	O,I;AE	a6;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty6(SB),J;j	N,J;V	a5;B(F),G;A	68a,J;s$-32;R	G;s$32
B	m+0(FP),G
L	40(G),$0;c	a3;a2:W	E,E
A E,r0+32(FP)
d
a3:W	E,E
A E,r0+32(FP)
d
a4:A$27,E
A E,r0+32(FP)
d
a5:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	P,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:B	X,E;B	Ty2(SB),G;R	Tsig(SB);ac:R	Tbnd(SB);ad:B	P,E;B	K,J;B	Ty2(SB),G;R	Tsig(SB);ae:R	Tbnd(SB);AP	E,E

TEXT ·Fn24673(SB),$40-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
A	80(E),T;A	96(E),K;A	T,P;z	K,T;L	T,$65536;AK	a0;R Hp7(SB);U	a8;a0:C-32(P),T;B	32(E),K;A	T,80(E);L	O,$11;V	a1;C	8(J),G;A(G)(K*1),G;S$4,G;A(K)(G*1),G;C	20(G),F;f(K)(F*1),F;A	I,J;A	F,(K)(J*1);S$4,G;A(K)(G*1),G;A	N,F;A	G,(K)(F*1);W	G,G;U	a4;a1:L	O,$15;V	a2;A	N,G;A$0,(K)(G*1);W	G,G;U	a4;a2:C	4(J),T;A(T)(K*1),J;M	J,J;V	a3;A$48,G;U	a4;a3:A	J,T;A(K)(T*1),T;S$52,T;k	K,T;D(T),T;B	64(E),K;j	K,T;AE	a7;B	56(E),K;AA$4,T;B(K)(T*1),P;B	8(K)(T*1),F;B	Ty9(SB),T;j	P,T;V	a6
B	E,m+0(FP)
B(F),T;R	T
B	m+0(FP),T
L	40(T),$0;V	a5;A	E,G;B	T,E;a4:S$32,80(E);A	G,E
A E,r0+32(FP)
d
a5:W	E,E
A E,r0+32(FP)
d
a6:B	P,E;B	T,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:AP	E,E;U	a8

TEXT ·Fn24694(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),I;k	·_consts+1232(SB),I;D(I),I;B	64(E),O;j	O,I;AE	a8;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty5(SB),I;j	N,I;V	a7
B	E,m+0(FP)
A	J,l0+8(FP)
B(F),G;A$80,J;s$-32;R	G;s$32
B	m+0(FP),G
L	40(G),$0;V	a3;M	E,E;V	a0;W	E,E;U	a1;a0:A	E,60a;B	32(G),F;C	12(E),I;B$3255307777713450285,N;B	N,(F)(I*1);C	8(E),I;A$0,(F)(I*1);A	E,I;B$0,(F)(I*1);C	20(E),I;B	N,(F)(I*1);C	28(E),I;B	N,(F)(I*1);C	36(E),F;B	G,E
A	l0+8(FP),J
A	F,G;A$23,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn24956(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),I;M	E,E;V	a2;A	60a,E;C	72(E),G;B$0,(I)(G*1);C	64(E),G;B$0,(I)(G*1);a1:
A E,r0+16(FP)
d
a2:B	·_consts+1224(SB),O;k	O,I;D(I),I;B	64(F),O;j	O,I;AE	a6;B	56(F),O;AA$4,I;B(I)(O*1),E;B	8(I)(O*1),I;B	Ty6(SB),J;j	E,J;V	a5;B(I),G;B	F,E;A	60a,J;B	I,F;s$-32;R	G;s$32
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:W	E,E
A E,r0+16(FP)
d
a5:B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);AP	E,E

TEXT ·Fn24728(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),N;A	N,60a;C-32(N),T;A	T,80(E);C-24(N),T;C-8(N),K;A	K,68a;A	T,(F)(K*1);C-12(N),K;A$8000000,(F)(K*1);C-16(N),K;A$0,(F)(K*1);A	T,T;B$0,(F)(T*1);C-4(N),T;A	T,64a;w$0,(F)(T*1);C-8(N),F;A	J,O;A	G,I;A	F,J;A$16282,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn24723(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),I;A	64a,O;Q(I)(O*1),O;A	68a,N;A(N)(I*1),J;M	O,O;V	a1;C	4(J),O;A(I)(O*1),O;M	O,O;c	a0;A	J,G;A(G)(I*1),G;U	a4;a0:B	·_consts+1240(SB),O;k	O,I;D(I),I;B	64(E),O;j	O,I;AE	a6;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty5(SB),J;j	N,J;V	a5;B(F),G;A$9844351,J;s$-32;R	G;s$32
B	m+0(FP),G
L	40(G),$0;V	a2;A	E,F;B	G,E;A	F,G;U	a4;a1:B E,(g);A J,8a;R ·gcasmFwdFn25153(SB)
B	m+0(FP),G
L	40(G),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:B	G,E;W	G,G;a4:A	60a,F;A	F,80(E);A	G,E
A E,r0+16(FP)
d
a5:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);AP	E,E

TEXT ·Fn24855(SB),$96-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),G;A	80(E),F;C-16(F),T;A	T,80(E);C-4(F),K;A	O,(G)(K*1);L	I,$4;AM	a0;W	G,G;U	ad;a0:A	O,I;Q(G)(I*1),I;S$-48,I;Q	SIB,I;L	I,$9;AE	a1;W	G,G;U	ad;a1:C	1(O),I;Q(I)(G*1),I;S$-48,I;Q	SIB,I;L	I,$9;AE	a2;W	G,G;U	ad;a2:C	2(O),I;Q(I)(G*1),I;S$-48,I;Q	SIB,I;L	I,$9;AE	a3;W	G,G;U	ad;a3:C	3(O),I;Q(I)(G*1),I;L	I,$32;c	a4;W	G,G;U	ad;a4:C-4(F),I;A	T,O;B$0,(G)(O*1);A	I,I;A(G)(I*1),T;A	T,K;Q(G)(K*1),K;C-58(K),P;Q	R11B,P;L	P,$246;AM	a5;A$8,J;U	ab;a5:B	·_consts+1248(SB),P;S	P,K;Q(G)(K*1),K;M	K,K;V	a6;A$8,J;U	ab;a6:
B	E,m+0(FP)
A	N,l4+24(FP)
B	G,80a;A	F,40a;B	O,72a;B	I,64a;n	T;W	J,J;U	a8;a7:C	1(F),T;B	G,J;A	I,K;a8:A	T,44a;B	J,56a;A	K,E;t$15,E;B	E,48a;k$-999,E;NEGQ	E;A$10,J;B E,(g);B J,8a;R ·gcasmH162(SB);B 16a,E;B	56a,G;j	E,G;Ak	aa;k	G,G;AI(G)(G*4),G;A	44a,F;A	F,I;B	80a,O;Q(O)(I*1),I;C-58(I),N;Q	R8B,N;B	48a,T;k	T,G;L	N,$246;AR	a9;B	·_consts+1248(SB),N;S	N,I;Q(O)(I*1),I;M	I,I;V	a7;a9:B	64a,J;A	F,(O)(J*1);B	72a,F;B	G,(O)(F*1)
B	m+0(FP),E
B	O,G;B	F,O
A	l4+24(FP),N
W	J,J;A	40a,F;U	ab;aa:
B	m+0(FP),E
B	80a,G;A	40a,F;B	72a,O
A	l4+24(FP),N
A$7,J;ab:M	J,J;c	ac;W	G,G;U	ad;ac:B(G)(O*1),J;A	N,I;A	J,(G)(I*1);A$1,G;ad:A	F,80(E);A	G,E
A E,r0+32(FP)
d

TEXT ·Fn24888(SB),$80-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),I;A	80(E),N;C-16(N),T;A	T,80(E);A	J,T;A(T)(I*1),K;S$16,K;k	K,I;D(I),I;B	64(E),K;j	K,I;AE	a7;B	56(E),K;AA$4,I;B(K)(I*1),P;B	8(K)(I*1),F;B	Ty7(SB),J;j	P,J;V	a6
B	E,m+0(FP)
A	O,l2+16(FP)
A	N,56a;B	T,64a;B(F),I;A	G,J;A	O,G;s$-32;R	I;s$32
B	m+0(FP),I
L	40(I),$0;V	a3;M	E,E;c	a0;B	I,F;U	a5;a0:B	32(I),F;B	64a,N;A(N)(F*1),N;S$34,N;Q(N)(F*1),N;AQ$0,N;AR	a1;B	I,F;W	E,E;U	a5;a1:
A	l2+16(FP),J
C	4(J),N;A(N)(F*1),N;A	N,T;Q(T)(F*1),F;M	F,F;V	a2;B	I,E;W	G,G;A	G,O;A	G,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn24513(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;W	E,E;U	a5;a2:A	56a,G;C-4(G),F;C-8(G),O;B	I,E;A	N,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn25388(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;V	a5;A	E,60a;B	32(F),N;A	56a,T;C-4(T),K;A(K)(N*1),G;S$-8,T;A(T)(N*1),O;B	F,E
A	l2+16(FP),J
A$16188,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn24513(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+24(FP)
d
a4:A	60a,E;a5:A	56a,G;A	G,80(F)
A E,r0+24(FP)
d
a6:B	P,E;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);AP	E,E

TEXT ·Fn24930(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	ab;a0:B	32(E),I;C-32(N),O;A	O,80(E);k	·_consts+1216(SB),I;D(I),I;B	64(E),O;j	O,I;AE	aa;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty7(SB),I;j	N,I;V	a9
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(F),I;A$1,J;A$12,G;s$-32;R	I;s$32
B	m+0(FP),I
L	40(I),$0;V	a4;M	E,E;V	a1;A$27,G;U	a6;a1:
A	l0+8(FP),J
A$8398684,G;A	E,O;B	I,E;A$16351,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn24522(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;M	E,E;c	a2;B	F,I;A$27,G;U	a6;a2:B	32(F),I;k	·_consts+1216(SB),I;D(I),I;B	64(F),O;j	O,I;AE	a8;B	56(F),O;AA$4,I;B(I)(O*1),E;B	8(I)(O*1),I;B	Ty7(SB),J;j	E,J;V	a7;B(I),O;B	F,E;A$1,J;A$128,G;B	I,F;s$-32;R	O;s$32
B	m+0(FP),I
L	40(I),$0;V	a4;M	E,E;V	a3;A$27,G;U	a6;a3:
A	l1+12(FP),J
A$8746280,G;A	E,O;B	I,E;A$16352,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn25190(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a5;a4:W	E,E
A E,r0+16(FP)
d
a5:M	E,E;A$0,G;A$27,J;AC	J,G;B	F,I;a6:S$32,80(I);A	G,E
A E,r0+16(FP)
d
a7:B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:AP	E,E;U	ab

TEXT ·Fn25261(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;C-32(O),I;A	I,80(E);C	72(G),N;Q(N)(F*1),N;C	68(G),T;Q(T)(F*1),T;t$4,N;M$3,T;c	a0
B	E,m+0(FP)
A	O,48a;A	N,52a;C	4(G),T;A(T)(F*1),T;S$4,T;A(T)(F*1),T;C-16(O),K;A	K,K;A$9844351,(F)(K*1);C-20(O),K;A$9844351,(F)(K*1);C-24(O),K;A$9844351,(F)(K*1);C-28(O),K;A	T,(F)(K*1);A	I,T;M	N,N;A$8455570,N;A$8392374,K;AC	K,N;A	N,(F)(T*1);A$8605749,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn24486(SB)
B	m+0(FP),F
L	40(F),$0;V	a1;B	F,E;A	48a,O;A	52a,N;a0:A	O,80(E);M	N,N;A$6,E;A$5,G;AC	G,E
A E,r0+16(FP)
d
a1:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn25276(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-256(F),I;B	32(E),O;A	I,80(E);M	G,G;c	a4;k	·_consts+1256(SB),O;A(O),O;M	O,O;c	a4
B	E,m+0(FP)
A	G,l1+12(FP)
A	F,48a;A	I,56a;A	O,52a;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;C-255(E),G
B	m+0(FP),F
B	32(F),I;L	G,$-254;AM	a0;B	F,E;A	48a,F;U	a4;a0:M	E,E;c	a1;A	E,60a;B	I,64a;A	56a,J
A	l1+12(FP),G
A	E,O;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	60a,E
B	m+0(FP),F
B	64a,I;a1:
A	l1+12(FP),O
C(E)(O*1),O;C-1(O),O;A	O,O;Q(I)(O*1),O;L	O,$10;c	a2;A	48a,O;C(E)(O*1),N;C-256(N),N;A	N,N;w$10,(I)(N*1);n	E;U	a3;a2:A	48a,O;a3:C(E)(O*1),O;C-256(O),O;A	O,O;w$0,(I)(O*1);B	F,E;A	56a,J;A	52a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37943(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a5;B	F,E;A	48a,F;a4:A	F,80(E)
d
a5:
d

TEXT ·Fn254(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;A	I,60a;C-16(I),N;A	N,80(E);C	28(J),T;A(T)(F*1),T;C	24(J),K;Q(K)(F*1),K;B	·_consts(SB),P;A(P)(F*1),P;C-12(I),X;A	P,(F)(X*1);A	N,P;C-4(I),X;A	X,(F)(P*1);C	16(J),F;L	K,$8;A$0,G;Ac	F,G;A	T,J;A$9242667,O;A	N,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a2;B	32(F),I;A	60a,O;C-4(O),N;A(I)(N*1),N;A(N)(I*1),J;C-24(J),N;A	N,T;Q(T)(I*1),T;M	T,T;V	a0;C	16(J),G;A(G)(I*1),J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn195(SB)
B	m+0(FP),G
L	40(G),$0;V	a1;B	G,F;U	a2;a0:B	F,E;A	N,J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn252(SB)
B	m+0(FP),F
L	40(F),$0;c	a2;a1:
d
a2:A	60a,E;A	E,80(F)
d

TEXT ·Fn25434(SB),$48-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;Ak	a0;B	32(E),I;C-32(T),N;A	N,80(E);C	24(J),N;A(N)(I*1),N;M	N,N;c	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
C	28(J),N;k	I,N;D(N),N;B	N,32a;W	F,F;A$1,T;U	a5;a0:R Hp7(SB);a1:AP	E,E;U	a1;a2:W	G,G;a3:S$32,80(E);A	G,E
A E,r0+24(FP)
d
a4:S$4,F;C	1(P),T;A	K,G;a5:C	4(J),K;A(K)(I*1),K;S	F,K;A	K,K;A(I)(K*1),K;M	K,K;c	a6;C	8(J),K;A(K)(I*1),K;S	F,K;A	K,K;B	64(E),P;D	G,X;A(I)(K*1),I;j	P,X;AE	aa;B	56(E),K;AA$4,X;B(K)(X*1),P;B	8(K)(X*1),K;B	Ty7(SB),X;j	P,X;V	a9;A	F,28a;A	T,24a;B(K),N;A	I,J;A	O,G;B	K,F;R	N
B	m+0(FP),I
L	40(I),$0;V	a8;M	E,E;V	a7;B	32(I),O;B	I,E
A	l1+12(FP),G
A	28a,F
A	l0+8(FP),J
B	32a,N;A	24a,T;B	O,I
A	l2+16(FP),O
a6:A	G,K;B	N,G;A	T,P;r	G,T;M	T,T;c	a4;U	a2;a7:A	E,G;B	I,E;U	a3;a8:W	E,E
A E,r0+24(FP)
d
a9:B	P,E;B	X,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);AP	E,E

TEXT ·Fn25505(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	60(J),I;AI(I)(F*1),O;D(O),O;C	4(G),N;k	F,N;D(N),N;C	8(G),T;k	F,T;D(T),T;Ag	T,N;AI(N)(O*1),T;AI-2147483648(T),T;k	N,O;B$-4294967296,N;j	T,N;AR	a0;A	O,(F)(I*1);W	O,O;U	a1;a0:A$-1,O;a1:M	O,O;c	a2;A$-524,E;U	a8;a2:A(I)(F*1),I;M	I,I;Ad	a7;C	48(J),I;A(I)(F*1),I;M	I,I;V	a3;W	I,I;U	a4;a3:C	92(J),I;Q(I)(F*1),I;r$2,I;t$1,I;a4:M	I,I;c	a7
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,I;A(F)(I*1),F;A	F,44a;A$4,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn25471(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),F
A	l0+8(FP),G
C	92(G),I;Q(I)(F*1),F;M$12,F;V	a7;A	44a,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn25483(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a6;a5:W	E,E
A E,r0+16(FP)
d
a6:L	E,$-900;Ak	a8;a7:W	E,E;a8:
A E,r0+16(FP)
d

TEXT ·Fn25658(SB),$0-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),E;A	G,F;A(E)(F*1),F;C	16(J),I;A	F,(E)(I*1);C	4(G),F;A(F)(E*1),F;C	20(J),I;A	F,(E)(I*1);C	8(G),F;A(E)(F*1),F;C	24(J),I;A	F,(E)(I*1);C	12(G),F;A(E)(F*1),F;C	28(J),I;A	F,(E)(I*1);C	16(G),F;A	F,F;A(E)(F*1),F;C	32(J),I;A	F,(E)(I*1);C	20(G),F;A(E)(F*1),F;C	36(J),I;A	F,(E)(I*1);C	24(G),F;A(E)(F*1),F;C	40(J),I;A	F,(E)(I*1);S$28,G;A(E)(G*1),G;C	12(J),F;A$1797285236,(E)(F*1);C	8(J),F;A$2036477234,(E)(F*1);C	4(J),F;A$857760878,(E)(F*1);A	J,F;A$1634760805,(E)(F*1);C	44(J),F;A	G,(E)(F*1)
d

TEXT ·Fn25666(SB),$88-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),X;A	96(E),Z;A	X,Y;z	Z,X;L	X,$65536;AK	a0;R Hp7(SB);U	aa;a0:B	32(E),X;C-32(Y),Z;A	Z,80(E);C	4(J),Z;k	Z,X;D(X),X;B	64(E),Z;j	Z,X;AE	a9;B	56(E),Z;AA$4,X;B(X)(Z*1),Y;B	8(X)(Z*1),F;B	Ty7(SB),X;j	Y,X;V	a8
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	N,l4+24(FP)
A	T,l5+28(FP)
A	K,l6+32(FP)
A	P,l7+36(FP)
B(F),I;A	J,G;A$140,J;s$-40;R	I;s$40
B	m+0(FP),I
L	40(I),$0;V	a2;M	E,E;V	a1;A$-6,E;U	a5;a1:A	E,76a;B	32(I),F;A	E,T
A	l6+32(FP),N
A	N,(F)(T*1)
A	l1+12(FP),T
S$44,T;A(F)(T*1),G;C	4(E),T;A	G,(F)(T*1);C	8(E),J;B	I,E
A	l2+16(FP),O
A	l4+24(FP),I
B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn25614(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a2;B	32(F),I;M	E,E;c	a4
A	l0+8(FP),G
C	12(G),O;k	O,I;D(I),I;B	64(F),O;j	O,I;AE	a7;B	56(F),O;AA$4,I;B(I)(O*1),E;B	8(I)(O*1),I;B	Ty1(SB),J;j	E,J;V	a6;B(I),O;B	F,E;A	76a,J;B	I,F;s$-40;R	O;s$40
B	m+0(FP),I
L	40(I),$0;c	a3;a2:W	E,E
A E,r0+40(FP)
d
a3:A$-1,E;U	a5;a4:
A	l3+20(FP),G
A	G,G;A$1,(I)(G*1)
A	l7+36(FP),G
A	G,G;A	76a,J;A	J,(I)(G*1)
A	l5+28(FP),G
A	G,G;A$1,(I)(G*1);B	F,I;W	E,E;a5:S$32,80(I)
A E,r0+40(FP)
d
a6:B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:B	Y,E;B	X,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:AP	E,E;U	aa

TEXT ·Fn25692(SB),$64-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	96(E),I;A	F,O;z	I,F;L	F,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
B	32(E),F;C-32(O),I;A	I,80(E);A	G,I;A(I)(F*1),O;M	O,O;c	a2
A	J,l0+8(FP)
A	G,l1+12(FP)
B	I,48a;S$192,G;A	G,44a;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn17305(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G;A	44a,F;A$0,(G)(F*1)
A	l1+12(FP),F
S$196,F;A	F,44a;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn17305(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),I;A	44a,O;A$0,(I)(O*1)
A	l1+12(FP),G
C	456(G),O;A(O)(I*1),J;M	J,J;c	a1
A	l0+8(FP),N
C	12(N),T;k	T,I;D(I),I;B	64(E),T;j	T,I;AE	a7;B	56(E),T;AA$4,I;B(T)(I*1),K;B	8(T)(I*1),F;B	Ty1(SB),I;j	K,I;V	a6;A	O,44a;B(F),I;A	N,G;s$-16;R	I;s$16
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),I;A	44a,F;A$0,(I)(F*1)
A	l1+12(FP),G
a1:B	48a,O;A$0,(I)(O*1)
A	l0+8(FP),J
B	I,F;a2:C	24(G),I;A(I)(F*1),F;M	F,F;c	a5;S$24,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn25691(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:
d
a4:B	F,E;a5:S$32,80(E)
d
a6:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn25714(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
A	T,60a;C-16(T),I;B	32(E),N;A	I,80(E);M	J,J;V	a1;M	O,O;c	a5;A	I,F;A	O,(N)(F*1);B	·_consts+968(SB),F;A(F)(N*1),J;A$9740375,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37939(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;B	F,E
A	l1+12(FP),G
A	60a,T;U	a5;a1:C	376(J),I;Q(N)(I*1),K;AQ$0,K;AM	a4;C	368(J),K;C	12(J),P;k	N,P;D(P),P;B	64(E),X;A(K)(N*1),N;j	X,P;AE	a7;B	56(E),K;AA$4,P;B(K)(P*1),X;B	8(K)(P*1),F;B	Ty1(SB),K;j	X,K;V	a6
A	J,l0+8(FP)
A	O,l2+16(FP)
A	I,56a;B(F),I;A	J,G;A	N,J;s$-32;R	I;s$32
B	m+0(FP),I
L	40(I),$0;c	a3;a2:W	E,E
A E,r0+24(FP)
d
a3:B	32(I),N;B	I,E
A	l1+12(FP),G
A	l0+8(FP),J
A	56a,I
A	l2+16(FP),O
A	60a,T;a4:A$0,(N)(I*1);C	372(J),F;A	G,(N)(F*1);C	368(J),F;A	O,(N)(F*1);a5:A	T,80(E);A	G,E
A E,r0+24(FP)
d
a6:B	X,E;B	K,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn25821(SB),$88-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
AD	AL,(E);M	J,J;c	a5;M	G,G;c	a5;B	32(E),F;M	O,O;c	a0;A	G,X;A(F)(X*1),X;A	O,Z;A	X,(F)(Z*1);a0:M	I,I;c	a1;C	4(G),X;A(F)(X*1),X;A	I,Z;A	X,(F)(Z*1);a1:M	N,N;c	a2;C	24(G),X;Q(F)(X*1),X;A	N,Z;A	X,(F)(Z*1);a2:M	T,T;c	a3;C	25(G),X;Q(F)(X*1),X;A	T,Z;A	X,(F)(Z*1);a3:C	28(G),X;Q(X)(F*1),T;M	K,K;c	a4;A	K,X;A	T,(F)(X*1);a4:
B	E,m+0(FP)
A	G,X;A(F)(X*1),X;C	4(G),Z;A(F)(Z*1),O;C	24(G),Z;Q(F)(Z*1),I;C	25(G),Z;Q(F)(Z*1),N;C	26(G),Z;Q(Z)(F*1),K;C	27(G),Z;Q(Z)(F*1),P;A	X,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn25797(SB)
B	m+0(FP),F
L	40(F),$0;V	a6;a5:
d
a6:
d

TEXT ·Fn2586(SB),$48-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	·_consts+288(SB),F;S	J,F;k	32(E),F;Q(F),J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2645(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),F;B	·_consts+288(SB),I
A	l0+8(FP),O
S	O,I;A(F)(I*1),I;M	I,I;V	a0;C	12(O),I;A(I)(F*1),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2646(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),F
A	l0+8(FP),O
a0:B	·_consts+272(SB),I;S	O,I;A(I)(F*1),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2647(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),F;B	·_consts+288(SB),I
A	l0+8(FP),O
S	O,I;A(F)(I*1),I;M	I,I;V	a1;W	G,G;U	a3;a1:
d
a2:B	32(E),I;C	4(F),G
A	l0+8(FP),O
B	I,F;a3:A	G,32a;C(G)(O*1),I;C	16(I),I;A	I,I;Q(F)(I*1),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2645(SB)
A	l0+8(FP),F
A	32a,I;C(I)(F*1),O
B	m+0(FP),E
L	40(E),$0;V	a4;A	O,36a;B	32(E),O;C(I)(F*1),F;C	1040(F),F;A	F,F;Q(F)(O*1),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2645(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),F
A	l0+8(FP),I
A	32a,O;C(O)(I*1),I;C	2064(I),I;A	I,I;Q(I)(F*1),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2645(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),F;B	·_consts+296(SB),I;A	36a,O;S	O,I;Q(I)(F*1),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn2645(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;A	32a,F;L	F,$1020;V	a2;U	a1;a4:
d

TEXT ·Fn26001(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	80(E),I;A	I,48a;C-16(I),N;A	N,80(E);A	J,T;A(T)(F*1),T;C	4(T),K;A(K)(F*1),K;C	4(J),P;A(P)(F*1),X;z	X,K;L	O,K;AZ	a1;M	O,O;c	a0
A	O,l2+16(FP)
B	F,56a;A	P,52a;A	T,I;A(I)(F*1),F;S	X,F;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB)
B	m+0(FP),E
B	56a,F;A	48a,I
A	l2+16(FP),O
A	52a,P;a0:S	O,(F)(P*1);A$1,G;U	a2;a1:C	12(J),T;A(T)(F*1),T;C	16(J),K;A(K)(F*1),K;S$-12,I;A	O,(F)(I*1);A	N,I;A	K,(F)(I*1);A	T,J;A$9334741,G;A	N,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn25952(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;B	F,E;A	48a,I;W	G,G;a2:A	I,80(E);A	G,E
A E,r0+24(FP)
d
a3:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn26101(SB),$40-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M	J,J;c	a7;B	32(E),T;C	4(J),K;A(K)(T*1),K;M	K,K;V	a0;A$1,E;U	a6;a0:C	24(J),P;A(P)(T*1),P;M	P,P;V	a1;A$1,E;U	a6;a1:C	8(K),X;Q(T)(X*1),X;AQ$1,X;AR	a2;A$4,E;U	a6;a2:M	G,G;c	a3;C	16(J),X;A(X)(T*1),X;A	G,Z;A(Z)(T*1),Z;r$18,X;r$11,Z;W	Z,X;AQ$0,X;AR	a5;a3:S$52,K;k	K,T;D(T),T;B	64(E),K;j	K,T;AE	a9;B	56(E),K;AA$4,T;B(K)(T*1),X;B	8(K)(T*1),F;B	Ty10(SB),T;j	X,T;V	a8
B	E,m+0(FP)
A	J,l0+8(FP)
B(F),T;A	P,J;A$1,I;A	O,N;W	O,O;R	T
B	m+0(FP),T
L	40(T),$0;V	a4;B	32(T),T
A	l0+8(FP),J
U	a6;a4:W	E,E
A E,r0+24(FP)
d
a5:A	P,G;A$9479923,(T)(G*1);A$8,E;a6:C	8(J),G;A	E,(T)(G*1)
A E,r0+24(FP)
d
a7:A$8,E
A E,r0+24(FP)
d
a8:B	X,E;B	T,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);AP	E,E

TEXT ·Fn2626(SB),$64-32
H
B m+0(FP),E
y l0+8(FP),X0
y l1+16(FP),X1
Ah	X2,X2;AH	X0,X2;AE	a0;B	X0,G;BTCQ$63,G;B	G,X0;a0:y	·gcf64_3ff0000000000000(SB),X2;AH	X0,X2;AZ	a3;y	·gcf64_4000000000000000(SB),X2;AH	X0,X2;AZ	a1;Ah	X0,X0;U	a2;a1:BC	X0,X2;AV	X2,X0;y	·gcf64_4008000000000000(SB),X1;B E,(g);y X0,8a;y X1,16a;R ·gcasmFwdFn37887(SB);y 24a,X0;y	·gcf64_4018000000000000(SB),X2;BN	X2,X0;a2:
y X0,r0+24(FP)
d
a3:AV	X0,X1;AS	X0,X1;y	·gcf64_3fe0000000000000(SB),X2;AS	X1,X2;AS	X2,X0;BC	X1,X0;y	·gcf64_3fe5555555555555(SB),X1;AT	X1,X0
y X0,r0+24(FP)
d

TEXT ·Fn26278(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),E;W	F,F;U	a1;a0:C(J)(G*2),J;S$64,O;S$2,F;a1:L	N,F;AE	a4;W	T,T;U	a3;a2:C(T)(J*1),K;C(T)(J*1),P;C	1(P),P;A	P,P;Q(P)(E*1),P;A	K,K;Q(K)(E*1),K;C(G)(J*1),X;C(T)(X*1),Z;A	Z,Z;Q(Z)(E*1),Z;C(T)(X*1),X;C	1(X),X;A	X,X;Q(X)(E*1),X;S	P,K;S	Z,K;S	X,K;S	K,K;C(T)(O*1),P;A	P,P;u	K,(E)(P*1);S$2,T;a3:L	I,T;AZ	a2;U	a0;a4:
d

TEXT ·Fn2636(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	32(J),I;A(I)(F*1),I;C	16(I),N;A(N)(F*1),T;M	T,T;AK	a0;W	P,P;U	a6;a0:C	8(I),K;A(K)(F*1),K;L	K,T;AU	a1;W	P,P;U	a6;a1:C	4(I),P;A(P)(F*1),P;z	T,P;L	O,P;Ad	a2;M	P,P;AU	a3;W	P,P;U	a6;a2:A	O,P;a3:C(P)(T*1),X;A	K,Z;z	T,K;L	Z,X;Au	K,P;M	P,P;AK	a4;W	P,P;U	a6;a4:c	a5;B	F,56a;A	N,52a;A	P,48a;A	I,I;A(I)(F*1),F;S	T,F;A	G,J;A	F,G;A	P,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);B	56a,F;A	52a,N;A	48a,P;a5:S	P,(F)(N*1);a6:A	P,E
A E,r0+24(FP)
d

TEXT ·Fn26559(SB),$0-32
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
B	32(E),E;C(N)(O*1),F;C-1(F),F;A	F,F;Q(E)(F*1),F;W	N,N;U	a1;a0:S	G,J;n	N;a1:L	I,N;c	a4;W	K,K;U	a3;a2:C(K)(O*1),P;B	·_consts+1264(SB),X;S	X,P;Q(P)(E*1),P;C(T)(N*1),X;A	X,X;Q(E)(X*1),X;A	P,Z;Aj	P;Q	R11B,P;q	F,P;q	X,Z;C(P)(Z*1),P;C	128(P),P;r$8,P;C(K)(J*1),X;A	X,X;w	R11B,(E)(X*1);n	K;a3:L	O,K;V	a2;U	a0;a4:
d

TEXT ·Fn26759(SB),$80-32
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
B	32(E),F;W	K,K;W	P,P;U	a1;a0:C(N)(K*1),X;A	X,X;Q(X)(F*1),X;S	X,P;n	K;a1:L	O,K;V	a0;A	I,N;U	a3;a2:A	T,K;Q(K)(F*1),K;S	K,P;n	T;v	I;a3:M	I,I;V	a2
B	E,m+0(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
C(N)(O*1),F;A	F,I;r$1,F;S	P,F;M	I,I;V	a4
A	J,l0+8(FP)
A	N,68a;A	I,64a;A	F,48a;R ·gcasmH289(SB);A	64a,E;M	E,E
A	l1+12(FP),G
A	48a,F
A	l0+8(FP),J
A	E,I
A	l2+16(FP),O
A	68a,N
B	m+0(FP),E
a4:c	a8;B	E,T;A	F,E;W	F,F;DIVL	I;A	E,60a;U	a6;a5:S	G,J;v	N;a6:M	N,N;c	a7;M	O,O;c	a5;A	J,56a;A	N,52a;A	E,G;B	T,E;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);A	60a,E
A	l1+12(FP),G
A	56a,J
A	l2+16(FP),O
A	52a,N
B	m+0(FP),T
U	a5;a7:
d
a8:R	Tdiv(SB);AP	E,E

TEXT ·Fn26809(SB),$88-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),E;B	E,72a;W	F,F;U	a1;a0:AB	AL,X;A	12a,Y;z	X,Y;A	16a,T;S	X,T;A	8a,X;n	X;L	Y,$127;BA	Z,Y;L	Y,$-128;BF	P,Y;W$128,Y;A	X,E;B	40a,X;w	R15B,(K)(X*1);L	T,$127;BA	Z,T;L	T,$-128;BF	P,T;W$128,T;B	48a,X;w	R9B,(K)(X*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),O
A	l4+24(FP),N
A	E,F;B	K,E;a1:L	F,$4;c	a3;A	F,8a;A	I,T;Q(T)(E*1),T;A	O,K;Q(K)(E*1),K;C(G)(G*1),P;A	J,X;z	P,J;S	F,J;A	X,P;z	G,X;S	F,X;A	X,X;B	X,64a;Q(X)(E*1),Z;A	Z,36a;C(F)(P*1),Y;S	G,P;S	F,P;A	N,N;Q(N)(E*1),N;A	Y,Y;B	Y,56a;Q(Y)(E*1),G;A	G,32a;z	G,Z;A	Z,24a;An$31,Z;W$128,G;A	J,J;B	J,48a;Q(J)(E*1),O;A	O,28a;A	36a,I;z	I,O;A	O,4a;An$31,O;A	28a,J;W$128,J;A	P,P;B	P,40a;Q(P)(E*1),P;A	P,36a;A	32a,F;z	F,P;A	P,F;An$31,P;A	28a,X;A	36a,E;z	E,X;A	X,20a;An$31,X;W$128,E;A	4a,Y;W	O,Y;z	O,Y;W	P,F;z	P,F;W$128,I;A	24a,O;W	Z,O;z	Z,O;A	20a,P;W	X,P;z	X,P;r$1,P;C(P)(O*2),O;AB	CL,G;AB	BL,J;A	J,16a;AB	AL,E;A	E,12a;z	E,J;AB	SIB,I;A	G,X;z	I,G;C(G)(G*2),G;L	J,$127;A$127,Z;BA	Z,J;L	J,$-128;A$-128,P;BF	P,J;L	N,Y;BD	AL;Q	AL,E;L	N,F;BD	R8B;Q	R8B,N;L	T,Y;BD	R15B;Q	R15B,Y;L	T,F;BD	DL;Q	DL,F;t	F,Y;L	K,O;BD	DL;Q	DL,F;t	F,Y;Aj	Y;M	E,N;A$0,F;AC	F,J;S	J,G;L	G,$-128;BF	P,G;L	G,$127;BA	Z,G;t	G,Y;L	Y,$123;A$123,G;A	Y,J;BA	G,Y;C	4(Y),O;AB	DIB,O;An$3,O;z	O,X;L	X,$127;BA	Z,X;L	X,$-128;BF	P,X;W$128,X;B	56a,T;B	72a,K;w	R12B,(K)(T*1);L	J,$124;A$124,T;BA	T,J;S$3,J;AB	BL,J;An$3,J;S	I,J;L	J,$127;BA	Z,J;L	J,$-128;BF	P,J;W$128,J;B	64a,I;w	BL,(K)(I*1);M	E,N;c	a2;C	1(O),E;r$1,E;U	a0;a2:W	E,E;U	a0;a3:
d

TEXT ·Fn26950(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	G,G;A(G)(F*1),G;M	G,G;c	a5;B	·_consts+1272(SB),I;S	I,J;A(J)(F*1),J;M	J,J;c	a4;S$16,J;A(F)(J*1),J;B	·_consts+1280(SB),I;S(F)(J*1),I;A	I,J;A(J)(F*1),J;C	76(J),I;C	100(J),O;A(O)(F*1),O;S$96,J;A(J)(F*1),J;A	O,N;Aa	J,O;Q(F)(I*1),I;M	O,O;V	a0;A$262,J;U	a3;a0:L	J,$1;V	a1;M	N,N;c	a2;a1:L	N,$1;A$0,E;A$258,O;Ac	O,E;L	J,$1;A$0,J;Ac	E,J;U	a3;a2:A$261,J;a3:A	G,G;A	J,O;Aa$2048,J;M	I,I;AC	J,O;A	O,(F)(G*1);W	E,E
A E,r0+16(FP)
d
a4:A$1,E
A E,r0+16(FP)
d
a5:A$8,E
A E,r0+16(FP)
d

TEXT ·Fn26975(SB),$56-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
C(I)(I*1),F;B	32(E),T;L	G,F;AU	a0;C(N)(N*1),F;L	O,F;AU	a0;A	G,F;AJ$4,G;L	I,G;Ad	a1;a0:A$-1,E;A$-1,G;U	a3;a1:A	O,G;AJ$4,O;L	N,O;Ad	a2;A$-1,E;A$-1,G;U	a3;a2:
A	J,l0+8(FP)
A	F,36a;A	G,32a
A	I,l3+20(FP)
A	N,l4+24(FP)
B	T,40a;A	N,E;A$2,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	32a,G;AJ$14,G;S	G,E
A	l4+24(FP),J
A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	E,28a
A	l0+8(FP),G
S$12,G;C	8(E),F;An$4,F;B	40a,I;A	F,(I)(G*1)
A	l3+20(FP),E
A$2,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	36a,G;AJ$14,G;S	G,E
A	l3+20(FP),J
A E,(g);A J,4a;R Hp161(SB);D 8a,E
A	l0+8(FP),G
C	8(G),F;C	8(E),I;An$4,I;B	40a,O;A	I,(O)(F*1);A	G,J;B	O,T;A	E,G;A	28a,E;a3:C	4(J),F;A	E,(T)(F*1);A	J,E;A	G,(T)(E*1)
d

TEXT ·Fn26989(SB),$0-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),E;A	J,G;AI(G)(E*1),F;Af(F),F;A	F,I;An$31,F;r$29,F;S	I,F;t$-8,F;A	I,O;z	F,I;M	I,I;c	a0;z	I,O;u	O,(E)(G*1);C-5(I),F;f	F,F;L	F,$65526;AZ	a0;M	I,I;A$-8,F;A$8,I;BB	I,F;S	O,F;u	F,(E)(G*1);a0:C	2(J),G;AI(G)(E*1),F;Af(F),F;A	F,J;An$31,F;r$29,F;S	J,F;t$-8,F;A	J,I;z	F,J;M	J,J;c	a1;z	J,I;u	I,(E)(G*1);C-5(J),F;f	F,F;L	F,$65526;AZ	a1;M	J,J;A$-8,F;A$8,J;BB	J,F;S	I,F;u	F,(E)(G*1);a1:
d

TEXT ·Fn27169(SB),$120-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);C	21018(J),F;A	F,68a;C	8(G),J;A	J,108a;A	F,G;A$8,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn27039(SB);D 24a,E
B	m+0(FP),F
B	32(F),I
A	l1+12(FP),N
S$32,N;Q(N)(I*1),T;M	T,T;c	a0;B	·_consts+1288(SB),T
A	l0+8(FP),K
S	K,T;f(I)(T*1),T;A	T,P;r$4,T;S$5,T;A	68a,X;W	G,G;U	af;a0:A	E,84a;A	N,104a;AB	AL,T;C(T)(T*4),K;C(T)(K*2),K;C	11(K),K;An$5,K;M	K,K;V	a1;W	G,G;U	a3;a1:A	T,64a;A	K,76a;A	T,I;AJ$5,T;C(T)(I*2),I;A	I,100a
A	l0+8(FP),N
C(I)(N*1),G;C	20968(G),G;A	G,60a;B	F,E;A	108a,J;A$16,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn27039(SB);D 24a,E
B	m+0(FP),F
B	32(F),I;A	104a,N;Q(N)(I*1),T;A	100a,K
A	l0+8(FP),P
S	P,K;M	T,T;c	a2;B	·_consts+1296(SB),T;S	K,T;f(I)(T*1),T;A	T,X;r$4,T;S$5,T;A	60a,G;W	J,J;U	ab;a2:AJ$4,E;A	64a,T;A	76a,K;A	E,G;A	84a,E;a3:A	K,P;Aj	K;C(K)(K*2),K;S	K,T;L	T,$-1;c	a4;A	G,72a;Aw$102,T,I
A	l0+8(FP),N
S	N,I;A	I,100a;A	P,N;AJ$5,P;C(P)(N*2),N;A	N,96a;C(I)(N*1),G;C	21036(G),G;A	G,92a;B	F,E;A	108a,J;A$16,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn27039(SB);D 24a,E
B	m+0(FP),F
B	32(F),F;A	104a,I;Q(I)(F*1),I;A	96a,N;A	100a,T;S	T,N;M	I,I;c	a5;B	·_consts+1304(SB),J;C(N)(J*1),J;C	102(J),J;A	J,J;f(J)(F*1),J;A	J,I;r$4,J;S$5,J;A	92a,G;W	O,O;U	a7;a4:
A	l2+16(FP),F
A	F,F;w	AL,(I)(F*1);Q	CL,E
A E,r0+24(FP)
d
a5:A	72a,J;C(J)(E*1),G;A	84a,E;B	F,I;U	a4;a6:n	O;C	2(Z),G;a7:A	G,T;AB	AL,K;f(T)(F*1),P;L	O,K;AK	a8;C-32768(P),K;Aj	K;D	J,X;A	G,Z;B	X,G;An	G,K;S	P,K;U	a9;a8:D	J,X;A	G,K;B	X,G;A	P,Z;r	G,P;z	P,Z;A	Z,G;A	K,Z;A	G,K;a9:u	K,(F)(T*1);L	O,$14;V	a6;B	·_consts+1304(SB),G;C(G)(N*1),G;C	102(G),G;A	G,G;f(G)(F*1),J;L	I,$32;Am	SIB;Q	SIB,I;S	I,J;u	J,(F)(G*1);U	a5;aa:n	J;A	88a,G;S$2,G;ab:A	G,88a;A	G,Z;AB	AL,Y;f(Z)(I*1),O;L	J,Y;AK	ac;C-32768(O),Y;Aj	Y;D	T,N;B	N,G;An	G,Y;C(O)(Y*1),N;A	N,Y;A	104a,N;U	ad;ac:D	T,Y;B	Y,G;A	O,Y;r	G,O;z	O,Y;ad:u	Y,(I)(Z*1);L	J,$14;V	aa;B	·_consts+1296(SB),T;S	K,T;f(I)(T*1),K;L	X,$32;Am	R12B;Q	R12B,X;S	X,K;u	K,(I)(T*1);U	a2;ae:C	1(Y),G;S$2,X;af:A	X,Z;AB	AL,Y;f(Z)(I*1),J;L	G,Y;AK	ag;A	G,80a;C-32768(J),Y;Aj	Y;D	T,O;B	O,G;An	G,Y;S	J,Y;A	Y,O;A	80a,Y;U	ah;ag:D	T,O;A	G,Y;B	O,G;A	J,O;r	G,J;z	J,O;ah:u	O,(I)(Z*1);L	Y,$6;V	ae;B	·_consts+1288(SB),T;S	K,T;f(I)(T*1),X;L	P,$32;Am	R11B;Q	R11B,P;S	X,P;u	P,(I)(T*1);U	a0

TEXT ·Fn27175(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;k	G,F;n	J;k	G,J;AB(J),J;AB(F),F;M	J,J;Ad	a0;L	F,$5;BJ	SIB;Q	SIB,I;L	J,$5;BD	DIB;Q	DIB,O;M	I,O;V	a1;W	E,E;U	a3;a0:AB	DL,E
A E,r0+16(FP)
d
a1:C(F)(J*4),F;C-13(F),F;U	a0;a2:n	E;a3:L	E,$9;c	a1;B	·_consts+1312(SB),I;S	E,I;Q(I)(G*1),I;Q	DL,O;L	I,O;V	a2;B	·_consts+1320(SB),I;S	E,I;Q(I)(G*1),I;Q	BL,O;L	I,O;V	a2;C	20(E),F;U	a0

TEXT ·Fn27252(SB),$152-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;C-160(I),O;A	O,80(E);A	G,O;A(F)(O*1),O;M	O,O;c	a3
B	E,m+0(FP)
A	J,l0+8(FP)
C-148(I),N;C	72(O),T;A(T)(F*1),T;A	T,64a;C-108(I),K;A	K,132a;A	T,(F)(K*1);C	76(O),P;A(P)(F*1),P;A	P,60a;C-104(I),X;A	X,128a;A	P,(F)(X*1);C	80(O),Z;A(Z)(F*1),Z;C-100(I),Y;A	Y,124a;A	Z,(F)(Y*1);C	48(O),G;A(G)(F*1),G;A	G,116a;C-132(I),E;A	G,(F)(E*1);C	52(O),E;A(E)(F*1),E;C-124(I),J;A	E,(F)(J*1);C	56(O),J;B(J)(F*1),J;C	36(O),K;A	K,120a;A(K)(F*1),K;A	N,N;A	K,(F)(N*1);C	40(O),N;A(N)(F*1),N;C-140(I),T;A	N,(F)(T*1);C-144(I),T;C-136(I),X;C	64(O),P;A(P)(F*1),Y;S	Y,K;D	Y,Y;B	Y,G;r	G,K;A	K,(F)(T*1);C-128(I),T;C-20(I),K;C	68(O),Y;A(Y)(F*1),G;S	G,N;D	G,G;r	G,N;A	N,(F)(X*1);A(P)(F*1),N;A	116a,X;S	N,X;D	N,G;r	G,X;A	X,(F)(T*1);B	J,(F)(K*1);A(Y)(F*1),N;C-120(I),T;C(N)(E*1),K;D	N,G;r	G,K;A	K,(F)(T*1);C	84(O),N;A(N)(F*1),N;C-116(I),T;A	N,(F)(T*1);C	88(O),K;A(K)(F*1),K;C-112(I),X;A	K,(F)(X*1);C	12(O),Y;A(Y)(F*1),Y;C-44(I),E;A	Y,(F)(E*1);C	16(O),Y;B(Y)(F*1),Y;C-40(I),E;B	Y,(F)(E*1);C	28(O),Y;B(Y)(F*1),Y;C-28(I),E;B	Y,(F)(E*1);C	24(O),Y;A(Y)(F*1),Y;C-32(I),E;w	R15B,(F)(E*1);C	9(O),Y;Q(Y)(F*1),Y;AQ$3,Y;AR	a0;W	E,E;U	a1;a0:r$1,Z;A	124a,G;A	Z,(F)(G*1);A	60a,G;r$1,G;A	128a,Z;A	G,(F)(Z*1);A	64a,G;r$1,G;A	132a,Z;A	G,(F)(Z*1);An$1,K;A	K,(F)(X*1);An$1,N;A	N,(F)(T*1);A$8,E;a1:B	F,136a;A	I,112a;A	O,92a;C-8(I),G;A	G,132a;A	E,(F)(G*1);B(P)(F*1),G;C-56(I),T;B	G,(F)(T*1);C	128(O),G;A(G)(F*1),G;S$-4,I;A	G,(F)(I*1);A	120a,G;A(G)(F*1),G;S$31,G;t$-32,G;z	G,N;A	N,E;A$2,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	112a,G;C-64(G),F
A	l0+8(FP),I
S$2824,I;A	92a,O;A	O,O;M	E,E;A$0,N;BB	E,N;B	136a,T;A	N,(T)(F*1);A(I)(T*1),F;S$228,F;A(T)(O*1),I;A(F)(T*1),F;L	I,$7;AZ	a5;C(F)(I*4),I;B	·_consts+1328(SB),N;S	N,I;A(I)(T*1),J;M	J,J;c	a5;A	J,100a;B	·_consts+1336(SB),I;S	I,F;A(F)(T*1),F;S$77,F;Q(F)(T*1),F;A	132a,I;Q(I)(T*1),I;M	F,F;A$3,F;A$1,N;AC	N,F;A	F,96a;AQ$3,I;AM	a2;W	E,E;U	ac;a2:W	E,E;U	a7;a3:A$8,G;a4:A	I,80(E);A	G,E
A E,r0+16(FP)
d
a5:
B	m+0(FP),E
A	G,I;W	G,G;U	a4;a6:n	E;a7:L	E,F;c	aa;A	E,104a;C(J)(E*4),I;C	1268(I),I;A	I,I;C(G)(E*4),N;C-108(N),N;A	N,N;A(I)(T*1),I;A(N)(T*1),N;M	E,E;AW	R10B;Q	R10B,K;A	K,52a;W	O,O;U	a9;a8:C(J)(K*4),P;C	1260(P),P;A	P,P;C(G)(K*4),X;C-116(X),X;A	X,X;S(T)(P*1),I;S(T)(X*1),N;n	O;a9:C(G)(K*4),P;C-140(P),P;A	P,P;A(T)(P*1),P;L	P,O;Ad	a6;C(G)(K*4),P;C-148(P),P;A	P,P;A(T)(P*1),P;M	P,P;c	a8;A	N,72a;A	I,76a;A	O,68a
B	m+0(FP),E
A	I,J;A	N,G;A	P,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	104a,E;A	112a,G;A	96a,F;A	100a,J;A	76a,I;A	68a,O;A	72a,N;B	136a,T;A	52a,K;U	a8;aa:S$1228,J
B	m+0(FP),E
A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn26132(SB);A	112a,G;U	a5;ab:n	E;ac:L	E,F;c	aa;A	E,108a;C(J)(E*4),I;C	1268(I),I;A	I,I;C(G)(E*4),N;C-108(N),N;A	N,N;A(I)(T*1),I;A(N)(T*1),N;M	E,E;AW	R10B;Q	R10B,K;A	K,56a;W	O,O;U	ae;ad:C(J)(K*4),P;C	1260(P),P;A	P,P;C(G)(K*4),X;C-116(X),X;A	X,X;S(T)(P*1),I;S(T)(X*1),N;n	O;ae:C(G)(K*4),P;C-140(P),P;A	P,P;A(T)(P*1),P;L	P,O;Ad	ab;C(G)(K*4),P;C-148(P),P;A	P,P;A(T)(P*1),P;S	P,P;M	P,P;c	ad;A	N,84a;A	I,88a;A	O,80a;C(I)(I*1),J;C(N)(N*1),G
B	m+0(FP),E
A	P,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	108a,E;A	112a,G;A	96a,F;A	100a,J;A	88a,I;A	80a,O;A	84a,N;B	136a,T;A	56a,K;U	ad

TEXT ·Fn27575(SB),$40-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AJ$16,G;B	32(E),F;B	F,24a;A	G,E;A E,(g);A J,4a;R Hp161(SB);D 8a,E;L	E,$-72302;AK	a0;W	F,F;A$7,G;U	a3;a0:L	E,$-3193;AK	a1;A$8,F;A$15,G;U	a3;a1:L	E,$59426;A$31,G;A$23,F;Au	F,G;AK	a2;A$16,F;U	a3;a2:A$24,F;a3:A	F,J;AJ$2,J;S$25355616,J;B	24a,I;U	a5;a4:S$4,J;n	F;a5:L	F,G;AZ	a6;A	J,O;A(I)(O*1),O;L	O,E;Ak	a4;U	a7;a6:A$31,F;a7:A	F,E
A E,r0+16(FP)
d

TEXT ·Fn27578(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),E;C(J)(O*2),F;A	F,F;f(E)(F*1),I;A	I,N;r$4,I;L	O,$3;Ar	R9B;Q	R9B,T;C(T)(I*1),I;C	4(I),I;W	T,T;U	a1;a0:S$2,J;A	Y,G;a1:A	J,K;f(E)(K*1),P;L	G,T;Ad	a2;C-32768(P),X;Aj	X;D	I,Z;A	G,Y;B	Z,G;An	G,X;S	X,P;U	a3;a2:D	I,X;A	G,Z;B	X,G;A	P,Y;r	G,Y;z	Y,P;A	Z,Y;a3:u	P,(E)(K*1);n	T;C-1(O),K;L	K,T;V	a0;f(E)(F*1),G;L	N,$32;Am	BL;Q	BL,J;S	J,G;u	G,(E)(F*1)
d

TEXT ·Fn27588(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),E;W	F,F;U	a1;a0:C(K)(I*2),J;C(P)(I*2),G;n	F;A	T,N;a1:L	O,F;c	a4;A	N,T;An$31,N;Aa	T,N;n	N;A	J,K;A	G,P;U	a3;a2:A	G,X;f(X)(E*1),X;A	J,Z;f(Z)(E*1),Y;C(Y)(Y*2),Y;C(Y)(X*1),X;C	2(X),X;r$2,X;u	X,(E)(Z*1);v	N;S$2,J;S$2,G;a3:M	N,N;V	a2;U	a0;a4:
d

TEXT ·Fn27638(SB),$0-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
B	32(E),E;W	F,F;U	a1;a0:C(O)(O*1),P;C(T)(T*1),X;z	X,P;S	P,J;S	T,G;n	F;a1:L	N,F;c	a4;W	P,P;U	a3;a2:A	J,X;f(X)(E*1),X;A	K,Z;Q(E)(Z*1),Z;C(J)(I*2),Y;A	Y,Y;f(Y)(E*1),Y;C	1(K),N;Q(N)(E*1),N;q	X,Z;q	Y,N;C(Z)(N*1),X;C	64(X),X;r$7,X;C(G)(P*1),Z;A	Z,Z;w	R12B,(E)(Z*1);S$2,J;n	P
A	l4+24(FP),N
a3:L	T,P;V	a2;U	a0;a4:
d

TEXT ·Fn27649(SB),$128-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,100a;C-16512(F),X;A	X,92a;B	32(E),Z;A	X,80(E);C-8320(F),Y;A	Y,84a;B	E,112a;W	E,E;A	E,80a;B	112a,E;U	a1;a0:C(G)(J*1),J;C-64(J),J;z$-128,Y;C	1(X),F;A	92a,X;A	F,80a;A	100a,F;a1:A	80a,X;L	X,$65;c	a4;B	E,104a;W	E,E;A	E,88a;B	104a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	J,T;Q(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(O*2),K;A	K,K;Q(K)(Z*1),K;q	N,T;C(Y)(F*1),N;A	N,N;n	J;A	J,E;Q(E)(Z*1),E;q	K,E;C(T)(E*1),E;C	64(E),E;r$7,E;u	E,(Z)(N*1);C	2(F),E;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,88a
B	m+0(FP),E
a3:A	88a,F;L	F,$128;V	a2;U	a0;a4:C-12416(F),X;A	84a,Y;A	X,G;W	J,J;U	a6;a5:S$64,X;n	J;a6:L	J,$64;c	a9;W	O,O;U	a8;a7:A	Y,F;f(F)(Z*1),F;B	·_consts+1344(SB),N;C(N)(I*2),N;A	N,N;Q(N)(Z*1),N;C	128(Y),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;q	N,F;q	K,T;C(T)(F*1),F;C	64(F),F;r$7,F;C(X)(O*1),N;A	N,N;w	DL,(Z)(N*1);S$2,Y;n	O;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
a8:L	O,$64;V	a7;U	a5;a9:A	92a,X;A	X,J;W	I,I;U	ab;aa:S$64,X;S$64,P;S$64,G;n	I;ab:L	I,$64;c	ae;W	O,O;U	ad;ac:C(O)(P*1),Y;A	Y,Y;Q(Y)(Z*1),Y;C(O)(G*1),F;A	F,F;Q(F)(Z*1),F;C(Y)(F*1),Y;C	1(Y),Y;r$1,Y;C(O)(X*1),F;A	F,F;w	R15B,(Z)(F*1);n	O;A	100a,F;ad:L	O,$64;V	ac;U	aa;ae:A	80(E),P;A	P,96a;C-16(P),F;A	F,80(E);S$-4,P;A$64,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27634(SB)
B	m+0(FP),F
B	32(F),X;A	96a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	100a,X;A	X,80(F);AO	Z,Z;AG$12,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27652(SB),$128-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,100a;C-8320(F),X;A	X,92a;B	32(E),Z;A	X,80(E);C-4224(F),Y;A	Y,84a;B	E,112a;W	E,E;A	E,80a;B	112a,E;U	a1;a0:C(G)(J*1),J;C-64(J),J;z$-128,Y;C	1(X),F;A	92a,X;A	F,80a;A	100a,F;a1:A	80a,X;L	X,$33;c	a4;B	E,104a;W	E,E;A	E,88a;B	104a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	J,T;Q(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(O*2),K;A	K,K;Q(K)(Z*1),K;q	N,T;C(Y)(F*1),N;A	N,N;n	J;A	J,E;Q(E)(Z*1),E;q	K,E;C(T)(E*1),E;C	64(E),E;r$7,E;u	E,(Z)(N*1);C	2(F),E;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,88a
B	m+0(FP),E
a3:A	88a,F;L	F,$128;V	a2;U	a0;a4:C-6272(F),X;A	84a,Y;A	X,G;W	J,J;U	a6;a5:S$64,X;n	J;a6:L	J,$32;c	a9;W	O,O;U	a8;a7:A	Y,F;f(F)(Z*1),F;B	·_consts+1344(SB),N;C(N)(I*2),N;A	N,N;Q(N)(Z*1),N;C	128(Y),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;q	N,F;q	K,T;C(T)(F*1),F;C	64(F),F;r$7,F;C(X)(O*1),N;A	N,N;w	DL,(Z)(N*1);S$2,Y;n	O;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
a8:L	O,$64;V	a7;U	a5;a9:A	92a,X;A	X,J;W	I,I;U	ab;aa:S$64,X;S$64,P;S$64,G;n	I;ab:L	I,$32;c	ae;W	O,O;U	ad;ac:C(O)(P*1),Y;A	Y,Y;Q(Y)(Z*1),Y;C(O)(G*1),F;A	F,F;Q(F)(Z*1),F;C(Y)(F*1),Y;C	1(Y),Y;r$1,Y;C(O)(X*1),F;A	F,F;w	R15B,(Z)(F*1);n	O;A	100a,F;ad:L	O,$64;V	ac;U	aa;ae:A	80(E),P;A	P,96a;C-16(P),F;A	F,80(E);S$-4,P;A$64,G;A	N,O;A	T,I;A	G,N;A$32,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27634(SB)
B	m+0(FP),F
B	32(F),X;A	96a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	100a,X;A	X,80(F);AO	Z,Z;AG$11,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27703(SB),$128-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,100a;C-4224(F),X;A	X,92a;B	32(E),Z;A	X,80(E);C-2176(F),Y;A	Y,84a;B	E,112a;W	E,E;A	E,80a;B	112a,E;U	a1;a0:C(G)(J*1),J;C-64(J),J;z$-128,Y;C	1(X),F;A	92a,X;A	F,80a;A	100a,F;a1:A	80a,X;L	X,$17;c	a4;B	E,104a;W	E,E;A	E,88a;B	104a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	J,T;Q(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(O*2),K;A	K,K;Q(K)(Z*1),K;q	N,T;C(Y)(F*1),N;A	N,N;n	J;A	J,E;Q(E)(Z*1),E;q	K,E;C(T)(E*1),E;C	64(E),E;r$7,E;u	E,(Z)(N*1);C	2(F),E;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,88a
B	m+0(FP),E
a3:A	88a,F;L	F,$128;V	a2;U	a0;a4:C-3200(F),X;A	84a,Y;A	X,G;W	J,J;U	a6;a5:S$64,X;n	J;a6:L	J,$16;c	a9;W	O,O;U	a8;a7:A	Y,F;f(F)(Z*1),F;B	·_consts+1344(SB),N;C(N)(I*2),N;A	N,N;Q(N)(Z*1),N;C	128(Y),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;q	N,F;q	K,T;C(T)(F*1),F;C	64(F),F;r$7,F;C(X)(O*1),N;A	N,N;w	DL,(Z)(N*1);S$2,Y;n	O;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
a8:L	O,$64;V	a7;U	a5;a9:A	92a,X;A	X,J;W	I,I;U	ab;aa:S$64,X;S$64,P;S$64,G;n	I;ab:L	I,$16;c	ae;W	O,O;U	ad;ac:C(O)(P*1),Y;A	Y,Y;Q(Y)(Z*1),Y;C(O)(G*1),F;A	F,F;Q(F)(Z*1),F;C(Y)(F*1),Y;C	1(Y),Y;r$1,Y;C(O)(X*1),F;A	F,F;w	R15B,(Z)(F*1);n	O;A	100a,F;ad:L	O,$64;V	ac;U	aa;ae:A	80(E),P;A	P,96a;C-16(P),F;A	F,80(E);S$-4,P;A$64,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27634(SB)
B	m+0(FP),F
B	32(F),X;A	96a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	100a,X;A	X,80(F);AO	Z,Z;AG$10,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27767(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-12352(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-4160(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$65;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-8256(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$64;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$64;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A$64,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$11,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27768(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-12352(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-4160(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$65;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-8256(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$64;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$64;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A$64,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$11,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27769(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-12352(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-4160(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$65;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-8256(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$64;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$64;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A$64,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$11,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27776(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-6208(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-2112(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$33;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-4160(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$32;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$32;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$10,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27777(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-6208(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-2112(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$33;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-4160(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$32;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$32;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$10,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27778(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-6208(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-2112(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$33;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-4160(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$32;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$32;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$10,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27785(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-3136(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-1088(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-2112(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$16;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$16;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$9,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27786(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-3136(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-1088(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-2112(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$16;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$16;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$9,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27787(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-3136(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-1088(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-2112(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$16;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$16;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$9,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27794(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-3104(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-1056(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$33;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-2080(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$32;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$32;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$32,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$9,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27795(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-3104(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-1056(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$33;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-2080(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$32;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$32;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$32,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$9,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27796(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-3104(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-1056(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$33;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-2080(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$32;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$32;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$32,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$9,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn2780(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	16(J),F;A(F)(G*1),F;A	F,48a;C	24(F),I;A	I,52a;A(I)(G*1),J;S$16,F;A(F)(G*1),G;BM	G;r$30,G;t$1,G;z	G,J;AJ$4,J;S$64,J;B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;A	E,44a;B	32(G),F;C	8(E),I;B$0,(F)(I*1);A	E,I;B$0,(F)(I*1);C	16(E),J;A	J,40a;B	G,E;A	48a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13598(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G;A	44a,J;C	40(J),F;A$0,(G)(F*1);A	52a,F;A(F)(G*1),F;M	F,F;c	a4;A	48a,I;C	19(I),O;Q(O)(G*1),O;AQ$1,O;AM	a0;C	216(I),O;A(O)(G*1),O;M	O,O;V	a1;a0:C	32(I),O;U	a2;a1:B	·_consts+160(SB),N;A(N)(G*1),N;S	O,N;A	N,N;A(N)(G*1),O;a2:A	O,O;A(O)(G*1),O;A	F,N;AJ$4,F;A	I,I;Q(I)(G*1),I;C	48(J),T;S	O,F;L	I,$1;V	af;A	N,I;t$3,N;M	N,N;V	ad;U	a9;a3:W	E,E
A E,r0+16(FP)
d
a4:B E,(g);A J,8a;R ·gcasmFwdFn14160(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A	40a,J
A	l0+8(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13604(SB)
B	m+0(FP),E
L	40(E),$0;V	a3
A	l0+8(FP),J
S$-16,J;A	44a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn31601(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a6;L	E,$-2;V	a5;B	F,E;A$9722699,J;B E,(g);A J,8a;R ·gcasmFwdFn14149(SB)
B	m+0(FP),G
L	40(G),$0;V	a3;R Hp7(SB);U	a8;a5:B	F,E;B E,(g);R ·gcasmFwdFn14151(SB)
B	m+0(FP),G
L	40(G),$0;V	a3;R Hp7(SB);U	a7;a6:A	40a,E
A E,r0+16(FP)
d
a7:U	a7;a8:U	a8;a9:v	I;t$268435455,I;L	I,$3;AM	ab;U	a4;aa:S$64,T;A	I,O;ab:C	8(O),I;B(I)(G*1),I;C	8(T),N;B	I,(G)(N*1);A	O,I;B(I)(G*1),I;A	T,N;B	I,(G)(N*1);C	24(O),I;A	I,I;B(I)(G*1),I;C	24(T),N;A	N,N;B	I,(G)(N*1);C	16(O),I;A	I,I;B(I)(G*1),I;C	16(T),N;A	N,N;B	I,(G)(N*1);C	40(O),I;A	I,I;B(I)(G*1),I;C	40(T),N;A	N,N;B	I,(G)(N*1);C	32(O),I;A	I,I;B(I)(G*1),I;C	32(T),N;A	N,N;B	I,(G)(N*1);C	48(O),I;A	I,I;B(I)(G*1),I;C	48(T),N;A	N,N;B	I,(G)(N*1);C	56(O),I;A	I,I;B(I)(G*1),I;C	56(T),N;A	N,N;B	I,(G)(N*1);C	64(O),I;L	I,F;V	aa;U	a4;ac:v	N;ad:C	8(O),K;B(K)(G*1),K;C	8(T),P;B	K,(G)(P*1);A	O,K;B(K)(G*1),K;A	T,P;B	K,(G)(P*1);S$16,T;S$16,O;L	N,$1;V	ac;U	a9;ae:S$16,T;A	I,O;af:C	4(O),I;A	I,I;A(I)(G*1),I;A	O,N;A(N)(G*1),N;C	8(O),K;A	K,K;A(K)(G*1),K;C	8(T),P;A	P,P;A	K,(G)(P*1);C	4(T),P;A	P,P;A	I,(G)(P*1);A	T,I;A	N,(G)(I*1);M$65280,K;c	ag;A	N,I;n(G)(I*1);ag:C	12(O),I;A	I,I;A(I)(G*1),I;C	12(T),N;A	N,N;A	I,(G)(N*1);C	16(O),I;L	I,F;V	ae;U	a4

TEXT ·Fn27803(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-1568(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-544(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-1056(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$16;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$16;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$8,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27804(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-1568(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-544(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-1056(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$16;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$16;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$8,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27805(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-1568(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-544(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-1056(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$16;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$16;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$8,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27812(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-800(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-288(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$9;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-544(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$8;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$8;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$8,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$7,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27813(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-800(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-288(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$9;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-544(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$8;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$8;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$8,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$7,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27814(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-800(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-288(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$9;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-544(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$8;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$8;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$8,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$7,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27821(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-784(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-272(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-16(Y),Y;S$16,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$8,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-528(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$16,X;n	O;a6:L	O,$16;c	a9;A$8,Y;W	Y,Y;A	Y,92a;A$8,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	16(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$16,G;S$16,X;S$16,Y;n	I;ab:L	I,$16;c	ae;A$8,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$8,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$7,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27822(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-784(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-272(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-16(Y),Y;S$16,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$8,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-528(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$16,X;n	O;a6:L	O,$16;c	a9;A$8,Y;W	Y,Y;A	Y,92a;A$8,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	16(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$16,G;S$16,X;S$16,Y;n	I;ab:L	I,$16;c	ae;A$8,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$8,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$7,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27823(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-784(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-272(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-16(Y),Y;S$16,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$8,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-528(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$16,X;n	O;a6:L	O,$16;c	a9;A$8,Y;W	Y,Y;A	Y,92a;A$8,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	16(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$16,G;S$16,X;S$16,Y;n	I;ab:L	I,$16;c	ae;A$8,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$8,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$7,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27830(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-400(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-144(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-16(Y),Y;S$16,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$9;c	a4;B	E,112a;A$8,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-272(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$16,X;n	O;a6:L	O,$8;c	a9;A$8,Y;W	Y,Y;A	Y,92a;A$8,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	16(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$16,G;S$16,X;S$16,Y;n	I;ab:L	I,$8;c	ae;A$8,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$8,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$6,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27831(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-400(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-144(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-16(Y),Y;S$16,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$9;c	a4;B	E,112a;A$8,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-272(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$16,X;n	O;a6:L	O,$8;c	a9;A$8,Y;W	Y,Y;A	Y,92a;A$8,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	16(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$16,G;S$16,X;S$16,Y;n	I;ab:L	I,$8;c	ae;A$8,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$8,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$6,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27832(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-400(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-144(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-16(Y),Y;S$16,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$9;c	a4;B	E,112a;A$8,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-272(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$16,X;n	O;a6:L	O,$8;c	a9;A$8,Y;W	Y,Y;A	Y,92a;A$8,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	16(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$16,G;S$16,X;S$16,Y;n	I;ab:L	I,$8;c	ae;A$8,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$8,G;A	N,O;A	T,I;A	G,N;A	G,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$6,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27866(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-400(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-144(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-8(Y),Y;S$8,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$4,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-272(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$8,X;n	O;a6:L	O,$16;c	a9;A$4,Y;W	Y,Y;A	Y,92a;A$4,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	8(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$8,G;S$8,X;S$8,Y;n	I;ab:L	I,$16;c	ae;A$4,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$4,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$6,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27867(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-400(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-144(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-8(Y),Y;S$8,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$4,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-272(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$8,X;n	O;a6:L	O,$16;c	a9;A$4,Y;W	Y,Y;A	Y,92a;A$4,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	8(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$8,G;S$8,X;S$8,Y;n	I;ab:L	I,$16;c	ae;A$4,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$4,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$6,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27868(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-400(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-144(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-8(Y),Y;S$8,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$17;c	a4;B	E,112a;A$4,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-272(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$8,X;n	O;a6:L	O,$16;c	a9;A$4,Y;W	Y,Y;A	Y,92a;A$4,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	8(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$8,G;S$8,X;S$8,Y;n	I;ab:L	I,$16;c	ae;A$4,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$4,G;A	N,O;A	T,I;A	G,N;A$16,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$6,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27875(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-416(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-160(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$5;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-288(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$4;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$4;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$4,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$6,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27876(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-416(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-160(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$5;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-288(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$4;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$4;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$4,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$6,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27877(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-416(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-160(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$5;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-288(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$4;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$4;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$4,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$6,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27884(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-1552(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-528(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-16(Y),Y;S$16,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$33;c	a4;B	E,112a;A$8,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-1040(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$16,X;n	O;a6:L	O,$32;c	a9;A$8,Y;W	Y,Y;A	Y,92a;A$8,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	16(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$16,G;S$16,X;S$16,Y;n	I;ab:L	I,$32;c	ae;A$8,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$8,G;A	N,O;A	T,I;A	G,N;A$32,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$8,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27885(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-1552(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-528(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-16(Y),Y;S$16,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$33;c	a4;B	E,112a;A$8,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-1040(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$16,X;n	O;a6:L	O,$32;c	a9;A$8,Y;W	Y,Y;A	Y,92a;A$8,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	16(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$16,G;S$16,X;S$16,Y;n	I;ab:L	I,$32;c	ae;A$8,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$8,G;A	N,O;A	T,I;A	G,N;A$32,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$8,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27886(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-1552(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-528(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-16(Y),Y;S$16,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$33;c	a4;B	E,112a;A$8,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-1040(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$16,X;n	O;a6:L	O,$32;c	a9;A$8,Y;W	Y,Y;A	Y,92a;A$8,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	16(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$16,G;S$16,X;S$16,Y;n	I;ab:L	I,$32;c	ae;A$8,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$8,G;A	N,O;A	T,I;A	G,N;A$32,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$8,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27893(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-1600(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-576(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$9;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-1088(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$8;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$8;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A$8,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$8,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27894(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-1600(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-576(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$9;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-1088(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$8;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$8;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A$8,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$8,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27895(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-1600(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-576(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-64(Y),Y;S$64,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$9;c	a4;B	E,112a;A$32,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-1088(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$64,X;n	O;a6:L	O,$8;c	a9;A$32,Y;W	Y,Y;A	Y,92a;A$32,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	64(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$64,G;S$64,X;S$64,Y;n	I;ab:L	I,$8;c	ae;A$32,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$32,G;A	N,O;A	T,I;A	G,N;A$8,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$8,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn279(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;M	I,I;V	a2
A	G,l1+12(FP)
B	·_consts+8(SB),I;A(I)(F*1),I;M	I,I;V	a0;A$10236884,I;a0:A	I,G;A(G)(F*1),J;A	J,52a;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;t$-8,J
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F;C	16(E),I;A	60a,O;A	O,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B$94489280513,N;B	N,(F)(I*1);M	O,O;c	a1;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	56a,E;B	64a,F;A	60a,O;a1:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	E,(F)(G*1);C(E)(O*1),E;C	20(E),E;A	E,E;w$0,(F)(E*1)
d
a2:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:
d
a4:
d

TEXT ·Fn27902(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-6176(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-2080(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$65;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-4128(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$64;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	F,T;q	E,K;C(K)(T*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$64;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$64,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;S$-4,Z;k	X,Z;D(Z),Z
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),E;A	108a,X;A	X,80(F);AO	Z,Z;AG$10,Z;z	Z,E
A E,r0+40(FP)
d

TEXT ·Fn27903(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-6176(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-2080(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$65;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-4128(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$64;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$64;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$64,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$10,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn27904(SB),$136-44
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
D l6+32(FP),K
D l7+36(FP),P
A	80(E),F;A	F,108a;C-6176(F),X;A	X,100a;B	32(E),Z;A	X,80(E);C(J)(J*1),Y;C-2080(F),J;A	J,88a;B	E,120a;W	E,E;A	E,84a;B	120a,E;U	a1;a0:C(Y)(G*2),F;A	96a,Y;C(F)(Y*1),Y;C-32(Y),Y;S$32,J;C	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;L	X,$65;c	a4;B	E,112a;A$16,E;A	E,80a;W	E,E;A	E,96a;B	112a,E;U	a3;a2:B	·_consts+1344(SB),N;C(N)(O*2),N;A	N,N;Q(N)(Z*1),N;A	96a,T;C(Y)(T*1),K;A	K,K;f(Z)(K*1),K;B	·_consts+1352(SB),E;C(E)(O*2),E;A	E,E;Q(E)(Z*1),E;C(Y)(T*1),P;C	2(P),P;A	P,P;f(P)(Z*1),P;q	N,K;q	E,P;C(P)(K*1),E;C	64(E),E;r$7,E;C(T)(J*1),N;A	N,N;u	E,(Z)(N*1);C	2(T),E;v	F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	l7+36(FP),P
A	F,80a;A	E,96a
B	m+0(FP),E
A	108a,F;a3:A	80a,F;M	F,F;V	a2;U	a0;a4:C-4128(F),X;A	88a,J;A	X,G;W	O,O;U	a6;a5:A	92a,Y;S	Y,J;S$32,X;n	O;a6:L	O,$64;c	a9;A$16,Y;W	Y,Y;A	Y,92a;A$16,Y;U	a8;a7:B	·_consts+1344(SB),F;C(F)(I*2),F;A	F,F;Q(F)(Z*1),F;A	92a,N;C(J)(N*1),T;A	T,T;f(T)(Z*1),T;B	·_consts+1352(SB),K;C(K)(I*2),K;A	K,K;Q(K)(Z*1),K;C(J)(N*1),E;C	32(E),E;A	E,E;f(E)(Z*1),E;q	T,F;q	K,E;C(E)(F*1),E;C	64(E),E;r$7,E;C(N)(X*1),F;A	F,F;u	E,(Z)(F*1);C	2(N),E;v	Y;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),T
A	l6+32(FP),K
A	E,92a
B	m+0(FP),E
a8:M	Y,Y;V	a7;U	a5;a9:t$-2,G;C(P)(P*1),X;A	100a,J;A	J,Y;t$-2,Y;W	I,I;U	ab;aa:S$32,G;S$32,X;S$32,Y;n	I;ab:L	I,$64;c	ae;A$16,O;W	P,P;U	ad;ac:C(P)(X*1),F;A	F,F;f(F)(Z*1),F;C(P)(G*1),N;A	N,N;f(Z)(N*1),N;C(F)(N*1),F;C	1(F),F;r$1,F;C(P)(Y*1),N;A	N,N;u	F,(Z)(N*1);S$2,P;v	O;A	108a,F
A	l4+24(FP),N
ad:M	O,O;V	ac;U	aa;ae:r$1,J;A	80(E),P;A	P,104a;C-16(P),F;A	F,80(E);S$-4,P;A$16,G;A	N,O;A	T,I;A	G,N;A$64,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;C-4(Z),Y;k	X,Y;D(Y),Y;B	Y,E
A	l6+32(FP),Y
A	Y,Y;A(X)(Y*1),X;A	Z,80(F);AO	E,E;AG$10,E;Ag	E,X;AN	X,X;AK	af;W	X,X;af:A	108a,G;A	G,80(F);A	X,E
A E,r0+40(FP)
d

TEXT ·Fn28536(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),E;C(O)(O*2),F;C(J)(F*4),I;A	I,I;At(E)(I*1),X0;C(J)(O*4),I;A	I,I;At(E)(I*1),X1;A	J,I;At(E)(I*1),X2;C(J)(O*8),J;A	J,J;At(E)(J*1),X3;A	G,J;C(G)(O*4),I;A	I,I;C(G)(O*8),O;A	O,O;C(G)(F*4),G;A	G,G;BG	X1,X1;AV	X3,X4;BG	X2,X3;AV	X1,X5;BG	X3,X1;BO	X4,X2;Ah	X4,X4;BO	X0,X4;BO	X0,X4;AV	X4,X0;BG	X2,X4;BO	X5,X3;BO	X0,X2;At	X1,(E)(J*1);At	X4,(E)(I*1);At	X3,(E)(O*1);At	X2,(E)(G*1)
d

TEXT ·Fn28572(SB),$32-32
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;M	I,I;A$0,N;BB	I,N;M	O,O;A$0,T;BB	O,T;W	E,E;W	K,K;W	P,P;U	a1;a0:S	G,J;n	E;a1:L	E,N;c	a4;W	X,X;U	a3;a2:C(X)(J*1),Z;A	Z,Z;Q(F)(Z*1),Z;A	Z,Y;q	Z,Z;A	Y,Y;A	Z,Z;k	Y,K;k	Z,P;n	X;a3:L	X,T;V	a2;U	a0;a4:q	O,I;D	I,G;AN	G,G;V	a5;B	G,0a;B	P,8a;B	K,16a;R ·gcasmH289(SB);B	0a,E;AN	E,E;B	E,G;B	16a,K;B	8a,P;a5:c	a6;AO	K,K;B	K,E;W	F,F;DIVQ	G;Ag	E,P;B	P,E
B E,r0+24(FP)
d
a6:R	Tdiv(SB);AP	E,E

TEXT ·Fn287(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),T;A(F)(T*1),T;L	T,$1;V	a2;C	56(J),T;Q(F)(T*1),T;C	48(J),K;L	T,$7;c	a0;A$9,G;A$1,F;A$6,J;U	a3;a0:
A	G,l1+12(FP)
A	K,I;B	·_consts+16(SB),O;A(O)(F*1),O;A(I)(F*1),F;A	F,68a;A	G,J;A	O,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11547(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),F
A	l1+12(FP),I
A	I,I;A(I)(F*1),J;S$-32,J;A	68a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn288(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a4;M	E,E;V	a1;B	F,E;W	J,J;A$8522407,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a4;a1:
d
a2:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;A$1,G;W	F,F;W	J,J;W	K,K;a3:W	O,O;A	J,I;A	K,N;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;V	a4
d
a4:
d

TEXT ·Fn29086(SB),$64-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;B	·_consts+1360(SB),I;S	J,I;Q(I)(F*1),I;M$253,I;V	a3;B	·_consts+1368(SB),I;S	J,I;A(I)(F*1),I;M	I,I;V	a3;B	·_consts+1376(SB),I;S	J,I;Q(I)(F*1),I;M	I,I;V	a3;B	·_consts+1384(SB),I;S	J,I;A(I)(F*1),I;M	I,I;V	a0;B	·_consts+1408(SB),I;S	J,I;A(I)(F*1),I;M	I,I;c	a3;a0:B	·_consts+1392(SB),I;S	J,I;A(F)(I*1),I;M	I,I;V	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	·_consts+1336(SB),I;S	J,I;A(I)(F*1),I;S$77,I;Q(I)(F*1),F;D	F,G;A$2,F;r	G,F;AJ$16,F;A$8,J;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn26111(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;M	E,E;V	a1;A	E,52a;B	·_consts+1416(SB),N
A	l0+8(FP),T
S	T,N;A(N)(I*1),J;B	F,E;A$2,G;A$8701930,O;W	I,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn26098(SB)
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;A	52a,E;a1:B	·_consts+1392(SB),G
A	l0+8(FP),J
S	J,G;A	E,(I)(G*1);B	I,F;A	E,I;a2:B	·_consts+1400(SB),E;S	J,E;A	I,(F)(E*1);a3:
d
a4:
d

TEXT ·Fn29088(SB),$64-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;B	·_consts+1336(SB),I;S	J,I;A(I)(F*1),I;S$28,I;Q(F)(I*1),I;B	·_consts+1424(SB),O;S	J,O;A(F)(O*1),O;L	I,$12;A$4,N;A$1,T;Ac	T,N;A	N,48a;M	O,O;c	a0;B	·_consts+1432(SB),G;S	J,G;A(F)(G*1),G;L	G,N;c	a3;A	I,52a;C-4(O),G;A	G,G;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB);B	·_consts+1424(SB),G
A	l0+8(FP),F
S	F,G
B	m+0(FP),E
k	32(E),G;A$0,(G);A	52a,G;L	G,$12;U	a1;a0:L	I,$12;a1:A$174656,G;A$43664,F;Ac	F,G;A$8,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn26111(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;B	·_consts+1424(SB),O
A	l0+8(FP),N
S	N,O;A	E,(I)(O*1);M	E,E;V	a2;B	·_consts+1416(SB),T;S	T,N;A(N)(I*1),J;B	F,E;A$2,G;A$9392762,O;W	I,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn26098(SB)
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I
A	l0+8(FP),N
a2:B	·_consts+1432(SB),E;S	N,E;A	48a,G;A	G,(I)(E*1);a3:
d
a4:
d

TEXT ·Fn29258(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),E;A	J,F;A	O,(E)(F*1);C	28(J),F;A	N,(E)(F*1);C	24(J),F;A	I,(E)(F*1);C	8(J),F;w$0,(E)(F*1);C	2(O),F;k	E,F;Af(F),F;A	O,I;k	E,I;Af(I),I;C	4(J),O;A	F,N;BM	F;r$31,F;S	N,F;AJ$13,F;S$24576,F;t$-65536,F;A	I,N;BM	I;r$31,I;C(N)(I*1),I;C	3(I),I;r$3,I;f	I,I;Aa	I,F;A	F,(E)(O*1);M	G,G;c	a0;C	12(J),F;A	G,(E)(F*1);B	·_consts+1440(SB),F;S	F,G;A(G)(E*1),G;A	G,F;A(E)(F*1),F;C	16(J),I;A	F,(E)(I*1);S$4,G;A(E)(G*1),G;C	20(J),F;A	G,(E)(F*1);a0:
d

TEXT ·Fn29340(SB),$32-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),I;C	288(G),N;A(I)(N*1),N;B	·_consts+1448(SB),T;S	J,T;A(T)(I*1),T;L	T,N;c	a3;B	·_consts+1456(SB),T;S	J,T;A(T)(I*1),T;L	T,N;c	a2;B	·_consts+1464(SB),T;C(T)(O*1),K;Q(K)(I*1),K;Aw$3176,K,P;C(P)(G*1),P;C	133284(P),P;A	P,P;A(I)(P*1),P;L	P,N;c	a1;S	K,T;Q(T)(I*1),T;B	·_consts+1472(SB),K;C(K)(T*4),K;A	K,K;k	K,I;D(I),I;B	64(E),K;j	K,I;AE	a5;B	56(E),K;AA$4,I;B(K)(I*1),P;B	8(K)(I*1),F;B	Ty0(SB),J;j	P,J;V	a4
B	E,m+0(FP)
A	G,l1+12(FP)
B(F),I;Aw$3176,T,T;C(T)(G*1),J;C	130112(J),J;t$254,O;L	O,$2;Al	R9B;Q	R9B,O;A	N,G;R	I
B	m+0(FP),I
L	40(I),$0;V	a0
A	l1+12(FP),G
U	a1;a0:W	E,E
A E,r0+24(FP)
d
a1:C	130112(G),E
A E,r0+24(FP)
d
a2:C	404660(J),E
A E,r0+24(FP)
d
a3:C	385604(J),E
A E,r0+24(FP)
d
a4:B	P,E;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);AP	E,E

TEXT ·Fn29378(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;k	G,F;n	J;k	G,J;AB(J),J;AB(F),F;M	J,J;Ad	a0;L	F,$5;BJ	SIB;Q	SIB,I;L	J,$5;BD	DIB;Q	DIB,O;M	I,O;V	a1;W	E,E;U	a3;a0:AB	DL,E
A E,r0+16(FP)
d
a1:C(F)(J*4),F;C-13(F),F;U	a0;a2:n	E;a3:L	E,$9;c	a1;B	·_consts+1480(SB),I;S	E,I;Q(I)(G*1),I;Q	DL,O;L	I,O;V	a2;B	·_consts+1488(SB),I;S	E,I;Q(I)(G*1),I;Q	BL,O;L	I,O;V	a2;C	20(E),F;U	a0

TEXT ·Fn29499(SB),$96-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
y l3+24(FP),X0
B	32(E),F;B	·_consts+1496(SB),I;S	J,I;A(F)(I*1),I;A	I,76a;B	·_consts+1336(SB),I;S	J,I;A(F)(I*1),I;S$72,I;A(F)(I*1),G;A	G,48a;A	O,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn29485(SB);y 16a,X0
B	m+0(FP),E
B	32(E),F;B	·_consts+1504(SB),I
A	l0+8(FP),O
S	O,I;A(F)(I*1),I;A	76a,N;M	N,N
A	l1+12(FP),T
M	T,T;A$1000000,K;A$750000,P;AC	P,K;A$2000000,P;A$1500000,X;AC	X,P;M	N,N;A	P,N;AC	K,P;M	T,T;V	a8;L	I,$1;V	a8;A	48a,I;L	I,$8;V	a8;B	·_consts+1512(SB),I;S	O,I;A(F)(I*1),I;M	I,I;c	a8;B	·_consts+1520(SB),I;S	O,I;A(F)(I*1),I;M	I,I;c	a8;B	·_consts+1528(SB),I;S	O,I;A(F)(I*1),I;M	I,I;V	a8;B	·_consts+1536(SB),I;S	O,I;A(F)(I*1),I;L	I,$70;AU	a8;B	·_consts+1544(SB),X;S	O,X;A(F)(X*1),X;M	X,X;c	a4;B	·_consts+1552(SB),Z;S	O,Z;A(F)(Z*1),Z;B	·_consts+1560(SB),Y;S	O,Y;A(F)(Y*1),Y;L	Y,Z;AU	a4;B	·_consts+1568(SB),I;S	O,I;A(F)(I*1),I;A	I,Z;AJ$2,I;L	X,I;Ad	a0;B	·_consts+1576(SB),I;S	O,I;B(F)(I*1),I;j	I,$501;AM	a3;a0:C(Z)(Z*1),I;L	X,I;Ad	a1;B	·_consts+1576(SB),I;S	O,I;B(F)(I*1),I;j	I,$201;AM	a2;a1:L	Z,X;BJ	SIB;Q	SIB,I;D	I,G;AJ	G,P;U	a8;a2:AJ$2,P;U	a8;a3:AJ$3,P;U	a8;a4:B	·_consts+1576(SB),X;S	O,X;B(F)(X*1),X;j	X,$1000;AZ	a7;j	X,$501;AR	a5;M	I,I;c	a7;L	I,$9;Ad	a6;a5:j	X,$400;Ar	SIB;Q	SIB,I;D	I,G;AJ	G,P;U	a8;a6:AJ$2,P;U	a8;a7:AJ$3,P;a8:y	X0,80a;A	P,68a;A	K,52a;A	N,72a;B	·_consts+1584(SB),I;S	O,I;B	·_consts+1592(SB),X;S	O,X;A(I)(F*1),I;A(X)(F*1),X;U	aa;a9:L	X,Y;A	60a,Y;Au	Y,Z;A	P,T;A	52a,K;A	I,P;AV	X2,X0;A	N,X;A	Z,I;A	72a,N;aa:L	I,X;Ad	bd;A	X,64a;A	I,60a;C(X)(I*1),J;An$1,J;A	J,56a;B	·_consts+1496(SB),I;S	O,I;A(F)(I*1),I;A	I,76a;B	·_consts+1336(SB),I;S	O,I;A(F)(I*1),I;S$72,I;A(F)(I*1),G;A	G,44a;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn29485(SB);y 16a,X0
B	m+0(FP),E
B	32(E),F;B	·_consts+1504(SB),I
A	l0+8(FP),O
S	O,I;A(F)(I*1),I;A	76a,N;M	N,N;A	72a,N;A	52a,T;A	N,K;AC	T,N
A	l1+12(FP),P
M	P,P;V	aj;L	I,$1;V	aj;A	44a,I;L	I,$8;V	aj;B	·_consts+1512(SB),I;S	O,I;A(F)(I*1),I;M	I,I;c	aj;B	·_consts+1520(SB),I;S	O,I;A(F)(I*1),I;M	I,I;c	aj;B	·_consts+1528(SB),I;S	O,I;A(F)(I*1),I;M	I,I;V	aj;B	·_consts+1536(SB),I;S	O,I;A(F)(I*1),I;L	I,$70;AU	aj;B	·_consts+1544(SB),X;S	O,X;A(F)(X*1),X;M	X,X;c	af;B	·_consts+1552(SB),Z;S	O,Z;A(F)(Z*1),Z;B	·_consts+1560(SB),Y;S	O,Y;A(F)(Y*1),Y;L	Y,Z;AU	af;B	·_consts+1568(SB),I;S	O,I;A(F)(I*1),I;A	I,Z;AJ$2,I;L	X,I;Ad	ab;B	·_consts+1576(SB),I;S	O,I;B(F)(I*1),I;j	I,$501;AM	ae;ab:C(Z)(Z*1),I;L	X,I;Ad	ac;B	·_consts+1576(SB),I;S	O,I;B(F)(I*1),I;j	I,$201;AM	ad;ac:L	Z,X;BJ	SIB;Q	SIB,I;D	I,G;AJ	G,N;U	aj;ad:AJ$2,N;U	aj;ae:AJ$3,N;U	aj;af:B	·_consts+1576(SB),X;S	O,X;B(F)(X*1),X;j	X,$1000;AZ	ai;j	X,$501;AR	ag;M	I,I;c	ai;L	I,$9;Ad	ah;ag:j	X,$400;Ar	SIB;Q	SIB,I;D	I,G;AJ	G,N;U	aj;ah:AJ$2,N;U	aj;ai:AJ$3,N;aj:A	68a,I;A	I,X;Ah	X1,X1;Az	X,X1;y	80a,X2;BN	X2,X1;A	N,N;Ah	X3,X3;Az	N,X3;BN	X0,X3;AH	X1,X1;V	ak;JPC	al;ak:W	N,N;U	ao;al:y	·gcf64_c1e0000000000000(SB),X0;AH	X1,X0;AR	am;A$-2147483648,N;U	ao;am:y	·gcf64_41e0000000000000(SB),X4;AH	X4,X1;AR	an;A$2147483647,N;U	ao;an:Av	X1,N;ao:Ah	X0,X0;Ay	N,X0
y	l3+24(FP),X4
AS	X4,X0;AH	X0,X0;V	ap;JPC	aq;ap:W	N,N;U	at;aq:y	·gcf64_c1e0000000000000(SB),X5;AH	X0,X5;AR	ar;A$-2147483648,N;U	at;ar:y	·gcf64_41e0000000000000(SB),X6;AH	X6,X0;AR	as;A$2147483647,N;U	at;as:Av	X0,N;at:AH	X3,X3;V	au;JPC	av;au:W	X,X;U	ay;av:y	·gcf64_c1e0000000000000(SB),X0;AH	X3,X0;AR	aw;A$-2147483648,X;U	ay;aw:y	·gcf64_41e0000000000000(SB),X5;AH	X5,X3;AR	ax;A$2147483647,X;U	ay;ax:Av	X3,X;ay:A	56a,Z;C	1(Z),Y;L	N,X;A	64a,N;Au	Y,N;AH	X1,X1;V	az;JPC	b0;az:W	X,X;U	b3;b0:y	·gcf64_c1e0000000000000(SB),X0;AH	X1,X0;AR	b1;A$-2147483648,X;U	b3;b1:y	·gcf64_41e0000000000000(SB),X5;AH	X5,X1;AR	b2;A$2147483647,X;U	b3;b2:Av	X1,X;b3:Ah	X0,X0;Ay	X,X0;AS	X4,X0;AH	X0,X0;V	b4;JPC	b5;b4:AH	X3,X3;A$0,X;U	b8;b5:y	·gcf64_c1e0000000000000(SB),X1;AH	X0,X1;AR	b6;AH	X3,X3;A$-2147483648,X;U	b8;b6:y	·gcf64_41e0000000000000(SB),X5;AH	X5,X0;AR	b7;AH	X3,X3;A$2147483647,X;U	b8;b7:Av	X0,X;AH	X3,X3;b8:V	b9;JPC	ba;b9:W	Y,Y;U	a9;ba:y	·gcf64_c1e0000000000000(SB),X0;AH	X3,X0;AR	bb;A$-2147483648,Y;U	a9;bb:y	·gcf64_41e0000000000000(SB),X0;AH	X0,X3;AR	bc;A$2147483647,Y;U	a9;bc:Av	X3,Y;U	a9;bd:
A	l2+16(FP),G
z	G,X;A	X,E
A E,r0+32(FP)
d

TEXT ·Fn29528(SB),$80-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);M	I,I;c	a2
B	E,m+0(FP)
B	32(E),F;B	·_consts+1600(SB),N;S	I,N;C	458752(I),T;A	T,(F)(N*1);B	·_consts+1608(SB),N;S	I,N;C	327684(I),T;A	T,(F)(N*1);B	·_consts+1616(SB),N;S	I,N;C	196616(I),T;A	T,(F)(N*1);B	·_consts+1624(SB),N;S	I,N;C	65548(I),T;A	T,(F)(N*1);C	524288(I),N;M	G,G;V	a1;M	O,O;c	a0;C	524296(I),N;a0:B	·_consts+1440(SB),T;S	I,T;A	N,(F)(T*1);A	N,F;B	F,64a;C	10(J),F;A	F,60a;C	4(N),F;A	F,56a;C	148(J),F;A	F,52a;AB	DIB,F;A	F,48a;A	J,G;W	O,O;A	I,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn27620(SB);B	64a,F
B	m+0(FP),E
k	32(E),F;A(F),J;A	60a,G;A	48a,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn27624(SB);A	56a,F
B	m+0(FP),E
k	32(E),F;A(F),J;A	52a,G;A	48a,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn27624(SB);U	a2;a1:
A	J,l0+8(FP)
A	I,l3+20(FP)
B	·_consts+1440(SB),T;S	I,T;A	N,(F)(T*1);A	J,G;W	O,O;A	I,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn27620(SB);B	·_consts+1624(SB),F
A	l3+20(FP),I
S	I,F
B	m+0(FP),E
k	32(E),F;A(F),J
A	l0+8(FP),G
S$10,G;A$-1,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn27624(SB);B	·_consts+1616(SB),F
A	l3+20(FP),I
S	I,F
B	m+0(FP),E
k	32(E),F;A(F),J
A	l0+8(FP),G
S$148,G;A$-1,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn27624(SB)
d
a2:
d

TEXT ·Fn2954(SB),$104-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	80(E),N;C-16(N),T;A	T,80(E);C	208(J),T;A(F)(T*1),T;M	T,T;V	a0;t$536870911,O;M	O,O;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	N,68a;A	O,92a;C	200(J),T;A(T)(F*1),I;r$3,I;A	I,88a;W	T,T;U	a2;a0:A	N,80(E)
d
a1:
A	l0+8(FP),J
A	T,O;A	N,T;A	F,G;A	68a,N;B	P,F;a2:A	T,56a;C	204(J),K;A	K,84a;A(K)(F*1),F;z	T,O;M	F,F;V	a3;L	I,O;AE	a5;a3:A	G,60a;A	I,N;z	F,N;L	N,O;BE	O,N;A	N,64a;A	F,O;A	N,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn2845(SB)
B	m+0(FP),E
B	32(E),F;A	84a,N;A(N)(F*1),T;A	64a,K;S	K,T;A	T,(F)(N*1);A	60a,P;S	K,P;A	56a,X;S	X,K;A	88a,I;L	I,T;c	a4;A	92a,T;A	K,N;B	F,G;A	P,F;B	G,P;U	a8;a4:A	P,76a;A	K,72a
A	l0+8(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn2847(SB)
B	m+0(FP),E
B	32(E),F;A	84a,G;A$0,(F)(G*1);A	88a,I;A	92a,T;A	72a,N;B	F,P;A	76a,F;U	a8;a5:Aj	T;U	a7;a6:
B	m+0(FP),E
A	l0+8(FP),J
A	F,G;A	N,T;a7:A	G,52a;A	T,80a;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn2845(SB)
B	m+0(FP),E
A	l0+8(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn2847(SB);A	52a,F;A	88a,I;S	I,F;A	80a,N;z	I,N;A	92a,T;C(T)(N*1),K;L	I,K;AE	a6
B	m+0(FP),E
B	32(E),P;Aj	N;a8:L	N,T;AR	a1;A	68a,N;U	a0

TEXT ·Fn29565(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	4(G),I;A(I)(F*1),N;A	G,G;A(G)(F*1),T;A	T,(F)(I*1);A	N,(F)(G*1);A	80(E),E;C	16(N),G;B(G)(F*1),G;C-8(E),I;B	G,(F)(I*1);C	8(N),G;B(G)(F*1),G;C-16(E),I;B	G,(F)(I*1);A	N,G;B(G)(F*1),G;C-24(E),I;B	G,(F)(I*1);C	44(J),G;S$-24,E;U	a1;a0:A	E,J;A(J)(F*1),J;C-16(G),I;A	I,I;A	J,(F)(I*1);C	12(E),J;A	J,J;A(J)(F*1),J;A	G,I;A	J,(F)(I*1);S$1336,G;v	O;S$4,E;a1:M	O,O;V	a0
d

TEXT ·Fn29571(SB),$0-40
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),F;M	O,O;A$0,T;BB	O,T;W	E,E;W	O,O;U	a1;a0:A	J,K;A(K)(F*1),K;A	G,P;A(P)(F*1),P;A	K,X;z	P,K;D	X,P;AO	P,P;D	K,K;AO	K,K;k	P,O;k	K,E;S$4,J;S$4,G;v	T;a1:M	T,T;V	a0;C(N)(N*1),J;C-16(J),J;D	J,G;A$1,N;AJ	G,N;r$1,N;A	I,I;k	N,O;k	N,E;A	J,G;AG	G,O;AG	G,E;B	O,(F)(I*1)
B E,r0+32(FP)
d

TEXT ·Fn29575(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;k	G,F;n	J;k	G,J;AB(J),J;AB(F),F;M	J,J;Ad	a0;L	F,$5;BJ	SIB;Q	SIB,I;L	J,$5;BD	DIB;Q	DIB,O;M	I,O;V	a1;W	E,E;U	a3;a0:AB	DL,E
A E,r0+16(FP)
d
a1:C(F)(J*4),F;C-13(F),F;U	a0;a2:n	E;a3:L	E,$9;c	a1;B	·_consts+1632(SB),I;S	E,I;Q(I)(G*1),I;Q	DL,O;L	I,O;V	a2;B	·_consts+1640(SB),I;S	E,I;Q(I)(G*1),I;Q	BL,O;L	I,O;V	a2;C	20(E),F;U	a0

TEXT ·Fn29580(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),F;C-16(F),N;B	32(E),T;A	N,80(E);L	O,$8;Ak	a0;B	·_consts+1648(SB),N;C(N)(O*2),N;A	N,N;B	·_consts+1656(SB),K;C(K)(O*2),K;A	K,K;Q(N)(T*1),N;Q(K)(T*1),K;U	a1;a0:A$255,N;A	O,K;a1:C-1(F),P;w	R8B,(T)(P*1);C-2(F),N;w	R10B,(T)(N*1);B	·_consts+1664(SB),N;S	J,N;A(N)(T*1),N;D	O,K;AQ	K,N;AM	a2;A$1,G;U	a3;a2:
B	E,m+0(FP)
A	F,60a;B	·_consts+1672(SB),N;S	J,N;A(N)(T*1),I;C-2(F),O;S$40,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn29586(SB);D 24a,E;A	60a,F;A	E,G
B	m+0(FP),E
a3:A	F,80(E);A	G,E
A E,r0+24(FP)
d

TEXT ·Fn29609(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),E;C	155(J),F;Q(F)(E*1),F;C	16(J),I;AI(I)(E*1),N;AB(N),N;AQ$7,F;BD	DL;Q	DL,F;M	N,N;SETLE	R9B;Q	R9B,T;M	F,T;V	a0;A	O,F;A	G,T;Q(E)(T*1),K;Q	R8B,N;S$4,O;n	G;S$17,J;AI(J)(E*1),P;L	K,N;Al	R8B;Q	R8B,N;Aa(E)(F*1),N;A	N,(E)(F*1);Q(G)(E*1),K;Q(I)(E*1),I;L	I,K;Al	SIB;Q	SIB,I;Aa(E)(O*1),I;A	I,(E)(O*1);AB(P),K;M	K,K;Ad	a0;Q(E)(T*1),T;Q	R10B,K;L	T,K;Al	R9B;Q	R9B,T;Aa	N,T;A	T,(E)(F*1);Q(G)(E*1),G;Q(J)(E*1),F;L	F,G;Al	CL;Q	CL,G;Aa	I,G;A	G,(E)(O*1);a0:
d

TEXT ·Fn29622(SB),$0-24
H
B m+0(FP),E
D l0+8(FP),J
y l1+16(FP),X0
AD	AL,(E);M	J,J;c	ak;B	32(E),E;A	J,G;A(G)(E*1),F;Ah	X1,X1;Ay	F,X1;AS	X0,X1;y	·gcf64_3fe0000000000000(SB),X2;AT	X2,X1;AH	X1,X1;V	a0;JPC	a1;a0:W	I,I;U	a4;a1:y	·gcf64_c1e0000000000000(SB),X3;AH	X1,X3;AR	a2;A$-2147483648,I;U	a4;a2:y	·gcf64_41e0000000000000(SB),X4;AH	X4,X1;AR	a3;A$2147483647,I;U	a4;a3:Av	X1,I;a4:S	I,F;A	F,(E)(G*1);C	8(J),G;B(G)(E*1),F;Ah	X1,X1;Az	F,X1;AS	X0,X1;AT	X2,X1;AH	X1,X1;V	a5;JPC	a6;a5:W	I,I;U	a9;a6:y	·gcf64_c3e0000000000000(SB),X3;AH	X1,X3;AR	a7;B$-9223372036854775808,I;U	a9;a7:y	·gcf64_43e0000000000000(SB),X4;AH	X4,X1;AR	a8;B$9223372036854775807,I;U	a9;a8:CVTTSD2SQ	X1,I;a9:k	I,F;B	F,(E)(G*1);C	24(J),G;B(G)(E*1),F;Ah	X1,X1;Az	F,X1;AS	X0,X1;AT	X2,X1;AH	X1,X1;V	aa;JPC	ab;aa:W	I,I;U	ae;ab:y	·gcf64_c3e0000000000000(SB),X3;AH	X1,X3;AR	ac;B$-9223372036854775808,I;U	ae;ac:y	·gcf64_43e0000000000000(SB),X3;AH	X3,X1;AR	ad;B$9223372036854775807,I;U	ae;ad:CVTTSD2SQ	X1,I;ae:k	I,F;B	F,(E)(G*1);C	4(J),G;A(G)(E*1),F;Ah	X1,X1;Ay	F,X1;AS	X0,X1;AT	X2,X1;AH	X1,X1;V	af;JPC	ag;af:W	J,J;U	aj;ag:y	·gcf64_c1e0000000000000(SB),X0;AH	X1,X0;AR	ah;A$-2147483648,J;U	aj;ah:y	·gcf64_41e0000000000000(SB),X0;AH	X0,X1;AR	ai;A$2147483647,J;U	aj;ai:Av	X1,J;aj:S	J,F;A	F,(E)(G*1);ak:
d

TEXT ·Fn29628(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;k	G,F;n	J;k	G,J;AB(J),J;AB(F),F;M	J,J;Ad	a0;L	F,$5;BJ	SIB;Q	SIB,I;L	J,$5;BD	DIB;Q	DIB,O;M	I,O;V	a1;W	E,E;U	a3;a0:AB	DL,E
A E,r0+16(FP)
d
a1:C(F)(J*4),F;C-13(F),F;U	a0;a2:n	E;a3:L	E,$9;c	a1;B	·_consts+1680(SB),I;S	E,I;Q(I)(G*1),I;Q	DL,O;L	I,O;V	a2;B	·_consts+1688(SB),I;S	E,I;Q(I)(G*1),I;Q	BL,O;L	I,O;V	a2;C	20(E),F;U	a0

TEXT ·Fn29696(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	J,I;A(F)(I*1),I;M	I,I;c	a0;C	496(J),I;C	4(J),N;A$448,E;W	T,T;U	a3;a0:W	E,E;a1:
A E,r0+24(FP)
d
a2:S$4,I;S$16,E;S$148,N;a3:L	E,$480;c	a4;A	I,K;A(K)(F*1),K;M	K,K;c	a2;C-16(I),K;A	K,K;A(K)(F*1),K;L	K,G;V	a2;C(J)(E*1),K;C(J)(E*1),P;C	8(P),P;A	P,P;B(F)(P*1),P;C	8(O),X;B	P,(F)(X*1);A	K,K;B(F)(K*1),K;A	O,P;B	K,(F)(P*1);A	N,T;U	a2;a4:A	T,E;U	a1

TEXT ·Fn29716(SB),$0-36
H
B m+0(FP),E
D l0+8(FP),J
y l1+16(FP),X0
D l2+24(FP),G
B	32(E),F;L	G,$8;V	a0;A$25073424,E;U	a2;a0:L	G,$10;V	a1;A$25073936,E;U	a2;a1:L	G,$12;V	a6;A$25074448,E;a2:M	J,J;Ad	a3;A	J,I;U	a4;a3:A	J,I;W	J,J;a4:L	J,$255;Ak	a5;A$255,J;a5:C(E)(J*2),J;A	J,J;f(J)(F*1),J;U	a7;a6:A	J,I;A$65535,J;a7:Af	J,J;Ah	X1,X1;Ay	J,X1;AS	X0,X1;y	·gcf64_3ff0000000000000(SB),X2;AH	X0,X2;AZ	al;L	I,$255;A$255,O;A	I,J;BF	O,I;U	a9;a8:C	1(O),J;a9:L	J,I;c	ai;L	G,$8;V	aa;A$25073424,E;U	ac;aa:L	G,$10;V	ab;A$25073936,E;U	ac;ab:L	G,$12;V	ag;A$25074448,E;ac:M	J,J;Ad	ad;A	J,O;U	ae;ad:A	J,O;W	J,J;ae:L	J,$255;Ak	af;A$255,J;af:C(E)(J*2),J;A	J,J;f(J)(F*1),J;U	ah;ag:A	J,O;A$65535,J;ah:Af	J,J;Ah	X0,X0;Ay	J,X0;AH	X1,X0;AR	a8;U	aj;ai:A	I,E
A E,r0+32(FP)
d
aj:A	O,I;U	ai;ak:v	I;al:M	I,I;Ad	at;L	G,$8;V	am;A$25073424,E;U	ao;am:L	G,$10;V	an;A$25073936,E;U	ao;an:L	G,$12;V	ar;A$25074448,E;ao:L	I,$255;Ak	ap;A$255,J;U	aq;ap:A	I,J;aq:C(E)(J*2),J;A	J,J;f(J)(F*1),J;U	as;ar:A$65535,J;as:Af	J,J;Ah	X0,X0;Ay	J,X0;AH	X0,X1;AR	ak;A	I,O;U	aj;at:A	I,O;U	aj

TEXT ·Fn29783(SB),$40-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AJ$16,G;B	32(E),F;B	F,24a;A	G,E;A E,(g);A J,4a;R Hp161(SB);D 8a,E;L	E,$-72302;AK	a0;W	F,F;A$7,G;U	a3;a0:L	E,$-3193;AK	a1;A$8,F;A$15,G;U	a3;a1:L	E,$59426;A$31,G;A$23,F;Au	F,G;AK	a2;A$16,F;U	a3;a2:A$24,F;a3:A	F,J;AJ$2,J;S$25620608,J;B	24a,I;U	a5;a4:S$4,J;n	F;a5:L	F,G;AZ	a6;A	J,O;A(I)(O*1),O;L	O,E;Ak	a4;U	a7;a6:A$31,F;a7:A	F,E
A E,r0+16(FP)
d

TEXT ·Fn29812(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),E;C	20(J),F;A$0,(E)(F*1);A	J,F;A$0,(E)(F*1);C	24(J),F;B$0,(E)(F*1);C	8(J),F;B$386547056640,I;B	I,(E)(F*1);C	4(J),F;D	O,I;D	G,G;AO	G,I;j	I,$921599;SETGT	CL;Q	CL,G;A	G,(E)(F*1);Ad	a0;j	I,$2073599;A$140,G;A$200,F;BB	F,G;U	a2;a0:j	I,$230400;AK	a1;A$90,G;U	a3;a1:A$115,G;a2:C	12(J),F;A	G,(E)(F*1);a3:C	32(J),F;A$15,(E)(F*1);C	16(J),F;A	G,J;r$1,G;S	J,G;A	G,(E)(F*1)
d

TEXT ·Fn29894(SB),$0-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),E;C	95(J),G;A	G,G;Q(G)(E*1),G;C-29(J),F;A	F,F;Q(F)(E*1),F;C	63(J),I;A	I,I;Q(I)(E*1),I;C-30(J),O;A	O,O;Q(O)(E*1),O;C	31(J),N;A	N,N;Q(N)(E*1),N;C-31(J),T;A	T,T;Q(T)(E*1),T;C-32(J),K;A	K,K;Q(K)(E*1),K;C-1(J),P;A	P,P;Q(P)(E*1),P;S	P,K;S	K,T;S	T,N;S	N,O;S	O,I;S	I,F;C(G)(F*1),G;C	4(G),G;t$65528,G;r$3,G;Aw$16843009,G,G;C	96(J),F;A	F,F;A	G,(E)(F*1);C	64(J),F;A	F,F;A	G,(E)(F*1);C	32(J),F;A	F,F;A	G,(E)(F*1);A	J,F;A	G,(E)(F*1)
d

TEXT ·Fn29913(SB),$0-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),E;C	224(J),G;B$-9187201950435737472,F;B	F,(E)(G*1);C	192(J),G;B	F,(E)(G*1);C	160(J),G;B	F,(E)(G*1);C	128(J),G;B	F,(E)(G*1);C	96(J),G;B	F,(E)(G*1);C	64(J),G;B	F,(E)(G*1);C	32(J),G;B	F,(E)(G*1);A	J,G;B	F,(E)(G*1)
d

TEXT ·Fn29918(SB),$0-8
H
B m+0(FP),E
B	32(E),E;B	·_consts+1696(SB),G;A(E)(G*1),G;B	·_consts+1704(SB),F;A(E)(F*1),F;L	F,G;c	a0;B	·_consts+1712(SB),F;A$18883,(E)(F*1);B	·_consts+1720(SB),F;A$18884,(E)(F*1);B	·_consts+1728(SB),F;A$18885,(E)(F*1);B	·_consts+1736(SB),F;A$18886,(E)(F*1);B	·_consts+1744(SB),F;A$18887,(E)(F*1);B	·_consts+1752(SB),F;A$18888,(E)(F*1);B	·_consts+1760(SB),F;A$18889,(E)(F*1);B	·_consts+1704(SB),F;A	G,(E)(F*1);B	·_consts+1768(SB),G;A$0,(E)(G*1);a0:
d

TEXT ·Fn29955(SB),$0-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);M	O,O;Ad	a0;B	32(E),E;U	a2;a0:
d
a1:v	O;S$4,J;S$4,I;A	F,G;a2:C	4(G),F;A	F,N;A(N)(E*1),N;A	G,G;A(G)(E*1),G;A	N,T;W	G,N;r$1,N;t$2139062143,N;t	T,G;S	N,G;A	J,N;A(N)(E*1),N;A	I,T;A	G,K;t$-16711936,G;A	N,P;t$-16711936,N;S	N,G;t$-16711936,G;t$16711935,K;t$16711935,P;C(P)(K*1),N;t$16711935,N;Aa	N,G;A	G,(E)(T*1);L	O,$1;V	a1;U	a0

TEXT ·Fn30156(SB),$112-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	J,I;A(I)(F*1),N;q	N,O;An$8,O;M	G,G;c	a0;C	4(J),T;A(T)(F*1),K;C(O)(K*1),K;C	1(K),K;A	K,(F)(T*1);z	O,N;C-1(N),O;a0:A	O,(F)(I*1);L	O,$126;AU	a7;B	·_consts+1776(SB),N;S	O,N;Q(N)(F*1),N;A	N,(F)(I*1);B	·_consts+1784(SB),I;S	O,I;Q(I)(F*1),I;C	4(J),O;A(O)(F*1),N;D	I,T;A	G,K;B	T,G;AJ	G,N;A	N,(F)(O*1);C	12(J),N;A(N)(F*1),T;C(I)(T*1),P;A	P,(F)(N*1);M	P,P;Ad	a8;C(T)(I*1),P;C-8(P),P;A	P,(F)(N*1);A(O)(F*1),N;C(T)(I*1),I;C	8(I),I;D	I,G;A	N,I;An	G,N;A	N,T;AJ	G,N;z	N,I;A	I,(F)(O*1);Q	R9B,I;L	I,$255;c	a6;C	8(J),I;A(I)(F*1),O;C	20(J),N;A(N)(F*1),P;n	O;A	O,O;A	P,X;AI(O)(X*1),G;B$4294967296,O;j	O,G;AE	a5;C	24(J),O;A(O)(F*1),X;L	X,G;AM	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	K,92a;A	T,88a;A	I,84a;A	N,80a;A	P,68a;A	O,76a;C(X)(X*1),F;L	F,G;BE	F,G;L	G,$1024;A$1024,F;BI	F,G;A	G,64a;A$1,J;B E,(g);B J,8a;A G,16a;R ·gcasmFwdFn30193(SB);D 24a,E
B	m+0(FP),F
B	32(F),I;M	E,E;c	a4;A	E,60a;A	80a,N;A(N)(I*1),O;M	O,O;c	a1;B	I,96a
A	l0+8(FP),N
S$16,N;A(N)(I*1),G;A	E,J;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB)
B	m+0(FP),F
B	96a,I;a1:
A	l0+8(FP),G
S$16,G;A	G,72a;A(G)(I*1),J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;A	76a,G;A	64a,I;A	I,(F)(G*1);A	72a,G;A	60a,I;A	I,(F)(G*1)
A	l0+8(FP),J
A	84a,I;A	80a,N;A	88a,T;A	92a,K;A	68a,P;a2:A	T,G;t$256,T;M	T,T;c	a3;M	P,P;c	a3;C	16(J),O;A(F)(O*1),O;C(O)(P*1),O;C-1(O),O;A	O,O;Q(F)(O*1),X;n	X;w	R12B,(F)(O*1);a3:A(F)(I*1),O;M	O,O;Ad	a9;M	T,T;A$-1,O;A$0,T;AC	T,O;U	aa;a4:
A	l0+8(FP),G
S$28,G;A$1,(I)(G*1);A	92a,K;U	a8;a5:C	28(J),G;A$1,(F)(G*1);U	a8;a6:C	8(J),G;n(F)(G*1);U	a8;a7:A	G,K;a8:A	K,E
A E,r0+24(FP)
d
a9:S$16,J;A(F)(J*1),J;S	P,J;A	J,J;w	CL,(F)(J*1);C	1(P),G;A	G,(F)(N*1);U	a8;aa:C	16(J),T;A(F)(T*1),T;S	P,T;A	T,T;w	DIB,(F)(T*1);A(F)(I*1),T;C-1(T),X;A	X,(F)(I*1);n	P;L	T,$1;AU	aa;U	a9

TEXT ·Fn30162(SB),$128-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	12(J),I;A	I,108a;A(I)(F*1),O;S$-8,O;Aj	O;D	O,G;A$1,O;AJ	G,O;a0:A	J,N;A(F)(N*1),T;An$1,T;A	T,(F)(N*1);L	T,$126;AU	a7;B	·_consts+1776(SB),K;S	K,T;Q(T)(F*1),T;A	T,(F)(N*1);C	4(J),N;A(F)(N*1),T;S	T,T;A	T,(F)(N*1);A(F)(I*1),T;C	1(T),K;A	K,(F)(I*1);M	T,T;Ak	a7;C-7(T),K;A	K,(F)(I*1);A(F)(N*1),K;S$9,T;D	T,G;A	K,T;An	G,K;A	K,P;AJ	G,K;z	K,T;A	T,(F)(N*1);Q	R11B,N;L	N,$255;c	a6;C	8(J),N;A(F)(N*1),T;C	20(J),K;A(F)(K*1),X;n	T;A	T,T;A	X,Z;AI(Z)(T*1),G;B$4294967296,T;j	T,G;AZ	a1;C	28(J),N;A$1,(F)(N*1);U	a7;a1:C	24(J),Z;A(F)(Z*1),Y;L	Y,G;AM	a4;A	P,104a;A	N,100a;A	K,96a;A	X,84a;A	Z,92a;A	O,60a;C(Y)(Y*1),F;L	F,G;BE	F,G;L	G,$1024;A$1024,F;BI	F,G;A	G,76a;A$1,J;B E,(g);B J,8a;A G,16a;R ·gcasmFwdFn30193(SB);D 24a,E
B	m+0(FP),F
B	32(F),I;M	E,E;V	a2
A	l0+8(FP),O
C	28(O),N;A$1,(I)(N*1);B	F,E;A	O,J;A	60a,O;B	I,F;A	108a,I;U	a7;a2:A	E,72a;A	96a,N;A(N)(I*1),O;M	O,O;c	a3;B	I,112a
A	l0+8(FP),N
S$16,N;A(N)(I*1),G;A	E,J;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB)
B	m+0(FP),F
B	112a,I;a3:
A	l0+8(FP),G
S$16,G;A	G,88a;A(G)(I*1),J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	92a,G;A	76a,I;A	I,(F)(G*1);A	88a,G;A	72a,I;A	I,(F)(G*1)
A	l0+8(FP),J
A	108a,I;A	60a,O;A	100a,N;B$4294967296,T;A	96a,K;A	104a,P;A	84a,X;a4:A	P,Z;t$256,P;M	P,P;c	a5;M	X,X;c	a5;C	16(J),Y;A(F)(Y*1),Y;C(Y)(X*1),Y;C-1(Y),Y;A	Y,Y;Q(F)(Y*1),G;n	G;w	CL,(F)(Y*1);a5:A(F)(N*1),Y;M	Y,Y;Ad	ai;M	P,P;A$-1,P;A$0,Y;AC	Y,P;U	aj;a6:C	8(J),N;n(F)(N*1);a7:r$1,O;M	O,O;V	a0;A$-8,(F)(I*1);C	4(J),I;A(F)(I*1),O;A	O,N;An$8,O;A	O,T;AJ$8,O;z	O,N;A	N,(F)(I*1);Q	R9B,I;L	I,$255;c	ad;C	8(J),I;A(F)(I*1),O;C	20(J),N;A(F)(N*1),K;n	O;A	O,O;A	K,P;AI(P)(O*1),G;B$4294967296,O;j	O,G;AE	ac;C	24(J),O;A(F)(O*1),P;L	P,G;AM	a9;A	T,104a;A	I,108a;A	N,100a;A	K,80a;A	O,96a;C(P)(P*1),F;L	F,G;BE	F,G;L	G,$1024;A$1024,F;BI	F,G;A	G,68a;A$1,J;B E,(g);B J,8a;A G,16a;R ·gcasmFwdFn30193(SB);D 24a,E
B	m+0(FP),F
B	32(F),I;M	E,E;c	ab;A	E,64a;A	100a,N;A(N)(I*1),O;M	O,O;c	a8;B	I,112a
A	l0+8(FP),N
S$16,N;A(N)(I*1),G;A	E,J;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB)
B	m+0(FP),F
B	112a,I;a8:
A	l0+8(FP),G
S$16,G;A	G,92a;A(G)(I*1),J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;A	96a,G;A	68a,I;A	I,(F)(G*1);A	92a,G;A	64a,I;A	I,(F)(G*1)
A	l0+8(FP),J
A	108a,I;A	100a,N;A	104a,T;A	80a,K;a9:A	T,E;t$256,T;M	T,T;c	aa;M	K,K;c	aa;C	16(J),G;A(F)(G*1),G;C(G)(K*1),G;C-1(G),G;A	G,G;Q(F)(G*1),O;n	O;w	DIB,(F)(G*1);aa:A(F)(I*1),G;M	G,G;Ad	af;M	T,T;A$-1,G;A$0,O;AC	O,G;U	ah;ab:
A	l0+8(FP),E
S$28,E;A$1,(I)(E*1);U	ae;ac:C	28(J),E;A$1,(F)(E*1);U	ae;ad:C	8(J),E;n(F)(E*1);ae:
d
af:C	16(J),G;A(F)(G*1),G;S	K,G;A	G,G;w	AL,(F)(G*1);C	1(K),E;A	E,(F)(N*1);U	ae;ag:A	T,K;ah:C	16(J),O;A(F)(O*1),O;S	K,O;A	O,O;w	CL,(F)(O*1);A(F)(I*1),O;C-1(O),T;A	T,(F)(I*1);C	1(K),T;L	O,$1;AU	ag;A	T,K;U	af;ai:C	16(J),N;A(F)(N*1),N;S	X,N;A	N,N;w	R13B,(F)(N*1);C	1(X),N;A	N,(F)(K*1);U	a7;aj:C	16(J),G;A(F)(G*1),G;S	X,G;A	G,G;w	R11B,(F)(G*1);A(F)(N*1),G;C-1(G),E;A	E,(F)(N*1);n	X;L	G,$1;AU	aj
B	m+0(FP),E
U	ai

TEXT ·Fn30788(SB),$48-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	ab;a0:C-16(T),I;B	32(E),N;A	I,80(E);M	J,J;V	a1;W	F,F;W	G,G;U	a6;a1:C	92(J),I;A(I)(N*1),I;M	I,I;V	a2;W	F,F;W	G,G;U	a6;a2:C	16(J),K;A(K)(N*1),P;M	P,P;V	a3;W	F,F;W	G,G;U	a6;a3:
B	E,m+0(FP)
A	O,l2+16(FP)
A	T,36a;A	I,24a;A	K,32a;C-4(T),P;A	P,28a;A	G,(N)(P*1);U	a5;a4:B	I,E;A	24a,I;A	36a,T;A	N,K;A	28a,P;B	O,N
A	l2+16(FP),O
a5:C	12(I),X;A(X)(N*1),X;S$16,X;k	X,N;D(N),N;B	64(E),X;j	X,N;AE	aa;B	56(E),X;AA$4,N;B(X)(N*1),Z;B	8(X)(N*1),F;B	Ty7(SB),J;j	Z,J;V	a9;B(F),O;C-4(T),G;A	I,J;R	O
B	m+0(FP),I
L	40(I),$0;V	a8;B	32(I),O;A	32a,N;A(N)(O*1),T;L	T,E;AE	a4;A	28a,G;A(G)(O*1),G;M	E,E;A$0,F;AC	G,F;A	36a,T;A	E,G;B	O,N;B	I,E
A	l2+16(FP),O
a6:M	O,O;c	a7;A	O,J;A	G,(N)(J*1);a7:A	T,80(E);A	F,E
A E,r0+24(FP)
d
a8:W	E,E
A E,r0+24(FP)
d
a9:B	Z,E;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:U	ab

TEXT ·Fn3083(SB),$56-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	8(J),F;C	4(J),I;A(G)(I*1),I;A(F)(G*1),F;M	I,I;c	a0;A	F,40a;A	J,I;A(I)(G*1),I;A	I,32a;A	F,J;W	O,O;U	a3;a0:A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;V	a1
d
a1:
d
a2:S$12,F;a3:A	F,N;A(N)(G*1),N;M	N,N;c	a5;C	4(N),T;A(T)(G*1),T;AQ$6,T;AR	a5;A	N,K;A(K)(G*1),P;C-1(P),X;A	X,(G)(K*1);L	P,$1;V	a5;A	F,44a;A	O,36a;AQ$7,T;AM	a4;A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	44a,F;A	40a,J;A	32a,I;A	36a,O;U	a5;a4:A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),G;A	44a,F;A	40a,J;A	32a,I;A	36a,O;a5:n	O;L	I,O;AM	a2;A	J,F;U	a0

TEXT ·Fn31021(SB),$32-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	a9;a0:B	32(E),I;C-32(N),O;A	O,80(E);C	760(J),O;A(O)(I*1),O;C	1188(O),N;C(G)(G*1),T;S(I)(N*1),T;A	T,N;f(I)(N*1),J;L	J,$65535;V	a1;W	G,G;U	a5;a1:L	J,$391;AR	a3;C-391(J),G;C	1356(O),F;A(I)(F*1),F;L	F,G;AZ	a2;W	G,G;U	a5;a2:C	1360(O),G;A(G)(I*1),G;C(G)(J*4),G;C-1564(G),G;A	G,G;A(I)(G*1),G;U	a5;a3:S$3080,O;A(O)(I*1),O;M	O,O;V	a4;W	G,G;U	a5;a4:S$20,O;k	O,I;D(I),I;B	64(E),O;j	O,I;AE	a8;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty5(SB),I;j	N,I;V	a7
B	E,m+0(FP)
B(F),G;R	G
B	m+0(FP),G
L	40(G),$0;V	a6;A	E,F;B	G,E;A	F,G;a5:S$32,80(E);A	G,E
A E,r0+16(FP)
d
a6:W	E,E
A E,r0+16(FP)
d
a7:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:AP	E,E;U	a9

TEXT ·Fn31066(SB),$40-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
A	80(E),N;A	96(E),T;A	N,K;z	T,N;L	N,$65536;AK	a0;R Hp7(SB);U	ab;a0:B	32(E),N;C-32(K),T;A	T,80(E);C	600(J),T;A(T)(N*1),T;M	T,T;V	a1;A$11,G;U	a6;a1:
B	E,m+0(FP)
C	9(J),K;Q(K)(N*1),K;AQ$0,K;AR	a2;C	760(J),K;A(K)(N*1),K;M	K,K;c	a2;C	32(K),P;Q(P)(N*1),P;M	P,P;c	a2;S$3116,K;f(N)(K*1),K;M	K,K;c	a2;A	T,P;k	P,N;D(N),N;B	64(E),P;j	P,N;AE	aa;B	56(E),P;AA$4,N;B(N)(P*1),X;B	8(N)(P*1),F;B	Ty7(SB),N;j	X,N;V	a9
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	T,28a;B(F),I;A	K,G;R	I
B	m+0(FP),I
L	40(I),$0;V	a3;M	E,E;V	a5;B	32(I),N;B	I,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),O
A	28a,T;a2:S$16,T;k	T,N;D(N),N;B	64(E),T;j	T,N;AE	a8;B	56(E),T;AA$4,N;B(N)(T*1),K;B	8(N)(T*1),F;B	Ty4(SB),N;j	K,N;V	a7;B(F),N;R	N
B	m+0(FP),N
L	40(N),$0;c	a4;a3:W	E,E
A E,r0+24(FP)
d
a4:B	N,I;a5:A	E,G;B	I,E;a6:S$32,80(E);A	G,E
A E,r0+24(FP)
d
a7:B	K,E;B	N,J;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	X,E;B	N,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:U	ab

TEXT ·Fn31070(SB),$88-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),F;A	96(E),I;A	F,N;z	I,F;L	F,$65536;AK	a0;R Hp7(SB);U	ag;a0:B	32(E),F;C-32(N),I;A	I,80(E);C	760(J),I;C	8(J),N;Q(F)(N*1),N;A(I)(F*1),I;AQ$3,N;AM	a8;C	580(J),N;A(F)(N*1),N;M	N,N;c	a8
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,68a;C	96(J),N;A(N)(F*1),N;S$4,N;A(N)(F*1),N;M	N,N;V	a1;W	G,G;U	a6;a1:C	16(N),T;A(T)(F*1),T;M	T,T;V	a2;W	G,G;U	a6;a2:A	N,76a;A	T,64a;C	20(N),O;U	a4;a3:
B	m+0(FP),E
B	32(E),T;A	F,O;B	T,F;a4:A	O,72a;A	O,I;A(I)(F*1),I;A	I,60a;A	I,I;A(I)(F*1),I;S$8,I;A(I)(F*1),J;A$8482298,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E;M	E,E;c	a5;A	72a,F;S$4,F;A	64a,I;A	76a,N;C(N)(I*4),T;C	20(T),T;L	T,F;AZ	a3
B	m+0(FP),E
W	G,G;U	a6;a5:
B	m+0(FP),E
A	60a,G;a6:A	G,J;A$8936335,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn30793(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	ab;B	32(F),I;M	E,E;V	a7;B	F,E;B	I,F;A	68a,I;U	a8;a7:A	E,O;A(O)(I*1),O;M	O,O;V	aa;B	F,E;B	I,F;A	68a,I;a8:M	I,I;V	a9;W	G,G;U	ad;a9:C	1348(I),G;A(F)(G*1),G;U	ad;aa:B	64(F),I;D	O,O;j	I,O;AE	af;B	56(F),I;AA$4,O;B(I)(O*1),E;B	8(I)(O*1),I;B	Ty5(SB),J;j	E,J;V	ae;B(I),G;B	F,E
A	l0+8(FP),J
B	I,F;s$-32;R	G;s$32
B	m+0(FP),G
L	40(G),$0;c	ac;ab:W	E,E
A E,r0+16(FP)
d
ac:A	E,F;B	G,E;A	F,G;ad:S$32,80(E);A	G,E
A E,r0+16(FP)
d
ae:B	Ty2(SB),G;R	Tsig(SB);af:R	Tbnd(SB);ag:U	ag

TEXT ·Fn31073(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	96(E),I;A	F,N;z	I,F;L	F,$65536;AK	a0;R Hp7(SB);U	ag;a0:B	32(E),F;C-32(N),I;A	I,80(E);C	12(J),I;A(I)(F*1),I;L	I,$25728240;V	a1;A$150,G;U	ad;a1:L	I,$25728280;V	a2;A$150,G;U	ad;a2:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	J,I;A(I)(F*1),I;S$96,I;A(I)(F*1),I;S$4,I;A(I)(F*1),I;M	I,I;V	a3;W	F,F;U	a8;a3:C	16(I),N;A(N)(F*1),N;M	N,N;V	a4;W	F,F;U	a8;a4:A	I,68a;A	N,60a;C	20(I),O;U	a6;a5:
B	m+0(FP),E
B	32(E),T;A	F,O;B	T,F;a6:A	O,64a;A	O,I;A(I)(F*1),I;A	I,56a;A	I,I;A(I)(F*1),I;S$8,I;A(I)(F*1),J;A$8482298,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E;M	E,E;c	a7;A	64a,F;S$4,F;A	60a,I;A	68a,N;C(N)(I*4),T;C	20(T),T;L	T,F;AZ	a5
B	m+0(FP),E
W	F,F;U	a8;a7:
B	m+0(FP),E
A	56a,F;a8:A	F,J;A$8559672,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn30793(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	ab;M	E,E;V	a9;B	F,E;W	G,G;U	ad;a9:B	32(F),I;A	E,O;A(O)(I*1),I;M	I,I;V	aa;B	F,E;W	G,G;U	ad;aa:B	64(F),O;D	I,I;j	O,I;AE	af;B	56(F),O;AA$4,I;B(O)(I*1),E;B	8(O)(I*1),I;B	Ty7(SB),J;j	E,J;V	ae;B(I),O;B	F,E
A	l0+8(FP),J
A	l1+12(FP),G
B	I,F;s$-32;R	O;s$32
B	m+0(FP),I
L	40(I),$0;c	ac;ab:W	E,E
A E,r0+16(FP)
d
ac:A	E,G;B	I,E;ad:S$32,80(E);A	G,E
A E,r0+16(FP)
d
ae:B	Ty2(SB),G;R	Tsig(SB);af:R	Tbnd(SB);ag:U	ag

TEXT ·Fn31206(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	168(G),I;A(I)(F*1),O;C	4(J),N;L	O,N;AM	a0;A	I,36a;A	G,J;A$8,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn30746(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	36a,I;a0:C	3(J),O;Q(O)(F*1),O;C	2(J),N;Q(N)(F*1),N;AJ$8,N;Aa	N,O;C(O)(J*1),N;A(F)(I*1),I;L	I,N;BD	SIB;Q	SIB,I;L	O,$261;Ar	DIB;Q	DIB,O;M	I,O;V	a1;A	G,J;A$8,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn30746(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
a1:C	172(G),I;A(I)(F*1),I;M	I,I;c	a3;W	I,I;U	a5;a2:W	E,E
A E,r0+16(FP)
d
a3:W	E,E
A E,r0+16(FP)
d
a4:n	I;a5:C	180(G),O;C(I)(J*1),N;C	6(N),N;A	N,N;Q(N)(F*1),N;A(O)(F*1),O;L	O,N;AZ	a6;A	I,32a;A	G,J;A$16,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn30746(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	32a,I;a6:L	I,$255;V	a4;U	a3

TEXT ·Fn3132(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	80(E),F;A	F,60a;C-16(F),I;A	I,64a;A	I,80(E);S$-4,F;A	F,68a;A$0,(G)(F*1);W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;Q(F)(T*1),T;B	·_consts+304(SB),K;A(K)(F*1),K;A	60a,P;C-12(P),X;A	K,(F)(X*1);A	64a,I;A	I,K;S$-4,P;A	P,(F)(K*1);C	16(N),F;L	T,$8;A$0,G;Ac	F,G;A$9242667,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:L	E,$-1;c	a2;B	32(F),E;A	68a,G;A(E)(G*1),G;A(G)(E*1),G;S$-12,G;A	G,G;k	E,G;D(G),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a2:A	60a,E;A	E,80(F)
d

TEXT ·Fn31370(SB),$48-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);A	G,J;A	O,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn31362(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a0;M	E,E;V	a1;B	32(F),G
A	l1+12(FP),F
C	24(F),J;A(J)(G*1),J;M	J,J;Ad	a1;S$28,F
A	l2+16(FP),I
C	4(I),O;S$8,I;A(F)(G*1),F;A(O)(G*1),O;A(I)(G*1),I;A	F,N;U	a3;a0:W	E,E
A E,r0+24(FP)
d
a1:
A E,r0+24(FP)
d
a2:S$8,O;n	I;a3:C	16(F),T;A	T,T;B(G)(T*1),T;A	O,K;B	T,(G)(K*1);A	F,T;f(G)(T*1),T;A	I,K;S$40,F;C(J)(J*4),P;C(N)(P*8),P;M$2,T;A$1,X;A$2,Z;AC	Z,X;M$1,T;A$0,T;AC	T,X;w	R12B,(G)(K*1);L	P,F;AZ	a2;U	a1

TEXT ·Fn31438(SB),$40-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),G;B	G,24a;A	J,E;A$-4,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E
A	l1+12(FP),G
M	G,G;c	a0
A	l3+20(FP),F
A	F,J;S$4,F;B	24a,I;A(I)(J*1),J;A(I)(F*1),F
A	l2+16(FP),O
U	a2;a0:
d
a1:v	G;S$6,O;a2:C	2(O),N;f(N)(I*1),T;M	T,T;c	a3;C	4(O),T;Q(I)(T*1),T;W	K,K;U	a5;a3:L	G,$1;V	a1;U	a0;a4:A	F,K;A	X,F;a5:A	O,P;f(I)(P*1),P;A	F,X;q	E,F;S	J,F;S	K,P;r$2,P;S	P,F;A	F,F;Q(I)(F*1),P;C	8(T),Z;r$4,Z;S	Z,P;A	P,Z;r$8,P;z	P,Z;w	R13B,(I)(F*1);C	1(K),F;f(N)(I*1),K;L	K,F;AZ	a4;A	X,F;U	a3

TEXT ·Fn31474(SB),$48-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);A	G,J;A$9089443,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E;M	E,E;V	a1
B	m+0(FP),G
B	32(G),G
A	l2+16(FP),F
A	F,F;A(G)(F*1),F;C-33(F),J;L	J,$-31;AM	a0;A$6,E
A E,r0+24(FP)
d
a0:
A	l0+8(FP),J
S$64,J;A	F,(G)(J*1);W	E,E
A E,r0+24(FP)
d
a1:
B	m+0(FP),E
A	l1+12(FP),J
A$8750367,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E;M	E,E;c	a4
B	m+0(FP),E
A	l1+12(FP),J
A$8424742,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E;M	E,E;c	a3
B	m+0(FP),E
A	l1+12(FP),J
A$8559698,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E;M	E,E;c	a2;A$12,E
A E,r0+24(FP)
d
a2:
B	m+0(FP),G
B	32(G),G
A	l2+16(FP),F
A	F,F;Q(G)(F*1),F
A	l0+8(FP),J
S$70,J;w	DL,(G)(J*1);W	E,E
A E,r0+24(FP)
d
a3:
B	m+0(FP),G
B	32(G),G
A	l2+16(FP),F
A	F,F;A(F)(G*1),F
A	l0+8(FP),J
S$69,J;k	J,G;M	F,F;AW(G);W	E,E
A E,r0+24(FP)
d
a4:
B	m+0(FP),G
B	32(G),G
A	l2+16(FP),F
A	F,F;A(F)(G*1),F
A	l0+8(FP),J
S$68,J;k	J,G;M	F,F;AW(G);W	E,E
A E,r0+24(FP)
d

TEXT ·Fn3150(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;k	·_consts+312(SB),F;A(F),F;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11547(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),G
A	l1+12(FP),F
A	F,F;B	F,56a;A(F)(G*1),G;A	G,44a;B E,(g);R ·gcasmFwdFn11445(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a0;A	44a,F;S$-8,F;B	32(G),I;A	F,F;B	F,48a;A	E,(I)(F*1);A	E,J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn13459(SB)
B	m+0(FP),G
L	40(G),$0;c	a1;a0:
d
a1:B	32(G),E;B	48a,G;A(G)(E*1),F;S$48,F
A	l0+8(FP),J
A	J,(E)(F*1);A(G)(E*1),F;S$56,F;A$13,(E)(F*1);A(G)(E*1),F;C	112(F),J;A$2320,(E)(J*1);C	72(F),J;B$0,(E)(J*1);C	64(F),J;A$21339216,(E)(J*1);B	56a,J;A(J)(E*1),J;A	J,I;n(E)(I*1);C	104(F),I;A$776,(E)(I*1);S$96,F;A	J,(E)(F*1);A(G)(E*1),G;S$88,G;A$0,(E)(G*1)
d

TEXT ·Fn31527(SB),$56-12
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	a7;a0:B	32(E),I;C-32(N),O;A	O,80(E);A	J,O;C	8(J),N;A(N)(I*1),N;A(O)(I*1),O;M	N,N;c	a1;C	16(J),T;A(T)(I*1),T;C	16(T),K;A(K)(I*1),K;C	124(N),P;A	K,(I)(P*1);C	8(T),K;B(K)(I*1),K;C	116(N),P;B	K,(I)(P*1);A	T,T;B(T)(I*1),T;S$108,N;B	T,(I)(N*1);a1:C	1512(J),N;A(N)(I*1),N;M	N,N;c	a3;C	1508(J),T;B	64(E),K;D	N,N;A(T)(I*1),J;j	K,N;AE	a6;B	56(E),I;AA$4,N;B(I)(N*1),K;B	8(I)(N*1),F;B	Ty6(SB),I;j	K,I;V	a5
B	E,m+0(FP)
A	O,40a;A	T,44a;B(F),G;s$-16;R	G;s$16
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F;A	44a,I;A(I)(F*1),G;A	40a,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn30730(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;B	32(F),E;A	44a,G;A$0,(E)(G*1);U	a4;a2:
d
a3:B	E,F;a4:S$32,80(F)
d
a5:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:AP	E,E;U	a7

TEXT ·Fn31544(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	12(J),I;A(I)(F*1),I;C	22(I),N;f(N)(F*1),N;C	58(I),T;f(T)(F*1),T;C	4(I),K;A(F)(K*1),K;C(N)(T*1),N;C	1(N),N;L	K,N;AM	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,J;A$1,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn30733(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;V	a2;B	32(F),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
a0:C	20(J),I;S$65,J;Q(F)(J*1),J;A(I)(F*1),I;M	J,J;c	a1;C	4(I),J;A(F)(J*1),J;C	2(I),N;f(F)(N*1),N;C(J)(N*8),T;C(J)(N*8),J;C	4(J),J;A	J,J;An$10,O;A	O,(F)(J*1);A	T,J;An$10,G;A	G,(F)(J*1);C	8(I),G;A(G)(F*1),G;S	N,G;A	G,G;w$1,(F)(G*1);a1:C	2(I),G;f(F)(G*1),J;n	J;u	J,(F)(G*1);W	E,E;a2:
A E,r0+24(FP)
d
a3:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn3155(SB),$64-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),G;A	96(E),F;A	G,I;z	F,G;L	G,$65536;AK	a0;R Hp7(SB);U	a9;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
C-32(I),G;A	G,80(E);W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),G
A	l0+8(FP),F
C	28(F),I;A(G)(I*1),I;M	I,I;c	a1;B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;U	a6;a1:S$16,F;A(F)(G*1),J;A	J,52a;S$-16,J;A	J,48a;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),I;A	52a,N;S$-8,N;A	N,N;A(N)(I*1),J;M	J,J;c	a3;C	64(J),N;A(N)(I*1),N;S$20,N;A(N)(I*1),I;M	I,I;c	a2;B	64(E),O;D	I,I;j	O,I;AE	a8;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty6(SB),I;j	N,I;V	a7;B(F),G;s$-24;R	G;s$24
B	m+0(FP),G
L	40(G),$0;V	a4;U	a6;a2:A	48a,J;A$16,G;A$9032104,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn3102(SB)
B	m+0(FP),F
L	40(F),$0;V	a4;B	F,G;U	a6;a3:W	J,J;A$8641336,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;c	a5;a4:
d
a5:B	F,G;a6:S$32,80(G)
d
a7:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:U	a9

TEXT ·Fn31581(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);L	G,$255;AZ	a1;B	32(E),I;C	604(J),O;A(O)(I*1),O;C	24(O),N;C(G)(G*1),T;S(I)(N*1),T;A	T,N;S$20,O;k	I,O;D(O),O;B	64(E),T;f(I)(N*1),I;j	T,O;AE	a7;B	56(E),N;AA$4,O;B(N)(O*1),T;B	8(N)(O*1),F;B	Ty5(SB),O;j	T,O;V	a6
B	E,m+0(FP)
A	J,l0+8(FP)
B(F),G;A	I,J;s$-24;R	G;s$24
B	m+0(FP),G
L	40(G),$0;V	a0;B	32(G),F
A	l0+8(FP),I
C	584(I),O;A(O)(F*1),O;M	O,O;c	a1;A	E,52a;A	O,48a;S$580,I;A(I)(F*1),I;W	J,J;U	a3;a0:W	E,E
A E,r0+16(FP)
d
a1:A$-1,E
A E,r0+16(FP)
d
a2:S$4,I;A	N,J;a3:A	I,N;A(F)(N*1),N;M	N,N;c	a4;A	N,T;Q(T)(F*1),T;A	E,K;Q(K)(F*1),K;L	K,T;V	a4;A	I,56a;A	J,60a;A	N,J;A	E,F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E;M	E,E;c	a5
B	m+0(FP),E
B	32(E),F;A	52a,E
B	m+0(FP),G
A	60a,J;A	56a,I;A	48a,O;a4:C	1(J),N;L	O,N;V	a2;U	a1;a5:A	60a,E
A E,r0+16(FP)
d
a6:B	T,E;B	O,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);AP	E,E

TEXT ·Fn31599(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,I;A(I)(F*1),I;A	G,O;A(O)(F*1),O;L	O,I;Ak	a1;AU	a0;M	I,I;Ad	a2;S$12,J;A(J)(F*1),J;S$12,G;A(G)(F*1),G;C(J)(I*4),J;C-4(J),J;C(G)(I*4),G;C-4(G),G;U	a4;a0:A$-1,E
A E,r0+16(FP)
d
a1:A$1,E
A E,r0+16(FP)
d
a2:W	E,E
A E,r0+16(FP)
d
a3:v	I;S$-4,J;S$-4,G;a4:A	J,O;A(O)(F*1),O;A	G,N;A(N)(F*1),N;L	N,O;AR	a6;AZ	a5;L	I,$1;V	a3;U	a2;a5:A$-1,E
A E,r0+16(FP)
d
a6:A$1,E
A E,r0+16(FP)
d

TEXT ·Fn31629(SB),$88-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),J;A	J,68a;S$-16,J;A	J,64a;A	J,80(E);B E,(g);A J,8a;R ·gcasmFwdFn31608(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a8;M	E,E;V	a2;B	32(G),F
A	l1+12(FP),N
A	N,T;B	T,72a;A(T)(F*1),K;M	K,K;V	a0;W	F,F;U	a4;a0:C	12(N),P;A(F)(P*1),P;C(P)(K*4),P;C-4(P),P;A	P,P;A(P)(F*1),F;Aw$28,K,K;M	F,F;c	a1;A	F,F;AI(F)(F*1),F;AI	1(F),F;BSRQ	F,F;k$-32,F;NEGQ	F;z	F,K;C	4(K),F;U	a4;a1:C-28(K),F;U	a4;a2:A	68a,F;A	F,80(G)
A E,r0+24(FP)
d
a3:B	F,G;A	56a,F;a4:A	F,56a;B	G,E
A	l0+8(FP),J
A	F,G;A	64a,O;A	J,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn31603(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a8;M	E,E;V	a9;B	F,E;A	64a,J
A	l2+16(FP),G
A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn31618(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a8;M	E,E;V	a9;B	F,E
A	l0+8(FP),J
A	64a,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn31625(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a8;M	E,E;V	a9;B	32(F),I
A	l0+8(FP),O
A	O,N;A(N)(I*1),N;B	72a,T;A(I)(T*1),K;L	K,N;Ak	a6;AU	a5;M	N,N;Ad	ab;C	12(O),K;A(K)(I*1),K
A	l1+12(FP),G
C	12(G),P;A(I)(P*1),P;C(K)(N*4),K;C-4(K),K;C(P)(N*4),P;C-4(P),P;U	ad;a5:A$-1,E;U	a7;a6:A$1,E;a7:L	E,$-1;c	aa;B	F,E;A	O,J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn31639(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a8;M	E,E;c	a3;U	a9;a8:W	E,E
A E,r0+24(FP)
d
a9:A	E,60a;B	F,E;A	64a,J;B E,(g);A J,8a;R ·gcasmFwdFn31597(SB)
B	m+0(FP),G
L	40(G),$0;V	a8;A	60a,E;U	a2;aa:W	E,E;U	a9;ab:W	E,E;U	a7;ac:v	N;S$-4,K;S$-4,P;ad:A	K,X;A(X)(I*1),X;A	P,Z;A(Z)(I*1),Z;L	Z,X;AR	af;AZ	ae;L	N,$1;V	ac;U	ab;ae:A$-1,E;U	a7;af:A$1,E;U	a7

TEXT ·Fn31645(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;C-16(I),O;A	O,80(E);A	G,G;A(F)(G*1),O;M	O,O;Ad	a0;W	G,G;U	a6;a0:C	101(J),O;A	O,O;k	F,O;AB(O),O;C	119(J),N;A	N,N;k	F,N;AB(N),N;L	N,O;A$19,O;A$1,N;Au	N,O;L	O,$19;V	a2;C	119(J),G;k	F,G;AB(G),G;M	G,G;AU	a1;A$1970,G;U	a6;a1:C	80(J),G;A(G)(F*1),G;U	a6;a2:C	101(J),O;k	F,O;AB(O),O;M	O,O;AU	a3;A$2513,J;U	a4;a3:S$8,J;A(J)(F*1),J;a4:C-4(I),O;A	J,(F)(O*1);C-543(J),N;C-4(I),T;A	T,T;A	N,(F)(T*1);L	J,N;SETGT	BL;Q	BL,J;W$1,J;M	J,J;c	a5;A$1,(F)(G*1);W	G,G;U	a6;a5:A(O)(F*1),G;a6:A	I,80(E);A	G,E
A E,r0+16(FP)
d

TEXT ·Fn31699(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),E;A	O,G;A(E)(G*1),G;M	G,G;AU	a0;C	102(J),G;w$1,(E)(G*1);C	123(J),G;w$1,(E)(G*1);C	105(J),G;u$257,(E)(G*1);C	119(J),G;w$1,(E)(G*1);C	100(J),G;u$257,(E)(G*1);C	156(J),G;k	E,G;AB(G),G;C	12(J),F;A	G,(E)(F*1);C	96(J),F;A	G,(E)(F*1);C	157(J),G;k	E,G;AB(G),G;C	24(J),F;A	G,(E)(F*1);C	158(J),G;k	E,G;Af(G),G;C	28(J),F;A	G,(E)(F*1);C	152(J),G;A(E)(G*1),G;C	80(J),F;A	G,(E)(F*1);C	4(J),F;C-1(G),I;Aj	I;S$8,J;M	G,G;SETGT	DIB;BB	G,I;Q	DIB,G;A	G,(E)(F*1);A	I,(E)(J*1);a0:
d

TEXT ·Fn31814(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	G,G;A(F)(G*1),I;M	I,I;Ad	a0;W	E,E;U	a8;a0:C	101(J),I;A	I,I;k	F,I;AB(I),I;C	119(J),O;A	O,O;k	F,O;AB(O),O;L	O,I;A$19,I;A$1,O;Au	O,I;L	I,$19;V	a2;C	119(J),G;k	F,G;AB(G),G;M	G,G;AU	a1;A$1,E;U	a8;a1:C	80(J),G;A(G)(F*1),E
A E,r0+16(FP)
d
a2:C	100(J),I;k	F,I;AB(I),I;M	I,I;Ad	a5;C	4(J),I;A(I)(F*1),I;M	I,I;V	a4;C	101(J),G;k	F,G;AB(G),G;M	G,G;AU	a3;W	E,E;U	a8;a3:C	8(J),G;A(F)(G*1),E;v	E;Aj	E
A E,r0+16(FP)
d
a4:L	I,$1;V	a7;a5:C	101(J),G;k	F,G;AB(G),G;M	G,G;AU	a6;A$1,E;U	a8;a6:C	8(J),G;A(F)(G*1),E
A E,r0+16(FP)
d
a7:A$1,(F)(G*1);W	E,E;a8:
A E,r0+16(FP)
d

TEXT ·Fn31911(SB),$56-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);S$648,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
S$584,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
S$520,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
S$456,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
S$372,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
S$300,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
S$236,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
S$172,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
S$108,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),I
A	l0+8(FP),J
C	32(J),O;A(O)(I*1),O;M	O,O;c	a0;A	O,N;A(N)(I*1),N;S$4,N;k	N,I;D(I),I;B	64(E),N;j	N,I;AE	a4;B	56(E),N;AA$4,I;B(N)(I*1),T;B	8(N)(I*1),F;B	Ty6(SB),I;j	T,I;V	a3;B(F),G;A	O,J;s$-24;R	G;s$24
B	m+0(FP),E
L	40(E),$0;V	a1
A	l0+8(FP),J
a0:S$12,J;B E,(g);A J,8a;R ·gcasmFwdFn32298(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:
d
a3:B	T,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a4:R	Tbnd(SB);AP	E,E

TEXT ·Fn32048(SB),$80-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	G,N;A(F)(N*1),T;M	T,T;AU	a0
B	E,m+0(FP)
B	N,64a;U	a2;a0:Ah	X0,X0
y X0,r0+16(FP)
d
a1:A	60a,J;S$8,J;B	F,E;B	N,F;B	64a,N;a2:C	24(J),T;A(T)(F*1),T;L	T,$6;V	a5;C	8(J),T;A(F)(T*1),J;M	J,J;c	a4;A	J,60a;A$26254212,G;A$25852228,O;W	I,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn15043(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),N;M	E,E;V	a1;B	N,F;B	64a,N;U	a7;a3:Ah	X0,X0
y X0,r0+16(FP)
d
a4:A$7,(F)(N*1);Ah	X0,X0
y X0,r0+16(FP)
d
a5:L	T,$1;c	a8;L	T,$2;c	a6;L	T,$5;V	a7;a6:C	8(J),E;B(F)(E*1),E;Ah	X0,X0;Az	E,X0
y X0,r0+16(FP)
d
a7:A$3,(F)(N*1);U	a0;a8:C	8(J),E;y(F)(E*1),X0
y X0,r0+16(FP)
d

TEXT ·Fn3207(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	80(E),F;A	F,60a;C-16(F),I;A	I,64a;A	I,80(E);S$-4,F;A	F,68a;A$0,(G)(F*1);W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;Q(F)(T*1),T;B	·_consts+320(SB),K;A(K)(F*1),K;A	60a,P;C-12(P),X;A	K,(F)(X*1);A	64a,I;A	I,K;S$-4,P;A	P,(F)(K*1);C	16(N),F;L	T,$8;A$0,G;Ac	F,G;A$9242667,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:L	E,$-1;c	a2;B	32(F),E;A	68a,G;A(E)(G*1),G;A(G)(E*1),G;S$-28,G;A	G,G;k	E,G;D(G),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a2:A	60a,E;A	E,80(F)
d

TEXT ·Fn32255(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	a7;a0:
B	E,m+0(FP)
B	32(E),I;C-32(T),N;A	N,80(E);A	O,N;A(I)(N*1),T;M	T,T;AU	a2;C	4(G),T;A(T)(I*1),T;M	T,T;c	a1;A	T,N;A(I)(N*1),N;S$8,N;k	N,I;D(I),I;B	64(E),N;j	N,I;AE	a6;B	56(E),N;AA$4,I;B(N)(I*1),K;B	8(N)(I*1),F;B	Ty0(SB),I;j	K,I;V	a5;B(F),I;A	T,G;s$-16;R	I;s$16
B	m+0(FP),I
L	40(I),$0;V	a4;U	a3;a1:C	4(J),F;u$2,(I)(F*1);A	J,F;A$26254004,(I)(F*1);S$8,G;A(I)(G*1),G;A	G,(I)(N*1);B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;B	G,I;U	a3;a2:C	4(J),G;u$2,(I)(G*1);A	J,G;A$26254004,(I)(G*1);B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;B	G,I;a3:S$32,80(I)
d
a4:
d
a5:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn32256(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	a7;a0:
B	E,m+0(FP)
B	32(E),I;C-32(T),N;A	N,80(E);A	O,N;A(I)(N*1),T;M	T,T;AU	a2;C	4(G),T;A(T)(I*1),T;M	T,T;c	a1;A	T,N;A(I)(N*1),N;S$12,N;k	N,I;D(I),I;B	64(E),N;j	N,I;AE	a6;B	56(E),N;AA$4,I;B(N)(I*1),K;B	8(N)(I*1),F;B	Ty0(SB),I;j	K,I;V	a5;B(F),I;A	T,G;s$-16;R	I;s$16
B	m+0(FP),I
L	40(I),$0;V	a4;U	a3;a1:C	4(J),F;u$2,(I)(F*1);A	J,F;A$26254004,(I)(F*1);S$8,G;A(G)(I*1),G;A	G,(I)(N*1);B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;B	G,I;U	a3;a2:C	4(J),G;u$2,(I)(G*1);A	J,G;A$26254004,(I)(G*1);B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;B	G,I;a3:S$32,80(I)
d
a4:
d
a5:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn32334(SB),$112-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),F;A	80(E),K;C-16(K),X;A	X,80(E);A	N,Z;A(Z)(F*1),Y;M	Y,Y;AU	a1;C	24(G),Y;A(Y)(F*1),Y;L	Y,$4;c	a0;A$1,(F)(Z*1);U	a1;a0:
B	E,m+0(FP)
A	O,l2+16(FP)
A	K,100a;C	12(G),Z;A(Z)(F*1),T;C	8(G),Z;A(Z)(F*1),Z;C-4(K),Y;A	O,(F)(Y*1);C-8(K),Y;A$26254056,(F)(Y*1);C-12(K),Y;A$0,(F)(Y*1);A	X,Y;C-8(K),G;A	G,(F)(Y*1);A	N,48a;W	G,G;A	G,O;A	G,N;A	X,K;A	I,P;A	Z,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;A 48a,X;A X,40a;R ·gcasmFwdFn32333(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;B	F,E
A	l2+16(FP),O
A	100a,K;a1:A	K,80(E);A	O,E
A E,r0+32(FP)
d
a2:W	E,E
A E,r0+32(FP)
d

TEXT ·Fn32511(SB),$40-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	4(J),I;A	G,(F)(I*1);A	J,I;A$25856816,(F)(I*1);A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$64,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
z$-128,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$192,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$256,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$320,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$384,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$448,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$512,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$576,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$640,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a0
A	l1+12(FP),J
S$704,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),G
L	40(G),$0;c	a1;a0:W	E,E
A E,r0+16(FP)
d
a1:
A	l0+8(FP),E
A E,r0+16(FP)
d

TEXT ·Fn32546(SB),$80-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;A	80(E),N;A	N,60a;C-32(N),T;A	T,80(E);C	8(G),T;Q(T)(F*1),T;M	T,T;c	a6
A	J,l0+8(FP)
A	I,l3+20(FP)
C-4(N),T;A	T,68a;A$0,(F)(T*1);C-16(N),K;B$0,(F)(K*1);C	4(O),K;Q(K)(F*1),K;M	K,K;c	a2;L	K,$1;c	a1;L	K,$2;c	a0;R Hp7(SB);U	a9;a0:C	28(O),K;A(K)(F*1),K;S$4,K;A(K)(F*1),F;M	F,F;A$9844351,K;AC	F,K;U	a4;a1:C	19(O),F;U	a3;a2:A$9844351,F;a3:A	F,K;a4:C-16(N),G;A	G,64a;C-4(N),I;A	K,J;A$4,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn35198(SB);D 24a,E
B	m+0(FP),E
L	40(E),$0;V	a8;B	32(E),F;A	68a,I;A(F)(I*1),I;M	I,I;AU	a5;A	60a,G;C-20(G),I;A	I,68a;A	64a,N;A	N,(F)(I*1);S$-20,G
A	l0+8(FP),J
A	l3+20(FP),O
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn31827(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a8;B	32(F),E;A	68a,G;A(G)(E*1),G;A	60a,J;C-24(J),I;A	G,(E)(I*1);U	a7;a5:
A	l0+8(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn31830(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a8;B	G,F;A	60a,J;U	a7;a6:S$12,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn31828(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a8;A	60a,J;a7:A	J,80(F)
d
a8:
d
a9:U	a9

TEXT ·Fn32585(SB),$120-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
A	80(E),F;A	F,96a;S$-64,F;A	F,108a;A	F,80(E);C	4(J),F;A	G,J;A	O,G;A	F,O;A	N,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn32080(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;B	32(F),X
A	l0+8(FP),O
C	268(O),Z;Q(X)(Z*1),Z;L	Z,$1;V	a0;A	E,104a;A	96a,Z;S$-60,Z;u$2,(X)(Z*1);A	108a,I;A	I,Z;A$26254004,(X)(Z*1)
A	l2+16(FP),X
C(X)(E*1),G
A	l3+20(FP),X
C(X)(E*1),O;B	F,E
A	l1+12(FP),J
W	N,N;A	N,T;A	N,K
A	l4+24(FP),P
B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn32079(SB);D 40a,E
B	m+0(FP),F
L	40(F),$0;V	a1;A	E,92a;B	F,E;A	108a,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a1;A	104a,F;A	92a,N;S	N,F
A	l0+8(FP),O
A	F,E
B	m+0(FP),F
a0:A	E,100a
A	l3+20(FP),N
C(E)(N*1),G;S$136,O;B	F,E
A	l1+12(FP),J
A	l4+24(FP),I
B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn32080(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a2;a1:W	E,E
A E,r0+32(FP)
d
a2:A	96a,G;A	G,80(F);A	100a,G;S	G,E
A E,r0+32(FP)
d

TEXT ·Fn32669(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);A	O,F;t$1536,O;L	O,$1536;V	a0;A$384,F;U	a5;a0:AQ$10,F;AM	a1;A$224,F;U	a5;a1:A	F,N;t$768,F;L	F,$768;V	a2;A$368,F;U	a5;a2:AQ$9,N;AM	a3;A$376,F;U	a4;a3:A$216,F;a4:AQ$8,N;AM	a5;A$208,F;a5:B	32(E),N;C(F)(G*1),T;C(F)(G*1),F;C	4(F),F;A	F,F;A(F)(N*1),I;A	T,F;A(F)(N*1),O;L	O,I;c	a7
B	E,m+0(FP)
S$4,G;z	O,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn35519(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a6
d
a6:
d
a7:C	4(J),E;u$2,(N)(E*1);A	J,E;A$26254004,(N)(E*1)
d

TEXT ·Fn32720(SB),$88-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(J),I;A$0,(F)(I*1);C	4(J),O;u$0,(F)(O*1);A	J,N;A$0,(F)(N*1);L	G,J;c	ag;C	8(G),T;A(T)(F*1),T;A	T,(F)(I*1);A	G,K;A(F)(K*1),P;M	P,P;c	ag;M	T,T;AU	ag
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,60a;A	O,56a;B	N,72a;B	K,64a;S$4,G;A	G,52a;k	F,G;Af(G),J;n	J;B E,(g);A J,8a;R ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	ad;B	32(G),F;B	72a,I;A	E,(F)(I*1);M	E,E;c	ac;A	52a,I;f(F)(I*1),I;A	56a,N;u	I,(F)(N*1);Af	I,I;B	64a,N;A(N)(F*1),N;A	E,T;W	N,E;C	1(I),K;M$3,E;V	ak;L	I,$-1;AW	R11B;Q	R11B,P;M$3,N;V	a0;A	K,I;A	N,K;A	T,E;A	P,T;A	E,P;U	a8;a0:L	I,$-1;V	a1;A	K,I;A	N,K;A	T,E;A	P,T;A	E,P;U	a8;a1:A	N,P;Q(P)(F*1),P;A	T,X;w	R11B,(F)(X*1);M	P,P;c	ab;C	1(N),K;C	1(T),P;M$3,K;c	a2;M	I,I;V	a3;a2:M	I,I;AW	R9B;Q	R9B,T;U	a8;a3:A	K,K;Q(K)(F*1),K;A	P,X;w	R10B,(F)(X*1);M	K,K;c	ae;C	2(N),K;C	2(T),P;C-1(I),X;M$3,K;c	a4;L	I,$1;V	a5;a4:L	I,$1;AW	SIB;Q	SIB,I;A	I,T;A	X,I;U	a8;a5:A	K,K;Q(K)(F*1),K;A	P,Z;w	R10B,(F)(Z*1);M	K,K;c	aa;C	3(N),K;C	3(T),P;C-2(I),X;M$3,K;c	a6;L	I,$2;V	a7;a6:L	I,$2;AW	SIB;Q	SIB,I;A	I,T;A	X,I;U	a8;a7:A	K,K;Q(K)(F*1),K;A	P,Z;w	R10B,(F)(Z*1);M	K,K;c	a9;C-3(I),K;C	4(T),E;S$4,N;L	I,$3;AW	SIB;Q	SIB,P;A	P,T;A	E,P;A	K,I;A	N,K;a8:M	T,T;c	ah;A	K,N;Q(F)(N*1),N;M	N,N;c	ae;L	I,$4;AM	aj;A	P,T;A	K,N;A	I,K;U	ak;a9:A	X,I;U	ae;aa:A	X,I;U	ae;ab:A	K,I;A	T,P;U	ae;ac:A	60a,G;A$7,(F)(G*1)
A	l0+8(FP),E
A E,r0+16(FP)
d
ad:W	E,E
A E,r0+16(FP)
d
ae:M	I,I;V	af
A	l0+8(FP),J
U	ag;af:B	G,E;A	P,J;W	G,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB)
A	l0+8(FP),J
ag:A	J,E
A E,r0+16(FP)
d
ah:W	I,I;U	ae;ai:A	T,K;A	N,P;aj:A	K,N;A(N)(F*1),N;C-16843008(N),T;Aj	T;Aa	N,T;t$-2139062144,T;L	T,$-2139062144;V	al;A	P,T;A	N,(F)(T*1);S$-4,I;C	4(P),N;C	4(K),T;L	I,$3;AZ	ai;A	I,K;A	T,E;A	N,T;A	E,N;ak:M	K,K;V	an;A	T,P;U	ah;al:A	P,T;A	K,N;A	I,K;U	an;am:v	K;n	N;A	I,T;an:A	N,I;Q(I)(F*1),I;A	T,P;w	SIB,(F)(P*1);M	I,I;c	ao;C	1(T),I;L	K,$1;V	am;A	I,P;U	ah;ao:A	K,I;A	T,P;U	ae

TEXT ·Fn32721(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);L	G,J;c	ag
B	E,m+0(FP)
B	32(E),F;C	4(J),I;A	I,60a;u$0,(F)(I*1);C	8(G),O;A(O)(F*1),N;C	8(J),T;A	T,56a;A	N,(F)(T*1);A	J,N;B	N,72a;A(N)(F*1),J;M	J,J;c	a0
A	G,l1+12(FP)
A	O,52a;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	ae;B	32(E),F;B	72a,G;A$0,(F)(G*1)
A	l1+12(FP),G
A	60a,I;A	52a,O;B	72a,N;A	56a,T;a0:A	G,K;A(F)(K*1),P;M	P,P;c	ag;A(F)(O*1),O;M	O,O;AU	ag;B	K,64a;S$4,G;A	G,52a;k	F,G;Af(G),J;n	J;B E,(g);A J,8a;R ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	ae;B	32(G),F;B	72a,I;A	E,(F)(I*1);M	E,E;c	ad;A	52a,I;f(F)(I*1),I;A	60a,N;u	I,(F)(N*1);Af	I,I;B	64a,N;A(N)(F*1),N;A	E,T;W	N,E;C	1(I),K;M$3,E;V	ak;L	I,$-1;AW	R11B;Q	R11B,P;M$3,N;V	a1;A	K,I;A	N,K;A	T,E;A	P,T;A	E,P;U	a9;a1:L	I,$-1;V	a2;A	K,I;A	N,K;A	T,E;A	P,T;A	E,P;U	a9;a2:A	N,P;Q(P)(F*1),P;A	T,X;w	R11B,(F)(X*1);M	P,P;c	ac;C	1(N),K;C	1(T),P;M$3,K;c	a3;M	I,I;V	a4;a3:M	I,I;AW	R9B;Q	R9B,T;U	a9;a4:A	K,K;Q(K)(F*1),K;A	P,X;w	R10B,(F)(X*1);M	K,K;c	af;C	2(N),K;C	2(T),P;C-1(I),X;M$3,K;c	a5;L	I,$1;V	a6;a5:L	I,$1;AW	SIB;Q	SIB,I;A	I,T;A	X,I;U	a9;a6:A	K,K;Q(K)(F*1),K;A	P,Z;w	R10B,(F)(Z*1);M	K,K;c	ab;C	3(N),K;C	3(T),P;C-2(I),X;M$3,K;c	a7;L	I,$2;V	a8;a7:L	I,$2;AW	SIB;Q	SIB,I;A	I,T;A	X,I;U	a9;a8:A	K,K;Q(K)(F*1),K;A	P,Z;w	R10B,(F)(Z*1);M	K,K;c	aa;C-3(I),K;C	4(T),E;S$4,N;L	I,$3;AW	SIB;Q	SIB,P;A	P,T;A	E,P;A	K,I;A	N,K;a9:M	T,T;c	ah;A	K,N;Q(F)(N*1),N;M	N,N;c	af;L	I,$4;AM	aj;A	P,T;A	K,N;A	I,K;U	ak;aa:A	X,I;U	af;ab:A	X,I;U	af;ac:A	K,I;A	T,P;U	af;ad:A	56a,E;A$7,(F)(E*1)
d
ae:
d
af:M	I,I;c	ag;B	G,E;A	P,J;W	G,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);ag:
d
ah:W	I,I;U	af;ai:A	T,K;A	N,P;aj:A	K,N;A(N)(F*1),N;C-16843008(N),T;Aj	T;Aa	N,T;t$-2139062144,T;L	T,$-2139062144;V	al;A	P,T;A	N,(F)(T*1);S$-4,I;C	4(P),N;C	4(K),T;L	I,$3;AZ	ai;A	I,K;A	T,E;A	N,T;A	E,N;ak:M	K,K;V	an;A	T,P;U	ah;al:A	P,T;A	K,N;A	I,K;U	an;am:v	K;n	N;A	I,T;an:A	N,I;Q(I)(F*1),I;A	T,P;w	SIB,(F)(P*1);M	I,I;c	ao;C	1(T),I;L	K,$1;V	am;A	I,P;U	ah;ao:A	K,I;A	T,P;U	af

TEXT ·Fn32992(SB),$136-60
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
y l3+24(FP),X0
y l4+32(FP),X1
D l5+40(FP),I
D l6+44(FP),N
D l7+48(FP),T
D l8+52(FP),K
A	80(E),F;A	F,124a;C-16(F),P;C	24(J),X;k	32(E),X;A	P,80(E);A(X),P;M	P,P;V	a0;B E,(g);A J,8a;A G,12a;A O,16a;y X0,24a;y X1,32a;A I,40a;A N,44a;A T,48a;A K,52a;R ·gcasmFwdFn32984(SB);D 56a,E
B	m+0(FP),F
L	40(F),$0;c	a4;U	a2;a0:
A	J,l0+8(FP)
A	O,l2+16(FP)
y	X0,l3+24(FP)
A	K,l8+52(FP)
A	P,J;W	I,I;AV	X1,X0;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;y X0,24a;A N,32a;A T,36a;A K,40a;R ·gcasmFwdFn33081(SB);D 48a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l2+16(FP),I
S$4,I;A(F)(I*1),I;M	I,I;V	a1;B	E,F;A$1,E;U	a4;a1:A	124a,G;C-4(G),I;A$0,(F)(I*1);S$-4,G
A	l8+52(FP),J
B E,(g);A J,8a;A G,12a;R ·Fn32048(SB);y 16a,X0
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),I
A	l0+8(FP),J
A	J,O;A(I)(O*1),O;S$44,O;k	O,I;D(I),I;B	64(E),O;j	O,I;AE	a6;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty11(SB),I;j	N,I;V	a5;B(F),G
y	l3+24(FP),X1
s$-64;R	G;s$64
B	m+0(FP),E
A	l8+52(FP),J
B E,(g);A J,8a;y X0,16a;R ·gcasmFwdFn32050(SB)
B	m+0(FP),G
L	40(G),$0;c	a3;a2:W	E,E
A E,r0+56(FP)
d
a3:B	G,F;A$1,E;a4:A	124a,G;A	G,80(F)
A E,r0+56(FP)
d
a5:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);AP	E,E

TEXT ·Fn33074(SB),$72-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),I;A	J,O;A(O)(I*1),J;M	J,J;c	a5
B	E,m+0(FP)
A	J,52a;C	80(J),O;A	O,60a;A(O)(I*1),N;C	84(J),T;A(T)(I*1),K;L	K,N;c	a1;M	K,K;c	a0;A	K,N;A(N)(I*1),N;S$4,N;k	N,I;D(I),I;B	64(E),N;j	N,I;AE	ab;B	56(E),N;AA$4,I;B(I)(N*1),P;B	8(I)(N*1),F;B	Ty6(SB),I;j	P,I;V	aa;A	T,56a;B(F),G;A	K,J;s$-24;R	G;s$24
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),I;A	60a,O;A(O)(I*1),N;A	52a,J;A	56a,T;a0:A$0,(I)(T*1);a1:M	N,N;c	a2;A	N,T;A(I)(T*1),T;S$4,T;k	T,I;D(I),I;B	64(E),T;j	T,I;AE	a9;B	56(E),T;AA$4,I;B(I)(T*1),K;B	8(I)(T*1),F;B	Ty6(SB),I;j	K,I;V	a8;B(F),G;A	N,J;s$-24;R	G;s$24
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),I;A	52a,J;A	60a,O;a2:A$0,(I)(O*1);C	92(J),O;A(O)(I*1),N;M	N,N;c	a3;A	N,T;A(I)(T*1),T;S$4,T;k	T,I;D(I),I;B	64(E),T;j	T,I;AE	a7;B	56(E),T;AA$4,I;B(I)(T*1),K;B	8(I)(T*1),F;B	Ty6(SB),I;j	K,I;V	a6;A	O,60a;B(F),G;A	N,J;s$-24;R	G;s$24
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),I;A	52a,J;A	60a,O;a3:A$0,(I)(O*1);S$16,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a4;A	52a,J;B E,(g);A J,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),G
L	40(G),$0;c	a5;a4:
d
a5:
d
a6:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	P,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);AP	E,E

TEXT ·Fn33114(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn33113(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a6;B	32(F),G
A	l1+12(FP),I
A	I,I;A(I)(G*1),O;M	O,O;Ad	a0;W	E,E;U	a8;a0:A	E,52a;B	I,64a;C	16(E),I;A(I)(G*1),G;A	G,48a;B	F,E;A$16,J;B E,(g);A J,8a;R ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a6;M	E,E;V	a2;B	32(G),F;B	64a,I;A(I)(F*1),O;M	O,O;Ad	a1;W	J,J;U	a5;a1:A$7,(F)(I*1);W	J,J;U	a5;a2:A	E,60a;A	E,J;B	G,E;A	48a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn33103(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),I;B	64a,O;A(O)(I*1),N;M	N,N;Ad	a3;B	E,G;A	60a,J;U	a5;a3:A	60a,J;C	12(J),N;A(N)(I*1),N;M	N,N;AU	a4;B	E,G;U	a5;a4:A	N,(I)(O*1);A	J,O;A(O)(I*1),O;S$4,O;k	O,I;D(I),I;B	64(E),O;j	O,I;AE	aa;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty6(SB),I;j	N,I;V	a9;B(F),G;s$-24;R	G;s$24
B	m+0(FP),E
L	40(E),$0;V	a6;B	E,G;W	J,J;a5:A	J,56a;B	G,E;A	52a,J;B E,(g);A J,8a;R ·gcasmFwdFn34825(SB)
B	m+0(FP),G
L	40(G),$0;c	a7;a6:W	E,E
A E,r0+16(FP)
d
a7:A	56a,E;a8:
A E,r0+16(FP)
d
a9:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);AP	E,E

TEXT ·Fn3313(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	80(E),F;A	F,60a;C-16(F),I;A	I,64a;A	I,80(E);S$-4,F;A	F,68a;A$0,(G)(F*1);W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;Q(F)(T*1),T;B	·_consts+328(SB),K;A(K)(F*1),K;A	60a,P;C-12(P),X;A	K,(F)(X*1);A	64a,I;A	I,K;S$-4,P;A	P,(F)(K*1);C	16(N),F;L	T,$8;A$0,G;Ac	F,G;A$9242667,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:L	E,$-1;c	a2;B	32(F),E;A	68a,G;A(E)(G*1),G;A(G)(E*1),G;S$-12,G;A	G,G;k	E,G;D(G),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a2:A	60a,E;A	E,80(F)
d

TEXT ·Fn33152(SB),$0-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),E;A	I,F;A(E)(F*1),I;M	I,I;AU	a5;S$16,J;A(E)(J*1),I;C	1(G),N;A	I,T;t$-769,I;L	N,$17;AU	a1;L	G,$-1;c	a0;L	G,$16;V	a2;A	I,(E)(J*1)
d
a0:t$768,O;Aa	I,O;A	O,(E)(J*1)
d
a1:L	G,$24;c	a4;L	G,$25;c	a3;a2:A$1,(E)(F*1);U	a5;a3:Aa$768,T;A	T,(E)(J*1)
d
a4:Aa$512,I;A	I,(E)(J*1)
d
a5:
d

TEXT ·Fn33287(SB),$72-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
A	80(E),F;A	96(E),N;A	F,T;z	N,F;L	F,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
A	T,60a;B	32(E),F;C-64(T),N;A	N,80(E);C	192(G),K;A(F)(K*1),P;M	P,P;c	a1
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
A	K,56a;A	N,J;A	O,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn35514(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a2;A	E,52a;B	32(F),G;A	56a,I;A(I)(G*1),G;A	G,48a;A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn35554(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),I;A	48a,J;A	J,O;A(O)(I*1),O;S$36,O;k	O,I;D(I),I;B	64(G),O;j	O,I;AE	a7;B	56(G),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty7(SB),I;j	N,I;V	a6;B(F),I;A	E,O;B	G,E;A	O,G;s$-24;R	I;s$24
B	m+0(FP),I
L	40(I),$0;V	a2;B	32(I),N
A	l1+12(FP),G
A	G,T;A(T)(N*1),T;S$168,T;k	T,N;D(N),N;B	64(I),T;j	T,N;AE	a5;B	56(I),T;AA$4,N;B(N)(T*1),K;B	8(N)(T*1),F;B	Ty12(SB),J;j	K,J;V	a4;B(F),N
A	l0+8(FP),J
A	E,O;B	I,E
A	l3+20(FP),I
s$-24;R	N;s$24
B	m+0(FP),E
L	40(E),$0;V	a2;A	52a,J;B E,(g);A J,8a;R ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a3;U	a2;a1:C	4(J),G;u$2,(F)(G*1);A	J,G;A$26254004,(F)(G*1);B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),G
L	40(G),$0;c	a3;a2:
d
a3:A	60a,E;A	E,80(G)
d
a4:B	K,E;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);a6:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn33323(SB),$136-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),G;A	96(E),F;A	G,I;z	F,G;L	G,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,100a;B	32(E),G;C-32(I),F;A	F,96a;A	F,80(E);C-4(I),F;A$0,(G)(F*1);A	80(E),J;A	J,88a;S$-16,J;A	J,92a;A	J,80(E);B E,(g);A J,8a;R ·gcasmFwdFn37732(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;B	F,120a;A	92a,I;A	I,I;B(I)(F*1),I;B	I,104a;A	88a,I;C-8(I),O;B(O)(F*1),E;A	I,80(G);A$1000,J;B E,(g);B J,8a;R ·gcasmH162(SB);B 16a,E;B	104a,G;Aq$1000,G,G
A	l0+8(FP),J
A	J,F;B	120a,I;A(F)(I*1),F;S$24,F;k	I,F;D(F),F
B	m+0(FP),I
B	64(I),O;k	E,G;j	O,F;AE	a7;B	56(I),T;AA$4,F;B(T)(F*1),E;B	8(T)(F*1),F;B	Ty13(SB),T;j	E,T;V	a6;B(F),T;A	100a,O;C-8(O),K;C-12(O),P;C-4(O),N;Ah	X0,X0;Az	G,X0;y	X0,112a;B	I,E;W	G,G;A	K,O;A	P,I;s$-48;R	T;s$48
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F;A	100a,O;C-12(O),T;A(T)(F*1),F;M	F,F;c	a1;A$1,G;U	a5;a1:C-24(O),F;C-28(O),I
A	l0+8(FP),J
y	112a,X0;W	G,G;A	F,O;A	96a,N;B E,(g);A J,8a;y X0,16a;A G,24a;A O,28a;A I,32a;A N,36a;R ·gcasmFwdFn33324(SB);D 40a,E
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:M	E,E;c	a4;B	32(F),G;A	96a,J;A	J,J;A(J)(G*1),J;S$72,J;A(J)(G*1),G;M	G,G;c	a4;B	F,E;A	100a,O;A$1,G;U	a5;a4:B	F,E;A	100a,O;W	G,G;a5:A	O,80(E);A	G,E
A E,r0+16(FP)
d
a6:B	T,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn33349(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	O,T;A(F)(T*1),T;M	T,T;AU	a4
B	E,m+0(FP)
A	G,l1+12(FP)
C	4(G),T;f(T)(F*1),K;A	K,P;t$30,K;C	100(J),X;C	160(J),Z;M$1,P;A$2,P;AC	P,K;u	K,(F)(T*1);f(X)(F*1),T;L	T,$31;AE	a1;C	164(J),T;f(T)(F*1),T;C	96(J),K;L	T,$32;AR	a0;C	224(J),T;A(F)(T*1),J;M	J,J;c	a0;A	G,I;A	O,N;A	Z,G;A	K,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn34831(SB)
B	m+0(FP),F
L	40(F),$0;V	a2
A	l1+12(FP),G
U	a4;a0:A	G,J;A	K,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn35515(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2
A	l1+12(FP),E
A E,r0+24(FP)
d
a1:A	G,J;A	Z,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn35515(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+24(FP)
d
a3:
A	l1+12(FP),E
A E,r0+24(FP)
d
a4:A	G,E
A E,r0+24(FP)
d

TEXT ·Fn33540(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	4(J),F;A(F)(G*1),F;A	J,I;A(G)(I*1),I;C	8(I),O;A(G)(O*1),O;C	4(I),N;k	G,N;Af(N),N;A	N,T;r$5,N;M	T,T;Au	O,N;L	F,N;AR	a0;A$65535,P;U	a3;a0:C	16(I),O;A(O)(G*1),O;AQ$1,T;AM	a1;C	6(I),K;U	a2;a1:A	O,K;a2:C(K)(F*2),K;A	K,K;f(K)(G*1),K;A	K,P;t$64512,K;L	K,$55296;V	a3;S$8,J;A(G)(J*1),J;C	1(F),K;L	J,K;AU	a4;a3:A	P,E;t$63488,P;L	P,$55296;A$-1,G;Ac	G,E
A E,r0+16(FP)
d
a4:L	F,N;AR	a5;A$65535,I;U	a8;a5:AQ$1,T;AM	a6;C	6(I),O;a6:C(O)(F*2),J;A	J,J;f(J)(G*1),J;A	J,I;t$63488,J;L	J,$55296;V	a8;AQ$10,I;AR	a7;L	N,K;c	a8;C(O)(F*2),F;C	2(F),F;A	F,F;f(F)(G*1),G;A	G,F;t$64512,G;L	G,$56320;V	a8;AJ$10,I;C(I)(F*1),G;C-56613888(G),G;U	a9;a7:M	F,F;Ad	a8;C(O)(F*2),F;C-2(F),F;A	F,F;f(F)(G*1),G;A	G,F;t$64512,G;L	G,$55296;V	a8;AJ$10,F;C(F)(I*1),J;C-56613888(J),J;A	J,I;a8:A	I,G;a9:A	G,E
A E,r0+16(FP)
d

TEXT ·Fn33687(SB),$72-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),N;C	24(J),T;w$0,(N)(T*1);C	20(J),T;A	T,52a;A(T)(N*1),K;M	K,K;V	a2
A	G,l1+12(FP)
A$24,J;B E,(g);A J,8a;R ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a6;M	E,E;V	a0;B	32(G),I
A	l3+20(FP),O
A	O,N;A(N)(I*1),T;M	T,T;AU	a1;A$7,(I)(N*1);U	a1;a0:A	E,48a;A	E,J;B	G,E
A	l3+20(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn35870(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),I;A	48a,E
B	m+0(FP),G
A	l3+20(FP),O
a1:A	52a,T;A	E,(I)(T*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
B	I,N;A	E,K
B	m+0(FP),E
A	l3+20(FP),I
a2:A	I,P;A(N)(P*1),X;M	X,X;AU	a3;B	P,56a;A	K,J;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn35878(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),I;B	56a,N;A(N)(I*1),N;M	N,N;Ad	a5
A	l0+8(FP),J
A	l2+16(FP),O
B	I,N;a3:C	28(J),I;A(I)(N*1),I;M	I,I;c	a4;B	64(E),N;D	I,I;j	N,I;AE	a9;B	56(E),N;AA$4,I;B(N)(I*1),T;B	8(N)(I*1),F;B	Ty6(SB),J;j	T,J;V	a8;B(F),G;A	O,J;s$-24;R	G;s$24
B	m+0(FP),G
L	40(G),$0;V	a6;a4:
d
a5:A	52a,F;A(F)(I*1),J
A	l2+16(FP),G
A	l3+20(FP),O
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn35878(SB)
B	m+0(FP),F
L	40(F),$0;c	a7;a6:
d
a7:
d
a8:B	T,E;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);AP	E,E

TEXT ·Fn3370(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	80(E),F;A	F,60a;C-16(F),I;A	I,64a;A	I,80(E);S$-4,F;A	F,68a;A$0,(G)(F*1);W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;Q(F)(T*1),T;B	·_consts+336(SB),K;A(K)(F*1),K;A	60a,P;C-12(P),X;A	K,(F)(X*1);A	64a,I;A	I,K;S$-4,P;A	P,(F)(K*1);C	16(N),F;L	T,$8;A$0,G;Ac	F,G;A$9242667,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:L	E,$-1;c	a2;B	32(F),E;A	68a,G;A(E)(G*1),G;A(G)(E*1),G;S$-12,G;A	G,G;k	E,G;D(G),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a2:A	60a,E;A	E,80(F)
d

TEXT ·Fn33710(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	G,G;k	32(E),G;L(G),$0;Ad	a0;W	E,E;U	a6;a0:
B	E,m+0(FP)
B E,(g);R ·gcasmFwdFn34201(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a1;A	E,44a;B	G,E;A$124,J;B E,(g);A J,8a;R ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:W	E,E
A E,r0+16(FP)
d
a2:B	32(G),G;A	44a,F;M	F,F;V	a4;M	E,E;V	a3;W	E,E;U	a6;a3:C	104(E),F;A$32,(G)(F*1);C	8(E),F;u$2,(G)(F*1);C	100(E),F;C	68(E),J;A	J,(G)(F*1);C	4(E),F;A$26254004,(G)(F*1);C	108(E),F;B$0,(G)(F*1);A	E,F;A$25886576,(G)(F*1);C	116(E),F;B$0,(G)(F*1)
A E,r0+16(FP)
d
a4:M	E,E;V	a5;W	E,E;U	a6;a5:C	104(E),J;A$32,(G)(J*1);C	8(E),J;u$2,(G)(J*1);C	100(E),J;C	68(E),I;A	I,(G)(J*1);C	4(E),J;A$26254004,(G)(J*1);A	E,J;C	120(E),I;A$0,(G)(I*1);C	116(E),I;A	F,(G)(I*1);C	112(E),I;A$0,(G)(I*1);A$25886576,(G)(J*1);S$4,F;A(G)(F*1),F;C	108(E),J;A	F,(G)(J*1);a6:
A E,r0+16(FP)
d

TEXT ·Fn33716(SB),$80-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),G;A	G,60a;S$-16,G;A	G,80(E);A	O,J;B E,(g);A J,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;A$28249164,J;B E,(g);A J,8a;R ·gcasmFwdFn35368(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;A	60a,O;C-4(O),I;A	I,68a;A$0,(F)(I*1);S$-4,O
A	l0+8(FP),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn33703(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;A	E,64a;B	32(F),G;B	·_consts+1792(SB),I;A(I)(G*1),J;A	68a,I;A(G)(I*1),G;A	G,68a;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn37808(SB);A	64a,G;M	G,G;V	a0
B	m+0(FP),F
A	60a,I;U	a5;a0:A	68a,F;M	F,F;Ad	a1
B	m+0(FP),F
A	60a,I;U	a5;a1:
B	m+0(FP),E
B	32(E),F;A	G,N;A(N)(F*1),N;M	N,N;V	a2;B	E,F;A	60a,I;U	a5;a2:A	60a,O;C-8(O),T;A	T,68a;A	N,(F)(T*1);S$-8,O
A	l2+16(FP),J
A$1,G;A$-1,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn35513(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+24(FP)
d
a4:B	32(F),G;A	68a,J;A(J)(G*1),J;A	60a,I;C-12(I),O;A	J,(G)(O*1);a5:A	I,80(F)
A	l2+16(FP),E
A E,r0+24(FP)
d

TEXT ·Fn33807(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	O,I;A(F)(I*1),O;M	O,O;AU	ac;C	20(G),O;Q(O)(F*1),O;M	O,O;V	a0;A$9844351,O;U	a2;a0:L	O,$1;V	a1;C	35(G),O;U	a2;a1:L	O,$2;V	ab;C	44(G),N;A(N)(F*1),N;S$4,N;A(N)(F*1),N;M	N,N;A$9844351,O;AC	N,O;a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	I,48a;C	4(J),N;Q(N)(F*1),N;M	N,N;c	a4;L	N,$1;c	a3;L	N,$2;V	ab;C	28(J),N;A(N)(F*1),N;S$4,N;A(N)(F*1),F;M	F,F;A$9844351,N;AC	F,N;U	a5;a3:C	19(J),N;U	a5;a4:A$9844351,N;a5:
B	E,m+0(FP)
A	O,J;A	N,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E;M	E,E;c	aa
B	m+0(FP),E
A$56,J;B E,(g);A J,8a;R ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a8;B	32(G),F;M	E,E;c	a7;A	E,44a;C	12(E),I;A$0,(F)(I*1);C	4(E),I;B$0,(F)(I*1);A	E,I;A$25875200,(F)(I*1)
A	l1+12(FP),I
S$52,I;C	16(E),J;A(I)(F*1),F;A	F,40a;B	G,E
A	l0+8(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn34402(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a8;B	32(E),G;A	44a,F;C	52(F),I;A	40a,O;A	O,(G)(I*1);M	O,O;c	a6;C	8(O),I;n(G)(I*1);a6:S$8,F;n(G)(F*1)
A	l1+12(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn34825(SB)
B	m+0(FP),G
L	40(G),$0;V	a8;A	44a,E
A E,r0+24(FP)
d
a7:B	48a,I;A$7,(F)(I*1);B	G,E
A	l1+12(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn34825(SB)
B	m+0(FP),G
L	40(G),$0;c	a9;a8:W	E,E
A E,r0+24(FP)
d
a9:W	E,E
A E,r0+24(FP)
d
aa:
A	l1+12(FP),E
A E,r0+24(FP)
d
ab:R Hp7(SB);U	ad;ac:A	G,E
A E,r0+24(FP)
d
ad:U	ad

TEXT ·Fn33911(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	G,G;A(G)(F*1),I;M	I,I;AU	a8;M	J,J;V	a0;A$1,E;U	a7;a0:C	4(J),I;A(I)(F*1),I;L	I,$944111087;c	a1;A$3,E;U	a7;a1:C	12(J),I;A(I)(F*1),I;M	I,I;c	a9;A	I,I;A(F)(I*1),I;M	I,I;V	a2;A$3,E;U	a7;a2:A	I,O;A(O)(F*1),O;L	O,$944111087;c	a3;A$3,E;U	a7;a3:C	4(I),O;Q(O)(F*1),O;L	O,$2;c	a4;A$3,E;U	a7;a4:C	5(I),O;Q(O)(F*1),O;M	O,O;c	a5;A$3,E;U	a7;a5:C	6(I),O;Q(O)(F*1),O;M	O,O;c	a6;A$3,E;U	a7;a6:S$7,I;Q(I)(F*1),I;M	I,I;c	a9;A$3,E;a7:A	E,(F)(G*1);a8:W	J,J;a9:A	J,E
A E,r0+16(FP)
d

TEXT ·Fn3395(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	80(E),F;A	F,60a;C-16(F),I;A	I,64a;A	I,80(E);S$-4,F;A	F,68a;A$0,(G)(F*1);W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;Q(F)(T*1),T;B	·_consts+344(SB),K;A(K)(F*1),K;A	60a,P;C-12(P),X;A	K,(F)(X*1);A	64a,I;A	I,K;S$-4,P;A	P,(F)(K*1);C	16(N),F;L	T,$8;A$0,G;Ac	F,G;A$9242667,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:L	E,$-1;c	a2;B	32(F),E;A	68a,G;A(E)(G*1),G;A(G)(E*1),G;S$-12,G;A	G,G;k	E,G;D(G),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a2:A	60a,E;A	E,80(F)
d

TEXT ·Fn3416(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;A	I,56a;C-16(I),N;A	N,80(E);C	28(J),T;A(T)(F*1),T;C	24(J),K;Q(F)(K*1),K;C-4(I),P;A	P,60a;A$0,(F)(P*1);B	·_consts+352(SB),P;A(P)(F*1),P;C-12(I),X;A	P,(F)(X*1);A	N,P;C-4(I),X;A	X,(F)(P*1);C	16(J),F;L	K,$8;A$0,G;Ac	F,G;A	T,J;A$9242667,O;A	N,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a0;B	32(F),E;A	60a,G;A(E)(G*1),G;A(G)(E*1),G;S$-28,G;A	G,G;k	E,G;D(G),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a0:A	56a,E;A	E,80(F)
d
a1:
d

TEXT ·Fn34170(SB),$56-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
A	80(E),N;A	96(E),T;A	N,K;z	T,N;B	32(E),T;L	N,$65536;AK	a0;R Hp7(SB);U	ab;a0:C-16(K),N;A	N,80(E);M	O,O;AK	a1;A$-1,G;U	a6;a1:L	I,O;AK	a2;A$-1,G;U	a6;a2:A	G,P;A(P)(T*1),P;S$32,P;k	P,T;D(T),T;B	64(E),P;j	P,T;AE	aa;B	56(E),P;AA$4,T;B(T)(P*1),X;B	8(T)(P*1),F;B	Ty5(SB),T;j	X,T;V	a9
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	I,l3+20(FP)
A	K,44a;A	N,36a;B(F),I;A	G,J;R	I
B	m+0(FP),G
L	40(G),$0;V	a4
A	l3+20(FP),T
L	E,T;AK	a3;B	G,E;A	44a,K;A$-1,G;U	a6;a3:B	32(G),K;A	44a,P;C-4(P),X;A	T,(K)(X*1);C-8(P),Z
A	l2+16(FP),Y
A	Y,(K)(Z*1);C-12(P),Z;A	T,(K)(Z*1);A	36a,O;A	O,T;A	Y,(K)(T*1)
A	l0+8(FP),J
A	J,T;A(T)(K*1),T;S$48,T;k	K,T;D(T),T;B	64(G),K;j	K,T;AE	a8;B	56(G),K;AA$4,T;B(T)(K*1),E;B	8(T)(K*1),F;B	Ty14(SB),T;j	E,T;V	a7;A	X,40a;B(F),T;B	G,E
A	l1+12(FP),G
W	I,I;A$1,N;R	T
B	m+0(FP),T
L	40(T),$0;c	a5;a4:W	E,E
A E,r0+24(FP)
d
a5:B	32(T),G;A	40a,F;A(F)(G*1),G;B	T,E;A	44a,K;a6:A	K,80(E);A	G,E
A E,r0+24(FP)
d
a7:B	T,J;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	X,E;B	T,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:AP	E,E;U	ab

TEXT ·Fn34176(SB),$40-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:B	32(E),I;C-32(T),N;A	N,80(E);A	G,N;A(N)(I*1),N;S$32,N;k	N,I;D(I),I;B	64(E),N;j	N,I;AE	a7;B	56(E),N;AA$4,I;B(I)(N*1),T;B	8(I)(N*1),F;B	Ty5(SB),I;j	T,I;V	a6
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
B(F),I;A	G,J;R	I
B	m+0(FP),G
L	40(G),$0;V	a1;B	32(G),T
A	l2+16(FP),O
A	O,K;A(K)(T*1),K;M	K,K;Ak	a3;C	8(O),P;A(P)(T*1),P;L	P,K;Ak	a3;C	12(O),K;A(K)(T*1),K;L	K,P;Ak	a3;C	4(O),P;A(P)(T*1),P;L	P,K;Ak	a3;L	E,P;Ak	a3
A	l0+8(FP),J
A	J,K;A(K)(T*1),K;S$48,K;k	K,T;D(T),T;B	64(G),K;j	K,T;AE	a5;B	56(G),K;AA$4,T;B(T)(K*1),E;B	8(T)(K*1),F;B	Ty14(SB),T;j	E,T;V	a4;B(F),T;B	G,E
A	l1+12(FP),G
W	I,I;A$1,N;R	T
B	m+0(FP),T
L	40(T),$0;c	a2;a1:
d
a2:B	T,G;a3:S$32,80(G)
d
a4:B	T,J;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);a6:B	T,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:AP	E,E;U	a8

TEXT ·Fn34234(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	4(J),I;A$0,(F)(I*1);C	8(J),I;B$0,(F)(I*1);C	16(J),I;B$0,(F)(I*1);C	24(J),I;B$0,(F)(I*1);C	32(J),I;A$0,(F)(I*1);A	J,I;A$25895464,(F)(I*1);A	G,G;A(F)(G*1),F;M	F,F;AU	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	G,40a;A$56,J;B E,(g);A J,8a;R ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2
A	l0+8(FP),F
C	8(F),J;B	32(G),G;M	E,E;V	a1;B	40a,I;A$7,(G)(I*1);A	J,J;A$0,(G)(J*1);A	F,J;a0:A	J,E
A E,r0+16(FP)
d
a1:C	8(E),I;u$0,(G)(I*1);C	52(E),I;A$0,(G)(I*1);C	4(E),I;A$40,(G)(I*1);A	E,I;C	9(E),O;A	O,(G)(I*1);A	J,J;A	E,(G)(J*1);A	F,E
A E,r0+16(FP)
d
a2:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn3428(SB),$80-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M	O,O;V	a1;B	32(E),F;A	G,I;A(I)(F*1),N;S$-32,N;A	N,N;A(F)(N*1),F;M	F,F;V	a0;W	J,J;A$9036625,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;W	E,E
A E,r0+24(FP)
d
a0:B	I,64a;B E,(g);R ·gcasmFwdFn11445(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a2;A	E,60a;A	E,J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn13459(SB)
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),G;B	64a,F;A(F)(G*1),F;A	F,J;n(G)(J*1);A	60a,E;C	112(E),J;A$2451,(G)(J*1);C	72(E),J;B$0,(G)(J*1);C	64(E),J;A$21351872,(G)(J*1);C	56(E),J;A$776,(G)(J*1);C	48(E),J;A	F,(G)(J*1);C	104(E),F;A$0,(G)(F*1);C	88(E),F;A$0,(G)(F*1)
A E,r0+24(FP)
d
a1:W	J,J;A$9029974,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a3;a2:W	E,E
A E,r0+24(FP)
d
a3:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn34407(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	4(G),I;Q(I)(F*1),I;M	I,I;V	a0;A$9844351,I;U	a2;a0:L	I,$1;V	a1;C	19(G),I;U	a2;a1:L	I,$2;V	a6;C	28(G),O;A(O)(F*1),O;S$4,O;A(O)(F*1),O;M	O,O;A$9844351,I;AC	O,I;a2:C	4(J),O;Q(O)(F*1),O;M	O,O;c	a4;L	O,$1;c	a3;L	O,$2;V	a6;C	28(J),O;A(O)(F*1),O;S$4,O;A(O)(F*1),F;M	F,F;A$9844351,O;AC	F,O;U	a5;a3:C	19(J),O;U	a5;a4:A$9844351,O;a5:A	I,J;A	O,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37990(SB);D 16a,E;M	E,E;Al	DL;Q	DL,E
A E,r0+16(FP)
d
a6:R Hp7(SB);a7:AP	E,E;U	a7

TEXT ·Fn34496(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;A(F)(G*1),I;M	I,I;AU	a5;B	·_consts+1800(SB),I;A(I)(G*1),I;L	I,$2;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	F,40a;A$28250084,J;B E,(g);A J,8a;R ·gcasmFwdFn35370(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;M	E,E;V	a1;B	32(G),G;B	40a,F;a0:B	·_consts+1808(SB),J;A(G)(J*1),J;M	J,J;Ad	a4;A	J,(G)(F*1);U	a4;a1:B	G,E
A	l0+8(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn34495(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),F;k	·_consts+1816(SB),F;A	E,(F);B	G,E;A$15,J;A$22369,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn34999(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;B	40a,F;A(F)(G*1),F;B	·_consts+1808(SB),I;A	F,(G)(I*1);A$28250084,J;B E,(g);A J,8a;R ·gcasmFwdFn35371(SB)
B	m+0(FP),G
L	40(G),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:B	32(G),G;a4:k	·_consts+1816(SB),G;A(G),G;U	a6;a5:W	G,G;a6:C	4(G),F;M	G,G;A$0,E;AC	F,E
A E,r0+16(FP)
d

TEXT ·Fn34497(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;A(F)(G*1),I;M	I,I;AU	a5;B	·_consts+1800(SB),I;A(I)(G*1),I;L	I,$2;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	F,40a;A$28250084,J;B E,(g);A J,8a;R ·gcasmFwdFn35370(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;M	E,E;V	a1;B	32(G),G;B	40a,F;a0:B	·_consts+1808(SB),J;A(G)(J*1),J;M	J,J;Ad	a4;A	J,(G)(F*1);U	a4;a1:B	G,E
A	l0+8(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn34495(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),F;k	·_consts+1816(SB),F;A	E,(F);B	G,E;A$15,J;A$22369,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn34999(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;B	40a,F;A(F)(G*1),F;B	·_consts+1808(SB),I;A	F,(G)(I*1);A$28250084,J;B E,(g);A J,8a;R ·gcasmFwdFn35371(SB)
B	m+0(FP),G
L	40(G),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:B	32(G),G;a4:k	·_consts+1816(SB),G;A(G),G;U	a6;a5:W	G,G;a6:C	16(G),F;M	G,G;A$0,E;AC	F,E
A E,r0+16(FP)
d

TEXT ·Fn34498(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;A(F)(G*1),I;M	I,I;AU	a5;B	·_consts+1800(SB),I;A(I)(G*1),I;L	I,$2;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	F,40a;A$28250084,J;B E,(g);A J,8a;R ·gcasmFwdFn35370(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;M	E,E;V	a1;B	32(G),G;B	40a,F;a0:B	·_consts+1808(SB),J;A(G)(J*1),J;M	J,J;Ad	a4;A	J,(G)(F*1);U	a4;a1:B	G,E
A	l0+8(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn34495(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),F;k	·_consts+1816(SB),F;A	E,(F);B	G,E;A$15,J;A$22369,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn34999(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;B	40a,F;A(F)(G*1),F;B	·_consts+1808(SB),I;A	F,(G)(I*1);A$28250084,J;B E,(g);A J,8a;R ·gcasmFwdFn35371(SB)
B	m+0(FP),G
L	40(G),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:B	32(G),G;a4:k	·_consts+1816(SB),G;A(G),G;U	a6;a5:W	G,G;a6:C	24(G),F;M	G,G;A$0,E;AC	F,E
A E,r0+16(FP)
d

TEXT ·Fn34581(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	G,G;Ad	a0;B	32(E),F;C	1(G),I;A	J,E;U	a2;a0:A	J,E
A E,r0+16(FP)
d
a1:S$2,J;a2:A	J,O;f(F)(O*1),O;L	O,$256;AR	a3;C-8234(O),N;f	N,N;L	N,$65508;AR	a0;S$-8208,O;f	O,O;L	O,$24;AM	a4;U	a0;a3:B	·_consts+1824(SB),N;S	N,O;Q(F)(O*1),O;AQ$2,O;AM	a0;a4:v	I;L	I,$1;AU	a1;C(E)(G*2),J;U	a0

TEXT ·Fn34606(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	a6;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),I;C-32(N),O;A	O,80(E);A	J,O;B	O,48a;A$25983160,(I)(O*1);C	764(J),N;A(N)(I*1),N;M	N,N;c	a1;A	N,T;A(T)(I*1),T;S$4,T;k	T,I;D(I),I;B	64(E),T;j	T,I;AE	a5;B	56(E),T;AA$4,I;B(T)(I*1),K;B	8(T)(I*1),F;B	Ty6(SB),I;j	K,I;V	a4;B(F),G;A	N,J;s$-24;R	G;s$24
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
a1:S$612,J;B E,(g);A J,8a;R ·gcasmFwdFn35414(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
S$460,J;B E,(g);A J,8a;R ·gcasmFwdFn35414(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
S$308,J;B E,(g);A J,8a;R ·gcasmFwdFn35414(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
S$156,J;B E,(g);A J,8a;R ·gcasmFwdFn35414(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),G;B	48a,F;A$25983124,(G)(F*1)
A	l0+8(FP),J
S$4,J;B E,(g);A J,8a;R ·gcasmFwdFn35414(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:S$32,80(G)
A	l0+8(FP),E
A E,r0+16(FP)
d
a4:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);a6:U	a6

TEXT ·Fn348(SB),$0-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),E;A	J,G;A(E)(G*1),F;U	a1;a0:S	J,F;A	F,(E)(G*1);a1:A	F,J;Q(J)(E*1),J;L	J,$193;AZ	a3;L	J,$9;V	a2;A$1,J;U	a0;a2:L	J,$32;V	a5;A$1,J;U	a0;a3:L	J,$194;c	a4;L	J,$226;V	a5;C	1(F),J;Q(E)(J*1),J;L	J,$128;V	a5;C	2(F),J;Q(J)(E*1),J;L	J,$175;V	a5;A$3,J;U	a0;a4:C	1(F),J;Q(E)(J*1),J;L	J,$160;V	a5;A$2,J;U	a0;a5:
d

TEXT ·Fn34871(SB),$40-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a8
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;A	J,F;A$0,(G)(F*1);C	44(J),F;A(F)(G*1),F;M	F,F;c	a0;A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),G
A	l0+8(FP),J
a0:C	48(J),F;A(F)(G*1),F;M	F,F;c	a1;A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),G
A	l0+8(FP),J
a1:C	52(J),F;A(F)(G*1),F;M	F,F;c	a2;A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),G
A	l0+8(FP),J
a2:C	56(J),F;A(F)(G*1),F;M	F,F;c	a3;A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),G
A	l0+8(FP),J
a3:C	60(J),F;A(F)(G*1),F;M	F,F;c	a4;A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),G
A	l0+8(FP),J
a4:C	64(J),F;A(F)(G*1),F;M	F,F;c	a5;A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	a7;B	32(E),G
A	l0+8(FP),J
a5:C	344(J),F;A(F)(G*1),G;M	G,G;c	a6;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	a7
A	l0+8(FP),J
a6:B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),G
L	40(G),$0;c	a8;a7:
d
a8:
d

TEXT ·Fn3499(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	80(E),F;A	F,60a;C-16(F),I;A	I,64a;A	I,80(E);S$-4,F;A	F,68a;A$0,(G)(F*1);W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;Q(F)(T*1),T;B	·_consts+360(SB),K;A(K)(F*1),K;A	60a,P;C-12(P),X;A	K,(F)(X*1);A	64a,I;A	I,K;S$-4,P;A	P,(F)(K*1);C	16(N),F;L	T,$8;A$0,G;Ac	F,G;A$9242667,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:L	E,$-1;c	a2;B	32(F),E;A	68a,G;A(E)(G*1),G;A(G)(E*1),G;S$-12,G;A	G,G;k	E,G;D(G),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a2:A	60a,E;A	E,80(F)
d

TEXT ·Fn35052(SB),$0-32
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
AD	AL,(E);L	N,$2;AU	aa;B	32(E),E;M	J,J;c	a0;M	N,N;V	aa;A	J,F;Q(F)(E*1),F;L	F,$105;V	aa;a0:A	T,F;A$0,(E)(F*1);C	4(G),J;A(J)(E*1),J;C	62(J),I;Q(I)(E*1),I;L	I,$1;V	a1;C	66(J),I;Q(I)(E*1),I;M	I,I;V	a2;a1:A$26227966,I;U	a3;a2:A$26227964,I;a3:C	16(G),O;C	20(G),N;A	O,O;A(N)(E*1),N;A(O)(E*1),T;L	G,$-24;c	a4;S$24,G;A	G,G;A(G)(E*1),K;M	K,K;V	a6;a4:L	T,N;AR	a5;A$1,N;U	a9;a5:A	I,G;f(E)(G*1),G;A	T,N;u	G,(E)(N*1);S$2,T;S$2,I;W	N,N;U	a9;a6:L	T,N;AM	a7;A	K,N;A$0,(E)(N*1);A	I,N;f(E)(N*1),N;A	T,P;u	N,(E)(P*1);S$4,K;S$2,T;S$2,I;W	N,N;U	a8;a7:A$1,N;a8:A	K,(E)(G*1);a9:A	T,(E)(O*1);M	N,N;Ad	aa;M	J,J;c	ab;C	65(J),G;w	R8B,(E)(G*1);A	N,G;t$7,N;S$116,J;M	N,N;V	ad;A	G,O;U	ae;aa:
d
ab:A$15,(E)(F*1);U	aa;ac:v	N;ad:A	I,O;f(E)(O*1),O;A	J,T;u	O,(E)(T*1);S$2,J;S$2,I;L	N,$1;V	ac;A	G,N;t$-8,N;A	G,O;A	N,G;ae:L	O,$8;AR	ab;S$8,G;U	ag;af:S$16,I;S$16,J;ag:A	I,O;f(E)(O*1),O;A	J,N;u	O,(E)(N*1);C	2(I),O;A	O,O;f(E)(O*1),O;C	2(J),N;A	N,N;u	O,(E)(N*1);C	4(I),O;A	O,O;f(E)(O*1),O;C	4(J),N;A	N,N;u	O,(E)(N*1);C	6(I),O;A	O,O;f(E)(O*1),O;C	6(J),N;A	N,N;u	O,(E)(N*1);C	8(I),O;A	O,O;f(E)(O*1),O;C	8(J),N;A	N,N;u	O,(E)(N*1);C	10(I),O;A	O,O;f(E)(O*1),O;C	10(J),N;A	N,N;u	O,(E)(N*1);C	12(I),O;A	O,O;f(E)(O*1),O;C	12(J),N;A	N,N;u	O,(E)(N*1);C	14(I),O;A	O,O;f(E)(O*1),O;C	14(J),N;A	N,N;u	O,(E)(N*1);S$-8,G;L	G,$8;AU	af;U	ab

TEXT ·Fn35143(SB),$0-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),E;C	8(J),F;A(F)(E*1),F;L	G,$2;Ak	a0;C	4(F),G;C	20(F),I;f(E)(G*1),G;A(E)(I*1),I;U	a1;a0:C	44(J),I;B$65535,(E)(I*1);C	44(F),I;A$0,(E)(I*1);A	F,I;u$-2,(E)(I*1);C	4(F),I;f(E)(I*1),I;C	8(F),O;u	I,(E)(O*1);C	20(F),O;A(E)(O*1),O;C	16(F),N;A	O,(E)(N*1);L	G,$1;c	a2;A	I,G;A	O,I;a1:C	12(F),O;A	I,(E)(O*1);C	2(F),I;u$0,(E)(I*1);S$56,J;A$0,(E)(J*1);C	24(F),J;u$1,(E)(J*1);S$6,F;u	G,(E)(F*1);a2:
d

TEXT ·Fn35172(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),E;C	24(J),F;A(F)(E*1),F;C	36(F),J;S$29,F;A(J)(E*1),J;Q(E)(F*1),F;A$-1024,I;U	a1;a0:S$16,I;S$4,G;A	O,F;a1:A	F,O;AJ$10,F;S	J,F;C(F)(I*1),N;C	1024(N),N;A	N,N;A(N)(E*1),N;A	G,T;k	E,T;C(F)(I*1),K;C	1028(K),K;A	K,K;C	1(G),P;A	P,P;k	E,P;C(F)(I*1),X;C	1032(X),X;A	X,X;C	2(G),Z;A	Z,Z;k	E,Z;C(F)(I*1),F;C	1036(F),F;A	F,F;C	3(G),Y;A	Y,Y;k	E,Y;M	N,N;BK(T);A(K)(E*1),N;M	N,N;BK(P);A(X)(E*1),N;M	N,N;BK(Z);A(F)(E*1),F;M	F,F;BK(Y);L	I,$-16;V	a0
d

TEXT ·Fn35267(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,J;A(J)(F*1),J;A	G,G;A(G)(F*1),G;L	G,J;c	a3;M	J,J;c	a2;M	G,G;c	a1;A	J,I;f(I)(F*1),I;M	I,I;c	a0;S$2,J;U	a7;a0:W	E,E;U	a5;a1:W	E,E;U	a4;a2:W	E,E;U	a4;a3:A$1,E
A E,r0+16(FP)
d
a4:
A E,r0+16(FP)
d
a5:A	G,G;f(G)(F*1),G;f	E,F;L	G,F;Al	CL;Q	CL,E;U	a4;a6:S$2,J;a7:A	G,O;f(O)(F*1),O;f	I,N;L	O,N;V	a8;A	J,I;f(I)(F*1),I;S$2,G;M	I,I;V	a6;W	E,E;U	a5;a8:A	I,E;U	a5

TEXT ·Fn35336(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	G,G;Ak	a0;B	32(E),F;U	a1;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),J
A	E,G;a1:L	G,$4;V	a2;W	E,E;U	a5;a2:W	E,E;a3:
A E,r0+16(FP)
d
a4:n	E;a5:C(E)(J*1),G;A	G,G;k	F,G;AB(G),G;t$223,G;S$-65,G;Q	CL,G;L	G,$26;AM	a6;L	E,$3;V	a4;L	G,$26;a6:AM	a2;A$1,E;U	a3

TEXT ·Fn3539(SB),$96-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);M	G,G;c	a3;B	32(E),F;C	8(G),K;Q(K)(F*1),K;L	K,$10;V	a0;A	G,P;A(P)(F*1),G;C	16(G),P;Q(P)(F*1),K;S$8,G;a0:Q	R10B,K;L	K,$4;c	a2;L	K,$6;V	a1;A	G,K;A(F)(K*1),G;W	O,O;A$1,N;W	T,T;B E,(g);A J,8a;A G,12a;B O,16a;A I,24a;A N,28a;A T,32a;R ·gcasmFwdFn3540(SB);D 40a,E
B	m+0(FP),F
L	40(F),$0;V	a4
A E,r0+24(FP)
d
a1:C	16(J),I;A(I)(F*1),I;S$4,I;A(I)(F*1),J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13877(SB)
B	m+0(FP),F
L	40(F),$0;V	a4;W	E,E
A E,r0+24(FP)
d
a2:A	G,K;B(F)(K*1),O;W	G,G;A$1,N;A	G,T;B E,(g);A J,8a;A G,12a;B O,16a;A I,24a;A N,28a;A T,32a;R ·gcasmFwdFn3540(SB);D 40a,E
B	m+0(FP),F
L	40(F),$0;V	a4
A E,r0+24(FP)
d
a3:W	J,J;A$8522079,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;c	a5;a4:W	E,E
A E,r0+24(FP)
d
a5:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn3545(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	80(E),F;A	F,60a;C-16(F),I;A	I,64a;A	I,80(E);S$-4,F;A	F,68a;A$0,(G)(F*1);W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),F
A	l0+8(FP),N
C	28(N),T;A(T)(F*1),J;C	24(N),T;Q(F)(T*1),T;B	·_consts+368(SB),K;A(K)(F*1),K;A	60a,P;C-12(P),X;A	K,(F)(X*1);A	64a,I;A	I,K;S$-4,P;A	P,(F)(K*1);C	16(N),F;L	T,$8;A$0,G;Ac	F,G;A$9242667,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:L	E,$-1;c	a2;B	32(F),E;A	68a,G;A(E)(G*1),G;A(G)(E*1),G;S$-12,G;A	G,G;k	E,G;D(G),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a2:A	60a,E;A	E,80(F)
d

TEXT ·Fn35591(SB),$40-12
H
B m+0(FP),E
B	32(E),G;k	·_consts+1832(SB),G;A(G),J;B E,(g);A J,8a;R ·gcasmFwdFn35230(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),G;B	·_consts+1832(SB),F;A$0,(G)(F*1);B	·_consts+1840(SB),F;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),G;B	·_consts+1840(SB),F;A$0,(G)(F*1);B	·_consts+1848(SB),F;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),E
L	40(E),$0;V	a0;B	32(E),G;B	·_consts+1848(SB),F;A$0,(G)(F*1);B	·_consts+1856(SB),F;A(G)(F*1),J;B E,(g);A J,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),G
L	40(G),$0;c	a1;a0:W	E,E
A E,r0+8(FP)
d
a1:B	32(G),G;B	·_consts+1864(SB),F;A$0,(G)(F*1);B	·_consts+1856(SB),F;A$0,(G)(F*1);B	·_consts+1872(SB),F;A$0,(G)(F*1);B	·_consts+1880(SB),F;A$0,(G)(F*1);B	·_consts+1888(SB),F;A$0,(G)(F*1);A$1,E
A E,r0+8(FP)
d

TEXT ·Fn35727(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	12(J),N;A(N)(F*1),T;M	T,T;V	a6
B	E,m+0(FP)
A	N,52a;C	44(J),T;A	T,48a;A(T)(F*1),K;M	K,K;V	a1
A	J,l0+8(FP)
A$64,J;B E,(g);A J,8a;R ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F;M	E,E;V	a0;A	48a,G;A$0,(F)(G*1);W	G,G;U	a5;a0:C	4(E),N;u$2,(F)(N*1);A	E,N;A$26254004,(F)(N*1);A	48a,N;A	E,(F)(N*1)
A	l0+8(FP),J
A	52a,N;A	48a,T;A	E,K;B	G,E;a1:C	4(J),P;C	4(K),X;Q(F)(X*1),Z;A(P)(F*1),I;AI(F)(X*1),P;AQ$0,Z;AM	a2;u$2,(F)(X*1);a2:C	8(K),N;A(N)(F*1),F;Af(P),O;A	O,N;r$5,N;M	O,O;Au	F,N;A	K,J;W	G,G;A	N,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn35557(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:B	32(F),F;A	48a,G;A(G)(F*1),G;a5:A	52a,J;A	G,(F)(J*1);U	a7;a6:A	T,G;a7:A	G,E
A E,r0+16(FP)
d

TEXT ·Fn3588(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),F
A	l0+8(FP),J
C	28(J),I;A(F)(I*1),I;L	I,$1;V	a3;C	56(J),I;Q(F)(I*1),I;S$48,J;L	I,$6;V	a0;A	J,G;A(F)(G*1),G;U	a1;a0:A	J,68a;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a5;M	E,E;c	a2;A	E,G;B	F,E;a1:C	20(G),J;B E,(g);A J,8a;R ·gcasmFwdFn34587(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a5;B	32(G),G
A	l1+12(FP),F
C	8(F),J;A$4,(G)(J*1);A	F,F;D	E,E;B	E,(G)(F*1)
d
a2:B	F,E;A$9,G;A$1,F;A$4,J;A	68a,I;U	a4;a3:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$1,G;W	F,F;W	J,J;W	I,I;a4:W	O,O;A	I,N;A	J,I;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;c	a6;a5:
d
a6:
d

TEXT ·Fn35949(SB),$56-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a0
B	E,m+0(FP)
B	32(E),F;A	J,I;A(I)(F*1),I;M	I,I;c	a1
A	J,l0+8(FP)
W	G,G;U	a4;a0:
d
a1:W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn36083(SB)
B	m+0(FP),F
L	40(F),$0;c	a0;a2:
d
a3:C	1(I),G;A	O,I;a4:A	G,32a;A	I,O;A(F)(O*1),O;M	O,O;c	a5;A	I,44a;C	4(I),N;U	a7;a5:A	I,J;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn36083(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F;A	32a,I
A	l0+8(FP),J
C(J)(I*4),O;C	4(O),O;A	O,O;A(O)(F*1),O;M	O,O;V	a3;U	a1;a6:C	4(I),N;A	32a,G
A	l0+8(FP),J
A	44a,I;a7:A	N,36a;C	16(O),T;Q(F)(T*1),T;AQ$5,T;AM	a8;A	O,40a;C	12(O),I;A(I)(F*1),J;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn36083(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;A	40a,O;a8:A	O,J;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn36083(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F;A	36a,I;A	I,O;A(O)(F*1),O;M	O,O;V	a6;A	44a,I;U	a5

TEXT ·Fn36015(SB),$32-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;B	32(E),N;L	I,$65536;AK	a0;R Hp7(SB);U	ab;a0:C-32(T),I;A	I,80(E);M	G,G;V	a1;W	G,G;U	a7;a1:M	O,O;AU	a2;W	G,G;U	a7;a2:C	40(J),I;A(I)(N*1),I;M	I,I;V	a3;W	G,G;U	a7;a3:S$4,I;A(I)(N*1),I;M	I,I;V	a4;W	G,G;U	a7;a4:S$16,I;A(I)(N*1),I;C	8(I),T;A(T)(N*1),T;S$16,T;k	T,N;D(N),N;B	64(E),T;j	T,N;AE	aa;B	56(E),T;AA$4,N;B(T)(N*1),K;B	8(T)(N*1),F;B	Ty3(SB),N;j	K,N;V	a9
B	E,m+0(FP)
A	J,l0+8(FP)
B(F),N;A	I,J;R	N
B	m+0(FP),I
L	40(I),$0;V	a8;B	32(I),G
A	l0+8(FP),F
S$28,F;A(F)(G*1),J;t$-16,J;A	J,(G)(F*1);M	E,E;Ak	a5;A	E,G;B	I,E;U	a7;a5:B	·_consts+752(SB),O;A(G)(O*1),O;L	O,$6;c	a6;A	E,G;B	I,E;U	a7;a6:Aa$10,J;A	J,(G)(F*1);A	E,G;B	I,E;a7:S$32,80(E);A	G,E
A E,r0+24(FP)
d
a8:W	E,E
A E,r0+24(FP)
d
a9:B	K,E;B	N,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:AP	E,E;U	ab

TEXT ·Fn36016(SB),$32-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;B	32(E),N;L	I,$65536;AK	a0;R Hp7(SB);U	ab;a0:C-32(T),I;A	I,80(E);M	G,G;V	a1;W	G,G;U	a7;a1:M	O,O;AU	a2;W	G,G;U	a7;a2:C	40(J),I;A(I)(N*1),I;M	I,I;V	a3;W	G,G;U	a7;a3:S$4,I;A(I)(N*1),I;M	I,I;V	a4;W	G,G;U	a7;a4:S$16,I;A(I)(N*1),I;C	8(I),T;A(T)(N*1),T;S$12,T;k	T,N;D(N),N;B	64(E),T;j	T,N;AE	aa;B	56(E),T;AA$4,N;B(T)(N*1),K;B	8(T)(N*1),F;B	Ty3(SB),N;j	K,N;V	a9
B	E,m+0(FP)
A	J,l0+8(FP)
B(F),N;A	I,J;R	N
B	m+0(FP),I
L	40(I),$0;V	a8;B	32(I),G
A	l0+8(FP),F
S$28,F;A(F)(G*1),J;t$-16,J;A	J,(G)(F*1);M	E,E;Ak	a5;A	E,G;B	I,E;U	a7;a5:B	·_consts+752(SB),O;A(G)(O*1),O;L	O,$6;c	a6;A	E,G;B	I,E;U	a7;a6:Aa$9,J;A	J,(G)(F*1);A	E,G;B	I,E;a7:S$32,80(E);A	G,E
A E,r0+24(FP)
d
a8:W	E,E
A E,r0+24(FP)
d
a9:B	K,E;B	N,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:AP	E,E;U	ab

TEXT ·Fn36017(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	96(E),I;A	F,O;z	I,F;L	F,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C-32(O),F;A	F,80(E);A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;M	E,E;AU	a1
B	m+0(FP),I
W	E,E;U	a4;a1:
B	m+0(FP),I
B	32(I),N
A	l0+8(FP),T
C	40(T),K;A(K)(N*1),K;M	K,K;V	a2;W	E,E;U	a4;a2:S$4,K;A(K)(N*1),K;M	K,K;V	a3;W	E,E;U	a4;a3:S$16,K;A(K)(N*1),J;C	8(J),K;A(K)(N*1),K;S$16,K;k	K,N;D(N),N;B	64(I),K;j	K,N;AE	a7;B	56(I),K;AA$4,N;B(K)(N*1),P;B	8(K)(N*1),F;B	Ty3(SB),N;j	P,N;V	a6;B(F),N
A	l1+12(FP),G
A	E,O;B	I,E;s$-24;R	N;s$24
B	m+0(FP),I
L	40(I),$0;V	a5;B	32(I),G
A	l0+8(FP),F
S$28,F;A(F)(G*1),J;t$-16,J;A	J,(G)(F*1);M	E,E;AK	a4;B	·_consts+752(SB),O;A(G)(O*1),O;L	O,$6;V	a4;Aa$10,J;A	J,(G)(F*1);a4:S$32,80(I)
A E,r0+16(FP)
d
a5:W	E,E
A E,r0+16(FP)
d
a6:B	P,E;B	N,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn36125(SB),$40-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),K;A	96(E),P;A	K,X;z	P,K;L	K,$65536;AK	a0;R Hp7(SB);U	a7;a0:B	32(E),K;C-32(X),P;A	P,80(E);A	G,P;C	4(G),X;A	O,Z;C	8(G),Y;A(Y)(K*1),Y;A(P)(K*1),J;A(X)(K*1),P;AI(K)(Z*1),X;L	Y,$2;Ak	a1;C	20(G),Z;A(Z)(K*1),Z;U	a2;a1:C	16(G),Z;a2:D(X),X;C	4(O),G;C	8(O),F;B	64(E),I;A(G)(K*1),N;A(F)(K*1),T;j	I,X;AE	a6;B	56(E),K;AA$4,X;B(K)(X*1),G;B	8(K)(X*1),F;B	Ty8(SB),K;j	G,K;V	a5
B	E,m+0(FP)
A	O,l2+16(FP)
B(F),K;C(J)(P*1),G;A	Y,O;A	Z,I;R	K
B	m+0(FP),K
L	40(K),$0;V	a4;M	E,E;c	a3;B	32(K),G
A	l2+16(FP),F
S$12,F;A	E,(G)(F*1);a3:S$32,80(K);M	E,E;AW	CL;Q	CL,E
A E,r0+24(FP)
d
a4:W	E,E
A E,r0+24(FP)
d
a5:B	G,E;B	K,J;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:AP	E,E;U	a7

TEXT ·Fn36153(SB),$56-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),I;A	J,N;A(I)(N*1),T;L	G,T;AZ	a0;W	E,E;U	a6;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
B	N,40a;W	F,F;U	a2;a1:B	I,E;B	O,I;A	K,T;A	N,F
A	l2+16(FP),O
B	40a,N;a2:C	20(O),K;k	K,I;D(I),I;B	64(E),K;j	K,I;AE	ad;B	56(E),K;AA$4,I;B(I)(K*1),P;B	8(I)(K*1),I;B	Ty7(SB),J;j	P,J;V	ac;A	F,32a;A	T,36a;B(I),O;A	T,J;B	I,F;R	O
B	m+0(FP),I
L	40(I),$0;V	a7;B	32(I),O
A	l2+16(FP),N
A	N,T;k	T,O;D(O),O;B	64(I),T;j	T,O;AE	ab;B	56(I),T;AA$4,O;B(O)(T*1),K;B	8(O)(T*1),F;B	Ty5(SB),J;j	K,J;V	aa;A	E,28a;B(F),G;B	I,E;A	36a,J;R	G
B	m+0(FP),G
L	40(G),$0;V	a7;B	32(G),I;A	28a,J;L	J,$127;AZ	a5
A	l2+16(FP),O
C	48(O),N;k	N,I;D(I),I;B	64(G),N;j	N,I;AE	a9;B	56(G),N;AA$4,I;B(I)(N*1),T;B	8(I)(N*1),F;B	Ty7(SB),I;j	T,I;V	a8;A	E,24a;B(F),I;B	G,E;A$4,G;R	I
B	m+0(FP),I
L	40(I),$0;V	a7;B	32(I),O;M	E,E;c	a4;A	28a,N;C	2147483601(N),T;Aj	T;A	T,T;A$3435973837,K;AO	K,T;AG$35,T;A	32a,K;L	K,T;AU	a3;C(K)(K*1),T;C(T)(T*4),T;A	24a,K;A	36a,P;S	P,K;C(T)(N*1),N;C-48(N),N
A	l1+12(FP),G
L	G,K;AZ	a1;A	K,T;A	N,E;B	O,I;B	40a,N;U	a6;a3:A$-1,E
A E,r0+24(FP)
d
a4:B	40a,N;A	36a,T;A	32a,E;B	O,I;U	a6;a5:B	40a,N;A	36a,T;A	32a,E;a6:A	T,(I)(N*1)
A E,r0+24(FP)
d
a7:W	E,E
A E,r0+24(FP)
d
a8:B	T,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	K,E;B	Ty2(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:B	P,E;B	Ty2(SB),G;R	Tsig(SB);ad:R	Tbnd(SB);AP	E,E

TEXT ·Fn36284(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;B	G,32a;A$2,E;A$3,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E
A	l0+8(FP),G
C(G)(E*4),G;A	G,G;B	32a,F;A(F)(G*1),G;C(E)(E*2),I;C-2(I),I;Aj	I;AJ$3,I;S$-16,I;Aj	I;D	I,I;A	G,E;B	I,G;r	G,E;Q	AL,G;B	·_consts+1896(SB),I;C(I)(G*2),G;A	G,G;f(F)(G*1),G;A	G,28a;A$1,E;A$3,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E
A	l0+8(FP),G
C(G)(E*4),G;A	G,G;B	32a,F;A(F)(G*1),G;C(E)(E*2),I;C-1(I),I;Aj	I;AJ$3,I;S$-16,I;Aj	I;D	I,I;A	G,E;B	I,G;r	G,E;Q	AL,G;B	·_consts+1904(SB),I;C(I)(G*2),G;A	G,G;f(F)(G*1),G;A	G,24a;W	E,E;A$3,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E
A	l0+8(FP),G
C(G)(E*4),F;A	F,F;B	32a,I;A(F)(I*1),F;C(E)(E*2),O;Aj	O;AJ$3,O;S$-16,O;Aj	O;D	O,O;A	G,E;B	O,G;r	G,F;Q	DL,G;B	·_consts+1904(SB),F;C(F)(G*2),G;A	G,G;f(I)(G*1),G;A	24a,F;A	28a,O;S	O,F;S	F,G;L	G,$1846;AZ	a0;B	·_consts+1912(SB),F;C(F)(G*2),G;A	G,G;k	I,G;Af(G),G;M	G,G;Ak	a2;A	G,F;AJ$2,G;S$27934112,G;A$1,J;U	a4;a0:A$-1,E;a1:
A E,r0+16(FP)
d
a2:A$-1,E;U	a1;a3:v	J;S$4,E;S$4,G;a4:A	E,O;A(O)(I*1),O;A	G,N;A(I)(N*1),N;L	N,O;V	a5;L	J,$1;V	a3;W	E,E;U	a6;a5:A$-1,E;a6:M	E,E;V	a2;A	F,E;U	a1

TEXT ·Fn36435(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;B	32(E),N;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
C-32(T),I;A	I,80(E);C	9(O),I;M	J,J;c	a2;C	508(J),T;C	500(J),K;k	N,K;D(K),K;B	64(E),P;A(N)(T*1),N;j	P,K;AE	a7;B	56(E),T;AA$4,K;B(T)(K*1),P;B	8(T)(K*1),F;B	Ty3(SB),T;j	P,T;V	a6;B(F),T;A	I,G;A	N,O;s$-24;R	T;s$24
B	m+0(FP),I
L	40(I),$0;V	a1;B	32(I),F;U	a3;a1:W	E,E
A E,r0+24(FP)
d
a2:A	I,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;B	G,I;a3:M	E,E;c	a5;C	4(E),N
A	l2+16(FP),O
A	O,(F)(N*1);A	E,N
A	l0+8(FP),T
A	T,(F)(N*1);M	O,O;c	a4;A	E,52a;B	F,56a;C	8(E),J;B	I,E
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	52a,E;B	56a,F
B	m+0(FP),I
A	l2+16(FP),O
a4:C(E)(O*1),G;C	8(G),G;A	G,G;w$0,(F)(G*1);a5:S$32,80(I)
A E,r0+24(FP)
d
a6:B	P,E;B	T,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn36456(SB),$80-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),F;A	80(E),T;C-16(T),K;A	K,80(E);C-4(T),K;A	N,(F)(K*1);C-8(T),K;A	I,(F)(K*1);A	80(E),K;C-16(K),P;A	P,80(E);C-4(K),P;A	P,68a;A	G,(F)(P*1);L	G,$49;AM	a0;A	G,X;B$286014822275585,Z;BTQ	X,Z;AR	a2;a0:
B	E,m+0(FP)
A	T,64a;C-8(T),G;C-4(K),F;A	O,I;W	N,N;A	F,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn36457(SB)
B	m+0(FP),F
L	40(F),$0;V	a1;B	32(F),G;A	68a,J;A(G)(J*1),G;B	F,E;A	64a,T;U	a3;a1:W	E,E
A E,r0+32(FP)
d
a2:B	·_consts+1920(SB),J;S	G,J;Q(F)(J*1),G;a3:A	T,80(E);A	G,E
A E,r0+32(FP)
d

TEXT ·Fn36516(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	80(E),I;A	I,52a;C-32(I),N;A	N,80(E);C	28(J),T;A(F)(T*1),T;A$43,(F)(T*1);M	G,G;V	a1;C	24(J),T;A(F)(T*1),J;M	O,O;c	a0;A	N,T;A	O,(F)(T*1);A$9429816,G;A$8635152,O;A	N,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn36460(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;U	a2;a0:A$9393967,G;A$8647738,O;W	I,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn36460(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;U	a2;a1:C	24(J),N;A(F)(N*1),J;C-16(I),N;A	G,(F)(N*1);S$-16,I;A$9387173,G;A$8635152,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn36460(SB)
B	m+0(FP),F
L	40(F),$0;V	a3;a2:A	52a,E;A	E,80(F)
d
a3:
d

TEXT ·Fn36523(SB),$56-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	4(J),F;A(F)(G*1),F;A	F,36a;C	20(F),I;A	I,44a;A(I)(G*1),O;M	O,O;V	a0;W	O,O;U	a2;a0:C	12(F),N;A(N)(G*1),T;C(O)(T*4),T;A	T,T;A(T)(G*1),J;M	J,J;c	a2;A	N,40a;A$0,(G)(T*1);C	20(J),O;A(G)(O*1),O;M	O,O;c	a1;A	J,32a;C	4(J),F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	32a,J;a1:B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	44a,F;A(F)(G*1),O;A	40a,I;A(I)(G*1),I;C(O)(I*4),I;A	I,I;A$0,(G)(I*1);A	36a,F;A	44a,I;a2:A	O,J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	44a,F;A$0,(G)(F*1);A	36a,F;S$60,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
d

TEXT ·Fn36584(SB),$64-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	J,J;c	a3;B	32(E),F;M	G,G;V	a0;C	8(J),E;A(F)(E*1),E;U	a2;a0:C	4(J),I;A(I)(F*1),O;C	8(J),N;A(F)(N*1),T;A	J,K;A(K)(F*1),K;A	T,P;z	K,T;S	O,T;L	G,T;AZ	a1;A	P,E;U	a2;a1:A	G,F;z	T,G;t$-1024,G;C(G)(O*1),O;C	1024(O),O;L	F,O;AZ	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	F,52a;A	I,48a;A	N,44a;A	G,40a;A	P,J;A	O,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn38025(SB);D 16a,E;M	E,E;c	a3
B	m+0(FP),G
B	32(G),F;A	44a,G;A	E,(F)(G*1);A	48a,G;A(G)(F*1),J;A	40a,I;C(J)(I*1),J;C	1024(J),J;A	J,(F)(G*1);A	52a,G
A	l0+8(FP),J
a2:A	J,J;S	G,E;A	E,(F)(J*1);a3:
d

TEXT ·Fn36606(SB),$112-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),G;A	G,80a;S$-1056,G;A	G,76a;A	G,80(E);B E,(g);R ·gcasmFwdFn37763(SB)
B	m+0(FP),E
A$9298737,J;A$61,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37989(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;L	E,$9298737;V	a0;W	E,E;U	aa;a0:B	·_consts+1928(SB),I;C(I)(E*1),I;C-9298737(I),I;A	I,I;Q(I)(F*1),I;M	I,I;c	a1;W	E,E;U	aa;a1:B	·_consts+1936(SB),I;A(I)(F*1),I;M	I,I;V	a2;W	E,E;U	aa;a2:A	I,N;A(N)(F*1),N;M	N,N;V	a3;W	E,E;U	aa;a3:A	E,84a;C-9298737(E),O;A	O,100a;C	4(I),F;U	a5;a4:C	4(T),I;B	F,G;A	100a,O;A	K,N;A	I,F;a5:A	N,96a;A	F,92a;B	G,E;A$9298737,J;A	N,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn38000(SB);D 24a,E
B	m+0(FP),F
B	32(F),I;M	E,E;V	a6;A	84a,N;A	96a,T;C(T)(N*1),K;C-9298737(K),K;A	K,K;Q(K)(I*1),K;L	K,$61;V	a7;U	a8;a6:A	84a,N;a7:A	92a,T;A	T,K;A(K)(I*1),K;M	K,K;V	a4;U	a9;a8:C(T)(N*1),G;C-9298736(G),G;B	I,F;A	G,E
B	m+0(FP),G
U	aa;a9:B	F,G;B	I,F;W	E,E;aa:M	E,E;c	ak;A	E,I;Q(F)(I*1),I;M	I,I;c	ak
A	l0+8(FP),O
A	E,N;W	O,E;M$3,E;c	ab;A$1023,E;U	b5;ab:M$3,N;V	ac;A$1023,E;U	aj;ac:A	O,T;w	SIB,(F)(T*1);C	1(N),I;C	1(O),T;M$3,I;V	ad;A	I,N;A	T,O;A$1022,E;U	aj;ad:A	I,K;Q(F)(K*1),K;A	T,P;w	R10B,(F)(P*1);M	K,K;V	ae;A	I,N;A$1022,E;A	T,O;U	b7;ae:C	2(N),I;C	2(O),T;M$3,I;V	af;A	I,N;A	T,O;A$1021,E;U	aj;af:A	I,K;Q(F)(K*1),K;A	T,P;w	R10B,(F)(P*1);M	K,K;V	ag;A	I,N;A$1021,E;A	T,O;U	b7;ag:C	3(N),I;C	3(O),T;M$3,I;V	ah;A	I,N;A	T,O;A$1020,E;U	aj;ah:A	I,K;Q(F)(K*1),K;A	T,P;w	R10B,(F)(P*1);M	K,K;V	ai;A	I,N;A$1020,E;A	T,O;U	b7;ai:C	4(O),T;C	4(N),I;A	I,N;A	T,O;A$1019,E;aj:A	N,I;Q(F)(I*1),I;M	I,I;c	b5;U	b4;ak:B	G,E;B E,(g);R ·gcasmFwdFn14085(SB);D 8a,E;A	80a,G;C-28(G),F;C-32(G),N;A	E,J;A	F,G;A	76a,O;A$1024,I
B	m+0(FP),E
B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn14088(SB);D 32a,E
B	m+0(FP),G
L	40(G),$0;V	av;B	32(G),F;A	80a,I;C-32(I),O;A(O)(F*1),O;M	E,E;Al	R8B;Q	R8B,N;M	O,O;AW	R9B;Q	R9B,T;t	T,N;M	N,N;c	aw;A	N,88a;S$20,O;A(O)(F*1),O
A	l0+8(FP),T
A	T,K;W	O,T;M$3,T;c	al;A$1023,E;U	az;al:M$3,O;V	am;A$1023,E;U	au;am:A	O,T;Q(T)(F*1),T;A	K,P;w	R9B,(F)(P*1);M	T,T;V	an;A$1023,E;U	b1;an:C	1(O),T;C	1(K),P;M$3,T;V	ao;A	T,O;A	P,K;A$1022,E;U	au;ao:A	T,X;Q(X)(F*1),X;A	P,Z;w	R12B,(F)(Z*1);M	X,X;V	ap;A	T,O;A$1022,E;A	P,K;U	b1;ap:C	2(O),T;C	2(K),P;M$3,T;V	aq;A	T,O;A	P,K;A$1021,E;U	au;aq:A	T,X;Q(X)(F*1),X;A	P,Z;w	R12B,(F)(Z*1);M	X,X;V	ar;A	T,O;A$1021,E;A	P,K;U	b1;ar:C	3(O),T;C	3(K),P;M$3,T;V	as;A	T,O;A	P,K;A$1020,E;U	au;as:A	T,X;Q(X)(F*1),X;A	P,Z;w	R12B,(F)(Z*1);M	X,X;V	at;A	T,O;A$1020,E;A	P,K;U	b1;at:C	4(K),P;C	4(O),T;A	T,O;A	P,K;A$1019,E;au:A	O,T;Q(T)(F*1),T;M	T,T;c	az;U	ay;av:W	E,E
A E,r0+16(FP)
d
aw:A	I,80(G);A	N,E
A E,r0+16(FP)
d
ax:A	T,E;ay:A	O,T;A(T)(F*1),T;C-16843008(T),P;Aj	P;Aa	T,P;t$-2139062144,P;L	P,$-2139062144;V	b1;A	K,P;A	T,(F)(P*1);C-4(E),T;S$4,K;S$4,O;L	T,$3;AZ	ax;A	T,E;az:M	E,E;V	b1;U	b2;b0:v	E;A	T,K;b1:A	O,T;Q(T)(F*1),T;A	K,P;w	R9B,(F)(P*1);M	T,T;c	b2;C	1(K),T;n	O;L	E,$1;V	b0;A	T,K;b2:A	K,I;w$0,(F)(I*1);B	G,E;A	O,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
A	80a,I;A	88a,N;U	aw;b3:A	I,E;b4:A	N,I;A(F)(I*1),I;C-16843008(I),T;Aj	T;Aa	I,T;t$-2139062144,T;L	T,$-2139062144;V	b7;A	O,T;A	I,(F)(T*1);C-4(E),I;S$4,O;S$4,N;L	I,$3;AZ	b3;A	I,E;b5:M	E,E;V	b7;U	b8;b6:v	E;A	O,N;A	I,O;b7:A	N,I;Q(F)(I*1),I;A	O,T;w	SIB,(F)(T*1);M	I,I;c	b8;C	1(O),I;C	1(N),O;L	E,$1;V	b6;A	O,N;A	I,O;b8:A	O,I;w$0,(F)(I*1);B	G,E;A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
A	80a,I;A$1,N;U	aw

TEXT ·Fn36687(SB),$96-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
A	80(E),G;A	G,76a;S$-32,G;A	G,84a;A	G,80(E);B E,(g);A J,8a;R ·gcasmFwdFn36688(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;M	E,E;AK	a0;A	76a,J;A$-1,F;U	a5;a0:B	32(G),F;A	76a,O;C-24(O),K
A	l1+12(FP),P
A	P,(F)(K*1);A	84a,N;A	N,K;B$4294967300,P;B	P,(F)(K*1);C-12(O),K
A	l2+16(FP),X
A	X,(F)(K*1);C-20(O),K;B	P,(F)(K*1)
A	l0+8(FP),J
C	768(J),K;A(F)(K*1),K;A(K)(F*1),F;C-4(O),K;C-8(O),I;B	G,E;A	F,G;A	K,O;A$2,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;R ·gcasmFwdFn36661(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;V	a1;A$7,G;U	a2;a1:B	32(F),G;C	28(E),I;A(I)(G*1),G;a2:A	G,80a;A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn36628(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
A E,r0+24(FP)
d
a4:B	32(G),F;A	76a,J;C-4(J),I;A(I)(F*1),F;A	80a,I;L	I,$1;A$-1,I;AC	I,F;a5:A	J,80(G);A	F,E
A E,r0+24(FP)
d

TEXT ·Fn36700(SB),$96-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	808(G),I;A(I)(F*1),I;C	804(G),O;A(O)(F*1),N;L	N,I;AK	a0;C	792(G),T;A(T)(F*1),T;W	G,G;U	a3;a0:A$-1,E;a1:
A E,r0+16(FP)
d
a2:A	P,I;A	K,G;a3:C(T)(N*1),K;S	G,K;A	K,K;Q(F)(K*1),K;M	K,K;c	a4;C	1(G),K;A	I,P;z	N,I;L	I,K;V	a2;A$-1,E;U	a1;a4:
B	E,m+0(FP)
A	J,l0+8(FP)
A	O,68a;A	N,60a;A	T,56a;A	G,64a;M	J,J;c	a8;A	J,I;A(I)(F*1),K;L	K,$26626304;c	a5;C	4(J),I;A$0,(F)(I*1);A	K,I;w$0,(F)(I*1);U	a8;a5:B	I,72a;A$256,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;B	72a,I;A	E,(F)(I*1);M	E,E;V	a6;A$26626304,(F)(I*1);W	E,E;U	a7;a6:A	E,I;w$0,(F)(I*1);A$256,E;a7:
A	l0+8(FP),J
C	4(J),I;A$0,(F)(I*1);C	8(J),I;A	E,(F)(I*1);B	G,E;A	64a,G;A	68a,O;a8:A(F)(O*1),F;A	F,52a;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn36743(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;M	E,E;c	aa;A	64a,O;M	O,O;c	a9;B	I,80a
A	l0+8(FP),N
A	N,T;A(T)(I*1),J;S$4,N;S(I)(N*1),J;A	56a,I;A	52a,N;C(N)(I*1),G;B	F,E;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);B	80a,I;A	64a,O;a9:
A	l0+8(FP),G
C	4(G),F;A(F)(I*1),J;S	O,J;A	J,(I)(F*1);A	G,G;A(G)(I*1),G;S	J,G;A	G,G;w$0,(I)(G*1);U	ab;aa:A	64a,O;ab:A	60a,G;C(O)(G*1),G;C	1(G),G;A	68a,F;A	G,(I)(F*1);W	E,E;U	a1

TEXT ·Fn36827(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,I;Q(F)(I*1),I;C	127(I),O;Q	DIB,O;L	O,$13;AM	a0;A$2,I;U	a2;a0:C	112(I),O;Q	DIB,O;L	O,$12;AM	a1;A$3,I;U	a2;a1:t$254,I;L	I,$156;A$1,I;A$4,O;Ac	O,I;a2:L	G,I;Ak	a3;L	I,$1;AE	a4;C	1(J),G;k	F,G;AB(G),G;M	G,G;AK	a3;L	I,$2;c	a4;C	2(J),G;k	F,G;AB(G),G;M	G,G;AK	a3;L	I,$4;AR	a4;C	3(J),G;k	F,G;AB(G),G;M	G,G;Ak	a4;a3:A$-1,I;a4:A	I,E
A E,r0+16(FP)
d

TEXT ·Fn36861(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M	O,O;c	a0;B	32(E),F;C-1(O),I;U	a2;a0:W	E,E
A E,r0+24(FP)
d
a1:n	J;n	G;v	I;a2:A	J,O;Q(O)(F*1),E;A	G,O;Q(O)(F*1),O;L	O,E;c	a3;C-65(E),N;Q	R8B,N;C-65(O),T;Q	R9B,T;A	E,K;Aa$32,K;A	O,P;Aa$32,O;L	N,$26;CMOVLCS	K,E;L	T,$26;CMOVLCS	O,P;L	P,E;V	a4;a3:M	E,E;c	a0;M	I,I;V	a1;U	a0;a4:z	P,E
A E,r0+24(FP)
d

TEXT ·Fn37112(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),E;C	32(G),F;A(F)(E*1),F;C	232(J),I;A(E)(I*1),I;L	I,F;V	a0;C	276(J),F;A$1,(E)(F*1);a0:C	4(G),F;A(F)(E*1),F;L	F,$13;AZ	a3;D	F,J;A	G,I;B	J,G;A$1,N;AJ	G,N;M$410,N;V	a2;M$8704,N;c	a1;C	92(I),G;AJ$27,O;Aa	O,(E)(G*1);U	a3;a1:L	F,$2;V	a3;C	40(I),G;AJ$27,O;Aa	O,(E)(G*1);U	a3;a2:C	58(I),G;f(E)(G*1),F;AJ$12,O;Aa	O,F;u	F,(E)(G*1);a3:
d

TEXT ·Fn37124(SB),$56-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AD	AL,(E);M	J,J;c	a0;M	G,G;c	a0;B	32(E),F;C	144(J),I;S$48,G;A(G)(F*1),G;C	28(G),O;A(O)(F*1),N;C(N)(N*2),N;AJ$2,N;S(F)(I*1),N;A	N,N;A(N)(F*1),J;M	J,J;c	a0
B	E,m+0(FP)
A	I,44a;A	G,36a;A	O,40a;B E,(g);A J,8a;R ·gcasmFwdFn16142(SB)
B	m+0(FP),G
L	40(G),$0;V	a1;B	32(G),E;A	40a,G;A(G)(E*1),F;A	44a,J;A(J)(E*1),I;A	36a,O;C	20(O),N;A(N)(E*1),N;C(N)(N*2),N;C(I)(N*4),N;C	8(N),N;A	N,N;A$0,(E)(N*1);C(F)(F*2),F;C(I)(F*4),F;A	F,F;A$0,(E)(F*1);C	24(O),F;A(F)(E*1),F;C(F)(F*2),F;AJ$2,F;S(E)(J*1),F;S$8,F;A$0,(E)(F*1);A(G)(E*1),G;C(G)(G*2),G;AJ$2,G;S(E)(J*1),G;S$4,G;A$0,(E)(G*1);a0:
d
a1:
d

TEXT ·Fn37158(SB),$72-12
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a5;B	32(E),I;C	12(J),O;A(O)(I*1),O;M	O,O;c	a5
B	E,m+0(FP)
U	a1;a0:B	32(E),N;A	I,O;B	N,I;a1:A	O,44a;A	O,N;B	N,56a;A(N)(I*1),T;A	T,52a;C	4(O),K;A(K)(I*1),J;M	J,J;c	a2;B	·_consts+1040(SB),K;k	K,I;D(I),I;B	64(E),K;j	K,I;AE	ac;B	56(E),K;AA$4,I;B(I)(K*1),P;B	8(I)(K*1),F;B	Ty6(SB),I;j	P,I;V	ab;B(F),G;s$-16;R	G;s$16
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),I;A	44a,O;B	56a,N;A	52a,T;a2:C	8(O),K;A	K,48a;A(K)(I*1),J;M	J,J;c	a3;B	·_consts+1040(SB),P;k	P,I;D(I),I;B	64(E),P;j	P,I;AE	aa;B	56(E),P;AA$4,I;B(I)(P*1),X;B	8(I)(P*1),F;B	Ty6(SB),I;j	X,I;V	a9;B(F),G;s$-16;R	G;s$16
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),I;A	44a,O;B	56a,N;A	52a,T;A	48a,K;a3:C	12(O),P;A(I)(P*1),J;M	J,J;c	a4;A$23492,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15165(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;B	32(E),I;A	44a,O;B	56a,N;A	52a,T;A	48a,K;a4:B$-1,(I)(K*1);B$-1,(I)(N*1);B	·_consts+1040(SB),N;k	N,I;D(I),I;B	64(E),N;j	N,I;AE	a8;B	56(E),N;AA$4,I;B(I)(N*1),K;B	8(I)(N*1),F;B	Ty6(SB),J;j	K,J;V	a7;B(F),G;A	O,J;s$-16;R	G;s$16
B	m+0(FP),E
L	40(E),$0;V	a6;A	52a,I;M	I,I;V	a0;a5:
d
a6:
d
a7:B	K,E;B	Ty2(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	X,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:B	P,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);ac:R	Tbnd(SB);AP	E,E

TEXT ·Fn37192(SB),$40-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),O;A	I,N;z	O,I;B	32(E),O;L	I,$65536;AK	a0;R Hp7(SB);U	af;a0:C-32(N),I;A	I,80(E);M	J,J;c	a1
B	E,m+0(FP)
A	J,l0+8(FP)
C	4(J),I;A(I)(O*1),I;M	I,I;V	ac;U	a2;a1:S$32,80(E)
d
a2:C	8(J),I;A(I)(O*1),I;M	I,I;V	a8;a3:k	·_consts+1040(SB),O;D(O),I;B	64(E),O;j	O,I;AE	a6;B	56(E),O;AA$4,I;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty6(SB),I;j	N,I;V	a5;B(F),G;R	G
B	m+0(FP),G
L	40(G),$0;V	a4;B	G,E;U	a1;a4:
d
a5:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:
A	l0+8(FP),J
B	I,O;A	24a,I;a8:A	I,N;A(O)(N*1),N;B	·_consts+1040(SB),T;k	T,O;D(O),O;B	64(E),T;j	T,O;AE	aa;B	56(E),T;AA$4,O;B(O)(T*1),K;B	8(O)(T*1),F;B	Ty6(SB),O;j	K,O;V	a9;A	N,24a;B(F),G;A	I,J;R	G
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),I;A	24a,O;M	O,O;V	a7
A	l0+8(FP),J
B	I,O;U	a3;a9:B	K,E;B	O,J;B	Ty2(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:
A	l0+8(FP),J
B	I,O;A	28a,I;ac:A	I,N;A(O)(N*1),N;B	·_consts+1040(SB),T;k	T,O;D(O),O;B	64(E),T;j	T,O;AE	ae;B	56(E),T;AA$4,O;B(O)(T*1),K;B	8(O)(T*1),F;B	Ty6(SB),O;j	K,O;V	ad;A	N,28a;B(F),G;A	I,J;R	G
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),I;A	28a,O;M	O,O;V	ab
A	l0+8(FP),J
B	I,O;U	a2;ad:B	K,E;B	O,J;B	Ty2(SB),G;R	Tsig(SB);ae:R	Tbnd(SB);af:U	af

TEXT ·Fn37219(SB),$48-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(I)(F*1),O;M	O,O;Ad	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,36a;U	a2;a0:
d
a1:A	N,O;a2:L	G,O;AK	a5;C	36(J),N;A(F)(N*1),N;C(N)(O*4),N;C-4(N),N;A	N,N;A(F)(N*1),N;C	36(N),T;A(F)(T*1),T;L	T,$-2;Ad	a5;M	T,T;Ak	a3;A	N,J;B E,(g);A J,8a;R ·gcasmFwdFn37144(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),F;A	36a,G;A(G)(F*1),O
A	l1+12(FP),G
A	l0+8(FP),J
A	36a,I;a3:C-1(O),N;A	N,(F)(I*1);L	O,$1;V	a1;W	E,E;U	a7;a4:
d
a5:M	O,O;AU	a6;W	E,E;U	a7;a6:C	36(J),E;A(F)(E*1),E;C(E)(O*4),E;C-4(E),E;A	E,E;A(F)(E*1),E;a7:C	24(J),G;A	E,(F)(G*1);U	a0

TEXT ·Fn37302(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);M	J,J;V	a0;W	F,F;U	a2;a0:B	32(E),F;C	12(J),I;A(I)(F*1),I;M	I,I;V	a1;W	F,F;U	a2;a1:S$100,I;A(I)(F*1),F;a2:
B	E,m+0(FP)
A	F,48a;A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn37140(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	aa;M	E,E;c	a9;A	E,52a;A	48a,F;M	F,F;c	a6;B	32(G),I;C	36(E),O;A$1,(I)(O*1);C	28(E),O;A$0,(I)(O*1);C	240(F),O;A(O)(I*1),O;M	O,O;c	a3;C	44(O),N;Q(I)(N*1),N;AQ$1,N;AR	a5;a3:S$244,F;A(F)(I*1),O;C	24(E),N;A	O,(I)(N*1);M	O,O;c	a4;S$28,O;A	E,(I)(O*1);a4:A	E,(I)(F*1);U	a6;a5:C	24(E),F;S$32,O;A(O)(I*1),N;A	N,(I)(F*1);A	E,(I)(O*1);a6:B	G,E
A	l1+12(FP),J
A	l2+16(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15385(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	aa;M	E,E;V	a7;B	F,E
A	l0+8(FP),J
A$15,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn16139(SB)
B	m+0(FP),F
L	40(F),$0;V	aa
A	l0+8(FP),E
M	E,E;c	ac;B	32(F),G;S$8,E;A$15,(G)(E*1)
d
a7:A	E,44a;A	52a,J;A	E,G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15399(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	aa;A	44a,J;B E,(g);A J,8a;R ·gcasmFwdFn16163(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	aa;M	E,E;V	a8;B	G,E
A	l0+8(FP),J
A$15,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn16139(SB)
B	m+0(FP),F
L	40(F),$0;V	aa
A	l0+8(FP),E
M	E,E;c	ac;B	32(F),G;S$8,E;A$15,(G)(E*1)
d
a8:
A	l0+8(FP),J
A	E,F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn16145(SB)
B	m+0(FP),F
L	40(F),$0;V	aa;U	ac;a9:B	G,E
A	l0+8(FP),J
A$15,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn16139(SB)
B	m+0(FP),F
L	40(F),$0;c	ab;aa:
d
ab:
A	l0+8(FP),E
M	E,E;V	ad;ac:
d
ad:B	32(F),G;S$8,E;A$15,(G)(E*1)
d

TEXT ·Fn37456(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),F;A	96(E),N;A	F,T;z	N,F;L	F,$65536;AK	a0;R Hp7(SB);U	a9;a0:B	32(E),F;C-32(T),N;A	N,80(E);C	32(J),N;A(N)(F*1),T;M	T,T;V	a1;A$-1,G;A$18,I;U	a7;a1:C-1(T),K;A	K,(F)(N*1);L	T,$1;c	a2;W	G,G;U	a8;a2:
B	E,m+0(FP)
A	J,l0+8(FP)
W	G,G;W	O,O;A$2,I;B E,(g);A J,8a;A G,12a;B O,16a;A I,24a;R ·gcasmFwdFn37455(SB);B 32a,E
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),G
A	l0+8(FP),F
A	F,I;A(I)(G*1),J;M	J,J;V	a3;W	G,G;U	a8;a3:B E,(g);A J,8a;R ·Fn37456(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a5;a4:W	E,E
A E,r0+16(FP)
d
a5:M	E,E;Ak	a6;B	G,E;W	G,G;U	a8;a6:B	32(G),F;B	G,E
A	l0+8(FP),J
W	G,G;A$20,I;a7:L	J,$-12;c	a8;C	12(J),O;S$16,J;A$0,(F)(J*1);A	O,J;A	I,(F)(J*1);a8:S$32,80(E);A	G,E
A E,r0+16(FP)
d
a9:U	a9

TEXT ·Fn37489(SB),$80-40
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B l2+16(FP),O
D l3+24(FP),I
D	I,F;B	32(E),N;j	F,$21;AZ	a7;AI ·Fn37489_jt42(SB),T;U(T)(F*8);l$0x0F;l$0x1F;l$0x80;AF$0x0C3F1F1B;l$0x0F;l$0x1F;l$0x80;AF$0xF3C0E0E4;U a4;l$0x0F;l$0x1F;l$0x80;AF$0x0C414AC0;l$0x0F;l$0x1F;l$0x80;AF$0xF3BEB53F;U a5;l$0x0F;l$0x1F;l$0x80;AF$0xF8555E61;l$0x0F;l$0x1F;l$0x80;AF$0x07AAA19E;U a0;l$0x0F;l$0x1F;l$0x80;AF$0x0C4CCEE5;l$0x0F;l$0x1F;l$0x80;AF$0xF3B3311A;U a3;l$0x0F;l$0x1F;l$0x80;AF$0xF85E749C;l$0x0F;l$0x1F;l$0x80;AF$0x07A18B63;U a1;l$0x0F;l$0x1F;l$0x80;AF$0x0C646285;l$0x0F;l$0x1F;l$0x80;AF$0xF39B9D7A;U a7;a0:A$64,E
B E,r0+32(FP)
d
a1:j	O,$7;AZ	a2;L	J,$-12;c	a8;C	12(J),G;C	16(J),F;A$0,(N)(F*1);A	G,G;A$20,(N)(G*1);U	a8;a2:A	G,G;B(N)(G*1),E
B E,r0+32(FP)
d
a3:L	J,$-12;c	a8;C	12(J),G;C	16(J),F;A$0,(N)(F*1);A	G,G;A$28,(N)(G*1);U	a8;a4:W	E,E;U	a9;a5:
B	E,m+0(FP)
B E,(g);A J,8a;A G,12a;B O,16a;A I,24a;R ·gcasmFwdFn37455(SB);B 32a,E
B	m+0(FP),F
L	40(F),$0;c	a6;W	E,E
B E,r0+32(FP)
d
a6:
B E,r0+32(FP)
d
a7:L	J,$-12;c	a8;C	12(J),G;C	16(J),F;A$0,(N)(F*1);A	G,G;A$28,(N)(G*1);a8:B$-1,E;a9:
B E,r0+32(FP)
d

TEXT ·Fn37568(SB),$48-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	96(E),I;A	F,O;z	I,F;L	F,$65536;AK	a0;R Hp7(SB);U	a6;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C-32(O),F;A	F,80(E);S$112,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37545(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l0+8(FP),I
S$72,I;A(I)(F*1),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37542(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l0+8(FP),I
S$68,I;A(I)(F*1),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37542(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),F
A	l0+8(FP),I
S$20,I;A(I)(F*1),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37542(SB)
B	m+0(FP),E
L	40(E),$0;V	a2;B	32(E),I
A	l0+8(FP),O
A	O,N;C	8(O),T;A(T)(I*1),T;A(N)(I*1),J;M	T,T;c	a1;B	64(E),I;D	T,N;j	I,N;AE	a5;B	56(E),I;AA$4,N;B(I)(N*1),T;B	8(I)(N*1),F;B	Ty1(SB),I;j	T,I;V	a4;B(F),I
A	l1+12(FP),G
s$-16;R	I;s$16
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37542(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;U	a3;a1:
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37542(SB)
B	m+0(FP),E
L	40(E),$0;V	a2
A	l0+8(FP),J
A	l1+12(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37542(SB)
B	m+0(FP),F
L	40(F),$0;c	a3;a2:
d
a3:S$32,80(F)
d
a4:B	T,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a5:R	Tbnd(SB);a6:U	a6

TEXT ·Fn37652(SB),$0-24
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;V	a0;W	O,O;U	a6;a0:B	32(E),G;A	J,F;A(G)(F*1),F;L	F,$1;AE	a1;W	O,O;U	a6;a1:C	4(J),F;A(F)(G*1),F;C-8(F),I;L	I,$1016;AE	a2;W	O,O;U	a6;a2:M$3,F;c	a3;W	O,O;U	a6;a3:C	16(J),I;B(G)(I*1),I;j	I,$-1;AK	a4;W	O,O;U	a6;a4:AN	I,I;V	a5;W	O,O;U	a6;a5:S$8,J;A(J)(G*1),J;L	J,$16;A$0,O;B$-1,N;CMOVQCS	N,O;j	I,$-1;c	a6;L	J,$15;AZ	a6;B	·_consts+1944(SB),N;S	N,J;Q(G)(J*1),G;A	G,G;A	F,F;k	I,F;k	F,G;B$9223372036854775804,F;j	F,G;A$0,O;CMOVQCC	G,O;a6:B	O,E
B E,r0+16(FP)
d

TEXT ·Fn37699(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);A$136,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;M	E,E;V	a1
A	l2+16(FP),G
M	G,G;c	a0;C	4(G),J;A$0,(F)(J*1);A	G,G;A$14,(F)(G*1);a0:W	E,E
A E,r0+24(FP)
d
a1:A	E,48a;B	F,56a;C	106(E),I;B$0,(F)(I*1);C	12(E),I;w$0,(F)(I*1);C	4(E),I;w$1,(F)(I*1);A	E,I
A	l2+16(FP),N
A	N,(F)(I*1);C	114(E),I;B$0,(F)(I*1);C	122(E),I;u$0,(F)(I*1)
A	l1+12(FP),I
A	I,N;Aa$-2147483648,I;C	8(E),T;C	124(E),K;C	16(E),J;C	104(E),P;A	P,52a;L	N,$10;A$-2147483642,N;CMOVLCC	N,I;A	I,(F)(T*1)
A	l0+8(FP),I
L	I,$14;A$0,I;A$2,N;AC	N,I;A	I,(F)(K*1);B	G,E;W	G,G;A$88,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);A	52a,F
A	l0+8(FP),I
B	56a,N;u	I,(N)(F*1);A	48a,E
A E,r0+24(FP)
d

TEXT ·Fn37705(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);A$136,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;M	E,E;V	a1
A	l2+16(FP),G
M	G,G;c	a0;C	4(G),J;A$0,(F)(J*1);A	G,G;A$14,(F)(G*1);a0:W	E,E
A E,r0+24(FP)
d
a1:A	E,48a;B	F,56a;C	106(E),I;B$0,(F)(I*1);C	12(E),I;w$0,(F)(I*1);C	4(E),I;w$0,(F)(I*1);A	E,I
A	l2+16(FP),N
A	N,(F)(I*1);C	114(E),I;B$0,(F)(I*1);C	122(E),I;u$0,(F)(I*1)
A	l1+12(FP),I
A	I,N;Aa$-2147483648,I;C	8(E),T;C	124(E),K;C	16(E),J;C	104(E),P;A	P,52a;L	N,$10;A$-2147483642,N;CMOVLCC	N,I;A	I,(F)(T*1)
A	l0+8(FP),I
L	I,$14;A$0,I;A$2,N;AC	N,I;A	I,(F)(K*1);B	G,E;W	G,G;A$88,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);A	52a,F
A	l0+8(FP),I
B	56a,N;u	I,(N)(F*1);A	48a,E
A E,r0+24(FP)
d

TEXT ·Fn3787(SB),$24-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C(O)(G*1),I;C-1(I),I;A	I,I;Q(I)(F*1),I;B	·_consts+376(SB),N;S	N,I;Q(I)(F*1),I;A	G,T;Q(T)(F*1),T;S	T,N;Q(N)(F*1),N;C	8(J),T;A(F)(T*1),T;q	N,N;q	I,N;C(O)(N*1),E;M	T,T;V	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
B	F,8a;A	T,4a;A	E,0a;R ·gcasmH289(SB);A	4a,E;M	E,E
A	l1+12(FP),G
B	8a,F
A	l0+8(FP),J
A	l2+16(FP),O
A	E,T;A	0a,E;a0:c	aa;B	F,I;W	F,F;DIVL	T;AJ$4,F;C(F)(J*1),F;C	16(F),F;A	F,N;A(N)(I*1),N;M	N,N;V	a2;a1:W	E,E
A E,r0+24(FP)
d
a2:C	8(F),T;A(I)(T*1),T;L	O,T;V	a4;M	O,O;V	a3;A$1,E;U	a9;a3:C-1(O),T;A	G,E;U	a7;a4:AR	a1;a5:S$12,F;A(F)(I*1),F;AJ$4,F;S	J,F;A	F,N;A(N)(I*1),N;M	N,N;V	a2;U	a1;a6:n	N;n	G;v	T;a7:A	N,K;Q(K)(I*1),K;A	G,P;Q(P)(I*1),P;B	·_consts+376(SB),X;S	X,P;Q(I)(P*1),P;L	P,K;V	a8;M	T,T;V	a6;L	P,K;a8:Al	CL;Q	CL,G;A	G,N;A	E,G;A	N,E;a9:M	E,E;c	a5;A	F,E
A E,r0+24(FP)
d
aa:R	Tdiv(SB);AP	E,E

TEXT ·Fn37886(SB),$0-32
H
B m+0(FP),E
y l0+8(FP),X0
y l1+16(FP),X1
AH	X0,X0;Al	CL;SETPC	AL;t	E,G;Q	CL,E;AH	X1,X1;Al	DL;SETPC	CL;t	G,F;Q	DL,G;M	E,G;c	a4;B	X0,E;B	X1,G;j	G,E;c	a3;B	E,F;BTRQ$63,E;B	G,J;BTRQ$63,G;AN	E,E;V	a1;AN	G,G;c	a0;B$-9223372036854775808,E;AY	J,E;As$1,E;B	E,X1;a0:AV	X1,X0
y X0,r0+24(FP)
d
a1:BH	F,J;AN	J,J;BK	BL;Q	BL,J;j	E,G;SETLS	AL;Q	AL,E;M	J,E;c	a2;AI	1(F),E;B	E,X1;U	a3;a2:AI-1(F),E;B	E,X0
y X0,r0+24(FP)
d
a3:AV	X1,X0
y X0,r0+24(FP)
d
a4:AT	X1,X0
y X0,r0+24(FP)
d

TEXT ·Fn37890(SB),$0-20
H
B m+0(FP),E
At l0+8(FP),X0
A	X0,E;A	E,G;r$23,E;Q	AL,E;L	E,$149;AZ	a3;L	E,$125;AE	a2;A	G,E;t$2147483647,G;A	G,X1;At	·gcf32_4b000000(SB),X2;BG	X1,X2;At	·gcf32_cb000000(SB),X3;BG	X2,X3;BO	X1,X3;At	·gcf32_3f000000(SB),X2;UCOMISS	X2,X3;AE	a0;BG	X1,X3;At	·gcf32_bf800000(SB),X1;BG	X3,X1;U	a1;a0:BG	X3,X1;At	·gcf32_bf000000(SB),X2;UCOMISS	X3,X2;AR	a1;At	·gcf32_3f800000(SB),X2;BG	X2,X1;a1:M	E,E;AK	a4;A	X1,E;W$-2147483648,E;A	E,X1;U	a4;a2:Ah	X1,X1;MULSS	X1,X0
At X0,r0+16(FP)
d
a3:AV	X0,X1;a4:AV	X1,X0
At X0,r0+16(FP)
d

TEXT ·Fn37895(SB),$72-24
H
B m+0(FP),E
y l0+8(FP),X0
A	80(E),J;C-16(J),G;A	G,80(E);B	X0,F;B	F,I;AG$32,F;t$2147483647,F;L	F,$1072243195;AZ	a6;L	F,$1044381696;AM	a0;AV	X0,X2;U	af;a0:B$9223372002495037440,G;AY	I,G;B$4604249089280835585,F;j	F,G;AE	a1;A$0,I;U	a4;a1:AN	I,I;Ak	a2;Ah	X0,X0;U	a3;a2:y	·gcf64_8000000000000000(SB),X0;a3:BK	DIB;BTRQ$63,I;y	·gcf64_3c81a62633145c07(SB),X1;BC	X0,X1;B	I,X2;y	·gcf64_3fe921fb54442d18(SB),X0;BC	X2,X0;AT	X1,X0;Q	DIB,I;j	F,G;a4:AV	X0,X1;AS	X0,X0;AV	X1,X2;AS	X0,X1;AV	X0,X3;AS	X0,X0;y	·gcf64_3fd5555555555563(SB),X4;AS	X1,X4;y	·gcf64_bef375cbdb605373(SB),X5;AS	X0,X5;y	·gcf64_3f147e88a03792a6(SB),X6;AT	X5,X6;AS	X0,X6;y	·gcf64_3f4344d8f2f26501(SB),X5;AT	X6,X5;AS	X0,X5;y	·gcf64_3f6d6d22c9560328(SB),X6;AT	X5,X6;AS	X0,X6;y	·gcf64_3f9664f48406d637(SB),X5;AT	X6,X5;AS	X0,X5;y	·gcf64_3fc111111110fe7a(SB),X6;AT	X5,X6;y	·gcf64_3efb2a7074bf7ad4(SB),X5;AS	X0,X5;y	·gcf64_3f12b80f32f0a7e9(SB),X7;AT	X5,X7;AS	X0,X7;y	·gcf64_3f3026f71a8d1068(SB),X5;AT	X7,X5;AS	X0,X5;y	·gcf64_3f57dbc8fee08315(SB),X7;AT	X5,X7;AS	X0,X7;y	·gcf64_3f8226e3e96e8493(SB),X5;AT	X7,X5;AS	X5,X0;y	·gcf64_3faba1ba1bb341fe(SB),X5;AT	X0,X5;AS	X3,X5;AT	X6,X5;AS	X5,X1;Ah	X5,X5;AT	X5,X1;AS	X1,X3;AT	X5,X3;AT	X4,X3;AV	X2,X1;AT	X3,X2;AZ	af;AV	X2,X4;AS	X2,X2;y	·gcf64_3ff0000000000000(SB),X5;AT	X5,X4;BN	X4,X2;BC	X2,X3;AT	X3,X1;AT	X1,X1;BC	X1,X5;M	I,I;V	a5;B	X5,G;BTCQ$63,G;B	G,X5;a5:AV	X5,X2;U	af;a6:L	F,$2146435072;AR	a7;BC	X0,X0;U	ae;a7:
B	E,m+0(FP)
A	J,60a;A	G,56a;A	G,J;B E,(g);y X0,8a;A J,16a;R ·gcasmFwdFn37864(SB);D 24a,E
B	m+0(FP),G
B	32(G),F;A	56a,I;A	I,I;y(F)(I*1),X1;A	60a,I;C-8(I),O;B	X1,N;B$9223372002495037440,T;AY	N,T;y(F)(O*1),X2;B$4604249089280835585,F;j	F,T;AE	a8;W	J,J;U	aa;a8:AN	N,N;AK	a9;B	X2,J;BTCQ$63,J;B	J,X2;AN	N,N;a9:BK	BL;BTRQ$63,N;y	·gcf64_3c81a62633145c07(SB),X1;BC	X2,X1;B	N,X3;y	·gcf64_3fe921fb54442d18(SB),X4;BC	X3,X4;AT	X4,X1;Q	BL,J;Ah	X2,X2;aa:AV	X1,X3;AS	X1,X1;AV	X3,X4;AS	X1,X3;AV	X1,X5;AS	X1,X1;y	·gcf64_3fd5555555555563(SB),X6;AS	X3,X6;y	·gcf64_bef375cbdb605373(SB),X7;AS	X1,X7;y	·gcf64_3f147e88a03792a6(SB),X8;AT	X8,X7;AS	X1,X7;y	·gcf64_3f4344d8f2f26501(SB),X8;AT	X8,X7;AS	X1,X7;y	·gcf64_3f6d6d22c9560328(SB),X8;AT	X8,X7;AS	X1,X7;y	·gcf64_3f9664f48406d637(SB),X8;AT	X8,X7;AS	X1,X7;y	·gcf64_3fc111111110fe7a(SB),X8;AT	X8,X7;y	·gcf64_3efb2a7074bf7ad4(SB),X8;AS	X1,X8;y	·gcf64_3f12b80f32f0a7e9(SB),X9;AT	X9,X8;AS	X1,X8;y	·gcf64_3f3026f71a8d1068(SB),X9;AT	X9,X8;AS	X1,X8;y	·gcf64_3f57dbc8fee08315(SB),X9;AT	X9,X8;AS	X1,X8;y	·gcf64_3f8226e3e96e8493(SB),X9;AT	X9,X8;AS	X8,X1;y	·gcf64_3faba1ba1bb341fe(SB),X8;AT	X8,X1;AS	X5,X1;AT	X7,X1;AS	X1,X3;AT	X2,X3;AS	X3,X5;AT	X5,X2;AT	X6,X2;AV	X4,X1;AT	X2,X4;t$1,E;j	F,T;AE	ab;M	E,E;c	ad;y	·gcf64_bff0000000000000(SB),X3;BN	X4,X3;B	X3,E;B$-4294967296,F;AY	F,E;B	E,X5;B	X4,E;AY	F,E;B	E,X4;AV	X4,X6;BC	X1,X6;BC	X6,X2;AS	X5,X2;AS	X5,X4;y	·gcf64_3ff0000000000000(SB),X1;AT	X1,X4;AT	X2,X4;AS	X3,X4;AT	X5,X4;U	ad;ab:C(E)(E*1),E;C-1(E),E;Aj	E;Ah	X3,X3;Ay	E,X3;AV	X4,X5;AS	X4,X4;AT	X3,X5;BN	X5,X4;BC	X4,X2;AT	X2,X1;AT	X1,X1;BC	X1,X3;M	J,J;V	ac;B	X3,E;BTCQ$63,E;B	E,X3;ac:AV	X3,X4;ad:B	G,E;A	I,J;AV	X4,X0;ae:AV	X0,X2;af:A	J,80(E);AV	X2,X0
y X0,r0+16(FP)
d

TEXT ·Fn37935(SB),$40-40
H
B m+0(FP),E
D l0+8(FP),J
B l1+16(FP),G
D l2+24(FP),O
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:B	32(E),I;C-16(T),N;A	N,80(E);C-8(T),N;B	G,(I)(N*1);L	O,$3;AR	a1;B	·_consts+752(SB),G;A$28,(I)(G*1);B$-1,G;U	a4;a1:C	76(J),K;A(K)(I*1),K;C	12(K),P;A(P)(I*1),P;M	P,P;V	a2;B	·_consts+752(SB),G;A$58,(I)(G*1);B$-1,G;U	a4;a2:A	K,K;B	64(E),X;D	P,P;A(K)(I*1),J;j	X,P;AE	a7;B	56(E),I;AA$4,P;B(I)(P*1),K;B	8(I)(P*1),F;B	Ty3(SB),I;j	K,I;V	a6
B	E,m+0(FP)
A	T,28a;A	N,24a;B(F),I;C-8(T),G;R	I
B	m+0(FP),I
L	40(I),$0;V	a5;M	E,E;AK	a3;D	E,G;B	I,E;A	28a,T;U	a4;a3:B	32(I),F;A	24a,J;B(F)(J*1),G;B	I,E;A	28a,T;a4:A	T,80(E);B	G,E
B E,r0+32(FP)
d
a5:W	E,E
B E,r0+32(FP)
d
a6:B	K,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:AP	E,E;U	a8

TEXT ·Fn3800(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,I;Q(I)(F*1),I;B	·_consts+376(SB),O;C(I)(O*1),N;Q(N)(F*1),N;A	G,T;Q(T)(F*1),T;S	O,T;Q(T)(F*1),T;L	T,N;Al	R10B;Q	R10B,K;M	I,I;c	a0;L	T,N;V	a0;n	J;n	G;U	a2;a0:A	K,E
A E,r0+16(FP)
d
a1:n	J;n	G;a2:A	J,I;Q(I)(F*1),I;C(I)(O*1),N;Q(N)(F*1),N;A	G,T;Q(T)(F*1),T;S	O,T;Q(T)(F*1),T;L	T,N;Al	R10B;Q	R10B,K;M	I,I;c	a0;L	T,N;c	a1;U	a0

TEXT ·Fn3809(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	44(J),I;A(I)(F*1),O;C	40(J),N;A(N)(F*1),T;L	T,O;AZ	a3;C	36(J),O;A(O)(F*1),J;z	J,T;A	T,F;An$2,T;L	T,$-1025;AE	a0;A$13,E;U	a4;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
A	I,60a;A	N,56a;A	O,52a;A	F,48a;A	T,44a;C	1024(T),G;AJ$2,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn4328(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a2;M	E,E;V	a1;A$2,E;U	a4;a1:B	32(F),F;A	52a,G;A	E,(F)(G*1);A	44a,G;C(E)(G*4),G;C	4096(G),G;A	56a,J;A	G,(F)(J*1);A	48a,G;C(E)(G*1),O
A	l1+12(FP),G
A	60a,I;U	a3;a2:W	E,E
A E,r0+16(FP)
d
a3:A	O,J;A	G,(F)(J*1);C	4(O),G;A	G,(F)(I*1);W	E,E;a4:
A E,r0+16(FP)
d

TEXT ·Fn3875(SB),$88-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	40(J),I;A(I)(F*1),N;C	36(J),T;A	T,68a;A(T)(F*1),K;A	N,P;z	K,N;L	O,N;AR	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,64a;A	K,52a;C	32(J),I;A	I,60a;A(I)(F*1),J;A	J,48a;z	J,P;A	P,56a;C(O)(P*1),G;C	1024(G),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn4328(SB);D 16a,E;A	56a,F
A	l2+16(FP),O
S	O,F
B	m+0(FP),I
L	40(I),$0;V	a3;B	32(I),N;M	E,E;c	a2;A	60a,T;A	E,(N)(T*1);C(E)(F*1),T;C	1024(T),T;A	64a,P;A	T,(N)(P*1);A	52a,T;A	48a,P;z	P,T;C(E)(T*1),K;A	68a,T;A	K,(N)(T*1);B	I,E
A	l1+12(FP),G
B	N,F;a0:M	O,O;c	a1;B	F,72a;A	K,J;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);B	72a,F
A	l2+16(FP),O
A	68a,T;a1:S	O,(F)(T*1);W	E,E
A E,r0+24(FP)
d
a2:
A	l0+8(FP),G
S$52,G;A$2,(N)(G*1);A$2,E
A E,r0+24(FP)
d
a3:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn4126(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
C	84(J),F;k	32(E),F;A(F),J;A$96,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn3780(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a4;M	E,E;V	a0;W	I,I;U	a6;a0:B	32(F),I;C	44(E),O;A$1,(I)(O*1)
A	l0+8(FP),O
C	16(O),N;A(N)(I*1),N;L	O,N;c	a1;A	N,O;a1:A	E,44a;A	O,40a;C	16(E),N;A	O,(I)(N*1);S$84,O;A(O)(I*1),J;B	F,E;A$56,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn3780(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),G;M	E,E;c	a2;C	44(E),I;A$11,(G)(I*1);A	40a,I;S$16,I;A(I)(G*1),I;C	16(E),O;A	I,(G)(O*1);a2:A	44a,I;C	92(I),O;A	E,(G)(O*1);M	E,E;c	a3;C	52(E),F;A	I,(G)(F*1);C	12(E),F;A$2,(G)(F*1);U	a6;a3:B	F,E;W	J,J;B E,(g);A J,8a;R ·gcasmFwdFn3928(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a4;A	44a,J;B E,(g);A J,8a;R ·gcasmFwdFn3941(SB)
B	m+0(FP),G
L	40(G),$0;c	a5;a4:W	E,E
A E,r0+16(FP)
d
a5:W	I,I;a6:A	I,E
A E,r0+16(FP)
d

TEXT ·Fn4258(SB),$72-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);L	O,G;c	a0;B	32(E),F;U	a2;a0:A	G,E
A E,r0+24(FP)
d
a1:A	I,G;a2:A	G,I;Q(F)(I*1),N;B	·_consts+384(SB),T;S	T,N;Q(N)(F*1),N;L	N,$255;c	a4;C	112(J),I;A(I)(F*1),T;L	T,$1114111;AZ	a3;S	T,T;C(T)(T*4),T;S	T,N;A	N,(F)(I*1);a3:C	1(G),I;L	O,I;V	a1;A	I,G;U	a0;a4:
B	E,m+0(FP)
C	4(J),N;A(N)(F*1),N;A	J,T;A	N,(F)(T*1);Q(F)(I*1),I;L	I,$59;V	a5;n	G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn4259(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a6
A E,r0+24(FP)
d
a5:
A	J,l0+8(FP)
A	O,l2+16(FP)
A	G,60a;C	44(J),I;A(I)(F*1),J;A$28,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn3912(SB)
B	m+0(FP),E
L	40(E),$0;V	a6
A	l0+8(FP),J
A	60a,G
A	l2+16(FP),O
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn4259(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a7;a6:W	E,E
A E,r0+24(FP)
d
a7:
A E,r0+24(FP)
d

TEXT ·Fn4261(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a1;B	32(E),F;C	64(J),I;A(I)(F*1),O;M	O,O;c	a1;C-1(O),N;A	N,(F)(I*1);L	O,$1;V	a1
B	E,m+0(FP)
A	J,l0+8(FP)
C	16(J),I;A	I,44a;A(I)(F*1),J;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn3743(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a0;B	32(F),I;A	44a,O;A	E,(I)(O*1)
A	l0+8(FP),O
S$20,O;A	O,44a;A(O)(I*1),J;B	F,E;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn3743(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a0;B	32(F),I;A	44a,O;A	E,(I)(O*1)
A	l0+8(FP),O
S$24,O;A	O,44a;A(O)(I*1),J;B	F,E;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn3743(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a0;B	32(F),I;A	44a,O;A	E,(I)(O*1)
A	l0+8(FP),O
S$28,O;A	O,44a;A(O)(I*1),J;B	F,E;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn3743(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a0;B	32(F),I;A	44a,O;A	E,(I)(O*1)
A	l0+8(FP),O
S$36,O;A	O,44a;A(O)(I*1),J;B	F,E;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn3743(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a0;B	32(F),G;A	44a,I;A	E,(G)(I*1)
A	l0+8(FP),I
A	I,I;B	I,48a;A(I)(G*1),J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn4157(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a0;B	32(G),F;B	48a,I;A	E,(F)(I*1);B	G,E
A	l0+8(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn4330(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a1;a0:W	E,E
A E,r0+16(FP)
d
a1:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn4279(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;S$16,J;A(J)(F*1),J;C	8(J),I;A(I)(F*1),I;M	I,I;c	a0;A	J,J;A(J)(F*1),J;C(J)(I*4),J;C-4(J),J;U	a3;a0:W	E,E;a1:
A E,r0+16(FP)
d
a2:v	I;S$-4,J;a3:A	J,O;A(O)(F*1),O;C	4(O),N;A(N)(F*1),N;C-179(N),T;L	T,$7;AZ	a4;D	T,G;A$1,T;AJ	G,T;M$161,T;c	a4;C	12(O),T;A(F)(T*1),T;L	T,$2;c	a7;a4:L	N,$197;AE	a5;A$64,O;U	a6;a5:AJ$5,N;B	·_consts+392(SB),O;S	N,O;A(O)(F*1),O;AQ$6,O;Am	DIB;Q	DIB,O;a6:AQ$0,O;AR	a0;L	I,$1;V	a2;U	a0;a7:A	O,E;U	a1

TEXT ·Fn4335(SB),$48-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);M	J,J;c	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;C	32(J),F;w$0,(G)(F*1);C	8(J),F;A$0,(G)(F*1);C	34(J),F;w$3,(G)(F*1);B	·_consts+400(SB),F;A(F)(G*1),F;C	4(J),I;A	F,(G)(I*1);B	·_consts+408(SB),F;A(F)(G*1),F;A	J,I;A	F,(G)(I*1);A$32768,J;B E,(g);A J,8a;R ·gcasmFwdFn4327(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),G
A	l0+8(FP),F
C	12(F),J;A	E,(G)(J*1);M	E,E;c	a0;C	36(F),J;A$1024,(G)(J*1);C	33(F),J;w$0,(G)(J*1);C	24(F),J;A	E,(G)(J*1);C	20(F),J;A	E,(G)(J*1);S$16,F;C	32768(E),J;A	J,(G)(F*1);W	E,E;U	a1;a0:A$2,E;a1:
A E,r0+16(FP)
d
a2:W	E,E
A E,r0+16(FP)
d
a3:A$3,E
A E,r0+16(FP)
d

TEXT ·Fn4623(SB),$40-20
H
B m+0(FP),E
D l0+8(FP),J
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	ae;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),I;C-32(N),O;A	O,80(E);C	28(J),O;A	O,28a;A(O)(I*1),N;M$15,N;c	a1;C	24(J),N;C	16(J),T;k	I,T;D(T),T;B	64(E),K;A(N)(I*1),G;j	K,T;AE	ad;B	56(E),I;AA$4,T;B(T)(I*1),N;B	8(T)(I*1),F;B	Ty7(SB),I;j	N,I;V	ac;B(F),I;A$-1,J;R	I
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),I;A	28a,O;A(O)(I*1),N
A	l0+8(FP),J
a1:AQ$4,N;AM	a2;C	24(J),N;C	16(J),T;k	I,T;D(T),T;B	64(E),K;A(I)(N*1),G;j	K,T;AE	ab;B	56(E),I;AA$4,T;B(T)(I*1),N;B	8(T)(I*1),F;B	Ty7(SB),I;j	N,I;V	aa;B(F),I;A$15,J;R	I
B	m+0(FP),I
L	40(I),$0;V	a4;M	E,E;Ak	a6;B	32(I),O;B	I,E
A	l0+8(FP),J
B	O,I;A	28a,O;a2:B$0,(I)(O*1);C	20(J),O;A(O)(I*1),O;M	O,O;V	a3;W	G,G;U	a7;a3:C	24(J),N;B	64(E),T;D	O,O;A(I)(N*1),J;j	T,O;AE	a9;B	56(E),I;AA$4,O;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty5(SB),I;j	N,I;V	a8;B(F),G;R	G
B	m+0(FP),G
L	40(G),$0;c	a5;a4:W	E,E
A E,r0+16(FP)
d
a5:A	E,F;B	G,E;A	F,G;U	a7;a6:B	I,E;A$-1,G;a7:S$32,80(E);A	G,E
A E,r0+16(FP)
d
a8:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);ad:R	Tbnd(SB);ae:U	ae

TEXT ·Fn4766(SB),$88-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(G),N;A(N)(F*1),T;C	4(G),K;A(K)(F*1),P;L	P,T;AE	a0;A	G,G;A(F)(G*1),G;U	a3;a0:C	12(G),T;A(T)(F*1),T;A	T,X;BM	T;L	P,T;AE	a1;A$-1,E;U	a4;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	N,68a;A	K,64a;A	G,N;B	N,72a;A(F)(N*1),J;C(P)(X*1),O;A	O,60a;A$1,G;W	I,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11479(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a5;M	E,E;V	a2;A$-1,E;U	a4;a2:B	32(F),F;A	64a,G;A	60a,J;A	J,(F)(G*1);B	72a,G;A	E,(F)(G*1);A	68a,G;A(G)(F*1),T
A	l0+8(FP),J
A	G,N;A	E,G;a3:C	1(T),I;A	I,(F)(N*1);S	T,G;A	G,G;w	BL,(F)(G*1);W	E,E;a4:
A E,r0+16(FP)
d
a5:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn4772(SB),$64-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;A(F)(G*1),I;M	I,I;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	F,48a;W	I,I;W	O,O;U	a2;a0:
d
a1:S$4,I;a2:C	12(J),N;A(N)(G*1),T;S	I,T;A	T,T;A(T)(G*1),T;C	4(T),K;A(K)(G*1),K;AQ$6,K;AR	a4;A	T,P;A(P)(G*1),X;C-1(X),Z;A	Z,(G)(P*1);L	X,$1;V	a4;A	N,44a;A	I,40a;A	O,36a;AQ$7,K;AM	a3;A	T,J;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;B	48a,F
A	l0+8(FP),J
A	40a,I;A	36a,O;A	44a,N;U	a4;a3:A	T,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),G;B	48a,F
A	l0+8(FP),J
A	40a,I;A	36a,O;A	44a,N;a4:n	O;A(G)(F*1),T;L	T,O;AZ	a1;A(G)(N*1),J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),G
A	l0+8(FP),F
S$4,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),G
A	l0+8(FP),F
S$8,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;c	a0;a5:
d

TEXT ·Fn4831(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;M	I,I;V	a2;C	16(J),I;A(I)(F*1),I;S$-16,I;A	I,I;A(I)(F*1),I;M	I,I;c	a1;C	44(I),J;A(J)(F*1),J;M	J,J;c	a0
A	G,l1+12(FP)
A	J,68a;B E,(g);R ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F
A	l1+12(FP),J
C	8(J),N;A$775,(F)(N*1);A	J,N;A	E,(F)(N*1);A	68a,I;S$16540,I;B	G,E;A$8455570,G;A$4,O;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11555(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;A	68a,N;S$16,N;f(F)(N*1),I
A	l1+12(FP),J
A$8468567,G;A$4,O;B E,(g);A J,8a;A G,12a;A O,16a;B I,24a;R ·gcasmFwdFn11550(SB)
B	m+0(FP),F
L	40(F),$0;V	a3
d
a0:C	8(G),E;A$2,(F)(E*1)
d
a1:W	J,J;A$9058008,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a3
d
a2:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:
d
a4:
d

TEXT ·Fn5031(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;M	I,I;V	a2;B	·_consts+416(SB),I;A(F)(I*1),J;M	J,J;c	a1
A	G,l1+12(FP)
A	J,52a;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;t$-8,J
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F;C	16(E),I;A	60a,O;A	O,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B$94489280513,N;B	N,(F)(I*1);M	O,O;c	a0;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	56a,E;B	64a,F;A	60a,O;a0:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	E,(F)(G*1);C(E)(O*1),E;C	20(E),E;A	E,E;w$0,(F)(E*1)
d
a1:C	8(G),E;A$1,(F)(E*1)
d
a2:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:
d
a4:
d

TEXT ·Fn5367(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	24(J),F;A	F,52a;A(F)(G*1),F;C	16(J),I;A(I)(G*1),G;BM	G;r$30,G;t$1,G;z	G,F;AJ$4,F;C	56(F),J;B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;A	E,48a;B	32(G),F;A	E,I;B	I,56a;B$0,(F)(I*1);C	8(E),J;A	J,44a;B	G,E
A	l0+8(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13598(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;A	48a,I;C	32(I),O;A$0,(F)(O*1);A	52a,N;A(N)(F*1),N;M	N,N;c	a4
A	l0+8(FP),T
C	19(T),K;Q(K)(F*1),K;AQ$1,K;AM	a0;C	216(T),K;A(K)(F*1),K;M	K,K;V	a1;a0:C	32(T),K;U	a2;a1:B	·_consts+160(SB),P;A(P)(F*1),P;S	K,P;A	P,P;A(P)(F*1),K;a2:A	K,K;A(K)(F*1),K;A	N,P;AJ$4,N;A	T,T;Q(T)(F*1),T;C	40(I),X;S	K,N;L	T,$1;V	ad;A	P,T;t$3,P;M	P,P;V	ab;U	a7;a3:W	E,E
A E,r0+16(FP)
d
a4:S$20,I;A(I)(F*1),I;L	I,$1073741824;AM	a5;A(O)(F*1),F;M	F,F;V	a6;A	44a,J;B E,(g);A J,8a;R ·gcasmFwdFn13538(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a3;U	a6;a5:A	44a,J;B E,(g);A J,8a;R ·gcasmFwdFn13497(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a3;a6:A$1,J;A$96,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),G;B	56a,F;A	E,(G)(F*1);B	·_consts+424(SB),F;A(F)(G*1),F;C	64(E),J;A	F,(G)(J*1);A	44a,E
A E,r0+16(FP)
d
a7:v	T;t$268435455,T;L	T,$3;AM	a9;U	a4;a8:S$64,X;A	T,K;a9:C	8(K),T;B(T)(F*1),T;C	8(X),P;B	T,(F)(P*1);A	K,T;B(T)(F*1),T;A	X,P;B	T,(F)(P*1);C	24(K),T;A	T,T;B(T)(F*1),T;C	24(X),P;A	P,P;B	T,(F)(P*1);C	16(K),T;A	T,T;B(T)(F*1),T;C	16(X),P;A	P,P;B	T,(F)(P*1);C	40(K),T;A	T,T;B(T)(F*1),T;C	40(X),P;A	P,P;B	T,(F)(P*1);C	32(K),T;A	T,T;B(T)(F*1),T;C	32(X),P;A	P,P;B	T,(F)(P*1);C	48(K),T;A	T,T;B(T)(F*1),T;C	48(X),P;A	P,P;B	T,(F)(P*1);C	56(K),T;A	T,T;B(T)(F*1),T;C	56(X),P;A	P,P;B	T,(F)(P*1);C	64(K),T;L	T,N;V	a8;U	a4;aa:v	P;ab:C	8(K),Z;B(Z)(F*1),Z;C	8(X),Y;B	Z,(F)(Y*1);A	K,Z;B(Z)(F*1),Z;A	X,Y;B	Z,(F)(Y*1);S$16,X;S$16,K;L	P,$1;V	aa;U	a7;ac:S$16,X;A	T,K;ad:C	4(K),T;A	T,T;A(T)(F*1),T;A	K,P;A(P)(F*1),P;C	8(K),Z;A	Z,Z;A(Z)(F*1),Z;C	8(X),Y;A	Y,Y;A	Z,(F)(Y*1);C	4(X),Y;A	Y,Y;A	T,(F)(Y*1);A	X,T;A	P,(F)(T*1);M$65280,Z;c	ae;A	P,T;n(F)(T*1);ae:C	12(K),T;A	T,T;A(T)(F*1),T;C	12(X),P;A	P,P;A	T,(F)(P*1);C	16(K),T;L	T,N;V	ac;U	a4

TEXT ·Fn5446(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
AD	AL,(E);B E,(g);R ·gcasmFwdFn11438(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a0;A	E,44a;B	32(G),F;C	16(E),I;A$17,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B	I,56a;B$94489280513,O;B	O,(F)(I*1);C	37(E),I;w$0,(F)(I*1);B	·_consts+432(SB),I;B(I)(F*1),I;C	20(E),O;B	I,(F)(O*1);B	·_consts+440(SB),I;B(I)(F*1),I;C	28(E),O;B	I,(F)(O*1);B	·_consts+448(SB),I;Q(F)(I*1),I;C	36(E),O;w	SIB,(F)(O*1)
A	l0+8(FP),J
A	E,F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn5444(SB);B 16a,E
B	m+0(FP),F
L	40(F),$0;V	a0;B	32(F),G;A	44a,J;C	4(J),I;Q(G)(I*1),I;AQ$6,I;AR	a2;B	56a,I;A(G)(I*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;V	a2;B	E,48a;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;c	a1;a0:W	E,E
A E,r0+16(FP)
d
a1:B	48a,E;a2:AN	E,E;BK	CL;Q	CL,E
A E,r0+16(FP)
d

TEXT ·Fn552(SB),$64-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
C	28(J),F;k	32(E),F;L(F),$0;c	a0;B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a1
d
a0:
A	G,l1+12(FP)
A$656,J;B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a1;A	E,52a;M	E,E;c	a2;B	32(G),F;A	E,J;W	I,I;U	a8;a1:
d
a2:B	G,E;B E,(g);R ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a1;B	32(G),F
A	l1+12(FP),I
C	8(I),O;A$775,(F)(O*1);A	I,O;A	E,(F)(O*1);A	52a,E;A$82,J;U	a4;a3:C-1(I),J;A	48a,E;S$8,E;a4:A	E,48a;A	J,44a;A	E,I;A(F)(I*1),J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn19057(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a1;M	E,E;V	a5;B	32(G),F;U	a6;a5:
A	l1+12(FP),J
A	E,F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11571(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),F;B	E,G;a6:A	44a,I;L	I,$1;V	a3;B	G,E;A	52a,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;V	a1
d
a7:S$64,I;S$32,E;a8:B	·_consts+24(SB),O;S	I,O;A(O)(F*1),O;C	28(E),N;A	N,N;A	O,(F)(N*1);B	·_consts+32(SB),O;S	I,O;A(O)(F*1),O;C	24(E),N;A	N,N;A	O,(F)(N*1);B	·_consts+40(SB),O;S	I,O;A(O)(F*1),O;C	20(E),N;A	N,N;A	O,(F)(N*1);B	·_consts+48(SB),O;S	I,O;A(O)(F*1),O;C	16(E),N;A	N,N;A	O,(F)(N*1);B	·_consts+56(SB),O;S	I,O;A(O)(F*1),O;C	12(E),N;A	N,N;A	O,(F)(N*1);B	·_consts+64(SB),O;S	I,O;A(O)(F*1),O;C	8(E),N;A	N,N;A	O,(F)(N*1);B	·_consts+72(SB),O;S	I,O;A(O)(F*1),O;C	4(E),N;A	N,N;A	O,(F)(N*1);B	·_consts+80(SB),O;S	I,O;A(O)(F*1),O;A	E,N;A	O,(F)(N*1);L	I,$1216;V	a7;C	640(J),I;A$24149824,E;A$2,O;U	aa;a9:v	O;S$16,E;S$8,I;aa:A	E,N;A(N)(F*1),N;A	I,T;A	N,(F)(T*1);C	12(E),N;A	N,N;A(N)(F*1),N;C	4(I),T;A	T,T;A	N,(F)(T*1);L	O,$1;V	a9;U	a2

TEXT ·Fn5758(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,76a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;A	I,N;C-8(O),T;A	T,(F)(N*1);A$8784403,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a2;B	32(F),N
A	l0+8(FP),T
S$16,T;A(T)(N*1),T;C	20(T),K;A(N)(K*1),K;A(K)(N*1),K;z	K,T;A	T,T;A(T)(N*1),T;M	T,T;c	a0;C	64(T),E;A(N)(E*1),E
A	l1+12(FP),G
C	8(G),J;A$4,(N)(J*1);A	G,G;B	E,(N)(G*1);U	a2;a0:B	·_consts+456(SB),T;A(T)(N*1),J;B	F,E;W	G,G;A$8520894,O;W	I,I;B E,(g);A J,8a;B G,16a;A O,24a;A I,28a;R ·gcasmFwdFn11991(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;c	a2;a1:
d
a2:A	76a,E;A	E,80(F)
d

TEXT ·Fn5876(SB),$120-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,80a;C-16(O),I;A	I,80(E);C	4(J),N;A(N)(F*1),T;C	24(T),K;A(K)(F*1),P;S$122,P;Q(F)(P*1),P;AQ$1,P;AR	a0;W	G,G;U	a2;a0:
A	J,l0+8(FP)
A	I,96a;A	N,108a;A	T,92a;A	K,104a;C-32(O),I;A	I,80(E);C-24(O),I;A	I,100a;B$0,(F)(I*1);S$-24,O;W	J,J;A$1000000000,G;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn37745(SB);D 32a,E
B	m+0(FP),F
B	32(F),I;A	100a,N;B(I)(N*1),N;A	92a,T;A	T,T;A	80a,G;S$-4,G;AG$1,N;B$-8543223759426509416,E;B	F,J;MULQ	N;AG$28,F;A	96a,N;A	N,80(J);A	104a,N;A(N)(I*1),N;S$4,N;A	F,(I)(N*1);A(T)(I*1),F;B	J,E;A	F,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn5833(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),P;A	80a,X;C-4(X),Z;A(Z)(P*1),Y;M	Y,Y;V	a1;A	108a,N;B	P,F;A	E,G
B	m+0(FP),E
U	a2;a1:A	E,84a;A	Z,104a;A	96a,K;A	K,X;A	Y,(P)(X*1);B	F,E
A	l0+8(FP),J
W	G,G;A$2,O;A$1,I;A$7,N;A$8635152,T;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;R ·gcasmFwdFn11193(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G;A	104a,F;A(F)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F;A	108a,N;A	84a,G;a2:A	G,88a;A(F)(N*1),J;B E,(g);A J,8a;R ·gcasmFwdFn5831(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:A	80a,F;A	F,80(G);A	88a,E
A E,r0+16(FP)
d

TEXT ·Fn6552(SB),$80-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),F;A	80(E),G;A	G,56a;C-32(G),I;A	I,80(E);C-16(G),I;A	I,68a;B$0,(F)(I*1);C-24(G),I;A	I,64a;B$0,(F)(I*1);S$-4,G;A	O,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn6499(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),N;L	E,$-1;c	a1;A	56a,G;C-4(G),T;A(T)(N*1),O;S$-24,G;B	F,E
A	l2+16(FP),J
A	l4+24(FP),I
B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn6550(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;L	E,$-1;c	a0;B	I,N;W	E,E;A	68a,I;U	a2;a0:B	I,N;a1:A	68a,I;A$2,(N)(I*1);A$-1,E;a2:
A	l2+16(FP),O
S$148,O;f(N)(O*1),O;M	O,O;V	a3;A(N)(I*1),G
A	l1+12(FP),J
C	8(J),I;A	G,(N)(I*1);A	64a,G;B(N)(G*1),G;A	J,J;B	G,(N)(J*1);U	a6;a3:A	E,60a
A	l3+20(FP),I
A	I,I;A(N)(I*1),J;A	56a,G;S$-24,G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13302(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a5;a4:W	E,E
A E,r0+32(FP)
d
a5:A	60a,E;a6:A	56a,G;A	G,80(F)
A E,r0+32(FP)
d

TEXT ·Fn6557(SB),$96-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
B	32(E),F;A	80(E),G;A	G,76a;C-32(G),I;A	I,80(E);C-8(G),I;A	I,84a;B$0,(F)(I*1);C-16(G),I;A	I,80a;B$0,(F)(I*1);S$-20,G;A	O,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn6499(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;B	32(F),N;M	E,E;AK	a0;A	84a,I;A$2,(N)(I*1);U	a1;a0:A	76a,J;C-20(J),T;k	T,N;D(N),O;S$-16,J
A	l4+24(FP),N
M	N,N;AW	R8B;Q	R8B,I;B	F,E
A	l2+16(FP),G
B E,(g);A J,8a;A G,12a;B O,16a;A I,24a;R ·gcasmFwdFn6553(SB);D 32a,E
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),N;B	E,F;A	84a,I;a1:
A	l2+16(FP),O
S$148,O;f(N)(O*1),O;M	O,O;V	a2;A(N)(I*1),G
A	l1+12(FP),J
C	8(J),I;A	G,(N)(I*1);A	80a,G;B(N)(G*1),G;A	J,J;B	G,(N)(J*1);U	a4;a2:
A	l3+20(FP),I
A	I,I;A(N)(I*1),J;A	76a,G;S$-16,G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13302(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+32(FP)
d
a4:A	76a,G;A	G,80(F);W	E,E
A E,r0+32(FP)
d

TEXT ·Fn664(SB),$72-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),O;A	I,N;z	O,I;B	32(E),O;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
C-32(N),I;A	I,80(E);M	G,G;c	a3;C	8(G),I;A	G,N;AI(O)(N*1),T;D(T),T;B	64(E),K;A(I)(O*1),G;j	K,T;AE	a7;B	56(E),O;AA$4,T;B(O)(T*1),K;B	8(O)(T*1),F;B	Ty7(SB),O;j	K,O;V	a6;A	I,52a;B	N,56a;B(F),I;s$-24;R	I;s$24
B	m+0(FP),I
L	40(I),$0;V	a2;M	E,E;c	a1;B	32(I),G;A	52a,F;A(F)(G*1),F;C	8(E),J;A	F,(G)(J*1);B	56a,F;B(G)(F*1),F;A	E,J;B	F,(G)(J*1);U	a5;a1:W	E,E;U	a5;a2:W	E,E
A E,r0+16(FP)
d
a3:B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E;M	E,E;c	a4;C	8(E),G;C	4(E),F;A	E,J
B	m+0(FP),I
B	32(I),O;A$0,(O)(G*1);A$332,(O)(F*1);A$333,(O)(J*1);U	a5;a4:
B	m+0(FP),I
W	E,E;a5:S$32,80(I)
A E,r0+16(FP)
d
a6:B	K,E;B	O,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn6978(SB),$72-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;B	·_consts+464(SB),I;S	O,I;A(F)(I*1),I;L	I,$36;V	a0
A	G,l1+12(FP)
A	O,l2+16(FP)
B	·_consts+472(SB),I;S	O,I;A(I)(F*1),J;B	·_consts+480(SB),I;S	O,I;A(I)(F*1),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn6495(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;V	a2;B	32(F),I;B	F,E
A	l1+12(FP),G
A	l2+16(FP),O
B	I,F;a0:A	O,I;A(F)(I*1),I;S$148,I;f(F)(I*1),I;L	I,$1;V	a1;C	81960(O),J;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11567(SB)
B	m+0(FP),F
L	40(F),$0;V	a3
d
a1:C	8(G),E;A$2,(F)(E*1)
d
a2:A	E,52a;A	E,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn37967(SB);y 16a,X0
B	m+0(FP),E
L	40(E),$0;V	a3;y	X0,56a;A	52a,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G
A	l2+16(FP),J
A	J,F;A(F)(G*1),F;S$148,F;f(F)(G*1),F;L	F,$1;V	a5;S$81960,J;y	56a,X0;B E,(g);A J,8a;y X0,16a;R ·gcasmFwdFn11569(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:
d
a4:
d
a5:
A	l1+12(FP),E
C	8(E),F;A$5,(G)(F*1);A	E,E;y	56a,X0;y	X0,(G)(E*1)
d

TEXT ·Fn6992(SB),$56-24
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);M	I,I;V	a3;B	32(E),F;A	O,I;A(F)(I*1),I;S$148,I;B	·_consts+464(SB),N;S	O,N;A(F)(N*1),N;f(F)(I*1),I;L	N,$58;c	a1;f	I,I;L	I,$1;V	a0;C	81960(O),J;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11567(SB)
B	m+0(FP),F
L	40(F),$0;V	a4
d
a0:C	8(G),E;A$2,(F)(E*1)
d
a1:f	I,I;L	I,$1;V	a2;B	·_consts+480(SB),I;S	O,I;B(F)(I*1),G;C	81960(O),J;B E,(g);A J,8a;B G,16a;R ·gcasmFwdFn11565(SB)
B	m+0(FP),F
L	40(F),$0;V	a4
d
a2:B	·_consts+480(SB),E;S	O,E;B(F)(E*1),E;C	8(G),J;A$4,(F)(J*1);A	G,G;B	E,(F)(G*1)
d
a3:A	O,J;A	J,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·Fn6978(SB)
B	m+0(FP),F
L	40(F),$0;c	a5;a4:
d
a5:
d

TEXT ·Fn7059(SB),$56-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(I)(F*1),I;M	I,I;V	a3;C	16(J),I;A(I)(F*1),I;C-16(I),N;A	N,N;A(F)(N*1),N;M	N,N;V	a1;B	·_consts+488(SB),I;A(I)(F*1),I;M	I,I;c	a0;S$16,I;A(I)(F*1),I;B	·_consts+496(SB),N;A(N)(F*1),F;L	F,I;c	a2;a0:W	J,J;A$8521472,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a4
d
a1:C-24(I),E;A	E,E;Q(F)(E*1),E;M	E,E;c	a2;C-32(I),E;A	E,E;A(F)(E*1),E;S$204,E;A(E)(F*1),E;M	E,E;c	a2;A	E,J;n(F)(J*1);C	8(G),J;A$776,(F)(J*1);A	G,G;A	E,(F)(G*1);a2:
d
a3:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a5;a4:
d
a5:
d

TEXT ·Fn7089(SB),$64-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(I)(F*1),I;M	I,I;V	a1;C	16(J),I;A(I)(F*1),I;S$-32,I;A	I,I;A(I)(F*1),J;C	48(J),I;A(I)(F*1),I;M	I,I;c	a0;C	136(J),I;A(I)(F*1),I;M	I,I;c	a3;C	148(J),O;A(O)(F*1),N;M	N,N;c	a7;U	a4;a0:B	·_consts+496(SB),I;A(I)(F*1),J;A$8643020,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2
d
a1:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a2
d
a2:
d
a3:A	J,E;n(F)(E*1);C	8(G),E;A$776,(F)(E*1);A	G,E;A	J,(F)(E*1)
d
a4:C	48(N),I;A(I)(F*1),I;M	I,I;c	a5;A	N,J;U	a3;a5:
A	G,l1+12(FP)
B E,(g);A J,8a;R ·gcasmFwdFn13227(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a2;B	32(G),F
A	l1+12(FP),G
A	E,J;U	a3;a6:A	N,I;a7:C	136(I),N;A(N)(F*1),N;M	N,N;V	a6;C	148(I),N;A(N)(F*1),T;M	T,T;c	a8;S$148,T;A$0,(F)(T*1);A$0,(F)(N*1);a8:A	J,(F)(N*1);A	I,(F)(O*1);A	I,N;U	a4

TEXT ·Fn7095(SB),$56-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(I)(F*1),I;M	I,I;V	a4;C	16(J),I;A(I)(F*1),I;S$-16,I;A	I,I;A(F)(I*1),I;M	I,I;V	a1;B	·_consts+488(SB),I;A(I)(F*1),I;M	I,I;c	a0;S$16,I;A(I)(F*1),I;B	·_consts+496(SB),N;A(N)(F*1),F;L	F,I;c	a2;a0:W	J,J;A$8521472,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a5
d
a1:C	8(I),E;A(F)(E*1),E;A(E)(F*1),E;A	G,J;A	E,(F)(J*1);C	4(E),J;Q(F)(J*1),J;AQ$6,J;AR	a3;A	E,E;n(F)(E*1);C	8(G),E;A$262,(F)(E*1);a2:
d
a3:C	8(G),E;A$6,(F)(E*1)
d
a4:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a6;a5:
d
a6:
d

TEXT ·Fn7107(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	16(J),P;A(P)(F*1),P;S$-16,P;A	P,P;A(P)(F*1),P;M	P,P;V	a1;B	·_consts+488(SB),I;A(I)(F*1),I;M	I,I;c	a0;S$16,I;A(I)(F*1),I;B	·_consts+496(SB),N;A(F)(N*1),F;L	F,I;c	a5;a0:W	J,J;A$8521472,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a4
d
a1:A	P,X;S$12,P;A(P)(F*1),P;C	12(P),Z;C	32(P),Y;A	P,I;Q(F)(I*1),I;A(X)(F*1),X;A(Z)(F*1),N;A(Y)(F*1),O;L	I,$2;V	a2;S$104,P;A(P)(F*1),F;U	a3;a2:W	F,F;a3:C	1(X),I;A$32,T;A	F,K;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;R ·gcasmFwdFn7073(SB)
B	m+0(FP),F
L	40(F),$0;c	a5;a4:
d
a5:
d

TEXT ·Fn7138(SB),$56-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(I)(F*1),I;M	I,I;V	a3;C	16(J),I;A(I)(F*1),I;S$-16,I;A	I,I;A(F)(I*1),I;M	I,I;c	a1;C	4(I),E;A(E)(F*1),E;t$12582912,E;L	E,$4194304;c	a0;C	8(I),E;A(E)(F*1),E;C	16(E),J;A(J)(F*1),J;M	J,J;V	a9;W	E,E;U	a7;a0:C	8(G),E;A$2,(F)(E*1)
d
a1:B	·_consts+488(SB),I;A(I)(F*1),I;M	I,I;c	a2;S$16,I;A(I)(F*1),I;B	·_consts+496(SB),N;A(N)(F*1),F;L	F,I;c	a6;a2:W	J,J;A$8521472,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a4
d
a3:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a5;a4:
d
a5:
d
a6:
d
a7:S$8,G;M	E,E;A$2,E;A$3,J;AC	J,E;A	E,(F)(G*1);U	a6;a8:v	J;a9:C(J)(E*1),I;C	19(I),I;A	I,O;Q(F)(O*1),O;L	O,$92;c	aa;L	J,$1;V	a8;W	E,E;U	a7;aa:A	I,E;U	a7

TEXT ·Fn7199(SB),$56-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(I)(F*1),I;M	I,I;V	a5;C	16(J),I;A(I)(F*1),I;S$-16,I;A	I,I;A(I)(F*1),I;M	I,I;V	a1;B	·_consts+488(SB),I;A(I)(F*1),I;M	I,I;c	a0;S$16,I;A(I)(F*1),I;B	·_consts+496(SB),N;A(N)(F*1),F;L	F,I;c	a2;a0:W	J,J;A$8521472,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a6
d
a1:C	16(I),E;A(E)(F*1),E;M$268435539,E;V	a4;C	228(I),E;A(E)(F*1),E;M	E,E;c	a3;S$4,E;A(E)(F*1),E;S$8,G;t$1,E;Aa$2,E;A	E,(F)(G*1);a2:
d
a3:C	8(G),E;A$3,(F)(E*1)
d
a4:C	8(G),E;A$2,(F)(E*1)
d
a5:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a7;a6:
d
a7:
d

TEXT ·Fn7302(SB),$56-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(I)(F*1),I;M	I,I;V	a4;C	16(J),I;A(I)(F*1),I;S$-16,I;A	I,I;A(F)(I*1),I;M	I,I;V	a1;B	·_consts+488(SB),I;A(I)(F*1),I;M	I,I;c	a0;S$16,I;A(I)(F*1),I;B	·_consts+496(SB),N;A(N)(F*1),F;L	F,I;c	a2;a0:W	J,J;A$8521472,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a5
d
a1:C	4(I),E;A(F)(E*1),E;A(E)(F*1),E;A	G,J;A	E,(F)(J*1);C	4(E),J;Q(F)(J*1),J;AQ$6,J;AR	a3;A	E,E;n(F)(E*1);C	8(G),E;A$262,(F)(E*1);a2:
d
a3:C	8(G),E;A$6,(F)(E*1)
d
a4:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a6;a5:
d
a6:
d

TEXT ·Fn7316(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	F,72a;S$-16,F;A	F,76a;A	F,80(E);A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn7152(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),F;B	·_consts+488(SB),N;A(F)(N*1),N;M	N,N;V	a3
A	l0+8(FP),N
S$16,N;A(N)(F*1),N;C-16(N),T;A	T,T;A(F)(T*1),T;M	T,T;c	a0;C	12(T),K;Q(F)(K*1),K;AQ$6,K;AR	a3;S$32,N;A(N)(F*1),N;S$24,T;A(T)(F*1),T;S$4,T;A(T)(F*1),T;A	76a,I;A	I,K;A	T,(F)(K*1);A	72a,T;S$-12,T;A	N,(F)(T*1);B	·_consts+496(SB),N;A(N)(F*1),J;W	G,G;A$8907171,O;B E,(g);A J,8a;B G,16a;A O,24a;A I,28a;R ·gcasmFwdFn11991(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a1;B	F,E;U	a3;a0:W	J,J;A$8521472,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;c	a2;a1:
d
a2:B	F,E;a3:A	72a,G;A	G,80(E)
d

TEXT ·Fn7352(SB),$88-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;B	·_consts+504(SB),I;Q(I)(F*1),I;L	I,$10;c	a0;W	E,E;U	a5;a0:B	·_consts+512(SB),I;A(I)(F*1),I;C	16(I),N;Q(N)(F*1),T;L	T,$7;c	a1;W	E,E;U	a5;a1:
B	E,m+0(FP)
S$8,I;A(I)(F*1),T;A	T,K;A(F)(K*1),F;L	F,$2;AR	a3
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,68a;A	I,64a;A	T,60a;B	K,72a;A	T,J;B E,(g);A J,8a;R ·gcasmFwdFn13279(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a4;B	32(G),F;A	68a,I;A$775,(F)(I*1);A	64a,I;A	E,(F)(I*1);A	60a,N;S$4,N;Q(N)(F*1),N;AQ$6,N;AM	a2
A	l1+12(FP),G
A	l0+8(FP),J
A	E,T
B	m+0(FP),E
U	a3;a2:B	72a,N;v(F)(N*1);A(I)(F*1),E
A	l1+12(FP),G
A	l0+8(FP),J
A	E,T
B	m+0(FP),E
a3:A	G,O;A	J,G;A	T,J;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13286(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a5;a4:W	E,E
A E,r0+16(FP)
d
a5:
A E,r0+16(FP)
d

TEXT ·Fn7362(SB),$0-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),E;A$-128,G;U	a1;a0:S$16,G;a1:B	·_consts+520(SB),F;S	G,F;A(F)(E*1),F;M	F,F;c	a5;B	·_consts+528(SB),F;S	G,F;A(F)(E*1),F;M	F,F;c	a4;B	·_consts+536(SB),F;S	G,F;A(F)(E*1),F;M	F,F;c	a3;B	·_consts+544(SB),F;S	G,F;A(F)(E*1),F;M	F,F;c	a2;L	G,$-16;V	a0
d
a2:S$27823116,G;U	a6;a3:S$27823112,G;U	a6;a4:S$27823108,G;U	a6;a5:S$27823104,G;a6:A	G,G;A	J,(E)(G*1)
d

TEXT ·Fn7391(SB),$40-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),O;A	I,N;z	O,I;L	I,$65536;AK	a0;R Hp7(SB);U	aa;a0:
B	E,m+0(FP)
B	32(E),I;C-32(N),O;A	O,80(E);C	28(J),O;A(O)(I*1),O;M	O,O;V	a5;B	·_consts+552(SB),O;A(I)(O*1),O;L	O,$2;V	a3;B	·_consts+560(SB),O;A(O)(I*1),O;M	O,O;V	a1;B	·_consts+568(SB),O;Q(I)(O*1),O;AQ$0,O;AM	a2;a1:B	·_consts+576(SB),O;A(I)(O*1),O;S$8,O;k	O,I;D(I),I;B	64(E),O;j	O,I;AE	a9;B	56(E),O;AA$4,I;B(O)(I*1),N;B	8(O)(I*1),F;B	Ty5(SB),J;j	N,J;V	a8
A	G,l1+12(FP)
B(F),G;A$27996956,J;s$-8;R	G;s$8
B	m+0(FP),G
L	40(G),$0;V	a7;B	32(G),I;B	G,E
A	l1+12(FP),G
a2:B	·_consts+552(SB),F;A$1,(I)(F*1);A$3,F;U	a4;a3:A$2,F;a4:S$8,G;A	F,(I)(G*1);U	a6;a5:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a7;B	G,E;a6:S$32,80(E)
d
a7:
d
a8:B	N,E;B	Ty2(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:U	aa

TEXT ·Fn7481(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;M	I,I;V	a3;C	16(J),I;A(I)(F*1),J;C-32(J),I;A	I,I;Q(I)(F*1),N;M	N,N;c	a0;A	J,60a;B	I,64a;S$-40,J;B E,(g);A J,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;B	32(E),F;B	64a,I;A$0,(F)(I*1);A	60a,J;a0:C-72(J),I;A	I,N;A(N)(F*1),N;M	N,N;c	a2;A	N,N;A(N)(F*1),N;M	N,N;c	a2;C-44(J),T;A	T,T;A(T)(F*1),T;L	T,$3;AZ	a1;B	·_consts+584(SB),K;S	K,T;Q(T)(F*1),T;S	N,T;A	T,T;A(T)(F*1),N;a1:A	I,J;A	N,G;A$1,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn7461(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4
d
a2:W	J,J;A$9022258,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a4
d
a3:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a5;a4:
d
a5:
d

TEXT ·Fn7488(SB),$120-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;A	J,I;B	I,96a;Q(I)(F*1),N;L	N,$2;V	a2;B	·_consts+144(SB),N;A(N)(F*1),N;S$304,N;A(N)(F*1),G;A	G,76a;C	8(G),N;B(N)(F*1),T;AN	T,T;V	a0;A	N,84a;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),F;A	84a,G;B(G)(F*1),T;A	76a,G
A	l0+8(FP),J
B	96a,I;a0:C	64(J),N;A(F)(N*1),N;C	60(J),K;A(K)(F*1),K;Aa	T,K;C(N)(K*4),K;A	K,K;A(K)(F*1),K;L	K,$-1;c	a1;C(N)(K*1),P;C	24(P),P;A	P,P;A(P)(F*1),P;S	N,K;L	P,G;c	ai;A	N,64a;B	T,88a;U	aj;a1:W	G,G;U	ah;a2:W	G,G;a3:A	G,80a;C	24(J),G;A	G,84a;A(G)(F*1),G;C	16(J),I;A(F)(I*1),F;BM	F;r$30,F;t$1,F;z	F,G;AJ$4,G;C	120(G),J;B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a7;A	E,68a;B	32(G),F;B	F,104a;A	E,J;A$72,O;B	G,E;W	G,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);A	68a,J;C	64(J),F;A	80a,I;B	104a,N;A	I,(N)(F*1);S$72,J;A	J,60a
B	m+0(FP),E
A	l0+8(FP),G
B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13598(SB)
B	m+0(FP),F
L	40(F),$0;V	a7;B	32(F),G;A	68a,F;C	96(F),J;A$0,(G)(J*1);A	84a,J;A(J)(G*1),J;M	J,J;c	a8
A	l0+8(FP),I
C	19(I),O;Q(O)(G*1),O;AQ$1,O;AM	a4;C	216(I),O;A(O)(G*1),O;M	O,O;V	a5;a4:S$32,I;U	a6;a5:B	·_consts+160(SB),N;A(N)(G*1),N;S	N,O;A	O,O;A(O)(G*1),I;a6:A	I,I;A(I)(G*1),I;A	J,O;AJ$4,J;B	96a,N;Q(N)(G*1),N;S$104,F;S	I,J;L	N,$1;V	af;A	O,N;t$3,O;M	O,O;V	ad;U	a9;a7:W	E,E
A E,r0+16(FP)
d
a8:A	60a,E
A E,r0+16(FP)
d
a9:C-1(N),O;t$268435455,O;L	O,$3;AM	ab;U	a8;aa:S$64,F;ab:C	8(I),O;B(O)(G*1),O;C	8(F),N;B	O,(G)(N*1);A	I,O;B(O)(G*1),O;A	F,N;B	O,(G)(N*1);C	24(I),O;A	O,O;B(O)(G*1),O;C	24(F),N;A	N,N;B	O,(G)(N*1);C	16(I),O;A	O,O;B(O)(G*1),O;C	16(F),N;A	N,N;B	O,(G)(N*1);C	40(I),O;A	O,O;B(O)(G*1),O;C	40(F),N;A	N,N;B	O,(G)(N*1);C	32(I),O;A	O,O;B(O)(G*1),O;C	32(F),N;A	N,N;B	O,(G)(N*1);C	48(I),O;A	O,O;B(O)(G*1),O;C	48(F),N;A	N,N;B	O,(G)(N*1);C	56(I),O;A	O,O;B(O)(G*1),O;C	56(F),N;A	N,N;B	O,(G)(N*1);S$64,I;L	I,J;V	aa;U	a8;ac:v	O;ad:C	8(I),T;B(T)(G*1),T;C	8(F),K;B	T,(G)(K*1);A	I,T;B(T)(G*1),T;A	F,K;B	T,(G)(K*1);S$16,F;S$16,I;L	O,$1;V	ac;U	a9;ae:S$16,F;af:C	4(I),O;A	O,O;A(O)(G*1),O;A	I,N;A(N)(G*1),N;C	8(I),T;A	T,T;A(T)(G*1),T;C	8(F),K;A	K,K;A	T,(G)(K*1);C	4(F),K;A	K,K;A	O,(G)(K*1);A	F,O;A	N,(G)(O*1);M$65280,T;c	ag;A	N,O;n(G)(O*1);ag:C	12(I),O;A	O,O;A(O)(G*1),O;C	12(F),N;A	N,N;A	O,(G)(N*1);S$16,I;L	I,J;V	ae;U	a8;ah:A	G,G;A(F)(G*1),G;C	12(G),O;A(F)(O*1),O;B	·_consts+592(SB),N;A(N)(F*1),N;L	N,O;V	a3;U	a2;ai:A	K,G;U	ah;aj:C	16(K),X;B(F)(X*1),X;j	X,T;V	ak;M	P,P;c	ak;C	16(P),X;A(F)(X*1),O;C	16(G),X;A(F)(X*1),X;L	X,O;V	ak;A	K,72a;C	20(P),J;S$20,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37983(SB);D 24a,E
B	m+0(FP),F
B	32(F),I;M	E,E;c	am;B	F,E;A	76a,G
A	l0+8(FP),J
A	64a,N;B	88a,T;A	72a,K;B	I,F;B	96a,I;ak:S$12,K;A(F)(K*1),K;L	K,$-1;c	al;C(K)(N*1),P;C	24(P),P;A	P,P;A(F)(P*1),P;S	N,K;L	P,G;V	aj;U	ai;al:W	G,G;U	ah;am:B	F,E
A	l0+8(FP),J
B	I,F;A	72a,K;B	96a,I;U	ai

TEXT ·Fn768(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,64a;C-16(O),I;A	I,80(E);C-1(O),N;A	N,68a;w$0,(F)(N*1);C	16(J),N;C	28(J),T;A(T)(F*1),J;A	I,T;C-1(O),K;A(N)(F*1),N;A	N,60a;A	K,(F)(T*1);A$9136266,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a4;B	32(F),N;A	60a,T;S$-71,T;A	T,T;Q(T)(N*1),K
A	l1+12(FP),P
S$8,P;M	K,K;A$2,K;A$3,X;AC	X,K;A	K,(N)(P*1);A	68a,K;Q(K)(N*1),P;M	P,P;c	a0;A$1,E;U	a3;a0:B	T,72a;B	F,E;A$9399073,J;A$8192,G;A$9045124,O;W	I,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
L	40(F),$0;c	a2;a1:
d
a2:B	32(F),N;A	68a,E;Q(E)(N*1),E;B	72a,T;a3:w	AL,(N)(T*1);a4:A	64a,E;A	E,80(F)
d

TEXT ·Fn7858(SB),$88-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
AD	AL,(E);S$2,J;A	J,60a;W	G,G;A$108,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn37982(SB);D 24a,E;M	E,E;V	a0
B	m+0(FP),E
A	l2+16(FP),J
A$8827746,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn7834(SB)
B	m+0(FP),F
L	40(F),$0;V	a1
d
a0:
A	l0+8(FP),G
z	G,E;A	E,68a;C	26(E),J;t$-8,J
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:A	68a,O;C-2(O),F;B	32(G),I;C	16(E),N;A	F,(I)(N*1);C	8(E),N;B$0,(I)(N*1);A	E,N;B$94489280513,T;B	T,(I)(N*1);L	O,$2;c	a3;A	E,64a;B	I,72a;C	20(E),J;B	G,E;A	60a,G;A	F,O;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	64a,E;B	72a,I;A	68a,O;a3:
A	l1+12(FP),G
C	8(G),F;A$262,(I)(F*1);A	G,G;A	E,(I)(G*1);C(O)(E*1),E;C	18(E),E;A	E,E;w$0,(I)(E*1)
d

TEXT ·Fn7942(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
C	28(J),F;k	32(E),F;L(F),$0;c	a0;B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a1
d
a0:
A	G,l1+12(FP)
B E,(g);R ·gcasmFwdFn11443(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a1;A	E,60a;B	32(G),F;C	16(E),I;A$64,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B$94489280513,O;B	O,(F)(I*1);C	20(E),J;A	J,56a;B	G,E;A$32,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37028(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A	60a,J;S$52,J;A	56a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn36997(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;c	a3;B	F,E;A	60a,J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B	32(E),F;k	·_consts+600(SB),F;A(F),J;A$8647430,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a2;a1:
d
a2:
d
a3:B	32(F),E
A	l1+12(FP),G
A	G,F;A	60a,J;A	J,(E)(F*1);C	84(J),F;w$0,(E)(F*1);C	4(J),F;A(E)(F*1),F;S$8,G;M$64,F;A$262,F;A$6,J;AC	J,F;A	F,(E)(G*1)
d

TEXT ·Fn7953(SB),$48-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	F,32a;C-32(F),I;C	28(J),O;k	32(E),O;A	I,80(E);L(O),$0;c	a0;B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a1;A	32a,J;U	a3;a0:
A	G,l1+12(FP)
A	I,36a;A	I,J;A$32,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37028(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;B E,(g);R ·gcasmFwdFn11440(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),F;C	16(E),J;A$32,(F)(J*1);C	8(E),J;B$0,(F)(J*1);A	E,J;B$94489280513,I;B	I,(F)(J*1);C	52(E),J;w$0,(F)(J*1)
A	l1+12(FP),J
C	8(J),I;A$262,(F)(I*1);A	J,J;A	E,(F)(J*1);A	36a,J;A	J,J;B(F)(J*1),J;C	20(E),I;B	J,(F)(I*1);A	32a,J;C-24(J),I;B(I)(F*1),I;C	28(E),O;B	I,(F)(O*1);C-16(J),I;B(I)(F*1),I;C	36(E),O;B	I,(F)(O*1);C-8(J),I;B(I)(F*1),I;S$44,E;B	I,(F)(E*1);a3:A	J,80(G)
d

TEXT ·Fn8007(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
C	28(J),F;k	32(E),F;L(F),$0;c	a0;B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a1
d
a0:
A	G,l1+12(FP)
A$3608,J;B E,(g);A J,8a;R ·Fn11454(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a1;A	E,68a;B	32(G),F;C	16(E),I;A$3584,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B$94489280513,O;B	O,(F)(I*1);A	80(G),J;A	J,60a;S$-64,J;A	J,64a;A	J,80(G);B	G,E;A$64,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn37028(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A	68a,J;C	2420(J),F;C	20(J),G;A	F,J;A	64a,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn36931(SB);D 24a,E
B	m+0(FP),F
B	32(F),I;A	80(F),N;S$-4,N;A	64a,T;A	T,(I)(N*1);W	E,E;U	a3;a1:
d
a2:S$4,E;a3:A(N)(I*1),G;S	E,G;A	G,G;w$0,(I)(G*1);A(N)(I*1),G;C(G)(E*1),G;C	1(G),G;A	G,G;w$0,(I)(G*1);A(N)(I*1),G;C(G)(E*1),G;C	2(G),G;A	G,G;w$0,(I)(G*1);A(N)(I*1),G;C(G)(E*1),G;C	3(G),G;A	G,G;w$0,(I)(G*1);L	E,$60;V	a2;A	60a,E;A	E,80(F)
A	l1+12(FP),E
C	8(E),G;A$262,(I)(G*1);A	E,E;A	68a,G;A	G,(I)(E*1);C	3604(G),E;w$0,(I)(E*1)
d

TEXT ·Fn8027(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,60a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;A	I,N;C-4(O),T;A	T,(F)(N*1);A$9223099,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;L	E,$-1;c	a5;B	32(F),I;A	60a,O;S$-4,O;A	O,68a;A(O)(I*1),J;B	F,E;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13712(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;A	E,64a;B	32(F),I;A	68a,O;A(O)(I*1),J;A	E,G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11716(SB);D 16a,E
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),G;A	64a,J;C	4(J),F;A(F)(G*1),F;AQ$6,F;AM	a0;B	E,F;U	a5;a0:A	J,I;A(I)(G*1),O;C-1(O),N;A	N,(G)(I*1);L	O,$1;c	a1;B	E,F;U	a5;a1:AQ$7,F;AM	a2;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),F
U	a5;a2:B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:
d
a4:B	G,F;a5:A	60a,E;A	E,80(F)
d

TEXT ·Fn8055(SB),$88-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),G;A	G,68a;C-16(G),N;A	N,80(E);C	16(J),N;B	·_consts+608(SB),T;A(T)(F*1),T;C-4(G),K;C	28(J),P;A(N)(F*1),N;A	T,(F)(K*1);A(F)(P*1),F;L	F,$1;c	a0;A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a3;W	G,G;W	F,F;U	a2;a0:A	N,64a;A	K,76a;S$48,J;A	J,72a;S$-4,G;A$1,O;W	I,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11519(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;c	a1;B	32(F),E;A	76a,G;A(G)(E*1),G;A	64a,J;S$-4,J;A	J,J;A	G,(E)(J*1);U	a4;a1:B	F,E;A$1,G;A	72a,F;a2:A$1,J;W	O,O;A	O,I;A	F,N;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:
d
a4:A	68a,E;A	E,80(F)
d

TEXT ·Fn8094(SB),$64-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(J),I;Q(I)(F*1),I;L	I,$8;V	a1;C	8(G),I;Q(I)(F*1),I;L	I,$8;V	a1;A	J,I;A(I)(F*1),I;C	20(I),O;A(O)(F*1),O;S$96,O;A(O)(F*1),O;A	G,N;A(N)(F*1),N;C	20(N),T;A(T)(F*1),T;S$96,T;A(T)(F*1),F;L	F,O;V	a1
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,52a;A	N,48a;C-56(I),J;B E,(g);A J,8a;R ·gcasmFwdFn8039(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F;A	E,I;A	48a,J;S$-56,J;A(I)(F*1),F;A	F,44a;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn8039(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F;A	E,I;A(I)(F*1),F;A	F,40a;B	G,E;A	44a,J;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13686(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;M	E,E;V	a2;B	32(F),I;A	52a,O;S$24,O;A(O)(I*1),O;A	44a,N;L	O,N;c	a0;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
U	a1;a0:A	48a,O;S$24,O;A(O)(I*1),I;A	40a,O;L	I,O;c	a4;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
a1:B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13586(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a3;a2:
A E,r0+16(FP)
d
a3:W	E,E
A E,r0+16(FP)
d
a4:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn8258(SB),$56-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	48(J),F;A(F)(G*1),F;S$-24,F;A	F,F;C	88(J),I;C	80(J),O;A(O)(G*1),N;A(F)(G*1),F;A(I)(G*1),I;M	N,N;c	a0;S$20,N;A(N)(G*1),T;C-1(T),K;A	K,(G)(N*1);L	T,$1;V	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	F,40a;A	I,36a;A	O,44a;A(O)(G*1),J;B E,(g);A J,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;B	32(G),G;A	40a,F
A	l0+8(FP),J
A	36a,I;A	44a,O;a0:AQ$1,I;AM	a1;C	8(F),E;A(G)(E*1),E;v	E;S$4,F;U	a2;a1:W	E,E;a2:S$84,J;A	E,(G)(J*1);A	F,E;A(G)(E*1),E;A	E,(G)(O*1);M	E,E;c	a3;S$20,E;n(G)(E*1);a3:
d
a4:
d

TEXT ·Fn8281(SB),$96-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;C-16(I),X;A	X,80(E);C-8(J),Z;A	Z,Z;A(Z)(F*1),Z;M	Z,Z;V	a0;S$-32,J;A	J,J;B(J)(F*1),J;A	G,G;B	J,(F)(G*1);U	a4;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
A	I,80a;A	X,84a;C	16(J),Y;A(Y)(F*1),O;A	J,G;A	X,I;W	N,N;A	N,T;A	N,K;A	N,P;A	Z,J;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn12023(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;B	32(E),F;A	80a,I;C-8(I),O;Q(F)(O*1),O;M	O,O;V	a1
A	l1+12(FP),G
A	G,G;B$0,(F)(G*1);U	a4;a1:L	O,$4;V	a2;A	84a,J;A	J,G;B(G)(F*1),G;U	a3;a2:A	84a,J;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),F
L	40(F),$0;V	a5;B	32(F),G;A	84a,J;B	G,F;B	E,G
B	m+0(FP),E
a3:
A	l1+12(FP),I
A	I,I;B	G,(F)(I*1);B E,(g);A J,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),G
L	40(G),$0;V	a5;B	G,E;A	80a,I;a4:A	I,80(E);W	E,E
A E,r0+16(FP)
d
a5:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn8306(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,60a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;A	I,N;C-8(O),T;A	T,(F)(N*1);A$8805266,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;L	E,$-1;V	a0;A	60a,N;U	a4;a0:B	32(F),I;A	60a,N;C-8(N),T;B(I)(T*1),K;t$3,K;B	K,(I)(T*1);AN	K,K;c	a1
A	l0+8(FP),E
S$16,E;A(E)(I*1),E;S$-12,E;A	E,E;A	K,(I)(E*1)
A	l1+12(FP),E
C	8(E),G;A$4,(I)(G*1);A	E,E;B	K,(I)(E*1);U	a4;a1:B	·_consts+616(SB),N;A(N)(I*1),J;B	F,E;A$8862393,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a3;a2:
d
a3:A	60a,N;a4:A	N,80(F)
d

TEXT ·Fn8352(SB),$56-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),I;A	96(E),N;A	I,T;z	N,I;L	I,$65536;AK	a0;R Hp7(SB);U	a8;a0:
B	E,m+0(FP)
B	32(E),I;C-32(T),N;A	N,80(E);C	28(J),N;A(I)(N*1),N;M	N,N;V	a3;C	16(J),N;A(N)(I*1),N;C-88(N),T;A	T,T;A(T)(I*1),T;M	T,T;c	a2;C-84(N),O;A	O,O;A(O)(I*1),O;C(O)(O*4),O;C(T)(O*8),O;A	O,O;A(O)(I*1),J;C	64(J),O;A(O)(I*1),O;S$12,O;A(O)(I*1),O;M	O,O;c	a1;B	64(E),I;D	O,O;j	I,O;AE	a7;B	56(E),I;AA$4,O;B(I)(O*1),N;B	8(I)(O*1),F;B	Ty1(SB),I;j	N,I;V	a6;B(F),I;s$-24;R	I;s$24
B	m+0(FP),I
L	40(I),$0;V	a5;U	a4;a1:S$8,G;A$1,(I)(G*1);B	E,I;U	a4;a2:W	J,J;A$9057933,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a5;B	F,I;U	a4;a3:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;V	a5;B	G,I;a4:S$32,80(I)
d
a5:
d
a6:B	N,E;B	I,J;B	Ty2(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:U	a8

TEXT ·Fn8359(SB),$112-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),X;A(F)(X*1),X;M	X,X;V	a3;C	16(J),X;A(X)(F*1),X;C-88(X),Z;A	Z,Z;A(Z)(F*1),Z;M	Z,Z;c	a2;S$-84,X;A	X,X;A(X)(F*1),X;C(X)(X*4),X;C(Z)(X*8),Y;C	16(Y),Y;A	Y,Y;Q(Y)(F*1),Y;M	Y,Y;c	a1
A	G,l1+12(FP)
C(Z)(X*8),Y;C	8(Y),Y;A	Y,Y;A(Y)(F*1),J;C(Z)(X*8),Y;C	24(Y),Y;A	Y,Y;A(Y)(F*1),F;A$0,56a;C(Z)(X*8),O;C	36(O),O;A$8761118,I;A$11,N;A	G,T;W	K,K;A	K,P;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;A 56a,X;A X,40a;R ·gcasmFwdFn13433(SB);D 48a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),E
A	l1+12(FP),G
S$8,G;Q(G)(E*1),F;M	F,F;V	a0;A$1,(E)(G*1);a0:
d
a1:C	8(G),E;A$1,(F)(E*1)
d
a2:W	J,J;A$9057933,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a4
d
a3:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a5;a4:
d
a5:
d

TEXT ·Fn8402(SB),$112-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),X;A(X)(F*1),X;M	X,X;V	a3;C	16(J),X;A(X)(F*1),J;C-56(J),X;A	X,X;A(F)(X*1),X;L	X,$-1;c	a2;C-88(J),X;A	X,X;Q(F)(X*1),X;M	X,X;c	a1;L	X,$7;c	a0;B	·_consts+624(SB),X;A(X)(F*1),F;A$0,56a;W	O,O;A$8475589,I;A$6,N;A	G,T;A	O,K;A	O,P;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;A 56a,X;A X,40a;R ·gcasmFwdFn13433(SB);D 48a,E
B	m+0(FP),F
L	40(F),$0;V	a4
d
a0:C-96(J),E;A	E,E;A(F)(E*1),E;S$24,E;A(E)(F*1),E;S$8,G;M	E,E;A$2,E;A$3,J;AC	J,E;A	E,(F)(G*1)
d
a1:C	8(G),E;A$2,(F)(E*1)
d
a2:W	J,J;A$9057933,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a4
d
a3:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a5;a4:
d
a5:
d

TEXT ·Fn8408(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	28(J),N;A(N)(F*1),J;A	I,N;C-8(O),T;A	T,(F)(N*1);A$8805266,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a3;B	32(F),I
A	l0+8(FP),N
S$16,N;A(N)(I*1),J;C-56(J),N;A	N,N;A(I)(N*1),N;L	N,$-1;V	a0;B	F,E;W	J,J;A$9057933,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a1;U	a3;a0:A	J,60a;A	56a,O;S$-8,O;B(O)(I*1),G;S$-128,J;B	F,E;B E,(g);A J,8a;B G,16a;R ·gcasmFwdFn8405(SB)
B	m+0(FP),F
L	40(F),$0;c	a2;a1:
d
a2:B	32(F),E;A	60a,G;S$-64,G;A	G,G;B(G)(E*1),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a3:A	56a,E;A	E,80(F)
d

TEXT ·Fn8444(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(I)(F*1),I;M	I,I;V	a5;C	16(J),I;A(I)(F*1),I;C-56(I),N;A	N,N;A(N)(F*1),N;L	N,$-1;V	a0;W	J,J;A$9057933,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a6
d
a0:
A	G,l1+12(FP)
C-48(I),G;A	G,G;A(G)(F*1),J;A	J,56a;S$-56,J;A	J,52a;B E,(g);A J,8a;R ·gcasmFwdFn8039(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a6;B	32(G),F;A	E,I;A	56a,O;S$-36,O;A	O,O;A(O)(F*1),N;A(I)(F*1),J;L	N,$-1;V	a1;A	J,60a;B	O,64a;B	G,E;A	52a,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn8050(SB)
B	m+0(FP),F
L	40(F),$0;V	a6;B	32(F),F;B	64a,E;A(E)(F*1),N;A	60a,J;a1:B	·_consts+632(SB),E;C	20(J),G;C(N)(N*2),I;AJ$2,I;S(F)(E*1),I;C	4(I),E;A	E,E;C	8(J),I;A(F)(I*1),I;A(G)(F*1),G;A(F)(E*1),E;AQ$2,I;AM	a3;L	E,G;AM	a2;C	16(J),O;A	E,N;AJ$4,N;S(F)(O*1),N;C	8(N),O;U	aj;a2:
A	l1+12(FP),E
S$8,E;A$1,(F)(E*1);U	a8;a3:L	E,G;AM	a4;C	16(J),O;A	E,N;AJ$5,N;S(F)(O*1),N;C	8(N),O;U	aa;a4:
A	l1+12(FP),E
S$8,E;A$1,(F)(E*1);U	a8;a5:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a7;a6:
d
a7:
d
a8:
d
a9:S$32,O;aa:A	O,N;Q(N)(F*1),N;M	N,N;V	ab;n	E;L	G,E;V	a9
A	l1+12(FP),G
A$1,E;U	ah;ab:L	E,G;AR	ac
A	l1+12(FP),E
S$8,E;A$1,(F)(E*1);U	a8;ac:AQ$2,I;AM	ad
A	l1+12(FP),G
A	G,J;A	E,E;B	E,(F)(J*1);U	ag;ad:C	16(J),G;AJ$5,E;S(F)(G*1),E;C	24(E),G;A(G)(F*1),G;M	G,G;c	af
A	l1+12(FP),E
A	E,J;A	G,(F)(J*1);C	4(G),J;Q(J)(F*1),J;AQ$6,J;AR	ae;A	G,G;n(F)(G*1);S$8,E;A$262,(F)(E*1);U	a8;ae:S$8,E;A$6,(F)(E*1);U	a8;af:S$16,E;B(F)(E*1),E
A	l1+12(FP),G
A	G,J;B	E,(F)(J*1);ag:A$4,E;ah:S$8,G;A	E,(F)(G*1);U	a8;ai:S$16,O;aj:A	O,N;Q(N)(F*1),N;M	N,N;V	ab;n	E;L	G,E;V	ai
A	l1+12(FP),G
A$1,E;U	ah

TEXT ·Fn8473(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),T;A(T)(F*1),T;L	T,$1;V	a4;C	56(J),T;Q(T)(F*1),T;C	48(J),K;L	T,$8;c	a0;A$9,G;A$1,F;A$18,J;U	a5;a0:C	16(J),I;A(I)(F*1),J;A	J,68a;S$-88,J;A	K,I;A(I)(F*1),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn8474(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a6;B	32(F),E;B	·_consts+488(SB),G;A(G)(E*1),G;M	G,G;V	a7;A	68a,G;C-68(G),F;C-80(G),J;Q(J)(E*1),J;C-24(G),I;A(F)(E*1),F;AQ$2,J;AM	a2;M	F,F;c	a1;C-72(G),J;A(E)(J*1),J;S$8,J;W	O,O;U	ae;a1:A	I,F;A$0,(E)(F*1);U	a8;a2:M	F,F;c	a3;C-72(G),J;A(E)(J*1),J;S$8,J;W	O,O;U	aa;a3:A	I,F;A$0,(E)(F*1);U	a8;a4:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;A$1,G;W	F,F;W	J,J;W	K,K;a5:W	O,O;A	J,I;A	K,N;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;V	a6
d
a6:
d
a7:
d
a8:S$-32,G;A	G,G;B$0,(E)(G*1);U	a7;a9:S$32,J;aa:A	J,N;Q(N)(E*1),N;M	N,N;V	ab;n	O;L	F,O;V	a9;U	ac;ab:A	I,F;A	O,(E)(F*1);U	a8;ac:A	F,O;U	ab;ad:S$16,J;ae:A	J,N;Q(N)(E*1),N;M	N,N;V	ab;n	O;L	F,O;V	ad;U	ac

TEXT ·Fn8477(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,56a;C-16(O),I;A	I,80(E);C	16(J),N;C	28(J),T;A(T)(F*1),J;B	·_consts+640(SB),T;A(T)(F*1),T;C-12(O),K;A	I,P;C-4(O),X;A(N)(F*1),N;A	N,60a;A	T,(F)(K*1);A	X,(F)(P*1);A$9242667,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a0;L	E,$-1;c	a2;B	32(F),I;A	56a,O;S$-4,O;A(I)(O*1),O;A(O)(I*1),G;A	60a,J;S$-88,J;S$-88,G;B	F,E;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn8478(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;c	a1;a0:
d
a1:L	E,$-1;c	a2;B	32(F),E;A	60a,G;S$-64,G;A	G,G;A(E)(G*1),G
A	l1+12(FP),J
C	8(J),I;A$4,(E)(I*1);A	J,J;B	G,(E)(J*1);a2:A	56a,E;A	E,80(F)
d

TEXT ·Fn8482(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,60a;C-16(O),I;A	I,80(E);C	16(J),N;C-8(O),T;A	T,68a;C	28(J),K;A	I,P;C-8(O),X;A(N)(F*1),N;A	N,64a;B$0,(F)(T*1);A(K)(F*1),J;A	X,(F)(P*1);A$8784403,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;L	E,$-1;c	a5;B	32(F),G;A	68a,I;B(G)(I*1),I;j	I,$1;c	a0;A	64a,E;S$-64,E;A	E,E;A(G)(E*1),E;U	a3;a0:A	64a,J;S$-88,J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn8521(SB);B 16a,E
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:AN	E,E;Ak	a4;B	32(G),F;B	F,J;B	G,F;B	J,G;a3:
A	l1+12(FP),J
C	8(J),I;A$4,(G)(I*1);A	J,J;B	E,(G)(J*1);U	a5;a4:B	G,F;a5:A	60a,E;A	E,80(F)
d

TEXT ·Fn8555(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	24(J),I;A(I)(F*1),I;M	I,I;V	a1;C	16(J),I;C	24(G),O;A(F)(O*1),O;B(I)(F*1),I;M	O,O;c	a0;Ah	X0,X0;Az	I,X0;U	a2;a0:S$16,G;B(F)(G*1),G;j	G,I;A$-1,E;A$1,G;Au	G,E
A E,r0+16(FP)
d
a1:C	20(I),J;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13787(SB);y 16a,X0
B	m+0(FP),E
L	40(E),$0;V	a3;B	32(E),F
A	l1+12(FP),I
C	24(I),O;A(O)(F*1),O;M	O,O;V	a2;C	16(I),G;B(G)(F*1),G;Ah	X1,X1;Az	G,X1;U	a5;a2:y	X0,40a;C	20(O),J;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn13787(SB);y 16a,X0
B	m+0(FP),F
L	40(F),$0;c	a4;a3:W	E,E
A E,r0+16(FP)
d
a4:B	32(F),F
A	l1+12(FP),I
AV	X0,X1;y	40a,X0;a5:AH	X1,X0;V	a6;JPC	a7;a6:AH	X0,X1;A$1,E;A$-1,G;BE	G,E
A E,r0+16(FP)
d
a7:
A	l0+8(FP),G
S$12,G;A(F)(G*1),G;C	12(I),J;A(F)(J*1),F;L	F,G;Am	CL;Ar	DL;Q	DL,F;Q	CL,E;z	F,E
A E,r0+16(FP)
d

TEXT ·Fn8610(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),T;A	T,68a;C-16(T),K;A	K,80(E);C	28(J),K;A(F)(K*1),K;L	K,$1;V	a4;C	56(J),K;Q(K)(F*1),K;C	48(J),P;L	K,$7;V	a3;A	P,J;A(F)(J*1),J;C-4(T),I;A$0,(F)(I*1);C	20(J),I;C-4(T),O;A	O,O;C	8(J),N;A(F)(N*1),N;A(I)(F*1),I;A(F)(O*1),O;AQ$2,N;AM	a1;L	O,I;AM	a0;C	16(J),K;A	O,P;AJ$4,P;S(F)(K*1),P;C	8(P),K;U	aj;a0:S$8,G;A$1,(F)(G*1);U	a8;a1:L	O,I;AM	a2;C	16(J),K;A	O,P;AJ$5,P;S(F)(K*1),P;C	8(P),K;U	aa;a2:S$8,G;A$1,(F)(G*1);U	a8;a3:A$9,G;A$1,F;A$6,J;U	a5;a4:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a6;A$1,G;W	F,F;W	J,J;W	P,P;a5:W	O,O;A	J,I;A	P,N;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;c	a7;a6:
d
a7:A	68a,E;A	E,80(F)
d
a8:B	E,F;U	a7;a9:S$32,K;aa:A	K,P;Q(P)(F*1),P;M	P,P;V	ab;n	O;L	I,O;V	a9;A$1,J;U	ah;ab:L	O,I;AR	ac;S$8,G;A$1,(F)(G*1);U	a8;ac:AQ$2,N;AM	ad;A	G,J;A	O,I;B	I,(F)(J*1);U	ag;ad:S$16,J;AJ$5,O;S(F)(J*1),O;C	24(O),J;A(J)(F*1),J;M	J,J;c	af;A	G,I;A	J,(F)(I*1);C	4(J),I;Q(I)(F*1),I;AQ$6,I;AR	ae;A	J,J;n(F)(J*1);S$8,G;A$262,(F)(G*1);U	a8;ae:S$8,G;A$6,(F)(G*1);U	a8;af:C	16(O),J;B(F)(J*1),J;A	G,I;B	J,(F)(I*1);ag:A$4,J;ah:S$8,G;A	J,(F)(G*1);U	a8;ai:S$16,K;aj:A	K,P;Q(P)(F*1),P;M	P,P;V	ab;n	O;L	I,O;V	ai;A$1,J;U	ah

TEXT ·Fn8611(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),T;A	T,68a;C-16(T),K;A	K,80(E);C	28(J),K;A(F)(K*1),K;L	K,$1;V	a2;C	56(J),K;Q(K)(F*1),K;C	48(J),P;L	K,$7;V	a1;A	P,J;A(F)(J*1),J;C	20(J),I;C	8(J),O;Q(F)(O*1),N;C-4(T),K;A(I)(F*1),P;AQ$2,N;AM	a0;M	P,P;c	a9;A	P,N;AJ$4,P;C-1(N),X;C	16(J),Z;S(F)(Z*1),P;S$-8,P;Aj	X;U	ar;a0:M	P,P;c	a9;C	16(J),N;A	P,X;AJ$5,P;S(F)(N*1),P;C-1(X),N;S$-24,P;Aj	N;U	a7;a1:A$9,G;A$1,F;A$6,J;U	a3;a2:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a4;A$1,G;W	F,F;W	J,J;W	P,P;a3:W	O,O;A	J,I;A	P,N;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;c	a5;a4:
d
a5:A	68a,E;A	E,80(F)
d
a6:n	N;S$-32,P;a7:A	P,Z;Q(Z)(F*1),Z;M	Z,Z;V	a8;M	N,N;V	a6;A	X,P;U	a9;a8:Aj	N;A	N,P;a9:A	K,N;A	P,(F)(N*1);aa:A	K,N;A(F)(O*1),O;A(I)(F*1),I;A(F)(N*1),N;AQ$2,O;AM	ac;L	N,I;AM	ab;C	16(J),K;A	N,P;AJ$4,P;S(F)(K*1),P;C	8(P),K;U	ap;ab:S$8,G;A$1,(F)(G*1);U	ae;ac:L	N,I;AM	ad;C	16(J),K;A	N,P;AJ$5,P;S(F)(K*1),P;C	8(P),K;U	ag;ad:S$8,G;A$1,(F)(G*1);ae:B	E,F;U	a5;af:S$32,K;ag:A	K,P;Q(P)(F*1),P;M	P,P;V	ah;n	N;L	I,N;V	af;A$1,J;U	an;ah:L	N,I;AR	ai;S$8,G;A$1,(F)(G*1);U	ae;ai:AQ$2,O;AM	aj;A	G,J;A	N,I;B	I,(F)(J*1);U	am;aj:S$16,J;AJ$5,N;S(F)(J*1),N;C	24(N),J;A(J)(F*1),J;M	J,J;c	al;A	G,I;A	J,(F)(I*1);C	4(J),I;Q(I)(F*1),I;AQ$6,I;AR	ak;A	J,J;n(F)(J*1);S$8,G;A$262,(F)(G*1);U	ae;ak:S$8,G;A$6,(F)(G*1);U	ae;al:C	16(N),J;B(F)(J*1),J;A	G,I;B	J,(F)(I*1);am:A$4,J;an:S$8,G;A	J,(F)(G*1);U	ae;ao:S$16,K;ap:A	K,P;Q(P)(F*1),P;M	P,P;V	ah;n	N;L	I,N;V	ao;A$1,J;U	an;aq:n	X;S$-16,P;ar:A	P,Z;Q(Z)(F*1),Z;M	Z,Z;V	as;M	X,X;V	aq;A	N,P;U	a9;as:A	K,N;Aj	X;A	X,(F)(N*1);U	aa

TEXT ·Fn868(SB),$64-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B l2+16(FP),O
D l3+24(FP),I
AD	AL,(E);M	G,G;V	a0;A$-1,E;U	ab;a0:B	32(E),F;C	8(G),N;A(N)(F*1),J;M	J,J;V	a1;A$-1,E;U	ab;a1:
B	E,m+0(FP)
C	77(J),N;Q(F)(N*1),T;L	T,$1;c	a9;C	32(J),T;A(T)(F*1),T;M	T,T;V	a2;A$-2,G;U	a8;a2:C	36(J),T;A(T)(F*1),T;M	T,T;V	a3;A$-2,G;U	a8;a3:C	28(J),T;A(T)(F*1),T;M	T,T;V	a4;A$-2,G;U	a8;a4:A	T,K;A(K)(F*1),K;L	K,J;c	a5;A$-2,G;U	a8;a5:C	4(T),K;A(K)(F*1),P;S$-16180,P;L	P,$31;AE	a6;A$-2,G;U	a8;a6:C	52(T),P;A$0,(F)(P*1);C	44(T),P;B$0,(F)(P*1);C	32(T),P;A$0,(F)(P*1);C	44(J),P;A$0,(F)(P*1);C	20(J),P;B$0,(F)(P*1);C	8(J),P;A$0,(F)(P*1);C	12(T),P;A(P)(F*1),P;M	P,P;c	a7;C	48(J),X;t$1,P;A	P,(F)(X*1);a7:C	60(T),P;B$0,(F)(P*1);C	36(T),P;A$0,(F)(P*1);C	24(T),P;A$32768,(F)(P*1);C	16(T),P;B$-4294967296,X;B	X,(F)(P*1);B$16180,(F)(K*1);B	·_consts+88(SB),K;S	T,K;B$-4294967295,P;B	P,(F)(K*1);C	1332(T),K;C	112(T),P;A	K,(F)(P*1);C	84(T),P;A	K,(F)(P*1);S$80,T;A	K,(F)(T*1);W	G,G;a8:M	G,G;c	aa;W	J,J;A$2,G;A$8891942,O;A	J,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
L	40(F),$0;V	ad;A$-1,E
A E,r0+32(FP)
d
a9:A	J,48a;A	N,52a;C	72(J),I;A(I)(F*1),G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn15006(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	ad;M	E,E;V	ac;B	32(F),F;A	48a,J;A	52a,N;aa:C	4(J),G;A$0,(F)(G*1);w$0,(F)(N*1);C	56(J),G;A(G)(F*1),G;A	J,I;A	G,(F)(I*1);C	64(J),G;B(F)(G*1),G;S$12,J;B	G,(F)(J*1);W	E,E;ab:
A E,r0+32(FP)
d
ac:B	F,E;W	J,J;A$2,G;A$8891988,O;A	J,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
L	40(F),$0;c	ae;ad:W	E,E
A E,r0+32(FP)
d
ae:A$-1,E
A E,r0+32(FP)
d

TEXT ·Fn8747(SB),$120-12
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	28(J),X;Q(X)(F*1),Z;M	Z,Z;V	a3
B	E,m+0(FP)
A	X,92a;w$1,(F)(X*1);C	20(J),Z;C	24(J),Y;A	J,G;A(G)(F*1),I;C	6(I),O;Q(O)(F*1),O;A(Z)(F*1),T;A(Y)(F*1),N;AQ$2,O;AM	a1
A	J,l0+8(FP)
A	T,84a;A	N,80a;B	G,96a;B E,(g);R ·gcasmFwdFn11446(SB);D 8a,E
B	m+0(FP),G
L	40(G),$0;V	a2;A	E,88a;B	32(G),F;B	F,104a;B	96a,I;A(I)(F*1),F;A	E,J;A$156,O;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	88a,F;C	8(F),I;B	104a,N;A(I)(N*1),I;C	4(I),T;Q(T)(N*1),T;AQ$6,T;AM	a0
B	m+0(FP),E
A	l0+8(FP),J
A	80a,N;A	84a,T;B	104a,F;A	88a,I;U	a1;a0:A	I,X;n(N)(X*1)
B	m+0(FP),E
A	l0+8(FP),J
A	80a,N;A	84a,T;B	104a,F;A	88a,I;a1:C	12(J),X;A(X)(F*1),G;C	8(J),X;A(X)(F*1),O;A	I,J;W	I,I;A	I,K;A	I,P;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;A P,36a;R ·gcasmFwdFn12023(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;B	32(F),E;A	92a,G;w$0,(E)(G*1);U	a3;a2:
d
a3:
d

TEXT ·Fn8906(SB),$96-36
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
D l4+24(FP),N
D l5+28(FP),T
B	32(E),F;C	8(G),K;A(K)(F*1),K;C	8(K),P;B(F)(P*1),X;j	X,$-1;V	a0;C	120(J),X;B(F)(X*1),X;B	X,(F)(P*1);a0:
B	E,m+0(FP)
A	K,80a;A	O,X;A(X)(F*1),Z;M	Z,Z;c	a1
A	J,l0+8(FP)
A	P,84a;W	G,G;U	a7;a1:W	G,G;a2:M	N,N;c	a3;A	N,I;A	G,(F)(I*1);a3:AQ$1,T;AM	a4;A	G,76a;A	K,I;A(F)(I*1),G;k(F)(P*1),G;W	O,O;B E,(g);A J,8a;B G,16a;A O,24a;R ·gcasmFwdFn11225(SB);D 32a,E
B	m+0(FP),F
L	40(F),$0;V	a5;B	32(F),F;A	76a,G;A	80a,K;a4:A	K,J;S	G,(F)(J*1);A$2,E
A E,r0+32(FP)
d
a5:W	E,E
A E,r0+32(FP)
d
a6:
B	m+0(FP),E
A	l0+8(FP),J
A	84a,P;A	I,Z;A	K,G;A	Y,I;A	80a,K;a7:C	4(Z),Y;A(Y)(F*1),O;M	O,O;c	a8;A	Z,E;A(F)(E*1),E;A	O,J;A	E,(F)(J*1);U	a9;a8:A	Z,E;C	8(Z),J;A(J)(F*1),J;A(F)(E*1),E;M	J,J;c	a9;A	J,J;A	E,(F)(J*1);a9:M	E,E;V	aa;C	8(Z),E;A(E)(F*1),E;M	E,E;c	ab;aa:S$4,E;A	O,(F)(E*1);ab:C	8(Z),E;A$0,(F)(E*1);A	Z,J;B$0,(F)(J*1);C	16(Z),O;C	4(I),P;A(P)(F*1),K;A(O)(F*1),O;L	Z,K;c	ac;A$0,(F)(J*1);A	K,(F)(Y*1);M	K,K;A	I,Y;AC	K,I;A	I,I;A	Z,(F)(I*1);A	Y,(F)(E*1);A	Z,(F)(P*1);U	ad;ac:A	I,Y;ad:A(X)(F*1),I;C(G)(O*1),K;M	I,I;V	a6
B	m+0(FP),E
A	l0+8(FP),J
A	84a,P;A	K,G;A	80a,K;U	a2

TEXT ·Fn897(SB),$56-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;B	·_consts+96(SB),F;B$0,(G)(F*1);B	·_consts+104(SB),F;Q(F)(G*1),F;L	F,$1;V	a2
B	E,m+0(FP)
B	·_consts+112(SB),F;A(F)(G*1),J;M	J,J;c	a0;B	·_consts+120(SB),F;A(F)(G*1),F;M	F,F;c	a0;S$12,F;A(F)(G*1),I;M	I,I;V	a0;A	F,44a;B E,(g);A J,8a;R ·gcasmFwdFn874(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	44a,I;A	E,(F)(I*1);B	G,E;B	F,G;a0:B	·_consts+128(SB),F;A(F)(G*1),F;M	F,F;V	a2;B	·_consts+136(SB),F;Q(F)(G*1),G;AQ$0,G;AM	a2;A$11,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$6,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$8,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$4,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$7,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$6,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$3,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$31,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$5,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$24,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),E
L	40(E),$0;V	a1;A$25,J;B E,(g);A J,8a;R ·gcasmFwdFn932(SB)
B	m+0(FP),G
L	40(G),$0;c	a2;a1:W	E,E
A E,r0+16(FP)
d
a2:W	E,E
A E,r0+16(FP)
d

TEXT ·Fn9019(SB),$64-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;A	I,44a;C-48(I),O;A	O,80(E);B	·_consts+648(SB),N;A(F)(N*1),N;M	N,N;V	a0;S$-44,I;A	G,(F)(I*1);A	O,I;A	J,(F)(I*1);A$9778349,J;A	O,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn9004(SB)
B	m+0(FP),F
L	40(F),$0;c	a3;U	a1;a0:
A	G,l1+12(FP)
A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),G;B	G,48a;A	44a,F;C-16(F),I;A	I,I;A$9718121,(G)(I*1);C-24(F),I
A	l1+12(FP),O
A	O,(G)(I*1);S$-28,F;A$9718121,(G)(F*1);S$-74,E;Aj	E;A$2,J;A E,(g);A J,4a;R Hp161(SB);D 8a,E;A	44a,G;C-20(G),F;B	48a,I;A	E,(I)(F*1);C-32(G),F;A	E,(I)(F*1);S$-32,G
B	m+0(FP),E
A$9732440,J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn9004(SB)
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	G,F;a3:A	44a,E;A	E,80(F)
d

TEXT ·Fn9023(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;M	I,I;V	a2;B	·_consts+656(SB),I;A(F)(I*1),J;M	J,J;c	a1
A	G,l1+12(FP)
A	J,52a;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;t$-8,J
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F;C	16(E),I;A	60a,O;A	O,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B$94489280513,N;B	N,(F)(I*1);M	O,O;c	a0;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	56a,E;B	64a,F;A	60a,O;a0:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	E,(F)(G*1);C(E)(O*1),E;C	20(E),E;A	E,E;w$0,(F)(E*1)
d
a1:C	8(G),E;A$2,(F)(E*1)
d
a2:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:
d
a4:
d

TEXT ·Fn9025(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;M	I,I;V	a2;B	·_consts+664(SB),I;A(F)(I*1),J;M	J,J;c	a1
A	G,l1+12(FP)
A	J,52a;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;t$-8,J
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F;C	16(E),I;A	60a,O;A	O,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B$94489280513,N;B	N,(F)(I*1);M	O,O;c	a0;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	56a,E;B	64a,F;A	60a,O;a0:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	E,(F)(G*1);C(E)(O*1),E;C	20(E),E;A	E,E;w$0,(F)(E*1)
d
a1:C	8(G),E;A$2,(F)(E*1)
d
a2:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:
d
a4:
d

TEXT ·Fn9026(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;M	I,I;V	a2;B	·_consts+672(SB),I;A(F)(I*1),J;M	J,J;c	a1
A	G,l1+12(FP)
A	J,52a;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;t$-8,J
B	m+0(FP),E
B E,(g);A J,8a;R ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a3;B	32(G),F;C	16(E),I;A	60a,O;A	O,(F)(I*1);C	8(E),I;B$0,(F)(I*1);A	E,I;B$94489280513,N;B	N,(F)(I*1);M	O,O;c	a0;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	56a,E;B	64a,F;A	60a,O;a0:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	E,(F)(G*1);C(E)(O*1),E;C	20(E),E;A	E,E;w$0,(F)(E*1)
d
a1:C	8(G),E;A$2,(F)(E*1)
d
a2:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a4;a3:
d
a4:
d

TEXT ·Fn9104(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;L	I,$1;V	a3;C	56(J),I;Q(F)(I*1),I;S$48,J;L	I,$5;V	a0;A	J,E;y(F)(E*1),X0;U	a1;a0:
A	G,l1+12(FP)
A	J,68a;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11529(SB);y 16a,X0
B	m+0(FP),E
L	40(E),$0;V	a5;AH	X0,X0;V	a2;JPS	a2;B	32(E),F
A	l1+12(FP),G
a1:C	8(G),E;B	X0,G;k	G,G;B$-9007199254740992,J;j	J,G;A$2,G;A$3,J;BE	J,G;A	G,(F)(E*1)
d
a2:A$9,G;A$1,F;A$20,J;A	68a,I;U	a4;a3:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$1,G;W	F,F;W	J,J;W	I,I;a4:W	O,O;A	I,N;A	J,I;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;V	a5
d
a5:
d

TEXT ·Fn9105(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;L	I,$1;V	a3;C	56(J),I;Q(F)(I*1),I;S$48,J;L	I,$5;V	a0;A	J,E;y(F)(E*1),X0;U	a1;a0:
A	G,l1+12(FP)
A	J,68a;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11529(SB);y 16a,X0
B	m+0(FP),E
L	40(E),$0;V	a5;AH	X0,X0;V	a2;JPS	a2;B	32(E),F
A	l1+12(FP),G
a1:C	8(G),E;B	X0,G;BTRQ$63,G;B	G,X0;y	·gcf64_7ff0000000000000(SB),X1;AH	X0,X1;A$2,G;A$3,J;A	J,I;AC	G,I;CMOVLPC	I,G;A	G,(F)(E*1)
d
a2:A$9,G;A$1,F;A$20,J;A	68a,I;U	a4;a3:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$1,G;W	F,F;W	J,J;W	I,I;a4:W	O,O;A	I,N;A	J,I;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;V	a5
d
a5:
d

TEXT ·Fn9161(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	16(J),F;A(G)(F*1),F;L	F,$60;c	a0;W	G,G;U	a8;a0:C	20(J),F;Q(F)(G*1),F;L	F,$36;c	a1;W	G,G;U	a8;a1:C	21(J),F;Q(F)(G*1),F;L	F,$50;c	a2;W	G,G;U	a8;a2:C	22(J),F;Q(F)(G*1),F;L	F,$121;c	a3;W	G,G;U	a8;a3:C	23(J),F;Q(F)(G*1),F;L	F,$36;c	a4;W	G,G;U	a8;a4:C	24(J),F;Q(F)(G*1),F;C-48(F),I;Q	SIB,I;L	I,$9;AE	a5;W	G,G;U	a8;a5:C	25(J),I;Q(I)(G*1),I;S$-48,I;Q	SIB,O;L	O,$9;AE	a6;W	G,G;U	a8;a6:S$26,J;Q(J)(G*1),G;L	G,$36;c	a7;W	G,G;U	a8;a7:C(F)(F*1),G;C(G)(G*4),G;A	G,G;AB	CL,G;A	I,F;Q	DL,F;AI(F)(G*1),G;AI	28(G),G;j	G,$28;Am	CL;Q	CL,G;a8:A	G,E
A E,r0+16(FP)
d

TEXT ·Fn9268(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;L	I,$1;V	a3
A	G,l1+12(FP)
C	56(J),I;Q(F)(I*1),I;S$48,J;L	I,$6;V	a0;A	J,I;A(I)(F*1),F;U	a1;a0:A	J,68a;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a5;M	E,E;c	a2;A	E,F
B	m+0(FP),E
a1:A	F,J;B E,(g);A J,8a;R ·gcasmFwdFn13713(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a5;B	32(G),G
A	l1+12(FP),F
A	F,J;A	E,(G)(J*1);S$4,E;A(E)(G*1),E;S$8,F;M$64,E;A$262,E;A$6,J;AC	J,E;A	E,(G)(F*1)
d
a2:B	F,E;A$9,G;A$1,F;A$4,J;A	68a,I;U	a4;a3:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$1,G;W	F,F;W	J,J;W	I,I;a4:W	O,O;A	I,N;A	J,I;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;V	a5
d
a5:
d

TEXT ·Fn9380(SB),$96-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),P;A(F)(P*1),P;L	P,$1;V	a4;C	56(J),P;Q(F)(P*1),P;C-4(P),X;L	X,$1;AE	a3;L	P,$6;V	a2;C	48(J),P;A(P)(F*1),J;C	20(J),P;k	F,P;AB(P),P;L	P,$57;AU	a0
A	G,l1+12(FP)
C	16(J),P;A(P)(F*1),G;S$20,J;W	O,O;A	O,I;A	I,N;A	I,T;A	I,K;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;A T,28a;A K,32a;R ·gcasmFwdFn13637(SB);D 40a,E
B	m+0(FP),F
L	40(F),$0;V	a5;B	32(F),G;M	E,E;V	a1;B	G,F
A	l1+12(FP),G
a0:C	8(G),E;A$2,(F)(E*1)
d
a1:
A	l1+12(FP),E
S$8,E;A$3,(G)(E*1)
d
a2:C	8(G),E;A$2,(F)(E*1)
d
a3:C	8(G),E;A$3,(F)(E*1)
d
a4:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$1,J;W	G,G;A	G,O;A	G,I;A	G,N;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;c	a6;a5:
d
a6:
d

TEXT ·Fn9405(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;L	I,$1;V	a3
A	G,l1+12(FP)
C	56(J),I;Q(F)(I*1),I;S$48,J;L	I,$6;V	a0;A	J,I;A(I)(F*1),I;U	a1;a0:A	J,68a;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a5;M	E,E;c	a2;B	32(F),I;B	I,F;A	E,I
B	m+0(FP),E
a1:C	16(I),O;A(O)(F*1),G;C	20(I),J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn9404(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a5;B	32(F),G
A	l1+12(FP),F
C	8(F),J;A$262,(G)(J*1);A	F,F;A	E,(G)(F*1)
d
a2:B	F,E;A$9,G;A$1,F;A$4,J;A	68a,I;U	a4;a3:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$1,G;W	F,F;W	J,J;W	I,I;a4:W	O,O;A	I,N;A	J,I;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;V	a5
d
a5:
d

TEXT ·Fn9410(SB),$80-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;L	I,$1;V	a3
A	G,l1+12(FP)
C	56(J),I;Q(F)(I*1),I;S$48,J;L	I,$6;V	a0;A	J,I;A(I)(F*1),I;U	a1;a0:A	J,68a;A$1,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a5;M	E,E;c	a2;B	32(F),I;B	I,F;A	E,I
B	m+0(FP),E
a1:C	16(I),O;A(O)(F*1),G;C	20(I),J;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn9408(SB);D 16a,E
B	m+0(FP),F
L	40(F),$0;V	a5;B	32(F),G
A	l1+12(FP),F
C	8(F),J;A$262,(G)(J*1);A	F,F;A	E,(G)(F*1)
d
a2:B	F,E;A$9,G;A$1,F;A$4,J;A	68a,I;U	a4;a3:A$1,J;A	J,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),E
L	40(E),$0;V	a5;A$1,G;W	F,F;W	J,J;W	I,I;a4:W	O,O;A	I,N;A	J,I;A	G,J;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
L	40(F),$0;V	a5
d
a5:
d

TEXT ·Fn9442(SB),$0-28
H
B m+0(FP),E
D l0+8(FP),J
B l1+16(FP),G
B	32(E),F;A	J,J;A(J)(F*1),J;S$48,J;j	G,$1018;AM	a4;a0:A	J,I;B(I)(F*1),I;a1:j	G,I;Ak	a2;W	E,E
A E,r0+24(FP)
d
a2:C(J)(G*4),G;C	12(G),G;A	G,G;A(G)(F*1),E
A E,r0+24(FP)
d
a3:B	I,G;a4:A	J,I;B(I)(F*1),I;j	I,$1018;V	a1;S$8,J;AI-1018(G),I;A(J)(F*1),J;j	G,$2036;Ak	a5;M	J,J;V	a3;a5:M	J,J;c	a6;B	I,G;U	a0;a6:W	E,E
A E,r0+24(FP)
d

TEXT ·Fn9486(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),O;A	O,60a;C-16(O),I;A	I,80(E);C	28(J),N;A(F)(N*1),J;A	I,N;C-8(O),T;A	T,(F)(N*1);A$8805266,G;A	I,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a3;L	E,$-1;V	a0;A	60a,N;U	a5;a0:B	32(F),I;A	60a,N;C-8(N),T;B(I)(T*1),J;A$2147483648,T;k	J,T;B$4294967296,K;j	K,T;AE	a2;M	J,J;V	a1
A	l1+12(FP),E
S$8,E;A$2,(I)(E*1);U	a5;a1:B	F,E;W	G,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn14145(SB);D 16a,E
A	l1+12(FP),F
S$8,F
B	m+0(FP),I
k	32(I),F;M	E,E;A$2,O;A$3,N;BA	N,O;A	O,(F);B	I,F;A	60a,N;U	a5;a2:B	F,E;A$1,J;A$8961243,G;W	O,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn11511(SB)
B	m+0(FP),F
L	40(F),$0;c	a4;a3:
d
a4:A	60a,N;a5:A	N,80(F)
d

TEXT ·Fn9533(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;A	I,56a;C-16(I),N;A	N,80(E);C	28(J),T;A(T)(F*1),T;C	24(J),K;Q(F)(K*1),K;B	·_consts+680(SB),P;A(P)(F*1),P;C-12(I),X;A	P,(F)(X*1);A	N,P;C-4(I),X;A	X,(F)(P*1);C	16(J),F;L	K,$8;A$0,G;Ac	F,G;A	T,J;A$9242667,O;A	N,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a1;M	E,E;V	a4;B	32(F),G;A	56a,I;S$-4,I;A(I)(G*1),I;A(I)(G*1),I;A	I,60a;S$-4,I;A	I,I;A(I)(G*1),I;A(I)(G*1),J;B	F,E;B E,(g);A J,8a;R ·gcasmFwdFn14758(SB);D 16a,E
B	m+0(FP),G
L	40(G),$0;V	a1;M	E,E;AK	a0;B	32(G),E;A$2,F;U	a3;a0:A	60a,J;S$-16,J;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn9529(SB)
B	m+0(FP),G
L	40(G),$0;c	a2;a1:
d
a2:B	32(G),E;A$3,F;a3:
A	l1+12(FP),J
S$8,J;A	F,(E)(J*1);B	G,F;a4:A	56a,E;A	E,80(F)
d

TEXT ·Fn9554(SB),$72-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;A	I,60a;C-16(I),N;A	N,80(E);C	28(J),T;A(T)(F*1),T;C	24(J),K;Q(F)(K*1),K;B	·_consts+680(SB),P;A(P)(F*1),P;C-12(I),X;A	P,(F)(X*1);A	N,P;C-4(I),X;A	X,(F)(P*1);C	16(J),F;L	K,$8;A$0,G;Ac	F,G;A	T,J;A$9242667,O;A	N,I;B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2;M	E,E;c	a0;A	60a,N;U	a4;a0:B	32(F),I;A	60a,N;C-4(N),T;A(I)(T*1),T;A(T)(I*1),T;S$-4,T;A	T,T;A(T)(I*1),G;A	G,T;A(T)(I*1),O;M	O,O;V	a1
A	l1+12(FP),E
S$8,E;A$1,(I)(E*1);U	a4;a1:B	F,E
A	l1+12(FP),J
B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9555(SB)
B	m+0(FP),F
L	40(F),$0;c	a3;a2:
d
a3:A	60a,N;a4:A	N,80(F)
d

TEXT ·Fn9582(SB),$56-16
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),I;A(F)(I*1),I;M	I,I;V	a4;C	16(J),I;A(I)(F*1),I;C	56(I),N;Q(N)(F*1),N;M	N,N;c	a3;C	48(I),E;L	N,$10;V	a0;A	E,J;A(J)(F*1),E;S$8,E;a0:A	E,E;A(E)(F*1),E;M	E,E;c	a2;A	G,J;A	E,(F)(J*1);C	4(E),J;Q(J)(F*1),J;AQ$6,J;AR	a1;A	E,E;n(F)(E*1);C	8(G),E;A$262,(F)(E*1);U	a2;a1:C	8(G),E;A$6,(F)(E*1)
d
a2:
d
a3:W	J,J;A$8726258,G;A	J,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
L	40(F),$0;V	a5
d
a4:B E,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
L	40(G),$0;c	a6;a5:
d
a6:
d

TEXT ·Fn9679(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	8(G),I;Q(F)(I*1),I;L	I,$1;V	a0;W	G,G;A	G,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9806(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;U	a1;a0:A	G,I;A(I)(F*1),G;C	20(G),I;C	16(G),N;A(N)(F*1),F;C(G)(F*1),O;C	20(O),O;A	I,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9806(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;a1:M	E,E;c	a6;L	E,$1;c	a3;B	·_consts+696(SB),N;A(I)(N*1),N;M	N,N;c	a2;B	F,E;B E,(g);R ·gcasmFwdFn11491(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;U	a5;a2:B	·_consts+704(SB),N;A(I)(N*1),J;B	F,E;A$8932308,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;U	a5;a3:B	·_consts+688(SB),N;A(I)(N*1),J;B	F,E;A$9057308,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a5;a4:W	E,E
A E,r0+24(FP)
d
a5:A$-1,E;a6:
A E,r0+24(FP)
d

TEXT ·Fn9682(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	G,I;A(I)(F*1),G;C	16(G),I;A(I)(F*1),F;M	F,F;V	a0;W	G,G;A	G,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9802(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;U	a1;a0:C	20(G),I;C(G)(F*1),O;C	20(O),O;A	I,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9802(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;a1:M	E,E;c	a6;L	E,$1;c	a3;B	·_consts+696(SB),N;A(I)(N*1),N;M	N,N;c	a2;B	F,E;B E,(g);R ·gcasmFwdFn11491(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;U	a5;a2:B	·_consts+704(SB),N;A(I)(N*1),J;B	F,E;A$8827779,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;U	a5;a3:B	·_consts+688(SB),N;A(I)(N*1),J;B	F,E;A$9057276,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a5;a4:W	E,E
A E,r0+24(FP)
d
a5:A$-1,E;a6:
A E,r0+24(FP)
d

TEXT ·Fn9683(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	8(G),I;Q(F)(I*1),I;L	I,$1;V	a0;W	G,G;A	G,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9804(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;U	a1;a0:A	G,I;A(I)(F*1),G;C	20(G),I;C	16(G),N;A(N)(F*1),F;C(G)(F*1),O;C	20(O),O;A	I,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9804(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;a1:M	E,E;c	a6;L	E,$1;c	a3;B	·_consts+696(SB),N;A(I)(N*1),N;M	N,N;c	a2;B	F,E;B E,(g);R ·gcasmFwdFn11491(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;U	a5;a2:B	·_consts+704(SB),N;A(I)(N*1),J;B	F,E;A$8404536,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;U	a5;a3:B	·_consts+688(SB),N;A(I)(N*1),J;B	F,E;A$9057077,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a5;a4:W	E,E
A E,r0+24(FP)
d
a5:A$-1,E;a6:
A E,r0+24(FP)
d

TEXT ·Fn9684(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;C	8(G),I;Q(F)(I*1),I;L	I,$1;V	a0;W	G,G;A	G,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9793(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;U	a1;a0:A	G,I;A(I)(F*1),G;C	20(G),I;C	16(G),N;A(N)(F*1),F;C(G)(F*1),O;C	20(O),O;A	I,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9793(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;B	32(F),I;a1:M	E,E;c	a6;L	E,$1;c	a3;B	·_consts+696(SB),N;A(I)(N*1),N;M	N,N;c	a2;B	F,E;B E,(g);R ·gcasmFwdFn11491(SB)
B	m+0(FP),G
L	40(G),$0;V	a4;U	a5;a2:B	·_consts+704(SB),N;A(I)(N*1),J;B	F,E;A$8490018,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a4;U	a5;a3:B	·_consts+688(SB),N;A(I)(N*1),J;B	F,E;A$9057174,G;W	O,O;B E,(g);A J,8a;A G,12a;B O,16a;R ·gcasmFwdFn11970(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;c	a5;a4:W	E,E
A E,r0+24(FP)
d
a5:A$-1,E;a6:
A E,r0+24(FP)
d

TEXT ·Fn9771(SB),$80-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),I;C-16(I),N;A	N,80(E);C-4(I),N;A$0,(F)(N*1);M	G,G;V	a0;A$27826728,G;U	a6;a0:A	G,T;A(T)(F*1),T;M	T,T;V	a1;W	T,T;U	a5;a1:C	4(G),T;A(T)(F*1),T;M	T,T;V	a2;W	T,T;U	a5;a2:C	8(G),T;A(T)(F*1),T;M	T,T;V	a3;W	T,T;U	a5;a3:C	12(G),T;A(T)(F*1),T;M	T,T;V	a4;W	T,T;U	a5;a4:C	16(G),T;A(T)(F*1),T;M	T,T;AW	R9B;Q	R9B,T;a5:L	T,$1;V	ac;a6:M	J,J;V	a7;A$2,G;U	ad;a7:C	76(J),T;A(T)(F*1),F;L	F,$1;V	a8;W	G,G;U	ad;a8:
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,56a;A	N,68a;A	T,64a;A	G,60a;C-4(I),F;A	G,O;A	F,G;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9769(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	aa;B	32(F),I;M	E,E;c	a9;A	64a,G;A$1,(I)(G*1);B	F,E;A	56a,I;W	G,G;U	ad;a9:A	68a,N;A(I)(N*1),G;B	F,E
A	l0+8(FP),J
A	60a,O;B E,(g);A J,8a;A G,12a;A O,16a;R ·gcasmFwdFn9764(SB)
B	m+0(FP),F
L	40(F),$0;c	ab;aa:W	E,E
A E,r0+16(FP)
d
ab:B	F,E;A	56a,I;A$3,G;U	ad;ac:A$10,G;ad:A	I,80(E);A	G,E
A E,r0+16(FP)
d

TEXT ·Fn9788(SB),$0-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
C-1(G),F;B	32(E),E;L	F,$1;AU	a1;L	G,$1;V	a0;A	O,G;w$0,(E)(G*1);A	J,G;Q(E)(G*1),G;U	a3;a0:L	G,$2;V	a4;A	O,F;w$0,(E)(F*1);C	1(J),F;Q(E)(F*1),F;A	J,J;Q(E)(J*1),J;AJ$4,J;C(J)(F*1),G;U	a3;a1:L	G,$3;V	a2;A	J,F;Q(E)(F*1),F;A	O,I;w	DL,(E)(I*1);C	2(J),F;Q(E)(F*1),F;n	J;Q(E)(J*1),J;AJ$4,J;C(F)(J*1),G;U	a3;a2:L	G,$4;V	a4;C	1(J),F;Q(E)(F*1),F;A	J,I;Q(E)(I*1),I;AJ$4,I;S	I,F;A	O,I;w	DL,(E)(I*1);C	3(J),F;Q(F)(E*1),F;S$2,J;Q(E)(J*1),J;AJ$4,J;C(F)(J*1),G;a3:C	1(O),F;w	CL,(E)(F*1);a4:
d

TEXT ·Fn984(SB),$64-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
B	32(E),F;B	·_consts+144(SB),N;A(N)(F*1),N;S$92,N;A(N)(F*1),N;L	G,N;c	a1;C	16(G),T;A(T)(F*1),T;C	16(N),K;A(F)(K*1),K;L	K,T;V	a3;M	T,T;c	a0;C	20(G),K;S$20,N;A	T,P;U	a7;a0:W	N,N;U	a5;a1:C	16(J),I;A(I)(F*1),I;S$4,I;A(I)(F*1),J;S$20,J;S$20,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn12053(SB)
B	m+0(FP),F
L	40(F),$0;V	a2;A$28089064,E
A E,r0+24(FP)
d
a2:W	E,E
A E,r0+24(FP)
d
a3:L	T,$5;V	a4;C	20(G),N;A(N)(F*1),N;C	24(G),T;A	T,T;Q(T)(F*1),T;W$1818321779,N;W$101,T;Aa	T,N;M	N,N;c	a1;a4:B E,(g);A J,8a;A G,12a;A O,16a;A I,20a;R ·gcasmFwdFn13558(SB);D 24a,E
B	m+0(FP),F
L	40(F),$0;V	a2
A E,r0+24(FP)
d
a5:M	N,N;c	a1;U	a3;a6:v	T;n	K;n	N;a7:A	K,X;Q(X)(F*1),X;A	N,Z;Q(Z)(F*1),Z;L	Z,X;V	a8;L	T,$1;V	a6;A	P,T;W	N,N;U	a5;a8:z	Z,X;A	P,T;A	X,N;U	a5

TEXT ·Fn9869(SB),$128-28
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
D l3+20(FP),I
AD	AL,(E);A$20,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;C	16(E),I;w$0,(F)(I*1);C	8(E),I;B$4294967296,O;B	O,(F)(I*1);A	E,O;B$0,(F)(O*1)
A	l1+12(FP),N
A	N,T;A(T)(F*1),T;v	T
A	l3+20(FP),K
L	K,T;Ak	a0;A	T,K;a0:
A	l2+16(FP),T
M	T,T;AU	a1;W	T,T;a1:A	E,72a;A	I,92a;B	O,96a;L	T,K;AK	a2;A	K,56a;z	T,K;AJ$2,T;U	a9;a2:C	4(N),I;A(F)(I*1),I;C(I)(K*4),I;A	I,I;A(F)(I*1),J;A	J,76a;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a
B	m+0(FP),G
B	32(G),F;A	72a,I;C	4(I),O;A	O,88a;A(O)(F*1),N;M	N,N;c	a3;B	96a,T;A(T)(F*1),K;M	K,K;c	a3;C-1(N),P;C(E)(K*1),X;L	P,X;AM	a5;a3:A	92a,I;A(F)(I*1),J;C(N)(E*1),F;C	1024(F),F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;A	92a,O;A	E,(I)(O*1);A	88a,N;A(N)(I*1),T;A	60a,K;C(T)(K*1),T;C	1024(T),T;A	T,(I)(N*1);B	96a,N;A(N)(I*1),T;M	T,T;c	a4;B	F,G;A	O,N;B	I,F;A	T,K;A	E,P;A	60a,E;A	72a,I;B	96a,T;U	a6;a4:A	E,T;w$0,(I)(T*1);B	F,G;A	O,N;B	96a,T;B	I,F;W	K,K;A	E,P;A	60a,E;A	72a,I;U	a6;a5:A	92a,N;A(F)(N*1),P;a6:M	E,E;c	a7;B	F,104a;C(P)(K*1),J;A	E,O;B	G,E;A	76a,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	60a,E;B	104a,F;A	72a,I;A	92a,N;B	96a,T;a7:A(F)(N*1),G;S(F)(T*1),G;S	E,G;A	G,G;w$0,(F)(G*1);S	E,(F)(T*1);A	I,E
A E,r0+24(FP)
d
a8:C-1(O),K;A	52a,T;S$4,T
A	l1+12(FP),N
a9:A	T,52a;A	K,84a;C	4(N),I;A(F)(I*1),I;S	T,I;A	I,I;A(F)(I*1),J;A	J,80a;B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,68a
B	m+0(FP),G
B	32(G),F;A	72a,I;C	4(I),O;A	O,88a;A(O)(F*1),N;M	N,N;c	aa;B	96a,T;A(T)(F*1),K;M	K,K;c	aa;C-1(N),P;C(E)(K*1),X;L	P,X;AM	ac;aa:A	92a,I;A(F)(I*1),J;C(N)(E*1),F;C	1024(F),F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;A	92a,O;A	E,(I)(O*1);A	88a,N;A(N)(I*1),T;A	68a,K;C(T)(K*1),T;C	1024(T),T;A	T,(I)(N*1);B	96a,T;A(T)(I*1),P;M	P,P;c	ab;B	F,G;A	N,O;A	92a,N;B	I,F;A	P,K;A	E,P;A	68a,E;A	72a,I;U	ad;ab:A	E,P;w$0,(I)(P*1);B	F,G;A	N,O;A	92a,N;B	I,F;W	K,K;A	E,P;A	68a,E;A	72a,I;U	ad;ac:A	92a,N;A(F)(N*1),P;ad:M	E,E;c	ae;B	F,104a;C(P)(K*1),J;A	E,O;B	G,E;A	80a,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	68a,E
B	m+0(FP),G
B	104a,F;A	92a,N;B	96a,T;ae:A(F)(N*1),I;S(F)(T*1),I;S	E,I;A	I,I;w$0,(F)(I*1);S	E,(F)(T*1);B	G,E
A	l0+8(FP),J
B E,(g);A J,8a;R ·gcasmFwdFn37997(SB);D 16a,E;A	E,64a
B	m+0(FP),G
B	32(G),F;A	88a,I;A(I)(F*1),O;M	O,O;c	af;B	96a,N;A(N)(F*1),T;M	T,T;c	af;C-1(O),K;C(E)(T*1),P;L	K,P;AR	af;A	92a,I;A(F)(I*1),K;U	ah;af:A	92a,I;A(F)(I*1),J;C(O)(E*1),F;C	1024(F),F;B	G,E;A	F,G;B E,(g);A J,8a;A G,12a;R ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),I;A	92a,O;A	E,(I)(O*1);A	88a,N;A(N)(I*1),T;A	64a,K;C(T)(K*1),T;C	1024(T),T;A	T,(I)(N*1);B	96a,N;A(N)(I*1),T;M	T,T;c	ag;B	F,G;B	I,F;A	E,K;A	64a,E;A	O,I;U	ah;ag:A	E,P;w$0,(I)(P*1);B	F,G;B	I,F;W	T,T;A	E,K;A	64a,E;A	O,I;ah:M	E,E;c	ai;B	F,112a;C(K)(T*1),J;A	E,O;B	G,E
A	l0+8(FP),G
B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB);A	64a,E
B	m+0(FP),G
B	112a,F;A	92a,I;B	96a,N;ai:A(F)(I*1),O;S(F)(N*1),O;S	E,O;A	O,O;w$0,(F)(O*1);S	E,(F)(N*1);A	84a,O;L	O,$1;V	a8
A	l1+12(FP),N
A	56a,K;U	a2

TEXT ·Fn9940(SB),$96-20
H
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),O
B	32(E),F;A	J,I;A(I)(F*1),N;L	G,N;AM	a0;C	4(J),E;A(E)(F*1),E;U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
B	I,72a;A	N,60a;n	G;A	G,52a;A	G,J;B E,(g);A J,8a;R ·gcasmFwdFn38022(SB);D 16a,E;A	E,64a
B	m+0(FP),G
B	32(G),F;M	E,E;V	a1
A	l1+12(FP),N
U	a3;a1:C-4(E),I;A	I,I;Q(I)(F*1),I;M$3,I;V	a2
A	l1+12(FP),N
U	a3;a2:
A	l1+12(FP),I
A	I,N;n	I;c	a3;B	F,80a;A	E,J;A	52a,O;B	G,E;W	G,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp120(SB);A	64a,E
B	m+0(FP),G
B	80a,F
A	l1+12(FP),N
a3:
A	l0+8(FP),I
S$4,I;A	I,68a;A(I)(F*1),J;A	60a,O;M	O,O;c	a4;M	J,J;c	a6;A	J,56a;A	E,F;B	G,E;A	J,I;A	F,J;A	I,G;B E,(g);A J,8a;A G,12a;A O,16a;R Hp4(SB)
B	m+0(FP),G
A	56a,J;U	a5;a4:M	J,J;c	a6;a5:B	G,E;B E,(g);A J,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;A	64a,E;A	68a,I
A	l1+12(FP),N
a6:B	72a,J;A	52a,O;A	O,(F)(J*1);A	E,(F)(I*1);A	N,G
A	l2+16(FP),O
a7:S	G,E;A	E,E;Q(F)(E*1),J;D	J,J;D	O,G;A$1,I;AJ	G,I;D	I,I;As	I,J;w	BL,(F)(E*1)
d

DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4000000000000000+0(SB)/8,$0x4000000000000000
GLOBL ·gcf64_4000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4008000000000000+0(SB)/8,$0x4008000000000000
GLOBL ·gcf64_4008000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4018000000000000+0(SB)/8,$0x4018000000000000
GLOBL ·gcf64_4018000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe5555555555555+0(SB)/8,$0x3fe5555555555555
GLOBL ·gcf64_3fe5555555555555(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_4b000000+0(SB)/4,$0x4b000000
GLOBL ·gcf32_4b000000(SB),RODATA|NOPTR,$4
DATA ·gcf32_cb000000+0(SB)/4,$0xcb000000
GLOBL ·gcf32_cb000000(SB),RODATA|NOPTR,$4
DATA ·gcf32_3f000000+0(SB)/4,$0x3f000000
GLOBL ·gcf32_3f000000(SB),RODATA|NOPTR,$4
DATA ·gcf32_bf800000+0(SB)/4,$0xbf800000
GLOBL ·gcf32_bf800000(SB),RODATA|NOPTR,$4
DATA ·gcf32_bf000000+0(SB)/4,$0xbf000000
GLOBL ·gcf32_bf000000(SB),RODATA|NOPTR,$4
DATA ·gcf32_3f800000+0(SB)/4,$0x3f800000
GLOBL ·gcf32_3f800000(SB),RODATA|NOPTR,$4
DATA ·gcf64_8000000000000000+0(SB)/8,$0x8000000000000000
GLOBL ·gcf64_8000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3c81a62633145c07+0(SB)/8,$0x3c81a62633145c07
GLOBL ·gcf64_3c81a62633145c07(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe921fb54442d18+0(SB)/8,$0x3fe921fb54442d18
GLOBL ·gcf64_3fe921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fd5555555555563+0(SB)/8,$0x3fd5555555555563
GLOBL ·gcf64_3fd5555555555563(SB),RODATA|NOPTR,$8
DATA ·gcf64_bef375cbdb605373+0(SB)/8,$0xbef375cbdb605373
GLOBL ·gcf64_bef375cbdb605373(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f147e88a03792a6+0(SB)/8,$0x3f147e88a03792a6
GLOBL ·gcf64_3f147e88a03792a6(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f4344d8f2f26501+0(SB)/8,$0x3f4344d8f2f26501
GLOBL ·gcf64_3f4344d8f2f26501(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f6d6d22c9560328+0(SB)/8,$0x3f6d6d22c9560328
GLOBL ·gcf64_3f6d6d22c9560328(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f9664f48406d637+0(SB)/8,$0x3f9664f48406d637
GLOBL ·gcf64_3f9664f48406d637(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc111111110fe7a+0(SB)/8,$0x3fc111111110fe7a
GLOBL ·gcf64_3fc111111110fe7a(SB),RODATA|NOPTR,$8
DATA ·gcf64_3efb2a7074bf7ad4+0(SB)/8,$0x3efb2a7074bf7ad4
GLOBL ·gcf64_3efb2a7074bf7ad4(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f12b80f32f0a7e9+0(SB)/8,$0x3f12b80f32f0a7e9
GLOBL ·gcf64_3f12b80f32f0a7e9(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f3026f71a8d1068+0(SB)/8,$0x3f3026f71a8d1068
GLOBL ·gcf64_3f3026f71a8d1068(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f57dbc8fee08315+0(SB)/8,$0x3f57dbc8fee08315
GLOBL ·gcf64_3f57dbc8fee08315(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f8226e3e96e8493+0(SB)/8,$0x3f8226e3e96e8493
GLOBL ·gcf64_3f8226e3e96e8493(SB),RODATA|NOPTR,$8
DATA ·gcf64_3faba1ba1bb341fe+0(SB)/8,$0x3faba1ba1bb341fe
GLOBL ·gcf64_3faba1ba1bb341fe(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn11496_jtpc(SB),NOSPLIT,$0-8
AI ·Fn11496(SB),E
B E,ret+0(FP)
d
TEXT ·Fn12829_jtpc(SB),NOSPLIT,$0-8
AI ·Fn12829(SB),E
B E,ret+0(FP)
d
TEXT ·Fn13001_jtpc(SB),NOSPLIT,$0-8
AI ·Fn13001(SB),E
B E,ret+0(FP)
d
TEXT ·Fn15901_jtpc(SB),NOSPLIT,$0-8
AI ·Fn15901(SB),E
B E,ret+0(FP)
d
TEXT ·Fn37489_jtpc(SB),NOSPLIT,$0-8
AI ·Fn37489(SB),E
B E,ret+0(FP)
d
