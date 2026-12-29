//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp10 ·gcasmH10
#define Hp18 ·gcasmH18
#define Hp20 ·gcasmH20
#define Hp233 ·gcasmH233
#define Hp277 ·gcasmH277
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
#define Ty17 ·gcasmType17
#define Ty18 ·gcasmType18
#define Ty19 ·gcasmType19
#define Ty2 ·gcasmType2
#define Ty20 ·gcasmType20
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
#define D NO_LOCAL_POINTERS
#define E AX
#define F LEAL
#define G DX
#define H CX
#define I SI
#define J BX
#define K CMPL
#define L DI
#define M XORL
#define N ADDL
#define O TESTL
#define P CALL
#define Q R8
#define R MOVBLZX
#define S R10
#define T RET
#define U JMP
#define V R12
#define W JNE
#define X R9
#define Y R11
#define Z R13
#define c JEQ
#define d R15
#define f SHRL
#define g SP
#define j ANDL
#define k MOVWLZX
#define l CMPQ
#define n SUBL
#define q ADDQ
#define r CMOVLNE
#define s SHLL
#define t TESTB
#define u INCL
#define v MOVSD
#define w ORL
#define y SHLQ
#define z BYTE
#define AA XCHGL
#define AB MOVB
#define AC JLS
#define AD ADJSP
#define AE ROLL
#define AF JGE
#define AG DECL
#define AH JCC
#define AI MOVBQSX
#define AJ JCS
#define AK SARL
#define AM IMULL
#define AN JHI
#define AO LEAQ
#define AP MOVWQSX
#define AQ NEGL
#define AR SHRQ
#define AS SETNE
#define AT BTL
#define AU LONG
#define AV SETEQ
#define AW UCOMISD
#define AY JGT
#define AZ IMULQ
#define Aa MOVW
#define Ac JLE
#define Ad CMOVLLT
#define Af XORPS
#define Ag CMOVLEQ
#define Ah CMOVLGT
#define Aj ORQ
#define Ak MULSD
#define Al TESTQ
#define Am CVTSL2SD
#define An CVTSQ2SD
#define Aq IMUL3L
#define Ar SARQ
#define As CMOVLCS
#define At JLT
#define Au CMOVLCC
#define Av CMOVQNE
#define Aw NOTL
#define Ay MOVUPS
#define Az NEGQ
#define BA SETHI
#define BB CVTTSD2SL
#define BC ANDQ
#define BD IMUL3Q
#define BE ADDSD
#define BF SETLT
#define BG CMOVLHI
#define BH SUBQ
#define BI POPCNTQ
#define BJ SETCS
#define BK SETGT
#define BM SETLS
TEXT ·Fn1002(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);K	J,$4;c	a1;O	H,H;W	a0;A$9025821,J;M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13880(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:A	H,J;A$9025821,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a1:B	32(E),G;q	·_consts+128(SB),G;A(G),J;M	H,H;A$8698736,L;M	I,I;B E,(g);A J,8a;B H,16a;A L,24a;A I,28a;P ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn10038(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,I;F	12(J),L;A(L)(G*1),L;B	·_consts+760(SB),Q;A(Q)(G*1),Q;F(L)(Q*4),L;F	132(L),L;A	L,L;A(G)(L*1),L;A(I)(G*1),I;O	L,L;W	a0;B	·_consts+768(SB),L;R(L)(G*1),L;AT$0,L;AH	a0
A	J,l0+8(FP)
A	I,44a;B E,(g);A J,8a;P ·gcasmFwdFn10036(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G
A	l0+8(FP),J
A	44a,I;a0:N$24,I;R(I)(G*1),G;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9916(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:
A E,r0+16(FP)
T

TEXT ·Fn10136(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	·_consts+720(SB),I;R(I)(G*1),I;AT$0,I;AH	a1;B	·_consts+776(SB),I;R(I)(G*1),I;O	I,I;W	a0;A$8,J;A$9033822,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·Fn13870(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;B	32(G),G;a0:q	·_consts+776(SB),G;AB$0,(G)
T
a1:A$2,J;A$9572076,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·Fn13870(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn10161(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	·_consts+720(SB),I;R(G)(I*1),I;AT$0,I;AH	a0;B	·_consts+784(SB),E;A(E)(G*1),E;N$4,E;A(E)(G*1),E;AG	E;A	E,E;U	a1;a0:
B	E,m+0(FP)
A	H,l1+12(FP)
A$2,J;A$9572076,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·Fn13870(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;B	32(G),G
A	l1+12(FP),H
M	E,E;a1:F	8(H),J;A$4,(G)(J*1);A	H,H;B	E,(G)(H*1)
T
a2:
T

TEXT ·Fn10194(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);A$12,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	E,64a
B	m+0(FP),E
A	l0+8(FP),J
A	l1+12(FP),H
A	l2+16(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn10209(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G;A	64a,J;A	J,I;A	E,(G)(I*1);O	E,E;c	a0;F	4(J),I;A$16,(G)(I*1);B	H,E;A$20,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	E,68a
B	m+0(FP),H
B	32(H),G;F	16(E),I;A$0,(G)(I*1);F	8(E),I;A$0,(G)(I*1);F	4(E),I;A$7770,(G)(I*1);F	12(E),I;A$64,(G)(I*1);B	H,E;A$256,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	68a,H;A	H,G
B	m+0(FP),I
q	32(I),G;A	E,(G);A$64,G;U	a3;a0:B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);M	E,E
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T
a2:F-1(L),G;F	4(I),E;B	H,I;a3:A	G,56a;A	E,60a;B	I,E;A$7674,J;B E,(g);A J,8a;P ·gcasmFwdFn9921(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;A	60a,I;A	I,L;A	E,(G)(L*1);A	56a,L;K	L,$1;W	a2;A	64a,E;F	8(E),H;A	68a,J;A	J,(G)(H*1)
A E,r0+24(FP)
T

TEXT ·Fn10195(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);A$12,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	E,64a
B	m+0(FP),E
A	l0+8(FP),J
A	l1+12(FP),H
A	l2+16(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn10209(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G;A	64a,J;A	J,I;A	E,(G)(I*1);O	E,E;c	a0;F	4(J),I;A$32,(G)(I*1);B	H,E;A$20,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	E,68a
B	m+0(FP),H
B	32(H),G;F	16(E),I;A$0,(G)(I*1);F	8(E),I;A$0,(G)(I*1);F	4(E),I;A$7770,(G)(I*1);F	12(E),I;A$64,(G)(I*1);B	H,E;A$256,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	68a,H;A	H,G
B	m+0(FP),I
q	32(I),G;A	E,(G);A$64,G;U	a3;a0:B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);M	E,E
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T
a2:F-1(L),G;F	4(I),E;B	H,I;a3:A	G,56a;A	E,60a;B	I,E;A$7674,J;B E,(g);A J,8a;P ·gcasmFwdFn9921(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;A	60a,I;A	I,L;A	E,(G)(L*1);A	56a,L;K	L,$1;W	a2;A	64a,E;F	8(E),H;A	68a,J;A	J,(G)(H*1)
A E,r0+24(FP)
T

TEXT ·Fn10221(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),G;A	G,60a;A(G)(H*1),G;F	16(J),I;A(I)(H*1),H;Aw	H;f$30,H;j$1,H;n	H,G;s$4,G;F	336(G),J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,56a;A	E,J;A$288,L;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	56a,J;N$288,J;A	J,52a
B	m+0(FP),E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	56a,G;F	312(G),J;A$0,(H)(J*1);A	60a,J;A(J)(H*1),J;O	J,J;c	a4
A	l0+8(FP),I
F	19(I),L;R(L)(H*1),L;AT$1,L;AH	a0;F	216(I),L;A(L)(H*1),L;O	L,L;W	a1;a0:F	32(I),L;U	a2;a1:B	·_consts(SB),Q;A(Q)(H*1),Q;N	L,Q;A	Q,Q;A(Q)(H*1),L;a2:A	L,L;A(L)(H*1),L;A	J,Q;s$4,J;A	I,I;R(I)(H*1),I;N$320,G;N	L,J;K	I,$1;W	ab;A	Q,I;j$3,Q;O	Q,Q;W	a9;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:A	52a,E
A E,r0+16(FP)
T
a5:AG	I;j$268435455,I;K	I,$3;AH	a7;U	a4;a6:N$64,G;A	I,L;a7:F	8(L),I;B(I)(H*1),I;F	8(G),Q;B	I,(H)(Q*1);A	L,I;B(I)(H*1),I;A	G,Q;B	I,(H)(Q*1);F	24(L),I;A	I,I;B(I)(H*1),I;F	24(G),Q;A	Q,Q;B	I,(H)(Q*1);F	16(L),I;A	I,I;B(I)(H*1),I;F	16(G),Q;A	Q,Q;B	I,(H)(Q*1);F	40(L),I;A	I,I;B(I)(H*1),I;F	40(G),Q;A	Q,Q;B	I,(H)(Q*1);F	32(L),I;A	I,I;B(I)(H*1),I;F	32(G),Q;A	Q,Q;B	I,(H)(Q*1);F	48(L),I;A	I,I;B(I)(H*1),I;F	48(G),Q;A	Q,Q;B	I,(H)(Q*1);F	56(L),I;A	I,I;B(I)(H*1),I;F	56(G),Q;A	Q,Q;B	I,(H)(Q*1);F	64(L),I;K	I,J;W	a6;U	a4;a8:AG	Q;a9:F	8(L),X;B(X)(H*1),X;F	8(G),S;B	X,(H)(S*1);A	L,X;B(X)(H*1),X;A	G,S;B	X,(H)(S*1);N$16,G;N$16,L;K	Q,$1;W	a8;U	a5;aa:N$16,G;A	I,L;ab:F	4(L),I;A	I,I;A(I)(H*1),I;A	L,Q;A(Q)(H*1),Q;F	8(L),X;A	X,X;A(X)(H*1),X;F	8(G),S;A	S,S;A	X,(H)(S*1);F	4(G),S;A	S,S;A	I,(H)(S*1);A	G,I;A	Q,(H)(I*1);O$65280,X;c	ac;A	Q,I;u(H)(I*1);ac:F	12(L),I;A	I,I;A(I)(H*1),I;F	12(G),Q;A	Q,Q;A	I,(H)(Q*1);F	16(L),I;K	I,J;W	aa;U	a4

TEXT ·Fn10268(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;F	12(J),Q;A	Q,60a;A(Q)(G*1),J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn15253(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a5;O	E,E;W	a4;B	32(G),H;A	60a,G;A(G)(H*1),G;O	G,G;c	a1;F	388(G),J;A(J)(H*1),J;O	J,J;c	a0;N$384,G;U	a2;a0:M	G,G;U	a2;a1:M	G,G;a2:O	G,G;W	a3;A$1,E
A E,r0+24(FP)
T
a3:N$12,G;A(G)(H*1),H;K	H,$2;BJ	CL;R	CL,E
A E,r0+24(FP)
T
a4:M	E,E
A E,r0+24(FP)
T
a5:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn1035(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;B	·_consts+136(SB),G;A	H,H;A	J,I;AR$1,I;A$2748779070,L;AZ	L,I;AR$37,I;Aq$100,I,L;n	L,J;N	G,J;R(J)(E*1),J;N	I,G;R(G)(E*1),G;A	J,I;s$4,J;w	I,J;j$3855,J;s$16,J;A	G,I;s$4,G;w	I,G;j$3855,G;w	G,J;A	J,(E)(H*1)
T

TEXT ·Fn10435(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;F-28(J),Q;A	Q,Q;A(Q)(G*1),Q;O	Q,Q;c	a2
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
F	8(H),X;B(X)(G*1),S;Al	S,S;W	a0;A	Q,60a;A	X,68a;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),G;A	68a,H;B(H)(G*1),S
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	60a,Q;a0:F	16(Q),X;A(G)(X*1),X;N$12,Q;A(G)(Q*1),Q;w	S,Q;F(X)(Q*4),Q;A	Q,Q;A(Q)(G*1),Q;K	Q,$-1;c	a1;F(X)(Q*1),Y;F	24(Y),Y;A	Y,Y;A(Y)(G*1),Y;N	X,Q;K	H,Y;c	a4;A	X,56a;B	S,72a;U	a6;a1:M	Q,Q;U	a4;a2:B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn13568(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a3;M	E,E
A E,r0+24(FP)
T
a3:
A E,r0+24(FP)
T
a4:O	Q,Q;c	a2;O	I,I;c	a5;F	8(I),H;A$0,(G)(H*1);A	I,H;B$0,(G)(H*1);a5:M	E,E
A E,r0+24(FP)
T
a6:F	16(Q),V;B(G)(V*1),V;l	V,S;W	a7;O	Y,Y;c	a7;F	16(Y),V;A(G)(V*1),V;F	16(H),Z;A(G)(Z*1),Z;K	Z,V;W	a7;A	Q,64a;F	20(Y),J;N$20,H;A	V,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),I;O	E,E;c	a9;B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
A	64a,Q;A	56a,X;B	72a,S;B	I,G
A	l3+20(FP),I
a7:N$12,Q;A(G)(Q*1),Q;K	Q,$-1;c	a8;F(Q)(X*1),Y;F	24(Y),Y;A	Y,Y;A(G)(Y*1),Y;N	X,Q;K	H,Y;W	a6;U	a4;a8:M	Q,Q;U	a4;a9:B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
B	I,G;A	64a,Q
A	l3+20(FP),I
U	a4

TEXT ·Fn10472(SB),$88-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),I;A	I,76a;F-16(I),Q;A	Q,80(E);F	28(J),X;A(G)(X*1),X;O	X,X;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;U	a1;a0:F	16(J),X;A(X)(G*1),X;N$16,X;A(X)(G*1),X;N$4,X;A(X)(G*1),X;A	Q,S;A	X,(G)(S*1);M	J,J;M	H,H;A$8503261,L;A	Q,I;B E,(g);A J,8a;B H,16a;A L,24a;A I,28a;P ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:B	G,H;a3:A	76a,E;A	E,80(H)
T

TEXT ·Fn10474(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;F	28(J),G;A(H)(G*1),G;O	G,G;W	a2;F	16(J),G;A(G)(H*1),G;F-32(G),I;A	I,I;A(I)(H*1),I;O	I,I;c	a0;A	I,I;A(I)(H*1),J;O	J,J;W	a1;a0:F-8(G),E;A	E,E;B$0,(H)(E*1)
T
a1:N$8,J;B E,(g);A J,8a;P ·gcasmFwdFn37396(SB)
T
a2:
B	E,m+0(FP)
B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;W	a3
T
a3:
T

TEXT ·Fn10562(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),V;F	8(J),Z;A(Z)(V*1),Z;F	136(J),d;F	88(J),H;F	788(J),G;F	864(J),I;A(I)(V*1),I;N$180,I;F	72(Z),L;q	V,L;C(L),L;B	64(E),Q;A(d)(V*1),S;A(H)(V*1),Y;A(G)(V*1),d;A(I)(V*1),V;l	Q,L;AC	a2;B	56(E),H;y$4,L;B(H)(L*1),G;B	8(H)(L*1),H;A	Z,I;B	Ty0(SB),Z;l	G,Z;W	a1
B	E,m+0(FP)
B(H),Z;A	d,0a;A	V,4a;A	J,8a;F	700(J),X;A	I,J;M	L,L;A	L,I;A$1,Q;B	H,G;A	Q,H;P	Z
B	m+0(FP),V
K	40(V),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:
A E,r0+16(FP)
T
a1:B	G,E;B	Z,J;B	Ty1(SB),H;P	Tsig(SB);a2:P	Tbnd(SB);AA	E,E

TEXT ·Fn10564(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),V;F	8(J),Z;A(Z)(V*1),Z;A	H,d;N$4,H;F	136(J),G;F	88(J),I;F	788(J),Q;F	864(J),X;A(X)(V*1),X;N$180,X;F	72(Z),S;q	V,S;C(S),S;B	64(E),Y;A(d)(V*1),d;A(H)(V*1),H;A(G)(V*1),G;A(I)(V*1),I;A(Q)(V*1),Q;A(X)(V*1),V;l	Y,S;AC	a2;B	56(E),X;y$4,S;B(X)(S*1),Y;B	8(X)(S*1),X;A	Z,S;B	Ty0(SB),Z;l	Y,Z;W	a1
B	E,m+0(FP)
B(X),Z;A	Q,0a;A	V,4a;A	J,8a;F	700(J),V;A	S,J;A	L,Q;A	G,S;A	I,Y;B	X,G;A	d,L;A	H,I;A	V,X;A$17,H;P	Z
B	m+0(FP),V
K	40(V),$0;c	a0;M	E,E
A E,r0+24(FP)
T
a0:
A E,r0+24(FP)
T
a1:B	Y,E;B	Z,J;B	Ty1(SB),H;P	Tsig(SB);a2:P	Tbnd(SB);AA	E,E

TEXT ·Fn10566(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),V;F	8(J),Z;A(Z)(V*1),Z;A	H,d;N$4,H;F	136(J),G;F	88(J),I;F	788(J),L;F	864(J),Q;A(Q)(V*1),Q;N$180,Q;F	72(Z),X;q	V,X;C(X),X;B	64(E),S;A(d)(V*1),d;A(H)(V*1),H;A(G)(V*1),G;A(I)(V*1),Y;A(L)(V*1),I;A(Q)(V*1),V;l	S,X;AC	a2;B	56(E),L;y$4,X;B(L)(X*1),Q;B	8(L)(X*1),L;A	Z,X;B	Ty0(SB),Z;l	Q,Z;W	a1
B	E,m+0(FP)
B(L),Z;A	I,0a;A	V,4a;A	J,8a;F	700(J),V;A	X,J;A	H,I;M	Q,Q;A	V,X;A	G,S;B	L,G;A$22,H;A	d,L;P	Z
B	m+0(FP),V
K	40(V),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:
A E,r0+16(FP)
T
a1:B	Q,E;B	Z,J;B	Ty1(SB),H;P	Tsig(SB);a2:P	Tbnd(SB);AA	E,E

TEXT ·Fn10567(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),V;F	8(J),Z;A(Z)(V*1),Z;A	H,d;N$4,H;F	136(J),G;F	88(J),I;F	788(J),L;F	864(J),Q;A(Q)(V*1),Q;N$180,Q;F	72(Z),X;q	V,X;C(X),X;B	64(E),S;A(d)(V*1),d;A(H)(V*1),H;A(G)(V*1),G;A(I)(V*1),Y;A(L)(V*1),I;A(Q)(V*1),V;l	S,X;AC	a2;B	56(E),L;y$4,X;B(L)(X*1),Q;B	8(L)(X*1),L;A	Z,X;B	Ty0(SB),Z;l	Q,Z;W	a1
B	E,m+0(FP)
B(L),Z;A	I,0a;A	V,4a;A	J,8a;F	700(J),V;A	X,J;A	H,I;M	Q,Q;A	V,X;A	G,S;B	L,G;A$23,H;A	d,L;P	Z
B	m+0(FP),V
K	40(V),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:
A E,r0+16(FP)
T
a1:B	Q,E;B	Z,J;B	Ty1(SB),H;P	Tsig(SB);a2:P	Tbnd(SB);AA	E,E

TEXT ·Fn10568(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),V;F	8(J),Z;A(Z)(V*1),Z;A	H,d;N$4,H;F	136(J),G;F	88(J),I;F	788(J),L;F	864(J),Q;A(Q)(V*1),Q;N$180,Q;F	72(Z),X;q	V,X;C(X),X;B	64(E),S;A(d)(V*1),d;A(H)(V*1),H;A(G)(V*1),G;A(I)(V*1),Y;A(L)(V*1),I;A(Q)(V*1),V;l	S,X;AC	a2;B	56(E),L;y$4,X;B(L)(X*1),Q;B	8(L)(X*1),L;A	Z,X;B	Ty0(SB),Z;l	Q,Z;W	a1
B	E,m+0(FP)
B(L),Z;A	I,0a;A	V,4a;A	J,8a;F	700(J),V;A	X,J;A	H,I;M	Q,Q;A	V,X;A	G,S;B	L,G;A$28,H;A	d,L;P	Z
B	m+0(FP),V
K	40(V),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:
A E,r0+16(FP)
T
a1:B	Q,E;B	Z,J;B	Ty1(SB),H;P	Tsig(SB);a2:P	Tbnd(SB);AA	E,E

TEXT ·Fn10570(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),V;F	8(J),Z;A(Z)(V*1),Z;A	H,d;N$4,H;F	136(J),G;F	88(J),I;F	788(J),L;F	864(J),Q;A(Q)(V*1),Q;N$180,Q;F	72(Z),X;q	V,X;C(X),X;B	64(E),S;A(d)(V*1),d;A(H)(V*1),H;A(G)(V*1),G;A(I)(V*1),Y;A(L)(V*1),I;A(Q)(V*1),V;l	S,X;AC	a2;B	56(E),L;y$4,X;B(L)(X*1),Q;B	8(L)(X*1),L;A	Z,X;B	Ty0(SB),Z;l	Q,Z;W	a1
B	E,m+0(FP)
B(L),Z;A	I,0a;A	V,4a;A	J,8a;F	700(J),V;A	X,J;A	H,I;M	Q,Q;A	V,X;A	G,S;B	L,G;A$24,H;A	d,L;P	Z
B	m+0(FP),V
K	40(V),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:
A E,r0+16(FP)
T
a1:B	Q,E;B	Z,J;B	Ty1(SB),H;P	Tsig(SB);a2:P	Tbnd(SB);AA	E,E

TEXT ·Fn10627(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);F	864(J),Q;A(I)(Q*1),Q;N$12,Q;q	Q,I;C(I),I;B	64(E),Q;O	H,H;A$9428113,H;A$9421284,X;r	X,H;l	Q,I;AC	a3;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty2(SB),I;l	X,I;W	a2
B	E,m+0(FP)
B(G),I;A$16,L;P	I
B	m+0(FP),I
K	40(I),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:N$32,80(I)
A E,r0+16(FP)
T
a2:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn10682(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	32(J),H;B(H)(E*1),H;B	·_consts+792(SB),G;B	H,(E)(G*1);F	24(J),H;B(H)(E*1),H;B	·_consts+800(SB),G;B	H,(E)(G*1);F	16(J),H;B(H)(E*1),H;B	·_consts+808(SB),G;B	H,(E)(G*1);F	8(J),H;B(H)(E*1),H;B	·_consts+816(SB),G;B	H,(E)(G*1);A	J,H;B(H)(E*1),H;B	·_consts+824(SB),G;B	H,(E)(G*1)
T

TEXT ·Fn10695(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),L;A	96(E),I;A	L,Q;n	I,Q;K	Q,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-16(L),Q;A	Q,80(E);B	·_consts+832(SB),Q;B(I)(Q*1),Q;F-4(L),X;A	Q,(I)(X*1);F	8(J),Q;A(I)(Q*1),Q;N$40,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a3;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty2(SB),I;l	X,I;W	a2
B	E,m+0(FP)
A	L,28a;B(G),I;N$-4,L;A$202,H;P	I
B	m+0(FP),I
K	40(I),$0;c	a1
T
a1:A	28a,E;A	E,80(I)
T
a2:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn10700(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	80(E),Q;A	Q,56a;F-16(Q),X;A	X,80(E);A	H,X;B	X,64a;A(X)(G*1),X;F-4(Q),S;A	S,60a;A	X,(G)(S*1);F-4(Q),H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn15023(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;W	a0;B	32(G),H;A	60a,J;A(H)(J*1),J;B	64a,I;A	J,(H)(I*1);a0:A	56a,H;A	H,80(G);AS	CL;R	CL,E
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn10720(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:F-32(Q),I;A	I,80(E);O	J,J;W	a1;B	E,H;U	a3;a1:A	J,I;A(L)(I*1),I;O	I,I;W	a2;B	E,H;U	a3;a2:B	·_consts+840(SB),I;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a6;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),J;l	Q,J;W	a5
B	E,m+0(FP)
B(G),I;A	H,J;P	I
B	m+0(FP),H
K	40(H),$0;W	a4;a3:N$32,80(H)
T
a4:
T
a5:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn10763(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	12(J),I;A(G)(I*1),Q;K	Q,H;AJ	a1;O	H,H;c	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
B	G,56a;A	I,52a;A	J,I;A(G)(I*1),I;F	4(J),Q;N(G)(Q*1),I;A	L,J;A	H,L;A	I,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),H
B	56a,G
A	l0+8(FP),J
A	52a,I;a0:F	4(J),E;N	H,(G)(E*1);n	H,(G)(I*1);a1:
T

TEXT ·Fn10782(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	20(J),L;A(L)(I*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:F	4(J),L;A(L)(I*1),L;N$16,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn10783(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	20(J),L;A(L)(I*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:F	4(J),L;A(L)(I*1),L;N$12,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,G;B	H,E;A	G,H;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn10784(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	20(J),L;A(I)(L*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:F	4(J),L;A(I)(L*1),L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,G;B	H,E;A	G,H;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn10785(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	20(J),L;A(L)(I*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:F	4(J),L;A(I)(L*1),L;N$4,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn10786(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	20(J),L;A(L)(I*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:F	4(J),L;A(L)(I*1),L;N$8,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,G;B	H,E;A	G,H;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn10802(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	G,44a;F-16(G),I;A	I,80(E);O	H,H;c	a0;A$1,J;A$1312,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11492(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),H;U	a3;a0:A$1,J;A$1312,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11470(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:B	32(G),H;a3:A	E,J;A$163,(H)(J*1)
A	l0+8(FP),J
A	J,J;A	E,(H)(J*1);A	44a,E;A	E,80(G)
T

TEXT ·Fn10826(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	8(J),H;B$0,(E)(H*1);F	48(J),G;A$0,(E)(G*1);F	40(J),G;B$0,(E)(G*1);F	32(J),G;B$0,(E)(G*1);F	24(J),G;B$0,(E)(G*1);F	16(J),G;B$0,(E)(G*1);A	J,G;B$0,(E)(G*1);A$27830332,(E)(H*1)
T

TEXT ·Fn10853(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	36(J),L;A(I)(L*1),J;O	J,J;c	a2;B	·_consts+840(SB),Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a5;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),I;l	X,I;W	a4
B	E,m+0(FP)
A	L,28a;B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),E;A	28a,G;A$0,(E)(G*1);U	a3;a1:
T
a2:B	E,H;a3:N$32,80(H)
T
a4:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn10856(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	48(J),L;A(I)(L*1),J;O	J,J;c	a2;B	·_consts+840(SB),Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a5;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),I;l	X,I;W	a4
B	E,m+0(FP)
A	L,28a;B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),E;A	28a,G;B$0,(E)(G*1);U	a3;a1:
T
a2:B	E,H;a3:N$32,80(H)
T
a4:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn10861(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	12(J),L;A(I)(L*1),J;O	J,J;c	a2;B	·_consts+840(SB),Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a5;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),I;l	X,I;W	a4
B	E,m+0(FP)
A	L,28a;B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),E;A	28a,G;B$0,(E)(G*1);U	a3;a1:
T
a2:B	E,H;a3:N$32,80(H)
T
a4:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn10895(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	G,64a;F-16(G),I;F-4(G),Q;q	32(E),Q;A	I,80(E);A	H,(Q);N$-8,G;A	H,L;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13849(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;B	32(G),I;A	64a,L;N$-8,L;A	L,68a;A(L)(I*1),J;A	E,H;B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;A	E,60a;B	32(G),H;A	68a,I;A(I)(H*1),J;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:A	64a,G;A	G,80(H);A	60a,E
A E,r0+16(FP)
T

TEXT ·Fn10929(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
F	20(H),J;A	J,60a;F	16(H),G;q	32(E),G;A(G),L;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn37982(SB);C 24a,E;O	E,E;c	a0;A$-1,E;U	a2;a0:
B	m+0(FP),E
A	60a,J;A$9836296,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37992(SB);C 16a,E
B	m+0(FP),G
B	32(G),G
A	l1+12(FP),I
F(I)(E*1),L;F	20(L),L;A	L,Q;R(G)(Q*1),Q;O	Q,Q;A$0,Q;r	L,Q;O	Q,Q;c	a1;A$-1,E;U	a2;a1:
A	l2+16(FP),H
A	l3+20(FP),J
N	J,H;A	H,H;O	I,I;A$0,J;A	60a,I;r	I,J;A	J,(G)(H*1);M	E,E;a2:
A E,r0+32(FP)
T

TEXT ·Fn10932(SB),$40-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
t	AL,(E);K	X,$1;W	a0;B	32(E),G;N$20,H;U	ae;a0:
B	E,m+0(FP)
A	H,l1+12(FP)
A	X,l5+28(FP)
B E,(g);P ·gcasmFwdFn12034(SB)
B	m+0(FP),E
B	32(E),H
A	l1+12(FP),G
N$20,G;U	a2;a1:A	I,G;a2:F	1(G),I;A	G,L;q	H,L;AI(L),L;R	DIB,Q;K	Q,$32;W	a3;A	I,G;U	a2;a3:F-14(L),X;K	X,$-6;AN	a1;K	Q,$43;W	a4;A$1,G;U	a5;a4:K	Q,$45;W	a6;M	G,G;a5:A	I,Q;q	H,Q;AI(Q),L;U	a7;a6:A	G,I;A$1,G;a7:N$-48,L;K	L,$9;AN	a8;u	I;M	J,J;U	ac;a8:M	J,J;a9:B	·_consts+848(SB),I;B	J,L;Az	L;O	G,G;Av	L,J;B	J,(H)(I*1)
A	l5+28(FP),H
K	H,$8;c	aa;B E,(g);B J,8a;P ·gcasmFwdFn12033(SB);aa:M	E,E
A E,r0+32(FP)
T
ab:u	I;B	Q,J;A	X,L;ac:AO(J)(J*1),Q;AO(Q)(Q*4),Q;A	I,X;q	H,X;AI(X),X;N$-48,X;A	L,L;BH	L,Q;K	X,$10;AJ	ab;B	Q,J;U	a9;ad:A	J,H;ae:F	1(H),J;A	H,I;q	G,I;AI(I),I;R	SIB,L;K	L,$32;W	af;A	J,H;U	ae;af:F-14(I),Q;K	Q,$-6;AN	ad;K	L,$43;W	ag;A$1,E;U	ah;ag:K	L,$45;W	ai;M	E,E;ah:A	J,L;q	G,L;AI(L),I;U	aj;ai:A	H,J;A$1,E;aj:F-48(I),H;K	H,$9;AN	ak;u	J;M	I,I;U	an;ak:M	H,H;al:B	·_consts+848(SB),J;B	H,I;Az	H;O	E,E;Av	H,I;B	I,(G)(J*1);M	E,E
A E,r0+32(FP)
T
am:u	J;A	L,H;an:q	I,I;AO(I)(I*4),I;A	J,L;q	G,L;AI(L),L;N$-48,L;A	H,H;BH	H,I;K	L,$10;AJ	am;B	I,H;U	al

TEXT ·Fn10951(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	G,56a;N$-16,G;A	G,60a;A	G,80(E);A$3,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn14043(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;B	32(G),I;A	60a,L;A	L,Q;j$-5,E
A	l1+12(FP),X
O	X,X;A$4,H;A$0,X;r	X,H;w	H,E;A	E,(I)(Q*1);B	G,E
A	l0+8(FP),J
A$4,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn14043(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:A	56a,H;A	H,80(G);K	E,$-1;A$0,E;A$-1,H;Ag	H,E
A E,r0+16(FP)
T

TEXT ·Fn10952(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	80(E),I;A	I,52a;F-16(I),Q;A	Q,80(E);F-12(I),X;A	J,(G)(X*1);A	Q,X;A$1024,(G)(X*1);F-8(I),X;j$-1024,J;F	1024(J),S;A	S,(G)(X*1);M	J,J;A$2,H;A$9472097,L;A	Q,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:A	52a,E;A	E,80(G)
T

TEXT ·Fn10961(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);B	·_consts+856(SB),L;A(I)(L*1),L;AT$20,L;AH	a1;A$28086996,G;U	a2;a1:A$27830616,G;a2:A	G,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;c	a3
T
a3:N$32,80(I)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn10976(SB),$88-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
O	J,J;c	a0;A$112,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn10977(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a1;U	a2;a0:A$23672256,J;A$8496,L;A	H,I;A$112,Q;A$22,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn10974(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;W	a2;a1:A	E,76a;A	E,J;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn10975(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;O	E,E;c	a4;A	76a,J;O	J,J;c	a3;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn10958(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A	76a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T
a4:
T

TEXT ·Fn10989(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),Q;A(Q)(G*1),Q;O	Q,Q;W	a1
A	H,l1+12(FP)
B	·_consts+864(SB),Q;A(Q)(G*1),G;O	G,G;W	a0;A$8786758,J;A$8,H;A$8828662,L;M	I,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;B	32(G),E
A	l1+12(FP),H
N$8,H;A$2,(E)(H*1)
T
a0:M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn10967(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),H
A	l1+12(FP),G
N$8,G;O	E,E;A$2,E;A$3,J;r	J,E;A	E,(H)(G*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn10990(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),Q;A(Q)(G*1),Q;O	Q,Q;W	a1
A	H,l1+12(FP)
B	·_consts+864(SB),Q;A(Q)(G*1),G;O	G,G;W	a0;A$8786758,J;A$8,H;A$8890730,L;M	I,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;B	32(G),E
A	l1+12(FP),H
N$8,H;A$2,(E)(H*1)
T
a0:A$16,J;B E,(g);A J,8a;P ·gcasmFwdFn10967(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),H
A	l1+12(FP),G
N$8,G;O	E,E;A$2,E;A$3,J;r	J,E;A	E,(H)(G*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn11002(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;N$28,J;A(G)(J*1),J;O	J,J;W	a2;B	·_consts+872(SB),E;A(E)(G*1),E;O	E,E;c	a0;N$16,E;A$0,(G)(E*1);a0:B	·_consts+880(SB),E;A(E)(G*1),E;O	E,E;c	a1;N$16,E;A$0,(G)(E*1);a1:F	8(H),E;A$3,(G)(E*1)
T
a2:
B	E,m+0(FP)
B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3
T
a3:
T

TEXT ·Fn11072(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	80(E),L;A	L,44a;F-16(L),Q;A	Q,80(E);F-12(L),X;A	H,(G)(X*1);A	Q,X;A	J,(G)(X*1);N$-8,L;B$0,(G)(L*1);M$1,I;A	I,J;A	Q,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11073(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0
A	l2+16(FP),H
O	H,H;W	a2;A	E,40a;B	G,E
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+24(FP)
T
a1:A	40a,E;B	H,G;a2:A	44a,H;A	H,80(G)
A E,r0+24(FP)
T

TEXT ·Fn11079(SB),$56-12
D
B m+0(FP),E
B	32(E),I;B	·_consts+888(SB),L;A(L)(I*1),L;O	L,L;c	a0;B	64(E),I;C	L,L;l	I,L;AC	a5;B	56(E),I;y$4,L;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty6(SB),J;l	Q,J;W	a4;B(G),H;AD$-24;P	H;AD$24
B	m+0(FP),H
K	40(H),$0;W	a1
A E,r0+8(FP)
T
a0:B	·_consts+896(SB),G;A(G)(I*1),J;O	J,J;c	a3;A$28087280,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14104(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+8(FP)
T
a2:K	E,$-1;A$0,E;A$28087280,H;r	H,E
A E,r0+8(FP)
T
a3:M	E,E
A E,r0+8(FP)
T
a4:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);AA	E,E

TEXT ·Fn11086(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	80(E),G;A	G,60a;F-16(G),Q;N$-4,G;q	32(E),G;A	Q,80(E);A	I,(G);B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn11087(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1
A	l1+12(FP),H
K	E,H;AJ	a0;B	32(G),J
A	l0+8(FP),I
F(H)(I*1),I;F-1(I),I;A	I,I;AB$0,(J)(I*1);F-1(H),E;a0:A	60a,H;A	H,80(G)
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn11096(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;AT$6,L;AJ	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
F	20(J),I;A(G)(I*1),I;A(I)(G*1),J;C	H,H;B E,(g);A J,8a;B H,16a;P ·gcasmFwdFn13327(SB);C 24a,E
B	m+0(FP),G
B	32(G),G;O	E,E;W	a0;M	H,H;U	a1;a0:A	E,H;A(H)(G*1),H;a1:O	H,H;W	a2
A	l0+8(FP),H
N$8,H;A$5,(G)(H*1);A$-1,E
A E,r0+24(FP)
T
a2:F	8(H),J
A	l3+20(FP),I
A	I,(G)(J*1);N$4,H
A	l2+16(FP),J
A	J,(G)(H*1);M	E,E
A E,r0+24(FP)
T
a3:F	8(J),H;A$11,(G)(H*1);A$-1,E
A E,r0+24(FP)
T

TEXT ·Fn1110(SB),$0-40
D
B m+0(FP),E
B l0+8(FP),J
B l1+16(FP),H
B l2+24(FP),L
AO-15(J),G;l	G,$-14;AH	a0;M	H,H;U	a3;a0:AO-14(H),G;l	G,$-13;AH	a1;M	H,H;U	a3;a1:AO-31(L),G;l	G,$-30;AH	a2;M	H,H;U	a3;a2:BD$30,H,H;BD$1461,J,G;AR$2,G;q	G,H;AO(L)(H*1),H;AO	2375444(H),H;a3:B	H,E
B E,r0+32(FP)
T

TEXT ·Fn11102(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);K	J,$-1;c	a5;B	32(E),I;B	·_consts+904(SB),L;R(I)(L*1),L;O	L,L;W	a0;M	E,E;U	a3;a0:B	·_consts+912(SB),L;A(L)(I*1),L;O	L,L;W	a1;M	E,E;U	a3;a1:B	·_consts+920(SB),L;A(L)(I*1),L;K	L,J;c	a2;M	E,E;U	a3;a2:B	·_consts+928(SB),L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a7;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty6(SB),J;l	Q,J;W	a6
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a4;a3:
A E,r0+16(FP)
T
a4:M	E,E
A E,r0+16(FP)
T
a5:A$1,E
A E,r0+16(FP)
T
a6:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);AA	E,E

TEXT ·Fn11110(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(J),I;R(I)(G*1),I;C	H,L;AT$2,I;AJ	a0;F	16(J),I;A(G)(I*1),I;F	12(J),Q;A(Q)(G*1),Q;w	H,Q;F(I)(Q*4),H;A	H,H;A(H)(G*1),H;K	H,$-1;W	a8;M	H,H;U	a2;a0:F	20(J),I;A(G)(I*1),I;l	I,L;AC	a1;F	16(J),I;s$4,H;N(G)(I*1),H;F	8(H),I;R(I)(G*1),I;O	I,I;W	a2;a1:M	H,H;a2:O	H,H;c	a7
B	E,m+0(FP)
A	J,l0+8(FP)
B	L,56a;A	H,H;F	56(J),I;R(I)(G*1),I;A(H)(G*1),H;K	I,$1;W	a3;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
U	a4;a3:A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a5;a4:
A	l0+8(FP),J
B	56a,H;B E,(g);A J,8a;B H,16a;P ·gcasmFwdFn13312(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a6;a5:M	E,E
A E,r0+16(FP)
T
a6:O	E,E;AV	CL;R	CL,E
A E,r0+16(FP)
T
a7:M	E,E
A E,r0+16(FP)
T
a8:F(H)(I*1),Q;F	16(Q),Q;A	Q,Q;B(G)(Q*1),Q;F(H)(I*1),X;l	Q,L;W	a9;F(H)(I*1),Q;F	24(Q),Q;A	Q,Q;A(G)(Q*1),Q;O	Q,Q;c	aa;a9:F(H)(I*1),H;F	12(H),H;A	H,H;A(H)(G*1),H;K	H,$-1;W	a8;M	H,H;U	a2;aa:A	X,H;U	a2

TEXT ·Fn11149(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	4(J),I;A(G)(I*1),I;A(I)(G*1),G;O	G,G;c	a1
B	E,m+0(FP)
A	J,l0+8(FP)
B	I,56a;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11211(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+24(FP)
T
a0:B	32(G),H
A	l0+8(FP),G
N$80,G;k(G)(H*1),J;B	56a,I;A(I)(H*1),I;N$80,I;k(I)(H*1),I;j$65527,J;j$8,I;w	I,J;Aa	J,(H)(G*1)
A E,r0+24(FP)
T
a1:A$-1,E
A E,r0+24(FP)
T

TEXT ·Fn11150(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(J),I;A(I)(G*1),J;A	J,44a;A	J,I;A(I)(G*1),G;O	G,G;W	a0;M	H,H;U	a1;a0:O	H,H;A$7,H;A$3,I;r	I,H;A	G,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11206(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;A	44a,J;A	E,H;B	G,E;a1:A	H,40a;N$16,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H;A	44a,J;F	32(J),G;A(G)(H*1),H;O	H,H;c	a2;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;A	44a,J;a2:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a4;a3:M	E,E
A E,r0+16(FP)
T
a4:A	40a,E
A E,r0+16(FP)
T

TEXT ·Fn11237(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);M	H,H;A	H,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11236(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;W	a0;M	E,E;U	a4;a0:B	32(G),X;A	E,S;A(S)(X*1),S;O	S,S;W	a1;M	E,E;U	a4;a1:N$32,S;A(S)(X*1),X;O	X,X;W	a2;M	E,E;U	a4;a2:B	64(G),S;C	X,X;l	S,X;AC	a6;B	56(G),S;y$4,X;B(S)(X*1),Y;B	8(S)(X*1),X;B	Ty7(SB),J;l	Y,J;W	a5;B(X),S;A	E,J
A	l0+8(FP),H
A	l1+12(FP),L
A	l2+16(FP),I
A	l3+20(FP),Q
B	G,E;B	X,G;AD$-32;P	S;AD$32
B	m+0(FP),X
K	40(X),$0;c	a4;a3:M	E,E
A E,r0+24(FP)
T
a4:
A E,r0+24(FP)
T
a5:B	Y,E;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AA	E,E

TEXT ·Fn11242(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	116(J),I;A(I)(G*1),L;O	L,L;c	a0;N$20,L;A(L)(G*1),L;U	a1;a0:M	L,L;a1:O	H,H;c	a2;N$24,H;A(H)(G*1),H;A	H,Q;u(G)(Q*1);U	a3;a2:M	H,H;a3:A	H,(G)(I*1);O	L,L;c	a4
B	E,m+0(FP)
F	24(L),H;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn13499(SB)
B	m+0(FP),H
K	40(H),$0;W	a5;a4:
T
a5:
T

TEXT ·Fn11372(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	80(E),G;A	96(E),Q;A	G,X;n	Q,G;K	G,$65536;AF	a0;P Hp18(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
F-32(X),G;A	G,80(E);A	H,J;A	L,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11851(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a1;A$-1,E;U	a4;a1:B	32(G),I;B	·_consts+936(SB),Q
A	l1+12(FP),X
F(Q)(X*4),Q;A	Q,Q;q	Q,I;C(I),I;B	64(G),Q;l	Q,I;AC	a6;B	56(G),Q;y$4,I;B(Q)(I*1),E;B	8(Q)(I*1),I;B	Ty2(SB),J;l	E,J;W	a5;B(I),Q;B	G,E
A	l0+8(FP),J
A	l2+16(FP),H
A	l3+20(FP),L
B	I,G;AD$-32;P	Q;AD$32
B	m+0(FP),I
K	40(I),$0;c	a3;a2:M	E,E
A E,r0+24(FP)
T
a3:B	I,G;a4:N$32,80(G)
A E,r0+24(FP)
T
a5:B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:U	a7

TEXT ·Fn1138(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),G;A	G,60a;A(G)(H*1),G;F	16(J),I;A(I)(H*1),H;Aw	H;f$30,H;j$1,H;n	H,G;s$4,G;F	552(G),J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,56a;A	E,J;A$504,L;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	56a,J;N$504,J;A	J,52a
B	m+0(FP),E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	56a,G;F	528(G),J;A$0,(H)(J*1);A	60a,J;A(J)(H*1),J;O	J,J;c	a4
A	l0+8(FP),I
F	19(I),L;R(L)(H*1),L;AT$1,L;AH	a0;F	216(I),L;A(L)(H*1),L;O	L,L;W	a1;a0:F	32(I),L;U	a2;a1:B	·_consts(SB),Q;A(Q)(H*1),Q;N	L,Q;A	Q,Q;A(Q)(H*1),L;a2:A	L,L;A(L)(H*1),L;A	J,Q;s$4,J;A	I,I;R(I)(H*1),I;N$536,G;N	L,J;K	I,$1;W	ab;A	Q,I;j$3,Q;O	Q,Q;W	a9;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:A	52a,E
A E,r0+16(FP)
T
a5:AG	I;j$268435455,I;K	I,$3;AH	a7;U	a4;a6:N$64,G;A	I,L;a7:F	8(L),I;B(I)(H*1),I;F	8(G),Q;B	I,(H)(Q*1);A	L,I;B(I)(H*1),I;A	G,Q;B	I,(H)(Q*1);F	24(L),I;A	I,I;B(I)(H*1),I;F	24(G),Q;A	Q,Q;B	I,(H)(Q*1);F	16(L),I;A	I,I;B(I)(H*1),I;F	16(G),Q;A	Q,Q;B	I,(H)(Q*1);F	40(L),I;A	I,I;B(I)(H*1),I;F	40(G),Q;A	Q,Q;B	I,(H)(Q*1);F	32(L),I;A	I,I;B(I)(H*1),I;F	32(G),Q;A	Q,Q;B	I,(H)(Q*1);F	48(L),I;A	I,I;B(I)(H*1),I;F	48(G),Q;A	Q,Q;B	I,(H)(Q*1);F	56(L),I;A	I,I;B(I)(H*1),I;F	56(G),Q;A	Q,Q;B	I,(H)(Q*1);F	64(L),I;K	I,J;W	a6;U	a4;a8:AG	Q;a9:F	8(L),X;B(X)(H*1),X;F	8(G),S;B	X,(H)(S*1);A	L,X;B(X)(H*1),X;A	G,S;B	X,(H)(S*1);N$16,G;N$16,L;K	Q,$1;W	a8;U	a5;aa:N$16,G;A	I,L;ab:F	4(L),I;A	I,I;A(I)(H*1),I;A	L,Q;A(Q)(H*1),Q;F	8(L),X;A	X,X;A(X)(H*1),X;F	8(G),S;A	S,S;A	X,(H)(S*1);F	4(G),S;A	S,S;A	I,(H)(S*1);A	G,I;A	Q,(H)(I*1);O$65280,X;c	ac;A	Q,I;u(H)(I*1);ac:F	12(L),I;A	I,I;A(I)(H*1),I;F	12(G),Q;A	Q,Q;A	I,(H)(Q*1);F	16(L),I;K	I,J;W	aa;U	a4

TEXT ·Fn11506(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	80(E),I;F-16(I),Q;A	Q,80(E);B	·_consts+944(SB),X;A(G)(X*1),X;O	X,X;W	aj;F	8(L),X;R(X)(G*1),X;K	X,$10;W	a0;A	L,S;A(S)(G*1),L;F	16(L),S;R(G)(S*1),X;N$8,L;a0:R	R9B,X;N$-2,X;C	X,X;l	X,$17;AN	ag;AO ·Fn11506_jt110(SB),S;U(S)(X*8);z$0x0F;z$0x1F;z$0x80;AU$0xE76D9D15;z$0x0F;z$0x1F;z$0x80;AU$0x189262EA;U a1;z$0x0F;z$0x1F;z$0x80;AU$0xE770B69E;z$0x0F;z$0x1F;z$0x80;AU$0x188F4961;U a2;z$0x0F;z$0x1F;z$0x80;AU$0xE773CE74;z$0x0F;z$0x1F;z$0x80;AU$0x188C318B;U a3;z$0x0F;z$0x1F;z$0x80;AU$0xE773CCC1;z$0x0F;z$0x1F;z$0x80;AU$0x188C333E;U a4;z$0x0F;z$0x1F;z$0x80;AU$0xE77607B1;z$0x0F;z$0x1F;z$0x80;AU$0x1889F84E;U a5;z$0x0F;z$0x1F;z$0x80;AU$0xE778EE40;z$0x0F;z$0x1F;z$0x80;AU$0x188711BF;U a6;z$0x0F;z$0x1F;z$0x80;AU$0xE77900F1;z$0x0F;z$0x1F;z$0x80;AU$0x1886FF0E;U a7;z$0x0F;z$0x1F;z$0x80;AU$0xF735351E;z$0x0F;z$0x1F;z$0x80;AU$0x08CACAE1;U a8;z$0x0F;z$0x1F;z$0x80;AU$0xF7384628;z$0x0F;z$0x1F;z$0x80;AU$0x08C7B9D7;U ad;z$0x0F;z$0x1F;z$0x80;AU$0xF7352939;z$0x0F;z$0x1F;z$0x80;AU$0x08CAD6C6;U a9;z$0x0F;z$0x1F;z$0x80;AU$0xF73225C7;z$0x0F;z$0x1F;z$0x80;AU$0x08CDDA38;U aa;z$0x0F;z$0x1F;z$0x80;AU$0xF73B36E9;z$0x0F;z$0x1F;z$0x80;AU$0x08C4C916;U ab;z$0x0F;z$0x1F;z$0x80;AU$0xF73B3F68;z$0x0F;z$0x1F;z$0x80;AU$0x08C4C097;U ac;z$0x0F;z$0x1F;z$0x80;AU$0xF74087FC;z$0x0F;z$0x1F;z$0x80;AU$0x08BF7803;U ae;z$0x0F;z$0x1F;z$0x80;AU$0xF73D738C;z$0x0F;z$0x1F;z$0x80;AU$0x08C28C73;U af;a1:A$8905609,L;U	ah;a2:A$8879606,L;U	ah;a3:A$8482294,L;U	ah;a4:A$8524692,L;U	ah;a5:A$8850815,L;U	ah;a6:A$8423666,L;U	ah;a7:A	L,X;A(X)(G*1),X;N$16,X;A(G)(X*1),X;N$4,X;A(X)(G*1),X;N$20,X;A	X,L;U	ah;a8:A$8987399,L;U	ah;a9:A$8952984,L;U	ah;aa:A$8952703,L;U	ah;ab:A$9017202,L;U	ah;ac:A$9023364,L;U	ah;ad:P Hp18(SB);U	ak;ae:A$8787396,L;U	ah;af:A$8524527,L;U	ah;ag:A$8793884,L;ah:
B	E,m+0(FP)
A	I,52a;N$-12,I;A	L,(G)(I*1);A	Q,I;A	H,(G)(I*1);A$8754513,H;A	Q,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11510(SB)
B	m+0(FP),G
K	40(G),$0;W	ai;B	G,E;A	52a,I;U	aj;ai:
T
aj:A	I,80(E)
T
ak:U	ak

TEXT ·Fn11507(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	80(E),I;F-16(I),Q;A	Q,80(E);B	·_consts+944(SB),X;A(G)(X*1),X;O	X,X;W	aj;F	8(L),X;R(X)(G*1),X;K	X,$10;W	a0;A	L,S;A(S)(G*1),L;F	16(L),S;R(G)(S*1),X;N$8,L;a0:R	R9B,X;N$-2,X;C	X,X;l	X,$17;AN	ag;AO ·Fn11507_jt110(SB),S;U(S)(X*8);z$0x0F;z$0x1F;z$0x80;AU$0x2926FA0E;z$0x0F;z$0x1F;z$0x80;AU$0xD6D905F1;U a1;z$0x0F;z$0x1F;z$0x80;AU$0x2923E751;z$0x0F;z$0x1F;z$0x80;AU$0xD6DC18AE;U a2;z$0x0F;z$0x1F;z$0x80;AU$0x2937AB97;z$0x0F;z$0x1F;z$0x80;AU$0xD6C85468;U a3;z$0x0F;z$0x1F;z$0x80;AU$0x2937A67E;z$0x0F;z$0x1F;z$0x80;AU$0xD6C85981;U a4;z$0x0F;z$0x1F;z$0x80;AU$0x2935725A;z$0x0F;z$0x1F;z$0x80;AU$0xD6CA8DA5;U a5;z$0x0F;z$0x1F;z$0x80;AU$0x29324E9F;z$0x0F;z$0x1F;z$0x80;AU$0xD6CDB160;U a6;z$0x0F;z$0x1F;z$0x80;AU$0x29325DEA;z$0x0F;z$0x1F;z$0x80;AU$0xD6CDA215;U a7;z$0x0F;z$0x1F;z$0x80;AU$0x2E708471;z$0x0F;z$0x1F;z$0x80;AU$0xD18F7B8E;U a8;z$0x0F;z$0x1F;z$0x80;AU$0x2E6E3883;z$0x0F;z$0x1F;z$0x80;AU$0xD191C77C;U ad;z$0x0F;z$0x1F;z$0x80;AU$0x2E707526;z$0x0F;z$0x1F;z$0x80;AU$0xD18F8AD9;U a9;z$0x0F;z$0x1F;z$0x80;AU$0x2E7393C8;z$0x0F;z$0x1F;z$0x80;AU$0xD18C6C37;U aa;z$0x0F;z$0x1F;z$0x80;AU$0x2E6B2C92;z$0x0F;z$0x1F;z$0x80;AU$0xD194D36D;U ab;z$0x0F;z$0x1F;z$0x80;AU$0x2E6B3877;z$0x0F;z$0x1F;z$0x80;AU$0xD194C788;U ac;z$0x0F;z$0x1F;z$0x80;AU$0x2E652AC7;z$0x0F;z$0x1F;z$0x80;AU$0xD19AD538;U ae;z$0x0F;z$0x1F;z$0x80;AU$0x2E680FA3;z$0x0F;z$0x1F;z$0x80;AU$0xD197F05C;U af;a1:A$8905609,L;U	ah;a2:A$8879606,L;U	ah;a3:A$8482294,L;U	ah;a4:A$8524692,L;U	ah;a5:A$8850815,L;U	ah;a6:A$8423666,L;U	ah;a7:A	L,X;A(X)(G*1),X;N$16,X;A(G)(X*1),X;N$4,X;A(X)(G*1),X;N$20,X;A	X,L;U	ah;a8:A$8987399,L;U	ah;a9:A$8952984,L;U	ah;aa:A$8952703,L;U	ah;ab:A$9017202,L;U	ah;ac:A$9023364,L;U	ah;ad:P Hp18(SB);U	ak;ae:A$8787396,L;U	ah;af:A$8524527,L;U	ah;ag:A$8793884,L;ah:
B	E,m+0(FP)
A	I,52a;N$-12,I;A	L,(G)(I*1);A	Q,I;A	H,(G)(I*1);A$8754309,H;A	Q,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11510(SB)
B	m+0(FP),G
K	40(G),$0;W	ai;B	G,E;A	52a,I;U	aj;ai:
T
aj:A	I,80(E)
T
ak:U	ak

TEXT ·Fn11698(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),Q;A(G)(Q*1),Q;K	Q,$1;c	a0;A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$1,J;M	H,H;A	H,L;A	H,I;A	H,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a0:B	·_consts+952(SB),Q;A(Q)(G*1),Q;F	16(J),X;A(X)(G*1),H;B	·_consts+960(SB),X;A(X)(G*1),X;N$92,X;A(X)(G*1),L;F	48(J),I;A	Q,J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn11630(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn11813(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
t	AL,(E);A$1,X;M	S,S;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;P ·gcasmFwdFn11794(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),E
A	l0+8(FP),H
A	H,H;A(E)(H*1),H;F	52(H),G;w$8388608,(E)(G*1);F	204(H),G;A(E)(G*1),G;O	G,G;W	a0;N$4,H;w$16,(E)(H*1);a0:
T
a1:
T

TEXT ·Fn11863(SB),$56-8
D
B m+0(FP),E
B	32(E),G;A	80(E),L;N$-16,L;A	L,80(E);B	·_consts+968(SB),I;A(I)(G*1),I;B	·_consts+976(SB),Q;A(Q)(G*1),Q;A	I,X;n	Q,I;A	L,S;K	Q,X;A$0,Q;As	I,Q;A	Q,(G)(S*1);A$64,J;A$8738367,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13872(SB)
B	m+0(FP),G
K	40(G),$0;W	a0;P Hp18(SB);U	a1;a0:
T
a1:U	a1

TEXT ·Fn11929(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A(H)(G*1),J;A	J,G;R(H)(G*1),G;K	G,$1;W	a0;F	17(J),G;R(G)(H*1),G;O	G,G;c	a0;F	8(J),G;A(H)(G*1),I;A(I)(H*1),L;F-1(L),Q;A	Q,(H)(I*1);K	L,$1;W	a0;A	J,36a;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	36a,J;a0:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn12009(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	12(J),G;A(G)(H*1),G;A	G,I;R(I)(H*1),I;K	I,$1;c	a0;A	J,J;A(J)(H*1),J;F	24(J),I;R(I)(H*1),I;j$252,I;K	I,$204;W	a0;B	·_consts+984(SB),I;A(I)(H*1),I;N$16,J;A(J)(H*1),J;F(I)(J*4),J;A	J,J;A(J)(H*1),G;a0:A	G,E
A E,r0+16(FP)
T

TEXT ·Fn12052(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	80(E),H;A	H,60a;F-16(H),Q;A	Q,80(E);F	20(J),Q;A(Q)(G*1),Q;N$4,Q;F	8(J),X;A(X)(G*1),J;F-4(H),X;F-8(H),L;A(Q)(G*1),G;A	G,56a;A	X,H;M	I,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn11837(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),G;A	60a,I;N$-8,I;A(I)(G*1),H;A	56a,J;N$20,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn12053(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:A	60a,E;A	E,80(G)
T

TEXT ·Fn12077(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	80(E),L;A	L,52a;F-16(L),I;A	I,80(E);F	8(J),Q;A(Q)(G*1),Q;F	12(J),X;A(X)(G*1),X;N$4,X;A(X)(G*1),X;A	I,S;A	X,(G)(S*1);F-12(L),X;A	Q,(G)(X*1);B	·_consts+992(SB),Q;A(Q)(G*1),J;A$8409122,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:A	52a,E;A	E,80(G)
T

TEXT ·Fn12099(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;B	·_consts+1000(SB),L;AB$0,(I)(L*1);B	·_consts+1008(SB),L;R(I)(L*1),L;K	L,$1;c	a2;B	·_consts+1016(SB),L;A(I)(L*1),L;O	L,L;W	a1;B	·_consts+1024(SB),L;A(I)(L*1),I;O	I,I;c	a0;B	64(E),L;C	I,I;l	L,I;AC	a6;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),I;l	Q,I;W	a5;B(G),H;AD$-8;P	H;AD$8
B	m+0(FP),H
K	40(H),$0;W	a3;a0:
T
a1:B E,(g);P ·gcasmFwdFn11491(SB)
B	m+0(FP),H
K	40(H),$0;W	a3
T
a2:B E,(g);P ·gcasmFwdFn12022(SB)
B	m+0(FP),H
K	40(H),$0;W	a3;P Hp18(SB);U	a4;a3:
T
a4:U	a4;a5:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AA	E,E

TEXT ·Fn12184(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(H),I;A(I)(G*1),L;F	8(L),I;A(G)(I*1),I;K	I,$4;c	a1
B	E,m+0(FP)
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn12185(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:
A E,r0+16(FP)
T
a1:A	L,I;B(G)(I*1),I;F	12(H),L;A(L)(G*1),L;F(J)(L*1),Q;F(J)(L*1),J;F	8(J),J;A	J,J;A$4,(G)(J*1);A	Q,J;NOTQ	I;B	I,(G)(J*1);F	28(H),E
A E,r0+16(FP)
T

TEXT ·Fn12388(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,X;B	X,64a;A	H,(G)(X*1);F	8(H),S;F	32(H),Y;A(Y)(G*1),Y;F(J)(Y*1),V;F	8(V),V;A	V,V;R(G)(V*1),Z;A(S)(G*1),S;F(J)(Y*1),L;O	Z,Z;W	a0;A$1,(G)(V*1);a0:
B	E,m+0(FP)
F	16(J),G;A	H,I;A	J,Q;A	G,J;A	S,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn12387(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:B	32(G),H;B	64a,G;A(G)(H*1),E;N$56,E
A E,r0+16(FP)
T

TEXT ·Fn1239(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F	40(J),H;q	32(E),H;R(H),H;AT$5,H;AH	a0;A$24,J;B E,(g);A J,8a;P ·gcasmFwdFn11413(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),H;U	a3;a0:B E,(g);P ·gcasmFwdFn11436(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:B	32(H),H;a3:F	8(E),G;B$0,(H)(G*1)
A	l0+8(FP),J
A	J,I;A	E,(H)(I*1);A	E,I;B$0,(H)(I*1);F	16(E),I;B$0,(H)(I*1);N$12,J;A(H)(J*1),J;A	J,(H)(G*1);M	E,E
A E,r0+16(FP)
T

TEXT ·Fn12461(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(H),I;F	16(H),L;A(L)(G*1),L;F	8(H),Q;A(Q)(G*1),Q;A	Q,X;A(G)(X*1),X;N(G)(I*1),J;F(J)(L*4),J;A	J,J;A	X,(G)(J*1);F	9(Q),J;R(G)(J*1),J;O	J,J;c	a0;A	X,J;u(G)(J*1);a0:F	28(H),E
A E,r0+16(FP)
T

TEXT ·Fn12470(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),L;A	L,52a;N$-16,L;A	L,80(E);A	J,I;B	I,56a;A	H,(G)(I*1);F	8(H),I;A(G)(I*1),I;A(I)(G*1),I;A	L,Q;A	I,(G)(Q*1);M	J,J;A$9557515,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:B	32(G),H;B	56a,J;A(J)(H*1),E;A	52a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn12669(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(J),X;A(X)(G*1),X;N$24,X;A(G)(X*1),X;O	X,X;AF	a0;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn12665(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1
A E,r0+16(FP)
T
a0:A	J,X;B	X,64a;A	H,(G)(X*1);F	4(H),X;A(X)(G*1),X;F	8(H),S;A(S)(G*1),G;N	J,G;A$8,L;A	H,I;A	J,Q;A	X,J;A	G,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn12572(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:B	32(G),H;B	64a,G;A(G)(H*1),E;N$28,E
A E,r0+16(FP)
T

TEXT ·Fn1267(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;B	·_consts+144(SB),I;F	104(J),L;A	L,60a;A(G)(I*1),Q;A	Q,56a;A$0,(G)(I*1);A(L)(G*1),I;N$8,I;B(G)(I*1),H;A$28089512,J;B E,(g);A J,8a;B H,16a;P ·gcasmFwdFn13312(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H;B	·_consts+144(SB),G;A	56a,I;A	I,(H)(G*1);A	60a,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:
T
a1:B	32(H),E;A	60a,H;A$0,(E)(H*1)
T

TEXT ·Fn12677(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(J),X;A(X)(G*1),X;N$24,X;A(G)(X*1),X;O	X,X;AF	a0;A	J,X;B	X,64a;A	H,(G)(X*1);F	4(H),X;A(X)(G*1),X;F	8(H),S;A(S)(G*1),G;N	J,X;A$1,L;A	H,I;A	J,Q;A	X,J;A	G,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn12598(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),H;B	64a,G;A(G)(H*1),E;N$28,E
A E,r0+16(FP)
T
a0:B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn12579(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:
A E,r0+16(FP)
T

TEXT ·Fn12681(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(J),I;A(I)(G*1),I;N$24,I;A(G)(I*1),I;O	I,I;AF	a0;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn12665(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1
A E,r0+16(FP)
T
a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	J,I;B	I,40a;A	H,(G)(I*1);F	4(H),I;A(I)(G*1),J;F	8(H),I;A(I)(G*1),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11496(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:B	32(G),H
A	l1+12(FP),G
N$12,G;A(G)(H*1),G
A	l0+8(FP),J
F(J)(G*1),G;F	8(G),G;A	G,G;A$1,(H)(G*1);B	40a,G;A(G)(H*1),E;N$28,E
A E,r0+16(FP)
T

TEXT ·Fn12725(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;N$4,J;A(J)(G*1),J;F	24(J),I;A(I)(G*1),L;N$12,J;A(G)(J*1),J;A(J)(G*1),J;F	8(H),Q;A(Q)(G*1),Q;F(Q)(Q*1),Q;F	6(Q),Q;C	Q,Q;A	H,E;B	Q,H;f	H,J;j$2147483647,L;N$28,E;O$3,J;A$0,J;A$-2147483648,Q;r	Q,J;w	J,L;A	L,(G)(I*1)
A E,r0+16(FP)
T

TEXT ·Fn129(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),G;A	G,52a;A(G)(H*1),G;F	16(J),I;A(I)(H*1),H;Aw	H;f$30,H;j$1,H;n	H,G;s$4,G;F	56(G),J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,48a;B	32(H),G;A	E,I;B$0,(G)(I*1);F	8(E),J;A	J,44a;B	H,E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	48a,G;F	32(G),J;A$0,(H)(J*1);A	52a,J;A(J)(H*1),J;O	J,J;c	a4
A	l0+8(FP),I
F	19(I),L;R(L)(H*1),L;AT$1,L;AH	a0;F	216(I),L;A(L)(H*1),L;O	L,L;W	a1;a0:F	32(I),L;U	a2;a1:B	·_consts(SB),Q;A(Q)(H*1),Q;N	L,Q;A	Q,Q;A(Q)(H*1),L;a2:A	L,L;A(L)(H*1),L;A	J,Q;s$4,J;A	I,I;R(I)(H*1),I;N$40,G;N	L,J;K	I,$1;W	ab;A	Q,I;j$3,Q;O	Q,Q;W	a9;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:A	44a,E
A E,r0+16(FP)
T
a5:AG	I;j$268435455,I;K	I,$3;AH	a7;U	a4;a6:N$64,G;A	I,L;a7:F	8(L),I;B(I)(H*1),I;F	8(G),Q;B	I,(H)(Q*1);A	L,I;B(I)(H*1),I;A	G,Q;B	I,(H)(Q*1);F	24(L),I;A	I,I;B(I)(H*1),I;F	24(G),Q;A	Q,Q;B	I,(H)(Q*1);F	16(L),I;A	I,I;B(I)(H*1),I;F	16(G),Q;A	Q,Q;B	I,(H)(Q*1);F	40(L),I;A	I,I;B(I)(H*1),I;F	40(G),Q;A	Q,Q;B	I,(H)(Q*1);F	32(L),I;A	I,I;B(I)(H*1),I;F	32(G),Q;A	Q,Q;B	I,(H)(Q*1);F	48(L),I;A	I,I;B(I)(H*1),I;F	48(G),Q;A	Q,Q;B	I,(H)(Q*1);F	56(L),I;A	I,I;B(I)(H*1),I;F	56(G),Q;A	Q,Q;B	I,(H)(Q*1);F	64(L),I;K	I,J;W	a6;U	a4;a8:AG	Q;a9:F	8(L),X;B(X)(H*1),X;F	8(G),S;B	X,(H)(S*1);A	L,X;B(X)(H*1),X;A	G,S;B	X,(H)(S*1);N$16,G;N$16,L;K	Q,$1;W	a8;U	a5;aa:N$16,G;A	I,L;ab:F	4(L),I;A	I,I;A(I)(H*1),I;A	L,Q;A(Q)(H*1),Q;F	8(L),X;A	X,X;A(X)(H*1),X;F	8(G),S;A	S,S;A	X,(H)(S*1);F	4(G),S;A	S,S;A	I,(H)(S*1);A	G,I;A	Q,(H)(I*1);O$65280,X;c	ac;A	Q,I;u(H)(I*1);ac:F	12(L),I;A	I,I;A(I)(H*1),I;F	12(G),Q;A	Q,Q;A	I,(H)(Q*1);F	16(L),I;K	I,J;W	aa;U	a4

TEXT ·Fn13052(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(H),I;A(I)(G*1),I;N	J,I;A	I,I;B(G)(I*1),I;F	4(H),L;A(L)(G*1),L;N	J,L;A	L,L;F	12(H),Q;A(Q)(G*1),Q;F(Q)(J*1),X;F(Q)(J*1),J;F	8(J),J;A	J,J;A	X,Q;q(G)(L*1),I;A$4,(G)(J*1);B	I,(G)(Q*1);F	28(H),E
A E,r0+16(FP)
T

TEXT ·Fn13056(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(H),I;A(I)(G*1),I;N	J,I;A	I,I;q	G,I;F	4(H),L;A(L)(G*1),L;N	J,L;A	L,L;v(G)(L*1),X0;F	12(H),L;A(L)(G*1),L;F(L)(J*1),Q;F(L)(J*1),J;F	8(J),J;A	J,J;A	Q,L;F	28(H),E;BE(I),X0;A$5,(G)(J*1);v	X0,(G)(L*1)
A E,r0+16(FP)
T

TEXT ·Fn13059(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(H),I;A(I)(G*1),I;N	J,I;A	I,I;F	4(H),L;A(L)(G*1),L;N	J,L;A	L,L;B(G)(L*1),L;F	12(H),Q;A(Q)(G*1),Q;F(Q)(J*1),X;F(Q)(J*1),J;F	8(J),J;A	J,J;A	X,Q;BH(G)(I*1),L;A$4,(G)(J*1);B	L,(G)(Q*1);F	28(H),E
A E,r0+16(FP)
T

TEXT ·Fn13065(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(H),I;A(I)(G*1),I;N	J,I;A	I,I;q	G,I;F	4(H),L;A(L)(G*1),L;N	J,L;A	L,L;v(G)(L*1),X0;F	12(H),L;A(L)(G*1),L;F(L)(J*1),Q;F(L)(J*1),J;F	8(J),J;A	J,J;A	Q,L;F	28(H),E;SUBSD(I),X0;A$5,(G)(J*1);v	X0,(G)(L*1)
A E,r0+16(FP)
T

TEXT ·Fn13067(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(H),I;A(I)(G*1),I;N	J,I;A	I,I;B(I)(G*1),I;F	4(H),L;A(L)(G*1),L;N	J,L;A	L,L;B(L)(G*1),L;F	12(H),Q;A(Q)(G*1),Q;F(Q)(J*1),X;F(Q)(J*1),J;F	8(J),J;A	J,J;A$4,(G)(J*1);A	X,J;AZ	L,I;B	I,(G)(J*1);F	28(H),E
A E,r0+16(FP)
T

TEXT ·Fn13071(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(H),I;A(I)(G*1),I;N	J,I;A	I,I;q	G,I;F	4(H),L;A(L)(G*1),L;N	J,L;A	L,L;v(G)(L*1),X0;F	12(H),L;A(L)(G*1),L;F(L)(J*1),Q;F(L)(J*1),J;F	8(J),J;A	J,J;A	Q,L;F	28(H),E;Ak(I),X0;A$5,(G)(J*1);v	X0,(G)(L*1)
A E,r0+16(FP)
T

TEXT ·Fn1311(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,48a;F-16(H),G;A	G,80(E);AG	H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn449(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),I
A	l1+12(FP),L
K	E,L;c	a2;O	E,E;c	a1;O	L,L;c	a0;A	E,H;U	a9;a0:M	H,H;U	a4;a1:M	H,H;U	a4;a2:A$1,H;U	a4;a3:M	E,E
A E,r0+16(FP)
T
a4:A	48a,L;F-1(L),Q;R(Q)(I*1),Q;K	Q,$1;W	a5;B	·_consts+152(SB),Q;q	Q,I;C(I),I;B	64(G),Q;l	Q,I;AC	a7;B	56(G),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),I;B	Ty3(SB),J;l	X,J;W	a6;A	H,52a;B(I),H;A	E,J;B	G,E;B	I,G;AD$-24;P	H;AD$24
B	m+0(FP),H
K	40(H),$0;W	a3;B	H,G;A	48a,L;A	52a,H;a5:A	L,80(G);O	H,H;AS	CL;R	CL,E
A E,r0+16(FP)
T
a6:B	X,E;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:u	E;u	L;a9:A	E,Q;R(Q)(I*1),Q;A	L,X;R(X)(I*1),X;K	X,Q;W	aa;O	Q,Q;W	a8;A	H,E;A$1,H;U	a4;aa:A	H,E;M	H,H;U	a4

TEXT ·Fn13136(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(H),I;N(G)(I*1),J;A	J,I;B(G)(I*1),L;AO	1(L),Q;l	L,Q;Ac	a0;N$8,J;A$5,(G)(J*1);B$4890909195324358656,Q;a0:B	Q,(G)(I*1);F	28(H),E
A E,r0+16(FP)
T

TEXT ·Fn1314(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;O	J,J;W	a0;M	I,I;U	a2;a0:A	J,I;A(I)(G*1),I;O	I,I;W	a1;M	I,I;U	a2;a1:A	I,I;A(I)(G*1),I;a2:O	I,I;c	a5;F	40(I),J;A(J)(G*1),J;O	J,J;c	a4;A	J,I;R(I)(G*1),I;O	I,I;c	a3;M	E,E;U	aa;a3:M	E,E;U	a8;a4:M	E,E;U	a7;a5:
B	E,m+0(FP)
A$11,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·Fn1428(SB)
B	m+0(FP),G
K	40(G),$0;W	a6;A$-1,E
A E,r0+16(FP)
T
a6:M	E,E
A E,r0+16(FP)
T
a7:F	8(H),J;A$4,(G)(J*1);A	H,H;B	E,(G)(H*1);M	E,E
A E,r0+16(FP)
T
a8:C	E,E;U	a7;a9:A	I,E;A	J,I;A	Q,J;aa:AI	SIB,L;F	1(J),Q;O	L,L;AF	ac;A	Q,L;q	G,L;AI(L),L;K	L,$-65;AY	ah;A	I,L;j$224,I;F	2(J),Q;K	I,$224;W	ac;A	Q,I;q	G,I;AI(I),I;K	I,$-65;AY	ag;A	L,I;j$240,L;K	L,$240;W	ab;j$248,I;K	I,$240;W	ae;F	3(J),I;q	G,I;AI(I),I;K	I,$-65;AY	ad;F	4(J),Q;U	ac;ab:F	3(J),Q;ac:A	Q,J;R(J)(G*1),J;F	1(E),I;O	J,J;W	a9;U	af;ad:A$-1,E;U	a8;ae:A$-1,E;U	a8;af:O	I,I;A$0,E;Ah	I,E;U	a8;ag:A$-1,E;U	a8;ah:A$-1,E;U	a8

TEXT ·Fn13140(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(H),I;N(G)(I*1),J;A	J,I;B(G)(I*1),L;AO-1(L),Q;l	L,Q;AY	a0;N$8,J;A$5,(G)(J*1);B$-4332462841530417152,Q;a0:B	Q,(G)(I*1);F	28(H),E
A E,r0+16(FP)
T

TEXT ·Fn13142(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(H),I;A(I)(G*1),I;N	J,I;A	I,I;B(G)(I*1),L;F	12(H),Q;A(Q)(G*1),Q;F(Q)(J*1),X;F(Q)(J*1),J;F	8(J),J;A	J,J;A$4,(G)(J*1);A	X,J;B	L,(G)(J*1);INCQ(G)(I*1);F	28(H),E
A E,r0+16(FP)
T

TEXT ·Fn13144(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(H),I;A(I)(G*1),I;N	J,I;A	I,I;B(G)(I*1),L;F	12(H),Q;A(Q)(G*1),Q;F(Q)(J*1),X;F(Q)(J*1),J;F	8(J),J;A	J,J;A$4,(G)(J*1);A	X,J;B	L,(G)(J*1);DECQ(G)(I*1);F	28(H),E
A E,r0+16(FP)
T

TEXT ·Fn13173(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;B	32(E),Q;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:F-32(X),I;A	I,80(E);K	H,$2;c	a1;B	E,I;U	a3;a1:F	36(J),I;A(I)(Q*1),I;O	I,I;W	a2;B	E,I;U	a3;a2:A	L,X;N$4,L;B	64(E),S;C	I,I;A(X)(Q*1),J;A(L)(Q*1),H;l	S,I;AC	a6;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty8(SB),I;l	Q,I;W	a5
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a4;a3:N$32,80(I)
T
a4:
T
a5:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn13179(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+1032(SB),G;A(H)(G*1),G;K	G,$5;AY	a1;B	·_consts+1040(SB),G;R(H)(G*1),G;O	G,G;W	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;A$28095636,J
A	l0+8(FP),H
A	E,L
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9138(SB)
B	m+0(FP),E
A$8948397,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;A$28095636,J;A$8948397,H;A	E,L
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9138(SB)
B	m+0(FP),E
A$28095636,J;A$28093064,H;A$4,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9138(SB)
B	m+0(FP),H
B	32(H),H;a0:q	·_consts+1032(SB),H;A(H),G;F	1(G),J;A	J,(H);U	a2;a1:A$-1,G;a2:A	G,E
A E,r0+16(FP)
T

TEXT ·Fn13181(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	72(J),L;A(L)(I*1),L;O	L,L;c	a2;A	H,Q;B	64(E),X;C	L,L;A(Q)(I*1),J;l	X,L;AC	a5;B	56(E),I;y$4,L;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty5(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
A	H,l1+12(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G
A	l1+12(FP),J
N$4,J;N	E,(G)(J*1);U	a3;a1:
T
a2:B	E,H;a3:N$32,80(H)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn13200(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;N$28,J;A(G)(J*1),J;O	J,J;W	a1;B	·_consts+1048(SB),E;A(G)(E*1),E;O	E,E;W	a0;F	8(H),E;A$1,(G)(E*1)
T
a0:A	E,J;u(G)(J*1);F	8(H),J;A$776,(G)(J*1);A	H,H;A	E,(G)(H*1)
T
a1:
B	E,m+0(FP)
B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a2
T
a2:
T

TEXT ·Fn13414(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;q	·_consts+1056(SB),G;A(G),G;A	H,L;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13251(SB);C 24a,E;O	E,E;c	a0
B	m+0(FP),H
B	32(H),H;A	E,G;A(G)(H*1),G;N$20,G;A	G,G;A(G)(H*1),G;B	·_consts+1064(SB),J;A(J)(H*1),H;O	G,G;r	G,H;U	a1;a0:M	H,H;a1:F	20(H),G;O	H,H;A$0,E;r	G,E
A E,r0+16(FP)
T

TEXT ·Fn13438(SB),$96-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	96(J),V;R(G)(V*1),Z;O	Z,Z;c	a0
A	J,l0+8(FP)
A	V,84a;N$88,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;A	84a,V;A$0,(G)(V*1)
A	l0+8(FP),J
a0:F	80(J),V;A(V)(G*1),V;N$284,V;A(V)(G*1),V;N$16,V;A(V)(G*1),V;F	48(J),Z;A(Z)(G*1),H;F	16(H),Z;A(Z)(G*1),L;A	V,J;M	I,I;A	I,Q;A	I,X;A	I,S;A	I,Y;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;P ·gcasmFwdFn12023(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a1:
T

TEXT ·Fn13439(SB),$96-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	96(J),V;R(G)(V*1),Z;O	Z,Z;c	a0
A	J,l0+8(FP)
A	V,84a;N$88,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;A	84a,V;A$0,(G)(V*1)
A	l0+8(FP),J
a0:F	80(J),V;A(V)(G*1),V;N$284,V;A(V)(G*1),V;N$20,V;A(V)(G*1),V;F	48(J),Z;A(Z)(G*1),H;F	16(H),Z;A(Z)(G*1),L;A	V,J;M	I,I;A	I,Q;A	I,X;A	I,S;A	I,Y;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;P ·gcasmFwdFn12023(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a1:
T

TEXT ·Fn13524(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	80(E),I;F-16(I),Q;A	Q,80(E);B	·_consts+1072(SB),Q;A(Q)(G*1),Q;O	Q,Q;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,48a;U	a2;a0:A	I,80(E)
T
a1:
A	l0+8(FP),J
A	I,Q;A	48a,I;a2:A	Q,52a;N$-4,I;A	J,(G)(I*1);F	8(Q),G;A$2,H;A	J,L;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·Fn13173(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),G;A	52a,I;A	I,I;A(I)(G*1),I;O	I,I;W	a1;A	48a,I;U	a0;a3:
T

TEXT ·Fn13550(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+1080(SB),G;A(G)(H*1),G;O	G,G;W	a0;B	·_consts+1088(SB),G;A(G)(H*1),G;O	G,G;W	ac;U	aa;a0:F	20(J),I;A(H)(I*1),I;K	I,G;c	a4;F	5(J),I;R(I)(H*1),I;AT$3,I;AH	a3;N$32,J;A(J)(H*1),J;N$20,J;A(H)(J*1),J;O	G,G;c	a2;K	G,J;c	a1;A	J,E;U	a6;a1:A$1,E;U	a5;a2:M	E,E;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:A$1,E
A E,r0+16(FP)
T
a5:
A E,r0+16(FP)
T
a6:N$8,J;A(J)(H*1),J;O	J,J;c	a7;K	G,J;W	a6;O	J,J;a7:c	a8;A$1,E;U	a5;a8:N$8,G;A(G)(H*1),G;K	G,E;c	a9;O	G,G;W	a8;a9:O	G,G;AS	CL;R	CL,E;U	a5;aa:M	E,E;ab:A	E,G;U	a0;ac:F	12(G),I;A(I)(H*1),I;O	I,I;c	ad;F	12(I),L;A	I,I;R(I)(H*1),I;A(L)(H*1),L;K	I,$1;W	af;O	L,L;W	ae;ad:N$32,G;A(G)(H*1),G;O	G,G;W	ac;U	aa;ae:A	L,E;U	ab;af:A	L,E;U	ab

TEXT ·Fn13590(SB),$88-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;F	16(J),Q;A(Q)(G*1),Q;B	·_consts+960(SB),X;A(X)(G*1),X;N$100,X;A(X)(G*1),X;F	64(Q),S;A(S)(G*1),S;F	60(Q),Y;A(Y)(G*1),Y;F	8(X),V;B(G)(V*1),V;w	V,Y;F(S)(Y*4),Y;A	Y,Y;A(Y)(G*1),Y;K	Y,$-1;c	a0;F(S)(Y*1),Z;F	24(Z),Z;A	Z,Z;A(Z)(G*1),Z;N	S,Y;K	Z,X;c	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
A	Q,56a;A	X,68a;A	S,60a;B	V,72a;U	a4;a0:M	E,E;a1:O	E,E;W	a2;A$-1,E
A E,r0+32(FP)
T
a2:A	E,X;A(G)(X*1),X;A	H,H;A	Q,(G)(H*1);A	L,H;A	X,(G)(H*1);A	I,H;A	J,(G)(H*1);M	E,E
A E,r0+32(FP)
T
a3:A	Y,E;U	a1;a4:F	16(Y),d;B(G)(d*1),d;l	d,V;W	a6;O	Z,Z;c	a6;F	16(Z),d;A(d)(G*1),d;F	16(X),J;A(G)(J*1),J;K	J,d;c	a5
A	l0+8(FP),J
U	a6;a5:A	Y,64a;F	20(Z),J;F	20(X),H;A	d,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),I;O	E,E;c	a8;B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
A	56a,Q;A	68a,X;A	60a,S;A	64a,Y;B	72a,V;B	I,G
A	l3+20(FP),I
a6:N$12,Y;A(Y)(G*1),Y;K	Y,$-1;c	a7;F(Y)(S*1),Z;F	24(Z),Z;A	Z,Z;A(G)(Z*1),Z;N	S,Y;K	Z,X;W	a4;U	a3;a7:M	E,E;U	a1;a8:
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
A	56a,Q;B	I,G;A	64a,Y
A	l3+20(FP),I
U	a3

TEXT ·Fn13801(SB),$104-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;q	·_consts+1040(SB),G;R(G),G;O	G,G;W	ag
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;B	·_consts+1096(SB),I;A(G)(I*1),L;F(E)(L*1),Q;j$536870911,Q;A	Q,(G)(I*1);B	·_consts+1104(SB),I;A	E,X;f$29,E;A	L,J;j$63,J;K	L,Q;BA	DIB;R	DIB,L;N(G)(I*1),L;N	E,L;A	L,(G)(I*1);O	J,J;c	a1;F-64(J),L;AQ	L;F	28095660(J),G;K	X,L;AH	a0;O	X,X;c	a5;B	H,E;A	G,J
A	l0+8(FP),H
A	X,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),H
U	a5;a0:A	X,84a;A	J,68a;B	H,E;A	G,J
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),E
A$28095636,J;A$28095660,H;A$64,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9135(SB);C 24a,E
A	l0+8(FP),J
A	68a,G;n	G,J;N$64,J;A	84a,I;F(I)(G*1),E;F-64(E),E;U	a2;a1:A	X,E
A	l0+8(FP),J
a2:K	E,$64;AJ	a3;A	E,80a;A	E,L;j$-64,L
B	m+0(FP),E
A	J,H;A$28095636,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9135(SB);C 24a,E;A	80a,G;j$63,G;A	E,J;A	G,E;a3:O	E,E;W	a4
B	m+0(FP),H
U	a5;a4:A	J,H;A	E,L
B	m+0(FP),E
A$28095660,J;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),H
a5:B	H,E
A	l1+12(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;B	·_consts+1096(SB),I;A(G)(I*1),L;F(E)(L*1),Q;j$536870911,Q;A	Q,(G)(I*1);B	·_consts+1104(SB),I;A	E,X;f$29,E;A	L,J;j$63,J;K	L,Q;BA	DIB;R	DIB,L;N(G)(I*1),L;N	E,L;A	L,(G)(I*1);O	J,J;c	a7;F-64(J),L;AQ	L;F	28095660(J),I;K	X,L;AH	a6;O	X,X;c	ab;B	G,88a;B	H,E;A	I,J
A	l1+12(FP),H
A	X,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),H
B	88a,G;U	ab;a6:A	X,84a;A	J,64a;B	H,E;A	I,J
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),E
A$28095636,J;A$28095660,H;A$64,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9135(SB);C 24a,E
A	l1+12(FP),H
A	64a,G;n	G,H
B	m+0(FP),E
B	32(E),I;N$64,H;A	84a,Q;F(Q)(G*1),G;F-64(G),G;U	a8;a7:B	H,E
A	l1+12(FP),H
B	G,I;A	X,G;a8:K	G,$64;AJ	a9;A	G,76a;A	G,L;j$-64,L;A$28095636,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9135(SB);C 24a,E
B	m+0(FP),G
B	32(G),I;A	76a,Q;j$63,Q;A	Q,G;A	E,H
B	m+0(FP),E
a9:O	G,G;W	aa;B	E,H;B	I,G;U	ab;aa:B	I,88a;A$28095660,J;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),H
B	88a,G;ab:
A	l3+20(FP),L
O	L,L;c	ag;B	·_consts+1096(SB),I;A(G)(I*1),J;F(L)(J*1),Q;j$536870911,Q;A	Q,(G)(I*1);B	·_consts+1104(SB),I;A	L,X;f$29,X;A	J,S;j$63,S;K	J,Q;BA	R8B;R	R8B,Q;N(G)(I*1),Q;N	X,Q;A	Q,(G)(I*1);O	S,S;c	ad;F-64(S),G;AQ	G;F	28095660(S),J;K	L,G;AH	ac;B	H,E
A	l2+16(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);U	ag;ac:A	S,60a;B	H,E
A	l2+16(FP),H
A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),E
A$28095636,J;A$28095660,H;A$64,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9135(SB);C 24a,E
A	l2+16(FP),L
A	60a,G;n	G,L;N$64,L
A	l3+20(FP),I
F(I)(G*1),I;F-64(I),I;U	ae;ad:A	L,I
A	l2+16(FP),L
ae:K	I,$64;AJ	af;A	I,72a;j$-64,I
B	m+0(FP),E
A$28095636,J;A	L,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9135(SB);C 24a,E;A	72a,I;j$63,I;A	E,L;af:O	I,I;c	ag
B	m+0(FP),E
A$28095660,J;A	L,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);ag:
T

TEXT ·Fn13835(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+1112(SB),G;A(H)(G*1),G;F	24(G),I;A(I)(H*1),J;N$16,G;A(G)(H*1),H;Aw	H;f$30,H;j$1,H;n	H,J;s$4,J;N$56,J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;B	32(H),G;A	E,I;B$0,(G)(I*1);F	8(E),J;A	J,44a;B	·_consts+1112(SB),I;A(G)(I*1),G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:A	44a,E
A E,r0+16(FP)
T

TEXT ·Fn13867(SB),$96-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;A	G,68a;F-16(G),X;B	32(E),S;A	X,80(E);O	H,H;W	a8
A	J,l0+8(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
A	Q,l4+24(FP)
R	Popcnt(SB),X;O	X,X;c	a0;M	X,X;POPCNTL	J,X;U	a1;a0:B	S,80a;A	J,E;A E,(g);P ·gcasmBitsOnesCount32(SB);B 8a,E;A	68a,G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
B	80a,S;B	E,X
B	m+0(FP),E
a1:F-4(G),Y;F-12(G),V;K	X,$1;W	a3;A	J,X;BTSQ$32,X;BSFQ	X,X;K	X,$14;AN	a3;C	X,H;A$1,X;s	H,X;O$30671,X;c	a3;B	·_consts+1120(SB),X;R(S)(X*1),X;O	X,X;c	a2;B	·_consts+1128(SB),X;A(X)(S*1),X;A	Y,Z;A	X,(S)(Z*1);B	·_consts+1136(SB),X;A(X)(S*1),X;U	a5;a2:A	Y,76a;A	V,72a;B E,(g);P ·gcasmFwdFn12007(SB);C 8a,E;O	E,E;W	a4
B	m+0(FP),E
B	32(E),S;A	68a,G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
A	76a,Y;A	72a,V;a3:A	V,X;A$0,(S)(X*1);A	Y,X;A$0,(S)(X*1);U	a6;a4:
B	m+0(FP),E
B E,(g);P ·gcasmFwdFn12015(SB);C 8a,E;A	76a,H;A	H,H
B	m+0(FP),G
q	32(G),H;A	E,(H);B	G,E;B E,(g);P ·gcasmFwdFn12016(SB);C 8a,E
B	m+0(FP),H
B	32(H),S;A	68a,G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
A	76a,Y;A	72a,V;A	E,X;B	H,E;a5:A	V,V;A	X,(S)(V*1);A	Y,X;A(S)(X*1),X;O	X,X;W	a7;a6:B	·_consts+960(SB),X;A(X)(S*1),X;N$44,X;A(X)(S*1),X;A	Y,Y;A	X,(S)(Y*1);a7:F-4(G),X;A(X)(S*1),H;a8:N$-8,G;A	Q,(S)(G*1);B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn13869(SB)
B	m+0(FP),G
K	40(G),$0;c	a9
T
a9:A	68a,E;A	E,80(G)
T

TEXT ·Fn13870(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),G;A	G,68a;F-16(G),X;B	32(E),S;A	X,80(E);R	Popcnt(SB),X;O	X,X;c	a0;M	X,X;POPCNTL	J,X;U	a1;a0:B	S,80a;A	J,E;A E,(g);P ·gcasmBitsOnesCount32(SB);B 8a,E
A	l1+12(FP),H
A	68a,G
A	l0+8(FP),J
A	l2+16(FP),L
B	80a,S;B	E,X
B	m+0(FP),E
a1:F-4(G),Y;F-8(G),V;K	X,$1;W	a4;A	J,X;BTSQ$32,X;BSFQ	X,X;K	X,$14;AN	a4;C	X,X;A	H,I;B	X,H;A$1,Z;s	H,Z;O$30671,Z;W	a2;A	I,H;U	a4;a2:B	·_consts+1120(SB),X;R(S)(X*1),X;O	X,X;c	a3;B	·_consts+1128(SB),X;A(X)(S*1),X;A	Y,Z;A	X,(S)(Z*1);B	·_consts+1136(SB),X;A(X)(S*1),X;U	a6;a3:A	Y,76a;A	V,72a;B E,(g);P ·gcasmFwdFn12007(SB);C 8a,E;O	E,E;W	a5
B	m+0(FP),E
B	32(E),S
A	l1+12(FP),H
A	68a,G
A	l0+8(FP),J
A	l2+16(FP),L
A	76a,Y;A	72a,V;a4:A	V,X;A$0,(S)(X*1);A	Y,X;A$0,(S)(X*1);U	a7;a5:
B	m+0(FP),E
B E,(g);P ·gcasmFwdFn12015(SB);C 8a,E;A	76a,H;A	H,H
B	m+0(FP),G
q	32(G),H;A	E,(H);B	G,E;B E,(g);P ·gcasmFwdFn12016(SB);C 8a,E
B	m+0(FP),H
B	32(H),S;A	68a,G
A	l0+8(FP),J
A	l1+12(FP),I
A	l2+16(FP),L
A	76a,Y;A	72a,V;A	E,X;B	H,E;a6:A	V,V;A	X,(S)(V*1);A	Y,X;A(S)(X*1),X;O	X,X;W	a8;A	I,H;a7:B	·_consts+960(SB),X;A(X)(S*1),X;N$44,X;A(X)(S*1),X;A	Y,Y;A	X,(S)(Y*1);U	a9;a8:A	I,H;a9:F-12(G),X;A	L,(S)(X*1);F-4(G),X;A(X)(S*1),X;N$-8,G;A(G)(S*1),G;A	H,I;A	L,Q;A	X,H;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn13869(SB)
B	m+0(FP),G
K	40(G),$0;c	aa
T
aa:A	68a,E;A	E,80(G)
T

TEXT ·Fn13871(SB),$96-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	80(E),G;F-16(G),X;B	32(E),S;A	X,80(E);O	J,J;W	a8
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
A	G,68a;R	Popcnt(SB),X;O	X,X;c	a0;A$1,J;U	a1;a0:B	S,80a;A$64,E;A E,(g);P ·gcasmBitsOnesCount32(SB);B 8a,E
A	l1+12(FP),H
A	68a,G
A	l3+20(FP),I
A	l2+16(FP),L
B	80a,S;B	E,J
B	m+0(FP),E
a1:F-4(G),X;F-12(G),Y;K	J,$1;W	a3;B	·_consts+1120(SB),V;R(S)(V*1),V;O	V,V;c	a2;B	·_consts+1128(SB),V;A(V)(S*1),V;A	X,Z;A	V,(S)(Z*1);B	·_consts+1136(SB),V;A(V)(S*1),V;U	a5;a2:A	X,76a;A	Y,72a;B E,(g);P ·gcasmFwdFn12007(SB);C 8a,E;O	E,E;W	a4
B	m+0(FP),E
B	32(E),S
A	l1+12(FP),H
A	68a,G
A	l3+20(FP),I
A	l2+16(FP),L
A	76a,X;A	72a,Y;a3:A	Y,Y;A$0,(S)(Y*1);A	X,Y;A$0,(S)(Y*1);U	a6;a4:
B	m+0(FP),E
B E,(g);P ·gcasmFwdFn12015(SB);C 8a,E;A	76a,H;A	H,H
B	m+0(FP),G
q	32(G),H;A	E,(H);B	G,E;B E,(g);P ·gcasmFwdFn12016(SB);C 8a,E
B	m+0(FP),H
B	32(H),S
A	l1+12(FP),H
A	68a,G
A	l3+20(FP),I
A	l2+16(FP),L
A	76a,X;A	72a,Y;A	E,V
B	m+0(FP),E
a5:A	Y,Y;A	V,(S)(Y*1);A	X,Y;A(S)(Y*1),Y;O	Y,Y;W	a7;a6:B	·_consts+960(SB),Y;A(Y)(S*1),Y;N$44,Y;A(Y)(S*1),Y;A	X,X;A	Y,(S)(X*1);a7:F-4(G),X;A(X)(S*1),J;a8:N$-8,G;A	I,(S)(G*1);A	I,Q;A	L,I;A	H,L;A	J,H;A$64,J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn13869(SB)
B	m+0(FP),G
K	40(G),$0;W	a9;P Hp18(SB);U	aa;a9:
T
aa:U	aa

TEXT ·Fn13893(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
B	32(E),G;O	H,H;c	a3
B	E,m+0(FP)
A	J,I;A(G)(I*1),G;A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13420(SB);B 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;Al	E,E;AF	a2;B	G,E;A$2,J;A$8679763,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·Fn13870(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+32(FP)
T
a1:A$-1,E
A E,r0+32(FP)
T
a2:B	32(G),H;q	·_consts+1144(SB),H;A	E,(H);M	E,E
A E,r0+32(FP)
T
a3:B	·_consts+1144(SB),H;A$524288,(G)(H*1);M	E,E
A E,r0+32(FP)
T

TEXT ·Fn13968(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),X;B	·_consts+1152(SB),S;N	J,S;A(S)(X*1),S;O	S,S;c	a0
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
U	a1;a0:
T
a1:F	16(S),Y;A(Y)(X*1),Y;O	Y,Y;c	a2;F	8(S),V;F	4(S),Z;F	12(S),d;B	64(E),G;C	H,J;A(V)(X*1),V;A(Z)(X*1),Z;A(d)(X*1),I;l	G,J;AC	a5;B	56(E),X;y$4,J;B(X)(J*1),d;B	8(X)(J*1),G;B	Ty9(SB),J;l	d,J;W	a4;A	S,36a;B(G),X;A	V,J;A	Z,H;A	L,Q;A	Y,L;P	X
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),X
A	l1+12(FP),H
A	l2+16(FP),L
A	36a,S;a2:N$24,S;A(S)(X*1),S;O	S,S;W	a1;U	a0;a3:
T
a4:B	d,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);AA	E,E

TEXT ·Fn14014(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;AF	a0;M	H,H;U	a3;a0:B	32(E),H;B	·_consts+1160(SB),G;A(H)(G*1),G;K	G,J;AY	a1;M	H,H;U	a3;a1:B	·_consts+1168(SB),G;F(J)(J*2),J;s$2,J;N(H)(G*1),J;A	J,G;R(G)(H*1),G;K	G,$1;c	a2;M	H,H;U	a3;a2:F	2(J),G;R(G)(H*1),H;O	H,H;A$1,H;A$2,G;r	G,H;a3:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn14091(SB),$104-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),S;A	S,92a;F-16(S),G;A	G,80(E);N$-4,S;A	J,H;M	L,L;A$28120268,I;A$28120304,Q;A$4096,X;A$1,J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;P ·gcasmFwdFn14089(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:B	32(G),H;B	·_consts+1176(SB),J;A	E,(H)(J*1);A	92a,J;F-4(J),I;A(H)(I*1),E;A	J,80(G)
A E,r0+16(FP)
T

TEXT ·Fn14092(SB),$104-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),S;A	S,92a;F-16(S),G;A	G,80(E);N$-4,S;M	H,H;A	J,L;A$28120268,I;A$28120304,Q;A$4096,X;A$2,J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;P ·gcasmFwdFn14089(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:B	32(G),H;B	·_consts+1176(SB),J;A	E,(H)(J*1);A	92a,J;F-4(J),I;A(H)(I*1),E;A	J,80(G)
A E,r0+16(FP)
T

TEXT ·Fn141(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),G;A	G,52a;A(G)(H*1),G;F	16(J),I;A(I)(H*1),H;Aw	H;f$30,H;j$1,H;n	H,G;s$4,G;F	64(G),J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,48a;B	32(H),G;F	8(E),I;B$0,(G)(I*1);A	E,I;B$0,(G)(I*1);F	16(E),J;A	J,44a;B	H,E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	48a,G;F	40(G),J;A$0,(H)(J*1);A	52a,J;A(J)(H*1),J;O	J,J;c	a4
A	l0+8(FP),I
F	19(I),L;R(L)(H*1),L;AT$1,L;AH	a0;F	216(I),L;A(L)(H*1),L;O	L,L;W	a1;a0:F	32(I),L;U	a2;a1:B	·_consts(SB),Q;A(Q)(H*1),Q;N	L,Q;A	Q,Q;A(Q)(H*1),L;a2:A	L,L;A(L)(H*1),L;A	J,Q;s$4,J;A	I,I;R(I)(H*1),I;N$48,G;N	L,J;K	I,$1;W	ab;A	Q,I;j$3,Q;O	Q,Q;W	a9;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:A	44a,E
A E,r0+16(FP)
T
a5:AG	I;j$268435455,I;K	I,$3;AH	a7;U	a4;a6:N$64,G;A	I,L;a7:F	8(L),I;B(I)(H*1),I;F	8(G),Q;B	I,(H)(Q*1);A	L,I;B(I)(H*1),I;A	G,Q;B	I,(H)(Q*1);F	24(L),I;A	I,I;B(I)(H*1),I;F	24(G),Q;A	Q,Q;B	I,(H)(Q*1);F	16(L),I;A	I,I;B(I)(H*1),I;F	16(G),Q;A	Q,Q;B	I,(H)(Q*1);F	40(L),I;A	I,I;B(I)(H*1),I;F	40(G),Q;A	Q,Q;B	I,(H)(Q*1);F	32(L),I;A	I,I;B(I)(H*1),I;F	32(G),Q;A	Q,Q;B	I,(H)(Q*1);F	48(L),I;A	I,I;B(I)(H*1),I;F	48(G),Q;A	Q,Q;B	I,(H)(Q*1);F	56(L),I;A	I,I;B(I)(H*1),I;F	56(G),Q;A	Q,Q;B	I,(H)(Q*1);F	64(L),I;K	I,J;W	a6;U	a4;a8:AG	Q;a9:F	8(L),X;B(X)(H*1),X;F	8(G),S;B	X,(H)(S*1);A	L,X;B(X)(H*1),X;A	G,S;B	X,(H)(S*1);N$16,G;N$16,L;K	Q,$1;W	a8;U	a5;aa:N$16,G;A	I,L;ab:F	4(L),I;A	I,I;A(I)(H*1),I;A	L,Q;A(Q)(H*1),Q;F	8(L),X;A	X,X;A(X)(H*1),X;F	8(G),S;A	S,S;A	X,(H)(S*1);F	4(G),S;A	S,S;A	I,(H)(S*1);A	G,I;A	Q,(H)(I*1);O$65280,X;c	ac;A	Q,I;u(H)(I*1);ac:F	12(L),I;A	I,I;A(I)(H*1),I;F	12(G),Q;A	Q,Q;A	I,(H)(Q*1);F	16(L),I;K	I,J;W	aa;U	a4

TEXT ·Fn1410(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F	28(J),H;q	32(E),H;K(H),$0;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;W	a6
T
a0:
A	J,l0+8(FP)
M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn15381(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a6;O	E,E;c	a5;B	32(H),G
A	l0+8(FP),I
N$16,I;A(I)(G*1),L;F-16(L),J;K	L,$16;W	a1;M	G,G;U	a3;a1:A	J,I;A(I)(G*1),I;O	I,I;W	a2;M	G,G;U	a3;a2:A	I,I;A(I)(G*1),G;a3:O	G,G;c	a4;A	E,48a;A	J,52a;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn448(SB)
B	m+0(FP),E
K	40(E),$0;W	a6;A	48a,E
B	m+0(FP),H
A	52a,J;a4:A	J,L;A	E,G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn443(SB)
B	m+0(FP),G
K	40(G),$0;W	a6
T
a5:B	H,E;A$11,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·Fn1428(SB)
B	m+0(FP),G
K	40(G),$0;c	a7;a6:
T
a7:
T

TEXT ·Fn14125(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F-1025(H),G;B	32(E),I;K	G,$-1025;AN	a0;B	·_consts+1176(SB),H;A$28,(I)(H*1);A$-1,E
A E,r0+16(FP)
T
a0:AG	H;A	H,G;f$3,G;N	J,G;A	G,G;R(I)(G*1),J;C	J,J;j$7,H;A$1,L;s	H,L;C	L,L;Aj	L,J;AB	BL,(I)(G*1);M	E,E
A E,r0+16(FP)
T

TEXT ·Fn14260(SB),$40-8
D
B m+0(FP),E
B	32(E),H;B	·_consts+1184(SB),G;A$0,(H)(G*1);B	·_consts+1192(SB),G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;B	·_consts+1192(SB),G;A$0,(H)(G*1);B	·_consts+1200(SB),G;R(H)(G*1),I;K	I,$1;W	a0;AB$0,(H)(G*1);B E,(g);P ·gcasmFwdFn14259(SB)
B	m+0(FP),H
K	40(H),$0;W	a1;a0:
T
a1:
T

TEXT ·Fn1428(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F-1(J),G;B	32(E),I;K	G,$15;AN	a0;B	·_consts+160(SB),G;F(G)(J*4),G;F-4(G),G;A	G,G;A(G)(I*1),G;U	a1;a0:A$8650395,G;a1:
B	E,m+0(FP)
O	H,H;c	a2;B	·_consts+168(SB),Q;A(Q)(I*1),I;A	J,L;A	I,J;A	G,H;B E,(g);A J,8a;A H,12a;B L,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a3
T
a2:A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn420(SB)
B	m+0(FP),H
K	40(H),$0;c	a4;a3:
T
a4:
T

TEXT ·Fn14312(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;R(G)(H*1),I;O	I,I;W	a0;A	J,I;A(H)(I*1),L;N$4,J;A(H)(J*1),J;K	J,L;c	a0;A	L,G;F	1(L),J;R(G)(H*1),G;A	J,(H)(I*1);U	a1;a0:AB$1,(H)(G*1);M	G,G;a1:A	G,E
A E,r0+16(FP)
T

TEXT ·Fn14313(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;R(H)(G*1),I;O	I,I;W	a0;F	4(J),I;A(I)(H*1),I;A	J,J;A(J)(H*1),L;n	L,I;K	I,$3;AC	a0;A	L,G;A(G)(H*1),E;F	4(L),G;A	G,(H)(J*1)
A E,r0+16(FP)
T
a0:AB$1,(H)(G*1);M	E,E
A E,r0+16(FP)
T

TEXT ·Fn14314(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;R(H)(G*1),I;O	I,I;W	a0;F	4(J),I;A(I)(H*1),I;A	J,J;A(J)(H*1),L;n	L,I;K	I,$7;AC	a0;A	L,G;B(H)(G*1),E;F	8(L),G;A	G,(H)(J*1)
B E,r0+16(FP)
T
a0:AB$1,(H)(G*1);M	E,E
B E,r0+16(FP)
T

TEXT ·Fn14325(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	·_consts+1208(SB),I;A(I)(G*1),I;O	I,I;c	a2;N$8,J;F	8(I),L;R(L)(G*1),L;A(J)(G*1),J;AT$2,L;AJ	a0;F	16(I),L;A(G)(L*1),L;N$12,I;A(I)(G*1),I;w	J,I;F(L)(I*4),I;A	I,I;A(I)(G*1),I;K	I,$-1;W	a8;M	J,J;U	a7;a0:F	20(I),L;A(G)(L*1),L;l	L,J;AC	a1;N$16,I;s$4,J;N(G)(I*1),J;F	8(J),I;R(I)(G*1),I;O	I,I;W	a7;a1:M	E,E;U	a4;a2:M	E,E;a3:
A E,r0+16(FP)
T
a4:O	E,E;AS	BL;R	BL,J;O	H,H;W	a5;A	J,E;U	a3;a5:O	E,E;W	a6;A	J,E;U	a3;a6:A	E,J;B(G)(J*1),J;A	H,H;B	J,(G)(H*1);A$1,E;U	a3;a7:A	J,E;U	a4;a8:F(I)(L*1),Q;F	16(Q),Q;A	Q,Q;B(G)(Q*1),Q;F(I)(L*1),X;l	Q,J;W	a9;F(I)(L*1),Q;F	24(Q),Q;A	Q,Q;A(G)(Q*1),Q;O	Q,Q;c	aa;a9:F(I)(L*1),I;F	12(I),I;A	I,I;A(I)(G*1),I;K	I,$-1;W	a8;M	J,J;U	a7;aa:A	X,E;U	a4

TEXT ·Fn14335(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,I;B	·_consts+1216(SB),L;A(L)(G*1),J;A(I)(G*1),I;A	I,60a;O	J,J;c	a0;F	8(I),L;R(G)(L*1),L;K	L,$8;W	a0;A	I,I;A(I)(G*1),I;N$8,I;A(G)(I*1),H;B E,(g);A J,8a;B H,16a;P ·gcasmFwdFn13312(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;W	a1;A	60a,I;a0:A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	60a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn14427(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:F-32(Q),I;A	I,80(E);O	H,H;c	a2
B	E,m+0(FP)
q	·_consts+1224(SB),L;A(L),I;O	I,I;c	a1;B	64(E),L;C	I,I;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),J;l	Q,J;W	a4;B(G),I;A	H,J;AD$-16;P	I;AD$16
B	m+0(FP),H
K	40(H),$0;c	a3
T
a1:A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
U	a3;a2:B	E,H;a3:N$32,80(H)
T
a4:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:U	a6

TEXT ·Fn14461(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	12(J),G;A(H)(G*1),I;O	I,I;c	a2;A(H)(G*1),I;O	I,I;c	a0;F-1(I),L;A	L,(H)(G*1);F	8(J),G;A(G)(H*1),G;F(I)(G*1),G;F-1(G),G;A	G,G;R(H)(G*1),H;U	a1;a0:A$-1,H;a1:A	H,E
A E,r0+16(FP)
T
a2:
B	E,m+0(FP)
A	J,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn37930(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a3;M	E,E
A E,r0+16(FP)
T
a3:
A E,r0+16(FP)
T

TEXT ·Fn14531(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;A	H,G;A	J,(E)(G*1);F	12(J),G;A(E)(G*1),I;O	I,I;W	a0;N$16,J;A	H,(E)(J*1);U	a1;a0:F	4(I),J;A	H,(E)(J*1);a1:F	4(H),J;A$0,(E)(J*1);F	8(H),J;A	I,(E)(J*1);A	H,(E)(G*1)
T

TEXT ·Fn14547(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	68(J),I;A(I)(G*1),Q;N$28,Q;A(Q)(G*1),G;O	G,G;c	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	I,44a;A	L,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14735(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;c	a1;B	32(G),I;F	44(E),L;A(L)(I*1),L;K	L,$6;W	a2;F	28(E),L;A(L)(I*1),L
A	l1+12(FP),Q
N$28,Q;A(Q)(I*1),Q;K	Q,L;W	a2
A	l0+8(FP),J
A	E,H;B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14716(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:
T
a2:A	44a,E;A(E)(I*1),E;N$12,E;A$1,(I)(E*1)
T

TEXT ·Fn14655(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;O	L,L;c	a0;F	24(L),Q;A(Q)(G*1),Q;O	Q,Q;W	a1;F	4(L),Q;A(G)(Q*1),Q;O	Q,Q;c	a0;A	Q,Q;A(Q)(G*1),Q;K	Q,$163;c	a1;a0:F	76(J),Q;A(Q)(G*1),G;O	G,G;W	a1
B	E,m+0(FP)
A$598,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn14611(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;a1:
T
a2:
T

TEXT ·Fn14723(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;F	124(J),L;A(I)(L*1),L;A	L,Q;A(I)(Q*1),Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a2;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty4(SB),I;l	X,I;W	a1
B	E,m+0(FP)
A	J,l0+8(FP)
B(G),I;A	L,J;A$68,H;AD$-24;P	I;AD$24
B	m+0(FP),I
K	40(I),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	E,52a;B	32(I),G;B	G,56a;A	E,J;M	H,H;A$68,L;B	I,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	52a,E;F	44(E),G;B	56a,I;A$4,(I)(G*1)
A	l0+8(FP),G
A	G,Q;B(Q)(I*1),Q;F	48(E),X;B	Q,(I)(X*1);N$48,G;B(G)(I*1),G;F	36(E),Q;B	G,(I)(Q*1)
A E,r0+16(FP)
T
a1:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a2:P	Tbnd(SB);AA	E,E

TEXT ·Fn14727(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),H;F	12(J),G;A(G)(H*1),G;O	G,G;W	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:F	28(G),J;A(J)(H*1),J;O	J,J;c	a2;A	J,J;A(H)(J*1),J;K	J,$48;c	a3;a2:N$8,G;A(G)(H*1),G;O	G,G;W	a1;U	a0;a3:A	G,E
A E,r0+16(FP)
T

TEXT ·Fn14738(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),I;F	68(J),L;A(L)(I*1),L;F	124(L),Q;A(Q)(I*1),J;A	J,Q;A(I)(Q*1),Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a2;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty4(SB),I;l	X,I;W	a1
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,48a;B(G),I;A$68,H;AD$-24;P	I;AD$24
B	m+0(FP),I
K	40(I),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	E,52a;B	32(I),G;B	G,56a;A	E,J;M	H,H;A$68,L;B	I,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	52a,E;F	44(E),G
A	l1+12(FP),I
B	56a,Q;A	I,(Q)(G*1);A	48a,G;A	G,I;B(I)(Q*1),I;F	48(E),X;B	I,(Q)(X*1);N$48,G;B(G)(Q*1),G;F	36(E),I;B	G,(Q)(I*1)
A E,r0+16(FP)
T
a1:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a2:P	Tbnd(SB);AA	E,E

TEXT ·Fn14755(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	32(E),G;F	300(J),I;F	312(J),L;B	·_consts+1232(SB),Q;N	J,Q;A(Q)(G*1),H;A(I)(G*1),I;A	I,60a;A(L)(G*1),G;A	G,56a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14464(SB)
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
A	l1+12(FP),H
A	56a,L;A	60a,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn14470(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(G),H;B	·_consts+1232(SB),G
A	l0+8(FP),J
N	J,G;A	E,(H)(G*1);O	E,E;A$-48,E;A$0,H;r	H,E
A E,r0+16(FP)
T
a2:A$-28,E
A E,r0+16(FP)
T

TEXT ·Fn14809(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;B	G,48a;M	H,H;A$88,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB)
A	l0+8(FP),G
F	32(G),I;B$7046029288634856825,Q;B	48a,X;B	Q,(X)(I*1);F	24(G),I;B$0,(X)(I*1);F	16(G),I;B$-4417276706812531889,Q;B	Q,(X)(I*1);N$8,G;B$6983438078262162902,I;B	I,(X)(G*1)
T

TEXT ·Fn14976(SB),$96-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;F-48(G),I;B	32(E),Q;A	I,80(E);O	J,J;W	a0;O	H,H;W	al;a0:K	H,$5;AH	a4;O	H,H;W	a1;A$5,H;U	aj;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	Q,80a;A	G,56a;A	I,52a;F-52(G),I;A	I,68a;A$-47205080,(Q)(I*1);N$-52,G;A	G,64a;A	H,L;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);B	80a,G;A	68a,I;A(I)(G*1),Q;K	Q,$-47205080;W	a2
B	m+0(FP),E
A	52a,I;B	G,Q;A$5,H;A	56a,G;U	aj;a2:A$407710288,(G)(I*1)
B	m+0(FP),E
A	64a,J
A	l0+8(FP),H
A	l1+12(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);B	80a,G;A	68a,I;A(I)(G*1),I;j$-16,I;K	I,$407710288;W	a3
B	m+0(FP),E
A	52a,I;B	G,Q;A$5,H;A	56a,G;U	aj;a3:
B	m+0(FP),E
A	52a,I;B	G,Q;A$-10,S;A	56a,G;U	am;a4:F-8(G),L;B$0,(Q)(L*1);F-16(G),L;B$0,(Q)(L*1);F-24(G),X;B$0,(Q)(X*1);F-32(G),S;B$0,(Q)(S*1);F-40(G),Y;B$0,(Q)(Y*1);A	I,V;B$0,(Q)(V*1);A	J,Z;A(Z)(Q*1),d;K	d,$-47205080;W	ah;A	S,68a;A	Y,60a;B	V,72a;F	4(J),Z;A	Z,Z;R(Q)(Z*1),d;A	d,64a;j$3,d;B	·_consts+1240(SB),S;F(S)(d*4),S;A	S,S;A(S)(Q*1),S;A	64a,d;f$6,d;B	·_consts+1248(SB),Y;F(Y)(d*4),Y;A	Y,Y;A	64a,V;j$32,V;f$5,V;N(Q)(Y*1),S;O	V,V;AV	R11B;R	R11B,Y;N	Y,S;O	d,d;AV	R11B;R	R11B,Y;j	V,Y;F(S)(Y*1),S;F	5(S),S;K	H,S;AJ	am;A	S,(Q)(X*1);R(Z)(Q*1),X;AT$3,X;AH	a5;A$-14,S;U	am;a5:A	X,S;j$32,X;O	X,X;W	a7;F	5(J),Y;A	Y,Y;R(Y)(Q*1),Y;K	Y,$167;AC	a6;A$-16,S;U	am;a6:A	Y,V;f$3,Y;N$10,Y;A	Y,H;A$1,Y;y	H,Y;B	Y,Z;AR$3,Y;j$7,V;AZ	Y,V;AO(V)(Z*1),Y;A$6,H;U	a8;a7:A$5,H;M	Y,Y;a8:A	S,V;j$3,S;K	S,$1;W	a9;F(H)(J*1),Z;A	Z,Z;R(Q)(Z*1),S;u	H;U	ab;a9:K	S,$2;W	aa;F(H)(J*1),Z;A	Z,Z;k(Q)(Z*1),S;N$2,H;U	ab;aa:K	S,$3;W	ab;F(H)(J*1),Z;A	Z,Z;A(Q)(Z*1),S;N$4,H;ab:A	V,Z;f$6,V;K	V,$1;W	ac;N	J,H;A	H,H;k(Q)(H*1),H;q$256,H;O	X,X;U	ag;ac:K	V,$2;W	ad;N	H,J;A	J,J;A(Q)(J*1),H;O	X,X;U	ag;ad:K	V,$3;W	ae;N	H,J;A	J,J;B(Q)(J*1),H;O	X,X;U	ag;ae:O	X,X;W	af;B$-1,H;U	ag;af:N	H,J;A	J,J;R(Q)(J*1),H;O	X,X;ag:Av	H,Y;f$2,Z;j$1,Z;A	Z,(Q)(L*1);F-20(G),J;A	S,(Q)(J*1);B	72a,J;B	H,(Q)(J*1);F-28(G),H;A$0,(Q)(H*1);A	60a,H;B	Y,(Q)(H*1);l	Y,$131072;A$131072,H;CMOVQCC	H,Y;A	68a,H;A	Y,(Q)(H*1);M	H,H;U	aj;ah:j$-16,d;K	d,$407710288;c	ai;A$-10,S;U	am;ai:K	H,$8;AH	ak;A$8,H;aj:A	H,S;U	am;ak:F-28(G),L;A$1,(Q)(L*1);A(Q)(Z*1),L;A$8,(Q)(X*1);F-20(G),X;N$-407710288,L;A	L,(Q)(X*1);N$4,J;A(J)(Q*1),J;B	J,(Q)(V*1);M	S,S;U	am;al:A$-1,S;am:F-28(G),H;A(Q)(H*1),H;A	I,J;B(Q)(J*1),J;A	G,80(E);K	H,$1;A$0,E;Av	J,E;O	S,S;B$-2,H;Av	H,E
B E,r0+16(FP)
T

TEXT ·Fn15040(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),Q;A	Q,56a;N$-16,Q;A	Q,80(E);q	·_consts+1256(SB),G;A(G),I;A	I,60a;A$9613576,J;A$11,H;A$1,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn37951(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),G;A	56a,I;N$-4,I
A	l1+12(FP),L
A	L,(G)(I*1);A	60a,J
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn38011(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;W	a0;A$10,J;A	60a,H;B E,(g);A J,8a;A H,12a;P ·Fn37942(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;P Hp18(SB);U	a1;a0:
T
a1:U	a1

TEXT ·Fn15053(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);K	J,$1;AN	a1;A$1,J;U	a1;a0:A	52a,J;a1:A	J,52a;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;O	E,E;W	a4
B	m+0(FP),E
B	32(E),I;q	·_consts+1264(SB),I;A(I),I;O	I,I;c	a2;B	64(E),L;C	I,I;l	L,I;AC	a7;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty10(SB),J;l	Q,J;W	a6;B(G),H;AD$-24;P	H;AD$24
B	m+0(FP),E
K	40(E),$0;c	a0;U	a3;a2:A$8970841,J;M	H,H;B E,(g);A J,8a;A H,12a;P ·Fn15040(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;P Hp18(SB);U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:
A E,r0+16(FP)
T
a5:U	a5;a6:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);AA	E,E

TEXT ·Fn15063(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A$256,E;M	I,I;U	a1;a0:A	Q,E;a1:F(I)(E*1),L;AK$1,L;F(H)(L*4),Q;A	Q,Q;A(G)(Q*1),Q;K	Q,J;Ac	a2;A	L,E;U	a3;a2:A	E,Q;A	L,E;A	Q,L;a3:AY	a4;A	E,I;a4:A	L,Q;n	I,L;K	L,$1;W	a0;A	I,E
A E,r0+16(FP)
T

TEXT ·Fn15265(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
O	H,H;At	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B E,(g);P ·gcasmFwdFn15305(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a1;O	E,E;c	a2;A	E,60a;A	E,J
A	l1+12(FP),L
M	I,I;B	H,E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn15297(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;c	a0;A	E,56a;A	60a,J;A	E,H;B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15192(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;AF	a3;B	G,E;A	56a,J;B E,(g);A J,8a;P ·gcasmFwdFn15292(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	E,G;a0:B	G,E;A	60a,J;B E,(g);A J,8a;P ·gcasmFwdFn15304(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T
a3:A	60a,E
A E,r0+16(FP)
T

TEXT ·Fn15306(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);B E,(g);P ·gcasmFwdFn15344(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),I;q	·_consts+1272(SB),I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),J;l	Q,J;W	a3;B(G),H;A$520,J;AD$-32;P	H;AD$32
B	m+0(FP),H
K	40(H),$0;W	a0;O	E,E;c	a1;A	E,60a;A	E,J;A$520,L;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB)
B	m+0(FP),E
A	60a,J
A	l0+8(FP),H
A	l1+12(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn15303(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;AF	a2;B	G,E;A	60a,J;B E,(g);A J,8a;P ·gcasmFwdFn15304(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T
a2:A	60a,E
A E,r0+16(FP)
T
a3:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);AA	E,E

TEXT ·Fn15354(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),I;F	8(J),L;A(L)(I*1),L;O	L,L;c	a0;B	·_consts+152(SB),Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a9;B	56(E),Q;y$4,I;B(I)(Q*1),X;B	8(I)(Q*1),G;B	Ty3(SB),I;l	X,I;W	a8;B(G),H;A	L,J;P	H
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),I
A	l0+8(FP),J
a0:F	12(J),L;A(L)(I*1),L;O	L,L;c	a1;B	·_consts+152(SB),Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a7;B	56(E),Q;y$4,I;B(I)(Q*1),X;B	8(I)(Q*1),G;B	Ty3(SB),I;l	X,I;W	a6;B(G),H;A	L,J;P	H
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),I
A	l0+8(FP),J
a1:q	·_consts+152(SB),I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty3(SB),I;l	Q,I;W	a4;B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);AA	E,E

TEXT ·Fn15451(SB),$32-12
D
B m+0(FP),E
B	32(E),I;q	·_consts+1272(SB),I;C(I),I;B	64(E),L;l	L,I;AC	a3;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),J;l	Q,J;W	a2
B	E,m+0(FP)
B(G),H;A$44,J;P	H
B	m+0(FP),H
K	40(H),$0;W	a1;O	E,E;c	a0;B	32(H),H;F	40(E),G;A$0,(H)(G*1);F	32(E),G;B$0,(H)(G*1);F	24(E),G;B$0,(H)(G*1);F	16(E),G;B$0,(H)(G*1);F	8(E),G;B$0,(H)(G*1);A	E,G;B$0,(H)(G*1);a0:
A E,r0+8(FP)
T
a1:M	E,E
A E,r0+8(FP)
T
a2:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);AA	E,E

TEXT ·Fn1549(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
t	AL,(E);B E,(g);P ·gcasmFwdFn1792(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a0;O	E,E;c	a3;A	E,92a;B	32(H),G
A	l0+8(FP),Y
N$36,Y;A(G)(Y*1),J;A	E,L
A	l2+16(FP),I
A	l3+20(FP),Q
M	X,X
A	l4+24(FP),S
B	H,E;A	L,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;P ·gcasmFwdFn1550(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;c	a2;A	E,88a;B	G,E
A	l4+24(FP),J
A	92a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn1799(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	92a,J;B E,(g);A J,8a;P ·gcasmFwdFn15366(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+32(FP)
T
a1:A	88a,E
A E,r0+32(FP)
T
a2:B	32(G),H
A	l1+12(FP),G
A	G,G;A	92a,J;A	J,(H)(G*1);M	E,E
A E,r0+32(FP)
T
a3:A$4,E
A E,r0+32(FP)
T

TEXT ·Fn15565(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	4(J),I;A(I)(G*1),Q;K	L,Q;As	L,Q;O	Q,Q;c	a0
A	J,l0+8(FP)
B	G,56a;A	I,52a;A	Q,48a;A	J,I;A(G)(I*1),G;A	H,J;A	G,H;A	Q,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);B	56a,G
A	l0+8(FP),J
A	52a,I;A	48a,Q;a0:A	J,H;N	Q,(G)(H*1);n	Q,(G)(I*1);A	Q,E
A E,r0+24(FP)
T

TEXT ·Fn15687(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
B	32(E),I;U	a2;a0:
T
a1:B	32(E),L;B	L,I;A	24a,J;a2:A	J,L;A(L)(I*1),L;A	L,24a;F	20(J),Q;A(Q)(I*1),Q;O	Q,Q;c	a3;B	·_consts+152(SB),X;q	X,I;C(I),I;B	64(E),X;l	X,I;AC	a8;B	56(E),X;y$4,I;B(I)(X*1),S;B	8(I)(X*1),G;B	Ty3(SB),I;l	S,I;W	a7;A	J,28a;B(G),H;A	Q,J;P	H
B	m+0(FP),E
K	40(E),$0;W	a4;B	32(E),I;A	28a,J;A	24a,L;a3:q	·_consts+152(SB),I;C(I),I;B	64(E),Q;l	Q,I;AC	a6;B	56(E),Q;y$4,I;B(I)(Q*1),X;B	8(I)(Q*1),G;B	Ty3(SB),I;l	X,I;W	a5;B(G),H;P	H
B	m+0(FP),E
K	40(E),$0;W	a4;A	24a,I;O	I,I;W	a1;U	a0;a4:
T
a5:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:B	S,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);AA	E,E

TEXT ·Fn15710(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	272(J),L;A(L)(I*1),L;O	L,L;W	a1;B	E,I;U	a3;a1:N$36,L;A(L)(I*1),I;O	I,I;W	a2;B	E,I;U	a3;a2:B	64(E),L;C	I,I;l	L,I;AC	a6;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty8(SB),I;l	Q,I;W	a5
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a4;a3:N$32,80(I)
T
a4:
T
a5:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn15731(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a4;B	32(E),H;F	64(J),G;A(G)(H*1),G;O	G,G;W	a0;M	H,H;U	a3;a0:N$68,J;A(J)(H*1),J;O	J,J;W	a1;A	G,J;a1:F	4(J),G;A(G)(H*1),G;F-2(G),J;K	J,$16;AC	a2;M	H,H;U	a3;a2:B	·_consts+1280(SB),J;F(J)(G*1),G;F-2(G),G;A	G,G;R(H)(G*1),H;a3:A	H,E
A E,r0+16(FP)
T
a4:A$-1,E
A E,r0+16(FP)
T

TEXT ·Fn15776(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	J,J;W	a0;A$-1,E;U	a2;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
B E,(g);A J,8a;P ·gcasmFwdFn15771(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;O	E,E;AF	a1;A$-1,E;U	a2;a1:B	32(H),H
A	l0+8(FP),G
N$68,G;A(H)(G*1),G;F(G)(E*8),J;F(G)(E*8),G;F	4(G),G;A	G,G
A	l2+16(FP),I
A	I,(H)(G*1);A	J,G
A	l1+12(FP),J
A	J,(H)(G*1);a2:
A E,r0+24(FP)
T
a3:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn15953(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),G;F	52(J),X;A$2,(G)(X*1);F	56(J),X;u(G)(X*1);F	4(J),X;F	16(J),S;F	8(J),Y;A(X)(G*1),X;A(S)(G*1),S;A(Y)(G*1),G;U	a1;a0:M	S,S;M	G,G;M	X,X;a1:
B	E,m+0(FP)
A	S,J;A	G,H;A	X,L;A$17,I;M	Q,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn15147(SB)
B	m+0(FP),G
K	40(G),$0;c	a2
T
a2:
T

TEXT ·Fn15954(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:F-32(Q),I;A	I,80(E);O	J,J;c	a1
B	E,m+0(FP)
U	a3;a1:N$32,80(E)
T
a2:B	32(E),L;A	I,J;a3:A	J,I;A(L)(I*1),I;B	·_consts+152(SB),Q;q	Q,L;C(L),L;B	64(E),Q;l	Q,L;AC	a6;B	56(E),Q;y$4,L;B(Q)(L*1),X;B	8(Q)(L*1),G;B	Ty3(SB),L;l	X,L;W	a5;A	I,28a;B(G),H;P	H
B	m+0(FP),E
K	40(E),$0;W	a4;A	28a,I;O	I,I;W	a2;U	a1;a4:
T
a5:B	X,E;B	L,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:U	a7

TEXT ·Fn1596(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;O	J,J;W	a0;M	I,I;U	a2;a0:A	J,I;A(I)(G*1),I;O	I,I;W	a1;M	I,I;U	a2;a1:A	I,I;A(I)(G*1),I;a2:
B	E,m+0(FP)
O	I,I;W	a3;A$11,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·Fn1428(SB)
B	m+0(FP),G
K	40(G),$0;W	a4;A$-1,E
A E,r0+16(FP)
T
a3:
A	J,l0+8(FP)
A	H,l1+12(FP)
B	·_consts+176(SB),I;A(I)(G*1),G;A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a4;B	32(E),G
A	l1+12(FP),S
A	S,S;A(S)(G*1),H;N$-16,H
A	l0+8(FP),J
M	L,L;A	L,I;A	I,Q;A$10399728,X;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn1672(SB)
B	m+0(FP),G
K	40(G),$0;c	a5;a4:M	E,E
A E,r0+16(FP)
T
a5:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn1597(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;O	J,J;W	a0;M	I,I;U	a2;a0:A	J,I;A(I)(G*1),I;O	I,I;W	a1;M	I,I;U	a2;a1:A	I,I;A(I)(G*1),I;a2:
B	E,m+0(FP)
O	I,I;W	a3;A$11,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·Fn1428(SB)
B	m+0(FP),G
K	40(G),$0;W	a4;A$-1,E
A E,r0+16(FP)
T
a3:
A	J,l0+8(FP)
A	H,l1+12(FP)
B	·_consts+184(SB),I;A(I)(G*1),G;A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a4;B	32(E),G
A	l1+12(FP),S
A	S,S;A(S)(G*1),H;N$-16,H
A	l0+8(FP),J
M	L,L;A	L,I;A	I,Q;A$10399728,X;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn1672(SB)
B	m+0(FP),G
K	40(G),$0;c	a5;a4:M	E,E
A E,r0+16(FP)
T
a5:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn15993(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),G;F	16(J),X;A$2,(G)(X*1);F	20(J),X;u(G)(X*1);F	4(J),X;F	24(J),S;F	8(J),Y;A(X)(G*1),X;A(S)(G*1),S;A(Y)(G*1),G;U	a1;a0:M	S,S;M	G,G;M	X,X;a1:
B	E,m+0(FP)
A	S,J;A	G,H;A	X,L;A$16,I;M	Q,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn15147(SB)
B	m+0(FP),G
K	40(G),$0;c	a2
T
a2:
T

TEXT ·Fn15994(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a0;O	H,H;c	a0;B	32(E),G;N$44,J;A(J)(G*1),J;O	J,J;W	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:F	36(J),I;A(G)(I*1),I;O	I,I;W	a8;F	8(J),I;A(I)(G*1),I;K	H,I;W	a2;A$1,E;U	a7;a2:O	I,I;W	a3;M	E,E;U	a7;a3:A	H,E;U	a5;a4:u	I;u	H;a5:A	I,L;R(L)(G*1),L;A	H,Q;R(Q)(G*1),Q;K	Q,L;W	a6;O	L,L;W	a4;A	E,H;A$1,E;U	a7;a6:A	E,H;M	E,E;a7:O	E,E;W	a9;a8:N$24,J;A(J)(G*1),J;O	J,J;W	a1;U	a0;a9:A	J,E
A E,r0+16(FP)
T

TEXT ·Fn16032(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a7;B	32(E),H;F	16(J),G;A(G)(H*1),I;O	I,I;c	a6;F	12(J),I;A(I)(H*1),L;O	L,L;c	a5;A	L,L;A(L)(H*1),L;N$-6,L;K	L,$2;AN	a4;A	80(E),L;A	96(E),Q;A	L,X;n	Q,L;K	L,$65536;At	a3;F-32(X),L;A	L,80(E);A(I)(H*1),I;O	I,I;c	a2;A(G)(H*1),G;O	G,G;c	a1;F	12(I),G;A(G)(H*1),G;O	G,G;c	a0
B	E,m+0(FP)
A	I,40a;U	ab;a0:A$1,H;U	aa;a1:A$1,H;U	aa;a2:A$1,H;U	aa;a3:P Hp18(SB);U	a9;a4:M	E,E;U	a8;a5:A$1,E;U	a8;a6:A$1,E;U	a8;a7:A$1,E;a8:
A E,r0+16(FP)
T
a9:U	a9;aa:N$32,80(E);A	H,E;U	a8;ab:F	12(G),L;A(H)(L*1),L;A(L)(H*1),L;K	L,$2;c	ac;K	L,$14;W	ad;ac:F	16(G),L;A(H)(L*1),L;O	L,L;AS	DIB;R	DIB,L;U	ae;ad:A	G,44a;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn16025(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;O	E,E;AV	SIB;R	SIB,L;B	H,E;A	40a,I;B	G,H;A	44a,G;ae:A	I,Q;A(H)(Q*1),Q;K	Q,$7;W	af;O	L,L;W	ag;U	ah;af:O	L,L;W	aj;ag:N$8,G;A(G)(H*1),G;O	G,G;W	ab;U	ai;ah:A$1,H;U	aa;ai:K	Q,$7;AS	DL;R	DL,H;U	aa;aj:M	H,H;U	aa

TEXT ·Fn16085(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);K	H,J;c	a2;O	J,J;c	a4;O	H,H;c	a1;B	32(E),G;A	J,I;A(I)(G*1),I;A	H,L;A(L)(G*1),L;K	L,I;c	a5;O	I,I;c	a0;O	L,L;W	a8;A$1,E;U	a6;a0:A$-1,E;U	a6;a1:A$1,E
A E,r0+16(FP)
T
a2:M	E,E;a3:
A E,r0+16(FP)
T
a4:A$-1,E;U	a3;a5:M	E,E;a6:O	E,E;W	a4;N$8,J;A(J)(G*1),J;N$8,H;A(G)(H*1),H;K	H,J;W	a4;M	E,E;U	a3;a7:u	I;u	L;a8:A	I,Q;R(Q)(G*1),Q;A	L,X;R(X)(G*1),X;n	X,Q;O	Q,Q;W	a9;O	X,X;W	a7;U	a5;a9:A	Q,E;U	a6

TEXT ·Fn16127(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	124(J),I;A(G)(I*1),I;O	I,I;W	a2;A	J,I;A(I)(G*1),H;O	H,H;c	a2;F	108(J),I;A(I)(G*1),G;O	G,G;Ac	a2;K	G,$50;AH	a0;F(G)(G*1),G;F-100(G),G;AQ	G;U	a1;a0:M	G,G;a1:
B	E,m+0(FP)
F(G)(J*1),J;F	4(J),J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37943(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;a2:
T
a3:
T

TEXT ·Fn16178(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a3
B	E,m+0(FP)
B E,(g);A J,8a;P ·gcasmFwdFn15408(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;O	E,E;c	a2;A	E,52a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn16149(SB);v 16a,X0
B	m+0(FP),E
B	32(E),H;q	·_consts+152(SB),H;C(H),H;B	64(E),G;l	G,H;AC	a5;B	56(E),I;y$4,H;B(I)(H*1),L;B	8(I)(H*1),G;B	Ty3(SB),J;l	L,J;W	a4;v	X0,56a;B(G),H;A	52a,J;AD$-24;P	H;AD$24
B	m+0(FP),H
K	40(H),$0;c	a1;a0:Af	X0,X0
v X0,r0+16(FP)
T
a1:v	56a,X0
v X0,r0+16(FP)
T
a2:B	32(H),E;q	·_consts+1288(SB),E;v(E),X0
v X0,r0+16(FP)
T
a3:B	32(E),E;q	·_consts+1288(SB),E;v(E),X0
v X0,r0+16(FP)
T
a4:B	L,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);AA	E,E

TEXT ·Fn16331(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	12(J),I;A(G)(I*1),I;A	I,Q;j$-16777216,I;K	I,$50331648;c	a0;M	E,E;U	a1;a0:
B	E,m+0(FP)
A	L,l2+16(FP)
k	Q,G;A	H,J;B	G,H;A$2,L;B E,(g);A J,8a;B H,16a;A L,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;c	a2;B	32(G),G
A	l2+16(FP),L
A$2,E;a1:A	L,H;A	E,(G)(H*1);A$1,E
A E,r0+24(FP)
T
a2:M	E,E
A E,r0+24(FP)
T
a3:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn16360(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
O	L,L;W	a0;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn16359(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a3
A E,r0+24(FP)
T
a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,J;B E,(g);A J,8a;P ·gcasmFwdFn19833(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;O	E,E;W	a1;M	E,E;U	a5;a1:A	E,60a
A	l0+8(FP),J
A	E,L;B	H,E
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn16359(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;c	a2;A$1,E;U	a5;a2:B	G,E;A	60a,J;B E,(g);A J,8a;P ·gcasmFwdFn19522(SB)
B	m+0(FP),H
K	40(H),$0;c	a4;a3:M	E,E
A E,r0+24(FP)
T
a4:M	E,E;a5:
A E,r0+24(FP)
T

TEXT ·Fn16383(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),Y;A	96(E),V;A	Y,Z;n	V,Y;K	Y,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),Y;F-32(Z),V;A	V,80(E);F	32(J),V;F	1784(J),Z;A(Z)(Y*1),Z;F	84(Z),d;N$76,Z;q	Y,Z;C(Z),Z;B	64(E),G;A(V)(Y*1),J;A(d)(Y*1),S;l	G,Z;AC	a3;B	56(E),Y;y$4,Z;B(Y)(Z*1),V;B	8(Y)(Z*1),G;B	Ty11(SB),Y;l	V,Y;W	a2
B	E,m+0(FP)
B(G),Y;A	Q,X;A	I,Q;A	L,I;A	H,L;M	H,H;P	Y
B	m+0(FP),Y
K	40(Y),$0;c	a1;M	E,E
A E,r0+32(FP)
T
a1:N$32,80(Y)
A E,r0+32(FP)
T
a2:B	V,E;B	Y,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn16429(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),H;A	J,G;A(H)(G*1),G;O	G,G;W	a0;F	124(J),G;A$1,(H)(G*1);a0:
B	E,m+0(FP)
B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9133944,J;A$5244,H;A$8720505,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$20,J;A$786689,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn16442(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	12(J),L;A(I)(L*1),L;N$100,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a3;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a2
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:N$32,80(H);K	E,$2147483647;A$2147483647,H;Au	H,E
A E,r0+16(FP)
T
a2:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn16452(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;O	J,J;c	a0;A	J,G;A(H)(G*1),G;O	G,G;A$0,G;r	G,J;U	a1;a0:M	J,J;a1:
B	E,m+0(FP)
A	J,44a;F	72(J),G;A$0,(H)(G*1);F	60(J),G;A$0,(H)(G*1);B E,(g);A J,8a;P ·gcasmFwdFn16895(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H
A	l0+8(FP),G
N$12,G;A(G)(H*1),G;N$44,G;A(G)(H*1),G;A	44a,J;F	56(J),I;A	G,(H)(I*1);N$2708,J;B E,(g);A J,8a;P ·gcasmFwdFn16667(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn16455(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	96(J),G;A(G)(H*1),G;K	G,$1;W	a2;F	124(J),G;A(G)(H*1),H;O	H,H;W	a2
B	E,m+0(FP)
A	G,28a;B E,(g);P ·gcasmFwdFn17920(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a3;O	E,E;c	a0;A	E,G;j$-8388608,E;K	E,$16777216;A$1,E;A$2,J;Ag	J,E;O	G,G;Ad	J,E;U	a1;a0:A$2,E;a1:B	32(H),H;A	28a,G;A	E,(H)(G*1);a2:
T
a3:
T

TEXT ·Fn16471(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	584(J),I;A(I)(G*1),L;F	588(J),H;K	L,$3;AN	a1;A	80(E),J;F-4(J),I;A$0,(G)(I*1);O	L,L;c	a0;B	G,56a;A	J,52a;N$-4,J;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);B	56a,G;A	52a,J;a0:F-4(J),H;a1:A	H,H;A(H)(G*1),E
A E,r0+16(FP)
T

TEXT ·Fn16472(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,I;A(G)(I*1),I;A	H,L;A(G)(L*1),L;K	L,I;W	a2;F	584(J),I;A(I)(G*1),I;F	584(H),L;A(L)(G*1),L;K	L,I;W	a1;O	I,I;c	a0;N$588,J;N$588,H;U	a5;a0:M	E,E;U	a3;a1:A$1,E;U	a3;a2:A$1,E;a3:
A E,r0+16(FP)
T
a4:AG	I;u	J;u	H;a5:A	J,L;R(L)(G*1),L;A	H,Q;R(Q)(G*1),Q;K	Q,L;W	a6;K	I,$1;W	a4;M	E,E;U	a3;a6:n	Q,L;A	L,E;U	a3

TEXT ·Fn16567(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	1896(J),I;A(I)(G*1),H;O	H,H;W	a0;M	E,E;U	ab;a0:F	72(J),I;R(G)(I*1),I;AT$0,I;AH	a1;M	E,E;U	ab;a1:O	J,J;W	a2;M	I,I;U	a4;a2:A	J,I;A(G)(I*1),I;O	I,I;c	a3;M	I,I;U	a4;a3:F	128(J),I;A(I)(G*1),I;a4:O	I,I;c	a5;M	E,E;U	ab;a5:O	J,J;W	a6;M	I,I;U	a9;a6:A	J,I;A(G)(I*1),I;O	I,I;c	a7;M	I,I;U	a9;a7:F	116(J),I;A(I)(G*1),I;O	I,I;c	a8;M	I,I;U	a9;a8:F	96(J),I;A(I)(G*1),I;O	I,I;AV	SIB;R	SIB,I;a9:O	I,I;c	aa;M	E,E;U	ab;aa:
B	E,m+0(FP)
F	2596(J),I;A(I)(G*1),J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn16565(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	ac;A$1,E;ab:
A E,r0+16(FP)
T
ac:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn16585(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),G;A	H,I;n	G,H;K	H,$65536;AF	a0;P Hp18(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F-32(I),H;A	H,80(E);B E,(g);A J,8a;P ·gcasmFwdFn16322(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;O	E,E;W	a1;M	G,G;U	a4;a1:B	32(H),I
A	l0+8(FP),J
F	12(J),L;A(I)(L*1),L;N$32,L;q	L,I;C(I),I;B	64(H),L;l	L,I;AC	a6;B	56(H),L;y$4,I;B(L)(I*1),E;B	8(L)(I*1),G;B	Ty5(SB),I;l	E,I;W	a5;B(G),I;B	H,E;AD$-24;P	I;AD$24
B	m+0(FP),H
K	40(H),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:O	E,E;AS	DL;R	DL,G;a4:N$32,80(H);A	G,E
A E,r0+16(FP)
T
a5:B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:U	a7

TEXT ·Fn16592(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	980(J),I;A(I)(G*1),I;O	I,I;c	a0;N$976,J;A(J)(G*1),J;U	a3;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:AG	I;N$40,J;a3:F	16(J),L;A	L,L;k(G)(L*1),L;K	H,L;c	a4;K	I,$1;W	a2;M	E,E;U	a1;a4:A	J,E;U	a1

TEXT ·Fn1662(SB),$88-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),I;A	I,76a;F-16(I),Q;A	Q,80(E);F	28(J),X;A(G)(X*1),X;O	X,X;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;U	a1;a0:F	16(J),X;A(X)(G*1),X;N$16,X;A(X)(G*1),X;N$4,X;A(X)(G*1),X;A	Q,S;A	X,(G)(S*1);M	J,J;M	H,H;A$8547529,L;A	Q,I;B E,(g);A J,8a;B H,16a;A L,24a;A I,28a;P ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:B	G,H;a3:A	76a,E;A	E,80(H)
T

TEXT ·Fn16628(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	12(J),I;A(I)(G*1),I;N$116,I;A(I)(G*1),I;N$40,I;R(G)(I*1),I;AT$1,I;AH	a2;F	1784(J),I;A(G)(I*1),G;O	G,G;c	a1
B	E,m+0(FP)
O	L,L;A$724,G;A$728,I;r	I,G;A$732,I;A$736,Q;r	Q,I;N	J,G;F(I)(J*1),L;A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn16627(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+24(FP)
T
a0:
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T
a2:A$1,E
A E,r0+24(FP)
T

TEXT ·Fn1663(SB),$88-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),I;A	I,76a;F-16(I),Q;A	Q,80(E);F	28(J),X;A(G)(X*1),X;O	X,X;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;U	a1;a0:F	16(J),X;A(X)(G*1),X;N$16,X;A(X)(G*1),X;N$4,X;A(X)(G*1),X;A	Q,S;A	X,(G)(S*1);M	J,J;M	H,H;A$8547427,L;A	Q,I;B E,(g);A J,8a;B H,16a;A L,24a;A I,28a;P ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:B	G,H;a3:A	76a,E;A	E,80(H)
T

TEXT ·Fn16687(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	2476(J),G;A(G)(H*1),G;O	G,G;W	a0;A$13,G;U	a6;a0:A	G,G;A(H)(G*1),G;O	G,G;W	a1;M	I,I;U	a2;a1:F	16(G),I;A(I)(H*1),I;j$983047,I;a2:K	I,$2;c	a3;A$13,G;U	a6;a3:O	G,G;W	a4;M	G,G;U	a5;a4:N$4,G;A(G)(H*1),G;a5:N$13,G;a6:F	2612(J),I;N$2484,J;N(H)(J*1),G;N(H)(I*1),G;A	G,E
A E,r0+16(FP)
T

TEXT ·Fn16688(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;F	2472(J),Q;A(G)(Q*1),Q;O	Q,Q;W	a0;M	Q,Q;M	X,X;U	a1;a0:A	H,Q;R(G)(Q*1),Q;K	Q,$23;AV	R8B;A$0,X;A$1116,S;Ag	S,X;R	R8B,Q;N	Q,L;a1:
B	E,m+0(FP)
A	I,I;A	Q,(G)(I*1);A	L,H;A	X,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn16700(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;M	E,E
A E,r0+24(FP)
T
a2:O	E,E;AS	CL;R	CL,E
A E,r0+24(FP)
T

TEXT ·Fn16765(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	908(J),I;A	I,52a;A(I)(G*1),J;A$9123030,H;A$1434,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),G;A	52a,I;B$0,(G)(I*1)
A	l0+8(FP),I
F	60(I),Q;A(G)(Q*1),Q;O	Q,Q;c	a2;N$916,I;A	I,52a;A(I)(G*1),J;A$9123030,H;A$1438,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(G),H;A	52a,G;B$0,(H)(G*1);a2:A$1,E
A E,r0+16(FP)
T

TEXT ·Fn16777(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
K	H,$2048;c	a0;A$1,E;U	a4;a0:O	L,L;c	a1;A$1,E;U	a4;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$9123030,J;A$1623,H;A$8564287,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a2
A	l0+8(FP),J
A$109,H;A$420,L;M	I,I;A	I,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a2:M	E,E
A E,r0+24(FP)
T
a3:M	E,E;a4:
A E,r0+24(FP)
T

TEXT ·Fn16785(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
t	AL,(E);B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn16966(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;c	a3;B	32(G),H
A	l1+12(FP),J
N$8,J;A(H)(J*1),H;O	H,H;c	a2;B	G,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$9123030,J;A$1591,H;A$8594477,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
A$50,H;A$110,L;M	I,I;A	I,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+32(FP)
T
a1:M	E,E
A E,r0+32(FP)
T
a2:A$1,E
A E,r0+32(FP)
T
a3:M	E,E
A E,r0+32(FP)
T

TEXT ·Fn16827(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),H;F	2008(J),G;R(H)(G*1),G;AT$0,G;AJ	a0;F	224(J),G;w$512,(H)(G*1);F	952(J),G;A(H)(G*1),G;O	G,G;W	a0;F	1896(J),G;A(H)(G*1),G;N$784,G;w$1,(H)(G*1);a0:A$1,E
A E,r0+32(FP)
T

TEXT ·Fn16908(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	96(J),G;A(G)(H*1),G;O	G,G;W	a0;M	H,H;U	a3;a0:F	332(J),G;A(G)(H*1),G;O	G,G;W	a1;M	H,H;U	a3;a1:F	324(J),G;A(G)(H*1),G;O	G,G;W	a2;M	H,H;U	a3;a2:F	116(J),G;N$60,J;A(J)(H*1),J;A(H)(G*1),H;O	J,J;W	a4;K	H,$13;AV	CL;R	CL,H;a3:A	H,E
A E,r0+16(FP)
T
a4:O	H,H;AV	DL;R	DL,E;K	H,$22;AV	CL;R	CL,H;w	H,E
A E,r0+16(FP)
T

TEXT ·Fn16952(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	H,J;A$1,H;A$1,L;B E,(g);A J,8a;B H,16a;A L,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;c	a0;A$1,E;U	a3;a0:B	G,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9133899,J;A$964,H;A$9116070,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$80,H;A$786691,L;M	I,I;A	I,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:M	E,E;a3:
A E,r0+16(FP)
T

TEXT ·Fn17056(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,I;A(I)(G*1),I;A	H,L;A(L)(G*1),L;A	I,Q;n	L,I;O	I,I;W	a0;O	Q,Q;c	a1;F	8(J),L;F	8(H),X;A(L)(G*1),L;A(X)(G*1),X;U	a3;a0:A	I,E
A E,r0+16(FP)
T
a1:N$4,J;A(J)(G*1),I;N$4,H;n(G)(H*1),I;U	a0;a2:AG	Q;u	L;u	X;a3:A	L,I;R(I)(G*1),I;A	X,S;R(S)(G*1),S;K	S,I;W	a4;K	Q,$1;W	a2;M	I,I;U	a5;a4:n	S,I;a5:O	I,I;W	a0;U	a1

TEXT ·Fn17072(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
A	J,G;q	32(E),G;A(G),J;M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17000(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;W	a0;M	E,E;U	a5;a0:B	32(G),Q
A	l0+8(FP),X
N$4,X;A(X)(Q*1),J;B	G,E
A	l1+12(FP),H
A	l2+16(FP),L
A	l3+20(FP),I
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17141(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;W	a1;M	E,E;U	a5;a1:
A	l4+24(FP),H
O	H,H;W	a2;A$1,E;U	a5;a2:B	32(G),I
A	l0+8(FP),Q
N$8,Q;A(Q)(I*1),J;B	G,E
A	l5+28(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17053(SB)
B	m+0(FP),G
K	40(G),$0;c	a4;a3:M	E,E
A E,r0+32(FP)
T
a4:A$1,E;a5:
A E,r0+32(FP)
T

TEXT ·Fn17073(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;O	J,J;c	a0;F	4(Q),X;A(G)(X*1),X;A(X)(G*1),X;A	J,J;A	X,(G)(J*1);a0:O	H,H;c	a1;F	8(Q),J;A(J)(G*1),X;N$8,X;A(X)(G*1),X;A	H,H;A	X,(G)(H*1);A(J)(G*1),H;A(H)(G*1),H;A	L,J;A	H,(G)(J*1);a1:O	I,I;c	a2;F	4(Q),H;A(G)(H*1),H;A	I,J;A	H,(G)(J*1);a2:A$1,E
A E,r0+32(FP)
T

TEXT ·Fn17099(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	80(E),X;A	X,72a;F-16(X),S;A	S,80(E);F-4(X),S;A	S,76a;A$0,(G)(S*1);F-4(X),G;A	J,H;M	L,L;A	L,I;A	I,Q;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn17100(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:B	32(G),H;A	76a,J;A(H)(J*1),H;A	72a,J;A	J,80(G);O	E,E;A$0,E;r	H,E
A E,r0+16(FP)
T

TEXT ·Fn17163(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	J,J;A(G)(J*1),J;N$20,I;A(I)(G*1),I;A(J)(G*1),J;AT$0,I;AH	a0;O	J,J;W	a0;A$-1,E;U	aa;a0:f$1,I;A	J,L;AQ	J;A	80(E),Q;O	L,L;BF	R9B;R	R9B,X;j	I,X;O	X,X;r	J,L;A	L,J;M	E,E;A$7,I;U	a2;a1:AG	I;A	L,E;a2:F(I)(Q*1),L;F-8(L),L;A	L,L;AB	BL,(G)(L*1);F	1(E),L;B	J,S;AR$8,J;Al	J,J;W	a1;K	E,$-1;c	a8;O	X,X;W	a3;AI	R10B,J;O	J,J;BF	BL;R	BL,J;M	I,I;U	ac;a3:R	R10B,J;K	J,$128;AC	a4;A$1,J;A$255,I;U	ac;a4:c	a5;M	J,J;A$255,I;U	ac;a5:K	L,$2;AJ	a7;F-1(E),J;A	E,I;j$3,E;K	J,$3;AJ	a6;A	Q,J;n	I,Q;N$3,Q;M	X,X;M	S,S;U	ao;a6:A$1,J;M	X,X;U	aj;a7:M	J,J;U	ab;a8:O	H,H;W	a9;A$1,E;U	aa;a9:A	H,H;AB$0,(G)(H*1);A$1,E;aa:
A E,r0+24(FP)
T
ab:A	J,I;AQ	I;ac:F(E)(J*1),X;F	1(X),X;O	H,H;c	ag;A	H,S;AB	SIB,(G)(S*1);A	I,S;j$1,I;N	J,H;AT$0,L;AH	ad;N	E,H;F-1(Q),J;R(J)(G*1),J;R	R10B,L;M	L,J;N	J,I;A	H,J;AB	SIB,(G)(J*1);f$8,I;AG	Q;A	E,J;U	ae;ad:F(E)(H*1),H;F	1(H),H;A	E,J;A	L,E;ae:O	J,J;c	af;F-2(Q),J;N$-2,H;U	ai;af:A	X,E;U	aa;ag:A	X,E;U	aa;ah:f$8,I;N$-2,E;N$-2,J;N$-2,H;ai:F	1(J),L;A	L,L;R(G)(L*1),L;M	S,L;R	DIB,L;N	L,I;F	1(H),L;A	L,L;AB	SIB,(G)(L*1);A	J,L;R(G)(L*1),L;M	S,L;R	DIB,L;f$8,I;N	L,I;A	H,L;AB	SIB,(G)(L*1);K	E,$2;W	ah;A	X,E;U	aa;aj:N	Q,J;n	I,J;AG	J;U	al;ak:AG	E;u	J;al:A	J,S;R(S)(G*1),S;w	S,X;K	E,$1;W	ak;am:O	X,X;AS	R9B;R	R9B,J;A	I,E;U	ab;an:N$4,Q;A	V,I;A	S,X;A	Y,S;ao:A	Q,Y;R(Y)(G*1),Y;F-1(Q),V;A	V,V;R(V)(G*1),V;F-2(Q),Z;A	Z,Z;R(Z)(G*1),Z;F-3(Q),d;A	d,d;R(d)(G*1),d;w	d,S;w	Z,S;w	V,S;w	S,Y;F	4(X),S;A	I,V;j$-4,I;K	I,S;W	an;O	E,E;W	ap;A	V,I;A	J,Q;A	Y,X;U	am;ap:F	5(X),S;A	V,I;A	J,Q;A	S,J;A	Y,X;U	aj

TEXT ·Fn17164(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;A	80(E),I;A	I,60a;N$-16,I;A	I,80(E);F	20(L),Q;A(Q)(G*1),Q;A	H,X;A(G)(X*1),X;A(X)(G*1),X;A	I,S;A	X,(G)(S*1);O$2,Q;A$9724437,H;A$9773439,G;r	G,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17237(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+32(FP)
T
a0:A	60a,H;A	H,80(G)
A E,r0+32(FP)
T

TEXT ·Fn17169(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	J,J;A(G)(J*1),J;N$20,I;A(G)(I*1),I;B(G)(J*1),J;AT$0,I;AH	a0;Al	J,J;W	a0;A$-1,E;U	aa;a0:f$1,I;B	J,L;Az	J;A	80(E),Q;Al	L,L;BF	R9B;R	R9B,X;j	I,X;O	X,X;Av	J,L;M	E,E;A$7,J;U	a2;a1:AG	J;A	I,E;a2:F(J)(Q*1),I;F-8(I),I;A	I,I;AB	DIB,(G)(I*1);F	1(E),I;B	L,S;AR$8,L;Al	L,L;W	a1;K	E,$-1;c	a8;O	X,X;W	a3;AI	R10B,J;O	J,J;BF	BL;R	BL,J;M	L,L;U	ac;a3:R	R10B,J;K	J,$128;AC	a4;A$1,J;A$255,L;U	ac;a4:c	a5;M	J,J;A$255,L;U	ac;a5:K	I,$2;AJ	a7;F-1(E),J;A	E,L;j$3,E;K	J,$3;AJ	a6;A	Q,J;n	L,Q;N$3,Q;M	X,X;M	S,S;U	ao;a6:A$1,J;M	X,X;U	aj;a7:M	J,J;U	ab;a8:O	H,H;W	a9;A$1,E;U	aa;a9:A	H,H;AB$0,(G)(H*1);A$1,E;aa:
A E,r0+24(FP)
T
ab:A	J,L;AQ	L;ac:F(E)(J*1),X;F	1(X),X;O	H,H;c	ag;A	H,S;AB	DIB,(G)(S*1);A	L,S;j$1,L;N	J,H;AT$0,I;AH	ad;N	E,H;F-1(Q),J;R(J)(G*1),J;R	R10B,I;M	I,J;N	J,L;A	H,J;AB	DIB,(G)(J*1);f$8,L;AG	Q;A	E,J;U	ae;ad:F(E)(H*1),H;F	1(H),H;A	E,J;A	I,E;ae:O	J,J;c	af;F-2(Q),J;N$-2,H;U	ai;af:A	X,E;U	aa;ag:A	X,E;U	aa;ah:f$8,I;N$-2,E;N$-2,J;N$-2,H;A	I,L;ai:F	1(J),I;A	I,I;R(G)(I*1),I;M	S,I;R	SIB,I;N	L,I;F	1(H),L;A	L,L;AB	SIB,(G)(L*1);A	J,L;R(G)(L*1),L;M	S,L;R	DIB,L;f$8,I;N	L,I;A	H,L;AB	SIB,(G)(L*1);K	E,$2;W	ah;A	X,E;U	aa;aj:N	Q,J;n	L,J;AG	J;U	al;ak:AG	E;u	J;al:A	J,S;R(S)(G*1),S;w	S,X;K	E,$1;W	ak;am:O	X,X;AS	R9B;R	R9B,J;A	L,E;U	ab;an:N$4,Q;A	V,L;A	S,X;A	Y,S;ao:A	Q,Y;R(Y)(G*1),Y;F-1(Q),V;A	V,V;R(V)(G*1),V;F-2(Q),Z;A	Z,Z;R(Z)(G*1),Z;F-3(Q),d;A	d,d;R(d)(G*1),d;w	d,S;w	Z,S;w	V,S;w	S,Y;F	4(X),S;A	L,V;j$-4,L;K	L,S;W	an;O	E,E;W	ap;A	V,L;A	J,Q;A	Y,X;U	am;ap:F	5(X),S;A	V,L;A	J,Q;A	S,J;A	Y,X;U	aj

TEXT ·Fn17170(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;A	80(E),I;A	I,60a;N$-16,I;A	I,80(E);F	20(L),Q;A(G)(Q*1),Q;A	H,X;A(G)(X*1),X;B(G)(X*1),X;A	I,S;B	X,(G)(S*1);O$2,Q;A$9724124,H;A$9764125,G;r	G,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17237(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+32(FP)
T
a0:A	60a,H;A	H,80(G)
A E,r0+32(FP)
T

TEXT ·Fn17210(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;F-16(I),G;A	G,80(E);O	L,L;AY	a0;M	H,H;U	a1;a0:
B	E,m+0(FP)
A	I,60a;N$-4,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17211(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;B	32(G),H;A	60a,J;F-4(J),I;A(H)(I*1),H;O	E,E;Ah	H,E;A	J,I;A	E,H;B	G,E;a1:A	I,80(E);A	H,E
A E,r0+24(FP)
T
a2:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn17217(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
O	H,H;A$0,G;Ah	H,G;K	L,G;Ah	G,L;O	L,L;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
U	a2;a0:A$1,E
A E,r0+24(FP)
T
a1:F-1(I),L;B	G,E
A	l0+8(FP),J
a2:A	L,44a;A$9718121,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17213(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a4;K	E,$1;W	a3;A	44a,I;K	I,$1;W	a1;A$1,E
A E,r0+24(FP)
T
a3:M	E,E
A E,r0+24(FP)
T
a4:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn17220(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a0;B	32(E),G;A	J,I;U	a2;a0:A	H,E
A E,r0+16(FP)
T
a1:A	X,J;a2:F	44(J),Q;A(G)(Q*1),X;O	X,X;W	a1;A	H,(G)(Q*1);O	H,H;c	a3;F	48(H),Q;A	J,(G)(Q*1);a3:
B	E,m+0(FP)
A	I,60a;A$6,H;M	L,L;A	J,G;A	I,J;A	G,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17205(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a4;M	E,E
A E,r0+16(FP)
T
a4:A	60a,E
A E,r0+16(FP)
T

TEXT ·Fn17283(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$52,J;A$9119283,H;A$126,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;c	a0;B	32(G),H;F	24(E),G;B$0,(H)(G*1);F	16(E),G;B$0,(H)(G*1);F	8(E),G;B$0,(H)(G*1);A	E,G;B$0,(H)(G*1);F	48(E),G
A	l0+8(FP),J
A	J,(H)(G*1);F	44(E),G;A$8,(H)(G*1);a0:
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn17316(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(J),I;A(G)(I*1),I;O	I,I;AY	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17310(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;W	a0;M	E,E;U	a2;a0:B	32(G),G
A	l1+12(FP),H
A	l0+8(FP),J
a1:F	12(J),I;A$0,(G)(I*1);A	J,I;A(G)(I*1),I;A	H,(G)(I*1);N$4,J;O	H,H;AS	CL;R	CL,H;A	H,(G)(J*1);A$1,E;a2:
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn17369(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn17286(SB)
B	m+0(FP),E
K	40(E),$0;W	a6
A	l3+20(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn17288(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a6;O	E,E;W	a0;B	32(H),H;M	E,E;U	a2;a0:A	E,60a;A	E,J;B	H,E
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a6;O	E,E;W	a1;B	32(G),H;M	E,E;U	a2;a1:B	G,E
A	l0+8(FP),J
A	60a,H
A	l2+16(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17368(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a6;B	32(G),H;a2:
A	l3+20(FP),G
O	G,G;c	a7;F	36(G),J;A(H)(J*1),I;O	I,I;c	a3;F-1(I),G;A	G,(H)(J*1);U	a7;a3:F	24(G),J;A(H)(J*1),I;F-1(I),L;A	L,(H)(J*1);F	32(G),J;A(H)(J*1),L;F	20(G),Q;A(H)(Q*1),Q;F(Q)(I*4),I;F-4(I),I;A	I,I;A(H)(I*1),I;K	I,L;AH	aj;F	12(G),Q;A(H)(Q*1),X;A	L,S;n	I,L;A	X,Y;n	L,X;A	X,(H)(Q*1);F-1(Y),Q;j$15,Q;AT$0,L;AH	a5;AG	L;O	Q,Q;c	a4;AG	Q;U	a5;a4:F	4(G),X;A(H)(X*1),Y;N$320,Y;A(H)(Y*1),Y;A	Y,(H)(X*1);A$15,Q;a5:F	1(I),X;K	S,X;c	aj;U	ae;a6:M	E,E
A E,r0+24(FP)
T
a7:
A	l0+8(FP),G
F	4(G),J;A(H)(J*1),I;O	I,I;Ac	a8;A	G,L;A(H)(L*1),L;F(L)(I*4),L;F-4(L),L;U	ab;a8:O	I,I;W	a9;N$12,G;A$0,(H)(G*1);a9:
A E,r0+24(FP)
T
aa:AG	I;N$-4,L;ab:A	L,Q;A(H)(Q*1),Q;O	Q,Q;W	ac;K	I,$1;AY	aa;M	I,I;ac:A	I,(H)(J*1);U	a8;ad:N$-2,L;ae:O	Q,Q;W	af;F	4(G),Q;A(H)(Q*1),X;N$320,X;A(H)(X*1),X;A	X,(H)(Q*1);A$15,Q;U	ag;af:AG	Q;ag:O	Q,Q;c	ah;AG	Q;U	ai;ah:F	4(G),X;A(H)(X*1),S;N$320,S;A(H)(S*1),S;A	S,(H)(X*1);A$15,Q;ai:K	L,$2;W	ad;aj:N$40,G;A$0,(H)(G*1);A	I,(H)(J*1);U	a7

TEXT ·Fn17372(SB),$64-12
D
B m+0(FP),E
t	AL,(E);A$76,J;A$9121342,H;A$231,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;c	a0;B	32(G),H;F	68(E),G;A$0,(H)(G*1);F	16(E),G;A$0,(H)(G*1);F	8(E),G;B$0,(H)(G*1);A	E,G;B$0,(H)(G*1);F	20(E),G;F	36(E),J;A$0,(H)(J*1);F	28(E),J;B$0,(H)(J*1);A	G,G;B$0,(H)(G*1);F	40(E),G;F	56(E),J;A$0,(H)(J*1);F	48(E),J;B$0,(H)(J*1);A	G,G;B$0,(H)(G*1);F	72(E),G;A$1,(H)(G*1);F	60(E),G;B$0,(H)(G*1);a0:
A E,r0+8(FP)
T
a1:M	E,E
A E,r0+8(FP)
T

TEXT ·Fn17383(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(H),I;A(G)(I*1),G;O	G,G;W	a0;M	E,E;U	a6;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	I,52a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a5;O	E,E;c	a4;B	32(G),H
A	l0+8(FP),G
F	24(G),J;A$0,(H)(J*1);F	32(G),J;A$0,(H)(J*1);A	52a,J;A(J)(H*1),J
A	l1+12(FP),I
F	16(I),L;R(H)(L*1),L;F-1(J),Q;AT$2,L;AH	a2;F	8(I),L;A(L)(H*1),L;O	L,L;Ac	a1;A	J,48a;A	I,I;A(H)(I*1),I;M	E,E;M	X,X;U	aa;a1:M	E,E;U	a8;a2:O	J,J;W	a3;M	J,J;U	a7;a3:A	I,I;A(H)(I*1),I;F(I)(J*4),J;F-4(J),J;A	J,J;A(J)(H*1),J;A	J,I;f$16,J;s$5,Q;O	J,J;A$0,L;A$16,X;r	X,L;A	I,X;r	J,I;A	I,J;f$8,I;O	I,I;A$0,S;A$8,Y;r	Y,S;r	I,J;A	J,I;f$4,J;O	J,J;A$0,Y;A$4,V;r	V,Y;r	J,I;A	I,J;f$2,I;O	I,I;A$0,V;A$2,Z;r	Z,V;r	I,J;O	X,X;AS	SIB;R	SIB,I;w	I,Q;w	L,Q;w	S,Q;w	Y,Q;w	Q,V;K	J,$1;BA	BL;R	BL,J;N	V,J;U	a7;a4:M	E,E;U	a6;a5:M	E,E
A E,r0+16(FP)
T
a6:
A E,r0+16(FP)
T
a7:F	44(G),I;A$0,(H)(I*1);N$40,G;A	J,(H)(G*1);A$1,E;U	a6;a8:O	J,J;A$0,J;r	E,J;U	a7;a9:AG	L;N$4,I;AG	Q;A	48a,J;A	S,E;A	G,X
A	l0+8(FP),G
aa:A	I,S;A(S)(H*1),S;A	S,Y;f$16,S;O	S,S;A	Y,V;r	S,Y;A$0,S;A$16,Z;r	Z,S;A	Y,d;f$8,Y;O	Y,Y;r	Y,d;A	d,44a;A$0,Y;A$8,G;r	G,Y;f$4,d;O	d,d;A	44a,J;r	d,J;A	J,40a;A$0,d;A$4,G;r	G,d;f$2,J;O	J,J;A$0,G;A$2,Z;r	Z,G;A	40a,Z;r	J,Z;O	Q,Q;A$-1,J;r	E,J;c	ab;M	G,G;U	ac;ab:O	V,V;AS	R12B;R	R12B,V;w	V,S;w	Y,S;w	d,S;w	G,S;K	Z,$1;BA	DL;R	DL,G;N	S,G;ac:A	J,S;Aw	J;j$32,J;N	X,J;N	J,G;K	L,$1;W	a9;A	48a,J;A	G,E
A	l0+8(FP),G
U	a8

TEXT ·Fn17387(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;AF	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9122319,J;A$86,H;A$8505005,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$3,J;A$119,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+24(FP)
T
a0:
A	J,l0+8(FP)
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17388(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),H
A	l0+8(FP),G
F	4(G),J;A(J)(H*1),I;O	I,I;Ac	a2;A	G,L;A(H)(L*1),L;F(L)(I*4),L;F-4(L),L;U	a5;a1:M	E,E
A E,r0+24(FP)
T
a2:O	I,I;W	a3;N$12,G;A$0,(H)(G*1);a3:
A E,r0+24(FP)
T
a4:AG	I;N$-4,L;a5:A	L,Q;A(H)(Q*1),Q;O	Q,Q;W	a6;K	I,$1;AY	a4;M	I,I;a6:A	I,(H)(J*1);U	a2

TEXT ·Fn17389(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;AF	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9122319,J;A$155,H;A$8504981,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$3,J;A$119,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+24(FP)
T
a0:
A	J,l0+8(FP)
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17390(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),H
A	l0+8(FP),G
F	4(G),J;A(J)(H*1),I;O	I,I;Ac	a2;A	G,L;A(H)(L*1),L;F(L)(I*4),L;F-4(L),L;U	a5;a1:M	E,E
A E,r0+24(FP)
T
a2:O	I,I;W	a3;N$12,G;A$0,(H)(G*1);a3:
A E,r0+24(FP)
T
a4:AG	I;N$-4,L;a5:A	L,Q;A(H)(Q*1),Q;O	Q,Q;W	a6;K	I,$1;AY	a4;M	I,I;a6:A	I,(H)(J*1);U	a2

TEXT ·Fn1740(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;F-8(J),Q;A	Q,Q;A(Q)(G*1),Q;O	Q,Q;c	a2
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
F	8(H),X;B(X)(G*1),S;Al	S,S;W	a0;A	Q,60a;A	X,68a;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),G;A	68a,H;B(H)(G*1),S
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	60a,Q;a0:F	16(Q),X;A(G)(X*1),X;N$12,Q;A(G)(Q*1),Q;w	S,Q;F(X)(Q*4),Q;A	Q,Q;A(Q)(G*1),Q;K	Q,$-1;c	a1;F(X)(Q*1),Y;F	24(Y),Y;A	Y,Y;A(Y)(G*1),Y;N	X,Q;K	H,Y;c	a4;A	X,56a;B	S,72a;U	a6;a1:M	Q,Q;U	a4;a2:B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn13568(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a3;M	E,E
A E,r0+24(FP)
T
a3:
A E,r0+24(FP)
T
a4:O	Q,Q;c	a2;O	I,I;c	a5;F	8(I),H;A$0,(G)(H*1);A	I,H;B$0,(G)(H*1);a5:M	E,E
A E,r0+24(FP)
T
a6:F	16(Q),V;B(G)(V*1),V;l	V,S;W	a7;O	Y,Y;c	a7;F	16(Y),V;A(G)(V*1),V;F	16(H),Z;A(G)(Z*1),Z;K	Z,V;W	a7;A	Q,64a;F	20(Y),J;N$20,H;A	V,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),I;O	E,E;c	a9;B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
A	64a,Q;A	56a,X;B	72a,S;B	I,G
A	l3+20(FP),I
a7:N$12,Q;A(G)(Q*1),Q;K	Q,$-1;c	a8;F(Q)(X*1),Y;F	24(Y),Y;A	Y,Y;A(G)(Y*1),Y;N	X,Q;K	H,Y;W	a6;U	a4;a8:M	Q,Q;U	a4;a9:B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
B	I,G;A	64a,Q
A	l3+20(FP),I
U	a4

TEXT ·Fn1745(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);A J,8a;P ·gcasmFwdFn1744(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;A	E,40a;B	32(H),G;F	56(E),I;R(I)(G*1),G;O	G,G;c	a0;A	I,44a;F	48(E),J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;A	44a,I;A$0,(G)(I*1);A	40a,E
B	m+0(FP),H
a0:F-16(E),J;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn1440(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;F	8(E),L;R(L)(I*1),I;O	I,I;c	a3;A	L,44a;A	E,J;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:B	32(H),H;A	44a,G;A$0,(H)(G*1);a3:A	40a,E
A E,r0+16(FP)
T

TEXT ·Fn17461(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);O	I,I;W	a0;M	E,E;U	a2;a0:B	32(E),G;A	I,I;A(I)(G*1),I;O	I,I;W	a1;M	E,E;U	a2;a1:
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
N$20,I;A	I,52a;A(I)(G*1),J;A$9130604,H;A$171,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	52a,G;A$0,(H)(G*1)
A	l2+16(FP),G
A	G,G;A$0,(H)(G*1)
A	l1+12(FP),G
A	G,G;A$0,(H)(G*1);A$1,E;a2:
A E,r0+24(FP)
T
a3:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn17512(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;A(G)(H*1),G;O	G,G;W	a0;A$24,E;U	a2;a0:K	G,$1;W	a1;A$20,E;U	a2;a1:K	G,$5;W	a3;F	4(J),G;A(G)(H*1),J;A$36,E;a2:F	4(J),G;N(H)(G*1),E;A	E,G;A(G)(H*1),H;U	a4;a3:M	H,H;a4:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn17515(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(J),I;A(G)(I*1),I;O	I,I;c	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9120591,J;A$520,H;A$8412421,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$46,J;A$124,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a0:
A	H,l1+12(FP)
F	4(J),H;A	H,52a;A(H)(G*1),H;N$20,H;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:B	32(H),E;A	52a,H;A(H)(E*1),H;N$20,H
A	l1+12(FP),G
A	G,(E)(H*1)
T

TEXT ·Fn17597(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a0;B	32(E),I;A	J,Q;A(I)(Q*1),Q;N$36,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a4;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty2(SB),I;l	X,I;W	a3;B(G),I;M	L,L;AD$-24;P	I;AD$24
B	m+0(FP),I
K	40(I),$0;W	a1
A E,r0+16(FP)
T
a0:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9134044,J;A$254,H;A$9077791,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$14,J;A$105,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T
a3:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);AA	E,E

TEXT ·Fn17616(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;F	8(J),I;A(I)(G*1),J;A$9129746,H;A$294,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H
A	l0+8(FP),G
N$44,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G
A	l0+8(FP),I
N$4,I;A(I)(G*1),J;A$9129746,H;A$296,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9129746,H;A$297,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;a0:
T
a1:
T

TEXT ·Fn17644(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	4(J),H;A(H)(E*1),H;F	8(J),G;A(G)(E*1),I;K	I,H;Ac	a0;A	J,J;A(E)(J*1),J;F(J)(H*4),J;U	a2;a0:
T
a1:N$4,J;a2:A	J,I;A$0,(E)(I*1);u	H;A(G)(E*1),I;K	I,H;AY	a1;U	a0

TEXT ·Fn1771(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a0;O	H,H;c	a0;B	32(E),G;F	32(H),I;A(I)(G*1),I;F	32(J),L;A(L)(G*1),L;K	L,I;W	a0;F	4(H),I;A(I)(G*1),I;K	I,$9;W	a1;A$-1,E
A E,r0+16(FP)
T
a0:M	E,E
A E,r0+16(FP)
T
a1:K	H,J;c	a2;N$20,J;A(J)(G*1),J;O	J,J;W	a1;U	a0;a2:A$-1,E
A E,r0+16(FP)
T

TEXT ·Fn17757(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a4
B	E,m+0(FP)
B	32(E),Q;A	J,X;A(X)(Q*1),X;F	52(X),S;A(S)(Q*1),S;O	S,S;W	a0;N$48,X;A(X)(Q*1),Q;O	Q,Q;c	a2;U	a1;a0:A	S,Q;a1:B	64(E),I;C	Q,L;l	I,L;AC	a6;B	56(E),I;y$4,L;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty3(SB),I;l	Q,I;W	a5
A	J,l0+8(FP)
B(G),H;AD$-24;P	H;AD$24
B	m+0(FP),E
K	40(E),$0;W	a3
A	l0+8(FP),J
a2:A$24,H;A$9134136,L;A$793,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),G
K	40(G),$0;c	a4;a3:
T
a4:
T
a5:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AA	E,E

TEXT ·Fn17814(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
F	80(J),G;q	32(E),G;A(G),G;O	G,G;W	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9121321,J;A$200,H;A$8784666,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$16,J;A$111,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+32(FP)
T
a0:A	H,J;A	L,H;A	I,L;A	G,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn17366(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+32(FP)
T
a2:
A E,r0+32(FP)
T

TEXT ·Fn17815(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
F	80(J),G;q	32(E),G;A(G),G;O	G,G;W	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9121321,J;A$211,H;A$8637542,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$16,J;A$111,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+24(FP)
T
a0:A	H,J;A	L,H;A	I,Q;A	G,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn17366(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:
A E,r0+24(FP)
T

TEXT ·Fn17817(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
F	80(J),G;q	32(E),G;A(G),G;O	G,G;W	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9121321,J;A$271,H;A$8982861,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$16,J;A$111,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+24(FP)
T
a0:A	H,J;A	L,H;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17342(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:
A E,r0+24(FP)
T

TEXT ·Fn17818(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
F	80(J),G;q	32(E),G;A(G),G;O	G,G;W	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9121321,J;A$282,H;A$8983560,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$16,J;A$111,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+24(FP)
T
a0:A	H,J;A	L,H;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·Fn17369(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:
A E,r0+24(FP)
T

TEXT ·Fn17819(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
F	84(J),G;q	32(E),G;A(G),G;O	G,G;W	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9121321,J;A$293,H;A$8927037,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$16,J;A$111,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+24(FP)
T
a0:A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:O	E,E;AS	CL;R	CL,E
A E,r0+24(FP)
T

TEXT ·Fn1785(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);O	H,H;c	a0;B	32(E),G;F	8(H),Q;A(Q)(G*1),G;U	a1;a0:M	G,G;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	L,l2+16(FP)
A	L,H;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn15437(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;c	a2;B	32(G),Q;F	4(E),X;A(Q)(X*1),X;K	X,$16;c	a2;F	12(E),H;A(H)(Q*1),J;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn1767(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	E,G;a2:B	G,E
A	l0+8(FP),J
A	l1+12(FP),H
A	l2+16(FP),L
A	l3+20(FP),I
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn15420(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a4;a3:M	E,E
A E,r0+24(FP)
T
a4:
A E,r0+24(FP)
T

TEXT ·Fn17853(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a3;B	32(E),H;A	J,G;A(G)(H*1),I;F-1(I),L;A	L,(H)(G*1);K	I,$1;Ac	a0;A$1,E;U	a1;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F	4(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;A	E,52a;B	H,E
A	l0+8(FP),J
A$9125165,H;A$50,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;A	52a,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T
a3:A$1,E
A E,r0+16(FP)
T

TEXT ·Fn17895(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	H,H;W	a0;M	G,G;U	a1;a0:B	32(E),G;F	40(H),I;A(I)(G*1),G;a1:
B	E,m+0(FP)
A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn18764(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;B	32(H),G
A	l0+8(FP),I
A	I,I;A(I)(G*1),G;A	E,J;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18772(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;W	a2;B	32(G),H;U	a5;a2:A	E,J
A	l0+8(FP),H
A	l1+12(FP),L
B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17882(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a4;a3:M	E,E
A E,r0+24(FP)
T
a4:O	E,E;W	a6;B	32(G),H;a5:
A	l2+16(FP),G
N$20,G;R(H)(G*1),J;w$1,J;AB	BL,(H)(G*1);M	E,E;a6:
A E,r0+24(FP)
T

TEXT ·Fn17932(SB),$32-12
D
B m+0(FP),E
t	AL,(E);B E,(g);P ·gcasmFwdFn17915(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a3;O	E,E;W	a0;M	H,H;U	a2;a0:B	32(H),H;F	576(E),G;A(G)(H*1),G;F	580(E),J;A(J)(H*1),J;K	J,G;c	a1;F(E)(G*4),I;F	64(I),I;A	I,I;u(H)(I*1);K	J,G;a1:AS	CL;R	CL,H;a2:A	H,E
A E,r0+8(FP)
T
a3:M	E,E
A E,r0+8(FP)
T

TEXT ·Fn1796(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	72(J),I;A(I)(G*1),I;O	I,I;c	a2;F	8(I),L;R(L)(G*1),L;A	H,Q;ROLQ$60,Q;AT$2,L;AJ	a0;F	16(I),L;A(G)(L*1),L;F	12(I),X;A(X)(G*1),X;w	Q,X;F(L)(X*4),X;A	X,X;A(X)(G*1),X;K	X,$-1;W	a6;M	Q,Q;U	a5;a0:F	20(I),L;A(G)(L*1),L;l	L,Q;AC	a1;F	16(I),L;s$4,Q;N(G)(L*1),Q;F	8(Q),L;R(L)(G*1),L;O	L,L;W	a5;a1:M	H,H;U	a3;a2:
T
a3:O	H,H;c	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,L;A(L)(G*1),G;A	G,36a;A	I,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13308(SB)
B	m+0(FP),E
K	40(E),$0;W	a4
A	l0+8(FP),J
A	36a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn1799(SB)
B	m+0(FP),E
K	40(E),$0;W	a4;A	36a,J;B E,(g);A J,8a;P ·gcasmFwdFn15359(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a4:
T
a5:A	Q,H;U	a3;a6:F(X)(L*1),S;F	16(S),S;A	S,S;B(G)(S*1),S;F(X)(L*1),Y;l	S,Q;W	a7;F(X)(L*1),S;F	24(S),S;A	S,S;A(G)(S*1),S;O	S,S;c	a8;a7:F(X)(L*1),X;F	12(X),X;A	X,X;A(X)(G*1),X;K	X,$-1;W	a6;M	Q,Q;U	a5;a8:A	Y,H;U	a3

TEXT ·Fn17985(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;F	8(J),I;A(I)(G*1),I;AT$10,I;AJ	a0;F	12(J),H;A	H,52a;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn18622(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;A	52a,I;A$0,(G)(I*1)
A	l0+8(FP),J
a0:M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17980(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$24,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9121063,H;A$116,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn17990(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a1
A	J,l0+8(FP)
A	H,l1+12(FP)
B	32(E),G;F	8(J),I;A(I)(G*1),I;AT$10,I;AJ	a0;F	12(J),H;A	H,60a;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn18622(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),G;A	60a,I;A$0,(G)(I*1)
A	l0+8(FP),J
a0:M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17980(SB)
B	m+0(FP),E
K	40(E),$0;W	a2
A	l0+8(FP),J
A$24,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),E
K	40(E),$0;W	a2
A	l1+12(FP),H
A	l0+8(FP),J
a1:M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17987(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:
A E,r0+16(FP)
T

TEXT ·Fn17993(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17994(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1
A	l0+8(FP),J
O	J,J;c	a3;A	E,56a;B	32(G),I;F	8(J),L;A(L)(I*1),L;AT$10,L;AJ	a0;F	12(J),H;A	H,60a;A(H)(I*1),J;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn18622(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;A	60a,I;A$0,(G)(I*1);B	E,G
A	l0+8(FP),J
a0:B	G,E;M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17980(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$24,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:A	56a,E;a3:
A E,r0+24(FP)
T

TEXT ·Fn18057(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);A	L,Q;A(I)(Q*1),Q;R	BL,X;K	Q,X;W	a1;F	8(L),Q;N$4,L;q	I,L;C(L),L;B	64(E),X;A(I)(Q*1),I;l	X,L;AC	a4;B	56(E),Q;y$4,L;B(Q)(L*1),X;B	8(Q)(L*1),G;B	Ty8(SB),J;l	X,J;W	a3
B	E,m+0(FP)
B(G),L;A	H,J;A	I,H;P	L
B	m+0(FP),I
K	40(I),$0;c	a2
T
a1:B	E,I;a2:N$32,80(I)
T
a3:B	X,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn18110(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a2
A	J,l0+8(FP)
B	32(E),G;F	12(J),I;A(I)(G*1),I;O	I,I;c	a0;F	24(I),L;A$11357,(G)(L*1);a0:
B	E,m+0(FP)
A	I,J;A$11358,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn19451(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G
A	l0+8(FP),I
N$24,I;A(I)(G*1),J;A$9128963,H;A$700,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
N$28,J;B E,(g);A J,8a;P ·gcasmFwdFn18937(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9128963,H;A$702,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn18152(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	12(J),G;A(G)(H*1),G;O	G,G;c	a3;F	4(G),I;A(I)(H*1),I;F	16(G),L;R(L)(H*1),L;F-1(I),Q;AT$2,L;AH	a1;F	8(G),L;A(L)(H*1),L;O	L,L;Ac	a0
A	J,l0+8(FP)
A	I,8a;A	G,G;A(H)(G*1),G;M	E,E;M	X,X;U	aq;a0:M	E,E;U	ao;a1:O	I,I;W	a2;M	G,G;U	an;a2:A	G,G;A(H)(G*1),G;F(G)(I*4),G;F-4(G),G;A	G,G;A(G)(H*1),G;A	G,I;f$16,G;s$5,Q;O	G,G;A$0,L;A$16,X;r	X,L;A	I,S;r	G,I;A	I,G;f$8,I;O	I,I;A$0,Y;A$8,V;r	V,Y;r	I,G;A	G,I;f$4,G;O	G,G;A$0,Z;A$4,d;r	d,Z;r	G,I;A	I,G;f$2,I;O	I,I;A$0,d;A$2,V;r	V,d;r	I,G;O	S,S;AS	SIB;R	SIB,I;w	I,Q;w	Q,L;w	Y,L;w	Z,L;w	d,L;K	G,$1;BA	DL;R	DL,G;N	L,G;U	an;a3:F	64(J),G;A(G)(H*1),G;O	G,G;A$-1,E;r	G,E;a4:F	8(J),G;A(G)(H*1),G;O	G,G;c	a8;F	4(G),J;A(J)(H*1),J;F	16(G),I;R(I)(H*1),I;F-1(J),L;AT$2,I;AH	a6;F	8(G),I;A(I)(H*1),I;O	I,I;Ac	a5;B	H,24a;A	J,20a;A	G,G;A(H)(G*1),G;M	Q,Q;M	X,X;U	ak;a5:M	H,H;U	ai;a6:O	J,J;W	a7;M	H,H;U	a9;a7:A	G,G;A(H)(G*1),G;F(G)(J*4),G;F-4(G),G;A	G,G;A(G)(H*1),H;A	H,G;f$16,H;s$5,L;O	H,H;A$0,J;A$16,I;r	I,J;A	G,I;r	H,G;A	G,H;f$8,G;O	G,G;A$0,Q;A$8,X;r	X,Q;r	G,H;A	H,G;f$4,H;O	H,H;A$0,X;A$4,S;r	S,X;r	H,G;A	G,H;f$2,G;O	G,G;A$0,S;A$2,Y;r	Y,S;r	G,H;O	I,I;AS	DL;R	DL,G;w	G,L;w	L,J;w	Q,J;w	X,J;w	S,J;K	H,$1;BA	CL;R	CL,H;N	J,H;U	a9;a8:A$-1,E
A E,r0+16(FP)
T
a9:K	H,$15359;Ac	aa;A$256,H;U	af;aa:K	H,$7679;Ac	ab;A$192,H;U	af;ab:K	H,$3071;Ac	ac;A$128,H;U	af;ac:K	H,$2047;Ac	ad;A$112,H;U	af;ad:K	H,$1024;AF	ae;M	H,H;U	ah;ae:A$80,H;af:K	E,$-1;c	ah;K	E,$160;AF	ag;M	H,H;U	ah;ag:f$1,E;K	H,E;BG	E,H;ah:A	H,E
A E,r0+16(FP)
T
ai:O	J,J;A$0,G;r	H,G;A	G,H;U	a9;aj:AG	I;N$4,G;AG	L;A	20a,J;A	H,X;B	24a,H;ak:A	G,S;A(S)(H*1),S;A	S,Y;f$16,S;O	S,S;A	Y,V;r	S,Y;A$0,S;A$16,Z;r	Z,S;A	Y,d;f$8,Y;O	Y,Y;r	Y,d;A	d,16a;A$0,Y;A$8,J;r	J,Y;f$4,d;O	d,d;A	16a,J;r	d,J;A	J,12a;A$0,d;A$4,Z;r	Z,d;f$2,J;O	J,J;A$0,Z;A$2,H;r	H,Z;A	12a,H;r	J,H;O	L,L;A$-1,J;r	Q,J;c	al;M	H,H;U	am;al:O	V,V;AS	R8B;R	R8B,Q;w	Q,S;w	Y,S;w	d,S;w	Z,S;K	H,$1;BA	CL;R	CL,H;N	S,H;am:A	J,Q;Aw	J;j$32,J;N	X,J;N	J,H;K	I,$1;W	aj;A	20a,J;U	ai;an:A	G,E;U	a4;ao:O	I,I;A$0,G;r	E,G;U	an;ap:AG	L;N$4,G;AG	Q;A	8a,I;A	S,E;A	J,X
A	l0+8(FP),J
aq:A	G,S;A(S)(H*1),S;A	S,Y;f$16,S;O	S,S;A	Y,V;r	S,Y;A$0,S;A$16,Z;r	Z,S;A	Y,d;f$8,Y;O	Y,Y;r	Y,d;A	d,4a;A$0,Y;A$8,J;r	J,Y;f$4,d;O	d,d;A	4a,I;r	d,I;A	I,0a;A$0,d;A$4,J;r	J,d;f$2,I;O	I,I;A$0,J;A$2,Z;r	Z,J;A	0a,Z;r	I,Z;O	Q,Q;A$-1,I;r	E,I;c	ar;M	J,J;U	as;ar:O	V,V;AS	R12B;R	R12B,V;w	V,S;w	Y,S;w	d,S;w	J,S;K	Z,$1;BA	BL;R	BL,J;N	S,J;as:A	I,S;Aw	I;j$32,I;N	X,I;N	I,J;K	L,$1;W	ap;A	8a,I;A	J,E
A	l0+8(FP),J
U	ao

TEXT ·Fn18189(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	12(J),I;A	I,60a;A(I)(G*1),I;A	I,48a;N$8,I;F	12(H),L;A	L,56a;A(L)(G*1),L;A	L,44a;N$8,L;F	8(J),Q;A	I,I;A(I)(G*1),J;A	L,I;A(I)(G*1),H;A(Q)(G*1),G;A	G,52a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17326(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;O	E,E;c	a0;M	G,G;U	a3;a0:A	48a,L;N$16,L;A(L)(I*1),J;A	44a,L;N$16,L;A(L)(I*1),H;B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17326(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;O	E,E;c	a1;M	G,G;U	a3;a1:A	52a,L;K	L,$24179644;c	a2;A$1,G;U	a3;a2:A	48a,L;N$12,L;A(L)(I*1),J;A	44a,L;N$12,L;A(L)(I*1),H;B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17326(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;O	E,E;AV	DL;R	DL,G;a3:O	G,G;c	a7;A	56a,H;A(I)(H*1),H;N$68,H;A(I)(H*1),H;A	60a,G;A(I)(G*1),G;N$68,G;A(I)(G*1),G;O	G,G;A$0,J;r	H,J;O	J,J;c	a5;F	12(H),J;A(I)(J*1),J;F	12(G),L;A(I)(L*1),L;O	J,J;A$1,Q;A$-1,X;r	X,Q;K	L,J;W	a9;F	4(H),L;A(I)(L*1),L;F	4(G),S;A(I)(S*1),S;K	S,L;At	a9;O	J,J;A$1,J;r	J,X;K	S,L;AY	aa;O	L,L;Ac	a4;A	H,H;A(I)(H*1),H;A	G,G;A(I)(G*1),G;F(H)(L*4),H;F-4(H),H;F(G)(L*4),G;F-4(G),G;F	1(L),J;U	ac;a4:M	H,H;U	a8;a5:O	H,H;c	a6;A$-1,H;U	a8;a6:O	G,G;AS	CL;R	CL,H;U	a8;a7:M	E,E
A E,r0+16(FP)
T
a8:O	H,H;AV	CL;R	CL,E
A E,r0+16(FP)
T
a9:A	Q,H;U	a8;aa:A	X,Q;U	a9;ab:N$-4,H;N$-4,G;ac:A	H,L;A(I)(L*1),L;A	G,S;A(I)(S*1),S;K	S,L;AJ	a9;AN	aa;AG	J;K	J,$2;AF	ab;M	H,H;U	a8

TEXT ·Fn18205(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	12(J),I;A(I)(G*1),J;F	68(J),I;A(I)(G*1),H;O	H,H;W	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9128737,J;A$433,H;A$8810416,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$5,J;A$125,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+16(FP)
T
a0:B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18135(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:
A E,r0+16(FP)
T

TEXT ·Fn18237(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);O	J,J;c	a2;K	J,$2;c	a0;A$1,E;U	a1;a0:B	32(E),G;A	H,H;B	H,40a;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn18226(SB)
B	m+0(FP),H
K	40(H),$0;W	a3;B	32(H),H;B	40a,G;A$0,(H)(G*1);A$2,E;a1:
A E,r0+24(FP)
T
a2:
A	H,l1+12(FP)
M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn18225(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a4;a3:M	E,E
A E,r0+24(FP)
T
a4:B	32(H),H
A	l1+12(FP),G
A	G,G;A	E,(H)(G*1);O	E,E;A$0,E;A$2,H;r	H,E
A E,r0+24(FP)
T

TEXT ·Fn18265(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F	12(H),G;q	32(E),G;A(G),G;O	G,G;W	a0;M	H,H;U	a1;a0:
A	J,l0+8(FP)
A	G,J;A$135,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18239(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a3
A	l0+8(FP),J
A	E,H;B	G,E;a1:A	H,60a;A	H,L;A$116,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18579(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a4;B	G,E;A	60a,J;B E,(g);A J,8a;P ·gcasmFwdFn18226(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:M	E,E;a4:
A E,r0+16(FP)
T

TEXT ·Fn18290(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	12(J),I;A(I)(G*1),I;N$8,I;A(I)(G*1),J;O	J,J;W	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$9128758,J;A$447,H;A$8810223,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$16,J;A$124,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+16(FP)
T
a0:M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17633(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:
A E,r0+16(FP)
T

TEXT ·Fn1833(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
F	48(J),H;q	32(E),H;A(H),J;A	J,36a;N$-80,J;B E,(g);A J,8a;P ·gcasmFwdFn1813(SB)
B	m+0(FP),H
K	40(H),$0;W	a3;B	32(H),E
A	l0+8(FP),H
F	80(H),G;A	36a,J;F-60(J),I;F-72(J),L;R(L)(E*1),Q;A(G)(E*1),G;A(I)(E*1),I;AT$2,Q;AH	a1;K	I,G;AN	a0;A	G,Q;U	a7;a0:F-64(J),Q;A	G,X;s$4,X;N(E)(Q*1),X;F	8(X),Q;A	G,X;U	aq;a1:K	I,G;AN	a2;A	G,Q;U	a7;a2:F-64(J),Q;A	G,X;s$5,X;N(E)(Q*1),X;F	8(X),Q;A	G,X;U	a5;a3:
T
a4:N$32,Q;a5:A	Q,S;R(S)(E*1),S;O	S,S;W	a6;u	G;K	I,G;W	a4;U	ao;a6:A	X,Q;a7:N$80,H;K	G,Q;W	a9;A	H,H;A(L)(E*1),G;A(E)(H*1),L;AT$2,G;AH	a8;K	L,I;AH	aa;F-64(J),Q;A	L,X;s$4,X;N(E)(Q*1),X;F	8(X),Q;U	an;a8:K	L,I;AH	aa;F-64(J),Q;A	L,X;s$5,X;N(E)(Q*1),X;F	8(X),Q;U	ac;a9:A	H,H;A	G,(E)(H*1)
T
aa:
T
ab:N$32,Q;ac:A	Q,X;R(X)(E*1),X;O	X,X;W	ad;u	L;K	I,L;W	ab;U	aa;ad:K	L,I;AH	aa;F-1(I),Q;AT$2,G;AH	ae;K	L,Q;c	af;A	L,G;s$4,L;N$-64,J;N(E)(J*1),L;F	24(L),J;u	G;U	ak;ae:K	L,Q;c	af;F-64(J),G;A	L,J;s$5,L;N(E)(G*1),L;F	40(L),G;u	J;U	ah;af:A	I,(E)(H*1);U	aa;ag:N$32,G;ah:A	G,L;R(L)(E*1),L;O	L,L;W	ai;u	J;K	I,J;W	ag;U	af;ai:A	J,I;U	af;aj:N$16,J;ak:A	J,L;R(L)(E*1),L;O	L,L;W	al;u	G;K	I,G;W	aj;U	af;al:A	G,I;U	af;am:N$16,Q;an:A	Q,X;R(X)(E*1),X;O	X,X;W	ad;u	L;K	I,L;W	am;U	aa;ao:A	X,Q;A	I,G;U	a7;ap:N$16,Q;aq:A	Q,S;R(S)(E*1),S;O	S,S;W	ar;u	G;K	I,G;W	ap;U	ao;ar:A	X,Q;U	a7

TEXT ·Fn18403(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	80(E),Q;A	96(E),X;A	Q,S;n	X,Q;B	32(E),X;K	Q,$65536;AF	a0;P Hp18(SB);U	a6;a0:F-32(S),Q;A	Q,80(E);O	J,J;W	a1;M	H,H;U	a2;a1:F	4(J),Q;A	J,S;A(S)(X*1),S;N$36,S;q	X,S;C(S),S;B	64(E),Y;A(Q)(X*1),J;l	Y,S;AC	a5;B	56(E),Q;y$4,S;B(Q)(S*1),X;B	8(Q)(S*1),G;B	Ty12(SB),Q;l	X,Q;W	a4
B	E,m+0(FP)
B(G),Q;P	Q
B	m+0(FP),Q
K	40(Q),$0;W	a3;A	E,H;B	Q,E;a2:N$32,80(E);A	H,E
A E,r0+24(FP)
T
a3:M	E,E
A E,r0+24(FP)
T
a4:B	X,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn18404(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);A	J,L;A(L)(I*1),L;N$60,L;A(L)(I*1),L;O	L,L;W	a1;A$1,H;U	a2;a1:F	4(J),Q;B	64(E),X;C	L,L;A(Q)(I*1),J;l	X,L;AC	a5;B	56(E),I;y$4,L;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn18408(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a8;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	44(J),L;A(L)(I*1),L;O	L,L;W	a1;M	H,H;U	a4;a1:A	J,Q;A(Q)(I*1),Q;O	Q,Q;W	a2;M	I,I;U	a3;a2:N$108,Q;A(Q)(I*1),I;a3:B	64(E),Q;C	L,L;l	Q,L;AC	a7;B	56(E),Q;y$4,L;B(Q)(L*1),X;B	8(Q)(L*1),G;B	Ty4(SB),J;l	X,J;W	a6
B	E,m+0(FP)
B(G),L;M	J,J;A	I,H;P	L
B	m+0(FP),I
K	40(I),$0;W	a5;A	E,H;B	I,E;a4:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a5:M	E,E
A E,r0+16(FP)
T
a6:B	X,E;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:AA	E,E;U	a8

TEXT ·Fn18409(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a8;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	48(J),L;A(L)(I*1),L;O	L,L;W	a1;M	H,H;U	a4;a1:A	J,Q;A(Q)(I*1),Q;O	Q,Q;W	a2;M	I,I;U	a3;a2:N$108,Q;A(Q)(I*1),I;a3:B	64(E),Q;C	L,L;l	Q,L;AC	a7;B	56(E),Q;y$4,L;B(Q)(L*1),X;B	8(Q)(L*1),G;B	Ty4(SB),J;l	X,J;W	a6
B	E,m+0(FP)
B(G),L;M	J,J;A	I,H;P	L
B	m+0(FP),I
K	40(I),$0;W	a5;A	E,H;B	I,E;a4:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a5:M	E,E
A E,r0+16(FP)
T
a6:B	X,E;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:AA	E,E;U	a8

TEXT ·Fn18426(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	48(J),L;A(L)(I*1),L;O	L,L;W	a1;M	H,H;U	a2;a1:F	52(J),Q;N$96,L;q	I,L;C(L),L;B	64(E),X;A(Q)(I*1),J;l	X,L;AC	a5;B	56(E),I;y$4,L;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn18445(SB),$32-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),X;A	96(E),S;A	X,Y;n	S,X;K	X,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),X;F-32(Y),S;A	S,80(E);F	120(J),S;A(X)(S*1),X;O	X,X;W	a1;M	H,H;U	a2;a1:B	64(E),S;C	X,X;l	S,X;AC	a5;B	56(E),S;y$4,X;B(S)(X*1),Y;B	8(S)(X*1),G;B	Ty12(SB),J;l	Y,J;W	a4
B	E,m+0(FP)
B(G),X;A	H,J;A	L,H;A	I,L;A	Q,I;P	X
B	m+0(FP),Q
K	40(Q),$0;W	a3;A	E,H;B	Q,E;a2:N$32,80(E);A	H,E
A E,r0+32(FP)
T
a3:M	E,E
A E,r0+32(FP)
T
a4:B	Y,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn18465(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);A	J,L;A(L)(I*1),L;N$64,L;A(L)(I*1),L;O	L,L;W	a1;A$1,H;U	a2;a1:F	4(J),Q;B	64(E),X;C	L,L;A(Q)(I*1),J;l	X,L;AC	a5;B	56(E),I;y$4,L;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn18471(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a8;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	52(J),L;A(L)(I*1),L;O	L,L;W	a1;M	H,H;U	a4;a1:A	J,Q;A(Q)(I*1),Q;O	Q,Q;W	a2;M	I,I;U	a3;a2:N$108,Q;A(Q)(I*1),I;a3:B	64(E),Q;C	L,L;l	Q,L;AC	a7;B	56(E),Q;y$4,L;B(Q)(L*1),X;B	8(Q)(L*1),G;B	Ty4(SB),J;l	X,J;W	a6
B	E,m+0(FP)
B(G),L;M	J,J;A	I,H;P	L
B	m+0(FP),I
K	40(I),$0;W	a5;A	E,H;B	I,E;a4:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a5:M	E,E
A E,r0+16(FP)
T
a6:B	X,E;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:AA	E,E;U	a8

TEXT ·Fn18491(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
A	J,H;q	32(E),H;A(H),H;K	H,$6;c	a0;K	H,$912;W	a1;a0:B E,(g);A J,8a;P ·gcasmFwdFn18580(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2
A E,r0+16(FP)
T
a1:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$9119184,J;A$43,H;A$8481675,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$6,J;A$127,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn1853(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,I;A(I)(G*1),I;O	I,I;c	a2
A	J,l0+8(FP)
A	H,l1+12(FP)
A	I,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15573(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;AF	a0;A$-1,E;U	a4;a0:B	G,E
A	l0+8(FP),J
A$1,H;A$9362624,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn15539(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;AF	a1;A$-1,E;U	a4;a1:B	32(G),I;B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
B	I,G;a2:F	4(H),I;A(I)(G*1),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15573(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a4;a3:M	E,E
A E,r0+16(FP)
T
a4:
A E,r0+16(FP)
T

TEXT ·Fn18569(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;W	a0;M	E,E;U	a3;a0:
B	E,m+0(FP)
B	32(E),I;F	48(J),L;A(I)(L*1),L;O	L,L;W	a4;F	8(J),L;A(L)(I*1),L;O	L,L;W	a1;M	E,E;U	a3;a1:N$68,L;A(L)(I*1),I;O	I,I;W	a2;M	E,E;U	a3;a2:B	64(E),L;C	I,I;l	L,I;AC	a8;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a7;B(G),H;AD$-24;P	H;AD$24
B	m+0(FP),H
K	40(H),$0;W	a5;a3:
A E,r0+16(FP)
T
a4:A$4,H;B E,(g);A J,8a;A H,12a;P ·Fn18426(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a6;a5:M	E,E
A E,r0+16(FP)
T
a6:O	E,E;AV	CL;R	CL,E
A E,r0+16(FP)
T
a7:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);AA	E,E

TEXT ·Fn18662(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;W	a0;M	E,E;U	a2;a0:O	H,H;W	a1;M	E,E;U	a2;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	32(E),G;F	16(H),Q;A(Q)(G*1),Q;F	20(H),X;A(X)(G*1),L;F	24(H),X;A(X)(G*1),I;A	Q,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18669(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H
A	l0+8(FP),G
F	28(G),J;A$0,(H)(J*1)
A	l1+12(FP),J
N$12,J;A(J)(H*1),J;N$52,G;A	J,(H)(G*1);A$1,E;a2:
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn18678(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	J,I;A(I)(G*1),I;A	H,Q;A(Q)(G*1),Q;O	Q,Q;A$0,X;r	I,X;O	X,X;W	a1;O	I,I;c	a0;A$-1,I;U	a9;a0:O	Q,Q;AS	SIB;R	SIB,I;U	a9;a1:F	12(I),X;A(X)(G*1),X;F	12(Q),S;A(S)(G*1),S;O	X,X;A$1,Y;A$-1,V;r	V,Y;K	S,X;c	a2;A$1,X;A	Y,V;U	a8;a2:F	4(I),S;A(S)(G*1),S;F	4(Q),Z;A(Z)(G*1),Z;K	Z,S;AF	a3;A$1,X;A	Y,V;U	a8;a3:O	X,X;A$1,X;r	X,V;K	Z,S;AY	a8;O	S,S;AY	a4;M	I,I;U	a9;a4:A	I,I;A(I)(G*1),I;A	Q,Q;A(Q)(G*1),Q;F(I)(S*4),I;F-4(I),I;F(Q)(S*4),Q;F-4(Q),Q;u	S;U	a6;a5:N$-4,I;N$-4,Q;a6:A	I,Z;A(Z)(G*1),Z;A	Q,d;A(d)(G*1),d;K	d,Z;AJ	a7;AN	a8;AG	S;K	S,$2;AF	a5;M	I,I;U	a9;a7:A	Y,V;a8:A	V,I;a9:O	I,I;W	af;F	8(J),I;A(I)(G*1),I;F	8(H),Q;A(Q)(G*1),Q;O	Q,Q;A$0,X;r	I,X;O	X,X;W	ab;O	I,I;c	aa;A$-1,I;U	al;aa:O	Q,Q;AS	SIB;R	SIB,I;U	al;ab:F	12(I),X;A(X)(G*1),X;F	12(Q),S;A(S)(G*1),S;O	X,X;A$1,Y;A$-1,V;r	V,Y;K	S,X;c	ac;A$1,X;A	Y,V;U	ak;ac:F	4(I),S;A(S)(G*1),S;F	4(Q),Z;A(Z)(G*1),Z;K	Z,S;AF	ad;A$1,X;A	Y,V;U	ak;ad:O	X,X;A$1,X;r	X,V;K	Z,S;AY	ak;O	S,S;AY	ae;M	I,I;U	al;ae:A	I,I;A(I)(G*1),I;A	Q,Q;A(Q)(G*1),Q;F(I)(S*4),I;F-4(I),I;F(Q)(S*4),Q;F-4(Q),Q;u	S;U	ai;af:M	E,E;ag:
A E,r0+24(FP)
T
ah:N$-4,I;N$-4,Q;ai:A	I,Z;A(Z)(G*1),Z;A	Q,d;A(d)(G*1),d;K	d,Z;AJ	aj;AN	ak;AG	S;K	S,$2;AF	ah;M	I,I;U	al;aj:A	Y,V;ak:A	V,I;al:O	I,I;W	aq;O	L,L;W	ap;N$4,J;A(J)(G*1),J;N$4,H;A(H)(G*1),H;O	H,H;A$0,I;r	J,I;O	I,I;c	an;F	12(J),I;A(I)(G*1),I;F	12(H),L;A(L)(G*1),L;O	I,I;A$1,Q;A$-1,X;r	X,Q;K	L,I;W	as;F	4(J),L;A(L)(G*1),L;F	4(H),S;A(S)(G*1),S;K	S,L;At	as;O	I,I;A$1,I;r	I,X;K	S,L;AY	at;O	L,L;Ac	am;A	J,J;A(J)(G*1),J;A	H,H;A(H)(G*1),H;F(J)(L*4),J;F-4(J),J;F(H)(L*4),H;F-4(H),H;F	1(L),I;U	av;am:M	H,H;U	ar;an:O	J,J;c	ao;A$-1,H;U	ar;ao:O	H,H;AS	CL;R	CL,H;U	ar;ap:A$1,E;U	ag;aq:M	E,E;U	ag;ar:O	H,H;AV	CL;R	CL,E;U	ag;as:A	Q,H;U	ar;at:A	X,Q;U	as;au:N$-4,J;N$-4,H;av:A	J,L;A(L)(G*1),L;A	H,S;A(S)(G*1),S;K	S,L;AJ	as;AN	at;AG	I;K	I,$2;AF	au;M	H,H;U	ar

TEXT ·Fn18703(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);F-1(J),H;k	H,H;K	H,$3;AJ	a2
B	E,m+0(FP)
B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$9127827,J;A$210,H;A$9020967,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$57,J;A$232,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T
a2:B	32(E),G;B	·_consts+1296(SB),J;F(J)(H*4),H;A	H,H;A(G)(H*1),E
A E,r0+16(FP)
T

TEXT ·Fn18724(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	J,J;y$10,J;B	J,G;AR$32,G;Al	G,G;c	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$8835436,J;A$44,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A$15,J;A$127,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;M	E,E
A E,r0+16(FP)
T
a0:A$8835436,H;A$44,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:
A E,r0+16(FP)
T

TEXT ·Fn18744(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
A	J,G;q	32(E),G;A(G),J;O	J,J;c	a3
B	E,m+0(FP)
A	J,60a;A$58,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E;A	E,G
B	m+0(FP),I
q	32(I),G;R(G),G;K	G,$58;A$0,G;Ag	E,G;O	G,G;c	a0;A	60a,J;n	J,G;U	a1;a0:B	I,E;A	60a,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;A	60a,J
B	m+0(FP),I
A	E,G;a1:B	I,E;A	G,H;A$9126246,L;A$197,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18841(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;M	E,E
A E,r0+16(FP)
T
a2:
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn18791(SB),$48-8
D
B m+0(FP),E
B	32(E),H;B	·_consts+1304(SB),G;R(H)(G*1),I;O	I,I;c	a0;M	J,J;U	ab;a0:M	G,G;U	a2;a1:u	G;a2:B	·_consts+1304(SB),I;N	G,I;R(H)(I*1),I;O	I,I;c	a3;K	G,$511;W	a1;A$9114570,J;U	a6;a3:K	G,$511;c	a4;M	J,J;U	a8;a4:A$28161887,G;A$9114570,J;a5:A	G,G;AB$0,(H)(G*1);a6:B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),H;q	·_consts+1312(SB),H;A$28161376,(H)
T
a7:A	L,G;A	I,J;a8:B	·_consts+1328(SB),I;N	J,I;R(H)(I*1),I;F(J)(G*1),L;F	28161376(L),L;O	I,I;c	a9;A	L,L;AB	SIB,(H)(L*1);F	1(J),I;A	G,L;Aw	G;N$512,G;K	G,I;W	a7;F	9114571(J),I;F(J)(L*1),G;F	28161377(G),G;A	I,J;U	a5;a9:N$9114570,J;A	L,G;U	a5;aa:u	J;ab:F(J)(G*1),I;R(I)(H*1),I;O	I,I;c	ac;K	J,$511;W	aa;A$9718121,J;U	af;ac:K	J,$511;c	ad;M	G,G;U	ah;ad:A$28161887,G;A$9718121,J;ae:A	G,G;AB$0,(H)(G*1);af:B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),E
B	32(E),H;U	a0;ag:A	L,J;A	I,G;ah:B	·_consts+1320(SB),I;N	G,I;R(I)(H*1),I;F(G)(J*1),L;F	28161376(L),L;O	I,I;c	ai;A	L,L;AB	SIB,(H)(L*1);F	1(G),I;A	J,L;Aw	J;F	512(J),Q;K	Q,I;W	ag;F	9718122(G),J;F(G)(L*1),G;F	28161377(G),G;U	ae;ai:F	9718121(G),J;A	L,G;U	ae

TEXT ·Fn18838(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;O	J,J;c	a0;A	J,G;A(G)(H*1),I;O	I,I;c	a0
B	E,m+0(FP)
B	G,56a;A	I,G;A(G)(H*1),G;A	G,52a;A	G,I;A(I)(H*1),I;A	I,48a;N$16,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);A	52a,H;N$32,H
B	m+0(FP),E
q	32(E),H;A(H),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	52a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	48a,J;B E,(g);A J,8a;P ·gcasmFwdFn14042(SB);C 16a,E;A	E,44a
B	m+0(FP),E
B	32(E),H;B	56a,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);A	44a,H;K	H,$-1;c	a2;O	H,H;c	a1
B	m+0(FP),E
B	32(E),H;a0:q	·_consts+1176(SB),H;A$28,(H);a1:
T
a2:
T

TEXT ·Fn18842(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	H,H;c	a0;B	32(E),G;A	J,E;A	H,I;U	a3;a0:A	J,E;a1:n	E,J;A	J,E
A E,r0+16(FP)
T
a2:AG	H;u	J;a3:A	J,L;R(G)(L*1),L;O	L,L;c	a1;K	H,$1;W	a2;F(I)(E*1),J;U	a1

TEXT ·Fn18866(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,I;A$0,(G)(I*1);F	4(J),I;B$0,(G)(I*1);F	12(J),I;B$-4294967296,Q;B	Q,(G)(I*1);F	24(J),I;R(G)(I*1),Q;w$1,Q;AB	R8B,(G)(I*1);A$20,J;A$9122434,H;A$110,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:B	32(G),H
A	l0+8(FP),G
N$20,G;A	E,(H)(G*1);O	E,E;AS	CL;R	CL,E
A E,r0+16(FP)
T

TEXT ·Fn18868(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	20(J),I;A(I)(G*1),H;O	H,H;W	a0;M	E,E;U	a5;a0:A	H,Q;A(G)(Q*1),G;O	G,G;c	a1;M	E,E;U	a5;a1:
B	E,m+0(FP)
A	I,60a;A$1,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18858(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;W	a2;M	E,E;U	a5;a2:B	32(G),I;A	60a,Q;A(Q)(I*1),J;B	G,E;A$9122434,H;A$360,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a4;a3:M	E,E
A E,r0+16(FP)
T
a4:B	32(G),H;A	60a,G;A$0,(H)(G*1);A$1,E;a5:
A E,r0+16(FP)
T

TEXT ·Fn18877(SB),$72-12
D
B m+0(FP),E
t	AL,(E);A$12,J;A$9132556,H;A$93,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;c	a2;A	E,60a;B	G,E;B E,(g);P ·gcasmFwdFn19435(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G;O	E,E;c	a0;F	24(E),I;A$11647,(G)(I*1);a0:A	60a,J;F	8(J),I;A	E,(G)(I*1);O	E,E;W	a3;B	H,E;A$9132556,H;A$98,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+8(FP)
T
a2:M	E,E
A E,r0+8(FP)
T
a3:A	J,E
A E,r0+8(FP)
T

TEXT ·Fn18893(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a2;O	H,H;c	a2;B	32(E),G;A	J,I;A(I)(G*1),G;O	G,G;c	a2
B	E,m+0(FP)
A	H,l1+12(FP)
U	a1;a0:
A	l1+12(FP),H
A	I,J;a1:A	J,44a;A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E;O	E,E;c	a3
B	m+0(FP),E
B	32(E),G;A	44a,I;N$20,I;A	I,L;A(L)(G*1),G;O	G,G;W	a0;a2:M	E,E
A E,r0+16(FP)
T
a3:A	44a,E
A E,r0+16(FP)
T

TEXT ·Fn18987(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);A	H,G;f$23,G;O	H,H;A$2,Q;Ad	Q,G;O	G,G;c	a0;O	H,H;A$8388607,Q;A$2147483647,X;Ad	X,Q;j	Q,H;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17931(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a0:B	32(E),G;F	48(J),Q;A(G)(Q*1),J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17931(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn19007(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	H,H;W	a2;B	32(E),G;F	8(J),I;A(G)(I*1),L;u	L;A	L,(G)(I*1);F	104(J),I;R(G)(I*1),G;AT$0,G;AH	a1
A	J,l0+8(FP)
A	L,60a;M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18952(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;c	a0;A	60a,L;U	a1;a0:B	G,E
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn18963(SB)
B	m+0(FP),H
K	40(H),$0;W	a3;M	L,L;a1:A	L,E
A E,r0+16(FP)
T
a2:A$1,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18973(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a4;a3:M	E,E
A E,r0+16(FP)
T
a4:
A E,r0+16(FP)
T

TEXT ·Fn19008(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
O	H,H;c	a3;O	J,J;W	a0;M	E,E;U	a6;a0:
A	J,l0+8(FP)
A$1,H;A	H,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18961(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a4;O	E,E;AF	a1;M	E,E;U	a6;a1:c	a2;A$1,E;U	a6;a2:B	G,E
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn18962(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a4
A E,r0+16(FP)
T
a3:B E,(g);A J,8a;P ·gcasmFwdFn18963(SB)
B	m+0(FP),H
K	40(H),$0;c	a5;a4:M	E,E
A E,r0+16(FP)
T
a5:A$1,E;a6:
A E,r0+16(FP)
T

TEXT ·Fn19045(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	80(E),I;A	I,52a;F-16(I),Q;A	Q,80(E);F-4(I),Q;A	L,(G)(Q*1);F-8(I),Q;A	H,(G)(Q*1);F-12(I),Q;A	J,(G)(Q*1);B	·_consts+1336(SB),Q;A(G)(Q*1),J;N$-12,I;A$11729,H;A$11730,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18718(SB)
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:A	52a,E;A	E,80(G)
T

TEXT ·Fn19046(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);A	J,L;A(I)(L*1),L;A	H,Q;A(I)(Q*1),Q;K	Q,L;W	a1;F	8(H),L;F	4(H),Q;q	I,Q;C(Q),Q;B	64(E),X;A(L)(I*1),H;l	X,Q;AC	a4;B	56(E),I;y$4,Q;B(I)(Q*1),L;B	8(I)(Q*1),G;B	Ty8(SB),I;l	L,I;W	a3
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;c	a2
T
a1:B	E,I;a2:N$32,80(I)
T
a3:B	L,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn1911(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
K	J,$8;AJ	a0;F-1(J),H;A	H,G;f$1,H;w	G,H;A	H,G;f$2,H;w	G,H;A	H,G;f$4,H;w	G,H;A	H,G;f$8,H;w	G,H;A	H,G;f$16,H;w	G,H;u	H;U	a1;a0:A$8,H;a1:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn1913(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	G,56a;N$-16,G;A	G,60a;A	G,80(E);A	H,L;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13684(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;W	a3;B	32(G),I;A	56a,L;F-8(L),Q;R(I)(Q*1),Q;K	Q,$4;W	a0;A	60a,H;A	H,H;B(I)(H*1),H;U	a4;a0:B	G,E;A	60a,J;M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:A	56a,L;B	E,H;U	a4;a3:A	56a,L;M	H,H;a4:A	L,80(G);A	H,E
A E,r0+16(FP)
T

TEXT ·Fn19190(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A$4,J;B E,(g);A J,8a;P ·gcasmFwdFn17054(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;O	E,E;W	a0;M	E,E;U	a4;a0:A	E,60a;A	E,J
A	l2+16(FP),L
B	H,E
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17049(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a1;B	G,E
A	l0+8(FP),J
A$51,H;A$4,L;A	60a,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn19197(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a1;A$1,E;U	a4;a1:B	G,E;A	60a,J;B E,(g);A J,8a;P ·gcasmFwdFn17052(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:M	E,E
A E,r0+24(FP)
T
a3:M	E,E;a4:
A E,r0+24(FP)
T

TEXT ·Fn19204(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;W	a0;M	H,H;U	a6;a0:B	32(E),H;F	20(J),G;A(H)(G*1),I;O	I,I;W	a1;M	H,H;U	a6;a1:
B	E,m+0(FP)
A	G,44a;F	16(J),G;A	G,40a;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19065(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),G;K	E,$22;c	a5;A	40a,I;A(I)(G*1),J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn19065(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:K	E,$24;c	a4;M	H,H;U	a6;a4:B	32(H),G;a5:A	44a,H;A(G)(H*1),H;N$16,H;A(H)(G*1),H;a6:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn19220(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:F-32(Q),I;A	I,80(E);O	J,J;c	a2;F	8(J),I;F	16(J),Q;q	L,Q;C(Q),Q;B	64(E),X;A(L)(I*1),I;l	X,Q;AC	a5;B	56(E),L;y$4,Q;B(L)(Q*1),X;B	8(L)(Q*1),G;B	Ty3(SB),L;l	X,L;W	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B(G),H;A	I,J;AD$-24;P	H;AD$24
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9118368,H;A$232,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a1:
T
a2:B	E,G;a3:N$32,80(G)
T
a4:B	X,E;B	L,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn19221(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:F-32(Q),I;A	I,80(E);O	J,J;c	a2;F	8(J),I;F	16(J),Q;q	L,Q;C(Q),Q;B	64(E),X;A(L)(I*1),I;l	X,Q;AC	a5;B	56(E),L;y$4,Q;B(L)(Q*1),X;B	8(L)(Q*1),G;B	Ty3(SB),L;l	X,L;W	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B(G),H;A	I,J;AD$-24;P	H;AD$24
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9118368,H;A$224,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a1:
T
a2:B	E,G;a3:N$32,80(G)
T
a4:B	X,E;B	L,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn19234(SB),$64-24
D
B m+0(FP),E
B l0+8(FP),J
C l1+16(FP),H
C l2+20(FP),L
B	32(E),G;F	8(H),Q;A	Q,52a;A(Q)(G*1),Q;F	48(Q),X;A	L,S;A(G)(X*1),Y;A	Y,48a;A	Q,(G)(S*1);A$0,(G)(X*1);A(S)(G*1),J;A$11839,H;A	L,I;A$11840,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18718(SB)
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:B	32(G),E;A	52a,H;A(E)(H*1),H;N$48,H;A	48a,G;A	G,(E)(H*1)
T

TEXT ·Fn1932(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
C l2+24(FP),L
t	AL,(E);Al	H,H;AF	a0;M	H,H;U	a2;a0:B	32(E),G;F	32(J),I;B(G)(I*1),I;l	I,H;AY	a1;M	H,H;U	a2;a1:
B	E,m+0(FP)
A	J,I;F	8(J),Q;B(Q)(G*1),Q;F	16(J),X;B(X)(G*1),X;AO-1(Q),J;AO(H)(X*1),Q;BC	Q,J;s$4,J;N(G)(I*1),J;A	L,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn1915(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;AS	CL;R	CL,H;a2:A	H,E
A E,r0+32(FP)
T
a3:M	E,E
A E,r0+32(FP)
T

TEXT ·Fn19352(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
F	4(J),G;q	32(E),G;A(G),H;A$24342612,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17040(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;c	a3;B	32(G),H;F	4(E),I;A(H)(I*1),J;O	J,J;c	a2;A	E,44a;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn17149(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;B	32(H),G;A	44a,J;F	16(J),I;A	E,(G)(I*1);O	E,E;W	a1;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn19337(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a0:M	E,E
A E,r0+16(FP)
T
a1:A	J,E
A E,r0+16(FP)
T
a2:
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn19357(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;A	J,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H
A	l0+8(FP),G
N$4,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H
A	l0+8(FP),G
N$8,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H
A	l0+8(FP),G
N$12,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H
A	l0+8(FP),G
N$36,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9132351,H;A$88,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;a0:
T
a1:
T

TEXT ·Fn19377(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;N$72,J;A(J)(G*1),I;O	I,I;W	a0;A$-1,I;U	a1;a0:A	I,I;A(G)(I*1),I;a1:O	I,I;Ac	a2;M	E,E;U	a4;a2:M	E,E
A E,r0+16(FP)
T
a3:N$4,H;A	L,E;a4:A(J)(G*1),L;O	L,L;W	a5;M	L,L;U	a8;a5:O	E,E;AF	a6;M	L,L;U	a8;a6:A	L,Q;A(G)(Q*1),Q;K	Q,E;AY	a7;M	L,L;U	a8;a7:N$4,L;A(L)(G*1),L;F(L)(E*4),L;A	L,L;A(L)(G*1),L;a8:A	L,L;A(L)(G*1),L;A	H,Q;A	L,(G)(Q*1);F	1(E),L;K	I,L;W	a3;A$1,E
A E,r0+16(FP)
T

TEXT ·Fn19412(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;W	a0;A$1,E
A E,r0+16(FP)
T
a0:B	32(E),H;F	16(J),G;A	G,G;A(H)(G*1),G;B	·_consts+1344(SB),I;A	J,L;B(L)(H*1),L;B	·_consts+1352(SB),Q;N$8,J;A	J,J;B(J)(H*1),J;B	·_consts+1360(SB),X;M(H)(I*1),G;XORQ(H)(Q*1),L;XORQ(H)(X*1),J;Aj	J,L;A	G,H;Aj	L,H;Al	H,H;AV	CL;R	CL,E
A E,r0+16(FP)
T

TEXT ·Fn19440(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
O	J,J;c	a1;O	H,H;At	a0;A$1,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn19437(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2
A E,r0+16(FP)
T
a0:A$1,E
A E,r0+16(FP)
T
a1:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$9128290,J;A$235,H;A$8873972,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$15,J;A$786690,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn19455(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a1;B	32(E),G;F	8(J),Q;A(G)(Q*1),X;O	X,X;W	a1;F	16(J),X;A(X)(G*1),I;O	I,I;c	a1;A	J,X;A(X)(G*1),H;K	H,$2;At	a0
B	E,m+0(FP)
A	Q,52a;F	4(J),Q;A(Q)(G*1),J;A$4,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn37972(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;B	32(G),G;A	52a,Q;a0:A$1,(G)(Q*1);a1:
T
a2:
T

TEXT ·Fn19473(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),G;F	44(J),I;A(I)(G*1),I;O	I,I;c	a0;F	60(J),H;A(H)(G*1),L;F-1(L),Q;A	Q,(G)(H*1);K	L,$1;AY	a2
A	J,l0+8(FP)
A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
a0:A$9129079,H;A$39,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn19480(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a0;B	32(E),G;F	44(J),I;A(I)(G*1),I;O	I,I;c	a0;F	60(J),H;A(H)(G*1),L;F-1(L),Q;A	Q,(G)(H*1);K	L,$1;AY	a2
A	J,l0+8(FP)
A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
a0:A$9129079,H;A$39,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn19532(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:F-32(Q),I;A	I,80(E);O	H,H;W	a1;B	E,I;U	a3;a1:F	20(J),I;A(I)(L*1),I;N$12,I;A(I)(L*1),I;O	I,I;W	a2;B	E,I;U	a3;a2:F	24(J),Q;B	64(E),X;C	I,I;A(Q)(L*1),J;l	X,I;AC	a6;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty8(SB),I;l	Q,I;W	a5
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a4;a3:N$32,80(I)
T
a4:
T
a5:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn19610(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,J;A(J)(G*1),J;A(J)(G*1),J;F	8(J),I;A	H,H;A(H)(G*1),H;A(H)(G*1),H;F	8(H),L;A	J,J;A(J)(G*1),E;A	H,H;A(H)(G*1),H;A(I)(G*1),J;A(L)(G*1),I;K	H,E;A	H,L;Ah	E,H;O	H,H;W	a2;M	H,H;a0:n	L,E;O	H,H;r	H,E
A E,r0+16(FP)
T
a1:AG	H;u	J;u	I;a2:A	J,Q;R(Q)(G*1),Q;A	I,X;R(X)(G*1),X;K	X,Q;W	a3;K	H,$1;W	a1;M	H,H;U	a0;a3:n	X,Q;A	Q,H;U	a0

TEXT ·Fn1964(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	64(J),L;A(L)(I*1),L;N$8,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a3
B	E,m+0(FP)
A	H,l1+12(FP)
B(G),H;AD$-24;P	H;AD$24
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G
A	l1+12(FP),I
A	I,I;A(I)(G*1),J;M	L,L;A	E,G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn1955(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:N$32,80(G);M	E,E
A E,r0+16(FP)
T
a3:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn1977(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	J,G;q	32(E),G;A(G),G;A	G,60a;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn1942(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;A	60a,J;A	E,L;B	H,E
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn1943(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;F	16(E),I;O	E,E;A$0,L;r	I,L;O	L,L;c	a0;A	L,I;U	a3;a0:
A	l2+16(FP),I
O	I,I;W	a3;B	32(G),I;q	·_consts+192(SB),I;A(I),J;B	G,E;A$9001928,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn1920(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:M	I,I;a3:A	I,E
A E,r0+24(FP)
T

TEXT ·Fn1985(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;A(G)(H*1),I;O	I,I;c	a0;A	G,44a;M	I,I;M	L,L;U	a3;a0:A	J,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;W	a1
T
a1:
T
a2:A	40a,Q;N$16,Q
A	l0+8(FP),J
A	Q,I;A	G,L;a3:A	I,40a;A	L,36a;A	J,G;A(H)(G*1),H;F(I)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;A	36a,G;u	G;A	44a,I;A(I)(H*1),L;K	L,G;AN	a2
A	l0+8(FP),J
U	a0

TEXT ·Fn19850(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a1
A	J,l0+8(FP)
B	32(E),G;A	J,I;A(I)(G*1),I;K	I,$1;c	a0;K	I,$2;W	a1;F	4(J),H;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19968(SB)
B	m+0(FP),E
K	40(E),$0;W	a2
A	l0+8(FP),J
U	a1;a0:F	4(J),H;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn20024(SB)
B	m+0(FP),E
K	40(E),$0;W	a2
A	l0+8(FP),J
a1:A$9120737,H;A$686,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a2:
T

TEXT ·Fn19889(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a1
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	4(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17014(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),G
A	l0+8(FP),I
A	I,L;R(G)(L*1),L;AT$2,L;AJ	a0;N$8,I;A(I)(G*1),J;A$12234,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn19451(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),G
A	l0+8(FP),I
a0:N$12,I;A(I)(G*1),J;A$12028,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn19451(SB)
B	m+0(FP),E
K	40(E),$0;W	a2
A	l0+8(FP),J
A$9134375,H;A$27,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;a1:
T
a2:
T

TEXT ·Fn1990(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);A	H,L;F	64(J),Q;A(Q)(I*1),Q;N$8,Q;q	I,Q;C(Q),Q;B	64(E),X;A(L)(I*1),I;l	X,Q;AC	a4;B	56(E),L;y$4,Q;B(L)(Q*1),X;B	8(L)(Q*1),G;B	Ty5(SB),L;l	X,L;W	a3
B	E,m+0(FP)
A	H,l1+12(FP)
A	I,52a;B(G),H;AD$-24;P	H;AD$24
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G
A	l1+12(FP),I
N$4,I;A(I)(G*1),L;A	52a,J;A	E,G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn1987(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:N$32,80(G);M	E,E
A E,r0+16(FP)
T
a3:B	X,E;B	L,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn19905(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a1;B	32(E),H;F	144(J),G;A(H)(G*1),H;O	H,H;c	a0;B E,(g);A J,8a;P ·gcasmFwdFn19900(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2
A E,r0+16(FP)
T
a0:B E,(g);A J,8a;P ·gcasmFwdFn19901(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2
A E,r0+16(FP)
T
a1:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$9118514,J;A$310,H;A$8470409,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$11,J;A$786690,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:A$-1,E
A E,r0+16(FP)
T

TEXT ·Fn19942(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,J;A(J)(G*1),J;F	4(J),I;A(I)(G*1),I;A	H,H;A(H)(G*1),H;F	4(H),L;A(L)(G*1),L;K	L,I;AN	a1;AJ	a0;A	J,J;A	H,H;A(J)(G*1),J;A(H)(G*1),H;O	L,L;W	a4;M	E,E;U	a2;a0:A$1,E
A E,r0+16(FP)
T
a1:A$-1,E
A E,r0+16(FP)
T
a2:
A E,r0+16(FP)
T
a3:AG	L;u	J;u	H;a4:A	J,I;R(I)(G*1),I;A	H,Q;R(Q)(G*1),Q;K	Q,I;W	a5;K	L,$1;W	a3;M	E,E;U	a2;a5:n	Q,I;A	I,E;U	a2

TEXT ·Fn19943(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	80(J),I;A(I)(G*1),J;O	H,H;c	a0;F	80(H),Q;A(G)(Q*1),Q;U	a1;a0:M	Q,Q;a1:K	Q,J;W	a2;O	H,H;U	a3;a2:
B	E,m+0(FP)
A	H,l1+12(FP)
A	I,52a;A	Q,48a;A$9126223,H;A$835,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a5;B	32(G),G;A	52a,E;A	48a,H;A	H,(G)(E*1)
A	l1+12(FP),E
O	E,E;A	E,H;a3:c	a4;F	80(H),E;A$0,(G)(E*1);a4:
T
a5:
T

TEXT ·Fn19953(SB),$104-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	72(J),I;A	I,92a;F	20(J),L;A	I,I;A(I)(G*1),J;A	L,I;A(I)(G*1),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn19073(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;O	E,E;c	a0
A	l0+8(FP),L
U	a2;a0:
A	l0+8(FP),L
F	76(L),V;A(V)(I*1),J;F	24(L),V;A(V)(I*1),H;A	J,V;w	H,V;O	V,V;W	a1;M	E,E;U	a2;a1:B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17038(SB);C 16a,E
B	m+0(FP),G
B	32(G),I
A	l0+8(FP),L
a2:O	E,E;c	a3;M	E,E;U	a4;a3:F	212(L),V;A(I)(V*1),Q;F	216(L),V;A(I)(V*1),S;F	220(L),V;A(I)(V*1),Y;F	80(L),V;B	G,E;A$24363480,J;A	92a,H;A	L,I
A	l1+12(FP),X
A	V,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;P ·gcasmFwdFn17552(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;W	a5;a4:
A E,r0+16(FP)
T
a5:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn19984(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,I;A(G)(I*1),G;K	G,H;c	a3
B	E,m+0(FP)
B	I,48a;A$24362904,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17136(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;c	a2;A	E,44a;B	32(G),I;B	48a,L;A(I)(L*1),J;B	G,E;A$24362904,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17094(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(G),H;B	48a,G;A	44a,J;A	J,(H)(G*1);A$1,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T
a3:O	H,H;AS	CL;R	CL,E
A E,r0+16(FP)
T

TEXT ·Fn20002(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);A J,8a;P ·gcasmFwdFn20001(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;O	E,E;c	a3;B	32(H),G;F	20(E),J;A(G)(J*1),I;F	1(I),L;A	L,(G)(J*1);O	I,I;AY	a2;B	H,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$9118740,J;A$466,H;A$8515631,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$11,J;A$786691,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:M	E,E;a2:
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20007(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;O	J,J;c	a0;A	Q,X;A(G)(X*1),X;A(X)(G*1),X;A	J,J;A	X,(G)(J*1);a0:O	H,H;c	a1;F	4(Q),J;A(J)(G*1),J;F	8(J),X;A(X)(G*1),X;A	H,H;A	X,(G)(H*1);A	J,H;A(G)(H*1),H;A	L,J;A	H,(G)(J*1);a1:O	I,I;c	a2;A	Q,H;A(G)(H*1),H;A	I,J;A	H,(G)(J*1);a2:A$1,E
A E,r0+32(FP)
T

TEXT ·Fn20057(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	40(J),L;B	·_consts+1368(SB),Q;A(Q)(I*1),Q;A(L)(I*1),J;O	Q,Q;W	a1;A$-1,H;U	a2;a1:B	64(E),I;C	Q,L;l	I,L;AC	a5;B	56(E),I;y$4,L;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn20158(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),E;A	J,G;B$0,(E)(G*1);F	8(J),X;B$0,(E)(X*1);F	44(J),X;A	I,(E)(X*1);F	40(J),I;A	Q,(E)(I*1);N$32,J;B$0,(E)(J*1);F-1(L),J;j$7,J;s$2,H;N$56,H;j$56,H;w	H,J;AB	BL,(E)(G*1)
T

TEXT ·Fn20161(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	128(J),I;O	H,H;c	a8;K	J,$-128;c	a8;s$3,L;K	L,$128;c	a1;K	L,$256;W	a0;K	L,$128;U	a1;a0:K	L,$192;W	a8;K	L,$128;a1:W	a2;F	368(J),Q;A$10,(G)(Q*1);U	a4;a2:K	L,$192;W	a3;F	368(J),Q;A$12,(G)(Q*1);U	a4;a3:F	368(J),Q;A$14,(G)(Q*1);a4:A	I,12a;A	H,Q;A(G)(Q*1),Q;A	Q,0a;A	I,X;F	4(H),S;F	132(J),Y;F	8(H),V;F	136(J),Z;F	12(H),d;F	140(J),E;AE$16,Q;A	0a,I;M	I,Q;j$-16711936,Q;f$8,Q;AE$24,I;M	Q,I;A	I,(G)(X*1);A(S)(G*1),Q;A	Q,X;AE$16,Q;M	X,Q;j$-16711936,Q;f$8,Q;AE$24,X;M	Q,X;A	X,(G)(Y*1);A(V)(G*1),Q;A	Q,S;AE$16,Q;M	S,Q;j$-16711936,Q;f$8,Q;AE$24,S;M	Q,S;A	S,(G)(Z*1);A(d)(G*1),Q;A	Q,Y;AE$16,Q;M	Y,Q;j$-16711936,Q;f$8,Q;AE$24,Y;M	Q,Y;A	Y,(G)(E*1);K	L,$128;W	a5;A$-160,E;A$24399120,H;U	af;a5:F	16(H),Q;A(Q)(G*1),Q;F	144(J),V;F	20(H),Z;F	148(J),d;A	Q,E;AE$16,Q;M	E,Q;j$-16711936,Q;f$8,Q;AE$24,E;M	Q,E;A	E,(G)(V*1);A(Z)(G*1),Q;A	Q,V;AE$16,Q;M	V,Q;j$-16711936,Q;f$8,Q;AE$24,V;M	Q,V;A	V,(G)(d*1);K	L,$192;W	a6;A$-168,E;A$24399120,H;U	ac;a6:F	24(H),Q;A(Q)(G*1),Q;F	152(J),V;N$28,H;F	156(J),Z;A	Q,d;AE$16,Q;M	d,Q;j$-16711936,Q;f$8,Q;AE$24,d;M	Q,d;A	d,(G)(V*1);A(H)(G*1),H;A	H,Q;AE$16,H;M	Q,H;j$-16711936,H;f$8,H;AE$24,Q;M	H,Q;A	Q,(G)(Z*1);K	L,$256;W	a7;A$-192,E;A$24399120,H;U	aa;a7:A	12a,I;a8:F	56(J),H;F	8(J),L;A(L)(G*1),L;F	4(J),Q;A(Q)(G*1),Q;A	H,H;B$0,(G)(H*1);F	64(J),X;B$0,(G)(X*1);F	100(J),X;A	I,(G)(X*1);F	96(J),I;A$12432,(G)(I*1);F	88(J),I;B$0,(G)(I*1);F-1(Q),I;j$7,I;s$2,L;N$56,L;j$56,L;w	I,L;AB	DIB,(G)(H*1);F	104(J),H;A$0,(G)(H*1);A	J,H;R(G)(H*1),J;w$2,J;AB	BL,(G)(H*1);A$1,E
A E,r0+24(FP)
T
a9:R	R11B,L;B	·_consts+1376(SB),V;F(V)(L*4),L;A	L,L;R(G)(L*1),L;F(E)(J*1),V;F	336(V),V;A	V,V;A	Y,Z;f$22,Z;j$1020,Z;B	·_consts+1384(SB),d;N	d,Z;R(G)(Z*1),Z;A	Y,d;f$14,d;j$1020,d;B	·_consts+1392(SB),H;N	H,d;R(G)(d*1),d;A	Y,H;f$6,H;j$1020,H;B	·_consts+1400(SB),I;N	I,H;R(H)(G*1),H;s$24,Z;M(G)(V*1),Z;s$16,d;M	Z,d;s$8,H;M	d,H;M	H,L;F(J)(E*1),V;F	368(V),V;A	V,V;A	L,(G)(V*1);F(E)(J*1),V;F	340(V),V;A	V,V;A(G)(V*1),V;M	L,V;F(J)(E*1),L;F	372(L),L;A	L,L;A	V,(G)(L*1);F(J)(E*1),L;F	344(L),L;A	L,L;A(G)(L*1),L;M	V,L;F(J)(E*1),V;F	376(V),V;A	V,V;A	L,(G)(V*1);A	4a,V;M	V,L;F(J)(E*1),V;F	380(V),V;A	V,V;A	L,(G)(V*1);N$32,E;A	16a,H;N$4,H;A	Q,I;A	L,Q;aa:A	H,16a;A	Q,4a;A	H,L;A	Q,V;f$22,Q;j$1020,Q;B	·_consts+1376(SB),Z;N	Z,Q;R(G)(Q*1),Q;A	V,Z;f$14,V;j$1020,V;B	·_consts+1384(SB),d;N	d,V;R(G)(V*1),V;A	Z,d;f$6,Z;j$1020,Z;B	·_consts+1392(SB),H;N	Z,H;R(G)(H*1),H;R	R15B,Z;B	·_consts+1400(SB),d;F(d)(Z*4),Z;A	Z,Z;R(G)(Z*1),Z;s$24,V;M	V,I;s$16,H;M	H,I;s$8,Z;M	I,Z;M	Z,Q;M(G)(L*1),Q;F(J)(E*1),H;F	352(H),H;A	H,H;A	Q,(G)(H*1);M	Q,X;F(J)(E*1),H;F	356(H),H;A	H,H;A	X,(G)(H*1);M	X,S;F(J)(E*1),H;F	360(H),H;A	H,H;A	S,(G)(H*1);M	S,Y;F(J)(E*1),H;F	364(H),H;A	H,H;A	Y,(G)(H*1);O	E,E;W	a9;A	12a,I;U	a8;ab:F(E)(J*1),L;F	312(L),L;A	L,L;A(G)(L*1),L;M	Y,L;F(E)(J*1),Q;F	336(Q),Q;A	Q,Q;A	L,(G)(Q*1);A	8a,Q;M	Q,L;F(E)(J*1),Q;F	340(Q),Q;A	Q,Q;A	L,(G)(Q*1);N$24,E;A	20a,H;N$4,H;A	V,I;A	L,V;ac:A	H,20a;A	V,8a;A	H,L;A	V,Q;f$22,V;j$1020,V;B	·_consts+1376(SB),Z;N	Z,V;R(G)(V*1),V;A	Q,Z;f$14,Q;j$1020,Q;B	·_consts+1384(SB),d;N	d,Q;R(G)(Q*1),Q;A	Z,d;f$6,Z;j$1020,Z;B	·_consts+1392(SB),H;N	Z,H;R(G)(H*1),H;R	R15B,Z;B	·_consts+1400(SB),d;F(d)(Z*4),Z;A	Z,Z;R(G)(Z*1),Z;s$24,Q;M	Q,I;s$16,H;M	H,I;s$8,Z;M	I,Z;M	Z,V;M(G)(L*1),V;F(J)(E*1),H;F	320(H),H;A	H,H;A	V,(G)(H*1);M	V,X;F(J)(E*1),H;F	324(H),H;A	H,H;A	X,(G)(H*1);M	X,S;F(J)(E*1),H;F	328(H),H;A	H,H;A	S,(G)(H*1);M	S,Y;F(J)(E*1),H;F	332(H),H;A	H,H;A	Y,(G)(H*1);O	E,E;W	ab;ad:A	12a,I;U	a8;ae:N$16,E;N$4,H;A	S,I;af:A	H,L;F(J)(E*1),Q;F	300(Q),Q;A	Q,Q;A(G)(Q*1),Q;A	Q,X;f$14,Q;j$1020,Q;B	·_consts+1384(SB),S;N	S,Q;R(G)(Q*1),Q;A	X,S;f$6,X;j$1020,X;B	·_consts+1392(SB),Y;N	Y,X;R(G)(X*1),X;R	R10B,Y;B	·_consts+1400(SB),V;F(V)(Y*4),Y;A	Y,Y;R(G)(Y*1),Y;A	S,V;f$22,S;j$1020,S;B	·_consts+1376(SB),Z;N	Z,S;R(G)(S*1),S;s$24,Q;M	Q,I;s$16,X;M	X,I;s$8,Y;M	I,Y;M	Y,S;M(G)(L*1),S;F(J)(E*1),I;F	304(I),I;A	I,I;A	S,(G)(I*1);F(J)(E*1),I;F	292(I),I;A	I,I;A(G)(I*1),I;M	S,I;F(J)(E*1),L;F	308(L),L;A	L,L;A	I,(G)(L*1);F(J)(E*1),L;F	296(L),L;A	L,L;A(G)(L*1),L;M	I,L;F(E)(J*1),I;F	312(I),I;A	I,I;A	L,(G)(I*1);F(J)(E*1),I;F	316(I),I;A	I,I;M	L,V;A	V,(G)(I*1);K	E,$-16;W	ae;U	ad

TEXT ·Fn20179(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);F	648(J),G;O	H,H;c	a8;K	J,$-648;c	a8;s$3,L;K	L,$128;c	a1;K	L,$256;W	a0;K	L,$128;U	a1;a0:K	L,$192;W	a8;K	L,$128;a1:B	32(E),I;W	a2;F	888(J),Q;A$10,(I)(Q*1);U	a4;a2:K	L,$192;W	a3;F	888(J),Q;A$12,(I)(Q*1);U	a4;a3:F	888(J),Q;A$14,(I)(Q*1);a4:A	G,60a;A	H,Q;A(Q)(I*1),Q;A	Q,48a;A	G,X;F	4(H),S;F	652(J),Y;F	8(H),V;F	656(J),Z;F	12(H),d;F	660(J),E;AE$16,Q;A	48a,G;M	G,Q;j$-16711936,Q;f$8,Q;AE$24,G;M	Q,G;A	G,(I)(X*1);A(S)(I*1),Q;A	Q,X;AE$16,Q;M	X,Q;j$-16711936,Q;f$8,Q;AE$24,X;M	Q,X;A	X,(I)(Y*1);A(V)(I*1),Q;A	Q,S;AE$16,Q;M	S,Q;j$-16711936,Q;f$8,Q;AE$24,S;M	Q,S;A	S,(I)(Z*1);A(d)(I*1),Q;A	Q,Y;AE$16,Q;M	Y,Q;j$-16711936,Q;f$8,Q;AE$24,Y;M	Q,Y;A	Y,(I)(E*1);K	L,$128;W	a5;A$-160,E;A$24399120,H;U	ag;a5:F	16(H),Q;A(Q)(I*1),Q;F	664(J),V;F	20(H),Z;F	668(J),d;A	Q,E;AE$16,Q;M	E,Q;j$-16711936,Q;f$8,Q;AE$24,E;M	Q,E;A	E,(I)(V*1);A(Z)(I*1),Q;A	Q,V;AE$16,Q;M	V,Q;j$-16711936,Q;f$8,Q;AE$24,V;M	Q,V;A	V,(I)(d*1);K	L,$192;W	a6;A$-168,E;A$24399120,H;U	ad;a6:F	24(H),Q;A(Q)(I*1),Q;F	672(J),V;F	28(H),Z;F	676(J),d;A	Q,E;AE$16,Q;M	E,Q;j$-16711936,Q;f$8,Q;AE$24,E;M	Q,E;A	E,(I)(V*1);A(Z)(I*1),Q;A	Q,V;AE$16,Q;M	V,Q;j$-16711936,Q;f$8,Q;AE$24,V;M	Q,V;A	V,(I)(d*1);K	L,$256;W	a7;A$-192,E;A$24399120,H;U	ab;a7:
B	m+0(FP),E
A	60a,G;a8:
A	J,l0+8(FP)
N$208,J;A	G,H;A$12432,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn20175(SB)
B	m+0(FP),G
K	40(G),$0;c	a9;M	E,E
A E,r0+24(FP)
T
a9:B	32(G),H
A	l0+8(FP),G
F	640(G),J;A$0,(H)(J*1);N$52,G;R(G)(H*1),J;w$4,J;AB	BL,(H)(G*1);A$1,E
A E,r0+24(FP)
T
aa:R	R11B,Q;B	·_consts+1376(SB),Z;F(Z)(Q*4),Q;A	Q,Q;R(Q)(I*1),Q;F(E)(J*1),Z;F	856(Z),Z;A	Z,Z;A	Y,d;f$22,d;j$1020,d;B	·_consts+1384(SB),H;N	H,d;R(d)(I*1),d;A	Y,H;f$14,H;j$1020,H;B	·_consts+1392(SB),G;N	G,H;R(I)(H*1),H;A	Y,G;f$6,G;j$1020,G;B	·_consts+1400(SB),L;N	L,G;R(G)(I*1),G;s$24,d;M(I)(Z*1),d;s$16,H;M	d,H;s$8,G;M	G,H;M	Q,H;F(J)(E*1),Q;F	888(Q),Q;A	Q,Q;A	H,(I)(Q*1);F(E)(J*1),Q;F	860(Q),Q;A	Q,Q;A(Q)(I*1),Q;M	H,Q;F(J)(E*1),Z;F	892(Z),Z;A	Z,Z;A	Q,(I)(Z*1);F(J)(E*1),Z;F	864(Z),Z;A	Z,Z;A(Z)(I*1),Z;M	Z,Q;F(J)(E*1),Z;F	896(Z),Z;A	Z,Z;A	Q,(I)(Z*1);A	52a,Z;M	Q,Z;F(J)(E*1),Q;F	900(Q),Q;A	Q,Q;A	Z,(I)(Q*1);N$32,E;A	64a,H;N$4,H;A	V,G;A	Z,V;ab:A	H,64a;A	V,52a;A	H,Q;A	V,Z;f$22,V;j$1020,V;B	·_consts+1376(SB),d;N	d,V;R(I)(V*1),V;A	Z,d;f$14,Z;j$1020,Z;B	·_consts+1384(SB),L;N	L,Z;R(I)(Z*1),Z;A	d,L;f$6,d;j$1020,d;B	·_consts+1392(SB),H;N	H,d;R(I)(d*1),d;R	DIB,H;B	·_consts+1400(SB),L;F(L)(H*4),H;A	H,H;R(H)(I*1),H;s$24,Z;M	G,Z;s$16,d;M	d,Z;s$8,H;M	H,Z;M	Z,V;M(I)(Q*1),V;F(J)(E*1),G;F	872(G),G;A	G,G;A	V,(I)(G*1);M	V,X;F(J)(E*1),G;F	876(G),G;A	G,G;A	X,(I)(G*1);M	X,S;F(J)(E*1),G;F	880(G),G;A	G,G;A	S,(I)(G*1);M	S,Y;F(J)(E*1),G;F	884(G),G;A	G,G;A	Y,(I)(G*1);O	E,E;W	aa
B	m+0(FP),E
A	60a,G;U	a8;ac:F(E)(J*1),Q;F	832(Q),Q;A	Q,Q;A(Q)(I*1),V;M	Y,V;F(E)(J*1),Q;F	856(Q),Q;A	Q,Q;A	V,(I)(Q*1);A	56a,Q;M	Q,V;F(E)(J*1),Q;F	860(Q),Q;A	Q,Q;A	V,(I)(Q*1);N$24,E;A	68a,H;N$4,H;ad:A	H,68a;A	V,56a;A	H,Q;A	V,Z;f$22,V;j$1020,V;B	·_consts+1376(SB),d;N	d,V;R(I)(V*1),V;A	Z,d;f$14,Z;j$1020,Z;B	·_consts+1384(SB),L;N	L,Z;R(I)(Z*1),Z;A	d,L;f$6,d;j$1020,d;B	·_consts+1392(SB),H;N	H,d;R(I)(d*1),d;R	DIB,H;B	·_consts+1400(SB),L;F(L)(H*4),H;A	H,H;R(H)(I*1),H;s$24,Z;M	Z,G;s$16,d;M	d,G;s$8,H;M	H,G;M	V,G;M(I)(Q*1),G;F(J)(E*1),Q;F	840(Q),Q;A	Q,Q;A	G,(I)(Q*1);M	G,X;F(J)(E*1),Q;F	844(Q),Q;A	Q,Q;A	X,(I)(Q*1);M	X,S;F(J)(E*1),Q;F	848(Q),Q;A	Q,Q;A	S,(I)(Q*1);M	S,Y;F(J)(E*1),Q;F	852(Q),Q;A	Q,Q;A	Y,(I)(Q*1);O	E,E;W	ac;ae:
B	m+0(FP),E
A	60a,G;U	a8;af:N$16,E;N$4,H;A	X,G;ag:A	H,Q;F(J)(E*1),X;F	820(X),X;A	X,X;A(X)(I*1),X;A	X,S;f$14,X;j$1020,X;B	·_consts+1384(SB),Y;N	Y,X;R(I)(X*1),X;A	S,Y;f$6,S;j$1020,S;B	·_consts+1392(SB),V;N	V,S;R(I)(S*1),S;R	R11B,V;B	·_consts+1400(SB),Z;F(Z)(V*4),V;A	V,V;R(V)(I*1),V;A	Y,Z;f$22,Y;j$1020,Y;B	·_consts+1376(SB),d;N	d,Y;R(I)(Y*1),Y;s$24,X;M	G,X;s$16,S;M	S,X;s$8,V;M	V,X;M	Y,X;M(I)(Q*1),X;F(J)(E*1),G;F	824(G),G;A	G,G;A	X,(I)(G*1);F(J)(E*1),G;F	812(G),G;A	G,G;A(G)(I*1),G;M	X,G;F(J)(E*1),Q;F	828(Q),Q;A	Q,Q;A	G,(I)(Q*1);F(J)(E*1),Q;F	816(Q),Q;A	Q,Q;A(Q)(I*1),Q;M	Q,G;F(E)(J*1),Q;F	832(Q),Q;A	Q,Q;A	G,(I)(Q*1);F(J)(E*1),Q;F	836(Q),Q;A	Q,Q;M	Z,G;A	G,(I)(Q*1);K	E,$-16;W	af;U	ae

TEXT ·Fn20181(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$416,J;A$9120663,H;A$35,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a4;O	E,E;c	a2;B	32(G),H;F	24(E),G;A$16,(H)(G*1);F	4(E),G;A$24404608,(H)(G*1)
A	l0+8(FP),G
O	G,G;W	a0;M	J,J;U	a1;a0:F	4(G),J;A(H)(J*1),J;a1:F	16(E),I;A	G,(H)(I*1);F	12(E),G;A	J,(H)(G*1);U	a3;a2:M	E,E;a3:
A E,r0+16(FP)
T
a4:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20194(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$416,J;A$9120663,H;A$35,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a4;O	E,E;c	a2;B	32(G),H;F	24(E),G;A$24,(H)(G*1);F	4(E),G;A$24404608,(H)(G*1)
A	l0+8(FP),G
O	G,G;W	a0;M	J,J;U	a1;a0:F	4(G),J;A(H)(J*1),J;a1:F	16(E),I;A	G,(H)(I*1);F	12(E),G;A	J,(H)(G*1);U	a3;a2:M	E,E;a3:
A E,r0+16(FP)
T
a4:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20196(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$416,J;A$9120663,H;A$35,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a4;O	E,E;c	a2;B	32(G),H;F	24(E),G;A$32,(H)(G*1);F	4(E),G;A$24404608,(H)(G*1)
A	l0+8(FP),G
O	G,G;W	a0;M	J,J;U	a1;a0:F	4(G),J;A(H)(J*1),J;a1:F	16(E),I;A	G,(H)(I*1);F	12(E),G;A	J,(H)(G*1);U	a3;a2:M	E,E;a3:
A E,r0+16(FP)
T
a4:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn2020(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
F	84(J),H;q	32(E),H;A(H),J;B E,(g);A J,8a;P ·gcasmFwdFn1923(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H
A	l0+8(FP),G
N$80,G;A(G)(H*1),J;A	J,G;A(G)(H*1),I;F-1(I),L;A	L,(H)(G*1);K	I,$1;c	a1;F	4(J),G;A(G)(H*1),H;O$-1008,H;W	a0;B E,(g);A J,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),H
K	40(H),$0;W	a2;a0:
T
a1:B E,(g);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn20216(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$848,J;A$9134324,H;A$311,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	112(E),G;A$24405280,(H)(G*1);F	56(E),G;A$65539,(H)(G*1);F	64(E),G;A$12,(H)(G*1);F	60(E),G;A$32,(H)(G*1);F	68(E),G;A$16,(H)(G*1);F	80(E),G;R(H)(G*1),J;w$1,J;AB	BL,(H)(G*1);F	784(E),G;A$16,(H)(G*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20221(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
F	80(J),G;q	32(E),G;R(G),G;N$624,J;AT$1,G;AH	a0;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn20213(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;W	a3;M	E,E
A E,r0+24(FP)
T
a0:B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn20214(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:O	E,E;c	a4;a3:A$1,E
A E,r0+24(FP)
T
a4:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn20232(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$848,J;A$9134324,H;A$311,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	112(E),G;A$24405280,(H)(G*1);F	56(E),G;A$65539,(H)(G*1);F	64(E),G;A$12,(H)(G*1);F	60(E),G;A$24,(H)(G*1);F	68(E),G;A$16,(H)(G*1);F	80(E),G;R(H)(G*1),J;w$1,J;AB	BL,(H)(G*1);F	784(E),G;A$16,(H)(G*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20234(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$848,J;A$9134324,H;A$311,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	112(E),G;A$24405280,(H)(G*1);F	56(E),G;A$65539,(H)(G*1);F	64(E),G;A$12,(H)(G*1);F	60(E),G;A$16,(H)(G*1);F	68(E),G;A$16,(H)(G*1);F	80(E),G;R(H)(G*1),J;w$1,J;AB	BL,(H)(G*1);F	784(E),G;A$16,(H)(G*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20238(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:F-32(Q),I;A	I,80(E);O	J,J;c	a2;F	80(J),I;A(L)(I*1),I;N$16,I;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B(G),H;AD$-24;P	H;AD$24
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$88,H;A$9120612,L;A$56,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a1:
T
a2:B	E,G;a3:N$32,80(G)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn20343(SB),$448-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
s$3,L;A	L,164a;F	256(L),H;B	32(E),G;B	G,432a;A	H,E;A$32,J;A E,(g);A J,4a;P Hp233(SB);C 8a,E
A	l0+8(FP),H
F	112(H),G
A	l1+12(FP),I
O	I,I;c	a6;K	H,$-112;c	a6;A	164a,J;K	J,$128;c	a0;K	J,$256;c	a0;K	J,$192;W	a6;a0:A	G,88a;F	384(H),L;B	432a,Q;A	E,(Q)(L*1);F	13(I),L;R(L)(Q*1),L;F	12(I),X;R(X)(Q*1),X;A	X,396a;s$16,L;s$24,X;w	L,X;A	X,132a;F	15(I),L;R(L)(Q*1),L;A	L,392a;F	14(I),Y;R(Y)(Q*1),Y;s$8,Y;w	L,Y;w	X,Y;A	Y,28a;F-128(J),V;f$2,V;B	·_consts+1408(SB),Z;N	V,Z;A(Z)(Q*1),Z;M	Y,Z;A	Z,160a;A	Z,d;f$14,Z;j$1020,Z;A	d,E;f$22,d;j$1020,d;B	·_consts+1424(SB),L;B	L,424a;N	L,d;A(d)(Q*1),d;f$6,E;j$1020,E;A	160a,X;R	R9B,X;F	9(I),S;R(S)(Q*1),S;F	8(I),G;R(G)(Q*1),G;A	G,388a;s$16,S;s$24,G;w	S,G;A	G,128a;F	11(I),S;R(S)(Q*1),S;A	S,384a;F	10(I),Y;R(Y)(Q*1),Y;s$8,Y;w	S,Y;w	G,Y;A	Y,24a;B	·_consts+1448(SB),G;N	V,G;A(G)(Q*1),G;M	Y,G;A	G,156a;f$14,G;j$1020,G;A	G,380a;A	156a,S;f$22,S;j$1020,S;N	L,S;A(S)(Q*1),S;A	S,84a;A	156a,Y;f$6,Y;j$1020,Y;B	·_consts+1432(SB),H;B	H,416a;N	H,E;N	H,Y;A	Y,376a;A	156a,J;R	BL,J;F	1(I),Y;R(Y)(Q*1),Y;A	I,S;R(S)(Q*1),S;A	S,372a;s$16,Y;s$24,S;w	Y,S;A	S,124a;F	3(I),Y;R(Y)(Q*1),Y;A	Y,368a;F	2(I),G;R(G)(Q*1),G;s$8,G;w	Y,G;w	S,G;A	G,172a;B	·_consts+1456(SB),Y;N	V,Y;A(Y)(Q*1),Y;M	G,Y;A	Y,152a;f$14,Y;j$1020,Y;A	152a,S;f$22,S;j$1020,S;N	L,S;A(S)(Q*1),S;A	152a,G;f$6,G;j$1020,G;N	H,G;A	152a,H;R	CL,H;B	·_consts+1440(SB),L;B	L,408a;F(L)(X*4),X;A	X,X;F(L)(J*4),J;A	J,J;F(L)(H*4),H;A	H,H;B	H,400a;F	5(I),L;R(L)(Q*1),L;F	4(I),H;R(H)(Q*1),H;A	H,364a;s$16,L;s$24,H;w	L,H;A	H,120a;F	7(I),L;R(L)(Q*1),L;A	L,360a;N$6,I;R(I)(Q*1),I;s$8,I;w	L,I;w	H,I;B	·_consts+1464(SB),H;N	V,H;A(H)(Q*1),H;M	I,H;A	H,148a;f$14,H;j$1020,H;B	·_consts+1416(SB),L;N	L,Z;M(Q)(Z*1),d;M(Q)(E*1),d;M(Q)(X*1),d;A	380a,X;N	L,X;A	84a,Z;M(Q)(X*1),Z;A	376a,X;M(Q)(X*1),Z;M(Q)(J*1),Z;A	Z,J;M	d,Z;F(L)(Y*1),X;M(Q)(X*1),S;M(Q)(G*1),S;B	400a,G;M(Q)(G*1),S;A	S,G;M	Z,S;N	L,H;A	148a,L;A	L,X;f$22,L;j$1020,L;B	424a,Y;N	Y,L;A(L)(Q*1),L;A	X,Y;f$6,X;j$1020,X;A	V,E;B	416a,V;N	V,X;R	R11B,Y;B	408a,V;F(V)(Y*4),Y;A	Y,Y;M(Q)(H*1),L;M(Q)(X*1),L;M(Q)(Y*1),L;M	J,L;M	L,G;M	G,Z;A	S,H;s$8,S;j$-16711936,S;f$8,H;j$16711935,H;w	S,H;M	d,L;AE$16,Z;M	Z,H;A	H,J;M	G,H;A	L,X;AE$16,L;M	X,L;j$-16711936,L;f$8,L;AE$24,X;M	X,L;M	L,Z;A	H,X;M	Z,H;M	J,L;A	164a,J;K	J,$129;AH	a1;M	S,S;M	d,d;U	a3;a1:A	Z,144a
A	l1+12(FP),S
F	20(S),Y;A(Y)(Q*1),Y;F	16(S),V;A(V)(Q*1),V;A	V,92a;A	Y,d;AE$16,Y;M	d,Y;j$-16711936,Y;f$8,Y;AE$24,d;AE$16,V;A	92a,Z;M	Z,V;j$-16711936,V;f$8,V;AE$24,Z;M	Y,d;M	V,Z;K	J,$193;AH	a2;A	Z,S;A	144a,Z;U	a3;a2:F	28(S),Y;A(Y)(Q*1),Y;N$24,S;A(S)(Q*1),S;A	S,V;AE$16,S;M	V,S;j$-16711936,S;f$8,S;AE$24,V;M	S,V;A	Y,S;AE$16,Y;M	S,Y;j$-16711936,Y;f$8,Y;AE$24,S;M	Y,S;M	V,H;M	S,L;A	Z,S;A	144a,Z;a3:A	E,376a;A	I,168a;A	H,76a;A	L,72a
A	l0+8(FP),Y
F	312(Y),V;s$31,H;f$1,L;w	L,H;A	24a,L;M	L,H;A	H,(Q)(V*1);F	244(Y),H;A	76a,V;s$29,V;A	72a,J;f$3,J;w	J,V;M	I,V;A	V,(Q)(H*1);F	188(Y),H;A	76a,J;F(J)(J*1),V;A	72a,I;f$31,I;w	I,V;A	28a,I;M	I,V;A	V,(Q)(H*1);F	124(Y),H;s$13,J;A	72a,V;f$19,V;w	V,J;M	I,J;A	J,(Q)(H*1);M	X,S;A	S,68a;F	316(Y),H;A	72a,J;A	J,X;s$31,J;A	S,V;f$1,S;w	J,S;M	I,S;A	S,(Q)(H*1);F	248(Y),H;A	X,J;s$29,X;A	V,S;f$3,V;w	X,V;M	L,V;A	V,(Q)(H*1);F	176(Y),H;F(J)(J*1),X;A	S,V;f$31,S;w	X,S;A	172a,X;M	X,S;A	S,(Q)(H*1);A	88a,H;A	H,S;s$13,J;f$19,V;w	J,V;M	X,V;A	V,(Q)(S*1);M	G,d;M	d,Z;A	Z,64a;F	308(Y),G;A	Z,J;s$31,Z;A	76a,S;A	S,V;f$1,S;w	S,Z;A	168a,S;M	S,Z;A	Z,(Q)(G*1);F	304(Y),G;A	68a,Z;A	Z,d;s$31,Z;f$1,J;w	J,Z;M	X,Z;A	Z,(Q)(G*1);F	252(Y),G;A	d,J;s$29,d;A	64a,Z;f$3,Z;w	Z,d;M	I,d;A	d,(Q)(G*1);F	240(Y),G;A	64a,Z;A	Z,d;s$29,Z;f$3,V;w	V,Z;M	X,Z;A	Z,(Q)(G*1);F	184(Y),G;F(d)(d*1),V;A	76a,Z;f$31,Z;w	V,Z;M	L,Z;A	Z,(Q)(G*1);F	180(Y),G;F(J)(J*1),V;A	d,Z;f$31,d;w	d,V;M	S,V;A	V,(Q)(G*1);F	120(Y),G;A	Z,V;s$13,Z;A	76a,d;f$19,d;w	d,Z;M	L,Z;A	Z,(Q)(G*1);F	116(Y),G;A	J,Z;s$13,J;A	V,d;f$19,V;w	V,J;M	S,J;A	J,(Q)(G*1);B	·_consts+1472(SB),G;N	E,G;A(G)(Q*1),G;A	72a,J;M	J,G;A	G,116a;A	G,V;f$14,G;j$1020,G;f$22,V;j$1020,V;A	116a,H;f$6,H;j$1020,H;A	116a,J;R	BL,J;B	·_consts+1480(SB),X;N	E,X;A(X)(Q*1),X;A	76a,S;M	S,X;A	X,112a;f$14,X;j$1020,X;A	112a,S;f$22,S;j$1020,S;B	·_consts+1432(SB),I;N	I,V;N	I,S;A	112a,L;f$6,L;j$1020,L;A	L,380a;A	112a,Y;R	R11B,Y;B	·_consts+1416(SB),L;B	L,424a;F(L)(J*4),J;A	J,J;B	J,416a;F(L)(Y*4),Y;A	Y,Y;B	Y,408a;B	·_consts+1488(SB),Y;N	E,Y;A(Y)(Q*1),Y;M	Z,Y;A	Y,108a;f$14,Y;j$1020,Y;A	108a,Z;f$22,Z;j$1020,Z;N	I,Z;A	108a,J;f$6,J;j$1020,J;A	J,356a;A	108a,J;R	BL,J;F(L)(J*4),J;A	J,J;B	·_consts+1496(SB),L;N	E,L;A(L)(Q*1),L;M	d,L;A	L,104a;f$14,L;j$1020,L;B	·_consts+1440(SB),E;N	E,G;A(G)(Q*1),G;M(Q)(V*1),G;N	E,X;A(X)(Q*1),X;M(Q)(S*1),X;F(E)(Y*1),S;A(S)(Q*1),S;M(Q)(Z*1),S;N	E,L;A(L)(Q*1),L;A	104a,Y;A	Y,V;f$22,Y;j$1020,Y;N	Y,I;A	V,Y;f$6,V;j$1020,V;B	·_consts+1424(SB),Z;N	Z,H;M(Q)(H*1),G;B	416a,H;M(Q)(H*1),G;A	380a,H;N	Z,H;M(Q)(H*1),X;B	408a,H;M(Q)(H*1),X;A	G,H;M	X,G;A	d,E;A	356a,d;N	Z,d;M(Q)(d*1),S;M(Q)(J*1),S;A	G,J;M	S,G;A	G,140a;N	Z,V;R	R11B,Y;B	424a,Z;F(Z)(Y*4),Y;A	Y,Y;M(Q)(I*1),L;M(Q)(V*1),L;M(Q)(Y*1),L;M	X,L;M	L,S;M	S,J;M	H,L;A	L,H;s$8,L;j$-16711936,L;f$8,H;j$16711935,H;w	L,H;A	H,I;M	J,H
A	l0+8(FP),L
F	268(L),X;F	264(L),Y;A	Y,352a;F	196(L),V;A	V,348a;F	192(L),Z;A	Z,344a;F	132(L),d;A	d,340a;F	128(L),d;A	d,336a;F	260(L),d;A	d,332a;F	256(L),d;A	d,328a;F	204(L),d;A	d,324a;F	200(L),d;A	d,320a;F	140(L),d;A	d,316a;F	136(L),d;A	d,312a;F	288(L),d;A	d,308a;A	360a,d;s$29,d;A	24a,Z;f$3,Z;w	Z,d;A	d,380a;F	224(L),Z;A	Z,304a;A	28a,Z;F(Z)(Z*1),d;A	372a,V;f$7,V;w	d,V;A	V,372a;F	160(L),d;A	d,300a;s$13,Z;A	124a,d;f$19,d;w	Z,d;A	d,356a;F	300(L),Z;A	Z,296a;A	368a,Z;s$29,Z;A	168a,d;f$3,d;w	d,Z;A	Z,292a;F	292(L),d;A	d,288a;A	384a,d;s$29,d;A	28a,Z;f$3,Z;w	Z,d;A	d,284a;F	236(L),Z;A	Z,280a;A	24a,Z;F(Z)(Z*1),d;A	396a,V;f$7,V;w	d,V;A	V,396a;F	228(L),d;A	d,276a;A	172a,d;F(d)(d*1),V;A	364a,Y;f$7,Y;w	V,Y;A	Y,364a;F	172(L),V;A	V,272a;s$13,Z;A	132a,V;f$19,V;w	Z,V;A	V,268a;F	164(L),Z;A	Z,264a;s$13,d;A	120a,Z;f$19,Z;w	d,Z;A	Z,260a;F	296(L),d;A	d,256a;A	392a,d;s$29,d;A	172a,Z;f$3,Z;w	Z,d;A	d,252a;F	232(L),Z;A	Z,248a;A	168a,Z;F(Z)(Z*1),d;A	388a,V;f$7,V;w	d,V;A	V,388a;F	168(L),d;A	d,244a;s$13,Z;A	128a,d;f$19,d;w	Z,d;A	d,240a;F	284(L),Z;A	Z,236a;F	280(L),Z;A	Z,232a;F	212(L),Z;A	Z,228a;F	208(L),Z;A	Z,224a;F	148(L),Z;A	Z,220a;F	144(L),Z;A	Z,216a;F	276(L),Z;A	Z,212a;F	272(L),Z;A	Z,208a;F	220(L),Z;A	Z,204a;F	216(L),Z;A	Z,200a;F	156(L),Z;A	Z,196a;N$152,L;A	L,192a;AE$16,G;A	140a,L;M	L,G;j$-16711936,G;f$8,G;AE$24,L;M	L,G;M	J,G;A	28a,J;A	G,L;M	J,G;M	G,I;A	I,52a;A	I,G;s$29,I;F(G)(G*1),J;s$13,G;A	52a,Z;f$3,Z;A	52a,d;f$31,d;A	52a,V;f$19,V;AE$16,S;M	S,L;A	L,80a;A	172a,Y;M	Y,L;A	L,60a;A	168a,Y;M	Y,S;M	H,S;A	S,56a;s$29,L;f$3,S;w	S,L;A	72a,S;M	S,L;A	L,188a;A	60a,Y;f$3,Y;w	I,Y;A	76a,I;M	I,Y;A	Y,184a;A	60a,Y;F(Y)(Y*1),L;A	56a,Q;f$31,Q;w	Q,L;M	E,L;A	Y,Q;f$31,Y;w	J,Y;A	68a,J;M	J,Y;A	Y,180a;s$13,Q;A	56a,Y;f$19,Y;w	Y,Q;M	E,Q;A	60a,Y;f$19,Y;w	G,Y;M	J,Y;A	Y,176a;A	80a,G;A	24a,Y;M	Y,G;M	G,H;A	H,48a;A	H,G;s$29,H;w	H,Z;M	E,Z;A	56a,H;s$29,H;f$3,G;w	H,G;M	J,G;A	48a,H;F(H)(H*1),Y;w	Y,d;M	S,d;A	56a,Y;F(Y)(Y*1),J;f$31,H;w	J,H;M	I,H;A	48a,J;s$13,J;w	J,V;M	S,V;s$13,Y;A	48a,S;f$19,S;w	Y,S;M	I,S;A	188a,Y;B	432a,I;A	Y,(I)(X*1);A	352a,X;A	184a,Y;A	Y,(I)(X*1);A	348a,X;A	L,(I)(X*1);A	344a,L;A	180a,X;A	X,(I)(L*1);A	340a,L;A	Q,(I)(L*1);A	336a,L;A	176a,Q;A	Q,(I)(L*1);A	332a,L;A	Z,(I)(L*1);A	328a,L;A	G,(I)(L*1);A	324a,G;A	d,(I)(G*1);A	320a,G;A	H,(I)(G*1);A	316a,H;A	V,(I)(H*1);A	312a,H;A	S,(I)(H*1);B	·_consts+1504(SB),H;A	376a,G;N	G,H;A(H)(I*1),H;A	52a,L;M	L,H;A	H,Q;f$14,H;j$1020,H;A	Q,X;f$22,Q;j$1020,Q;A	X,S;f$6,X;j$1020,X;R	R10B,S;B	·_consts+1512(SB),Y;N	G,Y;A(Y)(I*1),Y;A	48a,V;M	V,Y;A	Y,100a;A	Y,Z;f$14,Y;j$1020,Y;B	·_consts+1416(SB),d;B	d,424a;N	d,H;N	d,Y;f$22,Z;j$1020,Z;A	100a,V;f$6,V;j$1020,V;B	·_consts+1432(SB),L;N	L,X;N	L,V;A	100a,J;R	BL,J;B	·_consts+1520(SB),E;N	G,E;A(E)(I*1),E;A	60a,G;M	G,E;A	E,96a;f$14,E;j$1020,E;N	d,E;A	96a,G;f$22,G;j$1020,G;B	·_consts+1424(SB),d;N	d,Q;A(Q)(I*1),Q;M(I)(H*1),Q;M(I)(X*1),Q;F(d)(Z*1),H;A(H)(I*1),H;M(I)(Y*1),H;M(I)(V*1),H;N	d,G;A(G)(I*1),G;A	96a,X;A	X,Y;f$6,X;j$1020,X;N	L,X;R	R11B,Y;B	·_consts+1440(SB),V;F(V)(S*4),S;A	S,S;M(I)(S*1),Q;F(V)(J*4),J;A	J,J;M(I)(J*1),H;A	H,J;M	Q,H;F(V)(Y*4),S;A	S,S;M(I)(E*1),G;M(I)(X*1),G;M(I)(S*1),G;A	G,X;M	H,G;B	·_consts+1528(SB),S;A	376a,Y;N	Y,S;A(S)(I*1),S;A	56a,Y;M	Y,S;A	S,Z;f$14,S;j$1020,S;A	Y,E;B	424a,Y;N	Y,S;A	Z,Y;f$22,Z;j$1020,Z;N	d,Z;A(Z)(I*1),Z;A	Y,d;f$6,Y;j$1020,Y;N	Y,L;R	R15B,Y;F(V)(Y*4),Y;A	Y,Y;M(I)(S*1),Z;M(I)(L*1),Z;M(I)(Y*1),Z;M	J,Z;M	Z,X;M	X,H;A	G,J;s$8,G;j$-16711936,G;f$8,J;j$16711935,J;w	G,J;M	Q,Z;A	Z,136a;A	64a,G;M	X,G;AE$16,H;M	H,J;M	J,X;A	68a,Q;A	X,S;M	Q,X;A	X,44a;A	380a,Y;M	X,Y;A	Y,380a;A	372a,V;M	X,V;A	V,372a;A	356a,d;M	X,d;A	d,356a;s$29,X;A	44a,Q;f$3,Q;A	44a,L;F(L)(L*1),d;f$31,L;A	44a,V;s$13,V;A	44a,I;f$19,I;AE$16,Z;A	136a,Y;M	Y,Z;j$-16711936,Z;f$8,Z;AE$24,Y;M	Y,Z;A	72a,Y;M	Z,Y;M	J,Y;A	Y,40a;A	292a,J;M	Y,J;M	H,Z;M	Z,G;A	G,36a;A	284a,H;M	G,H;A	H,292a;A	396a,H;M	Y,H;A	H,396a;A	364a,H;M	G,H;A	H,364a;A	268a,H;M	Y,H;A	H,284a;A	260a,H;M	G,H;A	H,268a;A	76a,H;M	H,Z;M	Z,S;A	S,32a;A	252a,Z;M	S,Z;A	388a,H;M	S,H;A	H,388a;A	240a,H;M	S,H;f$3,G;w	X,G;A	52a,X;M	X,G;s$29,Y;w	Y,Q;A	48a,Y;M	Y,Q;A	Q,260a;A	36a,Q;f$31,Q;w	d,Q;M	E,Q;A	Q,252a;A	40a,d;F(d)(d*1),Q;w	Q,L;A	60a,Q;M	Q,L;A	L,240a;A	36a,L;f$19,L;w	V,L;M	E,L;A	d,V;s$13,d;w	d,I;M	Q,I;A	S,d;s$29,S;f$3,V;w	S,V;M	E,V;A	36a,S;s$29,S;f$3,d;w	S,d;M	Q,d;A	d,188a;A	32a,S;F(S)(S*1),Q;A	40a,d;f$31,d;w	Q,d;M	X,d;A	d,184a;A	36a,Q;F(Q)(Q*1),E;f$31,S;w	E,S;M	Y,S;A	S,E;A	32a,S;s$13,S;A	40a,d;f$19,d;w	S,d;M	X,d;s$13,Q;A	32a,S;f$19,S;w	Q,S;M	Y,S;A	308a,Q;A	380a,Y;B	432a,X;A	Y,(X)(Q*1);A	304a,Q;A	372a,Y;A	Y,(X)(Q*1);A	300a,Q;A	356a,Y;A	Y,(X)(Q*1);A	296a,Q;A	J,(X)(Q*1);A	288a,J;A	292a,Q;A	Q,(X)(J*1);A	280a,J;A	396a,Q;A	Q,(X)(J*1);A	276a,J;A	364a,Q;A	Q,(X)(J*1);A	272a,J;A	284a,Q;A	Q,(X)(J*1);A	264a,J;A	268a,Q;A	Q,(X)(J*1);A	256a,J;A	Z,(X)(J*1);A	248a,J;A	388a,Q;A	Q,(X)(J*1);A	244a,J;A	H,(X)(J*1);A	236a,H;A	G,(X)(H*1);A	232a,H;A	260a,G;A	G,(X)(H*1);A	228a,H;A	252a,G;A	G,(X)(H*1);A	224a,H;A	240a,G;A	G,(X)(H*1);A	220a,H;A	L,(X)(H*1);A	216a,H;A	I,(X)(H*1);A	212a,H;A	V,(X)(H*1);A	208a,H;A	188a,G;A	G,(X)(H*1);A	204a,H;A	184a,G;A	G,(X)(H*1);A	200a,H;A	E,(X)(H*1);A	196a,H;A	d,(X)(H*1);A	192a,H;A	S,(X)(H*1);A	164a,H;K	H,$129;AH	a4
A	l0+8(FP),H
A	88a,G;U	a6;a4:
A	l0+8(FP),G
F	348(G),J;A	40a,I;A	I,L;s$31,I;A	44a,Q;A	Q,S;f$1,Q;w	I,Q;A	52a,I;M	I,Q;A	Q,(X)(J*1);F	344(G),J;A	32a,Q;A	Q,Y;s$31,Q;A	L,V;f$1,L;w	Q,L;A	48a,Q;M	Q,L;A	L,(X)(J*1);F	340(G),J;A	36a,L;A	L,Z;s$31,L;A	Y,d;f$1,Y;w	L,Y;A	56a,L;M	L,Y;A	Y,(X)(J*1);F	336(G),J;A	S,Y;s$31,S;A	Z,E;f$1,Z;w	S,Z;A	60a,S;M	S,Z;A	Z,(X)(J*1);F	332(G),J;A	I,Z;s$31,I;f$1,S;w	I,S;A	72a,I;M	I,S;A	S,(X)(J*1);F	328(G),J;A	Q,S;s$31,Q;f$1,Z;w	Q,Z;A	76a,Q;M	Q,Z;A	Z,(X)(J*1);F	324(G),J;A	L,Z;s$31,L;f$1,S;w	L,S;A	64a,L;M	L,S;A	S,(X)(J*1);F	320(G),J;A	60a,S;s$31,S;f$1,Z;w	Z,S;A	68a,Z;M	Z,S;A	S,(X)(J*1);K	H,$193;AH	a5;A	G,H;A	88a,G;U	a6;a5:F	380(G),H;A	I,J;s$19,I;A	Z,S;f$13,Z;w	I,Z;A	28a,I;M	I,Z;A	Z,(X)(H*1);F	376(G),H;A	Q,Z;s$19,Q;f$13,J;w	J,Q;A	24a,J;M	J,Q;A	Q,(X)(H*1);F	372(G),H;A	L,Q;s$19,L;f$13,Z;w	Z,L;A	168a,Z;M	Z,L;A	L,(X)(H*1);F	368(G),H;s$19,S;f$13,Q;w	S,Q;A	172a,L;M	L,Q;A	Q,(X)(H*1);F	364(G),H;A	392a,Q;s$31,Q;f$1,L;w	L,Q;M	Q,V;A	V,(X)(H*1);F	360(G),H;A	384a,L;s$31,L;f$1,I;w	I,L;M	L,d;A	d,(X)(H*1);F	356(G),H;A	360a,I;s$31,I;f$1,J;w	J,I;M	I,E;A	E,(X)(H*1);F	352(G),H;A	368a,J;s$31,J;f$1,Z;w	Z,J;M	J,Y;A	Y,(X)(H*1);A	G,H;A	88a,G;a6:F	56(H),J;F	8(H),I;B	432a,L;A(I)(L*1),I;F	4(H),Q;A(Q)(L*1),Q;F	64(H),X;F	100(H),S;F	96(H),Y;F	88(H),V;AG	Q;j$7,Q;s$2,I;N$56,I;j$56,I;w	Q,I;A	J,J;B$0,(L)(J*1);B$0,(L)(X*1);A	G,(L)(S*1);A$12647,(L)(Y*1);B$0,(L)(V*1);AB	SIB,(L)(J*1);F	104(H),G;A$0,(L)(G*1);A	H,H;R(H)(L*1),G;w$2,G;AB	DL,(L)(H*1);A$1,E
A E,r0+24(FP)
T

TEXT ·Fn20349(SB),$480-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
s$3,L;A	L,192a;F	256(L),H;B	32(E),G;B	G,464a;A	H,E;A$32,J;A E,(g);A J,4a;P Hp233(SB);C 8a,E
A	l0+8(FP),H
F	648(H),G
A	l1+12(FP),I
O	I,I;c	a6;K	H,$-648;c	a6;A	192a,Q;K	Q,$128;c	a0;K	Q,$256;c	a0;K	Q,$192;W	a6;a0:A	G,112a;F	920(H),X;B	464a,S;A	E,(S)(X*1);F	13(I),X;R(X)(S*1),X;F	12(I),Y;R(Y)(S*1),Y;A	Y,428a;s$16,X;s$24,Y;w	X,Y;A	Y,160a;F	15(I),X;R(X)(S*1),X;A	X,424a;F	14(I),Z;R(Z)(S*1),Z;s$8,Z;w	X,Z;w	Y,Z;A	Z,52a;F-128(Q),d;f$2,d;B	·_consts+1408(SB),E;N	d,E;A(E)(S*1),E;M	Z,E;A	E,188a;A	E,J;f$14,E;j$1020,E;A	J,L;f$22,J;j$1020,J;B	·_consts+1424(SB),X;B	X,456a;N	X,J;A(J)(S*1),J;f$6,L;j$1020,L;A	188a,Y;R	R11B,Y;F	9(I),V;R(V)(S*1),V;F	8(I),G;R(G)(S*1),G;A	G,420a;s$16,V;s$24,G;w	V,G;A	G,156a;F	11(I),V;R(V)(S*1),V;A	V,416a;F	10(I),Z;R(Z)(S*1),Z;s$8,Z;w	V,Z;w	G,Z;A	Z,48a;B	·_consts+1448(SB),G;N	d,G;A(G)(S*1),G;M	Z,G;A	G,184a;f$14,G;j$1020,G;A	G,412a;A	184a,V;f$22,V;j$1020,V;N	X,V;A(V)(S*1),V;A	V,108a;A	184a,Z;f$6,Z;j$1020,Z;B	·_consts+1432(SB),H;B	H,448a;N	H,L;N	H,Z;A	Z,408a;A	184a,Q;R	R8B,Q;F	1(I),Z;R(Z)(S*1),Z;A	I,V;R(V)(S*1),V;A	V,404a;s$16,Z;s$24,V;w	Z,V;A	V,152a;F	3(I),Z;R(Z)(S*1),Z;A	Z,400a;F	2(I),G;R(G)(S*1),G;s$8,G;w	Z,G;w	V,G;A	G,196a;B	·_consts+1456(SB),Z;N	d,Z;A(Z)(S*1),Z;M	G,Z;A	Z,180a;f$14,Z;j$1020,Z;A	180a,V;f$22,V;j$1020,V;N	X,V;A(V)(S*1),V;A	180a,G;f$6,G;j$1020,G;N	H,G;A	180a,X;R	R9B,X;B	·_consts+1440(SB),H;B	H,440a;F(H)(Y*4),Y;A	Y,Y;F(H)(Q*4),Q;A	Q,Q;F(H)(X*4),X;A	X,X;B	X,432a;F	5(I),H;R(H)(S*1),H;F	4(I),X;R(X)(S*1),X;A	X,396a;s$16,H;s$24,X;w	H,X;A	X,148a;F	7(I),H;R(H)(S*1),H;A	H,392a;N$6,I;R(I)(S*1),I;s$8,I;w	H,I;w	X,I;B	·_consts+1464(SB),X;N	d,X;A(X)(S*1),X;M	I,X;A	X,176a;f$14,X;j$1020,X;B	·_consts+1416(SB),H;N	H,E;M(S)(E*1),J;M(S)(L*1),J;M(S)(Y*1),J;A	412a,Y;N	H,Y;A	d,E;A	108a,d;M(S)(Y*1),d;A	408a,Y;M(S)(Y*1),d;M(S)(Q*1),d;A	d,Q;M	J,d;F(H)(Z*1),Y;M(S)(Y*1),V;M(S)(G*1),V;B	432a,G;M(S)(G*1),V;A	V,G;M	d,V;N	H,X;A	176a,Y;A	Y,Z;f$22,Y;j$1020,Y;A	I,H;B	456a,I;N	Y,I;A(I)(S*1),I;A	Z,Y;f$6,Z;j$1020,Z;A	V,L;B	448a,V;N	Z,V;R	R11B,Y;B	440a,Z;F(Z)(Y*4),Y;A	Y,Y;M(S)(X*1),I;M(S)(V*1),I;M(S)(Y*1),I;M	Q,I;M	I,G;M	G,d;A	L,Q;s$8,L;j$-16711936,L;f$8,Q;j$16711935,Q;w	L,Q;M	I,J;AE$16,d;M	d,Q;A	Q,I;M	G,Q;A	J,X;AE$16,J;M	X,J;j$-16711936,J;f$8,J;AE$24,X;M	X,J;M	J,d;A	d,172a;A	Q,X;M	d,Q;M	I,J;A	192a,I;K	I,$129;AH	a1;M	L,L;M	Y,Y;U	a3;a1:
A	l1+12(FP),Y
F	20(Y),V;A(V)(S*1),V;F	16(Y),Z;A(Z)(S*1),Z;A	Z,116a;A	V,L;AE$16,V;M	L,V;j$-16711936,V;f$8,V;AE$24,L;AE$16,Z;A	116a,d;M	d,Z;j$-16711936,Z;f$8,Z;AE$24,d;M	V,L;M	Z,d;K	I,$193;AH	a2;A	L,Y;A	d,L;A	172a,d;U	a3;a2:F	28(Y),V;A(V)(S*1),V;N$24,Y;A(Y)(S*1),Y;A	Y,Z;AE$16,Y;M	Z,Y;j$-16711936,Y;f$8,Y;AE$24,Z;M	Y,Z;A	V,Y;AE$16,V;M	Y,V;j$-16711936,V;f$8,V;AE$24,Y;M	V,Y;M	Z,Q;M	Y,J;A	L,Y;A	d,L;A	172a,d;a3:A	E,408a;A	H,412a;A	G,120a;A	Q,100a;A	J,96a
A	l0+8(FP),V
F	848(V),Z;s$31,Q;f$1,J;w	J,Q;A	48a,I;M	I,Q;A	Q,(S)(Z*1);F	780(V),Q;A	100a,Z;s$29,Z;A	96a,d;f$3,d;w	d,Z;M	H,Z;A	Z,(S)(Q*1);F	724(V),Q;A	100a,Z;F(Z)(Z*1),d;A	96a,G;f$31,G;w	d,G;A	52a,d;M	d,G;A	G,(S)(Q*1);F	660(V),G;s$13,Z;A	96a,Q;f$19,Q;w	Q,Z;M	d,Z;A	Z,(S)(G*1);M	X,L;A	L,92a;F	852(V),G;A	96a,Q;A	Q,X;s$31,Q;A	L,Z;f$1,L;w	Q,L;M	d,L;A	L,(S)(G*1);F	784(V),G;A	X,Q;s$29,X;A	Z,L;f$3,Z;w	X,Z;M	I,Z;A	Z,(S)(G*1);F	712(V),G;F(Q)(Q*1),X;A	L,Z;f$31,L;w	X,L;A	196a,X;M	X,L;A	L,(S)(G*1);A	112a,G;A	G,L;s$13,Q;f$19,Z;w	Q,Z;M	X,Z;A	Z,(S)(L*1);A	120a,Q;M	Q,Y;A	172a,Q;M	Y,Q;A	Q,88a;F	844(V),Y;A	Q,Z;s$31,Q;A	100a,G;f$1,G;w	G,Q;M	H,Q;A	Q,(S)(Y*1);F	840(V),G;A	92a,Q;A	Q,Y;s$31,Q;f$1,Z;w	Z,Q;M	X,Q;A	Q,(S)(G*1);F	788(V),G;A	Y,Q;s$29,Y;A	88a,Z;f$3,Z;w	Z,Y;M	d,Y;A	Y,(S)(G*1);F	776(V),G;A	88a,Y;A	Y,Z;s$29,Y;A	100a,d;f$3,d;w	d,Y;M	X,Y;A	Y,(S)(G*1);F	720(V),G;F(Z)(Z*1),Y;A	100a,d;f$31,d;w	Y,d;M	I,d;A	d,(S)(G*1);F	716(V),G;F(Q)(Q*1),Y;A	Z,d;f$31,Z;w	Z,Y;M	H,Y;A	Y,(S)(G*1);F	656(V),G;A	d,Y;s$13,d;A	100a,Z;f$19,Z;w	Z,d;M	I,d;A	d,(S)(G*1);F	652(V),G;A	Q,Z;s$13,Q;A	Y,d;f$19,Y;w	Y,Q;M	H,Q;A	Q,(S)(G*1);B	·_consts+1472(SB),G;N	E,G;A(G)(S*1),G;A	96a,Q;M	Q,G;A	G,144a;A	G,Y;f$14,G;j$1020,G;f$22,Y;j$1020,Y;A	144a,Q;f$6,Q;j$1020,Q;A	144a,X;R	R9B,X;B	·_consts+1480(SB),L;N	E,L;A(L)(S*1),L;A	100a,I;M	I,L;A	L,140a;f$14,L;j$1020,L;A	140a,I;f$22,I;j$1020,I;B	·_consts+1432(SB),J;N	J,Y;A(Y)(S*1),Y;N	J,I;A(I)(S*1),I;A	140a,V;f$6,V;j$1020,V;A	V,388a;A	140a,V;R	R12B,V;B	·_consts+1416(SB),H;B	H,456a;F(H)(X*4),X;A	X,X;B	X,448a;F(H)(V*4),V;A	V,V;B	V,440a;B	·_consts+1488(SB),V;N	E,V;A(V)(S*1),V;M	Z,V;A	V,136a;f$14,V;j$1020,V;A	136a,Z;f$22,Z;j$1020,Z;N	J,Z;A(Z)(S*1),Z;A	136a,X;f$6,X;j$1020,X;A	X,384a;A	136a,X;R	R9B,X;F(H)(X*4),X;A	X,X;B	·_consts+1496(SB),H;N	E,H;A(H)(S*1),H;M	d,H;A	H,132a;f$14,H;j$1020,H;B	·_consts+1440(SB),E;N	E,G;M(S)(G*1),Y;F(E)(L*1),G;M(S)(G*1),I;F(E)(V*1),G;M(S)(G*1),Z;F(E)(H*1),G;A	132a,V;A	V,E;f$22,V;j$1020,V;N	J,V;A(V)(S*1),V;A	E,H;f$6,E;j$1020,E;B	·_consts+1424(SB),J;N	J,Q;M(S)(Q*1),Y;B	448a,Q;M(S)(Q*1),Y;A	388a,Q;N	J,Q;M(S)(Q*1),I;B	440a,Q;M(S)(Q*1),I;A	Y,Q;M	I,Y;A	d,L;A	384a,d;N	J,d;M(S)(d*1),Z;M(S)(X*1),Z;A	Y,X;M	Z,Y;A	Y,168a;F(J)(E*1),d;R	CL,E;A	Y,H;B	456a,Y;F(Y)(E*4),Y;A	Y,Y;M(S)(G*1),V;M(S)(d*1),V;M(S)(Y*1),V;M	I,V;M	V,Z;M	Z,X;M	Q,V;A	V,G;s$8,V;j$-16711936,V;f$8,G;j$16711935,G;w	V,G;A	G,I;M	X,G
A	l0+8(FP),J
F	804(J),Q;A	Q,380a;F	800(J),Y;A	Y,376a;F	732(J),V;A	V,372a;F	728(J),d;A	d,368a;F	668(J),E;A	E,364a;F	664(J),E;A	E,360a;F	796(J),E;A	E,356a;F	792(J),E;A	E,352a;F	740(J),E;A	E,348a;F	736(J),E;A	E,344a;F	676(J),E;A	E,340a;F	672(J),E;A	E,336a;F	824(J),E;A	E,332a;A	392a,d;s$29,d;A	48a,V;f$3,V;w	V,d;A	d,388a;F	760(J),V;A	V,328a;A	52a,V;F(V)(V*1),E;A	404a,d;f$7,d;w	E,d;A	d,404a;F	696(J),E;A	E,324a;s$13,V;A	152a,d;f$19,d;w	V,d;A	d,384a;F	836(J),V;A	V,320a;A	400a,V;s$29,V;A	412a,d;f$3,d;w	d,V;A	V,316a;F	828(J),d;A	d,312a;A	416a,d;s$29,d;A	52a,V;f$3,V;w	V,d;A	d,308a;F	772(J),V;A	V,304a;A	48a,V;F(V)(V*1),E;A	428a,d;f$7,d;w	E,d;A	d,428a;F	764(J),E;A	E,300a;A	196a,d;F(d)(d*1),E;A	396a,Y;f$7,Y;w	E,Y;A	Y,396a;F	708(J),E;A	E,296a;s$13,V;A	160a,Y;f$19,Y;w	V,Y;A	Y,292a;F	700(J),V;A	V,288a;s$13,d;A	148a,V;f$19,V;w	d,V;A	V,284a;F	832(J),d;A	d,280a;A	424a,d;s$29,d;A	196a,V;f$3,V;w	V,d;A	d,276a;F	768(J),V;A	V,272a;A	412a,V;F(V)(V*1),E;A	420a,d;f$7,d;w	E,d;A	d,420a;F	704(J),E;A	E,268a;s$13,V;A	156a,d;f$19,d;w	V,d;A	d,264a;F	820(J),V;A	V,260a;F	816(J),V;A	V,256a;F	748(J),V;A	V,252a;F	744(J),V;A	V,248a;F	684(J),V;A	V,244a;F	680(J),V;A	V,240a;F	812(J),V;A	V,236a;F	808(J),V;A	V,232a;F	756(J),V;A	V,228a;F	752(J),V;A	V,224a;F	692(J),V;A	V,220a;N$688,J;A	J,216a;AE$16,H;A	168a,V;M	V,H;j$-16711936,H;f$8,H;AE$24,V;M	V,H;M	X,H;A	52a,X;A	H,V;M	X,H;M	H,I;A	I,76a;A	I,H;s$29,I;F(H)(H*1),X;s$13,H;A	76a,d;f$3,d;A	76a,Y;f$31,Y;A	76a,Q;f$19,Q;AE$16,Z;M	Z,V;A	V,104a;A	196a,S;M	S,V;A	V,84a;A	412a,S;M	S,Z;M	G,Z;A	Z,80a;s$29,V;f$3,Z;w	Z,V;A	96a,Z;M	Z,V;A	V,212a;A	84a,S;f$3,S;w	I,S;A	100a,I;M	I,S;A	S,208a;A	84a,S;F(S)(S*1),J;A	80a,V;f$31,V;w	V,J;M	L,J;A	S,V;f$31,S;w	X,S;A	92a,X;M	X,S;A	S,204a;s$13,V;A	80a,S;f$19,S;w	S,V;M	L,V;A	V,200a;A	84a,S;f$19,S;w	H,S;M	X,S;A	S,H;A	104a,S;A	48a,V;M	V,S;M	S,G;A	G,72a;A	G,S;s$29,G;w	G,d;M	L,d;A	80a,G;s$29,G;f$3,S;w	G,S;M	X,S;A	72a,G;F(G)(G*1),V;w	V,Y;M	Z,Y;A	80a,V;F(V)(V*1),E;f$31,G;w	E,G;M	I,G;A	72a,X;s$13,X;w	X,Q;M	Z,Q;s$13,V;A	72a,Z;f$19,Z;w	V,Z;M	I,Z;A	380a,V;A	212a,I;B	464a,X;A	I,(X)(V*1);A	376a,I;A	208a,V;A	V,(X)(I*1);A	372a,I;A	J,(X)(I*1);A	368a,I;A	204a,V;A	V,(X)(I*1);A	364a,I;A	200a,V;A	V,(X)(I*1);A	360a,I;A	H,(X)(I*1);A	356a,I;A	d,(X)(I*1);A	352a,I;A	S,(X)(I*1);A	348a,I;A	Y,(X)(I*1);A	344a,I;A	G,(X)(I*1);A	340a,G;A	Q,(X)(G*1);A	336a,G;A	Z,(X)(G*1);B	·_consts+1504(SB),G;A	408a,I;N	I,G;A(G)(X*1),G;A	76a,Q;M	Q,G;A	G,S;f$14,G;j$1020,G;A	S,Y;f$22,S;j$1020,S;A	Y,V;f$6,Y;j$1020,Y;R	R12B,V;A	V,212a;B	·_consts+1512(SB),Z;N	I,Z;A(Z)(X*1),Z;A	72a,d;M	d,Z;A	Z,128a;A	Z,H;f$14,Z;j$1020,Z;B	·_consts+1416(SB),J;N	J,G;N	J,Z;f$22,H;j$1020,H;A	128a,d;f$6,d;j$1020,d;B	·_consts+1432(SB),Q;N	Q,Y;N	Q,d;A	128a,V;R	R12B,V;B	·_consts+1520(SB),E;N	I,E;A(E)(X*1),E;A	84a,I;M	I,E;A	E,124a;f$14,E;j$1020,E;N	J,E;A	124a,I;f$22,I;j$1020,I;B	·_consts+1424(SB),L;N	L,S;A(S)(X*1),S;M(X)(G*1),S;M(X)(Y*1),S;F(L)(H*1),G;A(G)(X*1),G;M(X)(Z*1),G;M(X)(d*1),G;N	L,I;A(I)(X*1),I;A	124a,Y;A	Y,Z;f$6,Y;j$1020,Y;N	Q,Y;R	R13B,Z;B	·_consts+1440(SB),d;B	Q,H;A	212a,Q;F(d)(Q*4),Q;A	Q,Q;M(X)(Q*1),S;F(d)(V*4),Q;A	Q,Q;M(X)(Q*1),G;A	G,Q;M	S,G;F(d)(Z*4),V;A	V,V;M(X)(E*1),I;M(X)(Y*1),I;M(X)(V*1),I;A	I,Y;M	G,I;B	·_consts+1528(SB),V;A	408a,Z;N	Z,V;A(V)(X*1),V;A	80a,Z;M	Z,V;A	V,E;f$14,V;j$1020,V;N	J,V;A	E,J;f$22,E;j$1020,E;N	L,E;A(E)(X*1),E;A	J,L;f$6,J;j$1020,J;N	J,H;R	DIB,J;F(d)(J*4),d;A	d,d;M(X)(V*1),E;M(X)(H*1),E;M(X)(d*1),E;M	Q,E;M	E,Y;M	Y,G;A	I,Q;s$8,I;j$-16711936,I;f$8,Q;j$16711935,Q;w	I,Q;M	E,S;A	S,164a;A	88a,I;M	Y,I;AE$16,G;M	G,Q;M	Q,Y;A	92a,d;A	Y,E;M	d,Y;A	Y,68a;A	388a,d;M	Y,d;A	d,388a;A	404a,V;M	Y,V;A	V,L;A	384a,V;M	Y,V;A	V,404a;s$29,Y;A	68a,V;f$3,V;A	68a,X;F(X)(X*1),H;f$31,X;A	68a,d;s$13,d;A	d,384a;A	68a,d;f$19,d;A	d,408a;AE$16,S;A	164a,d;M	d,S;j$-16711936,S;f$8,S;AE$24,d;M	d,S;A	96a,d;M	S,d;M	Q,d;A	d,64a;A	316a,Q;M	d,Q;M	G,S;M	S,I;A	I,60a;A	308a,G;M	I,G;A	G,316a;A	428a,G;M	d,G;A	G,428a;A	396a,G;M	I,G;A	G,396a;A	292a,G;M	d,G;A	G,308a;A	284a,G;M	I,G;A	G,292a;A	100a,G;M	G,S;M	S,E;A	E,56a;A	276a,S;M	E,S;A	420a,G;M	E,G;A	G,420a;A	264a,G;M	E,G;A	G,284a;f$3,I;w	Y,I;A	76a,Y;M	Y,I;s$29,d;w	d,V;A	72a,d;M	d,V;A	V,276a;A	60a,V;f$31,V;w	H,V;M	Z,V;A	V,H;A	64a,V;F(V)(V*1),J;w	J,X;A	I,J;A	84a,I;M	I,X;A	X,264a;A	60a,X;f$19,X;A	384a,G;w	G,X;M	Z,X;A	X,384a;A	V,G;s$13,V;A	408a,X;w	V,X;M	I,X;A	E,V;s$29,E;f$3,G;w	E,G;M	Z,G;A	60a,Z;s$29,Z;f$3,V;w	Z,V;M	I,V;A	V,212a;A	56a,Z;F(Z)(Z*1),I;A	64a,V;f$31,V;w	I,V;M	Y,V;A	V,208a;A	60a,I;F(I)(I*1),E;f$31,Z;w	E,Z;M	d,Z;A	Z,E;A	56a,Z;s$13,Z;A	64a,V;f$19,V;w	Z,V;M	Y,V;s$13,I;A	56a,Z;f$19,Z;w	I,Z;M	d,Z;A	332a,I;A	388a,d;B	464a,Y;A	d,(Y)(I*1);A	328a,I;A	L,(Y)(I*1);A	324a,I;A	404a,d;A	d,(Y)(I*1);A	320a,I;A	Q,(Y)(I*1);A	312a,I;A	316a,Q;A	Q,(Y)(I*1);A	304a,I;A	428a,Q;A	Q,(Y)(I*1);A	300a,I;A	396a,Q;A	Q,(Y)(I*1);A	296a,I;A	308a,Q;A	Q,(Y)(I*1);A	288a,I;A	292a,Q;A	Q,(Y)(I*1);A	280a,I;A	S,(Y)(I*1);A	272a,I;A	420a,Q;A	Q,(Y)(I*1);A	268a,I;A	284a,Q;A	Q,(Y)(I*1);A	260a,I;A	J,(Y)(I*1);A	256a,I;A	276a,Q;A	Q,(Y)(I*1);A	252a,I;A	H,(Y)(I*1);A	248a,I;A	264a,Q;A	Q,(Y)(I*1);A	244a,I;A	384a,Q;A	Q,(Y)(I*1);A	240a,I;A	X,(Y)(I*1);A	236a,I;A	G,(Y)(I*1);A	232a,G;A	212a,I;A	I,(Y)(G*1);A	228a,G;A	208a,I;A	I,(Y)(G*1);A	224a,G;A	E,(Y)(G*1);A	220a,G;A	V,(Y)(G*1);A	216a,G;A	Z,(Y)(G*1);A	192a,G;K	G,$129;AH	a4
A	l0+8(FP),H
A	112a,G;U	a6;a4:
A	l0+8(FP),J
F	884(J),I;A	64a,Q;A	Q,X;s$31,Q;A	68a,S;A	S,V;f$1,S;w	Q,S;A	76a,Q;M	Q,S;A	S,(Y)(I*1);F	880(J),I;A	56a,S;A	S,Z;s$31,S;A	X,d;f$1,X;w	S,X;A	72a,S;M	S,X;A	X,(Y)(I*1);F	876(J),I;A	60a,X;A	X,E;s$31,X;A	Z,H;f$1,Z;w	X,Z;A	80a,X;M	X,Z;A	Z,(Y)(I*1);F	872(J),I;A	V,Z;s$31,V;A	E,L;f$1,E;w	V,E;A	84a,V;M	V,E;A	E,(Y)(I*1);F	868(J),I;A	Q,E;s$31,Q;f$1,V;w	Q,V;A	96a,Q;M	Q,V;A	V,(Y)(I*1);F	864(J),I;A	S,V;s$31,S;f$1,E;w	S,E;A	100a,S;M	S,E;A	E,(Y)(I*1);F	860(J),I;A	X,E;s$31,X;f$1,V;w	X,V;A	88a,X;M	X,V;A	V,(Y)(I*1);F	856(J),I;A	84a,V;s$31,V;f$1,E;w	E,V;A	Z,E;A	92a,Z;M	Z,V;A	V,(Y)(I*1);K	G,$193;AH	a5;A	J,H;A	112a,G;U	a6;a5:F	916(J),G;A	Q,I;s$19,Q;A	Z,V;f$13,Z;w	Q,Z;A	52a,Q;M	Q,Z;A	Z,(Y)(G*1);F	912(J),G;A	S,Z;s$19,S;f$13,I;w	I,S;A	48a,I;M	I,S;A	S,(Y)(G*1);F	908(J),G;A	X,S;s$19,X;f$13,Z;w	Z,X;A	412a,Z;M	Z,X;A	X,(Y)(G*1);F	904(J),G;s$19,V;f$13,S;w	V,S;A	196a,X;M	X,S;A	S,(Y)(G*1);F	900(J),G;A	424a,S;s$31,S;f$1,X;w	X,S;M	S,d;A	d,(Y)(G*1);F	896(J),G;A	416a,X;s$31,X;f$1,Q;w	Q,X;M	X,H;A	H,(Y)(G*1);F	892(J),G;A	392a,Q;s$31,Q;f$1,I;w	I,Q;M	Q,L;A	L,(Y)(G*1);F	888(J),G;A	400a,I;s$31,I;f$1,Z;w	Z,I;M	I,E;A	E,(Y)(G*1);A	J,H;A	112a,G;a6:F	208(H),J
B	m+0(FP),E
A	G,H;A$12647,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn20175(SB)
B	m+0(FP),G
K	40(G),$0;c	a7;M	E,E
A E,r0+24(FP)
T
a7:B	32(G),H
A	l0+8(FP),G
F	640(G),J;A$0,(H)(J*1);N$52,G;R(G)(H*1),J;w$4,J;AB	BL,(H)(G*1);A$1,E
A E,r0+24(FP)
T

TEXT ·Fn20447(SB),$24-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	12(H),I;A(I)(G*1),I;F	8(H),L;A(L)(G*1),L;F	4(H),Q;A(Q)(G*1),Q;A	H,H;A(G)(H*1),H;A	I,X;AE$16,I;M	X,I;j$-16711936,I;f$8,I;AE$24,X;M	I,X;A	L,I;AE$16,L;M	I,L;j$-16711936,L;f$8,L;AE$24,I;M	L,I;A	Q,L;AE$16,Q;M	L,Q;j$-16711936,Q;f$8,Q;AE$24,L;M	Q,L;A	H,Q;AE$16,H;M	Q,H;j$-16711936,H;f$8,H;AE$24,Q;M	H,Q;M$-1301273892,X;M$1736282519,I;M$1453994832,L;M$-1548633402,Q;M	E,E;A$-4,H;U	a1;a0:N$16,E;A	I,X;A	L,I;A	J,L;A	d,Q
A	l0+8(FP),J
a1:A	L,12a;F(J)(E*1),S;F	112(S),S;B	·_consts+1536(SB),Y;N	E,Y;A(Y)(G*1),Y;M	X,Y;M	I,Y;M	L,Y;A	Y,4a;A	Y,V;f$16,Y;R	R11B,Y;B	·_consts+1544(SB),Z;N	Z,Y;R(Y)(G*1),Y;A	V,d;f$24,V;N	Z,V;R(G)(V*1),V;f$8,d;R	R15B,d;N	Z,d;R(d)(G*1),d;A	4a,L;R	DIB,L;N	Z,L;R(L)(G*1),L;s$16,Y;s$24,V;w	Y,V;s$8,d;w	V,d;w	L,d;A	S,L;F(J)(E*1),S;F	116(S),S;A	S,S;F(J)(E*1),Y;F	120(Y),Y;A	Y,Y;F(J)(E*1),V;F	124(V),V;A	V,V;N$4,H;A	H,8a;A	d,Z;AE$13,d;M	d,Q;A	Z,d;AE$23,Z;M	Z,Q;M	Q,d;A	d,(G)(L*1);B	·_consts+1552(SB),L;N	E,L;A(L)(G*1),L;M	X,L;M	I,L;M	d,L;A	L,0a;A	L,Q;f$16,L;R	DIB,L;A	Q,Z;f$24,Q;f$8,Z;R	R13B,Z;A	0a,J;R	BL,J;B	·_consts+1544(SB),H;N	H,L;R(L)(G*1),L;N	H,Q;R(G)(Q*1),Q;N	H,Z;R(Z)(G*1),Z;N	J,H;R(H)(G*1),H;s$16,L;s$24,Q;w	L,Q;s$8,Z;w	Q,Z;w	H,Z;A	Z,H;AE$13,Z;A	H,J;AE$23,H;M	Z,H;A	12a,L;M	H,L;M	L,J;A	J,(G)(S*1);B	·_consts+1560(SB),H;N	E,H;A(H)(G*1),H;M	X,H;M	d,H;M	J,H;A	H,L;f$16,H;R	CL,H;A	L,Q;f$24,L;A	Q,S;f$8,Q;R	R8B,Q;R	R10B,S;B	·_consts+1544(SB),Z;N	Z,H;R(H)(G*1),H;N	Z,L;R(G)(L*1),L;N	Z,Q;R(Q)(G*1),Q;N	Z,S;R(S)(G*1),S;s$16,H;s$24,L;w	H,L;s$8,Q;w	L,Q;w	S,Q;A	Q,H;AE$13,Q;A	H,L;AE$23,H;M	Q,H;M	H,I;M	I,L;A	L,(G)(Y*1);B	·_consts+1568(SB),H;N	E,H;A(H)(G*1),H;M	d,H;M	J,H;M	L,H;A	H,I;f$16,H;R	CL,H;A	I,Q;f$24,I;A	Q,S;f$8,Q;R	R8B,Q;R	R10B,S;B	·_consts+1544(SB),Y;N	Y,H;R(H)(G*1),H;N	Y,I;R(G)(I*1),I;N	Y,Q;R(Q)(G*1),Q;N	Y,S;R(S)(G*1),S;s$16,H;s$24,I;w	H,I;s$8,Q;w	I,Q;w	S,Q;A	Q,H;AE$13,Q;A	H,I;AE$23,H;M	Q,H;M	H,X;M	X,I;A	I,(G)(V*1);A	8a,H;K	H,$28;AJ	a0
A	l0+8(FP),H
F	112(H),J;F	56(H),I;F	8(H),L;A(L)(G*1),L;F	4(H),Q;A(Q)(G*1),Q;F	64(H),X;F	100(H),S;F	96(H),Y;F	88(H),V;AG	Q;j$7,Q;s$2,L;N$56,L;j$56,L;w	Q,L;A	I,I;B$0,(G)(I*1);B$0,(G)(X*1);A	J,(G)(S*1);A$12783,(G)(Y*1);B$0,(G)(V*1);AB	DIB,(G)(I*1);F	104(H),J;A$0,(G)(J*1);A	H,H;R(G)(H*1),J;w$2,J;AB	BL,(G)(H*1);A$1,E
A E,r0+24(FP)
T

TEXT ·Fn20560(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;F	20(H),G;A$-1,(E)(G*1);A	H,G;A$6,(E)(G*1);F	8(H),G;B$-4294967284,Q;B	Q,(E)(G*1);F	204(H),G;A	I,(E)(G*1);F	4(H),G;f$3,L;A	L,(E)(G*1);F	52(H),G;R(E)(G*1),I;w$2,I;AB	SIB,(E)(G*1);O	J,J;W	a0;M	G,G;U	a1;a0:F	4(J),G;A(E)(G*1),G;a1:N$200,H;A	G,(E)(H*1)
T

TEXT ·Fn2057(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;N$-8,J;A	J,J;A(G)(J*1),J;A(J)(G*1),J;F	12(J),I;A(G)(I*1),I;O	I,I;W	a0;M	I,I;M	J,J;U	a1;a0:F	8(J),I;A(I)(G*1),I;A	J,J;A(J)(G*1),J;N	I,I;a1:A	L,L;A	I,(G)(L*1);A	H,H;A	J,(G)(H*1);M	E,E
A E,r0+24(FP)
T

TEXT ·Fn20592(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	4(J),H;B$0,(E)(H*1);A	J,H;A$16842816,(E)(H*1);F	12(J),H;B$0,(E)(H*1);F	20(J),H;B$0,(E)(H*1);F	28(J),H;B$0,(E)(H*1);F	36(J),H;B$0,(E)(H*1);F	44(J),H;B$0,(E)(H*1);F	52(J),H;B$0,(E)(H*1);F	60(J),H;A$0,(E)(H*1)
T

TEXT ·Fn20609(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);O	I,I;W	a0;B	32(E),H;A$1,G;U	a2;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
B E,(g);A J,8a;P ·gcasmFwdFn20607(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a4;O	E,E;W	a1;M	G,G;U	a3;a1:B	32(H),G
A	l0+8(FP),I
N$8,I;A(G)(I*1),J;B	H,E
A	l1+12(FP),H
A	l3+20(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17997(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a4;B	32(G),H;O	E,E;AS	DL;R	DL,G
A	l3+20(FP),I
A	l2+16(FP),L
a2:O	L,L;c	a3;O	G,G;c	a3;A	L,J;A	I,(H)(J*1);A$1,G;a3:A	G,E
A E,r0+24(FP)
T
a4:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn2073(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),I;A	I,48a;F-16(I),Q;A	Q,80(E);F-80(J),X;A	X,X;A	H,S;F-4(J),Y;A(X)(G*1),X;A$1,(G)(S*1);R(G)(Y*1),S;K	S,$1;W	a0;F-32(J),S;B(S)(G*1),S;B	·_consts+200(SB),Y;B	S,(G)(Y*1);F-40(J),S;B(S)(G*1),S;B	·_consts+208(SB),Y;B	S,(G)(Y*1);F-48(J),S;B(S)(G*1),S;B	·_consts+216(SB),Y;B	S,(G)(Y*1);F-56(J),S;B(S)(G*1),S;B	·_consts+224(SB),Y;B	S,(G)(Y*1);F-64(J),S;B(S)(G*1),S;B	·_consts+232(SB),Y;B	S,(G)(Y*1);F-72(J),S;B(S)(G*1),S;B	·_consts+240(SB),Y;B	S,(G)(Y*1);F-24(J),S;B(S)(G*1),S;B	·_consts+248(SB),Y;B	S,(G)(Y*1);F-16(J),S;B(S)(G*1),S;B	·_consts+256(SB),Y;B	S,(G)(Y*1);F-8(J),S;A(S)(G*1),S;B	·_consts+264(SB),Y;A	S,(G)(Y*1);A$1263,H;U	a1;a0:A$1262,H;a1:
B	E,m+0(FP)
A	Q,52a;A	X,J;A	H,L;A	Q,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn1991(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;M	E,E
A E,r0+16(FP)
T
a2:B	32(G),H;A	52a,J;A	J,J;A(J)(H*1),E;A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn20788(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$400,J;A$9120309,H;A$751,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a0;M	E,E;U	a1;a0:A	E,60a;B	32(G),I;B	I,64a;A	E,J;M	H,H;A$200,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	60a,E;F	396(E),G;B	64a,I;A$0,(I)(G*1);F	376(E),G;A$0,(I)(G*1);F	380(E),G;AB$6,(I)(G*1);F	372(E),G;A$28,(I)(G*1);F	368(E),G;A$144,(I)(G*1);B	·_consts+1576(SB),G;A(I)(G*1),G;F	392(E),Q;A	G,(I)(Q*1);B	·_consts+1584(SB),G;B(I)(G*1),G;F	384(E),Q;B	G,(I)(Q*1);a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20800(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$400,J;A$9120309,H;A$753,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a0;M	E,E;U	a1;a0:A	E,60a;B	32(G),I;B	I,64a;A	E,J;M	H,H;A$200,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	60a,E;F	396(E),G;B	64a,I;A$0,(I)(G*1);F	376(E),G;A$0,(I)(G*1);F	380(E),G;AB$6,(I)(G*1);F	372(E),G;A$32,(I)(G*1);F	368(E),G;A$136,(I)(G*1);B	·_consts+1576(SB),G;A(I)(G*1),G;F	392(E),Q;A	G,(I)(Q*1);B	·_consts+1584(SB),G;B(I)(G*1),G;F	384(E),Q;B	G,(I)(Q*1);a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20804(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$400,J;A$9120309,H;A$755,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a0;M	E,E;U	a1;a0:A	E,60a;B	32(G),I;B	I,64a;A	E,J;M	H,H;A$200,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	60a,E;F	396(E),G;B	64a,I;A$0,(I)(G*1);F	376(E),G;A$0,(I)(G*1);F	380(E),G;AB$6,(I)(G*1);F	372(E),G;A$48,(I)(G*1);F	368(E),G;A$104,(I)(G*1);B	·_consts+1576(SB),G;A(I)(G*1),G;F	392(E),Q;A	G,(I)(Q*1);B	·_consts+1584(SB),G;B(I)(G*1),G;F	384(E),Q;B	G,(I)(Q*1);a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20808(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$400,J;A$9120309,H;A$757,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a0;M	E,E;U	a1;a0:A	E,60a;B	32(G),I;B	I,64a;A	E,J;M	H,H;A$200,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	60a,E;F	396(E),G;B	64a,I;A$0,(I)(G*1);F	376(E),G;A$0,(I)(G*1);F	380(E),G;AB$6,(I)(G*1);F	372(E),G;A$64,(I)(G*1);F	368(E),G;A$72,(I)(G*1);B	·_consts+1576(SB),G;A(I)(G*1),G;F	392(E),Q;A	G,(I)(Q*1);B	·_consts+1584(SB),G;B(I)(G*1),G;F	384(E),Q;B	G,(I)(Q*1);a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20812(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$400,J;A$9120309,H;A$759,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a0;M	E,E;U	a1;a0:A	E,60a;B	32(G),I;B	I,64a;A	E,J;M	H,H;A$200,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	60a,E;F	396(E),G;B	64a,I;A$0,(I)(G*1);F	376(E),G;A$0,(I)(G*1);F	380(E),G;AB$1,(I)(G*1);F	372(E),G;A$28,(I)(G*1);F	368(E),G;A$144,(I)(G*1);B	·_consts+1576(SB),G;A(I)(G*1),G;F	392(E),Q;A	G,(I)(Q*1);B	·_consts+1584(SB),G;B(I)(G*1),G;F	384(E),Q;B	G,(I)(Q*1);a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20815(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$400,J;A$9120309,H;A$761,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a0;M	E,E;U	a1;a0:A	E,60a;B	32(G),I;B	I,64a;A	E,J;M	H,H;A$200,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	60a,E;F	396(E),G;B	64a,I;A$0,(I)(G*1);F	376(E),G;A$0,(I)(G*1);F	380(E),G;AB$1,(I)(G*1);F	372(E),G;A$32,(I)(G*1);F	368(E),G;A$136,(I)(G*1);B	·_consts+1576(SB),G;A(I)(G*1),G;F	392(E),Q;A	G,(I)(Q*1);B	·_consts+1584(SB),G;B(I)(G*1),G;F	384(E),Q;B	G,(I)(Q*1);a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20818(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$400,J;A$9120309,H;A$763,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a0;M	E,E;U	a1;a0:A	E,60a;B	32(G),I;B	I,64a;A	E,J;M	H,H;A$200,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	60a,E;F	396(E),G;B	64a,I;A$0,(I)(G*1);F	376(E),G;A$0,(I)(G*1);F	380(E),G;AB$1,(I)(G*1);F	372(E),G;A$48,(I)(G*1);F	368(E),G;A$104,(I)(G*1);B	·_consts+1576(SB),G;A(I)(G*1),G;F	392(E),Q;A	G,(I)(Q*1);B	·_consts+1584(SB),G;B(I)(G*1),G;F	384(E),Q;B	G,(I)(Q*1);a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20821(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$400,J;A$9120309,H;A$765,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a0;M	E,E;U	a1;a0:A	E,60a;B	32(G),I;B	I,64a;A	E,J;M	H,H;A$200,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	60a,E;F	396(E),G;B	64a,I;A$0,(I)(G*1);F	376(E),G;A$0,(I)(G*1);F	380(E),G;AB$1,(I)(G*1);F	372(E),G;A$64,(I)(G*1);F	368(E),G;A$72,(I)(G*1);B	·_consts+1576(SB),G;A(I)(G*1),G;F	392(E),Q;A	G,(I)(Q*1);B	·_consts+1584(SB),G;B(I)(G*1),G;F	384(E),Q;B	G,(I)(Q*1);a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn20884(SB),$72-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
B	32(E),G;F	16(J),I;A(I)(G*1),I;A	I,60a;F	8(J),Q;A(Q)(G*1),H;A	I,J;A$112,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),E
A	60a,J
A	l2+16(FP),H
A$22,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn20708(SB);C 24a,E
B	m+0(FP),E
A	60a,J
A	l3+20(FP),H
A	l4+24(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn20708(SB);C 24a,E
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),I
A	I,I;A(I)(G*1),I;N$144,I;A(I)(G*1),I;N$12,I;A(I)(G*1),I;A	60a,H;F	108(H),Q;A	I,(G)(Q*1)
A	l5+28(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn20710(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+40(FP)
T
a0:A$1,E
A E,r0+40(FP)
T

TEXT ·Fn20907(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	8(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H
A	l0+8(FP),G
N$12,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H
A	l0+8(FP),G
N$16,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H
A	l0+8(FP),G
N$20,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn20904(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9126479,H;A$1779,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;a0:
T
a1:
T

TEXT ·Fn21052(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;A	80(E),Y;A	Y,92a;F-16(Y),V;A	V,80(E);F-4(Y),V;A$1,(G)(V*1);F-8(Y),V;A$0,(G)(V*1);F-4(Y),G;N$-8,Y;A	I,X;A	Q,S;A	G,I;A	Y,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;P ·gcasmFwdFn21053(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+32(FP)
T
a0:A	92a,H;A	H,80(G)
A E,r0+32(FP)
T

TEXT ·Fn21055(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;A	80(E),Y;A	Y,92a;F-16(Y),V;A	V,80(E);F-4(Y),V;A$0,(G)(V*1);F-8(Y),V;A$0,(G)(V*1);F-4(Y),G;N$-8,Y;A	I,X;A	Q,S;A	G,I;A	Y,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;P ·gcasmFwdFn21053(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+32(FP)
T
a0:A	92a,H;A	H,80(G)
A E,r0+32(FP)
T

TEXT ·Fn212(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;N$28,J;A(J)(G*1),J;O	J,J;W	a1;B	·_consts+8(SB),J;A(J)(G*1),J;O	J,J;c	a0
A	H,l1+12(FP)
B E,(g);P ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),G
A	l1+12(FP),J
F	8(J),I;A$775,(G)(I*1);A	J,I;A	E,(G)(I*1);B	·_consts+8(SB),I;A(G)(I*1),G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn213(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:F	8(H),E;A$2,(G)(E*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn2140(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(G)(I*1),I;O	I,I;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;W	a1
T
a0:
A	H,l1+12(FP)
F	16(J),H;A(H)(G*1),H;N$-8,H;A	H,H;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn1974(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;O	E,E;c	a3;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn2014(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:B	32(H),H
A	l1+12(FP),G
F	8(G),J;A$776,(H)(J*1);A	G,G;A	E,(H)(G*1)
T
a3:B	32(H),E
A	l1+12(FP),H
N$8,H;A$1,(E)(H*1)
T

TEXT ·Fn21472(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	H,H;W	a0;M	E,E;U	a4;a0:O	J,J;W	a1;M	E,E;U	a4;a1:B	32(E),G;F	84(H),I;A(I)(G*1),Q;F	1(Q),X;A	X,(G)(I*1);O	Q,Q;AY	a2;M	E,E;U	a4;a2:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
F	4(J),H;A	H,44a;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn18147(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),G
A	l0+8(FP),J
F	16(J),I;A$0,(G)(I*1);A	44a,I
A	l1+12(FP),L
A	L,(G)(I*1)
A	l2+16(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn21473(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a4;a3:M	E,E
A E,r0+24(FP)
T
a4:
A E,r0+24(FP)
T

TEXT ·Fn21489(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
F	4(J),H;q	32(E),H;A(H),J;B E,(g);A J,8a;P ·gcasmFwdFn17726(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H
A	l0+8(FP),G
N$8,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17726(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H
A	l0+8(FP),G
N$20,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),G
A	l0+8(FP),Q
F	24(Q),X;A(X)(G*1),J;N$28,Q;A(Q)(G*1),H;A$9129421,L;A$192,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
A$9129421,H;A$194,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:
T

TEXT ·Fn21509(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	4(J),L;A(L)(I*1),L;A	L,Q;A(Q)(I*1),Q;N$56,Q;A(Q)(I*1),Q;O	Q,Q;c	a1;N$4,L;B	64(E),X;C	Q,Q;A(L)(I*1),J;l	X,Q;AC	a4;B	56(E),I;y$4,Q;B(I)(Q*1),L;B	8(I)(Q*1),G;B	Ty4(SB),I;l	L,I;W	a3
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;c	a2;M	E,E
A E,r0+16(FP)
T
a1:B	E,I;A$1,E;a2:N$32,80(I)
A E,r0+16(FP)
T
a3:B	L,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn2167(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(G)(I*1),I;O	I,I;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;W	a1
T
a0:
A	H,l1+12(FP)
F	16(J),H;A(H)(G*1),H;N$-8,H;A	H,H;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn1974(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;O	E,E;c	a3;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn1997(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:B	32(H),H
A	l1+12(FP),G
F	8(G),J;A$776,(H)(J*1);A	G,G;A	E,(H)(G*1)
T
a3:B	32(H),E
A	l1+12(FP),H
N$8,H;A$1,(E)(H*1)
T

TEXT ·Fn21718(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	24(H),I;A(G)(I*1),I;O	I,I;W	a2
B	E,m+0(FP)
B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$9126335,J;A$83,H;A$8499445,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$57,J;A$128,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T
a2:F	8(J),I;A$4096,(G)(I*1);N$4,J;A	H,(G)(J*1);A$1,E
A E,r0+24(FP)
T

TEXT ·Fn21720(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	24(H),I;A(G)(I*1),I;K	I,$1;AN	a2
B	E,m+0(FP)
B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$9126335,J;A$95,H;A$8499494,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$57,J;A$128,H;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T
a2:F	8(J),I;A$8192,(G)(I*1);N$4,J;A	H,(G)(J*1);A$1,E
A E,r0+24(FP)
T

TEXT ·Fn22009(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	J,J;W	a0;M	G,G;U	a1;a0:B	32(E),G;F	4(J),I;A(G)(I*1),G;a1:
B	E,m+0(FP)
A	G,56a;A$112,J;A$9122042,H;A$282,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a3;A	E,60a;B	32(G),I;F	4(E),L;A	56a,Q;A	Q,(I)(L*1);A	E,J
A	l2+16(FP),H
B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn22010(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a4;B	G,E;A	60a,J;A$9122042,H;A$285,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a2:M	E,E
A E,r0+24(FP)
T
a3:M	E,E
A E,r0+24(FP)
T
a4:A	60a,E
A E,r0+24(FP)
T

TEXT ·Fn22061(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$16,J;A$9120084,H;A$65,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;c	a0;A	E,60a;B	G,E;B E,(g);P ·gcasmFwdFn22057(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G;A	60a,J;F	4(J),I;A	E,(G)(I*1);O	E,E;W	a3;A	J,E;B	H,G;a0:A	E,J;A$9120084,H;A$67,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T
a3:A	J,H
A	l0+8(FP),I
A	I,(G)(H*1);A	J,E
A E,r0+16(FP)
T

TEXT ·Fn22083(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	4(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn18694(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
N$8,J;B E,(g);A J,8a;P ·gcasmFwdFn20067(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G
A	l0+8(FP),Q
F	16(Q),X;A(X)(G*1),J;N$20,Q;A(Q)(G*1),H;A$9119998,L;A$103,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9119998,H;A$104,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;a0:
T
a1:
T

TEXT ·Fn22095(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	4(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·Fn17985(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
N$8,J;B E,(g);A J,8a;P ·gcasmFwdFn20067(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G
A	l0+8(FP),J
F	20(J),I;A(I)(G*1),H;N$32,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G
A	l0+8(FP),J
F	24(J),I;A(I)(G*1),H;N$704,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9119955,H;A$155,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;a0:
T
a1:
T

TEXT ·Fn22148(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
F	140(J),G;q	32(E),G;A(G),J;A	J,36a;N$28,J;A$32,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	36a,J;N$60,J;A$16,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	36a,J;N$76,J;A$16,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	36a,J;N$96,J;A$48,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(G),H;A	36a,G;N$92,G;A$0,(H)(G*1)
A	l0+8(FP),G
N$136,G;A$0,(H)(G*1);A$1,E
A E,r0+16(FP)
T

TEXT ·Fn22156(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
B	32(E),G;A	J,S;A(G)(S*1),S;O	S,S;c	a0;A	S,S;A(G)(S*1),G;K	G,$1;W	a1;a0:
B	E,m+0(FP)
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn22131(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;M	E,E
A E,r0+32(FP)
T
a1:M	E,E;a2:
A E,r0+32(FP)
T

TEXT ·Fn22166(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),H;F	140(J),G;A(G)(H*1),G;O	G,G;c	a0
A	J,l0+8(FP)
A	G,52a;N$8,G;A(G)(H*1),J;B E,(g);A J,8a;P ·Fn17985(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	52a,J;B E,(g);A J,8a;P ·gcasmFwdFn20067(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	52a,J;A$352,H;A$9129296,L;A$478,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18836(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
a0:B E,(g);A J,8a;P ·gcasmFwdFn22139(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn22187(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),H;F	140(J),G;A(G)(H*1),G;O	G,G;c	a0
A	J,l0+8(FP)
A	G,52a;A	G,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn18459(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	52a,J;N$4,J;B E,(g);A J,8a;P ·gcasmFwdFn20067(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	52a,J;A$144,H;A$9133386,L;A$370,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn18836(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
a0:B E,(g);A J,8a;P ·gcasmFwdFn22139(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn22190(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
F	140(J),G;q	32(E),G;A(G),J;A	J,92a;A	Q,X;M	S,S;A	S,Y;A	I,Q;A	L,I;A	H,L;A	S,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;P ·gcasmFwdFn22183(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;c	a2
A	l2+16(FP),I
A	l4+24(FP),X
A	I,V;w	X,V;O	V,V;c	a1;B	G,E;A	92a,J;A$1,H
A	l1+12(FP),L
A	l3+20(FP),Q
M	S,S;A	S,Y;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;P ·gcasmFwdFn22183(SB);C 40a,E
B	m+0(FP),G
K	40(G),$0;c	a3;a0:M	E,E
A E,r0+32(FP)
T
a1:A$1,E
A E,r0+32(FP)
T
a2:M	E,E;a3:
A E,r0+32(FP)
T

TEXT ·Fn22206(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
B	32(E),H;F	4(J),G;A(G)(H*1),H;K	H,$1;W	a0;A$1,E;U	a1;a0:
B	E,m+0(FP)
A	G,52a;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$9132964,J;A$140,H;A$9072103,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),G;A	52a,Q;A(Q)(G*1),G;K	G,$2;A$193,H;A$192,G;Ag	G,H;A$57,J;M	L,L;A	L,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;M	E,E;a1:
A E,r0+32(FP)
T
a2:M	E,E
A E,r0+32(FP)
T

TEXT ·Fn22212(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;F	20(J),I;A(I)(G*1),J;A$9129765,H;A$78,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G
A	l0+8(FP),I
N$24,I;A(I)(G*1),J;A$9129765,H;A$79,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H
A	l0+8(FP),G
N$40,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
A$9129765,H;A$81,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;a0:
T
a1:
T

TEXT ·Fn22213(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
t	AL,(E);A	X,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn22214(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;W	a0;M	H,H;U	a2;a0:B	32(G),H
A	l0+8(FP),G
F	12(G),J;A(H)(J*1),J
A	l1+12(FP),I
K	I,J;AN	a1;F	44(G),L;A$221953166,(H)(L*1);F	32(G),L;A$0,(H)(L*1);N$8,G;A$1,(H)(G*1);K	I,J;a1:BM	CL;R	CL,H;a2:A	H,E
A E,r0+32(FP)
T
a3:M	E,E
A E,r0+32(FP)
T

TEXT ·Fn22410(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);A$596,J;A$9130069,H;A$99,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a4;O	E,E;c	a2;B	32(G),H
A	l0+8(FP),G
O	G,G;W	a0;M	G,G;U	a1;a0:N$4,G;A(H)(G*1),G;a1:F	312(E),J;A$1457,(H)(J*1);F	304(E),J;A$1,(H)(J*1);F	4(E),J;A	G,(H)(J*1);U	a3;a2:M	E,E;a3:
A E,r0+16(FP)
T
a4:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn22427(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);A$596,J;A$9130069,H;A$99,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a4;O	E,E;c	a2;B	32(G),H
A	l0+8(FP),G
O	G,G;W	a0;M	G,G;U	a1;a0:N$4,G;A(H)(G*1),G;a1:F	312(E),J;A$1458,(H)(J*1);F	304(E),J;A$1,(H)(J*1);F	4(E),J;A	G,(H)(J*1);U	a3;a2:M	E,E;a3:
A E,r0+16(FP)
T
a4:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn22428(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);A$596,J;A$9130069,H;A$99,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a4;O	E,E;c	a2;B	32(G),H
A	l0+8(FP),G
O	G,G;W	a0;M	G,G;U	a1;a0:N$4,G;A(H)(G*1),G;a1:F	312(E),J;A$1459,(H)(J*1);F	304(E),J;A$1,(H)(J*1);F	4(E),J;A	G,(H)(J*1);U	a3;a2:M	E,E;a3:
A E,r0+16(FP)
T
a4:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn2264(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;c	a0;B	32(E),G;U	a2;a0:M	E,E
A E,r0+24(FP)
T
a1:AG	L;u	J;N$2,H;a2:A	J,I;q	G,I;AI(I),I;A	H,Q;k(G)(Q*1),Q;K	Q,I;W	a3;K	L,$1;W	a1;U	a0;a3:R	SIB,E;n	Q,E
A E,r0+24(FP)
T

TEXT ·Fn22697(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$392,J;A$9135405,H;A$284,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	112(E),G;A$24534988,(H)(G*1);F	56(E),G;A$1,(H)(G*1);F	64(E),G;A$0,(H)(G*1);F	60(E),G;A$16,(H)(G*1);F	68(E),G;A$8,(H)(G*1);F	80(E),G;R(H)(G*1),J;w$33,J;AB	BL,(H)(G*1);F	384(E),G;A$128,(H)(G*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn22706(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$392,J;A$9135405,H;A$286,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	112(E),G;A$24534976,(H)(G*1);F	56(E),G;A$2,(H)(G*1);F	64(E),G;A$8,(H)(G*1);F	60(E),G;A$16,(H)(G*1);F	68(E),G;A$8,(H)(G*1);F	80(E),G;R(H)(G*1),J;w$33,J;AB	BL,(H)(G*1);F	384(E),G;A$128,(H)(G*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn22707(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$392,J;A$9135405,H;A$288,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	112(E),G;A$24534976,(H)(G*1);F	56(E),G;A$2,(H)(G*1);F	64(E),G;A$8,(H)(G*1);F	60(E),G;A$5,(H)(G*1);F	68(E),G;A$8,(H)(G*1);F	80(E),G;R(H)(G*1),J;w$33,J;AB	BL,(H)(G*1);F	384(E),G;A$40,(H)(G*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn22709(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$392,J;A$9135405,H;A$290,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	112(E),G;A$24534976,(H)(G*1);F	56(E),G;A$2,(H)(G*1);F	64(E),G;A$8,(H)(G*1);F	60(E),G;A$8,(H)(G*1);F	68(E),G;A$8,(H)(G*1);F	80(E),G;R(H)(G*1),J;w$33,J;AB	BL,(H)(G*1);F	384(E),G;A$64,(H)(G*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn22711(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$392,J;A$9135405,H;A$293,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	112(E),G;A$24535000,(H)(G*1);F	56(E),G;A$4,(H)(G*1);F	64(E),G;A$8,(H)(G*1);F	60(E),G;A$16,(H)(G*1);F	68(E),G;A$1,(H)(G*1);F	80(E),G;R(H)(G*1),J;w$33,J;AB	BL,(H)(G*1);F	384(E),G;A$128,(H)(G*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn22712(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$392,J;A$9135405,H;A$295,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	112(E),G;A$24535012,(H)(G*1);F	56(E),G;A$3,(H)(G*1);F	64(E),G;A$8,(H)(G*1);F	60(E),G;A$16,(H)(G*1);F	68(E),G;A$1,(H)(G*1);F	80(E),G;R(H)(G*1),J;w$33,J;AB	BL,(H)(G*1);F	384(E),G;A$128,(H)(G*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn22778(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$32,J;A$9120403,H;A$56,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H
A	l0+8(FP),G
F	24(G),J;B(H)(J*1),J;F	24(E),I;B	J,(H)(I*1);F	16(G),J;B(H)(J*1),J;F	16(E),I;B	J,(H)(I*1);F	8(G),J;B(J)(H*1),J;F	8(E),I;B	J,(H)(I*1);A	G,G;B(H)(G*1),G;A	E,J;B	G,(H)(J*1);U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn22832(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
F	52(J),G;q	32(E),G;R(G),G;N$208,J;AT$0,G;AH	a0;A	L,G;A	I,L;A	G,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn20176(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;c	a3;M	E,E
A E,r0+24(FP)
T
a0:A	L,G;A	I,L;A	G,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn20177(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:O	E,E;W	a4;a3:A$1,E
A E,r0+24(FP)
T
a4:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn22864(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),G;F-16(G),I;A	I,80(E);F-8(G),I;B$0,(H)(I*1);F	8(J),L;F	12(J),Q;N$18,J;R(J)(H*1),J;A(L)(H*1),L;A(Q)(H*1),Q;K	J,$1;W	a0;A	L,J;M	S,S;A$1,X;U	a3;a0:F-3(J),X;AQ	X;j$-2,Q;K	X,Q;At	a1;M	S,S;U	a2;a1:F(X)(L*1),S;A	S,S;R(S)(H*1),S;O	S,S;AS	R10B;R	R10B,S;W	a2;N$2,X;K	Q,X;AY	a1;a2:j$1,J;M$1,X;N	L,J;A	X,Q;A$2,X;A	J,Y;A	L,J;A	Y,L;a3:N	Q,J;K	L,J;AJ	a4;A$1,Q;U	a8;a4:A	L,Q;R(Q)(H*1),Q;B	·_consts+1592(SB),Y;N	Q,Y;R(H)(Y*1),Y;AT$0,Y;AH	a5;N	X,L;K	L,J;AJ	a4;U	a7;a5:K	Q,$43;W	a6;N	X,L;U	a7;a6:K	Q,$45;W	a7;N	X,L;M	Q,Q;U	a8;a7:A$1,Q;a8:K	L,J;AJ	a9;A	L,Y;U	ab;a9:A	L,Y;aa:A	L,V;R(V)(H*1),V;K	V,$48;W	ab;N	X,L;K	L,J;AJ	aa;ab:K	L,J;AJ	ac;M	Z,Z;M	V,V;A$1,S;U	ag;ac:
B	E,m+0(FP)
M	V,V;M	Z,Z;U	ae;ad:
B	m+0(FP),E
ae:F(V)(L*1),d;A	d,d;q	H,d;AI(d),d;N$-48,d;K	d,$9;AN	af;q	Z,Z;AO(Z)(Z*4),Z;N	X,V;F(L)(V*1),E;A	d,d;q	d,Z;K	E,J;AJ	ad
B	m+0(FP),E
A$1,S;af:Al	Z,Z;At	ah;ag:B	Z,d;Az	Z;O	Q,Q;Av	d,Z;U	ai;ah:O	Q,Q;B$-9223372036854775808,Z;B$9223372036854775807,d;Av	d,Z;ai:F-8(G),d;A	d,d;B	Z,(H)(d*1);O	V,V;W	aj;K	L,Y;c	ak;aj:O	S,S;W	ak;F(L)(V*1),S;U	as;ak:F(X)(X*8),J;F(X)(J*2),J;K	V,J;AJ	am;AN	al;A	L,J;M	S,S;U	ao;al:O	Q,Q;B$-9223372036854775808,J;B$9223372036854775807,L;Av	L,J;B	J,(H)(d*1);am:B(H)(I*1),H;A	G,80(E);B	H,E
B E,r0+16(FP)
T
an:N	X,L;u	S;ao:A	L,Y;R(Y)(H*1),Y;B	·_consts+1600(SB),V;N	S,V;R(V)(H*1),V;K	V,Y;W	ap;K	S,$17;AJ	an;K	V,Y;ap:c	aq;AI	R11B,J;AI	R12B,L;n	L,J;N	J,J;F(J)(J*4),J;U	ar;aq:F(X)(X*1),L;F(L)(L*8),L;N	J,L;A	L,L;q	H,L;AI(L),J;N$-56,J;ar:O	J,J;At	am;O	Q,Q;B$-9223372036854775808,J;B$9223372036854775807,L;Av	L,J;B	J,(H)(d*1);U	am;as:A	S,Y;R(Y)(H*1),Y;B	·_consts+1592(SB),Z;N	Z,Y;R(H)(Y*1),Y;AT$0,Y;AH	ak;N	X,S;K	S,J;AJ	as;U	ak

TEXT ·Fn22893(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,48a;A	80(E),G;A	G,40a;N$-16,G;A	G,44a;A	G,80(E);A	H,E;A$1000000,J;A E,(g);A J,4a;P Hp233(SB);C 8a,E;A	44a,J;A	J,H;A	40a,G;N$-8,G;Aq$1000000,E,I
A	l1+12(FP),L
n	I,L;Aq$1000,L,I;C	E,L;B	48a,Q;B	L,(Q)(H*1);A	I,(Q)(G*1)
B	m+0(FP),E
B E,(g);A J,8a;P ·gcasmFwdFn37735(SB);C 16a,E;O	E,E;c	a0
B	m+0(FP),H
B	32(H),G;q	·_consts+1176(SB),G;A	E,(G);U	a1;a0:
B	m+0(FP),H
a1:A	40a,G;A	G,80(H)
A	l1+12(FP),E
A E,r0+16(FP)
T

TEXT ·Fn22984(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	16(J),G;k(H)(G*1),G;AT$3,G;AJ	a3;O$36,G;W	a2;O$18,G;c	a1
B	E,m+0(FP)
B E,(g);A J,8a;P ·gcasmFwdFn22865(SB);v 16a,X0
B	m+0(FP),H
K	40(H),$0;c	a0;Af	X0,X0
v X0,r0+16(FP)
T
a0:
v X0,r0+16(FP)
T
a1:Af	X0,X0
v X0,r0+16(FP)
T
a2:A	J,E;B(H)(E*1),E;Af	X0,X0;An	E,X0
v X0,r0+16(FP)
T
a3:A	J,E;v(H)(E*1),X0
v X0,r0+16(FP)
T

TEXT ·Fn2310(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	H,H;c	a0;F-7(J),H;R	CL,G;K	G,$53;AN	a0;A	H,H;B$15199858582094655,I;BTQ	H,I;AH	a0;B	32(E),H;B	·_consts+272(SB),I;N	I,G;R(H)(G*1),J;a0:A	J,E
A E,r0+16(FP)
T

TEXT ·Fn23164(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
C l2+24(FP),L
C l3+28(FP),I
B	32(E),G;N$4,J;A(J)(G*1),J;A	J,Q;B(G)(Q*1),Q;C	L,L;q	H,L;l	Q,L;AF	a0;M	H,H;U	a2;a0:F	36(J),L;R(G)(L*1),L;AT$1,L;AH	a1;M	H,H;U	a2;a1:F	32(J),L;u(G)(L*1);N$24,J;A(J)(G*1),J;N	J,H;a2:A	I,J;A	H,(G)(J*1);M	E,E
A E,r0+32(FP)
T

TEXT ·Fn23458(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);O	I,I;c	a0;B	32(E),G;A	I,Q;R(G)(Q*1),G;K	G,$122;c	a1;a0:B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn23421(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2
A E,r0+24(FP)
T
a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A$15642,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn23516(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;W	a2
A	l1+12(FP),G
K	G,$45;A$52,H;A$51,G;Ag	G,H
A	l0+8(FP),J
A	l2+16(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn23457(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a3;a2:M	E,E
A E,r0+24(FP)
T
a3:
A E,r0+24(FP)
T

TEXT ·Fn23483(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	120(J),I;A(I)(G*1),I;O	I,I;W	a0;A	J,I;a0:F	92(I),L;A(L)(G*1),Q;C	H,X;A	H,J;B	X,H;A$1,S;s	H,S;AT	H,Q;AJ	a1;C	Q,H;C	S,Q;Aj	Q,H;A	H,(G)(L*1);K	J,$1;W	a1
B	E,m+0(FP)
A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn22931(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;a1:
T
a2:
T

TEXT ·Fn23542(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	12(J),I;A(I)(G*1),I;F	64(I),Q;A(Q)(G*1),Q;F	68(I),X;N(G)(X*1),Q;Aw	H;O	Q,Q;AF	a1
B	E,m+0(FP)
A	H,L;A	J,H;A	I,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn23618(SB)
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:
T
a1:F	72(I),E;A(E)(G*1),E;N$108,J;A(J)(G*1),J;F(E)(H*4),E;A	E,E;A	J,(G)(E*1)
T

TEXT ·Fn23587(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,I;R(G)(I*1),I;K	I,$168;W	a2;N$32,H;q	G,H;AP(H),H;O	H,H;AF	a0;A$2,E;U	a1;a0:F	24(J),I;A(G)(I*1),I;F(I)(H*4),H;A	H,H;A(G)(H*1),H;O	H,H;At	a2;A$1,E;a1:F	20(J),H;k(G)(H*1),J;w	J,E;Aa	E,(G)(H*1);a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn23588(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	J,I;A(I)(G*1),I;F	87(I),Q;R(G)(Q*1),Q;O	Q,Q;c	a1
B	E,m+0(FP)
A	I,J;A	H,G;A	L,H;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn23059(SB)
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:
T
a1:F	104(J),E;N$108,J;A(J)(G*1),J;F(J)(J*4),J;s$2,J;N(G)(E*1),J;F-4(J),E;A	E,E;A	H,(G)(E*1);F-19(J),E;A	E,E;AB	DIB,(G)(E*1)
T

TEXT ·Fn23632(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	80(E),L;A	L,52a;F-16(L),I;A	I,80(E);F-12(L),Q;A	H,(G)(Q*1);A	I,Q;A	H,(G)(Q*1);A$9580904,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn23496(SB)
B	m+0(FP),E
K	40(E),$0;W	a0
A	l2+16(FP),G
O	G,G;W	a2
A	l0+8(FP),J
A$9581051,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn23496(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	G,E;a2:A	52a,H;A	H,80(E)
T

TEXT ·Fn23663(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;A	J,G;A(G)(E*1),G;N$276,G;A(G)(E*1),J;O	J,J;c	a0;F	44(H),J;A(J)(E*1),J;O	J,J;c	a2;a0:
T
a1:A	J,H;a2:F	48(H),J;A(J)(E*1),J;O	J,J;W	a1;N$56,H;A(H)(E*1),H;O	H,H;c	a0;N$8,H;A(H)(E*1),H;A	H,(E)(G*1);U	a0

TEXT ·Fn23695(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	7(H),J;R(G)(J*1),J;AT$0,J;AH	a1;N$44,H;A(H)(G*1),H;F	32(H),J;A(G)(J*1),I;O	I,I;c	a1;N$36,H;A(H)(G*1),H;A	I,L;A	H,(G)(L*1);O	H,H;c	a0;N$32,H;A	I,(G)(H*1);a0:A$0,(G)(J*1);a1:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn23799(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	8(J),I;A(I)(G*1),I;F	16(I),L;q	G,L;AP(L),L;O	L,L;AF	a0;N$8,I;A(I)(G*1),I;U	a1;a0:
A	J,l0+8(FP)
M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn23012(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),L
A	l0+8(FP),J
A	E,I;B	L,G
B	m+0(FP),E
a1:O	I,I;c	a2;F	16(I),L;k(G)(L*1),G;O	G,G;c	a2;A	I,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn23002(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;a2:
T
a3:
T

TEXT ·Fn23801(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	L,I;A(I)(G*1),I;F	17(I),L;R(L)(G*1),L;AT$3,L;AH	a0;N$19,I;R(G)(I*1),I;U	a1;a0:M	I,I;a1:A	J,L;A(L)(G*1),J;F	17(J),L;R(L)(G*1),L;O$144,L;c	a3
B	E,m+0(FP)
B	I,H;B E,(g);A J,8a;B H,16a;P ·gcasmFwdFn22916(SB)
B	m+0(FP),G
K	40(G),$0;c	a2
T
a2:
T
a3:F	16(J),E;Aa$4,(G)(E*1);A	J,E;B	I,(G)(E*1)
T

TEXT ·Fn23891(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	8(J),I;A(I)(G*1),I;F	16(I),L;q	G,L;AP(L),L;O	L,L;AF	a0;N$8,I;A(I)(G*1),I;U	a1;a0:
A	J,l0+8(FP)
M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn23012(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),L
A	l0+8(FP),J
A	E,I;B	L,G
B	m+0(FP),E
a1:O	I,I;c	a2;A	I,I;A(G)(I*1),H;O	H,H;c	a2;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn23002(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;a2:
T
a3:
T

TEXT ·Fn24292(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	4(J),L;A(L)(I*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:A	J,L;A(L)(I*1),L;N$28,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn24295(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);F	4(J),Q;A(Q)(I*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:A	J,Q;A(Q)(I*1),Q;N$44,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a5;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty2(SB),I;l	X,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+24(FP)
T
a3:M	E,E
A E,r0+24(FP)
T
a4:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn24296(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	4(J),L;A(L)(I*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:A	J,L;A(L)(I*1),L;N$48,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn24297(SB),$40-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),X;A	96(E),S;A	X,Y;n	S,X;K	X,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),X;F-32(Y),S;A	S,80(E);F	4(J),S;A(S)(X*1),J;O	J,J;W	a1;A$48,H;U	a2;a1:A	J,S;A(S)(X*1),S;N$52,S;q	S,X;C(X),X;B	64(E),S;l	S,X;AC	a5;B	56(E),S;y$4,X;B(S)(X*1),Y;B	8(S)(X*1),G;B	Ty7(SB),X;l	Y,X;W	a4
B	E,m+0(FP)
B(G),X;P	X
B	m+0(FP),X
K	40(X),$0;W	a3;A	E,H;B	X,E;a2:N$32,80(E);A	H,E
A E,r0+32(FP)
T
a3:M	E,E
A E,r0+32(FP)
T
a4:B	Y,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn24315(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),X;F	192(H),S;A(S)(X*1),S;O	S,S;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
U	a1;a0:
T
a1:A	S,Y;A(Y)(X*1),Y;N$40,Y;A(Y)(X*1),Y;K	Y,$16107;c	a2;B	64(E),X;C	Y,Y;l	X,Y;AC	a5;B	56(E),X;y$4,Y;B(X)(Y*1),V;B	8(X)(Y*1),G;B	Ty7(SB),X;l	V,X;W	a4;A	S,36a;B(G),X;A	J,H;A$259,L;M	I,I;A	I,Q;A	S,J;P	X
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),X
A	l0+8(FP),J
A	36a,S;a2:N$4,S;A(S)(X*1),S;O	S,S;W	a1;U	a0;a3:
T
a4:B	V,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);AA	E,E

TEXT ·Fn24323(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),H;F	192(J),G;A(G)(H*1),G;O	G,G;W	a2;M	E,E;U	a1;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:A	G,J;A(J)(H*1),J;N$4,J;A(J)(H*1),J;O$7,J;W	a3;N$4,G;A(G)(H*1),G;O	G,G;W	a2;a3:j$4,J;f$2,J;A	J,E;U	a1

TEXT ·Fn24344(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	4(J),H;k(H)(E*1),H;O	H,H;c	a0;A	J,G;A(E)(G*1),G;O	G,G;c	a0;A	G,J;A(E)(J*1),J;K	J,$-1059136595;W	a0;N$24,G;k(G)(E*1),J;K	J,H;AJ	a0;AG	H;Aa	H,(E)(G*1);a0:
T

TEXT ·Fn2436(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F-8(J),G;A	G,G;A(G)(H*1),I;O	I,I;c	a1
A	J,l0+8(FP)
B	G,32a;F	16(I),L;A(L)(H*1),H;O	H,H;c	a0;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;B	32a,G;A(G)(H*1),I;a0:A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;B	32a,G;A$0,(H)(G*1)
A	l0+8(FP),J
a1:B E,(g);A J,8a;P ·gcasmFwdFn13600(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn244(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(G)(I*1),I;O	I,I;W	a1;F	16(J),I;A(I)(G*1),I;F-8(I),L;A	L,L;A(G)(L*1),L;O	L,L;W	a0;F	16(I),H;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn195(SB)
B	m+0(FP),H
K	40(H),$0;W	a2
T
a0:F	48(L),E;B(G)(E*1),E;F	8(H),J;A$4,(G)(J*1);A	H,H;B	E,(G)(H*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn24447(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),Q;F	40(J),X;A(X)(Q*1),X;O	X,X;c	a2;F	4(X),S;A(S)(Q*1),S;C	H,Y;AT	Y,S;AH	a0;F	40(X),S;A(S)(Q*1),S;O	S,S;c	a0;N$48,X;B	64(E),Y;C	S,S;A(X)(Q*1),I;l	Y,S;AC	a4;B	56(E),Q;y$4,S;B(Q)(S*1),X;B	8(Q)(S*1),G;B	Ty13(SB),Q;l	X,Q;W	a3
B	E,m+0(FP)
B(G),Q;A$2,L;P	Q
B	m+0(FP),Q
K	40(Q),$0;W	a1;a0:
T
a1:
T
a2:
T
a3:B	X,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);AA	E,E

TEXT ·Fn24452(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	96(E),G;A	H,I;n	G,H;K	H,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),H;F-32(I),G;A	G,80(E);F	8(J),G;A(H)(G*1),J;O	J,J;c	a1
B	E,m+0(FP)
A	J,44a;B E,(g);A J,8a;P ·gcasmFwdFn24276(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),I;q	·_consts+1608(SB),I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),J;l	Q,J;W	a3;B(G),H;A	44a,J;AD$-16;P	H;AD$16
B	m+0(FP),H
K	40(H),$0;W	a2;B	H,E;a1:N$32,80(E)
T
a2:
T
a3:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:U	a5

TEXT ·Fn24525(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),H;A$24595216,E;U	a2;a0:M	E,E
A E,r0+16(FP)
T
a1:A	G,E;a2:F	4(E),G;A	G,G;A(G)(H*1),G;K	G,J;W	a3;F	12(E),G;A	G,G;R(H)(G*1),G;AT$0,G;AH	a4;a3:F	16(E),G;A	G,I;A(I)(H*1),I;O	I,I;W	a1;U	a0;a4:
A E,r0+16(FP)
T

TEXT ·Fn24538(SB),$16-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	H,H;c	a0;B	32(E),G;A	J,E;A$5381,I;U	a4;a0:O	L,L;W	a1;P Hp277(SB)
A	l2+16(FP),E
O	E,E;A	E,L;a1:c	a2;A$5381,E;M	G,G;DIVL	L;A	G,E
A E,r0+24(FP)
T
a2:P	Tdiv(SB);a3:A	Q,I;a4:A	J,Q;q	G,Q;AI(Q),Q;A	I,X;s$2,I;F(X)(I*8),I;M	I,Q;u	J;F(H)(E*1),I;K	J,I;AJ	a3;O	L,L;W	a5;A	Q,4a;P Hp277(SB)
A	l2+16(FP),E
O	E,E;A	E,L;A	4a,Q;a5:c	a6;A	Q,E;M	G,G;DIVL	L;A	G,E
A E,r0+24(FP)
T
a6:P	Tdiv(SB);AA	E,E

TEXT ·Fn24551(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;F	1996(J),L;A	L,L;A(L)(I*1),Q;O	Q,Q;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	L,32a;U	a2;a0:F	2004(J),E;A$0,(I)(E*1);F	2008(J),E;A$0,(I)(E*1);B$0,(I)(L*1)
T
a1:
A	l0+8(FP),J
B	32a,L;A	28a,Q;a2:F	4(Q),X;N$12,Q;A(Q)(I*1),Q;B	·_consts+1608(SB),S;q	I,S;C(S),S;B	64(E),Y;A(X)(I*1),I;l	Y,S;AC	a5;B	56(E),X;y$4,S;B(X)(S*1),Y;B	8(X)(S*1),G;B	Ty3(SB),X;l	Y,X;W	a4;A	Q,28a;B(G),H;A	I,J;P	H
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),I;A	28a,L;O	L,L;W	a1
A	l0+8(FP),J
B	32a,L;U	a0;a3:
T
a4:B	Y,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);AA	E,E

TEXT ·Fn24616(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	80(E),G;F-16(G),Q;B	32(E),X;A	Q,80(E);O	I,I;c	a0;N$8,I;A(I)(X*1),I;N$4,I;A(I)(X*1),I;U	a1;a0:M	I,I;a1:
B	E,m+0(FP)
A	G,52a;N$-12,G;A	H,(X)(G*1);A	Q,G;A	L,(X)(G*1);A	I,J;A$8605243,H;A	Q,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;M	E,E
A E,r0+24(FP)
T
a2:A	52a,H;A	H,80(G);M	E,E
A E,r0+24(FP)
T

TEXT ·Fn24656(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;N$8,H;A(G)(H*1),H;N$277,J;k(G)(J*1),I;w$4096,I;Aa	I,(G)(J*1);F	24(H),J;B$0,(G)(J*1);F	48(H),J;AB$0,(G)(J*1);F	32(H),J;F	44(H),I;A$4096,(G)(I*1);F	40(H),I;A$0,(G)(I*1);A	J,J;B$0,(G)(J*1);N$66,H;R(G)(H*1),J;j$252,J;AB	BL,(G)(H*1);M	E,E
A E,r0+16(FP)
T

TEXT ·Fn24692(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);O	L,L;c	a4
B	E,m+0(FP)
B	32(E),G;F	36(I),Q;A(Q)(G*1),X;O	X,X;W	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	Q,60a;N$16,I;A(I)(G*1),J;A$9137603,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37934(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),Q;A	60a,X;A	E,(Q)(X*1);O	E,E;c	a3
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
A	E,X;B	G,E;a0:A	X,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn37944(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:
A E,r0+24(FP)
T
a3:A$-1,E
A E,r0+24(FP)
T
a4:A$-2,E
A E,r0+24(FP)
T

TEXT ·Fn24708(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	J,J;c	a3;B	32(E),G;O	H,H;c	a2;A	J,I;R(I)(G*1),I;O	L,L;c	a1;O	I,I;c	a0;F	1(J),Q;A	L,E;U	ab;a0:A	L,E;U	a8;a1:A	L,E;U	a8;a2:w	J,H;O	H,H;AV	SIB;R	SIB,I;O	L,L;AS	R8B;R	R8B,Q;j	Q,I;U	a5;a3:M	E,E;a4:j$1,E
A E,r0+24(FP)
T
a5:O	I,I;W	a6;M	E,E;U	a4;a6:N	L,J;A	J,J;R(J)(G*1),G;K	G,$59;AC	a7;M	E,E;U	a4;a7:A	G,H;B$576460756598400513,E;AR	H,E;U	a4;a8:O	L,L;W	a9;A	E,L;A$1,I;U	a5;a9:B	·_consts+1616(SB),Q;F(Q)(I*1),X;R(X)(G*1),X;A	H,S;R(S)(G*1),S;N	S,Q;R(Q)(G*1),Q;K	Q,X;AV	R8B;R	R8B,I;A	E,L;U	a5;aa:u	Q;A	X,H;A	S,L;ab:B	·_consts+1616(SB),X;N	X,I;R(I)(G*1),I;A	H,S;R(S)(G*1),S;N	S,X;R(X)(G*1),X;K	X,I;W	ad;A	Q,I;R(I)(G*1),I;F	1(H),X;F-1(L),S;O	I,I;c	ac;K	L,$1;W	aa;A	S,L;A	X,H;U	a8;ac:A	S,L;A	X,H;U	a8;ad:A	E,L;M	I,I;U	a5

TEXT ·Fn24722(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(H),I;A(I)(G*1),L;F	8(H),Q;A(Q)(G*1),Q;K	Q,L;AC	a0;A	H,H;A(H)(G*1),X;F	1(X),S;A	S,(G)(H*1);A	X,H;AB	BL,(G)(H*1);u(G)(I*1);K	Q,L;a0:BM	CL;R	CL,E
A E,r0+16(FP)
T

TEXT ·Fn24750(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	16(J),H;A(H)(E*1),G;O	G,G;c	a0;F	444(G),J;A(J)(E*1),I;O	I,I;c	a0;F-1(I),L;A	L,(E)(J*1);K	I,$1;W	a0;N$8,G;A$0,(E)(G*1);a0:A$0,(E)(H*1)
T

TEXT ·Fn24796(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;A	J,L;A(L)(I*1),J;O	J,J;c	a1;A$0,(I)(L*1);F	12(J),L;A(L)(I*1),Q;O	Q,Q;c	a0;F-1(Q),X;A	X,(I)(L*1);K	Q,$1;W	a1;a0:B	·_consts+1608(SB),L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),I;l	Q,I;W	a3
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a2;a1:
T
a2:
T
a3:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);AA	E,E

TEXT ·Fn2481(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	32(J),I;A(I)(G*1),Q;K	Q,$8192;W	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	I,60a;F	28(J),I;A(I)(G*1),G;F	36(J),H;A	G,J;A$8192,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11217(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),G
A	l1+12(FP),H
A	l0+8(FP),J
A	60a,I;M	Q,Q;a0:F(Q)(J*1),E;F	36(E),E;A	E,E;AB	CL,(G)(E*1);F	1(Q),E;A	E,(G)(I*1)
T
a1:
T

TEXT ·Fn24812(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,48a;F-48(H),G;A	G,52a;A	G,80(E);N$-32,H;A$26781864,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37733(SB);C 16a,E;O	E,E;W	a0
B	m+0(FP),H
B	32(H),H;B	H,64a;A	48a,G;F-32(G),I;N$-24,G;A(G)(H*1),E;B(I)(H*1),H;B	H,56a;A$1000,J;A E,(g);A J,4a;P Hp233(SB);C 8a,E;A	48a,L;B	64a,H;A	E,I;B	56a,G
B	m+0(FP),E
U	a1;a0:
B	m+0(FP),E
A	52a,J;B E,(g);A J,8a;P ·gcasmFwdFn37732(SB);C 16a,E
B	m+0(FP),E
B	32(E),H;A	52a,G;A	G,G;A	48a,L;F-40(L),I;B(G)(H*1),G;A(I)(H*1),I;a1:F-16(L),Q
A	l0+8(FP),J
F	1096(J),X;F	1104(J),S;A	I,(H)(S*1);A	X,I;B	G,(H)(I*1);A	Q,80(E);B(H)(S*1),G;F-8(L),I;B	G,(H)(I*1);F	1096(J),G;B(G)(H*1),G;A	Q,I;B	G,(H)(I*1)
A	l1+12(FP),H
A	Q,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn24811(SB)
B	m+0(FP),G
K	40(G),$0;c	a2
T
a2:A	48a,E;A	E,80(G)
T

TEXT ·Fn24841(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);F	4(L),Q;B	·_consts+1608(SB),X;q	I,X;C(X),X;B	64(E),S;A(I)(Q*1),J;l	S,X;AC	a6;B	56(E),I;y$4,X;B(X)(I*1),S;B	8(X)(I*1),G;B	Ty3(SB),I;l	S,I;W	a5
B	E,m+0(FP)
A	L,l2+16(FP)
A	Q,28a;B(G),H;P	H
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I;A	28a,L;A$0,(I)(L*1);B	·_consts+1608(SB),L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty3(SB),J;l	Q,J;W	a3;B(G),H
A	l2+16(FP),J
P	H
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:N$32,80(H)
T
a3:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:B	S,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn24845(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:
B	E,m+0(FP)
F-32(Q),I;B	32(E),L;A	I,80(E);O	J,J;c	a1;A	J,I;A(L)(I*1),I;O	I,I;c	a1
A	J,l0+8(FP)
B E,(g);A J,8a;P ·gcasmFwdFn24736(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),L
A	l0+8(FP),J
a1:q	·_consts+1608(SB),L;C(L),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),I;l	Q,I;W	a4;B(G),H;AD$-16;P	H;AD$16
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:N$32,80(H)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:U	a6

TEXT ·Fn24901(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F	16(J),G;q	32(E),G;A(G),J;A$8746239,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;B	32(G),Q
A	l1+12(FP),X
A	X,X;AB$0,(Q)(X*1);O	E,E;c	a2;A	E,60a;B	X,64a
A	l0+8(FP),J
A	E,H;M	L,L;A	L,I;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn24830(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(G),H;A	60a,G;n$-128,G;A(H)(G*1),G;B	64a,J;q	J,H;O	G,G;AV(H)
A E,r0+16(FP)
T
a2:A$2,E
A E,r0+16(FP)
T

TEXT ·Fn24914(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),H;A	96(E),G;A	H,I;n	G,H;K	H,$65536;AF	a0;P Hp18(SB);U	a5;a0:
B	E,m+0(FP)
A	L,l2+16(FP)
F-32(I),H;A	H,80(E);A	L,J;B E,(g);A J,8a;P ·Fn25153(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l2+16(FP),J
N$16,J;B E,(g);A J,8a;P ·Fn25153(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I;q	·_consts+1608(SB),I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),J;l	Q,J;W	a3;B(G),H
A	l2+16(FP),J
AD$-16;P	H;AD$16
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:N$32,80(H)
T
a3:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:U	a5

TEXT ·Fn24926(SB),$96-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;B	G,80a;A	80(E),J;A	J,48a;F-96(J),G;A	G,80(E);F-92(J),G;A	G,52a;N$-76,J;M	H,H;A$76,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	48a,J;F-84(J),G;B$1167088121787636990,I;B	80a,Q;B	I,(Q)(G*1);A	52a,H;A	H,G;B$-1167088121787636991,I;B	I,(Q)(G*1)
A	l2+16(FP),L
O	L,L;c	a5;F-72(J),G;A(G)(Q*1),I;F-76(J),X;A(X)(Q*1),S;F(S)(L*8),Y;A	Y,(Q)(X*1);A	L,X;f$29,X;F-4(J),V;A	V,76a;K	S,Y;BA	R10B;R	R10B,S;N	S,I;N	X,I;A	I,(Q)(G*1);A(V)(Q*1),G;O	G,G;c	a2;F(L)(G*1),I;w	L,I;F(J)(G*1),X;F-68(X),X;K	I,$64;AJ	a1;A	G,64a;F-64(G),I;AQ	I;O	I,I;c	a0
B	m+0(FP),E
A	X,J
A	l1+12(FP),H
A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);A	52a,H;A	48a,J;a0:F-68(J),G;A	G,56a
B	m+0(FP),E
A	H,J;A	G,H;A$1,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn20622(SB)
A	l1+12(FP),G
A	64a,I;n	I,G;A	G,72a
B	m+0(FP),E
B	32(E),G;B	G,80a;A	56a,J;M	H,H;A$68,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	72a,H;N$64,H
A	l2+16(FP),G
A	64a,I;F(I)(G*1),L;F-64(L),L;A	48a,J;A	76a,V;A	H,E;B	80a,Q;A	52a,H;U	a3;a1:
B	m+0(FP),E
A	X,J
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);A	76a,G
A	l2+16(FP),I
B	80a,Q;N	I,(Q)(G*1);A	52a,H;U	a5;a2:
A	l1+12(FP),E
a3:A	L,G;f$6,G;O	G,G;c	a4;A	L,68a;A	E,60a;A	H,J;A	E,H;A	G,L
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn20622(SB);A	68a,L;A	L,G;j$-64,G
B	m+0(FP),E
B	32(E),Q;A	60a,I;N	I,G;j$63,L;A	52a,H;A	48a,J;A	76a,V;A	G,E;a4:O	L,L;c	a5;A	L,(Q)(V*1);N$-68,J;A	E,H
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);A	52a,H;a5:
B	m+0(FP),E
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn20624(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a6;M	E,E
A E,r0+24(FP)
T
a6:A	48a,H;A	H,80(G);M	E,E
A E,r0+24(FP)
T

TEXT ·Fn24976(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	278(J),G;R(G)(H*1),G;AT$0,G;AJ	a0;F	212(J),G;A	G,G;A(G)(H*1),I;O	I,I;c	a2;F	220(J),L;A(L)(H*1),Q;U	a4;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:
B	E,m+0(FP)
F	216(J),G;A$0,(H)(G*1);F	277(J),G;k(H)(G*1),I;w$512,I;Aa	I,(H)(G*1);F	199(J),G;R(G)(H*1),I;j$253,I;AB	SIB,(H)(G*1);B E,(g);A J,8a;P ·gcasmFwdFn24970(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a3:A	I,Q;A	S,I;a4:A	I,X;A(X)(H*1),S;A	Q,(H)(X*1);O	S,S;W	a3;A	I,(H)(L*1);A$0,(H)(G*1);U	a2

TEXT ·Fn25017(SB),$40-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),X;A	96(E),S;A	X,Y;n	S,X;K	X,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),X;F-32(Y),S;A	S,80(E);F	4(H),S;A(S)(X*1),H;O	H,H;W	a1;A$23,H;U	a2;a1:A	H,S;A(S)(X*1),S;N$16,S;q	S,X;C(X),X;B	64(E),S;l	S,X;AC	a5;B	56(E),S;y$4,X;B(S)(X*1),Y;B	8(S)(X*1),G;B	Ty7(SB),X;l	Y,X;W	a4
B	E,m+0(FP)
B(G),X;P	X
B	m+0(FP),X
K	40(X),$0;W	a3;A	E,H;B	X,E;a2:N$32,80(E);A	H,E
A E,r0+32(FP)
T
a3:M	E,E
A E,r0+32(FP)
T
a4:B	Y,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn25018(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	4(H),L;A(L)(I*1),H;O	H,H;W	a1;A$23,H;U	a2;a1:A	H,L;A(L)(I*1),L;N$20,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn25022(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a8;a0:F-32(Q),I;A	I,80(E);O	H,H;c	a2;A	H,I;A(L)(I*1),I;N$24,I;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a7;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty8(SB),I;l	Q,I;W	a6
B	E,m+0(FP)
A	H,l1+12(FP)
B(G),I;P	I
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I;q	·_consts+1608(SB),I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty3(SB),J;l	Q,J;W	a4;B(G),H
A	l1+12(FP),J
P	H
B	m+0(FP),H
K	40(H),$0;c	a3;a1:
T
a2:B	E,H;a3:N$32,80(H)
T
a4:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:AA	E,E;U	a8

TEXT ·Fn25028(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	4(H),L;A(L)(I*1),H;O	H,H;W	a1;B$-1,H;U	a2;a1:A	H,L;A(L)(I*1),L;N$20,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty14(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;B	E,H;B	I,E;a2:N$32,80(E);B	H,E
B E,r0+16(FP)
T
a3:M	E,E
B E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn25058(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
O	L,L;W	a0;M	G,G;U	a2;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	L,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;K	E,$8000000;AC	a1;A$43,E;U	a3;a1:
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
A	E,G
B	m+0(FP),E
a2:N$804,J;R	CL,H;A	G,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn25168(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a4;a3:
A E,r0+24(FP)
T
a4:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn25081(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F	16(J),G;q	32(E),G;A(G),J;A$8746156,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;B	32(G),Q
A	l1+12(FP),X
A	X,X;AB$0,(Q)(X*1);O	E,E;c	a2;A	E,60a;B	X,64a
A	l0+8(FP),J
A	E,H;M	L,L;A	L,I;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn24830(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(G),H;A	60a,G;N$108,G;A(H)(G*1),G;B	64a,J;q	J,H;O	G,G;AV(H)
A E,r0+16(FP)
T
a2:A$2,E
A E,r0+16(FP)
T

TEXT ·Fn25115(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),H;A	96(E),G;A	H,I;n	G,H;K	H,$65536;AF	a0;P Hp18(SB);U	a5;a0:
B	E,m+0(FP)
A	L,l2+16(FP)
B	32(E),H;F-32(I),G;A	G,80(E);B	·_consts+1624(SB),G;N	L,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn25070(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l2+16(FP),J
N$7196,J;B E,(g);A J,8a;P ·Fn25153(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I;q	·_consts+1608(SB),I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),J;l	Q,J;W	a3;B(G),H
A	l2+16(FP),J
AD$-16;P	H;AD$16
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:N$32,80(H)
T
a3:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:U	a5

TEXT ·Fn25153(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(Q),L;A	L,80(E);A	J,L;B	·_consts+1608(SB),Q;q	I,Q;C(Q),Q;B	64(E),X;A(I)(L*1),I;l	X,Q;AC	a3;B	56(E),X;y$4,Q;B(X)(Q*1),S;B	8(X)(Q*1),G;B	Ty3(SB),Q;l	S,Q;W	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	L,24a;B(G),H;A	I,J;P	H
B	m+0(FP),H
K	40(H),$0;c	a1
T
a1:B	32(H),E
A	l0+8(FP),G
N$8,G;A$0,(E)(G*1);B	24a,G;B$0,(E)(G*1);N$32,80(H)
T
a2:B	S,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn25161(SB),$24-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,I;A(G)(I*1),I;O	I,I;c	a1;N$8,J;A(J)(G*1),J;O	J,J;W	a0
A	H,l1+12(FP)
B	G,8a;A	I,4a;A	J,0a;P Hp277(SB);A	0a,E;O	E,E
A	l1+12(FP),H
B	8a,G;A	E,J;A	4a,I;a0:c	a5;A	H,E;B	G,L;M	G,G;DIVL	J;F(I)(G*4),G;U	a3;a1:M	E,E;a2:
A E,r0+16(FP)
T
a3:A	G,G;A(L)(G*1),G;O	G,G;c	a4;F	8(G),J;A(L)(J*1),J;K	J,H;W	a3;F	4(G),H;A(H)(L*1),E;U	a2;a4:M	E,E;U	a2;a5:P	Tdiv(SB);AA	E,E

TEXT ·Fn25171(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),H;B	H,80a;R	Popcnt(SB),G;O	G,G;M	E,E;U	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:A	E,24a;A	J,28a;F	32(J),I;F	24(J),L;F	16(J),Q;F	8(J),X;B(I)(H*1),I;B(L)(H*1),L;B(Q)(H*1),Q;B	Q,40a;B(X)(H*1),X;B	X,32a;O	G,G;c	a2;BI	I,I;O	G,G;U	a3;a2:B	L,48a;B	I,E;B E,(g);P ·gcasmBitsOnesCount64(SB);B 8a,E;R	Popcnt(SB),H;O	H,H;B	80a,H;R	Popcnt(SB),G;A	28a,J;B	48a,L;B	40a,Q;B	32a,X;B	E,I;A	24a,E;a3:B	I,72a;c	a4;BI	L,L;O	G,G;U	a5;a4:B	L,E;B E,(g);P ·gcasmBitsOnesCount64(SB);B 8a,E;R	Popcnt(SB),H;O	H,H;B	80a,H;R	Popcnt(SB),G;A	28a,J;B	72a,I;B	40a,Q;B	32a,X;B	E,L;A	24a,E;a5:B	L,64a;c	a6;BI	Q,Q;O	G,G;U	a7;a6:B	Q,E;B E,(g);P ·gcasmBitsOnesCount64(SB);B 8a,E;R	Popcnt(SB),H;O	H,H;B	80a,H;R	Popcnt(SB),G;A	28a,J;B	72a,I;B	64a,L;B	32a,X;B	E,Q;A	24a,E;a7:c	a8;BI	X,X;U	a9;a8:B	Q,56a;B	X,E;B E,(g);P ·gcasmBitsOnesCount64(SB);B 8a,E;B	80a,H;R	Popcnt(SB),G;A	28a,J;B	72a,I;B	64a,L;B	56a,Q;B	E,X;A	24a,E;a9:N	E,X;N	X,Q;N	Q,L;A	J,J;A(H)(J*1),J;F(I)(L*1),E;O	J,J;W	a1
A E,r0+16(FP)
T

TEXT ·Fn25208(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),H;A	96(E),G;A	H,I;n	G,H;K	H,$65536;AF	a0;P Hp18(SB);U	a5;a0:
B	E,m+0(FP)
A	L,l2+16(FP)
F-32(I),H;A	H,80(E);F	96(L),J;B E,(g);A J,8a;P ·gcasmFwdFn24276(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l2+16(FP),J
n$-128,J;B E,(g);A J,8a;P ·gcasmFwdFn24276(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I;q	·_consts+1608(SB),I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),J;l	Q,J;W	a3;B(G),H
A	l2+16(FP),J
AD$-16;P	H;AD$16
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:N$32,80(H)
T
a3:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:U	a5

TEXT ·Fn25264(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	H,Q;AB$0,(G)(Q*1);F	4(J),Q;A(G)(Q*1),Q;K	Q,$1;W	a0;A$4,I;U	a1;a0:K	Q,$2;W	a2;A$8,I;a1:
B	E,m+0(FP)
F	24(J),X;N(G)(X*1),I;A	Q,J;A	H,G;A	I,H;A	L,Q;A	G,L;A	Q,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn25400(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2
T
a2:
T

TEXT ·Fn25265(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),G;F-48(G),I;A	I,80(E);A	I,L;AB$0,(H)(L*1);A	J,Q;R(Q)(H*1),X;O	X,X;W	a0;M	X,X;U	ae;a0:
A	J,l0+8(FP)
B	Q,24a;F	1(J),S;A	I,Y;M	V,V;M	Z,Z;M	d,d;U	a2;a1:u	S;A	J,d
A	l0+8(FP),J
A	X,J;A	Z,X;A	J,Z
A	l0+8(FP),J
a2:F-48(X),J;R	BL,J;K	J,$9;AN	a4;R	R15B,J;O	J,J;AV	R15B;R	R15B,d;O	Z,Z;AS	R8B;R	R8B,Q;O	Q,d;W	a8;N	J,J;F(J)(J*4),J;R	R9B,Q;F(J)(Q*1),J;F-48(J),J;K	J,$255;AN	a7;A	I,Q;AB	BL,(H)(Q*1);O	Z,Z;c	a3;B	24a,Q;A$1,X;U	a5;a3:K	V,$3;AY	a6;u	V;B	24a,Q;A$1,X;U	a5;a4:R	R9B,J;K	J,$46;W	ad;O	Z,Z;c	ac;K	V,$4;c	ab;F	1(I),X;AB$0,(H)(X*1);u	I;M	J,J;M	X,X;a5:A	S,Z;R(H)(Z*1),Z;O	Z,Z;W	a1;U	a9;a6:
A	l0+8(FP),J
A	Y,I;B	24a,Q;M	X,X;U	ae;a7:
A	l0+8(FP),J
A	Y,I;B	24a,Q;M	X,X;U	ae;a8:
A	l0+8(FP),J
A	Y,I;B	24a,Q;M	X,X;U	ae;a9:K	V,$4;AF	aa
A	l0+8(FP),J
A	Y,I;M	X,X;U	ae;aa:F-4(G),J;A(H)(L*1),I;A	J,J;A	I,(H)(J*1)
A	l0+8(FP),J
A	Y,I;A$1,X;U	ae;ab:
A	l0+8(FP),J
A	Y,I;M	X,X;U	ae;ac:
A	l0+8(FP),J
A	Y,I;M	X,X;U	ae;ad:
A	l0+8(FP),J
A	Y,I;M	X,X;ae:F-32(G),S;A	S,80(E);O	X,X;AY	ag;A	I,80(E);F-40(G),I;B$0,(H)(I*1);B$0,(H)(L*1);R(Q)(H*1),Q;O	Q,Q;c	ai;K	Q,$58;W	af;F	1(J),X;R(X)(H*1),X;K	X,$58;W	c8;u	J;af:B	L,24a;A	I,20a;M	X,X;M	Y,Y;U	ak;ag:A$1,H;ah:A	G,80(E);A	H,E
A E,r0+16(FP)
T
ai:A	S,80(E);O	Q,Q;BK	BL;R	BL,H;U	ah;aj:A	Q,X;A	L,Q;A	Z,Y;B	24a,L;ak:F-48(Q),V;R	R12B,V;R	R8B,Q;F(G)(X*1),Z;F-48(Z),Z;K	V,$10;AJ	ax;F-46(Q),V;K	V,$12;AY	aw;K	Q,$46;c	bo;K	Q,$58;W	c7;O	Y,Y;W	bn;F	1(J),Q;R(H)(Q*1),Q;O	Q,Q;c	c9;F-48(Q),Y;R	R11B,Y;F	1(J),V;K	Y,$10;AJ	al;R	R8B,Y;K	Y,$46;c	bm;F-65(Y),d;K	d,$5;AC	al;N$-97,Y;K	Y,$5;AN	bl;al:B	·_consts+1632(SB),Y;N	Y,Q;R(H)(Q*1),Q;F	2(J),d;R(H)(d*1),d;j$15,Q;O	d,d;c	bk;F-48(d),L;R	DIB,L;K	L,$10;AJ	ao;R	R15B,L;F-46(L),I;K	I,$12;AY	am;K	L,$46;c	b8;K	L,$58;W	bj;N$3,J;A	20a,I;A	Q,L;U	av;am:F-65(L),I;K	I,$5;AC	an;F-97(L),I;K	I,$5;AN	bj;an:A	20a,I;ao:F(Y)(d*1),L;R(H)(L*1),L;j$15,L;s$4,Q;F	3(J),d;R(H)(d*1),d;w	L,Q;O	d,d;c	bi;F-48(d),L;R	DIB,L;K	L,$10;AJ	ar;R	R15B,L;F-46(L),I;K	I,$12;AY	ap;K	L,$46;c	b9;K	L,$58;W	bh;N$4,J;A	20a,I;A	Q,L;U	av;ap:F-65(L),I;K	I,$5;AC	aq;F-97(L),I;K	I,$5;AN	bh;aq:A	20a,I;ar:F(Y)(d*1),L;R(H)(L*1),L;j$15,L;s$4,Q;F	4(J),d;R(H)(d*1),d;w	L,Q;O	d,d;c	bg;F-48(d),L;R	DIB,L;K	L,$10;AJ	au;R	R15B,L;F-46(L),I;K	I,$12;AY	as;K	L,$46;c	ba;K	L,$58;W	bf;N$5,J;A	20a,I;A	Q,L;U	av;as:F-65(L),I;K	I,$5;AC	at;F-97(L),I;K	I,$5;AN	bf;at:A	20a,I;au:F(Y)(d*1),L;R(L)(H*1),L;j$15,L;s$4,Q;F	5(J),Y;R(Y)(H*1),Y;w	Q,L;O	Y,Y;c	be;F-48(Y),Q;R	R8B,Q;K	Q,$10;AJ	bd;R	R11B,Q;K	Q,$58;W	bb;N$6,J;av:A	Z,Q;U	b7;aw:F-65(Q),V;K	V,$5;AC	ax;F-97(Q),V;K	V,$5;AN	c7;ax:B	·_consts+1632(SB),V;N	V,Q;R(Q)(H*1),Q;F	1(J),d;R(H)(d*1),d;j$15,Q;O	d,d;c	c5;F-48(d),L;R	DIB,L;K	L,$10;AJ	b0;R	R15B,L;F-46(L),I;K	I,$12;AY	ay;K	L,$46;c	bp;K	L,$58;W	c4;N$2,J;A	20a,I;A	Q,L;A	Z,Q;A	Y,Z;U	b7;ay:F-65(L),I;K	I,$5;AC	az;F-97(L),I;K	I,$5;AN	c4;az:A	20a,I;b0:F(V)(d*1),L;R(H)(L*1),L;j$15,L;s$4,Q;F	2(J),d;R(H)(d*1),d;w	L,Q;O	d,d;c	c3;F-48(d),L;R	DIB,L;K	L,$10;AJ	b3;R	R15B,L;F-46(L),I;K	I,$12;AY	b1;K	L,$46;c	bq;K	L,$58;W	c2;N$3,J;A	20a,I;A	Q,L;A	Z,Q;A	Y,Z;U	b7;b1:F-65(L),I;K	I,$5;AC	b2;F-97(L),I;K	I,$5;AN	c2;b2:A	20a,I;b3:F(V)(d*1),L;R(H)(L*1),L;j$15,L;s$4,Q;F	3(J),d;R(H)(d*1),d;w	L,Q;O	d,d;c	c1;F-48(d),L;R	DIB,L;K	L,$10;AJ	b6;R	R15B,L;F-46(L),I;K	I,$12;AY	b4;K	L,$46;c	br;K	L,$58;W	c0;N$4,J;A	20a,I;A	Q,L;A	Z,Q;A	Y,Z;U	b7;b4:F-65(L),I;K	I,$5;AC	b5;F-97(L),I;K	I,$5;AN	c0;b5:A	20a,I;b6:F(V)(d*1),L;R(H)(L*1),L;j$15,L;s$4,Q;F	4(J),V;R(H)(V*1),V;w	L,Q;O	V,V;c	bz;F-48(V),L;R	DIB,L;K	L,$10;AJ	by;R	R12B,L;K	L,$58;W	bt;N$5,J;A	Q,L;A	Z,Q;A	Y,Z;b7:K	X,$14;AN	c8;A	L,Y;f$8,L;A	Q,Q;AB	DIB,(H)(Q*1);F(X)(G*1),L;F-47(L),L;A	L,L;AB	R11B,(H)(L*1);A	J,L;R(L)(H*1),L;F	2(X),Q;O	L,L;W	aj;U	bs;b8:A	Z,J;A	20a,I;B	24a,L;U	bu;b9:A	Z,J;A	20a,I;B	24a,L;U	bu;ba:A	Z,J;A	20a,I;B	24a,L;U	bu;bb:K	Q,$46;W	bc;A	Z,J;B	24a,L;U	bu;bc:M	Q,Q;U	ai;bd:M	Q,Q;U	ai;be:A	L,Q;B	24a,L;U	bk;bf:M	Q,Q;U	ai;bg:B	24a,L;U	bk;bh:M	Q,Q;U	ai;bi:B	24a,L;U	bk;bj:M	Q,Q;U	ai;bk:A	Z,J;U	c6;bl:M	Q,Q;U	ai;bm:A	Z,J;U	bu;bn:M	Q,Q;U	ai;bo:A	J,V;A	Z,J;A	Y,Z;U	bu;bp:A	20a,I;B	24a,L;A	J,V;A	Z,J;A	Y,Z;U	bu;bq:A	20a,I;B	24a,L;A	J,V;A	Z,J;A	Y,Z;U	bu;br:A	20a,I;B	24a,L;A	J,V;A	Z,J;A	Y,Z;U	bu;bs:B	24a,L;A	Q,X;U	c9;bt:K	L,$46;W	bx;B	24a,L;A	J,V;A	Z,J;A	Y,Z;bu:K	X,$12;AN	bw;A	80(E),Q;F-4(Q),Y;AB$0,(H)(Y*1);A	V,d;R(d)(H*1),d;O	d,d;W	bv;M	J,J;U	cv;bv:A	S,8a;u	V;N$-4,Q;B	E,32a;M	E,E;A	E,12a;M	E,E;A	E,16a;M	E,E;A	E,4a;B	32a,E;U	cj;bw:M	Q,Q;U	ai;bx:M	Q,Q;U	ai;by:M	Q,Q;U	ai;bz:A	Z,J;B	24a,L;A	Y,Z;U	c6;c0:M	Q,Q;U	ai;c1:A	Z,J;B	24a,L;A	Y,Z;U	c6;c2:M	Q,Q;U	ai;c3:A	Z,J;B	24a,L;A	Y,Z;U	c6;c4:M	Q,Q;U	ai;c5:A	Z,J;A	Y,Z;c6:K	X,$14;AN	c8;A	Q,Y;f$8,Q;A	J,J;AB	R8B,(H)(J*1);F(X)(G*1),J;F-47(J),J;A	J,J;AB	R11B,(H)(J*1);N$2,X;U	c9;c7:M	Q,Q;U	ai;c8:M	Q,Q;U	ai;c9:O	Z,Z;c	cb;K	X,$16;c	c8;F(G)(X*1),J;A	J,Q;n	Z,J;N$-48,J;O	J,J;Ac	cc;n	Q,Z;F	48(Z),X;A	J,Y;j$3,J;K	X,$-4;AN	ca;A$-1,X;U	ch;ca:A$1,X;U	cd;cb:K	X,$16;W	c8;cc:F-20(G),J;B(I)(H*1),I;F-12(G),X;B	I,(H)(X*1);B(H)(L*1),I;A	J,J;B	I,(H)(J*1);A$1,Q;U	ai;cd:A	G,Y;n	X,G;n	X,Q;N$-32,G;N$-48,Q;U	cf;ce:AG	J;AG	G;AG	Q;cf:A	G,X;A	Q,V;R(H)(V*1),Z;AB	R13B,(H)(X*1);AB$0,(H)(V*1);K	J,$1;W	ce;A	Y,G;U	cc;cg:A	Z,Y;A	V,X;ch:F(G)(X*1),V;F-32(V),V;F(X)(Q*1),Z;F-48(Z),Z;A	V,V;A	Z,Z;R(H)(Z*1),d;AB	R15B,(H)(V*1);AB$0,(H)(Z*1);F(Q)(X*1),V;F-49(V),V;F(G)(X*1),Z;F-33(Z),Z;A	Z,Z;A	V,V;R(V)(H*1),d;AB	R15B,(H)(Z*1);AB$0,(H)(V*1);F(Q)(X*1),V;F-50(V),V;A	V,V;R(V)(H*1),Z;F(G)(X*1),d;F-34(d),d;A	d,d;AB	R13B,(H)(d*1);AB$0,(H)(V*1);F(Q)(X*1),V;F-51(V),V;F(G)(X*1),Z;F-35(Z),Z;A	Z,Z;A	V,V;R(V)(H*1),d;AB	R15B,(H)(Z*1);AB$0,(H)(V*1);F-4(X),V;A	Y,Z;j$2147483644,Y;N	Y,X;K	X,$3;W	cg;O	J,J;c	cc;AQ	V;A	V,X;U	cd;ci:u	V;A	L,16a;A	d,4a;B	24a,L;A	I,d;A	20a,I;cj:F-48(d),L;R	DIB,L;K	L,$9;AN	cl;A	4a,L;R	DIB,L;O	L,L;AV	SIB;R	SIB,I;A	12a,S;O	I,S;W	cp;F(L)(L*1),I;F(I)(I*4),I;F(I)(d*1),I;F-48(I),I;K	I,$255;AN	co;A	Q,L;AB	SIB,(H)(L*1);O	S,S;c	ck;A	8a,S;A	16a,L;A	I,d;A$1,I;A	I,12a;A	20a,I;U	cm;ck:A	16a,L;K	L,$3;AY	cn;u	L;A	8a,S;A	I,d;A$1,I;A	I,12a;A	20a,I;U	cm;cl:A	12a,L;O	L,L;c	cu;K	d,$46;W	ct;A	16a,L;K	L,$4;c	cs;F	1(Q),d;AB$0,(H)(d*1);u	Q;M	d,d;M	d,d;A	d,12a;M	d,d;cm:A	V,I;R(H)(I*1),I;O	I,I;W	ci;U	cq;cn:A	20a,I;B	24a,L;A	8a,S;M	J,J;U	cv;co:A	20a,I;B	24a,L;A	8a,S;M	J,J;U	cv;cp:A	20a,I;B	24a,L;A	8a,S;M	J,J;U	cv;cq:K	L,$4;AF	cr;A	20a,I;B	24a,L;M	J,J;U	cv;cr:A(Y)(H*1),I;A	J,J;A	I,(H)(J*1);A	20a,I;B	24a,L;A$1,J;U	cv;cs:B	24a,L;M	J,J;U	cv;ct:B	24a,L;M	J,J;U	cv;cu:B	24a,L;M	J,J;cv:O	J,J;c	cw;N$4,X;U	c9;cw:M	Q,Q;U	ai

TEXT ·Fn25279(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
O	H,H;AF	a0;M	E,E;U	a4;a0:O	L,L;c	a1;M	E,E;U	a4;a1:O	I,I;W	a2;M	E,E;U	a4;a2:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	I,l3+20(FP)
A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;j$2147483647,E
A	l1+12(FP),H
K	H,E;AY	a3;M	E,E;U	a4;a3:A	E,52a;F	1(E),L
B	m+0(FP),E
A	l0+8(FP),J
A	l3+20(FP),H
B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);A	52a,E;a4:
A E,r0+24(FP)
T

TEXT ·Fn25423(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	J,I;B	I,48a;A	80(E),Q;A	Q,40a;F-32(Q),X;A	L,S;A(I)(G*1),J;A	J,44a;A	X,80(E);R(G)(S*1),S;O	S,S;c	a0;F	1(L),Y;R(Y)(G*1),Y;O	Y,Y;c	a0;F-8(Q),Y;B$0,(G)(Y*1);F-16(Q),Y;B$0,(G)(Y*1);F-24(Q),Y;B$0,(G)(Y*1);A	X,X;B$0,(G)(X*1);u	L;U	a4;a0:
B	E,m+0(FP)
AI	R10B,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;a1:A	40a,H;A	H,80(G);A	44a,H;A	E,G;n	H,E;O	E,E;c	a2
A	l1+12(FP),J
A	J,L;A	H,(I)(L*1);B	48a,H;A	G,(I)(H*1);F	4(J),H;A	E,(I)(H*1);M	E,E
A E,r0+24(FP)
T
a2:
A	l1+12(FP),H
A	H,G;A$0,(I)(G*1);N$4,H;A$0,(I)(H*1);A$2,E
A E,r0+24(FP)
T
a3:u	L;A	V,H;A	X,S;a4:A	S,X;f$3,S;j$28,S;F(S)(Q*1),S;F-32(S),S;A	S,S;AO(G)(S*1),Y;C(Y),Y;C	X,X;A	H,V;B	X,H;A$1,Z;s	H,Z;C	Z,X;Aj	X,Y;A	Y,(G)(S*1);A	L,X;R(X)(G*1),X;O	X,X;W	a3;A	J,H;R(H)(G*1),H;O	H,H;c	a5;A	J,L;U	a7;a5:B	G,I;B	E,G;A	J,E;U	a1;a6:A	H,X;A	J,H;A	X,J;a7:A	H,X;f$3,H;j$28,H;F(H)(Q*1),H;F-32(H),H;A	H,H;A(H)(G*1),H;C	X,X;AT	X,H;AJ	a8;F	1(J),H;A	H,J;R(J)(G*1),J;O	J,J;W	a6;B	G,I;B	E,G;A	H,E;U	a1;a8:B	G,I;B	E,G;A	J,E;U	a1

TEXT ·Fn25442(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;U	a1;a0:B	32(H),G;B	H,E
A	l1+12(FP),H
A	l0+8(FP),J
a1:F	4(J),I;A(I)(G*1),I;F	8(I),L;A(G)(L*1),L;N$16,I;A(I)(G*1),Q;K	L,Q;W	a3;B E,(g);A J,8a;P ·gcasmFwdFn25441(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;O	E,E;c	a0;U	a4;a2:M	E,E
A E,r0+16(FP)
T
a3:F	1(Q),J;A	J,(G)(I*1);A	Q,J;AB	CL,(G)(J*1);M	E,E;a4:
A E,r0+16(FP)
T

TEXT ·Fn25525(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);F-1(H),G;C	G,Q;A	H,I;B	Q,H;A$447,X;f	H,X;K	G,$8;BM	DL;R	DL,G;j	X,G;AT$0,G;AJ	a1
B	E,m+0(FP)
A$9436744,J;A$9125777,H;A$8120,L;A$8575462,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),G
K	40(G),$0;W	a0;P Hp18(SB);U	a2;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(E),H;B	·_consts+1640(SB),G;F(G)(I*2),G;F-2(G),G;A	G,G;k(H)(G*1),G;N	J,G;A	G,G;A(H)(G*1),E
A E,r0+16(FP)
T
a2:U	a2

TEXT ·Fn25541(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	H,H;c	a0;B	32(E),G;U	a2;a0:A$1,E
A E,r0+16(FP)
T
a1:AG	H;u	J;a2:A	J,I;R(I)(G*1),I;B	·_consts+1648(SB),L;N	L,I;R(I)(G*1),I;O	I,I;c	a3;K	H,$1;W	a1;A$1,E;U	a4;a3:M	E,E;a4:
A E,r0+16(FP)
T

TEXT ·Fn25623(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);P ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a0;B	32(H),G
A	l0+8(FP),I
A	I,I;A	E,(G)(I*1);O	E,E;c	a3;A	E,44a;B	I,48a;B	H,E;A$9419206,J;B E,(g);A J,8a;P ·gcasmFwdFn18477(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;A	44a,J;A	E,G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·Fn17990(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;W	a2;B	32(G),H;B	48a,I;A(H)(I*1),J;B	G,E;B E,(g);A J,8a;P ·Fn17985(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(H),H;B	48a,G;A$0,(H)(G*1);M	E,E
A E,r0+16(FP)
T
a2:A$1,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn25626(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);P ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a0;B	32(H),G
A	l0+8(FP),I
A	I,I;A	E,(G)(I*1);O	E,E;c	a3;A	E,44a;B	I,48a;B	H,E;A$9376522,J;B E,(g);A J,8a;P ·gcasmFwdFn18477(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;A	44a,J;A	E,G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·Fn17990(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;W	a2;B	32(G),H;B	48a,I;A(H)(I*1),J;B	G,E;B E,(g);A J,8a;P ·Fn17985(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(H),H;B	48a,G;A$0,(H)(G*1);M	E,E
A E,r0+16(FP)
T
a2:A$1,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn25627(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);P ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a0;B	32(H),G
A	l0+8(FP),I
A	I,I;A	E,(G)(I*1);O	E,E;c	a3;A	E,44a;B	I,48a;B	H,E;A$9390429,J;B E,(g);A J,8a;P ·gcasmFwdFn18477(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;A	44a,J;A	E,G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·Fn17990(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;W	a2;B	32(G),H;B	48a,I;A(H)(I*1),J;B	G,E;B E,(g);A J,8a;P ·Fn17985(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(H),H;B	48a,G;A$0,(H)(G*1);M	E,E
A E,r0+16(FP)
T
a2:A$1,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn25628(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);P ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a0;B	32(H),G
A	l0+8(FP),I
A	I,I;A	E,(G)(I*1);O	E,E;c	a3;A	E,44a;B	I,48a;B	H,E;A$9409314,J;B E,(g);A J,8a;P ·gcasmFwdFn18477(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;A	44a,J;A	E,G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·Fn17990(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;W	a2;B	32(G),H;B	48a,I;A(H)(I*1),J;B	G,E;B E,(g);A J,8a;P ·Fn17985(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(H),H;B	48a,G;A$0,(H)(G*1);M	E,E
A E,r0+16(FP)
T
a2:A$1,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn25629(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);P ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a0;B	32(H),G
A	l0+8(FP),I
A	I,I;A	E,(G)(I*1);O	E,E;c	a3;A	E,44a;B	I,48a;B	H,E;A$9384801,J;B E,(g);A J,8a;P ·gcasmFwdFn18477(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;A	44a,J;A	E,G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·Fn17990(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;W	a2;B	32(G),H;B	48a,I;A(H)(I*1),J;B	G,E;B E,(g);A J,8a;P ·Fn17985(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(H),H;B	48a,G;A$0,(H)(G*1);M	E,E
A E,r0+16(FP)
T
a2:A$1,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn25659(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;O	L,L;c	a0;A	L,G;A(E)(G*1),G;F	48(J),I;A	G,(E)(I*1);F	4(L),G;A(G)(E*1),G;U	a1;a0:F	48(J),I;A$0,(E)(I*1);M	G,G;a1:F	52(J),I;A	G,(E)(I*1);A	H,G;A(E)(G*1),G;F	56(J),I;A	G,(E)(I*1);N$4,H;A(H)(E*1),H;F	60(J),G;A	H,(E)(G*1)
T

TEXT ·Fn25706(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);A	H,L;A(I)(L*1),Q;O	Q,Q;c	a2;F	12(J),X;q	X,I;C(I),I;B	64(E),X;l	X,I;AC	a4;B	56(E),X;y$4,I;B(X)(I*1),S;B	8(X)(I*1),G;B	Ty8(SB),I;l	S,I;W	a3
B	E,m+0(FP)
B	L,24a;B(G),I;A	J,H;A	Q,J;P	I
B	m+0(FP),I
K	40(I),$0;W	a1;B	32(I),H;B	I,E;B	24a,L;B	H,I;U	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:A$0,(I)(L*1);N$32,80(E);M	E,E
A E,r0+16(FP)
T
a3:B	S,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn25724(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;A	J,H;F	4(J),G;A(G)(E*1),G;A(E)(H*1),H;O	G,G;c	a0;A	G,I;A	H,(E)(I*1);U	a1;a0:F	8(J),I;A(E)(I*1),I;N$4,I;A	H,(E)(I*1);a1:O	H,H;c	a2;N$4,H;A	G,(E)(H*1)
T
a2:F	8(J),H;A(E)(H*1),H;A	G,(E)(H*1)
T

TEXT ·Fn2574(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;F-16(G),I;B	32(E),L;A	I,80(E);O	J,J;c	a3;K	J,$34;AC	a0;A$8650082,Q;U	a1;a0:B	·_consts+280(SB),Q;F(Q)(J*4),Q;A	Q,Q;A(L)(Q*1),Q;a1:
B	E,m+0(FP)
A	G,36a;N$-12,G;A	Q,(L)(G*1);A	I,G;A	H,(L)(G*1);A$9740180,J;A	I,H;B E,(g);A J,8a;A H,12a;P ·Fn2708(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;B	G,E;A	36a,G;A$1,H;U	a4;a2:M	E,E
A E,r0+16(FP)
T
a3:M	H,H;a4:A	G,80(E);A	H,E
A E,r0+16(FP)
T

TEXT ·Fn25771(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	92(J),I;A	H,(G)(I*1);F	560(J),I;F	48(J),Q;A	L,L;q	L,(G)(I*1);A(Q)(G*1),I;O	I,I;c	a0;F	16(J),I;A(G)(I*1),I;N$24,J;A(J)(G*1),J;K	J,I;W	a0;A$0,(G)(Q*1);a0:F-1(H),G;K	G,$3;A$0,E;As	H,E
A E,r0+24(FP)
T

TEXT ·Fn25787(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;c	a8;B	32(E),E;F	220(J),G;F	391(J),I;R(I)(E*1),I;A(G)(E*1),G;AT$5,I;AH	a0;j$768,G;K	G,$768;AS	DL;R	DL,G;U	a1;a0:AT$11,G;SETCC	SIB;R	SIB,G;a1:O	G,G;c	a8;F	416(J),G;A(G)(E*1),J;O	H,H;c	a7;Aw	J;K	L,$23;AJ	aa;O$3,H;c	a5;A	H,I;R(I)(E*1),I;M	J,I;R	SIB,I;B	·_consts+1656(SB),Q;F(Q)(I*4),I;A	I,I;f$8,J;F	1(H),X;M(E)(I*1),J;O$3,X;W	a2;AG	L;A	X,H;U	a5;a2:F	1(H),I;R(I)(E*1),I;M	J,I;R	SIB,I;F(Q)(I*4),I;A	I,I;f$8,J;F	2(H),X;M(E)(I*1),J;O$3,X;W	a3;N$-2,L;A	X,H;U	a5;a3:F	2(H),I;R(I)(E*1),I;M	J,I;R	SIB,I;F(Q)(I*4),I;A	I,I;f$8,J;F	3(H),X;M(E)(I*1),J;O$3,X;W	a4;N$-3,L;A	X,H;U	a5;a4:F	3(H),I;R(I)(E*1),I;M	J,I;R	SIB,I;F(Q)(I*4),I;A	I,I;f$8,J;N$4,H;N$-4,L;M(E)(I*1),J;a5:A	G,60a;A	L,4a;A	L,I;A$3435973837,Q;AZ	Q,I;AR$36,I;K	I,$1;W	a6;M	Q,Q;M	Y,Y;M	X,X;M	S,S;U	ah;a6:B	I,80a;A	H,16a;F-1(I),Q;A	H,X;M	S,S;M	Y,Y;M	V,V;M	Z,Z;U	ag;a7:M	H,H;U	a9;a8:
T
a9:A	H,(E)(G*1);U	a8;aa:K	L,$8;AH	ae;ab:O	L,L;c	ac;A	H,I;R(I)(E*1),I;M	J,I;R	SIB,I;B	·_consts+1656(SB),Q;F(Q)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;K	L,$1;c	ac;F	1(H),I;R(I)(E*1),I;M	J,I;R	SIB,I;F(Q)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;K	L,$2;c	ac;F	2(H),I;R(I)(E*1),I;M	J,I;R	SIB,I;F(Q)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;K	L,$3;c	ac;F	3(H),I;R(I)(E*1),I;M	J,I;R	SIB,I;F(Q)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;K	L,$4;c	ac;F	4(H),I;R(E)(I*1),I;M	J,I;R	SIB,I;F(Q)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;K	L,$5;c	ac;F	5(H),I;R(I)(E*1),I;M	J,I;R	SIB,I;F(Q)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;K	L,$6;c	ac;N$6,H;R(H)(E*1),H;M	J,H;R	CL,H;F(Q)(H*4),H;A	H,H;f$8,J;M(E)(H*1),J;ac:Aw	J;A	J,H;U	a9;ad:A	I,L;ae:A	H,I;R(I)(E*1),I;M	J,I;R	SIB,I;f$8,J;F	1(H),Q;A	Q,Q;R(Q)(E*1),Q;F	2(H),X;A	X,X;R(X)(E*1),X;F	3(H),S;A	S,S;R(S)(E*1),S;F	4(H),Y;A	Y,Y;R(Y)(E*1),Y;B	·_consts+1656(SB),V;F(V)(I*4),I;A	I,I;M(E)(I*1),J;M	J,Q;R	R8B,I;F(V)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;M	J,X;R	R9B,I;F(V)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;M	J,S;R	R10B,I;F(V)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;M	J,Y;R	R11B,I;F(V)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;F	5(H),I;A	I,I;R(I)(E*1),I;M	J,I;R	SIB,I;F(V)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;F	6(H),I;A	I,I;R(I)(E*1),I;M	J,I;R	SIB,I;F(V)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;F	7(H),I;A	I,I;R(I)(E*1),I;M	J,I;R	SIB,I;F(V)(I*4),I;A	I,I;f$8,J;M(E)(I*1),J;N$8,H;F-8(L),I;K	I,$7;AN	ad;A	I,L;U	ab;af:F-1(H),d;A	12a,H;N$20,H;A	16a,X;A	G,J;A	L,S;A	Y,V;A	Q,Z;A	60a,G;A	4a,L;A	d,Q;A	I,Y;B	80a,I;ag:A	H,12a;A	Q,20a;A	H,d;M(E)(d*1),J;A	J,0a;A	J,d;f$22,J;j$1020,J;f$14,d;j$1020,d;A	d,56a;A	0a,G;f$6,G;j$1020,G;A	0a,L;R	DIB,L;F	16(H),X;A	X,X;M(E)(X*1),S;A	S,32a;A	S,X;f$22,S;j$1020,S;A	S,52a;f$14,X;j$1020,X;A	X,48a;A	32a,I;f$6,I;j$1020,I;A	32a,Q;R	R8B,Q;F	12(H),X;A	X,X;M(E)(X*1),Y;A	Y,28a;A	Y,X;f$22,Y;j$1020,Y;A	Y,44a;f$14,X;j$1020,X;A	X,40a;A	28a,X;f$6,X;j$1020,X;B	·_consts+1680(SB),d;B	d,72a;N	d,G;A(E)(G*1),G;N	d,I;N	d,X;A	28a,Y;R	R11B,Y;B	·_consts+1688(SB),S;B	S,64a;F(S)(L*4),L;A	L,L;M(E)(L*1),G;F(S)(Q*4),L;A	L,L;A(L)(E*1),L;M(E)(I*1),L;F(S)(Y*4),I;A	I,I;A(I)(E*1),I;M(E)(X*1),I;F	8(H),Q;A	Q,Q;M(E)(Q*1),V;A	V,Q;f$22,V;j$1020,V;A	Q,X;f$14,Q;j$1020,Q;A	X,Y;f$6,X;j$1020,X;N	d,X;R	R11B,Y;F(S)(Y*4),Y;A	Y,Y;A(Y)(E*1),Y;M(E)(X*1),Y;F	4(H),X;A	X,X;M(E)(X*1),Z;A	Z,24a;A	Z,X;f$22,Z;j$1020,Z;B	·_consts+1664(SB),H;N	H,J;A	52a,S;N	H,S;A	44a,d;N	H,d;N	H,V;N	Z,H;A	H,36a;f$14,X;j$1020,X;B	·_consts+1672(SB),H;A	56a,Z;N	H,Z;M(E)(Z*1),G;M(E)(J*1),G;A	48a,J;N	H,J;M(E)(J*1),L;M(E)(S*1),L;A	40a,J;N	H,J;M(E)(J*1),I;M(E)(d*1),I;F(H)(Q*1),J;M(E)(J*1),Y;M(E)(V*1),Y;N	X,H;A	24a,J;A	J,Q;f$6,J;j$1020,J;B	72a,X;N	X,J;R	R8B,Q;B	64a,X;F(X)(Q*4),Q;A	Q,Q;A(Q)(E*1),Q;M(E)(J*1),Q;M(E)(H*1),Q;A	36a,H;M(E)(H*1),Q;A	20a,H;K	H,$1;W	af;B	80a,J;F(J)(J*4),X;A	16a,S;F(S)(X*4),H;F-20(H),H;A	I,X;A	L,S;B	J,I;A	4a,L;A	G,J;A	60a,G;ah:A	H,8a;F	16(H),V;F	12(H),Z;F	8(H),d;F	4(H),G;A	H,L;M(E)(L*1),J;R	BL,L;f$8,J;B	·_consts+1656(SB),H;F(H)(L*4),L;A	L,L;M(E)(L*1),J;R	BL,L;F(H)(L*4),L;A	L,L;f$8,J;M(E)(L*1),J;R	BL,L;F(H)(L*4),L;A	L,L;f$8,J;M(E)(L*1),J;R	BL,L;F(H)(L*4),L;A	L,L;M(E)(L*1),Q;M(E)(G*1),Q;f$8,J;M	Q,J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;M(E)(Q*1),Y;M(E)(d*1),Y;f$8,J;M	Y,J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;M(E)(Q*1),X;M(E)(Z*1),X;f$8,J;M	X,J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;M(E)(Q*1),S;M(E)(V*1),S;f$8,J;M	S,J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;f$8,J;M(E)(Q*1),J;R	BL,Q;F(H)(Q*4),Q;A	Q,Q;Aq$-20,I,I;f$8,J;A	8a,H;N$20,H;A	4a,X;F(I)(X*1),L;M(E)(Q*1),J;A	60a,G;U	aa

TEXT ·Fn25790(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a1;O	H,H;c	a1;B	32(E),G;A	H,Q;A(G)(Q*1),H;O	H,H;c	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,52a;A$0,(G)(Q*1);A$65535,L;A$-1,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn25791(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	52a,J;M	H,H;A$276,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25824(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:
T

TEXT ·Fn25795(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
Af	X1,X1;Am	J,X1;v	·gcf64_4202a05f20000000(SB),X0;DIVSD	X1,X0;v	·gcf64_3fe0000000000000(SB),X1;BE	X1,X0;R	Sse41(SB),H;O	H,H;c	a0;ROUNDSD$1,X0,X0;U	a1;a0:v X0,(g);P ·gcasmMathFloor(SB);v 8a,X0;a1:v	·gcf64_c1e0000000000000(SB),X1;AW	X1,X0;AJ	a6;AW	X0,X0;W	a2;JPC	a3;a2:M	H,H;U	a7;a3:AW	X0,X1;AJ	a4;A$-2147483648,H;U	a7;a4:v	·gcf64_41e0000000000000(SB),X1;AW	X1,X0;AJ	a5;A$2147483647,H;U	a7;a5:BB	X0,H;U	a7;a6:M	H,H;a7:v	·gcf64_41dfffffffc00000(SB),X1;AW	X0,X1;A$0,E;Au	H,E
A E,r0+16(FP)
T

TEXT ·Fn25830(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn25788(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;c	a2;A	E,60a;B	32(G),I;F	828(E),Q;A$8192,(I)(Q*1);F	216(E),Q;A$32768,(I)(Q*1);F	220(E),Q;w$3145728,(I)(Q*1);A	E,J;M	H,H;A	H,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P ·Fn25838(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+24(FP)
T
a1:A	60a,E;a2:
A E,r0+24(FP)
T

TEXT ·Fn25838(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	J,J;c	a2;B	32(E),G;F	196(J),I;A	H,(G)(I*1);F	192(J),I;F	188(J),Q;O	L,L;A$16658,X;r	L,X;A	X,(G)(I*1);A(G)(Q*1),I;O	I,I;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A$0,(G)(Q*1);A$8908608,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25808(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),G
A	l0+8(FP),J
a0:F	480(J),E;A$0,(G)(E*1);U	a2;a1:
T
a2:
T

TEXT ·Fn25839(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a2;B	32(E),G;F	220(J),I;A(G)(I*1),L;AT$6,L;AJ	a0;w$16384,L;A	L,(G)(I*1);F	224(J),E;w$1024,(G)(E*1);U	a2;a0:
B	E,m+0(FP)
A$8702279,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25815(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a1:
T
a2:
T

TEXT ·Fn25840(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a2;B	32(E),G;F	220(J),I;A(G)(I*1),L;AT$6,L;AJ	a0;w$16384,L;A	L,(G)(I*1);F	224(J),E;w$33558528,(G)(E*1);U	a2;a0:
B	E,m+0(FP)
A$8702279,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25815(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a1:
T
a2:
T

TEXT ·Fn25841(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a2;B	32(E),G;F	220(J),I;A(G)(I*1),L;AT$6,L;AJ	a0;w$16384,L;A	L,(G)(I*1);F	224(J),E;w$20480,(G)(E*1);U	a2;a0:
B	E,m+0(FP)
A$8702279,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25815(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a1:
T
a2:
T

TEXT ·Fn25925(SB),$72-12
D
B m+0(FP),E
t	AL,(E);A$164,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;O	E,E;c	a0;A	E,52a
B	m+0(FP),G
B	32(G),I;B	I,56a;F	20(E),J;B	G,E;M	H,H;A$144,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	52a,E;F	80(E),G;B	56a,I;Aa$2,(I)(G*1);F	76(E),G;A$131074,(I)(G*1);F	16(E),G;A$1,(I)(G*1);A	E,G;B$0,(I)(G*1);F	8(E),G;B$0,(I)(G*1);a0:
A E,r0+8(FP)
T

TEXT ·Fn25952(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),G;F-16(G),Q;B	32(E),X;A	Q,80(E);O	J,J;c	a0;A	J,Q;R(X)(Q*1),Q;O	Q,Q;W	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,60a;N$-4,G;A	L,(X)(G*1);A	L,I;A	H,L;A$256,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn37964(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),E
A	l0+8(FP),H
N$255,H;AB$0,(E)(H*1);B	G,E;A	60a,G;a0:A	G,80(E)
T
a1:
T

TEXT ·Fn2607(SB),$96-32
D
B m+0(FP),E
v l0+8(FP),X0
v l1+16(FP),X1
A	80(E),J;A	J,72a;F-16(J),H;A	H,76a;v	·gcf64_401921fb54442d18(SB),X2;Ak	X0,X2;B	X2,G;AR$32,G;j$2147483647,G;A	H,80(E);K	G,$1072243195;AN	a1;K	G,$1044816030;AH	a0;v	·gcf64_3ff0000000000000(SB),X1;U	a8;a0:Ay	X2,X0;Af	X1,X1;B E,(g);v X0,8a;v X1,16a;P ·gcasmFwdFn37863(SB);v 24a,X0
B	m+0(FP),E
A	76a,H;A	72a,J;Ay	X0,X1
v	l0+8(FP),X0
U	a8;a1:K	G,$2146435072;AJ	a2;SUBSD	X2,X2;U	a7;a2:Ay	X2,X0;A	H,J;B E,(g);v X0,8a;A J,16a;P ·gcasmFwdFn37864(SB);C 24a,E
B	m+0(FP),H
B	32(H),G;A	72a,I;F-8(I),L;A	76a,Q;A	Q,X;j$3,E;v(G)(L*1),X1;v(G)(X*1),X0;K	E,$1;c	a5;K	E,$2;c	a4;K	E,$3;W	a3;B	H,E;A$1,J;B E,(g);v X0,8a;v X1,16a;A J,24a;P ·gcasmFwdFn37865(SB);v 32a,X0;U	a6;a3:B	H,E;B E,(g);v X0,8a;v X1,16a;P ·gcasmFwdFn37863(SB);v 24a,X0;U	a6;a4:B	H,E;B E,(g);v X0,8a;v X1,16a;P ·gcasmFwdFn37863(SB);v 24a,X0;B	X0,H;BTCQ$63,H;B	H,X0;U	a6;a5:B	H,E;A$1,J;B E,(g);v X0,8a;v X1,16a;A J,24a;P ·gcasmFwdFn37865(SB);v 32a,X0;B	X0,H;BTCQ$63,H;B	H,X0;a6:
B	m+0(FP),E
A	76a,H;A	72a,J;Ay	X0,X2
v	l0+8(FP),X0
a7:Ay	X2,X1;a8:v	X1,80a;v	·gcf64_400921fb54442d18(SB),X2;Ak	X2,X0;B	X0,G;AR$32,G;j$2147483647,G;A	H,80(E);K	G,$1072243195;AN	aa;K	G,$1044816030;AH	a9;v	·gcf64_3ff0000000000000(SB),X0;U	ag;a9:Af	X1,X1;B E,(g);v X0,8a;v X1,16a;P ·gcasmFwdFn37863(SB);v 24a,X0
B	m+0(FP),E
A	72a,J;v	80a,X1;U	ag;aa:K	G,$2146435072;AJ	ab;SUBSD	X0,X0;U	ag;ab:A	H,J;B E,(g);v X0,8a;A J,16a;P ·gcasmFwdFn37864(SB);C 24a,E
B	m+0(FP),H
B	32(H),G;A	72a,I;F-8(I),L;A	76a,Q;A	Q,Q;j$3,E;v(G)(L*1),X1;v(G)(Q*1),X0;K	E,$1;c	ae;K	E,$2;c	ad;K	E,$3;W	ac;B	H,E;A$1,J;B E,(g);v X0,8a;v X1,16a;A J,24a;P ·gcasmFwdFn37865(SB);v 32a,X0;U	af;ac:B	H,E;B E,(g);v X0,8a;v X1,16a;P ·gcasmFwdFn37863(SB);v 24a,X0;U	af;ad:B	H,E;B E,(g);v X0,8a;v X1,16a;P ·gcasmFwdFn37863(SB);v 24a,X0;B	X0,H;BTCQ$63,H;B	H,X0;U	af;ae:B	H,E;A$1,J;B E,(g);v X0,8a;v X1,16a;A J,24a;P ·gcasmFwdFn37865(SB);v 32a,X0;B	X0,H;BTCQ$63,H;B	H,X0;af:
B	m+0(FP),E
A	72a,J;v	80a,X1;ag:A	J,80(E);v	·gcf64_3fb47ae140000000(SB),X2;Ak	X2,X1;v	·gcf64_3fe0000000000000(SB),X2;Ak	X2,X0;v	·gcf64_3fdae147a0000000(SB),X2;BE	X2,X0;BE	X1,X0
v X0,r0+24(FP)
T

TEXT ·Fn26084(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	4(J),G;A	G,36a;A(G)(H*1),J;A	J,I;A(I)(H*1),I;O	I,I;c	a0;N$4,J;B E,(g);A J,8a;P ·gcasmFwdFn26094(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;A	36a,G;A(G)(H*1),J;a0:F	40(J),I;A(I)(H*1),H;O	H,H;c	a1;N$44,J;B E,(g);A J,8a;P ·gcasmFwdFn26094(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;A	36a,G;A(G)(H*1),J;a1:B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
T
a2:
T

TEXT ·Fn26098(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	80(E),G;A	G,52a;F-16(G),Q;N$-4,G;q	32(E),G;A	Q,80(E);A	I,(G);B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn26097(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),G
A	l0+8(FP),J
F	208(J),I;A(G)(I*1),I;O	I,I;c	a1;A	J,I;A(G)(I*1),H;N$212,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14365(SB)
B	m+0(FP),G
K	40(G),$0;W	a0;P Hp18(SB);U	a2;a0:
T
a1:A	52a,H;A	H,80(E)
T
a2:U	a2

TEXT ·Fn26110(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$8,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	E,60a;O	E,E;W	a0
B	m+0(FP),G
U	a2;a0:
B	m+0(FP),G
B	32(G),I;F-4(E),Q;A	Q,Q;R(Q)(I*1),I;O$3,I;W	a1;O	E,E;U	a2;a1:A	E,J;M	H,H;A$8,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	60a,G;O	G,G;A	G,E
B	m+0(FP),G
a2:c	a7
A	l0+8(FP),H
O	H,H;c	a6;A	H,I;w$4,H;A	I,L;y$2,L;K	H,$65536;AJ	a3;B	L,H;AR$32,H;O	H,H;A$-1,H;r	H,L;a3:A	L,56a;B	G,E;A	L,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;O	E,E;c	a4;F-4(E),I;A	I,I;R(I)(G*1),I;O$3,I;c	a4;A	56a,L;O	L,L;c	a4;A	E,52a;B	G,64a;A	E,J;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	52a,E
B	m+0(FP),H
B	64a,G;a4:A	60a,J;F	4(J),I;A	E,(G)(I*1);O	E,E;W	a5;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);M	E,E
A E,r0+16(FP)
T
a5:A	J,H
A	l0+8(FP),I
A	I,(G)(H*1);U	a8;a6:A	E,J;U	a8;a7:M	J,J;a8:A	J,E
A E,r0+16(FP)
T

TEXT ·Fn26210(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,H;A(H)(G*1),I;O	I,I;c	a0;B	H,40a;F-4(I),H;A	H,H;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;B	40a,H
A	l0+8(FP),J
a0:A$0,(G)(H*1);M	H,H;U	a2;a1:A$0,(G)(I*1);N$4,H;a2:K	H,$12;c	a3;F(H)(J*1),I;A	I,I;A(G)(I*1),L;O	L,L;c	a1;B	I,40a;A	H,36a;F-4(L),H;A	H,H;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	36a,H
A	l0+8(FP),J
B	40a,I;U	a1;a3:
T

TEXT ·Fn26218(SB),$88-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;At	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),I;F-32(Q),L;A	L,80(E);F	520(J),L;A(L)(I*1),L;O	L,L;c	a0;B	64(E),I;C	L,L;l	I,L;AC	ad;B	56(E),I;y$4,L;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty3(SB),I;l	Q,I;W	ac;B(G),H;N$468,J;AD$-16;P	H;AD$16
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I
A	l0+8(FP),J
a0:B	·_consts+1696(SB),H;N	J,H;A(H)(I*1),H;F	15912(J),G;A	G,44a;O	H,H;A$0,L;Ah	H,L;A	L,56a;M	H,H;U	a5;a1:
T
a2:P Hp18(SB);a3:AA	E,E;U	a3;a4:u	H;A	X,G;A	Q,L;a5:B	·_consts+1704(SB),Q;N	J,Q;A(I)(Q*1),Q;K	Q,H;Ac	ab;A	H,68a;A	L,Q;A	G,X;U	a7;a6:A	L,48a;B	S,72a;A	G,60a;F(Y)(H*4),H;A	H,H;A(I)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),E
B	32(E),I;B	72a,H;A(H)(I*1),H;A	68a,G;F(H)(G*4),H;A	H,H;A$0,(I)(H*1);A	60a,H;N$4,H;A	48a,L;AG	L
A	l0+8(FP),J
A	56a,Q;A	44a,X;A	H,G;A	68a,H;a7:O	L,L;c	a8;A	G,S;A(I)(S*1),Y;O	Y,Y;W	a6;a8:B	·_consts+1712(SB),G;N	J,G;A(I)(G*1),G;O	G,G;c	a9;F(G)(H*4),H;A	H,H;A(I)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),E
B	32(E),I;B	·_consts+1712(SB),H
A	l0+8(FP),G
N	G,H;A(I)(H*1),H;A	68a,L;F(H)(L*4),H;A	H,H;A$0,(I)(H*1);A	L,H;A	G,J;A	56a,Q;A	44a,X;a9:B	·_consts+1720(SB),G;N	J,G;A(I)(G*1),G;O	G,G;c	a4;F(G)(H*4),H;A	H,H;A(I)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),E
B	32(E),I;B	·_consts+1720(SB),H
A	l0+8(FP),G
N	G,H;A(I)(H*1),H;A	68a,L;F(H)(L*4),H;A	H,H;A$0,(I)(H*1);A	L,H;A	G,J;A	56a,Q;A	44a,X;U	a4;aa:A	L,52a;A	G,64a;A	G,H;B	H,72a;A(I)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),E
B	32(E),I;B	72a,H;A$0,(I)(H*1);A	64a,G;N$4,G;A	52a,L;AG	L
A	l0+8(FP),J
ab:O	L,L;W	aa;B	·_consts+1712(SB),H;N	J,H;A(I)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),E
B	32(E),H;B	·_consts+1712(SB),G
A	l0+8(FP),I
N	I,G;A$0,(H)(G*1);B	·_consts+1720(SB),G;N	I,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),H
B	32(H),G;B	·_consts+1704(SB),I
A	l0+8(FP),L
N	L,I;B$0,(G)(I*1);B	·_consts+1720(SB),I;N	L,I;B$0,(G)(I*1);N$32,80(H)
T
ac:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);ad:P	Tbnd(SB);AA	E,E

TEXT ·Fn2627(SB),$88-32
D
B m+0(FP),E
v l0+8(FP),X0
v l1+16(FP),X1
t	AL,(E);B	X0,H;BTRQ$63,H;B	H,X2;v	·gcf64_3ff0000000000000(SB),X3;AW	X2,X3;AJ	a8
B	E,m+0(FP)
A	80(E),J;A	J,72a;F-16(J),H;v	·gcf64_400921fb54442d18(SB),X2;Ak	X2,X0;B	X0,G;AR$32,G;j$2147483647,G;A	H,80(E);K	G,$1072243195;AN	a1;K	G,$1044816030;AH	a0;v	·gcf64_3ff0000000000000(SB),X0;U	a7;a0:Af	X1,X1;B E,(g);v X0,8a;v X1,16a;P ·gcasmFwdFn37863(SB);v 24a,X0
B	m+0(FP),E
A	72a,J;v	·gcf64_3ff0000000000000(SB),X3;U	a7;a1:K	G,$2146435072;AJ	a2;SUBSD	X0,X0;U	a7;a2:A	H,76a;A	H,J;B E,(g);v X0,8a;A J,16a;P ·gcasmFwdFn37864(SB);C 24a,E
B	m+0(FP),H
B	32(H),G;A	72a,I;F-8(I),L;A	76a,Q;A	Q,Q;j$3,E;v(G)(L*1),X1;v(G)(Q*1),X0;K	E,$1;c	a5;K	E,$2;c	a4;K	E,$3;W	a3;B	H,E;A$1,J;B E,(g);v X0,8a;v X1,16a;A J,24a;P ·gcasmFwdFn37865(SB);v 32a,X0;U	a6;a3:B	H,E;B E,(g);v X0,8a;v X1,16a;P ·gcasmFwdFn37863(SB);v 24a,X0;U	a6;a4:B	H,E;B E,(g);v X0,8a;v X1,16a;P ·gcasmFwdFn37863(SB);v 24a,X0;B	X0,H;BTCQ$63,H;B	H,X0;U	a6;a5:B	H,E;A$1,J;B E,(g);v X0,8a;v X1,16a;A J,24a;P ·gcasmFwdFn37865(SB);v 32a,X0;B	X0,H;BTCQ$63,H;B	H,X0;a6:
B	m+0(FP),E
A	72a,J;v	·gcf64_3ff0000000000000(SB),X3;a7:A	J,80(E);BE	X3,X0;v	·gcf64_3fe0000000000000(SB),X1;Ak	X0,X1;U	a9;a8:Af	X1,X1;a9:Ay	X1,X0
v X0,r0+24(FP)
T

TEXT ·Fn2632(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
F	32(J),H;q	32(E),H;A(H),H;A	H,36a;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;A	36a,J;A	J,G;A(H)(G*1),I;O	I,I;c	a0;F	20(J),L;A(H)(L*1),L;O	L,L;c	a0;B	G,40a;A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;B	40a,G;A$0,(H)(G*1);A	36a,J;a0:F	4(J),G;B$0,(H)(G*1);B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn26368(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),E;AT$0,H;AH	a0;B	·_consts+1728(SB),H;N	J,H;A(H)(E*1),H;O	H,H;c	a0;A	I,H;u(E)(H*1);a0:AT$0,L;AH	a1;B	·_consts+1736(SB),H;N	J,H;A(H)(E*1),H;O	H,H;c	a1;A	Q,H;u(E)(H*1);a1:
T

TEXT ·Fn26441(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;M	G,G;U	a1;a0:F(I)(G*1),L;A	L,L;R(E)(L*1),L;B$72340172838076673,Q;AZ	Q,L;F	8(J),X;B	L,(E)(X*1);A	J,X;B	L,(E)(X*1);N	H,J;u	G;a1:K	G,$16;W	a0
T

TEXT ·Fn26453(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;M	G,G;U	a1;a0:F(I)(G*1),L;A	L,L;R(E)(L*1),L;B$72340172838076673,Q;AZ	Q,L;F	8(J),X;B	L,(E)(X*1);A	J,X;B	L,(E)(X*1);N	H,J;u	G;a1:K	G,$8;W	a0
T

TEXT ·Fn26454(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;M	G,G;U	a1;a0:F(I)(G*1),L;A	L,L;R(E)(L*1),L;B$72340172838076673,Q;AZ	Q,L;F	8(J),X;B	L,(E)(X*1);A	J,X;B	L,(E)(X*1);N	H,J;u	G;a1:K	G,$32;W	a0
T

TEXT ·Fn26459(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;M	G,G;U	a1;a0:F(I)(G*1),L;A	L,L;R(E)(L*1),L;B$72340172838076673,Q;AZ	Q,L;F	8(J),X;B	L,(E)(X*1);A	J,X;B	L,(E)(X*1);N	H,J;u	G;a1:K	G,$4;W	a0
T

TEXT ·Fn2646(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	8(H),L;q	L,I;C(I),I;B	64(E),Q;l	Q,I;AC	a6;B	56(E),Q;y$4,I;B(I)(Q*1),X;B	8(I)(Q*1),G;B	Ty8(SB),I;l	X,I;W	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,28a;B(G),I;f$8,J;R	BL,L;A	H,J;A	L,H;P	I
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I;A	28a,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty8(SB),J;l	Q,J;W	a3;B(G),I
A	l0+8(FP),L
R	DIB,H
A	l1+12(FP),J
P	I
B	m+0(FP),I
K	40(I),$0;c	a2;a1:
T
a2:N$32,80(I)
T
a3:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn2651(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),I;A	H,L;q	L,I;C(I),I;B	64(E),Q;l	Q,I;AC	a9;B	56(E),Q;y$4,I;B(I)(Q*1),X;B	8(I)(Q*1),G;B	Ty5(SB),I;l	X,I;W	a8
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	L,32a;B(G),I;A	H,J;P	I
B	m+0(FP),H
K	40(H),$0;W	a1;K	E,$-1;W	a0;M	E,E;U	a5;a0:B	32(H),I;B	32a,L;q	L,I;C(I),I;B	64(H),L;l	L,I;AC	a7;B	56(H),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty5(SB),J;l	Q,J;W	a6;A	E,28a;B(G),I;B	H,E
A	l1+12(FP),J
P	I
B	m+0(FP),H
K	40(H),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:K	E,$-1;W	a3;M	E,E;U	a5;a3:
A	l0+8(FP),G
O	G,G;W	a4;A$1,E;U	a5;a4:B	32(H),H;s$8,E;A	28a,J;w	J,E;A	G,G;Aa	E,(H)(G*1);A$1,E;a5:
A E,r0+16(FP)
T
a6:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);AA	E,E

TEXT ·Fn26641(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;A$16,G;U	a1;a0:F	8(J),I;B$-9187201950435737472,L;B	L,(E)(I*1);A	J,I;B	L,(E)(I*1);N	H,J;AG	G;a1:O	G,G;W	a0
T

TEXT ·Fn26653(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;A$8,G;U	a1;a0:F	8(J),I;B$-9187201950435737472,L;B	L,(E)(I*1);A	J,I;B	L,(E)(I*1);N	H,J;AG	G;a1:O	G,G;W	a0
T

TEXT ·Fn26654(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;A$32,G;U	a1;a0:F	8(J),I;B$-9187201950435737472,L;B	L,(E)(I*1);A	J,I;B	L,(E)(I*1);N	H,J;AG	G;a1:O	G,G;W	a0
T

TEXT ·Fn26659(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;A$4,G;U	a1;a0:F	8(J),I;B$-9187201950435737472,L;B	L,(E)(I*1);A	J,I;B	L,(E)(I*1);N	H,J;AG	G;a1:O	G,G;W	a0
T

TEXT ·Fn26662(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;A$64,G;U	a1;a0:F	8(J),I;B$-9187201950435737472,L;B	L,(E)(I*1);A	J,I;B	L,(E)(I*1);N	H,J;AG	G;a1:O	G,G;W	a0
T

TEXT ·Fn2673(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
v l1+16(FP),X0
v l2+24(FP),X1
B	32(E),H;F	8(J),G;B$0,(H)(G*1);A	J,G;B$4607182418800017408,I;B	I,(H)(G*1);F	16(J),G;B$0,(H)(G*1);F	40(J),G;v	X1,(H)(G*1);F	32(J),G;v	X0,(H)(G*1);F	24(J),G;B	I,(H)(G*1);A$1,E
A E,r0+32(FP)
T

TEXT ·Fn26778(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
F-91(J),H;B	32(E),G;K	H,$88;AC	a2;F-181(J),H;K	H,$88;AN	a0;F-270(J),H;AQ	H;B	·_consts+1752(SB),J;F(J)(H*2),H;A	H,H;q	G,H;AP(H),H;U	a1;a0:A$1,H;a1:A	H,E
A E,r0+16(FP)
T
a2:B	·_consts+1744(SB),H;F(H)(J*2),H;A	H,H;q	G,H;AP(H),E
A E,r0+16(FP)
T

TEXT ·Fn26790(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);F-1(H),G;R	DL,G;K	G,$7;AC	a0;M	H,H;U	a2;a0:B	32(E),G;F(J)(H*4),H;F	216(H),H;A	H,H;A(H)(G*1),H;K	H,$-1;W	a1;M	H,H;U	a2;a1:F(J)(H*4),H;F	396(H),H;A	H,H;A(H)(G*1),H;a2:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn26813(SB),$160-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;M	X,X;U	a1;a0:A	X,148a;A	I,S;R(G)(S*1),S;A	L,Y;R(G)(Y*1),Y;F(H)(H*1),V;A	J,Z;n	V,J;F(X)(J*1),V;A	V,132a;A	V,V;R(G)(V*1),L;A	Z,V;n	H,Z;N	X,Z;A	Z,128a;A	Z,Z;R(G)(Z*1),I;F(X)(V*1),Z;A	Z,124a;A	Z,Z;R(G)(Z*1),Q;N	H,V;N	X,V;A	V,120a;A	V,V;R(G)(V*1),X;A	S,J;A	Y,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26810(SB);C 32a,E
A	l4+24(FP),G
A	G,G
B	m+0(FP),S
q	32(S),G;R(G),H;A	E,J;A	132a,L;A	128a,I;A	124a,Q;A	120a,X;B	S,E;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),G;A	148a,X;u	X
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
a1:K	X,$4;W	a0;M	X,X;U	a3;a2:A	X,144a;A	I,S;R(G)(S*1),S;A	L,Y;R(G)(Y*1),Y;F(H)(H*1),V;A	J,Z;n	V,J;F(X)(J*1),V;F	4(V),V;A	V,116a;A	V,V;R(G)(V*1),L;A	Z,V;n	H,Z;F(X)(Z*1),Z;F	4(Z),Z;A	Z,112a;A	Z,Z;R(G)(Z*1),I;F(X)(V*1),Z;F	4(Z),Z;A	Z,108a;A	Z,Z;R(G)(Z*1),Q;N	H,V;F(X)(V*1),V;F	4(V),V;A	V,104a;A	V,V;R(G)(V*1),X;A	S,J;A	Y,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26810(SB);C 32a,E
A	l4+24(FP),G
A	G,G
B	m+0(FP),S
q	32(S),G;R(G),H;A	E,J;A	116a,L;A	112a,I;A	108a,Q;A	104a,X;B	S,E;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),G;A	144a,X;u	X
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
a3:K	X,$4;W	a2;M	X,X;U	a5;a4:A	X,140a;A	I,S;R(G)(S*1),S;A	L,Y;R(G)(Y*1),Y;F(H)(H*1),V;A	J,Z;n	V,J;F(X)(J*1),V;F	8(V),V;A	V,100a;A	V,V;R(G)(V*1),L;A	Z,V;n	H,Z;F(X)(Z*1),Z;F	8(Z),Z;A	Z,96a;A	Z,Z;R(G)(Z*1),I;F(X)(V*1),Z;F	8(Z),Z;A	Z,92a;A	Z,Z;R(G)(Z*1),Q;N	H,V;F(X)(V*1),V;F	8(V),V;A	V,88a;A	V,V;R(G)(V*1),X;A	S,J;A	Y,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26810(SB);C 32a,E
A	l4+24(FP),G
A	G,G
B	m+0(FP),S
q	32(S),G;R(G),H;A	E,J;A	100a,L;A	96a,I;A	92a,Q;A	88a,X;B	S,E;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),G;A	140a,X;u	X
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
a5:K	X,$4;W	a4;M	X,X;U	a7;a6:A	X,136a;A	I,S;R(G)(S*1),S;A	L,Y;R(G)(Y*1),Y;F(H)(H*1),V;A	J,Z;n	V,J;F(X)(J*1),V;F	12(V),V;A	V,84a;A	V,V;R(G)(V*1),L;A	Z,V;n	H,Z;F(X)(Z*1),Z;F	12(Z),Z;A	Z,80a;A	Z,Z;R(G)(Z*1),I;F(X)(V*1),Z;F	12(Z),Z;A	Z,76a;A	Z,Z;R(G)(Z*1),Q;N	H,V;F(X)(V*1),V;F	12(V),V;A	V,72a;A	V,V;R(G)(V*1),X;A	S,J;A	Y,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26810(SB);C 32a,E
A	l4+24(FP),G
A	G,G
B	m+0(FP),S
q	32(S),G;R(G),H;A	E,J;A	84a,L;A	80a,I;A	76a,Q;A	72a,X;B	S,E;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),G;A	136a,X;u	X
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
a7:K	X,$4;W	a6
T

TEXT ·Fn26822(SB),$192-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;M	X,X;U	a1;a0:A	X,132a;A	I,V;R(G)(V*1),V;A	L,Z;R(G)(Z*1),Z;A	H,d;AQ	H;F(H)(H*2),H;N	J,H;N	X,H;A	H,116a;A	H,J;R(G)(J*1),L;A	L,152a;F(d)(H*1),J;A	J,J;R(G)(J*1),I;A	I,180a;F(H)(d*2),H;A	H,J;R(G)(J*1),Q;A	Q,176a;F(H)(d*1),J;A	J,J;R(G)(J*1),X;A	X,172a;F(H)(d*2),H;A	H,J;R(G)(J*1),S;A	S,168a;N	H,d;A	d,100a;A	d,d;R(G)(d*1),Y;A	Y,164a;A	V,J;A	Z,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;P ·gcasmFwdFn26818(SB);C 40a,E;A	E,136a
A	l4+24(FP),G
A	G,G
B	m+0(FP),E
q	32(E),G;R(G),G;A	G,160a;A	152a,J;A	180a,H;A	176a,L;A	172a,I;A	168a,Q;A	164a,X;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26819(SB);C 32a,E
A	l1+12(FP),G
A	G,V;s$2,G;A	100a,Q;n	G,Q;F(V)(Q*1),X;F(Q)(V*2),S;F(V)(S*1),Y;F(S)(V*2),G;A	G,48a;A	136a,J;A	160a,H;A	E,L;A	116a,I
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;A 48a,V;A V,40a;P ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),G;A	132a,X;u	X
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
a1:K	X,$4;W	a0;M	X,X;U	a3;a2:A	X,128a;A	I,V;R(G)(V*1),V;A	L,Z;R(G)(Z*1),Z;A	H,d;AQ	H;F(H)(H*2),H;N	J,H;F(X)(H*1),J;F(X)(H*1),H;F	4(H),H;A	H,112a;A	H,H;R(G)(H*1),L;A	L,152a;F(J)(d*1),H;F	4(H),H;A	H,H;R(G)(H*1),I;A	I,180a;F(J)(d*2),H;F(J)(d*2),J;F	4(J),J;A	J,J;R(G)(J*1),Q;A	Q,176a;F(H)(d*1),J;F	4(J),J;A	J,J;R(G)(J*1),X;A	X,172a;F(H)(d*2),J;F(H)(d*2),H;F	4(H),H;A	H,H;R(G)(H*1),S;A	S,168a;F(J)(d*1),H;A	H,164a;F(J)(d*1),d;F	4(d),d;A	d,d;R(G)(d*1),Y;A	Y,160a;A	V,J;A	Z,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;P ·gcasmFwdFn26818(SB);C 40a,E;A	E,148a
A	l4+24(FP),G
A	G,G
B	m+0(FP),E
q	32(E),G;R(G),G;A	G,156a;A	152a,J;A	180a,H;A	176a,L;A	172a,I;A	168a,Q;A	160a,X;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26819(SB);C 32a,E
A	l1+12(FP),G
A	G,V;s$2,G;A	164a,Q;n	G,Q;F	4(Q),G;F(V)(Q*1),X;F	4(X),X;F(Q)(V*2),Z;F(Q)(V*2),S;F	4(S),S;F(V)(Z*1),Y;F	4(Y),Y;F(Z)(V*2),V;F	4(V),V;A	V,48a;A	148a,J;A	156a,H;A	E,L;A	112a,I;A	G,Q
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;A 48a,V;A V,40a;P ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),G;A	128a,X;u	X
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
a3:K	X,$4;W	a2;M	X,X;U	a5;a4:A	X,124a;A	I,V;R(G)(V*1),V;A	L,Z;R(G)(Z*1),Z;A	H,d;AQ	H;F(H)(H*2),H;N	J,H;F(X)(H*1),J;F(X)(H*1),H;F	8(H),H;A	H,108a;A	H,H;R(G)(H*1),L;A	L,152a;F(J)(d*1),H;F	8(H),H;A	H,H;R(G)(H*1),I;A	I,180a;F(J)(d*2),H;F(J)(d*2),J;F	8(J),J;A	J,J;R(G)(J*1),Q;A	Q,176a;F(H)(d*1),J;F	8(J),J;A	J,J;R(G)(J*1),X;A	X,172a;F(H)(d*2),J;F(H)(d*2),H;F	8(H),H;A	H,H;R(G)(H*1),S;A	S,168a;F(J)(d*1),H;A	H,164a;F(J)(d*1),d;F	8(d),d;A	d,d;R(G)(d*1),Y;A	Y,160a;A	V,J;A	Z,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;P ·gcasmFwdFn26818(SB);C 40a,E;A	E,144a
A	l4+24(FP),G
A	G,G
B	m+0(FP),E
q	32(E),G;R(G),G;A	G,156a;A	152a,J;A	180a,H;A	176a,L;A	172a,I;A	168a,Q;A	160a,X;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26819(SB);C 32a,E
A	l1+12(FP),G
A	G,V;s$2,G;A	164a,Q;n	G,Q;F	8(Q),G;F(V)(Q*1),X;F	8(X),X;F(Q)(V*2),Z;F(Q)(V*2),S;F	8(S),S;F(V)(Z*1),Y;F	8(Y),Y;F(Z)(V*2),V;F	8(V),V;A	V,48a;A	144a,J;A	156a,H;A	E,L;A	108a,I;A	G,Q
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;A 48a,V;A V,40a;P ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),G;A	124a,X;u	X
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
a5:K	X,$4;W	a4;M	X,X;U	a7;a6:A	X,120a;A	I,V;R(G)(V*1),V;A	L,Z;R(G)(Z*1),Z;A	H,d;AQ	H;F(H)(H*2),H;N	J,H;F(X)(H*1),J;F(X)(H*1),H;F	12(H),H;A	H,104a;A	H,H;R(G)(H*1),L;A	L,152a;F(J)(d*1),H;F	12(H),H;A	H,H;R(G)(H*1),I;A	I,180a;F(J)(d*2),H;F(J)(d*2),J;F	12(J),J;A	J,J;R(G)(J*1),Q;A	Q,176a;F(H)(d*1),J;F	12(J),J;A	J,J;R(G)(J*1),X;A	X,172a;F(H)(d*2),J;F(H)(d*2),H;F	12(H),H;A	H,H;R(G)(H*1),S;A	S,168a;F(J)(d*1),H;A	H,164a;F(d)(J*1),d;F	12(d),d;A	d,d;R(G)(d*1),Y;A	Y,160a;A	V,J;A	Z,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;P ·gcasmFwdFn26818(SB);C 40a,E;A	E,140a
A	l4+24(FP),G
A	G,G
B	m+0(FP),E
q	32(E),G;R(G),G;A	G,156a;A	152a,J;A	180a,H;A	176a,L;A	172a,I;A	168a,Q;A	160a,X;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn26819(SB);C 32a,E
A	l1+12(FP),G
A	G,V;s$2,G;A	164a,Q;n	G,Q;F	12(Q),G;F(V)(Q*1),X;F	12(X),X;F(Q)(V*2),Z;F(Q)(V*2),S;F	12(S),S;F(V)(Z*1),Y;F	12(Y),Y;F(Z)(V*2),V;F	12(V),V;A	V,48a;A	140a,J;A	156a,H;A	E,L;A	104a,I;A	G,Q
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;A Y,36a;A 48a,V;A V,40a;P ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),G;A	120a,X;u	X
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),L
A	l4+24(FP),Q
a7:K	X,$4;W	a6
T

TEXT ·Fn2686(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
O	J,J;AY	a0;A$9722731,H;U	a3;a0:O	H,H;AY	a1;A$9722731,H;U	a3;a1:B	E,G;A$2147483647,E;B	G,I;M	G,G;DIVL	H;K	E,J;AJ	a2;M	E,E;U	a4;a2:B	I,E;A$9722834,H;a3:
B	E,m+0(FP)
A$4,J;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn2709(SB)
B	m+0(FP),G
K	40(G),$0;W	a5;A$1,E;a4:
A E,r0+16(FP)
T
a5:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn26893(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a1
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;F	20(J),I;A(I)(G*1),I;O	I,I;c	a0;F-4(I),H;A	H,H;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
a0:M	H,H;U	a3;a1:
T
a2:N$4,H;a3:K	H,$12;c	a4;F(H)(J*1),I;A	I,I;A(G)(I*1),I;O	I,I;c	a2;A	H,52a;F-4(I),H;A	H,H;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	52a,H
A	l0+8(FP),J
U	a2;a4:F	28(J),I;A(G)(I*1),I;O	I,I;c	a5;F-4(I),H;A	H,H;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),J
a5:M	H,H;A$44,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);U	a1

TEXT ·Fn26927(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);O	H,H;W	a0;A$8,H;U	a3;a0:O	L,L;W	a1;A$8,H;U	a3;a1:B	32(E),G;B	·_consts+1760(SB),Q;N	J,Q;A(G)(Q*1),Q;O	Q,Q;W	a2;B	·_consts+1768(SB),X;N	J,X;A	L,(G)(X*1);B	·_consts+1776(SB),L;N	J,L;A	H,(G)(L*1);B	·_consts+1784(SB),H;N	J,H;A	I,(G)(H*1);O	Q,Q;a2:AS	CL;R	CL,H;a3:A	H,E
A E,r0+24(FP)
T

TEXT ·Fn26953(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,H;A(G)(H*1),H;O	H,H;c	a1;B	·_consts+1760(SB),I;N	I,J;A(J)(G*1),J;O	J,J;W	a0;A$1,E
A E,r0+16(FP)
T
a0:N$16,J;A(G)(J*1),J;A(J)(G*1),J;B	·_consts+1792(SB),I;N	J,I;A(I)(G*1),I;A	H,L;A	I,(G)(L*1);B	·_consts+1800(SB),I;N	I,J;A(J)(G*1),J;N$4,H;A	J,(G)(H*1);M	E,E
A E,r0+16(FP)
T
a1:A$8,E
A E,r0+16(FP)
T

TEXT ·Fn26954(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,H;A(G)(H*1),H;O	H,H;c	a1;B	·_consts+1760(SB),I;N	I,J;A(J)(G*1),J;O	J,J;W	a0;A$1,E
A E,r0+16(FP)
T
a0:N$16,J;A(G)(J*1),J;A(J)(G*1),J;B	·_consts+1808(SB),I;N	J,I;A(I)(G*1),I;A	H,L;A	I,(G)(L*1);B	·_consts+1816(SB),I;N	I,J;A(J)(G*1),J;N$4,H;A	J,(G)(H*1);M	E,E
A E,r0+16(FP)
T
a1:A$8,E
A E,r0+16(FP)
T

TEXT ·Fn26958(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,H;A(G)(H*1),H;O	H,H;c	a1;B	·_consts+1760(SB),I;N	I,J;A(J)(G*1),J;O	J,J;W	a0;A$1,E
A E,r0+16(FP)
T
a0:N$16,J;A(G)(J*1),J;A(J)(G*1),J;B	·_consts+1824(SB),I;N	J,I;A(I)(G*1),I;A	H,L;A	I,(G)(L*1);B	·_consts+1832(SB),I;N	I,J;B(G)(J*1),J;N$4,H;ROLQ$32,J;B	J,(G)(H*1);M	E,E
A E,r0+16(FP)
T
a1:A$8,E
A E,r0+16(FP)
T

TEXT ·Fn26965(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,H;A(G)(H*1),H;O	H,H;c	a1;B	·_consts+1760(SB),I;N	I,J;A(J)(G*1),J;O	J,J;W	a0;A$1,E
A E,r0+16(FP)
T
a0:N$16,J;A(G)(J*1),J;A(J)(G*1),J;B	·_consts+1840(SB),I;N	J,I;R(I)(G*1),I;A	H,L;A	I,(G)(L*1);B	·_consts+1848(SB),I;N	I,J;R(J)(G*1),J;N$4,H;A	J,(G)(H*1);M	E,E
A E,r0+16(FP)
T
a1:A$8,E
A E,r0+16(FP)
T

TEXT ·Fn26973(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	H,H;q	32(E),H;A(H),H;A	H,G;s$3,H;N$-131072,H;C	G,G;C	J,J;AZ	J,G;C	H,H;AO(G)(H*1),J;Al	J,J;AF	a0;AO(G)(H*1),H;AO-128(H),H;Az	H;AR$8,H;Az	H;U	a1;a0:AO(G)(H*1),H;AO	128(H),H;AR$8,H;a1:B	H,E
A E,r0+16(FP)
T

TEXT ·Fn26974(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
N$4,H;q	32(E),H;A(H),H;A	H,G;s$3,H;N$-131072,H;C	G,G;C	J,J;AZ	J,G;C	H,H;AO(G)(H*1),J;Al	J,J;AF	a0;AO(G)(H*1),H;AO-128(H),H;Az	H;AR$8,H;Az	H;U	a1;a0:AO(G)(H*1),H;AO	128(H),H;AR$8,H;a1:B	H,E
A E,r0+16(FP)
T

TEXT ·Fn27000(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	I,Q;N(G)(Q*1),L;A	J,Q;A(G)(Q*1),Q;K	Q,L;Ac	a0;M	H,H;U	a3;a0:N$4,I;N(G)(I*1),H;F	8(J),I;A(I)(G*1),I;K	I,H;Ac	a1;M	H,H;U	a3;a1:F	4(J),I;A(I)(G*1),I;K	I,L;AY	a2;M	H,H;U	a3;a2:N$12,J;A(J)(G*1),G;K	G,H;BK	CL;R	CL,H;a3:A	H,E
A E,r0+24(FP)
T

TEXT ·Fn27009(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;B	·_consts+1856(SB),G;N	J,G;AB$0,(E)(G*1);F	6861(J),G;K	H,$2;A$4,H;A$2,J;Ad	J,H;U	a1;a0:A	G,J;AB$0,(E)(J*1);u	G;AG	H;a1:O	H,H;W	a0
T

TEXT ·Fn27037(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	16(J),I;A(G)(I*1),L;F	20(J),Q;k(Q)(G*1),X;A	X,S;j$-256,X;f$1,X;F	4(X),Y;A	Y,V;s$16,Y;K	L,Y;A$0,Z;A	Y,d;As	Z,Y;AJ	a0;n	X,S;F-4(S),X;A	X,V;a0:F	22(J),X;A	L,S;n	Y,L;u	L;A	V,Y;AO(Y)(Y*1),Y;AO	1(Y),Y;BSRQ	Y,Y;q$-32,Y;Az	Y;M$31,Y;F-15(Y),Z;AQ	Z;C	Z,H;s	H,V;Aa	V,(G)(Q*1);k(X)(G*1),Q;F(Y)(Q*1),Q;F-15(Q),Q;Aa	Q,(G)(X*1);s	H,L;AG	L;A	L,(G)(I*1);AP	Q,G;O	G,G;At	a1;K	S,d;U	a2;a1:A	S,36a;A	d,32a;B E,(g);A J,8a;P ·gcasmFwdFn27036(SB);A	36a,H;A	32a,G;K	H,G;a2:BJ	CL;R	CL,E
A E,r0+16(FP)
T

TEXT ·Fn27038(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;F	20(J),G;F	22(J),I;F	16(J),Q;F	1(H),X;A	L,S;AO(S)(S*1),S;AO	1(S),S;AO(E)(I*1),Y;BSRQ	S,S;q$-32,S;Az	S;M$31,S;F-15(S),V;AQ	V;C	V,H;s	H,L;Aa	L,(E)(G*1);k(E)(I*1),G;F(G)(S*1),G;F-15(G),G;Aa	G,(E)(I*1);s	H,X;F-1(X),L;A	L,(E)(Q*1);AP	G,G;O	G,G;AF	a0;AP(Y),G;F	8(J),X;F	12(J),S;F-8(G),Y;A(X)(E*1),X;A(S)(E*1),V;AQ	Y;U	a2;a0:
T
a1:A	V,Z;R(E)(Z*1),Z;C	Y,H;s	H,Z;C	Z,Z;C	L,L;XORQ	Z,L;u	V;N$8,G;N$-8,Y;a2:O	Y,Y;At	a3;K	V,X;AJ	a1;a3:K	V,X;AJ	a4;F	4(J),H;A(H)(E*1),J;AP	G,X;n	X,J;N$16384,J;A	J,(E)(H*1);A$16384,G;a4:Aa	G,(E)(I*1);A	L,(E)(Q*1);A	V,(E)(S*1);U	a0

TEXT ·Fn2707(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),J;A	J,56a;F-16(J),G;F-8(J),I;q	32(E),I;A	G,80(E);A	L,(I);N$-4,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13849(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;B	32(G),I;A	56a,Q;F-4(Q),X
A	l0+8(FP),J
F	12(J),S;q	I,S;C(S),S;B	64(G),Y;A(X)(I*1),H;l	Y,S;AC	a3;B	56(G),I;y$4,S;B(I)(S*1),Y;B	8(I)(S*1),I;B	Ty2(SB),S;l	Y,S;W	a2;A	X,60a;B(I),Q;A	E,L;B	G,E;B	I,G;AD$-32;P	Q;AD$32
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H;A	60a,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:
T
a1:A	56a,E;A	E,80(H)
T
a2:B	Y,E;B	S,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);AA	E,E

TEXT ·Fn2708(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-16(X),Q;A	Q,80(E);F-4(X),Q;A	H,(I)(Q*1);B	·_consts+288(SB),Q;A(I)(Q*1),I;O	I,I;c	a2;B	64(E),Q;C	I,I;l	Q,I;AC	a4;B	56(E),Q;y$4,I;B(Q)(I*1),S;B	8(Q)(I*1),G;B	Ty15(SB),I;l	S,I;W	a3
B	E,m+0(FP)
A	X,28a;B(G),I;A	H,L;A	J,H;A$4,J;P	I
B	m+0(FP),I
K	40(I),$0;W	a1;B	I,E;A	28a,X;U	a2;a1:
T
a2:A	X,80(E)
T
a3:B	S,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn27151(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+1864(SB),G;N	J,G;R(G)(H*1),G;B	·_consts+1872(SB),I;N	J,I;R(I)(H*1),I;B	·_consts+1880(SB),L;N	J,L;R(L)(H*1),L;B	·_consts+1888(SB),Q;N	J,Q;R(Q)(H*1),Q;N	Q,L;N	L,I;N	I,G;B	·_consts+1896(SB),I;N	J,I;R(I)(H*1),I;B	·_consts+1904(SB),L;N	J,L;R(L)(H*1),L;B	·_consts+1912(SB),Q;N	Q,J;R(J)(H*1),H;N	L,H;N	I,H;K	H,G;A$0,E;A$2,H;CMOVLLS	H,E;A$1,H;Ag	H,E
A E,r0+16(FP)
T

TEXT ·Fn27197(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(J),I;A(G)(I*1),I;F	8(H),L;A(G)(L*1),L;K	L,I;c	a0;M	H,H;U	a3;a0:A	J,I;A(G)(I*1),I;A	H,L;A(G)(L*1),L;K	L,I;c	a1;M	H,H;U	a3;a1:F	12(J),I;A(G)(I*1),I;F	12(H),L;A(G)(L*1),L;K	L,I;c	a2;M	H,H;U	a3;a2:N$4,J;A(J)(G*1),J;N$4,H;A(H)(G*1),H;K	H,J;AV	CL;R	CL,H;a3:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn27208(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	J,G;q	32(E),G;k(G),J;A	J,I;f$1,J;A	I,L;f$12,I;A	L,Q;f$3,L;M	I,L;M	L,Q;M	J,Q;s$15,Q;w	J,Q;Aa	Q,(G);C	H,G;A	H,E;B	G,H;A$-1,J;s	H,J;C	J,G;NOTQ	G;k	Q,J;F-16(E),I;AQ	I;C	I,H;f	H,J;j	G,J;A	J,E
A E,r0+16(FP)
T

TEXT ·Fn27258(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-588,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27259(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-584,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27260(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-580,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27261(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-572,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27262(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-564,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27267(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-540,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27268(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-536,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27269(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-532,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27270(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-528,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27272(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-484,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27273(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-480,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27275(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-476,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27276(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-472,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27277(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-468,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27278(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-464,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27279(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-460,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27280(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-456,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27281(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-452,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27282(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-448,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27283(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-444,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27284(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-440,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27285(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-436,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27286(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-432,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27287(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-428,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27288(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-424,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27289(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-420,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27290(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-416,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27291(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-412,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27292(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-408,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27293(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-340,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27294(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-336,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27295(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-316,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27296(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-312,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27297(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-308,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27298(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-304,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27299(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-300,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27300(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-404,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27301(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-400,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27302(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-296,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27303(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-292,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27304(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-288,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27305(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-284,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27306(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-280,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27307(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-276,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27308(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-272,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27309(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-268,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27310(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-264,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27311(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-260,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27312(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-256,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27313(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-252,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27314(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-248,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27315(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-244,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27316(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-240,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27317(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-236,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27318(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-232,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27319(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-228,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27320(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-224,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27321(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-220,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27322(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-216,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27323(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-212,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27324(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-208,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27325(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-204,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27326(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-200,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27327(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-196,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27328(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-192,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27329(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-188,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27330(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-184,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27331(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-180,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27332(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-176,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27334(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-148,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27335(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-144,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27336(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-140,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27337(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-136,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27338(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-128,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27339(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-80,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27340(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-76,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27341(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-72,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27342(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-395,Q;AB	DL,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27343(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-392,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27344(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-388,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27345(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-384,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27346(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-380,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27347(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-320,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27348(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-376,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27349(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-372,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27350(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-368,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27351(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-364,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27352(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-360,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27353(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-576,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27354(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-524,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27355(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-520,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27356(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-516,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27357(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-512,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27359(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-348,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27360(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-344,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27363(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-496,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27365(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-332,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27368(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-168,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27369(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-164,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27370(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-324,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27371(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-64,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27373(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-88,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27374(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-84,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27381(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-124,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27382(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-60,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27383(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-16,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27384(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-68,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27386(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-132,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27387(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-48,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27389(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-40,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27390(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-28,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27399(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-160,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27400(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-12,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27401(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-568,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27403(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-8,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27411(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-156,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27412(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,56a;A	80(E),G;A	G,48a;F-592(G),I;A	I,80(E);N$-588,G;A	G,52a;F	1076(J),H;A	G,J;A$588,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l1+12(FP),G
A	G,G;B	56a,I;A(I)(G*1),G;A	48a,Q;N$-152,Q;A	G,(I)(Q*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

TEXT ·Fn27431(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;O	H,H;A$0,I;Ah	H,I;M	E,E;U	a1;a0:A	J,H;A(G)(H*1),H;A	H,L;AK$31,H;M	H,L;n	H,L;N	L,E;N$4,J;AG	I;a1:O	I,I;W	a0
A E,r0+16(FP)
T

TEXT ·Fn27432(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;O	H,H;A$0,I;Ah	H,I;M	E,E;U	a1;a0:A	J,H;q	G,H;AP(H),H;A	H,L;AK$31,H;M	H,L;n	H,L;N	L,E;N$2,J;AG	I;a1:O	I,I;W	a0
A E,r0+16(FP)
T

TEXT ·Fn27437(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	·_consts+1920(SB),I;N	H,I;A(I)(G*1),I;N$140,I;A(I)(G*1),H;f$3,H;j$1,H;A$16384,G;s	H,G;C	G,J;q$35,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;O	E,E;W	a0;M	Q,Q;U	a1;a0:F	35(E),Q;j$-32,Q;F-4(Q),X;A	X,X;A	E,(I)(X*1);a1:B	·_consts+1928(SB),X
A	l1+12(FP),S
N	S,X;A	Q,(I)(X*1);O	Q,Q;W	a2
A	l0+8(FP),Q
N$44,Q;A(Q)(I*1),J;B	G,E;A$2,H;A$8863723,L;M	I,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·Fn26098(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;a2:
T
a3:
T

TEXT ·Fn27493(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),H;A	80(E),G;A	G,40a;F-16(G),I;A	I,80(E);N$-4,G;A	G,44a;A$0,(H)(G*1);A	J,J;B	J,48a;B E,(g);B J,8a;P ·gcasmFwdFn26906(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;K	E,$8;AN	a3;A	40a,J;K	J,$4;c	a2
A	l1+12(FP),I
O	I,I;c	a1
A	l2+16(FP),L
K	E,L;AN	a0;B	48a,Q;M	X,X;U	a6;a0:A$-1,E;U	a4;a1:A$-1,E;U	a4;a2:A$-1,E;U	a4;a3:A$-1,E;a4:A	44a,J;A(G)(J*1),G;A	40a,J;A	J,80(H)
A	l2+16(FP),H
K	G,H;AS	CL;R	CL,H;O	E,E;AS	DL;R	DL,E;w	H,E
A E,r0+24(FP)
T
a5:B	Q,S;j$127,S;F(X)(I*1),Y;A	Y,Y;AR$7,Q;u	X;Al	Q,Q;A$-128,V;A$0,Z;Ag	Z,V;w	S,V;AB	R12B,(G)(Y*1);a6:K	E,X;W	a5;F-4(J),I;A	I,I;A	E,(G)(I*1);M	E,E;U	a4

TEXT ·Fn2751(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,I;A(G)(I*1),I;A	H,L;A(G)(L*1),L;K	L,I;c	a0;M	H,H;U	a3;a0:F	4(J),I;A(I)(G*1),I;F	4(H),L;A(L)(G*1),L;K	L,I;c	a1;M	H,H;U	a3;a1:F	8(J),I;A(G)(I*1),I;F	8(H),L;A(G)(L*1),L;K	L,I;c	a2;M	H,H;U	a3;a2:N$12,J;A(G)(J*1),J;N$12,H;A(G)(H*1),H;K	H,J;AV	CL;R	CL,H;a3:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn27530(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	4048(J),I;A(G)(I*1),I;A(G)(I*1),I;N$155,I;k(G)(I*1),I;j$7,I;F(J)(I*4),J;B	·_consts+1936(SB),I;N	I,J;A(G)(J*1),J;O	J,J;c	a0;M	H,H;U	a6;a0:B	·_consts+1944(SB),J;N	J,H;R(G)(H*1),H;O	L,L;c	a5;R	CL,H;F-11(H),G;K	G,$5;AY	a2;K	G,$1;AN	a1;A$3,H;U	a5;a1:K	G,$2;AF	a5;U	a4;a2:K	H,$17;W	a3;A$9,H;U	a5;a3:K	H,$18;W	a4;A$10,H;U	a5;a4:K	H,$4;W	a5;A$3,H;a5:R	CL,H;a6:A	H,E
A E,r0+24(FP)
T

TEXT ·Fn27553(SB),$128-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
v l2+16(FP),X0
B	32(E),G;B	·_consts+1952(SB),Q;N	J,Q;B	·_consts+1960(SB),X;N	J,X;R(G)(X*1),X;A	X,116a;A(Q)(G*1),G;A	G,88a;A	H,L;v	·gcf64_3ff0000000000000(SB),X0;M	I,I;A	X,H;B E,(g);A J,8a;A H,12a;A L,16a;v X0,24a;A I,32a;P ·gcasmFwdFn29486(SB);C 40a,E;A	E,104a
B	m+0(FP),G
B	32(G),Q;B	·_consts+1968(SB),X
A	l0+8(FP),J
N	J,X;B	·_consts+1976(SB),S;N	J,S;A(X)(Q*1),X;A(S)(Q*1),S;U	a1;a0:
B	m+0(FP),Y
B	32(Y),V;K	E,S;A	108a,Z;Ah	Z,X;A	G,E;B	Y,G
A	l0+8(FP),J
A	Q,S;B	V,Q;a1:K	S,X;AF	ab;A	X,108a;A	S,112a;F(S)(X*1),L;AK$1,L;A	L,100a;B	G,E;A	116a,H;v	·gcf64_3ff0000000000000(SB),X0;M	I,I;B E,(g);A J,8a;A H,12a;A L,16a;v X0,24a;A I,32a;P ·gcasmFwdFn29486(SB);C 40a,E;A	104a,G;Af	X1,X1;Am	G,X1
v	l2+16(FP),X2
Ak	X2,X1;AW	X1,X1;W	a2;JPC	a3;a2:M	Q,Q;U	a6;a3:v	·gcf64_c1e0000000000000(SB),X3;AW	X1,X3;AJ	a4;A$-2147483648,Q;U	a6;a4:v	·gcf64_41e0000000000000(SB),X4;AW	X4,X1;AJ	a5;A$2147483647,Q;U	a6;a5:BB	X1,Q;a6:A	100a,X;F	1(X),S;K	E,Q;A	112a,Q;Ah	S,Q;AW	X1,X1;W	a7;JPC	a8;a7:M	S,S;U	a0;a8:v	·gcf64_c1e0000000000000(SB),X3;AW	X1,X3;AJ	a9;A$-2147483648,S;U	a0;a9:v	·gcf64_41e0000000000000(SB),X3;AW	X3,X1;AJ	aa;A$2147483647,S;U	a0;aa:BB	X1,S;U	a0;ab:
A	l1+12(FP),E
n	E,S;A	S,96a;A	88a,H;N$8,H;A(Q)(H*1),H;AM	H,E;A	E,92a;A$100,J;A E,(g);A J,4a;P Hp233(SB);C 8a,E;A	96a,H;A	H,G;AQ	H;K	E,H;AF	ac;A	92a,E;AQ	E;A$100,J;A E,(g);A J,4a;P Hp233(SB);C 8a,E;A	E,G;ac:A	G,E
A E,r0+24(FP)
T

TEXT ·Fn28062(SB),$56-40
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
A	80(E),G;A	G,0a;F-16(G),V;B	32(E),Z;A	V,80(E);A	Q,d;s$2,Q;N	J,J;B	E,40a;M	E,E;A	E,4a;M	E,E;B	E,16a;M	E,E;B	E,24a;B	40a,E;U	a1;a0:F(L)(d*4),L;F(I)(d*4),I
A	l1+12(FP),E
A	8a,J;F(J)(E*2),J;u	H
B	m+0(FP),E
A	H,4a
A	l1+12(FP),H
a1:A	4a,H;K	X,H;c	a5;A	J,8a;B	E,32a;M	E,E;A	E,12a;U	a3;a2:A	G,S;AM	G,G;A	G,G;C	S,S;A	E,Y;B	24a,E;q	G,E;B	E,G;B	16a,E;q	S,E;N$2,J;F	4(Y),S
A	l7+36(FP),Y
A	S,12a;B	E,16a;B	G,24a;A	0a,G
A	l6+32(FP),S
a3:A	12a,E;K	E,Q;c	a0;F(E)(L*1),S;A	S,S;A(S)(Z*1),S;F(E)(I*1),Y;A	Y,Y;A(Y)(Z*1),Y;A	J,G;k(Z)(G*1),G;AM	Y,G;n	G,S;O	S,S;AF	a4;F-2048(S),G;AQ	G;f$12,G;AQ	G;U	a2;a4:F	2048(S),G;f$12,G;U	a2;a5:A	V,H;B	24a,J;B	J,(Z)(H*1);F-8(G),J;A	J,J;B	16a,I;B	I,(Z)(J*1);F-8(G),J;B(J)(Z*1),J;A	Y,I;A	J,(Z)(I*1);B(Z)(H*1),H;A	S,J;A	H,(Z)(J*1);A	G,80(E)
T

TEXT ·Fn28202(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-16384(G),X;B	32(E),S;A	X,80(E);A	X,Y;M	V,V;U	a1;a0:N	I,L;n$-128,X;n$-128,Q;u	V;a1:K	V,$128;c	a4;M	Z,Z;U	a3;a2:F(Z)(Q*1),d;A	d,d;R(d)(S*1),d;F(Z)(L*1),H;A	H,H;R(H)(S*1),H;F(d)(H*1),d;F	1(d),d;f$1,d;F(Z)(X*1),H;A	H,H;AB	R15B,(S)(H*1);u	Z
A	l1+12(FP),H
a3:K	Z,$128;W	a2;U	a0;a4:M	I,I;M	L,L;U	a6;a5:N	H,J;n$-128,Y;u	I;a6:K	I,$128;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;R(X)(S*1),X;F(Q)(Y*1),V;A	V,V;R(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;u	Q;a8:K	Q,$128;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28208(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-8192(G),X;B	32(E),S;A	X,80(E);A	X,Y;M	V,V;U	a1;a0:N	I,L;n$-128,X;n$-128,Q;u	V;a1:K	V,$64;c	a4;M	Z,Z;U	a3;a2:F(Z)(Q*1),d;A	d,d;R(d)(S*1),d;F(Z)(L*1),H;A	H,H;R(H)(S*1),H;F(d)(H*1),d;F	1(d),d;f$1,d;F(Z)(X*1),H;A	H,H;AB	R15B,(S)(H*1);u	Z
A	l1+12(FP),H
a3:K	Z,$128;W	a2;U	a0;a4:M	I,I;M	L,L;U	a6;a5:N	H,J;n$-128,Y;u	I;a6:K	I,$64;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;R(X)(S*1),X;F(Q)(Y*1),V;A	V,V;R(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;u	Q;a8:K	Q,$128;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28214(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-8192(G),X;B	32(E),S;A	X,80(E);A	X,Y;M	V,V;U	a1;a0:N	I,L;N$64,X;N$64,Q;u	V;a1:K	V,$128;c	a4;M	Z,Z;U	a3;a2:F(Z)(Q*1),d;A	d,d;R(d)(S*1),d;F(Z)(L*1),H;A	H,H;R(H)(S*1),H;F(d)(H*1),d;F	1(d),d;f$1,d;F(Z)(X*1),H;A	H,H;AB	R15B,(S)(H*1);u	Z
A	l1+12(FP),H
a3:K	Z,$64;W	a2;U	a0;a4:M	I,I;M	L,L;U	a6;a5:N	H,J;N$64,Y;u	I;a6:K	I,$128;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;R(X)(S*1),X;F(Q)(Y*1),V;A	V,V;R(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;u	Q;a8:K	Q,$64;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28220(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-4096(G),X;B	32(E),S;A	X,80(E);A	X,Y;M	V,V;U	a1;a0:N	I,L;N$64,X;N$64,Q;u	V;a1:K	V,$64;c	a4;M	Z,Z;U	a3;a2:F(Z)(Q*1),d;A	d,d;R(d)(S*1),d;F(Z)(L*1),H;A	H,H;R(H)(S*1),H;F(d)(H*1),d;F	1(d),d;f$1,d;F(Z)(X*1),H;A	H,H;AB	R15B,(S)(H*1);u	Z
A	l1+12(FP),H
a3:K	Z,$64;W	a2;U	a0;a4:M	I,I;M	L,L;U	a6;a5:N	H,J;N$64,Y;u	I;a6:K	I,$64;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;R(X)(S*1),X;F(Q)(Y*1),V;A	V,V;R(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;u	Q;a8:K	Q,$64;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28226(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-2048(G),X;B	32(E),S;A	X,80(E);A	X,Y;M	V,V;U	a1;a0:N	I,L;N$64,X;N$64,Q;u	V;a1:K	V,$32;c	a4;M	Z,Z;U	a3;a2:F(Z)(Q*1),d;A	d,d;R(d)(S*1),d;F(Z)(L*1),H;A	H,H;R(H)(S*1),H;F(d)(H*1),d;F	1(d),d;f$1,d;F(Z)(X*1),H;A	H,H;AB	R15B,(S)(H*1);u	Z
A	l1+12(FP),H
a3:K	Z,$64;W	a2;U	a0;a4:M	I,I;M	L,L;U	a6;a5:N	H,J;N$64,Y;u	I;a6:K	I,$32;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;R(X)(S*1),X;F(Q)(Y*1),V;A	V,V;R(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;u	Q;a8:K	Q,$64;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28304(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-1024(G),X;B	32(E),S;A	X,80(E);A	X,Y;M	V,V;U	a1;a0:N	I,L;N$64,X;N$64,Q;u	V;a1:K	V,$16;c	a4;M	Z,Z;U	a3;a2:F(Z)(Q*1),d;A	d,d;R(d)(S*1),d;F(Z)(L*1),H;A	H,H;R(H)(S*1),H;F(d)(H*1),d;F	1(d),d;f$1,d;F(Z)(X*1),H;A	H,H;AB	R15B,(S)(H*1);u	Z
A	l1+12(FP),H
a3:K	Z,$64;W	a2;U	a0;a4:M	I,I;M	L,L;U	a6;a5:N	H,J;N$64,Y;u	I;a6:K	I,$16;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;R(X)(S*1),X;F(Q)(Y*1),V;A	V,V;R(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;u	Q;a8:K	Q,$64;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28340(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-4096(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;n$-128,Q;n$-128,X;u	V;a1:K	V,$32;c	a4;A$64,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;n$-128,Y;u	I;a6:K	I,$32;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$128;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28346(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-4096(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$64,Q;N$64,X;u	V;a1:K	V,$64;c	a4;A$32,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$64,Y;u	I;a6:K	I,$64;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$64;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28352(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-2048(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$64,Q;N$64,X;u	V;a1:K	V,$32;c	a4;A$32,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$64,Y;u	I;a6:K	I,$32;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$64;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28358(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-1024(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$64,Q;N$64,X;u	V;a1:K	V,$16;c	a4;A$32,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$64,Y;u	I;a6:K	I,$16;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$64;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28364(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-1024(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$32,Q;N$32,X;u	V;a1:K	V,$32;c	a4;A$16,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$32,Y;u	I;a6:K	I,$32;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$32;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28370(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-512(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$32,Q;N$32,X;u	V;a1:K	V,$16;c	a4;A$16,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$32,Y;u	I;a6:K	I,$16;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$32;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28376(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-256(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$32,Q;N$32,X;u	V;a1:K	V,$8;c	a4;A$16,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$32,Y;u	I;a6:K	I,$8;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$32;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28380(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-256(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$16,Q;N$16,X;u	V;a1:K	V,$16;c	a4;A$8,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$16,Y;u	I;a6:K	I,$16;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$16;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28386(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-128(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$16,Q;N$16,X;u	V;a1:K	V,$8;c	a4;A$8,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$16,Y;u	I;a6:K	I,$8;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$16;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28405(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-512(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$16,Q;N$16,X;u	V;a1:K	V,$32;c	a4;A$8,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$16,Y;u	I;a6:K	I,$32;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$16;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28410(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-512(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$64,Q;N$64,X;u	V;a1:K	V,$8;c	a4;A$32,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$64,Y;u	I;a6:K	I,$8;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$64;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28413(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-2048(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;N$32,Q;N$32,X;u	V;a1:K	V,$64;c	a4;A$16,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;N$32,Y;u	I;a6:K	I,$64;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$32;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28418(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),G;F-2048(G),X;B	32(E),S;A	X,80(E);N	L,L;N	Q,Q;j$-2,X;A	X,Y;M	V,V;U	a1;a0:F(L)(I*2),L;n$-128,Q;n$-128,X;u	V;a1:K	V,$16;c	a4;A$64,Z;M	d,d;U	a3;a2:F(d)(Q*1),H;A	H,H;k(H)(S*1),H;F(d)(L*1),E;A	E,E;k(E)(S*1),E;F(H)(E*1),E;F	1(E),E;f$1,E;F(d)(X*1),H;A	H,H;Aa	E,(S)(H*1);N$2,d;AG	Z
B	m+0(FP),E
A	l1+12(FP),H
a3:O	Z,Z;W	a2;U	a0;a4:N	J,J;M	I,I;M	L,L;U	a6;a5:F(J)(H*2),J;n$-128,Y;u	I;a6:K	I,$16;c	a9;M	Q,Q;U	a8;a7:F(Q)(J*1),X;A	X,X;k(X)(S*1),X;F(Q)(Y*1),V;A	V,V;k(V)(S*1),V;n	V,X;A	X,V;AK$31,X;M	X,V;n	X,V;N	V,L;N$2,Q;a8:K	Q,$128;W	a7;U	a5;a9:A	G,80(E);A	L,E
A E,r0+32(FP)
T

TEXT ·Fn28428(SB),$16-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;M	E,E;M	Y,Y;U	a7;a0:M	E,E;M	Y,Y;U	a2;a1:N	H,J;N	I,L;N	S,X;n$-128,Q;u	E;a2:K	E,$128;c	a5;A	E,0a;M	V,V;U	a4;a3:F(V)(L*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(Q*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	0a,E
A	l3+20(FP),I
A	l6+32(FP),S
a4:K	V,$128;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:N	H,J;N	I,L;N	S,X;n$-128,Q;u	E;a7:K	E,$128;c	aa;A	E,4a;M	V,V;U	a9;a8:F(V)(Q*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(L*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	4a,E
A	l3+20(FP),I
A	l6+32(FP),S
a9:K	V,$128;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28430(SB),$16-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;M	E,E;M	Y,Y;U	a7;a0:M	E,E;M	Y,Y;U	a2;a1:N	H,J;N	I,L;N	S,X;n$-128,Q;u	E;a2:K	E,$64;c	a5;A	E,0a;M	V,V;U	a4;a3:F(V)(L*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(Q*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	0a,E
A	l3+20(FP),I
A	l6+32(FP),S
a4:K	V,$128;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:N	H,J;N	I,L;N	S,X;n$-128,Q;u	E;a7:K	E,$64;c	aa;A	E,4a;M	V,V;U	a9;a8:F(V)(Q*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(L*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	4a,E
A	l3+20(FP),I
A	l6+32(FP),S
a9:K	V,$128;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28431(SB),$16-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;M	E,E;M	Y,Y;U	a7;a0:M	E,E;M	Y,Y;U	a2;a1:N	H,J;N	I,L;N	S,X;N$64,Q;u	E;a2:K	E,$128;c	a5;A	E,0a;M	V,V;U	a4;a3:F(V)(L*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(Q*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	0a,E
A	l3+20(FP),I
A	l6+32(FP),S
a4:K	V,$64;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:N	H,J;N	I,L;N	S,X;N$64,Q;u	E;a7:K	E,$128;c	aa;A	E,4a;M	V,V;U	a9;a8:F(V)(Q*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(L*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	4a,E
A	l3+20(FP),I
A	l6+32(FP),S
a9:K	V,$64;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28432(SB),$16-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;M	E,E;M	Y,Y;U	a7;a0:M	E,E;M	Y,Y;U	a2;a1:N	H,J;N	I,L;N	S,X;N$64,Q;u	E;a2:K	E,$64;c	a5;A	E,0a;M	V,V;U	a4;a3:F(V)(L*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(Q*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	0a,E
A	l3+20(FP),I
A	l6+32(FP),S
a4:K	V,$64;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:N	H,J;N	I,L;N	S,X;N$64,Q;u	E;a7:K	E,$64;c	aa;A	E,4a;M	V,V;U	a9;a8:F(V)(Q*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(L*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	4a,E
A	l3+20(FP),I
A	l6+32(FP),S
a9:K	V,$64;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28433(SB),$16-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;M	E,E;M	Y,Y;U	a7;a0:M	E,E;M	Y,Y;U	a2;a1:N	H,J;N	I,L;N	S,X;N$64,Q;u	E;a2:K	E,$32;c	a5;A	E,0a;M	V,V;U	a4;a3:F(V)(L*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(Q*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	0a,E
A	l3+20(FP),I
A	l6+32(FP),S
a4:K	V,$64;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:N	H,J;N	I,L;N	S,X;N$64,Q;u	E;a7:K	E,$32;c	aa;A	E,4a;M	V,V;U	a9;a8:F(V)(Q*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(L*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	4a,E
A	l3+20(FP),I
A	l6+32(FP),S
a9:K	V,$64;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28450(SB),$16-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;M	E,E;M	Y,Y;U	a7;a0:M	E,E;M	Y,Y;U	a2;a1:N	H,J;N	I,L;N	S,X;N$64,Q;u	E;a2:K	E,$16;c	a5;A	E,0a;M	V,V;U	a4;a3:F(V)(L*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(Q*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	0a,E
A	l3+20(FP),I
A	l6+32(FP),S
a4:K	V,$64;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:N	H,J;N	I,L;N	S,X;N$64,Q;u	E;a7:K	E,$16;c	aa;A	E,4a;M	V,V;U	a9;a8:F(V)(Q*1),Z;A	Z,Z;R(Z)(G*1),Z;F(V)(X*1),d;A	d,d;R(d)(G*1),d;F(V)(L*1),E;A	E,E;R(E)(G*1),E;F(V)(J*1),S;A	S,S;R(S)(G*1),S;F-64(d),I;AQ	I;AM	Z,I;AM	d,E;F(E)(I*1),Z;s$10,Z;N$32768,Z;AK$16,Z;n	S,Z;A	Z,d;AK$31,Z;M	Z,d;n	Z,d;N	d,Y;u	V;A	4a,E
A	l3+20(FP),I
A	l6+32(FP),S
a9:K	V,$64;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28451(SB),$24-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;N	J,J;N	L,L;N	Q,Q;M	E,E;M	Y,Y;U	a7;a0:N	J,J;N	Q,Q;N	L,L;M	E,E;M	Y,Y;U	a2;a1:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;N$256,Q;u	E;a2:K	E,$128;c	a5;A	X,4a;A	E,0a;A	X,V;M	Z,Z;U	a4;a3:A	X,d;R(d)(G*1),d;F(Z)(Q*1),E;A	E,E;k(E)(G*1),E;F(Z)(L*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	0a,E
A	l6+32(FP),S
A	4a,V;a4:K	Z,$256;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;N$256,Q;u	E;a7:K	E,$128;c	aa;A	X,12a;A	E,8a;A	X,V;M	Z,Z;U	a9;a8:A	X,d;R(d)(G*1),d;F(Z)(L*1),E;A	E,E;k(E)(G*1),E;F(Z)(Q*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	8a,E
A	l6+32(FP),S
A	12a,V;a9:K	Z,$256;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28453(SB),$24-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;N	J,J;N	L,L;N	Q,Q;M	E,E;M	Y,Y;U	a7;a0:N	J,J;N	Q,Q;N	L,L;M	E,E;M	Y,Y;U	a2;a1:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;N$256,Q;u	E;a2:K	E,$64;c	a5;A	X,4a;A	E,0a;A	X,V;M	Z,Z;U	a4;a3:A	X,d;R(d)(G*1),d;F(Z)(Q*1),E;A	E,E;k(E)(G*1),E;F(Z)(L*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	0a,E
A	l6+32(FP),S
A	4a,V;a4:K	Z,$256;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;N$256,Q;u	E;a7:K	E,$64;c	aa;A	X,12a;A	E,8a;A	X,V;M	Z,Z;U	a9;a8:A	X,d;R(d)(G*1),d;F(Z)(L*1),E;A	E,E;k(E)(G*1),E;F(Z)(Q*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	8a,E
A	l6+32(FP),S
A	12a,V;a9:K	Z,$256;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28454(SB),$24-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;N	J,J;N	L,L;N	Q,Q;M	E,E;M	Y,Y;U	a7;a0:N	J,J;N	Q,Q;N	L,L;M	E,E;M	Y,Y;U	a2;a1:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;n$-128,Q;u	E;a2:K	E,$128;c	a5;A	X,4a;A	E,0a;A	X,V;M	Z,Z;U	a4;a3:A	X,d;R(d)(G*1),d;F(Z)(Q*1),E;A	E,E;k(E)(G*1),E;F(Z)(L*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	0a,E
A	l6+32(FP),S
A	4a,V;a4:K	Z,$128;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;n$-128,Q;u	E;a7:K	E,$128;c	aa;A	X,12a;A	E,8a;A	X,V;M	Z,Z;U	a9;a8:A	X,d;R(d)(G*1),d;F(Z)(L*1),E;A	E,E;k(E)(G*1),E;F(Z)(Q*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	8a,E
A	l6+32(FP),S
A	12a,V;a9:K	Z,$128;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28455(SB),$24-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;N	J,J;N	L,L;N	Q,Q;M	E,E;M	Y,Y;U	a7;a0:N	J,J;N	Q,Q;N	L,L;M	E,E;M	Y,Y;U	a2;a1:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;n$-128,Q;u	E;a2:K	E,$64;c	a5;A	X,4a;A	E,0a;A	X,V;M	Z,Z;U	a4;a3:A	X,d;R(d)(G*1),d;F(Z)(Q*1),E;A	E,E;k(E)(G*1),E;F(Z)(L*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	0a,E
A	l6+32(FP),S
A	4a,V;a4:K	Z,$128;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;n$-128,Q;u	E;a7:K	E,$64;c	aa;A	X,12a;A	E,8a;A	X,V;M	Z,Z;U	a9;a8:A	X,d;R(d)(G*1),d;F(Z)(L*1),E;A	E,E;k(E)(G*1),E;F(Z)(Q*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	8a,E
A	l6+32(FP),S
A	12a,V;a9:K	Z,$128;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28456(SB),$24-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;N	J,J;N	L,L;N	Q,Q;M	E,E;M	Y,Y;U	a7;a0:N	J,J;N	Q,Q;N	L,L;M	E,E;M	Y,Y;U	a2;a1:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;n$-128,Q;u	E;a2:K	E,$32;c	a5;A	X,4a;A	E,0a;A	X,V;M	Z,Z;U	a4;a3:A	X,d;R(d)(G*1),d;F(Z)(Q*1),E;A	E,E;k(E)(G*1),E;F(Z)(L*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	0a,E
A	l6+32(FP),S
A	4a,V;a4:K	Z,$128;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;n$-128,Q;u	E;a7:K	E,$32;c	aa;A	X,12a;A	E,8a;A	X,V;M	Z,Z;U	a9;a8:A	X,d;R(d)(G*1),d;F(Z)(L*1),E;A	E,E;k(E)(G*1),E;F(Z)(Q*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	8a,E
A	l6+32(FP),S
A	12a,V;a9:K	Z,$128;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28473(SB),$24-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
C l7+36(FP),Y
B	32(E),G;O	Y,Y;W	a0;N	J,J;N	L,L;N	Q,Q;M	E,E;M	Y,Y;U	a7;a0:N	J,J;N	Q,Q;N	L,L;M	E,E;M	Y,Y;U	a2;a1:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;n$-128,Q;u	E;a2:K	E,$16;c	a5;A	X,4a;A	E,0a;A	X,V;M	Z,Z;U	a4;a3:A	X,d;R(d)(G*1),d;F(Z)(Q*1),E;A	E,E;k(E)(G*1),E;F(Z)(L*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	0a,E
A	l6+32(FP),S
A	4a,V;a4:K	Z,$128;W	a3;U	a1;a5:A	Y,E
A E,r0+40(FP)
T
a6:F(J)(H*2),J;F(L)(I*2),L;F(S)(V*1),X;n$-128,Q;u	E;a7:K	E,$16;c	aa;A	X,12a;A	E,8a;A	X,V;M	Z,Z;U	a9;a8:A	X,d;R(d)(G*1),d;F(Z)(L*1),E;A	E,E;k(E)(G*1),E;F(Z)(Q*1),S;A	S,S;k(S)(G*1),S;F(Z)(J*1),V;A	V,V;k(V)(G*1),V;AM	d,E;N$-64,d;AQ	d;AM	S,d;F(d)(E*1),d;F	32(d),d;f$6,d;k	d,d;n	V,d;A	d,E;AK$31,d;M	d,E;n	d,E;N	E,Y;u	X;N$2,Z;A	8a,E
A	l6+32(FP),S
A	12a,V;a9:K	Z,$128;W	a8;U	a6;aa:A	Y,E
A E,r0+40(FP)
T

TEXT ·Fn28567(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;O	L,L;A$0,G;Ah	L,G;U	a1;a0:A	J,I;MOVSS(E)(I*1),X0;A	H,I;AO(E)(I*1),L;MULSS(L),X0;MOVSS	X0,(E)(I*1);N$4,J;N$4,H;AG	G;a1:O	G,G;W	a0
T

TEXT ·Fn28597(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A$-1,E;U	a1;a0:A	H,E;A	I,H;a1:A	H,I;AK$31,H;w	I,H;K	E,H;c	ab;F	1(E),H;O	J,J;W	a2;M	E,E;U	aa;a2:A	L,Q;s$4,L;F(L)(J*1),X;F	8(X),X;O	H,H;At	a5;A	X,X;A(G)(X*1),X;K	X,H;AY	a3;M	L,L;U	a9;a3:F(L)(J*1),L;F	12(L),L;A	L,L;A(G)(L*1),L;F(E)(L*1),X;F	1(X),X;A	J,S;A(G)(S*1),S;N	E,L;K	S,X;Ac	a4;M	S,S;a4:n	S,L;u	L;U	a8;a5:F	48(J),X;R(G)(X*1),X;A	H,S;AQ	H;K	X,H;AH	a6;A	S,H;M	L,L;U	a9;a6:F(L)(J*1),H;F	12(H),H;A	H,H;A(G)(H*1),H;F(E)(H*1),L;F	1(L),L;N	E,H;O	L,L;At	a7;A	S,H;U	a8;a7:A	J,X;N(G)(X*1),H;F	1(H),L;A	S,H;a8:F	40(J),X;Aq$176,L,L;N(G)(X*1),L;a9:A	L,E;A	Q,L;aa:O	E,E;c	ab;F	172(E),Q;A(Q)(G*1),Q;K	Q,$1;W	a0;A	H,E
A E,r0+24(FP)
T
ab:A$-1,E
A E,r0+24(FP)
T

TEXT ·Fn28599(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	4(H),I;M	Q,Q;U	a1;a0:u	Q;N$8,I;a1:K	Q,$8;c	a2;A	I,X;A(X)(G*1),X;K	X,$-1;W	a0;U	a3;a2:A$-1,Q;a3:K	Q,$-1;W	a8
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	J,H;A(H)(G*1),H;A	H,40a;B E,(g);A J,8a;P ·gcasmFwdFn27568(SB);C 16a,E
B	m+0(FP),H
B	32(H),H;O	E,E;W	a4;M	G,G;U	a7;a4:B	·_consts+1984(SB),G
A	l0+8(FP),J
N	J,G;A(G)(H*1),G;O	G,G;c	a5;M	G,G;U	a7;a5:B	·_consts+1992(SB),G;N	J,G;R(H)(G*1),G;K	G,$1;W	a6;A$1,G;U	a7;a6:B	·_consts+2000(SB),G;N	J,G;A(G)(H*1),G;K	G,$1;BK	DL;R	DL,G;a7:A	G,48a
A	l2+16(FP),J
A	40a,I;F(I)(J*4),L;B	·_consts+2008(SB),Q;N	Q,L;A(L)(H*1),L;A	L,52a
A	l1+12(FP),Q
M	E,E;A$-1,X;A$-1,S;A$2147483647,Y;A$2147483647,V;U	aa;a8:A	Q,E
A E,r0+24(FP)
T
a9:u	E;aa:K	E,$8;c	ae;F(Q)(E*8),Z;F	4(Z),Z;A	Z,Z;A(Z)(H*1),Z;F(Q)(E*8),d;K	Z,$-1;c	a9;N$-3,L;K	Z,L;Ac	ab;A	52a,L;U	a9;ab:A	d,L;A	G,d;M$1,G;A(L)(H*1),L;O	G,G;c	ac;M	G,G;M	G,G;A	G,44a;M	G,G;U	ai;ac:K	L,$1;W	ad;K	V,Z;Ah	Z,V;Ah	E,S;A	d,G;A	52a,L;U	a9;ad:K	Y,Z;Ah	Z,Y;Ah	E,X;A	d,G;A	52a,L;U	a9;ae:O	X,X;AF	af;O	S,S;AF	ag;K	X,$-1;A$-1,H;r	H,S;U	ag;af:A	X,S;ag:A	S,Q;U	a8;ah:N$4,G
A	l2+16(FP),J
A	l1+12(FP),Q
A	d,44a;A	48a,d;ai:K	G,$32;c	ak;s$5,J;N	I,J;F(J)(G*1),J;F	14024(J),J;A	J,J;A(J)(H*1),J;K	J,Z;A$1,d;A	44a,Q;r	Q,d;K	J,$-1;c	aj;K	J,Z;W	ah
A	l2+16(FP),J
A	l1+12(FP),Q
A	d,G;A	48a,d;U	al;aj:
A	l2+16(FP),J
A	l1+12(FP),Q
A	d,G;A	48a,d;U	al;ak:A	44a,G;al:O	G,G;c	ac;A	d,G;A	52a,L;U	a9

TEXT ·Fn28600(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	4(J),G;M	E,E;U	a1;a0:u	E;N$8,G;a1:K	E,$8;c	a2;A	G,J;A(H)(J*1),J;K	J,$-1;W	a0;U	a3;a2:A$-1,E;a3:
A E,r0+16(FP)
T

TEXT ·Fn28609(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;B	·_consts+2016(SB),I;N(H)(G*1),I;A	I,G;A(H)(G*1),G;O	G,G;W	a0;M	H,H;U	a4;a0:B	·_consts+2024(SB),G;N	J,G;A(G)(H*1),G;K	G,$1;W	a1;M	H,H;U	a4;a1:B	·_consts+2032(SB),G;N	J,G;R(G)(H*1),G;K	G,$1;W	a2;M	H,H;U	a4;a2:B	·_consts+2040(SB),G;N	J,G;A(G)(H*1),G;O	G,G;W	a3;M	H,H;U	a4;a3:B	·_consts+2048(SB),G;N	J,G;R(G)(H*1),H;M$1,H;a4:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn2861(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;A	J,G;A(E)(G*1),J;O	L,L;c	a0;A	H,I;U	a2;a0:A	J,(E)(G*1)
T
a1:A	Q,J;a2:A	H,Q;R(E)(Q*1),Q;Aq$16777619,J,J;M	J,Q;u	H;F(L)(I*1),J;K	H,J;AJ	a1;A	Q,J;U	a0

TEXT ·Fn28612(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;M	E,E;U	a1;a0:N$4,E;A	L,H;a1:K	E,$32;c	a3;F(E)(J*1),I;A	I,I;A(G)(I*1),I;K	H,I;At	a2;A	H,L;AQ	H;K	I,H;AF	a0;a2:M	E,E
A E,r0+16(FP)
T
a3:A$1,E
A E,r0+16(FP)
T

TEXT ·Fn2863(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;A	J,G;A(E)(G*1),J;O	L,L;c	a0;A	H,I;U	a1;a0:A	J,(E)(G*1)
T
a1:A	H,Q;R(E)(Q*1),Q;M	Q,J;Aq$16777619,J,J;u	H;F(L)(I*1),Q;K	H,Q;AJ	a1;U	a0

TEXT ·Fn2865(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;A	J,G;B(E)(G*1),J;O	L,L;c	a0;A	H,I;U	a2;a0:B	J,(E)(G*1)
T
a1:B	Q,J;a2:A	H,Q;R(E)(Q*1),Q;B$1099511628211,X;AZ	X,J;XORQ	J,Q;u	H;F(L)(I*1),J;K	H,J;AJ	a1;B	Q,J;U	a0

TEXT ·Fn2867(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;A	J,G;B(E)(G*1),J;O	L,L;c	a0;A	H,I;U	a1;a0:B	J,(E)(G*1)
T
a1:A	H,Q;R(E)(Q*1),Q;XORQ	Q,J;B$1099511628211,Q;AZ	Q,J;u	H;F(L)(I*1),X;K	H,X;AJ	a1;U	a0

TEXT ·Fn2873(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
C l2+24(FP),L
t	AL,(E);l	H,$2;c	a0;A$-1,E;U	a1;a0:
B	E,m+0(FP)
B	32(E),G;F	4(J),I;A(G)(I*1),G;A	G,60a;A	L,H;A$9407563,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn3001(SB);C 24a,E;O	E,E;W	a1
B	m+0(FP),H
B	32(H),H;A	60a,G;N$72,G;R(H)(G*1),H;K	H,$32;A$0,E;A$-2000,H;Au	H,E;a1:
A E,r0+32(FP)
T

TEXT ·Fn29053(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;B	G,40a;A(G)(H*1),I;O	I,I;c	a0;F-4(I),G;A	G,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;B	40a,G
A	l0+8(FP),J
a0:F	4(J),I;A(I)(H*1),I;O	I,I;c	a1;F-4(I),G;A	G,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;B	40a,G
A	l0+8(FP),J
a1:F	8(J),I;A	I,36a;A(I)(H*1),L;O	L,L;c	a2;F-4(L),G;A	G,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;B	40a,G
A	l0+8(FP),J
A	36a,I;a2:F	12(J),L;A(L)(H*1),L;O	L,L;c	a3;F-4(L),G;A	G,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;B	40a,G
A	l0+8(FP),J
A	36a,I;a3:F	16(J),L;A(L)(H*1),Q;O	Q,Q;c	a4;A	L,32a;F-4(Q),G;A	G,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),H;B	40a,G;A	36a,I;A	32a,L;a4:A$0,(H)(L*1);B$0,(H)(I*1);B$0,(H)(G*1)
T

TEXT ·Fn29083(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+2056(SB),G;N	J,G;A(G)(H*1),G;O	G,G;W	a0;M	H,H;U	a3;a0:B	·_consts+2064(SB),I;N	J,I;A(I)(H*1),I;O	I,I;W	a1;M	H,H;U	a3;a1:B	·_consts+2072(SB),L;N	J,L;A(L)(H*1),L;K	L,G;c	a2;A$1,H;U	a3;a2:B	·_consts+2080(SB),G;N	J,G;A(G)(H*1),H;K	H,I;AS	CL;R	CL,H;a3:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn2909(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
C l2+24(FP),L
t	AL,(E);l	H,$2;c	a0;A$-1,E;U	a1;a0:
B	E,m+0(FP)
B	32(E),G;F	4(J),I;A(G)(I*1),G;A	G,60a;A	L,H;A$9479713,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn3001(SB);C 24a,E;O	E,E;W	a1
B	m+0(FP),H
B	32(H),H;A	60a,G;N$80,G;R(H)(G*1),H;K	H,$16;A$0,E;A$-2000,H;Au	H,E;a1:
A E,r0+32(FP)
T

TEXT ·Fn29127(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;M	H,H;M	G,G;U	a1;a0:B	32(E),I;A	28a,H;u	H;A	24a,G;N$28,G
A	l0+8(FP),J
a1:B	·_consts+2088(SB),L;N	J,L;A(I)(L*1),L;K	L,H;Ac	a2;B	·_consts+2096(SB),L;N	J,L;B	·_consts+2104(SB),Q;q	I,Q;C(Q),Q;B	64(E),X;A(I)(L*1),I;l	X,Q;AC	a4;B	56(E),L;y$4,Q;B(L)(Q*1),X;B	8(L)(Q*1),L;B	Ty3(SB),Q;l	X,Q;W	a3;A	H,28a;A	G,24a;B(L),H;F(G)(I*1),J;B	L,G;P	H
B	m+0(FP),E
K	40(E),$0;c	a0
T
a2:
T
a3:B	X,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);AA	E,E

TEXT ·Fn29140(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;O	L,L;A$0,G;Ah	L,G;M	I,I;U	a1;a0:A	J,L;A	I,(E)(L*1);F	1(I),L;N$4,J;AG	G;K	H,L;A$0,I;r	L,I;a1:O	G,G;W	a0
T

TEXT ·Fn29156(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;F	12(J),G;A(G)(E*1),I;u	I;A	I,(E)(G*1);K	L,I;W	a1;F	8(J),I;A(I)(E*1),L;u	L;A	L,(E)(I*1);K	H,L;c	a0;A$0,(E)(G*1);U	a1;a0:F	4(J),H;A$1,(E)(H*1)
T
a1:
T

TEXT ·Fn29182(SB),$24-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	·_consts+2112(SB),I;N	J,I;A(I)(G*1),I;AQ	I;K	H,I;AF	a0;M	H,H;U	a6;a0:B	·_consts+2120(SB),I;N	J,I;A(G)(I*1),I;K	I,H;AY	a1;M	H,H;U	a6;a1:B	·_consts+2128(SB),I;N	J,I;B	·_consts+2136(SB),L;N	J,L;A(L)(G*1),L;B	·_consts+2144(SB),Q;N	Q,J;A(J)(G*1),J;A(I)(G*1),G;F(H)(L*1),E;O	J,J;W	a2;A	G,12a;A	J,8a;A	E,4a;P Hp277(SB);A	4a,E;A	12a,G;A	8a,J;a2:K	J,$-1;W	a3;A	G,H;M	G,G;U	a5;a3:O	J,J;c	a7;A	G,H;K	J,$-1;W	a4;AQ	E;M	G,G;U	a5;a4:CDQ;IDIVL	J;a5:Aq$240,G,G;N	G,H;a6:A	H,E
A E,r0+16(FP)
T
a7:P	Tdiv(SB);AA	E,E

TEXT ·Fn29186(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,I;A(I)(G*1),I;A	H,L;A(L)(G*1),L;K	L,I;AF	a0;A$-1,H;U	a3;a0:Ac	a1;A$1,H;U	a3;a1:N$8,J;v(G)(J*1),X0;N$8,H;v(G)(H*1),X1;AW	X0,X1;AC	a2;A$-1,H;U	a3;a2:AW	X1,X0;BA	CL;R	CL,H;a3:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn29231(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;M	G,G;U	a1;a0:F(G)(J*1),I;A	I,I;q	E,I;C(I),I;BD$11586,I,I;q$2048,I;AR$12,I;F(G)(H*1),L;A	L,L;A	I,(E)(L*1);N$4,G;a1:K	G,$64;W	a0
T

TEXT ·Fn29264(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	L,I;A(I)(G*1),I;A	J,Q;q	G,Q;AP(Q),Q;F(I)(Q*4),I;A	I,I;A(I)(G*1),E;O	Q,Q;c	a0;A$8,I;U	a1;a0:M	I,I;a1:N$2,J;q	G,J;AP(J),J;N	I,H;F	4(L),I;A(I)(G*1),I;F(I)(J*4),I;A	I,I;O	J,J;AS	BL;R	BL,J;F(H)(J*4),H;A	H,H;N(G)(H*1),E;N(G)(I*1),E
A E,r0+24(FP)
T

TEXT ·Fn29271(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	2(H),I;q	G,I;AP(I),I;A	J,L;A(G)(L*1),L;K	L,I;Ac	a0;M	H,H;U	a3;a0:F	4(J),L;A(L)(G*1),L;K	L,I;AF	a1;M	H,H;U	a3;a1:A	H,H;q	G,H;AP(H),H;F	8(J),I;A(I)(G*1),I;K	I,H;Ac	a2;M	H,H;U	a3;a2:N$12,J;A(J)(G*1),G;K	G,H;SETGE	CL;R	CL,H;a3:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn29287(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	J,J;W	a0;M	E,E;U	a2;a0:B	32(E),G;F(J)(L*4),I;A	I,I;k(I)(G*1),Q;A	H,X;k(X)(G*1),S;K	S,Q;W	a1;F(J)(L*4),J;F	2(J),J;A	J,J;k(J)(G*1),J;N$2,H;k(H)(G*1),H;K	H,J;W	a1;A$1,E;U	a2;a1:A(G)(X*1),H;A	H,(G)(I*1);M	E,E;a2:
A E,r0+24(FP)
T

TEXT ·Fn29321(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	80(E),Q;F-48(Q),X;A	X,80(E);F	48(J),S;F-32(Q),Y;A	Y,56a;R(G)(S*1),S;O	L,L;AY	a0;O	S,S;A$0,X;r	S,X;A	Y,H;U	al;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
B	G,72a;A	Q,64a;A	S,68a;A	X,J;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	64a,G;F-80(G),I;A	I,60a;F-56(G),Q;B	72a,X;B$0,(X)(Q*1);F-64(G),Q;B$0,(X)(Q*1);F-72(G),Q;B$0,(X)(Q*1);A	I,Q;B$0,(X)(Q*1);A	68a,Q;O	Q,Q;A$0,S;r	Q,S;A	S,52a
A	l2+16(FP),L
A	l0+8(FP),Y
A	l1+12(FP),V
M	E,E;M	H,H;U	a2;a1:u	E;A	Z,I;A	J,S;A	d,Y;a2:K	L,E;BK	BL;R	BL,J;K	H,Q;BF	R13B;R	R13B,Z;O	J,Z;c	a5;A	S,J;A	I,Z;A	Y,d;U	a4;a3:AG	S;N$4,I;N$2,Y;A	52a,J;A	60a,Z;a4:O	S,S;c	a1;A	Y,J;k(J)(X*1),J;F(V)(E*2),Z;A	Z,Z;k(Z)(X*1),Z;K	Z,J;W	a3;A	I,J;A$1,(X)(J*1);F(E)(G*1),J;F-48(J),J;A	J,J;AB$1,(X)(J*1);u	H;A	52a,J;A	60a,Z;U	a1;a5:M	E,E;U	a7;a6:N$2,Y;N$4,I;AG	S;a7:O	S,S;c	a8;A	I,J;A(X)(J*1),J;O	J,J;W	a6;A	Y,J;k(X)(J*1),J;F(G)(E*4),Q;F-32(Q),Q;A	Q,Q;A	J,(X)(Q*1);u	E;U	a6;a8:O	E,E;Ac	aa;K	E,$1;c	a9
B	m+0(FP),J
A	80(J),I;F-1(E),Q;A	Q,E;M	H,H;M	S,S;U	ad;a9:
A	l3+20(FP),E
U	ab;aa:M	E,E;ab:
B	m+0(FP),H
A	G,80(H);N	L,E;s$9,E
A E,r0+24(FP)
T
ac:F(S)(G*1),Y;F-32(Y),Y;F(S)(G*1),V;F-28(V),V;A	V,V;A(X)(V*1),V;A	Y,Y;n(X)(Y*1),V;F(S)(I*1),Y;F-32(Y),Y;A	Y,Y;A	V,(X)(Y*1);N$4,S;AG	Q;K	H,V;Ad	V,H;ad:O	Q,Q;W	ac;K	H,$2;At	ae;F-1(H),Q;A	Q,Q;AO(Q)(Q*1),Q;AO	1(Q),Q;BSRQ	Q,Q;q$-32,Q;Az	Q;N$-32,Q;AQ	Q;U	af;ae:M	Q,Q;af:
A	l3+20(FP),S
F-3(S),Y;A	56a,V;A	V,V;C	S,H;A$1,Z;s	H,Z;n(X)(V*1),Z;N$-32,I;N$2,S;F-1(Z),V;K	Q,Y;Ah	Q,Y;U	ah;ag:N	Y,S;AG	E;N$4,I;K	H,Y;Ah	Y,H;A	H,Y;ah:O	E,E;c	aj;A	I,H;n(X)(H*1),V;K	V,$2;At	ai;F-1(V),H;A	H,H;AO(H)(H*1),H;AO	1(H),H;BSRQ	H,H;q$-32,H;Az	H;N$-32,H;AQ	H;U	ag;ai:M	H,H;U	ag;aj:A	S,E;U	ab;ak:A	J,V;k(G)(V*1),V;A	Y,Z;A	V,(G)(Z*1);N$2,J;N$4,Y;AG	X;al:O	X,X;W	ak;B	G,X;A	S,E;A	Q,G;U	a8

TEXT ·Fn29413(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
F-6(J),H;K	H,$3;AY	a1;K	J,$6;c	a0;F-7(J),H;K	H,$1;AC	a4;K	J,$9;W	a3;A$2,E
A E,r0+16(FP)
T
a0:A$3,E
A E,r0+16(FP)
T
a1:K	H,$6;AY	a2;K	H,$5;Ac	a4;K	J,$12;W	a3;A$1,E
A E,r0+16(FP)
T
a2:K	H,$8;Ac	a4;K	J,$15;W	a3;M	E,E;U	a5;a3:K	J,$3;c	a6;a4:A$-1,E;a5:
A E,r0+16(FP)
T
a6:A$4,E
A E,r0+16(FP)
T

TEXT ·Fn29430(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A(G)(H*1),G;B	·_consts+2152(SB),I;N	J,I;R(I)(H*1),I;F(G)(I*4),I;B	·_consts+2160(SB),L;N	L,I;B	·_consts+2024(SB),L;N	J,L;A(L)(H*1),L;A(I)(H*1),I;O	L,L;c	a0;M	G,G;U	a2;a0:B	·_consts+2168(SB),L;N	L,G;A(G)(H*1),G;O	G,G;W	a1;A$1,G;U	a2;a1:B	·_consts+1992(SB),G;N	J,G;R(G)(H*1),G;K	G,$1;AV	DL;R	DL,G;a2:O	G,G;c	ac
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,52a;B	·_consts+2072(SB),G;N	J,G;B	·_consts+2080(SB),L;N	J,L;B	·_consts+2176(SB),Q;N	J,Q;N$243744,J;A(G)(H*1),G;A	G,48a;A(L)(H*1),G;A	G,44a;A	I,(H)(Q*1);B E,(g);A J,8a;P ·gcasmFwdFn29500(SB);C 16a,E
B	m+0(FP),H
B	32(H),H;B	H,56a;O	E,E;W	a3;A	48a,Q;A	44a,X;A	52a,L;U	ab;a3:B	·_consts+2184(SB),G
A	l0+8(FP),I
N	I,G;A(G)(H*1),G;K	G,$1;W	a4;A	52a,G;A	48a,Q;A	44a,X;A	G,L;U	ab;a4:B	·_consts+2192(SB),G;N	I,G;A(G)(H*1),G;B	·_consts+2200(SB),L;N	I,L;A(L)(H*1),L;AM	G,L;A	44a,G;A	48a,Q;A	G,X;AM	Q,G;Af	X0,X0;Am	L,X0;Af	X1,X1;Am	G,X1;DIVSD	X1,X0;A	52a,G;Af	X1,X1;Am	G,X1;Ak	X1,X0;v	·gcf64_41dfffffffc00000(SB),X1;AW	X1,X0;AJ	a5;v	·gcf64_41dfffffffc00000(SB),X0;a5:AW	X0,X0;W	a6;JPC	a7;a6:M	L,L;U	aa;a7:v	·gcf64_c1e0000000000000(SB),X1;AW	X0,X1;AJ	a8;A$-2147483648,L;U	aa;a8:v	·gcf64_41e0000000000000(SB),X1;AW	X1,X0;AJ	a9;A$2147483647,L;U	aa;a9:BB	X0,L;aa:B	·_consts+2176(SB),S;N	I,S;A	L,(H)(S*1);ab:AM	Q,X;C	L,E;y$12,E;C	X,J;B E,(g);B J,8a;P ·gcasmH324(SB);B 16a,E;B	·_consts+2208(SB),H
A	l0+8(FP),G
N	G,H;l	E,$2147483647;A$2147483647,I;CMOVQGE	I,E;B	56a,I;A	E,(I)(H*1);A	G,J;A	52a,I;B	56a,H;ac:B	·_consts+2216(SB),E;N	J,E;A	I,(H)(E*1)
T

TEXT ·Fn29460(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;B	·_consts+2224(SB),G;N	J,G;A(H)(G*1),G;O	G,G;c	a0;N$-4,G;A	G,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),J
a0:B	·_consts+2224(SB),G;N	J,G;A$0,(H)(G*1);B	·_consts+2232(SB),G;N	J,G;A(H)(G*1),G;O	G,G;c	a1;N$-4,G;A	G,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),J
a1:B	·_consts+2232(SB),G;N	J,G;A$0,(H)(G*1);B	·_consts+2240(SB),G;N	J,G;A(H)(G*1),G;O	G,G;c	a2;N$-4,G;A	G,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),H
A	l0+8(FP),J
a2:B	·_consts+2240(SB),E;N	J,E;A$0,(H)(E*1);a3:
T

TEXT ·Fn29471(SB),$80-32
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
B	32(E),G;A	L,X;A(X)(G*1),H;F	8(L),X;A(X)(G*1),X;F	216(X),S;A(S)(G*1),S;F	16(L),Y;A(Y)(G*1),I;B	·_consts+2248(SB),Y;N	Y,X;A(X)(G*1),X;N$76,X;R(G)(X*1),Q;F	1228(S),L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn29472(SB);B 32a,E
B	m+0(FP),G
B	32(G),G
A	l2+16(FP),X
F	56(X),S;B	E,(G)(S*1);N$88,X;q	E,(G)(X*1)
T

TEXT ·Fn29508(SB),$88-36
D
B m+0(FP),E
v l0+8(FP),X0
C l1+16(FP),J
C l2+20(FP),H
C l3+24(FP),L
U	a1;a0:F	1(G),I;AW	X1,X0;BG	I,H;BG	L,G;A	G,L;a1:K	L,H;Ac	a6;A	H,68a;A	L,64a;F(H)(L*1),G;AK$1,G;K	J,$8;c	a4;K	J,$10;c	a3;K	J,$12;c	a2;v	·gcf64_bff0000000000000(SB),X1;U	a0;a2:v	·gcf64_3f90000000000000(SB),X1;U	a5;a3:v	·gcf64_3fb0000000000000(SB),X1;U	a5;a4:v	·gcf64_3fd0000000000000(SB),X1;a5:A	G,60a;v	X1,72a;M	H,H;A	J,L;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn27029(SB);C 24a,E;Af	X0,X0;Am	E,X0;v	72a,X1;Ak	X0,X1
B	m+0(FP),E
A	68a,H;A	60a,G
A	l1+16(FP),J
A	64a,L
v	l0+8(FP),X0
U	a0;a6:A	H,E
A E,r0+32(FP)
T

TEXT ·Fn2951(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),J;A	J,32a;N$-64,J;A	J,36a;A	J,80(E);B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn2950(SB)
B	m+0(FP),G
B	32(G),I;A	32a,L;F-40(L),Q;B(Q)(I*1),Q
A	l0+8(FP),X
F	24(X),S;B	Q,(I)(S*1);F-48(L),Q;B(Q)(I*1),Q;F	16(X),S;B	Q,(I)(S*1);F-56(L),Q;B(Q)(I*1),Q;F	8(X),S;B	Q,(I)(S*1);A	36a,Q;A	Q,Q;B(Q)(I*1),Q;A	X,X;B	Q,(I)(X*1);A	L,80(G)
T

TEXT ·Fn29512(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
B	32(E),G;B	·_consts+2256(SB),I;N	J,I;A(G)(I*1),I;O	I,I;c	a0
A	J,l0+8(FP)
B	H,l1+16(FP)
B	G,40a;B	·_consts+2264(SB),H;N	J,H;q	G,H;C(H),E;A	I,H;AZ	H,E;A$100,J;B E,(g);B J,8a;P ·gcasmH324(SB);B 16a,E
B	l1+16(FP),H
l	E,H;CMOVQGT	H,E;B	40a,G
A	l0+8(FP),J
B	E,H;a0:B	·_consts+2272(SB),I;N	I,J;q	J,G;C(G),E;l	H,E;CMOVQLT	H,E
A E,r0+24(FP)
T

TEXT ·Fn29518(SB),$72-52
D
B m+0(FP),E
v l0+8(FP),X0
v l1+16(FP),X1
v l2+24(FP),X2
v l3+32(FP),X3
C l4+40(FP),J
Ak	X0,X1;BE	X1,X2;Ak	X0,X2;BE	X2,X3;Ak	X0,X3;AW	X3,X0;AN	a0;Ay	X0,X3;a0:v	·gcf64_4000000000000000(SB),X0;AW	X3,X0;AH	a1
B	E,m+0(FP)
A	J,l4+40(FP)
v	X3,56a;M	H,H;A$255,G;U	a4;a1:M	E,E;a2:
A E,r0+48(FP)
T
a3:A	G,48a;A	H,52a;N	H,G;AK$1,G;A	G,44a;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn29485(SB);v 16a,X0;A	44a,G;F	1(G),I;v	56a,X3;AW	X0,X3;A	52a,H;BG	I,H;A	48a,I;BG	I,G
B	m+0(FP),E
A	l4+40(FP),J
a4:K	H,G;At	a3;A	H,E;U	a2

TEXT ·Fn2952(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),J;A	J,32a;N$-64,J;A	J,36a;A	J,80(E);B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn2950(SB)
B	m+0(FP),G
B	32(G),I;A	32a,L;F-40(L),Q;A(I)(Q*1),Q
A	l0+8(FP),X
F	24(X),S;A	Q,(I)(S*1);F-48(L),Q;B(Q)(I*1),Q;F	16(X),S;B	Q,(I)(S*1);F-56(L),Q;B(Q)(I*1),Q;F	8(X),S;B	Q,(I)(S*1);A	36a,Q;A	Q,Q;B(Q)(I*1),Q;A	X,X;B	Q,(I)(X*1);A	L,80(G)
T

TEXT ·Fn29521(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;M	I,I;U	a1;a0:A	J,X;A	Q,(G)(X*1);N$4,J;u	I;a1:K	I,$256;c	ab;A	J,56a;K	H,$8;c	a4;K	H,$10;c	a3;K	H,$12;c	a2;v	·gcf64_bff0000000000000(SB),X1;U	a6;a2:v	·gcf64_3f90000000000000(SB),X0;U	a5;a3:v	·gcf64_3fb0000000000000(SB),X0;U	a5;a4:v	·gcf64_3fd0000000000000(SB),X0;a5:A	I,60a;v	X0,64a;A	I,J;A	H,L;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn27029(SB);C 24a,E;Af	X0,X0;Am	E,X0;v	64a,X1;Ak	X0,X1
B	m+0(FP),E
B	32(E),G
A	l1+12(FP),H
A	56a,J;A	60a,I;a6:v	·gcf64_3fa566cf41f212d7(SB),X0;Ak	X0,X1;v	·gcf64_4003491d14e3bcd3(SB),X2;BE	X2,X1;AW	X1,X1;W	a7;JPC	a8;a7:M	Q,Q;U	a0;a8:v	·gcf64_c1e0000000000000(SB),X3;AW	X1,X3;AJ	a9;A$-2147483648,Q;U	a0;a9:v	·gcf64_41e0000000000000(SB),X4;AW	X4,X1;AJ	aa;A$2147483647,Q;U	a0;aa:BB	X1,Q;U	a0;ab:
T

TEXT ·Fn29532(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	J,Q;R(G)(Q*1),Q;O$253,Q;W	a0;A$1,G;U	a2;a0:O	L,L;c	a1;K	I,$2;BF	DL;R	DL,G;U	a2;a1:N$16,J;A(G)(J*1),J;j$7,J;K	J,$1;AV	BL;R	BL,G;a2:O	L,L;A$1,J;r	G,J;O	H,H;r	J,G;K	H,$1;A$1,H;Ag	H,G;A	G,E
A E,r0+24(FP)
T

TEXT ·Fn29536(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;F	76(H),Q;B	·_consts+2280(SB),X;N	J,X;R(X)(G*1),X;A(Q)(G*1),Q;O	X,X;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,l3+20(FP)
B	G,56a;A	Q,52a;F	72(H),I;A(I)(G*1),H;A	L,J;A	X,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),E
B	56a,G
A	l0+8(FP),J
A	l3+20(FP),I
A	52a,Q;a0:B	·_consts+2288(SB),X;N	J,X;R(X)(G*1),L;O	L,L;c	a1;A	I,J;A	Q,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);a1:
T

TEXT ·Fn29579(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	H,H;c	a2;B	32(E),G;F	16(H),I;K	J,$7;Ac	a0;A	I,I;q	G,I;N$17,H;q	G,H;AI(H),H;AI(I),I;O	H,H;Ac	a3;K	I,$5;BF	DIB;R	DIB,L;K	H,$5;SETCC	R8B;R	R8B,Q;O	L,Q;W	a4;M	E,E;U	a6;a0:R	BL,J;A	I,I;R(G)(I*1),I;K	I,J;c	a1;N$17,H;R(G)(H*1),H;K	H,J;AV	CL;R	CL,E
A E,r0+16(FP)
T
a1:A$1,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T
a3:AI	SIB,H;K	J,H;AV	CL;R	CL,E
A E,r0+16(FP)
T
a4:F(I)(H*4),I;F-13(I),I;U	a3;a5:u	E;a6:K	E,$9;c	a4;B	·_consts+2296(SB),L;N	E,L;R(L)(G*1),L;R	SIB,Q;K	L,Q;W	a5;B	·_consts+2304(SB),L;N	E,L;R(L)(G*1),L;R	CL,Q;K	L,Q;W	a5;F	20(E),I;U	a3

TEXT ·Fn29591(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(J),I;B(I)(G*1),I;F	8(H),L;B(L)(G*1),L;l	L,I;W	a1;A	J,J;A(J)(G*1),J;A	H,H;A(H)(G*1),H;K	H,J;W	a0;M	H,H;U	a2;a0:A$-1,E;A$1,H;Ad	H,E
A E,r0+16(FP)
T
a1:A$-1,H;A$1,G;Ad	G,H;a2:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn29602(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	4056(J),G;N$4060,J;A(J)(H*1),J;A(G)(H*1),G;O	J,J;c	a0;N$155,J;k(J)(H*1),J;f$6,J;j$1,J;U	a1;a0:M	J,J;a1:O	G,G;c	a2;N$155,G;k(G)(H*1),H;f$6,H;j$1,H;U	a3;a2:M	H,H;a3:F(H)(J*1),E
A E,r0+16(FP)
T

TEXT ·Fn29635(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;M	E,E;U	a1;a0:u	E;N$12,G;a1:K	E,$3;c	a2;A	G,J;A(H)(J*1),I;O	I,I;W	a0;A$1,(H)(J*1)
A E,r0+16(FP)
T
a2:A$-1,E
A E,r0+16(FP)
T

TEXT ·Fn2966(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	G,48a;N$24,J;M	H,H;A$80,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB)
A	l0+8(FP),G
F	16(G),I;B$-1110518062304271993,Q;B	48a,X;B	Q,(X)(I*1);F	8(G),I;B$-81985529216486896,Q;B	Q,(X)(I*1);A	G,I;B$81985529216486895,Q;B	Q,(X)(I*1);N$100,G;AB$1,(X)(G*1)
T

TEXT ·Fn2972(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
C l2+24(FP),L
t	AL,(E);l	H,$2;c	a0;A$-1,E;U	a1;a0:
B	E,m+0(FP)
B	32(E),G;F	4(J),I;A(G)(I*1),G;A	G,60a;A	L,H;A$8805131,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn3001(SB);C 24a,E;O	E,E;W	a1
B	m+0(FP),H
B	32(H),H;A	60a,G;N$96,G;A(H)(G*1),H;K	H,$64;A$0,E;A$-2000,H;Au	H,E;a1:
A E,r0+32(FP)
T

TEXT ·Fn2981(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	40(H),J;B(G)(J*1),J;F	40(L),I;B	J,(G)(I*1);F	32(H),J;B(G)(J*1),J;F	32(L),I;B	J,(G)(I*1);F	24(H),J;B(G)(J*1),J;F	24(L),I;B	J,(G)(I*1);F	16(H),J;B(G)(J*1),J;F	16(L),I;B	J,(G)(I*1);F	8(H),J;B(J)(G*1),J;F	8(L),I;B	J,(G)(I*1);A	H,H;B(G)(H*1),H;A	L,J;B	H,(G)(J*1);M	E,E
A E,r0+24(FP)
T

TEXT ·Fn2982(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
C l2+24(FP),L
t	AL,(E);l	H,$2;c	a0;A$-1,E;U	a1;a0:
B	E,m+0(FP)
B	32(E),G;F	4(J),I;A(G)(I*1),G;A	G,60a;A	L,H;A$8794541,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn3001(SB);C 24a,E;O	E,E;W	a1
B	m+0(FP),H
B	32(H),H;A	60a,G;N$40,G;A(H)(G*1),H;K	H,$16;A$0,E;A$-2000,H;Au	H,E;a1:
A E,r0+32(FP)
T

TEXT ·Fn29839(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	2404(J),G;A	G,40a;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	40a,G;B$0,(H)(G*1)
A	l0+8(FP),G
N$2388,G;A(G)(H*1),J;O	J,J;c	a1;A	G,40a;F	20(J),I;A(I)(H*1),L;O	L,L;c	a0;A	J,36a;A	I,44a;A	L,32a;A	L,J;B E,(g);A J,8a;P ·gcasmFwdFn29818(SB)
B	m+0(FP),E
A	32a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	36a,J;A	44a,I;a0:A$0,(H)(I*1);B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),H;A	40a,G;a1:A$0,(H)(G*1)
T

TEXT ·Fn29868(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	H,H;Ac	a0;B	32(E),G;u	H;U	a3;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:u	J;a3:A	J,I;R(G)(I*1),I;K	I,$255;W	a4;AG	H;K	H,$2;AF	a2;M	E,E;U	a1;a4:A$1,E;U	a1

TEXT ·Fn29869(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	H,H;Ac	a0;B	32(E),G;u	H;U	a3;a0:M	E,E;a1:
A E,r0+16(FP)
T
a2:N$4,J;a3:A	J,I;R(G)(I*1),I;K	I,$255;W	a4;AG	H;K	H,$2;AF	a2;M	E,E;U	a1;a4:A$1,E;U	a1

TEXT ·Fn2987(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
C l2+24(FP),L
t	AL,(E);l	H,$2;c	a0;A$-1,E;U	a1;a0:
B	E,m+0(FP)
B	32(E),G;F	4(J),I;A(G)(I*1),G;A	G,60a;A	L,H;A$8685600,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn3001(SB);C 24a,E;O	E,E;W	a1
B	m+0(FP),H
B	32(H),H;A	60a,G;N$72,G;A(H)(G*1),H;K	H,$32;A$0,E;A$-2000,H;Au	H,E;a1:
A E,r0+32(FP)
T

TEXT ·Fn29887(SB),$104-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),E;B	·_consts+2312(SB),G;B	·_consts+2320(SB),X;B	·_consts+2328(SB),S;B	·_consts+2336(SB),Y;A(G)(E*1),G;A	G,44a;A(X)(E*1),X;A	X,24a;A(S)(E*1),S;A	S,12a;A(Y)(E*1),Y;A	Y,28a;F	4(J),V;A$17,Z;U	a1;a0:N	H,V
A	l0+8(FP),J
A	l2+16(FP),L
A	24a,X;A	12a,S;A	G,Z;A	44a,G;a1:F-2(V),d;A	d,d;B	d,88a;R(d)(E*1),d;A	d,60a;F	1(V),X;A	X,X;B	X,80a;R(X)(E*1),X;n	X,d;A	d,48a;F(d)(Y*1),J;A	J,J;R(J)(E*1),J;F-1(V),S;A	S,S;B	S,72a;R(S)(E*1),S;A	S,56a;A	V,G;B	G,64a;R(G)(E*1),G;n	G,S;N	Y,S;A	S,S;R(S)(E*1),S;F(L)(L*1),d;w$1,d;A	d,52a;F(J)(S*4),J;K	J,d;Ac	a2;A	24a,J;A	12a,L;U	aa;a2:F-4(V),J;A	J,J;R(J)(E*1),J;F-3(V),S;A	S,S;R(S)(E*1),S;n	S,J;N	Y,J;A	J,J;R(J)(E*1),J;K	I,J;AF	a3;A	24a,J;A	12a,L;U	aa;a3:A	60a,J;n	J,S;N	Y,S;A	S,S;R(S)(E*1),S;K	I,S;AH	a4;A	24a,J;A	12a,L;U	aa;a4:A	56a,S;n	S,J;N	Y,J;A	J,J;R(J)(E*1),J;K	I,J;AH	a5;A	24a,J;A	12a,L;U	aa;a5:F	3(V),d;A	d,d;R(d)(E*1),d;F	2(V),L;A	L,L;R(L)(E*1),L;n	L,d;N	Y,d;A	d,d;R(d)(E*1),d;K	I,d;AH	a6;A	24a,J;A	12a,L;U	aa;a6:n	X,L;N	Y,L;A	L,L;R(L)(E*1),L;K	I,L;AH	a7;A	24a,J;A	12a,L;U	aa;a7:A	X,L;n	G,X;N	Y,X;A	X,X;R(X)(E*1),X;K	I,X;AH	a8;A	24a,J;A	12a,L;U	aa;a8:A	G,d;n	S,G;K	Q,J;SETGE	BL;R	BL,J;K	Q,X;SETCC	R9B;R	R9B,X;O	J,X;W	a9;F(G)(G*2),G;A	48a,J;A	44a,L;N	L,J;A	J,J;q	E,J;AI(J),J;F(G)(J*1),X;F	4(X),X;AK$3,X;A	12a,L;N	L,X;A	X,X;q	E,X;AI(X),X;F(G)(J*1),G;F	3(G),G;AK$3,G;N	L,G;A	G,G;q	E,G;AI(G),G;A	24a,J;N	J,S;N	S,G;A	G,G;R(E)(G*1),G;B	72a,S;AB	DL,(E)(S*1);n	X,d;F(d)(J*1),G;A	G,G;R(E)(G*1),G;B	64a,X;AB	DL,(E)(X*1);U	aa;a9:F(G)(G*2),J;F	3(J),J;AK$3,J;A	12a,X;N	X,J;A	J,J;q	E,J;AI(J),J;F(G)(G*2),G;F	4(G),G;AK$3,G;N	X,G;A	G,G;q	E,G;AI(G),G;F	1(G),X;AK$1,X;A	24a,Q;F(Q)(X*1),I;A	60a,Y;N	Y,I;A	I,I;R(E)(I*1),I;B	88a,Y;AB	SIB,(E)(Y*1);F(S)(Q*1),I;N	I,J;A	J,J;R(E)(J*1),J;B	72a,I;AB	BL,(E)(I*1);n	G,d;F(d)(Q*1),G;A	G,G;R(E)(G*1),G;B	64a,J;AB	DL,(E)(J*1);n	X,L;F(L)(Q*1),G;A	G,G;R(E)(G*1),G;B	80a,J;AB	DL,(E)(J*1);A	Q,J
A	l3+20(FP),I
A	12a,L
A	l4+24(FP),Q
A	28a,Y;aa:F-1(Z),G;K	G,$1;AN	a0
A	H,l1+12(FP)
B	·_consts+2312(SB),G;B	·_consts+2320(SB),J;B	·_consts+2328(SB),L;B	·_consts+2336(SB),X;A(G)(E*1),G;A	G,40a;A(J)(E*1),J;A	J,20a;A(L)(E*1),L;A	L,8a;A(X)(E*1),X
A	l0+8(FP),S
F	8(S),Y;A	52a,V;A$17,Z;U	ac;ab:A	d,L
A	l1+12(FP),d
N	d,Y
A	l0+8(FP),S
A	52a,V;A	H,Z;A	d,H;ac:F-2(Y),d;A	d,d;B	d,88a;R(d)(E*1),d;A	d,60a;F	1(Y),J;A	J,J;B	J,80a;R(J)(E*1),J;n	J,d;F(d)(X*1),L;A	L,L;R(L)(E*1),L;F-1(Y),S;A	S,S;B	S,72a;R(S)(E*1),S;A	S,56a;A	Y,G;B	G,64a;R(G)(E*1),G;n	G,S;N	X,S;A	S,S;R(S)(E*1),S;F(L)(S*4),L;K	L,V;Ac	ad;A	40a,G;A	20a,J;A	8a,d;U	al;ad:F-4(Y),L;A	L,L;R(L)(E*1),L;F-3(Y),S;A	S,S;R(S)(E*1),S;n	S,L;N	X,L;A	L,L;R(L)(E*1),L;K	I,L;AF	ae;A	40a,G;A	20a,J;A	8a,d;U	al;ae:A	60a,L;n	L,S;N	X,S;A	S,S;R(S)(E*1),S;K	I,S;AH	af;A	40a,G;A	20a,J;A	8a,d;U	al;af:A	56a,S;n	S,L;N	X,L;A	L,L;R(L)(E*1),L;K	I,L;AH	ag;A	40a,G;A	20a,J;A	8a,d;U	al;ag:F	3(Y),V;A	V,V;R(V)(E*1),V;F	2(Y),H;A	H,H;R(H)(E*1),H;n	H,V;N	X,V;A	V,V;R(V)(E*1),V;K	I,V;AH	ah;A	40a,G;A	20a,J;A	8a,d;U	al;ah:n	J,H;N	X,H;A	H,H;R(H)(E*1),H;K	I,H;AH	ai;A	40a,G;A	20a,J;A	8a,d;U	al;ai:A	J,H;n	G,J;N	X,J;A	J,J;R(J)(E*1),J;K	I,J;AH	aj;A	40a,G;A	20a,J;A	8a,d;U	al;aj:A	G,V;n	S,G;K	Q,L;SETGE	DIB;R	DIB,L;K	Q,J;SETCC	BL;R	BL,J;O	L,J;W	ak;F(G)(G*2),H;A	40a,G;F(G)(d*1),J;A	J,J;q	E,J;AI(J),J;F(H)(J*1),L;F	4(L),L;AK$3,L;A	8a,d;N	d,L;A	L,L;q	E,L;AI(L),L;F(H)(J*1),H;F	3(H),H;AK$3,H;N	d,H;A	H,H;q	E,H;AI(H),H;A	20a,J;N	J,S;N	S,H;A	H,H;R(E)(H*1),H;B	72a,S;AB	CL,(E)(S*1);n	L,V;F(V)(J*1),H;A	H,H;R(E)(H*1),H;B	64a,L;AB	CL,(E)(L*1);U	al;ak:F(G)(G*2),J;F	3(J),J;AK$3,J;A	8a,L;N	L,J;A	J,J;q	E,J;AI(J),J;F(G)(G*2),G;F	4(G),G;AK$3,G;N	L,G;A	G,G;q	E,G;AI(G),G;F	1(G),d;AK$1,d;A	20a,L;F(L)(d*1),Q;A	60a,I;N	Q,I;A	I,I;R(E)(I*1),I;B	88a,Q;AB	SIB,(E)(Q*1);F(L)(S*1),I;N	I,J;A	J,J;R(E)(J*1),J;B	72a,I;AB	BL,(E)(I*1);n	G,V;F(V)(L*1),G;A	G,G;R(E)(G*1),G;B	64a,J;AB	DL,(E)(J*1);n	d,H;N	L,H;A	H,H;R(E)(H*1),H;B	80a,G;AB	CL,(E)(G*1);A	40a,G;A	L,J
A	l3+20(FP),I
A	l4+24(FP),Q
A	8a,d;al:F-1(Z),H;K	H,$1;AN	ab;B	·_consts+2312(SB),H;B	·_consts+2320(SB),G;B	·_consts+2328(SB),J;B	·_consts+2336(SB),L;A(H)(E*1),H;A	H,36a;A(G)(E*1),G;A	G,16a;A(J)(E*1),J;A	J,4a;A(L)(E*1),L
A	l0+8(FP),X
N$12,X
A	l1+12(FP),S
A	52a,Y;A$17,V;U	an;am:A	32a,Z;N	S,Z;A	X,G;A	d,J;A	52a,Y;A	Z,X;A	H,V;A	36a,H;an:A	X,32a;F-2(X),Z;A	Z,Z;B	Z,88a;R(Z)(E*1),d;A	d,60a;F	1(X),Z;A	Z,Z;B	Z,80a;R(Z)(E*1),Z;n	Z,d;F(d)(L*1),G;A	G,G;R(G)(E*1),G;F-1(X),J;A	J,J;B	J,72a;R(J)(E*1),J;A	J,56a;A	X,H;B	H,64a;R(H)(E*1),H;n	H,J;N	L,J;A	J,J;R(J)(E*1),J;F(G)(J*4),G;K	G,Y;Ac	ao;A	36a,G;A	16a,X;A	4a,d;U	aw;ao:F-4(X),G;A	G,G;R(G)(E*1),G;F-3(X),J;A	J,J;R(J)(E*1),J;n	J,G;N	L,G;A	G,G;R(G)(E*1),G;K	I,G;AF	ap;A	36a,G;A	16a,X;A	4a,d;U	aw;ap:A	60a,G;n	G,J;N	L,J;A	J,J;R(J)(E*1),J;K	I,J;AH	aq;A	36a,G;A	16a,X;A	4a,d;U	aw;aq:A	56a,J;n	J,G;N	L,G;A	G,G;R(G)(E*1),G;K	I,G;AH	ar;A	36a,G;A	16a,X;A	4a,d;U	aw;ar:F	3(X),Y;A	Y,Y;R(Y)(E*1),Y;N$2,X;A	X,X;R(X)(E*1),X;n	X,Y;N	L,Y;A	Y,Y;R(Y)(E*1),Y;K	I,Y;AH	as;A	36a,G;A	16a,X;A	4a,d;U	aw;as:n	Z,X;N	L,X;A	X,X;R(X)(E*1),X;K	I,X;AH	at;A	36a,G;A	16a,X;A	4a,d;U	aw;at:A	Z,X;n	H,Z;F(Z)(L*1),Y;A	Y,Y;R(Y)(E*1),Y;K	I,Y;AH	au;A	36a,G;A	16a,X;A	4a,d;U	aw;au:A	H,Z;n	J,H;K	Q,G;SETGE	DL;R	DL,G;K	Q,Y;SETCC	R11B;R	R11B,Y;O	G,Y;W	av;F(H)(H*2),H;A	36a,G;F(G)(d*1),X;A	X,X;q	E,X;AI(X),X;F(H)(X*1),Y;F	4(Y),Y;AK$3,Y;A	4a,d;N	d,Y;A	Y,Y;q	E,Y;AI(Y),Y;F(H)(X*1),H;F	3(H),H;AK$3,H;N	d,H;A	H,H;q	E,H;AI(H),H;A	16a,X;N	X,J;N	J,H;A	H,H;R(E)(H*1),H;B	72a,J;AB	CL,(E)(J*1);n	Y,Z;F(Z)(X*1),H;A	H,H;R(E)(H*1),H;B	64a,J;AB	CL,(E)(J*1);U	aw;av:F(H)(H*2),G;F	3(G),G;AK$3,G;A	4a,Y;N	Y,G;A	G,G;q	E,G;AI(G),G;F(H)(H*2),H;F	4(H),H;AK$3,H;N	Y,H;A	H,H;q	E,H;AI(H),H;F	1(H),d;AK$1,d;A	16a,Y;F(Y)(d*1),Q;A	60a,I;N	Q,I;A	I,I;R(E)(I*1),I;B	88a,Q;AB	SIB,(E)(Q*1);N	Y,J;N	J,G;A	G,G;R(E)(G*1),G;B	72a,J;AB	DL,(E)(J*1);n	H,Z;F(Z)(Y*1),H;A	H,H;R(E)(H*1),H;B	64a,G;AB	CL,(E)(G*1);n	d,X;F(X)(Y*1),H;A	H,H;R(E)(H*1),H;B	80a,G;AB	CL,(E)(G*1);A	36a,G
A	l3+20(FP),I
A	l4+24(FP),Q
A	Y,X;A	4a,d;aw:F-1(V),H;K	H,$1;AN	am
T

TEXT ·Fn29928(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(H),I;A(I)(G*1),I;A	J,J;A(J)(G*1),J;A	J,L;M	I,J;f$1,J;j$2139062143,J;j	I,L;N	L,J;A	H,H;A(H)(G*1),H;A	H,G;M	J,H;f$1,H;j$2139062143,H;j	G,J;F(J)(H*1),E
A E,r0+16(FP)
T

TEXT ·Fn30082(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;Ac	a0;B	32(E),G;M	E,E;U	a3;a0:M	E,E;a1:
A E,r0+24(FP)
T
a2:N$4,J;N$4,H;A	I,E;a3:A	J,I;A(G)(I*1),I;A	H,Q;A(G)(Q*1),Q;K	Q,I;W	a1;F	1(E),I;K	L,I;W	a2;A	L,E;U	a1

TEXT ·Fn30104(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	4(J),H;A(E)(H*1),G;A(G)(E*1),G;O	G,G;W	a0;M	L,L;M	I,I;U	a1;a0:F	4(G),I;A(I)(E*1),I;F	8(G),L;A(E)(L*1),L;F(I)(L*8),L;a1:F	8(J),Q;A	L,(E)(Q*1);A	J,J;A	I,(E)(J*1);A	G,(E)(H*1)
T

TEXT ·Fn30136(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;K	J,$-56;c	a0
A	J,l0+8(FP)
F	56(J),G;A	G,40a;F	72(J),G;A	G,52a;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),G
F	80(G),I;B$0,(H)(I*1);A	52a,I;B$0,(H)(I*1);F	64(G),I;B$0,(H)(I*1);A	40a,I;A	I,I;B$0,(H)(I*1);A	G,J;a0:F	52(J),G;A(G)(H*1),I;O	I,I;Ac	a1;A	G,52a;F	88(J),I;M	J,J;U	a3;a1:
T
a2:N$32,I;A	L,J;a3:O	I,I;c	a4;A	J,36a;A	I,44a;F	16(I),G;A	G,48a;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	44a,G;F	24(G),I;B$0,(H)(I*1);A	48a,I;B$0,(H)(I*1);F	8(G),I;B$0,(H)(I*1);A	G,I;B$0,(H)(I*1);A	36a,J;A	G,I;A	52a,G;a4:F	1(J),L;A(H)(G*1),Q;K	Q,L;AY	a2;U	a1

TEXT ·Fn30188(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	64(J),G;A(G)(H*1),I;F	56(J),L;A(L)(H*1),Q;K	Q,I;AY	a0;M	I,I;U	a4;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,44a;A	L,40a;M	I,I;U	a2;a1:
A	l0+8(FP),J
A	X,I;a2:F	24(J),Q;A(Q)(H*1),H;O	H,H;AY	a4;A	I,36a;B E,(g);A J,8a;P ·gcasmFwdFn29970(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H;A	44a,G;A(H)(G*1),I;A	40a,L;A(H)(L*1),Q;A	36a,X;u	X;K	Q,I;AY	a1;A	X,I;U	a4;a3:M	E,E
A E,r0+16(FP)
T
a4:A	I,E
A E,r0+16(FP)
T

TEXT ·Fn30193(SB),$48-28
D
B m+0(FP),E
B l0+8(FP),J
C l1+16(FP),H
Al	J,J;c	a1;A	H,G;B	J,I;AZ	G,I;B	E,L;A$2147418112,E;B	G,Q;M	G,G;DIVQ	J;A$4294967295,G;l	G,I;AH	a0;M	E,E;U	a3;a0:l	E,Q;AH	a2;M	E,E;U	a3;a1:B	E,L;a2:AM	H,J;B	L,E;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;a3:
A E,r0+24(FP)
T

TEXT ·Fn30194(SB),$72-28
D
B m+0(FP),E
B l0+8(FP),J
C l1+16(FP),H
t	AL,(E);Al	J,J;c	a1;A	H,G;B	J,I;AZ	G,J;B	E,L;A$2147418112,E;B	G,Q;M	G,G;DIVQ	I;A$4294967295,G;l	G,J;AH	a0;M	E,E;U	a5;a0:l	E,Q;AH	a2;M	E,E;U	a5;a1:B	J,I;B	E,L;a2:O	I,I;W	a3;M	G,G;U	a4;a3:B	I,G;w	H,I;A	G,G;A	H,H;AZ	H,G;K	I,$65536;AJ	a4;B	G,H;AR$32,H;O	H,H;A$-1,H;r	H,G;a4:B	L,56a;A	G,52a;B	L,E;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;O	E,E;c	a5;B	56a,G;B	32(G),I;F-4(E),Q;A	Q,Q;R(I)(Q*1),I;O$3,I;c	a5;A	52a,L;O	L,L;c	a5;A	E,48a;A	E,J;M	H,H;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	48a,E;a5:
A E,r0+24(FP)
T

TEXT ·Fn30354(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);F	4(J),Q;A(I)(Q*1),Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a3;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty2(SB),I;l	X,I;W	a2
B	E,m+0(FP)
B(G),I;M	H,H;A$280,L;P	I
B	m+0(FP),I
K	40(I),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:B	32(I),H;F	276(E),G;A$0,(H)(G*1);N$32,80(I)
A E,r0+16(FP)
T
a2:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn3055(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
B	32(E),G;F	16(H),Q;A(G)(Q*1),Q;K	Q,$63;AN	a2;O$20,X;c	a0
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
A$8437640,J;A$8192,H;A$9043985,L;M	I,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),G
A	l1+12(FP),H
A	l3+20(FP),I
A	l2+16(FP),L
a0:F(I)(L*1),J;A	J,J;F	20(H),I;O	H,H;A$0,H;r	I,H;A	H,(G)(J*1);M	E,E;U	a3;a1:M	E,E
A E,r0+32(FP)
T
a2:A$-1,E;a3:
A E,r0+32(FP)
T

TEXT ·Fn3056(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
B	32(E),G;F	16(H),Q;A(G)(Q*1),Q;K	Q,$63;AN	a2;O$20,X;c	a0
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
A$8437640,J;A$8192,H;A$9043942,L;M	I,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),G
A	l1+12(FP),H
A	l3+20(FP),I
A	l2+16(FP),L
a0:F(I)(L*1),J;A	J,J;F	20(H),I;O	H,H;A$0,H;r	I,H;A	H,(G)(J*1);M	E,E;U	a3;a1:M	E,E
A E,r0+32(FP)
T
a2:A$-1,E;a3:
A E,r0+32(FP)
T

TEXT ·Fn3057(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
B	32(E),G;F	16(H),Q;A(G)(Q*1),Q;K	Q,$63;AN	a2;O$20,X;c	a0
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
A$8437640,J;A$8192,H;A$9044027,L;M	I,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),G
A	l1+12(FP),H
A	l3+20(FP),I
A	l2+16(FP),L
a0:F(I)(L*1),J;A	J,J;F	20(H),I;O	H,H;A$0,H;r	I,H;A	H,(G)(J*1);M	E,E;U	a3;a1:M	E,E
A E,r0+32(FP)
T
a2:A$-1,E;a3:
A E,r0+32(FP)
T

TEXT ·Fn30738(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A(H)(G*1),G;A	G,J;R(J)(H*1),J;O	J,J;c	a0;u	G;M	E,E;U	a2;a0:M	E,E
A E,r0+16(FP)
T
a1:u	G;A	I,J;a2:A	E,I;s$5,E;n	I,E;A	G,I;R(I)(H*1),I;AI	BL,J;N	J,E;O	I,I;W	a1
A E,r0+16(FP)
T

TEXT ·Fn30823(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	36(J),G;N$32,J;A(H)(J*1),I;F	1(I),L;A(H)(G*1),G;K	G,L;AC	a0;A	I,G;k(H)(G*1),G;A	G,L;s$8,G;f$8,L;w	L,G;N$2,I;U	a1;a0:M	G,G;a1:A	I,(H)(J*1);k	G,E
A E,r0+16(FP)
T

TEXT ·Fn30825(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	36(J),G;N$32,J;A(J)(H*1),I;F	3(I),L;A(H)(G*1),G;K	G,L;AC	a0;A	I,G;A(G)(H*1),G;A	G,L;AE$16,G;M	L,G;j$-16711936,G;f$8,G;AE$24,L;M	L,G;N$4,I;U	a1;a0:M	G,G;a1:A	I,(H)(J*1);A	G,E
A E,r0+16(FP)
T

TEXT ·Fn30843(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a1;O	H,H;c	a1;B	32(E),I;A	J,L;A(L)(I*1),Q;O	Q,Q;c	a0
B	E,m+0(FP)
A	H,l1+12(FP)
B	L,32a;U	a3;a0:B$0,(I)(L*1);a1:
T
a2:
A	l1+12(FP),H
B	32a,L;A	28a,Q;a3:F	4(Q),X;A(X)(I*1),X;F	8(H),S;q	S,I;C(I),I;B	64(E),S;l	S,I;AC	a6;B	56(E),S;y$4,I;B(S)(I*1),Y;B	8(S)(I*1),G;B	Ty8(SB),J;l	Y,J;W	a5;A	X,28a;B(G),I;A	H,J;A	Q,H;P	I
B	m+0(FP),E
K	40(E),$0;W	a4;B	32(E),I;A	28a,L;O	L,L;W	a2;B	32a,L;U	a0;a4:
T
a5:B	Y,E;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AA	E,E

TEXT ·Fn30851(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	72(H),I;A(G)(I*1),I;K	I,$1651078259;W	a1;F	100(H),I;B(G)(I*1),I;F	20(J),Q;B	I,(G)(Q*1);A	J,I;A(G)(I*1),I;F	28(J),L;K	J,$-28;c	a0;F	44(J),Q;B$0,(G)(Q*1);F	36(J),Q;B$0,(G)(Q*1);A	L,Q;B$0,(G)(Q*1);a0:
B	E,m+0(FP)
N$76,H;A	I,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn30849(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;M	E,E
A E,r0+16(FP)
T
a1:A$18,E;a2:
A E,r0+16(FP)
T

TEXT ·Fn30854(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;F	20(J),G;A(G)(E*1),G;A	H,I;A	G,L;s$6,G;A	G,(E)(I*1);F	24(J),G;A(G)(E*1),G;F	12(H),I;A	G,Q;s$6,G;A	G,(E)(I*1);F	32(J),G;A(G)(E*1),G;F	8(H),I;N	L,G;s$6,G;A	G,(E)(I*1);F	28(J),G;A(G)(E*1),G;N$4,H;n	G,Q;s$6,Q;A	Q,(E)(H*1)
T

TEXT ·Fn30908(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);A$1,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn30909(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;W	a2
A	l1+12(FP),H
O	H,H;c	a0;B	32(G),G
A	l2+16(FP),L
U	a4;a0:M	E,E;U	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:
A E,r0+24(FP)
T
a3:AG	H;N$4,L;a4:A	L,J;A(G)(J*1),J;O	J,J;W	a5;K	H,$1;W	a3;M	E,E;U	a2;a5:A$-2,E;U	a2

TEXT ·Fn30938(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	936(J),I;A(I)(G*1),H;O	H,H;c	a0
B	E,m+0(FP)
A	I,44a;A	H,40a;F	44(H),I;AB$0,(G)(I*1);F	40(H),I;A$0,(G)(I*1);F	100(J),I;F	104(J),L;A(L)(G*1),J;N$48,H;A(I)(G*1),G;A	G,36a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30820(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	36a,J;A	40a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),E;A	44a,H;A$0,(E)(H*1);a0:
T
a1:
T

TEXT ·Fn3094(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a4;B	32(E),I;A	80(E),L;F-16(L),Q;A	Q,80(E);F-4(L),Q;A$0,(I)(Q*1);F-4(L),Q;A	Q,Q;A(I)(Q*1),X;O	X,X;AY	a0;F	4(J),X;A(X)(I*1),X;K	X,$657779934;c	a1;A$3,(I)(Q*1);a0:M	J,J;a1:O	J,J;c	a3;A	J,Q;A(I)(Q*1),Q;N$4,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a6;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),I;l	X,I;W	a5
B	E,m+0(FP)
A	L,28a;B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a2;B	H,E;A	28a,L;U	a3;a2:
T
a3:A	L,80(E);a4:
T
a5:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AA	E,E

TEXT ·Fn31063(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	600(J),L;A(I)(L*1),L;O	L,L;W	a1;A$11,H;U	a2;a1:N$4,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn31065(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	600(J),L;A(I)(L*1),L;O	L,L;W	a1;M	H,H;U	a2;a1:N$12,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;O	E,E;AS	CL;R	CL,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn31081(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	J,Q;R(Q)(G*1),Q;O	Q,Q;c	a2;F	8(J),Q;A(Q)(G*1),Q;K	Q,H;W	a1;F	12(J),H;A(H)(G*1),H;K	H,L;W	a0;O	L,L;c	a4;F	16(J),H;s$2,L;A(G)(H*1),H;O	L,L;W	a7;M	E,E;U	a5;a0:A$1,E;U	a3;a1:A$1,E;U	a3;a2:A$1,E;a3:
A E,r0+24(FP)
T
a4:M	E,E;U	a3;a5:O	E,E;c	a4;A$1,E;U	a3;a6:AG	L;u	I;u	H;a7:A	I,J;R(J)(G*1),J;A	H,Q;R(Q)(G*1),Q;K	Q,J;W	a8;K	L,$1;W	a6;M	E,E;U	a5;a8:n	Q,J;A	J,E;U	a5

TEXT ·Fn31141(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	80(E),H;A	H,44a;F-16(H),I;A	I,80(E);A	J,I;A(I)(G*1),I;N$504,I;A(I)(G*1),J;N$-4,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30771(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a0;B	32(G),H;A	44a,J;F-4(J),I;A(I)(H*1),I
A	l0+8(FP),L
N$44,L;A	I,(H)(L*1);O	I,I;c	a1;A	I,L;A(L)(H*1),L;O	L,L;c	a1;F	96(L),Q;A(H)(Q*1),Q;O	Q,Q;c	a1;N$88,L;A	I,(H)(L*1);U	a1;a0:A	44a,J;a1:A	J,80(G)
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn31170(SB),$24-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	J,I;A(G)(I*1),I;F	88(I),L;A(L)(G*1),L;F	32(I),Q;s$4,H;N(G)(Q*1),H;F	8(H),Q;A(Q)(G*1),Q;F	32(Q),X;f$6,X;F	12(L),S;Aa	X,(G)(S*1);F	12(H),X;A(G)(X*1),X;F	32(X),S;f$6,S;F	14(L),Y;Aa	S,(G)(Y*1);F	8(I),S;R(G)(S*1),S;AT$0,S;AH	a2;F	68(I),H;k(G)(H*1),E;Al	E,E;W	a0;f$31,X;O	Q,Q;A$2147483647,H;A$-2147483647,Q;Ad	Q,H;A$2147483647,E;U	a1;a0:B	E,S;AR$1,S;C	Q,Y;B	Y,V;Az	Y;C	X,Z;B	Z,d;Az	Z;A	X,H;f$31,H;O	Q,Q;CMOVQLT	Y,V;y$16,V;Aj	S,V;B	E,Y;B	V,E;B	G,V;M	G,G;DIVQ	Y;B	E,G;AQ	E;O	Q,Q;Ad	E,G;O	X,X;CMOVQLT	Z,d;y$16,d;Aj	S,d;B	d,E;A	G,Q;M	G,G;DIVQ	Y;B	V,G;A	H,X;A	Q,H;a1:
A	J,l0+8(FP)
A	I,4a;F	16(L),Q;A	H,(G)(Q*1);A	E,Q;AQ	E;F	20(L),S;F	72(I),Y;q	G,Y;F	28(L),V;F	70(I),Z;q	G,Z;F	24(L),d;F	74(I),J;q	G,J;B	J,8a;F	32(L),J;N$76,I;q	G,I;N$36,L;C	H,H;O	X,X;r	E,Q;A	Q,(G)(S*1);AP(Y),X;C	Q,Q;AZ	Q,X;B	X,S;Ar$63,X;AO(S)(X*1),X;AO	32768(X),X;AR$16,X;j$-64,X;A	X,(G)(V*1);AP(Z),X;AZ	Q,X;B	X,S;Ar$63,X;AO(S)(X*1),X;AO	32768(X),X;AR$16,X;N$63,X;j$-64,X;A	X,(G)(d*1);B	8a,X;AP(X),X;AZ	X,Q;B	Q,X;Ar$63,Q;AO(X)(Q*1),Q;AO	32768(Q),Q;AR$16,Q;N$32,Q;j$-64,Q;A	Q,(G)(J*1);AP(I),J;AZ	J,H;B	H,J;Ar$63,H;AO(J)(H*1),H;AO	32768(H),H;AR$16,H;N$32,H;j$-64,H;A	H,(G)(L*1)
A	l0+8(FP),J
A	4a,I;U	a3;a2:F	28(L),S;A$0,(G)(S*1);F	24(L),S;A	X,(G)(S*1);F	16(L),X;B$281474976776192,S;B	S,(G)(X*1);A	H,H;q	G,H;AP(H),H;F	32(L),X;s$6,H;A	H,(G)(X*1);F	36(L),H;A	Q,(G)(H*1);a3:F	204(I),H;A(H)(G*1),H;F	24(J),L;s$6,H;A	H,(G)(L*1);F	236(I),H;q	G,H;AP(H),H;F	36(J),L;s$6,H;A	H,(G)(L*1);F	208(I),H;A(H)(G*1),H;N$28,J;s$6,H;AQ	H;A	H,(G)(J*1);M	E,E
A E,r0+16(FP)
T

TEXT ·Fn31186(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;W	a0;M	J,J;U	a5;a0:O	H,H;W	a1;M	J,J;U	a5;a1:B	32(E),G;F	68(J),I;A(G)(I*1),I;O	I,I;W	a2;M	J,J;U	a5;a2:A	H,I;R(G)(I*1),I;O	I,I;W	a3;M	J,J;U	a5;a3:
B	E,m+0(FP)
A	J,l0+8(FP)
F	88(J),I;A(I)(G*1),G;A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30744(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a6;O	E,E;W	a4;M	J,J;U	a5;a4:B	32(G),H
A	l0+8(FP),G
N$76,G;A	E,J;A(J)(H*1),J;s$4,J;N(H)(G*1),J;a5:A	J,E
A E,r0+16(FP)
T
a6:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn31262(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	24(J),L;A(L)(I*1),L;F	12(J),Q;A	L,(I)(Q*1);N$8,L;A(L)(I*1),I;O	I,I;c	a1;B	64(E),L;C	I,I;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),I;l	Q,I;W	a3
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;c	a2
T
a1:B	E,H;a2:N$32,80(H)
T
a3:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn31271(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	24(J),L;A(L)(I*1),L;N$48,L;A(L)(I*1),I;O	I,I;W	a1;A$150,H;U	a2;a1:B	64(E),L;C	I,I;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn31338(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	J,J;W	a0;M	G,G;U	a1;a0:B	32(E),G;F	196(J),I;A(I)(G*1),G;a1:
B	E,m+0(FP)
A	L,l2+16(FP)
A	G,52a;A	G,J;A	L,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30819(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a6;B	32(G),I;O	E,E;W	a3
A	l2+16(FP),L
O	L,L;c	a2;A	52a,Q;N$32,Q;A(Q)(I*1),H;B	G,E
A	l1+12(FP),J
B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),G
a2:B	G,E;A	52a,J;B E,(g);A J,8a;P ·gcasmFwdFn30821(SB)
B	m+0(FP),H
K	40(H),$0;W	a6
T
a3:
A	l0+8(FP),J
O	J,J;W	a4;M	L,L;U	a5;a4:F	184(J),L;A(L)(I*1),L;a5:A	L,L;A$84,(I)(L*1);B	G,E;M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25806(SB)
B	m+0(FP),G
K	40(G),$0;W	a6;P Hp18(SB);U	a7;a6:
T
a7:U	a7

TEXT ·Fn31352(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	12(J),L;A(L)(I*1),L;N$48,L;A(L)(I*1),I;O	I,I;W	a1;A$150,H;U	a2;a1:B	64(E),L;C	I,I;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn31357(SB),$152-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	24(H),I;A(I)(G*1),I;F	28(J),L;A	I,(G)(L*1);F	16(H),I;B(I)(G*1),I;F	20(J),L;B	I,(G)(L*1);F	8(H),I;B(I)(G*1),I;F	12(J),L;B	I,(G)(L*1);A	H,I;B(I)(G*1),I;F	4(J),L;B	I,(G)(L*1);F	12(H),I;A	I,I;F	4(H),L;A	L,L;A(L)(G*1),L;F	492(J),Q;A(Q)(G*1),X;A(I)(G*1),I;K	X,L;W	a0;F	496(J),X;A(X)(G*1),X;K	X,I;c	a6;a0:F	48(J),X;F	496(J),S;A	I,(G)(S*1);A	L,(G)(Q*1);F	52(J),Q;A	I,(G)(Q*1);A	X,Q;A	L,(G)(Q*1);F	264(J),Q;A(Q)(G*1),X;O	X,X;c	a6
A	J,l0+8(FP)
A	H,l1+12(FP)
A	I,56a;A	L,52a;A	Q,76a;C	L,S;B	S,88a;A	J,Y;M	V,V;U	a2;a1:N$28,J
A	l1+12(FP),H
A	76a,Q
A	l0+8(FP),Y
A	L,V;A	52a,L;a2:A	V,72a;F	292(J),Z;A	Z,Z;B	Z,136a;j$-2,(G)(Z*1);F	276(J),d;F	268(J),Q;A	Q,Q;A(G)(Q*1),Q;A	d,d;F	272(J),Z;A	Z,Z;F	288(J),Y;F	280(J),H;A	H,H;A	Y,Y;F	284(J),E;A	E,E;C	Q,L;AZ	S,L;B	L,104a;Ar$63,L;B	104a,V;AO(V)(L*1),L;AO	32768(L),L;AR$16,L;F(L)(I*1),V;A	V,(G)(d*1);A	V,(G)(Z*1);A(G)(H*1),V;n	V,Q;C	V,V;AZ	S,V;B	V,Z;Ar$63,V;AO(Z)(V*1),V;AO	32768(V),V;AR$16,V;N	I,V;C	Q,Q;AZ	S,Q;B	Q,Z;Ar$63,Q;AO(Z)(Q*1),Q;AO	32768(Q),Q;AR$16,Q;N$48,Q;A	V,(G)(Y*1);A	V,(G)(E*1);K	Q,$96;AN	a5;A	J,64a;B	d,128a;B	H,120a;B	Y,112a;F(L)(I*1),J;F	32(J),J;j$-64,J;A	J,(G)(d*1)
B	m+0(FP),E
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30780(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;B	136a,L;w$1,(I)(L*1);B	120a,L;n(I)(L*1),E;A	E,L;AK$31,E;A	E,Q;M	L,E;n	Q,E;A	E,Q;B	88a,X;AZ	X,Q;B	Q,S;Ar$63,Q;AO(S)(Q*1),Q;AO	32768(Q),Q;AR$16,Q;B	128a,S;A(S)(I*1),S;K	Q,$32;At	a3;N$32,Q;j$2147483584,Q;U	a4;a3:M	Q,Q;a4:A	Q,Y;AQ	Q;O	L,L;Ad	Y,Q;F(Q)(S*1),L;B	112a,Q;A	L,(I)(Q*1);A	76a,L;A(L)(I*1),Q;A	64a,J;B	X,S;A	Q,X;B	I,G;A	56a,I;a5:A	72a,L;u	L;K	X,L;AN	a1
B	m+0(FP),E
A	l1+12(FP),H
A	l0+8(FP),J
a6:F	16(H),I;A	I,I;F	8(H),L;A	L,L;A(L)(G*1),H;F	944(J),L;A(G)(L*1),Q;A(I)(G*1),I;K	Q,H;W	a7;F	948(J),Q;A(G)(Q*1),Q;K	Q,I;c	a8;a7:F	500(J),Q;F	948(J),X;A	I,(G)(X*1);A	H,(G)(L*1);F	504(J),L;A	I,(G)(L*1);A	Q,L;A	H,(G)(L*1);F	716(J),L;A(L)(G*1),Q;O	Q,Q;c	a8;A	I,48a;A	H,44a;A	L,76a;F	452(J),X;C	H,S;B	S,80a;M	J,J;U	aa;a8:
T
a9:A	60a,X;N$28,X;A	44a,H;A	L,J;A	76a,L;aa:A	X,60a;F	292(X),Y;A	Y,Y;B	Y,136a;j$-2,(G)(Y*1);F	276(X),V;F	268(X),Z;A	Z,Z;A(G)(Z*1),Z;A	V,V;F	272(X),d;A	d,d;F	288(X),L;F	280(X),Y;A	Y,Y;A	L,L;F	284(X),E;A	E,E;C	Z,H;AZ	S,H;B	H,96a;Ar$63,H;B	96a,X;AO(X)(H*1),X;AO	32768(X),X;AR$16,X;F(X)(I*1),H;A	H,(G)(V*1);A	H,(G)(d*1);A(G)(Y*1),d;n	d,Z;C	d,d;AZ	S,d;B	d,H;Ar$63,d;AO(H)(d*1),d;AO	32768(d),d;AR$16,d;N	I,d;C	Z,Z;AZ	S,Z;B	Z,H;Ar$63,Z;AO(H)(Z*1),Z;AO	32768(Z),Z;AR$16,Z;N$48,Z;A	d,(G)(L*1);A	d,(G)(E*1);K	Z,$96;AN	ad;B	V,128a;B	Y,120a;B	L,112a;A	J,68a;F(X)(I*1),J;F	32(J),J;j$-64,J;A	J,(G)(V*1)
B	m+0(FP),E
A	44a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30780(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;B	136a,L;w$1,(I)(L*1);B	120a,L;n(I)(L*1),E;A	E,L;AK$31,E;A	E,Q;M	L,E;n	Q,E;A	E,Q;B	80a,X;AZ	X,Q;B	Q,S;Ar$63,Q;AO(S)(Q*1),Q;AO	32768(Q),Q;AR$16,Q;B	128a,S;A(S)(I*1),S;K	Q,$32;At	ab;N$32,Q;j$2147483584,Q;U	ac;ab:M	Q,Q;ac:A	Q,Y;AQ	Q;O	L,L;Ad	Y,Q;F(Q)(S*1),L;B	112a,S;A	L,(I)(S*1);A	76a,L;A(L)(I*1),Q;A	68a,J;B	X,S;B	I,G;A	48a,I;ad:F	1(J),L;K	Q,L;AN	a9;U	a8

TEXT ·Fn31369(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	2756(J),I;A	H,(G)(I*1);F	28(H),I;A(I)(G*1),I;F	2748(J),L;A	I,(G)(L*1);F	8(H),I;A(I)(G*1),I;F	4(J),L;A	I,(G)(L*1);F	12(H),I;A(G)(I*1),I;F	12(J),L;A	I,(G)(L*1);F	16(H),I;A(G)(I*1),I;F	8(J),L;A	I,(G)(L*1);N$20,H;A(H)(G*1),H;N$16,J;A	H,(G)(J*1);M	E,E
A E,r0+16(FP)
T

TEXT ·Fn31390(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	48(J),G;B$2333,(H)(G*1);F	40(J),G;B$1181116008067,I;B	I,(H)(G*1);F	32(J),G;B$1181116007400,I;B	I,(H)(G*1);F	24(J),G;B$1717986918900,I;B	I,(H)(G*1);F	20(J),G;AB$1,(H)(G*1);F	12(J),G;B$128849018966,J;B	J,(H)(G*1);M	E,E
A E,r0+16(FP)
T

TEXT ·Fn31409(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
B	32(E),G;F	1960(J),I;A$0,(G)(I*1);F	1444(J),I;A$0,(G)(I*1);F	928(J),I;A$0,(G)(I*1);F	412(J),I;A$0,(G)(I*1);F	208(J),I;A$0,(G)(I*1);F	4(J),I;A$0,(G)(I*1);A	J,I;A(G)(I*1),G;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;a0:
T
a1:
T

TEXT ·Fn31424(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),L;A	L,60a;F-16(L),G;A	G,80(E);N$-4,L;A$4,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn30728(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),H;A	60a,J;F-4(J),I;A(H)(I*1),I;O	I,I;W	a0;A	E,L
A	l0+8(FP),Q
A	Q,(H)(L*1);a0:
A	l1+12(FP),L
A	L,L;A	E,(H)(L*1);A	J,80(G);A	I,E
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn31602(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A(G)(H*1),G;O	G,G;c	a2;N$12,J;A(J)(H*1),J;F(J)(G*4),J;F-4(J),J;A	J,J;A(J)(H*1),H;Aq$28,G,G;O	H,H;c	a0;A	H,H;AO(H)(H*1),H;AO	1(H),H;BSRQ	H,H;q$-32,H;Az	H;n	H,G;F	4(G),H;U	a1;a0:F-28(G),H;a1:A	H,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn31605(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),I;F-16(I),L;A	L,80(E);F-4(I),L;A	H,(G)(L*1);O	J,J;c	a0
B	E,m+0(FP)
A	I,32a;A	L,36a;U	a2;a0:A	I,80(E)
T
a1:A	H,J;a2:B E,(g);A J,8a;P ·gcasmFwdFn31597(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H;A	36a,G;A(G)(H*1),I;F	4(I),L;A	L,(H)(G*1);A	I,I;A(I)(H*1),H;O	H,H;W	a1;A	32a,I;U	a0;a3:
T

TEXT ·Fn3171(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);A J,8a;P ·gcasmFwdFn13600(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H
A	l0+8(FP),J
F-8(J),G;A	G,G;A(G)(H*1),G;O	G,G;c	a0;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H
A	l0+8(FP),J
a0:K	J,$32;c	a3;F-24(J),G;A(H)(G*1),I;O	I,I;c	a1;A	G,36a;A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn32794(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;A	36a,G
A	l0+8(FP),J
a1:A$0,(H)(G*1);N$-32,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn31732(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),X;A	J,S;A(S)(X*1),Y;N$160,Y;q	Y,X;C(X),X;B	64(E),Y;l	Y,X;AC	a7;B	56(E),Y;y$4,X;B(X)(Y*1),V;B	8(X)(Y*1),G;B	Ty16(SB),X;l	V,X;W	a6
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
B	S,40a;B(G),X;u	H;M	I,I;A	L,Q;A	I,L;P	X
B	m+0(FP),X
K	40(X),$0;W	a0;B	32(X),S;B	40a,Y;A(Y)(S*1),Y;N$160,Y;q	Y,S;C(S),S;B	64(X),Y;l	Y,S;AC	a5;B	56(X),Y;y$4,S;B(S)(Y*1),V;B	8(S)(Y*1),G;B	Ty16(SB),J;l	V,J;W	a4;B	E,32a;B(G),S;B	X,E
A	l0+8(FP),J
A	l1+12(FP),H
M	L,L;A	L,I
A	l2+16(FP),Q
P	S
B	m+0(FP),X
K	40(X),$0;c	a1;a0:M	E,E
A E,r0+24(FP)
T
a1:B	32(X),H
A	l2+16(FP),G
A	G,G;A(H)(G*1),H;O	H,H;AY	a2;B	32a,H;BH	E,H;U	a3;a2:M	H,H;a3:A	H,E
A E,r0+24(FP)
T
a4:B	V,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	V,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);AA	E,E

TEXT ·Fn31736(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,H;A(G)(H*1),H;O	H,H;AY	a2;F	123(J),H;q	G,H;AI(H),H;O	H,H;c	a0;F	102(J),I;q	G,I;AI(I),I;O	I,I;A$0,L;Ah	I,L;K	H,L;Ac	a0;A$96,E;U	a1;a0:A$12,E;a1:F(J)(E*1),H;A	H,H;A(G)(H*1),H;U	a3;a2:M	H,H;a3:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn31749(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;K	H,J;c	a0;A	J,I;A(I)(G*1),I;N$-4,I;A	I,I;A(I)(G*1),I;N$4,I;A(G)(I*1),I;A	H,L;A(L)(G*1),L;N$-4,L;A	L,L;A(L)(G*1),L;N$4,L;A(G)(L*1),L;K	L,I;c	a0;M	G,G;U	a7;a0:F	16(H),I;R(I)(G*1),I;O	I,I;W	a1;A$9844351,I;U	a3;a1:K	I,$1;W	a2;F	31(H),I;U	a3;a2:K	I,$2;W	a8;F	40(H),L;A(L)(G*1),L;N$4,L;A(L)(G*1),L;O	L,L;A$9844351,I;r	L,I;a3:F	16(J),L;R(L)(G*1),L;O	L,L;c	a5;K	L,$1;c	a4;K	L,$2;W	a8;F	40(J),L;A(L)(G*1),L;N$4,L;A(L)(G*1),G;O	G,G;A$9844351,L;r	G,L;U	a6;a4:F	31(J),L;U	a6;a5:A$9844351,L;a6:A	I,J;A	L,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E;O	E,E;AV	DL;R	DL,G;a7:A	G,E
A E,r0+16(FP)
T
a8:P Hp18(SB);a9:AA	E,E;U	a9

TEXT ·Fn3176(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	80(E),J;A	J,56a;F-1040(J),G;F-1028(J),Q;q	32(E),Q;A	G,80(E);A	I,(Q);N$-1024,J;A	J,60a;A$1024,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn11087(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),G
F	48(G),I;O	G,G;A$0,J;r	I,J
A	l1+12(FP),H
A	60a,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn3102(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:A	56a,E;A	E,80(G)
T

TEXT ·Fn31777(SB),$96-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	L,I;A(I)(G*1),G;O	G,G;Ac	a0;M	G,G;U	a1;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
B	I,80a;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn31796(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;A	E,76a
A	l1+12(FP),I
N$25,I;Af	X0,X0;Am	I,X0;B	G,E
A	l0+8(FP),J
A$1,H
A	l2+16(FP),L
B E,(g);A J,8a;v X0,16a;A H,24a;A L,28a;P ·gcasmFwdFn31771(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;W	a2
A	l0+8(FP),J
A	E,H
A	l2+16(FP),L
B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn31796(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;B	32(G),H;B	80a,G;A(G)(H*1),H;O	H,H;SETLE	CL;R	CL,H;A	76a,G;K	E,G;AV	DL;R	DL,G;j	H,G;a1:A	G,E
A E,r0+24(FP)
T
a2:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn31787(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);A	J,Q;A(I)(Q*1),Q;N$88,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a3;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty2(SB),I;l	X,I;W	a2
B	E,m+0(FP)
A	H,l1+12(FP)
B(G),I;A	H,L;A$6,H;P	I
B	m+0(FP),I
K	40(I),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:B	32(I),H
A	l1+12(FP),G
A	G,G;A(H)(G*1),H;N$32,80(I);O	H,H;SETLE	CL;R	CL,H;K	E,$360;BK	DL;R	DL,E;j	H,E
A E,r0+16(FP)
T
a2:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn31860(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	76(J),L;A(L)(I*1),J;O	J,J;c	a2;A	J,Q;A(Q)(I*1),Q;N$4,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a4;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),I;l	X,I;W	a3
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,28a;B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),I;B	H,E
A	l1+12(FP),H
A	28a,L;U	a2;a1:
T
a2:A	H,(I)(L*1);N$32,80(E)
T
a3:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn31861(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a8;a0:B	32(E),I;F-32(Q),L;A	L,80(E);A	H,L;A(L)(I*1),L;N$12,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a7;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty5(SB),I;l	Q,I;W	a6
B	E,m+0(FP)
A	J,l0+8(FP)
B(G),I;A	H,J;P	I
B	m+0(FP),H
K	40(H),$0;W	a1;O	E,E;c	a2;B	32(H),I
A	l0+8(FP),J
A	J,L;A(L)(I*1),L;N$68,L;q	L,I;C(I),I;B	64(H),L;l	L,I;AC	a5;B	56(H),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty8(SB),I;l	Q,I;W	a4;B(G),I;A	E,L;B	H,E;A	L,H;P	I
B	m+0(FP),I
K	40(I),$0;c	a3;a1:
T
a2:B	H,I;a3:N$32,80(I)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:AA	E,E;U	a8

TEXT ·Fn31864(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a8;a0:B	32(E),I;F-32(Q),L;A	L,80(E);A	H,L;A(L)(I*1),L;N$16,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a7;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty5(SB),I;l	Q,I;W	a6
B	E,m+0(FP)
A	J,l0+8(FP)
B(G),I;A	H,J;P	I
B	m+0(FP),H
K	40(H),$0;W	a1;O	E,E;c	a2;B	32(H),I
A	l0+8(FP),J
A	J,L;A(L)(I*1),L;N$80,L;q	L,I;C(I),I;B	64(H),L;l	L,I;AC	a5;B	56(H),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty8(SB),I;l	Q,I;W	a4;B(G),I;A	E,L;B	H,E;A	L,H;P	I
B	m+0(FP),I
K	40(I),$0;c	a3;a1:
T
a2:B	H,I;a3:N$32,80(I)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:AA	E,E;U	a8

TEXT ·Fn3196(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(G)(I*1),I;O	I,I;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;W	a1
T
a0:
A	H,l1+12(FP)
F	16(J),H;A(H)(G*1),J;N$-8,J;B E,(g);A J,8a;P ·gcasmFwdFn3098(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:B	32(H),H;O	E,E;c	a3
A	l1+12(FP),G
A	G,J;A	E,(H)(J*1);N$4,E;A(E)(H*1),E;N$8,G;O$64,E;A$262,E;A$6,J;r	J,E;A	E,(H)(G*1)
T
a3:
A	l1+12(FP),E
N$8,E;A$1,(H)(E*1)
T

TEXT ·Fn32037(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	32(J),G;Aa$2,(H)(G*1);F	24(J),G;A$2,(H)(G*1);F	8(J),G;B$0,(H)(G*1);F	16(J),G;B$0,(H)(G*1);F	28(J),G;A$26254004,(H)(G*1);A	J,G;A$25842148,(H)(G*1);N$28,J;B E,(g);A J,8a;P ·gcasmFwdFn35503(SB)
B	m+0(FP),H
K	40(H),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:
A	l0+8(FP),E
A E,r0+16(FP)
T

TEXT ·Fn32042(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;F	32(J),G;Aa$2,(H)(G*1);F	24(J),G;A$2,(H)(G*1);F	8(J),G;B$0,(H)(G*1);F	16(J),G;B$0,(H)(G*1);F	28(J),G;A$26254004,(H)(G*1);A	J,G;A$25842148,(H)(G*1);N$28,J;B E,(g);A J,8a;P ·gcasmFwdFn35503(SB)
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn32041(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:
A E,r0+16(FP)
T

TEXT ·Fn32086(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A$25842336,(H)(G*1);F	4(J),G;F	128(J),I;B$20,(H)(I*1);A	G,G;AB$0,(H)(G*1);F	280(J),G;A$0,(H)(G*1);F	148(J),G;AB$0,(H)(G*1);F	144(J),G;A$8,(H)(G*1);F	140(J),G;F	152(J),I;A	I,(H)(G*1);F	136(J),G;AB$0,(H)(G*1);A	J,E
A E,r0+16(FP)
T

TEXT ·Fn32098(SB),$8-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	24(J),I;R(G)(I*1),I;O	I,I;c	a2;K	I,$1;c	a1;K	I,$2;c	a0;P Hp18(SB);U	a4;a0:F	20(J),I;A(G)(I*1),I;N$8,J;A(J)(G*1),G;K	I,H;AV	CL;R	CL,E;K	G,L;AV	CL;R	CL,H;j	H,E
A E,r0+24(FP)
T
a1:N$20,J;A(G)(J*1),G;K	G,H;AV	CL;R	CL,H;U	a3;a2:A$1,H;a3:A	H,E
A E,r0+24(FP)
T
a4:U	a4

TEXT ·Fn32101(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),E;F	8(J),G;A(E)(G*1),G;F	4(G),Q;A(E)(Q*1),Q;K	Q,H;W	a1;F	12(J),H;R(E)(H*1),H;O	H,H;c	a0;F	13(J),H;R(E)(H*1),H;O	H,H;W	a1;a0:F	13(J),H;AB$1,(E)(H*1);F	4(J),H;A(E)(H*1),H;F	12(G),J;N	H,I;A	I,(E)(J*1);N$8,G;N	L,H;A	H,(E)(G*1);a1:
T

TEXT ·Fn32102(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	H,H;c	a0;B	32(E),E;F	8(J),G;A(G)(E*1),G;F	4(G),J;A(E)(J*1),J;K	J,$-1;c	a0;F	8(G),J;A(J)(E*1),I;K	I,$-1;c	a0;N	H,I;A	I,(E)(J*1);N$12,G;N	H,(E)(G*1);a0:
T

TEXT ·Fn32177(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	L,G;q	32(E),G;K(G),$0;AY	a2;F	78(H),G;O$3,G;W	a1;C	G,G;B	G,J;Ar$63,G;A$2748779070,I;AZ	I,J;B	J,I;Ar$38,J;n	G,J;Aq$100,J,J;A	H,L;n	J,H;K	H,$-78;W	a0;Ar$40,I;n	G,I;Aq$400,I,H;n	H,L;K	L,$-78;A$366,H;A$365,G;r	G,H;U	a3;a0:A$366,E
A E,r0+24(FP)
T
a1:A$365,E
A E,r0+24(FP)
T
a2:M	H,H;a3:A	H,E
A E,r0+24(FP)
T

TEXT ·Fn32196(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;F	101(J),G;A	G,G;q	H,G;AI(G),G;F	119(J),I;A	I,I;q	H,I;AI(I),I;K	I,G;A$19,G;A$1,I;Ad	I,G;K	G,$19;W	a1;F	119(J),G;q	H,G;AI(G),G;O	G,G;AY	a0;A$1,H;U	a4;a0:A$80,E;U	a3;a1:F	101(J),G;q	H,G;AI(G),G;O	G,G;AY	a2;A$1,H;U	a4;a2:A$8,E;a3:F(E)(J*1),G;A	G,G;A(H)(G*1),H;a4:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn32204(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);A	J,Q;A(I)(Q*1),Q;N$88,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a3;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty2(SB),I;l	X,I;W	a2
B	E,m+0(FP)
A	H,l1+12(FP)
B(G),I;A	H,L;A$6,H;P	I
B	m+0(FP),I
K	40(I),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:B	32(I),H
A	l1+12(FP),G
A	G,G;A(H)(G*1),H;N$32,80(I);O	H,H;SETLE	CL;R	CL,H;K	E,$355;AV	DL;R	DL,E;j	H,E
A E,r0+16(FP)
T
a2:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn32241(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	H,40a;N$-16,H;A	H,80(E);A$256,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;O	E,E;c	a2;A	E,44a;A	E,J;B	H,E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn32116(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;B	32(G),H;A	E,I;A$25848816,(H)(I*1);A	40a,J;F-4(J),I;A$0,(H)(I*1);N$-4,J;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn32239(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:A	44a,E;a2:A	40a,G;A	G,80(H)
A E,r0+16(FP)
T

TEXT ·Fn32263(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	J,H;q	32(E),H;A$25849160,(H);N$196,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$132,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$68,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$4,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:
T
a1:
T

TEXT ·Fn32274(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),G;F-16(G),I;A	I,80(E);F	4(J),I;k(I)(H*1),L;q	H,I;K	L,$32;AJ	af;F-4(G),L;A$0,(H)(L*1);F	8(J),L;A(L)(H*1),L;AP(I),I;A	I,Q;f$5,I;O	Q,Q;Ad	L,I;O	I,I;W	a0;A$65535,Q;U	a2;a0:F	16(J),L;A(L)(H*1),L;AT$1,Q;AH	a1;F	6(J),L;a1:A	L,J;k(J)(H*1),J;A	J,Q;j$63488,J;K	J,$55296;W	a2;AT$10,Q;AJ	a2;K	I,$1;c	a2;F	2(L),J;A	J,J;k(J)(H*1),J;A	J,I;j$64512,J;K	J,$56320;W	a2;s$10,Q;F(Q)(I*1),J;F-56613888(J),J;U	a3;a2:A	Q,J;a3:K	G,$4;W	a4;A$-1,I;U	ae;a4:F-4(G),I;A	I,I;A(H)(I*1),L;O	L,L;Ac	a5;A$-1,I;U	ae;a5:K	J,$1114112;AJ	a6;A$1,(H)(I*1);A$-1,I;U	ae;a6:K	J,$55295;AN	a7;A	J,I;f$4,J;j$268435454,J;N$26129888,J;U	ab;a7:K	J,$56320;AH	a8;A$640,I;U	a9;a8:M	I,I;a9:K	J,$65535;AN	aa;A	J,L;f$4,J;j$268435454,J;F(I)(J*1),J;F	26129888(J),J;A	L,I;U	ab;aa:A	J,I;f$10,J;j$4194302,J;B	·_consts+320(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),J;F	26129888(J),J;A	Q,I;ab:A	J,J;k(J)(H*1),J;j$31,I;N	I,I;F(I)(J*8),J;B	·_consts+328(SB),I;N	I,J;k(J)(H*1),J;B	·_consts+2344(SB),I;F(I)(J*4),J;A	J,J;A(H)(J*1),J;A	J,I;j$4095,J;j$1023,I;K	J,$1024;AJ	ae;K	J,$2048;AH	ac;M	I,I;U	ae;ac:K	J,$3072;AH	ad;A$1,I;U	ae;ad:B	·_consts+2352(SB),J;F(J)(I*2),J;A	J,J;k(J)(H*1),I;ae:K	I,$19;AS	CL;R	CL,H;U	ag;af:M	H,H;ag:A	G,80(E);A	H,E
A E,r0+16(FP)
T

TEXT ·Fn32275(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;B	G,40a;A$25849456,(H)(G*1);N$212,J;B E,(g);A J,8a;P ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$144,J;B E,(g);A J,8a;P ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H;B	40a,G;A$25849596,(H)(G*1)
A	l0+8(FP),J
N$72,J;B E,(g);A J,8a;P ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$4,J;B E,(g);A J,8a;P ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:
A	l0+8(FP),E
A E,r0+16(FP)
T

TEXT ·Fn32305(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	J,G;q	32(E),G;A$25852212,(G);N$8,J;B E,(g);A J,8a;A H,12a;P ·Fn32042(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),G
A	l0+8(FP),J
N$104,J
A	l2+16(FP),I
A	I,(G)(J*1)
A	l3+20(FP),J
A	J,J;A(G)(J*1),L;O	L,L;AY	a2;N$24,E;A(G)(E*1),H;l	H,$6;AH	a0;y$3,H;B$1099511693568,E;AR	H,E;U	a1;a0:M	E,E;a1:O$1,E;A$0,E;r	I,E;O	E,E;W	a2;A$1,(G)(J*1);a2:
T
a3:
T

TEXT ·Fn32344(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,H;A(G)(H*1),H;O	H,H;Ac	a0;M	H,H;U	a4;a0:F	108(J),H;A(H)(G*1),I;N$112,J;A(J)(G*1),J;F	4(J),L;A(L)(G*1),Q;K	Q,I;AY	a1;M	H,H;U	a4;a1:F	1(I),Q;A	Q,(G)(H*1);O	I,I;AF	a2;M	H,H;U	a4;a2:A(L)(G*1),H;K	H,I;AY	a3;M	H,H;U	a4;a3:F	12(J),H;A(H)(G*1),H;F(H)(I*4),H;A	H,H;A(G)(H*1),H;a4:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn32424(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;F	12(J),L;A(I)(L*1),L;O	L,L;W	a1;A	J,L;A(I)(L*1),L;N$16,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a3;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:B	32(H),H
A	l0+8(FP),G
N$16,G;R(H)(G*1),H;O$1,H;A$3,H;A$0,G;r	G,H;A$2,G;A$1,J;r	J,G;O	E,E;r	H,G;A	G,E
A E,r0+16(FP)
T
a1:F	16(J),H;R(I)(H*1),H;O$1,H;A$3,E;A$0,H;r	H,E
A E,r0+16(FP)
T
a2:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);AA	E,E

TEXT ·Fn32441(SB),$48-12
D
B m+0(FP),E
B	32(E),H;q	·_consts+2360(SB),H;K(H),$2;c	a1
B	E,m+0(FP)
A$28248000,J;B E,(g);A J,8a;P ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;O	E,E;c	a1;B	H,E;A$28247264,J;B E,(g);A J,8a;P ·gcasmFwdFn32438(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H;q	·_consts+2368(SB),H;A$0,(H);A$28248000,J;B E,(g);A J,8a;P ·gcasmFwdFn35371(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+8(FP)
T
a1:A$28247264,E
A E,r0+8(FP)
T

TEXT ·Fn32495(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),Q;A	I,X;A(Q)(X*1),S;O	S,S;AY	a2;A	J,S;A(S)(Q*1),J;O	J,J;c	a1;A	J,X;A(X)(Q*1),X;N$8,X;q	X,Q;C(Q),Q;B	64(E),X;l	X,Q;AC	a4;B	56(E),X;y$4,Q;B(X)(Q*1),S;B	8(X)(Q*1),G;B	Ty13(SB),Q;l	S,Q;W	a3
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
B(G),Q;AD$-24;P	Q;AD$24
B	m+0(FP),E
K	40(E),$0;W	a0
A	l2+16(FP),J
N$148,J
A	l1+12(FP),H
A	l3+20(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn32505(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a0:
T
a1:A$5,(Q)(X*1)
T
a2:
T
a3:B	S,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);AA	E,E

TEXT ·Fn32496(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);O	H,H;c	a0;A	H,G;U	a4;a0:B	32(E),G;F	428(J),Q;A(Q)(G*1),G;O	G,G;W	a4
B	E,m+0(FP)
A	Q,52a;A	L,J;A	I,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn33114(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),I;A	52a,L;A(L)(I*1),J;O	J,J;c	a3;A	J,Q;A(Q)(I*1),Q;N$4,Q;q	Q,I;C(I),I;B	64(G),Q;l	Q,I;AC	a6;B	56(G),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),I;B	Ty3(SB),Q;l	X,Q;W	a5;A	E,48a;B(I),H;B	G,E;B	I,G;AD$-24;P	H;AD$24
B	m+0(FP),H
K	40(H),$0;c	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:B	32(H),I;A	48a,E;A	52a,L;a3:A	E,(I)(L*1);A	E,G;a4:A	G,E
A E,r0+24(FP)
T
a5:B	X,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AA	E,E

TEXT ·Fn32517(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);s$6,L;N	L,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;B	32(G),I;F	4(E),L;R(L)(I*1),I;AT$0,I;AH	a2;A	L,44a
A	l1+12(FP),H
N$320,H;A	E,J;B	G,E;B E,(g);A J,8a;A H,12a;P ·Fn35527(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),E;A	44a,H;R(H)(E*1),H;AT$0,H;AH	a2
A	l3+20(FP),H
A	H,H;A$5,(E)(H*1);a2:
T

TEXT ·Fn32550(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);AT$9,H;AH	a0;A$196,G;U	a1;a0:A$68,G;a1:AT$8,H;AH	a2;A$4,G;a2:j$768,H;K	H,$768;W	a3;A$132,G;a3:B	32(E),H;F(J)(G*1),I;F	8(I),I;A	I,I;A(H)(I*1),I;F(J)(G*1),G;F	4(G),G;A	G,G;q	G,H;AP(H),E;A	E,H;f$5,H;O	E,E;Ad	I,H;A	H,E
A E,r0+16(FP)
T

TEXT ·Fn32558(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);R	CL,Q;A	Q,X;s$8,Q;F(Q)(X*8),Q;F(Q)(J*1),X;F	4(X),X;A	X,X;A(I)(X*1),X;N$8,X;q	X,I;C(I),I;B	64(E),X;l	X,I;AC	a3;B	56(E),X;y$4,I;B(X)(I*1),S;B	8(X)(I*1),G;B	Ty2(SB),I;l	S,I;W	a2
B	E,m+0(FP)
B(G),I;F(Q)(J*1),J;F	4(J),J;P	I
B	m+0(FP),I
K	40(I),$0;c	a1;M	E,E
A E,r0+24(FP)
T
a1:N$32,80(I)
A E,r0+24(FP)
T
a2:B	S,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn32559(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(Q),L;A	L,80(E);R	CL,L;A	L,Q;s$8,L;F(L)(Q*8),L;F(L)(J*1),Q;F	4(Q),Q;A	Q,Q;A(I)(Q*1),Q;N$12,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a3;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty4(SB),I;l	X,I;W	a2
B	E,m+0(FP)
B(G),I;F(L)(J*1),J;F	4(J),J;P	I
B	m+0(FP),I
K	40(I),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:N$32,80(I)
A E,r0+16(FP)
T
a2:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn32560(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);R	DIB,Q;A	Q,X;s$8,Q;F(Q)(X*8),Q;F(Q)(H*1),X;F	4(X),X;A	X,X;A(I)(X*1),X;N$16,X;q	X,I;C(I),I;B	64(E),X;l	X,I;AC	a3;B	56(E),X;y$4,I;B(X)(I*1),S;B	8(X)(I*1),G;B	Ty15(SB),I;l	S,I;W	a2
B	E,m+0(FP)
B(G),I;F(Q)(H*1),H;F	4(H),H;P	I
B	m+0(FP),I
K	40(I),$0;c	a1
T
a1:N$32,80(I)
T
a2:B	S,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn32569(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	J,H;q	32(E),H;A$25857024,(H);N$196,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$132,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$68,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$4,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:
T
a1:
T

TEXT ·Fn32578(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	80(J),G;A$0,(H)(G*1);F	72(J),G;B$-4294967296,I;B	I,(H)(G*1);F	68(J),G;Aa$0,(H)(G*1);F	8(J),G;Aa$2,(H)(G*1);F	4(J),G;A$26254004,(H)(G*1);A	J,G;A$25857368,(H)(G*1);F	84(J),G;A	G,G;A$0,(H)(G*1);A	J,E
A E,r0+16(FP)
T

TEXT ·Fn326(SB),$0-40
D
B m+0(FP),E
B l0+8(FP),J
B l1+16(FP),H
B l2+24(FP),L
t	AL,(E);Al$3,J;W	a1;B	J,G;Ar$63,J;B	E,I;B$-6640827866535438581,E;B	G,Q;AZ	G;q	Q,G;B	G,X;Ar$6,G;BH	J,G;BD$100,G,G;l	Q,G;c	a0;A$9854112,E;U	a3;a0:Ar$8,X;BH	J,X;BD$400,X,G;l	Q,G;W	a2;A$9854112,E;U	a3;a1:B	E,I;a2:A$9854176,E;a3:B	32(I),G;F(E)(H*4),H;A	H,H;q	G,H;C(H),H;AO(H)(L*1),E;AO-1(E),E
B E,r0+32(FP)
T

TEXT ·Fn32619(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
F-1(L),G;B	32(E),E;K	G,$998;AN	a0;F	4(H),G;k(E)(G*1),G;N$8,H;A(E)(H*1),H;F	4(J),I;s$16,L;y$32,H;A	J,J;A	L,L;Aj	L,H;Aj	H,G;B	G,(E)(I*1);A$0,(E)(J*1)
T
a0:F	4(J),H;A$65810,(E)(H*1);A	J,H;A$3,(E)(H*1)
T

TEXT ·Fn327(SB),$0-32
D
B m+0(FP),E
B l0+8(FP),J
B l1+16(FP),H
t	AL,(E);Al$3,J;W	a1;B	J,G;Ar$63,J;B	E,I;B$-6640827866535438581,E;B	G,L;AZ	G;q	L,G;B	G,Q;Ar$6,G;BH	J,G;BD$100,G,G;l	L,G;c	a0;A$9854240,E;U	a3;a0:Ar$8,Q;BH	J,Q;BD$400,Q,G;l	L,G;W	a2;A$9854240,E;U	a3;a1:B	E,I;a2:A$9854304,E;a3:B	32(I),G;F(E)(H*4),H;A	H,H;q	G,H;C(H),E
B E,r0+24(FP)
T

TEXT ·Fn32723(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);K	H,J;c	a2;B	32(E),G;A	J,I;A(I)(G*1),L;O	L,L;c	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	I,32a;A	L,J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G
A	l1+12(FP),H
A	l0+8(FP),J
B	32a,I;a0:A	H,E;A(G)(E*1),L;A	L,(G)(I*1);F	4(H),I;k(G)(I*1),I;F	4(J),L;Aa	I,(G)(L*1);N$8,H;A(G)(H*1),H;N$8,J;A	H,(G)(J*1);A$0,(G)(E*1);U	a2;a1:
T
a2:
T

TEXT ·Fn3275(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),L;A	L,52a;F-16(L),I;A	I,80(E);F	28(J),Q;A(G)(Q*1),Q;O	Q,Q;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;U	a1;a0:F	16(J),Q;A(Q)(G*1),Q;N$16,Q;A(Q)(G*1),Q;N$4,Q;A(Q)(G*1),Q;A	I,X;N$20,Q;A	Q,(G)(X*1);M	J,J;A$9082095,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:B	G,H;a3:A	52a,E;A	E,80(H)
T

TEXT ·Fn32755(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);A J,8a;P ·gcasmFwdFn32060(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:B	32(H),H;F	108(E),G;A$256,(H)(G*1);F	88(E),G;B$3,(H)(G*1);F	80(E),G;B$6294967296,J;B	J,(H)(G*1);F	76(E),G;AB$1,(H)(G*1);A	E,G;A$25861952,(H)(G*1);F	96(E),G;A$0,(H)(G*1)
A E,r0+16(FP)
T

TEXT ·Fn32764(SB),$32-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),X;A	96(E),S;A	X,Y;n	S,X;K	X,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),X;F-32(Y),S;A	S,80(E);A	Q,Q;A(X)(Q*1),Q;O	Q,Q;AY	a1;A	J,Q;A(X)(Q*1),Q;N$44,Q;q	X,Q;C(Q),Q;B	64(E),X;l	X,Q;AC	a4;B	56(E),X;y$4,Q;B(X)(Q*1),S;B	8(X)(Q*1),G;B	Ty12(SB),Q;l	S,Q;W	a3
B	E,m+0(FP)
B(G),Q;P	Q
B	m+0(FP),Q
K	40(Q),$0;c	a2;M	E,E
A E,r0+32(FP)
T
a1:B	E,Q;A	L,E;a2:N$32,80(Q)
A E,r0+32(FP)
T
a3:B	S,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn32790(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	98(J),I;k(G)(I*1),I;O	I,I;c	a0;F	98(J),E;A	H,J;A$3,I;U	a5;a0:
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A$1,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn32066(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;W	a1;B	G,E;B E,(g);P ·gcasmFwdFn34392(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	H,G;a1:A	E,J
A	l1+12(FP),H
A$4,L
A	l2+16(FP),I
B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn35198(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a3;a2:
T
a3:
T
a4:N$2,H;N$2,E;AG	I;a5:A	E,L;k(G)(L*1),L;A	H,Q;Aa	L,(G)(Q*1);O	L,L;c	a6;K	I,$1;AN	a4;a6:F	6(J),E;Aa$0,(G)(E*1)
T

TEXT ·Fn32852(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A$25863940,(H)(G*1);F	40(J),I;R(I)(H*1),I;O	I,I;c	a0;B	G,32a;F	32(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;B	32a,G
A	l0+8(FP),J
a0:A$25862932,(H)(G*1);F	12(J),G;R(G)(H*1),G;O	G,G;c	a1;F	4(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a2
A	l0+8(FP),J
a1:B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
T
a2:
T

TEXT ·Fn32905(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(J),I;Aa$2,(G)(I*1);F	4(J),I;A$26254004,(G)(I*1);A	J,I;A$25866104,(G)(I*1);N$4,J;N$4,H;B E,(g);A J,8a;A H,12a;P ·Fn35527(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:B	32(G),H
A	l1+12(FP),G
F	74(G),J;B(J)(H*1),J
A	l0+8(FP),E
F	74(E),I;B	J,(H)(I*1);N$68,G;B(G)(H*1),G;F	68(E),J;B	G,(H)(J*1)
A E,r0+16(FP)
T

TEXT ·Fn32914(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
B	32(E),G;F	28(J),S;A	X,(G)(S*1);F	24(J),X;A$1,(G)(X*1);F	20(J),X;A	Q,(G)(X*1);F	16(J),Q;A	L,(G)(Q*1);F	12(J),L;A	I,(G)(L*1);F	8(J),I;A$0,(G)(I*1);F	4(J),I;A	H,(G)(I*1);A	J,H;A$25866260,(G)(H*1);A	J,E
A E,r0+32(FP)
T

TEXT ·Fn32915(SB),$0-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
C l6+32(FP),S
B	32(E),G;F	28(J),Y;A	S,(G)(Y*1);F	20(J),S;A	X,(G)(S*1);F	16(J),X;A$0,(G)(X*1);F	12(J),X;A	I,(G)(X*1);F	8(J),I;A	L,(G)(I*1);F	4(J),I;A	H,(G)(I*1);A	J,H;A$25866260,(G)(H*1);F	24(J),H;O	Q,Q;A$3,I;A$2,L;r	L,I;A	I,(G)(H*1);A	J,E
A E,r0+40(FP)
T

TEXT ·Fn32936(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(Q),L;A	L,80(E);F	100(J),L;A(L)(I*1),L;O	L,L;c	a1;A	L,Q;A(Q)(I*1),Q;N$52,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a5;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty5(SB),J;l	X,J;W	a4;B(G),H;A	L,J;AD$-24;P	H;AD$24
B	m+0(FP),H
K	40(H),$0;c	a3;U	a2;a1:B E,(g);A J,8a;P ·gcasmFwdFn33586(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:N$32,80(H)
A E,r0+16(FP)
T
a4:B	X,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:U	a6

TEXT ·Fn32937(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),J
v l1+16(FP),X0
C l2+24(FP),H
B	32(E),X;A	80(E),L;F-16(L),S;A	S,80(E);A	J,S;A(X)(S*1),S;N$24,S;q	S,X;C(X),X;B	64(E),S;l	S,X;AC	a2;B	56(E),S;y$4,X;B(S)(X*1),Y;B	8(S)(X*1),G;B	Ty17(SB),X;l	Y,X;W	a1
B	E,m+0(FP)
A	L,44a;B(G),X;F-4(L),S;F-8(L),I;A	S,L;A	H,Q;M	H,H;P	X
B	m+0(FP),X
K	40(X),$0;c	a0;M	E,E
A E,r0+32(FP)
T
a0:B	32(X),H;A	44a,G;F-8(G),J;A(H)(J*1),H;A	G,80(X);O	H,H;AS	CL;R	CL,E
A E,r0+32(FP)
T
a1:B	Y,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a2:P	Tbnd(SB);AA	E,E

TEXT ·Fn33033(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
F	1(J),E;A	E,24a;A$18,J;A E,(g);A J,4a;P Hp233(SB);C 8a,E;F(E)(E*1),H;F(H)(H*8),H
A	l0+8(FP),G
n	H,G;Aq$14,G,H;N$16,H;C	E,G;B	G,I;Ar$63,G;A$2164392969,L;AZ	I,L;Ar$39,L;n	G,L;Aq$254,L,G;n	G,E;s$8,E;F	512(E),G;w	H,G;A	G,28a;A	24a,E;A$4572,J;A E,(g);A J,4a;P Hp233(SB);C 8a,E;C	E,H;A$2190262207,G;AZ	H,G;Ar$39,G;Ar$63,H;n	H,G;Aq$251,G,H;n	H,E;s$16,E;N$262144,E;A	28a,H;w	H,E;w$-33554432,E
A E,r0+16(FP)
T

TEXT ·Fn33037(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,I;A(I)(G*1),L;O	L,L;AY	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	I,40a;U	a1;a0:B	G,E
A	l1+12(FP),H
a1:B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn33062(SB);B 16a,E
B	m+0(FP),G
K	40(G),$0;W	a4;B	32(G),I;B$4311744768,L;l	E,L;c	a2
A	l0+8(FP),J
F	16(J),L;A(I)(L*1),L;F	360(J),Q;A	L,(I)(Q*1);B	40a,L;A(I)(L*1),Q;O	Q,Q;Ac	a0;B	I,G;U	a3;a2:
A	l0+8(FP),J
B	I,G;a3:F	16(J),H;A(G)(H*1),E
A E,r0+16(FP)
T
a4:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn33149(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(G)(I*1),I;K	I,H;AC	a0;N$32,J;A(J)(G*1),J;U	a2;a0:A	H,E
A E,r0+16(FP)
T
a1:N$4,J;A	L,H;a2:A	J,I;A(I)(G*1),I;A	H,L;w$65535,H;K	I,H;AC	a1;s$24,I;F(I)(L*1),H;U	a0

TEXT ·Fn3317(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),I;A	H,L;A(L)(I*1),L;N$8,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B(G),I;A	H,J;AD$-24;P	I;AD$24
B	m+0(FP),H
K	40(H),$0;W	a2;K	E,$28247130;W	a0;A$27982172,E;U	a1;a0:A$27982168,E;a1:B	32(H),G;A	E,I;A(I)(G*1),G;B	H,E
A	l0+8(FP),J
A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H
A	l0+8(FP),G
A	G,G;A(G)(H*1),J;A	J,52a;N$-16,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:B	32(H),E;A	52a,H;N$-8,H;A	H,H
A	l1+12(FP),G
A	G,(E)(H*1)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);AA	E,E

TEXT ·Fn33177(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;A	96(E),Q;A	I,X;n	Q,X;K	X,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),Q;F-16(I),X;A	X,80(E);F-4(I),X;A$0,(Q)(X*1);A	J,X;A(Q)(X*1),X;N$28,X;q	X,Q;C(Q),Q;B	64(E),X;l	X,Q;AC	a3;B	56(E),X;y$4,Q;B(X)(Q*1),S;B	8(X)(Q*1),G;B	Ty12(SB),Q;l	S,Q;W	a2
B	E,m+0(FP)
A	I,28a;B(G),Q;N$-4,I;P	Q
B	m+0(FP),Q
K	40(Q),$0;c	a1;M	E,E
A E,r0+24(FP)
T
a1:A	28a,H;A	H,80(Q)
A E,r0+24(FP)
T
a2:B	S,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn33178(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	80(E),Q;A	96(E),X;A	Q,S;n	X,S;K	S,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),X;F-16(Q),S;A	S,80(E);F-4(Q),S;A$0,(X)(S*1);A	J,S;A(X)(S*1),S;N$36,S;q	S,X;C(X),X;B	64(E),S;l	S,X;AC	a3;B	56(E),S;y$4,X;B(S)(X*1),Y;B	8(S)(X*1),G;B	Ty7(SB),X;l	Y,X;W	a2
B	E,m+0(FP)
A	Q,36a;B(G),X;N$-4,Q;P	X
B	m+0(FP),X
K	40(X),$0;c	a1;M	E,E
A E,r0+24(FP)
T
a1:A	36a,H;A	H,80(X)
A E,r0+24(FP)
T
a2:B	Y,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn33184(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),L;A	96(E),I;A	L,Q;n	I,Q;K	Q,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-16(L),Q;A	Q,80(E);F-4(L),Q;A$0,(I)(Q*1);A	J,Q;A(I)(Q*1),Q;N$96,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a3;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty2(SB),I;l	X,I;W	a2
B	E,m+0(FP)
A	L,28a;B(G),I;N$-4,L;A$5,H;P	I
B	m+0(FP),I
K	40(I),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:A	28a,H;A	H,80(I)
A E,r0+16(FP)
T
a2:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn33185(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),Q;A	I,X;n	Q,X;K	X,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),Q;F-16(I),X;A	X,80(E);F-4(I),X;A$0,(Q)(X*1);A	J,X;A(Q)(X*1),X;N$92,X;q	X,Q;C(Q),Q;B	64(E),X;l	X,Q;AC	a3;B	56(E),X;y$4,Q;B(X)(Q*1),S;B	8(X)(Q*1),G;B	Ty13(SB),Q;l	S,Q;W	a2
B	E,m+0(FP)
A	I,28a;B(G),Q;N$-4,I;A	H,L;A$5,H;P	Q
B	m+0(FP),Q
K	40(Q),$0;c	a1
T
a1:A	28a,E;A	E,80(Q)
T
a2:B	S,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn33192(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	80(E),Q;A	Q,64a;F-64(Q),X;A	X,68a;A	X,80(E);N$-60,Q;Aa$2,(G)(Q*1);A	X,Q;A$26254004,(G)(Q*1);O	L,L;r	L,X;A	X,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn34757(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;A	E,60a;B	G,E;A	68a,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+24(FP)
T
a1:A	64a,G;A	G,80(H);A	60a,E
A E,r0+24(FP)
T

TEXT ·Fn332(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
C l2+24(FP),L
C l3+28(FP),I
t	AL,(E);B$9223372035,G;l	H,G;AN	a1;K	L,$999999999;AC	a0;A$11,E
A E,r0+32(FP)
T
a0:B	32(E),G;F	8(J),Q;A	L,(G)(Q*1);A	J,Q;B	H,(G)(Q*1);N$12,J;O	L,L;AS	DIB;R	DIB,L;Al	H,H;AS	CL;R	CL,H;w	H,L;j	I,L;AB	DIB,(G)(J*1);M	E,E
A E,r0+32(FP)
T
a1:A$10,E
A E,r0+32(FP)
T

TEXT ·Fn33284(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	192(J),L;A(L)(I*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:A	J,L;A(L)(I*1),L;N$20,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a4
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,G;B	H,E;A	G,H;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn33300(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(J),I;Aa$2,(G)(I*1);A	J,I;A$26254004,(G)(I*1);F	124(H),I;A(G)(I*1),H;O	H,H;c	a0;F	121(H),I;R(G)(I*1),G;O	G,G;W	a1;a0:B E,(g);A J,8a;P ·gcasmFwdFn35503(SB)
B	m+0(FP),H
K	40(H),$0;W	a2
T
a1:N$4,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn35515(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn33338(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	H,H;A(G)(H*1),H;O	H,H;Ac	a0;M	H,H;U	a6;a0:F	112(J),H;A(H)(G*1),H;O	H,H;W	a1;M	H,H;U	a6;a1:N$108,J;A(J)(G*1),I;O	I,I;AF	a2;M	H,H;U	a4;a2:F	4(H),L;A(L)(G*1),L;K	L,I;AY	a3;M	H,H;U	a4;a3:N$12,H;A(H)(G*1),H;F(H)(I*4),H;A	H,H;A(H)(G*1),H;a4:O	H,H;W	a5;M	H,H;U	a6;a5:u	I;A	I,(G)(J*1);a6:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn33366(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;A(G)(H*1),I;O	I,I;c	a0;A	G,44a;A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn34825(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;A	44a,G;A$0,(H)(G*1)
A	l0+8(FP),J
a0:F	16(J),G;A(G)(H*1),H;O	H,H;c	a1;A	G,44a;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn34825(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;A	44a,G;A$0,(H)(G*1)
A	l0+8(FP),J
a1:N$20,J;B E,(g);A J,8a;P ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2
A	l0+8(FP),E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn33418(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(J),I;A(I)(G*1),I;F	8(I),L;A(L)(G*1),L;F	12(I),Q;A(G)(Q*1),Q;K	Q,L;AY	a0;F	8(J),X;A	H,(G)(X*1);F	16(I),H;N$12,J;A	L,I;n	Q,L;N(G)(H*1),L;A	L,(G)(J*1);K	Q,I;a0:SETLE	CL;R	CL,E
A E,r0+16(FP)
T

TEXT ·Fn33526(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	324(J),L;A(L)(I*1),J;O	J,J;c	a2;A	J,Q;A(Q)(I*1),Q;N$4,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a4;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),I;l	X,I;W	a3
B	E,m+0(FP)
A	H,l1+12(FP)
A	L,28a;B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),I;B	H,E
A	l1+12(FP),H
A	28a,L;U	a2;a1:
T
a2:A	H,(I)(L*1);N$32,80(E)
T
a3:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn33628(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
A	80(E),S;A	96(E),Y;A	S,V;n	Y,S;K	S,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),S;F-32(V),Y;A	Y,80(E);A	J,Y;A(S)(Y*1),Y;N$36,Y;q	Y,S;C(S),S;B	64(E),Y;l	Y,S;AC	a4;B	56(E),Y;y$4,S;B(Y)(S*1),V;B	8(Y)(S*1),G;B	Ty18(SB),S;l	V,S;W	a3
B	E,m+0(FP)
A	L,l2+16(FP)
B(G),S;A	H,L;A$1,Q;M	X,X;A	X,H;AD$-16;P	S;AD$16
B	m+0(FP),S
K	40(S),$0;W	a1
A	l2+16(FP),J
A	E,H;B	S,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn32055(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:N$32,80(G)
T
a3:B	V,E;B	S,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn33638(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;F	188(J),L;A(L)(I*1),L;O	L,L;c	a0;A	L,Q;A(Q)(I*1),Q;N$4,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a7;B	56(E),Q;y$4,I;B(I)(Q*1),X;B	8(I)(Q*1),G;B	Ty3(SB),I;l	X,I;W	a6;B(G),H;A	L,J;AD$-16;P	H;AD$16
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),I
A	l0+8(FP),J
a0:F	40(J),L;A(L)(I*1),L;O	L,L;c	a1;A	L,Q;A(I)(Q*1),Q;N$4,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a5;B	56(E),Q;y$4,I;B(I)(Q*1),X;B	8(I)(Q*1),G;B	Ty3(SB),I;l	X,I;W	a4;B(G),H;A	L,J;AD$-16;P	H;AD$16
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),I
A	l0+8(FP),J
a1:F	44(J),H;A(H)(I*1),J;B E,(g);A J,8a;P ·gcasmFwdFn35245(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H
A	l0+8(FP),G
N$48,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn35245(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T
a4:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);AA	E,E

TEXT ·Fn33649(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(Q),L;A	L,80(E);A	J,L;A(L)(I*1),L;O	L,L;c	a1;A	L,Q;A(Q)(I*1),Q;N$4,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a5;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),I;l	X,I;W	a4
A	J,l0+8(FP)
B(G),H;A	L,J;AD$-16;P	H;AD$16
B	m+0(FP),E
K	40(E),$0;W	a2
A	l0+8(FP),J
a1:B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:N$32,80(H)
T
a4:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:U	a6

TEXT ·Fn33652(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$8,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;O	E,E;c	a2;A	E,40a;B	32(H),G;F	4(E),I;A	I,44a;A$0,(G)(I*1);A	E,I;A$25886168,(G)(I*1);B	H,E;A$28249012,J;B E,(g);A J,8a;P ·gcasmFwdFn35368(SB)
B	m+0(FP),E
K	40(E),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(E),H
A	l0+8(FP),G
N$4,G;A(G)(H*1),G;A	44a,I;A	G,(H)(I*1);N$4,G;u(H)(G*1);B	·_consts+2376(SB),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn37808(SB);A	40a,E;a2:
A E,r0+16(FP)
T

TEXT ·Fn33671(SB),$40-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),X;A	96(E),S;A	X,Y;n	S,X;K	X,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),X;F-32(Y),S;A	S,80(E);F	4(J),S;A(X)(S*1),S;A(S)(X*1),J;A	J,S;A(S)(X*1),S;N$60,S;q	S,X;C(X),X;B	64(E),S;l	S,X;AC	a3;B	56(E),S;y$4,X;B(S)(X*1),Y;B	8(S)(X*1),G;B	Ty7(SB),X;l	Y,X;W	a2
B	E,m+0(FP)
B(G),X;P	X
B	m+0(FP),X
K	40(X),$0;c	a1;M	E,E
A E,r0+32(FP)
T
a1:N$32,80(X)
A E,r0+32(FP)
T
a2:B	Y,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn33690(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
t	AL,(E);A$28249088,J;B E,(g);A J,8a;P ·gcasmFwdFn35368(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G
A	l0+8(FP),J
F	20(J),I;A(G)(I*1),I;O	I,I;c	a0
A	l4+24(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn33689(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;a0:q	·_consts+2384(SB),G;A(G),J;B E,(g);A J,8a;P ·gcasmFwdFn37808(SB)
A	l0+8(FP),J
F	8(J),H
B	m+0(FP),E
q	32(E),H;A(H),H;O	H,H;c	a2
A	l1+12(FP),L
A	l2+16(FP),I
A	I,Q
A	l3+20(FP),X
A	l4+24(FP),S
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;P ·gcasmFwdFn33691(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn33723(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:F-32(Q),I;A	I,80(E);K	J,$25887388;W	a1;B	E,H;U	a3;a1:O	J,J;W	a2;B	E,H;U	a3;a2:A	J,I;A(L)(I*1),I;N$4,I;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a6;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),I;l	Q,I;W	a5
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a4;a3:N$32,80(H)
T
a4:
T
a5:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn33738(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;B	32(E),L;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:F-32(Q),I;A	I,80(E);K	J,$25886724;W	a1;B	E,H;U	a3;a1:O	J,J;W	a2;B	E,H;U	a3;a2:A	J,I;A(L)(I*1),I;N$4,I;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a6;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),I;l	Q,I;W	a5
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a4;a3:N$32,80(H)
T
a4:
T
a5:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn33753(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$76,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;O	E,E;c	a2;A	E,44a;B	32(H),G;A	E,I;B	I,48a;A$25887556,(G)(I*1);F	4(E),J
A	l0+8(FP),G
N$4,G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(G),H;B	48a,G;A$25887608,(H)(G*1)
A	l0+8(FP),G
N$68,G;B(H)(G*1),G;A	44a,E;F	68(E),J;B	G,(H)(J*1);a2:
A E,r0+16(FP)
T

TEXT ·Fn33773(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A$25887716,(H)(G*1);F	84(J),I;A(H)(I*1),I;O	I,I;c	a0;F	88(J),L;K	I,L;c	a0;B	G,40a;A	I,J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;B	40a,G
A	l0+8(FP),J
a0:A$25887556,(H)(G*1);N$4,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:
A	l0+8(FP),E
A E,r0+16(FP)
T

TEXT ·Fn33851(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	80(E),I;A	I,60a;F-16(I),Q;A	Q,80(E);A	L,Q;A(Q)(G*1),Q;A	H,X;A(X)(G*1),X;F-4(I),S;A$0,(G)(S*1);F	8(X),G;F	8(Q),H;N$-4,I;A	J,L;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn33861(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+24(FP)
T
a0:A	60a,H;A	H,80(G);AQ	E
A E,r0+24(FP)
T

TEXT ·Fn33893(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	L,I;A(G)(I*1),L;O	L,L;AY	a1;K	H,$224;AH	a0;A	H,I;f$3,H;j$536870908,H;N	H,J;A	J,J;A(G)(J*1),G;C	I,H;f	H,G;j$1,G;U	a2;a0:A$1,(G)(I*1);M	E,E
A E,r0+24(FP)
T
a1:M	G,G;a2:A	G,E
A E,r0+24(FP)
T

TEXT ·Fn33894(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),E;A	L,G;A(E)(G*1),I;O	I,I;AY	a1;K	H,$224;AH	a0;A	H,G;f$3,H;j$536870908,H;N	H,J;A	J,J;AO(E)(J*1),I;C(I),I;C	G,H;A$1,G;s	H,G;C	G,G;Aj	G,I;A	I,(E)(J*1);U	a1;a0:A$1,(E)(G*1)
T
a1:
T

TEXT ·Fn33900(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),I;F-16(I),L;A	L,80(E);F-4(I),L;A$0,(G)(L*1);F-4(I),L;A	L,L;A(L)(G*1),Q;O	Q,Q;AY	a8;O	J,J;W	a0;A$1,J;U	a7;a0:F	4(J),Q;A(Q)(G*1),Q;K	Q,$944111087;c	a1;A$3,J;U	a7;a1:F	12(J),Q;A(Q)(G*1),Q;O	Q,Q;c	a9;A	Q,Q;A(G)(Q*1),Q;O	Q,Q;W	a2;A$3,J;U	a7;a2:A	Q,X;A(X)(G*1),X;K	X,$944111087;c	a3;A$3,J;U	a7;a3:F	4(Q),X;R(X)(G*1),X;K	X,$2;c	a4;A$3,J;U	a7;a4:F	5(Q),X;R(X)(G*1),X;O	X,X;c	a5;A$3,J;U	a7;a5:F	6(Q),X;R(X)(G*1),X;O	X,X;c	a6;A$3,J;U	a7;a6:N$7,Q;R(Q)(G*1),Q;O	Q,Q;c	a9;A$3,J;a7:A	J,(G)(L*1);a8:M	J,J;a9:O	J,J;c	aa;F	24(J),L;A	H,(G)(L*1);F	8(J),H;w$16,(G)(H*1);aa:A	I,80(E)
T

TEXT ·Fn33932(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;F	360(J),G;A$0,(E)(G*1);F	16(J),G;A$0,(E)(G*1);F	364(J),G;A(G)(E*1),G;O	G,G;c	a0;F	132(G),I;A$0,(E)(I*1);N$8,G;k(E)(G*1),I;A	I,L;j$30,I;O$1,L;A$2,L;r	L,I;Aa	I,(E)(G*1);a0:F	472(J),G;AB$1,(E)(G*1);F	400(J),G;A(G)(E*1),G;F	384(J),I;A	G,(E)(I*1);F	388(J),G;N	H,H;N(E)(G*1),H;F	392(J),G;A	H,(E)(G*1);F	380(J),G;A	H,(E)(G*1);F	376(J),G;A	H,(E)(G*1)
T

TEXT ·Fn34088(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
F	140(J),H;q	32(E),H;A(H),H;O	H,H;c	a0;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn35245(SB)
B	m+0(FP),E
K	40(E),$0;W	a3
A	l0+8(FP),J
a0:N$116,J;B E,(g);A J,8a;P ·gcasmFwdFn35874(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H
A	l0+8(FP),G
F	60(G),I;A(I)(H*1),J;O	J,J;c	a1;B E,(g);A J,8a;P ·gcasmFwdFn35245(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H
A	l0+8(FP),G
a1:F	4(G),I;A(I)(H*1),J;O	J,J;c	a2;B E,(g);A J,8a;P ·gcasmFwdFn35245(SB)
B	m+0(FP),H
K	40(H),$0;W	a3
A	l0+8(FP),G
a2:A	G,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn34125(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$148,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a0;O	E,E;c	a2;A	E,44a;A	E,J;B	H,E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn34168(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;B	32(G),I;F	76(E),L;B$0,(I)(L*1);A	E,L;A$25892712,(I)(L*1);F	84(E),J
A	l0+8(FP),H
N$84,H;B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:A	44a,E;a2:
A E,r0+16(FP)
T

TEXT ·Fn34171(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:B	32(E),I;F-32(Q),L;A	L,80(E);A	H,L;A(L)(I*1),L;N$32,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a6;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty5(SB),I;l	Q,I;W	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B(G),I;A	H,J;P	I
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),Q
A	l0+8(FP),J
A	J,X;A(X)(Q*1),X;N$16,X;q	X,Q;C(Q),Q;B	64(H),X;l	X,Q;AC	a4;B	56(H),X;y$4,Q;B(Q)(X*1),S;B	8(Q)(X*1),G;B	Ty12(SB),Q;l	S,Q;W	a3;B(G),Q;M	L,L;A	E,I;B	H,E
A	l1+12(FP),H
P	Q
B	m+0(FP),Q
K	40(Q),$0;c	a2;a1:
T
a2:N$32,80(Q)
T
a3:B	S,E;B	Q,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn34214(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	J,G;q	32(E),G;A$25894868,(G);N$4,J;N$4,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn34402(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$40,J
A	l1+12(FP),H
N$40,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn34402(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$76,J
A	l1+12(FP),H
N$76,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn34402(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:
A	l0+8(FP),E
A E,r0+16(FP)
T

TEXT ·Fn34284(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),H;A	J,E;U	a2;a0:A	J,E
A E,r0+16(FP)
T
a1:u	J;a2:A	J,G;R(H)(G*1),I;F-65(I),L;R	DIB,L;A	I,Q;w$32,I;K	L,$26;As	I,Q;AB	R8B,(H)(G*1);R	R8B,G;O	G,G;W	a1;A	E,J;U	a0

TEXT ·Fn34285(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0;B	32(E),H;A	J,E;U	a2;a0:A	J,E
A E,r0+16(FP)
T
a1:u	J;a2:A	J,G;R(H)(G*1),I;F-97(I),L;R	DIB,L;F-32(I),Q;K	L,$26;As	Q,I;AB	SIB,(H)(G*1);R	SIB,G;O	G,G;W	a1;A	E,J;U	a0

TEXT ·Fn34350(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;a0:F	8(J),G;A(G)(H*1),I;F	1(I),L;A	L,(H)(G*1);F	4(J),G;A(G)(H*1),G;A(H)(G*1),G;F(I)(I*2),I;s$2,I;N(H)(G*1),I;A	I,G;A(G)(H*1),E;O	E,E;c	a0;F	12(J),G;u(H)(G*1)
A E,r0+16(FP)
T

TEXT ·Fn34391(SB),$8-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	4(J),G;R(H)(G*1),G;O	G,G;c	a2;K	G,$1;c	a1;K	G,$2;c	a0;P Hp18(SB);U	a4;a0:F	28(J),G;A(G)(H*1),G;N$4,G;A(G)(H*1),H;O	H,H;A$9844351,E;r	H,E
A E,r0+16(FP)
T
a1:F	19(J),H;U	a3;a2:A$9844351,H;a3:A	H,E
A E,r0+16(FP)
T
a4:U	a4

TEXT ·Fn34485(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;A	H,G;A(G)(E*1),G;K	G,$12;c	a2;K	G,$13;W	a0;F	88(J),G;A(G)(E*1),G;N$10,H;q	E,H;AP(H),H;F(G)(H*8),H;A	H,H;v(E)(H*1),X1;U	a1;a0:v	·gcf64_c19d6f3454000000(SB),X1;a1:Ay	X1,X0
v X0,r0+16(FP)
T
a2:N$10,H;q	H,E;AP(E),E;Af	X0,X0;Am	E,X0
v X0,r0+16(FP)
T

TEXT ·Fn34486(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;F	76(J),G;s$4,H;N(E)(G*1),H;A	H,G;A(E)(G*1),G;A	G,I;j$-2,G;K	G,$12;W	a1;K	I,$12;c	a0;F	88(J),G;A(G)(E*1),G;N$10,H;q	E,H;AP(H),H;F(G)(H*8),H;A	H,H;v(E)(H*1),X1;U	a2;a0:N$10,H;q	H,E;AP(E),E;Af	X0,X0;Am	E,X0
v X0,r0+16(FP)
T
a1:Af	X1,X1;a2:Ay	X1,X0
v X0,r0+16(FP)
T

TEXT ·Fn34540(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	I,Q;A(G)(Q*1),X;O	X,X;AY	a2;K	L,H;W	a0;A$1,(G)(Q*1);U	a2;a0:
B	E,m+0(FP)
A	H,l1+12(FP)
F	8(L),Q;A(G)(Q*1),Q;F	4(L),X;q	X,G;AP(G),I;A	I,G;f$5,G;O	I,I;Ad	Q,G;A	H,J;A	L,H;M	L,L;A	G,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn35560(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a1;M	E,E
A E,r0+24(FP)
T
a1:
A	l1+12(FP),E
A E,r0+24(FP)
T
a2:A	H,E
A E,r0+24(FP)
T

TEXT ·Fn34590(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);K	J,$212;AC	a0;M	H,H;U	a3;a0:B	32(E),H;B	·_consts+2392(SB),G;F(G)(J*4),G;A	G,G;A(H)(G*1),G;O	G,G;W	a1;M	H,H;U	a3;a1:B	·_consts+2400(SB),J;N	G,J;q	H,J;AI(J),J;O	J,J;AY	a2;M	H,H;U	a3;a2:B	·_consts+2408(SB),J;N	G,J;R(H)(J*1),H;N$25958449,G;O	H,H;A$0,H;r	G,H;a3:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn34670(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),G;A	H,I;n	G,H;K	H,$65536;AF	a0;P Hp18(SB);U	a5;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F-32(I),H;A	H,80(E);N$112,J;B E,(g);A J,8a;P ·gcasmFwdFn35791(SB);B 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),I
A	l0+8(FP),J
A	J,L;A(I)(L*1),L;N$68,L;q	L,I;C(I),I;B	64(H),L;l	L,I;AC	a4;B	56(H),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty4(SB),I;l	Q,I;W	a3;B	E,48a;B(G),I;B	E,L;B	H,E;B	L,H;AD$-24;P	I;AD$24
B	m+0(FP),I
K	40(I),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:N$32,80(I);B	48a,E
A E,r0+16(FP)
T
a3:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:U	a5

TEXT ·Fn34842(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	H,Q;A(G)(Q*1),Q;N$4,H;A(H)(G*1),H;A	J,X;F	4(J),S;K	L,H;A	H,Y;Ad	L,H;O	L,L;A$0,L;CMOVLGE	H,L;F(Q)(L*1),H;A	H,(G)(X*1);n	L,Y;K	I,Y;Ad	I,Y;O	I,I;A$0,H;CMOVLGE	Y,H;A	H,(G)(S*1);A	J,E
A E,r0+24(FP)
T

TEXT ·Fn34940(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;K	H,$65536;At	ag;F	8(J),Q;A(Q)(G*1),X;O	X,X;W	a0;A	H,S;M	Q,Q;U	ae;a0:A	H,S;f$10,H;F	55232(H),Y;A	X,V;F	12(J),Z;A(Z)(G*1),d;k	Y,I;F	2(X),H;k(V)(G*1),L;O	d,d;At	a3;K	L,I;W	a7;A	H,(G)(Q*1);F-1(d),Q;A	Q,(G)(Z*1);O	d,d;c	a1;A$1,H;U	aa;a1:A	H,Q;k(Q)(G*1),Q;K	Q,$64;AH	a2;A$1,H;U	aa;a2:f$15,Q;M$3,Q;U	ae;a3:
B	E,m+0(FP)
A	J,l0+8(FP)
A	S,60a;K	L,$48;AJ	ad;K	L,$64;AJ	a6;AP	L,Y;O	Y,Y;At	a7;K	L,$16448;AJ	a5;K	L,$32704;AJ	a4;F	6(X),H;U	a5;a4:F	4(X),H;a5:j$63,L;K	L,$47;AC	ac;a6:A	H,X;k(X)(G*1),X;K	X,I;c	a8;a7:A$0,(G)(Q*1);M	H,H;U	aa;a8:F	2(H),X;A	X,(G)(Q*1);F-49(L),Q;A	Q,(G)(Z*1);K	L,$48;c	a9;A$1,H;U	aa;a9:A	X,Q;k(Q)(G*1),Q;K	Q,$64;AH	ab;A$1,H;aa:A	H,Q;U	ae;ab:f$15,Q;M$3,Q;U	ae;ac:B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn34938(SB);C 24a,E
B	m+0(FP),G
B	32(G),Q
A	l0+8(FP),J
A	60a,S;A	E,H;B	G,E;B	Q,G;A	H,Q;U	ae;ad:B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn34938(SB);C 24a,E
B	m+0(FP),G
B	32(G),Q
A	l0+8(FP),J
A	60a,S;A	E,H;B	G,E;B	Q,G;A	H,Q;ae:AT$0,Q;AJ	af;M	H,H;U	aw;af:j$1023,S;w$56320,S;U	ah;ag:A	H,S;ah:F	8(J),Q;A(G)(Q*1),H;O	H,H;W	ai;M	H,H;U	aw;ai:A	H,X;F	12(J),Y;A(G)(Y*1),V;F	2(H),Z;k(G)(X*1),L;O	V,V;At	al;K	S,L;W	ap;A	Z,(G)(Q*1);F-1(V),H;A	H,(G)(Y*1);O	V,V;c	aj;A$1,E;U	as;aj:A	Z,H;k(G)(H*1),H;K	H,$64;AH	ak;A$1,E;U	as;ak:f$15,H;M$3,H;U	aw;al:K	L,$48;AJ	av;K	L,$64;AJ	ao;AP	L,X;O	X,X;At	ap;K	L,$16448;AJ	an;K	L,$32704;AJ	am;F	6(H),Z;U	an;am:F	4(H),Z;an:j$63,L;K	L,$47;AC	au;ao:A	Z,H;k(G)(H*1),H;K	S,H;c	aq;ap:A$0,(G)(Q*1);M	E,E;U	as;aq:F	2(Z),H;A	H,(G)(Q*1);F-49(L),J;A	J,(G)(Y*1);K	L,$48;c	ar;A$1,E;U	as;ar:A	H,H;k(G)(H*1),H;K	H,$64;AH	at;A$1,E;as:A	E,H;U	aw;at:f$15,H;M$3,H;U	aw;au:A	Z,H;A	S,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn34938(SB);C 24a,E;A	E,H;U	aw;av:A	Z,H;A	S,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn34938(SB);C 24a,E;A	E,H;aw:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn34967(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(Q),L;A	L,80(E);F	96(J),L;A(L)(I*1),L;O	L,L;c	a1;A	L,Q;A(Q)(I*1),Q;N$4,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a5;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),I;l	X,I;W	a4
A	J,l0+8(FP)
B(G),H;A	L,J;AD$-24;P	H;AD$24
B	m+0(FP),E
K	40(E),$0;W	a2
A	l0+8(FP),J
a1:N$24,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:N$32,80(H)
T
a4:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:U	a6

TEXT ·Fn34970(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);A	J,Q;A(Q)(I*1),X;N$96,X;q	X,I;C(I),I;B	64(E),X;l	X,I;AC	a6;B	56(E),X;y$4,I;B(I)(X*1),S;B	8(I)(X*1),G;B	Ty2(SB),I;l	S,I;W	a5
B	E,m+0(FP)
A	J,l0+8(FP)
B	Q,24a;B(G),I;M	H,H;A	H,L;P	I
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I;B	24a,L;A(L)(I*1),L;N$20,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty5(SB),J;l	Q,J;W	a3;B(G),H
A	l0+8(FP),J
P	H
B	m+0(FP),H
K	40(H),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:N$32,80(H)
A E,r0+16(FP)
T
a3:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:B	S,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn34971(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);A	J,Q;A(Q)(I*1),X;N$96,X;q	X,I;C(I),I;B	64(E),X;l	X,I;AC	a6;B	56(E),X;y$4,I;B(I)(X*1),S;B	8(I)(X*1),G;B	Ty2(SB),I;l	S,I;W	a5
B	E,m+0(FP)
A	J,l0+8(FP)
B	Q,24a;B(G),I;M	H,H;A	H,L;P	I
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I;B	24a,L;A(L)(I*1),L;N$24,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(I)(L*1),Q;B	8(I)(L*1),G;B	Ty5(SB),J;l	Q,J;W	a3;B(G),H
A	l0+8(FP),J
P	H
B	m+0(FP),H
K	40(H),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:N$32,80(H)
A E,r0+16(FP)
T
a3:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:B	S,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AA	E,E;U	a7

TEXT ·Fn34976(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$24,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;O	E,E;c	a0;B	32(H),H;A	E,G;A$26224340,(H)(G*1)
A	l0+8(FP),J
F	4(J),I;B(I)(H*1),I;F	4(E),L;B	I,(H)(L*1);F	12(J),I;B(H)(I*1),I;F	12(E),L;B	I,(H)(L*1);A$26224548,(H)(G*1);F	20(J),G;A(H)(G*1),G;F	20(E),J;A	G,(H)(J*1);a0:
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn34978(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	12(J),G;A(H)(G*1),G;F	8(J),I;A	G,(H)(I*1);F	16(J),L;A(H)(L*1),L;K	L,G;Ac	a0;F	1(G),L;A	L,(H)(I*1);N$20,J;N	G,G;N(H)(J*1),G;A	G,G;k(H)(G*1),H;U	a1;a0:A$65535,H;a1:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn34979(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	16(J),G;A(H)(G*1),G;F	8(J),I;A	G,(H)(I*1);F	12(J),L;A(H)(L*1),L;K	L,G;AF	a0;F-1(G),L;A	L,(H)(I*1);N$20,J;F(G)(G*1),G;F-2(G),G;N(H)(J*1),G;A	G,G;k(H)(G*1),H;U	a1;a0:A$65535,H;a1:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn34982(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;A(G)(H*1),I;F	1(I),L;F	16(J),Q;A(Q)(H*1),Q;K	Q,L;Ac	a0;N$20,J;F(I)(I*1),I;F	2(I),I;N(H)(J*1),I;A	I,J;k(H)(J*1),J;U	a1;a0:A	Q,L;A$65535,J;a1:A	L,(H)(G*1);A	J,E
A E,r0+16(FP)
T

TEXT ·Fn34985(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;A(H)(G*1),I;F	12(J),L;A(H)(L*1),L;K	L,I;AF	a0;F-1(I),L;A	L,(H)(G*1);F	20(J),G;F(I)(I*1),J;F-2(J),J;N(H)(G*1),J;A	J,G;k(H)(G*1),H;U	a1;a0:A$65535,H;a1:k	H,E
A E,r0+16(FP)
T

TEXT ·Fn35046(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),G;A(G)(H*1),I;O	I,I;c	a0
B	E,m+0(FP)
A	G,44a;A	I,36a;M	J,J;U	a2;a0:
T
a1:N$4,J;a2:F(J)(I*1),L;A	L,L;A(L)(H*1),L;O	L,L;c	a3;A	J,40a;A	L,J;B E,(g);A J,8a;P ·gcasmFwdFn35031(SB)
B	m+0(FP),E
K	40(E),$0;W	a4;B	32(E),H;A	44a,G;A	40a,J;A	36a,I;a3:K	J,$76;W	a1;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),H
K	40(H),$0;W	a4;B	32(H),E;A	44a,H;A$0,(E)(H*1);U	a0;a4:
T

TEXT ·Fn35206(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	H,H;Ac	a0
A	J,l0+8(FP)
B	32(E),G;F	12(J),I;U	a3;a0:B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),H
K	40(H),$0;W	a1
T
a1:
T
a2:AG	H;N$16,I;a3:A	I,L;R(G)(L*1),L;AT$0,L;AH	a4;A	I,36a;A	H,32a;F-8(I),H;A	H,H;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;A	32a,H
A	l0+8(FP),J
A	36a,I;a4:K	H,$1;W	a2;U	a0

TEXT ·Fn35208(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	L,G;q	32(E),G;K(G),$0;AY	a4
B	E,m+0(FP)
O	H,H;c	a1;K	H,$1;c	a0;A$16,(G);U	a4;a0:A	L,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35207(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a2;B	32(G),H;F	8(E),G;A(G)(H*1),E
A E,r0+24(FP)
T
a1:A	L,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35207(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a3;a2:M	E,E
A E,r0+24(FP)
T
a3:B	32(G),H;A	E,G;A(G)(H*1),E
A E,r0+24(FP)
T
a4:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn35289(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
B	32(E),H;F	4(J),G;A(G)(H*1),G;O	G,G;c	a1
A	J,l0+8(FP)
U	a4;a0:
T
a1:B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),H
K	40(H),$0;c	a0;a2:
T
a3:B	32(E),I
A	l0+8(FP),J
A	H,G;B	I,H;a4:F	4(G),I;A(I)(H*1),I;A	I,32a;F	12(G),L;R(H)(L*1),L;O	L,L;c	a5;A	G,36a;A	G,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A	36a,G;a5:A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A	32a,H;O	H,H;W	a3
A	l0+8(FP),J
U	a1

TEXT ·Fn35326(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	4(J),I;A(I)(G*1),I;N$4,I;A(I)(G*1),J;A	J,L;R(G)(L*1),L;O	L,L;W	a0;M	E,E;M	J,J;U	a1;a0:
B	E,m+0(FP)
A	H,l1+12(FP)
A	I,44a;A	J,40a;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;A	40a,J;F(E)(J*1),H;F	1(H),H;A	44a,I;A	H,(G)(I*1)
A	l1+12(FP),H
a1:O	H,H;c	a2;A	H,H;A	E,(G)(H*1);a2:A	J,E
A E,r0+24(FP)
T

TEXT ·Fn35445(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),G;A(G)(H*1),G;F	48(J),I;w(H)(I*1),G;O	G,G;W	a2;F	44(J),G;A(G)(H*1),G;O	G,G;c	a2;F	4(G),I;A(H)(I*1),H;O	H,H;c	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn35875(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H
A	l0+8(FP),G
N$36,G;A(G)(H*1),J;O	J,J;c	a2;A	G,36a;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:
T
a1:B	32(H),E;A	36a,H;B$0,(E)(H*1);a2:
T

TEXT ·Fn35466(SB),$48-12
D
B m+0(FP),E
B	32(E),H;B	·_consts+2416(SB),G;A(H)(G*1),G;O	G,G;c	a0
B	E,m+0(FP)
A	G,36a;A	G,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn35230(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;A	36a,G;N$4,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	36a,J;B E,(g);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),H;a0:B	·_consts+2424(SB),G;A$0,(H)(G*1);B	·_consts+2416(SB),G;A$0,(H)(G*1);A$1,E
A E,r0+8(FP)
T
a1:M	E,E
A E,r0+8(FP)
T

TEXT ·Fn35523(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),I;A	I,36a;F-16(I),L;A	L,80(E);F	4(J),Q;Aa$2,(G)(Q*1);A	J,Q;A$26254004,(G)(Q*1);A	H,Q;B(G)(Q*1),Q;N$-8,I;B	Q,(G)(I*1);A	L,I;B	Q,(G)(I*1);A	L,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35524(SB)
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:A	36a,E;A	E,80(G)
T

TEXT ·Fn35527(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn35515(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:
A E,r0+16(FP)
T

TEXT ·Fn35530(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(H),I;A(I)(G*1),I;F	4(H),L;q	G,L;AP(L),L;A	L,Q;f$5,L;O	Q,Q;Ad	I,L;K	J,L;AH	a1;F	16(H),I;A(I)(G*1),I;AT$1,Q;AH	a0;F	6(H),I;a0:F(I)(J*2),H;A	H,H;k(G)(H*1),H;U	a2;a1:A$65535,H;a2:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn35537(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	8(J),I;A(I)(G*1),I;F	4(J),L;q	G,L;AP(L),L;A	L,Q;f$5,L;O	Q,Q;Ad	I,L;K	H,L;AH	a1;F	16(J),I;A(I)(G*1),I;AT$1,Q;AH	a0;F	6(J),I;a0:F(I)(H*2),H;A	H,H;k(G)(H*1),H;U	a2;a1:A$65535,H;a2:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn3555(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	120(J),G;INCQ(H)(G*1);F	104(J),G;R(H)(G*1),I;O	I,I;c	a0
A	J,l0+8(FP)
A	G,36a;N$96,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;A	36a,G;A$0,(H)(G*1)
A	l0+8(FP),J
a0:F	112(J),G;A(H)(G*1),J;O	J,J;c	a1;A	G,36a;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),E;A	36a,H;A$0,(E)(H*1);a1:
T
a2:
T

TEXT ·Fn35571(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A(H)(G*1),G;O	G,G;c	a3;F	16(G),I;F	4(G),L;q	H,L;AP(L),E;A(I)(H*1),I;AT$1,E;AH	a0;F	6(G),I;a0:N$8,G;A(G)(H*1),G;A	E,L;f$5,L;O	E,E;Ad	G,L;O	I,I;W	a1;M	E,E;U	a4;a1:B	H,32a;A	L,24a;A	I,28a;F-32(L),E;A$32,J;A E,(g);A J,4a;P Hp233(SB);C 8a,E;A	24a,H;O	H,H;Ac	a2;A	28a,I;B	32a,G;A	I,J;M	L,L;U	a5;a2:M	E,E;U	a4;a3:M	E,E
A E,r0+16(FP)
T
a4:K	E,$1;A$1,H;CMOVLLS	H,E
A E,r0+16(FP)
T
a5:A	I,Q;k(G)(Q*1),Q;F(L)(L*8),X;F(L)(X*4),L;N	Q,L;F(I)(E*2),I;F	2(I),I;F(J)(H*2),Q;K	Q,I;AN	a5;A	L,E;U	a4

TEXT ·Fn35624(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);F-1568(H),G;K	G,$684;AH	a0;A$25991328,G;A$-1568,J;U	a2;a0:F-68288(H),G;K	G,$1031;AC	a1;M	H,H;U	a3;a1:A$25992016,G;A$-68288,J;a2:B	32(E),I;N	G,H;N	J,H;A	H,H;R(I)(H*1),H;a3:A	H,E
A E,r0+24(FP)
T

TEXT ·Fn35644(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;c	ae;B	32(E),G;A	L,I;A(G)(I*1),L;O	L,L;Ac	a0;M	Q,Q;U	af;a0:O	J,J;c	ac;F	4(J),L;F	88(J),Q;A(Q)(G*1),Q;A	Q,X;j$-268435456,Q;A(L)(G*1),L;K	Q,$1610612736;W	a6;j$268435455,X;F	48(L),Q;A(Q)(G*1),Q;K	Q,X;Ac	a1;N$44,L;F(X)(X*1),Q;N(G)(L*1),Q;U	a2;a1:N$28,L;n	Q,X;F(X)(X*1),Q;N(G)(L*1),Q;a2:A	Q,L;k(L)(G*1),L;A	L,X;j$64512,L;K	L,$56320;W	a5;K	X,$57326;AN	a3;N$2,Q;j$1023,X;U	aa;a3:K	X,$57342;AN	a4;F	2(Q),J;k(G)(J*1),J;s$16,X;w	J,X;N$4,Q;N$537985024,X;U	aa;a4:F	4(Q),J;k(J)(G*1),X;F	2(Q),J;k(G)(J*1),J;s$16,J;N$6,Q;w	J,X;U	aa;a5:
B	E,m+0(FP)
A	H,l1+12(FP)
B	I,48a;A	Q,44a;A	Q,J;B E,(g);A J,8a;P ·gcasmFwdFn35766(SB);C 16a,E
B	m+0(FP),H
B	32(H),G
A	l1+12(FP),H
B	48a,I;A	44a,Q;A	E,X;U	aa;a6:K	X,$268435455;AC	a7;M	Q,Q;M	X,X;U	aa;a7:O	X,X;c	a8;F	24(L),J;A(J)(G*1),J;F(J)(X*4),J;U	a9;a8:A$26272368,J;a9:A	J,L;A(L)(G*1),X;F	4(J),Q;aa:O	H,H;c	ab;A	H,H;A	X,(G)(H*1);ab:O	Q,Q;W	af;A$17,E;U	ad;ac:A$1,E;ad:A	E,(G)(I*1);ae:M	Q,Q;af:A	Q,E
A E,r0+24(FP)
T

TEXT ·Fn3573(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E
A	l1+12(FP),I
A$1,J;U	a3;a2:A	44a,E;F-4(E),J;q	H,J;C(J),J
A	l1+12(FP),I
A	I,L;B	J,(H)(L*1);A$4,J;a3:N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn35774(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;Ac	a0;B	32(E),E;U	a2;a0:
T
a1:N$2,J;N$2,H;AG	L;a2:A	H,G;k(E)(G*1),G;A	J,I;Aa	G,(E)(I*1);O	G,G;c	a0;K	L,$1;AN	a1;U	a0

TEXT ·Fn35777(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;Ac	a0;B	32(E),G;A	J,E;U	a3;a0:M	E,E;a1:
A E,r0+24(FP)
T
a2:N$2,H;a3:A	J,I;k(I)(G*1),I;A	H,Q;k(Q)(G*1),Q;n	Q,I;O	I,I;W	a4;N$2,J;F(E)(L*2),I;K	I,J;AN	a2;U	a0;a4:A	I,E;U	a1

TEXT ·Fn3579(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),J;K	E,$-1;W	a2;A	44a,E
A	l1+12(FP),H
A$1,I;U	au;a2:A	44a,E;F-4(E),I;A(I)(J*1),I;K	I,$55295;AN	a3;A	I,L;f$4,I;j$268435454,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(J*1),I;j$31,L;F(L)(I*4),I;U	a8;a3:K	I,$65535;AN	a6;K	I,$56320;AH	a4;A$640,H;U	a5;a4:M	H,H;a5:A	I,L;f$4,I;j$268435454,I;F(H)(I*1),Q;B	·_consts+304(SB),X;N	X,Q;k(Q)(J*1),Q;j$31,L;F(L)(Q*4),I;U	a8;a6:K	I,$1114111;AC	a7;A$4756,I;U	a8;a7:A	I,L;f$10,I;j$4194302,I;B	·_consts+296(SB),Q;N	I,Q;k(Q)(J*1),Q;A	L,X;f$4,L;j$126,L;F(L)(Q*2),L;B	·_consts+304(SB),Q;N	Q,L;k(L)(J*1),L;j$31,X;F(X)(L*4),I;a8:B	·_consts+304(SB),L;F(L)(I*2),I;A	I,I;k(J)(I*1),I;A	I,L;f$6,I;O	I,I;W	a9;v	·gcf64_c19d6f3454000000(SB),X0;U	at;a9:K	L,$703;AN	aa;F-1(I),H;A	H,H;Af	X0,X0;An	H,X0;U	at;aa:K	L,$1343;AN	ab;F-11(I),H;A	H,H;Af	X0,X0;An	H,X0;U	at;ab:K	L,$11263;AN	ac;F-21(I),H;A	H,H;Af	X0,X0;An	H,X0;U	at;ac:K	L,$30719;AN	ad;f$10,L;F-12(L),H;j$15,I;u	I;Af	X0,X0;Am	H,X0;A	I,H;Af	X1,X1;An	H,X1;DIVSD	X1,X0;U	at;ad:K	L,$49151;AN	ap;f$11,L;F-14(L),H;j$31,I;A	H,H;Af	X0,X0;An	H,X0;K	I,$2;AH	ae;F	2(I),H;U	am;ae:v	·gcf64_40c3880000000000(SB),X1;Ak	X1,X0;K	I,$6;AH	af;F-2(I),H;U	am;af:Ak	X1,X0;K	I,$10;AH	ag;F-6(I),H;U	am;ag:Ak	X1,X0;K	I,$14;AH	ah;F-10(I),H;U	am;ah:Ak	X1,X0;K	I,$18;AH	ai;F-14(I),H;U	am;ai:Ak	X1,X0;K	I,$22;AH	aj;F-18(I),H;U	am;aj:Ak	X1,X0;K	I,$26;AH	ak;F-22(I),H;U	am;ak:Ak	X1,X0;K	I,$30;AH	al;F-26(I),H;U	am;al:Ak	X1,X0;F-30(I),H;am:K	H,$1;W	an;v	·gcf64_4024000000000000(SB),X1;Ak	X1,X0;U	at;an:K	H,$2;W	ao;v	·gcf64_4059000000000000(SB),X1;Ak	X1,X0;U	at;ao:K	H,$3;W	at;v	·gcf64_408f400000000000(SB),X1;Ak	X1,X0;U	at;ap:K	L,$51455;AN	aq;A	L,H;f$4,L;j$12,L;B	·_consts+312(SB),I;N	L,I;A(J)(I*1),I;f$8,H;N$-191,H;AM	H,I;A	I,H;Af	X0,X0;An	H,X0;U	at;aq:K	L,$52991;AN	ar;F(I)(I*1),L;j$6,L;w$1,L;N$-804,I;f$2,I;C	I,H;A$20,I;s	H,I;A	L,L;Af	X0,X0;An	L,X0;A	I,I;Af	X1,X1;An	I,X1;DIVSD	X1,X0;U	at;ar:K	L,$54015;AC	as;v	·gcf64_c19d6f3454000000(SB),X0;U	at;as:F(I)(I*1),L;j$6,L;w$1,L;N$-828,I;f$2,I;C	I,H;A$32,I;s	H,I;A	L,L;Af	X0,X0;An	L,X0;A	I,I;Af	X1,X1;An	I,X1;DIVSD	X1,X0;at:
A	l1+12(FP),H
A	H,I;v	X0,(J)(I*1);A$5,I;au:N$8,H;A	I,(J)(H*1);A	E,80(G)
T

TEXT ·Fn3582(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),I;K	E,$-1;W	a2;A$1,E;U	a3;a2:A	44a,L;N$-4,L;A(I)(L*1),H
A	l1+12(FP),I
A	I,I;B	I,48a;A	H,I;f$4,I;K	H,$1114112;As	I,H;B	G,E;A$26081620,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35193(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;C	E,L;B	48a,Q;B	L,(I)(Q*1);A$4,E;a3:
A	l1+12(FP),H
N$8,H;A	E,(I)(H*1);A	44a,E;A	E,80(G)
T

TEXT ·Fn35829(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	72(J),L;A(L)(I*1),J;O	J,J;c	a2;A	J,Q;A(Q)(I*1),Q;N$4,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a4;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),I;l	X,I;W	a3
B	E,m+0(FP)
A	L,28a;B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),I;B	H,E;A	28a,L;U	a2;a1:
T
a2:A$0,(I)(L*1);N$32,80(E)
T
a3:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn35846(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	48(J),G;R(H)(G*1),G;O	G,G;c	a0;F	40(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H
A	l0+8(FP),J
a0:F	52(J),G;A(G)(H*1),I;O	I,I;c	a1;A	G,36a;B	·_consts+2432(SB),G;N	I,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),H;A	36a,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;W	a2
A	l0+8(FP),J
a1:B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn35891(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	80(E),Q;F-16(Q),Y;A	Y,80(E);F-4(Q),Y;A	H,(G)(Y*1);A	L,Y;A(G)(Y*1),Y;O	Y,Y;AY	a0
B	E,m+0(FP)
A	Q,84a;F	12(J),Y;A(Y)(G*1),Y;F	4(J),V;A(V)(G*1),H;N$-4,Q;A	Y,J;A$23081,I;M	X,X;A	L,S;A$4,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;A S,32a;P ·gcasmFwdFn34868(SB)
B	m+0(FP),G
K	40(G),$0;W	a1;B	G,E;A	84a,Q;a0:A	Q,80(E)
T
a1:
T

TEXT ·Fn35894(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;F	4(J),G;B$0,(H)(G*1);F	12(J),G;B$0,(H)(G*1);A	J,G;A$26276456,(H)(G*1);A$32,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),H
A	l0+8(FP),G
F	16(G),J;A	E,(H)(J*1);O	E,E;W	a0
A	l1+12(FP),J
A	J,J;A$7,(H)(J*1);A	G,E
A E,r0+16(FP)
T
a0:F	8(G),J;A$8,(H)(J*1);A	G,E
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn35904(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;F	4(J),G;B$0,(H)(G*1);F	12(J),G;B$0,(H)(G*1);A	J,G;A$26276508,(H)(G*1);A$64,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),H
A	l0+8(FP),G
F	16(G),J;A	E,(H)(J*1);O	E,E;W	a0
A	l1+12(FP),E
A	E,E;A$7,(H)(E*1)
T
a0:F	8(G),E;A$8,(H)(E*1)
T
a1:
T

TEXT ·Fn3600(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E;A$1,J;U	a9;a2:A	44a,E;F-4(E),J;A(J)(H*1),J;K	J,$55295;AN	a3;A	J,I;f$4,J;j$268435454,J;B	·_consts+328(SB),L;N	L,J;k(J)(H*1),J;j$31,I;F(I)(J*4),J;U	a8;a3:K	J,$65535;AN	a6;K	J,$56320;AH	a4;A$640,I;U	a5;a4:M	I,I;a5:A	J,L;f$4,J;j$268435454,J;N	J,I;B	·_consts+328(SB),Q;N	Q,I;k(I)(H*1),I;j$31,L;F(L)(I*4),J;U	a8;a6:K	J,$1114111;AC	a7;A$6052,J;U	a8;a7:A	J,I;f$10,J;j$4194302,J;B	·_consts+320(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),I;B	·_consts+328(SB),L;N	L,I;k(I)(H*1),I;j$31,Q;F(Q)(I*4),J;a8:B	·_consts+328(SB),I;F(I)(J*2),J;A	J,J;k(H)(J*1),J;B	·_consts+336(SB),I;F(I)(J*4),J;A	J,J;A(H)(J*1),J;O$1,J;A$2,J;A$3,I;r	I,J;a9:
A	l1+12(FP),I
N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn36002(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a0
B	E,m+0(FP)
B	32(E),G;A	J,I;A(I)(G*1),G;O	G,G;c	a1
A	J,l0+8(FP)
F	4(J),I;U	a4;a0:
T
a1:M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn36083(SB)
B	m+0(FP),G
K	40(G),$0;c	a0;a2:
T
a3:N$4,I;a4:A	I,36a;A	G,J;M	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn36083(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),G;A	36a,I;A	I,L;A(L)(G*1),G;O	G,G;W	a3
A	l0+8(FP),J
U	a1

TEXT ·Fn3601(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E;A$1,J;U	a9;a2:A	44a,E;F-4(E),J;A(H)(J*1),J;K	J,$55295;AN	a3;A	J,I;f$4,J;j$268435454,J;B	·_consts+304(SB),L;N	L,J;k(J)(H*1),J;j$31,I;F(I)(J*4),J;U	a8;a3:K	J,$65535;AN	a6;K	J,$56320;AH	a4;A$640,I;U	a5;a4:M	I,I;a5:A	J,L;f$4,J;j$268435454,J;N	J,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(H*1),I;j$31,L;F(L)(I*4),J;U	a8;a6:K	J,$1114111;AC	a7;A$4756,J;U	a8;a7:A	J,I;f$10,J;j$4194302,J;B	·_consts+296(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),I;B	·_consts+304(SB),L;N	L,I;k(I)(H*1),I;j$31,Q;F(Q)(I*4),J;a8:B	·_consts+304(SB),I;F(I)(J*2),J;A	J,J;k(J)(H*1),J;j$31,J;K	J,$2;A$2,J;A$3,I;Ag	I,J;a9:
A	l1+12(FP),I
N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn3604(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E;A$1,J;U	a9;a2:A	44a,E;F-4(E),J;A(H)(J*1),J;K	J,$55295;AN	a3;A	J,I;f$4,J;j$268435454,J;B	·_consts+304(SB),L;N	L,J;k(J)(H*1),J;j$31,I;F(I)(J*4),J;U	a8;a3:K	J,$65535;AN	a6;K	J,$56320;AH	a4;A$640,I;U	a5;a4:M	I,I;a5:A	J,L;f$4,J;j$268435454,J;N	J,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(H*1),I;j$31,L;F(L)(I*4),J;U	a8;a6:K	J,$1114111;AC	a7;A$4756,J;U	a8;a7:A	J,I;f$10,J;j$4194302,J;B	·_consts+296(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),I;B	·_consts+304(SB),L;N	L,I;k(I)(H*1),I;j$31,Q;F(Q)(I*4),J;a8:B	·_consts+304(SB),I;F(I)(J*2),J;A	J,J;k(J)(H*1),J;j$31,J;K	J,$9;A$2,J;A$3,I;Ag	I,J;a9:
A	l1+12(FP),I
N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn36055(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a0;B	32(E),G;F(H)(J*1),I;F	12(I),I;A	I,I;R(I)(G*1),I;O	I,I;c	a2;U	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:A	J,E
A E,r0+16(FP)
T
a2:F(J)(H*4),J;F	4(J),J;A	J,J;A(G)(J*1),J;F(J)(H*1),I;F	12(I),I;A	I,I;R(I)(G*1),I;O	I,I;c	a2;U	a1

TEXT ·Fn3607(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E;A$1,J;U	ac;a2:A	44a,E;F-4(E),J;A(H)(J*1),J;F-97(J),I;F-65(J),L;K	I,$-26;BJ	SIB;R	SIB,I;K	L,$37;BM	DIB;R	DIB,L;O	L,I;c	a3;A$1,J;U	ab;a3:F-65345(J),I;F-65313(J),L;K	I,$-26;BJ	SIB;R	SIB,I;K	L,$37;BM	DIB;R	DIB,L;O	L,I;c	a4;A$1,J;U	ab;a4:K	J,$55295;AN	a5;A	J,I;f$4,J;j$268435454,J;B	·_consts+304(SB),L;N	L,J;k(J)(H*1),J;j$31,I;F(I)(J*4),J;U	aa;a5:K	J,$65535;AN	a8;K	J,$56320;AH	a6;A$640,I;U	a7;a6:M	I,I;a7:A	J,L;f$4,J;j$268435454,J;N	J,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(H*1),I;j$31,L;F(L)(I*4),J;U	aa;a8:K	J,$1114111;AC	a9;A$4756,J;U	aa;a9:A	J,I;f$10,J;j$4194302,J;B	·_consts+296(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),I;B	·_consts+304(SB),L;N	L,I;k(I)(H*1),I;j$31,Q;F(Q)(I*4),J;aa:B	·_consts+304(SB),I;F(I)(J*2),J;A	J,J;k(J)(H*1),J;j$31,J;K	J,$9;AV	BL;R	BL,J;ab:O	J,J;A$2,J;A$3,I;r	I,J;ac:
A	l1+12(FP),I
N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn36094(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a2
A	J,l0+8(FP)
O	H,H;W	a0;A$8,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;O	E,E;c	a1
A	l0+8(FP),J
A	E,H
B	m+0(FP),E
a0:A	H,44a;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),H;A	44a,G;A	G,I;A	E,(H)(I*1);N$4,G
A	l0+8(FP),I
A	I,(H)(G*1)
T
a1:
B	m+0(FP),E
B E,(g);P ·gcasmFwdFn36077(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a3;B	32(H),H;A	E,E;A$2,(H)(E*1)
T
a2:B E,(g);P ·gcasmFwdFn36077(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;c	a4;a3:
T
a4:B	32(H),H;A	E,E;A$1,(H)(E*1)
T

TEXT ·Fn36097(SB),$48-12
D
B m+0(FP),E
t	AL,(E);A$24,J;B E,(g);A J,8a;P ·gcasmFwdFn36088(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;O	E,E;c	a0;B	32(H),H;A	E,G;A$3,(H)(G*1);F	8(E),G;B$-4294967296,J;B	J,(H)(G*1);B	·_consts+2440(SB),G;A(H)(G*1),G;F	4(E),J;A	G,(H)(J*1);F	20(E),G;R(H)(G*1),J;j$252,J;AB	BL,(H)(G*1);a0:
A E,r0+8(FP)
T
a1:M	E,E
A E,r0+8(FP)
T

TEXT ·Fn3610(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E;A$1,J;U	ab;a2:A	44a,E;F-4(E),J;A(H)(J*1),J;K	J,$159;AN	a3;K	J,$9;AV	SIB;R	SIB,I;K	J,$32;AV	BL;R	BL,J;w	J,I;U	aa;a3:K	J,$55295;AN	a4;A	J,I;f$4,J;j$268435454,J;B	·_consts+304(SB),L;N	L,J;k(J)(H*1),J;j$31,I;F(I)(J*4),J;U	a9;a4:K	J,$65535;AN	a7;K	J,$56320;AH	a5;A$640,I;U	a6;a5:M	I,I;a6:A	J,L;f$4,J;j$268435454,J;N	J,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(H*1),I;j$31,L;F(L)(I*4),J;U	a9;a7:K	J,$1114111;AC	a8;A$4756,J;U	a9;a8:A	J,I;f$10,J;j$4194302,J;B	·_consts+296(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),I;B	·_consts+304(SB),L;N	L,I;k(I)(H*1),I;j$31,Q;F(Q)(I*4),J;a9:B	·_consts+304(SB),L;F(L)(J*2),J;A	J,J;k(J)(H*1),J;j$31,J;K	J,$12;AV	BL;R	BL,I;aa:O	I,I;A$2,J;A$3,I;r	I,J;ab:
A	l1+12(FP),I
N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn36116(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(X),Q;A	Q,80(E);F	16(J),Q;A(Q)(I*1),J;O	J,J;W	a1;M	H,H;U	a2;a1:F	8(J),Q;A(I)(Q*1),Q;N$8,Q;q	Q,I;C(I),I;B	64(E),Q;l	Q,I;AC	a5;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty2(SB),I;l	X,I;W	a4
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;W	a3;A	E,H;B	I,E;a2:N$32,80(E);A	H,E
A E,r0+24(FP)
T
a3:M	E,E
A E,r0+24(FP)
T
a4:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn3612(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),J;K	E,$-1;W	a2;A	44a,E;A$1,H;U	ac;a2:A	44a,E;F-4(E),I;A(J)(I*1),I;K	I,$55295;AN	a3;A	I,L;f$4,I;j$268435454,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(J*1),I;A	L,Q;j$31,L;F(L)(I*4),I;A	Q,X;U	a8;a3:K	I,$65535;AN	a6;K	I,$56320;AH	a4;A$640,H;U	a5;a4:M	H,H;a5:A	I,L;f$4,I;j$268435454,I;F(H)(I*1),Q;B	·_consts+304(SB),X;N	X,Q;k(Q)(J*1),Q;A	L,X;j$31,L;F(L)(Q*4),I;U	a8;a6:K	I,$1114111;AC	a7;A	I,X;A$4756,I;U	a8;a7:A	I,L;f$10,I;j$4194302,I;B	·_consts+296(SB),Q;N	I,Q;k(Q)(J*1),Q;A	L,X;f$4,L;j$126,L;F(L)(Q*2),L;B	·_consts+304(SB),Q;N	Q,L;k(L)(J*1),L;A	X,Q;j$31,X;F(X)(L*4),I;A	Q,X;a8:B	·_consts+304(SB),L;F(L)(I*2),I;A	I,I;k(I)(J*1),I;C	I,H;A$1,I;s	H,I;O$28672,I;c	a9;A$1,L;U	ab;a9:K	X,$159;Ac	aa;M	L,L;U	ab;aa:A	X,H;j$-4,X;F-9(H),I;K	X,$28;AV	DIB;R	DIB,L;K	H,$133;AV	CL;R	CL,H;w	H,L;K	I,$5;BJ	CL;R	CL,H;w	H,L;ab:O	L,L;A$2,H;A$3,I;r	I,H;ac:
A	l1+12(FP),I
N$8,I;A	H,(J)(I*1);A	E,80(G)
T

TEXT ·Fn3613(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),J;K	E,$-1;W	a2;A	44a,E;A$1,I;U	a9;a2:A	44a,E;F-4(E),I;A(J)(I*1),I;K	I,$55295;AN	a3;A	I,L;f$4,I;j$268435454,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(J*1),I;j$31,L;F(L)(I*4),I;U	a8;a3:K	I,$65535;AN	a6;K	I,$56320;AH	a4;A$640,H;U	a5;a4:M	H,H;a5:A	I,L;f$4,I;j$268435454,I;F(H)(I*1),Q;B	·_consts+304(SB),X;N	X,Q;k(Q)(J*1),Q;j$31,L;F(L)(Q*4),I;U	a8;a6:K	I,$1114111;AC	a7;A$4756,I;U	a8;a7:A	I,L;f$10,I;j$4194302,I;B	·_consts+296(SB),Q;N	I,Q;k(Q)(J*1),Q;A	L,X;f$4,L;j$126,L;F(L)(Q*2),L;B	·_consts+304(SB),Q;N	Q,L;k(L)(J*1),L;j$31,X;F(X)(L*4),I;a8:B	·_consts+304(SB),L;F(L)(I*2),I;A	I,I;k(I)(J*1),I;C	I,H;A$28672,I;f	H,I;O$1,I;A$2,I;A$3,L;r	L,I;a9:
A	l1+12(FP),H
N$8,H;A	I,(J)(H*1);A	E,80(G)
T

TEXT ·Fn3614(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),J;K	E,$-1;W	a2;A	44a,E;A$1,H;U	ad;a2:A	44a,E;F-4(E),I;A(J)(I*1),I;K	I,$55295;AN	a3;A	I,L;f$4,I;j$268435454,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(J*1),I;A	L,Q;j$31,L;F(L)(I*4),I;A	Q,X;U	a8;a3:K	I,$65535;AN	a6;K	I,$56320;AH	a4;A$640,H;U	a5;a4:M	H,H;a5:A	I,L;f$4,I;j$268435454,I;F(H)(I*1),Q;B	·_consts+304(SB),X;N	X,Q;k(Q)(J*1),Q;A	L,X;j$31,L;F(L)(Q*4),I;U	a8;a6:K	I,$1114111;AC	a7;A	I,X;A$4756,I;U	a8;a7:A	I,L;f$10,I;j$4194302,I;B	·_consts+296(SB),Q;N	I,Q;k(Q)(J*1),Q;A	L,X;f$4,L;j$126,L;F(L)(Q*2),L;B	·_consts+304(SB),Q;N	Q,L;k(L)(J*1),L;A	X,Q;j$31,X;F(X)(L*4),I;A	Q,X;a8:B	·_consts+304(SB),L;F(L)(I*2),I;A	I,I;k(I)(J*1),I;C	I,H;A$1,I;s	H,I;O$28672,I;c	aa;K	X,$160;c	a9;K	X,$8239;c	a9;K	X,$8199;c	a9;A$1,H;U	ac;a9:M	H,H;U	ac;aa:F-9(X),H;K	H,$22;AC	ab;M	H,H;U	ac;ab:F-28(X),H;K	H,$-14;BJ	CL;R	CL,H;ac:O	H,H;A$2,H;A$3,I;r	I,H;ad:
A	l1+12(FP),I
N$8,I;A	H,(J)(I*1);A	E,80(G)
T

TEXT ·Fn36180(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	388(J),G;A(H)(G*1),H;O	H,H;W	a0
B	E,m+0(FP)
A	G,44a;A$24,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;O	E,E;c	a1
B	m+0(FP),G
B	32(G),G;F	16(E),J;B$0,(G)(J*1);F	8(E),J;B$0,(G)(J*1);A	E,J;B$0,(G)(J*1);A	44a,J;A	E,(G)(J*1);A	E,H;a0:A	H,E
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn3619(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E;A$1,J;U	a9;a2:A	44a,E;F-4(E),J;A(H)(J*1),J;K	J,$55295;AN	a3;A	J,I;f$4,J;j$268435454,J;B	·_consts+352(SB),L;N	L,J;k(J)(H*1),J;j$31,I;F(I)(J*4),J;U	a8;a3:K	J,$65535;AN	a6;K	J,$56320;AH	a4;A$640,I;U	a5;a4:M	I,I;a5:A	J,L;f$4,J;j$268435454,J;N	J,I;B	·_consts+352(SB),Q;N	Q,I;k(I)(H*1),I;j$31,L;F(L)(I*4),J;U	a8;a6:K	J,$1114111;AC	a7;A$3796,J;U	a8;a7:A	J,I;f$10,J;j$4194302,J;B	·_consts+344(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),I;B	·_consts+352(SB),L;N	L,I;k(I)(H*1),I;j$31,Q;F(Q)(I*4),J;a8:B	·_consts+352(SB),I;F(I)(J*2),J;A	J,J;k(J)(H*1),J;f$12,J;O$1,J;A$2,J;A$3,I;r	I,J;a9:
A	l1+12(FP),I
N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn3620(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),I;K	E,$-1;W	a2;A$1,L;U	a3;a2:A	44a,L;N$-4,L;A(I)(L*1),J;B	G,E;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn34921(SB);C 16a,E;f$24,E
B	m+0(FP),G
B	32(G),I;O$1,E;A$2,L;A$3,Q;r	Q,L;a3:
A	l1+12(FP),E
N$8,E;A	L,(I)(E*1);A	44a,E;A	E,80(G)
T

TEXT ·Fn3621(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),I;K	E,$-1;W	a2;A$1,L;U	a3;a2:A	44a,L;N$-4,L;A(I)(L*1),J;B	G,E;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn34921(SB);C 16a,E;f$25,E
B	m+0(FP),G
B	32(G),I;O$1,E;A$2,L;A$3,Q;r	Q,L;a3:
A	l1+12(FP),E
N$8,E;A	L,(I)(E*1);A	44a,E;A	E,80(G)
T

TEXT ·Fn3625(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E
A	l1+12(FP),I
A$1,J;U	a9;a2:A	44a,E;F-4(E),J;A(H)(J*1),J;K	J,$55295;AN	a3;A	J,I;f$4,J;j$268435454,J;B	·_consts+352(SB),L;N	L,J;k(J)(H*1),J;j$31,I;F(I)(J*4),J;U	a8;a3:K	J,$65535;AN	a6;K	J,$56320;AH	a4;A$640,I;U	a5;a4:M	I,I;a5:A	J,L;f$4,J;j$268435454,J;N	J,I;B	·_consts+352(SB),Q;N	Q,I;k(I)(H*1),I;j$31,L;F(L)(I*4),J;U	a8;a6:K	J,$1114111;AC	a7;A$3796,J;U	a8;a7:A	J,I;f$10,J;j$4194302,J;B	·_consts+344(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),I;B	·_consts+352(SB),L;N	L,I;k(I)(H*1),I;j$31,Q;F(Q)(I*4),J;a8:B	·_consts+352(SB),I;F(I)(J*2),J;A	J,J;k(H)(J*1),J
A	l1+12(FP),I
A	I,L;j$31,J;B	J,(H)(L*1);A$4,J;a9:N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn36258(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),I;O$65280,H;c	a0;A	H,Q;f$8,H;A	L,X;AB	CL,(I)(X*1);F	1(L),X;U	a1;a0:A	H,Q;A	L,X;a1:A	X,S;AB	R8B,(I)(S*1);A	J,Q;q	Q,I;C(I),I;B	64(E),Q;n	L,X;l	Q,I;AC	a4;B	56(E),Q;y$4,I;B(Q)(I*1),S;B	8(Q)(I*1),G;B	Ty5(SB),J;l	S,J;W	a3
B	E,m+0(FP)
A	X,28a;B(G),H;A	L,J;P	H
B	m+0(FP),H
K	40(H),$0;c	a2;M	E,E
A E,r0+24(FP)
T
a2:A	28a,H;u	H;K	E,H;A$-400,G;r	G,H;A	H,E
A E,r0+24(FP)
T
a3:B	S,E;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);AA	E,E

TEXT ·Fn3626(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E
A	l1+12(FP),I
A$1,J;U	a9;a2:A	44a,E;F-4(E),J;A(H)(J*1),J;K	J,$55295;AN	a3;A	J,I;f$4,J;j$268435454,J;B	·_consts+304(SB),L;N	L,J;k(J)(H*1),J;j$31,I;F(I)(J*4),J;U	a8;a3:K	J,$65535;AN	a6;K	J,$56320;AH	a4;A$640,I;U	a5;a4:M	I,I;a5:A	J,L;f$4,J;j$268435454,J;N	J,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(H*1),I;j$31,L;F(L)(I*4),J;U	a8;a6:K	J,$1114111;AC	a7;A$4756,J;U	a8;a7:A	J,I;f$10,J;j$4194302,J;B	·_consts+296(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),I;B	·_consts+304(SB),L;N	L,I;k(I)(H*1),I;j$31,Q;F(Q)(I*4),J;a8:B	·_consts+304(SB),I;F(I)(J*2),J;A	J,J;k(H)(J*1),J
A	l1+12(FP),I
A	I,L;j$31,J;B	J,(H)(L*1);A$4,J;a9:N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn36263(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;Ac	a0;B	32(E),G;U	a3;a0:M	E,E;a1:
A E,r0+24(FP)
T
a2:AG	L;N$4,J;N$4,H;a3:A	J,I;A(G)(I*1),I;A	H,Q;A(G)(Q*1),Q;K	Q,I;W	a4;K	L,$1;W	a2;M	E,E;U	a1;a4:A$-1,E;U	a1

TEXT ·Fn3627(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),H;K	E,$-1;W	a0
A	l1+12(FP),J
A$1,E;B	H,I;B	G,H;B	I,G;U	a3;a0:A	44a,I;N$-4,I;A(H)(I*1),J;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn34501(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:B	32(H),G
A	l1+12(FP),J
A	J,I;A	E,E;B	E,(G)(I*1);A$4,E;a3:N$8,J;A	E,(G)(J*1);A	44a,E;A	E,80(H)
T

TEXT ·Fn3628(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;N$-16,H;A	H,80(E);M	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A	44a,H;N$-4,H
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:
T
a1:B	32(G),H;K	E,$-1;W	a2;A	44a,E
A	l1+12(FP),I
A$1,J;U	ab;a2:A	44a,E;F-4(E),J;A(H)(J*1),J;K	J,$55295;AN	a3;A	J,I;f$4,J;j$268435454,J;B	·_consts+304(SB),L;N	L,J;k(J)(H*1),J;j$31,I;F(I)(J*4),J;U	a8;a3:K	J,$65535;AN	a6;K	J,$56320;AH	a4;A$640,I;U	a5;a4:M	I,I;a5:A	J,L;f$4,J;j$268435454,J;N	J,I;B	·_consts+304(SB),Q;N	Q,I;k(I)(H*1),I;j$31,L;F(L)(I*4),J;U	a8;a6:K	J,$1114111;AC	a7;A$4756,J;U	a8;a7:A	J,I;f$10,J;j$4194302,J;B	·_consts+296(SB),L;N	J,L;k(L)(H*1),L;A	I,Q;f$4,I;j$126,I;F(I)(L*2),I;B	·_consts+304(SB),L;N	L,I;k(I)(H*1),I;j$31,Q;F(Q)(I*4),J;a8:B	·_consts+304(SB),I;F(I)(J*2),J;A	J,J;k(H)(J*1),J;K	J,$704;AJ	a9;A$-1,J;U	aa;a9:f$6,J;AG	J;aa:
A	l1+12(FP),I
A	I,L;C	J,J;B	J,(H)(L*1);A$4,J;ab:N$8,I;A	J,(H)(I*1);A	E,80(G)
T

TEXT ·Fn36291(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	H,X;A(G)(X*1),S;q	G,S;AI(S),S;O	S,S;AF	a1
B	E,m+0(FP)
A	I,Q;A	L,I;A	H,L;A	J,H;A$27952760,J;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn36274(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+24(FP)
T
a0:
A E,r0+24(FP)
T
a1:B	·_consts+2448(SB),H;N	S,H;R(G)(H*1),H;A	I,J;AB	CL,(G)(J*1);u(G)(X*1);A$1,E
A E,r0+24(FP)
T

TEXT ·Fn36367(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	H,H;A(G)(H*1),L;R(G)(L*1),L;AT$0,J;AH	a0;AI	DIB,J;O	J,J;At	a1;a0:B	·_consts+2456(SB),Q;N	Q,L;R(G)(L*1),J;a1:A	I,I;AB	BL,(G)(I*1);u(G)(H*1);A$1,E
A E,r0+24(FP)
T

TEXT ·Fn36372(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	H,H;A(G)(H*1),L;R(G)(L*1),L;AT$0,J;AH	a0;AI	DIB,J;O	J,J;At	a1;a0:B	·_consts+2464(SB),Q;N	Q,L;R(G)(L*1),J;a1:A	I,I;AB	BL,(G)(I*1);u(G)(H*1);A$1,E
A E,r0+24(FP)
T

TEXT ·Fn36413(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
K	J,$65535;AC	a0;A$-400,E;U	a4;a0:K	J,$256;AJ	a2;f$8,J;F-161(J),H;K	H,$94;AJ	a1;A$-400,E;U	a4;a1:A$2,E
A E,r0+16(FP)
T
a2:F-255(J),H;K	H,$-94;AJ	a3;A$-400,E;U	a4;a3:A$1,E;a4:
A E,r0+16(FP)
T

TEXT ·Fn36427(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	H,H;A(G)(H*1),L;R(G)(L*1),L;AT$0,J;AH	a0;AI	DIB,J;O	J,J;At	a1;a0:B	·_consts+2472(SB),Q;N	Q,L;R(G)(L*1),J;a1:A	I,I;AB	BL,(G)(I*1);u(G)(H*1);A$1,E
A E,r0+24(FP)
T

TEXT ·Fn36451(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;O	J,J;W	a1;O	H,H;W	a0;M	E,E
A E,r0+16(FP)
T
a0:A	H,H;A$38,(G)(H*1);M	E,E
A E,r0+16(FP)
T
a1:O	H,H;c	a2;A	H,H;A$0,(G)(H*1);a2:F	544(J),H;A(G)(H*1),E;O	E,E;W	a3;M	E,E
A E,r0+16(FP)
T
a3:N$8,E
A E,r0+16(FP)
T

TEXT ·Fn36464(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),G;F-16(G),X;B	32(E),S;A	X,80(E);O	H,H;W	a0;M	H,H;U	a1;a0:
B	E,m+0(FP)
A	G,64a;F-4(G),X;A	X,68a;A$26,(S)(X*1);N$-4,G;A	L,I;A	H,Q;M	H,H;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn36457(SB)
B	m+0(FP),G
K	40(G),$0;W	a2;B	32(G),H;A	68a,J;A(H)(J*1),H;B	G,E;A	64a,G;a1:A	G,80(E);A	H,E
A E,r0+24(FP)
T
a2:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn36483(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(J),I;A(I)(G*1),I;F	4(H),L;A(L)(G*1),L;K	L,I;W	a1;A	J,J;A(J)(G*1),J;A	H,H;A(H)(G*1),H;K	H,J;W	a0;M	H,H;U	a2;a0:A$-1,E;A$1,H;As	H,E
A E,r0+16(FP)
T
a1:A$-1,H;A$1,G;As	G,H;a2:A	H,E
A E,r0+16(FP)
T

TEXT ·Fn36522(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$96,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),H
B	32(H),G
A	l0+8(FP),I
F	4(I),L;A	E,(G)(L*1);O	E,E;W	a0;B	·_consts+1176(SB),E;A$48,(G)(E*1);A	I,(G)
T
a0:A	E,52a;B	G,56a;F	4(E),J;B	H,E;M	H,H;A$92,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	52a,G;A	G,G
A	l0+8(FP),I
B	56a,Q;A	I,(Q)(G*1)
T

TEXT ·Fn36684(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);O	J,J;c	a6
B	E,m+0(FP)
B	32(E),G;F	320(J),S;A(S)(G*1),S;O	S,S;W	a4;K	J,$-884;c	a3;F	884(J),S;A	S,S;A(G)(S*1),Y;K	Y,$26626304;c	a0;F	888(J),S;A$0,(G)(S*1);A	Y,S;AB$0,(G)(S*1);U	a3;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	L,l2+16(FP)
A	I,l3+20(FP)
B	S,72a;A$256,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;B	72a,I;A	E,(G)(I*1);O	E,E;W	a1;A$26626304,(G)(I*1);M	E,E;U	a2;a1:A	E,S;AB$0,(G)(S*1);A$256,E;a2:
A	l0+8(FP),J
F	888(J),S;A$0,(G)(S*1);F	892(J),S;A	E,(G)(S*1);B	H,E
A	l1+12(FP),H
A	l3+20(FP),I
A	l2+16(FP),L
a3:F	896(J),S;A$0,(G)(S*1);a4:F	748(J),S;R(G)(S*1),Q;F	628(J),S;A(S)(G*1),G;K	G,$89999;BK	DL;R	DL,X;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;A X,28a;P ·gcasmFwdFn36685(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a5;M	E,E
A E,r0+24(FP)
T
a5:
A E,r0+24(FP)
T
a6:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn36697(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	804(H),I;A(I)(G*1),L;F	808(H),Q;A(G)(Q*1),Q;K	Q,L;Ac	a0;F	1(L),Q;A	Q,(G)(I*1);N$792,H;A(H)(G*1),H;N	L,H;A	H,H;R(G)(H*1),H;A	J,J;AB	CL,(G)(J*1);M	E,E;U	a1;a0:A$-1,E;a1:
A E,r0+16(FP)
T

TEXT ·Fn36698(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	828(H),I;A(I)(G*1),L;u	L;F	816(H),Q;A(Q)(G*1),X;K	X,L;AH	a0;A	X,S;U	a4;a0:M	E,E;a1:O	E,E;c	a2;A$-1,E;U	a3;a2:N$812,H;A(G)(H*1),H;N(G)(I*1),H;A	H,H;AB	BL,(G)(H*1);u(G)(I*1);M	E,E;a3:
A E,r0+16(FP)
T
a4:N	X,X;O	X,X;Ac	a5;K	L,X;AN	a4;a5:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	I,60a;A	Q,56a;K	L,X;AN	a8;O	X,X;Ac	a8;A	L,48a;A	X,44a;F	812(H),I;A	I,52a;A(G)(I*1),J;A	X,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn38025(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;O	E,E;W	a6;A	56a,L;A(I)(L*1),X;B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
A	48a,L;A	56a,Q;B	I,G;A	X,S;A	60a,I;U	a8;a6:A	56a,L;A	44a,Q;A	Q,(I)(L*1);A	52a,L;A	E,(I)(L*1)
A	l1+12(FP),H
A	l0+8(FP),J
M	E,E;B	I,G;A	60a,I;U	a1;a7:A	X,S;a8:F	8192(S),X;O	X,X;Ac	a9;K	X,L;AJ	a7;a9:K	X,L;AJ	aa;O	X,X;Ac	aa;A	X,40a;F	812(H),I;A	I,52a;A(G)(I*1),J;A	X,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn38025(SB);C 16a,E;O	E,E;W	ab
B	m+0(FP),E
A	l1+12(FP),H
aa:F	884(H),J;A$9742989,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn36746(SB)
B	m+0(FP),G
B	32(G),G
A	l1+12(FP),H
A	l0+8(FP),J
A	60a,I;A$-1,E;U	a1;ab:
B	m+0(FP),L
B	32(L),G;A	56a,L;A	40a,Q;A	Q,(G)(L*1);A	52a,L;A	E,(G)(L*1)
A	l1+12(FP),H
A	l0+8(FP),J
A	60a,I;M	E,E;U	a1

TEXT ·Fn36747(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;O	J,J;c	a3;F	8(J),I;A(I)(G*1),Q;O	Q,Q;c	a2
B	E,m+0(FP)
A	H,l1+12(FP)
A	I,60a;F	4(J),X;A	X,56a;A(X)(G*1),S;A	S,Y;M$2147483647,S;K	L,S;AH	a0;F(L)(Y*1),S;F	1(S),S;K	Q,S;AJ	a9;A$1,I;U	a4;a0:A	J,Q;A(G)(Q*1),S;K	S,$26626304;c	a1;B	Q,64a;A	S,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G
A	l1+12(FP),H
A	l0+8(FP),J
A	60a,I
A	l2+16(FP),L
B	64a,Q;A	56a,X;a1:A$0,(G)(X*1);A$26626304,(G)(Q*1);U	a7;a2:M	I,I;U	a4;a3:M	I,I;a4:O	I,I;c	a6;O	L,L;c	a5;B	G,72a;A	J,I;A(G)(I*1),I;F	4(J),Q;N(G)(Q*1),I;A	I,J;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);B	72a,G
A	l0+8(FP),J
A	l2+16(FP),L
a5:F	4(J),E;A(G)(E*1),H;N	L,H;A	H,(G)(E*1);A	J,E;A(G)(E*1),E;N	H,E;A	E,E;AB$0,(G)(E*1);a6:
T
a7:M	Q,Q;M	X,X;a8:A	Q,(G)(I*1);A	X,I;U	a4;a9:N	Q,Q;K	S,Q;AN	a9;A	J,I;B	I,64a;A(G)(I*1),J;K	Q,$2147483647;A$2147483647,G;Au	G,Q;A	Q,52a;A	Q,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn38025(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;O	E,E;c	aa;B	64a,S;A	E,(I)(S*1);B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
B	I,G;A	52a,Q;A$1,X;A	60a,I;U	a8;aa:B	64a,Q;A(Q)(I*1),J;K	J,$26626304;c	ab;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),I;B	E,G;B	64a,Q;ab:A	56a,X;A$0,(I)(X*1);A$26626304,(I)(Q*1);B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
B	I,G;A	60a,I;U	a7

TEXT ·Fn36755(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
F	40(J),G;q	32(E),G;A(G),J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn36731(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	32(G),H
A	l0+8(FP),G
N$28,G;A(G)(H*1),J;j$-16,J;A	J,(H)(G*1);O	E,E;AF	a0;B	·_consts+1176(SB),I;A(I)(H*1),I;K	I,$27;AS	DIB;R	DIB,L;K	I,$6;AS	SIB;R	SIB,I;O	L,I;W	a0;w$10,J;A	J,(H)(G*1);a0:
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn36777(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;K	J,$3;W	a0;O	H,H;W	a5;U	a1;a0:O	H,H;W	a3;a1:
T
a2:
B	m+0(FP),E
B	32(E),G;a3:A	H,36a;F	28(H),I;A(G)(I*1),I;A	I,44a;N$24,H;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);A	44a,H;O	H,H;W	a2;U	a1;a4:
B	m+0(FP),E
B	32(E),G;a5:A	H,40a;F	28(H),I;A(G)(I*1),I;A	I,44a;N$20,H;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	40a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);A	44a,H;O	H,H;W	a4;U	a1

TEXT ·Fn36830(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
A	J,H;q	32(E),H;R(H),H;F	95(H),G;R	DL,G;K	G,$63;AJ	a1;AI	CL,G;O	G,G;AF	a0;A$2,E
A E,r0+16(FP)
T
a0:K	H,$127;A$1,G;A$-1,J;Ag	J,G;K	H,$32;As	J,G;O	H,H;A$0,E;r	G,E
A E,r0+16(FP)
T
a1:A$1,E
A E,r0+16(FP)
T

TEXT ·Fn36845(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$16,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	E,52a
B	m+0(FP),H
B	32(H),G;O	E,E;c	a1;F-4(E),I;A	I,I;R(G)(I*1),I;O$3,I;W	a0;O	E,E;U	a1;a0:B	G,56a;A	E,J;A$16,L;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	52a,G;O	G,G;A	G,E
B	m+0(FP),H
B	56a,G;a1:c	a4;A	E,J
A	l0+8(FP),I
A	I,(G)(J*1);B	H,E;B E,(g);P ·gcasmFwdFn17914(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B E,(g);P ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:B	32(H),G;A	52a,J;F	12(J),I;A	E,(G)(I*1);O	E,E;W	a5;B	H,E;M	H,H;A$16,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB)
B	m+0(FP),E
A	52a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);a4:M	E,E
A E,r0+16(FP)
T
a5:A	J,E
A E,r0+16(FP)
T

TEXT ·Fn36850(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a1;B	32(E),H;F	8(J),G;A(G)(H*1),G;O	G,G;W	a0;N$4,J;A(J)(H*1),H;K	H,$1;A$8546690,G;A$8795351,J;Ag	J,G;K	H,$2;A$8911985,H;Ag	H,G;a0:A	G,E
A E,r0+16(FP)
T
a1:A$8402340,E
A E,r0+16(FP)
T

TEXT ·Fn36851(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$16,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	E,52a
B	m+0(FP),H
B	32(H),G;O	E,E;c	a1;F-4(E),I;A	I,I;R(G)(I*1),I;O$3,I;W	a0;O	E,E;U	a1;a0:B	G,56a;A	E,J;A$16,L;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	52a,G;O	G,G;A	G,E
B	m+0(FP),H
B	56a,G;a1:c	a4;F	4(E),J
A	l0+8(FP),I
A	I,(G)(J*1);B	H,E;B E,(g);P ·gcasmFwdFn17914(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B E,(g);P ·gcasmFwdFn18693(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;c	a3;a2:M	E,E
A E,r0+16(FP)
T
a3:B	32(H),G;A	52a,J;A	J,I;A	E,(G)(I*1);O	E,E;W	a5;B	H,E;M	H,H;A$16,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB)
B	m+0(FP),E
A	52a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);a4:M	E,E
A E,r0+16(FP)
T
a5:A	J,E
A E,r0+16(FP)
T

TEXT ·Fn36856(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);O	J,J;c	a1;B	32(E),H;F	12(J),G;A(G)(H*1),G;O	G,G;W	a0;N$8,J;A(J)(H*1),H;K	H,$1;A$8546690,G;A$8795351,J;Ag	J,G;K	H,$2;A$8911985,H;Ag	H,G;a0:A	G,E
A E,r0+16(FP)
T
a1:A$8402340,E
A E,r0+16(FP)
T

TEXT ·Fn36888(SB),$104-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),I;A	I,76a;F-768(I),Q;A	Q,68a;A	Q,80(E);F	72(J),X;A	X,X;B	X,80a;A(X)(G*1),L;f$3,L;j$127,L;F	80(J),S;A	S,52a;F(L)(J*1),Y;F	80(Y),Y;K	L,$112;AJ	a0;N$-128,L;AQ	L;A	Y,J;A$26718608,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);A	76a,I;N$-128,I
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;A	68a,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn36910(SB)
B	m+0(FP),E
B	32(E),G;B	G,88a;A	52a,J;M	H,H;A$112,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);B	88a,E;U	a1;a0:B	G,88a;N$-112,L;AQ	L;A	Y,J;A$26718608,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);B	88a,E;a1:
A	l0+8(FP),J
F	64(J),G;A	G,G;B(E)(G*1),G;F	192(J),Q;A	Q,Q;B	G,X;y$56,G;B	X,S;j$65280,X;y$40,X;Aj	G,X;B	S,G;j$16711680,S;y$24,S;A$4278190080,Y;BC	G,Y;y$8,Y;Aj	S,Y;Aj	X,Y;B	G,X;AR$8,G;A$4278190080,S;BC	S,G;B	X,V;AR$24,X;j$16711680,X;Aj	G,X;B	V,G;AR$40,V;j$65280,V;AR$56,G;Aj	V,G;Aj	X,G;Aj	Y,G;B	G,(E)(Q*1);B	80a,G;B(E)(G*1),G;F	200(J),Q;A	Q,Q;B	G,X;y$56,G;B	X,Y;j$65280,X;y$40,X;Aj	G,X;B	Y,G;j$16711680,Y;y$24,Y;BC	G,S;y$8,S;Aj	Y,S;Aj	X,S;B	G,X;AR$8,G;A$4278190080,Y;BC	Y,G;B	X,Y;AR$24,X;j$16711680,X;Aj	G,X;B	Y,G;AR$40,Y;j$65280,Y;AR$56,G;Aj	Y,G;Aj	X,G;Aj	S,G;B	G,(E)(Q*1);A	76a,I;N$-128,I
B	m+0(FP),E
A	52a,H;A	68a,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn36910(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
A	76a,I;M	H,H;U	a3;a2:N$8,H;a3:F(H)(J*1),L;A	L,L;B(L)(G*1),L;F(H)(I*1),Q;F-64(Q),Q;A	Q,Q;B	L,X;y$56,L;B	X,S;j$65280,X;y$40,X;Aj	L,X;B	S,L;j$16711680,S;y$24,S;A$4278190080,Y;BC	L,Y;y$8,Y;Aj	S,Y;Aj	X,Y;B	L,X;AR$8,L;A$4278190080,S;BC	S,L;B	X,V;AR$24,X;j$16711680,X;Aj	L,X;B	V,L;AR$40,V;j$65280,V;AR$56,L;Aj	V,L;Aj	X,L;Aj	Y,L;B	L,(G)(Q*1);K	H,$56;W	a2;A	68a,J;A$704,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37037(SB)
B	m+0(FP),E
A	l0+8(FP),J
A$208,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37037(SB);A	76a,H;N$-64,H;A	H,56a
B	m+0(FP),E
A	H,80(E)
A	l0+8(FP),J
N$208,J;A	J,60a;A$64,L;B E,(g);A J,8a;A H,12a;B L,16a;P ·gcasmFwdFn36909(SB)
B	m+0(FP),E
B	32(E),G;A	80(E),I;A	I,72a;F-704(I),L;A	L,64a;A	L,80(E)
A	l0+8(FP),Q
F	280(Q),X;A	X,X;B	X,80a;A(X)(G*1),S;f$3,S;j$127,S;F	288(Q),Y;A	Y,48a;F(S)(Q*1),J;F	288(J),J;K	S,$112;AJ	a4;F-128(S),L;AQ	L;A$26718608,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);A	72a,I;N$-64,I
B	m+0(FP),E
A	60a,J;A	48a,H;A	64a,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn36910(SB)
B	m+0(FP),E
B	32(E),G;B	G,88a;A	48a,J;M	H,H;A$112,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);B	88a,E;U	a5;a4:B	G,88a;F-112(S),L;AQ	L;A$26718608,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB);B	88a,E;a5:
A	l0+8(FP),G
F	272(G),Q;A	Q,Q;B(E)(Q*1),Q;F	400(G),X;A	X,X;B	Q,S;y$56,Q;B	S,Y;j$65280,S;y$40,S;Aj	Q,S;B	Y,Q;j$16711680,Y;y$24,Y;A$4278190080,V;BC	Q,V;y$8,V;Aj	Y,V;Aj	S,V;B	Q,S;AR$8,Q;A$4278190080,Y;BC	Y,Q;B	S,Z;AR$24,S;j$16711680,S;Aj	Q,S;B	Z,Q;AR$40,Z;j$65280,Z;AR$56,Q;Aj	Z,Q;Aj	S,Q;Aj	V,Q;B	Q,(E)(X*1);B	80a,Q;B(E)(Q*1),Q;N$408,G;A	G,G;B	Q,X;y$56,Q;B	X,S;j$65280,X;y$40,X;Aj	Q,X;B	S,Q;j$16711680,S;y$24,S;BC	Q,Y;y$8,Y;Aj	S,Y;Aj	X,Y;B	Q,X;AR$8,Q;A$4278190080,S;BC	S,Q;B	X,S;AR$24,X;j$16711680,X;Aj	Q,X;B	S,Q;AR$40,S;j$65280,S;AR$56,Q;Aj	S,Q;Aj	X,Q;Aj	Y,Q;B	Q,(E)(G*1);A	72a,I;N$-64,I
B	m+0(FP),E
A	60a,J;A	48a,H;A	64a,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn36910(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),Q
A	l1+12(FP),X
M	H,H;U	a7;a6:N$8,H;a7:F(H)(Q*1),I;F	208(I),I;A	I,I;B(I)(G*1),I;F(H)(X*1),L;A	L,L;B	I,S;y$56,I;B	S,Y;j$65280,S;y$40,S;Aj	I,S;B	Y,I;j$16711680,Y;y$24,Y;A$4278190080,V;BC	I,V;y$8,V;Aj	Y,V;Aj	S,V;B	I,S;AR$8,I;A$4278190080,Y;BC	Y,I;B	S,Z;AR$24,S;j$16711680,S;Aj	I,S;B	Z,I;AR$40,Z;j$65280,Z;AR$56,I;Aj	Z,I;Aj	S,I;Aj	V,I;B	I,(G)(L*1);K	H,$56;W	a6;A	64a,J;A$704,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37037(SB)
B	m+0(FP),E
A	60a,J;A$208,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37037(SB)
B	m+0(FP),G
B	32(G),I;A	72a,L;A	L,80(G);N$-4,L;A	56a,Q;A	Q,(I)(L*1);M	E,E;U	a9;a8:N$4,E;a9:A(L)(I*1),H;N	E,H;A	H,H;AB$0,(I)(H*1);A(L)(I*1),H;F(E)(H*1),H;F	1(H),H;A	H,H;AB$0,(I)(H*1);A(L)(I*1),H;F(E)(H*1),H;F	2(H),H;A	H,H;AB$0,(I)(H*1);A(L)(I*1),H;F(E)(H*1),H;F	3(H),H;A	H,H;AB$0,(I)(H*1);K	E,$60;W	a8;A	76a,E;A	E,80(G)
T

TEXT ·Fn36889(SB),$152-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),J;A	J,100a;N$-32,J;A	J,96a;A	J,80(E);A	H,G;A	L,H;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn36996(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;W	a0;B	32(G),H;B	H,136a;B	·_consts+2480(SB),J;B	·_consts+2488(SB),I;B	·_consts+2496(SB),L;A	100a,Q;F-4(Q),X;A	X,X;F-8(Q),S;A	S,S;F-12(Q),Y;A	Y,Y;F-16(Q),V;A	V,V;F-20(Q),Z;A	Z,Z;F-24(Q),d;A	d,d;F-28(Q),E;A	E,E;B	·_consts+2504(SB),Q;A	96a,G;A	G,G;A(J)(H*1),J;A(I)(H*1),I;A(L)(H*1),L;A(X)(H*1),X;A(S)(H*1),S;A(Y)(H*1),Y;A(V)(H*1),V;A(Z)(H*1),Z;A(d)(H*1),d;A(E)(H*1),E;A(Q)(H*1),Q;A(G)(H*1),G;A	E,132a;A$857760878,E;A	E,84a;A$2036477234,E;A	E,88a;A$1797285236,E;A	E,92a;A$1634760805,E;A	E,80a;A$22,E;A	E,104a;A	132a,E;U	a4;a0:A$-1,E;U	a2;a1:M	E,E
A E,r0+24(FP)
T
a2:A	100a,H;A	H,80(G)
A E,r0+24(FP)
T
a3:A	X,88a;A	S,92a;A	H,80a;A	112a,S;A	V,X;A	Q,d;B	136a,H;A	L,Q;A	I,V;A	Y,L;A	Z,I;A	124a,Z;A	60a,Y;A	G,Y;A	E,G;A	J,E;A	Y,J;A	60a,Y;a4:A	E,120a;A	S,112a;A	J,116a;A	G,68a;A	X,108a;A	Q,72a;A	80a,H;F(H)(Y*1),E;A	92a,S;F(S)(V*1),J;A	88a,X;N	X,Q;A	84a,X;N	X,G;A	104a,X;N$-2,X;A	X,104a;AE$7,E;M	Z,E;F(H)(E*1),Z;AE$9,Z;M	I,Z;F(Z)(E*1),I;AE$13,I;M	Y,I;F(Z)(I*1),Y;A	Y,64a;AE$7,J;M	d,J;A	J,76a;F(S)(J*1),d;AE$9,d;M	L,d;A	d,128a;F(d)(J*1),L;AE$13,L;M	V,L;F(d)(L*1),V;AE$18,V;M	V,S;AE$7,Q;A	108a,V;M	V,Q;F(Q)(S*1),V;A	88a,X;F(X)(Q*1),J;AE$7,V;M	I,V;A	V,60a;F(S)(V*1),I;AE$7,G;A	116a,H;M	H,G;A	84a,H;F(H)(G*1),Y;AE$9,Y;A	112a,d;M	d,Y;F(Y)(G*1),d;AE$9,I;M	Y,I;A	I,112a;N	I,V;AE$13,V;M	Q,V;N	V,I;AE$18,I;M	I,S;AE$9,J;A	120a,I;M	I,J;F(J)(Q*1),I;AE$13,I;A	72a,Q;M	I,Q;F(J)(Q*1),I;AE$18,I;M	I,X;F(X)(G*1),I;AE$7,I;M	L,I;F(X)(I*1),L;AE$9,L;M	L,Z;F(Z)(I*1),L;AE$13,L;M	L,G;F(G)(Z*1),L;AE$18,L;M	L,X;AE$13,d;A	68a,L;M	L,d;F(Y)(d*1),L;AE$18,L;M	L,H;F(H)(E*1),L;AE$7,L;M	Q,L;F(H)(L*1),Q;AE$9,Q;A	128a,Y;M	Q,Y;F(Y)(L*1),Q;AE$13,Q;M	Q,E;A	E,124a;F(E)(Y*1),Q;AE$18,Q;M	Q,H;A	H,84a;A	64a,Q;AE$18,Q;A	80a,H;M	Q,H;A	76a,Q;F(H)(Q*1),E;AE$7,E;M	d,E;F(H)(E*1),d;AE$9,d;M	d,J;F(J)(E*1),d;AE$13,d;M	d,Q;F(Q)(J*1),d;AE$18,d;M	d,H;A	104a,d;K	d,$2;AN	a3
A	l0+8(FP),J
A	J,I;B	136a,Q;A	H,(Q)(I*1);F	28(J),H;A	H,H;A	G,(Q)(H*1);F	24(J),H;A	H,H;A	Z,(Q)(H*1);F	20(J),H;A	H,H;A	Y,(Q)(H*1);F	16(J),H;A	H,H;A	L,(Q)(H*1);F	12(J),H;A	H,H;A	S,(Q)(H*1);F	8(J),H;A	H,H;A	X,(Q)(H*1);F	4(J),H;A	H,H;A	84a,G;A	G,(Q)(H*1)
B	m+0(FP),H
A	80(H),G;N$-4,G;A	96a,J;A	J,(Q)(G*1);M	E,E;U	a6;a5:N$4,E;a6:A(G)(Q*1),J;N	E,J;A	J,J;AB$0,(Q)(J*1);A(G)(Q*1),J;F(E)(J*1),J;F	1(J),J;A	J,J;AB$0,(Q)(J*1);A(G)(Q*1),J;F(E)(J*1),J;F	2(J),J;A	J,J;AB$0,(Q)(J*1);A(G)(Q*1),J;F(E)(J*1),J;F	3(J),J;A	J,J;AB$0,(Q)(J*1);K	E,$28;W	a5;B	H,G;M	E,E;U	a2

TEXT ·Fn37006(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B l2+16(FP),L
C l3+24(FP),I
C l4+28(FP),Q
C l5+32(FP),X
t	AL,(E);AO	63(L),S;AR$6,S;B$4294967296,Y;BH	S,Y;A	Q,S;l	S,Y;AN	a0;B$4294967296,S;l	L,S;AJ	a2;a0:
B	E,m+0(FP)
B E,(g);P ·Fn37036(SB)
B	m+0(FP),H
K	40(H),$0;W	a1;P Hp18(SB);U	a5;a1:
T
a2:B	32(E),S;q	·_consts+2512(SB),S;C(S),S;B	64(E),Y;l	Y,S;AC	a4;B	56(E),Y;y$4,S;B(Y)(S*1),V;B	8(Y)(S*1),G;B	Ty19(SB),S;l	V,S;W	a3;B(G),S;AD$-8;P	S;AD$8
T
a3:B	V,E;B	S,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:U	a5

TEXT ·Fn37028(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),I;A	G,L;n	I,G;K	G,$65536;AF	a0;P Hp18(SB);U	a6;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
F-32(L),H;A	H,80(E);B E,(g);P ·gcasmFwdFn37027(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l1+12(FP),H
O	H,H;c	a2;B	32(E),I;B	·_consts+2520(SB),L;A(I)(L*1),L;N$16,L;A	L,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a5;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty8(SB),J;l	Q,J;W	a4;B(G),I
A	l0+8(FP),J
AD$-8;P	I;AD$8
B	m+0(FP),I
K	40(I),$0;c	a3;a1:
T
a2:B	E,I;a3:N$32,80(I)
T
a4:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:U	a6

TEXT ·Fn37036(SB),$32-8
D
B m+0(FP),E
B	32(E),I;A	80(E),L;F-16(L),Q;A	Q,80(E);B	·_consts+2528(SB),X;A$0,(I)(X*1);B	·_consts+2528(SB),X;A$1,(I)(X*1);N$-8,L;B$0,(I)(L*1);A	Q,L;B$0,(I)(L*1);B	·_consts+2536(SB),L;A(I)(L*1),I;O	I,I;c	a0;B	64(E),L;C	I,I;l	L,I;AC	a3;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty10(SB),J;l	Q,J;W	a2
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;c	a0
T
a0:P Hp18(SB);a1:AA	E,E;U	a1;a2:B	Q,E;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);AA	E,E

TEXT ·Fn37050(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	32(J),H;A	H,H;B$0,(E)(H*1);B	·_consts+2544(SB),H;B(H)(E*1),H;A	J,G;B	H,(E)(G*1);B	·_consts+2552(SB),H;B(H)(E*1),H;F	8(J),G;B	H,(E)(G*1);B	·_consts+2560(SB),H;B(H)(E*1),H;F	16(J),G;B	H,(E)(G*1);B	·_consts+2568(SB),H;B(H)(E*1),H;F	24(J),G;B	H,(E)(G*1)
T

TEXT ·Fn371(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$1,J;A$224,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11470(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;A	E,52a;B	32(G),I;B	I,56a;A	E,J
A	l0+8(FP),H
A$224,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
A	l0+8(FP),G
F	60(G),I;B	56a,Q;A(I)(Q*1),J;O	J,J;c	a2
B	m+0(FP),E
B E,(g);A J,8a;P ·gcasmFwdFn11471(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(H),I;A	52a,H;F	60(H),G;A	E,(I)(G*1)
A	l0+8(FP),G
B	I,Q;a2:F	64(G),H;A(Q)(H*1),H;O	H,H;c	a3;A	52a,E;F	64(E),G;A	H,(Q)(G*1);U	a4;a3:A	52a,E;a4:
A E,r0+16(FP)
T

TEXT ·Fn37121(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	J,J;W	a0;A$-1,E;U	a3;a0:O	H,H;W	a1;A$-1,E;U	a3;a1:O	L,L;c	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
U	a5;a2:M	E,E;a3:
A E,r0+24(FP)
T
a4:B	G,E
A	l1+12(FP),H
A	l0+8(FP),J
A	X,L;a5:A	L,76a;M	I,I;A	I,Q;A	H,G;A	L,H;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn37122(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;W	a7;K	E,$1;c	a6;B	32(G),X;A	76a,S;A	S,S;A(X)(S*1),X;O	X,X;W	a4;U	a2;a6:A$1,E;U	a3;a7:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn37165(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	J,J;c	a2;O	H,H;c	a2;O	L,L;c	a2
B	E,m+0(FP)
B	32(E),G;F	48(J),Q;A(G)(Q*1),G;O	G,G;W	a0
A	H,l1+12(FP)
A	L,l2+16(FP)
A	Q,60a;A$10,J;B E,(g);A J,8a;P ·gcasmFwdFn15163(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G;A	60a,Q;A	E,(G)(Q*1);O	E,E;c	a2
A	l1+12(FP),H
A	l2+16(FP),L
A	E,G
B	m+0(FP),E
a0:A	G,J;A	L,I;A$8772801,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn15173(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn37172(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);O	J,J;c	a0;B	32(E),G;N$88,J;A(J)(G*1),J;O	J,J;c	a0;O	H,H;W	a1;A$8497076,H;U	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:F	4(J),I;A(I)(G*1),I;K	H,I;W	a2;A$1,E;U	a8;a2:O	H,H;W	a3;M	E,E;U	a8;a3:O	I,I;W	a4;M	E,E;U	a8;a4:A	H,E;U	a6;a5:u	H;u	I;a6:A	H,L;R(L)(G*1),L;A	I,Q;R(Q)(G*1),Q;K	Q,L;W	a7;O	L,L;W	a5;A	E,H;A$1,E;U	a8;a7:A	E,H;M	E,E;a8:O	E,E;W	a9;A	J,J;A(G)(J*1),J;O	J,J;W	a1;U	a0;a9:A$1,E
A E,r0+16(FP)
T

TEXT ·Fn37284(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),I;A	96(E),Q;A	I,X;n	Q,I;B	32(E),Q;K	I,$65536;AF	a0;P Hp18(SB);U	a7;a0:F-32(X),I;A	I,80(E);O	L,L;c	a3
B	E,m+0(FP)
F	4(L),I;A(Q)(I*1),J;O	J,J;c	a1
A	L,l2+16(FP)
B E,(g);A J,8a;P ·gcasmFwdFn16142(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;B	32(E),Q
A	l2+16(FP),L
a1:q	·_consts+152(SB),Q;C(Q),I;B	64(E),Q;l	Q,I;AC	a6;B	56(E),Q;y$4,I;B(Q)(I*1),X;B	8(Q)(I*1),G;B	Ty3(SB),J;l	X,J;W	a5;B(G),H;A	L,J;AD$-16;P	H;AD$16
B	m+0(FP),H
K	40(H),$0;c	a4;a2:
T
a3:B	E,H;a4:N$32,80(H)
T
a5:B	X,E;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:U	a7

TEXT ·Fn37399(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;O	H,H;W	a0;O	J,J;c	a2;A	J,H;A$18,(E)(H*1);M	H,H;U	a1;a0:O	J,J;c	a2;F	12(H),G;A	G,G;A(E)(G*1),G;A	J,I;A	G,(E)(I*1);N$16,H;A(H)(E*1),H;a1:F	4(J),G;A	H,(E)(G*1);a2:
T

TEXT ·Fn37505(SB),$80-24
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,Q;A(Q)(G*1),Q;O	Q,Q;c	a1;K	J,$-12;c	a0;F	12(J),H;N$16,J;A$0,(G)(J*1);A	H,H;A$28,(G)(H*1);a0:B$-1,E
B E,r0+16(FP)
T
a1:F	36(J),Q;A(Q)(G*1),Q;K	Q,$1;c	a3;K	J,$-12;c	a2;F	12(J),H;N$16,J;A$0,(G)(J*1);A	H,H;A$18,(G)(H*1);a2:B$-1,E
B E,r0+16(FP)
T
a3:
B	E,m+0(FP)
M	H,H;M	L,L;A$13,I;B E,(g);A J,8a;A H,12a;B L,16a;A I,24a;P ·gcasmFwdFn37455(SB);B 32a,E
B	m+0(FP),G
K	40(G),$0;c	a4;M	E,E
B E,r0+16(FP)
T
a4:
B E,r0+16(FP)
T

TEXT ·Fn37526(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),J
F	164(J),H;q	32(E),H;A(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37923(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a5;B	32(H),G;O	E,E;AF	a0;A$6,E;U	a2;a0:
A	l0+8(FP),I
F	160(I),L;A(L)(G*1),J;N$24,I;A(I)(G*1),G;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37778(SB);C 16a,E;O	E,E;At	a1;M	E,E;U	a4;a1:
B	m+0(FP),H
B	32(H),G;A$2,E;a2:B	·_consts+1176(SB),H;A(H)(G*1),H
A	l0+8(FP),J
O	J,J;c	a3;F	4(J),I;A	H,(G)(I*1);A	J,H;A	E,(G)(H*1);a3:B$-1,E;a4:
B E,r0+16(FP)
T
a5:M	E,E
B E,r0+16(FP)
T

TEXT ·Fn37534(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);A$64,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;O	E,E;c	a0
B	m+0(FP),H
B	32(H),H;F	60(E),G;A$0,(H)(G*1);F	52(E),G;B$0,(H)(G*1);F	12(E),G;AB$0,(H)(G*1);F	4(E),G;AB$1,(H)(G*1);A	E,G
A	l2+16(FP),J
A	J,(H)(G*1)
A	l1+12(FP),G
F-1(G),J;F	8(E),I;K	J,$9;A$9,J;Au	J,G;A	G,(H)(I*1);a0:
A E,r0+24(FP)
T

TEXT ·Fn37540(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);A$64,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;O	E,E;c	a0
B	m+0(FP),H
B	32(H),H;F	60(E),G;A$0,(H)(G*1);F	52(E),G;B$0,(H)(G*1);F	12(E),G;AB$0,(H)(G*1);F	4(E),G;AB$0,(H)(G*1);A	E,G
A	l2+16(FP),J
A	J,(H)(G*1)
A	l1+12(FP),G
F-1(G),J;F	8(E),I;K	J,$9;A$9,J;Au	J,G;A	G,(H)(I*1);a0:
A E,r0+24(FP)
T

TEXT ·Fn37688(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);K	I,$1;W	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	L,l2+16(FP)
A$32,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37541(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;W	a0;A$5,E
A E,r0+24(FP)
T
a0:B	32(G),H;A	E,G;A$0,(H)(G*1)
A	l2+16(FP),G
A	G,G;R(H)(G*1),G
A	l0+8(FP),J
A	J,J;A	E,(H)(J*1);F	4(E),J;u	G;A	G,(H)(J*1);M	E,E
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T
a2:A$8,E
A E,r0+24(FP)
T

TEXT ·Fn37711(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B l2+16(FP),L
B	32(E),G;A$4294967295,I;l	L,I;AN	a0;F	44(J),I;A(I)(G*1),Q;F	40(J),X;A(G)(X*1),S;K	S,Q;W	a0;A$0,(G)(I*1);A	L,(G)(X*1);N$36,J;A	H,(G)(J*1);A$1,E
A E,r0+24(FP)
T
a0:A	J,H;A(H)(G*1),H;O	H,H;c	a1;F	4(H),J;A$0,(G)(J*1);A	H,H;A$18,(G)(H*1);a1:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn37716(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;A	80(E),X;A	X,72a;F-16(X),S;A	S,80(E);F-4(X),S;A	S,76a;A$0,(G)(S*1);F-4(X),G;A	H,I;A$16,Q;A	L,H;A	G,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn18036(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+24(FP)
T
a0:B	32(G),H;A	76a,J;A(H)(J*1),H;A	72a,J;A	J,80(G);K	H,$16;AV	CL;R	CL,H;K	E,$1;AV	DL;R	DL,E;j	H,E
A E,r0+24(FP)
T

TEXT ·Fn37803(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);K	J,$2;AN	a2;B	32(E),E;B	·_consts+2576(SB),G;A(E)(G*1),I;K	I,$28255056;c	a0;A$28255056,(E)(G*1);B	·_consts+2584(SB),G;A$0,(E)(G*1);B	·_consts+2592(SB),G;A$8388608,(E)(G*1);B	·_consts+2600(SB),G;A$8388608,(E)(G*1);B	·_consts+2608(SB),G;A(E)(G*1),G;B	·_consts+2616(SB),I;A	G,(E)(I*1);B	·_consts+2624(SB),G;A$8388608,(E)(G*1);B	·_consts+2632(SB),G;A$28255056,(E)(G*1);B	·_consts+2640(SB),G;A$28255056,(E)(G*1);a0:O	H,H;c	a1;B	·_consts+2648(SB),G;R(E)(G*1),G;A	H,H;A	G,(E)(H*1);a1:B	·_consts+2648(SB),H;AB	BL,(E)(H*1);a2:
T

TEXT ·Fn37824(SB),$56-12
D
B m+0(FP),E
A	80(E),J;A	J,44a;F-16(J),G;A	G,80(E);a0:N$-4,J;A$4,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37754(SB);C 16a,E;O	E,E;W	a1
B	m+0(FP),E
B	32(E),G;A	44a,J;F-4(J),I;A(G)(I*1),G;K	G,$4;AJ	a0;A	J,80(E);A	G,H;AR$1,H;A$2216757315,J;AZ	J,H;AR$36,H;Aq$62,H,H;n	H,G;A	G,E
A E,r0+8(FP)
T
a1:P Hp18(SB);a2:AA	E,E;U	a2

TEXT ·Fn37922(SB),$96-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	68(J),I;A(I)(G*1),I;O	I,I;At	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B	·_consts+2576(SB),Q;A(Q)(G*1),Q;K	Q,$28255056;c	a0;A	I,60a;B E,(g);P ·gcasmFwdFn37797(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
A	60a,I;a0:B	·_consts+2656(SB),Q;A(Q)(G*1),Q;j$-1073741825,I;K	Q,I;c	a3;F	68(J),I;A	I,X;A(G)(X*1),S;O	S,S;A	Q,Y;r	S,Q;A	Q,(G)(X*1);c	a2;w$1073741824,Y;O	Q,Q;A	Y,S;r	Q,Y;A	Y,(G)(X*1);c	a1;A	I,68a;B	X,80a;A	S,76a;U	a8;a1:A$1,E;U	a6;a2:A$1,E;U	a6;a3:M	E,E;U	a6;a4:A	J,E;j$-49,(G)(E*1);a5:
T
a6:A	J,H;j$-49,(G)(H*1);O	E,E;c	a5;F	68(J),E;A	E,E;A$0,(G)(E*1)
T
a7:A	Y,S;a8:AT$30,Q;AJ	a9;A	Q,Y;w$1073741824,Q;A(G)(X*1),V;K	Y,V;Ag	Q,V;A	V,(G)(X*1);W	ad;a9:A	80(E),Y;F-16(Y),V;A	V,80(E);A$-100,H;U	ab;aa:N$4,H;ab:A(G)(X*1),V;K	V,Q;W	ac;F-4(Y),V;A$0,(G)(V*1);A(G)(X*1),Z;K	Z,Q;W	ac;A$0,(G)(V*1);A(G)(X*1),Z;K	Z,Q;W	ac;A$0,(G)(V*1);A(G)(X*1),Z;K	Z,Q;W	ac;A$0,(G)(V*1);K	H,$-4;W	aa;A(G)(X*1),V;K	V,Q;W	ac;A	Y,72a;A	Q,64a;U	af;ac:A	Y,80(E);ad:A(G)(X*1),Q;O	Q,Q;A	S,Y;r	Q,S;A	S,(G)(X*1);W	a7;A$1,E;U	a6;ae:A	68a,I;A	H,Q;af:A	I,J;A	Q,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·Fn38010(SB);C 24a,E
B	m+0(FP),E
B	32(E),G;B	80a,I;A(I)(G*1),Q;A	64a,H;K	Q,H;c	ae
A	l0+8(FP),J
A	68a,I;B	80a,X;A	76a,S;A	72a,Y;U	ac

TEXT ·Fn37924(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	68(J),I;A(I)(G*1),I;O	I,I;At	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B	·_consts+2576(SB),Q;A(Q)(G*1),Q;K	Q,$28255056;c	a0;A	I,72a;B E,(g);P ·gcasmFwdFn37797(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
A	72a,I;a0:B	·_consts+2656(SB),Q;A(Q)(G*1),Q;j$-1073741825,I;K	Q,I;c	a3;F	68(J),I;A	I,X;A(G)(X*1),S;O	S,S;A	Q,Y;r	S,Q;A	Q,(G)(X*1);c	a2;w$1073741824,Y;O	Q,Q;A	Y,S;r	Q,Y;A	Y,(G)(X*1);c	a1;A	I,64a;B	X,80a;A	S,76a;U	a8;a1:A$1,E;U	a6;a2:A$1,E;U	a6;a3:M	E,E;U	a6;a4:A	J,H;A(H)(G*1),H;a5:f$4,H;j$1,H;A	H,E
A E,r0+16(FP)
T
a6:A	J,H;A(G)(H*1),H;O	E,E;c	a5;N$68,J;A	J,J;A$0,(G)(J*1);U	a5;a7:A	Y,S;a8:AT$30,Q;AJ	a9;A	Q,Y;w$1073741824,Q;A(G)(X*1),V;K	Y,V;Ag	Q,V;A	V,(G)(X*1);W	ad;a9:A	80(E),Y;F-16(Y),V;A	V,80(E);A$-100,H;U	ab;aa:N$4,H;ab:A(G)(X*1),V;K	V,Q;W	ac;F-4(Y),V;A$0,(G)(V*1);A(G)(X*1),Z;K	Z,Q;W	ac;A$0,(G)(V*1);A(G)(X*1),Z;K	Z,Q;W	ac;A$0,(G)(V*1);A(G)(X*1),Z;K	Z,Q;W	ac;A$0,(G)(V*1);K	H,$-4;W	aa;A(G)(X*1),V;K	V,Q;W	ac;A	Y,68a;A	Q,60a;U	af;ac:A	Y,80(E);ad:A(G)(X*1),Q;O	Q,Q;A	S,Y;r	Q,S;A	S,(G)(X*1);W	a7;A$1,E;U	a6;ae:A	64a,I;A	H,Q;af:A	I,J;A	Q,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·Fn38010(SB);C 24a,E
B	m+0(FP),E
B	32(E),G;B	80a,I;A(I)(G*1),Q;A	60a,H;K	Q,H;c	ae
A	l0+8(FP),J
A	64a,I;B	80a,X;A	76a,S;A	68a,Y;U	ac

TEXT ·Fn37925(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	68(J),I;A(I)(G*1),I;O	I,I;At	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B	·_consts+2576(SB),Q;A(Q)(G*1),Q;K	Q,$28255056;c	a0;A	I,72a;B E,(g);P ·gcasmFwdFn37797(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
A	72a,I;a0:B	·_consts+2656(SB),Q;A(Q)(G*1),Q;j$-1073741825,I;K	Q,I;c	a3;F	68(J),I;A	I,X;A(G)(X*1),S;O	S,S;A	Q,Y;r	S,Q;A	Q,(G)(X*1);c	a2;w$1073741824,Y;O	Q,Q;A	Y,S;r	Q,Y;A	Y,(G)(X*1);c	a1;A	I,64a;B	X,80a;A	S,76a;U	a8;a1:A$1,E;U	a6;a2:A$1,E;U	a6;a3:M	E,E;U	a6;a4:A	J,H;A(H)(G*1),H;a5:f$5,H;j$1,H;A	H,E
A E,r0+16(FP)
T
a6:A	J,H;A(G)(H*1),H;O	E,E;c	a5;N$68,J;A	J,J;A$0,(G)(J*1);U	a5;a7:A	Y,S;a8:AT$30,Q;AJ	a9;A	Q,Y;w$1073741824,Q;A(G)(X*1),V;K	Y,V;Ag	Q,V;A	V,(G)(X*1);W	ad;a9:A	80(E),Y;F-16(Y),V;A	V,80(E);A$-100,H;U	ab;aa:N$4,H;ab:A(G)(X*1),V;K	V,Q;W	ac;F-4(Y),V;A$0,(G)(V*1);A(G)(X*1),Z;K	Z,Q;W	ac;A$0,(G)(V*1);A(G)(X*1),Z;K	Z,Q;W	ac;A$0,(G)(V*1);A(G)(X*1),Z;K	Z,Q;W	ac;A$0,(G)(V*1);K	H,$-4;W	aa;A(G)(X*1),V;K	V,Q;W	ac;A	Y,68a;A	Q,60a;U	af;ac:A	Y,80(E);ad:A(G)(X*1),Q;O	Q,Q;A	S,Y;r	Q,S;A	S,(G)(X*1);W	a7;A$1,E;U	a6;ae:A	64a,I;A	H,Q;af:A	I,J;A	Q,H;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·Fn38010(SB);C 24a,E
B	m+0(FP),E
B	32(E),G;B	80a,I;A(I)(G*1),Q;A	60a,H;K	Q,H;c	ae
A	l0+8(FP),J
A	64a,I;B	80a,X;A	76a,S;A	68a,Y;U	ac

TEXT ·Fn37938(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a6;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	76(J),L;A(L)(I*1),L;F	16(L),Q;A(Q)(I*1),Q;O	Q,Q;W	a1;M	H,H;U	a2;a1:A	L,L;B	64(E),X;C	Q,Q;A(L)(I*1),J;l	X,Q;AC	a5;B	56(E),I;y$4,Q;B(I)(Q*1),L;B	8(I)(Q*1),G;B	Ty5(SB),I;l	L,I;W	a4
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,G;B	H,E;A	G,H;a2:N$32,80(E);A	H,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	L,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:AA	E,E;U	a6

TEXT ·Fn37942(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;R	BL,I;F	72(H),L;A(L)(G*1),L;K	L,I;c	a0;F	20(H),L;A(G)(L*1),Q;F	16(H),X;A(X)(G*1),X;K	X,Q;W	a2;a0:
B	E,m+0(FP)
A	H,J;A	I,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37941(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T
a2:F	1(Q),H;A	H,(G)(L*1);A	Q,H;AB	BL,(G)(H*1);A	I,E
A E,r0+16(FP)
T

TEXT ·Fn38010(SB),$8-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
A	80(E),G;F-16(G),I;j$-3,L;A	J,Q;j$3,J;w	J,L;B	32(E),J;A	I,80(E);O	L,L;W	a1;A	Q,I;A(J)(I*1),J;K	J,H;W	a0;P Hp18(SB);U	a3;a0:A$-6,H;U	a2;a1:A$-28,H;a2:A	G,80(E);A	H,E
A E,r0+24(FP)
T
a3:U	a3

TEXT ·Fn3859(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;N$56,H;A(H)(G*1),H;K	H,$10;c	a1;K	H,$28;c	a0;F	20(J),H;A(H)(G*1),H;F	51(H),J;AB$1,(G)(J*1);F	28(H),J;A(G)(J*1),J;A(J)(G*1),J;N$4,H;A	J,(G)(H*1);a0:A$1,E
A E,r0+24(FP)
T
a1:
B	E,m+0(FP)
B E,(g);A J,8a;P ·gcasmFwdFn3865(SB)
B	m+0(FP),H
K	40(H),$0;W	a2;A$1,E
A E,r0+24(FP)
T
a2:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn3889(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
t	AL,(E);B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn3881(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a3;O	E,E;c	a2;B	32(G),H
A	l3+20(FP),G
K	E,G;AH	a0;A	E,G;R(H)(G*1),G;K	G,$40;c	a1;a0:
A	l1+12(FP),G
N$56,G;A$1,(H)(G*1)
A E,r0+24(FP)
T
a1:
A	l1+12(FP),G
N$56,G;A$2,(H)(G*1);u	E
A E,r0+24(FP)
T
a2:M	E,E
A E,r0+24(FP)
T
a3:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn3920(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	60(J),G;F	16(J),I;A(G)(H*1),G;A	G,44a;A(I)(H*1),H;A	H,40a;B E,(g);A J,8a;P ·gcasmFwdFn3941(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	44a,H;O	H,H;c	a2;B	32(E),G;A	H,I;A(I)(G*1),I;O	I,I;c	a0;A	40a,L;N$88,L;A(L)(G*1),J;A	I,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3782(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;A	44a,H;a0:A	40a,I;N$84,I;A(I)(G*1),J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3782(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn3939(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F	84(J),G;q	32(E),G;A(G),J;A$52,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3780(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;c	a3;A	E,56a;B	32(G),I;F	44(E),Q;A$0,(I)(Q*1)
A	l0+8(FP),Q
N$16,Q;A(Q)(I*1),Q;F	16(E),X;A	X,60a;A	Q,(I)(X*1);A	E,J
A	l1+12(FP),H
M	L,L;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn3940(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;c	a1;B	32(G),I;A	60a,L;A(L)(I*1),L;N$76,L;q	L,I;C(I),I;B	64(G),L;l	L,I;AC	a5;B	56(G),L;y$4,I;B(L)(I*1),E;B	8(L)(I*1),I;B	Ty5(SB),J;l	E,J;W	a4;B(I),H;B	G,E;A	56a,J;B	I,G;AD$-32;P	H;AD$32
B	m+0(FP),H
K	40(H),$0;c	a2;a0:M	E,E
A E,r0+16(FP)
T
a1:A	56a,E;a2:
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);AA	E,E

TEXT ·Fn3942(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;F	36(J),G;A(E)(G*1),I;O	I,I;c	a0;F	20(I),L;A	H,(E)(L*1);U	a1;a0:F	32(J),L;A	H,(E)(L*1);a1:F	24(H),L;A	I,(E)(L*1);F	20(H),I;A$0,(E)(I*1);F	28(H),I;A	J,(E)(I*1);A	H,(E)(G*1)
T

TEXT ·Fn419(SB),$64-12
D
B m+0(FP),E
B	32(E),G;B	·_consts+16(SB),I;R(G)(I*1),I;O	I,I;W	a1;B	·_consts+32(SB),H;A(H)(G*1),H;O	H,H;W	a0;B E,(g);P ·gcasmFwdFn11243(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),G;q	·_consts+32(SB),G;A	E,(G);A	E,H;a0:A	H,E
A E,r0+8(FP)
T
a1:B	·_consts+24(SB),I;A(I)(G*1),L;A$27964128,J;A$8450230,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13505(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a3;a2:M	E,E
A E,r0+8(FP)
T
a3:
A E,r0+8(FP)
T

TEXT ·Fn4275(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);A$2,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn4268(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;c	a0;B	32(G),H
A	l0+8(FP),G
A	G,J;A(J)(H*1),J
A	l1+12(FP),I
N$40,I;A(I)(H*1),I;F	60(J),L;A	I,(H)(L*1);A	J,J;A$3090,(H)(J*1);F	48(G),J;A(J)(H*1),I;A$3183,(H)(J*1);N$52,G;A	I,(H)(G*1);a0:
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn433(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(I)(G*1),I;O	I,I;W	a3;B	·_consts+40(SB),I;A(I)(G*1),I;O	I,I;c	a0;F	4(I),L;A(L)(G*1),L;N$24,I;A	I,I;A	L,(G)(I*1);F	8(L),I;O	L,L;A$0,L;r	I,L;U	a1;a0:B	·_consts+48(SB),I;A(I)(G*1),I;O	I,I;A$0,L;A$28159940,I;r	I,L;a1:O	L,L;c	a2;A	H,J;A	L,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn434(SB)
B	m+0(FP),G
K	40(G),$0;W	a4
T
a2:F	8(H),E;A$2,(G)(E*1)
T
a3:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a5;a4:
T
a5:
T

TEXT ·Fn4333(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F(L)(H*1),Q;F-1(Q),Q;A	Q,Q;R(Q)(G*1),Q;B	·_consts+360(SB),X;N	X,Q;R(Q)(G*1),Q;A	H,S;R(S)(G*1),S;N	S,X;R(X)(G*1),X;B	·_consts+368(SB),S;A(S)(G*1),S;AM	X,X;AM	Q,X;F(L)(X*1),Q;O	S,S;W	a0;B	G,72a;A	S,64a;A	Q,60a;P Hp277(SB);A	64a,E;O	E,E
A	l1+12(FP),H
B	72a,G
A	l0+8(FP),J
A	l2+16(FP),L
A	60a,Q;A	E,S
B	m+0(FP),E
a0:c	ac;B	·_consts+376(SB),X;B	E,I;A	Q,E;B	G,Q;M	G,G;DIVL	S;s$4,G;N	G,X;A(X)(Q*1),X;O	X,X;c	a1;F	21700320(G),S;U	a8;a1:M	E,E;a2:O	E,E;W	a6;B	·_consts+392(SB),G;A(Q)(G*1),G;B	I,E;A	L,I;A	H,L;A	G,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn3771(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a5;O	E,E;c	a3;B	32(G),H;F	28(E),G;A	E,(H)(G*1);U	a4;a3:M	E,E;a4:
A E,r0+24(FP)
T
a5:M	E,E
A E,r0+24(FP)
T
a6:F	4(E),H;A(Q)(H*1),E
A E,r0+24(FP)
T
a7:F	21700304(G),S;a8:F	8(S),G;A(G)(Q*1),G;K	L,G;c	a9;AH	aa;U	a1;a9:A	S,68a;B	I,E;A	X,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn3799(SB);C 24a,E
B	m+0(FP),G
B	32(G),I;O	E,E;W	ab
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
A	68a,S;B	I,Q;B	G,I;aa:F	12(S),G;A(G)(Q*1),G;s$4,G;B	·_consts+384(SB),X;N	G,X;A(X)(Q*1),X;O	X,X;W	a7;U	a1;ab:
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),L
A	68a,E;B	I,Q;B	G,I;U	a2;ac:P	Tdiv(SB);AA	E,E

TEXT ·Fn470(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(I)(G*1),I;O	I,I;W	a4;F	16(J),I;A(I)(G*1),I;N$-8,I;A	I,I;A(I)(G*1),I;O	I,I;c	a3;F	664(I),E;A(E)(G*1),E;O	E,E;c	a0;M	E,E;U	a2;a0:F	584(I),E;A(E)(G*1),E;O	E,E;c	a1;A$1,E;U	a2;a1:F	744(I),E;A(E)(G*1),E;O	E,E;AS	AL;R	AL,E;a2:N$8,H;O	E,E;A$2,E;A$3,J;r	J,E;A	E,(G)(H*1)
T
a3:B	·_consts+56(SB),I;A(I)(G*1),J;A$9019099,H;M	L,L;B E,(g);A J,8a;A H,12a;B L,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a5
T
a4:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a6;a5:
T
a6:
T

TEXT ·Fn475(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(I)(G*1),I;O	I,I;W	a1;F	16(J),I;A(I)(G*1),I;N$-8,I;A	I,I;A(I)(G*1),I;O	I,I;W	a0;B	·_consts+56(SB),I;A(I)(G*1),J;A$9019099,H;M	L,L;B E,(g);A J,8a;A H,12a;B L,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:F	744(I),E;A(E)(G*1),E;N$8,H;O	E,E;A$2,E;A$3,J;r	J,E;A	E,(G)(H*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn4788(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
A	80(E),H;A	H,64a;N$-16,H;A	H,68a;A	H,80(E);B E,(g);P ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a0;B	32(H),G;A	64a,X;N$-8,X;A$775,(G)(X*1);A	68a,Q;A	Q,X;A	E,(G)(X*1);B	H,E
A	l1+12(FP),J
A	l2+16(FP),H
A	l3+20(FP),L
A	l4+24(FP),I
B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn4786(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),G
A	l5+28(FP),I
A	I,I;A(G)(I*1),J;A	68a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13301(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+32(FP)
T
a1:A	64a,H;A	H,80(G);A$1,E
A E,r0+32(FP)
T

TEXT ·Fn4841(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	20(J),G;A(G)(H*1),J;O	J,J;c	a4
B	E,m+0(FP)
A	G,36a;F	104(J),G;A(G)(H*1),H;A	H,32a;B E,(g);A J,8a;P ·gcasmFwdFn36509(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;A	32a,J;A	J,G;R(H)(G*1),H;K	H,$1;W	a0;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),H;U	a3;a0:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:B	32(H),H;a3:A	36a,E;A$0,(H)(E*1);a4:
T

TEXT ·Fn4844(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	24(J),I;A	I,52a;A(I)(G*1),H;F	16(J),I;A(I)(G*1),G;Aw	G;f$30,G;j$1,G;n	G,H;s$4,H;N$64,H;A$1,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11470(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;A	E,48a;F	16(E),J;A	J,44a;B	G,E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	48a,G;F	40(G),J;A$0,(H)(J*1);A	52a,J;A(J)(H*1),J;O	J,J;c	a4
A	l0+8(FP),I
F	19(I),L;R(L)(H*1),L;AT$1,L;AH	a0;F	216(I),L;A(L)(H*1),L;O	L,L;W	a1;a0:F	32(I),L;U	a2;a1:B	·_consts(SB),Q;A(Q)(H*1),Q;N	L,Q;A	Q,Q;A(Q)(H*1),L;a2:A	L,L;A(L)(H*1),L;A	J,Q;s$4,J;A	I,I;R(I)(H*1),I;F	48(G),X;N	L,J;K	I,$1;W	ab;A	Q,I;j$3,Q;O	Q,Q;W	a9;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:N$36,G;A$27984056,(H)(G*1);A	44a,E
A E,r0+16(FP)
T
a5:AG	I;j$268435455,I;K	I,$3;AH	a7;U	a4;a6:N$64,X;A	I,L;a7:F	8(L),I;B(I)(H*1),I;F	8(X),Q;B	I,(H)(Q*1);A	L,I;B(I)(H*1),I;A	X,Q;B	I,(H)(Q*1);F	24(L),I;A	I,I;B(I)(H*1),I;F	24(X),Q;A	Q,Q;B	I,(H)(Q*1);F	16(L),I;A	I,I;B(I)(H*1),I;F	16(X),Q;A	Q,Q;B	I,(H)(Q*1);F	40(L),I;A	I,I;B(I)(H*1),I;F	40(X),Q;A	Q,Q;B	I,(H)(Q*1);F	32(L),I;A	I,I;B(I)(H*1),I;F	32(X),Q;A	Q,Q;B	I,(H)(Q*1);F	48(L),I;A	I,I;B(I)(H*1),I;F	48(X),Q;A	Q,Q;B	I,(H)(Q*1);F	56(L),I;A	I,I;B(I)(H*1),I;F	56(X),Q;A	Q,Q;B	I,(H)(Q*1);F	64(L),I;K	I,J;W	a6;U	a4;a8:AG	Q;a9:F	8(L),S;B(S)(H*1),S;F	8(X),Y;B	S,(H)(Y*1);A	L,S;B(S)(H*1),S;A	X,Y;B	S,(H)(Y*1);N$16,X;N$16,L;K	Q,$1;W	a8;U	a5;aa:N$16,X;A	I,L;ab:F	4(L),I;A	I,I;A(I)(H*1),I;A	L,Q;A(Q)(H*1),Q;F	8(L),S;A	S,S;A(S)(H*1),S;F	8(X),Y;A	Y,Y;A	S,(H)(Y*1);F	4(X),Y;A	Y,Y;A	I,(H)(Y*1);A	X,I;A	Q,(H)(I*1);O$65280,S;c	ac;A	Q,I;u(H)(I*1);ac:F	12(L),I;A	I,I;A(I)(H*1),I;F	12(X),Q;A	Q,Q;A	I,(H)(Q*1);F	16(L),I;K	I,J;W	aa;U	a4

TEXT ·Fn4856(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(G)(I*1),I;O	I,I;W	a1;F	16(J),I;A(I)(G*1),I;N$-16,I;A	I,I;A(I)(G*1),I;O	I,I;W	a0;M	J,J;A$9058008,H;A	J,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:F	104(I),E;A(G)(E*1),E;R(G)(E*1),E;N$8,H;O	E,E;A$2,E;A$3,J;r	J,E;A	E,(G)(H*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn4918(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	24(J),I;A	I,52a;A(I)(G*1),H;F	16(J),I;A(I)(G*1),G;Aw	G;f$30,G;j$1,G;n	G,H;s$4,H;N$64,H;A$1,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11470(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a3;A	E,48a;F	16(E),J;A	J,44a;B	G,E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	48a,G;F	40(G),J;A$0,(H)(J*1);A	52a,J;A(J)(H*1),J;O	J,J;c	a4
A	l0+8(FP),I
F	19(I),L;R(L)(H*1),L;AT$1,L;AH	a0;F	216(I),L;A(L)(H*1),L;O	L,L;W	a1;a0:F	32(I),L;U	a2;a1:B	·_consts(SB),Q;A(Q)(H*1),Q;N	L,Q;A	Q,Q;A(Q)(H*1),L;a2:A	L,L;A(L)(H*1),L;A	J,Q;s$4,J;A	I,I;R(I)(H*1),I;F	48(G),X;N	L,J;K	I,$1;W	ab;A	Q,I;j$3,Q;O	Q,Q;W	a9;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:N$36,G;A$27984184,(H)(G*1);A	44a,E
A E,r0+16(FP)
T
a5:AG	I;j$268435455,I;K	I,$3;AH	a7;U	a4;a6:N$64,X;A	I,L;a7:F	8(L),I;B(I)(H*1),I;F	8(X),Q;B	I,(H)(Q*1);A	L,I;B(I)(H*1),I;A	X,Q;B	I,(H)(Q*1);F	24(L),I;A	I,I;B(I)(H*1),I;F	24(X),Q;A	Q,Q;B	I,(H)(Q*1);F	16(L),I;A	I,I;B(I)(H*1),I;F	16(X),Q;A	Q,Q;B	I,(H)(Q*1);F	40(L),I;A	I,I;B(I)(H*1),I;F	40(X),Q;A	Q,Q;B	I,(H)(Q*1);F	32(L),I;A	I,I;B(I)(H*1),I;F	32(X),Q;A	Q,Q;B	I,(H)(Q*1);F	48(L),I;A	I,I;B(I)(H*1),I;F	48(X),Q;A	Q,Q;B	I,(H)(Q*1);F	56(L),I;A	I,I;B(I)(H*1),I;F	56(X),Q;A	Q,Q;B	I,(H)(Q*1);F	64(L),I;K	I,J;W	a6;U	a4;a8:AG	Q;a9:F	8(L),S;B(S)(H*1),S;F	8(X),Y;B	S,(H)(Y*1);A	L,S;B(S)(H*1),S;A	X,Y;B	S,(H)(Y*1);N$16,X;N$16,L;K	Q,$1;W	a8;U	a5;aa:N$16,X;A	I,L;ab:F	4(L),I;A	I,I;A(I)(H*1),I;A	L,Q;A(Q)(H*1),Q;F	8(L),S;A	S,S;A(S)(H*1),S;F	8(X),Y;A	Y,Y;A	S,(H)(Y*1);F	4(X),Y;A	Y,Y;A	I,(H)(Y*1);A	X,I;A	Q,(H)(I*1);O$65280,S;c	ac;A	Q,I;u(H)(I*1);ac:F	12(L),I;A	I,I;A(I)(H*1),I;F	12(X),Q;A	Q,Q;A	I,(H)(Q*1);F	16(L),I;K	I,J;W	aa;U	a4

TEXT ·Fn5140(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),I;A	G,L;n	I,G;K	G,$65536;AF	a0;P Hp18(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
F-32(L),H;A	H,80(E);B E,(g);A J,8a;P ·gcasmFwdFn5143(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),I;O	E,E;c	a1
A	l1+12(FP),E
N$8,E;A$3,(I)(E*1);U	a4;a1:B	·_consts+400(SB),L;q	L,I;C(I),I;B	64(H),L;l	L,I;AC	a6;B	56(H),L;y$4,I;B(L)(I*1),E;B	8(L)(I*1),G;B	Ty8(SB),J;l	E,J;W	a5;B(G),I;B	H,E
A	l0+8(FP),J
A	l1+12(FP),H
AD$-24;P	I;AD$24
B	m+0(FP),I
K	40(I),$0;c	a3;a2:
T
a3:B	I,H;a4:N$32,80(H)
T
a5:B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:U	a7

TEXT ·Fn5141(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),I;A	G,L;n	I,G;K	G,$65536;AF	a0;P Hp18(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
F-32(L),H;A	H,80(E);B E,(g);A J,8a;P ·gcasmFwdFn5143(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),I;O	E,E;c	a1
A	l1+12(FP),E
N$8,E;A$3,(I)(E*1);U	a4;a1:B	·_consts+408(SB),L;q	L,I;C(I),I;B	64(H),L;l	L,I;AC	a6;B	56(H),L;y$4,I;B(L)(I*1),E;B	8(L)(I*1),G;B	Ty8(SB),J;l	E,J;W	a5;B(G),I;B	H,E
A	l0+8(FP),J
A	l1+12(FP),H
AD$-24;P	I;AD$24
B	m+0(FP),I
K	40(I),$0;c	a3;a2:
T
a3:B	I,H;a4:N$32,80(H)
T
a5:B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:U	a7

TEXT ·Fn5142(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),I;A	G,L;n	I,G;K	G,$65536;AF	a0;P Hp18(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
F-32(L),H;A	H,80(E);B E,(g);A J,8a;P ·gcasmFwdFn5143(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),I;O	E,E;c	a1
A	l1+12(FP),E
N$8,E;A$3,(I)(E*1);U	a4;a1:B	·_consts+416(SB),L;q	L,I;C(I),I;B	64(H),L;l	L,I;AC	a6;B	56(H),L;y$4,I;B(L)(I*1),E;B	8(L)(I*1),G;B	Ty8(SB),J;l	E,J;W	a5;B(G),I;B	H,E
A	l0+8(FP),J
A	l1+12(FP),H
AD$-24;P	I;AD$24
B	m+0(FP),I
K	40(I),$0;c	a3;a2:
T
a3:B	I,H;a4:N$32,80(H)
T
a5:B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:U	a7

TEXT ·Fn5152(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),L;A	L,60a;F-16(L),I;A	I,80(E);F	28(J),Q;A(Q)(G*1),J;B	·_consts+424(SB),Q;A(Q)(G*1),Q;F-12(L),X;A	Q,(G)(X*1);A	I,Q;F-4(L),X;A	X,(G)(Q*1);A$9242667,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:A	60a,E;A	E,80(G)
T

TEXT ·Fn5202(SB),$56-8
D
B m+0(FP),E
B	32(E),H;q	·_consts+432(SB),H;A(H),J;O	J,J;c	a0;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;q	·_consts+432(SB),H;A(H),J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;q	·_consts+432(SB),H;A$0,(H);a0:B E,(g);P ·gcasmFwdFn11440(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G;q	·_consts+432(SB),G;A	E,(G);A	E,J;M	L,L;A	L,I;B	H,E;A$8,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn13253(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a1:
T

TEXT ·Fn522(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),L;A	L,60a;F-16(L),I;A	I,80(E);F	28(J),Q;A(Q)(G*1),J;B	·_consts+64(SB),Q;A(Q)(G*1),Q;F-12(L),X;A	Q,(G)(X*1);A	I,Q;F-4(L),X;A	X,(G)(Q*1);A$9242667,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:A	60a,E;A	E,80(G)
T

TEXT ·Fn5283(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);A$3922,J;B E,(g);A J,8a;P ·gcasmFwdFn11029(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;A$27990432,J;A$16,H;A$501,L;M	I,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn13253(SB)
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+16(FP)
T
a1:B	32(G),H;B	·_consts+440(SB),G;B$0,(H)(G*1);B	·_consts+448(SB),G;B$0,(H)(G*1);B	·_consts+456(SB),G;Aa$65,(H)(G*1);B	·_consts+464(SB),G;AB$0,(H)(G*1);M	E,E
A E,r0+16(FP)
T

TEXT ·Fn5407(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),G;A	G,60a;A(G)(H*1),G;F	16(J),I;A(I)(H*1),H;Aw	H;f$30,H;j$1,H;n	H,G;s$4,G;F	144(G),J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,56a;A	E,J;A$96,L;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	56a,J;N$96,J;A	J,52a
B	m+0(FP),E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	56a,G;F	120(G),J;A$0,(H)(J*1);A	60a,J;A(J)(H*1),J;O	J,J;c	a4
A	l0+8(FP),I
F	19(I),L;R(L)(H*1),L;AT$1,L;AH	a0;F	216(I),L;A(L)(H*1),L;O	L,L;W	a1;a0:F	32(I),L;U	a2;a1:B	·_consts(SB),Q;A(Q)(H*1),Q;N	L,Q;A	Q,Q;A(Q)(H*1),L;a2:A	L,L;A(L)(H*1),L;A	J,Q;s$4,J;A	I,I;R(I)(H*1),I;n$-128,G;N	L,J;K	I,$1;W	ab;A	Q,I;j$3,Q;O	Q,Q;W	a9;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:A	52a,E
A E,r0+16(FP)
T
a5:AG	I;j$268435455,I;K	I,$3;AH	a7;U	a4;a6:N$64,G;A	I,L;a7:F	8(L),I;B(I)(H*1),I;F	8(G),Q;B	I,(H)(Q*1);A	L,I;B(I)(H*1),I;A	G,Q;B	I,(H)(Q*1);F	24(L),I;A	I,I;B(I)(H*1),I;F	24(G),Q;A	Q,Q;B	I,(H)(Q*1);F	16(L),I;A	I,I;B(I)(H*1),I;F	16(G),Q;A	Q,Q;B	I,(H)(Q*1);F	40(L),I;A	I,I;B(I)(H*1),I;F	40(G),Q;A	Q,Q;B	I,(H)(Q*1);F	32(L),I;A	I,I;B(I)(H*1),I;F	32(G),Q;A	Q,Q;B	I,(H)(Q*1);F	48(L),I;A	I,I;B(I)(H*1),I;F	48(G),Q;A	Q,Q;B	I,(H)(Q*1);F	56(L),I;A	I,I;B(I)(H*1),I;F	56(G),Q;A	Q,Q;B	I,(H)(Q*1);F	64(L),I;K	I,J;W	a6;U	a4;a8:AG	Q;a9:F	8(L),X;B(X)(H*1),X;F	8(G),S;B	X,(H)(S*1);A	L,X;B(X)(H*1),X;A	G,S;B	X,(H)(S*1);N$16,G;N$16,L;K	Q,$1;W	a8;U	a5;aa:N$16,G;A	I,L;ab:F	4(L),I;A	I,I;A(I)(H*1),I;A	L,Q;A(Q)(H*1),Q;F	8(L),X;A	X,X;A(X)(H*1),X;F	8(G),S;A	S,S;A	X,(H)(S*1);F	4(G),S;A	S,S;A	I,(H)(S*1);A	G,I;A	Q,(H)(I*1);O$65280,X;c	ac;A	Q,I;u(H)(I*1);ac:F	12(L),I;A	I,I;A(I)(H*1),I;F	12(G),Q;A	Q,Q;A	I,(H)(Q*1);F	16(L),I;K	I,J;W	aa;U	a4

TEXT ·Fn5432(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A(G)(H*1),J;F	4(J),G;A(G)(H*1),G;AT$6,G;AJ	a0;A	J,I;A(I)(H*1),L;F-1(L),Q;A	Q,(H)(I*1);K	L,$1;W	a0;AT$7,G;AJ	a2
B	E,m+0(FP)
B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;W	a1;a0:
T
a1:
T
a2:B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
T

TEXT ·Fn5453(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	4(J),L;A(L)(I*1),L;A(I)(L*1),L;A(L)(I*1),J;F	864(J),L;A(L)(I*1),L;N$48,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a3;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a2
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:N$32,80(H);O	E,E;A$0,E;A$-1,H;r	H,E
A E,r0+16(FP)
T
a2:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn5454(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	4(J),L;A(I)(L*1),L;A(L)(I*1),L;O	L,L;c	a1;A	L,L;A(L)(I*1),J;F	864(J),L;A(L)(I*1),L;N$176,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty3(SB),I;l	Q,I;W	a3
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;c	a2
T
a1:B	E,H;a2:N$32,80(H)
T
a3:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn5455(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a4;a0:B	32(E),I;F-32(Q),L;A	L,80(E);F	4(J),L;A(L)(I*1),L;A(I)(L*1),L;A(L)(I*1),J;F	864(J),L;A(L)(I*1),L;N$136,L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a3;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty5(SB),I;l	Q,I;W	a2
B	E,m+0(FP)
B(G),H;P	H
B	m+0(FP),H
K	40(H),$0;c	a1;M	E,E
A E,r0+16(FP)
T
a1:N$32,80(H);j$1,E
A E,r0+16(FP)
T
a2:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);a4:AA	E,E;U	a4

TEXT ·Fn5754(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(G)(I*1),I;O	I,I;W	a1;F	16(J),I;A(I)(G*1),I;F	20(I),Q;A(G)(Q*1),Q;A(Q)(G*1),Q;n	Q,I;A	I,I;A(I)(G*1),H;O	H,H;c	a0;F	269(H),I;R(G)(I*1),G;AT$0,G;AH	a0;A$27992456,J;A$4,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13311(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;a0:
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn5860(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),G;A	H,I;n	G,H;K	H,$65536;AF	a0;P Hp18(SB);U	a5;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F-32(I),H;A	H,80(E);B E,(g);A J,8a;P ·gcasmFwdFn5891(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a1;O	E,E;W	a2;B	32(H),I;q	·_consts+472(SB),I;C(I),I;B	64(H),L;l	L,I;AC	a4;B	56(H),L;y$4,I;B(L)(I*1),E;B	8(L)(I*1),G;B	Ty5(SB),J;l	E,J;W	a3;B(G),I;B	H,E
A	l0+8(FP),J
AD$-24;P	I;AD$24
B	m+0(FP),H
K	40(H),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:N$32,80(H)
A E,r0+16(FP)
T
a3:B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:U	a5

TEXT ·Fn594(SB),$72-20
D
B m+0(FP),E
B l0+8(FP),J
t	AL,(E);l	J,$7;AC	a0;M	E,E;U	a2;a0:
B	E,m+0(FP)
B	32(E),G;B	·_consts+72(SB),I;F(I)(J*4),I;A	I,I;A(I)(G*1),J;A	J,60a;A$2,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn19043(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1;O	E,E;W	a2;B	32(G),I;B	·_consts+80(SB),Q;A(Q)(I*1),J;B	·_consts+88(SB),Q;A(Q)(I*1),L;B	G,E;A	60a,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn18049(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:
A E,r0+16(FP)
T

TEXT ·Fn5992(SB),$56-32
D
B m+0(FP),E
B l0+8(FP),J
B l1+16(FP),H
B	32(E),I;B	·_consts+480(SB),Q;q	I,Q;B	·_consts+488(SB),X;R(I)(X*1),X;C(Q),Q;O	X,X;W	a0
B	J,l0+8(FP)
B	H,l1+16(FP)
B	Q,40a;B	·_consts+496(SB),H;A$0,(I)(H*1);B E,(g);P ·gcasmFwdFn5958(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),I;q	·_consts+488(SB),I;AB$1,(I)
B	l1+16(FP),H
B	l0+8(FP),J
B	40a,Q;a0:B	64(E),I;l	I,Q;AC	a3;B	56(E),I;y$4,Q;B(I)(Q*1),X;B	8(I)(Q*1),G;B	Ty20(SB),I;l	X,I;W	a2;B(G),I;B	H,L;B	J,H;A$27992992,J;AD$-8;P	I;AD$8
B	m+0(FP),I
K	40(I),$0;W	a1
B E,r0+24(FP)
T
a1:M	E,E
B E,r0+24(FP)
T
a2:B	X,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a3:P	Tbnd(SB);AA	E,E

TEXT ·Fn6039(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;N$28,J;A(G)(J*1),J;O	J,J;W	a1;B	·_consts+504(SB),J;R(G)(J*1),J;O	J,J;c	a0
A	H,l1+12(FP)
B E,(g);P ·Fn14260(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$27996072,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),E;B	·_consts+504(SB),H;A$0,(E)(H*1)
A	l1+12(FP),H
N$8,H;A$3,(E)(H*1)
T
a0:F	8(H),E;A$2,(G)(E*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn6279(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	24(J),I;R(G)(I*1),I;K	I,$8;W	a0;F	16(J),I;A(I)(G*1),I;N$-8,I;A	I,I;A(I)(G*1),L;O	L,L;c	a0;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn6475(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a0:B	·_consts+512(SB),I;A(I)(G*1),J;A$8421528,H;M	L,L;B E,(g);A J,8a;A H,12a;B L,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:B	32(G),E
A	l1+12(FP),H
N$8,H;A$2,(E)(H*1)
T

TEXT ·Fn6281(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	24(J),I;R(G)(I*1),I;K	I,$8;W	a0;F	16(J),I;A(I)(G*1),I;N$-8,I;A	I,I;A(I)(G*1),L;O	L,L;c	a0;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn6477(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a0:B	·_consts+512(SB),I;A(I)(G*1),J;A$8421528,H;M	L,L;B E,(g);A J,8a;A H,12a;B L,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:B	32(G),E
A	l1+12(FP),H
N$8,H;A$2,(E)(H*1)
T

TEXT ·Fn6282(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	24(J),I;R(G)(I*1),I;K	I,$8;W	a0;F	16(J),I;A(I)(G*1),I;N$-8,I;A	I,I;A(I)(G*1),L;O	L,L;c	a0;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn6478(SB)
B	m+0(FP),G
K	40(G),$0;W	a1
T
a0:B	·_consts+512(SB),I;A(I)(G*1),J;A$8421528,H;M	L,L;B E,(g);A J,8a;A H,12a;B L,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:B	32(G),E
A	l1+12(FP),H
N$8,H;A$2,(E)(H*1)
T

TEXT ·Fn6489(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);M	H,H;A	H,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn6486(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;O	E,E;W	a3;B	32(G),I
A	l0+8(FP),Q
A	Q,Q;A(I)(Q*1),J;B	G,E
A	l1+12(FP),H
A	l2+16(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11217(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+24(FP)
T
a1:O	E,E;Ac	a2;B	32(G),H
A	l0+8(FP),G
N$192,G;N	E,(H)(G*1);a2:
A	l2+16(FP),H
K	E,H;c	a4;a3:A$-1,H;a4:A	H,E
A E,r0+24(FP)
T

TEXT ·Fn6533(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
O	Q,Q;c	a0;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn6503(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;U	a1;a0:M	Q,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn6497(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+32(FP)
T
a2:
A E,r0+32(FP)
T

TEXT ·Fn6534(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
O	Q,Q;c	a0;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn6497(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;U	a1;a0:M	Q,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn6535(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+32(FP)
T
a2:
A E,r0+32(FP)
T

TEXT ·Fn6539(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
O	Q,Q;c	a0;M	Q,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn6528(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;U	a1;a0:M	Q,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn6507(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+32(FP)
T
a2:
A E,r0+32(FP)
T

TEXT ·Fn682(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;U	a1;a0:u	J;u	H;a1:A	J,I;R(I)(G*1),I;A	H,L;R(L)(G*1),L;A	I,Q;w	L,I;O	I,I;c	a2;K	L,Q;c	a0;A$-1,E;A$1,H;As	H,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn683(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);O	L,L;c	a0;B	32(E),G;U	a2;a0:M	E,E
A E,r0+24(FP)
T
a1:AG	L;u	J;u	H;a2:A	J,I;R(I)(G*1),I;A	H,Q;R(Q)(G*1),Q;K	Q,I;W	a3;K	L,$1;W	a1;U	a0;a3:A$-1,E;A$1,H;As	H,E
A E,r0+24(FP)
T

TEXT ·Fn6980(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
K	I,$-559038242;c	a1;O	I,I;c	a0;A	H,J;A	L,H;A$1,L;A$5283,I;M	Q,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn6982(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:M	J,J;A	J,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn6976(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a1:A	H,J;A	L,H;A$1,L;A$5282,I;M	Q,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn6982(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn7034(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	8(J),Q;B(Q)(G*1),X;Al	X,X;W	a0;A	Q,68a;B E,(g);A J,8a;P ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),G;A	68a,H;B(H)(G*1),X
A	l0+8(FP),J
a0:B	·_consts+520(SB),Q;A(Q)(G*1),Q;B	·_consts+528(SB),S;A(S)(G*1),S;w	X,S;F(Q)(S*4),S;A	S,S;A(S)(G*1),S;K	S,$-1;c	a1;F(Q)(S*1),Y;F	24(Y),Y;A	Y,Y;A(Y)(G*1),Y;N	Q,S;K	J,Y;c	a6;A	Q,60a;B	X,72a;U	a7;a1:M	H,H;a2:O	H,H;c	a5;A	H,Q;A(G)(Q*1),Q;F	16(Q),X;A(G)(X*1),X;B	·_consts+536(SB),S;A(G)(S*1),S;K	S,X;c	a4;M	J,J;A$2,H;A$8987338,L;A	J,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;M	E,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T
a4:F	20(Q),H;A(G)(H*1),E
A E,r0+16(FP)
T
a5:M	E,E
A E,r0+16(FP)
T
a6:A	S,H;U	a2;a7:F	16(S),V;B(G)(V*1),V;l	V,X;W	a8;O	Y,Y;c	a8;F	16(Y),V;A(V)(G*1),L;F	16(J),V;A(V)(G*1),V;K	V,L;W	a8;A	S,64a;F	20(Y),G;F	20(J),H;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),G
B	32(G),I;O	E,E;c	aa;B	G,E
A	l0+8(FP),J
A	60a,Q;B	72a,X;A	64a,S;B	I,G;a8:N$12,S;A(S)(G*1),S;K	S,$-1;c	a9;F(S)(Q*1),Y;F	24(Y),Y;A	Y,Y;A(G)(Y*1),Y;N	Q,S;K	J,Y;W	a7;U	a6;a9:M	H,H;U	a2;aa:B	G,E;B	I,G;A	64a,S;U	a6

TEXT ·Fn7398(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);A	J,G;A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13408(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;B	·_consts+544(SB),I;A$0,(G)(I*1);B	·_consts+552(SB),I;A(G)(I*1),Q;K	Q,$5592;W	a0;A$0,(G)(I*1);a0:B	·_consts+560(SB),I;A$0,(G)(I*1);A$27822984,J;M	H,H;A$120,L;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);M	E,E
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn7455(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),L;A	L,60a;F-16(L),I;A	I,80(E);F	28(J),Q;A(Q)(G*1),J;B	·_consts+568(SB),Q;A(Q)(G*1),Q;F-12(L),X;A	Q,(G)(X*1);A	I,Q;F-4(L),X;A	X,(G)(Q*1);A$9242667,H;A	I,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a0
T
a0:A	60a,E;A	E,80(G)
T

TEXT ·Fn746(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F	28(J),G;q	32(E),G;K(G),$0;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;W	a1
T
a0:
A	H,l1+12(FP)
B E,(g);P ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),G
A	l1+12(FP),J
F	8(J),Q;A$775,(G)(Q*1);A	J,Q;A	E,(G)(Q*1);B	H,E;A$8851052,H;A$13,L;A$24559936,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l1+12(FP),J
A$8680251,H;A$13,L;A$3053004,I;B E,(g);A J,8a;A H,12a;A L,16a;B I,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn7507(SB),$88-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
B	32(E),G;A	80(E),X;A	X,76a;F-16(X),S;A	S,80(E);A	S,Y;A	H,(G)(Y*1);F	4(H),Y;A(G)(Y*1),Y;N$-8,X;O$64,Y;A$262,Y;A$6,V;r	V,Y;A	Y,(G)(X*1);A	S,H;A	L,I;M	L,L;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn7515(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+32(FP)
T
a0:A	76a,H;A	H,80(G)
A E,r0+32(FP)
T

TEXT ·Fn7509(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);B E,(g);A J,8a;P ·gcasmFwdFn13600(SB)
B	m+0(FP),E
K	40(E),$0;W	a0
A	l0+8(FP),J
N$-72,J;B E,(g);A J,8a;P ·gcasmFwdFn7492(SB)
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H
A	l0+8(FP),G
N$-64,G;A	G,G;A(G)(H*1),J;O	J,J;c	a1;F	4(J),G;R(H)(G*1),G;AT$6,G;AJ	a1;A	J,G;A(G)(H*1),I;F-1(I),L;A	L,(H)(G*1);K	I,$1;W	a1;B E,(g);A J,8a;P ·gcasmFwdFn13315(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:
T
a1:
T

TEXT ·Fn7533(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
F	32(I),G;q	32(E),G;A(G),J;M	H,H;A$9205761,L;A	H,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn15378(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;A	E,60a
A	l3+20(FP),J
A	E,H;B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15399(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0
A	l2+16(FP),G
K	G,$1;W	a1;A	60a,J;A$8991167,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn7534(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;W	a0;A	60a,J;A	E,H;A$8796988,L;A$8879606,I;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn15420(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+24(FP)
T
a1:A	60a,E
A E,r0+24(FP)
T

TEXT ·Fn7618(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A(G)(H*1),J;A	J,36a;A	J,G;A(G)(H*1),G;F-1(G),I;K	I,$2;AC	a0;K	G,$4;W	a2;F	12(J),G;U	a1;a0:F	12(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H;A	36a,G;F	12(G),I;A	I,G;a1:A	G,G;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;A	36a,J;a2:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;W	a3
T
a3:
T

TEXT ·Fn7627(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A(G)(H*1),J;A	J,36a;A	J,G;A(G)(H*1),G;F-1(G),I;K	I,$2;AC	a0;K	G,$4;W	a2;F	12(J),G;A	G,I;U	a1;a0:F	12(J),G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H;A	36a,G;F	12(G),I;a1:A	I,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,J;a2:B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
T
a3:
T

TEXT ·Fn7637(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);A$27997528,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13251(SB);C 24a,E
B	m+0(FP),G
B	32(G),I;O	E,E;W	a3
A	l0+8(FP),Q
O	Q,Q;W	a0;M	H,H;U	a4;a0:N$64,Q;A(Q)(I*1),J;O	J,J;W	a1;M	H,H;U	a4;a1:B	G,E
A	l1+12(FP),H
A	l2+16(FP),L
B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13251(SB);C 24a,E;O	E,E;W	a2;M	H,H;U	a4;a2:
B	m+0(FP),H
B	32(H),I;a3:A	E,H;A(H)(I*1),H;a4:A	H,E
A E,r0+24(FP)
T

TEXT ·Fn7669(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,G;A(G)(H*1),J;A	J,32a;A	J,G;A(G)(H*1),G;O	G,G;c	a0;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H;A	32a,J;a0:F	4(J),G;A(G)(H*1),G;O	G,G;c	a1;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H;A	32a,J;a1:F	24(J),G;A(G)(H*1),H;O	H,H;c	a2;A	G,36a;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;B	32(E),H;A	36a,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a3;A	32a,J;a2:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;W	a3
T
a3:
T

TEXT ·Fn7685(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
F	8(J),G;q	32(E),G;A(G),G;O	G,G;W	a0;M	L,L;U	a2;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	L,l2+16(FP)
A	G,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E;O	E,E;c	a1;M	L,L;U	a2;a1:
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),I
N$36,I;A(I)(G*1),I
A	l2+16(FP),H
A	H,L;w	I,L;O	L,L;AV	DIB;R	DIB,L;O	H,H;c	a2;O	I,I;c	a2;N$8,I;A(I)(G*1),J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E;O	E,E;AV	DL;R	DL,L;a2:A	L,E
A E,r0+24(FP)
T

TEXT ·Fn7692(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;F	1(E),L
B	m+0(FP),E
A	l0+8(FP),J
A$58,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn37984(SB);C 24a,E;O	E,E;W	a0
A	l0+8(FP),J
U	a1;a0:
A	l0+8(FP),J
K	E,J;W	a2;a1:
B	m+0(FP),E
B	32(E),E
A	l1+12(FP),H
A	H,H;A	J,(E)(H*1)
A	l2+16(FP),H
A	H,H;A$0,(E)(H*1)
T
a2:A	E,60a;A	E,H;n	J,H
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11472(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;c	a3
T
a3:B	32(G),H
A	l2+16(FP),G
A	G,G;A	E,(H)(G*1)
A	l1+12(FP),E
A	E,E;A	60a,G;u	G;A	G,(H)(E*1)
T

TEXT ·Fn7872(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),G;A	G,60a;A(G)(H*1),G;F	16(J),I;A(I)(H*1),H;Aw	H;f$30,H;j$1,H;n	H,G;s$4,G;F	304(G),J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,56a;A	E,J;A$256,L;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	56a,J;N$256,J;A	J,52a
B	m+0(FP),E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	56a,G;F	280(G),J;A$0,(H)(J*1);A	60a,J;A(J)(H*1),J;O	J,J;c	a4
A	l0+8(FP),I
F	19(I),L;R(L)(H*1),L;AT$1,L;AH	a0;F	216(I),L;A(L)(H*1),L;O	L,L;W	a1;a0:F	32(I),L;U	a2;a1:B	·_consts(SB),Q;A(Q)(H*1),Q;N	L,Q;A	Q,Q;A(Q)(H*1),L;a2:A	L,L;A(L)(H*1),L;A	J,Q;s$4,J;A	I,I;R(I)(H*1),I;N$288,G;N	L,J;K	I,$1;W	ab;A	Q,I;j$3,Q;O	Q,Q;W	a9;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:A	52a,E
A E,r0+16(FP)
T
a5:AG	I;j$268435455,I;K	I,$3;AH	a7;U	a4;a6:N$64,G;A	I,L;a7:F	8(L),I;B(I)(H*1),I;F	8(G),Q;B	I,(H)(Q*1);A	L,I;B(I)(H*1),I;A	G,Q;B	I,(H)(Q*1);F	24(L),I;A	I,I;B(I)(H*1),I;F	24(G),Q;A	Q,Q;B	I,(H)(Q*1);F	16(L),I;A	I,I;B(I)(H*1),I;F	16(G),Q;A	Q,Q;B	I,(H)(Q*1);F	40(L),I;A	I,I;B(I)(H*1),I;F	40(G),Q;A	Q,Q;B	I,(H)(Q*1);F	32(L),I;A	I,I;B(I)(H*1),I;F	32(G),Q;A	Q,Q;B	I,(H)(Q*1);F	48(L),I;A	I,I;B(I)(H*1),I;F	48(G),Q;A	Q,Q;B	I,(H)(Q*1);F	56(L),I;A	I,I;B(I)(H*1),I;F	56(G),Q;A	Q,Q;B	I,(H)(Q*1);F	64(L),I;K	I,J;W	a6;U	a4;a8:AG	Q;a9:F	8(L),X;B(X)(H*1),X;F	8(G),S;B	X,(H)(S*1);A	L,X;B(X)(H*1),X;A	G,S;B	X,(H)(S*1);N$16,G;N$16,L;K	Q,$1;W	a8;U	a5;aa:N$16,G;A	I,L;ab:F	4(L),I;A	I,I;A(I)(H*1),I;A	L,Q;A(Q)(H*1),Q;F	8(L),X;A	X,X;A(X)(H*1),X;F	8(G),S;A	S,S;A	X,(H)(S*1);F	4(G),S;A	S,S;A	I,(H)(S*1);A	G,I;A	Q,(H)(I*1);O$65280,X;c	ac;A	Q,I;u(H)(I*1);ac:F	12(L),I;A	I,I;A(I)(H*1),I;F	12(G),Q;A	Q,Q;A	I,(H)(Q*1);F	16(L),I;K	I,J;W	aa;U	a4

TEXT ·Fn8036(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;B	·_consts+576(SB),G;A(G)(H*1),J;O	J,J;c	a2;F	4(J),G;R(H)(G*1),G;AT$6,G;AJ	a0;A	J,G;A(G)(H*1),I;F-1(I),L;A	L,(H)(G*1);K	I,$1;W	a0
B	E,m+0(FP)
B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),H;a0:q	·_consts+576(SB),H;A$0,(H);U	a2;a1:M	E,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn8101(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
t	AL,(E);B E,(g);P ·gcasmFwdFn11443(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;W	a0;A	E,36a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn13459(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:M	E,E
A E,r0+24(FP)
T
a1:B	32(H),H
A	l1+12(FP),G
A	G,G;A(H)(G*1),G;A	G,J;u(H)(J*1);A	36a,E;F	80(E),J;q	H,J;F	64(E),I;F	56(E),L;F	48(E),Q
A	l2+16(FP),X
O	X,X;AS(J);A$23400128,(H)(I*1);A$776,(H)(L*1);A	G,(H)(Q*1)
A E,r0+24(FP)
T

TEXT ·Fn8116(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(I)(G*1),I;O	I,I;W	a1;F	16(J),I;A(G)(I*1),I;F-4128(I),Q;A	Q,Q;A(G)(Q*1),Q;O	Q,Q;W	a0;M	J,J;A$9022530,H;A	J,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:F-4100(I),E;A	E,E;R(G)(E*1),E;N$8,H;O	E,E;A$2,E;A$3,J;r	J,E;A	E,(G)(H*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn8196(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(G)(I*1),I;O	I,I;W	a1;F	16(J),I;A(I)(G*1),I;N$-4128,I;A	I,I;A(I)(G*1),J;O	J,J;W	a0;M	J,J;A$9022530,H;A	J,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:
A	H,l1+12(FP)
B E,(g);A J,8a;P ·gcasmFwdFn11228(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a2;B	32(H),H
A	l1+12(FP),G
F	8(G),J;A$4,(H)(J*1);A	G,G;C	E,E;B	E,(H)(G*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn8318(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(I)(G*1),I;O	I,I;W	a1;F	16(J),I;A(I)(G*1),I;F-16(I),Q;A	Q,Q;A(Q)(G*1),Q;F	16(Q),X;A(X)(G*1),X;O	X,X;c	a0;A	Q,Q;A(Q)(G*1),Q;N$-12,I;A	I,I;A(I)(G*1),L;A	H,J;A	Q,H;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn8303(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:F	8(H),E;A$1,(G)(E*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn8341(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	48(J),I;A(I)(G*1),I;N$-16,I;A	I,I;A(I)(G*1),I;F	20(I),Q;R(G)(Q*1),Q;AT$0,Q;AJ	a1;F	16(I),H;A(G)(H*1),H;O	H,H;W	a0;M	E,E
A E,r0+16(FP)
T
a0:A	I,H;A(H)(G*1),E
A E,r0+16(FP)
T
a1:
B	E,m+0(FP)
B	·_consts+584(SB),I;A(I)(G*1),J;A$9477748,H;M	L,L;B E,(g);A J,8a;A H,12a;B L,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a2;M	E,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn8377(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(I)(G*1),I;O	I,I;W	a1;F	16(J),I;A(G)(I*1),I;F-56(I),Q;A	Q,Q;A(G)(Q*1),Q;K	Q,$-1;W	a0;M	J,J;A$9057933,H;A	J,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:F-88(I),E;A	E,E;R(G)(E*1),E;N$8,H;O	E,E;A$2,E;A$3,J;r	J,E;A	E,(G)(H*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn841(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),G;A	G,60a;A(G)(H*1),G;F	16(J),I;A(I)(H*1),H;Aw	H;f$30,H;j$1,H;n	H,G;s$4,G;F	136(G),J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;W	a3;A	E,56a;A	E,J;A$88,L;B	H,E;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;P Hp10(SB);A	56a,J;N$88,J;A	J,52a
B	m+0(FP),E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),G
K	40(G),$0;W	a3;B	32(G),H;A	56a,G;F	112(G),J;A$0,(H)(J*1);A	60a,J;A(J)(H*1),J;O	J,J;c	a4
A	l0+8(FP),I
F	19(I),L;R(L)(H*1),L;AT$1,L;AH	a0;F	216(I),L;A(L)(H*1),L;O	L,L;W	a1;a0:F	32(I),L;U	a2;a1:B	·_consts(SB),Q;A(Q)(H*1),Q;N	L,Q;A	Q,Q;A(Q)(H*1),L;a2:A	L,L;A(L)(H*1),L;A	J,Q;s$4,J;A	I,I;R(I)(H*1),I;N$120,G;N	L,J;K	I,$1;W	ab;A	Q,I;j$3,Q;O	Q,Q;W	a9;U	a5;a3:M	E,E
A E,r0+16(FP)
T
a4:A	52a,E
A E,r0+16(FP)
T
a5:AG	I;j$268435455,I;K	I,$3;AH	a7;U	a4;a6:N$64,G;A	I,L;a7:F	8(L),I;B(I)(H*1),I;F	8(G),Q;B	I,(H)(Q*1);A	L,I;B(I)(H*1),I;A	G,Q;B	I,(H)(Q*1);F	24(L),I;A	I,I;B(I)(H*1),I;F	24(G),Q;A	Q,Q;B	I,(H)(Q*1);F	16(L),I;A	I,I;B(I)(H*1),I;F	16(G),Q;A	Q,Q;B	I,(H)(Q*1);F	40(L),I;A	I,I;B(I)(H*1),I;F	40(G),Q;A	Q,Q;B	I,(H)(Q*1);F	32(L),I;A	I,I;B(I)(H*1),I;F	32(G),Q;A	Q,Q;B	I,(H)(Q*1);F	48(L),I;A	I,I;B(I)(H*1),I;F	48(G),Q;A	Q,Q;B	I,(H)(Q*1);F	56(L),I;A	I,I;B(I)(H*1),I;F	56(G),Q;A	Q,Q;B	I,(H)(Q*1);F	64(L),I;K	I,J;W	a6;U	a4;a8:AG	Q;a9:F	8(L),X;B(X)(H*1),X;F	8(G),S;B	X,(H)(S*1);A	L,X;B(X)(H*1),X;A	G,S;B	X,(H)(S*1);N$16,G;N$16,L;K	Q,$1;W	a8;U	a5;aa:N$16,G;A	I,L;ab:F	4(L),I;A	I,I;A(I)(H*1),I;A	L,Q;A(Q)(H*1),Q;F	8(L),X;A	X,X;A(X)(H*1),X;F	8(G),S;A	S,S;A	X,(H)(S*1);F	4(G),S;A	S,S;A	I,(H)(S*1);A	G,I;A	Q,(H)(I*1);O$65280,X;c	ac;A	Q,I;u(H)(I*1);ac:F	12(L),I;A	I,I;A(I)(H*1),I;F	12(G),Q;A	Q,Q;A	I,(H)(Q*1);F	16(L),I;K	I,J;W	aa;U	a4

TEXT ·Fn8425(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(I)(G*1),I;O	I,I;W	a1;F	16(J),I;A(G)(I*1),I;F-56(I),Q;A	Q,Q;A(G)(Q*1),Q;K	Q,$-1;W	a0;M	J,J;A$9057933,H;A	J,L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),G
K	40(G),$0;W	a2
T
a0:F-24(I),E;A	E,E;R(G)(E*1),E;N$8,H;O	E,E;A$2,E;A$3,J;r	J,E;A	E,(G)(H*1)
T
a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn8708(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
F	28(J),G;q	32(E),G;K(G),$0;c	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;W	a1
T
a0:
A	H,l1+12(FP)
B E,(g);P ·gcasmFwdFn10899(SB);C 8a,E
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:B	32(H),H
A	l1+12(FP),G
A	G,J;A	E,(H)(J*1);F	4(E),J;R(H)(J*1),J;AT$6,J;AH	a3;F	8(G),E;A$6,(H)(E*1)
T
a3:A	E,E;u(H)(E*1);F	8(G),E;A$262,(H)(E*1)
T

TEXT ·Fn874(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;M	H,H;U	a1;a0:N$16,H;a1:B	·_consts+96(SB),I;N	H,I;A(G)(I*1),I;O	I,I;c	a2;A	H,44a;A	J,H;A	I,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E;O	E,E;c	a3
B	m+0(FP),E
B	32(E),G;A	44a,H
A	l0+8(FP),J
a2:K	H,$240;W	a0;M	E,E
A E,r0+16(FP)
T
a3:A	44a,E;N$27969728,E
A E,r0+16(FP)
T

TEXT ·Fn8938(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	4(J),I;A	I,52a;A(I)(G*1),L;A	L,44a;F	4(L),Q;A(Q)(G*1),J;O	J,J;c	a0;A	Q,48a;A$3,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11207(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),G;A	48a,I;A$0,(G)(I*1);A	44a,L;a0:A	L,I;B	I,56a;A(I)(G*1),J;A$3,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11207(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;B	56a,G;A$0,(H)(G*1);A	44a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;W	a1;B	32(H),H;A	52a,G;A$0,(H)(G*1);M	E,E
A E,r0+16(FP)
T
a1:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn8980(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C	J,H;A$2091007,G;f	H,G;B	32(E),I;K	J,$20;BM	DIB;R	DIB,L;j	G,L;AT$0,L;AJ	a2;B	·_consts+600(SB),H;R(H)(I*1),H;C	J,G;AT$2,H;AJ	a0;B	·_consts+608(SB),H;A(I)(H*1),H;B	·_consts+616(SB),L;A(L)(I*1),L;w	J,L;F(H)(L*4),J;A	J,J;A(J)(I*1),J;K	J,$-1;W	a6;M	J,J;U	a5;a0:B	·_consts+624(SB),H;A(I)(H*1),H;l	H,G;AC	a1;B	·_consts+608(SB),H;s$4,J;N(I)(H*1),J;F	8(J),H;R(H)(I*1),H;O	H,H;W	a5;a1:M	E,E;U	a3;a2:B	·_consts+592(SB),H;F(H)(J*4),H;A	H,H;A(H)(I*1),E
A E,r0+16(FP)
T
a3:O	E,E;W	a4;A$8781707,E
A E,r0+16(FP)
T
a4:A	E,H;A(I)(H*1),H;A(H)(I*1),E
A E,r0+16(FP)
T
a5:A	J,E;U	a3;a6:F(J)(H*1),L;F	16(L),L;A	L,L;B(I)(L*1),L;F(J)(H*1),Q;l	L,G;W	a7;F(J)(H*1),L;F	24(L),L;A	L,L;A(I)(L*1),L;O	L,L;c	a8;a7:F(J)(H*1),J;F	12(J),J;A	J,J;A(J)(I*1),J;K	J,$-1;W	a6;M	J,J;U	a5;a8:A	Q,E;U	a3

TEXT ·Fn899(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
C l5+28(FP),X
A	J,G;q	32(E),G;A(G),G;A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13420(SB);B 16a,E
B	m+0(FP),G
K	40(G),$0;W	a1;Al	E,E;Ac	a4;l	E,$1048575;AC	a0;B	32(G),H;U	a3;a0:B	E,48a;B	G,E;M	J,J;A$2,H;A$8592368,L;A	J,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),G
K	40(G),$0;c	a2;a1:M	E,E
A E,r0+32(FP)
T
a2:B	32(G),H;B	48a,E;y$20,E;a3:q	·_consts+104(SB),H;B	E,(H);M	E,E
A E,r0+32(FP)
T
a4:A$-1,E
A E,r0+32(FP)
T

TEXT ·Fn9004(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	G,56a;F-16(G),I;F-8(G),Q;q	32(E),Q;A	I,80(E);A	H,(Q);N$-4,G;A	H,L;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn13849(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;B	32(G),I;A	56a,L;N$-4,L;A	L,60a;A(L)(I*1),J;A	E,H;B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H;A	60a,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a1;a0:
T
a1:A	56a,E;A	E,80(H)
T

TEXT ·Fn9018(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
t	AL,(E);A$3,L;A$9370286,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn8956(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0;A	E,60a;B	32(G),I;F	16(E),L;A(L)(I*1),H;F	20(E),J;B	G,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;W	a0;B	32(E),H;A	60a,J;F	4(J),G;A(G)(H*1),H;AT$6,H;AJ	a2;AT$7,H;AJ	a1;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a0:
T
a1:B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
T
a2:
T

TEXT ·Fn9063(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	4(J),Q;A(Q)(G*1),Q;O	Q,Q;c	a3
B	E,m+0(FP)
A	Q,Q;A(Q)(G*1),J;B	·_consts+632(SB),Q;A(Q)(G*1),L;B	·_consts+640(SB),Q;A(Q)(G*1),I;M	H,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn13503(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a2;O	E,E;c	a0;B	32(G),H;F	144(E),G;B(H)(G*1),G;F	136(E),J;B(H)(J*1),H;l	H,G;BF	CL;R	CL,H;U	a1;a0:M	H,H;a1:A	H,E
A E,r0+16(FP)
T
a2:M	E,E
A E,r0+16(FP)
T
a3:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn912(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
B	32(E),G;F	16(H),I;B(G)(I*1),I;Al	I,I;AY	a1;A	J,J;A(J)(G*1),J;F	4(H),Q;A(Q)(G*1),Q;n	J,L;N	J,Q;A	Q,Q;A	L,(G)(Q*1);A	H,H;A(H)(G*1),H;O	H,H;W	a0;Al	I,I;U	a1;a0:F(H)(J*1),H;F	4(H),H;A	H,H;A	L,(G)(H*1);Al	I,I;a1:SETLE	CL;R	CL,E
A E,r0+24(FP)
T

TEXT ·Fn9209(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;F	28(J),G;A(H)(G*1),G;O	G,G;W	a0;B	·_consts+648(SB),G;A(G)(H*1),G;O	G,G;W	a3;U	a2;a0:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;W	a1
T
a1:
T
a2:q	·_consts+648(SB),H;B$0,(H)
T
a3:A	G,32a;F	8(G),I;A(I)(H*1),I;A	I,36a;A	G,G;A(G)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn11183(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;A	32a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;W	a1;B	32(E),H;A	36a,G;O	G,G;W	a3;U	a2

TEXT ·Fn934(SB),$88-16
D
B m+0(FP),E
B	32(E),G;B	·_consts+112(SB),I;R(G)(I*1),I;K	I,$1;W	a6;B	·_consts+120(SB),H;B(H)(G*1),H;Al	H,H;W	a7;B E,(g);P ·gcasmFwdFn11081(SB);v 8a,X0
B	m+0(FP),H
K	40(H),$0;W	a5;AW	X0,X0;W	a0;JPC	a1;a0:M	G,G;U	a4;a1:v	·gcf64_c3e0000000000000(SB),X1;AW	X0,X1;AJ	a2;B$-9223372036854775808,G;U	a4;a2:v	·gcf64_43e0000000000000(SB),X1;AW	X1,X0;AJ	a3;B$9223372036854775807,G;U	a4;a3:CVTTSD2SQ	X0,G;a4:B	32(H),H;q	·_consts+120(SB),H;B	G,(H);B	G,E
B E,r0+8(FP)
T
a5:M	E,E
B E,r0+8(FP)
T
a6:A	80(E),L;A	L,72a;F-16(L),I;A	I,80(E);F-8(L),I;A	I,76a;B$0,(G)(I*1);N$-8,L;M	J,J;A$1000000000,H;B E,(g);A J,8a;B H,16a;A L,24a;P ·gcasmFwdFn37745(SB);C 32a,E
B	m+0(FP),G
B	32(G),I;A	76a,Q;B(Q)(I*1),I;AR$1,I;B$-8543223759426509416,E;B	G,H;MULQ	I;A	72a,I;A	I,80(H);AR$28,G;B	G,H;a7:B	H,E
B E,r0+8(FP)
T

TEXT ·Fn9382(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;F	28(J),I;A(G)(I*1),I;K	I,$1;W	a1;F	56(J),E;R(G)(E*1),E;N$-2,E;R	AL,E;K	E,$4;AN	a0;F	8(H),E;A$3,(G)(E*1)
T
a0:F	8(H),E;A$2,(G)(E*1)
T
a1:
B	E,m+0(FP)
A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
K	40(E),$0;W	a2;A$1,J;M	H,H;A	H,L;A	H,I;A	H,Q;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;A Q,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),G
K	40(G),$0;c	a3;a2:
T
a3:
T

TEXT ·Fn9459(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+656(SB),G;A(H)(G*1),G;O	G,G;W	a0;B	·_consts+664(SB),G;A(H)(G*1),I;F-1(I),L;A	L,(H)(G*1);K	I,$1;W	a2;B	·_consts+672(SB),G;A$0,(H)(G*1);a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;W	a1
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;c	a2;a1:
T
a2:
T

TEXT ·Fn9728(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
C l4+24(FP),Q
A	80(E),L;A	L,56a;F-16(L),G;A	G,80(E);AG	L;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9401(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a0
A	l4+24(FP),I
O	I,I;W	a2;O	E,E;W	a2;A	E,60a;B	32(G),I;q	·_consts+680(SB),I;A(I),J;B	G,E;A$9057375,H;M	L,L;B E,(g);A J,8a;A H,12a;B L,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;c	a1;a0:M	E,E
A E,r0+32(FP)
T
a1:A	60a,E;a2:A	56a,H;A	H,80(G)
A E,r0+32(FP)
T

TEXT ·Fn9766(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;F-96(G),I;A	I,80(E);O	J,J;c	a0;O	H,H;c	a0
B	E,m+0(FP)
A	H,l1+12(FP)
A	G,56a;N$-84,G;A	G,60a;A	J,H;A$84,L;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),E
A	60a,J;M	H,H
A	l1+12(FP),L
A	H,I;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn9765(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	G,E;A	56a,G;a0:A	G,80(E)
T
a1:
T

TEXT ·Fn9841(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),I;A	96(E),L;A	I,Q;n	L,I;K	I,$65536;AF	a0;P Hp18(SB);U	a5;a0:B	32(E),I;F-32(Q),L;A	L,80(E);B	·_consts+688(SB),L;R(I)(L*1),L;O	L,L;W	a1;B	·_consts+696(SB),L;q	L,I;C(I),I;B	64(E),L;l	L,I;AC	a4;B	56(E),L;y$4,I;B(L)(I*1),Q;B	8(L)(I*1),G;B	Ty8(SB),I;l	Q,I;W	a3
B	E,m+0(FP)
B(G),I;P	I
B	m+0(FP),I
K	40(I),$0;c	a2
T
a1:N$8,H;A$2,(I)(H*1);B	E,I;a2:N$32,80(I)
T
a3:B	Q,E;B	I,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:AA	E,E;U	a5

TEXT ·Fn9854(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),L
C l3+20(FP),I
B	32(E),G;A	80(E),I;F-16(I),Q;A	Q,80(E);B	·_consts+704(SB),X;R(G)(X*1),X;O	X,X;W	a0
B	E,m+0(FP)
A	I,76a;A	J,X;A(X)(G*1),X;N$16,X;A(X)(G*1),X;N$4,X;A(X)(G*1),X;A	Q,S;N$20,X;A	X,(G)(S*1);M	J,J;M	H,H;A$9024310,L;A	Q,I;B E,(g);A J,8a;B H,16a;A L,24a;A I,28a;P ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),G
K	40(G),$0;W	a1;B	G,E;A	76a,I;a0:A	I,80(E);A$-1,E
A E,r0+24(FP)
T
a1:M	E,E
A E,r0+24(FP)
T

TEXT ·Fn9899(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	4(J),G;A(G)(H*1),G;AT$6,G;AJ	a0;A	J,I;A(I)(H*1),L;F-1(L),Q;A	Q,(H)(I*1);K	L,$1;W	a0;AT$7,G;AJ	a2
B	E,m+0(FP)
B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;W	a1;a0:
T
a1:
T
a2:B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
T

TEXT ·Fn9904(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+712(SB),G;A(H)(G*1),G;K	G,$2;W	a0;A$1,E;U	a2;a0:K	J,$16;W	a1;K	G,$1;W	a1;B	·_consts+720(SB),G;R(H)(G*1),H;AT$4,H;AH	a1;A$1,E;U	a2;a1:M	E,E;a2:
A E,r0+16(FP)
T

TEXT ·Fn9908(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
t	AL,(E);A$20,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	E,68a
B	m+0(FP),H
B	32(H),G;F	16(E),I;A$0,(G)(I*1);F	4(E),I;A$7678,(G)(I*1);F	12(E),I;A$32,(G)(I*1);B	H,E;A$128,J;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E;A	68a,H;A	H,G
B	m+0(FP),I
q	32(I),G;A	E,(G);A$32,G;U	a1;a0:F-1(L),G;F	4(I),E;B	H,I;a1:A	E,64a;A	G,56a;B	I,E;A$7674,J;B E,(g);A J,8a;P ·gcasmFwdFn9921(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;A	64a,I;A	I,L;A	E,(G)(L*1);A	56a,L;K	L,$1;W	a0;A	68a,E;F	8(E),Q;A$7679,(G)(Q*1)
A	l0+8(FP),Q
A	Q,Q;A(Q)(G*1),Q;O	Q,Q;W	a4;a2:
A E,r0+16(FP)
T
a3:A	68a,E
B	m+0(FP),H
a4:A	Q,60a;A	Q,Q;A(Q)(G*1),I;F	8(I),Q;A(Q)(G*1),Q;A	I,X;A(X)(G*1),L;F	12(I),X;u(G)(X*1);A	E,J;B	H,E;A	Q,H;B E,(g);A J,8a;A H,12a;A L,16a;A I,20a;P ·gcasmFwdFn9887(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;W	a5;B	32(E),G;A	60a,Q;N$8,Q;A(Q)(G*1),Q;O	Q,Q;W	a3;A	68a,E;U	a2;a5:M	E,E
A E,r0+16(FP)
T

TEXT ·Fn9914(SB),$104-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;B	·_consts+728(SB),I;A(G)(I*1),I;A	I,L;A(G)(L*1),L;K	L,J;AC	a0;N$4,I;A	J,L;f$3,J;N(G)(I*1),J;A	J,I;R(I)(G*1),I;A	L,Q;j$7,L;A	H,J;B	L,H;A$1,X;s	H,X;j	I,X;U	a1;a0:A	J,Q;M	X,X;A	H,J;a1:O	X,X;c	a2;P Hp18(SB);U	a9;a2:R	R8B,I;B	·_consts+736(SB),L;F(L)(I*4),L;A	L,L;A(L)(G*1),L;B	·_consts+744(SB),X;F(X)(Q*4),X;A	X,X;A	L,(G)(X*1);B	·_consts+728(SB),L;A(G)(L*1),L;A	L,X;A(X)(G*1),S;K	Q,S;AJ	a7;F	8(L),Y;R(Y)(G*1),Y;O	Y,Y;c	a7;F	1(Q),Y;A	Y,V;f$3,Y;A	S,Z;f$3,S;O$7,V;AS	R15B;R	R15B,d;F(Y)(d*1),H;O$7,Z;AS	R11B;R	R11B,Y;N	Y,S;K	S,H;c	a6
B	E,m+0(FP)
A	Q,84a;A	J,80a;A	I,60a;A	L,64a;B	X,88a;A	Z,76a;A	V,72a;A	S,52a;A$1,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn38024(SB);C 16a,E;A	E,48a
B	m+0(FP),G
B	32(G),I;A	64a,L;F	4(L),Q;A	Q,68a;A(Q)(I*1),J;A	76a,X;O	X,X;c	a3;O	J,J;c	a5;A	52a,I;O	I,I;c	a4;A	J,56a;A	J,H;A	I,L;A	E,J;B	G,E;B E,(g);A J,8a;A H,12a;A L,16a;P Hp20(SB)
B	m+0(FP),G
A	56a,J;U	a4;a3:O	J,J;c	a5;a4:B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),I;A	48a,E;A	64a,L;A	68a,Q;a5:A	E,(I)(Q*1);A	80a,J;A	84a,Q;B	88a,X;A	72a,V;B	I,G;A	60a,I;a6:A	V,(G)(X*1);a7:F	4(L),E;A	Q,H;f$3,Q;N(G)(E*1),Q;A	Q,E;R(G)(E*1),L;C	L,L;j$7,H;A$1,Q;s	H,Q;C	Q,Q;Aj	Q,L;AB	DIB,(G)(E*1);K	I,$150;c	a8;B	·_consts+736(SB),E;F(E)(I*4),E;A	E,E;A	J,(G)(E*1);B	·_consts+752(SB),E;N	I,E;O	J,J;A$-106,H;r	H,I;AB	SIB,(G)(E*1);a8:
T
a9:U	a9

TEXT ·Fn9949(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),G;A	80(E),I;A	I,48a;F-32(I),Q;A	Q,80(E);F-4(I),Q;A	H,(G)(Q*1);F-8(I),Q;A$0,(G)(Q*1);F-16(I),Q;A	Q,52a;B$0,(G)(Q*1);F-24(I),Q;B$0,(G)(Q*1);F-24(I),G;A	H,L;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;A L,16a;P ·gcasmFwdFn9947(SB)
B	m+0(FP),G
K	40(G),$0;c	a0;M	E,E
A E,r0+16(FP)
T
a0:B	32(G),H;A	52a,J;A(H)(J*1),E;A	48a,H;A	H,80(G)
A E,r0+16(FP)
T

DATA ·gcf64_4202a05f20000000+0(SB)/8,$0x4202a05f20000000
GLOBL ·gcf64_4202a05f20000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41dfffffffc00000+0(SB)/8,$0x41dfffffffc00000
GLOBL ·gcf64_41dfffffffc00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_401921fb54442d18+0(SB)/8,$0x401921fb54442d18
GLOBL ·gcf64_401921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb47ae140000000+0(SB)/8,$0x3fb47ae140000000
GLOBL ·gcf64_3fb47ae140000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fdae147a0000000+0(SB)/8,$0x3fdae147a0000000
GLOBL ·gcf64_3fdae147a0000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f90000000000000+0(SB)/8,$0x3f90000000000000
GLOBL ·gcf64_3f90000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb0000000000000+0(SB)/8,$0x3fb0000000000000
GLOBL ·gcf64_3fb0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fd0000000000000+0(SB)/8,$0x3fd0000000000000
GLOBL ·gcf64_3fd0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4000000000000000+0(SB)/8,$0x4000000000000000
GLOBL ·gcf64_4000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fa566cf41f212d7+0(SB)/8,$0x3fa566cf41f212d7
GLOBL ·gcf64_3fa566cf41f212d7(SB),RODATA|NOPTR,$8
DATA ·gcf64_4003491d14e3bcd3+0(SB)/8,$0x4003491d14e3bcd3
GLOBL ·gcf64_4003491d14e3bcd3(SB),RODATA|NOPTR,$8
DATA ·gcf64_c19d6f3454000000+0(SB)/8,$0xc19d6f3454000000
GLOBL ·gcf64_c19d6f3454000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_40c3880000000000+0(SB)/8,$0x40c3880000000000
GLOBL ·gcf64_40c3880000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4024000000000000+0(SB)/8,$0x4024000000000000
GLOBL ·gcf64_4024000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_408f400000000000+0(SB)/8,$0x408f400000000000
GLOBL ·gcf64_408f400000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn11506_jtpc(SB),NOSPLIT,$0-8
AO ·Fn11506(SB),E
B E,ret+0(FP)
T
TEXT ·Fn11507_jtpc(SB),NOSPLIT,$0-8
AO ·Fn11507(SB),E
B E,ret+0(FP)
T
