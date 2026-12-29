//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp1 ·gcasmH1
#define Hp11 ·gcasmH11
#define Hp140 ·gcasmH140
#define Hp6 ·gcasmH6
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
#define a (SP)
#define D NO_LOCAL_POINTERS
#define E AX
#define F LEAL
#define G CX
#define H DX
#define I SI
#define J BX
#define K CMPL
#define L TESTL
#define M DI
#define N CALL
#define O MOVBLZX
#define P R8
#define Q XORL
#define R R10
#define S ADDL
#define T JNE
#define U JMP
#define V RET
#define W R11
#define X R15
#define Y R12
#define Z R9
#define c R13
#define d JEQ
#define f SUBL
#define g ADDQ
#define j SP
#define k CMPQ
#define l MOVWLZX
#define n INCL
#define q TESTB
#define r SHRL
#define s CMOVLNE
#define t ANDL
#define u MOVB
#define v SHLQ
#define w ADJSP
#define y IMULQ
#define z SHRQ
#define AA BYTE
#define AB XCHGL
#define AC JLS
#define AD JGE
#define AE IMULL
#define AF ORL
#define AG MOVWQSX
#define AH SHLL
#define AI MOVSD
#define AJ MOVBQSX
#define AK DECL
#define AM CMOVLLT
#define AN JCC
#define AO NEGL
#define AP LEAQ
#define AQ BTL
#define AR MOVW
#define AS SETEQ
#define AT SARL
#define AU CMOVLCS
#define AV LONG
#define AW JGT
#define AY SETNE
#define AZ JCS
#define Aa JLE
#define Ac CMOVLGT
#define Ad CMOVQCS
#define Af CMOVLEQ
#define Ag UCOMISD
#define Ah JHI
#define Aj TESTQ
#define Ak CMOVLHI
#define Al SETCS
#define Am XORPS
#define An ROLL
#define Aq CVTSL2SD
#define Ar IMUL3Q
#define As JLT
#define At NOTL
#define Au MULQ
#define Av SARQ
#define Aw MULSD
#define Ay CMOVLCC
#define Az CMOVQLT
#define BA SETHI
#define BB IMUL3L
#define BC SETCC
#define BD SETGT
#define BE CMOVLLE
#define BF SUBQ
#define BG ADDSD
#define BH MOVSS
#define BI MOVUPS
#define BJ SETLT
#define BK UCOMISS
TEXT ·Fn10007(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$16,J;B E,(j);A J,8a;N ·gcasmFwdFn38022(SB);C 16a,E;A	E,52a
B	m+0(FP),G
B	32(G),H;L	E,E;d	a0;F-4(E),I;A	I,I;O(H)(I*1),I;L$3,I;d	a0;B	H,56a;A	E,J;A$16,M;B	G,E;Q	G,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	52a,E
B	m+0(FP),G
B	56a,H;a0:F	4(E),I;A$1,(H)(I*1);A	E,I
A	l0+8(FP),M
A	M,(H)(I*1);t$15,M;K	M,$3;d	a1;Q	G,G;U	a2;a1:B	G,E;A$20,J;B E,(j);A J,8a;N ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;F	16(E),G;A$7684,(H)(G*1);A	E,G;B$0,(H)(G*1);F	8(E),G;B$24,(H)(G*1);A	E,G;A	52a,E;a2:F	12(E),J;A	G,(H)(J*1)
A E,r0+16(FP)
V

TEXT ·Fn10112(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),G;A	G,52a;S$-16,G;A	G,80(E);B	·_consts+304(SB),I;A(I)(H*1),I;S$4,I;A(I)(H*1),I;A	G,M;A	I,(H)(M*1);A$8442666,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn9949(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;A	E,56a;B	32(H),G
A	l0+8(FP),I
A	I,I;A(I)(G*1),G;A	G,48a;A	E,J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;A	E,44a
B	m+0(FP),E
A$20,J;B E,(j);A J,8a;N ·gcasmFwdFn38022(SB);C 16a,E;A	E,60a
B	m+0(FP),G
B	32(G),H;F	4(E),I;A$5,(H)(I*1);A	E,I;A$8822719,(H)(I*1);B	G,E;A	56a,J;A	44a,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn9952(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;A	60a,I;F	16(I),M;A$0,(H)(M*1);F	12(I),M;A$0,(H)(M*1);S$8,I;A	E,(H)(I*1);B	G,E;A	56a,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),H;A	48a,I;S$8,I;U	a2;a0:
V
a1:F	12(J),I;a2:A	I,E;A(E)(H*1),J;L	J,J;T	a1;A	60a,J;A	J,(H)(E*1);A	52a,E;A	E,80(G)
V

TEXT ·Fn10274(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(Z),P;A	P,80(E);F	24(J),P;A(P)(I*1),P;L	P,P;T	a1;F	36(J),P;A(P)(I*1),P;L	P,P;d	a2;a1:F	8(J),Z;B	64(E),R;C	P,P;A(Z)(I*1),J;k	R,P;AC	a5;B	56(E),I;v$4,P;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty0(SB),I;k	Z,I;T	a4
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a3;B	I,E;a2:S$32,80(E)
V
a3:
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn10371(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A(H)(G*1),I;L	I,I;d	a1;F	4(I),M;O(G)(M*1),M;AQ$6,M;AZ	a0;A	I,M;A(M)(G*1),P;F-1(P),Z;A	Z,(G)(M*1);K	P,$1;T	a0
A	J,l0+8(FP)
B	H,32a;A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),G;B	32a,H
A	l0+8(FP),J
a0:A$0,(G)(H*1);a1:F	4(J),H;A$0,(G)(H*1);B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn10450(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	20(J),H;A(H)(G*1),I;L	I,I;d	a5
B	E,m+0(FP)
A	H,52a;A	I,M;A(M)(G*1),J;L	J,J;d	a2;B	M,56a;B E,(j);A J,8a;N ·gcasmFwdFn37372(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;L	E,E;T	a0;B	32(G),H;U	a1;a0:B	G,E;Q	J,J;A$2,G;A$8448944,M;A	J,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),H;B	E,G;a1:B	56a,M;A$0,(H)(M*1);A	52a,M;A(H)(M*1),I;B	G,E;a2:A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a4;a3:
V
a4:B	32(G),E;A	52a,G;A$0,(E)(G*1);a5:
V

TEXT ·Fn10646(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A(M)(I*1),M;F	864(M),P;A(P)(I*1),P;S$168,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a6;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty2(SB),I;k	Z,I;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I
A	l0+8(FP),J
F	4(J),M;B	·_consts+312(SB),P;g	I,P;C(P),P;B	64(E),Z;O(I)(M*1),G;k	Z,P;AC	a4;B	56(E),I;v$4,P;B(P)(I*1),M;B	8(P)(I*1),H;B	Ty3(SB),I;k	M,I;T	a3;B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;d	a2;a1:
V
a2:S$32,80(I)
V
a3:B	M,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn10650(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	16(J),Z;A(H)(Z*1),Z;L	Z,Z;d	a3
A	J,l0+8(FP)
L	G,G;d	a0;A$9140360,H;U	a1;a0:F	4(J),R;O(H)(R*1),H;L$64,H;A$9136329,H;A$9140360,R;s	R,H;a1:
B	E,m+0(FP)
A	Z,J;A	H,G;A$8,M;Q	I,I;A	I,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn11241(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a2;Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G
A	l0+8(FP),H
A	H,H;A	E,(G)(H*1);L	E,E;AS	CL;O	CL,E
A E,r0+16(FP)
V
a3:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn10690(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	J,J;d	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
S$8,J;A	J,52a;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;K	E,$-1;d	a0;B	H,56a;F	1(E),M;B	G,E
A	l1+12(FP),J
A	52a,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);B	56a,H;a0:
A	l0+8(FP),G
S$4,G;A(H)(G*1),E
A E,r0+24(FP)
V
a1:B	32(E),H;B	·_consts+320(SB),J;B(J)(H*1),J;F	6(G),I;B	J,(H)(I*1);B	·_consts+328(SB),J;B(J)(H*1),J;A	G,G;B	J,(H)(G*1);A$2000,E
A E,r0+24(FP)
V

TEXT ·Fn10691(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	J,H;g	32(E),H;A(H),J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn11211(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;AD	a0;B	32(H),G
A	l0+8(FP),H
F	4(H),J;A$2000,(G)(J*1);B	·_consts+336(SB),J;A(G)(J*1),J;F	23(H),I;A	J,(G)(I*1);B	·_consts+344(SB),J;B(J)(G*1),J;F	16(H),I;B	J,(G)(I*1);B	·_consts+352(SB),J;B(J)(G*1),J;S$8,H;B	J,(G)(H*1);a0:
A E,r0+24(FP)
V
a1:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn10711(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
q	AL,(E);F-1(M),H;K	H,$6;Ah	a1
B	E,m+0(FP)
A	I,l3+20(FP)
Q	J,J;A$2,G;A$8513877,M;A	J,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:B	32(H),E
A	l3+20(FP),G
A	G,G;A$0,(E)(G*1)
V
a1:B	32(E),E;A	I,G;A(E)(G*1),H;AI(E)(H*1),X0;F	8(J),H;A$5,(E)(H*1);A	J,H;AI	X0,(E)(H*1);S$8,(E)(G*1)
V

TEXT ·Fn10752(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	J,J;T	a0;A$1,E;U	a5;a0:B	32(E),H;A	J,J;A(H)(J*1),J;L	J,J;T	a1;A$1,E;U	a5;a1:L	G,G;T	a2;F	652(J),G;O(H)(G*1),G;A	M,J;u	CL,(H)(J*1);U	a3;a2:K	G,$1;T	a4;F	16(J),G;B(H)(G*1),G;A	M,J;A	G,(H)(J*1);a3:Q	E,E;U	a5;a4:A$1,E;a5:
A E,r0+24(FP)
V

TEXT ·Fn10754(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,I;Q	E,E;U	a3;a1:A	J,I;A(I)(M*1),I;L	I,I;T	a2;B	E,I;Q	E,E;U	a3;a2:S$36,I;B	·_consts+360(SB),P;g	M,P;C(P),P;B	64(E),Z;A(I)(M*1),J;k	Z,P;AC	a6;B	56(E),I;v$4,P;B(I)(P*1),M;B	8(I)(P*1),H;B	Ty4(SB),I;k	M,I;T	a5
B	E,m+0(FP)
B(H),I;A$24,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a4;a3:S$32,80(I)
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	M,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn10755(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,I;Q	E,E;U	a3;a1:A	J,I;A(I)(M*1),I;L	I,I;T	a2;B	E,I;Q	E,E;U	a3;a2:S$32,I;B	·_consts+360(SB),P;g	M,P;C(P),P;B	64(E),Z;A(I)(M*1),J;k	Z,P;AC	a6;B	56(E),I;v$4,P;B(I)(P*1),M;B	8(I)(P*1),H;B	Ty4(SB),I;k	M,I;T	a5
B	E,m+0(FP)
B(H),I;A$24,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a4;a3:S$32,80(I)
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	M,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn10779(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	24(J),M;A(M)(I*1),M;L	M,M;T	a1;F	28(J),M;A(M)(I*1),M;L	M,M;d	a2;a1:F	8(M),P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty5(SB),J;k	Z,J;T	a4
B	E,m+0(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;d	a3;Q	E,E
B E,r0+16(FP)
V
a2:B	E,G;Q	E,E;a3:S$32,80(G)
B E,r0+16(FP)
V
a4:B	Z,E;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn10801(SB),$80-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	80(E),H;A	H,60a;S$-16,H;A	H,68a;A	H,80(E);A	J,H;A(H)(G*1),H;S$20,H;A(H)(G*1),J;A	J,64a;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;A	60a,I;S$-8,I;A$13,(H)(I*1);A	68a,I;A	I,M
A	l0+8(FP),P
A	P,(H)(M*1);A$28085984,J;A	E,M;B	G,E;A	64a,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13291(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;d	a0
V
a0:A	60a,E;A	E,80(G)
V

TEXT ·Fn10867(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	12(J),M;A(I)(M*1),P;L	P,P;d	a2;B	·_consts+368(SB),Z;g	Z,I;C(I),I;B	64(E),Z;k	Z,I;AC	a4;B	56(E),Z;v$4,I;B(Z)(I*1),R;B	8(Z)(I*1),H;B	Ty6(SB),I;k	R,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,28a;B(H),G;A	P,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;A	28a,E;A$0,(I)(E*1);B	G,E
A	l0+8(FP),J
U	a2;a1:
V
a2:F	16(J),G;A$0,(I)(G*1);S$32,80(E)
V
a3:B	R,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn10874(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;A	J,G;B$0,(E)(G*1);F	60(J),G;AR$1,(E)(G*1);F	8(J),G;B$0,(E)(G*1);F	40(J),G;B$31536000,(E)(G*1);F	24(J),G;B$32768,(E)(G*1);F	16(J),G;B$4096,(E)(G*1);F	56(J),G;A$0,(E)(G*1);F	48(J),G;B$16000,(E)(G*1);F	32(J),G;B$0,(E)(G*1)
V

TEXT ·Fn11015(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;A$28086840,J
A	l0+8(FP),G
A	E,M
B	m+0(FP),E
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13251(SB);C 24a,E
B	m+0(FP),G
B	32(G),H;L	E,E;d	a2;F	8(E),I;O(H)(I*1),I;K	I,$4;d	a1;A	E,J;B	G,E;Q	G,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+16(FP)
V
a0:B	32(H),G
A	l1+12(FP),H
A	H,H;B	E,(G)(H*1);Q	E,E
A E,r0+16(FP)
V
a1:A	E,G;B(H)(G*1),G
A	l1+12(FP),J
A	J,J;B	G,(H)(J*1);Q	E,E
A E,r0+16(FP)
V
a2:
A	l1+12(FP),G
A	G,G;B$0,(H)(G*1);A$-1,E
A E,r0+16(FP)
V

TEXT ·Fn11037(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),P;A	I,I;B	·_consts+376(SB),Z;g	P,Z;C(Z),Z;B	64(E),R;A(I)(P*1),I;k	R,Z;AC	a3;B	56(E),P;v$4,Z;B(P)(Z*1),R;B	8(P)(Z*1),H;B	Ty7(SB),P;k	R,P;T	a2
B	E,m+0(FP)
A	M,l2+16(FP)
A	I,56a;B(H),I;Q	M,M;w$-32;N	I;w$32
B	m+0(FP),I
K	40(I),$0;T	a0;A	E,60a;A	56a,J;A	E,G
A	l2+16(FP),M
B	I,E;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13287(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	60a,J;F	4(J),H;O(G)(H*1),H;AQ$6,H;AZ	a1;A	J,H;A(H)(G*1),I;F-1(I),M;A	M,(G)(H*1);K	I,$1;T	a1;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
V
a1:
V
a2:B	R,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a3:N	Tbnd(SB);AB	E,E

TEXT ·Fn11056(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;F	1(E),M
B	m+0(FP),E
A	l1+12(FP),J
A$92,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn37984(SB);C 24a,E;A	E,60a
B	m+0(FP),E
A	l1+12(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;F	1(E),M
B	m+0(FP),E
A	l1+12(FP),J
A$47,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn37984(SB);C 24a,E;A	60a,G;L	G,G;d	a0;L	E,E;T	a2;L	G,G;a0:d	a1;F	1(G),E
A E,r0+16(FP)
V
a1:F	1(E),G;L	E,E
A	l1+12(FP),E
s	G,E
A E,r0+16(FP)
V
a2:K	E,G;AU	G,E;n	E
A E,r0+16(FP)
V

TEXT ·Fn11099(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	4(M),I;A(I)(H*1),P;F	1(P),Z;A	Z,(H)(I*1);A	M,I;A(H)(I*1),I;F(I)(P*8),M;A	M,M;A	J,(H)(M*1);F(I)(P*8),J;F	6(J),J;A	J,J;AR$0,(H)(J*1);S$4,G;A(G)(H*1),G;A	G,J;AH$10,G;t$12288,G;t$3,J;AF	J,G;F(I)(P*8),J;F	4(J),J;A	J,J;AR	G,(H)(J*1);A$1,E
A E,r0+24(FP)
V

TEXT ·Fn11130(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	28(G),H;A$0,(E)(H*1);A	J,H;A(E)(H*1),I;F	24(G),M;A	I,(E)(M*1);L	I,I;d	a0;S$28,I;A	G,(E)(I*1);U	a1;a0:F	4(J),I;A	G,(E)(I*1);a1:A	G,(E)(H*1);S$44,G;A	J,(E)(G*1);F	8(J),G;INCQ(E)(G*1)
V

TEXT ·Fn11132(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11131(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;d	a2;B	32(H),E
A	l0+8(FP),G
A	G,H;A(E)(H*1),J
A	l1+12(FP),I
K	J,I;T	a0;A$0,(E)(H*1);Q	H,H;U	a1;a0:F	28(I),H;A(E)(H*1),H;F	24(H),J;A$0,(E)(J*1);a1:F	4(G),J;A	H,(E)(J*1);S$8,G;DECQ(E)(G*1);a2:
V
a3:
V

TEXT ·Fn11135(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;S$4,J;A(J)(H*1),J;L	J,J;d	a0;F	56(J),I;A(I)(H*1),I;L	I,I;T	a2;a0:L	G,G;T	a1;Q	I,I;U	a4;a1:Q	J,J;Q	I,I;U	a3;a2:L	G,G;d	a4;S$60,J;A(J)(H*1),J;a3:A	G,G;A	J,(H)(G*1);a4:A	I,E
A E,r0+16(FP)
V

TEXT ·Fn11155(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	4(J),P;A(P)(H*1),P;K	G,$11;T	a1;F	24(P),Z;O(H)(Z*1),Z;L	Z,Z;T	a0;Q	E,E;U	a3;a0:A	I,I;A(I)(H*1),J;F	16(P),I;A(I)(H*1),G;A$1836,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13322(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;Q	E,E
A E,r0+24(FP)
V
a1:A	P,P;A(P)(H*1),J;L	J,J;d	a4;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn11214(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V
a4:A$-2,E
A E,r0+24(FP)
V

TEXT ·Fn11285(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	4(J),I;A(I)(H*1),I;L	I,I;d	a2
B	E,m+0(FP)
L	G,G;d	a0;A	I,G;A(G)(H*1),M;K	M,$-1;d	a0
A	J,l0+8(FP)
A	I,44a;B	G,48a;A	M,J;B E,(j);A J,8a;N ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),E
B	32(E),H;B	48a,G;A$-1,(H)(G*1)
A	l0+8(FP),J
A	44a,I;a0:F	80(J),G;O(H)(G*1),G;AQ$0,G;AZ	a1;A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;Q	E,E
A E,r0+16(FP)
V
a1:A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB);Q	E,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn11410(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),H;F-1040(H),P;F-4(H),Z;g	32(E),Z;A	P,80(E);A	M,(Z);L	J,J;d	a0;A	H,56a;A	G,J;A	M,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11411(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;A	56a,E;A	E,80(H)
V
a0:A	P,60a;A	P,J;A	M,I;A	G,M;A$1024,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn37964(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a1;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn11412(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;N Hp6(SB);U	a2;a1:
V
a2:U	a2

TEXT ·Fn11495(SB),$48-8
D
B m+0(FP),E
B	32(E),H;A	80(E),G;F-16(G),I;A	I,80(E);B	·_consts+264(SB),M;A(H)(M*1),M;F-4(G),P;L	M,M;T	a0;K	G,$4;T	a2;A$9844351,M;U	a7;a0:F	12(M),Z;A(Z)(H*1),Z;A	Z,R;O(R)(H*1),R;K	R,$1;d	a4;A	M,M;A(M)(H*1),M;F	24(M),W;O(H)(W*1),W;t$252,W;K	W,$204;T	a1;B	·_consts+280(SB),W;A(H)(W*1),W;S$16,M;A(H)(M*1),M;F(W)(M*4),M;A	M,M;A(M)(H*1),Z;A	Z,M;O(M)(H*1),R;a1:F-1(R),M;O	DIB,M;K	M,$1;AC	a4;K	G,$4;d	a3;a2:A	P,M;A$9844351,(H)(M*1);A$9844351,M;U	a7;a3:A$9844351,M;U	a7;a4:F	12(Z),M;A(M)(H*1),M;K	G,$4;d	a5;A	P,P;L	M,M;A$9844351,Z;A$9362338,R;s	R,Z;A	Z,(H)(P*1);a5:L	M,M;T	a6;A$9844351,M;U	a7;a6:S$4,M;A(M)(H*1),M;S$20,M;a7:F-4(G),P;B	·_consts+264(SB),Z;A(H)(Z*1),Z;A(P)(H*1),P;L	Z,Z;T	a8;Q	Z,Z;U	ad;a8:F	12(Z),R;A(H)(R*1),R;A	R,W;O(W)(H*1),W;K	W,$1;d	aa;A	Z,Z;A(Z)(H*1),Z;F	24(Z),Y;O(H)(Y*1),Y;t$252,Y;K	Y,$204;T	a9;B	·_consts+280(SB),Y;A(H)(Y*1),Y;S$16,Z;A(H)(Z*1),Z;F(Y)(Z*4),Z;A	Z,Z;A(Z)(H*1),R;A	R,Z;O(Z)(H*1),W;a9:K	W,$1;T	ab;aa:F	8(R),Z;A(Z)(H*1),Z;S$20,Z;U	ad;ab:K	W,$2;T	ac;F	8(R),Z;A(Z)(H*1),Z;F	20(Z),R;L	Z,Z;A$8749315,Z;s	R,Z;U	ad;ac:Q	Z,Z;ad:
B	E,m+0(FP)
A	G,36a;F-8(G),R;A	Z,(H)(R*1);F-12(G),Z;A	P,(H)(Z*1);A	I,P;A	M,(H)(P*1);A$9552875,J;A	I,G;B E,(j);A J,8a;A G,12a;N ·Fn13879(SB)
B	m+0(FP),H
K	40(H),$0;d	ae
V
ae:A	36a,E;A	E,80(H)
V

TEXT ·Fn11509(SB),$48-8
D
B m+0(FP),E
B	32(E),H;A	80(E),G;F-16(G),I;A	I,80(E);B	·_consts+264(SB),M;A(H)(M*1),M;F-4(G),P;L	M,M;T	a0;K	G,$4;T	a2;A$9844351,M;U	a7;a0:F	12(M),Z;A(Z)(H*1),Z;A	Z,R;O(R)(H*1),R;K	R,$1;d	a4;A	M,M;A(M)(H*1),M;F	24(M),W;O(H)(W*1),W;t$252,W;K	W,$204;T	a1;B	·_consts+280(SB),W;A(H)(W*1),W;S$16,M;A(H)(M*1),M;F(W)(M*4),M;A	M,M;A(M)(H*1),Z;A	Z,M;O(M)(H*1),R;a1:F-1(R),M;O	DIB,M;K	M,$1;AC	a4;K	G,$4;d	a3;a2:A	P,M;A$9844351,(H)(M*1);A$9844351,M;U	a7;a3:A$9844351,M;U	a7;a4:F	12(Z),M;A(M)(H*1),M;K	G,$4;d	a5;A	P,P;L	M,M;A$9844351,Z;A$9362338,R;s	R,Z;A	Z,(H)(P*1);a5:L	M,M;T	a6;A$9844351,M;U	a7;a6:S$4,M;A(M)(H*1),M;S$20,M;a7:F-4(G),P;B	·_consts+264(SB),Z;A(H)(Z*1),Z;A(P)(H*1),P;L	Z,Z;T	a8;Q	Z,Z;U	ad;a8:F	12(Z),R;A(H)(R*1),R;A	R,W;O(W)(H*1),W;K	W,$1;d	aa;A	Z,Z;A(Z)(H*1),Z;F	24(Z),Y;O(H)(Y*1),Y;t$252,Y;K	Y,$204;T	a9;B	·_consts+280(SB),Y;A(H)(Y*1),Y;S$16,Z;A(H)(Z*1),Z;F(Y)(Z*4),Z;A	Z,Z;A(Z)(H*1),R;A	R,Z;O(Z)(H*1),W;a9:K	W,$1;T	ab;aa:F	8(R),Z;A(Z)(H*1),Z;S$20,Z;U	ad;ab:K	W,$2;T	ac;F	8(R),Z;A(Z)(H*1),Z;F	20(Z),R;L	Z,Z;A$8749315,Z;s	R,Z;U	ad;ac:Q	Z,Z;ad:
B	E,m+0(FP)
A	G,36a;F-8(G),R;A	Z,(H)(R*1);F-12(G),Z;A	P,(H)(Z*1);A	I,P;A	M,(H)(P*1);A$8537137,J;A	I,G;B E,(j);A J,8a;A G,12a;N ·Fn13879(SB)
B	m+0(FP),H
K	40(H),$0;d	ae
V
ae:A	36a,E;A	E,80(H)
V

TEXT ·Fn11514(SB),$80-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	80(E),Z;F-16(Z),R;A	R,80(E);B	·_consts+264(SB),R;A(R)(H*1),R;F	12(R),W;A(W)(H*1),W;A	W,Y;O(Y)(H*1),Y;K	Y,$1;d	a0;A	R,R;A(H)(R*1),R;F	24(R),Y;O(Y)(H*1),Y;t$252,Y;K	Y,$204;T	a0;B	·_consts+280(SB),Y;A(Y)(H*1),Y;S$16,R;A(R)(H*1),R;F(Y)(R*4),R;A	R,R;A(R)(H*1),W;a0:
B	E,m+0(FP)
A	Z,68a;S$-4,Z;A	I,(H)(Z*1);A	I,P;A	M,I;A	G,M;A	W,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn11512(SB)
B	m+0(FP),H
K	40(H),$0;d	a1
V
a1:A	68a,E;A	E,80(H)
V

TEXT ·Fn11815(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	J,I;A(I)(H*1),I;S$120,I;A(I)(H*1),I;AQ$0,I;AN	a0;B	·_consts(SB),P;A(P)(H*1),P;S	I,P;A	P,P;A(P)(H*1),I;a0:
B	E,m+0(FP)
S$16,I;S(H)(I*1),G;A	G,36a;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
K	40(G),$0;d	a1
V
a1:B	32(G),E
A	l2+16(FP),G
A	G,H;B(E)(H*1),H;S$8,G;A(G)(E*1),G;A	36a,J;F	8(J),I;A	G,(E)(I*1);A	J,G;B	H,(E)(G*1)
V

TEXT ·Fn11817(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	H,48a;A$28088728,G;A$88,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);B	·_consts+384(SB),H;B	48a,I;A$0,(I)(H*1);B	·_consts+392(SB),H;B$0,(I)(H*1);B	·_consts+400(SB),H;B$0,(I)(H*1);B	·_consts+408(SB),H;B$0,(I)(H*1)
B	m+0(FP),E
A$28088760,J;A$8,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13253(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:
V

TEXT ·Fn11890(SB),$0-12
D
B m+0(FP),E
B	32(E),G;B	·_consts+416(SB),H;A(H)(G*1),H;L	H,H;T	a0;Q	G,G;U	a2;a0:F	6(H),J;O(J)(G*1),J;AQ$6,J;AN	a1;Q	G,G;U	a2;a1:B	·_consts+424(SB),J;A(J)(G*1),J;L	J,J;d	a3;F	16(J),H;O(H)(G*1),G;AQ$1,G;BC	CL;O	CL,G;a2:A	G,E
A E,r0+8(FP)
V
a3:S$8,H;A(G)(H*1),G;L	G,G;AY	CL;O	CL,E
A E,r0+8(FP)
V

TEXT ·Fn11937(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
AI l2+16(FP),X0
C l3+24(FP),M
B	32(E),I;A	80(E),P;F-32(P),Z;A	Z,80(E);F-24(P),R;A$5,(I)(R*1);A	Z,R;AI	X0,(I)(R*1);F-20(P),R;AH$8,M;AF$1,M;A	M,(I)(R*1);B	·_consts+376(SB),R;g	R,I;C(I),I;B	64(E),R;k	R,I;AC	a3;B	56(E),R;v$4,I;B(R)(I*1),W;B	8(R)(I*1),H;B	Ty7(SB),I;k	W,I;T	a2
B	E,m+0(FP)
A	P,48a;A	Z,52a;B(H),I;A$1,M;w$-24;N	I;w$24
B	m+0(FP),I
K	40(I),$0;T	a0;B	32(I),G;A	48a,H;S$-16,H;A	E,(G)(H*1);B	I,E;A	52a,J;B E,(j);A J,8a;N ·gcasmFwdFn11933(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
V
a1:A	48a,E;A	E,80(G)
V
a2:B	W,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a3:N	Tbnd(SB);AB	E,E

TEXT ·Fn11941(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;g	·_consts+432(SB),H;A(H),H;A	G,M;A	J,G;A	H,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13251(SB);C 24a,E;L	E,E;T	aj
B	m+0(FP),E
A	l0+8(FP),J
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11942(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	ai;L	E,E;d	a0;A	E,G;U	ah;a0:
A	l1+12(FP),G
A	G,J;t$-2,G;K	G,$4;d	a1;Q	G,G;U	ah;a1:B	32(H),G
A	l0+8(FP),H
A	H,I;O(I)(G*1),I;K	J,$4;T	ab;F-78(I),J;K	J,$6;AW	a2;K	I,$78;d	a3;K	I,$84;d	a6;U	aa;a2:K	I,$110;T	a5;a3:F	1(H),J;O(G)(J*1),J;AF$32,J;K	J,$117;T	a4;F	2(H),J;O(G)(J*1),J;AF$32,J;K	J,$108;T	a4;F	3(H),J;O(G)(J*1),J;AF$32,J;K	J,$108;T	a4;B	·_consts+456(SB),H;A(H)(G*1),G;U	ah;a4:K	I,$84;d	a6;Q	G,G;U	ah;a5:K	I,$116;T	aa;a6:F	1(H),J;O(G)(J*1),J;AF$32,J;K	J,$114;d	a7;Q	G,G;U	ah;a7:F	2(H),J;O(G)(J*1),J;AF$32,J;K	J,$117;d	a8;Q	G,G;U	ah;a8:S$3,H;O(G)(H*1),H;AF$32,H;K	H,$101;d	a9;Q	G,G;U	ah;a9:B	·_consts+448(SB),H;A(H)(G*1),G;U	ah;aa:Q	G,G;U	ah;ab:AF$32,I;K	I,$102;d	ac;Q	G,G;U	ah;ac:F	1(H),J;O(G)(J*1),J;AF$32,J;K	J,$97;d	ad;Q	G,G;U	ah;ad:F	2(H),J;O(G)(J*1),J;AF$32,J;K	J,$108;d	ae;Q	G,G;U	ah;ae:F	3(H),J;O(G)(J*1),J;AF$32,J;K	J,$115;d	af;Q	G,G;U	ah;af:S$4,H;O(H)(G*1),H;AF$32,H;K	H,$101;d	ag;Q	G,G;U	ah;ag:B	·_consts+440(SB),H;A(H)(G*1),G;ah:A	G,E
A E,r0+16(FP)
V
ai:Q	E,E
A E,r0+16(FP)
V
aj:
B	m+0(FP),G
B	32(G),G;A	E,H;A(H)(G*1),E
A E,r0+16(FP)
V

TEXT ·Fn11946(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;F-16(M),I;A	I,80(E);F	19(G),P;O(H)(P*1),P;AQ$4,P;AZ	a1
B	E,m+0(FP)
F	4(G),P;A(P)(H*1),P;F	4(J),Z;A(Z)(H*1),Z;F-12(M),R;A	Z,(H)(R*1);A	I,Z;A	P,(H)(Z*1);A$1,J;A$9204321,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13872(SB)
B	m+0(FP),H
K	40(H),$0;T	a0;N Hp6(SB);U	a2;a0:Q	E,E
A E,r0+16(FP)
V
a1:A	M,80(E);Q	E,E
A E,r0+16(FP)
V
a2:U	a2

TEXT ·Fn12017(SB),$0-12
D
B m+0(FP),E
B	32(E),G;B	·_consts+264(SB),H;A(H)(G*1),H;L	H,H;T	a2;a0:Q	E,E;a1:
A E,r0+8(FP)
V
a2:F	12(H),J;A(J)(G*1),J;L	J,J;d	a3;F	12(J),I;A	J,J;O(G)(J*1),J;A(I)(G*1),I;K	J,$1;T	a5;L	I,I;T	a4;a3:S$32,H;A(H)(G*1),H;L	H,H;T	a2;U	a0;a4:A	I,E;U	a1;a5:A	I,E;U	a1

TEXT ·Fn12022(SB),$56-8
D
B m+0(FP),E
B	32(E),H;A	80(E),M;F-16(M),I;A	I,80(E);B	·_consts+464(SB),P;u$0,(H)(P*1);B	·_consts+472(SB),P;B(H)(P*1),P;A	I,Z;B	P,(H)(Z*1);F-8(M),Z;k	P,$1;A$8635180,P;A$9844351,R;Af	R,P;A	P,(H)(Z*1);A$1,J;A$9074983,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13872(SB)
B	m+0(FP),H
K	40(H),$0;T	a0;N Hp6(SB);U	a1;a0:
V
a1:U	a1

TEXT ·Fn12030(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a0;B	32(E),G;U	a2;a0:Q	E,E
A E,r0+16(FP)
V
a1:A	H,J;a2:F	24(J),H;O(H)(G*1),H;K	H,$8;d	a4;F	12(J),H;A(H)(G*1),H;L	H,H;d	a3;A	H,I;O(I)(G*1),I;K	I,$1;T	a0;S$12,H;A(G)(H*1),H;L	H,H;T	a0;a3:F	32(J),H;A(H)(G*1),H;L	H,H;T	a1;U	a0;a4:F	16(J),H;A(H)(G*1),E
A E,r0+16(FP)
V

TEXT ·Fn12049(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;L	M,M;d	a1;AQ$5,J;AZ	a0;Q	G,G;U	a5;a0:F	8(G),I;O(H)(I*1),H;K	H,$4;d	a2;Q	G,G;U	a5;a1:F	8(G),M;O(H)(M*1),H;K	H,$1;d	a4;a2:
B	E,m+0(FP)
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12050(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V
a4:L$124,J;AY	CL;O	CL,G;t	I,G;a5:A	G,E
A E,r0+24(FP)
V

TEXT ·Fn12081(SB),$64-8
D
B m+0(FP),E
B	32(E),H;A	80(E),M;A	M,52a;S$-16,M;A	M,80(E);B	·_consts+480(SB),I;A(I)(H*1),I;B	·_consts+488(SB),P;A(P)(H*1),P;A	I,Z;f	P,I;A	M,R;K	P,Z;A$0,J;AU	I,J;A	J,(H)(R*1);Q	J,J;A$9333705,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	52a,E;A	E,80(H)
V

TEXT ·Fn12090(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;F-16(M),I;A	I,80(E);B	·_consts+496(SB),P;A(H)(P*1),P;L	P,P;T	a0
B	E,m+0(FP)
A	M,52a;F	12(G),P;A(P)(H*1),P;S$80,P;r$2,J;t$1073741820,J;S(H)(P*1),J;F-12(J),P;A	P,P;A(P)(H*1),P;A	I,Z;A	P,(H)(Z*1);A$2,J;A$9200701,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13870(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	52a,M;a0:A	M,80(E)
V
a1:
V

TEXT ·Fn12118(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;F-16(M),I;A	I,80(E);A	J,P;A	G,(H)(P*1);F	24(G),P;O(P)(H*1),P;F	25(G),Z;O(Z)(H*1),Z;F	26(G),R;O(R)(H*1),R;F-8(M),W;A	R,(H)(W*1);F-12(M),R;A	Z,(H)(R*1);A	I,Z;A	P,(H)(Z*1);A$1,J;A$9479435,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13872(SB)
B	m+0(FP),H
K	40(H),$0;T	a0;N Hp6(SB);U	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:U	a1

TEXT ·Fn12136(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;B	I,56a;A	G,(H)(I*1);F	4(G),P;A(P)(H*1),P;F(P)(J*1),Z;F	8(Z),Z;A	Z,Z;O(H)(Z*1),Z;F(P)(J*1),R;L	Z,Z;T	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	J,G;A	P,J;B E,(j);A J,8a;A G,12a;N ·Fn12090(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l1+12(FP),G
A	l0+8(FP),J
A$28089048,R;a0:F	12(G),I;A(I)(H*1),I;F	8(G),P;A(P)(H*1),M;S	I,J;A	R,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13664(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;B	56a,H;A(H)(G*1),E;S$28,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn12181(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;B	I,56a;A	G,(H)(I*1);F	4(G),P;A(P)(H*1),P;F(P)(J*1),Z;F	8(Z),Z;A	Z,Z;O(H)(Z*1),Z;F(P)(J*1),R;L	Z,Z;T	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	J,G;A	P,J;B E,(j);A J,8a;A G,12a;N ·Fn12090(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l1+12(FP),G
A	l0+8(FP),J
A$28089048,R;a0:F	12(G),I;A(I)(H*1),I;F	8(G),P;A(P)(H*1),M;S	I,J;A	R,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13662(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;B	56a,H;A(H)(G*1),E;S$28,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn12186(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	4(G),I;A(I)(H*1),I;F(I)(J*1),P;F	8(P),P;A	P,P;A(H)(P*1),P;F(I)(J*1),M;K	P,$4;d	a1
B	E,m+0(FP)
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn12185(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+16(FP)
V
a0:
A E,r0+16(FP)
V
a1:A	M,I;B(H)(I*1),I;F	12(G),M;A(M)(H*1),M;F(M)(J*1),P;F(M)(J*1),J;F	8(J),J;A	J,J;A$4,(H)(J*1);A	P,J;NOTQ	I;B	I,(H)(J*1);F	28(G),E
A E,r0+16(FP)
V

TEXT ·Fn12193(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;B	I,56a;A	G,(H)(I*1);F	4(G),P;A(P)(H*1),P;F(P)(J*1),Z;F	8(Z),Z;A	Z,Z;O(H)(Z*1),Z;F(P)(J*1),R;L	Z,Z;T	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	J,G;A	P,J;B E,(j);A J,8a;A G,12a;N ·Fn12090(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l1+12(FP),G
A	l0+8(FP),J
A$28089048,R;a0:F	12(G),I;A(I)(H*1),I;F	8(G),P;A(P)(H*1),M;S	I,J;A	R,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13667(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;B	56a,H;A(H)(G*1),E;S$28,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn12422(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+504(SB),I;A(H)(I*1),M;F-1(M),P;A	P,(H)(I*1);F	4(G),I;A(I)(H*1),G;K	M,$1;T	a0
A	J,l0+8(FP)
A	G,44a;B	·_consts+504(SB),G;A$65536,(H)(G*1);B	120(E),G;B	128(E),H;B	712(G),G;B	E,J;B	H,E;w$-24;N	G;w$24
B	m+0(FP),E
B	32(E),H;A	44a,G
A	l0+8(FP),J
a0:g	·_consts+512(SB),H;O(H),H;K	H,$1;T	a1;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12112(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;A	E,G;a1:A	G,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn1244(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;A	I,44a;F-16(I),M;A	M,80(E);A	J,P;A(P)(H*1),J;F-8(I),P;F	20(G),Z;A	Z,(H)(P*1);F	16(G),Z;A(Z)(H*1),Z;S$-4,I;A	Z,(H)(I*1);B(H)(P*1),I;A	M,P;B	I,(H)(P*1);A	M,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn1291(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+16(FP)
V
a0:A	44a,G;A	G,80(H);K	E,$-1;A$0,E;A$-1,G;Af	G,E
A E,r0+16(FP)
V

TEXT ·Fn12501(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	4(G),M;A(M)(H*1),M;F(J)(M*1),P;F	9(P),P;A	P,P;O(H)(P*1),P;S	J,M;L	P,P;d	a0;A	M,M;A(H)(M*1),P;A(P)(H*1),Z;F-1(Z),R;A	R,(H)(P*1);K	Z,$1;T	a0
B	E,m+0(FP)
B	I,32a;A(M)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn13802(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;B	32a,J;A(J)(H*1),G;a0:F	28(G),E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn12502(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12503(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12504(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12505(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12507(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12508(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12509(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12510(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12511(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12512(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12514(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12515(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12516(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12517(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12518(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12519(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12520(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12521(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12522(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12523(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12525(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12526(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12527(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12528(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12529(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12530(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12531(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	12(G),I;S$16,G;A	G,44a;A(G)(H*1),J;r$2,J;A(I)(H*1),G;A	G,40a;B E,(j);A J,8a;N ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	40a,I
A	l0+8(FP),J
F(J)(I*1),M;F(J)(I*1),I;F	8(I),I;A	I,I;A$775,(H)(I*1);A	M,I;A	E,(H)(I*1);A	44a,I;O(H)(I*1),H;AQ$1,H;AN	a0;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13265(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	E,G
A	l0+8(FP),J
a0:B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn12532(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn12541(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;B	I,40a;A	G,(H)(I*1);F	4(G),M;A(H)(M*1),M;F	16(G),P;O(P)(H*1),P;A(M)(H*1),G;L$10,P;d	a0;A$28089216,H;U	a2;a0:F	26(J),M;O(M)(H*1),M;AQ$4,M;AZ	a1
A	J,l0+8(FP)
A	G,36a;B E,(j);N ·gcasmFwdFn12041(SB);C 8a,E
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),H;A	36a,G
A	l0+8(FP),J
B	40a,I;a1:F	36(J),M;A(M)(H*1),H;a2:A	H,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13310(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;B	40a,H;A(H)(G*1),E;S$28,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn12584(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;B	I,40a;A	G,(H)(I*1);F	4(G),M;F	8(G),P;A(P)(H*1),P;F(P)(J*1),Z;F	8(Z),Z;A	Z,Z;O(H)(Z*1),Z;A(M)(H*1),H;F(J)(P*1),M;L	Z,Z;T	a0;A	H,36a;A	J,G;A	P,J;B E,(j);A J,8a;A G,12a;N ·Fn12090(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	36a,H;A$28089048,M;a0:A	H,J;A	M,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11496(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G
A	l1+12(FP),H
S$12,H;A(H)(G*1),H
A	l0+8(FP),J
F(H)(J*1),H;F	8(H),H;A	H,H;A$1,(G)(H*1);B	40a,H;A(H)(G*1),E;S$28,E
A E,r0+16(FP)
V

TEXT ·Fn12909(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	4(G),I;S(H)(I*1),J;F	8(J),I;O(H)(I*1),M;K	M,$10;T	a0;A	J,M;A(H)(M*1),J;A	J,P;A(H)(P*1),P;K	P,$1;T	a0
B	E,m+0(FP)
A	G,l1+12(FP)
F	8(J),G;B(H)(G*1),G;F	16(J),P;A(P)(H*1),P;A	P,(H)(I*1);B	G,(H)(M*1);B E,(j);A J,8a;N ·gcasmFwdFn11458(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
A	l1+12(FP),G
a0:F	28(G),E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn12939(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A	G,(H)(I*1);F	4(G),I;A(I)(H*1),I;F(J)(I*1),M;A	M,M;B(H)(M*1),M;F	8(J),P;A(P)(H*1),P;F(J)(I*1),I;F	8(I),I;A	I,I;A(I)(H*1),I;F	96(P),Z;A	I,(H)(Z*1);F	88(P),I;B	M,(H)(I*1);F	32(J),I;A(I)(H*1),I;B	·_consts+264(SB),M;A	I,(H)(M*1);A	P,J;A$1,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13221(SB)
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+16(FP)
V
a0:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn12960(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;B	I,56a;A	G,(H)(I*1);F	4(G),P;A(P)(H*1),P;F(P)(J*1),Z;F	8(Z),Z;A	Z,Z;O(H)(Z*1),Z;F(P)(J*1),R;L	Z,Z;T	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	J,G;A	P,J;B E,(j);A J,8a;A G,12a;N ·Fn12090(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l1+12(FP),G
A	l0+8(FP),J
A$28089048,R;a0:F	12(G),I;A(I)(H*1),I;F	8(G),P;A(P)(H*1),M;S	I,J;A	R,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13684(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;B	56a,H;A(H)(G*1),E;S$28,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn1305(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	40(G),I;A(H)(I*1),M;K	M,$2;T	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,36a;F	32(G),I;A(I)(H*1),J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn15509(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),H;A	36a,E;A$2,(H)(E*1)
A	l0+8(FP),J
a0:F	4(J),E;A(E)(H*1),E;L	E,E;d	a1;F	8(E),G;A(G)(H*1),J;S$24,E;O(H)(E*1),E;K	E,$2;A$3,E;A$2,I;Af	I,E;K	J,E;Ak	J,E;A	E,(H)(G*1);a1:
V
a2:
V

TEXT ·Fn13218(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	8(J),I;A	I,52a;A(I)(H*1),I;F	4(J),M;A	M,48a;A(M)(H*1),G;A	G,H;f	I,H;A	H,44a;r$3,H;K	G,I;A$64,M;Af	M,H;AH$4,H;A	H,40a;A	I,J;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11463(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:B	32(H),G;A	52a,H;A	E,(G)(H*1);A	40a,H;S	E,H;A	48a,J;A	H,(G)(J*1)
A	l0+8(FP),H
A	H,H;A	44a,J;S	J,E;A	E,(G)(H*1)
V

TEXT ·Fn13226(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	136(J),H;A(H)(G*1),H;U	a1;a0:A	I,H;a1:F	136(H),I;A(I)(G*1),I;L	I,I;T	a0;F	148(H),I;A(G)(I*1),M;L	M,M;d	a2;S$148,M;A$0,(G)(M*1);A$0,(G)(I*1);a2:A	J,(G)(I*1);S$148,J;A	H,(G)(J*1);A	H,E
A E,r0+16(FP)
V

TEXT ·Fn13233(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),G;F	28(J),H;A(H)(G*1),H;L	H,H;T	a1;F	16(J),H;A(G)(H*1),J;F	64(J),H;O(H)(G*1),H;L	H,H;T	a0;F	48(J),H;A(H)(G*1),H;L	H,H;d	a0;F	136(J),H;A(H)(G*1),G;L	G,G;T	a0;A	J,36a;B E,(j);A J,8a;N ·gcasmFwdFn13228(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),G;A	36a,J;F	204(J),H;O(H)(G*1),I;AF$4,I;u	SIB,(G)(H*1);a0:B E,(j);A J,8a;N ·gcasmFwdFn13228(SB)
B	m+0(FP),G
K	40(G),$0;T	a2
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn13352(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),G;A	G,56a;F-32(G),H;A	H,60a;A	H,80(E);F-4(G),H;F-8(G),P;A	M,J;A	H,G;A	P,M;Q	I,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn11837(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H;A	60a,M;A	M,I
A	l0+8(FP),P
A	P,(H)(I*1);A	56a,I;F-28(I),P
A	l1+12(FP),Z
A	Z,(H)(P*1);F-8(I),P;A(H)(P*1),P;S$-24,I;A	P,(H)(I*1);A$64,J;A$8916801,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13872(SB)
B	m+0(FP),H
K	40(H),$0;T	a0;N Hp6(SB);U	a1;a0:
V
a1:U	a1

TEXT ·Fn13376(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
q	AL,(E);K	P,J;T	a0;L	M,M;d	a0
B	E,m+0(FP)
A	I,l3+20(FP)
A	P,l4+24(FP)
B	32(E),H;U	a2;a0:A	P,E
A E,r0+32(FP)
V
a1:AK	M;S$4,G;a2:A	G,Z;A(H)(Z*1),R;L	R,R;d	a5;A	G,72a;B	Z,88a;A	M,60a;F	8(I),W;B(W)(H*1),Y;Aj	Y,Y;T	a3;A	R,56a;A	W,76a;A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),H;A	76a,G;B(G)(H*1),Y;A	72a,G
A	l3+20(FP),I
A	60a,M
A	l4+24(FP),P
B	88a,Z;A	56a,R;a3:F	120(R),W;A(W)(H*1),W;S$116,R;A(R)(H*1),R;AF	Y,R;F(W)(R*4),R;A	R,R;A(R)(H*1),R;K	R,$-1;T	a4;Q	R,R;U	aa;a4:F(W)(R*1),c;F	24(c),c;A	c,c;A(c)(H*1),c;S	W,R;K	I,c;d	aa;A	W,64a;B	Y,80a;U	a6;a5:K	M,$1;T	a1;U	a0;a6:F	16(R),X;B(H)(X*1),X;k	X,Y;T	a7;L	c,c;d	a7;F	16(c),X;A(X)(H*1),X;F	16(I),J;A(H)(J*1),J;K	J,X;T	a7;A	R,68a;F	20(c),J;F	20(I),G;A	X,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn37983(SB);C 24a,E
B	m+0(FP),H
B	32(H),I;L	E,E;d	a9;B	H,E;A	72a,G;A	60a,M
A	l4+24(FP),P
B	88a,Z;A	68a,R;A	64a,W;B	80a,Y;B	I,H
A	l3+20(FP),I
a7:S$12,R;A(R)(H*1),R;K	R,$-1;d	a8;F(R)(W*1),c;F	24(c),c;A	c,c;A(H)(c*1),c;S	W,R;K	I,c;T	a6;U	aa;a8:Q	R,R;U	aa;a9:B	H,E;A	72a,G;A	60a,M
A	l4+24(FP),P
B	88a,Z;B	I,H;A	68a,R
A	l3+20(FP),I
aa:L	R,R;d	a5;A(H)(Z*1),P;U	a0

TEXT ·Fn13408(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;F-16(M),I;A	I,80(E);F-4(M),I;A	J,(H)(I*1);K	G,$2;T	a0;A$28089736,G;U	a1;a0:A$28093484,G;a1:
B	E,m+0(FP)
A	M,52a;A	G,I;A(H)(I*1),J;B	·_consts+520(SB),I;A	J,(H)(I*1);S$-4,M;A$9845,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13319(SB)
B	m+0(FP),H
K	40(H),$0;d	a2
V
a2:A	52a,E;A	E,80(H)
V

TEXT ·Fn13415(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;g	·_consts+528(SB),H;A(H),H;A	G,M;A	J,G;A	H,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13251(SB);C 24a,E;L	E,E;d	a2
B	m+0(FP),G
B	32(G),G;A	E,H;A(H)(G*1),H
A	l2+16(FP),J
L	J,J;d	a0;F	38(H),J;O(G)(J*1),J;L	J,J;d	a0;A$24,E;U	a1;a0:A$20,E;a1:S	E,H;A	H,H;A(H)(G*1),H;B	·_consts+272(SB),J;A(J)(G*1),E;L	H,H;s	H,E
A E,r0+24(FP)
V
a2:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn135(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;At	G;r$30,G;t$1,G;f	G,H;AH$4,H;F	72(H),J;B E,(j);A J,8a;N ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;A	E,48a;B	32(G),H;F	16(E),I;B$0,(H)(I*1);F	8(E),I;B$0,(H)(I*1);A	E,I;B$0,(H)(I*1);F	24(E),J;A	J,44a;B	G,E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	48(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;d	a4
A	l0+8(FP),I
F	19(I),M;O(M)(G*1),M;AQ$1,M;AN	a0;F	216(I),M;A(M)(G*1),M;L	M,M;T	a1;a0:F	32(I),M;U	a2;a1:B	·_consts(SB),P;A(P)(G*1),P;S	M,P;A	P,P;A(P)(G*1),M;a2:A	M,M;A(M)(G*1),M;A	J,P;AH$4,J;A	I,I;O(I)(G*1),I;S$56,H;S	M,J;K	I,$1;T	ab;A	P,I;t$3,P;L	P,P;T	a9;U	a5;a3:Q	E,E
A E,r0+16(FP)
V
a4:A	44a,E
A E,r0+16(FP)
V
a5:AK	I;t$268435455,I;K	I,$3;AN	a7;U	a4;a6:S$64,H;A	I,M;a7:F	8(M),I;B(I)(G*1),I;F	8(H),P;B	I,(G)(P*1);A	M,I;B(I)(G*1),I;A	H,P;B	I,(G)(P*1);F	24(M),I;A	I,I;B(I)(G*1),I;F	24(H),P;A	P,P;B	I,(G)(P*1);F	16(M),I;A	I,I;B(I)(G*1),I;F	16(H),P;A	P,P;B	I,(G)(P*1);F	40(M),I;A	I,I;B(I)(G*1),I;F	40(H),P;A	P,P;B	I,(G)(P*1);F	32(M),I;A	I,I;B(I)(G*1),I;F	32(H),P;A	P,P;B	I,(G)(P*1);F	48(M),I;A	I,I;B(I)(G*1),I;F	48(H),P;A	P,P;B	I,(G)(P*1);F	56(M),I;A	I,I;B(I)(G*1),I;F	56(H),P;A	P,P;B	I,(G)(P*1);F	64(M),I;K	I,J;T	a6;U	a4;a8:AK	P;a9:F	8(M),Z;B(Z)(G*1),Z;F	8(H),R;B	Z,(G)(R*1);A	M,Z;B(Z)(G*1),Z;A	H,R;B	Z,(G)(R*1);S$16,H;S$16,M;K	P,$1;T	a8;U	a5;aa:S$16,H;A	I,M;ab:F	4(M),I;A	I,I;A(I)(G*1),I;A	M,P;A(P)(G*1),P;F	8(M),Z;A	Z,Z;A(Z)(G*1),Z;F	8(H),R;A	R,R;A	Z,(G)(R*1);F	4(H),R;A	R,R;A	I,(G)(R*1);A	H,I;A	P,(G)(I*1);L$65280,Z;d	ac;A	P,I;n(G)(I*1);ac:F	12(M),I;A	I,I;A(I)(G*1),I;F	12(H),P;A	P,P;A	I,(G)(P*1);F	16(M),I;K	I,J;T	aa;U	a4

TEXT ·Fn13548(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),I;A	I,52a;F-16(I),P;A	P,80(E);F	4(J),Z;A(Z)(H*1),Z;F	4(G),R;A(R)(H*1),R;F-8(I),W;A	M,(H)(W*1);S$-12,I;A	R,(H)(I*1);A	P,I;L$4,Z;A$9037322,R;A$8891405,W;s	W,R;L$1,Z;A$9114399,Z;s	Z,R;A	R,(H)(I*1);Q	J,J;A$9199660,G;A	P,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	52a,E;A	E,80(H)
V

TEXT ·Fn13556(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),Z;A	Z,84a;F-16(Z),Y;A	Y,80(E);A	Y,c;A	G,(H)(c*1);F	4(G),c;A(c)(H*1),c;F-8(Z),X;F	16(J),G;L$64,c;A$262,c;A	Y,I;A$6,Y;s	Y,c;A	c,(H)(X*1);A(G)(H*1),Y;F	240(Y),c;A(c)(H*1),H;A	J,G;A$1,P;A	I,Z;Q	R,R;A	R,W;A	H,J;A	M,I;A	Y,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn12023(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	84a,E;A	E,80(H)
V

TEXT ·Fn13571(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;L	J,J;d	a0;A	J,E;U	a4;a0:L	G,G;T	a2;Q	E,E
A E,r0+16(FP)
V
a1:A	I,G;a2:K	J,G;d	a3;F	8(G),I;A(I)(H*1),I;L	I,I;T	a1;K	J,G;a3:AS	CL;O	CL,E
A E,r0+16(FP)
V
a4:K	G,J;d	a5;S$8,J;A(J)(H*1),J;L	J,J;T	a4;A	E,J;U	a0;a5:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn13592(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A(M)(I*1),J;F	20(J),M;A(M)(I*1),M;S$100,M;A(M)(I*1),I;L	I,I;d	a1;B	64(E),M;C	I,I;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty4(SB),I;k	P,I;T	a5;B(H),I;w$-24;N	I;w$24
B	m+0(FP),I
K	40(I),$0;d	a4;U	a2;a1:B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13591(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:B	H,I;a4:S$32,80(I)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn13613(SB),$40-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	96(E),Z;A	P,R;f	Z,P;K	P,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),P;F-32(R),Z;A	Z,80(E);B	·_consts+536(SB),Z;A(Z)(P*1),Z;L	Z,Z;d	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
U	a3;a1:S$32,80(E)
V
a2:
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),M
a3:F	8(Z),R;g	R,P;C(P),P;B	64(E),R;k	R,P;AC	a6;B	56(E),R;v$4,P;B(R)(P*1),W;B	8(R)(P*1),H;B	Ty8(SB),P;k	W,P;T	a5;A	Z,28a;B(H),P;N	P
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),P;A	28a,Z;A	Z,Z;A(Z)(P*1),Z;L	Z,Z;T	a2;U	a1;a4:
V
a5:B	W,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn13659(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),I;F-16(I),P;A	P,80(E);B	·_consts+496(SB),Z;A(H)(Z*1),Z;L	Z,Z;T	ax;F	8(G),Z;O(Z)(H*1),Z;K	Z,$10;T	a0;A	G,R;A(R)(H*1),G;F	16(G),R;O(R)(H*1),Z;S$8,G;a0:O	R9B,Z;S$-2,Z;C	Z,Z;k	Z,$17;Ah	ae;AP ·Fn13659_jt110(SB),R;U(R)(Z*8);AA$0x0F;AA$0x1F;AA$0x80;AV$0x22DD0077;AA$0x0F;AA$0x1F;AA$0x80;AV$0xDD22FF88;U ac;AA$0x0F;AA$0x1F;AA$0x80;AV$0x1D98C20E;AA$0x0F;AA$0x1F;AA$0x80;AV$0xE2673DF1;U a1;AA$0x0F;AA$0x1F;AA$0x80;AV$0x1D95AA38;AA$0x0F;AA$0x1F;AA$0x80;AV$0xE26A55C7;U a2;AA$0x0F;AA$0x1F;AA$0x80;AV$0x1D95B61D;AA$0x0F;AA$0x1F;AA$0x80;AV$0xE26A49E2;U a3;AA$0x0F;AA$0x1F;AA$0x80;AV$0x1DA96CCB;AA$0x0F;AA$0x1F;AA$0x80;AV$0xE2569334;U a4;AA$0x0F;AA$0x1F;AA$0x80;AV$0x1DA73541;AA$0x0F;AA$0x1F;AA$0x80;AV$0xE258CABE;U a5;AA$0x0F;AA$0x1F;AA$0x80;AV$0x1D873C1E;AA$0x0F;AA$0x1F;AA$0x80;AV$0xE278C3E1;U a6;AA$0x0F;AA$0x1F;AA$0x80;AV$0x22E556AF;AA$0x0F;AA$0x1F;AA$0x80;AV$0xDD1AA950;U ab;AA$0x0F;AA$0x1F;AA$0x80;AV$0x1D8420E2;AA$0x0F;AA$0x1F;AA$0x80;AV$0xE27BDF1D;U a7;AA$0x0F;AA$0x1F;AA$0x80;AV$0x1D841863;AA$0x0F;AA$0x1F;AA$0x80;AV$0xE27BE79C;U a8;AA$0x0F;AA$0x1F;AA$0x80;AV$0x22E2518A;AA$0x0F;AA$0x1F;AA$0x80;AV$0xDD1DAE75;U a9;AA$0x0F;AA$0x1F;AA$0x80;AV$0x22E56294;AA$0x0F;AA$0x1F;AA$0x80;AV$0xDD1A9D6B;U aa;AA$0x0F;AA$0x1F;AA$0x80;AV$0x22E00083;AA$0x0F;AA$0x1F;AA$0x80;AV$0xDD1FFF7C;U ad;a1:A$8482294,G;U	af;a2:A$8524692,G;U	af;a3:A$8850815,G;U	af;a4:A$8423666,G;U	af;a5:A	G,Z;A(Z)(H*1),Z;S$16,Z;A(Z)(H*1),Z;S$4,Z;A(Z)(H*1),Z;S$20,Z;A	Z,G;U	af;a6:A$8987399,G;U	af;a7:A$8952984,G;U	af;a8:A$8952703,G;U	af;a9:A$9017202,G;U	af;aa:A$9023364,G;U	af;ab:N Hp6(SB);U	az;ac:A$8787396,G;U	af;ad:A$8524527,G;U	af;ae:A$8793884,G;af:F	8(M),Z;O(Z)(H*1),Z;K	Z,$10;T	ag;A	M,R;A(R)(H*1),M;F	16(M),R;O(R)(H*1),Z;S$8,M;ag:O	R9B,Z;S$-2,Z;C	Z,Z;k	Z,$17;Ah	au;AP ·Fn13659_jt299(SB),R;U(R)(Z*8);AA$0x0F;AA$0x1F;AA$0x80;AV$0x8816CC84;AA$0x0F;AA$0x1F;AA$0x80;AV$0x77E9337B;U as;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F8BF36A;AA$0x0F;AA$0x1F;AA$0x80;AV$0x90740C95;U ah;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F8BEAEB;AA$0x0F;AA$0x1F;AA$0x80;AV$0x90741514;U ai;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F88E0AD;AA$0x0F;AA$0x1F;AA$0x80;AV$0x90771F52;U aj;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F85C20B;AA$0x0F;AA$0x1F;AA$0x80;AV$0x907A3DF4;U ak;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F85B2C0;AA$0x0F;AA$0x1F;AA$0x80;AV$0x907A4D3F;U al;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F943025;AA$0x0F;AA$0x1F;AA$0x80;AV$0x906BCFDA;U am;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F750B69;AA$0x0F;AA$0x1F;AA$0x80;AV$0x908AF496;U ar;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F942440;AA$0x0F;AA$0x1F;AA$0x80;AV$0x906BDBBF;U an;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F91E950;AA$0x0F;AA$0x1F;AA$0x80;AV$0x906E16AF;U ao;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F774ED8;AA$0x0F;AA$0x1F;AA$0x80;AV$0x9088B127;U ap;AA$0x0F;AA$0x1F;AA$0x80;AV$0x6F7742F3;AA$0x0F;AA$0x1F;AA$0x80;AV$0x9088BD0C;U aq;AA$0x0F;AA$0x1F;AA$0x80;AV$0x8816C405;AA$0x0F;AA$0x1F;AA$0x80;AV$0x77E93BFA;U at;ah:A$8482294,M;U	av;ai:A$8524692,M;U	av;aj:A$8850815,M;U	av;ak:A$8423666,M;U	av;al:A	M,M;A(M)(H*1),M;S$16,M;A(M)(H*1),M;S$4,M;A(M)(H*1),M;S$20,M;U	av;am:A$8987399,M;U	av;an:A$8952984,M;U	av;ao:A$8952703,M;U	av;ap:A$9017202,M;U	av;aq:A$9023364,M;U	av;ar:N Hp6(SB);U	ay;as:A$8787396,M;U	av;at:A$8524527,M;U	av;au:A$8793884,M;av:
B	E,m+0(FP)
A	I,36a;F-8(I),Z;A	M,(H)(Z*1);S$-12,I;A	J,(H)(I*1);A	P,I;A	G,(H)(I*1);A$8612428,J;A	P,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13878(SB)
B	m+0(FP),H
K	40(H),$0;T	aw;B	H,E;A	36a,I;U	ax;aw:
V
ax:A	I,80(E)
V
ay:U	ay;az:U	az

TEXT ·Fn13683(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	8(J),I;O(I)(H*1),I;K	I,$5;T	a0;A	J,I;AI(H)(I*1),X0;U	a1;a0:
A	G,l1+12(FP)
B E,(j);A J,8a;N ·gcasmFwdFn13654(SB);AI 16a,X0
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),H
A	l1+12(FP),G
a1:F	8(G),I;O(H)(I*1),I;K	I,$5;T	a2;A	G,G;AI(H)(G*1),X1;U	a5;a2:AI	X0,40a;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn13654(SB);AI 16a,X0
B	m+0(FP),G
K	40(G),$0;d	a4;a3:Q	E,E
A E,r0+16(FP)
V
a4:BI	X0,X1;AI	40a,X0;a5:Ag	X0,X1;A$1,G;A$-1,H;Ak	H,G;Ag	X1,X0;A$0,E;s	G,E;CMOVLPS	G,E
A E,r0+16(FP)
V

TEXT ·Fn13707(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;L	M,M;d	a0;A	J,E;A	G,I;U	a2;a0:F(M)(J*1),G;A	G,G;u$0,(H)(G*1);A	J,E
A E,r0+24(FP)
V
a1:n	J;a2:A	G,P;O(H)(P*1),P;B	·_consts+48(SB),Z;S	Z,P;O(H)(P*1),P;A	J,Z;u	R8B,(H)(Z*1);n	G;F(M)(I*1),P;K	G,P;AZ	a1;A	E,J;U	a0

TEXT ·Fn13736(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);A J,8a;N ·gcasmFwdFn13734(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),E
A	l0+8(FP),G
F	120(G),H;A(H)(E*1),H;F	124(G),J;A(J)(E*1),J;f$-128,G;A(G)(E*1),G
A	l1+12(FP),I
F	8(I),M;A	G,(E)(M*1);F	4(I),M;A	J,(E)(M*1);A	I,J;A	H,(E)(J*1);L$65280,G;d	a0;A	H,G;n(E)(G*1);a0:
V
a1:
V

TEXT ·Fn13762(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	32(J),H;B$0,(E)(H*1);F	24(J),H;B$0,(E)(H*1);F	16(J),H;B$0,(E)(H*1);F	8(J),H;B$0,(E)(H*1);A	J,H;B$0,(E)(H*1);F	4(G),H;O(E)(H*1),H;AQ$6,H;AZ	a0;A	G,H;n(E)(H*1);a0:F	20(J),H;A	G,(E)(H*1)
V

TEXT ·Fn13784(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;B	·_consts+544(SB),G;A(G)(E*1),G;B	·_consts+552(SB),H;L	J,J;A$9945,J;s	G,J;A	J,(E)(H*1);B	·_consts+560(SB),G;A(G)(E*1),G;A$9944,H;s	G,H;B	·_consts+376(SB),G;A	H,(E)(G*1);B	·_consts+568(SB),G;A(G)(E*1),G;A$9946,H;s	G,H;B	·_consts+576(SB),G;A	H,(E)(G*1)
V

TEXT ·Fn13853(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),I;A	I,48a;F-16(I),P;A	P,80(E);F-8(I),P;A	P,52a;B$0,(H)(P*1);F-8(I),H;A	J,G;Q	M,M;A	H,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13854(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;A	52a,J;A(G)(J*1),I;L	I,I;d	a0;F	16(I),M;A(M)(G*1),M;F(I)(M*1),I;F	20(I),I;A	I,I;u$0,(G)(I*1);A(G)(J*1),G;U	a1;a0:Q	G,G;a1:A	48a,J;A	J,80(H);A	G,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn13879(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;A	I,60a;F-16(I),P;A	P,80(E);F-4(I),P;A	G,(H)(P*1);F-8(I),P;A	P,68a;A$0,(H)(P*1);F-8(I),H;A	G,M;A	J,G;A	H,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13849(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H;B	·_consts+584(SB),I;A(I)(H*1),J;A	68a,I;A(I)(H*1),G;A	G,64a;Q	M,M;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A	64a,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
V
a1:A	60a,E;A	E,80(G)
V

TEXT ·Fn14085(SB),$32-12
D
B m+0(FP),E
B	32(E),H;B	·_consts+592(SB),I;O(H)(I*1),I;L	I,I;T	a0
B	E,m+0(FP)
B	120(E),H;B	128(E),I;B	704(H),H;B	E,J;A$28120000,G;A$64,M;B	I,E;N	H
B	m+0(FP),H
B	32(H),H;B	·_consts+592(SB),I;u$1,(H)(I*1);B	·_consts+600(SB),I;L	E,E;A$0,P;Ac	E,P;K	P,$64;A$64,Z;CMOVLGE	Z,P;A	P,(H)(I*1);a0:g	·_consts+608(SB),H;A(H),E
A E,r0+8(FP)
V

TEXT ·Fn14086(SB),$32-12
D
B m+0(FP),E
B	32(E),H;B	·_consts+592(SB),I;O(H)(I*1),I;L	I,I;T	a0
B	E,m+0(FP)
B	120(E),H;B	128(E),I;B	704(H),H;B	E,J;A$28120000,G;A$64,M;B	I,E;N	H
B	m+0(FP),H
B	32(H),H;B	·_consts+592(SB),I;u$1,(H)(I*1);B	·_consts+600(SB),I;L	E,E;A$0,P;Ac	E,P;K	P,$64;A$64,Z;CMOVLGE	Z,P;A	P,(H)(I*1);a0:g	·_consts+616(SB),H;A(H),E
A E,r0+8(FP)
V

TEXT ·Fn14122(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	H,64a;A	80(E),J;A	J,56a;F-272(J),H;A	H,60a;A	H,80(E);S$-132,J;Q	G,G;A$128,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	56a,G;F-4(G),H;B	64a,I;A$268435456,(I)(H*1);F-136(G),H
A	l1+12(FP),P
A	P,(I)(H*1);S$-136,G
B	m+0(FP),E
A	l0+8(FP),J
A	60a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn14121(SB);C 24a,E;A	56a,H
B	m+0(FP),I
A	H,80(I)
V

TEXT ·Fn14152(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),G;A	G,52a;F-32(G),H;A	H,56a;A	H,80(E);F-16(G),J;A	J,60a;A	H,G;B E,(j);A J,8a;A G,12a;N ·Fn14153(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A	60a,J;A	56a,G
A	l1+12(FP),M
A	l2+16(FP),I
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn14154(SB)
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),G
L	G,G;d	a0;B	32(E),H;F	8(G),I;B(I)(H*1),M;A	52a,P;F-8(P),Z;B(Z)(H*1),R;B	R,(H)(I*1);A	G,G;B(G)(H*1),I;A	60a,J;A	J,R;B(R)(H*1),W;B	W,(H)(G*1);B	I,(H)(R*1);B	M,(H)(Z*1);U	a1;a0:A	60a,J;a1:B E,(j);A J,8a;N ·gcasmFwdFn31597(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A	56a,J;B E,(j);A J,8a;N ·gcasmFwdFn31597(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:A	52a,E;A	E,80(G)
V

TEXT ·Fn14153(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A$8,G;B E,(j);A J,8a;A G,12a;N ·Fn31610(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;d	a0;K	E,$-2;T	a1;B	H,E;A$9722699,J;B E,(j);A J,8a;N ·gcasmFwdFn14149(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;N Hp6(SB);U	a7;a0:B	H,E
A	l1+12(FP),J
A$8,G;B E,(j);A J,8a;A G,12a;N ·Fn31610(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;d	a4;K	E,$-2;d	a2;a1:B	H,E;B E,(j);N ·gcasmFwdFn14151(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;N Hp6(SB);U	a6;a2:B	H,E;A$9722699,J;B E,(j);A J,8a;N ·gcasmFwdFn14149(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;N Hp6(SB);U	a5;a3:
V
a4:
V
a5:U	a5;a6:U	a6;a7:U	a7

TEXT ·Fn14168(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A(I)(H*1),I;L	I,I;T	a0;Q	H,H;U	a2;a0:S$12,J;A(J)(H*1),J;F(J)(I*4),J;F-4(J),J;A	J,J;A(J)(H*1),H;BB$28,I,J;L	H,H;d	a1;A	H,H;AP(H)(H*1),H;AP	1(H),H;BSRQ	H,H;g$-32,H;NEGQ	H;f	H,J;F	4(J),H;U	a2;a1:F-28(J),H;a2:L	H,H;d	a8;F-1(G),J;L	J,G;T	a4;BTSQ$32,G;BSFQ	G,G;F(H)(G*1),E;F-1(E),E;L	G,G;T	a3;B	G,56a;A	E,44a;N ·gcasmH84(SB);B	56a,E;L	E,E;B	E,G;A	44a,E;a3:d	a9;Q	H,H;DIVL	G
A E,r0+16(FP)
V
a4:Am	X0,X0;Aq	G,X0;Am	X1,X1;Aq	H,X1;AI	X1,48a;B E,(j);AI X0,8a;N ·gcasmFwdFn37884(SB);AI 16a,X0;AI	48a,X1;DIVSD	X0,X1;AI	·gcf64_3eb0c6f7a0b5ed8d(SB),X2;BG	X2,X1;Am	X2,X2;Ag	X2,X1;AC	a6;AI	·gcf64_41f0000000000000(SB),X0;Ag	X0,X1;AZ	a5;A$-1,G;U	a7;a5:CVTTSD2SQ	X1,G;U	a7;a6:Q	G,G;a7:F	1(G),E
A E,r0+16(FP)
V
a8:A$1,E
A E,r0+16(FP)
V
a9:N	Tdiv(SB);AB	E,E

TEXT ·Fn14292(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;B	·_consts+624(SB),H;A(H)(G*1),H;L	H,H;d	a0;B	·_consts+632(SB),I;A(I)(G*1),I;U	a3;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:AK	H;S$176,I;a3:F	68(I),M;A	M,M;A(G)(M*1),M;K	M,J;d	a4;K	H,$1;T	a2;Q	E,E;U	a1;a4:A	I,E;U	a1

TEXT ·Fn14298(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	80(E),M;A	M,52a;S$-16,M;A	M,80(E);A	M,P;S$20,I;A	I,(H)(P*1);B	·_consts+640(SB),I;A(H)(I*1),J;A$8635152,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn14294(SB)
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),G
L$81,G;d	a0;B	32(E),G;g	·_consts+648(SB),G;O(G),G;L	G,G;T	a1;a0:A	52a,G;A	G,80(E)
V
a1:A$1,J;B E,(j);A J,8a;N ·gcasmFwdFn37793(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;N Hp6(SB);U	a3;a2:
V
a3:U	a3

TEXT ·Fn14343(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),G;F	28(J),H;A(H)(G*1),H;L	H,H;T	a2;F	16(J),H;A(G)(H*1),J;F-40(J),H;A	H,H;O(G)(H*1),H;F-48(J),I;L	H,H;T	a0;A	J,36a;A	I,32a;A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn14341(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),G;A	36a,J;A	32a,I;a0:B	·_consts+496(SB),H;A(H)(G*1),H;L	H,H;T	a1;F-39(J),H;A	H,H;u$1,(G)(H*1);A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn14341(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;a1:
V
a2:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a4;a3:
V
a4:
V

TEXT ·Fn14441(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;A	G,H;O(H)(E*1),H;A	J,I;u	DL,(E)(I*1);L	H,H;d	a0;Q	H,H;U	a2;a0:
V
a1:n	H;a2:F(H)(G*1),I;F	1(I),I;A	I,I;O(E)(I*1),I;F(H)(J*1),M;F	1(M),M;A	M,M;u	SIB,(E)(M*1);L	I,I;T	a1
V

TEXT ·Fn14495(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+656(SB),I;S	J,I;A(I)(H*1),I;L	I,I;d	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B E,(j);A J,8a;N ·gcasmFwdFn14482(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),I
F	420(I),M;A(M)(H*1),M;K	M,$2;T	a0
A	l1+12(FP),G
A	I,J;U	a3;a0:B	·_consts+672(SB),M;S	M,I;A(H)(I*1),G;A$10,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn14471(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
V
a2:B	32(H),H;B	·_consts+680(SB),E
A	l0+8(FP),G
S	G,E;n(H)(E*1);A	G,J
A	l1+12(FP),G
a3:B	·_consts+664(SB),E;S	J,E;A(E)(H*1),J;K	J,G;d	a4;A	G,(H)(E*1);a4:
V

TEXT ·Fn14496(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+656(SB),I;S	J,I;A(I)(H*1),I;L	I,I;d	a0;B E,(j);A J,8a;N ·gcasmFwdFn14482(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),H
A	l1+12(FP),G
A	l0+8(FP),J
a0:F	420(J),I;A(I)(H*1),I;K	I,$2;d	a1;B	·_consts+672(SB),I;S	J,I;A(H)(I*1),G;A$10,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn14471(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),H;B	·_consts+680(SB),E
A	l0+8(FP),G
S	G,E;n(H)(E*1);A	G,J
A	l1+12(FP),G
a1:B	·_consts+664(SB),E;S	J,E;A(E)(H*1),J;K	J,G;d	a2;A	G,(H)(E*1);a2:
V
a3:
V

TEXT ·Fn14590(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	20(G),I;A(I)(H*1),I;L	I,I;d	a0;A	I,M;U	af;a0:A$0,M;a1:d	a2;A	I,P;U	ac;a2:A$0,P;a3:T	a9;a4:Q	H,H;a5:
B	E,m+0(FP)
L	M,M;T	a6
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,48a;A	P,52a;A$8867711,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn14615(SB)
B	m+0(FP),E
K	40(E),$0;T	a8
A	l1+12(FP),G
A	48a,H
A	l0+8(FP),J
A	52a,P;a6:AF	H,P;L	P,P;T	a7;A$8798766,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn14615(SB)
B	m+0(FP),H
K	40(H),$0;T	a8;a7:
V
a8:
V
a9:F	4(I),Z;A(Z)(H*1),Z;L	Z,Z;d	aa;A	Z,Z;A(Z)(H*1),Z;K	Z,$68;d	ab;aa:A	I,I;A(I)(H*1),I;L	I,I;T	a9;U	a4;ab:A	I,H;U	a5;ac:F	4(I),Z;A(Z)(H*1),Z;L	Z,Z;d	ad;A	Z,Z;A(Z)(H*1),Z;K	Z,$124;d	ae;ad:A	I,I;A(I)(H*1),I;L	I,I;T	ac;L	P,P;A	P,I;U	a2;ae:L	P,P;A	I,Z;A	P,I;A	Z,P;U	a3;af:F	4(I),P;A(P)(H*1),P;L	P,P;d	ag;A	P,P;A(P)(H*1),P;K	P,$60;d	ah;ag:A	I,I;A(I)(H*1),I;L	I,I;T	af;L	M,M;A	M,I;U	a0;ah:L	M,M;A	I,P;A	M,I;A	P,M;U	a1

TEXT ·Fn14667(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,I;A(I)(H*1),I;L	I,I;d	a0
B	E,m+0(FP)
A	J,l0+8(FP)
S$4,G;U	a2;a0:Q	E,E
A E,r0+16(FP)
V
a1:S$4,G;a2:F	24(J),M;A(M)(H*1),M;L	M,M;d	a6;A	M,60a;A	G,56a;A	I,64a;A	M,G;g	H,G;AJ(G),J;A	J,68a;B E,(j);A J,8a;N ·gcasmFwdFn14713(SB);C 16a,E;A	E,44a;A	64a,G;A	G,G
B	m+0(FP),E
g	32(E),G;AJ(G),J;B E,(j);A J,8a;N ·gcasmFwdFn14713(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;A	44a,I;K	E,I;T	a3;A	68a,E;A	64a,J;A	60a,I;U	a9;a3:A	60a,E;A	64a,J;a4:A	E,I;g	H,I;AJ(I),I;A	J,M;g	H,M;AJ(M),M;K	M,I;A$-1,I;A$1,E;AM	E,I;a5:L	I,I;d	a7;B	G,E;A	56a,G
A	l0+8(FP),J
a6:A	G,I;A(H)(I*1),I;L	I,I;T	a1;U	a0;a7:
A E,r0+16(FP)
V
a8:A	68a,E;A	48a,J;A	52a,I;a9:O	AL,M;L	M,M;d	aa;A	J,48a;n	I;A	I,52a;A	I,I;g	I,H;AJ(H),J;A	J,68a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn14713(SB);C 16a,E;A	E,40a;A	48a,G;n	G;A	G,48a;A	G,G
B	m+0(FP),E
g	32(E),G;AJ(G),J;B E,(j);A J,8a;N ·gcasmFwdFn14713(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;A	40a,I;K	E,I;d	a8;A	52a,E;A	48a,J;U	a4;aa:A$1,E;Q	I,I;U	a5

TEXT ·Fn148(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	8(J),I;O(I)(H*1),I;K	I,$8;T	a0;F	8(G),I;O(I)(H*1),I;K	I,$8;T	a0;A	J,I;A(I)(H*1),I;S$20,I;A(I)(H*1),I;S$96,I;A(H)(I*1),I;A	G,P;A(P)(H*1),P;S$20,P;A(P)(H*1),P;S$96,P;A(H)(P*1),H;K	H,I;d	a1;a0:B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13586(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2
A E,r0+16(FP)
V
a1:A$2,J;A$8542614,G;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13870(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn15121(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	aa;a0:F-32(P),I;A	I,80(E);L	J,J;d	a6
B	E,m+0(FP)
A	J,I;A(I)(M*1),I;K	I,$-1;d	a5
A	J,l0+8(FP)
A	I,40a;A	I,G;A(G)(M*1),G;K	G,$-1;d	a1;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn37849(SB)
B	m+0(FP),E
B	32(E),M
A	l0+8(FP),J
A	40a,I;a1:F	4(I),G;A(G)(M*1),G;K	G,$-1;d	a2;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn37849(SB)
B	m+0(FP),E
B	32(E),M
A	l0+8(FP),J
A	40a,I;a2:F	8(I),G;A(G)(M*1),G;K	G,$-1;d	a3;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn37849(SB)
B	m+0(FP),E
B	32(E),M;A	40a,I;a3:F	20(I),G;A	G,44a;A(G)(M*1),J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	40a,J;F	24(J),H;A(H)(G*1),H;A	44a,I;A(G)(I*1),G;K	G,H;d	a4;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	40a,J;a4:B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),M
A	l0+8(FP),J
a5:g	·_consts+688(SB),M;C(M),I;B	64(E),M;k	M,I;AC	a9;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a8;B(H),G;w$-16;N	G;w$16
B	m+0(FP),G
K	40(G),$0;d	a7
V
a6:B	E,G;a7:S$32,80(G)
V
a8:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);aa:U	aa

TEXT ·Fn15143(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),I;F-16(I),P;A	P,80(E);B	·_consts+696(SB),P;A(H)(P*1),Z;L	Z,Z;T	a0;B	·_consts+704(SB),Z;A(Z)(H*1),Z;A	Z,(H)(P*1);a0:
B	E,m+0(FP)
A	I,60a;S$-4,I;A	M,(H)(I*1);B	·_consts+696(SB),I;A(I)(H*1),J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn38011(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a1
V
a1:A	60a,E;A	E,80(H)
V

TEXT ·Fn153(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F-32(J),H;A	H,H;A(H)(G*1),H;L	H,H;d	a0;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn369(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),G
A	l0+8(FP),J
a0:F-24(J),H;A	H,H;A(G)(H*1),H;L	H,H;d	a1;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn369(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),G
A	l0+8(FP),J
a1:F-20(J),H;A	H,H;A(G)(H*1),H;L	H,H;d	a2;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn369(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),G
A	l0+8(FP),J
a2:F-16(J),H;A	H,H;A(G)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn373(SB)
B	m+0(FP),E
K	40(E),$0;T	a3
A	l0+8(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),G
K	40(G),$0;T	a3
V
a3:
V

TEXT ·Fn15438(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn15436(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a4;L	E,E;T	a0;Q	E,E;U	a2;a0:B	32(H),G;F	4(E),I;A(I)(G*1),I;K	I,$2;d	a3;K	I,$16;d	a1;Q	E,E;U	a2;a1:F	48(E),I;A(I)(G*1),J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn15578(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4;a2:
A E,r0+16(FP)
V
a3:A	E,J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn15408(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a5;a4:Q	E,E
A E,r0+16(FP)
V
a5:
A E,r0+16(FP)
V

TEXT ·Fn15439(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);Q	M,M;A$1,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn15396(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a4;L	E,E;T	a0;Q	E,E;U	a2;a0:B	32(H),G;F	4(E),I;A(I)(G*1),I;K	I,$2;d	a3;K	I,$16;d	a1;Q	E,E;U	a2;a1:F	48(E),I;A(I)(G*1),J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn15578(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4;a2:
A E,r0+16(FP)
V
a3:A	E,J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn15408(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a5;a4:Q	E,E
A E,r0+16(FP)
V
a5:
A E,r0+16(FP)
V

TEXT ·Fn15440(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);A$1,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn15396(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a4;L	E,E;T	a0;Q	E,E;U	a2;a0:B	32(H),G;F	4(E),I;A(I)(G*1),I;K	I,$2;d	a3;K	I,$16;d	a1;Q	E,E;U	a2;a1:F	48(E),I;A(I)(G*1),J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn15578(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4;a2:
A E,r0+24(FP)
V
a3:A	E,J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn15408(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a5;a4:Q	E,E
A E,r0+24(FP)
V
a5:
A E,r0+24(FP)
V

TEXT ·Fn15493(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;g	·_consts+712(SB),I;C(I),I;B	64(E),M;k	M,I;AC	a7;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty2(SB),I;k	P,I;T	a6
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A$8,J;w$-24;N	G;w$24
B	m+0(FP),G
K	40(G),$0;T	a0;L	E,E;d	a3;B	32(G),H;A	E,I;B$0,(H)(I*1)
A	l0+8(FP),J
L	J,J;d	a2;A	E,52a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn15578(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;B	32(G),I;A	52a,J;F	4(J),M;A	E,(I)(M*1);L	E,E;T	a1;B	·_consts+688(SB),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a5;B	56(G),M;v$4,I;B(I)(M*1),E;B	8(I)(M*1),H;B	Ty6(SB),I;k	E,I;T	a4;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a0:Q	E,E
A E,r0+16(FP)
V
a1:A	J,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V
a4:B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);AB	E,E

TEXT ·Fn15558(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
B	32(E),I;F-32(Z),P;A	P,80(E);g	·_consts+720(SB),I;A(I),I;L	I,I;d	a1;B	64(E),P;C	I,I;k	P,I;AC	a6;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty7(SB),I;k	Z,I;T	a5;B(H),I;w$-32;N	I;w$32
B	m+0(FP),I
K	40(I),$0;d	a4;U	a2;a1:B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn15555(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:B	H,I;a4:S$32,80(I)
A E,r0+24(FP)
V
a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn15559(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	J,J;T	a0;A$-1,G;U	a4;a0:L	G,G;T	a1;A$-1,G;U	a4;a1:
B	E,m+0(FP)
A	M,l2+16(FP)
B	32(E),H;g	·_consts+728(SB),H;A$0,(H);A	J,I;A	G,J;A$1,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn37951(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a5
A	l2+16(FP),G
K	E,G;AN	a4;B	32(H),G;B	·_consts+728(SB),H;A(G)(H*1),H;F-2(H),J;K	J,$73;Ah	a2;B	·_consts+736(SB),J;F(J)(H*2),H;F-4(H),H;A	H,H;l(G)(H*1),G;U	a3;a2:A$1500,G;a3:AO	G;a4:A	G,E
A E,r0+24(FP)
V
a5:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn1556(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;T	a0;Q	H,H;U	a2;a0:B	32(E),H;A	J,I;A(I)(H*1),I;L	I,I;T	a1;Q	H,H;U	a2;a1:A	I,I;A(I)(H*1),H;a2:
B	E,m+0(FP)
L	H,H;T	a3;A$11,J;A$1,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;T	a4;A$-1,E
A E,r0+16(FP)
V
a3:
A	G,l1+12(FP)
A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn1557(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a5;a4:Q	E,E
A E,r0+16(FP)
V
a5:L	E,E;T	a6;A$-1,E
A E,r0+16(FP)
V
a6:B	32(H),G
A	l1+12(FP),H
A	H,J;A	E,(G)(J*1);F	4(E),J;A(J)(G*1),J;S$8,H;L$64,J;A$262,J;A$6,I;s	I,J;A	J,(G)(H*1);Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn15562(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;T	a0;Q	G,G;U	a7;a0:B	32(E),G;F	16(J),H;A(H)(G*1),H;L	H,H;T	a1;Q	G,G;U	a7;a1:F	12(J),I;A(I)(G*1),I;L	I,I;d	a3;F	20(J),H;A(H)(G*1),H;L	H,H;T	a2;Q	G,G;U	a7;a2:S$28,J;A(G)(J*1),J;L	J,J;d	a4;Q	G,G;U	a7;a3:S$28,J;A(G)(J*1),J;L	J,J;d	a4;Q	G,G;U	a7;a4:L	H,H;T	a5;Q	G,G;U	a7;a5:F	20(H),J;O(G)(J*1),J;L$3,J;d	a6;Q	G,G;U	a7;a6:A	H,H;A(H)(G*1),G;a7:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn15563(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;T	a0;Q	G,G;U	a7;a0:B	32(E),G;F	16(J),H;A(H)(G*1),H;L	H,H;T	a1;Q	G,G;U	a7;a1:F	12(J),I;A(I)(G*1),I;L	I,I;d	a3;F	20(J),H;A(H)(G*1),H;L	H,H;T	a2;Q	G,G;U	a7;a2:S$28,J;A(G)(J*1),J;L	J,J;d	a4;Q	G,G;U	a7;a3:S$28,J;A(G)(J*1),J;L	J,J;d	a4;Q	G,G;U	a7;a4:L	H,H;T	a5;Q	G,G;U	a7;a5:F	20(H),J;O(G)(J*1),J;L$3,J;d	a6;Q	G,G;U	a7;a6:S$8,H;A(H)(G*1),G;a7:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn15581(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	G,J;d	a2;L	J,J;d	a1;L	G,G;d	a0;B	32(E),H;U	a4;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:A$1,E
A E,r0+16(FP)
V
a3:n	J;n	G;a4:A	J,I;O(I)(H*1),I;A	G,M;O(M)(H*1),M;K	M,I;T	a5;L	I,I;T	a3;A$1,E
A E,r0+16(FP)
V
a5:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn15627(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;d	a0
B	E,m+0(FP)
B	32(E),H;F	8(J),I;A(I)(H*1),I;L	I,I;d	a1
A	J,l0+8(FP)
U	a3;a0:
V
a1:F	32(J),M;A$0,(H)(M*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn15617(SB)
B	m+0(FP),H
K	40(H),$0;d	a0;a2:
V
a3:F	32(I),M;A$0,(H)(M*1);F	8(I),M;A$0,(H)(M*1);A	I,M;A(M)(H*1),H;A	H,36a;A	I,J;A	J,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn15617(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),H;A	36a,I;L	I,I;T	a3
A	l0+8(FP),J
U	a1

TEXT ·Fn15697(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a2
A	J,l0+8(FP)
B	32(E),H;F	20(J),Z;A(H)(Z*1),H;L	H,H;d	a0;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn15273(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),E;U	a1;a0:Q	J,J;A	J,G;A	G,M;A$1,I;A	G,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn15147(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),E;a1:
A	l0+8(FP),G
F	16(G),H;A$6,(E)(H*1);A	G,G;A$2,(E)(G*1)
V
a2:Q	J,J;A	J,G;A	G,M;A$1,I;A	G,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn15147(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:
V
a4:
V

TEXT ·Fn15712(SB),$32-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	96(E),Z;A	P,R;f	Z,P;K	P,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),P;F-32(R),Z;A	Z,80(E);F	272(J),Z;A(Z)(P*1),Z;L	Z,Z;T	a1;B	E,P;U	a3;a1:S$44,Z;A(Z)(P*1),P;L	P,P;T	a2;B	E,P;U	a3;a2:B	64(E),Z;C	P,P;k	Z,P;AC	a6;B	56(E),Z;v$4,P;B(Z)(P*1),R;B	8(Z)(P*1),H;B	Ty8(SB),P;k	R,P;T	a5
B	E,m+0(FP)
B(H),P;N	P
B	m+0(FP),P
K	40(P),$0;T	a4;a3:S$32,80(P)
V
a4:
V
a5:B	R,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn15713(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(Z),P;A	P,80(E);F	272(J),P;A(P)(I*1),P;L	P,P;T	a1;B	E,I;U	a3;a1:S$48,P;A(P)(I*1),I;L	I,I;T	a2;B	E,I;U	a3;a2:B	64(E),P;C	I,I;k	P,I;AC	a6;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty0(SB),I;k	Z,I;T	a5
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a4;a3:S$32,80(I)
V
a4:
V
a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn15714(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(Z),P;A	P,80(E);F	272(J),P;A(P)(I*1),P;L	P,P;T	a1;B	E,I;U	a3;a1:S$52,P;A(P)(I*1),I;L	I,I;T	a2;B	E,I;U	a3;a2:B	64(E),P;C	I,I;k	P,I;AC	a6;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty0(SB),I;k	Z,I;T	a5
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a4;a3:S$32,80(I)
V
a4:
V
a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn15717(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	G,G;T	a0;Q	E,E;U	a5;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn15578(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a5;B	32(G),H
A	l0+8(FP),Z
F	20(Z),R;A(H)(R*1),J;L	J,J;d	a1;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn15273(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;U	a4;a1:B	G,E;Q	J,J;A	J,G;A	G,M;A$1,I;A	G,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn15147(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:B	32(H),G;a4:
A	l0+8(FP),H
F	16(H),J;A$6,(G)(J*1);A	H,H;A$2,(G)(H*1);Q	E,E;a5:
A E,r0+16(FP)
V

TEXT ·Fn15730(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a5;B	32(E),G;F	64(J),H;A(H)(G*1),H;L	H,H;T	a0;Q	E,E;U	a4;a0:S$68,J;A(J)(G*1),J;L	J,J;T	a1;A	H,J;a1:F	4(J),H;A(H)(G*1),H;K	H,$1;T	a3;F	44(J),H;A(H)(G*1),H;L	H,H;d	a2;A$1,E;U	a4;a2:F	48(J),H;A(H)(G*1),G;L	G,G;d	a3;A$1,E;U	a4;a3:Q	E,E;a4:
A E,r0+16(FP)
V
a5:A$-1,E
A E,r0+16(FP)
V

TEXT ·Fn1579(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	16(J),I;A(I)(H*1),M;K	G,M;d	a4;L$1,M;A$0,P;A	M,Z;s	P,M;L	M,M;T	a3;S$8,J;A(J)(H*1),J;K	G,J;d	a2;L	J,J;d	a1;L	G,G;d	a0;A	G,E;U	aa;a0:Q	E,E;U	a6;a1:Q	E,E;U	a6;a2:A$1,E;U	a6;a3:Q	E,E;U	a5;a4:A$1,E
A E,r0+16(FP)
V
a5:
A E,r0+16(FP)
V
a6:L	E,E;T	a7;Q	E,E;U	a5;a7:L	Z,Z;d	a8;A$1,E;U	a5;a8:A	G,(H)(I*1);A$1,E;U	a5;a9:n	J;n	G;aa:A	J,M;O(M)(H*1),M;A	G,P;O(P)(H*1),P;K	P,M;T	ab;L	M,M;T	a9;A	E,G;A$1,E;U	a6;ab:A	E,G;Q	E,E;U	a6

TEXT ·Fn15795(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
L	G,G;T	a0;A$-1,E;U	a5;a0:L	M,M;T	a1;A$-1,E;U	a5;a1:
B	E,m+0(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
A	P,l4+24(FP)
A	G,J;A$9151943,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn16059(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;T	a2;A$-1,E;U	a5;a2:A	E,J
A	l2+16(FP),G
A	l3+20(FP),M
A	l4+24(FP),I
B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn16062(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+32(FP)
V
a4:L	E,E;d	a6;K	E,$2;d	a5;L	E,E;A$0,E;A$-1,G;BE	G,E;a5:
A E,r0+32(FP)
V
a6:A$1,E
A E,r0+32(FP)
V

TEXT ·Fn15804(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a9;a0:F-32(P),I;A	I,80(E);L	J,J;d	a3
B	E,m+0(FP)
A	J,I;A(M)(I*1),I;L	I,I;d	a1;B	·_consts+688(SB),P;g	P,M;C(M),M;B	64(E),P;k	P,M;AC	a8;B	56(E),P;v$4,M;B(M)(P*1),Z;B	8(M)(P*1),H;B	Ty6(SB),M;k	Z,M;T	a7
A	J,l0+8(FP)
B(H),G;A	I,J;N	G
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),M
A	l0+8(FP),J
a1:g	·_consts+688(SB),M;C(M),I;B	64(E),M;k	M,I;AC	a6;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty6(SB),I;k	P,I;T	a5;B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;d	a4;a2:
V
a3:B	E,G;a4:S$32,80(G)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:B	Z,E;B	M,J;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:U	a9

TEXT ·Fn15805(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a3;B	32(E),I;g	·_consts+712(SB),I;C(I),I;B	64(E),M;k	M,I;AC	a5;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A$160,J;w$-32;N	G;w$32
B	m+0(FP),G
K	40(G),$0;T	a1;L	E,E;T	a0;B	G,E;Q	J,J;A	J,G;A	G,M;A$18,I;A	G,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn15147(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;Q	E,E
A E,r0+16(FP)
V
a0:A	E,68a;A	E,J;A$160,M;B	G,E;Q	G,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB)
B	m+0(FP),E
A	l0+8(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn15578(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;A	68a,H;F	68(H),J;A	E,(G)(J*1);A	H,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V
a4:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);AB	E,E

TEXT ·Fn1593(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;L	J,J;T	a0;Q	I,I;U	a2;a0:A	J,I;A(I)(H*1),I;L	I,I;T	a1;Q	I,I;U	a2;a1:A	I,I;A(I)(H*1),I;a2:L	I,I;d	a4;F	4(I),J;A(J)(H*1),J;K	J,$14;T	a3;F	8(G),J;A$4,(H)(J*1);A	G,G;B$10,(H)(G*1);Q	E,E
A E,r0+16(FP)
V
a3:F	8(G),I;A$4,(H)(I*1);A	G,G;A	J,J;B	J,(H)(G*1);Q	E,E
A E,r0+16(FP)
V
a4:
B	E,m+0(FP)
A$11,J;A$1,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;d	a5;Q	E,E
A E,r0+16(FP)
V
a5:A$-1,E
A E,r0+16(FP)
V

TEXT ·Fn15978(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,I;U	a4;a1:F	8(J),I;A(I)(M*1),I;L	I,I;T	a2;B	E,I;U	a4;a2:S$44,I;A(I)(M*1),I;L	I,I;T	a3;B	E,I;U	a4;a3:F	16(J),P;B	64(E),Z;C	I,I;A(P)(M*1),J;k	Z,I;AC	a7;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty3(SB),I;k	P,I;T	a6
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a5;a4:S$32,80(I)
V
a5:
V
a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:AB	E,E;U	a8

TEXT ·Fn15979(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,G;U	a4;a1:F	8(J),I;A(I)(M*1),I;L	I,I;T	a2;B	E,G;U	a4;a2:S$48,I;A(I)(M*1),I;L	I,I;T	a3;B	E,G;U	a4;a3:F	16(J),P;B	64(E),Z;C	I,I;A(P)(M*1),J;k	Z,I;AC	a7;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a6
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a5;a4:S$32,80(G)
V
a5:
V
a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:AB	E,E;U	a8

TEXT ·Fn15980(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,G;U	a4;a1:F	8(J),I;A(I)(M*1),I;L	I,I;T	a2;B	E,G;U	a4;a2:S$52,I;A(I)(M*1),I;L	I,I;T	a3;B	E,G;U	a4;a3:F	16(J),P;B	64(E),Z;C	I,I;A(P)(M*1),J;k	Z,I;AC	a7;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a6
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a5;a4:S$32,80(G)
V
a5:
V
a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:AB	E,E;U	a8

TEXT ·Fn15981(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;B	32(E),P;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:F-32(Z),I;A	I,80(E);L	J,J;T	a1;B	E,I;U	a4;a1:F	8(J),I;A(I)(P*1),I;L	I,I;T	a2;B	E,I;U	a4;a2:S$76,I;A(I)(P*1),I;L	I,I;T	a3;B	E,I;U	a4;a3:F	16(J),Z;B	64(E),R;C	I,I;A(Z)(P*1),J;k	R,I;AC	a7;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty0(SB),I;k	Z,I;T	a6
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a5;a4:S$32,80(I)
V
a5:
V
a6:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:AB	E,E;U	a8

TEXT ·Fn15982(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,I;U	a4;a1:F	8(J),I;A(I)(M*1),I;L	I,I;T	a2;B	E,I;U	a4;a2:S$80,I;A(I)(M*1),I;L	I,I;T	a3;B	E,I;U	a4;a3:F	16(J),P;B	64(E),Z;C	I,I;A(P)(M*1),J;k	Z,I;AC	a7;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty3(SB),I;k	P,I;T	a6
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a5;a4:S$32,80(I)
V
a5:
V
a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:AB	E,E;U	a8

TEXT ·Fn15990(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,I;U	a4;a1:F	8(J),I;A(I)(M*1),I;L	I,I;T	a2;B	E,I;U	a4;a2:S$64,I;A(I)(M*1),I;L	I,I;T	a3;B	E,I;U	a4;a3:F	16(J),P;B	64(E),Z;C	I,I;A(P)(M*1),J;k	Z,I;AC	a7;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty3(SB),I;k	P,I;T	a6
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a5;a4:S$32,80(I)
V
a5:
V
a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:AB	E,E;U	a8

TEXT ·Fn16057(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),I;g	·_consts+712(SB),I;C(I),I;B	64(E),M;k	M,I;AC	a3;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),G;A$32,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;L	E,E;d	a0;B	32(G),G;F	8(E),H;B$0,(G)(H*1);A	E,J;B$0,(G)(J*1);F	24(E),I;B$0,(G)(I*1);F	16(E),I;B$0,(G)(I*1);F	12(E),I
A	l0+8(FP),M
A	M,(G)(I*1)
A	l1+12(FP),I
A	I,(G)(H*1);A$21,(G)(J*1);a0:
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a3:N	Tbnd(SB);AB	E,E

TEXT ·Fn16205(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;T	a0;Q	G,G;U	a6;a0:B	32(E),H;S$12,J;A(J)(H*1),J;L	J,J;T	a1;Q	G,G;U	a6;a1:F	4(J),I;A(H)(I*1),I;L	I,I;T	a2;Q	G,G;U	a6;a2:F	4(I),M;A(H)(M*1),M;K	M,$1;d	a3;Q	G,G;U	a6;a3:L	G,G;T	a5;A	J,G;A(G)(H*1),G;K	G,I;T	a4;Q	G,G;U	a6;a4:F	44(I),G;A(G)(H*1),E
A E,r0+16(FP)
V
a5:S$24,G;A(G)(H*1),G;a6:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn16238(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),G;K	J,$8969035;T	a0;A$1,E;U	a5;a0:A	J,E;A$8969035,H;U	a3;a1:Q	E,E
A E,r0+16(FP)
V
a2:n	J;n	H;a3:A	J,I;O(I)(G*1),I;A	H,M;O(M)(G*1),M;K	M,I;T	a4;L	I,I;T	a2;A	E,J;A$1,E;U	a5;a4:A	E,J;Q	E,E;a5:L	E,E;T	a7;K	J,$8451051;T	a6;A$1,E;U	ac;a6:A	J,E;A$8451051,H;U	aa;a7:A$1,E;a8:
A E,r0+16(FP)
V
a9:n	J;n	H;aa:A	J,I;O(I)(G*1),I;A	H,M;O(M)(G*1),M;K	M,I;T	ab;L	I,I;T	a9;A	E,J;A$1,E;U	ac;ab:A	E,J;Q	E,E;ac:L	E,E;T	ae;K	J,$8489593;T	ad;A$1,E;U	ai;ad:A	J,E;A$8489593,H;U	ag;ae:A$1,E;U	a8;af:n	J;n	H;ag:A	J,I;O(I)(G*1),I;A	H,M;O(M)(G*1),M;K	M,I;T	ah;L	I,I;T	af;A	E,J;A$1,E;U	ai;ah:A	E,J;Q	E,E;ai:L	E,E;T	ak;K	J,$8719974;d	aj;A$8719974,E;U	an;aj:A$1,E;U	al;ak:A$1,E;U	a8;al:L	E,E;AY	CL;O	CL,E;U	a8;am:n	J;n	E;an:A	J,H;O(H)(G*1),H;A	E,I;O(I)(G*1),I;K	I,H;T	ao;L	H,H;T	am;A$1,E;U	al;ao:Q	E,E;U	al

TEXT ·Fn16310(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,J;A(J)(H*1),J;L	J,J;T	a1;Q	E,E
A E,r0+16(FP)
V
a0:A	I,J;a1:F	12(J),I;A(I)(H*1),I;L	I,I;d	a2;A	J,M;B(H)(M*1),M;A	G,P;B(H)(P*1),P;k	P,M;T	a0;A	J,E;U	a3;a2:A	J,E;Q	J,J;a3:A	E,I;B(H)(I*1),I;A	G,G;B(H)(G*1),G;k	G,I;Af	E,J;A	J,E
A E,r0+16(FP)
V

TEXT ·Fn16353(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;B	I,56a;A(I)(H*1),J;A$9135520,G;A$233,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H;B	56a,P;A$0,(H)(P*1)
A	l1+12(FP),Z
L	Z,Z;d	a2;F	8(Z),P;A(P)(H*1),J;A	Z,P;A(P)(H*1),G;A$9135520,M;A$237,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18841(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:B	32(H),G;B	56a,H;A	E,(G)(H*1);L	E,E;AY	CL;O	CL,E
A E,r0+16(FP)
V
a2:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn16410(SB),$56-8
D
B m+0(FP),E
q	AL,(E);B E,(j);N ·gcasmFwdFn16390(SB);C 8a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A$27899088,J;A$9,G;A$64,M;A$10554,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn37972(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$27899664,J;A$167,G;A$64,M;A$10554,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn37972(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$27910352,J;A$2,G;A$64,M;A$10554,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn37972(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:B	32(H),E;g	·_consts+744(SB),E;u$1,(E)
V

TEXT ·Fn16432(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);K	M,$33;AN	a1;B	32(E),H;F	240(J),I;A	M,(H)(I*1);L	M,M;d	a0;S$244,J;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);a0:
V
a1:
B	E,m+0(FP)
B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$9133944,J;A$1039,G;A$8448168,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$20,J;A$273,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn16449(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A(I)(M*1),J;L	J,J;T	a1;B	E,G;A$-1,E;U	a3;a1:A	J,M;A(I)(M*1),M;L	M,M;d	a2;B	E,G;A$-1,E;U	a3;a2:F	56(J),M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a5
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a4;a3:S$32,80(G)
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn16456(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,I;Q	E,E;U	a3;a1:A	J,I;A(M)(I*1),I;L	I,I;d	a2;B	E,I;Q	E,E;U	a3;a2:B	·_consts+752(SB),I;S	J,I;B	·_consts+760(SB),P;S	J,P;g	M,P;C(P),P;B	64(E),Z;A(M)(I*1),G;k	Z,P;AC	a6;B	56(E),I;v$4,P;B(I)(P*1),M;B	8(I)(P*1),H;B	Ty4(SB),I;k	M,I;T	a5
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a4;a3:S$32,80(I)
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	M,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn16469(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),E;L	J,J;d	a1;A	J,H;A(E)(H*1),H;L	H,H;T	a1;F	908(J),H;A(H)(E*1),H;A	G,G;A	H,(E)(G*1);L	H,H;T	a0;A	M,G;A$0,(E)(G*1)
V
a0:F	912(J),G;A(G)(E*1),G;A	M,H;A	G,(E)(H*1)
V
a1:A	G,G;A$0,(E)(G*1);A	M,G;A$0,(E)(G*1)
V

TEXT ·Fn16489(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);A	G,H;AF	M,H;L	H,H;T	a0;Q	E,E;U	a6;a0:
B	E,m+0(FP)
B	32(E),H;L	G,G;d	a2
A	J,l0+8(FP)
A	M,l2+16(FP)
F	20(J),P;A(P)(H*1),P;A	J,Z;A(Z)(H*1),M;F	672(J),Z;A(Z)(H*1),I;A	P,J;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn19834(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;T	a1;Q	E,E;U	a6;a1:B	32(H),I;B	H,E
A	l0+8(FP),J
A	l2+16(FP),M
B	I,H;a2:L	M,M;d	a5;F	20(J),I;A(H)(I*1),J;A	M,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn19835(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+24(FP)
V
a4:L	E,E;T	a5;Q	E,E;U	a6;a5:A$1,E;a6:
A E,r0+24(FP)
V

TEXT ·Fn165(SB),$40-12
D
B m+0(FP),E
B	32(E),G;B	·_consts+8(SB),H;A(G)(H*1),J;L	J,J;d	a0;B E,(j);A J,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),G;g	·_consts+8(SB),G;A(G),J;B E,(j);A J,8a;N ·gcasmFwdFn11459(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),G;B	·_consts+8(SB),H;A$0,(G)(H*1);a0:g	·_consts+16(SB),G;A(G),J;L	J,J;d	a1;B E,(j);A J,8a;N ·gcasmFwdFn378(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;g	·_consts+16(SB),G;A$0,(G);a1:Q	E,E
A E,r0+8(FP)
V
a2:Q	E,E
A E,r0+8(FP)
V

TEXT ·Fn16511(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;O(H)(I*1),I;AQ$5,I;AN	a4
B	E,m+0(FP)
F	12(J),I;A(I)(H*1),I;L	I,I;T	a0;A$1,I;U	a1;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,J;A$1,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn16545(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),I
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;A	E,I
B	m+0(FP),E
a1:F	16(J),P;A(P)(H*1),J;L	J,J;d	a2;A$1,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn16542(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3;A	E,I;a2:L	I,I;BD	CL;O	CL,G;U	a5;a3:Q	E,E
A E,r0+16(FP)
V
a4:A$-2,G;a5:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn16535(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	56(J),I;A(I)(H*1),P;L	P,P;T	a1
A	G,l1+12(FP)
A	I,68a;B E,(j);N ·gcasmFwdFn19435(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H;L	E,E;d	a0;F	24(E),I;A$10610,(H)(I*1);L	E,E;a0:A	68a,I;A	E,(H)(I*1);d	a6
A	l1+12(FP),G
A	E,P
B	m+0(FP),E
a1:F	16(P),I;A(I)(H*1),Z;A	Z,60a;K	Z,$10580;d	a2;A	P,R;A(H)(R*1),R;K	R,$2;As	a2;F	8(P),R;A$0,(H)(R*1);a2:A	P,64a;A	I,68a;A$10580,(H)(I*1);A	P,J;A$1,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn16379(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+16(FP)
V
a4:B	32(H),G;A	68a,H;A(H)(G*1),J;A	60a,I;K	J,I;d	a5;A	64a,J;A	J,M;A(M)(G*1),M;K	M,$2;As	a5;S$8,J;A$0,(G)(J*1);a5:A	I,(G)(H*1)
A E,r0+16(FP)
V
a6:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn16597(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,G;A(G)(H*1),G;A	G,I;A(I)(H*1),I;S$16,I;l(I)(H*1),I;A	J,J;A(J)(H*1),J;A	J,M;A(M)(H*1),M;S$16,M;l(M)(H*1),M;K	M,I;d	a0;BA	CL;Al	DL;O	DL,H;O	CL,E;f	H,E
A E,r0+16(FP)
V
a0:S$4,J;A(J)(H*1),J;S$4,G;A(G)(H*1),G;K	G,J;Al	CL;BA	DL;O	DL,H;O	CL,E;f	H,E
A E,r0+16(FP)
V

TEXT ·Fn16606(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	G,G;d	a5;B	32(E),H;F	12(G),I;A(H)(I*1),I;L	I,I;T	a0;Q	G,G;U	a3;a0:S$16,G;O(H)(G*1),G;K	G,$14;Ah	a1;F(J)(G*4),G;F	840(G),G;A	G,G;A(H)(G*1),G;U	a2;a1:Q	G,G;a2:L	G,G;d	a5;a3:L	M,M;T	a4;A$1,E;U	a6;a4:A	M,J;A	G,(H)(J*1);A$1,E
A E,r0+24(FP)
V
a5:Q	E,E;a6:
A E,r0+24(FP)
V

TEXT ·Fn16607(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),H;A	H,60a;F-16(H),I;F	4(J),P;g	32(E),P;A	I,80(E);A(P),M;S$-4,H;A	G,J;A	H,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn16385(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;T	a0;Q	E,E;U	a4;a0:B	32(H),I;A	60a,M;S$-4,M;A(I)(M*1),G;B	H,E
A	l0+8(FP),J
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn16608(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:L	E,E;T	a3;Q	E,E;U	a4;a3:B	32(H),G
A	l0+8(FP),J
S$740,J;A	E,(G)(J*1);A$1,E;a4:A	60a,G;A	G,80(H)
A E,r0+16(FP)
V

TEXT ·Fn1664(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	4(J),I;A(I)(H*1),I;K	I,$5;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
F	32(J),I;A(I)(H*1),I;F	8(J),M;A(M)(H*1),G;L	I,I;d	a2;A	G,40a;F	44(I),M;A(M)(H*1),M;L	M,M;d	a0;S$48,M;A(H)(M*1),M;L	M,M;d	a0;A	I,44a;A	M,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn15177(SB);C 16a,E
B	m+0(FP),H
B	32(H),I;L	E,E;T	a3;B	H,E;A	40a,G
A	l0+8(FP),J
B	I,H;A	44a,I;a0:F	40(I),M;A(M)(H*1),M;K	M,$1;d	a2;S$48,I;A(I)(H*1),I;L	I,I;d	a2;S$48,I;A(I)(H*1),H;L	H,H;d	a2;A	H,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn15177(SB);C 16a,E;L	E,E;d	a1
B	m+0(FP),G
B	32(G),I;U	a3;a1:
B	m+0(FP),E
A	40a,G;a2:A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn15111(SB);C 16a,E
B	m+0(FP),G
B	32(G),I;a3:
A	l0+8(FP),G
F	16(G),H;A	E,(I)(H*1);F	12(G),H;A	E,(I)(H*1);L	E,E;T	a4;F	40(G),H;A$0,(I)(H*1);U	a6;a4:F	40(E),H;A(H)(I*1),H;F	40(G),J;A	H,(I)(J*1);U	a6;a5:A	J,G;B	H,I;a6:S$12,G;A(I)(G*1),E
A E,r0+16(FP)
V

TEXT ·Fn16661(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
q	AL,(E);K	I,$16385;AZ	a0
A	J,l0+8(FP)
B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$9135660,J;A$617,G;A$8581059,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
A$80,G;A$786691,M;Q	I,I;A	I,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;A$-1,E
A E,r0+32(FP)
V
a0:B	32(E),H;F	52(J),Z;A$1,(H)(Z*1);B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn16662(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+32(FP)
V
a2:
A E,r0+32(FP)
V

TEXT ·Fn16677(SB),$48-32
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
A	80(E),W;A	96(E),Y;A	W,c;f	Y,W;K	W,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),W;F-32(c),Y;A	Y,80(E);F	944(Z),Y;A(Y)(W*1),Y;L	Y,Y;d	a1;F	32(Z),c;F	948(Z),X;B	64(E),H;C	Y,Y;A(c)(W*1),Z;A(X)(W*1),R;k	H,Y;AC	a4;B	56(E),W;v$4,Y;B(W)(Y*1),c;B	8(W)(Y*1),H;B	Ty9(SB),W;k	c,W;T	a3
B	E,m+0(FP)
B(H),W;N	W
B	m+0(FP),W
K	40(W),$0;d	a2
V
a1:B	E,W;a2:S$32,80(W)
V
a3:B	c,E;B	W,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn1674(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	96(E),Z;A	P,R;f	Z,P;K	P,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),P;F-32(R),Z;A	Z,80(E);F	52(J),Z;A(Z)(P*1),Z;S$8,Z;g	Z,P;C(P),P;B	64(E),Z;k	Z,P;AC	a6;B	56(E),Z;v$4,P;B(Z)(P*1),R;B	8(Z)(P*1),H;B	Ty7(SB),P;k	R,P;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,l3+20(FP)
B(H),I;w$-24;N	I;w$24
B	m+0(FP),I
K	40(I),$0;T	a2;B	32(I),H;L	E,E;T	a1
A	l3+20(FP),E
S$8,E;A$1,(H)(E*1);U	a4;a1:
A	l0+8(FP),P
A	P,P;A(P)(H*1),M;A	E,J
A	l3+20(FP),G
B	I,E;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn1735(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
V
a3:B	H,I;a4:S$32,80(I)
V
a5:B	R,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn1684(SB),$104-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	20(G),W;F	16(G),Y;A	Y,92a;A(Y)(H*1),c;A(W)(H*1),W;L	c,c;T	a0;F	12(W),X;A(X)(H*1),c;a0:
B	E,m+0(FP)
A	G,l1+12(FP)
F	24(J),Y;A(Y)(H*1),M;F	16(J),Y;A(Y)(H*1),I;F	20(J),Y;A(Y)(H*1),P;F	8(G),Y;A	Y,88a;B(Y)(H*1),R;A	W,J;A	G,Z;A	c,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;B R,32a;N ·gcasmFwdFn1772(SB);C 40a,E
B	m+0(FP),H
K	40(H),$0;d	a1
V
a1:B	32(H),G;A	92a,H;A	E,(G)(H*1)
A	l1+12(FP),E
A	E,E;B(E)(G*1),E;INCQ	E;A	88a,H;B	E,(G)(H*1)
V

TEXT ·Fn16915(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
F	168(J),G;g	32(E),G;A(G),H;K	H,$3;d	a0;K	H,$7;T	a1;a0:A$7,(G);A$1,E
A E,r0+16(FP)
V
a1:
B	E,m+0(FP)
A	J,l0+8(FP)
B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$9121391,J;A$4533,G;A$9142970,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
A$80,G;A$786689,M;Q	I,I;A	I,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn16941(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);K	M,G;d	a1;B	32(E),H;S$12,J;A(J)(H*1),J;S$116,J;A(J)(H*1),J;S$40,J;O(H)(J*1),H;AQ$3,H;AN	a0;K	G,$256;A$65280,H;Af	H,G;K	M,$256;Af	H,M;K	M,G;A$1,G;A$-1,H;AM	H,G;U	a2;a0:K	M,G;A$1,E;A$-1,G;Ac	G,E
A E,r0+24(FP)
V
a1:Q	G,G;a2:A	G,E
A E,r0+24(FP)
V

TEXT ·Fn16947(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	2612(J),I;A	I,76a;g	I,H;C(H),H;A	G,J;B	H,G;A$1,M;B E,(j);A J,8a;B G,16a;A M,24a;N ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;T	a2;B	H,E;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9133899,J;A$690,G;A$8895609,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$80,G;A$786691,M;Q	I,I;A	I,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;A	76a,H;A$-1,(G)(H*1);A$1,E
A E,r0+16(FP)
V

TEXT ·Fn170(SB),$128-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),M
C l3+24(FP),I
q	AL,(E);B E,(j);N ·gcasmFwdFn368(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a2;A	E,60a
A	l3+24(FP),H
L	H,H;d	a0;B	G,E;B E,(j);N ·gcasmFwdFn166(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H;A	60a,J;F	216(J),I;A$3,(H)(I*1);F	64(J),I;A	E,(H)(I*1);B	G,E
B	l2+16(FP),G
B E,(j);A J,8a;B G,16a;N ·gcasmFwdFn391(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;U	a1;a0:B	32(G),G;B	G,112a;F	212(E),H;A$0,(G)(H*1);F	204(E),H;B$4294967297,I;B	I,(G)(H*1);F	176(E),H
B	l2+16(FP),I
B	I,(G)(H*1);F	68(E),H;A$0,(G)(H*1);F	56(E),H;A$0,(G)(H*1);B	I,E;A$86400,J;B E,(j);B J,8a;N ·gcasmH139(SB);B 16a,E;Ar$86400,E,G
B	l2+16(FP),H
BF	G,H;B	H,G;Av$63,H;B	H,I;t$86400,H;g	H,G;A	60a,H;F	40(H),M;F	24(H),P;F	32(H),Z;A	Z,76a;AP(I)(E*1),Z;B	Z,96a;AP(I)(E*1),Z;AP	719468(Z),Z;B	Z,88a;F	8(H),Z;A	Z,72a;F	16(H),Z;A	Z,68a;A	H,H;B	H,104a;AP(I)(E*1),H;AP	573372(H),H;B	H,80a;A	G,H;A$2290649225,I;y	H,I;z$37,I;BB$60,I,I;B	G,Z;f	I,G;A$2443359173,I;y	H,I;z$43,I;A$4294963696,H;y	I,H;AP(H)(Z*1),E;B	112a,H;B	G,(H)(M*1);B	I,(H)(P*1);A$60,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;C	E,G;A	76a,H;B	112a,I;B	G,(I)(H*1);B	96a,G;k	G,$-719468;B	88a,E;B	80a,G;Az	G,E;A$146097,J;B E,(j);B J,8a;N ·gcasmH139(SB);B 16a,E;Ar$-146097,E,G;B	96a,H;AP(G)(H*1),I;AP(G)(H*1),G;AP	719468(G),G;Ar$400,E,H;z$1,G;B$-1896998432287073591,E;B	H,J;Au	G;B	H,M;z$14,H;g	I,H;z$16,M;B$-5508753709683126372,E;B	H,P;Au	G;z$9,H;AP(M)(H*1),G;BF	G,P;AP	719468(P),G;B	G,H;z$1,G;B$-5508753709683126372,E;B	H,M;Au	G;z$9,H;BF	H,I;B$-1886116407755727304,E;Au	G;z$14,H;AP(I)(H*1),G;B$7429236654343298871,E;Au	M;g	H,M;RCRQ$1,M;z$8,M;Ar$-365,M,H;g	H,G;AP(G)(G*4),H;AP	3597342(H),H;AP(J)(M*1),I;B$-3014173868253194708,E;B	H,J;Au	H;z$7,H;Ar$153,H,M;g$2,M;B$-3689348814741910323,E;B	H,P;Au	M;z$2,H;BF	H,G;g$719469,G;k	J,$1530;B$-9,H;A$3,M;Ad	M,H;g	P,H;A	72a,M;B	112a,P;B	H,(P)(M*1);A	68a,M;B	G,(P)(M*1);k	H,$3;BJ	CL;O	CL,G;g	I,G;B	104a,H;B	G,(P)(H*1)
B	m+0(FP),E
a1:
A	l0+8(FP),J
A	l1+12(FP),G
A	60a,M
A	l3+24(FP),I
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn169(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;A	E,64a;B	H,E;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn369(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+32(FP)
V
a3:A	64a,E
A E,r0+32(FP)
V

TEXT ·Fn17052(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1
B	E,m+0(FP)
B	32(E),H;F	12(J),I;A(I)(H*1),I;AQ$4,I;AZ	a0
A	J,l0+8(FP)
A	I,52a;F	8(J),I;A(I)(H*1),J;A$9134288,G;A$367,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
A	52a,I;a0:AQ$7,I;AZ	a1;A$9134288,G;A$369,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;a1:
V
a2:
V

TEXT ·Fn17076(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	G,G;AD	a0;Q	H,H;U	a4;a0:L	J,J;T	a1;Q	H,H;U	a4;a1:B	32(E),H;A	G,I;r$3,I;A	J,M;A(H)(M*1),M;K	M,I;AW	a2;Q	H,H;U	a4;a2:S$8,J;A(H)(J*1),J;L	J,J;T	a3;Q	H,H;U	a4;a3:S	I,J;A	J,J;O(H)(J*1),H;t$7,G;A$128,J;r	G,J;L	J,H;AY	DL;O	DL,H;a4:A	H,E
A E,r0+16(FP)
V

TEXT ·Fn17143(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),E;L	J,J;d	a0;A	I,H;A(E)(H*1),H;A	J,J;A	H,(E)(J*1);a0:L	G,G;d	a1;F	4(I),H;A(H)(E*1),H;L	H,H;d	a2;A	H,J;A(E)(J*1),J;A	G,G;A	J,(E)(G*1);L	M,M;d	a1;F	4(H),G;A(G)(E*1),G;A	M,H;A	G,(E)(H*1);a1:
V
a2:A	G,G;A$-1,(E)(G*1)
V

TEXT ·Fn17226(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);A$56,J;A$9129035,G;A$39,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a0;A	E,60a;B	H,E
A	l1+12(FP),J
A$9129035,G;A$42,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18840(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),I;A	60a,J;F	4(J),P;A	E,(I)(P*1);L	E,E;T	a3;A	J,E;a0:A	E,J;A$9129035,G;A$43,M;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V
a3:A	J,G
A	l0+8(FP),H
A	H,(I)(G*1);A	J,E
A E,r0+16(FP)
V

TEXT ·Fn17257(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a3;B	32(E),G;F	24(J),H;A(H)(G*1),H;L	H,H;d	a2;F	20(J),H;A(H)(G*1),I;L	I,I;d	a0;F	40(J),I;A(G)(I*1),M;L	M,M;d	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,44a;A	I,40a;A	M,J;B E,(j);A J,8a;N ·gcasmFwdFn37923(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),G
A	l0+8(FP),H
S$28,H;A$0,(G)(H*1);A	40a,H;A$0,(G)(H*1);A	44a,H;a0:A$0,(G)(H*1);U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:A$1,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn17276(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a3
B	E,m+0(FP)
B	32(E),H;F	24(J),I;A(I)(H*1),I;L	I,I;d	a1;F	20(J),I;A(I)(H*1),P;L	P,P;d	a0;F	36(J),P;A(P)(H*1),P;L	P,P;As	a0
A	J,l0+8(FP)
A	I,52a;A	P,J;B E,(j);A J,8a;N ·gcasmFwdFn14042(SB);C 16a,E
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),J
A	52a,I;a0:F	28(J),P;A$0,(H)(P*1);A$0,(H)(I*1);a1:F	40(J),I;A	I,52a;A(I)(H*1),J;A$9128018,G;A$101,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;A	52a,H;A$0,(G)(H*1);A$1,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn17514(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	8(J),I;A(H)(I*1),I;L	I,I;T	a1;S$4,J;A(J)(H*1),J;L	G,G;d	a0;S$8,J;A(J)(H*1),J;A	G,G;A	J,(H)(G*1);a0:A$1,E
A E,r0+16(FP)
V
a1:
B	E,m+0(FP)
B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$9120591,J;A$477,G;A$8576975,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$46,J;A$124,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn17567(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),Z;A	J,R;A(R)(Z*1),R;S$20,R;A(R)(Z*1),Z;L	Z,Z;d	a2;B	64(E),R;C	Z,Z;k	R,Z;AC	a4;B	56(E),R;v$4,Z;B(R)(Z*1),W;B	8(R)(Z*1),H;B	Ty10(SB),Z;k	W,Z;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,l3+20(FP)
B(H),Z;A	I,P;A	M,I;A$16384,M;N	Z
B	m+0(FP),Z
K	40(Z),$0;T	a1;L	E,E;Aa	a0;B	32(Z),G
A	l0+8(FP),H
F	12(H),J
A	l3+20(FP),I
S	I,(G)(J*1);S$16,H;S	E,(G)(H*1);a0:
A E,r0+24(FP)
V
a1:Q	E,E
A E,r0+24(FP)
V
a2:A$-1,E
A E,r0+24(FP)
V
a3:B	W,E;B	Z,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);AB	E,E

TEXT ·Fn17568(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),H;F-16(H),I;B	32(E),M;A	I,80(E);L	J,J;T	a0;Q	G,G;U	a3;a0:L	G,G;T	a1;Q	G,G;U	a3;a1:F-12(H),I;A	G,(M)(I*1);F-8(H),I;A$0,(M)(I*1);F	8(J),I;A(M)(I*1),J;L	J,J;T	a2;Q	G,G;U	a3;a2:
B	E,m+0(FP)
A	H,44a;F-12(H),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn18716(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a4;A	E,G;B	H,E;A	44a,H;a3:A	H,80(E);A	G,E
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn17595(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;g	·_consts+768(SB),I;C(I),I;B	64(E),M;k	M,I;AC	a4;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A$27910572,J;w$-24;N	G;w$24
B	m+0(FP),G
K	40(G),$0;T	a0;L	E,E;T	a2;B	G,E;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9134044,J;A$191,G;A$8429306,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$14,J;A$524302,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(G),G;F	24(E),H
A	l0+8(FP),J
A	J,(G)(H*1)
A E,r0+16(FP)
V
a3:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);AB	E,E

TEXT ·Fn1760(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	24(J),H;A	H,60a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;At	G;r$30,G;t$1,G;f	G,H;AH$4,H;F	128(H),J;B E,(j);A J,8a;N ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;A	E,56a;B	32(G),H;B	H,64a;A	E,J;A$80,M;B	G,E;Q	G,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	56a,J;F	72(J),H;B	64a,I;A$27974576,(I)(H*1);S$80,J;A	J,52a
B	m+0(FP),E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	56a,H;F	104(H),J;A$0,(G)(J*1);A	60a,J;A(J)(G*1),J;L	J,J;d	a4
A	l0+8(FP),I
F	19(I),M;O(M)(G*1),M;AQ$1,M;AN	a0;F	216(I),M;A(M)(G*1),M;L	M,M;T	a1;a0:F	32(I),M;U	a2;a1:B	·_consts(SB),P;A(P)(G*1),P;S	M,P;A	P,P;A(P)(G*1),M;a2:A	M,M;A(M)(G*1),M;A	J,P;AH$4,J;A	I,I;O(I)(G*1),I;S$112,H;S	M,J;K	I,$1;T	ab;A	P,I;t$3,P;L	P,P;T	a9;U	a5;a3:Q	E,E
A E,r0+16(FP)
V
a4:A	52a,E
A E,r0+16(FP)
V
a5:AK	I;t$268435455,I;K	I,$3;AN	a7;U	a4;a6:S$64,H;A	I,M;a7:F	8(M),I;B(I)(G*1),I;F	8(H),P;B	I,(G)(P*1);A	M,I;B(I)(G*1),I;A	H,P;B	I,(G)(P*1);F	24(M),I;A	I,I;B(I)(G*1),I;F	24(H),P;A	P,P;B	I,(G)(P*1);F	16(M),I;A	I,I;B(I)(G*1),I;F	16(H),P;A	P,P;B	I,(G)(P*1);F	40(M),I;A	I,I;B(I)(G*1),I;F	40(H),P;A	P,P;B	I,(G)(P*1);F	32(M),I;A	I,I;B(I)(G*1),I;F	32(H),P;A	P,P;B	I,(G)(P*1);F	48(M),I;A	I,I;B(I)(G*1),I;F	48(H),P;A	P,P;B	I,(G)(P*1);F	56(M),I;A	I,I;B(I)(G*1),I;F	56(H),P;A	P,P;B	I,(G)(P*1);F	64(M),I;K	I,J;T	a6;U	a4;a8:AK	P;a9:F	8(M),Z;B(Z)(G*1),Z;F	8(H),R;B	Z,(G)(R*1);A	M,Z;B(Z)(G*1),Z;A	H,R;B	Z,(G)(R*1);S$16,H;S$16,M;K	P,$1;T	a8;U	a5;aa:S$16,H;A	I,M;ab:F	4(M),I;A	I,I;A(I)(G*1),I;A	M,P;A(P)(G*1),P;F	8(M),Z;A	Z,Z;A(Z)(G*1),Z;F	8(H),R;A	R,R;A	Z,(G)(R*1);F	4(H),R;A	R,R;A	I,(G)(R*1);A	H,I;A	P,(G)(I*1);L$65280,Z;d	ac;A	P,I;n(G)(I*1);ac:F	12(M),I;A	I,I;A(I)(G*1),I;F	12(H),P;A	P,P;A	I,(G)(P*1);F	16(M),I;K	I,J;T	aa;U	a4

TEXT ·Fn17608(SB),$56-8
D
B m+0(FP),E
q	AL,(E);B E,(j);N ·gcasmFwdFn19023(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;B	·_consts+776(SB),J;A	E,(H)(J*1);L	E,E;d	a0;A$1,E;U	a3;a0:B	G,E;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$9132328,J;A$68,G;A$8809563,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$14,J;A$524303,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
V
a2:B	32(H),H;Q	E,E;a3:g	·_consts+784(SB),H;A	E,(H)
V

TEXT ·Fn17664(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;L	G,G;d	a0
A	M,l2+16(FP)
F	40(J),I;A(I)(H*1),H;A	G,J;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a7;B	32(H),I;B	H,E
A	l0+8(FP),J
A	l2+16(FP),M
B	I,H
A	l3+20(FP),I
a0:L	M,M;d	a1;F	68(J),I;A(H)(I*1),G;A	M,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a6;B	32(H),I;B	H,E
A	l0+8(FP),J
B	I,H
A	l3+20(FP),I
a1:L	I,I;d	a4;F	72(J),M;A(H)(M*1),G;A	I,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+32(FP)
V
a3:L	E,E;d	a5;a4:A$1,E
A E,r0+32(FP)
V
a5:Q	E,E
A E,r0+32(FP)
V
a6:Q	E,E
A E,r0+32(FP)
V
a7:Q	E,E
A E,r0+32(FP)
V

TEXT ·Fn17684(SB),$88-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
F	40(J),G;g	32(E),G;A(G),G;A	G,72a;A	P,J;B E,(j);A J,8a;N ·gcasmFwdFn17286(SB)
B	m+0(FP),E
K	40(E),$0;T	a6
A	l4+24(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn17288(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a6;L	E,E;T	a0;B	32(G),G;Q	H,H;U	a2;a0:A	E,76a;A	E,J;A	72a,M
A	l4+24(FP),I
B	G,E
A	l3+20(FP),G
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17658(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a6;L	E,E;T	a1;B	32(H),G;Q	H,H;U	a2;a1:B	H,E
A	l1+12(FP),J
A	l2+16(FP),G
A	76a,M;A	72a,I
A	l4+24(FP),P
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn17657(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a6;B	32(H),G;L	E,E;AY	DL;O	DL,H;a2:
A	l4+24(FP),J
L	J,J;d	a7;F	36(J),I;A(G)(I*1),M;L	M,M;T	a5;F	24(J),I;A(G)(I*1),M;F-1(M),P;A	P,(G)(I*1);F	32(J),I;A(G)(I*1),P;F	20(J),Z;A(G)(Z*1),Z;F(Z)(M*4),M;F-4(M),M;A	M,M;A(G)(M*1),M;K	M,P;AN	a8;F	12(J),Z;A(G)(Z*1),R;A	P,W;f	M,P;A	R,Y;f	P,R;A	R,(G)(Z*1);F-1(Y),Z;t$15,Z;AQ$0,P;AN	a4;AK	P;L	Z,Z;d	a3;AK	Z;U	a4;a3:F	4(J),R;A(G)(R*1),Y;S$320,Y;A(G)(Y*1),Y;A	Y,(G)(R*1);A$15,Z;a4:F	1(M),R;K	W,R;T	aa;U	a8;a5:F-1(M),J;A	J,(G)(I*1);U	a7;a6:Q	E,E
A E,r0+32(FP)
V
a7:A	H,E
A E,r0+32(FP)
V
a8:S$40,J;A$0,(G)(J*1);A	M,(G)(I*1);U	a7;a9:S$-2,P;aa:L	Z,Z;T	ab;F	4(J),Z;A(G)(Z*1),R;S$320,R;A(G)(R*1),R;A	R,(G)(Z*1);A$15,Z;U	ac;ab:AK	Z;ac:L	Z,Z;d	ad;AK	Z;U	ae;ad:F	4(J),R;A(G)(R*1),W;S$320,W;A(G)(W*1),W;A	W,(G)(R*1);A$15,Z;ae:K	P,$2;T	a9;U	a8

TEXT ·Fn17730(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	8(J),M;A(I)(M*1),M;A(I)(M*1),M;S$168,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a4;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a2;K	E,$1;T	a1;B	32(G),H
A	l0+8(FP),J
S$52,J;n(H)(J*1);a1:S$32,80(G)
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V
a3:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn17756(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;B	32(E),P;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:F-32(Z),I;A	I,80(E);L	J,J;d	a3
B	E,m+0(FP)
A	J,I;A(I)(P*1),I;S$48,I;A(I)(P*1),I;L	I,I;d	a1;B	64(E),M;C	I,I;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5
A	J,l0+8(FP)
B(H),G;w$-24;N	G;w$24
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:A$9134136,G;A$780,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a2:
V
a3:B	E,H;a4:S$32,80(H)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn17784(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A(G)(H*1),H;S$4,H;A(H)(G*1),H;K	H,$407;d	a0;Q	G,G;U	a4;a0:F	44(J),H;A(H)(G*1),H;L	H,H;T	a1;Q	G,G;U	a4;a1:F	48(J),H;A(H)(G*1),H;L	H,H;T	a2;Q	G,G;U	a4;a2:F	52(J),H;A(H)(G*1),H;L	H,H;d	a5;F	56(J),H;A(H)(G*1),H;L	H,H;T	a3;Q	G,G;U	a4;a3:F	60(J),H;A(H)(G*1),G;L	G,G;A$683,G;A$0,H;s	H,G;a4:A	G,E
A E,r0+16(FP)
V
a5:A$682,E
A E,r0+16(FP)
V

TEXT ·Fn17808(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),R;A	P,W;A(W)(R*1),W;S$52,W;A(W)(R*1),R;L	R,R;d	a0;B	64(E),W;C	R,R;k	W,R;AC	a4;B	56(E),W;v$4,R;B(W)(R*1),Y;B	8(W)(R*1),H;B	Ty11(SB),R;k	Y,R;T	a3;B(H),R;A	P,Z;A	I,P;A	M,I;A	G,M;A	J,G;Q	J,J;w$-24;N	R;w$24
B	m+0(FP),R
K	40(R),$0;T	a1
A E,r0+32(FP)
V
a0:B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$9130372,J;A$47,G;A$8410925,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$16,J;A$152,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+32(FP)
V
a2:A$-1,E
A E,r0+32(FP)
V
a3:B	Y,E;B	R,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);AB	E,E

TEXT ·Fn17827(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	40(J),I;A(I)(H*1),J;F	40(G),I;A(I)(H*1),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a5;a0:B	32(H),I
A	l0+8(FP),M
S$68,M;A(M)(I*1),J
A	l1+12(FP),M
S$68,M;A(M)(I*1),G;B	H,E;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a5;a1:B	32(H),I
A	l0+8(FP),M
S$72,M;A(M)(I*1),J
A	l1+12(FP),M
S$72,M;A(M)(I*1),G;B	H,E;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17312(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:L	E,E;T	a4;Q	E,E;U	a5;a4:B	32(H),G
A	l1+12(FP),H
S$76,H;A(H)(G*1),H
A	l0+8(FP),J
S$76,J;A	H,(G)(J*1);A$1,E;a5:
A E,r0+16(FP)
V

TEXT ·Fn17851(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	40(J),I;A	I,52a;A(I)(H*1),I;S$8,I;A(I)(H*1),J;A$9130532,G;A$79,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H;A	52a,I;A(I)(H*1),J;A$9130532,G;A$80,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:B	32(H),G
A	l0+8(FP),H
F	28(H),J;A$0,(G)(J*1);S$20,H;A$0,(G)(H*1);A	52a,H;A$0,(G)(H*1);A$1,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn17855(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17250(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;d	a3;A	E,60a;B	H,E;A$8,J;A$9125165,G;A$25,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;T	a2;B	H,E;Q	J,J;A$9125165,G;A$28,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;F	4(E),H;A	60a,J;A	J,(G)(H*1);A	E,H;A$1,(G)(H*1)
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn17856(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17258(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;d	a3;A	E,60a;B	H,E;A$8,J;A$9125165,G;A$25,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;T	a2;B	H,E;Q	J,J;A$9125165,G;A$28,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;F	4(E),H;A	60a,J;A	J,(G)(H*1);A	E,H;A$1,(G)(H*1)
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn17907(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a2
A	J,l0+8(FP)
B	32(E),H;F	12(J),I;A(I)(H*1),I;L	I,I;d	a0;F	24(I),M;A$11276,(H)(M*1);a0:
B	E,m+0(FP)
A	I,J;A$11281,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn19451(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),I
S$4,I;A(I)(H*1),J;A$9118660,G;A$210,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),I
S$16,I;A(I)(H*1),J;A$9118660,G;A$211,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
A$9118660,G;A$212,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
V
a2:
V

TEXT ·Fn17913(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);B E,(j);N ·gcasmFwdFn17910(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a4;L	E,E;d	a0;B	32(G),H;B	·_consts+792(SB),I;A(H)(I*1),I;A(I)(H*1),I;K	I,$1;T	a1
A	l0+8(FP),I
A	I,M;A(M)(H*1),M;L	M,M;T	a3;U	a1;a0:
V
a1:
V
a2:B	E,G;a3:A	I,44a;g	·_consts+800(SB),H;A(H),J;B	G,E;A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn18714(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),H;A	44a,I;S$8,I;A	I,M;A(M)(H*1),M;L	M,M;T	a2;U	a1;a4:
V

TEXT ·Fn17952(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),H;F	16(J),I;A(I)(H*1),P;F-1(P),Z;A	Z,(H)(I*1);K	P,$1;AW	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	4(J),I;A(I)(H*1),J;A$9124327,G;A$454,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
S$12,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$9124327,G;A$457,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn17968(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;T	a0;Q	E,E;U	a4;a0:B	32(E),G;F	40(J),H;A(H)(G*1),I;L	I,I;T	a1;Q	E,E;U	a4;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,52a;A	I,48a;F	20(I),H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18030(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A	48a,J;A$8512,G;A$9133106,M;A$102,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:B	32(H),G;A	52a,H;A$0,(G)(H*1)
A	l0+8(FP),H
S$20,H;A$0,(G)(H*1);A$1,E;a4:
A E,r0+16(FP)
V

TEXT ·Fn17971(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),G;A	G,56a;S$-16,G;F	40(J),H;g	32(E),H;A	G,80(E);A(H),J;A	J,60a;B E,(j);A J,8a;N ·gcasmFwdFn18084(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1
A	l2+16(FP),H
K	E,H;Aa	a0;B	G,H;A	56a,J;Q	G,G;U	a3;a0:A	56a,M;S$-4,M;B	G,E;A	60a,J
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17994(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:B	32(H),G;A	56a,J;F-4(J),I;A(G)(I*1),G;L	E,E;A$-1,I;BE	I,G;a3:A	J,80(H);A	G,E
A E,r0+24(FP)
V

TEXT ·Fn18004(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a9;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,I;Q	E,E;U	a5;a1:F	96(J),I;A(I)(M*1),I;L	I,I;T	a2;B	E,I;Q	E,E;U	a5;a2:F	36(J),P;A(P)(M*1),P;L	P,P;T	a3;Q	M,M;U	a4;a3:S$108,P;A(P)(M*1),M;a4:B	64(E),P;C	I,I;k	P,I;AC	a8;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty4(SB),J;k	Z,J;T	a7
B	E,m+0(FP)
B(H),I;Q	J,J;A	M,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a6;a5:S$32,80(I)
A E,r0+16(FP)
V
a6:Q	E,E
A E,r0+16(FP)
V
a7:B	Z,E;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:AB	E,E;U	a9

TEXT ·Fn18006(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a9;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,I;Q	E,E;U	a5;a1:F	100(J),I;A(I)(M*1),I;L	I,I;T	a2;B	E,I;Q	E,E;U	a5;a2:F	36(J),P;A(P)(M*1),P;L	P,P;T	a3;Q	M,M;U	a4;a3:S$108,P;A(P)(M*1),M;a4:B	64(E),P;C	I,I;k	P,I;AC	a8;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty4(SB),J;k	Z,J;T	a7
B	E,m+0(FP)
B(H),I;Q	J,J;A	M,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a6;a5:S$32,80(I)
A E,r0+16(FP)
V
a6:Q	E,E
A E,r0+16(FP)
V
a7:B	Z,E;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:AB	E,E;U	a9

TEXT ·Fn18047(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,P;A(P)(H*1),P;F	17(P),Z;O(H)(Z*1),Z;AQ$1,Z;AZ	a3
A	G,l1+12(FP)
F	36(P),I;A(I)(H*1),I;L	I,I;T	a0;Q	H,H;U	a1;a0:S$40,I;A(I)(H*1),H;a1:A	H,60a;B E,(j);A J,8a;N ·gcasmFwdFn18078(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4;L	E,E;Aa	a2;A	60a,J;A	E,M;Q	I,I;B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn19278(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a4;L	E,E;BD	CL;O	CL,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V
a3:Q	M,M;A	G,I;A$6,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18045(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a5;a4:Q	E,E
A E,r0+16(FP)
V
a5:
A E,r0+16(FP)
V

TEXT ·Fn18072(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;d	a4
B	E,m+0(FP)
B	32(E),H;F	36(J),P;A(P)(H*1),P;L	P,P;T	a1;F	28(J),P;A(P)(H*1),P;L	P,P;T	a0
A	G,l1+12(FP)
A	J,G;A(G)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn19057(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2
A	l1+12(FP),G
A	E,P
B	m+0(FP),E
a0:Q	J,J;A	P,M;A	G,I;A	J,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18058(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2
A E,r0+16(FP)
V
a1:F	24(J),Z;A(Z)(H*1),H;A	P,J;Q	M,M;A	G,I;A	H,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18058(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn18170(SB),$120-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	J,I;A(I)(H*1),J;L	J,J;d	a3;F	4(J),I;A	I,100a;A(I)(H*1),M;F	16(J),P;A	P,96a;O(P)(H*1),Z;F-1(M),R;AQ$2,Z;AN	a1;F	8(J),Z;A(Z)(H*1),Z;L	Z,Z;Aa	a0
A	G,l1+12(FP)
B	H,104a;A	M,64a;A	J,W;A(H)(W*1),W;Q	Y,Y;Q	c,c;U	ap;a0:Q	Z,Z;U	an;a1:L	M,M;T	a2;Q	M,M;U	a4;a2:A	J,Z;A(H)(Z*1),Z;F(Z)(M*4),M;F-4(M),M;A	M,M;A(M)(H*1),M;A	M,Z;r$16,M;AH$5,R;L	M,M;A$0,W;A$16,Y;s	Y,W;A	Z,c;s	M,Z;A	Z,M;r$8,Z;L	Z,Z;A$0,X;A$8,Y;s	Y,X;s	Z,M;A	M,Z;r$4,M;L	M,M;A$0,Y;A$4,P;s	P,Y;s	M,Z;A	Z,M;r$2,Z;L	Z,Z;A$0,P;A$2,I;s	I,P;s	Z,M;L	c,c;AY	R9B;O	R9B,Z;AF	Z,R;AF	W,R;AF	X,R;AF	Y,R;AF	P,R;K	M,$1;BA	DIB;O	DIB,M;S	R,M;A	100a,I;A	96a,P;U	a4;a3:A$-1,E
A E,r0+24(FP)
V
a4:t$7,M;A	M,72a;L	G,G;d	ad;L	M,M;T	a5;A	G,Z;u$0,(H)(Z*1);n	G;a5:
B	E,m+0(FP)
A	J,68a;A	G,92a;B E,(j);A J,8a;N ·gcasmFwdFn17304(SB);C 16a,E;A	E,88a
B	m+0(FP),G
B	32(G),G;B	G,104a;S$7,E;A$8,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;A	68a,G;F	8(G),H;B	104a,I;A(H)(I*1),H;L	H,H;T	a8;A	88a,H;S$14,H;K	H,$15;AN	a6;A	G,J;A	100a,M;U	ac;a6:L	E,E;T	a7;A	G,J;A	100a,M;U	ac;a7:A	92a,J;Q	G,G;A	E,M
B	m+0(FP),E
B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	68a,J;B	104a,I;A	100a,M;U	ac;a8:A	88a,M;S$14,M;K	M,$15;AN	a9;A	G,J;A	100a,M;U	ac;a9:A	100a,M;A(M)(I*1),P;AH$2,P;AO	P;A	92a,Z;Q	J,J;Q	R,R;U	ab;aa:A	H,W;AH$2,W;A	X,Y;f	W,X;F	1(X),W;r$31,W;O	R10B,X;S	Y,W;AK	E;F	1(c),Y;K	X,P;Al	R13B;O	R13B,R;A	J,G;A	W,J;A	Y,P;ab:A	G,W;A	J,Y;t$-4,J;S(I)(W*1),J;A	J,W;A(W)(I*1),W;A	P,c;AT$31,P;A	Y,X;AH$3,Y;C	Y,Y;A	G,J;B	Y,G;r	G,W;t	P,W;O	R11B,P;S	P,R;F(Z)(E*1),W;F-1(W),W;A	W,W;u	R10B,(I)(W*1);K	E,$1;T	aa;ac:A	M,I;A	72a,M;A	96a,P;B	104a,H;ad:A(H)(I*1),G;O(H)(P*1),I;F-1(G),P;AQ$2,I;AN	af;F	8(J),I;A(H)(I*1),I;L	I,I;Aa	ae;A	G,84a;A	J,Z;A(H)(Z*1),Z;Q	E,E;Q	J,J;U	ak;ae:Q	E,E;U	ai;af:L	G,G;T	ag;Q	G,G;U	ah;ag:A	J,I;A(H)(I*1),I;F(I)(G*4),G;F-4(G),G;A	G,G;A(G)(H*1),G;A	G,H;r$16,G;AH$5,P;L	G,G;A$0,I;A$16,Z;s	Z,I;A	H,Z;s	G,H;A	H,G;r$8,H;L	H,H;A$0,R;A$8,J;s	J,R;s	H,G;A	G,H;r$4,G;L	G,G;A$0,W;A$4,Y;s	Y,W;s	G,H;A	H,G;r$2,H;L	H,H;A$0,Y;A$2,c;s	c,Y;s	H,G;L	Z,Z;AY	DL;O	DL,H;AF	H,P;AF	I,P;AF	R,P;AF	W,P;AF	Y,P;K	G,$1;BA	CL;O	CL,G;S	P,G;ah:F	7(G),E;A$8,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;A	72a,G;L	G,G;AS	CL;O	CL,G;S	G,E
A E,r0+24(FP)
V
ai:L	G,G;A$0,G;s	E,G;U	ah;aj:AK	I;S$4,Z;AK	P;A	72a,M;A	R,E;A	G,J;A	84a,G;ak:A	Z,R;A(R)(H*1),R;A	R,W;r$16,R;L	R,R;A	W,Y;s	R,W;A$0,R;A$16,c;s	c,R;A	W,X;r$8,W;L	W,W;s	W,X;A	X,80a;A$0,W;A$8,M;s	M,W;r$4,X;L	X,X;A	80a,G;s	X,G;A	G,76a;A$0,X;A$4,M;s	M,X;r$2,G;L	G,G;A$0,M;A$2,c;s	c,M;A	76a,c;s	G,c;L	P,P;A$-1,G;s	E,G;d	al;Q	M,M;U	am;al:L	Y,Y;AY	R12B;O	R12B,Y;AF	R,Y;AF	W,Y;AF	X,Y;AF	M,Y;K	c,$1;BA	DIB;O	DIB,M;S	Y,M;am:A	G,R;At	G;t$32,G;S	J,G;S	M,G;K	I,$1;T	aj;A	72a,M;A	G,E;A	84a,G;U	ai;an:L	M,M;A$0,M;s	Z,M;U	a4;ao:AK	Z;S$4,W;AK	R;A	100a,I;A	64a,M;A	96a,P;A	H,Y;A	G,c
A	l1+12(FP),G
B	104a,H;ap:A	W,X;A(X)(H*1),X;A	X,60a;r$16,X;L	X,X;A	60a,P;s	X,P;A	P,56a;A$0,X;A$16,I;s	I,X;r$8,P;L	P,P;A	56a,G;s	P,G;A	G,52a;A$0,P;A$8,M;s	M,P;r$4,G;L	G,G;A	52a,M;s	G,M;A	M,48a;A$0,G;A$4,I;s	I,G;r$2,M;L	M,M;A$0,I;A$2,H;s	H,I;A	48a,H;s	M,H;L	R,R;A$-1,M;s	Y,M;d	aq;Q	G,G;U	ar;aq:A	60a,Y;L	Y,Y;AY	R12B;O	R12B,Y;AF	X,Y;AF	P,Y;AF	G,Y;AF	I,Y;K	H,$1;BA	CL;O	CL,G;S	Y,G;ar:A	M,H;At	M;t$32,M;F(M)(c*1),I;S	I,G;K	Z,$1;T	ao;B	104a,H;A	100a,I;A	64a,M;A	96a,P;A	G,Z
A	l1+12(FP),G
U	an

TEXT ·Fn18211(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	12(G),I;A(I)(H*1),I;L	I,I;T	a0;Q	I,I;U	a1;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,J;A$135,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn18184(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a3;B	32(H),I
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;A	E,I
B	m+0(FP),E
a1:A	I,60a;A	G,P;A(P)(H*1),G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18579(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a4;B	H,E;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn18147(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E;a4:
A E,r0+16(FP)
V

TEXT ·Fn18216(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),I;F-16(I),M;A	M,80(E);F	12(J),M;A(H)(M*1),M;L	M,M;T	a0;A$-1,G;U	a1;a0:
B	E,m+0(FP)
A	I,44a;F-8(I),P;A	M,(H)(P*1);F-4(I),P;A	M,(H)(P*1);F-8(I),J;Q	G,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17707(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;A$0,G;Ac	E,G;B	H,E;A	44a,I;a1:A	I,80(E);A	G,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn18294(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	12(G),I;A(I)(H*1),I;L	I,I;d	a2
A	J,l0+8(FP)
A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn17727(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;L	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a
A	l0+8(FP),J
A	E,M;B	G,E;A$408,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18579(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;T	a1;B	H,E;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn17726(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;Q	E,E;a1:
A E,r0+16(FP)
V
a2:A	G,I;A(I)(H*1),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn18567(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+16(FP)
V
a4:
A E,r0+16(FP)
V

TEXT ·Fn18370(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	12(G),I;A(I)(H*1),I;L	I,I;T	a0;Q	I,I;U	a1;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,J;A$135,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn18348(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a3;B	32(H),I
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;A	E,I
B	m+0(FP),E
a1:A	I,60a;A	G,P;A(P)(H*1),G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18579(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a4;B	H,E;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn18343(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E;a4:
A E,r0+16(FP)
V

TEXT ·Fn18385(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
q	AL,(E);L	P,P;d	a4;B	32(E),E;L	J,J;d	a0;A	P,H;A(E)(H*1),H;A	J,J;A	H,(E)(J*1);a0:L	G,G;d	a1;F	4(P),H;A(H)(E*1),H;A	G,G;A	H,(E)(G*1);a1:L	M,M;d	a2;F	8(P),G;A(G)(E*1),G;A	M,H;A	G,(E)(H*1);a2:L	I,I;d	a3;F	12(P),G;A(G)(E*1),G;A	I,H;A	G,(E)(H*1);a3:
V
a4:
V

TEXT ·Fn18395(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),H;F	16(J),I;A(I)(H*1),P;F-1(P),Z;A	Z,(H)(I*1);K	P,$1;AW	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	4(J),I;A(I)(H*1),J;A$9132003,G;A$170,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
S$12,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$9132003,G;A$173,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn18407(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),H;F	16(J),I;A(I)(H*1),P;F-1(P),Z;A	Z,(H)(I*1);K	P,$1;AW	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	8(J),I;A(I)(H*1),J;A$9129057,G;A$40,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$9129057,G;A$43,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn18412(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),H;F	16(J),I;A(I)(H*1),P;F-1(P),Z;A	Z,(H)(I*1);K	P,$1;AW	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	4(J),I;A(I)(H*1),J;A$9126581,G;A$443,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
S$12,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$9126581,G;A$446,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn18433(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),H;F	24(J),I;A(I)(H*1),P;F-1(P),Z;A	Z,(H)(I*1);K	P,$1;AW	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	12(J),I;A(I)(H*1),J;A$9128906,G;A$312,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
S$20,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$9128906,G;A$315,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn18440(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:B	32(E),I;F-32(Z),P;A	P,80(E);F	20(J),P;A(P)(I*1),P;L	P,P;T	a1;Q	P,P;U	a2;a1:S$108,P;A(P)(I*1),P;a2:F	56(J),Z;A(Z)(I*1),I;L	I,I;T	a3;Q	G,G;U	a4;a3:B	64(E),Z;C	I,I;k	Z,I;AC	a7;B	56(E),Z;v$4,I;B(Z)(I*1),R;B	8(Z)(I*1),H;B	Ty7(SB),J;k	R,J;T	a6
B	E,m+0(FP)
B(H),I;A	P,J;Q	M,M;N	I
B	m+0(FP),I
K	40(I),$0;T	a5;A	E,G;B	I,E;a4:S$32,80(E);A	G,E
A E,r0+16(FP)
V
a5:Q	E,E
A E,r0+16(FP)
V
a6:B	R,E;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:AB	E,E;U	a8

TEXT ·Fn18470(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),H;F	16(J),I;A(I)(H*1),P;F-1(P),Z;A	Z,(H)(I*1);K	P,$1;AW	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	8(J),I;A(I)(H*1),J;A$9129105,G;A$39,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$9129105,G;A$42,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn18499(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18495(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a5;L	E,E;AW	a0;A	E,G;U	a4;a0:
A	l0+8(FP),G
K	G,$2;d	a1;K	G,$5;T	a3;a1:B	32(H),G
A	l2+16(FP),H
F	4(H),J;A(J)(G*1),J;K	J,$1;T	a2;F	24(H),I;A(G)(I*1),I;S$28,H;A(H)(G*1),H;A	H,(G)(I*1);K	J,$1;a2:AS	CL;O	CL,G;U	a4;a3:Q	G,G;a4:A	G,E
A E,r0+24(FP)
V
a5:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn18583(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
A	J,G;g	32(E),G;A(G),G;K	G,$28;d	a0;K	G,$920;T	a1;a0:B E,(j);A J,8a;N ·gcasmFwdFn18580(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2
A E,r0+16(FP)
V
a1:B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$9133819,J;A$947,G;A$8481654,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$6,J;A$128,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn18644(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),H;F	16(J),I;A(I)(H*1),P;F-1(P),Z;A	Z,(H)(I*1);K	P,$1;AW	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	4(J),I;A(I)(H*1),J;A$9131334,G;A$464,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
S$12,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$9131334,G;A$467,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn18657(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),H;F	16(J),I;A(I)(H*1),P;F-1(P),Z;A	Z,(H)(I*1);K	P,$1;AW	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	4(J),I;A(I)(H*1),J;A$9128879,G;A$169,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
S$12,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$9128879,G;A$172,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn18667(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	40(J),G;B$0,(E)(G*1);F	32(J),H;B$0,(E)(H*1);F	24(J),I;B$0,(E)(I*1);F	48(J),M;B$0,(E)(M*1);F	16(J),M;B$0,(E)(M*1);F	8(J),M;B$0,(E)(M*1);A	J,J;B$0,(E)(J*1);A$3,(E)(G*1);A$-1,(E)(H*1);A$-1,(E)(I*1)
V

TEXT ·Fn18736(SB),$48-12
D
B m+0(FP),E
q	AL,(E);A$28161076,J;A$11602,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn19032(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	H,H;U	a4;a0:B	32(H),I;g	·_consts+808(SB),I;K(I),$0;T	a1;Q	H,H;U	a4;a1:B	H,E;A$28161084,J;A$11603,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn19032(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+8(FP)
V
a3:B	32(H),G;g	·_consts+816(SB),G;K(G),$0;A$0,G;A$28160908,H;s	H,G;L	E,E;A$0,H;s	G,H;a4:A	H,E
A E,r0+8(FP)
V

TEXT ·Fn18770(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;T	a0;Q	G,G;U	a8;a0:L	G,G;AW	a1;Q	G,G;U	a8;a1:B	32(E),H;F	8(J),I;A(I)(H*1),I;A(I)(H*1),I;K	I,$1;T	a7;S$12,J;A(J)(H*1),J;L	J,J;T	a2;Q	G,G;U	a4;a2:F-1(G),I;A	J,M;A(M)(H*1),M;K	M,I;AW	a3;Q	G,G;U	a4;a3:S$4,J;A(J)(H*1),J;F(J)(G*4),G;F-4(G),G;A	G,G;A(H)(G*1),G;a4:L	G,G;d	a6;A	G,J;A(J)(H*1),J;L	J,J;AW	a5;Q	G,G;U	a8;a5:S$4,G;A(G)(H*1),G;A(G)(H*1),G;U	a8;a6:Q	G,G;U	a8;a7:Q	G,G;a8:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn18790(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,J;A(J)(H*1),J;A	G,G;A(G)(H*1),G;K	G,J;T	a0;Q	G,G;U	a2;a0:L	J,J;d	a4;L	G,G;d	a3;S$8,J;A(J)(H*1),J;S$8,G;A(G)(H*1),G;K	G,J;T	a1;Q	G,G;U	a2;a1:A$1,G;A$-1,H;AM	H,G;a2:A	G,E
A E,r0+16(FP)
V
a3:A$-1,E
A E,r0+16(FP)
V
a4:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn18829(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:
B	E,m+0(FP)
B	32(E),I;F-32(Z),P;A	P,80(E);g	·_consts+824(SB),I;A(I),I;K	I,$11645;d	a1;B	64(E),P;C	I,I;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty0(SB),I;k	Z,I;T	a3;B(H),I;w$-16;N	I;w$16
B	m+0(FP),I
K	40(I),$0;d	a2
V
a1:B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),I
a2:S$32,80(I)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:U	a5

TEXT ·Fn18852(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;U	a1;a0:n	J;n	G;a1:A	J,I;AP(I)(H*1),M;AJ(M),E;F-65(E),M;A	G,P;g	H,P;AJ(P),P;F-65(P),Z;A	E,R;Q$32,R;A	P,W;Q$32,P;K	M,$26;AU	R,E;K	Z,$26;AU	P,W;K	W,E;T	a2;O(H)(I*1),I;L	I,I;T	a0;A	E,G;U	a3;a2:A	E,G;A	W,E;a3:f	E,G;A	G,E
A E,r0+16(FP)
V

TEXT ·Fn18864(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	G,G;d	a1
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;A	J,I;A	G,(H)(I*1);F	4(J),I;B$0,(H)(I*1);F	12(J),I;B$-4294967296,P;B	P,(H)(I*1);F	24(J),I;O(H)(I*1),P;t$254,P;u	R8B,(H)(I*1);A$20,J;A$9122434,G;A$110,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+16(FP)
V
a0:B	32(H),G
A	l0+8(FP),H
S$20,H;A	E,(G)(H*1);L	E,E;AY	CL;O	CL,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn18865(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,I;A$0,(H)(I*1);F	4(J),I;B$0,(H)(I*1);F	12(J),I;A$0,(H)(I*1);F	24(J),I;O(H)(I*1),P;t$254,P;u	R8B,(H)(I*1);F	16(J),I;A$-1,(H)(I*1);A$20,J;A$9122434,G;A$110,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+16(FP)
V
a0:B	32(H),G
A	l0+8(FP),H
S$20,H;A	E,(G)(H*1);L	E,E;AY	CL;O	CL,E
A E,r0+16(FP)
V

TEXT ·Fn18869(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	20(J),I;A(H)(I*1),H;L	H,H;T	a0;Q	E,E;U	a2;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	I,60a;A$20,J;A$9122434,G;A$380,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;T	a1;Q	E,E;U	a2;a1:B	32(H),G;F	4(E),H;B$0,(G)(H*1);A	60a,H;A(H)(G*1),J;A	E,I;A	J,(G)(I*1);A	E,(G)(H*1)
A	l0+8(FP),H
S$12,H;A(H)(G*1),H;F	12(E),J;A	H,(G)(J*1);A$1,E;a2:
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn18915(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	G,G;A$0,H;s	J,H;L	H,H;T	a0;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$9123201,J;A$1443,G;A$8847500,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$15,J;A$786690,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;Q	E,E
A E,r0+16(FP)
V
a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	32(E),H;F	16(J),I;A$0,(H)(I*1);A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E
A	l0+8(FP),J
A	l1+12(FP),G
A	E,M;A$4,I
B	m+0(FP),E
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18916(SB);C 24a,E
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A E,r0+16(FP)
V

TEXT ·Fn18917(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	G,G;A$0,H;s	J,H;L	H,H;T	a0;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$9123201,J;A$1454,G;A$8846928,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$15,J;A$786690,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;Q	E,E
A E,r0+24(FP)
V
a0:B	32(E),H;F	16(J),P;A$0,(H)(P*1);A$5,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18916(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:
A E,r0+24(FP)
V

TEXT ·Fn19069(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,J;A(J)(H*1),J;F	12(J),I;A(I)(H*1),I;A	G,G;A(G)(H*1),G;F(G)(G*2),G;B	·_consts+832(SB),M;F(M)(G*8),M;A	M,M;A(M)(H*1),M;A	I,P;f	M,I;L	I,I;T	a1;L	P,P;d	a0;S$16,J;B	·_consts+840(SB),M;F(M)(G*8),G;A	G,G;A(J)(H*1),J;A(G)(H*1),G;U	a3;a0:Q	E,E
A E,r0+16(FP)
V
a1:A	I,E
A E,r0+16(FP)
V
a2:AK	P;n	J;n	G;a3:A	J,I;O(I)(H*1),I;A	G,M;O(M)(H*1),M;K	M,I;T	a4;K	P,$1;T	a2;Q	I,I;U	a1;a4:f	M,I;U	a1

TEXT ·Fn19172(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	J,J;T	a0;Q	W,W;Q	H,H;U	a2;a0:B	32(E),H;A	J,R;A(R)(H*1),R;L	R,R;T	a1;Q	W,W;Q	H,H;U	a2;a1:F	24(R),W;S$28,R;A(W)(H*1),W;A(R)(H*1),H;a2:
B	E,m+0(FP)
A$24339304,I;A	W,P;A	H,Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn17079(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;d	a5;A	E,76a;A	E,J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn19203(SB)
B	m+0(FP),G
K	40(G),$0;d	a4;a3:Q	E,E
A E,r0+24(FP)
V
a4:A	76a,E;a5:
A E,r0+24(FP)
V

TEXT ·Fn19223(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	4(J),I;A(I)(H*1),J;F	4(G),I;A(I)(H*1),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);C 16a,E;L	E,E;d	a0;A	E,G;U	a3;a0:
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),H;L	H,H;T	a1;Q	G,G;U	a3;a1:
A	l1+12(FP),J
A	J,J;A(J)(G*1),G;L	G,G;T	a2;Q	G,G;U	a3;a2:K	G,H;A$0,G;A$-1,H;AU	H,G;A$1,H;Ak	H,G;a3:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn19262(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a1;B	32(E),H;F	16(J),I;A(I)(H*1),P;F-1(P),Z;A	Z,(H)(I*1);K	P,$1;AW	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	8(J),I;A(I)(H*1),J;A$9132492,G;A$73,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
A	H,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18963(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
A$9132492,G;A$76,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn19326(SB),$64-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
A	I,G;g	32(E),G;A(G),J;B E,(j);A J,8a;N ·gcasmFwdFn19065(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;K	E,$912;d	a0;B	G,E;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$9128779,J;A$639,G;A$8410701,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$4,J;A$155,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;A$-1,E
A E,r0+32(FP)
V
a0:B	G,E
A	l0+8(FP),J
Q	G,G
A	l3+20(FP),M
A	l5+28(FP),I
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn19308(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+32(FP)
V
a2:L	E,E;A$-1,E;A$2,G;Ac	G,E
A E,r0+32(FP)
V

TEXT ·Fn19334(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	12(G),I;A(I)(H*1),I;L	I,I;T	a0;Q	I,I;U	a1;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,J;A$135,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn19351(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a3;B	32(H),I
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;A	E,I
B	m+0(FP),E
a1:A	I,60a;A	G,P;A(P)(H*1),G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18579(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a4;B	H,E;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn19369(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E;a4:
A E,r0+16(FP)
V

TEXT ·Fn19371(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	16(J),I;A(H)(I*1),I;F	4(I),M;A(M)(H*1),M;F	16(I),P;O(H)(P*1),P;F-1(M),Z;AQ$2,P;AN	a1;F	8(I),P;A(H)(P*1),P;L	P,P;Aa	a0;A	I,I;A(H)(I*1),I;Q	E,E;Q	G,G;U	az;a0:Q	E,E;U	aw;a1:L	M,M;T	a2;Q	I,I;U	ab;a2:A	I,I;A(H)(I*1),I;F(I)(M*4),I;F-4(I),I;A	I,I;A(I)(H*1),I;A	I,M;r$16,I;L	I,I;d	a3;A$16,E;U	a4;a3:A$0,E;a4:A	M,P;s	I,M;A	M,I;r$8,M;L	M,M;d	a5;A$8,G;U	a6;a5:A$0,G;a6:s	M,I;A	I,M;r$4,I;L	I,I;d	a7;A$4,R;U	a8;a7:A$0,R;a8:s	I,M;A	M,I;r$2,M;L	M,M;d	a9;A$2,W;U	aa;a9:A$0,W;aa:s	M,I;AH$5,Z;L	P,P;AY	DIB;O	DIB,M;AF	M,Z;AF	Z,E;AF	E,G;AF	G,R;AF	R,W;K	I,$1;BA	SIB;O	SIB,I;S	W,I;ab:F	8(J),M;A(H)(M*1),M;K	M,$1;T	ai;S$72,J;A(J)(H*1),J;L	J,J;T	ac;A$-1,J;U	ad;ac:A	J,J;A(J)(H*1),J;ad:L	J,J;Aa	ah;K	I,$1024;AD	ae;A$2,M;U	ag;ae:K	I,$4096;AN	af;A$3,M;U	ag;af:K	I,$8192;A$5,M;A$4,P;AU	P,M;ag:S$2,J;K	M,J;AD	ai;Q	G,G;U	an;ah:Q	G,G;U	an;ai:F-2048(I),J;An$23,J;C	J,G;A$67115285,M;r	G,M;K	J,$26;SETLS	R8B;O	R8B,P;t	M,P;AQ$0,P;AZ	al;K	I,$687736;AW	ak;K	I,$8;As	aj;A	I,H;Ar$181704,H,J;Q	E,E;U	ap;aj:Q	G,G;U	am;ak:A$1200,G;U	am;al:B	·_consts+848(SB),G;F(G)(J*2),G;A	G,G;l(H)(G*1),G;am:l	G,G;an:A	G,E
A E,r0+16(FP)
V
ao:A	M,E;ap:F	262144(E),M;B	J,P;z$1,J;k	P,$1048575;Ah	ao;y	J,J;k	P,$741455;A$0,P;A$131072,Z;Ak	Z,P;A$18,G;A$19,Z;CMOVQHI	Z,G;z	G,J;B	J,R;y	J,J;k	R,$370727;A$0,R;A$65536,W;Ak	W,R;A$18,G;CMOVQHI	Z,G;z	G,J;B	J,W;y	J,J;AF	R,P;k	W,$370727;A$0,R;A$32768,W;Ak	W,R;A$18,G;CMOVQHI	Z,G;z	G,J;y	J,J;AF	R,P;B$137438953471,R;k	R,J;A$0,W;A$16384,Y;AU	Y,W;A$18,G;Ad	Z,G;z	G,J;y	J,J;AF	W,P;k	R,J;A$0,W;A$8192,Y;AU	Y,W;A$18,G;Ad	Z,G;z	G,J;y	J,J;AF	P,W;k	R,J;A$0,P;A$4096,Y;AU	Y,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;AF	W,P;AF	P,M;k	R,J;A$0,P;A$2048,W;AU	W,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$1024,W;AU	W,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$512,W;AU	W,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$256,W;AU	W,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$128,Y;AU	Y,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$64,Y;AU	Y,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$32,Y;AU	Y,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$16,Y;AU	Y,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$8,Y;AU	Y,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$4,Y;AU	Y,P;A$18,G;Ad	Z,G;z	G,J;y	J,J;S	P,M;k	R,J;A$0,P;A$2,Y;AU	Y,P;A$18,G;Ad	Z,G;z	G,J;S	P,M;y	J,J;k	R,J;Al	BL;O	BL,J;S	M,J;A	J,J;v$18,J;B$-5660406731509889806,E;B	H,G;Au	J;z$18,H;y	H,G;Ar$181704,G,J;z$18,J;y	J,H;z$18,H;A$63,E;Q	G,G;U	ar;aq:g	Z,H;g$-6,E;B	R,G;ar:AP(G)(G*1),J;B	J,M;ORQ$1,J;y	J,G;AP(G)(G*1),P;AP(P)(P*2),P;B	E,G;B	H,Z;z	G,H;k	P,H;Ad	J,M;AP(M)(M*1),J;B	J,R;ORQ$1,J;y	J,M;k	P,H;AN	as;NOTQ	P;v	G,P;U	at;as:Q	P,P;at:AP(M)(M*1),H;AP(H)(H*2),H;AP-3(E),M;g	Z,P;B	M,G;B	P,Z;z	G,P;k	H,P;AN	au;B	H,Y;NOTQ	H;v	G,H;k	Y,P;U	av;au:A$0,H;av:Ad	J,R;k	E,$5;AW	aq;Ar$2064801792,R,H;z$18,H;g$-1229455,H;B$-5140203550500055130,E;Au	H;z$17,H;S$4,H;t$65528,H;K	I,$15361;A$1200,G;AU	W,G;K	I,$7681;A$192,J;AU	J,G;K	G,H;Ak	H,G;U	am;aw:L	M,M;T	ax;Q	E,E;ax:A	E,I;U	ab;ay:AK	P;S$4,I;AK	Z;A	R,E;A	W,G;az:L	Z,Z;T	b0;A$-1,G;b0:A	I,R;A(R)(H*1),R;A	R,W;r$16,R;L	R,R;d	b1;A$16,Y;U	b2;b1:A$0,Y;b2:A	W,c;s	R,W;A	W,R;r$8,W;L	W,W;d	b3;A$8,X;U	b4;b3:A$0,X;b4:s	W,R;A	R,W;r$4,R;L	R,R;d	b5;A	E,16a;A$4,E;A	E,4a;A	16a,E;U	b6;b5:A	E,20a;A$0,E;A	E,4a;A	20a,E;b6:s	R,W;A	W,R;r$2,W;L	W,W;d	b7;A	E,8a;A$2,E;A	E,0a;A	8a,E;U	b8;b7:A	E,12a;A$0,E;A	E,0a;A	12a,E;b8:s	W,R;L	Z,Z;d	b9;Q	R,R;U	ba;b9:L	c,c;AY	R11B;O	R11B,W;AF	W,Y;AF	Y,X;A	4a,W;AF	X,W;A	0a,Y;AF	W,Y;K	R,$1;BA	R10B;O	R10B,R;S	Y,R;ba:A	G,W;At	G;t$32,G;F(G)(E*1),Y;S	Y,R;K	P,$1;T	ay;A	R,E;U	aw

TEXT ·Fn19450(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;T	a0;Q	G,G;U	a2;a0:B	32(E),G;A	J,H;A(G)(H*1),I;L	I,I;T	a1;Q	G,G;U	a2;a1:F-1(I),M;A	M,(G)(H*1);F	8(J),H;A(G)(H*1),M;S$4,J;L	M,M;AY	DIB;O	DIB,M;K	I,$3;BJ	R8B;O	R8B,P;AF	P,M;A	M,(G)(H*1);A(J)(G*1),H;F(H)(I*4),H;F-4(H),H;A	H,H;A(G)(H*1),G;a2:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn19465(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$12,J;A$9134088,G;A$616,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;T	a2;B	H,E;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9134088,J;A$657,G;A$9212852,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$44,J;A$524332,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;F	4(E),H
A	l0+8(FP),J
A	J,(G)(H*1);A	E,H;A$2,(G)(H*1)
A E,r0+16(FP)
V

TEXT ·Fn19466(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$12,J;A$9134088,G;A$616,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;T	a2;B	H,E;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9134088,J;A$666,G;A$9170817,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$44,J;A$524332,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;F	4(E),H
A	l0+8(FP),J
A	J,(G)(H*1);A	E,H;A$3,(G)(H*1)
A E,r0+16(FP)
V

TEXT ·Fn19467(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$12,J;A$9134088,G;A$616,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;T	a2;B	H,E;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9134088,J;A$675,G;A$9170565,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$44,J;A$524332,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;F	4(E),H
A	l0+8(FP),J
A	J,(G)(H*1);A	E,H;A$4,(G)(H*1)
A E,r0+16(FP)
V

TEXT ·Fn19468(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$12,J;A$9134088,G;A$616,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;T	a2;B	H,E;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9134088,J;A$684,G;A$9185228,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$44,J;A$524332,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;F	4(E),H
A	l0+8(FP),J
A	J,(G)(H*1);A	E,H;A$5,(G)(H*1)
A E,r0+16(FP)
V

TEXT ·Fn1949(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),H;A	H,56a;S$-16,H;A	H,60a;A	H,80(E);F	16(J),I;F	16(G),M;A	H,J;A	I,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13684(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;T	a3;B	32(H),I;A	56a,M;F-8(M),P;O(I)(P*1),P;K	P,$4;T	a0;A	60a,G;A	G,G;B(I)(G*1),G;U	a4;a0:B	H,E;A	60a,J;Q	G,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:A	56a,M;B	E,G;U	a4;a3:A	56a,M;Q	G,G;a4:A	M,80(H);A	G,E
A E,r0+16(FP)
V

TEXT ·Fn19562(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),I;A	I,52a;F-16(I),P;A	P,80(E);F-4(I),P;A	P,60a;A	M,(H)(P*1);A	G,P;A(P)(H*1),G;F-4(I),M;A	M,56a;A$9332305,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn19783(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H
A	l1+12(FP),I
S$4,I;A(I)(H*1),G;A$8762867,J;A	56a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn19787(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+24(FP)
V
a1:B	32(H),G;A	60a,J;A(J)(G*1),E;A	52a,G;A	G,80(H)
A E,r0+24(FP)
V

TEXT ·Fn19585(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	80(E),P;A	P,60a;F-16(P),Z;A	Z,80(E);S$-12,P;A$9844351,(H)(P*1);A	Z,P;A	I,(H)(P*1);A	M,J;A$8605332,G;A	Z,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17237(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;AW	a0;Q	G,G;U	a3;a0:B	H,E
A	l2+16(FP),J
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17487(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:L	E,E;AY	CL;O	CL,G;a3:A	60a,J;A	J,80(H);A	G,E
A E,r0+24(FP)
V

TEXT ·Fn19586(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	80(E),P;A	P,60a;F-16(P),Z;A	Z,80(E);S$-12,P;A$9844351,(H)(P*1);A	Z,P;A	I,(H)(P*1);A	M,J;A$8605332,G;A	Z,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17237(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;AW	a0;Q	G,G;U	a3;a0:B	H,E
A	l2+16(FP),J
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17011(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:L	E,E;BD	CL;O	CL,G;a3:A	60a,J;A	J,80(H);A	G,E
A E,r0+24(FP)
V

TEXT ·Fn19633(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	80(E),P;A	P,60a;F-16(P),Z;A	Z,80(E);S$-12,P;A$9844351,(H)(P*1);A	Z,P;A	I,(H)(P*1);A	M,J;A$8605332,G;A	Z,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17237(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;AW	a0;Q	G,G;U	a3;a0:B	H,E
A	l2+16(FP),J
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn19628(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:L	E,E;BD	CL;O	CL,G;a3:A	60a,J;A	J,80(H);A	G,E
A E,r0+24(FP)
V

TEXT ·Fn19659(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),I;A	I,52a;F-16(I),P;A	P,80(E);F-4(I),P;A	P,60a;A	M,(H)(P*1);A	G,P;A(P)(H*1),G;F-4(I),M;A	M,56a;A$8396815,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn19783(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H
A	l1+12(FP),I
S$4,I;A(I)(H*1),G;A$8762867,J;A	56a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn19787(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+24(FP)
V
a1:B	32(H),G;A	60a,J;A(J)(G*1),E;A	52a,G;A	G,80(H)
A E,r0+24(FP)
V

TEXT ·Fn19687(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	G,P;B	P,48a;A(P)(H*1),J;A	M,G;A	I,M;A$9027620,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn19688(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),H;B	48a,P;A(P)(H*1),P;L	P,P;T	a0
A	l1+12(FP),P
U	a1;a0:
A	l1+12(FP),P
F	4(P),Z;A(Z)(H*1),Z;L	Z,Z;d	a1
A	l2+16(FP),J
A$9843598,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17213(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),H
A	l1+12(FP),P
a1:S$4,P;A(H)(P*1),J
A	l2+16(FP),G
A	l3+20(FP),M
A$9072690,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn19688(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:A$1,E
A E,r0+24(FP)
V

TEXT ·Fn19703(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),I;A	I,52a;F-16(I),P;A	P,80(E);F-4(I),P;A	P,60a;A	M,(H)(P*1);A	G,P;A(P)(H*1),G;F-4(I),M;A	M,56a;A$8420677,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn19787(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H
A	l1+12(FP),I
S$4,I;A(I)(H*1),G;A$8852042,J;A	56a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn19787(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+24(FP)
V
a1:B	32(H),G;A	60a,J;A(J)(G*1),E;A	52a,G;A	G,80(H)
A E,r0+24(FP)
V

TEXT ·Fn19782(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	4(J),I;A(I)(H*1),J;A$9127126,G;A$108,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),I
S$8,I;A(I)(H*1),J;A$9127126,G;A$109,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),I
A	I,I;A(I)(H*1),J;A$9127126,G;A$110,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
A$9127126,G;A$111,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;a0:
V
a1:
V

TEXT ·Fn19875(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;d	a1;B	32(E),H;A	J,I;A(I)(H*1),P;L	P,P;Aa	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	I,64a;A	P,56a;Q	M,M;U	a4;a0:A$-1,E;U	a2;a1:A$-1,E;a2:
A E,r0+16(FP)
V
a3:A	Z,M;a4:L	M,M;AD	a5;Q	Z,Z;U	a7;a5:A(H)(I*1),Z;K	Z,M;AW	a6;Q	Z,Z;U	a7;a6:F	4(J),Z;A(H)(Z*1),Z;F(Z)(M*4),Z;A	Z,Z;A(H)(Z*1),Z;a7:A	Z,Z;A(H)(Z*1),Z;F	12(Z),R;A(H)(R*1),R;F	12(G),W;A(H)(W*1),W;A	R,Y;f	W,R;L	R,R;T	a9;L	Y,Y;T	a8;Q	R,R;U	a9;a8:A	M,60a;F	16(Z),I;A(H)(I*1),J;F	16(G),I;A(H)(I*1),G;A	Y,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn37983(SB);C 24a,E
B	m+0(FP),H
B	32(H),I
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,M;A	56a,P;B	I,H;A	E,R
B	m+0(FP),E
B	64a,I;a9:L	R,R;d	aa;F	1(M),Z;K	P,Z;AW	a3;A$-1,E;U	a2;aa:A	M,E;U	a2

TEXT ·Fn19911(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),I;L	G,G;AD	a0;F	96(J),P;A(I)(P*1),G;U	a1;a0:F	96(J),P;A	G,(I)(P*1);a1:F	84(J),P;A(P)(I*1),P;L	P,P;T	a2;Q	P,P;U	a5;a2:L	G,G;AD	a3;Q	P,P;U	a5;a3:A	P,Z;A(I)(Z*1),Z;K	Z,G;AW	a4;Q	P,P;U	a5;a4:S$4,P;A(P)(I*1),P;F(P)(G*4),P;A	P,P;A(I)(P*1),P;a5:F	104(J),Z;A	P,(I)(Z*1);L	M,M;d	a6;F	100(J),P;A	M,(I)(P*1);a6:F	32(J),M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a9;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty4(SB),I;k	P,I;T	a8
B	E,m+0(FP)
B(H),I;A	J,G;Q	J,J;N	I
B	m+0(FP),I
K	40(I),$0;d	a7;Q	E,E
A E,r0+24(FP)
V
a7:
A E,r0+24(FP)
V
a8:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);AB	E,E

TEXT ·Fn20055(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	96(E),Z;A	P,R;f	Z,P;K	P,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),P;F-32(R),Z;A	Z,80(E);F	40(J),Z;B	·_consts+856(SB),R;A(R)(P*1),R;A(Z)(P*1),J;L	R,R;d	a1;B	64(E),P;C	R,Z;k	P,Z;AC	a4;B	56(E),P;v$4,Z;B(P)(Z*1),R;B	8(P)(Z*1),H;B	Ty12(SB),P;k	R,P;T	a3
B	E,m+0(FP)
B(H),P;N	P
B	m+0(FP),P
K	40(P),$0;d	a2;Q	E,E
A E,r0+24(FP)
V
a1:B	E,P;Q	E,E;a2:S$32,80(P)
A E,r0+24(FP)
V
a3:B	R,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn20056(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	96(E),Z;A	P,R;f	Z,P;K	P,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),P;F-32(R),Z;A	Z,80(E);F	40(J),Z;B	·_consts+864(SB),R;A(R)(P*1),R;A(Z)(P*1),J;L	R,R;d	a1;B	64(E),P;C	R,Z;k	P,Z;AC	a4;B	56(E),P;v$4,Z;B(P)(Z*1),R;B	8(P)(Z*1),H;B	Ty12(SB),P;k	R,P;T	a3
B	E,m+0(FP)
B(H),P;N	P
B	m+0(FP),P
K	40(P),$0;d	a2;Q	E,E
A E,r0+24(FP)
V
a1:B	E,P;Q	E,E;a2:S$32,80(P)
A E,r0+24(FP)
V
a3:B	R,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn20058(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(Z),P;A	P,80(E);F	40(J),P;B	·_consts+872(SB),Z;A(Z)(I*1),Z;A(P)(I*1),J;L	Z,Z;T	a1;A$-1,G;U	a2;a1:B	64(E),I;C	Z,P;k	I,P;AC	a5;B	56(E),I;v$4,P;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty7(SB),I;k	Z,I;T	a4
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a3;A	E,G;B	I,E;a2:S$32,80(E);A	G,E
A E,r0+24(FP)
V
a3:Q	E,E
A E,r0+24(FP)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn20059(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	96(E),Z;A	P,R;f	Z,P;K	P,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),P;F-32(R),Z;A	Z,80(E);F	40(J),Z;B	·_consts+880(SB),R;A(R)(P*1),R;A(Z)(P*1),J;L	R,R;T	a1;A$-1,G;U	a2;a1:B	64(E),P;C	R,Z;k	P,Z;AC	a5;B	56(E),P;v$4,Z;B(P)(Z*1),R;B	8(P)(Z*1),H;B	Ty12(SB),P;k	R,P;T	a4
B	E,m+0(FP)
B(H),P;N	P
B	m+0(FP),P
K	40(P),$0;T	a3;A	E,G;B	P,E;a2:S$32,80(E);A	G,E
A E,r0+24(FP)
V
a3:Q	E,E
A E,r0+24(FP)
V
a4:B	R,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn20061(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	20(J),M;A$0,(I)(M*1);F	40(J),M;B	·_consts+888(SB),P;A(P)(I*1),P;A(M)(I*1),J;L	P,P;d	a1;B	64(E),I;C	P,M;k	I,M;AC	a4;B	56(E),I;v$4,M;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty2(SB),I;k	P,I;T	a3
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;d	a2;Q	E,E
A E,r0+16(FP)
V
a1:B	E,G;a2:S$32,80(G);A$1,E
A E,r0+16(FP)
V
a3:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn20101(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),I;A	H,P;f	I,H;K	H,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F-32(P),H;A	H,80(E);A$384,J;A$9123506,G;A$43,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a3;B	32(H),I
A	l0+8(FP),G
F	112(G),M;A(I)(M*1),M;S$8,M;g	M,I;C(I),I;B	64(H),M;k	M,I;AC	a6;B	56(H),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),I;B	Ty3(SB),J;k	P,J;T	a5;A	E,60a;B(I),M;A	E,J;B	H,E;B	I,H;w$-32;N	M;w$32
B	m+0(FP),I
K	40(I),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	I,H;A	60a,E;U	a4;a3:Q	E,E;a4:S$32,80(H)
A E,r0+16(FP)
V
a5:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn20237(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$88,J;A$9120612,G;A$39,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a4;L	E,E;d	a2;B	32(H),G;A	E,H;A$65540,(G)(H*1);F	8(E),H;B$68719476768,J;B	J,(G)(H*1);F	80(E),H;A$24405856,(G)(H*1)
A	l0+8(FP),H
L	H,H;T	a0;Q	H,H;U	a1;a0:S$4,H;A(G)(H*1),H;a1:F	84(E),J;A	H,(G)(J*1);U	a3;a2:Q	E,E;a3:
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20249(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$88,J;A$9120612,G;A$39,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a4;L	E,E;d	a2;B	32(H),G;A	E,H;A$65540,(G)(H*1);F	8(E),H;B$68719476784,J;B	J,(G)(H*1);F	80(E),H;A$24405856,(G)(H*1)
A	l0+8(FP),H
L	H,H;T	a0;Q	H,H;U	a1;a0:S$4,H;A(G)(H*1),H;a1:F	84(E),J;A	H,(G)(J*1);U	a3;a2:Q	E,E;a3:
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20251(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$88,J;A$9120612,G;A$39,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a4;L	E,E;d	a2;B	32(H),G;A	E,H;A$65540,(G)(H*1);F	8(E),H;B$68719476800,J;B	J,(G)(H*1);F	80(E),H;A$24405856,(G)(H*1)
A	l0+8(FP),H
L	H,H;T	a0;Q	H,H;U	a1;a0:S$4,H;A(G)(H*1),H;a1:F	84(E),J;A	H,(G)(J*1);U	a3;a2:Q	E,E;a3:
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20264(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	112(E),H;A$0,(G)(H*1);F	56(E),H;A$65538,(G)(H*1);F	64(E),H;A$8,(G)(H*1);F	60(E),J;A$32,(G)(J*1);F	68(E),J;A$8,(G)(J*1);F	80(E),J;O(G)(J*1),I;AF$1,I;u	SIB,(G)(J*1);O	SIB,I;A(G)(H*1),H;t$254,I;K	H,$4;AS	DL;O	DL,H;AF	I,H;u	DL,(G)(J*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20275(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	112(E),H;A$0,(G)(H*1);F	56(E),H;A$65538,(G)(H*1);F	64(E),H;A$8,(G)(H*1);F	60(E),J;A$24,(G)(J*1);F	68(E),J;A$8,(G)(J*1);F	80(E),J;O(G)(J*1),I;AF$1,I;u	SIB,(G)(J*1);O	SIB,I;A(G)(H*1),H;t$254,I;K	H,$4;AS	DL;O	DL,H;AF	I,H;u	DL,(G)(J*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20277(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	112(E),H;A$0,(G)(H*1);F	56(E),H;A$65538,(G)(H*1);F	64(E),H;A$8,(G)(H*1);F	60(E),J;A$16,(G)(J*1);F	68(E),J;A$8,(G)(J*1);F	80(E),J;O(G)(J*1),I;AF$1,I;u	SIB,(G)(J*1);O	SIB,I;A(G)(H*1),H;t$254,I;K	H,$4;AS	DL;O	DL,H;AF	I,H;u	DL,(G)(J*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20279(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	112(E),H;A$0,(G)(H*1);F	56(E),H;A$65538,(G)(H*1);F	64(E),H;A$4,(G)(H*1);F	60(E),J;A$32,(G)(J*1);F	68(E),J;A$8,(G)(J*1);F	80(E),J;O(G)(J*1),I;AF$1,I;u	SIB,(G)(J*1);O	SIB,I;A(G)(H*1),H;t$254,I;K	H,$4;AS	DL;O	DL,H;AF	I,H;u	DL,(G)(J*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20281(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	112(E),H;A$0,(G)(H*1);F	56(E),H;A$65538,(G)(H*1);F	64(E),H;A$4,(G)(H*1);F	60(E),J;A$24,(G)(J*1);F	68(E),J;A$8,(G)(J*1);F	80(E),J;O(G)(J*1),I;AF$1,I;u	SIB,(G)(J*1);O	SIB,I;A(G)(H*1),H;t$254,I;K	H,$4;AS	DL;O	DL,H;AF	I,H;u	DL,(G)(J*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20283(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	112(E),H;A$0,(G)(H*1);F	56(E),H;A$65538,(G)(H*1);F	64(E),H;A$4,(G)(H*1);F	60(E),J;A$16,(G)(J*1);F	68(E),J;A$8,(G)(J*1);F	80(E),J;O(G)(J*1),I;AF$1,I;u	SIB,(G)(J*1);O	SIB,I;A(G)(H*1),H;t$254,I;K	H,$4;AS	DL;O	DL,H;AF	I,H;u	DL,(G)(J*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20285(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	80(E),H;O(H)(G*1),J;AF$64,J;u	BL,(G)(H*1);F	112(E),J;A$0,(G)(J*1);F	56(E),J;A$65538,(G)(J*1);F	64(E),J;A$8,(G)(J*1);F	60(E),I;A$32,(G)(I*1);F	68(E),I;A$8,(G)(I*1);O(H)(G*1),I;AF$1,I;u	SIB,(G)(H*1);O	SIB,I;A(G)(J*1),J;t$254,I;K	J,$4;AS	BL;O	BL,J;AF	I,J;u	BL,(G)(H*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20287(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	80(E),H;O(H)(G*1),J;AF$64,J;u	BL,(G)(H*1);F	112(E),J;A$0,(G)(J*1);F	56(E),J;A$65538,(G)(J*1);F	64(E),J;A$8,(G)(J*1);F	60(E),I;A$24,(G)(I*1);F	68(E),I;A$8,(G)(I*1);O(H)(G*1),I;AF$1,I;u	SIB,(G)(H*1);O	SIB,I;A(G)(J*1),J;t$254,I;K	J,$4;AS	BL;O	BL,J;AF	I,J;u	BL,(G)(H*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20289(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	80(E),H;O(H)(G*1),J;AF$64,J;u	BL,(G)(H*1);F	112(E),J;A$0,(G)(J*1);F	56(E),J;A$65538,(G)(J*1);F	64(E),J;A$8,(G)(J*1);F	60(E),I;A$16,(G)(I*1);F	68(E),I;A$8,(G)(I*1);O(H)(G*1),I;AF$1,I;u	SIB,(G)(H*1);O	SIB,I;A(G)(J*1),J;t$254,I;K	J,$4;AS	BL;O	BL,J;AF	I,J;u	BL,(G)(H*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20291(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	80(E),H;O(H)(G*1),J;AF$64,J;u	BL,(G)(H*1);F	112(E),J;A$0,(G)(J*1);F	56(E),J;A$65538,(G)(J*1);F	64(E),J;A$4,(G)(J*1);F	60(E),I;A$32,(G)(I*1);F	68(E),I;A$8,(G)(I*1);O(H)(G*1),I;AF$1,I;u	SIB,(G)(H*1);O	SIB,I;A(G)(J*1),J;t$254,I;K	J,$4;AS	BL;O	BL,J;AF	I,J;u	BL,(G)(H*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20293(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	80(E),H;O(H)(G*1),J;AF$64,J;u	BL,(G)(H*1);F	112(E),J;A$0,(G)(J*1);F	56(E),J;A$65538,(G)(J*1);F	64(E),J;A$4,(G)(J*1);F	60(E),I;A$24,(G)(I*1);F	68(E),I;A$8,(G)(I*1);O(H)(G*1),I;AF$1,I;u	SIB,(G)(H*1);O	SIB,I;A(G)(J*1),J;t$254,I;K	J,$4;AS	BL;O	BL,J;AF	I,J;u	BL,(G)(H*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20295(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$384,J;A$9124718,G;A$58,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;F	80(E),H;O(H)(G*1),J;AF$64,J;u	BL,(G)(H*1);F	112(E),J;A$0,(G)(J*1);F	56(E),J;A$65538,(G)(J*1);F	64(E),J;A$4,(G)(J*1);F	60(E),I;A$16,(G)(I*1);F	68(E),I;A$8,(G)(I*1);O(H)(G*1),I;AF$1,I;u	SIB,(G)(H*1);O	SIB,I;A(G)(J*1),J;t$254,I;K	J,$4;AS	BL;O	BL,J;AF	I,J;u	BL,(G)(H*1);U	a1;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20315(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),I;A	H,P;f	I,H;K	H,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F-32(P),H;A	H,80(E);A$408,J;A$9134475,G;A$35,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a3;B	32(H),I
A	l0+8(FP),G
F	112(G),M;A(I)(M*1),M;S$8,M;g	M,I;C(I),I;B	64(H),M;k	M,I;AC	a6;B	56(H),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),I;B	Ty3(SB),J;k	P,J;T	a5;A	E,60a;B(I),M;A	E,J;B	H,E;B	I,H;w$-32;N	M;w$32
B	m+0(FP),I
K	40(I),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	I,H;A	60a,E;U	a4;a3:Q	E,E;a4:S$32,80(H)
A E,r0+16(FP)
V
a5:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn20354(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),I;A	H,P;f	I,H;K	H,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F-32(P),H;A	H,80(E);A$408,J;A$9134523,G;A$41,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a3;B	32(H),I
A	l0+8(FP),G
F	112(G),M;A(I)(M*1),M;S$8,M;g	M,I;C(I),I;B	64(H),M;k	M,I;AC	a6;B	56(H),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),I;B	Ty3(SB),J;k	P,J;T	a5;A	E,60a;B(I),M;A	E,J;B	H,E;B	I,H;w$-32;N	M;w$32
B	m+0(FP),I
K	40(I),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	I,H;A	60a,E;U	a4;a3:Q	E,E;a4:S$32,80(H)
A E,r0+16(FP)
V
a5:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn20436(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),I;A	H,P;f	I,H;K	H,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F-32(P),H;A	H,80(E);A$256,J;A$9134957,G;A$35,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a3;B	32(H),I
A	l0+8(FP),G
F	112(G),M;A(I)(M*1),M;S$8,M;g	M,I;C(I),I;B	64(H),M;k	M,I;AC	a6;B	56(H),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),I;B	Ty3(SB),J;k	P,J;T	a5;A	E,60a;B(I),M;A	E,J;B	H,E;B	I,H;w$-32;N	M;w$32
B	m+0(FP),I
K	40(I),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	I,H;A	60a,E;U	a4;a3:Q	E,E;a4:S$32,80(H)
A E,r0+16(FP)
V
a5:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn20452(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	128(J),I;F	116(J),M;A	I,(H)(M*1);F	80(J),I;O(I)(H*1),I;AQ$1,I;AZ	a0;F	56(J),I;A(I)(H*1),I;AK	I;K	I,$2;A$12783,I;A$12791,M;AU	M,I;U	a1;a0:A$12783,I;a1:
A	J,l0+8(FP)
A	I,20a;F	12(G),M;A(M)(H*1),M;F	8(G),P;A(P)(H*1),P;F	4(G),Z;A(Z)(H*1),Z;A	G,G;A(G)(H*1),G;A	M,R;An$16,M;Q	R,M;t$-16711936,M;r$8,M;An$24,R;Q	M,R;A	P,M;An$16,P;Q	M,P;t$-16711936,P;r$8,P;An$24,M;Q	P,M;A	Z,P;An$16,Z;Q	P,Z;t$-16711936,Z;r$8,Z;An$24,P;Q	Z,P;A	G,Z;An$16,G;Q	Z,G;t$-16711936,G;r$8,G;An$24,Z;Q	G,Z;Q$-1301273892,R;Q$1736282519,M;Q$1453994832,P;Q$-1548633402,Z;Q	E,E;A$-4,G;U	a3;a2:S$16,E
A	l0+8(FP),J
A	I,P;A	20a,I;a3:A	P,4a;F(J)(E*1),W;F	128(W),W;B	·_consts+896(SB),Y;S	E,Y;A(Y)(H*1),Y;Q	R,Y;Q	M,Y;Q	P,Y;A	Y,12a;A	Y,c;r$16,Y;O	R12B,Y;B	·_consts+904(SB),X;S	X,Y;O(Y)(H*1),Y;r$24,c;S	X,c;O(H)(c*1),c;A	12a,I;r$8,I;O	SIB,I;S	X,I;O(I)(H*1),I;A	12a,P;O	R8B,P;S	X,P;O(P)(H*1),P;AH$16,Y;AH$24,c;AF	Y,c;AH$8,I;AF	c,I;AF	P,I;A	W,P;F(J)(E*1),W;F	132(W),W;A	W,W;F(J)(E*1),Y;F	136(Y),Y;A	Y,Y;F(J)(E*1),c;F	140(c),c;A	c,c;S$4,G;A	G,16a;A	I,X;An$13,I;Q	I,Z;A	X,I;An$23,X;Q	X,Z;Q	I,Z;A	Z,(H)(P*1);B	·_consts+912(SB),I;S	E,I;A(I)(H*1),I;Q	R,I;Q	M,I;Q	Z,I;A	I,8a;A	I,P;r$16,I;O	SIB,I;A	P,X;r$24,P;r$8,X;O	R15B,X;A	8a,J;O	BL,J;B	·_consts+904(SB),G;S	G,I;O(I)(H*1),I;S	G,P;O(H)(P*1),P;S	G,X;O(X)(H*1),X;S	J,G;O(G)(H*1),G;AH$16,I;AH$24,P;AF	I,P;AH$8,X;AF	P,X;AF	G,X;A	X,G;An$13,X;A	G,J;An$23,G;Q	X,G;A	4a,I;Q	G,I;Q	J,I;A	I,(H)(W*1);B	·_consts+920(SB),G;S	E,G;A(G)(H*1),G;Q	R,G;Q	Z,G;Q	I,G;A	G,J;r$16,G;O	CL,G;A	J,P;r$24,J;A	P,W;r$8,P;O	R8B,P;O	R11B,W;B	·_consts+904(SB),X;S	X,G;O(G)(H*1),G;S	X,J;O(H)(J*1),J;S	X,P;O(P)(H*1),P;S	X,W;O(W)(H*1),W;AH$16,G;AH$24,J;AF	G,J;AH$8,P;AF	J,P;AF	W,P;A	P,G;An$13,P;A	G,J;An$23,G;Q	P,G;Q	G,M;Q	J,M;A	M,(H)(Y*1);B	·_consts+928(SB),G;S	E,G;A(G)(H*1),G;Q	Z,G;Q	I,G;Q	M,G;A	G,J;r$16,G;O	CL,G;A	J,P;r$24,J;A	P,W;r$8,P;O	R8B,P;O	R11B,W;B	·_consts+904(SB),Y;S	Y,G;O(G)(H*1),G;S	Y,J;O(H)(J*1),J;S	Y,P;O(P)(H*1),P;S	Y,W;O(W)(H*1),W;AH$16,G;AH$24,J;AF	G,J;AH$8,P;AF	J,P;AF	W,P;A	P,G;An$13,P;A	G,J;An$23,G;Q	P,G;Q	G,R;Q	J,R;A	R,(H)(c*1);A	16a,G;K	G,$28;AZ	a2
A	l0+8(FP),G
S$48,G;A	20a,J;A	J,(H)(G*1);A$1,E
A E,r0+24(FP)
V

TEXT ·Fn20473(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),I;A	H,P;f	I,H;K	H,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F-32(P),H;A	H,80(E);A$520,J;A$9125554,G;A$47,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a3;B	32(H),I
A	l0+8(FP),G
F	112(G),M;A(I)(M*1),M;S$8,M;g	M,I;C(I),I;B	64(H),M;k	M,I;AC	a6;B	56(H),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),I;B	Ty3(SB),J;k	P,J;T	a5;A	E,60a;B(I),M;A	E,J;B	H,E;B	I,H;w$-32;N	M;w$32
B	m+0(FP),I
K	40(I),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	I,H;A	60a,E;U	a4;a3:Q	E,E;a4:S$32,80(H)
A E,r0+16(FP)
V
a5:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn20575(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	116(J),P;A(H)(P*1),P;A	M,M;A	P,(H)(M*1);L	I,I;d	a3
B	E,m+0(FP)
K	I,P;AN	a0;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$9120355,J;A$192,G;A$8802977,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$57,J;A$218,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;Q	E,E
A E,r0+24(FP)
V
a0:A	J,H;A	G,J;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn20600(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:
A E,r0+24(FP)
V
a3:A$1,E
A E,r0+24(FP)
V

TEXT ·Fn20586(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	228(J),P;A(H)(P*1),P;A	M,M;A	P,(H)(M*1);L	I,I;d	a3
B	E,m+0(FP)
K	I,P;AN	a0;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$9120355,J;A$193,G;A$8803003,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$57,J;A$218,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;Q	E,E
A E,r0+24(FP)
V
a0:A	J,H;A	G,J;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn20596(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:
A E,r0+24(FP)
V
a3:A$1,E
A E,r0+24(FP)
V

TEXT ·Fn2066(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;L	G,G;T	a0;B	·_consts+72(SB),I;A(I)(H*1),J;A$9029376,G;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn1920(SB)
B	m+0(FP),H
K	40(H),$0;T	a3
V
a0:
A	G,l1+12(FP)
A	M,l2+16(FP)
F-8(J),G;A	G,G;B	G,48a;A(G)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn1973(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),H;B	48a,I;A(H)(I*1),I
A	l1+12(FP),P
F	8(P),Z;O(H)(Z*1),Z;A(I)(H*1),J;K	Z,$10;T	a1;A	P,I;A(I)(H*1),G;S$8,G;U	a2;a1:A	P,G;a2:
A	l2+16(FP),M
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn1955(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:
V
a4:
V

TEXT ·Fn20685(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;L	G,G;T	a0;L	M,M;T	a4;Q	E,E;U	a5;a0:L	I,I;d	a4;K	I,$64;AN	a1;Q	E,E;U	a5;a1:F	356(J),I;A(H)(I*1),I;L	I,I;d	a2;Q	E,E;U	a5;a2:
B	E,m+0(FP)
A	M,l2+16(FP)
F	8(J),I;A(H)(I*1),J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn20678(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a6;L	E,E;T	a3;Q	E,E;U	a5;a3:B	32(H),H
A	l2+16(FP),M
a4:A	M,G;A$64,(H)(G*1);A$1,E;a5:
A E,r0+24(FP)
V
a6:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn20784(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(Z),P;A	P,80(E);F	396(J),P;A(I)(P*1),Z;K	Z,$2;d	a2;F	392(J),Z;g	Z,I;C(I),I;B	64(E),Z;k	Z,I;AC	a5;B	56(E),Z;v$4,I;B(Z)(I*1),R;B	8(Z)(I*1),H;B	Ty7(SB),I;k	R,I;T	a4
B	E,m+0(FP)
A	P,28a;B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a1;B	32(I),G;A	28a,H;A$3,(G)(H*1);U	a3;a1:Q	E,E
A E,r0+24(FP)
V
a2:B	E,I;Q	E,E;a3:S$32,80(I)
A E,r0+24(FP)
V
a4:B	R,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn20838(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$400,J;A$9120309,G;A$771,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;B	32(H),I;B	I,64a;A	E,J;Q	G,G;A$200,M;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	60a,E;F	396(E),H;B	64a,I;A$0,(I)(H*1);F	376(E),H;A$0,(I)(H*1);F	380(E),H;u$4,(I)(H*1);F	368(E),H;A$168,(I)(H*1);F	372(E),H;A$32,(I)(H*1);B	·_consts+936(SB),H;A(I)(H*1),H;F	392(E),P;A	H,(I)(P*1);B	·_consts+944(SB),H;B(I)(H*1),H;F	384(E),P;B	H,(I)(P*1);a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20842(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$400,J;A$9120309,G;A$773,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a1;a0:A	E,60a;B	32(H),I;B	I,64a;A	E,J;Q	G,G;A$200,M;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	60a,E;F	396(E),H;B	64a,I;A$0,(I)(H*1);F	376(E),H;A$0,(I)(H*1);F	380(E),H;u$4,(I)(H*1);F	368(E),H;A$136,(I)(H*1);F	372(E),H;A$64,(I)(H*1);B	·_consts+936(SB),H;A(I)(H*1),H;F	392(E),P;A	H,(I)(P*1);B	·_consts+944(SB),H;B(I)(H*1),H;F	384(E),P;B	H,(I)(P*1);a1:
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn20874(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
B	32(E),H;A	J,I;A(I)(H*1),I;S$144,I;A(I)(H*1),I;S$12,I;F	16(J),P;A(P)(H*1),P;A	P,60a;F	8(J),Z;A(Z)(H*1),G;A(I)(H*1),H;A	H,56a;A	P,J;A$400,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
B	m+0(FP),E
A	60a,J
A	l3+20(FP),G
A$32,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn20783(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A	60a,J
A	l2+16(FP),G
A	56a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn20783(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A	60a,J
A	l4+24(FP),G
A	56a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn20784(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+32(FP)
V
a1:A$1,E
A E,r0+32(FP)
V

TEXT ·Fn20876(SB),$72-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
C l6+32(FP),R
B	32(E),H;A	J,I;A(I)(H*1),I;S$144,I;A(I)(H*1),I;S$12,I;F	16(J),P;A(P)(H*1),P;A	P,60a;F	8(J),Z;A(Z)(H*1),G;A(I)(H*1),H;A	H,56a;A	P,J;A$400,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
B	m+0(FP),E
A	60a,J
A	l2+16(FP),G
A$32,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn20783(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A	60a,J
A	l3+20(FP),G
A	l4+24(FP),M
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn20783(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;A	60a,J
A	l5+28(FP),G
A	56a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn20784(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+40(FP)
V
a1:A$1,E
A E,r0+40(FP)
V

TEXT ·Fn20882(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
B	32(E),H;A	J,I;A(I)(H*1),I;S$144,I;A(I)(H*1),I;S$12,I;A(I)(H*1),I;A	I,56a;F	16(J),I;A(I)(H*1),I;A	I,60a;F	8(J),P;A(P)(H*1),G;A	I,J;A$112,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
B	m+0(FP),E
A	60a,J
A	l3+20(FP),G
A$22,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn20708(SB);C 24a,E
B	m+0(FP),E
A	60a,J
A	l2+16(FP),G
A	56a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn20708(SB);C 24a,E;A	60a,G;F	108(G),H
B	m+0(FP),E
g	32(E),H;A	56a,I;A	I,(H)
A	l4+24(FP),J
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn20710(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+32(FP)
V
a0:A$1,E
A E,r0+32(FP)
V

TEXT ·Fn21033(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	88(J),I;A(I)(H*1),I;t$61440,I;L	I,I;d	a1;K	I,$4096;d	a0;Q	G,G;U	a3;a0:S$260,G;A(H)(G*1),G;S$12,G;A(H)(G*1),G;K	G,$912;d	a2;Q	G,G;U	a3;a1:S$260,G;A(H)(G*1),G;S$12,G;A(H)(G*1),G;K	G,$6;d	a2;Q	G,G;U	a3;a2:
B	E,m+0(FP)
B E,(j);A J,8a;N ·gcasmFwdFn19385(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4;L	E,E;AY	CL;O	CL,G;a3:A	G,E
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn21045(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
F	7(J),E;r$3,E;L	G,G;d	a1;L	M,M;d	a0;F(E)(E*2),E;F	44(E),E
A E,r0+24(FP)
V
a0:F(E)(E*1),E;F	64(E),E
A E,r0+24(FP)
V
a1:L	M,M;d	a2;S$4,E
A E,r0+24(FP)
V
a2:F	15(J),G;r$4,G;F(G)(G*4),G;F(G)(E*2),E;F	4(E),E
A E,r0+24(FP)
V

TEXT ·Fn21483(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	G,G;T	a0;Q	E,E;U	a5;a0:L	J,J;T	a1;Q	E,E;U	a5;a1:B	32(E),H;F	8(G),I;A(H)(I*1),I;L	I,I;T	a2;Q	E,E;U	a5;a2:F	28(G),I;A(I)(H*1),P;F	1(P),Z;A	Z,(H)(I*1);L	P,P;AW	a3;Q	E,E;U	a5;a3:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
F	4(J),G;A	G,44a;A(G)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn17726(SB)
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),H
A	l0+8(FP),J
F	12(J),I;A$4294967295,M;B	M,(H)(I*1);A	44a,I
A	l1+12(FP),M
A	M,(H)(I*1)
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn21484(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a5;a4:Q	E,E
A E,r0+24(FP)
V
a5:
A E,r0+24(FP)
V

TEXT ·Fn21555(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$168,J;A$9130928,G;A$56,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;T	a2;B	H,E;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$9130928,J;A$58,G;A$8436317,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A$57,J;A$786688,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;F	144(E),H
A	l0+8(FP),J
A	J,(G)(H*1)
A E,r0+16(FP)
V

TEXT ·Fn21667(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	G,I;A(H)(I*1),P;L	P,P;d	a0;Q	G,G;U	a3;a0:Q	G,G;A$1,M;B E,(j);A J,8a;B G,16a;A M,24a;N ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a1
A E,r0+24(FP)
V
a1:Q	E,E
A E,r0+24(FP)
V
a2:A	Z,G;a3:F	1(G),Z;A	P,R;r$8,P;L	P,P;T	a2;A	M,P;A	R,(H)(P*1);A(H)(I*1),G;A	Z,M;B E,(j);A J,8a;B G,16a;A M,24a;N ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a1
A E,r0+24(FP)
V

TEXT ·Fn21689(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),P;A(P)(H*1),P;F	28(J),Z;A(Z)(H*1),G;A	P,J;A$9126502,M;A$211,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
A	H,H;B	H,56a;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn17726(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;B	56a,H;A$0,(G)(H*1)
A	l0+8(FP),H
S$4,H;A	H,52a;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn17726(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H;A	52a,I;A$0,(H)(I*1)
A	l0+8(FP),J
A$9126502,G;A$214,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn21703(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),P;A(P)(H*1),P;F	28(J),Z;A(Z)(H*1),G;A	P,J;A$9126375,M;A$175,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G
A	l0+8(FP),H
A	H,H;B	H,56a;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18343(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;B	56a,H;A$0,(G)(H*1)
A	l0+8(FP),H
S$4,H;A	H,52a;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn18343(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H;A	52a,I;A$0,(H)(I*1)
A	l0+8(FP),J
A$9126375,G;A$178,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn21747(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	56(J),I;A(I)(H*1),J;A$9121857,G;A$872,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),I
S$60,I;A(I)(H*1),J;A$9121857,G;A$873,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),P
F	24(P),Z;A(Z)(H*1),J;S$28,P;A(P)(H*1),G;A$9121857,M;A$874,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
A$9121857,G;A$875,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;a0:
V
a1:
V

TEXT ·Fn21776(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	44(J),I;A(I)(H*1),J;A$9122092,G;A$713,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),I
S$48,I;A(I)(H*1),J;A$9122092,G;A$714,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),P
F	20(P),Z;A(Z)(H*1),J;S$24,P;A(P)(H*1),G;A$9122092,M;A$715,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
A$9122092,G;A$716,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;a0:
V
a1:
V

TEXT ·Fn22057(SB),$72-12
D
B m+0(FP),E
q	AL,(E);A$136,J;A$9133449,G;A$59,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;T	a0;Q	J,J;U	a1;a0:A	E,60a;B	H,E;B E,(j);N ·gcasmFwdFn18029(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H;A	60a,J;A	J,I;A	E,(H)(I*1);L	E,E;d	a2;F	132(J),G;A$-1,(H)(G*1);a1:A	J,E
A E,r0+8(FP)
V
a2:B	G,E;A$9133449,G;A$63,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+8(FP)
V
a4:Q	E,E
A E,r0+8(FP)
V

TEXT ·Fn22064(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
q	AL,(E);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22065(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a2;B	32(H),P
A	l0+8(FP),Z
F	4(Z),R;A(R)(P*1),J
A	l1+12(FP),G
L	G,G;d	a0;S$8,Z;A	Z,60a;A	Z,Z;A(Z)(P*1),I;B	H,E
A	l2+16(FP),M
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn22059(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;A	E,56a;B	H,E;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn20064(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;A	56a,E
A E,r0+24(FP)
V
a0:B	H,E;Q	G,G;A	G,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn22059(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a1:Q	E,E
A E,r0+24(FP)
V
a2:Q	E,E;a3:
A E,r0+24(FP)
V

TEXT ·Fn22081(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$116,J;A$9119998,G;A$85,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a0;A	E,60a;B	H,E;B E,(j);N ·gcasmFwdFn18693(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;A	60a,J;F	4(J),I;A	E,(H)(I*1);L	E,E;T	a3;A	J,E;B	G,H;a0:A	E,J;A$9119998,G;A$87,M;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V
a3:A	J,G
A	l0+8(FP),I
A	I,(H)(G*1);A	J,E
A E,r0+16(FP)
V

TEXT ·Fn22110(SB),$96-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	8(J),P;A(H)(P*1),P;L	P,P;d	a6;F	4(J),P;A$1,(H)(P*1);L	M,M;d	a5
A	J,l0+8(FP)
F	240(J),P;A	P,76a;A(H)(P*1),Z;F	16(J),R;L	Z,Z;d	a2
A	M,l2+16(FP)
A	Z,68a;F-16(Z),W;AO	W;F(J)(Z*1),Y;F	224(Y),Y;K	M,W;AZ	a1
A	G,l1+12(FP)
A	R,72a;L	W,W;d	a0;A	Y,J;A	W,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
B	m+0(FP),E
A	l0+8(FP),J
A	72a,R;a0:F	224(J),G;A	R,J;A$16,M;A$1,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn20414(SB)
A	l1+12(FP),G
A	68a,H;f	H,G
B	m+0(FP),E
B	32(E),P;S$16,G
A	l2+16(FP),Z
F(H)(Z*1),M;F-16(M),M
A	l0+8(FP),J
A	72a,R;B	P,H;A	76a,P;U	a2;a1:B	H,80a;A	Y,J;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
A	l2+16(FP),H
A	68a,I;S	I,H;A	76a,I;B	80a,P;A	H,(P)(I*1);U	a5;a2:K	M,$16;AZ	a3;A	M,60a;A	G,64a;A	M,H;t$-16,H;A	H,52a;A	R,J;A	H,M;A$1,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn20414(SB)
B	m+0(FP),E
B	32(E),H;A	64a,P;A	52a,Z;F(Z)(P*1),G
A	l0+8(FP),J
A	60a,M;A	76a,P;a3:t$15,M;L	M,M;T	a4;A$0,(H)(P*1);U	a5;a4:A	M,56a;B	H,80a;S$224,J;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	76a,H;A	56a,I;B	80a,P;A	I,(P)(H*1);a5:A$1,E
A E,r0+24(FP)
V
a6:B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a7;A$9120172,J;A$119,G;A$8896200,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a7;A$57,J;A$114,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;d	a8;a7:Q	E,E
A E,r0+24(FP)
V
a8:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn22111(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	8(J),I;A(H)(I*1),I;L	I,I;T	a0;B E,(j);N ·gcasmFwdFn17928(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$9120172,J;A$139,G;A$8803319,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A$57,J;A$114,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;Q	E,E
A E,r0+24(FP)
V
a0:
A	M,l2+16(FP)
F	4(J),I;A$1,(H)(I*1);S$16,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn20415(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:B	32(H),G
A	l2+16(FP),H
A	H,H;A$16,(G)(H*1);A$1,E
A E,r0+24(FP)
V

TEXT ·Fn2219(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
L	M,M;d	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
Q	H,H;U	a2;a0:Q	E,E
A E,r0+24(FP)
V
a1:B	H,E
A	l1+12(FP),G
A	l0+8(FP),J
A	I,H;a2:A	H,60a;S	H,G;A	M,I;f	H,I;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn11211(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a6;K	E,$-1;d	a4;L	E,E;d	a3;A	60a,I;S	E,I
A	l2+16(FP),M
K	M,I;Ah	a1;U	a5;a3:A	60a,I;U	a5;a4:A	E,I;a5:A	I,E
A E,r0+24(FP)
V
a6:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn2236(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;A	M,60a;F-16(M),I;A	I,80(E);F	28(J),P;A(P)(H*1),J;B	·_consts+80(SB),P;A(P)(H*1),P;F-12(M),Z;A	P,(H)(Z*1);A	I,P;F-4(M),Z;A	Z,(H)(P*1);A$9242667,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;K	E,$-1;d	a0;B	32(H),E
A	l1+12(FP),G
S$8,G;A$3,(E)(G*1);a0:A	60a,E;A	E,80(H)
V
a1:
V

TEXT ·Fn22362(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22363(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a3;a0:B	32(H),I
A	l0+8(FP),J
F	4(J),M;A(I)(M*1),M;S$76,M;A(I)(M*1),M;K	M,$2;d	a1;Q	E,E;U	a3;a1:F	268(J),M;A$1,(I)(M*1);F	272(J),M;O(I)(M*1),P;t$224,P;AF$1,P;u	R8B,(I)(M*1);B	H,E
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22364(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn22370(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22363(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a3;a0:B	32(H),I
A	l0+8(FP),J
F	4(J),M;A(I)(M*1),M;S$76,M;A(I)(M*1),M;K	M,$2;d	a1;Q	E,E;U	a3;a1:F	268(J),M;A$1,(I)(M*1);F	272(J),M;O(I)(M*1),P;t$224,P;AF$2,P;u	R8B,(I)(M*1);B	H,E
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22364(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn22378(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22363(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a3;a0:B	32(H),I
A	l0+8(FP),J
F	4(J),M;A(I)(M*1),M;S$76,M;A(I)(M*1),M;K	M,$2;d	a1;Q	E,E;U	a3;a1:F	268(J),M;A$3,(I)(M*1);F	272(J),M;O(I)(M*1),P;t$224,P;AF$13,P;u	R8B,(I)(M*1);B	H,E
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22364(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn22379(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22363(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a3;a0:B	32(H),I
A	l0+8(FP),J
F	4(J),M;A(I)(M*1),M;S$76,M;A(I)(M*1),M;K	M,$2;d	a1;Q	E,E;U	a3;a1:F	268(J),M;A$3,(I)(M*1);F	272(J),M;O(I)(M*1),P;t$224,P;AF$15,P;u	R8B,(I)(M*1);B	H,E
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22364(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn22382(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22363(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a3;a0:B	32(H),I
A	l0+8(FP),J
F	4(J),M;A(I)(M*1),M;S$76,M;A(I)(M*1),M;K	M,$2;d	a1;Q	E,E;U	a3;a1:F	268(J),M;A$2,(I)(M*1);F	272(J),M;O(I)(M*1),P;t$224,P;AF$21,P;u	R8B,(I)(M*1);B	H,E
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22364(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn22383(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22363(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a3;a0:B	32(H),I
A	l0+8(FP),J
F	4(J),M;A(I)(M*1),M;S$76,M;A(I)(M*1),M;K	M,$3;d	a1;Q	E,E;U	a3;a1:F	268(J),M;A$4,(I)(M*1);F	272(J),M;O(I)(M*1),P;t$228,P;AF$1,P;u	R8B,(I)(M*1);B	H,E
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22364(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn22388(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22363(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a3;a0:B	32(H),I
A	l0+8(FP),J
F	4(J),M;A(I)(M*1),M;S$76,M;A(I)(M*1),M;K	M,$3;d	a1;Q	E,E;U	a3;a1:F	268(J),M;A$4,(I)(M*1);F	272(J),M;O(I)(M*1),P;t$228,P;AF$2,P;u	R8B,(I)(M*1);B	H,E
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22364(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn22392(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22363(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a3;a0:B	32(H),I
A	l0+8(FP),J
F	4(J),M;A(I)(M*1),M;S$76,M;A(I)(M*1),M;K	M,$3;d	a1;Q	E,E;U	a3;a1:F	268(J),M;A$5,(I)(M*1);F	272(J),M;O(I)(M*1),P;t$228,P;AF$9,P;u	R8B,(I)(M*1);B	H,E
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22364(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn22393(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22363(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;Q	E,E;U	a3;a0:B	32(H),I
A	l0+8(FP),J
F	4(J),M;A(I)(M*1),M;S$76,M;A(I)(M*1),M;K	M,$3;d	a1;Q	E,E;U	a3;a1:F	268(J),M;A$5,(I)(M*1);F	272(J),M;O(I)(M*1),P;t$228,P;AF$11,P;u	R8B,(I)(M*1);B	H,E
A	l2+16(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22364(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn22585(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn22588(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;d	a5;B	32(H),I;F	12(E),M;A(I)(M*1),M;S$-16,M;C	M,G;A$1,P;AH	G,P;L$65793,P;d	a0;K	M,$16;SETLS	CL;O	CL,G;U	a1;a0:Q	G,G;a1:L	G,G;d	a2;F	4(E),G;A$2,(I)(G*1);U	a6;a2:A	E,J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn22587(SB)
B	m+0(FP),G
K	40(G),$0;d	a4;a3:Q	E,E
A E,r0+24(FP)
V
a4:Q	E,E
A E,r0+24(FP)
V
a5:Q	E,E;a6:
A E,r0+24(FP)
V

TEXT ·Fn22599(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	44(J),P;A(H)(P*1),P;L	P,P;d	a0;A$1,G;U	a6;a0:F	8(J),P;A(P)(H*1),P;L	P,P;d	a2;K	P,$1;d	a1;A$1,G;U	a6;a1:F	16(J),G;A(G)(H*1),E
A E,r0+16(FP)
V
a2:
B	E,m+0(FP)
F	12(J),P;A	P,60a;A(P)(H*1),J;A$10,G;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn17205(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a4;L	E,E;d	a3;Q	G,G;U	a6;a3:B	32(H),G;A	60a,I;A(I)(G*1),J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn17216(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a5;a4:Q	E,E
A E,r0+16(FP)
V
a5:L	E,E;AY	CL;O	CL,G;a6:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn22651(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),I;A	H,P;f	I,H;K	H,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F-32(P),H;A	H,80(E);A$264,J;A$9123446,G;A$55,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a3;B	32(H),I
A	l0+8(FP),G
F	112(G),M;A(I)(M*1),M;S$8,M;g	M,I;C(I),I;B	64(H),M;k	M,I;AC	a6;B	56(H),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),I;B	Ty3(SB),J;k	P,J;T	a5;A	E,60a;B(I),M;A	E,J;B	H,E;B	I,H;w$-32;N	M;w$32
B	m+0(FP),I
K	40(I),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	I,H;A	60a,E;U	a4;a3:Q	E,E;a4:S$32,80(H)
A E,r0+16(FP)
V
a5:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn22742(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	128(J),I;A	I,I;AR$0,(H)(I*1);A$4,I;U	a1;a0:S$8,I;a1:F(I)(J*1),P;F	128(P),P;F	3(I),Z;F(I)(J*1),R;F	133(R),R;A	R,R;u	R9B,(H)(R*1);F	2(I),Z;F(I)(J*1),R;F	132(R),R;A	R,R;u	R9B,(H)(R*1);F	1(I),Z;F(I)(J*1),R;F	131(R),R;A	R,R;u	R9B,(H)(R*1);F(I)(J*1),Z;F	130(Z),Z;A	Z,Z;u	SIB,(H)(Z*1);F-4(I),Z;F-1(I),R;F(I)(J*1),W;F	129(W),W;A	W,W;u	R10B,(H)(W*1);F-2(I),R;A	P,P;u	R10B,(H)(P*1);F-3(I),P;F(I)(J*1),R;F	127(R),R;A	R,R;u	R8B,(H)(R*1);F(I)(J*1),P;F	126(P),P;A	P,P;u	R9B,(H)(P*1);K	I,$252;T	a0;A$5,I;Q	P,P;Q	Z,Z;U	a3;a2:S$4,I;a3:F(J)(I*1),R;F	125(R),R;F(G)(P*1),W;A	W,W;O(H)(W*1),W;A	R,R;O(R)(H*1),Y;S	Y,Z;S	W,Z;O	R9B,W;F(W)(J*1),W;F	130(W),W;A	W,W;O(H)(W*1),c;u	R13B,(H)(R*1);u	R12B,(H)(W*1);n	P;F(I)(J*1),R;F	128(R),R;F(I)(J*1),W;F	126(W),W;K	M,P;T	a4;Q	P,P;a4:F(P)(G*1),Y;A	Y,Y;O(H)(Y*1),Y;A	W,W;O(W)(H*1),c;S	c,Z;S	Y,Z;O	R9B,Y;F(Y)(J*1),Y;F	130(Y),Y;A	Y,Y;O(H)(Y*1),X;u	R15B,(H)(W*1);u	R13B,(H)(Y*1);n	P;F(I)(J*1),W;F	127(W),W;K	M,P;T	a5;Q	P,P;a5:F(P)(G*1),Y;A	Y,Y;O(H)(Y*1),Y;A	W,W;O(W)(H*1),c;S	c,Z;S	Y,Z;O	R9B,Y;F(Y)(J*1),Y;F	130(Y),Y;A	Y,Y;O(H)(Y*1),X;u	R15B,(H)(W*1);u	R13B,(H)(Y*1);n	P;K	M,P;T	a6;Q	P,P;a6:F(P)(G*1),W;A	W,W;O(H)(W*1),W;A	R,R;O(R)(H*1),Y;S	Y,Z;S	W,Z;O	R9B,Z;F(Z)(J*1),W;F	130(W),W;A	W,W;O(H)(W*1),c;u	R13B,(H)(R*1);u	R12B,(H)(W*1);n	P;K	M,P;T	a7;Q	P,P;a7:F-5(I),R;K	R,$252;AZ	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	H,56a;F	392(J),H;A	H,52a;S$408,J;Q	G,G;A$76,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB)
A	l0+8(FP),J
F	400(J),H;B$1167088121787636990,I;B	56a,P;B	I,(P)(H*1);A	52a,G;A	G,H;B$-1167088121787636991,I;B	I,(P)(H*1);S$484,J
B	m+0(FP),E
A$92,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
A	l0+8(FP),J
S$576,J
B	m+0(FP),E
A	52a,G;A$92,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
A	l0+8(FP),H
F	104(H),I;B	56a,P;A$16,(P)(I*1);S$668,H;A$-1,(P)(H*1);A$1,E
A E,r0+24(FP)
V

TEXT ·Fn22807(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a0
B	E,m+0(FP)
A	J,l0+8(FP)
S$20,J;B E,(j);A J,8a;N ·gcasmFwdFn20067(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),I
S$12,I;A(I)(H*1),J;A$9130771,G;A$62,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),P
F	4(P),Z;A(Z)(H*1),J;S$8,P;A(P)(H*1),G;A$9130771,M;A$63,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
A$28,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
A$9130771,G;A$73,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn18829(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;a0:
V
a1:
V

TEXT ·Fn22837(SB),$104-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	80(E),Z;A	Z,84a;F-16(Z),W;A	W,80(E);F	108(J),W;A	W,92a;A(W)(H*1),W;F-4(Z),Y;A	Y,88a;A	W,(H)(Y*1);F	116(J),W;A(W)(H*1),W;F	48(J),Y;A(Y)(H*1),R;F	32(J),P;S$-4,Z;A	M,J;A	I,M;A	W,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;N ·gcasmFwdFn22757(SB)
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+24(FP)
V
a0:B	32(H),G;A	88a,J;A(G)(J*1),J;A	92a,I;A	J,(G)(I*1);A	84a,G;A	G,80(H);A$1,E
A E,r0+24(FP)
V

TEXT ·Fn22894(SB),$112-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),M;A	M,76a;F-32(M),H;B	32(E),I;A	H,80(E);F-16(M),H;K	M,$16;d	a0;A	H,80a;F-24(M),H;A	H,84a;B$0,(I)(H*1);S$-24,M;Q	J,J;A$1000,G;B E,(j);A J,8a;B G,16a;A M,24a;N ·gcasmFwdFn37745(SB);C 32a,E
B	m+0(FP),H
B	32(H),I;A	84a,P;B(P)(I*1),P;A	80a,Z;A	Z,R;A	76a,W;F-8(W),Y;B	P,c;z$1,P;B$-8543223759426509416,E;B	H,G;Au	P;z$28,H;Ar$1000000000,H,P;BF	P,c;A	c,P;A$2199023256,c;y	c,P;z$41,P;B	H,(I)(R*1);B	P,(I)(Y*1);B	G,E;A	Z,H;A	W,M;a0:B	I,96a;A	H,80(E);A	H,G;B(I)(G*1),G;B	G,88a;F-8(M),G;B(I)(G*1),E;A$1000,J;B E,(j);B J,8a;N ·gcasmH139(SB);B 16a,E
A	l1+12(FP),G
A	G,G;B	88a,H;Ar$1000,H,H;g	E,H;B$210866760000000,I;g	I,H;Am	X0,X0;CVTSQ2SD	H,X0;AI	·gcf64_4194997000000000(SB),X1;DIVSD	X1,X0;B	96a,H;AI	X0,(H)(G*1);A	76a,G
B	m+0(FP),H
A	G,80(H);Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn22981(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;T	a0;Q	E,E;U	a3;a0:B	32(E),H;F	16(J),I;l(H)(I*1),I;A	I,M;t$514,I;K	I,$514;T	a1;F	18(J),I;O(H)(I*1),I;K	I,$1;d	a5;a1:AQ$0,M;AN	a2;Q	E,E;U	a3;a2:
B	E,m+0(FP)
A$1,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22866(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a4;a3:
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:F	8(J),G;A(H)(G*1),E
A E,r0+16(FP)
V

TEXT ·Fn23023(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),M
q	AL,(E);AK	G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn23021(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;T	a3;B	32(H),I
A	l0+8(FP),M
S$100,M
A	l1+12(FP),P
F(P)(P*4),J;AH$3,J;S(I)(M*1),J;F-23(J),M;O(I)(M*1),M;F-40(J),P;L$144,M;T	a0;F-24(J),G;AR$4,(I)(G*1);A	P,G
B	l2+16(FP),H
B	H,(I)(G*1);U	a3;a0:B	H,E;A	P,J
B	l2+16(FP),G
B E,(j);A J,8a;B G,16a;N ·gcasmFwdFn22916(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn23063(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	J,H;g	32(E),H;O(H),H;L	H,H;d	a2;K	H,$1;T	a0;A$4,E;U	a1;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
B E,(j);A J,8a;N ·gcasmFwdFn23068(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;L	E,E;T	a1;B	G,E
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),M
A	l3+20(FP),I
Q	P,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn23065(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a3;a1:
A E,r0+24(FP)
V
a2:Q	P,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn23065(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+24(FP)
V
a4:
A E,r0+24(FP)
V

TEXT ·Fn23110(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	10(J),H;l(G)(H*1),H;AQ$9,H;AZ	a0;Q	G,G;U	a3;a0:
B	E,m+0(FP)
A	H,44a;A	J,H;A(G)(H*1),J;A	J,40a;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;A	44a,G;AQ$2,G;AZ	a1;A	40a,G;S	E,G;U	a2;a1:A	40a,G;F(E)(G*1),H;A	H,44a;F(G)(E*1),J;F	1(J),J
B	m+0(FP),E
B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;A	44a,G;F(G)(E*1),G;F	1(G),G;a2:n	G;a3:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn23152(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	16(J),M;O(I)(M*1),M;L	M,M;d	a1;Q	H,H;U	a2;a1:F	24(J),M;B	·_consts+952(SB),P;g	I,P;C(P),P;B	64(E),Z;A(I)(M*1),J;k	Z,P;AC	a5;B	56(E),I;v$4,P;B(I)(P*1),M;B	8(I)(P*1),H;B	Ty4(SB),I;k	M,I;T	a4
B	E,m+0(FP)
A	G,l1+12(FP)
B(H),I;Q	G,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a3;B	32(I),G;L	E,E;AS	DL;O	DL,H;B	I,E;B	G,I
A	l1+12(FP),G
a2:A	G,G;A	H,(I)(G*1);S$32,80(E);Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V
a4:B	M,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn23171(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;F	64(J),M;A(M)(I*1),M;A	M,P;A(P)(I*1),P;L	P,P;d	a2;F	13(J),Z;O(Z)(I*1),Z;L	Z,Z;T	a1;S$32,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty4(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),I;A	M,J;A$1,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a0;B	32(I),I
A	l0+8(FP),J
U	a1;a0:
V
a1:F	18(J),E;O(E)(I*1),G;K	G,$5;d	a2;u$1,(I)(E*1);a2:F	12(J),E;O(I)(E*1),E;F	19(J),G;u	AL,(I)(G*1)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);AB	E,E

TEXT ·Fn23204(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	16(J),I;l(H)(I*1),I;F	12(M),P;A(P)(H*1),E;F	52(J),P;A(P)(H*1),P;S$40,P;A(P)(H*1),P;f	I,E;S$-4,P;T	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	H,16a;A	I,12a;A	E,8a;A	P,4a;N ·gcasmH84(SB);A	8a,E
A	l1+12(FP),G
B	16a,H
A	l0+8(FP),J
A	12a,I
A	l2+16(FP),M
A	4a,P;a0:L	P,P;d	a1;S$14,J;l(J)(H*1),J;F	16(M),Z;F	8(M),R;S$18,M;B	H,W;Q	H,H;DIVL	P;S	I,H;K	J,H;AM	I,H;AR	H,(W)(Z*1);A(R)(W*1),J;S	J,H;f	G,H;F	4(H),G;AR	G,(W)(M*1)
V
a1:N	Tdiv(SB);AB	E,E

TEXT ·Fn23287(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),G
B	32(E),H;k	G,$127;AC	a2;k	G,$16383;AC	a1;B$72057594037927935,I;k	G,I;Ah	a0;A	80(E),I;F-13(I),M;Q	E,E;A$1,P;U	a5;a0:F	8(J),I;u	CL,(H)(I*1);B	G,I;r$8,G;AF$128,G;F	7(J),M;u	CL,(H)(M*1);B	I,G;r$15,I;AF$128,I;F	6(J),M;u	SIB,(H)(M*1);B	G,I;r$22,G;AF$128,G;F	5(J),M;u	CL,(H)(M*1);B	I,G;z$29,I;AF$128,I;F	4(J),M;u	SIB,(H)(M*1);B	G,I;z$36,G;AF$128,G;F	3(J),M;u	CL,(H)(M*1);B	I,G;z$43,I;AF$128,I;F	2(J),M;u	SIB,(H)(M*1);B	G,I;z$50,G;AF$128,G;F	1(J),M;u	CL,(H)(M*1);z$57,I;AF$128,I;A	J,G;u	SIB,(H)(G*1);A$9,E;U	a3;a1:B	G,I;t$127,G;F	1(J),M;u	CL,(H)(M*1);r$7,I;AF$128,I;A	J,G;u	SIB,(H)(G*1);A$2,E
A E,r0+24(FP)
V
a2:A	J,J;u	CL,(H)(J*1);A$1,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V
a4:n	P;n	M;A	G,E;B	Z,G;a5:B	G,Z;AF$128,G;F(E)(I*1),R;F-10(R),R;A	R,R;u	CL,(H)(R*1);F	1(E),G;z$7,Z;Aj	Z,Z;T	a4;F-10(I),Z;O(H)(Z*1),R;t$127,R;u	R10B,(H)(Z*1);A	P,Z;t$3,P;K	Z,$4;AZ	a6;Q	R,R;U	ac;a6:Q	M,M;a7:S	M,J;F(E)(I*1),I;F-10(I),I;U	a9;a8:AK	P;n	J;AK	I;a9:A	I,M;O(H)(M*1),M;A	J,Z;u	DIB,(H)(Z*1);K	P,$1;T	a8;aa:A	G,E;U	a3;ab:S$-4,M;A	W,Z;ac:F(J)(R*1),W;F	3(M),Y;A	Y,Y;O(H)(Y*1),Y;A	W,W;u	R12B,(H)(W*1);F	2(M),W;A	W,W;O(H)(W*1),W;F(R)(J*1),Y;F	1(Y),Y;A	Y,Y;u	R11B,(H)(Y*1);F	1(M),W;A	W,W;O(H)(W*1),W;F(J)(R*1),Y;F	2(Y),Y;A	Y,Y;u	R11B,(H)(Y*1);A	M,W;O(H)(W*1),W;F(J)(R*1),Y;F	3(Y),Y;A	Y,Y;u	R11B,(H)(Y*1);S$4,R;A	Z,W;t$-4,Z;K	Z,R;T	ab;L	P,P;d	aa;A	R,M;At	R;F(E)(R*1),E;F	1(E),E;U	a7

TEXT ·Fn23319(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	4(J),I;A(H)(I*1),I;A	J,J;A(J)(H*1),J;F	4(I),M;A	J,(H)(M*1);F	24(I),J;O(J)(H*1),J;AQ$1,J;AN	a0;F	17(I),J;O(H)(J*1),J;L	G,G;AY	DIB;O	DIB,M;K	J,M;d	a0;A$8,E;U	a1;a0:F	18(I),J;g	H,J;S$17,I;g	I,H;K	G,$2;AS(J);L	G,G;AY(H);Q	E,E;a1:
A E,r0+16(FP)
V

TEXT ·Fn23406(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	8(J),I;F	16(J),P;B(H)(P*1),Z;B(H)(I*1),I;A	M,R;AP(R)(Z*1),W;k	I,W;AC	a1;L	M,M;d	a0;B	H,64a;A	P,52a;B	R,56a;F	4(J),I;A(H)(I*1),H;F(H)(Z*1),J;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);B	64a,H;A	52a,P;B	56a,R;a0:g	R,(H)(P*1)
V
a1:
B	E,m+0(FP)
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn23379(SB)
B	m+0(FP),H
K	40(H),$0;d	a2
V
a2:
V

TEXT ·Fn23443(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);A$72,G;B E,(j);A J,8a;B G,16a;N ·gcasmFwdFn22872(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;T	a2
A	l1+12(FP),G
L	G,G;d	a3;B	H,E
A	l0+8(FP),J
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn22853(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;F	12(E),H;B$0,(G)(H*1);A	E,H;B$17179869185,J;B	J,(G)(H*1);F	20(E),H;A$0,(G)(H*1);F	8(E),H
A	l1+12(FP),J
A	J,(G)(H*1);a3:
A E,r0+16(FP)
V

TEXT ·Fn2347(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),M
C l3+28(FP),I
B	32(E),H;A	J,W;B	W,96a;A(W)(H*1),J;F	16(J),W;A(W)(H*1),H;S$20,J;Aj$128,G;A$0,I;A$3,W;Af	W,I;A	H,G;A$1,M;Q	P,P;A	P,Z;A	P,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;N ·gcasmFwdFn8957(SB);C 40a,E
B	m+0(FP),H
K	40(H),$0;T	a0;A	E,92a;B	H,E
A	l0+8(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:Q	E,E
A E,r0+32(FP)
V
a1:B	32(G),G;B	96a,H;A	92a,J;A	J,(G)(H*1);F	4(J),H;A(H)(G*1),H
A	l0+8(FP),J
S$8,J;L$64,H;A$262,H;A$6,I;s	I,H;A	H,(G)(J*1);Q	E,E
A E,r0+32(FP)
V

TEXT ·Fn23521(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;F-16(M),I;A	I,80(E);A	G,P;O(H)(P*1),P;K	P,$169;T	a0;F	40(G),P;A(H)(P*1),P;L	P,P;T	a0
B	E,m+0(FP)
A	M,52a;A	J,P;A(P)(H*1),J;F	8(G),P;A(P)(H*1),P;A	I,Z;A	P,(H)(Z*1);A$9553300,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn22913(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	52a,M;a0:A	M,80(E);Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn23895(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	8(J),I;A(I)(H*1),I;F	16(I),P;g	H,P;AG(P),P;L	P,P;AD	a0;F	8(I),G;A(G)(H*1),G;U	a1;a0:
A	M,l2+16(FP)
A$16,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn23012(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),I
A	l0+8(FP),J
A	l2+16(FP),M
A	E,G;B	I,H
B	m+0(FP),E
a1:L	G,G;d	a2;S$8,G;A(H)(G*1),I;L	I,I;T	a2;A	G,44a;A	M,G;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn22988(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H;A	44a,I;A	E,(H)(I*1);L	E,E;T	a2;B	G,E
A	l0+8(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn22993(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;a2:
V
a3:
V

TEXT ·Fn23946(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	H,48a;A$28167216,J;Q	G,G;A$100,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);B	·_consts+960(SB),H;B	48a,I;A$1,(I)(H*1);B	·_consts+968(SB),H;A$10,(I)(H*1);B	·_consts+976(SB),H;A(H)(I*1),H;B	·_consts+984(SB),P;L	H,H;AS	DL;O	DL,H;A	H,(I)(P*1);B	·_consts+992(SB),H;A(H)(I*1),H;A$0,E;s	E,H;B	·_consts+1000(SB),P;A	H,(I)(P*1)
A E,r0+16(FP)
V

TEXT ·Fn24161(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	100(J),I;A(I)(H*1),I;L	I,I;d	a0;S$96,J;A(J)(H*1),J;U	a2;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:A	I,M;A(H)(M*1),M;K	M,J;d	a3;S$12,I;A(I)(H*1),I;L	I,I;T	a2;Q	E,E;U	a1;a3:F	4(I),J;A(J)(H*1),I;L	G,G;T	a4;A	I,E;U	a1;a4:B$0,(H)(J*1);A	I,E;U	a1

TEXT ·Fn24277(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;A	J,G;A(G)(E*1),H;L	H,H;d	a0;F	8(J),I;A(I)(E*1),M;U	a2;a0:F	4(J),G;A$0,(E)(G*1)
V
a1:A	H,M;A	Z,H;a2:A	H,P;A(P)(E*1),Z;A	M,(E)(P*1);L	Z,Z;T	a1;A	H,(E)(I*1);A$0,(E)(G*1);U	a0

TEXT ·Fn24280(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	4(J),H;A(H)(G*1),H;L	H,H;T	a0;Q	G,G;U	a4;a0:F	8(J),I;A(I)(G*1),I;L	I,I;d	a1;Q	G,G;U	a4;a1:F	16(J),I;A(I)(G*1),I;S$20,J;A(J)(G*1),J;K	J,I;AC	a2;Q	G,G;U	a4;a2:AN	a3;A$1,G;U	a4;a3:F	12(H),J;A(J)(G*1),J;S$4,H;A(H)(G*1),G;K	G,J;SETLS	CL;O	CL,G;a4:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn24293(SB),$40-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
A	80(E),R;A	96(E),W;A	R,Y;f	W,R;K	R,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),R;F-32(Y),W;A	W,80(E);F	4(J),W;A(W)(R*1),J;L	J,J;d	a1;A	J,W;A(R)(W*1),W;S$32,W;g	W,R;C(R),R;B	64(E),W;k	W,R;AC	a4;B	56(E),W;v$4,R;B(W)(R*1),Y;B	8(W)(R*1),H;B	Ty11(SB),R;k	Y,R;T	a3
B	E,m+0(FP)
B(H),R;N	R
B	m+0(FP),R
K	40(R),$0;d	a2;Q	E,E
A E,r0+32(FP)
V
a1:A	Z,G;A$0,(R)(G*1);B	E,R;A$56,E;a2:S$32,80(R)
A E,r0+32(FP)
V
a3:B	Y,E;B	R,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn24294(SB),$40-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),Z;A	96(E),R;A	Z,W;f	R,Z;K	Z,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),Z;F-32(W),R;A	R,80(E);F	4(J),R;A(R)(Z*1),J;L	J,J;d	a1;A	J,R;A(Z)(R*1),R;S$36,R;g	R,Z;C(Z),Z;B	64(E),R;k	R,Z;AC	a4;B	56(E),R;v$4,Z;B(R)(Z*1),W;B	8(R)(Z*1),H;B	Ty10(SB),Z;k	W,Z;T	a3
B	E,m+0(FP)
B(H),Z;N	Z
B	m+0(FP),Z
K	40(Z),$0;d	a2;Q	E,E
A E,r0+32(FP)
V
a1:A	P,G;A$0,(Z)(G*1);B	E,Z;A$55,E;a2:S$32,80(Z)
A E,r0+32(FP)
V
a3:B	W,E;B	Z,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn24310(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	4(J),H;F	16(J),I;S$12,J;A(H)(E*1),M;A	G,(E)(H*1);O(E)(I*1),H;A(E)(J*1),J;U	a1;a0:A	I,G;a1:F	16(G),I;u	DL,(E)(I*1);F	12(G),I;A	J,(E)(I*1);S$4,G;A(G)(E*1),I;L	I,I;T	a0;A	M,(E)(G*1)
V

TEXT ·Fn24316(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
q	AL,(E);L	J,J;d	a0
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
A	P,l4+24(FP)
A	Z,l5+28(FP)
B	32(E),R;Q	H,H;U	a2;a0:Q	E,E
A E,r0+32(FP)
V
a1:A	W,J;a2:A	J,W;A(W)(R*1),W;S$40,W;A(W)(R*1),W;K	W,$16107;d	a4;B	64(E),R;C	W,W;k	R,W;AC	a9;B	56(E),R;v$4,W;B(R)(W*1),Y;B	8(R)(W*1),H;B	Ty10(SB),R;k	Y,R;T	a8;A	J,36a;B(H),R;A	I,M;A	P,I;A	Z,P;N	R
B	m+0(FP),Z
K	40(Z),$0;T	a7;B	32(Z),R
A	l2+16(FP),W
L	W,W;d	a3
A	l1+12(FP),G
A	36a,J
A	l3+20(FP),I
A	W,M
A	l4+24(FP),P
A	l5+28(FP),Z
A	E,H
B	m+0(FP),E
U	a4;a3:L	E,E;T	a5
A	l1+12(FP),G
A	36a,J
A	l3+20(FP),I
A	W,M
A	l4+24(FP),P
A	l5+28(FP),Z
A	E,H
B	m+0(FP),E
a4:F	4(J),W;A(W)(R*1),W;L	W,W;T	a1;U	a6;a5:A	E,H;a6:A	H,E
A E,r0+32(FP)
V
a7:Q	E,E
A E,r0+32(FP)
V
a8:B	Y,E;B	R,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);AB	E,E

TEXT ·Fn24398(SB),$72-32
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;AH$4,M;F(M)(G*1),I;F	224(I),I;A	I,I;B(H)(I*1),P;Aj	P,P;T	a0;Q	H,H;U	a5;a0:F	256(G),P;B(P)(H*1),H;Aj	H,H;AW	a1;Q	H,H;U	a5;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,36a;B	I,56a;B	H,48a;S$1096,J;A	J,32a;B E,(j);A J,8a;N ·gcasmFwdFn25425(SB)
B	m+0(FP),G
B	32(G),G;A	32a,H;A	H,H;B(H)(G*1),H;B	56a,I;BF(G)(I*1),H;B$9223372036854774,I;k	I,H;AD	a2;B$9223372036854775807,G;U	a4;a2:B$-9223372036854774,I;k	I,H;Aa	a3;B$-9223372036854775808,G;U	a4;a3:B	H,40a
A	l0+8(FP),H
S$1104,H;A(G)(H*1),E
A	l1+12(FP),H
A	36a,I;F(I)(H*1),H;F	232(H),H;A	H,H;f(G)(H*1),E;A$1000,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;B	40a,G;Ar$1000,G,G;C	E,H;g	H,G;a4:B	48a,H;B	H,J;BF	G,H;k	G,J;B$-1,G;CMOVQEQ	G,H;a5:B	H,E
B E,r0+24(FP)
V

TEXT ·Fn24403(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	168(J),I;A(I)(H*1),I;L	I,I;d	a0;A	I,G;U	a4;a0:F	180(J),I;A(I)(H*1),I;L	I,I;d	a1;A	I,G;U	a4;a1:K	G,$1;T	a2;F	24(J),G;A(G)(H*1),G;L	G,G;T	a4;A$20,E;U	a3;a2:F	16(J),G;A(G)(H*1),G;L	G,G;T	a4;A$12,E;a3:F(E)(J*1),G;A	G,G;A(G)(H*1),I;A	I,G;a4:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn24425(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	444(M),P;A(H)(P*1),P;L	P,P;d	a0;Q	E,E;U	a5;a0:
B	E,m+0(FP)
F	440(M),P;A(H)(P*1),P;L$1048580,P;T	a2
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
F	8(I),H;A	M,J;A	H,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn24427(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;d	a1;Q	E,E;U	a5;a1:B	32(H),P;B	H,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),M
B	P,H;a2:A	I,P;n(H)(P*1);Q	I,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn24422(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+24(FP)
V
a4:A$1,E;a5:
A E,r0+24(FP)
V

TEXT ·Fn24429(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	M,M;d	a0;B	32(E),H;F(M)(J*1),I;F-1(I),I;U	a3;a0:Q	E,E;a1:
A E,r0+24(FP)
V
a2:AK	I;a3:K	J,I;Ah	a4;A	I,M;O(H)(M*1),M;O	CL,P;K	M,P;T	a2;A	I,E;U	a1;a4:Q	E,E;U	a1

TEXT ·Fn24435(SB),$32-12
D
B m+0(FP),E
B	32(E),I;g	·_consts+1008(SB),I;C(I),I;B	64(E),M;k	M,I;AC	a5;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty4(SB),J;k	P,J;T	a4
B	E,m+0(FP)
B(H),I;A$1,J;A$1032,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a0;L	E,E;d	a1;B	32(I),G;Q	H,H;U	a3;a0:Q	E,E
A E,r0+8(FP)
V
a1:
A E,r0+8(FP)
V
a2:S$16,H;a3:F(H)(E*1),J;F(H)(E*1),I;F	8(I),I;A	I,I;A$0,(G)(I*1);F(H)(E*1),I;F	12(I),I;A	I,I;A$0,(G)(I*1);A	J,J;B$0,(G)(J*1);K	H,$992;T	a2;F	1008(E),H;B$9223372036854775807,J;B	J,(G)(H*1);U	a1;a4:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);AB	E,E

TEXT ·Fn24698(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;d	a5;B	32(E),I;F	48(J),M;B	·_consts+1016(SB),P;g	I,P;C(P),P;B	64(E),Z;A(I)(M*1),J;k	Z,P;AC	a9;B	56(E),I;v$4,P;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a8
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,28a;B(H),G;N	G
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;A	28a,M;A$0,(I)(M*1)
A	l1+12(FP),J
L	J,J;T	a0;Q	E,E;U	a4;a0:B	·_consts+1024(SB),P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a7;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty2(SB),I;k	Z,I;T	a6;B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(G),G;A	28a,H;A	E,(G)(H*1);L	E,E;d	a3;Q	E,E;U	a4;a3:A$27,E;a4:
A E,r0+16(FP)
V
a5:A$43,E
A E,r0+16(FP)
V
a6:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);AB	E,E

TEXT ·Fn24699(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;d	a5;B	32(E),I;F	56(J),M;B	·_consts+1016(SB),P;g	I,P;C(P),P;B	64(E),Z;A(I)(M*1),J;k	Z,P;AC	a9;B	56(E),I;v$4,P;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a8
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,28a;B(H),G;N	G
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;A	28a,M;A$0,(I)(M*1)
A	l1+12(FP),J
L	J,J;T	a0;Q	E,E;U	a4;a0:B	·_consts+1024(SB),P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a7;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty2(SB),I;k	Z,I;T	a6;B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(G),G;A	28a,H;A	E,(G)(H*1);L	E,E;d	a3;Q	E,E;U	a4;a3:A$27,E;a4:
A E,r0+16(FP)
V
a5:A$43,E
A E,r0+16(FP)
V
a6:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);AB	E,E

TEXT ·Fn24700(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;d	a5;B	32(E),I;F	52(J),M;B	·_consts+1016(SB),P;g	I,P;C(P),P;B	64(E),Z;A(I)(M*1),J;k	Z,P;AC	a9;B	56(E),I;v$4,P;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a8
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,28a;B(H),G;N	G
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;A	28a,M;A$0,(I)(M*1)
A	l1+12(FP),J
L	J,J;T	a0;Q	E,E;U	a4;a0:B	·_consts+1024(SB),P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a7;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty2(SB),I;k	Z,I;T	a6;B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(G),G;A	28a,H;A	E,(G)(H*1);L	E,E;d	a3;Q	E,E;U	a4;a3:A$27,E;a4:
A E,r0+16(FP)
V
a5:A$43,E
A E,r0+16(FP)
V
a6:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);AB	E,E

TEXT ·Fn24784(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;F	300(J),M;A(M)(I*1),P;L	P,P;d	a0
A	J,l0+8(FP)
A	M,44a;U	a3;a0:F	304(J),G;A$0,(I)(G*1);S$288,J;B E,(j);A J,8a;N ·gcasmFwdFn25153(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
V
a1:
V
a2:
A	l0+8(FP),J
a3:A	P,Z;A(Z)(I*1),Z;A	Z,(I)(M*1);B	·_consts+1016(SB),Z;g	Z,I;C(I),I;B	64(E),Z;k	Z,I;AC	a5;B	56(E),Z;v$4,I;B(Z)(I*1),R;B	8(Z)(I*1),H;B	Ty6(SB),I;k	R,I;T	a4;B(H),G;A	P,J;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;A	44a,M;A(M)(I*1),P;L	P,P;T	a2
A	l0+8(FP),J
U	a0;a4:B	R,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);AB	E,E

TEXT ·Fn2479(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	28(J),I;A(I)(H*1),P;L	P,P;d	a1
A	J,l0+8(FP)
A	I,60a;F	32(J),Z;A(Z)(H*1),M;L	M,M;d	a0;A	Z,56a;F	36(J),G;A	P,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn11217(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),H;A	56a,I;A$0,(H)(I*1);A	60a,I;A(I)(H*1),P;a0:A	P,J;A$3,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11207(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),G;A	60a,H;A$0,(G)(H*1)
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn24803(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
F	1392(J),H;g	32(E),H;B$-1,(H);A	80(E),G;A	G,52a;F-32(G),H;A	H,60a;A	H,80(E);S$-16,G;A$26781864,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn37733(SB);C 16a,E;L	E,E;T	a0
B	m+0(FP),G
B	32(G),G;B	G,72a;A	52a,H;F-16(H),I;S$-8,H;A(H)(G*1),E;B(I)(G*1),G;B	G,64a;A$1000,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;A	52a,I;B	72a,G;A	E,M;B	64a,H
B	m+0(FP),E
U	a1;a0:
B	m+0(FP),E
A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn37732(SB);C 16a,E
B	m+0(FP),E
B	32(E),G;A	60a,H;A	H,H;A	52a,I;F-24(I),M;B(H)(G*1),H;A(M)(G*1),M;a1:
A	l0+8(FP),J
F	1096(J),P;F	1104(J),Z;A	M,(G)(Z*1);A	P,M;B	H,(G)(M*1);A	I,80(E);A	P,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn24804(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a4;B	32(H),I
A	l0+8(FP),P
F	1564(P),Z;O(I)(Z*1),Z;L$17,Z;T	a4;A	E,56a;S$280,P;A(P)(I*1),J;B	H,E;A$9843598,G;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn24731(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	56a,E;a4:
A E,r0+16(FP)
V

TEXT ·Fn24909(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),H;A	H,56a;S$-16,H;A	H,60a;F	16(J),I;g	32(E),I;A	H,80(E);A(I),J;A$8746239,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;T	a0;A$2,E;U	a2;a0:B	32(H),P
A	l2+16(FP),Z
S$4,Z;A(P)(Z*1),Z;A	60a,I;A	I,R;A	Z,(P)(R*1)
A	l0+8(FP),J
A	E,G;A$8635152,M;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn24833(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:A	56a,G;A	G,80(H)
A E,r0+24(FP)
V

TEXT ·Fn24932(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
A	M,l2+16(FP)
F-32(I),G;A	G,80(E);A	M,J;B E,(j);A J,8a;N ·gcasmFwdFn24838(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I
A	l2+16(FP),M
F	120(M),P;B	·_consts+1016(SB),Z;g	I,Z;C(Z),Z;B	64(E),R;A(I)(P*1),J;k	R,Z;AC	a6;B	56(E),I;v$4,Z;B(Z)(I*1),R;B	8(Z)(I*1),H;B	Ty6(SB),I;k	R,I;T	a5;A	P,44a;B(H),G;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;A	44a,M;A$0,(I)(M*1);B	·_consts+1016(SB),M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a4;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty6(SB),J;k	P,J;T	a3;B(H),G
A	l2+16(FP),J
w$-16;N	G;w$16
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
V
a2:S$32,80(G)
V
a3:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	R,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn24945(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),H;A	H,56a;S$-16,H;A	H,60a;F	16(J),I;g	32(E),I;A	H,80(E);A(I),J;A$8746280,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;T	a0;A$2,E;U	a2;a0:B	32(H),P
A	l2+16(FP),Z
S$4,Z;A(P)(Z*1),Z;A	60a,I;A	I,R;A	Z,(P)(R*1)
A	l0+8(FP),J
A	E,G;A$8635152,M;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn24833(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:A	56a,G;A	G,80(H)
A E,r0+24(FP)
V

TEXT ·Fn24973(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	P,76a;F-16(P),H;A	H,80(E);AK	P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn25035(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;A	76a,J;U	a1;a0:B	32(H),G;A	76a,J;F-1(J),I;O(G)(I*1),I;AQ$0,I;AN	a1
A	l0+8(FP),I
S$277,I;l(G)(I*1),M;AF$32,M;AR	M,(G)(I*1);a1:A	J,80(H)
A E,r0+24(FP)
V
a2:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn24994(SB),$32-12
D
B m+0(FP),E
B	32(E),I;g	·_consts+1008(SB),I;C(I),I;B	64(E),M;k	M,I;AC	a3;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty4(SB),J;k	P,J;T	a2
B	E,m+0(FP)
B(H),I;A$1,J;A$28,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a1;L	E,E;d	a0;B	32(I),G;F	24(E),H;AR$0,(G)(H*1);F	16(E),H;B$-1,(G)(H*1);F	8(E),H;B$8589934592,J;B	J,(G)(H*1);F	4(E),H;F	24(E),J;A	J,(G)(H*1);A	E,H;F	16(E),J;A	J,(G)(H*1);a0:
A E,r0+8(FP)
V
a1:Q	E,E
A E,r0+8(FP)
V
a2:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a3:N	Tbnd(SB);AB	E,E

TEXT ·Fn25063(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B E,(j);N ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a1;L	E,E;d	a3;A	E,60a;A	E,J;B	G,E;A$24236444,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17991(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;T	a0;B	H,E;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn17985(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;A$2,E
A E,r0+24(FP)
V
a0:B	H,E;A	60a,J
A	l1+12(FP),G
A	l2+16(FP),M
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17992(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a1;A	60a,J
A	l0+8(FP),G
Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn17994(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a1;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn17985(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:Q	E,E
A E,r0+24(FP)
V
a3:A$27,E
A E,r0+24(FP)
V

TEXT ·Fn25073(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
A	M,l2+16(FP)
F-32(I),G;A	G,80(E);A	M,J;B E,(j);A J,8a;N ·gcasmFwdFn24838(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I
A	l2+16(FP),M
F	112(M),P;B	·_consts+1016(SB),Z;g	I,Z;C(Z),Z;B	64(E),R;A(I)(P*1),J;k	R,Z;AC	a6;B	56(E),I;v$4,Z;B(Z)(I*1),R;B	8(Z)(I*1),H;B	Ty6(SB),I;k	R,I;T	a5;A	P,44a;B(H),G;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;A	44a,M;A$0,(I)(M*1);B	·_consts+1016(SB),M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a4;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty6(SB),J;k	P,J;T	a3;B(H),G
A	l2+16(FP),J
w$-16;N	G;w$16
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
V
a2:S$32,80(G)
V
a3:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	R,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn25090(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),H;A	H,56a;S$-16,H;A	H,60a;F	16(J),I;g	32(E),I;A	H,80(E);A(I),J;A$8746156,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;T	a0;A$2,E;U	a2;a0:B	32(H),P
A	l2+16(FP),Z
S$4,Z;A(P)(Z*1),Z;A	60a,I;A	I,R;A	Z,(P)(R*1)
A	l0+8(FP),J
A	E,G;A$8635152,M;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn24833(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:A	56a,G;A	G,80(H)
A E,r0+24(FP)
V

TEXT ·Fn25105(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	M,M;d	a0;B	32(E),E;F-1(M),H;U	a2;a0:
V
a1:n	J;n	G;AK	H;a2:A	G,I;O(E)(I*1),M;B	·_consts+1032(SB),P;S	P,M;O(E)(M*1),M;A	J,P;u	DIB,(E)(P*1);O(E)(I*1),I;L	I,I;d	a0;L	H,H;T	a1;U	a0

TEXT ·Fn25106(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	M,M;d	a0;B	32(E),E;F-1(M),H;U	a2;a0:
V
a1:n	J;n	G;AK	H;a2:A	G,I;O(E)(I*1),M;B	·_consts+1040(SB),P;S	P,M;O(E)(M*1),M;A	J,P;u	DIB,(E)(P*1);O(E)(I*1),I;L	I,I;d	a0;L	H,H;T	a1;U	a0

TEXT ·Fn25133(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;S$488,J;A(J)(H*1),J;L	J,J;d	a0;U	a2;a0:Q	E,E;a1:
A E,r0+24(FP)
V
a2:A	J,I;A(H)(I*1),I;L	I,I;d	a3;L	G,G;T	a4;a3:A	I,P;AF	G,I;L	I,I;AS	SIB;O	SIB,I;L	M,M;AY	R9B;O	R9B,Z;t	Z,I;U	ad;a4:A	I,P;O(P)(H*1),P;L	M,M;T	a5;A	M,E;A	G,Z;U	aa;a5:L	P,P;T	a6;A	M,E;A	G,Z;U	aa;a6:F	1(I),Z;A	G,E;A	M,R;U	a8;a7:n	Z;A	W,M;a8:B	·_consts+1032(SB),W;S	W,P;O(P)(H*1),P;A	G,Y;O(Y)(H*1),Y;S	Y,W;O(W)(H*1),W;K	W,P;T	ac;A	Z,P;O(P)(H*1),P;n	G;F-1(M),W;L	P,P;d	a9;K	M,$1;T	a7;A	E,Z;A	W,M;A	R,E;U	aa;a9:A	E,Z;A	W,M;A	R,E;aa:L	M,M;T	ab;A	Z,G;A	E,M;A	I,P;A$1,I;U	ad;ab:B	·_consts+1032(SB),M;S	M,P;O(P)(H*1),P;A	G,G;O(G)(H*1),G;S	M,G;O(G)(H*1),G;K	G,P;AS	CL;O	CL,G;A	E,M;A	I,P;A	G,I;A	Z,G;U	ad;ac:A	E,G;A	R,M;A	I,P;Q	I,I;ad:L	I,I;d	ae;F(M)(P*1),I;A	I,I;O(I)(H*1),I;t$254,I;K	I,$58;d	af;ae:S$4,J;A(J)(H*1),J;L	J,J;T	a2;U	a0;af:A	P,E;U	a1

TEXT ·Fn25155(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;A	G,H;r$6,G;F	4(J),I;A(I)(E*1),I;K	I,G;AC	a0;A	J,I;A(E)(I*1),I;F(I)(G*8),I;A	I,I;B(E)(I*1),M;S$8,J;A	H,H;BTSQ	H,M;B	M,(E)(I*1);A(J)(E*1),H;K	H,G;AC	a0;A	G,(E)(J*1);a0:
V

TEXT ·Fn25229(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	I,56a;F-16(I),H;A	H,68a;B	32(E),P;A	H,80(E);Q	M,M;U	a1;a0:B	32(E),P;F	1(H),M;A	64a,G;S$2,G;A	68a,H
A	l0+8(FP),J
a1:A	M,60a;A	G,64a;F(J)(M*1),Z;A	Z,Z;O(P)(Z*1),Z;A	H,R;A	Z,(P)(R*1);A	G,J;A$3,G;A$8432604,M;A	H,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn24725(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a2;A	60a,H;K	H,$31;T	a0;A	56a,G;A	G,80(E)
V
a2:
V

TEXT ·Fn25257(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),G;A	96(E),H;A	G,I;f	H,G;B	32(E),H;K	G,$65536;AD	a0;N Hp6(SB);U	a5;a0:F-32(I),G;A	G,80(E);L	M,M;d	a1
B	E,m+0(FP)
A	M,l2+16(FP)
F	272(M),G;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn25070(SB)
B	m+0(FP),E
K	40(E),$0;T	a2
A	l2+16(FP),J
S$276,J;B E,(j);A J,8a;N ·gcasmFwdFn25153(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),I;g	·_consts+1016(SB),I;C(I),I;B	64(E),M;k	M,I;AC	a4;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),J;k	P,J;T	a3;B(H),G
A	l2+16(FP),J
w$-16;N	G;w$16
B	m+0(FP),G
K	40(G),$0;T	a2;B	G,E;a1:S$32,80(E)
V
a2:
V
a3:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:U	a5

TEXT ·Fn25343(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);A	J,H;AF	G,J;L	J,J;d	a3;L	H,H;d	a2;L	G,G;d	a1;B	32(E),J;F	4(H),I;A(I)(J*1),I;F	4(G),M;A(J)(M*1),M;K	M,I;T	a0;A	H,H;A	G,G;A(H)(J*1),H;A(G)(J*1),G;L	I,I;T	a7;Q	E,E;U	a5;a0:Q	E,E;U	a4;a1:Q	E,E;U	a4;a2:Q	E,E;U	a4;a3:A$1,E;a4:
A E,r0+16(FP)
V
a5:L	E,E;AS	CL;O	CL,E;U	a4;a6:AK	I;n	H;n	G;a7:A	H,M;O(M)(J*1),M;A	G,P;O(P)(J*1),P;K	P,M;T	a8;K	I,$1;T	a6;Q	E,E;U	a5;a8:f	P,M;A	M,E;U	a5

TEXT ·Fn25405(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	G,$-1;d	a4;B	32(E),I;g	·_consts+1048(SB),I;C(I),I;B	64(E),M;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),I;F	1(G),J;w$-24;N	I;w$24
B	m+0(FP),G
B	32(G),I;K	40(G),$0;T	a3;L	E,E;d	a1
A	l1+12(FP),M
L	M,M;d	a0;A	E,52a;B	I,56a;A	E,J;B	G,E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	52a,E;B	56a,I
A	l1+12(FP),M
a0:F(E)(M*1),G;A	G,G;u$0,(I)(G*1);U	a2;a1:Q	E,E;a2:
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);AB	E,E

TEXT ·Fn25446(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	G,G;g	32(E),G;A(G),J;B E,(j);A J,8a;N ·gcasmFwdFn2322(SB);C 16a,E;A	E,44a
A	l1+12(FP),G
S$5,G;A	G,G
B	m+0(FP),E
g	32(E),G;A(G),J;B E,(j);A J,8a;N ·gcasmFwdFn2322(SB);C 16a,E
B	m+0(FP),G
B	32(G),G
A	l1+12(FP),H
S$3,H;l(G)(H*1),H
A	l0+8(FP),I
F	4(I),M;t$2147483647,E;A	E,(G)(M*1);F	10(I),M;AR$0,(G)(M*1);F	8(I),M;AR	H,(G)(M*1);A	I,H;A	44a,I;r$8,I;A	I,(G)(H*1)
V

TEXT ·Fn25481(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	48(J),I;A(H)(I*1),I;F	1332(G),M;L	I,I;d	a0;F	92(I),P;O(H)(P*1),P;L	P,P;T	a0;F	328(G),P;A(H)(P*1),H;K	H,I;d	a0
A	J,l0+8(FP)
A	M,32a;A	I,36a;A	I,J;A	M,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25462(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	32a,J;A	36a,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25566(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
A	32a,M;a0:A	J,G;A	M,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25566(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn25512(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);S$1332,J;A	J,48a;A$96,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25565(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;d	a3;A	E,52a;B	32(H),I;F	85(E),M;B$0,(I)(M*1);F	80(E),M;B$0,(I)(M*1);F	72(E),M;B$0,(I)(M*1);F	64(E),M;B$0,(I)(M*1);F	56(E),M;B$0,(I)(M*1);F	16(E),M;u$0,(I)(M*1);F	12(E),M
A	l2+16(FP),P
A	P,(I)(M*1);F	10(E),M;AR$0,(I)(M*1);F	9(E),M;u$0,(I)(M*1);F	8(E),M;u$8,(I)(M*1);F	4(E),M
A	l1+12(FP),P
A	P,(I)(M*1);A	E,M;A$4,(I)(M*1)
A	l0+8(FP),J
A	E,G;B	H,E;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25482(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;L	E,E;d	a2;A	E,44a;B	H,E;A	48a,J;A	52a,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25566(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+24(FP)
V
a1:A	44a,E
A E,r0+24(FP)
V
a2:Q	E,E
A E,r0+24(FP)
V
a3:A$-901,E
A E,r0+24(FP)
V

TEXT ·Fn25593(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	340(J),H;S$336,J;A(J)(G*1),J;A(H)(G*1),I;L	J,J;T	a1;a0:F	1(I),J;A	J,(G)(H*1);A	I,E
A E,r0+16(FP)
V
a1:F	28(J),M;A(M)(G*1),M;A	J,J;A(J)(G*1),J;K	I,M;AU	M,I;L	J,J;T	a1;U	a0

TEXT ·Fn25603(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;A	80(E),M;A	M,72a;F-16(M),I;A	I,80(E);F-8(M),I;A	I,76a;B$0,(H)(I*1);S$-8,M;Q	J,J;A$1000000000,G;B E,(j);A J,8a;B G,16a;A M,24a;N ·gcasmFwdFn37745(SB);C 32a,E
B	m+0(FP),H
B	32(H),I;A	76a,P;B(I)(P*1),I;z$1,I;B$-8543223759426509416,E;B	H,G;Au	I;A	72a,I;A	I,80(G);z$28,H;B	H,80a;U	a2;a0:A$-39,E
A E,r0+16(FP)
V
a1:B	H,G;a2:B	G,E
A	l0+8(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn25596(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a5;K	E,$-37;T	a4;B	32(G),H
A	l0+8(FP),I
F	76(I),M;A(H)(M*1),J;F	96(J),M;A(H)(M*1),H;L	H,H;d	a3;B	G,E;B	80a,G;B E,(j);A J,8a;B G,16a;N ·gcasmFwdFn25744(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a5;L	E,E;d	a1;U	a4;a3:A$-37,E
A E,r0+16(FP)
V
a4:
A E,r0+16(FP)
V
a5:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn25665(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:F-32(P),I;A	I,80(E);L	G,G;T	a1;B	E,I;U	a3;a1:A	G,I;A(M)(I*1),P;L	P,P;T	a2;B	E,I;U	a3;a2:F	12(J),Z;g	Z,M;C(M),M;B	64(E),Z;k	Z,M;AC	a6;B	56(E),Z;v$4,M;B(Z)(M*1),R;B	8(Z)(M*1),H;B	Ty3(SB),M;k	R,M;T	a5
B	E,m+0(FP)
B	I,24a;B(H),I;A	J,G;A	P,J;N	I
B	m+0(FP),I
K	40(I),$0;T	a4;B	32(I),G;B	24a,H;A$0,(G)(H*1);a3:S$32,80(I);Q	E,E
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	R,E;B	M,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn2570(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn2571(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;A	E,48a;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn25709(SB),$104-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
C l6+32(FP),R
C l7+36(FP),W
A	80(E),G;A	G,88a;S$-32,G;A	G,92a;A	G,80(E);A	G,J;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn25708(SB);C 40a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;B	32(H),G;A	88a,J;F-24(J),I;A(G)(I*1),I
A	l1+12(FP),M
F	8(M),P;A	I,(G)(P*1);A	92a,I;A	I,I;B(G)(I*1),I;A	M,M;B	I,(G)(M*1);L	E,E;U	a1;a0:A	88a,J;a1:A	J,80(H);AY	CL;O	CL,E
A E,r0+40(FP)
V
a2:Q	E,E
A E,r0+40(FP)
V

TEXT ·Fn25711(SB),$104-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
C l6+32(FP),R
C l7+36(FP),W
A	80(E),G;A	G,88a;S$-16,G;A	G,92a;A	G,80(E);A	G,J;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn25710(SB);C 40a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a0;B	32(H),G;A	88a,J;F-8(J),I;A(G)(I*1),I
A	l1+12(FP),M
F	8(M),P;A	I,(G)(P*1);A	92a,I;A	I,I;B(G)(I*1),I;A	M,M;B	I,(G)(M*1);L	E,E;U	a1;a0:A	88a,J;a1:A	J,80(H);AY	CL;O	CL,E
A E,r0+40(FP)
V
a2:Q	E,E
A E,r0+40(FP)
V

TEXT ·Fn25726(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a9;a0:F-32(P),I;A	I,80(E);L	G,G;d	a3
B	E,m+0(FP)
A	G,I;A(M)(I*1),I;L	I,I;d	a1;F	12(J),P;g	P,M;C(M),M;B	64(E),P;k	P,M;AC	a8;B	56(E),P;v$4,M;B(M)(P*1),Z;B	8(M)(P*1),H;B	Ty3(SB),M;k	Z,M;T	a7
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),M;A	J,G;A	I,J;N	M
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),M
A	l1+12(FP),G
A	l0+8(FP),J
a1:F	12(J),I;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a6;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty3(SB),I;k	P,I;T	a5;B(H),I;A	J,M;A	G,J;A	M,G;N	I
B	m+0(FP),I
K	40(I),$0;d	a4;a2:
V
a3:B	E,I;a4:S$32,80(I)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:B	Z,E;B	M,J;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:U	a9

TEXT ·Fn2576(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn2577(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;A	E,48a;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn25769(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;B	32(E),H;K	G,$65536;AD	a0;N Hp6(SB);U	a5;a0:F-32(I),G;A	G,80(E);L	J,J;d	a1
B	E,m+0(FP)
A	J,l0+8(FP)
F	36(J),G;F	32(J),I;g	H,I;A(H)(G*1),G;A	G,44a;C(I),G;B	G,48a;B E,(j);A J,8a;N ·gcasmFwdFn25779(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	64(E),I;B	48a,M;k	I,M;AC	a4;B	56(E),I;v$4,M;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty3(SB),J;k	P,J;T	a3;B(H),I;A	44a,J
A	l0+8(FP),G
w$-16;N	I;w$16
B	m+0(FP),I
K	40(I),$0;T	a2;B	I,E;a1:S$32,80(E)
V
a2:
V
a3:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:U	a5

TEXT ·Fn25783(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);K	M,$8;AC	a0;A$8,M;U	a1;a0:L	M,M;d	a4;a1:K	G,$7;Ah	a3;F(M)(G*1),H;F-8(G),I;AO	I;K	H,$8;Ak	I,M;L	M,M;d	a2;B	32(E),H;S	G,J;S$24778200,G;U	a7;a2:Q	E,E;U	a5;a3:A$-1,E
A E,r0+24(FP)
V
a4:A$-1,E
A E,r0+24(FP)
V
a5:
A E,r0+24(FP)
V
a6:AK	M;n	J;n	G;a7:A	J,I;O(I)(H*1),I;A	G,P;O(P)(H*1),P;K	P,I;T	a8;K	M,$1;T	a6;Q	E,E;U	a5;a8:f	P,I;A	I,E;U	a5

TEXT ·Fn25802(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
F-1(J),H;K	H,$253;Ah	a5;A	J,H;Am	X0,X0;CVTSQ2SD	H,X0;AI	·gcf64_406fe00000000000(SB),X2;DIVSD	X2,X0;Am	X1,X1;Aq	G,X1;AI	·gcf64_3ee4f8b588e368f1(SB),X2;Aw	X2,X1;B E,(j);AI X0,8a;AI X1,16a;N ·gcasmFwdFn37887(SB);AI 24a,X0;AI	·gcf64_406fe00000000000(SB),X2;Aw	X2,X0;AI	·gcf64_3fe0000000000000(SB),X2;BG	X2,X0;O	Sse41(SB),G;L	G,G;d	a0;ROUNDSD$1,X0,X0;U	a1;a0:AI X0,(j);N ·gcasmMathFloor(SB);AI 8a,X0;a1:Am	X1,X1;Ag	X1,X0;AC	a3;AI	·gcf64_41f0000000000000(SB),X1;Ag	X1,X0;AZ	a2;A$-1,G;U	a4;a2:CVTTSD2SQ	X0,G;U	a4;a3:Q	G,G;a4:A	G,J;a5:O	BL,E
A E,r0+16(FP)
V

TEXT ·Fn25808(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:
B	E,m+0(FP)
F-32(P),I;A	I,80(E);L	J,J;d	a1;F	180(J),I;A(M)(I*1),I;L	I,I;T	a2;a1:A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn25809(SB)
B	m+0(FP),G
K	40(G),$0;d	a5;U	a3;a2:B	64(E),M;C	I,I;k	M,I;AC	a7;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty3(SB),I;k	P,I;T	a6;B(H),I;w$-16;N	I;w$16
B	m+0(FP),I
K	40(I),$0;d	a4;a3:
V
a4:B	I,G;a5:S$32,80(G)
V
a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:U	a8

TEXT ·Fn25824(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:F-32(P),I;A	I,80(E);L	J,J;T	a1;B	E,I;U	a4;a1:L	G,G;T	a2;B	E,I;U	a4;a2:
B	E,m+0(FP)
F	760(J),I;A(M)(I*1),I;L	I,I;d	a3;B	64(E),M;C	I,I;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty3(SB),I;k	P,I;T	a5;B(H),I;w$-16;N	I;w$16
B	m+0(FP),I
K	40(I),$0;d	a4
V
a3:A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),I
a4:S$32,80(I)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn25827(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(P),I;A	I,80(E);L	J,J;d	a1;F	756(J),I;A(M)(I*1),I;L	I,I;T	a2;a1:A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),I
U	a3;a2:B	64(E),M;C	I,I;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty4(SB),I;k	P,I;T	a5;B(H),I;w$-24;N	I;w$24
B	m+0(FP),I
K	40(I),$0;T	a4;a3:S$32,80(I)
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn25836(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(Z),P;A	P,80(E);F	192(J),P;A(I)(P*1),I;L	I,I;d	a1;B	64(E),P;C	I,I;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty0(SB),I;k	Z,I;T	a4;B(H),I;w$-16;N	I;w$16
B	m+0(FP),I
K	40(I),$0;T	a2;S$32,80(I)
V
a1:A$8721713,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn25806(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;N Hp6(SB);U	a3;a2:
V
a3:U	a3;a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn2584(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn2585(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;A	E,48a;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn2588(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn2589(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;A	E,48a;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn25905(SB),$40-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
q	AL,(E);L	J,J;d	a0;B	32(E),H;F	196(J),P;A	G,(H)(P*1);F	480(J),P;F	188(J),Z;F	192(J),R;L	I,I;A$16688,W;s	I,W;A	W,(H)(P*1);L	M,M;A$16689,I;s	M,I;A	I,(H)(Z*1);A(H)(R*1),I;L	I,I;d	a0
B	E,m+0(FP)
A$0,(H)(R*1);A$8908608,G;B E,(j);A J,8a;A G,12a;N ·Fn25808(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;a0:
V
a1:
V

TEXT ·Fn25921(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	8(G),H;A$0,(E)(H*1);A	G,H;B$0,(E)(H*1);K	J,$2;T	a0;A$4,H;U	a2;a0:K	J,$3;d	a1;K	J,$4;T	a3;A$1,(E)(H*1);a1:F	4(G),H;A$1,(E)(H*1);A$8,H;a2:S	H,G;A	G,G;A$1,(E)(G*1);a3:
V

TEXT ·Fn25944(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	48(J),H;A$0,(E)(H*1);F	12(J),H;A$1,(E)(H*1);F	40(J),H;B$1,(E)(H*1);A	G,H;A(E)(H*1),H;A	J,I;A	H,(E)(I*1);S$4,G;B(E)(G*1),G;F	16(J),H;B$0,(E)(H*1);F	24(J),H;B$0,(E)(H*1);F	32(J),H;B$0,(E)(H*1);F	4(J),H;B	G,(E)(H*1)
V

TEXT ·Fn2595(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn2596(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;A	E,48a;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn25965(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	12(J),H;A(H)(G*1),H;L	H,H;T	a0;A$1,G;U	a3;a0:F	168(J),H;A(H)(G*1),H;L	H,H;d	a1;A$1,G;U	a3;a1:F	8(J),H;A(G)(H*1),H;K	H,$825259617;d	a2;K	H,$1684632167;d	a2;A$1,G;U	a3;a2:F	140(J),H;A(H)(G*1),G;L	G,G;AY	CL;O	CL,G;a3:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn25967(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	8(J),I;A(I)(H*1),I;L	I,I;d	a0;A	J,J;A	G,G;A(J)(H*1),J;A(G)(H*1),G;U	a3;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:AK	I;S$72,J;a3:A	J,M;A(H)(M*1),M;K	M,G;d	a4;K	I,$1;T	a2;Q	E,E;U	a1;a4:A	J,E;U	a1

TEXT ·Fn26111(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);F	3(J),H;A	H,H;g$-2147418112,H;NEGQ	H;A	G,I;k	I,H;AC	a0;Q	J,J;U	a2;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F(G)(J*1),J;F	3(J),J;B E,(j);A J,8a;N ·gcasmFwdFn38022(SB);C 16a,E;L	E,E;T	a1;Q	J,J;U	a2;a1:
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),H
F(E)(H*1),J;F	3(J),J;AO	H;t	H,J;F-4(J),H;A	H,H;A	E,(G)(H*1);a2:A	J,E
A E,r0+16(FP)
V

TEXT ·Fn26118(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	12(J),M;A(M)(I*1),M;L	M,M;d	a2;F	16(J),P;F	20(J),Z;B	64(E),R;C	M,M;A(P)(I*1),P;A(Z)(I*1),G;k	R,M;AC	a5;B	56(E),I;v$4,M;B(I)(M*1),Z;B	8(I)(M*1),H;B	Ty4(SB),I;k	Z,I;T	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),I;A	P,J;N	I
B	m+0(FP),I
K	40(I),$0;T	a1;B	32(I),G
A	l0+8(FP),H
S$24,H;L	E,E;AS	AL;O	AL,E;AF	E,(G)(H*1);U	a3;a1:
V
a2:B	E,I;a3:S$32,80(I)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn26126(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
L	J,J;A$0,E;Ac	J,E;K	G,$10;d	a1;K	G,$12;T	a0;K	E,$4095;A$4095,G;Ay	G,E
A E,r0+16(FP)
V
a0:K	E,$255;A$255,G;Ay	G,E
A E,r0+16(FP)
V
a1:K	E,$1023;A$1023,G;Ay	G,E
A E,r0+16(FP)
V

TEXT ·Fn26172(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
K	G,J;AD	a2;AH$4,G;F(J)(J*2),H;F(J)(H*4),H;K	H,G;Aa	a1;F(J)(J*4),H;F(J)(H*2),H;K	H,G;AW	a0;A$24782624,E
A E,r0+16(FP)
V
a0:F(J)(J*8),H;K	H,G;A$24783648,E;A$24784672,G;Ac	G,E
A E,r0+16(FP)
V
a1:A$24781600,E
A E,r0+16(FP)
V
a2:A$24780560,E
A E,r0+16(FP)
V

TEXT ·Fn26181(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;F	80(J),I;A(H)(I*1),I;L	I,I;d	a0;F	76(J),I;A(I)(H*1),I;L	I,I;d	a0;F-4(I),G;A	G,G;A(G)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),J
a0:F	68(J),I;A(I)(H*1),I;L	I,I;d	a1;A	I,48a;F	8(I),G;A(G)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn26114(SB);A	48a,G;S$12,G
B	m+0(FP),E
g	32(E),G;A(G),J;B E,(j);A J,8a;N ·gcasmFwdFn26114(SB)
B	m+0(FP),E
A	48a,J;B E,(j);A J,8a;N ·gcasmFwdFn26114(SB)
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),J
a1:F	72(J),I;A(I)(H*1),I;L	I,I;d	a2;A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn26114(SB)
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),J
a2:F	144(J),I;A(H)(I*1),H;L	H,H;d	a3;A	I,52a;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn26107(SB)
B	m+0(FP),E
B	32(E),G;A	52a,H;A$0,(G)(H*1)
A	l0+8(FP),J
a3:Q	G,G;A$148,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB)
V
a4:
V

TEXT ·Fn26189(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),E;A	M,H;A(E)(H*1),H;L	H,H;T	a0;A	G,H;A$0,(E)(H*1);F	4(J),H;A(E)(H*1),H;S$-128,H;AO	H;U	a2;a0:F	4(M),H;A(H)(E*1),H;A	J,I;A(E)(I*1),I;A	G,M;A	I,(E)(M*1);L	H,H;T	a1;Q	H,H;U	a2;a1:F	4(J),H;A(E)(H*1),H;F(I)(H*1),H;F-128(H),H;AO	H;a2:S$4,G;A	H,(E)(G*1)
V

TEXT ·Fn2631(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	32(J),H;A(H)(G*1),H;F	16(H),J;A(J)(G*1),I;L	I,I;AD	a0;A$-1,H;U	a3;a0:F	8(H),M;A(M)(G*1),M;K	M,I;AW	a1;A$-1,H;U	a3;a1:F	4(H),M;A(M)(G*1),M;K	M,I;AW	a2;A$-1,H;U	a3;a2:A	H,H;A(H)(G*1),H;S	I,H;A	H,H;n	I;O(G)(H*1),H;A	I,(G)(J*1);a3:A	H,E
A E,r0+16(FP)
V

TEXT ·Fn26404(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),E;A$32,H;U	a1;a0:F	24(M),I;B(E)(I*1),I;F	24(J),P;B	I,(E)(P*1);F	16(M),I;B(E)(I*1),I;F	16(J),P;B	I,(E)(P*1);F	8(M),I;B(I)(E*1),I;F	8(J),P;B	I,(E)(P*1);A	M,I;B(E)(I*1),I;A	J,P;B	I,(E)(P*1);S	G,J;AK	H;a1:L	H,H;T	a0
V

TEXT ·Fn26408(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;A$16,H;U	a1;a0:F	24(M),I;B(E)(I*1),I;F	24(J),P;B	I,(E)(P*1);F	16(M),I;B(E)(I*1),I;F	16(J),P;B	I,(E)(P*1);F	8(M),I;B(I)(E*1),I;F	8(J),P;B	I,(E)(P*1);A	M,I;B(E)(I*1),I;A	J,P;B	I,(E)(P*1);F(J)(G*2),J;AK	H;a1:L	H,H;T	a0
V

TEXT ·Fn26416(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),E;A$16,H;U	a1;a0:F	24(M),I;B(E)(I*1),I;F	24(J),P;B	I,(E)(P*1);F	16(M),I;B(E)(I*1),I;F	16(J),P;B	I,(E)(P*1);F	8(M),I;B(I)(E*1),I;F	8(J),P;B	I,(E)(P*1);A	M,I;B(E)(I*1),I;A	J,P;B	I,(E)(P*1);S	G,J;AK	H;a1:L	H,H;T	a0
V

TEXT ·Fn26417(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),E;A$64,H;U	a1;a0:F	24(M),I;B(E)(I*1),I;F	24(J),P;B	I,(E)(P*1);F	16(M),I;B(E)(I*1),I;F	16(J),P;B	I,(E)(P*1);F	8(M),I;B(I)(E*1),I;F	8(J),P;B	I,(E)(P*1);A	M,I;B(E)(I*1),I;A	J,P;B	I,(E)(P*1);S	G,J;AK	H;a1:L	H,H;T	a0
V

TEXT ·Fn26422(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),E;A$8,H;U	a1;a0:F	24(M),I;B(E)(I*1),I;F	24(J),P;B	I,(E)(P*1);F	16(M),I;B(E)(I*1),I;F	16(J),P;B	I,(E)(P*1);F	8(M),I;B(I)(E*1),I;F	8(J),P;B	I,(E)(P*1);A	M,I;B(E)(I*1),I;A	J,P;B	I,(E)(P*1);S	G,J;AK	H;a1:L	H,H;T	a0
V

TEXT ·Fn26428(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;A$8,H;U	a1;a0:F	24(M),I;B(E)(I*1),I;F	24(J),P;B	I,(E)(P*1);F	16(M),I;B(E)(I*1),I;F	16(J),P;B	I,(E)(P*1);F	8(M),I;B(I)(E*1),I;F	8(J),P;B	I,(E)(P*1);A	M,I;B(E)(I*1),I;A	J,P;B	I,(E)(P*1);F(J)(G*2),J;AK	H;a1:L	H,H;T	a0
V

TEXT ·Fn26429(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;A$32,H;U	a1;a0:F	24(M),I;B(E)(I*1),I;F	24(J),P;B	I,(E)(P*1);F	16(M),I;B(E)(I*1),I;F	16(J),P;B	I,(E)(P*1);F	8(M),I;B(I)(E*1),I;F	8(J),P;B	I,(E)(P*1);A	M,I;B(E)(I*1),I;A	J,P;B	I,(E)(P*1);F(J)(G*2),J;AK	H;a1:L	H,H;T	a0
V

TEXT ·Fn26434(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;A$4,H;U	a1;a0:F	24(M),I;B(E)(I*1),I;F	24(J),P;B	I,(E)(P*1);F	16(M),I;B(E)(I*1),I;F	16(J),P;B	I,(E)(P*1);F	8(M),I;B(I)(E*1),I;F	8(J),P;B	I,(E)(P*1);A	M,I;B(E)(I*1),I;A	J,P;B	I,(E)(P*1);F(J)(G*2),J;AK	H;a1:L	H,H;T	a0
V

TEXT ·Fn26462(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),E;Q	H,H;U	a1;a0:F(I)(H*1),M;A	M,M;O(E)(M*1),M;B$72340172838076673,P;y	P,M;F	8(J),Z;B	M,(E)(Z*1);A	J,Z;B	M,(E)(Z*1);S	G,J;n	H;a1:K	H,$64;T	a0
V

TEXT ·Fn265(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);F	28(J),M;A(I)(M*1),M;L	M,M;T	a1;F	16(J),M;A(M)(I*1),J;F	20(J),M;A(M)(I*1),M;S$56,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a5;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a4;A	J,44a;B(H),G;w$-16;N	G;w$16
B	m+0(FP),G
K	40(G),$0;T	a3;A	44a,J;S$-16,J;A	E,H;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn261(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;U	a2;a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;B	G,H;a2:S$32,80(H)
V
a3:
V
a4:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn2650(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),I;A	G,M;g	M,I;C(I),I;B	64(E),P;k	P,I;AC	a8;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty2(SB),I;k	Z,I;T	a7
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	M,24a;B(H),I;A	G,J;N	I
B	m+0(FP),G
K	40(G),$0;T	a1;K	E,$-1;T	a0;Q	E,E;U	a4;a0:B	32(G),I
A	l0+8(FP),M
A	M,M;AH$8,E;A	E,(I)(M*1);B	24a,P;g	P,I;C(I),I;B	64(G),P;k	P,I;AC	a6;B	56(G),P;v$4,I;B(I)(P*1),E;B	8(I)(P*1),H;B	Ty2(SB),J;k	E,J;T	a5;B	M,24a;B(H),I;B	G,E
A	l1+12(FP),J
N	I
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:K	E,$-1;T	a3;Q	E,E;U	a4;a3:B	32(G),G;B	24a,H;S	E,(G)(H*1);A$1,E;a4:
A E,r0+16(FP)
V
a5:B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);AB	E,E

TEXT ·Fn2664(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;A$1,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn2665(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(H),M;k	M,I;AC	a6;B	56(H),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),I;B	Ty6(SB),M;k	P,M;T	a5;A	E,48a;B(I),G;B	H,E;B	I,H;w$-24;N	G;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	M,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn2670(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	32(M),I;g	H,I;A	G,P;AI(H)(P*1),X0;A	M,P;AI(H)(P*1),X1;S$8,G;AI(H)(G*1),X2;F	16(M),G;AI(H)(G*1),X3;A	J,G;F	40(M),P;g	H,P;F	8(M),Z;S$24,M;S$8,J;Aw	X0,X1;Aw	X2,X3;BG	X1,X3;BG(I),X3;AI	X3,(H)(G*1);AI(H)(Z*1),X1;AI(H)(M*1),X3;Aw	X0,X1;Aw	X2,X3;BG	X1,X3;BG(P),X3;AI	X3,(H)(J*1);A$1,E
A E,r0+24(FP)
V

TEXT ·Fn2677(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn2678(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;A	E,48a;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn26775(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;L	G,G;d	a3;F	155(J),G;O(G)(H*1),G;AQ$7,G;AN	a0;Q	G,G;U	a2;a0:F	16(J),G;g	H,G;AJ(G),G;L	G,G;Aa	a1;Q	G,G;U	a2;a1:F	3(J),G;O(G)(H*1),G;S$-9,G;O	CL,G;K	G,$3;Al	CL;O	CL,G;a2:A	G,E
A E,r0+16(FP)
V
a3:F	2(J),G;O(G)(H*1),G;S$-9,G;O	CL,G;K	G,$3;Al	CL;O	CL,E
A E,r0+16(FP)
V

TEXT ·Fn2679(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),M;S$-16,M;A	M,H;g	32(E),H;A	M,80(E);A	G,(H);A$4,J;A$9740302,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn2709(SB)
B	m+0(FP),E
K	40(E),$0;T	a3
A	l0+8(FP),H
L	H,H;T	a0;Q	H,H;U	a1;a0:B	32(E),I;S$184,H;A(I)(H*1),H;a1:L	H,H;T	a2;A$3,J;A$9808257,G;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn2709(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;A$99,J;B E,(j);A J,8a;N ·gcasmFwdFn37793(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;N Hp6(SB);U	a5;a2:A	H,J;A$1,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn14365(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;N Hp6(SB);U	a4;a3:
V
a4:U	a4;a5:U	a5

TEXT ·Fn26816(SB),$160-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;F	1(J),R;A$4,Z;U	a1;a0:A	R,148a;A	Z,132a;A	I,W;O(H)(W*1),J;A	M,W;O(H)(W*1),G;F-3(R),W;A	W,116a;A	W,W;O(H)(W*1),M;F-2(R),W;A	W,112a;A	W,W;O(H)(W*1),I;F-1(R),W;A	W,108a;A	W,W;O(H)(W*1),P;A	R,R;O(H)(R*1),Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26810(SB);C 32a,E
A	l4+24(FP),H
A	H,H
B	m+0(FP),R
g	32(R),H;O(H),G;A	E,J;A	116a,M;A	112a,I;A	108a,P;A	148a,Z;B	R,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),H;A	148a,R
A	l1+12(FP),G
S	G,R;A	132a,Z;AK	Z
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),M
A	l4+24(FP),P
a1:L	Z,Z;T	a0;F(J)(G*4),R;F	1(R),R;A$4,Z;U	a3;a2:A	R,144a;A	Z,128a;A	I,W;O(H)(W*1),J;A	M,W;O(H)(W*1),G;F-3(R),W;A	W,104a;A	W,W;O(H)(W*1),M;F-2(R),W;A	W,100a;A	W,W;O(H)(W*1),I;F-1(R),W;A	W,96a;A	W,W;O(H)(W*1),P;A	R,R;O(H)(R*1),Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26810(SB);C 32a,E
A	l4+24(FP),H
A	H,H
B	m+0(FP),R
g	32(R),H;O(H),G;A	E,J;A	104a,M;A	100a,I;A	96a,P;A	144a,Z;B	R,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),H;A	144a,R
A	l1+12(FP),G
S	G,R;A	128a,Z;AK	Z
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),M
A	l4+24(FP),P
a3:L	Z,Z;T	a2;F(J)(G*8),R;F	1(R),R;A$4,Z;U	a5;a4:A	R,140a;A	Z,124a;A	I,W;O(H)(W*1),J;A	M,W;O(H)(W*1),G;F-3(R),W;A	W,92a;A	W,W;O(H)(W*1),M;F-2(R),W;A	W,88a;A	W,W;O(H)(W*1),I;F-1(R),W;A	W,84a;A	W,W;O(H)(W*1),P;A	R,R;O(H)(R*1),Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26810(SB);C 32a,E
A	l4+24(FP),H
A	H,H
B	m+0(FP),R
g	32(R),H;O(H),G;A	E,J;A	92a,M;A	88a,I;A	84a,P;A	140a,Z;B	R,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),H;A	140a,R
A	l1+12(FP),G
S	G,R;A	124a,Z;AK	Z
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),M
A	l4+24(FP),P
a5:L	Z,Z;T	a4;F(G)(G*2),R;F(J)(R*4),R;F	1(R),R;A$4,J;U	a7;a6:A	R,136a;A	J,120a;A	I,W;O(H)(W*1),J;A	M,W;O(H)(W*1),G;F-3(R),W;A	W,80a;A	W,W;O(H)(W*1),M;F-2(R),W;A	W,76a;A	W,W;O(H)(W*1),I;F-1(R),W;A	W,72a;A	W,W;O(H)(W*1),P;A	R,R;O(H)(R*1),Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26810(SB);C 32a,E
A	l4+24(FP),H
A	H,H
B	m+0(FP),R
g	32(R),H;O(H),G;A	E,J;A	80a,M;A	76a,I;A	72a,P;A	136a,Z;B	R,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26811(SB)
B	m+0(FP),E
B	32(E),H;A	136a,R
A	l1+12(FP),G
S	G,R;A	120a,J;AK	J
A	l3+20(FP),I
A	l2+16(FP),M
A	l4+24(FP),P
a7:L	J,J;T	a6
V

TEXT ·Fn26825(SB),$0-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
C l6+32(FP),R
C l7+36(FP),W
f	I,M;F	1(M),H;f	P,Z;F	1(Z),M;f	I,G;n	G;f	P,R;F	1(R),Z;f	I,J;n	J;f	P,W;F	1(W),I;K	H,$3;Al	DL;O	DL,E;K	M,$3;Al	DL;O	DL,H;t	H,E;K	G,$3;Al	CL;O	CL,G;t	G,E;K	Z,$3;Al	CL;O	CL,G;t	G,E;K	J,$3;Al	CL;O	CL,G;t	G,E;K	I,$3;Al	CL;O	CL,G;t	G,E;AO	E
A E,r0+40(FP)
V

TEXT ·Fn26829(SB),$264-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;F-3(J),Y;A$4,Z;U	a1;a0:A	Y,152a;A	Z,136a;A	I,c;O(H)(c*1),J;A	M,c;O(H)(c*1),G;A	Y,c;O(H)(c*1),M;A	M,252a;F	1(Y),c;A	c,120a;A	c,c;O(H)(c*1),I;A	I,248a;F	2(Y),c;A	c,116a;A	c,c;O(H)(c*1),P;A	P,244a;F	3(Y),c;A	c,112a;A	c,c;O(H)(c*1),Z;A	Z,240a;F	4(Y),c;A	c,108a;A	c,c;O(H)(c*1),R;A	R,236a;S$5,Y;A	Y,104a;A	Y,Y;O(H)(Y*1),W;A	W,232a;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn26818(SB);C 40a,E;A	E,168a
A	l4+24(FP),H
A	H,H
B	m+0(FP),E
g	32(E),H;O(H),H;A	H,228a;A	252a,J;A	248a,G;A	244a,M;A	240a,I;A	236a,P;A	232a,Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26819(SB);C 32a,E;A	104a,H;A	H,48a;A	168a,J;A	228a,G;A	E,M;A	152a,I;A	120a,P;A	116a,Z;A	112a,R;A	108a,W
B	m+0(FP),E
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;A 48a,Y;A Y,40a;N ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),H;A	152a,Y
A	l1+12(FP),G
S	G,Y;A	136a,Z;AK	Z
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),M
A	l4+24(FP),P
a1:L	Z,Z;T	a0;F(J)(G*4),Y;F-3(Y),Y;A$4,Z;U	a3;a2:A	Y,148a;A	Z,132a;A	I,c;O(H)(c*1),J;A	M,c;O(H)(c*1),G;A	Y,c;O(H)(c*1),M;A	M,252a;F	1(Y),c;A	c,100a;A	c,c;O(H)(c*1),I;A	I,248a;F	2(Y),c;A	c,224a;A	c,c;O(H)(c*1),P;A	P,244a;F	3(Y),c;A	c,220a;A	c,c;O(H)(c*1),Z;A	Z,240a;F	4(Y),c;A	c,216a;A	c,c;O(H)(c*1),R;A	R,236a;S$5,Y;A	Y,212a;A	Y,Y;O(H)(Y*1),W;A	W,232a;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn26818(SB);C 40a,E;A	E,164a
A	l4+24(FP),H
A	H,H
B	m+0(FP),E
g	32(E),H;O(H),H;A	H,228a;A	252a,J;A	248a,G;A	244a,M;A	240a,I;A	236a,P;A	232a,Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26819(SB);C 32a,E;A	212a,H;A	H,48a;A	164a,J;A	228a,G;A	E,M;A	148a,I;A	100a,P;A	224a,Z;A	220a,R;A	216a,W
B	m+0(FP),E
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;A 48a,Y;A Y,40a;N ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),H;A	148a,Y
A	l1+12(FP),G
S	G,Y;A	132a,Z;AK	Z
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),M
A	l4+24(FP),P
a3:L	Z,Z;T	a2;F(J)(G*8),Y;F-3(Y),Y;A$4,Z;U	a5;a4:A	Y,144a;A	Z,128a;A	I,c;O(H)(c*1),J;A	M,c;O(H)(c*1),G;A	Y,c;O(H)(c*1),M;A	M,252a;F	1(Y),c;A	c,208a;A	c,c;O(H)(c*1),I;A	I,248a;F	2(Y),c;A	c,204a;A	c,c;O(H)(c*1),P;A	P,244a;F	3(Y),c;A	c,200a;A	c,c;O(H)(c*1),Z;A	Z,240a;F	4(Y),c;A	c,196a;A	c,c;O(H)(c*1),R;A	R,236a;S$5,Y;A	Y,192a;A	Y,Y;O(H)(Y*1),W;A	W,232a;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn26818(SB);C 40a,E;A	E,160a
A	l4+24(FP),H
A	H,H
B	m+0(FP),E
g	32(E),H;O(H),H;A	H,228a;A	252a,J;A	248a,G;A	244a,M;A	240a,I;A	236a,P;A	232a,Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26819(SB);C 32a,E;A	192a,H;A	H,48a;A	160a,J;A	228a,G;A	E,M;A	144a,I;A	208a,P;A	204a,Z;A	200a,R;A	196a,W
B	m+0(FP),E
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;A 48a,Y;A Y,40a;N ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),H;A	144a,Y
A	l1+12(FP),G
S	G,Y;A	128a,Z;AK	Z
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),M
A	l4+24(FP),P
a5:L	Z,Z;T	a4;F(G)(G*2),Y;F(J)(Y*4),Y;F-3(Y),Y;A$4,J;U	a7;a6:A	Y,140a;A	J,124a;A	I,c;O(H)(c*1),J;A	M,c;O(H)(c*1),G;A	Y,c;O(H)(c*1),M;A	M,252a;F	1(Y),c;A	c,188a;A	c,c;O(H)(c*1),I;A	I,248a;F	2(Y),c;A	c,184a;A	c,c;O(H)(c*1),P;A	P,244a;F	3(Y),c;A	c,180a;A	c,c;O(H)(c*1),Z;A	Z,240a;F	4(Y),c;A	c,176a;A	c,c;O(H)(c*1),R;A	R,236a;S$5,Y;A	Y,172a;A	Y,Y;O(H)(Y*1),W;A	W,232a;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn26818(SB);C 40a,E;A	E,156a
A	l4+24(FP),H
A	H,H
B	m+0(FP),E
g	32(E),H;O(H),H;A	H,228a;A	252a,J;A	248a,G;A	244a,M;A	240a,I;A	236a,P;A	232a,Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn26819(SB);C 32a,E;A	172a,H;A	H,48a;A	156a,J;A	228a,G;A	E,M;A	140a,I;A	188a,P;A	184a,Z;A	180a,R;A	176a,W
B	m+0(FP),E
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;A 48a,Y;A Y,40a;N ·gcasmFwdFn26820(SB)
B	m+0(FP),E
B	32(E),H;A	140a,Y
A	l1+12(FP),G
S	G,Y;A	124a,J;AK	J
A	l3+20(FP),I
A	l2+16(FP),M
A	l4+24(FP),P
a7:L	J,J;T	a6
V

TEXT ·Fn2687(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	G,H;AF	J,G;AF	M,G;L	G,G;As	a5;L	J,J;T	a0;Q	G,G;U	a4;a0:L	H,H;T	a1;Q	G,G;U	a4;a1:L	M,M;T	a2;Q	G,G;U	a4;a2:A$2147483647,E;A	H,G;Q	H,H;DIVL	G;K	E,J;AD	a3;A$1,G;U	a4;a3:Q	H,H;DIVL	M;K	E,J;BJ	CL;O	CL,G;a4:A	G,E
A E,r0+24(FP)
V
a5:A$1,E
A E,r0+24(FP)
V

TEXT ·Fn2688(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn2689(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;A	E,48a;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn26964(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,G;A(H)(G*1),G;L	G,G;d	a1;B	·_consts+1056(SB),I;S	I,J;A(J)(H*1),J;L	J,J;T	a0;A$1,E
A E,r0+16(FP)
V
a0:S$16,J;A(H)(J*1),J;A(J)(H*1),J;B	·_consts+1064(SB),I;S	J,I;O(I)(H*1),I;A	G,M;A	I,(H)(M*1);B	·_consts+1072(SB),I;S	J,I;O(I)(H*1),I;F	4(G),M;A	I,(H)(M*1);B	·_consts+1080(SB),I;S	I,J;O(J)(H*1),J;S$8,G;A	J,(H)(G*1);Q	E,E
A E,r0+16(FP)
V
a1:A$8,E
A E,r0+16(FP)
V

TEXT ·Fn26988(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
L	J,J;d	a1;L	G,G;AD	a0;F-4096(G),E;AO	E;r$13,E;AO	E
A E,r0+16(FP)
V
a0:F	4096(G),E;r$13,E
A E,r0+16(FP)
V
a1:L	G,G;AD	a2;S$-8192,G;AO	G;r$14,G;AO	G;U	a3;a2:S$8192,G;r$14,G;a3:F(G)(G*1),E
A E,r0+16(FP)
V

TEXT ·Fn2702(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn2700(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;A	E,48a;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn2703(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),H;A	G,I;f	H,G;K	G,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(I),G;A	G,80(E);B E,(j);A J,8a;N ·gcasmFwdFn2638(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;T	a1;Q	E,E;U	a4;a1:A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn2704(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;A	52a,J;F	24(J),M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;A	E,48a;B(H),I;B	G,E;w$-24;N	I;w$24
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	48a,E;a4:S$32,80(G)
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn27032(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;K	P,$8;Ah	a0;F	4048(G),J;A(H)(J*1),J;A(J)(H*1),J;S$155,J;l(H)(J*1),J;BB$1336,M,M;S	M,G;t$7,J;BB$76,J,J;F(G)(J*1),G;F	136(G),G;U	a1;a0:F	3544(J),G;a1:F-11(I),J;K	J,$5;AW	a3;K	J,$1;Ah	a2;A$3,I;U	a6;a2:K	J,$2;AD	a6;U	a5;a3:K	I,$17;T	a4;A$9,I;U	a6;a4:K	I,$18;T	a5;A$10,I;U	a6;a5:K	I,$4;T	a6;A$3,I;a6:F(G)(I*4),G;A	G,G;A(G)(H*1),E
A E,r0+32(FP)
V

TEXT ·Fn27034(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;K	P,$8;Ah	a0;F	4048(G),J;A(H)(J*1),J;A(J)(H*1),J;S$155,J;l(H)(J*1),J;BB$1336,M,M;S	M,G;t$7,J;BB$76,J,J;F(G)(J*1),G;F	744(G),G;U	a1;a0:F	7192(J),G;a1:F-11(I),J;K	J,$5;AW	a3;K	J,$1;Ah	a2;A$3,I;U	a6;a2:K	J,$2;AD	a6;U	a5;a3:K	I,$17;T	a4;A$9,I;U	a6;a4:K	I,$18;T	a5;A$10,I;U	a6;a5:K	I,$4;T	a6;A$3,I;a6:F(G)(I*4),G;A	G,G;A(G)(H*1),E
A E,r0+32(FP)
V

TEXT ·Fn27074(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	456(J),H;A(H)(G*1),H;K	H,$7;T	a0;Q	G,G;U	a3;a0:L$248,H;d	a1;Q	G,G;U	a3;a1:n	H;t$15,H;F(J)(H*4),H;F	216(H),H;A	H,H;A(H)(G*1),H;K	H,$-1;T	a2;Q	G,G;U	a3;a2:F(J)(H*4),H;F	396(H),H;A	H,H;A(H)(G*1),G;a3:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn27077(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+1088(SB),I;S	J,I;A(I)(H*1),G;A	G,32a;Q	I,I;U	a1;a0:B	32(E),H;B	40a,M;A$0,(H)(M*1);A	36a,I;S$4,I;A	32a,G
A	l0+8(FP),J
a1:K	I,$32;d	a2;A	I,36a;F(I)(J*1),I;F	396(I),I;A	I,I;B	I,40a;A(H)(I*1),J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn27079(SB)
B	m+0(FP),E
K	40(E),$0;d	a0
V
a2:
V

TEXT ·Fn27119(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+1096(SB),I;S	I,J;A(J)(H*1),J;S$77,J;O(J)(H*1),J;L	J,J;d	a0;Q	G,G;U	a4;a0:F	12(G),J;O(J)(H*1),J;K	J,$1;d	a1;A$1,G;U	a4;a1:S$4048,G;A(H)(G*1),G;A(G)(H*1),G;F	155(G),J;O(J)(H*1),J;AQ$7,J;AN	a2;Q	G,G;U	a4;a2:F	16(G),J;g	H,J;AJ(J),J;L	J,J;Aa	a3;Q	G,G;U	a4;a3:S$3,G;O(G)(H*1),G;K	G,$13;AS	CL;O	CL,G;a4:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn27141(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),E;F(J)(M*2),H;B	·_consts+1104(SB),J;S	H,J;l(E)(J*1),I;B	·_consts+1112(SB),M;F(M)(G*4),M;A	M,M;A(M)(E*1),M;B	·_consts+1120(SB),P;F(P)(G*4),G;A	G,G;A(G)(E*1),G;AE	G,M;F(M)(I*1),G;AR	G,(E)(J*1);t$65520,G;r$4,G;B	·_consts+1128(SB),J;S	J,H;AR	G,(E)(H*1)
V

TEXT ·Fn27238(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;B	·_consts+1136(SB),H;S	J,H;A(G)(H*1),H;K	H,$1;AC	a0;A$1,G;U	a4;a0:L	H,H;d	a1;Q	G,G;U	a4;a1:B	·_consts+1144(SB),H;S	J,H;O(H)(G*1),H;L	H,H;d	a2;Q	G,G;U	a4;a2:A	J,H;B	·_consts+1152(SB),I;S(G)(H*1),I;A	I,H;A(G)(H*1),H;L	H,H;T	a3;Q	G,G;U	a4;a3:B	·_consts+1160(SB),H;S	J,H;O(H)(G*1),G;K	G,$1;AY	CL;O	CL,G;a4:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn27242(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,G;B	G,32a;A(G)(H*1),I;L	I,I;T	a0;F	2984(J),I;A	I,(H)(G*1);a0:B	H,40a;A	I,28a;F	2976(J),G;A	G,G;A(G)(H*1),G;A	G,24a;A	I,E;f	J,E;S$-2984,E;A$168,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;A	24a,G;K	E,G;AN	a1;A	28a,I;F	168(I),G;B	32a,H;B	40a,J;A	G,(J)(H*1);U	a2;a1:Q	I,I;a2:A	I,E
A E,r0+16(FP)
V

TEXT ·Fn27367(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	H,56a;A	80(E),H;A	H,48a;F-592(H),I;A	I,80(E);S$-588,H;A	H,52a;F	1076(J),G;A	H,J;A$588,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
A	l1+12(FP),H
A	H,H;B	56a,I;A(I)(H*1),H;A	48a,P;S$-172,P;Am	X0,X0;CVTSL2SS	H,X0;BH	·gcf32_41200000(SB),X1;DIVSS	X1,X0;BH	X0,(I)(P*1)
B	m+0(FP),E
A	l0+8(FP),J
A	52a,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+16(FP)
V
a0:A	48a,G;A	G,80(H)
A E,r0+16(FP)
V

TEXT ·Fn27513(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	G,H;Q	P,P;U	a1;a0:A	Z,P;a1:F	1(P),Z;z$7,H;Aj	H,H;T	a0;K	I,G;AN	a2;Q	Z,Z;U	a5;a2:f	G,I;K	J,I;AC	a3;Q	Z,Z;U	a5;a3:F(P)(J*1),H;F	1(H),H;S	J,P;K	H,I;AC	a4;Q	Z,Z;U	a5;a4:L	G,G;d	a5;A	Z,52a;F(P)(M*1),H;F	1(H),H;F(M)(J*1),I;A	H,J;A	G,M;A	I,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	52a,Z;a5:A	Z,E
A E,r0+24(FP)
V

TEXT ·Fn27529(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;B	·_consts+1168(SB),H;S	P,H;B	·_consts+1176(SB),Z;F(Z)(J*4),Z;A	Z,Z;O(E)(Z*1),Z;A	G,R;AH$2,G;A(H)(E*1),H;L	I,I;s	G,Z;U	a1;a0:A	H,G;u	R9B,(E)(G*1);n	H;AK	R;a1:L	R,R;T	a0;B	·_consts+1184(SB),G;S	P,G;B	·_consts+1192(SB),H;F(H)(J*4),H;A	H,H;O(E)(H*1),H;A	M,J;AH$2,J;L	I,I;s	J,H;A(G)(E*1),G;U	a3;a2:A	G,J;u	DL,(E)(J*1);n	G;AK	M;a3:L	M,M;T	a2
V

TEXT ·Fn276(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(H)(I*1),I;L	I,I;T	a1;F	16(J),E;A(E)(H*1),E;F-12(E),J;A	J,J;A(J)(H*1),J;F-6(E),I;A	I,I;O(I)(H*1),I;S$-7,E;A	E,E;O(E)(H*1),E;S	I,E;t$3,E;K	J,E;d	a0;F	8(G),I;A$4,(H)(I*1);A	G,G;f	E,J;C	J,E;B	E,(H)(G*1);a0:
V
a1:
B	E,m+0(FP)
B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a2
V
a2:
V

TEXT ·Fn27607(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);C	J,H;A	G,J;B	H,G;A$1,I;AH	G,I;L$399376,I;d	a0;Q	I,I;U	a2;a0:L$99848,I;d	a1;A	J,I;U	a2;a1:L	J,J;A$2,I;A$1,P;s	P,I;L	M,M;T	a2;B	32(E),M;A$394756,P;r	G,P;t$1,P;F(J)(J*1),H;AF	H,P;B	·_consts+1200(SB),H;S	P,H;O(M)(H*1),I;a2:O	SIB,E
A E,r0+24(FP)
V

TEXT ·Fn27632(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	G,G;T	a2;B	32(E),E;A	J,G;l(G)(E*1),H;AQ$0,H;AN	a0;AG	H,H;L	H,H;A$-1,I;A$1,M;BE	M,I;S	I,H;AR	H,(E)(G*1);U	a1;a0:A$1,M;a1:F	2(J),G;l(G)(E*1),H;AQ$0,H;AN	a2;AG	H,H;L	H,H;A$-1,J;BE	M,J;S	J,H;AR	H,(E)(G*1);a2:
V

TEXT ·Fn27635(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$128;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$128;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$14,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27641(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$64;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$128;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$13,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27644(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$128;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$64;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$13,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27647(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$64;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$64;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$12,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27650(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$32;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$64;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$11,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27653(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$64;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$32;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$11,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27656(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$32;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$32;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$10,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27659(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$16;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$32;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$9,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27662(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$32;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$16;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$9,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27665(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$16;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$16;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$8,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27668(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$8;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$16;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$7,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27671(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$16;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$8;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$7,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27674(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$8;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$8;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$6,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27677(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$4;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$8;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$5,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27680(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$8;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$4;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$5,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27683(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$4;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$4;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$4,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27686(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$16;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$4;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$6,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27689(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$4;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$16;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$6,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27692(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$32;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$8;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$8,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27695(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$8;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$32;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$8,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27698(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$64;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$16;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$10,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27701(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:S	G,J;S	I,M;n	Z;a1:K	Z,$16;d	a4;Q	c,c;U	a3;a2:F(c)(J*1),X;A	X,X;O(X)(R*1),X;F(c)(M*1),E;A	E,E;O(E)(R*1),E;f	E,X;A	X,E;AE	X,X;S	E,Y;S	X,W;n	c
B	m+0(FP),E
a3:K	c,$64;T	a2;U	a0;a4:F-4(H),G;A	G,G;A	Y,(R)(G*1);A	P,G;A	W,(R)(G*1);F-4(H),G;g	R,G;C(G),G;A	H,80(E);y	G,G;z$10,G;f	G,W;A	W,E
A E,r0+32(FP)
V

TEXT ·Fn27712(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$128,P;A	P,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$14,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27713(SB),$48-40
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
C l6+32(FP),R
C l7+36(FP),W
B	32(E),H;A	80(E),Y;F-16(Y),c;A	c,80(E);F-8(Y),X;A	X,12a;B$0,(H)(X*1);A	c,c;B$0,(H)(c*1);S	J,J;S	M,M;L	Z,Z;A$0,I;Ac	Z,I;L	P,P;A$0,Z;Ac	P,Z;A	Z,0a;Q	P,P;Q	P,P;B	P,24a;Q	P,P;B	P,16a;Q	P,P;U	a1;a0:A	4a,Z;C	Z,Z;F(J)(G*2),J
A	l3+20(FP),G
F(M)(G*2),M;B	24a,G;g	Z,G;n	P;A	0a,Z;B	G,24a
A	l1+12(FP),G
a1:K	P,I;d	a4;B	E,32a;Q	E,E;A	E,8a;Q	E,E;A	E,4a;B	32a,E;U	a3;a2:A	8a,E;F(J)(E*1),W;A	W,W;l(W)(H*1),W;F(E)(M*1),R;A	R,R;l(R)(H*1),R;f	R,W;A	W,R;AE	W,W;A	W,W;A	4a,X;S	X,R;B	16a,X;g	X,W;AK	Z;S$2,E;A	12a,X;A	E,8a;A	R,4a;B	W,16a
B	m+0(FP),E
A	l6+32(FP),R
A	l7+36(FP),W
a3:L	Z,Z;T	a2;U	a0;a4:B	24a,G;B	G,(H)(c*1);F-8(Y),G;A	G,G;B	16a,J;B	J,(H)(G*1);B(X)(H*1),G;A	R,J;A	G,(H)(J*1);B(H)(c*1),G;A	W,J;A	G,(H)(J*1);A	Y,80(E)
V

TEXT ·Fn2772(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;At	G;r$30,G;t$1,G;f	G,H;AH$4,H;F	64(H),J;B E,(j);A J,8a;N ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;A	E,48a;B	32(G),H;F	8(E),I;B$0,(H)(I*1);A	E,I;B$0,(H)(I*1);F	16(E),J;A	J,44a;B	G,E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),G;A	48a,J;F	40(J),H;A$0,(G)(H*1);A	52a,H;A(H)(G*1),H;L	H,H;d	a4
A	l0+8(FP),I
F	19(I),M;O(M)(G*1),M;AQ$1,M;AN	a0;F	216(I),M;A(M)(G*1),M;L	M,M;T	a1;a0:F	32(I),M;U	a2;a1:B	·_consts(SB),P;A(P)(G*1),P;S	M,P;A	P,P;A(P)(G*1),M;a2:A	M,M;A(M)(G*1),M;A	H,P;AH$4,H;A	I,I;O(I)(G*1),I;F	48(J),Z;S	M,H;K	I,$1;T	ab;A	P,I;t$3,P;L	P,P;T	a9;U	a5;a3:Q	E,E
A E,r0+16(FP)
V
a4:B E,(j);A J,8a;N ·gcasmFwdFn14160(SB)
B	m+0(FP),G
K	40(G),$0;T	a3;A	44a,E
A E,r0+16(FP)
V
a5:AK	I;t$268435455,I;K	I,$3;AN	a7;U	a4;a6:S$64,Z;A	I,M;a7:F	8(M),I;B(I)(G*1),I;F	8(Z),P;B	I,(G)(P*1);A	M,I;B(I)(G*1),I;A	Z,P;B	I,(G)(P*1);F	24(M),I;A	I,I;B(I)(G*1),I;F	24(Z),P;A	P,P;B	I,(G)(P*1);F	16(M),I;A	I,I;B(I)(G*1),I;F	16(Z),P;A	P,P;B	I,(G)(P*1);F	40(M),I;A	I,I;B(I)(G*1),I;F	40(Z),P;A	P,P;B	I,(G)(P*1);F	32(M),I;A	I,I;B(I)(G*1),I;F	32(Z),P;A	P,P;B	I,(G)(P*1);F	48(M),I;A	I,I;B(I)(G*1),I;F	48(Z),P;A	P,P;B	I,(G)(P*1);F	56(M),I;A	I,I;B(I)(G*1),I;F	56(Z),P;A	P,P;B	I,(G)(P*1);F	64(M),I;K	I,H;T	a6;U	a4;a8:AK	P;a9:F	8(M),R;B(R)(G*1),R;F	8(Z),W;B	R,(G)(W*1);A	M,R;B(R)(G*1),R;A	Z,W;B	R,(G)(W*1);S$16,Z;S$16,M;K	P,$1;T	a8;U	a5;aa:S$16,Z;A	I,M;ab:F	4(M),I;A	I,I;A(I)(G*1),I;A	M,P;A(P)(G*1),P;F	8(M),R;A	R,R;A(R)(G*1),R;F	8(Z),W;A	W,W;A	R,(G)(W*1);F	4(Z),W;A	W,W;A	I,(G)(W*1);A	Z,I;A	P,(G)(I*1);L$65280,R;d	ac;A	P,I;n(G)(I*1);ac:F	12(M),I;A	I,I;A(I)(G*1),I;F	12(Z),P;A	P,P;A	I,(G)(P*1);F	16(M),I;K	I,H;T	aa;U	a4

TEXT ·Fn27725(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$128,P;A$64,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$13,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27734(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$64,P;A$128,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$13,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27743(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$64,P;A	P,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$12,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27752(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$64,P;A$32,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$11,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27761(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$32,P;A$64,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$11,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27770(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$32,P;A	P,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$10,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27779(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$32,P;A$16,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$9,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27788(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$16,P;A$32,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$9,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27797(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$16,P;A	P,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$8,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27806(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$16,P;A$8,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$7,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27815(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$8,P;A$16,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$7,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27824(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$8,P;A	P,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$6,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27833(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$8,P;A$4,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$5,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27842(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$4,P;A$8,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$5,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27851(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$4,P;A	P,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$4,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27860(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$4,P;A$16,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$6,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27869(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$16,P;A$4,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$6,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27878(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$8,P;A$32,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$8,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27887(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$32,P;A$8,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$8,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27896(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$16,P;A$64,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$10,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn27905(SB),$112-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	80(E),W;A	W,84a;F-16(W),Y;A	Y,88a;F-32(W),Y;A	Y,80(E);F-24(W),c;A	c,92a;B$0,(H)(c*1);A	Y,c;B	c,96a;B$0,(H)(c*1);F-24(W),R;A$64,P;A$16,Z;A	Y,W;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn27709(SB)
B	m+0(FP),H
B	32(H),Y;A	92a,c;B(c)(Y*1),c
A	l4+24(FP),X
A	X,X;A	c,(Y)(X*1);B	96a,c;B(c)(Y*1),c;B	X,E;A	84a,X;F-4(X),G;A	G,G;A	c,(Y)(G*1);A	88a,c;A	c,80(H);F-4(X),c;g	Y,c;C(c),c;A(Y)(E*1),E;A	X,80(H);y	c,c;z$10,c;f	c,E
A E,r0+32(FP)
V

TEXT ·Fn28016(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$16,M;S$16,I;n	Z;a1:K	Z,$4;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$16;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$4,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28019(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$16,M;S$16,I;n	Z;a1:K	Z,$8;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$16;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$5,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28021(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$32,M;S$32,I;n	Z;a1:K	Z,$4;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$32;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$5,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28023(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$32,M;S$32,I;n	Z;a1:K	Z,$8;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$32;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$6,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28025(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$32,M;S$32,I;n	Z;a1:K	Z,$16;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$32;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$7,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28027(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$64,M;S$64,I;n	Z;a1:K	Z,$8;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$64;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$7,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28029(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$64,M;S$64,I;n	Z;a1:K	Z,$16;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$64;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$8,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28031(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$64,M;S$64,I;n	Z;a1:K	Z,$32;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$64;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$9,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28033(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;f$-128,M;f$-128,I;n	Z;a1:K	Z,$16;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$128;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$9,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28035(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;f$-128,M;f$-128,I;n	Z;a1:K	Z,$32;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$128;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$10,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28037(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;f$-128,M;f$-128,I;n	Z;a1:K	Z,$64;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$128;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$11,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28039(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$256,M;S$256,I;n	Z;a1:K	Z,$32;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$256;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$11,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28041(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$256,M;S$256,I;n	Z;a1:K	Z,$64;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$256;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$12,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28043(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$256,M;S$256,I;n	Z;a1:K	Z,$128;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$256;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$13,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28045(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$512,M;S$512,I;n	Z;a1:K	Z,$64;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$512;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$13,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28047(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$512,M;S$512,I;n	Z;a1:K	Z,$128;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$512;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$14,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28049(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$16,M;S$16,I;n	Z;a1:K	Z,$16;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$16;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$6,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28051(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$64,M;S$64,I;n	Z;a1:K	Z,$4;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$64;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$6,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28053(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$32,M;S$32,I;n	Z;a1:K	Z,$32;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$32;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$8,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28055(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;f$-128,M;f$-128,I;n	Z;a1:K	Z,$8;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$128;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$8,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28057(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$64,M;S$64,I;n	Z;a1:K	Z,$64;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$64;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$10,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28059(SB),$16-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;A	H,4a;F-16(H),Z;B	32(E),R;A	Z,80(E);Q	Z,Z;Q	W,W;Q	Y,Y;U	a1;a0:F(G)(c*1),J;S$256,M;S$256,I;n	Z;a1:K	Z,$16;d	a5;A	J,c;Q	X,X;U	a3;a2:A	H,E;AE	H,H;S	H,Y;S	E,W;S$4,X;n	J
B	m+0(FP),E
A	4a,H
A	l4+24(FP),P
a3:K	X,$256;d	a0;F(X)(M*1),E;A	E,E;A(E)(R*1),E;F(X)(I*1),H;A	H,H;A(H)(R*1),H;A	J,P;O(R)(P*1),P;AE	H,P;f	P,E;L	E,E;AD	a4;F-2048(E),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(E),H;r$12,H;U	a2;a5:A	P,G;A	Y,(R)(G*1);F-4(H),J;A	J,J;A	W,(R)(J*1);F-4(H),J;g	R,J;C(J),J;A(R)(G*1),G;A	H,80(E);y	J,J;z$10,J;f	J,G;A	G,E
A E,r0+32(FP)
V

TEXT ·Fn28061(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$4,P;A	P,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$4,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28065(SB),$56-40
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
C l6+32(FP),R
C l7+36(FP),W
A	80(E),H;A	H,0a;F-16(H),Y;B	32(E),c;A	Y,80(E);A	P,X;AH$2,P;S	J,J;B	E,40a;Q	E,E;A	E,4a;Q	E,E;B	E,16a;Q	E,E;B	E,24a;B	40a,E;U	a1;a0:F(M)(X*4),M;F(I)(X*4),I
A	l1+12(FP),E
A	8a,J;F(J)(E*2),J;n	G
B	m+0(FP),E
A	G,4a
A	l1+12(FP),G
a1:A	4a,G;K	Z,G;d	a5;A	J,8a;B	E,32a;Q	E,E;A	E,12a;U	a3;a2:A	H,R;AE	H,H;A	H,H;C	R,R;A	E,W;B	24a,E;g	H,E;B	E,H;B	16a,E;g	R,E;S$2,J;F	4(W),R
A	l7+36(FP),W
A	R,12a;B	E,16a;B	H,24a;A	0a,H
A	l6+32(FP),R
a3:A	12a,E;K	E,P;d	a0;F(E)(M*1),R;A	R,R;A(R)(c*1),R;F(E)(I*1),W;A	W,W;A(W)(c*1),W;A	J,H;l(c)(H*1),H;AE	W,H;f	H,R;L	R,R;AD	a4;F-2048(R),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(R),H;r$12,H;U	a2;a5:A	Y,G;B	24a,J;B	J,(c)(G*1);F-8(H),J;A	J,J;B	16a,I;B	I,(c)(J*1);F-8(H),J;B(J)(c*1),J;g$2,J;z$2,J;A	W,I;A	J,(c)(I*1);B(c)(G*1),G;g$8,G;z$4,G;A	R,J;A	G,(c)(J*1);A	H,80(E)
V

TEXT ·Fn28067(SB),$56-40
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
C l6+32(FP),R
C l7+36(FP),W
A	80(E),H;A	H,0a;F-16(H),Y;B	32(E),c;A	Y,80(E);A	P,X;AH$2,P;S	J,J;B	E,40a;Q	E,E;A	E,4a;Q	E,E;B	E,16a;Q	E,E;B	E,24a;B	40a,E;U	a1;a0:F(M)(X*4),M;F(I)(X*4),I
A	l1+12(FP),E
A	8a,J;F(J)(E*2),J;n	G
B	m+0(FP),E
A	G,4a
A	l1+12(FP),G
a1:A	4a,G;K	Z,G;d	a5;A	J,8a;B	E,32a;Q	E,E;A	E,12a;U	a3;a2:A	H,R;AE	H,H;A	H,H;C	R,R;A	E,W;B	24a,E;g	H,E;B	E,H;B	16a,E;g	R,E;S$2,J;F	4(W),R
A	l7+36(FP),W
A	R,12a;B	E,16a;B	H,24a;A	0a,H
A	l6+32(FP),R
a3:A	12a,E;K	E,P;d	a0;F(E)(M*1),R;A	R,R;A(R)(c*1),R;F(E)(I*1),W;A	W,W;A(W)(c*1),W;A	J,H;l(c)(H*1),H;AE	W,H;f	H,R;L	R,R;AD	a4;F-2048(R),H;AO	H;r$12,H;AO	H;U	a2;a4:F	2048(R),H;r$12,H;U	a2;a5:A	Y,G;B	24a,J;B	J,(c)(G*1);F-8(H),J;A	J,J;B	16a,I;B	I,(c)(J*1);F-8(H),J;B(J)(c*1),J;g$8,J;z$4,J;A	W,I;A	J,(c)(I*1);B(c)(G*1),G;BF$-128,G;z$8,G;A	R,J;A	G,(c)(J*1);A	H,80(E)
V

TEXT ·Fn28071(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$4,P;A$8,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$5,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28077(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$8,P;A$4,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$5,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28083(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$8,P;A	P,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$6,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28089(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$8,P;A$16,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$7,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28095(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$16,P;A$8,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$7,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28101(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$16,P;A	P,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$8,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28107(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$16,P;A$32,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$9,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28113(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$32,P;A$16,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$9,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28119(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$32,P;A	P,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$10,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28125(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$32,P;A$64,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$11,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28131(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$64,P;A$32,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$11,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28137(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$64,P;A	P,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$12,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28143(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$64,P;A$128,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$13,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28149(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$128,P;A$64,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$13,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28155(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$128,P;A	P,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$14,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28161(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$4,P;A$16,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$6,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28167(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$16,P;A$4,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$6,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28173(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$8,P;A$32,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$8,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28179(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$32,P;A$8,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$8,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28185(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$16,P;A$64,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$10,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28191(SB),$104-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),R;A	R,84a;F-16(R),H;A	H,88a;F-32(R),H;A	H,92a;A	H,80(E);F-24(R),W;A$64,P;A$16,Z;A	H,R;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn28063(SB)
B	m+0(FP),H
B	32(H),Y;A	84a,c;F-24(c),X;B(X)(Y*1),X;F-4(c),E;A	E,E;A	X,(Y)(E*1);A	92a,X;A	X,X;B(X)(Y*1),X;A	c,E
A	l4+24(FP),c
A	c,c;A	X,(Y)(c*1);A	88a,X;A	X,80(H);F-4(E),X;g	Y,X;C(X),X;A(Y)(c*1),Y;A	E,80(H);y	X,X;z$10,X;f	X,Y;A	Y,E
A E,r0+32(FP)
V

TEXT ·Fn28205(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$64;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$128;T	a4;U	a2;a6:
V

TEXT ·Fn28211(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$32;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$128;T	a4;U	a2;a6:
V

TEXT ·Fn28217(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$64;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$64;T	a4;U	a2;a6:
V

TEXT ·Fn28223(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$32;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$64;T	a4;U	a2;a6:
V

TEXT ·Fn28229(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$16;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$64;T	a4;U	a2;a6:
V

TEXT ·Fn28235(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$32;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$32;T	a4;U	a2;a6:
V

TEXT ·Fn28241(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$16;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$32;T	a4;U	a2;a6:
V

TEXT ·Fn28247(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$32;T	a4;U	a2;a6:
V

TEXT ·Fn28253(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$16;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$16;T	a4;U	a2;a6:
V

TEXT ·Fn28259(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$16;T	a4;U	a2;a6:
V

TEXT ·Fn28269(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$8;T	a4;U	a2;a6:
V

TEXT ·Fn28287(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$4;T	a4;U	a2;a6:
V

TEXT ·Fn28294(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$16;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$8;T	a4;U	a2;a6:
V

TEXT ·Fn28302(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$32;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$16;T	a4;U	a2;a6:
V

TEXT ·Fn28307(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),W;A	W,(E)(Z*1);S$4,H;A	R,J;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;A	J,R;Q	W,W;Q	Y,Y;U	a3;a2:F(J)(G*2),J;F(Z)(I*2),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(J*1),X;A	X,X;O(X)(E*1),X;F(c)(Z*1),R;A	R,R;O(R)(E*1),R;f	R,X;A	X,R;AT$31,X;Q	X,R;f	X,R;S	R,Y;n	c
A	l0+8(FP),R
a5:K	c,$64;T	a4;U	a2;a6:
V

TEXT ·Fn28316(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-32768(H),Z;B	32(E),R;A	Z,80(E);S	M,M;S	P,P;t$-2,Z;A	Z,W;Q	Y,Y;U	a1;a0:F(M)(I*2),M;S$256,P;S$256,Z;n	Y;a1:K	Y,$128;d	a4;A$128,c;Q	X,X;U	a3;a2:F(X)(P*1),G;A	G,G;l(G)(R*1),G;F(X)(M*1),E;A	E,E;l(E)(R*1),E;F(G)(E*1),E;F	1(E),E;r$1,E;F(X)(Z*1),G;A	G,G;AR	E,(R)(G*1);S$2,X;AK	c
B	m+0(FP),E
A	l1+12(FP),G
a3:L	c,c;T	a2;U	a0;a4:S	J,J;Q	I,I;Q	M,M;U	a6;a5:F(J)(G*2),J;S$256,W;n	I;a6:K	I,$128;d	a9;Q	P,P;U	a8;a7:F(P)(J*1),Z;A	Z,Z;l(Z)(R*1),Z;F(P)(W*1),Y;A	Y,Y;l(Y)(R*1),Y;f	Y,Z;A	Z,Y;AT$31,Z;Q	Z,Y;f	Z,Y;S	Y,M;S$2,P;a8:K	P,$256;T	a7;U	a5;a9:A	H,80(E);A	M,E
A E,r0+32(FP)
V

TEXT ·Fn28319(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$64;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$256;T	a4;U	a2;a6:
V

TEXT ·Fn28322(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16384(H),Z;B	32(E),R;A	Z,80(E);S	M,M;S	P,P;t$-2,Z;A	Z,W;Q	Y,Y;U	a1;a0:F(M)(I*2),M;S$256,P;S$256,Z;n	Y;a1:K	Y,$64;d	a4;A$128,c;Q	X,X;U	a3;a2:F(X)(P*1),G;A	G,G;l(G)(R*1),G;F(X)(M*1),E;A	E,E;l(E)(R*1),E;F(G)(E*1),E;F	1(E),E;r$1,E;F(X)(Z*1),G;A	G,G;AR	E,(R)(G*1);S$2,X;AK	c
B	m+0(FP),E
A	l1+12(FP),G
a3:L	c,c;T	a2;U	a0;a4:S	J,J;Q	I,I;Q	M,M;U	a6;a5:F(J)(G*2),J;S$256,W;n	I;a6:K	I,$64;d	a9;Q	P,P;U	a8;a7:F(P)(J*1),Z;A	Z,Z;l(Z)(R*1),Z;F(P)(W*1),Y;A	Y,Y;l(Y)(R*1),Y;f	Y,Z;A	Z,Y;AT$31,Z;Q	Z,Y;f	Z,Y;S	Y,M;S$2,P;a8:K	P,$256;T	a7;U	a5;a9:A	H,80(E);A	M,E
A E,r0+32(FP)
V

TEXT ·Fn28325(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$32;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$256;T	a4;U	a2;a6:
V

TEXT ·Fn28328(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-16384(H),Z;B	32(E),R;A	Z,80(E);S	M,M;S	P,P;t$-2,Z;A	Z,W;Q	Y,Y;U	a1;a0:F(M)(I*2),M;f$-128,P;f$-128,Z;n	Y;a1:K	Y,$128;d	a4;A$64,c;Q	X,X;U	a3;a2:F(X)(P*1),G;A	G,G;l(G)(R*1),G;F(X)(M*1),E;A	E,E;l(E)(R*1),E;F(G)(E*1),E;F	1(E),E;r$1,E;F(X)(Z*1),G;A	G,G;AR	E,(R)(G*1);S$2,X;AK	c
B	m+0(FP),E
A	l1+12(FP),G
a3:L	c,c;T	a2;U	a0;a4:S	J,J;Q	I,I;Q	M,M;U	a6;a5:F(J)(G*2),J;f$-128,W;n	I;a6:K	I,$128;d	a9;Q	P,P;U	a8;a7:F(P)(J*1),Z;A	Z,Z;l(Z)(R*1),Z;F(P)(W*1),Y;A	Y,Y;l(Y)(R*1),Y;f	Y,Z;A	Z,Y;AT$31,Z;Q	Z,Y;f	Z,Y;S	Y,M;S$2,P;a8:K	P,$128;T	a7;U	a5;a9:A	H,80(E);A	M,E
A E,r0+32(FP)
V

TEXT ·Fn28331(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$64;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$128;T	a4;U	a2;a6:
V

TEXT ·Fn28334(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),H;F-8192(H),Z;B	32(E),R;A	Z,80(E);S	M,M;S	P,P;t$-2,Z;A	Z,W;Q	Y,Y;U	a1;a0:F(M)(I*2),M;f$-128,P;f$-128,Z;n	Y;a1:K	Y,$64;d	a4;A$64,c;Q	X,X;U	a3;a2:F(X)(P*1),G;A	G,G;l(G)(R*1),G;F(X)(M*1),E;A	E,E;l(E)(R*1),E;F(G)(E*1),E;F	1(E),E;r$1,E;F(X)(Z*1),G;A	G,G;AR	E,(R)(G*1);S$2,X;AK	c
B	m+0(FP),E
A	l1+12(FP),G
a3:L	c,c;T	a2;U	a0;a4:S	J,J;Q	I,I;Q	M,M;U	a6;a5:F(J)(G*2),J;f$-128,W;n	I;a6:K	I,$64;d	a9;Q	P,P;U	a8;a7:F(P)(J*1),Z;A	Z,Z;l(Z)(R*1),Z;F(P)(W*1),Y;A	Y,Y;l(Y)(R*1),Y;f	Y,Z;A	Z,Y;AT$31,Z;Q	Z,Y;f	Z,Y;S	Y,M;S$2,P;a8:K	P,$128;T	a7;U	a5;a9:A	H,80(E);A	M,E
A E,r0+32(FP)
V

TEXT ·Fn28337(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$32;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$128;T	a4;U	a2;a6:
V

TEXT ·Fn28343(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$16;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$128;T	a4;U	a2;a6:
V

TEXT ·Fn28349(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$32;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$64;T	a4;U	a2;a6:
V

TEXT ·Fn28355(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$16;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$64;T	a4;U	a2;a6:
V

TEXT ·Fn28361(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$64;T	a4;U	a2;a6:
V

TEXT ·Fn28367(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$16;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$32;T	a4;U	a2;a6:
V

TEXT ·Fn28373(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$32;T	a4;U	a2;a6:
V

TEXT ·Fn28383(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$16;T	a4;U	a2;a6:
V

TEXT ·Fn28401(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$8;T	a4;U	a2;a6:
V

TEXT ·Fn28408(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$16;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$16;T	a4;U	a2;a6:
V

TEXT ·Fn28416(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$32;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$32;T	a4;U	a2;a6:
V

TEXT ·Fn28421(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;Q	H,H;U	a1;a0:F(H)(P*1),Z;A	Z,Z;F(Y)(Y*1),R;A	R,(E)(Z*1);S$4,H;a1:K	H,$16;d	a6;F(H)(M*1),Z;A	Z,Z;A(E)(Z*1),Z;F(J)(J*1),R;S	Z,Z;Q	W,W;Q	Y,Y;U	a3;a2:F(R)(G*4),R;F(Z)(I*4),Z;n	W;a3:K	W,$8;d	a0;Q	c,c;U	a5;a4:F(c)(R*1),X;A	X,X;l(X)(E*1),X;F(c)(Z*1),J;A	J,J;l(J)(E*1),J;f	J,X;A	X,J;AT$31,X;Q	X,J;f	X,J;S	J,Y;S$2,c
A	l0+8(FP),J
a5:K	c,$128;T	a4;U	a2;a6:
V

TEXT ·Fn28550(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	H,56a;F	12(J),I;A(I)(H*1),M;A	M,I;AH$3,I;A	I,52a;AE	I,M;L	M,M;d	a0;A	J,I;A(I)(H*1),J;Q	G,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB)
B	m+0(FP),E
B	56a,H
A	l0+8(FP),J
A	52a,I;a0:L	I,I;d	a1;F	8(J),P;A(P)(H*1),J;Q	G,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	52a,M;L	M,M
B	m+0(FP),E
B	56a,H
A	l0+8(FP),J
A	M,I;a1:d	a2;F	4(J),P;A(P)(H*1),J;Q	G,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);a2:
V

TEXT ·Fn2858(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;A	G,H;A(E)(H*1),I;At	I;A	I,(E)(H*1);r$24,I;F	3(J),M;u	SIB,(E)(M*1);S$2,G;l(E)(G*1),G;F	2(J),I;u	CL,(E)(I*1);A(E)(H*1),G;r$8,G;F	1(J),I;u	CL,(E)(I*1);A(E)(H*1),G;A	J,J;u	CL,(E)(J*1);A$0,(E)(H*1)
V

TEXT ·Fn2859(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;A	G,H;A(E)(H*1),I;At	I;A	I,(E)(H*1);r$24,I;A	J,M;u	SIB,(E)(M*1);S$2,G;l(E)(G*1),G;F	1(J),I;u	CL,(E)(I*1);A(E)(H*1),G;r$8,G;F	2(J),I;u	CL,(E)(I*1);A(E)(H*1),G;S$3,J;u	CL,(E)(J*1);A$0,(E)(H*1)
V

TEXT ·Fn28604(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	88(J),I;A(H)(I*1),I;L	I,I;T	a6;F	5(G),J;O(J)(H*1),J;K	J,$1;d	a0;Q	G,G;U	a5;a0:F	4(G),J;O(J)(H*1),J;L	J,J;d	a1;Q	G,G;U	a5;a1:F	3(G),J;O(J)(H*1),J;L	J,J;d	a2;Q	G,G;U	a5;a2:F	2(G),J;O(J)(H*1),J;L	J,J;d	a3;Q	G,G;U	a5;a3:F	1(G),J;O(J)(H*1),J;L	J,J;d	a4;Q	G,G;U	a5;a4:A	G,G;O(G)(H*1),G;Q$1,G;a5:A	G,E
A E,r0+16(FP)
V
a6:F	92(J),G;A(H)(G*1),E
A E,r0+16(FP)
V

TEXT ·Fn28610(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;B	·_consts+1208(SB),H;S	J,H;O(H)(G*1),H;L$253,H;T	a0;A$1,G;U	a4;a0:B	·_consts+1216(SB),H;S	J,H;O(H)(G*1),H;L	H,H;d	a1;A$1,G;U	a4;a1:B	·_consts+1224(SB),H;S	J,H;O(H)(G*1),H;L	H,H;d	a2;A$1,G;U	a4;a2:B	·_consts+1232(SB),H;S	J,H;O(H)(G*1),H;K	H,$1;d	a3;Q	G,G;U	a4;a3:B	·_consts+1240(SB),H;S	J,H;A(G)(H*1),G;L	G,G;AS	CL;O	CL,G;a4:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn29084(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);B E,(j);A J,8a;N ·gcasmFwdFn27568(SB);C 16a,E
B	m+0(FP),G
B	32(G),G;L	E,E;T	a0
A	l0+8(FP),J
Q	H,H;U	a3;a0:B	·_consts+1248(SB),H
A	l0+8(FP),J
S	J,H;A(H)(G*1),H;L	H,H;d	a1;Q	H,H;U	a3;a1:B	·_consts+1160(SB),H;S	J,H;O(H)(G*1),H;K	H,$1;T	a2;A$1,H;U	a3;a2:B	·_consts+1256(SB),H;S	J,H;A(H)(G*1),H;K	H,$1;BD	DL;O	DL,H;a3:L	H,H;T	a4;Q	G,G;U	a9;a4:B	·_consts+1264(SB),H;S	J,H;A(H)(G*1),H;K	H,$1;d	a5;Q	G,G;U	a9;a5:B	·_consts+1272(SB),H;S	J,H;A(H)(G*1),H;L	H,H;AW	a6;Q	G,G;U	a9;a6:B	·_consts+1280(SB),H;S	J,H;A(H)(G*1),H;L	H,H;d	a7;Q	G,G;U	a9;a7:B	·_consts+1208(SB),H;S	J,H;O(H)(G*1),H;L$253,H;T	a8;Q	G,G;U	a9;a8:B	·_consts+1288(SB),H;S	J,H;A(H)(G*1),G;L	G,G;AS	CL;O	CL,G;a9:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn29104(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	J,$32;AW	a0;F	25379968(J),H;U	a2;a0:F-1(J),H;r$5,H;K	H,$16;AZ	a1;A$16,H;a1:S$25380016,H;a2:B	32(E),I;A	H,H;g	I,H;AJ(H),E;B	·_consts+1296(SB),H;F(H)(E*2),H;A	H,H;g	I,H;AG(H),H;A	G,G;f	H,J;A	J,(I)(G*1)
A E,r0+16(FP)
V

TEXT ·Fn29115(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);C	J,H;A	G,J;B	H,G;A$1,I;AH	G,I;L$399376,I;d	a0;Q	I,I;U	a2;a0:L$99848,I;d	a1;A	J,I;U	a2;a1:L	J,J;A$2,I;A$1,P;s	P,I;L	M,M;T	a2;B	32(E),M;A$394756,P;r	G,P;t$1,P;F(J)(J*1),H;AF	H,P;B	·_consts+1304(SB),H;S	P,H;O(M)(H*1),I;a2:O	SIB,E
A E,r0+24(FP)
V

TEXT ·Fn29143(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;B	·_consts+1312(SB),I;S	J,I;A(H)(I*1),I;F	4(J),P;A(H)(P*1),P;K	P,I;Aa	a0;A	G,G;A	I,(H)(G*1);B	·_consts+1320(SB),G;S	J,G;n(H)(G*1);B	·_consts+1312(SB),G;S	J,G;S	M,(H)(G*1);K	P,I;a0:BD	CL;O	CL,E
A E,r0+24(FP)
V

TEXT ·Fn29181(SB),$24-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;B	·_consts+1328(SB),H;S	J,H;A(H)(G*1),I;K	I,$2;As	a4;AK	I;A	I,(G)(H*1);B	·_consts+1336(SB),H;S	J,H;n(G)(H*1);B	·_consts+1344(SB),H;S	J,H;B	·_consts+1352(SB),I;S	J,I;A(I)(G*1),I;A(G)(H*1),E;L	I,I;T	a0
A	J,l0+8(FP)
B	G,8a;A	E,4a;A	I,0a;N ·gcasmH84(SB);A	4a,E;B	8a,G
A	l0+8(FP),J
A	0a,I;a0:K	I,$-1;T	a1;Q	H,H;U	a3;a1:L	I,I;d	a6;n	E;K	I,$-1;T	a2;AO	E;Q	H,H;U	a3;a2:CDQ;IDIVL	I;a3:B	·_consts+1344(SB),I;S	I,J;A	H,(G)(J*1);Q	E,E;U	a5;a4:A$1,E;a5:
A E,r0+16(FP)
V
a6:N	Tdiv(SB);AB	E,E

TEXT ·Fn29220(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
O	SIB,E;A	M,H;AH$8,M;t$65280,M;A	G,P;AH$16,G;t$16711680,G;A	J,Z;AH$24,J;AF	G,J;AF	J,M;AF	M,E;t$65280,H;AH$8,P;t$16711680,P;AH$16,Z;t$-16777216,Z;AF	P,Z;AF	Z,H;r$8,I;AF	H,I;Q	I,E
A E,r0+24(FP)
V

TEXT ·Fn29241(SB),$0-32
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);K	M,$1;T	a0;AI	·gcf64_4000000000000000(SB),X0;U	a1;a0:AI	·gcf64_4008000000000000(SB),X0;a1:L	M,M;T	a2;AI	·gcf64_3ff0000000000000(SB),X0;a2:B	32(E),E;A	J,H;O(E)(H*1),H;K	H,$8;AN	a3;A$48,H;U	a4;a3:A$56,H;a4:L	G,G;T	a5;A$48,H;a5:F(J)(H*1),G;A	G,G;g	G,E;AI	·gcf64_412e848000000000(SB),X1;Aw(E),X1;Aw	X1,X0
AI X0,r0+24(FP)
V

TEXT ·Fn29247(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	1(J),H;O(E)(H*1),H;K	H,$1;T	a0;AI	·gcf64_bff0000000000000(SB),X2;U	a2;a0:F	48(J),H;AI(E)(H*1),X1;Am	X2,X2;Ag	X1,X2;AC	a1;AI	·gcf64_bff0000000000000(SB),X2;U	a2;a1:F	12(J),H;A(E)(H*1),H;S$32,J;g	J,E;AE	G,H;Am	X2,X2;Aq	H,X2;Aw(E),X2;BG	X1,X2;a2:BI	X2,X0
AI X0,r0+16(FP)
V

TEXT ·Fn2929(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	32(J),G;B$0,(E)(G*1);F	24(J),G;B$81985529216486895,H;B	H,(E)(G*1);F	16(J),G;B$-81985529216486896,H;B	H,(E)(G*1);F	8(J),G;B$1167088121787636990,H;B	H,(E)(G*1);A	J,G;B$-1167088121787636991,H;B	H,(E)(G*1)
V

TEXT ·Fn29358(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
K	J,$3;AW	a0;L	J,J;d	a4;F-1(J),G;K	G,$1;AC	a3;K	J,$3;T	a2;A$1,E
A E,r0+16(FP)
V
a0:K	J,$6;AW	a1;K	J,$5;Aa	a3;K	J,$6;T	a2;A$2,E
A E,r0+16(FP)
V
a1:K	J,$8;Aa	a3;K	J,$9;d	a7;a2:K	J,$12;d	a6;K	J,$15;d	a5;a3:A$6,J;a4:A	J,E
A E,r0+16(FP)
V
a5:A$5,E
A E,r0+16(FP)
V
a6:A$4,E
A E,r0+16(FP)
V
a7:A$3,E
A E,r0+16(FP)
V

TEXT ·Fn29369(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;B	·_consts+1168(SB),H;S	P,H;B	·_consts+1360(SB),Z;F(Z)(J*4),Z;A	Z,Z;O(E)(Z*1),Z;A	G,R;AH$2,G;A(H)(E*1),H;L	I,I;s	G,Z;U	a1;a0:A	H,G;u	R9B,(E)(G*1);n	H;AK	R;a1:L	R,R;T	a0;B	·_consts+1184(SB),G;S	P,G;B	·_consts+1368(SB),H;F(H)(J*4),H;A	H,H;O(E)(H*1),H;A	M,J;AH$2,J;L	I,I;s	J,H;A(G)(E*1),G;U	a3;a2:A	G,J;u	DL,(E)(J*1);n	G;AK	M;a3:L	M,M;T	a2
V

TEXT ·Fn2937(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	32(J),G;B$0,(E)(G*1);F	24(J),G;B$6620516960021240235,H;B	H,(E)(G*1);F	16(J),G;B$-7276294671082564993,H;B	H,(E)(G*1);F	8(J),G;B$-6534734903820487822,H;B	H,(E)(G*1);A	J,G;B$-4942790177982912921,H;B	H,(E)(G*1)
V

TEXT ·Fn2941(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	32(J),G;B$0,(E)(G*1);F	24(J),G;B$-4685344894838272089,H;B	H,(E)(G*1);F	16(J),G;B$7518782744944446257,H;B	H,(E)(G*1);F	8(J),G;B$-644479594506691305,H;B	H,(E)(G*1);A	J,G;B$3926247204440088280,H;B	H,(E)(G*1)
V

TEXT ·Fn29474(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;B	H,48a;U	a1;a0:A	I,24a;A	M,28a;A	G,36a;A	J,32a;A	G,G;B	G,40a;A(H)(G*1),E;A$65536,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;A	28a,M;A	M,G;B	48a,H;A	E,(H)(G*1);B	40a,G;A(H)(G*1),G;A	24a,I;A	I,P;AH$16,E;f	E,G;A	G,(H)(P*1);A	32a,J;AK	J;A	36a,G;S$4,G;S$4,M;S$4,I;a1:L	J,J;T	a0
V

TEXT ·Fn29526(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),E;B	·_consts+1376(SB),H;S	J,H;A(H)(E*1),H;S$72,H;A(H)(E*1),H;K	H,$8;T	a0;A$28235152,H;U	a2;a0:K	H,$10;T	a1;A$28236176,H;U	a2;a1:K	H,$12;T	a3;A$28237200,H;a2:F(H)(M*4),H;A	H,H;A(H)(E*1),H;A	G,G;A	H,(E)(G*1);a3:
V

TEXT ·Fn29551(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	75(G),I;O(I)(H*1),I;K	I,$2;T	a1;A	G,I;O(I)(H*1),I;A	I,M;AH$4,I;B	·_consts+1384(SB),P;S	P,I;A(H)(I*1),I;L	I,I;AW	a0;Q	E,E
A E,r0+16(FP)
V
a0:S$72,G;g	H,G;AJ(G),G;AH$6,M;S	M,J;F(J)(G*4),G;B	·_consts+1392(SB),J;S	J,G;A(H)(G*1),E;S$512,E
A E,r0+16(FP)
V
a1:A$512,E
A E,r0+16(FP)
V

TEXT ·Fn29559(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	M,P;A(P)(H*1),P;A	G,Z;O(Z)(H*1),Z;F(P)(P*2),P;F(J)(P*4),P;F(P)(Z*4),P;F	31608(P),P;A	P,P;A(P)(H*1),P;L	I,I;d	a0;F	4(M),I;A(I)(H*1),I;S$2,G;O(G)(H*1),G;F(I)(I*2),I;F(J)(I*4),J;F(J)(G*4),G;F	31608(G),G;A	G,G;A(G)(H*1),G;S	G,P;a0:A	P,E
A E,r0+24(FP)
V

TEXT ·Fn29568(SB),$72-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	H,56a;Q	G,G;U	a1;a0:A	G,52a;F(G)(J*1),I;B	·_consts+1400(SB),P;S	I,P;A$0,(H)(P*1);B	·_consts+1408(SB),P;S	P,I;A$0,(H)(I*1);F(G)(J*1),J;F	21368(J),J;Q	G,G;A$40,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	52a,G;S$112,G
B	m+0(FP),E
B	56a,H
A	l0+8(FP),J
a1:K	G,$2464;T	a0
V

TEXT ·Fn2957(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),M
q	AL,(E);k	G,$101;d	a0;A$-1,E;U	a1;a0:
B	E,m+0(FP)
B	32(E),H;F	4(J),I;A(I)(H*1),H;A	H,60a;A	M,G;A$9325861,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn3001(SB);C 24a,E;L	E,E;T	a1
B	m+0(FP),G
B	32(G),G;A	60a,H;F	204(H),J;S$200,H;A(H)(G*1),H;r$3,H;A(G)(J*1),G;K	G,H;A$0,E;A$-2000,G;Ay	G,E;a1:
A E,r0+32(FP)
V

TEXT ·Fn29570(SB),$0-32
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;L	M,M;A$0,I;Ac	M,I;Q	E,E;U	a1;a0:A	J,M;g	H,M;AG(M),M;A	G,P;g	H,P;AG(P),P;f	P,M;AE	M,M;A	M,M;g	M,E;S$2,J;S$2,G;AK	I;a1:L	I,I;T	a0
B E,r0+24(FP)
V

TEXT ·Fn29605(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,I;g	H,I;n	G;g	H,G;AJ(G),G;AJ(I),I;L	G,G;Aa	a1;K	I,$5;BJ	DIB;O	DIB,M;K	G,$5;BC	R8B;O	R8B,P;L	M,P;T	a0;Q	E,E;U	a6;a0:L	G,G;U	a4;a1:AJ	SIB,G;F(J)(G*2),G;Aa	a3;A	G,G;l(H)(G*1),G;A	G,J;t$7,G;K	G,$4;AZ	a2;A$4,G;a2:r$5,J;t$7,J;S	J,J;F(J)(J*4),J;F(J)(G*2),G;F	25567824(G),G;a3:A	G,G;g	H,G;AG(G),E
A E,r0+16(FP)
V
a4:F(I)(G*4),I;F-13(I),I;U	a1;a5:n	E;a6:K	E,$9;d	a7;B	·_consts+1416(SB),M;S	E,M;O(M)(H*1),M;O	SIB,P;K	M,P;T	a5;B	·_consts+1424(SB),M;S	E,M;O(M)(H*1),M;O	CL,P;K	M,P;T	a5;F	20(E),I;L	G,G;U	a1;a7:L	G,G;U	a4

TEXT ·Fn29631(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,I;g	H,I;n	G;g	H,G;AJ(G),G;AJ(I),I;L	G,G;Aa	a1;K	I,$5;BJ	DIB;O	DIB,M;K	G,$5;BC	R8B;O	R8B,P;L	M,P;T	a0;Q	E,E;U	a6;a0:L	G,G;U	a4;a1:AJ	SIB,G;F(J)(G*2),G;Aa	a3;A	G,G;l(H)(G*1),G;A	G,J;t$7,G;K	G,$4;AZ	a2;A$4,G;a2:r$5,J;t$7,J;S	J,J;F(J)(J*4),J;F(J)(G*2),G;F	25571840(G),G;a3:A	G,G;g	H,G;AG(G),E
A E,r0+16(FP)
V
a4:F(I)(G*4),I;F-13(I),I;U	a1;a5:n	E;a6:K	E,$9;d	a7;B	·_consts+1432(SB),M;S	E,M;O(M)(H*1),M;O	SIB,P;K	M,P;T	a5;B	·_consts+1440(SB),M;S	E,M;O(M)(H*1),M;O	CL,P;K	M,P;T	a5;F	20(E),I;L	G,G;U	a1;a7:L	G,G;U	a4

TEXT ·Fn29632(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);F-1(G),H;O	DL,H;K	H,$7;AC	a0;Q	G,G;U	a2;a0:B	32(E),H;F(J)(G*4),G;F	216(G),G;A	G,G;A(G)(H*1),G;K	G,$-1;T	a1;Q	G,G;U	a2;a1:F(J)(G*4),G;F	396(G),G;A	G,G;A(G)(H*1),G;a2:F	1228(G),H;L	G,G;A$0,E;s	H,E
A E,r0+16(FP)
V

TEXT ·Fn29689(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+1264(SB),I;S	J,I;A(H)(I*1),I;K	I,$3;T	a0;F	259968(J),I;U	a1;a0:A	J,P;A(P)(H*1),P;B	·_consts+1448(SB),Z;S	J,Z;O(Z)(H*1),Z;S	P,Z;B	·_consts+1456(SB),R;S	R,Z;O(Z)(H*1),Z;F(P)(Z*4),I;F	45132(I),I;a1:A	I,I;B	·_consts+1376(SB),P;S	J,P;A(P)(H*1),P;S$72,P;A(P)(H*1),M;A(I)(H*1),J;K	M,$8;T	a2;AI	·gcf64_3fd0000000000000(SB),X0;U	a4;a2:K	M,$10;T	a3;AI	·gcf64_3fb0000000000000(SB),X0;U	a4;a3:K	M,$12;T	a5;AI	·gcf64_3f90000000000000(SB),X0;a4:AI	X0,56a;Q	G,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn27029(SB);C 24a,E;Am	X0,X0;Aq	E,X0;AI	56a,X1;Aw	X0,X1;U	a6;a5:AI	·gcf64_bff0000000000000(SB),X1;a6:Ag	X1,X1;T	a7;JPC	a8;a7:Q	G,G;U	ab;a8:AI	·gcf64_c1e0000000000000(SB),X0;Ag	X1,X0;AZ	a9;A$-2147483648,G;U	ab;a9:AI	·gcf64_41e0000000000000(SB),X0;Ag	X0,X1;AZ	aa;A$2147483647,G;U	ab;aa:CVTTSD2SL	X1,G;ab:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn29734(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
q	AL,(E);K	P,$2;T	a0;A$2,G;U	a8;a0:B	32(E),H;F	856(I),P;A(H)(P*1),P;L	P,P;d	a2;K	J,$16;AC	a1;A$2,G;U	a8;a1:K	G,$16;AC	a2;A$2,G;U	a8;a2:K	G,J;T	a3;A$840,E;U	a4;a3:A$844,E;a4:T	a5;A$848,G;U	a6;a5:A$852,G;a6:L	M,M;T	a7;A	G,E;a7:F(I)(E*1),G;A	G,G;A(H)(G*1),G;a8:A	G,E
A E,r0+32(FP)
V

TEXT ·Fn29738(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);C	J,H;A	G,J;B	H,G;A$1,I;AH	G,I;L$399376,I;d	a0;Q	I,I;U	a2;a0:L$99848,I;d	a1;A	J,I;U	a2;a1:L	J,J;A$2,I;A$1,P;s	P,I;L	M,M;T	a2;B	32(E),M;A$394756,P;r	G,P;t$1,P;F(J)(J*1),H;AF	H,P;B	·_consts+1464(SB),H;S	P,H;O(M)(H*1),I;a2:O	SIB,E
A E,r0+24(FP)
V

TEXT ·Fn29876(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(Z),P;A	P,80(E);g	·_consts+1472(SB),I;C(I),I;B	64(E),P;k	P,I;AC	a6;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty0(SB),I;k	Z,I;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),I;A$1,M;N	I
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;g	·_consts+1472(SB),I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty0(SB),J;k	Z,J;T	a3;B(H),I
A	l0+8(FP),J
S$64,J
A	l1+12(FP),G
f$-128,G;A$1,M;N	I
B	m+0(FP),I
K	40(I),$0;d	a2;a1:
V
a2:S$32,80(I)
V
a3:B	Z,E;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn29879(SB),$152-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),E;B	·_consts+1480(SB),H;B	·_consts+1488(SB),Z;B	·_consts+1496(SB),R;B	·_consts+1504(SB),W;A	G,Y;AH$2,G;A	G,12a;F(J)(Y*4),J;A	J,88a;F(Y)(Y*1),c;A(H)(E*1),H;A	H,68a;A(Z)(E*1),Z;A	Z,24a;A(R)(E*1),R;A	R,8a;A(W)(E*1),W;A	W,36a;A	J,X;A$17,J;A	J,84a;A	X,J;U	a1;a0:n	H
A	l3+20(FP),I
A	l4+24(FP),P
A	8a,R;A	Z,Y;A	88a,X;A	H,J;A	G,84a;A	12a,G;A	68a,H;A	24a,Z;a1:A	J,52a;f	c,J;A	J,J;B	J,136a;O(J)(E*1),J;A	J,108a;A	52a,Z;F(Y)(Z*1),R;A	R,R;B	R,128a;O(R)(E*1),R;f	R,J;A	J,80a;F(J)(W*1),H;A	H,H;O(H)(E*1),H;f	Y,Z;A	Z,Z;B	Z,120a;O(Z)(E*1),Z;A	Z,104a;A	52a,J;A	J,X;B	X,112a;O(X)(E*1),X;f	X,Z;S	W,Z;A	Z,Z;O(Z)(E*1),Z;F(M)(M*1),P;AF$1,P;A	P,100a;F(H)(Z*4),H;K	H,P;Aa	a2;A	J,H;A	24a,J
A	l4+24(FP),I
A	8a,P;A	Y,Z;U	aa;a2:A	J,H;f	G,J;A	J,J;O(J)(E*1),J;A	Y,Z;AO	Y;F(Y)(Y*2),Y;S	H,Y;A	Y,Y;O(Y)(E*1),Y;f	Y,J;S	W,J;A	J,J;O(J)(E*1),J;K	I,J;AD	a3;A	24a,J
A	l4+24(FP),I
A	8a,P;U	aa;a3:A	108a,J;f	J,Y;S	W,Y;A	Y,Y;O(Y)(E*1),Y;K	I,Y;AN	a4;A	24a,J
A	l4+24(FP),I
A	8a,P;U	aa;a4:A	104a,Y;f	Y,J;S	W,J;A	J,J;O(J)(E*1),J;K	I,J;AN	a5;A	24a,J
A	l4+24(FP),I
A	8a,P;U	aa;a5:F(Z)(Z*2),P;S	H,P;A	P,P;O(P)(E*1),P;F(H)(Z*2),G;A	G,G;O(E)(G*1),G;f	G,P;S	W,P;A	P,P;O(P)(E*1),P;K	I,P;AN	a6;A	24a,J
A	l4+24(FP),I
A	8a,P;U	aa;a6:f	R,G;S	W,G;A	G,G;O(G)(E*1),G;K	I,G;AN	a7;A	24a,J
A	l4+24(FP),I
A	8a,P;U	aa;a7:A	R,G;f	X,R;F(R)(W*1),P;A	P,P;O(P)(E*1),P;K	I,P;AN	a8;A	24a,J
A	l4+24(FP),I
A	8a,P;U	aa;a8:A	X,R;f	Y,X
A	l4+24(FP),I
K	I,J;SETGE	BL;O	BL,J;K	I,P;BC	R8B;O	R8B,P;L	J,P;T	a9;F(X)(X*2),G;A	80a,J;A	68a,P;S	P,J;A	J,J;g	E,J;AJ(J),J;F(G)(J*1),X;F	4(X),X;AT$3,X;A	8a,P;S	P,X;A	X,X;g	E,X;AJ(X),X;F(G)(J*1),G;F	3(G),G;AT$3,G;S	P,G;A	G,G;g	E,G;AJ(G),G;A	24a,J;S	J,Y;S	Y,G;A	G,G;O(E)(G*1),G;B	120a,Y;u	CL,(E)(Y*1);f	X,R;F(R)(J*1),G;A	G,G;O(E)(G*1),G;B	112a,R;u	CL,(E)(R*1);U	aa;a9:F(X)(X*2),J;F	3(J),J;AT$3,J;A	8a,P;S	P,J;A	J,J;g	E,J;AJ(J),J;F(X)(X*2),X;F	4(X),X;AT$3,X;S	P,X;A	X,X;g	E,X;AJ(X),X;F	1(X),P;AT$1,P;A	24a,I;F(I)(P*1),M;A	108a,W;S	W,M;A	M,M;O(E)(M*1),M;B	136a,W;u	DIB,(E)(W*1);F(Y)(I*1),M;S	M,J;A	J,J;O(E)(J*1),J;B	120a,M;u	BL,(E)(M*1);f	X,R;F(R)(I*1),J;A	J,J;O(E)(J*1),J;B	112a,M;u	BL,(E)(M*1);f	P,G;S	I,G;A	G,G;O(E)(G*1),G;B	128a,J;u	CL,(E)(J*1);A	I,J
A	l4+24(FP),I
A	l2+16(FP),M
A	8a,P;A	36a,W;aa:A	84a,G;AK	G;K	G,$1;Ah	a0;B	·_consts+1480(SB),G;B	·_consts+1488(SB),H;B	·_consts+1496(SB),J;B	·_consts+1504(SB),M;A	88a,P;F(P)(Z*4),P;A	P,64a;A(G)(E*1),G;A	G,76a;A(H)(E*1),H;A	H,20a;A(J)(E*1),J;A	J,4a;A(M)(E*1),M;A	M,32a;A	12a,R;A	100a,W
A	l3+20(FP),Y
A	P,X;A$17,P;A	P,60a;A	X,P;U	ac;ab:n	G;A	R,J;A	P,Z;A	12a,R;A	100a,W;A	64a,X;A	G,P;A	H,60a;A	76a,G;A	20a,H;ac:A	P,44a;f	c,P;A	P,P;B	P,136a;O(P)(E*1),P;A	P,108a;A	44a,H;F(Z)(H*1),J;A	J,J;B	J,128a;O(J)(E*1),J;f	J,P;A	P,56a;F(P)(M*1),G;A	G,G;O(G)(E*1),G;f	Z,H;A	H,H;B	H,120a;O(H)(E*1),H;A	H,104a;A	44a,P;A	P,X;B	X,112a;O(X)(E*1),X;f	X,H;S	M,H;A	H,H;O(H)(E*1),H;F(G)(H*4),G;K	G,W;Aa	ad;A	P,G;A	20a,J;A	Z,P;A	4a,R;U	al;ad:A	P,G;f	R,P;A	P,H;O(H)(E*1),H;A	Z,P;AO	Z;F(Z)(Z*2),Z;S	G,Z;A	Z,Z;O(Z)(E*1),Z;f	Z,H;S	M,H;A	H,H;O(H)(E*1),H;K	Y,H;AD	ae;A	20a,J;A	4a,R;U	al;ae:A	108a,H;f	H,Z;S	M,Z;A	Z,Z;O(Z)(E*1),Z;K	Y,Z;AN	af;A	20a,J;A	4a,R;U	al;af:A	104a,Z;f	Z,H;S	M,H;A	H,H;O(H)(E*1),H;K	Y,H;AN	ag;A	20a,J;A	4a,R;U	al;ag:F(P)(P*2),R;S	G,R;A	R,R;O(R)(E*1),R;F(G)(P*2),W;A	W,W;O(E)(W*1),W;f	W,R;S	M,R;A	R,R;O(R)(E*1),R;K	Y,R;AN	ah;A	20a,J;A	4a,R;U	al;ah:f	J,W;F(W)(M*1),R;A	R,R;O(R)(E*1),R;K	Y,R;AN	ai;A	20a,J;A	4a,R;U	al;ai:A	J,R;f	X,J;S	M,J;A	J,J;O(J)(E*1),J;K	Y,J;AN	aj;A	20a,J;A	4a,R;U	al;aj:A	X,W;f	Z,X;K	I,H;SETGE	DL;O	DL,H;K	I,J;BC	BL;O	BL,J;L	H,J;T	ak;F(X)(X*2),H;A	56a,J;A	76a,R;S	R,J;A	J,J;g	E,J;AJ(J),J;F(H)(J*1),X;F	4(X),X;AT$3,X;A	4a,R;S	R,X;A	X,X;g	E,X;AJ(X),X;F(H)(J*1),H;F	3(H),H;AT$3,H;S	R,H;A	H,H;g	E,H;AJ(H),H;A	20a,J;S	J,Z;S	Z,H;A	H,H;O(E)(H*1),H;B	120a,Z;u	DL,(E)(Z*1);f	X,W;F(W)(J*1),H;A	H,H;O(E)(H*1),H;B	112a,Z;u	DL,(E)(Z*1);U	al;ak:F(X)(X*2),H;F	3(H),H;AT$3,H;A	4a,J;S	J,H;A	H,H;g	E,H;AJ(H),H;F(X)(X*2),X;F	4(X),X;AT$3,X;S	J,X;A	X,X;g	E,X;AJ(X),X;F	1(X),J;AT$1,J;A	20a,I;F(I)(J*1),Y;A	108a,M;S	Y,M;A	M,M;O(E)(M*1),M;B	136a,Y;u	DIB,(E)(Y*1);F(I)(Z*1),M;S	M,H;A	H,H;O(E)(H*1),H;B	120a,M;u	DL,(E)(M*1);f	X,W;F(W)(I*1),H;A	H,H;O(E)(H*1),H;B	112a,M;u	DL,(E)(M*1);f	J,R;F(I)(R*1),H;A	H,H;O(E)(H*1),H;B	128a,J;u	DL,(E)(J*1);A	I,J
A	l4+24(FP),I
A	32a,M;A	4a,R
A	l3+20(FP),Y
al:A	60a,H;AK	H;K	H,$1;Ah	ab;A	P,108a;B	·_consts+1480(SB),G;B	·_consts+1488(SB),H;B	·_consts+1496(SB),J;B	·_consts+1504(SB),M;A(G)(E*1),G;A	G,48a;A(H)(E*1),H;A	H,16a;A(J)(E*1),J;A	J,92a;A(M)(E*1),M;A	M,28a;A	64a,Z;F(Z)(P*4),Z;A	100a,R;A	12a,W;A$17,X;U	an;am:n	G;A	I,J;A	Y,I;A	Z,P;A	100a,R;A	12a,W
A	l3+20(FP),Y
A	G,Z;A	H,X;A	48a,G;A	16a,H;an:A	Z,40a;f	c,Z;A	Z,Z;B	Z,136a;O(Z)(E*1),Z;A	Z,104a;A	40a,H;F(P)(H*1),J;A	J,J;B	J,128a;O(J)(E*1),J;f	J,Z;A	Z,72a;F(Z)(M*1),G;A	G,G;O(G)(E*1),G;f	P,H;A	H,H;B	H,120a;O(H)(E*1),H;A	H,96a;A	40a,Z;A	Z,I;B	I,112a;O(I)(E*1),I;f	I,H;S	M,H;A	H,H;O(H)(E*1),H;F(G)(H*4),G;K	G,R;Aa	ao;A	Z,G;A	16a,J;A	92a,I;A	P,Z
A	l4+24(FP),Y
U	aw;ao:A	Z,G;f	W,Z;A	Z,H;O(H)(E*1),H;A	P,Z;AO	P;F(P)(P*2),P;S	G,P;A	P,P;O(P)(E*1),P;f	P,H;S	M,H;A	H,H;O(H)(E*1),H;K	Y,H;AD	ap;A	16a,J;A	92a,I
A	l4+24(FP),Y
U	aw;ap:A	104a,H;f	H,P;S	M,P;A	P,P;O(P)(E*1),P;K	Y,P;AN	aq;A	16a,J;A	92a,I
A	l4+24(FP),Y
U	aw;aq:A	96a,P;f	P,H;S	M,H;A	H,H;O(H)(E*1),H;K	Y,H;AN	ar;A	16a,J;A	92a,I
A	l4+24(FP),Y
U	aw;ar:F(Z)(Z*2),W;S	G,W;A	W,W;O(W)(E*1),W;F(G)(Z*2),R;A	R,R;O(E)(R*1),R;f	R,W;S	M,W;A	W,W;O(W)(E*1),W;K	Y,W;AN	as;A	16a,J;A	92a,I
A	l4+24(FP),Y
U	aw;as:f	J,R;S	M,R;A	R,R;O(R)(E*1),R;K	Y,R;AN	at;A	16a,J;A	92a,I
A	l4+24(FP),Y
U	aw;at:A	J,R;f	I,J;S	M,J;A	J,J;O(J)(E*1),J;K	Y,J;AN	au;A	16a,J;A	92a,I
A	l4+24(FP),Y
U	aw;au:A	I,W;f	P,I
A	l4+24(FP),Y
K	Y,H;SETGE	DL;O	DL,H;K	Y,J;BC	BL;O	BL,J;L	H,J;T	av;F(I)(I*2),H;A	72a,J;A	48a,I;S	I,J;A	J,J;g	E,J;AJ(J),J;F(H)(J*1),R;F	4(R),R;AT$3,R;A	92a,I;S	I,R;A	R,R;g	E,R;AJ(R),R;F(H)(J*1),H;F	3(H),H;AT$3,H;S	I,H;A	H,H;g	E,H;AJ(H),H;A	16a,J;S	J,P;S	P,H;A	H,H;O(E)(H*1),H;B	120a,P;u	DL,(E)(P*1);f	R,W;F(W)(J*1),H;A	H,H;O(E)(H*1),H;B	112a,P;u	DL,(E)(P*1);U	aw;av:F(I)(I*2),H;F	3(H),H;AT$3,H;A	92a,J;S	J,H;A	H,H;g	E,H;AJ(H),H;F(I)(I*2),I;F	4(I),I;AT$3,I;S	J,I;A	I,I;g	E,I;AJ(I),I;F	1(I),J;AT$1,J;A	16a,Y;F(Y)(J*1),M;A	104a,Z;S	Z,M;A	M,M;O(E)(M*1),M;B	136a,Z;u	DIB,(E)(Z*1);F(P)(Y*1),M;S	M,H;A	H,H;O(E)(H*1),H;B	120a,M;u	DL,(E)(M*1);f	I,W;F(W)(Y*1),H;A	H,H;O(E)(H*1),H;B	112a,I;u	DL,(E)(I*1);f	J,R;F(Y)(R*1),H;A	H,H;O(E)(H*1),H;B	128a,J;u	DL,(E)(J*1);A	Y,J;A	92a,I;A	28a,M;A	108a,Z
A	l4+24(FP),Y
aw:F-1(X),H;K	H,$1;Ah	am
V

TEXT ·Fn29909(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F-32(J),G;A	G,G;B(E)(G*1),G;F	224(J),H;B	G,(E)(H*1);F	192(J),H;B	G,(E)(H*1);F	160(J),H;B	G,(E)(H*1);F	128(J),H;B	G,(E)(H*1);F	96(J),H;B	G,(E)(H*1);F	64(J),H;B	G,(E)(H*1);F	32(J),H;B	G,(E)(H*1);A	J,H;B	G,(E)(H*1)
V

TEXT ·Fn30030(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(Z),P;A	P,80(E);g	·_consts+1512(SB),I;C(I),I;B	64(E),P;k	P,I;AC	a6;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty7(SB),I;k	Z,I;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a1;B	32(I),P;g	·_consts+1512(SB),P;C(P),P;B	64(I),Z;k	Z,P;AC	a4;B	56(I),Z;v$4,P;B(P)(Z*1),R;B	8(P)(Z*1),H;B	Ty7(SB),J;k	R,J;T	a3;A	E,28a;B(H),P
A	l0+8(FP),J
S$32,J
A	l1+12(FP),G
S$32,G;B	I,E
A	l2+16(FP),M
N	P
B	m+0(FP),I
K	40(I),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:S$32,80(I);S	E,E;A	28a,G;AF	G,E
A E,r0+24(FP)
V
a3:B	R,E;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn30033(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(Z),P;A	P,80(E);g	·_consts+1520(SB),I;C(I),I;B	64(E),P;k	P,I;AC	a6;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty0(SB),I;k	Z,I;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B(H),I;N	I
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;g	·_consts+1520(SB),I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty0(SB),J;k	Z,J;T	a3;B(H),I
A	l0+8(FP),J
S$4,J
A	l1+12(FP),G
S$4,G
A	l2+16(FP),M
S$32,M;N	I
B	m+0(FP),I
K	40(I),$0;d	a2;a1:
V
a2:S$32,80(I)
V
a3:B	Z,E;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn30043(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),E;F	12(I),H;A	G,(E)(H*1);A	I,H;A	J,(E)(H*1);F	24(I),H;F(G)(G*2),J;AH$6,J;F(J)(M*1),J;F	21756(J),J;A	J,(E)(H*1);F	20(I),H;BB$1056,G,J;F(J)(M*1),J;F	4476(J),J;A	J,(E)(H*1);F	16(I),H;A	G,J;AH$8,G;F(G)(J*8),G;F(G)(M*1),G;F	3420(G),G;A	G,(E)(H*1)
V

TEXT ·Fn30145(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	M,M;T	a0;A$1,E;U	a5;a0:B	32(E),I;A	M,M;A(M)(I*1),P;K	P,G;T	a1;A$1,E;U	a5;a1:A	G,(I)(M*1);F	96(J),M;A(I)(M*1),I;L	I,I;T	a2;A$1,E;U	a5;a2:B	64(E),M;C	I,I;k	M,I;AC	a8;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty4(SB),I;k	P,I;T	a7
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),I;A	J,M;A	G,J;A	M,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a6;L	E,E;d	a3;A$1,E;U	a5;a3:B	32(I),G
A	l0+8(FP),H
S$92,H;A(H)(G*1),J;L	J,J;d	a4;Q	E,E;U	a5;a4:A$10,(G)(H*1);Q	E,E;a5:
A E,r0+24(FP)
V
a6:Q	E,E
A E,r0+24(FP)
V
a7:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);AB	E,E

TEXT ·Fn30183(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
BH l1+12(FP),X0
B	32(E),H;B	H,48a;S$8,J;A$25651312,G;A$220,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
A	l0+8(FP),H
A	H,I;B$133143986176,P;B	48a,Z;B	P,(Z)(I*1)
BH	l1+12(FP),X0
BH	·gcf32_3f800000(SB),X1;BK	X1,X0;AC	a0;Am	X2,X2;A$256,E;U	a3;a0:BH	·gcf32_43800000(SB),X1;MULSS	X0,X1;Am	X2,X2;BK	X2,X1;AC	a2;BH	·gcf32_4f800000(SB),X3;BK	X3,X1;AZ	a1;A$-1,E;U	a3;a1:CVTTSS2SQ	X1,E;U	a3;a2:Q	E,E;a3:F	228(H),G;BK	X0,X2;A$0,H;Ak	H,E;A	E,(Z)(G*1)
V

TEXT ·Fn30192(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	8(J),M;A(M)(I*1),M;L	M,M;d	a2;F	12(J),P;F	16(J),Z;B	64(E),R;C	M,M;A(P)(I*1),P;A(Z)(I*1),G;k	R,M;AC	a5;B	56(E),I;v$4,M;B(I)(M*1),Z;B	8(I)(M*1),H;B	Ty4(SB),I;k	Z,I;T	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),I;A	P,J;N	I
B	m+0(FP),I
K	40(I),$0;T	a1;B	32(I),G
A	l0+8(FP),H
S$20,H;L	E,E;AS	AL;O	AL,E;AF	E,(G)(H*1);U	a3;a1:
V
a2:B	E,I;a3:S$32,80(I)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn30347(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	332(J),M;A(M)(I*1),M;S$12,M;A$0,(I)(M*1);F	348(J),M;A(M)(I*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a6;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty6(SB),I;k	Z,I;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,28a;B(H),G;N	G
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;A	28a,M;A(M)(I*1),M;S$8,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a4;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty6(SB),J;k	P,J;T	a3;B(H),G
A	l0+8(FP),J
N	G
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
V
a2:S$32,80(G)
V
a3:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn30351(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;F	4(J),M;A(M)(I*1),M;L	M,M;d	a2;S$36,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a4;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty3(SB),I;k	P,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),I;A$1,G;N	I
B	m+0(FP),I
K	40(I),$0;T	a1;B	32(I),E
A	l0+8(FP),G
F	16(G),H;A(E)(H*1),H;L	H,H;T	a0;S$20,G;A$100,(E)(G*1);U	a2;a0:F	304(G),H;A$0,(E)(H*1);F	20(G),H;A$200,(E)(H*1);S$420,G;A(G)(E*1),G;S$112,G;A$0,(E)(G*1)
V
a1:
V
a2:
V
a3:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);AB	E,E

TEXT ·Fn30724(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;L	I,I;T	a0;F	4(J),P;A(P)(H*1),P;K	P,G;AZ	a5;a0:
B	E,m+0(FP)
F	12(J),P;F	8(J),Z;A(Z)(H*1),Z;A(H)(P*1),J;K	Z,G;T	a1;L	I,I;U	a2;a1:
A	M,l2+16(FP)
A	I,l3+20(FP)
A	J,60a;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn37948(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a4
A	l3+20(FP),M
L	M,M;A	60a,J;A	M,I
A	l2+16(FP),M
a2:d	a3;A$1,G;A	J,H;A	M,J;A	I,M;A	H,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn37944(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a4
A E,r0+24(FP)
V
a3:Q	E,E
A E,r0+24(FP)
V
a4:Q	E,E
A E,r0+24(FP)
V
a5:A$1,E
A E,r0+24(FP)
V

TEXT ·Fn30729(SB),$0-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;F	48(J),G;F	28(J),H;F	64(J),I;F	52(J),M;F	88(J),P;F	20(J),Z;A$0,(E)(Z*1);F	56(J),R;F	36(J),W;A$0,(E)(W*1);A$0,(E)(G*1);B(H)(E*1),G;B	G,(E)(I*1);A(E)(M*1),G;A	G,(E)(P*1);B(Z)(E*1),G;B	G,(E)(R*1);B(W)(E*1),G;F	72(J),H;B	G,(E)(H*1);F	44(J),G;B(G)(E*1),G;F	80(J),H;B	G,(E)(H*1)
V

TEXT ·Fn30837(SB),$24-20
D
B m+0(FP),E
C l0+8(FP),J
L	J,J;d	a0
A	J,l0+8(FP)
A	J,H;AP(H)(H*1),H;AP	1(H),H;BSRQ	H,H;g$-32,H;NEGQ	H;S$-48,H;AO	H;r$1,H;C	H,G;A$1,H;AH	G,H;U	a2;a0:Q	E,E
A E,r0+16(FP)
V
a1:A	G,H;a2:A	H,G;Aj	G,G;T	a3;B	G,8a;A	H,4a;N ·gcasmH84(SB);B	8a,E;Aj	E,E;B	E,G;A	4a,H
A	l0+8(FP),J
a3:d	a4;A	J,E;v$16,E;DECQ	E;A	H,I;Q	H,H;DIVQ	G;F(I)(E*1),G;F	1(G),G;r$1,G;K	I,G;T	a1;A	I,E
A E,r0+16(FP)
V
a4:N	Tdiv(SB);AB	E,E

TEXT ·Fn30841(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),E;K	M,$2;AN	a2;a0:A	J,G;u$0,(E)(G*1)
V
a1:n	G;A	H,M;a2:A	G,H;O(E)(H*1),H;L	H,H;d	a0;A	J,I;u	DL,(E)(I*1);F-1(M),H;n	J;K	H,$1;Ah	a1;U	a0

TEXT ·Fn30855(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	72(G),P;A(H)(P*1),P;K	P,$1869968492;d	a0;A$18,E;U	a5;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	J,P;A(P)(H*1),P;F	110(G),Z;A	Z,60a;l(Z)(H*1),Z;F	108(G),R;l(R)(H*1),M;F	20(J),I;A	I,56a;A	P,J;A	Z,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn30795(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a6;L	E,E;T	a5
A	l1+12(FP),I
K	I,$-108;d	a4
A	l0+8(FP),P
K	P,$-20;d	a4;B	32(H),Z;A	60a,R;l(R)(Z*1),M;F	22(P),W;l(W)(Z*1),W;K	W,M;T	a4;F	108(I),W;A	W,Y;l(Y)(Z*1),c;A	56a,X;A	X,E;l(E)(Z*1),E;K	E,c;T	a4;K	W,X;d	a4;B	Z,72a;L	M,M;d	a2;B	Y,64a;AH$3,M;S$24,P;A(P)(Z*1),J;S$112,I;A(I)(Z*1),G;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);B	72a,H;A	60a,I;l(I)(H*1),M;L	M,M;d	a1
A	l0+8(FP),I
S$28,I;A(I)(H*1),J
A	l1+12(FP),I
S$116,I;A(I)(H*1),G
B	m+0(FP),E
B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);B	72a,H;a1:B	64a,I;l(I)(H*1),c
B	m+0(FP),H
A	l1+12(FP),I
A	l0+8(FP),P
B	72a,Z;a2:L	c,c;d	a3;F(c)(c*1),M;S$32,P;A(P)(Z*1),J;S$120,I;A(I)(Z*1),G;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
A	l1+12(FP),I
A	l0+8(FP),P
B	72a,Z;a3:F	124(I),G;A(G)(Z*1),G;F	36(P),H;A(H)(Z*1),J;t$-2,G;t$1,J;AF	J,G;A	G,(Z)(H*1);a4:Q	E,E;a5:
A E,r0+16(FP)
V
a6:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn30987(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	420(J),I;A(I)(H*1),I;L	I,I;Aa	a0
B	E,m+0(FP)
A	G,l1+12(FP)
A	I,44a;F	424(J),M;A(M)(H*1),M;Q	J,J;U	a3;a0:Q	E,E;a1:
A E,r0+16(FP)
V
a2:
B	m+0(FP),E
B	32(E),P;A	52a,M;S$4,M
A	l1+12(FP),G
A	H,J;B	P,H;a3:A	M,52a;A	J,48a;A	M,I;A(I)(H*1),H;A	G,J;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);C 16a,E;L	E,E;d	a4;A	48a,H;n	H;A	44a,I;K	I,H;T	a2;U	a0;a4:A	48a,E;U	a1

TEXT ·Fn31092(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	32(J),P;A(P)(H*1),P;L	P,P;T	a0;A$3,E;U	ag;a0:F	364(P),Z;A(Z)(H*1),Z;L	Z,Z;T	a1;A$3,E;U	ag;a1:S$553,Z;O(Z)(H*1),Z;L	Z,Z;d	a2;A$160,E;U	ag;a2:F	16(J),Z;A(H)(Z*1),Z;A(Z)(H*1),Z;A	Z,R;O(R)(H*1),R;K	R,$255;d	ae;K	R,$30;d	ad;F	8(J),G;F	1(Z),J;A(H)(G*1),G;K	R,$28;T	a5;F	3(Z),I;K	G,I;AN	a3;K	G,J;AN	a4;a3:F	1(Z),G;l(H)(G*1),G;A	G,J;AH$8,G;r$8,J;AF	J,G;AG	G,G;U	af;a4:Q	G,G;U	af;a5:K	R,$29;T	a8;F	5(Z),I;K	G,I;AN	a6;K	G,J;AN	a7;a6:F	1(Z),J;A(J)(H*1),G;A	G,J;An$16,J;Q	G,J;t$-16711936,J;r$8,J;An$24,G;Q	J,G;U	af;a7:Q	G,G;U	af;a8:K	R,$246;Ah	a9;F-139(R),G;U	af;a9:F	2(Z),I;K	G,J;Al	DIB;O	DIB,M;K	G,I;BC	CL;O	CL,G;AF	G,M;K	R,$250;Ah	ab;L	M,M;d	aa;A	J,J;O(H)(J*1),G;AH$8,R;AF	R,G;S$-63124,G;U	af;aa:Q	G,G;U	af;ab:L	M,M;T	ac;Q	G,G;U	af;ac:A	J,J;O(H)(J*1),G;AH$8,R;AF	R,G;S$-64148,G;AO	G;U	af;ad:
B	E,m+0(FP)
A	P,60a;F	8(J),P;A(H)(P*1),G;A	Z,J;Q	M,M;A	M,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn31085(SB);C 24a,E
B	m+0(FP),H
B	32(H),H;AT$16,E;A	60a,P;A	E,G;U	af;ae:F	3(Z),J;O(J)(H*1),G;F	2(Z),J;O(J)(H*1),J;F	1(Z),I;O(I)(H*1),I;AH$8,J;AH$16,I;AF	J,I;AF	I,G;AH$8,G;S$32768,G;AT$16,G;af:F	360(P),J;A	G,(H)(J*1);Q	E,E;ag:
A E,r0+16(FP)
V

TEXT ·Fn31125(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	156(J),H;A(G)(H*1),H;A(H)(G*1),H;F	184(J),I;B$0,(G)(I*1);F	160(J),I;B$0,(G)(I*1);F	168(J),I;B$0,(G)(I*1);F	176(J),I;B$0,(G)(I*1);F	192(J),I;A$0,(G)(I*1);S$188,J;A	H,(G)(J*1);F	20(H),J;A$0,(G)(J*1);F	36(H),I;A$0,(G)(I*1);F	48(H),M;A$0,(G)(M*1);F	28(H),M;B(M)(G*1),M;F	64(H),P;B	M,(G)(P*1);F	52(H),M;A(M)(G*1),M;F	88(H),P;A	M,(G)(P*1);B(J)(G*1),J;F	56(H),M;B	J,(G)(M*1);B(I)(G*1),J;F	72(H),I;B	J,(G)(I*1);F	44(H),J;B(J)(G*1),J;S$80,H;B	J,(G)(H*1);Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn31126(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	188(J),I;A(H)(I*1),I;A(I)(H*1),I;A	I,32a;F	168(J),M;A(M)(H*1),G;A	I,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn30730(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),H
A	l0+8(FP),I
F	172(I),M;A$0,(H)(M*1);F	164(I),M;B$0,(H)(M*1);S$184,I;A	I,36a;A(I)(H*1),G;A	32a,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn30730(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:B	32(H),E
A	l0+8(FP),G
F	192(G),H;u$0,(E)(H*1);A	36a,H;B$0,(E)(H*1);S$176,G;B$0,(E)(G*1)
V

TEXT ·Fn31132(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	M,I;A$0,(H)(I*1);L	G,G;T	a0;A$6,E;U	a3;a0:L	J,J;T	a1;A$6,E;U	a3;a1:AK	G;F	408(J),M;A(H)(M*1),M;K	M,G;Ah	a2;A$6,E;U	a3;a2:S$416,J;AH$4,G;S(H)(J*1),G;S$4,G;A(H)(G*1),G;A	G,(H)(I*1);Q	E,E;a3:
A E,r0+24(FP)
V

TEXT ·Fn31159(SB),$24-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),G;A	J,H;A(G)(H*1),H;F	132(H),I;F	88(H),M;A(M)(G*1),M;F	32(H),P;A(G)(P*1),P;F	8(P),Z;A(G)(Z*1),Z;F	32(Z),R;r$6,R;F	12(M),W;F	12(P),Y;F	14(M),c;F	8(H),X;A(I)(G*1),I;AR	R,(G)(W*1);A(G)(Y*1),R;F	32(R),W;r$6,W;AR	W,(G)(c*1);O(G)(X*1),W;AQ$0,W;AN	a2;F	68(H),P;l(G)(P*1),E;Aj	E,E;T	a0;r$31,R;L	Z,Z;A$2147483647,P;A$-2147483647,Z;AM	Z,P;A$2147483647,E;U	a1;a0:A	R,4a;B	E,W;z$1,W;C	Z,Y;B	Y,c;NEGQ	Y;C	R,X;B	X,P;NEGQ	X;r$31,R;L	Z,Z;Az	Y,c;v$16,c;ORQ	W,c;B	E,Y;B	c,E;A	H,c;Q	H,H;DIVQ	Y;B	E,H;AO	E;L	Z,Z;AM	E,H;A	4a,Z;L	Z,Z;Az	X,P;v$16,P;ORQ	W,P;B	P,E;A	H,P;Q	H,H;DIVQ	Y;A	c,H;a1:
A	J,l0+8(FP)
A	I,0a;F	16(M),Z;A	P,(G)(Z*1);A	E,Z;AO	E;F	20(M),W;F	72(H),Y;g	G,Y;F	28(M),c;F	70(H),X;g	G,X;F	24(M),J;F	74(H),I;g	G,I;B	I,8a;F	32(M),I;S$76,H;g	G,H;S$36,M;C	P,P;L	R,R;s	E,Z;A	Z,(G)(W*1);AG(Y),R;C	Z,Z;y	Z,R;B	R,W;Av$63,R;AP(R)(W*1),R;AP	32768(R),R;z$16,R;t$-64,R;A	R,(G)(c*1);AG(X),R;y	Z,R;B	R,W;Av$63,R;AP(R)(W*1),R;AP	32768(R),R;z$16,R;S$63,R;t$-64,R;A	R,(G)(J*1);B	8a,J;AG(J),J;y	Z,J;B	J,Z;Av$63,J;AP(J)(Z*1),J;AP	32768(J),J;z$16,J;S$32,J;t$-64,J;A	J,(G)(I*1);AG(H),H;y	P,H;B	H,J;Av$63,H;AP(H)(J*1),H;AP	32768(H),H;z$16,H;S$32,H;t$-64,H;A	H,(G)(M*1)
A	l0+8(FP),J
A	0a,I;U	a3;a2:F	28(M),H;A$0,(G)(H*1);F	24(M),H;A	R,(G)(H*1);F	16(M),H;B$281474976776192,R;B	R,(G)(H*1);A	P,H;g	G,H;AG(H),H;F	32(M),P;AH$6,H;A	H,(G)(P*1);F	36(M),H;A	Z,(G)(H*1);a3:F	80(I),H;l(H)(G*1),H;F	24(J),M;A	H,P;AH$6,H;A	H,(G)(M*1);F	102(I),H;l(H)(G*1),H;F	36(J),M;AH$6,H;A	H,(G)(M*1);F	96(I),H;l(H)(G*1),H;S$28,J;f	H,P;AH$6,P;A	P,(G)(J*1);Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn31163(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,G;A(G)(H*1),I;F	1(I),M;F	16(J),P;A(P)(H*1),P;K	P,M;AN	a0;f	P,I;F	1(I),Z;S$20,J;A(H)(J*1),J;S$2,I;K	J,Z;A$0,P;Ak	I,P;A$0,J;Ak	M,J;U	a1;a0:A	P,J;A$1,P;a1:A	J,(H)(G*1);A	P,E
A E,r0+16(FP)
V

TEXT ·Fn31189(SB),$24-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;A(H)(I*1),I;F	140(I),M;F	88(I),P;A(P)(H*1),P;F	32(I),Z;AH$4,G;S(H)(Z*1),G;F	8(G),Z;A(Z)(H*1),Z;F	32(Z),R;r$6,R;F	12(P),W;F	12(G),Y;F	14(P),c;F	8(I),X;A(M)(H*1),M;AR	R,(H)(W*1);A(H)(Y*1),R;F	32(R),W;r$6,W;AR	W,(H)(c*1);O(H)(X*1),W;AQ$0,W;AN	a2;F	68(I),G;l(H)(G*1),E;Aj	E,E;T	a0;r$31,R;L	Z,Z;A$2147483647,G;A$-2147483647,Z;AM	Z,G;A$2147483647,E;U	a1;a0:A	R,4a;B	E,W;z$1,W;C	Z,Y;B	Y,c;NEGQ	Y;C	R,X;B	X,G;NEGQ	X;r$31,R;L	Z,Z;Az	Y,c;v$16,c;ORQ	W,c;B	E,Y;B	c,E;B	H,c;Q	H,H;DIVQ	Y;B	E,H;AO	E;L	Z,Z;AM	E,H;A	4a,Z;L	Z,Z;Az	X,G;v$16,G;ORQ	W,G;B	G,E;A	H,G;Q	H,H;DIVQ	Y;B	c,H;a1:
A	J,l0+8(FP)
A	M,0a;F	16(P),Z;A	G,(H)(Z*1);A	E,Z;AO	E;F	20(P),W;F	72(I),Y;g	H,Y;F	28(P),c;F	70(I),X;g	H,X;F	24(P),J;F	74(I),M;g	H,M;B	M,8a;F	32(P),M;S$76,I;g	H,I;S$36,P;C	G,G;L	R,R;s	E,Z;A	Z,(H)(W*1);AG(Y),R;C	Z,Z;y	Z,R;B	R,W;Av$63,R;AP(W)(R*1),R;AP	32768(R),R;z$16,R;t$-64,R;A	R,(H)(c*1);AG(X),R;y	Z,R;B	R,W;Av$63,R;AP(W)(R*1),R;AP	32768(R),R;z$16,R;S$63,R;t$-64,R;A	R,(H)(J*1);B	8a,J;AG(J),J;y	J,Z;B	Z,J;Av$63,Z;AP(J)(Z*1),J;AP	32768(J),J;z$16,J;S$32,J;t$-64,J;A	J,(H)(M*1);AG(I),J;y	J,G;B	G,J;Av$63,G;AP(J)(G*1),G;AP	32768(G),G;z$16,G;S$32,G;t$-64,G;A	G,(H)(P*1)
A	l0+8(FP),J
A	0a,M;U	a3;a2:F	28(P),I;A$0,(H)(I*1);F	24(P),I;A	R,(H)(I*1);F	16(P),I;B$281474976776192,R;B	R,(H)(I*1);A	G,G;g	H,G;AG(G),G;F	32(P),I;AH$6,G;A	G,(H)(I*1);F	36(P),G;A	Z,(H)(G*1);a3:F	36(M),G;A(H)(G*1),G;F	24(J),I;AH$6,G;A	G,(H)(I*1);F	4(M),G;l(H)(G*1),G;F	36(J),I;AH$6,G;A	G,(H)(I*1);F	40(M),G;A(G)(H*1),G;S$28,J;AH$6,G;AO	G;A	G,(H)(J*1);Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn3122(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;At	G;r$30,G;t$1,G;f	G,H;AH$4,H;F	64(H),J;B E,(j);A J,8a;N ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;A	E,48a;B	32(G),H;F	8(E),I;B$0,(H)(I*1);A	E,I;B$0,(H)(I*1);F	16(E),J;A	J,44a;L	E,E;A$27981276,I;s	E,I;A	I,I;B$0,(H)(I*1);B	G,E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;d	a4
A	l0+8(FP),I
F	19(I),M;O(M)(G*1),M;AQ$1,M;AN	a0;F	216(I),M;A(M)(G*1),M;L	M,M;T	a1;a0:F	32(I),M;U	a2;a1:B	·_consts(SB),P;A(P)(G*1),P;S	M,P;A	P,P;A(P)(G*1),M;a2:A	M,M;A(M)(G*1),M;A	J,P;AH$4,J;A	I,I;O(I)(G*1),I;S$48,H;S	M,J;K	I,$1;T	ab;A	P,I;t$3,P;L	P,P;T	a9;U	a5;a3:Q	E,E
A E,r0+16(FP)
V
a4:A	44a,E
A E,r0+16(FP)
V
a5:AK	I;t$268435455,I;K	I,$3;AN	a7;U	a4;a6:S$64,H;A	I,M;a7:F	8(M),I;B(I)(G*1),I;F	8(H),P;B	I,(G)(P*1);A	M,I;B(I)(G*1),I;A	H,P;B	I,(G)(P*1);F	24(M),I;A	I,I;B(I)(G*1),I;F	24(H),P;A	P,P;B	I,(G)(P*1);F	16(M),I;A	I,I;B(I)(G*1),I;F	16(H),P;A	P,P;B	I,(G)(P*1);F	40(M),I;A	I,I;B(I)(G*1),I;F	40(H),P;A	P,P;B	I,(G)(P*1);F	32(M),I;A	I,I;B(I)(G*1),I;F	32(H),P;A	P,P;B	I,(G)(P*1);F	48(M),I;A	I,I;B(I)(G*1),I;F	48(H),P;A	P,P;B	I,(G)(P*1);F	56(M),I;A	I,I;B(I)(G*1),I;F	56(H),P;A	P,P;B	I,(G)(P*1);F	64(M),I;K	I,J;T	a6;U	a4;a8:AK	P;a9:F	8(M),Z;B(Z)(G*1),Z;F	8(H),R;B	Z,(G)(R*1);A	M,Z;B(Z)(G*1),Z;A	H,R;B	Z,(G)(R*1);S$16,H;S$16,M;K	P,$1;T	a8;U	a5;aa:S$16,H;A	I,M;ab:F	4(M),I;A	I,I;A(I)(G*1),I;A	M,P;A(P)(G*1),P;F	8(M),Z;A	Z,Z;A(Z)(G*1),Z;F	8(H),R;A	R,R;A	Z,(G)(R*1);F	4(H),R;A	R,R;A	I,(G)(R*1);A	H,I;A	P,(G)(I*1);L$65280,Z;d	ac;A	P,I;n(G)(I*1);ac:F	12(M),I;A	I,I;A(I)(G*1),I;F	12(H),P;A	P,P;A	I,(G)(P*1);F	16(M),I;K	I,J;T	aa;U	a4

TEXT ·Fn31220(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;S$16,J;A(H)(J*1),J;F	6(J),I;O(I)(H*1),I;F	7(J),M;O(M)(H*1),M;AH$8,I;AF	I,M;f	M,G;F	9(J),I;O(I)(H*1),I;F	8(J),M;O(M)(H*1),M;AH$8,M;AF	M,I;K	I,G;AC	a0;F(J)(G*2),I;F	10(I),I;A	I,I;O(I)(H*1),I;F(J)(G*2),G;F	11(G),G;A	G,G;O(G)(H*1),G;AH$8,I;AF	I,G;U	a1;a0:Q	G,G;a1:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn3131(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+88(SB),I;F	16(J),G;O(H)(I*1),M;u	DIB,47a;u$1,(H)(I*1);B	·_consts+96(SB),I;B(H)(I*1),M;B	M,48a;B$0,(H)(I*1);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3130(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:B	32(H),E;B	·_consts+96(SB),G;B	48a,H;B	H,(E)(G*1);B	·_consts+88(SB),G;O	47a,H;u	DL,(E)(G*1)
V

TEXT ·Fn31430(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	72(G),P;A(P)(H*1),P;S$16,J;A(H)(J*1),J;K	J,P;T	a0;L	M,M;d	a2;K	G,$-108;d	a2;F	112(G),J;A(H)(J*1),J;L	J,J;d	a2;F	110(G),P;l(H)(P*1),P;L	P,P;d	a2
A	G,l1+12(FP)
A	I,l3+20(FP)
F	12(M),Z;g	H,Z;F	8(M),R;g	H,R;F	4(M),W;g	H,W;A	M,M;g	H,M;C(Z),Z;B	Z,24a;C(R),R;B	R,16a;C(W),W;C(M),M;A	J,E;U	ab;a0:A$6,E;a1:
A E,r0+24(FP)
V
a2:L	I,I;d	a3;A	I,J;S$4,I;A(H)(J*1),J;A(H)(I*1),I;K	G,$-108;d	a4;F	110(G),M;l(H)(M*1),M;L	M,M;d	a4;S$112,G;A	M,P;t$3,M;A(H)(G*1),G;K	P,$4;AZ	a5;Q	E,E;U	a9;a3:Q	E,E;U	a1;a4:Q	E,E;U	a1;a5:Q	E,E;U	a7;a6:S$8,G;A	P,E;a7:A	G,P;S	J,(H)(P*1);F	4(G),P;A	P,P;S	I,(H)(P*1);F	1(E),P;l	P,Z;K	Z,M;T	a6;U	a4;a8:A	W,P;A	Z,E;a9:A	G,Z;S	J,(H)(Z*1);F	4(G),Z;A	Z,Z;S	I,(H)(Z*1);F	8(G),Z;A	Z,Z;S	J,(H)(Z*1);F	12(G),Z;A	Z,Z;S	I,(H)(Z*1);F	16(G),Z;A	Z,Z;S	J,(H)(Z*1);F	20(G),Z;A	Z,Z;S	I,(H)(Z*1);F	24(G),Z;A	Z,Z;S	J,(H)(Z*1);F	28(G),Z;A	Z,Z;S	I,(H)(Z*1);S$32,G;F	4(E),Z;l	Z,R;A	P,W;t$65532,P;K	R,P;T	a8;L	M,M;T	a5;U	a4;aa:
A	l3+20(FP),I
B	24a,Z;B	16a,R;A	G,J
A	l1+12(FP),G
ab:F	4(J),Y;A	J,c;A	Y,Y;AP(Y)(H*1),X;C(X),X;y	X,Z;B	Z,8a;Av$63,Z;B	8a,G;AP(G)(Z*1),G;AP	32768(G),G;z$16,G;y	W,X;AP(c)(H*1),Z;C(Z),Z;y	Z,R;B	R,0a;Av$63,R;B	0a,I;AP(I)(R*1),I;AP	32768(I),I;z$16,I;S	I,G;A	G,(H)(Y*1);y	M,Z;B	X,G;Av$63,X;AP(G)(X*1),G;AP	32768(G),G;z$16,G;B	Z,I;Av$63,Z;AP(I)(Z*1),I;AP	32768(I),I;z$16,I;S	I,G;A	G,(H)(c*1);F	8(J),G;F(E)(P*8),J;K	J,G;Ah	aa
A	l1+12(FP),G
A	l3+20(FP),I
U	a2

TEXT ·Fn3146(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	64(J),M;A(I)(M*1),M;S$24,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a6;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty6(SB),I;k	P,I;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I
A	l0+8(FP),J
F	112(J),M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a4;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty6(SB),I;k	P,I;T	a3;B(H),G;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
S$96,J;B E,(j);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
V
a2:B	32(G),E
A	l0+8(FP),H
S$104,H;A$0,(E)(H*1);S$32,80(G)
V
a3:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn31460(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	64(J),M;O(M)(I*1),P;K	P,$1;T	a1;F	65(J),P;O(P)(I*1),P;K	P,$1;T	a1;F	72(J),P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	M,28a;B(H),G;S$84,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),I;B	G,E;A	28a,M;a1:u$0,(I)(M*1);S$32,80(E)
V
a2:
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn3158(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	M,M;T	a1;B	32(E),H;A	G,I;A(I)(H*1),I;S$-8,I;A	I,I;A(I)(H*1),I;L	I,I;T	a0;Q	J,J;A$9036580,G;Q	M,M;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;Q	E,E
A E,r0+24(FP)
V
a0:A	I,G;n(H)(G*1);A	I,E
A E,r0+24(FP)
V
a1:Q	J,J;A$9029974,G;Q	M,M;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn3159(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F-8(J),H;A	H,H;A(H)(G*1),J;L	J,J;d	a3
B	E,m+0(FP)
B	H,32a;A	J,I;A(I)(G*1),M;F-1(M),P;A	P,(G)(I*1);K	M,$1;d	a0;F	4(J),I;A(I)(G*1),I;L$-1008,I;T	a1;B E,(j);A J,8a;N ·gcasmFwdFn13207(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;B	32a,H;U	a1;a0:B E,(j);A J,8a;N ·gcasmFwdFn13596(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;B	32a,H;a1:A$0,(G)(H*1);U	a3;a2:
V
a3:
V

TEXT ·Fn31610(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	G,G;As	a2
B	E,m+0(FP)
A	J,l0+8(FP)
K	G,$3;A$3,H;CMOVLLS	H,G;A	G,44a;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn14150(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),G
A	l0+8(FP),H
F	12(H),J;A	E,(G)(J*1);L	E,E;T	a0;A$-2,E
A E,r0+16(FP)
V
a0:F	8(H),J;A$0,(G)(J*1);F	4(H),J;A	44a,I;A	I,(G)(J*1);A	H,H;A$0,(G)(H*1);Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:A$-3,E
A E,r0+16(FP)
V

TEXT ·Fn31651(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25829388,(I)(M*1);F	16(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn31674(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);F-1(G),H;K	H,$6;Ah	a0;B	32(E),E;F	141(J),H;l(E)(H*1),I;A	I,M;r$3,I;t$15,I;K	G,I;d	a0;t$65415,M;AH$3,G;AF	G,M;AR	M,(E)(H*1);F	140(J),G;O(E)(G*1),H;t$253,H;u	DL,(E)(G*1);a0:
V

TEXT ·Fn31678(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),I;A	G,M;A(M)(I*1),M;S$48,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a7;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty2(SB),I;k	P,I;T	a6
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),I;A	G,J;N	I
B	m+0(FP),G
K	40(G),$0;T	a0;L	E,E;d	a3;B	32(G),I
A	l0+8(FP),M
F	136(M),P;A(P)(I*1),J;L	J,J;d	a2;A	J,Z;A(Z)(I*1),Z;S$4,Z;g	Z,I;C(I),I;B	64(G),Z;k	Z,I;AC	a5;B	56(G),Z;v$4,I;B(I)(Z*1),R;B	8(I)(Z*1),H;B	Ty6(SB),I;k	R,I;T	a4;A	E,24a;A	P,28a;B(H),I;B	G,E;N	I
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
V
a1:B	32(G),I;A	24a,E
A	l0+8(FP),M
A	28a,P;a2:A	E,(I)(P*1);F	140(M),E;O(I)(E*1),G;t$253,G;u	CL,(I)(E*1);a3:
V
a4:B	R,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);AB	E,E

TEXT ·Fn31709(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	M,I;A(H)(I*1),M;L	M,M;AW	a2;F	141(J),M;l(H)(M*1),M;A	M,P;r$7,M;t$15,M;K	G,M;d	a1;r$11,P;t$15,P;K	G,P;d	a0;A$1,(H)(I*1);U	a2;a0:F	148(J),G;A(G)(H*1),E
A E,r0+24(FP)
V
a1:F	144(J),G;A(G)(H*1),E
A E,r0+24(FP)
V
a2:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn31850(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;A	P,P;A(H)(P*1),Z;L	Z,Z;AW	a4;F	24(G),Z;A(Z)(H*1),Z;K	Z,$1;Ah	a0;F	8(G),P;AI(H)(P*1),X1;U	a1;a0:K	Z,$2;T	a3;F	8(G),P;A(H)(P*1),H;Am	X1,X1;Aq	H,X1;a1:
B	E,m+0(FP)
A	M,l2+16(FP)
BI	X1,X0;A	M,G;A	I,M;B E,(j);A J,8a;AI X0,16a;A G,24a;A M,28a;N ·gcasmFwdFn31851(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
A	l2+16(FP),M
U	a4;a2:Q	E,E
A E,r0+32(FP)
V
a3:A$1,(H)(P*1);A	M,E
A E,r0+32(FP)
V
a4:A	M,E
A E,r0+32(FP)
V

TEXT ·Fn31905(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	8(J),R;A(R)(H*1),R;F	4(J),W;g	H,W;AG(W),W;A	W,Y;r$5,W;F	8(G),c;A(c)(H*1),c;F	4(G),X;g	H,X;AG(X),I;A	I,X;r$5,X;F	8(M),P;A(P)(H*1),P;F	4(M),Z;g	Z,H;AG(H),Z;A	Z,H;r$5,H;L	Y,Y;AM	R,W;L	I,I;AM	c,X;L	Z,Z;AM	P,H;A	X,I;A	M,P;A	H,Z;A	G,M;A	W,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn35552(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:
V

TEXT ·Fn31953(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),J
AI l1+16(FP),X0
B	32(E),H;A	80(E),G;F-16(G),I;A	I,80(E);F	112(J),I;A(H)(I*1),I;L	I,I;d	a1;S$720,I;AI(H)(I*1),X1;Ag	X1,X0;T	a0;JPC	a1;a0:
B	E,m+0(FP)
A	G,36a;AI	X0,(H)(I*1);F-4(G),I;A$0,(H)(I*1);S$-4,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;B	H,E;A	36a,G;a1:A	G,80(E)
V
a2:
V

TEXT ·Fn31957(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;F-16(I),M;A	M,80(E);F	112(J),M;A(H)(M*1),M;L	M,M;d	a0;S$60,M;A(H)(M*1),P;K	P,G;d	a0
B	E,m+0(FP)
A	I,36a;A	G,(H)(M*1);F-4(I),M;A$0,(H)(M*1);F-4(I),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	36a,I;a0:A	I,80(E)
V
a1:
V

TEXT ·Fn31963(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;F-16(I),M;A	M,80(E);F	112(J),M;A(H)(M*1),M;L	M,M;d	a0;S$88,M;A(H)(M*1),P;L	G,G;A$-1,Z;A$1,R;s	R,Z;K	P,Z;d	a0
B	E,m+0(FP)
A	I,36a;A	Z,(H)(M*1);F-4(I),M;A$0,(H)(M*1);F-4(I),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	36a,I;a0:A	I,80(E)
V
a1:
V

TEXT ·Fn31965(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;F-16(I),M;A	M,80(E);F	112(J),M;A(H)(M*1),M;L	M,M;d	a0;S$88,M;A(H)(M*1),P;K	P,G;d	a0
B	E,m+0(FP)
A	I,36a;A	G,(H)(M*1);F-4(I),M;A$0,(H)(M*1);F-4(I),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	36a,I;a0:A	I,80(E)
V
a1:
V

TEXT ·Fn31967(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;F-16(I),M;A	M,80(E);F	112(J),M;A(H)(M*1),M;L	M,M;d	a0;S$54,M;O(H)(M*1),P;O	CL,Z;g	H,M;K	P,Z;d	a0
B	E,m+0(FP)
A	I,36a;F-4(I),P;S$-4,I;L	G,G;AY(M);A$0,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	36a,I;a0:A	I,80(E)
V
a1:
V

TEXT ·Fn31968(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;F-16(I),M;A	M,80(E);F	112(J),M;A(H)(M*1),M;L	M,M;d	a0;S$64,M;A(H)(M*1),P;K	P,G;d	a0
B	E,m+0(FP)
A	I,36a;A	G,(H)(M*1);F-4(I),M;A$0,(H)(M*1);F-4(I),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	36a,I;a0:A	I,80(E)
V
a1:
V

TEXT ·Fn31969(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;F-16(I),M;A	M,80(E);F	112(J),M;A(H)(M*1),M;L	M,M;d	a0;S$736,M;A(H)(M*1),P;K	P,G;d	a0
B	E,m+0(FP)
A	I,36a;A	G,(H)(M*1);F-4(I),M;A$0,(H)(M*1);F-4(I),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	36a,I;a0:A	I,80(E)
V
a1:
V

TEXT ·Fn31970(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;F-16(I),M;A	M,80(E);F	112(J),M;A(H)(M*1),M;L	M,M;d	a0;S$53,M;O(H)(M*1),P;O	CL,Z;g	H,M;K	P,Z;d	a0
B	E,m+0(FP)
A	I,36a;F-4(I),P;S$-4,I;L	G,G;AY(M);A$0,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	36a,I;a0:A	I,80(E)
V
a1:
V

TEXT ·Fn31971(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;F-16(I),M;A	M,80(E);F	112(J),M;A(H)(M*1),M;L	M,M;d	a0;S$52,M;O(H)(M*1),P;O	CL,Z;g	H,M;K	P,Z;d	a0
B	E,m+0(FP)
A	I,36a;F-4(I),P;S$-4,I;L	G,G;AY(M);A$0,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;B	H,E;A	36a,I;a0:A	I,80(E)
V
a1:
V

TEXT ·Fn31983(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),M;A	96(E),I;A	M,P;f	I,P;K	P,$65536;AD	a0;N Hp6(SB);U	a4;a0:B	32(E),I;F-16(M),P;A	P,80(E);F-4(M),P;A$0,(I)(P*1);F-8(M),P;A$25895776,(I)(P*1);A	J,P;A(I)(P*1),P;S$124,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a3;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty0(SB),I;k	Z,I;T	a2
B	E,m+0(FP)
A	M,28a;B(H),I;S$-4,M;N	I
B	m+0(FP),I
K	40(I),$0;d	a1
V
a1:A	28a,E;A	E,80(I)
V
a2:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a3:N	Tbnd(SB);a4:AB	E,E;U	a4

TEXT ·Fn32032(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,G;A(H)(G*1),G;L	G,G;Aa	a0;Q	G,G;U	a5;a0:F	101(J),G;A	G,G;g	H,G;AJ(G),G;F	119(J),I;A	I,I;g	H,I;AJ(I),I;K	I,G;A$19,G;A$1,I;AM	I,G;K	G,$19;T	a2;F	119(J),G;g	H,G;AJ(G),G;L	G,G;AW	a1;A$1,G;U	a5;a1:A$80,E;U	a4;a2:F	101(J),G;g	H,G;AJ(G),G;L	G,G;AW	a3;A$1,G;U	a5;a3:A$8,E;a4:F(E)(J*1),G;A	G,G;A(H)(G*1),G;a5:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn32038(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
AI l1+16(FP),X0
B	32(E),G;F	32(J),H;AR$2,(G)(H*1);F	24(J),H;A	H,36a;A$2,(G)(H*1);F	8(J),H;A	H,32a;B$0,(G)(H*1);F	16(J),H;B$0,(G)(H*1);F	28(J),H;A$26254004,(G)(H*1);A	J,H;A$25842148,(G)(H*1);S$28,J;B E,(j);A J,8a;N ·Fn35503(SB)
B	m+0(FP),G
K	40(G),$0;d	a0;Q	E,E
A E,r0+24(FP)
V
a0:B	32(G),G;A	32a,H
AI	l1+16(FP),X0
AI	X0,(G)(H*1);A	36a,H;A$1,(G)(H*1)
A	l0+8(FP),E
A E,r0+24(FP)
V

TEXT ·Fn32039(SB),$48-28
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),G
B	32(E),G;F	32(J),H;AR$2,(G)(H*1);F	24(J),H;A	H,36a;A$2,(G)(H*1);F	8(J),H;A	H,32a;B$0,(G)(H*1);F	16(J),H;B$0,(G)(H*1);F	28(J),H;A$26254004,(G)(H*1);A	J,H;A$25842148,(G)(H*1);S$28,J;B E,(j);A J,8a;N ·Fn35503(SB)
B	m+0(FP),G
K	40(G),$0;d	a0;Q	E,E
A E,r0+24(FP)
V
a0:B	32(G),G;A	32a,H
B	l1+16(FP),J
B	J,(G)(H*1);A	36a,H;A$5,(G)(H*1)
A	l0+8(FP),E
A E,r0+24(FP)
V

TEXT ·Fn32056(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	24(J),I;A(I)(H*1),I;K	I,$3;d	a1;A	G,G;A(H)(G*1),I;L	I,I;AW	a0;A$3,(H)(G*1);a0:F	28(J),E
A E,r0+16(FP)
V
a1:F	8(J),I;A(H)(I*1),I;L	I,I;T	a3;A	G,G;A(H)(G*1),I;L	I,I;AW	a2;A$7,(H)(G*1);a2:F	28(J),I;a3:A	I,E
A E,r0+16(FP)
V

TEXT ·Fn32062(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	J,G;g	32(E),G;A$25842204,(G);S$4,J;B E,(j);A J,8a;N ·gcasmFwdFn34399(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,44a
A	l0+8(FP),J
S$40,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn34399(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0
A	l1+12(FP),H
A	l0+8(FP),I
K	H,I;d	a2;A	E,40a;S$4,H;B	G,E;A	44a,J;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn34404(SB)
B	m+0(FP),E
K	40(E),$0;T	a0
A	l1+12(FP),G
S$40,G;A	40a,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn34404(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:
A	l0+8(FP),I
a2:A	I,E
A E,r0+16(FP)
V

TEXT ·Fn32161(SB),$32-12
D
B m+0(FP),E
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);B	·_consts+1528(SB),M;A(M)(I*1),J;L	J,J;d	a2;A	J,M;A(M)(I*1),M;S$4,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a5;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a4
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;U	a3;a1:Q	E,E
A E,r0+8(FP)
V
a2:B	E,G;a3:g	·_consts+1528(SB),I;A$0,(I);S$32,80(G);A$1,E
A E,r0+8(FP)
V
a4:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn32166(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,I;A(I)(H*1),H;L	H,H;Aa	a0;Q	G,G;U	a2;a0:
B	E,m+0(FP)
B	I,56a;A	G,M;A$19,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn31686(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;B	56a,H;A(H)(G*1),G;L	G,G;Aa	a1;Q	G,G;U	a2;a1:C	E,G;AP(G)(G*2),G;B	G,H;v$2,G;AP	17(G),J;B	J,I;Av$63,J;B$-2912643801112034465,E;B	H,M;y	I;AP(H)(M*4),H;AP	17(H),H;Av$4,H;BF	J,H;AP(H)(H*8),J;AP(H)(J*2),H;BF	H,G;g$17,G;Aj	G,G;A$12,H;B$-7,J;Az	J,H;k	H,G;SETLE	CL;O	CL,G;a2:A	G,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn32191(SB),$32-12
D
B m+0(FP),E
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);B	·_consts+1536(SB),M;A(M)(I*1),J;L	J,J;d	a2;A	J,M;A(M)(I*1),M;S$4,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a5;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a4
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H;g	·_consts+1536(SB),H;A$0,(H);U	a3;a1:Q	E,E
A E,r0+8(FP)
V
a2:B	E,G;a3:S$32,80(G);A$1,E
A E,r0+8(FP)
V
a4:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn3225(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+88(SB),I;F	16(J),G;O(H)(I*1),M;u	DIB,47a;u$1,(H)(I*1);B	·_consts+96(SB),I;B(H)(I*1),M;B	M,48a;B$0,(H)(I*1);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3224(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:B	32(H),E;B	·_consts+96(SB),G;B	48a,H;B	H,(E)(G*1);B	·_consts+88(SB),G;O	47a,H;u	DL,(E)(G*1)
V

TEXT ·Fn32276(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;B	H,40a;A$25849456,(G)(H*1);S$212,J;B E,(j);A J,8a;N ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
S$144,J;B E,(j);A J,8a;N ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;B	40a,H;A$25849596,(G)(H*1)
A	l0+8(FP),J
S$72,J;B E,(j);A J,8a;N ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
S$4,J;B E,(j);A J,8a;N ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a0
A	l0+8(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn32347(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25852604,(I)(M*1);F	112(J),M;A(M)(I*1),M;L	M,M;d	a1;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
B(H),G;A	M,J;w$-24;N	G;w$24
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn35751(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:S$32,80(G)
A E,r0+16(FP)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn32350(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25852656,(I)(M*1);F	8(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn32366(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$360,J;B E,(j);A J,8a;N ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;L	E,E;d	a2;A	E,44a;A	E,J;B	G,E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·Fn32062(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;A	E,40a;B	32(H),I;A	E,M;A$25853212,(I)(M*1);F	80(E),J
A	l0+8(FP),G
S$80,G;B	H,E;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn32445(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	40a,J;S$320,J
A	l0+8(FP),G
S$320,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn34402(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:A	44a,E;a2:
A E,r0+16(FP)
V

TEXT ·Fn32392(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	8(J),H;B$0,(G)(H*1);F	4(J),H;u$0,(G)(H*1);F	16(J),H;AR$0,(G)(H*1);F	24(J),H;B$0,(G)(H*1);F	32(J),H;B$0,(G)(H*1);F	40(J),H;B$0,(G)(H*1);F	48(J),H;B$0,(G)(H*1);F	56(J),H;AR$0,(G)(H*1);A	J,H;A$25855028,(G)(H*1);A	J,E
A E,r0+16(FP)
V

TEXT ·Fn3240(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+88(SB),I;F	16(J),G;O(H)(I*1),M;u	DIB,47a;u$1,(H)(I*1);B	·_consts+96(SB),I;B(H)(I*1),M;B	M,48a;B$0,(H)(I*1);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3239(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:B	32(H),E;B	·_consts+96(SB),G;B	48a,H;B	H,(E)(G*1);B	·_consts+88(SB),G;O	47a,H;u	DL,(E)(G*1)
V

TEXT ·Fn3245(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;At	G;r$30,G;t$1,G;f	G,H;AH$4,H;F	64(H),J;B E,(j);A J,8a;N ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;A	E,48a;B	32(G),H;F	8(E),I;B$0,(H)(I*1);A	E,I;B$0,(H)(I*1);A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn3226(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;A	48a,J;S$16,J;A	J,44a
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;d	a4
A	l0+8(FP),I
F	19(I),M;O(M)(G*1),M;AQ$1,M;AN	a0;F	216(I),M;A(M)(G*1),M;L	M,M;T	a1;a0:F	32(I),M;U	a2;a1:B	·_consts(SB),P;A(P)(G*1),P;S	M,P;A	P,P;A(P)(G*1),M;a2:A	M,M;A(M)(G*1),M;A	J,P;AH$4,J;A	I,I;O(I)(G*1),I;S$48,H;S	M,J;K	I,$1;T	ab;A	P,I;t$3,P;L	P,P;T	a9;U	a5;a3:Q	E,E
A E,r0+16(FP)
V
a4:A	44a,E
A E,r0+16(FP)
V
a5:AK	I;t$268435455,I;K	I,$3;AN	a7;U	a4;a6:S$64,H;A	I,M;a7:F	8(M),I;B(I)(G*1),I;F	8(H),P;B	I,(G)(P*1);A	M,I;B(I)(G*1),I;A	H,P;B	I,(G)(P*1);F	24(M),I;A	I,I;B(I)(G*1),I;F	24(H),P;A	P,P;B	I,(G)(P*1);F	16(M),I;A	I,I;B(I)(G*1),I;F	16(H),P;A	P,P;B	I,(G)(P*1);F	40(M),I;A	I,I;B(I)(G*1),I;F	40(H),P;A	P,P;B	I,(G)(P*1);F	32(M),I;A	I,I;B(I)(G*1),I;F	32(H),P;A	P,P;B	I,(G)(P*1);F	48(M),I;A	I,I;B(I)(G*1),I;F	48(H),P;A	P,P;B	I,(G)(P*1);F	56(M),I;A	I,I;B(I)(G*1),I;F	56(H),P;A	P,P;B	I,(G)(P*1);F	64(M),I;K	I,J;T	a6;U	a4;a8:AK	P;a9:F	8(M),Z;B(Z)(G*1),Z;F	8(H),R;B	Z,(G)(R*1);A	M,Z;B(Z)(G*1),Z;A	H,R;B	Z,(G)(R*1);S$16,H;S$16,M;K	P,$1;T	a8;U	a5;aa:S$16,H;A	I,M;ab:F	4(M),I;A	I,I;A(I)(G*1),I;A	M,P;A(P)(G*1),P;F	8(M),Z;A	Z,Z;A(Z)(G*1),Z;F	8(H),R;A	R,R;A	Z,(G)(R*1);F	4(H),R;A	R,R;A	I,(G)(R*1);A	H,I;A	P,(G)(I*1);L$65280,Z;d	ac;A	P,I;n(G)(I*1);ac:F	12(M),I;A	I,I;A(I)(G*1),I;F	12(H),P;A	P,P;A	I,(G)(P*1);F	16(M),I;K	I,J;T	aa;U	a4

TEXT ·Fn32556(SB),$112-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),P;A	P,84a;F-48(P),Z;A	Z,68a;A	Z,80(E);F	12(J),R;A(R)(H*1),W;F	8(J),Y;AP(Y)(H*1),c;AG(c),c;A	c,X;r$5,c;L	X,X;AM	W,c;L	c,c;T	a0;Q	I,I;U	af;a0:A	R,100a;A	Y,96a;F	4(J),W;A	W,64a;Q	I,I;Q	c,c;Q	X,X;Q	I,I;A	I,88a;Q	I,I;U	a2;a1:A	Y,G
A	l0+8(FP),J
A	I,M;A	96a,Y;A	R,I;A	P,c;A	W,X;A	Z,88a;A	84a,P;A	68a,Z;A	100a,R;A	64a,W;a2:L	I,I;As	ae;d	a7;L	c,c;T	a3;A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;K	I,Y;AD	a9;A	64a,W;U	a8;a3:K	c,$2;T	a8;A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;K	I,Y;AZ	a4;A	64a,W;U	a8;a4:F-1(Y),R;K	I,R;d	a5;A	64a,W;U	a8;a5:F	20(J),R;A(H)(R*1),R;AQ$1,W;AN	a6;F	10(J),R;a6:F(R)(I*2),R;A	R,R;l(H)(R*1),R;K	R,$39;d	aa;A	64a,W;U	a8;a7:A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;L	Y,Y;Aa	ad;A	64a,W;a8:F-28(P),R;A	88a,Y;A	Y,(H)(R*1);F-32(P),R;A	I,(H)(R*1);F-20(P),Y;A	X,(H)(Y*1);A	Z,Y;F-24(P),X;A	c,(H)(X*1);B(H)(R*1),R;B	R,(H)(Y*1);B(H)(X*1),R;F-40(P),Y;B	R,(H)(Y*1);F-16(P),J;A	Z,G;A	M,I;A	W,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn32357(SB)
B	m+0(FP),E
B	32(E),H
A	l2+16(FP),I
A	I,P;A(H)(P*1),P;L	P,P;AW	ac;A	84a,J;F-8(J),P;F-12(J),Z;F-16(J),R;F-4(J),W;A(H)(W*1),W;A(H)(P*1),P;A(H)(Z*1),Z;A(H)(R*1),R
A	l1+12(FP),Y
K	Y,W;T	a1;U	ab;a9:Q	I,I;U	af;aa:Q	I,I;U	af;ab:A	Y,G
A	l0+8(FP),J
A	I,M;A	84a,P;A	68a,Z;A$1,I;U	af;ac:
A	l1+12(FP),G
A	l0+8(FP),J
A	I,M;A	84a,P;A	68a,Z;Q	I,I;U	af;ad:Q	I,I;U	af;ae:Q	I,I;af:A	P,80(E);L	I,I;d	ag;A$1,G;U	bv;ag:A	Z,80(E);F	76(J),R;A(H)(R*1),W;F	72(J),Y;AP(H)(Y*1),c;AG(c),c;A	c,X;r$5,c;L	X,X;AM	W,c;L	c,c;T	ah;Q	I,I;U	aw;ah:A	R,100a;A	Y,96a;F	68(J),W;A	W,60a;Q	I,I;Q	c,c;Q	X,X;Q	I,I;A	I,80a;Q	I,I;U	aj;ai:A	Y,G
A	l0+8(FP),J
A	I,M;A	96a,Y;A	R,I;A	P,c;A	W,X;A	Z,80a;A	84a,P;A	68a,Z;A	100a,R;A	60a,W;aj:L	I,I;As	av;d	ao;L	c,c;T	ak;A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;K	I,Y;AD	aq;A	60a,W;U	ap;ak:K	c,$2;T	ap;A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;K	I,Y;AZ	al;A	60a,W;U	ap;al:F-1(Y),R;K	I,R;d	am;A	60a,W;U	ap;am:F	84(J),R;A(H)(R*1),R;AQ$1,W;AN	an;F	74(J),R;an:F(R)(I*2),R;A	R,R;l(H)(R*1),R;K	R,$39;d	ar;A	60a,W;U	ap;ao:A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;L	Y,Y;Aa	au;A	60a,W;ap:F-28(P),R;A	80a,Y;A	Y,(H)(R*1);F-32(P),R;A	I,(H)(R*1);F-20(P),Y;A	X,(H)(Y*1);F-24(P),Y;A	c,(H)(Y*1);B(H)(R*1),R;A	Z,c;B	R,(H)(c*1);B(H)(Y*1),R;F-40(P),Y;B	R,(H)(Y*1);F-16(P),J;A	Z,G;A	M,I;A	W,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn32357(SB)
B	m+0(FP),E
B	32(E),H
A	l2+16(FP),I
A	I,P;A(H)(P*1),P;L	P,P;AW	at;A	84a,J;F-8(J),P;F-12(J),Z;F-16(J),R;F-4(J),W;A(H)(W*1),W;A(H)(P*1),P;A(H)(Z*1),Z;A(H)(R*1),R
A	l1+12(FP),Y
K	Y,W;T	ai;U	as;aq:Q	I,I;U	aw;ar:Q	I,I;U	aw;as:A	Y,G
A	l0+8(FP),J
A	I,M;A	84a,P;A	68a,Z;A$1,I;U	aw;at:
A	l1+12(FP),G
A	l0+8(FP),J
A	I,M;A	84a,P;A	68a,Z;Q	I,I;U	aw;au:Q	I,I;U	aw;av:Q	I,I;aw:A	P,80(E);L	I,I;d	ax;A$1,G;U	bv;ax:A	Z,80(E);F	140(J),R;A(H)(R*1),W;F	136(J),Y;AP(H)(Y*1),c;AG(c),c;A	c,X;r$5,c;L	X,X;AM	W,c;L	c,c;T	ay;Q	I,I;U	bd;ay:A	R,100a;A	Y,96a;F	132(J),W;A	W,56a;Q	I,I;Q	c,c;Q	X,X;Q	I,I;A	I,76a;Q	I,I;U	b0;az:A	Y,G
A	l0+8(FP),J
A	I,M;A	96a,Y;A	R,I;A	P,c;A	W,X;A	Z,76a;A	84a,P;A	68a,Z;A	100a,R;A	56a,W;b0:L	I,I;As	bc;d	b5;L	c,c;T	b1;A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;K	I,Y;AD	b7;A	56a,W;U	b6;b1:K	c,$2;T	b6;A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;K	I,Y;AZ	b2;A	56a,W;U	b6;b2:F-1(Y),R;K	I,R;d	b3;A	56a,W;U	b6;b3:F	148(J),R;A(H)(R*1),R;AQ$1,W;AN	b4;F	138(J),R;b4:F(R)(I*2),R;A	R,R;l(H)(R*1),R;K	R,$39;d	b8;A	56a,W;U	b6;b5:A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;L	Y,Y;Aa	bb;A	56a,W;b6:F-28(P),R;A	76a,Y;A	Y,(H)(R*1);F-20(P),R;F-32(P),Y;A	I,(H)(Y*1);A	X,(H)(R*1);A	Z,R;F-24(P),X;A	c,(H)(X*1);B(H)(Y*1),Y;B	Y,(H)(R*1);B(H)(X*1),R;F-40(P),Y;B	R,(H)(Y*1);F-16(P),J;A	Z,G;A	M,I;A	W,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn32357(SB)
B	m+0(FP),E
B	32(E),H
A	l2+16(FP),I
A	I,P;A(H)(P*1),P;L	P,P;AW	ba;A	84a,J;F-8(J),P;F-12(J),Z;F-16(J),R;F-4(J),W;A(H)(W*1),W;A(H)(P*1),P;A(H)(Z*1),Z;A(H)(R*1),R
A	l1+12(FP),Y
K	Y,W;T	az;U	b9;b7:Q	I,I;U	bd;b8:Q	I,I;U	bd;b9:A	Y,G
A	l0+8(FP),J
A	I,M;A	84a,P;A	68a,Z;A$1,I;U	bd;ba:
A	l1+12(FP),G
A	l0+8(FP),J
A	I,M;A	84a,P;A	68a,Z;Q	I,I;U	bd;bb:Q	I,I;U	bd;bc:Q	I,I;bd:A	P,80(E);L	I,I;d	be;A$1,G;U	bv;be:A	Z,80(E);F	204(J),R;A(H)(R*1),W;F	200(J),Y;AP(H)(Y*1),c;AG(c),c;A	c,X;r$5,c;L	X,X;AM	W,c;L	c,c;T	bf;Q	G,G;U	bu;bf:A	R,100a;A	Y,96a;F	196(J),W;A	W,52a;Q	I,I;Q	c,c;Q	X,X;Q	I,I;A	I,72a;Q	I,I;U	bh;bg:A	Y,G
A	l0+8(FP),J
A	I,M;A	96a,Y;A	R,I;A	P,c;A	W,X;A	Z,72a;A	84a,P;A	68a,Z;A	100a,R;A	52a,W;bh:L	I,I;As	bt;d	bm;L	c,c;T	bi;A(H)(R*1),J;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,R;L	R,R;AM	J,Y;K	I,Y;As	bn;U	bo;bi:K	c,$2;T	bn;A(H)(R*1),R;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,W;L	W,W;AM	R,Y;K	I,Y;AZ	bj;A	52a,W;U	bn;bj:F-1(Y),R;K	I,R;d	bk;A	52a,W;U	bn;bk:F	212(J),R;A(H)(R*1),R;AQ$1,W;AN	bl;F	202(J),R;bl:F(R)(I*2),R;A	R,R;l(H)(R*1),R;K	R,$39;d	bp;A	52a,W;U	bn;bm:A(H)(R*1),J;g	H,Y;AG(Y),Y;A	Y,92a;r$5,Y;A	92a,R;L	R,R;AM	J,Y;L	Y,Y;Aa	bs;bn:F-28(P),R;A	72a,Y;A	Y,(H)(R*1);F-20(P),R;F-24(P),Y;F-32(P),G;A	I,(H)(G*1);A	X,(H)(R*1);A	c,(H)(Y*1);B(H)(G*1),R;A	Z,c;B	R,(H)(c*1);B(H)(Y*1),R;F-40(P),Y;B	R,(H)(Y*1);F-16(P),J;A	Z,G;A	M,I;A	W,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn32357(SB)
B	m+0(FP),E
B	32(E),H
A	l2+16(FP),I
A	I,P;A(H)(P*1),P;L	P,P;AW	br;A	84a,J;F-8(J),P;F-12(J),Z;F-16(J),R;F-4(J),W;A(H)(W*1),W;A(H)(P*1),P;A(H)(Z*1),Z;A(H)(R*1),R
A	l1+12(FP),Y
K	Y,W;T	bg;U	bq;bo:Q	G,G;U	bu;bp:Q	G,G;U	bu;bq:A	J,P;A$1,G;U	bu;br:A	84a,P;Q	G,G;U	bu;bs:Q	G,G;U	bu;bt:Q	G,G;bu:A	P,80(E);bv:A	G,E
A E,r0+24(FP)
V

TEXT ·Fn32576(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	4(G),H;A(H)(E*1),I;F	4(J),M;A	I,(E)(M*1);A$0,(E)(H*1);F	8(G),H;A(E)(H*1),I;F	8(J),M;A	I,(E)(M*1);A$0,(E)(H*1);F	12(G),H;A(E)(H*1),I;F	12(J),M;A	I,(E)(M*1);A$0,(E)(H*1);S$16,G;A(E)(G*1),H;S$16,J;A	H,(E)(J*1);A$0,(E)(G*1)
V

TEXT ·Fn32580(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	72(J),I;A(I)(H*1),I;L	I,I;AW	a0;Q	G,G;U	a1;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F	20(J),M;A(M)(H*1),M;F	8(J),P;l(P)(H*1),P;F	10(J),Z;F	12(J),R;A(R)(H*1),H;AG	P,G;A	G,R;r$5,R;L$2,P;s	Z,M;L	G,G;AM	H,R;K	R,$2;A$2,H;A	R,G;Ac	H,R;f	R,G;F(M)(R*2),J;K	I,G;AM	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35775(SB);C 16a,E
B	m+0(FP),H
B	32(H),I
A	l0+8(FP),J
A	E,G;B	H,E;B	I,H;a1:F	80(J),I;A(I)(H*1),I;L	I,I;Aa	a2;A	G,44a;F	76(J),M;A(M)(H*1),M;n	M;F	20(J),P;A(H)(P*1),P;F	8(J),Z;l(H)(Z*1),Z;F	10(J),R;F	12(J),W;A(H)(W*1),H;AG	Z,G;A	G,W;r$5,W;L$2,Z;s	R,P;L	G,G;AM	H,W;K	W,M;A	W,G;Ac	M,W;L	M,M;A$0,H;CMOVLGE	W,H;f	H,G;F(P)(H*2),J;K	I,G;AM	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35775(SB);C 16a,E;A	44a,H;F(H)(E*1),G;a2:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn32606(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,I;A(I)(H*1),I;A	J,M;A	I,(H)(M*1);F	4(J),I;A(I)(H*1),J;L	J,J;d	a2
B	E,m+0(FP)
A	G,l1+12(FP)
A	I,36a;F	8(J),M;O(H)(M*1),M;L	M,M;d	a0;A	J,32a;A	J,G;A(G)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	32a,J;a0:B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),H
A	l1+12(FP),G
A	36a,I;U	a2;a1:
V
a2:F	4(G),E;B(H)(E*1),G;B	G,(H)(I*1);A$0,(H)(E*1)
V

TEXT ·Fn32621(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25857988,(I)(M*1);F	4(J),M;A(M)(I*1),P;L	P,P;d	a2;A	P,Z;A(Z)(I*1),Z;S$4,Z;g	Z,I;C(I),I;B	64(E),Z;k	Z,I;AC	a4;B	56(E),Z;v$4,I;B(Z)(I*1),R;B	8(Z)(I*1),H;B	Ty6(SB),I;k	R,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,28a;B(H),G;A	P,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;B	G,E
A	l0+8(FP),J
A	28a,M;U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:A$0,(I)(M*1);S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	R,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn3265(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	I,48a;F-16(I),H;F-4(I),P;g	32(E),P;A	H,80(E);A$0,(P);S$-4,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn34894(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A$-1,G;U	a1;a0:B	G,E;A	H,G;a1:A	G,52a
A	l0+8(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn34897(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;A	52a,H;n	H;K	E,$-1;T	a0;A	48a,J;A	J,80(G);A	H,E
A E,r0+24(FP)
V
a2:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn32658(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25858528,(I)(M*1);F	4(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn32659(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25858528,(I)(M*1);F	4(J),M;A(M)(I*1),M;L	M,M;d	a1;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
B(H),G;A	M,J;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:S$32,80(G)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn32717(SB),$32-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A(M)(I*1),M;AK	M;K	M,$1;Ah	a2;F	4(J),M;A(M)(I*1),J;L	J,J;T	a1;B	E,G;U	a3;a1:A	J,M;A(M)(I*1),M;S$4,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a5;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a4
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;d	a3
V
a2:B	E,G;a3:S$32,80(G)
V
a4:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn32757(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25862108,(I)(M*1);F	16(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn32777(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);B E,(j);N ·Fn34393(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a1;A	E,J;B	G,E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn32778(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),I
A	l0+8(FP),M
A	M,M;A(I)(M*1),P;L	P,P;Aa	a0;Q	H,H;U	a3;a0:F	16(E),P;A(P)(I*1),J;A	J,P;A(P)(I*1),P;S$16,P;g	P,I;C(I),I;B	64(H),P;k	P,I;AC	a5;B	56(H),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),I;B	Ty2(SB),P;k	Z,P;T	a4;A	E,52a;B	M,56a;B(I),G;B	H,E;B	I,H;w$-24;N	G;w$24
B	m+0(FP),G
K	40(G),$0;T	a1;A	E,48a;B	G,E;A	52a,J;B E,(j);A J,8a;N ·gcasmFwdFn34825(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:A	48a,H;L	H,H;T	a3;B	32(G),G;B	56a,H;A$7,(G)(H*1);Q	H,H;a3:A	H,E
A E,r0+16(FP)
V
a4:B	Z,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);AB	E,E

TEXT ·Fn32781(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn32778(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),I
A	l1+12(FP),M
A	M,M;A(I)(M*1),P;L	P,P;Aa	a0;Q	H,H;U	a3;a0:F	16(E),P;A(P)(I*1),J;A	J,P;A(P)(I*1),P;S$16,P;g	P,I;C(I),I;B	64(H),P;k	P,I;AC	a5;B	56(H),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),I;B	Ty2(SB),P;k	Z,P;T	a4;A	E,52a;B	M,56a;B(I),G;B	H,E;B	I,H;w$-24;N	G;w$24
B	m+0(FP),G
K	40(G),$0;T	a1;A	E,48a;B	G,E;A	52a,J;B E,(j);A J,8a;N ·gcasmFwdFn34825(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:A	48a,H;L	H,H;T	a3;B	32(G),G;B	56a,H;A$7,(G)(H*1);Q	H,H;a3:A	H,E
A E,r0+16(FP)
V
a4:B	Z,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);AB	E,E

TEXT ·Fn32808(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$25,(H)(M*1);F-8(G),M;A$25862788,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32815(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$13,(H)(M*1);F-8(G),M;A$25862972,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32823(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$11,(H)(M*1);F-8(G),M;A$25863244,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32839(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$9,(H)(M*1);F-8(G),M;A$25863632,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32860(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$12,(H)(M*1);F-8(G),M;A$25864076,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32865(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);F-4(G),M;A$8,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-8(G),M;A$25864224,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32867(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$12,(H)(M*1);F-8(G),M;A$25864288,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32887(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$10,(H)(M*1);F-8(G),M;A$25865234,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32889(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$13,(H)(M*1);F-8(G),M;A$25865256,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32891(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$12,(H)(M*1);F-8(G),M;A$25865320,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32893(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$11,(H)(M*1);F-8(G),M;A$25865346,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32895(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),G;A	G,36a;F-16(G),I;A	I,80(E);F	4(J),M;AR$2,(H)(M*1);A	J,M;A$26254004,(H)(M*1);F-4(G),M;A$7,(H)(M*1);F-8(G),M;A$25865408,(H)(M*1);B(H)(M*1),M;A	I,P;B	M,(H)(P*1);A	I,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35561(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:A	36a,E;A	E,80(H)
V

TEXT ·Fn32975(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25867676,(I)(M*1);F	12(J),M;A(M)(I*1),P;L	P,P;d	a2;A	P,Z;A(Z)(I*1),Z;S$4,Z;g	Z,I;C(I),I;B	64(E),Z;k	Z,I;AC	a4;B	56(E),Z;v$4,I;B(Z)(I*1),R;B	8(Z)(I*1),H;B	Ty6(SB),I;k	R,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,28a;B(H),G;A	P,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;B	G,E
A	l0+8(FP),J
A	28a,M;U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:A$0,(I)(M*1);S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	R,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn33034(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A$25873524,(G)(H*1);F	364(J),H;A(H)(G*1),H;L	H,H;d	a0;A	H,44a;F	68(H),J;B E,(j);A J,8a;N ·Fn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a2;A	44a,J;S$4,J;B E,(j);A J,8a;N ·Fn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a2;A	44a,J;B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),G
A	l0+8(FP),J
a0:F	32(J),H;O(G)(H*1),H;L	H,H;d	a1;F	24(J),H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),G
K	40(G),$0;T	a2
A	l0+8(FP),J
a1:A	J,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn33066(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	8(J),I;B$10,(H)(I*1);A	J,I;B$0,(H)(I*1);S$16,J;A	M,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;B	32(H),I
A	l0+8(FP),J
F	92(J),P;A$0,(I)(P*1);F	88(J),P
A	l1+12(FP),Z
A	Z,(I)(P*1);F	80(J),P;B$0,(I)(P*1);F	20(J),P;l(I)(P*1),I;K	I,$32;AZ	a2;A	E,G
A	l3+20(FP),M
B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn33067(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+24(FP)
V
a1:
A	l0+8(FP),J
a2:A	J,E
A E,r0+24(FP)
V

TEXT ·Fn33098(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25874084,(I)(M*1);F	4(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn33107(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25874276,(I)(M*1);F	16(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn33168(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A(G)(H*1),I;F	8(I),M;A(G)(M*1),G;K	G,$2;As	a3
B	E,m+0(FP)
B	H,48a;A	I,44a;A$824,J;B E,(j);A J,8a;N ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;L	E,E;d	a2;A	E,J;B	G,E;A	44a,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn33144(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;A	E,40a;B	H,E;A	44a,J;B E,(j);A J,8a;N ·gcasmFwdFn34825(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:B	32(G),G;B	48a,H;A	40a,E;A	E,(G)(H*1);F	8(E),H;n(G)(H*1)
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V
a3:A	I,E
A E,r0+16(FP)
V

TEXT ·Fn33179(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
A	80(E),Z;A	96(E),R;A	Z,W;f	R,W;K	W,$65536;AD	a0;N Hp6(SB);U	a4;a0:B	32(E),R;F-16(Z),W;A	W,80(E);F-4(Z),W;A$0,(R)(W*1);A	J,W;A(R)(W*1),W;S$44,W;g	W,R;C(R),R;B	64(E),W;k	W,R;AC	a3;B	56(E),W;v$4,R;B(W)(R*1),Y;B	8(W)(R*1),H;B	Ty11(SB),R;k	Y,R;T	a2
B	E,m+0(FP)
A	Z,36a;B(H),R;S$-4,Z;N	R
B	m+0(FP),R
K	40(R),$0;d	a1;Q	E,E
A E,r0+32(FP)
V
a1:A	36a,G;A	G,80(R)
A E,r0+32(FP)
V
a2:B	Y,E;B	R,J;B	Ty1(SB),G;N	Tsig(SB);a3:N	Tbnd(SB);a4:AB	E,E;U	a4

TEXT ·Fn33203(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;F-16(I),R;A	R,80(E);F-2(I),R;AR	G,(H)(R*1);F	4(J),R;O(H)(R*1),W;AP(H)(R*1),Y;AQ$0,W;AN	a0;AR$2,(H)(R*1);a0:
B	E,m+0(FP)
A	I,76a;F	8(J),R;A(H)(R*1),H;AG(Y),M;A	M,R;r$5,R;S$-2,I;L	M,M;AM	H,R;Q	G,G;A	R,M;A	G,P;A$1,Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn35518(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a1;Q	E,E
A E,r0+16(FP)
V
a1:A	76a,G;A	G,80(H)
A E,r0+16(FP)
V

TEXT ·Fn33304(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),H;A	96(E),I;A	H,M;f	I,H;K	H,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
F-32(M),G;A	G,80(E);A$2436,J;B E,(j);A J,8a;N ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;L	E,E;T	a1;B	32(G),I;U	a2;a1:A	E,52a;A	E,J;B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn31892(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),I;A	52a,E
B	m+0(FP),G
a2:
A	l0+8(FP),J
A	J,M;A(I)(M*1),M;S$196,M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a6;B	56(G),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty3(SB),I;k	P,I;T	a5;B(H),I;A	E,M;B	G,E;A	M,G;w$-24;N	I;w$24
B	m+0(FP),I
K	40(I),$0;d	a4;a3:
V
a4:S$32,80(I)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn33325(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),J
AI l1+16(FP),X0
C l2+24(FP),G
B	32(E),Z;A	80(E),M;F-16(M),R;A	R,80(E);A	G,R;A(R)(Z*1),R;L	R,R;AW	a1;A	J,R;A(Z)(R*1),R;S$24,R;g	R,Z;C(Z),Z;B	64(E),R;k	R,Z;AC	a4;B	56(E),R;v$4,Z;B(R)(Z*1),W;B	8(R)(Z*1),H;B	Ty13(SB),Z;k	W,Z;T	a3
B	E,m+0(FP)
A	M,44a;B(H),Z;F-4(M),R;F-8(M),I;A	R,M;A	G,P;Q	G,G;N	Z
B	m+0(FP),Z
K	40(Z),$0;T	a0;B	32(Z),G;A	44a,H;F-8(H),J;A(J)(G*1),G;L	G,G;AY	CL;O	CL,G;U	a2;a0:Q	E,E
A E,r0+32(FP)
V
a1:A	M,H;B	E,Z;Q	G,G;a2:A	H,80(Z);A	G,E
A E,r0+32(FP)
V
a3:B	W,E;B	Z,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);AB	E,E

TEXT ·Fn33339(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25880268,(I)(M*1);F	112(J),M;A(M)(I*1),M;L	M,M;d	a1;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
B(H),G;A	M,J;w$-24;N	G;w$24
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn35751(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:S$32,80(G)
A E,r0+16(FP)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn33363(SB),$56-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	96(E),Z;A	P,R;f	Z,P;K	P,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),P;F-32(R),Z;A	Z,80(E);A	J,Z;A(Z)(P*1),Z;S$24,Z;g	Z,P;C(P),P;B	64(E),Z;k	Z,P;AC	a4;B	56(E),Z;v$4,P;B(Z)(P*1),R;B	8(Z)(P*1),H;B	Ty7(SB),P;k	R,P;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
B(H),P;A	M,G;A	I,M;w$-24;N	P;w$24
B	m+0(FP),I
K	40(I),$0;T	a2;L	E,E;d	a1
A	l2+16(FP),M
L	M,M;d	a1;B	32(I),H
A	l0+8(FP),P
S$4,P;A(P)(H*1),H
A	l3+20(FP),P
F(P)(H*1),J;B	I,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
B	m+0(FP),I
a1:S$32,80(I)
V
a2:
V
a3:B	R,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn33383(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	4(G),P;l(H)(P*1),P;AG	P,Z;L$17,P;d	a0;Q	P,P;U	a2;a0:AQ$1,Z;AN	a1;F	6(G),P;U	a2;a1:F	16(G),R;A(R)(H*1),P;a2:
B	E,m+0(FP)
F	8(G),R;A(R)(H*1),H;A	Z,R;r$5,Z;L	R,R;AM	H,Z;A	P,G;A	M,I;A	Z,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn33381(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a3;Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn33399(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	4(G),Z;l(H)(Z*1),Z;AG	Z,R;L$17,Z;d	a0;Q	Z,Z;U	a2;a0:AQ$1,R;AN	a1;F	6(G),Z;U	a2;a1:F	16(G),W;A(W)(H*1),Z;a2:
B	E,m+0(FP)
F	8(G),W;A(W)(H*1),H;A	R,W;r$5,R;L	W,W;AM	H,R;A	Z,G;A	I,P;A	M,I;A	R,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn33400(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a3;Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn33466(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a0
B	E,m+0(FP)
B	32(E),G;F-4(J),H;A	H,I;A(G)(I*1),G;L	G,G;d	a1
A	J,l0+8(FP)
A	H,40a;AH$6,G;F(G)(J*1),G;F-64(G),G;U	a4;a0:
V
a1:A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a0;a2:
V
a3:A	44a,I;S$-64,I;B	G,E;A	I,G;a4:A	G,44a;A	G,J;B E,(j);A J,8a;N ·Fn35521(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2
A	l0+8(FP),H
K	E,H;T	a3;B	G,E;A	40a,H;U	a1

TEXT ·Fn33503(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);A$28248444,J;B E,(j);A J,8a;N ·gcasmFwdFn35368(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),J
F	324(J),I;A(H)(I*1),M;L	M,M;T	a3
A	l1+12(FP),G
A	G,M;A(H)(M*1),M;L	M,M;Aa	a0;Q	M,M;U	a3;a0:A	I,44a;S$284,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn33608(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(H),G;A	44a,I;A	E,(G)(I*1);A	E,M;B	H,E;B	G,H;a3:A	M,40a;g	·_consts+1544(SB),H;A(H),J;B E,(j);A J,8a;N ·gcasmFwdFn37808(SB);A	40a,E
A E,r0+16(FP)
V

TEXT ·Fn33632(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25886052,(I)(M*1);F	8(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn33633(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25886052,(I)(M*1);F	8(J),M;A(M)(I*1),M;L	M,M;d	a1;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
B(H),G;A	M,J;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:S$32,80(G)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn33661(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$8,J;B E,(j);A J,8a;N ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;L	E,E;d	a2;A	E,40a;B	32(G),H;F	4(E),I;A	I,44a;A$0,(H)(I*1);A	E,I;A$25886316,(H)(I*1);B	G,E;A$28249056,J;B E,(j);A J,8a;N ·gcasmFwdFn35368(SB)
B	m+0(FP),E
K	40(E),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:B	32(E),G
A	l0+8(FP),H
S$4,H;A(H)(G*1),H;A	44a,I;A	H,(G)(I*1);S$4,H;n(G)(H*1);B	·_consts+1552(SB),H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn37808(SB);A	40a,E;a2:
A E,r0+16(FP)
V

TEXT ·Fn33676(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25886480,(I)(M*1);F	4(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn33683(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	4(M),I;l(H)(I*1),P;A	P,Z;t$30,P;F	4(J),R;L$1,Z;A$2,Z;s	Z,P;AR	P,(H)(I*1);A(R)(H*1),I;L	G,G;AD	a0;Q	I,I;U	a2;a0:F	4(I),P;A(H)(P*1),P;K	P,G;AW	a1;Q	I,I;U	a2;a1:S$12,I;A(I)(H*1),I;F(I)(G*4),I;A	I,I;A(I)(H*1),I;a2:L	I,I;T	a3;Q	E,E;U	a5;a3:F	72(I),P;O(H)(P*1),H;L	H,H;d	a4;Q	E,E;U	a5;a4:
B	E,m+0(FP)
F	4(I),G;A	M,J;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn35515(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a6;A$1,E;a5:
A E,r0+24(FP)
V
a6:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn33696(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25886576,(I)(M*1);F	120(J),M;A(M)(I*1),M;L	M,M;d	a1;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
B(H),G;A	M,J;w$-24;N	G;w$24
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn35751(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:S$32,80(G)
A E,r0+16(FP)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn33698(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25886628,(I)(M*1);F	12(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn33699(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25886628,(I)(M*1);F	12(J),M;A(M)(I*1),M;L	M,M;d	a1;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
B(H),G;A	M,J;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:S$32,80(G)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn33729(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25886824,(I)(M*1);F	12(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn33730(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25886824,(I)(M*1);F	12(J),M;A(M)(I*1),M;L	M,M;d	a1;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
B(H),G;A	M,J;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:S$32,80(G)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn33749(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	G,J;d	a3;B	32(E),H;A	J,I;A(I)(H*1),I;S$-4,I;A	I,I;A(I)(H*1),I;S$4,I;A(H)(I*1),I;A	G,M;A(M)(H*1),M;S$-4,M;A	M,M;A(M)(H*1),M;S$4,M;A(H)(M*1),M;K	M,I;d	a0;Q	G,G;U	a2;a0:F	68(J),I;A(I)(H*1),I;F	68(G),M;A(M)(H*1),M;K	M,I;d	a1;Q	G,G;U	a2;a1:S$72,J;A(H)(J*1),J;S$72,G;A(H)(G*1),G;K	G,J;AS	CL;O	CL,G;a2:A	G,E
A E,r0+16(FP)
V
a3:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn3375(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+88(SB),I;F	16(J),G;O(H)(I*1),P;u	R8B,55a;u$1,(H)(I*1);B	·_consts+96(SB),I;B(H)(I*1),P;B	P,56a;B$0,(H)(I*1);A$1,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn3373(SB)
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:B	32(H),E;B	·_consts+96(SB),G;B	56a,H;B	H,(E)(G*1);B	·_consts+88(SB),G;O	55a,H;u	DL,(E)(G*1)
V

TEXT ·Fn33755(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	G,J;d	a1;B	32(E),H;A	J,I;A(I)(H*1),I;S$-4,I;A	I,I;A(I)(H*1),I;S$4,I;A(H)(I*1),I;A	G,M;A(M)(H*1),M;S$-4,M;A	M,M;A(M)(H*1),M;S$4,M;A(H)(M*1),M;K	M,I;d	a0;Q	E,E
A E,r0+16(FP)
V
a0:F	68(J),I;A(I)(H*1),I;F	68(G),M;S$72,J;A(H)(J*1),J;S$72,G;A(M)(H*1),M;A(H)(G*1),G;K	M,I;AS	DL;O	DL,E;K	G,J;AS	CL;O	CL,G;t	G,E
A E,r0+16(FP)
V
a1:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn33758(SB),$56-44
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
C l6+32(FP),R
B	32(E),H;A	J,I;B	I,40a;A$25887556,(H)(I*1);S$4,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+40(FP)
V
a0:B	32(H),G
A	l0+8(FP),E
F	72(E),H
A	l3+20(FP),J
A	J,(G)(H*1);F	68(E),H
A	l2+16(FP),J
A	J,(G)(H*1);F	84(E),H
A	l6+32(FP),J
A	J,(G)(H*1);F	80(E),H
A	l5+28(FP),J
A	J,(G)(H*1);F	76(E),H
A	l4+24(FP),J
A	J,(G)(H*1);B	40a,H;A$25887664,(G)(H*1)
A E,r0+40(FP)
V

TEXT ·Fn33778(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	80(J),P;A(H)(P*1),P;L	P,P;AW	a0;Q	E,E;U	a4;a0:F	84(J),P;A(P)(H*1),P;L	P,P;T	a1;Q	E,E;U	a4;a1:A	P,P;S$76,J;A(J)(H*1),J;AI(H)(P*1),X0;K	J,$2;d	a2;Am	X1,X1;Aq	G,X1;SUBSD	X1,X0;a2:L	J,J;T	a3;Am	X1,X1;Aq	M,X1;SUBSD	X1,X0;a3:A	I,G;AI	X0,(H)(G*1);A$1,E;a4:
A E,r0+24(FP)
V

TEXT ·Fn33788(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);F	16(J),M;A	M,28a;A(M)(I*1),J;L	J,J;d	a1;A	J,P;A(P)(I*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a7;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty6(SB),I;k	Z,I;T	a6
A	G,l1+12(FP)
B(H),G;N	G
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),I
A	l1+12(FP),G
A	28a,M;a1:A	G,P;A(I)(P*1),P;S$12,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty2(SB),J;k	Z,J;T	a4;B(H),I;A	G,J;N	I
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:B	32(G),H;A	28a,J;A	E,(H)(J*1);S$32,80(G)
V
a4:B	Z,E;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:U	a8

TEXT ·Fn33789(SB),$40-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);F	20(J),M;A	M,28a;A(M)(I*1),J;L	J,J;d	a1;A	J,P;A(P)(I*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a7;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty6(SB),I;k	Z,I;T	a6
A	G,l1+12(FP)
B(H),G;N	G
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),I
A	l1+12(FP),G
A	28a,M;a1:A	G,P;A(I)(P*1),P;S$12,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty2(SB),J;k	Z,J;T	a4;B(H),I;A	G,J;N	I
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:B	32(G),H;A	28a,J;A	E,(H)(J*1);S$32,80(G)
V
a4:B	Z,E;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:U	a8

TEXT ·Fn33809(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),H;A	H,80a;F-48(H),Z;A	Z,80(E);S$-36,H;A	J,G;Q	M,M;A	M,I;A	I,P;A	H,J;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn34401(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a0;A	E,84a;A	E,J
A	l1+12(FP),G
B	H,E;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn33173(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;A	E,76a;B	H,E;A	84a,J;B E,(j);A J,8a;N ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:B	32(G),H
A	l1+12(FP),J
A	J,J;A(H)(J*1),H;A	80a,J;A	J,80(G);L	H,H;A$0,E;A	76a,G;BE	G,E
A E,r0+16(FP)
V

TEXT ·Fn3394(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+88(SB),I;F	16(J),G;O(H)(I*1),M;u	DIB,47a;u$1,(H)(I*1);B	·_consts+96(SB),I;B(H)(I*1),M;B	M,48a;B$0,(H)(I*1);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3393(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:B	32(H),E;B	·_consts+96(SB),G;B	48a,H;B	H,(E)(G*1);B	·_consts+88(SB),G;O	47a,H;u	DL,(E)(G*1)
V

TEXT ·Fn33996(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),I;F	1110(J),M;l(I)(M*1),M;f	M,G;L	G,G;AD	a0;Q	E,E;U	a3;a0:F	1112(J),M;A(I)(M*1),M;K	M,G;AW	a1;Q	E,E;U	a3;a1:F	1104(J),M;A(M)(I*1),M;F(M)(G*4),M;A	M,M;A(M)(I*1),J;L	J,J;T	a2;Q	E,E;U	a3;a2:A	J,M;A(M)(I*1),M;S$16,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a5
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a4;a3:
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);AB	E,E

TEXT ·Fn33997(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),I;F	1110(J),M;l(I)(M*1),M;f	M,G;L	G,G;AD	a0;Q	E,E;U	a3;a0:F	1112(J),M;A(I)(M*1),M;K	M,G;AW	a1;Q	E,E;U	a3;a1:F	1104(J),M;A(M)(I*1),M;F(M)(G*4),M;A	M,M;A(M)(I*1),J;L	J,J;T	a2;Q	E,E;U	a3;a2:A	J,M;A(M)(I*1),M;S$20,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a5
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a4;a3:
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);AB	E,E

TEXT ·Fn34045(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	16(J),M;A(I)(M*1),M;L	M,M;d	a2;F	8(J),M;A(M)(I*1),J;A	J,M;A(M)(I*1),M;S$16,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a7;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty2(SB),I;k	P,I;T	a6
B	E,m+0(FP)
A	G,l1+12(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;A	E,M;A(M)(I*1),M;S$20,M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a5;B	56(G),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty3(SB),J;k	P,J;T	a4;B(H),I;A	E,J;B	G,E
A	l1+12(FP),G
N	I
B	m+0(FP),I
K	40(I),$0;d	a3;a1:
V
a2:B	E,I;a3:S$32,80(I)
V
a4:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:AB	E,E;U	a8

TEXT ·Fn34046(SB),$32-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a8;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	12(J),M;A(I)(M*1),M;L	M,M;d	a2;F	4(J),M;A(M)(I*1),J;A	J,M;A(M)(I*1),M;S$16,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a7;B	56(E),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty2(SB),I;k	P,I;T	a6
B	E,m+0(FP)
A	G,l1+12(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;A	E,M;A(M)(I*1),M;S$20,M;g	M,I;C(I),I;B	64(G),M;k	M,I;AC	a5;B	56(G),M;v$4,I;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty3(SB),J;k	P,J;T	a4;B(H),I;A	E,J;B	G,E
A	l1+12(FP),G
N	I
B	m+0(FP),I
K	40(I),$0;d	a3;a1:
V
a2:B	E,I;a3:S$32,80(I)
V
a4:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:AB	E,E;U	a8

TEXT ·Fn3415(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+88(SB),I;F	16(J),G;O(H)(I*1),M;u	DIB,47a;u$1,(H)(I*1);B	·_consts+96(SB),I;B(H)(I*1),M;B	M,48a;B$0,(H)(I*1);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3414(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:B	32(H),E;B	·_consts+96(SB),G;B	48a,H;B	H,(E)(G*1);B	·_consts+88(SB),G;O	47a,H;u	DL,(E)(G*1)
V

TEXT ·Fn34152(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);A$80,J;B E,(j);A J,8a;N ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;L	E,E;d	a3;A	E,68a;A	E,J;Q	M,M;B	G,E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn34166(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;A	E,60a;B	32(H),G;A	E,I;A$25893512,(G)(I*1);B	H,E;A$96,J;B E,(j);A J,8a;N ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;K	40(G),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:L	E,E;d	a2;A	E,64a;B	H,72a;A	E,J;A$96,M;B	G,E;A$25893792,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	64a,E;B	72a,H;a2:A	60a,G;S$76,G;A	E,(H)(G*1);A	68a,E;a3:
A E,r0+16(FP)
V

TEXT ·Fn34203(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+1560(SB),I;A(H)(I*1),I;K	I,$2;d	a1
A	J,l0+8(FP)
A$28249700,J;B E,(j);A J,8a;N ·gcasmFwdFn35370(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;L	E,E;T	a0;B	32(G),H;B	G,E
A	l0+8(FP),J
U	a1;a0:B	G,E;B E,(j);N ·gcasmFwdFn34202(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;A$28249700,J;B E,(j);A J,8a;N ·gcasmFwdFn35371(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),H
A	l0+8(FP),J
a1:g	·_consts+1568(SB),H;A(H),H;L	H,H;T	a2;Q	E,E;U	a4;a2:A	J,G;A	H,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35250(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+16(FP)
V
a4:
A E,r0+16(FP)
V

TEXT ·Fn34216(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	I,H;g	32(E),H;K(H),$0;AW	a1;K	M,$2;T	a0;S$76,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn34402(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F	40(G),J;S$4,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn34359(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2
A	l0+8(FP),J
A	E,G;B	H,E;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn34402(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2
V
a1:B E,(j);N ·gcasmFwdFn34415(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a2
A	l0+8(FP),J
A	E,H;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn34402(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn34222(SB),$56-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
B	32(E),R;A	Z,Z;A(R)(Z*1),Z;L	Z,Z;Aa	a0;Q	E,E;U	a4;a0:f	J,G;L	G,G;AW	a1;A$1,E;U	a4;a1:
B	E,m+0(FP)
L	P,P;d	a2
A	J,l0+8(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
A	G,44a;A	P,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn34292(SB)
B	m+0(FP),E
K	40(E),$0;T	a5;B	32(E),R;A	44a,G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),M
a2:AQ$14,I;AN	a3;A$1,E;U	a4;a3:A	M,I;A(R)(I*1),I;S$8,I;g	R,I;C(I),I;B	64(E),P;k	P,I;AC	a7;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty0(SB),I;k	Z,I;T	a6;B(H),I;A	J,P;A	M,J;A	G,Z;A	P,G;A	Z,M;w$-16;N	I;w$16
B	m+0(FP),I
K	40(I),$0;T	a5;A$1,E;a4:
A E,r0+32(FP)
V
a5:Q	E,E
A E,r0+32(FP)
V
a6:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);AB	E,E

TEXT ·Fn34229(SB),$0-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
B	32(E),H;K	P,G;SETGE	DIB;O	DIB,M;L	G,G;BD	R10B;O	R10B,R;L	M,R;d	a1;F	8(J),M;A(M)(H*1),M;F	12(J),R;f(H)(R*1),M;K	G,M;AW	a0;A	Z,G;A	M,(H)(G*1);F	4(J),G;A(G)(H*1),E;S(H)(R*1),E
A E,r0+32(FP)
V
a0:A	Z,G;A	P,(H)(G*1);A	I,E
A E,r0+32(FP)
V
a1:A	Z,G;A$0,(H)(G*1);Q	E,E
A E,r0+32(FP)
V

TEXT ·Fn34240(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	8(J),I;S$12,J;A(J)(H*1),J;F(J)(G*8),G;A	G,G;A(G)(H*1),G;A(I)(H*1),J;L	G,G;As	a0;A	J,J;A(H)(J*1),J;S	J,G;A	G,G;O(G)(H*1),E
A E,r0+16(FP)
V
a0:A	J,J;A(H)(J*1),J;A	G,I;At	G;S	J,G;A	G,G;O(G)(H*1),E;f	I,J;A	J,G;O(G)(H*1),G;AH$8,E;AF	G,E
A E,r0+16(FP)
V

TEXT ·Fn34253(SB),$40-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	96(E),Z;A	P,R;f	Z,P;K	P,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),P;F-32(R),Z;A	Z,80(E);A	J,Z;A(Z)(P*1),R;S$60,R;g	R,P;C(P),P;B	64(E),R;k	R,P;AC	a6;B	56(E),R;v$4,P;B(P)(R*1),W;B	8(P)(R*1),H;B	Ty4(SB),P;k	W,P;T	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	Z,24a;B(H),M;A	I,G;N	M
B	m+0(FP),I
K	40(I),$0;T	a1
A	l1+12(FP),P
L	P,P;d	a2;B	32(I),P;B	24a,Z;A(Z)(P*1),Z;S$68,Z;g	Z,P;C(P),P;B	64(I),Z;k	Z,P;AC	a4;B	56(I),Z;v$4,P;B(P)(Z*1),E;B	8(P)(Z*1),H;B	Ty7(SB),J;k	E,J;T	a3;B(H),P;B	I,E
A	l0+8(FP),J
A	l2+16(FP),G
Q	M,M;N	P
B	m+0(FP),I
K	40(I),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:S$32,80(I)
A E,r0+24(FP)
V
a3:B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	W,E;B	P,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn34266(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,G;A(H)(G*1),I;L	I,I;Aa	a0;Q	E,E;U	a1;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	G,56a;F	52(J),G;A	G,52a;A(G)(H*1),J;n	J;B E,(j);A J,8a;N ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H;L	E,E;d	a2;A	52a,I;A(I)(H*1),M;K	M,$-1;d	a1;A	E,48a;n	M
A	l0+8(FP),I
A	I,I;A(I)(H*1),H;A	E,J;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	48a,E;a1:
A E,r0+16(FP)
V
a2:B	56a,G;A$7,(H)(G*1);Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn34273(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	52(J),P;A	P,60a;A(P)(H*1),G;S$2,G;A	M,I;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn34269(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a0;B	32(H),G;A	60a,H;A(H)(G*1),J;F	1(J),I;A	I,(G)(H*1)
A	l0+8(FP),E
A	E,I;A(I)(G*1),M;S	M,J;A	J,J
A	l1+12(FP),M
u	DIB,(G)(J*1);A(I)(G*1),J;S(G)(H*1),J;A	J,H;u$0,(G)(H*1);U	a1;a0:
A	l0+8(FP),E
a1:
A E,r0+24(FP)
V
a2:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn34382(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
F	596(J),H;g	32(E),H;F	44(J),Z;K(H),$768;T	a0;A	Z,J;A	G,I;A	M,P;A$8540363,G;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn34368(SB)
B	m+0(FP),E
K	40(E),$0;d	a1;U	a2;a0:A	Z,J;A	G,I;A	M,P;A$8540363,G;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn34369(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;a1:
A	l0+8(FP),J
A$3,G
A	l2+16(FP),M
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn34373(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn34383(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
F	596(J),H;g	32(E),H;F	44(J),Z;K(H),$768;T	a0;A	Z,J;A	G,I;A	M,P;A$8528911,G;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn34368(SB)
B	m+0(FP),E
K	40(E),$0;d	a1;U	a2;a0:A	Z,J;A	G,I;A	M,P;A$8528911,G;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn34369(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;a1:
A	l0+8(FP),J
A$4,G
A	l2+16(FP),M
B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn34373(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:Q	E,E
A E,r0+24(FP)
V
a3:
A E,r0+24(FP)
V

TEXT ·Fn34393(SB),$56-12
D
B m+0(FP),E
A	80(E),G;A	G,40a;S$-16,G;A	G,80(E);A$28249880,J;B E,(j);A J,8a;N ·gcasmFwdFn35368(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G;B	·_consts+1576(SB),H;A(H)(G*1),H;A	H,44a;B	·_consts+1584(SB),H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn37808(SB);A	44a,G;L	G,G;d	a0
B	m+0(FP),G
A	44a,E;U	a2;a0:
B	m+0(FP),E
B	32(E),G;A	40a,J;F-4(J),H;A$0,(G)(H*1);S$-4,J;B E,(j);A J,8a;N ·gcasmFwdFn34386(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+8(FP)
V
a2:A	40a,H;A	H,80(G)
A E,r0+8(FP)
V

TEXT ·Fn34410(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	4(J),H;O(H)(G*1),H;L	H,H;d	a2;K	H,$1;d	a1;K	H,$2;d	a0;N Hp6(SB);U	a8;a0:F	28(J),H;A(H)(G*1),H;S$4,H;A(H)(G*1),G;L	G,G;T	a3;A$9844351,G;U	a3;a1:F	19(J),G;U	a3;a2:A$9844351,G;a3:
B	E,m+0(FP)
A	G,44a;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;A	44a,G;L	G,G;d	a5;L	E,E;Aa	a4;A	E,40a;S$-32,E
B	m+0(FP),G
B	32(G),G;B	G,48a;A$32,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;A	40a,G;A	44a,H;B	48a,I;A	H,J;Q	M,M;U	a7;a4:Q	E,E;U	a6;a5:Q	E,E;a6:
A E,r0+16(FP)
V
a7:A	H,P;O(P)(I*1),P;F(M)(M*8),Z;F(M)(Z*4),M;S	P,M;F(H)(E*1),H;F	1(H),H;F(J)(G*1),P;K	H,P;AZ	a7;A	M,E;U	a6;a8:U	a8

TEXT ·Fn34414(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	4(J),H;O(G)(H*1),H;L	H,H;d	a2;K	H,$1;d	a1;K	H,$2;d	a0;N Hp6(SB);U	a6;a0:F	28(J),H;A(H)(G*1),H;S$4,H;A(H)(G*1),G;L	G,G;A$9844351,J;s	G,J;B E,(j);A J,8a;N ·gcasmFwdFn35321(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4
A E,r0+16(FP)
V
a1:F	19(J),G;U	a3;a2:A$9844351,G;a3:A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn35321(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a5;a4:Q	E,E
A E,r0+16(FP)
V
a5:
A E,r0+16(FP)
V
a6:U	a6

TEXT ·Fn34430(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,G;A(H)(G*1),G;L	G,G;AW	a2;F	108(J),G;A(H)(G*1),G;L	G,G;T	a0;A$9844351,G;a0:A	G,I;O(H)(I*1),H;L	H,H;d	a1
B	E,m+0(FP)
Q	H,H;U	a5;a1:Q	E,E;U	a3;a2:Q	E,E;a3:
A E,r0+16(FP)
V
a4:A	G,J;A	H,G;A	J,H;a5:A	G,44a;A	H,40a;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;A	40a,G;n	G;A	44a,H;F(E)(H*1),H;F	1(H),H;A	H,I
B	m+0(FP),E
g	32(E),I;O(I),I;L	I,I;T	a4;A	G,E;U	a3

TEXT ·Fn34645(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25985356,(I)(M*1);F	4(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn34646(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25985356,(I)(M*1);F	4(J),M;A(M)(I*1),M;L	M,M;d	a1;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
B(H),G;A	M,J;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:S$32,80(G)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn34651(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25985388,(I)(M*1);F	4(J),M;A(M)(I*1),M;L	M,M;d	a2;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a4;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	M,J;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	G,E
A	l0+8(FP),J
U	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:S$32,80(E);A	J,E
A E,r0+16(FP)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn34652(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);A	J,M;A$25985388,(I)(M*1);F	4(J),M;A(M)(I*1),M;L	M,M;d	a1;A	M,P;A(I)(P*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
B(H),G;A	M,J;w$-16;N	G;w$16
B	m+0(FP),E
K	40(E),$0;T	a2
A	l0+8(FP),J
a1:B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:S$32,80(G)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn34669(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),M;A	M,72a;F-16(M),I;A	I,80(E);F-4(M),I;A$0,(H)(I*1);F	240(J),I;A	I,76a;A(I)(H*1),P;F	8(P),Z;A(Z)(H*1),Z;F(P)(Z*4),R;F	24(R),R;A	R,W;A(W)(H*1),W;L	W,W;AW	a3;F	12(P),Y;A(Y)(H*1),Y;F(P)(Y*4),c;F	24(c),c;A	c,X;A(X)(H*1),X;L	X,X;As	a2;L	W,W;d	a1;L	X,X;d	a0;K	Y,Z;d	a8;B	H,80a;A	P,68a;U	aa;a0:F	20(P),Z;A	Y,(H)(Z*1);U	a7;a1:F	20(P),W;A	Z,(H)(W*1);A	R,c;U	a7;a2:Q	G,G;U	a4;a3:Q	G,G;a4:L	G,G;T	a5;A(I)(H*1),J;S$-4,M;Q	G,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn34693(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a6;B	32(H),G;B	H,E;A	76a,I;A	72a,M;B	G,H;a5:A(H)(I*1),G;F	4(G),J;A(J)(H*1),J;F	16(G),I;A(H)(I*1),I;F	232(J),P;A	I,(H)(P*1);F	288(J),I;u$0,(H)(I*1);F	20(G),I;A(H)(I*1),I;F(G)(I*2),G;F	536(G),G;A	G,G;l(H)(G*1),G;S$236,J;A	G,(H)(J*1);A	M,80(E);Q	E,E
A E,r0+16(FP)
V
a6:Q	E,E
A E,r0+16(FP)
V
a7:A	c,Z;A(Z)(H*1),Z;S$16,P;A	Z,(H)(P*1);A$1,G;U	a4;a8:AK	Z;t$127,Z;F	20(P),R;A	Z,(H)(R*1);F(P)(Z*4),c;F	24(c),c;U	a7;a9:A	I,Y;aa:A	Y,60a;A	Z,64a;F(Z)(Y*1),G;K	Z,Y;A$0,H;A$128,I;Ac	I,H;F(G)(H*1),E;A$2,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;A	E,G;t$127,E;A	68a,H;F(H)(E*4),I;F	24(I),I;A	I,I;B	80a,M;A(M)(I*1),I;L	I,I;Aa	ab;A	64a,Z;U	ac;ab:F	1(G),Z;t$127,Z;L	I,I;ac:A	60a,I;Ac	E,I;K	Z,I;T	a9
B	m+0(FP),E
A	76a,I;A	72a,M;A	H,P;B	80a,H;U	a8

TEXT ·Fn34718(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;F	68(J),H;A(H)(G*1),I;F	8(I),M;A(M)(G*1),M;L	M,M;d	a0;A	H,44a;A	M,J;B E,(j);A J,8a;N ·gcasmFwdFn34700(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G;A	44a,H;A(H)(G*1),I;a0:F	8(I),H;A$0,(G)(H*1);A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn34700(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a1;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
S$4,J;B E,(j);A J,8a;N ·Fn35521(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:
V
a2:
V

TEXT ·Fn34721(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
F	8(J),H;g	32(E),H;A(H),J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35250(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a1;B	32(H),G;F	68(E),H;A(H)(G*1),H;S$8,H;A(H)(G*1),E;A	E,H;A(G)(H*1),H;L	H,H;T	a0;F	8(E),H;A(H)(G*1),H;S$16,H;A(H)(G*1),H
A	l0+8(FP),E
F	80(E),J;A	H,(G)(J*1);S$16,E
A E,r0+16(FP)
V
a0:
A	l0+8(FP),H
S$80,H;A$0,(G)(H*1);S$24,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn34752(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	72(J),I;O(H)(I*1),I;L	I,I;d	a1
A	J,l0+8(FP)
A	M,l2+16(FP)
A	G,G;A(H)(G*1),G;A	G,48a;A$64,J;B E,(j);A J,8a;N ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;L	E,E;d	a0;A	E,52a
A	l0+8(FP),H
S$8,H;A	E,J;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a2;A	52a,E
B	m+0(FP),G
a0:A	48a,J
A	l0+8(FP),M
A	l2+16(FP),I
A	E,H;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn35252(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a1:A	G,I;A(H)(I*1),H;F	8(J),G;A	H,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35259(SB)
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn34854(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	G,J;d	a3;B	32(E),H;A	J,I;A(I)(H*1),I;S$-4,I;A	I,I;A(I)(H*1),I;S$4,I;A(H)(I*1),I;A	G,M;A(M)(H*1),M;S$-4,M;A	M,M;A(M)(H*1),M;S$4,M;A(H)(M*1),M;K	M,I;d	a0;Q	G,G;U	a2;a0:F	4(J),I;A(I)(H*1),I;F	4(G),M;A(M)(H*1),M;K	M,I;d	a1;Q	G,G;U	a2;a1:S$12,J;A(J)(H*1),J;S$12,G;A(H)(G*1),G;K	G,J;AS	CL;O	CL,G;a2:A	G,E
A E,r0+16(FP)
V
a3:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn34857(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	8(J),M;A(I)(M*1),P;L	P,P;T	a2;F	20(J),P;A(P)(I*1),J;A	J,P;A(P)(I*1),P;S$16,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty4(SB),I;k	Z,I;T	a4
B	E,m+0(FP)
A	M,28a;B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a1;B	32(I),H;A	28a,J;A	E,(H)(J*1);U	a3;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	E,I;A	G,E;a3:S$32,80(I)
A E,r0+16(FP)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn34860(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	8(J),M;A(I)(M*1),P;L	P,P;T	a2;F	24(J),P;A(P)(I*1),J;A	J,P;A(P)(I*1),P;S$16,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty4(SB),I;k	Z,I;T	a4
B	E,m+0(FP)
A	M,28a;B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a1;B	32(I),H;A	28a,J;A	E,(H)(J*1);U	a3;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	E,I;A	G,E;a3:S$32,80(I)
A E,r0+16(FP)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn3490(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;At	G;r$30,G;t$1,G;f	G,H;AH$4,H;F	64(H),J;B E,(j);A J,8a;N ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;A	E,48a;B	32(G),H;F	8(E),I;B$0,(H)(I*1);A	E,I;B$0,(H)(I*1);F	16(E),J;A	J,44a;B	G,E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	48a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;d	a4
A	l0+8(FP),I
F	19(I),M;O(M)(G*1),M;AQ$1,M;AN	a0;F	216(I),M;A(M)(G*1),M;L	M,M;T	a1;a0:F	32(I),M;U	a2;a1:B	·_consts(SB),P;A(P)(G*1),P;S	M,P;A	P,P;A(P)(G*1),M;a2:A	M,M;A(M)(G*1),M;A	J,P;AH$4,J;A	I,I;O(I)(G*1),I;F	48(H),Z;S	M,J;K	I,$1;T	ab;A	P,I;t$3,P;L	P,P;T	a9;U	a5;a3:Q	E,E
A E,r0+16(FP)
V
a4:L	H,H;A$27981276,J;s	H,J;A	J,H;B$0,(G)(H*1);A	44a,E
A E,r0+16(FP)
V
a5:AK	I;t$268435455,I;K	I,$3;AN	a7;U	a4;a6:S$64,Z;A	I,M;a7:F	8(M),I;B(I)(G*1),I;F	8(Z),P;B	I,(G)(P*1);A	M,I;B(I)(G*1),I;A	Z,P;B	I,(G)(P*1);F	24(M),I;A	I,I;B(I)(G*1),I;F	24(Z),P;A	P,P;B	I,(G)(P*1);F	16(M),I;A	I,I;B(I)(G*1),I;F	16(Z),P;A	P,P;B	I,(G)(P*1);F	40(M),I;A	I,I;B(I)(G*1),I;F	40(Z),P;A	P,P;B	I,(G)(P*1);F	32(M),I;A	I,I;B(I)(G*1),I;F	32(Z),P;A	P,P;B	I,(G)(P*1);F	48(M),I;A	I,I;B(I)(G*1),I;F	48(Z),P;A	P,P;B	I,(G)(P*1);F	56(M),I;A	I,I;B(I)(G*1),I;F	56(Z),P;A	P,P;B	I,(G)(P*1);F	64(M),I;K	I,J;T	a6;U	a4;a8:AK	P;a9:F	8(M),R;B(R)(G*1),R;F	8(Z),W;B	R,(G)(W*1);A	M,R;B(R)(G*1),R;A	Z,W;B	R,(G)(W*1);S$16,Z;S$16,M;K	P,$1;T	a8;U	a5;aa:S$16,Z;A	I,M;ab:F	4(M),I;A	I,I;A(I)(G*1),I;A	M,P;A(P)(G*1),P;F	8(M),R;A	R,R;A(R)(G*1),R;F	8(Z),W;A	W,W;A	R,(G)(W*1);F	4(Z),W;A	W,W;A	I,(G)(W*1);A	Z,I;A	P,(G)(I*1);L$65280,R;d	ac;A	P,I;n(G)(I*1);ac:F	12(M),I;A	I,I;A(I)(G*1),I;F	12(Z),P;A	P,P;A	I,(G)(P*1);F	16(M),I;K	I,J;T	aa;U	a4

TEXT ·Fn35041(SB),$48-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(Z),P;A	P,80(E);A	G,P;F	8(G),Z;AP(Z)(I*1),R;C(R),R;B	64(E),W;A(P)(I*1),J;k	W,R;AC	a6;B	56(E),I;v$4,R;B(R)(I*1),W;B	8(R)(I*1),H;B	Ty0(SB),I;k	W,I;T	a5
B	E,m+0(FP)
B	P,32a;A	Z,28a;B(H),I;Q	G,G;A$55295,M;N	I
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),I;A	28a,P;g	I,P;C(P),P;B	64(E),Z;B	32a,R;A(R)(I*1),J;k	Z,P;AC	a4;B	56(E),I;v$4,P;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty0(SB),I;k	Z,I;T	a3;B(H),I;A$57344,G;A$1114111,M;N	I
B	m+0(FP),I
K	40(I),$0;d	a2;a1:
V
a2:S$32,80(I)
V
a3:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	W,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn35088(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),E;F	28(J),H;A(E)(H*1),H;t$15,H;K	G,$1;AW	a0;F	48(J),I;L	H,H;A$8,M;A$0,P;s	P,M;A	M,(E)(I*1);K	G,$1;d	a2;K	H,$1;d	a1;U	a2;a0:K	H,$1;T	a2;a1:F	52(J),G;A$1,(E)(G*1);a2:
V

TEXT ·Fn35140(SB),$72-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),P;A	96(E),Z;A	P,R;f	Z,P;K	P,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),P;F-32(R),Z;A	Z,80(E);A	G,Z;F	8(G),R;g	P,R;C(R),R;B	64(E),W;A(Z)(P*1),P;k	W,R;AC	a4;B	56(E),Z;v$4,R;B(Z)(R*1),W;B	8(Z)(R*1),H;B	Ty0(SB),Z;k	W,Z;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
B(H),I;A	P,J;Q	G,G;A$127,M;w$-32;N	I;w$32
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),Z
S$8,Z;A(H)(Z*1),Z;A(Z)(H*1),Z;S$24,Z;A(Z)(H*1),J
A	l1+12(FP),G
A	l2+16(FP),M
A$5,I
A	l3+20(FP),P
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn35158(SB)
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
V
a2:S$32,80(H)
V
a3:B	W,E;B	Z,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn35169(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	40(J),H;A(H)(G*1),H;L	H,H;d	a0;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),J
a0:F	30(J),H;O(G)(H*1),H;L	H,H;d	a1;F	36(J),H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),J
a1:F	220(J),H;A(H)(G*1),H;L	H,H;d	a2;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn35030(SB)
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),J
a2:F	212(J),H;A(H)(G*1),J;L	J,J;d	a3;B E,(j);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),G
K	40(G),$0;T	a4;a3:
V
a4:
V

TEXT ·Fn35188(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	I,I;A(I)(H*1),I;L	I,I;AW	a1;A	M,I;A(I)(H*1),P;L	P,P;d	a0
A	G,l1+12(FP)
B	H,56a;F	260(G),I;A	I,52a;F	8(J),P;A(H)(P*1),G;A	I,J;A$84,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
A	l1+12(FP),G
F	34(G),H;B	56a,I;u$1,(I)(H*1);F	8(G),H;A	52a,P;A	P,(I)(H*1);U	a2;a0:A$344,(H)(I*1);Q	E,E
A E,r0+24(FP)
V
a1:Q	G,G;a2:A	G,E
A E,r0+24(FP)
V

TEXT ·Fn35220(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	M,M;d	a3;B	32(E),H;A	M,R;A(H)(R*1),W;L	W,W;AW	a1;L	G,G;d	a0;A	G,W;O(H)(W*1),W;L	W,W;d	a0
B	E,m+0(FP)
Q	I,I;A	I,P;A	M,Z;A	G,M;A	J,G;A$8636404,J;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn35221(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a2;Q	E,E
A E,r0+24(FP)
V
a0:A$1,(H)(R*1);Q	E,E
A E,r0+24(FP)
V
a1:Q	E,E;a2:
A E,r0+24(FP)
V
a3:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn35224(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
q	AL,(E);L	Z,Z;d	a4;B	32(E),H;A	Z,R;A(H)(R*1),W;L	W,W;AW	a2;L	M,M;d	a0;L	I,I;d	a0;A	M,W;O(H)(W*1),W;L	W,W;T	a1;a0:A$1,(H)(R*1);Q	E,E
A E,r0+32(FP)
V
a1:
B	E,m+0(FP)
B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn35221(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a3;Q	E,E
A E,r0+32(FP)
V
a2:Q	E,E;a3:
A E,r0+32(FP)
V
a4:Q	E,E
A E,r0+32(FP)
V

TEXT ·Fn35229(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A(G)(H*1),G;L	G,G;Aa	a0;Q	E,E;U	a1;a0:
B	E,m+0(FP)
B	H,40a;A$28,J;B E,(j);A J,8a;N ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),G;L	E,E;d	a2;F	8(E),H;B$0,(G)(H*1);F	16(E),H;B$0,(G)(H*1);A	E,H;B$0,(G)(H*1);F	24(E),H;A$-1,(G)(H*1);F	12(E),H;u$1,(G)(H*1);a1:
A E,r0+16(FP)
V
a2:B	40a,H;A$7,(G)(H*1);Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn35292(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	M,I;A(H)(I*1),I;L	I,I;Aa	a0;Q	J,J;U	a3;a0:F	4(J),I;A(I)(H*1),I;L	I,I;T	a1;Q	J,J;U	a3;a1:A	I,I;A(H)(I*1),M;L	M,M;T	a2;Q	J,J;U	a3;a2:F	4(M),P;A(P)(H*1),P;A	P,(H)(I*1);A	M,I;A(H)(I*1),J;L	G,G;d	a3;L	J,J;d	a3
B	E,m+0(FP)
A	G,l1+12(FP)
A	J,44a;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E
A	l1+12(FP),G
A	G,G
B	m+0(FP),H
g	32(H),G;A	E,(G);A	44a,J;a3:A	J,E
A E,r0+24(FP)
V

TEXT ·Fn3536(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;B	·_consts+88(SB),I;F	16(J),G;O(H)(I*1),M;u	DIB,47a;u$1,(H)(I*1);B	·_consts+96(SB),I;B(H)(I*1),M;B	M,48a;B$0,(H)(I*1);B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3537(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:B	32(H),E;B	·_consts+96(SB),G;B	48a,H;B	H,(E)(G*1);B	·_consts+88(SB),G;O	47a,H;u	DL,(E)(G*1)
V

TEXT ·Fn35378(SB),$40-12
D
B m+0(FP),E
B	32(E),G;B	·_consts+1592(SB),H;A(G)(H*1),J;L	J,J;d	a0
B	E,m+0(FP)
B E,(j);A J,8a;N ·gcasmFwdFn35230(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G;B	·_consts+1592(SB),H;A$0,(G)(H*1);a0:B	·_consts+1600(SB),H;A(G)(H*1),J;L	J,J;d	a1;A$0,(G)(H*1);a1:B	·_consts+1608(SB),H;A$0,(G)(H*1);B	·_consts+1616(SB),H;A$0,(G)(H*1);A$1,E
A E,r0+8(FP)
V
a2:Q	E,E
A E,r0+8(FP)
V

TEXT ·Fn35453(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	4(G),I;l(H)(I*1),P;AQ$0,P;AN	a1;O(H)(I*1),P;AQ$0,P;AN	a0;AR$2,(H)(I*1);a0:B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn35451(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a3
A E,r0+24(FP)
V
a1:F	8(G),Z;A(H)(Z*1),Z;AG	P,P;A	P,R;r$5,P;L	R,R;AM	Z,P;L	P,P;d	a2;t$30,R;AR	R,(H)(I*1);a2:B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn35451(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+24(FP)
V
a4:
A E,r0+24(FP)
V

TEXT ·Fn35454(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	4(G),I;l(H)(I*1),P;AQ$0,P;AN	a0;O(H)(I*1),P;AQ$0,P;AN	a1;AR$2,(H)(I*1);U	a1;a0:F	8(G),Z;A(H)(Z*1),Z;AG	P,P;A	P,R;r$5,P;L	R,R;AM	Z,P;L	P,P;d	a1;t$30,R;AR	R,(H)(I*1);a1:
B	E,m+0(FP)
S$-4,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn35451(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;Q	E,E
A E,r0+24(FP)
V
a2:
A E,r0+24(FP)
V

TEXT ·Fn35467(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),G;F	4(I),H;O(H)(G*1),H;F	5(I),J;O(J)(G*1),J;F	8(I),M;O(M)(G*1),M;A	I,P;l(G)(P*1),P;F	9(I),Z;O(Z)(G*1),Z;F	10(I),R;O(R)(G*1),R;F	11(I),W;O(W)(G*1),W;S$12,I;O(I)(G*1),G;AF	J,H;L	H,H;AS	DL;O	DL,E;K	M,$69;AS	DL;O	DL,H;t	H,E;K	P,$19;BA	DL;O	DL,H;t	H,E;K	Z,$109;AS	DL;O	DL,H;t	H,E;K	R,$111;AS	DL;O	DL,H;t	H,E;K	W,$106;AS	DL;O	DL,H;t	H,E;K	G,$1;AS	CL;O	CL,G;t	G,E
A E,r0+24(FP)
V

TEXT ·Fn35471(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),I;A	I,44a;F-80(I),P;A	P,80(E);F-68(I),P;A	P,60a;A	G,(H)(P*1);F-64(I),G;A	G,52a;F-60(I),Z;AR$8,(H)(Z*1);A	G,R;A$26254004,(H)(R*1);F-68(I),R;A	R,R;A(R)(H*1),R;L	R,R;T	a0;AR$2,(H)(Z*1);U	aa;a0:K	M,$-1;As	a5;AS	R11B;O	R11B,W;AQ$31,M;BC	R12B;O	R12B,Y;L	Y,W;T	a5;AQ$31,M;AZ	a1;K	M,$-1;U	a2;a1:K	M,$-1;T	a4;a2:d	a3;A	M,W;A$8,Y;U	a7;a3:
A	J,l0+8(FP)
A	M,l2+16(FP)
A	Z,56a;A	R,48a;A	R,J;B E,(j);A J,8a;N ·gcasmFwdFn35766(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;A	56a,I;l(I)(H*1),M;A	52a,G
A	l0+8(FP),J
A	60a,P;A	I,Z;A	48a,R
A	l2+16(FP),W
A	M,Y;A	44a,I;A	E,M
B	m+0(FP),E
U	a7;a4:F(R)(M*2),W;A	W,W;l(W)(H*1),W;L	W,W;d	a6;a5:AR$1,(H)(Z*1);F-52(I),M;B$0,(H)(M*1);U	aa;a6:A	M,W;A$8,Y;a7:K	M,$1023;AW	a8;t$31,Y;A	M,c;AH$5,M;AF	M,Y;AQ$31,W;U	a9;a8:F-56(I),c;A	M,(H)(c*1);AF$-32,Y;AQ$31,W;A	M,c;a9:Al	DIB;F-48(I),W;A	R,(H)(W*1);AR	Y,(H)(Z*1);F-52(I),Z;O	DIB,M;S	c,M;A	M,(H)(Z*1);aa:B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn35440(SB)
B	m+0(FP),E
K	40(E),$0;T	ab;A	52a,J;B E,(j);A J,8a;N ·Fn35521(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	ac;ab:
V
ac:B	32(G),E;A	60a,H;A(H)(E*1),H;A	44a,J;F-72(J),I;A	H,(E)(I*1);A	J,80(G)
V

TEXT ·Fn35478(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	4(G),I;l(H)(I*1),I;AG	I,M;L$17,I;d	a0;Q	I,I;U	a2;a0:AQ$1,M;AN	a1;F	6(G),I;U	a2;a1:F	16(G),P;A(P)(H*1),I;a2:
B	E,m+0(FP)
F	8(G),P;A(P)(H*1),H;A	M,P;r$5,P;L	M,M;AM	H,P;A	I,G;A	P,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn35413(SB)
B	m+0(FP),H
K	40(H),$0;d	a3
V
a3:
V

TEXT ·Fn35503(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	4(J),H;O(G)(H*1),I;AQ$2,I;AN	a0;F	16(J),I;A(I)(G*1),M;S$-4,M;A	M,M;A(M)(G*1),P;F-1(P),Z;A	Z,(G)(M*1);K	P,$1;T	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,36a;A(I)(G*1),J;S$-4,J;B E,(j);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),G;A	36a,H
A	l0+8(FP),J
a0:AR$1,(G)(H*1);F	12(J),E;B$0,(G)(E*1)
V
a1:
V

TEXT ·Fn35521(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A$26254004,(G)(H*1);F	4(J),H;O(G)(H*1),H;AQ$2,H;AN	a0;F	16(J),H;A(H)(G*1),I;S$-4,I;A	I,I;A(I)(G*1),M;F-1(M),P;A	P,(G)(I*1);K	M,$1;T	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A(H)(G*1),J;S$-4,J;B E,(j);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),G
K	40(G),$0;T	a1
A	l0+8(FP),J
a0:A	J,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn35525(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	G,$-1;AD	a0;Q	G,G;U	a2;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A$-1,M;A$1,I;Q	P,P;A	P,Z;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn35509(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a3;L	E,E;T	a1;Q	G,G;U	a2;a1:B	32(H),G
A	l0+8(FP),H
F	4(H),J;l(G)(J*1),I;A	I,M;t$15,I;AF$16,I;AR	I,(G)(J*1);F	16(H),J;A(G)(J*1),G;S$6,H;L$2,M;s	H,G;a2:A	G,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn35562(SB),$80-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;F	16(I),R;A(R)(H*1),R;F	4(I),W;l(H)(W*1),W;F	6(I),Y;F	8(I),c;A(c)(H*1),H;f	G,M;AG	W,P;A	P,c;r$5,c;L$2,W;s	Y,R;L	P,P;AM	H,c;A	c,P;AT$31,P;t	c,P;L	c,c;A$0,Z;Ac	c,Z;A	R,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn35518(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a0
V
a0:
V

TEXT ·Fn35634(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),J;A	J,44a;F-16(J),G;F-4(J),H;g	32(E),H;A	G,80(E);A$0,(H);S$-4,J;B E,(j);A J,8a;N ·gcasmFwdFn35589(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	ae;L	E,E;T	a0;Q	H,H;U	ad;a0:B	32(G),H;B	·_consts+1624(SB),J;A(J)(H*1),J;L	J,J;T	a1;Q	H,H;U	ad;a1:
A	l1+12(FP),I
K	I,$128;AZ	a9;F	22(J),M;O(M)(H*1),M;L	M,M;A$65535,P;A$4095,Z;s	Z,P;K	I,P;Ah	a2;A	J,M;A	I,P;r$5,I;t$134217726,I;S(H)(M*1),I;A	I,I;l(I)(H*1),I;t$63,P;S	P,I;U	a9;a2:K	I,$1114111;Ah	a8;F	16(J),P;A(H)(P*1),P;K	P,I;AW	a3;F	12(J),I;A(H)(I*1),I;S$-2,I;U	a9;a3:A	J,P;A(H)(P*1),P;L	M,M;d	a4;A$128,E;U	a5;a4:A$2040,E;a5:A	I,M;r$13,I;t$524286,I;S	P,I;S	E,I;A	I,I;l(I)(H*1),I;A	M,Z;r$8,M;t$62,M;S	P,M;F(M)(I*2),I;A	I,I;g	H,I;AG(I),I;L	I,I;As	a6;l	I,I;A	Z,M;r$3,Z;t$62,Z;S	Z,P;F(P)(I*2),I;A	I,I;l(I)(H*1),I;U	a7;a6:A	Z,M;r$4,Z;t$31,Z;t$32767,I;F(P)(I*2),P;r$2,Z;t$6,Z;A	M,R;r$3,M;A	M,W;t$48,M;S	P,M;S	Z,M;A	M,P;l(P)(H*1),I;t$14,W;F(W)(M*1),M;F	2(M),M;A	M,M;l(M)(H*1),M;F	2(W),P;C	P,P;B	G,E;B	P,G;AH	G,I;t$196608,I;AF	M,I;B	E,G;A	R,M;a7:t$15,M;S	M,I;U	a9;a8:F	12(J),I;A(H)(I*1),I;AK	I;a9:F	4(J),M;S$23,J;O(J)(H*1),J;A(M)(H*1),M;L	J,J;T	aa;F(M)(I*2),J;A	J,J;l(J)(H*1),H;U	ad;aa:K	J,$1;T	ab;F(M)(I*4),J;A	J,J;A(J)(H*1),H;U	ad;ab:K	J,$2;T	ac;F(I)(M*1),J;A	J,J;O(J)(H*1),H;U	ad;ac:A$-1,H;ad:A	44a,J;A	J,80(G);A	H,E
A E,r0+24(FP)
V
ae:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn35636(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),J;A	J,44a;F-16(J),G;F-4(J),H;g	32(E),H;A	G,80(E);A$0,(H);S$-4,J;B E,(j);A J,8a;N ·gcasmFwdFn35589(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	ae;L	E,E;T	a0;Q	H,H;U	ad;a0:B	32(G),H;B	·_consts+1632(SB),J;A(J)(H*1),J;L	J,J;T	a1;Q	H,H;U	ad;a1:
A	l1+12(FP),I
K	I,$128;AZ	a9;F	22(J),M;O(M)(H*1),M;L	M,M;A$65535,P;A$4095,Z;s	Z,P;K	I,P;Ah	a2;A	J,M;A	I,P;r$5,I;t$134217726,I;S(H)(M*1),I;A	I,I;l(I)(H*1),I;t$63,P;S	P,I;U	a9;a2:K	I,$1114111;Ah	a8;F	16(J),P;A(H)(P*1),P;K	P,I;AW	a3;F	12(J),I;A(H)(I*1),I;S$-2,I;U	a9;a3:A	J,P;A(H)(P*1),P;L	M,M;d	a4;A$128,E;U	a5;a4:A$2040,E;a5:A	I,M;r$13,I;t$524286,I;S	P,I;S	E,I;A	I,I;l(I)(H*1),I;A	M,Z;r$8,M;t$62,M;S	P,M;F(M)(I*2),I;A	I,I;g	H,I;AG(I),I;L	I,I;As	a6;l	I,I;A	Z,M;r$3,Z;t$62,Z;S	Z,P;F(P)(I*2),I;A	I,I;l(I)(H*1),I;U	a7;a6:A	Z,M;r$4,Z;t$31,Z;t$32767,I;F(P)(I*2),P;r$2,Z;t$6,Z;A	M,R;r$3,M;A	M,W;t$48,M;S	P,M;S	Z,M;A	M,P;l(P)(H*1),I;t$14,W;F(W)(M*1),M;F	2(M),M;A	M,M;l(M)(H*1),M;F	2(W),P;C	P,P;B	G,E;B	P,G;AH	G,I;t$196608,I;AF	M,I;B	E,G;A	R,M;a7:t$15,M;S	M,I;U	a9;a8:F	12(J),I;A(H)(I*1),I;AK	I;a9:F	4(J),M;S$23,J;O(J)(H*1),J;A(M)(H*1),M;L	J,J;T	aa;F(M)(I*2),J;A	J,J;l(J)(H*1),H;U	ad;aa:K	J,$1;T	ab;F(M)(I*4),J;A	J,J;A(J)(H*1),H;U	ad;ab:K	J,$2;T	ac;F(I)(M*1),J;A	J,J;O(J)(H*1),H;U	ad;ac:A$-1,H;ad:A	44a,J;A	J,80(G);A	H,E
A E,r0+24(FP)
V
ae:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn35637(SB),$56-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),J;A	J,44a;F-16(J),G;F-4(J),H;g	32(E),H;A	G,80(E);A$0,(H);S$-4,J;B E,(j);A J,8a;N ·gcasmFwdFn35589(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	ae;L	E,E;T	a0;Q	H,H;U	ad;a0:B	32(G),H;B	·_consts+1640(SB),J;A(J)(H*1),J;L	J,J;T	a1;Q	H,H;U	ad;a1:
A	l1+12(FP),I
K	I,$128;AZ	a9;F	22(J),M;O(M)(H*1),M;L	M,M;A$65535,P;A$4095,Z;s	Z,P;K	I,P;Ah	a2;A	J,M;A	I,P;r$5,I;t$134217726,I;S(H)(M*1),I;A	I,I;l(I)(H*1),I;t$63,P;S	P,I;U	a9;a2:K	I,$1114111;Ah	a8;F	16(J),P;A(H)(P*1),P;K	P,I;AW	a3;F	12(J),I;A(H)(I*1),I;S$-2,I;U	a9;a3:A	J,P;A(H)(P*1),P;L	M,M;d	a4;A$128,E;U	a5;a4:A$2040,E;a5:A	I,M;r$13,I;t$524286,I;S	P,I;S	E,I;A	I,I;l(I)(H*1),I;A	M,Z;r$8,M;t$62,M;S	P,M;F(M)(I*2),I;A	I,I;g	H,I;AG(I),I;L	I,I;As	a6;l	I,I;A	Z,M;r$3,Z;t$62,Z;S	Z,P;F(P)(I*2),I;A	I,I;l(I)(H*1),I;U	a7;a6:A	Z,M;r$4,Z;t$31,Z;t$32767,I;F(P)(I*2),P;r$2,Z;t$6,Z;A	M,R;r$3,M;A	M,W;t$48,M;S	P,M;S	Z,M;A	M,P;l(P)(H*1),I;t$14,W;F(W)(M*1),M;F	2(M),M;A	M,M;l(M)(H*1),M;F	2(W),P;C	P,P;B	G,E;B	P,G;AH	G,I;t$196608,I;AF	M,I;B	E,G;A	R,M;a7:t$15,M;S	M,I;U	a9;a8:F	12(J),I;A(H)(I*1),I;AK	I;a9:F	4(J),M;S$23,J;O(J)(H*1),J;A(M)(H*1),M;L	J,J;T	aa;F(M)(I*2),J;A	J,J;l(J)(H*1),H;U	ad;aa:K	J,$1;T	ab;F(M)(I*4),J;A	J,J;A(J)(H*1),H;U	ad;ab:K	J,$2;T	ac;F(I)(M*1),J;A	J,J;O(J)(H*1),H;U	ad;ac:A$-1,H;ad:A	44a,J;A	J,80(G);A	H,E
A E,r0+24(FP)
V
ae:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn35756(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;B	H,40a;A$26274772,(G)(H*1);F	108(J),H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn35233(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G;B	40a,H;A$26274720,(G)(H*1)
A	l0+8(FP),J
F	100(J),H;A(H)(G*1),G;L	G,G;d	a0;F	68(J),H;K	G,H;d	a0;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),E
K	40(E),$0;T	a1
A	l0+8(FP),J
a0:S$4,J;B E,(j);A J,8a;N ·Fn35521(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:
A	l0+8(FP),E
A E,r0+16(FP)
V

TEXT ·Fn35783(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;d	a1;L	G,G;Aa	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
S$-32,G;B	32(E),H;B	H,24a;A	G,E;A$32,J;A E,(j);A J,4a;N Hp140(SB);C 8a,E;B	24a,G
A	l0+8(FP),H
A	l1+12(FP),I
A	H,J;Q	M,M;U	a3;a0:Q	E,E;U	a2;a1:Q	E,E;a2:
A E,r0+16(FP)
V
a3:A	H,P;O(G)(P*1),P;F(M)(M*8),Z;F(M)(Z*4),M;S	P,M;F(E)(H*1),H;F	1(H),H;F(I)(J*1),P;K	H,P;AZ	a3;A	M,E;U	a2

TEXT ·Fn35820(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	8(J),M;O(I)(M*1),M;AQ$5,M;AN	a3;F	60(J),M;A(M)(I*1),J;L	J,J;d	a2;A	J,P;A(P)(I*1),P;S$4,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a5;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty6(SB),I;k	Z,I;T	a4
B	E,m+0(FP)
A	M,28a;B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),I;B	G,E;A	28a,M;U	a2;a1:
V
a2:A$0,(I)(M*1);a3:S$32,80(E)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:AB	E,E;U	a6

TEXT ·Fn361(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A(H)(G*1),H;L	H,H;d	a0;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),J
a0:F	16(J),H;A(H)(G*1),H;L	H,H;d	a1;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),J
a1:F	32(J),H;A(H)(G*1),H;L	H,H;d	a2;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),J
a2:F	36(J),H;A(H)(G*1),G;L	G,G;d	a3;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a4
A	l0+8(FP),J
a3:B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;T	a4
V
a4:
V

TEXT ·Fn36129(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	72(J),H;A(H)(G*1),H;AQ$7,H;AN	a0;Q	E,E;U	a2;a0:F	84(J),I;A(I)(G*1),I;L	I,I;d	a1;S$8,I;A(G)(I*1),I;L	I,I;Aa	a1;AQ$8,H;AZ	a1;F	76(J),H;A(H)(G*1),H;S$8,H;A(G)(H*1),G;AQ$7,G;AN	a1;Q	E,E;U	a2;a1:A$1,E;a2:
A E,r0+16(FP)
V

TEXT ·Fn36141(SB),$152-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);A$56,J;B E,(j);A J,8a;N ·gcasmFwdFn38022(SB);C 16a,E;A	E,100a
B	m+0(FP),G
B	32(G),H;B	H,128a;L	E,E;d	a1;F-4(E),I;A	I,I;O(H)(I*1),I;L$3,I;T	a0;L	E,E;U	a1;a0:A	E,J;A$56,M;B	G,E;Q	G,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	100a,J;L	J,J;A	J,E
B	m+0(FP),G
B	128a,H;a1:d	am;F	24(E),I;F	16(E),P;A	P,124a;A	I,(H)(P*1);F	12(E),Z;A	I,(H)(Z*1)
A	l1+12(FP),M
A	l0+8(FP),R
f	R,M;L	M,M;Aa	a7;A	I,48a;A	Z,120a;A	M,96a;A(P)(H*1),J;A	J,104a;A	J,W;f	E,W;A	W,116a;F(W)(M*1),Y;F-24(Y),Y;F	48(E),c;A	c,112a;A(c)(H*1),X;K	Y,$24;BJ	R12B;O	R12B,Y;L	X,X;SETLE	R13B;O	R13B,c;L	Y,c;T	a5;F(W)(M*1),Y;F-8(Y),Y;K	X,Y;As	a2;B	G,E;A	R,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	96a,H;A	104a,I;S	H,I;A	I,I;B	128a,P;u$0,(P)(I*1);A	116a,I;A	120a,P;A	H,Z;B	128a,R;U	a6;a2:A	Y,108a;F(W)(M*1),J;F-7(J),J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;L	E,E;T	a3;A	100a,E;A	48a,I;A	124a,P;A	120a,Z;A$-5,J;U	a8;a3:A	E,92a;B	H,136a;A	116a,M;F-24(M),I;L	I,I;Aa	a4;A	E,J;A	I,M;B	G,E;A	48a,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	92a,H;A	116a,I;F(I)(H*1),P;F-24(P),P;A	P,P;B	136a,Z;u$0,(Z)(P*1);A	H,E
B	m+0(FP),G
A	I,M;a4:F(M)(E*1),J;F-24(J),J;B	G,E
A	l0+8(FP),G
A	96a,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	92a,H;A	116a,I;F(I)(H*1),P;A	96a,Z;F(P)(Z*1),P;F-24(P),P;A	P,P;B	136a,R;u$0,(R)(P*1);A	112a,P;A	108a,W;A	W,(R)(P*1);A	120a,P;A	H,(R)(P*1);U	a6;a5:B	G,E;A	R,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	96a,H;A	104a,I;S	H,I;A	I,I;B	128a,P;u$0,(P)(I*1);A	116a,I;A	120a,P;A	H,Z;B	128a,R;a6:A(R)(P*1),G;S	I,G;F(Z)(G*1),G;F-24(G),G;A	124a,I;A	G,(R)(I*1);A	100a,E
B	m+0(FP),G
A	48a,I;A	P,Z;B	R,H;A	124a,P;a7:Q	J,J;a8:L	J,J;d	al;A	80(G),M;A	96(G),R;A	M,W;f	R,M;K	M,$65536;As	ak;F-32(W),M;A	M,80(G);A	E,M;A(H)(M*1),M;K	M,$3;Aa	ag;K	M,$5;Aa	ac;K	M,$6;d	aa;K	M,$8;AW	ao;A(H)(Z*1),J;L	J,J;d	a9;A	J,80a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	80a,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	100a,E
B	m+0(FP),G
A	124a,P;a9:A(H)(P*1),I;L	I,I;T	aq;U	ao;aa:A(H)(Z*1),J;L	J,J;d	ab;A	J,56a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	56a,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	100a,E
B	m+0(FP),G
ab:F	32(E),I;A(I)(H*1),J;L	J,J;d	ao;A	J,52a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn36136(SB)
B	m+0(FP),G
A	52a,I;U	aj;ac:K	M,$4;T	ad;A(H)(Z*1),J;L	J,J;d	ao;A	J,60a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn36136(SB)
B	m+0(FP),G
A	60a,I;U	aj;ad:A(H)(Z*1),J;L	J,J;d	ae;A	J,72a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	72a,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	100a,E
B	m+0(FP),G
A	124a,P;ae:A(H)(P*1),I;K	I,$3;T	ao;F	20(E),I;A(I)(H*1),J;L	J,J;d	af;A	J,68a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	68a,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	100a,E
B	m+0(FP),G
af:F	24(E),I;A(I)(H*1),J;L	J,J;d	ao;A	J,64a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn36136(SB)
B	m+0(FP),G
A	64a,I;U	aj;ag:L	M,M;T	ah;F	48(E),M;A(H)(M*1),M;L	M,M;d	ao;A(H)(Z*1),H;L	H,H;d	ao;K	H,I;d	ao;A	H,I;U	aj;ah:K	M,$1;T	ai;F	48(E),I;A(H)(I*1),I;L	I,I;d	ao;A	I,M;A(H)(M*1),J;L	J,J;d	aj;A	I,84a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),G
A	84a,I;U	aj;ai:K	M,$3;T	ao;F	40(E),I;A(H)(I*1),H;L	H,H;d	ao;A	H,I;aj:B	G,E;A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB);A	100a,E
B	m+0(FP),G
U	ao;ak:N Hp6(SB);U	an;al:
A E,r0+16(FP)
V
am:Q	E,E
A E,r0+16(FP)
V
an:U	an;ao:S$32,80(G);A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB);U	am;ap:
B	m+0(FP),E
B	32(E),H;A	100a,E
B	m+0(FP),G
A	88a,I;aq:F	16(I),M;A(H)(M*1),M;A	M,88a;F	12(I),P;A(P)(H*1),J;L	J,J;d	ar;A	I,116a;A	J,76a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn36136(SB)
B	m+0(FP),E
A	76a,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),G
A	116a,I;ar:B	G,E;A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB);A	88a,G;L	G,G;T	ap;A	100a,E
B	m+0(FP),G
U	ao

TEXT ·Fn3616(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),G;A	G,44a;S$-16,G;A	G,80(E);Q	J,J;B E,(j);A J,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	44a,G;S$-4,G
A	l0+8(FP),J
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3572(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:B	32(H),G;K	E,$-1;T	a2;A	44a,E;A$1,J;U	a3;a2:A	44a,E;F-4(E),J;A(G)(J*1),J;F-127(J),I;K	J,$160;Al	BL;O	BL,J;K	I,$-95;Al	SIB;O	SIB,I;L	J,I;A$2,J;A$3,I;s	I,J;a3:
A	l1+12(FP),I
S$8,I;A	J,(G)(I*1);A	E,80(H)
V

TEXT ·Fn36240(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
F	12(J),H;g	32(E),H;A(H),H;A	H,60a;f	G,M;A	M,56a;F(M)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn38022(SB);C 16a,E;L	E,E;d	a1;A	E,52a;A	56a,M;L	M,M;d	a0;A	E,J
A	l1+12(FP),G
B	m+0(FP),E
B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	52a,E;A	56a,M;a0:A	60a,H;L	H,H;Aa	a1;F(E)(M*1),J
B	m+0(FP),E
Q	G,G;A	H,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	52a,E;a1:
A E,r0+24(FP)
V

TEXT ·Fn36246(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	G,G;O(H)(G*1),J;F-65(J),M;O	DIB,M;K	M,$26;AN	a0;A$32,E;U	a2;a0:S$-97,J;O	BL,J;K	J,$25;AC	a1;Q	E,E;U	a3;a1:A$-32,E;a2:A	I,J;B$4294967297,M;B	M,(H)(J*1);O(H)(G*1),G;F	8(I),J;S	E,G;A	G,(H)(J*1);A$1,E;a3:
A E,r0+24(FP)
V

TEXT ·Fn36262(SB),$32-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),I;K	G,$127;AC	a4;K	M,$12;AC	a0;Q	G,G;U	a2;a0:C	M,M;A	G,H;B	M,G;A$1,P;AH	G,P;L$4256,P;T	a1;Q	G,G;U	a2;a1:F	24(J),M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),I;B	Ty2(SB),J;k	P,J;T	a5
B	E,m+0(FP)
B(I),G;A	H,J;B	I,H;N	G
B	m+0(FP),G
K	40(G),$0;T	a3;K	E,$1;BD	CL;O	CL,G;a2:A	G,E
A E,r0+24(FP)
V
a3:Q	E,E
A E,r0+24(FP)
V
a4:B	·_consts+1648(SB),H;F(H)(G*2),H;A	H,H;l(I)(H*1),E;C	M,G;r	G,E;t$1,E
A E,r0+24(FP)
V
a5:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);AB	E,E

TEXT ·Fn36312(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	G,J;Ah	a0;A	G,I;U	a1;a0:B	32(E),H;A	G,I;f	J,G;t$1,G;f	G,I;F	1(I),G;O(G)(H*1),G;t$252,G;K	G,$220;T	a1;F	1(J),G;K	I,G;AC	a1;F-1(I),G;A	G,G;O(G)(H*1),G;t$252,G;K	G,$216;A$0,G;A$-2,H;Af	H,G;S	G,I;a1:A	I,E
A E,r0+16(FP)
V

TEXT ·Fn36469(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;L	J,J;d	a5;F	540(J),H;A(H)(G*1),E;L	E,E;d	a4;F	28(E),H;A(G)(H*1),H;L	H,H;d	a0;F	32(E),H;O(G)(H*1),H;L	H,H;T	a3;a0:F	20(E),H;A(H)(G*1),H;K	H,$48;AC	a1;A$8527166,G;U	a2;a1:B	·_consts+1656(SB),J;F(J)(H*4),H;A	H,H;A(H)(G*1),G;a2:A	G,E
A E,r0+16(FP)
V
a3:S$32,E
A E,r0+16(FP)
V
a4:B	·_consts+1656(SB),H;A(G)(H*1),E
A E,r0+16(FP)
V
a5:B	·_consts+1664(SB),H;A(H)(G*1),E
A E,r0+16(FP)
V

TEXT ·Fn36470(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	540(J),I;A(I)(H*1),I;L	I,I;T	a0;Q	H,H;U	a3;a0:F	8(I),M;B(H)(M*1),M;S$112,J;B(H)(J*1),J;k	J,M;d	a1;Q	H,H;U	a3;a1:F	20(I),J;A(J)(H*1),H;K	H,$42;AC	a2;A$1,H;U	a3;a2:A	H,G;B$4393686499326,H;z	G,H;a3:t$1,H;A	H,E
A E,r0+16(FP)
V

TEXT ·Fn36658(SB),$40-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;T	a0;Q	I,I;U	a3;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B E,(j);A J,8a;N ·gcasmFwdFn36719(SB)
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),G
A	l0+8(FP),H
F	296(H),J;A(J)(G*1),I;L	I,I;T	a1;Q	I,I;U	a3;a1:F	12(I),M;A(M)(G*1),P;A	P,(G)(J*1);L	P,P;T	a2;S$300,H;A$0,(G)(H*1);a2:A$0,(G)(M*1);a3:A	I,E
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn36702(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	808(M),I;A(I)(H*1),I;F	804(M),P;A(P)(H*1),Z;f	Z,I;K	G,I;Ah	a1;L	G,G;d	a0
A	G,l1+12(FP)
B	H,56a;A	P,52a;F	792(M),I;A(I)(H*1),H;S	Z,H;A	G,M;A	H,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
A	l1+12(FP),G
B	56a,H;A	52a,P;a0:S	G,(H)(P*1);Q	E,E;U	a2;a1:A$-1,E;a2:
A E,r0+24(FP)
V

TEXT ·Fn36703(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	828(M),I;A	I,68a;A(I)(H*1),P;S	G,P;F	816(M),Z;A(Z)(H*1),R;K	R,P;AN	a0;A	R,W;U	a5;a0:Q	P,P;a1:L	P,P;d	a2;A$-1,E;U	a4;a2:L	G,G;d	a3;B	H,72a;F	812(M),P;A(H)(P*1),P;S(H)(I*1),P;A	G,M;A	J,G;A	P,J;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB)
A	l1+12(FP),G
B	72a,H;A	68a,I;a3:S	G,(H)(I*1);Q	E,E;a4:
A E,r0+24(FP)
V
a5:S	R,R;L	R,R;Aa	a6;K	R,P;AZ	a5;a6:
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	Z,64a;K	R,P;AZ	a9;L	R,R;Aa	a9;A	P,56a;A	R,52a;F	812(M),I;A	I,60a;A(I)(H*1),J;A	R,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);C 16a,E
B	m+0(FP),H
B	32(H),I;L	E,E;T	a7;A	64a,M;A(M)(I*1),R;B	H,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
A	56a,P;A	64a,Z;B	I,H;A	R,W;A	68a,I;U	a9;a7:A	64a,Z;A	52a,R;A	R,(I)(Z*1);A	60a,Z;A	E,(I)(Z*1);B	H,E
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
Q	P,P;B	I,H;A	68a,I;U	a1;a8:A	R,W;a9:F	8192(W),R;L	R,R;Aa	aa;K	R,P;AZ	a8;aa:K	R,P;AZ	ab;L	R,R;Aa	ab;A	R,48a;F	812(M),I;A	I,60a;A(H)(I*1),J;A	R,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);C 16a,E;L	E,E;T	ac
B	m+0(FP),E
A	l2+16(FP),M
ab:F	884(M),J;A$9742989,G;B E,(j);A J,8a;A G,12a;N ·Fn36746(SB)
B	m+0(FP),E
B	32(E),H
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,I
A	l2+16(FP),M
A$-1,P;U	a1;ac:
B	m+0(FP),Z
B	32(Z),H;A	64a,R;A	48a,W;A	W,(H)(R*1);A	60a,R;A	E,(H)(R*1);B	Z,E
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,I
A	l2+16(FP),M
Q	P,P;U	a1

TEXT ·Fn36730(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	867(J),H;O(G)(H*1),H;K	H,$1;d	a0;Q	E,E;U	a5;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
F	872(J),H;A(G)(H*1),J;B E,(j);A J,8a;N ·gcasmFwdFn16442(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;L	E,E;AD	a1;A$8858701,E;U	a2;a1:K	E,$2147483647;T	a5;A$8858740,E;a2:
A	l0+8(FP),J
Q	M,M;A	E,H;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn36713(SB)
B	m+0(FP),H
K	40(H),$0;d	a4;a3:Q	E,E
A E,r0+16(FP)
V
a4:A$-1,E;a5:
A E,r0+16(FP)
V

TEXT ·Fn36739(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);A$256,J;B E,(j);A J,8a;N ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),H
A	H,I;A	E,(G)(I*1);L	E,E;T	a0;A$26626304,(G)(I*1);Q	E,E;U	a1;a0:A	E,E;u$0,(G)(E*1);A$256,E;a1:F	4(H),J;A$0,(G)(J*1);S$8,H;A	E,(G)(H*1)
V

TEXT ·Fn36746(SB),$88-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;A	E,52a
B	m+0(FP),G
B	32(G),H
A	l0+8(FP),I
L	I,I;d	a3;F	8(I),P;A(P)(H*1),Z;L	Z,Z;d	a2;A	P,60a;F	4(I),R;A	R,56a;A(R)(H*1),W;A	W,Y;Q$2147483647,W;K	E,W;AN	a0;F(E)(Y*1),W;F	1(W),W;K	Z,W;AZ	aa;A$1,J;U	a4;a0:A	I,Z;A(H)(Z*1),J;K	J,$26626304;d	a1;B	Z,64a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;B	E,G
A	l0+8(FP),I
A	60a,P;B	64a,Z;A	56a,R;A	52a,E;a1:A$0,(H)(R*1);A$26626304,(H)(Z*1);U	a7;a2:Q	J,J;U	a4;a3:Q	J,J;a4:L	J,J;d	a6;L	E,E;d	a5;B	H,72a;A	I,P;A(H)(P*1),J;S$4,I;S(H)(I*1),J;A	E,M;B	G,E
A	l1+12(FP),G
B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	52a,E;B	72a,H
A	l0+8(FP),I
a5:F	4(I),G;A(H)(G*1),J;S	J,E;A	E,(H)(G*1);A	I,G;A(H)(G*1),G;S	G,E;A	E,E;u$0,(H)(E*1);a6:
V
a7:Q	J,J;Q	M,M;a8:A	J,(H)(P*1);A	M,J;U	a4;a9:A	M,Z;aa:F(Z)(Z*1),M;K	W,M;Ah	a9;A	I,I;B	I,64a;A(H)(I*1),J;K	M,$2147483647;A$2147483647,H;Ay	H,M;A	M,48a;B	G,E;A	M,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);C 16a,E
B	m+0(FP),H
B	32(H),I;L	E,E;d	ab;B	64a,Z;A	E,(I)(Z*1);A	52a,E;B	H,G;A	60a,P;B	I,H;A	48a,J;A$1,M
A	l0+8(FP),I
U	a8;ab:B	64a,P;A(P)(I*1),J;K	J,$26626304;d	ac;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),I;B	E,H;B	64a,P;ac:A	56a,Z;A$0,(I)(Z*1);A$26626304,(I)(P*1);A	52a,E;B	H,G;A	60a,P;B	I,H
A	l0+8(FP),I
U	a7

TEXT ·Fn36797(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
A	J,G;g	32(E),G;AJ(G),G;L	G,G;AD	a2;A	G,H;t$224,G;K	G,$192;d	a1;A	H,G;t$240,H;K	H,$224;T	a0;A$3,E
A E,r0+16(FP)
V
a0:t$248,G;K	G,$240;A$1,E;A$4,G;Af	G,E
A E,r0+16(FP)
V
a1:A$2,E
A E,r0+16(FP)
V
a2:A$1,E
A E,r0+16(FP)
V

TEXT ·Fn36807(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
A	J,G;g	32(E),G;O(G),G;K	G,$142;T	a0;A$1,G;U	a1;a0:K	G,$143;d	a3;AJ	CL,H;L	H,H;As	a2;K	G,$127;A$1,H;A$-1,J;Af	J,H;K	G,$32;AU	J,H;L	G,G;A$0,G;s	H,G;a1:A	G,E
A E,r0+16(FP)
V
a2:A$2,E
A E,r0+16(FP)
V
a3:A$2,E
A E,r0+16(FP)
V

TEXT ·Fn36813(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	J,I;g	H,I;AJ(I),I;L	I,I;As	a0;A$1,G;U	a2;a0:K	G,$2;As	a3;F	95(I),G;O	CL,G;K	G,$93;AC	a1;A$-1,G;U	a2;a1:F	1(J),G;O(H)(G*1),G;S$95,G;O	CL,G;K	G,$94;A$-1,G;A$2,H;AU	H,G;a2:A	G,E
A E,r0+16(FP)
V
a3:A$-1,E
A E,r0+16(FP)
V

TEXT ·Fn36965(SB),$80-36
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),M
B	32(E),H;A	J,P;O(P)(H*1),P;L	P,P;T	a0;A$9582552,R;Q	I,I;U	a4;a0:F	1(J),Z;A	P,I;A$9582552,R;A$9,W;U	a2;a1:n	Z;AK	W;a2:A	R,Y;O(Y)(H*1),Y;K	P,Y;T	a3;L	Y,Y;d	a3;L	W,W;d	a3;A	Z,P;O(P)(H*1),P;n	R;L	P,P;T	a1;Q	P,P;a3:A	P,Z;A	I,P;A	Z,I;a4:
B	E,m+0(FP)
A	R,Z;O(Z)(H*1),Z;K	I,Z;d	a6;L	P,P;d	a5;F	1(J),Z;A$9582512,I;A$8,R;U	ab;a5:A$9582512,I;Q	P,P;U	a8;a6:A$2,I;B E,(j);A J,8a;B G,16a;A M,24a;A I,28a;N ·gcasmFwdFn36963(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a7
A E,r0+32(FP)
V
a7:Q	E,E
A E,r0+32(FP)
V
a8:A	I,Z;O(Z)(H*1),Z;K	P,Z;T	a9;A$1,I;B E,(j);A J,8a;B G,16a;A M,24a;A I,28a;N ·gcasmFwdFn36963(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a7
A E,r0+32(FP)
V
a9:B	·_consts+728(SB),G;A$28,(H)(G*1);A$-1,E
A E,r0+32(FP)
V
aa:n	Z;AK	R;A	W,I;ab:A	I,W;O(W)(H*1),W;K	P,W;T	ae;L	W,W;d	ad;L	R,R;d	ac;A	Z,P;O(P)(H*1),P;F	1(I),W;L	P,P;T	aa;Q	P,P;U	af;ac:A	I,W;U	af;ad:A	I,W;U	af;ae:A	I,W;af:A	W,I;U	a8

TEXT ·Fn36974(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
F	120(G),M;A	M,60a;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn36970(SB)
A	l1+12(FP),G
F	40(G),H;A	H,56a;F	80(G),M;A	M,52a
A	l0+8(FP),J
S$40,J
B	m+0(FP),E
A	H,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn36970(SB)
A	l0+8(FP),J
S$80,J
B	m+0(FP),E
A	52a,G;A	60a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn36970(SB)
A	l0+8(FP),J
S$120,J
B	m+0(FP),E
A	l1+12(FP),G
A	56a,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn36970(SB)
V

TEXT ·Fn370(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	176(J),I;B(I)(H*1),I;F	176(G),M;B(M)(H*1),M;k	M,I;T	a1;S$48,J;B(J)(H*1),J;S$48,G;B(G)(H*1),G;k	G,J;T	a0;Q	G,G;U	a2;a0:A$1,E;A$-1,G;Ac	G,E
A E,r0+16(FP)
V
a1:A$1,G;A$-1,H;Ac	H,G;a2:A	G,E
A E,r0+16(FP)
V

TEXT ·Fn37082(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a0;B	32(E),G;U	a2;a0:A$1,E
A E,r0+16(FP)
V
a1:n	J;a2:A	J,H;O(G)(H*1),H;K	H,$10;AW	a3;L	H,H;d	a0;K	H,$9;AD	a1;U	a4;a3:K	H,$13;d	a1;K	H,$32;d	a1;a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn37101(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	80(E),I;F-16(I),P;A	P,80(E);B	·_consts+1672(SB),P;A(H)(P*1),Z;L	Z,Z;T	a0;B	·_consts+704(SB),Z;A(Z)(H*1),Z;A	Z,(H)(P*1);a0:
B	E,m+0(FP)
A	I,60a;S$-4,I;A	M,(H)(I*1);B	·_consts+1672(SB),I;A(I)(H*1),J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn38011(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a1
V
a1:A	60a,E;A	E,80(H)
V

TEXT ·Fn37108(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
A	80(E),I;A	96(E),P;A	I,Z;f	P,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(Z),P;A	P,80(E);F	164(J),P;A(P)(I*1),P;L	P,P;T	a1;B	·_consts+1680(SB),P;A(P)(I*1),I;L	I,I;d	a3;U	a2;a1:A	P,I;a2:B	64(E),P;C	I,I;k	P,I;AC	a6;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty0(SB),I;k	Z,I;T	a5
B	E,m+0(FP)
B(H),I;N	I
B	m+0(FP),I
K	40(I),$0;T	a4;B	I,E;a3:S$32,80(E)
V
a4:
V
a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn37265(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	G,$1;d	a0;A$12,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	a4
A	l0+8(FP),E
L	E,E;d	a5;B	32(H),G;S$8,E;A$12,(G)(E*1)
V
a0:B E,(j);A J,8a;N ·gcasmFwdFn16147(SB);AI 16a,X0
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),H
F	8(H),J;A(G)(J*1),G;L	G,G;T	a5;Ag	X0,X0;T	a1;JPC	a2;a1:B$9221120237041090560,G;B	G,X1;U	a3;a2:B	X0,G;BTRQ$63,G;B	G,X1;a3:BI	X1,X0;B E,(j);AI X0,8a;N ·gcasmFwdFn16173(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4
A	l0+8(FP),J
A	E,H;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	a5;a4:
V
a5:
V

TEXT ·Fn37266(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);K	G,$1;d	a0;A$12,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn16139(SB)
B	m+0(FP),H
K	40(H),$0;T	a4
A	l0+8(FP),E
L	E,E;d	a5;B	32(H),G;S$8,E;A$12,(G)(E*1)
V
a0:B E,(j);A J,8a;N ·gcasmFwdFn16147(SB);AI 16a,X0
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),H
F	8(H),J;A(G)(J*1),G;L	G,G;T	a5;Ag	X0,X0;T	a1;JPC	a2;a1:B$9221120237041090560,G;B	G,X1;U	a3;a2:SQRTSD	X0,X1;a3:BI	X1,X0;B E,(j);AI X0,8a;N ·gcasmFwdFn16173(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a4
A	l0+8(FP),J
A	E,H;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;d	a5;a4:
V
a5:
V

TEXT ·Fn37409(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;d	a0;B	32(E),H;Q	E,E;U	a2;a0:Q	E,E;a1:l	E,E
A E,r0+16(FP)
V
a2:F	4(J),I;A(I)(H*1),I;t	G,I;L$768,I;d	a3;F	10(J),I;l(H)(I*1),I;F(I)(E*1),E;F	4(E),E;a3:A	J,J;A(J)(H*1),J;L	J,J;T	a2;U	a1

TEXT ·Fn37475(SB),$80-32
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),M
B	32(E),H;F	28(J),P;A	P,68a;A(P)(H*1),I;A$4294967295,H;k	M,H;CMOVQCC	H,M;A	G,J;A$1,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn37944(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a6;L	E,E;T	a3;B	32(H),G;A	68a,I;A(I)(G*1),J;F	68(J),I;A(G)(I*1),I;L	I,I;AD	a0;A	J,H;A(H)(G*1),H;U	a2;a0:A	E,60a;A	J,64a;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn37920(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;A	64a,J;A	J,I;A(I)(H*1),I;L	E,E;T	a1;A	60a,E;B	H,G;A	I,H;U	a2;a1:A	I,56a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn37921(SB)
B	m+0(FP),G
B	32(G),H;A	60a,E;B	H,G;A	56a,H;a2:AQ$5,H;AZ	a4;a3:A	E,E
B E,r0+24(FP)
V
a4:B	·_consts+728(SB),H;A(G)(H*1),H
A	l0+8(FP),J
L	J,J;d	a5;F	4(J),I;A	H,(G)(I*1);A	J,H;A$5,(G)(H*1);a5:B$-1,E
B E,r0+24(FP)
V
a6:Q	E,E
B E,r0+24(FP)
V

TEXT ·Fn37503(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;S$-4,I;A	G,(H)(I*1);A	J,J;A	G,E;B	J,G;A$1,M;v	G,M;U	a1;a0:BTSQ	J,M;A	G,E;a1:F	4(E),G;A	G,(H)(I*1);A	E,J;g	H,J;C(J),J;Aj	J,J;AD	a0;B	M,E
B E,r0+16(FP)
V

TEXT ·Fn37532(SB),$80-32
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),M
B	32(E),H;F	164(J),P;A	P,68a;A(P)(H*1),Z;F	68(Z),R;A(R)(H*1),R;L	R,R;AD	a0;A	Z,Z;t$-49,(H)(Z*1);U	a2;a0:
A	G,l1+12(FP)
A	Z,64a;A	Z,J;B E,(j);A J,8a;N ·gcasmFwdFn37920(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;A	64a,J;A	J,I;t$-49,(H)(I*1);L	E,E;T	a1;B	G,E
A	l1+12(FP),G
B	l2+16(FP),M
A	68a,P;U	a2;a1:B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn37921(SB)
B	m+0(FP),E
B	32(E),H
A	l1+12(FP),G
B	l2+16(FP),M
A	68a,P;a2:A(H)(P*1),I;A	G,J;A$1,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn37951(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a9;A	E,G;B	32(H),I
B	l2+16(FP),M
k	M,G;T	a6;A	68a,G;A(I)(G*1),J;F	68(J),G;A(G)(I*1),G;L	G,G;AD	a3;A	J,G;A(I)(G*1),G;U	a5;a3:A	J,60a;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn37920(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;A	60a,J;A	J,I;A(H)(I*1),I;L	E,E;T	a4
B	l2+16(FP),M
A	I,G;B	H,I;U	a5;a4:A	I,56a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn37921(SB)
B	m+0(FP),G
B	32(G),H
B	l2+16(FP),M
A	56a,G;B	H,I;a5:AQ$5,G;AN	a8;a6:B	·_consts+728(SB),G;A(G)(I*1),G
A	l0+8(FP),H
L	H,H;d	a7;F	4(H),J;A	G,(I)(J*1);A	H,G;A$6,(I)(G*1);a7:B$-1,M;a8:B	M,E
B E,r0+24(FP)
V
a9:Q	E,E
B E,r0+24(FP)
V

TEXT ·Fn37542(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;B	32(E),M;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
F-32(P),I;A	I,80(E);L	G,G;d	a1;F	4(G),I;A(I)(M*1),I;L	I,I;T	a2;a1:B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),I
U	a3;a2:F	8(G),P;B	64(E),Z;C	I,I;A(P)(M*1),M;k	Z,I;AC	a6;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty3(SB),I;k	Z,I;T	a5;B(H),I;A	J,G;A	M,J;w$-16;N	I;w$16
B	m+0(FP),I
K	40(I),$0;T	a4;a3:S$32,80(I)
V
a4:
V
a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn3764(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;K	I,$17;AZ	a0
B	E,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
F	4(J),M;A(H)(M*1),J;F	1(I),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3779(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),I
A	l1+12(FP),P
A	P,P;A	E,(I)(P*1);L	E,E;d	a2
A	l2+16(FP),M
A	E,G;B	H,E;B	I,H
A	l3+20(FP),I
a0:L	I,I;d	a1;A	G,52a;B	H,56a;A	G,J;A	M,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	52a,G;B	56a,H
A	l3+20(FP),I
a1:S	I,G;A	G,G;u$0,(H)(G*1);Q	E,E
A E,r0+24(FP)
V
a2:A$2,E
A E,r0+24(FP)
V
a3:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn37644(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,I;B(H)(I*1),H;B$4611686018427387903,M;k	H,M;AC	a0;A$11,E;U	a3;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	I,40a;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn37643(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a3;B	32(H),G
A	l0+8(FP),H
A	H,H;B	40a,J;B(G)(J*1),J;A(G)(H*1),I;Aj	J,J;As	a1;Q	E,E;U	a8;a1:Q	E,E;U	a4;a2:Q	E,E
A E,r0+16(FP)
V
a3:
A E,r0+16(FP)
V
a4:A	I,J;Q	M,M;U	a6;a5:n	M;a6:z$7,J;Aj	J,J;T	a5;F(E)(I*1),J;F(M)(J*1),J;F	1(J),J;A	J,(G)(H*1);Q	E,E;U	a3;a7:A	M,E;a8:F	1(E),M;z$7,J;Aj	J,J;T	a7;A	M,E;U	a4

TEXT ·Fn37672(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	12(J),H;A(H)(G*1),H;K	H,$4;AC	a0;B$-1,G;U	a4;a0:F	16(J),I;A(I)(G*1),I;K	I,$4;AC	a1;B$-1,G;U	a4;a1:S	I,H;K	H,$4;AC	a2;B$-1,G;U	a4;a2:F	20(J),H;A(G)(H*1),H;K	H,$4;AC	a3;B$-1,G;U	a4;a3:A	J,H;A(G)(H*1),G;g$33136,G;a4:B	G,E
B E,r0+16(FP)
V

TEXT ·Fn3770(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;A	J,H;B	H,48a;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn3760(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H;B	48a,I;A	E,(H)(I*1)
A	l0+8(FP),I
S$4,I;A	I,44a;A(I)(H*1),J;B	G,E;A$1,G;B E,(j);A J,8a;A G,12a;N ·Fn3778(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;A	44a,I;A	E,(G)(I*1)
A	l0+8(FP),J
F	8(J),I;A(I)(G*1),M;L	M,M;T	a0;Q	E,E;U	a1;a0:A	I,44a;B	H,E;A	M,J;B E,(j);A J,8a;N ·gcasmFwdFn4330(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H
A	l0+8(FP),J
A	44a,I;B	H,G
B	m+0(FP),H
a1:A	E,(G)(I*1);B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn4330(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn37719(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	4(J),P;A(P)(H*1),P;A	80(E),M;A	M,56a;F-16(M),Z;A	Z,80(E);F-4(M),Z;A	Z,60a;A$0,(H)(Z*1);S$4,P;A(P)(H*1),J;S$-4,M;A$20,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn18464(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+16(FP)
V
a0:B	32(H),G;A	60a,J;A(G)(J*1),G;A	56a,J;A	J,80(H);K	G,$20;AS	CL;O	CL,G;K	E,$1;AS	DL;O	DL,E;t	G,E
A E,r0+16(FP)
V

TEXT ·Fn37720(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a5
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;A	J,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn37715(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G
A	l0+8(FP),J
F	4(J),H;A(H)(G*1),H;L	H,H;d	a4;A	H,36a;F	4(H),I;A(I)(G*1),I;L	I,I;d	a0;A	I,J;B E,(j);A J,8a;N ·gcasmFwdFn18459(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G;A	36a,H
A	l0+8(FP),J
a0:A	H,I;A(G)(I*1),G;L	G,G;d	a3;A	G,J;B E,(j);A J,8a;N ·Fn18470(SB)
B	m+0(FP),E
K	40(E),$0;d	a2;a1:
V
a2:A	36a,H;a3:A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),J
a4:B E,(j);A J,8a;N ·gcasmFwdFn38023(SB);a5:
V

TEXT ·Fn37737(SB),$88-24
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),M;A	M,72a;F-16(M),I;A	I,80(E);F-8(M),I;A	I,76a;B$0,(H)(I*1);S$-8,M;Q	J,J;A$1000000000,G;B E,(j);A J,8a;B G,16a;A M,24a;N ·gcasmFwdFn37745(SB);C 32a,E
B	m+0(FP),H
B	32(H),I;A	76a,P;B(I)(P*1),P;z$1,P;B$-8543223759426509416,E;B	H,G;Au	P;z$28,H
A	l0+8(FP),P
L	P,P;d	a0;A	P,J;B	H,(I)(J*1);a0:A	72a,J;A	J,80(G);B	H,E
B E,r0+16(FP)
V

TEXT ·Fn3778(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	J,J;d	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	32(E),G;A	J,H;B	H,48a;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn3775(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H;B	48a,I;A	E,(H)(I*1)
A	l0+8(FP),J
F	4(J),I;A(I)(H*1),M;L	M,M;T	a0;Q	E,E;U	a1;a0:A	I,44a;A	M,40a;A	M,I;B	I,48a;A(I)(H*1),J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn3760(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H;B	48a,I;A	E,(H)(I*1);B	G,E;A	40a,J;B E,(j);A J,8a;N ·gcasmFwdFn4330(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H
A	l0+8(FP),J
A	44a,I;a1:A	E,(H)(I*1)
A	l1+12(FP),H
L	H,H;d	a4;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn4330(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:A	E,J;a4:A	J,E
A E,r0+16(FP)
V
a5:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn37789(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	·_consts+1688(SB),I;A(I)(H*1),M;L	M,M;T	a0;A$28255024,(H)(I*1);A$28255024,M;a0:K	J,$76;AC	a1;Q	J,J;a1:B	·_consts+1696(SB),I;F(I)(J*2),I;A	I,I;l(H)(I*1),J;F	20(M),I;A(I)(H*1),G;S$26781896,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn37851(SB);C 16a,E
A E,r0+16(FP)
V

TEXT ·Fn37799(SB),$0-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),E;F-24(E),I;B$0,(H)(I*1);A	J,I;B$0,(H)(I*1);F-16(E),M;B$0,(H)(M*1);F	8(J),M;B$0,(H)(M*1);S$-8,E;B$0,(H)(E*1);F	16(J),E;B$0,(H)(E*1);L	G,G;d	a0;A	G,E;A(H)(E*1),E;A	E,(H)(I*1);a0:
V

TEXT ·Fn3789(SB),$72-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
q	AL,(E);L	J,J;T	a0;Q	E,E;U	a3;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
F	1(I),H;A	G,J;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3779(SB);C 16a,E
B	m+0(FP),H
B	32(H),I;K	40(H),$0;T	a4;L	E,E;T	a1;Q	E,E;U	a3;a1:
A	l3+20(FP),M
L	M,M;d	a2;A	E,52a;B	I,56a;A	E,J
A	l2+16(FP),G
B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	52a,E;B	56a,I
A	l3+20(FP),M
a2:F(E)(M*1),G;A	G,G;u$0,(I)(G*1)
A	l0+8(FP),G
F	4(G),H;A	M,(I)(H*1);A	G,G;A	E,(I)(G*1);a3:
A E,r0+24(FP)
V
a4:Q	E,E
A E,r0+24(FP)
V

TEXT ·Fn37956(SB),$96-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	68(J),I;A(I)(H*1),I;L	I,I;As	a4;B	·_consts+1704(SB),P;A(P)(H*1),P;K	P,$28255056;d	a0;A	I,56a;B E,(j);N ·gcasmFwdFn37797(SB)
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),J
A	56a,I;a0:B	·_consts+1712(SB),P;A(P)(H*1),P;t$-1073741825,I;K	P,I;d	a3;F	68(J),I;A	I,Z;A(H)(Z*1),R;L	R,R;A	P,W;s	R,P;A	P,(H)(Z*1);d	a2;AF$1073741824,W;L	P,P;A	W,R;s	P,W;A	W,(H)(Z*1);d	a1;A	I,68a;B	Z,80a;A	R,76a;U	a9;a1:A$1,G;U	a7;a2:A$1,G;U	a7;a3:Q	G,G;U	a7;a4:B E,(j);A J,8a;N ·gcasmFwdFn37946(SB)
B	m+0(FP),G
K	40(G),$0;T	a6;B	32(G),E
A	l0+8(FP),G
A	G,G;t$-33,(E)(G*1);a5:
V
a6:
V
a7:A	G,60a;B E,(j);A J,8a;N ·gcasmFwdFn37946(SB)
B	m+0(FP),G
K	40(G),$0;T	a6;B	32(G),E
A	l0+8(FP),G
A	G,H;t$-33,(E)(H*1);A	60a,H;L	H,H;d	a5;S$68,G;A	G,G;A$0,(E)(G*1)
V
a8:A	W,R;a9:AQ$30,P;AZ	aa;A	P,W;AF$1073741824,P;A(H)(Z*1),Y;K	W,Y;Af	P,Y;A	Y,(H)(Z*1);T	ae;aa:A	80(E),W;F-16(W),Y;A	Y,80(E);A$-100,G;U	ac;ab:S$4,G;ac:A(H)(Z*1),Y;K	Y,P;T	ad;F-4(W),Y;A$0,(H)(Y*1);A(H)(Z*1),c;K	c,P;T	ad;A$0,(H)(Y*1);A(H)(Z*1),c;K	c,P;T	ad;A$0,(H)(Y*1);A(H)(Z*1),c;K	c,P;T	ad;A$0,(H)(Y*1);K	G,$-4;T	ab;A(H)(Z*1),Y;K	Y,P;T	ad;A	W,72a;A	P,64a;U	ag;ad:A	W,80(E);ae:A(H)(Z*1),P;L	P,P;A	R,W;s	P,R;A	R,(H)(Z*1);T	a8;A$1,G;U	a7;af:A	68a,I;A	G,P;ag:A	I,J;A	P,G;Q	M,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn38010(SB);C 24a,E
B	m+0(FP),E
B	32(E),H;B	80a,I;A(I)(H*1),P;A	64a,G;K	P,G;d	af
A	l0+8(FP),J
A	68a,I;B	80a,Z;A	76a,R;A	72a,W;U	ad

TEXT ·Fn37975(SB),$0-24
D
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),G
B	32(E),E;F	96(J),H;B	G,(E)(H*1);F	40(J),H;A(H)(E*1),H;F	4(J),I;A(I)(E*1),I;F	104(J),M;f	I,H;F	8(J),P;C	H,H;B	H,(E)(M*1);A(P)(E*1),H;Aj	G,G;T	a0;A	H,M;U	a1;a0:A	H,M;f	I,H;C	H,H;k	G,H;AD	a1;F(I)(G*1),H;A	H,M;a1:F	92(J),G;A	M,(E)(G*1)
V

TEXT ·Fn37983(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	M,M;d	a0;B	32(E),H;U	a3;a0:Q	E,E;a1:
A E,r0+24(FP)
V
a2:AK	M;n	J;n	G;a3:A	J,I;O(I)(H*1),I;A	G,P;O(P)(H*1),P;K	P,I;T	a4;K	M,$1;T	a2;Q	E,E;U	a1;a4:f	P,I;A	I,E;U	a1

TEXT ·Fn37984(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	M,M;d	a0;B	32(E),H;U	a3;a0:Q	E,E;a1:
A E,r0+24(FP)
V
a2:AK	M;a3:F(M)(J*1),I;F-1(I),I;A	I,P;O(H)(P*1),P;O	CL,Z;K	P,Z;d	a4;K	M,$1;T	a2;Q	E,E;U	a1;a4:A	I,E;U	a1

TEXT ·Fn38020(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a3;A	J,G;r$16,G;A	G,H;AH$16,G;K	J,G;T	a0;L	J,J;AD	a1;a0:N Hp6(SB);U	a4;a1:
B	E,m+0(FP)
A	H,J;B E,(j);A J,8a;N ·gcasmH408(SB);C 16a,E;K	E,$-1;T	a2
B	m+0(FP),G
B	32(G),G;g	·_consts+728(SB),G;A$48,(G);A$-1,E
A E,r0+16(FP)
V
a2:AH$16,E
A E,r0+16(FP)
V
a3:B	144(E),G;B(G),E;z$16,E;AH$16,E
A E,r0+16(FP)
V
a4:U	a4

TEXT ·Fn3930(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	80(E),H;A	H,36a;F-16(H),I;A	I,44a;A	I,80(E);F	56(J),M;B(M)(G*1),M;S$-8,H;B	M,(G)(H*1);F	64(J),H;B(H)(G*1),H;A	I,I;B	H,(G)(I*1);F	16(J),H;A(H)(G*1),H;S$88,H;A(H)(G*1),G;A	G,40a;B E,(j);A J,8a;N ·Fn3941(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	36a,J;S$-8,J;A	40a,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3790(SB)
B	m+0(FP),E
K	40(E),$0;T	a0;A	44a,J;A	40a,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3790(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:Q	E,E
A E,r0+16(FP)
V
a1:A	36a,G;A	G,80(H);Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn3941(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a6;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);F	16(J),M;A(M)(I*1),M;F	80(M),P;A(P)(I*1),P;S$8,P;A(P)(I*1),P;L	P,P;d	a1;B	64(E),I;C	P,P;k	I,P;AC	a5;B	56(E),I;v$4,P;B(I)(P*1),Z;B	8(I)(P*1),H;B	Ty2(SB),I;k	Z,I;T	a4
A	J,l0+8(FP)
A	M,52a;B(H),G;w$-24;N	G;w$24
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),I
A	l0+8(FP),J
A	52a,M;a1:F	84(M),H;A(H)(I*1),H;A	J,G;A	H,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3782(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
V
a3:S$32,80(H)
V
a4:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn4135(SB),$104-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;d	a0;B	32(E),H;F	84(J),I;A(H)(I*1),J;A$152,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn3780(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a1;U	a2;a0:A$1,J;A$152,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn4329(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;a1:L	E,E;d	a3;A	E,92a;A	E,J
A	l0+8(FP),G
A$3081,M;A$3082,I;A$3083,P;A$1,Z;A$2,R;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;N ·gcasmFwdFn3931(SB);C 40a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;d	a4;B	H,E;A	92a,J;B E,(j);A J,8a;N ·gcasmFwdFn3933(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:Q	E,E
A E,r0+16(FP)
V
a3:Q	E,E
A E,r0+16(FP)
V
a4:A	92a,E
A E,r0+16(FP)
V

TEXT ·Fn4164(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	32(J),I;A(I)(H*1),P;F	28(P),Z;A(Z)(H*1),Z;L	Z,Z;d	a0
A	J,l0+8(FP)
A	I,52a;F	44(J),I;A(H)(I*1),J;A	Z,I;A(I)(H*1),G;A$8,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn3912(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),H;A	52a,I;A(I)(H*1),P
A	l0+8(FP),J
a0:F	44(P),I;O(H)(I*1),I;AQ$1,I;AN	a1;F	44(J),I;A(H)(I*1),J;F	4(P),I;A(I)(H*1),G;A$10,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn3912(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;a1:
V
a2:
V

TEXT ·Fn4205(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;A	G,I;O(H)(I*1),I;K	I,$33;d	a1;K	I,$47;T	a0;A	J,J;A$3132,(H)(J*1);F	1(G),E
A E,r0+24(FP)
V
a0:A	J,J;A$3130,(H)(J*1);A	G,E
A E,r0+24(FP)
V
a1:A	J,J;A$3133,(H)(J*1);F	1(G),E
A E,r0+24(FP)
V

TEXT ·Fn4228(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),H;F	128(J),I;O(H)(I*1),I;L	I,I;d	a0;F	32(J),I;A(H)(I*1),I;U	a1;a0:F	64(J),M;A(M)(H*1),M;F	68(J),P;A	M,(H)(P*1);F	32(J),M;A(H)(M*1),I;A	I,M;A	G,(H)(M*1);F	84(J),M;B(H)(M*1),M;F	8(I),P;B	M,(H)(P*1);a1:A	J,J;A$3157,(H)(J*1);F	40(I),J;A$2,(H)(J*1);A	G,E
A E,r0+24(FP)
V

TEXT ·Fn4353(SB),$48-8
D
B m+0(FP),E
B	32(E),G;g	·_consts+104(SB),G;A(G),J;B E,(j);A J,8a;N ·gcasmFwdFn3784(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;B	32(G),H;B	·_consts+104(SB),I;A	E,(H)(I*1);B	·_consts+112(SB),I;A(H)(I*1),J;B	G,E;A$1,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn4337(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a0;B	32(H),G;B	·_consts+112(SB),I;A	E,(G)(I*1);B	·_consts+120(SB),I;A(I)(G*1),J;L	J,J;d	a2;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn4330(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
V
a1:B	32(G),G;g	·_consts+120(SB),G;A	E,(G);a2:
V

TEXT ·Fn4472(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);L	G,G;d	a2;B	32(E),H;F	16(G),I;A(I)(H*1),I;L	I,I;d	a0;L	J,J;d	a2;A	J,G;O(G)(H*1),G;S	I,G;A	G,G;O(G)(H*1),E
A E,r0+16(FP)
V
a0:S$20,G;A(G)(H*1),G;AQ$1,G;AN	a1;A$2,E;U	a3;a1:AQ$2,G;AN	a2;A$4,E;U	a3;a2:A$1,E;a3:
A E,r0+16(FP)
V

TEXT ·Fn456(SB),$72-32
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
q	AL,(E);L	G,G;d	a3
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
B	32(E),H;F	36(G),P;A(P)(H*1),Z;L	Z,Z;AD	a0;B	·_consts+24(SB),R;A(R)(H*1),Z;A	Z,(H)(P*1);a0:
B	E,m+0(FP)
Q	G,G;A	Z,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·Fn15558(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;T	a1;A$-1,E;U	a4;a1:A	E,60a;A	E,J
A	l1+12(FP),G
A	l3+20(FP),M
A	l2+16(FP),I
B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn15685(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn15550(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a4;a2:Q	E,E
B E,r0+24(FP)
V
a3:A$-1,E;a4:C	E,E
B E,r0+24(FP)
V

TEXT ·Fn4631(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a5;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	56(J),M;A$0,(I)(M*1);F	28(J),M;A$0,(I)(M*1);F	20(J),M;A(M)(I*1),M;L	M,M;d	a1;F	24(J),P;B	64(E),Z;C	M,M;A(P)(I*1),J;k	Z,M;AC	a4;B	56(E),I;v$4,M;B(I)(M*1),P;B	8(I)(M*1),H;B	Ty2(SB),I;k	P,I;T	a3
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;d	a2;Q	E,E
A E,r0+16(FP)
V
a1:B	E,G;a2:S$32,80(G);Q	E,E
A E,r0+16(FP)
V
a3:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:AB	E,E;U	a5

TEXT ·Fn464(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),Z;A	Z,76a;S$-16,Z;A	Z,80(E);B	·_consts+32(SB),R;A(R)(H*1),R;A	J,W;A(W)(H*1),G;A	R,J;A$8805745,M;A$3,I;Q	P,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn11640(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;F	8(E),J;O(G)(J*1),J;K	J,$6;T	a0;A	E,J;A(J)(G*1),G;U	a1;a0:Q	G,G;a1:A	76a,J;A	J,80(H);A	G,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn465(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),Z;A	Z,76a;S$-16,Z;A	Z,80(E);B	·_consts+32(SB),R;A(R)(H*1),R;A	J,W;A(W)(H*1),G;A	R,J;A$8396244,M;A$8,I;Q	P,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;N ·gcasmFwdFn11640(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;F	8(E),J;O(G)(J*1),J;K	J,$6;T	a0;A	E,J;A(J)(G*1),G;U	a1;a0:Q	G,G;a1:A	76a,J;A	J,80(H);A	G,E
A E,r0+16(FP)
V
a2:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn471(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(H)(I*1),I;L	I,I;T	a1;F	16(J),I;A(I)(H*1),I;S$-8,I;A	I,I;A(H)(I*1),I;L	I,I;T	a0;B	·_consts+40(SB),I;A(I)(H*1),J;A$9019099,G;Q	M,M;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F	688(I),J;B(H)(J*1),J;F	8(G),I;A	G,G;z$1,J;B$-8543223759426509416,E;B	H,M;Au	J;z$28,H;C	H,H;A$4,(M)(I*1);B	H,(M)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn472(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(H)(I*1),I;L	I,I;T	a1;F	16(J),I;A(I)(H*1),I;S$-8,I;A	I,I;A(H)(I*1),I;L	I,I;T	a0;B	·_consts+40(SB),I;A(I)(H*1),J;A$9019099,G;Q	M,M;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F	696(I),J;B(H)(J*1),J;F	8(G),I;A	G,G;z$1,J;B$-8543223759426509416,E;B	H,M;Au	J;z$28,H;A$4,(M)(I*1);B	H,(M)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn4761(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;B	·_consts+128(SB),H;A(H)(G*1),H;L	H,H;d	a0;A$27819700,E;U	a2;a0:Q	E,E
A E,r0+16(FP)
V
a1:S$4,E;a2:A	H,I;A(G)(I*1),I;K	I,J;d	a3;A	E,H;A(G)(H*1),H;L	H,H;T	a1;Q	E,E
A E,r0+16(FP)
V
a3:A	H,E
A E,r0+16(FP)
V

TEXT ·Fn4826(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(H)(I*1),I;L	I,I;T	a1;F	16(J),I;A(I)(H*1),I;S$-16,I;A	I,I;A(I)(H*1),J;L	J,J;T	a0;Q	J,J;A$9058008,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:
A	G,l1+12(FP)
B E,(j);A J,8a;N ·gcasmFwdFn36532(SB)
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),E
A	l1+12(FP),G
S$8,G;A$3,(E)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn4827(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(H)(I*1),I;L	I,I;T	a1;F	16(J),I;A(I)(H*1),I;S$-16,I;A	I,I;A(I)(H*1),J;L	J,J;T	a0;Q	J,J;A$9058008,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:
A	G,l1+12(FP)
B E,(j);A J,8a;N ·gcasmFwdFn36476(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),G
A	l1+12(FP),H
S$8,H;L	E,E;A$3,E;A$2,J;s	J,E;A	E,(G)(H*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn4857(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(I)(H*1),I;L	I,I;T	a1;F	16(J),I;A(H)(I*1),I;F-16(I),P;A	P,P;A(H)(P*1),P;L	P,P;T	a0;Q	J,J;A$9058008,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F-12(I),E;A	E,E;O(H)(E*1),E;S$8,G;L	E,E;A$2,E;A$3,J;s	J,E;A	E,(H)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn4876(SB),$96-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B l3+24(FP),I
B	32(E),H;A	J,P;A(P)(H*1),J;Aj	I,I;AW	a0;Q	I,I;U	a1;a0:k	I,$2592001;AZ	a1
A	G,l1+12(FP)
B	I,l3+24(FP)
A	J,80a;A	80(E),M;A	M,76a;F-16(M),I;A	I,80(E);F-8(M),I;A	I,84a;B$0,(H)(I*1);S$-8,M;Q	J,J;A$1000000000,G;B E,(j);A J,8a;B G,16a;A M,24a;N ·gcasmFwdFn37745(SB);C 32a,E
B	m+0(FP),H
B	32(H),I;A	84a,P;B(I)(P*1),P;z$1,P;B$-8543223759426509416,E;B	H,G;Au	P;z$28,H
B	l3+24(FP),P
g	P,H;A	76a,P;A	P,80(G);B	G,E
A	l1+12(FP),G
A	80a,J;B	I,M;B	H,I;B	M,H;a1:F	16(G),P;A(P)(H*1),M;S$20,G;B E,(j);A J,8a;A G,12a;A M,16a;B I,24a;N ·gcasmFwdFn36563(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a2;Q	E,E
A E,r0+32(FP)
V
a2:K	E,$1;A$0,E;A$-1,G;Af	G,E
A E,r0+32(FP)
V

TEXT ·Fn491(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A(H)(G*1),H;L	H,H;d	a0;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
a0:F	4(J),H;A(H)(G*1),H;L	H,H;d	a1;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G
A	l0+8(FP),J
a1:F	16(J),H;A(H)(G*1),H;L	H,H;d	a2;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn18735(SB)
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),G
A	l0+8(FP),J
a2:F	20(J),H;A(H)(G*1),J;L	J,J;d	a3;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB);a3:
V
a4:
V

TEXT ·Fn4919(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	24(J),I;A	I,52a;A(I)(H*1),G;F	16(J),I;A(I)(H*1),H;At	H;r$30,H;t$1,H;f	H,G;AH$4,G;S$24736,G;A$1,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11470(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a3;A	E,48a;F	24688(E),J;A	J,44a;B	H,E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;B	·_consts+136(SB),H;A	48a,J;S	J,H;A$0,(G)(H*1);A	52a,H;A(H)(G*1),H;L	H,H;d	a4
A	l0+8(FP),I
F	19(I),M;O(M)(G*1),M;AQ$1,M;AN	a0;F	216(I),M;A(M)(G*1),M;L	M,M;T	a1;a0:F	32(I),M;U	a2;a1:B	·_consts(SB),P;A(P)(G*1),P;S	M,P;A	P,P;A(P)(G*1),M;a2:A	M,M;A(M)(G*1),M;A	H,P;AH$4,H;A	I,I;O(I)(G*1),I;F	24720(J),Z;S	M,H;K	I,$1;T	ab;A	P,I;t$3,P;L	P,P;T	a9;U	a5;a3:Q	E,E
A E,r0+16(FP)
V
a4:B	·_consts+144(SB),H;S	J,H;A$27984288,(G)(H*1);A	44a,E
A E,r0+16(FP)
V
a5:AK	I;t$268435455,I;K	I,$3;AN	a7;U	a4;a6:S$64,Z;A	I,M;a7:F	8(M),I;B(I)(G*1),I;F	8(Z),P;B	I,(G)(P*1);A	M,I;B(I)(G*1),I;A	Z,P;B	I,(G)(P*1);F	24(M),I;A	I,I;B(I)(G*1),I;F	24(Z),P;A	P,P;B	I,(G)(P*1);F	16(M),I;A	I,I;B(I)(G*1),I;F	16(Z),P;A	P,P;B	I,(G)(P*1);F	40(M),I;A	I,I;B(I)(G*1),I;F	40(Z),P;A	P,P;B	I,(G)(P*1);F	32(M),I;A	I,I;B(I)(G*1),I;F	32(Z),P;A	P,P;B	I,(G)(P*1);F	48(M),I;A	I,I;B(I)(G*1),I;F	48(Z),P;A	P,P;B	I,(G)(P*1);F	56(M),I;A	I,I;B(I)(G*1),I;F	56(Z),P;A	P,P;B	I,(G)(P*1);F	64(M),I;K	I,H;T	a6;U	a4;a8:AK	P;a9:F	8(M),R;B(R)(G*1),R;F	8(Z),W;B	R,(G)(W*1);A	M,R;B(R)(G*1),R;A	Z,W;B	R,(G)(W*1);S$16,Z;S$16,M;K	P,$1;T	a8;U	a5;aa:S$16,Z;A	I,M;ab:F	4(M),I;A	I,I;A(I)(G*1),I;A	M,P;A(P)(G*1),P;F	8(M),R;A	R,R;A(R)(G*1),R;F	8(Z),W;A	W,W;A	R,(G)(W*1);F	4(Z),W;A	W,W;A	I,(G)(W*1);A	Z,I;A	P,(G)(I*1);L$65280,R;d	ac;A	P,I;n(G)(I*1);ac:F	12(M),I;A	I,I;A(I)(G*1),I;F	12(Z),P;A	P,P;A	I,(G)(P*1);F	16(M),I;K	I,H;T	aa;U	a4

TEXT ·Fn5088(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;A	M,60a;F-16(M),I;A	I,80(E);F	28(J),P;A(H)(P*1),J;A	I,P;F-8(M),Z;A	Z,(H)(P*1);A$8805266,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a2;K	E,$-1;d	a0;B	32(H),E;A	60a,G;F-8(G),J;B(E)(J*1),J;B	·_consts+152(SB),I;B	J,(E)(I*1)
A	l1+12(FP),J
S$8,J;A$3,(E)(J*1);U	a1;a0:A	60a,G;a1:A	G,80(H)
V
a2:
V

TEXT ·Fn5106(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),I;A	J,M;A(M)(I*1),M;L	M,M;d	a1;F	4(M),P;A(P)(I*1),P;S$48,P;g	P,I;C(I),I;B	64(E),P;k	P,I;AC	a6;B	56(E),P;v$4,I;B(P)(I*1),Z;B	8(P)(I*1),H;B	Ty4(SB),I;k	Z,I;T	a5;B(H),I;A	M,J;A$1,G;w$-24;N	I;w$24
B	m+0(FP),I
K	40(I),$0;T	a3;L	E,E;T	a0;B	32(I),G;B	I,E
A	l0+8(FP),J
B	G,I;U	a1;a0:B	I,E;Q	J,J;A$2,G;A$8490892,M;A	J,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),I
A	l0+8(FP),J
a1:F	4(J),G;A(G)(I*1),G;L	G,G;d	a2;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a3
A	l0+8(FP),J
a2:B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a4;a3:
V
a4:
V
a5:B	Z,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);AB	E,E

TEXT ·Fn5282(SB),$40-12
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:
B	E,m+0(FP)
B	32(E),I;F-32(P),M;A	M,80(E);B	·_consts+160(SB),M;O(I)(M*1),M;K	M,$1;T	a1
A	J,l0+8(FP)
B E,(j);N ·gcasmFwdFn5288(SB)
B	m+0(FP),E
K	40(E),$0;T	a4;B	32(E),I
A	l0+8(FP),J
a1:g	·_consts+168(SB),I;A(I),I;L	I,I;d	a2;B	64(E),M;C	I,I;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty6(SB),I;k	P,I;T	a5;B(H),G;w$-8;N	G;w$8
B	m+0(FP),G
K	40(G),$0;T	a4;U	a3;a2:B	E,G;a3:S$32,80(G)
V
a4:
V
a5:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn5486(SB),$72-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	4(J),I;A(I)(H*1),I;A	I,60a;A	I,M;A(M)(H*1),M;S$-8,M;A	M,M;A(M)(H*1),M;S$4,M;A(M)(H*1),M;L	G,G;d	a0
A	J,l0+8(FP)
A	M,56a;F	16(I),M;A(M)(H*1),J;S$20,I;A(I)(H*1),G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn36689(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),H
A	l0+8(FP),J
A	56a,M;a0:F	36(M),I;A(I)(H*1),I;F	104(J),M;A(M)(H*1),M;S$8,M;B(H)(M*1),G;A	I,J;B E,(j);A J,8a;B G,16a;N ·gcasmFwdFn13312(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a1;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	60a,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;Q	E,E
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn5497(SB),$96-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	4(G),I;A(H)(I*1),I;A(I)(H*1),H;A	J,G;A	H,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn36649(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),W;L	E,E;T	a0;A$7,Y;U	a1;a0:F	28(E),Y;A(W)(Y*1),Y;a1:A	Y,80a;K	Y,$1;d	a6;L	E,E;T	a2;A$7,c;U	a3;a2:F	28(E),c;A(W)(c*1),c;L	E,E;a3:A	E,84a;d	a4;F	132(E),X;U	a8;a4:Q	G,G;U	a7;a5:Q	E,E
A E,r0+16(FP)
V
a6:A	E,J;B	H,E;B E,(j);A J,8a;N ·gcasmFwdFn36628(SB)
B	m+0(FP),G
K	40(G),$0;T	a5;A	80a,G;K	G,$1;AS	CL;O	CL,E
A E,r0+16(FP)
V
a7:B	H,E
A	l1+12(FP),J
A	c,M;A	G,I;Q	P,P;A$9124182,Z;A$646,R;A	P,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;N ·gcasmFwdFn5482(SB)
B	m+0(FP),E
K	40(E),$0;T	a5;A	84a,E
B	m+0(FP),H
U	a6;a8:A	X,X;A(X)(W*1),X;L	X,X;d	a9;F	4(X),G;g	W,G;AJ(G),G;K	G,$67;T	a8;F	5(X),G;U	a7;a9:Q	G,G;U	a7

TEXT ·Fn5702(SB),$0-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);K	G,$5;AC	a0;A$-1,G;U	a5;a0:C	G,G;A$1,H;AH	G,H;L$46,H;T	a1;A$-1,G;U	a5;a1:B	32(E),G;F	4(J),H;A(H)(G*1),H;L	H,H;T	a2;A$-1,J;U	a3;a2:F	672(H),J;A(J)(G*1),J;K	J,$-1;T	a3;S$332,H;A(H)(G*1),J;a3:L	M,M;d	a4;K	J,$-1;d	a4;A	M,H;A	J,(G)(H*1);a4:K	J,$-1;A$0,G;A$-1,H;Af	H,G;a5:A	G,E
A E,r0+24(FP)
V

TEXT ·Fn5770(SB),$80-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),P;A(H)(P*1),P;L	P,P;T	a1;F	16(J),P;A(P)(H*1),P;F	20(P),Z;A(H)(Z*1),Z;A(Z)(H*1),Z;f	Z,P;A	P,P;A(P)(H*1),P;L	P,P;T	a0;B	·_consts+176(SB),P;A(P)(H*1),J;Q	G,G;A$8520894,M;Q	I,I;B E,(j);A J,8a;B G,16a;A M,24a;A I,28a;N ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F	268(P),E;l(H)(E*1),G;AF$16,G;AR	G,(H)(E*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn582(SB),$104-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
A	80(E),H;A	H,88a;S$-4096,H;A	H,92a;A	H,80(E);A	M,I;Q	P,P;A	P,Z;A	P,R;A	P,W;A	H,M;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;A Z,28a;A R,32a;A W,36a;N ·gcasmFwdFn493(SB);C 40a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;T	a0;Q	E,E;U	a3;a0:B	H,E;A	92a,J
A	l3+20(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn17250(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;T	a3;B	H,E;B E,(j);N ·gcasmFwdFn492(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:B	G,H;Q	E,E;a3:A	88a,G;A	G,80(H)
A E,r0+24(FP)
V

TEXT ·Fn5905(SB),$48-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	216(J),I;A(H)(I*1),I;L	I,I;d	a0;A$-1,E;U	a3;a0:F	269(J),I;O(H)(I*1),I;AQ$0,I;AN	a1;A$-1,E;U	a3;a1:
B	E,m+0(FP)
A	J,I;A(H)(I*1),G;A$27992512,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13309(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a4;L	E,E;d	a2;A$-1,E;U	a3;a2:B	32(H),G;B	·_consts+184(SB),H;B$0,(G)(H*1);B	·_consts+192(SB),H;A$0,(G)(H*1);Q	E,E;a3:
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn597(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);A J,8a;N ·gcasmFwdFn18079(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;A	E,40a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;A	E,44a;F	28(E),J;t$-8,J
B	m+0(FP),E
B E,(j);A J,8a;N ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;B	32(G),H;F	16(E),I;A	44a,M;A	M,(H)(I*1);F	8(E),I;B$0,(H)(I*1);A	E,I;B$94489280513,P;B	P,(H)(I*1);L	M,M;d	a1;F	20(E),I;A	40a,P;A	P,J;U	a3;a0:
V
a1:F(E)(M*1),I;F	20(I),I;A	I,I;u$0,(H)(I*1)
A	l1+12(FP),J
A	E,H;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11570(SB)
B	m+0(FP),H
K	40(H),$0;T	a0
V
a2:n	I;a3:A	P,Z;O(H)(Z*1),Z;B	·_consts+48(SB),R;S	R,Z;O(H)(Z*1),Z;A	I,R;u	R9B,(H)(R*1);n	P;F(M)(J*1),Z;K	P,Z;AZ	a2;U	a1

TEXT ·Fn599(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);A J,8a;N ·gcasmFwdFn37997(SB);C 16a,E;A	E,44a;F	28(E),J;t$-8,J
B	m+0(FP),E
B E,(j);A J,8a;N ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a0;B	32(G),H;F	16(E),I;A	44a,M;A	M,(H)(I*1);F	8(E),I;B$0,(H)(I*1);A	E,I;B$94489280513,P;B	P,(H)(I*1);L	M,M;d	a1;F	20(E),I
A	l0+8(FP),J
A	J,P;U	a3;a0:
V
a1:F(E)(M*1),I;F	20(I),I;A	I,I;u$0,(H)(I*1)
A	l1+12(FP),J
A	E,H;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11570(SB)
B	m+0(FP),H
K	40(H),$0;T	a0
V
a2:n	I;A	Z,J;a3:A	J,Z;O(H)(Z*1),Z;B	·_consts+48(SB),R;S	R,Z;O(H)(Z*1),Z;A	I,R;u	R9B,(H)(R*1);F	1(J),Z;F(P)(M*1),R;K	Z,R;AZ	a2;U	a1

TEXT ·Fn6259(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	24(J),P;O(H)(P*1),P;K	P,$8;T	a0;F	16(J),P;A(P)(H*1),P;S$-8,P;A	P,P;A(P)(H*1),M;L	M,M;d	a0;Q	I,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn6470(SB)
B	m+0(FP),H
K	40(H),$0;T	a1
V
a0:B	·_consts+200(SB),I;A(I)(H*1),J;A$8421528,G;Q	M,M;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
V
a2:B	32(H),E
A	l1+12(FP),G
S$8,G;A$2,(E)(G*1)
V

TEXT ·Fn6260(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	24(J),P;O(H)(P*1),P;K	P,$8;T	a0;F	16(J),P;A(P)(H*1),P;S$-8,P;A	P,P;A(P)(H*1),M;L	M,M;d	a0;Q	I,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn6471(SB)
B	m+0(FP),H
K	40(H),$0;T	a1
V
a0:B	·_consts+200(SB),I;A(I)(H*1),J;A$8421528,G;Q	M,M;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
V
a2:B	32(H),E
A	l1+12(FP),G
S$8,G;A$2,(E)(G*1)
V

TEXT ·Fn6276(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	24(J),I;O(H)(I*1),I;K	I,$8;T	a0;F	16(J),I;A(I)(H*1),I;S$-8,I;A	I,I;A(I)(H*1),M;L	M,M;d	a0;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn6472(SB)
B	m+0(FP),H
K	40(H),$0;T	a1
V
a0:B	·_consts+200(SB),I;A(I)(H*1),J;A$8421528,G;Q	M,M;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
V
a2:B	32(H),E
A	l1+12(FP),G
S$8,G;A$2,(E)(G*1)
V

TEXT ·Fn6277(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	24(J),I;O(H)(I*1),I;K	I,$8;T	a0;F	16(J),I;A(I)(H*1),I;S$-8,I;A	I,I;A(I)(H*1),M;L	M,M;d	a0;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn6473(SB)
B	m+0(FP),H
K	40(H),$0;T	a1
V
a0:B	·_consts+200(SB),I;A(I)(H*1),J;A$8421528,G;Q	M,M;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:
V
a2:B	32(H),E
A	l1+12(FP),G
S$8,G;A$2,(E)(G*1)
V

TEXT ·Fn6605(SB),$64-24
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
q	AL,(E);B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13251(SB);C 24a,E;L	E,E;d	a3
B	m+0(FP),G
B	32(G),H;F	8(E),I;O(I)(H*1),I;K	I,$6;T	a0;A	E,E;A(H)(E*1),E;F	4(E),G;O(G)(H*1),G;AQ$6,G;AZ	a1;A	E,G;n(H)(G*1);U	a1;a0:A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13655(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H;a1:
A	l3+20(FP),G
A	G,G;A	E,(H)(G*1);U	a3;a2:
V
a3:
V

TEXT ·Fn672(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
F	104(J),H;g	32(E),H;l(H),H;n	H;K	H,$65535;A$65535,I;Ay	I,H;A	H,44a;AH$3,H;S$56,H;L	G,G;s	G,J;A	J,G;A	H,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn664(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a1;L	E,E;d	a0;B	32(H),G;F	49(E),H;u$0,(G)(H*1);F	50(E),H;A	44a,J;AR	J,(G)(H*1);F	24(E),H;B$0,(G)(H*1);a0:
A E,r0+16(FP)
V
a1:Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn685(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	G,I;O(H)(I*1),I;L	I,I;d	a0;n	G;A	J,E;U	a3;a0:A	J,E;a1:A	J,G;u$0,(H)(G*1);f	E,J;A	J,E
A E,r0+16(FP)
V
a2:n	G;a3:A	J,M;u	SIB,(H)(M*1);n	J;A	G,I;O(H)(I*1),I;L	I,I;T	a2;U	a1

TEXT ·Fn747(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(H)(I*1),I;L	I,I;T	a1;F	16(J),I;A(I)(H*1),I;F-72(I),P;A	P,P;O(H)(P*1),P;L	P,P;T	a0;Q	J,J;A$9048417,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F-68(I),E;A	E,E;A(H)(E*1),E;S$40,E;B(H)(E*1),E;F	8(G),J;A$4,(H)(J*1);A	G,G;B	E,(H)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn7506(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
B	32(E),H;A	80(E),Z;A	Z,76a;F-16(Z),R;A	R,80(E);A	R,W;A	G,(H)(W*1);F	4(G),W;A(H)(W*1),W;S$-8,Z;L$64,W;A$262,W;A$6,Y;s	Y,W;A	W,(H)(Z*1);A	R,G;Q	I,I;A	I,P;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn7516(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a0;Q	E,E
A E,r0+24(FP)
V
a0:A	76a,G;A	G,80(H);K	E,$28089064;A$28089048,G;Af	G,E
A E,r0+24(FP)
V

TEXT ·Fn753(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(H)(I*1),I;L	I,I;T	a1;F	16(J),I;A(I)(H*1),I;F-72(I),P;A	P,P;O(H)(P*1),P;L	P,P;T	a0;Q	J,J;A$9048417,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F-68(I),E;A	E,E;A(H)(E*1),E;S$104,E;g	H,E;C(E),E;F	8(G),J;A$4,(H)(J*1);A	G,G;B	E,(H)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn7586(SB),$40-8
D
B m+0(FP),E
B	32(E),G;B	·_consts+208(SB),H;A$0,(G)(H*1);B	·_consts+216(SB),H;A$0,(G)(H*1);B	·_consts+224(SB),H;A$0,(G)(H*1);B	·_consts+232(SB),H;A(G)(H*1),J;L	J,J;d	a0
B	E,m+0(FP)
B E,(j);A J,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G;g	·_consts+232(SB),G;A(G),J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;T	a1;B	32(G),E;g	·_consts+232(SB),E;A$0,(E);a0:
V
a1:
V

TEXT ·Fn7624(SB),$64-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);B E,(j);N ·gcasmFwdFn11434(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a2;A	E,44a;B	32(G),H
A	l0+8(FP),I
A	I,I;A(H)(I*1),M;B(H)(M*1),J;A	E,M;B	J,(H)(M*1);A	E,(H)(I*1);L	J,J;T	a0;z$32,J;U	a1;a0:B	M,48a;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn11471(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),H;B	48a,I;A	E,(H)(I*1);A	44a,I;F	4(I),M;A(H)(M*1),J;A	I,E;a1:L	J,J;d	a4;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn11471(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:B	32(G),G;A	44a,H;S$4,H;A	E,(G)(H*1);a4:
V

TEXT ·Fn7641(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A(H)(G*1),J;A	J,36a;F	4(J),H;A(H)(G*1),H;L	H,H;d	a0;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),G;A	36a,J;a0:A	J,H;A(G)(H*1),H;L	H,H;d	a1;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),G;A	36a,J;a1:F	8(J),H;A(G)(H*1),H;K	H,$1;T	a2;F	12(J),H;A(H)(G*1),G;L	G,G;d	a2;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;A	36a,J;a2:B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;T	a3
V
a3:
V

TEXT ·Fn7655(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A(H)(G*1),J;A	J,36a;F	4(J),H;A(H)(G*1),H;L	H,H;d	a0;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	36a,J;a0:A	J,H;A(H)(G*1),H;L	H,H;d	a1;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	36a,J;a1:F	8(J),H;A(G)(H*1),H;K	H,$1;T	a2;F	12(J),H;A(H)(G*1),G;L	G,G;d	a2;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,J;a2:B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
V

TEXT ·Fn7680(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;A	J,H;A(H)(G*1),J;A	J,32a;A	J,H;A(H)(G*1),H;L	H,H;d	a0;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	32a,J;a0:F	4(J),H;A(H)(G*1),H;L	H,H;d	a1;A	H,J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	32a,J;a1:F	24(J),H;A(H)(G*1),G;L	G,G;d	a2;A	H,36a;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),G;A	36a,H;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	32a,J;a2:B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
V
a3:
V

TEXT ·Fn7878(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a7;a0:B	32(E),I;F-32(P),M;A	M,80(E);B	·_consts+240(SB),M;A(M)(I*1),M;L	M,M;T	a1;B	E,G;U	a3;a1:S$20,M;A	M,M;A(M)(I*1),I;L	I,I;T	a2;B	E,G;U	a3;a2:B	64(E),M;C	I,I;k	M,I;AC	a6;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty14(SB),J;k	P,J;T	a5
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;T	a4;a3:S$32,80(G);Q	E,E
A E,r0+16(FP)
V
a4:Q	E,E
A E,r0+16(FP)
V
a5:B	P,E;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:AB	E,E;U	a7

TEXT ·Fn8016(SB),$88-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
A	80(E),M;A	M,76a;F-16(M),H;A	H,80(E);F-8(M),H;S$-4,M;A	G,J;A	H,G;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn8017(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a1;K	E,$-1;T	a0;A$1,G;U	a3;a0:B	32(H),I;A	76a,P;F-4(P),Z;A(I)(Z*1),G;S$-8,P;A(I)(P*1),M
A	l0+8(FP),J
S$20,J;B	H,E;B E,(j);A J,8a;B G,16a;A M,24a;N ·Fn36965(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:L	E,E;AY	CL;O	CL,G;a3:A	76a,J;A	J,80(H);A	G,E
A E,r0+16(FP)
V

TEXT ·Fn8048(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;A	M,60a;F-16(M),I;A	I,80(E);F	28(J),P;A(P)(H*1),J;A	I,P;F-4(M),Z;A	Z,(H)(P*1);A$8391991,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;K	E,$-1;d	a1;B	32(H),I
A	l0+8(FP),P
S$16,P;A(P)(I*1),G;A	60a,P;S$-4,P;A(P)(I*1),M;B	H,E;Q	J,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn8049(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:A	60a,E;A	E,80(H)
V

TEXT ·Fn8112(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(I)(H*1),I;L	I,I;T	a1;F	16(J),I;A(H)(I*1),I;F-4128(I),P;A	P,P;A(H)(P*1),P;L	P,P;T	a0;Q	J,J;A$9022530,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F-4120(I),E;A	E,E;B(H)(E*1),E;F	8(G),J;A$4,(H)(J*1);A	G,G;B	E,(H)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn8113(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(I)(H*1),I;L	I,I;T	a1;F	16(J),I;A(H)(I*1),I;F-4128(I),P;A	P,P;A(H)(P*1),P;L	P,P;T	a0;Q	J,J;A$9022530,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:A	I,E;n(H)(E*1);F	8(G),E;A$776,(H)(E*1);A	G,E;A	I,(H)(E*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn8131(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;A	M,60a;F-16(M),I;A	I,80(E);F	28(J),P;A(P)(H*1),J;A	I,P;F-4(M),Z;A	Z,(H)(P*1);A$9240643,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;K	E,$-1;d	a1;B	32(H),I
A	l0+8(FP),M
S$16,M;A(M)(I*1),J;A	60a,M;S$-4,M;A(M)(I*1),G;S$-4168,J;B	H,E;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn8132(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:A	60a,E;A	E,80(H)
V

TEXT ·Fn8272(SB),$72-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),M;A	M,60a;F-16(M),I;A	I,80(E);F	28(J),P;A(P)(H*1),J;A	I,P;F-4(M),Z;A	Z,(H)(P*1);A$8391991,G;A	I,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;K	E,$-1;d	a1;B	32(H),I
A	l0+8(FP),M
S$16,M;A(M)(I*1),J;A	60a,M;S$-4,M;A(M)(I*1),G;S$-32,J;B	H,E;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn8273(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:A	60a,E;A	E,80(H)
V

TEXT ·Fn8275(SB),$64-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
q	AL,(E);L	M,M;d	a0;Q	J,J;A$8989971,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a1;Q	E,E
A E,r0+24(FP)
V
a0:
A	G,l1+12(FP)
B E,(j);N ·gcasmFwdFn11443(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a1;A	E,52a;A	E,J;B	G,E;B E,(j);A J,8a;N ·gcasmFwdFn13459(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+24(FP)
V
a2:B	32(G),G
A	l1+12(FP),H
A	H,H;A(G)(H*1),H;A	H,J;n(G)(J*1);A	52a,E;F	64(E),J;A$23407120,(G)(J*1);F	56(E),J;A$776,(G)(J*1);F	48(E),J;A	H,(G)(J*1)
A E,r0+24(FP)
V

TEXT ·Fn8291(SB),$88-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
B	32(E),H;F	4(J),Z;A(Z)(H*1),J;F	16(J),Z;A(Z)(H*1),H;S$20,J;A	M,I;Q	P,P;A	G,M;A	H,G;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn11836(SB);C 32a,E
B	m+0(FP),H
K	40(H),$0;T	a0;A	E,76a
A	l3+20(FP),J
A	E,G
A	l4+24(FP),M
B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13286(SB);C 24a,E
B	m+0(FP),E
K	40(E),$0;T	a0;B	32(E),G;A	76a,J;F	4(J),H;O(G)(H*1),H;AQ$6,H;AZ	a1;A	J,H;A(H)(G*1),I;F-1(I),M;A	M,(G)(H*1);K	I,$1;T	a1;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a1;a0:
V
a1:
V

TEXT ·Fn8394(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(I)(H*1),I;L	I,I;T	a1;F	16(J),I;A(H)(I*1),I;F-56(I),P;A	P,P;A(H)(P*1),P;K	P,$-1;T	a0;Q	J,J;A$9057933,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F-24(I),E;A	E,E;A(H)(E*1),E;F	8(G),J;A$4,(H)(J*1);A	G,G;B	E,(H)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn8396(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(I)(H*1),I;L	I,I;T	a1;F	16(J),I;A(H)(I*1),I;F-56(I),P;A	P,P;A(H)(P*1),P;K	P,$-1;T	a0;Q	J,J;A$9057933,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F-48(I),E;A	E,E;B(H)(E*1),E;F	8(G),J;A$4,(H)(J*1);A	G,G;B	E,(H)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn8398(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(I)(H*1),I;L	I,I;T	a1;F	16(J),I;A(H)(I*1),I;F-56(I),P;A	P,P;A(H)(P*1),P;K	P,$-1;T	a0;Q	J,J;A$9057933,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F-40(I),E;A	E,E;B(H)(E*1),E;F	8(G),J;A$4,(H)(J*1);A	G,G;B	E,(H)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn8409(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(I)(H*1),I;L	I,I;T	a1;F	16(J),I;A(H)(I*1),I;F-56(I),P;A	P,P;A(H)(P*1),P;K	P,$-1;T	a0;Q	J,J;A$9057933,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F-64(I),E;A	E,E;B(H)(E*1),E;F	8(G),J;A$4,(H)(J*1);A	G,G;B	E,(H)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn8413(SB),$56-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(I)(H*1),I;L	I,I;T	a1;F	16(J),I;A(H)(I*1),I;F-56(I),P;A	P,P;A(H)(P*1),P;K	P,$-1;T	a0;Q	J,J;A$9057933,G;A	J,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:F-48(I),E;A	E,E;B(H)(E*1),E;S$8,G;Aj$65536,E;A$3,E;A$2,J;Af	J,E;A	E,(H)(G*1)
V
a1:B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn8460(SB),$80-20
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;F	24(J),H;A	H,60a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;At	G;r$30,G;t$1,G;f	G,H;AH$4,H;F	176(H),J;B E,(j);A J,8a;N ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),G
K	40(G),$0;T	a3;A	E,56a;B	32(G),H;B	H,64a;A	E,J;A$128,M;B	G,E;Q	G,G;B E,(j);A J,8a;A G,12a;A M,16a;N Hp1(SB);A	56a,J;F	72(J),H;B	64a,I;A$-1,(I)(H*1);f$-128,J;A	J,52a
B	m+0(FP),E
A	l0+8(FP),G
B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;A	56a,H;F	152(H),J;A$0,(G)(J*1);A	60a,J;A(J)(G*1),J;L	J,J;d	a4
A	l0+8(FP),I
F	19(I),M;O(M)(G*1),M;AQ$1,M;AN	a0;F	216(I),M;A(M)(G*1),M;L	M,M;T	a1;a0:F	32(I),M;U	a2;a1:B	·_consts(SB),P;A(P)(G*1),P;S	M,P;A	P,P;A(P)(G*1),M;a2:A	M,M;A(M)(G*1),M;A	J,P;AH$4,J;A	I,I;O(I)(G*1),I;S$160,H;S	M,J;K	I,$1;T	ab;A	P,I;t$3,P;L	P,P;T	a9;U	a5;a3:Q	E,E
A E,r0+16(FP)
V
a4:A	52a,E
A E,r0+16(FP)
V
a5:AK	I;t$268435455,I;K	I,$3;AN	a7;U	a4;a6:S$64,H;A	I,M;a7:F	8(M),I;B(I)(G*1),I;F	8(H),P;B	I,(G)(P*1);A	M,I;B(I)(G*1),I;A	H,P;B	I,(G)(P*1);F	24(M),I;A	I,I;B(I)(G*1),I;F	24(H),P;A	P,P;B	I,(G)(P*1);F	16(M),I;A	I,I;B(I)(G*1),I;F	16(H),P;A	P,P;B	I,(G)(P*1);F	40(M),I;A	I,I;B(I)(G*1),I;F	40(H),P;A	P,P;B	I,(G)(P*1);F	32(M),I;A	I,I;B(I)(G*1),I;F	32(H),P;A	P,P;B	I,(G)(P*1);F	48(M),I;A	I,I;B(I)(G*1),I;F	48(H),P;A	P,P;B	I,(G)(P*1);F	56(M),I;A	I,I;B(I)(G*1),I;F	56(H),P;A	P,P;B	I,(G)(P*1);F	64(M),I;K	I,J;T	a6;U	a4;a8:AK	P;a9:F	8(M),Z;B(Z)(G*1),Z;F	8(H),R;B	Z,(G)(R*1);A	M,Z;B(Z)(G*1),Z;A	H,R;B	Z,(G)(R*1);S$16,H;S$16,M;K	P,$1;T	a8;U	a5;aa:S$16,H;A	I,M;ab:F	4(M),I;A	I,I;A(I)(G*1),I;A	M,P;A(P)(G*1),P;F	8(M),Z;A	Z,Z;A(Z)(G*1),Z;F	8(H),R;A	R,R;A	Z,(G)(R*1);F	4(H),R;A	R,R;A	I,(G)(R*1);A	H,I;A	P,(G)(I*1);L$65280,Z;d	ac;A	P,I;n(G)(I*1);ac:F	12(M),I;A	I,I;A(I)(G*1),I;F	12(H),P;A	P,P;A	I,(G)(P*1);F	16(M),I;K	I,J;T	aa;U	a4

TEXT ·Fn8464(SB),$32-20
D
B m+0(FP),E
C l0+8(FP),J
A	80(E),I;A	96(E),M;A	I,P;f	M,I;K	I,$65536;AD	a0;N Hp6(SB);U	a4;a0:B	32(E),I;F-32(P),M;A	M,80(E);F	48(J),M;A(M)(I*1),M;F-88(M),P;A	P,P;S$-84,M;A	M,M;A(M)(I*1),M;F(M)(M*4),M;AH$3,M;S(I)(P*1),M;A	M,M;A(M)(I*1),J;F	64(J),M;A(M)(I*1),M;S$8,M;g	M,I;C(I),I;B	64(E),M;k	M,I;AC	a3;B	56(E),M;v$4,I;B(M)(I*1),P;B	8(M)(I*1),H;B	Ty2(SB),I;k	P,I;T	a2
B	E,m+0(FP)
B(H),G;N	G
B	m+0(FP),G
K	40(G),$0;d	a1;Q	E,E
A E,r0+16(FP)
V
a1:S$32,80(G)
A E,r0+16(FP)
V
a2:B	P,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a3:N	Tbnd(SB);a4:AB	E,E;U	a4

TEXT ·Fn849(SB),$56-20
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),G;B	·_consts+56(SB),H;A(G)(H*1),J;L	J,J;d	a4
B	E,m+0(FP)
B E,(j);A J,8a;N ·gcasmFwdFn14995(SB);C 16a,E
B	m+0(FP),E
K	40(E),$0;T	a1;B	32(E),G;B	·_consts+56(SB),H;A(G)(H*1),J;L	J,J;d	a3;F	68(J),H;A(H)(G*1),G;L	G,G;d	a0;A	J,44a;A	G,J;B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),E
K	40(E),$0;T	a1;A	44a,J;a0:B E,(j);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;d	a2;a1:Q	E,E
A E,r0+16(FP)
V
a2:B	32(G),G;a3:B	·_consts+56(SB),H;A$0,(G)(H*1);a4:g	·_consts+64(SB),G;u$0,(G);Q	E,E
A E,r0+16(FP)
V

TEXT ·Fn8680(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
B	32(E),H;L	G,G;T	a0;Q	G,G;U	a7;a0:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
A	Z,l5+28(FP)
F	16(G),P;A	P,60a;A(P)(H*1),H;K	H,$4;T	a1;F	20(G),J;A$4,G;A$8879606,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),H
B	32(H),P;L	E,E;d	a6;A	60a,Z;A(Z)(P*1),P;B	H,E
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A	P,H;A	60a,P;a1:K	H,$3;T	a2;F	20(G),J;A$3,G;A$8578816,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),H
B	32(H),P;L	E,E;d	a5;A	60a,Z;A(Z)(P*1),P;B	H,E
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A	P,H;a2:K	H,$2;T	a3;F	20(G),J;A$2,G;A$8746113,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E;L	E,E;d	a4
B	m+0(FP),E
A	l1+12(FP),G
a3:F	20(G),J;B E,(j);A J,8a;N ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;L	E,E;AY	SIB;O	SIB,I;B	G,E
A	l2+16(FP),M
A	l5+28(FP),Z
A	I,G
A	l3+20(FP),I
U	a7;a4:
B	m+0(FP),E
B	32(E),H
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;U	a7;a5:B	H,E
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;B	P,H;U	a7;a6:B	H,E
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;B	P,H;a7:F(I)(M*1),P;A	P,P;u	CL,(H)(P*1);K	Z,$2;d	a9;F-3(Z),H;K	H,$4;AC	a8;K	Z,$8;d	a9;K	Z,$64;d	a9;a8:L	G,G;T	a9;Q	J,J;A$8192,G;A$9043727,M;A	J,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;T	aa;a9:Q	E,E
A E,r0+32(FP)
V
aa:Q	E,E
A E,r0+32(FP)
V

TEXT ·Fn8681(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
B	32(E),H;L	G,G;T	a0;Q	G,G;U	a7;a0:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
A	Z,l5+28(FP)
F	16(G),P;A	P,60a;A(P)(H*1),H;K	H,$4;T	a1;F	20(G),J;A$4,G;A$8879606,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),H
B	32(H),P;L	E,E;d	a6;A	60a,Z;A(Z)(P*1),P;B	H,E
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A	P,H;A	60a,P;a1:K	H,$3;T	a2;F	20(G),J;A$3,G;A$8578816,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),H
B	32(H),P;L	E,E;d	a5;A	60a,Z;A(Z)(P*1),P;B	H,E
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A	P,H;a2:K	H,$2;T	a3;F	20(G),J;A$2,G;A$8746113,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E;L	E,E;d	a4
B	m+0(FP),E
A	l1+12(FP),G
a3:F	20(G),J;B E,(j);A J,8a;N ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;L	E,E;AY	SIB;O	SIB,I;B	G,E
A	l2+16(FP),M
A	l5+28(FP),Z
A	I,G
A	l3+20(FP),I
U	a7;a4:
B	m+0(FP),E
B	32(E),H
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;U	a7;a5:B	H,E
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;B	P,H;U	a7;a6:B	H,E
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;B	P,H;a7:F(I)(M*1),P;A	P,P;u	CL,(H)(P*1);K	Z,$2;d	a9;F-3(Z),H;K	H,$4;AC	a8;K	Z,$8;d	a9;K	Z,$64;d	a9;a8:L	G,G;d	a9;Q	J,J;A$8192,G;A$9043504,M;A	J,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;T	aa;a9:Q	E,E
A E,r0+32(FP)
V
aa:Q	E,E
A E,r0+32(FP)
V

TEXT ·Fn8682(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
B	32(E),H;L	G,G;T	a0;Q	G,G;U	a7;a0:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
A	Z,l5+28(FP)
F	16(G),P;A	P,60a;A(P)(H*1),H;K	H,$4;T	a1;F	20(G),J;A$4,G;A$8879606,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),H
B	32(H),P;L	E,E;d	a6;A	60a,Z;A(Z)(P*1),P;B	H,E
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A	P,H;A	60a,P;a1:K	H,$3;T	a2;F	20(G),J;A$3,G;A$8578816,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),H
B	32(H),P;L	E,E;d	a5;A	60a,Z;A(Z)(P*1),P;B	H,E
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A	P,H;a2:K	H,$2;T	a3;F	20(G),J;A$2,G;A$8746113,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E;L	E,E;d	a4
B	m+0(FP),E
A	l1+12(FP),G
a3:F	20(G),J;B E,(j);A J,8a;N ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;L	E,E;AY	SIB;O	SIB,I;B	G,E
A	l2+16(FP),M
A	l5+28(FP),Z
A	I,G
A	l3+20(FP),I
U	a7;a4:
B	m+0(FP),E
B	32(E),H
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;U	a7;a5:B	H,E
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;B	P,H;U	a7;a6:B	H,E
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;B	P,H;a7:F(I)(M*1),P;A	P,P;u	CL,(H)(P*1);K	Z,$2;d	a9;F-3(Z),H;K	H,$4;AC	a8;K	Z,$8;d	a9;K	Z,$64;d	a9;a8:L	G,G;T	a9;Q	J,J;A$8192,G;A$9043686,M;A	J,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;T	aa;a9:Q	E,E
A E,r0+32(FP)
V
aa:Q	E,E
A E,r0+32(FP)
V

TEXT ·Fn8684(SB),$72-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
B	32(E),H;L	G,G;T	a0;Q	G,G;U	a7;a0:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	I,l3+20(FP)
A	Z,l5+28(FP)
F	16(G),P;A	P,60a;A(P)(H*1),H;K	H,$4;T	a1;F	20(G),J;A$4,G;A$8879606,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),H
B	32(H),P;L	E,E;d	a6;A	60a,Z;A(Z)(P*1),P;B	H,E
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A	P,H;A	60a,P;a1:K	H,$3;T	a2;F	20(G),J;A$3,G;A$8578816,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),H
B	32(H),P;L	E,E;d	a5;A	60a,Z;A(Z)(P*1),P;B	H,E
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A	P,H;a2:K	H,$2;T	a3;F	20(G),J;A$2,G;A$8746113,M;A	G,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn13678(SB);C 24a,E;L	E,E;d	a4
B	m+0(FP),E
A	l1+12(FP),G
a3:F	20(G),J;B E,(j);A J,8a;N ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),G
B	32(G),H;L	E,E;AY	SIB;O	SIB,I;B	G,E
A	l2+16(FP),M
A	l5+28(FP),Z
A	I,G
A	l3+20(FP),I
U	a7;a4:
B	m+0(FP),E
B	32(E),H
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;U	a7;a5:B	H,E
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;B	P,H;U	a7;a6:B	H,E
A	l3+20(FP),I
A	l2+16(FP),M
A	l5+28(FP),Z
A$1,G;B	P,H;a7:F(I)(M*1),P;A	P,P;u	CL,(H)(P*1);K	Z,$2;d	a9;F-3(Z),H;K	H,$4;AC	a8;K	Z,$8;d	a9;K	Z,$64;d	a9;a8:L	G,G;T	a9;Q	J,J;A$8192,G;A$9043461,M;A	J,I;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;T	aa;a9:Q	E,E
A E,r0+32(FP)
V
aa:Q	E,E
A E,r0+32(FP)
V

TEXT ·Fn8757(SB),$48-36
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
C l3+20(FP),I
C l4+24(FP),P
C l5+28(FP),Z
q	AL,(E);K	Z,$1;T	a0;Q	E,E;U	a4;a0:K	Z,$4;T	a3
B	E,m+0(FP)
B	32(E),H;g	·_consts+248(SB),H;O(H),H;L	H,H;d	a1
A	G,l1+12(FP)
A$28001568,J;Q	G,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn8758(SB)
B	m+0(FP),E
K	40(E),$0;T	a2
A	l1+12(FP),G
a1:F	20(G),J;A$28001584,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13814(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2;L	E,E;A$-1,E;A$0,G;s	G,E
A E,r0+32(FP)
V
a2:Q	E,E
A E,r0+32(FP)
V
a3:A$-1,E;a4:
A E,r0+32(FP)
V

TEXT ·Fn9001(SB),$64-20
D
B m+0(FP),E
C l0+8(FP),J
F	24(J),H;g	32(E),H;A(H),J;L	J,J;T	a0;Q	H,H;U	a3;a0:
B	E,m+0(FP)
A$8940735,G;A$27,M;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn13251(SB);C 24a,E;L	E,E;T	a1;Q	H,H;U	a3;a1:
B	m+0(FP),G
B	32(G),G;F	8(E),H;O(H)(G*1),H;K	H,$6;d	a2;Q	H,H;U	a3;a2:A	E,H;A(G)(H*1),H;F	4(H),J;O(J)(G*1),J;AQ$6,J;AZ	a3;A	H,J;n(G)(J*1);a3:A	H,E
A E,r0+16(FP)
V

TEXT ·Fn9012(SB),$48-12
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);B E,(j);N ·gcasmFwdFn9005(SB)
B	m+0(FP),E
K	40(E),$0;T	a2;B	32(E),H;g	·_consts+256(SB),H;A(H),H
A	l0+8(FP),I
L	I,I;d	a0;L	H,H;T	a3;A$9783828,J;A$19,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2
V
a0:L	H,H;T	a1;A$9783808,J;A$19,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;T	a2
V
a1:A$9843598,J;A$1,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),H
K	40(H),$0;d	a3;a2:
V
a3:
V

TEXT ·Fn9036(SB),$24-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;F	28(J),I;A(H)(I*1),I;L	I,I;T	a1;F	16(J),E;A(E)(H*1),E;S$-56,E;A	E,E;A(H)(E*1),E;L	E,E;T	a0;F	8(G),E;A$1,(H)(E*1)
V
a0:F	8(E),J;n(H)(J*1);F	8(G),J;A$776,(H)(J*1);A	G,G;S$8,E;A	E,(H)(G*1)
V
a1:
B	E,m+0(FP)
B E,(j);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;d	a2
V
a2:
V

TEXT ·Fn9265(SB),$64-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
B	32(E),H;A	80(E),I;A	I,52a;F-16(I),P;A	P,80(E);F	8(G),Z;O(Z)(H*1),Z;K	Z,$7;d	a6;B	·_consts+264(SB),M;A(M)(H*1),M;L	M,M;T	a0;Q	M,M;U	a5;a0:F	12(M),Z;A(Z)(H*1),Z;A	Z,R;O(R)(H*1),R;K	R,$1;d	a2;A	M,M;A(M)(H*1),M;F	24(M),W;O(W)(H*1),W;t$252,W;K	W,$204;T	a1;B	·_consts+280(SB),W;A(W)(H*1),W;S$16,M;A(M)(H*1),M;F(W)(M*4),M;A	M,M;A(M)(H*1),Z;A	Z,M;O(M)(H*1),R;a1:K	R,$1;T	a3;a2:F	8(Z),M;A(M)(H*1),M;S$20,M;U	a5;a3:K	R,$2;T	a4;F	8(Z),M;A(M)(H*1),M;F	20(M),Z;L	M,M;A$8749315,M;s	Z,M;U	a5;a4:Q	M,M;a5:A	P,I;A	M,(H)(I*1);A$8757823,J;A	P,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn13878(SB)
B	m+0(FP),H
K	40(H),$0;T	a7;U	a8;a6:B	·_consts+272(SB),I;A(I)(H*1),I;A	G,P;A(P)(H*1),G;A	J,M;A	I,J;B E,(j);A J,8a;A G,12a;A M,16a;N ·gcasmFwdFn9263(SB)
B	m+0(FP),H
K	40(H),$0;d	a8;a7:
V
a8:A	52a,E;A	E,80(H)
V

TEXT ·Fn9704(SB),$80-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),I;A	I,64a;S$-16,I;A	I,68a;A	I,80(E);g	·_consts+288(SB),H;A(H),H;A	J,G;Q	M,M;A	H,J;B E,(j);A J,8a;A G,12a;B M,16a;N ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),H
K	40(H),$0;T	a0;B	32(H),Z;A	64a,R;S$-8,R;A$7,(Z)(R*1);A	68a,P;A	P,R;A$23707240,(Z)(R*1);F	16(E),R;A(Z)(R*1),J;A	E,G;A$8551057,M;A$6,I;B	H,E;B E,(j);A J,8a;A G,12a;A M,16a;A I,20a;A P,24a;N ·gcasmFwdFn11631(SB)
B	m+0(FP),H
K	40(H),$0;d	a1;a0:
V
a1:A	64a,E;A	E,80(H)
V

TEXT ·Fn9740(SB),$80-28
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),M
B	32(E),I;F	4(G),P;A(P)(I*1),P;A	G,Z;A	M,R;g	I,R;C(R),R;B	64(E),W;f(I)(Z*1),P;k	W,R;AC	a4;B	56(E),I;v$4,R;B(I)(R*1),W;B	8(I)(R*1),H;B	Ty4(SB),I;k	W,I;T	a3
B	E,m+0(FP)
A	J,l0+8(FP)
B	Z,56a;A	P,52a;B(H),I;A	M,J;A	P,G;w$-24;N	I;w$24
B	m+0(FP),I
K	40(I),$0;T	a2;L	E,E;d	a1;B	32(I),H;A	52a,M;L	M,M;d	a0;A	E,48a;B	H,64a;B	56a,P;A(P)(H*1),G;A	E,J;B	I,E;B E,(j);A J,8a;A G,12a;A M,16a;N Hp11(SB);A	48a,E;B	64a,H;A	52a,M;a0:
A	l0+8(FP),G
F	4(G),J;F(E)(M*1),I;A	I,(H)(J*1);A	G,G;A	E,(H)(G*1);A$1,E
A E,r0+24(FP)
V
a1:Q	E,E
A E,r0+24(FP)
V
a2:Q	E,E
A E,r0+24(FP)
V
a3:B	W,E;B	I,J;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);AB	E,E

TEXT ·Fn9893(SB),$56-12
D
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;F	12(J),I;A(I)(H*1),M;L	M,M;Aa	a0;A	I,44a;Q	G,G;Q	M,M;U	a2;a0:A	J,G;A(H)(G*1),J;B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),J
B E,(j);A J,8a;N ·gcasmFwdFn38023(SB)
V
a1:A	40a,G;S$4,G
A	l0+8(FP),J
A	I,M;a2:A	G,40a;A	M,36a;A	J,I;A(H)(I*1),I;S	G,I;A	I,I;A(I)(H*1),H;A	J,G;A	H,J;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn9926(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),H;A	36a,I;n	I;A	44a,M;A(H)(M*1),P;K	P,I;AW	a1
A	l0+8(FP),J
U	a0;a3:
V

TEXT ·Fn9895(SB),$48-16
D
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),G
q	AL,(E);B E,(j);N ·gcasmFwdFn13254(SB);C 8a,E
B	m+0(FP),G
K	40(G),$0;T	a3;B	32(G),H
A	l1+12(FP),J
F	8(J),I;A$775,(H)(I*1);A	J,I;A	E,(H)(I*1);B	·_consts+296(SB),I;A(I)(H*1),I;L	I,I;d	a2;A	I,I;A(I)(H*1),I;L	I,I;d	a2;U	a1;a0:B	E,G
A	l1+12(FP),J
a1:A	I,36a;A	I,I;A(H)(I*1),H;B	G,E;A	H,G;B E,(j);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),E
K	40(E),$0;T	a3;B	32(E),H;A	36a,I;S$8,I;A(I)(H*1),I;L	I,I;T	a0;a2:
V
a3:
V

TEXT ·Fn9907(SB),$0-20
D
B m+0(FP),E
C l0+8(FP),J
q	AL,(E);L	J,J;AD	a0;Q	H,H;U	a4;a0:B	32(E),G;B	·_consts+304(SB),H;A(H)(G*1),H;L	H,H;T	a1;Q	H,H;U	a4;a1:F	4(H),I;A(I)(G*1),I;K	J,I;AZ	a2;Q	H,H;U	a4;a2:At	J;S	I,J;K	I,J;Ah	a3;Q	H,H;U	a4;a3:F	12(H),I;S$8,H;A(H)(G*1),H;AE	J,H;S(G)(I*1),H;a4:A	H,E
A E,r0+16(FP)
V

DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_41f0000000000000+0(SB)/8,$0x41f0000000000000
GLOBL ·gcf64_41f0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4194997000000000+0(SB)/8,$0x4194997000000000
GLOBL ·gcf64_4194997000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_406fe00000000000+0(SB)/8,$0x406fe00000000000
GLOBL ·gcf64_406fe00000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ee4f8b588e368f1+0(SB)/8,$0x3ee4f8b588e368f1
GLOBL ·gcf64_3ee4f8b588e368f1(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_41200000+0(SB)/4,$0x41200000
GLOBL ·gcf32_41200000(SB),RODATA|NOPTR,$4
DATA ·gcf64_4000000000000000+0(SB)/8,$0x4000000000000000
GLOBL ·gcf64_4000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4008000000000000+0(SB)/8,$0x4008000000000000
GLOBL ·gcf64_4008000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_412e848000000000+0(SB)/8,$0x412e848000000000
GLOBL ·gcf64_412e848000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fd0000000000000+0(SB)/8,$0x3fd0000000000000
GLOBL ·gcf64_3fd0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb0000000000000+0(SB)/8,$0x3fb0000000000000
GLOBL ·gcf64_3fb0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f90000000000000+0(SB)/8,$0x3f90000000000000
GLOBL ·gcf64_3f90000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_3f800000+0(SB)/4,$0x3f800000
GLOBL ·gcf32_3f800000(SB),RODATA|NOPTR,$4
DATA ·gcf32_43800000+0(SB)/4,$0x43800000
GLOBL ·gcf32_43800000(SB),RODATA|NOPTR,$4
DATA ·gcf32_4f800000+0(SB)/4,$0x4f800000
GLOBL ·gcf32_4f800000(SB),RODATA|NOPTR,$4
TEXT ·Fn13659_jtpc(SB),NOSPLIT,$0-8
AP ·Fn13659(SB),E
B E,ret+0(FP)
V
