//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp0 ·gcasmH0
#define Hp16 ·gcasmH16
#define Hp3 ·gcasmH3
#define Hp39 ·gcasmH39
#define Popcnt runtime·x86HasPOPCNT
#define Sse41 runtime·x86HasSSE41
#define Tbnd ·gcasmTrapBounds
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
#define H SI
#define I CMPL
#define J BX
#define K TESTL
#define L R10
#define M DI
#define N R8
#define O NO_LOCAL_POINTERS
#define P CALL
#define Q R9
#define R ADDL
#define S R11
#define T JNE
#define U XORL
#define V JMP
#define W MOVBLZX
#define X R12
#define Y JEQ
#define Z R13
#define c RET
#define d R15
#define f SP
#define g BYTE
#define j CMPQ
#define k ADJSP
#define l ADDQ
#define n ANDL
#define q MOVWLZX
#define r ROLL
#define s SUBL
#define t MOVB
#define u SHLQ
#define v MOVSD
#define w JLS
#define y JCC
#define z CMOVLNE
#define AA INCL
#define AB UCOMISD
#define AC LONG
#define AD SHRL
#define AE MOVBQSX
#define AF LEAQ
#define AG JCS
#define AH ORL
#define AI SHLL
#define AJ DECL
#define AK JGT
#define AM TESTB
#define AN BTL
#define AO JGE
#define AP JLE
#define AQ MOVWQSX
#define AR XCHGL
#define AS JHI
#define AT IMULL
#define AU SETNE
#define AV JLT
#define AW SETEQ
#define AY NOTL
#define AZ MOVW
#define Aa CMOVLGT
#define Ac CMOVLLT
#define Ad XORPS
#define Af IMUL3L
#define Ag TESTQ
#define Ah CMOVLEQ
#define Aj SHRQ
#define Ak NEGL
#define Al SARL
#define Am CVTSQ2SD
#define An IMULQ
#define Aq SETCS
#define Ar ADDSD
#define As CVTTSD2SL
#define At CVTTSD2SQ
#define Au CMOVLHI
#define Av SARQ
#define Aw MULSD
#define Ay CVTSL2SD
#define Az SETGT
#define BA CMOVQLT
#define BB MOVSS
#define BC ORQ
#define BD SETLS
#define BE SUBQ
#define BF CVTSS2SD
#define BG IMUL3Q
#define BH CMOVLGE
TEXT ·Fn10004(SB),$64-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ad;a0:B	32(E),H;C-32(N),M;A	M,80(E);C	4(J),M;A(M)(H*1),N;C-1(N),Q;A	Q,(H)(M*1);I	N,$1;AK	a5
B	E,m+0(FP)
A	J,l0+8(FP)
C	8(J),M;A(M)(H*1),M;K	M,M;Y	a2;C	12(M),N;A(N)(H*1),Q;C-1(Q),L;A	L,(H)(N*1);I	Q,$1;T	a2;C	8(M),G;A(G)(H*1),G;K	G,G;Y	a1;A	M,44a;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	44a,M;a1:A	M,J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),J
a2:C	12(J),M;A	J,N;A(H)(N*1),N;A(M)(H*1),M;A	M,48a;I	N,$3;T	a3;K	M,M;Y	a6;C	4(M),N;A(H)(N*1),Q;K	Q,Q;Y	a7;A	N,52a;V	a9;a3:K	M,M;Y	a6;C	12(M),G;A(H)(G*1),F;C-1(F),N;A	N,(H)(G*1);I	F,$1;T	a6;C	8(M),G;A(H)(G*1),G;K	G,G;Y	a4;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	48a,M;a4:A	M,J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),J
V	a6;a5:R$32,80(E)
c
a6:B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
V	a5;a7:C	12(M),G;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	48a,J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),J
V	a6;a8:
A	l0+8(FP),J
A	48a,M;A	52a,N;a9:C	12(M),L;C	8(M),S;C	16(M),X;l	H,X;D(X),X;B	64(E),Z;A(H)(L*1),L;A(H)(S*1),H;j	Z,X;w	ac;B	56(E),S;u$4,X;B(S)(X*1),Z;B	8(S)(X*1),F;B	Ty0(SB),S;j	Z,S;T	ab;B(F),G;C-1(Q),M;AT	M,H;C(H)(L*1),J;k$-16;P	G;k$16
B	m+0(FP),E
I	40(E),$0;T	aa;B	32(E),H;A	52a,M;A(M)(H*1),N;C-1(N),Q;A	Q,(H)(M*1);I	N,$1;T	a8;A	48a,M;V	a7;aa:
c
ab:B	Z,E;B	S,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:V	ad

TEXT ·Fn10014(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	4(J),H;A(H)(F*1),M;I	G,M;AG	a0
B	E,m+0(FP)
A	G,l1+12(FP)
A	H,60a;A	M,52a;R$32,G;A	G,(F)(H*1);C	8(J),H;A	H,56a;A(H)(F*1),J;AI$2,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;A	56a,M;A	E,(H)(M*1);B	·_consts+528(SB),M;A(H)(M*1),M;A	52a,N;I	M,N;w	a2;B	·_consts+536(SB),Q;A(Q)(H*1),Q;C(Q)(N*4),Q;A	N,G;V	a5;a0:R$8,J;A(J)(F*1),E;a1:C(E)(G*4),G;A	G,G;A(F)(G*1),E
A E,r0+16(FP)
c
a2:A	60a,Q;A(Q)(H*1),M;I	M,N;w	a3;s	N,M;AI$2,M;K	M,M;Y	a3;A	E,48a;B	H,64a;C(E)(N*4),J;B	F,E;U	G,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB);A	48a,E;B	64a,H;a3:
A	l1+12(FP),G
B	H,F;V	a1;a4:R$4,Q;a5:A	Q,L;A$-1,(H)(L*1);AA	N;B	·_consts+528(SB),L;A(H)(L*1),L;I	L,N;AS	a4;A	G,N;V	a2

TEXT ·Fn10046(SB),$80-12
O
B m+0(FP),E
A	80(E),G;A	G,64a;C-32(G),F;A	F,68a;A	F,80(E);R$-4,G;A$9295396,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn9905(SB);D 16a,E;K	E,E;T	a0
B	m+0(FP),F
U	E,E;V	a6;a0:
B	m+0(FP),F
B	32(F),Q;A	E,L;W(Q)(L*1),L;I	L,$48;Y	a1;I	L,$110;T	a2;C	1(E),L;W(Q)(L*1),L;I	L,$111;T	a2;C	2(E),L;W(L)(Q*1),L;K	L,L;Y	a3;V	a2;a1:C	1(E),L;W(Q)(L*1),L;K	L,L;Y	a3;a2:A	64a,L;C-4(L),S;A(Q)(S*1),S;A	68a,N;A	N,X;A	S,(Q)(X*1);R$-28,L;A	E,(Q)(L*1);B	F,E;A$2,J;A$10,G;A$9250026,M;A$9509204,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn9927(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;A$1,E;V	a6;a3:A	64a,N;C-4(N),L;A(Q)(L*1),L;C-16(N),S;A	L,(Q)(S*1);C-12(N),L;A	E,(Q)(L*1);R$-16,N;B	F,E;A$2,J;A$7,G;A$9250026,M;A$9509105,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn9927(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:U	E,E
A E,r0+8(FP)
c
a5:U	E,E;a6:A	64a,G;A	G,80(F)
A E,r0+8(FP)
c

TEXT ·Fn10107(SB),$120-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),G;A	J,F;B	F,104a;A(F)(G*1),G;A	G,96a;A$20,J;B E,(f);A J,8a;P ·gcasmFwdFn38022(SB);D 16a,E;A	E,72a
B	m+0(FP),G
B	32(G),F;C	4(E),H;A$9,(F)(H*1);A	E,H;A$8814188,(F)(H*1);B	G,E;A$8991167,J;A$41,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn9952(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	72a,H;C	16(H),M;A$0,(F)(M*1);C	12(H),M;A$0,(F)(M*1);C	8(H),M;A	E,(F)(M*1);A	96a,M;R$8,M;V	a1;a0:C	12(N),M;a1:A	M,M;A(M)(F*1),N;K	N,N;T	a0;A	H,(F)(M*1);B	104a,H;A(H)(F*1),F;A	F,92a;B	G,E;A$20,J;B E,(f);A J,8a;P ·gcasmFwdFn38022(SB);D 16a,E;A	E,68a
B	m+0(FP),G
B	32(G),F;C	4(E),H;A$9,(F)(H*1);A	E,H;A$8997760,(F)(H*1);B	G,E;A$9151943,J;A$32,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn9952(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	68a,H;C	16(H),M;A$0,(F)(M*1);C	12(H),M;A$0,(F)(M*1);C	8(H),M;A	E,(F)(M*1);A	92a,M;R$8,M;V	a3;a2:C	12(N),M;a3:A	M,M;A(M)(F*1),N;K	N,N;T	a2;A	H,(F)(M*1);A$-96,E;V	a5;a4:C	12(M),E;a5:A	E,52a;B	G,E;A$24,J;B E,(f);A J,8a;P ·gcasmFwdFn38022(SB);D 16a,E;A	E,76a
B	m+0(FP),G
B	32(G),F;C	4(E),H;B$0,(F)(H*1);A	E,H;A$8695529,(F)(H*1);C	12(E),H;B$0,(F)(H*1);C	20(E),H;A$0,(F)(H*1);B	·_consts+544(SB),H;A	52a,M;R	M,H;A(H)(F*1),J;A	J,44a;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,88a
B	m+0(FP),E
A$20,J;B E,(f);A J,8a;P ·gcasmFwdFn38022(SB);D 16a,E;A	E,64a
B	m+0(FP),G
B	32(G),F;C	4(E),H;A$4,(F)(H*1);A	E,H;A$8939413,(F)(H*1);B	G,E;A	44a,J;A	88a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn9952(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	64a,H;C	16(H),M;A$0,(F)(M*1);C	12(H),M;A$0,(F)(M*1);C	8(H),M;A	E,(F)(M*1);A	76a,M;C	8(M),N;A	N,E;V	a7;a6:C	12(Q),N;a7:A	N,N;A(N)(F*1),Q;K	Q,Q;T	a6;A	E,100a;A	H,(F)(N*1);B	·_consts+552(SB),H;A	52a,M;R	M,H;A(H)(F*1),J;A	J,40a;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,84a
B	m+0(FP),E
A$20,J;B E,(f);A J,8a;P ·gcasmFwdFn38022(SB);D 16a,E;A	E,60a
B	m+0(FP),G
B	32(G),F;C	4(E),H;A$4,(F)(H*1);A	E,H;A$8922776,(F)(H*1);B	G,E;A	40a,J;A	84a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn9952(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	60a,H;C	16(H),M;A$0,(F)(M*1);C	12(H),M;A$0,(F)(M*1);C	8(H),M;A	E,(F)(M*1);A	100a,M;A	M,E;V	a9;a8:C	12(N),M;a9:A	M,M;A(M)(F*1),N;K	N,N;T	a8;A	H,(F)(M*1);B	·_consts+560(SB),H;A	52a,M;R	M,H;A(H)(F*1),J;K	J,J;Y	ac;A	J,48a;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,80a
B	m+0(FP),E
A$20,J;B E,(f);A J,8a;P ·gcasmFwdFn38022(SB);D 16a,E;A	E,56a
B	m+0(FP),G
B	32(G),F;C	4(E),H;A$8,(F)(H*1);A	E,H;A$8916569,(F)(H*1);B	G,E;A	48a,J;A	80a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn9952(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	56a,H;C	16(H),M;A$0,(F)(M*1);C	12(H),M;A$0,(F)(M*1);C	8(H),M;A	E,(F)(M*1);A	100a,M;V	ab;aa:C	12(N),M;ab:A	M,M;A(M)(F*1),N;K	N,N;T	aa;A	H,(F)(M*1);A	52a,M;ac:B	104a,H;A(F)(H*1),N;R$12,N;V	ae;ad:C	16(Q),N;ae:A	N,N;A(N)(F*1),Q;K	Q,Q;T	ad;A	76a,Q;A	Q,(F)(N*1);I	M,$-12;T	a4
c

TEXT ·Fn10147(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,56a;C-32(M),H;A	H,80(E);C-8(M),N;B$2,(F)(N*1);B	·_consts+568(SB),Q;W(Q)(F*1),Q;AN$0,Q;AG	a0;A	H,N;A$8690115,(F)(N*1);A$2,J;A$9565637,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;V	a1;a0:
A	G,l1+12(FP)
A	N,60a;C	28(J),H;A(H)(F*1),J;C-16(M),H;C-8(M),N;A	N,(F)(H*1);R$-16,M;A$8784403,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:
c
a2:I	E,$-1;Y	aa;B	32(F),E;A	60a,G;A(G)(E*1),G;K	G,G;AO	a3;U	J,J;V	a7;a3:B	·_consts+576(SB),J;A(J)(E*1),J;K	J,J;T	a4;U	J,J;V	a7;a4:C	4(J),H;A(H)(E*1),H;I	H,G;AS	a5;U	J,J;V	a7;a5:AY	G;R	H,G;I	H,G;AS	a6;U	J,J;V	a7;a6:C	12(J),H;R$8,J;A(J)(E*1),J;AT	G,J;R(E)(H*1),J;a7:K	J,J;Y	aa;A	J,G;A(G)(E*1),G;K	G,G;T	a8
A	l1+12(FP),G
R$8,G;A$2,(E)(G*1);V	aa;a8:
A	l1+12(FP),J
A	J,H;A	G,(E)(H*1);C	4(G),H;W(H)(E*1),H;AN$6,H;y	a9;C	8(J),G;A$6,(E)(G*1);V	aa;a9:A	G,G;AA(E)(G*1);C	8(J),G;A$262,(E)(G*1);aa:A	56a,E;A	E,80(F)
c

TEXT ·Fn10148(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,56a;C-32(M),H;A	H,80(E);C-8(M),N;B$2,(F)(N*1);B	·_consts+568(SB),Q;W(Q)(F*1),Q;AN$0,Q;AG	a0;A	H,N;A$8690115,(F)(N*1);A$2,J;A$9565637,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;V	a1;a0:
A	G,l1+12(FP)
A	N,60a;C	28(J),H;A(H)(F*1),J;C-16(M),H;C-8(M),N;A	N,(F)(H*1);R$-16,M;A$8784403,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:
c
a2:I	E,$-1;Y	aa;B	32(F),E;A	60a,G;A(G)(E*1),G;K	G,G;AO	a3;U	J,J;V	a7;a3:B	·_consts+576(SB),J;A(J)(E*1),J;K	J,J;T	a4;U	J,J;V	a7;a4:C	4(J),H;A(H)(E*1),H;I	H,G;AS	a5;U	J,J;V	a7;a5:AY	G;R	H,G;I	H,G;AS	a6;U	J,J;V	a7;a6:C	12(J),H;R$8,J;A(J)(E*1),J;AT	G,J;R(E)(H*1),J;a7:K	J,J;Y	aa;C	8(J),G;A(G)(E*1),G;K	G,G;T	a8
A	l1+12(FP),G
R$8,G;A$2,(E)(G*1);V	aa;a8:
A	l1+12(FP),J
A	J,H;A	G,(E)(H*1);C	4(G),H;W(H)(E*1),H;AN$6,H;y	a9;C	8(J),G;A$6,(E)(G*1);V	aa;a9:A	G,G;AA(E)(G*1);C	8(J),G;A$262,(E)(G*1);aa:A	56a,E;A	E,80(F)
c

TEXT ·Fn10187(SB),$80-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),G;A	96(E),F;A	G,H;s	F,G;I	G,$65536;AO	a0;P Hp0(SB);V	a5;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,60a;C-48(H),G;A	G,56a;A	G,80(E);B E,(f);P ·gcasmFwdFn9959(SB);B 8a,E
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),F
A	l0+8(FP),H
A	H,H;B	H,64a;B	·_consts+584(SB),N;BE(F)(N*1),E;A(H)(F*1),J;Ag	E,E;AV	a1;Ad	X0,X0;Am	E,X0;V	a2;a1:B	E,N;n$1,E;Aj$1,N;BC	E,N;Ad	X0,X0;Am	N,X0;Ar	X0,X0;a2:A	60a,M;C-16(M),H;R$-16,M;v	·gcf64_41cdcd6500000000(SB),X1;DIVSD	X1,X0;v	X0,(F)(H*1);B	G,E;A$9844158,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn9881(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),F;B	64a,H;A(F)(H*1),J;B	·_consts+592(SB),H;A(H)(F*1),H;R$8,H;A	H,H;A(H)(F*1),H;A	60a,M;C-32(M),N;A	H,(F)(N*1);R$-32,M;A$8441389,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn9881(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),F;B	64a,H;A(H)(F*1),J;A$9843598,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn9881(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B E,(f);P ·gcasmFwdFn9959(SB);B 8a,E
B	m+0(FP),G
I	40(G),$0;T	a3;B	E,J;B	G,E;B E,(f);B J,8a;P ·gcasmFwdFn9960(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a3;A	E,52a;B	32(G),F;B	64a,H;A(H)(F*1),J;A	56a,M;A	M,H;A	E,(F)(H*1);B	G,E;A$9836926,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn9881(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;A	52a,J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;B	64a,F;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn9882(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
c
a4:A	60a,E;A	E,80(G)
c
a5:V	a5

TEXT ·Fn10213(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ab;a0:B	32(E),H;C-32(N),M;A	M,80(E);B	·_consts+600(SB),M;A(M)(H*1),J;K	J,J;T	a1;A	G,J;B	H,F;B	E,G;A$2,E;V	a8;a1:B	·_consts+608(SB),M;A(M)(H*1),M;K	M,M;T	a2;A	G,J;B	H,F;B	E,G;A$2,E;V	a8;a2:R$16,M;A(M)(H*1),M;K	M,M;T	a3;A	G,J;B	H,F;B	E,G;A$2,E;V	a8;a3:B	64(E),H;D	M,M;j	H,M;w	aa;B	56(E),H;u$4,M;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),H;j	N,H;T	a9
B	E,m+0(FP)
A	G,l1+12(FP)
B(F),G;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;T	a5;K	E,E;T	a4;B	32(G),H
A	l1+12(FP),J
A$2,E;B	H,F;V	a8;a4:A	E,52a;A	E,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;n$-8,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:
c
a6:B	32(G),F;C	16(E),H;A	60a,M;A	M,(F)(H*1);C	8(E),H;B$0,(F)(H*1);A	E,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a7;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	56a,E
B	m+0(FP),G
B	64a,F;A	60a,M;a7:
A	l1+12(FP),J
A	J,N;A	E,(F)(N*1);C(E)(M*1),E;C	20(E),E;A	E,E;t$0,(F)(E*1);A$262,E;a8:R$8,J;A	E,(F)(J*1);R$32,80(G)
c
a9:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:AR	E,E;V	ab

TEXT ·Fn10258(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,56a;C-16(M),H;A	H,80(E);C	28(J),N;A(N)(F*1),J;A	H,N;C-8(M),Q;A	Q,(F)(N*1);A$8805266,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;I	E,$-1;T	a0;A	56a,H;V	a6;a0:B	32(F),G;A	56a,H;C-8(H),M;A(M)(G*1),M;I	M,$101;AS	a1;B	·_consts+616(SB),N;C(N)(M*4),M;A	M,M;A(M)(G*1),G;V	a2;a1:A$8707961,G;a2:K	G,G;Y	a6;A	G,60a;B	F,E;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,68a;C	28(E),J;n$-8,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
c
a4:B	32(G),F;C	16(E),H;A	68a,M;A	M,(F)(H*1);C	8(E),H;B$0,(F)(H*1);A	E,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a5;A	E,64a;B	F,72a;C	20(E),J;B	G,E;A	60a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	64a,E
B	m+0(FP),G
B	72a,F;A	68a,M;a5:
A	l1+12(FP),J
C	8(J),H;A$262,(F)(H*1);A	J,J;A	E,(F)(J*1);C(E)(M*1),E;C	20(E),E;A	E,E;t$0,(F)(E*1);B	G,F;A	56a,H;a6:A	H,80(F)
c

TEXT ·Fn10279(SB),$80-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
A	80(E),F;A	96(E),N;A	F,Q;s	N,F;I	F,$65536;AO	a0;P Hp0(SB);V	ab;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	Q,68a;B	32(E),F;C-32(Q),N;A	N,80(E);C	20(J),L;A(L)(F*1),S;K	S,S;T	a3;C	36(J),L;A(L)(F*1),S;K	S,S;Y	a6;A	L,64a;K	M,M;Y	a1;C-12(Q),N;A	G,(F)(N*1);C-16(Q),N;A	M,(F)(N*1);C-4(Q),J;C-16(Q),H;U	G,G;A$9337226,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13850(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),H;V	a2;a1:A	N,L;A	G,(F)(L*1);C-4(Q),J;U	G,G;A$9337663,M;A	N,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13850(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),H;a2:
A	l0+8(FP),N
R$8,N;A	68a,Q;C-4(Q),L;A	64a,S;l	H,S;D(S),S;B	64(F),X;A(H)(N*1),J;A(L)(H*1),G;j	X,S;w	aa;B	56(F),H;u$4,S;B(S)(H*1),N;B	8(S)(H*1),H;B	Ty3(SB),S;j	N,S;T	a9;A	L,64a;B(H),N;A	E,M;B	F,E;B	H,F;k$-32;P	N;k$32
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G;A	64a,F;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	G,E;A	68a,Q;V	a6;a3:A	L,64a;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn10278(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),H
A	l0+8(FP),M
R$8,M;A	64a,N;l	H,N;D(N),N;B	64(F),Q;A(M)(H*1),J;j	Q,N;w	a8;B	56(F),H;u$4,N;B(N)(H*1),M;B	8(N)(H*1),H;B	Ty4(SB),N;j	M,N;T	a7;A	E,60a;B(H),M;A	E,G;B	F,E;B	H,F;k$-32;P	M;k$32
B	m+0(FP),E
I	40(E),$0;T	a4;A	60a,J;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
c
a5:B	G,E;A	68a,Q;a6:A	Q,80(E)
c
a7:B	M,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	N,E;B	S,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:V	ab

TEXT ·Fn10329(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;A	H,60a;C-32(H),N;A	N,80(E);C	28(J),Q;A(Q)(F*1),Q;C	24(J),L;W(L)(F*1),L;B	·_consts+624(SB),S;A(S)(F*1),S;C-28(H),X;A	S,(F)(X*1);A	N,S;C-8(H),X;A	X,(F)(S*1);C-24(H),S;C-1(H),X;A	X,(F)(S*1);C	16(J),F;I	L,$8;A$0,G;Ah	F,G;A	Q,J;A$9140414,M;A	N,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;I	E,$-1;T	a0;A	60a,N;V	a4;a0:B	32(F),H;A	60a,N;C-8(N),Q;A(H)(Q*1),Q;A(Q)(H*1),Q;R$-8,Q;A	Q,Q;A(Q)(H*1),Q;K	Q,Q;Y	a1;C-1(N),E;W(E)(H*1),E;C	20(Q),G;A$1,(H)(G*1);C	16(Q),G;A	E,(H)(G*1)
A	l1+12(FP),E
R$8,E;A$3,(H)(E*1);V	a4;a1:B	F,E;U	J,J;A$8520852,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:A	60a,N;a4:A	N,80(F)
c

TEXT ·Fn10383(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),H;A	H,52a;C-16(H),N;A	N,80(E);C	16(G),Q;A(Q)(F*1),Q;I	Q,$15;T	a0;C	20(G),Q;B(F)(Q*1),Q;C	27(G),L;A	L,L;B$7813865635464110445,S;XORQ	Q,S;B$8318818485403935084,Q;XORQ(F)(L*1),Q;BC	S,Q;Ag	Q,Q;T	a2;V	a1;a0:I	Q,$16;T	a2;C	20(G),Q;B(F)(Q*1),Q;C	28(G),L;A	L,L;B$7813865635464110445,S;XORQ	Q,S;B$7526764457484448865,Q;XORQ(F)(L*1),Q;BC	S,Q;Ag	Q,Q;T	a2;a1:C	16(J),Q;A(Q)(F*1),Q;R$4,Q;A(Q)(F*1),Q;R$-12,H;C	20(G),L;A	L,(F)(H*1);A	N,H;R$20,Q;A	Q,(F)(H*1);U	J,J;A$8610698,G;A	N,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a3;V	a4;a2:B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13569(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
c
a4:A	52a,E;A	E,80(F)
c

TEXT ·Fn10486(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,56a;C-32(M),H;A	H,80(E);C-8(M),N;A	N,60a;B$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;C-28(M),N;C-8(M),Q;A	Q,(F)(N*1);A	H,N;C-12(M),Q;A	Q,(F)(N*1);A$8784385,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;I	E,$-1;T	a0;A	56a,N;V	a6;a0:B	32(F),H
A	l0+8(FP),N
R$16,N;A(N)(H*1),N;R$-32,N;A	N,N;A(N)(H*1),N;K	N,N;Y	a3;A	N,N;A(N)(H*1),J;K	J,J;Y	a3;A	56a,N;C-12(N),Q;A(Q)(H*1),G;C	16(G),Q;A(H)(Q*1),Q;K	Q,Q;T	a1
A	l1+12(FP),E
R$8,E;A$2,(H)(E*1);V	a6;a1:A	60a,N;A(N)(H*1),M;R$20,G;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37439(SB);B 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),G;Ag	E,E;AV	a2
A	l1+12(FP),J
C	8(J),H;A$4,(G)(H*1);A	J,J;B	E,(G)(J*1);A	56a,N;V	a6;a2:
A	l1+12(FP),E
R$8,E;A$2,(G)(E*1);A	56a,N;V	a6;a3:B	F,E;A$8521288,J;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
c
a5:A	56a,N;a6:A	N,80(F)
c

TEXT ·Fn10586(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	96(E),N;A	H,Q;s	N,Q;I	Q,$65536;AO	a0;P Hp0(SB);V	ah;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,56a;C-16(H),N;B	32(E),Q;A	N,80(E);K	G,G;Y	a1
A	G,l1+12(FP)
A	N,72a;A$23656528,F;V	af;a1:U	F,F;a2:K	F,F;T	a3;C	136(J),N;A(Q)(N*1),J;C	556(J),N;A(Q)(N*1),N;R$4,N;l	Q,N;D(N),N;B	64(E),Q;j	Q,N;w	ad;B	56(E),Q;u$4,N;B(N)(Q*1),L;B	8(N)(Q*1),F;B	Ty5(SB),N;j	L,N;T	ac;B(F),N;A$2019,G;A$9431854,M;A$9073792,H;k$-32;P	N;k$32
B	m+0(FP),N
I	40(N),$0;T	a7;A$1,E;V	a9;a3:A	F,64a;A	N,F;A	G,(Q)(F*1);C-4(H),J;U	G,G;A$8620138,M;A	N,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13850(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),H;A	56a,N;C-4(N),Q
A	l0+8(FP),J
C	864(J),L;A(L)(H*1),L;R$12,L;l	H,L;D(L),L;B	64(F),S;A(Q)(H*1),G;j	S,L;w	ab;B	56(F),H;u$4,L;B(L)(H*1),S;B	8(L)(H*1),H;B	Ty6(SB),L;j	S,L;T	aa;A	Q,76a;B(H),N;A	E,M;B	F,E;B	H,F;k$-32;P	N;k$32
B	m+0(FP),H
I	40(H),$0;T	a7;B	32(H),G;I	E,$1;T	a4;A$1,E;V	a6;a4:
A	l0+8(FP),F
C	136(F),M;A(M)(G*1),M;R$520,M;A(M)(G*1),M;K	M,M;Y	a5;A$1,E;V	a6;a5:R$48,F;A	64a,M;A	M,(G)(F*1);a6:A	E,60a;A	76a,F;A(F)(G*1),J;B	H,E;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:U	E,E
A E,r0+16(FP)
c
a8:B	G,N;A	60a,E;a9:A	56a,G;A	G,80(N)
A E,r0+16(FP)
c
aa:B	S,E;B	L,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	L,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	F,E
A	l1+12(FP),G
A	N,F;B	H,Q;af:A	F,68a;R$4,F;A	F,F;A(Q)(F*1),J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37986(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	ag;A	68a,N;R$28,N;A	N,Q;A(Q)(H*1),Q;K	Q,Q;T	ae;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	72a,N;B	H,Q;A	56a,H;V	a1;ag:B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	72a,N;A	68a,F;B	H,Q;A	56a,H;V	a2;ah:V	ah

TEXT ·Fn10634(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	96(E),N;A	H,Q;s	N,Q;I	Q,$65536;AO	a0;P Hp0(SB);V	ac;a0:
B	E,m+0(FP)
A	H,64a;C-16(H),N;B	32(E),Q;A	N,80(E);K	G,G;T	a1;C	136(J),N;A(N)(Q*1),J;C	556(J),N;A(N)(Q*1),N;R$4,N;l	Q,N;D(N),N;B	64(E),Q;j	Q,N;w	ab;B	56(E),Q;u$4,N;B(N)(Q*1),L;B	8(N)(Q*1),F;B	Ty5(SB),N;j	L,N;T	aa;B(F),N;A$2000,G;A$9431854,M;A$9073558,H;k$-32;P	N;k$32
B	m+0(FP),N
I	40(N),$0;T	a3;A$1,E;V	a5;a1:
A	J,l0+8(FP)
A	N,F;A	G,(Q)(F*1);C-4(H),J;U	G,G;A$9154961,M;A	N,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13850(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;B	32(F),N;A	64a,Q;C-4(Q),L;A(L)(N*1),G;K	G,G;T	a2
A	l0+8(FP),L
R$136,L;A(L)(N*1),J;C	556(J),L;A(L)(N*1),L;R$4,L;l	L,N;D(N),N;B	64(F),L;j	L,N;w	a9;B	56(F),L;u$4,N;B(N)(L*1),E;B	8(N)(L*1),N;B	Ty5(SB),L;j	E,L;T	a8;B(N),Q;B	F,E;A$2008,G;A$9431854,M;A$8402354,H;B	N,F;k$-32;P	Q;k$32
B	m+0(FP),N
I	40(N),$0;T	a3;A$1,E;V	a5;a2:
A	l0+8(FP),J
C	864(J),H;A(H)(N*1),H;R$12,H;l	N,H;D(H),H;B	64(F),N;j	N,H;w	a7;B	56(F),N;u$4,H;B(H)(N*1),S;B	8(H)(N*1),H;B	Ty6(SB),N;j	S,N;T	a6;A	L,68a;B(H),N;A	E,M;B	F,E;B	H,F;k$-32;P	N;k$32
B	m+0(FP),H
I	40(H),$0;T	a3;A	E,60a;B	32(H),G;A	68a,F;A(F)(G*1),J;B	H,E;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:U	E,E
A E,r0+16(FP)
c
a4:B	G,N;A	60a,E;a5:A	64a,G;A	G,80(N)
A E,r0+16(FP)
c
a6:B	S,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	L,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	L,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:V	ac

TEXT ·Fn10635(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	96(E),N;A	H,Q;s	N,Q;I	Q,$65536;AO	a0;P Hp0(SB);V	ac;a0:
B	E,m+0(FP)
A	H,64a;C-16(H),N;B	32(E),Q;A	N,80(E);K	G,G;T	a1;C	136(J),N;A(N)(Q*1),J;C	556(J),N;A(N)(Q*1),N;R$4,N;l	Q,N;D(N),N;B	64(E),Q;j	Q,N;w	ab;B	56(E),Q;u$4,N;B(N)(Q*1),L;B	8(N)(Q*1),F;B	Ty5(SB),N;j	L,N;T	aa;B(F),N;A$2000,G;A$9431854,M;A$9073558,H;k$-32;P	N;k$32
B	m+0(FP),N
I	40(N),$0;T	a3;A$1,E;V	a5;a1:
A	J,l0+8(FP)
A	N,F;A	G,(Q)(F*1);C-4(H),J;U	G,G;A$9154953,M;A	N,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13850(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;B	32(F),N;A	64a,Q;C-4(Q),L;A(L)(N*1),G;K	G,G;T	a2
A	l0+8(FP),L
R$136,L;A(L)(N*1),J;C	556(J),L;A(L)(N*1),L;R$4,L;l	L,N;D(N),N;B	64(F),L;j	L,N;w	a9;B	56(F),L;u$4,N;B(N)(L*1),E;B	8(N)(L*1),N;B	Ty5(SB),L;j	E,L;T	a8;B(N),Q;B	F,E;A$2008,G;A$9431854,M;A$8402354,H;B	N,F;k$-32;P	Q;k$32
B	m+0(FP),N
I	40(N),$0;T	a3;A$1,E;V	a5;a2:
A	l0+8(FP),J
C	864(J),H;A(H)(N*1),H;R$12,H;l	N,H;D(H),H;B	64(F),N;j	N,H;w	a7;B	56(F),N;u$4,H;B(H)(N*1),S;B	8(H)(N*1),H;B	Ty6(SB),N;j	S,N;T	a6;A	L,68a;B(H),N;A	E,M;B	F,E;B	H,F;k$-32;P	N;k$32
B	m+0(FP),H
I	40(H),$0;T	a3;A	E,60a;B	32(H),G;A	68a,F;A(F)(G*1),J;B	H,E;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:U	E,E
A E,r0+16(FP)
c
a4:B	G,N;A	60a,E;a5:A	64a,G;A	G,80(N)
A E,r0+16(FP)
c
a6:B	S,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	L,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	L,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:V	ac

TEXT ·Fn10710(SB),$88-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
A	80(E),F;A	F,76a;C-272(F),N;C-1(M),Q;B	32(E),L;A	N,80(E);I	Q,$2;w	a2
A	J,l0+8(FP)
A	H,Q;A(Q)(L*1),S;A	S,X;BB(L)(X*1),X1;R$4,S;A	S,(L)(Q*1);C	88(G),Q;A(Q)(L*1),Q;BF	X1,X0;I	Q,$31;AG	a0;C-256(F),H;A$6,J;A$46,G;A$101,M;B E,(f);v X0,8a;A J,16a;A G,20a;A M,24a;A H,28a;P ·gcasmFwdFn13800(SB);D 32a,E
B	m+0(FP),E
I	40(E),$0;T	a4;V	a1;a0:C-264(F),S;v	X0,(L)(S*1);A	N,S;A	Q,(L)(S*1);C-256(F),J;A$255,G;A$9286859,M;A	N,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11088(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;a1:A	76a,J;R$-256,J;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13787(SB);v 16a,X0
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),E
A	l0+8(FP),G
C	8(G),J;A$5,(E)(J*1);A	G,G;v	X0,(E)(G*1);V	a3;a2:
A	H,l3+20(FP)
U	J,J;A$2,G;A$8513877,M;A	J,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),E
A	l3+20(FP),G
A	G,G;A$0,(E)(G*1);a3:A	76a,E;A	E,80(F)
c
a4:
c

TEXT ·Fn10790(SB),$32-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	96(E),M;A	H,N;s	M,H;B	32(E),M;I	H,$65536;AO	a0;P Hp0(SB);V	ab;a0:C-32(N),H;A	H,80(E);K	G,G;Y	a1;A$62,G;V	a2;a1:A$61,G;a2:B	·_consts+632(SB),H;W(M)(H*1),H;I	H,$1;T	a3;B	·_consts+640(SB),N;A(N)(M*1),N;K	N,N;Y	a3;A	N,Q;A(Q)(M*1),Q;I	Q,G;Y	a3;C(N)(G*8),N;C	8(N),N;A	N,N;INCQ(M)(N*1);a3:A	J,N;A(N)(M*1),N;K	N,N;Y	a4;K	H,H;Y	a4;C	788(N),H;A(H)(M*1),H;K	H,H;Y	a4;A	H,N;A(N)(M*1),N;I	N,G;Y	a4;C(H)(G*8),H;C	8(H),H;A	H,H;INCQ(M)(H*1);a4:C	64(J),H;l	M,H;D(H),H;B	64(E),M;j	M,H;w	aa;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;j	N,H;T	a9
B	E,m+0(FP)
A	J,l0+8(FP)
B(F),G;P	G
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),H
A	l0+8(FP),J
C	112(J),M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a8;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;j	N,H;T	a7;B(F),G;P	G
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:U	E,E
A E,r0+16(FP)
c
a6:R$32,80(G);U	E,E
A E,r0+16(FP)
c
a7:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:AR	E,E;V	ab

TEXT ·Fn1112(SB),$0-40
O
B m+0(FP),E
B l0+8(FP),J
B l1+16(FP),G
B l2+24(FP),M
Ag	J,J;T	a0;U	G,G;V	a9;a0:AF-2147478848(J),F;j	F,$-2147483562;y	a1;U	G,G;V	a9;a1:AF-13(G),F;j	F,$-12;y	a2;U	G,G;V	a9;a2:AF-32(M),F;j	F,$-31;y	a3;U	G,G;V	a9;a3:j	J,$-4714;Y	a4;Ag	J,J;V	a8;a4:j	G,$11;y	a5;U	G,G;V	a9;a5:Y	a6;Ag	J,J;V	a8;a6:j	M,$25;y	a7;U	G,G;V	a9;a7:Ag	J,J;a8:A$4800,F;A$4801,H;BA	H,F;l	J,F;j	G,$3;Aq	BL;A$65533,H;A$9,N;CMOVQCS	N,H;l	H,G;Af$153,G,G;R$2,G;W	BL,J;BE	J,F;A	F,J;Aj$1,J;A$2748779070,H;An	J,H;Aj$37,H;Af$100,H,J;s	J,F;Af$1461,F,F;AD$2,F;l	M,F;BG$146097,H,J;Aj$2,J;l	J,F;q	G,G;A$3435973837,J;An	J,G;Aj$34,G;AF(F)(G*1),G;AF-32045(G),G;a9:B	G,E
B E,r0+32(FP)
c

TEXT ·Fn11134(SB),$48-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ac;a0:B	32(E),H;C-32(N),M;A	M,80(E);C	24(J),M;C	28(J),N;A(N)(H*1),N;A(M)(H*1),M;K	N,N;Y	a1;C	24(N),Q;A	M,(H)(Q*1);V	a2;a1:C	44(J),Q;A(H)(Q*1),Q;A	M,(H)(Q*1);a2:K	M,M;Y	a3;R$28,M;A	N,(H)(M*1);C	44(J),M;A(M)(H*1),M;V	a4;a3:C	44(J),Q;A(Q)(H*1),M;C	4(M),Q;A	N,(H)(Q*1);a4:
B	E,m+0(FP)
A	J,l0+8(FP)
R$8,M;DECQ(H)(M*1);C	56(J),M;A(M)(H*1),M;K	M,M;Y	a5;A	M,J;B E,(f);A J,8a;P ·gcasmFwdFn13499(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),H
A	l0+8(FP),J
a5:A	J,M;A(M)(H*1),M;R$8,M;A(M)(H*1),M;K	M,M;Y	a6;B	64(E),H;D	M,M;j	H,M;w	ab;B	56(E),H;u$4,M;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;j	N,H;T	aa;B(F),G;k$-16;P	G;k$16
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),H
A	l0+8(FP),J
a6:C	40(J),G;W(H)(G*1),G;I	G,$1;T	a7;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
V	a8;a7:B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;T	a9;a8:R$32,80(G)
c
a9:
c
aa:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:V	ac

TEXT ·Fn1125(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
A	80(E),F;A	96(E),Q;A	F,L;s	Q,F;I	F,$65536;AV	ao;B	32(E),F;C-16(L),Q;A	Q,80(E);C	8(J),S;W(S)(F*1),X;I	X,$10;T	a0;A	J,Z;A(F)(Z*1),Z;C	16(Z),d;W(F)(d*1),X;R$8,Z;V	a1;a0:A	J,Z;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	L,52a;A	S,48a;W	R12B,X;R$-2,X;D	X,X;j	X,$17;AS	af;AF ·Fn1125_jt148(SB),d;V(d)(X*8);g$0x0F;g$0x1F;g$0x80;AC$0xCCAF0751;g$0x0F;g$0x1F;g$0x80;AC$0x3350F8AE;V ad;g$0x0F;g$0x1F;g$0x80;AC$0xC7817A89;g$0x0F;g$0x1F;g$0x80;AC$0x387E8576;V a2;g$0x0F;g$0x1F;g$0x80;AC$0xC77E6100;g$0x0F;g$0x1F;g$0x80;AC$0x38819EFF;V a3;g$0x0F;g$0x1F;g$0x80;AC$0xC77C27C3;g$0x0F;g$0x1F;g$0x80;AC$0x3883D83C;V a4;g$0x0F;g$0x1F;g$0x80;AC$0xC7618EFE;g$0x0F;g$0x1F;g$0x80;AC$0x389E7101;V a5;g$0x0F;g$0x1F;g$0x80;AC$0xC75F4EF5;g$0x0F;g$0x1F;g$0x80;AC$0x38A0B10A;V a6;g$0x0F;g$0x1F;g$0x80;AC$0xCCB7440C;g$0x0F;g$0x1F;g$0x80;AC$0x3348BBF3;V a7;g$0x0F;g$0x1F;g$0x80;AC$0xCCABEDC8;g$0x0F;g$0x1F;g$0x80;AC$0x33541237;V ac;g$0x0F;g$0x1F;g$0x80;AC$0xCCB751A4;g$0x0F;g$0x1F;g$0x80;AC$0x3348AE5B;V a8;g$0x0F;g$0x1F;g$0x80;AC$0xCCBA5363;g$0x0F;g$0x1F;g$0x80;AC$0x3345AC9C;V a9;g$0x0F;g$0x1F;g$0x80;AC$0xCCB21A0E;g$0x0F;g$0x1F;g$0x80;AC$0x334DE5F1;V aa;g$0x0F;g$0x1F;g$0x80;AC$0xCCB50769;g$0x0F;g$0x1F;g$0x80;AC$0x334AF896;V ab;g$0x0F;g$0x1F;g$0x80;AC$0xCCAEF9B9;g$0x0F;g$0x1F;g$0x80;AC$0x33510646;V ae;a2:A$8482294,X;V	ag;a3:A$8524692,X;V	ag;a4:A$8850815,X;V	ag;a5:A$8423666,X;V	ag;a6:A	Z,X;A(X)(F*1),X;R$16,X;A(F)(X*1),X;R$4,X;A(X)(F*1),X;R$20,X;V	ag;a7:A$8987399,X;V	ag;a8:A$8952984,X;V	ag;a9:A$8952703,X;V	ag;aa:A$9017202,X;V	ag;ab:A$9023364,X;V	ag;ac:P Hp0(SB);V	au;ad:A$8787396,X;V	ag;ae:A$8524527,X;V	ag;af:A$8793884,X;ag:
B	E,m+0(FP)
A	Q,N;A	X,(F)(N*1);U	J,J;A$8192,G;A$8908262,M;A	Q,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),E
I	40(E),$0;T	ai;B	32(E),H;A	48a,M;W(H)(M*1),M;I	M,$4;T	am
A	l0+8(FP),M
A	M,M;B(H)(M*1),J;j	J,$255;AS	ah;B	64(E),H
A	l2+16(FP),M
D	M,M;j	H,M;w	at;B	56(E),H;u$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;j	N,H;T	as;B(F),G;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;T	ai;B	32(G),F
A	l1+12(FP),J
R$8,J;K	E,E;A$2,E;A$3,H;z	H,E;A	E,(F)(J*1);V	an;ah:j	J,$-128;AG	ak;B	64(E),H
A	l2+16(FP),M
D	M,M;j	H,M;w	ar;B	56(E),H;u$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;j	N,H;T	aq;B(F),G;R$256,J;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;Y	aj;ai:
c
aj:B	32(G),F
A	l1+12(FP),J
R$8,J;K	E,E;A$2,E;A$3,H;z	H,E;A	E,(F)(J*1);V	an;ak:Ag	J,J;AV	al
A	l1+12(FP),G
R$8,G
A	l3+20(FP),F
K	F,F;A$2,F;A$3,J;z	J,F;A	F,(H)(G*1);B	E,G;V	an;al:
A	l1+12(FP),G
R$8,G
A	l4+24(FP),F
K	F,F;A$2,F;A$3,J;z	J,F;A	F,(H)(G*1);B	E,G;V	an;am:
A	l1+12(FP),G
R$8,G;A$2,(H)(G*1);B	E,G;an:A	52a,E;A	E,80(G)
c
ao:P Hp0(SB);ap:AR	E,E;V	ap;aq:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ar:P	Tbnd(SB);as:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);at:P	Tbnd(SB);au:V	au

TEXT ·Fn11264(SB),$112-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),G;A	G,80a;R$-16,G;A	G,88a;C	4(J),F;l	32(E),F;A	G,80(E);A(F),G;A	G,76a;B E,(f);P ·gcasmFwdFn11438(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a4;A	E,92a;B	32(G),F;C	16(E),Q;A$12,(F)(Q*1);C	8(E),Q;B$0,(F)(Q*1);A	E,Q;B	Q,96a;B$94489280513,L;B	L,(F)(Q*1);C	32(E),Q;t$0,(F)(Q*1);B	·_consts+648(SB),Q;B(F)(Q*1),Q;C	20(E),L;B	Q,(F)(L*1);B	·_consts+656(SB),Q;A(Q)(F*1),Q;C	28(E),L;A	Q,(F)(L*1);A	76a,Q;R$8,Q;A(Q)(F*1),J;A	88a,M;U	H,H;A	H,N;A	E,F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12025(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),G;A	92a,J;C	4(J),H;W(H)(G*1),H;AN$6,H;AG	a0;B	96a,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a0;A	E,72a;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G;A	72a,E
B	m+0(FP),F
a0:K	E,E;Y	a1;A$-1,E;V	a3;a1:A	80a,H;C-8(H),M;W(G)(M*1),G;K	G,G;T	a2;A$-1,E;V	a3;a2:B	F,E;A	88a,J;B E,(f);A J,8a;P ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;C-1(E),F;A	F,E;B	G,F;a3:A	E,84a;B	F,E;A	88a,J;B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:U	E,E
A E,r0+16(FP)
c
a5:A	80a,F;A	F,80(G);A	84a,E
A E,r0+16(FP)
c

TEXT ·Fn11373(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),H;A	96(E),N;A	H,Q;s	N,H;B	32(E),N;I	H,$65536;AO	a0;P Hp0(SB);V	ai;a0:C-32(Q),H;A	H,80(E);I	G,$14;T	a1;A$9919,F;V	a2;a1:U	F,F;a2:I	G,$13;T	a3;A$9918,F;a3:
B	E,m+0(FP)
A	J,l0+8(FP)
K	F,F;Y	aa;I	G,$13;T	a6;C	8(M),H;W(N)(H*1),H;I	H,$6;T	a4;U	H,H;V	a8;a4:I	H,$4;y	a5;A$1,H;V	a8;a5:
A	M,l2+16(FP)
A	F,52a;A	M,J;B E,(f);A J,8a;P ·gcasmFwdFn11850(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	ac;U$1,E;A	52a,F
A	l0+8(FP),J
A	l2+16(FP),M
A	E,H;B	G,E;V	a8;a6:I	G,$14;Y	a7;I	G,$52;Y	a7;U	H,H;V	a8;a7:C	8(M),H;W(N)(H*1),H;I	H,$5;AW	SIB;W	SIB,H;a8:K	H,H;Y	a9;A$-1,G;V	af;a9:B	64(E),H;D	F,N;j	H,N;w	ah;B	56(E),H;u$4,N;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty7(SB),H;j	Q,H;T	ag;B(F),H;A	M,G;k$-24;P	H;k$24
B	m+0(FP),H
I	40(H),$0;T	ac;A	E,G;B	H,E;V	af;aa:C	8(M),G;W(N)(G*1),G;I	G,$5;T	ab;A	M,G;v(N)(G*1),X0;AB	X0,X0;T	ae;JPS	ae;ab:A	M,J;B E,(f);A J,8a;P ·gcasmFwdFn13668(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	ad;ac:U	E,E
A E,r0+24(FP)
c
ad:B	32(G),F
A	l0+8(FP),J
R$8,J;K	E,E;A$2,H;A$3,M;z	M,H;A	H,(F)(J*1);B	G,E;U	G,G;V	af;ae:A$-1,G;af:R$32,80(E);A	G,E
A E,r0+24(FP)
c
ag:B	Q,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:V	ai

TEXT ·Fn11394(SB),$56-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	64(J),H;A	H,44a;A(H)(F*1),M;K	M,M;Y	a0;C	68(J),N;A(N)(F*1),N;A	N,Q;V	ah;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
C	4(J),H;A	H,40a;n$-33554433,(F)(H*1);B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11393(SB)
B	m+0(FP),E
I	40(E),$0;T	a1;B	32(E),F;A	44a,H;A(H)(F*1),H;K	H,H;Y	a2
A	l0+8(FP),M
C	68(M),N;A(N)(F*1),N;Af$28,H,H;R	N,H;A	H,32a;V	a5;a1:
c
a2:A	40a,H;AH$33554432,(F)(H*1)
A	l0+8(FP),J
C	96(J),H;A(H)(F*1),F;K	F,F;Y	a3;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13625(SB)
B	m+0(FP),F
I	40(F),$0;T	a1;a3:
c
a4:
A	l0+8(FP),M
A	G,N;a5:C	25(N),Q;A	Q,Q;W(F)(Q*1),Q;I	Q,$1;T	a6;C	4(N),Q;C	124(M),L;A	Q,Q;A(F)(Q*1),S;AI$4,S;R(F)(L*1),S;A	S,(F)(Q*1);a6:C	26(N),Q;A	Q,Q;W(F)(Q*1),Q;I	Q,$1;T	a7;C	8(N),Q;C	124(M),L;A	Q,Q;A(F)(Q*1),S;AI$4,S;R(F)(L*1),S;A	S,(F)(Q*1);a7:C	24(N),Q;A	Q,Q;W(Q)(F*1),Q;C-16(Q),L;I	L,$105;AK	a9;I	L,$32;AK	a8;I	L,$5;w	ad;C-22(Q),L;I	L,$25;w	ag;I	Q,$48;Y	ad;V	ac;a8:I	L,$97;AP	ag;C-114(Q),S;I	S,$1;w	ad;I	L,$100;AO	ag;V	ac;a9:I	L,$122;AK	aa;I	L,$107;AP	ad;C-124(Q),L;I	L,$13;w	ag;I	Q,$138;Y	ad;V	ac;aa:I	L,$132;AK	ab;I	L,$131;AP	ag;I	Q,$148;Y	ad;V	ac;ab:I	L,$137;AP	ag;I	Q,$154;Y	ad;ac:R$-180,Q;I	Q,$16;AS	ag;D	Q,G;A$1,Q;AI	G,Q;K$82433,Q;Y	ag;ad:C	27(N),G;A	G,G;W(G)(F*1),Q;AN$1,Q;y	ag;C	28(N),Q;I	Q,H;y	ag;C	52(N),Q;A	Q,Q;W(Q)(F*1),Q;I	Q,$43;T	ae;C	53(N),Q;A	Q,Q;W(F)(Q*1),Q;I	Q,$2;T	ag;C	32(N),Q;A	Q,Q;A(F)(Q*1),Q;C	12(N),L;A	L,L;A(F)(L*1),L;I	L,Q;T	ag;A$18,J;V	af;ae:I	Q,$44;T	ag;C	53(N),Q;A	Q,Q;W(F)(Q*1),Q;I	Q,$2;T	ag;C	32(N),Q;A	Q,Q;A(F)(Q*1),Q;C	12(N),L;A	L,L;A(F)(L*1),L;I	L,Q;T	ag;A$34,J;af:t	BL,(F)(G*1);ag:A	N,36a;A	N,J;B E,(f);A J,8a;P ·gcasmFwdFn13163(SB);A	36a,G;R$28,G
B	m+0(FP),E
B	32(E),F;A	32a,H;I	G,H;AG	a4;V	a2;ah:C	25(N),L;A	L,L;W(L)(F*1),L;I	L,$1;T	ai;C	4(N),L;A	L,L;A(L)(F*1),S;C	124(J),X;s(F)(X*1),S;Al$4,S;A	S,(F)(L*1);ai:C	26(N),L;A	L,L;W(L)(F*1),L;I	L,$1;T	aj;C	8(N),L;C	124(J),S;A	L,L;A(L)(F*1),X;s(F)(S*1),X;Al$4,X;A	X,(F)(L*1);aj:C	27(N),L;A	L,L;W(L)(F*1),S;n$15,S;t	R11B,(F)(L*1);R$28,N;Af$28,M,L;R	Q,L;I	N,L;AG	ah;V	a0

TEXT ·Fn11402(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;B	F,64a;C	8(M),H;A(F)(H*1),N;K	N,N;AV	a5;A	H,52a;A	N,44a;C	36(J),G;A(F)(G*1),G;A	G,36a;A	M,E;s	G,E;A$36,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E
A	l0+8(FP),G
C	40(G),F;A	44a,H;A	H,M;AI$5,H;B	64a,N;R(N)(F*1),H;C	12(H),F;A(N)(F*1),H;I	E,H;Y	a0;A	36a,F;V	bh;a0:C(E)(E*8),H;A	36a,Q;C(Q)(H*4),L;A	L,S;A(N)(S*1),S;I	S,M;Y	a2;C(Q)(H*4),H;C	4(H),H;A	H,H;A(N)(H*1),H;I	H,M;T	a1;A$28,E;V	a3;a1:A$32,E;V	a3;a2:A$24,E;a3:C(E)(L*1),H;A	H,H;A(H)(N*1),H;A	H,(N)(F*1);a4:
A	l2+16(FP),E
C	32(E),F;A$-1,(N)(F*1);A	52a,F;A$-1,(N)(F*1)
A	l1+12(FP),G
B	N,F
A	l0+8(FP),J
A	E,M;a5:A	M,H;A(F)(H*1),N;K	N,N;AV	ab;C	4(M),Q;A(F)(Q*1),Q;I	Q,N;T	a6;C	24(M),N;A(F)(N*1),N;C	28(M),Q;A	N,(F)(Q*1);V	az;a6:B	H,56a;A	N,48a;C	36(J),G;A(F)(G*1),G;A	G,32a;A	M,E;s	G,E;A$36,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E
A	l0+8(FP),G
C	40(G),F;A	48a,H;A	H,M;AI$5,H;B	64a,N;R(N)(F*1),H;C	12(H),F;A(N)(F*1),H;I	E,H;Y	a7;A	32a,F;V	b1;a7:C(E)(E*8),H;A	32a,Q;C(Q)(H*4),L;A	L,S;A(N)(S*1),S;I	S,M;Y	a9;C(Q)(H*4),H;C	4(H),H;A	H,H;A(N)(H*1),H;I	H,M;T	a8;A$28,E;V	aa;a8:A$32,E;V	aa;a9:A$24,E;aa:C(E)(L*1),H;A	H,H;A(H)(N*1),H;A	H,(N)(F*1);V	ay;ab:C	4(M),H;A(F)(H*1),N;K	N,N;AV	ag;A	H,52a;A	N,40a;C	36(J),G;A(F)(G*1),G;A	G,28a;A	M,E;s	G,E;A$36,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E
A	l0+8(FP),G
R$40,G;A	40a,F;A	F,H;AI$5,F;B	64a,M;R(M)(G*1),F;C	12(F),G;A(M)(G*1),F;I	E,F;Y	ac;A	28a,G;V	aj;ac:C(E)(E*8),E;A	28a,F;C(F)(E*4),J;A	J,N;A(M)(N*1),N;I	N,H;Y	ae;C(F)(E*4),E;C	4(E),E;A	E,E;A(M)(E*1),E;I	E,H;T	ad;A$28,E;V	af;ad:A$32,E;V	af;ae:A$24,E;af:R	J,E;A	E,E;A(E)(M*1),E;A	E,(M)(G*1);V	ah;ag:C	4(G),E;A$-1,(F)(E*1);C	24(G),E;A$0,(F)(E*1);C	8(G),E;B$-1,(F)(E*1)
c
ah:
A	l2+16(FP),E
R$28,E;A$-1,(M)(E*1);A	52a,E;A$-1,(M)(E*1)
A	l1+12(FP),G
B	M,F;V	ag;ai:A	J,F;aj:C(F)(F*8),F;C(G)(F*4),J;C	8(J),J;A	J,J;A(M)(J*1),J;C(G)(F*4),N;I	J,H;T	ak;C(G)(F*4),F;C	32(F),F;A	F,F;A(M)(F*1),J;I	E,J;Y	al;A	J,F;V	aj;ak:A	N,J;A(J)(M*1),J;I	J,H;T	at;C(G)(F*4),F;C	24(F),F;A	F,F;A(F)(M*1),J;I	E,J;T	ai;V	ap;al:C(E)(E*8),E;C(G)(E*4),J;A	J,N;A(M)(N*1),N;I	N,H;Y	an;C(G)(E*4),E;C	4(E),E;A	E,E;A(M)(E*1),E;I	E,H;T	am;A$28,E;V	ao;am:A$32,E;V	ao;an:A$24,E;ao:R	J,E;A	E,E;A(E)(M*1),E;A	E,(M)(F*1);V	ah;ap:C(E)(E*8),E;C(G)(E*4),J;A	J,N;A(M)(N*1),N;I	N,H;Y	ar;C(G)(E*4),E;C	4(E),E;A	E,E;A(M)(E*1),E;I	E,H;T	aq;A$28,E;V	as;aq:A$32,E;V	as;ar:A$24,E;as:R	J,E;A	E,E;A(E)(M*1),E;A	E,(M)(F*1);V	ah;at:C(G)(F*4),F;C	28(F),F;A	F,F;A(F)(M*1),J;I	E,J;Y	au;A	J,F;V	aj;au:C(E)(E*8),E;C(G)(E*4),J;A	J,N;A(M)(N*1),N;I	N,H;Y	aw;C(G)(E*4),E;C	4(E),E;A	E,E;A(M)(E*1),E;I	E,H;T	av;A$28,E;V	ax;av:A$32,E;V	ax;aw:A$24,E;ax:R	J,E;A	E,E;A(E)(M*1),E;A	E,(M)(F*1);V	ah;ay:
A	l1+12(FP),G
B	N,F
A	l0+8(FP),J
B	56a,H
A	l2+16(FP),M
az:C	24(M),N;A$-1,(F)(N*1);A$-1,(F)(H*1);V	ab;b0:A	Q,H;b1:C(H)(H*8),H;C(F)(H*4),Q;C	8(Q),Q;A	Q,Q;A(N)(Q*1),Q;C(F)(H*4),L;I	Q,M;T	b2;C(F)(H*4),H;C	32(H),H;A	H,H;A(N)(H*1),Q;I	E,Q;Y	b3;A	Q,H;V	b1;b2:A	L,Q;A(Q)(N*1),Q;I	Q,M;T	bb;C(F)(H*4),H;C	24(H),H;A	H,H;A(H)(N*1),Q;I	E,Q;T	b0;V	b7;b3:C(E)(E*8),Q;C(F)(Q*4),L;A	L,S;A(N)(S*1),S;I	S,M;Y	b5;C(F)(Q*4),F;C	4(F),F;A	F,F;A(N)(F*1),F;I	F,M;T	b4;A$28,E;V	b6;b4:A$32,E;V	b6;b5:A$24,E;b6:C(E)(L*1),F;A	F,F;A(F)(N*1),F;A	F,(N)(H*1);V	ay;b7:C(E)(E*8),Q;C(F)(Q*4),L;A	L,S;A(N)(S*1),S;I	S,M;Y	b9;C(F)(Q*4),F;C	4(F),F;A	F,F;A(N)(F*1),F;I	F,M;T	b8;A$28,E;V	ba;b8:A$32,E;V	ba;b9:A$24,E;ba:C(E)(L*1),F;A	F,F;A(F)(N*1),F;A	F,(N)(H*1);V	ay;bb:C(F)(H*4),H;C	28(H),H;A	H,H;A(H)(N*1),Q;I	E,Q;Y	bc;A	Q,H;V	b1;bc:C(E)(E*8),Q;C(F)(Q*4),L;A	L,S;A(N)(S*1),S;I	S,M;Y	be;C(F)(Q*4),F;C	4(F),F;A	F,F;A(N)(F*1),F;I	F,M;T	bd;A$28,E;V	bf;bd:A$32,E;V	bf;be:A$24,E;bf:C(E)(L*1),F;A	F,F;A(F)(N*1),F;A	F,(N)(H*1);V	ay;bg:A	Q,H;bh:C(H)(H*8),H;C(F)(H*4),Q;C	8(Q),Q;A	Q,Q;A(Q)(N*1),Q;C(F)(H*4),L;I	Q,M;T	bi;C(F)(H*4),H;C	32(H),H;A	H,H;A(N)(H*1),Q;I	E,Q;Y	bj;A	Q,H;V	bh;bi:A	L,Q;A(Q)(N*1),Q;I	Q,M;T	br;C(F)(H*4),H;C	24(H),H;A	H,H;A(H)(N*1),Q;I	E,Q;T	bg;V	bn;bj:C(E)(E*8),Q;C(F)(Q*4),L;A	L,S;A(N)(S*1),S;I	S,M;Y	bl;C(F)(Q*4),F;C	4(F),F;A	F,F;A(N)(F*1),F;I	F,M;T	bk;A$28,E;V	bm;bk:A$32,E;V	bm;bl:A$24,E;bm:C(E)(L*1),F;A	F,F;A(F)(N*1),F;A	F,(N)(H*1);V	a4;bn:C(E)(E*8),Q;C(F)(Q*4),L;A	L,S;A(N)(S*1),S;I	S,M;Y	bp;C(F)(Q*4),F;C	4(F),F;A	F,F;A(N)(F*1),F;I	F,M;T	bo;A$28,E;V	bq;bo:A$32,E;V	bq;bp:A$24,E;bq:C(E)(L*1),F;A	F,F;A(F)(N*1),F;A	F,(N)(H*1);V	a4;br:C(F)(H*4),H;C	28(H),H;A	H,H;A(H)(N*1),Q;I	E,Q;Y	bs;A	Q,H;V	bh;bs:C(E)(E*8),Q;C(F)(Q*4),L;A	L,S;A(N)(S*1),S;I	S,M;Y	bu;C(F)(Q*4),F;C	4(F),F;A	F,F;A(N)(F*1),F;I	F,M;T	bt;A$28,E;V	bv;bt:A$32,E;V	bv;bu:A$24,E;bv:C(E)(L*1),F;A	F,F;A(F)(N*1),F;A	F,(N)(H*1);V	a4

TEXT ·Fn11457(SB),$48-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	aa;a0:
B	E,m+0(FP)
B	32(E),H;C-32(N),M;A	M,80(E);B	·_consts+592(SB),M;A(M)(H*1),M;A	M,N;A(H)(N*1),N;K	N,N;Y	a1;R$220,M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a9;B	56(E),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;j	N,H;T	a8;B(F),G;k$-16;P	G;k$16
B	m+0(FP),G
I	40(G),$0;Y	a2;V	a5;a1:A	J,G;n$-2097152,J;A(J)(H*1),F;I	F,M;T	a4;C	8(M),F;R$-8,(H)(F*1);C	20(M),F;A(F)(H*1),N;I	G,N;Y	a3;A	G,J;A	N,(H)(J*1);C	16(M),J;C	4(G),M;C	4(G),Q;A	N,L;r$16,N;U	L,N;n$-16711936,N;AD$8,N;r$24,L;U	L,N;U	N,Q;U(H)(J*1),Q;A	Q,(H)(M*1);A	G,(H)(F*1);B	E,G;a2:R$32,80(G)
c
a3:A$9530259,J;B E,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;P Hp0(SB);V	a7;a4:A$9034478,J;B E,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;P Hp0(SB);V	a6;a5:
c
a6:V	a6;a7:V	a7;a8:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:V	aa

TEXT ·Fn11458(SB),$48-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	aa;a0:
B	E,m+0(FP)
B	32(E),H;C-32(N),M;A	M,80(E);B	·_consts+592(SB),M;A(M)(H*1),M;A	M,N;A(H)(N*1),N;K	N,N;Y	a1;R$220,M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a9;B	56(E),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;j	N,H;T	a8;B(F),G;k$-16;P	G;k$16
B	m+0(FP),G
I	40(G),$0;Y	a2;V	a5;a1:A	J,G;n$-2097152,J;A(J)(H*1),F;I	F,M;T	a4;C	8(M),F;R$-32,(H)(F*1);C	32(M),F;A(F)(H*1),N;I	G,N;Y	a3;A	G,J;A	N,(H)(J*1);C	16(M),J;C	28(G),M;C	28(G),Q;A	N,L;r$16,N;U	L,N;n$-16711936,N;AD$8,N;r$24,L;U	L,N;U	N,Q;U(H)(J*1),Q;A	Q,(H)(M*1);A	G,(H)(F*1);B	E,G;a2:R$32,80(G)
c
a3:A$9530259,J;B E,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;P Hp0(SB);V	a7;a4:A$9034478,J;B E,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;P Hp0(SB);V	a6;a5:
c
a6:V	a6;a7:V	a7;a8:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:V	aa

TEXT ·Fn11459(SB),$48-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	aa;a0:
B	E,m+0(FP)
B	32(E),H;C-32(N),M;A	M,80(E);B	·_consts+592(SB),M;A(M)(H*1),M;A	M,N;A(H)(N*1),N;K	N,N;Y	a1;R$220,M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a9;B	56(E),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;j	N,H;T	a8;B(F),G;k$-16;P	G;k$16
B	m+0(FP),G
I	40(G),$0;Y	a2;V	a5;a1:A	J,G;n$-2097152,J;A(J)(H*1),F;I	F,M;T	a4;C	8(M),F;R$-56,(H)(F*1);C	44(M),F;A(F)(H*1),N;I	G,N;Y	a3;A	G,J;A	N,(H)(J*1);C	16(M),J;C	52(G),M;C	52(G),Q;A	N,L;r$16,N;U	L,N;n$-16711936,N;AD$8,N;r$24,L;U	L,N;U	N,Q;U(H)(J*1),Q;A	Q,(H)(M*1);A	G,(H)(F*1);B	E,G;a2:R$32,80(G)
c
a3:A$9530259,J;B E,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;P Hp0(SB);V	a7;a4:A$9034478,J;B E,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;P Hp0(SB);V	a6;a5:
c
a6:V	a6;a7:V	a7;a8:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:V	aa

TEXT ·Fn11576(SB),$88-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),G;A	80(E),F;A	F,52a;C-16(F),N;A	N,56a;A	N,80(E);A	N,N;A	H,(G)(N*1);R$4,H;A(H)(G*1),H;R$-8,F;C	28(M),J;n$-8,J;K$64,H;A$262,H;A$6,M;z	M,H;A	H,(G)(F*1);B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a2;A	E,60a;B	32(G),N;C	16(E),Q
A	l2+16(FP),M
A	M,(N)(Q*1);C	8(E),Q;B$0,(N)(Q*1);A	E,Q;B	Q,64a;B$94489280513,L;B	L,(N)(Q*1);K	M,M;Y	a0;B	N,72a;C	20(E),J;B	G,E
A	l1+12(FP),G
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	60a,E
B	m+0(FP),G
A	l2+16(FP),M
B	72a,N;B	64a,Q;a0:C(E)(M*1),L;C	20(L),L;A	L,L;t$0,(N)(L*1)
A	l0+8(FP),L
A	L,L;A(L)(N*1),J;C	20(J),L;A(L)(N*1),L;R$24,L;l	L,N;D(N),N;B	64(G),L;j	L,N;w	a5;B	56(G),L;u$4,N;B(L)(N*1),S;B	8(L)(N*1),F;B	Ty8(SB),N;j	S,N;T	a4;B(F),N;A	56a,M;U	H,H;A	E,Q;B	G,E;A	Q,G;k$-24;P	N;k$24
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),G;A	60a,J;C	4(J),F;W(G)(F*1),F;AN$6,F;AG	a1;B	64a,F;A(F)(G*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;a1:A	56a,J;B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
c
a3:A	52a,E;A	E,80(G)
c
a4:B	S,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);a5:P	Tbnd(SB);AR	E,E

TEXT ·Fn11732(SB),$96-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),H;A(F)(H*1),H;I	H,$2;T	aa
A	G,l1+12(FP)
C	56(J),H;W(H)(F*1),H;C	48(J),N;I	H,$6;T	a0;A	N,H;A(H)(F*1),H;V	a2;a0:
A	J,l0+8(FP)
A	N,76a;A	N,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	ac;K	E,E;T	a1;A$1,E;A	76a,G;V	a9;a1:B	32(F),H
A	l1+12(FP),G
A	l0+8(FP),J
B	H,F;A	E,H
B	m+0(FP),E
a2:C	72(J),N;W(N)(F*1),N;R$64,J;I	N,$6;T	a3;A	J,N;A(F)(N*1),N;V	a4;a3:A	J,68a;A	H,72a;A$2,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	ac;K	E,E;Y	a8;B	32(F),H
A	l1+12(FP),G
B	H,F;A	E,N
B	m+0(FP),E
A	72a,H;a4:C	20(H),J;R$16,H;C	20(N),Q;R$16,N;A(H)(F*1),H;A(N)(F*1),M;I	Q,J;T	a5;U	E,E;V	a7;a5:A	H,84a;A	M,80a;I	M,H;A	M,F;Au	H,F;A	Q,G;A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);D 24a,E;K	E,E;T	a6;A	80a,G;A	84a,F;I	G,F;SETHI	CL;Aq	DL;W	CL,G;W	DL,E;s	G,E;a6:
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
a7:C	8(G),J;A$4,(F)(J*1);A	G,G;D	E,E;B	E,(F)(G*1)
c
a8:A$2,E;A	68a,G;a9:A$9,J;A$4,H;V	ab;aa:A$2,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	ac;B	E,F;A$1,J;U	E,E;U	H,H;U	G,G;ab:U	M,M;A	G,N;A	E,G;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	ac
c
ac:
c

TEXT ·Fn11734(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),H;A(F)(H*1),H;I	H,$2;T	a9
A	G,l1+12(FP)
C	56(J),H;W(H)(F*1),H;C	48(J),M;I	H,$6;T	a0;A	M,H;A(H)(F*1),H;V	a1;a0:
A	J,l0+8(FP)
A	M,76a;A	M,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	ab;K	E,E;Y	a7;B	32(F),H
A	l1+12(FP),G
A	l0+8(FP),J
B	H,F;A	E,H
B	m+0(FP),E
a1:C	72(J),M;W(M)(F*1),M;R$64,J;I	M,$6;T	a2;A	J,E;A(F)(E*1),E;V	a3;a2:A	J,68a;A	H,72a;A$2,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	ab;K	E,E;Y	a6;B	32(F),F
A	l1+12(FP),G
A	72a,H;a3:C	20(H),J;R$16,H;C	20(E),M;R$16,E;A(H)(F*1),H;A(E)(F*1),E;I	M,J;Y	a5;I	E,H;A	E,N;Au	H,E;K	E,E;Y	a4;V	af;a4:I	N,H;V	ad;a5:U	E,E;V	ac;a6:A$2,E;A	68a,G;V	a8;a7:A$1,E;A	76a,G;a8:A$9,J;A$4,H;V	aa;a9:A$2,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	ab;B	E,F;A$1,J;U	E,E;U	H,H;U	G,G;aa:U	M,M;A	G,N;A	E,G;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	ab
c
ab:
c
ac:C	8(G),J;A$4,(F)(J*1);A	G,G;D	E,E;B	E,(F)(G*1)
c
ad:SETHI	BL;Aq	SIB;W	BL,J;W	SIB,E;s	J,E;V	ac;ae:AJ	E;AA	J;AA	M;af:A	J,Q;W(Q)(F*1),Q;B	·_consts+352(SB),L;R	L,Q;W(Q)(F*1),Q;A	M,S;W(S)(F*1),S;R	S,L;W(L)(F*1),L;I	L,Q;T	ag;I	E,$1;T	ae;I	N,H;V	ad;ag:s	L,Q;A	Q,E;V	ac

TEXT ·Fn11779(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,56a;C-16(M),H;A	H,80(E);C	28(J),N;A(N)(F*1),J;A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$8685424,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;I	E,$-1;Y	a7;B	32(F),H;A	56a,M;R$-4,M;A(H)(M*1),M;A(M)(H*1),M;R$16,M;l	M,H;D(H),G;B	F,E;A$28094152,J;B E,(f);A J,8a;B G,16a;P ·gcasmFwdFn13327(SB);D 24a,E
B	m+0(FP),F
B	32(F),H;K	E,E;T	a0;U	G,G;V	a1;a0:A	E,G;A(G)(H*1),G;R$8,G;A(G)(H*1),G;a1:K	G,G;T	a2;B	·_consts+336(SB),E;A(E)(H*1),E;R$44,E;A(E)(H*1),E;A$6,G;V	a6;a2:A	G,60a;B	F,E;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,68a;C	28(E),J;n$-8,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
c
a4:B	32(G),F;C	16(E),H;A	68a,M;A	M,(F)(H*1);C	8(E),H;B$0,(F)(H*1);A	E,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a5;A	E,64a;B	F,72a;C	20(E),J;B	G,E;A	60a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	64a,E
B	m+0(FP),G
B	72a,F;A	68a,M;a5:C(E)(M*1),J;C	20(J),J;A	J,J;t$0,(F)(J*1);B	F,H;B	G,F;A$262,G;a6:
A	l1+12(FP),J
C	8(J),M;A	G,(H)(M*1);A	J,G;A	E,(H)(G*1);a7:A	56a,E;A	E,80(F)
c

TEXT ·Fn11782(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,56a;C-16(M),H;A	H,80(E);C-1(M),N;A	N,68a;t$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;A	H,N;C-1(M),Q;A	Q,(F)(N*1);A$9136266,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;I	E,$-1;Y	a3;B	F,E;B E,(f);P ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),F
A	l1+12(FP),J
C	8(J),H;A$775,(F)(H*1);A	J,H;A	E,(F)(H*1);A	68a,H;W(H)(F*1),H;I	H,$1;Y	a1;B	·_consts+664(SB),H;A(H)(F*1),H;K	H,H;Y	a0;B	·_consts+672(SB),M;A(M)(F*1),M;AI$5,H;V	a5;a0:B	G,F;V	a3;a1:B	G,E;A$8672,G;A	J,M;A$28093036,J;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13523(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:A	56a,E;A	E,80(F)
c
a4:R$-32,H;R$32,M;a5:C	8(M),N;A	N,N;W(F)(N*1),N;K	N,N;Y	a6;A	M,64a;A	H,60a;A	M,H;A(F)(H*1),H;R$20,H;A(H)(F*1),F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11571(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),F;B	E,G
A	l1+12(FP),J
A	60a,H;A	64a,M;a6:I	H,$32;T	a4;B	G,F;V	a3

TEXT ·Fn11809(SB),$48-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	204(J),H;A(H)(F*1),N;K	N,N;Y	a2;B	·_consts+680(SB),N;A(F)(N*1),N;B	·_consts+688(SB),Q;A	N,(F)(Q*1);B	·_consts+688(SB),N;A(F)(N*1),N;B	·_consts+696(SB),Q;A(Q)(F*1),Q;A(H)(F*1),H;I	Q,N;T	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,36a;A$28090392,J;B E,(f);A J,8a;P ·gcasmFwdFn13218(SB)
B	m+0(FP),G
I	40(G),$0;T	a1;B	32(G),F;B	·_consts+688(SB),G;A(F)(G*1),N
A	l1+12(FP),G
A	l0+8(FP),J
A	36a,H
A	l2+16(FP),M
a0:C	8(N),Q;A$776,(F)(Q*1);A	N,N;A	H,(F)(N*1);B	·_consts+688(SB),H;R$16,(F)(H*1);B	·_consts+680(SB),H;A(F)(H*1),H;A	G,G;A	H,(F)(G*1);B	·_consts+688(SB),G;A(F)(G*1),G;s	H,G;Al$4,G;V	a3;a1:U	E,E
A E,r0+24(FP)
c
a2:A	G,H;A$0,(F)(H*1);U	G,G;a3:A	M,H;A	G,(F)(H*1);C	48(J),G;W(G)(F*1),G;I	G,$2;Y	a4;U	G,G;V	a6;a4:C	54(J),G;W(G)(F*1),G;AN$7,G;y	a5;U	G,G;V	a6;a5:C	120(J),G;A(G)(F*1),G;AN$0,G;y	a6;B	·_consts+168(SB),J;A(J)(F*1),J;R	G,J;A	J,J;A(J)(F*1),G;a6:A	G,E
A E,r0+24(FP)
c

TEXT ·Fn11994(SB),$56-12
O
B m+0(FP),E
D l0+8(FP),J
AM	AL,(E);K	J,J;Y	a1;B	32(E),F;C	8(J),H;W(F)(H*1),H;I	H,$8;T	a1
A	J,l0+8(FP)
A	J,H;A(F)(H*1),H;C	16(H),N;A(F)(N*1),N;K	N,N;Y	a4;B	·_consts+704(SB),Q;A(Q)(F*1),Q;I	Q,N;Y	a5;C	16(Q),L;W(F)(L*1),L;AN$0,L;y	a6;C	312(N),L;A(L)(F*1),L;K	L,L;Y	a0;R$328,N;A(N)(F*1),N;AJ	L;V	a9;a0:U	L,L;V	a7;a1:A$16,J;A$8715551,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;T	a2;P Hp0(SB);V	a3;a2:
c
a3:V	a3;a4:U	J,J;A$8950598,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),E
I	40(E),$0;T	a2
A	l0+8(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;T	a2
c
a5:A	H,J;B E,(f);A J,8a;P ·gcasmFwdFn11965(SB)
B	m+0(FP),G
I	40(G),$0;T	a2
c
a6:R$8,N;A(F)(N*1),N;I	N,Q;AW	R10B;W	R10B,L;Y	a7;K	N,N;T	a6;a7:K	L,L;Y	a4;V	a5;a8:R$4,N;AJ	L;a9:A	N,S;A(F)(S*1),S;I	S,Q;AW	R11B;W	R11B,S;Y	aa;K	L,L;T	a8;A	S,L;V	a7;aa:A	S,L;V	a7

TEXT ·Fn12059(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;C-32(H),M;A	M,80(E);B	·_consts+392(SB),N;A(F)(N*1),N;K	N,N;T	al
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,64a;A	M,72a;C	24(J),G;B(F)(G*1),G;C-16(H),M;B	G,(F)(M*1);C-16(H),J;B E,(f);A J,8a;P ·gcasmFwdFn11835(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	am;B	32(G),F
A	l1+12(FP),N
C	8(N),Q;W(Q)(F*1),Q;I	Q,$10;T	a0;A	N,N;A(N)(F*1),N;C	16(N),L;W(L)(F*1),Q;R$8,N;a0:A	E,68a;W	R9B,Q;R$-2,Q;D	Q,Q;j	Q,$17;AS	ag;AF ·Fn12059_jt179(SB),J;V(J)(Q*8);g$0x0F;g$0x1F;g$0x80;AC$0xEF727FFC;g$0x0F;g$0x1F;g$0x80;AC$0x108D8003;V a1;g$0x0F;g$0x1F;g$0x80;AC$0xE15F84DC;g$0x0F;g$0x1F;g$0x80;AC$0x1EA07B23;V a2;g$0x0F;g$0x1F;g$0x80;AC$0xE15F8329;g$0x0F;g$0x1F;g$0x80;AC$0x1EA07CD6;V a3;g$0x0F;g$0x1F;g$0x80;AC$0xE161BE19;g$0x0F;g$0x1F;g$0x80;AC$0x1E9E41E6;V a4;g$0x0F;g$0x1F;g$0x80;AC$0xE164E021;g$0x0F;g$0x1F;g$0x80;AC$0x1E9B1FDE;V a5;g$0x0F;g$0x1F;g$0x80;AC$0xE164D0D6;g$0x0F;g$0x1F;g$0x80;AC$0x1E9B2F29;V a6;g$0x0F;g$0x1F;g$0x80;AC$0xE167EF78;g$0x0F;g$0x1F;g$0x80;AC$0x1E981087;V a7;g$0x0F;g$0x1F;g$0x80;AC$0xE1597FAB;g$0x0F;g$0x1F;g$0x80;AC$0x1EA68054;V a8;g$0x0F;g$0x1F;g$0x80;AC$0xE6A3E1DB;g$0x0F;g$0x1F;g$0x80;AC$0x195C1E24;V ad;g$0x0F;g$0x1F;g$0x80;AC$0xE15C721F;g$0x0F;g$0x1F;g$0x80;AC$0x1EA38DE0;V a9;g$0x0F;g$0x1F;g$0x80;AC$0xE1480087;g$0x0F;g$0x1F;g$0x80;AC$0x1EB7FF78;V aa;g$0x0F;g$0x1F;g$0x80;AC$0xE14B185D;g$0x0F;g$0x1F;g$0x80;AC$0x1EB4E7A2;V ab;g$0x0F;g$0x1F;g$0x80;AC$0xE14B0C78;g$0x0F;g$0x1F;g$0x80;AC$0x1EB4F387;V ac;g$0x0F;g$0x1F;g$0x80;AC$0xE6A0D5EA;g$0x0F;g$0x1F;g$0x80;AC$0x195F2A15;V ae;g$0x0F;g$0x1F;g$0x80;AC$0xE69DB22F;g$0x0F;g$0x1F;g$0x80;AC$0x19624DD0;V af;a1:A$8905609,J;V	ah;a2:A$8879606,J;V	ah;a3:A$8482294,J;V	ah;a4:A$8524692,J;V	ah;a5:A$8850815,J;V	ah;a6:A$8423666,J;V	ah;a7:A	N,N;A(N)(F*1),N;R$16,N;A(N)(F*1),N;R$4,N;A(N)(F*1),N;R$20,N;A	N,J;V	ah;a8:A$8987399,J;V	ah;a9:A$8952984,J;V	ah;aa:A$8952703,J;V	ah;ab:A$9017202,J;V	ah;ac:A$9023364,J;V	ah;ad:P Hp0(SB);V	an;ae:A$8787396,J;V	ah;af:A$8524527,J;V	ah;ag:A$8793884,J;ah:A	J,76a
A	l0+8(FP),N
C	20(N),Q;A(Q)(F*1),Q;R$4,Q;R$8,N;A(N)(F*1),J;A	64a,M;C-4(M),N;R$-8,M;A(Q)(F*1),F;A	F,60a;B	G,E;A	N,G;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11837(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	am;B	32(E),F;A	72a,G;A	G,H;A	76a,M;A	M,(F)(H*1);A	64a,H;C-28(H),M;A	60a,N;A	N,(F)(M*1);C-20(H),M;A	68a,N;A	N,(F)(M*1);C-8(H),M;A(M)(F*1),M;R$-24,H;A	M,(F)(H*1);A$9203525,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13878(SB)
B	m+0(FP),E
I	40(E),$0;T	am;B	32(E),G;A	68a,J;C	4(J),F;A(F)(G*1),F;AN$6,F;y	ai;A	64a,H;V	al;ai:A	J,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Y	aj;A	64a,H;V	al;aj:AN$7,F;y	ak;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	64a,H;V	al;ak:B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;T	am;B	G,E;A	64a,H;al:A	H,80(E)
c
am:
c
an:V	an

TEXT ·Fn12078(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),M;C-32(M),F;B	32(E),H;A	F,80(E);K	J,J;T	a0;U	N,N;V	a3;a0:K	G,G;T	a1;U	N,N;V	a3;a1:C	20(J),N;A(H)(N*1),N;I	N,G;y	a2;U	N,N;V	a3;a2:C	28(J),N;C(G)(G*4),Q;AI$2,Q;R(H)(N*1),Q;C-20(Q),N;A	N,N;A(H)(N*1),N;R$20,N;a3:
B	E,m+0(FP)
C	12(J),Q;A(Q)(H*1),Q;K	Q,Q;Y	a4;R$4,Q;A(Q)(H*1),Q;R$20,Q;A$9362338,L;V	a5;a4:A$9844351,L;A$9844351,Q;a5:A	M,52a;A	F,60a;A	Q,56a;C	8(J),S;A(S)(H*1),S;C-8(M),X;A	X,X;C-12(M),Z;A	Z,Z;C-16(M),d;A	d,d;C-20(M),J;C-24(M),E;R$-28,M;A	F,F;B	F,64a;K	N,N;A$9844351,F;A$9560404,Q;z	Q,F;A	F,(H)(X*1);A$9844351,F;z	N,F;A	F,(H)(Z*1);A$9844351,F;A$9582593,N;z	N,F;A	F,(H)(d*1);A	G,(H)(J*1);A	S,(H)(E*1);A	L,(H)(M*1);B	64a,F;A	56a,N;A	N,(H)(F*1)
B	m+0(FP),E
A$2,J;A$8758191,G;A	60a,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6
c
a6:A	52a,E;A	E,80(F)
c

TEXT ·Fn12116(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	J,N;B	N,64a;A	G,(F)(N*1);C	8(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a0
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
B	64a,N;A$28089048,M;a0:A	M,60a;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A$28089048,H;a1:A	H,56a;C	12(G),N;A(N)(F*1),F;R	F,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13656(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
C	25(F),H;W(H)(G*1),H;K$6,H;Y	a2;A	60a,H;C	9(H),M;W(M)(G*1),M;K	M,M;Y	a2;A	H,H;A(H)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
a2:R$26,F;W(F)(G*1),F;K$6,F;Y	a3;A	56a,F;C	9(F),H;W(G)(H*1),H;K	H,H;Y	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a3;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),G;a3:B	64a,F;A(G)(F*1),E;R$28,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn12122(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	J,N;B	N,64a;A	G,(F)(N*1);C	8(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a0
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
B	64a,N;A$28089048,M;a0:A	M,60a;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A$28089048,H;a1:A	H,56a;C	12(G),N;A(N)(F*1),F;R	F,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13660(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
C	25(F),H;W(H)(G*1),H;K$6,H;Y	a2;A	60a,H;C	9(H),M;W(M)(G*1),M;K	M,M;Y	a2;A	H,H;A(H)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
a2:R$26,F;W(F)(G*1),F;K$6,F;Y	a3;A	56a,F;C	9(F),H;W(G)(H*1),H;K	H,H;Y	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a3;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),G;a3:B	64a,F;A(G)(F*1),E;R$28,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn12127(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	J,N;B	N,64a;A	G,(F)(N*1);C	8(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a0
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
B	64a,N;A$28089048,M;a0:A	M,60a;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A$28089048,H;a1:A	H,56a;C	12(G),N;A(N)(F*1),F;R	F,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13661(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
C	25(F),H;W(H)(G*1),H;K$6,H;Y	a2;A	60a,H;C	9(H),M;W(M)(G*1),M;K	M,M;Y	a2;A	H,H;A(H)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
a2:R$26,F;W(F)(G*1),F;K$6,F;Y	a3;A	56a,F;C	9(F),H;W(G)(H*1),H;K	H,H;Y	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a3;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),G;a3:B	64a,F;A(G)(F*1),E;R$28,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn12140(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	J,N;B	N,64a;A	G,(F)(N*1);C	8(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a0
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
B	64a,N;A$28089048,M;a0:A	M,60a;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A$28089048,H;a1:A	H,56a;C	12(G),N;A(N)(F*1),F;R	F,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13666(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
C	25(F),H;W(H)(G*1),H;K$6,H;Y	a2;A	60a,H;C	9(H),M;W(M)(G*1),M;K	M,M;Y	a2;A	H,H;A(H)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
a2:R$26,F;W(F)(G*1),F;K$6,F;Y	a3;A	56a,F;C	9(F),H;W(G)(H*1),H;K	H,H;Y	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a3;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),G;a3:B	64a,F;A(G)(F*1),E;R$28,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn12146(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	J,N;B	N,64a;A	G,(F)(N*1);C	8(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a0
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
B	64a,N;A$28089048,M;a0:A	M,60a;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A$28089048,H;a1:A	H,56a;C	12(G),N;A(N)(F*1),F;R	F,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13675(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
C	25(F),H;W(H)(G*1),H;K$6,H;Y	a2;A	60a,H;C	9(H),M;W(M)(G*1),M;K	M,M;Y	a2;A	H,H;A(H)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
a2:R$26,F;W(F)(G*1),F;K$6,F;Y	a3;A	56a,F;C	9(F),H;W(G)(H*1),H;K	H,H;Y	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a3;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),G;a3:B	64a,F;A(G)(F*1),E;R$28,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn12151(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	J,N;B	N,64a;A	G,(F)(N*1);C	8(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a0
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
B	64a,N;A$28089048,M;a0:A	M,60a;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A$28089048,H;a1:A	H,56a;C	12(G),N;A(N)(F*1),F;R	F,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13676(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
C	25(F),H;W(H)(G*1),H;K$6,H;Y	a2;A	60a,H;C	9(H),M;W(M)(G*1),M;K	M,M;Y	a2;A	H,H;A(H)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
a2:R$26,F;W(F)(G*1),F;K$6,F;Y	a3;A	56a,F;C	9(F),H;W(G)(H*1),H;K	H,H;Y	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a3;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),G;a3:B	64a,F;A(G)(F*1),E;R$28,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn12164(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	J,N;B	N,64a;A	G,(F)(N*1);C	8(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a0
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
B	64a,N;A$28089048,M;a0:A	M,60a;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A$28089048,H;a1:A	H,56a;C	12(G),N;A(N)(F*1),F;R	F,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13672(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
C	25(F),H;W(H)(G*1),H;K$6,H;Y	a2;A	60a,H;C	9(H),M;W(M)(G*1),M;K	M,M;Y	a2;A	H,H;A(H)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
a2:R$26,F;W(F)(G*1),F;K$6,F;Y	a3;A	56a,F;C	9(F),H;W(G)(H*1),H;K	H,H;Y	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a3;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),G;a3:B	64a,F;A(G)(F*1),E;R$28,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn12168(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	J,N;B	N,64a;A	G,(F)(N*1);C	8(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a0
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
B	64a,N;A$28089048,M;a0:A	M,60a;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A$28089048,H;a1:A	H,56a;C	12(G),N;A(N)(F*1),F;R	F,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13673(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
C	25(F),H;W(H)(G*1),H;K$6,H;Y	a2;A	60a,H;C	9(H),M;W(M)(G*1),M;K	M,M;Y	a2;A	H,H;A(H)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
a2:R$26,F;W(F)(G*1),F;K$6,F;Y	a3;A	56a,F;C	9(F),H;W(G)(H*1),H;K	H,H;Y	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a3;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),G;a3:B	64a,F;A(G)(F*1),E;R$28,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn12172(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	J,N;B	N,64a;A	G,(F)(N*1);C	8(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a0
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
B	64a,N;A$28089048,M;a0:A	M,60a;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;B E,(f);A J,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A$28089048,H;a1:A	H,56a;C	12(G),N;A(N)(F*1),F;R	F,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13674(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
C	25(F),H;W(H)(G*1),H;K$6,H;Y	a2;A	60a,H;C	9(H),M;W(M)(G*1),M;K	M,M;Y	a2;A	H,H;A(H)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(H)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l1+12(FP),F
a2:R$26,F;W(F)(G*1),F;K$6,F;Y	a3;A	56a,F;C	9(F),H;W(G)(H*1),H;K	H,H;Y	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a3;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),G;a3:B	64a,F;A(G)(F*1),E;R$28,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn12378(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,Q;A	G,(F)(Q*1);C	4(G),L;A(L)(F*1),S;C(S)(J*1),X;C	8(X),X;A	X,X;W(X)(F*1),X;R	J,S;I	X,$12;T	a0;A	S,X;A(X)(F*1),S;a0:B	Q,72a;A	L,68a;C	8(G),X;C	32(G),Z;A	Z,64a;A(Z)(F*1),d;C(d)(J*1),H;C	8(H),H;A	H,H;W(H)(F*1),H;A(X)(F*1),X;R	J,d;I	H,$12;T	a1;A	d,H;A(H)(F*1),d;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	d,M;A	G,H;A	J,N;A	S,J;A	X,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12379(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),G;A	68a,F;A(F)(G*1),F
A	l0+8(FP),H
C(F)(H*1),M;C	9(M),M;A	M,M;W(M)(G*1),M;R	H,F;K	M,M;Y	a2;A	F,F;A(F)(G*1),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;T	a2;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),G
A	l0+8(FP),H
a2:A	64a,F;A(G)(F*1),F;C(F)(H*1),M;C	9(M),M;A	M,M;W(G)(M*1),M;R	H,F;K	M,M;Y	a5;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a5;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:U	E,E
A E,r0+16(FP)
c
a4:B	32(G),G;a5:B	72a,F;A(G)(F*1),E;R$56,E
A E,r0+16(FP)
c

TEXT ·Fn1281(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),M;A	96(E),F;A	M,H;s	F,H;I	H,$65536;AO	a0;P Hp0(SB);V	a8;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,60a;B	32(E),F;C-16(M),H;A	H,80(E);C	28(J),N;A(N)(F*1),J;B	·_consts+88(SB),N;A(N)(F*1),N;C-12(M),Q;A	N,(F)(Q*1);A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$9242667,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;I	E,$-1;Y	a5;B	32(F),N;A	60a,Q;C-4(Q),L;A(N)(L*1),L;A(L)(N*1),L;R$-8,L;A	L,L;A(L)(N*1),J;K	J,J;Y	a3;C	8(J),L;A(L)(N*1),L;R$-2,L;I	L,$3;y	a2;C	44(J),H;A(H)(N*1),H;R$40,H;l	N,H;D(H),H;B	64(F),M;j	M,H;w	a7;B	56(F),M;u$4,H;B(M)(H*1),E;B	8(M)(H*1),H;B	Ty2(SB),M;j	E,M;T	a6;B(H),G;B	F,E;B	H,F;k$-32;P	G;k$32
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),F;K	E,E;T	a1
A	l1+12(FP),E
R$8,E;A$3,(F)(E*1);B	G,F;V	a5;a1:
A	l1+12(FP),E
R$8,E;A$2,(F)(E*1);B	G,F;V	a5;a2:B	F,E;U	J,J;A$2,G;A$8907307,M;A	J,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),E
A	l1+12(FP),G
R$8,G;A$2,(E)(G*1);V	a5;a3:B	F,E;U	J,J;A$9049024,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
c
a5:A	60a,E;A	E,80(F)
c
a6:B	M,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:V	a8

TEXT ·Fn12951(SB),$56-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,H;A	G,(F)(H*1);C	4(G),H;A(H)(F*1),H;C	8(H),M;W(F)(M*1),N;I	N,$2;AG	a3;A	H,N;A(N)(F*1),N;R$4,H;A(H)(F*1),H;C	12(G),Q;A(Q)(F*1),Q;C(J)(Q*1),L;A(M)(F*1),M;C(J)(Q*1),S;C	8(S),S;A	S,S;A	M,(F)(S*1);C(J)(Q*1),Q;C	4(Q),Q;A	Q,Q;A	H,(F)(Q*1);A	L,H;A	N,(F)(H*1);K$65280,M;Y	a0;A	N,H;AA(F)(H*1);a0:
B	E,m+0(FP)
B	·_consts+712(SB),H;A(F)(H*1),M;C-1(M),N;A	N,(F)(H*1);C	8(G),H;A(H)(F*1),G;I	M,$1;T	a1
A	J,l0+8(FP)
A	G,44a;B	·_consts+712(SB),G;A$65536,(F)(G*1);B	120(E),G;B	128(E),F;B	712(G),G;B	E,J;B	F,E;k$-24;P	G;k$24
B	m+0(FP),E
B	32(E),F;A	44a,G
A	l0+8(FP),J
a1:l	·_consts+720(SB),F;W(F),F;I	F,$1;T	a4;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn12112(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a2;U	E,E
A E,r0+16(FP)
c
a2:
A E,r0+16(FP)
c
a3:R$28,G;a4:A	G,E
A E,r0+16(FP)
c

TEXT ·Fn1303(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;K	J,J;T	a0;U	H,H;V	a2;a0:A	J,H;A(H)(F*1),H;K	H,H;T	a1;U	H,H;V	a2;a1:A	H,H;A(H)(F*1),H;a2:
B	E,m+0(FP)
K	H,H;Y	a6
A	G,l1+12(FP)
C	4(J),M;A(M)(F*1),M;K	M,M;Y	a3;R$24,M;W(F)(M*1),M;I	M,$2;Y	a5;a3:C	8(H),G;A(G)(F*1),J;A	J,52a;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;n$-8,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;B	32(G),F;C	16(E),H;A	60a,M;A	M,(F)(H*1);C	8(E),H;B$0,(F)(H*1);A	E,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a4;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	56a,E;B	64a,F;A	60a,M;a4:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	E,(F)(G*1);C(E)(M*1),G;C	20(G),G;A	G,G;t$0,(F)(G*1);U	E,E
A E,r0+16(FP)
c
a5:A	H,J;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn1589(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),G
A	l1+12(FP),F
A	F,J;A	E,(G)(J*1);C	4(E),J;A(J)(G*1),J;R$8,F;K$64,J;A$262,J;A$6,H;z	H,J;A	J,(G)(F*1);U	E,E
A E,r0+16(FP)
c
a6:A$11,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+16(FP)
c
a8:A$-1,E
A E,r0+16(FP)
c

TEXT ·Fn131(SB),$72-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(J),H;W(H)(F*1),H;I	H,$8;T	a6;C	8(G),H;W(H)(F*1),H;I	H,$8;T	a6;A	J,H;A(H)(F*1),H;C	20(H),N;A(N)(F*1),N;R$96,N;A(N)(F*1),N;A	G,Q;A(Q)(F*1),Q;C	20(Q),L;A(L)(F*1),L;R$96,L;A(L)(F*1),L;I	L,N;T	a6;R$-8,H;A	H,H;A(H)(F*1),J;K	J,J;Y	a5;C-8(Q),N;A	N,N;A(N)(F*1),Q;K	Q,Q;Y	a5;B	H,56a;B	N,48a;C	204(J),M;A(M)(F*1),M;K	M,M;T	a0;C	64(J),H;A(H)(F*1),G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn387(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),F;B	48a,H;A(H)(F*1),Q;B	56a,H;B	48a,N;a0:C	204(Q),M;A(F)(M*1),M;K	M,M;T	a1;C	64(Q),H;A(F)(H*1),G;A	Q,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn387(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),F;B	48a,G;A(G)(F*1),Q;B	56a,H;a1:A(F)(H*1),G;C	176(G),J;B(J)(F*1),J;C	176(Q),H;B(H)(F*1),H;j	H,J;T	a3;R$48,G;B(G)(F*1),G;C	48(Q),J;B(J)(F*1),F;j	F,G;T	a2;U	G,G;V	a4;a2:A$1,G;A$-1,F;Aa	F,G;V	a4;a3:A$1,G;A$-1,F;Aa	F,G;a4:A	G,E
A E,r0+16(FP)
c
a5:B	·_consts(SB),H;A(H)(F*1),J;A$8522176,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;A$1,E
A E,r0+16(FP)
c
a6:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13586(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+16(FP)
c
a8:
A E,r0+16(FP)
c

TEXT ·Fn1375(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,H;A(H)(F*1),H;K	H,H;Y	a0
A	J,l0+8(FP)
R$20,G;AA(F)(G*1);C	8(H),G;A(G)(F*1),J;A	J,52a;B E,(f);A J,8a;P ·gcasmFwdFn446(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a1;B	32(E),F;A	52a,G;R$4,G
A	l1+12(FP),H
A	H,(F)(G*1);A	H,G
A	l0+8(FP),J
a0:C	4(J),H;A(F)(H*1),H;I	H,$1;T	a2;C	44(J),H;A(H)(F*1),H;K	H,H;T	a3;V	a2;a1:
c
a2:
c
a3:A	H,60a;A	H,M;A(F)(M*1),M;K	M,M;Y	a4;R$20,G;AA(F)(G*1);C	8(M),G;A(F)(G*1),J;A	J,48a;B E,(f);A J,8a;P ·gcasmFwdFn446(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a1;B	32(E),F;A	48a,G;R$4,G
A	l1+12(FP),H
A	H,(F)(G*1);A	H,G;A	60a,H;a4:C	12(H),M;A(M)(F*1),M;K	M,M;T	a6;a5:R$24,H;A(F)(H*1),H;K	H,H;T	a3;V	a2;a6:A	M,N;A(F)(N*1),N;K	N,N;Y	a7;A	M,56a;R$20,G;AA(F)(G*1);C	8(N),G;A(F)(G*1),J;A	J,44a;B E,(f);A J,8a;P ·gcasmFwdFn446(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a1;B	32(E),F;A	44a,G;R$4,G
A	l1+12(FP),H
A	H,(F)(G*1);A	H,G;A	60a,H;A	56a,M;a7:R$24,M;A(F)(M*1),M;K	M,M;T	a6;V	a5

TEXT ·Fn13821(SB),$56-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;B	·_consts+680(SB),H;A(F)(H*1),H;B	·_consts+688(SB),N;A	H,(F)(N*1);C-36(J),H;A	H,H;A(H)(F*1),H;K	H,H;Y	a0
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
C-40(J),N;A	N,N;A(N)(F*1),N;AI$5,H;V	a2;a0:B	·_consts+680(SB),J;A(F)(J*1),J;A	G,G;A	J,(F)(G*1);B	·_consts+688(SB),G;A(F)(G*1),G;A	M,H;s	J,G;Al$4,G;A	G,(F)(H*1);U	E,E
A E,r0+24(FP)
c
a1:R$-32,H;R$32,N;a2:C	8(N),Q;A	Q,Q;W(Q)(F*1),L;K	L,L;Y	a4;C	9(N),L;A	L,L;W(L)(F*1),L;K	L,L;Y	a4;B	·_consts+688(SB),L;A(F)(L*1),L;B	·_consts+696(SB),S;A(F)(S*1),S;I	S,L;T	a3;A	N,36a;B	Q,40a;A	H,32a;A$28090392,J;B E,(f);A J,8a;P ·gcasmFwdFn13218(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),F;B	·_consts+688(SB),G;A(F)(G*1),L
A	l1+12(FP),G
A	32a,H
A	l2+16(FP),M
A	36a,N;B	40a,Q;a3:A	N,S;B(F)(S*1),S;A(F)(Q*1),Q;C	8(L),X;A	Q,(F)(X*1);A	L,Q;B	S,(F)(Q*1);B	·_consts+688(SB),Q;R$16,(F)(Q*1);a4:I	H,$32;T	a1;V	a0;a5:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn14018(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),F;C-512(F),H;B	32(E),N;A	H,80(E);K	J,J;AV	a2;B	·_consts+728(SB),Q;A(Q)(N*1),Q;I	Q,J;AP	a2;B	·_consts+736(SB),Q;A(Q)(N*1),Q;K	Q,Q;Y	a2;C(J)(J*4),L;C(Q)(L*4),S;A	S,S;A(S)(N*1),S;K	S,S;AO	a1;C(Q)(L*4),Q;C	8(Q),Q;A	Q,Q;W(Q)(N*1),Q;I	Q,$1;Y	a0;A	J,S;V	a1;a0:B	·_consts+360(SB),Q;A$8,(N)(Q*1);A$-1,S;a1:A	S,J;a2:K	J,J;AO	a3;A$-1,G;V	ac;a3:B	·_consts+744(SB),Q;A(Q)(N*1),Q;I	Q,J;AP	a4;B	·_consts+752(SB),Q;C(J)(J*2),L;AI$2,L;R(N)(Q*1),L;A	L,Q;W(Q)(N*1),Q;I	Q,$1;T	a4;C	2(L),Q;W(Q)(N*1),Q;I	Q,$1;T	a5;a4:B	·_consts+360(SB),G;A$57,(N)(G*1);A$-1,G;V	ac;a5:
B	E,m+0(FP)
A	F,68a;A	H,80a;A	J,84a;A	L,72a;A	G,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14019(SB);D 24a,E
B	m+0(FP),J
I	40(J),$0;T	a9;K	E,E;AO	a6;B	J,E;A	68a,F;A$-1,G;V	ac;a6:B	32(J),F;A	72a,Q;AA	Q;W(Q)(F*1),N;B	120(J),F;B	128(J),Q;B	552(F),F;A	84a,G;A	80a,M;A	E,H;B	Q,E;k$-32;P	F;k$32;K	E,E;T	a7;A	68a,F;A	E,G
B	m+0(FP),E
V	ac;a7:I	E,$27;Y	a8
B	m+0(FP),G
B	32(G),F;V	ab;a8:A	E,76a
B	m+0(FP),E
B E,(f);P ·gcasmFwdFn14117(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:U	E,E
A E,r0+24(FP)
c
aa:B	32(G),F;A	76a,E;ab:l	·_consts+360(SB),F;A	E,(F);B	G,E;A	68a,F;A$-1,G;ac:A	F,80(E);A	G,E
A E,r0+24(FP)
c

TEXT ·Fn14022(SB),$88-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;K	J,J;AV	a2;B	·_consts+728(SB),N;A(N)(F*1),N;I	N,J;AP	a2;B	·_consts+736(SB),N;A(N)(F*1),N;K	N,N;Y	a2;C(J)(J*4),Q;C(N)(Q*4),L;A	L,L;A(L)(F*1),L;K	L,L;AO	a1;C(N)(Q*4),N;C	8(N),N;A	N,N;W(N)(F*1),N;I	N,$1;Y	a0;A	J,L;V	a1;a0:B	·_consts+360(SB),N;A$8,(F)(N*1);A$-1,L;a1:A	L,J;a2:K	J,J;AV	a9
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	·_consts+744(SB),N;A(N)(F*1),N;I	N,J;AP	a4;B	·_consts+752(SB),N;C(J)(J*2),Q;AI$2,Q;R(F)(N*1),Q;A	Q,N;W(N)(F*1),N;K	N,N;Y	a4;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14023(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a3;U	E,E
A E,r0+24(FP)
c
a3:
A E,r0+24(FP)
c
a4:A	80(E),M;A	M,56a;C-16(M),H;A	H,80(E);C-4(M),H;A	H,60a;A$-1,(F)(H*1);R$-4,M;U	G,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37755(SB);D 24a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	a5;B	·_consts+360(SB),G;A	E,(H)(G*1);A$-1,G;V	a8;a5:
A	l1+12(FP),J
K	J,J;Y	a7
A	l2+16(FP),N
K	N,N;Y	a7;A	N,N;A(N)(H*1),M;K	M,M;Y	a6;B	H,72a;B	N,64a;B	F,E;U	G,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
B	m+0(FP),F
A	l1+12(FP),J
B	72a,H;B	64a,N;a6:A$16,(H)(N*1);A	J,G;AZ$0,(H)(G*1);a7:A	60a,G;A(G)(H*1),G;a8:A	56a,J;A	J,80(F);A	G,E
A E,r0+24(FP)
c
a9:A$-1,E
A E,r0+24(FP)
c

TEXT ·Fn14041(SB),$56-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;K	J,J;AV	a2;B	·_consts+728(SB),H;A(H)(F*1),H;I	H,J;AP	a2;B	·_consts+736(SB),H;A(H)(F*1),H;K	H,H;Y	a2;C(J)(J*4),N;C(H)(N*4),Q;A	Q,Q;A(Q)(F*1),Q;K	Q,Q;AO	a1;C(H)(N*4),H;C	8(H),H;A	H,H;W(H)(F*1),H;I	H,$1;Y	a0;A	J,Q;V	a1;a0:B	·_consts+360(SB),H;A$8,(F)(H*1);A$-1,Q;a1:A	Q,J;a2:K	J,J;AV	ad
B	E,m+0(FP)
B	·_consts+744(SB),H;A(H)(F*1),H;I	H,J;AP	a8;B	·_consts+752(SB),H;C(J)(J*2),N;AI$2,N;R(F)(H*1),N;A	N,H;W(H)(F*1),H;K	H,H;Y	a8;C	2(N),H;W(H)(F*1),H;I	H,$1;Y	a7;B	120(E),F;B	128(E),H;B	648(F),F;I	G,$2;A$3,M;A$2,N;Ah	N,M;I	G,$1;A$1,N;Ah	N,M;A	J,G;B	E,J;B	H,E;k$-16;P	F;k$16;K	E,E;Y	a6;I	E,$27;Y	a3
B	m+0(FP),G
B	32(G),G;V	a4;a3:A	E,44a
B	m+0(FP),E
B E,(f);P ·gcasmFwdFn14117(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a5;B	32(G),G;A	44a,E;a4:l	·_consts+360(SB),G;A	E,(G);V	ad;a5:U	E,E
A E,r0+16(FP)
c
a6:U	E,E
A E,r0+16(FP)
c
a7:B	·_consts+360(SB),G;A$57,(F)(G*1);A$-1,E
A E,r0+16(FP)
c
a8:C-4(G),H;I	H,$-3;y	a9;A$28,E;V	aa;a9:B	104(E),F;B	112(E),H;B	328(F),F;A	G,M;A	J,G;B	E,J;B	H,E;k$-16;P	F;k$16;q	E,F;K	F,F;Y	ab
B	m+0(FP),G
B	32(G),G;A	F,E;B	G,F;aa:l	·_consts+360(SB),F;A	E,(F);A$-1,E;V	ac;ab:U	E,E;ac:
A E,r0+16(FP)
c
ad:A$-1,E
A E,r0+16(FP)
c

TEXT ·Fn14188(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),F;C-48(F),H;A	M,N;l	32(E),N;A	H,80(E);I(N),$0;T	a0;U	G,G;V	a8;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	F,52a;A	H,60a;C-16(F),J;A	J,68a;C-32(F),G;A	G,64a;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn14153(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A	60a,J;A$8,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn31610(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	a2;I	E,$-2;T	a1;B	F,E;A$9722699,J;B E,(f);A J,8a;P ·gcasmFwdFn14149(SB)
B	m+0(FP),G
I	40(G),$0;T	a6;P Hp0(SB);V	aa;a1:B	F,E;B E,(f);P ·gcasmFwdFn14151(SB)
B	m+0(FP),G
I	40(G),$0;T	a6;P Hp0(SB);V	a9;a2:B	F,E;A	60a,J
A	l1+12(FP),G
A	l2+16(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14159(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A	68a,J;A	64a,G;A	60a,M
A	l2+16(FP),H
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14191(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),F;A	52a,H;C-16(H),N;A(N)(F*1),N;I	N,$1;Y	a3;U	G,G;V	a5;a3:C-4(H),N;A(F)(N*1),N;A(N)(F*1),F;I	F,$1;Y	a4;U	G,G;V	a5;a4:
A	l0+8(FP),J
A	64a,G
A	l2+16(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14159(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A$1,G;a5:A	G,56a;A	68a,J;B E,(f);A J,8a;P ·gcasmFwdFn31597(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A	64a,J;B E,(f);A J,8a;P ·gcasmFwdFn31597(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A	60a,J;B E,(f);A J,8a;P ·gcasmFwdFn31597(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:U	E,E
A E,r0+24(FP)
c
a7:B	G,E;A	52a,F;A	56a,G;a8:A	F,80(E);A	G,E
A E,r0+24(FP)
c
a9:V	a9;aa:V	aa

TEXT ·Fn14332(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,H;B	H,64a;A(H)(F*1),N;K	N,N;T	a0;A$1,Q;V	a1;a0:C	16(N),Q;A(Q)(F*1),Q;AA	Q;C	4(J),L;A(L)(F*1),L;I	L,Q;AS	a2;a1:A	Q,60a;A	Q,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13743(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),F;B	64a,G;A(G)(F*1),N
A	l1+12(FP),G
B	64a,H;A	60a,Q;a2:C(N)(Q*1),M;C	19(M),M;A	M,M;t$112,(F)(M*1);A(F)(H*1),H;R$16,H;A	Q,(F)(H*1);A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn14333(SB);B 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6
A	l0+8(FP),J
B	E,F;B	G,E;B	F,G;B E,(f);A J,8a;B G,16a;P ·gcasmFwdFn14317(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),F;B	64a,H;A(H)(F*1),N;K	N,N;T	a3
A	l0+8(FP),J
A$1,Q;V	a4;a3:C	16(N),Q;A(Q)(F*1),Q;AA	Q
A	l0+8(FP),J
C	4(J),L;A(L)(F*1),L;I	L,Q;AS	a5;a4:A	Q,56a;A	Q,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13743(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),F;B	64a,H;A(H)(F*1),N
A	l0+8(FP),J
A	56a,Q;a5:C(N)(Q*1),M;C	19(M),M;A	M,M;t$111,(F)(M*1);A(F)(H*1),H;R$16,H;A	Q,(F)(H*1)
A	l1+12(FP),G
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn14334(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
c
a7:
c

TEXT ·Fn14389(SB),$72-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;K	E,E;Y	a0
A	l0+8(FP),H
C	128(H),M;A(M)(F*1),M;C	136(H),N;A(N)(F*1),N;I	N,M;Y	a1;A	E,56a;A	N,44a;V	a2;a0:
A	l0+8(FP),G
C	4(G),J;A$8395441,(F)(J*1);A	G,G;A$7,(F)(G*1);U	E,E
A E,r0+16(FP)
c
a1:C	208(H),G;A	E,(F)(G*1);C	204(H),G
A	l1+12(FP),J
A	J,(F)(G*1);A$1,E
A E,r0+16(FP)
c
a2:A	M,52a;C	4(M),H;A	H,H;A(F)(H*1),J;A	J,48a;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	56a,H;I	E,H;AG	a3
A	l1+12(FP),J
V	aa;a3:K	E,E;T	a4
A	l1+12(FP),J
U	N,N;V	a9;a4:A	48a,M;A	M,N;W(N)(F*1),N;K	N,N;T	a5
A	l1+12(FP),J
U	N,N;A	J,L;V	a8;a5:AA	M;C-1(E),Q
A	l1+12(FP),L
A	L,J;V	a7;a6:AA	M;AJ	Q;a7:A	L,S;W(S)(F*1),S;I	N,S;T	a8;K	S,S;Y	a8;K	Q,Q;Y	a8;A	M,N;W(N)(F*1),N;AA	L;K	N,N;T	a6;U	N,N;a8:A	L,M;W(M)(F*1),M;s	M,N;a9:K	N,N;Y	ab;aa:A	52a,M;R$8,M;A	44a,N;I	N,M;T	a2;A	H,E
A	l0+8(FP),H
V	a1;ab:A	E,60a;A	52a,H;A	H,H;A(H)(F*1),J
A	l0+8(FP),H
R$196,H;A	J,(F)(H*1);B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),F
C	208(F),H;A	56a,M;A	60a,N;s	N,M;A	M,(G)(H*1);C	204(F),H
A	l1+12(FP),M
R	N,M;A	M,(G)(H*1);R$200,F;A	E,(G)(F*1);A$1,E
A E,r0+16(FP)
c

TEXT ·Fn14641(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),G;C-16(G),F;B	32(E),H;A	F,80(E);K	J,J;Y	dt
B	E,m+0(FP)
A	G,44a;A	J,F;l	H,F;AE(F),F;C-4(G),M;A	M,52a;A	F,(H)(M*1);C	1(J),N;K	F,F;AO	a0
A	J,l0+8(FP)
R$-4,G;A	N,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn14453(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	dv;B	32(F),H;A	52a,M;A(M)(H*1),Q
A	l0+8(FP),L
C(L)(E*1),N;C	1(N),N;B	F,E;A	44a,G;A	Q,F;a0:C-592(F),Q;I	Q,$89;AG	do;C-506(F),Q;I	Q,$30;AG	do;A	F,Q;n$-2,F;I	F,$500;Y	do;C-461(Q),L;I	L,$36;AG	do;C-384(Q),L;I	L,$68;AG	do;C-330(Q),L;I	L,$53;AG	do;C-321(Q),L;I	L,$8;AG	do;C-308(Q),L;I	L,$11;AG	do;C-256(Q),L;I	L,$50;AG	do;A	Q,L;n$-8,Q;I	Q,$248;Y	do;C-216(L),S;I	S,$31;AG	do;C-192(L),S;I	S,$23;AG	do;A	L,S;n$-33,L;R$-65,L;I	L,$26;AG	do;C-699(S),L;I	L,$7;AG	do;C-902(S),L;D	L,X;A	G,J;B	X,G;A$1,Z;AI	G,Z;K$93,Z;Y	a1;I	L,$6;BD	R10B;W	R10B,L;V	a2;a1:U	L,L;a2:K	L,L;Y	a3;A	J,G;V	do;a3:C-910(S),L;I	L,$20;y	a4;A	J,G;V	do;a4:C-931(S),L;I	L,$44;y	a5;A	J,G;V	do;a5:C-976(S),L;D	L,G;A$87167,X;AD	G,X;I	L,$16;BD	R10B;W	R10B,L;n	X,L;AN$0,L;y	a6;A	J,G;V	do;a6:I	F,$1272;T	a7;A	J,G;V	do;a7:C-1262(S),L;I	L,$8;y	a8;A	J,G;V	do;a8:C-1232(S),L;I	L,$28;y	a9;A	J,G;V	do;a9:C-1227(S),L;I	L,$2;y	aa;A	J,G;V	do;aa:C-1223(S),L;I	L,$2;y	ab;A	J,G;V	do;ab:C-1168(S),L;I	L,$53;y	ac;A	J,G;V	do;ac:C-1118(S),L;I	L,$36;y	ad;A	J,G;V	do;ad:C-1105(S),L;I	L,$12;y	ae;A	J,G;V	do;ae:C-1038(S),L;I	L,$66;y	af;A	J,G;V	do;af:C-994(S),L;I	L,$18;y	ag;A	J,G;V	do;ag:C-1025(S),L;I	L,$12;y	ah;A	J,G;V	do;ah:A	S,L;n$-4,S;I	S,$1744;T	ai;A	J,G;V	do;ai:C-1728(L),X;I	X,$15;y	aj;A	J,G;V	do;aj:C-1722(L),X;I	X,$5;y	ak;A	J,G;V	do;ak:C-1649(L),X;I	X,$71;y	al;A	J,G;V	do;al:C-1601(L),X;I	X,$10;y	am;A	J,G;V	do;am:C-1569(L),X;I	X,$26;y	an;A	J,G;V	do;an:C-1520(L),X;I	X,$3;y	ao;A	J,G;V	do;ao:C-1488(L),X;I	X,$27;y	ap;A	J,G;V	do;ap:C-1377(L),X;I	X,$38;y	aq;A	J,G;V	do;aq:I	L,$1369;T	ar;A	J,G;V	do;ar:C-1329(L),X;I	X,$38;y	as;A	J,G;V	do;as:C-1749(L),X;D	X,G;A$1,Z;AI	G,Z;K$196609,Z;Y	at;I	X,$17;BD	R12B;W	R12B,X;V	au;at:U	X,X;au:K	X,X;Y	av;A	J,G;V	do;av:C-2451(L),X;I	X,$22;y	aw;A	J,G;V	do;aw:C-2447(L),X;I	X,$2;y	ax;A	J,G;V	do;ax:C-2437(L),X;I	X,$8;y	ay;A	J,G;V	do;ay:C-2392(L),X;I	X,$10;y	az;A	J,G;V	do;az:I	L,$2365;T	b0;A	J,G;V	do;b0:C-2309(L),X;I	X,$53;y	b1;A	J,G;V	do;b1:C-2474(L),X;D	X,G;A$383,Z;AD	G,Z;I	X,$9;Aq	R12B;W	R12B,X;K	Z,X;Y	b2;A	J,G;V	do;b2:C-2579(L),X;I	X,$22;y	b3;A	J,G;V	do;b3:C-2486(L),X;I	X,$90;AK	b5;I	X,$43;AK	b4;I	X,$3;w	dq;C-2524(L),Z;I	Z,$1;w	dq;I	X,$41;AO	dq;V	b7;b4:C-2544(L),Z;I	Z,$1;w	dq;C-2565(L),Z;I	Z,$5;w	dq;I	X,$89;AO	dq;V	b7;b5:I	X,$128;AK	b6;C-2602(L),Z;I	Z,$6;w	dq;C-2610(L),Z;I	Z,$1;w	dq;I	X,$127;AO	dq;V	b7;b6:C-2616(L),X;I	X,$1;w	dq;C-2649(L),X;I	X,$3;w	dq;I	L,$2654;Y	dq;b7:C-2674(L),X;I	X,$3;y	b8;A	J,G;V	do;b8:C-2693(L),X;D	X,G;A$383,Z;AD	G,Z;I	X,$9;Aq	R12B;W	R12B,X;K	Z,X;Y	b9;A	J,G;V	do;b9:C-2707(L),X;I	X,$22;y	ba;A	J,G;V	do;ba:C-2703(L),X;I	X,$36;AK	bb;I	X,$2;w	dq;C-2730(L),Z;I	Z,$6;w	dq;I	X,$35;AO	dq;V	bc;bb:C-2741(L),X;I	X,$4;w	dq;I	L,$2749;Y	dq;I	L,$2784;Y	dq;bc:C-2835(L),X;I	X,$22;y	bd;A	J,G;V	do;bd:C-2821(L),X;I	X,$56;AK	bf;I	X,$43;AK	be;I	X,$7;w	dq;C-2831(L),Z;I	Z,$1;w	dq;I	X,$37;AO	dq;V	bi;be:C-2866(L),X;I	X,$1;w	dq;C-2870(L),X;I	X,$3;w	dq;I	L,$2877;Y	dq;V	bi;bf:I	X,$133;AK	bg;C-2908(L),Z;I	Z,$1;w	dq;C-2911(L),Z;I	Z,$2;w	dq;I	X,$127;AK	dq;V	bi;bg:I	X,$144;AK	bh;C-2958(L),Z;I	Z,$2;w	dq;I	X,$141;AO	dq;V	bi;bh:C-2969(L),X;I	X,$1;w	dq;I	L,$2972;Y	dq;bi:C-3242(L),X;I	X,$10;y	bj;A	J,G;V	do;bj:C-3218(L),X;I	X,$23;y	bk;A	J,G;V	do;bk:C-3214(L),X;I	X,$3;y	bl;A	J,G;V	do;bl:C-3205(L),X;I	X,$8;y	bm;A	J,G;V	do;bm:I	F,$3168;T	bn;A	J,G;V	do;bn:C-3125(L),X;I	X,$5;y	bo;A	J,G;V	do;bo:C-3114(L),X;I	X,$10;y	bp;A	J,G;V	do;bp:C-3090(L),X;I	X,$23;y	bq;A	J,G;V	do;bq:C-3086(L),X;I	X,$3;y	br;A	J,G;V	do;br:C-3077(L),X;I	X,$8;y	bs;A	J,G;V	do;bs:C-2999(L),X;I	X,$3;y	bt;A	J,G;V	do;bt:C-2990(L),X;I	X,$8;y	bu;A	J,G;V	do;bu:C-2984(L),X;I	X,$3;y	bv;A	J,G;V	do;bv:I	F,$2974;T	bw;A	J,G;V	do;bw:C-2979(L),X;I	X,$2;y	bx;A	J,G;V	do;bx:C-3253(L),X;I	X,$42;y	by;A	X,X;B$2199023255583,Z;BTQ	X,Z;AG	dq;by:C-3585(L),X;I	X,$46;y	bz;A	J,G;V	do;bz:I	F,$3424;T	c0;A	J,G;V	do;c0:C-3370(L),X;I	X,$16;y	c1;A	J,G;V	do;c1:C-3346(L),X;I	X,$23;y	c2;A	J,G;V	do;c2:C-3342(L),X;I	X,$3;y	c3;A	J,G;V	do;c3:I	F,$3296;T	c4;A	J,G;V	do;c4:C-3333(L),X;I	X,$8;y	c5;A	J,G;V	do;c5:C-3632(L),X;I	X,$82;AK	c7;I	X,$3;AK	c6;I	L,$3632;Y	dq;I	X,$2;AO	dq;V	c9;c6:C-3648(L),Z;I	Z,$5;w	dq;I	X,$81;AO	dq;V	c9;c7:I	X,$88;AK	c8;I	L,$3716;Y	dq;I	X,$87;AO	dq;V	c9;c8:I	L,$3722;Y	dq;I	L,$3725;Y	dq;c9:I	S,$3732;T	ca;A	J,G;V	do;ca:C-3737(L),X;I	X,$7;y	cb;A	J,G;V	do;cb:C-3745(L),X;D	X,G;A$87,Z;AD	G,Z;I	X,$7;Aq	R12B;W	R12B,X;K	Z,X;Y	cc;A	J,G;V	do;cc:I	F,$3754;T	cd;A	J,G;V	do;cd:C-3757(L),X;D	X,G;A$65643,Z;AD	G,Z;I	X,$16;BD	R12B;W	R12B,X;n	Z,X;AN$0,X;y	ce;A	J,G;V	do;ce:C-4304(L),X;I	X,$39;y	cf;A	J,G;V	do;cf:C-4256(L),X;I	X,$38;y	cg;A	J,G;V	do;cg:C-3913(L),X;I	X,$33;y	ch;A	J,G;V	do;ch:C-3776(L),X;I	X,$5;y	ci;A	J,G;V	do;ci:I	Q,$3904;T	cj;A	J,G;V	do;cj:C-4352(L),X;D	X,G;A$749,Z;AD	G,Z;I	X,$10;Aq	R12B;W	R12B,X;K	Z,X;Y	ck;A	J,G;V	do;ck:C-4363(L),X;I	X,$2;y	cl;A	J,G;V	do;cl:C-4366(L),X;I	X,$66;AK	co;I	X,$48;AK	cm;I	X,$4;w	dq;I	L,$4412;Y	dq;I	L,$4414;Y	dq;V	cr;cm:I	X,$62;AK	cn;I	L,$4416;Y	dq;I	L,$4428;Y	dq;V	cr;cn:I	L,$4430;Y	dq;I	L,$4432;Y	dq;V	cr;co:I	X,$83;AK	cp;C-4436(L),Z;I	Z,$1;w	dq;I	L,$4441;Y	dq;I	X,$81;AO	dq;V	cr;cp:I	X,$87;AK	cq;I	L,$4451;Y	dq;I	L,$4453;Y	dq;V	cr;cq:I	L,$4455;Y	dq;I	L,$4457;Y	dq;cr:C-4461(L),X;I	X,$2;y	cs;A	J,G;V	do;cs:C-4466(L),X;I	X,$58;AG	ct;I	F,$4526;T	cv;A	J,G;V	do;ct:I	F,$4526;T	cu;A	J,G;V	do;cu:A	X,F;B$162147178771382283,X;BTQ	F,X;y	cv;A	J,G;V	do;cv:C-4535(L),F;I	F,$11;AK	cw;I	F,$1;w	dq;I	L,$4538;Y	dq;I	F,$5;AO	dq;V	cx;cw:I	L,$4587;Y	dq;I	L,$4592;Y	dq;I	L,$4601;Y	dq;cx:I	Q,$8016;T	cy;A	J,G;V	do;cy:C-8008(L),F;I	F,$6;y	cz;A	J,G;V	do;cz:C-7968(L),F;I	F,$38;y	d0;A	J,G;V	do;d0:C-7960(L),F;I	F,$6;y	d1;A	J,G;V	do;d1:C-7936(L),F;I	F,$22;y	d2;A	J,G;V	do;d2:C-7680(L),F;I	F,$156;y	d3;A	J,G;V	do;d3:C-7840(L),F;I	F,$90;y	d4;A	J,G;V	do;d4:C-8025(L),F;D	F,G;A$1,Q;AI	G,Q;K$21,Q;Y	d5;I	F,$4;BD	DL;W	DL,F;V	d6;d5:U	F,F;d6:K	F,F;Y	d7;A	J,G;V	do;d7:C-8031(L),F;I	F,$31;y	d8;A	J,G;V	do;d8:C-8064(L),F;I	F,$53;y	d9;A	J,G;V	do;d9:C-8118(L),F;D	F,G;A$383,Q;AD	G,Q;I	F,$8;BD	DL;W	DL,F;n	F,Q;AN$0,Q;y	da;A	J,G;V	do;da:C-8178(L),F;I	F,$3;y	db;A	J,G;V	do;db:C-8160(L),F;I	F,$13;y	dc;A	J,G;V	do;dc:C-8150(L),F;I	F,$6;y	dd;A	J,G;V	do;dd:I	S,$8144;T	de;A	J,G;V	do;de:C-8130(L),F;I	F,$3;y	df;A	J,G;V	do;df:C-8134(L),F;I	F,$7;y	dg;A	J,G;V	do;dg:C-8182(L),F;I	F,$7;y	dh;A	J,G;V	do;dh:C-8486(L),F;D	F,G;A$1,Q;AI	G,Q;K$305,Q;Y	di;I	F,$8;BD	DL;W	DL,F;V	dj;di:U	F,F;dj:K	F,F;Y	dk;A	J,G;V	do;dk:C-44032(L),F;I	F,$11172;y	dl;A	J,G;V	do;dl:C-12549(L),F;I	F,$40;y	dm;A	J,G;V	do;dm:C-12449(L),F;I	F,$90;y	dn;A	J,G;V	do;dn:C-8576(L),F;I	F,$3;y	dp;A	J,G;do:A	G,J;V	dq;dp:C-12353(L),F;I	F,$84;y	dr;dq:A$1,F;V	ds;dr:C-19968(L),F;C-12321(L),Q;I	F,$20902;Aq	DL;W	DL,F;I	Q,$9;Aq	R9B;W	R9B,Q;AH	F,Q;I	L,$12295;AW	DL;W	DL,F;AH	Q,F;ds:K	F,F;T	dx;A(H)(M*1),F;I	F,$95;Y	dx;I	F,$58;Y	dx;U	G,G;V	du;dt:A	G,J;U	G,G;du:A	J,80(E);A	G,E
A E,r0+16(FP)
c
dv:U	E,E
A E,r0+16(FP)
c
dw:
B	m+0(FP),E
B	32(E),H;A	48a,N;AA	N;A	44a,J;A	52a,M;dx:A	N,F;W(H)(F*1),F;K	F,F;Y	dz;A	F,(H)(M*1);AE	DL,H;K	H,H;AO	dy;A	N,40a;C-4(J),G;A	N,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn14453(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	dv;B	32(F),G;A	52a,H;A(H)(G*1),G;A	40a,M;C(M)(E*1),N;B	F,E;A	G,F;dy:A	N,48a;A	F,J;B E,(f);A J,8a;P ·gcasmFwdFn14711(SB);D 16a,E;K	E,E;T	dw
B	m+0(FP),E
A	44a,J;U	G,G;V	du;dz:A$1,G;V	du

TEXT ·Fn14656(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	M,M;Y	a0;B	32(E),F;C	24(M),N;A(N)(F*1),Q;K	Q,Q;Y	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,52a;C	68(J),L;A(L)(F*1),L;A	Q,H;V	a3;a0:A$598,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14611(SB)
B	m+0(FP),F
I	40(F),$0;T	a1
c
a1:
c
a2:AA	Q;A	d,G;A	52a,N;a3:A	Q,S;l	F,S;AE(S),S;K	S,S;Y	a7;C-9(S),X;D	X,Z;A	G,d;B	Z,G;A$8388619,N;AD	G,N;I	X,$24;Aq	R12B;W	R12B,X;n	N,X;I	S,$13;AW	R8B;W	R8B,N;AH	N,X;K	X,X;Y	a2;C	28(L),N;A(N)(F*1),F;K	F,F;Y	a5;A	H,J;B E,(f);A J,8a;P ·Fn14641(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a1;K	E,E;Y	a4;B	G,E
A	l0+8(FP),J
A	l2+16(FP),M
A	l1+12(FP),d
A$658,G;V	a6;a4:B	G,E
A	l0+8(FP),J
A	l2+16(FP),M
A	l1+12(FP),d
a5:A$555,G;a6:A	G,H;A	d,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14611(SB)
B	m+0(FP),E
I	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),J
A	52a,N;a7:A(F)(N*1),G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn14657(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a1;B	32(F),N;K	E,E;T	a8
A	l1+12(FP),G
V	a9;a8:
A	l1+12(FP),G
I	E,G;T	aa;a9:A	52a,H;A(H)(N*1),H;B	F,E
A	l0+8(FP),J
A	G,M;A	H,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14658(SB)
B	m+0(FP),F
I	40(F),$0;T	a1
c
aa:C	60(G),Q;A(Q)(N*1),N;K	N,N;Y	ab;B	F,E
A	l0+8(FP),J
A	l2+16(FP),M
A$548,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14611(SB)
B	m+0(FP),F
I	40(F),$0;T	a1
c
ab:B	F,E
A	l0+8(FP),J
A	l2+16(FP),M
A$547,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14611(SB)
B	m+0(FP),F
I	40(F),$0;T	a1
c

TEXT ·Fn14720(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	20(G),H;A(H)(F*1),N;K	N,N;Y	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,60a;V	a2;a0:
c
a1:
A	l1+12(FP),G
A	l0+8(FP),J
a2:A	N,52a;C	20(N),Q;A	Q,56a;A(F)(Q*1),L;K	L,L;Y	a7;C	4(N),L;A(L)(F*1),L;K	L,L;Y	a7;A	L,L;A(L)(F*1),L;I	L,$87;AU	R11B;W	R11B,S;I	L,$64;AU	R10B;W	R10B,L;K	S,L;T	a7;K	G,G;T	a3;U	L,L;V	a6;a3:C	28(G),L;A(L)(F*1),L;K	L,L;T	a4;U	L,L;V	a6;a4:A	L,L;A(L)(F*1),L;C-1(L),S;I	S,$63;w	a5;U	L,L;V	a6;a5:B	·_consts+760(SB),S;C(L)(S*1),L;C-1(L),L;A	L,L;W(F)(L*1),L;a6:K	L,L;Y	a7;C	24(N),H;A(F)(H*1),F;A	G,M;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14636(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),F
A	l0+8(FP),J
A	60a,H;A	52a,N;a7:A	N,M;A(F)(M*1),M;A	M,(F)(H*1);C	8(N),H;A(H)(F*1),G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn14716(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),F;A	52a,H;R$12,H;A(H)(F*1),G
A	l0+8(FP),J
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn14716(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),H;B	·_consts+768(SB),M
A	l0+8(FP),N
R	N,M;A(M)(H*1),J;A	J,M;A(M)(H*1),M;R$8,M;l	H,M;D(M),M;B	64(E),Q;A	56a,L;A(L)(H*1),G;j	Q,M;w	ae;B	56(E),H;u$4,M;B(M)(H*1),Q;B	8(M)(H*1),F;B	Ty4(SB),H;j	Q,H;T	ad;B(F),H;k$-24;P	H;k$24
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),H;B	·_consts+768(SB),M
A	l0+8(FP),N
R	N,M;A(M)(H*1),J;A	52a,M;C	24(M),Q;A	J,L;A(L)(H*1),L;R$8,L;l	H,L;D(L),L;B	64(E),S;A(Q)(H*1),G;j	S,L;w	ac;B	56(E),H;u$4,L;B(L)(H*1),Q;B	8(L)(H*1),F;B	Ty4(SB),H;j	Q,H;T	ab;B(F),H;k$-24;P	H;k$24
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),H;B	·_consts+768(SB),M
A	l0+8(FP),N
R	N,M;A(M)(H*1),J;A	J,M;A(M)(H*1),M;R$8,M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	aa;B	56(E),M;u$4,H;B(H)(M*1),Q;B	8(H)(M*1),F;B	Ty4(SB),H;j	Q,H;T	a9;B(F),H;A	52a,G;k$-24;P	H;k$24
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),F;A	60a,H;A(H)(F*1),N;K	N,N;T	a1;V	a0;a8:
c
a9:B	Q,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	Q,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	Q,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);AR	E,E

TEXT ·Fn14836(SB),$0-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	2(J),H;q(H)(F*1),H;I	M,H;AS	a2;A	J,H;q(F)(H*1),H;K	H,H;Y	a0;C-1(H),N;D	N,N;A	G,E;B	N,G;A$1,Q;AI	G,Q;V	a1;a0:A	G,E;A$1,Q;a1:C(J)(Q*4),J;C	8(J),J;AA	M;U	G,G;V	a5;a2:A$-1,E;a3:
A E,r0+24(FP)
c
a4:AJ	M;R$8,J;R$4,E;A	L,H;a5:A	E,N;A(N)(F*1),N;K	N,N;Y	a6;A	J,Q;A(Q)(F*1),Q;A	Q,L;AD$16,Q;AA	Q;A	Q,S;AI$8,Q;AI$24,S;D	L,L;D	H,X;A	G,Z;B	X,G;A$1,d;AI	G,d;D	d,d;l	d,L;AI$8,L;s	L,S;AD	G,S;s	S,Q;A	H,L;AI$8,H;R$256,H;I	Q,H;y	a8;AT	Q,N;C(N)(Z*1),G;V	a7;a6:A	H,L;a7:I	M,$1;T	a4;V	a9;a8:A$-1,E
A E,r0+24(FP)
c
a9:AD$8,G;A	G,E;V	a3

TEXT ·Fn14980(SB),$48-12
O
B m+0(FP),E
AM	AL,(E);A$95808,J;B E,(f);A J,8a;P ·gcasmFwdFn38022(SB);D 16a,E;K	E,E;Y	a0
B	m+0(FP),G
B	32(G),G;B	·_consts+776(SB),F;R	E,F;A$0,(G)(F*1);B	·_consts+784(SB),F;R	E,F;A$0,(G)(F*1);B	·_consts+792(SB),F;R	E,F;A$0,(G)(F*1);B	·_consts+800(SB),F;R	E,F;B$0,(G)(F*1);B	·_consts+808(SB),F;R	E,F;A$0,(G)(F*1);B	·_consts+816(SB),F;R	E,F;A$0,(G)(F*1);B	·_consts+824(SB),F;R	E,F;B$0,(G)(F*1);B	·_consts+832(SB),F;R	E,F;B$0,(G)(F*1);B	·_consts+840(SB),F;R	E,F;A$0,(G)(F*1);B	·_consts+848(SB),F;R	E,F;A$0,(G)(F*1);B	·_consts+856(SB),F;R	E,F;B$0,(G)(F*1);B	·_consts+864(SB),F;R	E,F;B$0,(G)(F*1);B	·_consts+872(SB),F;R	E,F;A$0,(G)(F*1);B	·_consts+880(SB),F;R	E,F;B$1,(G)(F*1);B	·_consts+888(SB),F;R	E,F;B$0,(G)(F*1);B	·_consts+896(SB),F;R	E,F;A$134217729,(G)(F*1);B	·_consts+904(SB),F;R	E,F;B$0,(G)(F*1);B	·_consts+912(SB),F;R	E,F;A$0,(G)(F*1);a0:
A E,r0+8(FP)
c

TEXT ·Fn1500(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	96(E),H;A	F,M;s	H,F;B	32(E),H;I	F,$65536;AO	a0;P Hp0(SB);V	ac;a0:C-32(M),F;A	F,80(E);K	J,J;T	a1;U	F,F;V	a3;a1:A	J,F;A(F)(H*1),F;K	F,F;T	a2;U	F,F;V	a3;a2:A	F,F;A(F)(H*1),F;a3:
B	E,m+0(FP)
K	F,F;T	a4;A$11,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;A$-1,E;V	a9;a4:
A	G,l1+12(FP)
A	F,J;B E,(f);A J,8a;P ·Fn15408(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;K	E,E;T	a5;B	G,E;A$11,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;A$-1,E;V	a9;a5:A	E,52a;A	E,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;n$-8,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;B	32(G),H;C	16(E),N;A	60a,M;A	M,(H)(N*1);C	8(E),N;B$0,(H)(N*1);A	E,N;B$94489280513,Q;B	Q,(H)(N*1);K	M,M;Y	a6;A	E,56a;B	H,64a;C	20(E),J;B	G,E;A	52a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	56a,E
B	m+0(FP),G
B	64a,H;A	60a,M;a6:
A	l1+12(FP),N
A	N,Q;A	E,(H)(Q*1);C(E)(M*1),M;C	20(M),M;A	M,M;t$0,(H)(M*1);C	8(N),M;A$262,(H)(M*1);B	·_consts+96(SB),M;l	M,H;D(H),H;B	64(G),M;j	M,H;w	ab;B	56(G),M;u$4,H;B(M)(H*1),E;B	8(M)(H*1),F;B	Ty0(SB),J;j	E,J;T	aa;B(F),H;B	G,E;A	52a,J;k$-24;P	H;k$24
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:U	E,E
A E,r0+16(FP)
c
a8:B	G,F;U	E,E;a9:R$32,80(F)
A E,r0+16(FP)
c
aa:B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:V	ac

TEXT ·Fn15215(SB),$120-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	80(E),F;A	F,96a;C-16(F),H;A	H,104a;A	H,80(E);C	36(J),M;A	M,108a;A(M)(G*1),N;C	52(N),Q;W(Q)(G*1),Q;AN$6,Q;AG	a0;C	20(N),Q;A(Q)(G*1),Q;C	16(N),L;s(G)(L*1),Q;I	Q,$249;AK	a0;B E,(f);A J,8a;P ·gcasmFwdFn15280(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G;A	108a,F;A(F)(G*1),N;A	96a,F
A	l0+8(FP),J
A	104a,H;A	108a,M;a0:R$16,N;A(N)(G*1),N;W(G)(N*1),G;I	G,$38;Y	a1;U	G,G;V	a6;a1:B E,(f);A J,8a;P ·gcasmFwdFn15283(SB)
B	m+0(FP),E
I	40(E),$0;T	a4
A	l0+8(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn15199(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),F;K	E,E;Y	a3;A	108a,H;A(H)(F*1),H;R$16,H;A(F)(H*1),H;W(H)(F*1),F;I	F,$59;Y	a2;B	G,E
A	l0+8(FP),J
A$23,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn15278(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;B	F,E;A	96a,F;U	G,G;V	a6;a2:A	E,100a;B	G,E
A	l0+8(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn15283(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	G,E;A	96a,F;A	100a,G;V	a6;a3:A	104a,X;A	X,Z;A$9761112,(F)(Z*1);A$8635152,48a;A	X,52a;B	G,E
A	l0+8(FP),J
A$1,G;A$68,M;A$3,H;U	N,N;A	N,Q;A	N,L;A	N,S;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;A S,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;P ·gcasmFwdFn15275(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:U	E,E
A E,r0+16(FP)
c
a5:B	F,E;A	96a,F;U	G,G;a6:A	F,80(E);A	G,E
A E,r0+16(FP)
c

TEXT ·Fn15300(SB),$120-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),F;A	96(E),H;A	F,N;s	H,F;I	F,$65536;AO	a0;P Hp0(SB);V	ai;a0:C-16(N),F;A	F,80(E);K	J,J;T	a1;U	G,G;V	a9;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	N,108a;A	F,100a;A	J,F;A	M,J;A	G,H;A	F,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn15295(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;Y	a2;A	E,G;V	a3;a2:A	E,G
A	l0+8(FP),E
a3:A	G,104a
A	l2+16(FP),J
K	J,J;Y	a6;B	32(F),X;C	361(J),Z;W(Z)(X*1),Z;AN$3,Z;y	a6;I	E,$9439210;Y	ac;K	E,E;Y	a4;A	E,H;A$9439210,M;A$6,N;V	af;a4:A$-1,H;V	ad;a5:U	E,E
A E,r0+24(FP)
c
a6:A	E,G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn15299(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a5;B	32(F),H;A	104a,J;K	J,J;a7:T	a8;A	108a,N;A	E,G;B	F,E;V	a9;a8:l	·_consts+96(SB),H;D(H),H;B	64(F),M;j	M,H;w	ab;B	56(F),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty0(SB),M;j	N,M;T	aa;A	E,96a;B(H),G;B	F,E;B	H,F;k$-48;P	G;k$48
B	m+0(FP),G
I	40(G),$0;T	a5;B	G,E;A	108a,N;A	96a,G;a9:A	N,80(E);A	G,E
A E,r0+24(FP)
c
aa:B	N,E;B	M,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:U	H,H;ad:K	H,H;T	a6;A	108a,Z;R$-12,Z;A$8396465,(X)(Z*1);A	100a,Z;A	Z,d;A	E,(X)(d*1);A$9741345,48a;A	Z,52a;A$8,G;A$1543,M;A$2,H;A	E,N;U	Q,Q;A	Q,L;A	Q,S;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;A S,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;P ·gcasmFwdFn15275(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),H;A	104a,J;K	J,J;B	E,F;A$0,E;V	a7;ae:AA	E;AA	M;AJ	N;af:A	E,Z;W(Z)(X*1),Z;B	·_consts+920(SB),d;R	d,Z;W(Z)(X*1),Z;A	M,Q;W(Q)(X*1),Q;R	Q,d;W(d)(X*1),d;s	d,Z;K	Z,Z;T	ah;K	N,N;Y	ag;K	Q,Q;T	ae;A	H,E;V	ac;ag:A	H,E;V	ac;ah:A	H,E;A	Z,H;V	ad;ai:V	ai

TEXT ·Fn15346(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
A	80(E),F;A	96(E),N;A	F,Q;s	N,F;I	F,$65536;AO	a0;P Hp0(SB);V	ad;a0:C-32(Q),F;A	F,80(E);K	J,J;T	a1;B	E,G;U	L,L;V	a9;a1:K	H,H;AO	a2;B	E,G;U	L,L;V	a9;a2:K	G,G;Y	aa
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a
B	m+0(FP),E
A	l1+12(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;C	2(E),G;Ak	G;A	60a,M;I	M,G;AG	a3
B	m+0(FP),G
U	L,L;V	a9;a3:A	E,56a;C(M)(E*1),J;C	2(J),J
B	m+0(FP),H
B	32(H),N
A	l3+20(FP),Q
I	Q,J;A$0,Q
A	l2+16(FP),L
CMOVLCC	L,Q;K	Q,Q;T	a6;B	·_consts+928(SB),Q;l	Q,N;D(N),N;B	64(H),Q;j	Q,N;w	ac;B	56(H),Q;u$4,N;B(Q)(N*1),L;B	8(Q)(N*1),F;B	Ty2(SB),N;j	L,N;T	ab;B(F),G;B	H,E;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;T	a5;K	E,E;T	a4;U	L,L;V	a9;a4:B	32(G),N;B	G,H;A	60a,M;A	E,L;A	56a,E;V	a6;a5:U	E,E
A E,r0+24(FP)
c
a6:B	N,64a;A	L,52a;K	E,E;Y	a7;A	L,J
A	l1+12(FP),G
A	E,M;B	H,E;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	56a,E
B	m+0(FP),H
A	60a,M;B	64a,N;A	52a,L;a7:C(L)(E*1),F;A	F,Q;t$58,(N)(Q*1);K	M,M;Y	a8;A	F,48a;C(L)(E*1),J;C	1(J),J;B	H,E
A	l0+8(FP),G
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	48a,F
B	m+0(FP),H
A	60a,M;B	64a,N;A	52a,L;a8:C(F)(M*1),G;C	1(G),G;A	G,G;t$0,(N)(G*1);B	H,G;a9:B	G,E;A	L,J;aa:R$32,80(E);A	J,E
A E,r0+24(FP)
c
ab:B	L,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:V	ad

TEXT ·Fn15365(SB),$72-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ac;a0:B	32(E),H;C-32(N),M;A	M,80(E);l	·_consts+928(SB),H;D(H),H;B	64(E),M;j	M,H;w	ab;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),H;j	N,H;T	aa
B	E,m+0(FP)
A	J,l0+8(FP)
B(F),G;A$96,J;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;T	a4;K	E,E;T	a1;U	E,E;V	a6;a1:A	E,52a;B	32(G),F;B	F,56a;A	E,J;A$96,M;B	G,E;U	G,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB);A	52a,F;R$4,F;B	56a,H;A$9,(H)(F*1)
A	l0+8(FP),F
K	F,F;A$9433393,J;z	F,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn15578(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),H;A	52a,J;C	56(J),M;A	E,(H)(M*1);K	E,E;Y	a2;C	36(J),M;B$-1,(H)(M*1);C	88(J),M;B$137438953472,N;B	N,(H)(M*1);C	76(J),M;A$1,(H)(M*1);C	32(J),M;A	J,(H)(M*1);B	·_consts+936(SB),M;A(M)(H*1),M;K	M,M;Y	a7;B	·_consts+944(SB),M;A(M)(H*1),M;K	M,M;Y	a7;A	J,E;A$28160044,G;V	a3;a2:A	J,E;A$27899024,G;U	J,J;a3:A	G,M;l	M,H;D(H),H;B	64(F),M;j	M,H;w	a9;B	56(F),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty0(SB),M;j	N,M;T	a8;A	J,48a;B(H),G;A	E,J;B	F,E;B	H,F;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:U	E,E
A E,r0+16(FP)
c
a5:A	48a,E;a6:B	G,F;A	E,J;a7:R$32,80(F);A	J,E
A E,r0+16(FP)
c
a8:B	N,E;B	M,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:AR	E,E;V	ac

TEXT ·Fn15408(SB),$56-20
O
B m+0(FP),E
D l0+8(FP),J
AM	AL,(E);K	J,J;Y	ac;B	32(E),G;C	4(J),F;A(F)(G*1),F;AJ	F;D	F,F;j	F,$17;AS	ab
B	E,m+0(FP)
A	J,l0+8(FP)
AF ·Fn15408_jt62(SB),H;V(H)(F*8);g$0x0F;g$0x1F;g$0x80;AC$0xD38D6FCB;g$0x0F;g$0x1F;g$0x80;AC$0x2C729034;V a2;g$0x0F;g$0x1F;g$0x80;AC$0x2911B4D9;g$0x0F;g$0x1F;g$0x80;AC$0xD6EE4B26;V a0;g$0x0F;g$0x1F;g$0x80;AC$0xD3B085DD;g$0x0F;g$0x1F;g$0x80;AC$0x2C4F7A22;V a3;g$0x0F;g$0x1F;g$0x80;AC$0xBB1D4227;g$0x0F;g$0x1F;g$0x80;AC$0x44E2BDD8;V ab;g$0x0F;g$0x1F;g$0x80;AC$0xBB14193B;g$0x0F;g$0x1F;g$0x80;AC$0x44EBE6C4;V a8;a0:C	40(J),F;A(F)(G*1),J;K	J,J;Y	a1;B E,(f);A J,8a;P ·gcasmFwdFn15578(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a9
A E,r0+16(FP)
c
a1:A$9844351,J;B E,(f);A J,8a;P ·gcasmFwdFn15578(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a9
A E,r0+16(FP)
c
a2:C	12(J),F;A(F)(G*1),F;K	F,F;Y	a7;C	4(F),H;A(H)(G*1),H;R$-3,H;I	H,$1;AS	a3;C	24(F),H;A(G)(H*1),H;K	H,H;Y	a5;a3:A$50,J;B E,(f);A J,8a;P ·gcasmFwdFn15070(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a9;K	E,E;T	a4;U	E,E;V	ad;a4:A	E,40a;A	E,J;B	G,E
A	l0+8(FP),G
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn15369(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;A	40a,J;B E,(f);A J,8a;P ·gcasmFwdFn15072(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a9;A	E,44a;B	G,E;A	40a,J;B E,(f);A J,8a;P ·gcasmFwdFn15073(SB)
B	m+0(FP),G
I	40(G),$0;T	a9;A	44a,E;V	ad;a5:R$40,F;A(F)(G*1),J;K	J,J;T	a6;A$9844351,J;B E,(f);A J,8a;P ·gcasmFwdFn15578(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a9
A E,r0+16(FP)
c
a6:B E,(f);A J,8a;P ·gcasmFwdFn15578(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a9
A E,r0+16(FP)
c
a7:A$9844351,J;B E,(f);A J,8a;P ·gcasmFwdFn15578(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a9
A E,r0+16(FP)
c
a8:C	8(J),F;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn15578(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:U	E,E
A E,r0+16(FP)
c
aa:
A E,r0+16(FP)
c
ab:U	E,E;V	ad;ac:U	E,E;ad:
A E,r0+16(FP)
c

TEXT ·Fn15515(SB),$120-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	M,M;T	a0;U	G,G;V	al;a0:B	32(E),F;K	J,J;T	a1;C	32(M),Q;A(Q)(F*1),Q;K	Q,Q;T	a2;U	G,G;V	al;a1:A	J,Q;a2:C	44(Q),L;A(L)(F*1),L;K	L,L;T	a3;C	48(Q),S;A(S)(F*1),S;K	S,S;T	a3;U	G,G;V	al;a3:K	G,G;T	a4;U	G,G;V	al;a4:C	4(Q),S;A(S)(F*1),S;I	S,$13;T	a5;U	G,G;V	al;a5:C	36(M),S;A(S)(F*1),S;K	S,S;Y	a6;R$12,S;A(S)(F*1),S;K	L,L;V	a7;a6:K	L,L;A$0,S;a7:
B	E,m+0(FP)
A	S,96a;Y	ac;R$44,L;A(F)(L*1),L;K	L,L;Y	ac;C	8(M),X;A(F)(X*1),X;C	8(G),Z;A	80(E),d;C-16(d),J;A(F)(Z*1),H;A	J,80(E);K	X,X;T	a8;U	J,J;V	ab;a8:C	4(L),Z;A(F)(Z*1),Z;K	Z,Z;T	a9;U	J,J;V	ab;a9:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	Q,100a;A	L,92a;A	X,84a;A	H,76a;A	d,108a;C	16(L),Q;A(F)(Q*1),J;A	X,G;A	S,M;U	N,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn15169(SB);D 32a,E;A	108a,Q;R$-4,Q;A	92a,J;A	84a,G;A	96a,M;A	76a,H;A	E,N
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn15170(SB);D 32a,E
B	m+0(FP),F
B	32(F),Q;A	108a,L;C-4(L),S;A(S)(Q*1),S;K	S,S;T	aa;B	F,E
A	l1+12(FP),G
A	l2+16(FP),M
A	96a,S;A	L,d;U	J,J;B	Q,F;A	100a,Q;V	ab;aa:C	16(E),S;A(S)(Q*1),S;B	F,E
A	l1+12(FP),G
A	l2+16(FP),M
A	L,d;A	S,J;B	Q,F;A	100a,Q;A	96a,S;ab:A	d,80(E);K	J,J;T	ak;ac:R$48,Q;A(F)(Q*1),Q;K	Q,Q;T	ad;U	G,G;V	al;ad:R$44,Q;A(F)(Q*1),Q;K	Q,Q;T	ae;U	G,G;V	al;ae:C	8(M),L;A(F)(L*1),L;C	8(G),X;A	80(E),Z;C-16(Z),d;A(F)(X*1),H;A	d,80(E);K	L,L;T	af;U	G,G;V	ai;af:C	4(Q),X;A(F)(X*1),X;K	X,X;T	ag;U	G,G;V	ai;ag:A	Q,88a;A	L,80a;A	H,72a;A	Z,104a;R$16,Q;A(F)(Q*1),J;A	L,G;A	S,M;U	N,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn15169(SB);D 32a,E;A	104a,Q;R$-4,Q;A	88a,J;A	80a,G;A	96a,M;A	72a,H;A	E,N
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn15170(SB);D 32a,E
B	m+0(FP),F
B	32(F),Q;A	104a,L;C-4(L),S;A(S)(Q*1),S;K	S,S;T	ah;B	F,E;A	L,Z;U	G,G;B	Q,F;V	ai;ah:C	16(E),G;A(G)(Q*1),G;B	F,E;A	L,Z;B	Q,F;ai:A	Z,80(E);K	G,G;T	aj;U	G,G;V	al;aj:A	G,J;ak:C	40(J),G;A(G)(F*1),G;R$-3,G;I	G,$2;Aq	CL;W	CL,G;al:A	G,E
A E,r0+24(FP)
c

TEXT ·Fn15594(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
AM	AL,(E);K	J,J;Y	a1;B	32(E),G;A	J,F;W(F)(G*1),F;K	F,F;Y	a0;U	E,E;V	a3;a0:U	E,E
A E,r0+16(FP)
c
a1:A$-1,E
A E,r0+16(FP)
c
a2:A	J,E;A	M,J;a3:AE	DL,H;C	1(J),M;K	H,H;AO	a5;A	M,H;l	G,H;AE(H),H;I	H,$-65;AK	aa;A	F,H;n$224,F;C	2(J),M;I	F,$224;T	a5;A	M,F;l	G,F;AE(F),F;I	F,$-65;AK	a9;A	H,F;n$240,H;I	H,$240;T	a4;n$248,F;I	F,$240;T	a7;C	3(J),F;l	G,F;AE(F),F;I	F,$-65;AK	a6;C	4(J),M;V	a5;a4:C	3(J),M;a5:A	M,F;W(F)(G*1),F;C	1(E),J;K	F,F;T	a2;V	a8;a6:A$-1,G;V	ab;a7:A$-1,G;V	ab;a8:K	J,J;A$0,G;Aa	J,G;V	ab;a9:A$-1,G;V	ab;aa:A$-1,G;ab:A	G,E
A E,r0+16(FP)
c

TEXT ·Fn15636(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);A	J,H;AH	G,H;K	H,H;T	a5;B	32(E),H;l	·_consts+928(SB),H;D(H),H;B	64(E),M;j	M,H;w	ab;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),J;j	N,J;T	aa;B(F),G;A$96,J;k$-32;P	G;k$32
B	m+0(FP),G
I	40(G),$0;T	a6;K	E,E;T	a0;U	E,E;V	a7;a0:A	E,60a;B	32(G),F;B	F,64a;C	16(E),J;B	G,E;U	G,G;A$76,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB);A	60a,J;A	J,F;B$55834574848,H;B	64a,N;B	H,(N)(F*1);C	40(J),F;A$1,(N)(F*1);C	8(J),F;B$0,(N)(F*1);C	92(J),F;A$160,(N)(F*1);C	76(J),F;A$1,(N)(F*1);C	32(J),F;A	J,(N)(F*1)
B	m+0(FP),E
A$8792282,G;A$9251110,M;A$8997520,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn15361(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;B	32(F),H;K	E,E;Y	a3;B	·_consts+936(SB),M;A(M)(H*1),M;K	M,M;Y	a2;B	·_consts+944(SB),M;A(M)(H*1),M;K	M,M;Y	a1;A$28160044,E;A	60a,G;V	a4;a1:A	60a,E
A E,r0+16(FP)
c
a2:A	60a,E
A E,r0+16(FP)
c
a3:A$27899024,E;U	G,G;a4:A	E,M;l	M,H;D(H),H;B	64(F),M;j	M,H;w	a9;B	56(F),M;u$4,H;B(H)(M*1),E;B	8(H)(M*1),H;B	Ty0(SB),J;j	E,J;T	a8;A	G,56a;B(H),G;B	F,E;A	60a,J;B	H,F;k$-32;P	G;k$32
B	m+0(FP),G
I	40(G),$0;T	a6;A	56a,E
A E,r0+16(FP)
c
a5:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn15635(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:U	E,E
A E,r0+16(FP)
c
a7:
A E,r0+16(FP)
c
a8:B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	N,E;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);AR	E,E

TEXT ·Fn15696(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
AM	AL,(E);K	J,J;Y	a1;B	32(E),G;C	64(J),F;A(F)(G*1),H;K	H,H;Y	a1;C	4(J),M;A(M)(G*1),M;K	M,M;T	a2;C	20(J),H;A(H)(G*1),M;K	M,M;Y	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	F,44a;A	H,40a;V	a4;a0:U	H,H;V	a2;a1:U	H,H;a2:A	H,E
A E,r0+16(FP)
c
a3:B	G,E
A	l0+8(FP),J
A	40a,H;B	F,G;A	44a,F;a4:A(G)(H*1),M;C	212(M),N;A(N)(G*1),N;A(G)(F*1),Q;I	N,$1;AK	a7;K	Q,Q;Y	a5;C	24(Q),N;A(N)(G*1),N;K	N,N;T	a6;A	Q,N;V	ad;a5:R$56,M;A(M)(G*1),M;C	72(J),N;A(N)(G*1),N;I	N,M;AK	ac;A	J,M;A(M)(G*1),G;I	G,$3;Y	ab;B	M,48a;B E,(f);A J,8a;P ·gcasmFwdFn15695(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	aa;B	32(G),F;K	E,E;AV	a9;B	48a,H;A(H)(F*1),H;I	H,$3;T	a3;V	a8;a6:A	Q,H;V	a2;a7:A	Q,H;V	a2;a8:A	44a,G;A(G)(F*1),E
A E,r0+16(FP)
c
a9:
A	l0+8(FP),G
R$16,G;A$6,(F)(G*1);B	48a,G;A$2,(F)(G*1);V	a1;aa:U	E,E
A E,r0+16(FP)
c
ab:A	Q,H;V	a2;ac:A	Q,H;V	a2;ad:R$20,Q;A(Q)(G*1),Q;K	Q,Q;Y	ae;C	24(Q),L;A(L)(G*1),L;K	L,L;Y	ad;A	N,H;V	a2;ae:A	N,Q;V	a5

TEXT ·Fn1570(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;A(F)(G*1),H;K	H,H;T	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B	F,72a;B	·_consts+104(SB),F;A(F)(G*1),G;A	G,56a;B E,(f);P ·gcasmFwdFn11440(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a2;A	E,60a;B	32(G),F;C	16(E),H;A$28,(F)(H*1);C	8(E),H;B$0,(F)(H*1);A	E,H;B	H,64a;B$94489280513,N;B	N,(F)(H*1);C	48(E),H;t$0,(F)(H*1);B	·_consts+112(SB),H;B(H)(F*1),H;C	20(E),N;B	H,(F)(N*1);B	·_consts+120(SB),H;B(H)(F*1),H;C	28(E),N;B	H,(F)(N*1);B	·_consts+128(SB),H;B(H)(F*1),H;C	36(E),N;B	H,(F)(N*1);B	·_consts+136(SB),H;A(H)(F*1),H;C	44(E),N;A	H,(F)(N*1)
A	l0+8(FP),J
A	E,M;B	G,E;U	G,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn1571(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;B	32(F),G;C	16(E),H;A	56a,M;A	M,(G)(H*1);B	72a,H;A	E,(G)(H*1);A	60a,J;C	4(J),M;W(G)(M*1),M;AN$6,M;y	a0;A	E,H;V	a4;a0:B	64a,M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);I	N,$1;Y	a1;A	E,H;V	a4;a1:B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:U	E,E
A E,r0+16(FP)
c
a3:B	32(G),G;B	72a,F;A(F)(G*1),H;a4:A	H,E
A E,r0+16(FP)
c

TEXT ·Fn15845(SB),$64-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),H;C	48(J),M;A(M)(H*1),N;I	G,N;AO	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,36a;C(G)(G*2),Q;AI$3,Q;R$20,Q;A	G,F;V	a3;a0:A	G,(H)(M*1);K	G,G;AK	a1;C	44(J),E;A$0,(H)(E*1);a1:
c
a2:R$24,Q;A	L,G;a3:C	56(J),L;A(L)(H*1),L;C(Q)(L*1),S;C-16(S),S;A	S,S;W(H)(S*1),X;C(Q)(L*1),Z;AN$0,X;y	a6;A	Q,28a;B	S,48a;A	G,24a;C(Q)(L*1),N;C-4(N),N;A	N,N;A(H)(N*1),L;K	L,L;Y	a4;B	·_consts+96(SB),X;l	X,H;D(H),H;B	64(E),X;j	X,H;w	ac;B	56(E),X;u$4,H;B(H)(X*1),d;B	8(H)(X*1),H;B	Ty0(SB),X;j	d,X;T	ab;A	Z,32a;B	N,40a;B(H),G;A	L,J;B	H,F;P	G
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),H;A	24a,G
A	l1+12(FP),F
A	l0+8(FP),J
A	36a,M;B	40a,N;A	28a,Q;B	48a,S;A	32a,Z;a4:A$0,(H)(N*1);A	Z,N;A(H)(N*1),L;K	L,L;Y	a5;B	·_consts+96(SB),X;l	X,H;D(H),H;B	64(E),X;j	X,H;w	aa;B	56(E),X;u$4,H;B(H)(X*1),Z;B	8(H)(X*1),H;B	Ty0(SB),X;j	Z,X;T	a9;B	N,40a;B(H),G;A	L,J;B	H,F;P	G
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),H;A	24a,G
A	l1+12(FP),F
A	l0+8(FP),J
A	36a,M;B	40a,N;A	28a,Q;B	48a,S;a5:A$0,(H)(S*1);A$0,(H)(N*1);A(H)(M*1),N;a6:C	1(G),L;I	N,L;AK	a2;V	a8;a7:
c
a8:A	F,G;V	a0;a9:B	Z,E;B	X,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	d,E;B	X,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);AR	E,E

TEXT ·Fn16011(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),N;l	·_consts+928(SB),N;D(N),N;B	64(E),Q;j	Q,N;w	a7;B	56(E),Q;u$4,N;B(N)(Q*1),L;B	8(N)(Q*1),F;B	Ty2(SB),N;j	L,N;T	a6
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B(F),G;A$24,J;k$-32;P	G;k$32
B	m+0(FP),G
I	40(G),$0;T	a1;B	32(G),F;K	E,E;T	a0
A	l0+8(FP),Q
C	16(Q),L;A$2,(F)(L*1);C	20(Q),L;AA(F)(L*1);C	24(Q),L;A(L)(F*1),J;C	8(Q),L;A(F)(L*1),L;R$4,Q;A(Q)(F*1),M;B	G,E;A	L,G;A$16,H;U	N,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;T	a1;U	E,E
A E,r0+24(FP)
c
a0:A	E,68a;C	16(E),H
A	l3+20(FP),N
A	N,(F)(H*1);C	12(E),H
A	l2+16(FP),N
A	N,(F)(H*1);C	20(E),H;A$0,(F)(H*1);C	8(E),H
A	l1+12(FP),N
A	N,(F)(H*1);A	E,H;B$2000,(F)(H*1)
A	l0+8(FP),H
R$28,H;A(H)(F*1),H;R$16,H;A(H)(F*1),J;R$48,J;A	E,M;B	G,E;A$10,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn15932(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a1;K	E,E;AO	a3;B	32(F),Q
A	l0+8(FP),L
C	16(L),S;A$2,(Q)(S*1);C	20(L),S;AA(Q)(S*1);C	24(L),S;A(S)(Q*1),J;C	8(L),S;A(Q)(S*1),G;R$4,L;A(L)(Q*1),M;B	F,E;A$16,H;U	N,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn15147(SB)
B	m+0(FP),E
I	40(E),$0;T	a1;B	32(E),H;l	·_consts+96(SB),H;D(H),H;B	64(E),M;j	M,H;w	a5;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),J;j	N,J;T	a4;B(F),G;A	68a,J;k$-32;P	G;k$32
B	m+0(FP),G
I	40(G),$0;Y	a2;a1:U	E,E
A E,r0+24(FP)
c
a2:U	E,E
A E,r0+24(FP)
c
a3:A	68a,E
A E,r0+24(FP)
c
a4:B	N,E;B	Ty1(SB),G;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	L,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);AR	E,E

TEXT ·Fn16025(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),G;A	96(E),F;A	G,H;s	F,G;I	G,$65536;AV	a3;B	32(E),G;C-32(H),F;A	F,80(E);C	12(J),F;A(F)(G*1),F;K	F,F;Y	a2;C	16(J),H;A(H)(G*1),H;K	H,H;Y	a1;C	12(F),H;A(H)(G*1),H;K	H,H;Y	a0
B	E,m+0(FP)
A	F,44a;V	a6;a0:A$1,G;V	a5;a1:A$1,G;V	a5;a2:A$1,G;V	a5;a3:P Hp0(SB);a4:AR	E,E;V	a4;a5:R$32,80(E);A	G,E
A E,r0+16(FP)
c
a6:C	12(H),M;A(G)(M*1),N;A(N)(G*1),N;I	N,$2;Y	a7;I	N,$14;T	a8;a7:C	16(H),M;A(G)(M*1),M;K	M,M;AU	DIB;W	DIB,M;V	an;a8:A	80(E),N;A	96(E),Q;A	N,L;s	Q,N;I	N,$65536;AV	aq;C-32(L),N;A	N,80(E);A(M)(G*1),M;K	M,M;T	a9;A$1,J;V	al;a9:C	16(H),N;A(G)(N*1),N;K	N,N;T	aa;A$1,J;V	al;aa:C	12(M),N;A(N)(G*1),N;K	N,N;T	ab;A$1,J;V	al;ab:A	H,52a;A	M,40a;ac:C	12(N),Q;A(G)(Q*1),Q;A(Q)(G*1),Q;I	Q,$2;Y	ad;I	Q,$14;T	ae;ad:C	16(N),Q;A(G)(Q*1),Q;K	Q,Q;AU	R9B;W	R9B,Q;V	af;ae:A	N,48a;A	N,J;B E,(f);A J,8a;P ·Fn16025(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;K	E,E;AW	SIB;W	SIB,Q;B	G,E;A	52a,H;A	40a,M;A	48a,N;B	F,G;A	44a,F;af:A	M,L;A(G)(L*1),L;I	L,$7;T	ag;K	Q,Q;T	ah;V	ai;ag:K	Q,Q;T	ak;ah:R$8,N;A(N)(G*1),N;K	N,N;T	ac;V	aj;ai:A$1,J;V	al;aj:I	L,$7;AU	DIB;W	DIB,M;V	am;ak:U	J,J;al:A	J,M;am:R$32,80(E);K	M,M;AW	R8B;W	R8B,M;an:A	F,N;A(G)(N*1),N;I	N,$7;T	ao;K	M,M;T	ap;V	as;ao:K	M,M;T	au;ap:R$8,H;A(H)(G*1),H;K	H,H;T	a6;V	at;aq:P Hp0(SB);ar:AR	E,E;V	ar;as:A$1,G;V	a5;at:I	N,$7;AU	DL;W	DL,G;V	a5;au:U	G,G;V	a5

TEXT ·Fn16068(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	H,72a;C-64(H),F;A	F,N;l	32(E),N;A	F,80(E);A	G,(N);C-48(H),J;A	J,76a;A$43,G;A$9432401,M;A	F,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37958(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;A	E,56a;B	32(F),H
A	l0+8(FP),M
A	M,M;A(M)(H*1),J;A	J,64a;AA	J;A	J,60a;B	F,E;A$9433450,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	a0;A	72a,M;V	a1;a0:A	72a,M;C-47(M),N;A(H)(N*1),N;I	N,$3157552;Y	a4;a1:A	64a,N;A	N,N;W(N)(H*1),N;C-48(M),Q;W(Q)(H*1),Q;I	Q,N;Y	a2;s	N,Q;V	a5;a2:
A	l0+8(FP),Q
R$4,Q;A(Q)(H*1),H;A	56a,Q;C-3(Q),L;I	N,$45;A$1,N;A$-1,S;Ah	S,N;I	H,L;Y	a3;s	Q,H;C	3(H),Q;AT	N,Q;V	a5;a3:A	N,68a;A	76a,G;AH$1,G;B	F,E;A	60a,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;A	68a,Q;AT	E,Q
B	m+0(FP),F
A	72a,M;V	a5;a4:U	Q,Q;a5:A	M,80(F);A	Q,E
A E,r0+16(FP)
c
a6:U	E,E
A E,r0+16(FP)
c

TEXT ·Fn16088(SB),$64-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;B	32(E),M;I	H,$65536;AO	a0;P Hp0(SB);V	af;a0:C-32(N),H;A	H,80(E);K	J,J;Y	a9
B	E,m+0(FP)
A	J,l0+8(FP)
A	J,H;A(H)(M*1),H;K	H,H;Y	a1;A	H,J;B E,(f);A J,8a;P ·gcasmFwdFn15550(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),M
A	l0+8(FP),J
a1:C	4(J),H;A(H)(M*1),H;K	H,H;Y	a2;A	H,J;B E,(f);A J,8a;P ·gcasmFwdFn15476(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),M
A	l0+8(FP),J
a2:C	8(J),H;A(H)(M*1),H;K	H,H;Y	a3;A	H,J;B E,(f);A J,8a;P ·gcasmFwdFn15476(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),M
A	l0+8(FP),J
a3:C	32(J),H;A(H)(M*1),N;K	N,N;Y	a5;C	8(N),G;A(M)(G*1),G;K	G,G;Y	a4;C	36(J),F;A(M)(F*1),F;K	F,F;T	a4;A	H,52a;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn15366(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),G;A	52a,F;A(F)(G*1),N;C	8(N),F;A$0,(G)(F*1);a4:A	N,J;B E,(f);A J,8a;P ·gcasmFwdFn15304(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),M
A	l0+8(FP),J
a5:C	40(J),H;A(H)(M*1),H;K	H,H;Y	a6;A	H,J;B E,(f);A J,8a;P ·gcasmFwdFn15366(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),M
A	l0+8(FP),J
a6:C	24(J),H;A(H)(M*1),H;K	H,H;Y	a7;B	·_consts+96(SB),N;l	N,M;D(M),M;B	64(E),N;j	N,M;w	ae;B	56(E),N;u$4,M;B(M)(N*1),Q;B	8(M)(N*1),F;B	Ty0(SB),M;j	Q,M;T	ad;B(F),G;A	H,J;k$-24;P	G;k$24
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),M
A	l0+8(FP),J
a7:l	·_consts+96(SB),M;D(M),H;B	64(E),M;j	M,H;w	ac;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;j	N,H;T	ab;B(F),G;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;Y	aa;a8:
c
a9:B	E,G;aa:R$32,80(G)
c
ab:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	Q,E;B	M,J;B	Ty1(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:V	af

TEXT ·Fn16198(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);K	J,J;Y	ad;K	G,G;T	ac;B	32(E),F;R$12,J;A(J)(F*1),J;K	J,J;Y	ab;C	4(J),H;A(H)(F*1),H;K	H,H;Y	aa;C	4(H),M;A(M)(F*1),M;I	M,$20;AS	a9;D	M,G;A$1,N;AI	G,N;K$1823226,N;Y	a5;C	20(H),G;A(F)(G*1),E;K	E,E;Y	a4;C	4(E),G;A(G)(F*1),G;I	G,$1;T	a3;C	8(E),G;A(G)(F*1),G;A	G,J;W(J)(F*1),J;I	J,$32;Y	a2;I	G,$8497660;Y	a1;K	G,G;Y	a0;A$8497660,J;V	ai;a0:U	G,G;V	af;a1:A$1,G;V	af;a2:U	G,G;V	ae;a3:
A E,r0+16(FP)
c
a4:A	J,G;A(G)(F*1),E
A E,r0+16(FP)
c
a5:I	M,$2;T	a6;C	20(H),G;A(F)(G*1),G;V	ae;a6:I	M,$18;Y	a7;U	G,G;V	ae;a7:A	H,G;A(G)(F*1),G;K	G,G;Y	a8;C	4(G),J;A(J)(F*1),F;I	F,$18;T	ae;a8:U	E,E
A E,r0+16(FP)
c
a9:U	G,G;V	ae;aa:U	G,G;V	ae;ab:U	G,G;V	ae;ac:U	G,G;V	ae;ad:U	G,G;ae:A	G,E
A E,r0+16(FP)
c
af:K	G,G;Y	ag;U	G,G;V	ae;ag:
A E,r0+16(FP)
c
ah:AA	G;AA	J;ai:A	G,H;W(H)(F*1),H;A	J,M;W(M)(F*1),M;I	M,H;T	aj;K	H,H;T	ah;A$1,G;V	af;aj:U	G,G;V	af

TEXT ·Fn16200(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);K	J,J;Y	ad;B	32(E),F;R$12,J;A(J)(F*1),J;K	J,J;Y	ac;K	G,G;Y	ab;A	J,J;A(J)(F*1),E;C	12(E),J;A(J)(F*1),J;I	J,G;Y	aa;I	G,E;Y	a9;C	4(G),J;A(J)(F*1),J;I	J,$20;AS	a8;D	J,H;A	G,E;B	H,G;A$1,M;AI	G,M;K$1823226,M;Y	a5;C	20(E),G;A(F)(G*1),G;K	G,G;Y	a4;C	4(G),J;A(J)(F*1),J;I	J,$1;T	a3;R$8,G;A(G)(F*1),G;A	G,J;W(J)(F*1),J;I	J,$32;Y	a2;I	G,$8497660;Y	a1;K	G,G;Y	a0;A$8497660,J;V	ai;a0:U	G,G;V	ag;a1:A$1,G;V	ag;a2:U	G,G;V	ae;a3:A	G,E
A E,r0+16(FP)
c
a4:U	G,G;V	ae;a5:I	J,$2;Y	af;I	J,$18;Y	a6;U	G,G;V	ae;a6:A	E,G;A(G)(F*1),G;K	G,G;Y	a7;C	4(G),J;A(J)(F*1),F;I	F,$18;T	ae;a7:U	E,E
A E,r0+16(FP)
c
a8:U	G,G;V	ae;a9:U	G,G;V	ae;aa:
A E,r0+16(FP)
c
ab:C	4(J),G;A(F)(G*1),E
A E,r0+16(FP)
c
ac:U	G,G;V	ae;ad:U	G,G;ae:A	G,E
A E,r0+16(FP)
c
af:C	20(E),J;A(F)(J*1),G;V	ae;ag:K	G,G;Y	af;U	G,G;V	ae;ah:AA	G;AA	J;ai:A	G,H;W(H)(F*1),H;A	J,M;W(M)(F*1),M;I	M,H;T	aj;K	H,H;T	ah;A$1,G;V	ag;aj:U	G,G;V	ag

TEXT ·Fn16467(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);K	J,J;T	a0;U	E,E;V	a5;a0:B	32(E),F;A	J,L;A(L)(F*1),L;K	L,L;Y	a1;U	E,E;V	a5;a1:
B	E,m+0(FP)
C	4(J),L;A(L)(F*1),L;A	L,72a;C	1008(J),S;A(S)(F*1),S;C	1784(J),X;A(X)(F*1),Q;C	1000(J),M;C	1004(J),H;A	L,J;A	G,N;A	S,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn16398(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;T	a2;U	E,E;V	a5;a2:B	32(F),H;A	72a,M;R$4,M;A(M)(H*1),M;R$104,M;l	M,H;D(H),H;B	64(F),M;j	M,H;w	ad;B	56(F),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty9(SB),J;j	N,J;T	ac;A	E,76a;B(H),G;B	F,E;B	H,F;k$-40;P	G;k$40
B	m+0(FP),G
I	40(G),$0;T	a4;K	E,E;AP	a3;B	32(G),F;A	76a,J;A	J,H;A(F)(H*1),H;K	H,H;AP	a6;U	E,E;U	M,M;V	a8;a3:A$1,E;V	a5;a4:U	E,E
A E,r0+16(FP)
c
a5:
A E,r0+16(FP)
c
a6:B	G,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;A$9133944,J;A$3587,G;A$8459100,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;A$20,J;A$185,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;U	E,E;V	a5;a7:A	Q,E;a8:K	E,E;AO	a9;U	N,N;V	ab;a9:I	H,E;AK	aa;U	N,N;V	ab;aa:C	4(J),N;A(N)(F*1),N;C(N)(E*4),N;A	N,N;A(N)(F*1),N;ab:R$32,N;A(N)(F*1),N;C	1(E),Q;I	N,$772;SETLT	R8B;W	R8B,N;R	N,M;I	H,Q;AK	a7;K	M,M;Y	a6;A$1,E;V	a5;ac:B	N,E;B	Ty1(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);AR	E,E

TEXT ·Fn16695(SB),$56-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	4(G),H;A(F)(H*1),H;I	H,$20;T	a0;C	2496(J),H;A(H)(F*1),H;K	H,H;Y	a6;V	a2;a0:I	H,$21;T	a1;C	2604(J),H;A(H)(F*1),H;K	H,H;T	a2;V	a6;a1:I	H,$23;T	a6;a2:A	G,H;A(H)(F*1),H;I	H,$771;T	a5;R$8,G;A(G)(F*1),G;I	G,$16641;y	a3;A$1,E;V	a4;a3:B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$9129127,J;A$274,G;A$8677749,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a7
A	l0+8(FP),J
A$22,G;A$150,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16699(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;U	E,E;a4:
A E,r0+16(FP)
c
a5:B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$9129127,J;A$268,G;A$8677749,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a7
A	l0+8(FP),J
A$50,G;A$267,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16699(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;U	E,E
A E,r0+16(FP)
c
a6:B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$9129127,J;A$263,G;A$8677749,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a7
A	l0+8(FP),J
A$10,G;A$443,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16699(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+16(FP)
c
a8:U	E,E
A E,r0+16(FP)
c

TEXT ·Fn16830(SB),$88-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
B	32(E),F;C	8(G),H;A(H)(F*1),N;I	N,$2;AG	a1;A	G,Q;A(Q)(F*1),L;A	L,S;W(S)(F*1),S;C	1(L),X;W(X)(F*1),X;AI$8,S;AH	X,S;R$-2,N;I	S,N;T	a1;A	L,68a;A	S,72a;C(S)(L*1),N;C	2(N),N;A	N,(F)(Q*1);A$0,(F)(H*1);C	2240(J),H;A	H,76a;A(H)(F*1),J;A$8835380,G;A$487,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),F;A	76a,N;B$0,(F)(N*1);A	72a,G;K	G,G;T	a0;A$1,E;V	a2;a0:A	68a,J;R$2,J;A$8835380,M;A$496,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18843(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;B	32(F),G;A	76a,J;A	E,(G)(J*1);K	E,E;T	a4;B	F,E;a1:B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;A$9121362,J;A$2331,G;A$8957521,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a3
A	l0+8(FP),J
A$50,G;A$159,M;U	H,H;A	H,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;T	a3;U	E,E;a2:
A E,r0+32(FP)
c
a3:U	E,E
A E,r0+32(FP)
c
a4:
A	l0+8(FP),F
R$2244,F;A	72a,J;A	J,(G)(F*1);A$1,E
A E,r0+32(FP)
c

TEXT ·Fn16840(SB),$0-12
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),E;C	4(J),G;A(G)(E*1),G;K	G,G;Y	a0;A	J,F;A	G,J;n$3,G;A(E)(F*1),F;I	J,$4;AG	a1;n$-4,J;V	a5;a0:
c
a1:R$12,F;V	a3;a2:AJ	G;R$36,F;a3:A	F,J;n$-4,(E)(J*1);I	G,$1;T	a2;V	a0;a4:R$-4,J;a5:C	12(F),H;A	H,H;n$-4,(E)(H*1);C	48(F),H;A	H,H;n$-4,(E)(H*1);C	84(F),H;A	H,H;n$-4,(E)(H*1);C	120(F),H;A	H,H;n$-4,(E)(H*1);R$144,F;I	J,$4;T	a4;K	G,G;T	a1;V	a0

TEXT ·Fn16870(SB),$88-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
B	32(E),F;A	80(E),H;C-16(H),N;A	N,80(E);C	608(J),N;A(N)(F*1),N;C	16(N),Q;W(Q)(F*1),Q;AN$2,Q;AG	a0;R$20,N;W(N)(F*1),N;AN$3,N;y	a8;a0:C	2152(J),N;A(F)(N*1),N;K	N,N;Y	a8
A	J,l0+8(FP)
A	H,76a;C	2144(J),N;A(N)(F*1),N;C-4(H),Q;C-8(H),L;K	N,N;Y	a1;A	Q,Q;A	N,(F)(Q*1);C	2140(J),N;A(N)(F*1),N;A	L,Q;A	N,(F)(Q*1);V	a3;a1:C	2012(J),N;W(N)(F*1),N;AN$4,N;y	a2;A	Q,N;A$24119628,(F)(N*1);C	1784(J),N;A(N)(F*1),N;R$18,N;W(N)(F*1),N;A	L,Q;K$3,N;A$3,N;A$2,M;z	M,N;A	N,(F)(Q*1);V	a3;a2:A	Q,N;A$24119631,(F)(N*1);A	L,N;A$1,(F)(N*1);a3:
B	E,m+0(FP)
A	G,l1+12(FP)
A	G,J;A$11,G;A$2,M;B E,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	a5;B	F,E
A	l1+12(FP),J
A$2,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18859(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	a5;B	32(F),N;A	76a,Q;C-4(Q),L;A(L)(N*1),G;R$-8,Q;A(Q)(N*1),M;B	F,E
A	l1+12(FP),J
A$1,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18873(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	a5;B	F,E
A	l1+12(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn18860(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;K	E,E;Y	a4;B	G,E;A	76a,H;A$1,G;V	a9;a4:B	G,F;a5:B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A$9123752,J;A$1670,G;A$8543335,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a6
A	l0+8(FP),J
A$80,G;A$786691,M;U	H,H;A	H,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:U	E,E
A E,r0+32(FP)
c
a7:B	F,E;A	76a,H;U	G,G;V	a9;a8:A$2,G;a9:A	H,80(E);A	G,E
A E,r0+32(FP)
c

TEXT ·Fn16873(SB),$88-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
AM	AL,(E);I	M,$16384;T	a0;A$2,E;V	a9;a0:B	32(E),F;C	2108(J),H;A(F)(H*1),F;K	F,F;T	a1;A$2,E;V	a9;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn16974(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a2;A$2,E;V	a9;a2:A	E,72a;B	F,E
A	l1+12(FP),J
A$5,G;A$2,M;B E,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a3;A$1778,E;V	a6;a3:B	F,E
A	l1+12(FP),J
A$2,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18859(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a4;A$1778,E;V	a6;a4:B	32(F),H
A	l0+8(FP),J
C	12(J),N;A(N)(H*1),N;C	116(N),Q;A(Q)(H*1),Q;R$40,Q;W(H)(Q*1),Q;AN$3,Q;AG	a5;A	N,N;A(N)(H*1),H;I	H,$772;AV	a5;I	H,$65536;Y	a5;B	F,E;A	72a,G
A	l1+12(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16989(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;Y	ab;a5:B	F,E
A	l1+12(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn18860(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;K	E,E;T	aa;B	G,F;A$1793,E;a6:A	E,76a;B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$9123752,J;A	76a,G;A$8461578,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a7
A	l0+8(FP),J
A$80,G;A$786691,M;U	H,H;A	H,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+32(FP)
c
a8:U	E,E;a9:
A E,r0+32(FP)
c
aa:A$1,E
A E,r0+32(FP)
c
ab:U	E,E
A E,r0+32(FP)
c

TEXT ·Fn16882(SB),$80-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
B	32(E),F;A	80(E),H;C-48(H),N;A	N,80(E);B	·_consts+952(SB),Q;A(Q)(F*1),Q;C-16(H),L;A	Q,(F)(L*1);B	·_consts+960(SB),Q;B(Q)(F*1),Q;C-24(H),L;B	Q,(F)(L*1);B	·_consts+968(SB),Q;B(Q)(F*1),Q;C-32(H),L;B	Q,(F)(L*1);B	·_consts+976(SB),Q;B(Q)(F*1),Q;C-40(H),L;B	Q,(F)(L*1);B	·_consts+984(SB),Q;B(Q)(F*1),Q;A	N,L;B	Q,(F)(L*1);C	608(J),Q;A(Q)(F*1),Q;R$12,Q;A(Q)(F*1),Q;n$65534,Q;I	Q,$128;Y	a0;A$2,G;V	a8;a0:K	J,J;T	a1;U	F,F;V	a3;a1:A	J,Q;A(F)(Q*1),Q;K	Q,Q;Y	a2;U	F,F;V	a3;a2:C	2008(J),Q;B(Q)(F*1),F;a3:AN$31,F;AG	a4;A$2,G;V	a8;a4:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,68a;A	G,J;A	N,G;A$36,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18872(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	a5;B	F,E;A	68a,H;A$1,G;V	a8;a5:B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A$9123752,J;A$2232,G;A$8835730,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a6
A	l0+8(FP),J
A$80,G;A$786691,M;U	H,H;A	H,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:U	E,E
A E,r0+32(FP)
c
a7:B	F,E;A	68a,H;U	G,G;a8:A	H,80(E);A	G,E
A E,r0+32(FP)
c

TEXT ·Fn16883(SB),$88-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
B	32(E),F;I	M,$8192;T	a5;B	·_consts+312(SB),H;R	J,H;A(H)(F*1),F;K	F,F;Y	a4;A	G,J;A$42,G;A$2,M;B E,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;T	a0;A$2251,E;V	a9;a0:B	F,E
A	l1+12(FP),J
A$2,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18859(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;T	a1;A$2251,E;V	a9;a1:B	32(F),H;B	·_consts+312(SB),N
A	l0+8(FP),Q
R	Q,N;A(H)(N*1),G;B	F,E
A	l1+12(FP),J
A$4,M;B E,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;T	a2;A$2251,E;V	a9;a2:B	F,E
A	l1+12(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn18860(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	aa;K	E,E;T	a3;B	G,F;A$2251,E;V	a9;a3:A$1,E
A E,r0+32(FP)
c
a4:A$2,E
A E,r0+32(FP)
c
a5:C	2232(J),H;A(H)(F*1),F;I	F,$2;Y	a6;A$2,E;V	ac;a6:A	G,J;A$42,G;A$2,M;B E,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;T	a7;A$2264,E;V	a9;a7:B	F,E
A	l1+12(FP),J
A$2,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18859(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;T	a8;A$2264,E;V	a9;a8:B	F,E
A	l1+12(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn18860(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	aa;K	E,E;T	ad;B	G,F;A$2264,E;a9:A	E,76a;B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;A$9123752,J;A	76a,G;A$9143073,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	aa
A	l0+8(FP),J
A$80,G;A$786691,M;U	H,H;A	H,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:U	E,E
A E,r0+32(FP)
c
ab:U	E,E;ac:
A E,r0+32(FP)
c
ad:A$1,E
A E,r0+32(FP)
c

TEXT ·Fn16970(SB),$88-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
AM	AL,(E);C	64(H),J;A	J,64a;A$9133899,G;A$2795,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18826(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;K	E,E;Y	a1;B	32(F),H
A	l0+8(FP),N
C	284(N),Q;B(Q)(H*1),Q;C	24(E),L;B	Q,(H)(L*1);C	276(N),Q;B(Q)(H*1),Q;C	16(E),L;B	Q,(H)(L*1);C	268(N),Q;B(Q)(H*1),Q;C	8(E),L;B	Q,(H)(L*1);C	260(N),Q;B(Q)(H*1),Q;A	E,L;B	Q,(H)(L*1);C	228(N),Q;B(Q)(H*1),Q;C	32(E),L;B	Q,(H)(L*1);C	236(N),Q;B(Q)(H*1),Q;C	40(E),L;B	Q,(H)(L*1);C	244(N),Q;B(Q)(H*1),Q;C	48(E),L;B	Q,(H)(L*1);R$252,N;B(N)(H*1),N;C	56(E),Q;B	N,(H)(Q*1)
A	l3+20(FP),M
K	M,M;Y	a0;A	E,68a;B	H,72a;C	64(E),J;B	F,E
A	l2+16(FP),G
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	68a,E;B	72a,H;a0:
A	l1+12(FP),G
A	G,G;A	E,(H)(G*1);A	64a,E
A E,r0+24(FP)
c
a1:B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;A$9133899,J;A$2798,G;A$8602214,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a2
A	l0+8(FP),J
A$80,G;A$524303,M;U	H,H;A	H,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:U	E,E
A E,r0+24(FP)
c
a3:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn17039(SB),$88-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),F;A	F,56a;R$-16,F;A	F,80(E);U	M,M;A	J,F;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17060(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a8;K	E,E;T	a0;A	56a,J;U	G,G;V	ab;a0:A	E,60a
A	l2+16(FP),H
K	H,H;Y	a1;B	32(F),N;A	H,H;A(H)(N*1),Q;K	Q,Q;T	a4;B	H,72a;B	F,E;A$24126376,J;B E,(f);A J,8a;P ·gcasmFwdFn17099(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a8;K	E,E;Y	a2;B	32(G),N;B	72a,F;A	E,(N)(F*1);B	G,F;A	E,Q;A	60a,E;V	a4;a1:B	F,E;A$24126376,J;B E,(f);A J,8a;P ·gcasmFwdFn17099(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a8;K	E,E;T	a3;a2:B	G,E;A	60a,J;B E,(f);A J,8a;P ·gcasmFwdFn17052(SB)
B	m+0(FP),G
I	40(G),$0;T	a8;B	G,F;A	56a,J;U	G,G;V	ab;a3:B	32(G),N;B	G,F;A	E,Q;A	60a,E;a4:A	56a,J;C-4(J),H;A	Q,(N)(H*1);A	Q,L;A(N)(L*1),L;I	L,$1;Y	a5;I	L,$5;T	a6;a5:A	Q,G;V	aa;a6:C	4(Q),L;A(N)(L*1),L;K	L,L;T	a7;A	Q,G;V	aa;a7:A	H,68a;A	Q,64a;R$-4,J;B	F,E;U	G,G;A	G,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17097(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:U	E,E
A E,r0+24(FP)
c
a9:B	32(F),N;A	68a,G;A(G)(N*1),Q;A	60a,E;A	64a,G;A	56a,J;aa:C	4(Q),H;A	E,(N)(H*1);A	Q,H;A$16,(N)(H*1);ab:A	J,80(F);A	G,E
A E,r0+24(FP)
c

TEXT ·Fn1730(SB),$112-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
A	80(E),Q;A	96(E),L;A	Q,S;s	L,Q;I	Q,$65536;AV	a3
B	E,m+0(FP)
B	32(E),Q;C-32(S),L;A	L,80(E);C-8(J),L;A	L,L;A(L)(Q*1),S;K	S,S;Y	a5
A	N,l4+24(FP)
K	H,H;Y	a0;A	H,X;A(X)(Q*1),X;I	X,S;T	a0;C	4(H),X;A(X)(Q*1),X;K	X,X;T	a8;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	L,96a;C	8(G),X;B(X)(Q*1),Z;Ag	Z,Z;T	a1;A	S,80a;A	X,84a;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),Q;A	84a,G;B(G)(Q*1),Z
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
B	96a,L;A	80a,S;a1:C	16(S),X;A(Q)(X*1),X;R$12,S;A(Q)(S*1),S;AH	Z,S;C(X)(S*4),S;A	S,S;A(S)(Q*1),S;I	S,$-1;Y	a2;C(X)(S*1),d;C	24(d),d;A	d,d;A(d)(Q*1),d;R	X,S;I	G,d;Y	af;A	X,72a;B	Z,88a;V	ag;a2:U	F,F;V	ab;a3:P Hp0(SB);a4:AR	E,E;V	a4;a5:B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn13554(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a7;a6:R$32,80(F)
A E,r0+32(FP)
c
a7:U	E,E
A E,r0+32(FP)
c
a8:A	X,H;l	Q,H;D(H),H;B	64(E),M;j	M,H;w	aa;B	56(E),M;u$4,H;B(M)(H*1),Q;B	8(M)(H*1),F;B	Ty7(SB),H;j	Q,H;T	a9;B(F),H;R$-16,J;A	N,G;k$-40;P	H;k$40
B	m+0(FP),H
I	40(H),$0;T	a7;K	E,E
A	l4+24(FP),E
A$28089048,G;z	G,E;B	H,F;V	a6;a9:B	Q,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:K	F,F;Y	ac;A	F,S;A(Q)(S*1),S;K	H,H;V	ad;ac:K	H,H;A$0,S;ad:Y	ae;A(Q)(L*1),L;C	8(H),X;A$0,(Q)(X*1);C	4(H),X;A	S,(Q)(X*1);A	H,X;A	L,(Q)(X*1);ae:K	S,S;Y	a5;A	S,X;V	a8;af:A	S,F;V	ab;ag:C	16(S),F;B(Q)(F*1),F;j	F,Z;T	ai;K	d,d;Y	ai;C	16(d),F;A(Q)(F*1),F;C	16(G),J;A(Q)(J*1),J;I	J,F;Y	ah
A	l0+8(FP),J
V	ai;ah:A	S,76a;C	20(d),J;R$20,G;A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);D 24a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	ak;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
B	96a,L;A	76a,S;A	72a,X;B	88a,Z;B	H,Q
A	l3+20(FP),H
ai:R$12,S;A(Q)(S*1),S;I	S,$-1;Y	aj;C(S)(X*1),d;C	24(d),d;A	d,d;A(Q)(d*1),d;R	X,S;I	G,d;T	ag;V	af;aj:U	F,F;V	ab;ak:B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
B	96a,L;B	H,Q;A	76a,S
A	l3+20(FP),H
V	af

TEXT ·Fn1737(SB),$96-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;R$4,J;A(J)(F*1),J;K	J,J;Y	a3;R$4,G;A(G)(F*1),G;K	G,G;Y	a3;C	4(J),H;A(H)(F*1),H;K	H,H;T	a0;A$10401464,H;a0:
B	E,m+0(FP)
A	J,52a;A	G,56a;C	4(G),M;A(M)(F*1),N;K	N,N;T	a1;A	M,68a;A	H,64a;B E,(f);P ·gcasmFwdFn11435(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),F;B	·_consts+144(SB),J;A(J)(F*1),J;C	8(E),H;A	J,(F)(H*1);B	·_consts+152(SB),J;B(F)(J*1),J;A	E,H;B	J,(F)(H*1);A	68a,J;A	E,(F)(J*1);A	56a,G;A	52a,J;A	64a,H;A	E,N
B	m+0(FP),E
a1:C	4(H),M;q(F)(M*1),M;C	4(N),Q;AZ	M,(F)(Q*1);C	6(H),M;W(M)(F*1),M;C	6(N),Q;t	DIB,(F)(Q*1);C	7(H),M;A(F)(M*1),M;C	7(N),Q;A	M,(F)(Q*1);A	H,H;A(F)(H*1),M;K	M,M;Y	a2;A	N,60a;B	H,80a;B E,(f);P ·gcasmFwdFn11440(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),F;A	60a,N;A	N,N;B	N,72a;A	E,(F)(N*1);A	E,J;U	M,M;A	M,H;B	G,E;A	H,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13253(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;B	72a,H;A(F)(H*1),J;B	80a,H;A(F)(H*1),G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13322(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),F;A	56a,G;A	52a,J;a2:C	24(J),E;W(F)(E*1),E;C	24(G),H;t	AL,(F)(H*1);C	16(J),E;A(F)(E*1),E;R$16,G;A	E,(F)(G*1);a3:
c
a4:
c

TEXT ·Fn1748(SB),$72-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
A	80(E),M;A	M,56a;C-32(M),F;B	32(E),N;A	F,80(E);K	G,G;Y	a3
A	J,l0+8(FP)
A	H,l3+20(FP)
C	8(G),F;W(N)(F*1),F;I	F,$10;T	a0;A	G,F;A(F)(N*1),G;R$8,G;a0:A	G,60a;C-8(M),F;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn1766(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a5;B	32(F),N;K	E,E;T	a2;A	56a,G;C-8(G),H;B(N)(H*1),H;A$2147483648,Q;j	H,Q;y	a1
A	l0+8(FP),Q
R$-16,Q;A	Q,Q;A(N)(Q*1),J;C	52(J),Q;A(Q)(N*1),Q;R$4,Q;l	Q,N;D(N),N;B	64(F),Q;j	Q,N;w	a7;B	56(F),Q;u$4,N;B(Q)(N*1),E;B	8(Q)(N*1),N;B	Ty10(SB),Q;j	E,Q;T	a6;B(N),Q;B	F,E;B	H,G
A	l3+20(FP),M
B	N,F;k$-24;P	Q;k$24
B	m+0(FP),H
I	40(H),$0;T	a5;B	H,F
A	l3+20(FP),E
V	a4;a1:C-16(G),H;A$2147483647,(N)(H*1);R$-16,G;B	F,E;A$9102204,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;T	a5;U	E,E;V	a4;a2:
A	l0+8(FP),Q
R$-16,Q;A	Q,Q;A(N)(Q*1),J;A	60a,Q;A	Q,Q;A(Q)(N*1),G;B	F,E;U	M,M
A	l3+20(FP),H
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn1674(SB)
B	m+0(FP),F
I	40(F),$0;T	a5
A	l3+20(FP),E
V	a4;a3:C	16(J),H;A(H)(N*1),H;R$4,H;A(H)(N*1),H;A	F,Q;A	H,(N)(Q*1);U	J,J;A$8506863,G;A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a5;U	E,E;a4:A	56a,G;A	G,80(F)
A E,r0+24(FP)
c
a5:U	E,E
A E,r0+24(FP)
c
a6:B	Q,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);AR	E,E

TEXT ·Fn17532(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),F;C-16(F),H;B	32(E),N;A	H,80(E);I	F,$4;Y	a0;C-4(F),H;A	M,M;A(M)(N*1),M;A	H,H;A	M,(N)(H*1);a0:
B	E,m+0(FP)
A	F,60a;C-4(F),G;A(G)(N*1),J;B E,(f);A J,8a;P ·gcasmFwdFn19065(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a3;A	E,64a;B	G,E
A	l1+12(FP),J
A$520,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17222(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a3;K	E,E;T	a4;a1:B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;A$9133598,J;A$472,G;A$8425530,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;A$46,J;A$131,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;T	a3;U	E,E;a2:A	60a,G;A	G,80(F)
A E,r0+24(FP)
c
a3:U	E,E
A E,r0+24(FP)
c
a4:A	E,68a;A	60a,H;R$-8,H;A	E,J;A$120,G;U	M,M;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17205(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),F;A	60a,H;C-8(H),M;A(M)(F*1),G;K	G,G;T	a5;U	M,M;V	a6;a5:A	G,M;A(F)(M*1),M;a6:A	M,M;A(M)(F*1),M;A	64a,N;I	M,N;Y	ab;K	G,G;T	a7;U	M,M;V	a8;a7:A	G,M;A(F)(M*1),M;a8:R$4,M;A(M)(F*1),M;I	M,N;Y	ab;A	68a,M;K	M,M;T	a9;U	F,F;V	aa;a9:R$44,M;A(M)(F*1),F;aa:A	F,J;A$520,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17222(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a3;K	E,E;T	a4;V	a1;ab:
A	l0+8(FP),J
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17999(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a3;V	a2

TEXT ·Fn17662(SB),$72-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	40(J),H;A(H)(F*1),J;C	40(G),H;A(H)(F*1),G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17312(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;T	a0;U	E,E;V	a6;a0:B	32(F),H
A	l0+8(FP),M
R$68,M;A	M,60a;A(M)(H*1),J
A	l1+12(FP),M
R$68,M;A(M)(H*1),G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17312(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;T	a1;U	E,E;V	a6;a1:B	32(F),H
A	l0+8(FP),M
R$72,M;A	M,56a;A(M)(H*1),J
A	l1+12(FP),M
R$72,M;A(M)(H*1),G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17312(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;T	a2;U	E,E;V	a6;a2:B	32(F),G
A	l1+12(FP),F
C	44(F),H;A(H)(G*1),E
A	l0+8(FP),H
C	44(H),M;A	M,52a;A	E,(G)(M*1);C	48(F),M;A(M)(G*1),M;C	48(H),N;A	M,(G)(N*1);C	52(F),M;A(M)(G*1),M;C	52(H),N;A	M,(G)(N*1);C	56(F),M;A(M)(G*1),M;C	56(H),N;A	M,(G)(N*1);C	60(F),M;A(M)(G*1),M;C	60(H),N;A	M,(G)(N*1);R$64,F;A(F)(G*1),F;R$64,H;A	F,(G)(H*1);A	60a,F;A(F)(G*1),G;A	G,48a;R$31,E;A$32,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E;A	48a,J;A	E,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17313(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a5;K	E,E;T	a3;U	E,E;V	a6;a3:B	32(G),G;A	56a,F;A(F)(G*1),F;A	F,44a;A	52a,F;A(F)(G*1),E;R$31,E;A$32,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E;A	44a,J;A	E,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17313(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a5;K	E,E;Y	a4;B	32(G),G;A	60a,F;A(F)(G*1),F;C	4(F),J;A(J)(G*1),J;C	8(F),H;A(H)(G*1),M;I	M,J;AP	a7;A	F,F;A(F)(G*1),F;C(F)(J*4),F;V	ac;a4:U	E,E;V	a6;a5:U	E,E
A E,r0+16(FP)
c
a6:
A E,r0+16(FP)
c
a7:A	56a,F;A(F)(G*1),F;C	4(F),J;A(J)(G*1),J;C	8(F),H;A(H)(G*1),M;I	M,J;AP	a8;A	F,F;A(F)(G*1),F;C(F)(J*4),F;V	aa;a8:A$1,E;V	a6;a9:R$4,F;aa:A	F,M;A$0,(G)(M*1);AA	J;A(H)(G*1),M;I	M,J;AK	a9;V	a8;ab:R$4,F;ac:A	F,M;A$0,(G)(M*1);AA	J;A(H)(G*1),M;I	M,J;AK	ab;V	a7

TEXT ·Fn17822(SB),$80-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
A	80(E),F;A	96(E),Q;A	F,L;s	Q,F;B	32(E),Q;I	F,$65536;AO	a0;P Hp0(SB);V	ac;a0:
B	E,m+0(FP)
C-32(L),F;A	F,80(E);K	J,J;Y	a6;K	G,G;Y	a6;K	M,M;Y	a6;K	H,H;Y	a6
A	J,l0+8(FP)
A	G,l1+12(FP)
K	N,N;Y	a1;U	F,F;V	a2;a1:
A	M,l2+16(FP)
A	H,l3+20(FP)
C	104(J),G;A(G)(Q*1),J;B E,(f);A J,8a;P ·gcasmFwdFn17281(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;K	E,E;Y	a5
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),M
A	E,N;A	N,F
B	m+0(FP),E
a2:A	N,68a;A	F,64a;A	G,J;A	M,G;A	H,M;A	N,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17381(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;Y	a3;B	32(F),N
A	l0+8(FP),Q
C	40(Q),L;R$88,Q;l	N,Q;D(Q),Q;B	64(F),S;A(L)(N*1),M;j	S,Q;w	ab;B	56(F),N;u$4,Q;B(N)(Q*1),E;B	8(N)(Q*1),N;B	Ty8(SB),J;j	E,J;T	aa;B(N),Q;B	F,E
A	l1+12(FP),J
A	J,G;A	68a,H;B	N,F;k$-32;P	Q;k$32
B	m+0(FP),N
I	40(N),$0;T	a7;K	E,E;AU	CL;W	CL,G;V	a4;a3:B	F,N;U	G,G;a4:A	G,60a;B	N,E;A	64a,J;B E,(f);A J,8a;P ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;T	a7;A	60a,E;V	a9;a5:B	G,E;U	J,J;B E,(f);A J,8a;P ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;T	a7;U	E,E;V	a9;a6:B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$9120988,J;A$135,G;A$8784639,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$16,J;A$786690,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;U	J,J;B E,(f);A J,8a;P ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:U	E,E
A E,r0+32(FP)
c
a8:U	E,E;a9:R$32,80(G)
A E,r0+32(FP)
c
aa:B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:V	ac

TEXT ·Fn17840(SB),$104-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	20(G),H;A(H)(F*1),F;K	F,F;Y	a0;A$1,E;V	af;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,92a;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17777(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	ad;K	E,E;Y	a1;A$1,E;V	af;a1:
A	l2+16(FP),G
K	G,G;Y	a2;U	E,E;V	a3;a2:B	32(F),G
A	l0+8(FP),H
R$104,H;A(H)(G*1),J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn17281(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	ad;K	E,E;Y	ac;B	G,F;A	E,G;a3:A	G,88a;A	E,76a;B	F,E;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn17286(SB)
B	m+0(FP),E
I	40(E),$0;T	ad;A	88a,J;B E,(f);A J,8a;P ·gcasmFwdFn17288(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	ad;A	E,72a;B	G,E;A	88a,J;B E,(f);A J,8a;P ·gcasmFwdFn17288(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	ad;K	E,E;T	a4;B	32(G),F;U	E,E;V	a8;a4:A	E,80a
A	l0+8(FP),J
A	72a,M;A	E,H;A	88a,N;B	G,E
A	l1+12(FP),G
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn17776(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	ad;K	E,E;T	a5;B	32(F),G;B	G,F;U	E,E
B	m+0(FP),G
V	a8;a5:B	F,E
A	l0+8(FP),J
A	l1+12(FP),G
A	72a,M;A	80a,H;A	88a,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn17774(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	ad;B	32(F),G;K	E,E;T	a6;B	G,F;U	E,E
B	m+0(FP),G
V	a8;a6:A	92a,H;A(H)(G*1),H;K	H,H;Y	a7;B	G,F;A$1,E
B	m+0(FP),G
V	a8;a7:B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	ad;A$9127565,J;A$1193,G;A$8928785,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	ad;A$16,J;A$786691,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
I	40(E),$0;T	ad;B	32(E),F;B	E,G;U	E,E;a8:A	E,84a;A	88a,H;K	H,H;Y	ae;C	36(H),M;A(F)(M*1),N;K	N,N;T	ab;C	24(H),M;A(F)(M*1),N;C-1(N),Q;A	Q,(F)(M*1);C	32(H),M;A(F)(M*1),Q;C	20(H),L;A(F)(L*1),L;C(L)(N*4),N;C-4(N),N;A	N,N;A(F)(N*1),N;I	N,Q;y	ag;A	Q,L;s	N,Q;C	12(H),S;A(F)(S*1),X;A	X,Z;s	Q,X;A	X,(F)(S*1);C-1(Z),S;n$15,S;AN$0,Q;y	aa;AJ	Q;K	S,S;Y	a9;AJ	S;V	aa;a9:C	4(H),X;A(F)(X*1),Z;R$320,Z;A(F)(Z*1),Z;A	Z,(F)(X*1);A$15,S;aa:C	1(N),X;I	L,X;T	ai;V	ag;ab:C-1(N),H;A	H,(F)(M*1);V	ae;ac:U	E,E
A E,r0+24(FP)
c
ad:U	E,E
A E,r0+24(FP)
c
ae:B	G,E;A	76a,J;B E,(f);A J,8a;P ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;T	ad;A	84a,E;af:
A E,r0+24(FP)
c
ag:R$40,H;A$0,(F)(H*1);A	N,(F)(M*1);V	ae;ah:R$-2,Q;A	L,S;ai:K	S,S;T	aj;C	4(H),L;A(F)(L*1),S;R$320,S;A(F)(S*1),S;A	S,(F)(L*1);A$15,L;V	ak;aj:C-1(S),L;ak:K	L,L;Y	al;AJ	L;V	am;al:C	4(H),S;A(F)(S*1),X;R$320,X;A(F)(X*1),X;A	X,(F)(S*1);A$15,L;am:I	Q,$2;T	ah;V	ag

TEXT ·Fn17893(SB),$104-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),N;A	N,72a;C-16(N),Q;A	Q,80(E);C-4(N),Q;A	Q,92a;A$0,(F)(Q*1);C	4(M),L;A(L)(F*1),L;K	L,L;T	a5;C	8(M),H;A(F)(H*1),L;K	L,L;T	a0;U	J,J;V	aa;a0:
A	J,l0+8(FP)
A	H,88a;A	M,G;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn18764(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;A	E,80a;B	32(G),F;A	88a,H;A(H)(F*1),J;A	J,84a;B	G,E;A$58,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37989(SB);D 16a,E;A	E,F
B	m+0(FP),H
l	32(H),F;W(F),F;I	F,$58;A$0,F;Ah	E,F;K	F,F;Y	a1;A	84a,G;s	G,F;V	a2;a1:B	H,E;A	84a,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	84a,G
B	m+0(FP),H
A	E,F;a2:A	80a,J;K	J,J;T	a3;B	H,E;A	72a,N;U	J,J;V	aa;a3:B	H,E;A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18769(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a4;B	F,E;A	72a,N;U	J,J;V	aa;a4:B	32(F),Q
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	72a,N;B	Q,F;A	E,L
B	m+0(FP),E
A	92a,Q;a5:K	J,J;T	a6;A	L,76a;A	M,H;A(F)(H*1),J;A$11,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18739(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;Y	a9;B	32(F),Q
A	l1+12(FP),G
A	l2+16(FP),M
A	72a,N;A	76a,L;A	E,J;B	Q,F
B	m+0(FP),E
a6:C	12(M),Q;A(Q)(F*1),M;R$-4,N;A	G,H;A	L,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn19229(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+24(FP)
c
a8:B	32(F),G;A	92a,J;A(J)(G*1),G;K	E,E;A$0,J;z	G,J;B	F,E;A	72a,N;V	aa;a9:B	F,E;A	72a,N;U	J,J;aa:A	N,80(E);A	J,E
A E,r0+24(FP)
c

TEXT ·Fn17904(SB),$64-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(G),H;A(H)(F*1),M;K	M,M;Y	a3;C	25(G),M;W(F)(M*1),N;K	N,N;T	a2;A	H,52a;A	M,48a;A	G,G;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn18764(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;A	E,44a;B	32(G),F;A	52a,H;A(H)(F*1),F;A	E,J;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18763(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),H
A	l1+12(FP),M
C	12(M),N;A	E,(H)(N*1);K	E,E;Y	a1;A	52a,M;A(M)(H*1),J;A	J,40a;B	F,E;A$8418947,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;Y	a0
B	m+0(FP),E
A	40a,J;A$9425102,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;Y	a0
B	m+0(FP),E
B	32(E),H;B	E,F
A	l1+12(FP),M
V	a1;a0:
B	m+0(FP),E
A	44a,J;A$9405206,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18763(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),H
A	l1+12(FP),M
C	16(M),N;A	E,(H)(N*1);a1:A	48a,N;t$1,(H)(N*1);B	F,E;A	M,G
A	l0+8(FP),J
B	H,F;a2:C	12(G),H;A(F)(H*1),H;K	H,H;Y	a6;C	4(J),M;A(M)(F*1),M;I	M,H;Y	a3;C	16(G),H;A(F)(H*1),H;I	H,M;T	a6;a3:C	24(J),H;AA(F)(H*1);C	32(G),H;A(H)(F*1),F;A	J,G;A	F,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn19448(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;AK	a6;B	F,E
A	l0+8(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn18433(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
c
a5:B	32(G),E
A	l1+12(FP),G
R$24,G;t$1,(E)(G*1);a6:
c

TEXT ·Fn18112(SB),$104-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),N;A	N,72a;C-16(N),Q;A	Q,80(E);C-4(N),Q;A	Q,92a;A$0,(F)(Q*1);C	4(M),L;A(L)(F*1),L;K	L,L;T	a5;C	8(M),H;A(F)(H*1),L;K	L,L;T	a0;U	J,J;V	aa;a0:
A	J,l0+8(FP)
A	H,88a;A	M,G;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn18764(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;A	E,80a;B	32(G),F;A	88a,H;A(H)(F*1),J;A	J,84a;B	G,E;A$58,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37989(SB);D 16a,E;A	E,F
B	m+0(FP),H
l	32(H),F;W(F),F;I	F,$58;A$0,F;Ah	E,F;K	F,F;Y	a1;A	84a,G;s	G,F;V	a2;a1:B	H,E;A	84a,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	84a,G
B	m+0(FP),H
A	E,F;a2:A	80a,J;K	J,J;T	a3;B	H,E;A	72a,N;U	J,J;V	aa;a3:B	H,E;A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18769(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a4;B	F,E;A	72a,N;U	J,J;V	aa;a4:B	32(F),Q
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	72a,N;B	Q,F;A	E,L
B	m+0(FP),E
A	92a,Q;a5:K	J,J;T	a6;A	L,76a;A	M,H;A(F)(H*1),J;A$10,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18739(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;Y	a9;B	32(F),Q
A	l1+12(FP),G
A	l2+16(FP),M
A	72a,N;A	76a,L;A	E,J;B	Q,F
B	m+0(FP),E
a6:C	12(M),Q;A(Q)(F*1),M;R$-4,N;A	G,H;A	L,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn19229(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+24(FP)
c
a8:B	32(F),G;A	92a,J;A(J)(G*1),G;K	E,E;A$0,J;z	G,J;B	F,E;A	72a,N;V	aa;a9:B	F,E;A	72a,N;U	J,J;aa:A	N,80(E);A	J,E
A E,r0+24(FP)
c

TEXT ·Fn18299(SB),$72-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
B	32(E),F;A	80(E),H;A	H,60a;C-64(H),M;A	M,80(E);B	·_consts+992(SB),M;W(F)(M*1),M;C-16(H),N;t	DIB,(F)(N*1);B	·_consts+1000(SB),M;B(M)(F*1),M;C-24(H),N;B	M,(F)(N*1);B	·_consts+1008(SB),M;B(M)(F*1),M;C-32(H),N;B	M,(F)(N*1);B	·_consts+1016(SB),M;B(M)(F*1),M;C-40(H),N;B	M,(F)(N*1);B	·_consts+1024(SB),M;B(M)(F*1),M;R$-48,H;B	M,(F)(H*1);B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17991(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;T	a0;U	G,G;V	a7;a0:
A	l2+16(FP),H
K	H,H;T	a1;A$1,G;V	a7;a1:
A	l5+28(FP),H
I	H,$255;w	a2;U	G,G;V	a7;a2:B	32(F),N;A	60a,G;C-49(G),Q;t	SIB,(N)(Q*1);C-50(G),H;l	N,H;R$-48,G
A	l3+20(FP),N
K	N,N;AU(H);B	F,E
A	l0+8(FP),J
A$32,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17992(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;T	a3;U	G,G;V	a7;a3:A	60a,G;R$-50,G;B	F,E
A	l0+8(FP),J
A$2,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17992(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;T	a4;U	G,G;V	a7;a4:B	F,E
A	l0+8(FP),J
A	l4+24(FP),G
A	l5+28(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17992(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:U	E,E
A E,r0+32(FP)
c
a6:K	E,E;AU	CL;W	CL,G;a7:A	60a,J;A	J,80(F);A	G,E
A E,r0+32(FP)
c

TEXT ·Fn18416(SB),$64-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
A	80(E),Q;A	96(E),L;A	Q,S;s	L,Q;B	32(E),L;I	Q,$65536;AO	a0;P Hp0(SB);V	ab;a0:C-32(S),Q;A	Q,80(E);K	J,J;T	a1;U	G,G;V	a7;a1:K	H,H;T	a2;U	G,G;V	a7;a2:K	N,N;T	a3;U	G,G;V	a7;a3:A	G,Q;AH	M,Q;K	Q,Q;T	a4;U	G,G;V	a7;a4:
B	E,m+0(FP)
A	J,Q;A(L)(Q*1),Q;I	Q,$8192;T	a6;C	24(J),Q;A(Q)(L*1),Q;K	Q,Q;Y	a5;C	20(J),S;A(S)(L*1),S;R$36,S;l	S,L;D(L),L;B	64(E),S;j	S,L;w	aa;B	56(E),S;u$4,L;B(S)(L*1),X;B	8(S)(L*1),F;B	Ty11(SB),J;j	X,J;T	a9;B(F),L;A	Q,J;k$-24;P	L;k$24
B	m+0(FP),Q
I	40(Q),$0;T	a8;A	E,G;B	Q,E;V	a7;a5:B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;A$9126581,J;A$278,G;A$8893376,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;A$6,J;A$150,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;T	a8;B	F,E;A$-2,G;V	a7;a6:B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;A$9126581,J;A$273,G;A$8893376,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;A$6,J;A$151,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;T	a8;B	F,E;A$-1,G;a7:R$32,80(E);A	G,E
A E,r0+32(FP)
c
a8:U	E,E
A E,r0+32(FP)
c
a9:B	X,E;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:V	ab

TEXT ·Fn18503(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18496(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;AP	a8;B	32(F),N
A	l0+8(FP),J
I	J,$1;T	a0
A	l2+16(FP),M
C	4(M),Q;A(N)(Q*1),Q;I	Q,$2;Y	a1;V	a3;a0:I	J,$8;T	a2
A	l2+16(FP),M
C	4(M),Q;A(N)(Q*1),Q;I	Q,$1;T	a3;a1:C	40(M),J;A	J,60a;C	24(M),Q;A	Q,68a;A(Q)(N*1),M;B	F,E;A$50,G;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn19064(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),F
A	l2+16(FP),M
C	20(M),H;A$0,(F)(H*1);A	68a,H;A	60a,N;A	N,(F)(H*1);B	E,F
A	l0+8(FP),J
V	a3;a2:
A	l2+16(FP),M
a3:B	F,E
A	l1+12(FP),G
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18495(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;AP	a8;A	E,64a;B	32(F),H
A	l0+8(FP),M
I	M,$2;T	a4
A	l2+16(FP),M
C	4(M),N;A(H)(N*1),N;I	N,$1;T	a8;V	a5;a4:I	M,$7;T	a8
A	l2+16(FP),M
C	4(M),N;A(H)(N*1),N;I	N,$2;T	a8;a5:R$24,M;A	M,68a;A(M)(H*1),J;B	F,E;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn19059(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:U	E,E
A E,r0+24(FP)
c
a7:B	32(F),G;A	68a,F;A	E,(G)(F*1);A	64a,E;a8:
A E,r0+24(FP)
c

TEXT ·Fn18664(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	M,H;A$0,(F)(H*1);K	J,J;Y	a0;K	G,G;Y	a0;A	J,M;A(M)(F*1),N;K	N,N;T	a1;a0:A$64,(F)(H*1);A$1,E
A E,r0+24(FP)
c
a1:
B	E,m+0(FP)
A	G,l1+12(FP)
B	H,64a;B	M,56a;U	J,J;B E,(f);A J,8a;P ·gcasmFwdFn17281(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;K	E,E;T	a2;U	E,E;V	aq;a2:A	E,52a;A	E,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn17286(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A	52a,J;B E,(f);A J,8a;P ·gcasmFwdFn17288(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;K	E,E;T	a3;B	32(G),F;U	E,E;V	al;a3:A	E,48a;A	E,J;B	G,E;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17316(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),H;K	E,E;T	a4;B	F,G;B	H,F;U	E,E;V	al;a4:
A	l1+12(FP),M
K	M,M;Y	a6;C	12(M),N;A(H)(N*1),N;A	48a,J;C	12(J),Q;A(H)(Q*1),Q;K	N,N;A$1,L;A$-1,S;z	S,L;I	Q,N;T	ay;C	4(M),Q;A(H)(Q*1),Q;C	4(J),X;A(H)(X*1),X;I	X,Q;AV	ay;K	N,N;A$1,N;z	N,S;I	X,Q;AK	az;K	Q,Q;AP	a5;A	M,N;A(H)(N*1),N;A	J,X;A(H)(X*1),X;C(N)(Q*4),N;C-4(N),N;C(X)(Q*4),X;C-4(X),X;AA	Q;V	b1;a5:U	E,E;V	a8;a6:A	48a,J;A$-1,E;V	a8;a7:U	E,E
A E,r0+24(FP)
c
a8:K	E,E;AK	a9;B	64a,N;AH$1,(H)(N*1);a9:B	56a,M;A(H)(M*1),G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17312(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	aa;B	32(F),G;B	G,F;U	E,E
B	m+0(FP),G
V	al;aa:B	F,E;A	48a,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17398(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),G;K	E,E;T	ab;B	G,F;U	E,E
B	m+0(FP),G
V	al;ab:
A	l1+12(FP),H
K	H,H;T	ac;A$-1,S;V	aj;ac:C	12(H),M;A(G)(M*1),M;A	48a,N;C	12(N),Q;A(G)(Q*1),Q;K	M,M;A$1,L;A$-1,S;z	S,L;I	Q,M;Y	ad;A	L,S;V	aj;ad:C	4(H),Q;A(G)(Q*1),Q;C	4(N),X;A(G)(X*1),X;I	X,Q;AO	ae;A	L,S;V	aj;ae:K	M,M;A$1,M;z	M,S;I	X,Q;AK	aj;K	Q,Q;AK	af;U	S,S;V	aj;af:A	H,H;A(G)(H*1),H;A	N,M;A(G)(M*1),M;C(H)(Q*4),H;C-4(H),H;C(M)(Q*4),M;C-4(M),M;C	1(Q),N;V	ah;ag:R$-4,H;R$-4,M;ah:A	H,Q;A(Q)(G*1),Q;A	M,X;A(X)(G*1),X;I	X,Q;AG	ai;AS	aj;AJ	N;I	N,$2;AO	ag;U	S,S;V	aj;ai:A	L,S;aj:K	S,S;AV	ak;B	64a,H;AH$2,(G)(H*1);ak:B	G,F;A$1,E
B	m+0(FP),G
al:A	E,44a;A	52a,J;C	36(J),H;A(F)(H*1),M;K	M,M;T	ao;C	24(J),H;A(F)(H*1),M;C-1(M),N;A	N,(F)(H*1);C	32(J),H;A(F)(H*1),N;C	20(J),Q;A(F)(Q*1),Q;C(Q)(M*4),M;C-4(M),M;A	M,M;A(F)(M*1),M;I	M,N;y	ar;A	N,Q;s	M,N;C	12(J),L;A(F)(L*1),S;A	S,X;s	N,S;A	S,(F)(L*1);C-1(X),L;n$15,L;AN$0,N;y	an;AJ	N;K	L,L;Y	am;AJ	L;V	an;am:C	4(J),S;A(F)(S*1),X;R$320,X;A(F)(X*1),X;A	X,(F)(S*1);A$15,L;an:C	1(M),S;I	Q,S;T	at;V	ar;ao:AJ	M;A	M,(F)(H*1);ap:B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;T	a7;A	44a,E;aq:
A E,r0+24(FP)
c
ar:C	40(J),N;A$0,(F)(N*1);A	M,(F)(H*1);V	ap;as:R$-2,N;A	Q,L;at:K	L,L;T	au;C	4(J),Q;A(F)(Q*1),L;R$320,L;A(F)(L*1),L;A	L,(F)(Q*1);A$15,Q;V	av;au:C-1(L),Q;av:K	Q,Q;Y	aw;AJ	Q;V	ax;aw:C	4(J),L;A(F)(L*1),S;R$320,S;A(F)(S*1),S;A	S,(F)(L*1);A$15,Q;ax:I	N,$2;T	as;V	ar;ay:A	L,E;V	a8;az:A	S,L;V	ay;b0:R$-4,N;R$-4,X;b1:A	N,Z;A(Z)(H*1),Z;A	X,d;A(d)(H*1),d;I	d,Z;AG	ay;AS	az;AJ	Q;I	Q,$2;AO	b0;U	E,E;V	a8

TEXT ·Fn18695(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(J),H;A	H,52a;A(H)(F*1),M;K	M,M;T	a0;B E,(f);P ·gcasmFwdFn17984(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a8;B	32(G),F;A	52a,H;A	E,(F)(H*1);K	E,E;Y	a7;B	G,E
A	l1+12(FP),G
A	l0+8(FP),J
a0:C	12(J),M;A	M,48a;A(F)(M*1),N;K	N,N;T	a2;B E,(f);P ·gcasmFwdFn17984(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a8;B	32(G),F;A	48a,H;A	E,(F)(H*1);K	E,E;T	a1;A	52a,H;V	a7;a1:B	G,E
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,H;A	48a,M;a2:C	4(J),N;A	N,44a;A(F)(N*1),Q;K	Q,Q;T	a4;B E,(f);P ·gcasmFwdFn17984(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a8;B	32(G),F;A	44a,H;A	E,(F)(H*1);K	E,E;T	a3;A	52a,H;V	a7;a3:B	G,E
A	l1+12(FP),G
A	52a,H;a4:A(F)(H*1),J;C	8(G),H;A(H)(F*1),G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17999(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a8;B	32(F),H;K	E,E;T	a5;B	F,G;B	H,F;A	52a,H;V	a7;a5:A	48a,M;A(H)(M*1),J
A	l1+12(FP),M
R$12,M;A(M)(H*1),G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17999(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a8;B	32(F),H;K	E,E;T	a6;B	F,G;B	H,F;A	52a,H;V	a7;a6:A	44a,M;A(H)(M*1),J
A	l1+12(FP),M
R$4,M;A(M)(H*1),G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17999(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a8;B	32(F),G;K	E,E;T	aa;A	52a,H;B	G,F
B	m+0(FP),G
a7:A(F)(H*1),J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn17982(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),G
A	l0+8(FP),F
R$12,F;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn17982(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),G
A	l0+8(FP),F
R$4,F;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn17982(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:U	E,E
A E,r0+16(FP)
c
a9:B	32(G),G
A	l0+8(FP),F
A	F,F;A$0,(G)(F*1);U	E,E
A E,r0+16(FP)
c
aa:
A	l1+12(FP),F
A	F,F;A(F)(G*1),F
A	l0+8(FP),J
A	J,J;A	F,(G)(J*1);A$1,E
A E,r0+16(FP)
c

TEXT ·Fn18762(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
A	80(E),F;A	96(E),N;A	F,Q;s	N,F;B	32(E),N;I	F,$65536;AO	a0;P Hp0(SB);V	aj;a0:C-32(Q),F;A	F,80(E);K	J,J;T	a1;U	G,G;V	a9;a1:K	G,G;AK	a2;U	G,G;V	a9;a2:C	8(J),F;A(N)(F*1),F;A(F)(N*1),F;I	F,$1;T	a8;C	12(J),F;A(F)(N*1),F;K	F,F;T	a3;U	G,G;V	a5;a3:C-1(G),Q;A	F,L;A(L)(N*1),L;I	L,Q;AK	a4;U	G,G;V	a5;a4:R$4,F;A(F)(N*1),F;C(F)(G*4),G;C-4(G),G;A	G,G;A(G)(N*1),G;a5:K	G,G;T	a6;U	G,G;V	a9;a6:
B	E,m+0(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn19434(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	ab;K	E,E;T	a7;B	G,E;U	G,G;V	a9;a7:B	32(G),H;A	E,M;A(M)(H*1),N;A	N,60a;K	N,N;AP	aa;A	E,56a;B	M,64a;U	F,F;V	ad;a8:U	G,G;a9:R$32,80(E);A	G,E
A E,r0+24(FP)
c
aa:A	E,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn19439(SB)
B	m+0(FP),G
I	40(G),$0;T	ab;A	60a,F;K	F,F;Az	DL;W	DL,F;B	G,E;A	F,G;V	a9;ab:U	E,E
A E,r0+24(FP)
c
ac:A	56a,E
B	m+0(FP),G
A	60a,N;A	M,F;B	64a,M;ad:K	F,F;AO	ae;U	H,H;V	ag;ae:A(H)(M*1),Q;I	Q,F;AK	af;U	H,H;V	ag;af:C	4(E),Q;A(H)(Q*1),Q;C(Q)(F*4),Q;A	Q,Q;A(H)(Q*1),H;ag:B	64(G),Q
A	l2+16(FP),L
D	L,S;j	Q,S;w	ai;B	56(G),Q;u$4,S;B(Q)(S*1),X;B	8(Q)(S*1),Q;B	Ty4(SB),J;j	X,J;T	ah;A	F,52a;B(Q),M;B	G,E;A	H,J
A	l3+20(FP),G
B	Q,F;k$-24;P	M;k$24
B	m+0(FP),E
I	40(E),$0;T	ab;B	32(E),H;A	52a,M;AA	M;B	64a,N;A(N)(H*1),Q;I	Q,M;AK	ac;A	56a,E
B	m+0(FP),G
V	aa;ah:B	X,E;B	Ty1(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:V	aj

TEXT ·Fn18788(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	4(J),H;A	H,68a;A(H)(F*1),N;K	N,N;T	a1;B E,(f);P ·gcasmFwdFn19435(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a6;B	32(G),F;K	E,E;Y	a0;C	24(E),H;A$11623,(F)(H*1);K	E,E;a0:A	68a,H;A	E,(F)(H*1);Y	a4
A	l1+12(FP),G
A	l2+16(FP),M
A	E,N
B	m+0(FP),E
a1:K	N,N;T	a2;A$-1,N;V	a3;a2:A	N,N;A(F)(N*1),N;a3:I	G,N;AV	a9;s	N,G;C	1(G),N;V	a8;a4:A$474,E;A$524303,F;a5:A	F,64a;A	E,60a;B	G,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A$9134398,J;A	60a,G;A$9143129,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A$15,J;A	64a,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;T	a6;U	E,E
A E,r0+24(FP)
c
a6:U	E,E
A E,r0+24(FP)
c
a7:AJ	N;B	F,E;B	H,F;A	68a,H;a8:A	N,56a;A(F)(H*1),J;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn19448(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	ab;B	32(F),H;A	56a,N;I	N,$1;T	a7;B	F,E
A	l1+12(FP),G
A	l2+16(FP),M
B	H,F;A	68a,H;a9:A(F)(H*1),J;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn19454(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6
A	l2+16(FP),G
I	E,G;Y	aa;B	F,G;A$487,E;A$524550,F;V	a5;aa:A$1,E
A E,r0+24(FP)
c
ab:B	F,G;A$481,E;A$524303,F;V	a5

TEXT ·Fn18845(SB),$56-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	M,M;Y	a0;B	32(E),F;U	H,H;V	a2;a0:U	F,F;U	J,J;a1:A	J,44a;A	F,40a;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	40a,G;A	44a,F;R	F,G;R	G,E
A E,r0+24(FP)
c
a2:C(H)(J*1),N;A	N,Q;W(F)(Q*1),Q;K	Q,Q;Y	a3;AA	H;I	M,H;T	a2;U	F,F;A	M,J;V	a1;a3:C-1(M),Q;I	H,Q;Y	a4;A	H,Q;AY	H;R	M,H;U	J,J;V	a7;a4:U	J,J;a5:A	N,M;t$0,(F)(M*1);A	J,F;A	H,J;V	a1;a6:A	M,J;a7:C(J)(G*1),M;A	M,L;W(F)(L*1),L;C(J)(N*1),S;K	L,L;Y	a8;A	S,M;t	R10B,(F)(M*1);C	1(J),M;I	M,H;T	a6;C(J)(G*1),G;C	1(G),G;C(J)(N*1),N;C	1(N),N;A	H,J;A	Q,H;V	a5;a8:A	Q,H;A	S,N;A	M,G;V	a5

TEXT ·Fn19071(SB),$48-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,H;A(H)(F*1),H;A	G,M;A(M)(F*1),M;A	H,N;s	M,H;K	H,H;T	a8;C	4(G),H;C	4(J),M;A(H)(F*1),H;A(M)(F*1),M;I	N,$1;AK	a3;K	N,N;T	a0;C	12(M),G;A(G)(F*1),G;C	12(H),J;A(J)(F*1),J;A	G,N;s	J,G;K	G,G;T	a9;C	16(M),G;C	16(H),J;A(G)(F*1),G;A(J)(F*1),J;K	N,N;T	ac;U	E,E;V	aa;a0:I	N,$1;T	a7;A	M,M;A(M)(F*1),J;K	J,J;Y	a2;A	H,H;A(H)(F*1),G;K	G,G;T	a1;A$1,E
A E,r0+16(FP)
c
a1:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E
A E,r0+16(FP)
c
a2:A$-1,E
A E,r0+16(FP)
c
a3:I	N,$2;T	a6;R$4,M;A(M)(F*1),J;K	J,J;Y	a5;R$4,H;A(H)(F*1),G;K	G,G;T	a4;A$1,E
A E,r0+16(FP)
c
a4:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E
A E,r0+16(FP)
c
a5:A$-1,E
A E,r0+16(FP)
c
a6:I	N,$3;T	a7;C	8(M),G;A(F)(G*1),G;C	8(H),J;s(F)(J*1),G;V	a9;a7:U	G,G;V	a9;a8:A	H,G;a9:A	G,E
A E,r0+16(FP)
c
aa:
A E,r0+16(FP)
c
ab:AJ	N;AA	G;AA	J;ac:A	G,H;W(H)(F*1),H;A	J,M;W(M)(F*1),M;I	M,H;T	ad;I	N,$1;T	ab;U	E,E;V	aa;ad:s	M,H;A	H,E;V	aa

TEXT ·Fn195(SB),$64-12
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;A	80(E),M;A	M,52a;C-48(M),H;A	H,80(E);A	J,N;W(N)(F*1),N;I	N,$1;Y	a0;A	J,G;V	a4;a0:C	4(J),N;A(F)(N*1),N;A	H,Q;A	N,(F)(Q*1);B	·_consts(SB),N;A(F)(N*1),J;A$8638581,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a2;a1:A	52a,E;A	E,80(F)
c
a2:
c
a3:A	N,J;a4:A	J,H;C	8(J),N;A(N)(F*1),N;W(H)(F*1),H;K	N,N;Y	a5;I	H,$2;Y	a3;a5:C	4(G),N;B	·_consts(SB),Q;A(F)(N*1),N;A(F)(Q*1),Q;I	H,$1;Y	a6;C-16(M),H;A	N,(F)(H*1);R$-16,M;A	Q,J;A$8638810,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a1;V	a2;a6:C	4(J),H;A(H)(F*1),H;C-28(M),L;A	H,(F)(L*1);C-32(M),H;A	N,(F)(H*1);R$-32,M;A	Q,J;A$8638687,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a2;V	a1

TEXT ·Fn19576(SB),$72-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),H;A	H,60a;C-64(H),N;A	N,80(E);A	G,Q;A(F)(Q*1),Q;K	Q,Q;T	a0
A	G,l1+12(FP)
A	M,l2+16(FP)
R$-60,H;A$9844351,(F)(H*1);A	N,H;A	M,(F)(H*1);A$9792513,G;A	N,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17237(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a1;B	32(E),F
A	l1+12(FP),H
R$4,H;A(H)(F*1),G
A	l0+8(FP),J
A	l2+16(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn19803(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a1
A	l0+8(FP),J
A$9843598,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17213(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a2;V	a1;a0:C	4(G),N;A(N)(F*1),N;C-20(H),Q;A	N,(F)(Q*1);C-44(H),N;A$9844351,(F)(N*1);C-36(H),N;A$9844351,(F)(N*1);C-48(H),N;A	M,(F)(N*1);C-40(H),N;C	2(M),Q;A	Q,(F)(N*1);C-48(H),M;A$8605314,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17237(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a1;A	60a,G;R$-20,G
A	l0+8(FP),J
U	M,M;A$8520479,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17025(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a1
A	l0+8(FP),J
A$9843598,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17213(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:
c
a2:A	60a,E;A	E,80(F)
c

TEXT ·Fn19603(SB),$88-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
AM	AL,(E);C	7(M),E;A	M,G;Al$31,M;AD$29,M;R	M,G;n$-8,G;A	G,76a;A$8,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E
A	l2+16(FP),G
A	76a,F;A	G,H;s	F,G;K	H,H;AV	a3
A	l3+20(FP),F
AI$3,F;I	H,F;AS	a3;A	G,64a;A	E,60a
B	m+0(FP),E
A$24352008,J;B E,(f);A J,8a;P ·gcasmFwdFn17099(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a2;K	E,E;Y	a3;A	E,68a;B	32(G),F;A	E,H;A$0,(F)(H*1);C	4(E),H;A	H,72a;A(H)(F*1),F;K	F,F;T	a0;B	G,E;A$3,J;B E,(f);A J,8a;P ·gcasmFwdFn17054(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),F;A	72a,H;A	E,(F)(H*1);K	E,E;Y	a1;A	E,F;a0:B	G,E;A	F,J
A	l1+12(FP),G
A	60a,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17049(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;K	E,E;T	a4;B	F,G;a1:B	G,E;A	68a,J;A$24352008,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17094(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:U	E,E
A E,r0+24(FP)
c
a3:U	E,E
A E,r0+24(FP)
c
a4:B	32(F),F;A	64a,J;K	J,J;AP	a5;A	72a,H;A(H)(F*1),M;R$8,M;A(M)(F*1),M;A	60a,N;C(M)(N*1),M;C-1(M),M;A	M,M;W(F)(M*1),N;D	J,G;A$-256,Q;Al	G,Q;n	N,Q;t	R9B,(F)(M*1);V	a6;a5:A	72a,H;a6:A(H)(F*1),G;R$12,G;A(G)(F*1),H;R$-8,J;Ak	J;n$7,J;n$-16,H;AH	J,H;AH$8,H;A	H,(F)(G*1)
A	l0+8(FP),G
A	G,G;A	68a,J;A	J,(F)(G*1);A$1,E
A E,r0+24(FP)
c

TEXT ·Fn1983(SB),$56-20
O
B m+0(FP),E
D l0+8(FP),J
AM	AL,(E);A$1,J;A$16,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a0;A	E,40a;B	32(F),G
A	l0+8(FP),H
R$4,H;A	H,44a;A(G)(H*1),J;B	F,E;B E,(f);B J,8a;P ·gcasmFwdFn1910(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a0;B	32(G),G;A	40a,F;A	F,J;A	E,(G)(J*1);A	44a,J;A(J)(G*1),J;C	4(F),H;A	J,(G)(H*1)
A	l0+8(FP),J
C	8(J),H;A(H)(G*1),M;C	8(F),N;A	M,(G)(N*1);K	M,M;Y	a1;A$4,M;U	N,N;V	a3;a0:U	E,E
A E,r0+16(FP)
c
a1:A	F,E
A E,r0+16(FP)
c
a2:R$16,M;a3:A	J,Q;A(Q)(G*1),Q;C(Q)(M*1),L;C(M)(Q*1),S;C-4(S),S;A	S,S;A(S)(G*1),S;A	L,L;A(L)(G*1),L;C(M)(E*1),X;C(M)(Q*1),Q;C	4(Q),Q;A	Q,Q;A(Q)(G*1),Q;C(M)(E*1),Z;C	4(Z),Z;A	Z,Z;A	Q,(G)(Z*1);A	X,X;A	L,(G)(X*1);C(M)(E*1),L;C-4(L),L;A	L,L;A	S,(G)(L*1);K$65280,Q;Y	a4;A	S,Q;AA(G)(Q*1);a4:AA	N;A(G)(H*1),Q;I	Q,N;AS	a2;V	a1

TEXT ·Fn19880(SB),$72-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),H;A	H,60a;C-32(H),N;B	32(E),Q;A	N,80(E);K	G,G;Y	a8;I	G,$9;AG	a6;B	·_consts+1032(SB),N;A(Q)(N*1),N;K	N,N;Y	a5
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
C-24(H),F;A	G,(Q)(F*1);A	N,J;B E,(f);A J,8a;P ·gcasmFwdFn19455(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;B	32(E),F;l	·_consts+1032(SB),F;A(F),J;A	60a,G;R$-24,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn19446(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;B	32(F),H;K	E,E;AO	a0;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
B	H,Q;A	60a,H;V	a5;a0:I	E,$2147483640;y	a4;B	·_consts+1032(SB),N;A(H)(N*1),N;K	N,N;T	a1;U	N,N;V	a3;a1:A	N,Q;A(H)(Q*1),Q;I	Q,E;AK	a2;U	N,N;V	a3;a2:R$4,N;A(N)(H*1),N;C(N)(E*4),N;A	N,N;A(N)(H*1),N;a3:B	F,E
A	l0+8(FP),J
A	l2+16(FP),M
B	H,Q;A	60a,H;V	a7;a4:B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
B	H,Q;A	60a,H;a5:l	·_consts+1040(SB),Q;D(Q),N;B	64(E),Q;j	Q,N;w	ae;B	56(E),Q;u$4,N;B(N)(Q*1),L;B	8(N)(Q*1),F;B	Ty6(SB),N;j	L,N;T	ad;B(F),H;A	J,N;A	G,J;A	N,G;k$-32;P	H;k$32
B	m+0(FP),H
I	40(H),$0;T	aa;V	a9;a6:C(G)(G*2),N;AI$3,N;R$27911944,N;a7:C	8(N),L;l	L,Q;D(Q),Q;B	64(E),L;j	L,Q;w	ac;B	56(E),L;u$4,Q;B(Q)(L*1),S;B	8(Q)(L*1),F;B	Ty6(SB),Q;j	S,Q;T	ab;B(F),H;A	J,G;A	N,J;k$-32;P	H;k$32
B	m+0(FP),H
I	40(H),$0;T	aa;V	a9;a8:AH$8,M;A	J,G;A$910,J;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn19881(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	aa;B	F,H;a9:A	60a,G;A	G,80(H)
A E,r0+24(FP)
c
aa:U	E,E
A E,r0+24(FP)
c
ab:B	S,E;B	Q,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	L,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);AR	E,E

TEXT ·Fn19925(SB),$40-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),N;A	96(E),Q;A	N,L;s	Q,N;I	N,$65536;AO	a0;P Hp0(SB);V	ah;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	L,28a;B	32(E),N;C-16(L),Q;A	Q,80(E);C	20(J),Q;A(Q)(N*1),Q;R$20,Q;W(Q)(N*1),Q;AN$4,Q;AG	a2;C	73(G),Q;W(Q)(N*1),Q;AN$1,Q;y	a2;C	100(J),H;A$36,(N)(H*1);C	32(J),H;l	N,H;D(H),H;B	64(E),N;j	N,H;w	ag;B	56(E),N;u$4,H;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty7(SB),H;j	Q,H;T	af
A	G,l1+12(FP)
A	M,l2+16(FP)
B(F),H;A	J,G;U	J,J;P	H
B	m+0(FP),H
I	40(H),$0;T	a6;K	E,E;T	a1;B	H,E;A	28a,L;U	G,G;V	aa;a1:B	32(H),N;B	H,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	28a,L;a2:C	124(G),Q;A(Q)(N*1),Q;R$12,Q;A(Q)(N*1),Q;K	Q,Q;T	a3;U	G,G;V	a4;a3:C	28(M),S;B	64(E),X;D	Q,Q;A(N)(S*1),H;j	X,Q;w	ae;B	56(E),N;u$4,Q;B(Q)(N*1),S;B	8(Q)(N*1),F;B	Ty8(SB),N;j	S,N;T	ad;B(F),N;C-4(L),Q;R$4,M;A	G,J;A	Q,G;P	N
B	m+0(FP),N
I	40(N),$0;T	a6;B	32(N),H
A	l0+8(FP),J
A	28a,L;A	E,G;B	H,N
B	m+0(FP),E
a4:K	G,G;Y	a9;C-4(L),H;A(N)(H*1),H;R$28,H;A(N)(H*1),H;I	H,$8;T	a5;A$2,G;V	aa;a5:C	100(J),H;A$23,(N)(H*1);C	32(J),H;l	N,H;D(H),H;B	64(E),M;j	M,H;w	ac;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty7(SB),H;j	N,H;T	ab;B(F),H;A	J,G;U	J,J;P	H
B	m+0(FP),H
I	40(H),$0;Y	a7;a6:U	E,E
A E,r0+24(FP)
c
a7:K	E,E;T	a8;B	H,E;A	28a,L;U	G,G;V	aa;a8:B	H,E;A	28a,L;a9:A$1,G;aa:A	L,80(E);A	G,E
A E,r0+24(FP)
c
ab:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	S,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:B	Q,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:V	ah

TEXT ·Fn19951(SB),$96-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
A	80(E),F;A	F,64a;R$-16,F;A	F,72a;A	F,80(E);A	G,J;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn19059(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;T	a0;B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;A$9131783,J;A$257,G;A$8447779,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;A	72a,H;A	H,N
A	l1+12(FP),Q
A	Q,(F)(N*1);A$11,J;A$119,G;A$8607885,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;U	E,E;V	a6;a0:A	E,68a;B	F,E;A$24362828,J;B E,(f);A J,8a;P ·gcasmFwdFn17099(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;K	E,E;Y	a2;A	E,76a;B	32(G),F;A	E,H;B	H,80a;A(F)(H*1),J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn17014(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;A	68a,J;B E,(f);A J,8a;P ·gcasmFwdFn19072(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),F;B	80a,H;A	E,(F)(H*1);K	E,E;Y	a1;B	G,E;A	76a,J
A	l2+16(FP),G
A	l3+20(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn19950(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;T	a3;B	F,G;a1:B	G,E;A	76a,J;B E,(f);A J,8a;P ·gcasmFwdFn19978(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	E,G;a2:B	G,E;A	68a,J;B E,(f);A J,8a;P ·gcasmFwdFn17014(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	G,F;U	E,E;V	a6;a3:B	F,E;A	68a,J;B E,(f);A J,8a;P ·gcasmFwdFn17014(SB)
B	m+0(FP),E
I	40(E),$0;T	a4
A	l0+8(FP),J
A	76a,G
A	l4+24(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn19949(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;A	E,60a;B	F,E;A	76a,J;B E,(f);A J,8a;P ·gcasmFwdFn19978(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:U	E,E
A E,r0+32(FP)
c
a5:B	G,F;A	60a,E;a6:A	64a,G;A	G,80(F)
A E,r0+32(FP)
c

TEXT ·Fn20558(SB),$88-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
A	80(E),F;A	F,76a;C-16(F),L;B	32(E),S;A	L,80(E);K	N,N;T	a3;C-1(F),Q;t$0,(S)(Q*1);C-2(F),Q;t$0,(S)(Q*1);A	J,Q;W(S)(Q*1),Q;AN$1,Q;AG	a0;U	G,G;V	a9;a0:AN$2,Q;y	a2;n$9,Q;I	Q,$9;Y	a2;C-2(F),G;C-1(F),H;U	N,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn20556(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;T	a1;B	F,E;A	76a,F;U	G,G;V	a9;a1:B	32(F),S;B	F,E;A	76a,F
A	l2+16(FP),M
a2:A	M,G;A$0,(S)(G*1);V	a8;a3:I	Q,H;w	a4;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;A$9126856,J;A$320,G;A$8667085,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;A$57,J;A$106,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;T	a5;B	F,E;A	76a,F;U	G,G;V	a9;a4:
A	Q,l5+28(FP)
A	N,H;A	Q,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn20556(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:U	E,E
A E,r0+32(FP)
c
a6:K	E,E;T	a7;B	F,E;A	76a,F;U	G,G;V	a9;a7:B	32(F),G
A	l2+16(FP),J
A	J,J
A	l5+28(FP),H
A	H,(G)(J*1);B	F,E;A	76a,F;a8:A$1,G;a9:A	F,80(E);A	G,E
A E,r0+32(FP)
c

TEXT ·Fn20624(SB),$376-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;B	F,344a;C	88(G),H;A	H,332a;A(H)(F*1),M;C(G)(M*1),N;C	24(N),N;A	N,N;t$-128,(F)(N*1);C	1(M),N;C	24(G),Q;A	Q,60a;I	N,$57;AG	a3;C-63(M),N;Ak	N;K	N,N;Y	a0;C(M)(G*1),J;C	25(J),J;U	G,G;A	N,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
B	m+0(FP),E
A	l1+12(FP),G
B	344a,F
A	l0+8(FP),J
A	332a,H;A	60a,Q;a0:A	G,N;B	N,336a;C	4(G),L;A	L,328a;C	8(G),S;A	S,324a;C	12(G),X;A	X,320a;A(F)(N*1),Z;A(F)(L*1),d;A(F)(S*1),M;A(F)(X*1),J;B	E,360a;A$1,E;A	E,116a;V	a2;a1:C-1(d),G;A	204a,J;R$64,J;A	332a,H;B	336a,N;A	E,L;A	320a,X;A	F,d;A	Q,M;A	G,116a
A	l1+12(FP),G
B	344a,F;A	J,Q;A	S,J;A	324a,S;a2:A	d,68a;A	J,212a;A	M,56a;A	Z,124a;A	Q,204a;C	16(Q),H;A	H,H;A(H)(F*1),H;A	H,184a;C	32(Q),E;A	E,E;A(E)(F*1),E;A	E,180a;C	48(Q),G;A	G,G;A(G)(F*1),G;A	G,176a;A	Q,L;A(L)(F*1),L;A	L,172a;C	36(Q),S;A	S,S;A(S)(F*1),S;A	S,168a;C	52(Q),X;A	X,X;A(X)(F*1),X;A	X,164a;C	4(Q),N;A	N,N;A(N)(F*1),N;A	N,160a;C	20(Q),X;A	X,X;A(X)(F*1),X;U	J,M;n	d,M;U	J,M;R	Z,M;C(M)(L*1),M;C-680876936(M),M;C	12(Q),Z;A	Z,Z;A(Z)(F*1),Z;A	Z,156a;C	8(Q),L;A	L,L;A(L)(F*1),L;A	L,152a;R	N,J;A	56a,N;U	d,N;A	56a,S;R	S,L;R	d,Z;C	28(Q),G;A	G,G;A(G)(F*1),G;A	G,148a;C	24(Q),E;A	E,E;A(E)(F*1),E;A	E,144a;C	44(Q),G;A	G,G;A(G)(F*1),G;A	G,140a;C	40(Q),G;A	G,G;A(G)(F*1),G;A	G,136a;C	60(Q),G;A	G,G;A(G)(F*1),G;A	G,132a;R$56,Q;A	Q,Q;A(Q)(F*1),Q;r$7,M;R	d,M;n	M,N;U	S,N;C(N)(J*1),N;C-389564586(N),N;A	M,J;U	d,M;C(J)(H*1),F;r$12,N;R	J,N;n	N,M;U	d,M;C(M)(L*1),L;C	606105819(L),L;A	J,M;U	N,J;C(N)(X*1),d;r$17,L;R	N,L;n	L,J;U	J,M;C(M)(Z*1),Z;C-1044525330(Z),Z;A	L,J;U	N,L;C(E)(J*1),M;r$22,Z;R	J,Z;n	Z,L;U	L,N;C(F)(N*1),F;C-176418897(F),F;A	Z,N;U	J,Z;A	148a,L;C(L)(N*1),S;r$7,F;R	N,F;n	F,Z;U	Z,J;C(J)(d*1),Z;C	1200080426(Z),Z;A	N,d;U	F,N;A	180a,L;C(F)(L*1),J;r$12,Z;R	F,Z;n	Z,N;U	N,d;C(d)(M*1),N;C-1473231341(N),N;A	F,d;U	Z,F;A	168a,L;C(L)(Z*1),M;r$17,N;R	Z,N;n	N,F;U	F,d;C(d)(S*1),F;C-45705983(F),F;A	Z,S;U	N,Z;A	136a,d;C(d)(N*1),L;r$22,F;R	N,F;n	F,Z;U	Z,S;C(J)(S*1),S;C	1770035416(S),S;A	F,Z;U	N,F;A	140a,H;C(H)(Z*1),J;r$7,S;R	Z,S;n	S,F;U	N,F;C(M)(F*1),F;C-1958414417(F),F;A	S,N;U	Z,S;A	d,M;A	176a,d;R	N,d;r$12,F;R	N,F;n	F,S;U	S,Z;C(L)(Z*1),L;C-42063(L),L;A	F,S;U	N,F;A	164a,Z;R	S,Z;r$17,L;R	S,L;n	L,F;U	F,N;C(J)(N*1),F;C-1990404162(F),F;A	S,N;U	L,S;C(Q)(L*1),J;r$22,F;R	L,F;n	F,S;U	S,N;C(d)(N*1),N;C	1804603682(N),N;A	F,S;U	L,F;C(G)(S*1),d;r$7,N;R	S,N;n	N,F;U	L,F;C(Z)(F*1),F;C-40341101(F),F;A	S,L;U	N,S;A	160a,Z;R	N,Z;r$12,F;R	N,F;n	F,S;U	L,S;C(J)(S*1),L;C-1502002290(L),L;A	F,S;U	N,F;C(E)(S*1),J;r$17,L;R	S,L;n	L,F;U	N,F;C(d)(F*1),F;C	1236535329(F),F;C(H)(L*1),N;r$22,F;R	L,F;A	F,d;U	L,F;n	F,S;U	L,S;C(Z)(S*1),F;C-165796510(F),F;A	172a,S;C(S)(d*1),Z;r$5,F;R	d,F;A	F,52a;U	d,F;n	F,L;U	d,L;C(J)(L*1),F;C-1069501632(F),F;A	52a,L;C(X)(L*1),J;r$9,F;R	L,F;A	F,316a;U	L,F;n	d,F;U	L,F;C(N)(F*1),F;C	643717713(F),F;A	316a,N;C(M)(N*1),d;r$14,F;R	N,F;A	F,312a;U	N,F;n	L,F;U	N,F;C(Z)(F*1),F;C-373897302(F),F;A	312a,L;C(G)(L*1),Z;r$20,F;R	L,F;A	F,308a;U	L,F;n	F,N;U	L,N;C(J)(N*1),F;C-701558691(F),F;A	308a,N;A	184a,S;C(S)(N*1),G;r$5,F;R	N,F;A	F,304a;U	N,F;n	F,L;U	N,L;C(d)(L*1),F;C	38016083(F),F;A	304a,L;A	168a,d;R	L,d;r$9,F;R	L,F;A	F,300a;U	L,F;n	F,N;U	L,N;C(Z)(N*1),F;C-660478335(F),F;A	300a,N;C(Q)(N*1),Z;r$14,F;R	N,F;A	F,296a;U	N,F;n	F,L;U	N,L;C(G)(L*1),F;C-405537848(F),F;A	296a,L;A	S,G;A	156a,S;C(S)(L*1),E;r$20,F;R	L,F;A	F,292a;U	L,F;n	F,N;U	L,N;C(d)(N*1),F;C	568446438(F),F;A	292a,N;A	180a,d;C(d)(N*1),S;r$5,F;R	N,F;U	F,N;n	L,N;A	292a,L;U	L,N;C(Z)(N*1),N;C-1019803690(N),N;A	164a,Z;C(Z)(F*1),J;r$9,N;R	F,N;A	N,288a;U	F,N;n	N,L;U	F,L;C(E)(L*1),N;C-187363961(N),N;A	288a,L;A	152a,Z;R	L,Z;r$14,N;R	L,N;A	N,284a;U	L,N;n	F,N;U	L,N;C(S)(N*1),F;C	1163531501(F),F;A	284a,N;A	148a,S;C(S)(N*1),E;r$20,F;R	N,F;A	F,280a;U	N,F;n	F,L;U	N,L;C(J)(L*1),F;C-1444681467(F),F;A	280a,L;A	S,J;A	176a,S;R	L,S;r$5,F;R	L,F;A	F,276a;U	L,F;n	F,N;U	L,N;C(Z)(N*1),F;C-51403784(F),F;A	276a,N;C(X)(N*1),Z;r$9,F;R	N,F;A	F,208a;U	N,F;n	L,F;U	N,F;C(E)(F*1),F;C	1735328473(F),F;A	208a,L;C(d)(L*1),E;r$14,F;R	L,F;U	F,L;n	L,N;A	208a,d;U	d,N;C(S)(N*1),N;C-1926607734(N),N;C(H)(F*1),S;r$20,N;R	F,N;U	N,L;C(Z)(L*1),L;C-378558(L),L;U	N,F;C(Q)(N*1),Z;r$4,L;R	N,L;U	L,F;C(E)(F*1),F;C-2022574463(F),F;U	L,N;A	160a,d;C(d)(L*1),E;r$11,F;R	L,F;U	F,N;C(S)(N*1),N;C	1839030562(N),N;U	F,L;C(G)(F*1),S;r$16,N;R	F,N;U	N,L;C(Z)(L*1),L;C-35309556(L),L;U	N,F;C(J)(N*1),Z;r$23,L;R	N,L;U	L,F;C(E)(F*1),F;C-1530992060(F),F;U	L,N;C(M)(L*1),E;r$4,F;R	L,F;U	F,N;C(S)(N*1),N;C	1272893353(N),N;U	F,L;A	164a,S;C(S)(F*1),H;r$11,N;R	F,N;U	N,L;C(Z)(L*1),L;C-155497632(L),L;U	N,F;A	172a,Z;C(Z)(N*1),G;r$16,L;R	N,L;U	L,F;C(E)(F*1),F;C-1094730640(F),F;U	L,N;A	156a,S;C(S)(L*1),E;r$23,F;R	L,F;U	F,N;C(H)(N*1),H;C	681279174(H),H;U	F,L;A	144a,N;R	F,N;r$4,H;R	F,H;U	H,L;C(G)(L*1),L;C-358537222(L),L;U	H,F;A	168a,d;R	H,d;r$11,L;R	H,L;U	L,F;C(E)(F*1),F;C-722521979(F),F;U	L,H;A	S,E;A	176a,S;C(S)(L*1),G;r$16,F;R	L,F;U	F,H;C(N)(H*1),H;C	76029189(H),H;U	F,L;A	132a,N;R	F,N;r$23,H;R	F,H;U	H,L;C(d)(L*1),L;C-640364487(L),L;U	H,F;A	152a,d;R	H,d;r$4,L;R	H,L;U	L,F;C(G)(F*1),F;C-421815835(F),F;U	L,H;R	L,Z;r$11,F;R	L,F;U	F,H;C(N)(H*1),H;C	530742520(H),H;U	F,L;A	F,N;AY	F;C(J)(N*1),G;r$16,H;R	N,H;U	H,L;C(d)(L*1),N;C-995338651(N),N;A	H,L;AY	H;R	L,Q;r$23,N;R	L,N;AH	N,F;U	F,L;C(Z)(L*1),F;C-198630844(F),F;A	N,L;AY	N;R	L,X;r$6,F;R	L,F;AH	F,H;U	H,L;C(G)(L*1),H;C	1126891415(H),H;A	F,L;AY	F;R	L,S;r$10,H;R	L,H;AH	H,N;U	L,N;C(Q)(N*1),N;C-1416354905(N),N;A	H,Q;AY	H;C(E)(Q*1),L;r$15,N;R	Q,N;AH	N,F;U	Q,F;C(X)(F*1),F;C-57434055(F),F;A	N,Q;AY	N;C(M)(Q*1),X;r$21,F;R	Q,F;AH	F,H;U	Q,H;C(S)(H*1),H;C	1700485571(H),H;A	F,Q;AY	F;A	160a,S;R	Q,S;r$6,H;R	Q,H;AH	H,N;U	Q,N;C(L)(N*1),N;C-1894986606(N),N;A	H,Q;AY	H;A	180a,L;R	Q,L;r$10,N;R	Q,N;AH	N,F;U	Q,F;C(X)(F*1),F;C-1051523(F),F;A	N,Q;AY	N;A	132a,X;R	Q,X;r$15,F;R	Q,F;AH	F,H;U	H,Q;C(S)(Q*1),H;C-2054922799(H),H;A	F,Q;AY	F;A	144a,S;R	Q,S;r$21,H;R	Q,H;AH	H,N;U	N,Q;C(L)(Q*1),N;C	1873313359(N),N;A	H,Q;AY	H;A	164a,L;R	Q,L;r$6,N;R	Q,N;AH	N,F;U	F,Q;C(X)(Q*1),F;C-30611744(F),F;A	N,Q;AY	N;A	184a,X;R	Q,X;r$10,F;R	Q,F;AH	F,H;U	Q,H;C(S)(H*1),H;C-1560198380(H),H;A	F,Q;AY	F;A	140a,S;R	Q,S;r$15,H;R	Q,H;AH	H,N;U	N,Q;C(L)(Q*1),N;C	1309151649(N),N;A	H,Q;AY	H;A	152a,L;R	Q,L;r$21,N;R	Q,N;AH	N,F;U	Q,F;C(X)(F*1),F;C-145523070(F),F;A	N,Q;AY	N;A	168a,X;R	Q,X;r$6,F;R	Q,F;A	124a,Z;R	F,Z;AH	F,H;U	Q,H;C(S)(H*1),H;C-1120210379(H),H;A	F,Q;AY	F;r$10,H;R	Q,H;A	212a,S;R	H,S;AH	H,N;U	Q,N;C(L)(N*1),N;C	718787259(N),N;r$15,N;R	H,N;A	56a,Q;R	N,Q;A	68a,L;R	N,L;AH	N,F;U	F,H;C(X)(H*1),F;C-343485551(F),F;r$21,F;R	L,F;B	336a,H;B	344a,N;A	Z,(N)(H*1);A	320a,L;A	S,(N)(L*1);A	324a,X;A	Q,(N)(X*1);A	328a,d;A	F,(N)(d*1);A	d,E;A	116a,d;I	d,$1;T	a1
B	m+0(FP),E
A	l1+12(FP),G
B	N,F
A	l0+8(FP),J
A	332a,H;A	60a,Q;U	N,N;a3:C-56(N),M;Ak	M;K	M,M;Y	a4;C(N)(G*1),J;C	24(J),J;U	G,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
B	m+0(FP),E
A	l1+12(FP),G
B	344a,F
A	l0+8(FP),J
A	332a,H;A	60a,Q;a4:C	16(G),M;B(F)(M*1),M;C	80(G),N;B	M,(F)(N*1);A	G,M;B	M,336a;C	4(G),N;A	N,328a;C	8(G),L;A	L,324a;C	12(G),S;A	S,320a;A(F)(M*1),X;A(F)(N*1),Z;A(F)(L*1),d;A(F)(S*1),G;B	E,352a;A$1,E;A	E,112a;V	a6;a5:C-1(d),E;A	128a,G;R$64,G
A	l0+8(FP),J
A	332a,H;B	336a,M;A	G,Q;A	F,Z;A	N,d;A	S,G;A	E,112a;B	344a,F;A	328a,N;A	320a,S;a6:A	Z,64a;A	G,268a;A	d,272a;A	X,120a;A	Q,128a;C	16(Q),J;A	J,J;A(J)(F*1),J;A	J,200a;C	32(Q),E;A	E,E;A(E)(F*1),E;A	E,196a;C	48(Q),H;A	H,H;A(H)(F*1),H;A	H,192a;A	Q,N;A(N)(F*1),N;A	N,188a;C	36(Q),L;A	L,L;A(L)(F*1),L;A	L,108a;C	52(Q),S;A	S,S;A(S)(F*1),S;A	S,104a;C	4(Q),M;A	M,M;A(M)(F*1),M;A	M,100a;C	20(Q),S;A	S,S;A(S)(F*1),S;U	G,d;n	Z,d;U	G,d;R	X,d;C(d)(N*1),d;C-680876936(d),d;C	12(Q),X;A	X,X;A(X)(F*1),X;A	X,96a;C	8(Q),N;A	N,N;A(N)(F*1),N;A	N,92a;R	M,G;A	272a,M;U	M,Z;R	M,N;A	64a,H;R	H,X;C	28(Q),L;A	L,L;A(L)(F*1),L;A	L,88a;C	24(Q),E;A	E,E;A(E)(F*1),E;A	E,84a;C	44(Q),L;A	L,L;A(L)(F*1),L;A	L,80a;C	40(Q),L;A	L,L;A(L)(F*1),L;A	L,76a;C	60(Q),L;A	L,L;A(L)(F*1),L;A	L,72a;R$56,Q;A	Q,Q;A(Q)(F*1),Q;r$7,d;R	H,d;n	d,Z;U	M,Z;C(Z)(G*1),Z;C-389564586(Z),Z;A	H,G;U	d,H;C(d)(J*1),F;r$12,Z;R	d,Z;n	Z,H;U	G,H;C(H)(N*1),H;C	606105819(H),H;A	d,N;U	Z,d;C(Z)(S*1),G;r$17,H;R	Z,H;n	H,d;U	d,N;C(N)(X*1),N;C-1044525330(N),N;A	H,X;U	Z,H;C(E)(X*1),d;r$22,N;R	X,N;n	N,H;U	H,Z;C(F)(Z*1),F;C-176418897(F),F;A	N,H;U	X,N;A	88a,Z;C(Z)(H*1),M;r$7,F;R	H,F;n	F,N;U	N,X;C(X)(G*1),N;C	1200080426(N),N;A	H,X;U	F,H;A	196a,Z;C(F)(Z*1),G;r$12,N;R	F,N;n	N,H;U	H,X;C(X)(d*1),H;C-1473231341(H),H;A	F,X;U	N,F;A	108a,d;C(d)(N*1),Z;r$17,H;R	N,H;n	H,F;U	F,X;C(X)(M*1),F;C-45705983(F),F;A	N,M;U	H,N;A	76a,X;C(X)(H*1),d;r$22,F;R	H,F;n	F,N;U	N,M;C(G)(M*1),M;C	1770035416(M),M;A	F,N;U	H,F;A	X,G;A	80a,X;C(X)(N*1),J;r$7,M;R	N,M;n	M,F;U	H,F;C(Z)(F*1),F;C-1958414417(F),F;A	M,H;U	N,M;A	192a,Z;R	H,Z;r$12,F;R	H,F;n	F,M;U	M,N;C(d)(N*1),M;C-42063(M),M;A	F,N;U	H,F;A	104a,d;R	N,d;r$17,M;R	N,M;n	M,F;U	F,H;C(J)(H*1),F;C-1990404162(F),F;A	N,H;U	M,N;C(Q)(M*1),J;r$22,F;R	M,F;n	F,N;U	N,H;C(Z)(H*1),H;C	1804603682(H),H;A	F,N;U	M,F;C(L)(N*1),Z;r$7,H;R	N,H;n	H,F;U	M,F;C(d)(F*1),F;C-40341101(F),F;A	N,M;U	H,N;A	100a,d;R	H,d;r$12,F;R	H,F;n	F,N;U	M,N;C(J)(N*1),M;C-1502002290(M),M;A	F,N;U	H,F;C(E)(N*1),J;r$17,M;R	N,M;n	M,F;U	H,F;C(Z)(F*1),F;C	1236535329(F),F;C(X)(M*1),H;r$22,F;R	M,F;A	F,Z;U	M,F;n	F,N;U	M,N;C(d)(N*1),F;C-165796510(F),F;A	188a,N;C(N)(Z*1),d;r$5,F;R	Z,F;A	F,260a;U	Z,F;n	F,M;U	Z,M;C(J)(M*1),F;C-1069501632(F),F;A	260a,M;C(S)(M*1),J;r$9,F;R	M,F;A	F,256a;U	M,F;n	Z,F;U	M,F;C(H)(F*1),F;C	643717713(F),F;A	256a,H;C(G)(H*1),Z;r$14,F;R	H,F;A	F,252a;U	H,F;n	M,F;U	H,F;C(d)(F*1),F;C-373897302(F),F;A	252a,M;C(L)(M*1),d;r$20,F;R	M,F;A	F,248a;U	M,F;n	F,H;U	M,H;C(J)(H*1),F;C-701558691(F),F;A	248a,H;A	200a,L;C(L)(H*1),J;r$5,F;R	H,F;A	F,244a;U	H,F;n	F,M;U	H,M;C(Z)(M*1),F;C	38016083(F),F;A	244a,M;A	108a,Z;R	M,Z;r$9,F;R	M,F;A	F,240a;U	M,F;n	F,H;U	M,H;C(d)(H*1),F;C-660478335(F),F;A	240a,H;C(Q)(H*1),d;r$14,F;R	H,F;A	F,236a;U	H,F;n	F,M;U	H,M;C(J)(M*1),F;C-405537848(F),F;A	236a,M;A	96a,N;C(N)(M*1),E;r$20,F;R	M,F;A	F,232a;U	M,F;n	F,H;U	M,H;C(Z)(H*1),F;C	568446438(F),F;A	232a,H;A	196a,Z;C(Z)(H*1),N;r$5,F;R	H,F;U	F,H;n	M,H;A	232a,M;U	M,H;C(d)(H*1),H;C-1019803690(H),H;A	104a,d;C(d)(F*1),J;r$9,H;R	F,H;A	H,228a;U	F,H;n	H,M;U	F,M;C(E)(M*1),H;C-187363961(H),H;A	228a,M;A	92a,d;R	M,d;r$14,H;R	M,H;A	H,224a;U	M,H;n	F,H;U	M,H;C(N)(H*1),F;C	1163531501(F),F;A	224a,H;A	88a,N;C(N)(H*1),E;r$20,F;R	H,F;A	F,220a;U	H,F;n	F,M;U	H,M;C(J)(M*1),F;C-1444681467(F),F;A	220a,M;A	N,J;A	192a,N;R	M,N;r$5,F;R	M,F;A	F,216a;U	M,F;n	F,H;U	M,H;C(d)(H*1),F;C-51403784(F),F;A	216a,H;C(S)(H*1),d;r$9,F;R	H,F;A	F,264a;U	H,F;n	M,F;U	H,F;C(E)(F*1),F;C	1735328473(F),F;A	264a,M;C(Z)(M*1),E;r$14,F;R	M,F;U	F,M;n	M,H;A	264a,Z;U	Z,H;C(N)(H*1),H;C-1926607734(H),H;C(X)(F*1),N;r$20,H;R	F,H;U	H,M;C(d)(M*1),M;C-378558(M),M;U	H,F;C(Q)(H*1),Z;r$4,M;R	H,M;U	M,F;C(E)(F*1),F;C-2022574463(F),F;U	M,H;A	100a,d;C(d)(M*1),E;r$11,F;R	M,F;U	F,H;C(N)(H*1),H;C	1839030562(H),H;U	F,M;C(L)(F*1),N;r$16,H;R	F,H;U	H,M;C(Z)(M*1),M;C-35309556(M),M;U	H,F;C(J)(H*1),Z;r$23,M;R	H,M;U	M,F;C(E)(F*1),F;C-1530992060(F),F;U	M,H;C(G)(M*1),E;r$4,F;R	M,F;U	F,H;C(N)(H*1),H;C	1272893353(H),H;U	F,M;A	104a,N;C(N)(F*1),X;r$11,H;R	F,H;U	H,M;C(Z)(M*1),M;C-155497632(M),M;U	H,F;A	188a,Z;C(Z)(H*1),L;r$16,M;R	H,M;U	M,F;C(E)(F*1),F;C-1094730640(F),F;U	M,H;A	96a,N;C(N)(M*1),E;r$23,F;R	M,F;U	F,H;C(X)(H*1),H;C	681279174(H),H;U	F,M;A	84a,X;R	F,X;r$4,H;R	F,H;U	H,M;C(L)(M*1),M;C-358537222(M),M;U	H,F;A	108a,L;R	H,L;r$11,M;R	H,M;U	M,F;C(E)(F*1),F;C-722521979(F),F;U	M,H;A	192a,d;C(d)(M*1),E;r$16,F;R	M,F;U	F,H;C(X)(H*1),H;C	76029189(H),H;U	F,M;A	72a,X;R	F,X;r$23,H;R	F,H;U	H,M;C(L)(M*1),M;C-640364487(M),M;U	H,F;A	92a,L;R	H,L;r$4,M;R	H,M;U	M,F;C(E)(F*1),F;C-421815835(F),F;U	M,H;R	M,Z;r$11,F;R	M,F;U	F,H;C(X)(H*1),H;C	530742520(H),H;U	F,M;A	F,X;AY	F;C(J)(X*1),E;r$16,H;R	X,H;U	H,M;C(L)(M*1),M;C-995338651(M),M;A	H,L;AY	H;R	L,Q;r$23,M;R	L,M;AH	M,F;U	F,L;C(Z)(L*1),F;C-198630844(F),F;A	M,L;AY	M;R	L,S;r$6,F;R	L,F;AH	F,H;U	H,L;C(E)(L*1),H;C	1126891415(H),H;A	F,L;AY	F;C(d)(L*1),X;r$10,H;R	L,H;AH	H,M;U	L,M;C(Q)(M*1),M;C-1416354905(M),M;A	H,Q;AY	H;R	Q,N;r$15,M;R	Q,M;AH	M,F;U	Q,F;C(S)(F*1),F;C-57434055(F),F;A	M,Q;AY	M;C(G)(Q*1),L;r$21,F;R	Q,F;AH	F,H;U	Q,H;C(X)(H*1),H;C	1700485571(H),H;A	F,Q;AY	F;A	100a,S;R	Q,S;r$6,H;R	Q,H;AH	H,M;U	Q,M;C(N)(M*1),M;C-1894986606(M),M;A	H,N;AY	H;A	196a,Q;R	N,Q;r$10,M;R	N,M;AH	M,F;U	N,F;C(L)(F*1),F;C-1051523(F),F;A	M,N;AY	M;A	72a,L;R	N,L;r$15,F;R	N,F;AH	F,H;U	H,N;C(S)(N*1),H;C-2054922799(H),H;A	F,N;AY	F;A	84a,S;R	N,S;r$21,H;R	N,H;AH	H,M;U	M,N;C(Q)(N*1),M;C	1873313359(M),M;A	H,N;AY	H;A	104a,Q;R	N,Q;r$6,M;R	N,M;AH	M,F;U	F,N;C(L)(N*1),F;C-30611744(F),F;A	M,N;AY	M;A	200a,L;R	N,L;r$10,F;R	N,F;AH	F,H;U	N,H;C(S)(H*1),H;C-1560198380(H),H;A	F,N;AY	F;A	80a,S;R	N,S;r$15,H;R	N,H;AH	H,M;U	M,N;C(Q)(N*1),M;C	1309151649(M),M;A	H,N;AY	H;A	92a,Q;R	N,Q;r$21,M;R	N,M;AH	M,F;U	N,F;C(L)(F*1),F;C-145523070(F),F;A	M,N;AY	M;A	108a,L;R	N,L;r$6,F;R	N,F;A	120a,X;R	F,X;AH	F,H;U	N,H;C(S)(H*1),H;C-1120210379(H),H;A	F,N;AY	F;r$10,H;R	N,H;A	268a,S;R	H,S;AH	H,M;U	N,M;C(Q)(M*1),M;C	718787259(M),M;r$15,M;R	H,M;A	272a,N;R	M,N;A	64a,Q;R	M,Q;AH	M,F;U	F,H;C(L)(H*1),F;C-343485551(F),F;r$21,F;R	Q,F;B	336a,H;B	344a,M;A	X,(M)(H*1);A	320a,Q;A	S,(M)(Q*1);A	324a,L;A	N,(M)(L*1);A	328a,Z;A	F,(M)(Z*1);A	112a,d;I	d,$1;T	a5;A	332a,F;A$0,(M)(F*1)
B	m+0(FP),E
A	60a,J;A$64,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;U	E,E
A E,r0+16(FP)
c
a7:B	32(F),G;B	336a,F;A(G)(F*1),F
A	l0+8(FP),J
A	J,H;A	F,(G)(H*1);A	328a,F;A(G)(F*1),F;C	4(J),H;A	F,(G)(H*1);A	324a,F;A(G)(F*1),F;C	8(J),H;A	F,(G)(H*1);A	320a,F;A(G)(F*1),F;R$12,J;A	F,(G)(J*1);A$1,E
A E,r0+16(FP)
c

TEXT ·Fn2069(SB),$112-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;A	80(E),Q;A	Q,96a;R$-16,Q;A	Q,76a;A	Q,80(E);l	·_consts+160(SB),F;A(F),F;A	J,G;A$8418371,M;A$3,H;U	N,N;A	F,J;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn11640(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a3;A	E,92a;B	32(F),L;l	·_consts+160(SB),L;A(L),J;B	F,E
A	l0+8(FP),G
A$8884994,M;A$5,H;U	N,N;A	76a,Q;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn11640(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a3;A	E,88a;B	32(F),G;B	·_consts+160(SB),H;A(G)(H*1),H;A	H,84a;C	24(H),M;A	M,100a;A(M)(G*1),J;R$16,H;A(H)(G*1),G;AY	G;AD$30,G;n$1,G;s	G,J;AI$4,J;R$48,J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a3;A	E,80a;A	E,J;B	G,E;A	84a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),F;A	80a,G;C	24(G),Q;A$0,(F)(Q*1);A	100a,Q;A(Q)(F*1),Q;K	Q,Q;Y	a4;A	84a,L;C	19(L),S;W(S)(F*1),S;AN$1,S;y	a0;C	216(L),S;A(S)(F*1),S;K	S,S;T	a1;a0:C	32(L),S;V	a2;a1:B	·_consts+168(SB),X;A(X)(F*1),X;R	S,X;A	X,X;A(X)(F*1),S;a2:A	S,S;A(S)(F*1),S;A	Q,X;AI$4,Q;A	L,L;W(L)(F*1),L;C	32(G),Z;R	S,Q;I	L,$1;T	ab;A	X,L;n$3,X;K	X,X;T	a9;V	a5;a3:U	E,E
A E,r0+16(FP)
c
a4:C	20(G),Q;A$27974944,(F)(Q*1);B	·_consts+160(SB),Q;A(F)(Q*1),J;A$8418371,M;A$3,H;A	92a,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11631(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),F;l	·_consts+160(SB),F;A(F),J;A	80a,G;A$8884994,M;A$5,H;A	88a,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11631(SB)
B	m+0(FP),F
I	40(F),$0;T	a3;A	96a,G;A	G,80(F);A	80a,E
A E,r0+16(FP)
c
a5:AJ	L;n$268435455,L;I	L,$3;y	a7;V	a4;a6:R$64,Z;A	L,S;a7:C	8(S),L;B(L)(F*1),L;C	8(Z),X;B	L,(F)(X*1);A	S,L;B(L)(F*1),L;A	Z,X;B	L,(F)(X*1);C	24(S),L;A	L,L;B(L)(F*1),L;C	24(Z),X;A	X,X;B	L,(F)(X*1);C	16(S),L;A	L,L;B(L)(F*1),L;C	16(Z),X;A	X,X;B	L,(F)(X*1);C	40(S),L;A	L,L;B(L)(F*1),L;C	40(Z),X;A	X,X;B	L,(F)(X*1);C	32(S),L;A	L,L;B(L)(F*1),L;C	32(Z),X;A	X,X;B	L,(F)(X*1);C	48(S),L;A	L,L;B(L)(F*1),L;C	48(Z),X;A	X,X;B	L,(F)(X*1);C	56(S),L;A	L,L;B(L)(F*1),L;C	56(Z),X;A	X,X;B	L,(F)(X*1);C	64(S),L;I	L,Q;T	a6;V	a4;a8:AJ	X;a9:C	8(S),d;B(d)(F*1),d;C	8(Z),J;B	d,(F)(J*1);A	S,d;B(d)(F*1),d;A	Z,J;B	d,(F)(J*1);R$16,Z;R$16,S;I	X,$1;T	a8;V	a5;aa:R$16,Z;A	L,S;ab:C	4(S),L;A	L,L;A(L)(F*1),L;A	S,X;A(X)(F*1),X;C	8(S),d;A	d,d;A(d)(F*1),d;C	8(Z),J;A	J,J;A	d,(F)(J*1);C	4(Z),J;A	J,J;A	L,(F)(J*1);A	Z,L;A	X,(F)(L*1);K$65280,d;Y	ac;A	X,L;AA(F)(L*1);ac:C	12(S),L;A	L,L;A(L)(F*1),L;C	12(Z),X;A	X,X;A	L,(F)(X*1);C	16(S),L;I	L,Q;T	aa;V	a4

TEXT ·Fn2095(SB),$144-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;C	28(J),F;A(G)(F*1),F;K	F,F;Y	a0;B E,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;T	a2
c
a0:C	16(J),F;A	F,100a;A(F)(G*1),J;R$-8,J;B E,(f);A J,8a;P ·gcasmFwdFn1922(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),F;A	100a,N;A(N)(F*1),N;R$-8,N;A	N,N;A(N)(F*1),N;A	N,92a;C	8(N),Q;A	Q,100a;C	32(N),L;A	L,96a;B(L)(F*1),S;B(Q)(F*1),X;Ag	S,S;AP	a1;B	X,112a;C	16(N),G;B(G)(F*1),G;V	a4;a1:A	N,N;B	N,128a;A(F)(N*1),J;A$8,G;B	X,M;U	H,H;B E,(f);A J,8a;B G,16a;B M,24a;B H,32a;P ·gcasmFwdFn1912(SB);D 40a,E
B	m+0(FP),F
I	40(F),$0;T	a2;A	92a,G;C	16(G),J;B	32(F),F;A	J,J;B$0,(F)(J*1);B	128a,J;A	E,(F)(J*1);C	24(G),E;B$0,(F)(E*1);A	96a,E;B$0,(F)(E*1);A	100a,E;B$8,(F)(E*1)
c
a2:
c
a3:AF-1(N),S;B	120a,G;INCQ	G;A	92a,N;B	112a,X;a4:B	G,120a;B	S,104a;A	N,H;A$4294967295,M;AF(M)(X*1),J;ANDQ	G,J;AI$4,J;R(F)(H*1),J;B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),F;B	104a,N;j	N,$1;T	a3;A	100a,Q;B(Q)(F*1),X;A	92a,N;V	a1

TEXT ·Fn2120(SB),$96-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,64a;C-16(M),H;A	H,80(E);C-4(M),N;A	N,76a;A$0,(F)(N*1);C-8(M),N;A	N,72a;A$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;A	H,N;C-4(M),Q;A	Q,(F)(N*1);C-12(M),N;C-8(M),Q;A	Q,(F)(N*1);A$9511338,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;I	E,$-1;Y	a1;B	32(F),G
A	l0+8(FP),H
R$16,H;A(H)(G*1),H;R$-8,H;A	H,H;A(G)(H*1),H;A	72a,M;l	G,M;D(M),M;A	76a,N;A(N)(G*1),N;A(H)(G*1),H;Ag	M,M;AK	a0;A$1,E;V	a5;a0:A	H,60a;AF	1(M),G;V	a3;a1:A	64a,E;A	E,80(F)
c
a2:A	68a,N;R$16,N;B	H,G;a3:A	N,68a;B	G,80a;B	F,E;A	N,J;B E,(f);A J,8a;P ·gcasmFwdFn1942(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;A	60a,J;A	E,M;B	G,E;A	68a,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn1943(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;B	32(F),G;K	E,E;Y	a4;B	80a,H;DECQ	H;j	H,$2;AO	a2;A$1,E;V	a5;a4:U	E,E;a5:
A	l1+12(FP),J
R$8,J;K	E,E;A$2,E;A$3,H;z	H,E;A	E,(G)(J*1);V	a1;a6:
c

TEXT ·Fn21397(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	F,52a;A	H,68a;U	N,N;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$1,G;V	a1;a3:A	E,N;A	M,G;B	F,E;A	H,M;a4:A	M,60a;A	G,64a;A	N,56a;A$8798103,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;Y	a5;A	56a,E;V	a6;a5:A	56a,F;K	F,F;T	a9;A	64a,E;a6:
B	m+0(FP),F
B	32(F),H;A	64a,M;R$20,M;A	M,N;A(N)(H*1),H;K	H,H;T	a3;K	E,E;T	a7;B	F,E;A	52a,F;V	a2;a7:
A	l0+8(FP),G
R$4,G;A	E,J;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18895(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;Y	a8;B	F,E;A	52a,F;V	a2;a8:B	F,E;A	52a,F;U	G,G;V	a1;a9:
B	m+0(FP),E
B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;A$9110302,J;A$38,G;A$8672972,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;B	32(E),F;A	68a,H;A	H,N;A	60a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:U	E,E
A E,r0+16(FP)
c
ab:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn21526(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	E,m+0(FP)
A	F,52a;A	H,68a;U	J,J;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$-2,G;V	a1;a3:A	E,J;A	M,G;B	F,E;A	H,M;a4:A	M,60a;A	G,64a;A	J,56a;A$8872313,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;Y	a5;A	56a,E;V	a6;a5:A	56a,F;K	F,F;T	a9;A	64a,E;a6:
B	m+0(FP),F
B	32(F),H;A	64a,M;R$20,M;A	M,N;A(N)(H*1),H;K	H,H;T	a3;K	E,E;T	a7;B	F,E;A	52a,F;V	a2;a7:A	E,J;A$-1,G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;Y	a8;B	F,E;A	52a,F;V	a2;a8:B	F,E;A	52a,F;U	G,G;V	a1;a9:
B	m+0(FP),E
B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;A$9112688,J;A$233,G;A$8675488,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;B	32(E),F;A	68a,H;A	H,N;A	60a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:U	E,E
A E,r0+16(FP)
c
ab:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn21572(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),N;K	N,N;Y	a2
B	E,m+0(FP)
A	F,52a;A	H,68a;U	J,J;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$1,G;V	a1;a3:A	N,G;A	Q,N;a4:A	N,Q;W(M)(Q*1),Q;I	Q,$115;T	a6;A	N,64a;A	G,56a;A	J,60a;C	1(N),G;A$8873217,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	a5;B	F,E;A	56a,G;A	52a,F;B	H,M;A	60a,J;A	68a,H;V	a6;a5:A	60a,M;K	M,M;T	a8;B	F,E;A	56a,G;A	52a,F;B	H,M;A	G,J;A	68a,H;a6:C	20(G),N;A	N,Q;A(M)(Q*1),Q;K	Q,Q;T	a3;K	J,J;Y	a2;A$-1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;Y	a7;B	F,E;A	52a,F;V	a2;a7:B	F,E;A	52a,F;U	G,G;V	a1;a8:B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;A$9111962,J;A$312,G;A$8674888,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),F;A	68a,H;A	H,N;A	64a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:U	E,E
A E,r0+16(FP)
c
aa:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn2159(SB),$96-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,64a;C-16(M),H;A	H,80(E);C-4(M),N;A	N,76a;A$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$8391991,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;I	E,$-1;Y	aa;B	32(F),H
A	l0+8(FP),N
R$16,N;A(N)(H*1),N;R$-8,N;A	N,N;A	76a,Q;A(Q)(H*1),Q;A	Q,72a;C	8(Q),L;W(H)(L*1),L;A(H)(N*1),N;I	L,$7;Y	a3;I	L,$8;Y	a0;U	E,E;V	a2;a0:A	Q,L;A(L)(H*1),L;R$16,L;A(L)(H*1),J;B	·_consts+176(SB),L;A(L)(H*1),G;I	G,J;T	a1;A$1,E;V	a2;a1:B	N,80a;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13700(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;B	80a,N;A	72a,Q;a2:K	E,E;Y	a4;a3:A(H)(N*1),J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn1939(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;A	E,60a;B	G,E;A$1,J;A$4,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11470(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;A	E,68a;B	32(F),H;A	E,M;A	60a,N;A	N,(H)(M*1);A	E,J;A	72a,G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn1980(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),G;A	68a,F;V	a5;a4:B	·_consts+184(SB),N;A(H)(N*1),J;B	F,E;A$8522245,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn1920(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),G;U	F,F;a5:K	F,F;T	a6
A	l1+12(FP),J
B	G,F;B	E,G;A$1,E;V	a9;a6:A	F,J;B E,(f);A J,8a;P ·gcasmFwdFn1997(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:
c
a8:B	32(G),F
A	l1+12(FP),J
A	J,H;A	E,(F)(H*1);A$776,E;a9:R$8,J;A	E,(F)(J*1);V	ab;aa:B	F,G;ab:A	64a,E;A	E,80(G)
c

TEXT ·Fn21590(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),N;K	N,N;Y	a2
B	E,m+0(FP)
A	F,52a;A	H,68a;U	J,J;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$1,G;V	a1;a3:A	N,G;A	Q,N;a4:A	N,Q;W(M)(Q*1),Q;I	Q,$115;T	a6;A	N,64a;A	G,56a;A	J,60a;C	1(N),G;A$8873217,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	a5;B	F,E;A	56a,G;A	52a,F;B	H,M;A	60a,J;A	68a,H;V	a6;a5:A	60a,M;K	M,M;T	a8;B	F,E;A	56a,G;A	52a,F;B	H,M;A	G,J;A	68a,H;a6:C	20(G),N;A	N,Q;A(M)(Q*1),Q;K	Q,Q;T	a3;K	J,J;Y	a2;A$-1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;Y	a7;B	F,E;A	52a,F;V	a2;a7:B	F,E;A	52a,F;U	G,G;V	a1;a8:B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;A$9112730,J;A$173,G;A$8675545,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),F;A	68a,H;A	H,N;A	64a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:U	E,E
A E,r0+16(FP)
c
aa:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn21599(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	E,m+0(FP)
A	F,52a;A	H,68a;U	J,J;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$1,G;V	a1;a3:A	E,J;A	M,G;B	F,E;A	H,M;a4:A	M,60a;A	G,64a;A	J,56a;A$8872313,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;Y	a5;A	56a,E;V	a6;a5:A	56a,F;K	F,F;T	a9;A	64a,E;a6:
B	m+0(FP),F
B	32(F),H;A	64a,M;R$20,M;A	M,N;A(N)(H*1),H;K	H,H;T	a3;K	E,E;T	a7;B	F,E;A	52a,F;V	a2;a7:A	E,J;A$-1,G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;Y	a8;B	F,E;A	52a,F;V	a2;a8:B	F,E;A	52a,F;U	G,G;V	a1;a9:
B	m+0(FP),E
B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;A$9112180,J;A$157,G;A$8675575,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;B	32(E),F;A	68a,H;A	H,N;A	60a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:U	E,E
A E,r0+16(FP)
c
ab:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn21609(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	E,m+0(FP)
A	F,52a;A	H,68a;U	J,J;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$1,G;V	a1;a3:A	E,J;A	M,G;B	F,E;A	H,M;a4:A	M,60a;A	G,64a;A	J,56a;A$8872313,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;Y	a5;A	56a,E;V	a6;a5:A	56a,F;K	F,F;T	a9;A	64a,E;a6:
B	m+0(FP),F
B	32(F),H;A	64a,M;R$20,M;A	M,N;A(N)(H*1),H;K	H,H;T	a3;K	E,E;T	a7;B	F,E;A	52a,F;V	a2;a7:A	E,J;A$-1,G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;Y	a8;B	F,E;A	52a,F;V	a2;a8:B	F,E;A	52a,F;U	G,G;V	a1;a9:
B	m+0(FP),E
B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;A$9109586,J;A$164,G;A$8674393,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;B	32(E),F;A	68a,H;A	H,N;A	60a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:U	E,E
A E,r0+16(FP)
c
ab:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn21636(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),N;K	N,N;Y	a2
B	E,m+0(FP)
A	F,52a;A	H,68a;U	J,J;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$1,G;V	a1;a3:A	N,G;A	Q,N;a4:A	N,Q;W(M)(Q*1),Q;I	Q,$115;T	a6;A	N,64a;A	G,56a;A	J,60a;C	1(N),G;A$8873217,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	a5;B	F,E;A	56a,G;A	52a,F;B	H,M;A	60a,J;A	68a,H;V	a6;a5:A	60a,M;K	M,M;T	a8;B	F,E;A	56a,G;A	52a,F;B	H,M;A	G,J;A	68a,H;a6:C	20(G),N;A	N,Q;A(M)(Q*1),Q;K	Q,Q;T	a3;K	J,J;Y	a2;A$-1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;Y	a7;B	F,E;A	52a,F;V	a2;a7:B	F,E;A	52a,F;U	G,G;V	a1;a8:B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;A$9111880,J;A$245,G;A$8674858,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),F;A	68a,H;A	H,N;A	64a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:U	E,E
A E,r0+16(FP)
c
aa:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn21662(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),N;K	N,N;Y	a2
B	E,m+0(FP)
A	F,52a;A	H,68a;U	J,J;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$1,G;V	a1;a3:A	N,G;A	Q,N;a4:A	N,Q;W(M)(Q*1),Q;I	Q,$115;T	a6;A	N,64a;A	G,56a;A	J,60a;C	1(N),G;A$8873217,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	a5;B	F,E;A	56a,G;A	52a,F;B	H,M;A	60a,J;A	68a,H;V	a6;a5:A	60a,M;K	M,M;T	a8;B	F,E;A	56a,G;A	52a,F;B	H,M;A	G,J;A	68a,H;a6:C	20(G),N;A	N,Q;A(M)(Q*1),Q;K	Q,Q;T	a3;K	J,J;Y	a2;A$-1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;Y	a7;B	F,E;A	52a,F;V	a2;a7:B	F,E;A	52a,F;U	G,G;V	a1;a8:B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;A$9111667,J;A$237,G;A$8674798,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),F;A	68a,H;A	H,N;A	64a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:U	E,E
A E,r0+16(FP)
c
aa:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn21770(SB),$72-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	J,J;T	a0;U	F,F;V	a1;a0:B	32(E),F;C	4(J),H;A(H)(F*1),F;a1:K$7,G;Y	a3
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	F,56a;A$60,J;A$9122092,G;A$458,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18827(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;T	a2;B	F,E;U	J,J
A	l2+16(FP),G
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn21771(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a4;U	E,E
A E,r0+24(FP)
c
a2:A	E,60a;B	32(F),H;C	12(E),M;B$962072676352,N;B	N,(H)(M*1);A	E,M;A	56a,N;A	N,(H)(M*1);C	8(E),M
A	l1+12(FP),N
A	N,(H)(M*1);C	36(E),M;A$4294967295,N;B	N,(H)(M*1);C	28(E),M;B$12884901887,N;B	N,(H)(M*1);A	E,J
A	l2+16(FP),G
B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn21771(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;T	a5;B	32(F),H;A	60a,N;R$44,N;A(N)(H*1),J;B	F,E;A$9122092,G;A$713,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;A	60a,H;R$48,H;A(H)(F*1),J;A$9122092,G;A$714,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;A	60a,N;C	20(N),Q;A(Q)(F*1),J;R$24,N;A(N)(F*1),G;A$9122092,M;A$715,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;A	60a,J;A$9122092,G;A$716,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;a3:U	E,E
A E,r0+24(FP)
c
a4:U	E,E
A E,r0+24(FP)
c
a5:A	60a,E
A E,r0+24(FP)
c

TEXT ·Fn21788(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;C-16(H),N;A	N,80(E);C-4(H),N;A$0,(F)(N*1);K	J,J;T	a0;U	Q,Q;V	a1;a0:C	4(J),Q;A(Q)(F*1),Q;a1:
B	E,m+0(FP)
A	H,60a;K	G,G;Y	aa;A	N,76a;A	Q,68a;A	G,L;A(L)(F*1),F;K	F,F;Y	a4;V	a3;a2:A	H,G;a3:A	G,64a;A$8520368,J;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;Y	a5
B	m+0(FP),E
B	32(E),F;A	64a,H;R$20,H;A	H,N;A(N)(F*1),F;K	F,F;T	a2;A	60a,H;A	76a,N;A	68a,Q;a4:U	G,G;V	a6;a5:
B	m+0(FP),E
A	60a,H;A	76a,N;A	68a,Q;A	64a,G;a6:K	G,G;Y	aa;C-4(H),F;A	G,J;A	F,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18922(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	ab;B	32(F),H;A	76a,N;A(N)(H*1),Q;K	E,E;Y	a9;K	Q,Q;Y	a9;C	8(Q),N;A(N)(H*1),J;B	F,E;U	G,G;A	G,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17632(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	ab;K	E,E;T	a7;U	Q,Q;V	ae;a7:B	32(F),G;A	76a,H;A(H)(G*1),H;R$44,H;A(H)(G*1),J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn18732(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	ab;A	E,72a;B	G,E;A	68a,J;B E,(f);A J,8a;P ·gcasmFwdFn18732(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	ab;B	32(G),F;A	72a,H;I	E,H;Y	a8;A	76a,H;A$0,(F)(H*1);B	G,E;A	68a,Q;V	aa;a8:A	76a,H;A(H)(F*1),M;R$28,M;A(M)(F*1),N;C	1(N),Q;A	Q,(F)(M*1);K	N,N;AP	ad;A(H)(F*1),Q;B	G,F;a9:K	Q,Q;T	ae;B	F,E;A	68a,Q;aa:A	Q,J;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17752(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	ac;ab:U	E,E
A E,r0+16(FP)
c
ac:A	E,Q;V	ae;ad:B	G,F;U	Q,Q;ae:A	60a,G;A	G,80(F);A	Q,E
A E,r0+16(FP)
c

TEXT ·Fn2184(SB),$96-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,60a;C-32(M),H;A	H,68a;A	H,80(E);C-8(M),H;A	H,76a;B$0,(F)(H*1);C	28(J),H;A(H)(F*1),J;C-16(M),H;C-8(M),N;A	N,(F)(H*1);R$-16,M;A$8805266,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;I	E,$-1;Y	a6;B	32(F),H;A	76a,N;B(H)(N*1),Q;Ag	Q,Q;AO	a0;A	68a,M;A	M,N;A	Q,(H)(N*1);B	·_consts+192(SB),N;A(N)(H*1),J;B	F,E;A$8758513,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn1920(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;V	a6;a0:
A	l0+8(FP),G
R$16,G;A	G,72a;A(G)(H*1),J;R$-80,J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn1984(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;A	72a,H;A(H)(F*1),H;R$-80,H;A	H,H;A	76a,M;A(M)(F*1),M;A(H)(F*1),H;I	M,$8;AG	a1;AJ	M;A	M,N;AD$1,M;AH	N,M;A	M,N;AD$2,M;AH	N,M;A	M,N;AD$4,M;AH	N,M;A	M,N;AD$8,M;AH	N,M;A	M,N;AD$16,M;AH	N,M;AA	M;V	a2;a1:A$8,M;a2:C	4(H),N;A(F)(N*1),Q;I	Q,M;AG	a3;B	E,F;V	a6;a3:A	N,76a;A	M,64a;A	H,H;B	H,80a;A(H)(F*1),J;A	M,G;AI$4,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11463(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
c
a5:B	32(F),G;A	76a,J;A	64a,H;A	H,(G)(J*1);B	80a,J;A	E,(G)(J*1);a6:A	60a,E;A	E,80(F)
c

TEXT ·Fn21862(SB),$88-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
B	32(E),F;A	G,Q;A(Q)(F*1),Q;K	Q,Q;Y	a0
A	H,l3+20(FP)
A	Q,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18897(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	ac;B	32(F),Q;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),N
B	Q,F;a0:C	4(G),Q;A(Q)(F*1),Q;K	Q,Q;Y	a1;A	Q,J;A	H,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18897(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	ab;B	32(F),Q;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l4+24(FP),N
B	Q,F;a1:C	8(G),Q;A(Q)(F*1),Q;K	Q,Q;Y	a2;A	Q,J;A	N,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18897(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	aa;B	32(F),Q;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
B	Q,F;a2:C	12(G),Q;A(Q)(F*1),Q;K	Q,Q;Y	a4;A	Q,J;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18897(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;T	a3;U	E,E;V	a9;a3:B	32(F),Q;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
B	Q,F;a4:C	20(G),Q;C	16(G),L;A(L)(F*1),G;C	72(J),L;A	L,76a;A(L)(F*1),N;C	9(J),H;A(Q)(F*1),F;A	F,72a;U	J,J;A$9137268,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn18890(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;T	a5;U	E,E;V	a9;a5:B	32(F),Q
A	l0+8(FP),L
R$68,L;A(L)(Q*1),H;K	H,H;Y	a8;A	76a,L;A(L)(Q*1),N;B	F,E;U	J,J;A	72a,G;A$8438167,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn18890(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:U	E,E
A E,r0+32(FP)
c
a7:K	E,E;T	a8;U	E,E;V	a9;a8:A$1,E;a9:
A E,r0+32(FP)
c
aa:U	E,E
A E,r0+32(FP)
c
ab:U	E,E
A E,r0+32(FP)
c
ac:U	E,E
A E,r0+32(FP)
c

TEXT ·Fn21874(SB),$56-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);AN$0,M;y	ab;B	32(E),F;C	8(G),H;C	8(J),M;A(M)(F*1),M;A(H)(F*1),H;K	M,M;T	a1;K	H,H;T	a0;U	H,H;V	a2;a0:U	H,H;V	ad;a1:K	H,H;Y	aa;a2:C	12(J),N;A(F)(N*1),N;C	12(G),Q;A(F)(Q*1),Q;I	Q,N;T	a9;C	16(G),Q;C	16(J),L;A(F)(L*1),L;A(F)(Q*1),Q;K	L,L;T	a4;K	Q,Q;T	a3;K	M,M;T	a5;A$1,E;V	ac;a3:U	H,H;V	ad;a4:K	Q,Q;Y	a8;K	M,M;Y	af;a5:K	N,N;Y	a7;I	N,$1;Y	a6;U	Q,Q;U	L,L;V	an;a6:U	N,N;U	Q,Q;V	ak;a7:U	H,H;V	aj;a8:U	H,H;V	ad;a9:U	H,H;V	ad;aa:U	H,H;V	ad;ab:A$1,E;ac:
A E,r0+24(FP)
c
ad:C	16(J),M;A(F)(M*1),M;K	M,M;Y	ai;K	H,H;T	ae;U	E,E;V	ac;ae:R$16,G;A(F)(G*1),Q;A	M,L;af:
B	E,m+0(FP)
A	L,44a;A	Q,J;B E,(f);A J,8a;P ·gcasmFwdFn18079(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	ag;A	44a,J;A	E,F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18072(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	ah;ag:U	E,E
A E,r0+24(FP)
c
ah:K	E,E;AU	CL;W	CL,E;V	ac;ai:A	H,E
A E,r0+24(FP)
c
aj:K	H,H;AW	DIB;W	DIB,H;V	ad;ak:R	N,M;A	M,M;W(M)(F*1),M;R	N,H;A	H,H;W(H)(F*1),H;U	M,H;AH	H,Q;al:A	Q,H;V	aj;am:A	S,N;an:C(M)(Q*1),S;A	S,S;W(S)(F*1),S;C(H)(Q*1),X;A	X,X;W(X)(F*1),X;C(Q)(M*1),Z;C	1(Z),Z;A	Z,Z;W(Z)(F*1),Z;C(H)(Q*1),d;C	1(d),d;A	d,d;W(d)(F*1),d;U	X,S;AH	S,L;U	d,Z;AH	Z,L;R$2,Q;A	N,S;n$-2,N;I	N,Q;T	am;AN$0,S;AG	ao;A	L,Q;V	al;ao:A	Q,N;A	L,Q;V	ak

TEXT ·Fn21990(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
A	80(E),F;A	96(E),N;A	F,Q;s	N,F;I	F,$65536;AO	a0;P Hp0(SB);V	aj;a0:C-32(Q),F;A	F,80(E);K$131,G;T	a1;U	G,G;V	ag;a1:K	J,J;T	a2;U	G,G;V	ag;a2:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B E,(f);P ·gcasmFwdFn18877(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	ae;K	E,E;T	a3;B	G,E;U	G,G;V	ag;a3:A	E,68a
A	l1+12(FP),H
AN$7,H;AG	a4
A	l0+8(FP),J
A$1,N;V	a8;a4:
A	l0+8(FP),J
C	48(J),F;I	J,$-48;T	a5;A$1,N;V	a6;a5:B	32(G),N;C	64(J),Q;A	Q,Q;A(N)(Q*1),Q;B	·_consts+1048(SB),L;A	F,S;B(S)(N*1),S;B	·_consts+1056(SB),X;C	56(J),Z;A	Z,Z;B(Z)(N*1),Z;B	·_consts+1064(SB),d;U(N)(L*1),Q;XORQ(N)(X*1),S;XORQ(N)(d*1),Z;BC	Z,S;A	Q,N;BC	S,N;Ag	N,N;AW	R8B;W	R8B,N;a6:K	N,N;Y	a7;A$1,N;V	a8;a7:A	F,J;U	M,M;A	E,F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn19349(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	ae;K	E,E;AU	R8B;W	R8B,N;A	68a,E;B	F,G
A	l0+8(FP),J
A	l1+12(FP),H
a8:K$3,H;Y	aa;K	N,N;T	a9;U	F,F;V	ad;a9:n$1,H;U	M,M;A	E,F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn19348(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	ae;K	E,E;AU	CL;W	CL,N;A	68a,E;B	F,G;aa:K	N,N;T	ab;U	F,F;V	ad;ab:A	E,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn18887(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	ae;K	E,E;T	ac;A	68a,E;U	F,F;V	ad;ac:B	64(G),H
A	l2+16(FP),M
D	M,M;j	H,M;w	ai;B	56(G),H;u$4,M;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty7(SB),J;j	N,J;T	ah;A	E,60a;B(F),H;A	E,J;B	G,E
A	l3+20(FP),G
k$-32;P	H;k$32
B	m+0(FP),H
I	40(H),$0;T	ae;A	E,56a;B	H,E;A	60a,J;B E,(f);A J,8a;P ·gcasmFwdFn18936(SB)
B	m+0(FP),E
I	40(E),$0;T	ae;A	68a,E
B	m+0(FP),G
A	56a,F;ad:A	F,64a;A	E,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn18878(SB)
B	m+0(FP),G
I	40(G),$0;Y	af;ae:U	E,E
A E,r0+24(FP)
c
af:B	G,E;A	64a,G;ag:R$32,80(E);A	G,E
A E,r0+24(FP)
c
ah:B	N,E;B	Ty1(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:V	aj

TEXT ·Fn22396(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
AM	AL,(E);K	J,J;T	a0;U	G,G;V	a5;a0:
B	E,m+0(FP)
B	32(E),F;C	8(J),Q;A(Q)(F*1),L;A	M,S;AH	L,M;K	M,M;Y	a6
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,l3+20(FP)
A	Q,84a;K	S,S;Y	a1;A	S,80a;C	4(S),G;AA(F)(G*1);A(Q)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn21866(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),F;A	84a,Q;A	80a,L;A	L,(F)(Q*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
a1:C	16(L),S;A(S)(F*1),S;K	S,S;T	a2;U	M,M;V	a3;a2:A	S,J;B E,(f);A J,8a;P ·gcasmFwdFn18079(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;B	32(G),F;A	84a,Q;A(Q)(F*1),L
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	E,M
B	m+0(FP),E
a3:C	12(J),Q;A	Q,76a;A(F)(Q*1),J;C	24(L),Q;A(Q)(F*1),F;A	H,N;A	F,H;A	G,F;A	M,G;A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn20072(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a4;U	G,G;V	a5;a4:B	32(F),N;A	76a,Q;A(N)(Q*1),J;A	84a,Q;A(Q)(N*1),Q;C	8(Q),L;A(L)(N*1),G;R$12,Q;A(Q)(N*1),M;B	F,E;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18462(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;AU	CL;W	CL,G;a5:A	G,E
A E,r0+24(FP)
c
a6:B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$9129874,J;A$140,G;A$8499146,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$57,J;A$114,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+24(FP)
c
a8:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn22415(SB),$144-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
A	80(E),F;A	F,120a;C-32(F),X;A	X,132a;B	32(E),Z;A	X,80(E);K	G,G;T	a0;U	X,X;V	a4;a0:C	300(J),d;A(d)(Z*1),d;K	d,d;Y	a1;C	268(J),d;A	d,X;V	a4;a1:C	308(J),d;A(d)(Z*1),d;I	d,$1;T	a2;C-8(F),d;B$0,(Z)(d*1);C-16(F),d;B$0,(Z)(d*1);C-24(F),d;B$0,(Z)(d*1);A	X,d;B$0,(Z)(d*1);V	a4;a2:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	Q,l5+28(FP)
C	4(J),F;A(F)(Z*1),J;A	X,G;A$32,M;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn19278(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;AK	a3;U	E,E;V	a7;a3:B	32(F),Z;B	F,E
A	l1+12(FP),G
A	120a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	l5+28(FP),Q
A	132a,X;a4:A	X,128a;A	J,F;A(Z)(F*1),F;C	576(J),d;A(d)(Z*1),d;C	264(J),L;A(L)(Z*1),L;C	304(J),S;A(S)(Z*1),S;A	G,64a;A	M,68a;A	H,72a;C	8(J),Z;A	F,J;A	d,G;A	N,M;A	Q,H;A	Z,N;A	L,Q;A	X,L;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;A S,36a;A 64a,X;A X,40a;A 68a,X;A X,44a;A 72a,X;A X,48a;P ·gcasmFwdFn20679(SB);D 56a,E
B	m+0(FP),F
I	40(F),$0;T	a5
A	l0+8(FP),H
R$268,H;A	128a,M;I	M,H;Y	a7;A	E,124a;B	F,E;A	132a,J;A$32,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:U	E,E
A E,r0+32(FP)
c
a6:A	124a,E;a7:A	120a,G;A	G,80(F)
A E,r0+32(FP)
c

TEXT ·Fn22465(SB),$88-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
AM	AL,(E);A	M,H;A$15208,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn22435(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a0;U	E,E;V	a9;a0:B	32(F),H
A	l0+8(FP),J
C	84(J),N;A(H)(N*1),H;I	H,$6;T	a1;B	F,E;B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$9129927,J;A$1913,G;A$8498671,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$57,J;A$178,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;U	E,E
A E,r0+32(FP)
c
a1:A	N,76a;B	F,E
A	l3+20(FP),G
U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn22457(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a2;U	E,E;V	a9;a2:B	32(F),H;A	76a,N;A$1,(H)(N*1)
A	l0+8(FP),N
C	16(N),Q;W(H)(Q*1),L;n$252,L;AH$1,L;t	R10B,(H)(Q*1);C	24(N),Q;A	Q,76a;A(Q)(H*1),L;K	L,L;T	a3;B	F,E;B E,(f);P ·gcasmFwdFn17984(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a7;B	32(G),F;A	76a,H;A	E,(F)(H*1);K	E,E;Y	a5
A	l0+8(FP),N
A	E,L;B	F,H;B	G,F;a3:R$20,N;A(N)(H*1),G;B	F,E;A	L,J
A	l2+16(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17987(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;Y	a4;A$1,E;V	a9;a4:B	32(F),G;A	76a,H;A(H)(G*1),G;V	a6;a5:B	G,F;U	G,G;a6:B	F,E;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn17985(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:U	E,E
A E,r0+32(FP)
c
a8:B	32(G),G;A	76a,F;A$0,(G)(F*1);U	E,E;a9:
A E,r0+32(FP)
c

TEXT ·Fn22677(SB),$104-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;I	H,$1073741824;AG	a0
B	E,m+0(FP)
A	J,l0+8(FP)
V	a3;a0:K	H,H;Y	a1;C	80(J),X;W(F)(X*1),S;C	128(J),F;C	32(J),N;C	256(J),Q;C	384(J),L;AD$1,S;n$1,S;A	M,J;A	H,M;A	F,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;A S,36a;P ·gcasmFwdFn22675(SB);a1:A$1,E
A E,r0+24(FP)
c
a2:
A	l0+8(FP),J
A	G,H;A	X,G;A	Z,M;a3:A	H,84a;A	G,92a;A	M,88a;C	80(J),X;W(F)(X*1),S;C	128(J),H;C	32(J),N;C	256(J),Q;C	384(J),L;AD$1,S;n$1,S;A	M,J;A$1073741824,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;A S,36a;P ·gcasmFwdFn22675(SB)
B	m+0(FP),E
B	32(E),F;A	92a,X;R$1073741824,X;A	88a,Z;R$1073741824,Z;A	84a,d;C-1073741824(d),G;I	d,$1073741824;AV	a2
A	l0+8(FP),J
A	G,H;A	X,G;A	Z,M;V	a0

TEXT ·Fn22802(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	E,m+0(FP)
A	F,52a;A	H,68a;U	J,J;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$1,G;V	a1;a3:A	E,J;A	M,G;B	F,E;A	H,M;a4:A	M,60a;A	G,64a;A	J,56a;A$8872313,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;Y	a5;A	56a,E;V	a6;a5:A	56a,F;K	F,F;T	a9;A	64a,E;a6:
B	m+0(FP),F
B	32(F),H;A	64a,M;R$20,M;A	M,N;A(N)(H*1),H;K	H,H;T	a3;K	E,E;T	a7;B	F,E;A	52a,F;V	a2;a7:A	E,J;A$-1,G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;Y	a8;B	F,E;A	52a,F;V	a2;a8:B	F,E;A	52a,F;U	G,G;V	a1;a9:
B	m+0(FP),E
B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;A$9112772,J;A$137,G;A$8675605,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;B	32(E),F;A	68a,H;A	H,N;A	60a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:U	E,E
A E,r0+16(FP)
c
ab:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn22813(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;C-16(F),H;B	32(E),M;A	H,80(E);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	E,m+0(FP)
A	F,52a;A	H,68a;U	J,J;V	a4;a0:U	G,G;a1:A	F,80(E);A	G,E
A E,r0+16(FP)
c
a2:A$1,G;V	a1;a3:A	E,J;A	M,G;B	F,E;A	H,M;a4:A	M,60a;A	G,64a;A	J,56a;A$8872313,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;Y	a5;A	56a,E;V	a6;a5:A	56a,F;K	F,F;T	a9;A	64a,E;a6:
B	m+0(FP),F
B	32(F),H;A	64a,M;R$20,M;A	M,N;A(N)(H*1),H;K	H,H;T	a3;K	E,E;T	a7;B	F,E;A	52a,F;V	a2;a7:A	E,J;A$-1,G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;Y	a8;B	F,E;A	52a,F;V	a2;a8:B	F,E;A	52a,F;U	G,G;V	a1;a9:
B	m+0(FP),E
B E,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;A$9111838,J;A$124,G;A$8674617,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;T	aa;B	32(E),F;A	68a,H;A	H,N;A	60a,Q;A	Q,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:U	E,E
A E,r0+16(FP)
c
ab:B	F,E;A	52a,F;U	G,G;V	a1

TEXT ·Fn22884(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);K	J,J;Y	a0;K	G,G;Y	a0;B	32(E),F;C	1(J),H;V	a2;a0:U	E,E
A E,r0+16(FP)
c
a1:AJ	H;a2:C-2(H),M;A	M,M;W(M)(F*1),M;K	M,M;T	a1;C-3(H),M;A	M,M;W(M)(F*1),M;K	M,M;T	a1;C-4(H),M;A	M,M;W(M)(F*1),M;K	M,M;T	a1;C-5(H),M;A	M,M;W(M)(F*1),M;K	M,M;T	a1
B	E,m+0(FP)
A	G,l1+12(FP)
A	H,48a;C-1(H),J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;n$1073741823,E;A	48a,G;R	E,G;A	G,F
B	m+0(FP),E
l	32(E),F;W(F),F;K	F,F;Y	a0;V	a4;a3:C(G)(E*1),G;C	2(G),G;B	H,E;a4:A	G,44a;A	G,J
A	l1+12(FP),G
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;A	E,40a
B	m+0(FP),E
A	44a,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;n$1073741823,E;A	44a,F;C(F)(E*1),H;C(F)(E*1),J;C	1(J),J;A	40a,F;K	F,F;Y	a5;A	H,52a
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;n$1073741823,E;A	52a,G;C(G)(E*1),F;C	2(F),F;A	F,F
B	m+0(FP),H
l	32(H),F;W(F),F;K	F,F;T	a3;V	a0;a5:A	J,E
A E,r0+16(FP)
c

TEXT ·Fn22923(SB),$56-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;K	J,J;T	a0;A$24564760,H;V	a3;a0:C	120(J),H;A(H)(F*1),H;K	H,H;Y	a1;C	144(J),M;q(M)(F*1),M;I	G,M;AG	a2;a1:A	J,H;A(H)(F*1),J;C	64(J),H;A$25,(F)(H*1);A$25,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn22921(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),F
A	l0+8(FP),J
A$24564760,H;V	a3;a2:C(G)(G*4),M;C(H)(M*8),H;a3:C	16(H),M;q(M)(F*1),M;A	M,N;n$514,M;I	M,$514;T	a4;C	18(H),M;W(M)(F*1),M;I	M,$1;Y	a6;a4:AN$0,N;y	a5;K	J,J;A$0,H;V	a7;a5:A	H,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn22866(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a9;B	32(F),H
A	l0+8(FP),M
K	M,M;A	M,J;B	H,F;A	E,H
B	m+0(FP),E
V	a7;a6:R$8,H;A(H)(F*1),H;K	J,J;a7:Y	ac;A	H,40a;A	J,M;C	36(J),N;A	N,44a;A(F)(N*1),G;A(F)(M*1),J;K	G,G;T	a8;C	87(J),M;W(F)(M*1),M;K	M,M;T	a8;U	E,E;V	ab;a8:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn22912(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:U	E,E
A E,r0+16(FP)
c
aa:B	32(F),F;A	40a,H;A	44a,N;ab:A	E,(F)(N*1);ac:A	H,E
A E,r0+16(FP)
c

TEXT ·Fn22970(SB),$80-12
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),H;C	17(J),N;W(N)(H*1),Q;K	Q,Q;Y	a3
A	J,l0+8(FP)
I	Q,$1;T	a0;C	4(J),F;W(F)(H*1),F;K	F,F;T	a3;U	G,G;A	G,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn22959(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a5
A	l0+8(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn23174(SB)
B	m+0(FP),G
I	40(G),$0;T	a5
c
a0:I	Q,$6;T	a1;C	5(J),F;W(F)(H*1),F;I	F,$4;T	a3;C	68(J),F;A(H)(F*1),F;A(H)(F*1),F;K	F,F;Y	a3;C	44(J),F;A	F,68a;C	18(J),M;A	M,64a;A(F)(H*1),Q;A	Q,60a;A$0,(H)(F*1);W(H)(M*1),F;t	DL,59a;AZ$1024,(H)(N*1);A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn23172(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),G;A	64a,F;W	59a,H;t	SIB,(G)(F*1);A	68a,F;A	60a,H;A	H,(G)(F*1)
A	l0+8(FP),J
V	a3;a1:B	·_consts+1072(SB),M;A(M)(H*1),H;K	H,H;Y	a2;B	64(E),M;D	H,H;j	M,H;w	aa;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty12(SB),H;j	N,H;T	a9;B(F),G;k$-32;P	G;k$32
B	m+0(FP),E
I	40(E),$0;T	a5
A	l0+8(FP),J
a2:B E,(f);A J,8a;P ·gcasmFwdFn22966(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),H;l	·_consts+1080(SB),H;A(H),H;K	H,H;T	a4
A	l0+8(FP),J
a3:B E,(f);A J,8a;P ·gcasmFwdFn23174(SB)
B	m+0(FP),G
I	40(G),$0;T	a5
c
a4:B	64(E),M;D	H,H;j	M,H;w	a8;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty12(SB),J;j	N,J;T	a7;B(F),G;k$-32;P	G;k$32
B	m+0(FP),E
I	40(E),$0;T	a5
A	l0+8(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn23174(SB)
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:
c
a6:
c
a7:B	N,E;B	Ty1(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);AR	E,E

TEXT ·Fn23119(SB),$48-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),H;K	J,J;Y	a1;C	356(J),M;A(M)(H*1),M;I	M,G;w	a0;C	348(J),M;A(M)(H*1),M;I	M,G;w	a8;C	352(J),M;A(M)(H*1),M;I	M,G;w	a7;a0:C	528(J),M;A(M)(H*1),M;K	M,M;T	a4;a1:K	G,G;Y	a3;B	·_consts+1088(SB),M;A(M)(H*1),M;K	M,M;Y	a2;B	·_consts+1096(SB),M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	ac;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),J;j	N,J;T	ab
A	G,l1+12(FP)
B(F),H;A	G,J;k$-16;P	H;k$16
B	m+0(FP),G
I	40(G),$0;T	a5;B	32(G),H;B	·_consts+1104(SB),M;s	E,(H)(M*1);B	·_consts+1112(SB),M;AJ(H)(M*1);B	G,E
A	l1+12(FP),G
a2:l	·_consts+1120(SB),H;D(H),H;B	64(E),M;j	M,H;w	aa;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),J;j	N,J;T	a9;B(F),H;A	G,J;k$-16;P	H;k$16
B	m+0(FP),G
I	40(G),$0;T	a5;a3:
c
a4:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn22852(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
c
a6:
c
a7:C	336(J),E;A(E)(H*1),F;A	G,J;A	F,(H)(J*1);A	G,(H)(E*1)
c
a8:C	344(J),E;A(E)(H*1),F;A	G,J;A	F,(H)(J*1);A	G,(H)(E*1)
c
a9:B	N,E;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	N,E;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);AR	E,E

TEXT ·Fn23265(SB),$72-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	4(J),N;A(N)(F*1),Q;A	J,L;A(L)(F*1),L;C	4(Q),S;A	L,(F)(S*1);C	8(Q),L;A(L)(F*1),L;K	L,L;Y	a3
A	J,l0+8(FP)
A	M,l2+16(FP)
A	N,60a;A	Q,56a;A	L,H;a0:K	G,G;Y	a1;C	64(L),S;A(S)(F*1),S;I	S,G;Y	a2;R$24,L;A(L)(F*1),L;K	L,L;T	a0;V	a3;a1:A	H,L;a2:
A	G,l1+12(FP)
A	L,J;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn22964(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;T	a5;B	32(F),N;B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	56a,Q;B	N,F;A	60a,N;a3:C	11(J),L;W(L)(F*1),S;K	S,S;Y	a6;t$0,(F)(L*1);A(F)(N*1),N;R$8,N;A(F)(N*1),N;K	N,N;T	a7;V	a6;a4:U	E,E
A E,r0+24(FP)
c
a5:
A E,r0+24(FP)
c
a6:A	Q,J;A	M,H;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn23292(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;V	a5;a7:C	1(N),S;W(S)(F*1),S;AN$4,S;y	a8;t$1,(F)(L*1);C	64(N),S;A(F)(S*1),S;I	S,G;T	a8;A	N,S;t$1,(F)(S*1);a8:R$24,N;A(F)(N*1),N;K	N,N;T	a7;V	a6

TEXT ·Fn23280(SB),$48-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);B E,(f);A J,8a;P ·gcasmFwdFn23274(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a5;B	32(G),F;K	E,E;T	a0
A	l1+12(FP),H
A	H,H;A$0,(F)(H*1);V	a4;a0:I	E,$16;T	a1
A	l1+12(FP),G
A	G,G;A$1,(F)(G*1);V	a2;a1:
A E,r0+16(FP)
c
a2:U	E,E;V	a1;a3:B	F,G;B	H,F;a4:
A	l0+8(FP),J
C	116(J),H;A(H)(F*1),H;C	8(H),M;W(M)(F*1),M;K	M,M;T	a6;C	56(H),M;C	9(H),N;W(N)(F*1),N;R(F)(M*1),N;C	8(N),M;A(M)(F*1),M;R$24,H;q(F)(H*1),H;C	70(J),N;AZ	H,(F)(N*1);A	M,F;r$16,M;U	F,M;n$-16711936,M;AD$8,M;r$24,F;U	F,M;B	G,E;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn23290(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a5;B	32(F),H;K	E,E;Y	a3
A	l0+8(FP),G
AA	G;W(G)(H*1),F;n$247,F;t	DL,(H)(G*1)
A E,r0+16(FP)
c
a5:U	E,E
A E,r0+16(FP)
c
a6:C	24(H),G;q(F)(G*1),G;AJ	G;C	70(J),H;AZ	G,(F)(H*1);C	1(J),G;W(F)(G*1),J;AH$8,J;t	BL,(F)(G*1);V	a2

TEXT ·Fn23453(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	80(E),N;A	N,60a;R$-16,N;A	N,68a;A	N,80(E);A	J,N;B	N,80a;A(N)(F*1),J;A	J,64a;A$172,G;A$1,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn23452(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;A	E,72a;K	E,E;T	a0
A	l1+12(FP),G
K	G,G;Y	a5;B	F,E;A	64a,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn23061(SB)
B	m+0(FP),F
I	40(F),$0;T	a2;A	72a,E;V	a5;a0:B	32(F),H
A	l2+16(FP),N
A	N,Q;A(Q)(H*1),Q
A	l0+8(FP),J
C	244(J),L;C	36(E),S;s(H)(L*1),Q;A	Q,(H)(S*1)
A	l1+12(FP),Q
K	Q,Q;Y	a1;A	Q,L;A(L)(H*1),L;B	80a,S;A(H)(S*1),S;R$144,S;A(H)(S*1),S;I	S,L;AO	a1;C	18(J),L;W(H)(L*1),L;K	L,L;T	a1;A	68a,M;A	M,Q;A	N,(H)(Q*1);B	F,E;A$9198186,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn22913(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),H;A	72a,E
B	m+0(FP),F
A	l0+8(FP),J
A	l1+12(FP),Q
a1:C	20(E),M;A	Q,(H)(M*1);C	4(E),M;A	M,76a;AH$8,(H)(M*1);A	E,G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn23459(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:U	E,E
A E,r0+24(FP)
c
a3:
A	l3+20(FP),G
I	G,$1;Y	a4;A	72a,E;V	a5;a4:B	32(F),G;A	76a,J;AH$4,(G)(J*1);A	72a,E;a5:A	60a,G;A	G,80(F)
A E,r0+24(FP)
c

TEXT ·Fn23600(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),N;A	N,60a;C-32(N),Q;A	Q,80(E);C	27(J),Q;W(Q)(F*1),Q;AN$7,Q;y	a2;C-20(N),H;A$15580,(F)(H*1);C-24(N),H;A$15581,(F)(H*1);C-28(N),H;A	J,(F)(H*1);C-8(N),H;AZ$2,(F)(H*1);K	G,G;Y	a1
A	G,l1+12(FP)
A	H,76a;C-28(N),J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn23462(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),F;A	76a,N;q(F)(N*1),N;K	N,N;T	a0
A	l0+8(FP),N
A	N,Q;A(Q)(F*1),F
A	l1+12(FP),G
A	F,Q;V	a3;a0:
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
a1:B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn23647(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	F,E;A	60a,N;V	a9;a2:A	J,Q;A(Q)(F*1),Q;K	G,G;Y	a4;a3:A	Q,68a;A	Q,J;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn23499(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),H
A	l0+8(FP),J
A	l2+16(FP),M
A	60a,N;A	68a,Q;B	H,F;A	E,G
B	m+0(FP),E
V	a5;a4:U	G,G;a5:C	87(Q),H;W(H)(F*1),F;K	F,F;T	a6;A	Q,64a;A	G,72a;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn23480(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A	72a,G;A	60a,N;A	64a,Q;a6:K	G,G;Y	a9;A	Q,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn22853(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
c
a8:B	F,E;A	60a,N;a9:A	N,80(E)
c

TEXT ·Fn2361(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	16(J),H;A(F)(H*1),H;K	H,H;Y	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,60a;C	20(J),N;U	G,G;V	a2;a0:A$1,E
A E,r0+16(FP)
c
a1:A	N,G;A	Q,N;a2:A	N,Q;l	F,Q;AE(Q),Q;C-48(Q),L;W	R10B,L;I	L,$10;y	a3;A$1,G;V	a6;a3:A	Q,L;AH$32,Q;R$-97,Q;W	R9B,Q;I	Q,$26;y	a4;A$1,G;V	a6;a4:A	N,64a;A	L,68a;A	G,56a;A$9362297,J;A	L,G;A$17,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);D 24a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	a5;B	F,E
A	l0+8(FP),J
A	64a,N;A$1,G;B	H,F;A	60a,H;V	a6;a5:A	60a,N;C-3(N),Q;A	56a,L;I	L,Q;AS	aa;A	68a,Q;I	Q,$37;T	a9;A	64a,Q;C	1(Q),L;W(L)(H*1),L;R$-48,L;W	R10B,L;I	L,$9;AS	a8;C	2(Q),L;W(L)(H*1),L;C-48(L),S;AH$32,L;R$-97,L;I	S,$10;Aq	R11B;W	R11B,S;I	L,$6;Aq	R10B;W	R10B,L;AH	L,S;K	S,S;Y	a7;B	F,E
A	l0+8(FP),J
A	Q,N;A$3,G;B	H,F;A	60a,H;a6:R	G,N;A	N,Q;s	J,N;R$-20,N;I	H,N;AS	a1;A$1,E;V	ab;a7:U	E,E;V	ab;a8:U	E,E;V	ab;a9:U	E,E;V	ab;aa:U	E,E;ab:
A E,r0+16(FP)
c

TEXT ·Fn23664(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;V	a1;a0:C	12(J),F;A(F)(G*1),J;a1:A	J,F;W(F)(G*1),F;C-173(F),H;I	H,$2;AG	a0;I	F,$176;T	a2;C	2(J),H;W(H)(G*1),F;a2:W	DL,F;C-154(F),H;I	H,$2;AS	a3;U	E,E;V	ab;a3:C-157(F),H;I	H,$10;w	aa;I	F,$168;T	a9;C	6(J),F;W(F)(G*1),F;AN$5,F;y	a4;A$1,E;V	ab;a4:C	44(J),F;A(F)(G*1),F;K	F,F;T	a5;A$1,E;V	ab;a5:R$32,J;l	G,J;AQ(J),J;K	J,J;AO	a6;U	E,E;V	ab;a6:C	4(F),H;A(H)(G*1),H;K	H,H;T	a7;U	E,E;V	ab;a7:R$34,F;l	G,F;AQ(F),F;I	F,J;AK	a8;U	E,E;V	ab;a8:C(J)(J*2),F;C(H)(F*4),F;C	4(F),F;A	F,F;W(F)(G*1),G;K$15,G;AW	CL;W	CL,E
A E,r0+16(FP)
c
a9:I	F,$118;T	aa;U	E,E;V	ab;aa:A$1,E;ab:
A E,r0+16(FP)
c

TEXT ·Fn23691(SB),$88-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	M,M;Y	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	M,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;n$1073741823,E;K	E,E;Y	a2;A	E,60a
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),M
A	M,M;A(H)(M*1),J;C	53(E),H;A	H,G;B	F,E;B E,(f);A J,8a;B G,16a;P ·gcasmFwdFn22872(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a1;K	E,E;T	a0
A	l1+12(FP),E
A E,r0+24(FP)
c
a0:A	E,64a;B	32(F),H;B	H,72a;C	32(E),N;B$0,(H)(N*1);A	E,N;B$0,(H)(N*1);C	8(E),Q;B$0,(H)(Q*1);C	48(E),L;A$0,(H)(L*1);C	40(E),L;B$0,(H)(L*1);C	24(E),L;A	L,68a;B$0,(H)(L*1);C	16(E),L;B$0,(H)(L*1);C	34(E),L;AZ$-1,(H)(L*1);t$114,(H)(N*1);C	52(E),J;A	J,(H)(Q*1);B	F,E
A	l2+16(FP),G
A	60a,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	68a,F;B	72a,H;A$1,(H)(F*1);A	64a,E;A	60a,F;C(F)(E*1),F;C	52(F),F;A	F,F;t$0,(H)(F*1);C	12(E),F
A	l1+12(FP),N
A	N,(H)(F*1);C	4(E),F;A$8704,(H)(F*1)
A E,r0+24(FP)
c
a1:U	E,E
A E,r0+24(FP)
c
a2:
A	l1+12(FP),E
A E,r0+24(FP)
c
a3:A	G,E
A E,r0+24(FP)
c

TEXT ·Fn23994(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),H;C-112(H),N;A	N,80(E);A	J,J;A(J)(F*1),N;K	N,N;Y	a0;U	F,F;V	a9;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,48a;B	J,64a;C-108(H),G;A	M,(F)(G*1);B E,(f);P ·gcasmFwdFn22857(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a5;B	32(G),F;K	E,E;Y	a1;B	G,E;A	48a,H;B	F,G;V	a8;a1:A	48a,J;C-84(J),H;AZ$0,(F)(H*1);C-88(J),H;A	H,60a;A$0,(F)(H*1);C-96(J),H;B$4294967296000000070,N;B	N,(F)(H*1);C-104(J),H;A$0,(F)(H*1);C-100(J),H;A	H,56a;C-80(J),N;A	N,(F)(H*1);R$-104,J;A	J,52a;B	G,E
A	l1+12(FP),G
A	l2+16(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn22862(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),G;A	56a,F;A(F)(G*1),H;K	H,H;T	a2;A	48a,H;V	a3;a2:A	60a,M;A(M)(G*1),M;R	M,H;A	H,H;t$0,(G)(H*1);A	48a,H;C-92(H),M;A(M)(G*1),M;K	M,M;Y	a3;C-83(H),M;W(G)(M*1),M;AN$2,M;y	a4;a3:A(F)(G*1),F;V	a7;a4:A	52a,J;B E,(f);A J,8a;P ·gcasmFwdFn22875(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:U	E,E
A E,r0+24(FP)
c
a6:B	32(G),F;A	48a,H;A	E,J;B	G,E;B	F,G;A	J,F;a7:K	F,F;T	a9;a8:B	64a,J;A$7,(G)(J*1);U	F,F;a9:A	H,80(E);A	F,E
A E,r0+24(FP)
c

TEXT ·Fn24225(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),G;A	96(E),F;A	G,H;s	F,G;I	G,$65536;AO	a0;P Hp0(SB);V	aa;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;C-32(H),F;A	F,80(E);A	J,F;A(F)(G*1),G;A	G,52a;B E,(f);A J,8a;P ·gcasmFwdFn24226(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),G
A	l0+8(FP),F
R$36,F;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn22907(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H;B	·_consts+1088(SB),M;A(H)(M*1),M;K	M,M;Y	a1;B	·_consts+1096(SB),M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a9;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),J;j	N,J;T	a8;B(F),G
A	l0+8(FP),J
k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),H;B	·_consts+1104(SB),M;s	E,(H)(M*1);B	·_consts+1112(SB),M;AJ(H)(M*1);V	a2;a1:B	E,G;a2:l	·_consts+1120(SB),H;D(H),H;B	64(G),M;j	M,H;w	a7;B	56(G),M;u$4,H;B(H)(M*1),E;B	8(H)(M*1),F;B	Ty0(SB),J;j	E,J;T	a6;B(F),H;B	G,E
A	l0+8(FP),J
k$-24;P	H;k$24
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),G;A	52a,F;C	56(F),H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a5;C	24(F),H;W(G)(H*1),H;K	H,H;T	a5;R$72,F;A(F)(G*1),J;A$0,(G)(F*1);B E,(f);A J,8a;P ·gcasmFwdFn23062(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:U	E,E
A E,r0+16(FP)
c
a4:B	G,E;a5:R$32,80(E);U	E,E
A E,r0+16(FP)
c
a6:B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	N,E;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:V	aa

TEXT ·Fn24281(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	H,H;A$0,(F)(H*1);K	M,M;T	a0;U	L,L;V	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	H,72a;V	a2;a1:A	52a,F;R	S,F;B	G,E
A	l0+8(FP),J
A	F,G;a2:A	G,52a;A	M,56a;B E,(f);A J,8a;P ·gcasmFwdFn24282(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	aa;B	32(G),F;K	E,E;Y	a5;C	4(E),H;A(H)(F*1),H;C	12(E),N;A(N)(F*1),Q;I	Q,H;AW	R10B;W	R10B,L;Y	a4;s	Q,H;A	56a,M;I	M,H;A	M,S;Au	H,S;K	S,S;Y	a3;B	F,80a;A	N,68a;A	Q,60a;A	L,48a;A	S,64a;C(E)(Q*1),J;C	16(J),J;B	G,E;A	52a,G;A	S,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),G
B	80a,F;A	56a,M;A	68a,N;A	60a,Q;A	48a,L;A	64a,S;a3:C(S)(Q*1),H;A	H,(F)(N*1);B	72a,H;R	S,(F)(H*1);s	S,M;K	M,M;T	a1;V	a7;a4:B	72a,H;V	a7;a5:
A	l0+8(FP),G
C	16(G),J;A(J)(F*1),J;C	20(G),H;A(H)(F*1),H;I	H,J;w	a6;A$27,F;V	a9;a6:R$28,G;W(F)(G*1),G;AN$0,G;AG	a8;B	72a,H;A$1,L;a7:A(F)(H*1),G;K	G,G;A$81,G;A$0,F;z	F,G;K	L,L;z	G,F;V	a9;a8:A$27,F;a9:A	F,E
A E,r0+24(FP)
c
aa:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn2444(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),Q;A(Q)(F*1),Q;I	Q,$1;T	a1;B	·_consts+200(SB),Q;C	56(J),L;W(L)(F*1),L;C	48(J),N;A(Q)(F*1),Q;I	L,$8;T	a3;A	N,L;A(F)(L*1),L;K	Q,Q;Y	a5;C	16(L),S;A(F)(S*1),S;I	S,Q;Y	a5;C	16(Q),X;W(F)(X*1),X;AN$0,X;y	a6;C	312(S),X;A(X)(F*1),X;K	X,X;Y	a0;R$328,S;A(S)(F*1),S;AJ	X;V	a9;a0:U	X,X;V	a7;a1:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;A$1,J;U	G,G;A	G,M;A	G,H;A	G,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a2
c
a2:
c
a3:K	Q,Q;T	a4;A$9,J;A$1,G;U	M,M;A$18,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a2
c
a4:R$4,Q;A(Q)(F*1),M;R$20,M;A$3,J;A$1,G;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a2
c
a5:C-8(L),E;A	E,E;B	·_consts+208(SB),J;R(F)(E*1),J;A	J,E;A(E)(F*1),E;R$8,G;K	E,E;A$2,E;A$3,J;z	J,E;A	E,(F)(G*1)
c
a6:R$8,S;A(F)(S*1),S;I	S,Q;AW	R12B;W	R12B,X;Y	a7;K	S,S;T	a6;a7:K	X,X;Y	a3;V	a5;a8:R$4,S;AJ	X;a9:A	S,Z;A(Z)(F*1),Z;I	Z,Q;AW	R13B;W	R13B,Z;Y	aa;K	X,X;T	a8;A	Z,X;V	a7;aa:A	Z,X;V	a7

TEXT ·Fn2446(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),Q;A(Q)(F*1),Q;I	Q,$1;T	a1;B	·_consts+200(SB),Q;C	56(J),L;W(L)(F*1),L;C	48(J),N;A(Q)(F*1),Q;I	L,$8;T	a3
A	G,l1+12(FP)
A	N,L;A(L)(F*1),L;K	Q,Q;Y	a5;C	16(L),S;A(S)(F*1),S;I	S,Q;Y	a5;C	16(Q),X;W(X)(F*1),X;AN$0,X;y	a6;C	312(S),X;A(X)(F*1),X;K	X,X;Y	a0;R$328,S;A(S)(F*1),S;AJ	X;V	a9;a0:U	X,X;V	a7;a1:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;A$1,J;U	G,G;A	G,M;A	G,H;A	G,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a2
c
a2:
c
a3:K	Q,Q;T	a4;A$9,J;A$1,G;U	M,M;A$18,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a2
c
a4:R$4,Q;A(Q)(F*1),M;R$20,M;A$3,J;A$1,G;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a2
c
a5:C-8(L),G;A	G,G;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn2746(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),G
A	l1+12(FP),F
R$8,F;K	E,E;A$2,E;A$3,J;z	J,E;A	E,(G)(F*1)
c
a6:R$8,S;A(S)(F*1),S;I	S,Q;AW	R12B;W	R12B,X;Y	a7;K	S,S;T	a6;a7:K	X,X;Y	a3;V	a5;a8:R$4,S;AJ	X;a9:A	S,Z;A(Z)(F*1),Z;I	Z,Q;AW	R13B;W	R13B,Z;Y	aa;K	X,X;T	a8;A	Z,X;V	a7;aa:A	Z,X;V	a7

TEXT ·Fn24470(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	80(E),N;C-16(N),Q;A	Q,80(E);C	8(H),L;A(L)(F*1),L;C	148(L),S;A(S)(F*1),S;I	S,G;T	a4;C	4(L),S;A(S)(F*1),J;K	J,J;Y	a3;C	1075(J),S;W(S)(F*1),S;AN$6,S;y	a3;C	2064(J),S;A(S)(F*1),S;K	S,S;Y	a0;R$4,S;A(S)(F*1),S;K	S,S;AP	a3;a0:A	H,S;A(S)(F*1),S;R$8,S;A(S)(F*1),S;K	S,S;AP	a3;A	L,52a;I	M,$13;AS	a1;B	·_consts+1128(SB),S;C(S)(M*4),S;A	S,S;A(S)(F*1),S;V	a2;a1:A$8707918,S;a2:
B	E,m+0(FP)
A	M,l2+16(FP)
A	N,48a;C-8(N),L;A	M,(F)(L*1);R$-12,N;A	S,(F)(N*1);A	Q,N;A	G,(F)(N*1);A	H,G;A$9514882,M;A	Q,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn24491(SB)
B	m+0(FP),F
I	40(F),$0;T	a5;B	32(F),G;B	F,E
A	l2+16(FP),M
A	48a,N;A	52a,L;B	G,F;a3:C	152(L),G;A	M,(F)(G*1);C	160(L),G;W(G)(F*1),J;A	J,H;AH$2,J;t	BL,(F)(G*1);K	M,M;Y	a4;AH$6,H;t	SIB,(F)(G*1);a4:A	N,80(E);U	E,E
A E,r0+24(FP)
c
a5:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn24509(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	G,G;T	a0;U	E,E;V	a5;a0:K	M,M;T	a1;U	E,E;V	a5;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	G,J;A$58,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);D 24a,E;K	E,E;Y	a2
A	l1+12(FP),F
A	E,H;s	F,E;A	E,76a;C	1(E),N;AA	H
A	l2+16(FP),M
I	M,N;w	a3
B	m+0(FP),Q
B	32(Q),L;V	a8;a2:A$43,E
A E,r0+24(FP)
c
a3:A	H,84a;s	N,M;A	M,80a
B	m+0(FP),E
A	H,J;A$13,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);D 24a,E;K	E,E;T	a4
B	m+0(FP),E
A	84a,J;A$10,G;A	80a,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);D 24a,E;a4:A	84a,H;A	E,F;s	H,E;K	F,F;A	80a,N;z	E,N
B	m+0(FP),E
A	l0+8(FP),J
A	l1+12(FP),G
A	76a,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn24507(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a6;a5:
A E,r0+24(FP)
c
a6:U	E,E
A E,r0+24(FP)
c
a7:AA	H;a8:A	H,S;W(L)(S*1),S;I	S,$32;AU	R12B;W	R12B,X;I	S,$9;AU	R11B;W	R11B,S;K	X,S;T	a3;AA	N;I	M,N;T	a7;C(M)(F*1),H;A	M,N;V	a3

TEXT ·Fn24537(SB),$64-12
O
B m+0(FP),E
D l0+8(FP),J
AM	AL,(E);K	J,J;Y	a0;B	32(E),H;A	J,N;A(H)(N*1),Q;K	Q,Q;Y	a0;C	16(J),Q;A(Q)(H*1),L;K	L,L;Y	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	N,48a;A	Q,36a;U	G,G;V	a2;a0:
c
a1:A	S,G;a2:A(H)(N*1),S;C(S)(G*4),S;A	S,S;A(S)(H*1),X;K	X,X;Y	a8;A	G,24a;B	S,40a;V	a4;a3:A	24a,G
A	l0+8(FP),J
B	48a,N;B	40a,S;A	Q,X;A	36a,Q;a4:A	X,L;A(H)(L*1),L;A	L,(H)(S*1);C	20(J),L;AJ(H)(L*1);C	4(X),L;A(L)(H*1),M;K	M,M;Y	a7;A	X,28a;A	L,32a;C	8(X),Z;A(Z)(H*1),Z;K	Z,Z;Y	a5;C	12(X),d;B	64(E),F;D	Z,Z;A(d)(H*1),H;j	F,Z;w	af;B	56(E),d;u$4,Z;B(Z)(d*1),F;B	8(Z)(d*1),Z;B	Ty3(SB),d;j	F,d;T	ae;B(Z),N;C	16(X),J;A	H,G;B	Z,F;P	N
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),H;V	a6;a5:C	12(J),Z;l	Z,H;D(H),H;B	64(E),Z;j	Z,H;w	ad;B	56(E),Z;u$4,H;B(H)(Z*1),d;B	8(H)(Z*1),F;B	Ty0(SB),H;j	d,H;T	ac;B(F),G;A	M,J;P	G
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),H;a6:A	32a,M;A$0,(H)(M*1);A	24a,G
A	l0+8(FP),J
B	48a,N;A	36a,Q;B	40a,S;A	28a,X;a7:l	·_consts+1136(SB),H;D(H),H;B	64(E),M;j	M,H;w	ab;B	56(E),M;u$4,H;B(H)(M*1),L;B	8(H)(M*1),F;B	Ty0(SB),H;j	L,H;T	aa;B(F),G;A	X,J;P	G
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),H;B	40a,N;A(N)(H*1),Q;K	Q,Q;T	a3;A	36a,N;A(N)(H*1),L;A	24a,G
A	l0+8(FP),J
B	48a,N;A	36a,Q;a8:C	1(G),S;I	L,S;AS	a1;V	a0;a9:
c
aa:B	L,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	d,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	F,E;B	d,J;B	Ty1(SB),G;P	Tsig(SB);af:P	Tbnd(SB);AR	E,E

TEXT ·Fn24589(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),F;C-16(F),H;B	32(E),N;A	H,80(E);I	G,$307199;AS	a3;C	2364(J),Q;A(Q)(N*1),L;R	G,L;A	L,(N)(Q*1);C	180(J),Q;A(N)(Q*1),S;R	G,S;A	S,(N)(Q*1);K	M,M;T	a0;C	176(J),Q;R	G,(N)(Q*1);a0:I	S,$307200;w	a1;A$307200,G;V	a4;a1:I	L,$6144000;w	a2;A$6144000,G;A	L,S;V	a4;a2:U	G,G;V	a7;a3:C	180(J),Q;A(N)(Q*1),Q;R	G,Q;K	Q,Q;Y	a6;A$307200,G;A	Q,S;a4:
B	E,m+0(FP)
A	F,52a;R$-12,F;A	G,(N)(F*1);A	H,F;A	S,(N)(F*1);A$8447213,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),F
I	40(F),$0;T	a5;B	F,E;A	52a,F;A$56,G;V	a7;a5:U	E,E
A E,r0+24(FP)
c
a6:U	G,G;a7:A	F,80(E);A	G,E
A E,r0+24(FP)
c

TEXT ·Fn24674(SB),$16-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;q(G)(F*1),F;I	F,$2;Y	a0;U	E,E;V	a6;a0:C	8(J),F;W(F)(G*1),F;A	F,H;n$254,F;I	F,$252;Y	a7;C	9(J),F;W(F)(G*1),F;A	F,M;n$192,F;AI$8,H;AH	F,H;K	H,H;Y	a3;I	H,$65152;Y	a2;I	H,$65216;Y	a1;U	E,E;V	a6;a1:A$2,E
A E,r0+16(FP)
c
a2:A$1,E
A E,r0+16(FP)
c
a3:
A	J,l0+8(FP)
A	M,4a;C	22(J),F;W(F)(G*1),F;A	F,0a;C	21(J),H;W(H)(G*1),H;C	20(J),N;W(N)(G*1),N;C	19(J),Q;W(Q)(G*1),Q;C	18(J),L;W(L)(G*1),L;C	17(J),S;W(S)(G*1),S;C	16(J),X;W(X)(G*1),X;C	15(J),Z;W(Z)(G*1),Z;C	14(J),d;W(d)(G*1),d;C	13(J),E;W(E)(G*1),E;C	12(J),M;W(M)(G*1),M;C	10(J),F;W(F)(G*1),F;R$11,J;W(J)(G*1),J;AH	J,F;AH	F,M;AH	M,E;AH	E,d;AH	d,Z;AH	Z,X;AH	X,S;AH	S,L;AH	L,Q;AH	Q,N;AH	N,H;A	0a,F;AH	H,F;A	4a,J;AH	F,J;K	J,J;Y	a4;U	E,E;V	a6;a4:
A	l0+8(FP),F
R$23,F;W(F)(G*1),G;I	G,$1;Y	a5;U	E,E;V	a6;a5:A$4,E;a6:
A E,r0+16(FP)
c
a7:A$3,E
A E,r0+16(FP)
c

TEXT ·Fn24718(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),H;C	8(G),N;A(N)(H*1),N;K	M,M;Y	a4;I	M,$1;T	a2;C	16(N),G;A	80(E),F;A	96(E),M;A	F,N;s	M,F;A(H)(G*1),G;I	F,$65536;AV	a1;C-32(N),F;A	F,80(E);K	G,G;Y	ad;C	360(G),F;A(F)(H*1),M;I	M,$268435457;T	a0;A$1,(H)(F*1);a0:C	8(G),F;A(F)(H*1),F;I	F,$4;T	ad;R$32,G;A(G)(H*1),G;K	G,G;Y	ad;R$4,G;A(G)(H*1),G;K	G,G;T	ae;V	ad;a1:P Hp0(SB);V	ac;a2:I	M,$2;T	a3;C	76(N),G;W(H)(G*1),F;n$254,F;t	DL,(H)(G*1);a3:U	E,E
A E,r0+24(FP)
c
a4:R$16,N;A(H)(N*1),N;C	100(N),Q;A$0,(H)(Q*1);C	92(N),Q;B$0,(H)(Q*1);C	12(N),Q;A(Q)(H*1),Q;R	Q,Q;n$4,Q;C	72(N),L;A(L)(H*1),S;I	S,Q;w	a9;C	24(N),S;A(S)(H*1),S;K	S,S;Y	a5;C	32(N),X;B	64(E),Z;D	S,S;A(X)(H*1),H;j	Z,S;w	ab;B	56(E),X;u$4,S;B(X)(S*1),Z;B	8(X)(S*1),F;B	Ty13(SB),S;j	Z,S;T	aa
A	J,l0+8(FP)
A	N,64a;A	Q,56a;A	L,68a;B(F),N;A	H,J;U	G,G;U	M,M;k$-24;P	N;k$24
B	m+0(FP),H
I	40(H),$0;T	a6;B	32(H),F;K	E,E;Y	a8;B	H,E
A	l0+8(FP),J
A	64a,N;B	F,H;a5:C	360(N),F;A$1,(H)(F*1);A$9145279,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:U	E,E
A E,r0+24(FP)
c
a7:A$65,E
A E,r0+24(FP)
c
a8:A	64a,N;A	56a,Q;A	68a,L;B	F,H;a9:C	360(N),G;A$1,(H)(G*1);C	80(N),G;B$0,(H)(G*1);C	76(N),G;A$0,(H)(G*1);A	Q,(H)(L*1);U	E,E
A E,r0+24(FP)
c
aa:B	Z,E;B	S,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:AR	E,E;V	ac;ad:R$32,80(E);U	E,E
A E,r0+24(FP)
c
ae:A	G,60a;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn24719(SB);A	60a,G;R$4,G
B	m+0(FP),E
l	32(E),G;A(G),G;K	G,G;T	ae;V	ad

TEXT ·Fn250(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	aa;a0:
B	E,m+0(FP)
B	32(E),H;C-32(N),M;A	M,80(E);C	28(J),M;A(H)(M*1),M;K	M,M;T	a5;C	16(J),M;A(M)(H*1),J;C	20(J),M;A(M)(H*1),M;R$56,M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a9;B	56(E),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;j	N,H;T	a8;A	J,76a;B(F),G;k$-32;P	G;k$32
B	m+0(FP),G
I	40(G),$0;T	a7;A	E,64a;A	E,J;A$13,M;B	G,E;A$8916319,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);D 24a,E;K	E,E;T	a1
B	m+0(FP),F
V	a4;a1:A	E,72a
B	m+0(FP),E
A	64a,J;A$8926112,G;A$8,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);D 24a,E;K	E,E;T	a2
B	m+0(FP),F
V	a4;a2:
B	m+0(FP),F
B	32(F),H;A	72a,N;C	8(N),Q;W(Q)(H*1),Q;I	Q,$4;T	a4;A	N,N;B(H)(N*1),N;l$-4,N;j	N,$-3;AG	a4;C	8(E),N;W(N)(H*1),N;I	N,$6;T	a4;A	E,G;A(G)(H*1),J;A	J,68a;C	16(J),G;A(G)(H*1),G;A	G,60a;R$20,J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	60a,G;I	E,G;Y	a3
B	m+0(FP),F
V	a4;a3:A	76a,J;R$-24,J
B	m+0(FP),E
A	68a,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn247(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a6;a4:B	F,E;U	J,J;A$8521981,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;V	a6;a5:B E,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;T	a7;B	G,F;a6:R$32,80(F)
c
a7:
c
a8:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:V	aa

TEXT ·Fn25059(SB),$96-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),H;A	J,M;B	·_consts+1136(SB),N;l	H,N;D(N),N;B	64(E),Q;A(M)(H*1),J;j	Q,N;w	ab;B	56(E),H;u$4,N;B(N)(H*1),Q;B	8(N)(H*1),F;B	Ty0(SB),H;j	Q,H;T	aa
B	E,m+0(FP)
A	G,l1+12(FP)
B	M,72a;B(F),G;k$-24;P	G;k$24
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H;B	72a,M;A$0,(H)(M*1)
A	l1+12(FP),N
K	N,N;T	a0;U	E,E;V	a6;a0:A	N,Q;A(H)(Q*1),L;K	L,L;T	a1;A$43,E;V	a6;a1:C	4(N),L;A(L)(H*1),S;C-8000001(S),X;I	X,$-8000000;y	a2;A$43,E;V	a6;a2:R$8,N;A(N)(H*1),X;B	·_consts+1144(SB),Z;l	Z,H;D(H),H;B	64(E),Z;R$12,S;K$1,X;A$12,J;z	S,J;j	Z,H;w	a9;B	56(E),S;u$4,H;B(H)(S*1),X;B	8(H)(S*1),F;B	Ty2(SB),H;j	X,H;T	a8;B	Q,64a;A	L,60a;A	N,56a;B(F),G;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:U	E,E
A E,r0+16(FP)
c
a4:K	E,E;Y	a7;B	32(G),F;A	56a,H;A(H)(F*1),N;C	8(E),Q;A	N,(F)(Q*1);B	64a,N;B(F)(N*1),Q;A	E,L;B	Q,(F)(L*1);W(F)(H*1),H;AN$0,H;y	a5;C	12(E),J;A	J,(F)(L*1);A	60a,H;A(H)(F*1),M;K	M,M;Y	a5;A	E,52a;B	F,80a;A(N)(F*1),F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	52a,E;B	80a,F;a5:B	72a,G;A	E,(F)(G*1);U	E,E;a6:
A E,r0+16(FP)
c
a7:A$27,E
A E,r0+16(FP)
c
a8:B	X,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	Q,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);AR	E,E

TEXT ·Fn25174(SB),$64-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AV	a0
B	E,m+0(FP)
B	32(E),H;C-32(N),M;A	M,80(E);C	8(J),M;A	M,44a;A(M)(H*1),N;K	N,N;Y	a2
A	J,l0+8(FP)
A	N,28a;U	G,G;U	F,F;V	a7;a0:P Hp0(SB);a1:AR	E,E;V	a1;a2:C	16(J),N;A$-1,(H)(N*1);A	J,Q;B	·_consts+1136(SB),L;l	H,L;D(L),L;B	64(E),S;A(H)(Q*1),J;j	S,L;w	a5;B	56(E),H;u$4,L;B(L)(H*1),S;B	8(L)(H*1),F;B	Ty0(SB),H;j	S,H;T	a4;A	N,40a;B	Q,48a;B(F),G;P	G
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),E;A	40a,F;A$0,(E)(F*1);A	44a,F;B$0,(E)(F*1);B	48a,F;B$0,(E)(F*1);R$32,80(G)
c
a3:
c
a4:B	S,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a5:P	Tbnd(SB);a6:R$4,G;A	Q,F;a7:A	J,Q;A(H)(Q*1),L;C(L)(G*1),S;A	S,S;A(S)(H*1),S;K	S,S;Y	a9;C	4(J),X;A(X)(H*1),X;K	X,X;Y	a8;B	64(E),H;D	X,L;j	H,L;w	ab;B	56(E),H;u$4,L;B(L)(H*1),X;B	8(L)(H*1),H;B	Ty4(SB),L;j	X,L;T	aa;B	Q,48a;A	G,36a;A	F,32a;B(H),M;A	F,J;A	S,G;B	H,F;P	M
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H;B	48a,M;A(M)(H*1),L;A	36a,G;A	32a,F
A	l0+8(FP),J
A	44a,M;A	28a,N;a8:C(L)(G*1),Q;A	Q,Q;A$0,(H)(Q*1);C	12(J),Q;AJ(H)(Q*1);a9:C	1(F),Q;I	N,Q;T	a6;V	a2;aa:B	X,E;B	L,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);AR	E,E

TEXT ·Fn25245(SB),$112-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
A	80(E),G;A	G,76a;C-16(G),F;R$-12,G;A	G,84a;C	4(H),G;l	32(E),G;A	F,80(E);A(G),J;A	J,80a;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	76a,H;C-8(H),M;A	E,(F)(M*1);A	84a,N;A	N,N;A	80a,Q;A	Q,(F)(N*1);C-2(H),N;t$65,(F)(N*1)
A	l3+20(FP),N
R$20,N;q(N)(F*1),N;C-4(H),Q;AZ	N,(F)(Q*1);B	·_consts+1152(SB),N;l	F,N;D(N),N;B	64(G),L;A(M)(F*1),F;j	L,N;w	a6;B	56(G),L;u$4,N;B(L)(N*1),E;B	8(L)(N*1),N;B	Ty7(SB),J;j	E,J;T	a5;A	M,100a;A	Q,96a;B(N),H;C	40(F),M;B	G,E;A$1,J;A	M,G;B	N,F;k$-40;P	H;k$40
B	m+0(FP),H
I	40(H),$0;T	a3;K	E,E;Y	a1;A	E,92a;B	32(H),F;C	28(E),N;A$1,(F)(N*1);A	100a,N;A(N)(F*1),M;C	24(E),N;A	M,(F)(N*1);A	96a,N;q(N)(F*1),N;C	32(E),Q;AZ	N,(F)(Q*1);K	M,M;Y	a0;A	76a,N;R$-12,N;A(N)(F*1),G;C	37(E),J;B	H,E;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),H
a0:
A	l0+8(FP),J
R$1096,J;A	J,88a;B	H,E;B E,(f);A J,8a;P ·gcasmFwdFn25425(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
C	1104(J),F;B(F)(G*1),F;A	92a,H;C	16(H),M;B	F,(G)(M*1);A	88a,F;A	F,F;B(F)(G*1),F;C	8(H),M;B	F,(G)(M*1);V	a2;a1:
A	l0+8(FP),J
A	E,H
B	m+0(FP),E
a2:A	H,G
A	l1+12(FP),M
A	l2+16(FP),H
U	N,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn25246(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:U	E,E
A E,r0+24(FP)
c
a4:A	76a,G;A	G,80(F)
A E,r0+24(FP)
c
a5:B	Ty1(SB),G;P	Tsig(SB);a6:P	Tbnd(SB);AR	E,E

TEXT ·Fn25372(SB),$112-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
C	16(J),F;l	32(E),F;A(F),J;A$8746260,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25192(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	aa;B	32(F),H
A	l5+28(FP),N
A	N,N;A$0,(H)(N*1);K	E,E;Y	a1;C	56(E),Q;A(Q)(H*1),Q;K	Q,Q;T	a0;A$-39,G;V	a6;a0:A	E,80a;B	N,96a;A	Q,76a;A	80(F),M;A	M,72a;C-16(M),N;A	N,80(F);C-8(M),N;A	N,84a;B$0,(H)(N*1);R$-8,M;B	F,E;U	J,J;A$1000000000,G;B E,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn37745(SB);D 32a,E
B	m+0(FP),F
B	32(F),H;A	84a,N;B(H)(N*1),H;Aj$1,H;B$-8543223759426509416,E;B	F,G;MULQ	H;A	72a,H;A	H,80(G);Aj$28,F;B	F,88a;V	a3;a1:A$2,E
A E,r0+32(FP)
c
a2:B	F,G;a3:B	G,E;A	76a,J
A	l2+16(FP),G
A	l3+20(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25601(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	aa;B	32(F),H;I	E,$-37;T	a5;A	76a,M;C	76(M),N;A(N)(H*1),J;C	96(J),N;A(H)(N*1),N;K	N,N;Y	a4;B	F,E;B	88a,G;B E,(f);A J,8a;B G,16a;P ·gcasmFwdFn25744(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	aa;K	E,E;Y	a2;B	32(F),H;V	a5;a4:A	80a,E;B	96a,N;A$-37,G;V	a6;a5:B	96a,N;A	E,G;A	80a,E;a6:I	G,$-37;Y	a9;C	44(E),F;A$0,(H)(F*1);K	G,G;AO	a8;I	G,$-31;w	a7;B	·_consts+1160(SB),F;R	F,G;W(H)(G*1),E
A E,r0+32(FP)
c
a7:A$79,E
A E,r0+32(FP)
c
a8:A	G,(H)(N*1);U	E,E
A E,r0+32(FP)
c
a9:C	52(E),G;A(H)(G*1),G;R$360,G;A(H)(G*1),G;C	44(E),F;n$3,G;A	G,(H)(F*1);A$81,E
A E,r0+32(FP)
c
aa:U	E,E
A E,r0+32(FP)
c

TEXT ·Fn25443(SB),$64-12
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	24(J),H;A(H)(F*1),M;A	J,G;A	M,N;V	a1;a0:AJ	M;A	Q,J;a1:A	J,Q;A(Q)(F*1),Q;K	Q,Q;Y	a2;C	4(Q),L;A(L)(F*1),L;C	20(Q),S;A	L,(F)(S*1);C	28(G),S;A(S)(F*1),S;R	S,L;C	16(Q),S;A	L,(F)(S*1);C	12(Q),S;A	L,(F)(S*1);I	M,$1;T	a0;A	Q,M;A(M)(F*1),Q;A$0,(F)(M*1);K	Q,Q;Y	a3
B	E,m+0(FP)
A	G,52a;A	H,48a;V	a5;a2:A	G,E;A(F)(E*1),E;R$4,G;A	E,(F)(G*1)
c
a3:C	20(G),E;A	N,(F)(E*1);V	a2;a4:A	52a,G;A	48a,H;A	36a,Q;a5:C	8(G),M;A	Q,N;A(F)(N*1),N;A	N,36a;C	4(Q),L;A(L)(F*1),S;A(M)(F*1),J;I	S,$24610599;Y	a6;A	J,32a;A	Q,44a;A	L,40a;A	S,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25566(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),F;A	40a,H;A$0,(F)(H*1);A	32a,J;A	44a,Q;a6:A	Q,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25566(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),F;A	36a,H;K	H,H;T	a4;A	48a,E;A(E)(F*1),N;A	52a,G;V	a3;a7:
c

TEXT ·Fn25462(SB),$56-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);K	J,J;Y	af
B	E,m+0(FP)
B	32(E),F;C	8(J),N;W(N)(F*1),N;D	N,Q;j	Q,$8;AS	a8;AF ·Fn25462_jt59(SB),F;V(F)(Q*8);g$0x0F;g$0x1F;g$0x80;AC$0xB3782485;g$0x0F;g$0x1F;g$0x80;AC$0x4C87DB7A;V af;g$0x0F;g$0x1F;g$0x80;AC$0x2ABD69E0;g$0x0F;g$0x1F;g$0x80;AC$0xD542961F;V a0;g$0x0F;g$0x1F;g$0x80;AC$0x2AE5DB37;g$0x0F;g$0x1F;g$0x80;AC$0xD51A24C8;V a1;g$0x0F;g$0x1F;g$0x80;AC$0xBDA6F17F;g$0x0F;g$0x1F;g$0x80;AC$0x42590E80;V a2;g$0x0F;g$0x1F;g$0x80;AC$0xBDA7027D;g$0x0F;g$0x1F;g$0x80;AC$0x4258FD82;V a3;g$0x0F;g$0x1F;g$0x80;AC$0xBDB322F6;g$0x0F;g$0x1F;g$0x80;AC$0x424CDD09;V a4;g$0x0F;g$0x1F;g$0x80;AC$0xBDB03C67;g$0x0F;g$0x1F;g$0x80;AC$0x424FC398;V a5;g$0x0F;g$0x1F;g$0x80;AC$0xBDB03235;g$0x0F;g$0x1F;g$0x80;AC$0x424FCDCA;V a6;g$0x0F;g$0x1F;g$0x80;AC$0xB8BF90DB;g$0x0F;g$0x1F;g$0x80;AC$0x47406F24;V a7;a0:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25447(SB)
B	m+0(FP),F
I	40(F),$0;T	ac
c
a1:
c
a2:
c
a3:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25449(SB)
B	m+0(FP),F
I	40(F),$0;T	ac
c
a4:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25449(SB)
B	m+0(FP),F
I	40(F),$0;T	ac
c
a5:
c
a6:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25450(SB)
B	m+0(FP),F
I	40(F),$0;T	ac
c
a7:
c
a8:C	56(J),Q;W(Q)(F*1),F;K	F,F;Y	ae;I	N,$10;Y	ab;I	N,$12;Y	aa;I	N,$16;T	a9;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25454(SB)
B	m+0(FP),F
I	40(F),$0;T	ac
c
a9:A$9436744,J;A$9126270,G;A$138,M;A$8967675,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;T	ac;P Hp0(SB);V	ag;aa:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25454(SB)
B	m+0(FP),F
I	40(F),$0;T	ac
c
ab:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25453(SB)
B	m+0(FP),F
I	40(F),$0;Y	ad;ac:
c
ad:
c
ae:
c
af:
c
ag:V	ag

TEXT ·Fn25507(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
AM	AL,(E);C	533(H),F;D	F,F;j	F,$28;AS	a6;AF ·Fn25507_jt43(SB),N;V(N)(F*8);g$0x0F;g$0x1F;g$0x80;AC$0x7CD5BA19;g$0x0F;g$0x1F;g$0x80;AC$0x832A45E6;V a0;g$0x0F;g$0x1F;g$0x80;AC$0x7CB07D7B;g$0x0F;g$0x1F;g$0x80;AC$0x834F8284;V a5;g$0x0F;g$0x1F;g$0x80;AC$0x0BF0313A;g$0x0F;g$0x1F;g$0x80;AC$0xF40FCEC5;V a7;g$0x0F;g$0x1F;g$0x80;AC$0x7CD8DC21;g$0x0F;g$0x1F;g$0x80;AC$0x832723DE;V a1;g$0x0F;g$0x1F;g$0x80;AC$0x7CD8CCD6;g$0x0F;g$0x1F;g$0x80;AC$0x83273329;V a2;g$0x0F;g$0x1F;g$0x80;AC$0x7CDBEB78;g$0x0F;g$0x1F;g$0x80;AC$0x83241487;V a3;g$0x0F;g$0x1F;g$0x80;AC$0x7CB07196;g$0x0F;g$0x1F;g$0x80;AC$0x834F8E69;V a4;a0:A$7,F;V	a8;a1:A$3,F;V	a8;a2:A$9,F;V	a8;a3:A$6,F;V	a8;a4:A$5,F;V	a8;a5:A$1,F;V	a8;a6:I	H,$-107;T	a7;A$8,F;V	a8;a7:A$2,F;a8:
B	E,m+0(FP)
A	J,l0+8(FP)
A	F,M;A$1,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn25485(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;T	ac
A	l2+16(FP),G
K	G,G;Y	ab;B	32(F),N
A	l0+8(FP),J
C	1236(J),Q;A(Q)(N*1),Q;K	Q,Q;Y	ab;C	1352(J),L;B	64(F),S;D	Q,Q;A(L)(N*1),H;j	S,Q;w	ae;B	56(F),N;u$4,Q;B(N)(Q*1),E;B	8(N)(Q*1),N;B	Ty8(SB),Q;j	E,Q;T	ad;B(N),Q;B	F,E
A	l3+20(FP),M
B	N,F;k$-32;P	Q;k$32
B	m+0(FP),N
I	40(N),$0;Y	aa;a9:U	E,E
A E,r0+24(FP)
c
aa:K	E,E;Y	ab;A$-902,E;V	ac;ab:U	E,E;ac:
A E,r0+24(FP)
c
ad:B	Q,J;B	Ty1(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);AR	E,E

TEXT ·Fn25572(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	88(J),F;A(F)(G*1),H;AN$5,H;AG	a0;A$-1,E;V	a7;a0:C	84(J),M;A(M)(G*1),N;C-100(N),Q;I	Q,$99;AS	a1;A$-1,(G)(M*1);R$8,J;B$-1,(G)(J*1);n$1920,H;AH$16384,H;A	H,(G)(F*1);V	a6;a1:A	H,M;n$-16385,H;A	H,(G)(F*1);AN$8,M;AG	a5;I	N,$304;Y	a5;A	M,F;n$128,M;K	M,M;T	a2;I	N,$204;Y	a5;a2:AN$10,F;AG	a4;K	M,M;T	a3;U	E,E;V	a7;a3:C-200(N),F;I	F,$99;w	a4;U	E,E;V	a7;a4:C	8(J),F;B$-1,(G)(F*1);V	a6;a5:C	8(J),F;B$0,(G)(F*1);a6:U	E,E;a7:
A E,r0+16(FP)
c

TEXT ·Fn25590(SB),$112-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),F;A	F,84a;C-112(F),H;A	H,76a;C	48(J),N;l	32(E),N;A	H,80(E);A(N),N;K	N,N;T	a5;B E,(f);P ·gcasmFwdFn37763(SB)
B	m+0(FP),E
A$9268233,J;A$61,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37989(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;I	E,$9268233;Y	a3;B	·_consts+1168(SB),H;C(H)(E*1),H;C-9268233(H),H;A	H,H;W(H)(F*1),H;K	H,H;T	a2;B	·_consts+1176(SB),H;A(H)(F*1),H;K	H,H;Y	a1;A	H,N;A(N)(F*1),N;K	N,N;Y	a0;A	E,88a;C-9268233(E),M;A	M,72a;C	4(H),F;V	aw;a0:U	E,E;V	a4;a1:U	E,E;V	a4;a2:U	E,E;V	a4;a3:U	E,E;a4:K	E,E;Y	ah;A	E,N;B	G,E;a5:A	N,80a;A$3,J;A$6,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14016(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	aj;B	32(F),H
A	l0+8(FP),N
C	4(N),Q;A	E,(H)(Q*1);K	E,E;AV	ag;A	76a,G;A	G,L;AZ$3,(H)(L*1);A	G,L;AH$2,L;A	80a,S;A	L,X;U	S,L;K$3,L;Y	a6;A$108,L;V	ap;a6:K$3,S;T	a7;A$108,J;V	ab;a7:A	S,L;W(L)(H*1),L;A	X,Z;t	R10B,(H)(Z*1);K	L,L;Y	af;C	1(S),L;C	1(X),Z;K$3,L;T	a8;A	L,S;A	Z,X;A$107,J;V	ab;a8:A	L,L;W(L)(H*1),L;A	Z,d;t	R10B,(H)(d*1);K	L,L;Y	ae;C	2(S),L;C	2(X),Z;K$3,L;T	a9;A	L,S;A	Z,X;A$106,J;V	ab;a9:A	L,L;W(L)(H*1),L;A	Z,d;t	R10B,(H)(d*1);K	L,L;Y	ad;C	3(S),L;C	3(X),Z;K$3,L;T	aa;A	L,S;A	Z,X;A$105,J;V	ab;aa:A	L,L;W(L)(H*1),L;A	Z,d;t	R10B,(H)(d*1);K	L,L;Y	ac;C	4(X),L;R$4,S;A	L,X;A$104,J;ab:A	S,L;W(L)(H*1),L;K	L,L;T	ao;V	ak;ac:A$105,J;A	Z,X;V	ak;ad:A$106,J;A	Z,X;V	ak;ae:A$107,J;A	Z,X;V	ak;af:A$108,J;V	ak;ag:A	N,N;A(N)(H*1),J;B	F,E;A$-45,G;A$8512073,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25714(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	aj;V	ai;ah:
A	l0+8(FP),H
A	H,H;A(F)(H*1),J;B	G,E;A$-39,G;A$8955283,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25714(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	aj;ai:A	84a,G;A	G,80(F)
A E,r0+16(FP)
c
aj:U	E,E
A E,r0+16(FP)
c
ak:A	Q,92a;K	J,J;Y	al;A	E,60a;B	H,96a;B	F,E;U	G,G;A	J,M;A	X,J;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB);A	60a,E;A	76a,G
B	m+0(FP),F
B	96a,H;al:A	84a,N;R$-3,N;t$0,(H)(N*1);A	E,J;A$112,M;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;P ·Fn14018(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	aj;K	E,E;T	am;U	E,E;V	ai;am:B	32(F),G;A	92a,H;A(H)(G*1),J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn14042(SB);D 16a,E
A	l0+8(FP),G
A	G,G
B	m+0(FP),E
l	32(E),G;A(G),J;A$-42,G;A$8493966,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25714(SB);D 24a,E
B	m+0(FP),G
I	40(G),$0;T	aj;B	G,F;V	ai;an:A	L,J;ao:A	S,L;A(L)(H*1),L;C-16843008(L),Z;Ak	Z;AH	L,Z;n$-2139062144,Z;I	Z,$-2139062144;T	aq;A	X,Z;A	L,(H)(Z*1);C-4(J),L;R$4,X;R$4,S;I	L,$3;AS	an;ap:K	L,L;T	as;V	at;aq:A	J,L;V	as;ar:AJ	L;AA	S;as:A	S,Z;W(Z)(H*1),Z;A	X,d;t	R13B,(H)(d*1);K	Z,Z;Y	au;AA	X;I	L,$1;T	ar;at:U	J,J;V	ak;au:A	L,J;V	ak;av:C	4(Q),H;B	F,G;A	72a,M;A	L,N;A	H,F;aw:A	N,68a;A	F,64a;B	G,E;A$9268233,J;A	N,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn38000(SB);D 24a,E
B	m+0(FP),F
B	32(F),H;K	E,E;T	ax;A	88a,N;A	68a,Q;C(Q)(N*1),L;C-9268233(L),L;A	L,L;W(L)(H*1),L;I	L,$61;T	ay;V	az;ax:A	88a,N;ay:A	64a,Q;A	Q,L;A(L)(H*1),L;K	L,L;T	av;V	b0;az:C(Q)(N*1),E;C-9268232(E),E;B	F,G;B	H,F;V	a4;b0:B	F,G;B	H,F;U	E,E;V	a4

TEXT ·Fn25639(SB),$104-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
B	32(E),F;A	80(E),Q;A	Q,72a;C-16(Q),L;A	L,80(E);C-4(Q),L;A	L,84a;A$0,(F)(L*1);K	N,N;Y	a0;A	N,S;A(S)(F*1),X;K	X,X;Y	a0;B	S,88a;A	X,J;B E,(f);A J,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;B	88a,H;A$0,(F)(H*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	72a,Q;A	84a,L;a0:B	·_consts+1184(SB),S;A(S)(F*1),X;K	X,X;T	a1;A$1,(F)(S*1);a1:C-4(Q),H;A	H,80a;A	H,H;B	H,88a;A$0,(F)(H*1);A	G,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn17258(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;Y	a3;A	E,76a;A	E,J;A$16573,G
A	l3+20(FP),M
B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn19137(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),G;B	88a,H;A	E,(G)(H*1);B	F,E;A	76a,J;B E,(f);A J,8a;P ·gcasmFwdFn17198(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;B	88a,L;A(L)(F*1),L;K	L,L;Y	a2;U	G,G;V	a6;a2:B	E,F;a3:B	F,E
A	l0+8(FP),J
A	80a,G;A$9149759,M
A	l1+12(FP),H
A	l2+16(FP),N
A	l3+20(FP),Q
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn25617(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:U	E,E
A E,r0+32(FP)
c
a5:B	32(F),G;A	E,J;B	F,E;B	G,F;A	J,G;a6:K	G,G;A$0,J;A$-1,H;z	H,J
A	l4+24(FP),H
K	H,H;Y	a7;K	G,G;T	a7;A	84a,G;A(F)(G*1),G;A	H,H;A	G,(F)(H*1);U	J,J;a7:A	72a,G;A	G,80(E);A	J,E
A E,r0+32(FP)
c

TEXT ·Fn25707(SB),$80-44
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
D l6+32(FP),L
D l7+36(FP),S
B	32(E),F;A	80(E),J;A	J,56a;C-16(J),N;A	N,80(E);C-8(J),N;A	N,68a;A	N,N;R$-4,J;A	J,64a;A	J,Q;A	S,L;A	M,S;r$16,M;U	S,M;n$-16711936,M;AD$8,M;r$24,S;U	S,M;A	M,(F)(N*1);A$0,(F)(Q*1);A(F)(L*1),G;A$64,M;A$9409957,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn25605(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a0;A$1,G;V	a6;a0:B	F,E;A	64a,J;A	68a,G;A$4,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25607(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;T	a1;A$1,G;V	a6;a1:B	F,E;A	64a,J
A	l3+20(FP),G
A	l4+24(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25607(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7
A	l5+28(FP),G
K	G,G;Y	a2
A	l6+32(FP),M
K	M,M;Y	a2;K	E,E;T	a3;a2:K	E,E;T	a4;A$1,G;V	a6;a3:B	F,E;A	64a,J;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25607(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;Y	a5;a4:B	F,E;A	64a,J
A	l1+12(FP),G
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25608(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;AW	CL;W	CL,G;V	a6;a5:A$1,G;a6:A	G,60a;B	F,E;A	64a,J;B E,(f);A J,8a;P ·gcasmFwdFn25609(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:U	E,E
A E,r0+40(FP)
c
a8:A	56a,F;A	F,80(G);A	60a,E
A E,r0+40(FP)
c

TEXT ·Fn25743(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);D	G,G;j	G,$9;AS	aa;B	32(E),E;AF ·Fn25743_jt15(SB),F;V(F)(G*8);g$0x0F;g$0x1F;g$0x80;AC$0x9F0F3B92;g$0x0F;g$0x1F;g$0x80;AC$0x60F0C46D;V a0;g$0x0F;g$0x1F;g$0x80;AC$0x9F0C2209;g$0x0F;g$0x1F;g$0x80;AC$0x60F3DDF6;V a1;g$0x0F;g$0x1F;g$0x80;AC$0x9F20BFCF;g$0x0F;g$0x1F;g$0x80;AC$0x60DF4030;V a2;g$0x0F;g$0x1F;g$0x80;AC$0x9F20BAB6;g$0x0F;g$0x1F;g$0x80;AC$0x60DF4549;V a3;g$0x0F;g$0x1F;g$0x80;AC$0x9F1DAD12;g$0x0F;g$0x1F;g$0x80;AC$0x60E252ED;V a4;g$0x0F;g$0x1F;g$0x80;AC$0x9F1AC16A;g$0x0F;g$0x1F;g$0x80;AC$0x60E53E95;V a5;g$0x0F;g$0x1F;g$0x80;AC$0x9F1AB585;g$0x0F;g$0x1F;g$0x80;AC$0x60E54A7A;V a6;g$0x0F;g$0x1F;g$0x80;AC$0x9F17A47B;g$0x0F;g$0x1F;g$0x80;AC$0x60E85B84;V a7;g$0x0F;g$0x1F;g$0x80;AC$0x9F2C1979;g$0x0F;g$0x1F;g$0x80;AC$0x60D3E686;V a8;g$0x0F;g$0x1F;g$0x80;AC$0x9F2C21F8;g$0x0F;g$0x1F;g$0x80;AC$0x60D3DE07;V a9;a0:C	16(J),G;A	M,(E)(G*1)
c
a1:C	20(J),G;A	M,(E)(G*1)
c
a2:C	24(J),G;A	M,(E)(G*1)
c
a3:C	28(J),G;A	M,(E)(G*1)
c
a4:C	32(J),G;A	M,(E)(G*1)
c
a5:C	48(J),G;A	M,(E)(G*1)
c
a6:C	52(J),G;A	M,(E)(G*1)
c
a7:C	36(J),G;A	M,(E)(G*1)
c
a8:C	40(J),G;A	M,(E)(G*1)
c
a9:C	44(J),G;A	M,(E)(G*1);aa:
c

TEXT ·Fn25777(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),H;C	584(J),M;A(M)(H*1),G;C	64(J),N;A(H)(N*1),Q;I	Q,G;Y	a5;C	100(J),Q;C	36(J),L;C	28(J),S;l	H,S;D(S),S;B	64(E),X;A(Q)(H*1),Z;A(L)(H*1),H;j	X,S;w	a9;B	56(E),X;u$4,S;B(S)(X*1),d;B	8(S)(X*1),F;B	Ty7(SB),S;j	d,S;T	a8
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,68a;A	N,64a;A	Q,60a;A	Z,52a;A	L,56a;B(F),M;R$542,G;A	H,J;k$-24;P	M;k$24
B	m+0(FP),H
I	40(H),$0;T	a1;B	32(H),N;A	60a,Q;A	E,(N)(Q*1);K	E,E;Y	a4;A	68a,L;A(L)(N*1),S;C(E)(S*1),S;C-2(S),S;A	S,S;t$0,(N)(S*1);A(Q)(N*1),S;R(N)(L*1),S;AJ	S;A	S,S;t$0,(N)(S*1);A	52a,G;K	G,G;Y	a3
A	l0+8(FP),S
C	52(S),X;A(X)(N*1),M;K	M,M;Y	a0;B	N,72a;A(Q)(N*1),J;B	H,E;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	52a,G
B	m+0(FP),H
B	72a,N;A	60a,Q;A	68a,L
A	l0+8(FP),S
a0:C	32(S),M;l	N,M;D(M),M;B	64(H),X;A	56a,Z;A(Z)(N*1),J;j	X,M;w	a7;B	56(H),N;u$4,M;B(M)(N*1),E;B	8(M)(N*1),F;B	Ty4(SB),M;j	E,M;T	a6;B(F),M;B	H,E;k$-24;P	M;k$24
B	m+0(FP),H
I	40(H),$0;Y	a2;a1:U	E,E
A E,r0+16(FP)
c
a2:B	32(H),N;A	60a,Q;A	68a,L;a3:A(N)(L*1),G;A	64a,F;A	G,(N)(F*1)
A	l0+8(FP),F
C	68(F),J;C-1(G),H;A	H,(N)(J*1);A(N)(Q*1),J;R$104,F;R	J,G;A	G,(N)(F*1);V	a5;a4:A	52a,G;A	G,(N)(Q*1);U	E,E
A E,r0+16(FP)
c
a5:A$1,E
A E,r0+16(FP)
c
a6:B	M,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	d,E;B	S,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);AR	E,E

TEXT ·Fn25810(SB),$56-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AV	ag
B	E,m+0(FP)
B	32(E),H;C-224(N),M;A	M,80(E);C	216(J),Q;A(Q)(H*1),Q;C	222(J),L;W(H)(L*1),L;n$32768,Q;AN$4,L;y	ae;A	N,44a;K	Q,Q;Y	ac;C	388(J),Q;A(H)(Q*1),Q;K	Q,Q;Y	ac;A	Q,L;AD$24,Q;C-123(Q),S;C-91(Q),X;I	S,$-58;SETCC	R11B;W	R11B,S;I	X,$5;SETHI	R12B;W	R12B,X;K	S,X;T	a0;C-221(N),S;A	S,S;t$93,(H)(S*1);n$15,Q;B	·_consts+1192(SB),S;R	Q,S;W(H)(S*1),S;C-222(N),X;A	X,X;t	R11B,(H)(X*1);A	L,S;AD$28,L;B	·_consts+1192(SB),X;R	X,L;W(L)(H*1),L;C-223(N),X;A	X,X;t	R10B,(H)(X*1);A$91,Q;A$4,F;V	a1;a0:A	L,S;A$1,F;a1:A	M,L;t	R9B,(H)(L*1);A	S,Q;AD$16,S;W	R11B,L;C-123(L),X;I	X,$-58;AG	a2;R$-91,L;I	L,$6;y	a3;a2:C(F)(N*1),L;C-224(L),L;A	L,L;t$91,(H)(L*1);C(F)(N*1),L;C-221(L),L;A	L,L;t$93,(H)(L*1);n$15,S;B	·_consts+1192(SB),L;R	S,L;W(H)(L*1),L;C(F)(N*1),S;C-222(S),S;A	S,S;t	R10B,(H)(S*1);A	Q,L;AD$20,Q;n$15,Q;B	·_consts+1192(SB),S;R	S,Q;W(H)(Q*1),Q;C(F)(N*1),S;C-223(S),S;A	S,S;t	R9B,(H)(S*1);C	4(F),Q;V	a4;a3:C(F)(N*1),L;C-224(L),L;A	L,L;t	R11B,(H)(L*1);C	1(F),L;A	L,F;A	Q,L;A	F,Q;a4:A	L,S;AD$8,L;W	R10B,X;C-123(X),Z;I	Z,$-58;AG	a5;R$-91,X;I	X,$6;y	a6;a5:C(Q)(N*1),X;C-224(X),X;A	X,X;t$91,(H)(X*1);C(Q)(N*1),X;C-221(X),X;A	X,X;t$93,(H)(X*1);n$15,L;B	·_consts+1192(SB),X;R	X,L;W(H)(L*1),L;C(Q)(N*1),X;C-222(X),X;A	X,X;t	R10B,(H)(X*1);A	S,L;AD$12,S;n$15,S;B	·_consts+1192(SB),X;R	X,S;W(H)(S*1),S;C(Q)(N*1),X;C-223(X),X;A	X,X;t	R11B,(H)(X*1);R$4,Q;V	a7;a6:C(Q)(N*1),X;C-224(X),X;A	X,X;t	R10B,(H)(X*1);AA	Q;A	S,L;a7:W	R10B,S;C-123(S),X;I	X,$-58;AG	a8;R$-91,S;I	S,$6;y	a9;a8:C(Q)(N*1),S;C-224(S),S;A	S,S;t$91,(H)(S*1);C(Q)(N*1),S;C-221(S),S;A	S,S;t$93,(H)(S*1);A	L,S;n$15,L;B	·_consts+1192(SB),X;R	X,L;W(H)(L*1),L;C(Q)(N*1),X;C-222(X),X;A	X,X;t	R10B,(H)(X*1);AD$4,S;n$15,S;B	·_consts+1192(SB),L;R	S,L;W(H)(L*1),L;C(Q)(N*1),S;C-223(S),S;A	S,S;t	R10B,(H)(S*1);R$4,Q;V	aa;a9:C(Q)(N*1),S;C-224(S),S;A	S,S;t	R10B,(H)(S*1);AA	Q;aa:C(Q)(N*1),L;C(Q)(N*1),S;C-224(S),S;K	G,G;Y	ab;A	S,S;AZ$8250,(H)(S*1);A$-195,F;V	at;ab:A	S,Q;t$0,(H)(Q*1);V	ao;ac:C	180(J),M;A(H)(M*1),H;K	H,H;Y	ad;B	64(E),M;D	H,H;j	M,H;w	an;B	56(E),M;u$4,H;B(H)(M*1),Q;B	8(H)(M*1),F;B	Ty4(SB),H;j	Q,H;T	am;B(F),H;k$-16;P	H;k$16
B	m+0(FP),H
I	40(H),$0;T	ai;V	al;ad:A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn25809(SB)
B	m+0(FP),G
I	40(G),$0;T	ai;B	G,H;V	al;ae:K	Q,Q;Y	af;C	388(J),F;A(H)(F*1),F;K	F,F;Y	af;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25812(SB)
B	m+0(FP),F
I	40(F),$0;T	ai;P Hp0(SB);V	ak;af:B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25806(SB)
B	m+0(FP),F
I	40(F),$0;T	ai;P Hp0(SB);V	aj;ag:P Hp0(SB);ah:AR	E,E;V	ah;ai:
c
aj:V	aj;ak:V	ak;al:A	44a,E;A	E,80(H)
c
am:B	Q,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);an:P	Tbnd(SB);ao:C	180(J),Q;A(H)(Q*1),H;K	H,H;Y	ap;B	64(E),Q;D	H,H;j	Q,H;w	ar;B	56(E),Q;u$4,H;B(H)(Q*1),L;B	8(H)(Q*1),F;B	Ty4(SB),H;j	L,H;T	aq;B(F),H;A	M,G;k$-16;P	H;k$16
B	m+0(FP),H
I	40(H),$0;T	ai;V	al;ap:A	M,J;B E,(f);A J,8a;P ·gcasmFwdFn25809(SB)
B	m+0(FP),G
I	40(G),$0;T	ai;B	G,H;V	al;aq:B	L,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ar:P	Tbnd(SB);as:R$3,F;at:C(F)(G*1),S;C	195(S),S;A	S,S;W(H)(S*1),S;K	S,S;Y	aw;C(F)(L*1),X;C-27(X),X;A	X,X;t	R11B,(H)(X*1);C(F)(G*1),S;C	196(S),S;A	S,S;W(H)(S*1),S;K	S,S;Y	av;C(F)(L*1),X;C-26(X),X;A	X,X;t	R11B,(H)(X*1);C(F)(G*1),S;C	197(S),S;A	S,S;W(H)(S*1),S;K	S,S;Y	au;C(F)(L*1),X;C-25(X),X;A	X,X;t	R11B,(H)(X*1);I	F,$-3;T	as;R$197,Q;V	ax;au:C(F)(Q*1),Q;C	199(Q),Q;V	ax;av:C(F)(Q*1),Q;C	198(Q),Q;V	ax;aw:C(F)(Q*1),Q;C	197(Q),Q;ax:C(Q)(N*1),Q;C-224(Q),Q;A	Q,Q;t$0,(H)(Q*1);V	ao

TEXT ·Fn25818(SB),$48-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;B	32(E),M;I	H,$65536;AO	a0;P Hp0(SB);V	ae;a0:C-32(N),H;A	H,80(E);K	J,J;Y	a8;C	168(J),H;A(H)(M*1),N;K	N,N;T	a1;C	172(J),G;A$0,(M)(G*1);A	J,(M)(H*1);C	164(J),G;A$16655,(M)(G*1);V	aa;a1:
B	E,m+0(FP)
C	172(J),H;A(M)(H*1),H;K	H,H;T	a3;I	J,N;T	a2;A$164,H;V	a3;a2:A$9040562,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn25806(SB)
B	m+0(FP),F
I	40(F),$0;T	a6;P Hp0(SB);V	ad;a3:I	H,$164;T	a4;C	164(J),G;A$16655,(M)(G*1);A	N,J;V	aa;a4:C	180(J),H;A(H)(M*1),H;K	H,H;Y	a5;B	64(E),M;D	H,H;j	M,H;w	ac;B	56(E),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty4(SB),H;j	N,H;T	ab;B(F),H;A$9071803,G;k$-16;P	H;k$16
B	m+0(FP),H
I	40(H),$0;Y	a9;V	a6;a5:A$9071803,J;B E,(f);A J,8a;P ·gcasmFwdFn25809(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:U	E,E
A E,r0+16(FP)
c
a7:B	G,H;V	a9;a8:B	E,H;a9:B	H,E;U	J,J;aa:R$32,80(E);A	J,E
A E,r0+16(FP)
c
ab:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:AR	E,E;V	ad;ae:V	ae

TEXT ·Fn26232(SB),$0-32
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
B	32(E),E;A	J,F;U	L,L;V	a1;a0:R$64,J;AA	L;a1:I	H,L;Y	a4;U	S,S;V	a3;a2:C(J)(S*1),X;A	X,X;q(E)(X*1),X;R	X,N;R$2,S;a3:C(M)(M*1),X;I	S,X;T	a2;V	a0;a4:U	J,J;V	a6;a5:R$64,F;R$64,G;AA	J;a6:I	H,J;Y	a9;U	L,L;V	a8;a7:C(L)(F*1),S;A	S,S;q(E)(S*1),S;D	Q,X;A	G,Z;B	X,G;A	N,d;Al	G,d;s	d,S;C(L)(Z*1),X;A	X,X;AZ	S,(E)(X*1);R$2,L;A	Z,G;a8:C(M)(M*1),S;I	L,S;T	a7;V	a5;a9:
c

TEXT ·Fn2629(SB),$56-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);A$36,J;B E,(f);A J,8a;P ·gcasmFwdFn11474(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a5;K	E,E;Y	a6;A	E,40a;B	G,E;A$24,J;B E,(f);A J,8a;P ·gcasmFwdFn11474(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a5;K	E,E;Y	a3;B	32(G),F
A	l1+12(FP),H
K	H,H;Y	a0;A	E,G;A	H,(F)(G*1);C	4(E),G
A	l0+8(FP),J
A	J,(F)(G*1);V	a1;a0:A	E,44a;C	12(E),H;A$0,(F)(H*1);C	4(E),H;A$0,(F)(H*1);B	G,E
A	l0+8(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn11474(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a5;B	32(G),F;A	44a,J;A	J,H;A	E,(F)(H*1);K	E,E;Y	a2;A	J,E
A	l0+8(FP),J
a1:C	20(E),G
A	l2+16(FP),H
A	H,(F)(G*1);C	12(E),G;B$1,(F)(G*1);C	8(E),G;A	J,(F)(G*1);A	40a,G;C	32(G),J;A	E,(F)(J*1);C	8(G),J;A$1778,(F)(J*1);A	G,J;A$1779,(F)(J*1);C	24(G),J;A$1780,(F)(J*1);C	20(G),J;A$1781,(F)(J*1);C	16(G),J;A$1782,(F)(J*1);C	12(G),J;A$1783,(F)(J*1);C	4(G),J;A$1784,(F)(J*1);A	G,E
A E,r0+24(FP)
c
a2:C	8(J),H;A$0,(F)(H*1);B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;V	a4;a3:B	G,E;a4:A	40a,J;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:U	E,E
A E,r0+24(FP)
c
a6:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn26387(SB),$0-40
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
D l6+32(FP),L
D l7+36(FP),S
B	32(E),E;A	M,F;U	X,X;V	a1;a0:A	N,Z;q(Z)(E*1),Z;R	Z,X;R$2,N;AJ	M;a1:K	M,M;T	a0;A	H,M;V	a3;a2:A	Q,N;q(N)(E*1),N;R	N,X;R$2,Q;AJ	H;a3:K	H,H;T	a2;C(M)(F*1),H;AD$1,H;R	X,H;D	L,N;A	G,Q;B	N,G;AD	G,H;AT	S,H;AD$17,H;U	G,G;V	a5;a4:C(J)(Q*2),J;AA	G;a5:I	M,G;Y	a8;U	N,N;V	a7;a6:C(N)(J*1),L;A	L,L;AZ	H,(E)(L*1);R$2,N;a7:C(F)(F*1),L;I	N,L;T	a6;V	a4;a8:
c

TEXT ·Fn26956(SB),$192-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;C-304(H),N;A	N,80(E);A	G,N;A(N)(F*1),N;K	N,N;Y	ah;B	·_consts+1200(SB),Q;R	J,Q;A(Q)(F*1),Q;K	Q,Q;Y	ag
B	E,m+0(FP)
B	F,176a;A	H,104a;R$16,Q;A(Q)(F*1),Q;B	Q,168a;A(Q)(F*1),L;B	·_consts+1208(SB),S;R	L,S;A(S)(F*1),S;K	S,S;T	a0;A$-1,G;V	a1;a0:A	N,96a;C(L)(S*4),N;B	·_consts+1216(SB),Q;R	Q,N;A(N)(F*1),G;C-148(H),J;R$1228,G;A$148,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),E
B	176a,F;A	104a,H;A	96a,N;B	168a,Q;U	G,G;a1:K	G,G;T	af;C-296(H),M;A	M,100a;C	64(N),L;A(L)(F*1),L;A	L,116a;C-256(H),S;A	S,156a;A	L,(F)(S*1);C	68(N),X;A(X)(F*1),X;A	X,112a;C-252(H),Z;A	Z,152a;A	X,(F)(Z*1);C	72(N),d;A(d)(F*1),d;A	d,108a;C-248(H),G;A	G,148a;A	d,(F)(G*1);C	40(N),J;A(J)(F*1),J;C-280(H),E;A	J,(F)(E*1);C	44(N),E;A(E)(F*1),E;C-272(H),Q;A	E,(F)(Q*1);C	48(N),Q;B(Q)(F*1),Q;C	28(N),S;A	S,144a;A(S)(F*1),S;A	M,M;B	M,160a;A	S,(F)(M*1);C	32(N),M;A(M)(F*1),M;C-288(H),L;A	L,140a;A	M,(F)(L*1);C-292(H),L;A	L,136a;C-284(H),Z;A	Z,132a;C	56(N),X;A(X)(F*1),G;R	G,S;D	G,G;AD	G,S;A	S,(F)(L*1);C-276(H),S;C-168(H),G;A	G,128a;C	60(N),L;A(L)(F*1),d;R	d,M;D	d,d;B	d,G;AD	G,M;A	M,(F)(Z*1);A(X)(F*1),M;C(M)(J*1),d;D	M,G;AD	G,d;A	d,(F)(S*1);A	128a,M;B	Q,(F)(M*1);A(L)(F*1),M;C-268(H),Q;C(M)(E*1),L;D	M,G;AD	G,L;A	L,(F)(Q*1);C	76(N),M;A(M)(F*1),M;C-264(H),Q;A	Q,128a;A	M,(F)(Q*1);C	80(N),L;A(L)(F*1),L;C-260(H),S;A	S,124a;A	L,(F)(S*1);C	4(N),d;A(d)(F*1),d;C-192(H),E;A	d,(F)(E*1);C	8(N),d;B(d)(F*1),d;C-188(H),E;B	d,(F)(E*1);C	20(N),d;B(d)(F*1),d;C-176(H),E;B	d,(F)(E*1);C	16(N),d;A(d)(F*1),d;C-180(H),E;t	R15B,(F)(E*1);C	1(N),d;W(d)(F*1),d;AN$3,d;AG	a2;U	E,E;V	a3;a2:A	108a,G;AD$1,G;A	148a,d;A	G,(F)(d*1);A	112a,G;AD$1,G;A	152a,d;A	G,(F)(d*1);A	116a,G;AD$1,G;A	156a,d;A	G,(F)(d*1);Al$1,L;A	L,(F)(S*1);Al$1,M;A	M,(F)(Q*1);A$8,E;a3:C-156(H),G;A	G,156a;A	E,(F)(G*1);B(X)(F*1),G;C-204(H),Q;B	G,(F)(Q*1);C	120(N),G;A(G)(F*1),G;R$-152,H;A	G,(F)(H*1);A	144a,G;A(G)(F*1),G;R$31,G;n$-32,G;s	G,M;A	M,E;A$2,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E;A	104a,G;C-212(G),F;C-140(G),H;K	E,E;A$0,M;Aa	E,M;B	176a,N;A	M,(N)(F*1);A(H)(N*1),F;A	140a,H;A(H)(N*1),H;B	168a,Q;A(Q)(N*1),Q;I	H,F;Y	a4;U	F,F;V	ab;a4:C-148(G),F;A	F,F;A(F)(N*1),F;B	160a,H;A(H)(N*1),H;I	H,F;Y	a5;U	F,F;V	ab;a5:C-136(G),F;A(F)(N*1),F;A	132a,H;A(H)(N*1),H;I	H,F;Y	a6;U	F,F;V	ab;a6:C-144(G),F;A(F)(N*1),F;A	136a,H;A(H)(N*1),H;I	H,F;Y	a7;U	F,F;V	ab;a7:C-116(G),F;A(F)(N*1),F;A	128a,H;A(H)(N*1),H;I	H,F;Y	a8;U	F,F;V	ab;a8:C-112(G),F;A(F)(N*1),F;A	124a,H;A(H)(N*1),H;I	H,F;Y	a9;U	F,F;V	ab;a9:C-64(G),F;A(F)(N*1),F;I	F,M;Y	aa;U	F,F;V	ab;aa:A	156a,F;A(F)(N*1),F;C-8(G),H;U(N)(H*1),F;AY	F;AD$3,F;n$1,F;ab:K	F,F;Y	ad;B	·_consts+1224(SB),F;R	Q,F;A(F)(N*1),F;R$77,F;W(F)(N*1),F;C-8(G),H;W(H)(N*1),H;K	F,F;A$3,F;A$1,Q;z	Q,F;A	F,84a;AN$3,H;y	ac;U	E,E;V	aq;ac:U	E,E;V	al;ad:A	Q,80a;B	·_consts+1232(SB),F;R	Q,F;A(N)(F*1),J
B	m+0(FP),E
A$1,G;A$8565110,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn26096(SB)
B	m+0(FP),F
I	40(F),$0;T	ae;B	32(F),G;B	·_consts+1232(SB),J;A	80a,H;R	H,J;A(G)(J*1),J;A(J)(G*1),G;V	aj;ae:U	E,E
A E,r0+16(FP)
c
af:A$1,G;V	ai;ag:A$1,G;V	ai;ah:A$8,G;ai:A	H,80(E);A	G,E
A E,r0+16(FP)
c
aj:B	F,E;A	104a,H;V	ai;ak:AA	E;al:I	E,F;Y	ao;A	E,88a;C(G)(E*4),H;C-256(H),H;A	H,H;C(G)(E*4),Q;C-108(Q),Q;A	Q,Q;A(H)(N*1),H;A(N)(Q*1),Q;K	E,E;AU	R10B;W	R10B,L;A	L,56a;U	J,J;V	an;am:C(G)(L*4),S;C-264(S),S;A	S,S;C(G)(L*4),X;C-116(X),X;A	X,X;R(N)(S*1),H;R(N)(X*1),Q;AA	J;an:C(G)(L*4),S;C-140(S),S;A	S,S;A(N)(S*1),S;I	S,J;AP	ak;C(G)(L*4),S;C-148(S),S;A	S,S;A(S)(N*1),M;K	M,M;Y	am;A	J,120a;A	Q,60a;A	H,64a
B	m+0(FP),E
A	H,J;A	Q,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	88a,E;A	104a,G;A	84a,F;A	120a,J;A	64a,H;B	176a,N;A	60a,Q;A	56a,L;V	am;ao:
B	m+0(FP),E
A	100a,J;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn26132(SB)
B	m+0(FP),F
U	G,G;V	aj;ap:AA	E;aq:I	E,F;Y	ao;A	E,92a;C(G)(E*4),H;C-256(H),H;A	H,H;C(G)(E*4),Q;C-108(Q),Q;A	Q,Q;A(H)(N*1),H;A(N)(Q*1),Q;K	E,E;AU	R10B;W	R10B,L;A	L,52a;U	J,J;V	as;ar:C(G)(L*4),S;C-264(S),S;A	S,S;C(G)(L*4),X;C-116(X),X;A	X,X;R(N)(S*1),H;R(N)(X*1),Q;AA	J;as:C(G)(L*4),S;C-140(S),S;A	S,S;A(N)(S*1),S;I	S,J;AP	ap;C(G)(L*4),S;C-148(S),S;A	S,S;A(S)(N*1),S;C(S)(S*1),M;K	M,M;Y	ar;A	J,68a;A	Q,72a;A	H,76a;C(H)(H*1),J;C(Q)(Q*1),G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	92a,E;A	104a,G;A	84a,F;A	68a,J;A	76a,H;B	176a,N;A	72a,Q;A	52a,L;V	ar

TEXT ·Fn27042(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	M,M;Y	a1;B	32(E),E;AK	a0;K	G,G;A$0,F;Aa	G,F;V	a5;a0:K	G,G;A$0,F;Aa	G,F;V	a3;a1:
c
a2:A	J,H;AF(H)(E*1),N;D(N),N;C-1(M),Q;A	Q,G;A$1,Q;u	G,Q;l	Q,N;A	M,G;Av	G,N;A	N,(E)(H*1);R$4,J;AJ	F;a3:K	F,F;T	a2;V	a1;a4:A	J,H;AF(H)(E*1),N;D(N),N;A	M,Q;Ak	Q;A	Q,G;u	G,N;R$4,J;AJ	F;j	N,$-2147483648;B$-2147483648,Q;CMOVQLE	Q,N;j	N,$2147483647;A$2147483647,L;CMOVQGE	L,N;A	N,(E)(H*1);a5:K	F,F;T	a4;V	a1

TEXT ·Fn27144(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	4048(J),H;A(H)(F*1),H;A	H,M;A(M)(F*1),M;C	17(M),N;R$16,M;l	F,M;C	4053(J),Q;W(Q)(F*1),Q;l	F,N;AE(M),M;I	Q,$1;T	a4;C-4(H),Q;A	Q,Q;A(Q)(F*1),Q;W	DIB,L;C	16(Q),S;W(S)(F*1),S;I	S,L;Y	a0;C	17(Q),S;W(S)(F*1),S;I	S,L;Y	a0;A$3,Q;V	a3;a0:AN$0,G;y	a1;A$22,E;V	a2;a1:A$20,E;a2:R	E,Q;A	Q,Q;q(Q)(F*1),Q;a3:W	R9B,Q;V	a5;a4:A$3,Q;a5:AE(N),N;C	4052(J),L;W(L)(F*1),L;K	N,N;A$0,E;A$4,N;Aa	N,E;I	L,$1;T	aa;R$8,J;A(J)(F*1),J;AI$2,J;s	J,H;A	H,J;A(J)(F*1),J;W	DIB,H;C	16(J),M;W(M)(F*1),M;I	M,H;Y	a6;C	17(J),M;W(M)(F*1),M;I	M,H;Y	a6;A$3,F;V	a9;a6:AN$0,G;y	a7;A$22,H;V	a8;a7:A$20,H;a8:R	H,J;A	J,J;q(J)(F*1),F;a9:W	DL,F;V	ab;aa:A$3,F;ab:AI$3,G;n$8,G;AH	G,E;I	F,Q;Y	ac;I	Q,$3;Y	ae;I	F,$3;T	ad;ac:R	Q,E
A E,r0+16(FP)
c
ad:AH$3,E
A E,r0+16(FP)
c
ae:R	F,E
A E,r0+16(FP)
c

TEXT ·Fn2716(SB),$0-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
B	32(E),F;B	·_consts+208(SB),Q;R	J,Q;A(F)(Q*1),Q;K	Q,Q;T	a0;C	12(J),Q;A(F)(Q*1),L;K	L,L;AP	a1;C	3088(J),S;U	E,E;V	a5;a0:AI$8,M;AI$16,G;R	M,G;R	H,G;AI$24,N;C(N)(G*1),E
A E,r0+32(FP)
c
a1:C	1(L),S;A	S,(F)(Q*1);a2:C(J)(L*4),Q;C(J)(L*4),S;C	1040(S),S;A	S,S;A	M,(F)(S*1);C(J)(L*4),M;C	16(M),M;A	M,M;A	G,(F)(M*1);C(J)(L*4),G;C	2064(G),G;A	G,G;A	H,(F)(G*1);B	·_consts+216(SB),G;R	Q,G;A	N,(F)(G*1);C(J)(L*4),G;C	3088(G),G;A	G,G;A$0,(F)(G*1);a3:A	L,E
A E,r0+32(FP)
c
a4:R$4,S;A	X,E;a5:A	S,X;A(F)(X*1),X;K	X,X;T	a6;C	1(E),X;I	L,X;T	a4;I	L,$256;T	a1;A$-1,L;V	a3;a6:A	E,L;V	a2

TEXT ·Fn27472(SB),$136-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;K	G,G;AK	a0;A$32768,N;V	a1;a0:C(M)(G*2),N;C-2(N),N;A	N,N;q(N)(F*1),N;a1:C	24(J),Q;q(Q)(F*1),L;C(M)(G*2),M;A	M,M;C	16(J),S;A	L,X;AD$8,L;q(M)(F*1),M;B(F)(S*1),Z;I	N,$32767;AS	a2;A	H,d;s	G,H;AD$6,N;AT	L,N;AD$1,N;C(N)(H*4),H;s	d,G;C	1(G),N;AI$2,N;AD$6,M;AT	M,L;AD$1,L;s	L,N;s	H,X;A	X,M;R	N,H;l	M,Z;V	a3;a2:s	H,G;C(X)(G*4),H;C	4(H),H;AD$6,M;AT	M,L;AD$1,L;s	L,H;a3:C	28(J),M;A(F)(M*1),N;K	N,N;T	a8;C	26(J),N;AF(F)(N*1),L;AQ(L),L;A	H,X;AF(X)(X*1),X;AF	1(X),X;BSRQ	X,X;l$-32,X;NEGQ	X;U$31,X;A	L,d;s	X,L;R$15,L;I	L,$40;AV	a7
B	E,m+0(FP)
A	Q,92a;A	S,88a;A	M,84a;A	X,80a;A	N,76a;B	Z,96a;A	H,52a;A	J,G;B	G,120a;C	4(J),M;A	M,72a;A(M)(F*1),M;R$8,J;A	J,68a;A(J)(F*1),S;A	S,56a;C	8(S),E;A(G)(F*1),G;I	M,E;y	a4;A	L,48a;A	d,64a;C(M)(M*1),F;C	8(F),F;A	F,40a
B	m+0(FP),E
A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	a6;A	72a,M;A	40a,N;A	N,(H)(M*1);B	120a,M;A	E,(H)(M*1);A	68a,J;A	76a,N;A	92a,Q;A	48a,L;A	56a,S;A	80a,X;B	96a,Z;A	64a,d;B	H,F;A	E,G;A	52a,H;a4:A	G,44a;AD$3,L;C	1(L),M;W	DIB,M;A	M,L;AI$3,M;s	M,d;A	d,60a;C	24(d),E;R	S,G;A	G,G;B	G,120a;C-64(M),Q;Ak	Q;A	E,E;B	E,G;Aj	G,Z;A	M,M;B	M,G;A$1,H;u	G,H;DECQ	H;ANDQ	Z,H;B	H,104a;u$56,H;B	104a,N;n$65280,N;u$40,N;BC	H,N;B	104a,H;n$16711680,H;u$24,H;A$4278190080,X;B	104a,d;ANDQ	d,X;u$8,X;BC	H,X;BC	N,X;B	d,H;Aj$8,d;A$4278190080,N;ANDQ	N,d;B	H,N;Aj$24,H;n$16711680,H;BC	H,d;B	N,H;Aj$40,N;n$65280,N;Aj$56,H;BC	N,H;BC	d,H;BC	H,X;A	Q,H;B	H,G;Aj	G,X;B	120a,H;B	X,(F)(H*1);BTQ	M,Z;y	a5;A	L,64a;B	E,112a;C-1(S),G
B	m+0(FP),E
A	44a,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn27471(SB)
B	m+0(FP),F
B	32(F),F;B	112a,E;A	68a,J;A	64a,L;A	56a,S;a5:C(L)(S*1),H;A	H,(F)(J*1);B	E,G;B$-1,Z;u	G,Z;NOTQ	Z;A	60a,L;A	80a,E;s	E,L;B	96a,J;ANDQ	J,Z;R$15,L;A	52a,H;A	76a,N;A	92a,Q;A	88a,S;A	E,X;V	a7;a6:A	84a,E;A$-1,(H)(E*1);V	a8;a7:AZ	L,(F)(N*1);C-15(X),E;Ak	E;D	E,G;AI	G,H;AZ	H,(F)(Q*1);A	E,G;u	G,Z;B	Z,(F)(S*1);a8:
c

TEXT ·Fn27620(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),E;A	M,F;U	H,H;U	N,N;V	a1;a0:C	32768(Q),H;Ak	H;C	2(Z),G;R$4,M;AA	N;a1:A	G,Q;q(Q)(E*1),Q;C(H)(Q*1),H;C	32768(H),H;Ak	H;q	H,H;I	H,$4;AS	a2;A$4,H;a2:I	H,$32767;AG	a3;A$32767,H;a3:B	·_consts+1240(SB),L;A	H,S;AF(S)(S*1),S;AF	1(S),S;BSRQ	S,S;l$-32,S;NEGQ	S;U$31,S;R$-14,S;Ak	S;D	S,X;A	G,Z;B	X,G;AI	G,H;AI$8,H;R$16384,H;AD$15,H;C-255(H),X;Ak	X;AD$23,X;AH	H,X;W	R12B,H;C(L)(H*2),H;A	H,H;q(H)(E*1),H;K	F,F;Y	a4;A	M,L;A(E)(L*1),L;V	a5;a4:A	N,L;a5:C(J)(L*4),L;A	L,L;AI$9,S;R	S,H;A	H,(E)(L*1);K	Q,Q;T	a0
c

TEXT ·Fn28017(SB),$32-40
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
D l6+32(FP),L
D l7+36(FP),S
B	32(E),E;A	N,F;AI$2,N;U	X,X;U	Z,Z;U	d,d;V	a1;a0:A	8a,J;R	G,J;C(M)(F*4),M;C(H)(F*4),H;AA	X
A	l7+36(FP),S
a1:I	Q,X;Y	a5;A	J,8a;A	X,4a;B	E,16a;U	E,E;A	E,12a;B	16a,E;V	a3;a2:A	Q,L;AT	Q,Q;R	Q,d;R	L,Z;C	4(S),Q;AA	J
A	l6+32(FP),L
A	l7+36(FP),S
A	4a,X;A	Q,12a
A	l5+28(FP),Q
a3:A	12a,S;I	S,N;Y	a0;C(S)(M*1),L;A	L,L;A(L)(E*1),L;C(S)(H*1),Q;A	Q,Q;A(Q)(E*1),Q;A	J,X;W(E)(X*1),X;AT	Q,X;s	X,L;K	L,L;AO	a4;C-2048(L),Q;Ak	Q;AD$12,Q;Ak	Q;V	a2;a4:C	2048(L),Q;AD$12,Q;V	a2;a5:A	L,G;A	d,(E)(G*1);A	S,G;A	Z,(E)(G*1)
c

TEXT ·Fn2833(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,68a;C-64(M),H;A	H,72a;A	H,80(E);C-17(M),H;A	H,76a;t$1,(F)(H*1);C	28(J),H;A(H)(F*1),J;B	·_consts+224(SB),H;A(H)(F*1),H;C-44(M),N;A	H,(F)(N*1);C-36(M),H;C-17(M),N;A	N,(F)(H*1);C-40(M),H;C-16(M),N;A	N,(F)(H*1);C-48(M),H;C-4(M),N;A	N,(F)(H*1);R$-48,M;A$9136251,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;I	E,$-1;Y	a3;B	32(F),H;A	68a,N;C-16(N),Q;B(H)(Q*1),G;B$137438953408,Q;j	G,Q;y	a1;C-4(N),Q;A(H)(Q*1),Q;A(Q)(H*1),J;A	76a,Q;W(H)(Q*1),H;R$-16,J;I	H,$1;T	a0;B	F,E;A$1,M;B E,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn14183(SB)
B	m+0(FP),F
I	40(F),$0;T	a2;V	a3;a0:B	F,E;B E,(f);A J,8a;B G,16a;P ·gcasmFwdFn14184(SB)
B	m+0(FP),F
I	40(F),$0;T	a2;V	a3;a1:A	72a,M;A	M,N;B$277025390591,Q;B	Q,(H)(N*1);B	F,E;A$2,J;A$9106312,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:A	68a,E;A	E,80(F)
c

TEXT ·Fn28549(SB),$104-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	F,56a;R$-16,F;A	F,68a;A	F,80(E);A	G,F;AI$3,F;A	F,60a;A	G,H;AT	F,H;A$8,J;A	H,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn26111(SB);D 16a,E
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),M
A	M,M;B	M,80a;A	E,(H)(M*1);B	F,E;A$8,J;A	60a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn26111(SB);D 16a,E
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),M
R$4,M;A	M,76a;A	E,(H)(M*1);B	F,E;A$8,J;A	60a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn26111(SB);D 16a,E
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),M
C	12(M),N
A	l1+12(FP),Q
A	Q,(H)(N*1);R$8,M;A	M,72a;A	E,(H)(M*1);B	80a,L;A(L)(H*1),J;K	J,J;Y	a3;A	76a,S;A(H)(S*1),X;K	X,X;Y	a3;K	E,E;Y	a3;B	H,88a;A(N)(H*1),N;A	N,Q;AI$3,N;A	N,64a;AT	N,Q;K	Q,Q;Y	a0;B	F,E;U	G,G;A	Q,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
B	m+0(FP),F
B	88a,H;A	72a,M;A	64a,N;A	76a,S;a0:K	N,N;Y	a1;A(M)(H*1),J;B	F,E;U	G,G;A	N,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB);A	64a,M;K	M,M
B	m+0(FP),F
B	88a,H;A	M,N;A	76a,S;a1:Y	a2;A(S)(H*1),J;B	F,E;U	G,G;A	N,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
B	m+0(FP),F
a2:A$1,E;V	a7;a3:A	68a,M;A	M,N;A	Q,(H)(N*1);B	·_consts+1248(SB),N;A(N)(H*1),J;B	F,E;A$9771237,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),G;B	80a,F;A(G)(F*1),H;K	H,H;Y	a4;C-4(H),F;A	F,F;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;B	80a,F;a4:A	76a,H;A(G)(H*1),H;K	H,H;Y	a5;C-4(H),F;A	F,F;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;B	80a,F;a5:A	72a,H;A(G)(H*1),M;K	M,M;Y	a6;C-4(M),F;A	F,F;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;B	G,E;A	72a,H;B	F,G;B	80a,F;a6:B$0,(G)(H*1);B$0,(G)(F*1);B	E,F;U	E,E;a7:A	56a,G;A	G,80(F)
A E,r0+16(FP)
c
a8:U	E,E
A E,r0+16(FP)
c

TEXT ·Fn29089(SB),$72-12
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;B	F,56a;A	J,H;B	·_consts+1256(SB),N;R	J,N;A(N)(F*1),N;A(H)(F*1),H;A	H,52a;K	N,N;Y	a0;C	70352(H),J;A$25358976,G;A$8512,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),E
B	56a,F
A	l0+8(FP),J
A	52a,H;a0:B	·_consts+1264(SB),N;R	J,N;A(N)(F*1),N;R$-2147483647,N;I	N,$-2147483646;AG	a1;C	69708(H),J;A$25367488,G;A$616,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),E
B	56a,F
A	l0+8(FP),J
A	52a,H;a1:B	·_consts+1272(SB),N;R	J,N;A(N)(F*1),N;K	N,N;AP	a2;B	·_consts+1280(SB),N;A(N)(F*1),N;B	·_consts+1288(SB),Q;R	H,Q;A	N,(F)(Q*1);B	·_consts+1296(SB),N;B(N)(F*1),N;B	·_consts+1304(SB),Q;R	H,Q;B	N,(F)(Q*1);B	·_consts+1312(SB),N;B(N)(F*1),N;B	·_consts+1320(SB),Q;R	H,Q;B	N,(F)(Q*1);B	·_consts+1328(SB),N;B(N)(F*1),N;B	·_consts+1336(SB),Q;R	H,Q;B	N,(F)(Q*1);a2:B	·_consts+1344(SB),N;R	J,N;A(N)(F*1),F;I	F,$2;T	a3;C	78864(H),J;A$25368144,G;A$1344,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);a3:
c

TEXT ·Fn2914(SB),$64-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);K	G,G;T	a0;B	32(E),E;C	8(J),G;B$0,(E)(G*1);A	J,G;B$0,(E)(G*1);V	a4;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,J;A$9072615,G;A$4,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);D 24a,E
B	m+0(FP),F
B	32(F),H;K	E,E;T	a1
A	l0+8(FP),G
C	8(G),F;B$0,(H)(F*1);A	G,F;B$0,(H)(F*1);A	G,J;B	H,E;V	a4;a1:C	8(E),N;W(N)(H*1),N;I	N,$10;T	a2;A	E,Q;A(Q)(H*1),E;C	16(E),Q;W(Q)(H*1),N;R$8,E;a2:W	R8B,N;I	N,$4;T	a3;A	E,G;A(G)(H*1),G
A	l0+8(FP),F
C	12(F),J;A	G,(H)(J*1);C	8(F),J;A	G,(H)(J*1);C	4(F),J;A	G,(H)(J*1);A	F,J;A	G,(H)(J*1);A	F,J;B	H,E;V	a4;a3:B	F,E;U	J,J;A$8192,G;A$9435162,M;A	J,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;T	a5;B	32(F),E
A	l0+8(FP),G
C	8(G),F;B$0,(E)(F*1);A	G,F;B$0,(E)(F*1);A	G,J;a4:C	32(J),G;A$0,(E)(G*1);C	24(J),G;B$0,(E)(G*1);C	16(J),G;B$0,(E)(G*1)
c
a5:
c

TEXT ·Fn29169(SB),$56-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;B	·_consts+1352(SB),N;R	G,N;B	·_consts+1360(SB),Q;R	G,Q;C	16(J),L;B	·_consts+1368(SB),S;R	G,S;W(S)(F*1),S;B	·_consts+1376(SB),X;R	G,X;W(X)(F*1),X;W(N)(F*1),N;W(Q)(F*1),Q;A(L)(F*1),L;I	X,S;AG	a0;A	X,S;a0:W	Popcnt(SB),X;K	X,X;Y	a1;U	X,X;POPCNTL	S,X;V	a2;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	F,40a;A	L,28a;A	Q,36a;A	N,32a;A	S,24a;A	S,E;A E,(f);P ·gcasmBitsOnesCount32(SB);B 8a,E
A	l1+12(FP),G
B	40a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	32a,N;A	36a,Q;A	28a,L;A	24a,S;B	E,X;a2:I	X,$1;T	a4;BTSQ$32,S;BSFQ	S,S;C-3(S),X;I	X,$5;y	a3;R$-2,S;V	a5;a3:U	S,S;V	a5;a4:U	S,S;a5:AT	Q,H;AD$1,Q;R	Q,H;R$12,J;A(J)(F*1),J;AT	N,M;AD$1,N;R	N,M;I	L,H;Az	R8B;W	R8B,N;I	J,M;Az	R9B;W	R9B,Q;K	N,Q;T	aa;I	J,M;AK	a6;I	L,H;A$25382578,E;V	a7;a6:I	L,H;A$25382572,E;a7:AP	a8;A$25382572,E;a8:AP	a9;A$25382566,E;a9:C(S)(E*1),J;A	J,J;W(J)(F*1),G;aa:W	CL,E
A E,r0+24(FP)
c

TEXT ·Fn29213(SB),$0-32
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
B	32(E),E;A	G,G;A	M,F;A(E)(F*1),M;R	J,M;A	M,M;t$5,(E)(M*1);A(E)(F*1),M;C(M)(J*1),M;C	250(M),M;A	M,M;t$0,(E)(M*1);A(F)(E*1),M;A(G)(E*1),L;C(J)(M*1),M;C	500(M),M;A	M,M;t	R10B,(E)(M*1);A(E)(F*1),M;C(J)(M*4),M;C	752(M),M;A	M,M;A	Q,(E)(M*1);A(E)(F*1),M;R	J,M;B	·_consts+1384(SB),Q;R	Q,M;t$1,(E)(M*1);A(E)(F*1),M;R	J,M;B	·_consts+1392(SB),Q;R	Q,M;t$1,(E)(M*1);A(F)(E*1),M;C(J)(M*4),M;B	·_consts+1400(SB),Q;R	Q,M;A	N,N;A(N)(E*1),Q;A	Q,(E)(M*1);C	1(Q),M;A	M,(E)(N*1);A(F)(E*1),M;C(J)(M*4),N;B	·_consts+1408(SB),Q;R	N,Q;A(E)(Q*1),Q;A(G)(E*1),L;K	Q,Q;AP	a2;I	Q,$1;Y	a0;A	H,H;A(E)(H*1),H;V	a1;a0:A	H,Q;A	L,(E)(Q*1);A	L,H;a1:C(M)(J*1),J;C	250(J),J;A	J,J;W(E)(J*1),J;B	·_consts+1416(SB),M;R	N,M;R	L,J;s	H,J;A	J,(E)(M*1);a2:AA(E)(F*1);AA(E)(G*1)
c

TEXT ·Fn29393(SB),$0-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;C	26(M),N;W(N)(F*1),N;K	N,N;T	a0;U	E,E;V	ab;a0:A	M,N;B	·_consts+1424(SB),Q;R	G,Q;A(F)(Q*1),Q;W(N)(F*1),N;K	Q,Q;T	a1;C	16(M),L;l	F,L;AE(L),L;C(L)(L*8),L;C(J)(L*4),J;C	32(J),J;A	J,J;W(J)(F*1),J;I	J,$2;AG	a1;C	2(M),J;W(F)(J*1),J;I	J,$15;AU	R10B;W	R10B,L;I	J,$23;AU	BL;W	BL,J;K	L,J;T	a1;B	·_consts+1432(SB),J;R	N,J;W(F)(J*1),J;B	·_consts+1440(SB),L;R	N,L;W(F)(L*1),L;I	L,J;Au	J,L;I	L,$7;w	a1;U	E,E;V	ab;a1:B	·_consts+1432(SB),J;R	N,J;W(F)(J*1),J;B	·_consts+1440(SB),L;R	L,N;W(F)(N*1),N;I	N,J;Au	J,N;I	N,$7;w	aa;C	2(M),J;W(F)(J*1),J;R$-25,J;W	BL,J;I	J,$244;y	a2;U	E,E;V	ab;a2:C	17(M),J;l	F,J;AE(J),J;K	J,J;AV	a3;U	E,E;V	ab;a3:K	Q,Q;T	a8;K	H,H;Y	a8;C	25(M),J;W(J)(F*1),J;K	J,J;Y	a8;B	·_consts+328(SB),J;R	J,G;A(F)(G*1),G;A	G,J;A(F)(J*1),J;I	J,$-1;T	a4;U	G,G;V	a7;a4:R$4,G;A(G)(F*1),G;I	G,$-1;T	a5;U	G,G;V	a7;a5:I	J,$16384;Y	a6;A$1,G;V	a7;a6:I	G,$16384;AU	CL;W	CL,G;a7:K	G,G;Y	a9;a8:A$1,E;V	ab;a9:A$2,E
A E,r0+24(FP)
c
aa:U	E,E;ab:
A E,r0+24(FP)
c

TEXT ·Fn29489(SB),$80-36
O
B m+0(FP),E
D l0+8(FP),J
B l1+16(FP),G
D l2+24(FP),M
B	32(E),F;A	J,H;B	·_consts+1448(SB),N;R(F)(H*1),N;A	N,H;A(F)(H*1),H;K	H,H;Y	a0;B	·_consts+1456(SB),H;R	J,H;A(H)(F*1),H;I	H,$1;Y	a0;B	·_consts+1464(SB),N;R	J,N;A(N)(F*1),N;K	N,N;Y	a0
A	J,l0+8(FP)
B	F,64a;B	·_consts+1472(SB),G;R	J,G;A(G)(F*1),G;I	G,H;Aa	G,H;A	H,48a;V	a3;a0:D	M,F;j	G,F;SETLE	CL;W	CL,G;a1:A	G,E
A E,r0+32(FP)
c
a2:AA	G;a3:I	G,H;AU	DIB;W	DIB,M;Y	a5;B	·_consts+1480(SB),N;R	J,N;B	·_consts+1488(SB),Q;R	J,Q;A(Q)(F*1),Q;B	·_consts+1496(SB),L;R	J,L;A(L)(F*1),L;AT	G,Q;Af$13568,Q,Q;R(F)(N*1),Q;Af$13568,L,N;R	Q,N;B	·_consts+1504(SB),Q;R	N,Q;B(F)(Q*1),Q;Ag	Q,Q;AP	a2;A	G,52a;A	M,44a;B	·_consts+1512(SB),G;R	N,G;B(G)(F*1),G;B	G,56a;B	·_consts+1520(SB),G;R	N,G;B(G)(F*1),E;B	·_consts+1528(SB),G;R	J,G;l	F,G;D(G),G;An	G,E;A$100,J;B E,(f);B J,8a;P ·gcasmH326(SB);B 16a,E;D	E,G;B	56a,F;j	F,G;AP	a4;A	52a,G;B	64a,F
A	l0+8(FP),J
A	48a,H;V	a2;a4:A	44a,G;V	a1;a5:A	M,G;V	a1

TEXT ·Fn29594(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
B	32(E),F;A	M,Q;A(Q)(F*1),L;I	L,$2147483647;Y	c3;K	H,H;Y	a0;A	H,L;A(F)(L*1),L;I	L,$2147483647;Y	c3;a0:K	N,N;Y	a1;A	N,L;A(F)(L*1),L;I	L,$2147483647;Y	c3;a1:C	24(G),L;W(L)(F*1),L;I	L,$1;T	a2;B	·_consts+1536(SB),E;R	J,E;BB(F)(E*1),X0;BF	X0,X0;v	·gcf64_4059000000000000(SB),X1;DIVSD	X1,X0;V	aa;a2:I	L,$2;T	a3;B	·_consts+1544(SB),E;R	J,E;BB(F)(E*1),X1;BF	X1,X0;v	·gcf64_4059000000000000(SB),X1;DIVSD	X1,X0;V	aa;a3:C	2(G),L;W(L)(F*1),L;I	L,$23;AU	R11B;W	R11B,S;I	L,$15;AU	R10B;W	R10B,L;K	S,L;T	c3;B	·_consts+1552(SB),L;R	J,L;BB(F)(L*1),X0;Ad	X1,X1;UCOMISS	X0,X1;AG	a4;Ad	X0,X0;V	a9;a4:B	·_consts+1560(SB),L;R	J,L;W(L)(F*1),L;K	L,L;Y	a5;Ad	X0,X0;V	a9;a5:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
B	Q,48a;BB	X0,44a;C	16(G),H;l	F,H;AE(H),H;C(H)(H*8),H;C(J)(H*4),H;C	258792(H),H;A	H,H;W(H)(F*1),F;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn29617(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	a6;BB	44a,X0;BB	·gcf32_42c80000(SB),X1;DIVSS	X1,X0
A	l2+16(FP),M
A	l4+24(FP),N
B	48a,Q;B	H,F
A	l3+20(FP),H
V	a9;a6:
A	l1+12(FP),J
C	17(J),M;l	H,M;AE(M),M;K	M,M;AK	a7
A	l2+16(FP),M
A	l4+24(FP),N
B	48a,Q;B	H,F;Ad	X0,X0
A	l3+20(FP),H
V	a9;a7:C(M)(M*8),M
A	l0+8(FP),N
C(N)(M*4),M;C	258792(M),M;A	M,M;W(M)(H*1),G;B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn29617(SB);D 16a,E
B	m+0(FP),F
B	32(F),F;K	E,E;T	a8
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
B	48a,Q;Ad	X0,X0;V	a9;a8:BB	44a,X0;BB	·gcf32_42c80000(SB),X1;DIVSS	X1,X0
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
B	48a,Q;a9:BF	X0,X0;aa:Ad	X1,X1;AB	X0,X1;y	c3;K	M,M;Y	av;A(F)(Q*1),E;Ad	X1,X1;Ay	E,X1;Aw	X0,X1;v	·gcf64_3fe0000000000000(SB),X2;Ar	X2,X1;AB	X1,X1;T	ab;JPC	ac;ab:U	G,G;V	af;ac:v	·gcf64_c1e0000000000000(SB),X3;AB	X1,X3;AG	ad;A$-2147483648,G;V	af;ad:v	·gcf64_41e0000000000000(SB),X4;AB	X4,X1;AG	ae;A$2147483647,G;V	af;ae:As	X1,G;af:R	G,E;A	E,(F)(Q*1);C	8(M),E;B(F)(E*1),G;Ad	X1,X1;Am	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	ag;JPC	ah;ag:U	J,J;V	ak;ah:v	·gcf64_c3e0000000000000(SB),X3;AB	X1,X3;AG	ai;B$-9223372036854775808,J;V	ak;ai:v	·gcf64_43e0000000000000(SB),X4;AB	X4,X1;AG	aj;B$9223372036854775807,J;V	ak;aj:At	X1,J;ak:l	J,G;B	G,(F)(E*1);C	24(M),E;B(F)(E*1),G;Ad	X1,X1;Am	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	al;JPC	am;al:U	J,J;V	ap;am:v	·gcf64_c3e0000000000000(SB),X3;AB	X1,X3;AG	an;B$-9223372036854775808,J;V	ap;an:v	·gcf64_43e0000000000000(SB),X4;AB	X4,X1;AG	ao;B$9223372036854775807,J;V	ap;ao:At	X1,J;ap:l	J,G;B	G,(F)(E*1);C	4(M),E;A(F)(E*1),G;Ad	X1,X1;Ay	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	aq;JPC	ar;aq:U	J,J;V	au;ar:v	·gcf64_c1e0000000000000(SB),X3;AB	X1,X3;AG	as;A$-2147483648,J;V	au;as:v	·gcf64_41e0000000000000(SB),X4;AB	X4,X1;AG	at;A$2147483647,J;V	au;at:As	X1,J;au:R	J,G;A	G,(F)(E*1);K	H,H;V	aw;av:K	H,H;v	·gcf64_3fe0000000000000(SB),X2;aw:Y	bh;A	H,E;A(F)(E*1),G;Ad	X1,X1;Ay	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	ax;JPC	ay;ax:U	J,J;V	b1;ay:v	·gcf64_c1e0000000000000(SB),X3;AB	X1,X3;AG	az;A$-2147483648,J;V	b1;az:v	·gcf64_41e0000000000000(SB),X4;AB	X4,X1;AG	b0;A$2147483647,J;V	b1;b0:As	X1,J;b1:R	J,G;A	G,(F)(E*1);C	8(H),E;B(F)(E*1),G;Ad	X1,X1;Am	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	b2;JPC	b3;b2:U	J,J;V	b6;b3:v	·gcf64_c3e0000000000000(SB),X3;AB	X1,X3;AG	b4;B$-9223372036854775808,J;V	b6;b4:v	·gcf64_43e0000000000000(SB),X4;AB	X4,X1;AG	b5;B$9223372036854775807,J;V	b6;b5:At	X1,J;b6:l	J,G;B	G,(F)(E*1);C	24(H),E;B(F)(E*1),G;Ad	X1,X1;Am	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	b7;JPC	b8;b7:U	J,J;V	bb;b8:v	·gcf64_c3e0000000000000(SB),X3;AB	X1,X3;AG	b9;B$-9223372036854775808,J;V	bb;b9:v	·gcf64_43e0000000000000(SB),X4;AB	X4,X1;AG	ba;B$9223372036854775807,J;V	bb;ba:At	X1,J;bb:l	J,G;B	G,(F)(E*1);C	4(H),E;A(F)(E*1),G;Ad	X1,X1;Ay	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	bc;JPC	bd;bc:U	J,J;V	bg;bd:v	·gcf64_c1e0000000000000(SB),X3;AB	X1,X3;AG	be;A$-2147483648,J;V	bg;be:v	·gcf64_41e0000000000000(SB),X4;AB	X4,X1;AG	bf;A$2147483647,J;V	bg;bf:As	X1,J;bg:R	J,G;A	G,(F)(E*1);K	N,N;V	bi;bh:K	N,N;bi:Y	c3;A	N,E;A(F)(E*1),G;Ad	X1,X1;Ay	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	bj;JPC	bk;bj:U	J,J;V	bn;bk:v	·gcf64_c1e0000000000000(SB),X3;AB	X1,X3;AG	bl;A$-2147483648,J;V	bn;bl:v	·gcf64_41e0000000000000(SB),X4;AB	X4,X1;AG	bm;A$2147483647,J;V	bn;bm:As	X1,J;bn:R	J,G;A	G,(F)(E*1);C	8(N),E;B(F)(E*1),G;Ad	X1,X1;Am	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	bo;JPC	bp;bo:U	J,J;V	bs;bp:v	·gcf64_c3e0000000000000(SB),X3;AB	X1,X3;AG	bq;B$-9223372036854775808,J;V	bs;bq:v	·gcf64_43e0000000000000(SB),X4;AB	X4,X1;AG	br;B$9223372036854775807,J;V	bs;br:At	X1,J;bs:l	J,G;B	G,(F)(E*1);C	24(N),E;B(F)(E*1),G;Ad	X1,X1;Am	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	bt;JPC	bu;bt:U	J,J;V	bx;bu:v	·gcf64_c3e0000000000000(SB),X3;AB	X1,X3;AG	bv;B$-9223372036854775808,J;V	bx;bv:v	·gcf64_43e0000000000000(SB),X3;AB	X3,X1;AG	bw;B$9223372036854775807,J;V	bx;bw:At	X1,J;bx:l	J,G;B	G,(F)(E*1);C	4(N),E;A(F)(E*1),G;Ad	X1,X1;Ay	G,X1;Aw	X0,X1;Ar	X2,X1;AB	X1,X1;T	by;JPC	bz;by:U	J,J;V	c2;bz:v	·gcf64_c1e0000000000000(SB),X0;AB	X1,X0;AG	c0;A$-2147483648,J;V	c2;c0:v	·gcf64_41e0000000000000(SB),X0;AB	X0,X1;AG	c1;A$2147483647,J;V	c2;c1:As	X1,J;c2:R	J,G;A	G,(F)(E*1);c3:
c

TEXT ·Fn29636(SB),$0-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;C	26(M),N;W(N)(F*1),N;K	N,N;T	a0;U	E,E;V	ab;a0:A	M,N;B	·_consts+1424(SB),Q;R	G,Q;A(F)(Q*1),Q;W(N)(F*1),N;K	Q,Q;T	a1;C	16(M),L;l	F,L;AE(L),L;C(L)(L*8),L;C(J)(L*4),J;C	32(J),J;A	J,J;W(J)(F*1),J;I	J,$2;AG	a1;C	2(M),J;W(F)(J*1),J;I	J,$15;AU	R10B;W	R10B,L;I	J,$23;AU	BL;W	BL,J;K	L,J;T	a1;B	·_consts+1568(SB),J;R	N,J;W(F)(J*1),J;B	·_consts+1576(SB),L;R	N,L;W(F)(L*1),L;I	L,J;Au	J,L;I	L,$7;w	a1;U	E,E;V	ab;a1:B	·_consts+1568(SB),J;R	N,J;W(F)(J*1),J;B	·_consts+1576(SB),L;R	L,N;W(F)(N*1),N;I	N,J;Au	J,N;I	N,$7;w	aa;C	2(M),J;W(F)(J*1),J;R$-25,J;W	BL,J;I	J,$244;y	a2;U	E,E;V	ab;a2:C	17(M),J;l	F,J;AE(J),J;K	J,J;AV	a3;U	E,E;V	ab;a3:K	Q,Q;T	a8;K	H,H;Y	a8;C	25(M),J;W(J)(F*1),J;K	J,J;Y	a8;B	·_consts+328(SB),J;R	J,G;A(F)(G*1),G;A	G,J;A(F)(J*1),J;I	J,$-1;T	a4;U	G,G;V	a7;a4:R$4,G;A(G)(F*1),G;I	G,$-1;T	a5;U	G,G;V	a7;a5:I	J,$16384;Y	a6;A$1,G;V	a7;a6:I	G,$16384;AU	CL;W	CL,G;a7:K	G,G;Y	a9;a8:A$1,E;V	ab;a9:A$2,E
A E,r0+24(FP)
c
aa:U	E,E;ab:
A E,r0+24(FP)
c

TEXT ·Fn297(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	48(J),F;A(F)(G*1),F;A	F,52a;R$-24,F;A	F,F;R$80,J;A	J,60a;A(F)(G*1),G;A	G,56a;B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;T	a0;B	32(E),F;A	52a,H;R$-28,H;A	H,H;B	·_consts+8(SB),M;B	·_consts+16(SB),N;A(H)(F*1),H;A(M)(F*1),M;A(N)(F*1),N;V	a2;a0:U	E,E
A E,r0+16(FP)
c
a1:A	Q,H;a2:I	H,N;Y	a3;I	H,M;Y	a3;C	8(H),Q;A(Q)(F*1),Q;K	Q,Q;T	a1;a3:A	60a,J;A	H,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11547(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a0;B	32(E),G;A	60a,F;A	F,F;A(F)(G*1),G;A	G,48a;B E,(f);P ·gcasmFwdFn368(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a0;A	48a,F;R$-8,F;B	32(G),H;B	H,72a;A	F,F;B	F,64a;A	E,(H)(F*1);A	E,J;A$224,M;B	G,E;A	56a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	56a,F;C	60(F),H;B	72a,N;A(H)(N*1),J;K	J,J;Y	a4
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11471(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a0;B	32(G),H;B	64a,G;A(G)(H*1),F;R$60,F;A	E,(H)(F*1);A	56a,F;B	H,N;a4:C	64(F),G;A(N)(G*1),G;K	G,G;Y	a5;B	64a,F;A(N)(F*1),F;R$64,F;A	G,(N)(F*1);a5:A	60a,E
A E,r0+16(FP)
c

TEXT ·Fn29771(SB),$64-32
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
B	32(E),F;B	F,48a;A	N,J;U	G,G;A$1024,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
A	l2+16(FP),F
K	F,F;A$0,H;Aa	F,H
A	l3+20(FP),F
K	F,F;A$0,N;Aa	F,N;B	48a,F
A	l4+24(FP),Q
A	l0+8(FP),L
U	E,E;V	a1;a0:
A	l1+12(FP),M
C(M)(J*1),L;AA	E;A	G,N;a1:I	E,H;Y	a4;A	N,G;A	L,J;V	a3;a2:A	L,M;W(F)(M*1),M;C(Q)(M*4),M;A	M,M;AA(F)(M*1);AJ	N;AA	L;a3:K	N,N;T	a2;V	a0;a4:U	E,E;U	G,G;V	a6;a5:C(Q)(E*1),J;A	J,J;A(F)(J*1),J;R$4,E;K	J,J;AU	BL;W	BL,J;R	J,G;a6:I	E,$1024;T	a5
A	l5+28(FP),E
A	E,E;A	G,(F)(E*1)
c

TEXT ·Fn29779(SB),$0-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),E;A	G,F;A(E)(F*1),H;I	H,$2147483647;Y	a0;C	8(G),M;B(E)(M*1),M;B$9223372036854775807,N;j	M,N;Y	a0;C	16(G),Q;B(E)(Q*1),L;j	L,N;T	a1;a0:C	32(G),J;t$0,(E)(J*1);C	24(G),J;B$9223372036854775807,H;B	H,(E)(J*1);C	16(G),J;B	H,(E)(J*1);R$8,G;B	H,(E)(G*1);B$2147483647,(E)(F*1)
c
a1:K	H,H;AV	a2;u$7,M;D	J,G;A	H,F;An	G,F;AF	256(F),G;Av$9,G;l	M,G;V	a3;a2:u$7,M;Ak	H;D	J,F;A	H,J;An	F,J;AF	256(J),F;Av$9,F;BE	F,M;B	M,G;a3:B	G,(E)(Q*1)
c

TEXT ·Fn29818(SB),$96-12
O
B m+0(FP),E
D l0+8(FP),J
C	160(J),G;l	32(E),G;A(G),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
I	J,$-172;Y	a2;C	172(J),F;C	180(J),H;A	H,68a;A(H)(G*1),H;A	H,52a;A	F,F;B	F,72a;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	68a,F;A$0,(G)(F*1);B	72a,F;A$0,(G)(F*1);A	52a,F;K	F,F;Y	a1;a0:A	F,60a;C	8(F),H;A(G)(H*1),H;A	H,64a;A	F,F;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	60a,J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	64a,F;K	F,F;T	a0;a1:
A	l0+8(FP),J
a2:C	168(J),F;A(F)(G*1),F;K	F,F;Y	a3;A	F,J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
a3:I	J,$-124;Y	a4;C	124(J),F;A	F,F;B	F,72a;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;B	72a,F;A$0,(G)(F*1)
A	l0+8(FP),J
a4:I	J,$-136;Y	a5;C	136(J),F;A	F,F;B	F,72a;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;B	72a,F;A$0,(G)(F*1)
A	l0+8(FP),J
a5:B	G,80a;R$120,J;U	G,G;A$72,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
A	l0+8(FP),F
R$16,F;A	F,68a;B	80a,H;A(F)(H*1),J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	68a,H;A$0,(F)(H*1)
A	l0+8(FP),H
C	192(H),N;A(N)(F*1),Q;K	Q,Q;AP	a6;A	N,68a;C	212(H),G;U	J,J;V	a8;a6:C	276(H),G;A$0,(F)(G*1);A$0,(F)(N*1);C	280(H),G;A	G,68a;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),F
R$12,F;A$0,(G)(F*1);A	68a,F;A$0,(G)(F*1)
c
a7:A	56a,M;R$20,M;A	F,J;B	G,F;A	M,G;a8:A	J,48a;A	G,56a;A	G,G;B	G,72a;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;B	72a,F;A$0,(G)(F*1);A	48a,F;AA	F;A	68a,H;A(H)(G*1),M;I	M,F;AK	a7;A	H,N;B	G,F
A	l0+8(FP),H
V	a6

TEXT ·Fn29835(SB),$248-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;B	F,232a;A	G,H;A(H)(F*1),H;C	24(H),N;C	40(H),Q;A	Q,228a;C	20(H),L;C	36(H),S;C	20(J),X;C	32(J),Z;C	16(H),d;R$32,H;A(H)(F*1),H;C	8(J),G;A(G)(F*1),G;A	G,200a;A	H,M;AT	G,H;C	12(J),E;C	16(J),G;A	G,224a;A(G)(F*1),G;A(N)(F*1),N;A	N,164a;A(Q)(F*1),Q;A	Q,160a;A(L)(F*1),L;A(S)(F*1),N;A(X)(F*1),X;A(Z)(F*1),Z;R(F)(d*1),H;A(E)(F*1),E;K	G,G;AP	a0;A	L,156a;A	S,220a;A	N,152a;A	Z,104a;A	M,216a;A	E,112a;A	G,108a;A	G,d;n$3,G;K	G,G;T	aq;A	d,G;V	as;a0:C	24(J),H;C	36(J),M;A	M,220a;A	200a,Q;Al$1,Q;A	Q,148a;AT	Q,N;AA	E;AA	G;A	G,216a;A(H)(F*1),G;A	G,180a;A(M)(F*1),G;A	G,100a;C(N)(L*1),G;A	G,144a;A(S)(F*1),G;A	G,96a;A$2,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E;A	E,120a;A	216a,E;A$2,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E;A	E,116a;K	E,E;AK	a1;A	E,F;A	120a,M;V	ad;a1:A	E,F;n$3,E;K	E,E;T	a2;A	100a,H;A	120a,M;A	96a,N;A	F,E;A	144a,Q;A	180a,L;V	a6;a2:A	100a,H;A	96a,N;A	120a,M;A	180a,G;A	144a,Q;V	a4;a3:AJ	E;A	L,G;a4:K	M,M;Y	a5;A	G,68a;A	Q,64a;A	E,140a
B	m+0(FP),E
A	Q,J;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	140a,E;A	68a,G;A	116a,F;A	100a,H;A	120a,M;A	96a,N;A	64a,Q;a5:R	N,Q;C(G)(H*1),L;I	E,$1;T	a3;A	F,E;n$-4,E;a6:I	F,$4;AG	ad;C	4(E),S;V	a8;a7:C(G)(H*2),L;C(J)(N*2),X;A	Q,S;A	X,Q;a8:A	S,136a;A	L,60a;A	Q,56a;K	M,M;Y	a9
B	m+0(FP),E
A	Q,J;A	L,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	116a,F;A	100a,H;A	120a,M;A	96a,N;A	56a,Q;A	60a,L;A	136a,S;a9:C(H)(L*1),G;C(N)(Q*1),J;K	M,M;Y	aa
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	120a,M;K	M,M;A	116a,F;A	100a,H;A	96a,N;A	56a,Q;A	60a,L;A	136a,S;aa:C(L)(H*2),G;A	G,132a;C(Q)(N*2),J;A	J,128a;Y	ab
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	132a,G;A	116a,F;A	128a,J;A	100a,H;A	120a,M;A	96a,N;A	136a,S;ab:C(G)(H*1),Q;C(J)(N*1),L;K	M,M;Y	ac
B	m+0(FP),E
A	L,J;A	Q,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	132a,G;A	116a,F;A	128a,J;A	100a,H;A	120a,M;A	96a,N;A	136a,S;ac:C-4(S),Q;I	Q,$4;AK	a7;ad:
A	l0+8(FP),H
R$28,H;A	148a,N;A	160a,Q;AT	Q,N;B	232a,Q;A(H)(Q*1),H;A	220a,L;A(L)(Q*1),L;A	164a,S;R	S,N;A	228a,S;A(S)(Q*1),S;K	F,F;AP	ae;A	L,92a;A	S,88a;A	F,X;n$3,F;K	F,F;T	ag;A	X,E;V	ai;ae:A	224a,G;A(G)(Q*1),E
A E,r0+16(FP)
c
af:AJ	F;ag:K	M,M;Y	ah;A	H,52a;A	N,212a;A	F,124a
B	m+0(FP),E
A	N,J;A	H,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	124a,F;A	52a,H;A	120a,M;A	212a,N;B	232a,Q;A	92a,L;A	88a,S;A	116a,X;ah:R	S,N;R	L,H;I	F,$1;T	af;A	X,E;n$-4,E;A	E,G;A	X,E;A	G,X;ai:I	E,$4;AG	ae;C	4(X),F;V	ak;aj:C(G)(L*2),H;C(J)(S*2),N;ak:A	F,176a;A	H,208a;A	N,204a;K	M,M;Y	al
B	m+0(FP),E
A	N,J;A	H,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	176a,F;A	208a,H;A	120a,M;A	204a,N;B	232a,Q;A	92a,L;A	88a,S;al:C(L)(H*1),G;C(S)(N*1),J;K	M,M;Y	am
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	120a,M;K	M,M;A	176a,F;A	208a,H;A	204a,N;B	232a,Q;A	92a,L;A	88a,S;am:C(H)(L*2),G;A	G,172a;C(N)(S*2),J;A	J,168a;Y	an
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	172a,G;A	176a,F;A	168a,J;A	120a,M;B	232a,Q;A	92a,L;A	88a,S;an:C(G)(L*1),H;C(J)(S*1),N;K	M,M;Y	ao
B	m+0(FP),E
A	N,J;A	H,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	172a,G;A	176a,F;A	168a,J;A	120a,M;B	232a,Q;A	92a,L;A	88a,S;ao:R$-4,F;I	F,$4;AK	aj;V	ae;ap:AJ	G;aq:K	E,E;Y	ar;A	X,84a;A	H,80a;A	G,196a;A	H,J;A	X,G;A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	112a,E;A	196a,G;B	232a,F
A	l0+8(FP),J
A	80a,H;A	216a,M;A	152a,N;A	160a,Q;A	156a,L;A	220a,S;A	84a,X;A	104a,Z;A	108a,d;ar:R	M,H;R	Z,X;I	G,$1;T	ap;A	d,G;n$-4,G;A	G,d;A	108a,G;as:I	G,$4;AG	a0;R$4,d;V	au;at:C(Q)(Z*2),X;C(H)(M*2),H;A	160a,Q;A	S,d;A	220a,S;au:A	d,192a;A	X,76a;A	H,72a;K	E,E;Y	av;A	H,J;A	X,G;A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	112a,E;A	108a,G;B	232a,F
A	l0+8(FP),J
A	72a,H;A	216a,M;A	152a,N;A	160a,Q;A	156a,L;A	220a,S;A	76a,X;A	104a,Z;A	192a,d;av:C(X)(Z*1),Q;C(H)(M*1),S;K	E,E;Y	aw;A	S,J;A	Q,G;A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	112a,M;K	M,M;A	M,E;A	108a,G;B	232a,F
A	l0+8(FP),J
A	72a,H;A	216a,M;A	152a,N;A	156a,L;A	76a,X;A	104a,Z;A	192a,d;aw:C(X)(Z*2),Q;A	Q,188a;C(H)(M*2),H;A	H,184a;Y	ax;A	H,J;A	Q,G;A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	112a,E;A	108a,G;B	232a,F
A	l0+8(FP),J
A	184a,H;A	216a,M;A	152a,N;A	188a,Q;A	156a,L;A	104a,Z;A	192a,d;ax:C(Q)(Z*1),S;C(H)(M*1),X;K	E,E;Y	ay;A	X,J;A	S,G;A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	112a,E;A	108a,G;B	232a,F
A	l0+8(FP),J
A	184a,H;A	216a,M;A	152a,N;A	188a,Q;A	156a,L;A	104a,Z;A	192a,d;ay:C-4(d),S;I	S,$4;AK	at;A	160a,Q;A	220a,S;V	a0

TEXT ·Fn29856(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	G,G;AP	a0;B	32(E),F;V	a2;a0:
c
a1:AJ	G;R$4,J;B	L,F;a2:A	J,H;A(F)(H*1),N;I	N,$-16777217;AS	a7;I	N,$16777216;AG	a5;A	N,Q;AD$24,N;K	M,M;Y	a3;A$-16777216,E;B	F,L;U	F,F;DIVL	N;V	a4;a3:Af$65793,N,E;B	F,L;a4:A	Q,F;AD$16,Q;W	R9B,N;AT	E,N;R$8388608,N;AD$8,N;n$16711680,N;A	F,Q;AD$8,F;W	DL,F;AT	E,F;R$8388608,F;AD$16,F;n$65280,F;A	Q,S;n$-16777216,Q;W	R11B,S;AT	E,S;R$8388608,S;AD$24,S;AH	S,Q;AH	Q,F;AH	F,N;V	a6;a5:B	F,L;U	N,N;a6:A	N,(L)(H*1);V	a8;a7:B	F,L;a8:I	G,$1;T	a1;V	a0

TEXT ·Fn29861(SB),$0-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
AM	AL,(E);K	G,G;AP	a0;K	M,M;AP	a0;B	32(E),E;V	a2;a0:
c
a1:C(H)(F*1),J;AJ	M;A	N,G;a2:A	J,F;A	G,N;V	a4;a3:AJ	G;R$2,J;a4:C	1(J),Q;A	Q,Q;W(E)(Q*1),L;A	L,S;n$15,L;A	S,X;n$240,S;AD$4,X;AH	S,X;AT	L,X;Af$4369,X,S;AD$16,S;n$240,S;AH	L,S;t	R11B,(E)(Q*1);A	J,Q;W(E)(Q*1),S;A	S,X;n$240,S;A	X,Z;AD$4,X;AH	S,X;AT	L,X;Af$4369,X,S;AD$16,S;n$240,S;A	Z,X;n$15,Z;AI$4,X;AH	Z,X;W	R12B,X;AT	L,X;Af$4369,X,L;AD$20,L;AH	S,L;t	R10B,(E)(Q*1);I	G,$1;T	a3;I	M,$1;AK	a1;V	a0

TEXT ·Fn29994(SB),$0-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
AM	AL,(E);K	H,H;AP	a0;B	32(E),E;V	a2;a0:
c
a1:AJ	H;R$8,J;AA	G;AA	M;a2:A	J,F;q(F)(E*1),F;C	2(J),N;A	N,N;q(N)(E*1),N;C	4(J),Q;A	Q,Q;q(Q)(E*1),Q;Af$-9719,F,L;Af$-19081,N,S;R	S,L;Af$28800,Q,S;C(L)(S*1),L;C	33685504(L),L;Al$18,L;A	G,S;Af$28800,F,F;Af$-24116,N,N;R	N,F;Af$-4684,Q,N;C(N)(F*1),F;C	33685504(F),F;Al$18,F;A	M,N;K	L,L;A$0,Q;Aa	L,Q;I	Q,$255;A$255,L;BH	L,Q;t	R9B,(E)(S*1);K	F,F;A$0,Q;Aa	F,Q;I	Q,$255;BH	L,Q;t	R9B,(E)(N*1);I	H,$1;T	a1;V	a0

TEXT ·Fn30011(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	76(M),H;A(H)(F*1),H;K	H,H;Y	a6
A	G,l1+12(FP)
C	4(H),N;A	N,60a;A(N)(F*1),Q;C	8(H),L;A(L)(F*1),S;A	G,X;l	X,Q;j	S,Q;y	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,52a;A	L,56a;l	S,S;j	S,Q;CMOVQHI	S,Q;j	Q,$8192;A$8192,S;CMOVQLS	S,Q;B	Q,64a;B	E,M;A$2147418112,E;B	F,S;U	F,F;DIVQ	Q;A$4294967295,F;j	F,Q;y	a0;U	E,E;V	a2;a0:Ag	E,E;T	a1;U	E,E;V	a2;a1:B	M,E;B	Q,J;B E,(f);A J,8a;P ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,H
B	m+0(FP),M
A	60a,N;B	64a,Q;A	56a,L;B	F,S;a2:K	E,E;Y	a4;A	E,48a;A(S)(N*1),F;K	F,F;Y	a3;B	S,80a;A	H,H;A(S)(H*1),G;A	E,J;B	M,E;A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	52a,H
B	m+0(FP),M
B	80a,S;a3:A	H,G;B	G,72a;A(S)(G*1),J;B	M,E;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	56a,G;B	64a,H;A	H,(F)(G*1);B	72a,G;A	48a,H;A	H,(F)(G*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,H;A	60a,N;V	a5;a4:U	E,E
A E,r0+24(FP)
c
a5:K	G,G;Y	a6;B	F,80a;A	H,H;A(F)(H*1),H;R(F)(N*1),H;A	G,M;A	J,G;A	H,J;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	60a,F
A	l1+12(FP),H
B	80a,N;R	H,(N)(F*1);a6:A$1,E
A E,r0+24(FP)
c

TEXT ·Fn30040(SB),$0-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),E;C	4(G),F;A$-1,(E)(F*1);C	30(J),H;q(H)(E*1),H;K	H,H;Y	a0;A$15,H;V	af;a0:C	28(J),H;q(H)(E*1),H;K	H,H;Y	a1;A$14,H;V	af;a1:C	26(J),H;q(H)(E*1),H;K	H,H;Y	a2;A$13,H;V	af;a2:C	24(J),H;q(H)(E*1),H;K	H,H;Y	a3;A$12,H;V	af;a3:C	22(J),H;q(H)(E*1),H;K	H,H;Y	a4;A$11,H;V	af;a4:C	20(J),H;q(H)(E*1),H;K	H,H;Y	a5;A$10,H;V	af;a5:C	18(J),H;q(H)(E*1),H;K	H,H;Y	a6;A$9,H;V	af;a6:C	16(J),H;q(H)(E*1),H;K	H,H;Y	a7;A$8,H;V	af;a7:C	14(J),H;q(H)(E*1),H;K	H,H;Y	a8;A$7,H;V	af;a8:C	12(J),H;q(H)(E*1),H;K	H,H;Y	a9;A$6,H;V	af;a9:C	10(J),H;q(H)(E*1),H;K	H,H;Y	aa;A$5,H;V	af;aa:C	8(J),H;q(E)(H*1),H;K	H,H;Y	ab;A$4,H;V	af;ab:C	6(J),H;q(H)(E*1),H;K	H,H;Y	ac;A$3,H;V	af;ac:C	4(J),H;q(H)(E*1),H;K	H,H;Y	ad;A$2,H;V	af;ad:C	2(J),H;q(H)(E*1),H;K	H,H;Y	ae;A$1,H;V	af;ae:A	J,H;q(H)(E*1),H;K	H,H;Y	ag;U	H,H;af:A	H,(E)(F*1);ag:R$8,G;A	J,(E)(G*1)
c

TEXT ·Fn30075(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	20(J),H;C	16(J),M;A(M)(F*1),M;R(F)(H*1),M;I	G,$8;AV	a1;AD$1,G;I	G,$4;Y	a0;R$-3,G;C	36(J),H;U	E,E;V	a4;a0:A$2,E;V	a2;a1:A	M,E
A E,r0+16(FP)
c
a2:C(J)(E*8),G;C	12(G),G;A	G,G;C(J)(E*8),J;C	8(J),J;A	J,J;A(J)(F*1),J;R(F)(G*1),J;AT	E,J;R	J,M;V	a1;a3:R$16,H;A	N,G;A	L,E;a4:A	H,N;C-4(H),Q;A	Q,Q;A(Q)(F*1),Q;C	2(E),L;C-8(H),S;A	S,S;C-12(H),X;A	X,X;A(X)(F*1),X;R(F)(N*1),Q;C	3(E),N;AT	Q,N;R(F)(S*1),X;AT	L,X;R	X,M;R	N,M;A	G,N;n$-2,G;I	G,L;T	a3;AN$0,N;y	a1;R$4,E;V	a2

TEXT ·Fn30215(SB),$0-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
AM	AL,(E);K	N,N;AP	a0;B	32(E),E;C	28(J),F;A(F)(E*1),F;K	F,F;Y	a0;R$352,J;A(J)(E*1),J;R$20,J;A(J)(E*1),J;V	a2;a0:
c
a1:R$4,G;AA	H;AJ	N;A	S,F;a2:A	M,Q;A(Q)(E*1),Q;C(Q)(H*4),Q;A	Q,Q;A	G,L;A(Q)(E*1),Q;A(L)(E*1),L;A	F,S;V	a4;a3:AJ	F;AA	Q;R$3,L;a4:C	2(L),X;A	X,X;W(X)(E*1),X;C(J)(X*4),X;C	2048(X),X;A	X,X;C	1(L),Z;A	Z,Z;W(Z)(E*1),Z;C(J)(Z*4),Z;C	1024(Z),Z;A	Z,Z;A(E)(Z*1),Z;A	L,d;W(d)(E*1),d;C(J)(d*4),d;A	d,d;R(E)(d*1),Z;R(E)(X*1),Z;AD$16,Z;A	Q,X;t	R13B,(E)(X*1);I	F,$1;T	a3;I	N,$2;AO	a1;V	a0

TEXT ·Fn30218(SB),$0-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
AM	AL,(E);K	N,N;AP	a0;B	32(E),E;C	28(J),F;A(F)(E*1),F;K	F,F;Y	a0;R$352,J;A(J)(E*1),J;R$20,J;A(J)(E*1),J;V	a2;a0:
c
a1:R$4,G;AA	H;AJ	N;A	S,F;a2:A	M,Q;A(Q)(E*1),Q;C(Q)(H*4),Q;A	Q,Q;A	G,L;A(Q)(E*1),Q;A(L)(E*1),L;A	F,S;V	a4;a3:AJ	F;AA	Q;R$4,L;a4:C	2(L),X;A	X,X;W(X)(E*1),X;C(J)(X*4),X;C	2048(X),X;A	X,X;C	1(L),Z;A	Z,Z;W(Z)(E*1),Z;C(J)(Z*4),Z;C	1024(Z),Z;A	Z,Z;A(E)(Z*1),Z;A	L,d;W(d)(E*1),d;C(J)(d*4),d;A	d,d;R(E)(d*1),Z;R(E)(X*1),Z;AD$16,Z;A	Q,X;t	R13B,(E)(X*1);I	F,$1;T	a3;I	N,$2;AO	a1;V	a0

TEXT ·Fn30219(SB),$0-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
AM	AL,(E);K	N,N;AP	a0;B	32(E),E;C	28(J),F;A(F)(E*1),F;K	F,F;Y	a0;R$352,J;A(J)(E*1),J;R$20,J;A(J)(E*1),J;V	a2;a0:
c
a1:R$4,G;AA	H;AJ	N;A	S,F;a2:A	M,Q;A(Q)(E*1),Q;C(Q)(H*4),Q;A	Q,Q;A	G,L;A(Q)(E*1),Q;A(L)(E*1),L;A	F,S;V	a4;a3:AJ	F;AA	Q;R$3,L;a4:A	L,X;W(X)(E*1),X;C(J)(X*4),X;C	2048(X),X;A	X,X;C	1(L),Z;A	Z,Z;W(Z)(E*1),Z;C(J)(Z*4),Z;C	1024(Z),Z;A	Z,Z;A(E)(Z*1),Z;C	2(L),d;A	d,d;W(d)(E*1),d;C(J)(d*4),d;A	d,d;R(E)(d*1),Z;R(E)(X*1),Z;AD$16,Z;A	Q,X;t	R13B,(E)(X*1);I	F,$1;T	a3;I	N,$2;AO	a1;V	a0

TEXT ·Fn30220(SB),$0-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
AM	AL,(E);K	N,N;AP	a0;B	32(E),E;C	28(J),F;A(F)(E*1),F;K	F,F;Y	a0;R$352,J;A(J)(E*1),J;R$20,J;A(J)(E*1),J;V	a2;a0:
c
a1:R$4,G;AA	H;AJ	N;A	S,F;a2:A	M,Q;A(Q)(E*1),Q;C(Q)(H*4),Q;A	Q,Q;A	G,L;A(Q)(E*1),Q;A(L)(E*1),L;A	F,S;V	a4;a3:AJ	F;AA	Q;R$4,L;a4:A	L,X;W(X)(E*1),X;C(J)(X*4),X;C	2048(X),X;A	X,X;C	1(L),Z;A	Z,Z;W(Z)(E*1),Z;C(J)(Z*4),Z;C	1024(Z),Z;A	Z,Z;A(E)(Z*1),Z;C	2(L),d;A	d,d;W(d)(E*1),d;C(J)(d*4),d;A	d,d;R(E)(d*1),Z;R(E)(X*1),Z;AD$16,Z;A	Q,X;t	R13B,(E)(X*1);I	F,$1;T	a3;I	N,$2;AO	a1;V	a0

TEXT ·Fn3024(SB),$104-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;A	H,60a;C-16(H),M;A	M,80(E);C	28(J),N;A(F)(N*1),N;K	N,N;Y	a0;B E,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;V	a2;a0:
A	G,l1+12(FP)
A	M,76a;C	16(J),G;A(G)(F*1),G;A	G,56a;B E,(f);P ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),F
A	l1+12(FP),H
C	8(H),M;A$775,(F)(M*1);A	H,H;B	H,80a;A	E,(F)(H*1);A	56a,H;R$-24,H;A	H,H;A(F)(H*1),H;A(H)(F*1),J;A	J,64a;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,72a;C	28(E),J;n$-8,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),F;C	16(E),N;A	72a,M;A	M,(F)(N*1);C	8(E),N;B$0,(F)(N*1);A	E,N;B$94489280513,Q;B	Q,(F)(N*1);K	M,M;Y	a1;A	E,68a;B	F,88a;C	20(E),J;B	G,E;A	64a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	68a,E
B	m+0(FP),G
B	88a,F;A	72a,M;a1:C(E)(M*1),N;C	20(N),N;A	N,N;t$0,(F)(N*1);A	60a,N;R$-8,N;A$262,(F)(N*1);A	76a,H;A	H,N;A	E,(F)(N*1);B	80a,N;A(N)(F*1),J;B	G,E;A$8701213,G;A$4,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:B	F,G;a4:A	60a,E;A	E,80(G)
c

TEXT ·Fn30362(SB),$96-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	364(J),H;A(H)(F*1),H;A	H,60a;C	24(J),N;A	N,76a;A(N)(F*1),Q;B(F)(Q*1),Q;C	32(H),L;A	L,72a;B	Q,(F)(L*1);C	328(J),Q;l	F,Q;C	200(J),S;A	S,68a;A(S)(F*1),X;D(Q),Q;B	Q,80a;K	X,X;Y	a0;C	84(H),X;A(X)(F*1),X;K	X,X;T	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
C	88(H),M;A(M)(F*1),G;A	H,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn30367(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,H;A	76a,N;B	80a,Q;A	72a,L;A	68a,S;a0:C	272(J),X;A(X)(F*1),Z;K	Z,Z;AP	a1;A	X,64a;U	J,J;V	a5;a1:A(F)(N*1),G;B(F)(L*1),J;B	J,(F)(G*1);A(F)(S*1),G;K	G,G;Y	a3;C	84(H),J;A(F)(J*1),M;K	M,M;T	a2;R$88,H;A(F)(H*1),M;AA	M;n$7,M;A	M,(F)(H*1);A	G,M;a2:C-1(M),G;A	G,(F)(J*1);a3:A$1,E
A E,r0+16(FP)
c
a4:A	56a,G;R$4,G;B	80a,Q;A	H,J;A	60a,H;a5:A	G,56a;A	J,52a;A	G,N;A(N)(F*1),N;l	N,F;AQ(F),G;A	G,F;B	Q,G;Al	G,F;A	H,J;A	F,G;A$1,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn30368(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),F;A	52a,H;AA	H;A	64a,N;A(N)(F*1),Q;I	Q,H;AK	a4;A	60a,H;A	76a,N;A	72a,L;A	68a,S;V	a1;a6:U	E,E
A E,r0+16(FP)
c

TEXT ·Fn3059(SB),$120-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
B	32(E),F;A	80(E),S;A	S,88a;C-16(S),X;A	X,80(E);C-4(S),X;A	X,100a;A$0,(F)(X*1);C	8(G),Z;A	M,d;A(d)(F*1),G;A(Z)(F*1),Z;K	G,G;Y	a0
A	J,l0+8(FP)
A	H,l3+20(FP)
A	Q,l5+28(FP)
A	Z,92a;B	d,104a;V	a7;a0:K	Q,Q;Y	a2;C	80(J),X;q(F)(X*1),L;C-4(S),Q;n$1,L;A	J,G;A	H,M;U	H,H;A	H,N;A	Z,J;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;P ·gcasmFwdFn3060(SB);D 40a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;Y	a1;B	F,E;A	88a,S;U	G,G;V	a4;a1:B	32(F),G;B	F,E
A	l4+24(FP),N
A	88a,S;A	100a,X;B	G,F;a2:K	N,N;T	a3;A$2,G;V	a4;a3:A(F)(X*1),G;A	N,J;A	G,(F)(J*1);A$2,G;a4:A	S,80(E);A	G,E
A E,r0+32(FP)
c
a5:U	E,E
A E,r0+32(FP)
c
a6:
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),N
A	l5+28(FP),Q
A	88a,S;A	92a,Z;B	104a,d;A	X,G;A	100a,X;a7:C	4(G),M;A(M)(F*1),M;K	M,M;Y	a8;A	G,L;A(F)(L*1),L;A	M,X;A	L,(F)(X*1);V	a9;a8:A	G,L;C	8(G),X;A(F)(X*1),X;A(F)(L*1),L;K	X,X;Y	a9;A	X,X;A	L,(F)(X*1);a9:K	L,L;T	aa;C	8(G),X;A(F)(X*1),X;K	X,X;Y	ac;V	ab;aa:A	L,X;ab:R$4,X;A	M,(F)(X*1);ac:C	8(G),X;A$0,(F)(X*1);A	G,X;B$0,(F)(X*1);B	·_consts+232(SB),X;A(F)(X*1),X;K	X,X;T	ad;A	G,96a;C	12(G),X;A(X)(F*1),X;C	16(G),d;A(d)(F*1),N;C	80(J),d;q(F)(d*1),L;C-4(S),Q;n$1,L;A	J,G;A	H,M;A	X,H;A	Z,J;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;P ·gcasmFwdFn3060(SB);D 40a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;T	ae;B	F,E;A	96a,G;ad:A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn11124(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),F;B	104a,S;A(S)(F*1),X;K	X,X;T	a6
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),N
A	l5+28(FP),Q
A	88a,S;A	100a,X;A	92a,Z;V	a0;ae:B	F,E;A	96a,J;B E,(f);A J,8a;P ·gcasmFwdFn11124(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;B	G,E;A	88a,S;U	G,G;V	a4

TEXT ·Fn30758(SB),$56-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;B	32(E),M;I	H,$65536;AV	a0;C-32(N),H;A	H,80(E);K	J,J;Y	a2;C	4(J),H;A(H)(M*1),H;C	84(H),N;A(N)(M*1),Q;K	Q,Q;Y	a2;R$96,H;A(H)(M*1),H;R$8,H;A(M)(H*1),H;I	J,Q;T	ae;U	G,G;V	a3;a0:P Hp0(SB);a1:AR	E,E;V	a1;a2:R$32,80(E)
c
a3:R$8,Q;A(Q)(M*1),Q;K	G,G;T	a4;A	Q,(M)(N*1);V	a5;a4:C	8(G),N;A	Q,(M)(N*1);a5:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,44a;C	20(J),N;A(N)(M*1),M;K	M,M;Y	a6;B	64(E),N;D	M,M;j	N,M;w	ac;B	56(E),N;u$4,M;B(M)(N*1),Q;B	8(M)(N*1),F;B	Ty0(SB),M;j	Q,M;T	ab;B(F),G;k$-16;P	G;k$16
B	m+0(FP),E
I	40(E),$0;T	a7
A	l0+8(FP),J
a6:B E,(f);A J,8a;P ·gcasmFwdFn30757(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),H;A	44a,J;C	8(J),M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	aa;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty4(SB),H;j	N,H;T	a9;B(F),H
A	l0+8(FP),G
k$-16;P	H;k$16
B	m+0(FP),H
I	40(H),$0;Y	a8;a7:
c
a8:B	H,E;V	a2;a9:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	Q,E;B	M,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:A	L,Q;ae:C	8(Q),L;A(L)(M*1),L;K	L,L;Y	a2;I	J,L;T	ad;A	Q,G;A	L,Q;V	a3

TEXT ·Fn30802(SB),$48-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),M;A	96(E),N;A	M,Q;s	N,Q;I	Q,$65536;AO	a0;P Hp0(SB);V	ab;a0:B	32(E),N;C-16(M),Q;A	Q,80(E);C	4(J),Q;C	8(J),L;A(L)(N*1),S;A(N)(Q*1),Q;C	1(S),X;I	Q,X;AS	a1;A$85,J;U	F,F;V	a8;a1:C	20(J),Q;A(Q)(N*1),Q;K	Q,Q;Y	a4;B	64(E),N;D	Q,Q;j	N,Q;w	aa;B	56(E),N;u$4,Q;B(N)(Q*1),X;B	8(N)(Q*1),F;B	Ty8(SB),N;j	X,N;T	a9
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,28a;A	L,36a;B(F),N;R$-2,M;A	M,32a;A	S,G;A$2,H;P	N
B	m+0(FP),N
I	40(N),$0;T	a3;B	32(N),G;I	E,$2;Y	a2;B	N,E;A	28a,M;A$85,J;B	G,N;U	F,F
A	l1+12(FP),G
V	a8;a2:A	36a,F;A(F)(G*1),S;B	N,E;A	28a,M;A	F,L;B	G,N;A	32a,F
A	l1+12(FP),G
V	a6;a3:U	E,E
A E,r0+16(FP)
c
a4:A	J,F;A(F)(N*1),F;K	F,F;T	a5;U	F,F;V	a7;a5:R	S,F;a6:A	F,F;q(N)(F*1),F;A	F,J;AI$8,F;AD$8,J;AH	J,F;a7:C	2(S),J;A	J,(N)(L*1);U	J,J;a8:A	G,G;A	J,(N)(G*1);A	M,80(E);q	F,E
A E,r0+16(FP)
c
a9:B	X,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:AR	E,E;V	ab

TEXT ·Fn30856(SB),$48-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ad;a0:B	32(E),H;C-32(N),M;A	M,80(E);A	J,M;A(M)(H*1),M;K	M,M;Y	a6;I	J,$-20;Y	a6;A	M,M;A(M)(H*1),M;K	M,M;Y	a6;C	36(J),N;W(H)(N*1),Q;AN$0,Q;y	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,28a;A	N,36a;C	24(J),Q;A(Q)(H*1),G;K	G,G;Y	a1;C	8(M),L;l	L,H;D(H),H;B	64(E),L;j	L,H;w	ac;B	56(E),L;u$4,H;B(H)(L*1),S;B	8(H)(L*1),F;B	Ty4(SB),H;j	S,H;T	ab;A	Q,32a;B(F),H;A	M,J;P	H
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H
A	l0+8(FP),J
A	28a,M;A	36a,N;A	32a,Q;a1:A$0,(H)(Q*1);C	28(J),Q;A(H)(Q*1),G;K	G,G;Y	a2;C	8(M),L;l	L,H;D(H),H;B	64(E),L;j	L,H;w	aa;B	56(E),L;u$4,H;B(H)(L*1),S;B	8(H)(L*1),F;B	Ty4(SB),H;j	S,H;T	a9;A	Q,32a;B(F),H;A	M,J;P	H
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H
A	l0+8(FP),J
A	28a,M;A	36a,N;A	32a,Q;a2:A$0,(H)(Q*1);C	32(J),Q;A(Q)(H*1),G;K	G,G;Y	a5;C	8(M),Q;l	Q,H;D(H),H;B	64(E),Q;j	Q,H;w	a8;B	56(E),Q;u$4,H;B(H)(Q*1),L;B	8(H)(Q*1),F;B	Ty4(SB),H;j	L,H;T	a7;B(F),H;A	M,J;P	H
B	m+0(FP),H
I	40(H),$0;Y	a4;a3:
c
a4:B	32(H),E
A	l0+8(FP),J
A	36a,N;B	E,G;B	H,E;B	G,H;a5:A$0,(H)(N*1);C	20(J),G;C	28(J),F;B$0,(H)(F*1);A	G,G;B$0,(H)(G*1);a6:R$32,80(E)
c
a7:B	L,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	S,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	S,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:V	ad

TEXT ·Fn31158(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(G),H;A	J,M;A(F)(M*1),M;C	32(M),N;C	132(M),Q;C	16(G),L;A(L)(F*1),E;A(H)(F*1),H;A(F)(N*1),L;A(Q)(F*1),Q;A	Q,28a;K	E,E;Y	a0
A	G,l1+12(FP)
B	F,48a;A	M,36a;A	N,44a;A	L,40a;AT	H,E;R$36,E;A$72,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E
A	l1+12(FP),G
B	48a,F
A	l0+8(FP),J
A	36a,M;A	44a,N;A	28a,Q;A	40a,L;A	E,H;a0:R$32,H;A	G,G;A(F)(G*1),G;Al$6,H;K	G,G;T	a1;C	12(L),G;A(F)(G*1),G;R$32,G;Al$6,G;I	G,H;Y	a2;A$23,E
A E,r0+16(FP)
c
a1:I	G,$1;T	a8;C	96(Q),G;q(F)(G*1),G;I	G,H;T	a7;a2:C	88(M),G;A(G)(F*1),G;A(F)(N*1),H;C	8(H),N;A(F)(N*1),N;C	32(N),L;AD$6,L;C	12(G),S;AZ	L,(F)(S*1);C	12(H),L;A(F)(L*1),L;C	32(L),S;AD$6,S;C	14(G),X;AZ	S,(F)(X*1);C	8(M),S;W(F)(S*1),S;AN$0,S;y	a5;C	68(M),H;q(F)(H*1),E;Ag	E,E;T	a3;AD$31,L;K	N,N;A$2147483647,H;A$-2147483647,N;Ac	N,H;A$2147483647,E;V	a4;a3:A	L,32a;B	E,S;Aj$1,S;D	N,X;B	X,Z;NEGQ	X;D	L,d;B	d,H;NEGQ	d;AD$31,L;K	N,N;BA	X,Z;u$16,Z;BC	S,Z;B	E,X;B	Z,E;B	F,Z;U	F,F;DIVQ	X;B	E,F;Ak	E;K	N,N;Ac	E,F;A	32a,N;K	N,N;BA	d,H;u$16,H;BC	S,H;B	H,E;A	F,H;U	F,F;DIVQ	X;B	Z,F;a4:A	E,24a;C	16(G),N;A	H,(F)(N*1);C	20(G),N;C	72(M),S;l	F,S;C	28(G),X;C	70(M),Z;l	F,Z;C	24(G),d;C	74(M),J;l	F,J;C	32(G),Q;R$76,M;l	F,M;R$36,G;Ak	E;D	H,H;K	L,L;A	24a,L;z	E,L;A	L,(F)(N*1);AQ(S),N;D	L,L;An	L,N;B	N,S;Av$63,N;AF(N)(S*1),N;AF	32768(N),N;Aj$16,N;n$-64,N;A	N,(F)(X*1);AQ(Z),N;An	L,N;B	N,S;Av$63,N;AF(N)(S*1),N;AF	32768(N),N;Aj$16,N;R$63,N;n$-64,N;A	N,(F)(d*1);AQ(J),J;An	L,J;B	J,N;Av$63,J;AF(J)(N*1),J;AF	32768(J),J;Aj$16,J;R$32,J;n$-64,J;A	J,(F)(Q*1);AQ(M),J;An	H,J;B	J,H;Av$63,J;AF(J)(H*1),J;AF	32768(J),J;Aj$16,J;R$32,J;n$-64,J;A	J,(F)(G*1)
A	l0+8(FP),J
A	28a,Q;V	a6;a5:C	28(G),M;A$0,(F)(M*1);C	24(G),M;A	L,(F)(M*1);C	16(G),M;B$281474976776192,L;B	L,(F)(M*1);A	H,H;l	F,H;AQ(H),H;C	32(G),M;AI$6,H;A	H,(F)(M*1);R$36,G;A	N,(F)(G*1);a6:C	80(Q),G;q(G)(F*1),G;C	24(J),H;A	G,M;AI$6,G;A	G,(F)(H*1);C	102(Q),G;q(G)(F*1),G;C	36(J),H;AI$6,G;A	G,(F)(H*1);C	96(Q),G;q(F)(G*1),G;R$28,J;s	G,M;AI$6,M;A	M,(F)(J*1);U	E,E;V	a9;a7:A$23,E
A E,r0+16(FP)
c
a8:A$7,E;a9:
A E,r0+16(FP)
c

TEXT ·Fn31169(SB),$56-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	8(G),H;A	J,M;A(F)(M*1),M;A	M,28a;C	32(M),N;C	16(G),Q;A(Q)(F*1),E;A(H)(F*1),H;A(F)(N*1),Q;K	E,E;Y	a0
A	G,l1+12(FP)
B	F,40a;A	N,36a;A	Q,32a;AT	H,E;R$36,E;A$72,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E
A	l1+12(FP),G
B	40a,F
A	l0+8(FP),J
A	28a,M;A	36a,N;A	32a,Q;A	E,H;a0:R$32,H;A	G,G;A(F)(G*1),G;Al$6,H;K	G,G;T	a1;C	12(Q),G;A(F)(G*1),G;R$32,G;Al$6,G;I	G,H;Y	a2;A$23,E
A E,r0+16(FP)
c
a1:I	G,$1;T	a8;C	208(M),G;A(F)(G*1),G;C	204(M),Q;R(F)(Q*1),G;I	G,H;T	a7;a2:C	88(M),G;A(G)(F*1),G;A(F)(N*1),H;C	8(H),N;A(F)(N*1),N;C	32(N),Q;AD$6,Q;C	12(G),L;AZ	Q,(F)(L*1);C	12(H),Q;A(F)(Q*1),Q;C	32(Q),L;AD$6,L;C	14(G),S;AZ	L,(F)(S*1);C	8(M),L;W(F)(L*1),L;AN$0,L;y	a5;C	68(M),H;q(F)(H*1),E;Ag	E,E;T	a3;AD$31,Q;K	N,N;A$2147483647,H;A$-2147483647,N;Ac	N,H;A$2147483647,E;V	a4;a3:B	E,L;Aj$1,L;D	N,S;B	S,X;NEGQ	S;D	Q,Z;B	Z,d;NEGQ	Z;A	Q,H;AD$31,H;K	N,N;BA	S,X;u$16,X;BC	L,X;B	E,S;B	X,E;B	F,X;U	F,F;DIVQ	S;B	E,F;Ak	E;K	N,N;Ac	E,F;K	Q,Q;BA	Z,d;u$16,d;BC	L,d;B	d,E;A	F,N;U	F,F;DIVQ	S;B	X,F;A	H,Q;A	N,H;a4:A	E,24a;C	16(G),N;A	H,(F)(N*1);C	20(G),N;C	72(M),L;l	F,L;C	28(G),S;C	70(M),X;l	F,X;C	24(G),Z;C	74(M),d;l	F,d;C	32(G),J;R$76,M;l	F,M;R$36,G;Ak	E;D	H,H;K	Q,Q;A	24a,Q;z	E,Q;A	Q,(F)(N*1);AQ(L),N;D	Q,Q;An	Q,N;B	N,L;Av$63,N;AF(N)(L*1),N;AF	32768(N),N;Aj$16,N;n$-64,N;A	N,(F)(S*1);AQ(X),N;An	Q,N;B	N,L;Av$63,N;AF(N)(L*1),N;AF	32768(N),N;Aj$16,N;R$63,N;n$-64,N;A	N,(F)(Z*1);AQ(d),N;An	Q,N;B	N,Q;Av$63,N;AF(N)(Q*1),N;AF	32768(N),N;Aj$16,N;R$32,N;n$-64,N;A	N,(F)(J*1);AQ(M),J;An	H,J;B	J,H;Av$63,J;AF(J)(H*1),J;AF	32768(J),J;Aj$16,J;R$32,J;n$-64,J;A	J,(F)(G*1)
A	l0+8(FP),J
A	28a,M;V	a6;a5:C	28(G),L;A$0,(F)(L*1);C	24(G),L;A	Q,(F)(L*1);C	16(G),Q;B$281474976776192,L;B	L,(F)(Q*1);A	H,H;l	F,H;AQ(H),H;C	32(G),Q;AI$6,H;A	H,(F)(Q*1);R$36,G;A	N,(F)(G*1);a6:C	204(M),G;A(F)(G*1),G;C	24(J),H;AI$6,G;A	G,(F)(H*1);C	236(M),G;l	F,G;AQ(G),G;C	36(J),H;AI$6,G;A	G,(F)(H*1);C	208(M),G;A(F)(G*1),G;R$28,J;AI$6,G;Ak	G;A	G,(F)(J*1);U	E,E;V	a9;a7:A$23,E
A E,r0+16(FP)
c
a8:A$7,E;a9:
A E,r0+16(FP)
c

TEXT ·Fn31265(SB),$40-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
A	80(E),N;A	96(E),Q;A	N,L;s	Q,N;I	N,$65536;AO	a0;P Hp0(SB);V	ai;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	32(E),N;C-32(L),Q;A	Q,80(E);C	28(J),Q;A(Q)(N*1),L;C	12(L),S;A(N)(S*1),S;C	24(S),X;A(X)(N*1),X;K	X,X;Y	a3;B	64(E),N;D	X,X;j	N,X;w	ah;B	56(E),N;u$4,X;B(X)(N*1),Z;B	8(X)(N*1),F;B	Ty6(SB),N;j	Z,N;T	ag;A	Q,28a;A	S,24a;B(F),N;A	L,J;A	M,G;A	H,M;P	N
B	m+0(FP),H
I	40(H),$0;T	a6;B	32(H),N;K	E,E;T	a1;A	24a,Q;R$20,Q;l	N,Q;D(Q),Q;B	64(H),L;A	28a,S;A(N)(S*1),J;j	L,Q;w	af;B	56(H),N;u$4,Q;B(Q)(N*1),E;B	8(Q)(N*1),F;B	Ty8(SB),N;j	E,N;T	ae;B(F),N;B	H,E
A	l1+12(FP),G
A	l2+16(FP),M
A	l3+20(FP),H
P	N
B	m+0(FP),N
I	40(N),$0;T	a6;V	a7;a1:I	E,$1;T	a2
A	l1+12(FP),J
C	12(J),M;A(M)(N*1),M;R$12,M;l	N,M;D(M),M;B	64(H),N;j	N,M;w	ad;B	56(H),N;u$4,M;B(M)(N*1),E;B	8(M)(N*1),F;B	Ty7(SB),M;j	E,M;T	ac;B(F),M;B	H,E
A	l2+16(FP),G
P	M
B	m+0(FP),H
I	40(H),$0;T	a6;B	H,N;V	a7;a2:B	H,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
V	a4;a3:C	20(S),Q;A(N)(Q*1),Q;K	Q,Q;Y	a4;B	64(E),N;D	Q,Q;j	N,Q;w	ab;B	56(E),N;u$4,Q;B(Q)(N*1),S;B	8(Q)(N*1),F;B	Ty8(SB),N;j	S,N;T	aa;B(F),N;A	L,J;P	N
B	m+0(FP),N
I	40(N),$0;T	a6;K	E,E;T	a7;B	32(N),Q;B	N,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
B	Q,N;a4:C	24(J),Q;A(Q)(N*1),Q;R$20,Q;A(N)(Q*1),N;K	N,N;T	a5;B	E,N;U	E,E;V	a7;a5:B	64(E),Q;D	N,N;j	Q,N;w	a9;B	56(E),Q;u$4,N;B(N)(Q*1),L;B	8(N)(Q*1),F;B	Ty8(SB),N;j	L,N;T	a8;B(F),N;P	N
B	m+0(FP),N
I	40(N),$0;Y	a7;a6:U	E,E
A E,r0+24(FP)
c
a7:R$32,80(N)
A E,r0+24(FP)
c
a8:B	L,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	S,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	M,J;B	Ty1(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	N,J;B	Ty1(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:B	Z,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:V	ai

TEXT ·Fn31677(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
v l1+16(FP),X0
D l2+24(FP),G
B	32(E),F;A	G,H;A(F)(H*1),N;K	N,N;AK	a6;v	·gcf64_43846a3eddf8cd80(SB),X1;AB	X1,X0;w	a1;C	140(J),N;W(F)(N*1),N;AN$4,N;y	a0;v	·gcf64_43846a3eddf8cd80(SB),X0;V	a4;a0:A$1,(F)(H*1)
c
a1:v	·gcf64_c384763b62073280(SB),X1;AB	X0,X1;w	a3;C	140(J),N;W(F)(N*1),N;AN$4,N;y	a2;v	·gcf64_c384763b62073280(SB),X0;V	a4;a2:A$1,(F)(H*1)
c
a3:B	X0,N;BTRQ$63,N;B$9218868437227405312,Q;j	Q,N;AG	a5;C	140(J),H;W(F)(H*1),N;a4:
A	J,l0+8(FP)
B	F,48a;C	128(J),H;v	X0,(F)(H*1);n$240,N;AH$9,N;C	140(J),H;t	R8B,(F)(H*1);R$4,J;U	G,G;A$120,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
A	l0+8(FP),F
R$124,F;B	48a,H;t$2,(H)(F*1);V	a6;a5:A$1,(F)(H*1)
c
a6:
c

TEXT ·Fn31785(SB),$144-8
O
B m+0(FP),E
B	32(E),F;A	80(E),J;A	J,80a;C-288(J),Q;A	Q,80(E);C-4(J),Q;A	Q,100a;A$0,(F)(Q*1);R$-284,J;A$8905922,G;U	M,M;A	M,H;A	H,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn34401(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a8;A	E,84a;A	80a,J;C-248(J),H;A	H,96a;C-4(J),M;A	M,92a;A	H,J;A	E,G;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn31763(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a8;A	84a,J;B E,(f);A J,8a;P ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),G;A	100a,F;A(F)(G*1),G;K	G,G;AK	a7;A	80(E),J;A	J,76a;R$-16,J;A	J,88a;A	J,80(E);B E,(f);A J,8a;P ·gcasmFwdFn37732(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;B	F,128a;A	88a,H;A	H,H;B(H)(F*1),H;B	H,112a;A	76a,H;C-8(H),M;B(M)(F*1),E;A	H,80(G);A$1000,J;B E,(f);B J,8a;P ·gcasmH326(SB);B 16a,E;B	112a,G;BG$1000,G,G;A	92a,H;A	H,F;B	128a,M;A(F)(M*1),N;l	E,G;K	N,N;AK	a6;Ad	X0,X0;Am	G,X0;v	·gcf64_43846a3eddf8cd80(SB),X1;AB	X1,X0;w	a1;A	80a,J;C-108(J),N;W(M)(N*1),N;AN$4,N;y	a0;v	·gcf64_43846a3eddf8cd80(SB),X0;V	a5;a0:A$1,(M)(F*1);V	a6;a1:v	·gcf64_c384763b62073280(SB),X1;AB	X0,X1;w	a3;A	80a,J;C-108(J),N;W(M)(N*1),N;AN$4,N;y	a2;v	·gcf64_c384763b62073280(SB),X0;V	a5;a2:A$1,(M)(F*1);V	a6;a3:v	X0,104a;B	F,120a
B	m+0(FP),E
B E,(f);v X0,8a;P ·gcasmFwdFn34592(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;K	E,E;Y	a4;B	120a,N;A$1,(F)(N*1);A	92a,H;V	a6;a4:A	80a,J;C-108(J),H;W(H)(F*1),N;B	F,M;v	104a,X0;a5:B	M,128a;C-120(J),F;v	X0,(M)(F*1);n$240,N;AH$9,N;C-108(J),F;t	R8B,(M)(F*1);R$-244,J
B	m+0(FP),E
U	G,G;A$120,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB);A	80a,F;C-124(F),H;B	128a,N;t$2,(N)(H*1);A	92a,H;a6:
B	m+0(FP),E
A	96a,J;A$1,G;A$-80,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn31703(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;A	96a,J;A	92a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn31681(SB);v 16a,X0
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),F;l	·_consts+1584(SB),F;v	X0,(F);A	96a,J;A$1,G;A	92a,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn31686(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a8;B	32(F),G;l	·_consts+1592(SB),G;A	E,(G);B	F,E;a7:A	96a,J;B E,(f);A J,8a;P ·gcasmFwdFn31667(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:
c
a9:A	80a,E;A	E,80(G)
c

TEXT ·Fn31880(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;I	G,J;Y	a0;A	J,H;A(H)(F*1),H;R$-4,H;A	H,H;A(H)(F*1),H;R$4,H;A(F)(H*1),H;A	G,M;A(M)(F*1),M;R$-4,M;A	M,M;A(M)(F*1),M;R$4,M;A(F)(M*1),M;I	M,H;T	ac;a0:C	16(G),H;W(H)(F*1),H;K	H,H;T	a1;A$9844351,H;V	a3;a1:I	H,$1;T	a2;C	31(G),H;V	a3;a2:I	H,$2;T	ab;C	40(G),M;A(M)(F*1),M;R$4,M;A(M)(F*1),M;K	M,M;A$9844351,H;z	M,H;a3:
A	J,l0+8(FP)
A	G,l1+12(FP)
C	16(J),M;W(M)(F*1),M;K	M,M;Y	a5;I	M,$1;Y	a4;I	M,$2;T	ab;C	40(J),M;A(M)(F*1),M;R$4,M;A(M)(F*1),F;K	F,F;A$9844351,M;z	F,M;V	a6;a4:C	31(J),M;V	a6;a5:A$9844351,M;a6:
B	E,m+0(FP)
A	H,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;T	aa
A	l0+8(FP),F
C	52(F),H
B	m+0(FP),E
B	32(E),N;q(N)(H*1),Q;AN$0,Q;y	a7
A	l1+12(FP),G
R$52,G;q(N)(G*1),G;V	ad;a7:
A	l1+12(FP),L
C	52(L),S;q(N)(S*1),S;AN$0,S;y	a8;U	G,G;V	ad;a8:C	56(F),X;A(N)(X*1),X;C	56(L),Z;A(N)(Z*1),Z;AQ	Q,Q;A	Q,d;AD$5,Q;AQ	S,S;A	S,G;AD$5,S;K	d,d;Ac	X,Q;K	G,G;Ac	Z,S;I	S,Q;Y	a9;U	G,G;V	ad;a9:C	64(L),S;A(N)(S*1),S;C	64(F),X;A(N)(X*1),J;q(N)(H*1),H;C(Q)(Q*1),M;C	54(L),N;R$54,F;K$2,G;z	N,S;K$2,H;z	F,J;A	S,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);D 24a,E;K	E,E;AW	DL;W	DL,G;V	ad;aa:U	G,G;V	ad;ab:P Hp0(SB);V	ae;ac:U	G,G;ad:n$1,G;A	G,E
A E,r0+16(FP)
c
ae:V	ae

TEXT ·Fn31946(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;C-16(H),N;A	N,80(E);C	112(J),N;A(N)(F*1),Q;K	Q,Q;Y	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,60a;C	4(G),L;q(L)(F*1),L;AN$0,L;y	a0;C	120(Q),M;q(F)(M*1),F;AN$0,F;y	a2;V	a5;a0:C	120(Q),S;q(S)(F*1),S;AN$0,S;AG	a2;C	8(G),X;A(X)(F*1),X;C	124(Q),Z;A(Z)(F*1),Z;AQ	L,d;A	d,M;AD$5,d;AQ	S,S;A	S,64a;AD$5,S;K	M,M;Ac	X,d;A	64a,X;K	X,X;Ac	Z,S;I	S,d;T	a2
A	G,l1+12(FP)
A	N,68a;C	132(Q),H;A(H)(F*1),H;C	16(G),N;A(N)(F*1),J;C(d)(d*1),M;C	122(Q),F;C	6(G),N;K$2,X;z	F,H;K$2,L;z	N,J;A	H,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);D 24a,E;K	E,E;T	a1
B	m+0(FP),E
A	60a,H;V	a5;a1:
B	m+0(FP),E
B	32(E),F;A	68a,H;A(H)(F*1),Q
A	l1+12(FP),G
a2:C	116(Q),J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn35527(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),F;A	60a,G;C-4(G),H;A$0,(F)(H*1);R$-4,G
A	l0+8(FP),J
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn31908(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
c
a4:B	F,E;A	60a,H;a5:A	H,80(E)
c

TEXT ·Fn32137(SB),$144-8
O
B m+0(FP),E
B	32(E),F;A	80(E),J;A	J,80a;C-304(J),Q;A	Q,80(E);C-4(J),Q;A	Q,100a;A$0,(F)(Q*1);R$-300,J;A$8404109,G;U	M,M;A	M,H;A	H,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn34401(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a8;A	E,84a;A	80a,J;C-264(J),H;A	H,96a;C-4(J),M;A	M,92a;A	H,J;A	E,G;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn32112(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a8;A	84a,J;B E,(f);A J,8a;P ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),G;A	100a,F;A(F)(G*1),G;K	G,G;AK	a7;A	80(E),J;A	J,76a;R$-16,J;A	J,88a;A	J,80(E);B E,(f);A J,8a;P ·gcasmFwdFn37732(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;B	F,128a;A	88a,H;A	H,H;B(H)(F*1),H;B	H,112a;A	76a,H;C-8(H),M;B(M)(F*1),E;A	H,80(G);A$1000,J;B E,(f);B J,8a;P ·gcasmH326(SB);B 16a,E;B	112a,G;BG$1000,G,G;A	92a,H;A	H,F;B	128a,M;A(F)(M*1),N;l	E,G;K	N,N;AK	a6;Ad	X0,X0;Am	G,X0;v	·gcf64_43846a3eddf8cd80(SB),X1;AB	X1,X0;w	a1;A	80a,J;C-124(J),N;W(M)(N*1),N;AN$4,N;y	a0;v	·gcf64_43846a3eddf8cd80(SB),X0;V	a5;a0:A$1,(M)(F*1);V	a6;a1:v	·gcf64_c384763b62073280(SB),X1;AB	X0,X1;w	a3;A	80a,J;C-124(J),N;W(M)(N*1),N;AN$4,N;y	a2;v	·gcf64_c384763b62073280(SB),X0;V	a5;a2:A$1,(M)(F*1);V	a6;a3:v	X0,104a;B	F,120a
B	m+0(FP),E
B E,(f);v X0,8a;P ·gcasmFwdFn34592(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;K	E,E;Y	a4;B	120a,N;A$1,(F)(N*1);A	92a,H;V	a6;a4:A	80a,J;C-124(J),H;W(H)(F*1),N;B	F,M;v	104a,X0;a5:B	M,128a;C-136(J),F;v	X0,(M)(F*1);n$240,N;AH$9,N;C-124(J),F;t	R8B,(M)(F*1);R$-260,J
B	m+0(FP),E
U	G,G;A$120,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB);A	80a,F;C-140(F),H;B	128a,N;t$2,(N)(H*1);A	92a,H;a6:
B	m+0(FP),E
A	96a,J;A$1,G;A$-80,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn31703(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;A	96a,J;A	92a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn31681(SB);v 16a,X0
B	m+0(FP),E
I	40(E),$0;T	a8;B	32(E),F;l	·_consts+1600(SB),F;v	X0,(F);A	96a,J;A$1,G;A	92a,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn31686(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a8;B	32(F),G;l	·_consts+1608(SB),G;A	E,(G);B	F,E;a7:A	96a,J;B E,(f);A J,8a;P ·gcasmFwdFn31667(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:
c
a9:A	80a,E;A	E,80(G)
c

TEXT ·Fn32143(SB),$0-32
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);D	J,F;BG$365,F,H;K	J,J;AP	a0;AF-1(F),N;B	N,Q;Aj$2,N;n$1073741823,N;l	N,H;A	Q,N;Aj$1,N;A$2748779070,Q;An	N,Q;B	Q,N;Aj$39,Q;AF(H)(Q*1),H;AF	1721058(H),H;Aj$37,N;V	a1;a0:A	J,Q;Ak	J;A	J,L;AD$2,J;R$-1721422,J;Ak	J;D	J,J;A	L,L;Aj$1,L;A$2748779070,S;An	L,S;B	S,L;Aj$39,S;AY	S;D	S,S;l	S,J;Aj$37,L;AY	L;AF(H)(J*1),H;AF-365(H),H;D	L,N;A	Q,J;a1:K$3,J;Y	a2;U	F,F;V	a5;a2:B	F,Q;Av$63,F;A$2748779070,L;An	Q,L;B	L,Q;Av$38,L;s	F,L;Af$100,L,L;I	J,L;Y	a3;A$12,F;V	a5;a3:Av$40,Q;s	F,Q;Af$400,Q,F;I	J,F;Y	a4;U	F,F;V	a5;a4:A$12,F;a5:B	32(E),J;R	G,G;C(G)(F*2),G;B	·_consts+1616(SB),F;R	F,G;l	J,G;AQ(G),G;D	M,F;l	H,F;BE	N,F;AF(F)(G*1),E;AF-2440586(E),E
B E,r0+24(FP)
c

TEXT ·Fn32169(SB),$104-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AV	a2;B	32(E),H;C-16(N),M;A	M,80(E);A	G,M;A(M)(H*1),Q;K	Q,Q;AK	a1
B	E,m+0(FP)
A	N,60a;B	M,72a;B	·_consts+1624(SB),Q;A(Q)(H*1),L;I	L,$-1;Y	a0
A	G,l1+12(FP)
B	Q,64a;C	104(J),S;l	H,S;C	105(J),X;l	H,X;AE(S),S;AE(X),X;U	F,F;A$25831284,Z;V	ah;a0:A$24,F;V	a5;a1:U	G,G;V	a4;a2:P Hp0(SB);a3:AR	E,E;V	a3;a4:A	N,80(E);A	G,E
A E,r0+16(FP)
c
a5:I	F,$23;T	a8;C	96(J),Q;A(Q)(H*1),Q;C-4(N),L;A	Q,(H)(L*1);A	J,S;A(S)(H*1),S;R$172,S;l	S,H;D(H),H;B	64(E),S;j	S,H;w	af;B	56(E),S;u$4,H;B(S)(H*1),X;B	8(S)(H*1),F;B	Ty7(SB),H;j	X,H;T	ae
A	J,l0+8(FP)
A	Q,44a;A	L,56a;B(F),H;P	H
B	m+0(FP),H
I	40(H),$0;T	ad;B	32(H),G;B	72a,F;A(F)(G*1),J;K	J,J;AP	a6;B	H,E;A	60a,N;U	G,G;V	a4;a6:D	E,J;AF(J)(J*2),J;B	J,M;u$2,J;AF	17(J),N;B	N,Q;Av$63,N;B$-2912643801112034465,E;B	F,L;An	Q;AF(F)(M*4),F;AF	17(F),F;Av$4,F;BE	N,F;AF(F)(F*8),M;AF(F)(M*2),F;BE	F,J;AF	17(J),F;Ag	F,F;A$12,J;B$-7,M;BA	M,J;A	44a,M;I	M,$5;Az	R8B;W	R8B,N;j	J,F;Az	DL;W	DL,F;K	N,F;T	a7;B	H,E;A	60a,N;A	M,G;V	a4;a7:C	1(M),F;A	60a,J;C-4(J),N;A	N,N;A	F,(G)(N*1);I	M,F;AP	ac;B	H,E;B	L,M;A	J,N;B	G,H
A	l0+8(FP),J
a8:A(H)(M*1),G;K	G,G;AK	ab;C	123(J),G;l	H,G;AE(G),G;K	G,G;Y	a9;C	102(J),F;l	H,F;AE(F),F;K	F,F;A$0,M;Aa	F,M;I	G,M;AP	a9;A$96,G;V	aa;a9:A$12,G;aa:R	J,G;A	G,G;A(H)(G*1),G;V	a4;ab:U	G,G;V	a4;ac:A	56a,F;A(F)(G*1),G;B	H,E;A	J,N;V	a4;ad:U	E,E
A E,r0+16(FP)
c
ae:B	X,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:AA	F;A	36a,Z;R$384,Z
A	l1+12(FP),G
B	72a,M;B	64a,Q;A	N,L;A	60a,N;ah:A	Z,36a;C(F)(F*2),d;AI$7,d;B	E,88a;U	E,E;A	E,32a;U	E,E;A	E,48a;A$24,E;A	E,40a;B	88a,E;V	aj;ai:R$32,Z
A	l1+12(FP),G
A	Q,32a;A	N,48a;A	L,40a;A	60a,N;B	64a,Q;A	M,L;B	72a,M;aj:A	32a,M;AI$5,M;R	d,M;I	L,$31;Az	CL;W	CL,G;C(M)(G*4),M;C	25831280(M),M;A	M,M;A(M)(H*1),M;I	M,$-1;T	ak;U	M,M;V	an;ak:C(Z)(G*4),G;B	E,80a;U	E,E;A	E,28a;B	80a,E;V	am;al:R$4,G;A	60a,N;A	M,28a;A	E,M
B	m+0(FP),E
am:C(J)(M*1),M;C	100(M),M;A	M,M;l	H,M;AE(M),M;K	M,M;Y	ar;A	G,E;A(E)(H*1),E;A	28a,N;I	N,M;Aa	N,M;I	E,$-1;T	al
B	m+0(FP),E
A	60a,N;an:A	N,G;A	48a,N;I	M,N;AK	ao;A	40a,L;V	as;ao:I	L,$32;AO	ap;A	L,52a;V	aq;ap:n$31,L;I	L,$5;AU	AL;W	AL,E;I	X,S;Az	CL;W	CL,G;AH	G,E;K	E,E;A	40a,Q;z	L,Q;A	S,G;A$5,S;z	L,S
B	m+0(FP),E
A	Q,L;A	S,52a;B	64a,Q;A	G,S;A	60a,G;aq:A	52a,Q;I	L,Q;Ah	M,N;V	as;ar:A	N,G;A	40a,L;A	48a,N;as:A	32a,M;AA	M;A	M,Q;AI$5,M;C(M)(d*1),M;C	25831280(M),M;A	M,M;A(M)(H*1),M;I	M,$-1;T	ai;B	64a,M;C(M)(d*1),N;C	384(N),N;A	N,N;A(N)(H*1),N;I	N,$-1;Y	at;I	L,$24;Y	ag;at:
A	l1+12(FP),G
B	72a,M;A	60a,N;A	L,F;V	a5

TEXT ·Fn3220(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	80(E),F;A	F,56a;C-16(F),H;A	H,64a;A	H,80(E);R$-4,F;A	F,68a;A$0,(G)(F*1);U	J,J;B E,(f);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),F
A	l0+8(FP),N
C	28(N),Q;A(Q)(F*1),J;C	24(N),Q;W(F)(Q*1),Q;B	·_consts+240(SB),L;A(L)(F*1),L;A	56a,S;C-12(S),X;A	L,(F)(X*1);A	64a,H;A	H,L;R$-4,S;A	S,(F)(L*1);C	16(N),F;I	Q,$8;A$0,G;Ah	F,G;A$9242667,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;I	E,$-1;Y	a3;B	32(F),G;A	68a,H;A(G)(H*1),H;A(H)(G*1),J;A	J,60a;R$-32,J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),F;A	60a,H;C-24(H),N;A	N,N;A(F)(N*1),N;K	N,N;Y	a1;C-12(H),G;A	G,G;A(G)(F*1),G;I	G,$-1;T	a0
A	l1+12(FP),G
R$8,G;A$2,(F)(G*1);B	E,F;V	a3;a0:
A	l1+12(FP),J
C	8(J),H;A$4,(F)(H*1);A	J,J;D	G,G;B	G,(F)(J*1);B	E,F;V	a3;a1:U	J,J;A$8656298,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:A	56a,E;A	E,80(F)
c

TEXT ·Fn32247(SB),$144-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),H;A	96(E),N;A	H,Q;s	N,H;I	H,$65536;AO	a0;P Hp0(SB);V	ba;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	Q,100a;B	32(E),H;C-32(Q),N;A	N,80(E);A	M,N;B	N,120a;A(N)(H*1),L;K	L,L;AK	ab
A	M,l2+16(FP)
C	240(J),L;A(L)(H*1),S;I	S,G;AK	a1;C	152(J),S;C	157(J),X;l	H,X;C	156(J),Z;l	H,Z;C	158(J),d;l	H,d;A(S)(H*1),S;AE(X),X;AE(Z),Z;AQ(d),d;V	a9;a1:
A	G,l1+12(FP)
A	L,96a;C-1721424(G),F;C-20(Q),G;Ad	X0,X0;Ay	F,X0;v	·gcf64_4010000000000000(SB),X1;Aw	X1,X0;v	·gcf64_4096e00000000000(SB),X1;Ar	X1,X0;A$1461,J;B E,(f);v X0,8a;A J,16a;A G,20a;P ·gcasmFwdFn32142(SB);v 24a,X0;AB	X0,X0;T	a2;JPC	a3;a2:U	F,F;V	a6;a3:v	·gcf64_c1e0000000000000(SB),X1;AB	X0,X1;AG	a4;A$-2147483648,F;V	a6;a4:v	·gcf64_41e0000000000000(SB),X1;AB	X1,X0;AG	a5;A$2147483647,F;V	a6;a5:As	X0,F;a6:A	F,60a;C-1(F),J
B	m+0(FP),E
A$4,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32139(SB);D 16a,E
A	l1+12(FP),F
s	E,F;A	60a,M;Af$-365,M,N;C(N)(F*1),Q;C(F)(N*1),L;C-1721059(L),L;K$3,M;Y	a7;A$25842960,E;V	a8;a7:A$25842928,E;a8:A	E,84a;A	Q,92a;A$1,G;A$2,H;z	H,G;A$60,H;A$59,M;z	M,H
B	m+0(FP),M
B	32(M),M;B	M,128a;C(F)(N*1),F;C-1721058(F),F;A	F,64a;I	L,H;A$0,F;BH	G,F;C(F)(Q*1),G;C(G)(G*2),E;AI$2,E;R$-20652702,E;A$367,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E;A	84a,G;C(G)(E*2),G;A	G,G;B	128a,H;l	H,G;AQ(G),G;A	92a,X;s	G,X;R$-1721058,X
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
B	120a,N;A	100a,Q;A	96a,L;A	60a,S;A	E,Z;A	64a,d
B	m+0(FP),E
a9:C	244(J),F;A(F)(H*1),F;I	F,S;T	aa;A(H)(L*1),L;I	L,G;AK	aa;A	S,72a;A	d,88a;A	X,80a;A	Z,56a;D	S,J;DECQ	J;B	J,112a;A$400,G;B E,(f);B J,8a;B G,16a;P ·gcasmFwdFn32140(SB);B 24a,E;B	E,104a
B	m+0(FP),E
B	112a,J;A$100,G;B E,(f);B J,8a;B G,16a;P ·gcasmFwdFn32140(SB);B 24a,E;B	104a,F;BE	E,F
B	m+0(FP),E
B	32(E),H;A	88a,M;C(F)(M*1),d;C	2(d),d
A	l0+8(FP),J
A	l2+16(FP),M
B	120a,N;A	100a,Q;A	72a,S;A	80a,X;A	56a,Z;aa:C	102(J),L;t$1,(H)(L*1);C	12(J),L;A	Z,(H)(L*1);C	123(J),L;t$1,(H)(L*1);C	96(J),L;A	Z,(H)(L*1);C	24(J),L;A	X,(H)(L*1);C	105(J),L;AZ$257,(H)(L*1);C	28(J),L;A	d,(H)(L*1);C	119(J),L;t$1,(H)(L*1);C	80(J),L;A	S,(H)(L*1);C	100(J),L;AZ$257,(H)(L*1);C	4(J),L;C-1(S),X;Ak	X;C	8(J),Z;K	S,S;Az	R15B;Aa	S,X;W	R15B,S;A	S,(H)(L*1);A	X,(H)(Z*1);ab:C-16(Q),L;A	L,80(E);C	80(J),L;A(H)(L*1),L;C-4(Q),S;A	L,(H)(S*1);B	·_consts+1632(SB),X;A	J,Z;A(H)(Z*1),Z;R$140,Z;l	H,Z;D(Z),Z;B	64(E),d;A(H)(X*1),H;j	d,Z;w	b9;B	56(E),X;u$4,Z;B(X)(Z*1),d;B	8(X)(Z*1),F;B	Ty7(SB),X;j	d,X;T	b8;A	L,76a;A	S,96a;A	H,68a;B(F),H;A	M,G;k$-32;P	H;k$32
B	m+0(FP),H
I	40(H),$0;T	ah;B	32(H),G
A	l0+8(FP),F
C	24(F),J;B	120a,M;A(G)(M*1),N;A(J)(G*1),J;K	N,N;AK	ag;C-32(J),N;C-12(E),Q;I	N,$-32;SETHI	R8B;W	R8B,N;I	Q,$-12;SETCC	R9B;W	R9B,Q;K	N,Q;Y	af;A	68a,N;C	4(N),Q;C	12(N),L;A(L)(G*1),L;AA	E;A(Q)(G*1),Q;I	L,$2;AO	ac;A	76a,S;A	Q,Z;V	aw;ac:A	N,L;A(G)(L*1),L;C(L)(Q*4),S;C-4(S),S;A	S,S;A(S)(G*1),S;I	S,$-2147483391;Y	ad;A	76a,S;A	Q,Z;V	aw;ad:K	Q,Q;AK	ae;A	76a,S;A	Q,Z;V	aw;ae:A	76a,S;U	X,X;V	as;af:A$1,(G)(M*1);A$-1,E;V	ai;ag:A$-1,E;V	ai;ah:
c
ai:B	·_consts+1632(SB),J;A(M)(G*1),N;A(G)(J*1),J;K	N,N;AK	am;C	8(J),N;A(N)(G*1),N;I	E,N;AV	ak;A	E,Q;s	N,E;C	4(J),N;A(N)(G*1),N;I	N,E;AK	aj;A	Q,E;V	ak;aj:A	J,J;A(J)(G*1),J;C(J)(E*4),E;A	E,E;A(E)(G*1),E;K	E,E;T	al;A	Q,E;ak:A$1,(G)(M*1);V	am;al:A	E,J;Al$16,E;I	J,$-2147483391;A$-1,J;Ah	J,E;V	an;am:A	E,Q;A$2147483647,E;an:A(M)(G*1),J;K	J,J;AP	ao;A	100a,N;V	aq;ao:C-1(E),J;Ak	J;A	76a,N;A	N,L;s	E,N;C	1(N),E;A	100a,N;C-4(N),S;A	S,S;A	E,(G)(S*1);K	J,J;SETLT	BL;W	BL,J;I	L,E;Az	AL;W	AL,E;U	E,J;K	J,J;Y	ap;A$1,(G)(M*1);V	aq;ap:C	4(F),E;A	Q,(G)(E*1);C	100(F),E;AZ$257,(G)(E*1);A	96a,E;A(E)(G*1),E;R$8,F;A	E,(G)(F*1);aq:A	N,80(H)
c
ar:R$4,L;A	Z,Q;as:A	L,Z;A(Z)(G*1),Z;K	Z,Z;Y	au;I	S,$-32769;AP	at;I	S,$32767;AK	ax;A	E,d;AI$8,E;AI$16,S;AH	S,E;AH	J,E;I	Z,E;AP	av;A	d,E;A	76a,S;V	au;at:I	Z,$-2147483391;Y	ax;au:AJ	X;A	Q,Z;Ak	Q;I	Q,X;T	ar;V	aw;av:A	76a,S;V	ax;aw:K	Z,Z;AP	ay;A	N,Q;A(G)(Q*1),Q;C(Q)(Z*4),Q;C-4(Q),Q;C	1(Z),L;V	b0;ax:C	8(N),J;A(G)(J*1),E;s	X,E;V	ai;ay:C	8(N),J;A(G)(J*1),E;V	ai;az:R$-4,Q;A	d,S;A	E,L;A	Z,E;b0:A	Q,X;A(X)(G*1),X;K	X,X;T	b1;A	E,Z;A	S,d;V	b3;b1:I	S,$-32769;AP	b2;I	S,$32767;AK	b4;A	E,Z;AI$8,E;A	S,d;AI$16,S;AH	S,E;AH	J,E;I	X,E;AK	b3;V	b7;b2:I	X,$-2147483391;Y	b6;A	E,Z;A	S,d;b3:C-1(L),E;I	E,$1;AS	az;V	b5;b4:A	S,d;V	b7;b5:A	d,S;V	ay;b6:A	S,d;b7:C	8(N),J;A(G)(J*1),J;C(L)(J*1),E;C-2(E),E;V	ai;b8:B	d,E;B	X,J;B	Ty1(SB),G;P	Tsig(SB);b9:P	Tbnd(SB);ba:V	ba

TEXT ·Fn32336(SB),$80-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	80(E),N;A	N,56a;C-64(N),Q;A	Q,60a;A	Q,80(E);R$-60,N;A	N,68a;AZ$2,(F)(N*1);A	Q,N;A$26254004,(F)(N*1);A	G,J;A	M,G;A	Q,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn32064(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),H
A	l3+20(FP),N
A	N,N;A(H)(N*1),N;K	N,N;AK	a3;A	68a,N;q(H)(N*1),Q
A	l0+8(FP),L
A	L,S;A(S)(H*1),J;AQ	Q,M;K$17,Q;Y	a0;A	56a,Q;U	S,S;V	a2;a0:AN$1,M;y	a1;A	56a,Q;C-58(Q),S;V	a2;a1:A	56a,Q;C-48(Q),X;A(X)(H*1),S;a2:C-56(Q),X;A(X)(H*1),Z;A	M,d;AD$5,d;A	J,G;A(G)(H*1),G;R$20,G;l	G,H;D(H),H;B	64(E),G;K	M,M;Ac	Z,d;j	G,H;w	a7;B	56(E),Z;u$4,H;B(Z)(H*1),G;B	8(Z)(H*1),F;B	Ty6(SB),H;j	G,H;T	a6;A	X,64a;B(F),H;A	S,G;A	d,M;k$-32;P	H;k$32
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),F
R$4,F;A	64a,H;A(H)(G*1),H;A	68a,M;l	G,M;AQ(M),M;A	M,N;AD$5,M;K	N,N;Ac	H,M;R	M,(G)(F*1);a3:A	60a,J;B E,(f);A J,8a;P ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
c
a5:A	56a,E;A	E,80(G)
c
a6:B	G,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);AR	E,E

TEXT ·Fn3235(SB),$88-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B l3+24(FP),H
D l4+32(FP),N
B	32(E),F;C	4(J),Q;A	Q,L;A(L)(F*1),S;K	S,S;AK	a1;I	H,$24;AG	a0;A$1,(F)(L*1);A$-1,H;V	a2;a0:
A	J,l0+8(FP)
A	M,J;B	H,G;A	Q,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn31686(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;B	32(F),H
A	l1+12(FP),G
A	l0+8(FP),J
A	l4+32(FP),N
B	H,F;A	E,H
B	m+0(FP),E
V	a2;a1:A$-1,H;a2:C	4(J),M;A(F)(M*1),Q;B	·_consts+248(SB),L;A	Q,(F)(L*1);A(M)(F*1),F;K	F,F;AP	a3;A$8684371,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn3104(SB)
B	m+0(FP),F
I	40(F),$0;T	a6;B	32(F),E
A	l1+12(FP),G
R$8,G;A$2,(E)(G*1)
c
a3:A	H,68a;A	N,J;A$8683834,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;A	68a,F;D	F,F;B	F,72a;K	E,E;T	a4
B	m+0(FP),E
A	l4+32(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;B	72a,H;l$-1900,H
A	l1+12(FP),J
A	l4+32(FP),G
A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),G
I	40(G),$0;T	a6
c
a4:
B	m+0(FP),E
A	l4+32(FP),J
A$8424339,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;K	E,E;T	a5
B	m+0(FP),E
A	l4+32(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;B	72a,H;DECQ	H
A	l1+12(FP),J
A	l4+32(FP),G
A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),G
I	40(G),$0;T	a6
c
a5:
B	m+0(FP),E
A	l4+32(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E
A	l1+12(FP),J
A	l4+32(FP),G
A	E,M;B	72a,H
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
c
a7:
c

TEXT ·Fn32468(SB),$96-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),J;A	J,64a;C-64(J),H;A	H,72a;A	H,80(E);C-8(J),N;B$0,(F)(N*1);C-12(J),N;A	N,84a;A$0,(F)(N*1);C-48(J),N;A	N,80a;t$0,(F)(N*1);C-52(J),N;A$8,(F)(N*1);A	H,N;B$0,(F)(N*1);C-56(J),N;A	N,76a;C-44(J),Q;A	Q,(F)(N*1);A	H,J;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn32463(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a0;A	72a,J
A	l2+16(FP),G
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32458(SB)
B	m+0(FP),E
I	40(E),$0;T	a0
A	l0+8(FP),J
A	72a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32294(SB)
B	m+0(FP),E
I	40(E),$0;T	a0;B	32(E),G;A	84a,F;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),E
I	40(E),$0;T	a0;B	32(E),G;A	64a,F;C-60(F),H;A(H)(G*1),M;K	M,M;AP	a1;A	H,84a;A	76a,N;U	J,J;U	Q,Q;V	a4;a0:
c
a1:A	80a,H;W(G)(H*1),H;K	H,H;Y	a2;A	76a,F;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;T	a0;B	G,E;A	64a,F;a2:A	F,80(E)
c
a3:R$4,J;a4:A(G)(N*1),L;R	J,L;A	L,L;A(G)(L*1),L;K	L,L;Y	a5;A	J,68a;A	Q,60a;A	L,J;B E,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),E
I	40(E),$0;T	a0;B	32(E),G;A	84a,F;A(F)(G*1),M;A	64a,F;A	68a,J;A	84a,H;A	76a,N;A	60a,Q;a5:AA	Q;I	M,Q;AK	a3;V	a1

TEXT ·Fn32484(SB),$144-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
A	80(E),F;A	96(E),H;A	F,Q;s	H,F;I	F,$65536;AO	a0;P Hp0(SB);V	aw;a0:B	32(E),F;C-32(Q),H;A	H,80(E);A	N,H;A(H)(F*1),F;K	F,F;AK	a7
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
A	Q,116a;B	H,128a;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,96a
A	l0+8(FP),G
R$4,G
B	m+0(FP),E
l	32(E),G;A(G),J;B E,(f);A J,8a;P ·gcasmFwdFn32485(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;A	E,J;A	96a,M
A	l4+24(FP),H
B	G,E
A	l1+12(FP),G
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn34270(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),H;B	128a,N;A(N)(H*1),Q;K	Q,Q;AP	a1;A	116a,Q;V	a7;a1:
A	l2+16(FP),G
A	G,Q;A(Q)(H*1),L;R$44,L;l	L,H;D(H),H;B	64(E),L;j	L,H;w	av;B	56(E),L;u$4,H;B(H)(L*1),S;B	8(H)(L*1),F;B	Ty3(SB),J;j	S,J;T	au;B	Q,120a;B(F),H;A	116a,J;R$-24,J;A	J,112a
A	l4+24(FP),M
k$-32;P	H;k$32
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),H;B	128a,N;A(N)(H*1),Q;K	Q,Q;AK	a5;A	112a,Q;A	Q,Q;A(Q)(H*1),Q;K	Q,Q;Y	a3;A	116a,G;C-8(G),L;A(H)(L*1),L;K	L,L;AP	a2;A	Q,60a
A	l2+16(FP),F
C	4(F),M;A(H)(M*1),M;A	M,84a;C	20(M),S;A(S)(H*1),S;A	S,104a;U	J,J;V	ao;a2:U	F,F;V	a8;a3:A	116a,G;C-8(G),Q;A(H)(Q*1),Q;K	Q,Q;AP	a4;C-20(G),F
A	l2+16(FP),M
C	4(M),L;A(F)(H*1),F;A	F,92a;A(H)(L*1),L;A	L,72a;U	J,J;V	ad;a4:U	F,F;V	a8;a5:A	116a,Q;V	a7;a6:
c
a7:A	Q,80(E)
c
a8:K	F,F;T	a9;A$2,(H)(N*1);A	G,Q;V	a7;a9:B	120a,N;A(H)(N*1),N;R$16,N;l	N,H;D(H),H;B	64(E),N;j	N,H;w	ab;B	56(E),N;u$4,H;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty6(SB),J;j	Q,J;T	aa;B(F),H;R$-28,G
A	l2+16(FP),J
A	l4+24(FP),M
k$-32;P	H;k$32
B	m+0(FP),H
I	40(H),$0;T	a6;A	E,88a;B	32(H),G
A	l0+8(FP),F
R$8,F;A(F)(G*1),J;B	H,E;B E,(f);A J,8a;P ·gcasmFwdFn32485(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;B	32(G),F;A	116a,N;R$-28,N;A(N)(F*1),M;A	E,J
A	l4+24(FP),H
B	G,E;A	88a,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn34277(SB)
B	m+0(FP),F
I	40(F),$0;T	a6;B	F,E;A	116a,Q;V	a7;aa:B	Q,E;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:A	116a,G;A	92a,F
A	l2+16(FP),M
B	128a,N;A	72a,L;A	E,Q
B	m+0(FP),E
ad:A	Q,68a;A	J,64a;C(J)(Q*1),S;AD$1,S;A	S,108a;C(F)(S*4),X;A	X,X;A(H)(X*1),X;K	X,X;AV	ae;C	4(L),Z;A(H)(Z*1),H;R	X,H;V	af;ae:C	12(L),Z;n$2147483647,X;R(H)(Z*1),X;A	X,H;af:A$8493277,J;A	H,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;AO	ag;A	64a,J;A	108a,E;V	ah;ag:Y	ai;A	108a,J;AA	J;A	68a,E;ah:I	E,J;AK	ac;B	F,E;A	116a,G;B	128a,N;U	F,F;V	a8;ai:A	72a,E;A	108a,G;aj:A	116a,N;C-16(N),Q;A(Q)(H*1),Q;K	Q,Q;Y	al;C(Q)(G*2),Q;A	Q,Q;q(H)(Q*1),Q;C	32(E),L;A(L)(H*1),L;I	L,Q;AK	ak;C	28(E),S;s	L,Q;R(H)(S*1),Q;ak:AH$1610612736,Q;V	am;al:C-12(N),L;A(L)(H*1),L;C(L)(G*4),L;A	L,L;A(H)(L*1),Q;am:
A	l2+16(FP),J
C	12(J),L;A	Q,(H)(L*1);B	F,E;A	N,G;B	128a,N;A$1,F;V	a8;an:B	H,E;A	116a,G;B	128a,N;A	60a,Q;A	104a,S;A	F,L;B	M,H
A	l2+16(FP),F
A	84a,M;ao:A	L,80a;A	J,76a;C(J)(L*1),X;A	X,100a;n$-2,X;R	Q,X;A	X,X;q(H)(X*1),X;I	S,X;AP	ap;C	4(M),d;A(H)(d*1),H;R	X,H;V	aq;ap:C	12(M),d;A(H)(d*1),d;C(X)(d*1),H;s	S,H;aq:A$8493277,J;A	H,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E;A	100a,F;AD$1,F
B	m+0(FP),H
B	32(H),M;K	E,E;AO	ar;A	76a,J;V	as;ar:Y	at;C	1(F),J;A	80a,F;as:I	F,J;AK	an;B	H,E;A	116a,G;B	128a,N;U	F,F;B	M,H;V	a8;at:B	M,H;A	84a,E;A	F,G
B	m+0(FP),F
V	aj;au:B	S,E;B	Ty1(SB),G;P	Tsig(SB);av:P	Tbnd(SB);aw:V	aw

TEXT ·Fn32728(SB),$72-12
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	J,F;A(F)(G*1),H;K	H,H;AP	a0
A	J,l0+8(FP)
B	F,56a;U	M,M;V	a3;a0:C	12(J),F;W(G)(F*1),F;K	F,F;Y	a1;C	4(J),F;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;T	a2;a1:
c
a2:
c
a3:C	4(J),N;A(G)(N*1),N;C(N)(M*4),N;A	N,N;A(G)(N*1),N;K	N,N;Y	a6;A	M,44a;A	N,48a;C	60(N),F;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),G;A	48a,J;C	12(J),F;A(F)(G*1),H;K	H,H;AP	a4;A	F,52a;U	M,M;U	N,N;V	a8;a4:C	24(J),F;W(F)(G*1),F;K	F,F;Y	a5;C	16(J),F;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;A	48a,J;a5:B E,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),G;B	56a,F;A(F)(G*1),H
A	l0+8(FP),J
A	44a,M;a6:AA	M;I	H,M;AK	a3;V	a0;a7:R$4,M;a8:C	16(J),Q;A(G)(Q*1),Q;R	M,Q;A	Q,Q;A(G)(Q*1),Q;K	Q,Q;Y	a9;A	M,40a;A	N,36a;A	Q,J;B E,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),G;A	52a,F;A(F)(G*1),H;A	48a,J;A	40a,M;A	36a,N;a9:AA	N;I	H,N;AK	a7;V	a4

TEXT ·Fn32899(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	20(G),H;A(H)(F*1),H;C	20(J),M;A	H,(F)(M*1);C	12(G),H;B(H)(F*1),H;C	12(J),M;B	H,(F)(M*1);R$24,J;R$24,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32293(SB)
A	l0+8(FP),J
R$36,J
A	l1+12(FP),G
R$36,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32293(SB)
B	m+0(FP),E
B	32(E),F;B	F,56a
A	l0+8(FP),J
R$48,J
A	l1+12(FP),G
R$48,G;A$69,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
A	l0+8(FP),J
C	120(J),F
A	l1+12(FP),G
C	120(G),H;A	H,H;B	56a,M;A(H)(M*1),H;A	F,F;A	H,(M)(F*1);C-1(H),F;I	F,$1;AS	a0;C	124(G),F;A(F)(M*1),H;C	124(J),N;A	H,(M)(N*1);A$0,(M)(F*1);a0:C	136(G),F;B(F)(M*1),F;C	136(J),H;B	F,(M)(H*1);C	128(G),F;B(F)(M*1),F;C	128(J),H;B	F,(M)(H*1);R$144,J;R$144,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32605(SB)
A	l0+8(FP),J
R$156,J
A	l1+12(FP),G
R$156,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32722(SB)
A	l0+8(FP),J
R$168,J
A	l1+12(FP),G
R$168,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32722(SB)
B	m+0(FP),E
B	32(E),F
A	l1+12(FP),G
C	188(G),H;A(H)(F*1),H
A	l0+8(FP),J
C	188(J),M;A	H,(F)(M*1);C	180(G),H;B(H)(F*1),H;C	180(J),M;B	H,(F)(M*1);R$192,J;R$192,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn34403(SB)
B	m+0(FP),E
B	32(E),F
A	l1+12(FP),G
C	252(G),H;A(H)(F*1),H
A	l0+8(FP),J
C	252(J),M;A	H,(F)(M*1);C	244(G),H;B(H)(F*1),H;C	244(J),M;B	H,(F)(M*1);R$256,J;R$256,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32293(SB)
A	l0+8(FP),J
R$268,J
A	l1+12(FP),G
R$268,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32293(SB)
B	m+0(FP),E
B	32(E),F;B	F,56a
A	l0+8(FP),J
R$280,J
A	l1+12(FP),G
R$280,G;A$69,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
A	l0+8(FP),J
C	352(J),F
A	l1+12(FP),G
C	352(G),H;A	H,H;B	56a,M;A(H)(M*1),H;A	F,F;A	H,(M)(F*1);C-1(H),F;I	F,$1;AS	a1;C	356(J),F;C	356(G),H;A(H)(M*1),N;A	N,(M)(F*1);A$0,(M)(H*1);a1:C	368(G),F;B(F)(M*1),F;C	368(J),H;B	F,(M)(H*1);C	360(G),F;B(F)(M*1),F;C	360(J),H;B	F,(M)(H*1);R$376,J;R$376,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32605(SB)
A	l0+8(FP),J
R$388,J
A	l1+12(FP),G
R$388,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32722(SB)
A	l0+8(FP),J
R$400,J
A	l1+12(FP),G
R$400,G
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn32722(SB)
B	m+0(FP),E
B	32(E),F
A	l1+12(FP),G
C	420(G),H;A(H)(F*1),H
A	l0+8(FP),J
C	420(J),M;A	H,(F)(M*1);C	412(G),H;B(H)(F*1),H;C	412(J),M;B	H,(F)(M*1);R$424,J;R$424,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn34403(SB)
B	m+0(FP),E
B	32(E),F
A	l1+12(FP),H
C	480(H),M;A(M)(F*1),M
A	l0+8(FP),N
C	480(N),Q;A	M,(F)(Q*1);C	472(H),M;B(M)(F*1),M;C	472(N),Q;B	M,(F)(Q*1);C	484(N),M;A	M,M;A$25897020,(F)(M*1);C	488(N),M;A	M,M;t$0,(F)(M*1);C	488(H),Q;A	Q,Q;W(Q)(F*1),L;K	L,L;Y	a4;I	L,$1;Y	a3;I	L,$2;Y	a2;P Hp0(SB);V	a8;a2:t$2,(F)(M*1);C	512(H),G;A(G)(F*1),G;C	512(N),M;A	G,(F)(M*1);t$0,(F)(Q*1);C	497(H),G;A(G)(F*1),G;C	497(N),M;A	G,(F)(M*1);C	489(H),G;B(G)(F*1),G;C	489(N),M;B	G,(F)(M*1);C	505(H),G;q(F)(G*1),G;C	505(N),M;AZ	G,(F)(M*1);C	501(H),G;A(G)(F*1),G;C	501(N),M;A	G,(F)(M*1);C	507(H),G;A(G)(F*1),G;C	507(N),M;A	G,(F)(M*1);V	a4;a3:C	512(H),G;B(G)(F*1),G;C	512(N),L;B	G,(F)(L*1);C	504(H),G;B(G)(F*1),G;C	504(N),L;B	G,(F)(L*1);C	496(H),G;B(G)(F*1),G;C	496(N),L;B	G,(F)(L*1);B(Q)(F*1),G;B	G,(F)(M*1);a4:C	520(H),G;C	520(N),H;A$0,(F)(H*1);A(G)(F*1),M;A$0,(F)(G*1);A(H)(F*1),J;A	M,(F)(H*1);K	J,J;Y	a7;A	J,52a;C	1488(J),G;W(G)(F*1),G;K	G,G;Y	a5;C	1480(J),G;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A	52a,J;a5:R$1016,J;B E,(f);A J,8a;P ·gcasmFwdFn32446(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a6;A	52a,J;R$948,J;B E,(f);A J,8a;P ·gcasmFwdFn34827(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a6;A	52a,J;R$472,J;B E,(f);A J,8a;P ·gcasmFwdFn32446(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a6;A	52a,J;R$8,J;B E,(f);A J,8a;P ·gcasmFwdFn32446(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a6;A	52a,J;B E,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
c
a7:
c
a8:V	a8

TEXT ·Fn32950(SB),$72-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	80(E),H;A	H,44a;C-16(H),N;A	N,80(E);C-4(H),N;A	N,52a;A	M,(F)(N*1);I	M,$12;AG	a4
A	G,l1+12(FP)
A	M,l2+16(FP)
B	F,56a;K	M,M;AV	a0;A	M,E;A$12,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E;V	a1;a0:C	1(M),E;A$12,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E;AJ	E;a1:A	44a,G;I	G,$4;Y	a2;C-4(G),F;A	F,F;C(E)(E*2),J;AI$2,J
A	l2+16(FP),H
s	J,H;B	56a,J;A	H,(J)(F*1);V	a3;a2:B	56a,J;a3:
A	l1+12(FP),F
R	E,F
B	m+0(FP),E
A	G,H;A	52a,N;A	F,G;B	J,F;a4:B	·_consts+1640(SB),J;W(F)(J*1),J;K	J,J;A$0,J;A$1502,M;z	M,J;I	G,J;AV	a9;A	G,48a;B E,(f);P ·gcasmFwdFn32948(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a7;A	E,J;B	G,E;A	48a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn35425(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),G;K	E,E;Y	a5;A	52a,J;A(J)(G*1),J;R$25867244,J;A	44a,H;B	F,Q;B	G,L;V	ad;a5:B	·_consts+1640(SB),J;W(G)(J*1),J;K	J,J;A$0,J;A$1502,H;z	H,J;A	48a,H;I	H,J;AK	a6;B	F,E;A	52a,N;B	G,F;A	H,G;A	44a,H;V	a9;a6:B	F,E;B E,(f);P ·gcasmFwdFn32948(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a7;A	48a,F;AJ	F;A	E,J;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn35425(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+24(FP)
c
a8:B	32(F),G;K	E,E;T	ac;B	F,E;A	44a,H;A	52a,N;B	G,F;A	48a,G;a9:D	G,G;AF(G)(G*4),G;AF(G)(G*4),J;AF(G)(G*4),G;AF	11(G),G;B	G,M;Av$63,G;B	E,Q;B$8943875914525843208,E;B	F,L;An	M;Av$4,F;BE	G,F;B	F,G;u$2,F;AF(G)(F*8),G;BE	G,J;AF	11(J),G;A(L)(N*1),F;j	G,$7;AP	aa;A$25867244,E;V	ab;aa:A$25867232,E;ab:C(E)(F*1),J;V	ad;ac:A	52a,H;A(H)(G*1),J;R$25867232,J;A	44a,H;B	F,Q;B	G,L;ad:A	J,G;l	L,G;AE(G),E;A	H,80(Q)
A E,r0+24(FP)
c

TEXT ·Fn32955(SB),$144-8
O
B m+0(FP),E
B	32(E),F;A	80(E),J;A	J,80a;C-288(J),Q;A	Q,80(E);C-4(J),Q;A	Q,100a;A$0,(F)(Q*1);R$-276,J;A$8766375,G;U	M,M;A	M,H;A	H,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn34401(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a9;A	E,84a;A	E,J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn33573(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a9;A	80a,J;C-240(J),F;C-4(J),H;A	H,96a;A	F,J;A	84a,M;A	E,F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn31666(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a9;A	E,92a;B	32(F),G;A	E,H;A$25866612,(G)(H*1);B	F,E;A	84a,J;B E,(f);A J,8a;P ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),G;A	100a,F;A(F)(G*1),G;K	G,G;AK	a8;A	80(E),J;A	J,76a;R$-16,J;A	J,88a;A	J,80(E);B E,(f);A J,8a;P ·gcasmFwdFn37732(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;B	F,128a;A	88a,H;A	H,H;B(H)(F*1),H;B	H,112a;A	76a,H;C-8(H),M;B(M)(F*1),E;A	H,80(G);A$1000,J;B E,(f);B J,8a;P ·gcasmH326(SB);B 16a,E;B	112a,G;BG$1000,G,G;A	96a,H;A	H,F;B	128a,M;A(F)(M*1),N;l	E,G;K	N,N;AK	a6;Ad	X0,X0;Am	G,X0;v	·gcf64_43846a3eddf8cd80(SB),X1;AB	X1,X0;w	a1;A	92a,J;C	140(J),N;W(M)(N*1),N;AN$4,N;y	a0;v	·gcf64_43846a3eddf8cd80(SB),X0;V	a5;a0:A$1,(M)(F*1);V	a7;a1:v	·gcf64_c384763b62073280(SB),X1;AB	X0,X1;w	a3;A	92a,J;C	140(J),N;W(M)(N*1),N;AN$4,N;y	a2;v	·gcf64_c384763b62073280(SB),X0;V	a5;a2:A$1,(M)(F*1);V	a7;a3:v	X0,104a;B	F,120a
B	m+0(FP),E
B E,(f);v X0,8a;P ·gcasmFwdFn34592(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;K	E,E;Y	a4;B	120a,N;A$1,(F)(N*1);A	92a,J;A	96a,H;V	a7;a4:A	92a,J;C	140(J),H;W(H)(F*1),N;B	F,M;v	104a,X0;a5:B	M,128a;C	128(J),F;v	X0,(M)(F*1);n$240,N;AH$9,N;C	140(J),F;t	R8B,(M)(F*1);R$4,J
B	m+0(FP),E
U	G,G;A$120,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB);A	92a,J;C	124(J),F;B	128a,H;t$2,(H)(F*1);A	96a,H;V	a7;a6:A	92a,J;a7:
B	m+0(FP),E
A$1,G;A$-80,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn31703(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;A	92a,J;A	96a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn31681(SB);v 16a,X0
B	m+0(FP),E
I	40(E),$0;T	a9;B	32(E),F;l	·_consts+1648(SB),F;v	X0,(F);A	92a,J;A$1,G;A	96a,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn31686(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a9;B	32(F),G;l	·_consts+1656(SB),G;A	E,(G);B	F,E;a8:A	92a,J;B E,(f);A J,8a;P ·gcasmFwdFn31667(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:
c
aa:A	80a,E;A	E,80(G)
c

TEXT ·Fn32970(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
v l1+16(FP),X0
B	32(E),G;C	120(J),F;W(G)(F*1),F;K	F,F;T	ao;B	X0,F;B	F,H;BTRQ$63,F;B$9218868437227405312,M;j	M,F;y	a0;C	100(J),F;A(F)(G*1),F;K	F,F;T	am;C	104(J),F;A(G)(F*1),F;R$176,F;A(F)(G*1),E
A E,r0+24(FP)
c
a0:Ad	X1,X1;AB	X0,X1;w	a1;C	80(J),F;A(F)(G*1),F;K	F,F;T	am;BTCQ$63,H;B	H,X0;a1:B	X0,F;BTRQ$63,F;B	F,X1;v	·gcf64_7ff0000000000000(SB),X2;AB	X2,X1;T	a2;JPS	a2;C	96(J),F;A(F)(G*1),F;K	F,F;T	am;C	104(J),F;A(G)(F*1),F;R$172,F;A(F)(G*1),E
A E,r0+24(FP)
c
a2:
B	E,m+0(FP)
A	J,l0+8(FP)
W	Sse41(SB),F;K	F,F;Y	a3;ROUNDSD$1,X0,X1;V	a4;a3:B	G,80a;v	X0,72a;v X0,(f);P ·gcasmMathFloor(SB);v 8a,X0
B	m+0(FP),E
B	80a,G
A	l0+8(FP),J
MOVUPS	X0,X1;v	72a,X0;a4:AB	X0,X1;T	a5;JPC	a7;a5:v	·gcf64_3ff0000000000000(SB),X1;AB	X0,X1;w	a6;C	88(J),F;A(F)(G*1),F;K	F,F;T	am;a6:C	84(J),F;A(F)(G*1),F;K	F,F;T	am;a7:C	92(J),F;A(F)(G*1),G;K	G,G;Y	a8;A	G,F;V	am;a8:v	·gcf64_3fe0000000000000(SB),X1;Ar	X1,X0;v	X0,56a;B E,(f);v X0,8a;P ·gcasmFwdFn34592(SB);D 16a,E;K	E,E;Y	a9;U	H,H;V	al;a9:v	·gcf64_c350000000000000(SB),X1;v	56a,X2;AB	X2,X1;w	aa;v	·gcf64_c350000000000000(SB),X2;V	ab;aa:v	·gcf64_4350000000000000(SB),X1;AB	X1,X2;w	ab;v	·gcf64_4350000000000000(SB),X2;ab:Ad	X1,X1;AB	X2,X1;w	ac;B	X2,F;BTCQ$63,F;B	F,X3;W	Sse41(SB),F;K	F,F;V	ad;ac:W	Sse41(SB),F;K	F,F;MOVUPS	X2,X3;ad:Y	ae;ROUNDSD$1,X3,X0;V	af;ae:v	X2,64a;MOVUPS	X3,X0;v X0,(f);P ·gcasmMathFloor(SB);v 8a,X0;Ad	X1,X1;v	64a,X2;af:AB	X0,X0;T	ag;JPC	ah;ag:U	F,F;V	ak;ah:v	·gcf64_c3e0000000000000(SB),X3;AB	X0,X3;AG	ai;B$-9223372036854775808,F;V	ak;ai:v	·gcf64_43e0000000000000(SB),X3;AB	X3,X0;AG	aj;B$9223372036854775807,F;V	ak;aj:At	X0,F;ak:B	F,H;NEGQ	F;AB	X2,X1;CMOVQHI	F,H;al:
B	m+0(FP),E
A	l0+8(FP),J
B	H,G;B E,(f);A J,8a;B G,16a;P ·gcasmFwdFn32967(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	an;A	E,F;am:A	F,E
A E,r0+24(FP)
c
an:U	E,E
A E,r0+24(FP)
c
ao:B E,(f);A J,8a;v X0,16a;P ·gcasmFwdFn32968(SB);D 24a,E
A E,r0+24(FP)
c

TEXT ·Fn3306(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	96(E),H;A	F,M;s	H,F;I	F,$65536;AO	a0;P Hp0(SB);V	a6;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,68a;B	32(E),G;C-16(M),F;A	F,60a;A	F,80(E);C-4(M),F;A	F,64a;A$0,(G)(F*1);U	J,J;B E,(f);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),F
A	l0+8(FP),N
C	28(N),Q;A(Q)(F*1),J;C	24(N),Q;W(F)(Q*1),Q;B	·_consts+256(SB),L;A(L)(F*1),L;A	68a,S;C-12(S),X;A	L,(F)(X*1);A	60a,H;A	H,L;R$-4,S;A	S,(F)(L*1);C	16(N),F;I	Q,$8;A$0,G;Ah	F,G;A$9242667,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;I	E,$-1;Y	a3;B	32(F),G;A	64a,H;A(G)(H*1),H;A(H)(G*1),J;A	J,56a;R$-16,J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),H;A	56a,N;R$-8,N;A	N,N;A(N)(H*1),J;K	J,J;Y	a1;A	J,M;A(M)(H*1),M;R$36,M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a5;B	56(E),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;j	N,H;T	a4;B(F),G;k$-32;P	G;k$32
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),F
A	l1+12(FP),J
R$8,J;K	E,E;A$2,E;A$3,H;z	H,E;A	E,(F)(J*1);B	G,F;V	a3;a1:U	J,J;A$8927173,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:A	68a,E;A	E,80(F)
c
a4:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a5:P	Tbnd(SB);a6:V	a6

TEXT ·Fn33174(SB),$72-12
O
B m+0(FP),E
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	a9;a0:
B	E,m+0(FP)
B	32(E),H;C-32(N),M;A	M,80(E);B	·_consts+1664(SB),M;A(H)(M*1),J;K	J,J;Y	a1;A	J,M;A(M)(H*1),M;R$4,M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a8;B	56(E),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;j	N,H;T	a7;B(F),G;k$-24;P	G;k$24
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),H;B	·_consts+1664(SB),G;A$0,(H)(G*1);a1:B	·_consts+1672(SB),G;A$0,(H)(G*1);B	·_consts+1680(SB),G;A(H)(G*1),J;K	J,J;Y	a2;C-4(J),G;A	G,F;A(H)(F*1),F;K	F,F;Y	a3;A	J,60a;A	G,52a;C(F)(F*8),F;C(J)(F*4),F;C-36(F),F;V	a6;a2:B	·_consts+1688(SB),G;A$0,(H)(G*1);B	·_consts+1696(SB),G;A$0,(H)(G*1);R$32,80(E);A$1,E
A E,r0+8(FP)
c
a3:A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),H;B	·_consts+1680(SB),F;A$0,(H)(F*1);B	G,E;V	a2;a4:U	E,E
A E,r0+8(FP)
c
a5:A	56a,H;R$-36,H;B	G,E;A	H,F;a6:A	F,56a;A	F,J;B E,(f);A J,8a;P ·gcasmFwdFn34397(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;A	60a,F;I	E,F;T	a5;B	G,E;A	52a,G;V	a3;a7:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:V	a9

TEXT ·Fn33291(SB),$56-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
A	80(E),N;A	96(E),Q;A	N,L;s	Q,N;I	N,$65536;AO	a0;P Hp0(SB);V	ai;a0:B	32(E),N;C-32(L),Q;A	Q,80(E);A	J,Q;A(Q)(N*1),Q;R$132,Q;l	Q,N;D(N),N;B	64(E),Q;j	Q,N;w	ah;B	56(E),Q;u$4,N;B(Q)(N*1),L;B	8(Q)(N*1),F;B	Ty6(SB),N;j	L,N;T	ag
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B(F),N;A$1,G;A	H,M;k$-24;P	N;k$24
B	m+0(FP),H
I	40(H),$0;T	ad
A	l1+12(FP),F
K	F,F;T	af;I	E,$256;Y	af;B	32(H),F
A	l2+16(FP),J
C	8(J),N;A(N)(F*1),N;C	4(J),Q;l	F,Q;AQ(Q),Q;A	Q,L;AD$5,Q;K	L,L;Ac	N,Q;K	Q,Q;AP	af;T	a1;A$65535,S;V	a3;a1:C	16(J),N;A(N)(F*1),N;AN$1,L;y	a2;C	6(J),N;a2:A	N,L;q(L)(F*1),L;A	L,S;n$63488,L;I	L,$55296;T	a3;AN$10,S;AG	a3;I	Q,$1;Y	a3;R$2,N;A	N,N;q(N)(F*1),N;A	N,Q;n$64512,N;I	N,$56320;T	a3;AI$10,S;C(S)(Q*1),N;C-56613888(N),N;V	a4;a3:A	S,N;a4:I	N,$55295;AS	a5;A	N,Q;AD$4,N;n$268435454,N;B	·_consts+1712(SB),L;R	L,N;q(N)(F*1),N;n$31,Q;C(Q)(N*4),N;V	aa;a5:I	N,$65535;AS	a8;I	N,$56320;y	a6;A$640,G;V	a7;a6:U	G,G;a7:A	N,Q;AD$4,N;n$268435454,N;C(G)(N*1),L;B	·_consts+1712(SB),S;R	S,L;q(L)(F*1),L;n$31,Q;C(Q)(L*4),N;V	aa;a8:I	N,$1114111;w	a9;A$4756,N;V	aa;a9:A	N,Q;AD$10,N;n$4194302,N;B	·_consts+1704(SB),L;R	N,L;q(L)(F*1),L;A	Q,S;AD$4,Q;n$126,Q;C(Q)(L*2),Q;B	·_consts+1712(SB),L;R	L,Q;q(Q)(F*1),Q;n$31,S;C(S)(Q*4),N;aa:B	·_consts+1712(SB),Q;C(Q)(N*2),N;A	N,N;q(N)(F*1),N;n$31,N;I	N,$2;T	af
A	l3+20(FP),N
A	N,N;A(F)(N*1),N;K	N,N;AK	af
A	l0+8(FP),M
C	264(M),N;A(N)(F*1),G;K	G,G;Y	af;I	E,$258;Y	ac;I	E,$259;T	ab;C	261(M),N;W(N)(F*1),F;K	F,F;T	ac;V	af;ab:I	E,$260;T	af;C	262(M),N;W(N)(F*1),F;K	F,F;Y	af;ac:s$-128,M;B	H,E;A$768,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35582(SB)
B	m+0(FP),F
I	40(F),$0;Y	ae;ad:
c
ae:B	F,H;af:R$32,80(H)
c
ag:B	L,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:AR	E,E;V	ai

TEXT ·Fn33356(SB),$56-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),N;A	96(E),Q;A	N,L;s	Q,N;B	32(E),Q;I	N,$65536;AO	a0;P Hp0(SB);V	a8;a0:C-32(L),N;A	N,80(E);K	G,G;Y	a4;K	M,M;AP	a4;C	16(J),N;A(N)(Q*1),L;K	L,L;AP	a1;A	L,S;s	M,L;K	L,L;A$0,X;Aa	L,X;A	X,(Q)(N*1);AO	a4;R	S,G;Ak	L;V	a2;a1:A	M,L;a2:C	12(J),N;A(N)(Q*1),H;C(H)(L*1),S;A	S,(Q)(N*1);C	4(J),N;A(N)(Q*1),N;R	H,N;I	G,N;Y	a4
B	E,m+0(FP)
C	8(J),S;A(S)(Q*1),S;s	H,S;I	L,S;AK	a3;K	L,L;Y	a4;A	N,J;A	L,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),E
V	a4;a3:A	J,N;A(N)(Q*1),N;R$20,N;l	Q,N;D(N),N;B	64(E),Q;j	Q,N;w	a7;B	56(E),Q;u$4,N;B(Q)(N*1),S;B	8(Q)(N*1),F;B	Ty5(SB),N;j	S,N;T	a6;B(F),N;A	L,M;k$-24;P	N;k$24
B	m+0(FP),N
I	40(N),$0;T	a5;B	N,E;a4:R$32,80(E)
c
a5:
c
a6:B	S,E;B	N,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:V	a8

TEXT ·Fn33579(SB),$72-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	80(E),N;C-16(N),Q;A	Q,80(E);A	G,Q;t$0,(F)(Q*1);A	H,L;A(L)(F*1),S;K	S,S;AK	a7
A	M,l2+16(FP)
A	H,l3+20(FP)
B	Q,56a;C	8(J),S;A(S)(F*1),S;C	4(J),X;AF(F)(X*1),Z;AQ(Z),Z;A	Z,d;AD$5,Z;q(F)(X*1),X;K	d,d;Ac	S,Z;AN$0,X;AG	a6;AQ	X,X;K	X,X;AV	a0;A	X,S;AD$5,S;a0:K	S,S;AP	a1;U	d,d;V	a2;a1:A	S,d;a2:s	d,S;C	16(J),H;A(H)(F*1),H;I	Z,S;Ac	Z,S;K	Z,Z;A$0,Z;BH	S,Z;I	Z,$11;SETLT	R11B;Az	R9B;A$11,M;Ac	Z,M;W	R11B,S;W	R9B,Q;s	S,Q;K	M,M;AP	a5;AN$1,X;y	a3;C	6(J),H;a3:C(H)(d*2),H;I	H,$25885264;Y	a4;AA	M;A$25885264,S;V	ax;a4:
A	l3+20(FP),H
A	l2+16(FP),M
A	Q,S;B	56a,Q;V	a9;a5:
A	l3+20(FP),H
A	l2+16(FP),M
A	Q,S;B	56a,Q;V	a9;a6:A$255,S;V	a9;a7:U	G,G;a8:A	N,80(E);A	G,E
A E,r0+24(FP)
c
a9:C-8(N),X;A$25885264,(F)(X*1);AE	R11B,S;K	S,S;Y	ab
B	E,m+0(FP)
A	G,l1+12(FP)
A	N,44a;B	L,48a;C-4(N),H;A$0,(F)(H*1);C-4(N),G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn33585(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	ac;B	32(F),G;K	E,E;Y	aa;U	J,J;V	ae;aa:B	F,E;A	44a,N;B	48a,L;B	G,F;ab:A$1,(F)(L*1);U	G,G;V	a8;ac:U	E,E
A E,r0+24(FP)
c
ad:R$2,J;ae:C(E)(J*1),H;A	H,H;q(G)(H*1),H;K	H,H;T	ad;Al$1,J
A	l2+16(FP),H
I	H,J;A	H,M;Aa	J,H;K	H,H;AP	ak;AN$0,H;y	ah;A	E,N;q(N)(G*1),N;I	N,$127;AS	af;A	N,Q;AD$3,N;n$8188,N;B	·_consts+1744(SB),L;R	L,N;A(N)(G*1),N;D	Q,L;AN	L,N;AG	ag;af:U	Q,Q;ag:B	56a,N;t	R9B,(G)(N*1);R$2,E
A	l1+12(FP),N
C	1(N),Q;C-1(H),L;V	ai;ah:
A	l1+12(FP),N
A	H,L;A	N,Q;ai:I	H,$1;Y	aj;C	2(L),H;V	ar;aj:I	M,J;V	al;ak:I	M,J
A	l1+12(FP),N
al:AO	am;B	48a,H;A$15,(G)(H*1);B	F,E;A	44a,N;A	J,G;V	a8;am:
A	l3+20(FP),H
K	H,H;Y	ap;K	J,J;AV	ap;B	48a,H;A(H)(G*1),Q;K	Q,Q;AK	ap;I	M,J;AP	an;C(J)(N*1),M;A	M,M;t$0,(G)(M*1);A(H)(G*1),M;I	M,$-124;T	ap;U	E,E;V	ao;an:A$-124,E;ao:A	E,(G)(H*1);ap:B	F,E;A	44a,N;A	J,G;V	a8;aq:R$4,E;R$2,Q;ar:A	E,L;q(L)(G*1),L;I	L,$127;AS	as;A	L,S;AD$3,L;n$8188,L;B	·_consts+1744(SB),X;R	X,L;A(L)(G*1),L;D	S,X;AN	X,L;AG	at;as:U	S,S;at:A	Q,L;t	R11B,(G)(L*1);C	2(E),L;A	L,L;q(L)(G*1),L;I	L,$127;AS	au;A	L,S;AD$3,L;n$8188,L;B	·_consts+1744(SB),X;R	X,L;A(L)(G*1),L;D	S,X;AN	X,L;AG	av;au:U	S,S;av:C	1(Q),L;A	L,L;t	R11B,(G)(L*1);R$-2,H;I	H,$2;AK	aq;I	M,J;V	al;aw:R$2,H;R$2,S;ax:A	H,X;q(X)(F*1),X;A	S,Z;q(Z)(F*1),Z;I	Z,X;T	ay;AJ	M;I	M,$1;AK	aw
A	l3+20(FP),H
A	l2+16(FP),M
A	Q,S;B	56a,Q;V	a9;ay:s	Z,X;AD$15,X;AH$1,X
A	l3+20(FP),H
A	l2+16(FP),M
B	56a,Q;A	X,S;V	a9

TEXT ·Fn33776(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);I	G,J;Y	ac;B	32(E),F;A	J,H;A(H)(F*1),H;R$-4,H;A	H,H;A(H)(F*1),H;R$4,H;A(H)(F*1),H;A	G,N;A(N)(F*1),N;R$-4,N;A	N,N;A(N)(F*1),N;R$4,N;A(N)(F*1),N;I	N,H;T	ab;C	8(J),H;q(H)(F*1),H;AN$0,H;y	a0;C	8(G),H;q(F)(H*1),H;AN$0,H;AG	a4;U	H,H;V	a6;a0:C	8(G),N;q(F)(N*1),N;AN$0,N;y	a1;U	H,H;V	a6;a1:C	12(J),Q;A(Q)(F*1),Q;C	12(G),L;A(L)(F*1),L;AQ	H,M;A	M,H;AD$5,H;AQ	N,N;A	N,S;AD$5,N;K	M,M;Ac	Q,H;K	S,S;Ac	L,N;I	N,H;Y	a2;U	H,H;V	a6;a2:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C	20(G),N;A(N)(F*1),F;R$4,J;C	10(G),N;K$2,S;z	N,F;A	F,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn35533(SB);D 24a,E
B	m+0(FP),F
B	32(F),F;K	E,E;T	a3
A	l1+12(FP),G
A	l0+8(FP),J
U	H,H;V	a6;a3:
A	l1+12(FP),G
A	l0+8(FP),J
a4:C	68(J),H;A(F)(H*1),H;C	68(G),M;A(F)(M*1),M;I	M,H;Y	a5;U	H,H;V	a6;a5:C	72(J),H;A(F)(H*1),H;C	72(G),M;A(F)(M*1),M;I	M,H;AW	SIB;W	SIB,H;a6:K	H,H;Y	aa;C	76(J),H;A(F)(H*1),H;C	76(G),M;A(F)(M*1),M;I	M,H;T	a9;C	80(J),H;A(F)(H*1),H;C	80(G),M;A(F)(M*1),M;I	M,H;T	a8;K	H,H;AP	a7;R$84,G;R$84,J;A(F)(G*1),G;A(F)(J*1),J;AJ	H;V	af;a7:A$1,E;V	ad;a8:U	E,E;V	ad;a9:U	E,E;V	ad;aa:U	E,E;V	ad;ab:U	E,E;V	ad;ac:A$1,E
A E,r0+16(FP)
c
ad:
A E,r0+16(FP)
c
ae:R$8,J;R$8,G;AJ	H;af:A	J,M;v(F)(M*1),X0;A	G,M;v(F)(M*1),X1;AB	X1,X0;AW	R8B;SETPC	DIB;n	M,N;W	R8B,M;AB	X1,X0;T	ag;JPS	ag;K	H,H;T	ae;A	M,E;V	ad;ag:A	M,E;V	ad

TEXT ·Fn33815(SB),$96-32
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
B	32(E),L;A	80(E),S;C-96(S),X;A	X,80(E);A	Q,Q;A(L)(Q*1),X;K	X,X;AK	af
B	E,m+0(FP)
A	N,l4+24(FP)
A	S,56a;B	Q,80a;C-68(S),X;A	M,(L)(X*1);C-64(S),Z;A	Z,68a;C-60(S),d;AZ$8,(L)(d*1);A	Z,F;A$26254004,(L)(F*1);C-68(S),F;A	F,F;A(F)(L*1),F;K	F,F;T	a0;AZ$2,(L)(d*1);V	a7;a0:I	H,$-1;AV	a1;AW	DIB;AU	R9B;W	R9B,Q;W	DIB,M;K	Q,M;Y	a2;B	80a,Q;a1:AZ$1,(L)(d*1);C-52(S),d;B$0,(L)(d*1);V	a7;a2:I	H,$-1
A	G,l1+12(FP)
Y	a3;A$8,Q;V	a4;a3:
A	J,l0+8(FP)
A	X,76a;A	d,72a;A	F,60a;A	M,52a;A	F,J;B E,(f);A J,8a;P ·gcasmFwdFn35766(SB);D 16a,E
B	m+0(FP),G
B	32(G),L;A	72a,F;q(L)(F*1),H
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,M
A	l4+24(FP),N
A	56a,S;A	76a,X;A	68a,Z;A	F,d;A	H,Q;A	60a,F;A	E,H
B	m+0(FP),E
a4:A	H,64a;I	H,$1023;AK	a5;n$31,Q;AI$5,H;AH	H,Q;V	a6;a5:C-56(S),G;A	H,(L)(G*1);AH$-32,Q
A	l1+12(FP),G
a6:C-48(S),H;A	F,(L)(H*1);AZ	Q,(L)(d*1);C-52(S),Q;A	64a,d;R	M,d;A	d,(L)(Q*1);B	80a,Q;a7:A(L)(X*1),X;C-84(S),d;A	X,(L)(d*1);C-72(S),X;A$-1,(L)(X*1);C-80(S),d;A$25935596,(L)(d*1);K	N,N;Y	a8;A	N,d;A(L)(d*1),d;V	a9;a8:U	d,d;a9:C-76(S),F;A	d,(L)(F*1);A	J,d;A(L)(d*1),d;R$44,d;l	d,L;D(L),L;B	64(E),d;j	d,L;w	ah;B	56(E),d;u$4,L;B(d)(L*1),H;B	8(d)(L*1),L;B	Ty5(SB),d;j	H,d;T	ag;A	X,76a;A	F,72a;B(L),N;C-80(S),H;A	G,M;B	L,F;A	Z,G;k$-24;P	N;k$24
B	m+0(FP),E
I	40(E),$0;T	ad;B	32(E),G;A	76a,F;A(F)(G*1),F;I	F,$-1;T	aa
A	l4+24(FP),F
K	F,F;Y	ac;A	72a,H;A(H)(G*1),H;A	F,F;A	H,(G)(F*1);V	ac;aa:
A	l4+24(FP),H
K	H,H;Y	ab;A	H,H;A	F,(G)(H*1);ab:B	80a,F;A$9,(G)(F*1);ac:A	68a,J;B E,(f);A J,8a;P ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	ae;ad:
c
ae:B	G,E;A	56a,S;af:A	S,80(E)
c
ag:B	H,E;B	d,J;B	Ty1(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);AR	E,E

TEXT ·Fn3410(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),G;A	80(E),F;A	F,60a;C-32(F),H;A	H,72a;A	H,80(E);R$-12,F;A	F,76a;A$0,(G)(F*1);U	J,J;B E,(f);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
I	40(E),$0;T	a1;B	32(E),F
A	l0+8(FP),N
C	28(N),Q;A(Q)(F*1),J;C	24(N),Q;W(F)(Q*1),Q;B	·_consts+264(SB),L;A(L)(F*1),L;A	60a,S;C-28(S),X;A	L,(F)(X*1);A	72a,H;A	H,L;C-12(S),X;A	X,(F)(L*1);C-24(S),L;C-4(S),X;A	X,(F)(L*1);C-20(S),L;R$-8,S;A	S,(F)(L*1);C	16(N),F;I	Q,$8;A$0,G;Ah	F,G;A$8603560,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a1;I	E,$-1;Y	a2;B	32(F),G;A	76a,H;A(G)(H*1),H;A(H)(G*1),J;A	J,68a;R$-32,J;A	J,64a;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
I	40(E),$0;T	a1;B	32(E),F;A	68a,N;R$-24,N;A	N,N;A(F)(N*1),N;K	N,N;T	a0;U	J,J;A$8656438,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a1;V	a2;a0:A	60a,N;C-4(N),Q;A(Q)(F*1),G;R$-8,N;A(N)(F*1),M;A	64a,J
A	l1+12(FP),H
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn3411(SB)
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:
c
a2:A	60a,E;A	E,80(F)
c

TEXT ·Fn34166(SB),$72-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
A	80(E),F;A	F,56a;R$-16,F;A	J,H;l	32(E),H;A	F,80(E);A$25894384,(H);R$4,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn35514(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a0;A	E,60a;B	32(F),N
A	l0+8(FP),Q
C	72(Q),L;A$0,(N)(L*1);R$68,Q
A	l2+16(FP),L
A	L,(N)(Q*1);A	56a,G;C-2(G),Q;AZ$0,(N)(Q*1);R$-2,G;A	E,J;U	M,M;A$1,H;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35502(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:U	E,E
A E,r0+24(FP)
c
a1:B	32(F),G
A	l0+8(FP),E
C	12(E),J;A(G)(J*1),H;C	8(E),M;AF(G)(M*1),N;AQ(N),N;A	N,Q;AD$5,N;K	Q,Q;Ac	H,N;I	N,$1;T	a2;AN$0,Q;AG	a4;a2:K	N,N;Y	a5;C-1(N),H;I	N,$1024;AK	a3;n$31,Q;AI$5,H;AH	Q,H;AZ	H,(G)(M*1);V	a5;a3:A	H,(G)(J*1);AH$65504,Q;AZ	Q,(G)(M*1);V	a5;a4:A	60a,J;R$4,J;W(G)(J*1),H;AN$0,H;y	a5;AZ$2,(G)(J*1);a5:A	56a,G;A	G,80(F)
A E,r0+24(FP)
c

TEXT ·Fn34250(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	24(J),H;A(H)(F*1),M;K	M,M;Y	a0;C	32(J),N;A(N)(F*1),Q;C	28(J),L;A(L)(F*1),S;C	1(Q),X;I	S,Q;AP	a3;V	a1;a0:C	32(J),G;A(F)(G*1),E
A E,r0+16(FP)
c
a1:A	X,(F)(N*1);s	Q,S;C(S)(M*1),H;C-1(H),H;A	H,H;t	CL,(F)(H*1);V	a0;a2:A	F,S;a3:C(S)(S*1),F;I	X,F;AO	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,76a;A	N,72a;A	Q,56a;A	X,60a;A	L,68a;A	F,52a;A	F,J;B E,(f);A J,8a;P ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;B	32(G),F;K	E,E;Y	a5;A	E,64a;A	72a,H;A(H)(F*1),M;A	76a,N;A(F)(N*1),J;K	M,M;Y	a4;A	J,48a;A	68a,H;A(H)(F*1),F;A	52a,H;s	M,H;R	E,H;s	M,F;R	J,F;B	G,E;A	H,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),G
A	48a,J;a4:B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;T	a6;B	32(G),F;A	68a,H;A	52a,S;A	S,(F)(H*1);A	76a,H;A	64a,M;A	M,(F)(H*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	72a,N;A	56a,Q;A	60a,X;V	a1;a5:A	76a,H;A(F)(H*1),J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:U	E,E
A E,r0+16(FP)
c
a7:B	32(G),G;A	68a,F;A$0,(G)(F*1);A	76a,F;A$0,(G)(F*1);A	72a,F;A(F)(G*1),E
A E,r0+16(FP)
c

TEXT ·Fn34456(SB),$120-32
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
B	32(E),F;A	80(E),L;C-48(L),S;A	S,80(E);A	Q,X;A(F)(X*1),X;K	X,X;AP	a0;C	12(J),G;B$0,(F)(G*1);C	8(J),G;A$9844351,(F)(G*1);C	4(J),G;A$9844351,(F)(G*1);A	J,G;A$9005765,(F)(G*1);C	20(J),G;B$0,(F)(G*1);V	a1;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	Q,l5+28(FP)
A	L,84a;A	S,88a;A	M,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	84a,H;C-4(H),M;A	E,(F)(M*1);C-12(H),M;A	M,108a;C-16(H),M;A	M,104a;C-20(H),M;A	M,100a;C-24(H),M;A	M,96a;R$-8,H;A	H,92a
A	l2+16(FP),M
A	M,(F)(H*1);B	G,E
A	l3+20(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	108a,H;A	E,(F)(H*1);A	104a,H
A	l3+20(FP),M
A	M,(F)(H*1);B	G,E
A	l4+24(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;A	100a,H;A	E,(F)(H*1);A	96a,H
A	l4+24(FP),M
A	M,(F)(H*1);A	92a,M;B(M)(F*1),M;A	84a,N;C-32(N),Q;B	M,(F)(Q*1);A	104a,M;B(M)(F*1),M;C-40(N),Q;B	M,(F)(Q*1);B(H)(F*1),H;A	88a,M;A	M,Q;B	H,(F)(Q*1);C-32(N),F;C-40(N),H;B	G,E
A	l0+8(FP),J
A	l1+12(FP),G
A	M,N;A$1,Q
A	l5+28(FP),L
A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;P ·gcasmFwdFn34455(SB)
B	m+0(FP),G
I	40(G),$0;T	a2;B	G,E;A	84a,L;a1:A	L,80(E)
c
a2:
c

TEXT ·Fn34501(SB),$72-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ab;a0:
B	E,m+0(FP)
A	N,60a;B	32(E),H;C-16(N),M;A	M,80(E);C-4(N),M;A$0,(H)(M*1);B	·_consts+1752(SB),Q;A(Q)(H*1),Q;I	Q,$2;Y	a1
A	J,l0+8(FP)
A	M,56a;A$28250084,J;B E,(f);A J,8a;P ·gcasmFwdFn35370(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;K	E,E;T	a3;B	32(G),H;B	G,E
A	l0+8(FP),J
A	56a,M;A	60a,N;a1:B	·_consts+1760(SB),Q;A(H)(Q*1),Q;K	Q,Q;AP	a2;U	G,G;V	a8;a2:A(H)(M*1),M;V	a4;a3:A	60a,J;R$-4,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn34495(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;B	32(G),F;l	·_consts+1768(SB),F;A	E,(F);B	G,E;A$15,J;A$22369,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn34999(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),G;A	56a,F;A(F)(G*1),F;A	F,52a;B	·_consts+1760(SB),H;A	F,(G)(H*1);A$28250084,J;B E,(f);A J,8a;P ·gcasmFwdFn35371(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),H
A	l0+8(FP),J
A	60a,N;A	52a,M;a4:K	M,M;AP	a5;U	G,G;V	a8;a5:B	·_consts+1768(SB),M;A(H)(M*1),M;C	16(M),Q;A(H)(Q*1),Q;R$40,Q;l	Q,H;D(H),H;B	64(E),Q;j	Q,H;w	aa;B	56(E),Q;u$4,H;B(Q)(H*1),L;B	8(Q)(H*1),F;B	Ty7(SB),H;j	L,H;T	a9;B(F),H;R$16,M;A	J,G;A	M,J;k$-24;P	H;k$24
B	m+0(FP),H
I	40(H),$0;Y	a7;a6:U	E,E
A E,r0+16(FP)
c
a7:A	60a,N;A	E,G;B	H,E;a8:A	N,80(E);A	G,E
A E,r0+16(FP)
c
a9:B	L,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:V	ab

TEXT ·Fn34666(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ab;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,76a;B	32(E),H;C-16(N),M;A	M,80(E);C	260(J),M;A(M)(H*1),Q;C	264(J),L;I	Q,L;Y	a1;K	Q,Q;Y	a1;A	Q,L;A(L)(H*1),L;R$4,L;l	L,H;D(H),H;B	64(E),L;j	L,H;w	aa;B	56(E),L;u$4,H;B(H)(L*1),S;B	8(H)(L*1),F;B	Ty0(SB),H;j	S,H;T	a9;A	M,72a;B(F),G;A	Q,J;k$-40;P	G;k$40
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),H
A	l1+12(FP),G
A	l0+8(FP),J
A	72a,M;A	76a,N;a1:A	G,(H)(M*1);C-4(N),G;A$0,(H)(G*1);C	240(J),G;A(G)(H*1),G;C	536(G),F;AZ$0,(H)(F*1);C	24(G),F;A$0,(H)(F*1);C	20(G),F;A$0,(H)(F*1);C	16(G),F;A$0,(H)(F*1);R$8,G;B$0,(H)(G*1);C	244(J),G;A(G)(H*1),J;C	28(J),G;B$0,(H)(G*1);C	24(J),G;A$-1,(H)(G*1);C	36(J),G;B$0,(H)(G*1);R$4,J;B E,(f);A J,8a;P ·gcasmFwdFn24989(SB)
A	l1+12(FP),G
K	G,G;Y	a2
B	m+0(FP),E
B	32(E),F;C	12(G),N;A(F)(N*1),F;K	F,F;T	a3
A	l0+8(FP),J
R$112,J;A	76a,M;R$-4,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn35805(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),H;V	a4;a2:
B	m+0(FP),E
a3:
A	l0+8(FP),J
R$112,J;A	76a,H;R$-4,H;U	G,G;U	M,M;B E,(f);A J,8a;A G,12a;B M,16a;A H,24a;P ·Fn35804(SB);D 32a,E
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),H;a4:
A	l0+8(FP),J
A	J,M;A(H)(M*1),M;R$40,M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a8;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),H;j	N,H;T	a7;B(F),G;k$-40;P	G;k$40
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:
c
a6:A	76a,E;A	E,80(G)
c
a7:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	S,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:V	ab

TEXT ·Fn3475(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ab;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;C-32(N),M;A	M,80(E);C	112(J),M;A	M,52a;A(M)(H*1),N;C	40(N),Q;A(Q)(H*1),L;K	L,L;AP	a1;C	48(N),S;C(L)(L*1),X;R(H)(S*1),X;C-2(X),S;A	S,S;q(H)(S*1),S;I	S,$55295;w	a3;a1:A	N,J;B E,(f);A J,8a;P ·gcasmFwdFn35790(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;B	32(G),H
A	l0+8(FP),M
R$116,M;A	E,(H)(M*1);I	E,$-1;T	a2;A$-1,J;V	a8;a2:A	52a,M;A(M)(H*1),N;C	40(N),M;A(M)(H*1),M;V	a4;a3:C	116(J),X;A	S,(H)(X*1);C-1(L),M;A	M,(H)(Q*1);B	E,G;a4:C	28(N),Q;A(H)(Q*1),Q;I	Q,M;AV	a5;C	32(N),F;A	M,J;l(H)(F*1),J;V	a8;a5:C	52(N),M;A(M)(H*1),M;R$40,M;l	M,H;D(H),H;B	64(G),M;j	M,H;w	aa;B	56(G),M;u$4,H;B(M)(H*1),E;B	8(M)(H*1),F;B	Ty14(SB),J;j	E,J;T	a9;B(F),H;B	G,E;A	N,J;k$-24;P	H;k$24
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:U	E,E
A E,r0+16(FP)
c
a7:B	E,J;a8:R$32,80(G);A	J,E
A E,r0+16(FP)
c
a9:B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:V	ab

TEXT ·Fn3476(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ab;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;C-32(N),M;A	M,80(E);C	112(J),M;A	M,52a;A(M)(H*1),N;C	40(N),Q;A(Q)(H*1),L;C	44(N),S;A(S)(H*1),S;I	S,L;AP	a1;C	48(N),S;C(L)(L*1),X;R(H)(S*1),X;A	X,S;q(H)(S*1),S;I	S,$55295;w	a3;a1:A	N,J;B E,(f);A J,8a;P ·gcasmFwdFn35789(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;B	32(G),H
A	l0+8(FP),M
R$116,M;A	E,(H)(M*1);I	E,$-1;T	a2;A$-1,J;V	a8;a2:A	52a,M;A(M)(H*1),N;C	40(N),M;A(M)(H*1),M;V	a4;a3:C	116(J),X;A	S,(H)(X*1);C	1(L),M;A	M,(H)(Q*1);B	E,G;a4:C	28(N),Q;A(Q)(H*1),Q;I	Q,M;AV	a5;C	32(N),F;A	M,J;l(H)(F*1),J;V	a8;a5:C	52(N),M;A(M)(H*1),M;R$40,M;l	M,H;D(H),H;B	64(G),M;j	M,H;w	aa;B	56(G),M;u$4,H;B(M)(H*1),E;B	8(M)(H*1),F;B	Ty14(SB),J;j	E,J;T	a9;B(F),H;B	G,E;A	N,J;k$-24;P	H;k$24
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:U	E,E
A E,r0+16(FP)
c
a7:B	E,J;a8:R$32,80(G);A	J,E
A E,r0+16(FP)
c
a9:B	Ty1(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:V	ab

TEXT ·Fn34958(SB),$88-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	84(J),H;A(H)(F*1),N;K	N,N;Y	a0;C	92(J),Q;A	Q,68a;A(Q)(F*1),L;R	M,L;C	88(J),S;A(S)(F*1),X;I	X,L;AV	a4;V	a1;a0:C	92(J),G;A(F)(G*1),E
A E,r0+24(FP)
c
a1:A	L,(F)(Q*1);K	M,M;AP	a2;B	F,72a;R	M,M;s	L,X;C(N)(X*2),J;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);B	72a,F;A	68a,Q;a2:A(F)(Q*1),E
A E,r0+24(FP)
c
a3:A	F,X;a4:C(X)(X*1),F;I	F,L;AP	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,64a;A	L,56a;A	S,60a;A	F,48a;AI$2,X;A	X,J;B E,(f);A J,8a;P ·gcasmFwdFn34278(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;B	32(G),F;K	E,E;Y	a6;A	E,52a;A	68a,H;A(H)(F*1),N;A	64a,Q;A(F)(Q*1),L;A	60a,S;A(S)(F*1),X;K	N,N;AP	a5;B	F,72a;C(N)(N*1),M;A	48a,F;s	N,F;C(E)(F*2),J;s	N,X;C(L)(X*2),F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),G
B	72a,F;A	64a,Q;a5:A(Q)(F*1),J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;B	32(E),F;A	60a,H;A	48a,X;A	X,(F)(H*1);A	64a,H;A	52a,N;A	N,(F)(H*1)
A	l1+12(FP),G
A	l2+16(FP),M
A	68a,Q;A	56a,L;V	a1;a6:A	64a,H;A(F)(H*1),J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:U	E,E
A E,r0+24(FP)
c
a8:B	32(G),F;A	64a,G;B$0,(F)(G*1)
A	l0+8(FP),J
V	a0

TEXT ·Fn34991(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	8(J),F;A(F)(G*1),F;C	12(J),H;A(H)(G*1),H;I	H,F;AP	a0;A$65535,Q;V	a3;a0:C	16(J),M;A(M)(G*1),M;I	M,F;AK	a1;A$65535,Q;V	a3;a1:R$20,J;A(J)(G*1),J;C(J)(F*2),N;A	N,N;q(N)(G*1),N;A	N,Q;n$63488,N;I	N,$55296;T	a3;AN$10,Q;AG	a2;C	1(F),H;I	M,H;Y	a3;C(J)(F*2),F;C	2(F),F;A	F,F;q(F)(G*1),G;A	G,F;n$64512,G;I	G,$56320;T	a3;AI$10,Q;C(F)(Q*1),E;C-56613888(E),E
A E,r0+16(FP)
c
a2:I	H,F;AO	a3;C(J)(F*2),F;C-2(F),F;A	F,F;q(F)(G*1),G;A	G,F;n$64512,G;I	G,$55296;T	a3;AI$10,F;C(Q)(F*1),N;C-56613888(N),N;A	N,Q;a3:A	Q,E
A E,r0+16(FP)
c

TEXT ·Fn35334(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;C	4(J),F;A(F)(G*1),F;K	F,F;Y	a0;A	J,J;A(G)(J*1),J;U	E,E;V	a2;a0:U	E,E
A E,r0+16(FP)
c
a1:AJ	F;AA	J;A	H,E;a2:A	J,H;W(G)(H*1),H;I	H,$45;Y	a4;C-48(H),M;W	DIB,M;I	M,$10;AG	a3;W	SIB,H;C-65(H),M;I	M,$5;w	a3;R$-97,H;I	H,$5;AS	a6;a3:C	1(E),H;V	a5;a4:C-4(E),H;I	H,$2;AS	a8;U	H,H;a5:I	F,$1;T	a1;V	a7;a6:U	G,G;V	a9;a7:A$1,G;A	H,E;V	a9;a8:U	G,G;a9:C-4(E),F;I	F,$3;Aq	DL;W	DL,E;n	G,E
A E,r0+16(FP)
c

TEXT ·Fn35448(SB),$72-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	24(J),H;A(H)(F*1),H;C	48(J),N;AH(F)(N*1),H;K	H,H;T	a7;C	20(J),H;W(F)(H*1),H;AN$0,H;AG	a7
B	E,m+0(FP)
A	J,l0+8(FP)
C	8(J),H;A(H)(F*1),G;A	G,N;A(F)(N*1),N;K	N,N;T	a1;C	16(J),H;A(F)(H*1),M;AI$2,M;I	M,$4;Y	a0;B	F,56a;A	H,52a;R$-4,M;C	4(G),F;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),E
B	56a,F
A	l0+8(FP),J
A	52a,H;a0:AJ(F)(H*1);V	a4;a1:A	H,52a;C	16(J),H;A	H,48a;A(F)(H*1),G;AA	G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn35405(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;T	a2
A	l0+8(FP),J
V	a7;a2:B	32(F),H;A	48a,N;A(N)(H*1),M;AI$2,M;K	M,M;Y	a3;B	H,56a;A	52a,N;A(N)(H*1),J;C	4(J),H;B	F,E;A	J,G;A	H,J;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),F
B	56a,H;A	48a,N;a3:A	52a,G;A(H)(G*1),G;A$0,(H)(G*1);AA(H)(N*1);B	F,E
A	l0+8(FP),J
B	H,F;a4:C	36(J),G;A(G)(F*1),F;K	F,F;Y	a7;A	G,52a;A	F,J;B E,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:U	E,E
A E,r0+16(FP)
c
a6:B	32(G),G;A	52a,F;B$0,(G)(F*1)
A	l0+8(FP),J
a7:A	J,E
A E,r0+16(FP)
c

TEXT ·Fn35482(SB),$112-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
B	32(E),F;A	80(E),Q;C-112(Q),X;A	X,80(E);A	N,X;A(X)(F*1),Z;K	Z,Z;AK	a5;C	24(J),Z;A(F)(Z*1),Z;C	48(J),d;AH(F)(d*1),Z;K	Z,Z;Y	a0;A$30,(F)(X*1);V	a5;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	Q,84a;B	X,96a;C-60(Q),X;AZ$2,(F)(X*1);C-64(Q),X;A$26254004,(F)(X*1);C-84(Q),X;C-72(Q),Z;A	Z,92a;B$0,(F)(Z*1);C-76(Q),Z;A	H,(F)(Z*1);C-80(Q),Z;A	M,(F)(Z*1);A	X,Z;A	G,(F)(Z*1);C-104(Q),Z;B$0,(F)(Z*1);C-92(Q),Z;B$0,(F)(Z*1);C-64(Q),F;A	F,88a;R$-104,Q;A	X,G;A	H,M;A	F,H;U	L,L;A	N,S;A$1,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;A S,36a;P ·gcasmFwdFn35484(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),F;B	96a,H;A(H)(F*1),M;K	M,M;AK	a2;A	92a,M;A(M)(F*1),M;K	M,M;Y	a1;A$65538,(F)(H*1);V	a2;a1:
A	l0+8(FP),J
A	88a,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn35478(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;a2:A	88a,J;B E,(f);A J,8a;P ·gcasmFwdFn35521(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
c
a4:B	G,E;A	84a,Q;a5:A	Q,80(E)
c

TEXT ·Fn35526(SB),$0-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);I	G,$-1;AV	a3;B	32(E),E;C	4(J),F;q(F)(E*1),H;AN$4,H;y	a3;C	12(J),M;A(M)(E*1),M;K$2,H;A$29,N;z	N,M;I	G,$-1;T	a2;C	16(J),G;A(G)(E*1),G;AN$1,H;y	a0;C	6(J),G;a0:K	M,M;AP	a1;A	G,N;V	a8;a1:A	G,M;V	a7;a2:I	G,M;Ac	G,M;V	a4;a3:
c
a4:I	M,$1023;AK	a5;n$31,H;AI$5,M;AH	M,H;V	a6;a5:C	8(J),G;A	M,(E)(G*1);AH$-32,H;a6:n$65519,H;AZ	H,(E)(F*1);V	a3;a7:s	M,G;Al$1,G;A	G,M;V	a4;a8:A	G,Q;q(Q)(E*1),Q;K	Q,Q;Y	a9;R$2,G;C(N)(M*2),Q;I	Q,G;AS	a8;A	N,M;V	a7;a9:A	N,M;V	a7

TEXT ·Fn35587(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
AM	AL,(E);K	J,J;AO	a0;U	G,G;V	a7;a0:B	32(E),G;I	J,$75;AS	a2;C(J)(J*2),F;B	·_consts+1776(SB),J;C(J)(F*4),J;A	J,J;A(J)(G*1),J;K	J,J;T	a1;B	·_consts+1784(SB),J;C(J)(F*4),F;A	F,F;A(F)(G*1),E
A E,r0+16(FP)
c
a1:A$2,E
A E,r0+16(FP)
c
a2:I	J,$4096;y	a3;U	G,G;V	a7;a3:I	J,$4122;AS	a5;C(J)(J*4),F;B	·_consts+1800(SB),J;C(J)(F*4),J;A	J,J;A(J)(G*1),J;K	J,J;T	a4;B	·_consts+1808(SB),J;C(J)(F*4),F;A	F,F;A(F)(G*1),E
A E,r0+16(FP)
c
a4:A$2,E
A E,r0+16(FP)
c
a5:I	J,$16383;w	a9;I	J,$16397;AS	a8;C-16384(J),F;I	F,$13;AG	a6;U	G,G;V	a7;a6:B	·_consts+1792(SB),F;C(J)(F*1),F;C-16384(F),F;A	F,F;W(G)(F*1),G;a7:A	G,E
A E,r0+16(FP)
c
a8:n$2147483646,J;I	J,$28672;A$0,E;A$2,G;Ah	G,E
A E,r0+16(FP)
c
a9:n$12287,J;I	J,$8192;AW	CL;W	CL,E
A E,r0+16(FP)
c

TEXT ·Fn35614(SB),$0-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
I	G,$1620;AV	ah;I	G,$1621;AS	a0;A$1,E;V	a8;a0:I	G,$1624;AG	ag;T	a1;A$1,E;V	a8;a1:I	G,$1756;AG	af;T	a2;A$1,E;V	a8;a2:I	G,$1763;AG	ae;T	a3;A$1,E;V	a8;a3:I	G,$1767;AG	ad;I	G,$1769;y	a4;A$1,E;V	a8;a4:I	G,$2250;AG	ac;I	G,$2252;y	a5;A$1,E;V	a8;a5:Y	ab;I	G,$2256;y	a6;A$1,E;V	a8;a6:I	G,$2259;AG	aa;T	a7;A$1,E;V	a8;a7:I	G,$2291;y	a9;U	E,E;a8:
A E,r0+24(FP)
c
a9:AW	CL;W	CL,E
A E,r0+24(FP)
c
aa:U	E,E
A E,r0+24(FP)
c
ab:U	E,E
A E,r0+24(FP)
c
ac:U	E,E
A E,r0+24(FP)
c
ad:U	E,E
A E,r0+24(FP)
c
ae:U	E,E
A E,r0+24(FP)
c
af:U	E,E
A E,r0+24(FP)
c
ag:U	E,E
A E,r0+24(FP)
c
ah:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn35804(SB),$80-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B l2+16(FP),M
D l3+24(FP),H
B	32(E),F;A	H,N;A(N)(F*1),Q;K	Q,Q;AP	a0;U	E,E;V	a1;a0:AF-2147483648(M),Q;B$-2147483649,L;j	L,Q;AS	a3;Ag	M,M;A$26275188,Q;A	G,L;Ah	Q,G;K	L,L;z	L,G;K	G,G;Y	a3
B	E,m+0(FP)
B	M,l2+16(FP)
B	N,64a;A	G,60a;U	G,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn35800(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;B	32(F),G;B	64a,F;A(F)(G*1),F;K	F,F;AK	a1
B	l2+16(FP),F
Ag	F,F;A$0,J;CMOVQGT	F,J;C	60(E),H;A	60a,M;A	M,(G)(H*1);C	52(E),H;A$26275192,(G)(H*1);C	80(E),H;B	F,(G)(H*1);C	48(E),H;A	M,(G)(H*1);C	32(E),H;B$0,(G)(H*1);C	40(E),H;A$0,(G)(H*1);C	8(E),H;C	16(E),M;C	44(E),N;C	28(E),Q;j	F,$-1;A$4,F;A$6,L;Ah	L,F;A	F,(G)(H*1);B	J,(G)(M*1);A	J,(G)(N*1);A	J,(G)(Q*1);a1:
A E,r0+32(FP)
c
a2:U	E,E
A E,r0+32(FP)
c
a3:A$1,(F)(N*1);U	E,E
A E,r0+32(FP)
c

TEXT ·Fn35932(SB),$72-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
AM	AL,(E);K	M,M;AV	a2;B	32(E),F;K	G,G;Y	a1;A	J,N;A(N)(F*1),N;I	N,M;AK	a0;C(J)(G*4),N;C-4(N),N;A	N,N;A(N)(F*1),N;I	N,M;AV	a5
A	J,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	F,56a;AJ	G;U	E,E;V	a7;a0:A	H,G;A$0,(F)(G*1);U	E,E
A E,r0+24(FP)
c
a1:A	H,G;A$0,(F)(G*1);U	E,E
A E,r0+24(FP)
c
a2:
B	E,m+0(FP)
A$9436163,J;A$9125825,G;A$343,M;A$9006079,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;T	a3;P Hp0(SB);V	a4;a3:U	E,E
A E,r0+24(FP)
c
a4:V	a4;a5:A	H,J;A	G,(F)(J*1);U	E,E
A E,r0+24(FP)
c
a6:A	F,G;A	J,E;a7:A	E,52a;A	G,48a;R	G,E;A$2,J;A E,(f);A J,4a;P Hp39(SB);D 8a,E
A	l0+8(FP),G
C(G)(E*4),F;A	F,F;B	56a,H;A(H)(F*1),F
A	l2+16(FP),M
I	M,F;AO	a8;C-1(E),F;A	52a,J;V	a9;a8:AP	aa;AA	E;A	E,J;A	48a,F;a9:I	F,J;AO	a6;B	H,F
A	l3+20(FP),H
A	E,G;V	a5;aa:
A	l3+20(FP),G
A	G,G;A	E,(H)(G*1);A$1,E
A E,r0+24(FP)
c

TEXT ·Fn36195(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	96(E),H;A	F,M;s	H,F;I	F,$65536;AV	a0
B	E,m+0(FP)
C-32(M),F;B	32(E),H;A	F,80(E);V	a3;a0:P Hp0(SB);a1:AR	E,E;V	a1;a2:C	12(J),F;A(H)(F*1),F;A	J,G;A	F,J;a3:C	8(J),F;A	G,(H)(F*1);A	J,F;A(H)(F*1),F;C-4(F),M;I	M,$1;AK	a4;I	F,$4;Y	a2;I	F,$5;T	a7;A	J,60a;C	12(J),F;A(H)(F*1),F;K	F,F;Y	al;A	80(E),M;A	96(E),N;A	M,Q;s	N,M;I	M,$65536;AV	a5;C-32(Q),M;A	M,80(E);A	J,G;V	b0;a4:I	F,$6;T	a6;C	16(J),F;A(H)(F*1),F;I	F,$15;AP	a2;V	a7;a5:P Hp0(SB);V	ay;a6:R$-7,F;I	F,$1;w	a9;a7:R$32,80(E)
c
a8:A	F,J;a9:C	12(J),F;A	80(E),M;A	96(E),N;A	M,Q;s	N,M;A(H)(F*1),F;I	M,$65536;AV	aj;A	J,44a;C-32(Q),M;A	M,80(E);A	J,G;V	ab;aa:C	12(F),M;A(H)(M*1),M;A	F,J;A	M,F;ab:C	8(F),M;A	J,(H)(M*1);A	F,M;A(H)(M*1),M;C-4(M),N;I	N,$1;AK	ae;I	M,$4;Y	aa;I	M,$5;T	ai;A	F,56a;C	12(F),M;A(H)(M*1),J;K	J,J;Y	ac;A	F,G;B E,(f);A J,8a;A G,12a;P ·Fn36195(SB)
B	m+0(FP),E
B	32(E),H;A	44a,G;A	56a,F;ac:C	16(F),M;A(H)(M*1),M;I	M,$3;T	ai;C	20(F),M;A(H)(M*1),J;K	J,J;Y	ad;A	F,G;B E,(f);A J,8a;A G,12a;P ·Fn36195(SB)
B	m+0(FP),E
B	32(E),H;A	44a,G;A	56a,F;ad:C	24(F),M;A(H)(M*1),M;K	M,M;Y	ai;A	M,F;A	56a,J;V	ab;ae:I	M,$6;T	af;C	16(F),M;A(H)(M*1),M;I	M,$15;AP	aa;V	ai;af:R$-7,M;I	M,$1;AS	ai;V	ah;ag:B	F,G;A	H,F;B	G,H;ah:A	F,40a;C	12(F),M;A(H)(M*1),J;A	F,G;B E,(f);A J,8a;A G,12a;P ·Fn36195(SB)
B	m+0(FP),E
B	32(E),F;A	40a,H;R$16,H;A(H)(F*1),H;K	H,H;T	ag;A	44a,G;B	F,H;ai:R$32,80(E);C	16(G),F;A(H)(F*1),F;K	F,F;T	a8;V	a7;aj:P Hp0(SB);ak:AR	E,E;V	ak;al:C	16(J),F;A(H)(F*1),F;I	F,$3;T	a7;C	20(J),F;A(H)(F*1),F;K	F,F;Y	an;A	80(E),M;A	96(E),N;A	M,Q;s	N,M;I	M,$65536;AV	am;C-32(Q),M;A	M,80(E);A	J,G;V	aq;am:P Hp0(SB);V	ao;an:C	24(J),F;A(H)(F*1),F;K	F,F;Y	a7;A	F,J;A	60a,G;V	a3;ao:V	ao;ap:C	12(F),M;A(H)(M*1),M;A	F,J;A	M,F;aq:C	8(F),M;A	J,(H)(M*1);A	F,M;A(H)(M*1),M;C-4(M),N;I	N,$1;AK	at;I	M,$4;Y	ap;I	M,$5;T	ax;A	F,48a;C	12(F),M;A(H)(M*1),J;K	J,J;Y	ar;A	F,G;B E,(f);A J,8a;A G,12a;P ·Fn36195(SB)
B	m+0(FP),E
B	32(E),H;A	60a,G;A	48a,F;ar:C	16(F),M;A(H)(M*1),M;I	M,$3;T	ax;C	20(F),M;A(H)(M*1),J;K	J,J;Y	as;A	F,G;B E,(f);A J,8a;A G,12a;P ·Fn36195(SB)
B	m+0(FP),E
B	32(E),H;A	60a,G;A	48a,F;as:C	24(F),M;A(H)(M*1),M;K	M,M;Y	ax;A	M,F;A	48a,J;V	aq;at:I	M,$6;T	au;C	16(F),M;A(H)(M*1),M;I	M,$15;AP	ap;V	ax;au:R$-7,M;I	M,$1;AS	ax;V	aw;av:B	F,G;A	H,F;B	G,H;aw:A	F,32a;C	12(F),M;A(H)(M*1),J;A	F,G;B E,(f);A J,8a;A G,12a;P ·Fn36195(SB)
B	m+0(FP),E
B	32(E),F;A	32a,H;R$16,H;A(H)(F*1),H;K	H,H;T	av;A	60a,G;B	F,H;ax:R$32,80(E);A	G,J;V	an;ay:V	ay;az:C	12(F),M;A(H)(M*1),M;A	F,J;A	M,F;b0:C	8(F),M;A	J,(H)(M*1);A	F,M;A(H)(M*1),M;C-4(M),N;I	N,$1;AK	b3;I	M,$4;Y	az;I	M,$5;T	b7;A	F,52a;C	12(F),M;A(H)(M*1),J;K	J,J;Y	b1;A	F,G;B E,(f);A J,8a;A G,12a;P ·Fn36195(SB)
B	m+0(FP),E
B	32(E),H;A	60a,G;A	52a,F;b1:C	16(F),M;A(H)(M*1),M;I	M,$3;T	b7;C	20(F),M;A(H)(M*1),J;K	J,J;Y	b2;A	F,G;B E,(f);A J,8a;A G,12a;P ·Fn36195(SB)
B	m+0(FP),E
B	32(E),H;A	60a,G;A	52a,F;b2:C	24(F),M;A(H)(M*1),M;K	M,M;Y	b7;A	M,F;A	52a,J;V	b0;b3:I	M,$6;T	b4;C	16(F),M;A(H)(M*1),M;I	M,$15;AP	az;V	b7;b4:R$-7,M;I	M,$1;AS	b7;V	b6;b5:B	F,G;A	H,F;B	G,H;b6:A	F,36a;C	12(F),M;A(H)(M*1),J;A	F,G;B E,(f);A J,8a;A G,12a;P ·Fn36195(SB)
B	m+0(FP),E
B	32(E),F;A	36a,H;R$16,H;A(H)(F*1),H;K	H,H;T	b5;A	60a,G;B	F,H;b7:R$32,80(E);A	G,J;V	al

TEXT ·Fn36210(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;V	a1;a0:C	12(J),H;A(F)(H*1),J;a1:A	J,H;A(H)(F*1),H;I	H,$2;AP	a8;I	H,$5;AK	a3;I	H,$4;T	a2;C	16(J),H;A(F)(H*1),H;K	H,H;AP	a5;C	32(J),H;A(H)(F*1),H;K	H,H;Y	a0;V	ai;a2:I	H,$5;T	ah;C	16(J),H;A(F)(H*1),H;I	H,$3;AG	a0;V	a6;a3:I	H,$6;T	a4;C	16(J),H;A(F)(H*1),H;I	H,$1;Y	a0;V	a7;a4:I	H,$7;Y	a0;V	ah;a5:U	H,H;V	ai;a6:U	H,H;V	ai;a7:U	H,H;V	ai;a8:K	H,H;T	ac;C	16(J),H;A(F)(H*1),H;C	12(J),M;A(F)(M*1),M;I	M,H;AG	a9;U	H,H;V	ai;a9:K	G,G;Y	ab;C	6(J),G;W(G)(F*1),G;AN$5,G;y	aa;C	20(J),G;W(G)(F*1),G;AN$0,G;AG	af;U	H,H;V	ai;aa:A	J,E
A E,r0+16(FP)
c
ab:A	J,E
A E,r0+16(FP)
c
ac:I	H,$1;T	ad;K	G,G;Y	af;U	H,H;V	ai;ad:I	H,$2;T	ah;K	G,G;Y	ae;U	H,H;V	ai;ae:C	12(J),G;A(F)(G*1),G;I	G,$-1;Y	ag;af:A	J,E
A E,r0+16(FP)
c
ag:U	H,H;V	ai;ah:U	H,H;ai:A	H,E
A E,r0+16(FP)
c

TEXT ·Fn36335(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;I	G,$14;w	a2;C-15(G),H;I	H,$1;AS	a1;B	·_consts+1832(SB),H;C(H)(G*4),G;C-60(G),G;A	G,G;A(G)(F*1),G;A	G,H;A(H)(F*1),H;K	H,H;Y	a0;A	H,E;U	M,M;V	ac;a0:U	E,E;V	a9;a1:A$-6,E;V	a8;a2:I	J,$127;w	a7;I	G,$12;Y	a3;n$13,G;I	G,$5;T	a6;a3:A	J,G;n$16711680,J;I	J,$9371648;T	a4;A$1,E;V	a8;a4:K	J,J;T	a5;K$65280,G;Y	a5;AD$6,G;n$1020,G;B	·_consts+1824(SB),J;R	J,G;A(G)(F*1),G;I	G,$2;T	a5;A$1,E;V	a8;a5:U	E,E
A E,r0+16(FP)
c
a6:U	E,E
A E,r0+16(FP)
c
a7:B	·_consts+1816(SB),H;C(H)(J*2),J;A	J,J;q(F)(J*1),E;D	G,G;AD	G,E;n$1,E
A E,r0+16(FP)
c
a8:
A E,r0+16(FP)
c
a9:I	E,H;y	aa;C(G)(E*8),G;C	4(G),G;A	G,G;A(G)(F*1),G;I	G,J;BD	CL;W	CL,G;V	ab;aa:U	G,G;ab:A	G,E;V	a8;ac:C(H)(M*1),N;A	N,Q;AI$2,N;AH$4,N;C(N)(G*1),N;C	4(N),N;A	N,N;A(N)(F*1),N;AD$1,Q;I	N,J;y	ad;C	1(Q),M;I	N,J;ad:AG	ae;A	Q,H;ae:I	H,M;AS	ac;A	E,H;A	M,E;V	a9

TEXT ·Fn36492(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	J,J;T	a0;B	32(E),H;A$38,F;V	a1;a0:B E,(f);A J,8a;P ·gcasmFwdFn18126(SB);D 16a,E
B	m+0(FP),G
B	32(G),H;K	E,E;A$20,F;A$0,E;z	E,F;B	G,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
a1:I	F,$15;AK	a3;K	F,F;T	a2;K	J,J;V	a6;a2:I	F,$15;T	aa;K	J,J;V	a6;a3:C-21(F),N;I	N,$4;AS	a4;K	J,J;V	a6;a4:I	F,$32;T	a5;K	J,J;V	a6;a5:I	F,$42;T	aa;K	J,J;a6:T	a7;U	N,N;V	a8;a7:C	36(J),N;A(H)(N*1),N;a8:K	N,N;Y	a9;K	J,J;A$0,F;A$0,N;V	ac;a9:U	E,E
A E,r0+24(FP)
c
aa:A	F,E
A E,r0+24(FP)
c
ab:K	J,J;B	H,E
A	l1+12(FP),G
A	l2+16(FP),M
A	S,F;B	Q,H;ac:T	ad;U	L,L;V	ae;ad:C	40(J),Q;Af$16800,F,L;R(H)(Q*1),L;ae:A	G,Q;l	Q,H;D(H),H;B	64(E),Q;j	Q,H;w	aq;B	56(E),Q;u$4,H;B(Q)(H*1),S;B	8(Q)(H*1),H;B	Ty6(SB),Q;j	S,Q;T	ap;A	F,52a;A	N,48a;B(H),N;A	L,G;B	H,F;k$-24;P	N;k$24
B	m+0(FP),H
I	40(H),$0;T	ao;I	E,$15;AK	ag;K	E,E;T	af
A	l0+8(FP),J
K	J,J;V	aj;af:I	E,$15;T	ak
A	l0+8(FP),J
K	J,J;V	aj;ag:C-21(E),N;I	N,$4;AS	ah
A	l0+8(FP),J
K	J,J;V	aj;ah:I	E,$32;T	ai
A	l0+8(FP),J
K	J,J;V	aj;ai:I	E,$42;T	ak
A	l0+8(FP),J
K	J,J;aj:A	48a,N;V	al;ak:A	48a,N;AA	N
A	l0+8(FP),J
K	J,J;al:B	32(H),Q;T	am;U	L,L;V	an;am:C	36(J),L;A(L)(Q*1),L;an:A	52a,S;AA	S;I	L,S;AS	ab;K	N,N;A$0,F;A$19,G;z	G,F;V	aa;ao:U	E,E
A E,r0+24(FP)
c
ap:B	S,E;B	Q,J;B	Ty1(SB),G;P	Tsig(SB);aq:P	Tbnd(SB);AR	E,E

TEXT ·Fn36650(SB),$72-20
O
B m+0(FP),E
D l0+8(FP),J
AM	AL,(E);K	J,J;Y	a5
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),F;C	320(J),H;A(H)(F*1),H;K	H,H;T	a4;I	J,$-884;Y	a3;C	884(J),H;A	H,H;A(H)(F*1),N;I	N,$26626304;Y	a0;C	888(J),H;A$0,(F)(H*1);A	N,H;t$0,(F)(H*1);V	a3;a0:B	H,56a;A$256,J;B E,(f);A J,8a;P ·gcasmFwdFn38022(SB);D 16a,E
B	m+0(FP),G
B	32(G),F;B	56a,H;A	E,(F)(H*1);K	E,E;T	a1;A$26626304,(F)(H*1);U	E,E;V	a2;a1:A	E,H;t$0,(F)(H*1);A$256,E;a2:
A	l0+8(FP),J
C	888(J),H;A$0,(F)(H*1);C	892(J),H;A	E,(F)(H*1);B	G,E;a3:C	896(J),H;A$0,(F)(H*1);a4:C	276(J),H;A(H)(F*1),F;K	F,F;Y	a6;A$8971723,G;V	ab;a5:U	E,E
A E,r0+16(FP)
c
a6:B E,(f);A J,8a;P ·gcasmFwdFn36648(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	af;K	E,E;AW	DL;W	DL,F;Y	ae;A	F,52a;B	32(G),F;C	28(E),H;A(H)(F*1),F;A	F,48a;A	E,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn36628(SB)
B	m+0(FP),E
I	40(E),$0;T	af;B	32(E),F;A	48a,H;I	H,$3;T	a7
A	l0+8(FP),J
C	260(J),G;A$1,(F)(G*1);V	a9;a7:I	H,$4;Y	a8;I	H,$8;Y	aa
A	l0+8(FP),J
V	a9;a8:
A	l0+8(FP),J
A$9115761,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn36651(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	af;K	E,E;AV	ad;B	32(F),G;B	F,E
A	l0+8(FP),J
B	G,F;a9:C	256(J),G;A(G)(F*1),G;I	G,$1;T	a6;V	ac;aa:
A	l0+8(FP),J
A$9273239,G;ab:U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn36713(SB)
B	m+0(FP),F
I	40(F),$0;T	af;U	F,F;V	ae;ac:A	52a,F;V	ae;ad:A	52a,F;ae:A	F,E
A E,r0+16(FP)
c
af:U	E,E
A E,r0+16(FP)
c

TEXT ·Fn36729(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),N;A	N,56a;R$-272,N;A	N,64a;A	N,80(E);B	·_consts+360(SB),N;A$0,(F)(N*1);C	332(J),N;A(N)(F*1),J;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14031(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),H;K	E,E;AV	a0;U	J,J;V	a9;a0:A	E,60a;B	·_consts+360(SB),N;A(H)(N*1),J;A	J,68a;I	J,$6;AK	a2;K	J,J;T	a1;U	J,J;U	E,E;V	a9;a1:C-1(J),N;I	N,$4;w	a5;I	J,$6;Y	a9;V	a4;a2:I	J,$15;AK	a3;I	J,$14;AP	a5;I	J,$15;Y	a6;V	a4;a3:I	J,$26;AP	a5;I	J,$27;Y	a9;a4:I	J,$64;Y	a6;a5:A	56a,G;R$-256,G;B	F,E;A$256,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn36871(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),H;A	64a,M;A	M,N;A	E,(H)(N*1);B	F,E
A	l0+8(FP),J
A$8623937,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn36713(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),H;A	68a,J;A	60a,E;V	a9;a6:B	F,E
A	l0+8(FP),J
A$9444252,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn36713(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+24(FP)
c
a8:B	32(F),H;A	68a,J;A	60a,E;a9:l	·_consts+360(SB),H;A	J,(H);A	56a,G;A	G,80(F)
A E,r0+24(FP)
c

TEXT ·Fn36758(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),F;A	F,56a;R$-48,F;A	F,64a;A	F,80(E);R$24,J;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn18785(SB);D 16a,E;K	E,E;T	a0
B	m+0(FP),F
V	a5;a0:
B	m+0(FP),F
B	32(F),H;C	180(E),N;A	N,68a;A(N)(H*1),J;A	56a,M;C-16(M),N;A$384,(H)(N*1);R$-16,M;B	F,E;A$268439553,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14064(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;I	E,$-1;T	a1;B	32(F),H;A	68a,N;A(N)(H*1),N;A	64a,M;A	M,Q;A	N,(H)(Q*1);B	·_consts+1248(SB),N;A(H)(N*1),J;B	F,E;A$9748070,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn36870(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;V	a5;a1:A	E,60a;B	F,E
A	l1+12(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	60a,J
A	l1+12(FP),G
A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14037(SB);D 24a,E
B	m+0(FP),G
I	40(G),$0;T	a3;K	E,E;AO	a2;B	32(G),F;A	68a,H;A(H)(F*1),H;A	56a,M;C-32(M),N;A	H,(F)(N*1);B	·_consts+1248(SB),H;A(F)(H*1),J;R$-32,M;B	G,E;A$9748011,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn36870(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;T	a3;V	a4;a2:B	G,E;A	60a,J;A$9843598,G;A$1,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14037(SB);D 24a,E
B	m+0(FP),E
I	40(E),$0;Y	a4;a3:
c
a4:A	60a,J;B E,(f);A J,8a;P ·gcasmFwdFn14042(SB);D 16a,E
B	m+0(FP),F
a5:A	56a,E;A	E,80(F)
c

TEXT ·Fn36818(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);K	G,G;AP	a0;B	32(E),F;A	J,E;V	a2;a0:A	J,E;a1:s	E,J;A	J,E
A E,r0+16(FP)
c
a2:A	J,H;W(F)(H*1),H;AE	SIB,M;K	M,M;AV	a3;Y	a1;A$1,H;V	a5;a3:I	H,$142;T	a4;I	G,$4;AG	a1;C	1(J),H;W(F)(H*1),H;R$88,H;W	SIB,H;I	H,$249;AG	a1;C	2(J),H;W(H)(F*1),H;R$95,H;W	SIB,H;I	H,$93;AS	a1;C	3(J),H;W(H)(F*1),H;R$95,H;W	SIB,H;I	H,$94;y	a1;A$4,H;V	a5;a4:I	H,$143;Y	a1;I	G,$1;Y	a1;C	1(J),H;W(F)(H*1),H;R$95,H;W	SIB,H;I	H,$93;AS	a1;A$2,H;a5:s	H,G;R	H,J;K	G,G;AK	a2;V	a1

TEXT ·Fn3682(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,60a;C-32(M),H;A	H,80(E);C	28(J),N;A(N)(F*1),J;B	·_consts+272(SB),N;A(N)(F*1),N;C-28(M),Q;A	N,(F)(Q*1);B	·_consts+280(SB),N;A(N)(F*1),N;C-20(M),Q;A	N,(F)(Q*1);A	H,N;C-4(M),Q;A	Q,(F)(N*1);C-24(M),N;C-8(M),Q;A	Q,(F)(N*1);A$9241041,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;K	E,E;T	a3;B	32(F),H;A	60a,N;C-4(N),Q;A(Q)(H*1),Q;A(Q)(H*1),Q;R$-24,Q;A	Q,Q;A(Q)(H*1),J;K	J,J;Y	a1;C-8(N),Q;A(Q)(H*1),Q;A(Q)(H*1),Q;R$-8,Q;A	Q,Q;A(Q)(H*1),G;K	G,G;T	a0;B	F,E;U	J,J;A$9048812,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a2;V	a3;a0:B	F,E;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn35958(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a2;B	32(F),G
A	l1+12(FP),J
C	8(J),H;A$4,(G)(H*1);A	J,J;D	E,E;B	E,(G)(J*1);V	a3;a1:B	F,E;U	J,J;A$9048938,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:A	60a,E;A	E,80(F)
c

TEXT ·Fn36828(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
AM	AL,(E);K	G,G;AP	a0;B	32(E),F;A	J,E;V	a2;a0:A	J,E;a1:s	E,J;A	J,E
A E,r0+16(FP)
c
a2:A	J,H;l	F,H;AE(H),H;K	H,H;AV	a3;Y	a1;A$1,H;V	a8;a3:C	127(H),M;W	DIB,M;I	M,$13;y	a4;A$2,H;V	a7;a4:C	112(H),M;W	DIB,M;I	M,$12;y	a5;A$3,H;V	a7;a5:n$-2,H;I	H,$-100;T	a6;A$4,H;V	a7;a6:A$1,H;a7:I	H,G;AS	a1;I	H,$1;w	a8;C	1(J),M;l	F,M;AE(M),M;K	M,M;AO	a1;I	H,$2;Y	a8;C	2(J),M;l	F,M;AE(M),M;K	M,M;AO	a1;I	H,$4;AG	a8;C	3(J),M;l	F,M;AE(M),M;K	M,M;AO	a1;a8:s	H,G;R	H,J;K	G,G;AK	a2;V	a1

TEXT ·Fn36837(SB),$0-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	J,H;l	F,H;AE(H),H;K	H,H;AO	a9;W	SIB,H;I	G,$4;AV	a2;C	1(J),G;W(F)(G*1),G;R$-48,G;W	CL,G;I	G,$9;AS	a3;I	H,$128;Y	a0;I	H,$255;Y	a0;C	2(J),G;W(G)(F*1),G;AA	G;W	CL,G;I	G,$130;AG	a0;C	3(J),G;W(G)(F*1),G;R$-48,G;W	CL,G;I	G,$10;AG	a1;a0:A$-1,E
A E,r0+16(FP)
c
a1:A$4,E
A E,r0+16(FP)
c
a2:I	G,$2;AV	a8;a3:I	H,$128;T	a4;A$-1,G;V	a6;a4:I	H,$255;T	a5;A$-1,G;V	a6;a5:C	1(J),G;l	F,G;AE(G),G;C-64(G),F;W	DL,F;I	F,$63;AG	a7;I	G,$-2;A$2,G;A$-1,F;Aa	F,G;a6:A	G,E
A E,r0+16(FP)
c
a7:A$2,E
A E,r0+16(FP)
c
a8:A$-1,E
A E,r0+16(FP)
c
a9:A$1,E
A E,r0+16(FP)
c

TEXT ·Fn36927(SB),$64-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B l2+16(FP),M
B	32(E),F;C	236(J),H;A	H,H;W(H)(F*1),N;K	N,N;Y	a0;B	H,48a;B E,(f);A J,8a;P ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),J
C	224(J),G;A	G,G;A$0,(F)(G*1);B	48a,G;t$0,(F)(G*1)
A	l1+12(FP),G
B	l2+16(FP),M
a0:K	M,M;Y	a1;C	224(J),H;A	H,H;B	H,48a;A(F)(H*1),N;C	228(J),Q;A	Q,32a;U	L,L;V	a3;a1:
c
a2:A	N,L;A	M,N;B	S,M;a3:A	Q,S;A(F)(S*1),X;I	N,X;T	a4;B	S,40a;A	L,36a;B E,(f);A J,8a;P ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),F;B	48a,G;A$0,(F)(G*1);B	40a,H;A(H)(F*1),X
A	l1+12(FP),G
A	l0+8(FP),J
B	48a,H
B	l2+16(FP),M
A	32a,Q;A	36a,L;U	N,N;a4:s	N,X;B	M,S;s	L,M;C(G)(L*1),Z;I	M,X;AS	a5;A	M,X;a5:K	X,X;Y	aa;A	X,M;n$3,X;I	M,$4;AG	a6;U	d,d;V	ac;a6:U	d,d;a7:R	d,N;R	J,N;R	d,Z;V	a9;a8:AJ	X;AA	N;AA	Z
A	l0+8(FP),J
a9:A	Z,d;W(F)(d*1),d;A	N,E;W(F)(E*1),J;U	d,J;t	BL,(F)(E*1);I	X,$1;T	a8
B	m+0(FP),E
A	l0+8(FP),J
A	M,X;aa:A(F)(H*1),M;R	X,M;A	M,(F)(H*1);C(X)(L*1),N;I	S,N;AS	a2;V	a1;ab:A	Q,M;A	32a,Q
B	l2+16(FP),S
A	G,d
A	l1+12(FP),G
ac:C(J)(N*1),E;C(E)(d*1),G;A	G,G;W(F)(G*1),Q;C(d)(Z*1),S;A	S,S;W(F)(S*1),S;U	S,Q;t	R9B,(F)(G*1);C(E)(d*1),G;C	1(G),G;C(d)(Z*1),Q;C	1(Q),Q;A	Q,Q;W(F)(Q*1),Q;A	G,G;W(F)(G*1),S;U	Q,S;t	R11B,(F)(G*1);C(E)(d*1),G;C	2(G),G;C(d)(Z*1),Q;C	2(Q),Q;A	Q,Q;W(F)(Q*1),Q;A	G,G;W(F)(G*1),S;U	Q,S;t	R11B,(F)(G*1);C(E)(d*1),G;C	3(G),G;A	G,G;W(F)(G*1),Q;C(d)(Z*1),S;C	3(S),S;A	S,S;W(F)(S*1),S;U	S,Q;t	R9B,(F)(G*1);C	4(d),G;A	M,Q;n$-4,M;I	M,G;T	ab;K	X,X;T	ad
B	m+0(FP),E
A	l1+12(FP),G
B	l2+16(FP),S
A	Q,X;A	32a,Q;V	aa;ad:
B	m+0(FP),E
A	Q,M;A	32a,Q
B	l2+16(FP),S
A	G,d
A	l1+12(FP),G
V	a7

TEXT ·Fn36929(SB),$112-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;B	F,96a;A	80(E),J;A	J,60a;R$-256,J;A	J,52a;A	J,80(E);U	G,G;A$200,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB);A	60a,F;C-20(F),H;B	96a,N;t$0,(N)(H*1);C-24(F),H;A$32,(N)(H*1);C-32(F),H;A	H,68a;B$584115552256,Q;B	Q,(N)(H*1)
A	l1+12(FP),Q
U	E,E;U	G,G;V	a1;a0:A	L,E;A	S,G;a1:C-28(F),L;A(L)(N*1),S;I	E,S;T	a2;A	L,64a;A	G,48a
B	m+0(FP),E
A	52a,J;B E,(f);A J,8a;P ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),N;A	68a,G;A$0,(N)(G*1);A	64a,F;A(F)(N*1),S;A	48a,G;A	60a,F;A	68a,H
A	l1+12(FP),Q
U	E,E;a2:s	E,S;C-1184(G),L;Ak	L;C(Q)(G*1),X;I	L,S;AS	a3;A	L,S;a3:K	S,S;Y	a8;A	S,L;n$3,S;I	L,$4;AG	a4;U	J,J;V	ah;a4:U	J,J;a5:C(J)(E*1),Z;C(Z)(F*1),Z;C-256(Z),Z;R	J,X;V	a7;a6:AJ	S;AA	Z;AA	X;a7:A	Z,d;W(N)(d*1),E;A	X,J;W(N)(J*1),J;U	J,E;t	AL,(N)(d*1);I	S,$1;T	a6;A	L,S;a8:A(N)(H*1),L;R	S,L;A	L,(N)(H*1);R	G,S;I	S,$1184;AG	a0
B	m+0(FP),E
A	80(E),G;A	G,56a;C-16(G),Q;A	Q,80(E);C-20(F),Q;A	Q,Q;B	Q,88a;W(N)(Q*1),L;K	L,L;T	ac;C-32(F),L;A	L,L;A(N)(L*1),S;C-28(F),X;A	X,X;B	X,80a;A(N)(X*1),Z;I	Z,S;T	a9;B	L,72a;A	52a,J;B E,(f);A J,8a;P ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),N;B	72a,G;A$0,(N)(G*1);B	80a,G;A(G)(N*1),Z;A	56a,G;A	60a,F;B	88a,Q;B	80a,X;U	S,S;a9:C-1(Z),L;I	S,L;T	aa;C-1(G),L;t$-122,(N)(L*1);V	ab;aa:C-1(G),F;C-1(G),Q;A	Q,68a;t$6,(N)(Q*1);A	52a,J;A	F,G;A	S,M;A$1,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn36923(SB)
B	m+0(FP),E
B	32(E),F;A	68a,N;t$-128,(F)(N*1);B	80a,N;A(N)(F*1),S;AJ	S;A	56a,G;ab:AJ	G;A	52a,J;A	S,M;A$1,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn36923(SB)
B	m+0(FP),E
A	52a,J;B E,(f);A J,8a;P ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),F;V	ad;ac:A	52a,J;B E,(f);A J,8a;P ·gcasmFwdFn36922(SB)
B	m+0(FP),E
B	32(E),F;ad:A	60a,N;R$-24,N;A	N,N;A(F)(N*1),H;A	52a,J
A	l0+8(FP),G
U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn36924(SB)
B	m+0(FP),F
B	32(F),N;B	88a,Q;t$1,(N)(Q*1);A	60a,Q;C-32(Q),L;A	L,L;A$0,(N)(L*1);A	56a,L;A	L,80(F);R$-4,L;A	52a,S;A	S,(N)(L*1);U	E,E;V	af;ae:R$4,E;af:A(L)(N*1),G;R	E,G;A	G,G;t$0,(N)(G*1);A(L)(N*1),G;C(G)(E*1),G;C	1(G),G;A	G,G;t$0,(N)(G*1);A(L)(N*1),G;C(G)(E*1),G;C	2(G),G;A	G,G;t$0,(N)(G*1);A(L)(N*1),G;C(G)(E*1),G;C	3(G),G;A	G,G;t$0,(N)(G*1);I	E,$252;T	ae;A	Q,80(F)
c
ag:A	Z,L;A	Q,J
A	l1+12(FP),Q
ah:C(F)(E*1),Z;C(Z)(J*1),d;C-256(d),d;C(J)(X*1),M;A	M,M;W(N)(M*1),M;A	d,d;W(N)(d*1),Q;U	M,Q;t	R9B,(N)(d*1);C(Z)(J*1),Q;C-255(Q),Q;C(J)(X*1),d;C	1(d),d;A	d,d;W(N)(d*1),d;A	Q,Q;W(N)(Q*1),M;U	d,M;t	DIB,(N)(Q*1);C(Z)(J*1),Q;C-254(Q),Q;A	Q,Q;W(N)(Q*1),d;C(J)(X*1),M;C	2(M),M;A	M,M;W(N)(M*1),M;U	M,d;t	R15B,(N)(Q*1);C(Z)(J*1),Q;C-253(Q),Q;C(J)(X*1),Z;C	3(Z),Z;A	Z,Z;W(N)(Z*1),Z;A	Q,Q;W(N)(Q*1),d;U	Z,d;t	R15B,(N)(Q*1);C	4(J),Q;A	L,Z;n$-4,L;I	L,Q;T	ag;K	S,S;T	ai
A	l1+12(FP),Q
A	Z,S;V	a8;ai:A	Z,L;A	Q,J
A	l1+12(FP),Q
V	a5

TEXT ·Fn37010(SB),$440-36
O
B m+0(FP),E
D l0+8(FP),J
B l1+16(FP),G
D l2+24(FP),M
D l3+28(FP),H
A	80(E),F;C-64(F),N;B	32(E),Q;A	N,80(E);Ag	G,G;Y	a1
B	E,m+0(FP)
A	J,l0+8(FP)
B	G,l1+16(FP)
B	Q,424a;A	F,92a;A	N,84a;C-56(F),L;B$7719281312240119090,S;B	S,(Q)(L*1);A	N,L;B	L,416a;B$3684054920433006693,S;B	S,(Q)(L*1);C-16(F),S;A$0,(Q)(S*1);A	H,S;A(S)(Q*1),S;C-48(F),X;A	S,(Q)(X*1);A	M,S;B(S)(Q*1),S;C-12(F),X;B	S,(Q)(X*1);C	4(H),S;A	S,S;B(S)(Q*1),S;C-44(F),X;B	S,(Q)(X*1);C	12(H),S;A	S,S;B(S)(Q*1),S;C-36(F),X;B	S,(Q)(X*1);C	20(H),S;A	S,S;B(S)(Q*1),S;C-28(F),X;B	S,(Q)(X*1);R$28,H;A	H,H;A(H)(Q*1),H;C-20(F),S;A	H,(Q)(S*1);C	8(M),H;A	H,H;A(H)(Q*1),H;C-4(F),S;A	H,(Q)(S*1);K	G,G;Y	a0;B	G,M;U	G,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
B	m+0(FP),E
B	l1+16(FP),G
A	92a,F
A	l0+8(FP),J
A	84a,N;B	424a,Q;B	416a,L;a0:A	80(E),H;A	H,96a;C-4(F),M;A	M,M;C-8(F),S;A	S,S;C-12(F),X;A	X,X;B	X,408a;C-16(F),Z;A	Z,Z;B	Z,400a;C-20(F),d;A	d,d;C-24(F),N;A	N,N;C-28(F),E;A	E,E;C-32(F),G;A	G,G;C-36(F),J;A	J,J;C-40(F),L;A	L,L;B	L,392a;C-44(F),L;A	L,L;B	L,384a;C-48(F),L;A	L,L;B	L,376a;C-52(F),L;A	L,L;B	L,368a;C-56(F),L;A	L,L;R$-60,F;A	F,F;R$-64,H;A	H,80a;A(M)(Q*1),M;A	M,200a;A(S)(Q*1),S;A	S,196a;A(X)(Q*1),X;A(Z)(Q*1),Z;A(d)(Q*1),d;A	d,192a;A(N)(Q*1),N;A	N,188a;A(E)(Q*1),E;A	E,184a;A(G)(Q*1),G;A	G,180a;A(J)(Q*1),J;A	J,176a;B	392a,M;A(M)(Q*1),M;A	M,172a;B	384a,M;A(M)(Q*1),M;A	M,168a;B	376a,M;A(M)(Q*1),M;A	M,164a;B	368a,M;A(M)(Q*1),M;A	M,148a;A(L)(Q*1),L;A	L,144a;A(F)(Q*1),F;A	F,140a;B	416a,F;A(Q)(F*1),F;A	F,136a;A	E,240a
B	l1+16(FP),E
B	E,312a;A	G,236a
A	l0+8(FP),G
A	G,64a;A	F,232a;U	F,F;A	F,132a;A	240a,E;A	236a,G;A	232a,F;V	a3;a1:A	F,80(E);U	E,E
A E,r0+32(FP)
c
a2:A	88a,E;R$64,E;l$-64,J;A	80a,H;A	148a,M;A	188a,N;B	Z,Q;A	144a,L;A	196a,S;A	192a,d;B	J,312a;A	F,Z;A	E,64a;A	G,X;A	184a,E;A	180a,G;A	136a,F;A	176a,J;a3:B	312a,G;j	G,$63;w	a4;A	E,224a;A	64a,E;A	E,88a;A	224a,E;V	a7;a4:A	96a,F;C-8(F),E;B$0,(Q)(E*1);C-16(F),E;B$0,(Q)(E*1);C-24(F),E;B$0,(Q)(E*1);C-32(F),E;B$0,(Q)(E*1);C-40(F),E;B$0,(Q)(E*1);C-48(F),E;B$0,(Q)(E*1);C-56(F),E;B$0,(Q)(E*1);A	H,E;B$0,(Q)(E*1);A	64a,E;A	E,228a;U	E,E;A	E,68a;A	228a,E;V	a6;a5:A	148a,M;A	188a,N;A	J,68a;A	176a,J;a6:A	68a,J;C(J)(E*1),M;A	M,M;W(M)(Q*1),M;C(J)(F*1),N;C-64(N),N;A	N,N;t	DIB,(Q)(N*1);AA	J;A	J,M;j	G,M;AS	a5;A	184a,E;A	136a,F;A	176a,J;A	148a,M;A	188a,N;A	64a,J;A	J,132a;A	H,88a;A	176a,J;a7:A	Z,72a;A	X,76a;A	E,220a;A$-20,E;A	E,108a;A	168a,E;A	E,60a;B	G,320a;A	172a,G;A	G,52a;A	F,216a;A	164a,F;A	F,56a;A	220a,E;A	E,212a;A	140a,E;A	E,124a;A	J,208a;A	200a,J;A	J,112a;A	H,204a;A	180a,H;A	H,116a;A	216a,F;B	320a,G;A	220a,E;A	208a,J;A	204a,H;V	a9;a8:R$2,G;A	G,108a;A	L,60a;A	N,52a;A	H,56a;A	F,N;A	Z,L;A	M,112a;A	E,M;A	308a,Z;A	128a,F;B	312a,G;A	80a,H;A	Q,E;B	424a,Q;a9:A	56a,H;R	H,F;U	F,Z;R	J,M;A	112a,G;U	M,G;A	52a,Q;R	Q,L;A	L,156a;U	L,S;A	124a,L;A	60a,Q;R	Q,L;A	L,152a;U	L,X;r$16,Z;A	116a,L;R	Z,L;U	L,H;r$12,H;R	H,F;A	F,104a;U	F,Z;r$8,Z;A	Z,308a;R	Z,L;A	L,100a;U	L,H;r$7,H;r$16,G;R	G,d;U	d,J;r$12,J;R	J,M;C(M)(H*1),F;U	G,M;r$16,S;C(N)(S*1),G;A	52a,N;U	G,N;r$12,N;A	156a,Z;R	N,Z;U	Z,S;r$8,S;A	S,304a;U	F,S;A	304a,L;R	L,G;A	G,160a;U	G,N;r$16,S;r$16,X;C(E)(X*1),L;U	L,Q;r$12,Q;A	152a,G;R	Q,G;U	G,X;r$8,X;R	X,L;C(L)(S*1),E;U	E,H;U	Q,L;r$12,H;R	H,F;U	F,S;r$8,S;C(E)(S*1),Q;U	Q,H;r$7,H;r$8,M;R	M,d;U	d,J;r$7,J;R	J,Z;U	Z,X;r$16,X;A	F,E;A	100a,F;R	X,F;U	F,J;r$12,J;R	J,Z;U	Z,X;r$8,X;R	X,F;A	F,116a;U	F,J;r$7,J;r$7,N;R	N,G;A	308a,F;U	G,F;r$16,F;R	F,d;U	d,N;r$12,N;R	N,G;A	G,124a;U	G,F;r$8,F;A	F,308a;R	F,d;U	d,N;r$7,N;r$7,L;A	104a,G;R	L,G;U	G,M;r$16,M;A	160a,F;R	M,F;U	F,L;r$12,L;R	L,G;A	G,128a;U	G,M;r$8,M;R	M,F;U	F,L;r$7,L;A	108a,G;I	G,$-2;T	a8;A	E,300a;A	H,296a;A	Z,120a;A	J,292a;A	N,288a;A	L,284a;A	88a,G;C	8(G),Z;A	Z,Z;B	Z,416a;C	32(G),Z;A	Z,280a;C	40(G),E;C	44(G),H;C	56(G),L;C	60(G),N;A	G,J;B	J,392a;A	128a,J;A	136a,Z;R	Z,J;A	N,N;A	200a,Z;R	Z,M;B	424a,Z;U(Z)(N*1),M;A	M,276a;A	L,L;B	L,384a;A	196a,M;R	M,S;U(Z)(L*1),S;C	52(G),M;A	M,M;B	M,376a;A	76a,L;R	L,X;U(Z)(M*1),X;A	X,272a;C	48(G),L;A	L,L;A	308a,M;A	72a,X;R	X,M;U(Z)(L*1),M;A	H,H;A	192a,X;R	X,d;U(Z)(H*1),d;A	E,E;A	188a,X;R	X,F;U(Z)(E*1),F;A	F,268a;C	36(G),X;A	X,X;B	X,368a;A	184a,F;R	F,Q;U(Z)(X*1),Q;A	Q,264a;A	280a,F;A	F,F;B	F,360a;A	116a,Q;A	180a,X;R	X,Q;U(Z)(F*1),Q;A	Q,280a;C	28(G),X;A	X,X;B	X,352a;A	292a,F;A	176a,Q;R	Q,F;U(Z)(X*1),F;A	F,260a;C	24(G),Q;A	Q,Q;B	Q,344a;A	288a,F;A	172a,X;R	X,F;U(Z)(Q*1),F;A	F,256a;C	20(G),X;A	X,X;B	X,336a;A	284a,F;A	168a,Q;R	Q,F;U(Z)(X*1),F;A	F,252a;C	16(G),Q;A	Q,Q;B	Q,328a;A	296a,F;A	164a,X;R	X,F;U(Z)(Q*1),F;A	F,248a;C	12(G),X;A	X,X;A	300a,F;A	148a,Q;R	Q,F;U(Z)(X*1),F;A	F,300a;A	120a,Q;A	144a,F;R	F,Q;B	416a,F;U(Z)(F*1),Q;A	Q,244a;R$4,G;A	G,G;A	124a,F;A	140a,Q;R	Q,F;U(Z)(G*1),F;B	392a,Q;U	J,(Z)(Q*1);A	276a,J;A	J,(Z)(N*1);B	384a,J;A	S,(Z)(J*1);B	376a,J;A	272a,N;A	N,(Z)(J*1);A	M,(Z)(L*1);A	d,(Z)(H*1);A	268a,J;A	J,(Z)(E*1);B	368a,J;A	264a,H;A	H,(Z)(J*1);B	360a,J;A	280a,H;A	H,(Z)(J*1);B	352a,J;A	260a,H;A	H,(Z)(J*1);B	344a,J;A	256a,H;A	H,(Z)(J*1);B	336a,J;A	252a,H;A	H,(Z)(J*1);B	328a,J;A	248a,H;A	H,(Z)(J*1);A	300a,J;A	J,(Z)(X*1);B	416a,J;A	244a,H;A	H,(Z)(J*1);A	F,(Z)(G*1);A	72a,G;C	1(G),F;I	G,$-1;AW	CL;W	CL,G;A	76a,J;R	J,G;B	312a,J;j	J,$64;AS	a2;j	J,$63;AS	aa;A	88a,H;A	132a,M;U	E,E;V	ae;aa:B	408a,J;A	G,(Z)(J*1);B	400a,G;A	F,(Z)(G*1)
B	m+0(FP),G
A	80(G),F;R$-4,F;A	84a,J;A	J,(Z)(F*1);U	E,E;V	ac;ab:R$4,E;ac:A(Z)(F*1),J;R	E,J;A	J,J;t$0,(Z)(J*1);A(Z)(F*1),J;C(E)(J*1),J;C	1(J),J;A	J,J;t$0,(Z)(J*1);A(Z)(F*1),J;C(E)(J*1),J;C	2(J),J;A	J,J;t$0,(Z)(J*1);A(Z)(F*1),J;C(E)(J*1),J;C	3(J),J;A	J,J;t$0,(Z)(J*1);I	E,$60;T	ab;B	G,E;A	92a,F;V	a1;ad:A	N,E;ae:C(H)(E*1),N;A	N,N;W(Z)(N*1),N;C(E)(M*1),Q;A	Q,Q;t	R8B,(Z)(Q*1);C	1(E),N;I	J,N;AS	ad;V	aa

TEXT ·Fn37173(SB),$120-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
AM	AL,(E);K	J,J;Y	a3;K	G,G;Y	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
B	32(E),Q;B	·_consts+1840(SB),L;A(Q)(L*1),L;K	L,L;T	a0;A$10,J;B E,(f);A J,8a;P ·gcasmFwdFn15163(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),H;B	·_consts+1840(SB),M;A	E,(H)(M*1);K	E,E;Y	a3;B	G,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
B	H,Q
A	l3+20(FP),H
a0:B	·_consts+1840(SB),L;A(Q)(L*1),L;K	L,L;Y	a2;C	4(L),S;A(Q)(S*1),S;K	S,S;Y	a1;C	16(L),X;A(Q)(X*1),X;A	J,Z;W(Z)(Q*1),Z;A	X,d;U$15104,X;r$15,d;K	Z,Z;Y	a9;C	1(J),F;V	an;a1:U	F,F;V	a5;a2:U	F,F;V	a5;a3:
c
a4:
c
a5:K	F,F;T	a3;l	·_consts+928(SB),Q;D(Q),Q;B	64(E),L;j	L,Q;w	a8;B	56(E),L;u$4,Q;B(L)(Q*1),S;B	8(L)(Q*1),F;B	Ty2(SB),Q;j	S,Q;T	a7;B(F),G;A$16,J;k$-32;P	G;k$32
B	m+0(FP),G
I	40(G),$0;T	a4;K	E,E;T	a6;B	G,E;U	J,J;A	J,G;A	G,M;A$9768709,H;A	G,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn37099(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;V	a3;a6:B	32(G),F;C	12(E),H
A	l4+24(FP),N
A	N,(F)(H*1);C	8(E),H
A	l3+20(FP),N
A	N,(F)(H*1);C	4(E),H
A	l2+16(FP),N
A	N,(F)(H*1);A	E,H
A	l1+12(FP),N
A	N,(F)(H*1);B	·_consts+1840(SB),H;A(F)(H*1),J;A	E,M;B	G,E
A	l0+8(FP),G
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn15172(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;V	a3;a7:B	S,E;B	Q,J;B	Ty1(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:A	L,Z;A(Z)(Q*1),Z;C(X)(X*8),X;C(X)(X*8),F;R	d,X;AJ	S;r$7,X;C(X)(X*4),X;R	F,X;r$7,X;C(X)(X*4),X;U	X,F;A	X,d;r$14,X;R	F,X;U	X,d;A	X,F;r$26,X;R	d,X;U	X,F;A	X,d;r$5,X;R	F,X;U	X,d;r$24,X;R	d,X;A	S,d;n	X,S;C(S)(S*4),F;C(Z)(F*4),F;A	F,G;A(G)(Q*1),G;K	G,G;Y	aa;A	L,72a;A	Z,88a;A	X,84a;A	d,92a;A	S,80a;B	E,104a;U	E,E;A	E,68a;B	104a,E;V	ac;aa:
A	l1+12(FP),G
U	F,F;V	a5;ab:
A	l2+16(FP),M
A	X,68a;A	84a,X;A	G,M;A	F,G;A	M,F
A	l2+16(FP),M
ac:AH$-2147483648,X;I	G,X;T	ag;A	F,76a;C	4(F),X;C	12(L),G;A(Q)(G*1),G;A(Q)(X*1),X;K	G,G;Y	ad;I	J,X;T	ad;C	8(F),G;A(Q)(G*1),G;K	G,G;T	ad;C	12(F),G;A(Q)(G*1),G;K	G,G;Y	al;ad:A	J,G;A	X,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	ae;B	F,E;A	76a,F
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
A	72a,L;A	80a,S;A	88a,Z;A	92a,d;B	H,Q
A	l3+20(FP),H
V	ag;ae:A	76a,M;C	8(M),N;A(N)(H*1),N;K	N,N;Y	af;B	F,E;A	M,F
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
A	72a,L;A	80a,S;A	88a,Z;A	92a,d;B	H,Q
A	l3+20(FP),H
V	ag;af:C	12(M),N;A(N)(H*1),N;K	N,N;Y	ak;B	F,E;A	M,F
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
A	72a,L;A	80a,S;A	88a,Z;A	92a,d;B	H,Q
A	l3+20(FP),H
ag:A	68a,X;C(S)(X*1),G;C	1(G),G;C(S)(X*1),M;K	G,d;Y	ah;C	20(F),G;V	ai;ah:A	Z,G;ai:A	G,F;A(Q)(F*1),F;K	F,F;Y	aj;AA	X;s	F,M;AA	M;n	d,M;I	M,X;y	ab
A	l1+12(FP),G
A	l2+16(FP),M
U	F,F;V	a5;aj:
A	l1+12(FP),G
A	l2+16(FP),M
U	F,F;V	a5;ak:B	F,E;A	M,F
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
B	H,Q
A	l3+20(FP),H
al:C	16(F),L;A(Q)(L*1),F
A	l1+12(FP),G
V	a5;am:AA	F;B	E,96a;A	Z,E;A	d,Z;A	E,d;B	96a,E;an:W	R13B,Z;R	Z,X;C(X)(X*8),X;C(X)(d*1),Z;A	F,d;W(d)(Q*1),d;r$7,Z;C(Z)(Z*4),Z;K	d,d;T	am;A	Z,d;V	a9

TEXT ·Fn37390(SB),$176-24
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),G;A	80(E),F;C-48(F),H;A	H,80(E);C	7(J),M;W(G)(M*1),N;I	N,$1;T	a0;R$96,J;B(J)(G*1),G;V	a5;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,84a;A	M,124a;C-8(F),M;A	M,120a;C-24(F),N;A	N,116a;C	22(J),Q;C-36(F),L;C	20(J),S;C-40(F),X;A	X,112a;C-28(F),Z;C-44(F),d;A	H,J;B	J,160a;C-16(F),H;A	H,108a;B$0,(G)(H*1);B$0,(G)(M*1);B$0,(G)(N*1);q(Q)(G*1),M;A	M,N;n$31,M;A	M,(G)(L*1);q(S)(G*1),M;A	M,Q;AD$11,M;A	M,(G)(X*1);A	N,M;AD$9,N;R$80,N;A	N,(G)(Z*1);A	Q,N;AD$5,Q;n$63,Q;A	Q,(G)(d*1);R	N,N;n$62,N;A	N,(G)(J*1);A$-1,(G)(H*1);R$-32,F;A	F,104a;AD$5,M;n$15,M;C-1(M),H;A	H,(G)(F*1);A	80(E),G;A	G,80a;R$-64,G;A	G,80(E);A	84a,J;B E,(f);A J,8a;P ·gcasmFwdFn37818(SB);B 16a,E;B	E,152a;A	80a,J;C-16(J),G;A	G,76a;C-12(J),F;A	F,72a;C-8(J),H;A	H,68a;C-52(J),M;A	M,100a
B	m+0(FP),E
A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37816(SB)
B	m+0(FP),E
B	32(E),G;A	80a,F;C-52(F),H;C-12(F),M;A	M,96a;A	108a,N;A(N)(G*1),Q;A	Q,64a;C-16(F),L;A	L,92a;A(G)(L*1),S;A(H)(G*1),H;A(M)(G*1),G;I	S,Q;Y	a1;s	G,H;D	H,S;V	a2;a1:U	S,S;a2:B	S,144a;R$-48,F;A	F,88a;D	G,F;B	F,128a;A	76a,J;A	72a,G;A	100a,M;A	68a,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37816(SB)
B	m+0(FP),E
B	32(E),F;A	96a,N;l	N,F;D(F),F;A	64a,N;K	N,N;A$0,N;B	144a,Q;CMOVQGE	Q,N;B	128a,Q;l	Q,N;B	152a,Q;BE	N,Q;B	Q,136a;AF(F)(Q*1),J;A	88a,G;B E,(f);B J,8a;A G,16a;P ·gcasmFwdFn37813(SB);D 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;AV	a3;A	80a,G;C-8(G),J;B(J)(N*1),J;A	120a,H;B	J,(N)(H*1);A	92a,J;B(J)(N*1),J;A	108a,H;B	J,(N)(H*1);C-24(G),J;B(J)(N*1),J;A	116a,H;B	J,(N)(H*1);C-32(G),J;B(J)(N*1),J;A	104a,H;B	J,(N)(H*1);C-40(G),J;B(J)(N*1),J;A	112a,H;B	J,(N)(H*1);C-48(G),J;B(J)(N*1),J;B	160a,H;B	J,(N)(H*1);B	136a,E;V	a4;a3:B	·_consts+360(SB),G;A$61,(N)(G*1);A	80a,G;B$-1,E;a4:A	G,80(F);A	124a,J;t$1,(N)(J*1)
A	l0+8(FP),J
R$96,J;B	E,(N)(J*1);B	E,G;B	F,E;A	60a,F;a5:A	F,80(E);B	G,E
B E,r0+16(FP)
c

TEXT ·Fn37965(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;B	F,80a;C	76(J),H;A(H)(F*1),H;A	H,N;B	N,72a;R$4,H;A	H,68a;A(H)(F*1),Q;C	20(J),L;A	L,64a;A(L)(F*1),S;C	24(J),X;A	X,60a;A(X)(F*1),Z;s	Z,S;A(F)(N*1),d;I	Q,S;CMOVLCS	Q,S;K	S,S;Y	a0
B	E,m+0(FP)
A	G,l1+12(FP)
A	S,56a;A	d,J;A	Z,G;A	S,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);B	72a,F;B	80a,H;A(H)(F*1),N;A	56a,Q;C(Q)(N*1),d;A	d,(H)(F*1);A	68a,N;A(N)(H*1),L;s	Q,L;A	L,(H)(N*1)
B	m+0(FP),E
A	l1+12(FP),G
B	H,F
A	l0+8(FP),J
A	N,H
A	l2+16(FP),M
B	72a,N;A	60a,X;A	L,Q;A	64a,L;a0:I	M,Q;A	M,S;Au	Q,S;K	S,S;Y	a1;A	S,52a;A	d,J;A	S,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);B	72a,F;B	80a,H;A(H)(F*1),N;A	52a,Q;C(Q)(N*1),d;A	d,(H)(F*1);A	68a,F;s	Q,(H)(F*1);B	H,F
A	l0+8(FP),J
A	l2+16(FP),M
A	64a,L;A	60a,X;a1:A	d,G;t$0,(F)(G*1);C	40(J),G;A(G)(F*1),G;A	G,(F)(X*1);A	G,(F)(L*1);A	M,E
A E,r0+24(FP)
c

TEXT ·Fn3843(SB),$56-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	56(G),H;A(H)(F*1),H;I	H,$10;T	a0;B E,(f);A J,8a;P ·gcasmFwdFn3865(SB)
B	m+0(FP),E
I	40(E),$0;T	a2
A	l0+8(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn3864(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),F;K	E,E;Y	a8
A	l0+8(FP),J
A	E,G
B	m+0(FP),E
a0:C	20(J),H;A	H,44a;A(H)(F*1),M;R$51,M;W(M)(F*1),M;I	M,$1;T	a1;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn3844(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a2;B	32(F),H;K	E,E;Y	a7
A	l0+8(FP),J
B	H,F;A	E,G
B	m+0(FP),E
A	44a,H;a1:C	32(J),M;A(M)(F*1),N;C	8(N),Q;W(Q)(F*1),Q;I	Q,$1;T	a6;C	56(G),Q;A(F)(Q*1),Q;I	Q,$28;Y	a4;A	M,40a;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn3844(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:U	E,E
A E,r0+24(FP)
c
a3:B	32(F),G;K	E,E;Y	a5;A	40a,J;A(J)(G*1),N;A	44a,H;A	J,M;B	G,F;a4:C-12(N),G;A	G,(F)(M*1);A(F)(H*1),G;R$4,G;A$2682,(F)(G*1);A$1,E
A E,r0+24(FP)
c
a5:
A	l0+8(FP),F
C	160(F),J;t$0,(G)(J*1);R$164,F;A$2,(G)(F*1);A$1,E
A E,r0+24(FP)
c
a6:C-12(N),G;A	G,(F)(M*1);A(F)(H*1),J;A	G,G;A(F)(G*1),G;C	4(J),H;A	G,(F)(H*1);C-8(N),G;A	G,G;A(F)(G*1),G;R$16,J;A	G,(F)(J*1);A$1,E
A E,r0+24(FP)
c
a7:
A	l0+8(FP),G
C	160(G),F;t$0,(H)(F*1);R$164,G;A$2,(H)(G*1);A$1,E
A E,r0+24(FP)
c
a8:
A	l0+8(FP),G
A	G,G;A(G)(F*1),G;R$52,G;A(G)(F*1),G;K	G,G;AU	CL;W	CL,E
A E,r0+24(FP)
c

TEXT ·Fn3884(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
C	1(M),F;B	32(E),N;I	H,F;w	a6
B	E,m+0(FP)
A	F,Q;W(Q)(N*1),Q;C-48(Q),L;W	R10B,L;I	L,$9;w	a3;I	Q,$46;T	a0;C	2(M),Q;I	H,Q;w	a2;A	Q,Q;W(Q)(N*1),Q;R$-48,Q;W	R9B,Q;I	Q,$9;w	a1;a0:C	12(G),J;A$43,(N)(J*1);C	56(G),J;A$12,(N)(J*1);R$4,G;A$1,(N)(G*1);A	F,E
A E,r0+24(FP)
c
a1:C	25(G),Q;t$1,(N)(Q*1);A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn3885(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4
A E,r0+24(FP)
c
a2:C	12(G),J;A$43,(N)(J*1);C	56(G),J;A$12,(N)(J*1);R$4,G;A$1,(N)(G*1);A	F,E
A E,r0+24(FP)
c
a3:C	25(G),Q;t$1,(N)(Q*1);A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn3885(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:U	E,E
A E,r0+24(FP)
c
a5:
A E,r0+24(FP)
c
a6:C	12(G),J;A$43,(N)(J*1);C	56(G),J;A$12,(N)(J*1);R$4,G;A$1,(N)(G*1);A	F,E
A E,r0+24(FP)
c

TEXT ·Fn3935(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),H;C	16(J),M;C	4(G),N;A(N)(H*1),N;A(M)(H*1),M;A	M,48a;I	N,$5;T	a1;C	76(J),N;A(N)(H*1),Q;K	Q,Q;Y	a0;A	N,60a;A	Q,52a;A	Q,J;B E,(f);A J,8a;P ·gcasmFwdFn3922(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A	52a,J;B E,(f);A J,8a;P ·gcasmFwdFn3920(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),H
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,M;A	60a,N;a0:A	G,(H)(N*1);V	a3;a1:I	N,$18;T	a3;C	72(J),N;A(N)(H*1),Q;K	Q,Q;Y	a2;A	N,60a;A	Q,56a;A	Q,J;B E,(f);A J,8a;P ·gcasmFwdFn3922(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A	56a,J;B E,(f);A J,8a;P ·gcasmFwdFn3920(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),H
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,M;A	60a,N;a2:A	G,(H)(N*1);a3:C	64(J),N;A(H)(N*1),Q;K	Q,Q;T	a4;C	68(J),Q;A	G,(H)(Q*1);A	G,(H)(N*1);V	a5;a4:C	68(J),N;A(H)(N*1),Q;C	72(G),L;A	Q,(H)(L*1);R$68,Q;A	G,(H)(Q*1);A	G,(H)(N*1);a5:C	64(G),N;A	J,(H)(N*1);R$80,M;A(H)(M*1),M;A(M)(H*1),H;K	H,H;Y	a7;B	64(E),M;D	H,H;j	M,H;w	a9;B	56(E),M;u$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),J;j	N,J;T	a8;B(F),H;A	G,J;k$-24;P	H;k$24
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
c
a7:
c
a8:B	N,E;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);AR	E,E

TEXT ·Fn4161(SB),$48-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),H;C	124(J),N;A	N,36a;A$0,(H)(N*1);C	128(J),Q;A	Q,32a;t$1,(H)(Q*1);B	·_consts+288(SB),L;A(L)(H*1),M;A	M,28a;C	1(M),L;A	L,24a;V	a1;a0:B	H,E
A	l0+8(FP),J
A	28a,M;A	32a,Q;A	24a,L;B	N,H;A	36a,N;a1:A	J,S;l	S,H;D(H),H;B	64(E),S;j	S,H;w	a9;B	56(E),S;u$4,H;B(H)(S*1),X;B	8(H)(S*1),F;B	Ty6(SB),H;j	X,H;T	a8;B(F),H;A	M,G;A	L,M;P	H
B	m+0(FP),H
I	40(H),$0;T	a5;B	32(H),N;A	24a,M;I	E,M;AG	a0;A	32a,Q;t$0,(N)(Q*1);A	36a,Q;A(Q)(N*1),L;K	L,L;T	a4
A	l0+8(FP),J
C	32(J),L;A(L)(N*1),S;C	40(S),X;B$0,(N)(X*1);C	32(S),X;B$0,(N)(X*1);C	24(S),X;B$0,(N)(X*1);C	16(S),X;B$0,(N)(X*1);C	8(S),X;B$0,(N)(X*1);A	S,S;B$0,(N)(S*1);A(L)(N*1),G;C	40(G),S;A$1,(N)(S*1);C	12(J),S;C	8(J),X;l	N,X;D(X),X;B	64(H),Z;A(S)(N*1),M;j	Z,X;w	a7;B	56(H),N;u$4,X;B(X)(N*1),E;B	8(X)(N*1),F;B	Ty6(SB),N;j	E,N;T	a6;A	L,32a;B(F),N;B	H,E;P	N
B	m+0(FP),H
I	40(H),$0;T	a5;B	32(H),G;A	32a,F;A	E,(G)(F*1);A	36a,F;A(F)(G*1),J;K	E,E;Y	a2;A	J,L;V	a4;a2:K	J,J;Y	a3;A	J,L;V	a4;a3:A$1,(G)(F*1);A$1,L;a4:A	L,E
A E,r0+16(FP)
c
a5:U	E,E
A E,r0+16(FP)
c
a6:B	N,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	X,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);AR	E,E

TEXT ·Fn4179(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	52(J),H;A	M,N;s	G,M;A(H)(F*1),Q;K	M,M;Y	a0;A	Q,L;A	G,S;A	M,X;V	a7;a0:C(M)(Q*1),L;a1:K	L,L;Y	a3;A	L,M;W(M)(F*1),M;K	M,M;T	a2;C	32(J),H;A(F)(H*1),M;R$28,M;A(F)(M*1),M;s	Q,L;C(G)(L*1),N;R$4,M;A	N,(F)(M*1);A	J,J;A$3107,(F)(J*1);A(H)(F*1),J;R$28,J;A(J)(F*1),J;R$16,J;A$21377408,(F)(J*1);C(G)(L*1),E;C	1(E),E
A E,r0+24(FP)
c
a2:A	L,(F)(H*1);A	N,E
A E,r0+24(FP)
c
a3:
A	J,l0+8(FP)
A	G,l1+12(FP)
C	32(J),H;A	H,52a;A(F)(H*1),H;C	28(H),N;A(F)(N*1),G;C	40(J),N;A(N)(F*1),M;A	H,J;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn4151(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l0+8(FP),H
R$44,H;A(H)(F*1),J
A	l1+12(FP),G
A$19,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn3912(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:U	E,E
A E,r0+24(FP)
c
a5:B	32(F),G
A	l0+8(FP),F
A	F,F;A$3109,(G)(F*1);A	52a,F;A(F)(G*1),F;R$44,F;AH$4,(G)(F*1)
A	l1+12(FP),E
A E,r0+24(FP)
c
a6:AJ	M;AA	G;AA	Q
B	m+0(FP),E
a7:A	Q,Z;W(Z)(F*1),Z;K	Z,Z;Y	a9;B	·_consts+296(SB),d;R	d,Z;W(Z)(F*1),Z;A	G,E;W(E)(F*1),E;R	E,d;W(d)(F*1),d;I	d,Z;T	a8;I	M,$1;T	a6
B	m+0(FP),E
A	S,G;A	X,M;A	L,Q;V	a0;a8:
B	m+0(FP),E
A	S,G;A	L,Q;U	L,L;V	a1;a9:A	S,G;A	Q,M;A	L,Q;A	M,L;V	a1

TEXT ·Fn4180(SB),$64-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	52(J),H;A	M,N;s	G,M;A(H)(F*1),Q;K	M,M;Y	a0;A	Q,L;A	G,S;A	M,X;V	a7;a0:C(M)(Q*1),L;a1:K	L,L;Y	a3;A	L,M;W(M)(F*1),M;K	M,M;T	a2;C	32(J),H;A(F)(H*1),M;R$28,M;A(F)(M*1),M;s	Q,L;C(G)(L*1),N;R$4,M;A	N,(F)(M*1);A	J,J;A$3108,(F)(J*1);A(H)(F*1),J;R$28,J;A(J)(F*1),J;R$16,J;A$21377768,(F)(J*1);C(G)(L*1),E;C	1(E),E
A E,r0+24(FP)
c
a2:A	L,(F)(H*1);A	N,E
A E,r0+24(FP)
c
a3:
A	J,l0+8(FP)
A	G,l1+12(FP)
C	32(J),H;A	H,52a;A(F)(H*1),H;C	28(H),N;A(F)(N*1),G;C	40(J),N;A(N)(F*1),M;A	H,J;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn4151(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l0+8(FP),H
R$44,H;A(H)(F*1),J
A	l1+12(FP),G
A$19,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn3912(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:U	E,E
A E,r0+24(FP)
c
a5:B	32(F),G
A	l0+8(FP),F
A	F,F;A$3109,(G)(F*1);A	52a,F;A(F)(G*1),F;R$44,F;AH$4,(G)(F*1)
A	l1+12(FP),E
A E,r0+24(FP)
c
a6:AJ	M;AA	G;AA	Q
B	m+0(FP),E
a7:A	Q,Z;W(Z)(F*1),Z;K	Z,Z;Y	a9;B	·_consts+296(SB),d;R	d,Z;W(Z)(F*1),Z;A	G,E;W(E)(F*1),E;R	E,d;W(d)(F*1),d;I	d,Z;T	a8;I	M,$1;T	a6
B	m+0(FP),E
A	S,G;A	X,M;A	L,Q;V	a0;a8:
B	m+0(FP),E
A	S,G;A	L,Q;U	L,L;V	a1;a9:A	S,G;A	Q,M;A	L,Q;A	M,L;V	a1

TEXT ·Fn428(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),Q;A(F)(Q*1),Q;I	Q,$1;T	a3;C	56(J),Q;W(Q)(F*1),L;C	48(J),S;I	L,$9;Y	a0;A$9,G;A$1,F;A$14,J;V	a4;a0:
A	J,l0+8(FP)
A	Q,68a;B	·_consts+24(SB),H;A(H)(F*1),M;A	S,J;A$8450230,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13505(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a5;K	E,E;Y	a2;B	32(F),G;B	·_consts+32(SB),H;W(H)(G*1),H;K	H,H;Y	a1;B	F,E;A$27964128,J;B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;B	32(G),G;a1:A	68a,E;A(G)(E*1),E;B	·_consts+32(SB),F;A	E,(G)(F*1)
A	l0+8(FP),F
C	52(F),J;A(J)(G*1),J;B	·_consts+40(SB),H;A	J,(G)(H*1);R$48,F;A(F)(G*1),F;B	·_consts+48(SB),J;A	F,(G)(J*1);K$65280,E;Y	a2;A	F,E;AA(G)(E*1);a2:
c
a3:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;A$1,G;U	F,F;U	J,J;U	S,S;a4:U	M,M;A	J,H;A	S,N;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a5
c
a5:
c

TEXT ·Fn4379(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	G,Q;A(Q)(F*1),Q;AJ	Q;I	Q,$2;AG	a0;A	G,J;A	M,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn4380(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a3
A E,r0+24(FP)
c
a0:
A	M,l2+16(FP)
C	4(G),Q;A(Q)(F*1),Q;C	8(G),L;A(L)(F*1),M;A	80(E),N;A	N,76a;C-4112(N),L;A	L,84a;A	L,80(E);B	·_consts+304(SB),S;C(S)(N*1),S;C-4112(S),S;A	S,S;A$24,(F)(S*1);B	·_consts+312(SB),S;C(S)(N*1),S;C-4112(S),S;A	S,S;C-16(N),X;A	X,(F)(S*1);B	·_consts+320(SB),S;C(S)(N*1),S;C-4112(S),S;A	S,S;A	L,(F)(S*1);B	·_consts+328(SB),S;C(S)(N*1),S;C-4112(S),S;A	S,S;A	L,(F)(S*1);A	Q,G;A$3214,H;A	L,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn4338(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a3;B	32(F),H;K	E,E;T	a2;B	·_consts+328(SB),N;A	76a,Q;C(N)(Q*1),N;C-4112(N),N;A	N,N;A(N)(H*1),L;B	·_consts+320(SB),S;C(S)(Q*1),S;C-4112(S),S;A	S,S;A(S)(H*1),J;I	J,L;y	a1;AJ	L;A	L,(H)(N*1);a1:s	J,L;B	F,E;A	L,G
A	l2+16(FP),M
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn9718(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;B	32(F),H;a2:B	·_consts+320(SB),G;A	76a,M;C(G)(M*1),G;C-4112(G),G;A	G,G;A(H)(G*1),J;A	84a,G;I	J,G;Y	a5;A	E,80a;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn4330(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:U	E,E
A E,r0+24(FP)
c
a4:A	80a,E;B	G,F;A	76a,M;a5:A	M,80(F)
A E,r0+24(FP)
c

TEXT ·Fn443(SB),$56-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);K	J,J;Y	a6;K	G,G;Y	a6
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	32(E),F;A	J,H;B	H,40a;A(H)(F*1),J;K	J,J;Y	a2;C	4(J),N;A	J,Q;A(F)(Q*1),Q;A(F)(N*1),L;I	G,Q;Y	a6;C-1(L),S;A	S,(F)(N*1);I	L,$1;T	a2;K	Q,Q;Y	a0;A	Q,N;A$0,(F)(N*1);a0:C	8(J),N;A(N)(F*1),N;K	N,N;Y	a1;A	N,N;A$0,(F)(N*1);a1:B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F
A	l1+12(FP),G
B	40a,H
A	l2+16(FP),M
a2:A	G,J;A(F)(J*1),N;K	N,N;Y	a3;A	N,(F)(H*1);C	4(N),E;AA(F)(E*1);C	8(N),E;A(F)(E*1),G;K	G,G;T	a6;A	M,(F)(E*1)
c
a3:B	J,32a;B E,(f);P ·gcasmFwdFn11435(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
c
a5:B	32(G),G;C	8(E),F
A	l2+16(FP),J
A	J,(G)(F*1);C	4(E),F;A$1,(G)(F*1);A	E,F
A	l1+12(FP),J
A	J,(G)(F*1);B	40a,F;A	E,(G)(F*1);B	32a,F;A	E,(G)(F*1);a6:
c

TEXT ·Fn4607(SB),$48-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	ag;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;C-32(N),M;A	M,80(E);C	28(J),M;A	M,36a;A(M)(H*1),N;K$65280,N;Y	a1;C	24(J),N;C	16(J),Q;AF(H)(Q*1),L;D(L),L;B	64(E),S;A(N)(H*1),G;j	S,L;w	af;B	56(E),H;u$4,L;B(L)(H*1),S;B	8(L)(H*1),F;B	Ty7(SB),H;j	S,H;T	ae;A	N,32a;A	Q,28a;B(F),H;A$27,J;P	H
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H;A	28a,M;AF(H)(M*1),N;D(N),N;B	64(E),Q;A	32a,L;A(L)(H*1),G;j	Q,N;w	ad;B	56(E),H;u$4,N;B(N)(H*1),Q;B	8(N)(H*1),F;B	Ty7(SB),J;j	Q,J;T	ac;B(F),H;A$40,J;P	H
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H;A	28a,M;l	H,M;D(M),M;B	64(E),N;A	32a,Q;A(Q)(H*1),G;j	N,M;w	ab;B	56(E),H;u$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty7(SB),J;j	N,J;T	aa;B(F),H;A$66,J;P	H
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H;A	36a,M;W(H)(M*1),N
A	l0+8(FP),J
a1:W	R8B,N;I	N,$1;T	a2;C	32(J),N;A(H)(N*1),N;C-48(N),Q;I	N,$35;AU	R10B;W	R10B,L;I	Q,$9;SETHI	R9B;W	R9B,Q;K	L,Q;T	a2;C	24(J),Q;C	16(J),L;l	H,L;D(L),L;B	64(E),S;A(H)(Q*1),G;j	S,L;w	a9;B	56(E),H;u$4,L;B(L)(H*1),Q;B	8(L)(H*1),F;B	Ty7(SB),H;j	Q,H;T	a8;B(F),H;A	N,J;P	H
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H
A	l0+8(FP),J
A	36a,M;a2:B$0,(H)(M*1);C	20(J),M;A(M)(H*1),M;K	M,M;Y	a4;C	24(J),N;B	64(E),Q;D	M,M;A(H)(N*1),J;j	Q,M;w	a7;B	56(E),H;u$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;j	N,H;T	a6;B(F),G;P	G
B	m+0(FP),G
I	40(G),$0;Y	a5;a3:U	E,E
A E,r0+16(FP)
c
a4:B	E,G;a5:R$32,80(G);U	E,E
A E,r0+16(FP)
c
a6:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	Q,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	N,E;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	Q,E;B	Ty1(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	S,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:V	ag

TEXT ·Fn4617(SB),$40-20
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),H;A	96(E),M;A	H,N;s	M,H;I	H,$65536;AO	a0;P Hp0(SB);V	al;a0:
B	E,m+0(FP)
B	32(E),H;C-32(N),M;A	M,80(E);C	29(J),M;W(H)(M*1),M;AI$8,M;K	M,M;Y	a6
A	J,l0+8(FP)
I	M,$1280;T	a2;C	24(J),M;C	16(J),N;l	H,N;D(N),N;B	64(E),Q;A(H)(M*1),G;j	Q,N;w	ak;B	56(E),H;u$4,N;B(N)(H*1),M;B	8(N)(H*1),F;B	Ty7(SB),H;j	M,H;T	aj;B(F),H;A$15,J;P	H
B	m+0(FP),H
I	40(H),$0;T	a8;K	E,E;AV	a1;B	32(H),M;B	H,E
A	l0+8(FP),J
B	M,H;V	a6;a1:A$-1,E;V	aa;a2:C	24(J),M;C	16(J),N;AF(H)(N*1),Q;D(Q),Q;B	64(E),L;A(H)(M*1),G;j	L,Q;w	ai;B	56(E),H;u$4,Q;B(Q)(H*1),L;B	8(Q)(H*1),F;B	Ty7(SB),H;j	L,H;T	ah;A	M,28a;A	N,24a;B(F),H;A$27,J;P	H
B	m+0(FP),H
I	40(H),$0;T	a8;K	E,E;AO	a3;A$-1,E;V	aa;a3:B	32(H),M;A	24a,N;AF(M)(N*1),Q;D(Q),Q;B	64(H),L;A	28a,S;A(M)(S*1),G;j	L,Q;w	ag;B	56(H),M;u$4,Q;B(Q)(M*1),E;B	8(Q)(M*1),F;B	Ty7(SB),J;j	E,J;T	af;B(F),M;B	H,E;A$40,J;P	M
B	m+0(FP),H
I	40(H),$0;T	a8;K	E,E;AO	a4;A$-1,E;V	aa;a4:B	32(H),M;A	24a,N;l	M,N;D(N),N;B	64(H),Q;A	28a,L;A(M)(L*1),G;j	Q,N;w	ae;B	56(H),M;u$4,N;B(N)(M*1),E;B	8(N)(M*1),F;B	Ty7(SB),J;j	E,J;T	ad;B(F),M;B	H,E;A$66,J;P	M
B	m+0(FP),H
I	40(H),$0;T	a8;K	E,E;AO	a5;A$-1,E;V	aa;a5:B	32(H),M;B	H,E
A	l0+8(FP),J
B	M,H;a6:C	28(J),M;A$0,(H)(M*1);C	20(J),M;A(M)(H*1),M;K	M,M;T	a7;B	E,H;U	E,E;V	aa;a7:C	24(J),N;B	64(E),Q;D	M,M;A(H)(N*1),J;j	Q,M;w	ac;B	56(E),H;u$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;j	N,H;T	ab;B(F),G;P	G
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:U	E,E
A E,r0+16(FP)
c
a9:B	G,H;U	E,E;aa:R$32,80(H)
A E,r0+16(FP)
c
ab:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	Ty1(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:B	Ty1(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	L,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	M,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);ak:P	Tbnd(SB);al:V	al

TEXT ·Fn5205(SB),$72-12
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;C	16(J),H;A(H)(F*1),H;B	·_consts+336(SB),M;A(M)(F*1),M;C	260(M),N;A(N)(F*1),N;C	16(N),Q;A(F)(Q*1),Q;I	Q,H;T	a1;C	20(J),L;R$20,N;I	N,L;T	a0;U	N,N;V	ah;a0:K	Q,Q;Y	af;A	Q,G;V	ae;a1:R$264,M;A(M)(F*1),M;C	16(M),N;A(F)(N*1),N;I	N,H;T	a3;C	20(J),N;R$20,M;I	M,N;Y	a2;K	H,H;Y	a9;A	H,G;V	ab;a2:U	G,G;V	a8;a3:C	4(J),H;A(H)(F*1),H;n$352,H;I	H,$320;T	a7
B	E,m+0(FP)
B	·_consts+344(SB),H;A(H)(F*1),F;A	J,G;A	F,J;B E,(f);A J,8a;B G,16a;P ·gcasmFwdFn13305(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;B	32(F),G;C	8(E),J;W(J)(G*1),G;I	G,$1;T	a7;A	E,56a;A	J,60a;V	a5;a4:B	G,F;a5:B	F,E;B E,(f);P ·gcasmFwdFn13884(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a6;I	E,$3;AG	a4;B	32(G),G;A	60a,F;A$4,(G)(F*1);A	56a,F;A	F,F;A	E,E;B	E,(G)(F*1);V	a7;a6:
c
a7:
c
a8:K	G,G;Y	a7;V	a3;a9:I	H,H;Aq	SIB;W	SIB,G;s	G,G;V	a8;aa:AJ	H;AA	N;AA	M;ab:A	N,Q;W(Q)(F*1),Q;B	·_consts+352(SB),L;R	L,Q;W(Q)(F*1),Q;A	M,S;W(S)(F*1),S;R	S,L;W(L)(F*1),L;I	L,Q;T	ac;I	H,$1;T	aa;A	G,H;V	a9;ac:s	L,Q;A	Q,G;V	a8;ad:AJ	Q;AA	L;AA	N;ae:A	L,S;W(S)(F*1),S;B	·_consts+352(SB),X;R	X,S;W(S)(F*1),S;A	N,Z;W(Z)(F*1),Z;R	Z,X;W(X)(F*1),X;I	X,S;T	ag;I	Q,$1;T	ad;A	G,Q;af:I	Q,Q;Aq	R8B;W	R8B,N;s	N,N;V	ah;ag:s	X,S;A	S,N;ah:K	N,N;T	a1;V	a7

TEXT ·Fn5423(SB),$88-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
AM	AL,(E);K	G,G;Y	a6
A	H,l3+20(FP)
B	32(E),F;C	8(G),Q;W(Q)(F*1),Q;I	Q,$4;T	a0;C-8(J),N;A	N,N;C	8(H),Q;A	G,L;A(N)(F*1),J;A$1,(F)(Q*1);B(F)(L*1),M;Ag	M,M;AV	a4;C	32(J),N;l	N,F;D(F),F;j	M,F;AO	a4;A	H,G;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn5384(SB)
B	m+0(FP),F
I	40(F),$0;T	a7
A	l3+20(FP),E
A E,r0+24(FP)
c
a0:I	Q,$6;T	a1;A	G,Q;A(F)(Q*1),G;A	H,N;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn5418(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a7
A E,r0+24(FP)
c
a1:
A	J,l0+8(FP)
A	M,l2+16(FP)
A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn13649(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;K	E,E;Y	a5;A	E,76a
A	l0+8(FP),J
A	l2+16(FP),M
U	H,H
A	l3+20(FP),N
A	E,F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn5418(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),G;A	76a,J;C	4(J),H;W(H)(G*1),H;AN$6,H;y	a2;A	E,H;V	a4;a2:A	J,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Y	a3;A	E,H;V	a4;a3:A	E,72a;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;T	a7;A	72a,H;a4:A	H,E
A E,r0+24(FP)
c
a5:U	E,E
A E,r0+24(FP)
c
a6:U	J,J;A$8506832,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:U	E,E
A E,r0+24(FP)
c
a8:U	E,E
A E,r0+24(FP)
c

TEXT ·Fn5459(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),H;C	4(J),M;A(M)(H*1),M;A	M,N;A(N)(H*1),N;A	N,Q;A(Q)(H*1),L;A(L)(H*1),L;C	864(L),S;A(S)(H*1),S;R$124,S;l	S,H;D(H),H;B	64(E),S;j	S,H;w	af;B	56(E),S;u$4,H;B(H)(S*1),X;B	8(H)(S*1),F;B	Ty14(SB),H;j	X,H;T	ae
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,56a;A	N,52a;B	Q,64a;B(F),G;A	L,J;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),H;j	E,$-1;T	a5;B	64a,M;A(M)(H*1),M;A(M)(H*1),J;C	864(J),M;A	52a,N;R$4,N;W(H)(N*1),N;A(M)(H*1),M;AN$2,N;y	a0;A$28,E;V	a1;a0:A$24,E;a1:R	E,M;A	M,M;l	M,H;D(H),H;B	64(G),M;j	M,H;w	ad;B	56(G),M;u$4,H;B(H)(M*1),E;B	8(H)(M*1),F;B	Ty2(SB),H;j	E,H;T	ac;B(F),H;B	G,E;k$-24;P	H;k$24
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),N;A	56a,Q;C	4(Q),L;A	E,(N)(L*1);K	E,E;Y	a2;C	56(E),H;l	N,H;D(H),H;B	64(G),M;j	M,H;w	ab;B	56(G),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty14(SB),J;j	N,J;T	aa;A	L,60a;B(F),H;A	E,J;B	G,E;k$-24;P	H;k$24
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),H
A	l0+8(FP),M
C	72(M),N;B	E,(H)(N*1);A	60a,N;A(N)(H*1),J;C	60(J),Q;l	Q,H;D(H),H;B	64(G),Q;j	Q,H;w	a9;B	56(G),Q;u$4,H;B(H)(Q*1),E;B	8(H)(Q*1),F;B	Ty2(SB),H;j	E,H;T	a8;B(F),H;B	G,E;k$-24;P	H;k$24
B	m+0(FP),G
I	40(G),$0;T	a3
A	l0+8(FP),J
A	E,F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn5374(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H;A	60a,M;A(M)(H*1),J;C	88(J),M;l	M,H;D(H),H;B	64(E),M;j	M,H;w	a7;B	56(E),M;u$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),H;j	N,H;T	a6;B(F),G;k$-24;P	G;k$24
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),G;A	56a,F;R$8,F;A	E,(G)(F*1);A$1,E
A E,r0+16(FP)
c
a2:
A	l0+8(FP),F
C	64(F),Q;A(Q)(N*1),J;B	G,E;A	F,G;A$9121488,M;A$142,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn5440(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:U	E,E
A E,r0+16(FP)
c
a4:U	E,E
A E,r0+16(FP)
c
a5:
A	l0+8(FP),G
R$72,G;B	E,(H)(G*1);A$1,E
A E,r0+16(FP)
c
a6:B	N,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	H,J;B	Ty1(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	N,E;B	Ty1(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	H,J;B	Ty1(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	X,E;B	H,J;B	Ty1(SB),G;P	Tsig(SB);af:P	Tbnd(SB);AR	E,E

TEXT ·Fn546(SB),$64-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B l2+16(FP),M
B l3+24(FP),H
AM	AL,(E);j	M,$6;Y	a0;U	E,E;V	a6;a0:j	H,$-2;T	a1;U	E,E;V	a6;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,l3+24(FP)
A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn18585(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;I	E,$6;Y	a2;B	G,E
A	l1+12(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn18585(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;I	E,$912;Y	a2;U	E,E;V	a6;a2:B	G,E
A	l0+8(FP),J
B	l3+24(FP),G
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn19391(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;AP	a3;U	E,E;V	a6;a3:B	F,E;B E,(f);P ·gcasmFwdFn17917(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a7;K	E,E;Y	a5;B	32(G),F;B	·_consts+56(SB),H;A(F)(H*1),H;K	H,H;T	a4;A	E,48a;B	G,E;A$1,J;A$72,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11492(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;B	32(F),G;B	·_consts+56(SB),J;A	E,(G)(J*1);A	E,H;B	G,F;A	48a,E
B	m+0(FP),G
a4:A	H,52a;V	a9;a5:B	G,E;U	J,J;A$2,G;A$8824757,M;A	J,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;T	a7;A$-1,E;a6:
A E,r0+32(FP)
c
a7:U	E,E
A E,r0+32(FP)
c
a8:B	32(G),F;A	52a,H;a9:C	64(H),J;A(J)(F*1),M;C	1(M),N;C	68(H),Q;Al$31,N;AD$28,N;C(M)(N*1),N;C	1(N),N;n$-16,N;s	N,M;C	1(M),N;A	N,(F)(J*1);A(Q)(F*1),J;I	J,N;T	aa;C	2(M),J;AE	BL,J;A	J,N;Al$31,J;AD$28,J;R	N,J;n$-16,J;s	J,N;A	N,(F)(Q*1);aa:C(H)(M*4),J;C	4(J),J;A	J,J;A	E,(F)(J*1);B	G,E;B E,(f);P ·gcasmFwdFn17917(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a7;K	E,E;T	a8;V	a5

TEXT ·Fn5498(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
AM	AL,(E);A	J,G;A$9192587,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn5497(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a5;B	32(F),G
A	l0+8(FP),H
C	4(H),M;A(M)(G*1),M;K	E,E;Y	a0;C	36(M),H;A(H)(G*1),H;K	H,H;Y	a6;C	20(H),M;A(M)(G*1),M;K	M,M;Y	a6;A	E,44a;C	8(H),N;A(N)(G*1),N;AI$2,N;n$16,N;A	N,48a;R$16,H;C-32(N),Q;Ak	Q;AT	M,Q;R	N,Q;R(G)(H*1),Q;C-32(Q),H;V	a8;a0:A	M,F;A(F)(G*1),F;K	F,F;T	a1;A$4,F;V	a4;a1:C	256(F),J;A(J)(G*1),J;K	J,J;Y	a2;A$4,F;V	a4;a2:C	260(F),J;A(J)(G*1),J;K	J,J;Y	a3;A$1,F;V	a4;a3:R$264,F;A(F)(G*1),F;a4:C	16(H),J;W(J)(G*1),H;n$239,H;K	F,F;A$0,F;A$16,M;z	M,F;AH	H,F;t	DL,(G)(J*1);V	a6;a5:U	E,E
A E,r0+16(FP)
c
a6:
A E,r0+16(FP)
c
a7:A	N,Q;AH$-32,Q;R	Q,H;AJ	M;a8:C	8(H),Q;A	Q,Q;W(G)(Q*1),Q;K	Q,Q;Y	a9;A	H,Q;A(G)(Q*1),J;C	16(J),Q;A(G)(Q*1),Q;K	Q,Q;AV	a9;A	H,52a;A	M,40a;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn13501(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),G;A	44a,E
B	m+0(FP),F
A	52a,H;A	40a,M;A	48a,N;a9:I	M,$1;T	a7;V	a6

TEXT ·Fn559(SB),$64-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
B	32(E),F;A	80(E),H;C-16(H),N;A	N,80(E);C	16(G),L;A(L)(F*1),L;I	L,$6;T	a0;C	20(G),L;A(F)(L*1),L;C	24(G),S;A	S,S;q(F)(S*1),S;U$1953723747,L;U$28015,S;AH	L,S;K	S,S;T	a2;A$27964300,G;V	a1;a0:I	L,$7;T	a2;C	20(G),L;A(F)(L*1),L;C	23(G),S;A	S,S;A(S)(F*1),S;U$1634100580,L;U$1953264993,S;AH	L,S;K	S,S;T	a2;A$27964296,G;a1:A	G,G;A(G)(F*1),G;B	·_consts+64(SB),J;A	G,(F)(J*1);U	G,G;V	a4;a2:I	Q,$8;T	a3;A$-1,G;V	a4;a3:
B	E,m+0(FP)
A	H,52a;A	N,L;C	20(G),S;A	S,(F)(L*1);I	Q,$16;A$1,G;A$2,F;Ah	F,G;U	J,J;A$9004039,M;A	N,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;T	a5;B	F,E;A	52a,H;A$-1,G;a4:A	H,80(E);A	G,E
A E,r0+32(FP)
c
a5:U	E,E
A E,r0+32(FP)
c

TEXT ·Fn5847(SB),$104-12
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;A	80(E),H;A	H,72a;C-4096(H),N;A	N,80(E);C	104(J),Q;A(F)(Q*1),Q;A(Q)(F*1),G;K	G,G;Y	a3;B	F,88a;A	N,64a;C	16(G),Q;A(Q)(F*1),Q;C	48(J),L;A(F)(L*1),L;C	16(L),S;A(F)(S*1),M;C(Q)(M*1),S;I	S,$4096;A$4096,X;CMOVLCC	X,S;A	S,68a;I	Q,S;A	S,X;CMOVLCS	Q,S;K	S,S;Y	a0;A	L,52a;A	M,56a;A	S,60a;R$20,G;A	N,J;A	S,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),E
B	88a,F
A	l0+8(FP),J
A	72a,H;A	56a,M;A	64a,N;A	52a,L;A	60a,S;A	68a,X;a0:A	X,Q;s	S,X;I	M,X;Au	X,M;K	M,M;Y	a1;C(S)(H*1),J;C-4096(J),J;A	L,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),E
B	88a,F
A	l0+8(FP),J
A	72a,H;A	64a,N;A	68a,Q;a1:I	Q,$8;AG	a2;A$5381,G;V	ah;a2:A$5381,G;V	a6;a3:C	48(J),M;A(F)(M*1),M;C	8(M),N;B(F)(N*1),Q;Ag	Q,Q;T	a4;A	N,76a;C	16(M),H;A(F)(H*1),G;C	20(M),J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13773(SB);B 16a,E
B	m+0(FP),F
B	32(F),H;A	76a,M;B	E,(H)(M*1)
A	l0+8(FP),J
B	E,Q;B	F,E;B	H,F;A	72a,H;a4:C	120(J),G;AZ	Q,(F)(G*1);a5:A	H,80(E)
c
a6:C-1(Q),M;I	M,$2;AK	a7;I	Q,$1;Y	ae;I	Q,$2;Y	ad;I	Q,$3;Y	ac;V	af;a7:I	M,$4;AK	a8;I	Q,$4;Y	ab;I	Q,$5;Y	aa;V	af;a8:I	Q,$6;Y	a9;I	Q,$7;T	af;A	N,M;l	F,M;AE(M),M;B	G,Q;u$2,G;AF(Q)(G*8),Q;AA	N;AF(Q)(M*1),G;a9:A	N,M;l	F,M;AE(M),M;B	G,Q;u$2,G;AF(Q)(G*8),Q;AA	N;AF(Q)(M*1),G;aa:A	N,M;l	F,M;AE(M),M;B	G,Q;u$2,G;AF(Q)(G*8),Q;AA	N;AF(Q)(M*1),G;ab:A	N,M;l	F,M;AE(M),M;B	G,Q;u$2,G;AF(Q)(G*8),Q;AA	N;AF(Q)(M*1),G;ac:A	N,M;l	F,M;AE(M),M;B	G,Q;u$2,G;AF(Q)(G*8),Q;AA	N;AF(Q)(M*1),G;ad:A	N,M;l	F,M;AE(M),M;B	G,Q;u$2,G;AF(Q)(G*8),Q;AA	N;AF(Q)(M*1),G;ae:A	N,M;l	F,M;AE(M),M;B	G,N;u$2,G;AF(N)(G*8),N;AF(N)(M*1),G;af:BTSQ$63,G;R$120,J;AZ	G,(F)(J*1);V	a5;ag:A	72a,H;A	G,N;B	E,G;A	J,Q
A	l0+8(FP),J
ah:B	G,80a;C	7(N),M;A	M,M;l	F,M;AE(M),M;C	6(N),L;A	L,L;l	F,L;AE(L),L;C	5(N),S;A	S,S;l	F,S;AE(S),S;C	4(N),X;A	X,X;l	F,X;AE(X),X;C	3(N),Z;A	Z,Z;l	F,Z;AE(Z),Z;C	2(N),d;A	d,d;l	F,d;AE(d),d;C	1(N),E;A	E,E;l	F,E;AE(E),E;A	N,H;l	F,H;AE(H),H;u$2,G;B	80a,J;AF(J)(G*8),G;l	H,G;B	G,J;u$2,G;AF(J)(G*8),G;l	G,E;B	E,G;u$2,E;AF(G)(E*8),E;l	d,E;B	E,G;u$2,E;AF(G)(E*8),E;l	Z,E;B	E,G;u$2,E;AF(G)(E*8),E;l	X,E;B	E,G;u$2,E;AF(G)(E*8),E;l	S,E;B	E,G;u$2,E;AF(G)(E*8),E;l	L,E;B	E,G;u$2,E;AF(G)(E*8),E;l	M,E;C	8(N),G;C-8(Q),J;I	J,$7;AS	ag;A	72a,H;A	J,Q;A	G,N
A	l0+8(FP),J
B	E,G
B	m+0(FP),E
V	a6

TEXT ·Fn5871(SB),$64-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;B	F,48a;A	M,J;U	G,G;A$144,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp3(SB)
A	l1+12(FP),F
C	122(F),H;B	48a,N;W(H)(N*1),H;AN$3,H;AG	a0;A	F,E;A(E)(N*1),E
A	l2+16(FP),G
C	48(G),J;B	E,(N)(J*1);C	16(F),E;A(N)(E*1),E;n$511,E;AH$32768,E;C	24(G),J;A	E,(N)(J*1);C	4(F),J;V	a1;a0:C	16(F),G;A(N)(G*1),E;n$511,E;AH$16384,E
A	l2+16(FP),G
C	24(G),H;A	E,(N)(H*1);C	4(F),J;a1:A	J,J;A(J)(N*1),J;C	88(G),H;B	J,(N)(H*1);C	104(G),H;B	J,(N)(H*1);C	72(G),H;B	J,(N)(H*1)
A	l0+8(FP),J
R$268,J;W(J)(N*1),J;AN$2,J;AG	a2;C	24(G),J;n$65389,E;A	E,(N)(J*1);a2:C	40(G),E;B$-1,(N)(E*1);C	16(G),E;B$1,(N)(E*1);A	G,E;B$12,(N)(E*1);C	120(F),E;q(N)(E*1),E;C	8(G),F;B	E,(N)(F*1);C	64(G),E;B$-1,(N)(E*1);C	56(G),E;A$-1,(N)(E*1)
c

TEXT ·Fn5918(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;A	H,64a;C-16(H),N;A	N,80(E);C	28(J),N;A(F)(N*1),N;I	N,$1;T	a6
A	G,l1+12(FP)
C	56(J),N;W(F)(N*1),N;R$48,J;I	N,$4;T	a0;A	J,J;B(J)(F*1),J;C-8(H),M;B	J,(F)(M*1);V	a1;a0:A	J,68a;C-8(H),G;A$1,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;Y	a5;B	32(F),G;A	64a,H;C-8(H),M;B(M)(G*1),J;B	F,E;a1:B	J,72a;B E,(f);P ·gcasmFwdFn14085(SB);D 8a,E
B	m+0(FP),G
B	32(G),F;B	72a,J;I	E,J;Y	a2;B	·_consts+360(SB),E;A$63,(F)(E*1);A$-1,E;V	a3;a2:U	E,E;a3:K	E,E;AO	a4
A	l1+12(FP),E
R$8,E;A$2,(F)(E*1);B	·_consts+360(SB),E;A(F)(E*1),E;B	·_consts+368(SB),J;A	E,(F)(J*1);V	a8;a4:
A	l1+12(FP),E
R$8,E;A$3,(F)(E*1);V	a8;a5:B	F,E;A$9,G;A$1,F;A	68a,J;V	a7;a6:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;A$1,G;U	F,F;U	J,J;a7:U	M,M;A	M,H;A	J,N;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a9;B	F,G;a8:A	64a,E;A	E,80(G)
c
a9:
c

TEXT ·Fn5919(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;A	H,64a;C-16(H),N;A	N,80(E);C	28(J),N;A(F)(N*1),N;I	N,$1;T	a6
A	G,l1+12(FP)
C	56(J),N;W(F)(N*1),N;R$48,J;I	N,$4;T	a0;A	J,J;B(J)(F*1),J;C-8(H),M;B	J,(F)(M*1);V	a1;a0:A	J,68a;C-8(H),G;A$1,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;Y	a5;B	32(F),G;A	64a,H;C-8(H),M;B(M)(G*1),J;B	F,E;a1:B	J,72a;B E,(f);P ·gcasmFwdFn14086(SB);D 8a,E
B	m+0(FP),G
B	32(G),F;B	72a,J;I	E,J;Y	a2;B	·_consts+360(SB),E;A$63,(F)(E*1);A$-1,E;V	a3;a2:U	E,E;a3:K	E,E;AO	a4
A	l1+12(FP),E
R$8,E;A$2,(F)(E*1);B	·_consts+360(SB),E;A(F)(E*1),E;B	·_consts+368(SB),J;A	E,(F)(J*1);V	a8;a4:
A	l1+12(FP),E
R$8,E;A$3,(F)(E*1);V	a8;a5:B	F,E;A$9,G;A$1,F;A	68a,J;V	a7;a6:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;A$1,G;U	F,F;U	J,J;a7:U	M,M;A	M,H;A	J,N;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a9;B	F,G;a8:A	64a,E;A	E,80(G)
c
a9:
c

TEXT ·Fn5931(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),N;A	N,56a;R$-16,N;A	N,64a;A	N,80(E);B	·_consts+376(SB),N;A(N)(F*1),M;B	·_consts+384(SB),N;A(N)(F*1),H;A$8783558,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13506(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;T	a0;A$-1,E;V	a6;a0:A	E,60a;B	32(F),N;A	56a,Q;R$-4,Q;A	Q,68a;A$-1,(N)(Q*1);A	E,J;A$536870915,G;U	M,M;A	M,H;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11115(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;T	a1;A$536870915,E;V	a2;a1:B	F,E;A	60a,J;A$536870913,G;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11115(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;K	E,E;T	a3;A$536870913,E;a2:A	56a,M;R$-4,M;A	60a,J;A	E,G;U	H,H;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11115(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),G;A	68a,J;l	G,J;D(J),J
A	l1+12(FP),H
A	H,H;B	J,(G)(H*1);U	E,E;V	a6;a3:B	32(F),N;A	60a,Q;A	Q,Q;A(Q)(N*1),Q;R$16,Q;A(Q)(N*1),Q;A	64a,H;A	H,L;A	Q,(N)(L*1);B	F,E;U	J,J;A$2,G;A$9568498,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:U	E,E
A E,r0+16(FP)
c
a5:A$-1,E;a6:A	56a,G;A	G,80(F)
A E,r0+16(FP)
c

TEXT ·Fn5957(SB),$16-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	24(G),H;A(H)(F*1),H;I	H,$626;T	a0
A	J,l0+8(FP)
C	4(J),H;U	E,E;V	a3;a0:U	E,E;a1:
A E,r0+16(FP)
c
a2:AF	1(Q),M;A	E,H;B	M,E;a3:C	8(G),M;W(M)(F*1),N;AN$2,N;y	a6;C	20(G),N;A(F)(N*1),N;j	E,N;y	a4;C	16(G),N;B	E,Q;AI$4,E;R(F)(N*1),E;C	8(E),N;W(N)(F*1),N;K	N,N;T	a9;V	a5;a4:B	E,Q;a5:U	S,S;V	ab;a6:C	16(G),N;A(F)(N*1),N;C	12(G),Q;A(F)(Q*1),Q;AH	E,Q;C(N)(Q*4),Q;A	Q,Q;A(Q)(F*1),Q;I	Q,$-1;T	a7;B	E,Q;U	E,E;V	a9;a7:C(Q)(N*1),L;C	16(L),L;A	L,L;B(F)(L*1),L;C(Q)(N*1),S;j	L,E;T	a8;C(Q)(N*1),L;C	24(L),L;A	L,L;A(F)(L*1),L;K	L,L;Y	aa;a8:C(Q)(N*1),Q;C	12(Q),Q;A	Q,Q;A(Q)(F*1),Q;I	Q,$-1;T	a7;B	E,Q;U	E,E;a9:A	E,S;V	ab;aa:B	E,Q;ab:K	S,S;Y	aj;C	8(S),N;W(N)(F*1),N;I	N,$6;T	ai;A	S,N;A(N)(F*1),N;C	16(N),L;A(F)(L*1),L;I	L,$8;T	ah;A	M,4a;R$4,H;R$21,N;A	H,E;A$4,L;V	ad;ac:AJ	L;R$2,N;AA	H
A	l0+8(FP),J
A	4a,M;ad:C-1(N),S;A	S,S;W(S)(F*1),S;A	S,X;n$223,S;C-65(S),Z;R$-71,S;U	Z,S;A	S,Z;AD$31,S;A	X,d;U$48,X;R$-10,X;Al$31,X;AH	S,X;K	X,X;Y	af;A	N,S;W(S)(F*1),S;A	S,X;n$223,S;C-65(S),J;C-71(S),M;U	J,M;A	M,J;AD$31,M;U$48,X;R$-10,X;Al$31,X;AH	M,X;K	X,X;Y	ae;Al$31,J;n$217,J;C(S)(J*1),J;C-16(J),J;Al$31,Z;n$9,Z;C(Z)(d*1),M;AI$4,M;AH	M,J;A	H,M;t	BL,(F)(M*1);I	L,$1;T	ac
A	l0+8(FP),J
A	4a,M;A$1,H;V	ag;ae:
A	l0+8(FP),J
A	4a,M;U	H,H;V	ag;af:U	H,H;ag:K	H,H;Y	an;j	Q,$623;T	a2;V	ak;ah:U	E,E;V	a1;ai:U	E,E;V	a1;aj:U	E,E;V	a1;ak:W(M)(F*1),H;AN$2,H;y	am;C	20(G),H;A(F)(H*1),H;j	H,$624;w	al;C	16(G),H;A(F)(H*1),H;C	9992(H),N;W(N)(F*1),N;K	N,N;Y	al;R$9984,H;V	aq;al:U	L,L;V	ar;am:C	16(G),H;A(F)(H*1),H;C	12(G),N;A(F)(N*1),N;AH$624,N;C(H)(N*4),N;A	N,N;A(N)(F*1),N;I	N,$-1;T	ao;U	H,H;V	aq;an:U	E,E;V	a1;ao:C(N)(H*1),Q;C	16(Q),Q;A	Q,Q;B(F)(Q*1),Q;C(N)(H*1),L;j	Q,$624;T	ap;C(N)(H*1),Q;C	24(Q),Q;A	Q,Q;A(F)(Q*1),Q;K	Q,Q;Y	ar;ap:C(N)(H*1),N;C	12(N),N;A	N,N;A(N)(F*1),N;I	N,$-1;T	ao;U	H,H;aq:A	H,L;ar:K	L,L;Y	aw;C	8(L),H;W(H)(F*1),H;I	H,$4;T	av;A	L,H;A(H)(F*1),H;A	J,N;A	H,(F)(N*1);I	H,$624;AS	au;W(M)(F*1),H;AN$2,H;AG	as;C	16(G),H;A(F)(H*1),H;R$12,G;A(F)(G*1),G;AH$625,G;C(H)(G*4),G;A	G,G;A(G)(F*1),G;I	G,$-1;T	b1;U	G,G;V	b0;as:C	20(G),H;A(F)(H*1),H;j	H,$625;w	at;R$16,G;A(F)(G*1),G;C	10008(G),H;W(H)(F*1),H;K	H,H;Y	at;R$10000,G;V	b0;at:U	E,E;V	ax;au:U	E,E;V	a1;av:U	E,E;V	a1;aw:U	E,E;V	a1;ax:K	E,E;T	ay;U	E,E;V	a1;ay:C	8(E),G;W(G)(F*1),G;I	G,$4;Y	az;U	E,E;V	a1;az:A	E,G;A(G)(F*1),G;R$4,J;A	G,(F)(J*1);I	G,$2;Aq	CL;W	CL,E;V	a1;b0:A	G,E;V	ax;b1:C(G)(H*1),M;C	16(M),M;A	M,M;B(F)(M*1),M;C(G)(H*1),N;j	M,$625;T	b2;C(G)(H*1),M;C	24(M),M;A	M,M;A(F)(M*1),M;K	M,M;Y	b3;b2:C(G)(H*1),G;C	12(G),G;A	G,G;A(G)(F*1),G;I	G,$-1;T	b1;U	G,G;V	b0;b3:A	N,E;V	ax

TEXT ·Fn6593(SB),$112-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	80(E),Q;A	Q,96a;C-16(Q),L;A	L,80(E);C-4(Q),L;A	G,(F)(L*1);C	112(J),L;A(L)(F*1),L;C-1(L),S;I	S,$1;AK	a4;I	L,$1;Y	a3;I	L,$2;T	a8;I	M,$5;AO	a0;U	L,L;V	a8;a0:A	G,N;q(F)(N*1),N;C	2(G),L;A	L,L;W(L)(F*1),L;AH	L,N;K	N,N;Y	a1;U	L,L;V	a8;a1:C	3(G),N;W(N)(F*1),F;R$-5,F;W	DL,F;I	F,$252;y	a2;U	L,L;V	a8;a2:A	G,J;A	M,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn3066(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;AW	CL;W	CL,L;B	F,E;A	96a,Q;V	a8;a3:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B E,(f);P ·gcasmFwdFn9432(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a6;B	32(G),F;A	96a,H;C-8(H),N;A	N,100a;A	E,(F)(N*1);C-4(H),F
A	l1+12(FP),N
A	l2+16(FP),Q
C(Q)(N*1),M;R$-8,H;B	G,E
A	l3+20(FP),J
A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn9440(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;A	E,92a;B	32(F),G;A	100a,H;A(H)(G*1),J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn9433(SB)
B	m+0(FP),G
I	40(G),$0;T	a6;B	G,E;A	96a,Q;A	92a,L;V	a8;a4:I	L,$3;Y	a5;I	L,$4;T	a8;A	H,J;A$1,H;A$512,N;B E,(f);A J,8a;A G,12a;A M,16a;B H,24a;B N,32a;P ·gcasmFwdFn3655(SB);D 40a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;AW	CL;W	CL,L;B	F,E;A	96a,Q;V	a8;a5:A	H,J;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn4886(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:U	E,E
A E,r0+24(FP)
c
a7:K	E,E;AW	CL;W	CL,L;B	F,E;A	96a,Q;a8:A	Q,80(E);A	L,E
A E,r0+24(FP)
c

TEXT ·Fn6880(SB),$104-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	16(J),Q;A(Q)(F*1),J;C-1360(J),Q;A	Q,72a;C-83320(J),L;A	L,80a;C-83296(J),S;U	J,J;V	a1;a0:AA	J;R$4,S;a1:A	S,X;A(X)(F*1),Z;K	Z,Z;Y	a3;A	Z,Z;A(Z)(F*1),Z;R$93,Z;W(F)(Z*1),Z;I	Z,$1;T	a3;A	S,84a;B	X,88a;A	J,76a;A	J,G;A$9835855,M;A$17,H;A$43,N;A	L,J;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn6956(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a6;B	32(F),Q;I	E,$-1;T	a2;A	80a,H;A	H,M;A(M)(Q*1),M;R$148,M;q(M)(Q*1),M;I	M,$1;T	a5;B	F,E;A	72a,J;U	G,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11567(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),Q;B	E,F;a2:B	88a,L;A(Q)(L*1),L;A(L)(Q*1),L;R$93,L;t$0,(Q)(L*1);B	F,E
A	l1+12(FP),G
A	76a,J;A	80a,L;A	84a,S;B	Q,F;A	72a,Q;a3:I	J,$16383;T	a0;A	L,H;A(F)(H*1),H;R$148,H;q(F)(H*1),H;I	H,$1;T	a4;A	Q,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11567(SB)
B	m+0(FP),F
I	40(F),$0;T	a6
c
a4:C	8(G),E;A$3,(F)(E*1)
c
a5:
A	l1+12(FP),E
R$8,E;A$2,(Q)(E*1)
c
a6:
c

TEXT ·Fn7028(SB),$88-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B l2+16(FP),M
D l3+24(FP),H
B	32(E),F;A	80(E),M;C-32(M),N;A	N,80(E);C	20(H),N;A(N)(F*1),N;K	N,N;Y	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,l3+24(FP)
A	M,56a;C	8(H),Q;C	16(H),L;A(Q)(F*1),Q;A	Q,52a;A(L)(F*1),L;V	a2;a0:C	8(G),J;A$775,(F)(J*1);A	G,G;A	H,(F)(G*1);A	M,80(E);U	E,E
A E,r0+32(FP)
c
a1:A	Q,S;AI$2,S;n$16,S;s	S,L;R$32,L;AJ	N;a2:C	8(L),S;A	S,S;W(F)(S*1),X;K	X,X;Y	a5;A	L,68a;B	S,72a;A	N,60a;C-20(M),G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn6501(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a6;B	32(F),N;K	E,E;T	a3;A	56a,G;C-8(G),H;A$2,(N)(H*1);A$2,E;V	a4;a3:A	E,64a;A	56a,H;C-20(H),Q;A(Q)(N*1),M;R$-16,H
A	l0+8(FP),J
A	E,G;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn6502(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A	64a,J;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;B	32(E),N;A	56a,G;C-8(G),F;A(F)(N*1),F;A	F,E
B	m+0(FP),F
a4:C-16(G),H;B(N)(H*1),H;A	68a,M;A	M,Q;B	H,(N)(Q*1);B	72a,H;A	E,(N)(H*1);B	F,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+24(FP),H
A	52a,Q;A	M,L;B	N,F;A	56a,M;A	60a,N;a5:I	N,$1;T	a1;V	a0;a6:U	E,E
A E,r0+32(FP)
c

TEXT ·Fn7050(SB),$96-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
A	80(E),G;A	G,76a;C-4112(G),F;A	F,80(E);C-4096(G),F;A	F,84a;C-4100(G),H;A	M,J;A	F,G;A$4095,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn6487(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;B	32(F),H;K	E,E;AO	a0;A	76a,N;A$2,E;A$-1,G;V	ae;a0:A	76a,N;C-4096(N),Q;W(H)(Q*1),Q;I	Q,$42;Y	a2;I	Q,$45;Y	a1;A$2,E;A$-1,G;V	ae;a1:R$-4100,N;A(H)(N*1),M;A	84a,G;AH$1,G;AJ	M;B	F,E
A	l2+16(FP),J
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn6488(SB)
B	m+0(FP),F
I	40(F),$0;T	a3;B	32(F),H;A	76a,N;A$2,E;A$-1,G;V	ae;a2:B	F,E;B E,(f);P ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),F;A	84a,Q;AH$1,Q;V	a5;a3:U	E,E
A E,r0+32(FP)
c
a4:A	L,Q;a5:C	1(Q),L;A	Q,S;l	F,S;AE(S),S;W	R11B,X;I	X,$32;T	a6;A	L,Q;V	a5;a6:C-14(S),Z;I	Z,$-6;AS	a4;I	X,$43;T	a7;A$1,J;V	a8;a7:I	X,$45;T	a9;U	J,J;a8:A	L,X;l	F,X;AE(X),S;V	aa;a9:A	Q,L;A$1,J;aa:C-48(S),Q;I	Q,$9;AS	ab;AA	L;U	H,H;V	ai;ab:U	H,H;ac:A	H,Q;Ak	H;K	J,J;z	H,Q;K	Q,Q;AP	ad;A	E,72a;V	ag;ad:
A	l1+12(FP),J
A	J,M;A	E,(F)(M*1);A	76a,N;A$775,E;B	F,H;B	G,F;U	G,G;ae:
A	l1+12(FP),J
R$8,J;A	E,(H)(J*1);A	N,80(F);A	G,E
A E,r0+32(FP)
c
af:C-1(F),Q;B	E,G;ag:A	Q,80a;B	G,E
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),M
A	l3+20(FP),H
A	l4+24(FP),N
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn6532(SB);D 32a,E
B	m+0(FP),E
I	40(E),$0;T	a3;A	72a,J
A	l1+12(FP),G
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13301(SB);D 16a,E
B	m+0(FP),E
I	40(E),$0;T	a3;A	80a,F;I	F,$1;T	af;B	32(E),F;B	E,G;A	72a,E;V	ad;ah:AA	L;A	S,H;ai:C(H)(H*1),S;C(S)(S*4),S;s	Q,S;A	L,Q;l	F,Q;AE(Q),Q;R$-48,Q;I	Q,$10;AG	ah;A	S,H;V	ac

TEXT ·Fn7280(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),H;A(H)(F*1),H;K	H,H;T	a5;C	16(J),H;A(H)(F*1),H;R$-16,H;A	H,H;A(H)(F*1),H;K	H,H;T	a1;B	·_consts+392(SB),H;A(H)(F*1),H;K	H,H;Y	a0;R$16,H;A(H)(F*1),H;B	·_consts+400(SB),N;A(N)(F*1),F;I	F,H;Y	a3;a0:U	J,J;A$8521472,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a6
c
a1:R$48,H;A(H)(F*1),J;K	J,J;Y	a4
A	G,l1+12(FP)
A	J,52a;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;n$-8,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a6;B	32(G),F;C	16(E),H;A	60a,M;A	M,(F)(H*1);C	8(E),H;B$0,(F)(H*1);A	E,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a2;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	56a,E;B	64a,F;A	60a,M;a2:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	E,(F)(G*1);C(E)(M*1),E;C	20(E),E;A	E,E;t$0,(F)(E*1);a3:
c
a4:C	8(G),E;A$1,(F)(E*1)
c
a5:B E,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
c
a7:
c

TEXT ·Fn7323(SB),$56-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),H;A(H)(F*1),H;K	H,H;T	a2;C	16(J),H;A(H)(F*1),H;R$-32,H;A	H,H;A(F)(H*1),H;K	H,H;Y	a1;C	72(H),N;A(N)(F*1),N;K	N,N;Y	a1;I	N,$3;Y	a1;B	·_consts+408(SB),E;A(E)(F*1),E;I	E,H;Y	a0;C	188(H),E;A(E)(F*1),J;a0:C	32(J),E;A(E)(F*1),E;K	E,E;T	a6;V	a5;a1:U	J,J;A$9039604,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a3
c
a2:B E,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
c
a4:
c
a5:C	8(G),E;A$1,(F)(E*1)
c
a6:C	12(E),J;A(J)(F*1),J;K	J,J;Y	a7;A	J,H;W(F)(H*1),H;I	H,$1;T	a8;a7:R$32,E;A(E)(F*1),E;K	E,E;T	a6;V	a5;a8:C	104(J),E;A(E)(F*1),E;A	G,J;A	E,(F)(J*1);C	4(E),J;W(J)(F*1),J;AN$6,J;y	a9;C	8(G),E;A$6,(F)(E*1)
c
a9:A	E,E;AA(F)(E*1);C	8(G),E;A$262,(F)(E*1)
c

TEXT ·Fn7346(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),M;A	96(E),F;A	M,H;s	F,H;I	H,$65536;AO	a0;P Hp0(SB);V	a8;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,60a;B	32(E),F;C-16(M),H;A	H,80(E);C	28(J),N;A(N)(F*1),J;A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$9223099,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;I	E,$-1;Y	a5;B	32(F),N;B	·_consts+416(SB),Q;A(N)(Q*1),Q;I	Q,$2;T	a3;B	·_consts+424(SB),Q;A(Q)(N*1),Q;K	Q,Q;Y	a2;B	·_consts+432(SB),L;W(N)(L*1),L;K	L,L;Y	a1;A	60a,H;C-4(H),M;R$20,Q;l	N,Q;D(Q),Q;B	64(F),L;A(M)(N*1),G;j	L,Q;w	a7;B	56(F),M;u$4,Q;B(M)(Q*1),E;B	8(M)(Q*1),M;B	Ty7(SB),J;j	E,J;T	a6;B(M),H;B	F,E;A$27996956,J;B	M,F;k$-32;P	H;k$32
B	m+0(FP),H
I	40(H),$0;T	a4;B	32(H),G
A	l1+12(FP),F
R$8,F;K	E,E;A$3,E;A$2,J;z	J,E;A	E,(G)(F*1);B	H,F;V	a5;a1:B	F,E;U	J,J;A$2,G;A$8761821,M;A	J,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),E
A	l1+12(FP),G
R$8,G;A$2,(E)(G*1);V	a5;a2:B	F,E;U	J,J;A$8664051,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;V	a5;a3:B	F,E;U	J,J;A$8875370,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
c
a5:A	60a,E;A	E,80(F)
c
a6:B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:V	a8

TEXT ·Fn7349(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
A	80(E),M;A	96(E),F;A	M,H;s	F,H;I	H,$65536;AO	a0;P Hp0(SB);V	a8;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,60a;B	32(E),F;C-16(M),H;A	H,80(E);C	28(J),N;A(N)(F*1),J;A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$9223099,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;I	E,$-1;Y	a5;B	32(F),N;B	·_consts+416(SB),Q;A(N)(Q*1),Q;I	Q,$2;T	a3;B	·_consts+424(SB),Q;A(Q)(N*1),Q;K	Q,Q;Y	a2;B	·_consts+432(SB),L;W(N)(L*1),L;K	L,L;Y	a1;A	60a,H;C-4(H),M;R$32,Q;l	N,Q;D(Q),Q;B	64(F),L;A(M)(N*1),G;j	L,Q;w	a7;B	56(F),M;u$4,Q;B(M)(Q*1),E;B	8(M)(Q*1),M;B	Ty7(SB),J;j	E,J;T	a6;B(M),H;B	F,E;A$27996956,J;B	M,F;k$-32;P	H;k$32
B	m+0(FP),H
I	40(H),$0;T	a4;B	32(H),G
A	l1+12(FP),F
R$8,F;K	E,E;A$3,E;A$2,J;z	J,E;A	E,(G)(F*1);B	H,F;V	a5;a1:B	F,E;U	J,J;A$2,G;A$8734155,M;A	J,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),E
A	l1+12(FP),G
R$8,G;A$3,(E)(G*1);V	a5;a2:B	F,E;U	J,J;A$8664051,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a4;V	a5;a3:B	F,E;U	J,J;A$8875370,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
c
a5:A	60a,E;A	E,80(F)
c
a6:B	Ty1(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:V	a8

TEXT ·Fn745(SB),$104-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,76a;C-32(M),H;A	H,88a;A	H,80(E);C-8(M),H;A	H,92a;A$0,(F)(H*1);C	16(J),H;C	28(J),N;A(N)(F*1),J;C-16(M),N;C-4(M),Q;R$-16,M;A(H)(F*1),H;A	H,84a;A	Q,(F)(N*1);A$9223099,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;I	E,$-1;Y	a4;B	32(F),Q;A	84a,L;C-72(L),S;A	S,X;W(Q)(X*1),X;K	X,X;T	a0;B	F,E;U	J,J;A$9048417,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a2;V	a4;a0:A	S,80a;R$-68,L;A	L,L;A(L)(Q*1),J;A	76a,N;C-4(N),L;A(L)(Q*1),G;R$20,G;R$-8,N;B	F,E;U	M,M;A	M,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn22904(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a2;B	32(F),N;K	E,E;T	a1
A	l1+12(FP),E
R$8,E;A$3,(N)(E*1);V	a4;a1:A	92a,Q;A(Q)(N*1),Q;A	88a,H;A	H,L;A	Q,(N)(L*1);A	80a,J;A	E,G;A$8635152,M;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn743(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),G;A	92a,F;A(F)(G*1),J;B E,(f);A J,8a;P ·gcasmFwdFn22860(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
c
a3:B	32(G),E
A	l1+12(FP),F
R$8,F;A$2,(E)(F*1);B	G,F;a4:A	76a,E;A	E,80(F)
c

TEXT ·Fn7467(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,60a;C-32(M),H;A	H,80(E);C	28(J),N;A(N)(F*1),J;C-20(M),N;C-8(M),Q;A	Q,(F)(N*1);C-24(M),N;C-16(M),Q;A	Q,(F)(N*1);C-28(M),N;C-4(M),Q;A	Q,(F)(N*1);A	H,N;C-12(M),Q;A	Q,(F)(N*1);A$8549570,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;I	E,$-1;Y	a4;B	32(F),H
A	l0+8(FP),N
R$16,N;A(N)(H*1),N;C-68(N),Q;A	Q,Q;A(Q)(H*1),Q;K	Q,Q;Y	a2;R$-60,N;A	N,N;A(N)(H*1),L;K	L,L;T	a0;B	N,64a;A	Q,G;A(G)(H*1),J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn16179(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),H;B	64a,F;A	E,(H)(F*1);B	G,F;A	E,L;a0:A	60a,N;C-12(N),Q;A(Q)(H*1),G;R$-16,N;A(N)(H*1),M;B	F,E;A	L,J;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16171(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;B	32(F),G;K	E,E;Y	a1
A	l1+12(FP),E
R$8,E;A$2,(G)(E*1);V	a4;a1:
A	l1+12(FP),E
R$8,E;A$3,(G)(E*1);V	a4;a2:B	F,E;U	J,J;A$9022258,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
c
a4:A	60a,E;A	E,80(F)
c

TEXT ·Fn751(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),H;A(F)(H*1),H;K	H,H;T	a3;C	16(J),H;A(H)(F*1),H;C-68(H),N;A	N,N;A(N)(F*1),J;K	J,J;Y	a2;R$-72,H;A	H,H;W(F)(H*1),H;I	H,$1;T	a1
A	G,l1+12(FP)
B E,(f);A J,8a;P ·gcasmFwdFn22924(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;A	E,52a;A	E,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;n$-8,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),F;C	16(E),H;A	60a,M;A	M,(F)(H*1);C	8(E),H;B$0,(F)(H*1);A	E,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a0;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	52a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	56a,E;B	64a,F;A	60a,M;a0:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	E,(F)(G*1);C(E)(M*1),E;C	20(E),E;A	E,E;t$0,(F)(E*1)
c
a1:C	8(G),E;A$6,(F)(E*1);B	·_consts+72(SB),E;A(E)(F*1),E;A	G,G;A	E,(F)(G*1)
c
a2:U	J,J;A$9048417,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a4
c
a3:B E,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
c
a5:
c

TEXT ·Fn7594(SB),$96-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
AM	AL,(E);K	J,J;Y	a3
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
B	32(E),G;C	8(J),F;A(F)(G*1),G;A	G,76a;A$8688729,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	76a,J;A$8688729,G;A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);D 24a,E
B	m+0(FP),G
B	32(G),F;K	E,E;T	a0;U	E,E;V	a1;a0:A	E,H;A(H)(F*1),F;A	F,72a;B	G,E;A$8678763,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	72a,J;A$8678763,G;A	E,M
B	m+0(FP),E
B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);D 24a,E
B	m+0(FP),G
B	32(G),F;a1:K	E,E;Y	a3;C	8(E),Q;W(F)(Q*1),Q;I	Q,$6;Y	a2;I	Q,$7;T	a3;A	E,Q;A(F)(Q*1),Q;C	20(Q),L;A(F)(L*1),L;K	L,L;Y	a3;C	8(Q),S;R$16,Q;A(F)(S*1),S;A	S,68a;A(F)(Q*1),Q;V	a6;a2:A	E,Q;A(F)(Q*1),J;C	16(J),Q;A(F)(Q*1),F;K	F,F;Y	a3;R$20,J;B	G,E
A	l1+12(FP),G
A	l2+16(FP),M
A	l3+20(FP),H
A	l4+24(FP),N
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn7595(SB)
B	m+0(FP),F
I	40(F),$0;T	a4
c
a3:
c
a4:
c
a5:A	S,X;AI$2,X;n$16,X;s	X,Q;R$32,Q;AJ	L;a6:C	8(Q),X;A	X,X;W(F)(X*1),X;I	X,$6;T	a7;A	Q,X;A(F)(X*1),J;C	16(J),X;A(F)(X*1),X;K	X,X;Y	a7;A	Q,84a;A	L,80a;R$20,J;B	G,E
A	l1+12(FP),G
A	l2+16(FP),M
A	l3+20(FP),H
A	l4+24(FP),N
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn7595(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;B	E,G;A	84a,Q;A	80a,L;A	68a,S;a7:I	L,$1;T	a5;V	a3

TEXT ·Fn7728(SB),$96-36
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
D l4+24(FP),N
D l5+28(FP),Q
D l6+32(FP),L
B	32(E),F;C	8(J),X;A	X,84a;A$1,(F)(X*1);U	G,G;A	L,S;A	G,L;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A L,32a;A S,36a;P ·gcasmFwdFn7710(SB)
B	m+0(FP),E
I	40(E),$0;T	a2;B	32(E),G
A	l1+12(FP),F
A	F,F;A(F)(G*1),F;C	16(F),H;A(H)(G*1),H;B	·_consts+440(SB),M;A(M)(G*1),M;I	M,H;Y	a3;C	16(M),N;W(N)(G*1),N;AN$0,N;y	a1;C	312(H),N;A(G)(N*1),N;K	N,N;T	a0;U	N,N;V	a7;a0:C	328(H),Q;A(G)(Q*1),Q;AJ	N;V	ae;a1:A	H,J;V	a5;a2:
c
a3:C	512(F),G;a4:A	G,80a;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),E
A	l0+8(FP),G
A	G,G;B(E)(G*1),G;A	84a,F;A(F)(E*1),F;A	80a,J;C	8(J),H;A	F,(E)(H*1);A	J,F;B	G,(E)(F*1)
c
a5:R$8,H;A(H)(G*1),H;I	H,M;AW	R8B;W	R8B,N;Y	a6;K	H,H;T	a5;a6:A	J,H;a7:K	N,N;T	a3;B	·_consts+448(SB),M;A(M)(G*1),M;I	M,H;Y	a8;C	16(M),N;W(N)(G*1),N;AN$0,N;y	aa;C	312(H),N;A(G)(N*1),N;K	N,N;Y	a8;R$328,H;A(G)(H*1),H;AJ	N;V	ac;a8:C	40(F),H;W(H)(G*1),H;R$32,F;I	H,$10;Y	a9;A	F,G;V	a4;a9:A	F,F;A(F)(G*1),G;R$8,G;V	a4;aa:R$8,H;A(H)(G*1),H;I	H,M;Y	a8;K	H,H;T	aa;V	a8;ab:R$4,H;AJ	N;ac:A	H,Q;A(Q)(G*1),Q;I	Q,M;Y	a8;K	N,N;T	ab;V	a8;ad:R$4,Q;AJ	N;ae:A	Q,L;A(L)(G*1),L;I	L,M;AW	R10B;W	R10B,L;Y	af;K	N,N;T	ad;A	H,J;A	L,N;V	a6;af:A	H,J;A	L,N;V	a6

TEXT ·Fn7825(SB),$88-24
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
B	32(E),F;A	80(E),N;A	N,52a;C-16(N),Q;A	Q,80(E);A	M,M;C	8(J),Q;W(Q)(F*1),Q;A(M)(F*1),M;A	M,48a;I	Q,$6;T	a0;A	J,Q;A(Q)(F*1),Q;U	J,J;V	a1;a0:B E,(f);A J,8a;P ·gcasmFwdFn13655(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),F;A	E,Q;A	Q,J;B	G,E;a1:A	Q,56a;A	J,60a;C	16(Q),G;A	G,68a;A(G)(F*1),J;B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),F;A	52a,H;C-4(H),M;A	M,64a;A	E,(F)(M*1)
A	l3+20(FP),J
R$100,J;C-4(H),F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13516(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),F;A	48a,H;R$8,H;A(H)(F*1),H;A	64a,N;A(N)(F*1),J
A	l1+12(FP),N
C(H)(N*8),Q;C-8(Q),Q;A	Q,Q;A	J,(F)(Q*1);A	68a,Q;A(Q)(F*1),M;C(H)(N*8),H;C-4(H),H;A	H,H;A	M,(F)(H*1);K	M,M;Y	a2;B	F,72a;A	56a,G;R$20,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),E
B	72a,F;a2:A	60a,J;K	J,J;Y	a5;C	4(J),G;W(G)(F*1),G;AN$6,G;AG	a5;A	J,G;A(G)(F*1),H;C-1(H),M;A	M,(F)(G*1);I	H,$1;T	a5;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
c
a4:B	G,E;a5:A	52a,G;A	G,80(E)
c

TEXT ·Fn7853(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),H;A	H,56a;C-48(H),N;A	N,68a;A	N,80(E);C-8(H),Q;B$0,(F)(Q*1);C-16(H),Q;A	Q,76a;B$0,(F)(Q*1);C-24(H),L;A	L,72a;B$0,(F)(L*1);C-32(H),S;B$0,(F)(S*1);C	8(J),S;W(S)(F*1),S;I	S,$6;T	a0;A	J,S;A(S)(F*1),S;U	J,J;V	a1;a0:B E,(f);A J,8a;P ·gcasmFwdFn13655(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),F;A	56a,H
A	l2+16(FP),M
A	E,S;A	S,J;B	G,E;a1:A	S,60a;A	J,64a;C	128(M),N;A(N)(F*1),M;C-32(H),J;A	S,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn7863(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a4;B	32(F),H;K	E,E;Y	a2;A	76a,G;B(G)(H*1),G
A	l1+12(FP),M
C	8(M),N;B	G,(H)(N*1);A	72a,G;B(G)(H*1),G;A	M,M;B	G,(H)(M*1);V	a3;a2:A	68a,M;A	M,N;A	60a,Q;R$20,Q;A	Q,(H)(N*1);B	F,E
A	l2+16(FP),J
A$8545550,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn7818(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),H;B	E,F;a3:A	64a,J;K	J,J;Y	a6;C	4(J),G;W(H)(G*1),G;AN$6,G;AG	a6;A	J,G;A(H)(G*1),M;C-1(M),N;A	N,(H)(G*1);I	M,$1;T	a6;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
c
a5:B	G,F;a6:A	56a,E;A	E,80(F)
c

TEXT ·Fn7880(SB),$136-12
O
B m+0(FP),E
D l0+8(FP),J
B	32(E),F;A	80(E),N;A	N,112a;C-16(N),Q;A	Q,80(E);C	16(J),L;A(L)(F*1),L;B	·_consts+456(SB),S;A(S)(F*1),G;I	G,L;Y	a2
A	J,l0+8(FP)
A	Q,88a;A	L,J;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13700(SB);D 16a,E;AN$0,E;y	a0;A$28091028,E;V	a1;a0:A$28091152,E;a1:
B	m+0(FP),Q
B	32(Q),F;A	E,L;A(L)(F*1),G;B	Q,E
A	l0+8(FP),J
A	88a,Q;a2:B	·_consts+336(SB),L;A(F)(L*1),L;R$124,L;A(L)(F*1),M;U	H,H;A	Q,N;A	J,F;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11639(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a3;K	E,E;Y	a4;B	32(F),H;C	8(E),N;W(N)(H*1),N;I	N,$7;T	a4;A	E,N;A(N)(H*1),N;C	20(N),Q;A(Q)(H*1),Q;K	Q,Q;Y	a4;C	8(N),L;R$16,N;A(H)(L*1),L;A	L,108a;A(N)(H*1),N;V	a6;a3:
c
a4:A	112a,E;A	E,80(F)
c
a5:A	L,S;AI$2,S;n$16,S;s	S,N;R$32,N;AJ	Q;a6:C	8(N),S;A	S,S;W(H)(S*1),S;I	S,$7;T	ae;A	N,96a;A	Q,80a;A	N,S;B	·_consts+336(SB),X;A(H)(X*1),X;R$32,X;A(X)(H*1),G;A	G,104a;C	8(G),X;B(H)(X*1),Z;A(H)(S*1),S;Ag	Z,Z;T	a7;A	S,76a;A	X,116a;B	F,E;A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),H;A	116a,G;B(H)(G*1),Z;A	104a,G;B	E,F;A	96a,N;A	80a,Q;A	108a,L;A	76a,S;a7:C	16(S),X;A(H)(X*1),X;R$12,S;A(S)(H*1),S;AH	Z,S;C(X)(S*4),S;A	S,S;A(S)(H*1),S;I	S,$-1;T	a8;U	S,S;V	ad;a8:C(X)(S*1),d;C	24(d),d;A	d,d;A(d)(H*1),d;R	X,S;I	d,G;Y	ad;A	X,84a;B	Z,120a;a9:C	16(S),E;B(H)(E*1),E;j	E,Z;T	aa;K	d,d;Y	aa;C	16(d),E;A(H)(E*1),M;C	16(G),E;A(H)(E*1),E;I	E,M;T	aa;A	S,92a;C	20(d),J;R$20,G;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);D 24a,E
B	m+0(FP),F
B	32(F),H;K	E,E;Y	ac;A	104a,G;A	96a,N;A	80a,Q;A	108a,L;A	92a,S;A	84a,X;B	120a,Z;aa:R$12,S;A(S)(H*1),S;I	S,$-1;Y	ab;C(S)(X*1),d;C	24(d),d;A	d,d;A(H)(d*1),d;R	X,S;I	d,G;T	a9;V	ad;ab:U	S,S;V	ad;ac:A	96a,N;A	80a,Q;A	108a,L;A	92a,S;ad:K	S,S;Y	ae;A	S,100a;B	F,E;A	S,J;B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),H;A	100a,F;C	8(F),N;A$7,(H)(N*1);A	F,F;A$23707240,(H)(F*1);B	E,F;A	96a,N;A	80a,Q;A	108a,L;ae:I	Q,$1;T	a5;V	a4

TEXT ·Fn8041(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,60a;C-16(M),H;A	H,80(E);C	28(J),N;A(N)(F*1),J;A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$8391991,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a0;I	E,$-1;Y	a4;B	32(F),N
A	l0+8(FP),Q
R$16,Q;A(Q)(N*1),J;C	16(J),Q;A(Q)(N*1),Q;R$4,Q;A(Q)(N*1),G;A	60a,Q;R$-4,Q;A(Q)(N*1),M;R$-56,J;B	F,E;U	H,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn8042(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
c
a1:
A	l1+12(FP),G
I	E,G;Y	a4;B	32(F),J;C	8(E),H;A(H)(J*1),H;K$65280,H;Y	a3;W	SIB,H;I	H,$10;T	a2;A	E,E;A(E)(J*1),E;C	17(E),H;W(J)(H*1),H;R$8,E;K	H,H;Y	a3;a2:A	E,H;A(J)(H*1),H;AA(J)(H*1);a3:A	E,H;B(J)(H*1),H;R$8,E;A(E)(J*1),E;C	8(G),M;A	E,(J)(M*1);A	G,E;B	H,(J)(E*1);a4:A	60a,E;A	E,80(F)
c

TEXT ·Fn8047(SB),$72-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,56a;C-32(M),H;A	H,60a;A	H,80(E);C	28(J),H;A(H)(F*1),J;C-16(M),H;C-4(M),N;A	N,(F)(H*1);R$-16,M;A$8391991,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a1;I	E,$-1;Y	a2;B	32(F),N
A	l0+8(FP),Q
R$16,Q;A(Q)(N*1),G;C-32(G),Q;A	Q,Q;A(Q)(N*1),Q;AN$25,Q;y	a0;A	G,E;V	a6;a0:A	G,E;V	a3;a1:
c
a2:A	56a,E;A	E,80(F)
c
a3:AN$24,Q;AG	a4;C-48(G),Q;A	Q,Q;W(N)(Q*1),Q;I	Q,$8;Y	a4;A	56a,Q;R$-4,Q;A(Q)(N*1),H;A$1,J;A	E,G;U	M,M;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn8044(SB)
B	m+0(FP),F
I	40(F),$0;T	a1;V	a2;a4:C	16(E),H;A(H)(N*1),H;R$4,H;A(H)(N*1),H;A	60a,M;A	M,Q;A	H,(N)(Q*1);B	F,E;U	J,J;A$9085711,G;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	a1;V	a2;a5:A	Q,G;a6:C-56(G),Q;A	Q,Q;A(Q)(N*1),Q;C-32(Q),L;A	L,L;A(L)(N*1),L;AN$25,L;AG	a5;A	Q,G;A	L,Q;V	a3

TEXT ·Fn8053(SB),$104-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;C-32(M),H;A	H,80(E);C-16(M),N;B$0,(F)(N*1);B	·_consts+464(SB),Q;A(Q)(F*1),Q;C-20(M),L;A	Q,(F)(L*1);C	28(J),Q;A(Q)(F*1),S;K	S,S;Y	a4
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,80a;A	N,92a;A	L,88a;A	Q,84a;C-24(M),N;C-20(M),Q;A	Q,(F)(N*1);C-28(M),N;C-16(M),Q;A	Q,(F)(N*1);A	H,N;C-4(M),Q;A	Q,(F)(N*1);A	S,J;A$9320316,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;I	E,$-1;T	a0;B	F,E;A	80a,M;V	a4;a0:B	32(F),Q
A	l0+8(FP),J
C	16(J),L;A	84a,S;A(S)(Q*1),X;A(L)(Q*1),G;I	X,$3;AG	a1;A	88a,L;A(L)(Q*1),L;C-4(G),Z;A	Z,Z;A	L,(Q)(Z*1);A(S)(Q*1),X;a1:A	92a,L;q(Q)(L*1),H;B	H,(Q)(L*1);A	80a,L;R$-4,L;A(L)(Q*1),M;R$16,J;R$-56,G;I	X,$1;AW	R9B;W	R9B,N;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;B H,24a;A N,32a;P ·gcasmFwdFn8054(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:B	F,E;A	80a,M;a4:A	M,80(E)
c

TEXT ·Fn819(SB),$104-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),M;A	M,80a;C-32(M),H;A	H,80(E);C-9(M),N;A	N,92a;t$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;A	H,N;C-4(M),Q;A	Q,(F)(N*1);C-28(M),N;C-8(M),Q;A	Q,(F)(N*1);C-24(M),N;C-9(M),Q;A	Q,(F)(N*1);A$9136247,G;A	H,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a2;I	E,$-1;Y	a5;B	32(F),L;A	92a,S;W(L)(S*1),S;A	80a,X;C-4(X),Z;B	·_consts+80(SB),d;A(d)(L*1),d;A(Z)(L*1),G;K	S,S;A$8,H;A$9,L;z	L,H;K	d,d;T	a0;A	G,76a;A	H,84a;B	F,E;B E,(f);P ·gcasmFwdFn11243(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),F;l	·_consts+80(SB),F;A	E,(F);A	76a,G
B	m+0(FP),F
A	84a,H;A	E,d;a0:B	F,E;U	J,J;A$9137603,M;A	J,N;A	d,Q;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn863(SB);D 32a,E
B	m+0(FP),F
I	40(F),$0;T	a2;K	E,E;T	a1;B	32(F),E
A	l1+12(FP),G
A$2,J;V	a4;a1:A	E,88a;A	E,J;B	F,E;B E,(f);A J,8a;P ·gcasmFwdFn11228(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a2;A	E,72a;B	G,E;A	88a,J;A$3,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11207(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:B	32(F),E
A	l1+12(FP),G
A	G,J;A	72a,H;A	H,H;B	H,(E)(J*1);A$4,J;a4:R$8,G;A	J,(E)(G*1);a5:A	80a,E;A	E,80(F)
c

TEXT ·Fn8190(SB),$48-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;A	H,32a;C-16(H),M;A	M,80(E);C	28(J),M;A(F)(M*1),M;K	M,M;Y	a0;B E,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;V	a3;a0:
A	G,l1+12(FP)
C	16(J),G;A(G)(F*1),G;A	G,36a;B E,(f);P ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a3;B	32(G),F
A	l1+12(FP),J
C	8(J),H;A$775,(F)(H*1);A	J,H;A	E,(F)(H*1);A	36a,H;C-4060(H),M;A	M,M;W(M)(F*1),M;A	32a,N;C-1(N),Q;t$0,(F)(Q*1);C-2(N),Q;t	DIB,(F)(Q*1);C-4059(H),M;A	M,M;W(M)(F*1),M;C-3(N),Q;t$0,(F)(Q*1);C-4(N),Q;t	DIB,(F)(Q*1);R$-4056,H;A	H,H;A(H)(F*1),H;I	H,$-1;Y	a1;C-5(N),M;t$0,(F)(M*1);V	a2;a1:U	H,H;a2:C-6(N),M;t	SIB,(F)(M*1);C-2(N),F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11571(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;A	32a,G;R$-4,G
A	l1+12(FP),J
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11571(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;A	32a,G;R$-6,G
A	l1+12(FP),J
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11571(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	32a,E;A	E,80(G)
c

TEXT ·Fn8216(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	96(J),H;A(H)(F*1),J;C	24(J),H;B(F)(H*1),F;n$3840,F;j	F,$256;T	a1;R$68,J;A	J,48a;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,60a;C	28(E),J;n$-8,J
B	m+0(FP),E
B E,(f);A J,8a;P ·gcasmFwdFn11462(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a2;B	32(G),F;C	16(E),H;A	60a,M;A	M,(F)(H*1);C	8(E),H;B$0,(F)(H*1);A	E,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a0;A	E,56a;B	F,64a;C	20(E),J;B	G,E;A	48a,G;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB);A	56a,E;B	64a,F;A	60a,M;a0:
A	l1+12(FP),G
A	G,J;A	E,(F)(J*1);C(E)(M*1),E;C	20(E),E;A	E,E;t$0,(F)(E*1);V	a5;a1:A	J,52a;B E,(f);A J,8a;P ·gcasmFwdFn8125(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
c
a3:I	E,$-1;Y	a7;B	32(G),E;A	52a,G;R$16,G;A(G)(E*1),G
A	l1+12(FP),F
A	F,J;A	G,(E)(J*1);C	4(G),J;W(E)(J*1),J;AN$6,J;y	a4;A	F,G;B	E,F;A$6,E;V	a6;a4:A	G,G;AA(E)(G*1);A	F,G;B	E,F;a5:A$262,E;a6:R$8,G;A	E,(F)(G*1);a7:
c

TEXT ·Fn8629(SB),$16-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	32(J),H;B(H)(F*1),M;C	24(J),N;C	24(G),Q;C	16(J),L;C	8(J),S;C	8(G),X;A	J,J;C	32(G),Z;B(Z)(F*1),d;B	d,(F)(H*1);B(N)(F*1),H;B(Q)(F*1),d;B	d,(F)(N*1);B(L)(F*1),N;C	16(G),d;A	d,4a;B(d)(F*1),d;B	d,(F)(L*1);B(S)(F*1),L;B(X)(F*1),d;B	d,(F)(S*1);B(J)(F*1),S;A	G,G;B(G)(F*1),d;B	d,(F)(J*1);A	80(E),E;C-8(E),J;B	M,(F)(J*1);C-16(E),J;B	H,(F)(J*1);C-24(E),H;B	N,(F)(H*1);C-32(E),N;B	L,(F)(N*1);R$-40,E;B	S,(F)(E*1);B	M,(F)(Z*1);B(J)(F*1),J;B	J,(F)(Q*1);B(H)(F*1),J;A	4a,H;B	J,(F)(H*1);B(N)(F*1),J;B	J,(F)(X*1);B(E)(F*1),E;B	E,(F)(G*1)
c

TEXT ·Fn8748(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),G;A	G,64a;C-96(G),N;A	N,80(E);C-8(G),N;B$0,(F)(N*1);C-16(G),N;B$0,(F)(N*1);C-24(G),N;B$0,(F)(N*1);C-32(G),N;B$0,(F)(N*1);C	28(J),N;A(F)(N*1),N;C-84(G),Q;A$0,(F)(Q*1);I	N,$1;Y	a0;A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;A$1,J;U	G,G;A	G,M;A	G,H;A	G,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;V	a3;a0:A	Q,76a;R$48,J;A	J,68a;C-80(G),F;C-32(G),M;A	M,72a;C-84(G),H;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11608(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;B	32(F),Q;K	E,E;T	a2;B	·_consts+472(SB),H;A(H)(Q*1),J;K	J,J;Y	a1;B	F,E;A	72a,G;A$6653,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13517(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;B	E,F;a1:B	F,E;A	72a,J;B E,(f);A J,8a;P ·gcasmFwdFn11603(SB)
B	m+0(FP),G
I	40(G),$0;T	a3;B	G,F;V	a4;a2:A	76a,L;A(L)(Q*1),M;K	M,M;A$9,J;A$2,Q;z	Q,J;A$12,H;A$0,Q;z	Q,H;B	F,E;A$1,G;A	68a,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
c
a4:A	64a,E;A	E,80(F)
c

TEXT ·Fn8775(SB),$64-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),G;A	G,48a;C-16(G),H;A	H,80(E);C	28(J),N;A(N)(F*1),N;K	N,N;T	ab;C	16(J),N;A(N)(F*1),N;C	56(N),Q;W(Q)(F*1),Q;I	Q,$9;T	aa;B	·_consts+376(SB),Q;A(Q)(F*1),Q;R$48,N;A(N)(F*1),N;C	16(N),L;A(L)(F*1),L;I	L,Q;Y	a6;B	·_consts+488(SB),M;A(M)(F*1),M;K	M,M;T	a0;U	M,M;V	a5;a0:C	12(M),N;A(N)(F*1),N;A	N,Q;W(Q)(F*1),Q;I	Q,$1;Y	a2;A	M,M;A(M)(F*1),M;C	24(M),L;W(L)(F*1),L;n$252,L;I	L,$204;T	a1;B	·_consts+496(SB),L;A(L)(F*1),L;R$16,M;A(M)(F*1),M;C(L)(M*4),M;A	M,M;A(M)(F*1),N;A	N,M;W(M)(F*1),Q;a1:I	Q,$1;T	a3;a2:C	8(N),M;A(M)(F*1),M;R$20,M;V	a5;a3:I	Q,$2;T	a4;C	8(N),M;A(M)(F*1),M;C	20(M),N;K	M,M;A$8749315,M;z	N,M;V	a5;a4:U	M,M;a5:A	H,N;A	M,(F)(N*1);A$9049063,J;A	H,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn13878(SB)
B	m+0(FP),F
I	40(F),$0;T	ad;V	ac;a6:C	20(N),H;A(H)(F*1),H;C	100(H),N;W(N)(F*1),N;AN$6,N;AG	a7;U	J,J;A$9052618,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	ad;V	ac;a7:C	104(H),G;A(G)(F*1),J;A	J,52a;B E,(f);A J,8a;P ·gcasmFwdFn13501(SB)
B	m+0(FP),E
I	40(E),$0;T	ad;B	32(E),G;B	·_consts+480(SB),F;A(F)(G*1),J;A	52a,F;I	J,F;Y	a8;B	E,F;V	ac;a8:K	F,F;Y	a9;B E,(f);A J,8a;P ·gcasmFwdFn13499(SB)
B	m+0(FP),G
I	40(G),$0;T	ad;B	32(G),E;B	E,F;B	G,E;B	F,G;a9:l	·_consts+480(SB),G;A$0,(G);B	E,F;V	ac;aa:U	J,J;A$9052618,G;A	J,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;T	ad;V	ac;ab:B E,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;T	ad;B	G,F;ac:A	48a,E;A	E,80(F)
c
ad:
c

TEXT ·Fn8801(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),H;A(F)(H*1),H;I	H,$1;T	a5
A	G,l1+12(FP)
C	56(J),H;W(F)(H*1),H;R$48,J;A	J,72a;I	H,$6;T	a0;A	J,H;A(H)(F*1),H;V	a1;a0:A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a7;K	E,E;Y	a4;B	32(F),G;A	E,H;B	G,F
B	m+0(FP),E
a1:A	H,76a;C	16(H),G;A(G)(F*1),G;A	G,68a;C	20(H),J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	68a,G;I	E,G;T	a3;K	G,G;Y	a2
B	m+0(FP),E
A	76a,J;B E,(f);A J,8a;P ·gcasmFwdFn8800(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a7;B	32(G),G
A	l1+12(FP),F
A	F,J;A	E,(G)(J*1);R$4,E;A(E)(G*1),E;R$8,F;K$64,E;A$262,E;A$6,J;z	J,E;A	E,(G)(F*1)
c
a2:
B	m+0(FP),E
B	32(E),E
A	l1+12(FP),G
C	8(G),F;A$6,(E)(F*1);B	·_consts+72(SB),F;A(F)(E*1),F;A	G,G;A	F,(E)(G*1)
c
a3:
B	m+0(FP),F
a4:B	F,E;A$9,G;A$1,F;A$16,J;A	72a,H;V	a6;a5:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a7;A$1,G;U	F,F;U	J,J;U	H,H;a6:U	M,M;A	H,N;A	J,H;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a7
c
a7:
c

TEXT ·Fn8804(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;A	80(E),H;A	H,64a;C-16(H),N;A	N,80(E);C	28(J),N;A(F)(N*1),N;I	N,$1;T	a3;C	56(J),N;W(F)(N*1),N;R$48,J;I	N,$4;T	a0;A	J,J;B(F)(J*1),J;C-8(H),M;B	J,(F)(M*1);V	a1;a0:
A	G,l1+12(FP)
A	J,68a;C-8(H),G;A$1,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a6;K	E,E;Y	a2;B	32(F),E
A	l1+12(FP),G
A	64a,H;B	E,J;B	F,E;B	J,F;a1:B	·_consts+360(SB),J;A$0,(F)(J*1);R$8,G;A$3,(F)(G*1);V	a5;a2:B	F,E;A$9,G;A$1,F;A	68a,J;V	a4;a3:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a6;A$1,G;U	F,F;U	J,J;a4:U	M,M;A	M,H;A	J,N;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a6;B	F,E;A	64a,H;a5:A	H,80(E)
c
a6:
c

TEXT ·Fn8823(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),Q;A(Q)(F*1),Q;I	Q,$1;T	a3;C	56(J),Q;W(F)(Q*1),Q;C	48(J),L;I	Q,$9;T	a2
A	G,l1+12(FP)
B	·_consts+376(SB),H;A(H)(F*1),H;A	L,N;A(N)(F*1),N;C	16(N),Q;A(Q)(F*1),Q;I	H,Q;Y	a0;B	·_consts+384(SB),H;A(H)(F*1),H;I	H,Q;T	a1;a0:C	20(N),G;A(G)(F*1),G;A	G,68a;B E,(f);P ·gcasmFwdFn11185(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;A	68a,J;B E,(f);A J,8a;P ·gcasmFwdFn11223(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a5;A	E,76a;B	G,E;A	68a,J;B E,(f);A J,8a;P ·gcasmFwdFn11188(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;B	32(G),E
A	l1+12(FP),G
R$8,G;A	76a,F;K	F,F;A$3,F;A$2,J;z	J,F;A	F,(E)(G*1)
c
a1:A	L,72a;A$1,J;A$8987137,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11510(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),F;A	72a,L;a2:l	·_consts+392(SB),F;I(F),$0;A$9,F;A$1,Q;z	Q,F;A$14,Q;A$0,M;z	M,Q;A$1,G;V	a4;a3:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;U	M,M;A$1,F;U	G,G;U	Q,Q;U	L,L;a4:A	F,J;A	Q,H;A	L,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a5
c
a5:
c

TEXT ·Fn8831(SB),$88-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),Q;A(Q)(F*1),Q;I	Q,$1;T	a3;C	56(J),Q;W(F)(Q*1),Q;C	48(J),L;I	Q,$9;T	a2
A	G,l1+12(FP)
B	·_consts+376(SB),H;A(H)(F*1),H;A	L,N;A(N)(F*1),N;C	16(N),Q;A(Q)(F*1),Q;I	H,Q;Y	a0;B	·_consts+384(SB),H;A(H)(F*1),H;I	H,Q;T	a1;a0:C	20(N),G;A(G)(F*1),G;A	G,72a;B E,(f);P ·gcasmFwdFn11185(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;A	72a,J;B E,(f);A J,8a;P ·gcasmFwdFn11228(SB);D 16a,E
B	m+0(FP),G
I	40(G),$0;T	a5;A	E,68a;B	G,E;A	72a,J;B E,(f);A J,8a;P ·gcasmFwdFn11188(SB)
B	m+0(FP),G
I	40(G),$0;T	a5;B	32(G),E
A	l1+12(FP),G
C	8(G),F;A$4,(E)(F*1);A	G,G;A	68a,F;A	F,F;B	F,(E)(G*1)
c
a1:A	L,76a;A$1,J;A$8987137,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11510(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),F;A	76a,L;a2:l	·_consts+392(SB),F;I(F),$0;A$9,F;A$1,Q;z	Q,F;A$14,Q;A$0,M;z	M,Q;A$1,G;V	a4;a3:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;U	M,M;A$1,F;U	G,G;U	Q,Q;U	L,L;a4:A	F,J;A	Q,H;A	L,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a5
c
a5:
c

TEXT ·Fn9240(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),Q;A(Q)(F*1),Q;I	Q,$1;T	a3;C	56(J),Q;W(F)(Q*1),Q;C	48(J),L;I	Q,$9;T	a2
A	G,l1+12(FP)
B	·_consts+376(SB),H;A(H)(F*1),H;A	L,N;A(N)(F*1),N;C	16(N),Q;A(Q)(F*1),Q;I	H,Q;Y	a0;B	·_consts+384(SB),H;A(H)(F*1),H;I	H,Q;T	a1;a0:C	20(N),G;A(G)(F*1),G;A	G,64a;B E,(f);P ·gcasmFwdFn11185(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;A	64a,J;A$6,G;U	M,M;A$1,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11214(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a5;B	32(F),G
A	l1+12(FP),H
R$8,H;K	E,E;A$3,M;A$2,N;z	N,M;A	M,(G)(H*1);B	F,E;A	64a,J;B E,(f);A J,8a;P ·gcasmFwdFn11188(SB)
B	m+0(FP),G
I	40(G),$0;T	a5
c
a1:A	L,68a;A$1,J;A$8987137,G;U	M,M;B E,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11510(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;B	32(E),F;A	68a,L;a2:l	·_consts+392(SB),F;I(F),$0;A$9,F;A$1,Q;z	Q,F;A$14,Q;A$0,M;z	M,Q;A$1,G;V	a4;a3:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a5;U	M,M;A$1,F;U	G,G;U	Q,Q;U	L,L;a4:A	F,J;A	Q,H;A	L,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a5
c
a5:
c

TEXT ·Fn9345(SB),$96-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;C	28(J),Q;A(F)(Q*1),Q;I	Q,$2;T	a7
A	G,l1+12(FP)
A	M,l2+16(FP)
C	56(J),Q;W(Q)(F*1),Q;C	48(J),L;I	Q,$6;T	a0;A	L,Q;A(Q)(F*1),Q;V	a2;a0:
A	J,l0+8(FP)
A	L,84a;A	L,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;T	a1;A$1,E;A	84a,G;V	a6;a1:B	32(F),Q
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
B	Q,F;A	E,Q
B	m+0(FP),E
a2:C	72(J),L;W(L)(F*1),L;R$64,J;I	L,$6;T	a3;A	J,L;A(F)(L*1),L;V	a4;a3:A	J,76a;A	Q,80a;A$2,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;Y	a5;B	32(F),Q
A	l2+16(FP),M
A	E,L;B	Q,F
B	m+0(FP),E
A	80a,Q;a4:C	16(Q),S;A(S)(F*1),G;C	16(L),S;A(S)(F*1),H;C	20(Q),J;C	20(L),F;A	M,N;A	F,M;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn9360(SB);D 32a,E
B	m+0(FP),F
B	32(F),F
A	l1+12(FP),Q
C	8(Q),L;A$4,(F)(L*1);A	Q,Q;D	E,L;B	L,(F)(Q*1)
c
a5:A$2,E;A	76a,G;a6:A$9,J;A$4,H;V	a8;a7:A$2,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;B	E,F;A$1,J;U	E,E;U	H,H;U	G,G;a8:U	M,M;A	G,N;A	E,G;B	F,E;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a9
c
a9:
c

TEXT ·Fn9423(SB),$56-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;R$28,J;A(F)(J*1),J;K	J,J;T	a3;B	·_consts+504(SB),J;A(J)(F*1),J;K	J,J;T	a0;A$28087776,J;a0:K	J,J;Y	a1;C	8(J),H;W(H)(F*1),H;AN$2,H;y	a2;a1:C	8(G),E;A$7,(F)(E*1);A	G,E;A$23707240,(F)(E*1);V	a5;a2:
A	G,l1+12(FP)
A	J,44a;B E,(f);P ·gcasmFwdFn13254(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a4;B	32(G),F
A	l1+12(FP),H
C	8(H),M;A$775,(F)(M*1);A	H,H;A	E,(F)(H*1);A	E,J;B	G,E;B E,(f);A J,8a;P ·gcasmFwdFn13263(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;A	44a,H;C	20(H),M;A(M)(F*1),M;K	M,M;Y	a5;R$16,H;A(H)(F*1),H;R$24,H;AI$5,M;V	a7;a3:B E,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;T	a4
c
a4:
c
a5:
c
a6:R$-32,M;R$32,H;a7:C-16(H),N;A	N,N;W(F)(N*1),N;K	N,N;Y	a9;A	H,N;A(F)(N*1),G;K	G,G;Y	a9;A	H,40a;A	M,36a;C	4(G),N;W(N)(F*1),N;AN$6,N;AG	a8;A	G,N;AA(F)(N*1);a8:
A	l1+12(FP),J
B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11570(SB)
B	m+0(FP),E
I	40(E),$0;T	a4;B	32(E),F;A	40a,H;A	36a,M;a9:I	M,$32;T	a6;V	a5

TEXT ·Fn9429(SB),$104-12
O
B m+0(FP),E
D l0+8(FP),J
A	80(E),G;C-16(G),F;C	16(J),H;l	32(E),H;A	F,80(E);W(H),H;K	H,H;Y	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,72a;A	F,80a;B E,(f);P ·gcasmFwdFn11437(SB);D 8a,E
B	m+0(FP),G
I	40(G),$0;T	a3;A	E,84a;B	32(G),F;C	16(E),Q;A$7,(F)(Q*1);C	8(E),Q;B$0,(F)(Q*1);A	E,Q;B	Q,88a;B$94489280513,L;B	L,(F)(Q*1);C	27(E),Q;t$0,(F)(Q*1);B	·_consts+512(SB),Q;A(Q)(F*1),Q;C	20(E),L;A	Q,(F)(L*1);B	·_consts+520(SB),Q;A(Q)(F*1),Q;C	23(E),L;A	Q,(F)(L*1)
A	l0+8(FP),Q
R$8,Q;A	Q,76a;A	Q,Q;A(Q)(F*1),J;A	80a,M;U	H,H;A	H,N;A	E,F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12025(SB);D 32a,E
B	m+0(FP),E
I	40(E),$0;T	a3;B	32(E),G;A	84a,J;C	4(J),F;A(F)(G*1),F;AN$6,F;AG	a1;B	88a,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;T	a1;AN$7,F;y	a0;B E,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
V	a1;a0:B E,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;a1:A	80a,J;B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;T	a3;A	76a,J;B E,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;T	a3;B	G,E;A	72a,G;a2:A	G,80(E)
c
a3:
c

TEXT ·Fn9462(SB),$80-16
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
B	32(E),F;C	28(J),Q;A(Q)(F*1),Q;C-3(Q),L;I	L,$-3;w	a7;C	56(J),L;W(L)(F*1),L;C	48(J),S;I	L,$6;T	a0;A	S,L;A(L)(F*1),L;V	a1;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	Q,64a;A	S,68a;A	S,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a9;K	E,E;Y	a5;B	32(F),Q
A	l1+12(FP),G
A	l0+8(FP),J
B	Q,F;A	E,L
B	m+0(FP),E
A	64a,Q;a1:C	16(L),S;A(S)(F*1),M;I	Q,$1;T	a2;U	F,F;V	a3;a2:C	72(J),Q;W(Q)(F*1),Q;C	64(J),S;I	Q,$7;T	a4;A	S,Q;A(F)(Q*1),F;a3:C	20(L),Q;A	G,J;A	Q,G;A	F,H;A$8872586,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn9461(SB)
B	m+0(FP),F
I	40(F),$0;T	a9
c
a4:A$2,G;A$6,F;V	a6;a5:B	F,E;A	68a,S;A$1,G;A$4,F;a6:A$9,J;V	a8;a7:A$1,J;A$2,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a9;A$1,J;U	G,G;U	F,F;U	S,S;a8:U	M,M;A	F,H;A	S,N;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a9
c
a9:
c

TEXT ·Fn9676(SB),$88-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
B	32(E),F;A	80(E),H;A	H,68a;C-16(H),N;A	N,80(E);C	28(J),Q;A(F)(Q*1),Q;I	Q,$1;T	a5;C	56(J),Q;W(Q)(F*1),Q;C	48(J),L;I	Q,$6;T	a0;A	L,Q;A(F)(Q*1),Q;K	Q,Q;T	a2;A$1,Q;V	a3;a0:I	Q,$1;T	a1;A$1,Q;V	a3;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,76a;A	L,72a;A	L,J;A$1,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);D 16a,E
B	m+0(FP),F
I	40(F),$0;T	a8;K	E,E;Y	a4;B	32(F),N
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,H
A	l2+16(FP),M
B	N,F;A	E,Q
B	m+0(FP),E
A	76a,N;a2:A	N,L;A	Q,(F)(L*1);R$4,Q;W(Q)(F*1),Q;K$64,Q;A$262,Q;A$6,L;z	L,Q;a3:C-8(H),L;A	Q,(F)(L*1);A	N,H;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn9675(SB)
B	m+0(FP),F
I	40(F),$0;T	a8;V	a7;a4:B	F,E;A$9,G;A$1,F;A$5,J;A	72a,H;V	a6;a5:A$1,J;A	J,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;T	a8;A$1,G;U	F,F;U	J,J;U	H,H;a6:U	M,M;A	H,N;A	J,H;A	G,J;A	F,G;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;T	a8;a7:A	68a,E;A	E,80(F)
c
a8:
c

TEXT ·Fn9778(SB),$80-28
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
D l3+20(FP),H
AM	AL,(E);I	M,G;w	aa
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),F;A	G,N;W(N)(F*1),F;I	F,$63;Y	a1;I	F,$35;T	a7;AA	G;A	G,68a;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn9786(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;K	E,E;Y	a0;B	32(F),F;A	68a,G;V	a6;a0:U	E,E
A E,r0+24(FP)
c
a1:
A	M,l2+16(FP)
A	H,l3+20(FP)
AA	G;A	G,64a;B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn9786(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;T	a3;K	E,E;T	a2;U	G,G;V	a7;a2:B	32(F),N
A	l0+8(FP),J
A	J,Q;A(Q)(N*1),Q;C	60(Q),L;A	E,(N)(L*1);R$56,Q;A	64a,L;A	L,(N)(Q*1)
A	l2+16(FP),M
I	E,M;y	a9;A	E,Q;W(Q)(N*1),N;I	N,$35;T	a8;C	1(E),G;A	G,60a;B	F,E
A	l3+20(FP),H
B E,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn9786(SB);D 24a,E
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:U	E,E
A E,r0+24(FP)
c
a4:K	E,E;T	a5;U	G,G;V	a7;a5:B	32(F),F;A	60a,G;a6:
A	l0+8(FP),J
A	J,J;A(F)(J*1),J;C	68(J),H;A	E,(F)(H*1);R$64,J;A	G,(F)(J*1);A	E,G;a7:A	G,E
A E,r0+24(FP)
c
a8:
A E,r0+24(FP)
c
a9:A	M,E
A E,r0+24(FP)
c
aa:A	M,E
A E,r0+24(FP)
c

TEXT ·Fn9941(SB),$80-20
O
B m+0(FP),E
D l0+8(FP),J
D l1+12(FP),G
D l2+16(FP),M
AM	AL,(E);A	G,J;B E,(f);A J,8a;P ·gcasmFwdFn37997(SB);D 16a,E;A	E,52a
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),H
C	4(H),M;A	M,60a;A(M)(F*1),N;K	N,N;Y	a0;A	H,Q;A(Q)(F*1),Q;K	Q,Q;Y	a0;C-1(N),L;C(Q)(E*1),S;I	L,S;y	a1;a0:R$8,H;A	H,56a;A(F)(H*1),J;C(N)(E*1),F;C	1024(F),F;B	G,E;A	F,G;B E,(f);A J,8a;A G,12a;P ·gcasmFwdFn38025(SB);D 16a,E
B	m+0(FP),F
B	32(F),H;A	56a,M;A	E,(H)(M*1);A	60a,M;A(M)(H*1),N;A	52a,Q;C(N)(Q*1),N;C	1024(N),N;A	N,(H)(M*1)
A	l0+8(FP),M
A	M,N;A(N)(H*1),N;K	N,N;T	a2;A	E,N;t$0,(H)(N*1);U	N,N;V	a2;a1:C	8(H),N;A(F)(N*1),N;A	H,M;B	F,H;A	N,E;B	G,F;A	Q,N;A	52a,Q;a2:K	Q,Q;Y	a3;B	H,64a;C(E)(N*1),J;B	F,E
A	l1+12(FP),G
A	Q,M;B E,(f);A J,8a;A G,12a;A M,16a;P Hp16(SB)
B	m+0(FP),F
B	64a,H
A	l0+8(FP),M
A	52a,Q;a3:C	8(M),G;A(H)(G*1),G;A	M,M;R(H)(M*1),G;R	Q,G;A	G,G;t$0,(H)(G*1);R	Q,(H)(M*1)
A	l2+16(FP),G
K	G,G;Y	a4;B	F,E
A	l1+12(FP),J
B E,(f);A J,8a;P ·gcasmFwdFn38023(SB);a4:
c

DATA ·gcf64_41cdcd6500000000+0(SB)/8,$0x41cdcd6500000000
GLOBL ·gcf64_41cdcd6500000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_42c80000+0(SB)/4,$0x42c80000
GLOBL ·gcf32_42c80000(SB),RODATA|NOPTR,$4
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43846a3eddf8cd80+0(SB)/8,$0x43846a3eddf8cd80
GLOBL ·gcf64_43846a3eddf8cd80(SB),RODATA|NOPTR,$8
DATA ·gcf64_c384763b62073280+0(SB)/8,$0xc384763b62073280
GLOBL ·gcf64_c384763b62073280(SB),RODATA|NOPTR,$8
DATA ·gcf64_4010000000000000+0(SB)/8,$0x4010000000000000
GLOBL ·gcf64_4010000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4096e00000000000+0(SB)/8,$0x4096e00000000000
GLOBL ·gcf64_4096e00000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c350000000000000+0(SB)/8,$0xc350000000000000
GLOBL ·gcf64_c350000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4350000000000000+0(SB)/8,$0x4350000000000000
GLOBL ·gcf64_4350000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn1125_jtpc(SB),NOSPLIT,$0-8
AF ·Fn1125(SB),E
B E,ret+0(FP)
c
TEXT ·Fn12059_jtpc(SB),NOSPLIT,$0-8
AF ·Fn12059(SB),E
B E,ret+0(FP)
c
TEXT ·Fn15408_jtpc(SB),NOSPLIT,$0-8
AF ·Fn15408(SB),E
B E,ret+0(FP)
c
TEXT ·Fn25462_jtpc(SB),NOSPLIT,$0-8
AF ·Fn25462(SB),E
B E,ret+0(FP)
c
TEXT ·Fn25507_jtpc(SB),NOSPLIT,$0-8
AF ·Fn25507(SB),E
B E,ret+0(FP)
c
TEXT ·Fn25743_jtpc(SB),NOSPLIT,$0-8
AF ·Fn25743(SB),E
B E,ret+0(FP)
c
