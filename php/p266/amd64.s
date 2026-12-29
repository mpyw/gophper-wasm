//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp100 ·gcasmH100
#define Hp12 ·gcasmH12
#define Hp2 ·gcasmH2
#define Hp283 ·gcasmH283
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
#define Ty21 ·gcasmType21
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
#define E NO_LOCAL_POINTERS
#define F LEAL
#define G CX
#define H DX
#define I SI
#define J BX
#define K CMPL
#define L CALL
#define M TESTL
#define N DI
#define O R8
#define P R10
#define Q R12
#define R XORL
#define S R13
#define T JNE
#define U MOVBLZX
#define V ADDL
#define W R15
#define X RET
#define Y JMP
#define Z R11
#define c R9
#define d JEQ
#define f SP
#define g ADDQ
#define j MOVSD
#define k CMPQ
#define l SHRQ
#define n TESTB
#define q ANDL
#define r CMOVLNE
#define s SUBL
#define t BYTE
#define u MOVB
#define v SHLQ
#define w TESTQ
#define y ADJSP
#define z MOVUPS
#define AA JGE
#define AB ADDSD
#define AC MULSD
#define AD SUBQ
#define AE IMULQ
#define AF XCHGL
#define AG JLS
#define AH INCL
#define AI SHLL
#define AJ MOVWLZX
#define AK MOVBQSX
#define AM SHRL
#define AN JCC
#define AO ORL
#define AP DECL
#define AQ BTL
#define AR UCOMISD
#define AS LONG
#define AT JCS
#define AU JHI
#define AV MOVWQSX
#define AW XORPS
#define AY JGT
#define AZ SUBSD
#define Aa SETNE
#define Ac CMOVLCS
#define Ad CMOVLLT
#define Af SETEQ
#define Ag JLE
#define Ah LEAQ
#define Aj MOVW
#define Ak DIVSD
#define Al JLT
#define Am CMOVLEQ
#define An CMOVLGT
#define Aq CVTSQ2SD
#define Ar SARL
#define As IMULL
#define At NEGL
#define Au NOTL
#define Av BTCQ
#define Aw IMUL3L
#define Ay CMOVLHI
#define Az IMUL3Q
#define BA CMOVLCC
#define BB SETGT
#define BC CVTSL2SD
#define BD XORQ
#define BE ORQ
#define BF NEGQ
#define BG CMOVLGE
#define BH SETHI
TEXT ·Fn10022(SB),$112-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);A$16,J;B D,(f);A J,8a;L ·gcasmFwdFn38022(SB);C 16a,D;A	D,84a
B	m+0(FP),D
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D;A	D,56a;F	1(D),J;A	J,76a
B	m+0(FP),D
B D,(f);A J,8a;L ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;M	D,D;d	a0;A	56a,I;K	I,$-1;d	a0;A	D,72a;B	H,96a;A	D,J;A	76a,N;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	72a,D
B	m+0(FP),G
B	96a,H;a0:A	84a,I;F	4(I),N
A	l1+12(FP),O
A	O,(H)(N*1);A	I,I;A	D,(H)(I*1);B	G,D;A$20,J;B D,(f);A J,8a;L ·gcasmFwdFn38022(SB);C 16a,D;A	D,88a
B	m+0(FP),G
B	32(G),H;F	16(D),I;A$0,(H)(I*1);F	8(D),I;A$0,(H)(I*1);F	4(D),I;A$0,(H)(I*1);F	12(D),I;A$128,(H)(I*1);B	G,D;A$512,J;B D,(f);A J,8a;L ·gcasmFwdFn38022(SB);C 16a,D;A	88a,G;A	G,H
B	m+0(FP),I
g	32(I),H;A	D,(H);A$128,H;Y	a2;a1:F-1(N),H;F	4(I),D;B	G,I;a2:A	H,60a;A	D,68a;B	I,D;A$7674,J;B D,(f);A J,8a;L ·gcasmFwdFn9921(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	68a,I;A	I,N;A	D,(H)(N*1);A	60a,N;K	N,$1;T	a1;A	84a,I;V$8,I;A	88a,N;A	N,(H)(I*1)
A	l1+12(FP),I
V$4,I;A(I)(H*1),I;F	20(I),N;A(N)(H*1),N;A	N,52a;V$8,I;A(H)(I*1),I;A(I)(H*1),H;A	H,48a;B	G,D;A$1,J;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn38024(SB);C 16a,D;A	52a,H;AH	H;A	48a,I;As	I,H
B	m+0(FP),I
B	32(I),N;M	H,H;d	a3;A	H,80a;A	D,64a;A	H,N;AM$3,H;F	4(D),O;A	O,92a;M$7,N;Aa	DIB;U	DIB,N;F(N)(H*1),G;B	I,D;A$1,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn38024(SB);C 16a,D
B	m+0(FP),H
B	32(H),N;A	92a,H;A	D,(N)(H*1);A	64a,D;A	80a,H;a3:A	D,G;A	H,(N)(G*1);A	84a,G;F	12(G),H;A	D,(N)(H*1);A	G,D
A D,r0+16(FP)
X

TEXT ·Fn10058(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A(H)(G*1),I;M	I,I;d	a0;B	H,48a;R	I,I;R	N,N;Y	a2;a0:F	8(J),H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
X
a1:A	44a,O;V$4,O
A	l0+8(FP),J
A	O,I;A	H,N;a2:A	N,40a;A	I,44a;F	8(J),H;A(G)(H*1),H;V	I,H;A	H,H;A(G)(H*1),H;A	H,36a;V$12,H;A(G)(H*1),H;A	H,32a;V$4,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	32a,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	36a,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	40a,H;AH	H;B	48a,I;A(I)(G*1),N;K	N,H;AU	a1
A	l0+8(FP),J
Y	a0

TEXT ·Fn10145(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;g	·_consts+464(SB),H;U(H),H;AQ$0,H;AT	a0;A$2,J;A$9572076,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13870(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),D;AW	X0,X0;Y	a5;a0:B D,(f);L ·gcasmFwdFn9959(SB);B 8a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:B	32(G),G;B	·_consts+472(SB),H;AD(G)(H*1),D;w	D,D;Al	a3;AW	X0,X0;Aq	D,X0;Y	a4;a3:B	D,H;q$1,D;l$1,H;BE	D,H;AW	X0,X0;Aq	H,X0;AB	X0,X0;a4:j	·gcf64_41cdcd6500000000(SB),X1;Ak	X1,X0;B	G,D;a5:
A	l1+12(FP),G
F	8(G),H;A$5,(D)(H*1);A	G,G;j	X0,(D)(G*1)
X

TEXT ·Fn10286(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13579(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;d	a1;B	32(H),G;F	4(D),H;U(H)(G*1),H;AQ$4,H;AN	a1;A	D,H;U(H)(G*1),H;K	H,$1;T	a1
A	l1+12(FP),H
V$16,H;A(G)(H*1),G;K	G,$3;T	a0;A$28085304,D;Y	a1;a0:K	G,$4;d	a2;a1:
A D,r0+24(FP)
X
a2:A$28085212,D
A D,r0+24(FP)
X
a3:R	D,D
A D,r0+24(FP)
X

TEXT ·Fn10305(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a2;F	16(J),I;A(I)(H*1),I;V$-16,I;A	I,I;A(I)(H*1),J;M	J,J;T	a0;R	J,J;A$8859449,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a3
X
a0:
A	G,l1+12(FP)
B D,(f);A J,8a;L ·gcasmFwdFn15694(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),G;K	D,$-1;T	a1
A	l1+12(FP),D
V$8,D;A$2,(G)(D*1)
X
a1:
A	l1+12(FP),H
V$8,H;M	D,D;A$2,D;A$3,J;r	J,D;A	D,(G)(H*1)
X
a2:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a4;a3:
X
a4:
X

TEXT ·Fn10436(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;s	H,G;K	G,$65536;AA	a0;L Hp12(SB);Y	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F-32(I),G;A	G,80(D);B D,(f);A J,8a;L ·gcasmFwdFn13601(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G
A	l0+8(FP),H
V$-32,H;A	H,H;A(G)(H*1),J;M	J,J;d	a1;B	H,40a;B D,(f);A J,8a;L ·gcasmFwdFn10433(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H;B	40a,J;A$0,(H)(J*1);M	D,D;T	a2;B	G,D;a1:V$32,80(D)
X
a2:B	G,D;B D,(f);L ·gcasmFwdFn13860(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;L Hp12(SB);Y	a4;a3:
X
a4:Y	a4;a5:Y	a5

TEXT ·Fn10471(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a1;F	16(J),I;A(I)(H*1),I;V$-32,I;A	I,I;A(I)(H*1),I;M	I,I;d	a0;A	I,I;A(I)(H*1),I;M	I,I;d	a0;F	48(I),D;B(H)(D*1),D;F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1)
X
a0:A$8521288,J;R	G,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13880(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn1056(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	8(J),G;A(G)(D*1),H;A	H,I;U(D)(I*1),I;M	I,I;T	a0;A	J,J;A(D)(J*1),I;K	I,$2;AT	a0;AH	H;Y	a2;a0:
X
a1:AH	H;a2:A	H,(D)(G*1);AP	I;A	I,(D)(J*1);A	H,N;U(D)(N*1),N;M	N,N;T	a0;K	I,$2;AN	a1;Y	a0

TEXT ·Fn1057(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	4(J),G;A(G)(D*1),H;M	H,H;d	a0;F	8(J),I;A(I)(D*1),I;A	J,J;V(D)(J*1),I;F(I)(H*1),J;F-1(J),J;A	J,J;U(D)(J*1),J;M	J,J;T	a0;AP	H;Y	a2;a0:
X
a1:AP	H;a2:A	H,(D)(G*1);F(H)(I*1),J;F-1(J),J;A	J,J;U(D)(J*1),J;M	J,J;T	a0;M	H,H;T	a1;Y	a0

TEXT ·Fn10588(SB),$40-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a4;a0:B	32(D),I;F-16(c),O;A	O,80(D);F-4(c),P;A	N,(I)(P*1);F-8(c),N;A	G,(I)(N*1);F	860(J),P;A(I)(P*1),P;V$32,P;g	I,P;C(P),P;B(I)(N*1),N;A	O,Z;B	N,(I)(Z*1);B	64(D),I;k	I,P;AG	a3;B	56(D),I;v$4,P;B(I)(P*1),N;B	8(I)(P*1),H;B	Ty0(SB),I;k	N,I;T	a2
B	D,m+0(FP)
A	c,28a;B(H),I;A	O,G;L	I
B	m+0(FP),I
K	40(I),$0;d	a1;R	D,D
A D,r0+32(FP)
X
a1:A	28a,G;A	G,80(I)
A D,r0+32(FP)
X
a2:B	N,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);a4:AF	D,D;Y	a4

TEXT ·Fn10597(SB),$40-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a4;a0:B	32(D),I;F-16(c),O;A	O,80(D);F-4(c),P;A	N,(I)(P*1);F-8(c),N;A	G,(I)(N*1);F	860(J),P;A(I)(P*1),P;V$8,P;g	I,P;C(P),P;B(I)(N*1),N;A	O,Z;B	N,(I)(Z*1);B	64(D),I;k	I,P;AG	a3;B	56(D),I;v$4,P;B(I)(P*1),N;B	8(I)(P*1),H;B	Ty0(SB),I;k	N,I;T	a2
B	D,m+0(FP)
A	c,28a;B(H),I;A	O,G;L	I
B	m+0(FP),I
K	40(I),$0;d	a1;R	D,D
A D,r0+24(FP)
X
a1:A	28a,G;A	G,80(I)
A D,r0+24(FP)
X
a2:B	N,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);a4:AF	D,D;Y	a4

TEXT ·Fn10657(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	16(J),H;A(G)(H*1),G;M	G,G;d	a0;K	G,$8993572;d	a0;A	H,36a;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;A	36a,H;A$0,(G)(H*1)
A	l0+8(FP),J
a0:V$20,J;B D,(f);A J,8a;L ·gcasmFwdFn13757(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
V$36,J;B D,(f);A J,8a;L ·gcasmFwdFn13757(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
V$56,J;B D,(f);A J,8a;L ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
V$112,J;B D,(f);A J,8a;L ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);R	D,D
A D,r0+16(FP)
X

TEXT ·Fn10689(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:F-32(O),I;A	I,80(D);M	J,J;d	a3
B	D,m+0(FP)
A	J,I;A(N)(I*1),O;M	O,O;d	a1
A	J,l0+8(FP)
B	I,48a;A	O,J;A$3,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11207(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),N;B	48a,I;A$0,(N)(I*1)
A	l0+8(FP),J
a1:g	·_consts+480(SB),N;C(N),I;B	64(D),N;k	N,I;AG	a6;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;k	O,I;T	a5;B(H),G;y$-24;L	G;y$24
B	m+0(FP),G
K	40(G),$0;d	a4;a2:
X
a3:B	D,G;a4:V$32,80(G)
X
a5:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:Y	a7

TEXT ·Fn10717(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	I,c;A(c)(H*1),P;M	N,N;T	a0;B$-2,Z;Y	a8;a0:A	P,Z;U(H)(Z*1),Q;K	Q,$250;AU	a1;F	1(P),Q;A	Q,(H)(c*1);U(Z)(H*1),Z;M	N,N;Y	a8;a1:K	Q,$251;T	a2;F	1(P),Q;A	Q,(H)(c*1);M	N,N;B$-1,Z;Y	a8;a2:K	Q,$252;T	a4;K	N,$3;AN	a3;M	N,N;B$-2,Z;Y	a8;a3:F	3(P),Q;A	Q,(H)(c*1);F	1(P),Q;AJ(Q)(H*1),Z;M	N,N;Y	a8;a4:K	Q,$253;T	a6;K	N,$4;AN	a5;M	N,N;B$-2,Z;Y	a8;a5:F	4(P),Q;A	Q,(H)(c*1);F	1(P),Q;AJ(Q)(H*1),Z;F	3(P),Q;U(Q)(H*1),Q;v$16,Q;BE	Q,Z;M	N,N;Y	a8;a6:K	N,$9;AN	a7;M	N,N;B$-2,Z;Y	a8;a7:F	9(P),Z;A	Z,(H)(c*1);F	1(P),Z;A(H)(Z*1),Z;M	N,N;a8:
B	D,m+0(FP)
d	a9;A(c)(H*1),H;s	H,P;F(P)(N*1),H;K	Z,H;AU	aa;a9:B	Z,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn10705(SB)
B	m+0(FP),H
K	40(H),$0;T	ab
X
aa:B	c,64a;R	J,J;A$2,G;A$8513877,N;A	J,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;d	ac;ab:
X
ac:B	32(H),D;B	64a,G;A$0,(D)(G*1)
X

TEXT ·Fn10731(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(O),I;A	I,80(D);M	J,J;T	a1;B	D,I;A$1,D;Y	a4;a1:A	J,I;A(I)(N*1),I;M	I,I;T	a2;B	D,I;A$1,D;Y	a4;a2:V$28,I;A(I)(N*1),J;M	J,J;T	a3;B	D,I;A$1,D;Y	a4;a3:F	68(J),I;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),I;k	O,I;T	a6
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a5;a4:V$32,80(I)
A D,r0+24(FP)
X
a5:R	D,D
A D,r0+24(FP)
X
a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn10745(SB),$32-24
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(O),I;A	I,80(D);M	J,J;T	a1;B	D,G;R	D,D;Y	a4;a1:A	J,I;A(I)(N*1),I;M	I,I;T	a2;B	D,G;R	D,D;Y	a4;a2:V$28,I;A(I)(N*1),J;M	J,J;T	a3;B	D,G;R	D,D;Y	a4;a3:F	56(J),I;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty4(SB),I;k	O,I;T	a6
B	D,m+0(FP)
B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a5;a4:V$32,80(G)
B D,r0+16(FP)
X
a5:R	D,D
B D,r0+16(FP)
X
a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn10762(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A(N)(I*1),O;M	O,O;d	a2;A	O,O;B	·_consts+480(SB),c;g	I,c;C(c),c;B	64(D),P;A(O)(I*1),J;k	P,c;AG	a7;B	56(D),I;v$4,c;B(c)(I*1),O;B	8(c)(I*1),H;B	Ty2(SB),I;k	O,I;T	a6
B	D,m+0(FP)
B	N,24a;B(H),G;L	G
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I;B	·_consts+480(SB),N;g	I,N;C(N),N;B	64(D),O;B	24a,c;A(c)(I*1),J;k	O,N;AG	a5;B	56(D),I;v$4,N;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;k	O,I;T	a4;B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),D;B	24a,H;A$0,(D)(H*1);Y	a3;a1:
X
a2:B	D,G;a3:V$32,80(G)
X
a4:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn10799(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a9;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	608(J),N;A(I)(N*1),N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a8;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),I;k	O,I;T	a7
B	D,m+0(FP)
A	J,l0+8(FP)
V$52,J;B(H),G;L	G
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I
A	l0+8(FP),N
V$24,N;A(I)(N*1),J;M	J,J;d	a3;B	·_consts+480(SB),O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a6;B	56(D),O;v$4,I;B(I)(O*1),c;B	8(I)(O*1),H;B	Ty2(SB),I;k	c,I;T	a5;A	N,28a;B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:B	32(G),D;A	28a,H;A$0,(D)(H*1);Y	a4;a3:B	D,G;a4:V$32,80(G)
X
a5:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);a9:AF	D,D;Y	a9

TEXT ·Fn10847(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	16(J),H;A(H)(G*1),I;M	I,I;d	a0;A	H,36a;A	I,J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G;A	36a,H;A$0,(G)(H*1)
A	l0+8(FP),J
a0:F	44(J),H;A(H)(G*1),I;M	I,I;d	a1;F	24(J),N;K	I,N;d	a1;A	H,36a;A	I,J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G;A	36a,H;A$0,(G)(H*1)
A	l0+8(FP),J
a1:F	584(J),H;A(H)(G*1),J;M	J,J;d	a2;A	H,36a;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),D;A	36a,G;A$0,(D)(G*1);a2:
X
a3:
X

TEXT ·Fn1085(SB),$56-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
C l3+24(FP),I
B	32(D),H;V$8,G;A(G)(H*1),J;M	J,J;d	a2;F	66(J),G;U(H)(G*1),I;K	I,$1;T	a0
B	D,m+0(FP)
A	J,40a;A	G,44a;B D,(f);A J,8a;L ·gcasmFwdFn15065(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	44a,G;A	40a,J;a0:F	4(J),I;A$0,(H)(I*1);u$0,(H)(G*1);F	48(J),G;A(G)(H*1),G;A	J,I;A	G,(H)(I*1);F	52(J),G;A(G)(H*1),G;F	16(J),I;A	G,(H)(I*1);F	60(J),G;A(G)(H*1),G;V$20,J;A	G,(H)(J*1);R	D,D
A D,r0+32(FP)
X
a1:R	D,D
A D,r0+32(FP)
X
a2:A$-1,D
A D,r0+32(FP)
X

TEXT ·Fn10873(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;g	·_consts+488(SB),H;U(H),H;M	H,H;d	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A$28085920,J;A$8269,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13318(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$28085920,J;B D,(f);A J,8a;L ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;g	·_consts+496(SB),H;A(H),J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn10803(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;B	·_consts+488(SB),H;u$0,(G)(H*1);B	·_consts+496(SB),H;A$0,(G)(H*1);A$28085984,J;B D,(f);A J,8a;L ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l1+12(FP),G
A	l0+8(FP),J
a0:A	J,H;A	G,J;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13408(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn10973(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),J;A(J)(H*1),I;F	20(G),N;A	I,(H)(N*1);F	8(G),I;B(H)(I*1),I;F	12(G),N;A$0,(H)(N*1);F	24(G),N;B	I,(H)(N*1);B$0,(H)(J*1);F	16(G),J;A(J)(H*1),I;A	I,N;q$-2,I;A	I,(H)(J*1);V$32,G;A(G)(H*1),J;q$-2,J;q$1,N;AO	N,J;A	J,(H)(G*1);R	D,D
A D,r0+16(FP)
X

TEXT ·Fn10979(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	36(J),N;A(N)(I*1),O;M	O,O;d	a1;F	32(J),c;A(c)(I*1),c;M	c,c;d	a1;B	64(D),I;C	O,O;k	I,O;AG	a4;B	56(D),I;v$4,O;B(I)(O*1),P;B	8(I)(O*1),H;B	Ty2(SB),I;k	P,I;T	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,28a;B(H),G;A	c,J;L	G
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;B	G,D
A	l1+12(FP),G
A	l0+8(FP),J
A	28a,N;a1:F	32(J),H;A	G,(I)(H*1);A$446,(I)(N*1);V$32,80(D)
X
a2:
X
a3:B	P,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn11049(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;g	·_consts+504(SB),H;U(H),H;M	H,H;T	a0
A	J,l0+8(FP)
B D,(f);L ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;B	·_consts+504(SB),I;A$775,(H)(I*1);B	·_consts+512(SB),I;A	D,(H)(I*1);B	G,D
A	l0+8(FP),J
a0:A	J,G;A$28086440,N;A$28089216,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13286(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;B	·_consts+512(SB),H;A(G)(H*1),H;AH(G)(H*1);R	D,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn11112(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(O),I;A	I,80(D);M	J,J;T	a1;B	D,G;R	H,H;Y	a4;a1:A	J,I;A(I)(N*1),I;M	I,I;T	a2;B	D,G;R	H,H;Y	a4;a2:A	I,I;A(I)(N*1),I;M	I,I;T	a3;B	D,G;R	H,H;Y	a4;a3:B	64(D),N;C	I,I;k	N,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a6
B	D,m+0(FP)
B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a5;K	D,$-1;Aa	DL;U	DL,H;a4:V$32,80(G);A	H,D
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X
a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn11113(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F-8(J),N;A	N,O;A(O)(I*1),O;M	O,O;d	a1;V$8,O;A(O)(I*1),I;M	I,I;d	a1;B	64(D),O;C	I,I;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4
A	J,l0+8(FP)
B(H),G;A	N,J;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:B D,(f);A J,8a;L ·gcasmFwdFn13600(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:V$32,80(G)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn11129(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A(N)(I*1),N;V$8,N;A(N)(I*1),N;M	N,N;d	a1;B	64(D),I;C	N,N;k	I,N;AG	a6;B	56(D),I;v$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),I;k	O,I;T	a5
A	J,l0+8(FP)
B(H),G;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),I
A	l0+8(FP),J
a1:F	40(J),G;U(I)(G*1),G;K	G,$1;T	a2;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),G
Y	a4;a2:B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a4;a3:
X
a4:V$32,80(G)
X
a5:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:Y	a7

TEXT ·Fn11137(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;F	4(J),H;A(H)(G*1),I;M	I,I;d	a0;A	H,60a;A	I,52a;F	48(I),N;A$0,(G)(N*1);F	16(I),N;A(N)(G*1),O;M	O,O;d	a2;A	N,56a;A	I,c;A(c)(G*1),c;M	c,c;d	a9;F	8(I),P;A(P)(G*1),P;F(O)(P*4),O;Y	ab;a0:A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;R	D,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X
a2:F	20(I),N;A(N)(G*1),O;M	O,O;d	a3;A	N,56a;A	I,c;A(G)(c*1),P;M	P,P;d	a6;B	c,64a;R	J,J;R	O,O;Y	a8;a3:F	56(I),N;A(N)(G*1),J;M	J,J;d	a4;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;A	60a,H;A	52a,I;a4:F	64(I),N;A(N)(G*1),J;M	J,J;d	a5;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;A	60a,H;A	52a,I;a5:V$72,I;A(I)(G*1),J;M	J,J;d	a0;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;A	60a,H;Y	a0;a6:A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	56a,H;A$0,(G)(H*1);A	60a,H;A	52a,I;Y	a3;a7:A	44a,J;V$4,J;A	56a,N;A	H,O;a8:A	J,44a;A	O,36a;A(G)(N*1),H;V	J,H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H;AH	H;B	64a,I;A(I)(G*1),N;K	N,H;AU	a7;A	56a,H;A(H)(G*1),O;Y	a6;a9:A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	56a,H;A$0,(G)(H*1);A	60a,H;A	52a,I;Y	a2;aa:F-1(H),c;A	48a,O;V$4,O;ab:A	O,48a;A	c,40a;A	O,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	40a,H;K	H,$1;T	aa;A	56a,H;A(H)(G*1),O;Y	a9

TEXT ·Fn11142(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;F	4(J),H;A(H)(G*1),J;A	J,H;A(H)(G*1),H;F	4(H),I;A(I)(G*1),I;AQ$6,I;AT	a1;A	H,N;A(N)(G*1),O;F-1(O),c;A	c,(G)(N*1);K	O,$1;T	a1;A	J,36a;AQ$7,I;AN	a0;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	36a,J;Y	a1;a0:A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	36a,J;a1:B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn11152(SB),$88-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
C l3+28(FP),I
B	32(D),H;F	4(J),O;A(H)(O*1),O;A(O)(H*1),c;M	c,c;d	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,l3+28(FP)
B	O,72a;A	c,J;B D,(f);A J,8a;B G,16a;A N,24a;L ·gcasmFwdFn11225(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a0;R	D,D
A D,r0+32(FP)
X
a0:B	32(H),G;B	72a,H;A(H)(G*1),J;V$120,J;B(G)(J*1),J
A	l3+28(FP),I
A	I,I;B	J,(G)(I*1)
A	l0+8(FP),J
V$80,J;AJ(J)(G*1),I;A(H)(G*1),H;V$80,H;AJ(H)(G*1),H;q$65527,I;q$8,H;AO	H,I;Aj	I,(G)(J*1)
A D,r0+32(FP)
X
a1:A	I,G;B$-1,(H)(G*1);A$-1,D
A D,r0+32(FP)
X

TEXT ·Fn11173(SB),$88-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
n	AL,(D);AQ$2,N;AT	a1
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
B	32(D),H;A	G,O;U(O)(H*1),O;M	O,O;d	a0;F	1(G),c;A$9439286,J;A$6,P;Y	a9;a0:A$9439286,H;Y	a5;a1:AQ$0,N;AN	a2;A	G,J;A	I,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn14105(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4
A D,r0+32(FP)
X
a2:A	G,J;A	I,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn14104(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;a3:
A D,r0+32(FP)
X
a4:R	D,D
A D,r0+32(FP)
X
a5:R	J,J;a6:A	H,64a;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,44a;A	64a,G;A	G,G
B	m+0(FP),D
g	32(D),G;U(G),J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D
A	l2+16(FP),G
A	G,H;Au	H;AM$1,H;q$1,H;A	44a,G;K	D,G;A$7,G;A$0,I;r	I,G
A	l1+12(FP),I
F(G)(I*1),J;A	J,52a
B	m+0(FP),D
A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn10878(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a4;M	D,D;d	a7;A$-1,D;Y	a3;a7:B	G,D
A	l3+20(FP),I
A	l2+16(FP),N
A	52a,G;Y	a1;a8:AH	c;AP	P;A	Z,J;a9:A	J,Z;U(H)(Z*1),Z;M	Z,Z;d	ad;M	P,P;d	ac;K	O,Z;d	aa;A	J,72a;A	c,60a;A	O,68a;A	P,56a;A	Z,76a;A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,48a
B	m+0(FP),D
A	76a,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	48a,G;K	D,G;T	ab
B	m+0(FP),D
B	32(D),H
A	l1+12(FP),G
A	72a,J
A	l3+20(FP),I
A	l2+16(FP),N
A	60a,c;A	56a,P;aa:A	c,O;U(H)(O*1),O;F	1(J),Z;M	O,O;T	a8;A	Z,H;Y	a5;ab:
B	m+0(FP),D
A	68a,J;A	72a,H;Y	a6;ac:A	J,H;A	O,J;Y	a6;ad:A	J,H;A	O,J;Y	a6

TEXT ·Fn11192(SB),$96-40
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
C l7+36(FP),Z
A	80(D),H;F-16(H),Q;B	32(D),S;A	Q,80(D);AQ$3,N;AN	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
A	O,l4+24(FP)
A	c,l5+28(FP)
A	H,84a;V$-4,H;A	Z,(S)(H*1);R	J,J;A	P,G;A	Z,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13851(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3
A	l0+8(FP),Z
M	Z,Z;d	a0;B	32(H),Q;A	Z,Z;A(Z)(Q*1),Z;V$20,Z;A(Z)(Q*1),Z;Y	a1;a0:A$9151078,Z;a1:A	Z,J
A	l1+12(FP),G
R	N,N
A	l3+20(FP),I
A	l4+24(FP),O
A	l5+28(FP),c
A	D,P;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn11190(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	H,D;A	84a,H;a2:A	H,80(D)
X
a3:
X

TEXT ·Fn11235(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;g	·_consts+520(SB),H;A(H),H;M	H,H;T	a0
A	J,l0+8(FP)
B D,(f);L ·gcasmFwdFn11440(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;B	·_consts+520(SB),O;A	D,(H)(O*1);B	·_consts+528(SB),O;A(H)(O*1),H;A	D,J;R	N,N;A	N,I;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn13253(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;g	·_consts+520(SB),H;A(H),J;A$28087856,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13322(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I;g	·_consts+520(SB),I;A(I),H
A	l0+8(FP),J
a0:A	J,G;A	H,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13309(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:
A D,r0+16(FP)
X

TEXT ·Fn11316(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;U(H)(I*1),H;F-1(H),O;K	O,$1;AG	a1;F-3(H),I;K	I,$3;AU	a0;A$-1,D;Y	a3;a0:K	H,$7;d	a2;K	H,$253;d	a2;A$-1,D;Y	a3;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,60a;B D,(f);L ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),H;A	60a,I;A$775,(H)(I*1)
A	l0+8(FP),J
A	J,I;A	D,(H)(I*1);B	G,D
A	l1+12(FP),G
A	l2+16(FP),N
a2:B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11319(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a4;a3:
A D,r0+24(FP)
X
a4:R	D,D
A D,r0+24(FP)
X

TEXT ·Fn11324(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(G),I;U(H)(I*1),I;K	I,$5;d	a1;K	I,$253;T	a2;A	G,G;A(H)(G*1),G;V$24,G;A(H)(G*1),G;M	G,G;d	a0;A$3,G;Y	a3;a0:A$-1,D
A D,r0+16(FP)
X
a1:A	G,I;j(H)(I*1),X0;AR	X0,X0;T	a5;JPS	a5;a2:
B	D,m+0(FP)
A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn13668(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),H;M	D,D;A$2,G;A$3,J;r	J,G
A	l0+8(FP),J
a3:V$8,J;A	G,(H)(J*1);R	D,D
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X
a5:A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn11333(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;B	·_consts+536(SB),H;A(H)(D*1),H;A	G,I;A(I)(D*1),N;F	1(N),O;A	O,(D)(I*1);F	4(G),I;A(I)(D*1),I;F(I)(N*4),I;A	I,I;A	J,(D)(I*1);V$8,G;Aw$112,N,I;V(D)(G*1),I;A	I,G;A	N,(D)(G*1);F(J)(H*4),G;F	132(G),G;A	G,G;A	I,(D)(G*1)
X

TEXT ·Fn11420(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),N;A	N,80(D);B	·_consts+544(SB),O;u$1,(H)(O*1);B	·_consts+552(SB),O;A(H)(O*1),O;M	O,O;T	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,36a;F	148(J),O;A(H)(O*1),O;V$-12,I;A	G,(H)(I*1);A	N,G;A	O,(H)(G*1);A	N,J;B D,(f);A J,8a;L ·gcasmFwdFn11419(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;B	G,D
A	l0+8(FP),J
A	36a,I;a0:F	172(J),G;U(H)(G*1),G;A	I,80(D);At	G;A	G,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn11486(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a2
A	J,l0+8(FP)
B	32(D),H;B	·_consts+560(SB),I;A(I)(H*1),I;F	236(I),N;A(N)(H*1),O;F	8(O),c;U(c)(H*1),c;A	J,P;AM$3,J;AQ$2,c;AT	a0;F	16(O),c;A(H)(c*1),c;V$12,O;A(O)(H*1),O;AO	J,O;F(c)(O*4),O;A	O,O;A(O)(H*1),O;K	O,$-1;T	a6;R	J,J;Y	a5;a0:F	20(O),c;A(H)(c*1),c;k	c,J;AG	a1;V$16,O;AI$4,J;V(H)(O*1),J;F	8(J),O;U(O)(H*1),O;M	O,O;T	a5;a1:R	G,G;Y	a3;a2:
X
a3:
B	D,m+0(FP)
F	8(I),O;A(H)(O*1),c;A	G,P;s(H)(P*1),c;V$140,I;A	c,(H)(I*1);A	c,(H)(O*1);A(N)(H*1),J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13308(SB)
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);Y	a2;a4:
X
a5:A	J,G;Y	a3;a6:F(O)(c*1),Z;F	16(Z),Z;A	Z,Z;B(H)(Z*1),Z;F(O)(c*1),Q;k	Z,J;T	a7;F(O)(c*1),Z;F	24(Z),Z;A	Z,Z;A(H)(Z*1),Z;M	Z,Z;d	a8;a7:F(O)(c*1),O;F	12(O),O;A	O,O;A(O)(H*1),O;K	O,$-1;T	a6;R	J,J;Y	a5;a8:A	Q,G;Y	a3

TEXT ·Fn11510(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),c;F-16(c),P;A	P,80(D);B	·_consts+568(SB),P;A(P)(H*1),P;F	12(P),Z;A(Z)(H*1),Z;A	Z,Q;U(Q)(H*1),Q;K	Q,$1;d	a0;A	P,P;A(H)(P*1),P;F	24(P),Q;U(Q)(H*1),Q;q$252,Q;K	Q,$204;T	a0;B	·_consts+576(SB),Q;A(Q)(H*1),Q;V$16,P;A(P)(H*1),P;F(Q)(P*4),P;A	P,P;A(P)(H*1),Z;a0:
B	D,m+0(FP)
A	c,68a;V$-4,c;A	N,(H)(c*1);B	·_consts+584(SB),c;A(c)(H*1),H;A	G,I;A	N,O;A	Z,G;A	J,N;A	H,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn11512(SB)
B	m+0(FP),H
K	40(H),$0;d	a1
X
a1:A	68a,D;A	D,80(H)
X

TEXT ·Fn11511(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),c;F-16(c),P;A	P,80(D);B	·_consts+568(SB),P;A(P)(H*1),P;F	12(P),Z;A(Z)(H*1),Z;A	Z,Q;U(Q)(H*1),Q;K	Q,$1;d	a0;A	P,P;A(H)(P*1),P;F	24(P),Q;U(Q)(H*1),Q;q$252,Q;K	Q,$204;T	a0;B	·_consts+576(SB),Q;A(Q)(H*1),Q;V$16,P;A(P)(H*1),P;F(Q)(P*4),P;A	P,P;A(P)(H*1),Z;a0:
B	D,m+0(FP)
A	c,68a;V$-4,c;A	N,(H)(c*1);B	·_consts+592(SB),c;A(c)(H*1),H;A	G,I;A	N,O;A	Z,G;A	J,N;A	H,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn11512(SB)
B	m+0(FP),H
K	40(H),$0;d	a1
X
a1:A	68a,D;A	D,80(H)
X

TEXT ·Fn11529(SB),$48-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(J),I;U(H)(I*1),I;K	I,$4;d	a3;B	·_consts+568(SB),I;A(I)(H*1),I;V$32,I;A(I)(H*1),I;M	I,I;d	a0;V$12,I;A(I)(H*1),I;M	I,I;d	a0;V$4,I;A(H)(I*1),H;M	H,H;Al	a2;a0:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11528(SB);j 16a,X0
B	m+0(FP),H
K	40(H),$0;T	a1
j X0,r0+16(FP)
X
a1:AW	X0,X0
j X0,r0+16(FP)
X
a2:B$9221120237041090560,D;B	D,X0
j X0,r0+16(FP)
X
a3:A	J,D;B(H)(D*1),D;AW	X0,X0;Aq	D,X0
j X0,r0+16(FP)
X

TEXT ·Fn1153(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A(H)(G*1),J;A	J,H;A(H)(G*1),H;F	4(H),I;A(I)(G*1),I;AQ$6,I;AT	a1;A	H,N;A(N)(G*1),O;F-1(O),c;A	c,(G)(N*1);K	O,$1;T	a1;A	J,36a;AQ$7,I;AN	a0;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	36a,J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;T	a2
X
a0:A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	36a,J;a1:B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn11614(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),G;A	G,60a;F-16(G),I;A	I,80(D);F-8(G),O;A$1,(H)(O*1);B	·_consts+568(SB),O;A(O)(H*1),O;V$32,O;A(O)(H*1),O;M	O,O;T	a0;R	H,H;Y	a2;a0:V$12,O;A(O)(H*1),O;M	O,O;T	a1;R	H,H;Y	a2;a1:V$4,O;A(O)(H*1),H;AM$31,H;a2:
B	D,m+0(FP)
A	I,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11612(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a3
X
a3:A	60a,D;A	D,80(H)
X

TEXT ·Fn11753(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;F-12(N),O;F-8(N),c;A	c,(H)(O*1);A	I,O;F-4(N),c;A	c,(H)(O*1);A$9198473,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;K	D,$-1;d	a1;B	32(H),I;A	60a,O;F-4(O),c;A(c)(I*1),G;V$-8,O;A(O)(I*1),N;B	H,D
A	l1+12(FP),J
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11754(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:A	60a,D;A	D,80(H)
X

TEXT ·Fn11788(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;A	I,O;F-4(N),c;A	c,(H)(O*1);A$9223099,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;K	D,$-1;d	a2;B	32(H),I;A	60a,N;V$-4,N;A(N)(I*1),G;B	H,D;A$28088176,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13252(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:B	32(H),G
A	l1+12(FP),J
V$8,J;M	D,D;A$2,D;A$3,I;r	I,D;A	D,(G)(J*1);a2:A	60a,D;A	D,80(H)
X

TEXT ·Fn11795(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a4;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	12(J),N;A(I)(N*1),N;F	164(N),O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a3;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty6(SB),I;k	c,I;T	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,28a;B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;d	a1
X
a1:B	32(I),D
A	l0+8(FP),G
F	16(G),H;A	28a,J;V$-48,J;A	J,(D)(H*1);V$24,G;AO$2097152,(D)(G*1);V$32,80(I)
X
a2:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);a4:AF	D,D;Y	a4

TEXT ·Fn11811(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),Z;A	Z,80a;V$-16,Z;A	Z,84a;A	Z,80(D);F	60(J),Q;A(Q)(H*1),N;F	208(J),Q;A(Q)(H*1),I;F	204(J),Q;A(Q)(H*1),O;F	52(J),Q;A(Q)(H*1),c;F	12(J),Q;A(Q)(H*1),P;F	48(J),G;q$8388608,c;AM$23,c;q$805306368,P;A	Z,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn11794(SB)
B	m+0(FP),H
K	40(H),$0;d	a0;R	D,D
A D,r0+16(FP)
X
a0:B	32(H),G;A	84a,J;A	J,J;A(J)(G*1),D;A	80a,G;A	G,80(H)
A D,r0+16(FP)
X

TEXT ·Fn11935(SB),$64-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),c;A	80(D),P;F-32(P),Z;A	Z,80(D);F-24(P),Q;F-20(P),S;U	SIB,W;AI$8,O;AO	O,W;M	N,N;A$2,O;A	Z,H;A$3,Z;r	Z,O;A	O,(c)(Q*1);A	W,(c)(S*1);B	·_consts+456(SB),O;g	c,O;C(O),O;B	64(D),c;k	c,O;AG	a3;B	56(D),c;v$4,O;B(c)(O*1),Z;B	8(c)(O*1),O;B	Ty7(SB),c;k	Z,c;T	a2
B	D,m+0(FP)
A	P,48a;A	H,52a;B(O),c;q$1,I;A	I,N;B	O,H;y$-24;L	c;y$24
B	m+0(FP),I
K	40(I),$0;T	a0;B	32(I),G;A	48a,H;V$-16,H;A	D,(G)(H*1);B	I,D;A	52a,J;B D,(f);A J,8a;L ·gcasmFwdFn11933(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a1;a0:R	D,D
A D,r0+32(FP)
X
a1:A	48a,H;A	H,80(G)
A D,r0+32(FP)
X
a2:B	Z,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);AF	D,D

TEXT ·Fn11943(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;B	·_consts+600(SB),I;F	8(J),O;B(O)(H*1),c;A(I)(H*1),I;w	c,c;T	a0;A	I,60a;A	O,76a;B D,(f);A J,8a;L ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),H;A	76a,G;B(G)(H*1),c
A	l0+8(FP),J
A	60a,I;a0:F	16(I),O;A(H)(O*1),O;V$12,I;A(I)(H*1),I;AO	c,I;F(O)(I*4),I;A	I,I;A(I)(H*1),I;K	I,$-1;d	a1;F(O)(I*1),P;F	24(P),P;A	P,P;A(P)(H*1),P;V	O,I;K	J,P;d	ao;A	O,64a;B	c,80a;Y	ap;a1:R	G,G;a2:M	G,G;T	an;F	20(J),I;A	I,72a;F	16(J),N;A	N,76a;A(H)(N*1),G;A	I,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11942(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	am;M	D,D;d	a3;A	D,G;Y	al;a3:B	32(H),G;A	76a,H;A(H)(G*1),H;A	H,J;q$-2,H;K	H,$4;d	a4;R	G,G;Y	al;a4:A	72a,H;A	H,H;U(H)(G*1),H;K	J,$4;T	af;F-78(H),J;K	J,$6;AY	a5;K	H,$78;d	a6;K	H,$84;d	a9;Y	ae;a5:K	H,$110;T	a8;a6:
A	l0+8(FP),J
F	21(J),I;U(G)(I*1),I;AO$32,I;K	I,$117;T	a7;F	22(J),I;U(G)(I*1),I;AO$32,I;K	I,$108;T	a7;F	23(J),I;U(G)(I*1),I;AO$32,I;K	I,$108;T	a7;B	·_consts+624(SB),H;A(H)(G*1),G;Y	al;a7:K	H,$84;d	aa;R	G,G;Y	al;a8:K	H,$116;T	ae;a9:
A	l0+8(FP),J
aa:F	21(J),H;U(G)(H*1),H;AO$32,H;K	H,$114;d	ab;R	G,G;Y	al;ab:F	22(J),H;U(G)(H*1),H;AO$32,H;K	H,$117;d	ac;R	G,G;Y	al;ac:F	23(J),H;U(G)(H*1),H;AO$32,H;K	H,$101;d	ad;R	G,G;Y	al;ad:B	·_consts+616(SB),H;A(H)(G*1),G;Y	al;ae:R	G,G;Y	al;af:AO$32,H;K	H,$102;d	ag;R	G,G;Y	al;ag:
A	l0+8(FP),H
F	21(H),J;U(G)(J*1),J;AO$32,J;K	J,$97;d	ah;R	G,G;Y	al;ah:F	22(H),J;U(G)(J*1),J;AO$32,J;K	J,$108;d	ai;R	G,G;Y	al;ai:F	23(H),J;U(G)(J*1),J;AO$32,J;K	J,$115;d	aj;R	G,G;Y	al;aj:V$24,H;U(H)(G*1),H;AO$32,H;K	H,$101;d	ak;R	G,G;Y	al;ak:B	·_consts+608(SB),H;A(H)(G*1),G;al:A	G,D
A D,r0+16(FP)
X
am:R	D,D
A D,r0+16(FP)
X
an:A	G,G;A(H)(G*1),D
A D,r0+16(FP)
X
ao:A	I,G;Y	a2;ap:F	16(I),Z;B(H)(Z*1),Z;k	Z,c;T	aq;M	P,P;d	aq;F	16(P),Z;A(H)(Z*1),N;F	16(J),Z;A(H)(Z*1),Z;K	Z,N;T	aq;A	I,68a;F	20(P),H;F	20(J),G;A	H,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	as;B	H,D
A	l0+8(FP),J
A	64a,O;B	80a,c;B	I,H;A	68a,I;aq:V$12,I;A(I)(H*1),I;K	I,$-1;d	ar;F(I)(O*1),P;F	24(P),P;A	P,P;A(H)(P*1),P;V	O,I;K	J,P;T	ap;Y	ao;ar:R	G,G;Y	a2;as:B	H,D
A	l0+8(FP),J
B	I,H;A	68a,I;Y	ao

TEXT ·Fn11973(SB),$64-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;F	16(J),O;A(O)(H*1),O;F	320(O),c;A(H)(c*1),H;M	H,H;d	a0;A	J,G;A	O,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn11630(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l3+20(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
X
a0:
A	J,l0+8(FP)
AI$4,G;A	G,52a;F(G)(J*1),J;F	32(J),J;B D,(f);A J,8a;L ·gcasmFwdFn13804(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:B	32(G),D
A	l3+20(FP),G
A	G,H;B(D)(H*1),H;V$8,G;A(G)(D*1),G
A	l0+8(FP),J
A	52a,I;F(I)(J*1),N;F	40(N),N;A	N,N;A	G,(D)(N*1);F(I)(J*1),G;F	32(G),G;A	G,G;B	H,(D)(G*1)
X

TEXT ·Fn12054(SB),$80-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),G;A	G,64a;F-16(G),O;A	O,68a;A	O,80(D);F	20(J),O;A(O)(H*1),O;V$4,O;F	8(J),c;A(c)(H*1),J;F-4(G),c;F-8(G),N;A(O)(H*1),H;A	H,60a;A	c,G;R	I,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn11837(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	68a,N;A	N,I;A	60a,O;A	O,(H)(I*1);A	64a,I;F-8(I),O;A(O)(H*1),O;V$-12,I;A	O,(H)(I*1);R	J,J;A$8610719,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:A	64a,D;A	D,80(H)
X

TEXT ·Fn12132(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;B	I,64a;A	G,(H)(I*1);F	4(G),O;F	8(G),c;A(c)(H*1),c;F(J)(c*1),P;F	8(P),P;A	P,P;U(H)(P*1),P;A(O)(H*1),O;F(c)(J*1),Z;M	P,P;T	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,60a;A	J,G;A	c,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn12090(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,O;A$28089048,Z;a0:F	12(G),I;A(I)(H*1),H;V	H,J;A	O,G;A	Z,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13664(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;B	64a,H;A(H)(G*1),D;V$28,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn12177(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;B	I,64a;A	G,(H)(I*1);F	4(G),O;F	8(G),c;A(c)(H*1),c;F(J)(c*1),P;F	8(P),P;A	P,P;U(H)(P*1),P;A(O)(H*1),O;F(c)(J*1),Z;M	P,P;T	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,60a;A	J,G;A	c,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn12090(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,O;A$28089048,Z;a0:F	12(G),I;A(I)(H*1),H;V	H,J;A	O,G;A	Z,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13662(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;B	64a,H;A(H)(G*1),D;V$28,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn12395(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,c;B	c,64a;A	G,(H)(c*1);F	8(G),P;F	4(G),Z;F	32(G),Q;A(Q)(H*1),Q;F(Q)(J*1),S;F	8(S),S;A	S,S;U(H)(S*1),W;A(P)(H*1),P;A(Z)(H*1),Z;F(Q)(J*1),N;M	W,W;T	a0;A$1,(H)(S*1);a0:
B	D,m+0(FP)
F(Z)(J*1),H;A	G,I;A	J,O;A	H,J;A	P,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn12379(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;R	D,D
A D,r0+16(FP)
X
a1:B	32(H),G;B	64a,H;A(H)(G*1),D;V$56,D
A D,r0+16(FP)
X

TEXT ·Fn12405(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),I;A(H)(I*1),I;F(J)(I*1),N;F	8(N),N;A	N,N;U(H)(N*1),O;V	J,I;K	O,$4;T	a1;A	I,J;B(H)(J*1),I;Ah	1(I),O;k	I,O;Ag	a0;A$5,(H)(N*1);B$4890909195324358656,O;a0:B	O,(H)(J*1);F	28(G),D
A D,r0+16(FP)
X
a1:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn12406(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a2;R	D,D
A D,r0+16(FP)
X
a2:
A D,r0+16(FP)
X

TEXT ·Fn12411(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),I;A(H)(I*1),I;F(J)(I*1),N;F	8(N),N;A	N,N;U(H)(N*1),O;V	J,I;K	O,$4;T	a1;A	I,J;B(H)(J*1),I;Ah-1(I),O;k	I,O;AY	a0;A$5,(H)(N*1);B$-4332462841530417152,O;a0:B	O,(H)(J*1);F	28(G),D
A D,r0+16(FP)
X
a1:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn12412(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a2;R	D,D
A D,r0+16(FP)
X
a2:
A D,r0+16(FP)
X

TEXT ·Fn12650(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;A	G,(H)(I*1);F	12(G),N;A(N)(H*1),N;F(N)(J*1),N;F	8(N),N;A	N,N;A$1,(H)(N*1);V$8,G;A(G)(H*1),G;F(J)(G*1),N;F	9(N),N;A	N,N;U(H)(N*1),N;V	J,G;M	N,N;d	a0;A	G,G;A(H)(G*1),N;A(N)(H*1),O;F-1(O),c;A	c,(H)(N*1);K	O,$1;T	a0
B	D,m+0(FP)
B	I,32a;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn13802(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;B	32a,I;a0:A(H)(I*1),D;V$28,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn12743(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),N;A	N,80(D);A	J,O;A	G,(H)(O*1);F	4(G),c;A(c)(H*1),c;F	12(G),P;A(P)(H*1),P;F(J)(P*1),P;F	8(P),P;A	P,P;A$0,(H)(P*1);F	8(c),P;U(P)(H*1),P;K	P,$10;T	a0;A	c,Z;A(Z)(H*1),c;F	16(c),Z;U(Z)(H*1),P;V$8,c;a0:A	I,36a;B	O,40a;U	R10B,P;V$-2,P;C	P,P;k	P,$17;AU	ag;Ah ·Fn12743_jt138(SB),G;Y(G)(P*8);t$0x0F;t$0x1F;t$0x80;AS$0x57F2A703;t$0x0F;t$0x1F;t$0x80;AS$0xA80D58FC;Y a1;t$0x0F;t$0x1F;t$0x80;AS$0x57F4E3A6;t$0x0F;t$0x1F;t$0x80;AS$0xA80B1C59;Y a2;t$0x0F;t$0x1F;t$0x80;AS$0x57F80248;t$0x0F;t$0x1F;t$0x80;AS$0xA807FDB7;Y a3;t$0x0F;t$0x1F;t$0x80;AS$0x57FAF156;t$0x0F;t$0x1F;t$0x80;AS$0xA8050EA9;Y a4;t$0x0F;t$0x1F;t$0x80;AS$0x57E68324;t$0x0F;t$0x1F;t$0x80;AS$0xA8197CDB;Y a5;t$0x0F;t$0x1F;t$0x80;AS$0x57E68171;t$0x0F;t$0x1F;t$0x80;AS$0xA8197E8E;Y a6;t$0x0F;t$0x1F;t$0x80;AS$0x57E995E1;t$0x0F;t$0x1F;t$0x80;AS$0xA8166A1E;Y a7;t$0x0F;t$0x1F;t$0x80;AS$0x67742599;t$0x0F;t$0x1F;t$0x80;AS$0x988BDA66;Y a8;t$0x0F;t$0x1F;t$0x80;AS$0x6768D108;t$0x0F;t$0x1F;t$0x80;AS$0x98972EF7;Y ad;t$0x0F;t$0x1F;t$0x80;AS$0x6771E743;t$0x0F;t$0x1F;t$0x80;AS$0x988E18BC;Y a9;t$0x0F;t$0x1F;t$0x80;AS$0x67637929;t$0x0F;t$0x1F;t$0x80;AS$0x989C86D6;Y aa;t$0x0F;t$0x1F;t$0x80;AS$0x67637ADC;t$0x0F;t$0x1F;t$0x80;AS$0x989C8523;Y ab;t$0x0F;t$0x1F;t$0x80;AS$0x6760666C;t$0x0F;t$0x1F;t$0x80;AS$0x989F9993;Y ac;t$0x0F;t$0x1F;t$0x80;AS$0x6768C523;t$0x0F;t$0x1F;t$0x80;AS$0x98973ADC;Y ae;t$0x0F;t$0x1F;t$0x80;AS$0x6765B419;t$0x0F;t$0x1F;t$0x80;AS$0x989A4BE6;Y af;a1:A$8905609,G;Y	ah;a2:A$8879606,G;Y	ah;a3:A$8482294,G;Y	ah;a4:A$8524692,G;Y	ah;a5:A$8850815,G;Y	ah;a6:A$8423666,G;Y	ah;a7:A	c,c;A(c)(H*1),c;V$16,c;A(c)(H*1),c;V$4,c;A(c)(H*1),c;V$20,c;A	c,G;Y	ah;a8:A$8987399,G;Y	ah;a9:A$8952984,G;Y	ah;aa:A$8952703,G;Y	ah;ab:A$9017202,G;Y	ah;ac:A$9023364,G;Y	ah;ad:L Hp12(SB);Y	aj;ae:A$8787396,G;Y	ah;af:A$8524527,G;Y	ah;ag:A$8793884,G;ah:
B	D,m+0(FP)
A	N,I;A	G,(H)(I*1);A$8753888,J;A	N,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13878(SB)
B	m+0(FP),H
K	40(H),$0;d	ai;R	D,D
A D,r0+16(FP)
X
ai:B	32(H),G;B	40a,J;A(J)(G*1),D;A	36a,G;A	G,80(H)
A D,r0+16(FP)
X
aj:Y	aj

TEXT ·Fn128(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,I;U(H)(I*1),I;K	I,$2;T	a2;B	·_consts(SB),I;A(I)(H*1),I;K	G,I;d	a2;F	16(I),O;U(O)(H*1),O;AQ$0,O;AN	a1;F	312(G),O;A(H)(O*1),O;M	O,O;T	a0;R	c,c;Y	a6;a0:F	328(G),c;A(H)(c*1),c;AP	O;Y	ah;a1:A	G,J;Y	a4;a2:R	D,D
A D,r0+16(FP)
X
a3:A	O,G;a4:F	8(G),O;A(O)(H*1),O;K	O,I;Af	R9B;U	R9B,c;d	a5;M	O,O;T	a3;a5:A	J,G;a6:M	c,c;T	a2;B	·_consts+8(SB),I;A(I)(H*1),I;K	G,I;d	a2;F	16(I),O;U(O)(H*1),O;AQ$0,O;AN	a9;F	312(G),O;A(H)(O*1),O;M	O,O;d	a7;F	328(G),c;A(H)(c*1),c;AP	O;Y	ae;a7:R	c,c;Y	aa;a8:A	O,G;a9:F	8(G),O;A(O)(H*1),O;K	O,I;Af	R9B;U	R9B,c;d	aa;M	O,O;T	a8;aa:M	c,c;T	a2
B	D,m+0(FP)
A$1,J;A$8587038,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13872(SB)
B	m+0(FP),H
K	40(H),$0;T	ab;L Hp12(SB);Y	ac;ab:R	D,D
A D,r0+16(FP)
X
ac:Y	ac;ad:V$4,c;AP	O;ae:A	c,P;A(P)(H*1),P;K	P,I;Af	R10B;U	R10B,P;d	af;M	O,O;T	ad;A	P,c;Y	aa;af:A	P,c;Y	aa;ag:V$4,c;AP	O;ah:A	c,P;A(P)(H*1),P;K	P,I;Af	R10B;U	R10B,P;d	ai;M	O,O;T	ag;A	G,J;A	P,c;Y	a5;ai:A	G,J;A	P,c;Y	a5

TEXT ·Fn12956(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;B	I,64a;A	G,(H)(I*1);F	4(G),O;F	8(G),c;A(c)(H*1),c;F(J)(c*1),P;F	8(P),P;A	P,P;U(H)(P*1),P;A(O)(H*1),O;F(c)(J*1),Z;M	P,P;T	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,60a;A	J,G;A	c,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn12090(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,O;A$28089048,Z;a0:F	12(G),I;A(I)(H*1),H;V	H,J;A	O,G;A	Z,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13684(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;B	64a,H;A(H)(G*1),D;V$28,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn13006(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;A	I,36a;F-16(I),O;A	O,40a;A	O,80(D);F	8(G),c;U(c)(H*1),c;M	c,c;T	a0
A	N,l2+16(FP)
A	N,J;B D,(f);A J,8a;L ·gcasmFwdFn12084(SB)
B	m+0(FP),D
K	40(D),$0;T	al;B	32(D),H
A	l0+8(FP),J
A	36a,I
A	l2+16(FP),N
A	40a,O;a0:F	8(J),c;U(c)(H*1),P;M	P,P;T	a1;A	c,44a;A	N,J;B D,(f);A J,8a;L ·gcasmFwdFn12086(SB)
B	m+0(FP),D
K	40(D),$0;T	al;B	32(D),H
A	l0+8(FP),J
A	36a,I;A	40a,O;A	44a,c;a1:B	·_consts+368(SB),N;A(H)(N*1),N;M	N,N;T	ak;U(H)(c*1),N;K	N,$10;T	a2;A	J,c;A(c)(H*1),J;F	16(J),c;U(H)(c*1),N;V$8,J;a2:U	DIB,N;V$-2,N;C	N,N;k	N,$17;AU	ai;Ah ·Fn13006_jt255(SB),G;Y(G)(N*8);t$0x0F;t$0x1F;t$0x80;AS$0x074F27F3;t$0x0F;t$0x1F;t$0x80;AS$0xF8B0D80C;Y a3;t$0x0F;t$0x1F;t$0x80;AS$0x0752432F;t$0x0F;t$0x1F;t$0x80;AS$0xF8ADBCD0;Y a4;t$0x0F;t$0x1F;t$0x80;AS$0x0752527A;t$0x0F;t$0x1F;t$0x80;AS$0xF8ADAD85;Y a5;t$0x0F;t$0x1F;t$0x80;AS$0x07324340;t$0x0F;t$0x1F;t$0x80;AS$0xF8CDBCBF;Y a6;t$0x0F;t$0x1F;t$0x80;AS$0x073568AE;t$0x0F;t$0x1F;t$0x80;AS$0xF8CA9751;Y a7;t$0x0F;t$0x1F;t$0x80;AS$0x0B1CA2C5;t$0x0F;t$0x1F;t$0x80;AS$0xF4E35D3A;Y a8;t$0x0F;t$0x1F;t$0x80;AS$0x0B1C96E0;t$0x0F;t$0x1F;t$0x80;AS$0xF4E3691F;Y a9;t$0x0F;t$0x1F;t$0x80;AS$0x0B1FBE01;t$0x0F;t$0x1F;t$0x80;AS$0xF4E041FE;Y aa;t$0x0F;t$0x1F;t$0x80;AS$0x0B167D4B;t$0x0F;t$0x1F;t$0x80;AS$0xF4E982B4;Y af;t$0x0F;t$0x1F;t$0x80;AS$0x0B1FAEB6;t$0x0F;t$0x1F;t$0x80;AS$0xF4E05149;Y ab;t$0x0F;t$0x1F;t$0x80;AS$0x0B11519A;t$0x0F;t$0x1F;t$0x80;AS$0xF4EEAE65;Y ac;t$0x0F;t$0x1F;t$0x80;AS$0x0B0E39C4;t$0x0F;t$0x1F;t$0x80;AS$0xF4F1C63B;Y ad;t$0x0F;t$0x1F;t$0x80;AS$0x0B166E00;t$0x0F;t$0x1F;t$0x80;AS$0xF4E991FF;Y ae;t$0x0F;t$0x1F;t$0x80;AS$0x0B138771;t$0x0F;t$0x1F;t$0x80;AS$0xF4EC788E;Y ag;t$0x0F;t$0x1F;t$0x80;AS$0x0B051957;t$0x0F;t$0x1F;t$0x80;AS$0xF4FAE6A8;Y ah;a3:A$8905609,G;Y	aj;a4:A$8879606,G;Y	aj;a5:A$8482294,G;Y	aj;a6:A$8524692,G;Y	aj;a7:A$8850815,G;Y	aj;a8:A$8423666,G;Y	aj;a9:A	J,N;A(N)(H*1),N;V$16,N;A(H)(N*1),N;V$4,N;A(N)(H*1),N;V$20,N;A	N,G;Y	aj;aa:A$8987399,G;Y	aj;ab:A$8952984,G;Y	aj;ac:A$8952703,G;Y	aj;ad:A$9017202,G;Y	aj;ae:A$9023364,G;Y	aj;af:L Hp12(SB);Y	am;ag:A$8787396,G;Y	aj;ah:A$8524527,G;Y	aj;ai:A$8793884,G;aj:A	O,I;A	G,(H)(I*1);A$8751861,J;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13878(SB)
B	m+0(FP),H
K	40(H),$0;T	al;B	H,D;A	36a,I;ak:A	I,80(D)
X
al:
X
am:Y	am

TEXT ·Fn13249(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	48(J),I;A(H)(I*1),J;F	64(J),I;U(I)(H*1),I;M	I,I;T	a0;F	48(J),I;A(I)(H*1),I;M	I,I;d	a0;F	136(J),I;A(I)(H*1),I;M	I,I;T	a0;A	J,60a;B D,(f);A J,8a;L ·gcasmFwdFn13228(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;A	60a,I;F	204(I),O;U(O)(H*1),c;AO$4,c;u	R9B,(H)(O*1);A	I,J;a0:F	204(J),I;U(H)(I*1),H;AQ$2,H;AT	a2;R	J,J;A$8708624,G;R	N,N;B D,(f);A J,8a;A G,12a;B N,16a;L ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:
X

TEXT ·Fn13256(SB),$32-12
E
B m+0(FP),D
n	AL,(D);B D,(f);L ·gcasmFwdFn11440(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;d	a0;R	D,D
A D,r0+8(FP)
X
a0:B	32(G),G;F	48(D),H;A$501,(G)(H*1);F	40(D),H;B$-9223372036854775808,J;B	J,(G)(H*1);F	20(D),H;B$0,(G)(H*1);F	16(D),H;A$23707240,(G)(H*1);F	8(D),H;B$-8589934584,J;B	J,(G)(H*1);A	D,H;B$30064771073,J;B	J,(G)(H*1);F	28(D),H;B$1,(G)(H*1)
A D,r0+8(FP)
X

TEXT ·Fn13272(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	8(J),H;A(G)(H*1),I;AQ$5,I;AN	a6;F	24(J),N;F	20(J),O;A(O)(G*1),O;A(G)(N*1),N;M	O,O;d	a5;V$16,J;AI$5,O;F-32(O),c;A(J)(G*1),J;AQ$5,c;AN	a0;A	N,D;A	J,c;Y	a4;a0:F	8(J),c;U(c)(G*1),c;K	c,$12;d	a1;A	N,D;Y	a3;a1:A	J,c;A(c)(G*1),c;V$8,c;U(c)(G*1),c;M	c,c;d	a2;A	N,D;Y	a3;a2:F-1(N),c;A	N,D;A	c,N;a3:F	32(J),c;A	c,P;A	J,c;A	P,J;a4:K	O,$32;T	ai;Y	ag;a5:A	N,D;Y	ag;a6:K	J,$28089216;T	aa;B	·_consts+632(SB),H;B	·_consts+640(SB),J;A(J)(G*1),J;A(H)(G*1),H;M	J,J;d	ac;B	·_consts+648(SB),I;AI$5,J;F-32(J),N;A(I)(G*1),I;AQ$5,N;AN	a7;A	I,D;Y	a9;a7:F	8(I),N;U(N)(G*1),N;K	N,$12;T	a8;A	I,N;A(N)(G*1),N;V$8,N;U(N)(G*1),N;M	N,N;T	a8;AP	H;a8:F	32(I),N;A	I,D;A	N,I;a9:K	J,$32;T	ad;Y	ac;aa:F	24(J),H;A(G)(H*1),G;ab:A	G,D
A D,r0+16(FP)
X
ac:A	H,D
A D,r0+16(FP)
X
ad:F	8(I),N;A	N,N;U(N)(G*1),N;K	N,$12;T	ae;A	I,N;A(N)(G*1),N;V$8,N;U(N)(G*1),N;M	N,N;T	ae;AP	H;ae:F	40(I),N;A	N,N;U(N)(G*1),N;K	N,$12;T	af;F	32(I),N;A	N,N;A(N)(G*1),N;V$8,N;U(N)(G*1),N;M	N,N;T	af;AP	H;af:V$64,I;F(J)(D*1),N;K	I,N;T	ad;Y	ac;ag:K	N,D;d	ah;A	N,G;Y	ab;ah:q$-33,I;A	I,(G)(H*1);A	N,D
A D,r0+16(FP)
X
ai:F	8(J),P;A	P,P;U(P)(G*1),P;K	P,$12;T	aj;A	J,P;A(P)(G*1),P;V$8,P;U(P)(G*1),P;M	P,P;T	aj;AP	N;aj:F	40(J),P;A	P,P;U(P)(G*1),P;K	P,$12;T	ak;F	32(J),P;A	P,P;A(P)(G*1),P;V$8,P;U(P)(G*1),P;M	P,P;T	ak;AP	N;ak:V$64,J;F(O)(c*1),P;K	J,P;T	ai;Y	ag

TEXT ·Fn13328(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
B	32(D),H;F	16(J),I;A(I)(H*1),I;V$12,J;A(J)(H*1),J;AO	G,J;F(I)(J*4),J;A	J,J;A(J)(H*1),J;K	J,$-1;T	a1;a0:R	D,D
A D,r0+24(FP)
X
a1:F(J)(I*1),N;F	16(N),N;A	N,N;B(H)(N*1),N;F(J)(I*1),D;k	N,G;T	a2;F(J)(I*1),N;F	24(N),N;A	N,N;A(H)(N*1),N;M	N,N;d	a3;a2:F(J)(I*1),J;F	12(J),J;A	J,J;A(J)(H*1),J;K	J,$-1;T	a1;Y	a0;a3:
A D,r0+24(FP)
X

TEXT ·Fn13339(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;A	J,H;B(H)(D*1),I;A	G,N;B(N)(D*1),O;B	O,(D)(H*1);F	8(J),H;B(H)(D*1),O;F	8(G),c;B(c)(D*1),P;B	P,(D)(H*1);F	16(J),H;B(H)(D*1),J;V$16,G;B(G)(D*1),P;B	P,(D)(H*1);B	J,(D)(G*1);B	O,(D)(c*1);B	I,(D)(N*1)
X

TEXT ·Fn13399(SB),$40-8
E
B m+0(FP),D
n	AL,(D);A$28093456,J;B D,(f);A J,8a;L ·gcasmFwdFn13757(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G;B	·_consts+656(SB),H;A(H)(G*1),J;M	J,J;d	a1;F	4(J),H;A(H)(G*1),H;AQ$6,H;AT	a1;A	J,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;T	a1;AQ$7,H;AT	a2;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:
X
a2:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
X

TEXT ·Fn13463(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-32(c),O;A	O,80(D);F	64(J),O;A(O)(I*1),O;V$28,O;A(O)(I*1),O;M	O,O;d	a1;B	64(D),I;C	O,O;k	I,O;AG	a4;B	56(D),I;v$4,O;B(I)(O*1),c;B	8(I)(O*1),H;B	Ty7(SB),I;k	c,I;T	a3
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;d	a2;R	D,D
A D,r0+24(FP)
X
a1:A	N,H;A$0,(I)(H*1);A	G,G;A$0,(I)(G*1);B	D,I;R	D,D;a2:V$32,80(I)
A D,r0+24(FP)
X
a3:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn13497(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);Y	a1;a0:A	D,J;B	G,D;a1:A	J,40a;B D,(f);A J,8a;L ·gcasmFwdFn13494(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a5;B	32(G),H;M	D,D;d	a2;F	12(D),I;A(H)(I*1),I;K	I,$1073741823;AU	a0;F	24(D),I;A(I)(H*1),H;M	H,H;T	a3;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn13538(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a5;A	D,H;Y	a3;a2:A	40a,J;V$24,J;A(J)(H*1),H;M	H,H;d	a4;a3:A	H,D
A D,r0+16(FP)
X
a4:A	J,44a;B	G,D;B D,(f);L ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a5;B	32(G),G;A	44a,H;A	D,(G)(H*1)
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn13630(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;A	J,H;A(H)(D*1),I;A	G,N;A(N)(D*1),O;A	O,(D)(H*1);F	4(J),H;A(H)(D*1),O;F	4(G),c;A(c)(D*1),P;A	P,(D)(H*1);F	8(J),H;A(H)(D*1),J;V$8,G;A(G)(D*1),P;A	P,(D)(H*1);A	I,(D)(N*1);A	O,(D)(c*1);A	J,(D)(G*1)
X

TEXT ·Fn13699(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	312(J),I;A(I)(H*1),I;M	I,I;d	a0;V$328,J;A(J)(H*1),J;AP	I;Y	a2;a0:R	D,D
A D,r0+16(FP)
X
a1:V$4,J;AP	I;a2:A	J,N;A(H)(N*1),N;K	N,G;d	a3;M	I,I;T	a1;K	N,G;a3:Af	CL;U	CL,D
A D,r0+16(FP)
X

TEXT ·Fn13708(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);F	1(G),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0;B	32(G),G
A	l1+12(FP),H
M	H,H;d	a1
A	l0+8(FP),J
A	D,I;A	J,N;Y	a3;a0:R	D,D
A D,r0+16(FP)
X
a1:V	D,H;A	H,H;u$0,(G)(H*1)
A D,r0+16(FP)
X
a2:AH	D;a3:A	J,O;U(G)(O*1),O;B	·_consts+664(SB),c;V	c,O;U(G)(O*1),O;A	D,c;u	R8B,(G)(c*1);AH	J;F(H)(N*1),O;K	J,O;AT	a2;A	I,D;Y	a1

TEXT ·Fn13714(SB),$0-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
n	AL,(D);K	N,J;d	a1;K	I,G;A	I,H;Ay	G,I;K	O,I;Ac	O,I;M	I,I;d	a0;B	32(D),c;Y	a5;a0:R	D,D;Y	a2;a1:R	D,D
A D,r0+32(FP)
X
a2:M	D,D;T	a3;K	O,H;Ac	O,H;K	G,H;A$1,J;A$-1,I;Ac	I,J;K	O,G;Ac	O,G;K	G,H;A$0,D;r	J,D;a3:
A D,r0+32(FP)
X
a4:AP	I;AH	J;AH	N;a5:A	J,P;U(P)(c*1),P;A	N,Z;U(Z)(c*1),Z;K	Z,P;T	a6;K	I,$1;T	a4;R	D,D;Y	a2;a6:s	Z,P;A	P,D;Y	a2

TEXT ·Fn13732(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);V$48,J;B D,(f);A J,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
V$88,J;B D,(f);A J,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
F	129(J),H;U(H)(G*1),H;M	H,H;d	a0;F	120(J),H;A(G)(H*1),I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;T	a0;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn13802(SB)
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
a0:V$136,J;B D,(f);A J,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),H
V$112,H;A(H)(G*1),J;B	·_consts+408(SB),H;A(G)(H*1),H;F(J)(J*2),I;F(H)(I*4),N;A	N,N;A(N)(G*1),O;F-1(O),c;K	c,$-3;AU	a1;V$10,O;U(O)(G*1),c;K	c,$255;d	a1;AP	c;u	R9B,(G)(O*1);a1:A$0,(G)(N*1);F(H)(I*4),H;F	8(H),H;A	H,H;A(H)(G*1),H;K	H,J;d	a2;A	I,36a;A	J,32a;B D,(f);A J,8a;L ·gcasmFwdFn13277(SB)
B	m+0(FP),G
B	32(G),G;A	32a,J;A	36a,I;a2:B	·_consts+672(SB),D;A(D)(G*1),H;AP	H;K	J,H;T	a5;M	J,J;d	a3;B	·_consts+408(SB),H;A(G)(H*1),H;F(H)(I*4),H;F-12(H),H;Y	a8;a3:R	H,H;Y	a6;a4:
X
a5:
X
a6:A	H,(G)(D*1);Y	a5;a7:AP	J;V$-12,H;a8:A	H,I;A(G)(I*1),I;M	I,I;T	a9;K	J,$1;T	a7;R	H,H;Y	a6;a9:A	J,H;Y	a6

TEXT ·Fn13774(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	N,N;d	a0;B	32(D),D;Y	a2;a0:
X
a1:AP	N;V$2,J;AH	G;a2:A	G,H;U(D)(H*1),I;AM$4,I;B	·_consts+680(SB),O;V	O,I;U(I)(D*1),I;A	J,O;u	SIB,(D)(O*1);U(D)(H*1),H;q$15,H;B	·_consts+680(SB),I;V	I,H;U(H)(D*1),H;F	1(J),I;A	I,I;u	DL,(D)(I*1);K	N,$1;T	a1;Y	a0

TEXT ·Fn13827(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;F-12(N),O;F-8(N),c;A	c,(H)(O*1);A	I,O;F-4(N),c;A	c,(H)(O*1);A$8391203,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;K	D,$-1;d	a1;B	32(H),I
A	l0+8(FP),O
V$16,O;A(O)(I*1),J;A	60a,O;F-4(O),c;A(c)(I*1),G;V$-8,O;A(O)(I*1),N;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13828(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:A	60a,D;A	D,80(H)
X

TEXT ·Fn13869(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
n	AL,(D);R	J,J;A	I,G;A	O,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13851(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;A	D,60a
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),N
A	D,I;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn13865(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G;A	60a,J;F	4(J),H;A(H)(G*1),H;AQ$6,H;AT	a1;A	J,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;T	a1;AQ$7,H;AT	a2;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:
X
a2:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
X

TEXT ·Fn13888(SB),$56-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
A	J,H;g	32(D),H;A(H),H;A	G,J;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13420(SB);B 16a,D
A	l2+16(FP),H
A	l3+20(FP),I
V	I,H
B	m+0(FP),I
K	40(I),$0;T	a2
A	l5+28(FP),O
V$-3,O;B	32(I),c;K	O,$-3;AU	a0;A	H,O;B(c)(O*1),O;k	D,O;d	a0;BE	D,O;w	O,O;Al	a1;a0:A	H,G;B	D,(c)(G*1);R	D,D
A D,r0+32(FP)
X
a1:B	I,D;A$2,J;A$8815141,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13870(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+32(FP)
X
a3:A$-1,D
A D,r0+32(FP)
X

TEXT ·Fn13890(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);B	·_consts+688(SB),N;B	·_consts+696(SB),O;U(I)(O*1),O;A(I)(N*1),I;M	O,O;d	a1;B	64(D),N;C	I,I;k	N,I;AG	a7;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),J;k	O,J;T	a6;B(H),I;A$8768012,J;A$2,G;L	I
B	m+0(FP),I
K	40(I),$0;d	a3;Y	a2;a1:B	64(D),N;C	I,I;k	N,I;AG	a5;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),J;k	O,J;T	a4;B(H),I;A$8867569,J;A$3,G;L	I
B	m+0(FP),I
K	40(I),$0;d	a3;a2:
X
a3:V$32,80(I)
X
a4:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:Y	a8

TEXT ·Fn13959(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;B	·_consts+704(SB),H;V	J,H;A(H)(G*1),H;M	H,H;T	a4;a0:B	·_consts+712(SB),H;V	J,H;A(H)(G*1),H;M	H,H;T	a3;a1:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
X
a2:
B	m+0(FP),D
B	32(D),I;A	G,H;B	I,G;a3:F	8(H),I;A(G)(I*1),G;A	G,32a;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);A	32a,G;M	G,G;T	a2
B	m+0(FP),D
A	l0+8(FP),J
Y	a1;a4:F	4(H),I;A(G)(I*1),G;A	G,36a;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H;M	H,H;T	a4
A	l0+8(FP),J
Y	a0

TEXT ·Fn13966(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	I,O;q$127,I;F(J)(I*4),J;B	·_consts+720(SB),I;V	I,J;A(J)(H*1),J;M	J,J;T	a1;a0:R	D,D
A D,r0+24(FP)
X
a1:A	J,I;A(H)(I*1),I;K	I,O;T	a7;F	4(J),I;A(I)(H*1),I;K	I,N;T	a7;F	8(J),I;A(I)(H*1),I;M	N,N;T	a2;R	P,P;Y	a6;a2:A	G,D;A	N,c;Y	a4;a3:AP	N;AH	I;AH	G;a4:A	I,P;U(P)(H*1),P;A	G,Z;U(Z)(H*1),Z;K	Z,P;T	a5;K	N,$1;T	a3;A	D,G;A	c,N;R	P,P;Y	a6;a5:s	Z,P;A	D,G;A	c,N;a6:M	P,P;d	a8;a7:V$20,J;A(J)(H*1),J;M	J,J;T	a1;Y	a0;a8:F	16(J),G;A(G)(H*1),D
A D,r0+24(FP)
X

TEXT ·Fn13981(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$15,J;A$28117620,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn14121(SB);C 24a,D
B	m+0(FP),D
B	32(D),H;g	·_consts+728(SB),H;A(H),J;At	J;A$15,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn14081(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;B	·_consts+736(SB),H;U(H)(G*1),H;M	H,H;T	a0;B	·_consts+744(SB),H;U(H)(G*1),H;AQ$0,H;AT	a1;a0:R	J,J;B D,(f);A J,8a;L ·gcasmFwdFn37753(SB);L Hp12(SB);Y	a3;a1:B	·_consts+752(SB),D;A$1,(G)(D*1)
X
a2:
X
a3:Y	a3

TEXT ·Fn13986(SB),$48-12
E
B m+0(FP),D
B	32(D),G;g	·_consts+760(SB),G;U(G),G;K	G,$1;T	a3
B	D,m+0(FP)
B D,(f);L ·gcasmFwdFn13957(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H;M	D,D;d	a0;B	·_consts+736(SB),I;U(H)(I*1),I;M	I,I;d	a3;B	·_consts+776(SB),I;A(I)(H*1),J;B	G,D;R	G,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13965(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;d	a1;Y	a3;a0:B	·_consts+768(SB),I;A(I)(H*1),J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn37926(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;K	D,$-1;T	a3;B	G,H;a1:B	H,D;B D,(f);L ·gcasmFwdFn10920(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+8(FP)
X
a3:R	D,D
A D,r0+8(FP)
X

TEXT ·Fn14074(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;B	H,48a;A(H)(G*1),I;M	I,I;Ag	a0
A	J,l0+8(FP)
A$12,I;R	N,N;Y	a2;a0:F	8(J),H;A	H,44a;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;A	44a,H;A$0,(G)(H*1);B	48a,H;B$0,(G)(H*1)
X
a1:A	40a,O;V$24,O
A	l0+8(FP),J
A	O,I;A	H,N;a2:A	N,36a;A	I,40a;F	8(J),H;A(G)(H*1),H;V	I,H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H;AH	H;B	48a,I;A(I)(G*1),N;K	N,H;AY	a1
A	l0+8(FP),J
Y	a0

TEXT ·Fn14108(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),N;A	N,80(D);B	·_consts+784(SB),N;A(N)(H*1),N;M	J,J;Al	a0;K	J,N;Al	a1;M	J,J;a0:AA	a3;R	c,c;Y	a8;a1:B	·_consts+792(SB),O;A(H)(O*1),O;M	O,O;d	a3;F(J)(J*4),c;F(O)(c*4),P;A	P,P;A(P)(H*1),P;M	P,P;Al	a2;A	P,J;Y	a3;a2:F(O)(c*4),O;F	8(O),O;A	O,O;U(H)(O*1),O;K	O,$1;d	a7;a3:K	J,N;Al	a4;R	c,c;Y	a8;a4:B	·_consts+792(SB),N;A(H)(N*1),N;M	N,N;T	a5;R	c,c;Y	a8;a5:F(J)(J*4),O;F(N)(O*4),c;F	12(c),c;A	c,c;A(c)(H*1),c;M	c,c;T	a6;R	c,c;Y	a8;a6:F(N)(O*4),N;F	16(N),N;A	N,N;A(N)(H*1),N;F-4(I),O;A	O,O;A	N,(H)(O*1);Y	a8;a7:B	·_consts+800(SB),N;A$8,(H)(N*1);R	c,c;a8:M	c,c;T	a9;A$8,G;Y	aa;a9:
B	D,m+0(FP)
A	G,l1+12(FP)
A	I,56a;A	c,60a;A	c,J;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),J
B	120(J),G;B	128(J),H;B	288(G),G;A	D,N
A	l1+12(FP),I
B	H,D;B	G,H;A	60a,G;y$-24;L	H;y$24;M	D,D;d	ab
B	m+0(FP),G
B	32(G),H;A	56a,I;A	D,J;B	G,D;A	J,G;aa:g	·_consts+800(SB),H;A	G,(H);A$-1,G;Y	ac;ab:
B	m+0(FP),D
A	56a,I;R	G,G;ac:A	I,80(D);A	G,D
A D,r0+16(FP)
X

TEXT ·Fn14162(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A(G)(H*1),H;M	H,H;Ag	a2;V$12,J;A(J)(G*1),J;A	J,I;A(G)(I*1),I;K	H,$1;T	a0;B	I,N;Y	a1;a0:F	4(J),N;A(N)(G*1),N;v$28,N;BE	I,N;K	H,$2;d	a1;F	8(J),H;A(H)(G*1),G;v$56,G;BE	G,N;a1:B	N,D
B D,r0+16(FP)
X
a2:R	D,D
B D,r0+16(FP)
X

TEXT ·Fn14177(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;g	H,I;C(I),I;A	G,O;g	O,H;C(H),H;g	I,H;k	H,$76695843;Al	a0;B	D,H;Y	a3;a0:K	N,G;T	a1;A	J,H;A	G,J;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn31622(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a2;Y	a5;a1:A	J,H;A	G,J;A	N,G;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn31618(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a5;a2:M	D,D;d	a6;K	D,$-2;d	a4;a3:B	H,D;B D,(f);L ·gcasmFwdFn14151(SB)
B	m+0(FP),G
K	40(G),$0;T	a5;L Hp12(SB);Y	a8;a4:B	H,D;A$9722699,J;B D,(f);A J,8a;L ·gcasmFwdFn14149(SB)
B	m+0(FP),G
K	40(G),$0;T	a5;L Hp12(SB);Y	a7;a5:
X
a6:
X
a7:Y	a7;a8:Y	a8

TEXT ·Fn14289(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;A$28158944,H;Y	a1;a0:A	I,H;a1:A	H,H;A(H)(G*1),I;M	I,I;d	a2;F	20(I),N;A(N)(G*1),N;K	J,N;T	a0
B	D,m+0(FP)
A	I,36a;A	I,I;A(I)(G*1),I;A	I,(G)(H*1);A	N,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	36a,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);R	D,D
A D,r0+16(FP)
X
a2:B	·_consts+800(SB),H;A$28,(G)(H*1);A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn14322(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn14323(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G
A	l0+8(FP),H
V$8,H;U(G)(H*1),H;B	·_consts+368(SB),I;A(G)(I*1),G;M	G,G;Aa	CL;U	CL,G;AO	G,H;AQ$0,H;AN	a3;A	H,52a
A	l1+12(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l1+12(FP),I
V$8,I;A$1,(H)(I*1);B	·_consts+368(SB),I;A(H)(I*1),H;M	H,H;d	a0;A	52a,H;Y	a3;a0:R	J,J;A$8721088,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:A	52a,H;a3:Au	H;q$1,H;A	H,D
A D,r0+16(FP)
X

TEXT ·Fn14326(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;B	·_consts+808(SB),I;A(I)(H*1),I;M	I,I;d	a2;F	8(J),N;F	8(I),O;U(O)(H*1),O;A(N)(H*1),G;AQ$2,O;AT	a0;F	16(I),N;A(N)(H*1),N;F	12(I),O;A(O)(H*1),O;AO	G,O;F(N)(O*4),O;A	O,O;A(O)(H*1),O;K	O,$-1;T	a6;R	O,O;Y	a5;a0:F	20(I),N;A(H)(N*1),N;k	N,G;AG	a1;F	16(I),N;A	G,O;AI$4,O;V(H)(N*1),O;F	8(O),N;U(N)(H*1),N;M	N,N;T	a5;a1:R	N,N;Y	a4;a2:B D,(f);A J,8a;L ·gcasmFwdFn13600(SB)
B	m+0(FP),G
K	40(G),$0;T	a3
X
a3:
X
a4:M	N,N;d	a2
A	J,l0+8(FP)
A	N,N;B(H)(N*1),H;B	H,56a;A	I,J;B D,(f);A J,8a;B G,16a;L ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H;g	·_consts+816(SB),H;A(H),J;B	56a,G;B D,(f);A J,8a;B G,16a;L ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),J
K	40(J),$0;T	a3;B	120(J),H;B	128(J),D;B	272(H),H;B	56a,G;y$-32;L	H;y$32
B	m+0(FP),D
A	l0+8(FP),J
Y	a2;a5:A	O,N;Y	a4;a6:F(O)(N*1),c;F	16(c),c;A	c,c;B(H)(c*1),c;F(O)(N*1),P;k	c,G;T	a7;F(O)(N*1),c;F	24(c),c;A	c,c;A(c)(H*1),c;M	c,c;d	a8;a7:F(O)(N*1),O;F	12(O),O;A	O,O;A(O)(H*1),O;K	O,$-1;T	a6;R	O,O;Y	a5;a8:A	P,N;Y	a4

TEXT ·Fn14376(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;F	60(J),O;A(O)(H*1),c;F	56(J),P;A(P)(H*1),P;K	P,c;T	a0;R	P,P;Y	a2;a0:s	c,P;K	N,P;Ac	N,P;M	P,P;d	a1
A	I,l3+20(FP)
B	H,56a;A	O,52a;A	P,48a;A	G,J;A	c,G;A	P,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);B	56a,H
A	l3+20(FP),I
A	52a,O;A	48a,P;a1:V	P,(H)(O*1);a2:A	I,G;A	P,(H)(G*1);A$1,D
A D,r0+24(FP)
X

TEXT ·Fn14442(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),H
V	D,H
A	l1+12(FP),I
A	I,N;U(N)(G*1),N;A	H,O;u	DIB,(G)(O*1);M	N,N;d	a0;R	D,D;Y	a2;a0:
X
a1:AH	D;a2:F(D)(I*1),J;F	1(J),J;A	J,J;U(G)(J*1),J;F(D)(H*1),N;F	1(N),N;A	N,N;u	BL,(G)(N*1);M	J,J;T	a1
X

TEXT ·Fn14453(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),O;A	O,72a;F-16(O),c;A	c,80(D);F-8(O),c;A	c,76a;A$0,(H)(c*1);A	J,c;g	c,H;AK(H),G;F-4(O),H;F	1(J),N;V$-8,O;A	H,J;R	I,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn14451(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a0;R	D,D
A D,r0+16(FP)
X
a0:B	32(H),G;A	72a,J;F-4(J),I;A(I)(G*1),I
A	l1+12(FP),N
A	N,N;M	D,D;A$65533,O;r	O,I;A	I,(G)(N*1);A	76a,I;A(I)(G*1),D;A	J,80(H);AP	D
A D,r0+16(FP)
X

TEXT ·Fn14454(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;A	I,56a;F-16(I),O;A	O,80(D);F-4(I),O;A	O,60a;A$0,(H)(O*1);V$-4,I;R	N,N;A	J,H;A	G,J;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn14452(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;M	D,D;T	a0;A	60a,J;A(G)(J*1),G
A	l0+8(FP),J
Y	a1;a0:
A	l0+8(FP),J
F	2(J),I;u$-67,(G)(I*1);A	J,I;Aj$-16401,(G)(I*1);A$3,G;a1:A	56a,I;A	I,80(H);F(G)(J*1),D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn14465(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	8(J),N;A(N)(I*1),O;F	12(J),c;A	O,P;A(P)(I*1),P;V$8,P;g	I,P;C(P),P;B	64(D),Z;A(c)(I*1),G;k	Z,P;AG	a6;B	56(D),I;v$4,P;B(P)(I*1),c;B	8(P)(I*1),H;B	Ty6(SB),I;k	c,I;T	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,28a;B(H),I;A	O,J;L	I
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I;A	28a,N;A(N)(I*1),J;A	J,N;A(N)(I*1),N;V$8,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a4;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty6(SB),I;k	O,I;T	a3;B(H),I
A	l0+8(FP),G
L	I
B	m+0(FP),I
K	40(I),$0;d	a2;a1:
X
a2:V$32,80(I)
X
a3:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn14480(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A$23818008,D;A$8860603,I;Y	a1;a0:V$12,D;a1:A	D,N;A(H)(N*1),N;K	N,J;T	a2;F-4(D),N;A	N,N;A(N)(H*1),N;M	G,N;T	a3;a2:F	4(D),I;A	I,I;A(I)(H*1),I;M	I,I;T	a0;R	I,I;a3:A	I,D
A D,r0+16(FP)
X

TEXT ·Fn14533(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	4(J),H;A(H)(D*1),I;F	4(G),N;A	I,(D)(N*1);A	G,(D)(H*1);F	8(G),H;A	J,(D)(H*1);A	J,H;A(D)(H*1),H;A	G,I;A	H,(D)(I*1);A(N)(D*1),I;M	I,I;d	a0;V$8,I;A	G,(D)(I*1);a0:V$12,H;A(D)(H*1),I;K	I,J;T	a1;A	G,(D)(H*1);a1:
X

TEXT ·Fn14630(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
n	AL,(D);B D,(f);A J,8a;L ·gcasmFwdFn14741(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;A	D,60a;B	32(G),H;F	16(D),I;A$34,(H)(I*1);B	·_consts+824(SB),I
A	l0+8(FP),N
V	N,I;A(I)(H*1),J;B	G,D
A	l2+16(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn14437(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),I;A	60a,O;F	20(O),c;A	D,(I)(c*1)
A	l3+20(FP),G
M	G,G;T	a0;R	D,D;Y	a1;a0:B	·_consts+824(SB),N
A	l0+8(FP),O
V	O,N;A(N)(I*1),J;B	H,D;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn14437(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),I;A	60a,O;a1:V$24,O;A	D,(I)(O*1)
A	l0+8(FP),G
F	1644(G),I;B	H,D;A	G,J;A	I,G
A	l2+16(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn14628(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;A	60a,H;F	4(H),J;A	D,(G)(J*1)
A	l1+12(FP),J
F	20(J),I;A(I)(G*1),I;M	I,I;T	a4;V$20,J;A	J,J;A	H,(G)(J*1);Y	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:A	H,D
A D,r0+24(FP)
X
a4:A	I,J;A(J)(G*1),I;M	I,I;T	a4;A	H,(G)(J*1);Y	a3

TEXT ·Fn14679(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;A	96(D),I;A	H,N;s	I,H;K	H,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
B	32(D),H;F-32(N),I;A	I,80(D);F	12(G),I;A(I)(H*1),H;M	H,H;d	a4
A	J,l0+8(FP)
A	G,l1+12(FP)
Y	a2;a1:B	H,D
A	l0+8(FP),J
A	I,H;a2:A	H,G;B D,(f);A J,8a;A G,12a;L ·Fn14679(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;M	D,D;d	a3;B	32(H),I;F	8(D),N;A(N)(I*1),I;M	I,I;T	a1;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
Y	a4;a3:B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
a4:B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn14681(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;V$32,80(H)
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X
a6:Y	a6

TEXT ·Fn14718(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A(I)(N*1),N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a5;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty0(SB),I;k	O,I;T	a4
B	D,m+0(FP)
A	G,l1+12(FP)
B(H),I;A$68,G;y$-24;L	I;y$24
B	m+0(FP),I
K	40(I),$0;T	a3;A	D,52a;B	32(I),H;B	H,56a;A	D,J;R	G,G;A$68,N;B	I,D;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l1+12(FP),H
M	H,H;d	a1;A	H,G;B	56a,H;B(H)(G*1),G;A	52a,D;F	48(D),J;B	G,(H)(J*1);Y	a2;a1:A	52a,D;B	56a,H;a2:F	44(D),G;A$4,(H)(G*1)
B	m+0(FP),G
V$32,80(G)
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X
a4:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn14724(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;F	124(J),N;A(N)(I*1),N;A	N,O;A(I)(O*1),O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a3;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty0(SB),I;k	c,I;T	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),I;A	N,J;A$68,G;y$-24;L	I;y$24
B	m+0(FP),I
K	40(I),$0;T	a0;A	D,48a;B	32(I),H;B	H,56a;A	D,J;R	G,G;A$68,N;B	I,D;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);A	48a,H;F	44(H),I;B	56a,O;A$4,(O)(I*1)
A	l0+8(FP),J
A	J,I;B(O)(I*1),I;F	48(H),c;B	I,(O)(c*1);F	92(J),I;A	I,52a;A(I)(O*1),I;V$36,H;A	I,(O)(H*1)
B	m+0(FP),D
A$10,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn14717(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:B	32(H),G;A	52a,H;A(H)(G*1),H;A	48a,D;F	40(D),J;A	H,(G)(J*1)
A D,r0+16(FP)
X
a2:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);AF	D,D

TEXT ·Fn14781(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),Z;F-16(Z),Q;A	Q,80(D);F	68(J),Q;A(Q)(H*1),Q;M	Q,Q;d	a0;F	4(Q),S;A	Q,Q;A(S)(H*1),S;A(Q)(H*1),Q;Y	a1;a0:R	Q,Q;R	S,S;a1:
B	D,m+0(FP)
A	Z,92a;V$-4,Z;A	I,(H)(Z*1);A	S,O;A	N,c;A	I,P;A	G,N;A	Q,I;R	G,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn14779(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;d	a2;R	D,D
A D,r0+24(FP)
X
a2:A	92a,G;A	G,80(H)
A D,r0+24(FP)
X

TEXT ·Fn14790(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
F-1(G),H;A	G,G;Ah(G)(G*1),G;Ah	1(G),G;A	N,I;Ah(I)(I*1),I;Ah	1(I),I;A	H,H;Ah(H)(H*1),H;Ah	1(H),H;M	J,J;A$11,D;r	J,D;BSRQ	G,G;g$-32,G;BF	G;V$-32,G;At	G;BSRQ	I,J;g$-32,J;BF	J;V$-33,J;At	J;K	J,G;Ay	G,J;BSRQ	H,G;g$-32,G;BF	G;V$-29,G;At	G;K	D,G;Ay	G,D;K	D,J;Ac	J,D;K	D,$5;A$5,G;CMOVLLS	G,D;K	D,$12;A$12,G;BA	G,D
A D,r0+24(FP)
X

TEXT ·Fn150(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	80(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,48a;B	32(G),H;F	24(D),I;B$0,(H)(I*1);F	16(D),I;B$0,(H)(I*1);F	8(D),I;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);F	32(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	56(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;V$64,H;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:A	44a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,H;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(H),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	H,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(H),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(H),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(H),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(H),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(H),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(H),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),c;B(c)(G*1),c;F	8(H),P;B	c,(G)(P*1);A	N,c;B(c)(G*1),c;A	H,P;B	c,(G)(P*1);V$16,H;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,H;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),c;A	c,c;A(c)(G*1),c;F	8(H),P;A	P,P;A	c,(G)(P*1);F	4(H),P;A	P,P;A	I,(G)(P*1);A	H,I;A	O,(G)(I*1);M$65280,c;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(H),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn15073(SB),$32-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a9;a0:F-32(O),I;A	I,80(D);M	J,J;d	a3
B	D,m+0(FP)
F	20(J),I;U(N)(I*1),I;AQ$2,I;AT	a1;F	4(J),I;B	·_consts+832(SB),O;g	N,O;C(O),O;B	64(D),c;A(N)(I*1),I;k	c,O;AG	a8;B	56(D),N;v$4,O;B(O)(N*1),c;B	8(O)(N*1),H;B	Ty2(SB),N;k	c,N;T	a7
A	J,l0+8(FP)
B(H),G;A	I,J;L	G
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),N
A	l0+8(FP),J
a1:g	·_consts+832(SB),N;C(N),I;B	64(D),N;k	N,I;AG	a6;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),I;k	O,I;T	a5;B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;d	a4;a2:
X
a3:B	D,G;a4:V$32,80(G)
X
a5:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:B	c,D;B	N,J;B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);a9:Y	a9

TEXT ·Fn15074(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;T	a0;R	G,G;Y	a4;a0:M	G,G;T	a1;R	G,G;Y	a4;a1:B	32(D),H;F	20(J),I;A(I)(H*1),I;M$3,I;d	a2;R	G,G;Y	a4;a2:F	8(J),I;A(I)(H*1),N;K	G,N;AG	a3;R	G,G;Y	a4;a3:s	G,N;A	N,(H)(I*1);A	J,I;V	G,(H)(I*1);V$12,J;s	G,(H)(J*1);a4:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn15079(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;T	a0;A$-1,D;Y	a3;a0:B	32(D),H;F	20(J),I;U(H)(I*1),I;M$7,I;d	a1;A$-1,D;Y	a3;a1:F	12(J),I;A(I)(H*1),I;F	8(J),N;A(N)(H*1),O;s	O,I;K	G,I;AG	a2;A$-1,D;Y	a3;a2:V	O,G;A	G,(H)(N*1);A	J,J;A(H)(J*1),J;V	J,G;A	G,G;u$0,(H)(G*1);R	D,D;a3:
A D,r0+16(FP)
X

TEXT ·Fn15092(SB),$32-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	aa;a0:F-32(O),I;A	I,80(D);M	J,J;d	a4;F	12(J),I;A(N)(I*1),I;K	I,$3;T	a1;A$16,G;Y	a2;a1:R	G,G;a2:F(G)(J*1),I;A	I,I;B	·_consts+832(SB),O;g	N,O;C(O),O;B	64(D),c;A(N)(I*1),I;k	c,O;AG	a9;B	56(D),N;v$4,O;B(O)(N*1),c;B	8(O)(N*1),H;B	Ty2(SB),N;k	c,N;T	a8
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	I,J;L	G
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),I;g	·_consts+832(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a7;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),J;k	O,J;T	a6;B(H),G
A	l0+8(FP),J
L	G
B	m+0(FP),G
K	40(G),$0;d	a5;a3:
X
a4:B	D,G;a5:V$32,80(G)
X
a6:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:B	c,D;B	N,J;B	Ty1(SB),G;L	Tsig(SB);a9:L	Tbnd(SB);aa:AF	D,D;Y	aa

TEXT ·Fn15124(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),O;F-16(O),H;B	32(D),c;A	H,80(D);K	J,$9370927;d	a1;M	J,J;T	a0;A$-1,G;Y	a2;a0:A	J,G;A$9370927,H;Y	ae;a1:R	G,G;a2:M	G,G;d	a4;K	J,$9367206;d	a6;M	J,J;d	a3;A	J,G;A$9367206,H;Y	ab;a3:A$-1,G;Y	a7;a4:A$24050604,G;a5:A	O,80(D);A	G,D
A D,r0+16(FP)
X
a6:R	G,G;a7:M	G,G;T	a8;A$24050604,G;Y	a5;a8:
B	D,m+0(FP)
A	O,76a;V$-4,O;A$3,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn15122(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a9;B	32(H),J;A	76a,O;F-4(O),I;A(J)(I*1),G;B	H,D;Y	a5;a9:R	D,D
A D,r0+16(FP)
X
aa:AH	J;AH	H;ab:A	J,P;U(P)(c*1),P;B	·_consts+840(SB),Z;V	Z,P;U(P)(c*1),P;A	H,Q;U(Q)(c*1),Q;V	Q,Z;U(Z)(c*1),Z;s	Z,P;M	P,P;T	ac;M	Q,Q;T	aa;A	G,J;Y	a6;ac:A	G,J;A	P,G;Y	a7;ad:AH	J;AH	H;ae:A	J,P;U(P)(c*1),P;B	·_consts+840(SB),Z;V	Z,P;U(P)(c*1),P;A	H,Q;U(Q)(c*1),Q;V	Q,Z;U(Z)(c*1),Z;s	Z,P;M	P,P;T	af;M	Q,Q;T	ad;A	G,J;Y	a1;af:A	G,J;A	P,G;Y	a2

TEXT ·Fn15132(SB),$96-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
B	32(D),H;M	I,I;d	a2;A	N,c;A(H)(c*1),P;A	O,O;A(H)(O*1),N;K	N,P;A	N,Z;An	P,Z;M	Z,Z;T	a0;K	N,P;Y	a1;a0:B	H,80a;B	c,72a;A	P,52a;B	O,64a;A	N,60a;A	Z,56a;A	G,J;A	I,G;A	Z,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	60a,D;A	52a,H;K	D,H;B	80a,H;A	D,N;B	64a,O;B	72a,c;A	56a,Z;a1:A	Z,(H)(c*1);A	Z,(H)(O*1);A$-3,G;An	G,N;A	N,D
A D,r0+32(FP)
X
a2:A	O,G;A$0,(H)(G*1);A	N,G;A$0,(H)(G*1);R	D,D
A D,r0+32(FP)
X

TEXT ·Fn15138(SB),$24-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
B	32(D),H;M	I,I;d	a4;M	G,G;d	a3;M	N,N;d	a2;M	O,O;d	a1;A	O,J;A(H)(J*1),O;M	O,O;Ag	a0;B	J,8a;A	N,c;A(H)(c*1),c;q$-2,c;V	I,O;A	O,0a;V	G,c;A	I,D;A	G,P;Y	a9;a0:A	G,D;A	I,O;Y	a7;a1:A$-1,D;Y	a6;a2:A$-1,D;Y	a6;a3:A$-1,D;Y	a6;a4:A	N,J;A(H)(J*1),I;K	I,$2;Al	a5;A	G,G;Aj$-257,(H)(G*1);A$2,(H)(J*1);A	O,G;A$0,(H)(G*1);A$2,D
A D,r0+32(FP)
X
a5:A$0,(H)(J*1);A	O,G;A$0,(H)(G*1);R	D,D
A D,r0+32(FP)
X
a6:
A D,r0+32(FP)
X
a7:A	G,c;s	D,c;a8:A	N,N;s	D,G;A	G,(H)(N*1);s	O,I;A	I,(H)(J*1);A	c,D;Y	a6;a9:A	I,Z;U(H)(Z*1),Z;AK	R11B,Q;M	Q,Q;Al	aa;K	G,c;AN	ak;F	1(G),Q;u$0,(H)(Q*1);A	G,Q;u	R11B,(H)(Q*1);AH	I;V$2,G;Y	aj;aa:K	Q,$-33;AU	ab;K	Q,$-62;AT	al;q$31,Q;A$2,W;A$128,Z;Y	ae;ab:K	Q,$-16;A$65536,Z;A$2048,S;Ac	S,Z;AN	ac;A$3,W;Y	ad;ac:A$4,W;ad:q$15,Q;ae:A	O,S;s	I,O;K	W,O;AY	am;A$1,O;Y	ag;af:A	0a,S;A	J,Q;B	8a,J;ag:F(I)(O*1),S;A	S,S;U(H)(S*1),S;A	S,4a;q$192,S;K	S,$128;T	at;A	Q,S;AI$6,Q;A	4a,J;q$63,J;AH	O;AO	Q,J;K	W,O;T	af;K	Z,J;AU	as;K	Q,$1114111;AU	ar;q$67108832,S;K	S,$864;d	aq;K	Q,$65535;AU	ah;K	G,c;AN	an;A	G,O;u	BL,(H)(O*1);AM$8,Q;A$1,J;A$2,O;Y	ai;ah:A	c,O;s	G,c;K	c,$4;Al	ap;F	2(G),c;u	BL,(H)(c*1);V$-65536,J;A	J,c;AM$10,J;A	G,Z;u	BL,(H)(Z*1);AM$18,c;AO$216,c;F	1(G),J;u	R9B,(H)(J*1);AM$8,Q;q$3,Q;AO$-36,Q;A	O,c;A$3,J;A$4,O;ai:V	G,J;A	J,J;u	R12B,(H)(J*1);V	W,I;V	O,G;B	8a,J;A	0a,O;aj:K	I,O;AT	a9;Y	ao;ak:A	D,O;A$-3,c;A	P,D;Y	a8;al:A	D,O;A$-2,c;A	P,D;Y	a8;am:A	D,O;A	P,D;Y	a7;an:B	8a,J;A	D,O;A$-3,c;A	P,D;Y	a8;ao:A	D,O;A	P,D;Y	a7;ap:B	8a,J;A	D,O;A$-3,c;A	P,D;Y	a8;aq:B	8a,J;A	D,O;A$-2,c;A	P,D;Y	a8;ar:B	8a,J;A	D,O;A$-2,c;A	P,D;Y	a8;as:B	8a,J;A	D,O;A$-2,c;A	P,D;Y	a8;at:A	D,O;A$-2,c;A	P,D;Y	a8

TEXT ·Fn1514(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;M	J,J;T	a0;R	I,I;Y	a2;a0:A	J,I;A(I)(H*1),I;M	I,I;T	a1;R	I,I;Y	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
M	I,I;d	aa
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,52a;F	32(I),N;A(N)(H*1),N;F	8(I),O;A(O)(H*1),O;M	N,N;d	a6;A	O,44a;F	44(N),c;A(c)(H*1),c;M	c,c;d	a4;V$48,c;A(c)(H*1),c;M	c,c;d	a4;A	N,48a;A	c,J;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn15177(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a3;B	H,G;Y	a7;a3:B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,N;A	44a,O;B	I,H;A	52a,I;a4:F	40(N),c;A(H)(c*1),c;K	c,$1;d	a6;V$48,N;A(N)(H*1),N;M	N,N;d	a6;V$48,N;A(N)(H*1),H;M	H,H;d	a6;A	H,J;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn15177(SB);C 16a,D;M	D,D;d	a5
B	m+0(FP),H
B	32(H),I;B	H,G;Y	a7;a5:
B	m+0(FP),D
A	44a,O;a6:A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn15111(SB);C 16a,D
B	m+0(FP),G
B	32(G),I;a7:A	52a,H;F	16(H),N;A	D,(I)(N*1);F	12(H),N;A	D,(I)(N*1);M	D,D;d	a8;F	40(D),N;A(N)(I*1),N;Y	a9;a8:R	N,N;a9:V$40,H;A	N,(I)(H*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn1614(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	ab
A D,r0+16(FP)
X
aa:A$11,J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;d	ac;ab:R	D,D
A D,r0+16(FP)
X
ac:A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn1515(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;M	J,J;T	a0;R	I,I;Y	a2;a0:A	J,I;A(I)(H*1),I;M	I,I;T	a1;R	I,I;Y	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
M	I,I;d	aa
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,52a;F	32(I),N;A(N)(H*1),N;F	8(I),O;A(O)(H*1),O;M	N,N;d	a6;A	O,44a;F	44(N),c;A(c)(H*1),c;M	c,c;d	a4;V$48,c;A(c)(H*1),c;M	c,c;d	a4;A	N,48a;A	c,J;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn15177(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a3;B	H,G;Y	a7;a3:B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,N;A	44a,O;B	I,H;A	52a,I;a4:F	40(N),c;A(H)(c*1),c;K	c,$1;d	a6;V$48,N;A(N)(H*1),N;M	N,N;d	a6;V$48,N;A(N)(H*1),H;M	H,H;d	a6;A	H,J;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn15177(SB);C 16a,D;M	D,D;d	a5
B	m+0(FP),H
B	32(H),I;B	H,G;Y	a7;a5:
B	m+0(FP),D
A	44a,O;a6:A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn15111(SB);C 16a,D
B	m+0(FP),G
B	32(G),I;a7:A	52a,H;F	16(H),N;A	D,(I)(N*1);F	12(H),N;A	D,(I)(N*1);M	D,D;d	a8;F	40(D),N;A(N)(I*1),N;Y	a9;a8:R	N,N;a9:V$40,H;A	N,(I)(H*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn1596(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	ab
A D,r0+16(FP)
X
aa:A$11,J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;d	ac;ab:R	D,D
A D,r0+16(FP)
X
ac:A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn1516(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;M	J,J;T	a0;R	I,I;Y	a2;a0:A	J,I;A(I)(H*1),I;M	I,I;T	a1;R	I,I;Y	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
M	I,I;d	aa
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,52a;F	32(I),N;A(N)(H*1),N;F	8(I),O;A(O)(H*1),O;M	N,N;d	a6;A	O,44a;F	44(N),c;A(c)(H*1),c;M	c,c;d	a4;V$48,c;A(c)(H*1),c;M	c,c;d	a4;A	N,48a;A	c,J;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn15177(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a3;B	H,G;Y	a7;a3:B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,N;A	44a,O;B	I,H;A	52a,I;a4:F	40(N),c;A(H)(c*1),c;K	c,$1;d	a6;V$48,N;A(N)(H*1),N;M	N,N;d	a6;V$48,N;A(N)(H*1),H;M	H,H;d	a6;A	H,J;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn15177(SB);C 16a,D;M	D,D;d	a5
B	m+0(FP),H
B	32(H),I;B	H,G;Y	a7;a5:
B	m+0(FP),D
A	44a,O;a6:A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn15111(SB);C 16a,D
B	m+0(FP),G
B	32(G),I;a7:A	52a,H;F	16(H),N;A	D,(I)(N*1);F	12(H),N;A	D,(I)(N*1);M	D,D;d	a8;F	40(D),N;A(N)(I*1),N;Y	a9;a8:R	N,N;a9:V$40,H;A	N,(I)(H*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn1597(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	ab
A D,r0+16(FP)
X
aa:A$11,J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;d	ac;ab:R	D,D
A D,r0+16(FP)
X
ac:A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn15336(SB),$64-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
n	AL,(D);M	J,J;d	a4;B	32(D),H;F	264(J),I;A$-1,(H)(I*1);F	104(J),I;A(I)(H*1),I;M	I,I;d	a0;F	12(J),I;A(I)(H*1),I;M	I,I;d	a0;F	8(J),I;A(I)(H*1),G;M	G,G;d	a0;F	44(G),I;A(I)(H*1),I;M	I,I;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
F	52(J),I;A(I)(H*1),N;V$108,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn15528(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),H
A	l0+8(FP),G
F	100(G),J;q	D,(H)(J*1);A	G,J;a0:F	56(J),D;A(H)(D*1),G;M	G,G;Ag	a4;F-1(G),I;A	I,(H)(D*1);F	64(J),D;A(H)(D*1),D;K	G,$1;d	a1;F(D)(G*4),I;F-8(I),I;A	I,I;A(H)(I*1),I;Y	a2;a1:R	I,I;a2:V$52,J;A	I,(H)(J*1);F(D)(G*4),D;F-4(D),D;A	D,D;A$0,(H)(D*1);Y	a4;a3:
X
a4:
X

TEXT ·Fn15545(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;s	H,G;K	G,$65536;AA	a0;L Hp12(SB);Y	a7;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;F-32(I),H;A	H,80(D);A	J,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn14042(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;g	·_consts+832(SB),H;C(H),H;B	64(G),I;k	I,H;AG	a6;B	56(G),I;v$4,H;B(I)(H*1),N;B	8(I)(H*1),H;B	Ty2(SB),J;k	N,J;T	a5;A	D,52a;B(H),I;B	G,D
A	l0+8(FP),J
y$-24;L	I;y$24
B	m+0(FP),G
K	40(G),$0;T	a4;A	52a,H;M	H,H;AA	a2;B	32(G),H;B	·_consts+800(SB),J;A(J)(H*1),J;F-2(J),I;K	I,$73;AU	a1;B	·_consts+848(SB),I;F(I)(J*2),J;F-4(J),J;A	J,J;AJ(H)(J*1),H;Y	a3;a1:A$1500,H;Y	a3;a2:R	H,H;a3:V$32,80(G);A	H,D
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X
a5:B	N,D;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:Y	a7

TEXT ·Fn15580(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,J;d	a2;M	J,J;d	a1;M	G,G;d	a0;B	32(D),H;Y	a5;a0:A$1,D
A D,r0+16(FP)
X
a1:A$-1,D
A D,r0+16(FP)
X
a2:R	D,D;a3:
A D,r0+16(FP)
X
a4:AH	J;AH	G;a5:A	J,I;U(I)(H*1),I;A	G,N;U(N)(H*1),N;s	N,I;M	I,I;T	a6;M	N,N;T	a4;Y	a2;a6:A	I,D;Y	a3

TEXT ·Fn15615(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	G,G;d	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,l2+16(FP)
B	32(D),I;Y	a1;a0:B	H,D
A	l0+8(FP),J
A	l2+16(FP),N
A	O,G;a1:F	4(J),O;A(O)(I*1),O;M	O,O;d	a3;F	8(J),c;F	20(G),P;B	64(D),Z;C	O,O;A(c)(I*1),c;A(P)(I*1),I;k	Z,O;AG	a6;B	56(D),Z;v$4,O;B(Z)(O*1),Q;B	8(Z)(O*1),H;B	Ty7(SB),O;k	Q,O;T	a5;A	P,60a;A	G,56a;B(H),O;A	c,J;A	I,N;y$-32;L	O;y$32
B	m+0(FP),I
K	40(I),$0;T	a2;M	D,D;T	a3;B	I,D;A	56a,J
A	l2+16(FP),G
A$8994066,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn15437(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a4;B	32(H),I;A	60a,O;A(O)(I*1),O;M	O,O;T	a0;Y	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:R	D,D;a4:
A D,r0+24(FP)
X
a5:B	Q,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);AF	D,D

TEXT ·Fn1566(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;A	I,O;F-4(N),c;A	c,(H)(O*1);A$9223099,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;K	D,$-1;d	a1;B	32(H),O
A	l0+8(FP),c
V$16,c;A(c)(O*1),c;V$-16,c;A	c,c;A(c)(O*1),J;A	60a,c;V$-4,c;A(c)(O*1),G;B	H,D;R	N,N
A	l1+12(FP),I
B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn1674(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:A	60a,D;A	D,80(H)
X

TEXT ·Fn15715(SB),$184-20
E;PXOR X15,X15
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,172a;F-16(H),Q;V$-4,H;g	32(D),H;A	Q,80(D);A	N,(H);A$0,88a;z	X15,92a;B$0,108a;A	G,116a;A	N,120a;R	G,G;A	G,N;A	G,I;A	G,O;A$1,c;A	J,P;A$3,Z;A	G,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;A 88a,Q;A Q,40a;A 92a,Q;A Q,44a;A 96a,Q;A Q,48a;A 100a,Q;A Q,52a;A 104a,Q;A Q,56a;A 108a,Q;A Q,60a;A 112a,Q;A Q,64a;A 116a,Q;A Q,68a;A 120a,Q;A Q,72a;L ·gcasmFwdFn15150(SB);C 80a,D
B	m+0(FP),H
K	40(H),$0;T	a0;M	D,D;AA	a1;B	H,D;R	J,J;A	J,G;A	G,N;A$1,I;A	G,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn15147(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:A	172a,D;A	D,80(H)
X

TEXT ·Fn15725(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	N,N;T	a0;R	D,D;Y	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	88(J),I;A(I)(H*1),J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn15106(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a5;B	32(H),c
A	l0+8(FP),P
F	20(P),Z;A(Z)(c*1),J;M	J,J;d	a1;B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn15273(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;Y	a4;a1:B	H,D;R	J,J;A	J,G;A	G,N;A$1,I;A	G,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn15147(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:B	32(H),G;a4:
A	l0+8(FP),H
F	16(H),J;A$6,(G)(J*1);A	H,H;A$2,(G)(H*1);R	D,D;a5:
A D,r0+24(FP)
X

TEXT ·Fn15775(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;T	a0;R	G,G;Y	a6;a0:M	G,G;T	a1;R	G,G;Y	a6;a1:
B	D,m+0(FP)
M	N,N;d	a2
A	N,l2+16(FP)
A	N,I;A$-1,O;A	O,c;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn15753(SB)
B	m+0(FP),H
K	40(H),$0;T	a3
A	l2+16(FP),D
A D,r0+24(FP)
X
a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
B D,(f);A J,8a;L ·gcasmFwdFn15747(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H;M	D,D;d	a5
A	l0+8(FP),J
F	28(J),P;A	D,(H)(P*1);R	N,N;A	D,I;A$-1,O;A	O,c;B	G,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn15753(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:B	32(H),H;a5:
A	l0+8(FP),G
V$28,G;A(H)(G*1),G;a6:A	G,D
A D,r0+24(FP)
X

TEXT ·Fn1580(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;V$36,J;A(J)(H*1),J;M	J,J;d	a5;F	16(J),I;A(I)(H*1),N;K	G,N;d	a4;M$1,N;A$0,O;A	N,c;r	O,N;M	N,N;T	a3;V$8,J;A(J)(H*1),J;K	G,J;d	a2;M	J,J;d	a1;M	G,G;d	a0;A	G,D;Y	ab;a0:R	D,D;Y	a7;a1:R	D,D;Y	a7;a2:A$1,D;Y	a7;a3:R	D,D;Y	a6;a4:A$1,D
A D,r0+16(FP)
X
a5:R	D,D;a6:
A D,r0+16(FP)
X
a7:M	D,D;T	a8;R	D,D;Y	a6;a8:M	c,c;d	a9;A$1,D;Y	a6;a9:A	G,(H)(I*1);A$1,D;Y	a6;aa:AH	J;AH	G;ab:A	J,N;U(N)(H*1),N;A	G,O;U(O)(H*1),O;K	O,N;T	ac;M	N,N;T	aa;A	D,G;A$1,D;Y	a7;ac:A	D,G;R	D,D;Y	a7

TEXT ·Fn15806(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;T	a0;R	D,D;Y	a5;a0:M	G,G;AY	a1;R	D,D;Y	a5;a1:B	32(D),I;g	·_consts+856(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),G;A$160,J;y$-32;L	G;y$32
B	m+0(FP),G
K	40(G),$0;T	a2;M	D,D;T	a4;B	G,D;R	J,J;A	J,G;A	G,N;A$18,I;A	G,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn15147(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X
a4:A	D,68a;B	32(G),H;B	H,72a;A	D,J;A$160,N;B	G,D;R	G,G;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);A	68a,D;F	92(D),H
A	l1+12(FP),I
B	72a,O;A	I,(O)(H*1);F	88(D),H
A	l0+8(FP),I
A	I,(O)(H*1);a5:
A D,r0+16(FP)
X
a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);AF	D,D

TEXT ·Fn159(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;F-16(I),O;A	O,80(D);F	16(G),c;A(c)(H*1),c;F-3(c),P;K	P,$4;AY	a5;K	c,$3;T	a1;F	20(G),c;AJ(H)(c*1),c;F	22(G),P;A	P,P;U(P)(H*1),P;R$28261,c;R$100,P;AO	c,P;M	P,P;d	a0;R	c,c;Y	ac;a0:A$1,c;Y	ac;a1:K	c,$5;T	a3;F	20(G),c;A(H)(c*1),c;F	24(G),P;A	P,P;U(P)(H*1),P;R$1918989427,c;R$116,P;AO	c,P;M	P,P;d	a2;R	c,c;Y	ac;a2:A$1,c;Y	ac;a3:K	c,$7;T	ab;F	20(G),c;A(H)(c*1),c;F	23(G),P;A	P,P;A(H)(P*1),P;R$1920103779,c;R$1953391986,P;AO	c,P;M	P,P;d	a4;R	c,c;Y	ac;a4:A$1,c;Y	ac;a5:K	P,$8;AY	a9;K	c,$8;T	a7;F	20(G),c;B(H)(c*1),c;B$7809653462537629289,P;k	c,P;d	a6;R	c,c;Y	ac;a6:A$1,c;Y	ac;a7:K	c,$11;T	ab;F	20(G),c;F	23(G),P;A	P,P;B$7954890152741135730,Z;BD(H)(c*1),Z;B$8315161612809040501,c;BD(H)(P*1),c;BE	Z,c;w	c,c;d	a8;R	c,c;Y	ac;a8:A$1,c;Y	ac;a9:K	c,$16;T	aa;F	20(G),c;B(H)(c*1),c;F	28(G),P;A	P,P;B$6874010861743337065,Z;BD	c,Z;B$7310575178854198885,c;BD(H)(P*1),c;BE	Z,c;w	c,c;Af	R9B;U	R9B,c;Y	ac;aa:K	c,$18;T	ab;F	20(G),c;B(H)(c*1),c;F	28(G),P;A	P,P;F	36(G),Z;A	Z,Z;AJ(H)(Z*1),Z;B$6874010861743337065,Q;BD	c,Q;B$7017839073089909875,c;BD(H)(P*1),c;BE	Q,c;BD$25972,Z;BE	c,Z;w	Z,Z;Af	R9B;U	R9B,c;Y	ac;ab:R	c,c;ac:
B	D,m+0(FP)
A	I,52a;M	c,c;d	ad;F	16(J),c;A(c)(H*1),c;V$4,c;A(c)(H*1),c;V$-12,I;A	G,(H)(I*1);A	O,I;A	c,(H)(I*1);R	J,J;A$9200381,G;A	O,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	af;Y	ae;ad:B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13569(SB)
B	m+0(FP),H
K	40(H),$0;d	af;ae:
X
af:A	52a,D;A	D,80(H)
X

TEXT ·Fn15967(SB),$32-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),c;A	O,P;s	c,O;B	32(D),c;K	O,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(P),O;A	O,80(D);M	J,J;T	a1;B	D,O;Y	a4;a1:F	8(J),O;A(O)(c*1),O;M	O,O;T	a2;B	D,O;Y	a4;a2:A	O,O;A(O)(c*1),O;M	O,O;T	a3;B	D,O;Y	a4;a3:F	16(J),P;B	64(D),Z;C	O,O;A(P)(c*1),J;k	Z,O;AG	a7;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty8(SB),O;k	P,O;T	a6
B	D,m+0(FP)
B(H),O;L	O
B	m+0(FP),O
K	40(O),$0;T	a5;a4:V$32,80(O)
X
a5:
X
a6:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15968(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(O),I;A	I,80(D);M	J,J;T	a1;B	D,G;R	D,D;Y	a4;a1:F	8(J),I;A(I)(N*1),I;M	I,I;T	a2;B	D,G;R	D,D;Y	a4;a2:V$4,I;A(I)(N*1),I;M	I,I;T	a3;B	D,G;R	D,D;Y	a4;a3:F	16(J),O;B	64(D),c;C	I,I;A(O)(N*1),J;k	c,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a6
B	D,m+0(FP)
B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a5;a4:V$32,80(G)
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X
a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15969(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(O),I;A	I,80(D);M	J,J;T	a1;B	D,G;R	D,D;Y	a4;a1:F	8(J),I;A(I)(N*1),I;M	I,I;T	a2;B	D,G;R	D,D;Y	a4;a2:V$8,I;A(I)(N*1),I;M	I,I;T	a3;B	D,G;R	D,D;Y	a4;a3:F	16(J),O;B	64(D),c;C	I,I;A(O)(N*1),J;k	c,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a6
B	D,m+0(FP)
B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a5;a4:V$32,80(G)
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X
a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15970(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(O),I;A	I,80(D);M	J,J;T	a1;B	D,G;R	D,D;Y	a4;a1:F	8(J),I;A(I)(N*1),I;M	I,I;T	a2;B	D,G;R	D,D;Y	a4;a2:V$12,I;A(I)(N*1),I;M	I,I;T	a3;B	D,G;R	D,D;Y	a4;a3:F	16(J),O;B	64(D),c;C	I,I;A(O)(N*1),J;k	c,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a6
B	D,m+0(FP)
B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a5;a4:V$32,80(G)
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X
a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15971(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,c;s	O,I;B	32(D),O;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(c),I;A	I,80(D);M	J,J;T	a1;B	D,I;R	D,D;Y	a4;a1:F	8(J),I;A(I)(O*1),I;M	I,I;T	a2;B	D,I;R	D,D;Y	a4;a2:V$16,I;A(I)(O*1),I;M	I,I;T	a3;B	D,I;R	D,D;Y	a4;a3:F	16(J),c;B	64(D),P;C	I,I;A(c)(O*1),J;k	P,I;AG	a7;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty7(SB),I;k	c,I;T	a6
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a5;a4:V$32,80(I)
A D,r0+24(FP)
X
a5:R	D,D
A D,r0+24(FP)
X
a6:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15972(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(O),I;A	I,80(D);M	J,J;T	a1;B	D,I;R	D,D;Y	a4;a1:F	8(J),I;A(I)(N*1),I;M	I,I;T	a2;B	D,I;R	D,D;Y	a4;a2:V$20,I;A(I)(N*1),I;M	I,I;T	a3;B	D,I;R	D,D;Y	a4;a3:F	16(J),O;B	64(D),c;C	I,I;A(O)(N*1),J;k	c,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty0(SB),I;k	O,I;T	a6
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a5;a4:V$32,80(I)
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X
a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15973(SB),$40-32
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
A	80(D),P;A	96(D),Z;A	P,Q;s	Z,P;B	32(D),Z;K	P,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(Q),P;A	P,80(D);M	J,J;T	a1;B	D,P;Y	a4;a1:F	8(J),P;A(P)(Z*1),P;M	P,P;T	a2;B	D,P;Y	a4;a2:V$24,P;A(P)(Z*1),P;M	P,P;T	a3;B	D,P;Y	a4;a3:F	16(J),Q;B	64(D),S;C	P,P;A(Q)(Z*1),J;k	S,P;AG	a7;B	56(D),Z;v$4,P;B(Z)(P*1),Q;B	8(Z)(P*1),H;B	Ty9(SB),P;k	Q,P;T	a6
B	D,m+0(FP)
B(H),P;L	P
B	m+0(FP),P
K	40(P),$0;T	a5;a4:V$32,80(P)
X
a5:
X
a6:B	Q,D;B	P,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15974(SB),$32-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),c;A	O,P;s	c,O;B	32(D),c;K	O,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(P),O;A	O,80(D);M	J,J;T	a1;B	D,O;Y	a4;a1:F	8(J),O;A(O)(c*1),O;M	O,O;T	a2;B	D,O;Y	a4;a2:V$28,O;A(O)(c*1),O;M	O,O;T	a3;B	D,O;Y	a4;a3:F	16(J),P;B	64(D),Z;C	O,O;A(P)(c*1),J;k	Z,O;AG	a7;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty8(SB),O;k	P,O;T	a6
B	D,m+0(FP)
B(H),O;L	O
B	m+0(FP),O
K	40(O),$0;T	a5;a4:V$32,80(O)
X
a5:
X
a6:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15976(SB),$32-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),c;A	O,P;s	c,O;B	32(D),c;K	O,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(P),O;A	O,80(D);M	J,J;T	a1;B	D,O;Y	a4;a1:F	8(J),O;A(O)(c*1),O;M	O,O;T	a2;B	D,O;Y	a4;a2:V$36,O;A(O)(c*1),O;M	O,O;T	a3;B	D,O;Y	a4;a3:F	16(J),P;B	64(D),Z;C	O,O;A(P)(c*1),J;k	Z,O;AG	a7;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty8(SB),O;k	P,O;T	a6
B	D,m+0(FP)
B(H),O;L	O
B	m+0(FP),O
K	40(O),$0;T	a5;a4:V$32,80(O)
X
a5:
X
a6:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15977(SB),$40-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),c;A	96(D),P;A	c,Z;s	P,c;B	32(D),P;K	c,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(Z),c;A	c,80(D);M	J,J;T	a1;B	D,c;Y	a4;a1:F	8(J),c;A(c)(P*1),c;M	c,c;T	a2;B	D,c;Y	a4;a2:V$40,c;A(c)(P*1),c;M	c,c;T	a3;B	D,c;Y	a4;a3:F	16(J),Z;B	64(D),Q;C	c,c;A(Z)(P*1),J;k	Q,c;AG	a7;B	56(D),P;v$4,c;B(P)(c*1),Z;B	8(P)(c*1),H;B	Ty10(SB),c;k	Z,c;T	a6
B	D,m+0(FP)
B(H),c;L	c
B	m+0(FP),c
K	40(c),$0;T	a5;a4:V$32,80(c)
X
a5:
X
a6:B	Z,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15983(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(O),I;A	I,80(D);M	J,J;T	a1;B	D,I;R	D,D;Y	a4;a1:F	8(J),I;A(I)(N*1),I;M	I,I;T	a2;B	D,I;R	D,D;Y	a4;a2:V$96,I;A(I)(N*1),I;M	I,I;T	a3;B	D,I;R	D,D;Y	a4;a3:F	16(J),O;B	64(D),c;C	I,I;A(O)(N*1),J;k	c,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty0(SB),I;k	O,I;T	a6
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a5;a4:V$32,80(I)
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X
a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn15984(SB),$32-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),c;A	O,P;s	c,O;B	32(D),c;K	O,$65536;AA	a0;L Hp12(SB);Y	a8;a0:F-32(P),O;A	O,80(D);M	J,J;T	a1;B	D,O;Y	a4;a1:F	8(J),O;A(O)(c*1),O;M	O,O;T	a2;B	D,O;Y	a4;a2:V$104,O;A(O)(c*1),O;M	O,O;T	a3;B	D,O;Y	a4;a3:F	16(J),P;B	64(D),Z;C	O,O;A(P)(c*1),J;k	Z,O;AG	a7;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty8(SB),O;k	P,O;T	a6
B	D,m+0(FP)
B(H),O;L	O
B	m+0(FP),O
K	40(O),$0;T	a5;a4:V$32,80(O)
X
a5:
X
a6:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn16055(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;T	a0;R	G,G;Y	a5;a0:B	32(D),G;A	J,H;A(H)(G*1),H;F-1(H),I;K	I,$19;AY	a1;K	I,$1;AG	a3;F-16(H),I;K	I,$2;AG	a3;K	H,$20;d	a3;Y	a4;a1:K	I,$25;AY	a2;F-22(H),I;K	I,$2;AG	a3;K	H,$26;d	a3;Y	a4;a2:K	H,$29;d	a3;K	H,$46;T	a4;a3:F	8(J),H;A(H)(G*1),G;Y	a5;a4:R	G,G;a5:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn16056(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),I;g	·_consts+856(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a3;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),G;A$32,J;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;M	D,D;d	a0;B	32(G),G;F	8(D),H;B$0,(G)(H*1);A	D,J;B$0,(G)(J*1);F	24(D),I;B$0,(G)(I*1);F	16(D),I;B$0,(G)(I*1)
A	l0+8(FP),I
A	I,(G)(H*1);A$28,(G)(J*1)
A	l1+12(FP),H
M	H,H;d	a0;F	12(D),J;A	H,(G)(J*1);a0:
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X
a2:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);AF	D,D

TEXT ·Fn1606(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;M	J,J;T	a0;R	I,I;Y	a2;a0:A	J,I;A(I)(H*1),I;M	I,I;T	a1;R	I,I;Y	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
M	I,I;d	a6;F	4(I),O;A(O)(H*1),O;K	O,$9;d	a3;K	O,$13;T	a4;a3:V$8,G;A$1,(H)(G*1);R	D,D
A D,r0+16(FP)
X
a4:V$32,I;A(I)(H*1),H;M	H,H;d	a5;A	J,N;A	H,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn1735(SB)
B	m+0(FP),H
K	40(H),$0;T	a7;R	D,D
A D,r0+16(FP)
X
a5:A$-1,D
A D,r0+16(FP)
X
a6:A$11,J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;d	a8;a7:R	D,D
A D,r0+16(FP)
X
a8:A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn16082(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	ab;a0:F-32(O),I;B	32(D),N;A	I,80(D);M	J,J;T	a1;R	I,I;Y	a2;a1:F	8(J),I;A(I)(N*1),I;a2:M	I,I;d	a5
B	D,m+0(FP)
A	I,O;A(O)(N*1),J;M	J,J;d	a3;B	·_consts+832(SB),O;g	O,N;C(N),N;B	64(D),O;k	O,N;AG	aa;B	56(D),O;v$4,N;B(N)(O*1),c;B	8(N)(O*1),H;B	Ty2(SB),N;k	c,N;T	a9;A	I,28a;B(H),G;L	G
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),N;A	28a,I;a3:g	·_consts+832(SB),N;C(N),N;B	64(D),O;k	O,N;AG	a8;B	56(D),O;v$4,N;B(N)(O*1),c;B	8(N)(O*1),H;B	Ty2(SB),J;k	c,J;T	a7;B(H),G;A	I,J;L	G
B	m+0(FP),G
K	40(G),$0;d	a6;a4:
X
a5:B	D,G;a6:V$32,80(G)
X
a7:B	c,D;B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);a9:B	c,D;B	N,J;B	Ty1(SB),G;L	Tsig(SB);aa:L	Tbnd(SB);ab:Y	ab

TEXT ·Fn16086(SB),$168-20
E;PXOR X15,X15
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,156a;F-16(H),Q;B	32(D),S;A	Q,80(D);M	J,J;d	a0;F	32(J),W;A(S)(W*1),W;Y	a1;a0:R	W,W;a1:
B	D,m+0(FP)
A	Q,H;A	N,(S)(H*1);z	X15,80a;B$37087695435988992,H;B	H,96a;A	Q,104a;R	J,J;A	J,N;A	W,I;A	J,O;A$25,c;A	G,P;A$3,Z;A	J,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;A 80a,Q;A Q,40a;A 84a,Q;A Q,44a;A 88a,Q;A Q,48a;A 92a,Q;A Q,52a;A 96a,Q;A Q,56a;A 100a,Q;A Q,60a;A 104a,Q;A Q,64a;L ·gcasmFwdFn15158(SB);C 72a,D
B	m+0(FP),H
K	40(H),$0;d	a2
X
a2:A	156a,D;A	D,80(H)
X

TEXT ·Fn16102(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;T	a0;A$-1,G;Y	a6;a0:B	32(D),H;F	4(J),I;A(I)(H*1),I;M	I,I;T	a1;R	I,I;Y	a2;a1:A	I,I;A(H)(I*1),I;A(I)(H*1),I;a2:M	I,I;T	a3;A$-1,G;Y	a6;a3:V$8,I;A(I)(H*1),I;M	I,I;T	a4;A$-1,G;Y	a6;a4:V$4,I;A(H)(I*1),O;K	O,$2;d	a5;A$-1,G;Y	a6;a5:
B	D,m+0(FP)
A$1,(H)(I*1);A	J,I;A(H)(I*1),H;F	28(J),N;A	H,J;A$1,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn15539(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a7;A	D,G;Ar$31,D;AO	D,G;a6:A	G,D
A D,r0+16(FP)
X
a7:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn16174(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;g	·_consts+856(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a3;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),G;A$48,J;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;M	D,D;d	a0;B	32(G),G;F	8(D),H;B$0,(G)(H*1);A	D,J;B$0,(G)(J*1);F	40(D),I;B$0,(G)(I*1);F	32(D),I;B$0,(G)(I*1);F	24(D),I;B$0,(G)(I*1);F	16(D),I;B$0,(G)(I*1)
A	l0+8(FP),I
M	I,I;Aa	SIB;U	SIB,I;A	I,(G)(H*1);A$2,(G)(J*1);a0:
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X
a2:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);AF	D,D

TEXT ·Fn16447(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;T	a0;R	D,D;Y	a3;a0:B	32(D),G;A	J,H;A(H)(G*1),H;M	H,H;d	a1;R	D,D;Y	a3;a1:
B	D,m+0(FP)
F	56(J),H;A(H)(G*1),I;M	I,I;T	a2
A	J,l0+8(FP)
A	H,44a;F	72(J),H;A$0,(G)(H*1);F	60(J),H;A$1,(G)(H*1);B D,(f);A J,8a;L ·gcasmFwdFn16895(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
F	12(J),H;A(H)(G*1),H;V$40,H;A(H)(G*1),H;A	44a,I;A	H,(G)(I*1);V$2708,J;B D,(f);A J,8a;L ·gcasmFwdFn16667(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
a2:B D,(f);A J,8a;L ·gcasmFwdFn16448(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a4;a3:
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn16451(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;T	a0;R	D,D;Y	a3;a0:B	32(D),G;A	J,H;A(H)(G*1),H;M	H,H;d	a1;R	D,D;Y	a3;a1:
B	D,m+0(FP)
F	56(J),H;A(H)(G*1),I;M	I,I;T	a2
A	J,l0+8(FP)
A	H,44a;F	72(J),H;A$0,(G)(H*1);F	60(J),H;A$0,(G)(H*1);B D,(f);A J,8a;L ·gcasmFwdFn16895(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
F	12(J),H;A(H)(G*1),H;V$44,H;A(H)(G*1),H;A	44a,I;A	H,(G)(I*1);V$2708,J;B D,(f);A J,8a;L ·gcasmFwdFn16667(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
a2:B D,(f);A J,8a;L ·gcasmFwdFn16448(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a4;a3:
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn16763(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	60(J),I;A(H)(I*1),I;M	I,I;T	a3
B	D,m+0(FP)
A	J,l0+8(FP)
F	2120(J),I;A	I,52a;A(I)(H*1),J;A$9123030,G;A$1411,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;A	52a,I;B$0,(H)(I*1)
A	l0+8(FP),I
V$2128,I;A	I,52a;A(I)(H*1),J;M	J,J;d	a0;F	24(J),N;A$10734,(H)(N*1);a0:A$10557,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn19451(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:B	32(H),G;A	52a,H;A$0,(G)(H*1);A$1,D
A D,r0+16(FP)
X
a3:F	2096(J),G;A$-1,(H)(G*1);A$1,D
A D,r0+16(FP)
X

TEXT ·Fn16788(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;F	60(J),H;A(H)(G*1),H;M	H,H;d	a5;F	2424(J),H;A(H)(G*1),H;K	H,$1;d	a0;A$1,D;Y	a4;a0:F	2432(J),H;A(H)(G*1),G;K	G,$1;T	a1;A$1,D;Y	a4;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$9123030,J;A$1246,G;A$8835046,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
A$47,G;A$424,N;R	I,I;A	I,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:R	D,D;a4:
A D,r0+24(FP)
X
a5:A$1,D
A D,r0+24(FP)
X

TEXT ·Fn16826(SB),$48-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;F	2010(J),I;U(H)(I*1),I;AQ$3,I;AT	a3;F	608(J),I;A(I)(H*1),I;F	28(I),N;A(H)(N*1),N;K	N,$64;d	a3;V$24,I;A(I)(H*1),D;U	Popcnt(SB),I;M	I,I;d	a0;R	I,I;POPCNTL	D,I;Y	a1;a0:
A	J,l0+8(FP)
B	H,32a;A	D,28a;A D,(f);L ·gcasmBitsOnesCount32(SB);B 8a,D;B	32a,H
A	l0+8(FP),J
B	D,I;A	28a,D;a1:K	I,$1;T	a2;BTSQ$32,D;BSFQ	D,I;K	I,$23;AU	a2;C	I,G;A$1,D;AI	G,D;M$12846084,D;T	a3;a2:F	2228(J),G;A$1,(H)(G*1);a3:A$1,D
A D,r0+32(FP)
X

TEXT ·Fn16863(SB),$72-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;V$8,G;A(H)(G*1),G;M	G,G;T	a1;F	2008(J),G;U(H)(G*1),G;AQ$0,G;AT	a0;F	224(J),G;AO$512,(H)(G*1);a0:A$1,D
A D,r0+32(FP)
X
a1:
B	D,m+0(FP)
A	J,l0+8(FP)
B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$9123752,J;A$1252,G;A$8567173,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
A$50,G;A$110,N;R	I,I;A	I,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+32(FP)
X
a3:R	D,D
A D,r0+32(FP)
X

TEXT ·Fn16864(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;V$8,G;A(G)(H*1),G;M	G,G;d	a0;A$1268,G;A$50,H;Y	a1;a0:F	1856(J),G;A(G)(H*1),G;M	G,G;d	a4;A$1273,G;A$47,H;a1:
B	D,m+0(FP)
A	H,64a;A	G,68a;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$9123752,J;A	68a,G;A$9142927,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
A	64a,G;A$110,N;R	I,I;A	I,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+32(FP)
X
a3:R	D,D
A D,r0+32(FP)
X
a4:A$1,D
A D,r0+32(FP)
X

TEXT ·Fn16896(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	128(J),N;A	G,(I)(N*1);F	2720(J),N;A(N)(I*1),N;M	N,N;T	a1;B	D,I;Y	a3;a1:V$64,N;A(N)(I*1),N;M	N,N;T	a2;B	D,I;Y	a3;a2:F	2728(J),O;B	64(D),c;C	N,N;A(O)(I*1),J;k	c,N;AG	a6;B	56(D),I;v$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty6(SB),I;k	O,I;T	a5
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a4;a3:V$32,80(I)
X
a4:
X
a5:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn1696(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
B	32(D),H;F	16(J),I;A(I)(H*1),I;M	I,I;d	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,l2+24(FP)
A	I,J;B D,(f);A J,8a;B G,16a;L ·gcasmFwdFn1419(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a6;B	32(H),O;M	D,D;T	a0
A	l2+24(FP),N
B	O,H;Y	a4;a0:
A	l0+8(FP),c
A	c,c;B	c,56a;A(c)(O*1),P;M	P,P;T	a1;R	P,P;Y	a3;a1:A	P,P;A(P)(O*1),P;M	P,P;T	a2;R	P,P;Y	a3;a2:A	P,P;A(P)(O*1),P;a3:A	D,c;A(c)(O*1),G;F	4(D),c;A(c)(O*1),N;F	8(D),c;A(c)(O*1),I;B	H,D;A	P,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn1418(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a6;B	32(H),I;M	D,D;T	a5
A	l2+24(FP),N
B	I,H;a4:F	8(N),D;A$1,(H)(D*1)
X
a5:B	56a,O;A(O)(I*1),N;A	D,J
A	l2+24(FP),G
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn1735(SB)
B	m+0(FP),H
K	40(H),$0;d	a7;a6:
X
a7:
X

TEXT ·Fn1700(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	16(G),H;A(H)(D*1),J;M	J,J;d	a0;F	24(J),G;Y	a1;a0:F	20(G),J;A(J)(D*1),G;V$12,G;a1:A	G,G;A(G)(D*1),G;A	G,(D)(H*1);M	G,G;T	a3;a2:
X
a3:F	4(G),J;A(D)(J*1),J;K	J,$1;d	a2;V$24,G;A(G)(D*1),G;A	G,(D)(H*1);M	G,G;T	a3;Y	a2

TEXT ·Fn17001(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;F-16(H),I;A	I,80(D);M	J,J;T	a0;R	G,G;Y	a3;a0:
B	D,m+0(FP)
A	H,60a;V$-8,H;A	J,G;A$2,N;A	H,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn16998(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a4;M	D,D;T	a1;B	H,D;A	60a,H;A$-1,G;Y	a3;a1:B	32(H),G;A	60a,J;F-8(J),I;B(G)(I*1),G;Ah-2147483648(G),I;B$-4294967296,N;k	N,I;AG	a2;A$-1,G;a2:B	H,D;A	J,H;a3:A	H,80(D);A	G,D
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn17048(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	G,G;T	a0;R	D,D;Y	a2;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	32(D),H;F	4(G),I;A(I)(H*1),I;F	4(J),O;A	I,(H)(O*1);F	8(G),I;A(I)(H*1),I;A	G,O;A(O)(H*1),N;A	I,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17049(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a1;R	D,D;Y	a2;a1:B	32(H),G
A	l0+8(FP),H
V$12,H;A(H)(G*1),J;q$128,J;A	J,(G)(H*1)
A	l1+12(FP),I
V$12,I;A(I)(G*1),I;q$-129,I;AO	J,I;A	I,(G)(H*1);A$1,D;a2:
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn1713(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;M	J,J;T	a0;R	I,I;Y	a2;a0:A	J,I;A(I)(H*1),I;M	I,I;T	a1;R	I,I;Y	a2;a1:A	I,I;A(I)(H*1),I;a2:M	I,I;d	a4;F	12(I),J;A(J)(H*1),J;M	J,J;d	a3;R	D,D;Y	a8;a3:R	D,D;Y	a6;a4:
B	D,m+0(FP)
A$11,J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;d	a5;R	D,D
A D,r0+16(FP)
X
a5:A$-1,D
A D,r0+16(FP)
X
a6:F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1);R	D,D
A D,r0+16(FP)
X
a7:B	I,D;a8:F	4(J),I;A(H)(I*1),I;V$24,J;A(J)(H*1),J;K	I,$1;Af	SIB;U	SIB,I;g	D,I;M	J,J;T	a7;B	I,D;Y	a6

TEXT ·Fn17148(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a3
B	D,m+0(FP)
B	32(D),G;A	J,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn19065(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn19057(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn18477(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0;M	D,D;T	a2;B	G,D;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;A$9124074,J;A$168,G;A$9008892,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;A$13,J;A$229,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:R	D,D;a2:
A D,r0+16(FP)
X
a3:A$24236220,D
A D,r0+16(FP)
X

TEXT ·Fn17221(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a3
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	44(J),O;A	O,60a;A(O)(H*1),H;A	H,56a;A$7,G;R	N,N;A	J,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17205(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G
A	l0+8(FP),H
V$48,H;A(H)(G*1),H;A	60a,J;A(J)(G*1),I;M	H,H;d	a0;F	44(H),N;A	I,(G)(N*1);a0:M	I,I;d	a1;V$48,I;A	H,(G)(I*1);a1:B$0,(G)(J*1);A	56a,D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn17437(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	G,G;A(G)(H*1),G;A	G,36a;K	J,$1;d	a1;K	J,$3;T	a0;V$20,G;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18622(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;A	36a,H;V$24,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18030(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;a0:A$1,D
A D,r0+24(FP)
X
a1:B D,(f);L ·gcasmFwdFn18029(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H;A	36a,I;F	24(I),N;A	D,(H)(N*1);M	D,D;d	a4;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn18088(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:B	32(G),G;A	36a,H;V$20,H;A$0,(G)(H*1);A$1,D
A D,r0+24(FP)
X
a4:R	D,D
A D,r0+24(FP)
X

TEXT ·Fn17469(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;A	J,I;A(I)(H*1),J;A$9131723,G;A$1000,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H
A	l0+8(FP),I
V$4,I;A(I)(H*1),J;A$9131723,G;A$1001,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H
A	l0+8(FP),J
F	8(J),I;A(I)(H*1),I;M	I,I;d	a0;F	24(I),N;A$11076,(H)(N*1);A	I,J;A$11077,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn19451(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a0:A$9131723,G;A$1004,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;a1:
X
a2:
X

TEXT ·Fn1750(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;F-16(I),N;A	N,80(D);F	8(G),N;U(H)(N*1),N;K	N,$10;T	a0;A	G,N;A(H)(N*1),G;V$8,G;a0:
B	D,m+0(FP)
A	I,44a;F-8(I),H;A	G,J;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn1766(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;d	a1;A	44a,I;R	D,D;Y	a5;a1:B	32(H),G;A	44a,I;F-8(I),N;B(G)(N*1),G;w	G,G;AA	a2;R	D,D;Y	a5;a2:B	G,48a
A	l0+8(FP),J
V$-16,J;B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn1671(SB);B 16a,D
B	m+0(FP),G
K	40(G),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:B	48a,H;k	D,H;BB	DL;U	DL,H;A	44a,I;A	H,D;B	G,H;a5:A	I,80(H)
A D,r0+24(FP)
X

TEXT ·Fn1755(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F-24(J),H;A	H,H;A(H)(G*1),H;M	H,H;d	a0
A	J,l0+8(FP)
F	16(H),I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);F	16(H),I;K	N,$1;d	a1;V$20,H;A(H)(G*1),G;M$-1008,G;T	a0;A	I,J;B D,(f);A J,8a;L ·gcasmFwdFn13207(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a0:B D,(f);A J,8a;L ·gcasmFwdFn1741(SB)
B	m+0(FP),G
K	40(G),$0;T	a2
X
a1:A	I,J;B D,(f);A J,8a;L ·gcasmFwdFn13596(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn1741(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn17622(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	12(J),I;A(I)(H*1),J;A$9122450,G;A$39,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l0+8(FP),I
V$32,I;A(I)(H*1),J;A$9122450,G;A$40,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l0+8(FP),I
V$44,I;A(I)(H*1),J;A$9122450,G;A$41,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l0+8(FP),I
V$4,I;A(I)(H*1),J;A$9122450,G;A$42,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
A$9122450,G;A$43,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;a0:
X
a1:
X

TEXT ·Fn17670(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(J),I;A(I)(H*1),J;F	8(G),I;A(I)(H*1),G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17312(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a0;R	D,D;Y	a5;a0:B	32(H),I
A	l0+8(FP),N
V$12,N;A(N)(I*1),J
A	l1+12(FP),N
V$12,N;A(N)(I*1),G;B	H,D;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17312(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a1;R	D,D;Y	a5;a1:B	32(H),I
A	l0+8(FP),N
V$16,N;A(N)(I*1),J
A	l1+12(FP),N
V$16,N;A(N)(I*1),G;B	H,D;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17312(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:M	D,D;T	a4;R	D,D;Y	a5;a4:B	32(H),G
A	l1+12(FP),H
F	20(H),J;A(J)(G*1),J
A	l0+8(FP),I
F	20(I),N;A	J,(G)(N*1);V$4,H;A(H)(G*1),H;F	4(I),J;A	H,(G)(J*1);A$1,D;a5:
A D,r0+16(FP)
X

TEXT ·Fn17716(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;A$9046385,H;Y	a2;a0:A$4,D
A D,r0+16(FP)
X
a1:A	76a,J;AH	J;A	64a,I;AH	I;B	G,D;B	H,G;A	I,H;a2:A	J,76a;A	H,64a;A	J,H;B	H,80a;g	H,G;AK(G),J;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D;A	D,60a;A	64a,G;A	G,G
B	m+0(FP),D
g	32(D),G;AK(G),J;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	60a,I;K	D,I;T	a3;B	80a,N;U(N)(H*1),N;M	N,N;T	a1;A	I,D;Y	a4;a3:A	D,J;A	I,D;A	J,I;a4:K	D,I;d	a5
A	l0+8(FP),D
A$9046869,J;Y	a7;a5:B	·_consts+872(SB),G;A(G)(H*1),D
A D,r0+16(FP)
X
a6:A	72a,D;AH	D;A	56a,J;AH	J;a7:A	D,72a;A	J,56a;A	D,I;B	I,80a;g	I,H;AK(H),J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D;A	D,52a;A	56a,G;A	G,G
B	m+0(FP),D
g	32(D),G;AK(G),J;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	52a,I;K	D,I;T	a8;B	80a,N;U(N)(H*1),N;M	N,N;T	a6;A	I,D;Y	a9;a8:A	D,J;A	I,D;A	J,I;a9:K	D,I;d	aa
A	l0+8(FP),D
A$9017062,J;Y	ac;aa:B	·_consts+880(SB),G;A(G)(H*1),D
A D,r0+16(FP)
X
ab:A	68a,D;AH	D;A	48a,J;AH	J;ac:A	D,68a;A	J,48a;A	D,I;B	I,80a;g	I,H;AK(H),J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D;A	D,44a;A	48a,G;A	G,G
B	m+0(FP),D
g	32(D),G;AK(G),J;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	44a,I;K	D,I;T	ad;B	80a,N;U(N)(H*1),N;M	N,N;T	ab;A	I,D;Y	ae;ad:A	D,G;A	I,D;A	G,I;ae:K	D,I;d	af;A$-1,D
A D,r0+16(FP)
X
af:B	·_consts+864(SB),G;A(G)(H*1),D
A D,r0+16(FP)
X

TEXT ·Fn17732(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
F	44(J),G;g	32(D),G;A(G),J;B D,(f);A J,8a;L ·gcasmFwdFn17281(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0;M	D,D;d	a3;A	D,76a;B	32(G),H
A	l0+8(FP),P
F	8(P),Z;A(Z)(H*1),J;F	12(P),Z;A(Z)(H*1),Z;V$16,P;A(P)(H*1),N;R	I,I;A	I,O;A	D,c;B	G,D;A	Z,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn17781(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a0;A	D,72a;B	H,D;A	76a,J;B D,(f);A J,8a;L ·gcasmFwdFn17285(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:A	72a,H;K	H,$1;T	a2;B	32(G),G
A	l0+8(FP),H
V$52,H;AH(G)(H*1);A$1,H;a2:A	H,D
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn17881(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	20(J),I;A(I)(H*1),O;F-1(O),c;A	c,(H)(I*1);K	O,$1;AY	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	8(J),I;A(I)(H*1),J;A$9128999,G;A$70,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$16,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn19245(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18963(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
A$9128999,G;A$74,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn17896(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	20(J),I;A(I)(H*1),O;F-1(O),c;A	c,(H)(I*1);K	O,$1;AY	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	8(J),I;A(I)(H*1),J;A$9128999,G;A$70,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$16,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn19245(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18963(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
A$9128999,G;A$74,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn17981(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	16(J),I;A(H)(I*1),I;M	I,I;T	a1;F	40(J),I;A(I)(H*1),O;F-1(O),c;A	c,(H)(I*1);K	O,$1;AY	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	28(J),I;A(I)(H*1),J;A$9121063,G;A$1011,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$36,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18963(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
A$9121063,G;A$1014,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn18025(SB),$24-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A$0,(H)(I*1);A	J,N;A(H)(N*1),O;M	O,O;d	a2;M	J,J;d	a0;F	88(J),c;U(c)(H*1),c;AQ$1,c;AN	a0;A$24173376,D;Y	a1;a0:A$24173504,D;a1:F	4(J),c;M	O,O;Ag	aa;A	O,P;Y	a5;a2:A$1,D;a3:
A D,r0+24(FP)
X
a4:AP	O;AH	c;a5:A	c,Z;g	H,Z;AK(Z),Z;M	Z,Z;Al	a6;V	D,Z;A	Z,Z;U(Z)(H*1),Z;K	Z,$224;T	a6;K	O,$1;AY	a4;R	D,D;Y	ae;a6:K	O,$4;AT	aa;R	Z,Z;Y	a8;a7:AP	Z;a8:F(P)(J*1),Q;F(Q)(Z*1),Q;F	3(Q),Q;A	Q,Q;g	H,Q;AK(Q),Q;M	Q,Q;Al	a9;V	D,Q;A	Q,Q;U(Q)(H*1),Q;q$236,Q;K	Q,$224;T	a9;F(O)(Z*1),Q;K	Q,$4;AY	a7;A$-1,D;Y	ae;a9:V	Z,O;aa:M$3,O;T	ad;M	O,O;d	ac;K	O,$5;Al	ab;B	I,8a;R	J,J;R	P,P;Y	au;ab:A$3,J;Y	ag;ac:R	D,D;Y	ae;ad:A$-1,D;ae:M	D,D;AA	af;A$-1,D;Y	a3;af:A$0,(H)(N*1);A	D,(H)(I*1);A$1,D;Y	a3;ag:A	c,O;g	H,O;AK(O),O;M	O,O;Al	ah;V	D,O;A	O,O;U(O)(H*1),O;Y	ai;ah:A$255,O;ai:F	1(c),P;g	H,P;AK(P),P;M	P,P;Al	aj;V	D,P;A	P,P;U(P)(H*1),P;Y	ak;aj:A$255,P;ak:F	2(c),Z;g	H,Z;AK(Z),Z;M	Z,Z;Al	al;V	D,Z;A	Z,Z;U(Z)(H*1),Z;Y	am;al:A$255,Z;am:V$3,c;g	H,c;AK(c),c;M	c,c;Al	an;V	D,c;A	c,c;U(c)(H*1),c;Y	ao;an:A$255,c;ao:A	O,Q;AO	P,O;AO	Z,O;AO	c,O;AK	R8B,O;M	O,O;AA	ap;A$-1,D;Y	ae;ap:U	R10B,O;AI$12,O;U	R12B,P;AI$18,P;AO	P,O;A	Z,P;AI$6,Z;q$16320,Z;U	R9B,Q;U	R10B,P;A	Z,S;AO	O,Z;AM$16,O;K	Q,$61;Af	R12B;U	R12B,Q;K	P,$61;Af	R10B;U	R10B,P;V	Q,P;K	P,$1;T	aq;A	G,c;u	R8B,(H)(c*1);AM$8,Z;AH	G;u	R11B,(H)(G*1);Y	as;aq:K	P,$2;T	ar;A	G,G;u	R8B,(H)(G*1);Y	as;ar:A	G,Q;u	R8B,(H)(Q*1);AO	c,S;F	2(G),O;u	R13B,(H)(O*1);AM$8,Z;AH	G;u	R11B,(H)(G*1);as:s	P,J;A	J,D;Y	ae;at:V$3,P;A	I,J;B	8a,I;au:F(c)(J*1),Z;A	Z,Z;g	H,Z;AK(Z),Z;M	Z,Z;Al	av;V	D,Z;A	Z,Z;U(Z)(H*1),Z;Y	aw;av:A$255,Z;aw:F(c)(J*1),Q;F	1(Q),Q;A	Q,Q;g	H,Q;AK(Q),Q;M	Q,Q;Al	ax;V	D,Q;A	Q,Q;U(Q)(H*1),Q;Y	ay;ax:A$255,Q;ay:F(c)(J*1),S;F	2(S),S;A	S,S;g	H,S;AK(S),S;M	S,S;Al	az;V	D,S;A	S,S;U(S)(H*1),S;Y	b0;az:A$255,S;b0:F(c)(J*1),W;F	3(W),W;A	W,W;g	H,W;AK(W),W;M	W,W;Al	b1;V	D,W;A	W,W;U(W)(H*1),W;Y	b2;b1:A$255,W;b2:A	Z,4a;AO	Q,Z;AO	S,Z;AO	W,Z;AK	R11B,Z;M	Z,Z;Al	b3;F(G)(P*1),Z;AI$6,S;AO	S,W;F(P)(G*1),I;F	2(I),I;A	I,I;u	R15B,(H)(I*1);AI$12,Q;q$16128,S;AO	Q,S;AM$8,S;F(P)(G*1),I;F	1(I),I;A	I,I;u	R13B,(H)(I*1);q$983040,Q;A	4a,I;AI$18,I;AO	I,Q;AM$16,Q;A	Z,I;u	R12B,(H)(I*1);F	4(J),I;F-4(O),Z;K	Z,I;AY	at;F(P)(G*1),G;F	3(G),G;F(c)(J*1),c;F	4(c),c;F	6(P),J;B	8a,I;Y	ag;b3:A$-1,D;Y	ae

TEXT ·Fn18028(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	20(J),I;A(H)(I*1),I;M	I,I;T	a1;F	40(J),I;A(I)(H*1),O;F-1(O),c;A	c,(H)(I*1);K	O,$1;AY	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	28(J),I;A(I)(H*1),J;A$9133085,G;A$1569,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$36,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18963(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
A$9133085,G;A$1572,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn18046(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A(N)(I*1),N;M	N,N;T	a1;B	D,I;R	D,D;Y	a3;a1:V$96,N;A(N)(I*1),N;M	N,N;T	a2;B	D,I;R	D,D;Y	a3;a2:F	144(J),O;B	64(D),c;C	N,N;A(O)(I*1),J;k	c,N;AG	a6;B	56(D),I;v$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),I;k	O,I;T	a5
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a4;a3:V$32,80(I)
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X
a5:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn18051(SB),$112-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
B	32(D),H;A	80(D),Q;A	Q,96a;F-48(Q),S;A	S,80(D);F-20(Q),S;A	S,100a;A$0,(H)(S*1);F-40(Q),S;A	J,(H)(S*1);F-40(Q),J;A	P,Z;A	c,P;A	O,c;A	I,O;A	N,I;A	G,N;R	G,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn18052(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;T	a0;B	32(H),G;A	100a,I;A(G)(I*1),J;M	J,J;d	a2;A	D,92a;B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn19216(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:R	D,D
A D,r0+40(FP)
X
a1:A	92a,D;B	G,H;a2:A	96a,G;A	G,80(H)
A D,r0+40(FP)
X

TEXT ·Fn18106(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	20(J),I;A(I)(H*1),O;F-1(O),c;A	c,(H)(I*1);K	O,$1;AY	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	8(J),I;A(I)(H*1),J;A$9128963,G;A$71,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$16,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn19245(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18963(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
A$9128963,G;A$75,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn18115(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	20(J),I;A(I)(H*1),O;F-1(O),c;A	c,(H)(I*1);K	O,$1;AY	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	8(J),I;A(I)(H*1),J;A$9128963,G;A$71,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$16,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn19245(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18963(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
A$9128963,G;A$75,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn18123(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a8;a0:B	32(D),I;F-32(c),O;A	O,80(D);F	8(G),O;A(O)(I*1),O;M	O,O;T	a1;A$0,c;Y	a2;a1:A	O,c;A(c)(I*1),c;a2:T	a3;R	O,O;Y	a4;a3:V$4,O;A(O)(I*1),O;a4:F	4(G),P;V$56,c;g	I,c;C(c),c;B	64(D),Z;A(P)(I*1),I;k	Z,c;AG	a7;B	56(D),P;v$4,c;B(P)(c*1),Z;B	8(P)(c*1),H;B	Ty7(SB),c;k	Z,c;T	a6
B	D,m+0(FP)
A	G,l1+12(FP)
B(H),c;A	I,G;A	J,N;A	O,J;L	c
B	m+0(FP),I
K	40(I),$0;d	a5;R	D,D
A D,r0+16(FP)
X
a5:B	32(I),G
A	l1+12(FP),H
V$16,H;A	D,(G)(H*1);V$32,80(I);M	D,D;Aa	CL;U	CL,D
A D,r0+16(FP)
X
a6:B	Z,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn18197(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A	I,60a;A(H)(I*1),H;K	H,$24179644;T	a0;R	J,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18176(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),I;Y	a1;a0:R	J,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18174(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),I;a1:M	D,D;d	a4;F	108(D),O;AH(I)(O*1);A	60a,O;A(I)(O*1),O;A(I)(O*1),G
A	l0+8(FP),J
A	D,N;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18579(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:A$1,D
A D,r0+24(FP)
X
a4:R	D,D
A D,r0+24(FP)
X

TEXT ·Fn18254(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	12(J),I;A	I,44a;A(I)(H*1),N;M	N,N;T	a0
A	G,l1+12(FP)
R	J,J;B D,(f);A J,8a;L ·gcasmFwdFn18225(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	44a,I;A	D,(H)(I*1);M	D,D;d	a4
A	l1+12(FP),G
A	D,N
B	m+0(FP),D
a0:F	12(G),I;A(H)(I*1),G;F	8(N),J;V$8,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18677(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:M	D,D;T	a3;R	D,D
A D,r0+16(FP)
X
a3:B	32(H),G;A	44a,H;A(H)(G*1),H;V$104,H;AH(G)(H*1);A$1,D
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn18260(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);R	J,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18232(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;T	a0;B	H,D;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9128802,J;A$361,G;A$8983318,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$10,J;A$524298,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+24(FP)
X
a0:B	32(H),I;F	104(D),O;AH(I)(O*1)
A	l0+8(FP),J
A$116,G;A	D,N;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18579(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:A$1,D
A D,r0+24(FP)
X

TEXT ·Fn18281(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;V$12,G;A(G)(H*1),G;V$8,G;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn17761(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a4;M	D,D;d	a6;A	D,48a;B	32(G),H
A	l0+8(FP),I
V$12,I;A(I)(H*1),H;M	H,H;T	a0;A	I,52a;B	G,D;B D,(f);L ·gcasmFwdFn17725(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),H;A	52a,I;A	D,(H)(I*1);M	D,D;d	a2;A	D,H;A	48a,D;a0:A	H,J;A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17742(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;M	D,D;d	a1;B	H,G;A$1,D;Y	a3;a1:B	H,G;a2:R	D,D;a3:A	D,44a;B	G,D;A	48a,J;B D,(f);A J,8a;L ·gcasmFwdFn17755(SB)
B	m+0(FP),G
K	40(G),$0;d	a5;a4:R	D,D
A D,r0+16(FP)
X
a5:A	44a,D
A D,r0+16(FP)
X
a6:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn18363(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	48(J),Z;A(Z)(H*1),Z;M	Z,Z;d	a1;V$20,Z;A(Z)(H*1),Z;M	Z,Z;T	a0;R	Z,Z;Y	a2;a0:V$40,Z;A(Z)(H*1),Z;Y	a2;a1:R	Z,Z;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
F	8(J),Q;A	Q,92a;A(Q)(H*1),Q;A(Q)(H*1),I;R	J,J;A$1,O;A	Z,c;A	J,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn18349(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;T	a4;M	D,D;T	a3;R	D,D;Y	a6;a3:B	32(H),I;A	92a,O;A(O)(I*1),O;A(O)(I*1),G
A	l0+8(FP),J
A	D,N;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18579(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a5;a4:R	D,D
A D,r0+24(FP)
X
a5:A$1,D;a6:
A D,r0+24(FP)
X

TEXT ·Fn18364(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	48(J),Z;A(Z)(H*1),Z;M	Z,Z;d	a1;V$20,Z;A(Z)(H*1),Z;M	Z,Z;T	a0;R	Z,Z;Y	a2;a0:V$40,Z;A(Z)(H*1),Z;Y	a2;a1:R	Z,Z;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
F	8(J),Q;A	Q,92a;A(Q)(H*1),Q;A(Q)(H*1),I;R	J,J;A	J,O;A	Z,c;A	J,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn18349(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;T	a4;M	D,D;T	a3;R	D,D;Y	a6;a3:B	32(H),I;A	92a,O;A(O)(I*1),O;A(O)(I*1),G
A	l0+8(FP),J
A	D,N;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18579(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a5;a4:R	D,D
A D,r0+24(FP)
X
a5:A$1,D;a6:
A D,r0+24(FP)
X

TEXT ·Fn184(SB),$96-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,76a;F-16(N),I;A	I,80(D);F	28(J),O;A(H)(O*1),O;M	O,O;T	a1;F-32(N),O;A	O,80(D);K	N,$16;d	a0
A	G,l1+12(FP)
A	I,80a;F-24(N),I;A	I,84a;B$0,(H)(I*1);V$-24,N;R	J,J;A$1000,G;B D,(f);A J,8a;B G,16a;A N,24a;L ·gcasmFwdFn37745(SB);C 32a,D
B	m+0(FP),H
B	32(H),I;A	84a,O;B(O)(I*1),O;A	80a,c;A	c,P;A	76a,Z;F-8(Z),Q;B	O,S;l$1,O;B$-8543223759426509416,D;B	H,G;MULQ	O;l$28,H;Az$1000000000,H,O;AD	O,S;A	S,O;A$2199023256,S;AE	S,O;l$41,O;B	H,(I)(P*1);B	O,(I)(Q*1);B	G,D
A	l1+12(FP),G
A	Z,N;B	I,H;A	c,I;a0:A	I,80(D);A	I,J;B(H)(J*1),J;F	8(G),I;A$4,(H)(I*1);A	G,G;B	J,(H)(G*1);Y	a2;a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;B	G,D;A	76a,N;a2:A	N,80(D)
X
a3:
X

TEXT ·Fn18402(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:F-32(O),I;A	I,80(D);M	J,J;d	a2;F	4(J),I;A	J,O;A(O)(N*1),c;V$28,c;g	N,c;C(c),c;B	64(D),P;A(I)(N*1),N;k	P,c;AG	a5;B	56(D),P;v$4,c;B(P)(c*1),Z;B	8(P)(c*1),H;B	Ty2(SB),c;k	Z,c;T	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,52a;B	O,56a;B(H),G;A	N,J;y$-24;L	G;y$24
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;A	52a,H;A$0,(G)(H*1);B	56a,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18407(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
A$9134067,G;A$53,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a1:
X
a2:B	D,H;a3:V$32,80(H)
X
a4:B	Z,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn18459(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:F-32(O),I;A	I,80(D);M	J,J;d	a2;F	4(J),I;A	J,O;A(O)(N*1),c;V$28,c;g	N,c;C(c),c;B	64(D),P;A(I)(N*1),N;k	P,c;AG	a5;B	56(D),P;v$4,c;B(P)(c*1),Z;B	8(P)(c*1),H;B	Ty2(SB),c;k	Z,c;T	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,52a;B	O,56a;B(H),G;A	N,J;y$-24;L	G;y$24
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;A	52a,H;A$0,(G)(H*1);B	56a,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18470(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
A$9134155,G;A$47,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a1:
X
a2:B	D,H;a3:V$32,80(H)
X
a4:B	Z,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn18643(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),H;A	J,I;A(I)(H*1),N;F-1(N),O;A	O,(H)(I*1);K	N,$1;AY	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	12(J),I;A	I,52a;A(I)(H*1),I;F	8(J),N;A(N)(H*1),G;A	I,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18655(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G;A	52a,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18657(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$4,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn19031(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
A$9133619,G;A$225,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn18666(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A$0,(H)(I*1);M	J,J;d	a4;M	G,G;d	a3;F	12(G),N;A(H)(N*1),N;B	·_consts+888(SB),O;A(O)(H*1),O;M	N,N;A$1,D;A$-1,c;r	c,D;K	O,N;d	a0;A$1,Z;A	D,c;Y	a9;a0:F	4(G),O;A(H)(O*1),O;B	·_consts+896(SB),P;A(P)(H*1),P;K	P,O;AA	a1;A$1,Z;A	D,c;Y	a9;a1:M	N,N;A$1,Z;r	Z,c;K	P,O;AY	a9;M	O,O;AY	a2;R	c,c;Y	a9;a2:A	G,P;A(H)(P*1),P;B	·_consts+904(SB),Q;A(Q)(H*1),Q;F(P)(O*4),P;F-4(P),P;F(Q)(O*4),Q;F-4(Q),Q;AH	O;Y	a7;a3:A$64,D;Y	a5;a4:A$64,D;a5:A	D,(H)(I*1);R	D,D
A D,r0+24(FP)
X
a6:V$-4,P;V$-4,Q;a7:A	P,S;A(S)(H*1),S;A	Q,W;A(W)(H*1),W;K	W,S;AT	a8;AU	a9;AP	O;K	O,$2;AA	a6;R	c,c;Y	a9;a8:A	D,c;a9:M	c,c;Al	ac;M	G,G;d	ab;F	12(J),O;A(O)(H*1),O;K	O,N;T	ad;F	4(G),O;A(H)(O*1),O;F	4(J),c;A(c)(H*1),c;K	c,O;Al	ad;M	N,N;A$-1,N;r	Z,N;K	c,O;AY	af;M	O,O;Ag	aa;A	G,G;A(H)(G*1),G;A	J,J;A(J)(H*1),J;F(G)(O*4),G;F-4(G),G;F(J)(O*4),J;F-4(J),J;AH	O;Y	ah;aa:R	D,D;Y	ad;ab:A$-1,D;Y	ad;ac:A$16,D;Y	a5;ad:M	D,D;Al	ae;A$32,D;Y	a5;ae:A	Z,D
A D,r0+24(FP)
X
af:A	N,D;Y	ad;ag:V$-4,G;V$-4,J;ah:A	G,c;A(c)(H*1),c;A	J,P;A(P)(H*1),P;K	P,c;AT	ad;AU	af;AP	O;K	O,$2;AA	ag;R	D,D;Y	ad

TEXT ·Fn18704(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);F	1(J),H;AJ	H,J;C	H,G;A$29,H;AM	G,H;K	J,$4;SETLS	SIB;U	SIB,I;q	H,I;AQ$0,I;AT	a2
B	D,m+0(FP)
B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;A$9127827,J;A$232,G;A$9020994,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;A$57,J;A$231,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X
a2:B	32(D),G;B	·_consts+912(SB),H;F(H)(J*4),H;A	H,H;A(G)(H*1),D
A D,r0+16(FP)
X

TEXT ·Fn18720(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	J,J;A	G,H;AE	H,J;B	J,H;l$32,H;w	H,H;d	a1
A	N,l2+16(FP)
A	I,l3+20(FP)
M	N,N;T	a0;M	I,I;T	a0;R	D,D;Y	a3;a0:B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l2+16(FP),J
A	l3+20(FP),G
R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$15,J;A$127,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;R	D,D
A D,r0+24(FP)
X
a1:A	N,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:
A D,r0+24(FP)
X

TEXT ·Fn18774(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;F-16(I),O;A	O,80(D);F-8(I),c;A	J,(H)(c*1);V$-12,I;A	N,(H)(I*1);A	O,I;A	G,(H)(I*1);A	80(D),I;A	I,60a;F-16(I),c;A	c,80(D);V$-4,I;A	O,(H)(I*1);B	·_consts+920(SB),I;A(H)(I*1),J;A$9740247,G;A	O,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn38011(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;A	60a,D;A	D,80(H);L Hp12(SB);Y	a1;a0:
X
a1:Y	a1

TEXT ·Fn18853(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	N,N;d	a0;B	32(D),H;R	D,D;Y	a2;a0:R	D,D
A D,r0+24(FP)
X
a1:A	I,D;a2:F(D)(J*1),I;A	I,I;Ah(I)(H*1),O;AK(O),O;F-65(O),c;F(D)(G*1),P;A	P,P;g	H,P;AK(P),P;F-65(P),Z;A	O,Q;R$32,O;A	P,S;R$32,P;K	c,$26;Ac	O,Q;K	Z,$26;Ac	P,S;s	S,Q;M	Q,Q;T	a4;U(H)(I*1),I;M	I,I;d	a3;F	1(D),I;K	N,I;AU	a1;R	Q,Q;Y	a4;a3:R	Q,Q;a4:A	Q,D
A D,r0+24(FP)
X

TEXT ·Fn18861(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	4(J),H;A(H)(G*1),H;M	H,H;T	a1;A	J,H;A(H)(G*1),H;M	H,H;T	a0;R	G,G;Y	a2;a0:V$4,H;A(H)(G*1),H;M	H,H;T	a1;R	G,G;Y	a2;a1:F	24(J),I;U(G)(I*1),I;AQ$0,I;AT	a3;V$8,J;A(G)(J*1),G;V	H,G;a2:A	G,D
A D,r0+16(FP)
X
a3:F	16(J),I;A(I)(G*1),I;V$8,J;F(H)(I*1),D;s(G)(J*1),D
A D,r0+16(FP)
X

TEXT ·Fn18878(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a2;B	32(D),H;F	8(J),I;A(I)(H*1),O;M	O,O;T	a0;A$-1,O;Y	a1;a0:A	O,O;A(O)(H*1),O;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
M	O,O;Ag	a3;A	I,52a;Y	a6;a2:
X
a3:A(H)(I*1),J;B D,(f);A J,8a;L ·gcasmFwdFn19439(SB)
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
A$9132556,G;A$119,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a4:
X
a5:F-1(I),O
A	l0+8(FP),J
A	52a,I;a6:A	O,48a;A(H)(I*1),c;M	c,c;T	a7;R	H,H;Y	a9;a7:A	c,P;A(H)(P*1),Z;M	Z,Z;T	a8;R	H,H;Y	a9;a8:F-1(Z),Q;A	Q,(H)(P*1);F	8(c),P;A(H)(P*1),Q;V$4,c;M	Q,Q;Aa	R12B;U	R12B,Q;K	Z,$3;SETLT	R13B;U	R13B,S;AO	S,Q;A	Q,(H)(P*1);A(c)(H*1),c;F(c)(Z*4),c;F-4(c),c;A	c,c;A(H)(c*1),H;a9:A	H,J;A$9132556,G;A$110,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),H;A	48a,I;K	I,$1;T	a5;A	52a,I;Y	a3

TEXT ·Fn18937(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;A	J,O;B	O,56a;A(H)(O*1),c;K	c,$1;T	a0;F	4(J),O;A(O)(H*1),O;F	8(J),c;A(c)(H*1),G;A	O,J;A$9131314,N;A$21,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l0+8(FP),J
a0:F	16(J),O;A	O,52a;A(O)(H*1),O;F	20(J),c;A(c)(H*1),G;A	O,J;A$9131314,N;A$29,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn18831(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),D;A	52a,G;B$0,(D)(G*1)
A	l0+8(FP),G
V$8,G;B$0,(D)(G*1);B	56a,G;B$0,(D)(G*1);Y	a2;a1:
X
a2:
X

TEXT ·Fn19106(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;A(I)(H*1),I;A	G,O;A(O)(H*1),O;F	12(I),c;A(c)(H*1),N;F	12(O),c;A(c)(H*1),c;A	N,P;s	c,P;M	P,P;T	a1;M	N,N;T	a0;R	P,P;Y	a1;a0:V$16,I;A(I)(H*1),J;F	16(O),I;A(I)(H*1),G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),H
B	32(H),I
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;A	D,P
B	m+0(FP),D
a1:M	P,P;d	a2;A	P,G;Y	ac;a2:F	8(J),I;F	8(G),O;A	I,I;A(H)(I*1),N;A	O,I;A(H)(I*1),I;A	N,O;s	I,O;M	O,O;T	a5;M	N,N;d	a4;F	16(J),I;A(H)(I*1),J;F	16(G),I;A(H)(I*1),G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a3
A	l1+12(FP),G
A	l0+8(FP),J
A	D,O;B	I,H
B	m+0(FP),D
Y	a5;a3:B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;a4:F	12(J),I;A(H)(I*1),O;F	12(G),I;s(H)(I*1),O;a5:M	O,O;d	a6;A	O,G;Y	ac;a6:F	24(J),I;F	24(G),O;A	I,I;A(H)(I*1),N;A	O,I;A(H)(I*1),I;A	N,O;s	I,O;M	O,O;T	a9;M	N,N;d	a8;F	32(J),I;A(H)(I*1),J;F	32(G),I;A(H)(I*1),G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a7
A	l1+12(FP),G
A	l0+8(FP),J
A	D,O;B	H,D;B	I,H;Y	a9;a7:B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;a8:F	28(J),I;A(H)(I*1),O;F	28(G),I;s(H)(I*1),O;a9:M	O,O;d	aa;A	O,G;Y	ac;aa:F	44(J),I;A(H)(I*1),I;q$256,I;F	44(G),N;A(H)(N*1),H;q$256,H;K	H,I;d	ab;M	I,I;A$1,G;A$-1,H;r	H,G;Y	ac;ab:A	I,60a;V$40,J;V$40,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17056(SB);C 16a,D;A	D,G;At	D;A	60a,H;M	H,H;r	D,G;ac:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn19111(SB),$104-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);A	G,J;A$134,G;A$9254522,N;A$8705029,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn18118(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a4;A	D,92a;M	D,D;T	a0;R	G,G;Y	a2;a0:B	32(H),I;F	12(D),N;A(I)(N*1),J;M	J,J;T	a1;R	G,G;Y	a2;a1:B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),H
A	D,G;A	92a,D;a2:M	G,G;T	a3;A	D,J;B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn18110(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$11775,J;A$9172482,G
A	l0+8(FP),N
A	l1+12(FP),I
R	O,O;A	O,c;A	O,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn19121(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;T	a4
A D,r0+16(FP)
X
a3:A	D,J
A	l0+8(FP),G
B	H,D;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18098(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;A	D,88a;B	H,D;A	92a,J;B D,(f);A J,8a;L ·gcasmFwdFn18110(SB)
B	m+0(FP),G
K	40(G),$0;d	a5;a4:R	D,D
A D,r0+16(FP)
X
a5:A	88a,D
A D,r0+16(FP)
X

TEXT ·Fn19170(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	G,G;T	a0;R	P,P;R	H,H;Y	a5;a0:B	32(D),H;A	G,c;A(c)(H*1),c;M	c,c;d	a2;V$8,c;A(c)(H*1),c;M	c,c;d	a1;V$24,c;Y	a3;a1:R	c,c;Y	a3;a2:R	c,c;a3:M	c,c;T	a4;R	H,H;R	P,P;Y	a5;a4:A	c,P;V$4,c;A(P)(H*1),P;A(c)(H*1),H;a5:
B	D,m+0(FP)
A	G,N;A	P,I;A	H,O;A	J,G;A$24338312,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn17447(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a6;R	D,D
A D,r0+16(FP)
X
a6:
A D,r0+16(FP)
X

TEXT ·Fn19201(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	16(J),G;g	32(D),G;A(G),J;B D,(f);A J,8a;L ·gcasmFwdFn19065(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;K	D,$22;d	a0;K	D,$24;T	a1;a0:B	32(G),H
A	l0+8(FP),I
V$20,I;A(H)(I*1),J;V$8,J;B	G,D
A	l1+12(FP),G
A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn19823(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
A D,r0+16(FP)
X
a1:B	G,D;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$9134218,J;A$271,G;A$8897633,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$33,J;A$113,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn19217(SB),$88-24
E
B m+0(FP),D
B l0+8(FP),J
C l1+16(FP),G
C l2+20(FP),N
B	32(D),H;M	G,G;d	a1
B	J,l0+8(FP)
A	G,l1+16(FP)
A	N,l2+20(FP)
F	4(G),I;A(I)(H*1),I;M	I,I;d	a0;F	24(I),O;A$11823,(H)(O*1);a0:A	I,J;A$11824,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn19451(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H
A	l1+16(FP),I
V$8,I;A	I,76a;A(I)(H*1),J;A$11825,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18717(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;A	76a,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18712(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l1+16(FP),J
A$9118368,G;A$250,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H
B	l0+8(FP),J
A	l2+20(FP),N
a1:M	N,N;d	a3;A	N,I;A(H)(I*1),H;B	J,G;R	N,N;A	H,J;B D,(f);A J,8a;B G,16a;A N,24a;L ·gcasmFwdFn19018(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn19427(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
n	AL,(D);B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17351(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a6;M	D,D;T	a0;A$-1,D;Y	a7;a0:B	32(H),I
A	l0+8(FP),J
F	12(J),N;A$0,(I)(N*1);F	4(J),N;A(I)(N*1),I;M	I,I;T	a1;R	D,D;Y	a7;a1:A	N,68a;B	H,D;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17398(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a6;M	D,D;d	a5;B	32(H),G;A	68a,H;A(H)(G*1),H
A	l0+8(FP),J
F	16(J),I;U(G)(I*1),I;F-1(H),N;AQ$2,I;AN	a3;F	8(J),I;A(I)(G*1),I;M	I,I;Ag	a2;A	H,64a;A	J,J;A(G)(J*1),J;R	D,D;R	O,O;Y	ab;a2:R	D,D;Y	a9;a3:M	H,H;T	a4;R	G,G;Y	a8;a4:A	J,J;A(G)(J*1),J;F(J)(H*4),H;F-4(H),H;A	H,H;A(H)(G*1),G;A	G,H;AM$16,G;AI$5,N;M	G,G;A$0,J;A$16,I;r	I,J;A	H,I;r	G,H;A	H,G;AM$8,H;M	H,H;A$0,O;A$8,c;r	c,O;r	H,G;A	G,H;AM$4,G;M	G,G;A$0,c;A$4,P;r	P,c;r	G,H;A	H,G;AM$2,H;M	H,H;A$0,P;A$2,Z;r	Z,P;r	H,G;M	I,I;Aa	DL;U	DL,H;AO	H,N;AO	J,N;AO	O,N;AO	c,N;AO	N,P;K	G,$1;BH	CL;U	CL,G;V	P,G;Y	a8;a5:A$-1,D;Y	a7;a6:R	D,D
A D,r0+24(FP)
X
a7:
A D,r0+24(FP)
X
a8:
A	l3+20(FP),H
Ar$1,H;V$-100,H;K	G,H;BB	CL;U	CL,D;Y	a7;a9:M	H,H;A$0,G;r	D,G;Y	a8;aa:AP	I;V$4,J;AP	N;A	P,D;A	H,O;A	64a,H;ab:A	J,c;A(c)(G*1),c;A	c,P;AM$16,c;M	c,c;A	P,Z;r	c,P;A$0,c;A$16,Q;r	Q,c;A	P,S;AM$8,P;M	P,P;r	P,S;A	S,60a;A$0,P;A$8,W;r	W,P;AM$4,S;M	S,S;A	60a,H;r	S,H;A	H,56a;A$0,S;A$4,W;r	W,S;AM$2,H;M	H,H;A$0,W;A$2,Q;r	Q,W;A	56a,Q;r	H,Q;M	N,N;A$-1,H;r	D,H;d	ac;R	c,c;Y	ad;ac:M	Z,Z;Aa	R11B;U	R11B,Z;AO	Z,c;AO	P,c;AO	S,c;AO	W,c;K	Q,$1;BH	R10B;U	R10B,P;V	P,c;ad:A	H,P;Au	H;q$32,H;V	O,H;V	c,H;K	I,$1;T	aa;A	H,D;A	64a,H;Y	a9

TEXT ·Fn19431(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;T	a0;R	D,D;Y	a8;a0:M	G,G;T	a1;R	D,D;Y	a8;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B D,(f);L ·gcasmFwdFn17282(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a6;M	D,D;T	a2;R	D,D;Y	a8;a2:A	D,64a;B	G,D;B D,(f);L ·gcasmFwdFn17308(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a6;A	D,68a;M	D,D;T	a3;R	H,H;Y	a5;a3:A	D,J
A	l1+12(FP),N
A	64a,I;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17352(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a6;M	D,D;T	a4;B	H,G;R	H,H;Y	a5;a4:B	32(H),G;A	68a,I;F	4(I),N;A(G)(N*1),G;M	G,G;Aa	CL;U	CL,G;A	G,H
B	m+0(FP),G
a5:A	H,60a;B	G,D;A	64a,J;B D,(f);A J,8a;L ·gcasmFwdFn17285(SB)
B	m+0(FP),D
K	40(D),$0;T	a6;A	68a,J;B D,(f);A J,8a;L ·gcasmFwdFn17307(SB)
B	m+0(FP),G
K	40(G),$0;d	a7;a6:R	D,D
A D,r0+16(FP)
X
a7:A	60a,D;a8:
A D,r0+16(FP)
X

TEXT ·Fn19478(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
B	32(D),G;A	c,H;B	H,96a;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18764(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a4;M	D,D;T	a0;R	D,D;Y	a5;a0:A	D,J;B	G,D
A	l3+20(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18763(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;M	D,D;T	a1;R	D,D;Y	a5;a1:
A	l0+8(FP),Z
M	Z,Z;T	a3;A	D,92a;B	32(H),I;B	96a,N;A(N)(I*1),J;B	H,D;A$15,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18739(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;M	D,D;T	a2;R	D,D;Y	a5;a2:A	D,Z;A	92a,D;a3:A	Z,J
A	l2+16(FP),G
A	D,N
A	l4+24(FP),I
A	l1+12(FP),O
A$11920,c;A$11921,P;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn19219(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;d	a5;a4:R	D,D
A D,r0+32(FP)
X
a5:
A D,r0+32(FP)
X

TEXT ·Fn19845(SB),$48-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
B	32(D),Z;F	8(J),Q;A(Q)(Z*1),Q;M	Q,Q;d	a4
B	D,m+0(FP)
F	44(Q),S;A(S)(Z*1),S;M	S,S;d	a0;B	64(D),Z;C	S,Q;k	Z,Q;AG	a8;B	56(D),Z;v$4,Q;B(Q)(Z*1),S;B	8(Q)(Z*1),H;B	Ty11(SB),Z;k	S,Z;T	a7;B(H),Z;A	c,P;A	O,c;R	O,O;L	Z
B	m+0(FP),Z
K	40(Z),$0;T	a1
A D,r0+32(FP)
X
a0:F	20(Q),c;A(c)(Z*1),c;M	c,c;d	a3;B	64(D),P;C	c,c;k	P,c;AG	a6;B	56(D),P;v$4,c;B(c)(P*1),Z;B	8(c)(P*1),H;B	Ty12(SB),c;k	Z,c;T	a5;B(H),c;R	O,O;L	c
B	m+0(FP),c
K	40(c),$0;d	a2;a1:R	D,D
A D,r0+32(FP)
X
a2:
A D,r0+32(FP)
X
a3:A$1,D
A D,r0+32(FP)
X
a4:A$-1,D
A D,r0+32(FP)
X
a5:B	Z,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:B	S,D;B	Z,J;B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);AF	D,D

TEXT ·Fn19846(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),Z;F	8(J),Q;A(Q)(Z*1),Q;M	Q,Q;d	a4
B	D,m+0(FP)
F	44(Q),S;A(S)(Z*1),S;M	S,S;d	a0;B	64(D),Z;C	S,Q;k	Z,Q;AG	a8;B	56(D),Z;v$4,Q;B(Q)(Z*1),S;B	8(Q)(Z*1),H;B	Ty11(SB),Z;k	S,Z;T	a7;B(H),Z;R	O,O;A	O,c;A	O,P;L	Z
B	m+0(FP),Z
K	40(Z),$0;T	a1
A D,r0+24(FP)
X
a0:F	20(Q),c;A(c)(Z*1),c;M	c,c;d	a3;B	64(D),P;C	c,c;k	P,c;AG	a6;B	56(D),P;v$4,c;B(c)(P*1),Z;B	8(c)(P*1),H;B	Ty12(SB),c;k	Z,c;T	a5;B(H),c;R	O,O;L	c
B	m+0(FP),c
K	40(c),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:
A D,r0+24(FP)
X
a3:A$1,D
A D,r0+24(FP)
X
a4:A$-1,D
A D,r0+24(FP)
X
a5:B	Z,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:B	S,D;B	Z,J;B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);AF	D,D

TEXT ·Fn19867(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
n	AL,(D);M	J,J;T	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9124577,J;A$281,G;A$9313422,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$11,J;A$786690,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+32(FP)
X
a0:
A	J,l0+8(FP)
V$24,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn19813(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+32(FP)
X
a2:M	D,D;T	a3;R	D,D
A D,r0+32(FP)
X
a3:B	32(H),G
A	l0+8(FP),H
V$8,H;A$1,(G)(H*1);A$1,D
A D,r0+32(FP)
X

TEXT ·Fn19873(SB),$64-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
n	AL,(D);A$-1,G;A	G,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn19714(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),G
A	l1+12(FP),H
M	H,H;d	a0
A	l0+8(FP),J
F	96(J),I;A(I)(G*1),I;A	H,H;A	I,(G)(H*1);Y	a1;a0:
A	l0+8(FP),J
a1:
A	l2+16(FP),H
M	H,H;d	a2;F	100(J),I;A(I)(G*1),I;A	H,H;A	I,(G)(H*1);a2:
A	l3+20(FP),H
M	H,H;d	a3;F	104(J),I;A(I)(G*1),I;A	H,H;A	I,(G)(H*1);a3:F	108(J),H;A(H)(G*1),D
A	l4+24(FP),H
M	H,H;d	a4;A	H,H;A	D,(G)(H*1);a4:q$1,D
A D,r0+32(FP)
X
a5:R	D,D
A D,r0+32(FP)
X

TEXT ·Fn19899(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);B D,(f);A J,8a;L ·gcasmFwdFn19828(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;M	D,D;T	a0;B	G,D;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9118514,J;A$107,G;A$9056806,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$11,J;A$108,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;A$-1,D
A D,r0+16(FP)
X
a0:B	G,D
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn19715(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:M	D,D;d	a4;B	32(G),G
A	l0+8(FP),H
V$133,H;U(G)(H*1),G;AQ$5,G;AT	a3;R	D,D
A D,r0+16(FP)
X
a3:A$1,D
A D,r0+16(FP)
X
a4:A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn19987(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a2;B	32(D),G;A	J,H;A(H)(G*1),I;M	I,I;d	a2
B	D,m+0(FP)
B	H,56a;A	I,52a;F	8(I),H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn17401(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	52a,I;A	I,I;A(I)(H*1),J;A$12010,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn19451(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	52a,I;V$12,I;A(I)(H*1),J;A$9131762,G;A$126,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;A	52a,J;A$9131762,G;A$127,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:B	32(H),D;B	56a,G;A$0,(D)(G*1);a2:
X

TEXT ·Fn19999(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a2;B	32(D),G;A	J,H;A(H)(G*1),I;M	I,I;d	a2
B	D,m+0(FP)
B	H,56a;A	I,52a;A	I,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn17140(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G;A	52a,H;V$4,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn17052(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G;A	52a,H;V$8,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18570(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	52a,I;V$16,I;A(I)(H*1),J;A$9118740,G;A$91,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;A	52a,J;A$9118740,G;A$92,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:B	32(H),D;B	56a,G;A$0,(D)(G*1);a2:
X

TEXT ·Fn20188(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),c;A	O,P;s	c,O;K	O,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),O;F-32(P),c;A	c,80(D);F	4(J),c;A(O)(c*1),c;V$4,c;g	c,O;C(O),O;B	64(D),c;k	c,O;AG	a4;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty13(SB),O;k	P,O;T	a3
B	D,m+0(FP)
A	N,l2+16(FP)
B(H),O;R	N,N;A	N,I;L	O
B	m+0(FP),O
K	40(O),$0;T	a2
A	l2+16(FP),G
M	G,G;d	a1;M	D,D;d	a1;B	32(O),H;A	G,G;A$0,(H)(G*1);a1:V$32,80(O);M	D,D;Aa	CL;U	CL,D
A D,r0+24(FP)
X
a2:R	D,D
A D,r0+24(FP)
X
a3:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn20202(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,J;A$0,(H)(J*1);A	G,G;A(H)(G*1),H;M	H,H;T	a0;A$1,D;Y	a6;a0:
B	D,m+0(FP)
B	J,48a;B	G,40a;B D,(f);L ·gcasmFwdFn18029(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),H;B	48a,I;A	D,(H)(I*1);M	D,D;T	a1;R	D,D;Y	a3;a1:B	40a,I;A(I)(H*1),H;A	D,J;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18048(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;M	D,D;d	a2;A$1,D;Y	a6;a2:B	32(H),G;B	48a,I;A(I)(G*1),G;A	G,D;B	H,G;a3:A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn18030(SB)
B	m+0(FP),G
K	40(G),$0;d	a5;a4:R	D,D
A D,r0+16(FP)
X
a5:B	32(G),G;B	48a,H;A$0,(G)(H*1);R	D,D;a6:
A D,r0+16(FP)
X

TEXT ·Fn20244(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),c;A	O,P;s	c,O;K	O,$65536;AA	a0;L Hp12(SB);Y	a7;a0:B	32(D),O;F-32(P),c;A	c,80(D);F	80(J),c;A(O)(c*1),c;V$4,c;g	c,O;C(O),O;B	64(D),c;k	c,O;AG	a6;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty13(SB),O;k	P,O;T	a5
B	D,m+0(FP)
A	N,l2+16(FP)
B(H),O;R	N,N;A	N,I;L	O
B	m+0(FP),O
K	40(O),$0;T	a4;M	D,D;T	a1;R	D,D;Y	a3;a1:
A	l2+16(FP),G
M	G,G;d	a2;B	32(O),H;A	G,G;A$0,(H)(G*1);a2:A$1,D;a3:V$32,80(O)
A D,r0+24(FP)
X
a4:R	D,D
A D,r0+24(FP)
X
a5:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn2032(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	80(J),G;A(G)(D*1),H;AH	H;A	H,(D)(G*1);F	88(J),G;A(G)(D*1),G;V$12,G;A(D)(G*1),G;K	G,H;AG	a0;F	84(J),G;A(G)(D*1),H;V$32,H;Y	a2;a0:
X
a1:V$32,H;a2:A	H,(D)(G*1);F	8(H),J;A	J,J;U(D)(J*1),J;M	J,J;d	a1;Y	a0

TEXT ·Fn2042(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	84(J),I;A(I)(H*1),I;F	8(I),O;A(H)(O*1),O;M	O,O;T	a0;F	56(J),D;A$0,(H)(D*1);Y	a2;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F	48(J),G;A	G,52a;F	88(J),O;A(O)(H*1),N;A	I,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn1988(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),D
A	l0+8(FP),G
F	57(G),H;U(D)(H*1),H;M	H,H;T	a1;A	G,J;B	D,H;Y	a2;a1:A	52a,H;A	H,H;A(D)(H*1),H;AP(D)(H*1);A	G,J;B	D,H;a2:F	96(J),D;B$0,(H)(D*1)
X
a3:
X

TEXT ·Fn20420(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);K	N,$12;T	a0;B	32(D),H;A	G,I;A(I)(H*1),I;F	616(J),O;A	I,(H)(O*1);F	292(J),O;A	I,(H)(O*1);F	4(G),I;A(I)(H*1),I;F	620(J),O;A	I,(H)(O*1);F	296(J),O;A	I,(H)(O*1);V$8,G;A(G)(H*1),G;F	624(J),I;A	G,(H)(I*1);V$300,J;A	G,(H)(J*1);K	N,$12;a0:Af	CL;U	CL,D
A D,r0+24(FP)
X

TEXT ·Fn20422(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A$9419552,H;Y	a1;a0:A	76a,J;AH	J;A	64a,I;AH	I;B	G,D;B	H,G;A	I,H;a1:A	J,76a;A	H,64a;A	J,H;B	H,80a;g	H,G;AK(G),J;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D;A	D,60a;A	64a,G;A	G,G
B	m+0(FP),D
g	32(D),G;AK(G),J;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	60a,I;K	D,I;T	a2;B	80a,N;U(N)(H*1),N;M	N,N;T	a0;A	I,D;Y	a3;a2:A	D,J;A	I,D;A	J,I;a3:K	D,I;T	a4;A$24424400,D;Y	af;a4:
A	l0+8(FP),D
A$9405134,J;Y	a6;a5:A	72a,D;AH	D;A	56a,J;AH	J;a6:A	D,72a;A	J,56a;A	D,I;B	I,80a;g	I,H;AK(H),J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D;A	D,52a;A	56a,G;A	G,G
B	m+0(FP),D
g	32(D),G;AK(G),J;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	52a,I;K	D,I;T	a7;B	80a,N;U(N)(H*1),N;M	N,N;T	a5;A	I,D;Y	a8;a7:A	D,J;A	I,D;A	J,I;a8:K	D,I;T	a9;A$24424408,D;Y	af;a9:
A	l0+8(FP),D
A$9399443,J;Y	ab;aa:A	68a,D;AH	D;A	48a,J;AH	J;ab:A	D,68a;A	J,48a;A	D,I;B	I,80a;g	I,H;AK(H),J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D;A	D,44a;A	48a,G;A	G,G
B	m+0(FP),D
g	32(D),G;AK(G),J;B D,(f);A J,8a;L ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	44a,I;K	D,I;T	ac;B	80a,N;U(N)(H*1),N;M	N,N;T	aa;A	I,D;Y	ad;ac:A	D,G;A	I,D;A	G,I;ad:K	D,I;d	ae;A$-1,G;Y	ag;ae:A$24424416,D;af:A	D,G;A(H)(G*1),G;ag:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn20521(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;B	H,72a;A	80(D),J;A	J,60a;F-96(J),H;A	H,68a;A	H,80(D);V$-76,J;R	G,G;A$76,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);A	60a,H;F-80(H),I;B	72a,O;A$-1009589776,(O)(I*1);V$-88,H;B$1167088121787636990,I;B	I,(O)(H*1);A	68a,J;A	J,H;B$-1167088121787636991,I;B	I,(O)(H*1)
B	m+0(FP),D
A	l0+8(FP),G
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20515(SB);C 24a,D
A	l2+16(FP),H
M	H,H;A$28166624,J;r	H,J;A	J,64a
B	m+0(FP),D
A	68a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20518(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0;A	68a,J;A$96,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18832(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+24(FP)
X
a1:A	60a,G;A	G,80(H);A	64a,D
A D,r0+24(FP)
X

TEXT ·Fn20571(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
n	AL,(D);K	c,I;AG	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9126649,J;A$397,G;A$8667069,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$106,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+32(FP)
X
a0:
A	N,l2+16(FP)
A	c,l5+28(FP)
A	O,I;A	c,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn20569(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+32(FP)
X
a2:M	D,D;d	a3;B	32(H),G
A	l2+16(FP),H
A	H,H
A	l5+28(FP),J
A	J,(G)(H*1);a3:Aa	CL;U	CL,D
A D,r0+32(FP)
X

TEXT ·Fn20603(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$556,J;A$9119859,G;A$208,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a5;M	D,D;T	a0;R	J,J;Y	a3;a0:A	D,60a;B	H,D;B D,(f);L ·gcasmFwdFn17984(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a5;B	32(G),H;A	60a,J;F	8(J),I;A	D,(H)(I*1);M	D,D;d	a4;F	544(J),G;A$128,(H)(G*1)
A	l0+8(FP),G
M	G,G;T	a1;R	G,G;Y	a2;a1:V$4,G;A(H)(G*1),G;a2:A	J,I;A	G,(H)(I*1);a3:A	J,D
A D,r0+16(FP)
X
a4:B	G,D;A$9119859,G;A$212,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a6;a5:R	D,D
A D,r0+16(FP)
X
a6:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn20604(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	552(J),I;A$0,(H)(I*1);F	536(J),I;A$0,(H)(I*1);F	16(J),I;A$0,(H)(I*1);F	544(J),I;A(I)(H*1),I;F	548(J),N;F	540(J),O;K	I,$128;A$64,I;A$32,c;Am	c,I;A	I,(H)(N*1);A(O)(H*1),I;M	I,I;d	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,44a;V$20,J;A$516,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18832(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
A	44a,O;a0:A$0,(H)(O*1);B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20605(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn20616(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$556,J;A$9119859,G;A$208,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a5;M	D,D;T	a0;R	J,J;Y	a3;a0:A	D,60a;B	H,D;B D,(f);L ·gcasmFwdFn17984(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a5;B	32(G),H;A	60a,J;F	8(J),I;A	D,(H)(I*1);M	D,D;d	a4;F	544(J),G;A$256,(H)(G*1)
A	l0+8(FP),G
M	G,G;T	a1;R	G,G;Y	a2;a1:V$4,G;A(H)(G*1),G;a2:A	J,I;A	G,(H)(I*1);a3:A	J,D
A D,r0+16(FP)
X
a4:B	G,D;A$9119859,G;A$212,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a6;a5:R	D,D
A D,r0+16(FP)
X
a6:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn20643(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a2;M	G,G;T	a0;A$1,D;Y	a9;a0:B	32(D),H;A	G,I;A(I)(H*1),H;M	H,H;T	a1;A$1,D;Y	a9;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
Y	a4;a2:R	D,D
A D,r0+16(FP)
X
a3:B	H,D;A	c,H;A	O,G;a4:A	G,60a;A$8570374,J;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a5;A	60a,O;V$20,O;A	O,c;A(c)(I*1),c;M	c,c;T	a3;R	D,D;Y	a6;a5:A	60a,D;a6:M	D,D;T	a7;A$1,D;Y	a9;a7:F	4(D),O;A(I)(O*1),O;K	O,$5;d	a8;A$1,D;Y	a9;a8:F	12(D),O;A(O)(I*1),G;F	8(D),O;A(O)(I*1),N;B	H,D
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20634(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	aa;a9:
A D,r0+16(FP)
X
aa:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn20781(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);F(N)(N*1),H;F-1600(H),H;At	H;K	H,$1351;AU	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,52a;B	32(D),H;B	H,56a;R	G,G;A$200,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l0+8(FP),H
F	396(H),I;B	56a,O;A$0,(O)(I*1);F	376(H),I;A$0,(O)(I*1);F	380(H),I
A	l1+12(FP),c
u	R9B,(O)(I*1);F	372(H),I
A	l2+16(FP),c
AM$3,c;A	c,(O)(I*1);V$368,H;A	52a,I;AM$3,I;A	I,(O)(H*1);a0:
X

TEXT ·Fn20782(SB),$72-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
n	AL,(D);F(N)(N*1),H;F-1600(H),H;At	H;K	H,$1351;AU	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
A	H,52a;B	32(D),H;B	H,56a;R	G,G;A$200,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l0+8(FP),H
F	396(H),I;B	56a,O;A$0,(O)(I*1);F	376(H),I;A$0,(O)(I*1);F	380(H),I
A	l1+12(FP),c
u	R9B,(O)(I*1);F	368(H),I;A	52a,c;AM$3,c;A	c,(O)(I*1);V$372,H
A	l3+20(FP),I
AM$3,I;A	I,(O)(H*1);a0:
X

TEXT ·Fn20824(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$400,J;A$9120309,G;A$767,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a0;R	D,D;Y	a1;a0:A	D,60a;B	32(H),I;B	I,64a;A	D,J;R	G,G;A$200,N;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);A	60a,D;F	396(D),H;B	64a,I;A$0,(I)(H*1);F	376(D),H;A$0,(I)(H*1);F	380(D),H;u$31,(I)(H*1);F	368(D),H;A$168,(I)(H*1);F	372(D),H;A$-1,(I)(H*1);B	·_consts+928(SB),H;B(I)(H*1),H;F	384(D),O;B	H,(I)(O*1);B	·_consts+936(SB),H;A(I)(H*1),H;F	392(D),O;A	H,(I)(O*1);a1:
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn20834(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$400,J;A$9120309,G;A$769,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a0;R	D,D;Y	a1;a0:A	D,60a;B	32(H),I;B	I,64a;A	D,J;R	G,G;A$200,N;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);A	60a,D;F	396(D),H;B	64a,I;A$0,(I)(H*1);F	376(D),H;A$0,(I)(H*1);F	380(D),H;u$31,(I)(H*1);F	368(D),H;A$136,(I)(H*1);F	372(D),H;A$-1,(I)(H*1);B	·_consts+928(SB),H;B(I)(H*1),H;F	384(D),O;B	H,(I)(O*1);B	·_consts+936(SB),H;A(I)(H*1),H;F	392(D),O;A	H,(I)(O*1);a1:
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn20853(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,48a;V$32,J;R	G,G;A$76,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l0+8(FP),H
F	24(H),I;B$-5693941571891892659,O;B	48a,c;B	O,(c)(I*1);F	16(H),I;B$1599121648331468988,O;B	O,(c)(I*1);F	8(H),I;B$-2699338429197172009,O;B	O,(c)(I*1);A	H,H;B$5266030373879420527,I;B	I,(c)(H*1);A$1,D
A D,r0+16(FP)
X

TEXT ·Fn20877(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
B	32(D),H;A	J,I;A(I)(H*1),I;V$144,I;A(I)(H*1),I;V$12,I;F	16(J),O;A(O)(H*1),O;A	O,60a;F	8(J),c;A(c)(H*1),G;A(I)(H*1),H;A	H,56a;A	O,J;A$400,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB)
B	m+0(FP),D
A	60a,J
A	l2+16(FP),G
A$32,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20783(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a0;A	60a,J
A	l3+20(FP),G
A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20783(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a0;A	60a,J
A	l4+24(FP),G
A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20783(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a0;A	60a,J
A	l5+28(FP),G
A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20784(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+40(FP)
X
a1:A$1,D
A D,r0+40(FP)
X

TEXT ·Fn20885(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
B	32(D),H;A	J,I;A(I)(H*1),I;V$144,I;A(I)(H*1),I;V$12,I;A(I)(H*1),I;A	I,56a;F	16(J),I;A(I)(H*1),I;A	I,60a;F	8(J),O;A(O)(H*1),G;A	I,J;A$112,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB)
B	m+0(FP),D
A	60a,J
A	l2+16(FP),G
A$22,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20708(SB);C 24a,D
B	m+0(FP),D
A	60a,J
A	l3+20(FP),G
A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20708(SB);C 24a,D
B	m+0(FP),D
A	60a,J
A	l4+24(FP),G
A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20708(SB);C 24a,D;A	60a,G;F	108(G),H
B	m+0(FP),D
g	32(D),H;A	56a,I;A	I,(H)
A	l5+28(FP),J
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20710(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a0;R	D,D
A D,r0+40(FP)
X
a0:A$1,D
A D,r0+40(FP)
X

TEXT ·Fn20896(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	136(J),I;A(I)(H*1),J;A$9118904,G;A$25,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G
A	l0+8(FP),H
V$160,H;A(H)(G*1),J;B D,(f);A J,8a;L ·Fn17981(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G
A	l0+8(FP),H
V$156,H;A	H,52a;A(H)(G*1),J;B D,(f);A J,8a;L ·Fn17981(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G
A	l0+8(FP),H
V$164,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18470(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;A	52a,I;B$0,(H)(I*1)
A	l0+8(FP),J
A$64,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18832(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
A$9118904,G;A$130,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;a0:
X
a1:
X

TEXT ·Fn20924(SB),$96-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),H;F-32(H),O;B	32(D),c;A	O,80(D);M	I,I;T	a0;R	G,G;Y	a4;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
A	H,80a;A	O,84a;F	4(I),H;A(H)(c*1),J;A	I,H;A(H)(c*1),H;V$52,H;A(H)(c*1),I;A	O,G;A$32,N;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn19282(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;AY	a1;B	H,D;A	80a,H;R	G,G;Y	a4;a1:B	H,D
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),N
A	84a,I
A	l3+20(FP),O
B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn20921(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a2;A	D,76a;B	H,D;A	84a,J;A$32,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18832(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:B	H,D;A	80a,H;A	76a,G;a4:A	H,80(D);A	G,D
A D,r0+24(FP)
X

TEXT ·Fn2110(SB),$24-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a1;F	16(J),D;A(D)(H*1),D;F	20(J),I;A(I)(H*1),I;V$24,J;A(J)(H*1),J;F	8(G),N;A	J,(H)(N*1);F	4(G),N;A	I,(H)(N*1);A	G,G;A	D,(H)(G*1);M$65280,J;d	a0;A	D,D;AH(H)(D*1);a0:
X
a1:
B	D,m+0(FP)
B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a2
X
a2:
X

TEXT ·Fn21406(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$709,G;A$8973334,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21407(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21409(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$710,G;A$8973116,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21407(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21411(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$716,G;A$8973532,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21412(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21413(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$718,G;A$8973766,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21412(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21415(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$721,G;A$8973598,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21416(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21418(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$722,G;A$8973658,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21416(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21420(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$723,G;A$8973579,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21416(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21422(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$724,G;A$8973641,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21416(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21424(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$728,G;A$8973782,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21470(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21426(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$729,G;A$8973618,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21470(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21428(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$730,G;A$8973742,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21470(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21429(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$732,G;A$8973547,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21430(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21432(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$733,G;A$8973132,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21430(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21434(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$736,G;A$8973720,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21469(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21436(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$737,G;A$8973698,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21469(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21438(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$738,G;A$8973676,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn21469(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21440(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$742,G;A$8973182,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21442(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$743,G;A$8973380,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21444(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$744,G;A$8973304,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21446(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$745,G;A$8973502,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21448(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$746,G;A$8973243,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21450(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$747,G;A$8973441,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21452(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$748,G;A$8973151,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21454(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$749,G;A$8973349,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21456(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$750,G;A$8973273,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21458(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$751,G;A$8973471,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21460(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$752,G;A$8973212,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21462(SB),$72-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
M	I,I;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9120825,J;A$753,G;A$8973410,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$524550,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+40(FP)
X
a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a3;A	D,60a;A	D,J
A	l2+16(FP),G
A	l4+24(FP),N
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20903(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+40(FP)
X
a2:A	56a,D
A D,r0+40(FP)
X
a3:R	D,D
A D,r0+40(FP)
X

TEXT ·Fn21477(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
F	36(J),H;g	32(D),H;A(H),J;A$9129468,G;A$289,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$4,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18147(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$8,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18147(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$20,H;A(H)(G*1),J;B D,(f);A J,8a;L ·Fn17981(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H
A	l0+8(FP),O
F	24(O),c;A(c)(H*1),J;V$28,O;A(O)(H*1),G;A$9129468,N;A$293,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
A$9129468,G;A$295,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn2157(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;d	a0;B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
X
a0:
A	G,l1+12(FP)
F	16(J),G;A(G)(H*1),G;V$-8,G;A	G,G;A(H)(G*1),G;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn1939(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;A	D,44a;B	G,D;A$1,J;A$4,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;A	D,I;A	44a,N;A	N,(G)(I*1);M	D,D;d	a3;A	D,J;B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn2014(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:B	32(G),G
A	l1+12(FP),H
F	8(H),J;A$776,(G)(J*1);A	H,H;A	D,(G)(H*1)
X
a3:
A	l1+12(FP),D
V$8,D;A$1,(G)(D*1)
X

TEXT ·Fn21600(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;T	a0;R	H,H;Y	a1;a0:B	32(D),H;F	4(J),I;A(H)(I*1),H;a1:
B	D,m+0(FP)
A	H,60a;A$64,J;A$9121190,G;A$68,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a4;M	D,D;d	a2;B	32(H),G;F	48(D),H;B$1074790400,(G)(H*1);F	40(D),H;B$1,(G)(H*1);F	32(D),H;B$8,(G)(H*1);F	24(D),H;B$1048576,(G)(H*1);A	D,H;A	60a,J;A	J,(G)(H*1);Y	a3;a2:R	D,D;a3:
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn21731(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$12,J;A$9126541,G;A$126,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;M	D,D;d	a3;B	32(H),I
A	l0+8(FP),O
A	O,c;B(I)(c*1),c;A	D,P;B	c,(I)(P*1);V$8,O;A(O)(I*1),O;F	8(D),c;A	O,(I)(c*1);F	4(D),O;A(O)(I*1),O;M	O,O;d	a2;V$84,O;A(O)(I*1),c;F	1(c),P;A	P,(I)(O*1);M	c,c;AY	a1;A	D,J;A$9126541,G;A$132,N;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a0:R	D,D
A D,r0+16(FP)
X
a1:
A D,r0+16(FP)
X
a2:
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn21757(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
M$7,G;T	a0;R	O,O;Y	a4;a0:M	J,J;T	a1;R	O,O;Y	a4;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	N,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18180(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;Aa	SIB;U	SIB,I
A	l1+12(FP),N
M$3,N;Af	R8B;U	R8B,O;q	I,O;M$3,N;d	a4;M	D,D;d	a4;q$1,N;B	H,D
A	l0+8(FP),J
A	l2+16(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18181(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:M	D,D;Aa	CL;U	CL,O;a4:A	O,D
A D,r0+24(FP)
X

TEXT ·Fn21783(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
M$7,G;T	a0;R	O,O;Y	a4;a0:M	J,J;T	a1;R	O,O;Y	a4;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	N,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn18231(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;Aa	SIB;U	SIB,I
A	l1+12(FP),N
M$3,N;Af	R8B;U	R8B,O;q	I,O;M$3,N;d	a4;M	D,D;d	a4;q$1,N;B	H,D
A	l0+8(FP),J
A	l2+16(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18238(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:M	D,D;Aa	CL;U	CL,O;a4:A	O,D
A D,r0+24(FP)
X

TEXT ·Fn21833(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;T	a0;R	I,I;Y	a3;a0:B	32(D),H;AQ$1,G;AN	a1;F	8(J),I;U(H)(I*1),I;q$1,I;AQ$0,G;AN	a3;M	I,I;T	a2;R	I,I;Y	a3;a1:AQ$0,G;AT	a2;A$1,I;Y	a3;a2:F	68(J),G;A(H)(G*1),G;M	G,G;Aa	CL;U	CL,I;a3:A	I,D
A D,r0+16(FP)
X

TEXT ·Fn21923(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;T	a0;R	D,D;Y	a4;a0:q$3,G;M	G,G;T	a1;A$1,D;Y	a4;a1:B	32(D),H;K	G,$2;d	a6;F	40(J),I;A(I)(H*1),H;M	H,H;T	a2;R	D,D;Y	a4;a2:K	G,$3;d	a3;A$1,D;Y	a4;a3:
B	D,m+0(FP)
A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn21924(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;a4:
A D,r0+24(FP)
X
a5:R	D,D
A D,r0+24(FP)
X
a6:F	32(J),G;A(G)(H*1),G;M	G,G;Aa	CL;U	CL,D
A D,r0+24(FP)
X

TEXT ·Fn2202(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;V$-32,G;A	G,36a;A	G,80(D);B D,(f);L ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,G;F-12(G),I;A$9066992,(H)(I*1);F-16(G),I;A$8466341,(H)(I*1);V$-16,G;A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,I;V$-28,I;A$9433440,(H)(I*1);A	36a,G;A	G,I;A$8741170,(H)(I*1);A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B D,(f);L ·gcasmFwdFn9008(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:A	32a,D;A	D,80(G)
X

TEXT ·Fn22071(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$16,J;A$9120041,G;A$72,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a0;R	I,I;Y	a1;a0:A	D,60a;B	H,D;B D,(f);L ·gcasmFwdFn18029(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H;A	60a,I;F	4(I),N;A	D,(H)(N*1);M	D,D;d	a2;A	I,G
A	l0+8(FP),J
A	J,(H)(G*1);a1:A	I,D
A D,r0+16(FP)
X
a2:B	G,D;R	J,J;B D,(f);A J,8a;L ·gcasmFwdFn18030(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A	60a,J;V$8,J;B D,(f);A J,8a;L ·gcasmFwdFn20064(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A	60a,J;A$9120041,G;A$61,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn22186(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$144,J;A$9133386,G;A$329,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;T	a0;R	D,D
A D,r0+16(FP)
X
a0:B	32(H),G
A	l0+8(FP),H
F	92(H),J;A$2147483647,(G)(J*1);F	84(H),J;B$9223372034707292159,I;B	I,(G)(J*1);F	76(H),J;A$2147483647,(G)(J*1);F	140(H),J;A	D,(G)(J*1);V$68,H;A$65536,(G)(H*1);A$1,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn22201(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	G,G;d	a0;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9132964,J;A$53,G;A$8436475,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$57,J;A$229,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;R	D,D
A D,r0+24(FP)
X
a0:
A	J,l0+8(FP)
A$8,J;A$9132964,G;A$57,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:M	D,D;T	a3;R	D,D
A D,r0+24(FP)
X
a3:B	32(H),G;F	4(D),H;A$0,(G)(H*1);A	D,H
A	l0+8(FP),J
A	J,(G)(H*1)
A D,r0+24(FP)
X

TEXT ·Fn22218(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;T	a0;A$1,D;Y	a5;a0:B	32(D),G;F	40(J),H;A(G)(H*1),G;M	G,G;d	a1;A$1,D;Y	a5;a1:
B	D,m+0(FP)
A	H,52a;B D,(f);L ·gcasmFwdFn19029(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H;A	52a,J;A	D,(H)(J*1);M	D,D;d	a2;A$1,D;Y	a5;a2:B	G,D;B D,(f);L ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$9129765,J;A$289,G;A$8854524,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$57,J;A$180,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+16(FP)
X
a4:R	D,D;a5:
A D,r0+16(FP)
X

TEXT ·Fn22243(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
F	340(J),G;g	32(D),G;A(G),J;B D,(f);A J,8a;L ·gcasmFwdFn17985(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$336,H;A(H)(G*1),J;B D,(f);A J,8a;L ·Fn17981(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H
A	l0+8(FP),I
V$344,I;A(I)(H*1),J;A$9130168,G;A$630,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H
A	l0+8(FP),I
V$4,I;A(I)(H*1),J;A$9130168,G;A$631,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),H
V$8,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn18226(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
A$9130168,G;A$633,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn2250(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;A	I,52a;F-16(I),O;A	O,80(D);F	28(G),c;A(H)(c*1),c;q$3968,c;U	Popcnt(SB),P;M	P,P;d	a0;R	P,P;POPCNTL	c,P;Y	a1;a0:
A	J,l0+8(FP)
B	H,64a;A	O,60a;A	c,56a;A	c,D;A D,(f);L ·gcasmBitsOnesCount32(SB);B 8a,D;B	64a,H
A	l0+8(FP),J
A	52a,I;A	60a,O;A	56a,c;B	D,P
B	m+0(FP),D
a1:K	P,$1;T	a2;B	·_consts+144(SB),G;BTSQ$32,c;BSFQ	c,J;V	J,G;U(H)(G*1),G;Y	a3;a2:A	O,P;A	c,(H)(P*1);R	G,G;A$9538119,N;A	O,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn2270(SB)
B	m+0(FP),H
K	40(H),$0;T	a4;B	H,D;A	52a,I;A$-1,G;a3:A	I,80(D);A	G,D
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn22785(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
K	N,$268435456;AT	a0
B	D,m+0(FP)
A	J,l0+8(FP)
Y	a3;a0:M	N,N;d	a1;AI$3,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn22786(SB);a1:A$1,D
A D,r0+24(FP)
X
a2:
B	m+0(FP),D
A	l0+8(FP),J
A	H,G;A	I,N;a3:A	N,48a;A	G,52a;A$-2147483648,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn22786(SB);A	52a,H;V$268435456,H;A	48a,I;V$-268435456,I;K	I,$268435455;AU	a2
B	m+0(FP),D
A	l0+8(FP),J
A	I,N;A	H,G;Y	a0

TEXT ·Fn22833(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	52(J),I;U(H)(I*1),I;F	208(J),O;AQ$0,I;AN	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,J;R	G,G;A	G,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20178(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;B	H,56a
A	l0+8(FP),G
V$272,G
A	l1+12(FP),J
A$16,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB)
A	l0+8(FP),H
V$12,H;B	56a,I;A$16,(I)(H*1);Y	a3;a0:F	12(J),I;A(H)(I*1),N;A	O,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn20178(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:M	D,D;d	a3;R	D,D;Y	a4;a3:A$1,D;a4:
A D,r0+16(FP)
X

TEXT ·Fn22838(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),c;A	c,84a;F-16(c),Q;A	Q,80(D);F	108(J),Q;A	Q,92a;A(Q)(H*1),Q;F-4(c),S;A	S,88a;A	Q,(H)(S*1);F	116(J),Q;A(Q)(H*1),Q;F	80(J),S;U(H)(S*1),P;F	48(J),S;A(S)(H*1),Z;F	32(J),O;V$-4,c;AM$1,P;q$1,P;A	N,J;A	I,N;A	Q,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn22759(SB)
B	m+0(FP),H
K	40(H),$0;d	a0;R	D,D
A D,r0+24(FP)
X
a0:B	32(H),G;A	88a,J;A(G)(J*1),J;A	92a,I;A	J,(G)(I*1);A	84a,G;A	G,80(H);A$1,D
A D,r0+24(FP)
X

TEXT ·Fn22839(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,80(D);F	108(J),Q;A	Q,92a;A(Q)(H*1),Q;V$-4,Z;A	Z,88a;A	Q,(H)(Z*1);F	116(J),Z;A(Z)(H*1),Z;F	80(J),Q;U(H)(Q*1),c;F	48(J),Q;A(Q)(H*1),P;F	32(J),O;AM$1,c;q$1,c;A	N,J;A	I,N;A	Z,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn22761(SB)
B	m+0(FP),H
K	40(H),$0;d	a0;R	D,D
A D,r0+24(FP)
X
a0:B	32(H),G;A	88a,J;A(G)(J*1),J;A	92a,I;A	J,(G)(I*1);A	84a,G;A	G,80(H);A$1,D
A D,r0+24(FP)
X

TEXT ·Fn23004(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
M	G,G;T	a0;R	D,D;Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a;F	1(D),G;A	G,64a;A	G,J
A	l0+8(FP),H
M	H,H;d	a1
B	m+0(FP),D
B	J,G;A	H,J;B D,(f);A J,8a;B G,16a;L ·gcasmFwdFn22872(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a4;Y	a2;a1:
B	m+0(FP),D
B D,(f);B J,8a;L ·gcasmFwdFn22859(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:B	G,H;a4:M	D,D;T	a5;R	D,D;Y	a6;a5:A	60a,I;K	I,$-1;d	a6;A	D,68a;A	D,J
A	l1+12(FP),G
A	64a,N;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	68a,D;a6:
A D,r0+16(FP)
X

TEXT ·Fn23180(SB),$48-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
B	32(D),O;A	80(D),c;F-16(c),P;A	P,80(D);A	J,P;A(P)(O*1),P;V$8,P;g	P,O;C(O),O;B	64(D),P;k	P,O;AG	a4;B	56(D),P;v$4,O;B(P)(O*1),Z;B	8(P)(O*1),H;B	Ty14(SB),O;k	Z,O;T	a3
B	D,m+0(FP)
A	N,l2+24(FP)
A	c,36a;B(H),O;V$-4,c;A$4,N;B	G,I;A	c,G;L	O
B	m+0(FP),O
K	40(O),$0;T	a2;M	D,D;T	a0;B	32(O),G;A	36a,H;F-4(H),J;A(J)(G*1),J
A	l2+24(FP),I
A	I,I;A	J,N;ROLL$16,J;R	N,J;q$-16711936,J;AM$8,J;ROLL$24,N;R	N,J;A	J,(G)(I*1);Y	a1;a0:A	36a,H;a1:A	H,80(O)
A D,r0+32(FP)
X
a2:R	D,D
A D,r0+32(FP)
X
a3:B	Z,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);AF	D,D

TEXT ·Fn23181(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;Y	a1;a0:A	I,G;A	O,J;a1:F	32(J),O;A(O)(H*1),c;K	c,$6;AG	a2;A	G,I;Y	a4;a2:C	c,c;A	G,I;B	c,G;A$1,P;AI	G,P;M$97,P;d	a4;F	20(J),c;A(H)(c*1),c;K	c,I;AG	a4;A	J,56a;A	O,60a;A	I,G;A$1,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn22937(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),O;M	D,D;T	a3;B	H,D;A	56a,J
A	l1+12(FP),I
A	l2+16(FP),N
B	O,H;Y	a4;a3:A	60a,c;A	D,(O)(c*1);B	H,D;A	56a,J
A	l1+12(FP),I
A	l2+16(FP),N
B	O,H;a4:F	48(J),O;A(O)(H*1),O;M	O,O;T	a0
X
a5:
X

TEXT ·Fn23212(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),G;F	72(J),H;A(H)(G*1),J;F	28(J),H;U(G)(H*1),H;AQ$5,H;AT	a0
B	D,m+0(FP)
B D,(f);A J,8a;L ·gcasmFwdFn22906(SB)
B	m+0(FP),G
K	40(G),$0;d	a1
X
a0:F	20(J),D;A(D)(G*1),D;F	144(D),H;A(H)(G*1),I;A	J,(G)(H*1);F	16(J),H;A	I,(G)(H*1);s$-128,D;AP(G)(D*1)
X
a1:
X

TEXT ·Fn23245(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);a0:B D,(f);A J,8a;L ·gcasmFwdFn22918(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G
A	l0+8(FP),J
F	17(J),H;U(G)(H*1),H;M$144,H;T	a0
A	l1+12(FP),D
F	16(D),H;A(G)(H*1),H;F	16(J),I;A	H,(G)(I*1);F	8(D),H;B(H)(G*1),H;F	8(J),N;B	H,(G)(N*1);A	D,H;B(G)(H*1),H;A	J,J;B	H,(G)(J*1);V$17,D;U(G)(D*1),D;AQ$5,D;AT	a1;AJ(G)(I*1),D;q$36863,D
A	l2+16(FP),H
AO	H,D;Aj	D,(G)(I*1);a1:
X
a2:
X

TEXT ·Fn23250(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	36(J),H;A(G)(H*1),H;A	H,I;U(I)(G*1),N;K	N,$3;AT	a1
B	D,m+0(FP)
A	J,l0+8(FP)
B	I,40a;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn23068(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a5;B	32(G),G;M	D,D;d	a0
A	l0+8(FP),H
F	24(H),J;A$0,(G)(J*1);Y	a3;a0:B	40a,H;U(H)(G*1),N
A	l0+8(FP),J
a1:F	24(J),H;A$0,(G)(H*1);M	N,N;T	a2;R	D,D;Y	a4;a2:A	J,H;R	D,D;a3:V$2,H;u$1,(G)(H*1);a4:
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn2368(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	56(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,48a;B	32(G),H;A	D,I;B$0,(H)(I*1);A$0,(H)(I*1);F	8(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	32(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	40(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:V$28,H;A$27976012,(G)(H*1);A	44a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn2371(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;V$-32,G;A	G,36a;A	G,80(D);B D,(f);L ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,G;F-12(G),I;A$9066992,(H)(I*1);F-16(G),I;A$8466894,(H)(I*1);V$-16,G;A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,I;V$-28,I;A$9066992,(H)(I*1);A	36a,G;A	G,I;A$8466881,(H)(I*1);A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B D,(f);L ·gcasmFwdFn9008(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:A	32a,D;A	D,80(G)
X

TEXT ·Fn23880(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	16(I),N;g	H,N;AV(N),N;M	N,N;AA	a0;F	8(I),D;A(D)(H*1),D;Y	a1;a0:
B	D,m+0(FP)
A$24,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),H;a1:M	D,D;d	a2;F	8(D),G;B(H)(G*1),J;INCQ	J;B	J,(H)(G*1);A	D,D;B(H)(D*1),G;w	G,G;T	a2;B	J,(H)(D*1);a2:
X
a3:
X

TEXT ·Fn23890(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	16(I),N;g	H,N;AV(N),N;M	N,N;AA	a0;V$8,I;A(I)(H*1),I;Y	a1;a0:
A	J,l0+8(FP)
A$8,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),N
A	l0+8(FP),J
A	D,I;B	N,H
B	m+0(FP),D
a1:M	I,I;d	a2;A	I,I;A(H)(I*1),G;M	G,G;d	a2;B	I,40a;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn23002(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G;B	40a,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn22976(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),D;B	40a,G;A$0,(D)(G*1);a2:
X
a3:
X

TEXT ·Fn23892(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	16(I),N;g	H,N;AV(N),N;M	N,N;AA	a0;F	8(I),G;A(G)(H*1),G;Y	a1;a0:A$8,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),I;A	D,G;B	I,H
B	m+0(FP),D
a1:M	G,G;d	a2;F	4(G),I;A(H)(I*1),N;F-1(N),O;A	O,(H)(I*1);K	N,$1;T	a2;A	G,G;B	G,40a;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn22976(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),D;B	40a,G;A$0,(D)(G*1);a2:
X
a3:
X

TEXT ·Fn23894(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	16(I),N;g	H,N;AV(N),N;M	N,N;AA	a0;V$8,I;A(I)(H*1),I;Y	a1;a0:
A	J,l0+8(FP)
R	G,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),N
A	l0+8(FP),J
A	D,I;B	N,H
B	m+0(FP),D
a1:M	I,I;d	a2;V$8,I;A(H)(I*1),G;M	G,G;d	a2;A	I,44a;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn23002(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G;A	44a,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn22976(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),D;A	44a,G;A$0,(D)(G*1);a2:
X
a3:
X

TEXT ·Fn23896(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	16(I),N;g	H,N;AV(N),N;M	N,N;AA	a0;V$8,I;A(I)(H*1),I;Y	a1;a0:
A	J,l0+8(FP)
A$16,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),N
A	l0+8(FP),J
A	D,I;B	N,H
B	m+0(FP),D
a1:M	I,I;d	a2;V$8,I;A(H)(I*1),G;M	G,G;d	a2;A	I,44a;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn23002(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G;A	44a,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn22976(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),D;A	44a,G;A$0,(D)(G*1);a2:
X
a3:
X

TEXT ·Fn23942(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,48a;V$-16,G;A	G,52a;A	G,80(D);V$8,J;B D,(f);A J,8a;L ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;M	D,D;d	a0;A	D,J
A	l0+8(FP),I
C	I,I;B	I,(H)(J*1);F	8(D),H;Y	a1;a0:A	52a,N;A	N,I
A	l0+8(FP),O
A	O,(H)(I*1);B	G,D;A$7,J;A$8402368,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn22847(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;B	H,G;R	H,H;a1:A	48a,J;A	J,80(G);A	H,D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn23969(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A(I)(H*1),I;F	16(I),N;AJ(H)(N*1),N;q$4031,N;K	N,$2561;T	a0;F	19(I),N;U(H)(N*1),N;K	N,$112;T	a0
B	D,m+0(FP)
A	I,44a;F	4(J),N;A(N)(H*1),N;V$8,N;A	I,I;A(I)(H*1),J;A(N)(H*1),H;A	H,40a;A$8636349,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn37990(SB);C 16a,D;M	D,D;T	a0
B	m+0(FP),D
B	32(D),D;A	44a,G;V$8,G;A(G)(D*1),G;M	G,G;d	a0;A	G,G;A	40a,H;A	H,(D)(G*1);a0:
X

TEXT ·Fn24009(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	24(J),I;A(I)(H*1),I;K	I,$3;T	a0;R	J,J;Y	a3;a0:F	56(J),N;A(N)(H*1),N;M	N,N;d	a1;F	8(N),J;B(J)(H*1),J;Y	a3;a1:K	I,$5;AA	a2;F	52(J),I;A(I)(H*1),I;V$8,I;A(I)(H*1),I;V$24,I;B(I)(H*1),J;Y	a3;a2:
B	D,m+0(FP)
A	G,l1+12(FP)
F	48(J),I;A(I)(H*1),J;R	G,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn22902(SB);B 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;B	32(H),H
A	l1+12(FP),G
B	D,J;a3:A	G,G;B	J,(H)(G*1);R	D,D
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn24073(SB),$64-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B l3+24(FP),I
A	80(D),O;A	96(D),c;A	O,P;s	c,O;K	O,$65536;AA	a0;L Hp12(SB);Y	a7;a0:B	32(D),O;F-32(P),c;A	c,80(D);F	40(G),c;A(O)(c*1),c;F	16(c),P;g	P,O;C(O),O;B	64(D),P;k	P,O;AG	a6;B	56(D),P;v$4,O;B(P)(O*1),Z;B	8(P)(O*1),H;B	Ty14(SB),O;k	Z,O;T	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),O;A	c,G;y$-24;L	O;y$24
B	m+0(FP),O
K	40(O),$0;T	a2;M	D,D;d	a1;B	32(O),G
A	l1+12(FP),H
V$8,H;A$0,(G)(H*1);Y	a4;a1:B	O,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn24081(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+32(FP)
X
a3:B	H,O;a4:V$32,80(O)
A D,r0+32(FP)
X
a5:B	Z,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn24304(SB),$88-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),H;F-16(H),c;B	32(D),P;A	c,80(D);M	G,G;A$0,c;r	J,c;M	c,c;T	a0;A	O,G;A$0,(P)(G*1);A$43,G;Y	a1;a0:
B	D,m+0(FP)
A	H,76a;F-4(H),c;A	J,(P)(c*1);F-8(H),c;A	G,(P)(c*1);V$-8,H;A	N,J;A	I,G;A$16105,N;A	H,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn24289(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a2;A	D,G;B	H,D;A	76a,H;a1:A	H,80(D);A	G,D
A D,r0+32(FP)
X
a2:R	D,D
A D,r0+32(FP)
X

TEXT ·Fn24305(SB),$40-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),c;A	96(D),P;A	c,Z;s	P,c;K	c,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),c;F-32(Z),P;A	P,80(D);F	4(J),P;A(P)(c*1),P;M	P,P;d	a1;A	J,Z;A	P,Q;A(Q)(c*1),Q;V$36,Q;g	c,Q;C(Q),Q;B	64(D),S;A(Z)(c*1),c;k	S,Q;AG	a4;B	56(D),Z;v$4,Q;B(Z)(Q*1),S;B	8(Z)(Q*1),H;B	Ty12(SB),J;k	S,J;T	a3
B	D,m+0(FP)
B(H),Z;A	P,J;A	I,O;A	N,I;A	G,N;A	c,G;L	Z
B	m+0(FP),c
K	40(c),$0;d	a2;R	D,D
A D,r0+24(FP)
X
a1:A	I,G;A$0,(c)(G*1);B	D,c;A$56,D;a2:V$32,80(c)
A D,r0+24(FP)
X
a3:B	S,D;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn24307(SB),$40-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),P;A	96(D),Z;A	P,Q;s	Z,P;K	P,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),P;F-32(Q),Z;A	Z,80(D);F	4(J),Z;A(Z)(P*1),Z;M	Z,Z;d	a1;A	J,Q;A	Z,S;A(S)(P*1),S;V$32,S;g	P,S;C(S),S;B	64(D),W;A(Q)(P*1),P;k	W,S;AG	a4;B	56(D),Q;v$4,S;B(Q)(S*1),W;B	8(Q)(S*1),H;B	Ty15(SB),J;k	W,J;T	a3
B	D,m+0(FP)
B(H),Q;A	Z,J;R	O,O;A	I,c;A	N,I;A	G,N;A	P,G;L	Q
B	m+0(FP),P
K	40(P),$0;d	a2;R	D,D
A D,r0+24(FP)
X
a1:A	I,G;A$0,(P)(G*1);B	D,P;A$55,D;a2:V$32,80(P)
A D,r0+24(FP)
X
a3:B	W,D;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn24320(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a1;K	G,$1;AU	a0;B	32(D),H;F(J)(G*4),G;F	192(G),G;A	G,G;A(G)(H*1),G;M	G,G;T	a3;R	D,D;Y	a2;a0:R	D,D;Y	a2;a1:R	D,D;a2:
A D,r0+16(FP)
X
a3:A	G,J;A(J)(H*1),J;V$4,J;A(J)(H*1),J;A	J,I;q$10,J;K	J,$2;Af	BL;U	BL,J;d	a5;AQ$0,I;AT	a4;V$4,G;A(G)(H*1),G;M	G,G;T	a3;A	J,D;Y	a2;a4:A	J,D;Y	a2;a5:A	J,D;Y	a2

TEXT ·Fn24322(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),c;F-16(c),P;B	32(D),Z;A	P,80(D);M	J,J;T	a0;A$48,G;Y	a1;a0:F-4(c),P;A$0,(Z)(P*1);A	J,Q;A(Z)(Q*1),Q;V$52,Q;g	Q,Z;C(Z),Z;B	64(D),Q;k	Q,Z;AG	a4;B	56(D),Q;v$4,Z;B(Q)(Z*1),S;B	8(Q)(Z*1),H;B	Ty12(SB),Z;k	S,Z;T	a3
B	D,m+0(FP)
A	N,l2+16(FP)
A	c,32a;A	P,36a;B(H),P;V$-4,c;A$8,N;A	I,O;A	c,I;L	P
B	m+0(FP),c
K	40(c),$0;T	a2;B	32(c),G;A	36a,H;A(G)(H*1),H
A	l2+16(FP),J
A	J,J;g	J,G;M	H,H;Aa(G);A	D,G;B	c,D;A	32a,c;a1:A	c,80(D);A	G,D
A D,r0+24(FP)
X
a2:R	D,D
A D,r0+24(FP)
X
a3:B	S,D;B	Z,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);AF	D,D

TEXT ·Fn24334(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),O;A	96(D),c;A	O,P;s	c,P;B	32(D),c;K	P,$65536;AA	a0;L Hp12(SB);Y	a6;a0:F-16(O),P;A	P,80(D);M	J,J;d	a2;A	J,P;A(P)(c*1),P;V$52,P;g	P,c;C(c),c;B	64(D),P;k	P,c;AG	a5;B	56(D),P;v$4,c;B(P)(c*1),Z;B	8(P)(c*1),H;B	Ty12(SB),c;k	Z,c;T	a4
B	D,m+0(FP)
A	O,36a;B(H),c;V$-4,O;A$3,N;R	I,I;L	c
B	m+0(FP),c
K	40(c),$0;T	a1;B	32(c),G;A	36a,H;F-4(H),J;A(J)(G*1),G;M	D,D;A$-1,J;r	J,G;Y	a3;a1:R	D,D
A D,r0+16(FP)
X
a2:A	O,H;B	D,c;A$-1,G;a3:A	H,80(c);A	G,D
A D,r0+16(FP)
X
a4:B	Z,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn2434(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	56(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,48a;B	32(G),H;A	D,I;B$0,(H)(I*1);A$0,(H)(I*1);F	8(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	32(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	40(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:V$28,H;A$27976228,(G)(H*1);A	44a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn24341(SB),$40-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
n	AL,(D);K	G,$1;AU	a3;B	32(D),P;M	J,J;d	a0;F	16(J),Z;A(Z)(P*1),Z;M	Z,Z;d	a0;F(Z)(G*4),Z;F	208(Z),Z;A	Z,Z;A(P)(Z*1),Z;M	Z,Z;T	a1;a0:A	c,G;A$0,(P)(G*1);A$2,D;Y	a4;a1:B	64(D),P;C	Z,Z;k	P,Z;AG	a6;B	56(D),P;v$4,Z;B(P)(Z*1),Q;B	8(P)(Z*1),H;B	Ty15(SB),P;k	Q,P;T	a5
B	D,m+0(FP)
B(H),P;L	P
B	m+0(FP),P
K	40(P),$0;d	a2;R	D,D
A D,r0+32(FP)
X
a2:
A D,r0+32(FP)
X
a3:A$43,D;a4:
A D,r0+32(FP)
X
a5:B	Q,D;B	P,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);AF	D,D

TEXT ·Fn24401(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a2;B	32(D),D;M	G,G;d	a1;K	G,$1;d	a0;K	G,$2;T	a2;F	192(J),G;A(G)(D*1),G;M	G,G;T	a4;R	G,G;Y	a3;a0:F	440(J),G;AO$4,(D)(G*1)
X
a1:F	440(J),G;q$-5,(D)(G*1)
X
a2:
X
a3:M	G,G;T	a2;F	440(J),G;AO$4,(D)(G*1);Y	a2;a4:A	G,H;A(H)(D*1),H;V$4,H;A(H)(D*1),H;M$7,H;T	a5;V$4,G;A(G)(D*1),G;M	G,G;T	a4;a5:q$4,H;AM$2,H;A	H,G;Y	a3

TEXT ·Fn24453(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a9;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	8(J),N;A(I)(N*1),N;A(N)(I*1),N;M	N,N;T	a1;A$1,N;Y	a2;a1:F	8(N),O;A(O)(I*1),O;V$12,N;A(I)(N*1),N;K	N,O;SETLS	DIB;U	DIB,N;a2:M	N,N;T	a3;A$1,G;Y	a5;a3:F	4(J),N;A(N)(I*1),J;M	J,J;T	a4;R	G,G;Y	a5;a4:A	J,N;A(N)(I*1),N;V$28,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a8;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty0(SB),I;k	O,I;T	a7
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a6;A	D,G;B	I,D;a5:V$32,80(D);A	G,D
A D,r0+16(FP)
X
a6:R	D,D
A D,r0+16(FP)
X
a7:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);a9:AF	D,D;Y	a9

TEXT ·Fn24469(SB),$72-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
B	32(D),H;A	80(D),P;F-16(P),Z;A	Z,80(D);V$8,c;A(H)(c*1),J;F	148(J),c;A(H)(c*1),H;K	H,N;d	a0;A$-902,J;Y	a1;a0:
B	D,m+0(FP)
A	P,60a;V$80,J;F-4(P),H;A	I,G;A	O,N;A	H,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn24281(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;A$0,G;A$-902,J;r	J,G;K	D,$81;A$0,J;r	G,J;B	H,D;A	60a,P;a1:A	P,80(D);A	J,D
A D,r0+32(FP)
X
a2:R	D,D
A D,r0+32(FP)
X

TEXT ·Fn24590(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),I;A	I,72a;F-16(I),H;F-5(I),P;g	32(D),P;A	H,80(D);u$0,(P);F-5(I),H;A	H,76a;F-4(I),c;A	H,I;R	O,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn24591(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a0
A	l3+20(FP),O
M	O,O;d	a1;M	D,D;T	a1;B	H,D
A	l0+8(FP),J
A$129,G;A	76a,N;R	I,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn25019(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+24(FP)
X
a1:A	72a,G;A	G,80(H)
A D,r0+24(FP)
X

TEXT ·Fn24597(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),I;F	56(J),N;B	·_consts+944(SB),O;g	I,O;C(O),O;B	64(D),c;A(N)(I*1),I;k	c,O;AG	a9;B	56(D),N;v$4,O;B(O)(N*1),c;B	8(O)(N*1),H;B	Ty2(SB),N;k	c,N;T	a8
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	I,J;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),I
A	l0+8(FP),N
F	60(N),O;B	·_consts+944(SB),c;g	I,c;C(c),c;B	64(D),P;A(O)(I*1),J;k	P,c;AG	a7;B	56(D),I;v$4,c;B(c)(I*1),O;B	8(c)(I*1),H;B	Ty2(SB),I;k	O,I;T	a6;B(H),G;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),I
A	l0+8(FP),N
F	64(N),O;B	·_consts+944(SB),c;g	I,c;C(c),c;B	64(D),P;A(O)(I*1),J;k	P,c;AG	a5;B	56(D),I;v$4,c;B(c)(I*1),O;B	8(c)(I*1),H;B	Ty2(SB),I;k	O,I;T	a4;B(H),G;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn24504(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
V$28,J;B D,(f);A J,8a;L ·gcasmFwdFn24504(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),I;g	·_consts+944(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a3;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),J;k	O,J;T	a2;B(H),G
A	l0+8(FP),J
y$-16;L	G;y$16
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:
X
a2:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);a4:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:B	c,D;B	N,J;B	Ty1(SB),G;L	Tsig(SB);a9:L	Tbnd(SB);AF	D,D

TEXT ·Fn24646(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;F	116(J),N;A(N)(I*1),O;M	O,O;d	a0
A	J,l0+8(FP)
A	N,36a;R	G,G;R	H,H;Y	a5;a0:F	112(J),N;B	·_consts+944(SB),O;g	I,O;C(O),O;B	64(D),c;A(I)(N*1),J;k	c,O;AG	a3;B	56(D),I;v$4,O;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a2;A	N,36a;B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),D;A	36a,G;B$0,(D)(G*1)
X
a1:
X
a2:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);a4:A	32a,G;V$4,G
A	l0+8(FP),J
A	N,H;A	O,N;a5:F	112(J),O;A(I)(O*1),O;V	G,O;A	O,O;B	·_consts+944(SB),c;g	I,c;C(c),c;B	64(D),P;A(O)(I*1),I;k	P,c;AG	a7;B	56(D),O;v$4,c;B(c)(O*1),P;B	8(c)(O*1),O;B	Ty2(SB),c;k	P,c;T	a6;A	G,32a;A	H,28a;B(O),G;A	I,J;B	O,H;L	G
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I;A	28a,N;AH	N;A	36a,O;A(O)(I*1),c;K	c,N;AU	a4
A	l0+8(FP),J
Y	a0;a6:B	P,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);AF	D,D

TEXT ·Fn24664(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,I;A(I)(H*1),J;M	J,J;d	a2;A$0,(H)(I*1);F	20(J),I;A(I)(H*1),N;M	N,N;d	a0;F-1(N),O;A	O,(H)(I*1);K	N,$1;T	a2;a0:
B	D,m+0(FP)
A	J,44a;F	28(J),I;A(I)(H*1),G;V$36,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn25406(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I;g	·_consts+944(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a4;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),J;k	O,J;T	a3;B(H),G;A	44a,J;y$-16;L	G;y$16
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:
X
a3:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);AF	D,D

TEXT ·Fn24688(SB),$0-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
B	32(D),H;K	N,$1;T	a0;A$80,D;Y	a1;a0:K	N,$2;T	a2;A$64,D;a1:F(J)(D*1),I;A	I,I;B(H)(I*1),I;g	I,G;a2:w	G,G;AA	a3;A$1,D;Y	a5;a3:F	64(J),I;B(H)(I*1),I;k	I,G;AA	a4;A$1,D;Y	a5;a4:V$80,J;B	G,(H)(J*1);R	D,D;a5:
A D,r0+32(FP)
X

TEXT ·Fn24689(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;F	64(I),O;B(O)(H*1),O;F	80(I),c;B(c)(H*1),c;AD	c,O;M	N,N;d	a1;M	O,O;T	a0;R	D,D
A D,r0+24(FP)
X
a0:V$16,I;A(H)(I*1),H;F(H)(c*1),G;K	N,O;Ay	O,N;A	N,52a;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	52a,D
A D,r0+24(FP)
X
a1:A$-2,D
A D,r0+24(FP)
X

TEXT ·Fn24690(SB),$88-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
B	32(D),H;F	36(J),I;A(I)(H*1),O;w	G,G;T	a0;M	N,N;d	a2;a0:M	O,O;T	a3
B	G,l1+16(FP)
A	N,l2+24(FP)
A	I,76a;F	16(J),I;A(I)(H*1),J;A$9137603,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn37934(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;B	32(H),I;A	76a,O;A	D,(I)(O*1);M	D,D;d	a1
B	l1+16(FP),G
A	l2+24(FP),N
A	D,O;B	H,D;Y	a3;a1:A$1,D
A D,r0+32(FP)
X
a2:M	O,O;d	a6;a3:A	O,J;B D,(f);A J,8a;B G,16a;A N,24a;L ·gcasmFwdFn37947(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a5;a4:R	D,D
A D,r0+32(FP)
X
a5:M	D,D;A$0,D;A$2,G;r	G,D
A D,r0+32(FP)
X
a6:R	D,D
A D,r0+32(FP)
X

TEXT ·Fn24691(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	36(J),N;A(N)(I*1),O;M	O,O;d	a1
A	J,l0+8(FP)
A	N,52a;A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn37923(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),I;A	52a,N;A$0,(I)(N*1)
A	l0+8(FP),J
a1:F	16(J),N;B	·_consts+944(SB),O;g	I,O;C(O),O;B	64(D),c;A(N)(I*1),J;k	c,O;AG	a4;B	56(D),I;v$4,O;B(I)(O*1),c;B	8(I)(O*1),H;B	Ty2(SB),I;k	c,I;T	a3;A	N,52a;B(H),G;y$-24;L	G;y$24
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),D;A	52a,H;A$0,(D)(H*1);V$32,80(G)
X
a2:
X
a3:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:Y	a5

TEXT ·Fn24697(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a3;B	32(D),H;F	12(J),I;A(I)(H*1),N;AQ$0,N;AN	a2;F	44(J),O;A(H)(O*1),O;K	G,O;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,36a;A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn25070(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	36a,G;A(H)(G*1),N
A	l0+8(FP),J
A	G,I
A	l1+12(FP),G
a0:q$-2,N;A	N,(H)(I*1);Y	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:V$44,J;A	G,(H)(J*1);R	D,D
A D,r0+16(FP)
X
a3:A$43,D
A D,r0+16(FP)
X

TEXT ·Fn24726(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),O;A	O,60a;F-16(O),c;A	c,80(D);F-4(O),c;A	c,68a;u$0,(H)(c*1);F-8(O),c;A	c,64a;A	J,(H)(c*1);F-8(O),J;A	N,I;A	G,N;A$16282,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn24723(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;A	68a,H;U(G)(H*1),I;M	I,I;T	a0;R	H,H;Y	a3;a0:A	64a,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn25153(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:B	32(G),H;A	68a,J;g	J,H;AK(H),H;B	G,D;a3:A	60a,G;A	G,80(D);A	H,D
A D,r0+24(FP)
X

TEXT ·Fn24727(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;A	I,60a;F-16(I),O;A	O,80(D);F-1(I),O;u	BL,(H)(O*1);A	G,O;A(H)(O*1),J;F-1(I),G;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn25394(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a0;R	D,D;Y	a1;a0:B	32(H),G
A	l1+12(FP),J
V$4,J;K	D,$100;A$1,I;A$2,N;Am	N,I;u	SIB,(G)(J*1);A$1,D;a1:A	60a,G;A	G,80(H)
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn24806(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	1128(J),G;B$0,(D)(G*1);F	1240(J),G;B$0,(D)(G*1);F	1136(J),G;B$0,(D)(G*1);F	1232(J),G;B$0,(D)(G*1);F	1560(J),G;A$0,(D)(G*1);F	1584(J),G;B$0,(D)(G*1);F	1336(J),G;B$0,(D)(G*1);F	1592(J),G;B$0,(D)(G*1);F	1564(J),G;U(D)(G*1),H;q$249,H;u	DL,(D)(G*1)
X

TEXT ·Fn24820(SB),$72-32
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	G,G;d	a0;B	32(D),H;Y	a3;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,l2+16(FP)
A	80(D),G;A	G,40a;F-32(G),H;A	H,44a;A	H,80(D);V$-16,G;A$26781864,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn37733(SB);C 16a,D;M	D,D;T	a1
B	m+0(FP),G
B	32(G),G;B	G,56a;A	40a,H;F-16(H),I;V$-8,H;A(H)(G*1),D;B(I)(G*1),G;B	G,48a;A$1000,J;A D,(f);A J,4a;L Hp283(SB);C 8a,D
B	m+0(FP),G
A	40a,N;B	56a,H;B	48a,I;Y	a2;a1:
B	m+0(FP),D
A	44a,J;B D,(f);A J,8a;L ·gcasmFwdFn37732(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	44a,I;A	I,I;A	40a,N;F-24(N),O;B(I)(H*1),I;A(O)(H*1),D;a2:
A	l0+8(FP),O
F	1096(O),c;F	1104(O),P;A	D,(H)(P*1);A	c,P;B	I,(H)(P*1);A	N,80(G);A	O,J
A	l2+16(FP),N
A	c,G;a3:K	N,$1;T	a4;A$1360,D;Y	a5;a4:K	N,$2;T	a9;A$1368,D;a5:F	1112(J),I;A	G,N;B(H)(N*1),N;A	I,I;AD(H)(I*1),N;B$9223372036853,I;k	I,N;AA	a6;B$9223372036854775807,G;Y	a8;a6:B$-9223372036853,I;k	I,N;Ag	a7;B$-9223372036854775808,G;Y	a8;a7:V$8,G;g	H,G;C(G),G;F	1120(J),I;g	H,I;C(I),I;Az$1000000,N,N;g	N,G;AD	I,G;a8:F(D)(J*1),I;A	I,I;AD(H)(I*1),G;B	G,D;A$1000,J;B D,(f);B J,8a;L ·gcasmH285(SB);B 16a,D;Y	aa;a9:R	D,D;aa:
B D,r0+24(FP)
X

TEXT ·Fn24831(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;A	J,H;A$0,(D)(H*1);A	G,H;B(H)(D*1),H;F	16(J),I;B	H,(D)(I*1);V$8,G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1);F	80(J),G;U(G)(D*1),H;AO$2,H;u	DL,(D)(G*1);F	32(J),H;F	44(J),I;A$65536,(D)(I*1);F	40(J),I;A$0,(D)(I*1);A	H,H;B$0,(D)(H*1);F	48(J),H;F	60(J),I;A$65536,(D)(I*1);V$56,J;A$0,(D)(J*1);A	H,H;B$0,(D)(H*1);U(G)(D*1),H;AO$1,H;u	DL,(D)(G*1)
X

TEXT ·Fn24893(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),G;A	96(D),H;A	G,I;s	H,G;K	G,$65536;AA	a0;L Hp12(SB);Y	a7;a0:
B	D,m+0(FP)
A	N,l2+16(FP)
F-32(I),G;A	G,80(D);A	N,J;B D,(f);A J,8a;L ·gcasmFwdFn24838(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l2+16(FP),J
V$108,J;B D,(f);A J,8a;L ·gcasmFwdFn25153(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I
A	l2+16(FP),N
F	124(N),O;B	·_consts+944(SB),c;g	I,c;C(c),c;B	64(D),P;A(I)(O*1),J;k	P,c;AG	a6;B	56(D),I;v$4,c;B(c)(I*1),P;B	8(c)(I*1),H;B	Ty2(SB),I;k	P,I;T	a5;A	O,44a;B(H),G;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I;A	44a,N;A$0,(I)(N*1);B	·_consts+944(SB),N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a4;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),J;k	O,J;T	a3;B(H),G
A	l2+16(FP),J
y$-16;L	G;y$16
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:V$32,80(G)
X
a3:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:B	P,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:Y	a7

TEXT ·Fn24929(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a9;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	4(J),N;A	J,O;A(O)(I*1),O;V$8,O;g	I,O;C(O),O;B	64(D),c;A(N)(I*1),I;k	c,O;AG	a8;B	56(D),c;v$4,O;B(O)(c*1),P;B	8(O)(c*1),H;B	Ty6(SB),O;k	P,O;T	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,28a;B(H),N;A	G,J;A	I,G;L	N
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I;B	·_consts+944(SB),N;g	I,N;C(N),N;B	64(D),O;A	28a,c;A(c)(I*1),J;k	O,N;AG	a6;B	56(D),I;v$4,N;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;k	O,I;T	a5;B(H),G;L	G
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I;g	·_consts+944(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a4;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),J;k	O,J;T	a3;B(H),G
A	l0+8(FP),J
L	G
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:V$32,80(G)
X
a3:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);a9:AF	D,D;Y	a9

TEXT ·Fn24964(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	72(J),I;U(H)(I*1),I;AQ$0,I;AN	a0;R	H,H;Y	a6;a0:F	16(J),I;B(H)(I*1),I;w	I,I;T	a1;R	H,H;Y	a6;a1:F	56(J),I;A	G,N;B(H)(N*1),N;A	I,I;AD(H)(I*1),N;B$9223372036853,I;k	I,N;AA	a2;B$9223372036854775807,G;Y	a4;a2:B$-9223372036853,I;k	I,N;Ag	a3;B$-9223372036854775808,G;Y	a4;a3:V$8,G;g	H,G;C(G),G;F	64(J),I;g	H,I;C(I),I;Az$1000000,N,N;g	N,G;AD	I,G;a4:F	32(J),I;B(I)(H*1),I;V$48,J;g(H)(J*1),G;k	I,G;AY	a5;R	H,H;Y	a6;a5:AD	G,I;Ah	999(I),G;l$1,G;B$-9002011107970261188,D;MULQ	G;l$8,H;a6:B	H,D
B D,r0+16(FP)
X

TEXT ·Fn24974(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	277(J),H;U(H)(G*1),H;AQ$1,H;AN	a0;R	D,D;Y	a6;a0:F	1224(J),H;U(H)(G*1),H;AQ$0,H;AN	a1;R	D,D;Y	a6;a1:F	199(J),H;U(H)(G*1),H;AQ$1,H;AN	a2;A$1,D;Y	a6;a2:F	279(J),H;U(H)(G*1),H;AQ$2,H;AN	a5;F	212(J),H;A	H,H;A(H)(G*1),H;M	H,H;T	a3;A$1,G;Y	a4;a3:F	8(H),I;A(I)(G*1),I;V$12,H;A(G)(H*1),G;K	G,I;SETLS	CL;U	CL,G;a4:M	G,G;T	a5;A$1,D;Y	a6;a5:
B	D,m+0(FP)
B D,(f);A J,8a;L ·gcasmFwdFn25144(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a7;a6:
A D,r0+16(FP)
X
a7:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn24981(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	16(J),H;g	32(D),H;A(H),J;A$8746218,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn25192(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;d	a2;B	32(H),G
A	l0+8(FP),H
F	2144(H),J;A(J)(G*1),I;M	I,I;T	a0;A$1,(G)(J*1);a0:V$2148,H;A(H)(G*1),J;M	J,J;T	a1;A$1,(G)(H*1);a1:
A	l1+12(FP),H
A	H,H;u$1,(G)(H*1);F	16(D),H;A$-1,(G)(H*1);R	D,D
A D,r0+16(FP)
X
a2:A$2,D
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn24992(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	8(J),I;A$0,(H)(I*1);F	12(J),I;A(H)(I*1),O;M	O,O;d	a0;A	J,O;A(H)(O*1),O;R	G,G;Y	a4;a0:R	G,G;a1:M	G,G;d	a2;F	4(J),I;A(I)(H*1),J;A	G,N;R	G,G;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);a2:
X
a3:V$4,O;A	c,G;a4:A	O,c;A$-1,(H)(c*1);F	1(G),c;A(I)(H*1),P;K	P,c;AU	a3;A	P,G;Y	a1

TEXT ·Fn24999(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(J),I;A(I)(H*1),I;M	I,I;d	a0;A	J,N;A(H)(N*1),N;R	D,D;Y	a3;a0:R	D,D;a1:
A D,r0+16(FP)
X
a2:V$4,N;A	O,D;a3:A	N,O;A(H)(O*1),O;K	O,G;T	a4;F	4(J),O;A(O)(H*1),O;V	D,O;A	O,O;U(H)(O*1),O;AQ$0,O;AT	a5;a4:F	1(D),O;K	I,O;T	a2;Y	a0;a5:A$1,D;Y	a1

TEXT ·Fn25000(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(J),I;A(I)(H*1),I;M	I,I;d	a0;A	J,N;A(H)(N*1),N;R	D,D;Y	a2;a0:R	D,D
A D,r0+16(FP)
X
a1:V$4,N;A	O,D;a2:A	N,O;A(H)(O*1),O;K	O,G;T	a3;F	4(J),O;A(O)(H*1),O;V	D,O;A	O,O;U(H)(O*1),O;AQ$1,O;AT	a4;a3:F	1(D),O;K	I,O;T	a1;Y	a0;a4:A$1,D
A D,r0+16(FP)
X

TEXT ·Fn25027(SB),$40-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
A	80(D),P;A	96(D),Z;A	P,Q;s	Z,P;K	P,$65536;AA	a0;L Hp12(SB);Y	a6;a0:B	32(D),P;F-32(Q),Z;A	Z,80(D);A	c,Z;u$0,(P)(Z*1);A	O,Z;A$0,(P)(Z*1);M	G,G;T	a1;A$26,G;Y	a2;a1:A	G,Z;A(P)(Z*1),Z;V$8,Z;g	Z,P;C(P),P;B	64(D),Z;k	Z,P;AG	a5;B	56(D),Z;v$4,P;B(Z)(P*1),Q;B	8(Z)(P*1),H;B	Ty15(SB),P;k	Q,P;T	a4
B	D,m+0(FP)
B(H),P;L	P
B	m+0(FP),P
K	40(P),$0;T	a3;A	D,G;B	P,D;a2:V$32,80(D);A	G,D
A D,r0+32(FP)
X
a3:R	D,D
A D,r0+32(FP)
X
a4:B	Q,D;B	P,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn25056(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
B	32(D),H;V$8,G;A(G)(H*1),G;F	24(G),J;A(H)(J*1),J;M	J,J;d	a0;A$26,D;Y	a6;a0:w	N,N;Al	a2;A$4294967295,J;k	N,J;AG	a1;A$-1,J;Y	a3;a1:K	N,$-1;A$-1,J;Ac	N,J;Y	a3;a2:R	J,J;a3:M	J,J;d	a5;F	20(G),I;A(I)(H*1),N;K	J,N;AG	a4;A$26,D;Y	a6;a4:s	J,N;A	N,(H)(I*1);V$16,G;V	J,(H)(G*1);a5:R	D,D;a6:
A D,r0+24(FP)
X

TEXT ·Fn25067(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),I;g	·_consts+952(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),G;A$8,J;L	G
B	m+0(FP),G
K	40(G),$0;T	a2;M	D,D;d	a1;B	32(G),G;A	D,H
A	l1+12(FP),J
A	J,(G)(H*1);F	4(D),H;A$0,(G)(H*1)
A	l0+8(FP),H
M	H,H;d	a0;A	H,J;Y	a5;a0:
A D,r0+16(FP)
X
a1:R	D,D;Y	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:
A D,r0+16(FP)
X
a4:A	I,H;a5:V$4,H;A(G)(H*1),I;M	I,I;T	a4;A	D,(G)(H*1);A	J,D;Y	a3;a6:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);AF	D,D

TEXT ·Fn25145(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;F	16(J),P;A(P)(H*1),P;V$457,P;g	P,H;AK(H),H;A	O,c;A	I,O;A	N,I;A	G,N;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·Fn24341(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;M	D,D;d	a0;K	D,$81;T	a2
A	l4+24(FP),H
A	H,H;A$0,(G)(H*1);R	D,D
A D,r0+32(FP)
X
a0:
A	l4+24(FP),H
A	H,H;A(H)(G*1),H;M	H,H;T	a1;R	D,D;Y	a2;a1:
A	l0+8(FP),J
V$2296,J;A	H,H;g	H,(G)(J*1);R	D,D;a2:
A D,r0+32(FP)
X
a3:R	D,D
A D,r0+32(FP)
X

TEXT ·Fn25172(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a0;B	32(D),H;A	G,I;q$-256,G;Y	a2;a0:R	D,D;a1:
A D,r0+16(FP)
X
a2:F	40(J),N;A(N)(H*1),N;K	N,G;d	a4;AU	a3;A	J,J;A(H)(J*1),J;M	J,J;T	a2;R	D,D;Y	a1;a3:R	D,D;Y	a1;a4:A	I,N;AM$3,I;q$24,I;F(J)(I*1),J;F	8(J),J;A	J,J;B(H)(J*1),D;A	N,G;l	G,D;q$1,D;Y	a1

TEXT ·Fn25223(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B D,(f);L ·gcasmFwdFn17984(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a1;M	D,D;d	a3;A	D,68a;A	D,J;B	G,D;A$24236668,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17991(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;T	a0;B	H,D;A	68a,J;B D,(f);A J,8a;L ·gcasmFwdFn17985(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;A$2,D
A D,r0+24(FP)
X
a0:B	H,D;A	68a,J
A	l1+12(FP),G
A	l2+16(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17992(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,64a;B	H,D;A	68a,J
A	l0+8(FP),G
R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17994(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,60a;B	H,D;A	68a,J;B D,(f);A J,8a;L ·gcasmFwdFn17985(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:A	60a,G;M	G,G;A$43,D;A$0,G;r	G,D;A	64a,G;M	G,G;A$43,G;r	D,G;A	G,D
A D,r0+24(FP)
X
a3:A$27,D
A D,r0+24(FP)
X

TEXT ·Fn25243(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(G),I;B(I)(H*1),I;w	I,I;T	a0;F	16(G),I;A(H)(I*1),I;M	I,I;d	a6;a0:F	8(G),I;A	J,N;B(H)(N*1),N;A	I,I;AD(H)(I*1),N;B$9223372036854774,I;k	I,N;AA	a1;B$9223372036854775807,D;Y	a3;a1:B$-9223372036854774,I;k	I,N;Ag	a2;B$-9223372036854775808,D;Y	a3;a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,32a;B	N,24a;F	8(J),I;A(H)(I*1),D;V$16,G;s(H)(G*1),D;A$1000,J;A D,(f);A J,4a;L Hp283(SB);C 8a,D;B	24a,G;Az$1000,G,G;C	D,H;g	H,G;B	32a,H
A	l0+8(FP),J
B	G,D
A	l1+12(FP),G
a3:A	G,I;A(H)(I*1),I;F	24(J),N;B(N)(H*1),N;M	I,I;Af	SIB;U	SIB,G;v	G,D;k	N,D;Ag	a5;F	16(J),G;B(H)(G*1),J;k	J,D;AA	a4;B	D,(H)(G*1);a4:R	D,D
A D,r0+16(FP)
X
a5:A$1,D
A D,r0+16(FP)
X
a6:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn25251(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;s	H,G;K	G,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),G;F-32(I),H;A	H,80(D);F	28(J),H;A(H)(G*1),I;F-1(I),N;A	N,(G)(H*1);K	I,$1;T	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	J,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn24373(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),I;g	·_consts+944(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a4;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),J;k	O,J;T	a3;B(H),G
A	l0+8(FP),J
y$-16;L	G;y$16
B	m+0(FP),G
K	40(G),$0;T	a2;B	G,D;a1:V$32,80(D)
X
a2:
X
a3:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:Y	a5

TEXT ·Fn25274(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:
B	D,m+0(FP)
A	N,l2+16(FP)
B	32(D),I;F-32(c),O;A	O,80(D);F	4(N),O;A(O)(I*1),J;M	J,J;d	a1;B D,(f);A J,8a;L ·gcasmFwdFn19852(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),I
A	l2+16(FP),N
a1:A	N,O;B	·_consts+944(SB),c;g	I,c;C(c),c;B	64(D),P;A(O)(I*1),J;k	P,c;AG	a6;B	56(D),I;v$4,c;B(c)(I*1),O;B	8(c)(I*1),H;B	Ty2(SB),I;k	O,I;T	a5;B(H),G;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),I;g	·_consts+944(SB),I;C(I),I;B	64(D),N;k	N,I;AG	a4;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),J;k	O,J;T	a3;B(H),G
A	l2+16(FP),J
y$-16;L	G;y$16
B	m+0(FP),G
K	40(G),$0;T	a2;V$32,80(G)
X
a2:
X
a3:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:Y	a7

TEXT ·Fn25294(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;F	40(J),I;F-2(G),O;A(I)(H*1),I;K	O,$6;AY	a1;K	G,$2;d	a0;K	G,$8;T	a2;F	24(J),G;A(H)(G*1),D
A D,r0+24(FP)
X
a0:F	8(I),G;A(G)(H*1),G;V$124,G;U(H)(G*1),D;q$1,D
A D,r0+24(FP)
X
a1:K	G,$9;d	a4;V$-11,G;K	G,$1;AU	a2;A$1,D;Y	a3;a2:R	D,D;a3:
A D,r0+24(FP)
X
a4:F	24(J),G;A	N,(H)(G*1);A$1,D
A D,r0+24(FP)
X

TEXT ·Fn25300(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B D,(f);L ·gcasmFwdFn17984(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a3;M	D,D;d	a5;A	D,60a;A	D,J;B	G,D;A$24236444,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17991(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a0;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17985(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;A$2,D
A D,r0+24(FP)
X
a0:B	H,D;A	60a,J
A	l0+8(FP),G
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17992(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;d	a1;B	H,D;A	60a,J
A	l2+16(FP),G
R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17994(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;d	a1;R	D,D;Y	a2;a1:A$43,D;a2:A	D,56a;B	H,D;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn17985(SB)
B	m+0(FP),G
K	40(G),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:A	56a,D
A D,r0+24(FP)
X
a5:A$27,D
A D,r0+24(FP)
X

TEXT ·Fn25377(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);A	G,J;A$8746260,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn25192(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,60a;B	H,D
A	l0+8(FP),J
A$8398643,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn24524(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	60a,J;M	J,J;d	a3;B	32(H),I;F	52(J),O;A(I)(O*1),I;M	I,I;d	a0;A	D,56a;B	H,D;A	J,G;A$57,N
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn25384(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
A	60a,G;A	56a,N;A$1,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn25366(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a1;B	D,H;A	60a,J;a0:B	H,D
A	l0+8(FP),G
A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn25378(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:
A D,r0+24(FP)
X
a3:R	D,D
A D,r0+24(FP)
X

TEXT ·Fn25532(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,I;A$3,N;Y	a1;a0:AP	N;V$8,G;a1:A	G,O;A(O)(H*1),O;F-2(O),c;K	c,$2;AY	a3;K	O,$2;T	a2;F	4(G),O;A	O,O;A(H)(O*1),O;K	O,$2;AT	a6;Y	a7;a2:K	O,$4;T	a6;F	4(G),O;A	O,O;A(H)(O*1),O;M	O,O;AA	a6;Y	a8;a3:K	O,$5;T	a4;F	4(G),O;A	O,O;A(H)(O*1),O;V$-16777216,O;K	O,$-16760832;AN	a6;Y	a9;a4:K	O,$8;T	a5;F	4(G),O;A	O,O;A(H)(O*1),O;K	O,$2;AT	a6;Y	aa;a5:K	O,$9;T	a6;F	4(G),O;A	O,O;A(H)(O*1),O;K	O,$1;AU	ab;a6:K	N,$1;T	a0;Y	ac;a7:R	G,G;Y	ad;a8:R	G,G;Y	ad;a9:R	G,G;Y	ad;aa:R	G,G;Y	ad;ab:R	G,G;Y	ad;ac:A$1,G;ad:M	G,G;d	ae
B	D,m+0(FP)
A$3,G;Y	ag;ae:A$-501,D
A D,r0+16(FP)
X
af:AP	N;F	6(I),J;A	48a,I;V$8,I;B	G,D;A	N,G;ag:A	I,48a;A	J,52a;A	G,44a;A	I,G;AJ(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn2321(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	52a,I;A	I,I;Aj	D,(H)(I*1);A	48a,I;V$4,I;A	I,I;A(I)(H*1),J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn2322(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	52a,I;F	2(I),N;A	N,N;A	D,(H)(N*1);A	44a,N;K	N,$1;T	af;A$18,D
A D,r0+16(FP)
X

TEXT ·Fn25574(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);V$24,G;A	N,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn25565(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;T	a0;A$-901,D
A D,r0+24(FP)
X
a0:B	32(H),G
A	l0+8(FP),H
A	H,H;A	D,(G)(H*1);F	16(D),H;B$1,(G)(H*1);F	12(D),H
A	l1+12(FP),J
A	J,(G)(H*1);F	8(D),H;F	24(D),J;A	J,(G)(H*1)
A	l2+16(FP),H
A	H,J;A(G)(J*1),J;V$8,H;A(H)(G*1),H;F	4(D),I;A	H,(G)(I*1);A	D,H;A	J,(G)(H*1);R	D,D
A D,r0+24(FP)
X
a1:R	D,D
A D,r0+24(FP)
X

TEXT ·Fn25635(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;K	G,$1;d	a3;K	G,$2;d	a2;K	G,$3;T	a0;F	196(J),G;A(G)(H*1),G;F	164(J),H;M	G,G;A$0,G;r	H,G;Y	a1;a0:R	G,G;a1:A	G,D
A D,r0+16(FP)
X
a2:F	160(J),G;A(G)(H*1),G;F	140(J),H;M	G,G;A$0,D;r	H,D
A D,r0+16(FP)
X
a3:F	136(J),G;A(G)(H*1),G;F	120(J),H;M	G,G;A$0,D;r	H,D
A D,r0+16(FP)
X

TEXT ·Fn25715(SB),$64-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
n	AL,(D);B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn14031(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a4;M	D,D;AA	a3;B	32(H),G;g	·_consts+800(SB),G;A(G),G;K	G,$27;d	a0;F-28(G),H;K	H,$15;AG	a2;K	G,$44;T	a1;a0:A$-6,D;Y	a3;a1:K	G,$6;T	a2;A$-6,D;Y	a3;a2:At	G;A	G,D;a3:
A D,r0+32(FP)
X
a4:R	D,D
A D,r0+32(FP)
X

TEXT ·Fn25720(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	J,I;A(H)(I*1),O;A	N,c;ROLL$16,c;R	N,c;q$-16711936,c;AM$8,c;A	N,P;ROLL$24,P;R	P,c;A	c,(H)(O*1);A(H)(I*1),J;V$4,J;A	J,(H)(I*1);M	N,N;d	a0
A	N,l2+16(FP)
B	H,56a;B	I,48a;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);B	48a,H
A	l2+16(FP),I
B	56a,O;V	I,(O)(H*1);a0:
X

TEXT ·Fn25780(SB),$32-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),c;F	36(J),P;F	28(J),Z;g	c,Z;C(Z),Z;B	64(D),Q;A(c)(P*1),J;k	Q,Z;AG	a2;B	56(D),c;v$4,Z;B(c)(Z*1),P;B	8(c)(Z*1),H;B	Ty0(SB),c;k	P,c;T	a1
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
A	O,l4+24(FP)
A	O,G;AI$2,G;B(H),N;V$377,I;As	I,G;L	N
B	m+0(FP),I
K	40(I),$0;d	a0;R	D,D
A D,r0+32(FP)
X
a0:B	32(I),G
A	l1+12(FP),H
F	12(H),J
A	l4+24(FP),I
Aj	I,(G)(J*1);F	10(H),J
A	l3+20(FP),N
Aj	N,(G)(J*1);F	8(H),J
A	l2+16(FP),N
Aj	N,(G)(J*1);A	H,J;A	D,(G)(J*1);F(D)(I*4),J;V$4,H;M	D,D;Aa	SIB;A$0,N;r	J,N;A	N,(G)(H*1);U	SIB,D
A D,r0+32(FP)
X
a1:B	P,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a2:L	Tbnd(SB);AF	D,D

TEXT ·Fn2580(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;A	I,76a;F-32(I),O;A	O,80(D);F-12(I),O;A$0,(H)(O*1);F-16(I),O;A	N,(H)(O*1);V$-20,I;A	G,(H)(I*1);A	80(D),N;A	N,72a;F-16(N),I;A	I,80(D);F-8(N),I;A	I,84a;B$0,(H)(I*1);V$-8,N;R	J,J;A$1000000000,G;B D,(f);A J,8a;B G,16a;A N,24a;L ·gcasmFwdFn37745(SB);C 32a,D
B	m+0(FP),H
B	32(H),I;A	84a,O;B(I)(O*1),I;A	76a,O;F-4(O),c;A	c,84a;V$-20,O;A	O,80a;l$1,I;B$-8543223759426509416,D;B	H,G;MULQ	I;l$28,H;B	H,88a;A	72a,H;A	H,80(G);B	G,D;B D,(f);L ·gcasmFwdFn14000(SB);C 8a,D;A	84a,H
B	m+0(FP),I
g	32(I),H;B	88a,O;As	O,D;A	D,(H);B	I,D
A	l0+8(FP),J
A	80a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn2581(SB);C 16a,D;A	76a,H
B	m+0(FP),I
A	H,80(I)
A D,r0+24(FP)
X

TEXT ·Fn25801(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
M	J,J;d	a7;M	G,G;d	a7;AW	X1,X1;BC	J,X1;j	·gcf64_430c6bf526340000(SB),X0;Ak	X1,X0;AW	X1,X1;BC	G,X1;Ak	X1,X0;j	·gcf64_3fe0000000000000(SB),X1;AB	X1,X0;U	Sse41(SB),G;M	G,G;d	a0;ROUNDSD$1,X0,X0;Y	a1;a0:j X0,(f);L ·gcasmMathFloor(SB);j 8a,X0;a1:j	·gcf64_41dfffffffc00000(SB),X1;AR	X0,X1;AT	a7;j	·gcf64_c1e0000000000000(SB),X1;AR	X1,X0;AT	a7;AR	X0,X0;T	a2;JPC	a3;a2:R	G,G;Y	a6;a3:AR	X0,X1;AT	a4;A$-2147483648,G;Y	a6;a4:j	·gcf64_41e0000000000000(SB),X1;AR	X1,X0;AT	a5;A$2147483647,G;Y	a6;a5:CVTTSD2SL	X0,G;a6:A	G,D
A D,r0+16(FP)
X
a7:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn25928(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;M	G,G;d	a5;K	G,$2;AU	a3;F	12(J),I;A(I)(H*1),I;F-2(I),N;K	N,$1;AU	a0;A$1,D;Y	a2;a0:K	I,$4;T	a1;R	G,G;Y	a6;a1:R	D,D;a2:A	J,J;A(H)(J*1),H;V	D,H;C	D,G;AM	G,H;A	H,D
A D,r0+16(FP)
X
a3:K	G,$3;d	a4;R	G,G;Y	a6;a4:F	52(J),G;A(H)(G*1),G;M	G,G;T	a5;R	G,G;Y	a6;a5:A	J,G;A(H)(G*1),G;a6:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn25929(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;M	G,G;d	a5;K	G,$2;AU	a3;F	12(J),I;A(I)(H*1),I;K	I,$3;T	a0;A$1,D;Y	a2;a0:K	I,$4;T	a1;R	G,G;Y	a6;a1:R	D,D;a2:V$4,J;A(H)(J*1),H;V	D,H;C	D,G;AM	G,H;A	H,D
A D,r0+16(FP)
X
a3:K	G,$3;d	a4;R	G,G;Y	a6;a4:F	52(J),G;A(H)(G*1),G;M	G,G;T	a5;R	G,G;Y	a6;a5:F	4(J),G;A(H)(G*1),G;a6:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn26089(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,48a;F-16(H),I;B	32(D),O;A	I,80(D);M	N,N;T	a0;A$8659884,c;Y	a1;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,52a;F	8(N),G;A(G)(O*1),J;B D,(f);A J,8a;L ·gcasmFwdFn26091(SB);C 16a,D
B	m+0(FP),G
B	32(G),O
A	l2+16(FP),H
M	H,H
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,I;A	H,N;A	D,c
B	m+0(FP),D
A	48a,H;a1:T	a2;R	P,P;Y	a5;a2:F	8(N),P;A(O)(P*1),P;M	P,P;T	a3;R	P,P;Y	a5;a3:F	24(N),P;A(O)(P*1),P;M	P,P;T	a4;F	12(N),P;a4:A	P,P;A(O)(P*1),P;a5:F-12(H),Z;A	c,(O)(Z*1);A	I,c;A	G,(O)(c*1);V$-8,H;M	P,P;A$8797191,c;r	P,c;A	c,(O)(H*1);A$8623177,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn25952(SB)
B	m+0(FP),H
K	40(H),$0;d	a6
X
a6:A	48a,D;A	D,80(H)
X

TEXT ·Fn26099(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;A	I,52a;F-16(I),O;A	O,80(D);A	G,c;F	4(G),P;A(H)(P*1),P;A(H)(c*1),c;M	P,P;T	a0;A	c,G;R	N,N;A	N,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn26098(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;Y	a1;a0:A	O,P;F	8(G),Z;A	Z,(H)(P*1);A	c,G;A$8635152,N;A	O,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn26098(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:A	52a,D;A	D,80(H)
X

TEXT ·Fn26128(SB),$72-32
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
F(O)(O*1),H;A	H,48a;M	c,c;A$0,O;An	c,O;Y	a1;a0:F(J)(G*2),J;F(N)(I*2),N;AP	O;a1:M	O,O;d	a2;M	H,H;d	a0;A	J,60a;A	N,56a;A	O,52a;A	J,G;A	N,J;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	48a,H;A	60a,J
A	l3+20(FP),I
A	56a,N;A	52a,O;Y	a0;a2:
X

TEXT ·Fn2613(SB),$0-32
E
B m+0(FP),D
j l0+8(FP),X0
j l1+16(FP),X1
AW	X1,X1;AR	X0,X1;AG	a0;B	X0,D;Av$63,D;B	D,X0;a0:j	·gcf64_3ff0000000000000(SB),X1;AR	X0,X1;AG	a1;z	X0,X2;AB	X0,X0;j	·gcf64_c008000000000000(SB),X3;AB	X0,X3;AC	X2,X3;AC	X3,X2;AB	X2,X1;Y	a2;a1:AW	X1,X1;a2:z	X1,X0
j X0,r0+24(FP)
X

TEXT ·Fn26195(SB),$168-32
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
B	32(D),H;A	N,Q;A(Q)(H*1),Q;F	20(Q),S;F	16(N),W;A(W)(H*1),W;F	4(N),P;A(P)(H*1),P;A	P,156a;F	8(N),Z;A(Z)(H*1),Z;A	Z,152a;F	20(N),D;A(D)(H*1),D;A	D,148a;F	24(N),D;A(D)(H*1),D;F	28(N),J;A(J)(H*1),J;F	36(N),O;A(O)(H*1),O;F	32(N),P;A(P)(H*1),P;V$40,N;A(N)(H*1),N;F	40(Q),Z;A(Z)(H*1),Z;AI$6,G;V(H)(S*1),G;A	D,72a;A	J,76a;A	O,80a;A	P,84a;A	N,88a;A	I,92a;A	Z,96a;A	c,100a;F	24(Q),N
B	m+0(FP),D
A	l0+8(FP),J
A	l4+24(FP),I
A	W,O;A	156a,c;A	152a,P;A	148a,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;A 72a,Q;A Q,40a;A 76a,Q;A Q,44a;A 80a,Q;A Q,48a;A 84a,Q;A Q,52a;A 88a,Q;A Q,56a;A 92a,Q;A Q,60a;A 96a,Q;A Q,64a;A 100a,Q;A Q,68a;L ·gcasmFwdFn26193(SB)
X

TEXT ·Fn26227(SB),$0-28
E
B m+0(FP),D
B l0+8(FP),J
C l1+16(FP),G
C l2+20(FP),N
A	N,H;A	G,D;B	H,G;A$1,I;v	G,I;C	D,N;AE	N,J;SARQ$1,I;w	J,J;AA	a0;AD	J,I;SARQ	G,I;BF	I;Y	a1;a0:g	J,I;SARQ	G,I;a1:k	I,$-8191;B$-8191,G;CMOVQLE	G,I;k	I,$8191;A$8191,G;CMOVQGE	G,I;B	I,D
A D,r0+24(FP)
X

TEXT ·Fn2623(SB),$112-32
E
B m+0(FP),D
j l0+8(FP),X0
j l1+16(FP),X1
A	80(D),J;A	J,76a;F-16(J),G;A	G,72a;z	X0,X2;Ak	X1,X2;j	X2,80a;j	·gcf64_401921fb54442d18(SB),X3;AC	X2,X3;B	X3,H;l$32,H;q$2147483647,H;A	G,80(D);K	H,$1072243195;AU	a1;K	H,$1044816030;AN	a0;j	·gcf64_3ff0000000000000(SB),X1;Y	a8;a0:z	X3,X0;AW	X1,X1;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0
B	m+0(FP),D
A	72a,G;A	76a,J;j	80a,X2;z	X0,X1
j	l0+8(FP),X0
Y	a8;a1:K	H,$2146435072;AT	a2;AZ	X3,X3;Y	a7;a2:z	X3,X0;A	G,J;B D,(f);j X0,8a;A J,16a;L ·gcasmFwdFn37864(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	76a,I;F-8(I),N;A	72a,O;A	O,c;q$3,D;j(H)(N*1),X1;j(H)(c*1),X0;K	D,$1;d	a5;K	D,$2;d	a4;K	D,$3;T	a3;B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0;Y	a6;a3:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0;Y	a6;a4:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0;B	X0,G;Av$63,G;B	G,X0;Y	a6;a5:B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0;B	X0,G;Av$63,G;B	G,X0;a6:
B	m+0(FP),D
A	72a,G;A	76a,J;j	80a,X2;z	X0,X3
j	l0+8(FP),X0
a7:z	X3,X1;a8:j	X1,96a;j	·gcf64_400921fb54442d18(SB),X3;AC	X2,X3;B	X3,H;l$32,H;q$2147483647,H;A	G,80(D);K	H,$1072243195;AU	aa;K	H,$1044816030;AN	a9;j	·gcf64_3ff0000000000000(SB),X2;Y	ah;a9:z	X3,X0;AW	X1,X1;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0
B	m+0(FP),D
A	76a,J;j	96a,X1;z	X0,X2
j	l0+8(FP),X0
Y	ah;aa:K	H,$2146435072;AT	ab;AZ	X3,X3;Y	ag;ab:z	X3,X0;A	G,J;B D,(f);j X0,8a;A J,16a;L ·gcasmFwdFn37864(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	76a,I;F-8(I),N;A	72a,O;A	O,O;q$3,D;j(H)(N*1),X1;j(H)(O*1),X0;K	D,$1;d	ae;K	D,$2;d	ad;K	D,$3;T	ac;B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0;Y	af;ac:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0;Y	af;ad:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0;B	X0,G;Av$63,G;B	G,X0;Y	af;ae:B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0;B	X0,G;Av$63,G;B	G,X0;af:
B	m+0(FP),D
A	76a,J;j	96a,X1;z	X0,X3
j	l0+8(FP),X0
ag:z	X3,X2;ah:j	X2,88a;A	J,80(D);z	X0,X1;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn2606(SB);j 24a,X0;j	96a,X2;j	·gcf64_3fb47ae140000000(SB),X3;AC	X3,X2;j	88a,X3;j	·gcf64_3fe0000000000000(SB),X4;AC	X4,X3;j	·gcf64_3fdae147a0000000(SB),X4;AB	X3,X4;AB	X4,X2;AC	X2,X0
j X0,r0+24(FP)
X

TEXT ·Fn26437(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),D;A$64,H;Y	a1;a0:F	24(N),I;B(D)(I*1),I;F	24(J),O;B	I,(D)(O*1);F	16(N),I;B(D)(I*1),I;F	16(J),O;B	I,(D)(O*1);F	8(N),I;B(I)(D*1),I;F	8(J),O;B	I,(D)(O*1);A	N,I;B(D)(I*1),I;A	J,O;B	I,(D)(O*1);F(J)(G*2),J;AP	H;a1:M	H,H;T	a0
X

TEXT ·Fn26442(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;R	H,H;Y	a1;a0:F(I)(H*1),N;A	N,N;U(D)(N*1),N;B$72340172838076673,O;AE	O,N;F	24(J),c;B	N,(D)(c*1);F	16(J),c;B	N,(D)(c*1);F	8(J),c;B	N,(D)(c*1);A	J,c;B	N,(D)(c*1);V	G,J;AH	H;a1:K	H,$32;T	a0
X

TEXT ·Fn26455(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;R	H,H;Y	a1;a0:F(I)(H*1),N;A	N,N;U(D)(N*1),N;B$72340172838076673,O;AE	O,N;F	24(J),c;B	N,(D)(c*1);F	16(J),c;B	N,(D)(c*1);F	8(J),c;B	N,(D)(c*1);A	J,c;B	N,(D)(c*1);V	G,J;AH	H;a1:K	H,$16;T	a0
X

TEXT ·Fn26456(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;R	H,H;Y	a1;a0:F(I)(H*1),N;A	N,N;U(D)(N*1),N;B$72340172838076673,O;AE	O,N;F	24(J),c;B	N,(D)(c*1);F	16(J),c;B	N,(D)(c*1);F	8(J),c;B	N,(D)(c*1);A	J,c;B	N,(D)(c*1);V	G,J;AH	H;a1:K	H,$64;T	a0
X

TEXT ·Fn26461(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;R	H,H;Y	a1;a0:F(I)(H*1),N;A	N,N;U(D)(N*1),N;B$72340172838076673,O;AE	O,N;F	24(J),c;B	N,(D)(c*1);F	16(J),c;B	N,(D)(c*1);F	8(J),c;B	N,(D)(c*1);A	J,c;B	N,(D)(c*1);V	G,J;AH	H;a1:K	H,$8;T	a0
X

TEXT ·Fn2663(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a4;a0:B	32(D),I;F-32(c),O;A	O,80(D);F	24(J),O;F	4(J),c;A(I)(c*1),c;g	I,c;C(c),c;B	64(D),P;A(I)(O*1),I;k	P,c;AG	a3;B	56(D),O;v$4,c;B(O)(c*1),P;B	8(O)(c*1),H;B	Ty7(SB),O;k	P,O;T	a2
B	D,m+0(FP)
A	I,28a;B(H),I;A$1,G;A$4096,N;L	I
B	m+0(FP),I
K	40(I),$0;d	a1
X
a1:B	32(I),G;A	28a,H;F	4(H),J;A$4096,(G)(J*1);A	H,J;A	D,(G)(J*1);V$24,H;A	D,(G)(H*1);V$32,80(I)
X
a2:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);a4:AF	D,D;Y	a4

TEXT ·Fn2672(SB),$120-28
E
B m+0(FP),D
C l0+8(FP),J
j l1+16(FP),X0
B	32(D),G;F	32(J),H;B$0,(G)(H*1);F	40(J),H;B$0,(G)(H*1);A	80(D),H;A	H,76a;F-16(H),I;j	·gcf64_400921fb54442d18(SB),X2;AC	X2,X0;j	·gcf64_4066800000000000(SB),X2;Ak	X2,X0;j	X0,104a;B	X0,N;l$32,N;q$2147483647,N;A	N,80a;A	I,80(D);K	N,$1072243195;AU	a1;K	N,$1044816030;AN	a0;j	·gcf64_3ff0000000000000(SB),X1;Y	a8;a0:AW	X1,X1;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0
B	m+0(FP),D
B	32(D),G;A	76a,H
A	l0+8(FP),J
A	80a,N;z	X0,X1;j	104a,X0;Y	a8;a1:K	N,$2146435072;AT	a2;z	X0,X2;AZ	X0,X2;Y	a7;a2:A	I,88a;A	I,J;B D,(f);j X0,8a;A J,16a;L ·gcasmFwdFn37864(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	76a,I;F-8(I),N;A	88a,O;A	O,O;q$3,D;j(H)(N*1),X1;j(H)(O*1),X0;K	D,$1;d	a5;K	D,$2;d	a4;K	D,$3;T	a3;B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0
B	m+0(FP),D
B	32(D),G;Y	a6;a3:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0
B	m+0(FP),D
B	32(D),G;Y	a6;a4:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0;B	X0,G;Av$63,G
B	m+0(FP),D
B	32(D),H;B	G,X0;B	H,G;Y	a6;a5:B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0;B	X0,G;Av$63,G
B	m+0(FP),D
B	32(D),H;B	G,X0;B	H,G;a6:A	76a,H
A	l0+8(FP),J
A	80a,N;z	X0,X2;j	104a,X0;a7:z	X2,X1;a8:j	X1,96a;A	H,80(D);F	24(J),H;j	X1,(G)(H*1);A	80(D),H;A	H,92a;F-16(H),I;A	I,80(D);K	N,$1072243195;AU	a9;K	N,$1045430272;AT	af;AW	X1,X1;R	J,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0
B	m+0(FP),G
B	32(G),H;B	G,D
A	l0+8(FP),J
j	96a,X1;B	H,G;A	92a,H;Y	af;a9:K	N,$2146435072;AT	aa;AZ	X0,X0;Y	af;aa:A	I,84a;A	I,J;B D,(f);j X0,8a;A J,16a;L ·gcasmFwdFn37864(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	92a,I;F-8(I),N;A	84a,O;A	O,O;q$3,D;j(H)(N*1),X1;j(H)(O*1),X0;K	D,$1;d	ad;K	D,$2;d	ac;K	D,$3;T	ab;B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0;B	X0,G;Av$63,G
B	m+0(FP),H
B	32(H),J;B	G,X2;Y	ae;ab:B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0
B	m+0(FP),G
B	32(G),J;B	G,H;z	X0,X2;Y	ae;ac:B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0;B	X0,G;Av$63,G
B	m+0(FP),H
B	32(H),J;B	G,X2;Y	ae;ad:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0
B	m+0(FP),G
B	32(G),J;B	G,H;z	X0,X2;ae:B	H,D;A	92a,H;j	96a,X1;z	X2,X0;B	J,G
A	l0+8(FP),J
af:A	H,80(D);F	8(J),H;j	X0,(G)(H*1);A	J,H;j	X1,(G)(H*1);F	16(J),H;B	X0,J;Av$63,J;B	J,(G)(H*1);A$1,D
A D,r0+24(FP)
X

TEXT ·Fn26872(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
M	G,G;T	a0;R	D,D
A D,r0+24(FP)
X
a0:A	J,H;Ar$31,J;A	J,I;R	H,J;s	I,J;A	G,I;Ah(I)(I*1),I;Ah	1(I),I;M	H,H;BSRQ	I,I;g$-32,I;BF	I;R$31,I;s	I,N;M	N,N;A$0,D;An	N,D;C	D,I;A	G,D;B	I,G;A	J,N;AM	G,J;s	J,D;K	D,N;Ad	D,N;M	D,D;A$0,D;BG	N,D;A	D,J;At	J;M	H,H;Ad	J,D
A D,r0+24(FP)
X

TEXT ·Fn26903(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;R	H,H;R	I,I;Y	a1;a0:A(G)(N*1),N;V	I,N;A	N,N;A$0,(G)(N*1);V$12,I;AH	H;a1:F	4(J),N;A	J,O;A(G)(O*1),c;A(G)(N*1),P;K	c,H;Ag	a2;F(I)(P*1),O;A	O,O;A(G)(O*1),O;M	O,O;d	a0;A	N,44a;A	I,40a;A	H,36a;F-4(O),H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H
A	l0+8(FP),J
A	40a,I;A	44a,N;Y	a0;a2:M	P,P;d	a3;B	O,48a;F-4(P),H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;B	48a,O;a3:B$0,(G)(O*1)
X

TEXT ·Fn26916(SB),$16-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),O;F-16(O),c;A	c,80(D);F-8(O),c;B$0,(H)(c*1);M	J,J;d	a1;K	O,$8;d	a0
B	D,m+0(FP)
F-8(O),P;A	P,P;B$0,(H)(P*1);K	G,$8;A$8,Z;BA	Z,G;A	G,4a;R	Z,Z;R	Q,Q;R	S,S;Y	a7;a0:A$-1,G;Y	a2;a1:A$-1,G;a2:M	G,G;d	a3;A$7,G;Y	a5;a3:B(H)(c*1),G;A$4294967295,J;k	G,J;AG	a4;A$7,G;Y	a5;a4:A	N,J;A	G,(H)(J*1);R	G,G;a5:A	O,80(D);A	G,D
A D,r0+24(FP)
X
a6:Ah	7(G),Z;A	4a,G;B	D,S;a7:A	G,W;Ah(W)(W*2),D;Ah(W)(D*2),W;k	Z,W;d	a9;F(Q)(J*1),W;A	W,W;U(H)(W*1),D;g	H,W;q$127,D;B	Z,G;v	G,D;BE	S,D;B	D,(H)(P*1);AK(W),S;AH	Q;M	S,S;Al	a6;M	I,I;d	a8;A	I,G;A	Q,(H)(G*1);a8:A$4294967295,J;k	J,D;A$0,G;A$-1,I;Ac	I,G
B	m+0(FP),D
Y	a2;a9:
B	m+0(FP),D
A$-1,G;Y	a2

TEXT ·Fn26932(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,G;A(H)(G*1),D;M	D,D;d	a3;F-32(D),G;K	G,$992;AG	a0;A$8,D;Y	a5;a0:U	Popcnt(SB),G;M	G,G;d	a1;R	G,G;POPCNTL	D,G;Y	a2;a1:
A	J,l0+8(FP)
B	H,32a;A	D,28a;A D,(f);L ·gcasmBitsOnesCount32(SB);B 8a,D;B	32a,H
A	l0+8(FP),J
B	D,G;A	28a,D;a2:K	G,$1;AG	a3;A$8,D;Y	a5;a3:F	376(J),G;A	D,(H)(G*1);B	·_consts+960(SB),G;V	J,G;A(G)(H*1),G;M	G,G;T	a4;R	D,D;Y	a5;a4:V$16,G;A(H)(G*1),G;B	·_consts+968(SB),J;V(H)(G*1),J;A	J,G;A	D,(H)(G*1);R	D,D;a5:
A D,r0+16(FP)
X

TEXT ·Fn26972(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,56a;F-16(N),I;A	I,80(D);F	4(J),I;A(I)(H*1),I;F-4(N),O;A	O,60a;A	I,(H)(O*1);A	J,I;B	I,64a;A(I)(H*1),I;F	12(J),O;A(O)(H*1),G;V$-4,N;A	I,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn27200(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;A	60a,J;A(J)(G*1),J
A	l0+8(FP),I
V$8,I;A	J,(G)(I*1);M	D,D;d	a0;B	·_consts+976(SB),J;B	64a,I;V(G)(I*1),J;A	J,J;A$1,(G)(J*1);M	D,D;a0:A	56a,G;A	G,80(H);Af	CL;U	CL,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn27030(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	J,I;U(I)(H*1),I;M	I,I;d	a0;U	CL,I;F(J)(I*4),I;F	132(I),I;A	I,I;U(I)(H*1),I;AQ$0,I;AN	a0;AI$4,G;F(G)(J*1),G;F	4(G),G;A	G,G;g	H,G;AV(G),G;V	N,G;M	G,G;A$0,N;An	G,N;K	N,$255;A$255,G;BG	G,N;a0:A	N,D
A D,r0+24(FP)
X

TEXT ·Fn27056(SB),$0-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
V	J,G;M	G,G;A$0,D;An	G,D;K	N,$10;d	a1;K	N,$12;T	a0;K	D,$4095;A$4095,G;BA	G,D
A D,r0+32(FP)
X
a0:K	D,$255;A$255,G;BA	G,D
A D,r0+32(FP)
X
a1:K	D,$1023;A$1023,G;BA	G,D
A D,r0+32(FP)
X

TEXT ·Fn27082(SB),$72-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	N,N;A(N)(H*1),O;F	64(J),c;A	O,(H)(c*1);A	I,I;A(I)(H*1),I;F	68(J),O;A	I,(H)(O*1);B	·_consts+984(SB),I;V	J,I;A(I)(H*1),I;V$66,I;U(H)(I*1),H;M	H,H;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	N,48a;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn26909(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;M	D,D;T	a1;B	32(G),D
A	l0+8(FP),G
V$72,G;u$8,(D)(G*1);a0:
X
a1:B	G,D
A	l1+12(FP),J
A$3,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn26910(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
X
a3:B	32(H),G;F	9(D),H
A	l0+8(FP),I
V$72,I;u	DL,(G)(I*1);U	DL,D;K	D,$8;d	a4;B	G,56a;A	D,44a;A$2,J;A D,(f);A J,4a;L Hp283(SB);C 8a,D;B	56a,G;B	48a,H;A(H)(G*1),G;A	G,40a;F(D)(G*8),D;A	44a,J;A D,(f);A J,4a;L Hp283(SB);C 8a,D;A	40a,G;K	G,$16;A$16,H;BG	H,G;K	D,G;An	D,G;B	48a,H;B	56a,I;A	G,(I)(H*1);a4:
X

TEXT ·Fn27109(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F-1(G),H;B	32(D),I;K	H,$1;AY	a1;K	G,$1;d	a0;K	G,$2;T	a2;A	J,G;AJ(I)(G*1),D
A D,r0+16(FP)
X
a0:A	J,G;U(I)(G*1),D
A D,r0+16(FP)
X
a1:K	G,$3;d	a4;K	G,$4;T	a2;A	J,G;A(I)(G*1),G;Y	a3;a2:A$-1,G;a3:A	G,D
A D,r0+16(FP)
X
a4:A	J,G;U(I)(G*1),D;F	1(J),G;U(G)(I*1),G;F	2(J),H;U(H)(I*1),H;AI$8,G;AI$16,H;AO	G,H;AO	H,D
A D,r0+16(FP)
X

TEXT ·Fn27115(SB),$96-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
B	32(D),H;F	449(J),Z;F	4048(G),Q;A(H)(Q*1),Q;A(Q)(H*1),Q;F	155(Q),S;AJ(H)(S*1),S;A	S,W;q$7,S;F(G)(S*4),S;B	·_consts+992(SB),J;V	J,S;A(S)(H*1),S;U(Z)(H*1),Z;M	S,S;d	a0;R	J,J;Y	ab;a0:C	P,S;A	G,J;B	S,G;A	Z,N;A$1,Z;AI	G,Z;M$399376,Z;d	a1;A	J,G;A	N,Z;R	J,J;Y	ab;a1:M	I,I;d	aa;AQ$7,W;AT	a2;F	16(Q),D;g	H,D;AK(D),D;M	D,D;Ag	a4;a2:A	J,84a
A	I,l3+20(FP)
A	P,l6+32(FP)
F	4072(J),D;F	4076(J),P;A(H)(P*1),P;F	1360(J),I;g	H,I;C(I),I;V$1356,J;g	H,J;C(J),J;B	I,G;A	O,I;AI	G,O;As	P,O;V(H)(D*1),O;C	O,D;B	J,G;A	c,J;AI	G,c;C	c,G;g	G,D;A	D,D;U(D)(H*1),D;AQ$7,W;AN	a3;B	S,G;A	I,O;A	J,c
A	l6+32(FP),P
A$1,Q;A	84a,J
A	l3+20(FP),I
Y	a5;a3:V$16,Q;g	H,Q;AK(Q),Q;M	Q,Q;BB	R12B;U	R12B,Q;B	S,G;A	I,O;A	J,c
A	l6+32(FP),P
A	84a,J
A	l3+20(FP),I
Y	a5;a4:F	3(Q),W;U(W)(H*1),W;B	·_consts+1000(SB),D;V	D,W;U(W)(H*1),W;B	·_consts+1008(SB),D;V	D,W;U(W)(H*1),D;R	Q,Q;a5:M$99848,Z;d	a6;A	Q,G;Y	a9;a6:M	N,N;d	a8;M	Q,Q;d	a7;A$1,G;Y	a9;a7:A$2,G;Y	a9;a8:A$394756,Z;AM	G,Z;q$1,Z;F(Q)(Q*1),S;AO	S,Z;B	·_consts+1016(SB),S;V	S,Z;U(Z)(H*1),Q;A	Q,G;a9:U	CL,Z;AI$6,Z;U	AL,Q;F(Z)(Q*4),Z;B	·_consts+1024(SB),Q;V	Q,Z;A(Z)(H*1),Z;M	Z,Z;A$0,Z;r	D,Z
B	m+0(FP),D
A	J,G;A	Z,J;A	N,Z;Y	ab;aa:F	4072(J),Q;F	4076(J),S;A(H)(S*1),S;As	O,S;V(H)(Q*1),S;F(c)(S*1),Q;A	Q,Q;U(Q)(H*1),Z;A	J,G;A	Z,J;A	N,Z;ab:Aw$1336,I,Q;F(Q)(G*1),S;F	28(S),S;A	S,S;A(S)(H*1),S;F(Q)(G*1),Q;F	44(Q),Q;A	Q,Q;A(Q)(H*1),H;U	BL,N;As	H,O;F(c)(O*1),Q;F(S)(Q*4),O;A	G,J;A	I,G;A	P,I;A	H,c;A	Z,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn27118(SB)
B	m+0(FP),H
K	40(H),$0;d	ac
X
ac:
X

TEXT ·Fn27128(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;B	·_consts+1032(SB),c;V	O,c;U(c)(H*1),c;M	c,c;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
A	O,l4+24(FP)
B	H,48a;B	·_consts+1040(SB),O;V	J,O;B	·_consts+1048(SB),P;F(P)(I*2),I;A	I,I;U(H)(I*1),G;V(H)(O*1),N;A	N,J;A	c,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	48a,H
A	l0+8(FP),J
A	l3+20(FP),I
A	l4+24(FP),O
a0:B	·_consts+1056(SB),c;V	c,O;U(O)(H*1),N;M	N,N;d	a1;B	·_consts+1064(SB),O;F(O)(I*2),I;A	I,I;U(H)(I*1),H;q$31,G;F(G)(J*1),J;F	4220(J),J;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);a1:
X

TEXT ·Fn27220(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);A	G,J;A$5,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn26910(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G
A	l0+8(FP),H
A	H,H;u	AL,(G)(H*1);U	AL,G;K	G,$31;d	a0;A	D,H;q$250,D;A	H,J;q$254,H;V$-28,J;U	BL,J;K	D,$2;Aa	SIB;U	SIB,I;K	H,$10;Aa	DL;U	DL,H;q	H,I;K	G,$28;SETCS	CL;U	CL,G;q	G,I;K	J,$248;SETCS	CL;U	CL,G;q	G,I;Y	a1;a0:A$1,I;a1:A	I,D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn27237(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;B	·_consts+1072(SB),H;V	J,H;A(H)(G*1),H;M	H,H;d	a0;R	G,G;Y	a4;a0:A	J,H;B	·_consts+1080(SB),I;V(G)(H*1),I;A	I,H;A(G)(H*1),H;M	H,H;d	a1;B	·_consts+1088(SB),H;V	J,H;U(G)(H*1),H;K	H,$1;d	a1;R	G,G;Y	a4;a1:B	·_consts+1096(SB),H;V	J,H;A(H)(G*1),H;M	H,H;d	a2;R	G,G;Y	a4;a2:B	·_consts+1088(SB),H;V	J,H;U(G)(H*1),H;K	H,$1;T	a3;A$1,G;Y	a4;a3:B	·_consts+1104(SB),H;V	J,H;A(H)(G*1),G;K	G,$1;BB	CL;U	CL,G;a4:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn27263(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-592(I),O;A	O,80(D);A	G,O;A(H)(O*1),O;F	1104(J),c;A(H)(c*1),c;K	c,O;T	a0;R	G,G;Y	a1;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	H,64a;A	I,52a;A	O,60a;F-588(I),H;A	H,56a;F	1076(J),G;A	H,J;A$588,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	52a,H;V$-560,H;A	60a,I;B	64a,O;A	I,(O)(H*1)
B	m+0(FP),D
A	l0+8(FP),J
A	56a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn27249(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;A	52a,I;A	D,G;B	H,D;a1:A	I,80(D);A	G,D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn27333(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,56a;A	80(D),H;A	H,48a;F-592(H),I;A	I,80(D);V$-588,H;A	H,52a;F	1076(J),G;A	H,J;A$588,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB)
A	l1+12(FP),H
A	H,H;B	56a,I;U(I)(H*1),H
A	l0+8(FP),J
F	2824(J),O;A(I)(O*1),O;V$228,O;B	·_consts+1112(SB),c;V(I)(O*1),c;A	c,O;A(I)(O*1),O;A	48a,c;V$-396,c;M	O,O;A$0,O;r	O,H;u	DL,(I)(c*1)
B	m+0(FP),D
A	52a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn27249(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a0;R	D,D
A D,r0+16(FP)
X
a0:A	48a,G;A	G,80(H)
A D,r0+16(FP)
X

TEXT ·Fn27358(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,56a;A	80(D),H;A	H,48a;F-592(H),I;A	I,80(D);V$-588,H;A	H,52a;F	1076(J),G;A	H,J;A$588,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB)
A	l1+12(FP),H
A	H,H;B	56a,I;A(H)(I*1),H;A	H,O;A(O)(I*1),O;A	48a,c;F-356(c),P;A	O,(I)(P*1);V$4,H;A(H)(I*1),H;F-352(c),O;A	H,(I)(O*1)
B	m+0(FP),D
A	l0+8(FP),J
A	52a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn27249(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a0;R	D,D
A D,r0+16(FP)
X
a0:A	48a,G;A	G,80(H)
A D,r0+16(FP)
X

TEXT ·Fn27388(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-592(I),O;A	O,80(D);F	192(J),O;A(H)(O*1),O;K	O,$2;d	a0;A$4,G;Y	a1;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,56a;A	I,48a;F-588(I),H;A	H,52a;F	1076(J),G;A	H,J;A$588,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB)
A	l1+12(FP),H
A	H,H;B	56a,I;A(I)(H*1),H;A	48a,O;V$-44,O;A	H,(I)(O*1)
B	m+0(FP),D
A	l0+8(FP),J
A	52a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn27249(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;A	48a,I;A	D,G;B	H,D;a1:A	I,80(D);A	G,D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn27396(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-592(I),O;A	O,80(D);A	G,O;A(H)(O*1),O;F	1120(J),c;A(H)(c*1),c;K	c,O;T	a0;R	G,G;Y	a1;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	H,64a;A	I,52a;A	O,60a;F-588(I),H;A	H,56a;F	1076(J),G;A	H,J;A$588,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	52a,H;V$-544,H;A	60a,I;B	64a,O;A	I,(O)(H*1)
B	m+0(FP),D
A	l0+8(FP),J
A	56a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn27249(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;A	52a,I;A	D,G;B	H,D;a1:A	I,80(D);A	G,D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn27420(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;R	D,D;R	I,I;Y	a1;a0:V	G,J;AH	D;a1:K	D,$4;d	a4;R	N,N;Y	a3;a2:F(J)(N*1),O;A	O,O;U(H)(O*1),O;V	O,I;AH	N;a3:K	N,$4;T	a2;Y	a0;a4:F	8(I),D;Ar$4,D
A D,r0+16(FP)
X

TEXT ·Fn27421(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;R	D,D;R	I,I;Y	a1;a0:V	G,J;AH	D;a1:K	D,$8;d	a4;R	N,N;Y	a3;a2:F(J)(N*1),O;A	O,O;U(H)(O*1),O;V	O,I;AH	N;a3:K	N,$8;T	a2;Y	a0;a4:F	32(I),D;Ar$6,D
A D,r0+16(FP)
X

TEXT ·Fn27422(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),D;R	H,H;R	c,c;Y	a1;a0:F(O)(Z*1),S;A	S,S;V$32,Q;Ar$6,Q;A	Q,(D)(S*1);F	8(P),c;F	4(Z),H;a1:K	H,$16;d	a6;F(N)(J*1),P;A	H,Z;q$8,H;V	I,H;As	G,H;V	P,H;A	c,P;q$8,c;V	c,H;R	c,c;R	Q,Q;Y	a3;a2:V	G,H;AH	c;a3:K	c,$8;d	a0;R	S,S;Y	a5;a4:F(H)(S*1),W;A	W,W;U(D)(W*1),W;V	W,Q;AH	S;a5:K	S,$8;T	a4;Y	a2;a6:
X

TEXT ·Fn27503(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
M	G,G;d	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,H;Ah(H)(H*1),H;Ah	1(H),H;BSRQ	H,H;g$-32,H;BF	H;R$31,H;C	H,I;A	G,O;B	I,G;A$2,c;AI	G,c;s	O,c;K	N,c;AA	a0
A	N,l2+16(FP)
Y	a7;a0:A	c,44a;s	c,N;A	N,32a;Y	a3;a1:
X
a2:AM$1,N;F(N)(c*1),G;AP	H;A	H,36a;C	H,H;A	G,I;B	H,G;AM	G,I;q$1,I;A	I,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn27475(SB)
B	m+0(FP),D
A	l0+8(FP),J
A	32a,N;A	44a,c;A	36a,H;a3:M	H,H;AY	a2;A$1,G;Y	a5;a4:A	N,G;q$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn27475(SB)
B	m+0(FP),D
A	l0+8(FP),J
A	32a,N;R	G,G;a5:M	G,G;AY	a4;Y	a1;a6:AP	H;A	H,40a;C	H,G;AM	G,N;q$1,N;A	N,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn27475(SB)
B	m+0(FP),D
A	l0+8(FP),J
A	l2+16(FP),N
A	40a,H;a7:M	H,H;AY	a6
X

TEXT ·Fn27519(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;B	·_consts+1120(SB),c;V	O,c;U(c)(H*1),c;M	c,c;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
A	O,l4+24(FP)
B	H,48a;B	·_consts+1040(SB),O;V	J,O;B	·_consts+1128(SB),P;F(P)(I*2),I;A	I,I;U(H)(I*1),G;V(H)(O*1),N;A	N,J;A	c,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	48a,H
A	l0+8(FP),J
A	l3+20(FP),I
A	l4+24(FP),O
a0:B	·_consts+1136(SB),c;V	c,O;U(O)(H*1),N;M	N,N;d	a1;B	·_consts+1144(SB),O;F(O)(I*2),I;A	I,I;U(H)(I*1),H;q$31,G;F(G)(J*1),J;F	4220(J),J;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);a1:
X

TEXT ·Fn27541(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
F-1(G),H;B	32(D),D;K	H,$1;AY	a1;K	G,$1;d	a0;K	G,$2;T	a2;A	J,G;Aj	N,(D)(G*1)
X
a0:A	J,G;u	DIB,(D)(G*1)
X
a1:K	G,$3;d	a3;K	G,$4;T	a2;A	J,G;A	N,(D)(G*1);a2:
X
a3:A	J,G;u	DIB,(D)(G*1);A	N,G;AM$16,N;F	2(J),H;u	DIB,(D)(H*1);AM$8,G;F	1(J),H;u	CL,(D)(H*1)
X

TEXT ·Fn27714(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$128,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$14,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27716(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$128,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$14,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27726(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$128,O;A$64,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$13,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27727(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$128,O;A$64,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$13,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27735(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$64,O;A$128,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$13,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27736(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$64,O;A$128,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$13,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27744(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$64,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$12,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27745(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$64,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$12,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27753(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$64,O;A$32,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$11,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27754(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$64,O;A$32,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$11,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27762(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$32,O;A$64,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$11,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27763(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$32,O;A$64,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$11,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27771(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$32,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$10,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27772(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$32,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$10,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27780(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$32,O;A$16,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$9,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27781(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$32,O;A$16,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$9,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27789(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A$32,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$9,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27790(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A$32,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$9,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27798(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$8,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27799(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$8,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27807(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A$8,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$7,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27808(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A$8,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$7,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27816(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$8,O;A$16,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$7,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27817(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$8,O;A$16,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$7,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn2782(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;V$-32,G;A	G,36a;A	G,80(D);B D,(f);L ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,G;F-12(G),I;A$9066992,(H)(I*1);F-16(G),I;A$8466471,(H)(I*1);V$-16,G;A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;B	·_consts+152(SB),I;A(H)(I*1),I;A	32a,N;V$-28,N;A	I,(H)(N*1);A	36a,G;A	G,I;A$8742443,(H)(I*1);A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B D,(f);L ·gcasmFwdFn9008(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:A	32a,D;A	D,80(G)
X

TEXT ·Fn27825(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$8,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$6,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27826(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$8,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$6,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27834(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$8,O;A$4,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$5,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27835(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$8,O;A$4,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$5,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27843(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$4,O;A$8,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$5,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27844(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$4,O;A$8,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$5,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27852(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$4,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$4,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27853(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$4,O;A	O,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$4,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27861(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$4,O;A$16,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$6,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27862(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$4,O;A$16,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$6,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27870(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A$4,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$6,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27871(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A$4,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$6,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27879(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$8,O;A$32,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$8,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27880(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$8,O;A$32,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$8,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27888(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$32,O;A$8,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$8,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27889(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$32,O;A$8,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$8,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27897(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A$64,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$10,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27898(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$16,O;A$64,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$10,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27906(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$64,O;A$16,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;g$8,S;l$4,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$2,S;l$2,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$10,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn27907(SB),$112-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),Z;A	Z,84a;F-16(Z),Q;A	Q,88a;F-32(Z),Q;A	Q,80(D);F-24(Z),S;A	S,92a;B$0,(H)(S*1);A	Q,S;B	S,96a;B$0,(H)(S*1);F-24(Z),P;A$64,O;A$16,c;A	Q,Z;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Q;A	92a,S;B(S)(Q*1),S;AD$-128,S;l$8,S
A	l4+24(FP),W
A	W,W;A	S,(Q)(W*1);B	96a,S;B(S)(Q*1),S;g$8,S;l$4,S;B	W,D;A	84a,W;F-4(W),G;A	G,G;A	S,(Q)(G*1);A	88a,S;A	S,80(H);F-4(W),S;g	Q,S;C(S),S;A(Q)(D*1),Q;A	W,80(H);AE	S,S;l$10,S;AD	S,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28064(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$4,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(Q)(W*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$4,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28066(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$4,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(Q)(W*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$4,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28072(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$4,O;A$8,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$5,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28073(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$4,O;A$8,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$5,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28078(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$8,O;A$4,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$5,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28079(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$8,O;A$4,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$5,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28084(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$8,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$6,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28085(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$8,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$6,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28090(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$8,O;A$16,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$7,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28091(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$8,O;A$16,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$7,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28096(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A$8,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$7,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28097(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A$8,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$7,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28102(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$8,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28103(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(Q)(W*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$8,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28108(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A$32,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$9,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28109(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A$32,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$9,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28114(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$32,O;A$16,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$9,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28115(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$32,O;A$16,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$9,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28120(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$32,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$10,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28121(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$32,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$10,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28126(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$32,O;A$64,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$11,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28127(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$32,O;A$64,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$11,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28132(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$64,O;A$32,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$11,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28133(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$64,O;A$32,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$11,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28138(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$64,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$12,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28139(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$64,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$12,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28144(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$64,O;A$128,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$13,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28145(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$64,O;A$128,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$13,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28150(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$128,O;A$64,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$13,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28151(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$128,O;A$64,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$13,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28156(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$128,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$14,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28157(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$128,O;A	O,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$14,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28162(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$4,O;A$16,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$6,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28163(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$4,O;A$16,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$6,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28168(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A$4,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$6,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28169(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A$4,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$6,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28174(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$8,O;A$32,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$8,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28175(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$8,O;A$32,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(Q)(W*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$8,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28180(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$32,O;A$8,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$8,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28181(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$32,O;A$8,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(Q)(W*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$8,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28186(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A$64,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$10,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28187(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$16,O;A$64,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$10,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28192(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$64,O;A$16,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$2,W;l$2,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;g$8,W;l$4,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$10,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn28193(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),P;A	P,84a;F-16(P),H;A	H,88a;F-32(P),H;A	H,92a;A	H,80(D);F-24(P),Z;A$64,O;A$16,c;A	H,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Q;A	84a,S;F-24(S),W;B(W)(Q*1),W;g$8,W;l$4,W;F-4(S),D;A	D,D;A	W,(Q)(D*1);A	92a,W;A	W,W;B(W)(Q*1),W;AD$-128,W;l$8,W;A	S,D
A	l4+24(FP),S
A	S,S;A	W,(Q)(S*1);A	88a,W;A	W,80(H);F-4(D),W;g	Q,W;C(W),W;A(Q)(S*1),Q;A	D,80(H);AE	W,W;l$10,W;AD	W,Q;w	Q,Q;AA	a0;R	Q,Q;a0:A	Q,D
A D,r0+32(FP)
X

TEXT ·Fn2866(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	7(G),H;U(D)(H*1),H;A	J,I;u	DL,(D)(I*1);F	6(G),H;U(D)(H*1),H;F	1(J),I;u	DL,(D)(I*1);F	5(G),H;U(D)(H*1),H;F	2(J),I;u	DL,(D)(I*1);F	4(G),H;U(D)(H*1),H;F	3(J),I;u	DL,(D)(I*1);F	3(G),H;U(D)(H*1),H;F	4(J),I;u	DL,(D)(I*1);F	2(G),H;U(D)(H*1),H;F	5(J),I;u	DL,(D)(I*1);F	1(G),H;U(H)(D*1),H;F	6(J),I;u	DL,(D)(I*1);A	G,G;U(D)(G*1),G;F	7(J),H;u	CL,(D)(H*1)
X

TEXT ·Fn29055(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;M	G,G;d	a0;F	28(J),G;A(G)(H*1),I;V	I,I;A	I,(H)(G*1);a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F	16(J),G;A(G)(H*1),I;M	I,I;d	a1;A	G,36a;F-4(I),G;A	G,G;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;A	36a,G
A	l0+8(FP),J
a1:A$0,(H)(G*1);F	20(J),G;A(G)(H*1),I;M	I,I;d	a2;A	G,36a;F-4(I),G;A	G,G;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;A	36a,G
A	l0+8(FP),J
a2:A$0,(H)(G*1);F	24(J),G;A(G)(H*1),I;M	I,I;d	a3;A	G,36a;F-4(I),G;A	G,G;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;A	36a,G
A	l0+8(FP),J
a3:A$0,(H)(G*1);F	28(J),G;A(H)(G*1),I;M	I,I;d	a4;A	G,36a;F-4(I),G;A	G,G;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),H;A	36a,G;a4:A$0,(H)(G*1)
X

TEXT ·Fn29056(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A(H)(G*1),I;M	I,I;d	a0;B	H,40a;F-4(I),H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	40a,H
A	l0+8(FP),J
a0:A$0,(G)(H*1);F	4(J),H;A(H)(G*1),I;M	I,I;d	a1;A	H,36a;F-4(I),H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H
A	l0+8(FP),J
a1:A$0,(G)(H*1);F	8(J),H;A(H)(G*1),I;M	I,I;d	a2;A	H,36a;F-4(I),H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H
A	l0+8(FP),J
a2:A$0,(G)(H*1);F	12(J),H;A(H)(G*1),I;M	I,I;d	a3;A	H,36a;F-4(I),H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H
A	l0+8(FP),J
a3:A$0,(G)(H*1);F	16(J),H;A(H)(G*1),I;M	I,I;d	a4;A	H,36a;F-4(I),H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;A	36a,H;a4:A$0,(G)(H*1)
X

TEXT ·Fn2908(SB),$248-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	80(G),I;U(I)(H*1),N;F-16(N),I;At	I;M	I,I;d	a0
A	G,l1+12(FP)
B	H,232a;F(N)(G*1),J;F	64(J),J;A	I,G;A	G,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l1+12(FP),G
B	232a,H
A	l0+8(FP),J
a0:F	64(G),D;A	D,D;U(H)(D*1),D;F	16(G),I;u	AL,(H)(I*1);A	G,N;U(H)(N*1),O;R	D,O;F	32(G),D;u	R8B,(H)(D*1);F	65(G),O;U(O)(H*1),O;F	17(G),c;u	R8B,(H)(c*1);F	1(G),P;U(P)(H*1),Z;R	O,Z;F	33(G),O;u	R11B,(H)(O*1);F	66(G),Z;U(Z)(H*1),Z;F	18(G),Q;u	R11B,(H)(Q*1);F	2(G),S;A	S,228a;U(S)(H*1),W;R	Z,W;F	34(G),Z;A	Z,224a;u	R15B,(H)(Z*1);F	67(G),W;U(W)(H*1),W;F	19(G),J;A	J,220a;u	R15B,(H)(J*1);F	3(G),J;A	J,216a;U(J)(H*1),J;R	W,J;F	35(G),W;A	W,212a;u	BL,(H)(W*1);F	68(G),J;U(J)(H*1),J;F	20(G),W;A	W,208a;u	BL,(H)(W*1);F	4(G),W;A	W,204a;U(W)(H*1),W;R	J,W;F	36(G),J;A	J,200a;u	R15B,(H)(J*1);F	69(G),W;U(W)(H*1),W;F	21(G),J;A	J,196a;u	R15B,(H)(J*1);F	5(G),J;A	J,192a;U(J)(H*1),J;R	W,J;F	37(G),W;A	W,188a;u	BL,(H)(W*1);F	70(G),J;U(J)(H*1),J;F	22(G),W;A	W,184a;u	BL,(H)(W*1);F	6(G),W;A	W,180a;U(W)(H*1),W;R	J,W;F	38(G),J;A	J,176a;u	R15B,(H)(J*1);F	71(G),W;U(W)(H*1),W;F	23(G),J;A	J,172a;u	R15B,(H)(J*1);F	7(G),J;A	J,168a;U(J)(H*1),J;R	W,J;F	39(G),W;A	W,164a;u	BL,(H)(W*1);F	72(G),J;U(J)(H*1),J;F	24(G),W;A	W,160a;u	BL,(H)(W*1);F	8(G),W;A	W,156a;U(H)(W*1),W;R	J,W;F	40(G),J;A	J,152a;u	R15B,(H)(J*1);F	73(G),W;U(W)(H*1),W;F	25(G),J;A	J,148a;u	R15B,(H)(J*1);F	9(G),J;A	J,144a;U(J)(H*1),J;R	W,J;F	41(G),W;A	W,140a;u	BL,(H)(W*1);F	74(G),J;U(J)(H*1),J;F	26(G),W;A	W,136a;u	BL,(H)(W*1);F	10(G),W;A	W,132a;U(W)(H*1),W;R	J,W;F	42(G),J;A	J,128a;u	R15B,(H)(J*1);F	75(G),W;U(W)(H*1),W;F	27(G),J;A	J,124a;u	R15B,(H)(J*1);F	11(G),J;A	J,120a;U(J)(H*1),J;R	W,J;F	43(G),W;A	W,116a;u	BL,(H)(W*1);F	76(G),J;U(J)(H*1),J;F	28(G),W;A	W,112a;u	BL,(H)(W*1);F	12(G),W;A	W,108a;U(W)(H*1),W;R	J,W;F	44(G),J;A	J,104a;u	R15B,(H)(J*1);F	77(G),W;U(W)(H*1),W;F	29(G),J;A	J,100a;u	R15B,(H)(J*1);F	13(G),J;A	J,96a;U(J)(H*1),J;R	W,J;F	45(G),W;A	W,92a;u	BL,(H)(W*1);F	78(G),J;U(J)(H*1),J;F	30(G),W;A	W,88a;u	BL,(H)(W*1);F	14(G),W;A	W,84a;U(W)(H*1),W;R	J,W;F	46(G),J;A	J,80a;u	R15B,(H)(J*1);F	79(G),W;U(W)(H*1),W;F	31(G),J;A	J,76a;u	R15B,(H)(J*1);F	15(G),J;A	J,72a;U(J)(H*1),J;R	W,J;F	47(G),W;A	W,68a;u	BL,(H)(W*1);R	J,J;R	J,J;A	J,52a;Y	a2;a1:V	Z,J;AH	Z;A	228a,S;A	68a,W;A	Z,52a;A	224a,Z;a2:U	BL,J;A	D,56a;R	D,D;A	D,48a;A	56a,D;Y	a4;a3:F	3(W),Z;A	228a,S;A	68a,W;A	Z,48a;A	224a,Z;a4:A	48a,W;F(G)(W*1),Z;B	·_consts+160(SB),S;V	S,J;U(H)(J*1),J;A	Z,Z;U(H)(Z*1),S;R	J,S;u	R13B,(H)(Z*1);F(W)(G*1),J;F	1(J),J;U	R13B,Z;B	·_consts+160(SB),S;V	S,Z;U(H)(Z*1),Z;A	J,J;U(H)(J*1),S;R	Z,S;u	R13B,(H)(J*1);F(W)(G*1),J;F	2(J),J;U	R13B,Z;B	·_consts+160(SB),S;V	S,Z;U(H)(Z*1),Z;A	J,J;U(H)(J*1),S;R	S,Z;u	R11B,(H)(J*1);U	R11B,J;K	W,$45;T	a3;A	52a,Z;K	Z,$17;T	a1;A	Q,64a;F	63(G),J;A	J,60a;U(H)(J*1),Z;R	S,S;Y	a6;a5:V$2,S;A	60a,J;A	64a,Q;a6:F(S)(G*1),W;F	48(W),W;A	W,W;U(W)(H*1),J;F(S)(G*1),Q;F	64(Q),Q;A	Q,Q;U(Q)(H*1),Q;U	R11B,Z;R	Q,Z;B	·_consts+160(SB),Q;V	Q,Z;U(H)(Z*1),Z;R	J,Z;u	R11B,(H)(W*1);F(S)(G*1),J;F	49(J),J;A	J,J;U(J)(H*1),Q;F(S)(G*1),W;F	65(W),W;A	W,W;U(W)(H*1),W;R	W,Z;U	R11B,Z;B	·_consts+160(SB),W;V	W,Z;U(H)(Z*1),Z;R	Q,Z;u	R11B,(H)(J*1);K	S,$14;T	a5;F	48(G),J;A	J,J;U(H)(J*1),J;u	BL,(H)(I*1);U(H)(N*1),I;R	J,I;u	SIB,(H)(D*1);F	49(G),D;U(D)(H*1),D;u	AL,(H)(c*1);U(P)(H*1),J;R	D,J;u	BL,(H)(O*1);F	50(G),D;U(D)(H*1),D;A	64a,J;u	AL,(H)(J*1);A	228a,J;U(J)(H*1),J;R	D,J;A	224a,D;u	BL,(H)(D*1);F	51(G),D;U(D)(H*1),D;A	220a,J;u	AL,(H)(J*1);A	216a,J;U(J)(H*1),J;R	D,J;A	212a,D;u	BL,(H)(D*1);F	52(G),D;U(D)(H*1),D;A	208a,J;u	AL,(H)(J*1);A	204a,J;U(J)(H*1),J;R	D,J;A	200a,D;u	BL,(H)(D*1);F	53(G),D;U(D)(H*1),D;A	196a,J;u	AL,(H)(J*1);A	192a,J;U(J)(H*1),J;R	D,J;A	188a,D;u	BL,(H)(D*1);F	54(G),D;U(D)(H*1),D;A	184a,J;u	AL,(H)(J*1);A	180a,J;U(J)(H*1),J;R	D,J;A	176a,D;u	BL,(H)(D*1);F	55(G),D;U(D)(H*1),D;A	172a,J;u	AL,(H)(J*1);A	168a,J;U(J)(H*1),J;R	D,J;A	164a,D;u	BL,(H)(D*1);F	56(G),D;U(D)(H*1),D;A	160a,J;u	AL,(H)(J*1);A	156a,J;U(H)(J*1),I;R	D,I;A	152a,D;u	SIB,(H)(D*1);F	57(G),D;U(D)(H*1),D;A	148a,I;u	AL,(H)(I*1);A	144a,I;U(I)(H*1),I;R	D,I;A	140a,D;u	SIB,(H)(D*1);F	58(G),D;U(D)(H*1),D;A	136a,I;u	AL,(H)(I*1);A	132a,I;U(I)(H*1),I;R	I,D;A	128a,I;u	AL,(H)(I*1);F	59(G),D;U(D)(H*1),D;A	124a,I;u	AL,(H)(I*1);A	120a,I;U(I)(H*1),I;R	I,D;A	116a,I;u	AL,(H)(I*1);F	60(G),D;U(D)(H*1),D;A	112a,I;u	AL,(H)(I*1);A	108a,I;U(I)(H*1),I;R	I,D;A	104a,I;u	AL,(H)(I*1);F	61(G),D;U(D)(H*1),D;A	100a,I;u	AL,(H)(I*1);A	96a,I;U(I)(H*1),I;R	I,D;A	92a,I;u	AL,(H)(I*1);F	62(G),D;U(D)(H*1),D;A	88a,I;u	AL,(H)(I*1);A	84a,I;U(I)(H*1),I;R	I,D;A	80a,I;u	AL,(H)(I*1);A	60a,D;U(H)(D*1),I;A	76a,O;u	SIB,(H)(O*1);A	72a,O;U(O)(H*1),O;R	O,I;A	68a,O;u	SIB,(H)(O*1);R	I,I;R	O,O;Y	a8;a7:V	O,I;AH	O;a8:U	SIB,I;R	c,c;Y	aa;a9:V$3,c;aa:F(G)(c*1),P;B	·_consts+160(SB),Z;V	Z,I;U(H)(I*1),I;A	P,P;U(H)(P*1),Z;R	I,Z;u	R11B,(H)(P*1);F(c)(G*1),I;F	1(I),I;U	R11B,P;B	·_consts+160(SB),Z;V	Z,P;U(H)(P*1),P;A	I,I;U(H)(I*1),Z;R	P,Z;u	R11B,(H)(I*1);F(c)(G*1),I;F	2(I),I;U	R11B,P;B	·_consts+160(SB),Z;V	Z,P;U(H)(P*1),P;A	I,I;U(H)(I*1),Z;R	P,Z;u	R11B,(H)(I*1);U	R11B,I;K	c,$45;T	a9;K	O,$17;T	a7;U(H)(D*1),D;R	I,I;Y	ac;ab:V$2,I;A	P,D;ac:F(I)(G*1),O;F	48(O),O;A	O,O;U(H)(O*1),c;U	AL,D;R	c,D;B	·_consts+160(SB),P;V	P,D;U(H)(D*1),D;R	D,c;u	R9B,(H)(O*1);F(I)(G*1),D;F	49(D),D;B	·_consts+160(SB),O;A	D,D;U(H)(D*1),P;R	P,c;U	R9B,c;V	c,O;U(H)(O*1),O;R	O,P;u	R10B,(H)(D*1);K	I,$14;T	ab;B(H)(J*1),D
A	l0+8(FP),G
F	8(G),J;B	D,(H)(J*1);B(H)(N*1),D;A	G,G;B	D,(H)(G*1)
X

TEXT ·Fn29096(SB),$0-36
E
B m+0(FP),D
j l0+8(FP),X0
C l1+16(FP),J
C l2+20(FP),G
C l3+24(FP),N
AW	X1,X1;BC	N,X1;SQRTSD	X1,X1;j	·gcf64_4028000000000000(SB),X2;AR	X1,X2;AU	a0;j	·gcf64_4028000000000000(SB),X1;a0:AR	X0,X1;AU	a1;z	X0,X1;a1:AZ	X0,X1;AZ	X0,X2;AW	X0,X0;BC	J,X0;AC	X1,X0;z	X2,X3;AZ	X1,X2;AW	X1,X1;BC	G,X1;AC	X2,X1;AB	X1,X0;Ak	X3,X0;AR	X0,X0;T	a2;JPC	a3;a2:R	G,G;Y	a6;a3:j	·gcf64_c1e0000000000000(SB),X1;AR	X0,X1;AT	a4;A$-2147483648,G;Y	a6;a4:j	·gcf64_41e0000000000000(SB),X1;AR	X1,X0;AT	a5;A$2147483647,G;Y	a6;a5:CVTTSD2SL	X0,G;a6:A	G,D
A D,r0+32(FP)
X

TEXT ·Fn29103(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;B	·_consts+1152(SB),H;V	J,H;A(G)(H*1),H;M	H,H;d	a0;V$-4,H;A	H,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),J
a0:B	·_consts+1152(SB),H;V	J,H;A$0,(G)(H*1);B	·_consts+1160(SB),H;V	J,H;A(G)(H*1),H;M	H,H;d	a1;V$-4,H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),J
a1:B	·_consts+1160(SB),H;V	J,H;A$0,(G)(H*1);B	·_consts+1168(SB),H;V	J,H;A(G)(H*1),H;M	H,H;d	a2;V$-4,H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),J
a2:B	·_consts+1168(SB),H;V	J,H;A$0,(G)(H*1);B	·_consts+1176(SB),H;V	J,H;A(G)(H*1),H;M	H,H;d	a3;V$-4,H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),J
a3:B	·_consts+1176(SB),D;V	J,D;A$0,(G)(D*1)
X

TEXT ·Fn29121(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;B	·_consts+1152(SB),I;V	J,I;B	·_consts+1184(SB),O;V	J,O;A(O)(H*1),O;B	·_consts+1192(SB),c;V	J,c;A(I)(H*1),I;A(c)(H*1),c;M	O,O;d	a0;F	7(O),c;Ar$2,c;q$-2,c;a0:B	·_consts+1200(SB),O;V	O,J;A(J)(H*1),J;V$36,J;g	J,H;C(H),H;A	G,D;B	H,G;A$-1,J;AI	G,J;C	J,J;NOTQ	J;V	c,J;Ar	G,J;Ar	G,D;As	D,J;F(J)(J*8),J;F(I)(J*4),J;Ar	G,N;F(N)(N*8),H;F(J)(H*4),D
A D,r0+24(FP)
X

TEXT ·Fn29160(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;B	H,48a;F	184(J),I;B$0,(H)(I*1);R	G,G;A$176,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l0+8(FP),H
F	232(H),I;B	48a,O;B$0,(O)(I*1);F	224(H),I;B$0,(O)(I*1);F	200(H),I;B$0,(O)(I*1);F	176(H),I;B$4607182418800017408,c;B	c,(O)(I*1);F	208(H),I;B$0,(O)(I*1);V$216,H;B	c,(O)(H*1)
X

TEXT ·Fn29203(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;M	G,G;T	a0;A	J,H;B$0,(D)(H*1);Y	a1;a0:K	G,$1;T	a2;a1:F	8(J),H;B$65536,(D)(H*1);A$65536,I;R	H,H;Y	a3;a2:K	G,$2;T	a4;F	12(J),H;F	8(J),I;A(H)(D*1),H;A(D)(I*1),I;a3:F	20(J),N;A	I,(D)(N*1);F	16(J),I;At	H;A	H,(D)(I*1);a4:F	32(J),H;u	CL,(D)(H*1)
X

TEXT ·Fn29205(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;B	·_consts+1208(SB),I;K	J,$5;A$0,O;A$65536,c;Am	c,O;K	J,$2;Am	c,O;s	O,G;C	O,O;K	J,$1;BB	BL;U	BL,J;F(I)(J*4),J;A	J,J;g	J,H;C(H),H;A	G,D;B	H,G;Ar	G,D;F(N)(D*1),J;K	J,$-4096;A$-4096,I;CMOVLLE	I,J;K	J,$4096;A$4096,I;BG	I,J;AI	G,J;C	J,H;Ah(H)(O*1),D
A D,r0+24(FP)
X

TEXT ·Fn29244(SB),$0-40
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B l3+24(FP),I
n	AL,(D);M	N,N;d	a0;j	·gcf64_3fe999999999999a(SB),X1;Y	a4;a0:B	32(D),D;A	J,H;U(D)(H*1),H;K	H,$8;AN	a1;A$64,H;Y	a2;a1:A$72,H;a2:M	G,G;T	a3;A$64,H;a3:F(J)(H*1),G;A	G,G;g	D,G;F	32(J),H;B(D)(H*1),D;AW	X1,X1;Aq	I,X1;AW	X2,X2;Aq	D,X2;Ak	X2,X1;AC(G),X1;j	·gcf64_3fe999999999999a(SB),X2;AR	X2,X1;AU	a4;j	·gcf64_3fe999999999999a(SB),X1;a4:z	X1,X0
j X0,r0+32(FP)
X

TEXT ·Fn29250(SB),$88-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0;B	32(D),G;F	40(J),H;A(H)(G*1),I;M	I,I;d	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,68a;R	I,I;R	N,N;Y	a3;a0:
X
a1:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);Y	a0;a2:AH	I;V$176,N;a3:A	J,O;A(G)(O*1),O;A(G)(H*1),c;K	O,I;Ag	a7;F(N)(c*1),O;M	O,O;d	a2;A	c,52a;A	O,64a;A	N,56a;A	I,60a;F(N)(c*1),P;F	80(P),P;A	P,P;A(G)(P*1),P;M	P,P;d	a4;F(N)(c*1),H;F	76(H),H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G;A	68a,H
A	l0+8(FP),J
A	60a,I;A	56a,N;A	64a,O;A	52a,c;a4:F(N)(c*1),P;F	68(P),P;A	P,P;A(P)(G*1),P;M	P,P;d	a5;A	P,J;B D,(f);A J,8a;L ·gcasmFwdFn26177(SB)
B	m+0(FP),D
B	32(D),G;A	68a,H
A	l0+8(FP),J
A	60a,I;A	56a,N;A	64a,O;A	52a,c;a5:F(N)(c*1),c;F	72(c),c;A	c,c;A(c)(G*1),G;M	G,G;d	a6;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn26180(SB)
B	m+0(FP),D
A	64a,O;a6:A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn26182(SB)
B	m+0(FP),D
B	32(D),G;B	G,72a;A	64a,J;R	G,G;A$148,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
B	m+0(FP),D
A	68a,H
A	l0+8(FP),J
A	60a,I;A	56a,N;B	72a,G;Y	a2;a7:A	c,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),J
Y	a1

TEXT ·Fn29252(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;d	a1;B	32(D),D;AI$4,N;F(N)(J*1),H;F	8(H),H;A	H,H;A(H)(D*1),H;M	H,H;d	a1;F(N)(J*1),I;F	8(I),I;M	G,G;T	a0;F(N)(J*1),G;F	16(G),G;A	G,G;A(D)(G*1),G;K	G,H;T	a1;a0:F(N)(J*1),G;F	12(G),G;A	G,G;A(G)(D*1),H;F	1(H),N;A	J,J;A(J)(D*1),J;A	I,I;K	J,N;A$0,N;CMOVLLE	J,N;s	N,H;AH	H;A	H,(D)(G*1);AP(D)(I*1);a1:
X

TEXT ·Fn29259(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;A	G,H;A(D)(H*1),H;F	2(J),I;Ah(I)(D*1),N;AV(N),N;F	4(G),O;A(O)(D*1),O;F	8(G),c;A	J,J;Ah(D)(J*1),P;V$12,G;K	O,N;An	N,O;K	H,N;An	H,O;Aj	O,(D)(I*1);A(c)(D*1),H;AV(P),I;A(G)(D*1),G;K	G,I;An	I,G;K	H,I;An	H,G;Aj	G,(D)(J*1)
X

TEXT ·Fn29263(SB),$0-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),c;F-16(c),P;A	P,80(D);A	J,P;AJ(P)(H*1),P;A	G,Z;AJ(Z)(H*1),Z;s	Z,P;F-4(c),Z;Aj	P,(H)(Z*1);V$2,J;AJ(J)(H*1),J;V$2,G;AJ(G)(H*1),G;s	G,J;F-2(c),G;Aj	J,(H)(G*1);F-4(c),J;A	I,P;A(P)(H*1),P;A	J,J;g	H,J;AV(J),J;F(P)(J*4),P;A	P,P;A(P)(H*1),P;M	J,J;d	a0;A$8,J;Y	a1;a0:R	J,J;a1:g	H,G;AV(G),G;V	N,J;V$4,I;A(I)(H*1),I;F(I)(G*4),I;A	I,I;M	G,G;Aa	CL;U	CL,G;F(J)(G*4),G;A	G,G;V(H)(G*1),P;V(H)(I*1),P;A	c,80(D);As	O,P;F	64(P),D;Ar$7,D
A D,r0+32(FP)
X

TEXT ·Fn29360(SB),$32-40
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
C l6+32(FP),P
C l7+36(FP),Z
B	32(D),Q;B	·_consts+1216(SB),S;V	S,I;U(I)(Q*1),I;F-1(I),W;M	W,P;T	a0;V	S,c;U(c)(Q*1),c;q	Z,W;V	W,c;K	I,c;AY	a0;A	N,I;A(I)(Q*1),I;F	8(N),c;A(c)(Q*1),c;F	284(J),S;g	S,Q;C(Q),Q;B	64(D),S;s	I,P;C	O,I;s	c,Z;A	G,H;B	I,G;Ar	G,P;Ar	G,Z;k	S,Q;AG	a3;B	56(D),I;v$4,Q;B(I)(Q*1),O;B	8(I)(Q*1),I;B	Ty16(SB),J;k	O,J;T	a2
B	D,m+0(FP)
B(I),O;A	H,J;A	P,G;A	Z,N;B	I,H;L	O
B	m+0(FP),I
K	40(I),$0;T	a1;a0:
X
a1:
X
a2:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);AF	D,D

TEXT ·Fn29394(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;B	·_consts+1216(SB),c;V	O,c;U(c)(H*1),c;M	c,c;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
A	O,l4+24(FP)
B	H,48a;B	·_consts+1040(SB),O;V	J,O;B	·_consts+1224(SB),P;F(P)(I*2),I;A	I,I;U(H)(I*1),G;V(H)(O*1),N;A	N,J;A	c,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	48a,H
A	l0+8(FP),J
A	l3+20(FP),I
A	l4+24(FP),O
a0:B	·_consts+1232(SB),c;V	c,O;U(O)(H*1),N;M	N,N;d	a1;B	·_consts+1240(SB),O;F(O)(I*2),I;A	I,I;U(H)(I*1),H;q$31,G;F(G)(J*1),J;F	4220(J),J;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);a1:
X

TEXT ·Fn29420(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	G,G;Aw$240,N,I;V$204,J;V(H)(G*1),I;A(H)(J*1),G;M	N,N;Al	a0;V$4,G;A(G)(H*1),G;K	G,I;AU	a1;R	I,I;Y	a1;a0:A	G,G;A(G)(H*1),G;K	G,I;AG	a1;R	I,I;a1:A	I,D
A D,r0+24(FP)
X

TEXT ·Fn29446(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;M	G,G;A$0,I;An	G,I;R	D,D;Y	a1;a0:V$56,J;AH	D;a1:K	D,I;d	a2;A	J,G;A(G)(H*1),G;K	G,N;AY	a0;F	4(J),G;A	G,G;A(G)(H*1),G;K	G,N;Al	a0;Y	a3;a2:A$-1,D;a3:
A D,r0+24(FP)
X

TEXT ·Fn29525(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	J,D;A$4,J;A D,(f);A J,4a;L Hp283(SB);C 8a,D
A	l0+8(FP),G
F-256(G),H;At	H;A	G,I;At	G
A	l2+16(FP),N
K	N,H;Ad	N,H;K	N,I;Ad	I,H
A	l1+12(FP),I
s	I,H;A	H,N;Ar$31,H;A	N,O;R	H,N;s	H,N;F(D)(N*1),H;q	G,H;A	H,G;At	H;M	O,O;Ad	H,G;F(I)(G*1),D;K	D,$1;A$1,G;CMOVLLE	G,D
A D,r0+24(FP)
X

TEXT ·Fn29548(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	·_consts+1248(SB),I;V	G,I;U(I)(H*1),I;B	·_consts+1256(SB),N;V	G,N;U(N)(H*1),N;K	N,I;Ay	I,N;U	DIB,I;K	I,$7;BH	DIB;U	DIB,N;K	J,$2;Aa	R8B;U	R8B,O;q	O,N;K	J,$2;T	a0;K	I,$8;AT	a0;AI$4,G;B	·_consts+1264(SB),J;V	J,G;A(H)(G*1),G;M	G,G;BB	CL;U	CL,N;a0:A	N,D
A D,r0+16(FP)
X

TEXT ·Fn29604(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;B	H,80a;F	320(G),I;A	N,(H)(I*1);B	·_consts+1272(SB),I;V	J,I;U(I)(H*1),I;F	360(G),O;u	SIB,(H)(O*1);B	·_consts+1280(SB),I;V	J,I;A(H)(I*1),I;A(I)(H*1),H;A	G,J;A	H,G;A$160,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);B	·_consts+1280(SB),H
A	l0+8(FP),I
V	I,H;B	80a,O;A(O)(H*1),H;A(H)(O*1),H;F	16(H),c;A	c,c;g	O,c;V$17,H;g	O,H;AK(H),H;AK(c),c;M	H,H;Ag	a0;K	c,$5;SETLT	AL;U	AL,D;K	H,$5;SETCC	CL;U	CL,G;M	D,G;T	a1;R	D,D;Y	a3;a0:
A	l1+12(FP),D
F	160(D),G;F	184(D),H;F	176(D),J;F	168(D),N;A	G,G;F	192(D),P;A	P,76a;F	236(D),Z;A	Z,72a;F	200(D),Q;A	Q,68a;F	204(D),S;A	S,64a;F	212(D),W;A	W,60a;F	220(D),W;A	W,56a;V$228,D;A	D,52a;AK	R9B,c;U	R9B,c;A	c,48a;AI$5,c;F(c)(I*1),D;F	11376(D),D;F(c)(I*1),W;F	11400(W),W;A	W,W;B(O)(W*1),W;F(c)(I*1),S;F	11392(S),S;A	S,S;F(c)(I*1),c;F	11384(c),c;A	c,c;A	D,D;A	48a,Q;F(I)(Q*8),Z;F	12304(Z),Z;A	Z,Z;F(I)(Q*2),P;F	12600(P),P;A	P,P;F(I)(Q*1),Q;F	12536(Q),Q;A	Q,Q;B	W,(O)(H*1);B(O)(S*1),H;B	H,(O)(J*1);B(O)(c*1),H;B	H,(O)(N*1);B(O)(D*1),D;B	D,(O)(G*1);B(O)(Z*1),D;A	76a,G;B	D,(O)(G*1);AJ(O)(P*1),D;A	72a,G;Aj	D,(O)(G*1);U(O)(Q*1),D;A	68a,G;u	AL,(O)(G*1);B	·_consts+1296(SB),D;V	I,D;B(O)(D*1),D;A	64a,G;B	D,(O)(G*1);B	·_consts+1304(SB),D;V	I,D;B(O)(D*1),D;A	60a,G;B	D,(O)(G*1);B	·_consts+1312(SB),D;V	I,D;B(O)(D*1),D;A	56a,G;B	D,(O)(G*1);B	·_consts+1320(SB),D;V	I,D;B(O)(D*1),D;A	52a,G;B	D,(O)(G*1)
X
a1:F(c)(H*4),c;F-13(c),c;Y	a0;a2:AH	D;a3:K	D,$9;d	a1;B	·_consts+1288(SB),G;V	D,G;U(G)(O*1),G;U	R9B,J;K	G,J;T	a2;B	·_consts+1328(SB),G;V	D,G;U(G)(O*1),G;U	DL,J;K	G,J;T	a2;F	20(D),c;Y	a0

TEXT ·Fn29645(SB),$144-32
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
n	AL,(D);M	N,N;d	al;B	32(D),H;A	I,I;A(I)(H*1),N;M	N,N;T	ak;F	24(G),N;B	·_consts+1336(SB),P;V	O,P;B	·_consts+1344(SB),Z;V	O,Z;A	80(D),Q;F-16(Q),S;B(H)(N*1),N;U(P)(H*1),P;U(Z)(H*1),Z;A	S,80(D);B	·_consts+1352(SB),W;V	J,W;A(W)(H*1),W;V$140,W;U(W)(H*1),W;AQ$3,W;AN	a0;B	·_consts+1360(SB),W;V	J,W;A(W)(H*1),W;V$-5,W;Y	a1;a0:A$3,W;a1:
A	O,l4+24(FP)
F	8(G),O;w	N,N;T	a2;A	O,J;B$0,(H)(J*1);A	G,J;A$0,(H)(J*1);Y	aj;a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	c,l5+28(FP)
B	I,128a;B	N,112a;A	O,84a;A	Q,92a;As	Z,P;F	68(J),Z;A(Z)(H*1),Z;V$2,Z;g	Z,H;AV(H),H;C	W,Z;B	Z,G;Ar	G,H;A	P,P;AW	X1,X1;Aq	P,X1;j	X1,104a;AW	X0,X0;Aq	N,X0;Ak	X1,X0;K	H,$1;Ag	a3;A	H,G;AW	X2,X2;Aq	G,X2;AC	X2,X2;Y	a4;a3:j	·gcf64_3ff0000000000000(SB),X2;a4:
B	D,m+0(FP)
A	S,88a;A	S,G;B	G,120a;j	X0,96a;z	X0,X1;Ak	X2,X1;z	X1,X0;B D,(f);j X0,8a;L ·gcasmFwdFn37884(SB);j 16a,X0
B	m+0(FP),D
A	l4+24(FP),J
z	X0,X1;A	88a,G;j	96a,X0;B D,(f);A J,8a;j X0,16a;j X1,24a;A G,32a;L ·gcasmFwdFn29535(SB)
B	m+0(FP),G
B	32(G),H;B	120a,J;j(H)(J*1),X1;j	104a,X2;AC	X2,X1;AW	X3,X3;AR	X1,X3;AG	a5;AW	X1,X1;a5:j	·gcf64_3fe0000000000000(SB),X0;AB	X0,X1;AR	X1,X1;T	a6;JPC	a7;a6:R	D,D;Y	aa;a7:j	·gcf64_c1e0000000000000(SB),X4;AR	X1,X4;AT	a8;A$-2147483648,D;Y	aa;a8:j	·gcf64_41e0000000000000(SB),X4;AR	X4,X1;AT	a9;A$2147483647,D;Y	aa;a9:CVTTSD2SL	X1,D;aa:M	D,D;T	ab;B	112a,D;v$4,D;A	92a,J;B	D,P;R	I,I;Y	ai;ab:A	92a,J;F-8(J),I;j(H)(I*1),X1;j	96a,X4;AC	X4,X1;AC	X2,X1;AR	X1,X3;AG	ac;AW	X1,X1;ac:AB	X0,X1;AR	X1,X1;T	ad;JPC	ae;ad:R	I,I;Y	ah;ae:j	·gcf64_c3e0000000000000(SB),X0;AR	X1,X0;AT	af;B$-9223372036854775808,I;Y	ah;af:j	·gcf64_43e0000000000000(SB),X0;AR	X0,X1;AT	ag;B$9223372036854775807,I;Y	ah;ag:CVTTSD2SQ	X1,I;ah:B	·_consts+1368(SB),N
A	l0+8(FP),O
V	O,N;g	H,N;C(N),N;B	I,O;v$7,I;B	112a,c;B	c,P;v$11,c;v$4,P;C	D,Z;AE	Z,N;g$256,N;SARQ$9,N;g	N,I;k	c,I;CMOVQGT	O,P;A$0,I;An	D,I;ai:A	84a,D;A	D,D;B	P,(H)(D*1)
A	l1+12(FP),D
A	D,N;A	I,(H)(N*1);B	128a,I
A	l5+28(FP),c
A	J,Q;A	D,N;B	G,D;A	N,G;aj:A	Q,80(D);A(H)(I*1),D;M	D,D;d	al;ak:A	G,D;A$0,(H)(D*1);F	8(G),D;AI$4,c;A	c,G;B	G,(H)(D*1);al:
X

TEXT ·Fn29681(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;A(I)(H*1),I;F(I)(G*4),G;B	·_consts+1376(SB),N;V	N,G;A(G)(H*1),G;F(I)(G*4),N;B	·_consts+1384(SB),O;V	O,N;A(N)(H*1),N;B	·_consts+1392(SB),O;V	J,O;A(O)(H*1),O;K	O,N;T	a0;B	·_consts+1400(SB),N;V	N,J;V	I,G;B	·_consts+1408(SB),I;V	I,G;U(H)(G*1),G;A(J)(H*1),H;K	H,G;BB	CL;U	CL,G;Y	a1;a0:R	G,G;a1:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn29862(SB),$0-32
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
n	AL,(D);M	I,I;Ag	a0;B	32(D),D;R	H,H;Y	a2;a0:
X
a1:V	O,H;AP	I;V$4,c;a2:F(N)(H*1),P;A	P,P;U(P)(D*1),P;F(J)(H*1),Z;A	Z,Z;U(Z)(D*1),Z;F(G)(H*1),Q;A	Q,Q;U(Q)(D*1),Q;A	c,S;AI$16,Z;AI$8,Q;AO	Z,Q;AO	P,Q;AO$-16777216,Q;A	Q,(D)(S*1);K	I,$1;T	a1;Y	a0

TEXT ·Fn29941(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	G,G;Ag	a0;B	32(D),D;A	J,H;Y	a2;a0:
X
a1:V$3,N;a2:A	J,I;A(D)(I*1),I;F	2(N),O;A	O,O;u	SIB,(D)(O*1);A	I,O;AM$8,I;F	1(N),c;A	c,c;u	SIB,(D)(c*1);AM$16,O;A	N,I;u	R8B,(D)(I*1);V$4,J;F(H)(G*4),I;K	I,J;AU	a1;Y	a0

TEXT ·Fn29945(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	G,G;Ag	a0;B	32(D),D;A	J,H;Y	a2;a0:
X
a1:V$3,N;a2:A	J,I;A(D)(I*1),I;A	N,O;u	SIB,(D)(O*1);A	I,O;AM$16,I;F	2(N),c;A	c,c;u	SIB,(D)(c*1);AM$8,O;F	1(N),I;A	I,I;u	R8B,(D)(I*1);V$4,J;F(H)(G*4),I;K	I,J;AU	a1;Y	a0

TEXT ·Fn30127(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;F	2216(J),H;A	H,H;B	H,56a;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	56a,H;B$0,(G)(H*1)
A	l0+8(FP),H
F	2132(H),I;A(I)(G*1),N;M	N,N;d	a0;F	2136(H),O;A(O)(G*1),O;A	N,N;A	O,(G)(N*1);a0:F	2140(H),N;A$0,(G)(N*1);F	2136(H),N;F	2128(H),O;F	2128(H),c;A(c)(G*1),P;A	P,(G)(N*1);A	O,(G)(I*1);A$0,(G)(c*1);M	P,P;d	a2;A	N,52a;Y	ag;a1:
X
a2:F	2156(H),I;A(I)(G*1),N;M	N,N;d	a3;F	2160(H),O;A(G)(O*1),O;A	N,N;A	O,(G)(N*1);a3:F	2164(H),N;A$0,(G)(N*1);F	2160(H),N;F	2152(H),O;F	2152(H),c;A(c)(G*1),P;A	P,(G)(N*1);A	O,(G)(I*1);A$0,(G)(c*1);M	P,P;d	a4;A	N,52a;Y	ae;a4:F	2180(H),I;A(I)(G*1),N;M	N,N;d	a5;F	2184(H),O;A(G)(O*1),O;A	N,N;A	O,(G)(N*1);a5:F	2188(H),N;A$0,(G)(N*1);F	2184(H),N;F	2176(H),O;F	2176(H),c;A(c)(G*1),P;A	P,(G)(N*1);A	O,(G)(I*1);A$0,(G)(c*1);M	P,P;d	a6;A	N,52a;Y	ac;a6:F	2204(H),I;A(I)(G*1),N;M	N,N;d	a7;F	2208(H),O;A(G)(O*1),O;A	N,N;A	O,(G)(N*1);a7:F	2212(H),N;A$0,(G)(N*1);F	2208(H),N;F	2200(H),O;F	2200(H),c;A(c)(G*1),P;A	P,(G)(N*1);A	O,(G)(I*1);A$0,(G)(c*1);M	P,P;d	a8;A	N,52a;Y	aa;a8:V$24,H;A	H,52a;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,H;B$0,(G)(H*1)
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);Y	a1;a9:A	I,P;aa:A	P,H;A(G)(H*1),G;A	G,36a;A	P,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,H;A	36a,I;A	I,(G)(H*1);M	I,I;T	a9
A	l0+8(FP),H
Y	a8;ab:A	I,P;ac:A	P,H;A(G)(H*1),G;A	G,40a;A	P,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,H;A	40a,I;A	I,(G)(H*1);M	I,I;T	ab
A	l0+8(FP),H
Y	a6;ad:A	I,P;ae:A	P,H;A(G)(H*1),G;A	G,44a;A	P,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,H;A	44a,I;A	I,(G)(H*1);M	I,I;T	ad
A	l0+8(FP),H
Y	a4;af:A	I,P;ag:A	P,H;A(G)(H*1),G;A	G,48a;A	P,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,H;A	48a,I;A	I,(G)(H*1);M	I,I;T	af
A	l0+8(FP),H
Y	a2

TEXT ·Fn30169(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	16(J),H;B(H)(D*1),I;F	16(G),N;B(N)(D*1),O;B	O,(D)(H*1);F	8(J),H;B(H)(D*1),O;F	8(G),c;B(c)(D*1),P;B	P,(D)(H*1);A	J,H;B(H)(D*1),J;A	G,G;B(G)(D*1),P;B	P,(D)(H*1);B	J,(D)(G*1);B	I,(D)(N*1);B	O,(D)(c*1)
X

TEXT ·Fn30181(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0
B	D,m+0(FP)
B	32(D),G;F	8(J),H;A	H,44a;A(H)(G*1),H;A	H,32a;A	J,H;B	H,48a;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	44a,H;A$0,(G)(H*1);B	48a,H;A$0,(G)(H*1);A	32a,H;M	H,H;T	a2;a0:
X
a1:
B	m+0(FP),D
B	32(D),I;A	G,H;B	I,G;a2:A	H,36a;F	8(H),I;A(G)(I*1),I;A	I,40a;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	36a,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);A	40a,G;M	G,G;T	a1;Y	a0

TEXT ·Fn302(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(J),I;U(I)(H*1),I;K	I,$8;T	aa;F	8(G),I;U(I)(H*1),I;K	I,$8;T	aa;A	J,I;A(I)(H*1),I;F	20(I),N;A(N)(H*1),N;V$96,N;A(H)(N*1),N;A	G,O;A(O)(H*1),O;F	20(O),c;A(c)(H*1),c;V$96,c;A(H)(c*1),c;K	c,N;T	aa;F-4(O),G;F-4(I),J;U(J)(H*1),J;F-16(I),N;F-16(O),c;U(G)(H*1),G;K	J,$1;T	a4;AQ$0,G;AT	a0;A$-1,G;Y	a9;a0:A	c,G;B(H)(G*1),G;A	N,J;B(H)(J*1),J;k	J,G;AG	a1;A$-1,G;Y	a9;a1:AN	a2;A$1,G;Y	a9;a2:F-8(O),G;A(H)(G*1),G;F-8(I),J;A(H)(J*1),H;K	H,G;AG	a3;A$-1,G;Y	a9;a3:SETCS	CL;U	CL,G;Y	a9;a4:AQ$0,G;AN	a5;A$1,G;Y	a9;a5:A	N,G;B(H)(G*1),G;A	c,J;B(H)(J*1),J;k	J,G;AG	a6;A$-1,G;Y	a9;a6:AN	a7;A$1,G;Y	a9;a7:F-8(I),G;A(H)(G*1),G;F-8(O),J;A(H)(J*1),H;K	H,G;AG	a8;A$-1,G;Y	a9;a8:SETCS	CL;U	CL,G;a9:A	G,D
A D,r0+16(FP)
X
aa:
B	D,m+0(FP)
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13586(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	ab;R	D,D
A D,r0+16(FP)
X
ab:
A D,r0+16(FP)
X

TEXT ·Fn30209(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;F	52(J),H;A(H)(G*1),H;M	H,H;T	a5;Y	a1;a0:
X
a1:F	60(J),H;A(H)(G*1),H;M	H,H;T	a4;a2:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);Y	a0;a3:
B	m+0(FP),D
B	32(D),I;A	G,H;B	I,G;a4:F	8(H),I;A(G)(I*1),G;A	G,32a;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);A	32a,G;M	G,G;T	a3
B	m+0(FP),D
A	l0+8(FP),J
Y	a2;a5:F	56(H),I;A(G)(I*1),G;A	G,36a;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H;M	H,H;T	a5
A	l0+8(FP),J
Y	a1

TEXT ·Fn30212(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	20(J),H;A(H)(G*1),H;M	H,H;d	a5;F	32(J),I;A(I)(G*1),I;M	I,I;AY	a0;R	G,G;Y	a4;a0:F	36(J),I;A(I)(G*1),I;M	I,I;AY	a1;R	G,G;Y	a4;a1:V$52,J;A(J)(G*1),J;M	J,J;Af	SIB;U	SIB,I;K	H,$2;Af	DL;U	DL,H;M	I,H;d	a2;R	G,G;Y	a4;a2:F	8(J),H;A(H)(G*1),H;M	H,H;AY	a3;R	G,G;Y	a4;a3:F	12(J),H;A(H)(G*1),G;M	G,G;BB	CL;U	CL,G;a4:A	G,D
A D,r0+16(FP)
X
a5:A$1,D
A D,r0+16(FP)
X

TEXT ·Fn304(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	64(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,44a;B	32(G),H;F	8(D),I;A	I,48a;B$0,(H)(I*1);A	D,I;B	I,56a;B$0,(H)(I*1);F	16(D),J;A	J,40a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	44a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	48(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:A	48a,J;A$0,(G)(J*1);B	56a,J;B$0,(G)(J*1);V$12,H;u$0,(G)(H*1);A	40a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn30537(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	420(J),N;F	84(J),O;A(I)(O*1),O;A(N)(I*1),N;M	O,O;d	a2;F	460(J),O;A(O)(I*1),O;V$12,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a4;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a3
B	D,m+0(FP)
A	N,28a;B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;B	G,D;A	28a,N;Y	a2;a1:
X
a2:F	128(N),G;AH(I)(G*1);V$32,80(D)
X
a3:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn30610(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;B	H,48a;V$20,J;R	G,G;A$112,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l0+8(FP),D
F	116(D),H;B	48a,I;A$129,(I)(H*1);F	112(D),H;A$25655264,(I)(H*1);F	16(D),H;A$19565,(I)(H*1);F	12(D),H;A$19566,(I)(H*1);F	8(D),H;A$19567,(I)(H*1);F	4(D),H;A$19568,(I)(H*1);A	D,H;A$19569,(I)(H*1)
A D,r0+16(FP)
X

TEXT ·Fn30613(SB),$80-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),I;A	G,N;s	I,N;K	N,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-224(G),N;A	N,80(D);A	J,O;A(O)(I*1),O;V$12,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a4;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty6(SB),I;k	c,I;T	a3
B	D,m+0(FP)
A	G,60a;A	N,64a;B(H),I;V$-208,G;A	G,68a;y$-32;L	I;y$32
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;A	64a,N;A	N,I;A	68a,O;A	O,(H)(I*1);B	·_consts+920(SB),I;A(I)(H*1),J;A$9742251,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37939(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:A	60a,D;A	D,80(H)
X
a3:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn30745(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a2;M	G,G;d	a2;B	32(D),H;A	J,I;A(I)(H*1),H;M	H,H;d	a2
B	D,m+0(FP)
A	G,l1+12(FP)
F	4(J),I;Y	a1;a0:V$8,N;B	H,D
A	l1+12(FP),G
A	I,H;A	N,I;a1:A	I,44a;A	H,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a3;A	44a,N;F	4(N),O;A	O,O;A(O)(I*1),I;M	I,I;T	a0;a2:R	D,D
A D,r0+16(FP)
X
a3:A	44a,G;A	G,G;A(G)(I*1),D
A D,r0+16(FP)
X

TEXT ·Fn30775(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:F-32(c),I;B	32(D),O;A	I,80(D);M	G,G;Ag	a2;F	4(J),I;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty0(SB),I;k	c,I;T	a4
B	D,m+0(FP)
A	N,l2+16(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a1;B	32(I),G
A	l2+16(FP),H
A	H,H;M	D,D;A$64,J;A$0,N;r	N,J;A	J,(G)(H*1);Y	a3;a1:R	D,D
A D,r0+24(FP)
X
a2:A$0,G;A$6,H;r	H,G;A	N,H;A	G,(O)(H*1);B	D,I;R	D,D;a3:V$32,80(I)
A D,r0+24(FP)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn3078(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(J),I;F	8(J),N;A(I)(H*1),I;A(N)(H*1),O;a0:V	O,O;F(G)(I*1),c;K	c,O;AN	a0
B	D,m+0(FP)
A	O,(H)(N*1);A	J,I;B	I,48a;A(I)(H*1),J;A	J,44a;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11463(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;B	48a,I;A	D,(G)(I*1);M	D,D;d	a1;R	D,D;Y	a4;a1:B	H,D;A	44a,J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:A$1,D;a4:
A D,r0+16(FP)
X

TEXT ·Fn30780(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C	G,H;B	H,I;BF	H;M	G,G;CMOVQLT	H,I;w	I,I;T	a0;M	G,G;A$2147483647,D;Y	a1;a0:B	I,H;l$1,I;C	J,N;B	N,O;BF	N;M	J,J;CMOVQLT	N,O;v$16,O;Ah(O)(I*1),D;B	H,I;R	H,H;DIVQ	I;M	G,G;a1:SETLT	CL;U	CL,G;A	D,H;At	H;M	J,J;SETLT	BL;U	BL,J;R	G,J;M	J,J;r	H,D
A D,r0+16(FP)
X

TEXT ·Fn30820(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:F-32(O),I;B	32(D),N;A	I,80(D);M	J,J;d	a1;F	20(J),I;A(N)(I*1),I;M	I,I;d	a1;A	G,I;A(I)(N*1),I;M	I,I;d	a1;F	28(J),O;A(O)(N*1),J;F	8(J),O;g	O,N;C(N),N;B	64(D),O;k	O,N;AG	a4;B	56(D),O;v$4,N;B(O)(N*1),c;B	8(O)(N*1),H;B	Ty6(SB),N;k	c,N;T	a3
B	D,m+0(FP)
A	G,l1+12(FP)
B(H),N;A	I,G;L	N
B	m+0(FP),I
K	40(I),$0;T	a2;B	32(I),N;B	I,D
A	l1+12(FP),G
a1:A	G,G;A$0,(N)(G*1);V$32,80(D)
X
a2:
X
a3:B	c,D;B	N,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn3096(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;T	a0;A$27981276,J;a0:B	32(D),G;F	4(J),H;A$0,(G)(H*1);A	J,H;A(H)(G*1),J;M	J,J;d	a3;F	4(J),I;U(G)(I*1),I;AQ$6,I;AT	a1;A	J,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;T	a1
B	D,m+0(FP)
B	H,32a;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;B	32a,H;a1:A$0,(G)(H*1);Y	a3;a2:
X
a3:
X

TEXT ·Fn31027(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$65535;T	a0;R	D,D;Y	a4;a0:B	32(D),I;K	G,$391;AT	a2;F-391(G),H;F	1356(J),N;A(I)(N*1),N;K	N,H;AU	a1;R	D,D;Y	a4;a1:F	1360(J),H;A(H)(I*1),H;F(H)(G*4),G;F-1564(G),G;A	G,G;A(G)(I*1),D
A D,r0+16(FP)
X
a2:F	3080(J),N;A(N)(I*1),N;M	N,N;T	a3;R	D,D;Y	a4;a3:V$20,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a7;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),J;k	O,J;T	a6
B	D,m+0(FP)
B(H),I;A	G,J;L	I
B	m+0(FP),G
K	40(G),$0;T	a5;a4:
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X
a6:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);AF	D,D

TEXT ·Fn31062(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	600(J),N;A(N)(I*1),N;M	N,N;T	a1;B	D,I;A$11,D;Y	a3;a1:A	N,N;A(N)(I*1),I;M	I,I;T	a2;B	D,I;A$11,D;Y	a3;a2:B	64(D),N;C	I,I;k	N,I;AG	a6;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty0(SB),I;k	O,I;T	a5
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a4;a3:V$32,80(I)
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X
a5:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn31076(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;V$760,J;A(H)(J*1),J;M	J,J;d	a2;F	1500(J),I;A(I)(H*1),I;K	I,$65535;T	a0;A$6,D;Y	a3;a0:F	20(J),I;A(I)(H*1),I;K	I,G;AU	a1;A$6,D;Y	a3;a1:M	N,N;d	a2;V$1188,J;V	G,G;V(H)(J*1),G;A	G,G;AJ(H)(G*1),G;A	N,J;A	G,(H)(J*1);a2:R	D,D;a3:
A D,r0+24(FP)
X

TEXT ·Fn3108(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),G;A	G,60a;F-176(G),O;A	O,80(D);F-164(G),O;A	O,68a;A$0,(H)(O*1);F-160(G),H;A	H,64a;F-164(G),I;A	H,G;A$157,N;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn35318(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;A	68a,I;A(G)(I*1),G;M	G,G;Ag	a0;R	D,D;Y	a4;a0:M	D,D;AY	a1;R	D,D;Y	a4;a1:B	H,D;A	64a,J;B D,(f);A J,8a;L ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:B	G,H;a4:A	60a,G;A	G,80(H)
A D,r0+16(FP)
X

TEXT ·Fn31213(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),O;A	O,80(D);F-4(I),O;A	G,(H)(O*1);K	G,$65535;AU	a2
B	D,m+0(FP)
A	I,76a;F	20(J),O;U(O)(H*1),O;AQ$0,O;AN	a1;F	16(J),G;A(H)(G*1),G;F	6(G),N;U(N)(H*1),N;F	7(G),O;U(O)(H*1),O;AI$8,N;AO	N,O;A	O,N;AM$1,O;M	O,O;d	a0;A	J,J;A(J)(H*1),J;A	J,64a;F	524(J),c;A(c)(H*1),c;F	528(J),P;F-4(I),Z;A	Z,Z;q$65534,N;A	N,60a;V(H)(P*1),c;A(Z)(H*1),P;F	14(G),Z;F(N)(G*1),G;F	16(G),G;R	Q,Q;Y	a5;a0:R	G,G;Y	a3;a1:F-4(I),G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn31215(SB);C 24a,D;A	76a,I;A	D,G
B	m+0(FP),D
Y	a3;a2:R	G,G;a3:A	I,80(D);A	G,D
A D,r0+16(FP)
X
a4:V$2,Z;V$2,G;A	J,Q;A	64a,J;a5:A	Z,S;F	1(Z),W;A	G,J;U(J)(H*1),J;F	1(G),D;U(D)(H*1),D;AI$8,J;AO	J,D;U(S)(H*1),J;U(W)(H*1),S;K	P,D;AT	ag;AI$8,J;AO	J,S;K	P,D;AU	a6;A	D,P;a6:F(N)(G*1),J;F(G)(N*2),W;K	P,S;AU	aa;A	D,72a;A	W,68a;A	J,J;F(G)(N*2),I;F	1(I),I;A	I,I;U(I)(H*1),I;A	W,N;U(N)(H*1),N;AI$8,N;AO	N,I;F-1(O),N;F(W)(I*1),W;F	2(W),W;AJ(H)(J*1),J;K	D,$65535;Af	AL;U	AL,D;K	S,$65535;Af	R13B;U	R13B,S;q	S,D;K	Q,N;SETCC	DIB;U	DIB,N;q	D,N;M	I,I;Aa	R13B;U	R13B,S;q	N,S;K	W,c;BH	DIB;U	DIB,N;M	N,S;d	a7;A$1,J;Y	a8;a7:A	J,W;AI$8,J;AM$8,W;AO	J,W;AV	W,J;M	N,S;a8:d	a9;R	I,I;a9:M	I,I;d	ae;K	I,$65535;T	ab;A	76a,I;A	60a,N;aa:F	1(Q),J;K	O,J;T	a4;R	H,H;Y	af;ab:A	68a,G;V	I,G;A	72a,I;s	I,P;F(G)(P*2),I;F(G)(P*2),G;F	1(G),G;A	G,G;U(G)(H*1),G;A	I,I;U(I)(H*1),I;AI$8,I;AO	I,G;M	G,G;T	ac;R	H,H;Y	ad;ac:V	J,G;AJ	G,G;A	64a,J;V$16,J;A(H)(J*1),H;K	H,G;A$0,H;Ay	G,H;ad:A	76a,I;Y	af;ae:F(J)(P*1),G;AJ	G,H;A	76a,I;af:
B	m+0(FP),D
A	H,G;Y	a3;ag:
B	m+0(FP),D
R	G,G;Y	a3

TEXT ·Fn31258(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),P;A	96(D),Z;A	P,Q;s	Z,P;K	P,$65536;AA	a0;L Hp12(SB);Y	a6;a0:B	32(D),P;F-32(Q),Z;A	Z,80(D);A	J,Z;A(Z)(P*1),c;F	584(c),Z;A(Z)(P*1),Z;V$4,Z;A(Z)(P*1),Z;M	Z,Z;T	a1;A$7,G;Y	a2;a1:F	100(c),Q;F	16(c),S;B	64(D),W;C	Z,Z;A(Q)(P*1),Q;A(S)(P*1),N;k	W,Z;AG	a5;B	56(D),P;v$4,Z;B(P)(Z*1),S;B	8(P)(Z*1),H;B	Ty15(SB),P;k	S,P;T	a4
B	D,m+0(FP)
B(H),P;A	J,G;A$19963,I;R	O,O;A	Q,J;L	P
B	m+0(FP),P
K	40(P),$0;T	a3;A	D,G;B	P,D;a2:V$32,80(D);A	G,D
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X
a4:B	S,D;B	P,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn31263(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	28(J),N;A(N)(I*1),N;F	12(N),O;A(O)(I*1),O;V$12,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a6;B	56(D),O;v$4,I;B(I)(O*1),c;B	8(I)(O*1),H;B	Ty0(SB),I;k	c,I;T	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),I;A	N,J;L	I
B	m+0(FP),I
K	40(I),$0;T	a1;M	D,D;T	a2;B	32(I),N
A	l0+8(FP),J
F	24(J),O;A(O)(N*1),O;V$12,O;g	O,N;C(N),N;B	64(I),O;k	O,N;AG	a4;B	56(I),O;v$4,N;B(N)(O*1),D;B	8(N)(O*1),H;B	Ty0(SB),N;k	D,N;T	a3;B(H),N;B	I,D
A	l1+12(FP),G
L	N
B	m+0(FP),I
K	40(I),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:V$32,80(I)
A D,r0+16(FP)
X
a3:B	N,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn31282(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),O;A	96(D),c;A	O,P;s	c,O;K	O,$65536;AA	a0;L Hp12(SB);Y	a6;a0:B	32(D),O;F-32(P),c;A	c,80(D);F	556(J),c;g	c,O;C(O),O;B	64(D),c;k	c,O;AG	a5;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty13(SB),O;k	P,O;T	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),O;A	G,N;R	I,I;A$1751474532,G;y$-32;L	O;y$32
B	m+0(FP),O
K	40(O),$0;T	a1;M	D,D;T	a3
A	l0+8(FP),N
V$160,N;B	O,D
A	l1+12(FP),J
A$25741088,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn30831(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:B	H,O;a3:V$32,80(O)
A D,r0+16(FP)
X
a4:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn31292(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),O;A	96(D),c;A	O,P;s	c,O;K	O,$65536;AA	a0;L Hp12(SB);Y	a6;a0:B	32(D),O;F-32(P),c;A	c,80(D);F	556(J),c;g	c,O;C(O),O;B	64(D),c;k	c,O;AG	a5;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty13(SB),O;k	P,O;T	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),O;A	G,N;R	I,I;A$1346587732,G;y$-32;L	O;y$32
B	m+0(FP),O
K	40(O),$0;T	a1;M	D,D;T	a3
A	l0+8(FP),N
V$620,N;B	O,D
A	l1+12(FP),J
A$25741712,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn30831(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:B	H,O;a3:V$32,80(O)
A D,r0+16(FP)
X
a4:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn31293(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),O;A	96(D),c;A	O,P;s	c,O;K	O,$65536;AA	a0;L Hp12(SB);Y	a6;a0:B	32(D),O;F-32(P),c;A	c,80(D);F	556(J),c;g	c,O;C(O),O;B	64(D),c;k	c,O;AG	a5;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty13(SB),O;k	P,O;T	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),O;A	G,N;R	I,I;A$1651008868,G;y$-32;L	O;y$32
B	m+0(FP),O
K	40(O),$0;T	a1;M	D,D;T	a3
A	l0+8(FP),N
V$160,N;B	O,D
A	l1+12(FP),J
A$25741088,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn30831(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:B	H,O;a3:V$32,80(O)
A D,r0+16(FP)
X
a4:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn31339(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),D;V$4,G;A(G)(D*1),H;M	H,H;d	a0;R	H,H;Y	a1;a0:
X
a1:F(H)(N*1),J;F(H)(N*1),I;F	3(I),I;A	I,I;u$-1,(D)(I*1);F(H)(N*1),I;F	2(I),I;A	I,I;U(I)(D*1),O;A	J,J;U(J)(D*1),c;u	R9B,(D)(I*1);u	R8B,(D)(J*1);V$4,H;A(G)(D*1),J;K	J,H;AU	a1;Y	a0

TEXT ·Fn31406(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,c;F	4(N),P;F	4(J),Z;A(H)(Z*1),Q;A(c)(H*1),c;A(P)(H*1),P;M	Q,Q;T	a0
B	D,m+0(FP)
A	Z,76a;A	J,Z;A(Z)(H*1),I;A	c,H;Ar$31,c;F(c)(H*1),H;F	32768(H),H;q$-65536,H;Ar$16,H;A	P,c;Ar$31,P;F(c)(P*1),N;F	32768(N),N;q$-65536,N;Ar$16,N;M	G,G;A$0,O;A$36,c;r	c,O;F(O)(J*1),J;F	16(J),J;A	H,G;R	O,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn31422(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a0;B	32(H),G;A	76a,H;A	D,(G)(H*1);a0:
X
a1:
X

TEXT ·Fn31497(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	12(J),I;A(H)(I*1),N;K	N,$-559038737;T	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,44a;F	28(J),I;A(I)(H*1),I;A	I,36a;A	J,N;B	N,48a;A(N)(H*1),G;A	I,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn30730(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;B	48a,I;A$0,(H)(I*1)
A	l0+8(FP),I
V$20,I;A	I,40a;A(I)(H*1),G;A	36a,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn30730(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;A	40a,I;A$0,(H)(I*1)
A	l0+8(FP),I
V$24,I;A	I,40a;A(I)(H*1),G;A	36a,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn30730(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),D;A	44a,G;A$0,(D)(G*1);A	40a,G;A$0,(D)(G*1);a0:
X
a1:
X

TEXT ·Fn31558(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),P;A	96(D),Z;A	P,Q;s	Z,P;K	P,$65536;AA	a0;L Hp12(SB);Y	a6;a0:B	32(D),P;F-32(Q),Z;A	Z,80(D);A	J,Z;A(Z)(P*1),c;F	488(c),Z;A(Z)(P*1),Z;V$4,Z;A(Z)(P*1),Z;M	Z,Z;T	a1;A$7,G;Y	a2;a1:F	100(c),Q;F	420(c),S;B	64(D),W;C	Z,Z;A(Q)(P*1),Q;A(S)(P*1),N;k	W,Z;AG	a5;B	56(D),P;v$4,Z;B(P)(Z*1),S;B	8(P)(Z*1),H;B	Ty15(SB),P;k	S,P;T	a4
B	D,m+0(FP)
B(H),P;A	J,G;A$20220,I;R	O,O;A	Q,J;L	P
B	m+0(FP),P
K	40(P),$0;T	a3;A	D,G;B	P,D;a2:V$32,80(D);A	G,D
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X
a4:B	S,D;B	P,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn3157(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	64(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,44a;B	32(G),H;F	8(D),I;A	I,48a;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);F	16(D),J;A	J,40a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	44a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	48(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:M	H,H;A$27981276,J;r	H,J;A	J,H;B$0,(G)(H*1);A	48a,H;A$0,(G)(H*1);A	40a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn31590(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,J;A(J)(H*1),J;A	J,I;q$2147483647,J;A	G,G;A(G)(H*1),G;A	G,H;q$2147483647,G;K	G,J;T	a1;K	H,I;AN	a0;A$1,D
A D,r0+16(FP)
X
a0:A$0,D;A$-1,G;Ay	G,D
A D,r0+16(FP)
X
a1:AN	a2;A$1,D
A D,r0+16(FP)
X
a2:A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn31627(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	12(J),I;A(I)(H*1),I;A	I,O;A$1,(H)(O*1);F	8(J),c;A$0,(H)(c*1);A(H)(O*1),O;A	J,c;F	4(J),P;M	O,O;Aa	R8B;U	R8B,O;A	O,(H)(c*1);A(P)(H*1),N;s	O,N;M	N,N;Ag	a0;AI$2,N;M	N,N;d	a0;F(I)(O*4),J;R	G,G;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);a0:
X

TEXT ·Fn31664(SB),$32-12
E
B m+0(FP),D
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:B	32(D),I;F-32(O),N;A	N,80(D);B	·_consts+1416(SB),N;A(I)(N*1),J;M	J,J;d	a2;A	J,N;A(N)(I*1),N;V$4,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a5;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;k	O,I;T	a4
B	D,m+0(FP)
B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;B	·_consts+1416(SB),H;A$0,(I)(H*1);Y	a3;a1:R	D,D
A D,r0+8(FP)
X
a2:B	D,G;a3:g	·_consts+1424(SB),I;A$0,(I);V$32,80(G);A$1,D
A D,r0+8(FP)
X
a4:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn31672(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),I;A	N,N;A(I)(N*1),O;M	O,O;AY	a1;A	J,O;A(O)(I*1),J;M	J,J;d	a0;A	J,c;A(c)(I*1),c;V$4,c;g	c,I;C(I),I;B	64(D),c;k	c,I;AG	a7;B	56(D),c;v$4,I;B(I)(c*1),P;B	8(I)(c*1),H;B	Ty2(SB),I;k	P,I;T	a6
A	G,l1+12(FP)
B	N,32a;B	O,24a;B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I
A	l1+12(FP),G
B	32a,N;B	24a,O;a0:A	G,(I)(O*1);M	G,G;T	a3;A$7,(I)(N*1)
X
a1:M	G,G;d	a3;A	G,N;A(N)(I*1),N;V$4,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a5;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),J;k	O,J;T	a4;B(H),I;A	G,J;L	I
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X
a4:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:B	P,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);AF	D,D

TEXT ·Fn31737(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A(H)(I*1),I;M	I,I;Ag	a0;R	G,G;Y	a4;a0:F	123(J),I;g	H,I;AK(I),I;M	I,I;d	a1;F	102(J),N;g	H,N;AK(N),N;M	N,N;A$0,O;An	N,O;K	I,O;AY	a2;a1:F	102(J),I;g	H,I;AK(I),I;M	I,I;Ag	a4;A$12,D;Y	a3;a2:A$96,D;a3:V	D,J;A	J,J;A(H)(J*1),G;a4:A	G,D
A D,r0+24(FP)
X

TEXT ·Fn31789(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);A	G,N;A$22,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn31686(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),I
A	l1+12(FP),G
A	G,O;A(O)(I*1),I;M	I,I;Ag	a0;R	D,D;Y	a4;a0:M	D,D;d	a2;B	O,56a;B	H,D
A	l0+8(FP),J
A	G,N;A$2,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn31686(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;B	56a,H;A(H)(G*1),H;M	H,H;Ag	a1;R	D,D;Y	a4;a1:B	·_consts+1432(SB),H;F(H)(D*4),H;A	H,H;A(G)(H*1),D
A D,r0+16(FP)
X
a2:B	H,D
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn31720(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+16(FP)
X
a4:
A D,r0+16(FP)
X

TEXT ·Fn31878(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$112,J;B D,(f);A J,8a;L ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0;M	D,D;d	a2;A	D,44a;B	32(G),H;F	8(D),I;u$0,(H)(I*1);A	D,I;B	I,48a;A$25837944,(H)(I*1)
A	l0+8(FP),I
F	4(I),N;A(H)(N*1),N;F	4(D),O;A	N,(H)(O*1);F	12(D),J;F	12(I),H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn34402(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;B	48a,I;A$25837528,(H)(I*1);A	44a,J;V$48,J
A	l0+8(FP),G
V$48,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:A	44a,D;a2:
A D,r0+16(FP)
X

TEXT ·Fn31947(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),O;A	O,64a;F-16(O),c;A	c,80(D);F	112(J),c;A(H)(c*1),J;M	J,J;d	a0;F-4(O),c;A	c,68a;A$0,(H)(c*1);V$752,J;V$-4,O;R	N,N;A	G,I;A	N,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn32451(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;A	68a,H;A(G)(H*1),G;M	G,G;Ag	a3
A	l1+12(FP),G
a0:A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn35503(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:B	G,D;a3:A	64a,G;A	G,80(D)
A	l1+12(FP),D
A D,r0+16(FP)
X

TEXT ·Fn31949(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),O;A	O,64a;F-16(O),c;A	c,80(D);F	112(J),c;A(H)(c*1),J;M	J,J;d	a0;F-4(O),c;A	c,68a;A$0,(H)(c*1);V$752,J;V$-4,O;A$1,N;A	G,I;R	G,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn32451(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G;A	68a,H;A(G)(H*1),G;M	G,G;Ag	a3
A	l1+12(FP),G
a0:A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn35503(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:B	G,D;a3:A	64a,G;A	G,80(D)
A	l1+12(FP),D
A D,r0+16(FP)
X

TEXT ·Fn32083(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),N;A	N,80(D);F	124(G),N;A(N)(H*1),N;F	4(G),O;A(O)(H*1),O;A	G,c;U(H)(c*1),c;F	4(G),P;F-4(I),Z;s$-128,G;F	4(J),Q;A	J,S;F-4(I),W;A	W,W;M	c,c;r	O,P;F(P)(N*2),N;A	N,(H)(Z*1);A(G)(H*1),G;Aj$8,(H)(Q*1);A$26254004,(H)(S*1);A(W)(H*1),N;M	N,N;T	a0;Aj$2,(H)(Q*1);Y	a7;a0:K	G,$-1;Al	a1;Af	R8B;U	R8B,O;AQ$0,O;AN	a2;a1:Aj$1,(H)(Q*1);F	12(J),G;B$0,(H)(G*1);Y	a7;a2:K	G,$-1;d	a3;A$8,O;Y	a4;a3:
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,40a;A	Z,52a;A	Q,48a;A	N,44a;A	N,J;B D,(f);A J,8a;L ·gcasmFwdFn35766(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	48a,I;AJ(H)(I*1),N
A	l0+8(FP),J
A	52a,Z;A	I,Q;A	N,O;A	40a,I;A	44a,N;A	D,c;B	G,D;A	c,G;a4:K	G,$1023;AY	a5;q$31,O;A	G,c;AI$5,G;AO	G,O;Y	a6;a5:F	8(J),c;A	G,(H)(c*1);AO$-32,O;A	G,c;a6:F	16(J),G;A	N,(H)(G*1);Aj	O,(H)(Q*1);F	12(J),G;A	c,(H)(G*1);a7:A(H)(Z*1),G;F-8(I),J;A	G,(H)(J*1);A	I,80(D)
X

TEXT ·Fn32091(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a4;a0:B	32(D),I;F-32(c),O;A	O,80(D);F	4(J),O;F	128(J),c;F	8(J),P;A(P)(I*1),P;A	O,O;U(I)(O*1),O;F	8(J),Z;F	132(J),Q;A	G,S;A(I)(S*1),S;V$20,S;g	I,S;C(S),S;B	64(D),W;A(c)(I*1),c;A(Q)(I*1),N;M	O,O;r	P,Z;k	W,S;AG	a3;B	56(D),I;v$4,S;B(I)(S*1),O;B	8(I)(S*1),H;B	Ty7(SB),J;k	O,J;T	a2
B	D,m+0(FP)
A	G,l1+12(FP)
B(H),I;F(Z)(c*2),O;A	G,J;A	O,G;L	I
B	m+0(FP),I
K	40(I),$0;d	a1;R	D,D
A D,r0+24(FP)
X
a1:V$32,80(I)
A	l1+12(FP),D
A D,r0+24(FP)
X
a2:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);a4:AF	D,D;Y	a4

TEXT ·Fn32112(SB),$112-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn33573(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0
A	l0+8(FP),J
A	l1+12(FP),N
A	l2+16(FP),I
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn31666(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+24(FP)
X
a1:A	D,68a;B	32(H),G;F	248(D),I;Aj$1,(G)(I*1);F	240(D),I;B$6794640561433,N;B	N,(G)(I*1);F	232(D),I;B$-4420782155791597568,N;B	N,(G)(I*1);A	D,I;A$25842684,(G)(I*1);A	80(H),J;A	J,60a;V$-16,J;A	J,64a;A	J,80(H);B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn37732(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;B	H,96a;A	64a,I;A	I,I;B(I)(H*1),I;B	I,72a;A	60a,I;F-8(I),N;B(N)(H*1),D;A	I,80(G);A$1000,J;B D,(f);B J,8a;L ·gcasmH285(SB);B 16a,D;B	72a,G;Az$1000,G,G
A	l2+16(FP),H
A	H,H;B	96a,I;A(I)(H*1),N;g	D,G;M	N,N;AY	a8;AW	X0,X0;Aq	G,X0;j	·gcf64_43846a3eddf8cd80(SB),X1;AR	X1,X0;AG	a3;A	68a,D;F	140(D),O;U(I)(O*1),O;AQ$4,O;AN	a2;j	·gcf64_43846a3eddf8cd80(SB),X0;Y	a7;a2:A$1,(I)(H*1);Y	a9;a3:j	·gcf64_c384763b62073280(SB),X1;AR	X0,X1;AG	a5;A	68a,D;F	140(D),O;U(I)(O*1),O;AQ$4,O;AN	a4;j	·gcf64_c384763b62073280(SB),X0;Y	a7;a4:A$1,(I)(H*1);Y	a9;a5:j	X0,80a;B	H,88a
B	m+0(FP),D
B D,(f);j X0,8a;L ·gcasmFwdFn34592(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;M	D,D;d	a6;B	88a,G;A$1,(H)(G*1);A	68a,D;Y	a9;a6:A	68a,J;F	140(J),I;U(I)(H*1),O;A	J,D;B	H,I;j	80a,X0;a7:B	I,96a;F	128(D),H;j	X0,(I)(H*1);q$240,O;AO$9,O;F	140(D),H;u	R8B,(I)(H*1);F	4(D),J
B	m+0(FP),D
R	G,G;A$120,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);A	68a,D;F	124(D),H;B	96a,I;u$2,(I)(H*1);Y	a9;a8:A	68a,D;a9:
A D,r0+24(FP)
X

TEXT ·Fn32253(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25849108,(I)(N*1);F	4(J),N;A(N)(I*1),O;M	O,O;d	a2;A	O,c;A(c)(I*1),c;V$4,c;g	c,I;C(I),I;B	64(D),c;k	c,I;AG	a4;B	56(D),c;v$4,I;B(c)(I*1),P;B	8(c)(I*1),H;B	Ty2(SB),I;k	P,I;T	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,28a;B(H),G;A	O,J;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;B	G,D
A	l0+8(FP),J
A	28a,N;Y	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:A$0,(I)(N*1);V$32,80(D);A	J,D
A D,r0+16(FP)
X
a3:B	P,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn32308(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25852212,(I)(N*1);F	104(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(I)(O*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4;B(H),G;A	N,J;y$-24;L	G;y$24
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:V$8,J;B D,(f);A J,8a;L ·gcasmFwdFn32044(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:V$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn32323(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	248(J),O;A(O)(H*1),O;M	O,O;d	a0;V$24,O;A(O)(H*1),O;M	O,O;T	a1;a0:F	192(J),O;A(O)(H*1),O;M	O,O;T	a2;a1:
A	G,l1+12(FP)
A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn35503(SB)
B	m+0(FP),G
K	40(G),$0;T	a3
A	l1+12(FP),D
A D,r0+16(FP)
X
a2:F	128(J),O;A(O)(H*1),O;F	124(J),c;g	c,H;AV(H),I;A	I,H;AM$5,H;F	120(J),c;M	I,I;Ad	O,H;A	G,J;A	c,G;R	N,N;A	H,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn35560(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+16(FP)
X
a4:
A D,r0+16(FP)
X

TEXT ·Fn32348(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25852604,(I)(N*1);F	112(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(I)(O*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4
A	J,l0+8(FP)
B(H),G;A	N,J;y$-24;L	G;y$24
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:B D,(f);A J,8a;L ·gcasmFwdFn35751(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:V$32,80(G)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn32371(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
B	32(D),D;A	J,H;A$0,(D)(H*1);w	G,G;d	a0;V$4,J;R	I,I;Y	a2;a0:
X
a1:V$4,J;A	G,I;B	O,G;a2:A	J,N;B	G,O;q$268435455,G;A	G,(D)(N*1);F	1(I),G;l$28,O;w	O,O;T	a1;Aj	G,(D)(H*1);Y	a0

TEXT ·Fn32397(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	16(J),H;u$0,(G)(H*1);F	36(J),H;B$0,(G)(H*1);F	56(J),H;U(G)(H*1),I;K	I,$1;T	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,36a;F	48(J),H;A(G)(H*1),J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),G;A	36a,D;u$0,(G)(D*1)
A	l0+8(FP),J
a0:F	44(J),D;A$0,(G)(D*1);F	32(J),D;A$0,(G)(D*1);F	24(J),D;B$0,(G)(D*1);F	17(J),D;u$0,(G)(D*1);F	8(J),D;B$0,(G)(D*1);F	48(J),D;B$0,(G)(D*1)
X
a1:
X

TEXT ·Fn32552(SB),$104-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),I;A	I,72a;F-16(I),O;A	O,80(D);F-4(I),O;A$0,(H)(O*1);F-8(I),O;A$25895776,(H)(O*1);A	80(D),G;A	G,68a;F-48(G),O;A	O,64a;A	O,80(D);F	12(J),c;A(c)(H*1),P;F	8(J),Z;Ah(Z)(H*1),Q;AV(Q),Q;A	Q,S;AM$5,Q;F-4(I),W;A	W,52a;M	S,S;Ad	P,Q;M	Q,Q;T	a0;R	N,N;Y	ad;a0:A	c,92a;A	Z,88a;F	4(J),N;A	N,60a;R	P,P;R	Q,Q;R	S,S;R	P,P;A	P,80a;R	P,P;Y	a2;a1:A	J,G
A	l0+8(FP),J
A	72a,I;A	60a,N;A	52a,W;A	O,Q;A	Z,S;A	c,80a;A	64a,O;A	92a,c;A	88a,Z;a2:M	P,P;Al	ac;d	a5;M	Q,Q;T	a3;A(H)(c*1),c;g	H,Z;AV(Z),Z;A	Z,84a;AM$5,Z;A	84a,W;M	W,W;Ad	c,Z;K	P,Z;AA	a7;A	52a,W;Y	a6;a3:K	Q,$2;T	a6;A(H)(c*1),I;g	H,Z;AV(Z),Z;A	Z,84a;AM$5,Z;A	84a,c;M	c,c;Ad	I,Z;K	P,Z;AN	a6;AP	Z;K	P,Z;T	a6;F	20(J),Z;A(H)(Z*1),Z;AQ$1,c;AN	a4;F	10(J),Z;a4:F(Z)(P*2),c;A	c,c;AJ(H)(c*1),c;K	c,$39;T	a6;Y	a8;a5:A(H)(c*1),c;g	H,Z;AV(Z),Z;A	Z,84a;AM$5,Z;A	84a,W;M	W,W;Ad	c,Z;M	Z,Z;Ag	ab;A	52a,W;a6:F-28(G),c;A	80a,Z;A	Z,(H)(c*1);F-20(G),c;F-32(G),Z;A	P,(H)(Z*1);A	S,(H)(c*1);A	O,c;F-24(G),P;A	Q,(H)(P*1);B(H)(Z*1),Z;B	Z,(H)(c*1);B(H)(P*1),c;F-40(G),P;B	c,(H)(P*1);F-16(G),J;A	O,G;A	W,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn32357(SB)
B	m+0(FP),D
B	32(D),H;A	52a,I;A	I,O;A(H)(O*1),O;M	O,O;AY	aa;A	68a,J;F-8(J),O;F-12(J),c;F-16(J),P;F-4(J),Z;A(H)(Z*1),Z;A(H)(O*1),O;A(H)(c*1),c;A(H)(P*1),P;K	Z,$-2;T	a1;Y	a9;a7:A	52a,W;R	N,N;Y	ad;a8:A	72a,I;R	N,N;Y	ad;a9:A	J,G
A	l0+8(FP),J
A	72a,I;A	64a,O;A	52a,W;A$1,N;Y	ad;aa:A	68a,G
A	l0+8(FP),J
A	72a,I;A	64a,O;A	52a,W;R	N,N;Y	ad;ab:A	52a,W;R	N,N;Y	ad;ac:R	N,N;ad:A	G,80(D);M	N,N;T	af;A	O,80(D);F	76(J),c;A(H)(c*1),P;F	72(J),Z;Ah(H)(Z*1),Q;AV(Q),Q;A	Q,S;AM$5,Q;M	S,S;Ad	P,Q;M	Q,Q;T	ae;R	H,H;Y	av;ae:A	c,92a;A	Z,88a;F	68(J),N;A	N,56a;R	P,P;R	Q,Q;R	S,S;R	P,P;A	P,76a;R	P,P;Y	ai;af:A$1,G;ag:A	I,80(D);A	G,D
A D,r0+16(FP)
X
ah:A	J,G
A	l0+8(FP),J
A	72a,I;A	56a,N;A	52a,W;A	O,Q;A	Z,S;A	c,76a;A	64a,O;A	92a,c;A	88a,Z;ai:M	P,P;Al	au;d	an;M	Q,Q;T	aj;A(H)(c*1),J;g	H,Z;AV(Z),Z;A	Z,84a;AM$5,Z;A	84a,c;M	c,c;Ad	J,Z;K	P,Z;Al	ao;Y	ap;aj:K	Q,$2;T	ao;A(H)(c*1),c;g	H,Z;AV(Z),Z;A	Z,84a;AM$5,Z;A	84a,W;M	W,W;Ad	c,Z;K	P,Z;AT	ak;A	52a,W;Y	ao;ak:F-1(Z),c;K	P,c;d	al;A	52a,W;Y	ao;al:F	84(J),c;A(H)(c*1),c;AQ$1,W;AN	am;F	74(J),c;am:F(c)(P*2),c;A	c,c;AJ(H)(c*1),c;K	c,$39;d	aq;A	52a,W;Y	ao;an:A(H)(c*1),J;g	H,Z;AV(Z),Z;A	Z,84a;AM$5,Z;A	84a,c;M	c,c;Ad	J,Z;M	Z,Z;Ag	at;ao:F-28(G),c;A	76a,Z;A	Z,(H)(c*1);F-20(G),c;F-32(G),Z;A	P,(H)(Z*1);A	S,(H)(c*1);A	O,c;F-24(G),P;A	Q,(H)(P*1);B(H)(Z*1),Z;B	Z,(H)(c*1);B(H)(P*1),c;F-40(G),P;B	c,(H)(P*1);F-16(G),J;A	O,G;A	W,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn32357(SB)
B	m+0(FP),D
B	32(D),H;A	52a,I;A	I,O;A(H)(O*1),O;M	O,O;AY	as;A	68a,J;F-8(J),O;F-12(J),c;F-16(J),P;F-4(J),Z;A(H)(Z*1),Z;A(H)(O*1),O;A(H)(c*1),c;A(H)(P*1),P;K	Z,$-2;T	ah;Y	ar;ap:R	H,H;Y	av;aq:R	H,H;Y	av;ar:A	J,G;A	72a,I;A$1,H;Y	av;as:A	68a,G;A	72a,I;R	H,H;Y	av;at:R	H,H;Y	av;au:R	H,H;av:A	G,80(D);A	H,G;Y	ag

TEXT ·Fn32593(SB),$48-12
E
B m+0(FP),D
B	32(D),G;B	·_consts+1440(SB),H;A(G)(H*1),J;M	J,J;d	a0;B D,(f);A J,8a;L ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;a0:B	·_consts+1440(SB),H;A$0,(G)(H*1);B	·_consts+1448(SB),H;A(G)(H*1),J;M	J,J;d	a1;B D,(f);A J,8a;L ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;a1:B	·_consts+1456(SB),H;A$0,(G)(H*1);B	·_consts+1448(SB),H;A$0,(G)(H*1);A$1,D
A D,r0+8(FP)
X
a2:R	D,D
A D,r0+8(FP)
X

TEXT ·Fn32625(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25858052,(I)(N*1);F	4(J),N;A(N)(I*1),O;M	O,O;d	a2;A	O,c;A(c)(I*1),c;V$4,c;g	c,I;C(I),I;B	64(D),c;k	c,I;AG	a4;B	56(D),c;v$4,I;B(c)(I*1),P;B	8(c)(I*1),H;B	Ty2(SB),I;k	P,I;T	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,28a;B(H),G;A	O,J;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;B	G,D
A	l0+8(FP),J
A	28a,N;Y	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:A$0,(I)(N*1);V$32,80(D);A	J,D
A D,r0+16(FP)
X
a3:B	P,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn3267(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	G,G;d	a0;B	32(D),H;A	G,D;Y	a3;a0:C	G,G;a1:B	G,D
B D,r0+16(FP)
X
a2:AP	G;a3:A	J,I;g	H,I;AK(I),I;M	I,I;Al	a7;AH	J;K	I,$13;T	a4;A	J,I;U(H)(I*1),I;K	I,$10;d	a5;a4:K	G,$1;T	a2;Y	a6;a5:B$-1,G;Y	a1;a6:A	D,G;Y	a0;a7:B$-1,G;Y	a1

TEXT ·Fn32861(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
A	J,G;g	32(D),G;A$25864048,(G);V$376,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
V$312,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),J
F	240(J),H;A$25864188,(G)(H*1);V$244,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
V$68,J;B D,(f);A J,8a;L ·gcasmFwdFn32844(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
V$4,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:
A	l0+8(FP),D
A D,r0+16(FP)
X

TEXT ·Fn32862(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	J,G;g	32(D),G;A$25864048,(G);V$376,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
V$312,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G
A	l0+8(FP),J
F	240(J),H;A$25864188,(G)(H*1);V$244,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
V$68,J;B D,(f);A J,8a;L ·gcasmFwdFn32844(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
V$4,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:
X

TEXT ·Fn32894(SB),$88-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),I;U(H)(I*1),I;M	I,I;T	a4
B	D,m+0(FP)
A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	4(J),O;A	O,O;F-32(N),c;F	12(G),P;A(O)(H*1),O;A	c,80(D);A(H)(P*1),c;M	c,c;d	a1
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,68a;A	P,76a;At	O;A	O,64a;F	8(G),I;A	I,72a;A(I)(H*1),J;F	8(G),N;A	O,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn34595(SB);C 24a,D;A	D,56a
A	l1+12(FP),N
F	32(N),H
B	m+0(FP),D
g	32(D),H;A(H),J;V$32,N;A	64a,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn34595(SB);C 24a,D;A	56a,H;AO	D,H;U	DL,H
B	m+0(FP),D
B	32(D),I;M	H,H;d	a0
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,N;B	I,H;A	68a,I;Y	a1;a0:A	72a,H;A(H)(I*1),J;A	76a,H;A(H)(I*1),G;A	60a,N;V$-20,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn34595(SB);C 24a,D
B	m+0(FP),D
B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,I;A	60a,N;a1:A	I,80(D);F	8(J),I;A(I)(H*1),I;M	I,I;d	a2;F-4(N),O;A$0,(H)(O*1);V$-4,N;A	G,J;A	I,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn32406(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	H,D;A	60a,N;a2:A	N,80(D);Y	a4;a3:
X
a4:
X

TEXT ·Fn32924(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;s	H,G;K	G,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;F-32(I),H;A	H,80(D);A	J,H;A$25866456,(G)(H*1);B D,(f);A J,8a;L ·gcasmFwdFn32925(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),I
A	l0+8(FP),J
F	100(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(O)(I*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4;B(H),G;A	N,J;y$-24;L	G;y$24
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:B D,(f);A J,8a;L ·gcasmFwdFn33564(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:V$32,80(G)
A D,r0+16(FP)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn32934(SB),$104-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;s	H,G;K	G,$65536;AA	a0;L Hp12(SB);Y	a4;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,76a;B	32(D),G;F-16(I),H;A	H,80(D);F-4(I),H;A$0,(G)(H*1);A	80(D),J;A	J,68a;V$-16,J;A	J,72a;A	J,80(D);B D,(f);A J,8a;L ·gcasmFwdFn37732(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;B	H,88a;A	72a,I;A	I,I;B(I)(H*1),I;B	I,80a;A	68a,I;F-8(I),N;B(N)(H*1),D;A	I,80(G);A$1000,J;B D,(f);B J,8a;L ·gcasmH285(SB);B 16a,D
A	l0+8(FP),J
A	J,G;B	88a,H;A(G)(H*1),G;V$24,G;g	H,G;C(G),G
B	m+0(FP),H
B	64(H),I;B	80a,N;Az$1000,N,N;g	D,N;k	I,G;AG	a3;B	56(H),c;v$4,G;B(c)(G*1),D;B	8(c)(G*1),c;B	Ty17(SB),P;k	D,P;T	a2;B(c),P;A	76a,I;F-8(I),Z;F-12(I),Q;F-4(I),O;AW	X0,X0;Aq	N,X0;B	H,D;R	G,G;A	Z,N;A	Q,I;B	c,H;y$-24;L	P;y$24
B	m+0(FP),c
K	40(c),$0;d	a1;R	D,D
A D,r0+16(FP)
X
a1:B	32(c),G;A	76a,H;F-8(H),J;A(J)(G*1),D;A	H,80(c)
A D,r0+16(FP)
X
a2:B	P,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);a4:Y	a4

TEXT ·Fn32973(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
M	J,J;d	a0;A	G,H;AM$1,G;A	J,J;M$1,H;A$1,H;CMOVQNE	J,H;M	G,G;T	a3;Y	a1;a0:R	D,D
B D,r0+16(FP)
X
a1:B	H,D
B D,r0+16(FP)
X
a2:B	I,H;a3:AE	J,J;A	G,I;AM$1,G;q$32767,G;M$1,I;A$1,I;CMOVQNE	J,I;AE	H,I;M	G,G;T	a2;B	I,H;Y	a1

TEXT ·Fn32976(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25867676,(I)(N*1);F	12(J),N;A(N)(I*1),O;M	O,O;d	a1;A	O,c;A(c)(I*1),c;V$4,c;g	c,I;C(I),I;B	64(D),c;k	c,I;AG	a5;B	56(D),c;v$4,I;B(c)(I*1),P;B	8(c)(I*1),H;B	Ty2(SB),I;k	P,I;T	a4
A	J,l0+8(FP)
A	N,44a;B(H),G;A	O,J;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),I
A	l0+8(FP),J
A	44a,N;a1:A$0,(I)(N*1);B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:V$32,80(G)
X
a4:B	P,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn32990(SB),$96-40
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
C l3+28(FP),I
C l4+32(FP),O
C l5+36(FP),c
B	32(D),P;A	c,Z;A(Z)(P*1),Z;M	Z,Z;AY	a3
B	D,m+0(FP)
F	24(J),Z;A(Z)(P*1),Q;M	Q,Q;d	a0;A	J,Q;A(Q)(P*1),Q;V$32,Q;g	Q,P;C(P),P;B	64(D),Q;k	Q,P;AG	a5;B	56(D),Q;v$4,P;B(Q)(P*1),S;B	8(Q)(P*1),H;B	Ty18(SB),P;k	S,P;T	a4
A	J,l0+8(FP)
A	N,l2+24(FP)
A	I,l3+28(FP)
A	O,l4+32(FP)
A	c,l5+36(FP)
A	Z,84a;B(H),I;y$-40;L	I;y$40
B	m+0(FP),I
B	32(I),N;A	84a,O;A(O)(N*1),J
A	l0+8(FP),O
V$4,O;A(O)(N*1),N
A	l3+28(FP),O
V	O,N;B	D,G
A	l4+32(FP),O
A	l5+36(FP),c
B	I,D;A	N,I
A	l2+24(FP),N
B D,(f);A J,8a;B G,16a;A N,24a;A I,28a;A O,32a;A c,36a;L ·gcasmFwdFn33079(SB)
B	m+0(FP),I
K	40(I),$0;T	a1;Y	a3;a0:B D,(f);A J,8a;B G,16a;A N,24a;A I,28a;A O,32a;A c,36a;L ·gcasmFwdFn32982(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:
X
a3:
X
a4:B	S,D;B	P,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);AF	D,D

TEXT ·Fn32991(SB),$96-40
E
B m+0(FP),D
C l0+8(FP),J
j l1+16(FP),X0
C l2+24(FP),G
C l3+28(FP),N
C l4+32(FP),I
C l5+36(FP),O
B	32(D),c;A	O,P;A(P)(c*1),P;M	P,P;AY	a3
B	D,m+0(FP)
F	24(J),P;A(P)(c*1),Z;M	Z,Z;d	a0;A	J,Z;A(Z)(c*1),Z;V$36,Z;g	Z,c;C(c),c;B	64(D),Z;k	Z,c;AG	a5;B	56(D),Z;v$4,c;B(Z)(c*1),Q;B	8(Z)(c*1),H;B	Ty19(SB),c;k	Q,c;T	a4
A	J,l0+8(FP)
A	G,l2+24(FP)
A	N,l3+28(FP)
A	I,l4+32(FP)
A	O,l5+36(FP)
A	P,84a;B(H),G;y$-40;L	G;y$40
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;A	84a,c;A(c)(H*1),J
A	l0+8(FP),c
V$4,c;A(c)(H*1),H
A	l3+28(FP),c
F(H)(c*1),N
A	l2+24(FP),G
A	l4+32(FP),I
A	l5+36(FP),O
B D,(f);A J,8a;j X0,16a;A G,24a;A N,28a;A I,32a;A O,36a;L ·gcasmFwdFn33080(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;Y	a3;a0:B D,(f);A J,8a;j X0,16a;A G,24a;A N,28a;A I,32a;A O,36a;L ·gcasmFwdFn32983(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:
X
a3:
X
a4:B	Q,D;B	c,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);AF	D,D

TEXT ·Fn33045(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);A	G,H;q$192,G;K	G,$192;T	a1;A	H,G;q$15,H;B	32(D),I;K	H,$10;d	a3;K	H,$11;d	a2;K	H,$13;T	a0;A$-1,H;Y	a1;a0:A	G,H;a1:A	H,D
A D,r0+16(FP)
X
a2:F	4(J),G;A(I)(G*1),G;A(G)(I*1),D
A D,r0+16(FP)
X
a3:F	4(J),H;AM$11,G;q$2097148,G;V(I)(H*1),G;A	G,G;A(G)(I*1),D
A D,r0+16(FP)
X

TEXT ·Fn33117(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;A	I,48a;F-16(I),O;A	O,80(D);F	4(G),O;A(O)(H*1),G;M	G,G;T	a4;F-4(I),G;A$25874288,(H)(G*1);F	4(J),N;Aj$8,(H)(N*1);A	J,O;A$26254004,(H)(O*1);F-4(I),O;A	O,O;A(O)(H*1),O;M	O,O;T	a0;Aj$2,(H)(N*1);Y	a3;a0:
A	J,l0+8(FP)
A	G,60a;A	N,56a;A	O,52a;A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn35766(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	56a,I;AJ(H)(I*1),N;K	D,$1023;AY	a1;q$31,N;A	D,J;AI$5,D;AO	N,D;A	D,N;A	J,D
A	l0+8(FP),J
Y	a2;a1:
A	l0+8(FP),J
F	8(J),O;A	D,(H)(O*1);AO$-32,N;a2:F	16(J),O;A	52a,c;A	c,(H)(O*1);Aj	N,(H)(I*1);V$12,J;AH	D;A	D,(H)(J*1);B	G,D;A	60a,G;A	48a,I;a3:A(H)(G*1),G;F-8(I),J;A	G,(H)(J*1);Y	a5;a4:B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn33116(SB)
B	m+0(FP),H
K	40(H),$0;T	a6;B	H,D;A	48a,I;a5:A	I,80(D)
X
a6:
X

TEXT ·Fn33154(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;A	I,H;A(D)(H*1),I;M	I,I;AY	a2;V$16,J;A(D)(J*1),I;q$-113,I;K	G,$4;AT	a1;K	G,$-1;d	a0;A$1,(D)(H*1);Y	a2;a0:q$112,N;AO	I,N;A	N,(D)(J*1)
X
a1:AI$4,G;AO	G,I;A	I,(D)(J*1)
X
a2:
X

TEXT ·Fn33211(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
U	BL,G;K	G,$191;AG	a1;A	J,G;q$15,J;q$-256,G;K	J,$1;T	a0;v$32,G;BE$83887360,G;a0:B	G,D
B D,r0+16(FP)
X
a1:AI$8,G;A	J,D;AI$16,D;A	G,G;q$-16777216,D;q$-65536,J;v$32,J;BE	J,D;BE	G,D
B D,r0+16(FP)
X

TEXT ·Fn33340(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25880268,(I)(N*1);F	112(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(I)(O*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4
A	J,l0+8(FP)
B(H),G;A	N,J;y$-24;L	G;y$24
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:B D,(f);A J,8a;L ·gcasmFwdFn35751(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:V$32,80(G)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn33461(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);K	N,$1;T	a0;A$152,H;A$148,I;Y	a2;a0:K	N,$2;T	a1;A$160,H;A$156,I;Y	a2;a1:A$144,H;A$140,I;a2:B	32(D),N;V	J,H;A	H,H;A(N)(H*1),H;A	G,G;A	H,(N)(G*1);F(I)(J*1),G;A	G,G;A(N)(G*1),D
A D,r0+24(FP)
X

TEXT ·Fn33480(SB),$40-12
E
B m+0(FP),D
B	32(D),G;B	·_consts+1464(SB),H;A(G)(H*1),H;F	4(H),I;A(I)(G*1),J;M	J,J;d	a0;B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;B	·_consts+1464(SB),I;A(G)(I*1),H;a0:A	H,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn35245(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;B	·_consts+1464(SB),H;A(G)(H*1),J;M	J,J;d	a1;B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;a1:g	·_consts+1464(SB),G;A$0,(G);A$1,D
A D,r0+8(FP)
X
a2:R	D,D
A D,r0+8(FP)
X

TEXT ·Fn33525(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,44a;F-16(G),H;V$-4,G;g	32(D),G;A	H,80(D);A$0,(G);A$28248444,J;B D,(f);A J,8a;L ·gcasmFwdFn35368(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H
A	l0+8(FP),J
F	324(J),I;A(H)(I*1),N;M	N,N;T	a2;A	I,52a;V$284,J;A	44a,G;V$-4,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn33608(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:B	32(H),G;A	52a,I;A	D,(G)(I*1);B	G,H;A	D,N
B	m+0(FP),D
a2:A	N,48a;g	·_consts+1472(SB),H;A(H),J;B D,(f);A J,8a;L ·gcasmFwdFn37808(SB);A	44a,G
B	m+0(FP),H
A	G,80(H);A	48a,D
A D,r0+16(FP)
X

TEXT ·Fn33544(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(J),I;V(H)(I*1),G;A	J,J;A(H)(J*1),J;F	8(J),I;A(I)(H*1),I;F	4(J),N;g	H,N;AV(N),N;A	N,O;AM$5,N;M	O,O;Ad	I,N;K	N,G;AG	a1;F	16(J),I;A(I)(H*1),I;AQ$1,O;AN	a0;F	6(J),I;a0:F(I)(G*2),G;A	G,G;AJ(H)(G*1),G;Y	a2;a1:A$65535,G;a2:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn33567(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,52a;F-16(G),H;F-4(G),I;g	32(D),I;A	H,80(D);A$0,(I);V$-4,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn33568(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;T	a3;B	H,D
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn33569(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;M	D,D;d	a0;B	G,H;Y	a3;a0:B	G,D;B D,(f);L ·gcasmFwdFn33561(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;A	D,N;A(I)(N*1),N;V$48,N;g	N,I;C(I),I;B	64(G),N;k	N,I;AG	a5;B	56(G),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),J;k	O,J;T	a4;B(H),I;A	D,J;B	G,D;y$-24;L	I;y$24
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:B	G,H;a3:A	52a,G;A	G,80(H)
A D,r0+16(FP)
X
a4:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);AF	D,D

TEXT ·Fn33631(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	I,I;A(H)(I*1),I;M	I,I;Ag	a0;R	D,D;Y	a6;a0:A	N,I;A(H)(I*1),I;M	I,I;T	a1;A$1,D;Y	a6;a1:V$10,N;U(H)(N*1),N;M	N,N;d	a4;F	4(I),N;A(N)(H*1),N;M	N,N;AY	a2;R	I,I;Y	a3;a2:V$12,I;A(H)(I*1),I;A(I)(H*1),I;a3:M	I,I;T	a4;A$1,D;Y	a6;a4:F	4(J),N;A(N)(H*1),O;K	O,G;Al	a5;A$1,D;Y	a6;a5:A	G,(H)(N*1);F	8(J),G;A	I,(H)(G*1);A$1,D;a6:
A D,r0+24(FP)
X

TEXT ·Fn33636(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,J;A(J)(H*1),J;A	G,G;A(G)(H*1),G;K	G,J;d	a5;M	J,J;T	a0;R	G,G;Y	a4;a0:M	G,G;T	a1;R	G,G;Y	a4;a1:A	J,I;A(H)(I*1),I;A	G,N;A(H)(N*1),N;K	N,I;d	a2;R	G,G;Y	a4;a2:F	4(J),I;A(H)(I*1),I;F	4(G),N;A(H)(N*1),N;K	N,I;d	a3;R	G,G;Y	a4;a3:V$8,J;U(J)(H*1),J;V$8,G;U(G)(H*1),G;K	G,J;Af	CL;U	CL,G;a4:A	G,D
A D,r0+16(FP)
X
a5:A$1,D
A D,r0+16(FP)
X

TEXT ·Fn33682(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	4(N),I;AJ(H)(I*1),O;A	O,c;q$30,O;F	4(J),P;M$1,c;A$2,c;r	c,O;Aj	O,(H)(I*1);A(P)(H*1),I;M	G,G;AA	a0;R	I,I;Y	a2;a0:F	4(I),O;A(H)(O*1),O;K	O,G;AY	a1;R	I,I;Y	a2;a1:V$12,I;A(I)(H*1),I;F(I)(G*4),I;A	I,I;A(I)(H*1),I;a2:M	I,I;T	a3;R	D,D;Y	a5;a3:F	72(I),O;U(H)(O*1),H;M	H,H;T	a4;R	D,D;Y	a5;a4:
B	D,m+0(FP)
F	4(I),G;A	N,J;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn35515(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a6;A$1,D;a5:
A D,r0+24(FP)
X
a6:R	D,D
A D,r0+24(FP)
X

TEXT ·Fn33697(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25886576,(I)(N*1);F	120(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(I)(O*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4
A	J,l0+8(FP)
B(H),G;A	N,J;y$-24;L	G;y$24
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:B D,(f);A J,8a;L ·gcasmFwdFn35751(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:V$32,80(G)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn33833(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-32(c),O;A	O,80(D);F	360(J),O;A$0,(I)(O*1);F	16(J),O;A$0,(I)(O*1);F	364(J),O;A(O)(I*1),O;M	O,O;d	a1;F	132(O),c;A$0,(I)(c*1);V$8,O;AJ(I)(O*1),c;A	c,P;q$30,c;M$1,P;A$2,P;r	P,c;Aj	c,(I)(O*1);a1:F	376(J),O;A(O)(I*1),O;F	28(O),c;g	c,I;C(I),I;B	64(D),c;k	c,I;AG	a4;B	56(D),c;v$4,I;B(c)(I*1),P;B	8(c)(I*1),H;B	Ty7(SB),I;k	P,I;T	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),I;A	O,J;R	N,N;L	I
B	m+0(FP),I
K	40(I),$0;d	a2
X
a2:B	32(I),D
A	l0+8(FP),G
F	380(G),H;A$0,(D)(H*1);V$384,G
A	l1+12(FP),H
A	H,(D)(G*1);V$32,80(I)
X
a3:B	P,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn33844(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;A	H,56a;V$-16,H;A	H,80(D);R	J,J;A	G,N;A$8540669,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn35679(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;A	D,60a;B	32(H),O;A	56a,N;F-4(N),c
A	l0+8(FP),P
A	P,(O)(c*1);F-8(N),c;A$25888536,(O)(c*1);V$-8,N;A	D,J;A$8540675,G
A	l1+12(FP),I
B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn35664(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;A	60a,J;M	J,J;d	a2;B D,(f);A J,8a;L ·gcasmFwdFn35641(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:B	G,D;a2:A	56a,G;A	G,80(D)
X

TEXT ·Fn33933(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	472(J),H;U(G)(H*1),H;M	H,H;d	a0;A$380,D;Y	a2;a0:F	376(J),H;A(H)(G*1),H;F	392(J),I;A(I)(G*1),I;K	I,H;T	a1;A$380,D;Y	a2;a1:F	380(J),N;A(G)(N*1),N;K	N,H;d	a3;A$396,D;a2:F(J)(D*1),H;A	H,H;A(H)(G*1),I;a3:F	388(J),H;s(G)(H*1),I;Ar$1,I;A	I,D
A D,r0+16(FP)
X

TEXT ·Fn33946(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;F	380(J),H;A(H)(G*1),I;M	I,I;d	ab;F-1(I),N;A	N,(G)(H*1);F	376(J),H;A(H)(G*1),H;F(H)(I*1),I;F-1(I),I;A	I,I;g	G,I;AK(I),I;U	SIB,N;M	I,I;AA	a9;A	I,O;q$192,I;K	I,$128;T	a6;V$380,J;A	J,J;A(G)(J*1),I;M	I,I;Ag	a6;F(I)(H*1),c;F-1(c),c;A	c,c;U(c)(G*1),c;F	62(c),P;U	R10B,P;F-1(I),Z;K	P,$50;AU	a3;K	c,$223;AU	a0;A	Z,(G)(J*1);q$63,O;AI$6,c;AO	c,O;F-12288(O),G;Y	aa;a0:K	c,$239;AU	a1;AM$5,N;q$15,c;q$5,N;F	9432376(c),H;Y	a2;a1:AM$4,N;q$11,N;q$7,c;F	26275337(N),H;A	c,N;a2:A	H,H;U(H)(G*1),H;C	N,I;AQ	I,H;AN	a6;A	Z,(G)(J*1);A$65533,G;Y	aa;a3:M	Z,Z;Ag	a6;AK	R9B,N;K	N,$-65;AY	a6;F(I)(H*1),N;F-2(N),N;A	N,N;U(N)(G*1),N;F	32(N),P;U	R10B,P;q$63,O;F-2(I),Z;K	P,$20;AU	a5;K	N,$239;AU	a4;q$15,N;B	·_consts+1488(SB),H;V	N,H;U(H)(G*1),H;A	c,I;AM$5,c;C	c,c;AQ	c,H;AN	a6;A	Z,(G)(J*1);AI$6,I;q$4032,I;AI$12,N;AO	N,I;AO	I,O;Y	a8;a4:AM$4,c;B	·_consts+1480(SB),H;V	c,H;U(H)(G*1),H;q$7,N;AQ	N,H;AN	a6;A	Z,(G)(J*1);A$65533,G;Y	aa;a5:M	Z,Z;Ag	a6;AK	DIB,P;K	P,$-65;AY	a6;F(I)(H*1),H;F-3(H),H;A	H,H;U(H)(G*1),H;F	16(H),P;U	R10B,P;K	P,$4;AU	a6;A	N,P;AM$4,N;B	·_consts+1480(SB),Z;V	Z,N;U(N)(G*1),N;A	H,Z;q$7,H;AQ	H,N;AT	a7;a6:A$65533,O;Y	a8;a7:F-3(I),H;A	H,(G)(J*1);q$7,Z;AI$12,P;q$258048,P;AI$18,Z;AO	P,Z;AI$6,c;q$4032,c;AO	c,O;AO	Z,O;a8:A	O,G;Y	aa;a9:A	N,G;aa:A	G,D
A D,r0+16(FP)
X
ab:A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn33987(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25890268,(I)(N*1);F	4(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(O)(I*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4;B(H),G;A	N,J;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),I
A	l0+8(FP),J
a1:F	8(J),G;A(G)(I*1),J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:V$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn33988(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25890268,(I)(N*1);F	4(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(O)(I*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4;B(H),G;A	N,J;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),I
A	l0+8(FP),J
a1:F	8(J),G;A(G)(I*1),J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:V$32,80(G)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn34019(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);A$92,J;B D,(f);A J,8a;L ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0;M	D,D;d	a2;A	D,44a;B	32(G),H;F	8(D),I;A$25890616,(H)(I*1);F	4(D),I;A$25890584,(H)(I*1);A	D,I;A$25890520,(H)(I*1);F	12(D),J
A	l0+8(FP),H
V$12,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:B	32(H),G
A	l0+8(FP),H
F	76(H),J;B(J)(G*1),J;A	44a,D;F	76(D),I;B	J,(G)(I*1);V$84,H;B(H)(G*1),H;F	84(D),J;B	H,(G)(J*1);a2:
A D,r0+16(FP)
X

TEXT ·Fn34034(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	4(J),N;A$25890764,(I)(N*1);A	J,N;A$25890712,(I)(N*1);F	8(J),N;A(N)(I*1),N;M	N,N;d	a2;A	N,O;A(I)(O*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a4;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a3
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	N,J;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,D
A	l0+8(FP),J
Y	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:V$32,80(D);A	J,D
A D,r0+16(FP)
X
a3:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn34035(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25890764,(I)(N*1);F-4(J),N;A	N,O;A$25890712,(I)(O*1);F	4(J),O;A(O)(I*1),J;M	J,J;d	a2;A	J,O;A(I)(O*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a4;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a3
B	D,m+0(FP)
A	N,28a;B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,D;A	28a,N;Y	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:V$32,80(D);A	N,D
A D,r0+16(FP)
X
a3:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn34036(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	4(J),N;A$25890764,(I)(N*1);A	J,N;A$25890712,(I)(N*1);F	8(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(I)(O*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4
A	J,l0+8(FP)
B(H),G;A	N,J;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:V$32,80(G)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn34043(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a9;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	12(J),N;A(I)(N*1),N;M	N,N;T	a1;A$1,G;Y	a4;a1:F	8(J),N;A(N)(I*1),J;A	J,N;A(N)(I*1),N;V$16,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a8;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty5(SB),I;k	O,I;T	a7
B	D,m+0(FP)
A	G,l1+12(FP)
B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	D,N;A(N)(I*1),N;V$16,N;g	N,I;C(I),I;B	64(G),N;k	N,I;AG	a6;B	56(G),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),J;k	O,J;T	a5;B(H),I;A	D,J;B	G,D
A	l1+12(FP),G
L	I
B	m+0(FP),I
K	40(I),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:M	D,D;Aa	CL;U	CL,G;B	I,D;a4:V$32,80(D);A	G,D
A D,r0+16(FP)
X
a5:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);a9:AF	D,D;Y	a9

TEXT ·Fn34044(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a9;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	8(J),N;A(I)(N*1),N;M	N,N;T	a1;A$1,G;Y	a4;a1:F	4(J),N;A(N)(I*1),J;A	J,N;A(N)(I*1),N;V$16,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a8;B	56(D),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty5(SB),I;k	O,I;T	a7
B	D,m+0(FP)
A	G,l1+12(FP)
B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	D,N;A(N)(I*1),N;V$16,N;g	N,I;C(I),I;B	64(G),N;k	N,I;AG	a6;B	56(G),N;v$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),J;k	O,J;T	a5;B(H),I;A	D,J;B	G,D
A	l1+12(FP),G
L	I
B	m+0(FP),I
K	40(I),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:M	D,D;Aa	CL;U	CL,G;B	I,D;a4:V$32,80(D);A	G,D
A D,r0+16(FP)
X
a5:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);a9:AF	D,D;Y	a9

TEXT ·Fn34058(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-160(O),N;A	N,80(D);F-152(O),N;F-128(O),c;B$0,(I)(c*1);F-132(O),c;u$0,(I)(c*1);F-140(O),c;B$4294967321,P;B	P,(I)(c*1);F-120(O),c;B$0,(I)(c*1);F-112(O),c;B$0,(I)(c*1);F-104(O),c;B$4785074604081152,P;B	P,(I)(c*1);F-144(O),c;F-100(O),P;A	P,(I)(c*1);F-148(O),c;A$26253776,(I)(c*1);A	N,c;A$26253720,(I)(c*1);F	8(J),c;A(c)(I*1),J;A	J,c;A(I)(c*1),c;V$64,c;g	c,I;C(I),I;B	64(D),c;k	c,I;AG	a4;B	56(D),c;v$4,I;B(c)(I*1),P;B	8(c)(I*1),H;B	Ty0(SB),I;k	P,I;T	a3
B	D,m+0(FP)
A	G,l1+12(FP)
A	O,52a;A	N,48a;B(H),I;A	N,G;y$-24;L	I;y$24
B	m+0(FP),I
K	40(I),$0;T	a1
A	l1+12(FP),J
A	D,G;B	I,D;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35434(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A	48a,J;B D,(f);A J,8a;L ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:A	52a,D;A	D,80(G)
X
a3:B	P,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn34059(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),I;F-160(O),N;A	N,80(D);F-152(O),N;F-128(O),c;B$0,(I)(c*1);F-132(O),c;u$0,(I)(c*1);F-140(O),c;B$4294967321,P;B	P,(I)(c*1);F-120(O),c;B$0,(I)(c*1);F-112(O),c;B$0,(I)(c*1);F-104(O),c;B$4785074604081152,P;B	P,(I)(c*1);F-144(O),c;F-100(O),P;A	P,(I)(c*1);F-148(O),c;A$26253776,(I)(c*1);A	N,c;A$26253720,(I)(c*1);F	4(J),c;A(c)(I*1),J;A	J,c;A(I)(c*1),c;V$64,c;g	c,I;C(I),I;B	64(D),c;k	c,I;AG	a4;B	56(D),c;v$4,I;B(c)(I*1),P;B	8(c)(I*1),H;B	Ty0(SB),I;k	P,I;T	a3
B	D,m+0(FP)
A	G,l1+12(FP)
A	O,52a;A	N,48a;B(H),I;A	N,G;y$-24;L	I;y$24
B	m+0(FP),I
K	40(I),$0;T	a1
A	l1+12(FP),J
A	D,G;B	I,D;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35434(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A	48a,J;B D,(f);A J,8a;L ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:A	52a,D;A	D,80(G)
X
a3:B	P,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn34146(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);A$80,J;B D,(f);A J,8a;L ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0;M	D,D;d	a3;A	D,60a;A	D,J;R	N,N;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn34166(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;A	D,56a;B	32(H),G;A	D,I;A$25893512,(G)(I*1);B	H,D;A$16,J;B D,(f);A J,8a;L ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:B	32(G),G;M	D,D;d	a2;B	·_consts+1496(SB),H;B(H)(G*1),H;F	8(D),J;B	H,(G)(J*1);B	·_consts+1504(SB),H;B(H)(G*1),H;A	D,J;B	H,(G)(J*1);a2:A	56a,H;V$76,H;A	D,(G)(H*1);A	60a,D;a3:
A D,r0+16(FP)
X

TEXT ·Fn34147(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);A$80,J;B D,(f);A J,8a;L ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a0;M	D,D;d	a3;A	D,60a;A	D,J;R	N,N;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn34166(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;A	D,56a;B	32(H),G;A	D,I;A$25893512,(G)(I*1);B	H,D;A$16,J;B D,(f);A J,8a;L ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:B	32(G),G;M	D,D;d	a2;B	·_consts+1512(SB),H;B(H)(G*1),H;F	8(D),J;B	H,(G)(J*1);B	·_consts+1520(SB),H;B(H)(G*1),H;A	D,J;B	H,(G)(J*1);a2:A	56a,H;V$76,H;A	D,(G)(H*1);A	60a,D;a3:
A D,r0+16(FP)
X

TEXT ·Fn34167(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25894384,(I)(N*1);F	68(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(I)(O*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4;B(H),G;A	N,J;y$-24;L	G;y$24
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:V$4,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:V$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn34209(SB),$32-12
E
B m+0(FP),D
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:B	32(D),I;F-32(O),N;A	N,80(D);B	·_consts+1528(SB),N;A(I)(N*1),J;M	J,J;d	a2;A	J,N;A(N)(I*1),N;V$4,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a5;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;k	O,I;T	a4
B	D,m+0(FP)
B(H),G;L	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;B	·_consts+1528(SB),H;A$0,(I)(H*1);Y	a3;a1:R	D,D
A D,r0+8(FP)
X
a2:B	D,G;a3:g	·_consts+1536(SB),I;A$0,(I);V$32,80(G);A$1,D
A D,r0+8(FP)
X
a4:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn34235(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A$25895464,(G)(H*1);F	8(J),H;A(H)(G*1),H;M	H,H;d	a1;F	8(H),I;U(G)(I*1),I;M	I,I;d	a0;A	H,44a;A	H,H;A(H)(G*1),J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A	44a,H;a0:A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G
A	l0+8(FP),J
a1:F	12(J),H;A(H)(G*1),H;M	H,H;d	a2;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G
A	l0+8(FP),J
a2:F	24(J),H;A(H)(G*1),J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn34847(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a4;a3:R	D,D
A D,r0+16(FP)
X
a4:
A D,r0+16(FP)
X

TEXT ·Fn34268(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);K	G,J;d	a0;B	32(D),H;A	N,O;A(H)(O*1),O;M	O,O;AY	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
F	52(G),O;A	O,60a;A(O)(H*1),G;AH	G;A	N,I;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn34269(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a0;B	32(H),I;A	60a,O;A(O)(I*1),N
A	l0+8(FP),O
F	52(O),c;A	N,(I)(c*1);K	N,$-1;d	a0;AH	N;A	O,O;A(O)(I*1),J
A	l1+12(FP),O
A	O,O;A(O)(I*1),G;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);a0:
X
a1:
X

TEXT ·Fn34280(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:F-32(O),I;A	I,80(D);K	J,$25895744;d	a2
B	D,m+0(FP)
B	·_consts+1544(SB),I;A(I)(N*1),I;M	I,I;d	a1;B	·_consts+1552(SB),O;B	64(D),c;C	I,I;A(O)(N*1),N;k	c,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty6(SB),I;k	c,I;T	a4;B(H),I;A	J,G;A	N,J;y$-16;L	I;y$16
B	m+0(FP),I
K	40(I),$0;d	a3
X
a1:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),I
Y	a3;a2:B	D,I;a3:V$32,80(I)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn34357(SB),$40-12
E
B m+0(FP),D
B	32(D),G;g	·_consts+1560(SB),G;A(G),J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),G;B	·_consts+1568(SB),H;A$0,(G)(H*1);B	·_consts+1560(SB),H;A$0,(G)(H*1);B	·_consts+1576(SB),H;A(G)(H*1),J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:R	D,D
A D,r0+8(FP)
X
a1:B	32(G),G;B	·_consts+1584(SB),H;A$0,(G)(H*1);B	·_consts+1576(SB),H;A$0,(G)(H*1);B	·_consts+1592(SB),H;A$0,(G)(H*1);A$1,D
A D,r0+8(FP)
X

TEXT ·Fn34377(SB),$96-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	96(D),c;A	H,P;s	c,H;K	H,$65536;AA	a0;L Hp12(SB);Y	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,l2+16(FP)
A	P,84a;F-48(P),H;A	H,80(D);F-36(P),J;R	N,N;A	N,I;A	I,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn34401(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),I
A	l0+8(FP),J
A	J,O;A(I)(O*1),O;V$24,O;g	O,I;C(I),I;B	64(H),O;k	O,I;AG	a4;B	56(H),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),I;B	Ty7(SB),O;k	c,O;T	a3;A	D,80a;B(I),O;A	D,G
A	l2+16(FP),N
B	H,D;B	I,H;y$-40;L	O;y$40
B	m+0(FP),I
K	40(I),$0;T	a1;A	D,76a;B	I,D;A	80a,J;B D,(f);A J,8a;L ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:A	84a,H;A	H,80(G);A	76a,D
A D,r0+24(FP)
X
a3:B	c,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:Y	a5

TEXT ·Fn34431(SB),$56-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A(H)(I*1),I;M	I,I;AY	a0;F	116(J),I;A(H)(I*1),J;A	J,N;U(H)(N*1),N;M	N,N;T	a2;a0:M	G,G;T	a1;R	H,H;Y	a4;a1:R	D,D;R	J,J;Y	a3;a2:
B	D,m+0(FP)
A	G,l1+12(FP)
A	I,44a;A	J,40a;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;A	40a,H;F(D)(H*1),I;F	1(I),I;A	44a,N;A	I,(G)(N*1)
A	l1+12(FP),I
M	I,I;d	a4;B	G,H;A	40a,J;A	I,G;a3:A	G,G;A	D,(H)(G*1);A	J,H;a4:A	H,D
A D,r0+24(FP)
X

TEXT ·Fn34471(SB),$80-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A(G)(H*1),I;M	I,I;T	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,60a;A	J,H;A(H)(G*1),J;A	J,56a;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	56a,I;M	I,I;d	a1;M	D,D;Ag	a0;A	D,48a;B	H,64a;V$-32,D;A$32,J;A D,(f);A J,4a;L Hp283(SB);C 8a,D;A	56a,G;B	64a,H;A	48a,I;A	G,J;R	N,N;Y	a8;a0:R	D,D;Y	a2;a1:R	D,D;a2:A	D,44a
A	l0+8(FP),I
V$4,I;A(I)(H*1),J;A	J,52a;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;A	52a,H;M	H,H;d	a4;M	D,D;Ag	a3;A	D,40a;B	G,64a;V$-32,D;A$32,J;A D,(f);A J,4a;L Hp283(SB);C 8a,D;A	52a,G;B	64a,H;A	40a,I;A	G,J;R	N,N;Y	a7;a3:R	D,D;Y	a5;a4:R	D,D;a5:
A	l0+8(FP),H
F	16(H),J;V$20,H;A	44a,I;F(I)(I*8),N;F(I)(N*4),I;V	I,D;F(D)(D*8),I;F(D)(I*4),D;V(G)(J*1),D;F(D)(D*8),J;F(D)(J*4),D;V(G)(H*1),D;A	60a,H;A	D,(G)(H*1);a6:
X
a7:A	G,O;U(O)(H*1),O;F(N)(N*8),c;F(N)(c*4),N;V	O,N;F(G)(D*1),G;F	1(G),G;F(I)(J*1),O;K	G,O;AT	a7;B	H,G;A	N,D;Y	a5;a8:A	G,O;U(O)(H*1),O;F(N)(N*8),c;F(N)(c*4),N;V	O,N;F(G)(D*1),G;F	1(G),G;F(I)(J*1),O;K	G,O;AT	a8
B	m+0(FP),G
A	N,D;Y	a2

TEXT ·Fn34481(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	12(J),I;AJ(H)(I*1),I;AV	I,N;M$17,I;d	a0;R	I,I;Y	a2;a0:AQ$1,N;AN	a1;F	14(J),I;Y	a2;a1:F	24(J),O;A(O)(H*1),I;a2:V$16,J;A(J)(H*1),J;A	N,O;AM$5,N;F(I)(G*2),c;M	O,O;Ad	J,N;s	G,N;M	N,N;Ag	a3;F	1(N),G;A	c,D;Y	a5;a3:s	I,c;Ar$1,c;A	c,D
A D,r0+16(FP)
X
a4:V$2,c;a5:A	c,J;AJ(H)(J*1),J;K	J,$256;AT	a6;F-8234(J),O;AJ	O,O;K	O,$65508;AT	a3;V$-8208,J;AJ	J,J;K	J,$24;AN	a7;Y	a3;a6:B	·_consts+1600(SB),O;V	O,J;U(H)(J*1),J;AQ$2,J;AN	a3;a7:AP	G;K	G,$1;AY	a4;F(D)(N*2),c;Y	a3

TEXT ·Fn34749(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25987524,(I)(N*1);F	4(J),N;A(N)(I*1),N;M	N,N;d	a1;A	N,O;A(I)(O*1),O;V$4,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a5;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty2(SB),I;k	c,I;T	a4;B(H),G;A	N,J;y$-24;L	G;y$24
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:V$8,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:V$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
X
a4:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn34808(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,I;A(I)(H*1),O;K	O,$25;T	a0;A$0,(H)(I*1);Y	a1;a0:M	O,O;AY	a2;a1:
B	D,m+0(FP)
F	108(J),I;A(I)(H*1),I;F	72(I),O;A(O)(H*1),O;F	140(J),c;A$0,(H)(c*1);F	112(J),c;A	O,(H)(c*1);F	116(J),H;A	I,J;A	G,N;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn34759(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;a2:
X
a3:
X

TEXT ·Fn34838(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,44a;V$-64,H;A	H,52a;A	H,80(D);A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn34834(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;A	D,J;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35426(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a0;B	H,G
A	l1+12(FP),H
Y	a3;a0:B	H,D;A	52a,J
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,48a;B	H,D
A	l2+16(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn34834(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;A	D,J;B	G,D;A	48a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35426(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,40a;B	H,D;A	48a,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:A	40a,H;M	H,H;A$-1,H
A	l2+16(FP),J
r	J,H;a3:A	44a,J;A	J,80(G);A	H,D
A D,r0+24(FP)
X

TEXT ·Fn3484(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);R	J,J;B D,(f);A J,8a;L ·Fn3096(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G
A	l0+8(FP),H
F	28(H),I;A(G)(I*1),I;M	I,I;d	a0;B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
X
a0:V$16,H;A(H)(G*1),J;A	J,52a;V$-40,J;B D,(f);A J,8a;L ·Fn3096(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;A	52a,I;V$-32,I;A	I,I;A(I)(H*1),I;M	I,I;T	a3;R	J,J;A$8641601,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:
X
a3:F	116(I),D;g	H,D;C(D),D
A	l1+12(FP),G
F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1)
X

TEXT ·Fn34845(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(J),I;A(H)(I*1),I;F	4(G),N;A(H)(N*1),N;K	N,I;T	a3;M	I,I;d	a2;A	J,J;A(J)(H*1),J;F(J)(I*1),N;F-1(N),N;A	N,N;U(N)(H*1),N;A	G,G;A(G)(H*1),G;F(G)(I*1),O;F-1(O),O;A	O,O;U(O)(H*1),O;K	O,N;T	a1;K	I,$1;d	a0;AP	I;Y	a7;a0:R	D,D;Y	a5;a1:R	D,D;Y	a4;a2:A$1,D
A D,r0+16(FP)
X
a3:R	D,D;a4:
A D,r0+16(FP)
X
a5:M	D,D;Af	CL;U	CL,D;Y	a4;a6:AP	I;AH	J;AH	G;a7:A	J,N;U(N)(H*1),N;A	G,O;U(O)(H*1),O;K	O,N;T	a8;K	I,$1;T	a6;R	D,D;Y	a5;a8:s	O,N;A	N,D;Y	a5

TEXT ·Fn34858(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	20(J),N;A(N)(I*1),N;A	N,O;A(O)(I*1),O;V$20,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a6;B	56(D),O;v$4,I;B(I)(O*1),c;B	8(I)(O*1),H;B	Ty6(SB),I;k	c,I;T	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),I;A	N,J;L	I
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),I
A	l0+8(FP),O
F	16(O),c
A	l1+12(FP),J
A	J,P;A(P)(I*1),P;V$68,P;g	I,P;C(P),P;B	64(D),Z;A(c)(I*1),G;k	Z,P;AG	a4;B	56(D),I;v$4,P;B(P)(I*1),c;B	8(P)(I*1),H;B	Ty7(SB),I;k	c,I;T	a3;B(H),I;R	N,N;L	I
B	m+0(FP),I
K	40(I),$0;d	a2;a1:
X
a2:B	32(I),G
A	l0+8(FP),H
V$8,H;A	D,(G)(H*1);V$32,80(I)
X
a3:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn34894(SB),$96-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;B	H,80a;A	80(D),J;A	J,72a;V$-112,J;A	J,76a;A	J,80(D);R	G,G;A$112,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);A	72a,H;V$-100,H;B	80a,I;A$112,(I)(H*1);A	76a,J;A	J,H;A$878368812,(I)(H*1)
A	l2+16(FP),H
C	H,N
B	m+0(FP),D
A	l1+12(FP),G
A	l3+20(FP),I
B D,(f);A J,8a;A G,12a;B N,16a;A I,24a;L ·gcasmFwdFn35804(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),I
A	l0+8(FP),J
A	J,O;A(I)(O*1),O;V$32,O;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a3;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty16(SB),I;k	c,I;T	a2;B(H),I;A	76a,G
A	l3+20(FP),N
y$-40;L	I;y$40
B	m+0(FP),I
K	40(I),$0;d	a1;a0:
X
a1:A	72a,D;A	D,80(I)
X
a2:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);AF	D,D

TEXT ·Fn34949(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	72(J),I;A(I)(H*1),I;F(I)(G*8),G;A	G,G;A(G)(H*1),G;F	16(J),I;A(I)(H*1),I;F	12(J),N;g	H,N;AV(N),N;A	N,O;AM$5,N;M	O,O;Ad	I,N;K	G,N;AN	a1;F	24(J),I;A(I)(H*1),I;AQ$1,O;AN	a0;F	14(J),I;a0:F(I)(G*2),G;A	G,G;AJ(H)(G*1),G;Y	a2;a1:A$65535,G;a2:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn34950(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	72(J),I;A(I)(H*1),I;F(I)(G*8),G;A	G,G;V(H)(G*1),N;F	1(N),G;F	16(J),I;A(I)(H*1),I;F	12(J),O;g	H,O;AV(O),O;A	O,c;AM$5,O;M	c,c;Ad	I,O;K	O,G;AG	a1;F	24(J),G;A(G)(H*1),G;AQ$1,c;AN	a0;F	14(J),G;a0:F(G)(N*2),G;F	2(G),G;A	G,G;AJ(H)(G*1),G;Y	a2;a1:A$65535,G;a2:A	G,D
A D,r0+24(FP)
X

TEXT ·Fn35003(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	I,I;A(H)(I*1),O;M	O,O;AY	a2;F	61(J),O;Ah(O)(H*1),c;AK(c),c;M	c,c;Ag	a1;A	N,P;Ah(H)(P*1),Z;AK(Z),Z;K	Z,c;Al	a0;B	H,64a;A	O,52a;B	P,56a;F	20(J),I;A(H)(I*1),H;A	G,J;A	H,G;A	c,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	52a,H;B	64a,I;U(I)(H*1),H;B	56a,O;u	DL,(I)(O*1);Y	a2;a0:A$8,(H)(I*1)
X
a1:A	N,D;u$0,(H)(D*1)
X
a2:
X

TEXT ·Fn35070(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	8(J),H;A(H)(G*1),I;M	I,I;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,44a;A	I,36a;R	N,N;Y	a2;a0:
X
a1:V$4,N;a2:F(N)(I*1),O;A	O,O;A(O)(G*1),O;M	O,O;d	a3;A	N,40a;A	O,J;B D,(f);A J,8a;L ·gcasmFwdFn35031(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G;A	44a,H
A	l0+8(FP),J
A	36a,I;A	40a,N;a3:K	N,$76;T	a1;F	34(J),I;U(G)(I*1),I;M	I,I;T	a0;A(G)(H*1),J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),D;A	44a,G;A$0,(D)(G*1);Y	a0;a4:
X

TEXT ·Fn35098(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),D;F	28(J),H;A(D)(H*1),H;q$15,H;K	H,$2;AU	a1;T	a0;V$8,G;U(D)(G*1),G;M	G,G;T	a0;F	24(J),G;A$26235996,(D)(G*1);F	20(J),G;A(D)(G*1),G;A$65023,(D)(G*1);a0:F	48(J),G;B$4294967296,H;B	H,(D)(G*1)
X
a1:A	N,G;A$1,(D)(G*1)
X

TEXT ·Fn35234(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:F-32(O),I;A	I,80(D);M	J,J;d	a2;A	G,I;A(N)(I*1),O;M	O,O;AY	a2;F	12(J),O;A(N)(O*1),O;M	O,O;d	a1;B	64(D),I;C	O,N;k	I,N;AG	a5;B	56(D),I;v$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),I;k	O,I;T	a4
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;d	a3;R	D,D
A D,r0+16(FP)
X
a1:A$16,(N)(I*1);a2:B	D,I;A$-1,D;a3:V$32,80(I)
A D,r0+16(FP)
X
a4:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:AF	D,D;Y	a6

TEXT ·Fn35239(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;B	32(D),N;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:F-32(O),I;A	I,80(D);M	J,J;T	a1;B	D,I;Y	a4;a1:A	G,I;A(N)(I*1),O;M	O,O;Ag	a2;B	D,I;Y	a4;a2:F	24(J),O;A(N)(O*1),O;M	O,O;d	a3;B	64(D),I;C	O,N;k	I,N;AG	a6;B	56(D),I;v$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty6(SB),I;k	O,I;T	a5
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;d	a4
X
a3:A$16,(N)(I*1);B	D,I;a4:V$32,80(I)
X
a5:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn35255(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),P;A	P,68a;F-32(P),Z;A	Z,80(D);F-8(P),Z;A	G,(H)(Z*1);F-12(P),Z;A	N,(H)(Z*1);F-16(P),Z;A	G,(H)(Z*1);F-20(P),Z;A	N,(H)(Z*1);F-4(P),H;F-16(P),N;V$-20,P;A	J,G;A$2,O;A	I,c;A	H,J;A	P,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn35253(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
X
a0:A	68a,D;A	D,80(H)
X

TEXT ·Fn35256(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),P;A	P,68a;F-32(P),Z;A	Z,80(D);F-8(P),Z;A	G,(H)(Z*1);F-12(P),Z;A	N,(H)(Z*1);F-16(P),Z;A	G,(H)(Z*1);F-20(P),Z;A	N,(H)(Z*1);F-4(P),H;F-16(P),N;V$-20,P;A	J,G;A$1,O;A	I,c;A	H,J;A	P,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn35253(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
X
a0:A	68a,D;A	D,80(H)
X

TEXT ·Fn35257(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),P;A	P,68a;F-32(P),Z;A	Z,80(D);F-8(P),Z;A	G,(H)(Z*1);F-12(P),Z;A	N,(H)(Z*1);F-16(P),Z;A	G,(H)(Z*1);F-20(P),Z;A	N,(H)(Z*1);F-4(P),H;F-16(P),N;V$-20,P;A	J,G;R	O,O;A	I,c;A	H,J;A	P,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn35253(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
X
a0:A	68a,D;A	D,80(H)
X

TEXT ·Fn35258(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),P;A	P,68a;F-32(P),Z;A	Z,80(D);F-8(P),Z;A	G,(H)(Z*1);F-12(P),Z;A	N,(H)(Z*1);F-16(P),Z;A	G,(H)(Z*1);F-20(P),Z;A	N,(H)(Z*1);F-4(P),H;F-16(P),N;V$-20,P;A	J,G;A$5,O;A	I,c;A	H,J;A	P,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn35253(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
X
a0:A	68a,D;A	D,80(H)
X

TEXT ·Fn35290(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0
B	D,m+0(FP)
B	32(D),G;F	4(J),H;A(H)(G*1),H;M	H,H;d	a1
A	J,l0+8(FP)
F	4(H),I;A(I)(G*1),I;M	I,I;d	a3;A	H,36a;Y	a5;a0:
X
a1:B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),G
K	40(G),$0;d	a0;a2:
X
a3:A	H,J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
Y	a1;a4:B	32(D),N;A	36a,H
A	l0+8(FP),J
A	G,I;B	N,G;a5:F	4(I),N;A(N)(G*1),N;A	N,40a;F	12(I),O;U(G)(O*1),O;M	O,O;d	a6;A	I,44a;A	I,H;A(H)(G*1),J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	44a,I;a6:A	I,J;B D,(f);A J,8a;L ·Fn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	40a,G;M	G,G;T	a4;A	36a,H;Y	a3

TEXT ·Fn3547(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	64(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,44a;B	32(G),H;F	8(D),I;A	I,48a;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);F	16(D),J;A	J,40a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	44a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	48(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:M	H,H;A$27981276,J;r	H,J;A	J,H;B$0,(G)(H*1);A	48a,H;B$0,(G)(H*1);A	40a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn35576(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;F-64(H),I;A	J,N;g	32(D),N;A	I,80(D);A(N),G;M	G,G;T	a0;R	G,G;Y	a3;a0:
B	D,m+0(FP)
A	H,76a;A	I,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,J;A$1,G;R	N,N;A	N,I;A$22932,O;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn35574(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,84a;B	32(H),I;F	16(D),N;A(N)(I*1),J;F	4(D),N;g	I,N;AV(N),G;F	8(D),N;A(N)(I*1),I;A	G,N;AM$5,N;F	6(D),O;M$2,G;r	O,J;M	G,G;Ad	I,N;B	H,D;A	N,G;B D,(f);A J,8a;A G,12a;L ·Fn35782(SB);C 16a,D;A	D,80a
B	m+0(FP),D
A	84a,J;B D,(f);A J,8a;L ·gcasmFwdFn35521(SB);C 16a,D;A	80a,H;K	H,$1;A$1,I;CMOVLLS	I,H
B	m+0(FP),I
K	40(I),$0;d	a2;a1:R	D,D
A D,r0+16(FP)
X
a2:B	I,D;A	H,G;A	76a,H;a3:A	H,80(D);A	G,D
A D,r0+16(FP)
X

TEXT ·Fn35601(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),J;A	J,40a;F-16(J),H;A	H,80(D);F-4(J),H;A	H,52a;A$0,(G)(H*1);V$-4,J;A	J,48a;B D,(f);A J,8a;L ·gcasmFwdFn34499(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	52a,I;A(H)(I*1),H;M	H,H;Ag	a0;R	H,H;Y	a4;a0:A	D,44a;A	D,J;B	G,D;A	48a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn34558(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:M	D,D;T	a3;B	H,G;R	H,H;Y	a4;a3:B	32(H),I;A	44a,N;V$52,N;A(N)(I*1),N;V$4,N;A(N)(I*1),J;B	H,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35193(SB);C 16a,D;Au	D;AQ$31,D;SETCS	DL;U	DL,H
B	m+0(FP),G
a4:A	40a,J;A	J,80(G);A	H,D
A D,r0+24(FP)
X

TEXT ·Fn35640(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
R	G,G;A$112,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l0+8(FP),D
A D,r0+16(FP)
X

TEXT ·Fn35706(SB),$96-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),c;A	O,P;s	c,O;K	O,$65536;AA	a0;L Hp12(SB);Y	a5;a0:B	32(D),O;F-16(P),c;A	c,80(D);F	4(J),Z;A	J,Q;A(Q)(O*1),Q;V$40,Q;g	O,Q;C(Q),Q;B	64(D),S;A(Z)(O*1),O;k	S,Q;AG	a4;B	56(D),Z;v$4,Q;B(Z)(Q*1),S;B	8(Z)(Q*1),H;B	Ty16(SB),Z;k	S,Z;T	a3
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
A	P,84a;A	c,80a;A	O,76a;B(H),O;A	J,G;A	I,N;A	c,J;y$-40;L	O;y$40
B	m+0(FP),D
K	40(D),$0;T	a1;A	76a,J;A	80a,G
A	l1+12(FP),N
A	l2+16(FP),I
A	l3+20(FP),O
B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn35707(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:A	84a,G;A	G,80(H)
A D,r0+24(FP)
X
a3:B	S,D;B	Z,J;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:AF	D,D;Y	a5

TEXT ·Fn35781(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
n	AL,(D);M	I,I;d	a2;M	N,N;Al	a2;B	32(D),H;A	I,I;A(H)(I*1),O;M	O,O;AY	a2;K	N,G;AA	a0;F(J)(N*1),G;A	G,G;u$0,(H)(G*1);A(H)(I*1),G;K	G,$-124;T	a2;R	G,G;Y	a1;a0:A$15,G;A$-124,J;Am	J,G;a1:A	G,(H)(I*1);a2:A	N,D
A D,r0+24(FP)
X

TEXT ·Fn35782(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;M	J,J;T	a0;R	D,D;Y	a2;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,24a;F-32(G),D;A$32,J;A D,(f);A J,4a;L Hp283(SB);C 8a,D
A	l1+12(FP),G
M	G,G;Ag	a1
A	l0+8(FP),J
B	24a,H;A	J,I;R	N,N;Y	a3;a1:R	D,D;a2:
A D,r0+16(FP)
X
a3:A	J,O;AJ(H)(O*1),O;F(N)(N*8),c;F(N)(c*4),N;V	O,N;F(J)(D*2),J;F	2(J),J;F(I)(G*2),O;K	O,J;AU	a3;A	N,D;Y	a2

TEXT ·Fn35814(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
n	AL,(D);A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn35807(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1
A	l2+16(FP),G
M	G,G;d	a4;B	32(H),G
A	l3+20(FP),I
A	I,I;A(G)(I*1),I;M	I,I;AY	a4;A	D,68a
A	l1+12(FP),I
V$60,I;A(G)(I*1),G;A	G,60a;B	H,D;A$64,J;B D,(f);A J,8a;L ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;M	D,D;T	a0;B	32(G),G;Y	a3;a0:A	D,64a;A	D,J;B	G,D;A	60a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:B	32(H),G;A	64a,D;a3:A	68a,H;F	60(H),J;A	D,(G)(J*1);F	8(H),J;AO$40,(G)(J*1);A	H,D;a4:
A D,r0+24(FP)
X

TEXT ·Fn35870(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(J),I;B$0,(H)(I*1);F	12(J),I;B$0,(H)(I*1);F	20(J),N;A$0,(H)(N*1);A	J,N;A$26276404,(H)(N*1);A	G,G;A(H)(G*1),H;M	H,H;AY	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,44a;B	G,48a;A$32,J;B D,(f);A J,8a;L ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;A	44a,H;A	D,(G)(H*1);M	D,D;d	a1
A	l0+8(FP),D
F	8(D),H;A$8,(G)(H*1);A	D,J;a0:A	J,D
A D,r0+16(FP)
X
a1:B	48a,H;A$7,(G)(H*1)
A	l0+8(FP),D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn35911(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;B	·_consts+1608(SB),I;U(H)(I*1),I;AQ$0,I;AN	a0
A	J,l0+8(FP)
A$1,J;A$9762353,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn36001(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l0+8(FP),J
a0:M	J,J;T	a3
X
a1:
X
a2:B	32(D),I;A	H,J;B	I,H;a3:A	J,48a;F	12(J),I;A(I)(H*1),I;A	I,52a;F	8(J),I;A(I)(H*1),J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn36070(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A	48a,J;R	G,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn36083(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A	52a,H;M	H,H;T	a2
X

TEXT ·Fn36033(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	1(N),I;M	G,G;d	af;M	I,I;Ag	a0;R	N,N;Y	ag;a0:A	G,I;A(I)(H*1),N;M	N,N;d	a1;A$1,N;Y	ag;a1:F	124(G),N;A(N)(H*1),N;K	N,$1;d	ag;K	N,$2;d	ad
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	I,56a;F	52(G),N;A	N,52a;A(N)(H*1),O;K	O,$3;T	a6;F	40(G),I;A(I)(H*1),J;A	J,48a;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17203(SB);C 16a,D;M	D,D;d	a2
B	m+0(FP),G
B	32(G),H
A	l0+8(FP),J
A$2,N;Y	ag;a2:
B	m+0(FP),D
A	48a,J;A$2,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17203(SB);C 16a,D;M	D,D;d	a3
B	m+0(FP),G
B	32(G),H
A	l0+8(FP),J
A$3,N;Y	ag;a3:
B	m+0(FP),D
A	48a,J;A$4,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17203(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a4;A	48a,G;V$32,G;A(G)(I*1),G;K	G,$3;A$5,J;A$8,N;Am	N,J;K	G,$2;A$7,G;Am	G,J;A	J,N;B	I,H
A	l0+8(FP),J
Y	ag;a4:B	56a,N;A(N)(I*1),O;M	O,O;d	a5
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;Y	ac;a5:A	52a,c;A(c)(I*1),O;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	c,N;B	I,H;B	56a,I;a6:K	O,$2;T	ab;F	44(G),I;A(H)(I*1),J;A	J,44a;A$2,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17203(SB);C 16a,D;M	D,D;d	a7
B	m+0(FP),G
B	32(G),H
A	l0+8(FP),J
A$3,N;Y	ag;a7:
B	m+0(FP),D
A	44a,J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17203(SB);C 16a,D;M	D,D;d	a8
B	m+0(FP),G
B	32(G),H
A	l0+8(FP),J
A$2,N;Y	ag;a8:
B	m+0(FP),D
A	44a,J;A$4,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn17203(SB);C 16a,D
B	m+0(FP),H
B	32(H),H;M	D,D;d	a9;A	44a,G;V$32,G;A(G)(H*1),G;K	G,$3;A$5,J;A$8,I;Am	I,J;K	G,$2;A$7,G;Am	G,J;A	J,N
A	l0+8(FP),J
Y	ag;a9:B	56a,G;A(G)(H*1),G;M	G,G;d	aa
A	l1+12(FP),G
A	l0+8(FP),J
Y	ac;aa:
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,N;ab:A(H)(N*1),I;F-4(I),N;K	N,$5;AN	ac;B	·_consts+1616(SB),G;F(G)(I*1),G;F-4(G),G;A	G,G;U(H)(G*1),N;Y	ag;ac:F	72(G),I;U(I)(H*1),I;AQ$1,I;AN	ad;V$304,G;A(G)(H*1),G;M	G,G;d	ae;ad:A$5,N;Y	ag;ae:A$6,N;Y	ag;af:M	I,I;SETLE	CL;U	CL,N;ag:K	N,$2;d	ai;K	N,$3;T	ah;F	20(J),G;U(H)(G*1),J;AO$2,J;u	BL,(H)(G*1);A$1,D
A D,r0+24(FP)
X
ah:K	N,$7;Af	CL;U	CL,D
A D,r0+24(FP)
X
ai:F	20(J),G;U(H)(G*1),J;AO$1,J;u	BL,(H)(G*1);A$1,D
A D,r0+24(FP)
X

TEXT ·Fn36050(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	12(J),O;A(O)(H*1),O;M	O,O;T	a0;A$9260281,J;A$9125277,G;A$1586,N;A$8902962,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a4;a0:A	O,G;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn16462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;R	D,D
A D,r0+16(FP)
X
a1:A$9260818,J;A$9125277,G;A$1585,N;A$8902962,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:Y	a3;a4:Y	a4

TEXT ·Fn36054(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a0;B	32(D),H;Y	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:A	J,I;A(I)(H*1),I;A	G,N;A(N)(H*1),N;A	I,O;s(H)(O*1),N;M	N,N;d	a3;BB	SIB;U	SIB,I;F(I)(J*1),N;F	12(N),N;A	N,N;U(H)(N*1),N;M	N,N;T	a2;F(J)(I*4),J;F	4(J),J;A	J,J;A(J)(H*1),J;M	J,J;T	a1;R	I,I;Y	a3;a2:R	I,I;a3:A	I,D
A D,r0+16(FP)
X

TEXT ·Fn36075(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),H;A	J,O;AJ(H)(O*1),O;K	O,$2;d	a0;A$9560245,J;A$9125207,G;A$459,N;A$8507574,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a4;a0:F	20(J),D;B(H)(D*1),D;F	24(J),G;B	D,(H)(G*1);F	36(J),D;A$0,(H)(D*1)
X
a1:A$9260470,J;A$9125207,G;A$458,N;A$8507574,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a3;a2:
X
a3:Y	a3;a4:Y	a4

TEXT ·Fn36095(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;T	a0;B D,(f);L ·gcasmFwdFn36077(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;A	D,H;A$1,(G)(H*1);R	D,D
A D,r0+16(FP)
X
a0:
A	J,l0+8(FP)
B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D;K	D,$-1;T	a1;R	D,D;Y	a5;a1:F	1(D),J;A	J,52a
B	m+0(FP),D
B D,(f);A J,8a;L ·gcasmFwdFn38022(SB);C 16a,D;M	D,D;T	a4
B	m+0(FP),D
B D,(f);L ·gcasmFwdFn36077(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:B	32(G),G;A	D,H;A$2,(G)(H*1);R	D,D
A D,r0+16(FP)
X
a4:A	D,48a;A	D,J
A	l0+8(FP),G
A	52a,N
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	48a,D;a5:
A D,r0+16(FP)
X

TEXT ·Fn36107(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	4(J),O;A(O)(H*1),O;A	O,c;AJ(H)(c*1),c;K	c,$3;d	a0;A$9560280,J;A$9130324,G;A$464,N;A$9089629,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a4;a0:F	12(O),I;A(I)(H*1),J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn14034(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
A D,r0+24(FP)
X
a1:A$9260818,J;A$9130324,G;A$463,N;A$9089629,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:Y	a3;a4:Y	a4

TEXT ·Fn36108(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	4(J),O;A(O)(H*1),O;A	O,c;AJ(H)(c*1),c;K	c,$3;d	a0;A$9560280,J;A$9130324,G;A$501,N;A$8889801,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a4;a0:F	12(O),I;A(I)(H*1),J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn14037(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
A D,r0+24(FP)
X
a1:A$9260818,J;A$9130324,G;A$500,N;A$8889801,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:Y	a3;a4:Y	a4

TEXT ·Fn36111(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	4(J),O;A(O)(H*1),O;A	O,c;AJ(H)(c*1),c;K	c,$3;d	a0;A$9560280,J;A$9130324,G;A$720,N;A$9089654,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a4;a0:F	12(O),I;A(I)(H*1),J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn14034(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
A D,r0+24(FP)
X
a1:A$9260818,J;A$9130324,G;A$719,N;A$9089654,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:Y	a3;a4:Y	a4

TEXT ·Fn36112(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	4(J),O;A(O)(H*1),O;A	O,c;AJ(H)(c*1),c;K	c,$3;d	a0;A$9560280,J;A$9130324,G;A$747,N;A$8889817,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a4;a0:F	12(O),I;A(I)(H*1),J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn14037(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
A D,r0+24(FP)
X
a1:A$9260818,J;A$9130324,G;A$746,N;A$8889817,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:Y	a3;a4:Y	a4

TEXT ·Fn36114(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a1
A	J,l0+8(FP)
M	G,G;A$9155365,J;r	G,J;A	J,52a;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D;F	1(D),J
B	m+0(FP),D
B D,(f);A J,8a;L ·gcasmFwdFn36086(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H
A	l0+8(FP),I
V$12,I;A	D,(H)(I*1);M	D,D;T	a0;A$-1,D
A D,r0+16(FP)
X
a0:A	D,J;B	G,D;A	52a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn37985(SB);C 16a,D;R	D,D
A D,r0+16(FP)
X
a1:A$9260818,J;A$9130324,G;A$795,N;A$8687136,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:Y	a3

TEXT ·Fn36115(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),H;F	12(J),O;A(H)(O*1),J;M	J,J;T	a0;A$9260281,J;A$9130324,G;A$810,N;A$8874154,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a4;a0:A	O,52a;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;A	52a,H;A$0,(G)(H*1);R	D,D
A D,r0+16(FP)
X
a1:A$9260818,J;A$9130324,G;A$809,N;A$8874154,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;L Hp12(SB);Y	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:Y	a3;a4:Y	a4

TEXT ·Fn36243(SB),$40-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
n	AL,(D);M	N,N;d	a3;M	I,I;Ag	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	32(D),O;AH	I;Y	a1;a0:B	32(I),O
A	l1+12(FP),G
A	l0+8(FP),J
A	N,I;A	D,N
B	m+0(FP),D
a1:K	G,N;AN	a3;F	56(J),c;g	c,O;C(O),O;B	64(D),c;k	c,O;AG	a6;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty0(SB),O;k	P,O;T	a5;A	I,28a;B(H),I;AP	N;A	G,J;A	N,G;L	I
B	m+0(FP),I
K	40(I),$0;T	a2;M	D,D;d	a3;A	28a,N;AP	N;K	N,$2;AA	a0;A	D,N;Y	a4;a2:R	D,D
A D,r0+24(FP)
X
a3:R	N,N;a4:A	N,D
A D,r0+24(FP)
X
a5:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);AF	D,D

TEXT ·Fn36281(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	G,G;A$0,(H)(G*1);K	J,$629;AT	a1;F-629(J),G;B	·_consts+1624(SB),J;A(H)(J*1),J;K	J,G;AY	a0;A$-6,D;Y	a3;a0:AI$3,G;V$28253252,G;Y	a2;a1:AI$2,J;F	26283520(J),G;a2:A	G,G;A(H)(G*1),G;A	N,J;A	G,(H)(J*1);R	D,D;a3:
A D,r0+24(FP)
X

TEXT ·Fn36293(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	G,G;A$128,(H)(G*1);K	J,$629;AT	a1;F-629(J),G;B	·_consts+1624(SB),J;A(H)(J*1),J;K	J,G;AY	a0;A$-6,D;Y	a3;a0:AI$3,G;V$28253252,G;Y	a2;a1:AI$2,J;F	26283520(J),G;a2:A	G,G;A(H)(G*1),G;A	N,J;A	G,(H)(J*1);R	D,D;a3:
A D,r0+24(FP)
X

TEXT ·Fn36298(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;A	J,H;U(H)(G*1),D;A	D,H;q$252,H;K	H,$216;T	a0;F	3(J),H;U(H)(G*1),H;F	1(J),I;U(G)(I*1),I;V$2,J;U(J)(G*1),G;AI$18,D;A	I,J;AI$10,I;q$196608,I;AO	D,I;AO	I,H;AI$2,J;q$252,J;V	J,G;AI$8,G;F(H)(G*1),D;F-56613888(D),D
A D,r0+16(FP)
X
a0:F	1(J),H;U(G)(H*1),G;AI$8,D;AO	G,D
A D,r0+16(FP)
X

TEXT ·Fn36301(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	G,c;A(H)(c*1),P;F	1(P),Z;Ah(H)(Z*1),Q;AK(Q),Q;M	Q,Q;Al	a0;A	P,P;U(H)(P*1),P;M	P,P;d	a2;a0:
B	D,m+0(FP)
A	I,O;A	N,I;A	G,N;A	J,G;A$27952848,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn36274(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a1
A D,r0+24(FP)
X
a1:R	D,D
A D,r0+24(FP)
X
a2:A	I,G;u$0,(H)(G*1);U(Z)(H*1),G;B	·_consts+1632(SB),J;V	J,G;U(H)(G*1),G;F	1(I),J;u	CL,(H)(J*1);V$2,(H)(c*1);A$2,D
A D,r0+24(FP)
X

TEXT ·Fn36303(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,J;AU	a0;A	G,I;Y	a1;a0:B	32(D),H;A	G,I;s	J,G;q$-2147483647,G;K	G,$1;Af	CL;U	CL,G;s	G,I;A	I,G;U(G)(H*1),G;q$252,G;K	G,$220;T	a1;F	1(J),G;K	I,G;AG	a1;F-2(I),G;A	G,J;U(J)(H*1),H;q$252,H;K	H,$216;Am	G,I;a1:A	I,D
A D,r0+16(FP)
X

TEXT ·Fn36308(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;A	J,H;F	1(J),I;U(I)(G*1),D;A	D,I;q$252,I;U(H)(G*1),H;K	I,$216;T	a0;F	2(J),I;U(I)(G*1),I;V$3,J;U(J)(G*1),G;A	H,J;AI$10,H;q$196608,H;AI$18,D;AO	H,D;AO	D,I;AI$2,J;q$252,J;V	J,G;AI$8,G;F(I)(G*1),D;F-56613888(D),D
A D,r0+16(FP)
X
a0:AI$8,D;AO	H,D
A D,r0+16(FP)
X

TEXT ·Fn36342(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;K	J,$255;AU	a0;B	·_consts+1640(SB),H;F(H)(J*4),H;A	H,H;A(H)(G*1),G;K	G,$1;T	a1;A$1,D;Y	a2;a0:K	J,$65535;AU	a1;AM$6,J;q$67108860,J;B	·_consts+1640(SB),H;V	J,H;A(H)(G*1),G;K	G,$2;T	a1;A$2,D;Y	a2;a1:A$-400,D;a2:
A D,r0+16(FP)
X

TEXT ·Fn36436(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),O;A	I,c;s	O,I;B	32(D),O;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:F-32(c),I;A	I,80(D);M	J,J;d	a2
B	D,m+0(FP)
A	J,I;A(I)(O*1),I;M	I,I;d	a1;F	508(I),c;F	496(I),P;g	O,P;C(P),P;B	64(D),Z;A(c)(O*1),N;k	Z,P;AG	a5;B	56(D),O;v$4,P;B(O)(P*1),c;B	8(O)(P*1),H;B	Ty16(SB),O;k	c,O;T	a4;B(H),O;A	J,G;A	I,J;y$-16;L	O;y$16
B	m+0(FP),I
K	40(I),$0;d	a3
X
a1:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),I
Y	a3;a2:B	D,I;a3:V$32,80(I)
X
a4:B	c,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn36487(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a3
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	112(J),I;INCQ(H)(I*1);A	J,I;U(H)(I*1),I;AQ$2,I;AN	a0;B D,(f);A J,8a;L ·gcasmFwdFn36511(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H
A	l0+8(FP),J
a0:F	36(J),I;A(H)(I*1),H;M	H,H;T	a1;A$20,G;A$9407825,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn36462(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
A D,r0+16(FP)
X
a1:B D,(f);A J,8a;L ·gcasmFwdFn36466(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G
A	l0+8(FP),J
F	128(J),H;A	H,60a;F	144(J),H;A$0,(G)(H*1);V$164,J;B D,(f);A J,8a;L ·gcasmFwdFn36559(SB)
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),H
F	152(H),I;B$0,(G)(I*1);A	60a,I;A	I,I;A$0,(G)(I*1);F	184(H),I;B$-1,(G)(I*1);V$136,H;B$0,(G)(H*1);R	D,D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X
a3:A$38,D
A D,r0+16(FP)
X

TEXT ·Fn36518(SB),$72-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;F	34(J),O;K	N,$255;A$255,c;A	N,P;BA	c,P;M	P,P;d	a0
A	J,l0+8(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
B	H,56a;A	O,48a;A	P,52a;A	O,J;A	P,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);B	56a,H
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),N
A	48a,O;A	52a,P;a0:F(P)(J*1),D;F	34(D),D;A	D,D;u$0,(H)(D*1);F	12(I),D;A$1,(H)(D*1);F	8(I),D;Aj$11211,(H)(D*1);F	4(I),D;A	N,(H)(D*1);A	I,D;A	O,(H)(D*1)
X

TEXT ·Fn36608(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a1;B	32(D),G;A	J,H;U(H)(G*1),H;M	H,H;d	a0;A	J,D;A$9413518,H;Y	a4;a0:A$1,D;Y	a2;a1:A$1,D;a2:
A D,r0+16(FP)
X
a3:AH	J;AH	H;a4:A	J,I;U(I)(G*1),I;A	H,N;U(N)(G*1),N;K	N,I;T	a5;A	I,P;Y	a6;a5:F-65(I),O;U	R8B,O;F-65(N),c;U	R9B,c;A	I,P;AO$32,I;A	N,Z;AO$32,N;K	O,$26;Ac	I,P;K	c,$26;Ac	N,Z;K	Z,P;T	a7;a6:M	P,P;T	a3;R	P,P;Y	a8;a7:s	Z,P;a8:M	P,P;d	a9;A	D,H;A$9425258,J;Y	ab;a9:A$1,D;Y	a2;aa:AH	D;AH	J;ab:A	D,I;U(I)(G*1),I;A	J,N;U(N)(G*1),N;K	N,I;T	ac;A	I,P;Y	ad;ac:F-65(I),O;U	R8B,O;F-65(N),c;U	R9B,c;A	I,P;AO$32,I;A	N,Z;AO$32,N;K	O,$26;Ac	I,P;K	c,$26;Ac	N,Z;K	Z,P;T	ae;ad:M	P,P;T	aa;R	P,P;Y	af;ae:s	Z,P;af:M	P,P;d	ag;A	H,D;A$9412260,J;Y	ai;ag:A$1,D;Y	a2;ah:AH	H;AH	J;ai:A	H,I;U(I)(G*1),I;A	J,N;U(N)(G*1),N;K	N,I;T	aj;A	I,P;Y	ak;aj:F-65(I),O;U	R8B,O;F-65(N),c;U	R9B,c;A	I,P;AO$32,I;A	N,Z;AO$32,N;K	O,$26;Ac	I,P;K	c,$26;Ac	N,Z;K	Z,P;T	al;ak:M	P,P;T	ah;R	P,P;Y	am;al:s	Z,P;am:M	P,P;d	an;A$9402257,H;Y	ap;an:A$1,D;Y	a2;ao:AH	D;AH	H;ap:A	D,J;U(J)(G*1),J;A	H,I;U(I)(G*1),I;K	I,J;T	aq;A	J,c;Y	ar;aq:F-65(J),N;U	DIB,N;F-65(I),O;U	R8B,O;A	J,c;AO$32,J;A	I,P;AO$32,I;K	N,$26;Ac	J,c;K	O,$26;Ac	I,P;K	P,c;T	as;ar:M	c,c;T	ao;R	c,c;Y	at;as:s	P,c;at:M	c,c;Af	CL;U	CL,D;Y	a2

TEXT ·Fn36701(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;V$828,G;A	G,76a;A(G)(H*1),G;A	G,52a;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D;A	D,48a
B	m+0(FP),G
B	32(G),H;A	52a,I;F(D)(I*1),I;F	1(I),I
A	l1+12(FP),J
F	816(J),N;A(N)(H*1),O;K	O,I;AN	a0;A	O,c;Y	a5;a0:R	I,I;a1:M	I,I;d	a2;A$-1,D;Y	a4;a2:K	D,$-1;d	a3;B	H,80a;F	1(D),N;F	812(J),I;A(H)(I*1),J;A	76a,I;V(H)(I*1),J;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	48a,D;B	80a,H;a3:A	76a,G;A(H)(G*1),J;F(J)(D*1),J;F	1(J),J;A	J,(H)(G*1);R	D,D;a4:
A D,r0+16(FP)
X
a5:V	O,O;M	O,O;Ag	a6;K	I,O;AU	a5;a6:A	N,72a;K	I,O;AU	a9;M	O,O;Ag	a9;A	I,64a;A	O,60a;F	812(J),I;A	I,68a;A(H)(I*1),J;B	G,D;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;M	D,D;T	a7;A	72a,N;A(I)(N*1),O;A	48a,D;B	H,G
A	l1+12(FP),J
B	I,H;A	O,c;A	64a,I;Y	a9;a7:A	72a,O;A	60a,c;A	c,(I)(O*1);A	68a,O;A	D,(I)(O*1);A	48a,D;B	H,G
A	l1+12(FP),J
B	I,H;R	I,I;Y	a1;a8:A	O,c;a9:F	8192(c),O;M	O,O;Ag	aa;K	I,O;AU	a8;aa:K	I,O;AU	ab;M	O,O;Ag	ab;A	O,56a;F	812(J),I;A	I,68a;A(H)(I*1),J;B	G,D;A	O,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn38025(SB);C 16a,D;M	D,D;T	ac
B	m+0(FP),G
A	l1+12(FP),J
ab:V$884,J;B	G,D;A$9742989,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn36746(SB)
B	m+0(FP),G
B	32(G),H;A	48a,D
A	l1+12(FP),J
A$-1,I;Y	a1;ac:
B	m+0(FP),G
B	32(G),H;A	72a,O;A	56a,c;A	c,(H)(O*1);A	68a,O;A	D,(H)(O*1);A	48a,D
A	l1+12(FP),J
R	I,I;Y	a1

TEXT ·Fn36720(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;A	I,52a;F-16(I),O;A	O,80(D);V$-12,I;A	N,(H)(I*1);A	O,I;A	G,(H)(I*1);A$9099983,G;A	O,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn36713(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn36633(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H
A	l0+8(FP),J
F	260(J),I;A$2,(H)(I*1);A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn36594(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:B	32(H),D
A	l0+8(FP),G
V$256,G;A$1,(D)(G*1);A	52a,D;A	D,80(H)
X

TEXT ·Fn36800(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;M	N,N;Ag	a0;R	D,D;Y	a2;a0:A	G,G;A$0,(H)(G*1);R	D,D
A D,r0+24(FP)
X
a1:A	I,D;a2:F(J)(D*1),I;A	I,I;U(H)(I*1),I;M	I,I;d	a3;A	G,O;A	I,(H)(O*1);F	1(D),I;V$4,G;K	N,I;T	a1;Y	a4;a3:A	D,N;a4:A	G,G;A$0,(H)(G*1);A	N,D
A D,r0+24(FP)
X

TEXT ·Fn36844(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,c;s	O,I;B	32(D),O;K	I,$65536;AA	a0;L Hp12(SB);Y	a5;a0:
B	D,m+0(FP)
F-32(c),I;A	I,80(D);K	J,$41;AU	a1;Aw$28,J,I;B	·_consts+1648(SB),c;V	c,I;g	O,I;C(I),I;B	64(D),O;k	O,I;AG	a4;B	56(D),O;v$4,I;B(O)(I*1),c;B	8(O)(I*1),H;B	Ty0(SB),J;k	c,J;T	a3;B(H),I;A	G,J;A	N,G;y$-32;L	I;y$32
B	m+0(FP),I
K	40(I),$0;d	a2;R	D,D
A D,r0+24(FP)
X
a1:
A	G,l1+12(FP)
A	N,l2+16(FP)
A	G,J;R	G,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37982(SB);C 24a,D
A	l1+12(FP),H
A	D,I;s	H,D;M	I,I
A	l2+16(FP),H
r	D,H
B	m+0(FP),I
A	H,D;a2:V$32,80(I)
A D,r0+24(FP)
X
a3:B	c,D;B	Ty1(SB),G;L	Tsig(SB);a4:L	Tbnd(SB);a5:Y	a5

TEXT ·Fn36847(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;T	a0;A$-1,D;Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	12(J),I;A(H)(I*1),J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn17992(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;Ag	a1;R	D,D;Y	a6;a1:B	H,D;B D,(f);L ·gcasmFwdFn17917(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a3;M	D,D;T	a2;B	32(G),G;R	D,D;Y	a5;a2:A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn17923(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:B	32(G),G;a5:
A	l0+8(FP),H
F	4(H),J;A$2,(G)(J*1);V$8,H;A	D,(G)(H*1);A$-1,D;a6:
A D,r0+24(FP)
X

TEXT ·Fn36853(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;T	a0;A$-1,D;Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;A	J,I;A(H)(I*1),J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18690(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;Ag	a1;R	D,D;Y	a6;a1:B	H,D;B D,(f);L ·gcasmFwdFn17917(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;T	a3;M	D,D;T	a2;B	32(G),G;R	D,D;Y	a5;a2:A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn17923(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:B	32(G),G;a5:
A	l0+8(FP),H
F	8(H),J;A$2,(G)(J*1);V$12,H;A	D,(G)(H*1);A$-1,D;a6:
A D,r0+24(FP)
X

TEXT ·Fn36891(SB),$104-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
C l3+24(FP),I
C l4+28(FP),O
C l5+32(FP),c
A	80(D),H;F-32(H),P;A	P,80(D);k	N,$16;AN	a0;A$-1,G;Y	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	N,l2+16(FP)
A	I,l3+24(FP)
A	H,88a;A	P,92a;A	P,J;A	O,G;A	c,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn36889(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;d	a1;B	H,D;A	88a,H;A$-1,G;Y	a5;a1:
A	l1+12(FP),G
F	16(G),P
B	l2+16(FP),I
g$-16,I;B	H,D
A	l0+8(FP),J
A	G,N
A	l3+24(FP),O
A	92a,c;A	P,G;B D,(f);A J,8a;A G,12a;A N,16a;B I,24a;A O,32a;A c,36a;L ·gcasmFwdFn36999(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;A	80(H),J;V$-4,J;A	92a,I;A	I,(G)(J*1);R	I,I;Y	a4;a2:R	D,D
A D,r0+40(FP)
X
a3:V$4,I;a4:A(J)(G*1),N;V	I,N;A	N,N;u$0,(G)(N*1);A(J)(G*1),N;F(N)(I*1),N;F	1(N),N;A	N,N;u$0,(G)(N*1);A(J)(G*1),N;F(N)(I*1),N;F	2(N),N;A	N,N;u$0,(G)(N*1);A(J)(G*1),N;F(N)(I*1),N;F	3(N),N;A	N,N;u$0,(G)(N*1);K	I,$28;T	a3;A	D,G;B	H,D;A	88a,H;a5:A	H,80(D);A	G,D
A D,r0+40(FP)
X

TEXT ·Fn37114(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
F	4(J),H;g	32(D),H;A(H),H;K	H,$13;AG	a0;R	G,G;Y	a4;a0:C	H,G;A$1,I;AI	G,I;M$410,I;T	a3;M$8704,I;T	a2;K	H,$2;d	a1;R	G,G;Y	a4;a1:F	44(J),D
A D,r0+16(FP)
X
a2:F	84(J),D
A D,r0+16(FP)
X
a3:F	52(J),G;a4:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn37268(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$1;d	a0;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	a3
A	l0+8(FP),D
M	D,D;d	a4;B	32(H),G;V$8,D;A$12,(G)(D*1)
X
a0:B D,(f);A J,8a;L ·gcasmFwdFn16147(SB);j 16a,X0
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G
A	l0+8(FP),H
F	8(H),J;A(G)(J*1),G;M	G,G;T	a4;j	X0,40a;B D,(f);j X0,8a;L ·gcasmFwdFn37880(SB);j 16a,X0;j	40a,X1;AR	X1,X1;T	a1;JPC	a2;a1:B$9221120237041090560,G;B	G,X0;a2:
B	m+0(FP),D
B D,(f);j X0,8a;L ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:
X
a4:
X

TEXT ·Fn37269(SB),$96-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$1;d	a0;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	aa
A	l0+8(FP),D
M	D,D;d	ab;B	32(H),G;V$8,D;A$12,(G)(D*1)
X
a0:B D,(f);A J,8a;L ·gcasmFwdFn16147(SB);j 16a,X0
B	m+0(FP),D
K	40(D),$0;T	aa;B	32(D),G
A	l0+8(FP),H
F	8(H),I;A(G)(I*1),G;M	G,G;T	ab;j	X0,80a;A	80(D),J;A	J,72a;F-16(J),G;A	G,80(D);B	X0,I;l$32,I;q$2147483647,I;K	I,$1072243195;AU	a2;K	I,$1045430272;AN	a1;z	X0,X1;Y	a7;a1:AW	X1,X1;R	J,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;j	80a,X1;Y	a7;a2:K	I,$2146435072;AT	a3;z	X0,X1;AZ	X0,X1;z	X1,X2;z	X0,X1;z	X2,X0;Y	a7;a3:A	G,76a;A	G,J;B D,(f);j X0,8a;A J,16a;L ·gcasmFwdFn37864(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	72a,I;F-8(I),N;A	76a,O;A	O,O;q$3,D;j(H)(N*1),X1;j(H)(O*1),X0;K	D,$1;d	a6;K	D,$2;d	a5;K	D,$3;T	a4;B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0;B	X0,G;Av$63,G;B	G,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;j	80a,X1;Y	a7;a4:B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;j	80a,X1;Y	a7;a5:B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0;B	X0,G;Av$63,G;B	G,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;j	80a,X1;Y	a7;a6:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;j	80a,X1;a7:A	J,80(D);AR	X1,X1;T	a8;JPC	a9;a8:B$9221120237041090560,G;B	G,X0;a9:B D,(f);j X0,8a;L ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	aa
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	ab;aa:
X
ab:
X

TEXT ·Fn37270(SB),$96-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$1;d	a0;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	aa
A	l0+8(FP),D
M	D,D;d	ab;B	32(H),G;V$8,D;A$12,(G)(D*1)
X
a0:B D,(f);A J,8a;L ·gcasmFwdFn16147(SB);j 16a,X0
B	m+0(FP),D
K	40(D),$0;T	aa;B	32(D),G
A	l0+8(FP),H
F	8(H),I;A(G)(I*1),G;M	G,G;T	ab;j	X0,80a;A	80(D),J;A	J,72a;F-16(J),G;A	G,80(D);B	X0,I;l$32,I;q$2147483647,I;K	I,$1072243195;AU	a2;K	I,$1044816030;AN	a1;j	·gcf64_3ff0000000000000(SB),X1;Y	a7;a1:AW	X1,X1;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;z	X0,X1;j	80a,X0;Y	a7;a2:K	I,$2146435072;AT	a3;z	X0,X1;AZ	X0,X1;Y	a7;a3:A	G,76a;A	G,J;B D,(f);j X0,8a;A J,16a;L ·gcasmFwdFn37864(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	72a,I;F-8(I),N;A	76a,O;A	O,O;q$3,D;j(H)(N*1),X1;j(H)(O*1),X0;K	D,$1;d	a6;K	D,$2;d	a5;K	D,$3;T	a4;B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;z	X0,X1;j	80a,X0;Y	a7;a4:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;z	X0,X1;j	80a,X0;Y	a7;a5:B	G,D;B D,(f);j X0,8a;j X1,16a;L ·gcasmFwdFn37863(SB);j 24a,X0;B	X0,G;Av$63,G;B	G,X1
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;j	80a,X0;Y	a7;a6:B	G,D;A$1,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37865(SB);j 32a,X0;B	X0,G;Av$63,G;B	G,X1
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;j	80a,X0;a7:A	J,80(D);AR	X0,X0;T	a8;JPC	a9;a8:B$9221120237041090560,G;B	G,X1;a9:z	X1,X0;B D,(f);j X0,8a;L ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	aa
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	ab;aa:
X
ab:
X

TEXT ·Fn37271(SB),$96-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$1;d	a0;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	a7
A	l0+8(FP),D
M	D,D;d	a8;B	32(H),G;V$8,D;A$12,(G)(D*1)
X
a0:B D,(f);A J,8a;L ·gcasmFwdFn16147(SB);j 16a,X0
B	m+0(FP),D
K	40(D),$0;T	a7;B	32(D),G
A	l0+8(FP),H
F	8(H),I;A(G)(I*1),G;M	G,G;T	a8;j	X0,80a;A	80(D),J;A	J,72a;F-16(J),G;A	G,80(D);B	X0,I;l$32,I;q$2147483647,I;K	I,$1072243195;AU	a2;K	I,$1044381696;AN	a1;z	X0,X1;Y	a4;a1:AW	X1,X1;R	J,J;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37894(SB);j 32a,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;j	80a,X1;Y	a4;a2:K	I,$2146435072;AT	a3;z	X0,X1;AZ	X0,X1;z	X1,X2;z	X0,X1;z	X2,X0;Y	a4;a3:A	G,76a;A	G,J;B D,(f);j X0,8a;A J,16a;L ·gcasmFwdFn37864(SB);C 24a,D
B	m+0(FP),G
B	32(G),H;A	76a,I;A	I,I;j(H)(I*1),X0;A	72a,I;V$-8,I;j(H)(I*1),X1;q$1,D;A	D,J;B	G,D;B D,(f);j X0,8a;j X1,16a;A J,24a;L ·gcasmFwdFn37894(SB);j 32a,X0
B	m+0(FP),D
A	l0+8(FP),H
A	72a,J;j	80a,X1;a4:A	J,80(D);AR	X1,X1;T	a5;JPC	a6;a5:B$9221120237041090560,G;B	G,X0;a6:B D,(f);j X0,8a;L ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a7
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	a8;a7:
X
a8:
X

TEXT ·Fn37272(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$1;d	a0;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	ac
A	l0+8(FP),D
M	D,D;d	ad;B	32(H),G;V$8,D;A$12,(G)(D*1)
X
a0:B D,(f);A J,8a;L ·gcasmFwdFn16147(SB);j 16a,X0
B	m+0(FP),D
K	40(D),$0;T	ac;B	32(D),G
A	l0+8(FP),H
F	8(H),J;A(G)(J*1),G;M	G,G;T	ad;B	X0,G;B	G,J;l$32,G;q$2147483647,G;K	G,$1072693248;AT	a2;V$-1072693248,G;AO	G,J;M	J,J;d	a1;z	X0,X1;AZ	X0,X0;AW	X2,X2;Ak	X0,X2;Y	a9;a1:j	·gcf64_3ff921fb54442d18(SB),X2;AC	X0,X2;j	·gcf64_3870000000000000(SB),X1;AB	X1,X2;z	X0,X1;Y	a9;a2:K	G,$1071644671;AU	a4;V$-1048576,G;K	G,$1044381696;AN	a3;z	X0,X1;Y	a8;a3:z	X0,X2;AC	X0,X2;j	·gcf64_3f023de10dfdf709(SB),X1;AC	X2,X1;j	·gcf64_3f49efe07501b288(SB),X3;AB	X3,X1;AC	X2,X1;j	·gcf64_bfa48228b5688f3b(SB),X3;AB	X3,X1;AC	X2,X1;j	·gcf64_3fc9c1550e884455(SB),X3;AB	X3,X1;AC	X2,X1;j	·gcf64_bfd4d61203eb6f7d(SB),X3;AB	X3,X1;AC	X2,X1;j	·gcf64_3fc5555555555555(SB),X3;AB	X3,X1;AC	X2,X1;j	·gcf64_3fb3b8c5b12e9282(SB),X3;AC	X2,X3;j	·gcf64_bfe6066c1b8d0159(SB),X4;AB	X4,X3;AC	X2,X3;j	·gcf64_40002ae59c598ac8(SB),X4;AB	X4,X3;AC	X2,X3;j	·gcf64_c0033a271c8a2d4b(SB),X4;AB	X4,X3;AC	X3,X2;j	·gcf64_3ff0000000000000(SB),X3;AB	X3,X2;Ak	X2,X1;AC	X0,X1;AB	X0,X1;z	X1,X2;z	X0,X1;Y	a9;a4:B	J,I;BTRQ$63,J;B	J,X1;j	·gcf64_3ff0000000000000(SB),X2;AZ	X1,X2;j	·gcf64_3fe0000000000000(SB),X1;AC	X2,X1;j	·gcf64_3f023de10dfdf709(SB),X2;AC	X1,X2;j	·gcf64_3f49efe07501b288(SB),X3;AB	X2,X3;AC	X1,X3;j	·gcf64_bfa48228b5688f3b(SB),X2;AB	X3,X2;AC	X1,X2;j	·gcf64_3fc9c1550e884455(SB),X3;AB	X2,X3;AC	X1,X3;j	·gcf64_bfd4d61203eb6f7d(SB),X2;AB	X3,X2;AC	X1,X2;j	·gcf64_3fc5555555555555(SB),X3;AB	X2,X3;AC	X1,X3;j	·gcf64_3fb3b8c5b12e9282(SB),X2;AC	X1,X2;j	·gcf64_bfe6066c1b8d0159(SB),X4;AB	X2,X4;AC	X1,X4;j	·gcf64_40002ae59c598ac8(SB),X2;AB	X4,X2;AC	X1,X2;j	·gcf64_c0033a271c8a2d4b(SB),X4;AB	X2,X4;AC	X1,X4;j	·gcf64_3ff0000000000000(SB),X2;AB	X2,X4;Ak	X4,X3;SQRTSD	X1,X2;K	G,$1072640819;AT	a5;AC	X2,X3;AB	X3,X2;AB	X2,X2;j	·gcf64_bc91a62633145c07(SB),X1;AB	X2,X1;j	·gcf64_3ff921fb54442d18(SB),X2;AZ	X1,X2;Y	a6;a5:B	X2,G;B$-4294967296,J;ANDQ	G,J;z	X2,X4;AB	X2,X2;AC	X3,X2;B	J,X3;z	X3,X5;AC	X3,X3;AZ	X3,X1;AB	X5,X4;Ak	X4,X1;AB	X5,X5;j	·gcf64_3fe921fb54442d18(SB),X3;AZ	X5,X3;AB	X1,X1;j	·gcf64_3c91a62633145c07(SB),X4;AZ	X1,X4;AZ	X4,X2;AZ	X2,X3;j	·gcf64_3fe921fb54442d18(SB),X2;AB	X3,X2;a6:w	I,I;AA	a7;B	X2,G;Av$63,G;B	G,X2;a7:z	X0,X1;z	X2,X0;a8:z	X0,X2;a9:AR	X1,X1;T	aa;JPC	ab;aa:B$9221120237041090560,G;B	G,X2;ab:z	X2,X0;B D,(f);j X0,8a;L ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	ac
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	ad;ac:
X
ad:
X

TEXT ·Fn37273(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$1;d	a0;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	ab
A	l0+8(FP),D
M	D,D;d	ac;B	32(H),G;V$8,D;A$12,(G)(D*1)
X
a0:B D,(f);A J,8a;L ·gcasmFwdFn16147(SB);j 16a,X0
B	m+0(FP),D
K	40(D),$0;T	ab;B	32(D),G
A	l0+8(FP),H
F	8(H),J;A(G)(J*1),G;M	G,G;T	ac;B	X0,G;B	G,J;l$32,G;q$2147483647,G;K	G,$1072693248;AT	a3;V$-1072693248,G;AO	J,G;M	G,G;d	a1;z	X0,X1;AZ	X0,X0;AW	X2,X2;Ak	X0,X2;z	X1,X0;z	X2,X1;Y	a8;a1:w	J,J;Al	a2;AW	X1,X1;Y	a8;a2:j	·gcf64_400921fb54442d18(SB),X1;Y	a8;a3:K	G,$1071644671;AU	a5;K	G,$1012924417;AN	a4;j	·gcf64_3ff921fb54442d18(SB),X3;Y	a7;a4:z	X0,X1;AC	X0,X0;j	·gcf64_3f023de10dfdf709(SB),X3;AC	X0,X3;j	·gcf64_3f49efe07501b288(SB),X4;AB	X4,X3;AC	X0,X3;j	·gcf64_bfa48228b5688f3b(SB),X4;AB	X4,X3;AC	X0,X3;j	·gcf64_3fc9c1550e884455(SB),X4;AB	X4,X3;AC	X0,X3;j	·gcf64_bfd4d61203eb6f7d(SB),X4;AB	X4,X3;AC	X0,X3;j	·gcf64_3fc5555555555555(SB),X4;AB	X4,X3;AC	X0,X3;j	·gcf64_3fb3b8c5b12e9282(SB),X4;AC	X0,X4;j	·gcf64_bfe6066c1b8d0159(SB),X5;AB	X5,X4;AC	X0,X4;j	·gcf64_40002ae59c598ac8(SB),X5;AB	X5,X4;AC	X0,X4;j	·gcf64_c0033a271c8a2d4b(SB),X5;AB	X5,X4;AC	X4,X0;j	·gcf64_3ff0000000000000(SB),X4;AB	X4,X0;Ak	X0,X3;AC	X1,X3;j	·gcf64_3c91a62633145c07(SB),X2;AZ	X3,X2;AZ	X1,X2;j	·gcf64_3ff921fb54442d18(SB),X3;AB	X3,X2;z	X1,X0;z	X2,X1;Y	a8;a5:w	J,J;AA	a6;j	·gcf64_3ff0000000000000(SB),X1;AB	X0,X1;j	·gcf64_3fe0000000000000(SB),X3;AC	X3,X1;j	·gcf64_3f023de10dfdf709(SB),X3;AC	X1,X3;j	·gcf64_3f49efe07501b288(SB),X4;AB	X4,X3;AC	X1,X3;j	·gcf64_bfa48228b5688f3b(SB),X4;AB	X4,X3;AC	X1,X3;j	·gcf64_3fc9c1550e884455(SB),X4;AB	X4,X3;AC	X1,X3;j	·gcf64_bfd4d61203eb6f7d(SB),X4;AB	X4,X3;AC	X1,X3;j	·gcf64_3fc5555555555555(SB),X4;AB	X4,X3;AC	X1,X3;j	·gcf64_3fb3b8c5b12e9282(SB),X4;AC	X1,X4;j	·gcf64_bfe6066c1b8d0159(SB),X5;AB	X5,X4;AC	X1,X4;j	·gcf64_40002ae59c598ac8(SB),X5;AB	X5,X4;AC	X1,X4;j	·gcf64_c0033a271c8a2d4b(SB),X5;AB	X5,X4;AC	X1,X4;j	·gcf64_3ff0000000000000(SB),X5;AB	X5,X4;Ak	X4,X3;SQRTSD	X1,X1;AC	X1,X3;j	·gcf64_bc91a62633145c07(SB),X4;AB	X3,X4;AB	X4,X1;j	·gcf64_3ff921fb54442d18(SB),X2;AZ	X1,X2;AB	X2,X2;z	X2,X1;Y	a8;a6:j	·gcf64_3ff0000000000000(SB),X1;AZ	X0,X1;j	·gcf64_3fe0000000000000(SB),X2;AC	X1,X2;j	·gcf64_3f023de10dfdf709(SB),X1;AC	X2,X1;j	·gcf64_3f49efe07501b288(SB),X3;AB	X1,X3;AC	X2,X3;j	·gcf64_bfa48228b5688f3b(SB),X1;AB	X3,X1;AC	X2,X1;j	·gcf64_3fc9c1550e884455(SB),X3;AB	X1,X3;AC	X2,X3;j	·gcf64_bfd4d61203eb6f7d(SB),X1;AB	X3,X1;AC	X2,X1;j	·gcf64_3fc5555555555555(SB),X3;AB	X1,X3;AC	X2,X3;j	·gcf64_3fb3b8c5b12e9282(SB),X1;AC	X2,X1;j	·gcf64_bfe6066c1b8d0159(SB),X4;AB	X1,X4;AC	X2,X4;j	·gcf64_40002ae59c598ac8(SB),X1;AB	X4,X1;AC	X2,X1;j	·gcf64_c0033a271c8a2d4b(SB),X4;AB	X1,X4;AC	X2,X4;j	·gcf64_3ff0000000000000(SB),X1;AB	X1,X4;Ak	X4,X3;SQRTSD	X2,X1;B	X1,G;B$-4294967296,J;ANDQ	G,J;AC	X1,X3;B	J,X4;z	X4,X5;AC	X4,X4;AZ	X4,X2;AB	X5,X1;Ak	X1,X2;AB	X2,X3;AB	X5,X3;AB	X3,X3;a7:z	X3,X1;a8:AR	X0,X0;T	a9;JPC	aa;a9:B$9221120237041090560,G;B	G,X1;aa:z	X1,X0;B D,(f);j X0,8a;L ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	ab
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	ac;ab:
X
ac:
X

TEXT ·Fn37274(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$1;d	a0;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	ag
A	l0+8(FP),D
M	D,D;d	ah;B	32(H),G;V$8,D;A$12,(G)(D*1)
X
a0:B D,(f);A J,8a;L ·gcasmFwdFn16147(SB);j 16a,X0
B	m+0(FP),D
K	40(D),$0;T	ag;B	32(D),G
A	l0+8(FP),H
F	8(H),J;A(G)(J*1),J;M	J,J;T	ah;B	X0,J;B	J,I;l$32,J;q$2147483647,J;K	J,$1141899264;AT	a3;AR	X0,X0;T	a1;JPC	a2;a1:z	X0,X1;Y	ac;a2:B$-9223372036854775808,G;ANDQ	I,G;B$4609753056924675352,J;BE	G,J;B	J,X1;Y	ad;a3:K	J,$1071382527;AU	a5;K	J,$1044381696;AT	a4;K	J,$1071382527;z	X0,X1;A$-1,J;Y	a9;a4:z	X0,X1;Y	ac;a5:B	I,N;BTRQ$63,I;B	I,X1;K	J,$1072889855;AU	a7;K	J,$1072037887;AU	a6;z	X1,X2;AB	X1,X1;j	·gcf64_bff0000000000000(SB),X3;AB	X1,X3;j	·gcf64_4000000000000000(SB),X1;AB	X2,X1;Ak	X1,X3;K	J,$1071382527;B	N,I;z	X0,X1;z	X3,X0;A$0,J;Y	a9;a6:j	·gcf64_bff0000000000000(SB),X2;AB	X1,X2;j	·gcf64_3ff0000000000000(SB),X3;AB	X1,X3;Ak	X3,X2;K	J,$1071382527;B	N,I;z	X0,X1;z	X2,X0;A$1,J;Y	a9;a7:K	J,$1073971199;AU	a8;j	·gcf64_bff8000000000000(SB),X2;AB	X1,X2;j	·gcf64_3ff8000000000000(SB),X3;AC	X1,X3;j	·gcf64_3ff0000000000000(SB),X1;AB	X3,X1;Ak	X1,X2;K	J,$1071382527;B	N,I;z	X0,X1;z	X2,X0;A$2,J;Y	a9;a8:j	·gcf64_bff0000000000000(SB),X2;Ak	X1,X2;K	J,$1071382527;B	N,I;z	X0,X1;z	X2,X0;A$3,J;a9:z	X0,X2;AC	X0,X0;z	X0,X3;AC	X0,X0;j	·gcf64_bfa2b4442c6a6c2f(SB),X4;AC	X0,X4;j	·gcf64_bfadde2d52defd9a(SB),X5;AB	X4,X5;AC	X0,X5;j	·gcf64_bfb3b0f2af749a6d(SB),X4;AB	X5,X4;AC	X0,X4;j	·gcf64_bfbc71c6fe231671(SB),X5;AB	X4,X5;AC	X0,X5;j	·gcf64_bfc999999998ebc4(SB),X4;AB	X5,X4;AC	X0,X4;j	·gcf64_3f90ad3ae322da11(SB),X5;AC	X0,X5;j	·gcf64_3fa97b4b24760deb(SB),X6;AB	X5,X6;AC	X0,X6;j	·gcf64_3fb10d66a0d03d51(SB),X5;AB	X6,X5;AC	X0,X5;j	·gcf64_3fb745cdc54c206e(SB),X6;AB	X5,X6;AC	X0,X6;j	·gcf64_3fc24924920083ff(SB),X5;AB	X6,X5;AC	X0,X5;j	·gcf64_3fd555555555550d(SB),X6;AB	X5,X6;AC	X3,X6;AU	aa;AB	X4,X6;AC	X2,X6;AZ	X6,X2;z	X1,X0;z	X2,X1;Y	ad;aa:B	·_consts+1656(SB),N;F(N)(J*8),N;A	N,N;j(G)(N*1),X3;B	·_consts+1664(SB),N;F(N)(J*8),J;A	J,J;g	J,G;AB	X4,X6;AC	X2,X6;AZ(G),X6;AZ	X2,X6;AZ	X6,X3;w	I,I;AA	ab;B	X3,G;Av$63,G;B	G,X3;ab:z	X3,X0;ac:z	X0,X2;z	X1,X0;z	X2,X1;ad:AR	X0,X0;T	ae;JPC	af;ae:B$9221120237041090560,G;B	G,X1;af:z	X1,X0;B D,(f);j X0,8a;L ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	ag
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	ah;ag:
X
ah:
X

TEXT ·Fn37276(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$1;d	a0;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	ad
A	l0+8(FP),D
M	D,D;d	ae;B	32(H),G;V$8,D;A$12,(G)(D*1)
X
a0:B D,(f);A J,8a;L ·gcasmFwdFn16147(SB);j 16a,X0
B	m+0(FP),D
K	40(D),$0;T	ad;B	32(D),G
A	l0+8(FP),H
F	8(H),I;A(G)(I*1),I;M	I,I;T	ae;B	X0,I;B	I,N;l$52,I;q$2047,I;F-969(I),O;K	O,$63;AT	a2;K	I,$969;AN	a1;j	·gcf64_3ff0000000000000(SB),X2;Y	aa;a1:K	I,$1033;AN	a6;R	I,I;a2:B	·_consts+1672(SB),J;j(G)(J*1),X1;B	·_consts+1680(SB),J;j(G)(J*1),X2;B	·_consts+1688(SB),J;j(G)(J*1),X3;B	·_consts+1696(SB),J;j(G)(J*1),X4;B	·_consts+1704(SB),J;j(G)(J*1),X5;B	·_consts+1712(SB),J;g	G,J;B	·_consts+1720(SB),N;j(G)(N*1),X6;B	·_consts+1728(SB),N;g	G,N;B	·_consts+1736(SB),O;B	·_consts+1744(SB),c;AC	X0,X1;AB	X2,X1;z	X1,X7;AZ	X2,X1;AC	X1,X3;AC	X1,X4;AB	X0,X4;AB	X3,X4;z	X4,X1;AC	X4,X4;z	X4,X2;AC	X4,X4;AC	X1,X5;AB(J),X5;AC	X4,X5;AC	X1,X6;AB(N),X6;AC	X2,X6;B	X7,J;B	J,N;AI$4,J;q$2032,J;V	J,O;j(G)(O*1),X2;V	c,J;B	N,O;v$45,N;AB	X1,X2;AB	X6,X2;AB	X5,X2;g(G)(J*1),N;M	I,I;T	a5;AQ$31,O;AT	a3;B$-4544132024016830464,G;g	N,G;B	G,X1;AC	X1,X2;AB	X2,X1;j	·gcf64_7f00000000000000(SB),X2;AC	X1,X2;Y	aa;a3:B$4602678819172646912,G;g	N,G;B	G,X1;AC	X1,X2;z	X1,X3;AB	X2,X1;j	·gcf64_3ff0000000000000(SB),X4;AR	X1,X4;AG	a4;AB	X1,X4;AZ	X1,X3;AB	X2,X3;j	·gcf64_3ff0000000000000(SB),X2;AZ	X4,X2;AB	X2,X1;AB	X3,X1;AB	X4,X1;j	·gcf64_bff0000000000000(SB),X2;AB	X2,X1;a4:j	·gcf64_0010000000000000(SB),X2;AC	X1,X2;Y	aa;a5:B	N,X1;AC	X1,X2;AB	X1,X2;Y	aa;a6:B$-4503599627370496,G;k	N,G;T	a7;AW	X2,X2;Y	aa;a7:K	I,$2047;T	a8;j	·gcf64_3ff0000000000000(SB),X2;AB	X0,X2;Y	aa;a8:j	X0,40a;w	N,N;AA	a9;R	J,J;B D,(f);A J,8a;L ·gcasmFwdFn37870(SB);j 16a,X0
B	m+0(FP),D
A	l0+8(FP),H
z	X0,X2;j	40a,X0;Y	aa;a9:R	J,J;B D,(f);A J,8a;L ·gcasmFwdFn37871(SB);j 16a,X0
B	m+0(FP),D
A	l0+8(FP),H
z	X0,X2;j	40a,X0;aa:AR	X0,X0;T	ab;JPC	ac;ab:B$9221120237041090560,G;B	G,X2;ac:z	X2,X0;B D,(f);j X0,8a;L ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	ad
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	ae;ad:
X
ae:
X

TEXT ·Fn37349(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a5
B	D,m+0(FP)
A	J,l0+8(FP)
M	G,G;T	a2;B	32(D),G;F	12(J),H;A(H)(G*1),H;M	H,H;d	a0;A	H,H;A(H)(G*1),H;M	H,H;d	a0;V$72,H;A(H)(G*1),G;M	G,G;T	a1;a0:A$9844351,J;B D,(f);A J,8a;L ·gcasmFwdFn16175(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;Y	a5;a1:A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn16175(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;T	a3
X
a2:A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:
X
a4:B	32(H),D
A	l0+8(FP),G
V$8,G;A$12,(D)(G*1)
X
a5:
X

TEXT ·Fn37377(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;F	8(J),H;B(H)(G*1),I;w	I,I;d	a1;A	H,44a;R	I,I;R	N,N;Y	a4;a0:
X
a1:A	J,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),J
F	72(J),H;A(H)(G*1),H;M	H,H;d	a2;A	H,40a;A	H,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);A	40a,G;V$12,G
B	m+0(FP),D
g	32(D),G;A(G),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	40a,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),J
a2:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB);Y	a0;a3:A	36a,O;V$16,O
A	l0+8(FP),J
A	O,I;B	H,N;a4:A	I,36a;B	N,48a;A	J,H;A(G)(H*1),G;F(I)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn37392(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;B	32(D),G;B	48a,H;INCQ	H;A	44a,I;B(I)(G*1),N;k	N,H;AU	a3
A	l0+8(FP),J
Y	a1;a5:
X

TEXT ·Fn3739(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;V$-32,G;A	G,36a;A	G,80(D);B D,(f);L ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,G;F-12(G),I;A$8876453,(H)(I*1);F-16(G),I;A$8466352,(H)(I*1);V$-16,G;A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,I;V$-28,I;A$9432926,(H)(I*1);A	36a,G;A	G,I;A$8741275,(H)(I*1);A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B D,(f);L ·gcasmFwdFn9008(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:A	32a,D;A	D,80(G)
X

TEXT ·Fn3741(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	J,J;d	a4;M	G,G;T	a0;A$7,G;Y	a2;a0:M	N,N;T	a1;A$7,G;Y	a2;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	12(J),I;A	N,(H)(I*1);F	4(J),I;A	G,(H)(I*1);F	8(J),I;A$0,(H)(I*1);As	N,G;AI$2,G;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn4327(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),G
A	l0+8(FP),H
A	H,H;A	D,(G)(H*1);M	D,D;A$2,G;A$0,H;r	H,G;a2:A	G,D
A D,r0+24(FP)
X
a3:R	D,D
A D,r0+24(FP)
X
a4:A$3,D
A D,r0+24(FP)
X

TEXT ·Fn37434(SB),$64-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
C l3+24(FP),I
n	AL,(D);w	N,N;AA	a0;M	I,I;d	a5;B	32(D),G;F	4(I),H;A$0,(G)(H*1);A	I,H;A$20,(G)(H*1);Y	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	N,l2+16(FP)
A	I,l3+24(FP)
B D,(f);A J,8a;A G,12a;B N,16a;L ·gcasmFwdFn37497(SB);B 24a,D
B	m+0(FP),H
K	40(H),$0;T	a7;B	32(H),G;w	D,D;AA	a3
A	l0+8(FP),J
M	J,J;T	a1
A	l3+24(FP),H
M	H,H;d	a5;A	H,J;A$18,(G)(J*1);R	J,J;Y	a2;a1:B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn37471(SB);C 16a,D
A	l3+24(FP),G
M	G,G;d	a5
B	m+0(FP),H
B	32(H),H;A	D,J;A(J)(H*1),J;A	G,I;A	J,(H)(I*1);F	4(D),J;A(J)(H*1),J;B	H,D;A	G,H;B	D,G;a2:V$4,H;A	J,(G)(H*1);Y	a5;a3:
B	l2+16(FP),H
k	D,H;AT	a4;R	D,D;Y	a6;a4:
A	l3+24(FP),H
M	H,H;d	a5;F	4(H),J;A$0,(G)(J*1);A	H,H;A$17,(G)(H*1);a5:A$-1,D;a6:
A D,r0+32(FP)
X
a7:R	D,D
A D,r0+32(FP)
X

TEXT ·Fn37448(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;T	a0;A$-1,D;Y	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	32(D),G;F	28(J),H;A	H,60a;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l1+12(FP),J
M	J,J;d	a1;A	J,H;U(G)(H*1),H;M	H,H;T	a2;a1:A	60a,H;A$0,(G)(H*1);R	D,D;Y	a5;a2:B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D;A	D,48a;F	1(D),J;A	J,52a
B	m+0(FP),D
B D,(f);A J,8a;L ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;M	D,D;d	a4;A	48a,I;K	I,$-1;T	a3;M	D,D;Y	a4;a3:A	D,56a;B	H,64a;A	D,J;A	52a,N;B	G,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	56a,H;M	H,H;A	H,D;B	64a,H;a4:A	60a,G;A	D,(H)(G*1);d	a6;R	D,D;a5:
A D,r0+16(FP)
X
a6:
A	l0+8(FP),G
K	G,$-8;d	a7;F	8(G),J;V$12,G;A$0,(H)(G*1);A	J,G;A$14,(H)(G*1);a7:A$-1,D
A D,r0+16(FP)
X

TEXT ·Fn37566(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a7;a0:B	32(D),I;F-32(c),O;A	O,80(D);F	132(J),O;A(I)(O*1),O;M	O,O;d	a1;B	D,I;A$8,D;Y	a3;a1:F	16(J),O;A(O)(I*1),O;M	O,O;T	a2;B	D,I;A$8,D;Y	a3;a2:A	J,c;B	64(D),P;C	O,O;A(c)(I*1),J;k	P,O;AG	a6;B	56(D),I;v$4,O;B(I)(O*1),c;B	8(I)(O*1),H;B	Ty20(SB),I;k	c,I;T	a5
B	D,m+0(FP)
B(H),I;L	I
B	m+0(FP),I
K	40(I),$0;T	a4;a3:V$32,80(I)
A D,r0+24(FP)
X
a4:R	D,D
A D,r0+24(FP)
X
a5:B	c,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:AF	D,D;Y	a7

TEXT ·Fn37567(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),N;A	96(D),O;A	N,c;s	O,N;K	N,$65536;AA	a0;L Hp12(SB);Y	a8;a0:B	32(D),N;F-32(c),O;A	O,80(D);F	12(J),O;A(O)(N*1),O;M	O,O;T	a1;A$11,G;Y	a5;a1:A	J,c;B	64(D),P;C	O,O;A(c)(N*1),N;k	P,O;AG	a7;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty0(SB),O;k	P,O;T	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
B(H),O;A	N,J;A	I,G;y$-32;L	O;y$32
B	m+0(FP),I
K	40(I),$0;T	a2;M	D,D;T	a4
A	l0+8(FP),J
V$112,J
A	l3+20(FP),N
V$16,N;B	I,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37546(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:B	H,I;a4:A	D,G;B	I,D;a5:V$32,80(D);A	G,D
A D,r0+24(FP)
X
a6:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:AF	D,D;Y	a8

TEXT ·Fn37590(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,c;s	O,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	32(D),I;F-32(c),O;A	O,80(D);F	20(J),O;A(O)(I*1),O;M	O,O;d	a1;A	O,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·Fn37590(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),I
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
a1:F	24(J),O;A(O)(I*1),I;M	I,I;d	a2;A	I,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·Fn37590(SB)
B	m+0(FP),D
K	40(D),$0;T	a3
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
a2:B	64(D),I;C	N,N;k	I,N;AG	a5;B	56(D),I;v$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty6(SB),I;k	O,I;T	a4;B(H),I;y$-24;L	I;y$24
B	m+0(FP),I
K	40(I),$0;T	a3;V$32,80(I)
X
a3:
X
a4:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn37670(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);K	G,$224;AU	a0;B	32(D),H;F	20(J),I;F	16(J),N;V$12,J;A	G,O;B	O,c;v$32,O;Az$1813430637,c,c;g	c,O;RCRQ$1,O;l$37,O;Aw$-45,O,c;V	c,G;U	CL,c;U	CL,G;A$3817748708,P;AE	P,G;l$35,G;B	G,P;At	G;F(G)(G*8),G;V	c,G;F(P)(G*1),c;A	O,(H)(I*1);A	P,(H)(N*1);A	G,(H)(J*1);K	c,$4;BH	CL;U	CL,G;Y	a1;a0:A$1,G;a1:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn37685(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
n	AL,(D);M	I,I;d	a3;K	I,$4;T	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A$4,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn37541(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a4;B	32(H),I
A	l2+16(FP),N
A	N,N;A(I)(N*1),N;A	D,O;A	N,(I)(O*1);M	N,N;d	a0
A	l0+8(FP),G
A	G,G;A	D,(I)(G*1);Y	a2;a0:A	D,J
A	l1+12(FP),G
B	H,D;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn37542(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+24(FP)
X
a2:R	I,I;a3:A	I,D
A D,r0+24(FP)
X
a4:A$5,D
A D,r0+24(FP)
X
a5:A$8,D
A D,r0+24(FP)
X

TEXT ·Fn37738(SB),$56-40
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
A	80(D),O;A	O,44a;F-16(O),H;A	H,80(D);B	104(D),H;B	112(D),c;B	168(H),H;U	DIB,I;V$-8,O;B	G,N;A	J,G;B	D,J;B	c,D;L	H;AJ	D,H
B	m+0(FP),c
B	32(c),P;M	H,H;d	a0;B	·_consts+800(SB),G;K	H,$76;A$70,J;Am	J,H;A	H,(P)(G*1);A	44a,G;B$-1,H;Y	a1;a0:A	44a,G;F-8(G),H;B(P)(H*1),H;a1:A	G,80(c);B	H,D
B D,r0+32(FP)
X

TEXT ·Fn37742(SB),$96-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),O;F-16(O),c;A	c,80(D);F-4(O),P;A$0,(H)(P*1);A	c,c;F-8(O),P;A	J,Z;A$2251799814,Q;AE	Q,Z;l$51,Z;Aw$1000000,Z,Q;s	Q,J;Aw$1000,J,Q;B	Z,(H)(c*1);A	Q,(H)(P*1);A	80(D),J;F-112(J),Z;A	Z,80(D);F-16(J),Q;F-24(J),S;F-40(J),W;F-48(J),G;F-8(J),I;B$0,(H)(I*1);F-32(J),N;B$0,(H)(N*1);B$0,(H)(Q*1);B$0,(H)(S*1);B$0,(H)(W*1);B$0,(H)(G*1);Aj$0,(H)(I*1);B	·_consts+1752(SB),Q;A(Q)(H*1),Q;A	Q,(H)(N*1);A(P)(H*1),P;K	P,$999999999;AG	a0;A$28,P;Y	a6;a0:
B	D,m+0(FP)
A	O,64a;A	J,76a;B(c)(H*1),G;w	G,G;AA	a1;R	P,P;Y	a5;a1:A	Z,72a;A	S,84a;A	P,68a;F-92(J),N;F-92(J),I;A	I,80a;A$0,(H)(I*1);A	Z,J;B D,(f);A J,8a;B G,16a;A N,24a;L ·gcasmFwdFn37734(SB)
B	m+0(FP),D
B	32(D),H;A	76a,J;F-104(J),I;B(I)(H*1),I;B	I,O;q$1,I;B	I,c;BF	I;BD	I,O;w	O,O;Aa	R8B;U	R8B,O;A	80a,P;AO(H)(P*1),O;M	O,O;d	a2;B$-1,P;Y	a4;a2:w	I,I;AA	a3;B$-1,P;Y	a4;a3:A	72a,O;A	O,O;B(O)(H*1),O;A	68a,P;A	P,P;g	O,P;k	O,P;BH	R8B;U	R8B,O;AD	c,O;B	O,c;q$1,O;BF	O;BD	O,c;w	O,O;B$-1,O;CMOVQLT	O,P;w	c,c;CMOVQNE	O,P;a4:A	84a,S;a5:B	P,(H)(S*1);F-48(J),H;F-88(J),G;F-52(J),I;A	H,J;A$1,N;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn37752(SB);C 24a,D
B	m+0(FP),H
B	32(H),O;A	76a,c;F-80(c),P;AJ(O)(P*1),P;AO	D,P;AJ	P,P;M	P,P;A$0,P;A$58,Z;r	Z,P;B	H,D;A	c,J;B	O,H;A	64a,O;a6:A	J,80(D);M	P,P;d	a7;g	·_consts+800(SB),H;A	P,(H);a7:A	O,80(D)
X

TEXT ·Fn3775(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0
B	D,m+0(FP)
B	32(D),G;A	J,H;A(H)(G*1),I;M	I,I;d	a1
A	J,l0+8(FP)
B	H,56a;Y	a4;a0:R	D,D
A D,r0+16(FP)
X
a1:B D,(f);A J,8a;L ·gcasmFwdFn4330(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X
a3:B	56a,H
A	l0+8(FP),J
A	40a,I;a4:F	16(I),N;A(N)(G*1),N;A	N,40a;A	I,O;A(G)(O*1),G;M	G,G;d	a5;A	I,44a;B	O,48a;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn4330(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H;B	48a,I;A	D,(H)(I*1);B	G,D;A	44a,I;a5:A	I,J;B D,(f);A J,8a;L ·gcasmFwdFn4330(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;A	40a,H;M	H,H;T	a3;B	56a,H;A$0,(G)(H*1)
A	l0+8(FP),J
Y	a1

TEXT ·Fn37888(SB),$0-20
E
B m+0(FP),D
B l0+8(FP),J
B	J,H;l$52,J;q$2047,J;K	J,$1023;AN	a0;R	G,G;Y	a3;a0:K	J,$1075;AG	a1;A$2,G;Y	a3;a1:V$-1075,J;At	J;A	J,G;A$1,J;v	G,J;Ah-1(J),I;w	I,H;d	a2;R	G,G;Y	a3;a2:w	J,H;A$1,G;A$2,H;Am	H,G;a3:A	G,D
A D,r0+16(FP)
X

TEXT ·Fn37907(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a0;B	32(D),G;A$26953884,D;Y	a2;a0:R	D,D
A D,r0+16(FP)
X
a1:A	H,D;a2:F	4(D),H;A	H,I;A(G)(I*1),I;K	J,I;A$0,N;r	I,N;M	N,N;T	a1;M	I,I;A$0,G;r	H,G;M	G,G;Aa	CL;U	CL,D
A D,r0+16(FP)
X

TEXT ·Fn3792(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	4(J),I;A(I)(H*1),I;A	N,O;Au	N;K	I,N;AG	a0;R	D,D;Y	a2;a0:F(O)(I*1),N;A	J,I;A(I)(H*1),O;F-4(O),c;A	c,c;A(H)(c*1),H;K	H,N;AN	a4
B	D,m+0(FP)
B	I,56a;A	G,J;A	O,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn3781(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a1;R	D,D;Y	a2;a1:B	32(H),G;B	56a,H;A	D,(G)(H*1);a2:
A D,r0+24(FP)
X
a3:R	D,D
A D,r0+24(FP)
X
a4:A	O,D
A D,r0+24(FP)
X

TEXT ·Fn37929(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;s	H,G;K	G,$65536;AA	a0;L Hp12(SB);Y	a8;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,52a;F-16(I),G;A	G,80(D);B D,(f);A J,8a;L ·gcasmFwdFn37928(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;M	D,D;d	a1;A	52a,H;B	G,I;A$-1,G;Y	a5;a1:B	32(G),I
A	l0+8(FP),J
F	28(J),O;g	O,I;C(I),I;B	64(G),O;k	O,I;AG	a7;B	56(G),O;v$4,I;B(O)(I*1),D;B	8(O)(I*1),H;B	Ty7(SB),I;k	D,I;T	a6;B(H),I;A	52a,O;AP	O;B	G,D;A	O,G;A$1,N;y$-24;L	I;y$24
B	m+0(FP),I
K	40(I),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:K	D,$1;d	a4;A	52a,H;A$-1,G;Y	a5;a4:B	32(I),G;A	52a,H;F-1(H),J;U(G)(J*1),G;a5:A	H,80(I);A	G,D
A D,r0+16(FP)
X
a6:B	I,J;B	Ty1(SB),G;L	Tsig(SB);a7:L	Tbnd(SB);a8:Y	a8

TEXT ·Fn37932(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	68(J),I;A(I)(H*1),I;M	I,I;Al	a4
B	D,m+0(FP)
A	J,l0+8(FP)
B	·_consts+1768(SB),O;A(O)(H*1),O;K	O,$28255056;d	a0;A	I,72a;B D,(f);L ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),J
A	72a,I;a0:B	·_consts+1776(SB),O;A(O)(H*1),O;q$-1073741825,I;K	O,I;d	a3;F	68(J),I;A	I,c;A(H)(c*1),P;M	P,P;A	O,Z;r	P,O;A	O,(H)(c*1);d	a2;AO$1073741824,Z;M	O,O;A	Z,P;r	O,Z;A	Z,(H)(c*1);d	a1;A	I,64a;B	c,80a;A	P,76a;Y	a9;a1:A$1,D;Y	a7;a2:A$1,D;Y	a7;a3:R	D,D;Y	a7;a4:F	56(J),G;A(G)(H*1),G;a5:M	G,G;AA	a6;g	·_consts+800(SB),H;A$8,(H);A$-1,G;a6:A	G,D
A D,r0+16(FP)
X
a7:F	56(J),G;A(H)(G*1),G;M	D,D;d	a5;V$68,J;A	J,J;A$0,(H)(J*1);Y	a5;a8:A	Z,P;a9:AQ$30,O;AT	aa;A	O,Z;AO$1073741824,O;A(H)(c*1),Q;K	Z,Q;Am	O,Q;A	Q,(H)(c*1);T	ae;aa:A	80(D),Z;F-16(Z),Q;A	Q,80(D);A$-100,G;Y	ac;ab:V$4,G;ac:A(H)(c*1),Q;K	Q,O;T	ad;F-4(Z),Q;A$0,(H)(Q*1);A(H)(c*1),S;K	S,O;T	ad;A$0,(H)(Q*1);A(H)(c*1),S;K	S,O;T	ad;A$0,(H)(Q*1);A(H)(c*1),S;K	S,O;T	ad;A$0,(H)(Q*1);K	G,$-4;T	ab;A(H)(c*1),Q;K	Q,O;T	ad;A	Z,68a;A	O,60a;Y	ag;ad:A	Z,80(D);ae:A(H)(c*1),O;M	O,O;A	P,Z;r	O,P;A	P,(H)(c*1);T	a8;A$1,D;Y	a7;af:A	64a,I;A	G,O;ag:A	I,J;A	O,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn38010(SB);C 24a,D
B	m+0(FP),D
B	32(D),H;B	80a,I;A(I)(H*1),O;A	60a,G;K	O,G;d	af
A	l0+8(FP),J
A	64a,I;B	80a,c;A	76a,P;A	68a,Z;Y	ad

TEXT ·Fn38031(SB),$0-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
B l2+24(FP),N
C l3+32(FP),I
n	AL,(D);AQ$6,I;AN	a0;F-64(I),H;A	H,H;B	G,I;B	H,G;v	G,I;R	G,G;B	I,N;Y	a1;a0:M	I,I;d	a1;F-64(I),H;At	H;A	I,I;B	G,O;B	I,G;v	G,N;A	H,H;B	H,G;B	O,c;l	G,O;B	I,G;v	G,c;BE	O,N;B	c,G;a1:B	32(D),D;A	J,H;B	G,(D)(H*1);F	8(J),G;B	N,(D)(G*1)
X

TEXT ·Fn3804(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
n	AL,(D);M	J,J;d	a4
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;A	J,I;A(I)(H*1),N;M	N,N;d	a0;B	I,48a;A	N,J;B D,(f);A J,8a;L ·gcasmFwdFn3760(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H;B	48a,I;A	D,(H)(I*1);B	G,D
A	l0+8(FP),J
a0:F	4(J),I;A(I)(H*1),N;M	N,N;d	a1;A	I,44a;A	N,J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn3778(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),I;A	44a,N;A	D,(I)(N*1);B	H,D
A	l0+8(FP),J
B	I,H;a1:F	8(J),I;A(I)(H*1),H;M	H,H;d	a2;A	I,44a;A	H,J;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn3778(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	44a,I;A	D,(G)(I*1);B	H,D
A	l0+8(FP),J
a2:B D,(f);A J,8a;L ·gcasmFwdFn4330(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X
a4:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn3829(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	16(G),H;F	12(G),I;A(I)(D*1),N;A(D)(H*1),O;M	N,N;d	a0;F	16(N),c;A	O,(D)(c*1);a0:M	O,O;d	a1;V$12,O;A	N,(D)(O*1);a1:A	J,N;A(N)(D*1),O;K	O,G;T	a2;A(I)(D*1),I;A	I,(D)(N*1);a2:V$4,J;A(J)(D*1),I;K	I,G;T	a3;A(D)(H*1),G;A	G,(D)(J*1);a3:
X

TEXT ·Fn3893(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
F	4(N),H;B	32(D),J;K	I,H;AT	a0;F	1(N),I;U(I)(J*1),I;K	I,$33;T	a0;F	2(N),I;U(I)(J*1),I;K	I,$45;T	a0;F	3(N),I;U(I)(J*1),I;K	I,$45;d	a1;a0:F	12(G),H;A$60,(J)(H*1);F	56(G),H;A$12,(J)(H*1);V$4,G;A$1,(J)(G*1);F	1(N),D
A D,r0+24(FP)
X
a1:V$56,G;A$16,(J)(G*1);A	H,D
A D,r0+24(FP)
X

TEXT ·Fn3906(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	12(J),H;A	H,60a;A(H)(G*1),H;A	H,48a;F	20(J),I;A	I,56a;A(I)(G*1),D;s	H,D;A	D,44a;A$52,J;A D,(f);A J,4a;L Hp283(SB);C 8a,D;Aw$52,D,G;A	G,52a;V$53300,G
B	m+0(FP),D
A	48a,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn4328(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;M	D,D;T	a0;A$2,D
A D,r0+16(FP)
X
a0:B	32(G),G;A	60a,H;A	D,(G)(H*1);A	44a,H;V	D,H;A	56a,J;A	H,(G)(J*1)
A	l0+8(FP),H
V$16,H;A	52a,J;F(J)(D*1),J;F	53300(J),J;A	J,(G)(H*1);R	D,D
A D,r0+16(FP)
X
a1:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn3921(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	G,G;d	a2;M	N,N;d	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	32(D),H;F(N)(G*1),O;F-1(O),O;A	O,O;U(O)(H*1),O;B	·_consts+168(SB),c;V	c,O;U(O)(H*1),O;A	G,P;U(P)(H*1),P;V	P,c;U(c)(H*1),c;B	·_consts+176(SB),P;A(P)(H*1),P;As	c,c;As	O,c;F(N)(c*1),O;M	P,P;T	a0;B	H,72a;A	P,64a;A	O,60a;L ·gcasmH445(SB);A	64a,D;M	D,D
A	l1+12(FP),G
B	72a,H
A	l0+8(FP),J
A	l2+16(FP),N
A	60a,O;A	D,P
B	m+0(FP),D
a0:d	ae;B	·_consts+184(SB),c;B	D,I;A	O,D;B	H,O;R	H,H;DIVL	P;AI$4,H;V	H,c;A(c)(O*1),c;M	c,c;d	a4;F	21375824(H),P;Y	aa;a1:R	D,D;Y	a3;a2:R	D,D;a3:
A D,r0+24(FP)
X
a4:R	D,D;a5:M	D,D;T	a8;B	·_consts+200(SB),H;A(O)(H*1),H;B	I,D;A	N,I;A	G,N;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn3771(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a7;M	D,D;T	a6;R	D,D;Y	a3;a6:B	32(H),G;F	28(D),H;A	D,(G)(H*1);Y	a3;a7:R	D,D
A D,r0+24(FP)
X
a8:F	4(D),G;A(O)(G*1),D
A D,r0+24(FP)
X
a9:F	21375808(H),P;aa:F	8(P),H;A(H)(O*1),H;K	N,H;d	ab;AN	ac;Y	a4;ab:A	P,68a;B	I,D;A	c,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn3799(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;T	ad
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	68a,P;B	I,O;B	H,I;ac:F	12(P),H;A(H)(O*1),H;AI$4,H;B	·_consts+192(SB),c;V	H,c;A(c)(O*1),c;M	c,c;T	a9;Y	a4;ad:
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	68a,D;B	I,O;B	H,I;Y	a5;ae:L	Tdiv(SB);AF	D,D

TEXT ·Fn4038(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	24(J),G;A(G)(D*1),G;M	G,G;d	a1;F	8(J),G;F	12(J),H;A(H)(D*1),I;A(G)(D*1),G;F	3(I),N;K	G,N;AN	a0
X
a0:F	4(J),G;A(G)(D*1),G;F(G)(I*1),J;B	·_consts+208(SB),N;U(D)(N*1),N;F(G)(I*1),G;F	2(G),G;A	G,G;u	DIB,(D)(G*1);B	·_consts+216(SB),G;AJ(D)(G*1),G;A	J,J;Aj	G,(D)(J*1);V$3,(D)(H*1)
X
a1:
X

TEXT ·Fn408(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	·_consts+24(SB),I;U(I)(H*1),I;M	I,I;d	a0;B	·_consts+32(SB),I;A$0,(H)(I*1);B	·_consts+40(SB),I;A$10313,(H)(I*1);B	·_consts+48(SB),I;A$0,(H)(I*1);B	·_consts+56(SB),I;A$0,(H)(I*1);a0:
B	D,m+0(FP)
B	·_consts+64(SB),I;U(H)(I*1),I;M	I,I;d	a1;A$27964192,J;B D,(f);A J,8a;L ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;B	·_consts+72(SB),I;A(H)(I*1),I;B	·_consts+80(SB),N;A	I,(H)(N*1);B	·_consts+64(SB),I;u$0,(H)(I*1);a1:g	·_consts+88(SB),H;A(H),G;A$28010096,J;B D,(f);A J,8a;B G,16a;L ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn4152(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	20(J),I;A(I)(H*1),I;F	16(J),O;A	O,60a;s(H)(O*1),I;A	I,56a;A	G,J;A	N,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn3788(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H
A	l1+12(FP),I
A	I,O;A(O)(H*1),J;M	J,J;d	a1;A	56a,N;M	N,N;d	a0;B	H,72a;B	O,64a;A	60a,I;A(I)(H*1),G;B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);B	72a,H
A	l1+12(FP),I
A	56a,N;B	64a,O;a0:A(O)(H*1),G;V	N,G;A	G,G;u$0,(H)(G*1);F	4(I),G;A	N,(H)(G*1);R	D,D
A D,r0+24(FP)
X
a1:A$2,D
A D,r0+24(FP)
X
a2:R	D,D
A D,r0+24(FP)
X

TEXT ·Fn4211(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	G,I;U(H)(I*1),I;K	I,$47;d	a1;B	·_consts+224(SB),N;F(N)(I*4),I;A	I,I;A(H)(I*1),I;K	I,$255;d	a0;A	J,I;A$3140,(H)(I*1);F	68(J),I;A(H)(I*1),I;F	64(J),N;V$100,J;s(H)(N*1),I;A	I,(H)(J*1);A	G,D
A D,r0+24(FP)
X
a0:A	J,J;A$3138,(H)(J*1);A	G,D
A D,r0+24(FP)
X
a1:A	J,J;A$3139,(H)(J*1);F	1(G),D
A D,r0+24(FP)
X

TEXT ·Fn423(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),P;A	P,68a;F-16(P),Z;A	Z,80(D);F-4(P),Z;A	N,(H)(Z*1);M	J,J;T	a0;R	H,H;R	Q,Q;Y	a2;a0:F	36(J),Z;A(Z)(H*1),Z;M	Z,Z;T	a1;R	Q,Q;R	H,H;Y	a2;a1:F	32(Z),Q;V$28,Z;A(Q)(H*1),Q;A(Z)(H*1),H;a2:
B	D,m+0(FP)
A	N,I;A	H,O;A	Q,c;A	G,N;A	J,G;A$1,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn421(SB)
B	m+0(FP),H
K	40(H),$0;d	a3
X
a3:A	68a,D;A	D,80(H)
X

TEXT ·Fn4235(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	64(J),I;F	128(J),N;U(H)(N*1),N;A(I)(H*1),I;M	N,N;d	a0;F	80(J),N;A(N)(H*1),N;Y	a1;a0:A	G,N;a1:F	68(J),O;A	I,(H)(O*1);A	J,I;A$3164,(H)(I*1);F	32(J),I;A(I)(H*1),I;A	I,O;A	N,(H)(O*1);V$84,J;B(H)(J*1),J;F	8(I),N;B	J,(H)(N*1);F	40(I),J;A$2,(H)(J*1);A	G,D
A D,r0+24(FP)
X

TEXT ·Fn424(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),P;A	P,68a;F-16(P),Z;A	Z,80(D);F-4(P),Z;A	N,(H)(Z*1);M	J,J;T	a0;R	H,H;R	Q,Q;Y	a2;a0:F	36(J),Z;A(Z)(H*1),Z;M	Z,Z;T	a1;R	Q,Q;R	H,H;Y	a2;a1:F	32(Z),Q;V$28,Z;A(Q)(H*1),Q;A(Z)(H*1),H;a2:
B	D,m+0(FP)
A	N,I;A	H,O;A	Q,c;A	G,N;A	J,G;A$2,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;L ·gcasmFwdFn421(SB)
B	m+0(FP),H
K	40(H),$0;d	a3
X
a3:A	68a,D;A	D,80(H)
X

TEXT ·Fn4262(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	16(J),G;A(G)(D*1),G;M	G,G;d	a0;V$8,G;A$0,(D)(G*1);a0:F	20(J),G;A(G)(D*1),G;M	G,G;d	a1;V$8,G;A$0,(D)(G*1);a1:F	24(J),G;A(G)(D*1),G;M	G,G;d	a2;V$8,G;A$0,(D)(G*1);a2:F	28(J),G;A(G)(D*1),G;M	G,G;d	a3;V$8,G;A$0,(D)(G*1);a3:F	36(J),G;A(G)(D*1),G;M	G,G;d	a4;V$8,G;A$0,(D)(G*1);a4:F	56(J),G;B$0,(D)(G*1);F	48(J),G;A$3181,(D)(G*1);F	40(J),G;Aj$256,(D)(G*1);F	12(J),G;A$0,(D)(G*1);F	4(J),G;B$0,(D)(G*1)
X

TEXT ·Fn4326(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);M	G,G;d	a2;M	N,N;d	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	32(D),H;F(N)(G*1),O;F-1(O),O;A	O,O;U(O)(H*1),O;B	·_consts+168(SB),c;V	c,O;U(O)(H*1),O;A	G,P;U(P)(H*1),P;V	P,c;U(c)(H*1),c;B	·_consts+232(SB),P;A(P)(H*1),P;As	c,c;As	O,c;F(N)(c*1),O;M	P,P;T	a0;B	H,72a;A	P,64a;A	O,60a;L ·gcasmH445(SB);A	64a,D;M	D,D
A	l1+12(FP),G
B	72a,H
A	l0+8(FP),J
A	l2+16(FP),N
A	60a,O;A	D,P
B	m+0(FP),D
a0:d	ae;B	·_consts+240(SB),c;B	D,I;A	O,D;B	H,O;R	H,H;DIVL	P;AI$4,H;V	H,c;A(c)(O*1),c;M	c,c;d	a4;F	21699216(H),P;Y	aa;a1:R	D,D;Y	a3;a2:R	D,D;a3:
A D,r0+24(FP)
X
a4:R	D,D;a5:M	D,D;T	a8;B	·_consts+200(SB),H;A(O)(H*1),H;B	I,D;A	N,I;A	G,N;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn3771(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a7;K	D,$9;AN	a6;R	D,D;Y	a3;a6:B	32(H),G;F	28(D),H;A	D,(G)(H*1);Y	a3;a7:R	D,D
A D,r0+24(FP)
X
a8:F	4(D),G;A(O)(G*1),D
A D,r0+24(FP)
X
a9:F	21699200(H),P;aa:F	8(P),H;A(H)(O*1),H;K	N,H;d	ab;AN	ac;Y	a4;ab:A	P,68a;B	I,D;A	c,J;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn3799(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;T	ad
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	68a,P;B	I,O;B	H,I;ac:F	12(P),H;A(H)(O*1),H;AI$4,H;B	·_consts+248(SB),c;V	H,c;A(c)(O*1),c;M	c,c;T	a9;Y	a4;ad:
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	68a,D;B	I,O;B	H,I;Y	a5;ae:L	Tdiv(SB);AF	D,D

TEXT ·Fn4344(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),O;A	96(D),c;A	O,P;s	c,O;K	O,$65536;Al	a7
B	D,m+0(FP)
B	32(D),O;F-32(P),c;A	c,80(D);F	4(N),Z;B	·_consts+256(SB),Q;V(O)(Z*1),Q;A	Q,Q;A(Q)(O*1),Q;F-48(P),S;A	S,80(D);V$-36,P;A	J,(O)(P*1);AQ$2,Q;AN	a4;K	G,$5;AT	a1;F	12(J),S;A(O)(S*1),S;K	S,$45;d	a0;F	16(J),S;A(S)(O*1),S;K	S,$45;T	a2;R	H,H;Y	a9;a0:R	H,H;Y	a9;a1:M	G,G;d	ae;a2:A	J,S;A(O)(S*1),S;K	S,$45;d	a3;F(J)(G*4),S;F-4(S),S;A	S,S;A(S)(O*1),S;K	S,$45;T	a5;R	H,H;Y	a9;a3:R	H,H;Y	a9;a4:K	G,$4;AT	a5;A	J,S;A(S)(O*1),S;AO$32,S;K	S,$120;T	a5;F	4(J),S;A(S)(O*1),S;AO$32,S;K	S,$110;T	a5;F	8(J),S;A(S)(O*1),S;K	S,$45;T	a5;F	12(J),S;A(O)(S*1),S;K	S,$45;d	a6;a5:A	G,S;AI$2,S;M	S,S;d	ae
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	c,60a;A	Z,56a;A	Q,48a;A	P,52a;A	J,H;Y	ag;a6:R	H,H;Y	a9;a7:L Hp12(SB);a8:AF	D,D;Y	a8;a9:A	c,80(D);M	H,H;d	aa;A	N,c;g	O,c;C(c),c;B	64(D),P;A(O)(Z*1),N;k	P,c;AG	ad;B	56(D),O;v$4,c;B(O)(c*1),P;B	8(O)(c*1),H;B	Ty13(SB),O;k	P,O;T	ac;B(H),O;R	I,I;y$-24;L	O;y$24
B	m+0(FP),O
K	40(O),$0;d	ab;R	D,D
A D,r0+24(FP)
X
aa:B	D,O;A$11,D;ab:V$32,80(O)
A D,r0+24(FP)
X
ac:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);ad:L	Tbnd(SB);ae:A$1,H;Y	a9;af:B	G,D;A	Z,G
A	l2+16(FP),N
A	60a,c;A	56a,Z;A	O,Q;B	H,O;A	P,J
A	l0+8(FP),H
A	52a,P;ag:F	4(J),S;A	S,(O)(P*1);A	J,S;A(O)(S*1),J;K	J,$46;d	am;B D,(f);A J,8a;L ·gcasmFwdFn4351(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;K	D,$1;T	ah;A	48a,O;AQ$5,O;AN	ai;Y	aj;ah:K	D,$5;T	al;A	48a,O;ai:A	52a,c;A(c)(H*1),P
A	l1+12(FP),Z
A	l0+8(FP),J
F(J)(Z*4),Q;K	P,Q;AT	af;Y	ak;aj:B	G,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	60a,c;A	56a,Z;B	H,O;R	H,H;Y	a9;ak:B	G,D;A	Z,G
A	l2+16(FP),N
A	60a,c;A	56a,Z;B	H,O;Y	ae;al:B	G,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	60a,c;A	56a,Z;B	H,O;R	H,H;Y	a9;am:A	H,J;R	H,H;Y	a9

TEXT ·Fn4357(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
n	AL,(D);A	O,c;A$27,P;A	I,O;A	N,I;A	G,N;A	J,G;A$28081424,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn4355(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;T	a1;M	D,D;d	a4;B	32(H),G;B	·_consts+264(SB),I;A(I)(G*1),J
A	l0+8(FP),I
K	I,J;d	a4;M	J,J;T	a0;R	H,H;Y	a3;a0:A	D,88a;A	J,92a;B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn4356(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;A	92a,G;F	84(G),I;A(I)(H*1),J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn3782(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:R	D,D
A D,r0+32(FP)
X
a2:B	32(H),G;A	D,H;A	88a,D;a3:g	·_consts+264(SB),G;A	H,(G);a4:
A D,r0+32(FP)
X

TEXT ·Fn442(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;F	8(J),O;U(I)(O*1),O;K	O,$8;T	a0;A	J,O;A(O)(I*1),O;V$16,O;A(O)(I*1),O;Y	a3;a0:R	D,D;a1:
A D,r0+16(FP)
X
a2:A	c,O;a3:F	8(O),c;A(c)(I*1),c;M	c,c;T	a2
B	D,m+0(FP)
A	J,l0+8(FP)
V$4,O;A(O)(I*1),G;A	G,64a;F	8(G),O;B(O)(I*1),c;w	c,c;T	a4;A	O,68a;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),I;A	68a,G;B(G)(I*1),c;A	64a,G
A	l0+8(FP),J
a4:B	·_consts+96(SB),O;A(O)(I*1),O;B	·_consts+104(SB),P;A(P)(I*1),P;AO	c,P;F(O)(P*4),P;A	P,P;A(P)(I*1),P;K	P,$-1;d	a5;F(O)(P*1),Z;F	24(Z),Z;A	Z,Z;A(Z)(I*1),Z;V	O,P;K	Z,G;d	aa;A	O,56a;B	c,72a;Y	ab;a5:R	G,G;a6:M	G,G;T	a7;R	D,D;Y	a1;a7:A	G,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a9;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a8;B(H),G;y$-32;L	G;y$32
B	m+0(FP),G
K	40(G),$0;d	a1;R	D,D
A D,r0+16(FP)
X
a8:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a9:L	Tbnd(SB);aa:A	P,G;Y	a6;ab:F	16(P),Q;B(I)(Q*1),Q;k	Q,c;T	ac;M	Z,Z;d	ac;F	16(Z),Q;A(I)(Q*1),N;F	16(G),Q;A(I)(Q*1),Q;K	Q,N;T	ac;A	P,60a;F	20(Z),J;V$20,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	ae;B	H,D;A	64a,G
A	l0+8(FP),J
A	56a,O;B	72a,c;A	60a,P;ac:V$12,P;A(P)(I*1),P;K	P,$-1;d	ad;F(P)(O*1),Z;F	24(Z),Z;A	Z,Z;A(I)(Z*1),Z;V	O,P;K	Z,G;T	ab;Y	aa;ad:R	G,G;Y	a6;ae:B	H,D
A	l0+8(FP),J
A	60a,P;Y	aa

TEXT ·Fn4762(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;B	·_consts+272(SB),H;A(H)(G*1),H;M	H,H;d	a0;A$27819700,D;Y	a3;a0:A$9844351,D;a1:
A D,r0+16(FP)
X
a2:V$4,D;a3:A	H,I;A(G)(I*1),I;K	I,J;d	a4;A	D,H;A(G)(H*1),H;M	H,H;T	a2;A$9844351,D;Y	a1;a4:V$4,H;A(H)(G*1),D;Y	a1

TEXT ·Fn4829(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a3;F	16(J),I;A(I)(H*1),I;V$-16,I;A	I,I;A(H)(I*1),I;M	I,I;d	a2;F	540(I),D;A(D)(H*1),D;M	D,D;T	a0;R	D,D;Y	a1;a0:V$20,D;A(D)(H*1),D;a1:F	8(G),J;A$4,(H)(J*1);A	G,G;A	D,D;B	D,(H)(G*1)
X
a2:R	J,J;A$9058008,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a4
X
a3:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a5;a4:
X
a5:
X

TEXT ·Fn4830(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a3;F	16(J),I;A(I)(H*1),I;V$-16,I;A	I,I;A(H)(I*1),I;M	I,I;d	a2;F	540(I),D;A(D)(H*1),D;M	D,D;T	a0;R	D,D;Y	a1;a0:V$24,D;A(D)(H*1),D;a1:F	8(G),J;A$4,(H)(J*1);A	G,G;C	D,D;B	D,(H)(G*1)
X
a2:R	J,J;A$9058008,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a4
X
a3:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a5;a4:
X
a5:
X

TEXT ·Fn4843(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F-16(J),H;A	H,H;A(H)(G*1),I;M	I,I;d	a1;F	104(I),N;A(N)(G*1),N;A	N,O;U(O)(G*1),c;M	c,c;T	a1
A	J,l0+8(FP)
B	H,48a;A	N,36a;B	O,40a;A	I,J;B D,(f);A J,8a;L ·gcasmFwdFn36509(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;B	40a,H;U(H)(G*1),G;K	G,$1;T	a0;A	36a,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	48a,H
A	l0+8(FP),J
Y	a1;a0:A	36a,J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;B	48a,H
A	l0+8(FP),J
a1:A$0,(G)(H*1);B D,(f);A J,8a;L ·gcasmFwdFn13600(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn4848(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;M	I,I;T	a1;F	16(J),I;A(H)(I*1),I;F-16(I),O;A	O,O;A(H)(O*1),O;M	O,O;T	a0;R	J,J;A$9058008,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
X
a0:F-8(I),D;A	D,D;g	H,D;C(D),D;F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1)
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn4947(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(H)(O*1),J;F-12(N),O;F-8(N),c;A	c,(H)(O*1);A	I,O;F-4(N),c;A	c,(H)(O*1);A$8635180,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;K	D,$-1;d	a0;B	32(H),D
A	l1+12(FP),G
V$8,G;A$3,(D)(G*1);a0:A	60a,D;A	D,80(H)
X
a1:
X

TEXT ·Fn5057(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
n	AL,(D);B D,(f);L ·gcasmFwdFn11438(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;d	a0;R	D,D
A D,r0+24(FP)
X
a0:B	32(G),G;F	16(D),H;A$13,(G)(H*1);F	8(D),H;B$0,(G)(H*1);A	D,H;B$94489280513,J;B	J,(G)(H*1);F	33(D),H;u$0,(G)(H*1)
A	l1+12(FP),H
F	8(H),J;A$262,(G)(J*1);A	H,H;A	D,(G)(H*1);B	·_consts+280(SB),H;B(H)(G*1),H;F	20(D),J;B	H,(G)(J*1);B	·_consts+288(SB),H;B(H)(G*1),H;F	25(D),J;B	H,(G)(J*1);R	D,D
A D,r0+24(FP)
X

TEXT ·Fn5077(SB),$56-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	J,I;A(I)(H*1),I;M	I,I;d	a0;F	8(I),O;A(O)(H*1),O;K	O,$1;AG	a0;A	I,J;A(J)(H*1),J;V$28,J;A(J)(H*1),J;F	8(G),I;A$4,(H)(I*1);A	G,G;M	J,J;Aa	BL;U	BL,J;B	J,(H)(G*1);R	D,D;Y	a1;a0:M	N,N;d	a2;A$-1,D;a1:
A D,r0+24(FP)
X
a2:
B	D,m+0(FP)
R	J,J;A$8505515,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;R	D,D
A D,r0+24(FP)
X
a3:A$-1,D
A D,r0+24(FP)
X

TEXT ·Fn5087(SB),$56-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	J,I;A(H)(I*1),I;M	I,I;d	a0;F	8(I),O;A(H)(O*1),O;K	O,$1;AG	a0;A	I,J;A(H)(J*1),J;A(H)(J*1),J;A(J)(H*1),J;V$8,J;B(H)(J*1),J;F	8(G),I;A$4,(H)(I*1);A	G,G;B	J,(H)(G*1);R	D,D;Y	a1;a0:M	N,N;d	a2;A$-1,D;a1:
A D,r0+24(FP)
X
a2:
B	D,m+0(FP)
R	J,J;A$8505515,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;R	D,D
A D,r0+24(FP)
X
a3:A$-1,D
A D,r0+24(FP)
X

TEXT ·Fn5090(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;F-16(I),H;B	32(D),O;A	H,80(D);AQ$4,G;AN	a0;A$8428794,G;Y	a1;a0:AQ$5,G;AN	a2;A$8428666,G;a1:
B	D,m+0(FP)
A	I,52a;F-12(I),c;A	J,(O)(c*1);A	H,c;A	G,(O)(c*1);A$9432357,J;R	G,G;A$8611427,N;A	H,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn5024(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	H,D;A	52a,I;a2:A	I,80(D)
X
a3:
X

TEXT ·Fn5124(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	48(J),G;B$0,(D)(G*1);F	40(J),G;B$-1,(D)(G*1);F	32(J),G;B$0,(D)(G*1);F	56(J),G;B$0,(D)(G*1);F	64(J),G;B$-1,(D)(G*1);F	4(J),G;B$0,(D)(G*1);F	12(J),G;B$0,(D)(G*1);F	80(J),G;B$3,(D)(G*1);F	88(J),G;u$0,(D)(G*1);F	20(J),G;A$0,(D)(G*1);A	J,G;A$65536,(D)(G*1)
X

TEXT ·Fn5218(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;F-16(N),I;A	I,80(D);B	·_consts+296(SB),O;U(O)(H*1),O;A	J,c;ROLQ$61,c;AQ$2,O;AT	a0;B	·_consts+304(SB),O;A(H)(O*1),O;B	·_consts+312(SB),P;A(P)(H*1),P;AO	c,P;F(O)(P*4),P;A	P,P;A(P)(H*1),P;K	P,$-1;T	a8;R	O,O;Y	a7;a0:B	·_consts+320(SB),O;A(H)(O*1),O;k	O,c;AG	a1;B	·_consts+304(SB),O;B	c,P;AI$4,c;V(H)(O*1),c;F	8(c),O;U(O)(H*1),O;M	O,O;d	a2;A	c,O;B	P,c;Y	a7;a1:B	c,P;a2:R	O,O;a3:M	O,O;d	a4;R	G,G;Y	a5;a4:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,76a;F-8(N),O;A$13,(H)(O*1);A	I,O;A	J,(H)(O*1);A$27990280,J;B	P,G;A	I,N;B D,(f);A J,8a;B G,16a;A N,24a;L ·gcasmFwdFn13300(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a6
A	l1+12(FP),G
V$7,G;q$-8,G;B	H,D;A	76a,N;a5:A	N,80(D);A	G,D
A D,r0+16(FP)
X
a6:R	D,D
A D,r0+16(FP)
X
a7:B	c,P;Y	a3;a8:F(P)(O*1),Z;F	16(Z),Z;A	Z,Z;B(H)(Z*1),Z;F(P)(O*1),Q;k	Z,c;T	a9;F(P)(O*1),Z;F	24(Z),Z;A	Z,Z;A(H)(Z*1),Z;M	Z,Z;d	aa;a9:F(P)(O*1),P;F	12(P),P;A	P,P;A(P)(H*1),P;K	P,$-1;T	a8;R	O,O;Y	a7;aa:B	c,P;A	Q,O;Y	a3

TEXT ·Fn5313(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;B	H,72a;A	80(D),J;A	J,56a;F-272(J),I;A	I,60a;A	I,80(D);F-136(J),I;A	G,(H)(I*1);V$-132,J;R	G,G;A$128,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);A	56a,G;F-4(G),H;V$-136,G;A	60a,N;A	N,I;B	I,64a
A	l2+16(FP),I
M	I,I;A$134217732,I;A$402653188,O;r	O,I;B	72a,O;A	I,(O)(H*1)
B	m+0(FP),D
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn14121(SB);C 24a,D;B	64a,H
B	m+0(FP),I
g	32(I),H;A(H),D;A	56a,H;A	H,80(I)
A D,r0+24(FP)
X

TEXT ·Fn5368(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	J,H;g	32(D),H;A(H),H;A	H,60a;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13579(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a3;B	32(H),I;A	60a,J;V$-8,J;A	J,N;A(N)(I*1),O;V$52,O;A(O)(I*1),I;M	I,I;T	a1;B	N,64a;B	H,D;R	G,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn5364(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a0;R	D,D;Y	a3;a0:B	32(H),I;B	64a,N;A(N)(I*1),N;V$52,N;A(N)(I*1),I;M	I,I;T	a1;R	D,D;Y	a3;a1:B	H,D;A	I,J
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13252(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+24(FP)
X
a3:
A D,r0+24(FP)
X

TEXT ·Fn5410(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	16(G),I;A(H)(I*1),I;K	I,$11;T	a0;F	20(G),I;F	23(G),O;A	O,O;B$8247308598697620849,c;BD(H)(I*1),c;B$7453010373643565426,I;BD(H)(O*1),I;BE	I,c;w	c,c;d	a1;a0:B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13569(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
X
a1:R	J,J;A$8408560,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn5520(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;V$-32,G;A	G,36a;A	G,80(D);B D,(f);L ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,G;F-12(G),I;A$9066992,(H)(I*1);F-16(G),I;A$8432689,(H)(I*1);V$-16,G;A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,I;V$-28,I;A$24559936,(H)(I*1);A	36a,G;A	G,I;A$8405158,(H)(I*1);A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B D,(f);L ·gcasmFwdFn9008(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:A	32a,D;A	D,80(G)
X

TEXT ·Fn5686(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn36676(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a1;B	H,D
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn36648(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;M	D,D;d	a0;R	H,H;Y	a4;a0:R	D,D;Y	a3;a1:B	H,D;R	J,J;A$8,G;A$8971395,N;A	J,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;A$-1,D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X
a3:A	D,48a;B	G,D
A	l0+8(FP),J
R	G,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn36676(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;A	48a,D
A D,r0+16(FP)
X
a4:A	H,52a;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn36628(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
B D,(f);A J,8a;L ·gcasmFwdFn36648(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;A	52a,H;AH	H;M	D,D;T	a4;A	H,D;Y	a3

TEXT ·Fn5771(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),O;A(H)(O*1),O;M	O,O;T	a1;F	16(J),O;A(O)(H*1),O;F	20(O),c;A(H)(c*1),c;A(c)(H*1),c;s	c,O;A	O,O;A(O)(H*1),O;M	O,O;T	a0;B	·_consts+328(SB),O;A(O)(H*1),J;R	G,G;A$8520894,N;R	I,I;B D,(f);A J,8a;B G,16a;A N,24a;A I,28a;L ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a2
X
a0:F	268(O),D;AJ(H)(D*1),D;V$8,G;M$16,D;A$2,D;A$3,J;r	J,D;A	D,(H)(G*1)
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn5777(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),O;A(H)(O*1),O;M	O,O;T	a1;F	16(J),O;A(O)(H*1),O;F	20(O),c;A(H)(c*1),c;A(c)(H*1),c;s	c,O;A	O,O;A(O)(H*1),O;M	O,O;T	a0;B	·_consts+328(SB),O;A(O)(H*1),J;R	G,G;A$8520894,N;R	I,I;B D,(f);A J,8a;B G,16a;A N,24a;A I,28a;L ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a2
X
a0:F	268(O),D;AJ(H)(D*1),D;V$8,G;M$2,D;A$2,D;A$3,J;r	J,D;A	D,(H)(G*1)
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn5781(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,J;A(H)(J*1),J;F	122(J),I;U(I)(H*1),I;AQ$2,I;AN	a0;R	D,D;Y	a4;a0:B	·_consts+336(SB),I;U(I)(H*1),I;M	I,I;T	a1;F	17(J),I;U(H)(I*1),I;AQ$5,I;AT	a3;a1:B	·_consts+344(SB),I;U(I)(H*1),I;M	I,I;d	a2;R	D,D;Y	a4;a2:V$17,J;U(H)(J*1),J;AQ$4,J;AT	a3;R	D,D;Y	a4;a3:A	G,G;A$0,(H)(G*1);A$2,D;a4:
A D,r0+16(FP)
X

TEXT ·Fn5782(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;A(I)(H*1),J;F	122(J),I;AJ(H)(I*1),I;AQ$2,I;AN	a0;R	G,G;Y	a4;a0:AQ$3,I;AN	a1;R	G,G;Y	a4;a1:F	16(J),I;A(I)(H*1),I;q$61440,I;M	I,I;T	a2;R	G,G;Y	a4;a2:A	G,O;A(H)(O*1),H;K	H,I;T	a3;R	G,G;Y	a4;a3:
B	D,m+0(FP)
V$4,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn5897(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a5;K	D,$-1;A$0,G;A$2,H;Am	H,G;a4:A	G,D
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn5783(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,J;A(J)(H*1),J;F	122(J),I;AJ(H)(I*1),N;AQ$2,N;AT	a0;A	G,G;A(G)(H*1),G;F	16(J),O;A(O)(H*1),c;A	c,P;q$61440,c;K	G,c;d	a0;V$20,J;A	P,(H)(J*1);AO$2,N;Aj	N,(H)(I*1);q$-61441,P;AO	G,P;A	P,(H)(O*1);a0:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn5805(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),O;A(H)(O*1),O;M	O,O;T	a1;F	16(J),O;A(O)(H*1),O;F	20(O),c;A(H)(c*1),c;A(c)(H*1),c;s	c,O;A	O,O;A(H)(O*1),O;M	O,O;T	a0;B	·_consts+328(SB),O;A(O)(H*1),J;R	G,G;A$8521345,N;R	I,I;B D,(f);A J,8a;B G,16a;A N,24a;A I,28a;L ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a2
X
a0:F	8(O),D;A(H)(D*1),D;F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1)
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn5808(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),O;A(H)(O*1),O;M	O,O;T	a1;F	16(J),O;A(O)(H*1),O;F	20(O),c;A(H)(c*1),c;A(c)(H*1),c;s	c,O;A	O,O;A(O)(H*1),O;M	O,O;T	a0;B	·_consts+328(SB),O;A(O)(H*1),J;R	G,G;A$8521345,N;R	I,I;B D,(f);A J,8a;B G,16a;A N,24a;A I,28a;L ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;T	a2
X
a0:F	122(O),D;AJ(H)(D*1),D;V$8,G;M$1,D;A$2,D;A$3,J;r	J,D;A	D,(H)(G*1)
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn5848(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	G,N;A$47,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37982(SB);C 24a,D;M	D,D;d	a0;R	H,H;Y	a5;a0:
B	m+0(FP),D
A	l0+8(FP),J
A$92,G
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37982(SB);C 24a,D;M	D,D;d	a1;R	H,H;Y	a5;a1:
B	m+0(FP),D
A	l0+8(FP),J
A$58,G
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37982(SB);C 24a,D;M	D,D;d	a2;R	H,H;Y	a5;a2:
B	m+0(FP),D
A	l0+8(FP),J
A$59,G
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37982(SB);C 24a,D;M	D,D;d	a3;R	H,H;Y	a5;a3:
B	m+0(FP),D
A	l0+8(FP),J
A$10,G
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37982(SB);C 24a,D;M	D,D;d	a4;R	H,H;Y	a5;a4:
B	m+0(FP),D
A	l0+8(FP),J
A$13,G
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn37982(SB);C 24a,D;M	D,D;Af	DL;U	DL,H;a5:A	H,D
A D,r0+16(FP)
X

TEXT ·Fn5884(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
F	108(J),G;g	32(D),G;K(G),$0;d	a0
B	D,m+0(FP)
A	J,G;Y	a2;a0:A	J,D
A D,r0+16(FP)
X
a1:A	H,J;A	D,G
B	m+0(FP),D
a2:A	G,40a;B D,(f);A J,8a;L ·gcasmFwdFn5885(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a6;M	D,D;d	a5;B	32(G),H;F	108(D),I;A(I)(H*1),H;M	H,H;d	a4;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn5885(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a6;M	D,D;d	a5;B	32(G),H;F	108(D),I;A(I)(H*1),H;M	H,H;d	a3;A	D,44a;B	G,D;A	40a,J;B D,(f);A J,8a;L ·gcasmFwdFn5885(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a6;A	44a,H;K	D,H;T	a1;Y	a5;a3:
A D,r0+16(FP)
X
a4:
A D,r0+16(FP)
X
a5:R	D,D
A D,r0+16(FP)
X
a6:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn591(SB),$72-20
E
B m+0(FP),D
B l0+8(FP),J
n	AL,(D);k	J,$10;AG	a0;R	D,D;Y	a3;a0:C	J,G;A$1,H;AI	G,H;M$49,H;d	a1;R	D,D;Y	a3;a1:
B	D,m+0(FP)
B	32(D),H;B	·_consts+112(SB),I;F(I)(J*4),I;A	I,I;A(I)(H*1),J;A	J,60a;A$1,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn19043(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;M	D,D;T	a3;B	32(H),I;B	·_consts+120(SB),O;A(O)(I*1),J;B	·_consts+128(SB),O;A(O)(I*1),N;B	H,D;A	60a,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn18003(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:
A D,r0+16(FP)
X

TEXT ·Fn6023(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;A	96(D),I;A	H,N;s	I,H;K	H,$65536;AA	a0;L Hp12(SB);Y	a9;a0:
B	D,m+0(FP)
F-32(N),H;A	H,80(D);A	J,H;A	G,J;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13408(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$8573104,J;A	J,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn37990(SB);C 16a,D;M	D,D;d	a1;R	D,D;Y	a2;a1:A$10087,D;a2:M	D,D;T	a3
B	m+0(FP),G
Y	a6;a3:
B	m+0(FP),I
B	64(I),N;C	D,O;k	N,O;AG	a8;B	56(I),N;v$4,O;B(N)(O*1),D;B	8(N)(O*1),H;B	Ty21(SB),J;k	D,J;T	a7;B(H),G;B	I,D;y$-24;L	G;y$24
B	m+0(FP),G
K	40(G),$0;d	a5;a4:R	D,D
A D,r0+16(FP)
X
a5:M	D,D;d	a6;B	32(G),H;F	8(D),J;A$0,(H)(J*1);A	D,J;B$0,(H)(J*1);a6:V$32,80(G);R	D,D
A D,r0+16(FP)
X
a7:B	Ty1(SB),G;L	Tsig(SB);a8:L	Tbnd(SB);a9:Y	a9

TEXT ·Fn6028(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;F-12(N),O;F-8(N),c;A	c,(H)(O*1);A	I,O;F-4(N),c;A	c,(H)(O*1);A$8635180,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;K	D,$-1;d	a2;B	32(H),G;A	60a,I;V$-4,I;A(I)(G*1),J;B	H,D;B D,(f);A J,8a;L ·gcasmFwdFn14232(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:B	32(G),D
A	l1+12(FP),H
V$8,H;A$3,(D)(H*1);B	G,H;a2:A	60a,D;A	D,80(H)
X

TEXT ·Fn6278(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	24(J),O;U(H)(O*1),O;K	O,$8;T	a0;F	16(J),O;A(O)(H*1),O;V$-8,O;A	O,O;A(O)(H*1),N;M	N,N;d	a0;B	·_consts+352(SB),O;A(H)(O*1),I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn6474(SB)
B	m+0(FP),H
K	40(H),$0;T	a1
X
a0:B	·_consts+352(SB),I;A(H)(I*1),J;A$8421528,G;R	N,N;B D,(f);A J,8a;A G,12a;B N,16a;L ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:B	32(H),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1)
X

TEXT ·Fn6280(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	24(J),O;U(H)(O*1),O;K	O,$8;T	a0;F	16(J),O;A(O)(H*1),O;V$-8,O;A	O,O;A(O)(H*1),N;M	N,N;d	a0;B	·_consts+352(SB),O;A(H)(O*1),I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn6476(SB)
B	m+0(FP),H
K	40(H),$0;T	a1
X
a0:B	·_consts+352(SB),I;A(H)(I*1),J;A$8421528,G;R	N,N;B D,(f);A J,8a;A G,12a;B N,16a;L ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:B	32(H),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1)
X

TEXT ·Fn7085(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a1;F	16(J),I;A(I)(H*1),I;V$-32,I;A	I,I;A(I)(H*1),I;V$48,I;A(I)(H*1),I;M	I,I;T	a0;B	·_consts+360(SB),I;A(I)(H*1),J;A$8643020,G;R	N,N;B D,(f);A J,8a;A G,12a;B N,16a;L ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
X
a0:A	I,D;A(D)(H*1),D;V$20,D;A(H)(D*1),D;F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1)
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn7287(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;M	I,I;T	a3;F	16(J),I;A(I)(H*1),I;V$-16,I;A	I,I;A(I)(H*1),J;M	J,J;T	a1;B	·_consts+368(SB),I;A(I)(H*1),I;M	I,I;d	a0;V$16,I;A(I)(H*1),I;B	·_consts+360(SB),O;A(O)(H*1),H;K	H,I;d	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a4
X
a1:B D,(f);A J,8a;L ·gcasmFwdFn9003(SB)
B	m+0(FP),G
K	40(G),$0;T	a4;a2:
X
a3:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a5;a4:
X
a5:
X

TEXT ·Fn7407(SB),$72-8
E
B m+0(FP),D
B	32(D),H;A	80(D),I;A	I,56a;F-544(I),O;A	O,80(D);B	·_consts+376(SB),c;B(H)(c*1),c;A	O,P;Az$60,c,c;B	c,(H)(P*1);F-528(I),J;A	J,60a;A$513,G;A$9010685,N;A	O,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn11088(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a0;A	60a,J;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D;A	60a,J;A	D,G;A$1,N;A	N,I
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn11072(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a0;B D,(f);L ·gcasmFwdFn7405(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:A	56a,D;A	D,80(G)
X

TEXT ·Fn7463(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,I;A(I)(H*1),I;M	I,I;d	a1;A	I,I;A(I)(H*1),I;M	I,I;d	a1;F	28(J),O;A(O)(H*1),O;K	O,$3;AU	a0;B	·_consts+384(SB),c;V	c,O;U(H)(O*1),O;V	I,O;A	O,O;A(O)(H*1),I;a0:A	I,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn7461(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
A D,r0+16(FP)
X
a1:R	J,J;A$9022258,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+16(FP)
X
a3:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn7514(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;V$-32,G;A	G,36a;A	G,80(D);B D,(f);L ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,G;F-12(G),I;A$9066992,(H)(I*1);F-16(G),I;A$8467021,(H)(I*1);V$-16,G;A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,I;V$-28,I;A$9066992,(H)(I*1);A	36a,G;A	G,I;A$8466839,(H)(I*1);A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B D,(f);L ·gcasmFwdFn9008(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:A	32a,D;A	D,80(G)
X

TEXT ·Fn7700(SB),$56-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),c;A	O,P;s	c,O;K	O,$65536;AA	a0;L Hp12(SB);Y	a7;a0:
B	D,m+0(FP)
B	32(D),O;F-32(P),c;A	c,80(D);B	·_consts+392(SB),c;U(O)(c*1),c;M	c,c;T	a1;B	·_consts+400(SB),c;g	c,O;C(O),O;B	64(D),c;k	c,O;AG	a6;B	56(D),c;v$4,O;B(c)(O*1),P;B	8(c)(O*1),H;B	Ty8(SB),O;k	P,O;T	a5;B(H),O;y$-24;L	O;y$24
B	m+0(FP),O
K	40(O),$0;d	a4;Y	a2;a1:B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn7706(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
X
a3:B	H,O;a4:V$32,80(O)
X
a5:B	P,D;B	O,J;B	Ty1(SB),G;L	Tsig(SB);a6:L	Tbnd(SB);a7:Y	a7

TEXT ·Fn772(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a1;F	16(J),I;A(I)(H*1),I;F-12(I),O;A	O,O;A(O)(H*1),J;M	J,J;d	a0;F-8(I),O;A	O,O;U(H)(O*1),H;M	H,H;d	a0
A	G,l1+12(FP)
V$40,J;F-16(I),G;A$368,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13517(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),D
A	l1+12(FP),G
V$8,G;A$3,(D)(G*1)
X
a0:R	J,J;A$9048417,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn7808(SB),$96-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),J;A	J,72a;V$-144,J;A	J,76a;B	32(D),H;B	H,80a;A	J,80(D);R	G,G;A$144,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l3+20(FP),N
M	N,N;d	a0;A	72a,J;V$-128,J
B	m+0(FP),D
A	l2+16(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);a0:A	76a,I;A	I,H
A	l4+24(FP),c
B	80a,P;A	c,(P)(H*1)
A	l0+8(FP),H
A	H,H;A(P)(H*1),J
B	m+0(FP),D
A	l1+12(FP),G
A$42,N;A$144,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn14030(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a1;R	D,D
A D,r0+32(FP)
X
a1:A	72a,G;A	G,80(H)
A D,r0+32(FP)
X

TEXT ·Fn7809(SB),$96-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),J;A	J,72a;V$-144,J;A	J,76a;B	32(D),H;B	H,80a;A	J,80(D);R	G,G;A$144,N;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB)
A	l3+20(FP),N
M	N,N;d	a0;A	72a,J;V$-128,J
B	m+0(FP),D
A	l2+16(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);a0:A	76a,I;A	I,H
A	l4+24(FP),c
B	80a,P;A	c,(P)(H*1)
A	l0+8(FP),H
A	H,H;A(P)(H*1),J
B	m+0(FP),D
A	l1+12(FP),G
A$45,N;A$144,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn14030(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a1;R	D,D
A D,r0+32(FP)
X
a1:A	72a,G;A	G,80(H)
A D,r0+32(FP)
X

TEXT ·Fn7814(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),I;F-16(I),O;A	O,80(D);F	4(J),c;A(c)(H*1),P;M	P,P;d	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,48a;A	c,52a;F	8(J),c;A(c)(H*1),G;A	O,c;A	P,(H)(c*1);R	J,J;A$8635152,N;A	O,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G
A	l0+8(FP),H
V$12,H;A(G)(H*1),H;M	H,H;T	a0;A	48a,I;Y	a3;a0:A	52a,H;A(H)(G*1),J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:B	G,D;A	48a,I;a3:A	I,80(D)
X

TEXT ·Fn7842(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),O;A	O,52a;F-16(O),c;A	c,80(D);F-4(O),P;A	G,(H)(P*1);F	8(J),P;U(H)(P*1),P;K	P,$7;d	a0;A	c,I;A$8913584,(H)(I*1);A	N,J;A$8635152,G;A	c,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn7818(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;Y	a1;a0:F-4(O),H;A$5912,G;A	N,I;A	H,N;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn7826(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:A	52a,D;A	D,80(H)
X

TEXT ·Fn7847(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,48a;V$-16,H;A	H,52a;A	H,80(D);A	N,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn7817(SB);B 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),I
A	l2+16(FP),J
F	56(J),O;A(I)(O*1),O;M	O,O;T	a2;k	D,$65536;AN	a0
A	l1+12(FP),G
A	G,G;Aj	D,(I)(G*1);Y	a2;a0:A	52a,N;A	N,O;A$8881618,(I)(O*1);B	H,D;A$8635152,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn7818(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:A	48a,D;A	D,80(H)
X

TEXT ·Fn7855(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,48a;V$-16,H;A	H,52a;A	H,80(D);A	N,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn7817(SB);B 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),I
A	l2+16(FP),J
F	56(J),O;A(I)(O*1),O;M	O,O;T	a2;B$4294967296,O;k	D,O;AN	a0
A	l1+12(FP),G
A	G,G;A	D,(I)(G*1);Y	a2;a0:A	52a,N;A	N,O;A$8668155,(I)(O*1);B	H,D;A$8635152,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn7818(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:A	48a,D;A	D,80(H)
X

TEXT ·Fn7861(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,48a;V$-16,H;A	H,52a;A	H,80(D);A	N,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn7817(SB);B 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),I
A	l2+16(FP),J
F	56(J),O;A(I)(O*1),O;M	O,O;T	a2;A$2147483648,O;k	D,O;AN	a0
A	l1+12(FP),G
A	G,G;A	D,(I)(G*1);Y	a2;a0:A	52a,N;A	N,O;A$8881730,(I)(O*1);B	H,D;A$8635152,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn7818(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:A	48a,D;A	D,80(H)
X

TEXT ·Fn7862(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,48a;V$-16,H;A	H,52a;A	H,80(D);A	N,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn7817(SB);B 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),I
A	l2+16(FP),J
F	56(J),O;A(I)(O*1),O;M	O,O;T	a2;B$4294967296,O;k	D,O;AN	a0
A	l1+12(FP),G
A	G,G;A	D,(I)(G*1);Y	a2;a0:A	52a,N;A	N,O;A$8881677,(I)(O*1);B	H,D;A$8635152,G;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn7818(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
X
a2:A	48a,D;A	D,80(H)
X

TEXT ·Fn797(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,60a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	120(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,56a;B	32(G),H;B	H,64a;A	D,J;A$72,N;B	G,D;R	G,G;B D,(f);A J,8a;A G,12a;A N,16a;L Hp100(SB);A	56a,J;F	40(J),H;F	60(J),I;B	64a,O;u$0,(O)(I*1);F	56(J),I;A$377,(O)(I*1);F	52(J),I;A$4,(O)(I*1);F	48(J),I;A$0,(O)(I*1);A	H,H;B$0,(O)(H*1);V$72,J;A	J,52a
B	m+0(FP),D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	56a,H;F	96(H),J;A$0,(G)(J*1);A	60a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;V$104,H;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:A	52a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,H;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(H),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	H,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(H),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(H),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(H),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(H),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(H),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(H),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),c;B(c)(G*1),c;F	8(H),P;B	c,(G)(P*1);A	N,c;B(c)(G*1),c;A	H,P;B	c,(G)(P*1);V$16,H;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,H;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),c;A	c,c;A(c)(G*1),c;F	8(H),P;A	P,P;A	c,(G)(P*1);F	4(H),P;A	P,P;A	I,(G)(P*1);A	H,I;A	O,(G)(I*1);M$65280,c;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(H),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn8037(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;A	I,O;F-4(N),c;A	c,(H)(O*1);A$8391991,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a0;K	D,$-1;d	a2;B	32(H),O
A	l0+8(FP),c
V$16,c;A(c)(O*1),G;A	60a,c;V$-4,c;A(c)(O*1),N;B	H,D;R	J,J;A$2,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn8038(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
X
a1:B	32(H),G
A	l1+12(FP),J
V$8,J;M	D,D;A$2,D;A$3,I;r	I,D;A	D,(G)(J*1);a2:A	60a,D;A	D,80(H)
X

TEXT ·Fn8056(SB),$24-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a1;F	16(J),D;A(D)(H*1),D;V$-4,D;A	D,D;A(D)(H*1),D;V$4,D;A(H)(D*1),D;F	4(D),J;U(H)(J*1),I;AQ$6,I;AT	a0;A	D,I;AH(H)(I*1);a0:A	G,I;A	D,(H)(I*1);A(H)(J*1),D;V$8,G;M$64,D;A$262,D;A$6,J;r	J,D;A	D,(H)(G*1)
X
a1:
B	D,m+0(FP)
B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a2
X
a2:
X

TEXT ·Fn8058(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,64a;F-16(N),I;A	I,80(D);F	16(J),O;F-8(N),c;A	c,68a;F	28(J),P;A	I,Z;F-8(N),Q;A(O)(H*1),O;A	O,60a;B$0,(H)(c*1);A(P)(H*1),J;A	Q,(H)(Z*1);A$8805266,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;K	D,$-1;d	a0;B	32(H),D;A	68a,G;B(D)(G*1),G;A	60a,J;V$-32,J;A	J,J;Aj	G,(D)(J*1);a0:A	64a,D;A	D,80(H)
X
a1:
X

TEXT ·Fn8104(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	48(J),G;g	32(D),G;A(G),J;A	J,48a;V$-56,J;A	J,44a;B D,(f);A J,8a;L ·gcasmFwdFn8039(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),H;A	D,I;A	48a,N;V$-36,N;A	N,N;A(N)(H*1),O;A(I)(H*1),J;K	O,$-1;T	a0;A	J,52a;B	N,56a;B	G,D;A	44a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn8050(SB)
B	m+0(FP),H
K	40(H),$0;T	a4;B	32(H),H;B	56a,D;A(D)(H*1),O;A	52a,J;a0:B	·_consts+408(SB),D;F	20(J),G;F(O)(O*2),I;AI$2,I;V(H)(D*1),I;F	4(I),D;A	D,D;F	8(J),I;A(H)(I*1),I;A(G)(H*1),G;A(H)(D*1),D;AQ$2,I;AN	a2;K	D,G;AN	a1;F	16(J),N;A	D,O;AI$4,O;V(H)(N*1),O;F	8(O),N;Y	ag;a1:
A	l1+12(FP),D
V$8,D;A$1,(H)(D*1);Y	a5;a2:K	D,G;AN	a3;F	16(J),N;A	D,O;AI$5,O;V(H)(N*1),O;F	8(O),N;Y	a7;a3:
A	l1+12(FP),D
V$8,D;A$1,(H)(D*1);Y	a5;a4:
X
a5:
X
a6:V$32,N;a7:A	N,O;U(O)(H*1),O;M	O,O;T	a8;AH	D;K	G,D;T	a6
A	l1+12(FP),G
A$1,D;Y	ae;a8:K	D,G;AT	a9
A	l1+12(FP),D
V$8,D;A$1,(H)(D*1);Y	a5;a9:AQ$2,I;AN	aa
A	l1+12(FP),G
A	G,J;A	D,D;B	D,(H)(J*1);Y	ad;aa:F	16(J),G;AI$5,D;V(H)(G*1),D;F	24(D),G;A(G)(H*1),G;M	G,G;d	ac
A	l1+12(FP),D
A	D,J;A	G,(H)(J*1);F	4(G),J;U(J)(H*1),J;AQ$6,J;AT	ab;A	G,G;AH(H)(G*1);V$8,D;A$262,(H)(D*1);Y	a5;ab:V$8,D;A$6,(H)(D*1);Y	a5;ac:V$16,D;B(H)(D*1),D
A	l1+12(FP),G
A	G,J;B	D,(H)(J*1);ad:A$4,D;ae:V$8,G;A	D,(H)(G*1);Y	a5;af:V$16,N;ag:A	N,O;U(O)(H*1),O;M	O,O;T	a8;AH	D;K	G,D;T	af
A	l1+12(FP),G
A$1,D;Y	ae

TEXT ·Fn8106(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
F	48(J),G;g	32(D),G;A(G),J;A	J,40a;V$-56,J;A	J,44a;B D,(f);A J,8a;L ·gcasmFwdFn8039(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),H;A	D,I;A	40a,N;V$-36,N;A	N,N;A(N)(H*1),N;A(I)(H*1),J;K	N,$-1;d	a3;B	·_consts+408(SB),I;F(N)(N*2),N;AI$2,N;V(H)(I*1),N;F	20(J),I;F	8(J),O;U(O)(H*1),O;V$4,N;A(I)(H*1),I;AQ$2,O;AN	a1;M	I,I;d	a0;F	16(J),O;A(H)(O*1),O;V$8,O;R	D,D;Y	ab;a0:A	N,I;A$0,(H)(I*1);Y	a5;a1:M	I,I;d	a2;F	16(J),O;A(H)(O*1),O;V$8,O;R	D,D;Y	a7;a2:A	N,I;A$0,(H)(I*1);Y	a5;a3:B	G,D;A	44a,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn8050(SB)
B	m+0(FP),H
K	40(H),$0;T	a4
X
a4:
X
a5:B	G,D;A	J,G;A	44a,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn8051(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4
X
a6:V$32,O;A	c,D;a7:A	O,c;U(c)(H*1),c;M	c,c;T	a8;F	1(D),c;K	I,c;T	a6;Y	a9;a8:A	N,I;A	D,(H)(I*1);Y	a5;a9:A	I,D;Y	a8;aa:V$16,O;A	c,D;ab:A	O,c;U(c)(H*1),c;M	c,c;T	a8;F	1(D),c;K	I,c;T	aa;Y	a9

TEXT ·Fn8193(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a2;F	16(J),I;A(I)(H*1),I;V$-4128,I;A	I,I;A(H)(I*1),I;M	I,I;d	a1;F	120(I),D;B(H)(D*1),D;k	D,$-1;T	a0;F	8(G),D;A$2,(H)(D*1)
X
a0:F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1)
X
a1:R	J,J;A$9022530,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a3
X
a2:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a4;a3:
X
a4:
X

TEXT ·Fn8276(SB),$88-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	16(J),Q;A(Q)(H*1),N;B	·_consts+416(SB),Q;A(Q)(H*1),Q;K	Q,N;d	a0;F	288(N),S;A(S)(H*1),S;V$12,S;A(H)(S*1),S;F	12(S),W;A(H)(W*1),H;K	H,Q;T	a1;a0:V$-32,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn8273(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
X
a1:R	I,I;A$1,O;A	G,c;A	I,P;A	I,Z;A	J,G;A	S,J;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;L ·gcasmFwdFn12023(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn8287(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	80(J),I;B(H)(I*1),I;F	48(J),O;A(O)(H*1),O;F-32(O),c;A	c,c;B(H)(c*1),c;k	c,I;AG	a0;F-24(O),G;A	G,G;AI$4,I;V(H)(G*1),I;Y	a1;a0:
B	D,m+0(FP)
B	·_consts+424(SB),I;A(I)(H*1),J;A$8961318,G;R	N,N;B D,(f);A J,8a;A G,12a;B N,16a;L ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2;R	I,I;a1:M	I,I;A$28089048,D;r	I,D
A D,r0+16(FP)
X
a2:R	D,D
A D,r0+16(FP)
X

TEXT ·Fn8364(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;M	I,I;T	a1;F	16(J),I;A(I)(H*1),J;V$-88,J;A	J,I;A(I)(H*1),H;M	H,H;T	a0;R	J,J;A$9057933,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
X
a0:
A	G,l1+12(FP)
B D,(f);A J,8a;L ·gcasmFwdFn8365(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G
A	l1+12(FP),H
A	H,J;A	D,(G)(J*1);V$4,D;A(D)(G*1),D;V$8,H;M$64,D;A$262,D;A$6,J;r	J,D;A	D,(G)(H*1)
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn8386(SB),$112-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),Q;A(Q)(H*1),Q;M	Q,Q;T	a1;F	16(J),Q;A(Q)(H*1),Q;F-56(Q),S;A	S,S;A(H)(S*1),S;K	S,$-1;T	a0;R	J,J;A$9057933,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
X
a0:F-128(Q),S;A	S,S;A(S)(H*1),J;V$-112,Q;A	Q,Q;A(Q)(H*1),H;A$0,56a;R	N,N;A$8761134,I;A$11,O;A	G,c;A	N,P;A	N,Z;A	H,G;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;A Z,36a;A 56a,Q;A Q,40a;L ·gcasmFwdFn13433(SB);C 48a,D
B	m+0(FP),H
K	40(H),$0;T	a2
X
a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn8495(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,56a;F-16(N),I;A	I,80(D);F-8(N),O;A	O,60a;B$1,(H)(O*1);F	28(J),O;A(O)(H*1),J;A	I,O;F-8(N),c;A	c,(H)(O*1);A$8784403,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;K	D,$-1;d	a0;B	32(H),D
A	l0+8(FP),G
V$16,G;A(G)(D*1),G;A	60a,J;B(D)(J*1),J;V$-16,G;A	G,G;B	J,(D)(G*1);a0:A	56a,D;A	D,80(H)
X
a1:
X

TEXT ·Fn8512(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	·_consts+432(SB),I;A(H)(I*1),I;M	I,I;T	a1;F	8(G),I;U(I)(H*1),I;K	I,$8;T	a0;F-16(J),I;A	I,I;U(H)(I*1),I;AQ$2,I;AT	a0;A	G,I;A(H)(I*1),I;V$8,I;A(H)(I*1),G;V$-88,J;B D,(f);A J,8a;B G,16a;L ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a2
X
a0:B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13570(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
X
a1:R	J,J;A$9035678,G;A	J,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn8520(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A(H)(G*1),J;M	J,J;d	a3
B	D,m+0(FP)
A	J,36a;A	J,H;A(H)(G*1),H;A	H,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;d	a0;F	4(H),I;A(I)(G*1),G;M$-1008,G;T	a1;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn13207(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	36a,J;Y	a1;a0:A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn13596(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	36a,J;a1:V$8,J;B D,(f);A J,8a;L ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	36a,J;B D,(f);A J,8a;L ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
X
a3:
X

TEXT ·Fn8725(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;g	·_consts+440(SB),H;A(H),J;A$8489132,G;A$17,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a0;A	D,O;A(O)(I*1),O;V$20,O;A	O,O;A(O)(I*1),O;B	·_consts+448(SB),c;A(I)(c*1),c;M	O,O;r	O,c;Y	a1;a0:R	c,c;a1:F	20(c),O
A	l0+8(FP),P
V$4,P;M	c,c;A$0,c;r	O,c;A	c,(I)(P*1);B	·_consts+440(SB),O;A(I)(O*1),J;B	H,D;A$8497028,G;A$17,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a2;A	D,O;A(O)(I*1),O;V$20,O;A	O,O;A(O)(I*1),O;B	·_consts+448(SB),c;A(I)(c*1),c;M	O,O;r	O,c;Y	a3;a2:R	c,c;a3:F	20(c),O
A	l0+8(FP),P
V$8,P;M	c,c;A$0,c;r	O,c;A	c,(I)(P*1);B	·_consts+440(SB),O;A(I)(O*1),J;B	H,D;A$8792260,G;A$14,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a4;A	D,O;A(O)(I*1),O;V$20,O;A	O,O;A(I)(O*1),O;B	·_consts+448(SB),c;A(I)(c*1),c;M	O,O;r	O,c;Y	a5;a4:R	c,c;a5:F	20(c),O
A	l0+8(FP),P
A	P,P;M	c,c;A$0,c;r	O,c;A	c,(I)(P*1);B	·_consts+440(SB),O;A(I)(O*1),J;B	H,D;A$8997949,G;A$17,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;M	D,D;d	a6;A	D,O;A(O)(I*1),O;V$20,O;A	O,O;A(I)(O*1),O;B	·_consts+448(SB),c;A(I)(c*1),c;M	O,O;r	O,c;Y	a7;a6:R	c,c;a7:F	20(c),O
A	l0+8(FP),P
V$16,P;M	c,c;A$0,c;r	O,c;A	c,(I)(P*1);B	·_consts+440(SB),O;A(I)(O*1),J;B	H,D;A$8847650,G;A$16,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13251(SB);C 24a,D
B	m+0(FP),H
B	32(H),H;M	D,D;d	a8;A	D,D;A(D)(H*1),D;V$20,D;A	D,D;A(H)(D*1),D;B	·_consts+448(SB),G;A(H)(G*1),G;M	D,D;r	D,G;Y	a9;a8:R	G,G;a9:F	20(G),D
A	l0+8(FP),J
V$12,J;M	G,G;A$0,G;r	D,G;A	G,(H)(J*1)
X

TEXT ·Fn8813(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	28(J),H;g	32(D),H;K(H),$0;d	a0;B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
X
a0:
A	G,l1+12(FP)
B D,(f);L ·gcasmFwdFn11185(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;R	J,J;B D,(f);A J,8a;L ·gcasmFwdFn11160(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a1;A	D,44a;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn11188(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
X
a2:B	32(G),D;A	44a,G;M	G,G;d	a3;F	104(G),H;A(D)(H*1),H
A	l1+12(FP),J
F	8(J),I;A$265,(D)(I*1);A	J,J;A	H,(D)(J*1);V$80,G;AJ(D)(G*1),H;AO$16,H;Aj	H,(D)(G*1)
X
a3:
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1)
X

TEXT ·Fn8842(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);M	J,J;d	a2;B	32(D),H;F	16(J),I;A(H)(I*1),I;K	I,$2;AN	a1;M	I,I;T	a0;A$-1,D
A D,r0+16(FP)
X
a0:F	20(J),G;U(H)(G*1),D
A D,r0+16(FP)
X
a1:A	G,J;A$8660899,G;R	N,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·Fn11511(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;A$-500,D
A D,r0+16(FP)
X
a2:R	J,J;A$8192,G;A$8962842,N;A	J,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+16(FP)
X
a4:B	32(H),G;g	·_consts+368(SB),G;K(G),$0;A$92,D;A$-500,G;r	G,D
A D,r0+16(FP)
X

TEXT ·Fn8909(SB),$112-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	J,H;U(H)(G*1),H;M	H,H;d	a0;F	1(J),I;A$9057044,J;Y	a8;a0:R	G,G;A$9057044,H;a1:A	H,88a;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,76a;A	88a,G;A	G,G
B	m+0(FP),D
g	32(D),G;U(G),J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	76a,G;K	D,G;d	a2;R	D,D;Y	a6;a2:
A	l2+16(FP),H
M	H,H;d	a3
B	m+0(FP),D
A$1,J;A$24,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11492(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),c;Y	a4;a3:
B	m+0(FP),D
A$1,J;A$24,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),c;a4:F	8(D),P;B$-1,(c)(P*1);A	D,P;A$0,(c)(P*1);F	16(D),P
A	l2+16(FP),N
u	DIB,(c)(P*1);A$23453432,J;A	D,G;A$1,I;A$3,O;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn11127(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a6;a5:R	D,D
A D,r0+24(FP)
X
a6:
A D,r0+24(FP)
X
a7:AH	I;A	O,J;a8:A	J,O;U(G)(O*1),O;M	O,O;d	ab;K	H,O;d	a9;A	J,96a;A	O,100a;A	I,84a;A	H,92a;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,80a
B	m+0(FP),D
A	100a,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	80a,G;K	D,G;T	aa
B	m+0(FP),D
B	32(D),G;A	96a,J;A	84a,I
A	l2+16(FP),N
a9:A	I,H;U(G)(H*1),H;F	1(J),O;M	H,H;T	a7;R	G,G;A	O,H;Y	a1;aa:
B	m+0(FP),D
A	92a,G;A	96a,H;Y	a1;ab:A	H,G;A	J,H;Y	a1

TEXT ·Fn8913(SB),$112-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	J,H;U(H)(G*1),H;M	H,H;d	a0;F	1(J),I;A$8807162,J;Y	a8;a0:R	G,G;A$8807162,H;a1:A	H,88a;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,76a;A	88a,G;A	G,G
B	m+0(FP),D
g	32(D),G;U(G),J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	76a,G;K	D,G;d	a2;R	D,D;Y	a6;a2:
A	l2+16(FP),H
M	H,H;d	a3
B	m+0(FP),D
A$1,J;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11492(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),c;Y	a4;a3:
B	m+0(FP),D
A$1,J;A$12,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),c;a4:F	8(D),P
A	l2+16(FP),N
u	DIB,(c)(P*1);A	D,P;B$0,(c)(P*1);A$23453452,J;A	D,G;A$1,I;A$3,O;B	H,D;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn11127(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;d	a6;a5:R	D,D
A D,r0+24(FP)
X
a6:
A D,r0+24(FP)
X
a7:AH	I;A	O,J;a8:A	J,O;U(G)(O*1),O;M	O,O;d	ab;K	H,O;d	a9;A	J,96a;A	O,100a;A	I,84a;A	H,92a;A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,80a
B	m+0(FP),D
A	100a,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	80a,G;K	D,G;T	aa
B	m+0(FP),D
B	32(D),G;A	96a,J;A	84a,I
A	l2+16(FP),N
a9:A	I,H;U(G)(H*1),H;F	1(J),O;M	H,H;T	a7;R	G,G;A	O,H;Y	a1;aa:
B	m+0(FP),D
A	92a,G;A	96a,H;Y	a1;ab:A	H,G;A	J,H;Y	a1

TEXT ·Fn901(SB),$56-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),c
A	J,H;g	32(D),H;A(H),H;A	G,J;A	H,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13420(SB);B 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;w	D,D;Al	a1;Ah-1(D),O;w	O,D;d	a0;B	H,D;R	J,J;A$16,G;A$9412950,N;A	J,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;A$-1,D
A D,r0+32(FP)
X
a0:B	32(H),G;g	·_consts+136(SB),G;B	D,(G);R	D,D
A D,r0+32(FP)
X
a1:B	H,D;R	J,J;A$16,G;A$8668620,N;A	J,I;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;L ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:R	D,D
A D,r0+32(FP)
X
a3:A$-1,D
A D,r0+32(FP)
X

TEXT ·Fn9033(SB),$24-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;M	I,I;T	a1;F	16(J),D;A(D)(H*1),D;V$-4,D;A	D,D;A(D)(H*1),D;M	D,D;d	a0;A	D,D;A(H)(D*1),D;M	D,D;d	a0;A	D,J;AH(H)(J*1);F	8(G),J;A$265,(H)(J*1);A	G,G;A	D,(H)(G*1)
X
a0:F	8(G),D;A$1,(H)(D*1)
X
a1:
B	D,m+0(FP)
B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;T	a2
X
a2:
X

TEXT ·Fn9034(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	28(J),N;A(I)(N*1),N;M	N,N;T	a1;F	16(J),N;A(N)(I*1),J;V$-8,J;A	J,N;A(N)(I*1),N;V$4,N;g	N,I;C(I),I;B	64(D),N;k	N,I;AG	a5;B	56(D),N;v$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty5(SB),I;k	O,I;T	a4
A	G,l1+12(FP)
B(H),G;y$-8;L	G;y$8
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H
A	l1+12(FP),J
V$8,J;M	D,D;A$2,D;A$3,I;r	I,D;A	D,(H)(J*1);Y	a2;a1:B D,(f);L ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;a2:V$32,80(G)
X
a3:
X
a4:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn9053(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	56(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,48a;B	32(G),H;A	D,I;B	I,56a;B$0,(H)(I*1);F	8(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	32(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	40(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:V$4,H;A$0,(G)(H*1);B	56a,H;A$27826164,(G)(H*1);A	44a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn9057(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	64(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,44a;B	32(G),H;F	8(D),I;A	I,48a;B$0,(H)(I*1);A	D,I;B	I,56a;B$0,(H)(I*1);F	16(D),J;A	J,40a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	44a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;V$48,H;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:A	48a,H;u$0,(G)(H*1);B	56a,H;B$0,(G)(H*1);A	40a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,H;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(H),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	H,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(H),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(H),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(H),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(H),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(H),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(H),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),c;B(c)(G*1),c;F	8(H),P;B	c,(G)(P*1);A	N,c;B(c)(G*1),c;A	H,P;B	c,(G)(P*1);V$16,H;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,H;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),c;A	c,c;A(c)(G*1),c;F	8(H),P;A	P,P;A	c,(G)(P*1);F	4(H),P;A	P,P;A	I,(G)(P*1);A	H,I;A	O,(G)(I*1);M$65280,c;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(H),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn9155(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),G;A	G,56a;V$-16,G;A	G,60a;A	G,80(D);B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;g	·_consts+456(SB),H;C(H),H;B	64(G),I;k	I,H;AG	a3;B	56(G),I;v$4,H;B(I)(H*1),O;B	8(I)(H*1),H;B	Ty7(SB),J;k	O,J;T	a2;B(H),I
A	l0+8(FP),J
A$1,N;A	D,O;B	G,D;A	O,G;y$-32;L	I;y$32
B	m+0(FP),I
K	40(I),$0;T	a0;B	32(I),H;A	56a,O;V$-8,O;A$13,(H)(O*1);A	60a,N;A	N,O
A	l1+12(FP),c
A	c,(H)(O*1);A$28010648,J;A	D,G;B	I,D;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn13284(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;d	a1;a0:R	D,D
A D,r0+16(FP)
X
a1:A	56a,G;A	G,80(H);M	D,D;A$-1,D;A$0,G;r	G,D
A D,r0+16(FP)
X
a2:B	O,D;B	Ty1(SB),G;L	Tsig(SB);a3:L	Tbnd(SB);AF	D,D

TEXT ·Fn9372(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;K	I,$1;T	a4;F	56(J),I;U(H)(I*1),I;K	I,$9;T	a3
A	G,l1+12(FP)
F	48(J),I;A(I)(H*1),I;V$16,I;g	I,H;C(H),G;A$28094152,J;B D,(f);A J,8a;B G,16a;L ·gcasmFwdFn13327(SB);C 24a,D
B	m+0(FP),H
B	32(H),H;M	D,D;T	a0;R	D,D;Y	a1;a0:A	D,D;A(D)(H*1),D;V$8,D;A(D)(H*1),D;a1:M	D,D;T	a2
A	l1+12(FP),D
V$8,D;A$2,(H)(D*1)
X
a2:
A	l1+12(FP),D
V$8,D;A$3,(H)(D*1)
X
a3:F	8(G),D;A$2,(H)(D*1)
X
a4:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$1,J;R	G,G;A	G,N;A	G,I;A	G,O;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;L ·gcasmFwdFn11503(SB)
B	m+0(FP),H
K	40(H),$0;d	a6;a5:
X
a6:
X

TEXT ·Fn9381(SB),$96-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(G),Z;U(H)(Z*1),Z;F-4(Z),Q;K	Q,$1;AU	a0;A$3,D;Y	a4;a0:K	Z,$6;T	a3;A	G,Z;A(Z)(H*1),Z;F	20(Z),Q;g	H,Q;AK(Q),Q;K	Q,$57;AY	a3
B	D,m+0(FP)
A	J,l0+8(FP)
F	16(Z),Q;A(Q)(H*1),G;F	20(Z),J;R	N,N;A	N,I;A	I,O;A	I,c;A	I,P;B D,(f);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A c,28a;A P,32a;L ·gcasmFwdFn13637(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;M	D,D;d	a1
A	l0+8(FP),J
A$3,D;B	G,H;Y	a4;a1:
A	l0+8(FP),J
B	G,H;Y	a3;a2:
X
a3:A$2,D;a4:F	8(J),G;A	D,(H)(G*1)
X

TEXT ·Fn9416(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-48(N),I;A	I,80(D);F	28(J),O;A(H)(O*1),J;F-40(N),O;F-24(N),c;A	c,(H)(O*1);F-44(N),O;F-16(N),c;A	c,(H)(O*1);A	I,O;F-8(N),c;A	c,(H)(O*1);A$8794555,G;A	I,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a1;K	D,$-1;d	a0;B	32(H),D
A	l1+12(FP),G
V$8,G;A$3,(D)(G*1);a0:A	60a,D;A	D,80(H)
X
a1:
X

TEXT ·Fn9517(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	64(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,48a;B	32(G),H;F	8(D),I;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);F	16(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	48(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:V$36,H;A$28080976,(G)(H*1);A	44a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn9668(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	56(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,48a;B	32(G),H;A	D,I;B	I,56a;B$0,(H)(I*1);F	8(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	32(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	40(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:V$4,H;A$0,(G)(H*1);B	56a,H;A$23633200,(G)(H*1);A	44a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn9669(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	56(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,48a;B	32(G),H;A	D,I;B	I,56a;B$0,(H)(I*1);F	8(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	32(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	40(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:V$4,H;A$0,(G)(H*1);B	56a,H;A$23633284,(G)(H*1);A	44a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn9671(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;V$-32,G;A	G,36a;A	G,80(D);B D,(f);L ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,G;F-12(G),I;A$8876453,(H)(I*1);F-16(G),I;A$8467054,(H)(I*1);V$-16,G;A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;A	32a,I;V$-28,I;A$9402508,(H)(I*1);A	36a,G;A	G,I;A$8742104,(H)(I*1);A$2,J;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B D,(f);L ·gcasmFwdFn9008(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
X
a1:A	32a,D;A	D,80(G)
X

TEXT ·Fn9710(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(G),I;U(H)(I*1),I;K	I,$6;T	a0;A	G,G;A(G)(H*1),G;F	16(G),I;A(I)(H*1),H;V$20,G;M	H,H;A$9844351,I;r	G,I;Y	a1;a0:A$9844351,I;R	H,H;a1:
B	D,m+0(FP)
A	H,56a;A	I,60a;B D,(f);L ·gcasmFwdFn4352(SB)
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
A	60a,G;A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn4376(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a2;R	D,D;Y	a5;a2:B	H,D
A	l2+16(FP),J
A$8847860,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9705(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:A$-1,D;a5:
A D,r0+24(FP)
X

TEXT ·Fn9711(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(G),I;U(H)(I*1),I;K	I,$6;T	a0;A	G,G;A(G)(H*1),G;F	16(G),I;A(I)(H*1),H;V$20,G;M	H,H;A$9844351,I;r	G,I;Y	a1;a0:A$9844351,I;R	H,H;a1:
B	D,m+0(FP)
A	H,56a;A	I,60a;B D,(f);L ·gcasmFwdFn4352(SB)
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
A	60a,G;A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn4377(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a2;R	D,D;Y	a5;a2:B	H,D
A	l2+16(FP),J
A$8490075,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9705(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:A$-1,D;a5:
A D,r0+24(FP)
X

TEXT ·Fn9712(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(G),I;U(H)(I*1),I;K	I,$6;T	a0;A	G,G;A(G)(H*1),G;F	16(G),I;A(I)(H*1),H;V$20,G;M	H,H;A$9844351,I;r	G,I;Y	a1;a0:A$9844351,I;R	H,H;a1:
B	D,m+0(FP)
A	H,56a;A	I,60a;B D,(f);L ·gcasmFwdFn4352(SB)
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
A	60a,G;A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn4371(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a2;R	D,D;Y	a5;a2:B	H,D
A	l2+16(FP),J
A$8932470,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9705(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:A$-1,D;a5:
A D,r0+24(FP)
X

TEXT ·Fn9713(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(G),I;U(H)(I*1),I;K	I,$6;T	a0;A	G,G;A(G)(H*1),G;F	16(G),I;A(I)(H*1),H;V$20,G;M	H,H;A$9844351,I;r	G,I;Y	a1;a0:A$9844351,I;R	H,H;a1:
B	D,m+0(FP)
A	H,56a;A	I,60a;B D,(f);L ·gcasmFwdFn4352(SB)
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
A	60a,G;A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn4374(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a2;R	D,D;Y	a5;a2:B	H,D
A	l2+16(FP),J
A$8455570,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9705(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:A$-1,D;a5:
A D,r0+24(FP)
X

TEXT ·Fn9714(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(G),I;U(H)(I*1),I;K	I,$6;T	a0;A	G,G;A(G)(H*1),G;F	16(G),I;A(I)(H*1),H;V$20,G;M	H,H;A$9844351,I;r	G,I;Y	a1;a0:A$9844351,I;R	H,H;a1:
B	D,m+0(FP)
A	H,56a;A	I,60a;B D,(f);L ·gcasmFwdFn4352(SB)
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
A	60a,G;A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn4372(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a2;R	D,D;Y	a5;a2:B	H,D
A	l2+16(FP),J
A$8934007,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9705(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:A$-1,D;a5:
A D,r0+24(FP)
X

TEXT ·Fn9715(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(G),I;U(H)(I*1),I;K	I,$6;T	a0;A	G,G;A(G)(H*1),G;F	16(G),I;A(I)(H*1),H;V$20,G;M	H,H;A$9844351,I;r	G,I;Y	a1;a0:A$9844351,I;R	H,H;a1:
B	D,m+0(FP)
A	H,56a;A	I,60a;B D,(f);L ·gcasmFwdFn4352(SB)
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
A	60a,G;A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn4373(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a2;R	D,D;Y	a5;a2:B	H,D
A	l2+16(FP),J
A$8998892,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9705(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:A$-1,D;a5:
A D,r0+24(FP)
X

TEXT ·Fn9725(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(G),I;U(H)(I*1),I;K	I,$6;T	a0;A	G,G;A(G)(H*1),G;F	16(G),I;A(I)(H*1),H;V$20,G;M	H,H;A$9844351,I;r	G,I;Y	a1;a0:A$9844351,I;R	H,H;a1:
B	D,m+0(FP)
A	H,56a;A	I,60a;B D,(f);L ·gcasmFwdFn4352(SB)
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
A	60a,G;A	56a,N;B D,(f);A J,8a;A G,12a;A N,16a;L ·gcasmFwdFn4375(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;T	a3;M	D,D;T	a2;R	D,D;Y	a5;a2:B	H,D
A	l2+16(FP),J
A$8827907,G;B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn9705(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:R	D,D
A D,r0+24(FP)
X
a4:A$-1,D;a5:
A D,r0+24(FP)
X

TEXT ·Fn978(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;Au	G;AM$30,G;q$1,G;s	G,H;AI$4,H;F	64(H),J;B D,(f);A J,8a;L ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;T	a3;A	D,48a;B	32(G),H;F	8(D),I;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);F	16(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;L ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;M	J,J;d	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AQ$1,N;AN	a0;F	216(I),N;A(N)(G*1),N;M	N,N;T	a1;a0:F	32(I),N;Y	a2;a1:B	·_consts+16(SB),O;A(O)(G*1),O;V	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;AI$4,J;A	I,I;U(I)(G*1),I;F	48(H),c;V	N,J;K	I,$1;T	ab;A	O,I;q$3,O;M	O,O;T	a9;Y	a5;a3:R	D,D
A D,r0+16(FP)
X
a4:V$4,H;A$1,(G)(H*1);A	44a,D
A D,r0+16(FP)
X
a5:AP	I;q$268435455,I;K	I,$3;AN	a7;Y	a4;a6:V$64,c;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(c),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	c,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(c),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(c),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(c),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(c),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(c),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(c),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;T	a6;Y	a4;a8:AP	O;a9:F	8(N),P;B(P)(G*1),P;F	8(c),Z;B	P,(G)(Z*1);A	N,P;B(P)(G*1),P;A	c,Z;B	P,(G)(Z*1);V$16,c;V$16,N;K	O,$1;T	a8;Y	a5;aa:V$16,c;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),P;A	P,P;A(P)(G*1),P;F	8(c),Z;A	Z,Z;A	P,(G)(Z*1);F	4(c),Z;A	Z,Z;A	I,(G)(Z*1);A	c,I;A	O,(G)(I*1);M$65280,P;d	ac;A	O,I;AH(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(c),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;T	aa;Y	a4

TEXT ·Fn9789(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;U(I)(H*1),I;K	G,$1;d	a2;K	G,$2;T	a0;F(I)(I*1),G;F(G)(G*4),G;A$1,D;Y	a1;a0:F	1(J),N;U(N)(H*1),N;V	N,N;F(N)(N*4),N;Aw$100,I,I;F(I)(N*1),G;A$2,D;a1:V	D,J;A	J,J;U(J)(H*1),H;F(H)(G*1),I;a2:U	SIB,D
A D,r0+16(FP)
X

TEXT ·Fn9857(SB),$96-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A	J,O;A(H)(O*1),O;U(I)(H*1),c;M	O,O;T	a0;M	c,c;d	a5;R	D,D;Y	a6;a0:M	c,c;T	a1;R	D,D;Y	a6;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	I,80a;A	O,52a;A	N,J;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;M	D,D;d	a2;B	80a,I;U(I)(H*1),I;A	52a,N;V$20,N;M	I,I;d	a7
A	l2+16(FP),O
AH	O;F-1(D),c;Y	aa;a2:R	D,D;a3:M	D,D;d	a4;R	D,D;Y	a6;a4:
A	l1+12(FP),G
a5:A	G,G;u$0,(H)(G*1);A$1,D;a6:
A D,r0+24(FP)
X
a7:R	D,D;a8:A	N,64a;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,44a;A	64a,G;A	G,G
B	m+0(FP),D
g	32(D),G;U(G),J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	44a,G;s	D,G;A	G,D;Y	a3;a9:AH	O;AP	c;aa:A	N,P;U(H)(P*1),P;M	P,P;d	ae;M	c,c;d	ad;K	I,P;d	ab;A	N,72a;A	P,76a;A	O,60a;A	I,68a;A	c,56a;B	G,D;A	I,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,48a
B	m+0(FP),D
A	76a,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	48a,G;K	D,G;T	ac
B	m+0(FP),D
B	32(D),H;B	D,G;A	72a,N;A	60a,O;A	56a,c;ab:A	O,I;U(H)(I*1),I;AH	N;M	I,I;T	a9;Y	a7;ac:
B	m+0(FP),G
A	68a,D;A	72a,N;Y	a8;ad:A	I,D;Y	a8;ae:A	I,D;Y	a8

TEXT ·Fn9858(SB),$96-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A	J,O;A(H)(O*1),O;U(I)(H*1),c;M	O,O;T	a0;M	c,c;d	a5;R	D,D;Y	a6;a0:M	c,c;T	a1;R	D,D;Y	a6;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	I,80a;A	O,48a;A	N,J;B D,(f);A J,8a;L ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;M	D,D;d	a2;B	80a,I;U(I)(H*1),I;A	48a,N;V$20,N;M	I,I;d	a7
A	l2+16(FP),O
AH	O;F-1(D),c;Y	aa;a2:R	D,D;a3:M	D,D;d	a4;R	D,D;Y	a6;a4:
A	l1+12(FP),G
a5:A	G,G;u$1,(H)(G*1);A$1,D;a6:
A D,r0+24(FP)
X
a7:R	D,D;a8:A	N,60a;A	D,J;B	G,D;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,72a;A	60a,G;A	G,G
B	m+0(FP),D
g	32(D),G;U(G),J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	72a,G;s	D,G;A	G,D;Y	a3;a9:AH	O;AP	c;aa:A	N,P;U(H)(P*1),P;M	P,P;d	ae;M	c,c;d	ad;K	I,P;d	ab;A	N,68a;A	P,76a;A	O,56a;A	I,64a;A	c,52a;B	G,D;A	I,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	D,44a
B	m+0(FP),D
A	76a,J;B D,(f);A J,8a;L ·gcasmFwdFn37838(SB);C 16a,D;A	44a,G;K	D,G;T	ac
B	m+0(FP),D
B	32(D),H;B	D,G;A	68a,N;A	56a,O;A	52a,c;ab:A	O,I;U(H)(I*1),I;AH	N;M	I,I;T	a9;Y	a7;ac:
B	m+0(FP),G
A	64a,D;A	68a,N;Y	a8;ad:A	I,D;Y	a8;ae:A	I,D;Y	a8

TEXT ·Fn9868(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A(H)(G*1),I;M	I,I;Ag	a0;B	H,40a;R	I,I;R	N,N;Y	a3;a0:F	4(J),H;A(G)(H*1),G;M	G,G;d	a1;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),J
a1:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
X
a2:A	36a,O;V$4,O
A	l0+8(FP),J
A	O,I;A	H,N;a3:A	N,32a;A	I,36a;F	4(J),H;A(G)(H*1),H;V	I,H;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	32a,H;AH	H;B	40a,I;A(I)(G*1),N;K	N,H;AY	a2
A	l0+8(FP),J
Y	a0

TEXT ·Fn9885(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;s	N,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a6;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	12(G),N;A(I)(N*1),N;M	N,N;T	a1
A	J,l0+8(FP)
V$4,G;A(G)(I*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),I
A	l1+12(FP),G
A	l0+8(FP),J
a1:F	4(J),N;A(N)(I*1),N;M	N,N;d	a3;A	G,O;B	64(D),c;C	N,N;A(O)(I*1),J;k	c,N;AG	a5;B	56(D),I;v$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),I;k	O,I;T	a4;B(H),G;y$-16;L	G;y$16
B	m+0(FP),D
K	40(D),$0;T	a2
A	l1+12(FP),G
Y	a3;a2:
X
a3:A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),G
V$32,80(G)
X
a4:B	O,D;B	I,J;B	Ty1(SB),G;L	Tsig(SB);a5:L	Tbnd(SB);a6:Y	a6

TEXT ·Fn9952(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
n	AL,(D);A$20,J;B D,(f);A J,8a;L ·gcasmFwdFn38022(SB);C 16a,D;A	D,52a
B	m+0(FP),G
B	32(G),H;F	16(D),I;u$0,(H)(I*1);F	12(D),I;A$1,(H)(I*1)
A	l1+12(FP),J
F	1(J),I;F	4(D),N;A	I,(H)(N*1);A	D,N;A	J,(H)(N*1);B	G,D;A	I,J;B D,(f);A J,8a;L ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	52a,I;F	8(I),N;A	D,(H)(N*1)
A	l1+12(FP),N
M	N,N;d	a0;A	D,48a;B	H,56a;A	D,J;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A N,16a;L Hp2(SB);A	48a,D;B	56a,H;A	52a,I
A	l1+12(FP),N
a0:F(N)(D*1),G;A	G,G;u$0,(H)(G*1);A	I,D
A D,r0+16(FP)
X

TEXT ·Fn9998(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;s	H,G;K	G,$65536;Al	a7
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;F-32(I),H;A	H,80(D);F	12(J),H;A(H)(G*1),H;M	H,H;d	a3;A	96(D),N;A	I,O;s	N,I;V$-32,I;K	I,$65536;AA	a0;L Hp12(SB);Y	a9;a0:A	H,36a;F-64(O),I;A	I,80(D);F	12(H),I;A(I)(G*1),I;M	I,I;d	a1;A	I,J;B D,(f);A J,8a;L ·Fn9998(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H
A	l0+8(FP),J
a1:F	16(H),I;A(G)(I*1),I;M	I,I;d	a2;A	H,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H;a2:V$8,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn9957(SB)
B	m+0(FP),D
A	36a,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;V$32,80(D)
A	l0+8(FP),J
a3:F	16(J),H;A(G)(H*1),H;M	H,H;d	a4;A	J,H;A(G)(H*1),J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),J
a4:F	8(J),H;A(G)(H*1),H;F	12(H),I;A(G)(I*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;T	a6;F	8(H),I;A(G)(I*1),G;M	G,G;d	a5;A	H,32a;A	G,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	32a,H;a5:A	H,J;B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),J
a6:B D,(f);A J,8a;L ·gcasmFwdFn38023(SB)
B	m+0(FP),G
V$32,80(G)
X
a7:L Hp12(SB);a8:AF	D,D;Y	a8;a9:Y	a9

DATA ·gcf64_41cdcd6500000000+0(SB)/8,$0x41cdcd6500000000
GLOBL ·gcf64_41cdcd6500000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_430c6bf526340000+0(SB)/8,$0x430c6bf526340000
GLOBL ·gcf64_430c6bf526340000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41dfffffffc00000+0(SB)/8,$0x41dfffffffc00000
GLOBL ·gcf64_41dfffffffc00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c008000000000000+0(SB)/8,$0xc008000000000000
GLOBL ·gcf64_c008000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_401921fb54442d18+0(SB)/8,$0x401921fb54442d18
GLOBL ·gcf64_401921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb47ae140000000+0(SB)/8,$0x3fb47ae140000000
GLOBL ·gcf64_3fb47ae140000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fdae147a0000000+0(SB)/8,$0x3fdae147a0000000
GLOBL ·gcf64_3fdae147a0000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4066800000000000+0(SB)/8,$0x4066800000000000
GLOBL ·gcf64_4066800000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4028000000000000+0(SB)/8,$0x4028000000000000
GLOBL ·gcf64_4028000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe999999999999a+0(SB)/8,$0x3fe999999999999a
GLOBL ·gcf64_3fe999999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43846a3eddf8cd80+0(SB)/8,$0x43846a3eddf8cd80
GLOBL ·gcf64_43846a3eddf8cd80(SB),RODATA|NOPTR,$8
DATA ·gcf64_c384763b62073280+0(SB)/8,$0xc384763b62073280
GLOBL ·gcf64_c384763b62073280(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff921fb54442d18+0(SB)/8,$0x3ff921fb54442d18
GLOBL ·gcf64_3ff921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3870000000000000+0(SB)/8,$0x3870000000000000
GLOBL ·gcf64_3870000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f023de10dfdf709+0(SB)/8,$0x3f023de10dfdf709
GLOBL ·gcf64_3f023de10dfdf709(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f49efe07501b288+0(SB)/8,$0x3f49efe07501b288
GLOBL ·gcf64_3f49efe07501b288(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfa48228b5688f3b+0(SB)/8,$0xbfa48228b5688f3b
GLOBL ·gcf64_bfa48228b5688f3b(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc9c1550e884455+0(SB)/8,$0x3fc9c1550e884455
GLOBL ·gcf64_3fc9c1550e884455(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfd4d61203eb6f7d+0(SB)/8,$0xbfd4d61203eb6f7d
GLOBL ·gcf64_bfd4d61203eb6f7d(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc5555555555555+0(SB)/8,$0x3fc5555555555555
GLOBL ·gcf64_3fc5555555555555(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb3b8c5b12e9282+0(SB)/8,$0x3fb3b8c5b12e9282
GLOBL ·gcf64_3fb3b8c5b12e9282(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfe6066c1b8d0159+0(SB)/8,$0xbfe6066c1b8d0159
GLOBL ·gcf64_bfe6066c1b8d0159(SB),RODATA|NOPTR,$8
DATA ·gcf64_40002ae59c598ac8+0(SB)/8,$0x40002ae59c598ac8
GLOBL ·gcf64_40002ae59c598ac8(SB),RODATA|NOPTR,$8
DATA ·gcf64_c0033a271c8a2d4b+0(SB)/8,$0xc0033a271c8a2d4b
GLOBL ·gcf64_c0033a271c8a2d4b(SB),RODATA|NOPTR,$8
DATA ·gcf64_bc91a62633145c07+0(SB)/8,$0xbc91a62633145c07
GLOBL ·gcf64_bc91a62633145c07(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe921fb54442d18+0(SB)/8,$0x3fe921fb54442d18
GLOBL ·gcf64_3fe921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3c91a62633145c07+0(SB)/8,$0x3c91a62633145c07
GLOBL ·gcf64_3c91a62633145c07(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4000000000000000+0(SB)/8,$0x4000000000000000
GLOBL ·gcf64_4000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff8000000000000+0(SB)/8,$0xbff8000000000000
GLOBL ·gcf64_bff8000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff8000000000000+0(SB)/8,$0x3ff8000000000000
GLOBL ·gcf64_3ff8000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfa2b4442c6a6c2f+0(SB)/8,$0xbfa2b4442c6a6c2f
GLOBL ·gcf64_bfa2b4442c6a6c2f(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfadde2d52defd9a+0(SB)/8,$0xbfadde2d52defd9a
GLOBL ·gcf64_bfadde2d52defd9a(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfb3b0f2af749a6d+0(SB)/8,$0xbfb3b0f2af749a6d
GLOBL ·gcf64_bfb3b0f2af749a6d(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfbc71c6fe231671+0(SB)/8,$0xbfbc71c6fe231671
GLOBL ·gcf64_bfbc71c6fe231671(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfc999999998ebc4+0(SB)/8,$0xbfc999999998ebc4
GLOBL ·gcf64_bfc999999998ebc4(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f90ad3ae322da11+0(SB)/8,$0x3f90ad3ae322da11
GLOBL ·gcf64_3f90ad3ae322da11(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fa97b4b24760deb+0(SB)/8,$0x3fa97b4b24760deb
GLOBL ·gcf64_3fa97b4b24760deb(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb10d66a0d03d51+0(SB)/8,$0x3fb10d66a0d03d51
GLOBL ·gcf64_3fb10d66a0d03d51(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb745cdc54c206e+0(SB)/8,$0x3fb745cdc54c206e
GLOBL ·gcf64_3fb745cdc54c206e(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc24924920083ff+0(SB)/8,$0x3fc24924920083ff
GLOBL ·gcf64_3fc24924920083ff(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fd555555555550d+0(SB)/8,$0x3fd555555555550d
GLOBL ·gcf64_3fd555555555550d(SB),RODATA|NOPTR,$8
DATA ·gcf64_7f00000000000000+0(SB)/8,$0x7f00000000000000
GLOBL ·gcf64_7f00000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_0010000000000000+0(SB)/8,$0x0010000000000000
GLOBL ·gcf64_0010000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn12743_jtpc(SB),NOSPLIT,$0-8
Ah ·Fn12743(SB),D
B D,ret+0(FP)
X
TEXT ·Fn13006_jtpc(SB),NOSPLIT,$0-8
Ah ·Fn13006(SB),D
B D,ret+0(FP)
X
