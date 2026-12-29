//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp1 ·gcasmH1
#define Hp19 ·gcasmH19
#define Hp317 ·gcasmH317
#define Hp5 ·gcasmH5
#define Hp57 ·gcasmH57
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
#define E NO_LOCAL_POINTERS
#define F LEAL
#define G CX
#define H DX
#define I SI
#define J BX
#define K CMPL
#define L TESTL
#define M CALL
#define N DI
#define O R8
#define P JNE
#define Q ADDL
#define R XORL
#define S R10
#define T JMP
#define U MOVBLZX
#define V RET
#define W R9
#define X JEQ
#define Y R11
#define Z R12
#define c SP
#define d R13
#define f CMPQ
#define g R15
#define j ADDQ
#define k ADJSP
#define l SUBL
#define n SHLQ
#define q TESTB
#define r ANDL
#define s SHRL
#define t CMOVLNE
#define u MOVB
#define v JLS
#define w MOVWLZX
#define y SHLL
#define z MOVSD
#define AA XCHGL
#define AB INCL
#define AC JGE
#define AD JCC
#define AE ORL
#define AF BTL
#define AG DECL
#define AH JHI
#define AI JCS
#define AJ MOVWQSX
#define AK MOVW
#define AM BYTE
#define AN JGT
#define AO MOVBQSX
#define AP ADDSD
#define AQ CMOVLEQ
#define AR CMOVLLT
#define AS SHRQ
#define AT ROLL
#define AU MULSD
#define AV CMOVLGT
#define AW JLE
#define AY SETEQ
#define AZ NEGL
#define Aa SETNE
#define Ac MOVUPS
#define Ad JLT
#define Af LEAQ
#define Ag SARL
#define Ah ORQ
#define Aj UCOMISD
#define Ak CMOVLCS
#define Al IMUL3L
#define Am XORPS
#define An TESTQ
#define Aq LONG
#define Ar IMULQ
#define As NOTL
#define At SARQ
#define Au SUBSD
#define Av IMUL3Q
#define Aw ANDQ
#define Ay CMOVLHI
#define Az IMULL
#define BA SUBQ
#define BB CVTSL2SD
#define BC DIVSD
#define BD SETCS
#define BE SETCC
#define BF SETHI
TEXT ·Fn10048(SB),$24-8
E
B m+0(FP),D
B	32(D),G;B	·_consts+528(SB),H;U(H)(G*1),H;AF$2,H;AD	a3;B	·_consts+536(SB),J;U(J)(G*1),J;AF$0,J;AI	a3;B	·_consts+544(SB),J;A(G)(J*1),G;K	G,$1;P	a0;L$36,H;Aa	CL;U	CL,G;T	a2;a0:K	G,$4;P	a1;A$1,G;T	a2;a1:R	G,G;a2:L	G,G;X	a3
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn10045(SB)
B	m+0(FP),G
K	40(G),$0;P	a4;a3:
V
a4:
V

TEXT ·Fn10051(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);B	·_consts+536(SB),N;U(I)(N*1),N;K	N,$1;P	a1;B	·_consts+560(SB),N;A(I)(N*1),N;Q$28,N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a8;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),I;f	O,I;P	a7
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),I;M	I
B	m+0(FP),I
K	40(I),$0;P	a2;K	D,$-1;X	a3;B	32(I),N;B	I,D
A	l1+12(FP),G
A	l0+8(FP),J
B	N,I;a1:j	·_consts+552(SB),I;C(I),I;B	64(D),N;f	N,I;v	a6;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),I;f	O,I;P	a5;B(H),I;M	I
B	m+0(FP),I
K	40(I),$0;X	a4;a2:R	D,D
A D,r0+16(FP)
V
a3:R	D,D;a4:Q$32,80(I)
A D,r0+16(FP)
V
a5:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn10100(SB),$112-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
q	AL,(D);A	G,J;A	N,G;A$2,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn9983(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;X	a0;A	D,64a;B	32(H),I;F	8(D),N;A(N)(I*1),N;L	N,N;P	ai;T	a2;a0:A$-1,D
A D,r0+24(FP)
V
a1:R	D,D
A D,r0+24(FP)
V
a2:R	G,G;a3:L	G,G;X	ac;F	4(G),N;A	N,84a;A(I)(N*1),O;L	O,O;X	a4;A	G,W;A(I)(W*1),W;L	W,W;X	a4;F-1(O),S;F	1(W),Y;K	Y,S;v	a6;a4:A	G,76a;F	8(G),N;A	N,80a;A(I)(N*1),J;F	1025(O),G;B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;A	80a,N;A	D,(I)(N*1);A	84a,N;Q$1025,(I)(N*1);A	76a,O;A	O,W;A(W)(I*1),W;L	W,W;X	a5;A	O,G;A	D,O;T	a7;a5:A	D,G;u$0,(I)(G*1);A	O,G;A	D,O;R	W,W;T	a7;a6:F	8(G),O;A(I)(O*1),O;a7:F(O)(W*1),N;A	N,N;u$32,(I)(N*1);F	8(G),N;A	N,80a;A(I)(N*1),N;A	G,G;B	G,88a;Q(I)(G*1),N;AB	N;A	N,N;u$0,(I)(N*1);AB(I)(G*1);B	H,D;A$8494788,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,72a
B	m+0(FP),G
B	32(G),H;A	84a,I;A(I)(H*1),N;L	N,N;X	a8;B	88a,O;A(O)(H*1),W;L	W,W;X	a8;F-1(N),S;F(W)(D*1),Y;K	S,Y;AI	a8;A	80a,I;A(H)(I*1),S;T	aa;a8:A	80a,I;A(H)(I*1),J;F(N)(D*1),H;F	1024(H),H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;A	80a,N;A	D,(I)(N*1);A	84a,O;A(O)(I*1),W;A	72a,S;F(W)(S*1),W;F	1024(W),W;A	W,(I)(O*1);B	88a,O;A(O)(I*1),W;L	W,W;X	a9;B	H,G;B	I,H;A	D,S;A	72a,D;A	N,I;T	aa;a9:A	D,Y;u$0,(I)(Y*1);B	H,G;B	I,H;R	W,W;A	D,S;A	72a,D;A	N,I;aa:L	D,D;X	ab;B	H,96a;F(S)(W*1),J;A	D,N;B	G,D;A$8494788,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);A	72a,D;B	96a,H;A	80a,I;B	88a,O;ab:A(H)(I*1),G;Q(H)(O*1),G;Q	D,G;A	G,G;u$0,(H)(G*1);Q	D,(H)(O*1);A	64a,I;B	H,G;T	af;ac:B	H,D;A$20,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,68a
B	m+0(FP),G
B	32(G),H;F	4(D),I;A$5,(H)(I*1);A	D,I;A$8516106,(H)(I*1);B	G,D;A$8494788,J;A$8,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;A	68a,H;F	16(H),I;A$0,(G)(I*1);F	12(H),I;A$0,(G)(I*1);F	8(H),I;A	D,(G)(I*1);A	64a,I;F	8(I),N;T	ae;ad:Q$12,N;ae:A	N,J;A(J)(G*1),N;L	N,N;P	ad;A	H,(G)(J*1);af:
A	l0+8(FP),H
Q$12,H;T	ah;ag:F	16(J),H;ah:A	H,H;A(G)(H*1),J;L	J,J;P	ag;A	I,(G)(H*1);R	D,D
A D,r0+24(FP)
V
ai:A	N,60a;A	N,N;A(I)(N*1),J;B	H,D;A$8516106,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	aj;A	60a,N;Q$12,N;A(N)(I*1),N;L	N,N;P	ai;A	64a,D;T	a2;aj:A	60a,N;Q$8,N;A(N)(I*1),G;A	64a,D;T	a3

TEXT ·Fn10115(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	J,H;B	H,72a;A(H)(G*1),H;A	H,52a;B	·_consts+568(SB),H;A(H)(G*1),H;B	·_consts+576(SB),I;F(I)(H*4),H;A	H,H;A(G)(H*1),J;A	J,60a;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,48a
B	m+0(FP),D
A$20,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,68a
B	m+0(FP),G
B	32(G),H;F	4(D),I;A$6,(H)(I*1);A	D,I;A$8530283,(H)(I*1);B	G,D;A	60a,J;A	48a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	68a,I;F	16(I),N;A$0,(H)(N*1);F	12(I),N;A$0,(H)(N*1);F	8(I),N;A	D,(H)(N*1);A	52a,N;Q$8,N;T	a1;a0:F	12(O),N;a1:A	N,N;A(N)(H*1),O;L	O,O;P	a0;A	I,(H)(N*1);B	72a,I;A(I)(H*1),I;A	I,44a;B	·_consts+584(SB),I;A(I)(H*1),I;B	·_consts+592(SB),N;F(N)(I*4),I;A	I,I;A(H)(I*1),J;A	J,56a;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,40a
B	m+0(FP),D
A$20,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,64a
B	m+0(FP),G
B	32(G),H;F	4(D),I;A$6,(H)(I*1);A	D,I;A$8711517,(H)(I*1);B	G,D;A	56a,J;A	40a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;A	64a,H;F	16(H),I;A$0,(G)(I*1);F	12(H),I;A$0,(G)(I*1);F	8(H),I;A	D,(G)(I*1);A	44a,I;Q$8,I;T	a3;a2:F	12(J),I;a3:A	I,D;A(D)(G*1),J;L	J,J;P	a2;A	H,(G)(D*1)
V

TEXT ·Fn10122(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;B	·_consts+568(SB),H;A$3,(G)(H*1);A	J,H;B	H,72a;A(H)(G*1),H;A	H,52a;B	·_consts+600(SB),H;A(H)(G*1),J;A	J,60a;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,48a
B	m+0(FP),D
A$20,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,68a
B	m+0(FP),G
B	32(G),H;F	4(D),I;A$6,(H)(I*1);A	D,I;A$8530283,(H)(I*1);B	G,D;A	60a,J;A	48a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	68a,I;F	16(I),N;A$0,(H)(N*1);F	12(I),N;A$0,(H)(N*1);F	8(I),N;A	D,(H)(N*1);A	52a,N;Q$8,N;T	a1;a0:F	12(O),N;a1:A	N,N;A(N)(H*1),O;L	O,O;P	a0;A	I,(H)(N*1);B	72a,I;A(I)(H*1),I;A	I,44a;B	·_consts+584(SB),I;A(I)(H*1),I;B	·_consts+592(SB),N;F(N)(I*4),I;A	I,I;A(I)(H*1),J;A	J,56a;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,40a
B	m+0(FP),D
A$20,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,64a
B	m+0(FP),G
B	32(G),H;F	4(D),I;A$6,(H)(I*1);A	D,I;A$8711517,(H)(I*1);B	G,D;A	56a,J;A	40a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9952(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;A	64a,H;F	16(H),I;A$0,(G)(I*1);F	12(H),I;A$0,(G)(I*1);F	8(H),I;A	D,(G)(I*1);A	44a,I;Q$8,I;T	a3;a2:F	12(J),I;a3:A	I,D;A(D)(G*1),J;L	J,J;P	a2;A	H,(G)(D*1)
V

TEXT ·Fn10133(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	G,G;j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l1+12(FP),J
F	4(J),H;A(H)(G*1),H;F	4(H),I;A(I)(G*1),I;AF$6,I;AI	a0;A	H,N;A(G)(N*1),O;F-1(O),W;A	W,(G)(N*1);K	O,$1;P	a0;AF$7,I;AI	a2;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a1
A	l1+12(FP),J
a0:B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
V
a1:
V
a2:A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l1+12(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
V

TEXT ·Fn10142(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,52a;F-16(N),I;A	I,80(D);B	·_consts+528(SB),O;U(O)(H*1),O;AF$0,O;AD	a1;B	·_consts+608(SB),I;U(I)(H*1),I;L	I,I;P	a0;A$8,J;A$9033789,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13870(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),D;A	52a,N;B	D,G;B	H,D;B	G,H;a0:j	·_consts+608(SB),H;u$0,(H);T	a2;a1:A	I,O;A$8690115,(H)(O*1);A$2,J;A$9565637,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13870(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	H,D;A	52a,N;a2:A	N,80(D)
V
a3:
V

TEXT ·Fn10202(SB),$80-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;l	H,G;K	G,$65536;AC	a0;M Hp1(SB);T	a3;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,60a;F-16(I),G;A	G,56a;A	G,80(D);B D,(c);M ·gcasmFwdFn9959(SB);B 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	D,J;B	G,D;B D,(c);B J,8a;M ·gcasmFwdFn9960(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;A	D,52a;B	32(G),H
A	l0+8(FP),I
A	I,I;B	I,64a;A(I)(H*1),J;A	56a,N;A	N,I;A	D,(H)(I*1);B	G,D;A$9774181,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn9881(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A	52a,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	64a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn9882(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:A	60a,D;A	D,80(G)
V
a3:T	a3

TEXT ·Fn10427(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	J,I;B	I,56a;A(I)(H*1),O;L	O,O;X	a0;F	8(J),W;A(W)(H*1),W;F	4(J),S;A(S)(H*1),S;l	S,W;K	N,W;AI	a1;a0:
B	D,m+0(FP)
A	N,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn13748(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),H
A	l0+8(FP),I
F	4(I),W;B	56a,Y;A(Y)(H*1),O;A(W)(H*1),S
A	l1+12(FP),G
A	I,J
A	l2+16(FP),N
a1:L	N,N;X	a2;A	S,52a;B	H,64a;F(S)(O*1),J;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);B	64a,H
A	l0+8(FP),J
A	l2+16(FP),N
A	52a,S;a2:F	4(J),G;F(N)(S*1),J;A	J,(H)(G*1);A$1,D
A D,r0+24(FP)
V
a3:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn10455(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,56a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;A	I,O;F-4(N),W;A	W,(H)(O*1);A$8685424,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;K	D,$-1;X	a2;B	32(H),I;A	56a,O;Q$-4,O;A	O,60a;A(O)(I*1),O;A(O)(I*1),J;B	·_consts+616(SB),O;A(O)(I*1),N;B	H,D;A$8401704,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13504(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;L	D,D;X	a2;B	32(H),G;A	60a,I;A(I)(G*1),I;A(I)(G*1),J;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn13501(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:B	G,H;a2:A	56a,D;A	D,80(H)
V

TEXT ·Fn10622(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a8;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	716(J),N;A(N)(I*1),O;F-1(O),W;A	W,(I)(N*1);K	O,$1;P	a2;F	864(J),N;A(N)(I*1),O;Q$180,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a7;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty2(SB),I;f	W,I;P	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,28a;B(H),G;M	G
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),I;A	28a,N;A(N)(I*1),N;Q$156,N;j	N,I;C(I),I;B	64(G),N;f	N,I;v	a5;B	56(G),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),J;f	O,J;P	a4;A	D,24a;B(H),I;B	G,D
A	l0+8(FP),J
M	I
B	m+0(FP),G
K	40(G),$0;P	a1;B	G,D;A	24a,G;T	a3;a1:R	D,D
A D,r0+16(FP)
V
a2:R	G,G;a3:Q$32,80(D);A	G,D
A D,r0+16(FP)
V
a4:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:AA	D,D;T	a8

TEXT ·Fn10658(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);A$176,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,52a;L	D,D;P	a0
B	m+0(FP),H
T	a1;a0:
B	m+0(FP),H
B	32(H),I;F-4(D),O;A	O,O;U(I)(O*1),I;L$3,I;X	a1;A	D,J;R	G,G;A$176,N;B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
B	m+0(FP),H
a1:B	H,D;B D,(c);M ·gcasmFwdFn14000(SB);C 8a,D
B	m+0(FP),G
B	32(G),H;A	52a,J;F	12(J),I;A	D,(H)(I*1);F	20(J),I;F	32(J),N;A$0,(H)(N*1);F	24(J),N;B$0,(H)(N*1);A	I,I;A$4,(H)(I*1);F	36(J),I;F	48(J),N;A$0,(H)(N*1);F	40(J),N;B$0,(H)(N*1);A	I,I;A$8,(H)(I*1);Q$56,J;B	G,D;R	G,G;A	G,N;A	G,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn13253(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;A	52a,J;Q$112,J;R	G,G;A$8225,N;A	G,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn13253(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	32(H),G;A	52a,D;F	172(D),H
A	l0+8(FP),J
A	J,(G)(H*1);F	168(D),H;A$27829532,(G)(H*1)
A D,r0+16(FP)
V

TEXT ·Fn10724(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a9;a0:B	32(D),O;F-32(S),W;A	W,80(D);F	4(J),W;A(W)(O*1),S;Q$4,S;j	S,O;C(O),O;B	64(D),S;f	S,O;v	a8;B	56(D),S;n$4,O;B(O)(S*1),Y;B	8(O)(S*1),H;B	Ty4(SB),O;f	Y,O;P	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	W,28a;B(H),O;R	G,G;A	G,N;A	G,I;M	O
B	m+0(FP),O
K	40(O),$0;P	a1;K	D,$1;X	a3;B	32(O),I;A	28a,N;A(N)(I*1),N;Q$152,N;j	N,I;C(I),I;B	64(O),N;f	N,I;v	a6;B	56(O),N;n$4,I;B(I)(N*1),D;B	8(I)(N*1),H;B	Ty0(SB),J;f	D,J;P	a5;B(H),I;B	O,D
A	l0+8(FP),J
R	G,G;M	I
B	m+0(FP),I
K	40(I),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:K	D,$1;AY	CL;U	CL,G;T	a4;a3:B	O,I;A$1,G;a4:Q$32,80(I);A	G,D
A D,r0+16(FP)
V
a5:B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	Y,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:AA	D,D;T	a9

TEXT ·Fn10728(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	a8;a0:F-32(O),I;A	I,80(D);L	J,J;P	a1;B	D,G;R	D,D;T	a4;a1:A	J,I;A(I)(N*1),I;L	I,I;P	a2;B	D,G;R	D,D;T	a4;a2:A	I,I;A(I)(N*1),J;L	J,J;P	a3;B	D,G;R	D,D;T	a4;a3:F	864(J),I;A(I)(N*1),I;Q$136,I;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a7;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;f	O,I;P	a6
B	D,m+0(FP)
B(H),G;M	G
B	m+0(FP),G
K	40(G),$0;P	a5;r$8,D;s$3,D;a4:Q$32,80(G)
A D,r0+16(FP)
V
a5:R	D,D
A D,r0+16(FP)
V
a6:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:AA	D,D;T	a8

TEXT ·Fn10774(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a8;a0:B	32(D),O;F-32(S),W;A	W,80(D);F	24(J),W;A(W)(O*1),W;L	W,W;P	a1;F	28(J),W;A(W)(O*1),W;L	W,W;X	a2;a1:A	W,W;A(O)(W*1),W;L	W,W;P	a3;a2:A	I,G;u$0,(O)(G*1);R	G,G;T	a4;a3:B	64(D),O;C	W,W;f	O,W;v	a7;B	56(D),O;n$4,W;B(O)(W*1),S;B	8(O)(W*1),H;B	Ty4(SB),O;f	S,O;P	a6
B	D,m+0(FP)
B(H),O;M	O
B	m+0(FP),O
K	40(O),$0;P	a5;A	D,G;B	O,D;a4:Q$32,80(D);A	G,D
A D,r0+24(FP)
V
a5:R	D,D
A D,r0+24(FP)
V
a6:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:AA	D,D;T	a8

TEXT ·Fn10791(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a8;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	104(J),N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a7;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),I;f	O,I;P	a6
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),G;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),N
A	N,O;A(O)(I*1),J;L	J,J;X	a1;F	864(J),W;A(W)(I*1),W;Q$168,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a5;B	56(D),W;n$4,I;B(I)(W*1),S;B	8(I)(W*1),H;B	Ty2(SB),I;f	S,I;P	a4;B	O,40a;B(H),G;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I;B	40a,G;A$0,(I)(G*1)
A	l0+8(FP),N
a1:F	32(N),G;A(G)(I*1),J;B D,(c);A J,8a;M ·gcasmFwdFn10549(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:Q$32,80(G)
V
a4:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:AA	D,D;T	a8

TEXT ·Fn10795(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	aa;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	48(J),N;A(N)(I*1),J;L	J,J;X	a4
B	D,m+0(FP)
A	N,28a;F	8(J),O;A(O)(I*1),O;Q$8,O;A(O)(I*1),O;L	O,O;X	a1;B	64(D),I;C	O,O;f	I,O;v	a9;B	56(D),I;n$4,O;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty3(SB),I;f	W,I;P	a8;B(H),G;M	G
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I;A	28a,N;A(N)(I*1),J;a1:j	·_consts+624(SB),I;C(I),I;B	64(D),O;f	O,I;v	a7;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	a6;B(H),G;M	G
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:B	32(G),D;A	28a,H;A$0,(D)(H*1);T	a5;a4:B	D,G;a5:Q$32,80(G)
V
a6:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn10805(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;B	32(D),O;K	I,$65536;AC	a0;M Hp1(SB);T	aa;a0:F-32(W),I;A	I,80(D);L	J,J;X	a2;A	J,I;A(I)(O*1),W;Q$124,W;j	W,O;C(O),O;B	64(D),W;f	W,O;v	a9;B	56(D),W;n$4,O;B(O)(W*1),S;B	8(O)(W*1),H;B	Ty3(SB),O;f	S,O;P	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	I,24a;B(H),G;M	G
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;B	24a,O;A(O)(I*1),O;Q$68,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a7;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty5(SB),J;f	W,J;P	a6;B(H),I
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),N
M	I
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I
A	l0+8(FP),J
F	4(J),N;B	·_consts+632(SB),O;j	I,O;C(O),O;B	64(D),W;U(I)(N*1),G;f	W,O;v	a5;B	56(D),I;n$4,O;B(O)(I*1),N;B	8(O)(I*1),H;B	Ty6(SB),I;f	N,I;P	a4;B(H),I;M	I
B	m+0(FP),I
K	40(I),$0;X	a3;a1:
V
a2:B	D,I;a3:Q$32,80(I)
V
a4:B	N,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:B	W,D;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:AA	D,D;T	aa

TEXT ·Fn10807(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:F-32(O),I;A	I,80(D);L	J,J;P	a1;B	D,G;T	a4;a1:A	J,I;A(I)(N*1),O;Q$80,O;j	O,N;C(N),N;B	64(D),O;f	O,N;v	a8;B	56(D),O;n$4,N;B(N)(O*1),W;B	8(N)(O*1),H;B	Ty2(SB),N;f	W,N;P	a7
B	D,m+0(FP)
A	J,l0+8(FP)
B	I,48a;B(H),G;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;P	a2;L	D,D;X	a4;B	32(G),H
A	l0+8(FP),I
Q$4,I;U(H)(I*1),H;L	H,H;A$11,H;A$27,I;t	I,H;A	D,J;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11207(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I;B	48a,N;A(N)(I*1),N;Q$84,N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a6;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),J;f	O,J;P	a5;B(H),I
A	l0+8(FP),J
R	G,G;k$-24;M	I;k$24
B	m+0(FP),I
K	40(I),$0;X	a3;a2:
V
a3:B	I,G;a4:Q$32,80(G)
V
a5:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	W,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:AA	D,D;T	a9

TEXT ·Fn10928(SB),$72-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
F	20(G),J;A	J,60a;F	16(G),H;j	32(D),H;A(H),N;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37982(SB);C 24a,D;L	D,D;X	a0;A$-1,D;T	a3;a0:
B	m+0(FP),D
A	60a,J;A$9836296,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37992(SB);C 16a,D
B	m+0(FP),H
B	32(H),I
A	l1+12(FP),N
F(N)(D*1),O;F	20(O),O;A	O,W;U(I)(W*1),W;L	W,W;A$0,W;t	O,W;L	W,W;X	a1;A$-1,D;T	a3;a1:
A	l2+16(FP),O
A	l3+20(FP),W
Q	W,O;A	O,O;L	N,N;A$0,N;A	60a,W;t	W,N;A	N,(I)(O*1);B	·_consts+640(SB),N;A(I)(N*1),I;L	I,I;P	a2;R	D,D;T	a3;a2:B	64(H),N;C	I,I;f	N,I;v	a6;B	56(H),N;n$4,I;B(N)(I*1),D;B	8(N)(I*1),I;B	Ty7(SB),J;f	D,J;P	a5;B(I),G;B	H,D;B	I,H;k$-32;M	G;k$32
B	m+0(FP),G
K	40(G),$0;P	a4;R	D,D;a3:
A D,r0+32(FP)
V
a4:R	D,D
A D,r0+32(FP)
V
a5:B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AA	D,D

TEXT ·Fn10962(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);B	·_consts+648(SB),N;A(I)(N*1),N;AF$20,N;AI	a2;AF$1,N;AD	a1;R	G,G;T	a3;a1:B	·_consts+656(SB),N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a6;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty0(SB),I;f	O,I;P	a5;B(H),I;k$-16;M	I;k$16
B	m+0(FP),I
K	40(I),$0;P	a4;A	D,G;B	I,D;T	a3;a2:
A	G,l1+12(FP)
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn10963(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;B	H,D
A	l1+12(FP),G
a3:Q$32,80(D);A	G,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V
a5:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn11001(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,56a;F-16(N),I;A	I,80(D);F-8(N),O;A	O,60a;B$1,(H)(O*1);F	28(J),O;A(O)(H*1),J;A	I,O;F-8(N),W;A	W,(H)(O*1);A$9136266,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;K	D,$-1;X	a0;B	32(H),D;B	·_consts+648(SB),G;A(G)(D*1),J;A	60a,I;A(D)(I*1),I;r$-2,J;L	I,I;Aa	SIB;U	SIB,I;AE	I,J;A	J,(D)(G*1);a0:A	56a,D;A	D,80(H)
V
a1:
V

TEXT ·Fn11007(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	8(J),H;U(H)(G*1),H;K	H,$6;P	a0;A	J,H;A(G)(H*1),H;F	4(H),I;U(I)(G*1),I;AF$6,I;AI	a2;A	H,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a2;T	a1;a0:K	H,$7;P	a2
B	D,m+0(FP)
A	J,H;B	H,32a;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;B	32a,I;A(G)(I*1),H;a1:A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB);a2:
V
a3:
V

TEXT ·Fn11094(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	20(J),H;A(H)(G*1),I;L	I,I;X	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,44a;A	I,36a;A	I,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn11108(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	36a,H;F	4(H),I
A	l0+8(FP),N
Q$16,N;A	N,40a;U(N)(G*1),O;A(I)(G*1),J;AF$1,O;AD	a0;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;T	a1;a0:B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;a1:A	40a,H;U(G)(H*1),G;AF$1,G;AD	a2;A	36a,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;T	a5;a2:A	36a,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:B	32(G),G;a5:A	44a,D;A$0,(G)(D*1);a6:
V

TEXT ·Fn11104(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	a8;a0:F-32(O),I;A	I,80(D);L	J,J;X	a4
B	D,m+0(FP)
A	J,I;A(I)(N*1),I;L	I,I;X	a1;Q$12,I;A(I)(N*1),I;L	I,I;X	a1;B	64(D),N;C	I,I;f	N,I;v	a7;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),I;f	O,I;P	a6
A	J,l0+8(FP)
B(H),G;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),N
A	l0+8(FP),J
a1:F	16(J),G;U(N)(G*1),G;AF$1,G;AD	a2;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
T	a5;a2:B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a3:
V
a4:B	D,G;a5:Q$32,80(G)
V
a6:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn11124(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A(H)(G*1),I;F-1(I),N;A	N,(G)(H*1);K	I,$1;P	a4
B	D,m+0(FP)
F	20(J),H;U(H)(G*1),H;K	H,$1;P	a1
A	J,l0+8(FP)
F	12(J),H;F	21(J),I;U(I)(G*1),I;A(H)(G*1),G;K	I,$1;P	a0;A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),J
T	a1;a0:A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G
A	l0+8(FP),J
a1:F	21(J),H;U(G)(H*1),G;K	G,$1;X	a3;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a2:
V
a3:B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
V
a4:
V

TEXT ·Fn11162(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);B D,(c);M ·gcasmFwdFn11447(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a4;A	D,60a;B	32(G),H;B	H,64a;F	16(D),J;B	G,D;R	G,G;A$152,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);A	60a,G;A	G,H
A	l0+8(FP),J
B	64a,I;A	J,(I)(H*1);F	8(G),H;B$34359738371,O;B	O,(I)(H*1);F	68(J),H;A(I)(H*1),H;L	H,H;AC	a0;F	56(J),O;A(O)(I*1),O;T	a2;a0:
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn37920(SB);C 16a,D
B	m+0(FP),G
B	32(G),H
A	l0+8(FP),J
F	56(J),I;A(I)(H*1),I;L	D,D;P	a1;A	60a,G;A	I,O;B	H,I;T	a2;a1:A	I,56a;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn37921(SB)
B	m+0(FP),D
B	32(D),H;A	60a,G;A	56a,O;B	H,I;a2:L	O,O;AC	a3;B	·_consts+664(SB),H;A$8,(I)(H*1);A$-1,O;a3:F	16(G),H;A$0,(I)(H*1);F	4(G),H;A	O,(I)(H*1)
B	m+0(FP),D
A$27830688,J;R	N,N
A	l1+12(FP),I
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn11205(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+16(FP)
V
a5:B	32(H),G;F	100(D),H;AE$1,(G)(H*1)
A D,r0+16(FP)
V

TEXT ·Fn11227(SB),$40-28
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
A	80(D),I;A	96(D),O;A	I,W;l	O,W;K	W,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),O;F-16(I),W;A	W,80(D);F-8(I),W;B	G,(O)(W*1);A	J,W;A(W)(O*1),W;Q$32,W;A(W)(O*1),O;L	O,O;X	a3;B	64(D),W;C	O,O;f	W,O;v	a6;B	56(D),W;n$4,O;B(W)(O*1),S;B	8(W)(O*1),H;B	Ty4(SB),O;f	S,O;P	a5
B	D,m+0(FP)
A	I,28a;B(H),O;Q$-8,I;A$10,G;A$1,N;M	O
B	m+0(FP),O
K	40(O),$0;P	a2;K	D,$-2;X	a1;A	28a,I;A	D,G;B	O,D;T	a4;a1:B	O,D;A	28a,I;T	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:A$-2,G;a4:A	I,80(D);A	G,D
A D,r0+24(FP)
V
a5:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn11247(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;P	a0;R	I,I;T	a4;a0:
A	J,l0+8(FP)
B	32(D),H;Q$8,G;A(G)(H*1),G;A	G,60a;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	60a,J
A	l0+8(FP),G
A	D,N
B	m+0(FP),D
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13251(SB);C 24a,D;L	D,D;P	a1
B	m+0(FP),D
R	I,I;T	a4;a1:
B	m+0(FP),H
B	32(H),I;A	D,O;A(O)(I*1),J;B	H,D;A$8547686,G;A$16,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13251(SB);C 24a,D;L	D,D;P	a2
B	m+0(FP),D
R	I,I;T	a4;a2:
B	m+0(FP),H
B	32(H),I;F	8(D),O;U(I)(O*1),O;K	O,$1;P	a3;B	H,D;R	I,I;T	a4;a3:K	O,$6;P	a9;A	D,O;A(O)(I*1),I;B	H,D;a4:L	I,I;P	a6;A$28081088,J;A$8785535,G;A$9,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13251(SB);C 24a,D;L	D,D;X	a5
B	m+0(FP),G
B	32(G),G;T	a7;a5:R	G,G;T	aa;a6:A$28081088,J;A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn13325(SB);C 16a,D;L	D,D;X	a8
B	m+0(FP),H
B	32(H),G;a7:A	D,H;A(G)(H*1),G;T	aa;a8:R	G,G;T	aa;a9:R	G,G;aa:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn11256(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,64a;A	80(D),J;A	J,60a;F-80(J),H;A	H,80(D);Q$-68,J;R	G,G;A$68,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
A	l1+12(FP),H
y$3,H;r$24,H;A	60a,I;F-68(I),O;B	64a,W;u	DL,(W)(O*1);F-72(I),H;A$9,(W)(H*1);Q$-72,I
B	m+0(FP),D
A	l0+8(FP),J
A$7,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn11214(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a0;R	D,D
A D,r0+16(FP)
V
a0:B	32(H),G;A	60a,J;F-8(J),I;A(G)(I*1),G;A	J,80(H);L	D,D;A$-1,H;t	H,G;A	G,D
A D,r0+16(FP)
V

TEXT ·Fn11615(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;A	I,60a;F-16(I),O;A	O,80(D);F-8(I),W;L	G,G;A$2,S;A$3,Y;t	Y,S;A	S,(H)(W*1);B	·_consts+672(SB),W;A(W)(H*1),W;Q$32,W;A(W)(H*1),W;L	W,W;P	a0;R	H,H;T	a2;a0:Q$12,W;A(W)(H*1),W;L	W,W;P	a1;R	H,H;T	a2;a1:Q$4,W;A(W)(H*1),H;s$31,H;a2:
B	D,m+0(FP)
A	O,G;A	H,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11612(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3
V
a3:A	60a,D;A	D,80(H)
V

TEXT ·Fn11616(SB),$72-24
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
B	32(D),H;A	80(D),I;A	I,60a;F-16(I),O;A	O,80(D);F-8(I),W;A$4,(H)(W*1);A	O,W;B	G,(H)(W*1);B	·_consts+672(SB),W;A(W)(H*1),W;Q$32,W;A(W)(H*1),W;L	W,W;P	a0;R	H,H;T	a2;a0:Q$12,W;A(W)(H*1),W;L	W,W;P	a1;R	H,H;T	a2;a1:Q$4,W;A(W)(H*1),H;s$31,H;a2:
B	D,m+0(FP)
A	O,G;A	H,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11612(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3
V
a3:A	60a,D;A	D,80(H)
V

TEXT ·Fn11617(SB),$72-24
E
B m+0(FP),D
C l0+8(FP),J
z l1+16(FP),X0
B	32(D),H;A	80(D),G;A	G,60a;F-16(G),I;A	I,80(D);F-8(G),O;A$5,(H)(O*1);A	I,O;z	X0,(H)(O*1);B	·_consts+672(SB),O;A(O)(H*1),O;Q$32,O;A(O)(H*1),O;L	O,O;P	a0;R	H,H;T	a2;a0:Q$12,O;A(O)(H*1),O;L	O,O;P	a1;R	H,H;T	a2;a1:Q$4,O;A(O)(H*1),H;s$31,H;a2:
B	D,m+0(FP)
A	I,G;A	H,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11612(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3
V
a3:A	60a,D;A	D,80(H)
V

TEXT ·Fn11618(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),G;A	G,60a;F-16(G),I;A	I,80(D);F-8(G),O;A$6,(H)(O*1);B	·_consts+464(SB),O;A(O)(H*1),O;A	I,W;A	O,(H)(W*1);B	·_consts+672(SB),O;A(O)(H*1),O;Q$32,O;A(O)(H*1),O;L	O,O;P	a0;R	H,H;T	a2;a0:Q$12,O;A(O)(H*1),O;L	O,O;P	a1;R	H,H;T	a2;a1:Q$4,O;A(O)(H*1),H;s$31,H;a2:
B	D,m+0(FP)
A	I,G;A	H,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11612(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3
V
a3:A	60a,D;A	D,80(H)
V

TEXT ·Fn11622(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;A	I,60a;F-16(I),O;A	O,80(D);F-8(I),W;A$775,(H)(W*1);A	O,W;A	G,(H)(W*1);B	·_consts+672(SB),W;A(W)(H*1),W;Q$32,W;A(W)(H*1),W;L	W,W;P	a0;R	H,H;T	a2;a0:Q$12,W;A(W)(H*1),W;L	W,W;P	a1;R	H,H;T	a2;a1:Q$4,W;A(W)(H*1),H;s$31,H;a2:
B	D,m+0(FP)
A	O,G;A	H,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11612(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3;R	D,D
A D,r0+16(FP)
V
a3:A	60a,G;A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn11630(SB),$40-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a4;a0:B	32(D),O;F-32(S),W;A	W,80(D);B	·_consts+680(SB),W;F	20(G),S;A(W)(O*1),Y;A	J,(O)(W*1);A(S)(O*1),W;Q$24,W;j	W,O;C(O),O;B	64(D),W;f	W,O;v	a3;B	56(D),W;n$4,O;B(W)(O*1),S;B	8(W)(O*1),H;B	Ty4(SB),J;f	S,J;P	a2
B	D,m+0(FP)
A	Y,28a;B(H),O;A	G,J;A	N,G;A	I,N;R	I,I;M	O
B	m+0(FP),O
K	40(O),$0;X	a1
V
a1:B	32(O),D;j	·_consts+680(SB),D;A	28a,G;A	G,(D);Q$32,80(O)
V
a2:B	S,D;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);a4:AA	D,D;T	a4

TEXT ·Fn11699(SB),$24-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a1;F	16(J),D;A(D)(H*1),D;F	32(D),J;A(J)(H*1),J;F	36(D),I;A(I)(H*1),I;Q$40,D;A(D)(H*1),D;F	8(G),N;A	D,(H)(N*1);F	4(G),N;A	I,(H)(N*1);A	G,G;A	J,(H)(G*1);L$65280,D;X	a0;A	J,D;AB(H)(D*1);a0:
V
a1:
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a2
V
a2:
V

TEXT ·Fn11721(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	28(J),H;j	32(D),H;K(H),$0;X	a0;B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;P	a1
V
a0:
A	G,l1+12(FP)
B D,(c);M ·gcasmFwdFn11437(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:B	32(G),G;F	16(D),H;A$5,(G)(H*1);F	8(D),H;B$0,(G)(H*1);A	D,H;B$94489280513,J;B	J,(G)(H*1);F	25(D),H;u$0,(G)(H*1)
A	l1+12(FP),H
F	8(H),J;A$262,(G)(J*1);A	H,H;A	D,(G)(H*1);B	·_consts+688(SB),H;A(G)(H*1),H;F	20(D),J;A	H,(G)(J*1);B	·_consts+696(SB),H;U(G)(H*1),H;Q$24,D;u	DL,(G)(D*1)
V

TEXT ·Fn11742(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a0;L	J,J;P	a7;T	a2;a0:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;P	a1
V
a1:
V
a2:R	J,J;a3:L	J,J;X	a5;F	4(J),D;A(D)(H*1),D;A	G,J;A	D,(H)(J*1);F	4(D),J;U(J)(H*1),J;AF$6,J;AD	a4;F	8(G),D;A$6,(H)(D*1)
V
a4:A	D,D;AB(H)(D*1);F	8(G),D;A$262,(H)(D*1)
V
a5:R	J,J;A$8548954,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a1
V
a6:A	I,J;a7:F	16(J),I;F	24(J),O;U(O)(H*1),O;A(I)(H*1),I;K	O,$8;X	aa;L	I,I;P	a9;F	12(J),I;A(H)(I*1),I;L	I,I;X	a8;A	I,O;U(H)(O*1),O;K	O,$1;P	a2;Q$12,I;A(H)(I*1),I;L	I,I;P	a2;a8:F	32(J),I;A(I)(H*1),I;L	I,I;P	a6;T	a2;a9:A	I,J;T	a3;aa:Q$16,I;A(I)(H*1),J;T	a3

TEXT ·Fn11829(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;A	J,G;U(G)(D*1),G;K	G,$2;P	a1;F	84(J),G;A(G)(D*1),G;L	G,G;X	a0;A	G,G;AB(D)(G*1);a0:F	72(J),G;A$0,(D)(G*1);F	36(J),G;A$0,(D)(G*1);a1:F	8(J),G;A(G)(D*1),G;L	G,G;X	a2;F	4(G),H;U(H)(D*1),H;AF$6,H;AI	a2;A	G,G;AB(D)(G*1);a2:
V

TEXT ·Fn11840(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),O;A	I,W;l	O,I;K	I,$65536;Ad	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(W),O;A	O,80(D);B	·_consts+704(SB),O;F	8(J),W;B(W)(I*1),S;A(O)(I*1),O;An	S,S;P	a0;A	O,60a;A	W,76a;B D,(c);A J,8a;M ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),I;A	76a,G;B(G)(I*1),S
A	l0+8(FP),J
A	60a,O;a0:F	16(O),W;A(I)(W*1),W;Q$12,O;A(O)(I*1),O;AE	S,O;F(W)(O*4),O;A	O,O;A(O)(I*1),O;K	O,$-1;X	a1;F(W)(O*1),Y;F	24(Y),Y;A	Y,Y;A(Y)(I*1),Y;Q	W,O;K	J,Y;X	a9;A	W,64a;B	S,80a;T	aa;a1:R	G,G;T	a4;a2:M Hp1(SB);a3:AA	D,D;T	a3;a4:L	G,G;X	a5;A	G,N;A(I)(N*1),N;F	9(N),O;U(I)(O*1),W;K	W,$1;P	a5;A	N,W;Q$4,N;j	I,N;C(N),N;B	64(D),S;A(I)(W*1),J;f	S,N;v	a8;B	56(D),I;n$4,N;B(I)(N*1),W;B	8(I)(N*1),H;B	Ty2(SB),I;f	W,I;P	a7;A	G,72a;A	O,76a;B(H),G;k$-32;M	G;k$32
B	m+0(FP),G
K	40(G),$0;P	a6;B	32(G),H;A	76a,J;u	AL,(H)(J*1);B	G,D;A	72a,G;a5:Q$32,80(D);L	G,G;Aa	CL;U	CL,D
A D,r0+16(FP)
V
a6:R	D,D
A D,r0+16(FP)
V
a7:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:A	O,G;T	a4;aa:F	16(O),Z;B(I)(Z*1),Z;f	Z,S;P	ab;L	Y,Y;X	ab;F	16(Y),Z;A(I)(Z*1),N;F	16(J),Z;A(I)(Z*1),Z;K	Z,N;P	ab;A	O,68a;F	20(Y),H;F	20(J),G;A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	ad;B	H,D
A	l0+8(FP),J
A	68a,O;A	64a,W;B	80a,S;ab:Q$12,O;A(O)(I*1),O;K	O,$-1;X	ac;F(O)(W*1),Y;F	24(Y),Y;A	Y,Y;A(I)(Y*1),Y;Q	W,O;K	J,Y;P	aa;T	a9;ac:R	G,G;T	a4;ad:B	H,D;A	68a,O;T	a9

TEXT ·Fn11957(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;j	·_consts+712(SB),H;C(H),H;B	64(G),I;f	I,H;v	a4;B	56(G),I;n$4,H;B(I)(H*1),O;B	8(I)(H*1),H;B	Ty8(SB),J;f	O,J;P	a3;B(H),I
A	l1+12(FP),J
A$1,N;A	D,O;B	G,D;A	O,G;k$-24;M	I;k$24
B	m+0(FP),I
K	40(I),$0;P	a0;A	D,52a
A	l0+8(FP),J
A	D,G
A	l2+16(FP),N
B	I,D;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11956(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;A	52a,J;F	4(J),H;A(H)(G*1),H;AF$6,H;AI	a1;A	J,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a1;AF$7,H;AI	a2;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:
V
a2:B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
V
a3:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);AA	D,D

TEXT ·Fn12029(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a0;B	32(D),G;T	a3;a0:R	D,D;a1:
A D,r0+16(FP)
V
a2:A	H,J;a3:F	16(J),H;F	24(J),I;U(I)(G*1),I;A(H)(G*1),H;K	I,$8;X	a6;L	H,H;P	a5;F	12(J),H;A(H)(G*1),H;L	H,H;X	a4;A	H,I;U(I)(G*1),I;K	I,$1;P	a0;Q$12,H;A(G)(H*1),H;L	H,H;P	a0;a4:F	32(J),H;A(H)(G*1),H;L	H,H;P	a2;T	a0;a5:A	H,D;T	a1;a6:Q$16,H;A(H)(G*1),D
A D,r0+16(FP)
V

TEXT ·Fn12374(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),I;A(I)(H*1),I;A	I,N;A(H)(N*1),N;F	4(I),O;A(O)(H*1),O;F	12(G),W;Q(H)(W*1),J;Q$8,I;A(H)(I*1),I;F	8(J),W;A	I,(H)(W*1);F	4(J),W;A	O,(H)(W*1);A	J,J;A	N,(H)(J*1);L$65280,I;X	a0;A	N,J;AB(H)(J*1);a0:F	28(G),D
A D,r0+16(FP)
V

TEXT ·Fn12393(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,W;B	W,64a;A	G,(H)(W*1);F	8(G),S;A(S)(H*1),S;F(S)(J*1),Y;F	8(Y),Y;A	Y,Y;U(Y)(H*1),Y;F(S)(J*1),Z;L	Y,Y;P	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	J,G;A	S,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn12090(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
B	64a,W;A$28089048,Z;a0:F	32(G),S;A(S)(H*1),S;F(S)(J*1),Y;F	8(Y),Y;A	Y,Y;U(H)(Y*1),d;F(S)(J*1),N;L	d,d;P	a1;A$1,(H)(Y*1);a1:F	16(J),H;A	G,I;A	J,O;A	H,J;A	Z,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn12390(SB)
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),G;B	64a,H;A(H)(G*1),D;Q$56,D
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn12484(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),I;A(I)(H*1),I;A	I,N;A(H)(N*1),N;F	4(I),O;A(O)(H*1),O;Q$4,J;A(J)(H*1),J;F	12(G),W;Q(H)(W*1),J;Q$8,I;A(H)(I*1),I;F	8(J),W;A	I,(H)(W*1);F	4(J),W;A	O,(H)(W*1);A	J,J;A	N,(H)(J*1);L$65280,I;X	a0;A	N,J;AB(H)(J*1);a0:F	28(G),D
A D,r0+16(FP)
V

TEXT ·Fn12535(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;B	I,48a;A	G,(H)(I*1);F	12(G),I;A(I)(H*1),I;Q	J,I;A	I,I;A(I)(H*1),I;F	4(G),N;A(N)(H*1),H;A	H,40a;F(H)(J*1),G;A	G,44a;A	I,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;X	a0;B	32(H),G;T	a3;a0:B	H,D;B D,(c);M ·gcasmFwdFn12079(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G
A	l0+8(FP),H
A	40a,I;F(I)(H*1),H;F	9(H),H;A	H,H;U(G)(H*1),H;L	H,H;X	a3;A	44a,H;A	H,H;A(G)(H*1),I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a3;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:B	32(G),G;a3:B	48a,H;A(G)(H*1),D;Q$28,D
A D,r0+16(FP)
V

TEXT ·Fn12554(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),O;A	I,W;l	O,I;K	I,$65536;AC	a0;M Hp1(SB);T	a4;a0:B	32(D),I;F-32(W),O;A	O,80(D);A	J,O;A	G,(I)(O*1);F	16(J),W;A(W)(I*1),W;F	8(G),S;A(I)(S*1),S;F	40(J),Y;F	16(G),Z;F	20(W),d;A(d)(I*1),d;Q$44,d;j	I,d;C(d),d;B	64(D),g;A(S)(I*1),G;A(Y)(I*1),S;A(Z)(I*1),I;f	g,d;v	a3;B	56(D),Y;n$4,d;B(Y)(d*1),Z;B	8(Y)(d*1),H;B	Ty5(SB),J;f	Z,J;P	a2
B	D,m+0(FP)
B	O,24a;B(H),O;F(S)(I*1),N;A	W,J;M	O
B	m+0(FP),I
K	40(I),$0;X	a1;R	D,D
A D,r0+16(FP)
V
a1:B	32(I),G;B	24a,H;A(H)(G*1),D;Q$32,80(I);Q$28,D
A D,r0+16(FP)
V
a2:B	Z,D;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);a4:AA	D,D;T	a4

TEXT ·Fn12573(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,W;B	W,72a;A	G,(H)(W*1);F	4(G),W;A(W)(H*1),W;F	8(G),S;A	S,68a;A(S)(H*1),H;Q	J,H;A$2,N;A	G,I;A	J,O;A	W,J;A	H,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn12572(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;A	68a,H;A(H)(G*1),H
A	l0+8(FP),I
F(I)(H*1),N;F	9(N),N;A	N,N;U(G)(N*1),N;Q	I,H;L	N,N;X	a2;A	H,H;A(G)(H*1),I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a2;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(G),G;a2:B	72a,H;A(G)(H*1),D;Q$28,D
A D,r0+16(FP)
V

TEXT ·Fn12641(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,W;B	W,72a;A	G,(H)(W*1);F	4(G),W;A(W)(H*1),W;F	8(G),S;A	S,68a;A(S)(H*1),H;Q	J,H;A$2,N;A	G,I;A	J,O;A	W,J;A	H,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn12640(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;A	68a,H;A(H)(G*1),H
A	l0+8(FP),I
F(I)(H*1),N;F	9(N),N;A	N,N;U(G)(N*1),N;Q	I,H;L	N,N;X	a2;A	H,H;A(G)(H*1),I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a2;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(G),G;a2:B	72a,H;A(G)(H*1),D;Q$28,D
A D,r0+16(FP)
V

TEXT ·Fn12643(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,W;B	W,72a;A	G,(H)(W*1);F	4(G),W;A	W,68a;A(W)(H*1),W;F	8(G),S;A(S)(H*1),H;Q	J,W;A$1,N;A	G,I;A	J,O;A	W,J;A	H,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn12640(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;A	68a,H;A(H)(G*1),H
A	l0+8(FP),I
F(I)(H*1),N;F	9(N),N;A	N,N;U(G)(N*1),N;Q	I,H;L	N,N;X	a2;A	H,H;A(G)(H*1),I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a2;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(G),G;a2:B	72a,H;A(G)(H*1),D;Q$28,D
A D,r0+16(FP)
V

TEXT ·Fn12717(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,W;B	W,72a;A	G,(H)(W*1);F	4(G),W;A(W)(H*1),W;F	8(G),S;A	S,68a;A(S)(H*1),H;Q	J,H;A$2,N;A	G,I;A	J,O;A	W,J;A	H,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn12716(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;A	68a,H;A(H)(G*1),H
A	l0+8(FP),I
F(I)(H*1),N;F	9(N),N;A	N,N;U(G)(N*1),N;Q	I,H;L	N,N;X	a2;A	H,H;A(G)(H*1),I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a2;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(G),G;a2:B	72a,H;A(G)(H*1),D;Q$28,D
A D,r0+16(FP)
V

TEXT ·Fn12739(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;A	G,(H)(I*1);F	40(J),O;A(O)(H*1),W;F	16(G),S;Q(H)(S*1),W;A	W,W;A(W)(H*1),W;L	W,W;P	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	I,64a;A	O,60a;A	S,56a;F	8(G),I;A(I)(H*1),I;A	I,O;A(O)(H*1),J;Q$16,I;A(I)(H*1),I;F	4(G),O;A(O)(H*1),N;A	I,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn12039(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),H;A	60a,G;A(G)(H*1),G;A	56a,J;Q(H)(J*1),G;A	G,G;A	D,(H)(G*1)
A	l1+12(FP),G
A	l0+8(FP),J
B	64a,I;A	D,W;a0:Q$12,G;A(G)(H*1),G;Q	J,G;A	G,G;A	W,(H)(G*1);A(H)(I*1),D;Q$28,D
A D,r0+16(FP)
V
a1:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn12949(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),I;A(I)(H*1),I;F(I)(J*1),N;A	N,N;A(H)(N*1),N;F(I)(J*1),O;F	4(O),O;A	O,O;A(H)(O*1),O;F	12(G),W;A(W)(H*1),W;F(W)(J*1),S;F(I)(J*1),I;F	8(I),I;A	I,I;A(H)(I*1),I;F(W)(J*1),Y;F	8(Y),Y;A	Y,Y;A	I,(H)(Y*1);F(W)(J*1),J;F	4(J),J;A	J,J;A	O,(H)(J*1);A	S,J;A	N,(H)(J*1);L$65280,I;X	a0;A	N,J;AB(H)(J*1);a0:F	28(G),D
A D,r0+16(FP)
V

TEXT ·Fn1296(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	G,H;j	32(D),H;U(H),H;K	H,$91;P	a0;A	G,J;A$93,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37989(SB);C 16a,D;A	D,H
B	m+0(FP),I
j	32(I),H;U(H),H;K	H,$93;A$0,G;AQ	D,G;L	G,G;P	a1;B	I,D;a0:A$9844351,J;B D,(c);A J,8a;M ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H
A	l0+8(FP),I
A	I,N;A	D,(H)(N*1);B	G,H
A	l1+12(FP),G
T	a2;a1:A	G,44a
A	l1+12(FP),J
F	1(J),H;A	G,N;l	J,N;F-1(N),G;B	I,D;A	H,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11472(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),I
A	l0+8(FP),N
A	N,O;A	D,(I)(O*1);A	44a,G;AB	G;a2:B	H,D;A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:B	32(G),G
A	l0+8(FP),H
Q$4,H;A	D,(G)(H*1)
V

TEXT ·Fn13044(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),O;A	O,80(D);A	J,O;B	O,64a;A	G,(H)(O*1);F	8(G),O;A(H)(O*1),O;A(O)(H*1),O;F	40(J),W;A(W)(H*1),I;F	12(G),W;Q$4,J;Q$-4,N;Q(H)(W*1),I;A	O,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn12109(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),G;L	D,D;P	a0;B	64a,J;A(J)(G*1),G;T	a1;a0:F	8(D),J;A$20,(G)(J*1)
A	l1+12(FP),G
Q$28,G;a1:A	60a,J;A	J,80(H);A	G,D
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn13143(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),I;A(I)(H*1),I;F(I)(J*1),N;A	N,N;B(H)(N*1),O;F	12(G),W;A(W)(H*1),W;F(W)(J*1),S;F(W)(J*1),W;F	8(W),W;A	W,W;A$4,(H)(W*1);A	S,W;B	O,(H)(W*1);B(H)(N*1),O;Af	1(O),W;f	O,W;AW	a0;F(I)(J*1),J;F	8(J),J;A	J,J;A$5,(H)(J*1);B$4890909195324358656,W;a0:B	W,(H)(N*1);F	28(G),D
A D,r0+16(FP)
V

TEXT ·Fn13145(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),I;A(I)(H*1),I;F(I)(J*1),N;A	N,N;B(H)(N*1),O;F	12(G),W;A(W)(H*1),W;F(W)(J*1),S;F(W)(J*1),W;F	8(W),W;A	W,W;A$4,(H)(W*1);A	S,W;B	O,(H)(W*1);B(H)(N*1),O;Af-1(O),W;f	O,W;AN	a0;F(I)(J*1),J;F	8(J),J;A	J,J;A$5,(H)(J*1);B$-4332462841530417152,W;a0:B	W,(H)(N*1);F	28(G),D
A D,r0+16(FP)
V

TEXT ·Fn13157(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(J),I;A(I)(H*1),I;F	12(I),N;A(H)(N*1),N;A(N)(H*1),N;F	8(G),O;A(O)(H*1),O;F(O)(O*1),O;F	6(O),O;C	O,O;A	G,W;B	O,G;s	G,N;L$3,N;X	a1
B	D,m+0(FP)
A	W,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn12494(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a0;R	D,D
A D,r0+16(FP)
V
a0:
A D,r0+16(FP)
V
a1:F	4(W),G;A(G)(H*1),G;F(J)(G*1),N;A	N,N;B(H)(N*1),N;F	12(W),O;A(H)(O*1),O;F(I)(O*1),S;F(J)(G*1),G;F	8(G),G;A	G,G;A(H)(G*1),G;F(O)(I*1),J;F	8(J),J;A	J,J;A	G,(H)(J*1);A	S,G;B	N,(H)(G*1);F	28(W),D
A D,r0+16(FP)
V

TEXT ·Fn13182(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	76(J),N;A(N)(I*1),N;L	N,N;X	a2;A	G,O;F	8(G),W;B	64(D),S;C	N,N;A(O)(I*1),J;A(W)(I*1),I;f	S,N;v	a5;B	56(D),O;n$4,N;B(O)(N*1),S;B	8(O)(N*1),H;B	Ty0(SB),N;f	S,N;P	a4
B	D,m+0(FP)
A	G,l1+12(FP)
A	W,28a;B(H),N;A	I,G;M	N
B	m+0(FP),I
K	40(I),$0;P	a3;L	D,D;P	a1;B	I,D;T	a2;a1:B	32(I),G;A	28a,H;Q	D,(G)(H*1)
A	l1+12(FP),H
Q$4,H;Q	D,(G)(H*1);B	I,D;a2:Q$32,80(D)
V
a3:
V
a4:B	S,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:AA	D,D;T	a6

TEXT ·Fn13222(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	G,I;A(I)(H*1),I;F	12(G),O;A(O)(H*1),O;Q$68,O;A(O)(H*1),O;K	O,I;X	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	H,64a;l	O,I;A	I,D;A$28,J;A D,(c);A J,4a;M Hp57(SB);C 8a,D;A	D,56a
A	l0+8(FP),J
F	52(J),G;B	64a,H;A(H)(G*1),G;L	G,G;X	a0;F	48(J),G;A	G,60a;A(G)(H*1),I;A	I,52a
A	l1+12(FP),I
A	I,(H)(G*1)
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn13220(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H;A	60a,I;A	52a,N;A	N,(H)(I*1);A	56a,D;a0:
A	l1+12(FP),J
A	D,G
B	m+0(FP),D
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn12105(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l1+12(FP),J
A	56a,G
A	l2+16(FP),N
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn12106(SB)
B	m+0(FP),H
K	40(H),$0;P	a2;a1:
V
a2:
V

TEXT ·Fn13229(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a2;F	16(J),I;A(H)(I*1),J;F	64(J),I;U(I)(H*1),I;L	I,I;P	a0;F	48(J),I;A(I)(H*1),I;L	I,I;X	a0;F	136(J),I;A(I)(H*1),I;L	I,I;P	a0;A	J,60a;B D,(c);A J,8a;M ·gcasmFwdFn13228(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),H;A	60a,I;F	204(I),O;U(O)(H*1),W;AE$4,W;u	R9B,(H)(O*1);A	I,J;a0:F	204(J),I;U(H)(I*1),H;AF$2,H;AI	a1;R	J,J;A$8708624,G;R	N,N;B D,(c);A J,8a;A G,12a;B N,16a;M ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;a1:
V
a2:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn13255(SB),$48-12
E
B m+0(FP),D
q	AL,(D);A$56,J;B D,(c);A J,8a;M ·gcasmFwdFn11474(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;L	D,D;X	a0;B	32(G),G;F	48(D),H;A$501,(G)(H*1);F	40(D),H;B$-9223372036854775808,J;B	J,(G)(H*1);F	20(D),H;B$0,(G)(H*1);F	16(D),H;A$23707240,(G)(H*1);F	8(D),H;B$-8589934584,J;B	J,(G)(H*1);A	D,H;B$30064771073,J;B	J,(G)(H*1);F	28(D),H;B$8,(G)(H*1);a0:
A D,r0+8(FP)
V
a1:R	D,D
A D,r0+8(FP)
V

TEXT ·Fn13508(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;Ad	a2
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A(N)(I*1),J;F	16(J),N;A(N)(I*1),N;L	N,N;Ad	a4;B	·_consts+720(SB),O;U(O)(I*1),O;A	N,W;AF$2,O;AI	a0;B	·_consts+728(SB),O;A(I)(O*1),O;B	·_consts+736(SB),S;A(S)(I*1),S;AE	N,S;F(O)(S*4),N;A	N,N;A(N)(I*1),N;K	N,$-1;P	aa;R	N,N;T	a9;a0:B	·_consts+744(SB),O;A(I)(O*1),O;f	O,W;v	a1;B	·_consts+728(SB),O;y$4,N;Q(I)(O*1),N;F	8(N),O;U(O)(I*1),O;L	O,O;P	a9;a1:R	G,G;T	a5;a2:M Hp1(SB);a3:AA	D,D;T	a3;a4:B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
Q$32,80(G)
V
a5:A	G,N;A(N)(I*1),N;Q$4,N;A(N)(I*1),I;L	I,I;X	a4;B	64(D),N;C	I,I;f	N,I;v	a8;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),I;f	O,I;P	a7;A	J,44a;B(H),G;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a6;A	44a,J;T	a4;a6:
V
a7:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:A	N,G;T	a5;aa:F(N)(O*1),S;F	16(S),S;A	S,S;B(I)(S*1),S;F(N)(O*1),Y;f	S,W;P	ab;F(N)(O*1),S;F	24(S),S;A	S,S;A(I)(S*1),S;L	S,S;X	ac;ab:F(N)(O*1),N;F	12(N),N;A	N,N;A(N)(I*1),N;K	N,$-1;P	aa;R	N,N;T	a9;ac:A	Y,G;T	a5

TEXT ·Fn13547(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;X	a1;K	G,J;X	a0;B	32(D),H;A	J,D;T	a3;a0:A$1,D;T	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:
A D,r0+16(FP)
V
a3:Q$8,J;A(J)(H*1),J;L	J,J;X	a4;K	G,J;P	a3;L	J,J;a4:X	a5;A$1,D;T	a2;a5:Q$8,G;A(G)(H*1),G;K	D,G;X	a6;L	G,G;P	a5;a6:L	G,G;Aa	CL;U	CL,D;T	a2

TEXT ·Fn13598(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;B$34359738369,N;B	N,(H)(I*1);F	16(J),I;A	I,36a;A	G,(H)(I*1);F	12(J),I;A$0,(H)(I*1);F	24(J),I;A$0,(H)(I*1);Q$280,G;A(G)(H*1),G;F	20(J),I;A	G,(H)(I*1);B D,(c);A J,8a;M ·gcasmFwdFn13595(SB)
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),D
A	l1+12(FP),G
Q$19,G;U(D)(G*1),G;AF$6,G;AD	a0;A	36a,G;A(G)(D*1),G;Q$24,G;A(G)(D*1),G;y$4,G
A	l0+8(FP),H
F(G)(H*1),G;F	40(G),G;A	G,G;B$0,(D)(G*1);a0:
V
a1:
V

TEXT ·Fn13611(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);B	·_consts+752(SB),N;U(I)(N*1),N;AF$2,N;AI	a3;B	·_consts+760(SB),N;A(N)(I*1),N;L	N,N;X	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
T	a2;a1:
A	l1+12(FP),G
A	l0+8(FP),J
a2:F	8(N),O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a6;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty6(SB),I;f	W,I;P	a5;A	N,28a;B(H),I;M	I
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),I;A	28a,N;A	N,N;A(N)(I*1),N;L	N,N;P	a1;a3:Q$32,80(D)
V
a4:
V
a5:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn13612(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);B	·_consts+752(SB),N;U(I)(N*1),N;AF$2,N;AI	a3;B	·_consts+768(SB),N;A(N)(I*1),N;L	N,N;X	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
T	a2;a1:
A	l1+12(FP),G
A	l0+8(FP),J
a2:F	8(N),O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a6;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty6(SB),I;f	W,I;P	a5;A	N,28a;B(H),I;M	I
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),I;A	28a,N;A	N,N;A(N)(I*1),N;L	N,N;P	a1;a3:Q$32,80(D)
V
a4:
V
a5:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn13624(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	72(J),H;A(H)(G*1),I;L	I,I;X	a2;A	H,36a;AF$0,I;AD	a0;B	·_consts+40(SB),N;A(G)(N*1),N;Q	N,I;A	I,I;A(G)(I*1),G;L	G,G;X	a2;T	a1;a0:A	I,G;a1:
B	D,m+0(FP)
A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn13315(SB)
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),D;A	36a,G;A(D)(G*1),H;AF$0,H;AI	a3;A$0,(D)(G*1);a2:
V
a3:B	·_consts+40(SB),G;A(D)(G*1),G;Q	H,G;A	G,G;A$0,(D)(G*1)
V
a4:
V

TEXT ·Fn13723(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);K	G,J;v	a0
B	D,m+0(FP)
A	J,H;y$4,J;B	32(D),I;Q	J,N;l	H,G;T	a2;a0:
V
a1:AG	G;Q$16,N;a2:F	9(N),H;A	H,H;U(I)(H*1),H;L	H,H;X	a3;A	N,H;A(I)(H*1),O;A(O)(I*1),W;F-1(W),S;A	S,(I)(O*1);K	W,$1;P	a3;A	N,36a;A	G,32a;A(I)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),I;A	32a,G;A	36a,N;a3:K	G,$1;P	a1;T	a0;a4:
V

TEXT ·Fn13759(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),I;L	G,G;X	a2;F	4(J),N;A(N)(I*1),O;L	O,O;AW	a2
A	G,l1+12(FP)
A	N,44a;R	H,H;T	a1;a0:
A	l1+12(FP),G
A	l0+8(FP),J
A	N,H;A	O,N;a1:F	12(J),O;A	J,W;B	64(D),S;C	G,Y;A(I)(O*1),O;A(W)(I*1),I;f	S,Y;v	a6;B	56(D),W;n$4,Y;B(W)(Y*1),S;B	8(W)(Y*1),W;B	Ty3(SB),Y;f	S,Y;P	a5;A	H,40a;B(W),G;Az	H,I;F(I)(O*1),J;B	W,H;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),I;A	40a,N;AB	N;A	44a,O;A(O)(I*1),W;K	W,N;AN	a0
A	l0+8(FP),J
a2:F	12(J),G;A(I)(G*1),H;L	H,H;X	a3;A	G,44a;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),I;A	44a,D;A$0,(I)(D*1)
A	l0+8(FP),J
a3:F	4(J),D;B$0,(I)(D*1)
V
a4:
V
a5:B	S,D;B	Y,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AA	D,D

TEXT ·Fn13767(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),J;A	J,52a;Q$-144,J;A	J,60a;B	32(D),H;B	H,64a;A	J,80(D);R	G,G;A$144,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
A	l0+8(FP),J
L	J,J;P	a0
B	m+0(FP),H
A	52a,J;A$-1,G;T	a6;a0:F	68(J),H;B	64a,I;A(I)(H*1),H;L	H,H;AC	a1;F	56(J),N;A(N)(I*1),N
B	m+0(FP),G
A	N,I;B	64a,H;T	a2;a1:
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn37920(SB);C 16a,D
B	m+0(FP),G
B	32(G),H
A	l0+8(FP),J
F	56(J),I;A(I)(H*1),I;L	D,D;X	a2;A	I,56a;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn37921(SB)
B	m+0(FP),D
B	32(D),H;B	D,G;A	56a,I;a2:L	I,I;AC	a3;j	·_consts+664(SB),H;A$8,(H);A$-1,I;a3:B	G,D;A	I,J;A	60a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn14066(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a7;L	D,D;X	a4;A	52a,J;A$-1,G;T	a6;a4:B	32(H),G;A	52a,J;F-120(J),I;A(I)(G*1),I;r$61440,I;K	I,$32768;X	a5;R	G,G;T	a6;a5:F-96(J),I;A(I)(G*1),G;a6:A	J,80(H);A	G,D
A D,r0+16(FP)
V
a7:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn1379(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,52a;F-16(N),I;A	I,80(D);F	28(J),O;A(H)(O*1),O;L	O,O;P	a1;F	16(J),O;A(O)(H*1),O;F-16(O),W;A	W,W;A(W)(H*1),W;L	W,W;P	a0;Q$16,O;A(O)(H*1),O;Q$4,O;A(O)(H*1),O;A	I,W;A	O,(H)(W*1);R	J,J;A$9202913,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;T	a2;a0:A	W,G;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn1773(SB)
B	m+0(FP),G
K	40(G),$0;P	a3;B	G,H;T	a2;a1:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;P	a3;B	G,H;a2:A	52a,D;A	D,80(H)
V
a3:
V

TEXT ·Fn13809(SB),$56-8
E
B m+0(FP),D
B	32(D),G;B	·_consts+776(SB),H;A(G)(H*1),H;L	H,H;P	a0
B	D,m+0(FP)
B	·_consts+784(SB),H;A(G)(H*1),J;B	·_consts+792(SB),H;A	J,(G)(H*1);AB	J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H;B	·_consts+776(SB),I;A	D,(H)(I*1);B	·_consts+784(SB),I;A(H)(I*1),N;K	N,$-1;X	a0;AB	N;B	·_consts+800(SB),I;A(I)(H*1),H;A	D,J;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);a0:
V
a1:
V

TEXT ·Fn13811(SB),$48-8
E
B m+0(FP),D
B	32(D),G;R	H,H;T	a1;a0:AB	H;a1:B	·_consts+808(SB),I;F(I)(H*4),I;A	I,I;A(G)(I*1),I;L	I,I;X	a4;A	H,36a;T	a3;a2:A	H,I;a3:F	16(I),H;A(G)(H*1),G;A	G,32a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	32a,H;L	H,H;P	a2;A	36a,H;a4:B	·_consts+808(SB),I;F(I)(H*4),I;A	I,I;A$0,(G)(I*1);K	H,$1023;P	a0;B	·_consts+816(SB),D;B$0,(G)(D*1)
V

TEXT ·Fn13832(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(G),I;U(I)(H*1),I;K	I,$10;P	a0;A	G,O;A(O)(H*1),G;F	16(G),O;U(O)(H*1),I;Q$8,G;a0:
B	D,m+0(FP)
U	SIB,I;K	I,$8;P	a3;A	G,I;A(I)(H*1),I;F-48(J),O;U(O)(H*1),O;A	I,W;s$3,I;AF$2,O;AI	a1;F-40(J),O;A(H)(O*1),O;F-44(J),S;A(S)(H*1),S;AE	I,S;F(O)(S*4),S;A	S,S;A(S)(H*1),S;K	S,$-1;P	a8;R	I,I;T	a7;a1:F-36(J),O;A(H)(O*1),O;f	O,I;v	a2;F-40(J),O;y$4,I;Q(H)(O*1),I;F	8(I),O;U(O)(H*1),H;L	H,H;P	a7;a2:R	G,G;T	a5;a3:A$8521776,J;R	G,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn13878(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a4:
V
a5:L	G,G;X	a6;F-56(J),G;AE$1,G;A	W,J;A$1,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13817(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;a6:
V
a7:A	I,G;T	a5;a8:F(S)(O*1),Y;F	16(Y),Y;A	Y,Y;B(H)(Y*1),Y;F(S)(O*1),Z;f	Y,I;P	a9;F(S)(O*1),Y;F	24(Y),Y;A	Y,Y;A(H)(Y*1),Y;L	Y,Y;X	aa;a9:F(S)(O*1),S;F	12(S),S;A	S,S;A(S)(H*1),S;K	S,$-1;P	a8;R	I,I;T	a7;aa:A	Z,G;T	a5

TEXT ·Fn13874(SB),$64-8
E
B m+0(FP),D
B	32(D),H;B	·_consts+824(SB),O;u$0,(H)(O*1);B	·_consts+832(SB),O;A(O)(H*1),O;L	O,O;X	a0
B	D,m+0(FP)
B	·_consts+840(SB),W;A(W)(H*1),W;T	a2;a0:
V
a1:B	32(D),S;F-1(H),O;A	52a,W;Q$4,W;B	S,H;a2:A	W,52a;A	O,48a;A	W,O;A(O)(H*1),O;A	O,W;A(W)(H*1),J;F	8(O),W;A(W)(H*1),G;F	4(O),W;A(W)(H*1),N;Q$12,O;A(O)(H*1),I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn13865(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A	48a,H;K	H,$1;P	a1;T	a0;a3:
V

TEXT ·Fn13899(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,56a;Q$-16,G;A	G,60a;A	G,80(D);A$24,J;B D,(c);A J,8a;M ·gcasmFwdFn11413(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a0;B	32(G),H;F	20(D),O;AK$49,(H)(O*1);F	16(D),O;A$1,(H)(O*1);F	8(D),O;B$0,(H)(O*1);A	D,O;B$644245094401,W;B	W,(H)(O*1);A	56a,O;Q$-8,O;A$262,(H)(O*1);A	60a,I;A	I,O;A	D,(H)(O*1);B	G,D
A	l0+8(FP),J
A$8550424,G;A$14,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn13293(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:A	56a,D;A	D,80(H)
V

TEXT ·Fn13921(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	·_consts+848(SB),I;A(I)(H*1),I;F	224(I),O;A(O)(H*1),O;L	O,O;X	a1;F	60(I),W;A(W)(H*1),S;F(G)(S*1),Y;Q$228,I;A(I)(H*1),N;K	N,Y;Ay	Y,N;l	S,N;L	N,N;X	a0;B	H,56a;A	W,52a;A	N,48a;F(S)(O*1),G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);B	56a,H;A	48a,N;A	52a,W;a0:Q	N,(H)(W*1);T	a2;a1:R	N,N;a2:A	N,D
A D,r0+16(FP)
V

TEXT ·Fn13927(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;F-16(I),O;A	O,80(D);F-4(I),O;A$0,(H)(O*1);B	·_consts+856(SB),W;A(H)(W*1),W;K	W,J;Ad	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,56a;A	O,60a;F-8(I),O;A	N,(H)(O*1);F-4(I),J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13849(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),H;A	60a,I;A(I)(H*1),G;L	G,G;P	a0;A	56a,I;T	a3;a0:
A	l0+8(FP),J
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn13926(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	60a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:B	G,D;A	56a,I;a3:A	I,80(D)
V

TEXT ·Fn13987(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;X	a0
B	D,m+0(FP)
A	G,l1+12(FP)
B	32(D),H;j	·_consts+864(SB),H;A(H),I;A	I,60a;T	a2;a0:R	D,D
A D,r0+16(FP)
V
a1:A	64a,W;F(W)(D*1),J;B	H,D;A	60a,I;A	O,G;a2:A	G,68a;A	J,64a;K	G,$16384;A$16384,H;A	G,N;CMOVLCC	H,N;A$1,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a4;L	D,D;X	a3;A	68a,O;l	D,O;L	O,O;P	a1
A	l1+12(FP),D
A D,r0+16(FP)
V
a3:B	H,D;B D,(c);M ·gcasmFwdFn10920(SB)
B	m+0(FP),G
K	40(G),$0;P	a4
A	l1+12(FP),D
A	68a,G;l	G,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn13991(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	·_consts+872(SB),I;B(H)(I*1),N;B	·_consts+880(SB),I;BA(H)(I*1),N;K	G,N;Ak	G,N;L	N,N;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,56a;R	G,G;T	a2;a0:R	D,D
A D,r0+16(FP)
V
a1:B	H,D
A	l0+8(FP),J
A	I,G;a2:A	G,60a;F(G)(J*1),H;A	N,I;l	G,I;R	J,J;A	H,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn14034(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;AW	a3;A	60a,I;Q	D,I;A	56a,N;K	N,I;AH	a1;T	a4;a3:A	60a,I;a4:A	I,D
A D,r0+16(FP)
V
a5:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn14037(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;L	J,J;Ad	a2;B	·_consts+888(SB),Y;A(Y)(H*1),Y;K	Y,J;AW	a2;B	·_consts+896(SB),Y;A(Y)(H*1),Y;L	Y,Y;X	a2;F(J)(J*4),Z;F(Y)(Z*4),d;A	d,d;A(d)(H*1),d;L	d,d;AC	a1;F(Y)(Z*4),Y;F	8(Y),Y;A	Y,Y;U(Y)(H*1),Y;K	Y,$1;X	a0;A	J,d;T	a1;a0:B	·_consts+664(SB),Y;A$8,(H)(Y*1);A$-1,d;a1:A	d,J;a2:L	J,J;Ad	a8
B	D,m+0(FP)
B	·_consts+904(SB),Y;A(Y)(H*1),Y;K	Y,J;AW	a3;B	·_consts+912(SB),Y;F(J)(J*2),Z;y$2,Z;Q(H)(Y*1),Z;A	Z,Y;U(Y)(H*1),Y;K	Y,$1;X	a6;a3:A	80(D),I;A	I,92a;F-16(I),O;A	O,80(D);F-4(I),O;A	N,(H)(O*1);F-8(I),O;A	G,(H)(O*1);F-8(I),G;Q$-12,I;A$1,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37750(SB);C 24a,D
B	m+0(FP),H
B	32(H),O;L	D,D;X	a4;B	·_consts+664(SB),G;K	D,$76;A$8,J;AQ	J,D;A	D,(O)(G*1);A	92a,G;A$-1,J;T	a5;a4:A	92a,G;F-12(G),J;A(J)(O*1),J;a5:A	G,80(H);A	J,D
A D,r0+24(FP)
V
a6:A	N,I;R	O,O;A	O,W;A	O,S;A	G,N;A	J,G;A	Z,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;M ·gcasmFwdFn14036(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;X	a7;R	D,D
A D,r0+24(FP)
V
a7:
A D,r0+24(FP)
V
a8:A$-1,D
A D,r0+24(FP)
V

TEXT ·Fn14136(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A$28151224,G;T	a1;a0:A	N,G;a1:A	G,I;A(I)(H*1),N;F	16(N),O;K	J,O;A$0,O;t	N,O;L	O,O;P	a0;L	N,N;P	a2;A$28,D;T	a3;a2:
B	D,m+0(FP)
A	N,44a;A	N,O;A(O)(H*1),O;A	O,(H)(I*1);F	4(N),I;A(I)(H*1),G;B	120(D),H;B	128(D),I;B	432(H),H;B	D,J;B	I,D;k$-16;M	H;k$16;A	D,40a
B	m+0(FP),D
A	44a,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB);A	40a,H;L	H,H;X	a4
B	m+0(FP),G
B	32(G),G;A	H,D;B	G,H;a3:j	·_consts+664(SB),H;A	D,(H)
V
a4:
V

TEXT ·Fn14143(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),J;A	J,68a;Q$-128,J;A	J,76a;A	J,80(D);R	G,G;A$128,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
B	m+0(FP),D
R	J,J;A	76a,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn14127(SB);C 24a,D
B	m+0(FP),J
K	40(J),$0;P	a1;B	120(J),H;B	128(J),D;B	408(H),H
A	l0+8(FP),G
A	l1+12(FP),N
A	l2+16(FP),I
k$-32;M	H;k$32;L	D,D;X	a4;K	D,$27;X	a0
B	m+0(FP),G
B	32(G),H;T	a3;a0:A	D,72a
B	m+0(FP),D
A	76a,J;R	G,G;A$128,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
B	m+0(FP),D
R	J,J;A	76a,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn14127(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:B	32(H),G;A	72a,D;B	G,J;B	H,G;B	J,H;a3:j	·_consts+664(SB),H;A	D,(H);A$-1,D;T	a5;a4:
B	m+0(FP),G
a5:A	68a,H;A	H,80(G)
A D,r0+24(FP)
V

TEXT ·Fn14178(SB),$64-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
B	32(D),H;A	G,I;A(H)(I*1),I;L	I,I;P	a0;A	J,I;A$0,(H)(I*1);F	8(J),I;A$0,(H)(I*1);F	4(J),I;A(I)(H*1),N;L	N,N;AW	a1;y$2,N;L	N,N;X	a1;F	12(J),I;A(I)(H*1),J;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);T	a1;a0:
B	D,m+0(FP)
C	I,H;B	N,I;AS$1,N;B	D,O;B$-7905747460161236406,D;B	H,W;MULQ	N;AS$3,H;Af(W)(H*1),H;Af-76695842(H),H;f	H,$-76695844;v	a3;B	O,D;A	J,N;A	G,J;B	I,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31619(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;P	a2;a1:
V
a2:K	D,$-2;X	a4;B	H,O;a3:B	O,D;B D,(c);M ·gcasmFwdFn14151(SB)
B	m+0(FP),G
K	40(G),$0;P	a5;M Hp1(SB);T	a7;a4:B	H,D;A$9722699,J;B D,(c);A J,8a;M ·gcasmFwdFn14149(SB)
B	m+0(FP),G
K	40(G),$0;P	a5;M Hp1(SB);T	a6;a5:
V
a6:T	a6;a7:T	a7

TEXT ·Fn1418(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),O;j	·_consts+48(SB),O;C(O),O;B	64(D),W;f	W,O;v	a4;B	56(D),W;n$4,O;B(W)(O*1),S;B	8(W)(O*1),H;B	Ty2(SB),O;f	S,O;P	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
B(H),G;A$80,J;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,52a;B	32(G),H;B	H,56a;A	D,J;A$80,N;B	G,D;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);A	52a,H;Q$4,H;B	56a,I;A$12,(I)(H*1)
B	m+0(FP),D
A	l1+12(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a0;B	32(H),G;A	52a,I;Q$8,I;A	D,(G)(I*1);B	H,D
A	l2+16(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a0;B	32(G),H;A	52a,I;Q$52,I;A	D,(H)(I*1);B	G,D
A	l3+20(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+24(FP)
V
a1:B	32(G),G;A	52a,H;F	56(H),J;A	D,(G)(J*1)
A	l0+8(FP),J
L	J,J;X	a2;F	20(H),I;A	J,(G)(I*1);Q$32,J;A(G)(J*1),J;F	32(H),I;A	J,(G)(I*1);a2:A	H,D
A D,r0+24(FP)
V
a3:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);AA	D,D

TEXT ·Fn14217(SB),$112-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);R	G,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37854(SB);C 16a,D;L	D,D;P	a0;R	D,D;T	a4;a0:
B	m+0(FP),H
B	32(H),I;A	D,N;B	N,96a;U(N)(I*1),O;K	O,$67;P	a1;F	1(D),O;U(O)(I*1),I;L	I,I;P	a1;R	D,D;T	a4;a1:A	D,72a;A	D,J;A$9174115,G;B	H,D;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;X	a3
B	m+0(FP),D
B	32(D),G;B	96a,H;U(G)(H*1),I;L	I,I;X	a2;A	72a,N;F	1(N),O;A$9370347,J;T	ag;a2:R	G,G;A$9370347,J;T	a5;a3:R	D,D;a4:
A D,r0+16(FP)
V
a5:A	J,52a;A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,84a;A	52a,G;A	G,G
B	m+0(FP),D
j	32(D),G;U(G),J;B D,(c);A J,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	84a,G;K	D,G;X	a7
B	m+0(FP),D
B	32(D),G;B	96a,H;U(G)(H*1),H;L	H,H;X	a6;A	72a,I;F	1(I),N;A$9367171,J;T	ab;a6:R	G,G;A$9367171,H;T	a8;a7:R	D,D;T	a4;a8:A	H,48a;A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,76a;A	48a,G;A	G,G
B	m+0(FP),D
j	32(D),G;U(G),J;B D,(c);A J,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	76a,G;K	D,G;P	a9;R	D,D;T	a4;a9:
B	m+0(FP),D
A	72a,J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn14213(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a4;R	D,D
A D,r0+16(FP)
V
aa:AB	N;A	O,J;ab:A	J,O;U(G)(O*1),O;L	O,O;X	ae;K	H,O;X	ac;A	J,60a;A	O,92a;A	N,40a;A	H,56a;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,80a
B	m+0(FP),D
A	92a,J;B D,(c);A J,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	80a,G;K	D,G;P	ad
B	m+0(FP),D
B	32(D),G;A	60a,J;A	72a,I;A	40a,N;ac:A	N,H;U(G)(H*1),H;F	1(J),O;L	H,H;P	aa;R	G,G;A	O,H;T	a8;ad:
B	m+0(FP),D
A	56a,G;A	60a,H;T	a8;ae:A	H,G;A	J,H;T	a8;af:AB	O;A	W,J;ag:A	J,W;U(G)(W*1),W;L	W,W;X	aj;K	I,W;X	ah;A	J,68a;A	W,92a;A	O,44a;A	I,64a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,88a
B	m+0(FP),D
A	92a,J;B D,(c);A J,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	88a,G;K	D,G;P	ai
B	m+0(FP),D
B	32(D),G;B	96a,H;A	68a,J;A	72a,N;A	44a,O;ah:A	O,I;U(G)(I*1),I;F	1(J),W;L	I,I;P	af;R	G,G;A	W,J;T	a5;ai:
B	m+0(FP),D
A	64a,G;A	68a,J;T	a5;aj:A	I,G;T	a5

TEXT ·Fn14280(SB),$72-8
E
B m+0(FP),D
B	32(D),H;B	·_consts+864(SB),O;B	·_consts+920(SB),W;A(W)(H*1),N;A(O)(H*1),J;L	N,N;X	a0;A	J,60a;B	·_consts+928(SB),O;A(O)(H*1),H;A$1,G;A	J,I;A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;j	·_consts+920(SB),G;A$0,(G);A	60a,J;a0:B D,(c);A J,8a;M ·gcasmFwdFn37926(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),H;j	·_consts+104(SB),H;A(H),G;A	G,56a;A$7,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37942(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a1;A	56a,J;B D,(c);A J,8a;M ·gcasmFwdFn37926(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1
V
a1:
V

TEXT ·Fn14316(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;B	I,64a;A(I)(H*1),O;L	O,O;P	a0;A$4,S;T	a1;a0:F	16(O),W;A(W)(H*1),W;F	4(W),S;F	4(J),Y;A(H)(Y*1),Y;K	Y,S;AH	a2;a1:
B	D,m+0(FP)
A	S,60a;A	S,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13743(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),H;B	64a,D;A(D)(H*1),O;F	16(O),G;A(G)(H*1),W
A	l1+12(FP),G
B	D,I;A	60a,S;a2:F(O)(W*1),D;F	20(D),D;A	D,D;A	G,(H)(D*1);A(H)(I*1),D;Q$16,D;A	S,(H)(D*1)
V
a3:
V

TEXT ·Fn14317(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
B	32(D),H;A	J,I;B	I,64a;A(I)(H*1),O;L	O,O;P	a0;A$8,S;T	a1;a0:F	16(O),W;A(W)(H*1),W;F	8(W),S;F	4(J),Y;A(H)(Y*1),Y;K	Y,S;AH	a2;a1:
B	D,m+0(FP)
A	S,60a;A	S,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13743(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),H;B	64a,D;A(D)(H*1),O;F	16(O),G;A(G)(H*1),W
B	l1+16(FP),G
B	D,I;A	60a,S;a2:F(O)(W*1),D;F	20(D),D;A	D,D;B	G,(H)(D*1);A(H)(I*1),D;Q$16,D;A	S,(H)(D*1)
V
a3:
V

TEXT ·Fn1436(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	J,J;P	a0;R	I,I;T	a2;a0:A	J,I;A(I)(H*1),I;L	I,I;P	a1;R	I,I;T	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
L	I,I;X	ad
A	G,l1+12(FP)
F	4(J),N;A(N)(H*1),N;L	N,N;P	a3;R	H,H;T	ac;a3:Q$24,N;U(H)(N*1),N;K	N,$2;X	a4;R	H,H;T	ac;a4:F	32(I),N;A(N)(H*1),N;L	N,N;P	a5;R	H,H;T	ac;a5:Q$4,N;A(N)(H*1),N;K	N,$13;X	a6;R	H,H;T	ac;a6:F	36(I),N;A(N)(H*1),N;L	N,N;P	a7;R	H,H;T	ac;a7:F	16(N),O;A(O)(H*1),W;B	·_consts+56(SB),S;A(S)(H*1),S;K	S,W;P	a8;A$1,H;T	ac;a8:L$1,W;A$0,Y;t	Y,W;L	W,W;X	a9;R	H,H;T	ac;a9:A	I,48a;A	O,52a;A	S,44a;F	8(N),I;A(I)(H*1),J;A	S,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn15581(SB);C 16a,D;L	D,D;P	aa
B	m+0(FP),D
A	l1+12(FP),G
A	48a,I;R	H,H;T	ac;aa:
B	m+0(FP),D
B	32(D),H;A	52a,I;A(I)(H*1),N;L	N,N;X	ab
A	l1+12(FP),G
A	48a,I;A$1,H;T	ac;ab:A	44a,N;A	N,(H)(I*1)
A	l1+12(FP),G
A	48a,I;A$1,H;ac:A	I,J;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1589(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	ae;B	32(H),G
A	l1+12(FP),H
A	H,J;A	D,(G)(J*1);F	4(D),J;A(J)(G*1),J;Q$8,H;L$64,J;A$262,J;A$6,I;t	I,J;A	J,(G)(H*1);R	D,D
A D,r0+16(FP)
V
ad:A$11,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;X	af;ae:R	D,D
A D,r0+16(FP)
V
af:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn1439(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	J,J;P	a0;R	O,O;T	a2;a0:A	J,O;A(O)(H*1),O;L	O,O;P	a1;R	O,O;T	a2;a1:A	O,O;A(O)(H*1),O;a2:
B	D,m+0(FP)
L	O,O;X	a4;F	4(J),W;A(W)(H*1),W;L	W,W;X	a3;Q$8,W;A(W)(H*1),S;K	S,$-1;X	a3;AB	S;A	S,(H)(W*1);a3:A	G,W;A(H)(W*1),I;Q$20,I;A	O,J;R	G,G;A$8549002,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn1785(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;A$-1,D;A$0,G;t	G,D
A D,r0+16(FP)
V
a4:A$11,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;X	a6;a5:R	D,D
A D,r0+16(FP)
V
a6:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn14428(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),N;A	96(D),I;A	N,O;l	I,O;K	O,$65536;AC	a0;M Hp1(SB);T	a6;a0:
B	D,m+0(FP)
B	32(D),I;F-16(N),O;A	O,80(D);B	·_consts+936(SB),W;A(W)(I*1),W;L	W,W;X	a1;B	64(D),I;C	W,O;f	I,O;v	a5;B	56(D),I;n$4,O;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),J;f	W,J;P	a4;A	N,60a;B(H),I;A	G,J;k$-32;M	I;k$32
B	m+0(FP),G
K	40(G),$0;P	a2;A	60a,D;A	D,80(G)
V
a1:A	O,H;A	G,(I)(H*1);B	·_consts+104(SB),H;A(H)(I*1),J;A$9740230,G;A	O,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37939(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a2;A$2,J;B D,(c);A J,8a;M ·gcasmFwdFn37793(SB)
B	m+0(FP),G
K	40(G),$0;P	a2;M Hp1(SB);T	a3;a2:
V
a3:T	a3;a4:B	W,D;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn14434(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a4;a0:B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A(N)(I*1),O;F	4(J),W;A	O,S;A(S)(I*1),S;Q$8,S;j	I,S;C(S),S;B	64(D),Y;A(W)(I*1),G;f	Y,S;v	a3;B	56(D),I;n$4,S;B(I)(S*1),Y;B	8(I)(S*1),H;B	Ty6(SB),I;f	Y,I;P	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B	N,32a;A	W,28a;B(H),I;A	O,J;M	I
B	m+0(FP),I
K	40(I),$0;X	a1
V
a1:B	32(I),D;A	28a,G;B$0,(D)(G*1)
A	l0+8(FP),G
Q$12,G;B$0,(D)(G*1);B	32a,G;A(G)(D*1),H;L	H,H;A$27832196,J;t	H,J;A	J,(D)(G*1);Q$32,80(I)
V
a2:B	Y,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);a4:AA	D,D;T	a4

TEXT ·Fn14444(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;j	H,I;AO(I),I;K	I,$127;v	a0;A	I,D;T	a2;a0:B	·_consts+944(SB),N;F(N)(I*4),N;A	N,N;A(N)(H*1),N;AF$6,N;AI	a1;A	I,D;T	a2;a1:F	32(I),N;A	I,D;A	N,I;a2:A	G,N;j	H,N;AO(N),N;K	N,$127;AH	a3;B	·_consts+944(SB),O;F(O)(N*4),O;A	O,O;A(O)(H*1),O;AF$6,O;AD	a3;Q$32,N;a3:K	N,I;X	a5;a4:A	J,J;j	H,J;AO(J),J;A	G,G;j	H,G;AO(G),G;K	G,J;A$-1,D;A$1,G;AR	G,D
A D,r0+16(FP)
V
a5:U	AL,I;L	I,I;X	aa;AB	J;A	J,I;j	H,I;AO(I),I;K	I,$127;v	a6;A	I,D;T	a8;a6:B	·_consts+944(SB),N;F(N)(I*4),N;A	N,N;A(N)(H*1),N;AF$6,N;AI	a7;A	I,D;T	a8;a7:F	32(I),N;A	I,D;A	N,I;a8:AB	G;A	G,N;j	H,N;AO(N),N;K	N,$127;AH	a9;B	·_consts+944(SB),O;F(O)(N*4),O;A	O,O;A(O)(H*1),O;AF$6,O;AD	a9;Q$32,N;a9:K	N,I;X	a5;T	a4;aa:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn14475(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;Q$68,J;A(J)(H*1),J;F	112(J),I;A(I)(H*1),I;F-1(I),N;L	N,N;Ad	a0;Q$104,J;Q$28,G;A	I,N;y$4,N;Q(H)(J*1),N;A(G)(H*1),G;F-12(N),J;T	a3;a0:R	D,D;a1:
A D,r0+16(FP)
V
a2:Q$-16,J;a3:A	J,N;A(H)(N*1),N;K	N,G;X	a4;AG	I;L	I,I;AN	a2;R	D,D;T	a1;a4:A$1,D;T	a1

TEXT ·Fn145(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);B D,(c);A J,8a;M ·gcasmFwdFn13540(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),H
A	l0+8(FP),J
F-8(J),I;A	I,I;U(I)(H*1),I;K	I,$1;P	a4;A	D,I;A(H)(I*1),N;K	N,$2;AI	a1;F	4(D),O;U(O)(H*1),O;AF$6,O;AI	a0;AG	N;A	N,(H)(I*1);a0:A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn13279(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),H
A	l0+8(FP),J
F	24(J),I;A	D,(H)(I*1);a1:A	D,44a;Q$-16,J;A	D,H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn263(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:A	44a,D;a4:
A D,r0+16(FP)
V

TEXT ·Fn14539(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	120(J),I;A(I)(H*1),I;L	I,I;X	a1
B	D,m+0(FP)
F	264(J),I;A(I)(H*1),I;L	I,I;X	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
F	32(G),I;A(I)(H*1),G;A$8430844,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn14674(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),O
A	l1+12(FP),G
F	20(G),W;A(W)(O*1),W;L	W,W;P	a7;T	a3;a0:A$8430844,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn14676(SB)
B	m+0(FP),H
K	40(H),$0;P	a2;a1:
V
a2:
V
a3:R	J,J;a4:L	J,J;X	a5;A	J,G;A	D,N;B	H,D
A	l0+8(FP),J
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn14637(SB)
B	m+0(FP),H
K	40(H),$0;P	a2;T	a6;a5:
A	l0+8(FP),J
A$8549002,N;A	D,I;B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn14630(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;a6:
V
a7:F	4(W),S;A(S)(O*1),S;L	S,S;X	a8;A	S,S;A(S)(O*1),S;K	S,$26;X	a9;a8:A	W,W;A(W)(O*1),W;L	W,W;P	a7;T	a3;a9:A	W,J;T	a4

TEXT ·Fn14697(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;A	96(D),I;A	H,N;l	I,H;B	32(D),I;K	H,$65536;Ad	a0;F-32(N),H;A	H,80(D);L	G,G;X	a2
B	D,m+0(FP)
A	J,l0+8(FP)
T	a4;a0:M Hp1(SB);a1:AA	D,D;T	a1;a2:Q$32,80(D)
V
a3:A	H,G;a4:F	44(G),H;A(I)(H*1),N;K	N,$8;P	a5;A$4,(I)(H*1);a5:F	8(G),H;F	12(G),N;A(I)(N*1),N;A(H)(I*1),H;L	N,N;X	a6;A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;Ad	a7;A	H,36a;F-32(S),O;A	O,80(D);T	a9;a6:L	H,H;P	a3;T	a2;a7:M Hp1(SB);a8:AA	D,D;T	a8;a9:F	44(N),O;A(I)(O*1),W;K	W,$8;P	aa;A$4,(I)(O*1);aa:F	8(N),O;Q$12,N;A(I)(N*1),G;A(O)(I*1),N;L	G,G;X	ab;A	N,32a;B D,(c);A J,8a;A G,12a;M ·Fn14697(SB)
B	m+0(FP),D
B	32(D),I;A	36a,H
A	l0+8(FP),J
A	32a,N;ab:L	N,N;P	a9;Q$32,80(D);T	a6

TEXT ·Fn14721(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	8(G),H;j	32(D),H;A(H),G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn14716(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l1+12(FP),I
Q$12,I;A(I)(H*1),G
A	l0+8(FP),J
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn14716(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),I;B	·_consts+952(SB),N
A	l0+8(FP),O
Q	O,N;A(N)(I*1),J
A	l1+12(FP),N
F	20(N),W;A	J,S;A(S)(I*1),S;Q$8,S;j	I,S;C(S),S;B	64(D),Y;A(W)(I*1),G;f	Y,S;v	a7;B	56(D),I;n$4,S;B(S)(I*1),W;B	8(S)(I*1),H;B	Ty6(SB),I;f	W,I;P	a6;B(H),I;k$-16;M	I;k$16
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),I;B	·_consts+952(SB),N
A	l0+8(FP),O
Q	O,N;A(N)(I*1),J
A	l1+12(FP),N
F	24(N),W;A	J,S;A(S)(I*1),S;Q$8,S;j	I,S;C(S),S;B	64(D),Y;A(W)(I*1),G;f	Y,S;v	a5;B	56(D),I;n$4,S;B(S)(I*1),W;B	8(S)(I*1),H;B	Ty6(SB),I;f	W,I;P	a4;B(H),I;k$-16;M	I;k$16
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),I;B	·_consts+952(SB),N
A	l0+8(FP),O
Q	O,N;A(N)(I*1),J;A	J,N;A(N)(I*1),N;Q$8,N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a3;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty6(SB),I;f	O,I;P	a2;B(H),I
A	l1+12(FP),G
k$-16;M	I;k$16
B	m+0(FP),I
K	40(I),$0;X	a1;a0:
V
a1:
V
a2:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);a4:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);AA	D,D

TEXT ·Fn14806(SB),$192-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
q	AL,(D);A	N,H;l	G,N;L	W,W;P	af;K	N,$8;AI	ae;B	32(D),W;A	S,Y;U(Y)(W*1),Y;A	O,Z;Az	Y,O;s$3,O;Q$8,O;Q$-4,H;K	N,O;BE	DIB;U	DIB,N;K	Y,$12;BD	R8B;U	R8B,O;L	N,O;P	a3;A	Z,N;r$-2147483647,Z;K	Z,$1;X	a0;A	N,D;A	G,O;R	Z,Z;R	Y,Y;T	a1;a0:F(N)(I*1),Y;F-1(Y),Y;A	Y,Y;U(W)(Y*1),Y;F(S)(Y*4),Y;F	4(Y),Y;A	Y,Y;A(W)(Y*1),Y;A	Y,Z;r$-256,Y;U	R12B,d;A	G,g;F-32(d),D;AZ	D;C	D,D;A	G,O;B	D,G;A	Y,D;s	G,Y;A	Y,(W)(g*1);s$3,d;F(O)(d*1),G;F-1(N),Y;r$7,Z;K	H,G;Ak	H,G;A	Y,N;A	D,Y
A	l4+24(FP),D
a1:L$3,N;X	a2;A	G,76a;F(N)(I*1),d;F-1(d),d;A	d,d;U(W)(d*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;F(N)(I*1),g;F-2(g),g;A	g,g;U(W)(g*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;C	d,D;B	D,G;s	G,Y;AE	d,Y;C	g,G;s	G,Y;A	g,D;r$-256,g;AE	g,Y;A	Y,112a;Q	Z,d;F(d)(D*1),Z;U	R12B,d;A	76a,g;A	g,D;F-32(d),G;AZ	G;C	G,G;s	G,Y;A	Y,(W)(D*1);s$3,d;F(d)(g*1),G;Q$-2,N;r$7,Z;K	H,G;Ak	H,G
A	l4+24(FP),D
A	112a,Y;a2:L	N,N;AW	ax;Q$4,N;T	b8;a3:F-8(Y),N;K	N,$2;AH	a7;A	Z,N;r$-2147483647,Z;K	Z,$1;X	a4;A	N,D;A	G,O;R	Z,Z;R	Y,Y;T	a5;a4:F(N)(I*1),Y;F-1(Y),Y;A	Y,Y;U(W)(Y*1),Y;F(S)(Y*4),Y;F	4(Y),Y;A	Y,Y;A(W)(Y*1),Y;A	Y,Z;r$-256,Y;U	R12B,d;A	G,g;F-32(d),D;AZ	D;C	D,D;A	G,O;B	D,G;A	Y,D;s	G,Y;A	Y,(W)(g*1);s$3,d;F-1(N),Y;r$7,Z;F(O)(d*1),G;A	Y,N;A	D,Y
A	l4+24(FP),D
a5:L$3,N;X	a6;A	G,156a;F(N)(I*1),d;F-1(d),d;A	d,d;U(W)(d*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;F(N)(I*1),g;F-2(g),g;A	g,g;U(W)(g*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;C	d,D;B	D,G;s	G,Y;AE	d,Y;C	g,G;s	G,Y;AE	g,Y;A	Y,100a;Q	Z,d;F(d)(g*1),Z;U	R12B,d;A	156a,g;A	g,D;F-32(d),G;AZ	G;C	G,G;s	G,Y;A	Y,(W)(D*1);s$3,d;Q$-2,N;F(d)(g*1),G;r$7,Z
A	l4+24(FP),D
A	100a,Y;a6:L	N,N;AW	ax;Q$4,N;T	b6;a7:K	Y,$11;P	ab;A	Z,N;r$-2147483647,Z;K	Z,$1;X	a8;A	N,D;A	G,O;R	Z,Z;R	Y,Y;T	a9;a8:F(N)(I*1),Y;F-1(Y),Y;A	Y,Y;U(W)(Y*1),Y;F(S)(Y*4),Y;F	4(Y),Y;A	Y,Y;A(W)(Y*1),Y;A	Y,Z;r$-256,Y;U	R12B,d;A	G,g;F-32(d),D;AZ	D;C	D,D;A	G,O;B	D,G;A	Y,D;s	G,Y;A	Y,(W)(g*1);s$3,d;F-1(N),Y;r$7,Z;F(O)(d*1),G;A	Y,N;A	D,Y
A	l4+24(FP),D
a9:L$3,N;X	aa;A	G,160a;F(N)(I*1),d;F-1(d),d;A	d,d;U(W)(d*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;F(N)(I*1),g;F-2(g),g;A	g,g;U(W)(g*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;C	d,D;B	D,G;s	G,Y;AE	d,Y;C	g,G;s	G,Y;A	g,D;r$-256,g;AE	g,Y;A	Y,124a;Q	Z,d;F(d)(D*1),Z;U	R12B,d;A	160a,g;A	g,D;F-32(d),G;AZ	G;C	G,G;s	G,Y;A	Y,(W)(D*1);s$3,d;Q$-2,N;F(d)(g*1),G;r$7,Z
A	l4+24(FP),D
A	124a,Y;aa:L	N,N;AW	ax;Q$4,N;T	b4;ab:C	Z,N;B	N,O;At$63,N;A$2863311531,Y;Ar	Y,O;At$33,O;l	N,O;F(O)(O*2),N;A	Z,O;l	N,Z;L	Z,Z;AN	ac;A	O,D;A	G,N;R	d,d;R	Z,Z;T	au;ac:K	Z,$1;X	ad;A	H,104a;A	O,D;A$2,N;R	d,d;R	g,g;T	b2;ad:F(O)(I*1),N;F-1(N),N;A	N,N;U(W)(N*1),N;F(S)(N*4),N;F	4(N),N;A	N,N;A(W)(N*1),N;C	N,d;A	G,D;B	d,G;R	g,g;s	G,g;A	N,d;r$-256,N;AE	N,g;T	at;ae:R	D,D;T	aq;af:K	N,$17;AD	ag;R	D,D;T	aq;ag:K	O,$12;AD	ah;R	D,D;T	aq;ah:
B	D,m+0(FP)
A	H,172a
A	I,l3+20(FP)
A	S,l6+32(FP)
A	N,84a;F	6(G),J;F-6(N),G;F	3(O),H;s$2,H;A	H,168a;A	I,N;A	H,I;A	S,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn14801(SB);C 32a,D;K	D,$-120;v	ai
A	l1+12(FP),G
A	l0+8(FP),J
A	l4+24(FP),O
T	aq;ai:F-65536(D),H;K	H,$-65535;AD	aj
A	l1+12(FP),G
A	l0+8(FP),J
A	l4+24(FP),O
R	D,D;T	aq;aj:A	D,88a
B	m+0(FP),H
B	32(H),W
A	l1+12(FP),S
A	S,Y;AK	D,(W)(Y*1);F(D)(S*1),J;F	6(J),J
A	l3+20(FP),W
A	168a,I;F(I)(W*1),N;A	84a,G;A	G,W;l	D,W;F-6(W),G;B	H,D
A	l6+32(FP),O
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn14801(SB);C 32a,D;A	88a,H
A	l1+12(FP),W
F(W)(H*1),S;K	D,$-120;v	ak;A	W,G
A	l0+8(FP),J
A	l4+24(FP),O
T	aq;ak:F-65536(D),Y;K	Y,$-65535;AD	al;A	W,G
A	l0+8(FP),J
A	l4+24(FP),O
R	D,D;T	aq;al:A	D,80a;A	S,164a
B	m+0(FP),Y
B	32(Y),Z;Q$2,W;AK	D,(Z)(W*1);F(S)(D*1),J;F	6(J),J;A	168a,I
A	l3+20(FP),W
F(W)(I*2),N;A	N,92a;Q	D,H;A	84a,G;l	H,G;Q$-6,G;B	Y,D
A	l6+32(FP),O
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn14801(SB);C 32a,D;A	80a,H;A	164a,W;Q	W,H;K	D,$-120;v	am
A	l1+12(FP),G
A	l0+8(FP),J
A	l4+24(FP),O
T	aq;am:F-65536(D),W;K	W,$-65535;AD	an
A	l1+12(FP),G
A	l0+8(FP),J
A	l4+24(FP),O
R	D,D;T	aq;an:
B	m+0(FP),W
B	32(W),S
A	l1+12(FP),Y
Q$4,Y;AK	D,(S)(Y*1);F(D)(H*1),S;A	S,164a;F(H)(D*1),J;F	6(J),J;A	172a,G;l	S,G;Q$-6,G;A	92a,H;A	168a,S;F(S)(H*1),N;AZ	S;F(S)(S*2),H
A	l4+24(FP),S
F(S)(H*1),I;B	W,D
A	l6+32(FP),O
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn14801(SB);C 32a,D;K	D,$-120;v	ao
A	l1+12(FP),G
A	l0+8(FP),J
A	l4+24(FP),O
T	aq;ao:F-65536(D),G;K	G,$-65535;AD	ap
A	l1+12(FP),G
A	l0+8(FP),J
A	l4+24(FP),O
R	D,D;T	aq;ap:A	164a,G;Q	D,G
A	l1+12(FP),H
l	H,G;Q$6,G
A	l0+8(FP),J
A	l4+24(FP),O
A	G,D;A	H,G;aq:K	D,$-120;AH	as;L	D,D;X	ar;Q	D,G;l	J,G;F-1(O),H;K	G,H;A$0,D;Ak	G,D;T	as;ar:R	D,D
A D,r0+40(FP)
V
as:
A D,r0+40(FP)
V
at:U	R13B,N;A	D,G;B	G,176a;F-32(N),J;AZ	J;C	J,J;B	J,G;A	g,J;s	G,g;A	H,G;B	176a,H;A	g,(W)(H*1);s$3,N;A	O,H;l	Z,H;r$7,d;Q	D,N;A	O,D;A	H,O;A	J,Z;A	G,H
A	l0+8(FP),J
A	N,G
A	l1+12(FP),N
au:C	O,g;Ar	g,Y;At$34,Y;At$63,g;l	g,Y;Q	Y,Y;F(Y)(Y*2),Y;K	O,Y;X	av;A	G,152a;F(O)(I*1),Y;F-1(Y),Y;A	Y,Y;U(W)(Y*1),Y;F(S)(Y*4),Y;F	4(Y),Y;A	Y,Y;A(Y)(W*1),Y;F(O)(I*1),g;F-2(g),g;A	g,g;U(W)(g*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;F(O)(I*1),D;F-3(D),D;A	D,D;U(D)(W*1),D;F(S)(D*4),D;F	4(D),D;A	D,D;A(D)(W*1),D;C	Y,J;B	J,G;s	G,Z;AE	Y,Z;C	g,G;s	G,Z;AE	g,Z;C	D,G;s	G,Z;AE	D,Z;F(Y)(d*1),J;Q	g,J;F(J)(D*1),d;U	R13B,J;A	152a,Y;A	Y,g;F-32(J),D;AZ	D;C	D,G;A	Z,D;s	G,D;A	D,(W)(g*1);s$3,J;Q$-3,O;F(J)(Y*1),G;r$7,d
A	l4+24(FP),D
A	l0+8(FP),J
av:L	O,O;AW	aw;Q$-6,O;T	b0;aw:A	N,O;A	Z,Y;A	d,Z;ax:F-2147483647(Z),I;A	I,N;r$15,I;A	G,S;s$1,Y;AE$-2147483648,Y;F-32(I),Z;AZ	Z;C	Z,Z;A	G,d;B	Z,G;s	G,Y;A	Y,(W)(S*1);s$3,I;Q	d,I;K	H,I;Ak	H,I;K	I,H;AI	ay;A	O,G;A	D,O;R	D,D;T	aq;ay:L$7,N;Aa	DL;U	DL,H;l	O,H;Q	I,H;A	O,G;A	D,O;A	H,D;T	aq;az:Q$-6,O;A	N,G;A	g,Z;A	J,d
A	l0+8(FP),J
A	l1+12(FP),N
b0:A	G,144a;F(I)(O*1),Y;F(I)(O*1),g;F	5(g),g;A	g,g;U(g)(W*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;F(I)(O*1),D;F	4(D),D;A	D,D;U(D)(W*1),D;F(S)(D*4),D;F	4(D),D;A	D,D;A(D)(W*1),D;F(I)(O*1),J;F	3(J),J;A	J,J;U(J)(W*1),J;F(S)(J*4),J;F	4(J),J;A	J,J;A(J)(W*1),J;C	g,N;B	N,G;s	G,Z;AE	g,Z;C	D,G;s	G,Z;AE	D,Z;C	J,G;s	G,Z;AE	J,Z;F(g)(d*1),N;Q	D,N;Q	N,J;U	BL,N;A	144a,d;A	d,g;F-32(N),D;AZ	D;C	D,G;A	Z,D;s	G,Z;A	Z,(W)(g*1);s$3,N;Q	d,N;F(I)(O*1),Z;F	2(Z),Z;A	Z,Z;U(Z)(W*1),Z;F(S)(Z*4),Z;F	4(Z),Z;A	Z,Z;A(Z)(W*1),Z;F(I)(O*1),d;F	1(d),d;A	d,d;U(d)(W*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;A	Y,Y;U(Y)(W*1),Y;F(S)(Y*4),Y;F	4(Y),Y;A	Y,Y;A(Y)(W*1),Y;F(d)(Z*1),g;Q	Y,g;C	d,G;s	G,Z;AE	d,Z;C	Y,G;s	G,Z;C	g,G;s	G,D;AE	D,Z;AE	Y,Z;r$7,J;Q	g,J;U	BL,Y;A	N,d;F-32(Y),g;AZ	g;C	g,G;A	Z,g;s	G,Z;A	Z,(W)(d*1);r$7,J;s$3,Y;Q	Y,N;F	6(O),Y;K	Y,$6;AH	az
A	l4+24(FP),D
A	l1+12(FP),O
A	J,Z;A	N,G;A	g,Y
A	l0+8(FP),J
T	ax;b1:Q$-2,O;Q$-2,N
A	l1+12(FP),G
A	104a,H
A	l0+8(FP),J
A$2863311531,Y;b2:F(O)(I*1),J;F-2(J),J;A	J,J;U(W)(J*1),J;F(S)(J*4),J;F	4(J),J;A	J,J;A(J)(W*1),J;A	J,136a;F(O)(I*1),H;F-1(H),H;A	H,H;U(H)(W*1),H;F(S)(H*4),H;F	4(H),H;A	H,H;A(H)(W*1),H;A	H,132a;Q	H,d;Q	J,d;r$-256,J;r$-256,H;A	132a,Y;C	Y,Y;B	Y,G;s	G,g;AE	H,g;A	136a,H;C	H,G;s	G,g;AE	J,g;K	N,$2;P	b1
A	l1+12(FP),D
A	104a,H
A	l0+8(FP),J
A	l4+24(FP),O
A$2863311531,Y;T	at;b3:A	Z,G;A	Y,Z;A	120a,Y;b4:A	G,128a;F(N)(I*1),d;F-5(d),d;A	d,d;U(d)(W*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;F(N)(I*1),g;F-6(g),g;A	g,g;U(g)(W*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;C	d,D;B	D,G;s	G,Y;AE	d,Y;C	g,G;s	G,Y;A	g,D;r$-256,g;AE	Y,g;A	g,116a;F(d)(Z*1),Y;Q	D,Y;U	R11B,Z;A	128a,d;A	d,D;F-32(Z),G;AZ	G;C	G,G;s	G,g;A	g,(W)(D*1);s$3,Z;Q	d,Z;F(N)(I*1),d;F-7(d),d;A	d,d;U(d)(W*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;F(N)(I*1),g;F-8(g),g;A	g,g;U(g)(W*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;F(g)(d*1),D;C	g,G;s	G,d;r$-256,g;AE	d,g;C	D,G;A	116a,d;s	G,d;AE	d,g;A	g,120a;r$7,Y;Q	D,Y;U	R11B,d;A	Z,D;F-32(d),G;AZ	G;C	G,G;s	G,g;A	g,(W)(D*1);r$7,Y;s$3,d;Q	d,Z;Q$-4,N;K	N,$4;AH	b3
A	l4+24(FP),D
A	Z,G;A	Y,Z;A	120a,Y;T	ax;b5:A	J,G;A	D,Y
A	l0+8(FP),J
b6:A	G,140a;F(N)(I*1),d;F-5(d),d;A	d,d;U(d)(W*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;F(N)(I*1),g;F-6(g),g;A	g,g;U(g)(W*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;C	d,D;B	D,G;s	G,Y;AE	d,Y;C	g,G;s	G,Y;AE	g,Y;A	Y,96a;Q	d,Z;Q	g,Z;U	R12B,d;A	140a,g;A	g,D;F-32(d),G;AZ	G;C	G,G;s	G,Y;A	Y,(W)(D*1);s$3,d;F(d)(g*1),Y;F(N)(I*1),d;F-7(d),d;A	d,d;U(d)(W*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;F(N)(I*1),g;F-8(g),g;A	g,g;U(g)(W*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;F(g)(d*1),D;C	g,G;s	G,d;C	D,G;A	96a,J;s	G,J;AE	d,J;AE	g,J;r$7,Z;Q	D,Z;U	R12B,d;A	Y,g;F-32(d),D;AZ	D;C	D,G;A	J,D;s	G,J;A	J,(W)(g*1);r$7,Z;s$3,d;F(Y)(d*1),J;Q$-4,N;K	N,$4;AH	b5;A	J,G;A	D,Y
A	l4+24(FP),D
A	l0+8(FP),J
T	ax;b7:A	Z,G;A	Y,Z;A	D,Y;b8:A	G,148a;F(N)(I*1),d;F-5(d),d;A	d,d;U(d)(W*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;F(N)(I*1),g;F-6(g),g;A	g,g;U(g)(W*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;C	d,D;B	D,G;s	G,Y;AE	d,Y;C	g,G;s	G,Y;A	g,D;r$-256,g;AE	Y,g;A	g,108a;F(d)(Z*1),Y;Q	D,Y;U	R11B,Z;A	148a,d;A	d,D;F-32(Z),G;AZ	G;C	G,G;s	G,g;A	g,(W)(D*1);s$3,Z;Q	d,Z;F(N)(I*1),d;F-7(d),d;A	d,d;U(d)(W*1),d;F(S)(d*4),d;F	4(d),d;A	d,d;A(d)(W*1),d;F(N)(I*1),g;F-8(g),g;A	g,g;U(g)(W*1),g;F(S)(g*4),g;F	4(g),g;A	g,g;A(g)(W*1),g;F(g)(d*1),D;C	g,G;s	G,d;r$-256,g;AE	d,g;C	D,G;A	108a,d;s	G,d;AE	d,g;r$7,Y;Q	D,Y;U	R11B,d;F-32(d),D;AZ	D;C	D,G;A	g,D;s	G,g;s$3,d;r$7,Y;Q$-4,N;K	H,Z;Ak	H,Z;A	Z,G;A	g,(W)(G*1);Q	d,Z;K	H,Z;Ak	H,Z;K	N,$4;AH	b7;A	Z,G;A	Y,Z;A	D,Y
A	l4+24(FP),D
T	ax

TEXT ·Fn1501(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	J,J;P	a0;R	I,I;T	a2;a0:A	J,I;A(I)(H*1),I;L	I,I;P	a1;R	I,I;T	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
L	I,I;X	a4
A	G,l1+12(FP)
F	4(J),N;A(N)(H*1),N;L	N,N;X	a3;Q$8,N;A(N)(H*1),O;K	O,$-1;X	a3;AB	O;A	O,(H)(N*1);a3:A	I,52a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn1784(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;B	32(D),H
A	l1+12(FP),I
A	I,I;A(I)(H*1),G;F	16(G),I;A(I)(H*1),N;Q$20,G;A	52a,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn15428(SB)
B	m+0(FP),H
K	40(H),$0;P	a5;R	D,D
A D,r0+16(FP)
V
a4:A$11,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;X	a6;a5:R	D,D
A D,r0+16(FP)
V
a6:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn15033(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;P	a0;R	D,D;T	a5;a0:B	32(D),H;F	16(J),I;A(I)(H*1),I;K	I,$31153;X	a1;R	D,D;T	a5;a1:
A	G,l1+12(FP)
A	N,l2+16(FP)
F	104(J),I;A(I)(H*1),I;L	I,I;X	a2;F	56(J),I;A(I)(H*1),H;L	H,H;P	a2;R	D,D;T	a5;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
R	G,G;A	G,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn15027(SB)
B	m+0(FP),D
K	40(D),$0;P	a4
A	l2+16(FP),N
L	N,N;AC	a3
A	l0+8(FP),J
A$-3,G;A$8481895,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn15027(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;R	D,D
A D,r0+24(FP)
V
a3:
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn15034(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:
A D,r0+24(FP)
V

TEXT ·Fn15056(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),N;F-16(N),I;A	I,80(D);F-12(N),O;A$9364353,(H)(O*1);A	I,O;A	J,(H)(O*1);B	·_consts+104(SB),O;A(H)(O*1),J;A	J,60a;A$9841369,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37939(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a1
A	l0+8(FP),H
K	H,$1007;P	a0;A$9839298,J;A$1056,G;A$1,N;A	60a,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a1;a0:A$3,J;B D,(c);A J,8a;M ·gcasmFwdFn37793(SB)
B	m+0(FP),G
K	40(G),$0;P	a1;M Hp1(SB);T	a2;a1:
V
a2:T	a2

TEXT ·Fn15072(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;P	a0;R	W,W;T	a3;a0:B	32(D),H;F	20(J),I;U(H)(I*1),I;L$7,I;X	a1;R	W,W;T	a3;a1:A	J,I;A(I)(H*1),N;F	4(J),O;A(O)(H*1),W;K	W,N;X	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B	I,56a;A	O,52a;F	8(J),I;A(I)(H*1),G;A	N,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn15577(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a4;B	32(H),I;B	·_consts+960(SB),N;j	I,N;C(N),N;B	64(H),O;A	52a,W;A(W)(I*1),J;f	O,N;v	a6;B	56(H),I;n$4,N;B(I)(N*1),O;B	8(I)(N*1),I;B	Ty3(SB),N;f	O,N;P	a5;A	D,48a;B(I),G;B	H,D;B	I,H;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H
A	l0+8(FP),J
B	56a,I;A	48a,W;a2:F	8(J),G;B$0,(H)(G*1);B$0,(H)(I*1);a3:A	W,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V
a5:B	O,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AA	D,D

TEXT ·Fn15088(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a3;B	32(D),H;A	J,I;F	12(J),N;A(N)(H*1),N;A(I)(H*1),O;K	N,$3;P	a2;F	16(J),N;A(N)(H*1),W;K	W,O;X	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B	I,56a;A	N,52a;F	4(J),I;A(I)(H*1),G;A	O,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn15577(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a0;B	32(H),I;B	·_consts+960(SB),N;j	I,N;C(N),N;B	64(H),O;A	52a,W;A(W)(I*1),J;f	O,N;v	a5;B	56(H),I;n$4,N;B(I)(N*1),O;B	8(I)(N*1),I;B	Ty3(SB),N;f	O,N;P	a4;A	D,48a;B(I),G;B	H,D;B	I,H;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(G),H
A	l0+8(FP),J
B	56a,I;A	48a,O;a2:F	8(J),G;A$0,(H)(G*1);F	16(J),G;A$0,(H)(G*1);B$0,(H)(I*1);A	O,D
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V
a4:B	O,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);AA	D,D

TEXT ·Fn15098(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;X	a0;B	32(D),H;T	a2;a0:A$-1,D;a1:
A D,r0+16(FP)
V
a2:L	J,J;X	a4;F	16(J),I;A(I)(H*1),I;L	I,I;P	a6;a3:Q$20,J;A(J)(H*1),J;L	J,J;P	a2;T	a5;a4:A$-1,D;T	a1;a5:R	D,D;T	a1;a6:F	20(I),N;K	G,N;AI	a7;F	4(I),N;A(H)(N*1),N;K	N,G;AD	a8;a7:A	I,I;A(I)(H*1),I;L	I,I;P	a6;T	a3;a8:A$1,D
A D,r0+16(FP)
V

TEXT ·Fn15108(SB),$0-12
E
B m+0(FP),D
B	32(D),G;B	·_consts+968(SB),H;A(G)(H*1),H;B	·_consts+976(SB),J;A(J)(G*1),I;R	H,I;A	I,N;y$9,I;Al$-957401248,H,O;Al$-1640531525,H,W;s$27,W;AE	W,O;F(O)(O*4),D;A	N,O;AT$13,N;AT$26,H;R	H,I;R	O,I;A	N,(G)(J*1);B	·_consts+968(SB),H;A	I,(G)(H*1)
A D,r0+8(FP)
V

TEXT ·Fn1513(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	J,J;P	a0;R	I,I;T	a2;a0:A	J,I;A(I)(H*1),I;L	I,I;P	a1;R	I,I;T	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
L	I,I;X	aa
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,60a;F	32(I),N;A(N)(H*1),N;F	8(I),O;A(O)(H*1),O;L	N,N;X	a6;A	O,52a;F	44(N),W;A(W)(H*1),W;L	W,W;X	a4;Q$48,W;A(W)(H*1),W;L	W,W;X	a4;A	N,56a;A	W,J;A	O,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn15177(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	a3;B	H,G;T	a7;a3:B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	56a,N;A	52a,O;B	I,H;A	60a,I;a4:F	40(N),W;A(H)(W*1),W;K	W,$1;X	a6;Q$48,N;A(N)(H*1),N;L	N,N;X	a6;Q$48,N;A(N)(H*1),H;L	H,H;X	a6;A	H,J;A	O,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn15177(SB);C 16a,D;L	D,D;X	a5
B	m+0(FP),H
B	32(H),I;B	H,G;T	a7;a5:
B	m+0(FP),D
A	52a,O;a6:A	O,J;B D,(c);A J,8a;M ·gcasmFwdFn15111(SB);C 16a,D
B	m+0(FP),G
B	32(G),I;a7:A	60a,H;F	16(H),O;A	D,(I)(O*1);F	12(H),O;A	D,(I)(O*1);L	D,D;X	a8;F	40(D),O;A(O)(I*1),O;T	a9;a8:R	O,O;a9:Q$40,H;A	O,(I)(H*1);A	D,J
A	l0+8(FP),N
B	G,D
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn1768(SB)
B	m+0(FP),H
K	40(H),$0;P	ab;R	D,D
A D,r0+16(FP)
V
aa:A$11,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;X	ac;ab:R	D,D
A D,r0+16(FP)
V
ac:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn15178(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),H;F-16(H),O;B	32(D),W;A	O,80(D);L	J,J;X	a2;L	G,G;X	a1;F	4(J),O;A(O)(W*1),O;L	O,O;X	a0;F	16(J),S;A(S)(W*1),S;A	G,Y;U(Y)(W*1),Y;A	S,Z;R$15104,S;AT$15,Z;L	Y,Y;X	a6;R	d,d;T	a5;a0:R	G,G;T	a3;a1:R	G,G;T	a3;a2:R	G,G;a3:A	H,80(D);A	G,D
A D,r0+24(FP)
V
a4:AB	d;A	Y,g;A	Z,Y;A	g,Z;a5:Q	Y,S;F(S)(S*8),S;F(S)(Z*1),Y;F(d)(G*1),Z;F	1(Z),Z;A	Z,Z;U(Z)(W*1),Z;AT$7,Y;F(Y)(Y*4),Y;L	Z,Z;P	a4;A	Y,Z;a6:F(S)(S*8),S;F(S)(Z*1),Y;AT$7,Y;F(Y)(Y*4),Y;L	N,N;X	a9;A	N,Z;U(Z)(W*1),Z;L	Z,Z;X	a9;R	d,d;T	a8;a7:AB	d;a8:Q	Z,S;F(S)(S*8),S;Q	S,Y;F(d)(N*1),Z;F	1(Z),Z;A	Z,Z;U(Z)(W*1),Z;AT$7,Y;F(Y)(Y*4),Y;L	Z,Z;P	a7;a9:F(S)(S*8),S;Q	S,Y;AT$7,Y;F(Y)(Y*4),Y;L	I,I;X	ac;A	I,Z;U(Z)(W*1),Z;L	Z,Z;X	ac;R	d,d;T	ab;aa:AB	d;ab:Q	Z,S;F(S)(S*8),S;Q	S,Y;F(d)(I*1),Z;F	1(Z),Z;A	Z,Z;U(Z)(W*1),Z;AT$7,Y;F(Y)(Y*4),Y;L	Z,Z;P	aa;ac:
A	I,l3+20(FP)
R	Y,S;A	J,Z;A(Z)(W*1),Z;AG	O;A	Y,d;AT$14,Y;Q	Y,S;R	S,d;A	S,Y;AT$26,S;Q	d,S;R	S,Y;A	S,d;AT$5,S;Q	Y,S;R	S,d;AT$24,S;Q	d,S;A	O,Y;r	S,O;F(O)(O*4),d;F(Z)(d*4),d;A	d,g;A(g)(W*1),g;F-4(H),I;L	g,g;X	ad
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,48a;A	S,64a;A	I,60a;A	Z,56a;A	Y,68a;A	O,52a;B	D,72a;R	D,D;A	D,40a;B	72a,D;T	ah;ad:A	I,G;A$0,(W)(G*1);ae:F-4(H),G;A(G)(W*1),G;L	G,G;P	af;R	G,G;T	a3;af:F	16(d),J;A(W)(J*1),G;T	a3;ag:
A	l2+16(FP),N
A	S,40a;A	64a,S;ah:AE$-2147483648,S;K	g,S;P	aq;A	d,44a;F	4(d),S;F	12(J),g;A(W)(g*1),g;A(W)(S*1),S;L	g,g;X	ai;K	G,S;P	ai;F	8(d),g;A(W)(g*1),g;K	g,N;P	ai;F	12(d),g;A(W)(g*1),g
A	l3+20(FP),Z
K	g,Z;X	ax;ai:A	S,J;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	aj;B	H,D
A	l1+12(FP),G
A	48a,H
A	l0+8(FP),J
A	l2+16(FP),N
A	52a,O;A	68a,Y;A	56a,Z;A	44a,d;B	I,W;A	60a,I;T	aq;aj:A	44a,N;F	8(N),O;A(O)(I*1),J
A	l2+16(FP),G
L	G,G;X	ak;L	J,J;P	al;ak:AE	G,J;L	J,J;X	am;B	H,D
A	l1+12(FP),G
A	48a,H
A	l0+8(FP),J
A	52a,O;A	68a,Y;A	56a,Z;A	N,d;B	I,W;A	60a,I
A	l2+16(FP),N
T	aq;al:B	H,D;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;P	ap
A	l2+16(FP),G
A	44a,N;am:F	12(N),O;A(I)(O*1),J
A	l3+20(FP),O
L	O,O;X	an;L	J,J;P	ao;an:AE	O,J;L	J,J;X	at;B	H,D
A	l1+12(FP),G
A	48a,H
A	l0+8(FP),J
A	52a,O;A	68a,Y;A	56a,Z;A	N,d;B	I,W;A	60a,I
A	l2+16(FP),N
T	aq;ao:B	H,D;A	O,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	au;B	H,D
A	l1+12(FP),G
A	48a,H
A	l0+8(FP),J
A	l2+16(FP),N
A	52a,O;A	68a,Y;A	56a,Z;A	44a,d;B	I,W;A	60a,I;T	aq;ap:B	H,D
A	l1+12(FP),G
A	48a,H
A	l0+8(FP),J
A	l2+16(FP),N
A	52a,O;A	68a,Y;A	56a,Z;A	44a,d;B	I,W;A	60a,I;aq:A	40a,S;F(S)(O*1),g;F	1(g),g;F(O)(S*1),N;L	g,Y;X	ar;Q$20,d;T	as;ar:A	Z,d;as:A	d,g;A(W)(g*1),g;L	g,g;X	aw;AB	S;l	g,N;AB	N;r	Y,N;K	N,S;AD	ag;T	av;at:B	H,D;A	48a,H;A	N,d;B	I,W;A	60a,I;T	ax;au:B	H,D;A	48a,H;A	44a,d;B	I,W;A	60a,I;T	ax;av:R	G,G;T	ay;aw:R	G,G;T	ay;ax:A$1,G;ay:A	I,J;A	G,(W)(J*1);T	ae

TEXT ·Fn15332(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;X	a4;B	32(D),H;F	32(J),I;A(I)(H*1),I;L	I,I;P	a0;F	104(J),I;A(I)(H*1),I;L	I,I;X	a0;F	12(J),I;A(I)(H*1),I;L	I,I;X	a0;F	8(J),I;A(I)(H*1),G;L	G,G;X	a0;F	44(G),I;A(I)(H*1),I;L	I,I;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
F	52(J),I;A(I)(H*1),N;Q$108,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn15528(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),H
A	l0+8(FP),G
F	100(G),J;r	D,(H)(J*1);A	G,J;a0:F	264(J),D;A$-1,(H)(D*1);F	56(J),D;A(D)(H*1),G;L	G,G;AW	a4;F-1(G),I;A	I,(H)(D*1);F	64(J),D;A(D)(H*1),D;K	G,$1;X	a1;F(D)(G*4),I;F-8(I),I;A	I,I;A(I)(H*1),I;T	a2;a1:R	I,I;a2:Q$52,J;A	I,(H)(J*1);F(D)(G*4),D;F-4(D),D;A	D,D;A$0,(H)(D*1);T	a4;a3:
V
a4:
V

TEXT ·Fn15356(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a0
B	D,m+0(FP)
B	32(D),I;T	a2;a0:
V
a1:B	32(D),N;A	I,J;B	N,I;a2:A	J,24a;A	J,N;A(N)(I*1),N;A	N,28a;F	8(J),O;A(O)(I*1),O;L	O,O;X	a3;B	·_consts+960(SB),W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	ab;B	56(D),W;n$4,I;B(I)(W*1),S;B	8(I)(W*1),H;B	Ty3(SB),I;f	S,I;P	aa;B(H),G;A	O,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a5;B	32(D),I;A	24a,J;A	28a,N;a3:F	12(J),O;A(O)(I*1),O;L	O,O;X	a4;B	·_consts+960(SB),W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a9;B	56(D),W;n$4,I;B(I)(W*1),S;B	8(I)(W*1),H;B	Ty3(SB),I;f	S,I;P	a8;B(H),G;A	O,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a5;B	32(D),I;A	24a,J;A	28a,N;a4:j	·_consts+960(SB),I;C(I),I;B	64(D),O;f	O,I;v	a7;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	a6;B(H),G;M	G
B	m+0(FP),D
K	40(D),$0;P	a5;A	28a,I;L	I,I;P	a1;T	a0;a5:
V
a6:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);AA	D,D

TEXT ·Fn15394(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;P	a0;R	D,D;T	a5;a0:L	G,G;P	a1;R	D,D;T	a5;a1:B	32(D),H;F	4(J),S;A(S)(H*1),S;K	S,$18;P	a2;R	D,D;T	a5;a2:K	G,J;P	a3;R	D,D;T	a5;a3:F	4(G),S;A(S)(H*1),S;K	S,$18;P	a4;R	D,D;T	a5;a4:F	24(J),S;A(S)(H*1),O;K	G,O;X	a7
B	D,m+0(FP)
F	32(J),S;A(S)(H*1),S;F	20(J),Y;A(Y)(H*1),N;A	J,I;R	W,W;A	S,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn15395(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a6;a5:
A D,r0+16(FP)
V
a6:R	D,D
A D,r0+16(FP)
V
a7:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn15397(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;P	a0;R	D,D;T	a5;a0:L	G,G;P	a1;R	D,D;T	a5;a1:B	32(D),H;F	4(J),S;A(S)(H*1),S;K	S,$18;P	a2;R	D,D;T	a5;a2:K	G,J;P	a3;R	D,D;T	a5;a3:F	4(G),S;A(S)(H*1),S;K	S,$18;P	a4;R	D,D;T	a5;a4:F	28(J),S;A(S)(H*1),I;K	G,I;X	a7
B	D,m+0(FP)
F	32(J),S;A(S)(H*1),S;F	20(J),Y;A(Y)(H*1),N;A	J,O;R	W,W;A	S,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn15395(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a6;a5:
A D,r0+16(FP)
V
a6:R	D,D
A D,r0+16(FP)
V
a7:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn15479(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a2;B	32(D),I;A	J,N;A(N)(I*1),N;A	N,O;A(O)(I*1),O;K	O,N;X	a2
B	D,m+0(FP)
F	4(O),N;A(I)(N*1),N;A	O,W;A(W)(I*1),W;A	N,S;A	W,(I)(S*1);Q$4,W;A	N,(I)(W*1);F	4(J),N;A(N)(I*1),N;L	N,N;X	a0;B	64(D),I;C	N,N;f	I,N;v	a6;B	56(D),I;n$4,N;B(N)(I*1),W;B	8(N)(I*1),H;B	Ty3(SB),J;f	W,J;P	a5;A	O,28a;B(H),G;A	O,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;A	28a,O;a0:j	·_consts+960(SB),I;C(I),I;B	64(D),N;f	N,I;v	a4;B	56(D),N;n$4,I;B(I)(N*1),W;B	8(I)(N*1),H;B	Ty3(SB),J;f	W,J;P	a3;B(H),G;A	O,J;M	G
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:
V
a3:B	W,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	W,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AA	D,D

TEXT ·Fn15481(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;B	32(D),O;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:F-32(W),I;A	I,80(D);L	J,J;X	a4;L	G,G;X	a4
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	J,I;B	I,32a;A(I)(O*1),W;T	a2;a1:B	32(I),O;B	I,D
A	l1+12(FP),G
B	32a,I
A	l2+16(FP),N
A	28a,W;a2:A	W,W;A(O)(W*1),W;A(O)(I*1),S;K	S,W;X	a4;F	8(W),S;B	64(D),Y;C	G,Z;A(S)(O*1),J;f	Y,Z;v	a6;B	56(D),O;n$4,Z;B(O)(Z*1),S;B	8(O)(Z*1),H;B	Ty0(SB),O;f	S,O;P	a5;A	W,28a;B(H),I;A	N,G;M	I
B	m+0(FP),I
K	40(I),$0;P	a3;L	D,D;P	a1;B	I,D;T	a4;a3:
V
a4:Q$32,80(D)
V
a5:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn15499(SB),$32-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a4
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;A	J,N;A(N)(I*1),N;L	N,N;X	a0;B	·_consts+960(SB),O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	ac;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	ab;B(H),G;A	N,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),I
A	l0+8(FP),J
a0:F	4(J),N;A(N)(I*1),N;L	N,N;X	a1;B	·_consts+960(SB),O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	aa;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	a9;B(H),G;A	N,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),I
A	l0+8(FP),J
a1:F	8(J),N;A(N)(I*1),N;L	N,N;X	a2;B	·_consts+960(SB),O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a8;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	a7;B(H),G;A	N,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),I
A	l0+8(FP),J
a2:j	·_consts+960(SB),I;C(I),I;B	64(D),N;f	N,I;v	a6;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),I;f	O,I;P	a5;B(H),G;M	G
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:
V
a5:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);ac:M	Tbnd(SB);AA	D,D

TEXT ·Fn15557(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	N,N;AW	a0
B	D,m+0(FP)
B	32(D),H;A	J,I;A(I)(H*1),J;A	J,56a;R	H,H;T	a2;a0:R	D,D
A D,r0+24(FP)
V
a1:A	68a,W;F(D)(W*1),G;B	H,D;A	56a,J;A	I,N;A	O,H;a2:A	G,68a;A	N,64a;A	H,60a;B D,(c);A J,8a;A G,12a;A N,16a;M ·Fn14037(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a6;L	D,D;Ad	a3;A	64a,I;l	D,I;A	60a,O;Q	D,O;L	I,I;AN	a1;A	O,D
A D,r0+24(FP)
V
a3:B	32(H),G;B	·_consts+664(SB),H;A(H)(G*1),H;F-2(H),J;K	J,$73;AH	a4;B	·_consts+984(SB),J;F(J)(H*2),H;F-4(H),H;A	H,H;w(G)(H*1),G;T	a5;a4:A$1500,G;a5:AZ	G;A	G,D
A D,r0+24(FP)
V
a6:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn15584(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);K	G,J;X	a2;L	J,J;X	a1;L	G,G;X	a0;B	32(D),H;T	a5;a0:A$1,D
A D,r0+16(FP)
V
a1:A$-1,D
A D,r0+16(FP)
V
a2:R	D,D;a3:
A D,r0+16(FP)
V
a4:AB	J;AB	G;a5:A	J,I;U(I)(H*1),I;B	·_consts+992(SB),N;Q	N,I;U(I)(H*1),I;A	G,O;U(O)(H*1),O;Q	O,N;U(N)(H*1),N;l	N,I;L	I,I;P	a6;L	O,O;P	a4;T	a2;a6:A	I,D;T	a3

TEXT ·Fn15678(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	12(J),I;A(I)(H*1),I;AF$9,I;AI	a1;AF$10,I;AI	a0;B	·_consts+1000(SB),I;A(H)(I*1),I;L	I,I;X	a1;a0:
B	D,m+0(FP)
F	8(J),I;A(I)(H*1),I;F	92(J),O;A(O)(H*1),G;F	16(J),O;A(O)(H*1),O;AB	O;F	88(J),W;A(W)(H*1),H;F	24(J),N;K	H,O;AV	O,H;Az	H,G;A	I,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn15539(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;a1:
V
a2:
V

TEXT ·Fn15729(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a4;B	32(D),G;F	64(J),H;A(G)(H*1),H;L	H,H;X	a3;F	68(J),H;A(H)(G*1),H;L	H,H;X	a2;Q$72,J;Q$4,H;A(H)(G*1),H;A(G)(J*1),D;K	H,$2;X	a0;K	H,$18;P	a1;a0:AB	D
A D,r0+16(FP)
V
a1:Q$2,D
A D,r0+16(FP)
V
a2:F	72(J),H;A(G)(H*1),D
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V
a4:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn15777(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
q	AL,(D);L	J,J;P	a0;R	G,G;T	a7;a0:L	G,G;P	a1;R	G,G;T	a7;a1:L	I,I;AC	a2;R	G,G;T	a7;a2:
B	D,m+0(FP)
L	N,N;X	a3
A	N,l2+16(FP)
A	I,O;A$-1,W;A	N,I;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn15753(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
A	l2+16(FP),D
A D,r0+24(FP)
V
a3:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
B D,(c);A J,8a;M ·gcasmFwdFn15747(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;L	D,D;X	a6
A	l0+8(FP),J
F	28(J),S;A	D,(H)(S*1);R	N,N;A	D,I
A	l3+20(FP),O
A$-1,W;B	G,D
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn15753(SB)
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:B	32(H),H;a6:
A	l0+8(FP),G
Q$28,G;A(H)(G*1),G;a7:A	G,D
A D,r0+24(FP)
V

TEXT ·Fn15778(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
q	AL,(D);L	J,J;P	a0;R	G,G;T	a7;a0:L	G,G;P	a1;R	G,G;T	a7;a1:L	I,I;AC	a2;R	G,G;T	a7;a2:
B	D,m+0(FP)
L	N,N;X	a3
A	N,l2+16(FP)
A$-1,O;A	I,W;A	N,I;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn15753(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
A	l2+16(FP),D
A D,r0+24(FP)
V
a3:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
B D,(c);A J,8a;M ·gcasmFwdFn15747(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;L	D,D;X	a6
A	l0+8(FP),J
F	28(J),S;A	D,(H)(S*1);R	N,N;A	D,I;A$-1,O
A	l3+20(FP),W
B	G,D
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn15753(SB)
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:B	32(H),H;a6:
A	l0+8(FP),G
Q$28,G;A(H)(G*1),G;a7:A	G,D
A D,r0+24(FP)
V

TEXT ·Fn15876(SB),$32-12
E
B m+0(FP),D
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a5;a0:B	32(D),I;F-32(O),N;A	N,80(D);j	·_consts+48(SB),I;C(I),I;B	64(D),N;f	N,I;v	a4;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),J;f	O,J;P	a3
B	D,m+0(FP)
B(H),G;A$40,J;M	G
B	m+0(FP),G
K	40(G),$0;P	a2;L	D,D;X	a1;B	32(G),H;F	32(D),J;B$0,(H)(J*1);F	24(D),J;B$0,(H)(J*1);F	16(D),J;B$0,(H)(J*1);F	8(D),J;B$0,(H)(J*1);A	D,J;B$0,(H)(J*1);a1:Q$32,80(G)
A D,r0+8(FP)
V
a2:R	D,D
A D,r0+8(FP)
V
a3:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:AA	D,D;T	a5

TEXT ·Fn1594(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	J,J;P	a0;R	I,I;T	a2;a0:A	J,I;A(I)(H*1),I;L	I,I;P	a1;R	I,I;T	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
L	I,I;X	a8;F	4(I),O;A(H)(O*1),O;K	O,$18;P	a4;F-8(J),I;A	I,I;A(I)(H*1),I;L	I,I;X	a6;A	I,I;A(I)(H*1),I;L	I,I;P	a3;R	I,I;T	a5;a3:A	I,I;A(I)(H*1),I;T	a5;a4:F	20(I),O;A(O)(H*1),I;a5:L	I,I;P	a7;a6:Q$8,G;A$1,(H)(G*1);R	D,D
A D,r0+16(FP)
V
a7:A	J,N;A	I,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn1735(SB)
B	m+0(FP),H
K	40(H),$0;P	a9;R	D,D
A D,r0+16(FP)
V
a8:A$11,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;X	aa;a9:R	D,D
A D,r0+16(FP)
V
aa:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn15975(SB),$64-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
A	80(D),Y;A	96(D),Z;A	Y,d;l	Z,Y;B	32(D),Z;K	Y,$65536;AC	a0;M Hp1(SB);T	a8;a0:
B	D,m+0(FP)
F-32(d),Y;A	Y,80(D);L	J,J;X	a1;F	8(J),Y;A(Y)(Z*1),Y;L	Y,Y;X	a1;Q$32,Y;A(Y)(Z*1),Y;L	Y,Y;P	a2;a1:A	S,J;B D,(c);A J,8a;M ·gcasmFwdFn15494(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;T	a3;a2:F	16(J),d;B	64(D),g;C	Y,Y;A(d)(Z*1),J;f	g,Y;v	a7;B	56(D),Z;n$4,Y;B(Z)(Y*1),d;B	8(Z)(Y*1),H;B	Ty9(SB),Y;f	d,Y;P	a6;B(H),Y;k$-16;M	Y;k$16
B	m+0(FP),Y
K	40(Y),$0;X	a4;a3:
V
a4:B	Y,G;a5:Q$32,80(G)
V
a6:B	d,D;B	Y,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn15992(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a2;B	32(D),G;A	J,H;A(G)(H*1),I;K	I,$-599541215;P	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A$0,(G)(H*1);F	148(J),H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn15961(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I
A	l0+8(FP),J
F	4(J),N;A(N)(I*1),N;F	8(J),O;A(O)(I*1),O;A	O,(I)(N*1);L	O,O;X	a0;F	12(J),N;A(N)(I*1),N;F	16(J),O;A(O)(I*1),O;A	O,(I)(N*1);a0:B	·_consts+960(SB),N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a4;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),I;f	O,I;P	a3;B(H),G;k$-16;M	G;k$16
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:
V
a3:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);AA	D,D

TEXT ·Fn16072(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;P	a0;A$-2,D;T	a2;a0:L	G,G;P	a1;A$-2,D;T	a2;a1:
B	D,m+0(FP)
B	32(D),H;A	J,Z;A(Z)(H*1),Z;A	G,d;A(d)(H*1),O;K	Z,$2;A$3,I;A$2,H;AQ	H,I;K	Z,$1;A$1,d;AQ	d,I;K	O,$2;A$3,Y;AQ	H,Y;K	O,$1;AQ	d,Y;R	N,N;A	G,W;A	N,S;A	J,G;A	Z,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;A Y,36a;M ·gcasmFwdFn16073(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;P	a3;a2:
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn1614(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	J,J;P	a0;R	I,I;T	a2;a0:A	J,I;A(I)(H*1),I;L	I,I;P	a1;R	I,I;T	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
L	I,I;X	a9;F	4(J),O;A(O)(H*1),O;L	O,O;P	a3;A	G,J;T	a7;a3:Q$24,O;U(H)(O*1),O;K	O,$2;X	a4;A	G,J;T	a7;a4:F	4(I),O;A(O)(H*1),O;C	O,W;A	G,J;B	W,G;A$1,S;y	G,S;L$2462,S;X	a5;K	O,$11;SETLS	R8B;U	R8B,O;T	a6;a5:R	O,O;a6:L	O,O;X	a8;a7:A	J,G;R	N,N;A	I,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn1786(SB)
B	m+0(FP),H
K	40(H),$0;P	aa;R	D,D
A D,r0+16(FP)
V
a8:F	8(J),G;A$1,(H)(G*1);R	D,D
A D,r0+16(FP)
V
a9:A$11,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;X	ab;aa:R	D,D
A D,r0+16(FP)
V
ab:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn16179(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;j	·_consts+48(SB),I;C(I),I;B	64(D),N;f	N,I;v	a3;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;f	O,I;P	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),G;A$216,J;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;P	a1;L	D,D;X	a0;A	D,52a;B	32(G),H;B	H,56a;F	8(D),J;B	G,D;R	G,G;A$208,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);A	52a,D;F	88(D),H;B	56a,I;A$0,(I)(H*1);F	48(D),H;A$0,(I)(H*1);F	4(D),H;A$0,(I)(H*1);A	D,H
A	l0+8(FP),O
A	O,(I)(H*1);F	16(D),H;B$0,(I)(H*1);F	24(D),H;B$0,(I)(H*1);F	68(D),H;B$-1,(I)(H*1);a0:
A D,r0+16(FP)
V
a1:R	D,D
A D,r0+16(FP)
V
a2:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);AA	D,D

TEXT ·Fn16340(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	608(J),H;A(H)(G*1),H;L	H,H;X	a2;F	52(H),I;Q$12,J;A(J)(G*1),J;Q$116,J;A(J)(G*1),J;Q$40,J;U(G)(J*1),J;A(I)(G*1),I;AF$2,J;AD	a0;K	I,$2313;P	a1;A$1028,D
A D,r0+16(FP)
V
a0:Q$16,H;w(G)(H*1),G;L$456,G;X	a1;K	I,$1285;P	a1;A$2313,I;a1:A	I,D
A D,r0+16(FP)
V
a2:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn16510(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn18558(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1
A	l0+8(FP),J
A	D,N
A	l1+12(FP),I
B	G,D;A$262151,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn16384(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;P	a0;B	H,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$9133944,J;A$7800,G;A$8412375,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$20,J;A$394,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;R	D,D
A D,r0+16(FP)
V
a0:B	32(H),G
A	l0+8(FP),I
Q$216,I;A	I,60a;A(I)(G*1),I;Q$4,I;A(I)(G*1),J;B	H,D;B D,(c);A J,8a;M ·Fn18570(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:B	32(G),G;A	60a,H;A(H)(G*1),H;Q$4,H
A	l1+12(FP),J
A	J,(G)(H*1);A$1,D
A D,r0+16(FP)
V

TEXT ·Fn16538(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;T	a1;a0:A	I,G;a1:F	1(G),I;A	G,N;j	H,N;AO(N),N;U	DIB,O;K	O,$32;P	a2;A	I,G;T	a1;a2:F-14(N),W;K	W,$-6;AH	a0;K	O,$43;P	a3;A$1,D;T	a4;a3:K	O,$45;P	a5;R	D,D;a4:A	I,O;j	H,O;AO(O),N;T	a6;a5:A	G,I;A$1,D;a6:F-48(N),G;K	G,$9;AH	a7;AB	I;R	N,N;T	af;a7:R	G,G;a8:A	G,I;AZ	G;L	D,D;t	G,I;L	I,I;AC	a9;R	D,D;T	ad;a9:F	12(J),G;A(G)(H*1),G;L	G,G;X	aa;F	648(G),N;A	I,(H)(N*1);aa:Q$16,J;A(J)(H*1),J;L	J,J;P	ab;L	G,G;Aa	CL;U	CL,G;A	G,D;T	ad;ab:A	J,G;A(H)(G*1),G;L	G,G;X	ac;R	D,D;T	ad;ac:B	·_consts+1008(SB),G;Q	J,G;A	I,(H)(G*1);A$1,D;ad:
A D,r0+16(FP)
V
ae:AB	I;af:Q	N,N;F(N)(N*4),N;l	G,N;A	I,G;j	H,G;AO(G),G;Q$-48,G;K	G,$10;AI	ae;A	N,G;T	a8

TEXT ·Fn16560(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;R	I,I;T	a1;a0:B	32(H),W;F	1(O),I;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
B	W,H;a1:A	I,60a;F	4(J),O;A(H)(O*1),O;A(O)(H*1),J;A	N,O;B	O,64a;A(O)(H*1),N;R	I,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn19282(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a6;L	D,D;AW	a4;B	32(H),I;B	64a,O;A(O)(I*1),N;B	H,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn16433(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a6;L	D,D;X	a2;A	60a,O;K	O,$9;P	a0;A$10,D;T	a3;a2:A	60a,D;a3:K	D,$10;BD	CL;U	CL,G;T	a5;a4:R	G,G;a5:A	G,D
A D,r0+24(FP)
V
a6:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn16646(SB),$88-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
F	4(J),G;j	32(D),G;A(G),G;A	G,72a;B D,(c);A J,8a;M ·Fn16340(SB);C 16a,D;U	AL,G;K	G,$14;AH	a0
B	m+0(FP),D
B	32(D),H;A	72a,I;F(I)(G*4),G;F	840(G),G;A	G,G;A(H)(G*1),G;T	a1;a0:
B	m+0(FP),D
R	G,G;a1:A	G,76a;A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn18082(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;L	D,D;AN	a2;B	G,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9133211,J;A$259,G;A$8510518,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3
A	l0+8(FP),J
A$80,G;A$786691,N;R	I,I;A	I,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;R	D,D
A D,r0+32(FP)
V
a2:B	32(G),H
A	l4+24(FP),S
A	S,S;A	D,(H)(S*1);B	G,D
A	l0+8(FP),J
A	76a,G
A	l2+16(FP),N
R	I,I;A	I,O
A	l1+12(FP),W
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn16644(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+32(FP)
V
a4:
A D,r0+32(FP)
V

TEXT ·Fn1670(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),J;A	J,48a;Q$-16,J;A	J,52a;A	J,80(D);B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1668(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H;A	48a,I;F-8(I),O;A(H)(O*1),O;K	O,$1;v	a1;A	52a,G;A	G,G;B(H)(G*1),G;An	G,G;AC	a0;R	H,H;T	a4;a0:B	G,56a
A	l0+8(FP),J
Q$-16,J;B D,(c);A J,8a;M ·gcasmFwdFn1671(SB);B 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	56a,H;f	D,H;SETGT	DL;U	DL,H;B	G,D;A	48a,I;T	a4;a1:
A	l0+8(FP),I
Q$16,I;A(I)(H*1),I;Q$4,I;A(I)(H*1),J
A	l1+12(FP),G
A$3,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13877(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:B	H,D;A	48a,I;R	H,H;a4:A	I,80(D);A	H,D
A D,r0+24(FP)
V

TEXT ·Fn16713(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;F-16(I),H;B	32(D),O;A	H,80(D);L	J,J;P	a0;A$1,G;T	a3;a0:
B	D,m+0(FP)
A	I,56a;F	1008(J),H;A(H)(O*1),N;L	N,N;P	a1;A$1,G;T	a2;a1:
A	J,l0+8(FP)
F	44(J),H;A(H)(O*1),H;F	992(J),W;A(W)(O*1),G;F	1004(J),W;Q(O)(W*1),G;Q$-4,I;A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17212(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a4
A	l0+8(FP),J
A	D,G;B	H,D;a2:A	G,60a;B D,(c);A J,8a;M ·gcasmFwdFn16711(SB)
B	m+0(FP),G
K	40(G),$0;P	a4;B	G,D;A	56a,I;A	60a,G;a3:A	I,80(D);A	G,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn16789(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	N,N;P	a0;A$1,D;T	a6;a0:B	32(D),G;F	60(J),H;A(H)(G*1),H;L	H,H;P	a1;A$1,D;T	a6;a1:F	2572(J),H;A(H)(G*1),H;L	H,H;P	a2;A$1,D;T	a6;a2:Q$620,H;A(H)(G*1),H;Q$572,H;A(H)(G*1),G;L	G,G;X	a3;A$1,D;T	a6;a3:
B	D,m+0(FP)
A	J,l0+8(FP)
B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;A$9123030,J;A$2052,G;A$8805638,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a4
A	l0+8(FP),J
A$109,G;A$310,N;R	I,I;A	I,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:R	D,D;a6:
A D,r0+24(FP)
V

TEXT ·Fn16878(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
F	225(J),H;j	32(D),H;U(H),H;AF$1,H;AI	a0;A$2,D;T	a4;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	G,J;A$23,G;A$2,N;B D,(c);A J,8a;B G,16a;A N,24a;M ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;X	a1;B	H,D
A	l1+12(FP),J
R	G,G;A$2,N;B D,(c);A J,8a;B G,16a;A N,24a;M ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;X	a1;A$1,D;T	a4;a1:B	H,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;A$9123752,J;A$1914,G;A$8567209,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
A$80,G;A$786691,N;R	I,I;A	I,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+32(FP)
V
a3:R	D,D;a4:
A D,r0+32(FP)
V

TEXT ·Fn16897(SB),$32-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a5;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	128(J),N;A$1,(I)(N*1);F	2720(J),N;A(N)(I*1),N;L	N,N;X	a1;Q$64,N;A(N)(I*1),N;L	N,N;X	a1;F	2728(J),O;B	64(D),W;C	N,N;A(O)(I*1),I;f	W,N;v	a4;B	56(D),O;n$4,N;B(O)(N*1),W;B	8(O)(N*1),H;B	Ty6(SB),N;f	W,N;P	a3
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),N;A	I,J;A$1,G;M	N
B	m+0(FP),I
K	40(I),$0;P	a2;B	32(I),D
A	l0+8(FP),J
B	D,G;B	I,D;B	G,I;a1:F	120(J),G;A$21,(I)(G*1);Q$32,80(D)
V
a2:
V
a3:B	W,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:AA	D,D;T	a5

TEXT ·Fn16971(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	2636(J),I;A(I)(H*1),G;L	G,G;P	a0;A$2844,G;T	a2;a0:F	296(J),I;A(I)(H*1),J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn17999(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;X	a1;A$1,D;T	a5;a1:B	H,D;A$2849,G;a2:A	G,68a;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9133899,J;A	68a,G;A$9153477,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3
A	l0+8(FP),J
A$80,G;A$786691,N;R	I,I;A	I,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn16899(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:R	D,D;a5:
A D,r0+16(FP)
V

TEXT ·Fn17061(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),O;A	O,56a;F-16(O),W;A	W,80(D);F	8(J),W;A(W)(H*1),W;F-4(O),S;A	W,(H)(S*1);A	J,W;A(W)(H*1),N;F-4(O),H;R	J,J;A	G,I;A	H,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17080(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;L	D,D;P	a2;A	D,60a;B	H,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$9128311,J;A$61,G;A$8811133,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$13,J;A$110,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:A	60a,D;a2:A	56a,G;A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn17062(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),S;A	S,72a;F-16(S),Y;A	Y,80(D);F	8(J),Y;A(Y)(H*1),Y;F-4(S),Z;A	Y,(H)(Z*1);A	J,Y;A(Y)(H*1),H;Q$-4,S;R	J,J;A	N,O;A	I,W;A	H,N;A	G,I;A	S,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn17079(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a0;L	D,D;P	a2;A	D,76a;B	H,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$9128311,J;A$75,G;A$8430264,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$13,J;A$110,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+24(FP)
V
a1:A	76a,D;a2:A	72a,G;A	G,80(H)
A D,r0+24(FP)
V

TEXT ·Fn1711(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	J,J;P	a0;R	I,I;T	a2;a0:A	J,I;A(I)(H*1),I;L	I,I;P	a1;R	I,I;T	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
L	I,I;X	a3;Q$12,I;A(I)(H*1),I;L	I,I;P	a6;T	a5;a3:A$11,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;A$-1,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V
a5:A	J,N;R	J,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn1768(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;R	D,D
A D,r0+16(FP)
V
a6:F	4(I),O;A(H)(O*1),O;K	O,$1;X	a7;Q$24,I;A(I)(H*1),I;L	I,I;P	a6;T	a5;a7:A	J,N;A	I,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn1768(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;R	D,D
A D,r0+16(FP)
V

TEXT ·Fn1712(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	J,J;P	a0;R	I,I;T	a2;a0:A	J,I;A(I)(H*1),I;L	I,I;P	a1;R	I,I;T	a2;a1:A	I,I;A(I)(H*1),I;a2:
B	D,m+0(FP)
L	I,I;X	a3;Q$16,I;A(I)(H*1),I;L	I,I;P	a6;T	a5;a3:A$11,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;A$-1,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V
a5:A	J,N;R	J,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn1768(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;R	D,D
A D,r0+16(FP)
V
a6:F	4(I),O;A(H)(O*1),O;K	O,$1;X	a7;Q$28,I;A(I)(H*1),I;L	I,I;P	a6;T	a5;a7:A	J,N;A	I,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn1768(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;R	D,D
A D,r0+16(FP)
V

TEXT ·Fn17175(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);A$5,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19019(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;P	a0;B	H,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$9133043,J;A$144,G;A$9138195,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$51,J;A$786691,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;P	a1
V
a0:A	D,48a;B	32(H),I
A	l0+8(FP),O
Q$8,O;A	O,52a;A(O)(I*1),J;B	H,D;A$9133043,G;A$147,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),H;A	52a,I;A$0,(H)(I*1);A	48a,I;A	I,I;A(I)(H*1),J
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19448(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a2;a1:
V
a2:
V

TEXT ·Fn17183(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	40(J),I;A	I,52a;A(I)(H*1),I;A	I,48a;Q$8,I;A(I)(H*1),J;A$9130557,G;A$78,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	48a,I;Q$20,I;A(I)(H*1),J;A$9130557,G;A$79,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	52a,I;A(I)(H*1),J;A$9130557,G;A$80,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(H),G
A	l0+8(FP),H
F	28(H),J;A$0,(G)(J*1);Q$20,H;A$0,(G)(H*1);A	52a,H;A$0,(G)(H*1);A$1,D
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn17228(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a4;a0:B	32(D),O;F-32(S),W;A	W,80(D);F	4(J),W;A(O)(W*1),W;Q$12,W;j	W,O;C(O),O;B	64(D),W;K	N,$2147483647;A$2147483647,S;CMOVLCC	S,N;f	W,O;v	a3;B	56(D),W;n$4,O;B(W)(O*1),S;B	8(W)(O*1),H;B	Ty8(SB),O;f	S,O;P	a2
B	D,m+0(FP)
A	I,l3+20(FP)
B(H),I;M	I
B	m+0(FP),I
K	40(I),$0;X	a1;R	D,D
A D,r0+24(FP)
V
a1:B	32(I),G
A	l3+20(FP),H
A	H,H;L	D,D;A$0,J;AV	D,J;A	J,(G)(H*1);Q$32,80(I);L	D,D;A$1,G;AV	G,D
A D,r0+24(FP)
V
a2:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);a4:AA	D,D;T	a4

TEXT ·Fn1725(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a1;B	32(D),G;F	4(J),H;A(H)(G*1),G;L	G,G;P	a0;A	H,28a;B D,(c);M ·gcasmFwdFn11435(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),H;A	28a,J;A	D,(H)(J*1);B	·_consts+64(SB),J;A(H)(J*1),J;F	8(D),I;A	J,(H)(I*1);B	·_consts+72(SB),J;B(H)(J*1),J;A	D,I;B	J,(H)(I*1);A	D,G;a0:A	G,D
A D,r0+16(FP)
V
a1:B D,(c);M ·gcasmFwdFn11435(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	32(G),G;B	·_consts+64(SB),H;A(G)(H*1),H;F	8(D),J;A	H,(G)(J*1);B	·_consts+72(SB),H;B(G)(H*1),H;A	D,J;B	H,(G)(J*1)
A D,r0+16(FP)
V

TEXT ·Fn17303(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
A	J,G;s$16,J;L	J,J;A$0,H;A$16,I;t	I,H;A	G,I;t	J,G;A	G,J;s$8,G;L	G,G;A$0,N;A$8,O;t	O,N;t	G,J;A	J,G;s$4,J;L	J,J;A$0,O;A$4,W;t	W,O;t	J,G;A	G,J;s$2,G;L	G,G;A$0,W;A$2,S;t	S,W;t	G,J;L	I,I;Aa	CL;U	CL,G;AE	G,H;AE	N,H;AE	H,O;AE	O,W;K	J,$1;BF	CL;U	CL,G;F(W)(G*1),D
A D,r0+16(FP)
V

TEXT ·Fn17330(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;Ad	a0;B	32(D),D;A	G,H;s$5,H;F	4(J),I;A(D)(I*1),N;K	N,H;AW	a0;L$31,G;X	a1;F	1(H),N;A	N,(D)(I*1);A	J,J;A(D)(J*1),J;F(J)(H*4),H;A	H,H;A$-1,J;y	G,J;C	J,J;NOTQ	J;r	J,(D)(H*1);a0:
V
a1:A	H,(D)(I*1)
V

TEXT ·Fn17358(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
q	AL,(D);K	I,J;P	a0;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$9132309,J;A$194,G;A$8809996,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$3,J;A$524550,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;R	D,D
A D,r0+24(FP)
V
a0:
A	J,l0+8(FP)
A	I,l3+20(FP)
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17351(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;X	a4;B	32(H),I
A	l0+8(FP),G
F	12(G),O;A(I)(O*1),I;L	I,I;X	a3;B	H,D;A	G,J
A	l3+20(FP),N
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17348(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:
A D,r0+24(FP)
V
a3:A$1,D
A D,r0+24(FP)
V
a4:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn17401(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a3
B	D,m+0(FP)
B	32(D),H;F	4(J),O;A(O)(H*1),O;L	O,O;X	a1
A	J,l0+8(FP)
F	8(J),W;F	12(J),S;U(H)(S*1),S;A(W)(H*1),G;AF$0,S;AD	a0;A	O,J;A$9124351,N;A$47,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn18836(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
T	a1;a0:A	O,J;A$9124351,N;A$49,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·Fn18831(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
a1:A$9124351,G;A$51,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn17439(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	G,G;A(G)(H*1),G;A	G,36a;K	J,$1;X	a1;K	J,$3;P	a0;Q$36,G;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18622(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G;A	36a,H;Q$40,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18030(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G;A	36a,H;Q$24,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17052(SB)
B	m+0(FP),G
K	40(G),$0;P	a2;a0:A$1,D
A D,r0+24(FP)
V
a1:B D,(c);M ·gcasmFwdFn18029(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),H;A	36a,I;F	40(I),N;A	D,(H)(N*1);L	D,D;X	a4;A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18088(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:B	32(G),G;A	36a,H;Q$36,H;A$0,(G)(H*1);A$1,D
A D,r0+24(FP)
V
a4:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn17463(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
q	AL,(D);L	I,I;P	a0;R	D,D;T	a4;a0:B	32(D),H;A	I,I;A(I)(H*1),O;L	O,O;P	a1;R	D,D;T	a4;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	I,56a;F	20(O),I;A	I,52a;A(I)(H*1),J;A$9130604,G;A$171,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H;A	52a,I;A$0,(H)(I*1)
A	l2+16(FP),I
A	I,I;A$0,(H)(I*1)
A	l1+12(FP),I
A	I,I;A$0,(H)(I*1);B	56a,I;A(I)(H*1),J;A$9130604,G;A$185,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:B	32(H),G;B	56a,H;A$0,(G)(H*1);A$1,D;a4:
A D,r0+24(FP)
V

TEXT ·Fn17486(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
C l3+28(FP),I
B	32(D),H;A	80(D),I;A	I,64a;F-64(I),N;A	N,80(D);F-8(I),N;B	G,(H)(N*1);F-56(I),G;A	G,60a;Q$-8,I;A	I,I;B(H)(I*1),J;B D,(c);B J,8a;A G,16a;M ·gcasmFwdFn17482(SB);C 24a,D;L	D,D;A$0,G;A	60a,H;t	H,G;L	G,G;P	a0
B	m+0(FP),D
R	G,G;T	a9;a0:
A	l2+24(FP),H
A	l3+28(FP),I
AE	I,H;L	H,H;X	a8;A	G,68a
B	m+0(FP),D
A	80(D),H;A	H,56a;F-16(H),I;A	I,80(D);Q$-8,H;A	G,J;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn17481(SB);C 16a,D;L	D,D;P	a1
B	m+0(FP),D
A	56a,I;R	G,G;T	a6;a1:
B	m+0(FP),D
B	32(D),H;A	56a,I;F-8(I),O
A	l2+24(FP),W
C	W,W;Av$86400,W,W;j(H)(O*1),W;An	W,W;AW	a2;B$9223372036854775807,H;XORQ	W,H
A	l3+28(FP),O
C	O,O;f	O,H;AW	a5;R	G,G;T	a6;a2:
A	l3+28(FP),H
C	H,H;P	a3;B	H,O;T	a5;a3:B$-9223372036854775808,O;BA	W,O;f	H,O;AC	a4;R	G,G;T	a6;a4:B	H,O;a5:Af(O)(W*1),J;A	68a,G;B D,(c);B J,8a;A G,16a;M ·gcasmFwdFn17482(SB);C 24a,D;A	56a,I;A	D,G
B	m+0(FP),D
a6:A	I,80(D);L	G,G;P	a7;R	G,G;T	a9;a7:A	68a,G;a8:
B	m+0(FP),D
A	l0+8(FP),J
A$24,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17491(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	aa;A	D,G;B	H,D;a9:A	64a,H;A	H,80(D);A	G,D
A D,r0+32(FP)
V
aa:R	D,D
A D,r0+32(FP)
V

TEXT ·Fn17499(SB),$56-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A(H)(I*1),I;K	I,$5;P	a2;L	G,G;X	a0;F	4(J),I;A(H)(I*1),I;Q$4,I;A(H)(I*1),I;A	G,G;Q$20,I;A	I,(H)(G*1);a0:L	N,N;X	a1;F	4(J),G;A(H)(G*1),G;Q$4,G;A(H)(G*1),G;Q$28,G;A(G)(H*1),G;A	N,J;A	G,(H)(J*1);a1:A$1,D
A D,r0+24(FP)
V
a2:
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9128453,J;A$30,G;A$8859966,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$46,J;A$197,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+24(FP)
V
a4:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn17503(SB),$56-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A(H)(I*1),I;K	I,$1;P	a2;L	G,G;X	a0;F	4(J),I;A(H)(I*1),I;Q$12,I;A(I)(H*1),I;A	G,G;A	I,(H)(G*1);a0:L	N,N;X	a1;F	4(J),G;A(H)(G*1),G;Q$8,G;A(G)(H*1),G;A	N,J;A	G,(H)(J*1);a1:A$1,D
A D,r0+24(FP)
V
a2:
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9128476,J;A$27,G;A$8860004,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$46,J;A$181,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+24(FP)
V
a4:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn17505(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;F	4(J),H;A(H)(G*1),H;A	H,64a;Q$20,H;A	H,68a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18622(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;B	32(D),H;A	68a,I;A$0,(H)(I*1)
A	l1+12(FP),G
L	G,G;X	a8;A	64a,O;Q$28,O;A(O)(H*1),O;L	O,O;P	a0;A$0,W;T	a1;a0:A	O,W;A(W)(H*1),W;a1:P	a2;R	H,H;T	a3;a2:Q$4,O;A(O)(H*1),H;a3:A	W,J;A	H,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18623(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;X	a4;A	D,60a;A	D,J;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn18398(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a5;L	D,D;AN	a7;A	60a,D;B	G,H;a4:A	D,J;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn18622(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:
V
a6:
V
a7:B	32(G),D;A	68a,G;A	60a,H;A	H,(D)(G*1)
V
a8:
V

TEXT ·Fn17521(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;P	a0;R	H,H;R	Y,Y;T	a2;a0:B	32(D),H;A	J,S;A(S)(H*1),S;L	S,S;P	a1;R	H,H;R	Y,Y;T	a2;a1:F	12(S),Y;Q$8,S;A(Y)(H*1),Y;A(S)(H*1),H;a2:
B	D,m+0(FP)
A$24145020,I;A	H,O;A	Y,W;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn17079(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;X	a5;A	D,76a;B	H,D;B D,(c);M ·gcasmFwdFn17932(SB);C 8a,D
B	m+0(FP),D
K	40(D),$0;P	a3;A	76a,J;B D,(c);A J,8a;M ·gcasmFwdFn17522(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B D,(c);M ·gcasmFwdFn17933(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;X	a4;a3:R	D,D
A D,r0+24(FP)
V
a4:A	76a,D;a5:
A D,r0+24(FP)
V

TEXT ·Fn17524(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A	G,N;A	J,G;A$24145020,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17101(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;X	a2;B	32(H),I;F	12(D),O;A$0,(I)(O*1);F	8(D),W
A	l0+8(FP),S
A	S,(I)(W*1)
A	l1+12(FP),J
L	J,J;X	a3;A	D,56a;A	O,60a;B	H,D;A$9133598,G;A$64,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18840(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),I;A	60a,N;A	D,(I)(N*1);L	D,D;X	a0;A	56a,D;T	a3;a0:B	H,D;A	56a,J;A$24145020,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn17094(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:R	D,D;a3:
A D,r0+16(FP)
V

TEXT ·Fn17571(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;A(I)(H*1),I;A	G,N;A(N)(H*1),N;K	N,I;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,J;A	N,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a1
B	m+0(FP),D
B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
a0:F	4(G),I;F	4(J),N;A(N)(H*1),J;A(I)(H*1),G;L	J,J;X	a3;L	G,G;X	a2;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;a1:
A D,r0+16(FP)
V
a2:A$1,D
A D,r0+16(FP)
V
a3:L	G,G;A$0,D;A$-1,G;t	G,D
A D,r0+16(FP)
V

TEXT ·Fn17572(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a1
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	20(J),I;A(I)(H*1),J;A$9128498,G;A$141,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l0+8(FP),O
Q$8,O;A(O)(H*1),W;L	W,W;X	a1;A	O,52a;Q$48,W;A$0,(H)(W*1);A(O)(H*1),I;A	I,J;A$11096,G;A$11097,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn18718(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	52a,I;A(I)(H*1),J;A$11098,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18717(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;A	52a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18712(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:
V

TEXT ·Fn17576(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;A	96(D),I;A	H,O;l	I,H;K	H,$65536;AC	a0;M Hp1(SB);T	a7;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F-32(O),H;A	H,80(D);A$28,J;A$9130627,G;A$115,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;X	a3;B	32(H),I
A	l0+8(FP),N
Q$8,N;j	N,I;C(I),I;B	64(H),N;f	N,I;v	a6;B	56(H),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),I;B	Ty2(SB),J;f	O,J;P	a5;A	D,60a;B(I),G;A	D,J;B	H,D;B	I,H;k$-32;M	G;k$32
B	m+0(FP),G
K	40(G),$0;P	a2;L	D,D;X	a1;B	G,H;A	60a,D;T	a4;a1:B	G,D;A	60a,J;A$9130627,G;A$118,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:R	D,D;a4:Q$32,80(H)
A D,r0+16(FP)
V
a5:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn17600(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;A	I,60a;F-16(I),O;A	O,80(D);F-4(I),O;A	O,68a;A$0,(H)(O*1);Q$-4,I;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17599(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;B	32(H),G;A	68a,J;A(G)(J*1),G;L	G,G;X	a2;A	D,56a;A	G,64a;B	H,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$9126126,J;A$95,G;A$9396746,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$13,J;A	64a,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:A	56a,D;a2:A	60a,G;A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn17625(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A(G)(H*1),H;K	H,$-1;P	a0;R	G,G;T	a6;a0:L	H,H;P	a5;F	12(J),H;A(H)(G*1),H;L	H,H;P	a1;R	G,G;T	a6;a1:F	40(J),H;U(H)(G*1),H;K	H,$4;X	a2;R	G,G;T	a6;a2:F	41(J),H;U(H)(G*1),H;r$253,H;K	H,$1;X	a3;R	G,G;T	a6;a3:F	44(J),H;A(H)(G*1),H;L	H,H;P	a4;R	G,G;T	a6;a4:F	48(J),H;A(H)(G*1),G;L	G,G;Aa	CL;U	CL,D
A D,r0+16(FP)
V
a5:F	4(J),H;A(H)(G*1),G;L	G,G;Aa	CL;U	CL,G;a6:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn17659(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);B D,(c);M ·gcasmFwdFn17308(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H
A	l0+8(FP),J
Q$40,J;A	J,44a;A	D,(H)(J*1);B	G,D;B D,(c);M ·gcasmFwdFn17308(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H
A	l0+8(FP),J
Q$68,J;A	J,40a;A	D,(H)(J*1);B	G,D;B D,(c);M ·gcasmFwdFn17308(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H
A	l0+8(FP),I
Q$72,I;A	I,36a;A	D,(H)(I*1);A	44a,N;A(N)(H*1),J;L	J,J;X	a0;A	40a,N;A(H)(N*1),H;L	H,H;X	a0;L	D,D;X	a0;A$1,D;T	a3;a0:B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn17307(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	40a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17307(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	36a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17307(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:R	D,D;a3:
A D,r0+16(FP)
V

TEXT ·Fn17667(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);B D,(c);M ·gcasmFwdFn17308(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H
A	l0+8(FP),J
Q$8,J;A	J,44a;A	D,(H)(J*1);B	G,D;B D,(c);M ·gcasmFwdFn17308(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H
A	l0+8(FP),J
Q$12,J;A	J,40a;A	D,(H)(J*1);B	G,D;B D,(c);M ·gcasmFwdFn17308(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H
A	l0+8(FP),I
Q$16,I;A	I,36a;A	D,(H)(I*1);A	44a,N;A(N)(H*1),J;L	J,J;X	a0;A	40a,N;A(H)(N*1),H;L	H,H;X	a0;L	D,D;X	a0;A$1,D;T	a3;a0:B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn17307(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	40a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17307(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	36a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17307(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:R	D,D;a3:
A D,r0+16(FP)
V

TEXT ·Fn17710(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;F-16(H),I;B	32(D),N;A	I,80(D);L	J,J;P	a0;R	G,G;T	a3;a0:F	8(J),I;A(I)(N*1),I;L	I,I;P	a1;R	G,G;T	a3;a1:Q$8,I;A(I)(N*1),I;L	I,I;P	a2;R	G,G;T	a3;a2:
B	D,m+0(FP)
A	H,44a;F-8(H),O;A	I,(N)(O*1);F-4(H),O;A	I,(N)(O*1);F-8(H),J;R	G,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn17707(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a4;L	D,D;A$0,G;AV	D,G;B	H,D;A	44a,H;a3:A	H,80(D);A	G,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn17872(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	12(J),I;A(H)(I*1),H;L	H,H;P	a1
A	G,l1+12(FP)
A	I,52a;B D,(c);M ·gcasmFwdFn19435(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H;L	D,D;X	a0;F	24(D),I;A$11250,(H)(I*1);L	D,D;a0:A	52a,I;A	D,(H)(I*1);X	a2
A	l1+12(FP),G
A	D,H
B	m+0(FP),D
a1:A	H,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19448(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;SETGT	CL;U	CL,D
A D,r0+16(FP)
V
a2:B	G,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9133673,J;A$376,G;A$8455936,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$60,J;A$524303,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn17925(SB),$48-12
E
B m+0(FP),D
q	AL,(D);A$28160892,J;A$11285,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19032(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a4;L	D,D;P	a0;R	J,J;T	a3;a0:B	32(H),G;B	·_consts+1016(SB),H;A(H)(G*1),H;L	H,H;P	a1;R	J,J;T	a3;a1:B	·_consts+1024(SB),H;A(G)(H*1),H;A(G)(H*1),H;K	H,$1;P	a2;B	·_consts+1032(SB),H;A(G)(H*1),J;F	1(J),I;A	I,(G)(H*1);T	a3;a2:R	J,J;a3:A	J,D
A D,r0+8(FP)
V
a4:R	D,D
A D,r0+8(FP)
V

TEXT ·Fn17934(SB),$32-12
E
B m+0(FP),D
q	AL,(D);B D,(c);M ·gcasmFwdFn17915(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a2;L	D,D;X	a1;B	32(G),G;F	580(D),H;A(H)(G*1),H;F	576(D),J;A(J)(G*1),J;K	J,H;X	a0;R	I,I;T	a4;a0:R	D,D;T	a3;a1:R	D,D;T	a3;a2:R	D,D
A D,r0+8(FP)
V
a3:
A D,r0+8(FP)
V
a4:F(D)(J*4),N;F	64(N),N;A	N,N;A(G)(N*1),N;L	N,N;P	a7;L	J,J;AN	a5;A$15,J;T	a6;a5:AG	J;a6:AB	I;K	J,H;P	a4;A	I,D;T	a3;a7:A	I,D;T	a3

TEXT ·Fn17963(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;P	a0;R	D,D;T	a4;a0:B	32(D),H;F	40(J),I;A(I)(H*1),O;L	O,O;P	a1;R	D,D;T	a4;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	I,60a;A	O,52a;F	2560(O),I;A	I,56a;A(I)(H*1),J;A$9135073,G;A$105,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G;A	56a,H;B$0,(G)(H*1);A	52a,H;Q$28,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18019(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;A	52a,J;A$9135073,G;A$109,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	32(H),G;A	60a,H;A$0,(G)(H*1)
A	l0+8(FP),H
Q$20,H;A$0,(G)(H*1);A$1,D;a4:
A D,r0+16(FP)
V

TEXT ·Fn17986(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;F	16(J),N;A(N)(I*1),O;L	O,O;X	a4
B	D,m+0(FP)
F	4(J),W;A(W)(I*1),W;L	W,W;X	a1;Q$68,W;A(W)(I*1),W;L	W,W;X	a0;B	64(D),I;C	W,W;f	I,W;v	a6;B	56(D),I;n$4,W;B(I)(W*1),S;B	8(I)(W*1),H;B	Ty3(SB),J;f	S,J;P	a5;A	N,52a;B(H),G;A	O,J;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),I;A	52a,N;a0:A$0,(I)(N*1);T	a4;a1:B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;A$9121063,J;A$123,G;A$8425292,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;A$6,J;A$134,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V
a4:A$1,D
A D,r0+16(FP)
V
a5:B	S,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AA	D,D

TEXT ·Fn18053(SB),$112-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
A	80(D),H;F-48(H),Z;B	32(D),d;A	Z,80(D);L	J,J;P	a0;R	Z,Z;T	a1;a0:F	40(J),Z;A(Z)(d*1),Z;a1:
B	D,m+0(FP)
A	H,96a;F-20(H),g;A	g,100a;A$0,(d)(g*1);F-40(H),g;A	Z,(d)(g*1);Q$-40,H;A	S,Y;A	W,S;A	O,W;A	I,O;A	N,I;A	G,N;A	J,G;A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;A Y,36a;M ·gcasmFwdFn18052(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),G;A	100a,I;A(I)(G*1),J;L	J,J;X	a4;A	D,92a;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn19216(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+40(FP)
V
a3:A	92a,D;B	G,H;a4:A	96a,G;A	G,80(H)
A D,r0+40(FP)
V

TEXT ·Fn18270(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	12(G),O;A(O)(H*1),O;F	8(O),W;A(W)(H*1),W;F	12(J),S;A(S)(H*1),S;Q$12,S;Q$12,O;A(S)(H*1),G;A(O)(H*1),N;L	W,W;P	a0;A$-2,H;T	a3;a0:L	G,G;P	a1;A$-2,H;T	a3;a1:L	N,N;P	a2;A$-2,H;T	a3;a2:
B	D,m+0(FP)
A	W,J;R	I,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17772(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a4;K	D,$1;A$0,G;A$-2,H;t	H,G;L	D,D;A$1,H;t	G,H;a3:A	H,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn18343(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a1;B	32(D),H;F	80(J),I;A(I)(H*1),O;F-1(O),W;A	W,(H)(I*1);K	O,$1;AN	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	4(J),I;A(I)(H*1),J;A$9118763,G;A$77,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l0+8(FP),O
F	68(O),W;A(W)(H*1),J;Q$72,O;A(O)(H*1),G;A$9118763,N;A$81,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn18836(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
A$9118763,G;A$83,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:
V

TEXT ·Fn18391(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	80(D),H;F-16(H),I;A	I,80(D);F-4(H),I;A$0,(G)(I*1);F	48(J),N;A(N)(G*1),N;L	N,N;X	a0;F	12(N),J;A(J)(G*1),G;T	a3;a0:Q$8,J;A(J)(G*1),J;L	J,J;P	a1;R	G,G;T	a3;a1:K	H,$4;X	a2;F-4(H),N;Q$12,J;A(J)(G*1),J;A	N,N;A	J,(G)(N*1);a2:A(I)(G*1),G;a3:A	H,80(D);A	G,D
A D,r0+16(FP)
V

TEXT ·Fn18438(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	ac;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	20(J),N;A(N)(I*1),N;L	N,N;P	a1;R	N,N;T	a2;a1:Q$108,N;A(N)(I*1),N;a2:
B	D,m+0(FP)
F	32(J),O;A(O)(I*1),O;L	O,O;P	a4;F	28(J),O;A(O)(I*1),I;L	I,I;P	a3;R	G,G;T	a7;a3:B	64(D),O;C	I,I;f	O,I;v	ab;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty2(SB),J;f	W,J;P	aa;B(H),G;A	N,J;M	G
B	m+0(FP),G
K	40(G),$0;P	a5;A	D,H;B	G,D;A	H,G;T	a7;a4:B	64(D),I;C	O,O;f	I,O;v	a9;B	56(D),I;n$4,O;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty0(SB),J;f	W,J;P	a8;B(H),I;A	N,J;M	I
B	m+0(FP),I
K	40(I),$0;X	a6;a5:R	D,D
A D,r0+16(FP)
V
a6:A	D,G;B	I,D;a7:Q$32,80(D);A	G,D
A D,r0+16(FP)
V
a8:B	W,D;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:B	W,D;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:T	ac

TEXT ·Fn18492(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	J,G;j	32(D),G;A(G),G;K	G,$6;X	a0;K	G,$912;P	a2;a0:B D,(c);A J,8a;M ·gcasmFwdFn18580(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;L	D,D;P	a1;R	D,D
A D,r0+16(FP)
V
a1:B	32(G),G;F	84(D),H;A(G)(H*1),J;F	1(J),I;A	I,(G)(H*1);L	J,J;A$0,G;AV	D,G;A	G,D
A D,r0+16(FP)
V
a2:B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9119184,J;A$43,G;A$8481675,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$6,J;A$127,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn18523(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;F	24(N),H;A	H,60a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;K	D,$6;X	a1;A	60a,I;A(I)(H*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;K	D,$912;X	a0;R	D,D;T	a5;a0:B	32(G),H;a1:A	60a,I;A(H)(I*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;F	16(D),I;A(I)(H*1),I;L	I,I;P	a2;R	D,D;T	a5;a2:
A	l2+16(FP),N
F	32(N),O;A(O)(H*1),O;Q$4,O;A(H)(O*1),O;K	O,$2;X	a3;R	D,D;T	a5;a3:A	60a,O;A	I,(H)(O*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:
A D,r0+24(FP)
V

TEXT ·Fn18524(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;F	24(N),H;A	H,60a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;K	D,$6;X	a1;A	60a,I;A(I)(H*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;K	D,$912;X	a0;R	D,D;T	a5;a0:B	32(G),H;a1:A	60a,I;A(H)(I*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;F	20(D),I;A(I)(H*1),I;L	I,I;P	a2;R	D,D;T	a5;a2:
A	l2+16(FP),N
F	32(N),O;A(O)(H*1),O;Q$4,O;A(H)(O*1),O;K	O,$2;X	a3;R	D,D;T	a5;a3:A	60a,O;A	I,(H)(O*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:
A D,r0+24(FP)
V

TEXT ·Fn18525(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;F	24(N),H;A	H,60a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;K	D,$6;X	a1;A	60a,I;A(I)(H*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;K	D,$912;X	a0;R	D,D;T	a5;a0:B	32(G),H;a1:A	60a,I;A(H)(I*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;F	24(D),I;A(I)(H*1),I;L	I,I;P	a2;R	D,D;T	a5;a2:
A	l2+16(FP),N
F	32(N),O;A(O)(H*1),O;Q$4,O;A(H)(O*1),O;K	O,$2;X	a3;R	D,D;T	a5;a3:A	60a,O;A	I,(H)(O*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:
A D,r0+24(FP)
V

TEXT ·Fn18526(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;F	24(N),H;A	H,60a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;K	D,$6;X	a1;A	60a,I;A(I)(H*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;K	D,$912;X	a0;R	D,D;T	a5;a0:B	32(G),H;a1:A	60a,I;A(H)(I*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;F	28(D),I;A(I)(H*1),I;L	I,I;P	a2;R	D,D;T	a5;a2:
A	l2+16(FP),N
F	32(N),O;A(O)(H*1),O;Q$4,O;A(H)(O*1),O;K	O,$2;X	a3;R	D,D;T	a5;a3:A	60a,O;A	I,(H)(O*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:
A D,r0+24(FP)
V

TEXT ·Fn18527(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;F	24(N),H;A	H,60a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;K	D,$6;X	a1;A	60a,I;A(I)(H*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;K	D,$912;X	a0;R	D,D;T	a5;a0:B	32(G),H;a1:A	60a,I;A(H)(I*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;F	32(D),I;A(I)(H*1),I;L	I,I;P	a2;R	D,D;T	a5;a2:
A	l2+16(FP),N
F	32(N),O;A(O)(H*1),O;Q$4,O;A(H)(O*1),O;K	O,$2;X	a3;R	D,D;T	a5;a3:A	60a,O;A	I,(H)(O*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:
A D,r0+24(FP)
V

TEXT ·Fn18536(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;F	24(N),H;A	H,60a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;K	D,$6;X	a1;A	60a,I;A(I)(H*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;K	D,$912;X	a0;R	D,D;T	a5;a0:B	32(G),H;a1:A	60a,I;A(H)(I*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;F	36(D),I;A(I)(H*1),I;L	I,I;P	a2;R	D,D;T	a5;a2:
A	l2+16(FP),N
F	32(N),O;A(O)(H*1),O;Q$4,O;A(H)(O*1),O;K	O,$2;X	a3;R	D,D;T	a5;a3:A	60a,O;A	I,(H)(O*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:
A D,r0+24(FP)
V

TEXT ·Fn18537(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;F	24(N),H;A	H,60a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;K	D,$6;X	a1;A	60a,I;A(I)(H*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;K	D,$912;X	a0;R	D,D;T	a5;a0:B	32(G),H;a1:A	60a,I;A(H)(I*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;F	40(D),I;A(I)(H*1),I;L	I,I;P	a2;R	D,D;T	a5;a2:
A	l2+16(FP),N
F	32(N),O;A(O)(H*1),O;Q$4,O;A(H)(O*1),O;K	O,$2;X	a3;R	D,D;T	a5;a3:A	60a,O;A	I,(H)(O*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:
A D,r0+24(FP)
V

TEXT ·Fn18546(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;F	24(N),H;A	H,60a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;K	D,$6;X	a1;A	60a,I;A(I)(H*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;K	D,$912;X	a0;R	D,D;T	a5;a0:B	32(G),H;a1:A	60a,I;A(H)(I*1),J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;F	44(D),I;A(I)(H*1),I;L	I,I;P	a2;R	D,D;T	a5;a2:
A	l2+16(FP),N
F	32(N),O;A(O)(H*1),O;Q$4,O;A(H)(O*1),O;K	O,$2;X	a3;R	D,D;T	a5;a3:A	60a,O;A	I,(H)(O*1);B	G,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:
A D,r0+24(FP)
V

TEXT ·Fn18570(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a1;B	32(D),G;F	20(J),H;A(H)(G*1),I;F-1(I),N;A	N,(G)(H*1);K	I,$1;AN	a1
B	D,m+0(FP)
A	J,l0+8(FP)
B D,(c);A J,8a;M ·gcasmFwdFn18565(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),N
F	40(N),H;A$17,J;A	N,G;A	H,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18789(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G
A	l0+8(FP),H
Q$24,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn19031(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l0+8(FP),I
Q$28,I;A(I)(H*1),J;A$11585,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19451(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
A$9133819,G;A$1769,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:
V

TEXT ·Fn18584(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	J,G;j	32(D),G;A(G),G;K	G,$28;X	a0;K	G,$920;P	a2;a0:B D,(c);A J,8a;M ·gcasmFwdFn18580(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;L	D,D;P	a1;R	D,D
A D,r0+16(FP)
V
a1:B	32(G),G;F	84(D),H;A(G)(H*1),J;F	1(J),I;A	I,(G)(H*1);L	J,J;A$0,G;AV	D,G;A	G,D
A D,r0+16(FP)
V
a2:B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9133819,J;A$947,G;A$8481654,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$6,J;A$128,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn18616(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a2;B	32(D),G;F	12(J),H;A(H)(G*1),H;L	H,H;X	a0
A	J,l0+8(FP)
B D,(c);A J,8a;M ·gcasmFwdFn18624(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G
A	l0+8(FP),H
F	16(H),J;A(J)(G*1),J;L	J,J;P	a1;A	H,J;a0:A	J,H;A$0,(G)(H*1);T	a2;a1:A	H,H;A$8,(G)(H*1);A$1,D
A D,r0+16(FP)
V
a2:B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9126013,J;A$298,G;A$8499755,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$6,J;A$150,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:A$-2,D
A D,r0+16(FP)
V

TEXT ·Fn18687(SB),$80-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
B	32(D),H;L	O,O;P	a0;A$-1,g;A$1,d;T	a8;a0:F	12(O),Y;A(H)(Y*1),Y;B	·_consts+1040(SB),Z;A(Z)(H*1),Z;L	Y,Y;A$1,d;A$-1,g;t	g,d;K	Z,Y;P	a8;F	4(O),Z;A(H)(Z*1),Z;B	·_consts+1048(SB),D;A(D)(H*1),D;K	D,Z;AC	a1
B	m+0(FP),D
T	a8;a1:L	Y,Y;A$1,Y;t	Y,g;K	D,Z;AN	a6;L	Z,Z;AN	a2
B	m+0(FP),D
A$-1,g;R	d,d;T	a8;a2:
A	I,l3+20(FP)
A	O,D;A(H)(D*1),D;B	·_consts+1056(SB),G;A(G)(H*1),G;F(D)(Z*4),D;F-4(D),D;F(G)(Z*4),G;F-4(G),G;AB	Z;T	a4;a3:Q$-4,D;Q$-4,G
A	l0+8(FP),J
A	l3+20(FP),I
a4:A	D,J;A(J)(H*1),J;A	G,I;A(I)(H*1),I;K	I,J;AI	a7;AH	a5;AG	Z;K	Z,$2;AC	a3
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A$-1,g;R	d,d;T	a8;a5:
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
a6:
B	m+0(FP),D
A	g,d;A$-1,g;T	a8;a7:
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A$-1,g;a8:L	d,d;AW	ad;L	N,N;A$0,Y;t	O,Y;L	Y,Y;X	ab;F	12(O),Y;A(H)(Y*1),Y;F	12(N),Z;A(Z)(H*1),Z;L	Y,Y;A$1,d;t	g,d;K	Z,Y;P	ap;F	4(O),Z;A(H)(Z*1),Z;F	4(N),D;A(D)(H*1),D;K	D,Z;Ad	aa;L	Y,Y;A$1,Y;t	Y,g;K	D,Z;AN	aq;L	Z,Z;AW	a9;A	O,Y;A(H)(Y*1),Y;A	N,D;A(D)(H*1),D;F(Y)(Z*4),Y;F-4(Y),Y;F(D)(Z*4),D;F-4(D),D;AB	Z;T	as;a9:
B	m+0(FP),D
R	Y,Y;T	af;aa:
B	m+0(FP),D
T	ap;ab:L	O,O;X	ac;A$-1,Y;T	af;ac:L	N,N;Aa	R11B;U	R11B,Y;T	af;ad:A	S,G;AE$8,(H)(G*1);ae:R	D,D
A D,r0+40(FP)
V
af:L	Y,Y;AC	ad
A	W,l5+28(FP)
A	S,l6+32(FP)
A	J,H;A	W,J;A	G,S;A	O,G;A	N,Y;A	I,N;A	Y,I;A	H,O;A	S,W;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn17299(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	ai;L	D,D;X	ae;B	32(H),G
A	l5+28(FP),H
L	H,H;X	ah;F	12(H),J;A(J)(G*1),J;B	·_consts+1040(SB),I;A(I)(G*1),I;L	J,J;A$1,D;A$-1,N;t	N,D;K	I,J;P	al;F	4(H),I;A(I)(G*1),I;B	·_consts+1048(SB),O;A(O)(G*1),O;K	O,I;Ad	al;L	J,J;A$1,J;t	J,N;K	O,I;AN	am;L	I,I;AW	ag;A	H,H;A(H)(G*1),H;B	·_consts+1056(SB),O;A(O)(G*1),O;F(H)(I*4),H;F-4(H),H;F(O)(I*4),O;F-4(O),O;AB	I;T	ao;ag:R	D,D;T	aj;ah:A$1,J;A$1,D;T	aj;ai:R	D,D
A D,r0+40(FP)
V
aj:L	D,D;X	ak
A	l6+32(FP),S
B	G,H;T	ad;ak:A	J,D
A D,r0+40(FP)
V
al:A$1,J;T	aj;am:A	N,D;T	al;an:Q$-4,H;Q$-4,O;ao:A	H,W;A(W)(G*1),W;A	O,S;A(S)(G*1),S;K	S,W;AI	al;AH	am;AG	I;K	I,$2;AC	an;R	D,D;T	aj;ap:A	d,Y;T	af;aq:
B	m+0(FP),D
A	g,d;T	ap;ar:Q$-4,Y;Q$-4,D
A	l1+12(FP),G
A	l0+8(FP),J
as:A	Y,G;A(G)(H*1),G;A	D,J;A(J)(H*1),J;K	J,G;AI	au;AH	at;AG	Z;K	Z,$2;AC	ar
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
R	Y,Y;T	af;at:
A	l1+12(FP),G
A	l0+8(FP),J
T	aq;au:
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
T	ap

TEXT ·Fn18694(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;F	8(J),H;A	H,60a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17982(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G
A	l0+8(FP),H
Q$12,H;A	H,56a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17982(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G
A	l0+8(FP),H
Q$4,H;A	H,52a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17982(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G
A	l0+8(FP),H
A	H,H;A$0,(G)(H*1);A	60a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17985(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	56a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17985(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	52a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17985(SB)
B	m+0(FP),D
K	40(D),$0;P	a1
A	l0+8(FP),J
A$9133430,G;A$199,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;a0:
V
a1:
V

TEXT ·Fn18781(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);B D,(c);A J,8a;M ·gcasmFwdFn18740(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;L	D,D;X	a0;A	D,44a;B	32(G),H;A$4,J;T	a2;a0:
V
a1:F	4(I),J;A	44a,D
B	m+0(FP),G
a2:A	J,40a;F(J)(D*1),I;A	I,I;B	I,48a;A(H)(I*1),N;L	N,N;X	a3;F	24(N),O;A$11621,(H)(O*1);a3:B	G,D;A	N,J;A$11622,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19451(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),H;B	48a,I;A$0,(H)(I*1);A	40a,I;K	I,$72;P	a1;A	44a,G;A	G,G;B	G,48a;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn19031(SB)
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),D;B	48a,G;A$0,(D)(G*1);T	a0;a4:
V

TEXT ·Fn18803(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;B	·_consts+1064(SB),H;U(G)(H*1),H;L	H,H;P	a4;L	J,J;P	a0;R	I,I;R	G,G;A$50,H;T	a1;a0:F	8(J),H;F	4(J),I;A	J,J;A(H)(G*1),H;A(I)(G*1),I;A(J)(G*1),G;a1:
B	D,m+0(FP)
A	H,68a;A	I,64a;A	G,60a;B D,(c);M ·gcasmFwdFn18736(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a2;A	D,J;A	64a,N;A	68a,I;B	G,D;A	60a,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17610(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	32(H),G;j	·_consts+1064(SB),G;u$1,(G);T	a5;a4:A$1,D;a5:
A D,r0+16(FP)
V

TEXT ·Fn18831(SB),$48-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),W;A	O,S;l	W,O;B	32(D),W;K	O,$65536;AC	a0;M Hp1(SB);T	a8;a0:F-32(S),O;A	O,80(D);L	J,J;X	a4
B	D,m+0(FP)
L	G,G;X	a1
A	J,l0+8(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18832(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),W
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),N
a1:j	·_consts+1072(SB),W;A(W),O;K	O,$11645;X	a2;B	64(D),W;C	O,O;f	W,O;v	a7;B	56(D),W;n$4,O;B(W)(O*1),S;B	8(W)(O*1),H;B	Ty5(SB),O;f	S,O;P	a6;B(H),O;A	N,G;A	I,N;k$-16;M	O;k$16
B	m+0(FP),I
K	40(I),$0;P	a3;T	a5;a2:B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),I
T	a5;a3:
V
a4:B	D,I;a5:Q$32,80(I)
V
a6:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn18863(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	G,G;P	a0;R	G,G;T	a2;a0:L	N,N;P	a1;R	G,G;T	a2;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	16(J),I;A	N,(H)(I*1);A	J,I;A$0,(H)(I*1);F	4(J),I;A	G,(H)(I*1);F	8(J),I;B$0,(H)(I*1);F	24(J),I;U(H)(I*1),O;AE$1,O;u	R8B,(H)(I*1);A$20,J;A$9122434,G;A$110,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),G
A	l0+8(FP),H
Q$20,H;A	D,(G)(H*1);L	D,D;Aa	CL;U	CL,G;a2:A	G,D
A D,r0+24(FP)
V
a3:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn18952(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;A	96(D),I;A	H,N;l	I,H;B	32(D),I;K	H,$65536;AC	a0;M Hp1(SB);T	aa;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
F-32(N),H;A	H,80(D);L	J,J;P	a1;R	H,H;T	a2;a1:F	40(J),H;A(H)(I*1),H;a2:
B	D,m+0(FP)
A	H,J;A$18,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18739(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;P	a3;R	D,D;T	a7;a3:B	32(H),I
A	l0+8(FP),N
Q$100,N;A(N)(I*1),J;A	D,N;A(I)(N*1),N;K	N,J;P	a4;A$1,D;T	a7;a4:F	36(D),N;j	N,I;C(I),I;B	64(H),N;f	N,I;v	a9;B	56(H),N;n$4,I;B(N)(I*1),D;B	8(N)(I*1),I;B	Ty0(SB),N;f	D,N;P	a8;B(I),N;B	H,D
A	l1+12(FP),G
B	I,H;k$-24;M	N;k$24
B	m+0(FP),I
K	40(I),$0;X	a6;a5:R	D,D
A D,r0+16(FP)
V
a6:B	I,H;a7:Q$32,80(H)
A D,r0+16(FP)
V
a8:B	N,J;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn1920(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,56a;F-16(H),I;Q$-4,H;j	32(D),H;A	I,80(D);A	N,(H);R	J,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13851(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;A	D,60a;F	20(D),G;B	H,D
A	l0+8(FP),J
R	N,N;B D,(c);A J,8a;A G,12a;B N,16a;M ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	60a,J;F	4(J),H;A(G)(H*1),G;AF$6,G;AI	a3;AF$7,G;AD	a0;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
T	a3;a0:B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:B	G,D;a3:A	56a,G;A	G,80(D)
V

TEXT ·Fn19249(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;F-16(H),I;A	I,80(D);L	J,J;P	a0;R	G,G;T	a5;a0:L	N,N;P	a1;R	G,G;T	a5;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,92a;A	G,J;A	N,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn19253(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),Y;A	92a,J;F-4(J),Z;A	D,(Y)(Z*1);L	D,D;P	a2;B	H,D;A	J,H;R	G,G;T	a5;a2:
A	l0+8(FP),G
A	G,Z;A(Y)(Z*1),N;Q$-4,J;Q$8,G;B	H,D;A$24,I;A$11845,O;R	W,W;A	W,S;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;M ·gcasmFwdFn19051(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+24(FP)
V
a4:A	D,G;B	H,D;A	92a,H;a5:A	H,80(D);A	G,D
A D,r0+24(FP)
V

TEXT ·Fn19293(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a3
B	D,m+0(FP)
B	32(D),H;F	8(J),O;A(O)(H*1),O;L	O,O;P	a1
A	J,l0+8(FP)
F	24(J),O;A	J,W;F	12(J),S;A(S)(H*1),S;A(O)(H*1),G;A(W)(H*1),H;L	S,S;X	a0;A	H,J;A$9127656,N;A$99,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn18836(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
T	a1;a0:A	H,J;A$9127656,N;A$101,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·Fn18831(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
a1:A$9127656,G;A$104,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn19300(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	24(J),I;A(I)(H*1),I;F	4(J),O;A(O)(H*1),W;l	W,I;K	G,I;AH	a1;L	G,G;X	a0;F(G)(W*1),D;A	D,(H)(O*1);F	28(J),D;Q	N,(H)(D*1);a0:
V
a1:
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;A$9127656,J;A$394,G;A$9007075,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;A$36,J;A$125,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn19311(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;Q$12,J;A(J)(H*1),J;L	J,J;P	a0;R	I,I;T	a1;a0:F	12(J),I;A(I)(H*1),I;Q$36,I;A(I)(H*1),I;a1:AF$0,I;AI	aa;Q$12,G;A(G)(H*1),G;L	G,G;P	a2;R	I,I;T	a3;a2:F	12(G),I;A(I)(H*1),I;Q$36,I;A(I)(H*1),I;a3:AF$0,I;AI	a9;F	16(G),I;A(I)(H*1),I;F	16(J),N;A(N)(H*1),N;L	N,N;A$0,O;t	I,O;L	O,O;P	a5;L	I,I;X	a4;A$-1,I;T	ag;a4:L	N,N;Aa	SIB;U	SIB,I;T	ag;a5:F	12(I),O;A(H)(O*1),O;F	12(N),W;A(H)(W*1),W;L	O,O;A$1,S;A$-1,Y;t	Y,S;K	W,O;X	a6;A$1,O;A	S,Y;T	af;a6:F	4(I),W;A(W)(H*1),W;F	4(N),Z;A(Z)(H*1),Z;K	Z,W;AC	a7;A$1,O;A	S,Y;T	af;a7:L	O,O;A$1,O;t	O,Y;K	Z,W;AN	af;L	W,W;AN	a8;R	I,I;T	ag;a8:A	I,I;A(I)(H*1),I;A	N,N;A(N)(H*1),N;F(I)(W*4),I;F-4(I),I;F(N)(W*4),N;F-4(N),N;AB	W;T	ad;a9:A$1,D;T	ab;aa:A$1,D;ab:
A D,r0+16(FP)
V
ac:Q$-4,I;Q$-4,N;ad:A	I,Z;A(Z)(H*1),Z;A	N,d;A(d)(H*1),d;K	d,Z;AI	ae;AH	af;AG	W;K	W,$2;AC	ac;R	I,I;T	ag;ae:A	S,Y;af:A	Y,I;ag:L	I,I;P	ak;Q$20,G;A(G)(H*1),G;Q$20,J;A(J)(H*1),J;L	J,J;A$0,I;t	G,I;L	I,I;X	ai;F	12(G),I;A(H)(I*1),I;F	12(J),N;A(H)(N*1),N;L	I,I;A$1,O;A$-1,W;t	W,O;K	N,I;P	am;F	4(G),N;A(N)(H*1),N;F	4(J),S;A(S)(H*1),S;K	S,N;Ad	am;L	I,I;A$1,I;t	I,W;K	S,N;AN	an;L	N,N;AW	ah;A	G,G;A(G)(H*1),G;A	J,J;A(J)(H*1),J;F(G)(N*4),G;F-4(G),G;F(J)(N*4),J;F-4(J),J;F	1(N),I;T	ap;ah:R	G,G;T	al;ai:L	G,G;X	aj;A$-1,G;T	al;aj:L	J,J;Aa	CL;U	CL,G;T	al;ak:R	D,D;T	ab;al:L	G,G;AY	CL;U	CL,D;T	ab;am:A	O,G;T	al;an:A	W,O;T	am;ao:Q$-4,G;Q$-4,J;ap:A	G,N;A(N)(H*1),N;A	J,S;A(S)(H*1),S;K	S,N;AI	am;AH	an;AG	I;K	I,$2;AC	ao;R	G,G;T	al

TEXT ·Fn1938(SB),$56-12
E
B m+0(FP),D
q	AL,(D);A$1,J;A$28,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a0;A	D,44a;B	H,D;A$8,J;A$32,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a0;B	32(H),G;A	44a,J;A	J,J;A	D,(G)(J*1);B	H,D;B D,(c);M ·gcasmFwdFn11437(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+8(FP)
V
a1:B	32(G),G;A	44a,H;F	16(H),J;B$34359738376,I;B	I,(G)(J*1);F	4(H),J;A	D,(G)(J*1);F	8(H),J;B$0,(G)(J*1);A	D,J;B$-1,(G)(J*1);F	8(D),J;B$-1,(G)(J*1);F	16(D),J;B$-1,(G)(J*1);F	24(D),J;B$-1,(G)(J*1);A	H,D
A D,r0+8(FP)
V

TEXT ·Fn19409(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	72(J),H;A(H)(G*1),I;L	I,I;P	a0;A$-1,I;T	a1;a0:A	I,I;A(I)(G*1),I;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
L	I,I;AW	a2;A	H,36a;R	I,I;T	a5;a2:F	92(J),H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17373(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G
A	l0+8(FP),H
Q$96,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17373(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G
A	l0+8(FP),H
Q$100,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17373(SB)
B	m+0(FP),G
K	40(G),$0;P	a3;A$1,D
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V
a4:
A	l0+8(FP),J
A	N,I;a5:A	I,32a;A(G)(H*1),N;L	N,N;P	a6;R	N,N;T	a9;a6:L	I,I;AC	a7;R	N,N;T	a9;a7:A	N,O;A(G)(O*1),O;K	O,I;AN	a8;R	N,N;T	a9;a8:Q$4,N;A(N)(G*1),N;F(N)(I*4),N;A	N,N;A(G)(N*1),N;a9:F	16(N),H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17373(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	36a,H;A(H)(G*1),I;L	I,I;P	aa;A$-1,I;T	ab;aa:A	I,I;A(I)(G*1),I;ab:A	32a,N;AB	N;K	I,N;AN	a4
A	l0+8(FP),J
T	a2

TEXT ·Fn19559(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;P	a0;R	D,D;T	a4;a0:B	32(D),H;A	G,I;A(I)(H*1),J;L	J,J;AN	a1;R	D,D;T	a4;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
B	I,64a;AB	J;A$9134846,G;A$36,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;P	a2;R	D,D;T	a4;a2:B	32(H),I;B	64a,O;A(O)(I*1),N;L	N,N;X	a3;A	D,60a;B	I,72a;A	N,56a
A	l1+12(FP),O
Q$8,O;A(O)(I*1),G;A	D,J;B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);A	60a,D;B	72a,I;A	56a,N;a3:F(D)(N*1),G;A	G,G;u$0,(I)(G*1);a4:
A D,r0+16(FP)
V
a5:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn19668(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),O;A	O,60a;F-16(O),W;A	W,80(D);Q$-12,O;A$9844351,(H)(O*1);A	W,O;A	I,(H)(O*1);A	N,J;A$8605332,G;A	W,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17237(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;AN	a0;R	G,G;T	a4;a0:B	H,D
A	l2+16(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19745(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;AN	a1;R	G,G;T	a4;a1:B	H,D
A	l2+16(FP),J
A$9843598,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn17213(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:L	D,D;SETGT	CL;U	CL,G;a4:A	60a,J;A	J,80(H);A	G,D
A D,r0+24(FP)
V

TEXT ·Fn19718(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;F-32(G),H;F-1(J),I;B	32(D),N;A	H,80(D);K	I,$10;AI	a1;B	·_consts+1080(SB),H;A(N)(H*1),H;L	H,H;P	a0;A$-1,I;T	a1;a0:
B	D,m+0(FP)
A	G,44a;F-28(G),I;A	J,(N)(I*1);Q$-28,G;A	H,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19446(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;F	10(D),I;L	D,D;A$-1,G;AR	G,I;B	H,D;A	44a,G;a1:A	G,80(D);A	I,D
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn19722(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19723(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a4;L	D,D;P	a2;B	32(H),G
A	l0+8(FP),H
F	132(H),J;A(G)(J*1),J
A	l1+12(FP),I
Q$133,I;U(I)(G*1),I;r$2,J;AF$2,I;AD	a0;L	J,J;X	a1;Q$136,H;U(G)(H*1),G;AF$7,G;AI	a1;A$39,D
A D,r0+16(FP)
V
a0:L	J,J;X	a1;Q$136,H;U(G)(H*1),G;AF$2,G;AD	a3;a1:R	D,D;a2:
A D,r0+16(FP)
V
a3:A$32,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn1981(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-16(O),N;A	N,80(D);F	64(J),W;A(W)(I*1),S;Q$8,S;j	S,I;C(I),I;B	64(D),S;f	S,I;v	a6;B	56(D),S;n$4,I;B(I)(S*1),Y;B	8(I)(S*1),H;B	Ty2(SB),I;f	Y,I;P	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,60a;A	N,52a;A	W,56a;B(H),G;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),I;A	56a,N;A(N)(I*1),N;Q$12,N;j	N,I;C(I),I;B	64(G),N;f	N,I;v	a4;B	56(G),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty6(SB),J;f	O,J;P	a3;A	D,48a;B(H),I;B	G,D
A	l0+8(FP),J
A	52a,G;k$-24;M	I;k$24
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),H
A	l1+12(FP),I
A	I,I;A(I)(H*1),J;A	52a,G;A	48a,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn1955(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A	52a,J;B D,(c);A J,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:A	60a,H;A	H,80(G);R	D,D
A D,r0+16(FP)
V
a3:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	Y,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn19823(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	J,I;A(H)(I*1),H;L	H,H;P	a1
A	G,l1+12(FP)
A	N,l2+16(FP)
B	I,56a;B D,(c);M ·gcasmFwdFn19435(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H;L	D,D;X	a0;F	24(D),I;A$12216,(H)(I*1);L	D,D;a0:B	56a,I;A	D,(H)(I*1);X	a2
A	l1+12(FP),G
A	l2+16(FP),N
A	D,H
B	m+0(FP),D
a1:A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn19824(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3
A D,r0+24(FP)
V
a2:B	G,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9124805,J;A$184,G;A$8436195,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$11,J;A$524303,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+24(FP)
V
a4:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn19825(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;A	H,60a;F-16(H),I;F-4(H),O;j	32(D),O;A	I,80(D);A	J,(O);L	J,J;P	a0;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$9124805,J;A$236,G;A$8533915,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$11,J;A$786690,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;R	D,D;T	a2;a0:F-4(H),J;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn19826(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:A	60a,G;A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn19848(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;A(I)(H*1),I;A	I,N;A(N)(H*1),N;A	G,O;A(O)(H*1),O;A	O,W;A(W)(H*1),W;A	N,S;l	W,N;L	N,N;P	a1
B	D,m+0(FP)
K	S,$1;X	a2;K	S,$2;X	a0;R	N,N;T	a1;a0:Q$4,I;A(H)(I*1),J;F	4(O),I;A(H)(I*1),G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19819(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;A	D,N;a1:A	N,D
A D,r0+16(FP)
V
a2:Q$4,I;A(H)(I*1),J;F	4(O),I;A(H)(I*1),G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19818(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:
A D,r0+16(FP)
V

TEXT ·Fn19918(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A$156,J;A$9118514,G;A$2914,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;L	D,D;X	a3;B	32(H),I;F	148(D),O
A	l0+8(FP),W
A	W,(I)(O*1)
A	l1+12(FP),J
L	J,J;X	a2;A	D,60a;B	H,D;A$9118514,G;A$2921,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18840(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;B	32(H),I;A	60a,J;F	152(J),O;A	D,(I)(O*1);L	D,D;P	a1;B	H,D;A$9118514,G;A$2923,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a0:R	D,D
A D,r0+16(FP)
V
a1:A	J,D
A D,r0+16(FP)
V
a2:
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn1992(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;B	·_consts+80(SB),H;A(G)(H*1),H;F	24(H),I;A(I)(G*1),J;Q$16,H;A(H)(G*1),G;As	G;s$30,G;r$1,G;l	G,J;y$4,J;Q$56,J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,44a;B	32(G),H;A	D,I;B	I,48a;B$0,(H)(I*1);F	8(D),J;A	J,40a;B	·_consts+80(SB),I;A(H)(I*1),H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(H),G;B	48a,H
A	l0+8(FP),J
A	J,(G)(H*1);A	44a,H;Q$28,H;A$27974632,(G)(H*1);A	40a,D
A D,r0+16(FP)
V

TEXT ·Fn1993(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);B D,(c);M ·gcasmFwdFn1921(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,44a;B	32(G),H;B	·_consts+80(SB),I;A(H)(I*1),I;F	24(I),N;A(N)(H*1),J;Q$16,I;A(I)(H*1),H;As	H;s$30,H;r$1,H;l	H,J;y$4,J;Q$56,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,52a;B	32(G),H;A	D,I;B	I,56a;B$0,(H)(I*1);F	8(D),J;A	J,48a;B	·_consts+80(SB),I;A(H)(I*1),H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(H),G;B	56a,H;A	44a,J;A	J,(G)(H*1);A	52a,H;Q$28,H;A$27974632,(G)(H*1);A	48a,D
A D,r0+16(FP)
V

TEXT ·Fn19940(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	4(J),I;A	J,O;A(I)(H*1),I;A	I,64a;A(O)(H*1),H;A	H,60a;A$8,J;A$9126223,G;A$38,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;X	a0;A	D,68a;B	H,D;A	60a,J;A	64a,G;A$9126223,N;A$39,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn18843(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),I;A	68a,J;A	J,O;A	D,(I)(O*1);L	D,D;P	a3;A	J,D;a0:A	D,J;A$9126223,G;A$42,N;B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V
a3:F	4(J),G;A	64a,H;A	H,(I)(G*1);A	J,D
A D,r0+16(FP)
V

TEXT ·Fn19959(SB),$96-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),G;A	G,76a;F-16(G),I;A	I,80(D);F-4(G),I;A	I,84a;A$0,(H)(I*1);Q$-4,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn17446(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),W;L	D,D;AC	a0;R	D,D;T	a1;a0:A	84a,S;A(S)(W*1),S;Q$4,S;A(S)(W*1),S;A	76a,G;F-8(G),Y;A	S,(W)(Y*1);Q$-8,G;R	J,J;A	D,N
A	l1+12(FP),I
A	l2+16(FP),O
B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn17065(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),W;a1:A	D,80a;A	84a,G;A(W)(G*1),J;B	H,D;B D,(c);A J,8a;M ·Fn17401(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:A	76a,H;A	H,80(G);A	80a,D
A D,r0+24(FP)
V

TEXT ·Fn1997(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;B	·_consts+88(SB),H;A(G)(H*1),H;F	24(H),I;A(I)(G*1),J;Q$16,H;A(H)(G*1),G;As	G;s$30,G;r$1,G;l	G,J;y$4,J;Q$56,J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,44a;B	32(G),H;A	D,I;B	I,48a;B$0,(H)(I*1);F	8(D),J;A	J,40a;B	·_consts+88(SB),I;A(H)(I*1),H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(H),G;B	48a,H
A	l0+8(FP),J
A	J,(G)(H*1);A	44a,H;Q$28,H;A$27974840,(G)(H*1);A	40a,D
A D,r0+16(FP)
V

TEXT ·Fn19973(SB),$104-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	44(J),I;A	I,92a;F	4(J),N;A	I,I;A(I)(H*1),J;A	N,I;A(I)(H*1),G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn19073(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	a0
A	l0+8(FP),N
T	a2;a0:
A	l0+8(FP),N
F	48(N),Z;A(Z)(I*1),J;F	8(N),Z;A(Z)(I*1),G;A	J,Z;AE	G,Z;L	Z,Z;P	a1;R	D,D;T	a2;a1:B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn17038(SB);C 16a,D
B	m+0(FP),H
B	32(H),I
A	l0+8(FP),N
a2:L	D,D;X	a3;B	H,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;A$9127511,J;A$470,G;A$8410732,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;A$11,J;A$147,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;R	D,D
A D,r0+16(FP)
V
a3:F	136(N),Z;A(I)(Z*1),S;F	140(N),Z;A(I)(Z*1),Y;F	52(N),Z;B	H,D;A$24362348,J;A	92a,G;A	N,I;R	O,O
A	l1+12(FP),W
A	Z,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;A Y,36a;M ·gcasmFwdFn17552(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+16(FP)
V
a5:
A D,r0+16(FP)
V

TEXT ·Fn1998(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);B D,(c);M ·gcasmFwdFn1958(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,44a;B	32(G),H;B	·_consts+88(SB),I;A(H)(I*1),I;F	24(I),N;A(N)(H*1),J;Q$16,I;A(I)(H*1),H;As	H;s$30,H;r$1,H;l	H,J;y$4,J;Q$56,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,52a;B	32(G),H;A	D,I;B	I,56a;B$0,(H)(I*1);F	8(D),J;A	J,48a;B	·_consts+88(SB),I;A(H)(I*1),H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(H),G;B	56a,H;A	44a,J;A	J,(G)(H*1);A	52a,H;Q$28,H;A$27974840,(G)(H*1);A	48a,D
A D,r0+16(FP)
V

TEXT ·Fn20011(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	G,Z;A(Z)(H*1),Z;A	80(D),G;F-16(G),d;A	d,80(D);F-4(G),d;A	Z,(H)(d*1);L	O,O;P	a0;A$27910552,O;a0:F	1(O),Z;U(H)(Z*1),Z;AF$0,Z;AD	a1;R	H,H;T	a2;a1:B	·_consts+1088(SB),Z;A(Z)(H*1),H;a2:
B	D,m+0(FP)
A	G,92a;Q$-4,G;A$24363128,I;A	H,W;R	S,S;A	O,Y;A	S,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;A Y,36a;M ·gcasmFwdFn17496(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;X	a3;R	D,D
A D,r0+32(FP)
V
a3:A	92a,G;A	G,80(H)
A D,r0+32(FP)
V

TEXT ·Fn20026(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;X	a2
B	D,m+0(FP)
A	N,l2+16(FP)
B	32(D),H;F	216(J),I;A	G,(H)(I*1);F	220(J),I;A	I,60a;A(H)(I*1),J;A$9134655,G;A$144,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	60a,I;A$0,(H)(I*1)
A	l2+16(FP),J
L	J,J;X	a2;A$9134655,G;A$147,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18840(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+24(FP)
V
a1:B	32(H),G;A	60a,H;A	D,(G)(H*1);L	D,D;P	a2;R	D,D;T	a3;a2:A$1,D;a3:
A D,r0+24(FP)
V

TEXT ·Fn2014(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;B	·_consts+96(SB),H;A(G)(H*1),H;F	24(H),I;A(I)(G*1),J;Q$16,H;A(H)(G*1),G;As	G;s$30,G;r$1,G;l	G,J;y$4,J;Q$56,J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,44a;B	32(G),H;A	D,I;B	I,48a;B$0,(H)(I*1);F	8(D),J;A	J,40a;B	·_consts+96(SB),I;A(H)(I*1),H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(H),G;B	48a,H
A	l0+8(FP),J
A	J,(G)(H*1);A	44a,H;Q$28,H;A$27974736,(G)(H*1);A	40a,D
A D,r0+16(FP)
V

TEXT ·Fn20141(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	G,G;X	a2;A	G,I;A(I)(H*1),I;L	I,I;X	a2;T	a1;a0:B	H,D;A	O,I;A	N,G;a1:A	G,52a;A$8969189,J;A	I,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	a3;A	52a,N;Q$20,N;A	N,O;A(O)(I*1),O;L	O,O;P	a0;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;a2:R	I,I;T	a4;a3:B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;A	52a,I;a4:L	I,I;X	a7;F	76(J),N;A(H)(N*1),N;K	N,$2;AH	a5;B	·_consts+1096(SB),O;F(O)(N*4),N;A	N,N;A(H)(N*1),N;Q$4,N;A(H)(N*1),H;T	a6;a5:R	H,H;a6:L	H,H;X	a9;A	I,J;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18915(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	aa;L	D,D;X	a8;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
a7:B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn20545(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	aa
A D,r0+16(FP)
V
a8:B	H,D;a9:B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	aa;A$9110134,J;A$59,G;A$8568681,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	aa;A$57,J;A$104,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	ab;aa:R	D,D
A D,r0+16(FP)
V
ab:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn2015(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);B D,(c);M ·gcasmFwdFn1958(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,44a;B	32(G),H;B	·_consts+96(SB),I;A(H)(I*1),I;F	24(I),N;A(N)(H*1),J;Q$16,I;A(I)(H*1),H;As	H;s$30,H;r$1,H;l	H,J;y$4,J;Q$56,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a0;A	D,52a;B	32(G),H;A	D,I;B	I,56a;B$0,(H)(I*1);F	8(D),J;A	J,48a;B	·_consts+96(SB),I;A(H)(I*1),H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(H),G;B	56a,H;A	44a,J;A	J,(G)(H*1);A	52a,H;Q$28,H;A$27974736,(G)(H*1);A	48a,D
A D,r0+16(FP)
V

TEXT ·Fn20182(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;A	96(D),O;A	H,W;l	O,H;B	32(D),O;K	H,$65536;AC	a0;M Hp1(SB);T	a5;a0:F-32(W),H;A	H,80(D);L	J,J;X	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	8(J),H;A(H)(O*1),H;F	20(J),W;A(W)(O*1),G;A	H,J;A$9120663,N;A$52,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·Fn18831(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
F	4(J),N;A(N)(I*1),N;Q$12,N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a4;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),I;f	O,I;P	a3;B(H),G;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
A$416,G;A$9120663,N;A$54,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·Fn18831(SB)
B	m+0(FP),H
K	40(H),$0;P	a2;B	H,D;a1:Q$32,80(D)
V
a2:
V
a3:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:T	a5

TEXT ·Fn20239(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;A	96(D),I;A	H,O;l	I,H;K	H,$65536;AC	a0;M Hp1(SB);T	a7;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F-32(O),H;A	H,80(D);A$88,J;A$9120612,G;A$68,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;X	a3;B	32(H),I
A	l0+8(FP),J
F	80(J),N;A(I)(N*1),N;Q$20,N;j	N,I;C(I),I;B	64(H),N;f	N,I;v	a6;B	56(H),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),I;B	Ty0(SB),N;f	O,N;P	a5;A	D,60a;B(I),N;A	D,G;B	H,D;B	I,H;k$-32;M	N;k$32
B	m+0(FP),I
K	40(I),$0;P	a2;L	D,D;X	a1;B	I,H;A	60a,D;T	a4;a1:B	I,D;A	60a,J;A$9120612,G;A$72,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:R	D,D;a4:Q$32,80(H)
A D,r0+16(FP)
V
a5:B	O,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn2028(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
F	88(J),G;j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn1940(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G
A	l0+8(FP),J
F	92(J),H;A(H)(G*1),H;A	H,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;X	a0;F	4(H),I;A(I)(G*1),I;L$-1008,I;P	a1;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G
A	l0+8(FP),J
T	a1;a0:A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn13596(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G
A	l0+8(FP),J
a1:F	56(J),H;U(G)(H*1),G;L	G,G;X	a4;A	H,36a;Q$48,J;B D,(c);A J,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:B	32(G),D;A	36a,G;A$0,(D)(G*1);a4:
V

TEXT ·Fn2035(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	84(J),H;A(H)(D*1),H;F	8(H),J;U(D)(J*1),I;L	I,I;X	a0;A	H,I;A(D)(I*1),I;Q$4,H;A(H)(D*1),H;A(D)(J*1),J;F	8(G),N;A	J,(D)(N*1);F	4(G),N;A	H,(D)(N*1);A	G,G;A	I,(D)(G*1);L$65280,J;X	a0;A	I,G;AB(D)(G*1);a0:
V

TEXT ·Fn2037(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
F	84(J),G;j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn1985(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G
A	l0+8(FP),J
F	56(J),H;U(G)(H*1),I;L	I,I;X	a0;A	H,36a;Q$48,J;B D,(c);A J,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	36a,H;A$0,(G)(H*1)
A	l0+8(FP),J
a0:F	80(J),H;A(H)(G*1),J;A	J,H;A(H)(G*1),I;F-1(I),N;A	N,(G)(H*1);K	I,$1;X	a2;F	4(J),H;A(H)(G*1),G;L$-1008,G;P	a1;B D,(c);A J,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),G
K	40(G),$0;P	a3;a1:
V
a2:B D,(c);A J,8a;M ·gcasmFwdFn13596(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn20378(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	G,G;X	a2;A	G,I;A(I)(H*1),I;L	I,I;X	a2;T	a1;a0:B	H,D;A	O,I;A	N,G;a1:A	G,52a;A$8969189,J;A	I,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	a3;A	52a,N;Q$20,N;A	N,O;A(O)(I*1),O;L	O,O;P	a0;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;a2:R	I,I;T	a4;a3:B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
B	I,H;A	52a,I;a4:L	I,I;X	a7;F	76(J),N;A(H)(N*1),N;K	N,$2;AH	a5;B	·_consts+1096(SB),O;F(O)(N*4),N;A	N,N;A(H)(N*1),N;Q$4,N;A(H)(N*1),H;T	a6;a5:R	H,H;a6:L	H,H;X	a9;A	I,J;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18915(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	aa;L	D,D;X	a8;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
a7:B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn20545(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	aa
A D,r0+16(FP)
V
a8:B	H,D;a9:B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	aa;A$9110187,J;A$56,G;A$8568708,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	aa;A$57,J;A$104,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	ab;aa:R	D,D
A D,r0+16(FP)
V
ab:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn20399(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);A$704,J;A$9134896,G;A$47,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;X	a0;B	32(H),G;F	112(D),H;A$24424232,(G)(H*1);F	56(D),H;A$0,(G)(H*1);F	64(D),H;A$12,(G)(H*1);F	60(D),H;A$32,(G)(H*1);F	68(D),H;A$1,(G)(H*1);F	80(D),H;U(H)(G*1),J;AE$1,J;u	BL,(G)(H*1);F	688(D),H;A$-1,(G)(H*1);F	240(D),H;A$24423836,(G)(H*1);F	184(D),H;A$0,(G)(H*1);F	192(D),H;A$16,(G)(H*1);F	188(D),H;A$32,(G)(H*1);F	196(D),H;A$1,(G)(H*1);F	208(D),H;U(H)(G*1),J;AE$1,J;u	BL,(G)(H*1);T	a1;a0:R	D,D;a1:
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn2041(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	84(J),I;A(I)(H*1),I;F	8(I),O;A(H)(O*1),O;L	O,O;P	a0;F	56(J),D;A$0,(H)(D*1);T	a2;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F	48(J),G;A	G,52a;F	88(J),O;A(O)(H*1),N;A	I,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn1988(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),D
A	l0+8(FP),G
F	57(G),H;U(D)(H*1),H;L	H,H;P	a1;A	G,J;B	D,H;T	a2;a1:A	52a,H;A	H,H;A(D)(H*1),H;AG(D)(H*1);A	G,J;B	D,H;a2:F	96(J),D;INCQ(H)(D*1)
V
a3:
V

TEXT ·Fn20482(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
q	AL,(D);L	J,J;X	a2;B	32(D),H;A	J,S;A(S)(H*1),H;L	H,H;X	a2;T	a1;a0:A	S,J;a1:A	J,92a;A$8407762,J;A	H,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;X	a3
B	m+0(FP),D
B	32(D),H;A	92a,S;Q$20,S;A	S,Y;A(Y)(H*1),H;L	H,H;P	a0
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),N
A	l4+24(FP),O
a2:R	H,H;T	a4;a3:
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),N
A	l4+24(FP),O
A	92a,H;a4:L	H,H;X	a5;A	H,J;R	G,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18897(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a7;L	D,D;X	a6;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),N
A	l4+24(FP),O
a5:A	O,W;A	I,O;A	N,I;A$16,N;B D,(c);A J,8a;A G,12a;B N,16a;A I,24a;A O,28a;A W,32a;M ·gcasmFwdFn20527(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;P	a7
A D,r0+32(FP)
V
a6:B	H,D;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a7;A$9125554,J;A$194,G;A$8569499,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a7;A$57,J;A$104,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a8;a7:R	D,D
A D,r0+32(FP)
V
a8:R	D,D
A D,r0+32(FP)
V

TEXT ·Fn20555(SB),$88-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
K	W,I;v	a0;A$274,G;A$106,H;T	a2;a0:A	O,I;A	W,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn20556(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;X	a1;A$1,D;T	a5;a1:B	H,D;A$279,G;A$102,H;a2:A	H,76a;A	G,72a;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$9126856,J;A	72a,G;A$8895812,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$57,J;A	76a,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+32(FP)
V
a4:R	D,D;a5:
A D,r0+32(FP)
V

TEXT ·Fn20706(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;B	H,48a;Q$32,J;R	G,G;A$76,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
A	l0+8(FP),H
F	108(H),I;B	48a,O;A$28,(O)(I*1);F	24(H),I;B$-4685344894838272089,W;B	W,(O)(I*1);F	16(H),I;B$7518782744944446257,W;B	W,(O)(I*1);F	8(H),I;B$-644479594506691305,W;B	W,(O)(I*1);A	H,H;B$3926247204440088280,I;B	I,(O)(H*1);A$1,D
A D,r0+16(FP)
V

TEXT ·Fn20707(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;B	H,48a;Q$32,J;R	G,G;A$76,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
A	l0+8(FP),H
F	108(H),I;B	48a,O;A$32,(O)(I*1);F	24(H),I;B$6620516960021240235,W;B	W,(O)(I*1);F	16(H),I;B$-7276294671082564993,W;B	W,(O)(I*1);F	8(H),I;B$-6534734903820487822,W;B	W,(O)(I*1);A	H,H;B$-4942790177982912921,I;B	I,(O)(H*1);A$1,D
A D,r0+16(FP)
V

TEXT ·Fn20748(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,48a;Q$32,J;R	G,G;A$76,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
A	l0+8(FP),H
F	108(H),I;B	48a,O;A$24,(O)(I*1);F	24(H),I;B$6620516960021240235,W;B	W,(O)(I*1);F	16(H),I;B$-7276294671082564993,W;B	W,(O)(I*1);F	8(H),I;B$-6534734903820487822,W;B	W,(O)(I*1);A	H,H;B$-4942790177982912921,I;B	I,(O)(H*1);A$1,D
A D,r0+16(FP)
V

TEXT ·Fn20855(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
F	8(J),H;j	32(D),H;B	G,D;n$56,G;B	D,J;r$65280,D;n$40,D;Ah	G,D;B	J,G;r$16711680,J;n$24,J;A$4278190080,I;Aw	G,I;n$8,I;Ah	J,I;Ah	D,I;B	G,D;AS$8,G;A$4278190080,J;Aw	J,G;B	D,J;AS$24,D;r$16711680,D;Ah	D,G;B	J,D;AS$40,J;r$65280,J;AS$56,D;Ah	J,D;Ah	G,D;Ah	D,I;B	I,(H)
V

TEXT ·Fn20863(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
F	1(J),H;j	32(D),H;B	G,D;n$56,G;B	D,J;r$65280,D;n$40,D;Ah	G,D;B	J,G;r$16711680,J;n$24,J;A$4278190080,I;Aw	G,I;n$8,I;Ah	J,I;Ah	D,I;B	G,D;AS$8,G;A$4278190080,J;Aw	J,G;B	D,J;AS$24,D;r$16711680,D;Ah	D,G;B	J,D;AS$40,J;r$65280,J;AS$56,D;Ah	J,D;Ah	G,D;Ah	D,I;B	I,(H)
V

TEXT ·Fn2109(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F-4(N),O;A	O,68a;A$0,(H)(O*1);F	28(J),O;A(O)(H*1),J;A	I,O;F-4(N),W;A	W,(H)(O*1);A$8391991,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;K	D,$-1;X	a1;B	32(H),G
A	l0+8(FP),I
Q$16,I;A	I,64a;A(I)(G*1),J;Q$-8,J;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn1922(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	64a,I;A(I)(H*1),I;Q$-8,I;A	I,I;A(I)(H*1),J;A	68a,I;A(I)(H*1),G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn1933(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:A	60a,D;A	D,80(H)
V

TEXT ·Fn21190(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;P	a0;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$9118415,J;A$796,G;A$8678930,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$57,J;A$786690,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;R	D,D
A D,r0+24(FP)
V
a0:
A	G,l1+12(FP)
B	32(D),H;F	72(J),O;A	O,60a;A(O)(H*1),G;Q$9,J;A$9118415,N;A$800,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn18843(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:L	D,D;P	a3;R	D,D
A D,r0+24(FP)
V
a3:B	32(H),G
A	l1+12(FP),H
A	H,H;A	D,(G)(H*1);A	60a,H;A(H)(G*1),D
A D,r0+24(FP)
V

TEXT ·Fn21290(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;P	a0;B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$9118415,J;A$1038,G;A$8678988,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A$57,J;A$786690,G;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;R	D,D
A D,r0+24(FP)
V
a0:
A	G,l1+12(FP)
B	32(D),H;F	144(J),O;A(O)(H*1),O;Q$12,O;A(O)(H*1),O;F(O)(O*1),G;A	G,60a;F	128(J),O;A(O)(H*1),J;A$9118415,N;A$1042,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn18843(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:L	D,D;P	a3;R	D,D
A D,r0+24(FP)
V
a3:B	32(H),G
A	l1+12(FP),H
A	H,H;A	D,(G)(H*1);A	60a,D
A D,r0+24(FP)
V

TEXT ·Fn21465(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;Ad	a0;F-32(O),I;B	32(D),N;A	I,80(D);T	a3;a0:M Hp1(SB);a1:AA	D,D;T	a1;a2:Q$8,J;a3:A	J,I;A(I)(N*1),I;L	I,I;X	a5;K	I,$10;P	a2;F	4(J),I;A	I,I;A(I)(N*1),I;L	I,I;P	a4;B	D,G;T	a6;a4:B	64(D),N;C	I,I;f	N,I;v	a8;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),J;f	O,J;P	a7
B	D,m+0(FP)
B(H),I;A	G,J;M	I
B	m+0(FP),G
K	40(G),$0;X	a6
V
a5:B	D,G;a6:Q$32,80(G)
V
a7:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);AA	D,D

TEXT ·Fn21503(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A$12,J;A$9129513,G;A$53,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;X	a5;A	D,68a;B	32(H),I;A	D,O
A	l1+12(FP),W
A	W,(I)(O*1);L	W,W;P	a0;R	I,I;T	a1;a0:F	4(W),O;A(I)(O*1),I;a1:B	H,D;A	I,J
A	l0+8(FP),G
R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18405(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;X	a2;A	D,64a;A	D,J;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn18401(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,60a;B	32(G),H;A	68a,I;Q$4,I;A	D,(H)(I*1);B	G,D;A	64a,J;B D,(c);A J,8a;M ·gcasmFwdFn18407(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A	60a,H;L	H,H;P	a4;B	D,H;a2:B	H,D;A	68a,J;A$9129513,G;A$70,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a5;a3:R	D,D
A D,r0+16(FP)
V
a4:A	68a,D
A D,r0+16(FP)
V
a5:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn21576(SB),$80-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;B	H,64a;Q$4,J;A(H)(G*1),G;A	G,52a;B D,(c);A J,8a;M ·gcasmFwdFn20064(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l0+8(FP),O
F	12(O),W;A	W,60a;A(W)(H*1),J;Q$16,O;A(O)(H*1),G;A$9130974,N;A$90,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·Fn18831(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l0+8(FP),O
F	20(O),W;A	W,56a;A(W)(H*1),J;Q$24,O;A(O)(H*1),G;A$9130974,N;A$91,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·Fn18831(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:B	32(H),D;A	56a,G;B$0,(D)(G*1);A	60a,G;B$0,(D)(G*1)
A	l0+8(FP),G
Q$4,G;B$0,(D)(G*1);B	64a,G;A	52a,H;A	H,(D)(G*1)
V

TEXT ·Fn21603(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	16(J),I;A	I,52a;A(I)(H*1),J;A$9121190,G;A$97,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	52a,O;A$0,(H)(O*1)
A	l0+8(FP),O
F	8(O),W;A	W,52a;A(W)(H*1),J;Q$12,O;A(O)(H*1),G;A$9121190,N;A$99,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·Fn18831(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:B	32(H),D
A	l0+8(FP),G
F	48(G),H;B$1074790400,(D)(H*1);F	40(G),H;B$1,(D)(H*1);F	32(G),H;B$8,(D)(H*1);Q$24,G;B$1048576,(D)(G*1);A	52a,G;A$0,(D)(G*1)
V

TEXT ·Fn21613(SB),$80-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;B	H,64a;Q$4,J;A(H)(G*1),G;A	G,52a;B D,(c);A J,8a;M ·gcasmFwdFn20067(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l0+8(FP),O
F	12(O),W;A	W,60a;A(W)(H*1),J;Q$16,O;A(O)(H*1),G;A$9130730,N;A$113,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·Fn18831(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l0+8(FP),O
F	20(O),W;A	W,56a;A(W)(H*1),J;Q$24,O;A(O)(H*1),G;A$9130730,N;A$114,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·Fn18831(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:B	32(H),D;A	56a,G;B$0,(D)(G*1);A	60a,G;B$0,(D)(G*1)
A	l0+8(FP),G
Q$4,G;B$0,(D)(G*1);B	64a,G;A	52a,H;A	H,(D)(G*1)
V

TEXT ·Fn21665(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),O;F-16(O),W;A	W,80(D);F-4(O),W;A$0,(H)(W*1);L	N,N;X	a0;F-4(O),W;AE$3,W;T	a3;a0:
B	D,m+0(FP)
A	O,60a;F-4(O),N;A$4,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn21664(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a1;R	D,D
A D,r0+24(FP)
V
a1:A	60a,G;A	G,80(H)
A D,r0+24(FP)
V
a2:AG	W;a3:A	W,S;u	DIB,(H)(S*1);s$8,N;L	N,N;P	a2;T	a0

TEXT ·Fn21789(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;P	a0;R	H,H;T	a1;a0:B	32(D),H;F	4(J),I;A(H)(I*1),H;a1:L$135,G;X	a3
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,56a;A$80,J;A$9121902,G;A$996,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;X	a3;A	D,60a;B	32(H),I;F	64(D),N;A$0,(I)(N*1);F	60(D),N
A	l1+12(FP),O
A	O,(I)(N*1);A	D,N;A	56a,O;A	O,(I)(N*1);A	D,J
A	l2+16(FP),G
B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn21790(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;P	a4;B	H,D;A	60a,J;B D,(c);A J,8a;M ·gcasmFwdFn21791(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:R	D,D
A D,r0+24(FP)
V
a4:A	60a,D
A D,r0+24(FP)
V

TEXT ·Fn21891(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;P	a0;R	H,H;T	a1;a0:B	32(D),H;F	4(J),I;A(H)(I*1),H;a1:
B	D,m+0(FP)
A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn20669(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;P	a2;R	D,D;T	a5;a2:A	D,92a;B	H,D
A	l0+8(FP),J
A$9072240,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22822(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;A	D,88a;B	H,D
A	l0+8(FP),J
A$9072202,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22822(SB);C 16a,D;A	88a,H;L	H,H;A$0,G;A$2,N;t	N,G
B	m+0(FP),I
K	40(I),$0;P	a3;L	H,H;A$0,S;t	S,N;L	D,D;Aa	DL;AY	R11B;U	R11B,Y;U	DL,H;AE	H,G;AE	Y,N;B	I,D;A	92a,J;A	S,I;A	I,O;A	I,W;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;M ·gcasmFwdFn20668(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+24(FP)
V
a4:A	92a,D;a5:
A D,r0+24(FP)
V

TEXT ·Fn22058(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;A	J,H;B	H,48a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18027(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a1
A	l0+8(FP),J
Q$68,J;A$32,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18832(SB)
B	m+0(FP),D
K	40(D),$0;P	a1
A	l0+8(FP),J
Q$4,J;A$32,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18832(SB)
B	m+0(FP),D
K	40(D),$0;P	a1
A	l0+8(FP),J
Q$36,J;A$32,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18832(SB)
B	m+0(FP),D
K	40(D),$0;P	a1
A	l0+8(FP),J
Q$100,J;A$32,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18832(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G
A	l0+8(FP),H
Q$132,H;A$-1,(G)(H*1);B	48a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18030(SB)
B	m+0(FP),D
K	40(D),$0;P	a1
A	l0+8(FP),J
A$9133449,G;A$91,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;a0:
V
a1:
V

TEXT ·Fn22072(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
A	J,G;j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn22071(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a5;L	D,D;X	a6;A	D,52a;B	32(G),H;F	4(D),I;A	I,60a;A(I)(H*1),J
A	l0+8(FP),I
Q$4,I;A(I)(H*1),H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18048(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a5;B	32(H),G;L	D,D;X	a4
A	l0+8(FP),I
F	12(I),N;A(N)(G*1),J;L	J,J;P	a0;R	D,D;T	a1;a0:A	N,56a;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn18033(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;L	D,D;X	a2;A	56a,I;A(I)(H*1),I;B	H,G;A	I,D
B	m+0(FP),H
A	l0+8(FP),I
a1:A	52a,N;F	8(N),O;Q$8,I;F	12(N),W;A	D,(G)(W*1);A	I,I;A(G)(I*1),I;A	O,O;A	I,(G)(O*1);A$1,D;T	a3;a2:A	52a,N;R	D,D;B	H,G
B	m+0(FP),H
a3:L	D,D;P	a7;a4:A	60a,I;A(G)(I*1),J;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn18030(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;A	52a,J;Q$8,J;B D,(c);A J,8a;M ·gcasmFwdFn20064(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;A	52a,J;A$9120041,G;A$61,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a6;a5:R	D,D
A D,r0+16(FP)
V
a6:R	D,D
A D,r0+16(FP)
V
a7:A	N,D
A D,r0+16(FP)
V

TEXT ·Fn22115(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;A$16,H;t	G,H;K	H,$8;X	a0;K	H,$16;P	a2;a0:B	32(D),G;F	44(J),I;A(G)(I*1),N;L	N,N;A$16,O;t	N,O;A	O,(G)(I*1);K	O,H;X	a1;A	H,(G)(I*1);F	16(J),H;XORQ$238,(G)(H*1);a1:A$1,D;T	a3;a2:R	D,D;a3:
A D,r0+16(FP)
V

TEXT ·Fn22141(SB),$56-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;F	8(G),O;A(O)(H*1),O;L	O,O;P	a0;R	O,O;T	a1;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
F	68(J),I;A(I)(H*1),G;A	O,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18902(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;X	a6;B	32(H),I;B	H,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
B	I,H;A$1,O
A	l3+20(FP),I
a1:F	36(G),W;A(W)(H*1),W;L	W,W;X	a4;A	O,44a;F	120(J),I;A(I)(H*1),G;A	W,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18902(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:L	D,D;X	a5;B	32(H),H;A	44a,O;AB	O
A	l3+20(FP),I
A	l2+16(FP),N
a4:F(O)(O*4),G;F(N)(G*4),G;A	G,G;A(H)(G*1),G;A	I,J;L	G,G;AY	CL;U	CL,G;A	G,(H)(J*1);A$1,D
A D,r0+24(FP)
V
a5:R	D,D
A D,r0+24(FP)
V
a6:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn22146(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a0;B	32(D),G;F	140(J),H;A(H)(G*1),H;L	H,H;X	a0
A	J,l0+8(FP)
A	H,52a;A	H,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18030(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	52a,H;Q$4,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18030(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	52a,H;Q$8,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18030(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	52a,H;Q$12,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18028(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	52a,H;Q$16,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18028(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A	52a,J;A$144,G;A$9123900,N;A$686,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn18836(SB)
B	m+0(FP),D
K	40(D),$0;P	a1
A	l0+8(FP),J
a0:B D,(c);A J,8a;M ·gcasmFwdFn22139(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:
V

TEXT ·Fn22158(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;F-32(H),I;A	I,80(D);L	J,J;P	a0;R	G,G;T	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,40a;A	I,44a;A	G,J;A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22152(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;P	a1;B	H,D;A	40a,H;R	G,G;T	a5;a1:B	32(H),I
A	l0+8(FP),J
A	J,N;A(I)(N*1),N;L	N,N;X	a2;A	N,N;A(I)(N*1),I;K	I,$1;X	a2;B	H,D;A	40a,H;R	G,G;T	a5;a2:B	H,D;A	44a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22153(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:A	D,G;B	H,D;A	40a,H;a5:A	H,80(D);A	G,D
A D,r0+16(FP)
V

TEXT ·Fn22165(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);A$352,J;A$9129296,G;A$437,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;P	a0;R	D,D
A D,r0+16(FP)
V
a0:B	32(H),G
A	l0+8(FP),H
F	132(H),J;A$111,(G)(J*1);F	140(H),J;A	D,(G)(J*1);F	92(H),J;A$2147483647,(G)(J*1);F	84(H),J;B$9223372034707292159,I;B	I,(G)(J*1);F	76(H),J;A$2147483647,(G)(J*1);Q$68,H;A$65536,(G)(H*1);A$1,D
A D,r0+16(FP)
V
a1:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn22176(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;F-32(H),I;A	I,80(D);L	J,J;P	a0;R	G,G;T	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,40a;A	I,44a;A	G,J;A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22172(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;P	a1;B	H,D;A	40a,H;R	G,G;T	a5;a1:B	32(H),I
A	l0+8(FP),J
A	J,N;A(I)(N*1),N;L	N,N;X	a2;A	N,N;A(I)(N*1),I;K	I,$1;X	a2;B	H,D;A	40a,H;R	G,G;T	a5;a2:B	H,D;A	44a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22173(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:A	D,G;B	H,D;A	40a,H;a5:A	H,80(D);A	G,D
A D,r0+16(FP)
V

TEXT ·Fn22195(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,I;A(I)(H*1),I;L	I,I;X	a0;A	I,I;A(H)(I*1),I;K	I,$1;P	a3;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F	140(J),I;A(I)(H*1),J;A	J,36a;Q$16,J;A$64,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18832(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A	36a,J;Q$80,J;A$64,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18832(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:B	32(H),G
A	l0+8(FP),H
Q$136,H;A$0,(G)(H*1);A$1,D
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn22197(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;F-32(H),I;A	I,80(D);L	J,J;P	a0;R	G,G;T	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,40a;A	I,44a;A	G,J;A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22193(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;P	a1;B	H,D;A	40a,H;R	G,G;T	a5;a1:B	32(H),I
A	l0+8(FP),J
A	J,N;A(I)(N*1),N;L	N,N;X	a2;A	N,N;A(I)(N*1),I;K	I,$1;X	a2;B	H,D;A	40a,H;R	G,G;T	a5;a2:B	H,D;A	44a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22194(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:A	D,G;B	H,D;A	40a,H;a5:A	H,80(D);A	G,D
A D,r0+16(FP)
V

TEXT ·Fn22385(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B D,(c);M ·gcasmFwdFn17984(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a5;A	D,68a;B	G,D
A	l0+8(FP),J
A$9376737,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18003(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;A	D,60a;A	68a,J;L	J,J;P	a0;R	G,G;T	a4;a0:L	D,D;P	a1;R	G,G;T	a4;a1:A	D,G;B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn17991(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;P	a2;A	68a,J;R	G,G;T	a4;a2:B	H,D;A	68a,J
A	l1+12(FP),G
A	l2+16(FP),N
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17992(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;P	a3;A	68a,J;R	G,G;T	a4;a3:B	H,D;A	68a,J
A	l3+20(FP),G
A$64,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17995(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;Aa	CL;U	CL,G;A	68a,J;a4:A	G,64a;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn17985(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;A	60a,J;B D,(c);A J,8a;M ·gcasmFwdFn17981(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:R	D,D
A D,r0+24(FP)
V
a6:A	64a,D
A D,r0+24(FP)
V

TEXT ·Fn22431(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);B D,(c);A J,8a;M ·gcasmFwdFn22226(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a6;L	D,D;P	a5
A	l0+8(FP),J
L	J,J;P	a0;R	G,G;T	a4;a0:B	32(G),H;A$24512256,D;A$7,I;T	a2;a1:AG	N;A	44a,D;Q$8,D;B	H,G
A	l0+8(FP),J
B	I,H;A	N,I;a2:A	D,44a;A	I,40a;F	4(D),I;A	I,I;A(H)(I*1),H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a6;B	32(H),I;L	D,D;P	a3;A	40a,N;K	N,$1;P	a1;R	G,G;T	a4;a3:A	44a,G;A	G,G;A(G)(I*1),G;a4:A	G,D;a5:
A D,r0+16(FP)
V
a6:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn22544(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;L	G,G;X	a0;A	G,O;U(H)(O*1),O;L	O,O;P	a3;a0:L	N,N;P	a1;A	J,O;A(H)(O*1),H;L	H,H;P	a2;a1:A	N,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn22541(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a4
A D,r0+24(FP)
V
a2:A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22545(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a4
A D,r0+24(FP)
V
a3:B D,(c);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;A$9130118,J;A$208,G;A$8498580,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;A$57,J;A$122,G;A$8563699,N;R	I,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+24(FP)
V
a5:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn22576(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
F	328(J),G;j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn17985(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G
A	l0+8(FP),H
Q$324,H;A	H,52a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17981(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;A	52a,H;B$0,(G)(H*1)
A	l0+8(FP),H
Q$8,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17726(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l0+8(FP),I
Q$4,I;A(I)(H*1),J;A$9130214,G;A$348,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H
A	l0+8(FP),I
Q$336,I;A(I)(H*1),J;A$9130214,G;A$349,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
A$9130214,G;A$350,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:
V

TEXT ·Fn22592(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a1
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;F	4(J),I;A(I)(H*1),J;A$9131400,G;A$118,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H
A	l0+8(FP),J
F	8(J),I;A(H)(I*1),I;K	I,$1;X	a0;F	16(J),G;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn17890(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H
A	l0+8(FP),I
Q$24,I;A(I)(H*1),J;A$9131400,G;A$121,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H
A	l0+8(FP),I
Q$20,I;A(I)(H*1),J;A$9131400,G;A$122,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
a0:A$9131400,G;A$124,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),H
K	40(H),$0;P	a2;a1:
V
a2:
V

TEXT ·Fn2276(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	G,G;X	a0;A	J,O;A(H)(O*1),O;L	O,O;X	a2;a0:
A	J,l0+8(FP)
F	16(J),G;A	G,52a;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	52a,H;B$0,(G)(H*1)
A	l0+8(FP),H
F	24(H),I;A(I)(G*1),J;L	J,J;X	a1;A	I,52a;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),G;A	52a,H;A$0,(G)(H*1)
A	l0+8(FP),H
a1:F	36(H),J;A$-1,(G)(J*1);Q$44,H;r$-2,(G)(H*1);R	D,D
A D,r0+16(FP)
V
a2:R	G,G;A$9075861,N;A	G,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn2270(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn22982(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	16(J),I;w(H)(I*1),I;AF$1,I;AD	a0;F	18(J),N;U(H)(N*1),N;K	N,$1;X	a5;a0:AF$4,I;AD	a1;F	12(J),G;A(H)(G*1),G;AF$10,I;AD	a3;A	J,J;A(J)(H*1),H;F(H)(G*1),D
A D,r0+16(FP)
V
a1:AF$0,I;AD	a2;R	G,G;T	a3;a2:
B	D,m+0(FP)
A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn22983(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a4;A	D,G;a3:A	G,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V
a5:F	12(J),G;A(H)(G*1),D
A D,r0+16(FP)
V

TEXT ·Fn23008(SB),$32-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;F	50(J),O;w(O)(I*1),O;L	O,O;P	a0;F	1(J),O;U(I)(O*1),W;AE$2,W;u	R9B,(I)(O*1);F	116(J),O;A(O)(I*1),O;F	56(O),W;F	26(O),S;F	64(O),Y;F	70(J),Z;w(Z)(I*1),Z;Q	Z,Z;Q(I)(Y*1),Z;A	Z,Y;AB	Z;F	80(O),d;j	I,d;C(d),d;B	64(D),g;A(W)(I*1),W;w(S)(I*1),S;U(Y)(I*1),Y;U(I)(Z*1),I;f	g,d;v	a2;B	56(D),Z;n$4,d;B(Z)(d*1),g;B	8(Z)(d*1),H;B	Ty5(SB),Z;f	g,Z;P	a1
B	D,m+0(FP)
B(H),Z;y$8,Y;AE	I,Y;r	Y,S;F(S)(W*1),G;F	32(J),N;A	O,J;M	Z
B	m+0(FP),I
K	40(I),$0;X	a0
V
a0:
V
a1:B	g,D;B	Z,J;B	Ty1(SB),G;M	Tsig(SB);a2:M	Tbnd(SB);AA	D,D

TEXT ·Fn2309(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,56a;F-16(N),I;A	I,80(D);F-12(N),O;A	J,(H)(O*1);A	I,O;A$128,(H)(O*1);B	·_consts+104(SB),O;A(H)(O*1),J;A	J,60a;A$9614441,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37939(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a0;A	60a,J
A	l1+12(FP),G
A$128,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn2249(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$10,J;A	60a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37942(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0;A$10,J;A	60a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37942(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:A	56a,D;A	D,80(H)
V

TEXT ·Fn23136(SB),$72-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),O;F-32(O),W;A	W,80(D);B	·_consts+664(SB),S;B	·_consts+1104(SB),Y;A(Y)(H*1),Z;A(S)(H*1),S;L	Z,Z;P	a0;A$28255024,(H)(Y*1);A$28255024,Z;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
A	O,52a;A	W,60a;A	S,56a;K	S,$76;v	a1;R	S,S;a1:
B	D,m+0(FP)
B	·_consts+1112(SB),I;F(I)(S*2),I;A	I,I;w(H)(I*1),J;F	20(Z),I;A(I)(H*1),G;Q$26781896,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37851(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;A	52a,N;F-16(N),O;A	O,O;A	D,(I)(O*1);F-20(N),O;F-24(N),W;Q$-28,N;A	60a,S;A	S,Y
A	l2+16(FP),Z
L	Z,Z;A$9844351,d;t	Z,d;A	d,(I)(O*1)
A	l1+12(FP),O
A	O,(I)(W*1);A	56a,O;A	O,(I)(N*1)
A	l3+20(FP),N
A	N,(I)(Y*1);B	H,D
A	l0+8(FP),J
A$8633691,G;A	S,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn22847(SB)
B	m+0(FP),H
K	40(H),$0;X	a2
V
a2:A	52a,D;A	D,80(H)
V

TEXT ·Fn2323(SB),$0-24
E
B m+0(FP),D
B l0+8(FP),J
B	J,D;n$56,D;B	J,G;r$65280,J;n$40,J;Ah	J,D;B	G,H;r$16711680,G;n$24,G;A$4278190080,J;Aw	H,J;n$8,J;Ah	G,J;Ah	J,D;B	H,G;AS$8,H;A$4278190080,J;Aw	J,H;B	G,J;AS$24,G;r$16711680,G;Ah	G,H;B	J,G;AS$40,J;r$65280,J;AS$56,G;Ah	J,G;Ah	H,G;Ah	G,D
B D,r0+16(FP)
V

TEXT ·Fn23394(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),O;A	O,80(D);F	4(J),O;F	8(J),W;A(W)(H*1),W;A(O)(H*1),S;A	W,(H)(O*1);F-4(I),Y;K	G,W;AI	a0;A	Y,W;A$0,(H)(W*1);T	af;a0:A	J,Z;A(Z)(H*1),Z;F(Z)(G*1),d;A	d,d;U(d)(H*1),d;A	d,g;s$4,d;K	g,$191;AH	a1;A$1,N;T	ad;a1:K	d,$12;P	a3;F	1(G),d;K	W,d;AH	a2;A	Y,W;A$0,(H)(W*1);T	af;a2:F(Z)(G*1),Z;F	1(Z),Z;A	Z,Z;U(H)(Z*1),d;A$2,N;T	ad;a3:K	d,$13;P	a5;F	2(G),d;K	W,d;AH	a4;A	Y,W;A$0,(H)(W*1);T	af;a4:F(Z)(G*1),g;F	2(g),g;A	g,g;U(H)(g*1),d;F(Z)(G*1),Z;F	1(Z),Z;A	Z,Z;U(H)(Z*1),Z;y$8,Z;AE	Z,d;A$3,N;T	ad;a5:K	d,$14;P	a7;F	4(G),d;K	W,d;AH	a6;A	Y,W;A$0,(H)(W*1);T	af;a6:F(Z)(G*1),g;F	4(g),g;A	g,g;U(H)(g*1),d;F(Z)(G*1),g;F	2(g),g;A	g,g;U(H)(g*1),g;F(Z)(G*1),N;F	1(N),N;A	N,N;U(H)(N*1),N;F(Z)(G*1),Z;F	3(Z),Z;A	Z,Z;U(H)(Z*1),Z;y$16,g;y$24,N;AE	g,N;y$8,Z;AE	N,Z;AE	Z,d;A$5,N;T	ad;a7:F	8(G),d;K	W,d;AH	a8;A	Y,W;A$0,(H)(W*1);T	af;a8:F(Z)(G*1),d;F	1(d),d;A	d,d;U(H)(d*1),d;L	d,d;X	a9;A	Y,W;A$0,(H)(W*1);T	af;a9:F(Z)(G*1),d;F	2(d),d;A	d,d;U(H)(d*1),d;L	d,d;X	aa;A	Y,W;A$0,(H)(W*1);T	af;aa:F(Z)(G*1),d;F	3(d),d;A	d,d;U(H)(d*1),d;L	d,d;X	ab;A	Y,W;A$0,(H)(W*1);T	af;ab:F(Z)(G*1),d;F	4(d),d;A	d,d;U(H)(d*1),d;L	d,d;X	ac;A	Y,W;A$0,(H)(W*1);T	af;ac:F(Z)(G*1),g;F	8(g),g;A	g,g;U(g)(H*1),d;F(Z)(G*1),g;F	6(g),g;A	g,g;U(g)(H*1),g;F(Z)(G*1),N;F	5(N),N;A	N,N;U(N)(H*1),N;F(Z)(G*1),Z;F	7(Z),Z;A	Z,Z;U(Z)(H*1),Z;y$16,g;y$24,N;AE	g,N;y$8,Z;AE	N,Z;AE	Z,d;A$9,N;ad:A	N,Z;A	d,g;A	G,N;j	N,g;j	g,Z;A	W,g;f	g,Z;AD	ae;F	40(J),g;A(g)(H*1),g;l	g,W;A	W,W;f	W,Z;AD	ae;R	d,d;ae:A	Y,W;A	d,(H)(W*1);af:
B	D,m+0(FP)
A	I,56a;A	S,(H)(O*1);Q$-4,I;A(I)(H*1),N;F	40(J),I;A	I,60a;Q(H)(I*1),N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn23398(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	ag
V
ag:B	32(H),G;A	60a,J;Q	D,(G)(J*1);A	56a,D;A	D,80(H)
V

TEXT ·Fn23455(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;L	G,G;X	a0;F	44(G),I;A	N,(H)(I*1);F	72(N),I;A	G,(H)(I*1);F	4(G),I;A(I)(H*1),O;A	O,W;AE$16908288,O;A	O,(H)(I*1);AF$2,W;AD	a2;F	16(N),I;U(H)(I*1),H;K	H,$167;X	a2;A$8562304,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn22913(SB)
B	m+0(FP),H
K	40(H),$0;P	a1
V
a0:A	J,I;A(I)(H*1),J;A	N,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn23323(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:
V
a2:
V

TEXT ·Fn23485(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	120(J),I;A(I)(H*1),I;L	I,I;P	a0;A	J,I;a0:F	92(I),O;A(O)(H*1),W;C	N,S;A	G,J;B	S,G;A$1,Y;y	G,Y;AF	G,W;AI	a1;C	Y,G;C	W,W;Ah	G,W;A	W,(H)(O*1);K	N,$1;P	a1
B	D,m+0(FP)
A	J,52a;A	I,48a;A	Y,44a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn22931(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),H;A	52a,J;A	48a,I;A	44a,Y;a1:F	88(I),D;Af(H)(D*1),G;C(G),G;C	Y,N;Ah	N,G;A	G,(H)(D*1);F	20(I),D;U(H)(D*1),G;AE	J,G;u	CL,(H)(D*1)
V
a2:
V

TEXT ·Fn23486(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	108(J),W;A(H)(W*1),S;F	112(J),Y;A(H)(Y*1),Y;K	Y,S;AN	a1
B	D,m+0(FP)
R	N,N;A	N,I;A	I,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn23055(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;X	a0;R	D,D
A D,r0+16(FP)
V
a0:
A D,r0+16(FP)
V
a1:F	1(S),I;A	I,(H)(W*1);Q$104,J;F(S)(S*4),I;y$2,I;Q(H)(J*1),I;F	1(I),J;B$0,(H)(J*1);A	I,J;u	CL,(H)(J*1);F	9(I),G;B$0,(H)(G*1);F	16(I),G;A$0,(H)(G*1);A	S,D
A D,r0+16(FP)
V

TEXT ·Fn23495(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	108(J),W;A(H)(W*1),S;F	112(J),Y;A(H)(Y*1),Y;K	Y,S;AN	a1
B	D,m+0(FP)
R	N,N;A	G,I;A	N,O;A$9,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn23055(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;X	a0
V
a0:
V
a1:F	1(S),D;A	D,(H)(W*1);F	104(J),D;F(S)(S*4),J;y$2,J;Q(H)(D*1),J;F	16(J),D;A$0,(H)(D*1);F	12(J),D;A$0,(H)(D*1);F	8(J),D;A	G,(H)(D*1);A	J,D;B$9,(H)(D*1)
V

TEXT ·Fn23561(SB),$88-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),O;F-32(O),W;A	W,80(D);F	24(G),S;A	96(D),Y;A	O,Z;l	Y,O;Q$-32,O;A(S)(H*1),S;K	O,$65536;Ad	a0
B	D,m+0(FP)
A	Z,68a;F-64(Z),O;A	O,80(D);A	S,O;A(O)(H*1),Y;L	Y,Y;AW	a2
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
A	W,64a;B	O,72a;Q$8,S;R	Y,Y;T	a5;a0:M Hp1(SB);a1:AA	D,D;T	a1;a2:Q$32,80(D);A	W,N;F-16(Z),O;F-8(Z),S;F-24(Z),Y;B$0,(H)(Y*1);B$0,(H)(N*1);B$0,(H)(O*1);A	I,(H)(S*1);A$15626,(H)(Y*1);F-28(Z),I;A$15659,(H)(I*1);A	W,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn23505(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a3
V
a3:A	68a,D;A	D,80(H)
V
a4:Q$48,S;a5:K	N,Y;X	ac;F	16(S),d;F	13(S),g;w(H)(g*1),G;A(H)(d*1),Z;AF$7,G;AD	a6;F(I)(Z*4),W;F	4(W),W;A	W,W;A(H)(W*1),W;L	W,W;P	a7;A	64a,W;a6:F	44(J),G;A(H)(G*1),W;F	1(W),D;A	D,(H)(G*1);F(I)(Z*4),Z;F	4(Z),Z;A	Z,Z;A	W,(H)(Z*1);A(H)(d*1),Z;F(I)(Z*4),Z;F	4(Z),Z;A	Z,Z;A(H)(Z*1),W;w(H)(g*1),G
B	m+0(FP),D
a7:A	W,(H)(d*1);AF$2,G;AI	a8
A	l1+12(FP),G
A	64a,W;A	68a,Z;T	ac;a8:F	44(S),W;A(H)(W*1),W;A(H)(W*1),W;L	W,W;P	a9
A	l1+12(FP),G
A	64a,W;A	68a,Z;T	ac;a9:A	Y,56a;A	S,60a;T	ab;aa:
A	l0+8(FP),J
A	l3+20(FP),I
A	O,W;ab:A	W,52a;F	24(W),O;A(H)(O*1),N;A	I,G;A$-1,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn23729(SB)
B	m+0(FP),D
B	32(D),H;A	52a,O;Q$44,O;A(O)(H*1),O;L	O,O;P	aa
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),N
B	72a,O;A	64a,W;A	60a,S;A	56a,Y;A	68a,Z;ac:AB	Y;A(H)(O*1),d;K	d,Y;AN	a4;T	a2

TEXT ·Fn23641(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	4(J),H;A(H)(G*1),H;L$532480,H;P	a2;a0:F	8(J),H;A(H)(G*1),H;Q$4,H;U(G)(H*1),G;L	G,G;AY	CL;U	CL,D
A D,r0+16(FP)
V
a1:A	H,D;A	J,H;A	D,J;a2:AF$19,H;AD	a3;F	20(J),H;A(H)(G*1),H;Q$8,H;T	a4;a3:A	J,H;U(H)(G*1),H;K	H,$114;P	a0;F	12(J),H;a4:A	H,H;A(H)(G*1),H;F	4(H),J;A(G)(J*1),J;L$532480,J;P	a1;A	H,J;T	a0

TEXT ·Fn23648(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;F-16(I),O;A	O,80(D);F	7(G),W;U(W)(H*1),W;AF$6,W;AI	a0;F	22(J),W;U(W)(H*1),W;AF$5,W;AD	a2;a0:A	I,52a;F	6(N),W;U(W)(H*1),W;AF$3,W;AI	a1;A	J,W;A(H)(W*1),W;Q$32,W;U(W)(H*1),W;AF$7,W;AI	a2;a1:
B	D,m+0(FP)
A	O,I;A	G,(H)(I*1);A$9557081,G;A	O,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn22913(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	H,D;A	52a,I;a2:A	I,80(D)
V
a3:
V

TEXT ·Fn23798(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	16(I),N;j	H,N;AJ(N),N;L	N,N;AC	a0;Q$8,I;A(I)(H*1),I;T	a1;a0:
A	J,l0+8(FP)
R	G,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a5;B	32(H),N
A	l0+8(FP),J
A	D,I;B	N,H
B	m+0(FP),D
a1:L	I,I;X	a4;F	16(I),N;w(H)(N*1),N;L	N,N;X	a2;A	I,44a;A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn23002(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;B	32(D),G;A	44a,J;F	17(J),H;U(G)(H*1),H;L$144,H;P	a3;A	J,I;B	G,H;a2:F	24(I),G;A(H)(G*1),G;L	G,G;X	a4;A	I,J;a3:B D,(c);A J,8a;M ·gcasmFwdFn22978(SB)
B	m+0(FP),G
K	40(G),$0;P	a5;a4:
V
a5:
V

TEXT ·Fn23836(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	16(I),O;j	H,O;AJ(O),O;L	O,O;AC	a0;F	8(I),D;A(D)(H*1),D;T	a1;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A$8,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a4;B	32(H),H
A	l1+12(FP),G
A	l2+16(FP),N
a1:L	G,G;X	a2;A	N,G;A(H)(G*1),G;Q$16,G;w(H)(G*1),G;B$6148914691236517205,J;BTQ	G,J;AD	a3;a2:L	D,D;X	a3;A	D,D;INCQ(H)(D*1);a3:
V
a4:
V

TEXT ·Fn23838(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	16(I),O;j	H,O;AJ(O),O;L	O,O;AC	a0;F	8(I),D;A(D)(H*1),D;T	a1;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A$8,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a4;B	32(H),H
A	l1+12(FP),G
A	l2+16(FP),N
a1:L	G,G;X	a2;A	N,G;A(H)(G*1),G;Q$16,G;w(H)(G*1),G;B$6148914691236517205,J;BTQ	G,J;AD	a3;a2:L	D,D;X	a3;A	D,D;DECQ(H)(D*1);a3:
V
a4:
V

TEXT ·Fn23889(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	16(I),O;j	H,O;AJ(O),O;L	O,O;AC	a0;F	8(I),G;A(G)(H*1),G;T	a1;a0:A$8,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn23012(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a4;B	32(H),I
A	l0+8(FP),J
A	l2+16(FP),N
A	D,G;B	I,H
B	m+0(FP),D
a1:L	G,G;X	a2;A	G,44a;A	G,G;B	G,48a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn22976(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),G
A	l2+16(FP),H
A	H,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn22988(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;B	48a,I;A	D,(H)(I*1);L	D,D;X	a3;A	44a,D;Q$4,D;AB(H)(D*1);a2:
V
a3:B	G,D
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn22993(SB)
B	m+0(FP),G
K	40(G),$0;P	a4
V
a4:
V

TEXT ·Fn24074(SB),$64-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B l3+24(FP),I
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a9;a0:B	32(D),O;F-32(S),W;A	W,80(D);F	40(G),W;A(O)(W*1),W;F	16(W),S;j	S,O;C(O),O;B	64(D),S;f	S,O;v	a8;B	56(D),S;n$4,O;B(S)(O*1),Y;B	8(S)(O*1),H;B	Ty10(SB),O;f	Y,O;P	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),O;A	W,G;k$-24;M	O;k$24
B	m+0(FP),O
K	40(O),$0;P	a2;L	D,D;X	a1;B	32(O),G;T	a4;a1:B	O,D
A	l0+8(FP),J
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn24082(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+32(FP)
V
a3:L	D,D;X	a5;B	32(H),G;B	H,O;a4:
A	l1+12(FP),H
Q$8,H;A$0,(G)(H*1);T	a6;a5:B	H,O;R	D,D;a6:Q$32,80(O)
A D,r0+32(FP)
V
a7:B	Y,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:AA	D,D;T	a9

TEXT ·Fn24162(SB),$72-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),I;A	I,56a;F-16(I),H;A	H,80(D);Q$-4,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn24163(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;P	a0;A	D,60a;B	32(H),O
A	l3+20(FP),N
A	N,W;A$0,(O)(W*1)
A	l4+24(FP),I
A	I,W;A$0,(O)(W*1)
A	l2+16(FP),G
A	G,W;A(O)(W*1),W;A	56a,S;Q$-4,S;A(S)(O*1),S;Q	W,S;F	4(G),Y;L	W,W;A$0,W;t	S,W;A	W,(O)(Y*1);B	H,D
A	l0+8(FP),J
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn24164(SB);A	60a,D
B	m+0(FP),H
a0:A	56a,G;A	G,80(H)
A D,r0+32(FP)
V
a1:R	D,D
A D,r0+32(FP)
V

TEXT ·Fn24195(SB),$56-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
C l7+36(FP),Y
A	80(D),Z;A	96(D),d;A	Z,g;l	d,Z;K	Z,$65536;AC	a0;M Hp1(SB);T	a4;a0:B	32(D),Z;F-16(g),d;A	d,80(D);F-12(g),d;A	G,(Z)(d*1);F-8(g),d;A	Y,(Z)(d*1);F-4(g),d;F	20(J),G;A	G,(Z)(d*1);F	16(J),d;F	12(J),G;j	Z,G;C(G),G;B	64(D),H;A(Z)(d*1),J;f	H,G;v	a3;B	56(D),Z;n$4,G;B(Z)(G*1),d;B	8(Z)(G*1),H;B	Ty11(SB),Z;f	d,Z;P	a2
B	D,m+0(FP)
A	g,44a;B(H),Z;F-12(g),G;A$15725,Y;M	Z
B	m+0(FP),Z
K	40(Z),$0;X	a1;R	D,D
A D,r0+40(FP)
V
a1:A	44a,G;A	G,80(Z)
A D,r0+40(FP)
V
a2:B	d,D;B	Z,J;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);a4:AA	D,D;T	a4

TEXT ·Fn24308(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:B	32(D),I;F-32(W),O;A	O,80(D);j	·_consts+1120(SB),I;C(I),I;B	64(D),O;f	O,I;v	a5;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty0(SB),I;f	W,I;P	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B(H),I;A$1,J;A$20,G;M	I
B	m+0(FP),I
K	40(I),$0;P	a3;B	32(I),G;L	D,D;P	a1
A	l0+8(FP),H
A	H,H;A$0,(G)(H*1);A$27,D;T	a2;a1:F	8(D),H
A	l2+16(FP),J
A	J,(G)(H*1);A	D,H
A	l1+12(FP),J
A	J,(G)(H*1)
A	l0+8(FP),H
A	H,H;A	D,(G)(H*1);R	D,D;a2:Q$32,80(I)
A D,r0+24(FP)
V
a3:R	D,D
A D,r0+24(FP)
V
a4:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:AA	D,D;T	a6

TEXT ·Fn24321(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),W;F-16(W),S;B	32(D),Y;A	S,80(D);L	G,G;P	a0;A$48,G;T	a2;a0:F	192(G),S;A(S)(Y*1),S;L	S,S;P	a1;A$48,G;T	a2;a1:F-4(W),Z;A$0,(Y)(Z*1);A	S,d;A(d)(Y*1),d;Q$52,d;j	d,Y;C(Y),Y;B	64(D),d;f	d,Y;v	a5;B	56(D),d;n$4,Y;B(d)(Y*1),g;B	8(d)(Y*1),H;B	Ty12(SB),Y;f	g,Y;P	a4
B	D,m+0(FP)
A	N,l2+16(FP)
A	W,32a;A	Z,36a;B(H),Y;Q$-4,W;A	J,G;A$8,N;A	I,O;A	S,J;A	W,I;M	Y
B	m+0(FP),W
K	40(W),$0;P	a3;B	32(W),G;A	36a,H;A(G)(H*1),H
A	l2+16(FP),J
A	J,J;j	J,G;L	H,H;Aa(G);A	D,G;B	W,D;A	32a,W;a2:A	W,80(D);A	G,D
A D,r0+24(FP)
V
a3:R	D,D
A D,r0+24(FP)
V
a4:B	g,D;B	Y,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);AA	D,D

TEXT ·Fn24336(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);K	G,$1;AH	a0;B	32(D),W;F	16(J),S;A(S)(W*1),S;F(S)(G*4),S;F	192(S),S;A	S,S;A(S)(W*1),S;L	S,S;X	a1
B	D,m+0(FP)
A	J,l0+8(FP)
T	a3;a0:A$43,D
A D,r0+16(FP)
V
a1:R	D,D;a2:
A D,r0+16(FP)
V
a3:A	S,Y;A(W)(Y*1),Y;Q$40,Y;A(Y)(W*1),Y;K	Y,$16107;X	a4;B	64(D),W;C	Y,Y;f	W,Y;v	a7;B	56(D),W;n$4,Y;B(W)(Y*1),Z;B	8(W)(Y*1),H;B	Ty12(SB),W;f	Z,W;P	a6;A	S,36a;B(H),W;A	J,G;A$258,N;R	I,I;A	I,O;A	S,J;M	W
B	m+0(FP),W
K	40(W),$0;P	a5;L	D,D;P	a2;B	32(W),S;B	W,D
A	l0+8(FP),J
B	S,W;A	36a,S;a4:Q$4,S;A(S)(W*1),S;L	S,S;P	a3;T	a1;a5:R	D,D
A D,r0+16(FP)
V
a6:B	Z,D;B	W,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);AA	D,D

TEXT ·Fn24342(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a2;B	32(D),G;F	20(J),H;A(G)(H*1),H;L	H,H;X	a1;F	84(H),J;w(J)(G*1),J;L	J,J;X	a0;Q$86,H;AG	J;T	a5;a0:R	D,D;T	a3;a1:R	D,D;T	a3;a2:R	D,D;a3:
A D,r0+16(FP)
V
a4:Q$2,H;AG	J;a5:A	H,I;w(I)(G*1),I;K	I,$16383;BF	SIB;U	SIB,I;AH	a6;L	J,J;P	a4;A	I,D;T	a3;a6:A	I,D;T	a3

TEXT ·Fn2437(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);A	G,J;A$9740302,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	a1
A	l1+12(FP),O
A	O,W;U(W)(I*1),W;L	W,W;X	a0;F	1(O),S;A$8719849,D;A$43,G;T	a8;a0:A$8719849,D;R	G,G;T	a6;a1:A$8623523,D;a2:
A	l0+8(FP),O
F-4(O),W;K	W,$3;AH	a3;B	·_consts+112(SB),W;F(W)(O*1),O;F-4(O),O;A	O,O;U(O)(I*1),O;T	a4;a3:A$1,O;a4:R	J,J;A	O,G;A	D,N
A	l2+16(FP),I
B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn10896(SB)
B	m+0(FP),H
K	40(H),$0;X	a5
V
a5:
V
a6:A	D,W;U(W)(I*1),W;K	G,W;A$8719849,D;t	O,D;T	a2;a7:AB	S;AG	G;A	Y,D;a8:A	D,Y;U(Y)(I*1),Y;K	W,Y;P	ab;L	Y,Y;X	aa;L	G,G;X	a9;A	S,W;U(W)(I*1),W;F	1(D),Y;L	W,W;P	a7;R	W,W;T	ac;a9:A	D,Y;T	ac;aa:A	D,Y;T	ac;ab:A	D,Y;ac:A	Y,D;A	W,G;T	a6

TEXT ·Fn24489(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;F-16(H),S;B	32(D),Y;A	S,80(D);L	J,J;X	a1;F	1075(J),S;U(Y)(S*1),S;AF$6,S;AD	a1;F	2064(J),S;A(S)(Y*1),Z;L	Z,Z;X	a0;Q$4,Z;A(Y)(Z*1),Z;L	Z,Z;AW	a1;a0:
B	D,m+0(FP)
A	H,68a;Q$-4,H;A	N,(Y)(H*1);A(S)(Y*1),H;R	I,I;A	G,O;A	N,W;A	H,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn24490(SB)
B	m+0(FP),H
K	40(H),$0;P	a2;B	H,D;A	68a,H;a1:A	H,80(D)
V
a2:
V

TEXT ·Fn24513(SB),$40-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a5;a0:B	32(D),O;F-32(S),W;A	W,80(D);F	4(J),W;A(W)(O*1),S;L	S,S;X	a1;A	J,Y;A(Y)(O*1),Y;L	Y,Y;X	a1;B	64(D),O;C	Y,Y;f	O,Y;v	a4;B	56(D),O;n$4,Y;B(O)(Y*1),Z;B	8(O)(Y*1),H;B	Ty3(SB),O;f	Z,O;P	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
A	W,28a;B(H),G;A	S,J;M	G
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),O;B	G,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),N
A	28a,W;a1:F	8(J),H;A	N,(O)(H*1);A	G,(O)(W*1);A	J,G;A	I,(O)(G*1);Q$32,80(D)
V
a2:
V
a3:B	Z,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:AA	D,D;T	a5

TEXT ·Fn24622(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	aa;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	8(J),N;A(N)(I*1),N;L	N,N;X	a3;Q$8,N;A	N,N;A(N)(I*1),N;L	N,N;P	a1;A$1,N;T	a2;a1:F	8(N),O;A(O)(I*1),O;Q$12,N;A(I)(N*1),N;K	N,O;SETLS	DIB;U	DIB,N;a2:L	N,N;X	a6;a3:F	4(J),N;A(N)(I*1),J;L	J,J;P	a4;R	G,G;T	a7;a4:A	J,N;A(N)(I*1),N;Q$28,N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a9;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty0(SB),I;f	O,I;P	a8
B	D,m+0(FP)
B(H),I;M	I
B	m+0(FP),I
K	40(I),$0;P	a5;A	D,G;B	I,D;T	a7;a5:R	D,D
A D,r0+16(FP)
V
a6:A$1,G;a7:Q$32,80(D);A	G,D
A D,r0+16(FP)
V
a8:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:AA	D,D;T	aa

TEXT ·Fn24647(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	80(D),O;F-16(O),W;A	W,80(D);F	8(J),S;A(H)(S*1),S;B	S,64a;K	I,$101;AH	a0;B	·_consts+1128(SB),Y;F(Y)(I*4),Y;A	Y,Y;A(Y)(H*1),Y;T	a1;a0:A$8646096,Y;a1:
B	D,m+0(FP)
A	O,60a;Q$-12,O;A	Y,(H)(O*1);A	W,O;A	I,(H)(O*1);A	G,J;A$9519842,G;A	W,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn24486(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H;B	64a,I;A(I)(H*1),J
A	l2+16(FP),I
Q$140,I;A(I)(H*1),G;A$5,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn25526(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
V
a3:B	32(H),D
A	l2+16(FP),G
Q$144,G;U(D)(G*1),J;AE$6,J;u	BL,(D)(G*1);A	60a,D;A	D,80(H)
V

TEXT ·Fn24705(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,48a;F-16(H),I;Q$-4,H;j	32(D),H;A	I,80(D);A	N,(H);A	G,J;A	N,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn24728(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;P	a0;A$27,D;T	a4;a0:A	D,52a;B	32(H),I
A	l0+8(FP),N
A	N,N;B	N,56a;A(I)(N*1),J;A	D,G;B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn25067(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),I;L	D,D;X	a1;B	56a,G;A	D,(I)(G*1);R	D,D;T	a4;a1:B	·_consts+1136(SB),N;j	N,I;C(I),I;B	64(H),N;f	N,I;v	a6;B	56(H),N;n$4,I;B(N)(I*1),D;B	8(N)(I*1),I;B	Ty3(SB),J;f	D,J;P	a5;B(I),G;B	H,D;A	52a,J;B	I,H;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:B	G,H;A$27,D;a4:A	48a,G;A	G,80(H)
A D,r0+24(FP)
V
a5:B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AA	D,D

TEXT ·Fn24757(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	I,56a;F-16(I),H;A	H,80(D);F-8(I),H;A	H,60a;Q$-12,I;A	J,G;A$10,N;A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn24345(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),O
A	l0+8(FP),J
L	J,J;P	a0;A	56a,G;T	a4;a0:L	D,D;P	a1;A	56a,G;T	a4;a1:B	H,D;A$1000,G;R	N,N;A$1,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn24756(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	32(H),O;A	56a,G;F-12(G),J;A	D,(O)(J*1);a4:F-4(G),J;w(J)(O*1),J;L	J,J;X	a5;A	60a,I;A	I,I;A(O)(I*1),I;L	I,I;X	a5;A	I,N;A(O)(N*1),N;K	N,$764702;P	a5;Q$84,I;w(I)(O*1),N;K	N,J;AI	a5;AG	J;AK	J,(O)(I*1);a5:F-12(G),J;A(O)(J*1),D;A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn24825(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);j	·_consts+1120(SB),I;C(I),I;B	64(D),N;f	N,I;v	a6;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty0(SB),I;f	O,I;P	a5
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),I;A$1,J;A$16,G;k$-32;M	I;k$32
B	m+0(FP),I
K	40(I),$0;P	a2;L	D,D;P	a1;A$27,G;T	a4;a1:B	32(I),H;F	8(D),O;A$-1,(H)(O*1)
A	l0+8(FP),J
A$8398663,G;A	D,N;B	I,D;A$16298,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn24522(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:L	D,D;A$0,G;A$27,J;t	J,G;B	H,I;a4:Q$32,80(I);A	G,D
A D,r0+16(FP)
V
a5:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn24878(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;U(H)(I*1),I;F-48(I),N;U	DIB,N;K	N,$9;v	a0;A$1,G;T	a2;a0:AB	J;U(J)(H*1),J;F-48(J),N;U	DIB,N;K	N,$9;AH	a1;B	·_consts+1144(SB),O;Q	O,I;U(I)(H*1),I;Q	O,J;U(J)(H*1),J;A	G,G;r$15,I;Q	I,I;F(I)(I*4),I;r$15,J;Q	I,J;A	J,(H)(G*1);K	N,$9;a1:BF	CL;U	CL,G;a2:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn24931(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:B	32(D),I;F-32(W),O;A	O,80(D);F	4(N),O;B	·_consts+1136(SB),W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),J;f	S,W;v	a8;B	56(D),I;n$4,W;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty3(SB),I;f	S,I;P	a7
B	D,m+0(FP)
A	N,l2+16(FP)
A	O,28a;B(H),G;M	G
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;A	28a,N;A$0,(I)(N*1)
A	l2+16(FP),N
F	8(N),O;B	·_consts+1136(SB),W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),J;f	S,W;v	a6;B	56(D),I;n$4,W;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty3(SB),I;f	S,I;P	a5;A	O,28a;B(H),G;M	G
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;A	28a,N;A$0,(I)(N*1);B	·_consts+1136(SB),N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a4;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),J;f	O,J;P	a3;B(H),G
A	l2+16(FP),J
M	G
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:Q$32,80(G)
V
a3:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:AA	D,D;T	a9

TEXT ·Fn24957(SB),$0-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
B l2+24(FP),N
C l3+32(FP),I
B	32(D),D;F	16(J),H;B	G,(D)(H*1);A	J,H;B	G,(D)(H*1);F	48(J),H;B$0,(D)(H*1);F	32(J),H;B$1000000,(D)(H*1);F	24(J),H;B	N,(D)(H*1);F	8(J),H;B	N,(D)(H*1);F	40(J),H;B	G,(D)(H*1);A	I,G;B(D)(G*1),G;F	56(J),H;B	G,(D)(H*1);F	8(I),G;B(G)(D*1),G;F	64(J),H;B	G,(D)(H*1);F	72(J),G;U(D)(G*1),H;r$254,H;u	DL,(D)(G*1)
V

TEXT ·Fn25039(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	208(J),N;A(N)(I*1),N;L	N,N;P	a1;R	G,G;T	a5;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
T	a3;a2:B	I,D
A	l0+8(FP),J
B	N,I;A	O,N;a3:A	N,O;A(O)(I*1),O;Q$32,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a8;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty0(SB),I;f	W,I;P	a7;A	N,28a;B(H),I;A	N,G;M	I
B	m+0(FP),I
K	40(I),$0;P	a6;L	D,D;P	a4;B	32(I),N;A	28a,O;Q$4,O;A(O)(N*1),O;L	O,O;P	a2;a4:A	D,G;B	I,D;a5:Q$32,80(D);A	G,D
A D,r0+16(FP)
V
a6:R	D,D
A D,r0+16(FP)
V
a7:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn25070(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:F-32(O),I;A	I,80(D);L	J,J;X	a1
B	D,m+0(FP)
T	a3;a1:Q$32,80(D)
V
a2:B	32(D),N;A	I,J;a3:F	4(J),I;A(I)(N*1),I;A	J,O;B	·_consts+1136(SB),W;j	N,W;C(W),W;B	64(D),S;A(O)(N*1),N;f	S,W;v	a8;B	56(D),S;n$4,W;B(W)(S*1),Y;B	8(W)(S*1),H;B	Ty3(SB),W;f	Y,W;P	a7;A	J,24a;A	I,28a;B	O,32a;B(H),G;A	N,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),I;B	32a,N;A$0,(I)(N*1);B	·_consts+1136(SB),N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a6;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),J;f	O,J;P	a5;B(H),G;A	24a,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a4;A	28a,I;L	I,I;P	a2;T	a1;a4:
V
a5:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	Y,D;B	W,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn25071(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;P	a0;A$1,D;T	a2;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;L	D,D;X	a1
B	m+0(FP),G
B	32(G),G;F-1(D),H
A	l0+8(FP),J
T	a4;a1:A$1,D;a2:
A D,r0+16(FP)
V
a3:AB	J;AG	H;a4:A	J,I;j	G,I;AO(I),I;L	I,I;SETGE	SIB;U	SIB,I;Ad	a5;L	H,H;P	a3;A	I,D;T	a2;a5:A	I,D;T	a2

TEXT ·Fn25094(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),G;A	96(D),H;A	G,I;l	H,G;K	G,$65536;AC	a0;M Hp1(SB);T	a5;a0:B	32(D),G;F-32(I),H;A	H,80(D);F	8(J),H;A(G)(H*1),J;L	J,J;X	a1
B	D,m+0(FP)
A	H,44a;A	J,40a;Q$36,J;B D,(c);A J,8a;M ·gcasmFwdFn24796(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;A	40a,J;Q$40,J;B D,(c);A J,8a;M ·gcasmFwdFn24664(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;A	40a,J;Q$4,J;B D,(c);A J,8a;M ·gcasmFwdFn24276(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I;j	·_consts+1136(SB),I;C(I),I;B	64(D),N;f	N,I;v	a4;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),J;f	O,J;P	a3;B(H),G;A	40a,J;k$-16;M	G;k$16
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),D;A	44a,H;B	D,J;B	G,D;B	J,G;a1:A$0,(G)(H*1);Q$32,80(D)
V
a2:
V
a3:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:T	a5

TEXT ·Fn25108(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;X	a0;L	G,G;X	a0;B	32(D),H;R	D,D;T	a3;a0:AE	J,G;L	G,G;Aa	CL;U	CL,G;a1:A	G,D
A D,r0+16(FP)
V
a2:AB	J;AB	G;A	I,D;a3:A	G,I;U(I)(H*1),I;A	J,N;U(N)(H*1),N;A	I,O;R	N,I;AO	SIB,I;AE	D,I;L	N,N;X	a4;L	O,O;P	a2;A	I,G;T	a1;a4:A	I,G;T	a1

TEXT ·Fn25162(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	60(J),G;A$0,(D)(G*1);F	52(J),G;B$0,(D)(G*1);F	44(J),G;B$0,(D)(G*1);F	36(J),G;B$0,(D)(G*1);F	28(J),G;B$0,(D)(G*1);F	20(J),G;B$0,(D)(G*1);F	12(J),G;B$0,(D)(G*1);F	62(J),G;u$3,(D)(G*1);F	8(J),G;F	52(J),H;A	H,(D)(G*1);F	4(J),G;F	44(J),H;A	H,(D)(G*1);A	J,G;F	12(J),H;A	H,(D)(G*1)
V

TEXT ·Fn25170(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;A	J,N;A(N)(I*1),O;L	O,O;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	N,32a;T	a2;a0:F	40(J),D;B$0,(I)(D*1);F	32(J),D;B$0,(I)(D*1);F	24(J),D;B$0,(I)(D*1);F	16(J),D;B$0,(I)(D*1);F	8(J),D;B$0,(I)(D*1);B$0,(I)(N*1)
V
a1:
A	l0+8(FP),J
B	32a,N;A	28a,O;a2:A	O,W;A(I)(W*1),W;B	·_consts+1136(SB),S;j	S,I;C(I),I;B	64(D),S;f	S,I;v	a5;B	56(D),S;n$4,I;B(S)(I*1),Y;B	8(S)(I*1),H;B	Ty3(SB),I;f	Y,I;P	a4;A	W,28a;B(H),G;A	O,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),I;A	28a,N;L	N,N;P	a1
A	l0+8(FP),J
B	32a,N;T	a0;a3:
V
a4:B	Y,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);AA	D,D

TEXT ·Fn25316(SB),$40-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;K	I,$65536;AC	a0;M Hp1(SB);T	a4;a0:B	32(D),I;F-32(W),O;A	O,80(D);F	8(J),O;A(O)(I*1),W;F	36(W),S;A	W,W;A(S)(I*1),Y;A	G,(I)(S*1);A(W)(I*1),W;Q$48,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a3;B	56(D),W;n$4,I;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty8(SB),I;f	S,I;P	a2
B	D,m+0(FP)
A	O,28a;A	Y,24a;B(H),I;M	I
B	m+0(FP),I
K	40(I),$0;X	a1;R	D,D
A D,r0+24(FP)
V
a1:B	32(I),G;A	28a,H;A(H)(G*1),H;Q$36,H;A	24a,J;A	J,(G)(H*1);Q$32,80(I)
A D,r0+24(FP)
V
a2:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);a4:AA	D,D;T	a4

TEXT ·Fn25348(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	ab;a0:B	32(D),I;F-32(O),N;A	N,80(D);A	G,N;B	·_consts+1136(SB),O;j	I,O;C(O),O;B	64(D),W;A(N)(I*1),J;f	W,O;v	aa;B	56(D),I;n$4,O;B(O)(I*1),N;B	8(O)(I*1),H;B	Ty3(SB),I;f	N,I;P	a9
B	D,m+0(FP)
A	G,l1+12(FP)
B(H),G;M	G
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I
A	l1+12(FP),N
F	28(N),O;B	·_consts+1136(SB),W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),J;f	S,W;v	a8;B	56(D),I;n$4,W;B(W)(I*1),O;B	8(W)(I*1),H;B	Ty3(SB),I;f	O,I;P	a7;B(H),G;M	G
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I
A	l1+12(FP),N
F	20(N),O;B	·_consts+1136(SB),W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),J;f	S,W;v	a6;B	56(D),I;n$4,W;B(W)(I*1),O;B	8(W)(I*1),H;B	Ty3(SB),I;f	O,I;P	a5;B(H),G;M	G
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;j	·_consts+1136(SB),I;C(I),I;B	64(D),N;f	N,I;v	a4;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),J;f	O,J;P	a3;B(H),G
A	l1+12(FP),J
M	G
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:Q$32,80(G)
V
a3:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:B	N,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:AA	D,D;T	ab

TEXT ·Fn25349(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a3
B	D,m+0(FP)
B	32(D),I;F	36(J),N;A	N,O;A(I)(O*1),O;L	O,O;P	a0;A	J,N;B	·_consts+1136(SB),O;j	I,O;C(O),O;B	64(D),W;A(N)(I*1),I;f	W,O;v	ab;B	56(D),N;n$4,O;B(O)(N*1),W;B	8(O)(N*1),H;B	Ty3(SB),N;f	W,N;P	aa
A	J,l0+8(FP)
B(H),G;A	I,J;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I
A	l0+8(FP),N
F	28(N),O;B	·_consts+1136(SB),W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),J;f	S,W;v	a9;B	56(D),I;n$4,W;B(W)(I*1),O;B	8(W)(I*1),H;B	Ty3(SB),I;f	O,I;P	a8;B(H),G;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I
A	l0+8(FP),N
F	20(N),O;B	·_consts+1136(SB),W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),J;f	S,W;v	a7;B	56(D),I;n$4,W;B(W)(I*1),O;B	8(W)(I*1),H;B	Ty3(SB),I;f	O,I;P	a6;B(H),G;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;j	·_consts+1136(SB),I;C(I),I;B	64(D),N;f	N,I;v	a5;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),J;f	O,J;P	a4;B(H),G
A	l0+8(FP),J
k$-16;M	G;k$16
B	m+0(FP),G
K	40(G),$0;P	a1;T	a3;a0:A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn24677(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:
V
a3:
V
a4:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:B	W,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);AA	D,D

TEXT ·Fn25362(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-32(W),O;A	O,80(D);A	N,O;B	·_consts+1136(SB),W;j	I,W;C(W),W;B	64(D),S;A(I)(O*1),J;f	S,W;v	a6;B	56(D),I;n$4,W;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty3(SB),I;f	S,I;P	a5
B	D,m+0(FP)
A	N,l2+16(FP)
B	O,40a;B(H),G;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;B	40a,H;A$0,(G)(H*1)
A	l2+16(FP),J
Q$20,J;B D,(c);A J,8a;M ·gcasmFwdFn25153(SB)
B	m+0(FP),D
K	40(D),$0;P	a1
A	l2+16(FP),J
Q$4,J;B D,(c);A J,8a;M ·gcasmFwdFn25153(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;j	·_consts+1136(SB),I;C(I),I;B	64(D),N;f	N,I;v	a4;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),J;f	O,J;P	a3;B(H),G
A	l2+16(FP),J
k$-16;M	G;k$16
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:Q$32,80(G)
V
a3:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn25402(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),N;A	N,56a;F-32(N),H;A	H,60a;F-16(N),I;j	32(D),I;A	H,80(D);A$0,(I);Q$-16,N;A$3,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn14043(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;AC	a0;A$-1,D;T	a3;a0:AF$2,D;AD	a1;R	D,D;T	a3;a1:B	32(H),I;A	60a,N;A	N,O;AE$4,D;A	D,(I)(O*1);B	H,D
A	l0+8(FP),J
A$4,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn14043(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:A	56a,G;A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn25425(SB),$120-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),N;A	N,76a;F-48(N),I;A	I,80a;A	I,80(D);j	·_consts+1152(SB),H;A(H),J;Q$-40,N;A	N,92a;A$1,G;B D,(c);A J,8a;B G,16a;A N,24a;M ·gcasmFwdFn37745(SB);C 32a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	a0;B	·_consts+664(SB),O;A	D,(I)(O*1);B	H,G;A	76a,O;A$-1,D;T	a1;a0:A	76a,O;F-16(O),W;F-4(O),S;A$0,(I)(S*1);F-40(O),S;B(S)(I*1),S;A	W,W;F-8(O),Y;B	S,Z;AS$1,S;B$-8543223759426509416,D;B	H,G;MULQ	S;AS$28,H;Av$1000000000,H,S;BA	S,Z;B	H,(I)(W*1);A	Z,(I)(Y*1);R	D,D;a1:F-32(O),H;A	H,80(G);L	D,D;X	a3;A	80a,W;A	W,80(G);K	O,$32;X	a2;A	H,84a;F-40(O),H;A	H,88a;B$0,(I)(H*1);B	G,D;R	J,J;A$1000,G;A	92a,N;B D,(c);A J,8a;B G,16a;A N,24a;M ·gcasmFwdFn37745(SB);C 32a,D
B	m+0(FP),H
B	32(H),I;A	88a,O;B(O)(I*1),O;A	84a,W;A	W,S;A	76a,Y;F-24(Y),Z;B	O,d;AS$1,O;B$-8543223759426509416,D;B	H,G;MULQ	O;AS$28,H;Av$1000000000,H,O;BA	O,d;A	d,O;A$2199023256,d;Ar	d,O;AS$41,O;B	H,(I)(S*1);B	O,(I)(Z*1);A	W,H;A	Y,O;a2:A	H,80(G);A	H,D;F-24(O),H;B(I)(D*1),D;A(I)(H*1),H;T	a4;a3:B	I,104a;F-16(O),G;F-8(O),H;A(H)(I*1),D;B(G)(I*1),G;B	G,96a;A$1000,J;A D,(c);A J,4a;M Hp57(SB);C 8a,D
B	m+0(FP),G
A	76a,O;B	104a,I;A	D,H;B	96a,D;a4:
A	l0+8(FP),J
F	8(J),N;A	H,(I)(N*1);A	J,H;B	D,(I)(H*1);A	O,80(G)
V

TEXT ·Fn25426(SB),$40-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;B(H)(I*1),I;A	G,N;BA(H)(N*1),I;B$9223372036854774,N;f	N,I;Ad	a1;B$-9223372036854774,N;f	N,I;AW	a0;B$-9223372036854775808,D
B D,r0+16(FP)
V
a0:B	I,24a;F	8(J),I;A(H)(I*1),D;Q$8,G;l(H)(G*1),D;A$1000,J;A D,(c);A J,4a;M Hp57(SB);C 8a,D;B	24a,G;Av$1000,G,G;C	D,H;Af(H)(G*1),D
B D,r0+16(FP)
V
a1:B$9223372036854775807,D
B D,r0+16(FP)
V

TEXT ·Fn25427(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;B(H)(I*1),I;A	G,N;BA(H)(N*1),I;B$9223372036853,N;f	N,I;Ad	a1;B$-9223372036853,N;f	N,I;AW	a0;B$-9223372036854775808,D
B D,r0+16(FP)
V
a0:Q$8,J;j	H,J;C(J),J;Q$8,G;j	H,G;C(G),G;Av$1000000,I,H;Af(J)(H*1),D;BA	G,D
B D,r0+16(FP)
V
a1:B$9223372036854775807,D
B D,r0+16(FP)
V

TEXT ·Fn25475(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	1624(J),S;U(S)(H*1),Y;AF$0,Y;AD	a0;R	D,D;T	a3;a0:
B	D,m+0(FP)
A	S,76a;F	1500(J),Y;F	492(J),Z;A(H)(Y*1),Y;A$15,(H)(Z*1);L	N,N;P	a1;R	H,H;T	a2;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	Y,72a;A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
A	72a,Y;A	D,H
B	m+0(FP),D
a2:A	N,I;A	H,O;A$1,W;A	G,N;A	Y,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn25474(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a4;L	D,D;P	a3;B	32(H),G;A	76a,H;U(H)(G*1),J;AE$1,J;u	BL,(G)(H*1);R	D,D;a3:
A D,r0+24(FP)
V
a4:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn25518(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	1624(J),H;U(H)(G*1),H;AF$1,H;AD	a0;R	G,G;T	a3;a0:F	24(J),I;A(I)(G*1),I;F	1452(J),N;A(N)(G*1),N;K	N,I;X	a1;A$1,G;T	a3;a1:F	1623(J),I;U(I)(G*1),I;A	H,N;r$8,H;AE	H,I;L	I,I;P	a2;F	56(J),H;A(H)(G*1),H;L	H,H;X	a2;F	1548(J),H;A(H)(G*1),H;Q$1432,J;A(J)(G*1),G;K	G,H;AD	a2;A$1,G;T	a3;a2:L$12,N;AY	CL;U	CL,G;a3:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn25668(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),H;A	96(D),I;A	H,N;l	I,H;B	32(D),I;K	H,$65536;AC	a0;M Hp1(SB);T	a6;a0:F-32(N),H;A	H,80(D);L	G,G;X	a3;A	G,G;A(G)(I*1),H;L	H,H;X	a3
B	D,m+0(FP)
A	J,l0+8(FP)
B	G,40a;F	8(H),G;A(G)(I*1),J;B D,(c);A J,8a;M ·gcasmFwdFn18030(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I
A	l0+8(FP),G
F	12(G),N;j	I,N;C(N),N;B	64(D),O;B	40a,W;A(W)(I*1),J;f	O,N;v	a5;B	56(D),I;n$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty6(SB),I;f	O,I;P	a4;B(H),I;k$-16;M	I;k$16
B	m+0(FP),I
K	40(I),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:B	32(I),G;B	40a,H;A$0,(G)(H*1);B	I,D;a3:Q$32,80(D);R	D,D
A D,r0+16(FP)
V
a4:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn25674(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
B	32(D),H;A	W,W;A(W)(H*1),J;A	N,N;B	N,64a;A(N)(H*1),N;A	N,56a;F	16(J),W;A	W,60a;A	N,(H)(W*1);F	12(J),N;A	G,(H)(N*1);F	4(J),N;A	O,(H)(N*1);A	J,N;A	I,(H)(N*1);A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn14998(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;P	a0;B	32(H),I;A	60a,O;A(O)(I*1),O;L	O,O;P	a3;a0:B	H,D
A	l0+8(FP),J
A$-29,G;A$8911354,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn25714(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+32(FP)
V
a2:
A D,r0+32(FP)
V
a3:A	56a,G;l	O,G;B	64a,H;A	G,(I)(H*1);R	D,D
A D,r0+32(FP)
V

TEXT ·Fn25676(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	96(D),I;A	H,O;l	I,H;K	H,$65536;AC	a0;M Hp1(SB);T	a8;a0:B	32(D),H;F-32(O),I;A	I,80(D);A	N,I;A(H)(I*1),N;L	N,N;X	a5
B	D,m+0(FP)
A	J,l0+8(FP)
B	I,56a;A	N,52a;L	G,G;X	a1;A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn14995(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),I;T	a2;a1:A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn15010(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),I;a2:
A	l0+8(FP),G
F	12(G),N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a7;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty6(SB),J;f	O,J;P	a6;B(H),I;A	52a,J;k$-24;M	I;k$24
B	m+0(FP),I
K	40(I),$0;X	a4;a3:R	D,D
A D,r0+24(FP)
V
a4:B	32(I),H;B	I,D;B	56a,I;a5:A$0,(H)(I*1);Q$32,80(D);R	D,D
A D,r0+24(FP)
V
a6:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn25717(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
A	J,G;j	32(D),G;B(G),D;B	D,G;n$56,G;B	D,H;r$65280,H;n$40,H;Ah	G,H;B	D,G;r$16711680,G;n$24,G;A$4278190080,J;Aw	D,J;n$8,J;Ah	G,J;Ah	H,J;B	D,G;AS$8,G;A$4278190080,H;Aw	H,G;B	D,H;AS$24,H;r$16711680,H;Ah	H,G;B	D,H;AS$40,H;r$65280,H;AS$56,D;Ah	H,D;Ah	G,D;Ah	J,D
B D,r0+16(FP)
V

TEXT ·Fn25799(SB),$16-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),N;A	N,80(D);F-4(I),N;A$0,(H)(N*1);F-8(I),O;A$0,(H)(O*1);F-4(I),W;F-8(I),S;A	W,W;A	S,S;A(S)(H*1),Y;A(W)(H*1),Z;K	G,Y;v	a0;A	N,4a;T	a5;a0:A	Y,(H)(S*1);A	Z,(H)(W*1);AF$3,Z;AI	a1;R	G,G;T	a3;a1:A(O)(H*1),O;K	G,O;X	a2;F(J)(O*1),G;A	G,G;U(H)(G*1),G;L	G,G;X	a2;R	G,G;T	a3;a2:A(N)(H*1),G;a3:A	I,80(D);A	G,D
A D,r0+16(FP)
V
a4:A	4a,N;a5:F(J)(Y*1),d;A	d,d;U(H)(d*1),d;Q$-43,d;U	R13B,g;K	g,$58;AH	a0;A	d,d;B$288230376218853357,N;BTQ	d,N;AD	ao;A	Z,0a;B	·_consts+1160(SB),d;F(d)(g*2),d;A	d,d;w(H)(d*1),d;A	d,g;r$60,d;r$3,Z;AE	d,Z;Q$-4,Z;C	Z,Z;f	Z,$29;AH	an;Af ·Fn25799_jt244(SB),d;T(d)(Z*8);AM$0x0F;AM$0x1F;AM$0x80;Aq$0x44CD1517;AM$0x0F;AM$0x1F;AM$0x80;Aq$0xBB32EAE8;T a6;AM$0x0F;AM$0x1F;AM$0x80;Aq$0x2C39C72F;AM$0x0F;AM$0x1F;AM$0x80;Aq$0xD3C638D0;T an;AM$0x0F;AM$0x1F;AM$0x80;Aq$0x44DE9288;AM$0x0F;AM$0x1F;AM$0x80;Aq$0xBB216D77;T a7;AM$0x0F;AM$0x1F;AM$0x80;Aq$0x4A09077A;AM$0x0F;AM$0x1F;AM$0x80;Aq$0xB5F6F885;T a8;AM$0x0F;AM$0x1F;AM$0x80;Aq$0x4A008BE0;AM$0x0F;AM$0x1F;AM$0x80;Aq$0xB5FF741F;T aa;AM$0x0F;AM$0x1F;AM$0x80;Aq$0x49FD81A2;AM$0x0F;AM$0x1F;AM$0x80;Aq$0xB6027E5D;T ab;AM$0x0F;AM$0x1F;AM$0x80;Aq$0x4A05F4BD;AM$0x0F;AM$0x1F;AM$0x80;Aq$0xB5FA0B42;T ac;AM$0x0F;AM$0x1F;AM$0x80;Aq$0x26FB9EF5;AM$0x0F;AM$0x1F;AM$0x80;Aq$0xD904610A;T ae;AM$0x0F;AM$0x1F;AM$0x80;Aq$0x27040478;AM$0x0F;AM$0x1F;AM$0x80;Aq$0xD8FBFB87;T af;a6:A	0a,Z;L$60,Z;P	ah;AE	g,Z;T	ag;a7:A	0a,Z;L$60,Z;P	ai;AE$4,Z;T	ag;a8:A	0a,Z;AF$4,Z;AD	a9;r$384,Z;AE$17,Z;a9:AE	g,Z;AE$64,Z;T	ag;aa:A	0a,Z;AE	g,Z;AE$64,Z;T	ag;ab:A	0a,Z;AE$72,Z;T	ag;ac:A	0a,Z;AF$4,Z;AI	aj;AF$3,Z;AD	ad;AE	g,Z;T	ag;ad:r$448,Z;AE	g,Z;AE$1,Z;T	ag;ae:A	0a,Z;AF$3,Z;AD	ak;r$448,Z;AE$2,Z;T	ag;af:A	0a,Z;AF$3,Z;AD	am;r$448,Z;AE$2,Z;ag:AB	Y;K	G,Y;P	a4;T	al;ah:A	4a,N;T	a0;ai:A	4a,N;T	a0;aj:A	4a,N;T	a0;ak:A	4a,N;T	a0;al:A	4a,N;A	G,Y;T	a0;am:A	4a,N;T	a0;an:A	4a,N;A	0a,Z;T	a0;ao:A	4a,N;T	a0

TEXT ·Fn25813(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;Ad	ad
B	D,m+0(FP)
A	O,44a;F-224(O),I;A	I,80(D);L	J,J;X	ac;F	388(J),W;A(W)(N*1),W;A	W,S;s$24,W;F-123(W),Y;F-91(W),Z;K	Y,$-58;BE	R11B;U	R11B,Y;K	Z,$5;BF	R12B;U	R12B,Z;L	Y,Z;P	a0;F-221(O),Y;A	Y,Y;u$93,(N)(Y*1);r$15,W;B	·_consts+1168(SB),Y;Q	W,Y;U(N)(Y*1),Y;F-222(O),Z;A	Z,Z;u	R11B,(N)(Z*1);A	S,Y;s$28,S;B	·_consts+1168(SB),Z;Q	Z,S;U(S)(N*1),S;F-223(O),Z;A	Z,Z;u	R10B,(N)(Z*1);A$91,W;A$4,H;T	a1;a0:A	S,Y;A$1,H;a1:A	I,S;u	R9B,(N)(S*1);A	Y,W;s$16,Y;U	R11B,S;F-123(S),Z;K	Z,$-58;AI	a2;Q$-91,S;K	S,$6;AD	a3;a2:F(H)(O*1),S;F-224(S),S;A	S,S;u$91,(N)(S*1);F(H)(O*1),S;F-221(S),S;A	S,S;u$93,(N)(S*1);r$15,Y;B	·_consts+1168(SB),S;Q	Y,S;U(N)(S*1),S;F(H)(O*1),Y;F-222(Y),Y;A	Y,Y;u	R10B,(N)(Y*1);A	W,S;s$20,W;r$15,W;B	·_consts+1168(SB),Y;Q	Y,W;U(N)(W*1),W;F(H)(O*1),Y;F-223(Y),Y;A	Y,Y;u	R9B,(N)(Y*1);F	4(H),W;T	a4;a3:F(H)(O*1),S;F-224(S),S;A	S,S;u	R11B,(N)(S*1);F	1(H),S;A	S,H;A	W,S;A	H,W;a4:A	S,Y;s$8,S;U	R10B,Z;F-123(Z),d;K	d,$-58;AI	a5;Q$-91,Z;K	Z,$6;AD	a6;a5:F(W)(O*1),Z;F-224(Z),Z;A	Z,Z;u$91,(N)(Z*1);F(W)(O*1),Z;F-221(Z),Z;A	Z,Z;u$93,(N)(Z*1);r$15,S;B	·_consts+1168(SB),Z;Q	Z,S;U(N)(S*1),S;F(W)(O*1),Z;F-222(Z),Z;A	Z,Z;u	R10B,(N)(Z*1);A	Y,S;s$12,Y;r$15,Y;B	·_consts+1168(SB),Z;Q	Z,Y;U(N)(Y*1),Y;F(W)(O*1),Z;F-223(Z),Z;A	Z,Z;u	R11B,(N)(Z*1);Q$4,W;T	a7;a6:F(W)(O*1),Z;F-224(Z),Z;A	Z,Z;u	R10B,(N)(Z*1);AB	W;A	Y,S;a7:U	R10B,Y;F-123(Y),Z;K	Z,$-58;AI	a8;Q$-91,Y;K	Y,$6;AD	a9;a8:F(W)(O*1),Y;F-224(Y),Y;A	Y,Y;u$91,(N)(Y*1);F(W)(O*1),Y;F-221(Y),Y;A	Y,Y;u$93,(N)(Y*1);A	S,Y;r$15,S;B	·_consts+1168(SB),Z;Q	Z,S;U(N)(S*1),S;F(W)(O*1),Z;F-222(Z),Z;A	Z,Z;u	R10B,(N)(Z*1);s$4,Y;r$15,Y;B	·_consts+1168(SB),S;Q	Y,S;U(N)(S*1),S;F(W)(O*1),Y;F-223(Y),Y;A	Y,Y;u	R10B,(N)(Y*1);Q$4,W;T	aa;a9:F(W)(O*1),Y;F-224(Y),Y;A	Y,Y;u	R10B,(N)(Y*1);AB	W;aa:F(W)(O*1),S;F(W)(O*1),Y;F-224(Y),Y;L	G,G;X	ab;A	Y,Y;AK$8250,(N)(Y*1);A$-195,H;T	am;ab:A	Y,W;u$0,(N)(W*1);T	ah;ac:A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn25809(SB)
B	m+0(FP),G
K	40(G),$0;X	ag;T	af;ad:M Hp1(SB);ae:AA	D,D;T	ae;af:
V
ag:A	44a,D;A	D,80(G)
V
ah:F	180(J),W;A(W)(N*1),N;L	N,N;X	ai;B	64(D),W;C	N,N;f	W,N;v	ak;B	56(D),W;n$4,N;B(W)(N*1),S;B	8(W)(N*1),H;B	Ty6(SB),N;f	S,N;P	aj;B(H),N;A	I,G;k$-16;M	N;k$16
B	m+0(FP),I
K	40(I),$0;P	af;B	I,G;T	ag;ai:A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn25809(SB)
B	m+0(FP),G
K	40(G),$0;P	af;T	ag;aj:B	S,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);ak:M	Tbnd(SB);al:Q$3,H;am:F(H)(G*1),Y;F	195(Y),Y;A	Y,Y;U(N)(Y*1),Y;L	Y,Y;X	ap;F(H)(S*1),Z;F-27(Z),Z;A	Z,Z;u	R11B,(N)(Z*1);F(H)(G*1),Y;F	196(Y),Y;A	Y,Y;U(N)(Y*1),Y;L	Y,Y;X	ao;F(H)(S*1),Z;F-26(Z),Z;A	Z,Z;u	R11B,(N)(Z*1);F(H)(G*1),Y;F	197(Y),Y;A	Y,Y;U(N)(Y*1),Y;L	Y,Y;X	an;F(H)(S*1),Z;F-25(Z),Z;A	Z,Z;u	R11B,(N)(Z*1);K	H,$-3;P	al;Q$197,W;T	aq;an:F(H)(W*1),W;F	199(W),W;T	aq;ao:F(H)(W*1),W;F	198(W),W;T	aq;ap:F(H)(W*1),W;F	197(W),W;aq:F(W)(O*1),W;F-224(W),W;A	W,W;u$0,(N)(W*1);T	ah

TEXT ·Fn25815(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a8;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	222(J),N;U(I)(N*1),N;AF$6,N;AD	a3;F	180(J),N;A(I)(N*1),I;L	I,I;X	a1;B	64(D),N;C	I,I;f	N,I;v	a7;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty6(SB),I;f	O,I;P	a6;B(H),I;k$-16;M	I;k$16
B	m+0(FP),I
K	40(I),$0;X	a2;T	a4;a1:A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn25809(SB)
B	m+0(FP),G
K	40(G),$0;P	a4;B	G,I;a2:Q$32,80(I)
V
a3:B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn25806(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;M Hp1(SB);T	a5;a4:
V
a5:T	a5;a6:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn25948(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	8(J),H;A	H,44a;A(H)(G*1),I;L	I,I;X	a0;A$4,I;R	N,N;T	a3;a0:A$0,(G)(H*1);A	J,I;A(G)(I*1),N;L	N,N;X	a1;B	I,48a;A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	44a,H
A	l0+8(FP),J
B	48a,I;a1:B$0,(G)(H*1);B$0,(G)(I*1);B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
V
a2:A	40a,O;Q$8,O
A	l0+8(FP),J
A	O,I;A	H,N;a3:A	N,36a;A	I,40a;A	J,H;A(G)(H*1),H;F(I)(H*1),N;A	N,32a;F(I)(H*1),H;F-4(H),H;A	H,H;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB);A	32a,G;A	G,G
B	m+0(FP),D
j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H;AB	H;A	44a,I;A(I)(G*1),N;K	N,H;AH	a2;A	I,H
A	l0+8(FP),J
T	a0

TEXT ·Fn25959(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A$0,(H)(I*1);K	G,$5;AI	a0;R	D,D;T	a2;a0:A$17,D
A D,r0+24(FP)
V
a1:A	N,D;a2:F(D)(J*1),N;A	N,N;A(H)(N*1),N;K	N,$704662861;X	a3;K	N,$2771273;X	a3;F	1(D),N;A	N,(H)(I*1);F-4(G),O;K	O,N;P	a1;A$17,D
A D,r0+24(FP)
V
a3:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn26077(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;B	H,24a;A	J,I;U(H)(I*1),I;A	G,O;u	SIB,(H)(O*1);F-1(N),D;K	N,$3;Ad	a0;A	D,I;r$-2,I;s$1,I;L	I,I;X	a0;F	1(G),O;A	J,W;T	a2;a0:A$2,J;A D,(c);A J,4a;M Hp57(SB);C 8a,D
A	l0+8(FP),G
Q	D,G;A	G,G;B	24a,H;U(H)(G*1),G
A	l1+12(FP),I
A	l2+16(FP),N
F(N)(I*1),I;F-1(I),I;A	I,I;u	CL,(H)(I*1)
V
a1:AG	I;Q$2,O;A	S,J;a2:F	1(J),S;A	S,Y;U(Y)(H*1),Z;A	J,d;U(d)(H*1),g;F(g)(g*2),g;F(g)(Z*1),Z;F	2(Z),Z;s$2,Z;A	O,g;u	R12B,(H)(g*1);U(d)(H*1),Z;U(Y)(H*1),Y;F(Y)(Y*2),Y;F(Y)(Z*1),Y;F	2(Y),Y;s$2,Y;F	1(O),Z;A	Z,Z;u	R11B,(H)(Z*1);K	I,$1;P	a1;A	W,J;T	a0

TEXT ·Fn26107(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a0;B	32(D),G;F	4(J),H;A(H)(G*1),I;L	I,I;X	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,44a;R	I,I;R	N,N;T	a3;a0:
V
a1:B D,(c);A J,8a;M ·gcasmFwdFn38023(SB);T	a0;a2:AB	I;Q$4,N;a3:A	J,O;A(G)(O*1),O;A(G)(H*1),W;K	O,I;v	a4;F(N)(W*1),O;A	O,O;A(G)(O*1),O;L	O,O;X	a2;A	O,32a;A	N,36a;A	I,40a;F	4(O),H;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	32a,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	44a,H
A	l0+8(FP),J
A	40a,I;A	36a,N;T	a2;a4:A	W,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),J
T	a1

TEXT ·Fn26144(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),D;F(G)(N*4),H;B	·_consts+1176(SB),I;Q	H,I;A(I)(D*1),I;B	·_consts+1184(SB),O;Q	O,H;A(H)(D*1),H;F	16(J),O;A	N,(D)(O*1);B	·_consts+1192(SB),N;Q	G,N;A(N)(D*1),N;Q$36,N;j	D,N;C(N),N;A	J,O;A	G,W;B	N,G;y	G,H;A	H,(D)(O*1);y	G,I;F	480(W),H;A(H)(D*1),H;Q$4,J;K	H,I;AV	I,H;A	H,(D)(J*1)
V

TEXT ·Fn26145(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),D;F(G)(N*4),H;B	·_consts+1200(SB),I;Q	H,I;A(I)(D*1),I;B	·_consts+1208(SB),O;Q	O,H;A(H)(D*1),H;F	20(J),O;A	N,(D)(O*1);B	·_consts+1192(SB),N;Q	G,N;A(N)(D*1),N;Q$36,N;j	D,N;C(N),N;F	8(J),O;A	G,W;B	N,G;y	G,H;A	H,(D)(O*1);y	G,I;F	484(W),H;A(H)(D*1),H;Q$12,J;K	H,I;AV	I,H;A	H,(D)(J*1)
V

TEXT ·Fn26168(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	N,D;y$2,N;K	J,N;AW	a0;R	G,G;T	an;a0:A	I,H;y$2,I;K	G,I;AW	a1;R	G,G;T	an;a1:A	J,I;y$4,J;K	D,J;AW	a2;R	G,G;T	an;a2:A	G,N;y$4,G;K	H,G;AW	a3;R	G,G;T	an;a3:A	N,20a;A	D,16a;A	H,12a;A	J,4a;A	G,0a;L	I,I;P	a4;A	I,8a;M Hp317(SB);A	16a,D;A	0a,G;A	12a,H;A	4a,J;A	8a,I;A	20a,N;a4:K	I,$-1;P	a5;A	H,O;A	D,W;R	H,H;T	a7;a5:L	I,I;X	ar;A	D,O;y$4,O;A	D,W;A	O,D;A	H,O;K	I,$-1;P	a6;AZ	D;R	H,H;T	a7;a6:CDQ;IDIVL	I;a7:L	H,H;X	a8;R	G,G;T	an;a8:L	W,W;P	a9;M Hp317(SB);A	0a,G;A	4a,J;A	20a,N;A	12a,O;A	16a,W;a9:K	W,$-1;P	aa;R	H,H;T	ac;aa:L	W,W;X	aq;A	J,D;K	W,$-1;P	ab;AZ	D;R	H,H;T	ac;ab:CDQ;IDIVL	W;ac:L	H,H;X	ad;R	G,G;T	an;ad:L	N,N;P	ae;M Hp317(SB);A	0a,G;A	20a,N;A	12a,O;ae:K	N,$-1;P	af;R	H,H;T	ah;af:L	N,N;X	ap;A	O,D;y$4,D;K	N,$-1;P	ag;AZ	D;R	H,H;T	ah;ag:CDQ;IDIVL	N;ah:L	H,H;X	ai;R	G,G;T	an;ai:L	O,O;P	aj;M Hp317(SB);A	0a,G;A	12a,O;aj:K	O,$-1;P	ak;R	H,H;T	am;ak:L	O,O;X	ao;A	G,D;K	O,$-1;P	al;AZ	D;R	H,H;T	am;al:CDQ;IDIVL	O;am:L	H,H;AY	CL;U	CL,G;an:A	G,D
A D,r0+24(FP)
V
ao:M	Tdiv(SB);ap:M	Tdiv(SB);aq:M	Tdiv(SB);ar:M	Tdiv(SB);AA	D,D

TEXT ·Fn26186(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;F	64(J),H;A(H)(D*1),H;L	G,G;P	a0;R	O,O;R	W,W;T	a1;a0:B	·_consts+1192(SB),O;Q	J,O;A(O)(D*1),O;F	100(O),W;A(W)(D*1),W;Q$96,O;A(O)(D*1),O;L	W,W;Aa	R9B;U	R9B,W;L	O,O;Aa	R8B;U	R8B,O;a1:A	N,N;C	O,G;A$1,O;y	G,O;s$1,O;Q	O,H;Ag	G,H;A	H,(D)(N*1);F	52(J),H;A	I,J;C	W,G;A$1,I;y	G,I;s$1,I;Q(D)(H*1),I;Ag	G,I;A	I,(D)(J*1)
V

TEXT ·Fn26226(SB),$0-28
E
B m+0(FP),D
B l0+8(FP),J
C l1+16(FP),G
C l2+20(FP),N
A	N,H;A	G,D;B	H,G;A$1,I;n	G,I;C	D,N;Ar	N,J;At$1,I;An	J,J;AC	a0;BA	J,I;At	G,I;NEGQ	I;T	a1;a0:j	J,I;At	G,I;a1:f	I,$57345;A$57345,G;CMOVQLE	G,I;f	I,$73727;A$73727,G;CMOVQGE	G,I;B	I,D
A D,r0+24(FP)
V

TEXT ·Fn2638(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;P	a0;R	D,D;T	a2;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A$36,J;B D,(c);A J,8a;M ·gcasmFwdFn11474(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;L	D,D;P	a1;R	D,D;T	a2;a1:B	32(G),G;F	8(D),H;A$1785,(G)(H*1);A	D,H;A$1786,(G)(H*1);F	32(D),H
A	l0+8(FP),J
A	J,(G)(H*1);F	20(D),H;A$1787,(G)(H*1);F	12(D),H;A$1788,(G)(H*1);F	4(D),H;A$1789,(G)(H*1);F	24(D),H;A$1790,(G)(H*1);F	16(D),H;A$1791,(G)(H*1);a2:
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn26642(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;A$32,H;T	a1;a0:F	24(J),I;B$-9187201950435737472,N;B	N,(D)(I*1);F	16(J),I;B	N,(D)(I*1);F	8(J),I;B	N,(D)(I*1);A	J,I;B	N,(D)(I*1);Q	G,J;AG	H;a1:L	H,H;P	a0
V

TEXT ·Fn26645(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
F-8(O),H;C	H,H;B	32(D),D;A	G,O;B	H,G;A$128,W;y	G,W;R	G,G;T	a1;a0:F(J)(O*2),J;AB	G;a1:K	I,G;X	a4;R	H,H;T	a3;a2:F(H)(J*1),S;A	S,S;AK	W,(D)(S*1);Q$2,H;a3:F(N)(N*1),S;K	H,S;P	a2;T	a0;a4:
V

TEXT ·Fn26655(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;A$16,H;T	a1;a0:F	24(J),I;B$-9187201950435737472,N;B	N,(D)(I*1);F	16(J),I;B	N,(D)(I*1);F	8(J),I;B	N,(D)(I*1);A	J,I;B	N,(D)(I*1);Q	G,J;AG	H;a1:L	H,H;P	a0
V

TEXT ·Fn26661(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;A$8,H;T	a1;a0:F	24(J),I;B$-9187201950435737472,N;B	N,(D)(I*1);F	16(J),I;B	N,(D)(I*1);F	8(J),I;B	N,(D)(I*1);A	J,I;B	N,(D)(I*1);Q	G,J;AG	H;a1:L	H,H;P	a0
V

TEXT ·Fn26719(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;R	W,W;R	S,S;T	a1;a0:F(O)(W*1),Y;A	Y,Y;U(H)(Y*1),Y;Q	Y,S;AB	W;a1:K	N,W;P	a0
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	N,H;s$1,H;Q	S,H;L	N,N;P	a2
A	J,l0+8(FP)
A	I,l3+20(FP)
A	H,48a;M Hp317(SB)
A	l2+16(FP),N
L	N,N
B	m+0(FP),D
A	l1+12(FP),G
A	48a,H
A	l0+8(FP),J
A	l3+20(FP),I
a2:X	a5;B	D,O;A	H,D;R	H,H;DIVL	N;A	D,60a;T	a4;a3:A	J,56a;A	I,52a;A	D,G;B	O,D;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);A	56a,H
A	l1+12(FP),G
F(G)(H*1),J;A	52a,I;AG	I;A	60a,D
A	l2+16(FP),N
B	m+0(FP),O
a4:L	I,I;P	a3
V
a5:M	Tdiv(SB);AA	D,D

TEXT ·Fn26865(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;Q	G,G;F(G)(J*4),G;F(N)(G*1),G;F	24791040(G),G;A	G,G;U(G)(H*1),G;B	·_consts+1216(SB),J;Q	J,G;U(G)(H*1),G;F-11(G),H;K	H,$5;AN	a1;K	H,$1;AH	a0;A$3,G;T	a3;a0:K	H,$2;AC	a3;T	a2;a1:K	G,$17;X	a5;K	G,$18;X	a4;a2:K	G,$4;P	a3;A$3,G;a3:A	G,D
A D,r0+24(FP)
V
a4:A$10,D
A D,r0+24(FP)
V
a5:A$9,D
A D,r0+24(FP)
V

TEXT ·Fn26991(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),D;L	N,N;X	a2;A	J,G;Af(D)(G*1),H;AJ(H),H;A	H,I;Ag$31,H;s$29,H;Q	I,H;r$-8,H;A	I,N;l	H,I;L	I,I;X	a0;l	I,N;AK	N,(D)(G*1);F-5(I),H;w	H,H;K	H,$65526;AH	a0;L	I,I;A$-8,H;A$8,I;AV	I,H;Q	N,H;AK	H,(D)(G*1);a0:F	2(J),G;Af(D)(G*1),H;AJ(H),H;A	H,J;Ag$31,H;s$29,H;Q	J,H;r$-8,H;A	J,I;l	H,J;L	J,J;X	a1;l	J,I;AK	I,(D)(G*1);F-5(J),H;w	H,H;K	H,$65526;AH	a1;L	J,J;A$-8,H;A$8,J;AV	J,H;Q	I,H;AK	H,(D)(G*1);a1:
V
a2:L	G,G;P	a5;A	J,G;w(D)(G*1),H;AF$0,H;AD	a3;AJ	H,H;L	H,H;A$-1,I;A$1,N;CMOVLLE	N,I;Q	I,H;AK	H,(D)(G*1);T	a4;a3:A$1,N;a4:F	2(J),G;w(D)(G*1),H;AF$0,H;AD	a5;AJ	H,H;L	H,H;A$-1,J;CMOVLLE	N,J;Q	J,H;AK	H,(D)(G*1);a5:
V

TEXT ·Fn27078(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;B	·_consts+1224(SB),G;Q	J,G;A(G)(D*1),G;F	332640(J),H;R	I,I;T	a1;a0:Q$4,H;AB	I;a1:K	I,$8;X	a2;C	I,N;AF	N,G;AD	a0;B	·_consts+1232(SB),N;Q	J,N;A(N)(D*1),N;A	H,O;A$1,(D)(O*1);F-305464(H),O;A	O,O;A	N,(D)(O*1);T	a0;a2:
V

TEXT ·Fn27214(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F-8(N),I;C	I,I;A	G,D;B	I,G;A	D,O;Ag	G,D;F(J)(D*4),W;A	W,W;A(W)(H*1),W;K	N,$8;X	a0;K	D,$255;X	a0;F(J)(D*4),J;F	4(J),J;A	J,J;A(J)(H*1),H;l	W,H;A$-1,J;y	G,J;C	J,J;NOTQ	J;r	J,O;Az	O,H;C	H,H;F-9(N),J;C	J,J;B	J,G;A$1,N;y	G,N;C	N,J;j	J,H;B	I,G;Ag	G,H;Q	H,W;a0:A	W,D
A D,r0+24(FP)
V

TEXT ·Fn27361(SB),$104-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,88a;A	80(D),H;A	H,52a;F-592(H),I;A	I,80(D);Q$-588,H;A	H,76a;F	1076(J),G;A	H,J;A$588,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
A	l1+12(FP),H
A	H,H;B	88a,I;A(H)(I*1),J
A	l0+8(FP),H
F	2824(H),O;A(O)(I*1),O;Q$51776,O;L	J,J;X	a7;A	J,72a;A	O,56a;A	52a,N;F-504(N),W;A	W,W;B	W,80a;A(W)(I*1),G;L	G,G;X	a1;A	G,68a
B	m+0(FP),D
B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a0
B	m+0(FP),D
T	a5;a0:A	68a,G
A	l0+8(FP),H
A	72a,J;A	52a,N;A	56a,O;B	80a,W;a1:K	G,$8710958;X	a2
B	m+0(FP),D
A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn26114(SB);A	72a,J;a2:
B	m+0(FP),D
A$8710958,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a3
B	m+0(FP),D
B	32(D),H;B	80a,I;A$8710958,(H)(I*1);T	a5;a3:
B	m+0(FP),D
A	72a,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,48a;F	1(D),J;A	J,64a
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn26112(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;L	D,D;X	a6;A	48a,I;K	I,$-1;X	a4;A	D,60a;B	H,88a;A	D,J;A	64a,N;B	G,D;A	72a,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);A	60a,D
B	m+0(FP),G
B	88a,H;a4:B	80a,I;A	D,(H)(I*1);B	G,D;a5:R	G,G;T	a8;a6:B	G,D;A	56a,J;A$9449089,G;A$50,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A$2,G;T	a8;a7:
B	m+0(FP),D
A	O,J;A$9454732,G;A$42,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A$8,G;a8:L	G,G;P	a9
A	l0+8(FP),J
A	76a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn27249(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	aa;A	D,G;B	H,D;a9:A	52a,H;A	H,80(D);A	G,D
A D,r0+16(FP)
V
aa:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn27362(SB),$104-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,88a;A	80(D),H;A	H,52a;F-592(H),I;A	I,80(D);Q$-588,H;A	H,76a;F	1076(J),G;A	H,J;A$588,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
A	l1+12(FP),H
A	H,H;B	88a,I;A(H)(I*1),J
A	l0+8(FP),H
F	2824(H),O;A(O)(I*1),O;Q$51776,O;L	J,J;X	a7;A	J,72a;A	O,56a;A	52a,N;F-500(N),W;A	W,W;B	W,80a;A(W)(I*1),G;L	G,G;X	a1;A	G,68a
B	m+0(FP),D
B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a0
B	m+0(FP),D
T	a5;a0:A	68a,G
A	l0+8(FP),H
A	72a,J;A	52a,N;A	56a,O;B	80a,W;a1:K	G,$9510092;X	a2
B	m+0(FP),D
A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn26114(SB);A	72a,J;a2:
B	m+0(FP),D
A$9510092,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a3
B	m+0(FP),D
B	32(D),H;B	80a,I;A$9510092,(H)(I*1);T	a5;a3:
B	m+0(FP),D
A	72a,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,48a;F	1(D),J;A	J,64a
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn26112(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;L	D,D;X	a6;A	48a,I;K	I,$-1;X	a4;A	D,60a;B	H,88a;A	D,J;A	64a,N;B	G,D;A	72a,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);A	60a,D
B	m+0(FP),G
B	88a,H;a4:B	80a,I;A	D,(H)(I*1);B	G,D;a5:R	G,G;T	a8;a6:B	G,D;A	56a,J;A$9449089,G;A$50,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A$2,G;T	a8;a7:
B	m+0(FP),D
A	O,J;A$9454732,G;A$42,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A$8,G;a8:L	G,G;P	a9
A	l0+8(FP),J
A	76a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn27249(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	aa;A	D,G;B	H,D;a9:A	52a,H;A	H,80(D);A	G,D
A D,r0+16(FP)
V
aa:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn27364(SB),$104-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,88a;A	80(D),H;A	H,52a;F-592(H),I;A	I,80(D);Q$-588,H;A	H,76a;F	1076(J),G;A	H,J;A$588,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
A	l1+12(FP),H
A	H,H;B	88a,I;A(H)(I*1),J
A	l0+8(FP),H
F	2824(H),O;A(O)(I*1),O;Q$51776,O;L	J,J;X	a7;A	J,72a;A	O,56a;A	52a,N;F-492(N),W;A	W,W;B	W,80a;A(W)(I*1),G;L	G,G;X	a1;A	G,68a
B	m+0(FP),D
B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a0
B	m+0(FP),D
T	a5;a0:A	68a,G
A	l0+8(FP),H
A	72a,J;A	52a,N;A	56a,O;B	80a,W;a1:K	G,$8447882;X	a2
B	m+0(FP),D
A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn26114(SB);A	72a,J;a2:
B	m+0(FP),D
A$8447882,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a3
B	m+0(FP),D
B	32(D),H;B	80a,I;A$8447882,(H)(I*1);T	a5;a3:
B	m+0(FP),D
A	72a,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,48a;F	1(D),J;A	J,64a
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn26112(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;L	D,D;X	a6;A	48a,I;K	I,$-1;X	a4;A	D,60a;B	H,88a;A	D,J;A	64a,N;B	G,D;A	72a,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);A	60a,D
B	m+0(FP),G
B	88a,H;a4:B	80a,I;A	D,(H)(I*1);B	G,D;a5:R	G,G;T	a8;a6:B	G,D;A	56a,J;A$9449089,G;A$50,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A$2,G;T	a8;a7:
B	m+0(FP),D
A	O,J;A$9454732,G;A$42,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A$8,G;a8:L	G,G;P	a9
A	l0+8(FP),J
A	76a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn27249(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	aa;A	D,G;B	H,D;a9:A	52a,H;A	H,80(D);A	G,D
A D,r0+16(FP)
V
aa:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn27409(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-160(I),O;A	O,80(D);A	G,O;A(H)(O*1),O;L	O,O;P	a0;A$8,G;T	a9;a0:
B	D,m+0(FP)
F	2824(J),W;A(W)(H*1),W;Q$228,W;A(W)(H*1),W;B	·_consts+1240(SB),S;Q	W,S;A(S)(H*1),G;L	G,G;P	a1;A$-1,G;T	a3;a1:B	·_consts+1248(SB),S;Q	S,W;U(W)(H*1),W;L	W,W;X	a2;A$-1,G;T	a3;a2:B	H,80a;A	I,52a;A	O,56a;F-148(I),J;Q$1228,G;A$148,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
B	80a,H;A	52a,I;A	56a,O;R	G,G;a3:L	G,G;X	a4;A$1,G;T	a9;a4:F-52(I),G;A(G)(H*1),G;L	G,G;P	a6;F-56(I),J;A(H)(J*1),J;L	J,J;P	a5;A	O,N;A$262,(H)(N*1);A$24,J;A$2310,N;R	W,W;T	a7;a5:A	O,N;A$261,(H)(N*1);A$2309,N;A	J,W;A$16,J;T	a7;a6:A	O,S;A$258,(H)(S*1);F-56(I),S;A(H)(S*1),W;A$2306,N;A$12,J;a7:F-148(I),S;F	36(O),Y;A$8,(H)(Y*1);F-44(I),Z;A(Z)(H*1),Z;F	4(O),d;A	Z,(H)(d*1);F-40(I),Z;B(Z)(H*1),Z;F	8(O),d;B	Z,(H)(d*1);F-32(I),Z;U(Z)(H*1),Z;F	16(O),d;A	Z,(H)(d*1);F-28(I),Z;B(Z)(H*1),Z;F	20(O),d;B	Z,(H)(d*1);A	S,S;A(H)(S*1),S;F	28(O),Z;A	S,(H)(Z*1);F-140(I),S;A(S)(H*1),S;F	32(O),Z;A	S,(H)(Z*1);F-132(I),S;A(S)(H*1),S;F	40(O),Z;A	S,(H)(Z*1);F-124(I),S;A(S)(H*1),S;F	44(O),Z;A	S,(H)(Z*1);F-20(I),S;A(S)(H*1),S;F	48(O),Z;A	S,(H)(Z*1);F	60(O),S;A	G,(H)(S*1);F	56(O),G;A	W,(H)(G*1);F-16(I),G;A(G)(H*1),G;F	52(O),W;A	G,(H)(W*1);F-108(I),G;A(G)(H*1),W;F	64(O),S;A	W,(H)(S*1);F-104(I),W;A(W)(H*1),Z;F	68(O),d;A	Z,(H)(d*1);F-100(I),Z;A(Z)(H*1),g;F	72(O),D;A	D,76a;A	g,(H)(D*1);F-116(I),g;A	g,72a;A(g)(H*1),g;F	76(O),D;A	D,68a;A	g,(H)(D*1);F-112(I),g;A	g,64a;A(g)(H*1),g;F	84(O),D;A	D,60a;A	g,(H)(D*1);F	80(O),D;A	g,(H)(D*1);F-8(I),g;U(g)(H*1),g;AF$3,g;AD	a8;A	O,g;A	N,(H)(g*1);F-48(I),N;A(N)(H*1),N;A	N,(H)(Y*1);A(G)(H*1),G;Q	G,G;A	G,(H)(S*1);A(W)(H*1),G;Q	G,G;A	G,(H)(d*1);A(Z)(H*1),G;Q	G,G;A	76a,N;A	G,(H)(N*1);A	72a,G;A(G)(H*1),G;Q	G,G;A	68a,N;A	G,(H)(N*1);A	64a,G;A(G)(H*1),N;Q	N,N;A	N,(H)(D*1);A(G)(H*1),G;Q	G,G;A	60a,N;A	G,(H)(N*1);Q	J,J;a8:F	104(O),G;A$0,(H)(G*1);F	92(O),G;A	J,(H)(G*1);F	112(O),G;B$0,(H)(G*1);F	120(O),G;A$0,(H)(G*1);F-72(I),G;A(G)(H*1),G;F	108(O),J;A	G,(H)(J*1);F-60(I),G;A(G)(H*1),G;F	88(O),J;A	G,(H)(J*1)
B	m+0(FP),D
R	G,G;a9:A	I,80(D);A	G,D
A D,r0+16(FP)
V

TEXT ·Fn27465(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
K	J,$41;AC	a0;A$10,H;T	a5;a0:K	J,$101;AD	a1;A$9,H;T	a5;a1:K	J,$161;AD	a2;A$8,H;T	a5;a2:K	J,$201;AD	a3;A$7,H;T	a5;a3:K	J,$221;AD	a4;A$6,H;T	a5;a4:K	J,$241;A$4,H;A$5,J;Ak	J,H;a5:K	N,H;AV	H,N;K	G,H;AV	G,N;A	N,D
A D,r0+24(FP)
V

TEXT ·Fn27492(SB),$0-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
B	32(D),H;Q$32,J;A(H)(J*1),J;L	J,J;X	a1;K	N,$3;X	a0;K	N,$6;P	a1;a0:A	G,G;AB(H)(G*1);a1:r	O,I;y$3,N;A	S,G;L	I,I;A$0,J;A$4,O;t	O,J;AE	N,J;AE$2,J;u	BL,(H)(G*1);K	I,$1;P	a2;F	1(S),G;u	R9B,(H)(G*1);A$2,D;T	a3;a2:A$1,D;a3:
A D,r0+40(FP)
V

TEXT ·Fn27715(SB),$48-40
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
C l7+36(FP),Y
B	32(D),H;A	80(D),Z;F-16(Z),d;A	d,80(D);F-8(Z),g;A	g,12a;B$0,(H)(g*1);A	d,d;B$0,(H)(d*1);Q	J,J;Q	N,N;L	W,W;A$0,I;AV	W,I;L	O,O;A$0,W;AV	O,W;A	W,0a;R	O,O;R	O,O;B	O,24a;R	O,O;B	O,16a;R	O,O;T	a1;a0:A	4a,W;C	W,W;F(J)(G*2),J
A	l3+20(FP),G
F(N)(G*2),N;B	24a,G;j	W,G;AB	O;A	0a,W;B	G,24a
A	l1+12(FP),G
a1:K	O,I;X	a4;B	D,32a;R	D,D;A	D,8a;R	D,D;A	D,4a;B	32a,D;T	a3;a2:A	8a,D;F(J)(D*1),Y;A	Y,Y;w(Y)(H*1),Y;F(D)(N*1),S;A	S,S;w(S)(H*1),S;l	S,Y;A	Y,S;Az	Y,Y;A	Y,Y;A	4a,g;Q	g,S;B	16a,g;j	g,Y;AG	W;Q$2,D;A	12a,g;A	D,8a;A	S,4a;B	Y,16a
B	m+0(FP),D
A	l6+32(FP),S
A	l7+36(FP),Y
a3:L	W,W;P	a2;T	a0;a4:B	24a,G;B	G,(H)(d*1);F-8(Z),G;A	G,G;B	16a,J;B	J,(H)(G*1);B(g)(H*1),G;j$8,G;AS$4,G;A	S,J;A	G,(H)(J*1);B(H)(d*1),G;j$2,G;AS$2,G;A	Y,J;A	G,(H)(J*1);A	Z,80(D)
V

TEXT ·Fn27717(SB),$48-40
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
C l7+36(FP),Y
B	32(D),H;A	80(D),Z;F-16(Z),d;A	d,80(D);F-8(Z),g;A	g,12a;B$0,(H)(g*1);A	d,d;B$0,(H)(d*1);Q	J,J;Q	N,N;L	W,W;A$0,I;AV	W,I;L	O,O;A$0,W;AV	O,W;A	W,0a;R	O,O;R	O,O;B	O,24a;R	O,O;B	O,16a;R	O,O;T	a1;a0:A	4a,W;C	W,W;F(J)(G*2),J
A	l3+20(FP),G
F(N)(G*2),N;B	24a,G;j	W,G;AB	O;A	0a,W;B	G,24a
A	l1+12(FP),G
a1:K	O,I;X	a4;B	D,32a;R	D,D;A	D,8a;R	D,D;A	D,4a;B	32a,D;T	a3;a2:A	8a,D;F(J)(D*1),Y;A	Y,Y;w(Y)(H*1),Y;F(D)(N*1),S;A	S,S;w(S)(H*1),S;l	S,Y;A	Y,S;Az	Y,Y;A	Y,Y;A	4a,g;Q	g,S;B	16a,g;j	g,Y;AG	W;Q$2,D;A	12a,g;A	D,8a;A	S,4a;B	Y,16a
B	m+0(FP),D
A	l6+32(FP),S
A	l7+36(FP),Y
a3:L	W,W;P	a2;T	a0;a4:B	24a,G;B	G,(H)(d*1);F-8(Z),G;A	G,G;B	16a,J;B	J,(H)(G*1);B(g)(H*1),G;BA$-128,G;AS$8,G;A	S,J;A	G,(H)(J*1);B(H)(d*1),G;j$8,G;AS$4,G;A	Y,J;A	G,(H)(J*1);A	Z,80(D)
V

TEXT ·Fn2848(SB),$64-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
F(N)(G*1),H;B	32(D),O;K	H,$1600;X	a0;A$1,D;T	a3;a0:F-1(G),H;K	H,$1599;v	a1;A$1,D;T	a3;a1:L$7,G;P	a2
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
B	O,48a;R	G,G;A$200,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
A	l0+8(FP),H
F	204(H),I;B	48a,O;B$0,(O)(I*1);F	200(H),I
A	l1+12(FP),W
A	W,(O)(I*1);L$7,W;A	H,J
A	l3+20(FP),I
a2:Aa	AL;U	AL,D;a3:L	D,D;P	a4;F	216(J),D;u$6,(O)(D*1);F	212(J),D;A	I,(O)(D*1);a4:
V

TEXT ·Fn28565(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,56a;F	12(J),I;A(I)(H*1),N;A	N,I;y$3,I;A	I,52a;Az	I,N;L	N,N;X	a0;A	J,I;A(I)(H*1),J;A	G,I;A(I)(H*1),G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	56a,H
A	l0+8(FP),J
A	52a,I;a0:L	I,I;X	a1;F	8(J),O;A(O)(H*1),J;F	8(G),O;A(O)(H*1),G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);A	52a,N;L	N,N
B	m+0(FP),D
A	l1+12(FP),G
B	56a,H
A	l0+8(FP),J
A	N,I;a1:X	a2;F	4(J),O;A(O)(H*1),J;F	4(G),O;A(O)(H*1),G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);a2:
V

TEXT ·Fn28568(SB),$96-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	60(J),H;A(H)(G*1),H;L	H,H;X	a0;Q$-4,H;A	H,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),J
a0:R	H,H;T	a2;a1:Q$4,H;a2:K	H,$12;X	a4;A	H,52a;F(H)(J*1),I;F	48(I),I;A	I,I;A(G)(I*1),I;L	I,I;X	a3;F-4(I),H;A	H,H;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,H
A	l0+8(FP),J
a3:F(H)(J*1),I;F	36(I),I;A	I,I;A(I)(G*1),I;L	I,I;X	a1;F-4(I),H;A	H,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,H
A	l0+8(FP),J
T	a1;a4:K	J,$-96;X	a5;F	592(J),H;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G;A$-240,H;T	a9;a5:K	J,$-64;X	a6;F	64(J),H;A	H,56a;F	68(J),H;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),H
F	88(H),I;A	I,68a;F	80(H),I;A	I,64a;Q$72,H;A	H,60a;A	56a,H;A	H,H;B	H,72a;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G;A	68a,H;B$0,(G)(H*1);A	64a,H;B$0,(G)(H*1);A	60a,H;B$0,(G)(H*1);B	72a,H;B$0,(G)(H*1)
A	l0+8(FP),J
a6:L	J,J;X	a7;F-4(J),H;A	H,H;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB);a7:
V
a8:A	H,48a
A	l0+8(FP),G
F(H)(G*1),J;F	592(J),J;B D,(c);A J,8a;M ·gcasmFwdFn28551(SB)
A	l0+8(FP),G
A	48a,H;F(H)(G*1),J;F	352(J),J
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn28551(SB)
A	l0+8(FP),G
A	48a,H;F(H)(G*1),J;F	608(J),J
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn28551(SB)
A	l0+8(FP),G
A	48a,H;F(H)(G*1),J;F	368(J),J
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn28551(SB)
B	m+0(FP),D
B	32(D),G;A	48a,H;Q$80,H;a9:L	H,H;P	a8;B	G,80a
A	l0+8(FP),J
Q$96,J;R	G,G;A$512,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
B	m+0(FP),D
A	l0+8(FP),J
B	80a,G;T	a5

TEXT ·Fn2874(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1929,(D)(G*1);F	170(J),G;AK$128,(D)(G*1);F	168(J),G;u$3,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2878(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1929,(D)(G*1);F	170(J),G;AK$160,(D)(G*1);F	168(J),G;u$3,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2880(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1929,(D)(G*1);F	170(J),G;AK$192,(D)(G*1);F	168(J),G;u$3,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2882(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1929,(D)(G*1);F	170(J),G;AK$224,(D)(G*1);F	168(J),G;u$3,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2884(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1929,(D)(G*1);F	170(J),G;AK$256,(D)(G*1);F	168(J),G;u$3,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2886(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1930,(D)(G*1);F	170(J),G;AK$128,(D)(G*1);F	168(J),G;u$4,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2888(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1930,(D)(G*1);F	170(J),G;AK$160,(D)(G*1);F	168(J),G;u$4,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2889(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1930,(D)(G*1);F	170(J),G;AK$192,(D)(G*1);F	168(J),G;u$4,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2890(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1930,(D)(G*1);F	170(J),G;AK$224,(D)(G*1);F	168(J),G;u$4,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2891(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1930,(D)(G*1);F	170(J),G;AK$256,(D)(G*1);F	168(J),G;u$4,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2892(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1931,(D)(G*1);F	170(J),G;AK$128,(D)(G*1);F	168(J),G;u$5,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2894(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1931,(D)(G*1);F	170(J),G;AK$160,(D)(G*1);F	168(J),G;u$5,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2895(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1931,(D)(G*1);F	170(J),G;AK$192,(D)(G*1);F	168(J),G;u$5,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2896(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1931,(D)(G*1);F	170(J),G;AK$224,(D)(G*1);F	168(J),G;u$5,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn2897(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	32(J),G;B$0,(D)(G*1);F	172(J),G;A$1931,(D)(G*1);F	170(J),G;AK$256,(D)(G*1);F	168(J),G;u$5,(D)(G*1);B	·_consts+120(SB),G;B(G)(D*1),G;A	J,H;B	G,(D)(H*1);B	·_consts+128(SB),G;B(G)(D*1),G;F	8(J),H;B	G,(D)(H*1);B	·_consts+136(SB),G;B(G)(D*1),G;F	16(J),H;B	G,(D)(H*1);B	·_consts+144(SB),G;B(G)(D*1),G;F	24(J),H;B	G,(D)(H*1)
V

TEXT ·Fn29135(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
Al$28,G,I;B	32(D),N;Q$-4,I;T	a1;a0:B	32(D),N;A	28a,G;AG	G;A	24a,I;Q$-28,I
A	l0+8(FP),J
a1:L	G,G;AW	a4;F	52(J),O;A(N)(O*1),O;F(I)(O*1),W;A	W,W;A$0,(N)(W*1);K	G,$1;P	a2;A$27922984,H;T	a3;a2:A$27922980,H;a3:A	H,W;j	W,N;C(N),N;B	64(D),W;f	W,N;v	a6;B	56(D),W;n$4,N;B(W)(N*1),S;B	8(W)(N*1),H;B	Ty3(SB),N;f	S,N;P	a5;A	G,28a;A	I,24a;B(H),G;F(I)(O*1),J;F-24(J),J;M	G
B	m+0(FP),D
K	40(D),$0;X	a0
V
a4:
V
a5:B	S,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AA	D,D

TEXT ·Fn29207(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;R	D,D;T	a1;a0:Q$4,D;a1:K	D,$8;X	a3;F(D)(I*1),O;A	O,O;A(H)(O*1),O;K	O,$-1;X	a0;A	J,W;j	H,W;AO(W),W;K	O,W;X	a2;F	1(J),W;j	H,W;AO(W),W;K	O,W;P	a0;a2:F(G)(O*4),O;F-4(O),O;A	O,O;A(H)(O*1),O;K	O,N;AC	a0;A$1,D;T	a4;a3:R	D,D;a4:
A D,r0+24(FP)
V

TEXT ·Fn29211(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;F(J)(I*4),H;B	·_consts+1256(SB),O;Q	H,O;A(O)(D*1),O;L	O,O;AW	a2;K	O,$1;X	a0;A	G,G;A(D)(G*1),G;T	a1;a0:A	G,O;A	N,(D)(O*1);A	N,G;a1:F(I)(J*1),J;F	250(J),J;A	J,J;U(D)(J*1),J;B	·_consts+1264(SB),I;Q	I,H;Q	N,J;l	G,J;A	J,(D)(H*1);a2:
V

TEXT ·Fn29221(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),D;R	H,H;R	I,I;T	a1;a0:Q	G,J;Q$2,I;AB	H;a1:K	H,$2;X	a4;R	O,O;T	a3;a2:F(O)(J*1),W;A	W,W;U(D)(W*1),W;F(N)(I*1),S;Q	O,S;A	S,S;u	R9B,(D)(S*1);AB	O;a3:K	O,$2;P	a2;T	a0;a4:
V

TEXT ·Fn29306(SB),$96-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
B	32(D),H;A	I,I;A(I)(H*1),Y;K	J,Y;AI	a0;R	D,D;T	aa;a0:
A	N,l2+16(FP)
A	O,l4+24(FP)
A	W,l5+28(FP)
A	S,l6+32(FP)
B	I,80a;A	80(D),Z;F-16(Z),d;A	d,80(D);F	28(N),d;F	12(N),g;F	8(N),W;U(H)(W*1),W;A	G,S;B	S,72a;w(S)(H*1),S;F	4(N),I;w(I)(H*1),I;l	I,S;y$3,S;F-4(Z),I;Q$2,G;Q$6,N;F-2(Z),O;A(d)(H*1),d;A(g)(H*1),g;AK	S,(H)(I*1);w(G)(H*1),I;w(N)(H*1),G;l	G,I;y$3,I;AK	I,(H)(O*1);K	W,$1;AN	a2;L	W,W;X	a1;AJ	I,G;A	G,I;Ag$31,G;R	G,I;l	G,I;AJ	S,G;A	G,N;Ag$31,G;R	G,N;l	G,N;F(I)(N*1),G;y$2,G;T	a5;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	Y,60a;A	Z,68a;A	d,64a;F-4(Z),J
A	l2+16(FP),N
Q$16,N;A	g,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn29264(SB);C 24a,D;A	64a,G;Az	D,G;Q$256,G
B	m+0(FP),H
B	32(H),I;s$9,G;B	H,D
A	l0+8(FP),J
A	60a,Y;A	68a,Z;B	I,H;T	a5;a2:K	W,$2;P	a3;AJ	I,N;A	N,O;Ag$31,N;R	N,O;l	N,O;AJ	S,N;A	N,W;Ag$31,N;R	N,W;l	N,W;F(O)(W*1),N;F(N)(N*2),N;F(N)(N*4),G;s$3,G;T	a5;a3:K	W,$3;P	a4;AJ	I,N;A	N,O;Ag$31,N;R	N,O;l	N,O;AJ	S,N;A	N,W;Ag$31,N;R	N,W;l	N,W;F(O)(W*1),G;T	a5;a4:R	G,G;a5:A	Z,80(D);Q	J,G;K	Y,G;AH	a6;R	D,D;T	aa;a6:
A	l4+24(FP),I
L	I,I;X	a7;A	I,I;A	J,(H)(I*1);a7:B	80a,J;A	G,(H)(J*1)
A	l6+32(FP),G
L	G,G;X	a8
A	l5+28(FP),J
A	J,I;A(H)(I*1),I;A	G,G;A	I,(H)(G*1);T	a9;a8:
A	l5+28(FP),J
a9:B	72a,G;A(H)(G*1),G;A	J,J;A	G,(H)(J*1);A$1,D;aa:
A D,r0+40(FP)
V

TEXT ·Fn2933(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	40(J),G;B$0,(D)(G*1);F	32(J),G;B$4336155066020087143,H;B	H,(D)(G*1);F	24(J),G;B$-8526495038839145832,H;B	H,(D)(G*1);F	16(J),G;B$8526495042105434608,H;B	H,(D)(G*1);F	8(J),G;B$1167088121787636990,H;B	H,(D)(G*1);A	J,G;B$-1167088121787636991,H;B	H,(D)(G*1)
V

TEXT ·Fn29426(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	88(G),H;z(D)(H*1),X1;Q$96,G;z(D)(G*1),X2;F	16(J),G;A(D)(G*1),D;z	·gcf64_3fe0000000000000(SB),X3;AU	X3,X1;AP	X2,X2;Am	X4,X4;BB	D,X4;BC	X4,X2;AP	X2,X1;z	·gcf64_3ff0000000000000(SB),X2;Au	X1,X2;z	·gcf64_3ff0000000000000(SB),X1;Aj	X1,X2;v	a0;z	·gcf64_3ff0000000000000(SB),X0;T	a1;a0:Ac	X2,X0;a1:Aj	X2,X3;v	a2;z	·gcf64_3fe0000000000000(SB),X0;a2:
z X0,r0+16(FP)
V

TEXT ·Fn29432(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;A	J,G;A(G)(D*1),G;F	236(G),H;B	·_consts+1272(SB),I;Q	J,I;U(D)(I*1),I;y$4,I;Q(D)(H*1),I;F	8(I),H;A(H)(D*1),H;Q$16,I;A(D)(I*1),I;K	I,H;AN	a0;B	·_consts+1280(SB),H;Q	H,G;A(G)(D*1),G;L	G,G;AW	a2;T	a1;a0:A	H,G;a1:B	·_consts+1288(SB),H;Q	J,H;A(H)(D*1),J;K	G,J;AV	J,G;A	G,(D)(H*1);a2:
V

TEXT ·Fn29435(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;X	ap;B	32(D),D;F	16(G),H;z(D)(H*1),X0;B	X0,H;B$4601133429810003967,I;f	H,I;AN	a3;B$-4616189618054758400,N;f	H,N;AI	a1;z	·gcf64_bff0000000000000(SB),X1;Aj	X0,X1;P	a0;JPS	a0;z	·gcf64_fff0000000000000(SB),X0;T	aa;a0:Au	X0,X0;Am	X2,X2;BC	X2,X0;T	ac;a1:B	H,O;AS$31,H;K	H,$2034237440;AD	a2;z	·gcf64_bff0000000000000(SB),X1;Am	X2,X2;T	ac;a2:B$-4624424114038243328,H;f	O,H;AD	a4;Am	X1,X1;Am	X2,X2;T	a9;a3:B$9218868437227405311,N;f	H,N;AH	ab;B$-4624424114038243328,H;B$-4616189618054758400,N;a4:z	·gcf64_3ff0000000000000(SB),X1;AP	X0,X1;B	X1,O;B	O,W;AS$32,O;Q$614242,O;K	O,$1129316351;AH	a7;K	O,$1074790399;v	a5;Au	X1,X0;z	·gcf64_3ff0000000000000(SB),X2;AP	X2,X0;T	a6;a5:z	·gcf64_bff0000000000000(SB),X2;AP	X1,X2;Au	X2,X0;z	·gcf64_3ff0000000000000(SB),X2;a6:BC	X1,X0;T	a8;a7:z	·gcf64_3ff0000000000000(SB),X2;Am	X0,X0;a8:A	O,S;s$20,O;Q$-1023,O;A$4294967295,Y;Aw	Y,W;r$1048575,S;Q$1072079006,S;Am	X1,X1;BB	O,X1;A	S,O;n$32,O;Ah	O,W;z	·gcf64_3dea39ef35793c76(SB),X3;AU	X1,X3;AP	X3,X0;B	W,X3;z	·gcf64_bff0000000000000(SB),X4;AP	X4,X3;Ac	X0,X2;Ac	X3,X0;a9:z	·gcf64_4000000000000000(SB),X3;AP	X0,X3;Ac	X0,X4;BC	X3,X0;z	·gcf64_3fe0000000000000(SB),X3;AU	X4,X3;AU	X4,X3;Ac	X0,X5;AU	X0,X0;Ac	X0,X6;AU	X0,X0;z	·gcf64_3fe62e42fee00000(SB),X7;AU	X7,X1;z	·gcf64_3fc39a09d078c69f(SB),X8;AU	X0,X8;z	·gcf64_3fcc71c51d8e78af(SB),X9;AP	X9,X8;AU	X0,X8;z	·gcf64_3fd999999997fa04(SB),X10;AP	X10,X8;AU	X0,X8;z	·gcf64_3fc2f112df3e5244(SB),X11;AU	X0,X11;z	·gcf64_3fc7466496cb03de(SB),X12;AP	X12,X11;AU	X0,X11;z	·gcf64_3fd2492494229359(SB),X13;AP	X13,X11;AU	X11,X0;z	·gcf64_3fe5555555555593(SB),X11;AP	X11,X0;AU	X0,X6;AP	X8,X6;AP	X3,X6;AU	X6,X5;AP	X5,X2;Au	X3,X2;AP	X2,X4;AP	X4,X1;Ac	X1,X0;z	·gcf64_bff0000000000000(SB),X1;aa:Am	X2,X2;T	ac;ab:B$-4616189618054758400,N;z	·gcf64_bff0000000000000(SB),X1;Am	X2,X2;ac:B	·_consts+1296(SB),H;Q	J,H;z	X0,(D)(H*1);A	J,H;B	·_consts+1304(SB),O;Q(D)(H*1),O;A	O,H;A(H)(D*1),H;Q$12,H;A(H)(D*1),H;Q$24,H;z(D)(H*1),X0;Aj	X0,X2;AH	ao;F	24(G),H;z(D)(H*1),X0;B	X0,H;f	H,I;AN	af;f	H,N;AI	ae;Aj	X0,X1;P	ad;JPS	ad;z	·gcf64_fff0000000000000(SB),X4;T	am;ad:Au	X0,X0;BC	X2,X0;T	an;ae:B	H,I;AS$31,H;K	H,$2034237440;AI	an;B$-4624424114038243328,H;f	I,H;AD	ag;Am	X2,X2;Am	X1,X1;T	al;af:B$9218868437227405311,I;f	H,I;AH	an;ag:z	·gcf64_3ff0000000000000(SB),X2;AP	X0,X2;B	X2,H;B	H,I;AS$32,H;Q$614242,H;K	H,$1129316351;AH	aj;K	H,$1074790399;v	ah;Au	X2,X0;z	·gcf64_3ff0000000000000(SB),X3;AP	X3,X0;T	ai;ah:AP	X2,X1;Au	X1,X0;z	·gcf64_bff0000000000000(SB),X1;ai:BC	X2,X0;T	ak;aj:Am	X0,X0;ak:A	H,N;s$20,H;Q$-1023,H;A$4294967295,O;Aw	O,I;r$1048575,N;Q$1072079006,N;Am	X2,X2;BB	H,X2;A	N,H;n$32,H;Ah	H,I;z	·gcf64_3dea39ef35793c76(SB),X3;AU	X2,X3;AP	X3,X0;B	I,X3;AP	X1,X3;Ac	X0,X1;Ac	X3,X0;al:z	·gcf64_4000000000000000(SB),X3;AP	X0,X3;Ac	X0,X4;BC	X3,X0;z	·gcf64_3fe0000000000000(SB),X3;AU	X4,X3;AU	X4,X3;Ac	X0,X5;AU	X0,X0;Ac	X0,X6;AU	X0,X0;z	·gcf64_3fe62e42fee00000(SB),X7;AU	X7,X2;z	·gcf64_3fc39a09d078c69f(SB),X7;AU	X0,X7;z	·gcf64_3fcc71c51d8e78af(SB),X8;AP	X8,X7;AU	X0,X7;z	·gcf64_3fd999999997fa04(SB),X8;AP	X8,X7;AU	X0,X7;z	·gcf64_3fc2f112df3e5244(SB),X8;AU	X0,X8;z	·gcf64_3fc7466496cb03de(SB),X9;AP	X9,X8;AU	X0,X8;z	·gcf64_3fd2492494229359(SB),X9;AP	X9,X8;AU	X8,X0;z	·gcf64_3fe5555555555593(SB),X8;AP	X8,X0;AU	X0,X6;AP	X7,X6;AP	X3,X6;AU	X6,X5;AP	X5,X1;Au	X3,X1;AP	X1,X4;AP	X2,X4;am:Ac	X4,X0;an:B	·_consts+1320(SB),H;Q	J,H;z	X0,(D)(H*1);ao:Q$88,G;z(D)(G*1),X0;B	·_consts+1312(SB),G;Q	J,G;z	·gcf64_3fc3333333333333(SB),X1;Aj	X1,X0;BE	DL;u	DL,(D)(G*1);ap:
V

TEXT ·Fn29519(SB),$40-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
B	32(D),H;K	I,G;Ad	a1;K	N,G;AW	a0;F(W)(J*4),G;A	G,G;A(H)(G*1),D
A D,r0+32(FP)
V
a0:F(W)(J*4),W;A	W,W;A(H)(W*1),W;F(O)(J*4),O;A	O,O;A(H)(O*1),H;A	H,28a;A	I,J;l	N,J;l	H,W;l	G,I;Az	I,W;A	J,G;s$1,G;F(G)(W*1),D;A D,(c);A J,4a;M Hp57(SB);C 8a,D;A	28a,G;Q	G,D
A D,r0+32(FP)
V
a1:F(O)(J*4),G;A	G,G;A(H)(G*1),D
A D,r0+32(FP)
V

TEXT ·Fn29687(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),D;F(O)(N*4),H;F-8(H),H;AZ	H;F(I)(N*1),W;y$2,W;Q$8,W;AZ	W;F	8(G),S;Q$12,J;Q$12,G;K	W,H;AR	H,W;A	W,(D)(S*1);A(D)(J*1),H;l	N,H;A	H,J;l	I,H;F(O)(H*4),H;F-8(H),H;y$2,J;Q$8,J;K	H,J;AR	H,J;A	J,(D)(G*1)
V

TEXT ·Fn29688(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),D;F(O)(N*4),H;F-8(H),H;AZ	H;F(I)(N*1),W;y$2,W;Q$8,W;AZ	W;A	G,S;Q$16,J;Q$4,G;K	W,H;AR	H,W;A	W,(D)(S*1);A(D)(J*1),H;l	N,H;A	H,J;l	I,H;F(O)(H*4),H;F-8(H),H;y$2,J;Q$8,J;K	H,J;AR	H,J;A	J,(D)(G*1)
V

TEXT ·Fn2977(SB),$72-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
q	AL,(D);f	G,$2;P	a2
B	D,m+0(FP)
B	32(D),H;F	4(J),I;A(I)(H*1),H;A	H,60a;A	N,G;A$9488901,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn3001(SB);C 24a,D;L	D,D;P	a0
B	m+0(FP),G
B	32(G),G;A	60a,H;F	96(H),J;A(J)(G*1),J;K	J,$63;AH	a1;Q$100,H;A(H)(G*1),G;y$3,J;F	8(J),H;K	G,H;A$0,D;A$-2000,H;CMOVLGE	H,D;K	G,J;AR	H,D;a0:
A D,r0+32(FP)
V
a1:A$-2000,D
A D,r0+32(FP)
V
a2:A$-1,D
A D,r0+32(FP)
V

TEXT ·Fn29854(SB),$96-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;P	a0;A$2,D;T	a2;a0:L	N,N;P	a1;A$2,D;T	a2;a1:B	32(D),H;F	32(N),Z;B$0,(H)(Z*1);F	24(N),Z;B$0,(H)(Z*1);F	16(N),Z;B$0,(H)(Z*1);F	8(N),Z;B$0,(H)(Z*1);A	N,Z;B$0,(H)(Z*1);F	4(N),I;F	8(N),O;F	12(N),W;F	16(N),S;R	Y,Y;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;A Y,36a;M ·gcasmFwdFn29852(SB);C 40a,D;a2:
A D,r0+24(FP)
V

TEXT ·Fn29933(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(G),I;A(I)(H*1),I;A	G,N;A(N)(H*1),N;A	I,O;R	N,I;s$1,I;r$2139062143,I;r	N,O;Q	O,I;Q$-4,G;A	G,G;A(G)(H*1),G;A	J,J;A(J)(H*1),H;A	H,J;R	G,H;s$1,H;r$2139062143,H;r	G,J;F(J)(H*1),G;A	I,H;R	G,I;s$1,I;r$2139062143,I;r	H,G;F(G)(I*1),D
A D,r0+16(FP)
V

TEXT ·Fn29943(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	G,G;AW	a0;B	32(D),D;A	J,H;T	a2;a0:
V
a1:Q$2,N;a2:A	J,I;A(D)(I*1),I;A	I,O;r$240,I;A	O,W;s$28,O;AE	I,O;F	1(N),I;A	I,I;u	R8B,(D)(I*1);A	W,I;s$16,W;r$240,W;s$12,I;r$15,I;AE	W,I;A	N,O;u	SIB,(D)(O*1);Q$4,J;F(H)(G*4),I;K	I,J;AH	a1;T	a0

TEXT ·Fn30016(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	280(J),I;A(I)(H*1),J;L	J,J;X	a0;B	H,48a;R	G,G;A$2048,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);B	·_consts+1328(SB),H;B	48a,I;A(H)(I*1),H;B	·_consts+1336(SB),O;A(I)(O*1),O;K	O,H;X	a0;B	·_consts+1344(SB),D;A$18959,(I)(D*1);B	·_consts+1352(SB),D;A$18960,(I)(D*1);B	·_consts+1360(SB),D;A$18961,(I)(D*1);B	·_consts+1336(SB),D;A	H,(I)(D*1);a0:
V

TEXT ·Fn30165(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	16(J),I;A	I,52a;B$0,(H)(I*1);F	8(J),N;A	N,48a;B$0,(H)(N*1);A	J,O;B$0,(H)(O*1);r$-1024,G;A	G,44a;F	1024(G),O;A	O,W;f	W,$2147418112;v	a0;R	O,O;T	a1;a0:A	O,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	44a,G
A	l0+8(FP),J
A	52a,I;A	48a,N;A	D,O
B	m+0(FP),D
a1:L	O,O;P	a2;F	20(J),G;A$1,(H)(G*1);R	D,D
A D,r0+16(FP)
V
a2:A	O,40a;A(H)(N*1),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;A	44a,H;A	40a,I;F(I)(H*1),H;F	1024(H),H;A	52a,N;A	H,(G)(N*1)
A	l0+8(FP),H
Q$12,H;A	I,(G)(H*1);A	48a,H;A	I,(G)(H*1);A$1,D
A D,r0+16(FP)
V

TEXT ·Fn3026(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;As	G;s$30,G;r$1,G;l	G,H;y$4,H;F	72(H),J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,48a;B	32(G),H;F	16(D),I;B$0,(H)(I*1);F	8(D),I;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);F	24(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),G;A	48a,H;F	48(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;X	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AF$1,N;AD	a0;F	216(I),N;A(N)(G*1),N;L	N,N;P	a1;a0:F	32(I),N;T	a2;a1:B	·_consts+40(SB),O;A(O)(G*1),O;Q	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;y$4,J;A	I,I;U(I)(G*1),I;F	56(H),W;Q	N,J;K	I,$1;P	ab;A	O,I;r$3,O;L	O,O;P	a9;T	a5;a3:R	D,D
A D,r0+16(FP)
V
a4:Q$44,H;A$27981124,(G)(H*1);A	44a,D
A D,r0+16(FP)
V
a5:AG	I;r$268435455,I;K	I,$3;AD	a7;T	a4;a6:Q$64,W;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(W),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	W,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(W),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(W),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(W),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(W),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(W),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(W),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;P	a6;T	a4;a8:AG	O;a9:F	8(N),S;B(S)(G*1),S;F	8(W),Y;B	S,(G)(Y*1);A	N,S;B(S)(G*1),S;A	W,Y;B	S,(G)(Y*1);Q$16,W;Q$16,N;K	O,$1;P	a8;T	a5;aa:Q$16,W;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),S;A	S,S;A(S)(G*1),S;F	8(W),Y;A	Y,Y;A	S,(G)(Y*1);F	4(W),Y;A	Y,Y;A	I,(G)(Y*1);A	W,I;A	O,(G)(I*1);L$65280,S;X	ac;A	O,I;AB(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(W),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;P	aa;T	a4

TEXT ·Fn303(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a5;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	16(J),N;A(I)(N*1),N;F	292(N),O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a4;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty2(SB),I;f	W,I;P	a3
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),G;A	N,J;k$-16;M	G;k$16
B	m+0(FP),G
K	40(G),$0;P	a1;A	D,44a;B	32(G),H;F-16(D),I
A	l0+8(FP),N
F-16(N),O;F-8(N),W;B(W)(H*1),W;F-8(D),S;B	W,(H)(S*1);A	O,O;B(O)(H*1),O;A	I,I;B	O,(H)(I*1);A	D,J;B	G,D;A	N,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn13604(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:Q$32,80(H);A	44a,D
A D,r0+16(FP)
V
a3:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:AA	D,D;T	a5

TEXT ·Fn30544(SB),$48-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
A	80(D),S;A	96(D),Y;A	S,Z;l	Y,S;K	S,$65536;AC	a0;M Hp1(SB);T	a4;a0:B	32(D),S;F-32(Z),Y;A	Y,80(D);A	N,Y;A	W,W;F	452(J),Z;A(Z)(S*1),Z;Q$36,Z;j	S,Z;C(Z),Z;B	64(D),d;A(Y)(S*1),N;A(W)(S*1),S;f	d,Z;v	a3;B	56(D),d;n$4,Z;B(d)(Z*1),g;B	8(d)(Z*1),H;B	Ty13(SB),Z;f	g,Z;P	a2
B	D,m+0(FP)
B	Y,32a;B	W,24a;B(H),W;F(O)(S*4),I;M	W
B	m+0(FP),O
K	40(O),$0;X	a1
V
a1:B	32(O),D;B	24a,G;AB(D)(G*1);B	32a,G;AB(D)(G*1);Q$32,80(O)
V
a2:B	g,D;B	Z,J;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);a4:AA	D,D;T	a4

TEXT ·Fn30765(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:F-32(O),I;A	I,80(D);L	J,J;P	a1;B	D,I;R	G,G;T	a3;a1:F	92(J),I;A(I)(N*1),I;L	I,I;P	a2;B	D,I;R	G,G;T	a3;a2:F	12(I),O;A(O)(N*1),O;Q$12,O;j	O,N;C(N),N;B	64(D),O;f	O,N;v	a6;B	56(D),O;n$4,N;B(O)(N*1),W;B	8(O)(N*1),H;B	Ty0(SB),N;f	W,N;P	a5
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),N;A	I,J;M	N
B	m+0(FP),I
K	40(I),$0;P	a4;B	32(I),G
A	l0+8(FP),H
Q$16,H;A(G)(H*1),G;K	G,D;A$0,G;Ay	D,G;a3:Q$32,80(I);A	G,D
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V
a5:B	W,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn30778(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	H,32a;F	4(J),I;A(I)(H*1),I;F	12(J),N;A(N)(H*1),N;A	I,O;l	N,I;K	N,O;A	N,W;AR	O,N;L	W,W;AR	N,I;L	G,G;P	a0;A	I,28a;F(I)(I*2),D;y$2,D;A$10,J;A D,(c);A J,4a;M Hp57(SB);C 8a,D;B	32a,H
A	l0+8(FP),J
A	28a,I;A	D,G;a0:F	28(J),N;A	G,(H)(N*1);l	I,G;A	G,D;A$2,J;A D,(c);A J,4a;M Hp57(SB);C 8a,D
A	l0+8(FP),G
F	24(G),H;B	32a,I;A	D,(I)(H*1);F	8(G),H;A(H)(I*1),H;A	H,24a;Q$16,G;A(G)(I*1),D;A$-2,J;A D,(c);A J,4a;M Hp57(SB);C 8a,D
A	l0+8(FP),G
Q$20,G;A	24a,H;Q	D,H;B	32a,I;A	H,(I)(G*1)
V

TEXT ·Fn30792(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;X	a2;L	G,G;X	a1;B	32(D),H;F	16(J),I;A(I)(H*1),I;L	I,I;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,48a;F	20(J),N;T	a5;a0:R	D,D;T	a3;a1:R	D,D;T	a3;a2:R	D,D;a3:
A D,r0+16(FP)
V
a4:B	H,D
A	l1+12(FP),G
B	I,H;a5:A	N,52a;A	N,I;A(H)(I*1),I;A(I)(H*1),I;A	I,44a;Q$8,I;A(I)(H*1),J;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	a6;A	52a,N;Q$4,N;A	48a,O
A	l0+8(FP),W
F(W)(O*4),S;F	20(S),S;K	S,N;AH	a4;R	D,D;T	a3;a6:A	44a,G;Q$20,G;A(G)(I*1),D;T	a3

TEXT ·Fn30803(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a9;a0:B	32(D),O;F-32(S),W;A	W,80(D);F	20(J),W;A(O)(W*1),W;L	W,W;X	a3;B	64(D),O;C	W,W;f	O,W;v	a8;B	56(D),O;n$4,W;B(O)(W*1),S;B	8(O)(W*1),H;B	Ty4(SB),O;f	S,O;P	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(H),O;R	N,N;A	N,I;M	O
B	m+0(FP),O
K	40(O),$0;P	a2;L	D,D;P	a1;B	32(O),G;B	O,D
A	l0+8(FP),J
B	G,O
A	l1+12(FP),G
T	a4;a1:A$85,D;T	a6;a2:R	D,D
A D,r0+16(FP)
V
a3:F	4(J),H;A(O)(H*1),H;K	H,G;AI	a5;a4:F	8(J),H;A	G,(O)(H*1);B	D,O;R	D,D;T	a6;a5:B	D,O;A$85,D;a6:Q$32,80(O)
A D,r0+16(FP)
V
a7:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:AA	D,D;T	a9

TEXT ·Fn30821(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	20(J),N;A(I)(N*1),N;L	N,N;X	a3;A	J,N;A(N)(I*1),G;L	G,G;X	a2;F	28(J),O;A(O)(I*1),O;F	8(O),W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a5;B	56(D),W;n$4,I;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty6(SB),I;f	S,I;P	a4
B	D,m+0(FP)
A	J,l0+8(FP)
B	N,24a;B(H),I;A	O,J;M	I
B	m+0(FP),I
K	40(I),$0;P	a1;B	32(I),D
A	l0+8(FP),J
B	24a,N;B	D,G;B	I,D;B	G,I;T	a2;a1:
V
a2:A$0,(I)(N*1);a3:F	32(J),G;B$0,(I)(G*1);Q$32,80(D)
V
a4:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:AA	D,D;T	a6

TEXT ·Fn30845(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a8;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	12(J),N;A	J,O;A(O)(I*1),G;A(N)(I*1),N;L	G,G;X	a1;F	8(N),W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a7;B	56(D),W;n$4,I;B(I)(W*1),S;B	8(I)(W*1),H;B	Ty6(SB),I;f	S,I;P	a6
A	J,l0+8(FP)
A	N,28a;B	O,32a;B(H),I;A	N,J;M	I
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
A	28a,N;B	32a,O;a1:F	24(J),W;A$0,(I)(W*1);B$0,(I)(O*1);F	8(N),O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a5;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty6(SB),I;f	W,I;P	a4;B(H),I;A	J,G;A	N,J;M	I
B	m+0(FP),I
K	40(I),$0;X	a3;a2:
V
a3:Q$32,80(I)
V
a4:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn30891(SB),$40-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),O;F-32(S),W;A	W,80(D);A	I,I;B$0,(O)(I*1);F	580(J),W;A(O)(W*1),W;L	W,W;P	a1;B	D,I;T	a3;a1:F	876(J),S;A(O)(S*1),S;L	S,S;P	a2;B	D,I;T	a3;a2:Q$88,W;j	W,O;C(O),O;B	64(D),W;f	W,O;v	a6;B	56(D),W;n$4,O;B(W)(O*1),S;B	8(W)(O*1),H;B	Ty8(SB),O;f	S,O;P	a5
B	D,m+0(FP)
B	I,24a;B(H),I;M	I
B	m+0(FP),I
K	40(I),$0;P	a4;B	32(I),G;B	24a,H;A	D,(G)(H*1);a3:Q$32,80(I);R	D,D
A D,r0+24(FP)
V
a4:R	D,D
A D,r0+24(FP)
V
a5:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn30944(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
q	AL,(D);A	G,J;A$8740818,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a7
A	l3+20(FP),H
L	H,H;P	a0
B	m+0(FP),G
B	32(G),G
A	l2+16(FP),H
A	H,H;A(G)(H*1),H;T	a1;a0:
B	m+0(FP),D
A	l2+16(FP),J
R	G,G;A$10,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37981(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a6;B	32(H),G;A	D,H;a1:K	H,$35;X	a3;K	H,$38;X	a2;K	H,$40;P	a4;a2:A$40,H;a3:
A	l0+8(FP),J
Q$56,J;A	H,(G)(J*1);R	D,D;T	a5;a4:A$7,D;a5:
A D,r0+24(FP)
V
a6:R	D,D
A D,r0+24(FP)
V
a7:A$12,D
A D,r0+24(FP)
V

TEXT ·Fn31090(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	20(J),O;F	16(J),W;A(W)(H*1),W;F	12(W),S;A(H)(O*1),O;K	O,S;AI	b3
B	D,m+0(FP)
A	J,l0+8(FP)
A	W,60a;F	32(J),O;A	W,S;A(H)(S*1),S;A	S,Y;U(H)(Y*1),Y;A(O)(H*1),O;A	O,56a;K	Y,$255;X	ab;K	Y,$30;X	aa;F	8(J),Z;F	1(S),d;A(H)(Z*1),Z;K	Y,$28;P	a2;F	3(S),Y;K	Z,Y;AD	a0;K	Z,d;AD	a1;a0:AB	S;w(H)(S*1),S;A	S,Y;y$8,S;s$8,Y;AE	Y,S;AJ	S,S;T	ac;a1:R	S,S;T	ac;a2:K	Y,$29;P	a5;F	5(S),Y;K	Z,Y;AD	a3;K	Z,d;AD	a4;a3:F	1(S),Y;A(H)(Y*1),S;A	S,Y;AT$16,Y;R	S,Y;r$-16711936,Y;s$8,Y;AT$24,S;R	Y,S;T	ac;a4:R	S,S;T	ac;a5:K	Y,$246;AH	a6;F-139(Y),S;T	ac;a6:Q$2,S;K	Z,d;BD	R15B;U	R15B,g;K	Z,S;BE	R10B;U	R10B,S;AE	S,g;K	Y,$250;AH	a8;L	g,g;X	a7;A	d,Z;U(H)(Z*1),S;y$8,Y;AE	Y,S;Q$-63124,S;T	ac;a7:R	S,S;T	ac;a8:L	g,g;P	a9;R	S,S;T	ac;a9:A	d,Z;U(H)(Z*1),S;y$8,Y;AE	Y,S;Q$-64148,S;AZ	S;T	ac;aa:F	8(J),O;A(H)(O*1),G;A	S,J;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn31085(SB);C 24a,D
B	m+0(FP),H
B	32(H),O;Ag$16,D
A	l0+8(FP),J
A	60a,W;B	O,H;A	D,S
B	m+0(FP),D
A	56a,O;T	ac;ab:F	3(S),Y;U(H)(Y*1),Y;F	2(S),Z;U(H)(Z*1),Z;F	1(S),d;U(H)(d*1),S;y$8,Z;y$16,S;AE	Z,S;AE	Y,S;y$8,S;Q$32768,S;Ag$16,S;ac:F	128(O),Y;A	S,(H)(Y*1);F	4(W),S;A	S,S;A(S)(H*1),S;A	S,Y;U(H)(Y*1),Y;K	Y,$255;X	ao;K	Y,$30;X	an;F	8(J),Z;F	1(S),d;A(H)(Z*1),Z;K	Y,$28;P	af;F	3(S),Y;K	Z,Y;AD	ad;K	Z,d;AD	ae;ad:AB	S;w(H)(S*1),S;A	S,Y;y$8,S;s$8,Y;AE	Y,S;AJ	S,S;T	ap;ae:R	S,S;T	ap;af:K	Y,$29;P	ai;F	5(S),Y;K	Z,Y;AD	ag;K	Z,d;AD	ah;ag:F	1(S),Y;A(H)(Y*1),S;A	S,Y;AT$16,Y;R	S,Y;r$-16711936,Y;s$8,Y;AT$24,S;R	Y,S;T	ap;ah:R	S,S;T	ap;ai:K	Y,$246;AH	aj;F-139(Y),S;T	ap;aj:Q$2,S;K	Z,d;BD	R15B;U	R15B,g;K	Z,S;BE	R10B;U	R10B,S;AE	S,g;K	Y,$250;AH	al;L	g,g;X	ak;A	d,Z;U(H)(Z*1),S;y$8,Y;AE	Y,S;Q$-63124,S;T	ap;ak:R	S,S;T	ap;al:L	g,g;P	am;R	S,S;T	ap;am:A	d,Z;U(H)(Z*1),S;y$8,Y;AE	Y,S;Q$-64148,S;AZ	S;T	ap;an:F	8(J),O;A(H)(O*1),G;A	S,J;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn31085(SB);C 24a,D
B	m+0(FP),H
B	32(H),O;Ag$16,D
A	l0+8(FP),J
A	60a,W;B	O,H;A	D,S
B	m+0(FP),D
A	56a,O;T	ap;ao:F	3(S),Y;U(H)(Y*1),Y;F	2(S),Z;U(H)(Z*1),Z;F	1(S),d;U(H)(d*1),S;y$8,Z;y$16,S;AE	Z,S;AE	Y,S;y$8,S;Q$32768,S;Ag$16,S;ap:F	132(O),Y;A	S,(H)(Y*1);Q$8,W;A	W,W;A(W)(H*1),W;A	W,S;U(H)(S*1),S;K	S,$255;X	b1;K	S,$30;X	b0;F	8(J),G;F	1(W),J;A(H)(G*1),G;K	S,$28;P	as;F	3(W),I;K	G,I;AD	aq;K	G,J;AD	ar;aq:F	1(W),G;w(H)(G*1),G;A	G,J;y$8,G;s$8,J;AE	J,G;AJ	G,G;T	b2;ar:R	G,G;T	b2;as:K	S,$29;P	av;F	5(W),I;K	G,I;AD	at;K	G,J;AD	au;at:F	1(W),J;A(H)(J*1),G;A	G,J;AT$16,J;R	G,J;r$-16711936,J;s$8,J;AT$24,G;R	J,G;T	b2;au:R	G,G;T	b2;av:K	S,$246;AH	aw;F-139(S),G;T	b2;aw:F	2(W),I;K	G,J;BD	DIB;U	DIB,N;K	G,I;BE	CL;U	CL,G;AE	G,N;K	S,$250;AH	ay;L	N,N;X	ax;A	J,J;U(H)(J*1),G;y$8,S;AE	S,G;Q$-63124,G;T	b2;ax:R	G,G;T	b2;ay:L	N,N;P	az;R	G,G;T	b2;az:A	J,J;U(H)(J*1),G;y$8,S;AE	S,G;Q$-64148,G;AZ	G;T	b2;b0:F	8(J),O;A(H)(O*1),G;A	W,J;R	N,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn31085(SB);C 24a,D
B	m+0(FP),H
B	32(H),H;Ag$16,D;A	56a,O;A	D,G;T	b2;b1:F	3(W),J;U(H)(J*1),G;F	2(W),J;U(H)(J*1),J;F	1(W),I;U(H)(I*1),I;y$8,J;y$16,I;AE	J,I;AE	I,G;y$8,G;Q$32768,G;Ag$16,G;b2:F	136(O),J;A	G,(H)(J*1);R	D,D;T	b4;b3:A$161,D;b4:
A D,r0+16(FP)
V

TEXT ·Fn31115(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	96(G),N;A(I)(N*1),N;F	300(J),O;A(I)(O*1),O;K	O,N;v	a2;F	304(J),O;Al$252,N,N;F	40(G),W;j	I,W;C(W),W;B	64(D),S;Q(I)(O*1),N;f	S,W;v	a5;B	56(D),I;n$4,W;B(I)(W*1),O;B	8(I)(W*1),H;B	Ty0(SB),J;f	O,J;P	a4
B	D,m+0(FP)
A	N,28a;B(H),I;A	G,J;R	G,G;M	I
B	m+0(FP),I
K	40(I),$0;P	a1;B	32(I),G;A	28a,H;F	180(H),J;A	D,(G)(J*1);Q$208,H;A	D,(G)(H*1);T	a3;a1:
V
a2:B	D,I;a3:Q$32,80(I)
V
a4:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:AA	D,D;T	a6

TEXT ·Fn31117(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;A	J,H;A(G)(H*1),H;F	408(H),I;A(I)(G*1),I;F	16(J),N;A	I,(G)(N*1);Q$416,H;A(H)(G*1),H;Q$20,J;A	H,(G)(J*1);K	I,$2;AI	a0;F-1(I),J;T	a3;a0:R	D,D;a1:
A D,r0+16(FP)
V
a2:AG	J;a3:A	H,I;A(G)(I*1),I;Q$16,H;A	H,N;A(G)(N*1),N;K	N,I;v	a4;K	J,$1;P	a2;R	D,D;T	a1;a4:A$8,D;T	a1

TEXT ·Fn31146(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;F	44(J),N;A(N)(H*1),N;A(I)(H*1),I;L	N,N;X	a0;A	N,O;A(O)(H*1),O;L	O,O;X	a0;F	96(O),W;A(H)(W*1),W;L	W,W;X	a0;Q$88,O;A	N,(H)(O*1);a0:
B	D,m+0(FP)
Q$504,I;A	I,44a;A(I)(H*1),J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn30783(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;P	a1;B	32(H),G;A	44a,H;A(H)(G*1),H;Q$88,H;A(H)(G*1),H;F	36(H),J;A(J)(G*1),J
A	l0+8(FP),I
F	36(I),N;A	J,(G)(N*1);F	28(H),J;B(J)(G*1),J;F	28(I),N;B	J,(G)(N*1);F	20(H),J;B(J)(G*1),J;F	20(I),N;B	J,(G)(N*1);Q$12,H;B(H)(G*1),H;F	12(I),J;B	H,(G)(J*1);a1:
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn31147(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;F	44(J),N;A(N)(H*1),N;A(I)(H*1),I;L	N,N;X	a0;A	N,O;A(O)(H*1),O;L	O,O;X	a0;F	96(O),W;A(H)(W*1),W;L	W,W;X	a0;Q$88,O;A	N,(H)(O*1);a0:
B	D,m+0(FP)
Q$504,I;A	I,44a;A(I)(H*1),J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn30782(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;P	a1;B	32(H),G;A	44a,H;A(H)(G*1),H;Q$88,H;A(H)(G*1),H;F	36(H),J;A(J)(G*1),J
A	l0+8(FP),I
F	36(I),N;A	J,(G)(N*1);F	28(H),J;B(J)(G*1),J;F	28(I),N;B	J,(G)(N*1);F	20(H),J;B(J)(G*1),J;F	20(I),N;B	J,(G)(N*1);Q$12,H;B(H)(G*1),H;F	12(I),J;B	H,(G)(J*1);a1:
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn31173(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	280(J),I;A(I)(H*1),I;L	I,I;AW	a0
B	D,m+0(FP)
A	G,l1+12(FP)
A	I,48a;F	284(J),N;A(N)(H*1),N;Q$-12,N;A$1,J;T	a3;a0:R	D,D;a1:
A D,r0+16(FP)
V
a2:
B	m+0(FP),D
B	32(D),O;F	1(H),J
A	l1+12(FP),G
A	44a,N;B	O,H;a3:A	J,52a;F	12(N),I;A	I,44a;A	I,I;A(I)(H*1),J;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;A	52a,H;A	48a,I;K	H,I;AC	a4;L	D,D;P	a2;a4:L	D,D;P	a0;A	44a,D;T	a1

TEXT ·Fn31235(SB),$128-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,G;A(G)(H*1),I;K	I,$-1;X	a3
A	J,l0+8(FP)
B	G,104a;F	32(J),N;A	N,100a;U(N)(H*1),O;L	O,O;X	a0;F	36(J),O;A(H)(O*1),W;K	W,I;X	a2;a0:F	16(J),O;A(H)(O*1),O;F	12(O),W;A(W)(H*1),W;A	W,S;AT$16,W;R	S,W;r$-16711936,W;s$8,W;AT$24,S;R	W,S;L	S,S;X	a1
B	D,m+0(FP)
A	S,40a;F	1(I),W;A	S,Y;R	Z,Z;T	ak;a1:R	D,D;T	a4;a2:F	44(J),I;A(H)(I*1),S;F	48(J),Y;A(Y)(H*1),Y;K	Y,S;v	a5;B	H,112a;A	O,96a;A	I,92a;A	Y,76a;F	16(J),Z;A	J,d;A(H)(Z*1),Z;A	Z,64a;A(H)(d*1),d;A	d,60a;AB	W;T	a9;a3:R	D,D;a4:
A D,r0+16(FP)
V
a5:u$0,(H)(N*1);a6:U(N)(H*1),I;L	I,I;P	a7;R	D,D;T	a4;a7:Q$40,J;A(H)(J*1),D;A(H)(O*1),J;A	J,(H)(G*1)
A D,r0+16(FP)
V
a8:
A	l0+8(FP),J
A	100a,N;A	96a,O;A	60a,d;A	G,S;A	I,W;B	104a,G;A	92a,I;a9:F(S)(S*2),g;F(Z)(g*4),D;F	17(D),D;A	D,D;U(D)(H*1),D;y$16,D;F(Z)(g*4),I;F	16(I),I;A	I,I;U(I)(H*1),I;y$24,I;A	I,44a;F(Z)(g*4),G;F	18(G),G;A	G,G;U(G)(H*1),G;y$8,G;F(Z)(g*4),O;F	19(O),O;A	O,O;U(O)(H*1),O;AE	D,I;AE	G,I;AE	O,I;F(Z)(g*4),J;F	21(J),J;A	J,J;U(J)(H*1),J;F(Z)(g*4),d;F	20(d),d;A	d,d;U(H)(d*1),d;F(Z)(g*4),N;F	22(N),N;A	N,N;U(N)(H*1),N;y$16,J;y$24,d;AE	J,d;y$8,N;AE	d,N;F(Z)(g*4),J;F	23(J),J;A	J,J;U(J)(H*1),J;A	J,d;AE	N,J;K	W,I;Ay	W,I;K	I,J;AH	af;A	S,48a;A	N,72a;A	I,56a;A	d,88a;F(Z)(g*4),W;F	27(W),W;A	W,W;F(Z)(g*4),Y;F	26(Y),Y;A	Y,Y;U(Y)(H*1),Y;F(Z)(g*4),S;F	25(S),S;A	S,S;U(S)(H*1),S;F(Z)(g*4),g;F	24(g),g;A	g,g;U(H)(g*1),g;As	I;A	44a,Z;F(D)(Z*1),N;Q	G,N;Q	O,N;U(W)(H*1),W;y$8,Y;y$16,S;y$24,g;A	g,68a;Q	I,N;A	D,84a;R	D,D;A	D,52a;A	84a,D;T	ab;aa:F	1(Z),H;AG	N;A	44a,Z;A	88a,d;A	68a,g;A	H,52a;B	112a,H;ab:AE	S,g;AE	Y,g;AE	W,g;K	N,g;AI	ad;A	56a,g;A	68a,d;F(d)(g*1),H;Q	S,H;Q	Y,H;Q	W,H;l	O,H;l	G,H;l	D,H;l	Z,H;A	52a,Z;Q	Z,H;L	H,H;P	ac;K	Z,I;X	ag;F(Z)(g*1),H;K	J,H;AH	aa;A	72a,G;A	88a,H;F(H)(G*1),I;F	1(I),I;B	112a,H;A	48a,S;A	76a,Y;A	64a,Z;T	af;ac:A	60a,G;F	16(G),J;B	112a,I;A(I)(J*1),J;K	J,H;v	ae;T	ah;ad:A	60a,G;B	H,I;A	52a,Z;A	56a,g;ae:F(Z)(g*1),H;A	48a,S;A	76a,Y;A	64a,Z;A	H,I;B	112a,H;af:F	1(S),G;K	Y,G;P	a8;T	ai;ag:B	104a,G;B	112a,H
A	l0+8(FP),J
A	100a,N;A	96a,O;T	a5;ah:A	92a,W;A	48a,S;A	S,(I)(W*1);F(Z)(g*1),W;A	96a,O;A	W,(I)(O*1)
A	l0+8(FP),J
F	40(J),W;A	H,(I)(W*1);B	104a,G;B	I,H;A	100a,N;T	a6;ai:B	104a,G
A	l0+8(FP),J
A	100a,N;A	96a,O;T	a5;aj:B	104a,G;A	100a,N;A	40a,Y;ak:F(Z)(S*1),d;s$1,d;F(d)(d*2),g;F(O)(g*4),G;F	20(G),G;A	G,G;A(H)(G*1),G;A	G,36a;F(O)(g*4),D;F	16(D),D;A	D,D;A(D)(H*1),D;A	D,80a;AT$16,G;A	36a,N;R	N,G;r$-16711936,G;s$8,G;AT$24,N;AT$16,D;A	80a,Y;R	Y,D;r$-16711936,D;s$8,D;AT$24,Y;R	D,Y;R	G,N;K	Y,W;AH	al;K	N,W;AD	an;F	1(d),Z;T	am;al:A	d,S;am:K	S,Z;AH	aj;T	ap;an:F(O)(g*4),G;F	24(G),G;A	G,G;A(H)(G*1),G;l	Y,I;F	1(I),O;As	O;A	G,S;AT$16,G;R	S,G;r$-16711936,G;s$8,G;AT$24,S;R	G,S;K	O,S;AI	ao;F(I)(S*1),G;F	1(G),G;T	aq;ao:R	G,G;T	aq;ap:R	G,G;aq:A	J,I;A(H)(I*1),I;K	N,W;AD	ar;F	1(d),N;A	40a,O;K	O,N;X	av;A	N,d;ar:F	44(J),N;A	d,(H)(N*1);F	36(J),N;A	N,96a;A	W,(H)(N*1);A	100a,O;u$1,(H)(O*1);L	G,G;X	as;Q$16,I;A(H)(I*1),I;K	I,G;v	as;Q$40,J;A	G,(H)(J*1);T	au;as:
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn31236(SB)
B	m+0(FP),G
B	32(G),G;A	100a,H;U(G)(H*1),H;L	H,H;P	at;A	96a,N;B	G,H;R	G,G;T	au;at:
A	l0+8(FP),H
Q$40,H;A(G)(H*1),H;A	96a,N;A	H,D;B	G,H;A	D,G;au:A(H)(N*1),J;B	104a,I;A	J,(H)(I*1);A	G,D;T	a4;av:R	D,D;T	a4

TEXT ·Fn31241(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,G;A(G)(H*1),I;K	I,$-1;X	a3;B	G,56a;F	32(J),N;U(N)(H*1),O;L	O,O;X	a0;F	36(J),O;A(H)(O*1),W;K	W,I;X	a2;a0:F	16(J),O;A(H)(O*1),O;F	12(O),W;A(W)(H*1),W;A	W,S;AT$16,W;R	S,W;r$-16711936,W;s$8,W;AT$24,S;R	S,W;L	W,W;X	a1;A	N,52a;A	W,40a;AB	I;A	W,S;R	Y,Y;T	ad;a1:R	D,D;T	a4;a2:F	44(J),I;A(H)(I*1),S;F	48(J),Y;A(Y)(H*1),Y;K	Y,S;v	a5;F	16(J),Z;A	J,d;F(S)(S*2),g;y$2,g;A(H)(d*1),d;Q(H)(Z*1),g;AB	W;T	a9;a3:R	D,D;a4:
A D,r0+16(FP)
V
a5:u$0,(H)(N*1);a6:U(N)(H*1),I;L	I,I;P	a7;R	D,D;T	a4;a7:Q$40,J;A(H)(J*1),D;A(H)(O*1),J;A	J,(H)(G*1)
A D,r0+16(FP)
V
a8:Q$12,g;A	Z,W;A	G,S;B	56a,G;a9:F	16(g),Z;A	Z,Z;A(Z)(H*1),Z;A	Z,44a;F	20(g),D;A	D,D;A(D)(H*1),D;AT$16,Z;A	44a,G;R	G,Z;r$-16711936,Z;s$8,Z;AT$24,G;R	G,Z;A	D,G;AT$16,D;R	G,D;r$-16711936,D;s$8,D;AT$24,G;R	G,D;K	W,Z;Ay	W,Z;K	Z,D;AH	aa;F	24(g),G;A	G,G;A(G)(H*1),G;A	G,W;AT$16,G;R	W,G;r$-16711936,G;s$8,G;AT$24,W;R	W,G;L	G,G;X	aa;F	16(d),W;A(H)(W*1),W;K	W,G;AH	ab;aa:F	1(S),G;K	Y,G;P	a8;B	56a,G;T	a5;ab:A	S,(H)(I*1);F	40(J),I;A	G,(H)(I*1);A	Z,(H)(O*1);B	56a,G;T	a6;ac:B	56a,G;A	52a,N;A	40a,S;ad:F(Y)(W*1),Z;s$1,Z;F(Z)(Z*2),d;F(O)(d*4),g;F	20(g),g;A	g,g;A(g)(H*1),g;A	g,36a;F(O)(d*4),G;F	16(G),G;A	G,G;A(G)(H*1),G;A	G,32a;AT$16,g;A	36a,N;R	N,g;r$-16711936,g;s$8,g;AT$24,N;AT$16,G;A	32a,S;R	S,G;r$-16711936,G;s$8,G;AT$24,S;R	S,G;R	N,g;K	G,I;AH	ae;K	g,I;AD	ag;F	1(Z),Y;T	af;ae:A	Z,W;af:K	W,Y;AH	ac;T	ah;ag:F(O)(d*4),G;F	24(G),G;A	G,G;A(G)(H*1),G;A	G,N;AT$16,G;R	N,G;r$-16711936,G;s$8,G;AT$24,N;R	N,G;T	ai;ah:R	G,G;ai:A	J,N;A(H)(N*1),N;K	g,I;AD	aj;F	1(Z),O;A	40a,W;K	W,O;X	an;A	O,Z;aj:F	44(J),O;A	Z,(H)(O*1);F	36(J),O;A	O,48a;A	I,(H)(O*1);A	52a,I;u$1,(H)(I*1);L	G,G;X	ak;Q$16,N;A(H)(N*1),N;K	N,G;v	ak;Q$40,J;A	G,(H)(J*1);T	am;ak:
B	D,m+0(FP)
A	J,l0+8(FP)
B D,(c);A J,8a;M ·gcasmFwdFn31242(SB)
B	m+0(FP),G
B	32(G),G;A	52a,H;U(G)(H*1),H;L	H,H;P	al;A	48a,O;B	G,H;R	G,G;T	am;al:
A	l0+8(FP),H
Q$40,H;A(G)(H*1),H;A	48a,O;A	H,D;B	G,H;A	D,G;am:A(H)(O*1),J;B	56a,I;A	J,(H)(I*1);A	G,D;T	a4;an:R	D,D;T	a4

TEXT ·Fn31299(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	100(J),I;F	686(J),N;w(N)(H*1),O;A(I)(H*1),I;L	O,O;X	a0;A	I,36a;A	N,44a;F	692(J),N;A	N,40a;A(N)(H*1),G;A	I,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn30730(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H;A	44a,I;AK$0,(H)(I*1);A	40a,I;A$0,(H)(I*1)
A	l0+8(FP),J
A	36a,I;a0:F	688(J),N;w(N)(H*1),O;L	O,O;X	a1;A	N,44a;F	696(J),N;A	N,40a;A(N)(H*1),G;A	I,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn30730(SB)
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),H;A	44a,D;AK$0,(H)(D*1);A	40a,D;A$0,(H)(D*1)
A	l0+8(FP),J
a1:F	684(J),D;u$0,(H)(D*1)
V
a2:
V

TEXT ·Fn31349(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),N;F-16(N),H;F	16(J),I;j	32(D),I;A	H,80(D);A(I),H;L	H,H;AW	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,60a;A	H,64a;R	I,I;T	a3;a0:R	G,G;a1:A	N,80(D);A	G,D
A D,r0+16(FP)
V
a2:B	H,D
A	l0+8(FP),J
A	60a,N;a3:A	I,68a;Q$-4,N;A	I,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31298(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a6;L	D,D;P	a4;B	32(H),I;A	60a,N;Q$-4,N;A(I)(N*1),G;B	H,D
A	l1+12(FP),J
B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;X	a5
B	m+0(FP),H
a4:A	68a,I;AB	I;A	64a,O;K	O,I;P	a2;B	H,D;A	60a,N;T	a0;a5:
B	m+0(FP),D
A	60a,N;A	68a,G;T	a1;a6:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn31428(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),O;A	I,W;l	O,I;K	I,$65536;AC	a0;M Hp1(SB);T	a4;a0:B	32(D),I;F-32(W),O;A	O,80(D);F	4(J),O;A(O)(I*1),O;F	196(O),W;B$21,(I)(W*1);F	188(O),W;B$0,(I)(W*1);Q$180,O;A$4294967275,W;B	W,(I)(O*1);F	52(J),O;F	12(J),W;A(W)(I*1),W;Q$56,W;A(W)(I*1),W;Q$8,W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),J;f	S,W;v	a3;B	56(D),I;n$4,W;B(I)(W*1),O;B	8(I)(W*1),H;B	Ty5(SB),I;f	O,I;P	a2
B	D,m+0(FP)
B(H),I;R	G,G;A	G,N;M	I
B	m+0(FP),I
K	40(I),$0;X	a1;R	D,D
A D,r0+16(FP)
V
a1:Q$32,80(I);R	D,D
A D,r0+16(FP)
V
a2:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a3:M	Tbnd(SB);a4:AA	D,D;T	a4

TEXT ·Fn31543(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),D;F	20(J),H;Q$65,J;U(D)(J*1),J;A(H)(D*1),H;L	J,J;X	a0;F	4(H),J;A(J)(D*1),J;F	2(H),O;w(D)(O*1),O;F(J)(O*8),W;F(J)(O*8),J;F	4(J),J;A	J,J;Ag$10,N;A	N,(D)(J*1);A	W,J;Ag$10,G;A	G,(D)(J*1);F	8(H),G;A(G)(D*1),G;Q	O,G;A	G,G;L	I,I;A$2,J;A$1,I;t	I,J;u	BL,(D)(G*1);a0:F	2(H),G;w(D)(G*1),H;AB	H;AK	H,(D)(G*1)
V

TEXT ·Fn31579(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	12(J),H;A(H)(D*1),I;F	8(J),N;A(N)(D*1),N;F	16(J),O;A(O)(D*1),O;F(N)(O*8),N;K	I,N;P	a0;F	4(J),G;A(G)(D*1),G;L	G,G;X	a1;A	G,G;A(D)(G*1),H;L	H,H;P	a1;A$130,(D)(G*1)
V
a0:A	I,J;A	G,(D)(J*1);A(H)(D*1),G;F	4(G),J;A$2,(D)(J*1);Q$8,G;A	G,(D)(H*1);a1:
V

TEXT ·Fn31580(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	12(J),H;A(H)(D*1),I;F	8(J),N;A(N)(D*1),N;F	16(J),O;A(O)(D*1),O;F(N)(O*8),N;K	I,N;P	a0;F	4(J),G;A(G)(D*1),G;L	G,G;X	a1;A	G,G;A(D)(G*1),H;L	H,H;P	a1;A$130,(D)(G*1)
V
a0:A	I,J;A	G,(D)(J*1);A(H)(D*1),G;F	4(G),J;A$0,(D)(J*1);Q$8,G;A	G,(D)(H*1);a1:
V

TEXT ·Fn31595(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	8(G),O;A(O)(H*1),O;K	O,I;X	a2;A	J,W;A(W)(H*1),W;A	G,S;A(S)(H*1),S;K	S,W;Ad	a1;AN	a0;L	W,W;AW	a6;F	12(J),S;A(S)(H*1),S;F	12(G),Y;A(Y)(H*1),Y;F(S)(W*4),S;F-4(S),S;F(Y)(W*4),Y;F-4(Y),Y;T	a8;a0:A$-1,W;T	a4;a1:A$1,W;T	a4;a2:F	8(N),O;A	I,(H)(O*1);B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31625(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3
A D,r0+24(FP)
V
a3:R	D,D
A D,r0+24(FP)
V
a4:K	W,$-1;P	a5;F	8(N),I;A	O,(H)(I*1);A	J,H;A	G,J;A	H,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31639(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3
A D,r0+24(FP)
V
a5:F	8(N),O;A	I,(H)(O*1);B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31639(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3
A D,r0+24(FP)
V
a6:R	W,W;T	a4;a7:AG	W;Q$-4,S;Q$-4,Y;a8:A	S,Z;A(Z)(H*1),Z;A	Y,d;A(d)(H*1),d;K	d,Z;AI	aa;AH	a9;K	W,$1;P	a7;T	a6;a9:A$-1,W;T	a4;aa:A$1,W;T	a4

TEXT ·Fn31597(SB),$32-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	12(J),N;A(N)(I*1),N;L	N,N;X	a2;F	4(J),O;B	·_consts+1368(SB),W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),G;f	S,W;v	a5;B	56(D),I;n$4,W;B(I)(W*1),O;B	8(I)(W*1),H;B	Ty6(SB),I;f	O,I;P	a4
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),I;y$2,G;A	N,J;M	I
B	m+0(FP),I
K	40(I),$0;P	a1
A	l0+8(FP),D
F	8(D),G;A	D,D;B	32(I),H;B$0,(H)(G*1);B$0,(H)(D*1);T	a3;a1:
V
a2:B	D,I;a3:Q$32,80(I)
V
a4:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:AA	D,D;T	a6

TEXT ·Fn31623(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	8(J),I;A(I)(H*1),I;F	8(G),O;A(H)(O*1),O;K	O,I;P	a2;A	J,O;A(O)(H*1),O;A	G,W;A(W)(H*1),W;K	W,O;Ad	a1;AN	a0;L	O,O;AW	a6;F	12(J),W;A(W)(H*1),W;F	12(G),S;A(S)(H*1),S;F(W)(O*4),W;F-4(W),W;F(S)(O*4),S;F-4(S),S;T	a8;a0:A$-1,O;T	a4;a1:A$1,O;T	a4;a2:F	8(N),O;A	I,(H)(O*1);B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31625(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3
A D,r0+24(FP)
V
a3:R	D,D
A D,r0+24(FP)
V
a4:K	O,$-1;X	a5;F	8(N),O;A	I,(H)(O*1);B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31639(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3
A D,r0+24(FP)
V
a5:F	8(N),O;L	I,I;AY	SIB;U	SIB,I;A	I,(H)(O*1);A	J,H;A	G,J;A	H,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31639(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3
A D,r0+24(FP)
V
a6:R	O,O;T	a4;a7:AG	O;Q$-4,W;Q$-4,S;a8:A	W,Y;A(Y)(H*1),Y;A	S,Z;A(Z)(H*1),Z;K	Z,Y;AI	aa;AH	a9;K	O,$1;P	a7;T	a6;a9:A$-1,O;T	a4;aa:A$1,O;T	a4

TEXT ·Fn31626(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;Ad	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	32(D),H;A	J,I;B	I,64a;A$0,(H)(I*1);F	8(J),O;A$0,(H)(O*1);F	4(J),O;A(O)(H*1),N;L	N,N;AW	a0;y$2,N;L	N,N;X	a0;F	12(J),I;A(I)(H*1),J;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
B	64a,I;a0:A	G,G;AS$1,G;A$2454267027,H;Ar	H,G;AS$35,G;B	G,56a;AB	G;A	G,52a;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn31607(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;P	a1;B	32(H),H;B	64a,J;A	52a,I;A	I,(H)(J*1)
A	l0+8(FP),J
Q$12,J;A(J)(H*1),J;B	56a,I;F(J)(I*4),J;A	J,J;Al$28,I,I
A	l1+12(FP),N
l	I,N;C	N,G;A$1,I;y	G,I;A	I,(H)(J*1);R	D,D;a1:
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V
a3:A$-3,D
A D,r0+16(FP)
V

TEXT ·Fn31667(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25829408,(I)(N*1);F	136(J),N;A(N)(I*1),N;L	N,N;X	a1;A	N,O;A(I)(O*1),O;Q$4,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a5;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty3(SB),I;f	W,I;P	a4;B(H),G;A	N,J;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
a1:Q$196,J;B D,(c);A J,8a;M ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
Q$160,J;B D,(c);A J,8a;M ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:Q$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
V
a4:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn31742(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),O;A	96(D),W;A	O,S;l	W,O;B	32(D),W;K	O,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
F-32(S),O;A	O,80(D);L	G,G;X	a1
A	G,l1+12(FP)
A	G,J;A$26254212,G;A$26254172,N;R	I,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn15043(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),I;L	D,D;P	a2;B	H,D
A	l1+12(FP),G
B	I,W;a1:A	G,I;A(W)(I*1),I;Q$12,I;j	W,I;C(I),I;B	64(D),N;f	N,I;v	a8;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),J;f	O,J;P	a7;B(H),I;A	G,J;k$-32;M	I;k$32
B	m+0(FP),G
K	40(G),$0;X	a4;T	a3;a2:A	D,N;A(N)(I*1),N;Q$28,N;j	N,I;C(I),I;B	64(H),N;f	N,I;v	a6;B	56(H),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),I;B	Ty2(SB),J;f	O,J;P	a5;B(I),G;A	D,J;B	H,D;B	I,H;k$-32;M	G;k$32
B	m+0(FP),G
K	40(G),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:Q$32,80(G)
A D,r0+16(FP)
V
a5:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn31829(SB),$56-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn32289(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a9;A	D,40a;B	32(H),I;A	D,N;A$25837036,(I)(N*1);F	10(D),N;A	N,44a;Af(N)(I*1),O;AO(O),O;K	O,$-1;P	a0;A$9844351,I;T	a1;a0:B	·_consts+1376(SB),W;F(W)(O*4),O;A	O,O;A(I)(O*1),I;a1:B	H,D;A$8420285,J;A	I,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;A	40a,H;F	12(H),I
B	m+0(FP),N
B	32(N),N;L	D,D;P	a8;A	44a,G;j	N,G;AO(G),G;K	G,$-1;P	a2;A$9844351,G;T	a7;a2:F	4(H),J;A(J)(N*1),J;L	J,J;X	a3;F	52(J),G;A(G)(N*1),G;L	G,G;P	a7;A$9844351,G;T	a7;a3:L	G,G;AC	a4;A$-1,G;T	a6;a4:F	8(H),J;j	N,J;AJ(J),J;L	J,J;AC	a5;A$-1,G;T	a6;a5:B	·_consts+1384(SB),O;F(O)(G*4),G;A	G,G;A(G)(N*1),G;Q	J,G;a6:B	·_consts+1392(SB),J;F(J)(G*4),J;A	J,J;A(J)(N*1),G;a7:A$4,D;T	ab;a8:A	I,G;AK$0,(N)(G*1)
A	l2+16(FP),G
A	G,G;A$1,(N)(G*1);A	H,D
A D,r0+24(FP)
V
a9:R	D,D
A D,r0+24(FP)
V
aa:AG	D;AB	G;Q$2,I;ab:A	G,J;U(N)(J*1),J;A	I,O;AK	J,(N)(O*1);K	D,$1;P	aa;F	18(H),G;AK$0,(N)(G*1);A	H,D
A D,r0+24(FP)
V

TEXT ·Fn31916(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),N;A	N,80(D);F	112(J),N;A(N)(H*1),O;L	O,O;X	a0;Q$68,O;U(H)(O*1),O;U	CL,W;K	O,W;X	a0
B	D,m+0(FP)
A	I,36a;F	76(J),O;u	CL,(H)(O*1);A(N)(H*1),N;Q$68,N;j	H,N;F-4(I),O;Q$-4,I;L	G,G;Aa(N);A$0,(H)(O*1);A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;B	H,D;A	36a,I;a0:A	I,80(D)
V
a1:
V

TEXT ·Fn31917(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),N;A	N,80(D);F	112(J),N;A(N)(H*1),O;L	O,O;X	a0;Q$445,O;U(H)(O*1),O;U	CL,W;K	O,W;X	a0
B	D,m+0(FP)
A	I,36a;F	96(J),O;u	CL,(H)(O*1);A(N)(H*1),N;Q$445,N;j	H,N;F-4(I),O;Q$-4,I;L	G,G;Aa(N);A$0,(H)(O*1);A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;B	H,D;A	36a,I;a0:A	I,80(D)
V
a1:
V

TEXT ·Fn31922(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;l	H,G;K	G,$65536;AC	a0;M Hp1(SB);T	a8;a0:B	32(D),G;F-32(I),H;A	H,80(D);F	112(J),H;A(H)(G*1),G;L	G,G;X	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A$116,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;L	D,D;P	a1;B	G,D;T	a4;a1:A	D,52a;A	D,J;B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn31919(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I;A	52a,J;F	112(J),N;A(N)(I*1),N;L	N,N;P	a5;A	J,N;A(I)(N*1),N;Q$4,N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a7;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),I;f	O,I;P	a6;B(H),G;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	G,D;a4:R	J,J;a5:Q$32,80(D);A	J,D
A D,r0+16(FP)
V
a6:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn31961(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),I;F-16(I),N;A	N,80(D);F	112(J),N;A(H)(N*1),N;L	N,N;X	a1;F	372(N),O;U(H)(O*1),W;L	W,W;P	a0;F	376(N),W;A(H)(W*1),W;K	W,G;X	a1;a0:
B	D,m+0(FP)
A	I,36a;u$0,(H)(O*1);Q$376,N;A	G,(H)(N*1);F-4(I),N;A$0,(H)(N*1);F-4(I),G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn31908(SB)
B	m+0(FP),H
K	40(H),$0;P	a2;B	H,D;A	36a,I;a1:A	I,80(D)
V
a2:
V

TEXT ·Fn31985(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,I;A(I)(H*1),H;L	H,H;AN	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	I,56a;A$4580,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;L	D,D;P	a0;B	32(G),G;B	56a,H;A(H)(G*1),J;L	J,J;AN	a2;A$7,(G)(H*1);R	D,D
A D,r0+16(FP)
V
a0:A	D,52a;A	D,J
A	l1+12(FP),N
R	I,I;B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn31986(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;B	56a,N;A(N)(I*1),N;L	N,N;AW	a3;A	52a,J;A	J,N;A(I)(N*1),N;Q$4,N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a5;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),I;f	O,I;P	a4;B(H),G;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:R	D,D
A D,r0+16(FP)
V
a3:A	52a,D
A D,r0+16(FP)
V
a4:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);AA	D,D

TEXT ·Fn32067(SB),$96-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),J;A	J,72a;F-48(J),H;A	H,80(D);Q$-36,J;A	J,84a;A	N,G;R	N,N;A	N,I;A	I,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn34401(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a0;A	D,80a
A	l0+8(FP),J
Q$4,J;A	D,G;B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn34405(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0;A	80a,J;B D,(c);A J,8a;M ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0;A	84a,J
A	l1+12(FP),G
R	N,N;A	N,I;A	I,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn34401(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a0;A	D,76a
A	l0+8(FP),J
Q$40,J;A	D,G;B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn34405(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0;A	76a,J;B D,(c);A J,8a;M ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:A	72a,D;A	D,80(G)
V

TEXT ·Fn32200(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
K	G,$1977;Ad	a0;F-1977(G),H;A	H,H;B	H,I;n$32,H;A$4162814457,O;Ar	O,I;j	H,I;RCRQ$1,I;AS$38,I;F(I)(I*1),H;B	I,O;y$3,I;F(O)(I*8),I;A	G,O;l	I,G;F-1977(G),I;K	I,$31;BF	SIB;U	SIB,I;AE	I,H;T	a1;a0:F-1976(G),I;AZ	I;A	I,I;B	I,O;n$32,I;A$4162814457,W;Ar	W,O;j	I,O;RCRQ$1,O;AS$38,O;B	O,I;y$3,O;F(I)(O*8),O;F(G)(O*1),O;F-1976(O),O;AZ	O;Q	I,I;K	O,$33;BD	R8B;U	R8B,H;l	I,H;Q$-2,H;A	G,O;a1:
B	D,m+0(FP)
F(H)(O*1),N;F-579(N),N;A$19,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31688(SB)
B	m+0(FP),H
K	40(H),$0;X	a2
V
a2:
V

TEXT ·Fn32219(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
q	AL,(D);F-1601(G),H;K	H,$-302;AH	a0;F	1(N),H;s$31,H;F(N)(H*1),H;F	1(H),H;r$-2,H;A	N,D;l	H,D;Q$30,D;K	N,$11;P	a1;F(G)(G*4),H;F(G)(H*2),J;F(G)(H*2),G;F	14(G),G;C	G,G;B	G,H;At$63,G;A$2290649225,I;Ar	I,H;At$36,H;l	G,H;Al$30,H,G;l	G,J;F	14(J),G;K	G,$11;A$30,G;AR	G,D
A D,r0+24(FP)
V
a0:B	32(D),H;B	·_consts+1400(SB),J;F(J)(G*4),J;A	J,J;A(H)(J*1),H;F-11(N),J;AZ	J;C	J,G;s	G,H;L$1,H;A$29,D;A$30,H;t	H,D;a1:
A D,r0+24(FP)
V

TEXT ·Fn32257(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-32(W),O;A	O,80(D);A	N,O;A(I)(O*1),W;L	W,W;AN	a2;F	4(J),W;A(W)(I*1),W;L	W,W;P	a1;F	8(J),H;A(H)(I*1),H;A	H,(I)(O*1);T	a4;a1:A	W,O;A(I)(O*1),O;Q$16,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a6;B	56(D),O;n$4,I;B(O)(I*1),S;B	8(O)(I*1),H;B	Ty8(SB),J;f	S,J;P	a5
B	D,m+0(FP)
B(H),I;A	W,J;M	I
B	m+0(FP),I
K	40(I),$0;X	a3;R	D,D
A D,r0+24(FP)
V
a2:B	D,I;A	G,D;a3:A	D,G;B	I,D;a4:Q$32,80(D);A	G,D
A D,r0+24(FP)
V
a5:B	S,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn32258(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-32(W),O;A	O,80(D);A	N,O;A(I)(O*1),W;L	W,W;AN	a2;F	4(J),W;A(W)(I*1),W;L	W,W;P	a1;F	8(J),G;A(G)(I*1),G;A	G,(I)(O*1);R	G,G;T	a4;a1:A	W,O;A(I)(O*1),O;Q$20,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a6;B	56(D),O;n$4,I;B(O)(I*1),S;B	8(O)(I*1),H;B	Ty8(SB),J;f	S,J;P	a5
B	D,m+0(FP)
B(H),I;A	W,J;M	I
B	m+0(FP),I
K	40(I),$0;X	a3;R	D,D
A D,r0+24(FP)
V
a2:B	D,I;R	D,D;a3:A	D,G;B	I,D;a4:Q$32,80(D);A	G,D
A D,r0+24(FP)
V
a5:B	S,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn32260(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:F-32(O),I;A	I,80(D);L	J,J;X	a3
B	D,m+0(FP)
A	J,l0+8(FP)
F	140(J),I;A(I)(N*1),I;L	I,I;X	a1;A	I,O;A(O)(N*1),O;Q$4,O;j	O,N;C(N),N;B	64(D),O;f	O,N;v	a6;B	56(D),O;n$4,N;B(O)(N*1),W;B	8(O)(N*1),H;B	Ty3(SB),N;f	W,N;P	a5;B(H),G;A	I,J;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
a1:Q$72,J;B D,(c);A J,8a;M ·gcasmFwdFn34827(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
Q$4,J;B D,(c);A J,8a;M ·gcasmFwdFn34827(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a2:
V
a3:B	D,G;a4:Q$32,80(G)
V
a5:B	W,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn32301(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	4(J),H;A(H)(G*1),H;L	H,H;P	a3;F	10(J),H;j	G,H;AO(H),H;L	H,H;AC	a0;A$-1,H;T	a2;a0:Q$8,J;j	G,J;AJ(J),J;L	J,J;AC	a1;A$-1,H;T	a2;a1:B	·_consts+1384(SB),I;F(I)(H*4),H;A	H,H;A(H)(G*1),H;Q	J,H;a2:B	·_consts+1392(SB),J;F(J)(H*4),H;A	H,H;A(H)(G*1),D
A D,r0+16(FP)
V
a3:Q$52,H;A(H)(G*1),G;L	G,G;A$9844351,D;t	G,D
A D,r0+16(FP)
V

TEXT ·Fn32322(SB),$40-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),W;A	96(D),S;A	W,Y;l	S,W;K	W,$65536;AC	a0;M Hp1(SB);T	a5;a0:B	32(D),W;F-80(Y),S;A	S,80(D);F	116(J),S;A(W)(S*1),Z;K	Z,N;X	a1;F	204(J),Z;A$0,(W)(Z*1);F	192(J),Z;A$0,(W)(Z*1);F	207(J),Z;A$0,(W)(Z*1);F	124(J),Z;w(W)(Z*1),d;A	d,g;r$30,d;L$1,g;A$2,g;t	g,d;AK	d,(W)(Z*1);A	N,(W)(S*1);a1:F-72(Y),N;A	J,S;A(W)(S*1),S;Q$44,S;j	S,W;C(W),W;B	64(D),S;L	I,I;t	I,N;f	S,W;v	a4;B	56(D),S;n$4,W;B(S)(W*1),Z;B	8(S)(W*1),H;B	Ty13(SB),W;f	Z,W;P	a3
B	D,m+0(FP)
A	Y,28a;B(H),W;A	O,I;M	W
B	m+0(FP),O
K	40(O),$0;X	a2
V
a2:A	28a,D;A	D,80(O)
V
a3:B	Z,D;B	W,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:AA	D,D;T	a5

TEXT ·Fn3237(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F-8(J),N;A	N,N;A(N)(I*1),O;L	O,O;X	a1;A	O,W;A(W)(I*1),W;Q$4,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a5;B	56(D),W;n$4,I;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty3(SB),I;f	S,I;P	a4;B	N,40a;B(H),G;A	O,J;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G;B	40a,H;A$0,(G)(H*1)
A	l0+8(FP),J
a1:Q$-16,J;B D,(c);A J,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:Q$32,80(G)
V
a4:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn32423(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(J),I;F	56(J),N;U(H)(N*1),N;l(H)(I*1),G;K	N,$1;P	a2;L	G,G;AC	a0;R	H,H;T	a4;a0:F	12(J),I;A(H)(I*1),I;K	I,G;AN	a1;R	H,H;T	a4;a1:Q$48,J;A(H)(J*1),J;Q	J,G;A	G,G;j	H,G;AO(G),D
A D,r0+16(FP)
V
a2:K	G,$15;v	a3;R	H,H;T	a4;a3:Q$48,J;B(H)(J*1),H;y$2,G;A	G,G;AS	G,H;r$15,H;a4:AO	DL,D
A D,r0+16(FP)
V

TEXT ·Fn3244(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;l	H,G;K	G,$65536;AC	a0;M Hp1(SB);T	a7;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F-32(I),G;A	G,80(D);B D,(c);A J,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
K	J,$16;X	a3;B	32(D),I;F-8(J),N;A(N)(I*1),O;L	O,O;X	a1;A	O,W;A(W)(I*1),W;Q$4,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a6;B	56(D),W;n$4,I;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty3(SB),I;f	S,I;P	a5;A	N,44a;B(H),G;A	O,J;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
A	44a,N;a1:A$0,(I)(N*1);Q$-16,J;B D,(c);A J,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a2:
V
a3:B	D,G;a4:Q$32,80(G)
V
a5:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn32554(SB),$104-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),I;A	I,72a;F-16(I),O;A	O,80(D);F-4(I),O;A$0,(H)(O*1);F-8(I),O;A$25895776,(H)(O*1);A	80(D),G;A	G,68a;F-48(G),O;A	O,64a;A	O,80(D);F	140(J),W;A(W)(H*1),S;F	136(J),Y;Af(Y)(H*1),Z;AJ(Z),Z;A	Z,d;s$5,Z;F-4(I),g;A	g,52a;L	d,d;AR	S,Z;L	Z,Z;P	a0;R	N,N;T	ad;a0:A	W,92a;A	Y,88a;F	132(J),N;A	N,60a;R	S,S;R	Z,Z;R	d,d;R	S,S;A	S,80a;R	S,S;T	a2;a1:A	J,G
A	l0+8(FP),J
A	72a,I;A	60a,N;A	52a,g;A	O,Z;A	Y,d;A	W,80a;A	64a,O;A	92a,W;A	88a,Y;a2:L	S,S;Ad	ac;X	a5;L	Z,Z;P	a3;A(H)(W*1),W;j	H,Y;AJ(Y),Y;A	Y,84a;s$5,Y;A	84a,g;L	g,g;AR	W,Y;K	S,Y;AC	a7;A	52a,g;T	a6;a3:K	Z,$2;P	a6;A(H)(W*1),I;j	H,Y;AJ(Y),Y;A	Y,84a;s$5,Y;A	84a,W;L	W,W;AR	I,Y;K	S,Y;AD	a6;AG	Y;K	S,Y;P	a6;F	148(J),Y;A(H)(Y*1),Y;AF$1,W;AD	a4;F	138(J),Y;a4:F(Y)(S*2),W;A	W,W;w(H)(W*1),W;K	W,$39;P	a6;T	a8;a5:A(H)(W*1),W;j	H,Y;AJ(Y),Y;A	Y,84a;s$5,Y;A	84a,g;L	g,g;AR	W,Y;L	Y,Y;AW	ab;A	52a,g;a6:F-28(G),W;A	80a,Y;A	Y,(H)(W*1);F-20(G),W;F-32(G),Y;A	S,(H)(Y*1);A	d,(H)(W*1);A	O,W;F-24(G),S;A	Z,(H)(S*1);B(H)(Y*1),Y;B	Y,(H)(W*1);B(H)(S*1),W;F-40(G),S;B	W,(H)(S*1);F-16(G),J;A	O,G;A	g,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn32357(SB)
B	m+0(FP),D
B	32(D),H;A	52a,I;A	I,O;A(H)(O*1),O;L	O,O;AN	aa;A	68a,J;F-8(J),O;F-12(J),W;F-16(J),S;F-4(J),Y;A(H)(Y*1),Y;A(H)(O*1),O;A(H)(W*1),W;A(H)(S*1),S;K	Y,$-1;P	a1;T	a9;a7:A	52a,g;R	N,N;T	ad;a8:A	72a,I;R	N,N;T	ad;a9:A	J,G
A	l0+8(FP),J
A	72a,I;A	64a,O;A	52a,g;A$1,N;T	ad;aa:A	68a,G
A	l0+8(FP),J
A	72a,I;A	64a,O;A	52a,g;R	N,N;T	ad;ab:A	52a,g;R	N,N;T	ad;ac:R	N,N;ad:A	G,80(D);L	N,N;P	af;A	O,80(D);F	204(J),W;A(H)(W*1),S;F	200(J),Y;Af(H)(Y*1),Z;AJ(Z),Z;A	Z,d;s$5,Z;L	d,d;AR	S,Z;L	Z,Z;P	ae;R	H,H;T	av;ae:A	W,92a;A	Y,88a;F	196(J),N;A	N,56a;R	S,S;R	Z,Z;R	d,d;R	S,S;A	S,76a;R	S,S;T	ai;af:A$1,G;ag:A	I,80(D);A	G,D
A D,r0+16(FP)
V
ah:A	J,G
A	l0+8(FP),J
A	72a,I;A	56a,N;A	52a,g;A	O,Z;A	Y,d;A	W,76a;A	64a,O;A	92a,W;A	88a,Y;ai:L	S,S;Ad	au;X	an;L	Z,Z;P	aj;A(H)(W*1),J;j	H,Y;AJ(Y),Y;A	Y,84a;s$5,Y;A	84a,W;L	W,W;AR	J,Y;K	S,Y;Ad	ao;T	ap;aj:K	Z,$2;P	ao;A(H)(W*1),W;j	H,Y;AJ(Y),Y;A	Y,84a;s$5,Y;A	84a,g;L	g,g;AR	W,Y;K	S,Y;AI	ak;A	52a,g;T	ao;ak:F-1(Y),W;K	S,W;X	al;A	52a,g;T	ao;al:F	212(J),W;A(H)(W*1),W;AF$1,g;AD	am;F	202(J),W;am:F(W)(S*2),W;A	W,W;w(H)(W*1),W;K	W,$39;X	aq;A	52a,g;T	ao;an:A(H)(W*1),J;j	H,Y;AJ(Y),Y;A	Y,84a;s$5,Y;A	84a,W;L	W,W;AR	J,Y;L	Y,Y;AW	at;ao:F-28(G),W;A	76a,Y;A	Y,(H)(W*1);F-20(G),W;F-32(G),Y;A	S,(H)(Y*1);A	d,(H)(W*1);A	O,W;F-24(G),S;A	Z,(H)(S*1);B(H)(Y*1),Y;B	Y,(H)(W*1);B(H)(S*1),W;F-40(G),S;B	W,(H)(S*1);F-16(G),J;A	O,G;A	g,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn32357(SB)
B	m+0(FP),D
B	32(D),H;A	52a,I;A	I,O;A(H)(O*1),O;L	O,O;AN	as;A	68a,J;F-8(J),O;F-12(J),W;F-16(J),S;F-4(J),Y;A(H)(Y*1),Y;A(H)(O*1),O;A(H)(W*1),W;A(H)(S*1),S;K	Y,$-1;P	ah;T	ar;ap:R	H,H;T	av;aq:R	H,H;T	av;ar:A	J,G;A	72a,I;A$1,H;T	av;as:A	68a,G;A	72a,I;R	H,H;T	av;at:R	H,H;T	av;au:R	H,H;av:A	G,80(D);A	H,G;T	ag

TEXT ·Fn32600(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;B	H,40a;A$25857568,(G)(H*1);Q$652,J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
Q$500,J;B D,(c);A J,8a;M ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
Q$436,J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
Q$284,J;B D,(c);A J,8a;M ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;B	40a,H;A$25857664,(G)(H*1)
A	l0+8(FP),J
Q$136,J;B D,(c);A J,8a;M ·gcasmFwdFn32069(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
Q$4,J;B D,(c);A J,8a;M ·gcasmFwdFn32069(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:
A	l0+8(FP),D
A D,r0+16(FP)
V

TEXT ·Fn32601(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;B	H,40a;A$25857568,(G)(H*1);Q$652,J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
Q$500,J;B D,(c);A J,8a;M ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
Q$436,J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
Q$284,J;B D,(c);A J,8a;M ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;B	40a,H;A$25857664,(G)(H*1)
A	l0+8(FP),J
Q$136,J;B D,(c);A J,8a;M ·gcasmFwdFn32069(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
Q$4,J;B D,(c);A J,8a;M ·gcasmFwdFn32069(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:
V

TEXT ·Fn32668(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A	G,H;r$1536,G;K	G,$1536;P	a0;A$384,H;T	a5;a0:AF$10,H;AD	a1;A$224,H;T	a5;a1:A	H,G;r$768,H;K	H,$768;P	a2;A$368,H;T	a5;a2:AF$9,G;AD	a3;A$376,H;T	a4;a3:A$216,H;a4:AF$8,G;AD	a5;A$208,H;a5:B	32(D),G;F(H)(J*1),I;F(H)(J*1),H;F	4(H),H;A	H,H;A(G)(H*1),D;A	I,H;l(G)(H*1),D
A D,r0+16(FP)
V

TEXT ·Fn3274(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;As	G;s$30,G;r$1,G;l	G,H;y$4,H;F	64(H),J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,44a;B	32(G),H;F	8(D),I;A	I,48a;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);F	16(D),J;A	J,40a;B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),G;A	44a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;X	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AF$1,N;AD	a0;F	216(I),N;A(N)(G*1),N;L	N,N;P	a1;a0:F	32(I),N;T	a2;a1:B	·_consts+40(SB),O;A(O)(G*1),O;Q	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;y$4,J;A	I,I;U(I)(G*1),I;F	48(H),W;Q	N,J;K	I,$1;P	ab;A	O,I;r$3,O;L	O,O;P	a9;T	a5;a3:R	D,D
A D,r0+16(FP)
V
a4:F	36(H),J;L	H,H;A$27981276,I;t	H,I;A	I,H;B$0,(G)(H*1);A$27981956,(G)(J*1);A	48a,H;A$0,(G)(H*1);A	40a,D
A D,r0+16(FP)
V
a5:AG	I;r$268435455,I;K	I,$3;AD	a7;T	a4;a6:Q$64,W;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(W),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	W,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(W),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(W),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(W),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(W),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(W),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(W),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;P	a6;T	a4;a8:AG	O;a9:F	8(N),S;B(S)(G*1),S;F	8(W),Y;B	S,(G)(Y*1);A	N,S;B(S)(G*1),S;A	W,Y;B	S,(G)(Y*1);Q$16,W;Q$16,N;K	O,$1;P	a8;T	a5;aa:Q$16,W;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),S;A	S,S;A(S)(G*1),S;F	8(W),Y;A	Y,Y;A	S,(G)(Y*1);F	4(W),Y;A	Y,Y;A	I,(G)(Y*1);A	W,I;A	O,(G)(I*1);L$65280,S;X	ac;A	O,I;AB(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(W),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;P	aa;T	a4

TEXT ·Fn32749(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	8(J),H;u$0,(G)(H*1);F	4(J),H;A$34,(G)(H*1);A	J,H;F	12(J),I;A	I,(G)(H*1);F	60(J),H;F	84(J),I;u$0,(G)(I*1);F	76(J),I;B$8927,(G)(I*1);F	68(J),N;B$11884901889,O;B	O,(G)(N*1);A	H,H;B$4294967291705032713,N;B	N,(G)(H*1);F	72(J),H;A$3,(G)(H*1);A$0,(G)(I*1);A	J,D
A D,r0+16(FP)
V

TEXT ·Fn32811(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	ab;a0:B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A(N)(I*1),O;Q$28,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	aa;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty2(SB),I;f	W,I;P	a9
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	N,32a;B(H),G;M	G
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),I;B	32a,N;A(N)(I*1),N;Q$32,N;j	N,I;C(I),I;B	64(G),N;f	N,I;v	a8;B	56(G),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty2(SB),J;f	O,J;P	a7;A	D,28a;B(H),I;B	G,D
A	l0+8(FP),J
M	I
B	m+0(FP),G
K	40(G),$0;P	a2;A	28a,I;K	D,I;P	a1;R	D,D;T	a4;a1:B	32(G),N;A	I,I;A(I)(N*1),J;A	J,I;A(I)(N*1),I;Q$16,I;j	N,I;C(I),I;B	64(G),N;f	N,I;v	a6;B	56(G),N;n$4,I;B(I)(N*1),D;B	8(I)(N*1),H;B	Ty0(SB),I;f	D,I;P	a5;B(H),I;B	G,D
A	l1+12(FP),G
M	I
B	m+0(FP),I
K	40(I),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	I,G;a4:Q$32,80(G)
A D,r0+16(FP)
V
a5:B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:AA	D,D;T	ab

TEXT ·Fn32853(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	8(J),H;B$0,(G)(H*1);F	16(J),H;AK$0,(G)(H*1);F	24(J),H;B$0,(G)(H*1);F	32(J),H;B$0,(G)(H*1);F	40(J),H;B$0,(G)(H*1);F	48(J),H;B$0,(G)(H*1);F	56(J),H;AK$0,(G)(H*1);A	J,H;A$25855028,(G)(H*1);F	140(J),H;AK$2,(G)(H*1);F	136(J),H;A$26254004,(G)(H*1);F	76(J),H;AK$2,(G)(H*1);F	72(J),H;A$26254004,(G)(H*1);F	64(J),H;B$0,(G)(H*1);F	4(J),H;u$1,(G)(H*1);Q$72,J;B D,(c);A J,8a;M ·gcasmFwdFn35503(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
Q$136,J;B D,(c);A J,8a;M ·gcasmFwdFn35503(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:B	32(G),G
A	l0+8(FP),D
F	200(D),H;AK$0,(G)(H*1)
A D,r0+16(FP)
V

TEXT ·Fn3286(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;As	G;s$30,G;r$1,G;l	G,H;y$4,H;F	64(H),J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,44a;B	32(G),H;F	8(D),I;A	I,48a;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);F	16(D),J;A	J,40a;B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),G;A	44a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;X	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AF$1,N;AD	a0;F	216(I),N;A(N)(G*1),N;L	N,N;P	a1;a0:F	32(I),N;T	a2;a1:B	·_consts+40(SB),O;A(O)(G*1),O;Q	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;y$4,J;A	I,I;U(I)(G*1),I;F	48(H),W;Q	N,J;K	I,$1;P	ab;A	O,I;r$3,O;L	O,O;P	a9;T	a5;a3:R	D,D
A D,r0+16(FP)
V
a4:F	12(H),J;L	H,H;A$27981276,I;t	H,I;A	I,H;B$0,(G)(H*1);u$0,(G)(J*1);A	48a,H;A$0,(G)(H*1);A	40a,D
A D,r0+16(FP)
V
a5:AG	I;r$268435455,I;K	I,$3;AD	a7;T	a4;a6:Q$64,W;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(W),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	W,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(W),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(W),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(W),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(W),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(W),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(W),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;P	a6;T	a4;a8:AG	O;a9:F	8(N),S;B(S)(G*1),S;F	8(W),Y;B	S,(G)(Y*1);A	N,S;B(S)(G*1),S;A	W,Y;B	S,(G)(Y*1);Q$16,W;Q$16,N;K	O,$1;P	a8;T	a5;aa:Q$16,W;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),S;A	S,S;A(S)(G*1),S;F	8(W),Y;A	Y,Y;A	S,(G)(Y*1);F	4(W),Y;A	Y,Y;A	I,(G)(Y*1);A	W,I;A	O,(G)(I*1);L$65280,S;X	ac;A	O,I;AB(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(W),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;P	aa;T	a4

TEXT ·Fn32961(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	48(J),I;A(I)(H*1),I;L	I,I;AW	a0;A	J,J;A(J)(H*1),J;T	a3;a0:A$5,D;a1:
A D,r0+24(FP)
V
a2:AG	I;Q$12,J;a3:A	J,O;A(O)(H*1),O;K	O,G;P	a4;F	4(J),O;A	O,O;A(O)(H*1),O;K	O,N;X	a5;a4:K	I,$1;P	a2;T	a6;a5:F	8(J),G;A	G,G;A(G)(H*1),D;T	a1;a6:A$5,D;T	a1

TEXT ·Fn33044(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	4(J),I;A	I,60a;A(I)(H*1),O;K	O,$-1;Ad	a0;F	8(J),W;A(H)(W*1),W;K	W,O;AN	a1;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F	1(O),G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn35902(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;X	a2;B	32(H),H;A	60a,D;A(H)(D*1),O
A	l1+12(FP),G
A	l0+8(FP),J
A	D,I;a1:F	16(J),D;A(D)(H*1),D;F(D)(O*4),D;A	D,D;A	G,(H)(D*1);AB(H)(I*1);a2:
V
a3:
V

TEXT ·Fn33058(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	4(J),N;A(N)(I*1),N;L	N,N;X	a1;A	N,O;A(O)(I*1),O;Q$4,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a8;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	a7;B(H),G;A	N,J;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),I
A	l0+8(FP),J
a1:F	20(J),N;A(N)(I*1),N;L	N,N;X	a2;A	N,O;A(I)(O*1),O;Q$4,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a6;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	a5;B(H),G;A	N,J;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a3
A	l0+8(FP),J
a2:Q$24,J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:Q$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
V
a5:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn331(SB),$0-36
E
B m+0(FP),D
B l0+8(FP),J
B l1+16(FP),G
B l2+24(FP),N
q	AL,(D);Af-13(G),H;f	H,$-12;AD	a0;R	G,G;T	a6;a0:An	N,N;AN	a1;R	G,G;T	a6;a1:An$3,J;P	a3;B	J,H;At$63,J;B	D,I;B$-6640827866535438581,D;B	H,O;Ar	H;j	O,H;B	H,W;At$6,H;BA	J,H;Av$100,H,H;f	O,H;X	a2;A$9854240,D;T	a5;a2:At$8,W;BA	J,W;Av$400,W,H;f	O,H;P	a4;A$9854240,D;T	a5;a3:B	D,I;a4:A$9854304,D;a5:B	32(I),H;F(D)(G*4),G;A	G,G;j	H,G;C(G),G;f	N,G;SETLE	CL;U	CL,G;a6:A	G,D
A D,r0+32(FP)
V

TEXT ·Fn33217(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;F	736(J),H;A(H)(G*1),I;Q$732,J;A(J)(G*1),J;F	8(J),N;A(N)(G*1),N;F	4(J),O;j	G,O;AJ(O),O;A	O,W;s$5,O;L	W,W;AR	N,O;K	I,O;X	a5;AI	a0;A$65535,W;T	a3;a0:F	16(J),N;A(N)(G*1),N;AF$1,W;AD	a1;F	6(J),N;a1:F(N)(I*2),J;A	J,J;w(J)(G*1),J;A	J,W;r$63488,J;K	J,$55296;P	a3;AF$10,W;AI	a2;F	1(I),J;K	O,J;X	a3;F(N)(I*2),J;F	2(J),J;A	J,J;w(J)(G*1),J;A	J,N;r$64512,J;K	J,$56320;P	a3;y$10,W;F(N)(W*1),J;F-56613888(J),J;T	a4;a2:L	I,I;AW	a3;F(N)(I*2),J;F-2(J),J;A	J,J;w(J)(G*1),J;A	J,N;r$64512,J;K	J,$55296;P	a3;y$10,N;F(W)(N*1),J;F-56613888(J),J;A	J,W;a3:A	W,J;a4:K	J,$65536;A$2,N;A$1,O;Ak	O,N;Q	N,I;A	I,(G)(H*1);T	a6;a5:A$-1,J;a6:A	J,D
A D,r0+16(FP)
V

TEXT ·Fn33240(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),G;K	I,$-1;X	a0;K	I,$192;P	a3;A$256,D;T	a1;a0:R	D,D;a1:A	J,H;A(G)(H*1),H;L	H,H;AC	a2;A$1,H;T	a4;a2:K	D,H;P	a3;A$1,H;T	a5;a3:A$512,D;R	H,H;a4:A	J,J;A	D,(G)(J*1);a5:A	H,D
A D,r0+24(FP)
V

TEXT ·Fn33374(SB),$48-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	I,I;A(H)(I*1),O;L	O,O;AN	a2;L	N,N;X	a1;K	N,$1;X	a0;A$1,(H)(I*1);T	a2;a0:Q$20,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn34402(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3
V
a1:F	12(G),I;A(H)(I*1),I;F	60(G),N;U(H)(N*1),H;Q$88,I;F	20(G),N;L	H,H;t	N,I;A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn34402(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3
V
a2:B D,(c);M ·gcasmFwdFn34415(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a3
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn34402(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn33392(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	I,S;A(H)(S*1),Y;L	Y,Y;AN	a2;F	4(G),Y;A(Y)(H*1),Y;A	N,Z;A	G,d;A(d)(H*1),G;A(Z)(H*1),Z;L	Y,Y;A$1,d;t	G,d;L	d,d;X	a1;F	4(N),d;A(d)(H*1),O;L	Z,Z;P	a0;L	O,O;P	a1;a0:
B	D,m+0(FP)
A	Y,N;A	I,W;A	Z,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn33393(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;X	a3;R	D,D
A D,r0+24(FP)
V
a1:A$1,(H)(S*1);R	D,D
A D,r0+24(FP)
V
a2:R	D,D;a3:
A D,r0+24(FP)
V

TEXT ·Fn33425(SB),$56-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
C l7+36(FP),Y
B	32(D),Z;K	I,$12;AD	a5;L$3,N;X	a0;B	Z,H;R	Z,Z;T	a3;a0:C	N,d;B	d,g;At$63,d;B	Z,H;A$2748779070,Z;Ar	Z,g;B	g,Z;At$38,g;l	d,g;Al$100,g,g;K	N,g;X	a1;A$12,Z;T	a3;a1:At$40,Z;l	d,Z;Al$400,Z,Z;K	N,Z;X	a2;R	Z,Z;T	a3;a2:A$12,Z;a3:F(Z)(I*1),Z;F	25843488(Z),Z;A	Z,Z;A	J,d;A(H)(d*1),d;Q$20,d;j	H,d;C(d),d;B	64(D),g;j	H,Z;f	g,d;v	a7;B	56(D),g;n$4,d;B(g)(d*1),H;B	8(g)(d*1),d;B	Ty14(SB),g;f	H,g;P	a6
B	D,m+0(FP)
AO(Z),Z;B(d),g;A	Y,0a;A	Z,Y;B	d,H;M	g
B	m+0(FP),Z
K	40(Z),$0;X	a4;R	D,D
A D,r0+40(FP)
V
a4:
A D,r0+40(FP)
V
a5:A	Y,G;A$1,(Z)(G*1);R	D,D
A D,r0+40(FP)
V
a6:B	H,D;B	g,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);AA	D,D

TEXT ·Fn33433(SB),$88-36
E
B m+0(FP),D
C l0+8(FP),J
z l1+16(FP),X0
C l2+24(FP),G
B	32(D),H;A	G,I;A(I)(H*1),H;L	H,H;AW	a0;R	D,D;T	a8;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
z	X0,l1+16(FP)
A	G,l2+24(FP)
B	I,64a;A$256,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a9;L	D,D;X	aa;A	D,J
A	l2+24(FP),N
B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn32111(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a9;A	D,60a;B	32(H),I;B	64a,O;A(O)(I*1),W;L	W,W;AN	a7
z	l1+16(FP),X0
z	·gcf64_43846a3eddf8cd80(SB),X1;Aj	X1,X0;v	a2;F	140(D),W;U(I)(W*1),W;AF$4,W;AD	a1;z	·gcf64_43846a3eddf8cd80(SB),X0;T	a6;a1:A$1,(I)(O*1);T	a7;a2:z	·gcf64_c384763b62073280(SB),X1;Aj	X0,X1;v	a4;F	140(D),W;U(I)(W*1),W;AF$4,W;AD	a3;z	·gcf64_c384763b62073280(SB),X0;T	a6;a3:A$1,(I)(O*1);T	a7;a4:B	H,D;B D,(c);z X0,8a;M ·gcasmFwdFn34592(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;L	D,D;X	a5;B	64a,N;A$1,(H)(N*1);A	60a,D;B	H,I;B	G,H;T	a7;a5:A	60a,J;F	140(J),I;U(I)(H*1),W;A	J,D;B	H,I
z	l1+16(FP),X0
B	G,H;a6:B	I,72a;F	128(D),O;z	X0,(I)(O*1);r$240,W;AE$9,W;F	140(D),O;u	R9B,(I)(O*1);F	4(D),J;B	H,D;R	G,G;A$120,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);A	60a,J;F	124(J),H;B	72a,I;u$2,(I)(H*1);A	J,D
B	m+0(FP),H
a7:A	D,N;A(I)(N*1),O;Q$48,O;j	O,I;C(I),I;B	64(H),O;f	O,I;v	ae;B	56(H),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),I;B	Ty0(SB),J;f	W,J;P	ad;B	N,64a;B(I),N;A	D,J
A	l2+24(FP),G
B	H,D;B	I,H;k$-32;M	N;k$32
B	m+0(FP),I
K	40(I),$0;P	a9;B	32(I),N;B	64a,O;A(O)(N*1),O;Q$4,O;j	O,N;C(N),N;B	64(I),O;f	O,N;v	ac;B	56(I),O;n$4,N;B(N)(O*1),W;B	8(N)(O*1),H;B	Ty3(SB),J;f	W,J;P	ab;A	D,56a;B(H),G;B	I,D;A	60a,J;k$-32;M	G;k$32
B	m+0(FP),G
K	40(G),$0;P	a9;A	56a,D;a8:
A D,r0+32(FP)
V
a9:R	D,D
A D,r0+32(FP)
V
aa:B	32(G),G;B	64a,H;A$7,(G)(H*1);R	D,D
A D,r0+32(FP)
V
ab:B	W,D;B	Ty1(SB),G;M	Tsig(SB);ac:M	Tbnd(SB);ad:B	W,D;B	Ty1(SB),G;M	Tsig(SB);ae:M	Tbnd(SB);AA	D,D

TEXT ·Fn33477(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;F	4(J),N;A	N,60a;A(N)(I*1),O;L	O,O;X	a0;A	O,W;A(W)(I*1),W;Q$4,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a8;B	56(D),W;n$4,I;B(I)(W*1),S;B	8(I)(W*1),H;B	Ty3(SB),I;f	S,I;P	a7;B(H),G;A	O,J;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
A	60a,N;a0:F	8(J),O;A(O)(I*1),O;L	O,O;X	a1;A	O,52a;F	24(O),J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a2;A	52a,J;B D,(c);A J,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
A	60a,N;a1:F	12(J),O;A(O)(I*1),J;L	J,J;X	a4;A	J,W;A(I)(W*1),W;Q$4,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a6;B	56(D),W;n$4,I;B(I)(W*1),S;B	8(I)(W*1),H;B	Ty3(SB),I;f	S,I;P	a5;A	O,56a;B(H),G;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:B	32(G),I;A	60a,N;A	56a,O;a4:A$0,(I)(O*1);B$0,(I)(N*1)
V
a5:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);AA	D,D

TEXT ·Fn33515(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
z l1+16(FP),X0
C l2+24(FP),G
B	32(D),H;A	G,I;A(I)(H*1),O;L	O,O;AN	a7;F	76(J),O;A(O)(H*1),W;L	W,W;X	a9
B	D,m+0(FP)
A	J,l0+8(FP)
z	X0,l1+16(FP)
A	G,l2+24(FP)
B	I,64a;A	O,60a;A	W,56a;z	·gcf64_43846a3eddf8cd80(SB),X1;Aj	X1,X0;v	a1;F	140(W),S;U(H)(S*1),S;AF$4,S;AD	a0;z	·gcf64_43846a3eddf8cd80(SB),X1;T	a5;a0:A$1,(H)(I*1);T	a6;a1:z	·gcf64_c384763b62073280(SB),X1;Aj	X0,X1;v	a3;F	140(W),S;U(H)(S*1),S;AF$4,S;AD	a2;z	·gcf64_c384763b62073280(SB),X1;T	a5;a2:A$1,(H)(I*1);T	a6;a3:B D,(c);z X0,8a;M ·gcasmFwdFn34592(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;L	D,D;X	a4;B	64a,I;A$1,(H)(I*1);B	G,D
A	l2+24(FP),G
A	l0+8(FP),J
A	60a,O
z	l1+16(FP),X0
T	a6;a4:A	56a,J;F	140(J),I;U(I)(H*1),S;B	G,D;A	J,W
z	l1+16(FP),X1
a5:B	H,72a;F	128(W),I;z	X1,(H)(I*1);r$240,S;AE$9,S;F	140(W),I;u	R10B,(H)(I*1);F	4(W),J;R	G,G;A$120,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);A	56a,H;Q$124,H;B	72a,I;u$2,(I)(H*1)
B	m+0(FP),D
A	l2+24(FP),G
A	l0+8(FP),J
B	64a,I;A	60a,O
z	l1+16(FP),X0
B	72a,H;a6:A(H)(I*1),I;L	I,I;AN	a7;F	328(J),I;z	X0,(H)(I*1);F	352(J),I;u$1,(H)(I*1);A(H)(O*1),J;A	G,N;A$1,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn31686(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a8;B	32(H),G
A	l0+8(FP),H
Q$340,H;A	D,(G)(H*1);a7:
V
a8:
V
a9:A$1,(H)(I*1)
V

TEXT ·Fn33527(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a8;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	324(J),N;A	N,52a;A(N)(I*1),J;L	J,J;X	a1;A	J,O;A(O)(I*1),O;Q$4,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a7;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty3(SB),I;f	W,I;P	a6;B(H),G;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a3;a1:A$840,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;L	D,D;P	a2;B	32(G),H;T	a5;a2:A	D,48a;A	D,J;B	G,D
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn33603(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:
V
a4:B	32(H),D;B	H,G;B	D,H;A	48a,D;a5:A	52a,J;A	D,(H)(J*1);Q$32,80(G)
V
a6:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn33622(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,G;A(G)(H*1),H;L	H,H;AW	a0;R	G,G;T	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	G,48a;A$28248920,J;B D,(c);A J,8a;M ·gcasmFwdFn35368(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G
A	l0+8(FP),H
F	836(H),I;A	I,44a;A(I)(G*1),N;L	N,N;P	a4;A$44,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;L	D,D;P	a1;B	32(G),H;B	48a,I;A$7,(H)(I*1);B	G,D;B	H,G;T	a4;a1:
A	l0+8(FP),H
Q$76,H;A	D,J;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn33732(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	32(H),G;A	44a,I;A	D,(G)(I*1);B	H,D;a4:j	·_consts+1408(SB),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn37808(SB)
B	m+0(FP),G
B	32(G),G;A	44a,H;A(G)(H*1),G;a5:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn33656(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	4(J),N;A(N)(I*1),O;K	O,$1;AN	a3
B	D,m+0(FP)
A	J,N;A(N)(I*1),N;L	N,N;X	a1;A	N,O;A(O)(I*1),O;Q$4,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a6;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty3(SB),I;f	W,I;P	a5
A	J,l0+8(FP)
B(H),G;A	N,J;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
a1:B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a2:
V
a3:F-1(O),G;A	G,(I)(N*1);B	D,G;a4:Q$32,80(G)
V
a5:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn33759(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25887664,(I)(N*1);F	76(J),O;A(O)(I*1),O;L	O,O;X	a1;A	O,W;A(W)(I*1),W;Q$4,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a5;B	56(D),W;n$4,I;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty3(SB),I;f	S,I;P	a4;B	N,48a;B(H),G;A	O,J;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
B	48a,N;a1:A$25887556,(I)(N*1);Q$4,J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:Q$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
V
a4:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn33762(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);K	G,J;X	ad;B	32(D),H;A	J,I;A(I)(H*1),I;Q$-4,I;A	I,I;A(I)(H*1),I;Q$4,I;A(I)(H*1),I;A	G,N;A(N)(H*1),N;Q$-4,N;A	N,N;A(N)(H*1),N;Q$4,N;A(N)(H*1),N;K	N,I;X	a0;R	G,G;T	ac;a0:F	76(J),I;A(I)(H*1),I;F	76(G),N;A(N)(H*1),N;K	N,I;P	a1;A$1,I;T	a9;a1:A	I,O;A(O)(H*1),O;Q$-4,O;A	O,O;A(O)(H*1),O;Q$4,O;A(O)(H*1),O;A	N,W;A(W)(H*1),W;Q$-4,W;A	W,W;A(W)(H*1),W;Q$4,W;A(W)(H*1),W;K	W,O;X	a2;R	I,I;T	a9;a2:F	4(I),O;A(O)(H*1),O;F	4(N),W;A(W)(H*1),W;K	W,O;X	a3;R	I,I;T	a9;a3:F	8(I),O;A(H)(O*1),O;F	8(N),W;A(H)(W*1),W;K	W,O;X	a4;R	I,I;T	a9;a4:F	12(I),O;A(H)(O*1),O;F	12(N),W;A(H)(W*1),W;K	W,O;X	a5;R	I,I;T	a9;a5:F	16(I),O;A(H)(O*1),O;F	16(N),W;A(H)(W*1),W;K	W,O;X	a6;R	I,I;T	a9;a6:F	20(I),O;A(H)(O*1),O;F	20(N),W;A(H)(W*1),W;K	W,O;X	a7;R	I,I;T	a9;a7:F	24(I),O;A(H)(O*1),O;F	24(N),W;A(H)(W*1),W;K	W,O;X	a8;R	I,I;T	a9;a8:Q$28,I;A(H)(I*1),I;Q$28,N;A(H)(N*1),N;K	N,I;AY	SIB;U	SIB,I;a9:L	I,I;P	aa;R	G,G;T	ac;aa:F	80(J),I;A(H)(I*1),I;F	80(G),N;A(H)(N*1),N;K	N,I;X	ab;R	G,G;T	ac;ab:Q$84,J;A(H)(J*1),J;Q$84,G;A(H)(G*1),G;K	G,J;AY	CL;U	CL,G;ac:A	G,D
A D,r0+16(FP)
V
ad:A$1,D
A D,r0+16(FP)
V

TEXT ·Fn33779(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;F	80(J),O;A(O)(H*1),O;L	O,O;AN	a0;R	D,D;T	a4;a0:F	84(J),W;A(W)(H*1),W;L	W,W;P	a1;R	D,D;T	a4;a1:F(W)(O*8),O;F-8(O),O;A	O,O;Q$76,J;A(J)(H*1),J;z(H)(O*1),X0;K	J,$2;X	a2;Am	X1,X1;BB	G,X1;Au	X1,X0;a2:L	J,J;P	a3;Am	X1,X1;BB	N,X1;Au	X1,X0;a3:A	I,G;z	X0,(H)(G*1);A$1,D;a4:
A D,r0+24(FP)
V

TEXT ·Fn33785(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25887940,(I)(N*1);F	16(J),N;A(N)(I*1),N;L	N,N;X	a1;A	N,O;A(O)(I*1),O;Q$4,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a8;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	a7;B(H),G;A	N,J;M	G
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
a1:F	20(J),N;A(N)(I*1),N;L	N,N;X	a4;A	N,O;A(I)(O*1),O;Q$4,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a6;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	a5;B(H),G;A	N,J;M	G
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	G,D
A	l0+8(FP),J
a4:Q$32,80(D);A	J,D
A D,r0+16(FP)
V
a5:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn33898(SB),$48-12
E
B m+0(FP),D
B	32(D),G;B	·_consts+1416(SB),H;A(G)(H*1),J;L	J,J;X	a0;B D,(c);A J,8a;M ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G;a0:B	·_consts+1416(SB),H;A$0,(G)(H*1);B	·_consts+1424(SB),H;A(G)(H*1),J;L	J,J;X	a1;B D,(c);A J,8a;M ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),G;a1:B	·_consts+1432(SB),H;A$0,(G)(H*1);B	·_consts+1424(SB),H;A$0,(G)(H*1);B	·_consts+1440(SB),H;A$0,(G)(H*1);A$1,D
A D,r0+8(FP)
V
a2:R	D,D
A D,r0+8(FP)
V

TEXT ·Fn34012(SB),$32-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
B	32(D),S;F	8(J),Y;A$25890616,(S)(Y*1);F	4(J),Y;A$25890584,(S)(Y*1);A	J,Y;A$25890520,(S)(Y*1);F	12(J),Y;A$26254004,(S)(Y*1);F	84(J),Y;B$-1,(S)(Y*1);F	80(J),Y;A	O,(S)(Y*1);F	76(J),O;A	W,(S)(O*1);F	16(J),O;AK$2,(S)(O*1);A	G,O;A(S)(O*1),O;Q$12,O;j	S,O;C(O),O;B	64(D),W;f	W,O;v	a2;B	56(D),W;n$4,O;B(W)(O*1),S;B	8(W)(O*1),H;B	Ty13(SB),O;f	S,O;P	a1
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),O;F	12(J),W;A	G,J;A	N,G;A	I,N;A	W,I;M	O
B	m+0(FP),O
K	40(O),$0;X	a0;R	D,D
A D,r0+32(FP)
V
a0:
A	l0+8(FP),D
A D,r0+32(FP)
V
a1:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a2:M	Tbnd(SB);AA	D,D

TEXT ·Fn3403(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;As	G;s$30,G;r$1,G;l	G,H;y$4,H;F	80(H),J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,48a;B	32(G),H;F	24(D),I;B$0,(H)(I*1);F	16(D),I;B$0,(H)(I*1);F	8(D),I;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn3405(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A	48a,J;Q$32,J;A	J,44a
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),G;A	48a,H;F	56(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;X	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AF$1,N;AD	a0;F	216(I),N;A(N)(G*1),N;L	N,N;P	a1;a0:F	32(I),N;T	a2;a1:B	·_consts+40(SB),O;A(O)(G*1),O;Q	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;y$4,J;A	I,I;U(I)(G*1),I;Q$64,H;Q	N,J;K	I,$1;P	ab;A	O,I;r$3,O;L	O,O;P	a9;T	a5;a3:R	D,D
A D,r0+16(FP)
V
a4:A	44a,D
A D,r0+16(FP)
V
a5:AG	I;r$268435455,I;K	I,$3;AD	a7;T	a4;a6:Q$64,H;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(H),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	H,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(H),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(H),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(H),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(H),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(H),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(H),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;P	a6;T	a4;a8:AG	O;a9:F	8(N),W;B(W)(G*1),W;F	8(H),S;B	W,(G)(S*1);A	N,W;B(W)(G*1),W;A	H,S;B	W,(G)(S*1);Q$16,H;Q$16,N;K	O,$1;P	a8;T	a5;aa:Q$16,H;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),W;A	W,W;A(W)(G*1),W;F	8(H),S;A	S,S;A	W,(G)(S*1);F	4(H),S;A	S,S;A	I,(G)(S*1);A	H,I;A	O,(G)(I*1);L$65280,W;X	ac;A	O,I;AB(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(H),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;P	aa;T	a4

TEXT ·Fn34037(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25890764,(I)(N*1);F-4(J),N;A	N,O;A$25890712,(I)(O*1);F	4(J),O;A(O)(I*1),J;L	J,J;X	a1;A	J,O;A(I)(O*1),O;Q$4,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a5;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty3(SB),I;f	W,I;P	a4;A	N,44a;B(H),G;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a2;A	44a,N;a1:A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:Q$32,80(G)
V
a4:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn3406(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a4
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;F	8(J),H;A	H,36a;A(H)(G*1),I;L	I,I;X	a0;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn32794(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	36a,H
A	l0+8(FP),J
a0:F	12(J),I;A(I)(G*1),N;L	N,N;X	a1;A	I,32a;A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	32a,H;A$0,(G)(H*1);A	36a,H
A	l0+8(FP),J
a1:F	24(J),I;A(I)(G*1),N;L	N,N;X	a2;A	I,32a;A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	32a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	32a,H;A$0,(G)(H*1);A	36a,H
A	l0+8(FP),J
a2:A$0,(G)(H*1);B D,(c);A J,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn34097(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),G;A	G,56a;F-80(G),I;A	I,80(D);F-68(G),I;A	I,76a;A$25891660,(H)(I*1);F-64(G),O;A	O,68a;F-60(G),W;AK$8,(H)(W*1);A	O,S;A$26254004,(H)(S*1);F-68(G),S;A	S,S;A(S)(H*1),S;L	S,S;P	a0;AK$2,(H)(W*1);T	a3;a0:
A	J,l0+8(FP)
A	W,72a;A	S,64a;A	S,J;B D,(c);A J,8a;M ·gcasmFwdFn35766(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	72a,I;w(H)(I*1),N;K	D,$1023;AN	a1;r$31,N;A	D,O;y$5,D;AE	N,D;A	D,N;A	O,D;A	56a,O;T	a2;a1:A	56a,O;F-56(O),W;A	D,(H)(W*1);AE$-32,N;a2:F-48(O),W;A	64a,S;A	S,(H)(W*1);AK	N,(H)(I*1);F-52(O),I;F	1(D),W;A	W,(H)(I*1);B	G,D
A	l0+8(FP),J
A	68a,O;a3:A	O,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn34166(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a4;A	D,60a;B	H,D;A	68a,J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a5;a4:R	D,D
A D,r0+16(FP)
V
a5:B	32(G),H;A	76a,J;A(J)(H*1),J;A	56a,I;F-72(I),N;A	J,(H)(N*1);A	60a,D;A	D,J;A$25891688,(H)(J*1);A	I,80(G)
A D,r0+16(FP)
V

TEXT ·Fn34196(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,48a;Q$-16,H;A	H,80(D);A	N,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn34194(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;X	a0;B	32(H),O
A	l2+16(FP),W
A	W,W;A(O)(W*1),W;L	W,W;AN	a0;A	48a,N;F-4(N),W;A	W,52a;A	D,(O)(W*1);Q$-4,N;B	H,D
A	l1+12(FP),J
A$1,G;A$-1,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn35513(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),D;A	52a,G;A(D)(G*1),G;A	48a,J;F-8(J),I;A	G,(D)(I*1);T	a3;a0:B	H,D
A	l1+12(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn35503(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:B	G,H;A	48a,J;a3:A	J,80(H)
V

TEXT ·Fn3422(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),I;A	G,O;A(O)(I*1),O;Q$8,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a7;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty2(SB),I;f	W,I;P	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B(H),I;A	G,J;k$-24;M	I;k$24
B	m+0(FP),G
K	40(G),$0;P	a4;K	D,$28250344;P	a0;A$27982396,D;T	a2;a0:K	D,$27982512;P	a1;A$27982400,D;T	a2;a1:A$27982392,D;a2:B	32(G),H
A	l2+16(FP),I
L	I,I;X	a3;A	D,I;A(I)(H*1),H;B	G,D
A	l0+8(FP),J
A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11547(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),H;B	D,G;a3:
A	l0+8(FP),I
A	I,I;A(H)(I*1),J;A	J,52a;Q$-40,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:B	32(G),D;A	52a,G;Q$-32,G;A	G,G
A	l1+12(FP),H
A	H,(D)(G*1)
V
a6:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);AA	D,D

TEXT ·Fn3430(SB),$120-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);R	J,J;B D,(c);A J,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G
A	l0+8(FP),H
F	28(H),I;A(G)(I*1),I;L	I,I;X	a0;B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;P	a2
V
a0:Q$16,H;A(H)(G*1),J;A	J,108a;Q$-16,J;B D,(c);A J,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H;A	108a,Z;Q$-8,Z;A	Z,Z;A(Z)(H*1),Z;L	Z,Z;P	a1;R	J,J;A$8641336,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a2
V
a1:Q$48,Z;A(Z)(H*1),J;F	16(J),Z;A(Z)(H*1),G;A$0,56a;R	N,N;A$8529778,I;A$13,O
A	l1+12(FP),W
A	N,S;A	N,Y;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;A Y,36a;A 56a,Z;A Z,40a;M ·gcasmFwdFn13433(SB);C 48a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn34331(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),G;A	I,H;w(G)(H*1),H;K	H,$20;AI	a0;F	4(I),H;U(H)(G*1),H;L	H,H;P	a0;F	5(I),H;U(H)(G*1),H;L	H,H;P	a0;F	8(I),H;U(H)(G*1),H;K	H,$78;P	a0;F	9(I),H;U(H)(G*1),H;K	H,$114;P	a0;F	10(I),H;U(H)(G*1),H;K	H,$109;P	a0;F	11(I),H;U(H)(G*1),H;K	H,$50;P	a0;F	12(I),H;U(H)(G*1),G;K	G,$5;P	a0;A$1,D;T	a1;a0:R	D,D;a1:
A D,r0+24(FP)
V

TEXT ·Fn34420(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;F	4(J),W;U(H)(W*1),W;L	W,W;X	a2;K	W,$1;X	a1;K	W,$2;X	a0;M Hp1(SB);T	a6;a0:F	28(J),W;A(W)(H*1),W;Q$4,W;A(W)(H*1),H;L	H,H;A$9844351,J;t	H,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn35298(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a4
A D,r0+32(FP)
V
a1:F	19(J),H;T	a3;a2:A$9844351,H;a3:A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn35298(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+32(FP)
V
a5:
A D,r0+32(FP)
V
a6:T	a6

TEXT ·Fn34427(SB),$8-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	4(J),H;U(H)(G*1),H;L	H,H;X	a3;K	H,$1;X	a2;K	H,$2;X	a0;M Hp1(SB);T	a5;a0:F	28(J),H;A(H)(G*1),H;F	8(H),J;A(J)(G*1),J;L	J,J;P	a4;Q$4,H;A(H)(G*1),H;L	H,H;P	a1;A$9844351,H;a1:A	H,J;U(J)(G*1),G;K	G,$64;A$9844351,G;AQ	G,H;A	H,D
A D,r0+16(FP)
V
a2:Q$19,J;T	a4;a3:A$9844351,J;a4:A	J,D
A D,r0+16(FP)
V
a5:T	a5

TEXT ·Fn34470(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;A(I)(H*1),J;A	G,I;A(I)(H*1),G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;X	a0;R	H,H;T	a4;a0:
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),I
Q$4,I;A(I)(H*1),J
A	l1+12(FP),I
Q$4,I;A(I)(H*1),G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;X	a1;R	H,H;T	a4;a1:
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),I
F	16(I),N;A(N)(H*1),N
A	l1+12(FP),O
F	16(O),W;A(H)(W*1),W;K	W,N;X	a2;R	H,H;T	a4;a2:L	N,N;AW	a3;A$1,H;T	a4;a3:Q$8,I;A(I)(H*1),J;F	8(O),I;A(I)(H*1),G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;AY	DL;U	DL,H;a4:A	H,D
A D,r0+16(FP)
V

TEXT ·Fn34476(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A$25898480,(G)(H*1);F	72(J),H;A(H)(G*1),H;L	H,H;X	a1;F	8(H),I;U(I)(G*1),I;L	I,I;X	a0;A	H,44a;A	H,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;A	44a,H;a0:A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),G
A	l0+8(FP),J
a1:F	84(J),H;A(H)(G*1),H;L	H,H;X	a3;F	8(H),I;U(G)(I*1),I;L	I,I;X	a2;A	H,40a;A	H,H;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;A	40a,H;a2:A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;P	a4
A	l0+8(FP),J
a3:Q$8,J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a5;a4:R	D,D
A D,r0+16(FP)
V
a5:
A	l0+8(FP),D
A D,r0+16(FP)
V

TEXT ·Fn34534(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(J),I;A(I)(H*1),I;F	4(I),N;w(H)(N*1),N;K	G,N;AC	a0;A$1,G;T	al;a0:K	G,$65535;AH	a2;F	40(I),N;A	G,O;s$8,O;Q(H)(N*1),O;A	O,N;U(N)(H*1),N;L	N,N;P	a1;A$1,G;T	al;a1:A	G,O;s$5,O;r$7,O;AF	O,N;AI	a2;A$1,G;T	al;a2:
B	D,m+0(FP)
A	I,44a;A	G,N;r$-1024,N;K	N,$55296;X	a7;F	32(I),N;A(N)(H*1),J;F	4(J),N;A(H)(N*1),N;K	G,$65535;AH	a3;A	J,O;A	G,W;s$5,G;r$134217726,G;Q(H)(O*1),G;A	G,O;w(O)(H*1),O;A	W,S;r$63,W;Q	W,O;A	S,G;T	a6;a3:K	G,$1114111;AH	a5;F	16(J),O;A(O)(H*1),O;K	O,G;AN	a4;F	12(J),W;A(H)(W*1),O;Q$-2,O;T	a6;a4:
A	G,l1+12(FP)
A	N,52a;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35190(SB);C 16a,D
B	m+0(FP),H
B	32(H),I
A	l1+12(FP),G
A	52a,N;B	I,H;A	D,O
B	m+0(FP),D
A	44a,I;T	a6;a5:F	12(J),W;A(H)(W*1),O;AG	O;a6:F(N)(O*2),N;A	N,N;w(H)(N*1),N;F	22(I),O;w(H)(O*1),O;K	O,N;AH	af;K	N,$64512;AI	a9;s$1,N;U	DIB,G;A	G,H;y$5,G;F(H)(G*8),G;T	ak;a7:F	22(I),N;w(N)(H*1),N;K	N,$1;v	a8;A$1,N;T	af;a8:A$1,N;a9:F	30(I),O;w(O)(H*1),O;K	N,O;AI	aa;R	G,G;T	ak;aa:F	26(I),O;w(H)(O*1),O;K	N,O;AD	af;A	N,O;r$6,N;K	N,$3;AI	aj;F	32(I),N;A(H)(N*1),J;F	4(J),N;F	24(I),W;w(W)(H*1),W;s$3,O;Q	O,G;l	W,G;A(H)(N*1),N;K	G,$65535;AH	ab;A	J,J;A	G,O;s$5,G;r$134217726,G;Q(H)(J*1),G;A	G,G;w(H)(G*1),G;r$63,O;Q	O,G;T	ae;ab:K	G,$1114111;AH	ad;F	16(J),O;A(H)(O*1),O;K	O,G;AN	ac;Q$12,J;A(H)(J*1),G;Q$-2,G;T	ae;ac:A	N,48a;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35190(SB);C 16a,D
B	m+0(FP),H
B	32(H),H;A	44a,I;A	48a,N;A	D,G;T	ae;ad:Q$12,J;A(H)(J*1),G;AG	G;ae:F(N)(G*2),G;A	G,G;w(H)(G*1),N;af:w	N,G;F	10(I),J;w(J)(H*1),J;K	J,G;AI	ag;R	G,G;T	ak;ag:F	12(I),J;w(H)(J*1),J;AE$1,J;K	G,J;P	ah;R	G,G;T	ak;ah:F	36(I),J;F	22(I),O;Q$26,I;w(H)(I*1),I;A(J)(H*1),J;w(H)(O*1),O;K	I,G;AH	ai;l	I,N;Q	O,N;ai:r$65534,N;F(N)(J*1),G;A	G,G;w(H)(G*1),G;A	G,I;s$8,G;AF$7,I;AD	ak;F(N)(J*1),J;F-1(J),J;A	J,J;U(H)(J*1),H;y$8,H;AE	H,G;T	ak;aj:s$1,N;A	N,G;ak:K	G,$2;BD	CL;U	CL,G;al:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn34597(SB),$32-24
E
B m+0(FP),D
z l0+8(FP),X0
B	X0,D;B	D,G;BTRQ$63,D;B$9218868437227405312,H;f	H,D;AD	a0;B$9221120237041090560,D;B	D,X1;T	a6;a0:B	G,D;BTRQ$63,G;B	G,X1;z	·gcf64_7ff0000000000000(SB),X2;Aj	X2,X1;P	a1;JPS	a1;z	·gcf64_7ff0000000000000(SB),X1;T	a6;a1:An	D,D;AC	a4;U	Sse41(SB),D;L	D,D;X	a2;ROUNDSD$2,X0,X1;T	a3;a2:z X0,(c);M ·gcasmMathCeil(SB);z 8a,X0;Ac	X0,X1;a3:Ac	X1,X0
z X0,r0+16(FP)
V
a4:U	Sse41(SB),D;L	D,D;X	a5;ROUNDSD$1,X0,X1;T	a6;a5:z X0,(c);M ·gcasmMathFloor(SB);z 8a,X0;Ac	X0,X1;a6:Ac	X1,X0
z X0,r0+16(FP)
V

TEXT ·Fn34643(SB),$64-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
A	S,H;j	32(D),H;K(H),$0;AN	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	I,l3+20(FP)
C	N,H;A	G,J;B	H,G;B D,(c);A J,8a;B G,16a;M ·gcasmFwdFn35793(SB)
B	m+0(FP),D
K	40(D),$0;P	a3
A	l1+12(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn35795(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,48a;B	G,D
A	l1+12(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn35792(SB);B 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3
A	l3+20(FP),H
K	D,H;AC	a2;B	32(G),I;A	48a,D;T	a1;a0:B	32(G),I;A	52a,D;a1:
A	l0+8(FP),H
Q$4,H;A(I)(H*1),J;A	D,H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35425(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;X	a2;B	H,D
A	l1+12(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn35789(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a3
A	l1+12(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn35795(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,52a;B	G,D
A	l1+12(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn35792(SB);B 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3
A	l3+20(FP),H
K	D,H;Ad	a0;a2:R	D,D
A D,r0+40(FP)
V
a3:R	D,D
A D,r0+40(FP)
V

TEXT ·Fn34668(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A(I)(H*1),O;L	O,O;AN	a5;L	G,G;X	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	I,72a;Q$112,J;A	J,60a;B D,(c);A J,8a;M ·gcasmFwdFn35792(SB);B 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	D,64a;B	G,D;A	60a,J
A	l1+12(FP),G
A	l2+16(FP),N
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn35799(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),H;B	72a,I;A(I)(H*1),H;L	H,H;AW	a0
A	l0+8(FP),J
T	a5;a0:A	60a,J;B	64a,G;B D,(c);A J,8a;B G,16a;M ·gcasmFwdFn35793(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;A	60a,J;B D,(c);A J,8a;M ·gcasmFwdFn35792(SB);B 16a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:B	64a,H;f	D,H;P	a3
A	l0+8(FP),J
T	a5;a3:B	32(G),H
A	l0+8(FP),J
B	72a,I;a4:A$1,(H)(I*1);a5:A	J,D
A D,r0+24(FP)
V

TEXT ·Fn3468(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	80(D),H;F-16(H),I;A	I,80(D);F	120(J),I;A(I)(G*1),G;L	G,G;P	a0
B	D,m+0(FP)
A	H,40a;A	I,44a;A$24,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H;A	40a,J;F-4(J),I;A$21352164,(H)(I*1);F	16(D),N;A$0,(H)(N*1);F	8(D),N;B$0,(H)(N*1);F	4(D),N;A$0,(H)(N*1);A	D,N;A$26224548,(H)(N*1);F-4(J),N;A	N,N;A(N)(H*1),N;F	20(D),O;A	N,(H)(O*1);A	44a,N;A	D,(H)(N*1);A(I)(H*1),I;F-8(J),O;A	I,(H)(O*1);A(N)(H*1),H;B	G,D;A	H,G;A	J,H;a0:A	H,80(D);A	G,D
A D,r0+16(FP)
V
a1:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn34737(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25987336,(I)(N*1);F	4(J),N;A(N)(I*1),N;L	N,N;X	a1;A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn35641(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),I
A	l0+8(FP),J
a1:F	8(J),N;A(N)(I*1),N;L	N,N;X	a2;A	N,O;A(I)(O*1),O;Q$4,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a5;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty3(SB),I;f	W,I;P	a4;B(H),G;A	N,J;k$-16;M	G;k$16
B	m+0(FP),G
K	40(G),$0;P	a3;B	G,D
A	l0+8(FP),J
a2:Q$32,80(D);A	J,D
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V
a4:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn34745(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-16(O),N;A	N,80(D);A	J,N;A(N)(I*1),W;Q$36,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a6;B	56(D),W;n$4,I;B(I)(W*1),S;B	8(I)(W*1),H;B	Ty0(SB),I;f	S,I;P	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,60a;B	N,64a;B(H),I;k$-32;M	I;k$32
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),H;A	60a,G;F-2(G),O;AK$47,(H)(O*1);Q$-2,G
A	l1+12(FP),J
R	N,N;A$1,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn35502(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;B	64a,N;A(N)(I*1),N;Q$20,N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a4;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),J;f	O,J;P	a3;B(H),I
A	l0+8(FP),J
A	l1+12(FP),G
k$-32;M	I;k$32
B	m+0(FP),I
K	40(I),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:A	60a,G;A	G,80(I)
A D,r0+16(FP)
V
a3:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn34761(SB),$56-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	O,O;A(H)(O*1),W;L	W,W;AN	a2;L	G,G;X	a0;F	4(N),W;U(H)(W*1),W;AF$0,W;AD	a1;a0:A$1,(H)(O*1);T	a2;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
A$76,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;L	D,D;P	a3;a2:R	D,D
A D,r0+32(FP)
V
a3:A	D,44a;B	32(G),H;F	4(D),I
A	l1+12(FP),N
A	N,(H)(I*1);A	D,I;A$25987524,(H)(I*1);F	8(D),J;B	G,D
A	l2+16(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a5;a4:R	D,D
A D,r0+32(FP)
V
a5:B	32(H),G;A	44a,D;F	72(D),H
A	l3+20(FP),J
u	BL,(G)(H*1)
A D,r0+32(FP)
V

TEXT ·Fn34764(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;l	H,G;K	G,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F-32(I),G;A	G,80(D);A$28250416,J;B D,(c);A J,8a;M ·gcasmFwdFn35368(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I
A	l0+8(FP),J
A	J,N;A(N)(I*1),O;Q$64,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a8;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),I;f	W,I;P	a7;B	N,40a;B(H),G;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;B	40a,N;A(N)(I*1),O;Q$72,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a6;B	56(D),O;n$4,I;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty3(SB),J;f	W,J;P	a5;B(H),G
A	l0+8(FP),J
k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;j	·_consts+1448(SB),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn37808(SB)
B	m+0(FP),D
B	32(D),G;B	40a,H;A(H)(G*1),H;Q$16,H;j	H,G;C(G),G;B	64(D),H;f	H,G;v	a4;B	56(D),I;n$4,G;B(G)(I*1),N;B	8(G)(I*1),H;B	Ty3(SB),J;f	N,J;P	a3;B(H),G
A	l0+8(FP),J
k$-16;M	G;k$16
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:Q$32,80(G)
V
a3:B	N,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	W,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn34794(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),H;A	96(D),W;A	H,S;l	W,H;K	H,$65536;AC	a0;M Hp1(SB);T	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
A	O,l4+24(FP)
A	S,68a;F-48(S),G;A	G,80(D);F-36(S),J;B D,(c);A J,8a;M ·gcasmFwdFn34399(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;A	D,64a
A	l2+16(FP),J
A	D,H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn34462(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),S
A	l0+8(FP),J
A	J,Y;A(S)(Y*1),Y;Q$84,Y;j	Y,S;C(S),S;B	64(D),Y;f	Y,S;v	a4;B	56(D),Y;n$4,S;B(Y)(S*1),Z;B	8(Y)(S*1),H;B	Ty15(SB),S;f	Z,S;P	a3;B(H),S
A	l3+20(FP),Y
L	Y,Y;AY	R11B;U	R11B,O
A	l1+12(FP),G
A	64a,N;A$-1,I
A	l4+24(FP),W
k$-24;M	S;k$24
B	m+0(FP),S
K	40(S),$0;P	a1;A	D,60a;B	S,D;A	64a,J;B D,(c);A J,8a;M ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+32(FP)
V
a2:A	68a,H;A	H,80(G);A	60a,D
A D,r0+32(FP)
V
a3:B	Z,D;B	S,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:T	a5

TEXT ·Fn34807(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,G;A(H)(G*1),I;L	I,I;AW	a0;R	G,G;T	a4;a0:F	108(J),I;A(I)(H*1),I;Q$72,I;A(I)(H*1),I;F	112(J),N;A(N)(H*1),N;K	N,I;P	a5;F	140(J),G;A(G)(H*1),I;F	120(J),N;A(H)(N*1),O;K	O,I;AN	a1;R	G,G;T	a4;a1:F	1(I),O;A	O,(H)(G*1);L	I,I;AC	a2;R	G,G;T	a4;a2:A(H)(N*1),G;K	G,I;AN	a3;R	G,G;T	a4;a3:F	128(J),G;A(G)(H*1),G;F(G)(I*4),G;A	G,G;A(H)(G*1),G;a4:A	G,D
A D,r0+16(FP)
V
a5:A$25,(H)(G*1);R	D,D
A D,r0+16(FP)
V

TEXT ·Fn34817(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;A	80(D),I;F-32(I),W;A	W,80(D);A	O,S;A(H)(S*1),S;L	S,S;AW	a0;R	G,G;T	a8;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	O,l4+24(FP)
A	I,60a;A	W,68a;F-48(I),S;A	S,80(D);K	I,$32;P	a1;R	H,H;T	a3;a1:F	80(J),S;A(S)(H*1),S;F	76(J),Y;j	H,Y;AJ(Y),N;A	N,Y;s$5,Y;L	N,N;AR	S,Y;L	Y,Y;A$0,S;A	Y,Z;AV	S,Y;l	Y,Z;K	Z,$20;AN	a2;A	Z,64a;F	88(J),I;A(I)(H*1),H;F	78(J),I;L$2,N;t	I,H;F(H)(Y*2),J;A	W,G;A	Z,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn35272(SB)
B	m+0(FP),D
B	32(D),H;A	60a,I;A	68a,W;A	64a,Z;a2:F-36(I),O;A$0,(H)(O*1);Q$-36,I;A	W,J;A$20,G;A	Z,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn35781(SB);C 24a,D
A	l1+12(FP),G
A	60a,I
A	l4+24(FP),O
A	68a,W;A	D,H
B	m+0(FP),D
a3:A	W,80(D);K	H,$19;AW	a4;R	G,G;T	a8;a4:A$12,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a6;L	D,D;P	a5;B	G,D;A	60a,I;R	G,G;T	a8;a5:A	D,J
A	l1+12(FP),N
A	l4+24(FP),I
B	G,D;A	68a,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn34736(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a7;a6:R	D,D
A D,r0+32(FP)
V
a7:A	60a,I;A	D,G;B	H,D;a8:A	I,80(D);A	G,D
A D,r0+32(FP)
V

TEXT ·Fn34819(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);A	J,N;A$25988460,(I)(N*1);F	72(J),N;A(N)(I*1),O;L	O,O;X	a1;A	O,W;A(W)(I*1),W;Q$4,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a5;B	56(D),W;n$4,I;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty3(SB),I;f	S,I;P	a4;A	N,52a;B(H),G;A	O,J;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
A	52a,N;a1:A$0,(I)(N*1);Q$76,J;B D,(c);A J,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn34784(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:Q$32,80(G)
A D,r0+16(FP)
V
a4:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn34822(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A(H)(I*1),I;L	I,I;AN	a3
B	D,m+0(FP)
F	68(J),I;U(H)(I*1),I;AF$0,I;AD	a0;A	G,I;A(H)(I*1),H;F	76(J),G;A	H,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35259(SB)
B	m+0(FP),H
K	40(H),$0;P	a2
V
a0:
A	J,l0+8(FP)
A	N,l2+16(FP)
A	G,G;A(H)(G*1),G;A	G,48a;A$64,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;L	D,D;X	a1;A	D,52a
A	l0+8(FP),H
Q$76,H;A	D,J;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a2;A	52a,D
B	m+0(FP),G
a1:A	48a,J
A	l0+8(FP),N
A	l2+16(FP),I
A	D,H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn35252(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn34825(SB),$32-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a8;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	8(J),N;A(N)(I*1),O;F-1(O),W;A	W,(I)(N*1);K	O,$1;P	a4;F	12(J),N;A(N)(I*1),N;L	N,N;P	a1;A	J,N;a1:A	N,O;A(I)(O*1),O;X	a2;A$12,G;T	a3;a2:A$4,G;a3:Q	G,O;A	O,O;j	O,I;C(I),I;B	64(D),O;f	O,I;v	a7;B	56(D),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty3(SB),J;f	W,J;P	a6
B	D,m+0(FP)
B(H),G;A	N,J;M	G
B	m+0(FP),G
K	40(G),$0;X	a5
V
a4:B	D,G;a5:Q$32,80(G)
V
a6:B	W,D;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:AA	D,D;T	a8

TEXT ·Fn3483(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	N,I;A(I)(H*1),O;L	O,O;AN	a5;L	G,G;X	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	I,72a;F	112(J),G;A	G,60a;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn35792(SB);B 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	D,64a;B	32(G),H;A	60a,I;A(I)(H*1),J;B	G,D
A	l1+12(FP),G
A	l2+16(FP),N
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn35799(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),I;A	60a,N;A	D,(I)(N*1);B	72a,O;A(O)(I*1),I;L	I,I;AW	a0
A	l0+8(FP),J
T	a5;a0:A	D,J;B	64a,G;B	H,D;B D,(c);A J,8a;B G,16a;M ·gcasmFwdFn35793(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	60a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn35792(SB);B 16a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:B	64a,H;f	D,H;P	a3
A	l0+8(FP),J
T	a5;a3:B	32(G),H
A	l0+8(FP),J
B	72a,I;a4:A$1,(H)(I*1);a5:A	J,D
A D,r0+24(FP)
V

TEXT ·Fn34837(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);A$152,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a0;L	D,D;X	a2;A	D,44a;B	32(G),H;F	24(D),I;B$0,(H)(I*1);F	20(D),I;u$0,(H)(I*1);F	12(D),I;B$4294967321,N;B	N,(H)(I*1);F	32(D),I;B$0,(H)(I*1);F	40(D),I;B$0,(H)(I*1);F	48(D),I;B$4785074604081152,N;B	N,(H)(I*1);F	8(D),I;F	52(D),N;A	N,(H)(I*1);F	4(D),I;A$26253776,(H)(I*1);A	D,I;A$26253720,(H)(I*1);B	·_consts+1456(SB),I;A(I)(H*1),H;L	H,H;A$28250520,I;t	H,I;A	D,J;B	G,D;A	I,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35434(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;B	·_consts+1464(SB),I
A	l0+8(FP),N
F(I)(N*4),I;A	I,I;A(I)(H*1),H;L	H,H;A$28250520,G;t	H,G;A	44a,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35434(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A	44a,J;B D,(c);A J,8a;M ·gcasmFwdFn35455(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:A	44a,D;a2:
A D,r0+16(FP)
V

TEXT ·Fn3487(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;As	G;s$30,G;r$1,G;l	G,H;y$4,H;F	64(H),J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,48a;B	32(G),H;F	8(D),I;B$0,(H)(I*1);A	D,I;B$0,(H)(I*1);A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A	48a,J;Q$16,J;A	J,44a
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),G;A	48a,H;F	40(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;X	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AF$1,N;AD	a0;F	216(I),N;A(N)(G*1),N;L	N,N;P	a1;a0:F	32(I),N;T	a2;a1:B	·_consts+40(SB),O;A(O)(G*1),O;Q	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;y$4,J;A	I,I;U(I)(G*1),I;F	48(H),W;Q	N,J;K	I,$1;P	ab;A	O,I;r$3,O;L	O,O;P	a9;T	a5;a3:R	D,D
A D,r0+16(FP)
V
a4:Q$36,H;A$27982516,(G)(H*1);A	44a,D
A D,r0+16(FP)
V
a5:AG	I;r$268435455,I;K	I,$3;AD	a7;T	a4;a6:Q$64,W;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(W),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	W,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(W),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(W),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(W),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(W),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(W),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(W),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;P	a6;T	a4;a8:AG	O;a9:F	8(N),S;B(S)(G*1),S;F	8(W),Y;B	S,(G)(Y*1);A	N,S;B(S)(G*1),S;A	W,Y;B	S,(G)(Y*1);Q$16,W;Q$16,N;K	O,$1;P	a8;T	a5;aa:Q$16,W;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),S;A	S,S;A(S)(G*1),S;F	8(W),Y;A	Y,Y;A	S,(G)(Y*1);F	4(W),Y;A	Y,Y;A	I,(G)(Y*1);A	W,I;A	O,(G)(I*1);L$65280,S;X	ac;A	O,I;AB(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(W),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;P	aa;T	a4

TEXT ·Fn3488(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F-8(J),N;A	N,N;A(N)(I*1),O;L	O,O;X	a1;A	O,W;A(W)(I*1),W;Q$4,W;j	W,I;C(I),I;B	64(D),W;f	W,I;v	a5;B	56(D),W;n$4,I;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty3(SB),I;f	S,I;P	a4;B	N,40a;B(H),G;A	O,J;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
B	40a,N;a1:A$0,(I)(N*1);Q$-16,J;B D,(c);A J,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:Q$32,80(G)
V
a4:B	S,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn34973(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	16(J),I;A$0,(H)(I*1);F	8(J),I;B$0,(H)(I*1);F	4(J),I;A$0,(H)(I*1);A	J,I;A$26224548,(H)(I*1);A	G,G;A(H)(G*1),G;F	20(J),I;A	G,(H)(I*1);A	J,D
A D,r0+16(FP)
V

TEXT ·Fn34999(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);K	J,$28;X	a2;AH	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
R	J,J;B D,(c);A J,8a;M ·gcasmFwdFn35368(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;B	·_consts+1480(SB),H
A	l0+8(FP),I
F(H)(I*4),H;A	H,H
A	l1+12(FP),I
A	I,(G)(H*1);B	·_consts+1488(SB),H;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn37808(SB);a0:
V
a1:
V
a2:B	32(D),D;j	·_consts+1472(SB),D;A	G,(D)
V

TEXT ·Fn35004(SB),$64-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	I,I;A(H)(I*1),O;L	O,O;AN	a2;F	24(J),O;A(O)(H*1),O;Q$12,O;A(O)(H*1),O;F	71(O),W;j	H,W;AO(W),W;K	N,W;AN	a1;Q$70,O;j	H,O;AO(O),O;K	N,O;Ad	a1;L	N,N;X	a0
A	J,l0+8(FP)
A	N,l2+16(FP)
B	H,48a;F	20(J),I;A(I)(H*1),J;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);B	48a,H
A	l0+8(FP),J
A	l2+16(FP),N
a0:F	66(J),D;u$0,(H)(D*1);F	61(J),D;u	DIB,(H)(D*1);T	a2;a1:A$1,(H)(I*1)
V
a2:
V

TEXT ·Fn35063(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),G;A	I,H;w(G)(H*1),H;K	H,$20;AD	a0;R	G,G;T	a7;a0:F	4(I),H;U(H)(G*1),H;L	H,H;X	a1;R	G,G;T	a7;a1:F	5(I),H;U(H)(G*1),H;L	H,H;X	a2;R	G,G;T	a7;a2:F	8(I),H;U(H)(G*1),H;K	H,$67;X	a3;R	G,G;T	a7;a3:F	9(I),H;U(H)(G*1),H;K	H,$118;X	a4;R	G,G;T	a7;a4:F	10(I),H;U(H)(G*1),H;K	H,$65;X	a5;R	G,G;T	a7;a5:F	11(I),H;U(H)(G*1),H;K	H,$108;X	a6;R	G,G;T	a7;a6:F	12(I),H;U(H)(G*1),G;K	G,$3;AY	CL;U	CL,G;a7:A	G,D
A D,r0+24(FP)
V

TEXT ·Fn35230(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a4
B	D,m+0(FP)
B	32(D),G;F	20(J),H;A(G)(H*1),H;L	H,H;X	a0
A	J,l0+8(FP)
A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G
A	l0+8(FP),J
F	16(J),H;B$0,(G)(H*1);F	4(J),H;A$0,(G)(H*1);a0:F	12(J),H;U(G)(H*1),H;L	H,H;P	a1;F	16(J),D;B$0,(G)(D*1);F	8(J),D;B$0,(G)(D*1);A	J,D;B$0,(G)(D*1);F	24(J),D;A$-1,(G)(D*1);T	a4;a1:B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:
V
a4:
V

TEXT ·Fn35233(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	a8;a0:F-32(O),I;A	I,80(D);L	J,J;X	a4
B	D,m+0(FP)
F	8(J),I;A(I)(N*1),O;L	O,O;X	a2;A	J,W;A(W)(N*1),N;L	N,N;X	a1
A	J,l0+8(FP)
A	I,44a;A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),I;A	44a,N;A(N)(I*1),O
A	l0+8(FP),J
a1:B	64(D),I;C	O,N;f	I,N;v	a7;B	56(D),I;n$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),I;f	O,I;P	a6;B(H),G;k$-16;M	G;k$16
B	m+0(FP),G
K	40(G),$0;P	a3;T	a5;a2:B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a3:
V
a4:B	D,G;a5:Q$32,80(G)
V
a6:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn35237(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;B	32(D),O;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:F-32(W),I;A	I,80(D);L	J,J;P	a1;B	D,I;R	D,D;T	a4;a1:A	N,I;A(O)(I*1),W;L	W,W;AN	a3;F	16(J),W;A(O)(W*1),W;L	W,W;P	a2;A$16,(O)(I*1);T	a3;a2:B	64(D),I;C	W,O;f	I,O;v	a6;B	56(D),I;n$4,O;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty8(SB),I;f	W,I;P	a5
B	D,m+0(FP)
B(H),I;M	I
B	m+0(FP),I
K	40(I),$0;X	a4;R	D,D
A D,r0+24(FP)
V
a3:B	D,I;R	D,D;a4:Q$32,80(I)
A D,r0+24(FP)
V
a5:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn35377(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),G;A	I,H;w(G)(H*1),H;K	H,$20;AD	a0;R	G,G;T	a7;a0:F	4(I),H;U(H)(G*1),H;L	H,H;X	a1;R	G,G;T	a7;a1:F	5(I),H;U(H)(G*1),H;L	H,H;X	a2;R	G,G;T	a7;a2:F	8(I),H;U(H)(G*1),H;K	H,$117;X	a3;R	G,G;T	a7;a3:F	9(I),H;U(H)(G*1),H;K	H,$110;X	a4;R	G,G;T	a7;a4:F	10(I),H;U(H)(G*1),H;K	H,$97;X	a5;R	G,G;T	a7;a5:F	11(I),H;U(H)(G*1),H;K	H,$109;X	a6;R	G,G;T	a7;a6:F	12(I),H;U(H)(G*1),G;K	G,$1;AY	CL;U	CL,G;a7:A	G,D
A D,r0+24(FP)
V

TEXT ·Fn35402(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;B$0,(G)(H*1);F	20(J),H;u$0,(G)(H*1);F	12(J),H;B$4294967321,I;B	I,(G)(H*1);F	32(J),H;B$0,(G)(H*1);F	40(J),H;B$0,(G)(H*1);F	48(J),H;B$4785074604081152,I;B	I,(G)(H*1);F	8(J),H;F	52(J),I;A	I,(G)(H*1);F	4(J),H;A$26253776,(G)(H*1);A	J,H;A$26253720,(G)(H*1);A	J,D
A D,r0+16(FP)
V

TEXT ·Fn35412(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A(H)(G*1),H;F	48(J),I;AE(G)(I*1),H;L	H,H;P	a1
B	D,m+0(FP)
A	J,l0+8(FP)
F	8(J),H;A(G)(H*1),H;A$1114112,(G)(H*1);F	16(J),H;A$1,(G)(H*1);F	36(J),H;A(H)(G*1),I;L	I,I;X	a0;A	H,36a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G;A	36a,H;B$0,(G)(H*1)
A	l0+8(FP),J
a0:F	44(J),H;A(H)(G*1),H;L	H,H;X	a1;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn35875(SB)
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),G
A	l0+8(FP),J
a1:F	20(J),D;u$1,(G)(D*1)
V
a2:
V

TEXT ·Fn35413(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	36(J),I;A	I,52a;A(I)(H*1),H;L	H,H;X	a0;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	52a,H;B$0,(G)(H*1)
A	l2+16(FP),N
a0:F(N)(N*1),J;F	2(J),J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H;A	52a,I;A	D,(H)(I*1);L	D,D;X	a2
A	l0+8(FP),O
Q$40,O
A	l2+16(FP),W
A	W,(H)(O*1);L	W,W;AW	a1;F(W)(W*1),N;L	N,N;X	a1;B	H,56a;A	O,48a;A	D,J;B	G,D
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);B	56a,H;A	52a,I;A	48a,O;a1:A(O)(H*1),D;Q	D,D;Q(H)(I*1),D;A	D,D;AK$0,(H)(D*1);a2:
V
a3:
V

TEXT ·Fn35438(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A(H)(G*1),H;F	48(J),I;AE(G)(I*1),H;L	H,H;P	a3
B	D,m+0(FP)
A	J,l0+8(FP)
F	8(J),H;A(G)(H*1),H;A$1114112,(G)(H*1);F	16(J),H;A$1,(G)(H*1);F	36(J),H;A(H)(G*1),I;L	I,I;X	a0;A	H,36a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G;A	36a,H;B$0,(G)(H*1)
A	l0+8(FP),J
a0:F	44(J),H;A(H)(G*1),H;L	H,H;X	a1;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn35875(SB)
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),G
A	l0+8(FP),J
a1:F	20(J),H;u$0,(G)(H*1);T	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:A	J,D
A D,r0+16(FP)
V

TEXT ·Fn35447(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),O;A	O,52a;F-16(O),W;A	W,80(D);F-4(O),W;A$1114112,(H)(W*1);F-12(O),W;F-8(O),S;Q$-12,O;L	G,G;A$0,Y;AV	G,Y;K	Y,$1114111;A$1114111,Z;CMOVLGE	Z,Y;A	Y,(H)(W*1);F	1(Y),W;A	W,(H)(S*1);A	O,G;A$2,N;A	N,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn35442(SB)
B	m+0(FP),H
K	40(H),$0;X	a0
V
a0:A	52a,D;A	D,80(H)
V

TEXT ·Fn35476(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;F	24(J),S;B$0,(H)(S*1);F	20(J),S;u$0,(H)(S*1);F	12(J),S;B$4294967321,Y;B	Y,(H)(S*1);F	32(J),S;B$0,(H)(S*1);F	40(J),S;B$0,(H)(S*1);F	48(J),S;A$0,(H)(S*1);F	8(J),S;F	52(J),Y;A	Y,(H)(S*1);F	4(J),S;A$26253776,(H)(S*1);A	J,S;A$26253720,(H)(S*1);A	O,W;A	I,O;A$1,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn35475(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;X	a0;R	D,D
A D,r0+32(FP)
V
a0:
A D,r0+32(FP)
V

TEXT ·Fn35520(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;l	H,G;K	G,$65536;AC	a0;M Hp1(SB);T	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
F-32(I),G;A	G,80(D);A$64,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;L	D,D;X	a2;A	D,52a;A	D,J;B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;A	52a,J;F	4(J),N;U(I)(N*1),N;AF$0,N;AD	a3;A	J,N;A(I)(N*1),N;Q$4,N;j	N,I;C(I),I;B	64(D),N;f	N,I;v	a5;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty3(SB),I;f	O,I;P	a4;B(H),G;k$-24;M	G;k$24
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:B	G,D;R	J,J;a3:Q$32,80(D);A	J,D
A D,r0+16(FP)
V
a4:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn35590(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),G;A	I,H;w(G)(H*1),H;K	H,$20;AD	a0;R	G,G;T	a7;a0:F	4(I),H;U(H)(G*1),H;L	H,H;X	a1;R	G,G;T	a7;a1:F	5(I),H;U(H)(G*1),H;L	H,H;X	a2;R	G,G;T	a7;a2:F	8(I),H;U(H)(G*1),H;K	H,$76;X	a3;R	G,G;T	a7;a3:F	9(I),H;U(H)(G*1),H;K	H,$97;X	a4;R	G,G;T	a7;a4:F	10(I),H;U(H)(G*1),H;K	H,$121;X	a5;R	G,G;T	a7;a5:F	11(I),H;U(H)(G*1),H;K	H,$111;X	a6;R	G,G;T	a7;a6:F	12(I),H;U(H)(G*1),G;K	G,$1;AY	CL;U	CL,G;a7:A	G,D
A D,r0+24(FP)
V

TEXT ·Fn35600(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	96(D),I;A	H,O;l	I,H;K	H,$65536;AC	a0;M Hp1(SB);T	a7;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	O,52a;B	32(D),H;F-16(O),I;A	I,80(D);F-4(O),I;A	I,48a;A$0,(H)(I*1);F-35(N),J;F-4(O),G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn34339(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),I;A	48a,N;A(I)(N*1),N;L	N,N;AN	a3;A	D,N;A(I)(N*1),N;Q$68,N;j	N,I;C(I),I;B	64(H),N;f	N,I;v	a6;B	56(H),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),I;B	Ty0(SB),J;f	O,J;P	a5;B(I),N;A	D,J
A	l1+12(FP),G
B	H,D;B	I,H;k$-24;M	N;k$24
B	m+0(FP),I
K	40(I),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:L	D,D;Aa	CL;U	CL,G;T	a4;a3:B	H,I;R	G,G;a4:A	52a,H;A	H,80(I);A	G,D
A D,r0+24(FP)
V
a5:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn35647(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;P	a0;A$-1,I;T	a2;a0:B	32(D),H;A	G,G;A(H)(G*1),I;L	I,I;AW	a1;A$-1,I;T	a2;a1:L	J,J;X	a4;Q$88,J;A(H)(J*1),J;A	J,I;r$-268435456,J;K	J,$1879048192;P	a3;y$4,I;Ag$4,I;a2:A	I,D
A D,r0+16(FP)
V
a3:A$17,(H)(G*1);A$-1,D
A D,r0+16(FP)
V
a4:A$1,(H)(G*1);A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn35671(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	80(D),H;A	H,44a;F-16(H),I;A	I,80(D);A	J,N;A(N)(G*1),N;A	N,O;A(O)(G*1),O;F-4(H),W;A	O,(G)(W*1);Q$4,N;F-12(H),W;F-12(H),S;A	S,S;A(N)(G*1),J;A	J,56a;A	O,(G)(W*1);A(S)(G*1),N;L	N,N;P	a0;R	N,N;T	a1;a0:A	I,60a;A	N,52a;A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	52a,J;A	D,G
B	m+0(FP),D
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35783(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	56a,J;A	60a,I;B	H,G;A	D,N
B	m+0(FP),D
A	44a,H;a1:A	I,I;A	J,(G)(I*1);F-8(H),I;A	J,(G)(I*1);L	J,J;P	a2;R	G,G;T	a3;a2:A	N,48a;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	56a,J;A	D,G
B	m+0(FP),D
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn35783(SB);C 16a,D;A	44a,H;A	48a,N;A	D,G
B	m+0(FP),D
a3:A	H,80(D);F(G)(G*8),H;F(G)(H*4),G;F(N)(G*1),D
A D,r0+16(FP)
V

TEXT ·Fn35690(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	4(J),I;A(I)(H*1),J;L	J,J;X	a1;F	104(J),I;F	108(J),O;A(O)(H*1),O;AG	O;A(H)(I*1),I;K	I,O;Ad	a0;R	D,D;R	J,J;T	a3;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
F	112(J),G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn35654(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;B	32(H),G;L	D,D;P	a2;B	G,H
A	l1+12(FP),G
a1:R	D,D;R	J,J;T	a3;a2:A	D,I;A(I)(G*1),J;A	J,60a;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),H
A	l1+12(FP),G
A	D,J;A	60a,D;a3:L	G,G;X	a4;A	G,G;A	J,(H)(G*1);a4:
A D,r0+24(FP)
V
a5:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn35780(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
q	AL,(D);L	I,I;X	a2;L	N,N;Ad	a2;B	32(D),H;A	I,I;A(H)(I*1),O;L	O,O;AN	a2;K	N,G;AC	a0;F(J)(N*2),G;A	G,G;AK$0,(H)(G*1);K	O,$-124;P	a2;R	G,G;T	a1;a0:A$15,G;A$-124,J;AQ	J,G;a1:A	G,(H)(I*1);a2:A	N,D
A D,r0+24(FP)
V

TEXT ·Fn35873(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;F	20(J),O;A	N,(H)(O*1);F	16(J),N;A	G,(H)(N*1);F	12(J),G;A$0,(H)(G*1);F	4(J),N;B$0,(H)(N*1);A	J,N;A$26276404,(H)(N*1);A	I,I;A(H)(I*1),H;L	H,H;AN	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,44a;B	I,48a;A$32,J;B D,(c);A J,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),G;A	44a,H;A	D,(G)(H*1);L	D,D;X	a1
A	l0+8(FP),D
F	8(D),H;A$8,(G)(H*1);A	D,J;a0:A	J,D
A D,r0+24(FP)
V
a1:B	48a,H;A$7,(G)(H*1)
A	l0+8(FP),D
A D,r0+24(FP)
V
a2:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn35901(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	G,G;Ad	a0;B	32(D),D;F	4(J),H;A(H)(D*1),I;AG	I;K	G,I;AC	a1;Q$16,J;A(J)(D*1),J;F(J)(G*4),J;T	a3;a0:
V
a1:A	I,(D)(H*1);T	a0;a2:A	I,J;a3:F	4(J),I;A	I,N;A(D)(N*1),N;A	J,J;A	N,(D)(J*1);AB	G;A(H)(D*1),J;AG	J;K	J,G;AN	a2;A	J,I;T	a1

TEXT ·Fn36113(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a2;B	32(D),H;F	4(J),O;A(O)(H*1),O;A	O,W;w(H)(W*1),W;K	W,$3;P	a1;F	12(O),G;A(G)(H*1),J;K	J,$-1;X	a0;B D,(c);A J,8a;M ·gcasmFwdFn14042(SB);C 16a,D;a0:R	D,D
A D,r0+16(FP)
V
a1:A$9560280,J;A$9130324,G;A$756,N;A$8902922,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;M Hp1(SB);T	a5;a2:A$9260818,J;A$9130324,G;A$755,N;A$8902922,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37790(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;M Hp1(SB);T	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:T	a4;a5:T	a5

TEXT ·Fn36119(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(J),I;A(I)(H*1),I;A	J,J;A(J)(H*1),J;F	4(G),N;A(N)(H*1),N;A	G,G;A(G)(H*1),G;A	I,O;l	J,I;l	G,N;K	N,I;P	a0;K	J,O;AI	a4;T	a2;a0:A$1,D;a1:
A D,r0+16(FP)
V
a2:R	D,D;T	a1;a3:AB	G;a4:A	J,I;U(I)(H*1),I;A	G,N;U(N)(H*1),N;l	N,I;L	I,I;P	a5;AB	J;K	O,J;P	a3;T	a2;a5:A	I,D;T	a1

TEXT ·Fn36124(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;F-32(N),I;A	I,80(D);F-8(N),I;A$0,(H)(I*1);F	84(J),I;A(I)(H*1),I;L	I,I;X	a0
B	D,m+0(FP)
A	N,52a;F-12(N),O;A	G,(H)(O*1);F-20(N),O;A$3322,(H)(O*1);F-16(N),O;A	J,(H)(O*1);F	68(J),O;A(O)(H*1),O;F-4(N),W;A	O,(H)(W*1);Q$-20,N;A	I,J;A$23155,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn36273(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;B	H,D;A	52a,N;a0:A	N,80(D)
V
a1:
V

TEXT ·Fn36225(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	12(J),G;A$0,(D)(G*1);F	32(J),G;A$0,(D)(G*1);F	24(J),G;B$0,(D)(G*1);B	·_consts+1496(SB),G;A(G)(D*1),G;A	J,H;A	G,(D)(H*1);B	·_consts+1504(SB),G;A(G)(D*1),G;F	4(J),H;A	G,(D)(H*1);B	·_consts+1512(SB),G;A(G)(D*1),G;F	8(J),H;A	G,(D)(H*1);B	·_consts+1520(SB),G;A(G)(D*1),G;F	16(J),H;A	G,(D)(H*1);B	·_consts+1528(SB),G;A(G)(D*1),G;F	20(J),H;A	G,(D)(H*1)
V

TEXT ·Fn36233(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;F	12(J),H;Q$8,J;A(J)(G*1),J;A(H)(G*1),H;L	J,J;AN	a0;R	H,H;T	a3;a0:Q$388,H;A(H)(G*1),H;L	H,H;P	a1;R	H,H;T	a3;a1:F	12(H),I;A(I)(G*1),I;K	I,J;AC	a2;R	H,H;T	a3;a2:Q$20,H;Al$92,J,J;Q(G)(H*1),J;F-92(J),H;a3:L	H,H;P	a4;A$-30,H;T	a9;a4:F	4(H),J;A(J)(G*1),J;K	J,$1;X	a5;A$-30,H;T	a9;a5:Q$60,H;A(H)(G*1),H;L	H,H;Ad	a6;A$-230,H;T	a9;a6:F	223(H),J;K	J,$8;AH	a7;B	·_consts+1536(SB),J;Q	H,J;U(G)(J*1),G;T	a8;a7:R	G,G;a8:L	G,G;A$-230,G;t	G,H;a9:A	H,D
A D,r0+16(FP)
V

TEXT ·Fn36268(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;j	·_consts+1544(SB),G;A(G),G;L	G,G;AW	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,56a;A$16,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;L	D,D;X	a2;A	D,60a
B	m+0(FP),G
B	32(G),H;F	8(D),I;A$0,(H)(I*1);A	D,I
A	l0+8(FP),N
A	N,(H)(I*1);F	4(D),I;A	56a,N;A	N,(H)(I*1);A	N,H;AE$4,N;A	H,H;n$2,H;K	N,$65536;AI	a0;B	H,I;AS$32,I;L	I,I;A$-1,I;t	I,H;a0:A	H,52a;B	G,D;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;L	D,D;X	a1;F-4(D),I;A	I,I;U(H)(I*1),I;L$3,I;X	a1;A	52a,N;L	N,N;X	a1;A	D,48a;B	H,64a;A	D,J;B	G,D;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);A	48a,D
B	m+0(FP),G
B	64a,H;a1:A	60a,J;F	12(J),I;A	D,(H)(I*1);L	D,D;P	a3;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB);a2:R	D,D
A D,r0+16(FP)
V
a3:A	J,D
A D,r0+16(FP)
V

TEXT ·Fn36310(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;A	G,W;A(H)(W*1),S;A	S,Y;j	H,Y;AO(Y),Y;L	Y,Y;Ad	a0;AB	S;U(H)(S*1),S;L	S,S;X	a2;a0:
B	D,m+0(FP)
A	I,O;A	N,I;A	G,N;A	J,G;A$27952936,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn36274(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a1
A D,r0+24(FP)
V
a1:R	D,D
A D,r0+24(FP)
V
a2:F	1(I),G;u$0,(H)(G*1);U	R11B,G;B	·_consts+1552(SB),J;Q	J,G;U(H)(G*1),G;A	I,J;u	CL,(H)(J*1);Q$2,(H)(W*1);A$2,D
A D,r0+24(FP)
V

TEXT ·Fn3637(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);AF$7,G;AD	a4
A	N,l2+16(FP)
B	32(D),H;A	J,I;B	I,64a;A(I)(H*1),O;L	O,O;P	a0;A$1,W;T	a1;a0:F	16(O),W;A(W)(H*1),W;AB	W;F	4(J),S;A(H)(S*1),S;K	S,W;AH	a2;a1:
B	D,m+0(FP)
A	W,60a;A	W,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13743(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),H;B	64a,D;A(D)(H*1),O;B	D,I
A	l2+16(FP),N
A	60a,W;a2:F(W)(O*1),D;F	19(D),D;A	D,D;u	DIB,(H)(D*1);A(H)(I*1),D;Q$16,D;A	W,(H)(D*1);T	a4;a3:
V
a4:
V

TEXT ·Fn36444(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;X	a4
B	D,m+0(FP)
K	G,$6;AH	a1;C	G,H;A	G,I;B	H,G;A$1,N;y	G,N;B	32(D),H;L$89,N;P	a0;F	456(J),G;j	H,G;L$6,N;AY(G);a0:F	4(J),G;A	I,(H)(G*1);B D,(c);A J,8a;M ·gcasmFwdFn36481(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2
A D,r0+16(FP)
V
a1:A$38,G;A$9401321,N;A$8527193,I;A$39,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn36456(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:
A D,r0+16(FP)
V
a4:A$38,D
A D,r0+16(FP)
V

TEXT ·Fn36459(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;l	H,G;B	32(D),H;K	G,$65536;AC	a0;M Hp1(SB);T	a7;a0:F-32(I),G;A	G,80(D);L	J,J;X	a4
B	D,m+0(FP)
A	J,l0+8(FP)
F	16(J),G;A(G)(H*1),J;B D,(c);A J,8a;M ·Fn36459(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I
A	l0+8(FP),J
A	J,O;A(O)(I*1),O;L	O,O;X	a3;F	508(O),W;F	496(O),S;j	I,S;C(S),S;B	64(D),Y;A(W)(I*1),N;f	Y,S;v	a6;B	56(D),I;n$4,S;B(I)(S*1),W;B	8(I)(S*1),H;B	Ty5(SB),I;f	W,I;P	a5;B(H),I;A	J,G;A	O,J;k$-16;M	I;k$16
B	m+0(FP),I
K	40(I),$0;X	a2;a1:
V
a2:B	I,D;T	a4;a3:B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
a4:Q$32,80(D)
V
a5:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn36460(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),J;A	J,64a;F-1040(J),H;A	H,68a;F-16(J),O;j	32(D),O;A	H,80(D);A	I,(O);A	H,J;A$1024,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37964(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;B	32(H),W;A	64a,G;F-8(G),S;A	D,(W)(S*1);F-12(G),S;A	68a,Y;A	Y,(W)(S*1);F-4(G),S;A$43,(W)(S*1);F-12(G),W;F-4(G),N;B	H,D
A	l0+8(FP),J
A	W,G
A	l1+12(FP),I
R	O,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn36457(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:A	64a,D;A	D,80(H)
V

TEXT ·Fn36478(SB),$144-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,72a;Q$-16,H;A	H,92a;A	H,80(D);B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn36479(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	ag;A	D,96a;B	32(H),I
A	l0+8(FP),J
F	1(J),O;w(I)(O*1),O;AF$0,O;AI	a0;A	72a,W;T	a3;a0:F	472(J),O;B(O)(I*1),W;An	W,W;P	a1;A	72a,W;T	a3;a1:A	80(H),N;F-16(N),W;A	W,80(H);A	72a,W;K	W,$16;X	a2;A	O,124a;A	N,116a;F-8(N),O;F-8(N),W;A	W,120a;B$0,(I)(W*1);B	H,D;R	J,J;A$1000,G;A	O,N;B D,(c);A J,8a;B G,16a;A N,24a;M ·gcasmFwdFn37745(SB);C 32a,D
B	m+0(FP),H
B	32(H),I;A	120a,O;B(O)(I*1),O;A	92a,W;A	W,S;A	72a,Y;F-8(Y),Z;B	O,d;AS$1,O;B$-8543223759426509416,D;B	H,G;MULQ	O;AS$28,H;Av$1000000000,H,O;BA	O,d;A	d,O;A$2199023256,d;Ar	d,O;AS$41,O;B	H,(I)(S*1);B	O,(I)(Z*1);A	96a,D;B	G,H
A	l0+8(FP),J
A	116a,N;A	124a,O;A	Y,W;a2:A	N,80(H);A	92a,G;A	G,G;B(I)(G*1),G;B(I)(O*1),N;f	N,G;AC	a3;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn36481(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	ag;B	32(D),I;A	96a,D
B	m+0(FP),H
A	l0+8(FP),J
A	72a,W;a3:F	4(J),G;A(G)(I*1),G;K	G,$2;AN	a6;L	G,G;X	a4;AN	a7;T	ac;a4:B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn18126(SB);C 16a,D;AA	D,D;L	D,D;P	a5;A	D,112a;M Hp317(SB);A	112a,D;L	D,D;a5:X	aq;A	D,G;A	96a,D;R	H,H;DIVL	G;A	72a,W;A	H,G
B	m+0(FP),H
T	ah;a6:K	G,$3;X	ae;K	G,$5;AN	a9;a7:F	480(J),G;A(G)(I*1),G;F	464(J),N;A(N)(I*1),N;F(G)(N*8),O;L	N,N;X	a8;B	I,128a;A	G,84a;A	O,80a;T	an;a8:A	O,D;T	ak;a9:K	G,$6;P	ac;L	J,J;P	aa;R	G,G;T	ah;aa:F	488(J),G;A(G)(I*1),G;L	G,G;X	ab;F	4(G),J;A(J)(I*1),J;AG	J;r	D,J;F(G)(J*8),G;F	12(G),G;A	G,G;A(I)(G*1),G;T	ah;ab:Q$36,J;A(J)(I*1),G;AG	G;r	D,G;T	ah;ac:B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn18126(SB);C 16a,D;AA	D,D;L	D,D;P	ad;A	D,100a;M Hp317(SB);A	100a,D;L	D,D;ad:X	aj;A	D,G;A	96a,D;R	H,H;DIVL	G;A	72a,W;A	H,G
B	m+0(FP),H
T	ah;ae:B	H,D;B D,(c);M ·gcasmFwdFn37906(SB);C 8a,D;A	D,108a
B	m+0(FP),D
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn18126(SB);C 16a,D;AA	D,D;L	D,D;P	af;A	D,104a;M Hp317(SB);A	104a,D;L	D,D;af:X	ai;A	D,G;A	108a,D;R	H,H;DIVL	G;A	72a,W;A	H,G
B	m+0(FP),H
T	ah;ag:R	D,D
A D,r0+24(FP)
V
ah:A	W,80(H);A	G,D
A D,r0+24(FP)
V
ai:M	Tdiv(SB);aj:M	Tdiv(SB);ak:K	O,D;X	al;A	O,G;al:A	G,J;A(I)(J*1),G;T	ah;am:A	N,O;an:A	O,76a;A	G,88a;A	O,D;l	G,D;Ag$3,D;A$2,J;A D,(c);A J,4a;M Hp57(SB);C 8a,D;A	88a,G;F(G)(D*8),H;F	4(H),H;A	H,H;B	128a,I;A(I)(H*1),H;F(G)(D*8),N;A	96a,O;K	H,O;AD	ao;F(G)(D*8),G;F	8(G),G;ao:AD	ap;A	76a,N;ap:K	N,G;AH	am;A	80a,D;A	84a,G
B	m+0(FP),H
A	72a,W;A	N,O;T	ak;aq:M	Tdiv(SB);AA	D,D

TEXT ·Fn36581(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);A$12,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,52a;L	D,D;P	a0
B	m+0(FP),H
T	a2;a0:
B	m+0(FP),H
B	32(H),I;F-4(D),O;A	O,O;U(I)(O*1),I;L$3,I;P	a1;L	D,D;T	a2;a1:A	D,J;R	G,G;A$12,N;B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);A	52a,J;L	J,J;A	J,D
B	m+0(FP),H
a2:X	a6
A	l0+8(FP),J
L	J,J;X	a5;A	J,G;r$-1024,G;Q$1024,G;K	J,G;AH	a3;A	G,48a;B	H,D;A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;L	D,D;P	a4;A	52a,D
B	m+0(FP),H
a3:A	D,J;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB);T	a6;a4:
B	m+0(FP),G
B	32(G),G;A	52a,H;F	4(H),J;A	48a,I;A	I,(G)(J*1);A	H,J;A	D,(G)(J*1);F	8(H),J;A	D,(G)(J*1);A	H,D
A D,r0+16(FP)
V
a5:
A D,r0+16(FP)
V
a6:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn36593(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
F	8(J),G;j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
A	l0+8(FP),G
Q$12,G
B	m+0(FP),D
j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
A	l0+8(FP),G
Q$56,G
B	m+0(FP),D
j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
A	l0+8(FP),G
Q$60,G
B	m+0(FP),D
j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
A	l0+8(FP),G
Q$64,G
B	m+0(FP),D
j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
A	l0+8(FP),G
Q$68,G
B	m+0(FP),D
j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
A	l0+8(FP),G
Q$72,G
B	m+0(FP),D
j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
A	l0+8(FP),G
Q$84,G
B	m+0(FP),D
j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
A	l0+8(FP),G
Q$88,G
B	m+0(FP),D
j	32(D),G;A(G),J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
V

TEXT ·Fn36645(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;P	a0;R	G,G;T	a7;a0:L	G,G;AN	a1;R	G,G;T	a7;a1:B	32(D),H;F	260(J),I;A(I)(H*1),I;K	I,$1;X	a2;R	G,G;T	a7;a2:F	320(J),I;A(H)(I*1),I;L	I,I;P	a3;R	G,G;T	a7;a3:A	I,I;A(I)(H*1),I;K	I,$1;v	a4;R	G,G;T	a7;a4:F	840(J),I;A(I)(H*1),I;L	I,I;X	a5;R	G,G;T	a7;a5:F	844(J),I;U(H)(I*1),I;L	I,I;P	a6;F	284(J),N;A	G,(H)(N*1);F	280(J),G;AK$1,(H)(G*1);L	I,I;a6:AY	CL;U	CL,G;a7:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn36676(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;P	a0;A$-1,D;T	aa;a0:B	32(D),H;F	256(J),I;A(I)(H*1),I;K	I,$1;P	a1;A$-1,D;T	aa;a1:F	275(J),I;U(H)(I*1),N;L	G,G;Aa	CL;U	CL,O;K	N,O;X	a9
B	D,m+0(FP)
u	CL,43a;A	I,44a;F	320(J),N;A(N)(H*1),N;L	N,N;P	a6;K	J,$-884;X	a5;F	884(J),N;A	N,N;A(H)(N*1),O;K	O,$26626304;X	a2;F	888(J),N;A$0,(H)(N*1);A	O,N;u$0,(H)(N*1);T	a5;a2:
A	J,l0+8(FP)
B	N,48a;A$256,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;B	48a,I;A	D,(H)(I*1);L	D,D;P	a3;A$26626304,(H)(I*1);R	D,D;T	a4;a3:A	D,I;u$0,(H)(I*1);A$256,D;a4:
A	l0+8(FP),J
F	888(J),I;A$0,(H)(I*1);F	892(J),I;A	D,(H)(I*1);B	G,D;U	43a,G;A	44a,I;a5:F	896(J),N;A$0,(H)(N*1);a6:B D,(c);A J,8a;M ·gcasmFwdFn36714(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a8;L	D,D;X	a7;A$-1,D;T	aa;a7:B	32(G),G;A	44a,H;U	43a,J;u	BL,(G)(H*1);T	a9;a8:R	D,D
A D,r0+16(FP)
V
a9:R	D,D;aa:
A D,r0+16(FP)
V

TEXT ·Fn36679(SB),$104-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
B	32(D),H;L	J,J;P	a1;A	G,G;u$0,(H)(G*1);L	O,O;P	a0;R	D,D;T	a7;a0:A	O,G;A$1,(H)(G*1);R	D,D
A D,r0+32(FP)
V
a1:
B	D,m+0(FP)
F	320(J),Y;A(H)(Y*1),Y;L	Y,Y;P	a6;K	J,$-884;X	a5;F	884(J),Y;A	Y,Y;A(Y)(H*1),Z;K	Z,$26626304;X	a2;F	888(J),Y;A$0,(H)(Y*1);A	Z,Y;u$0,(H)(Y*1);T	a5;a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
A	O,l4+24(FP)
B	Y,88a;A$256,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;B	88a,I;A	D,(H)(I*1);L	D,D;P	a3;A$26626304,(H)(I*1);R	D,D;T	a4;a3:A	D,Y;u$0,(H)(Y*1);A$256,D;a4:
A	l0+8(FP),J
F	888(J),Y;A$0,(H)(Y*1);F	892(J),Y;A	D,(H)(Y*1);B	G,D
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),N
A	l4+24(FP),O
a5:F	896(J),Y;A$0,(H)(Y*1);a6:F	744(J),Y;A(Y)(H*1),W;F	748(J),Y;U(H)(Y*1),S;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;M ·gcasmFwdFn36680(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;P	a8;a7:
A D,r0+32(FP)
V
a8:R	D,D
A D,r0+32(FP)
V

TEXT ·Fn36713(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;F-16(I),O;A	O,80(D);F	892(J),O;A(H)(O*1),O;L	O,O;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,64a;B	·_consts+664(SB),O;F	884(J),W;A	W,68a;A(H)(O*1),O;A	O,60a;T	a2;a0:A	I,80(D)
V
a1:B	32(H),S;B	H,D
A	l1+12(FP),G
A	64a,I
A	l2+16(FP),N
A	60a,O;A	68a,W;B	S,H;a2:B	·_consts+664(SB),S;A	O,(H)(S*1);Q$-4,I;A	N,(H)(I*1);A	W,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn36744(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;X	a1;B	H,D;A	68a,J;A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn36743(SB);C 16a,D;L	D,D;X	a3
B	m+0(FP),D
B	32(D),G;A	68a,H;A	H,H;A(H)(G*1),J
A	l0+8(FP),I
Q$888,I;Q(G)(I*1),J;A	J,J;u$10,(G)(J*1);A(I)(G*1),J;F	1(J),N;A	N,(G)(I*1);A(H)(G*1),H;F(H)(J*1),H;F	1(H),H;A	H,H;u$0,(G)(H*1);T	a4;a3:
B	m+0(FP),D
a4:A	64a,I;T	a0;a5:
V

TEXT ·Fn36718(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;F-16(H),I;B	32(D),O;A	I,80(D);L	J,J;X	a3;F	8(J),I;A(O)(I*1),I;L	I,I;X	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,60a;B	·_consts+664(SB),I;A(O)(I*1),I;A	I,56a;T	a1;a0:B	32(H),O;B	H,D
A	l1+12(FP),G
A	60a,H
A	l0+8(FP),J
A	56a,I
A	l2+16(FP),N
a1:B	·_consts+664(SB),W;A	I,(O)(W*1);Q$-4,H;A	N,(O)(H*1);B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn36744(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a4;L	D,D;X	a0;B	H,D
A	l0+8(FP),J
A$1,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn36743(SB);C 16a,D;L	D,D;X	a2
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),H
A	H,J;A(J)(G*1),I;Q$4,H;Q(G)(H*1),I;A	I,I;u$10,(G)(I*1);A(H)(G*1),I;F	1(I),N;A	N,(G)(H*1);A(J)(G*1),H;F(H)(I*1),H;F	1(H),H;A	H,H;u$0,(G)(H*1);A	60a,H;T	a3;a2:
B	m+0(FP),D
A	60a,H;a3:A	H,80(D)
V
a4:
V

TEXT ·Fn36738(SB),$56-12
E
B m+0(FP),D
q	AL,(D);A$12,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;L	D,D;X	a2;A	D,44a
B	m+0(FP),D
A$256,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;A	44a,H;A	H,I;A	D,(G)(I*1);L	D,D;P	a0;A$26626304,(G)(I*1);R	D,D;T	a1;a0:A	D,J;u$0,(G)(J*1);A$256,D;a1:F	4(H),J;A$0,(G)(J*1);F	8(H),J;A	D,(G)(J*1);A	H,D;a2:
A D,r0+8(FP)
V

TEXT ·Fn36745(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;F-16(H),I;B	32(D),O;A	I,80(D);L	J,J;X	a2;F	8(J),I;A(O)(I*1),I;L	I,I;X	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,60a;B	·_consts+664(SB),I;A(O)(I*1),I;A	I,56a;T	a1;a0:B	32(H),O;B	H,D
A	l1+12(FP),G
A	60a,H
A	l0+8(FP),J
A	56a,I
A	l2+16(FP),N
a1:B	·_consts+664(SB),W;A	I,(O)(W*1);Q$-4,H;A	N,(O)(H*1);B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn36744(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;X	a0;B	H,D;A	60a,H;a2:A	H,80(D)
V
a3:
V

TEXT ·Fn36763(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
F	16(J),H;j	32(D),H;K(H),$1;P	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	G,J;A$8530283,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a0
B	m+0(FP),G
B	32(G),G;A$8530283,D;A$28,H;T	a2;a0:
B	m+0(FP),D
A	l1+12(FP),J
A$8925368,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a1
B	m+0(FP),H
B	32(H),G;A$8925368,D;A$32,H;T	a2;a1:
B	m+0(FP),D
A	l1+12(FP),J
A$8729665,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a3
B	m+0(FP),H
B	32(H),G;A$8729665,D;A$36,H;a2:
A	l0+8(FP),J
F	20(J),I;A	D,(G)(I*1);F	24(J),I;Q	J,H;A	H,(G)(I*1);a3:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn36769(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a5;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	856(J),N;A(N)(I*1),N;Q$8,N;A	N,44a;A(N)(I*1),G;F	12(G),O;A(O)(I*1),O;L	O,O;X	a2;B	64(D),I;C	O,O;f	I,O;v	a4;B	56(D),I;n$4,O;B(I)(O*1),W;B	8(I)(O*1),H;B	Ty6(SB),I;f	W,I;P	a3
A	J,l0+8(FP)
A	G,40a;B(H),I;k$-16;M	I;k$16
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;A	40a,G
A	l0+8(FP),J
T	a2;a1:
V
a2:F	672(J),H;A$-1,(I)(H*1);A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),H;A	44a,I;A$0,(H)(I*1);Q$32,80(G)
V
a3:B	W,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:T	a5

TEXT ·Fn36790(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),W;F-16(W),S;A	S,80(D);F-4(W),S;A	J,(H)(S*1);B	·_consts+1560(SB),S;A(S)(H*1),S;K	S,J;v	a0;R	G,G;T	a2;a0:B	·_consts+1568(SB),S;A(S)(H*1),H;K	H,J;AD	a1;R	G,G;T	a2;a1:
B	D,m+0(FP)
A	W,76a;F-4(W),J;A$26630096,G;A$34,N;A$8,I;A$23388,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn37970(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a3;L	D,D;Aa	CL;U	CL,G;B	H,D;A	76a,W;a2:A	W,80(D);A	G,D
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn36826(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
A	J,G;j	32(D),G;U(G),G;F	127(G),H;U	DL,H;K	H,$13;AD	a0;A$1,G;T	a3;a0:A	G,H;r$254,G;K	G,$154;P	a1;A$1,G;T	a3;a1:Q$112,H;U	DL,H;K	H,$10;AD	a2;A$2,G;T	a3;a2:K	G,$156;A$1,G;A$2,H;AQ	H,G;a3:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn36834(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;j	H,I;AO(I),I;L	I,I;A$1,N;A$2,O;AR	O,N;K	G,N;AC	a0;A$-1,G;T	a3;a0:K	I,$-115;P	a1;F	1(J),G;U(H)(G*1),G;K	G,$32;P	a2;A$-1,G;T	a3;a1:L	I,I;Ad	a2;A$1,G;T	a3;a2:F	1(J),G;U(H)(G*1),G;L	G,G;A$-1,G;t	N,G;a3:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn36890(SB),$104-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
C l3+24(FP),I
C l4+28(FP),O
C l5+32(FP),W
A	80(D),H;F-32(H),S;A	S,80(D);A$4294967280,Y;f	N,Y;AD	a1
A	J,l0+8(FP)
A	G,l1+12(FP)
B	N,l2+16(FP)
A	I,l3+24(FP)
A	H,88a;A	S,92a;A	S,J;A	O,G;A	W,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn36889(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;X	a0;A$-1,D;T	a6;a0:
A	l0+8(FP),J
F	16(J),S;B	H,D;A	J,G
A	l1+12(FP),N
B	l2+16(FP),I
A	l3+24(FP),O
A	92a,W;A	S,J;B D,(c);A J,8a;A G,12a;A N,16a;B I,24a;A O,32a;A W,36a;M ·gcasmFwdFn36998(SB);C 40a,D
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),G;A	80(H),J;Q$-4,J;A	92a,I;A	I,(G)(J*1);R	I,I;T	a5;a1:B D,(c);M ·gcasmFwdFn37036(SB)
B	m+0(FP),G
K	40(G),$0;P	a2;M Hp1(SB);T	a3;a2:R	D,D
A D,r0+40(FP)
V
a3:T	a3;a4:Q$4,I;a5:A(J)(G*1),N;Q	I,N;A	N,N;u$0,(G)(N*1);A(J)(G*1),N;F(N)(I*1),N;F	1(N),N;A	N,N;u$0,(G)(N*1);A(J)(G*1),N;F(N)(I*1),N;F	2(N),N;A	N,N;u$0,(G)(N*1);A(J)(G*1),N;F(N)(I*1),N;F	3(N),N;A	N,N;u$0,(G)(N*1);K	I,$28;P	a4;a6:A	88a,G;A	G,80(H)
A D,r0+40(FP)
V

TEXT ·Fn37027(SB),$40-8
E
B m+0(FP),D
A	80(D),G;A	96(D),H;A	G,J;l	H,G;K	G,$65536;AC	a0;M Hp1(SB);T	a6;a0:B	32(D),G;F-32(J),H;A	H,80(D);j	·_consts+1576(SB),G;K(G),$0;P	a3
B	D,m+0(FP)
A$27962444,(G);B D,(c);M ·Fn37027(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;B	·_consts+1576(SB),N;A(N)(I*1),N;Q$8,N;A	N,N;A(N)(I*1),I;L	I,I;X	a3;B	64(D),N;C	I,I;f	N,I;v	a5;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty7(SB),J;f	O,J;P	a4;B(H),G;k$-8;M	G;k$8
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:B	G,D;a3:Q$32,80(D)
V
a4:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn37111(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	4(J),I;A(I)(H*1),I;K	I,$13;v	a0;R	G,G;T	a4;a0:C	I,G;A$1,N;y	G,N;L$410,N;P	a3;L$8704,N;P	a2;K	I,$2;X	a1;R	G,G;T	a4;a1:F	40(J),G;A(G)(H*1),D;s$27,D
A D,r0+16(FP)
V
a2:F	92(J),G;A(G)(H*1),D;Ag$27,D
A D,r0+16(FP)
V
a3:F	58(J),G;w(H)(G*1),G;s$12,G;a4:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn37116(SB),$56-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;X	a1;B	32(D),H;F	208(J),I;A(I)(H*1),I;Q$220,I;A(I)(H*1),I;L	I,I;X	a0;F	196(I),O;A	N,(H)(O*1);F	184(J),N;A(N)(H*1),N;F	192(I),O;A	N,(H)(O*1);A	I,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn16239(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3
A D,r0+24(FP)
V
a0:R	D,D
A D,r0+24(FP)
V
a1:
A	G,l1+12(FP)
A	N,l2+16(FP)
R	J,J;B D,(c);A J,8a;M ·Fn16179(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;L	D,D;P	a2;R	D,D;T	a5;a2:A	D,44a;B	32(G),H;F	196(D),I
A	l2+16(FP),N
A	N,(H)(I*1);A	D,J;B	G,D
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn16239(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;A	D,40a;B	H,D;A	44a,J;B D,(c);A J,8a;M ·gcasmFwdFn16180(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:R	D,D
A D,r0+24(FP)
V
a4:A	40a,D;a5:
A D,r0+24(FP)
V

TEXT ·Fn37117(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;X	a1;B	32(D),H;F	208(J),I;A(I)(H*1),I;Q$220,I;A(I)(H*1),I;L	I,I;X	a0;F	196(I),N;A$0,(H)(N*1);F	184(J),N;A(N)(H*1),N;F	192(I),O;A	N,(H)(O*1);A	I,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn16239(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3
A D,r0+16(FP)
V
a0:R	D,D
A D,r0+16(FP)
V
a1:
A	G,l1+12(FP)
R	J,J;B D,(c);A J,8a;M ·Fn16179(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;L	D,D;P	a2;R	D,D;T	a5;a2:A	D,44a;B	32(G),H;F	196(D),I;A$0,(H)(I*1);A	D,J;B	G,D
A	l1+12(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn16239(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a3;A	D,40a;B	H,D;A	44a,J;B D,(c);A J,8a;M ·gcasmFwdFn16180(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:A	40a,D;a5:
A D,r0+16(FP)
V

TEXT ·Fn37164(SB),$72-24
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
q	AL,(D);L	J,J;X	a2;L	G,G;X	a2;L	N,N;X	a2;L	I,I;X	a2
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
B	32(D),H;F	88(J),O;A(O)(H*1),O;L	O,O;X	a0
A	J,l0+8(FP)
A	O,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn16167(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),I
A	l2+16(FP),N
a0:F	44(J),O;A(O)(H*1),H;L	H,H;P	a1;A	O,60a;A$10,J;B D,(c);A J,8a;M ·gcasmFwdFn15163(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H;A	60a,O;A	D,(H)(O*1);L	D,D;X	a2
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),N
A	D,H
B	m+0(FP),D
a1:A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn15173(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;a2:
V
a3:
V

TEXT ·Fn37169(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;B	32(D),O;K	I,$65536;AC	a0;M Hp1(SB);T	aa;a0:F-32(W),I;A	I,80(D);L	J,J;P	a1;B	D,I;T	a6;a1:L	G,G;P	a2;B	D,I;T	a6;a2:L	N,N;P	a3;B	D,I;T	a6;a3:A	J,I;A(I)(O*1),I;L	I,I;P	a4;B	D,I;T	a6;a4:Q$4,I;A(I)(O*1),I;L	I,I;P	a5;B	D,I;T	a6;a5:F	4(J),W;B	64(D),S;C	I,I;A(W)(O*1),O;f	S,I;v	a9;B	56(D),W;n$4,I;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty5(SB),J;f	S,J;P	a8
B	D,m+0(FP)
B(H),I;A	G,J;A	N,G;A	O,N;M	I
B	m+0(FP),I
K	40(I),$0;P	a7;a6:Q$32,80(I)
V
a7:
V
a8:B	S,D;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:AA	D,D;T	aa

TEXT ·Fn37171(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),I;A	96(D),O;A	I,W;l	O,I;B	32(D),O;K	I,$65536;AC	a0;M Hp1(SB);T	aa;a0:F-32(W),I;A	I,80(D);L	J,J;P	a1;B	D,I;T	a6;a1:L	G,G;P	a2;B	D,I;T	a6;a2:L	N,N;P	a3;B	D,I;T	a6;a3:A	J,I;A(I)(O*1),I;L	I,I;P	a4;B	D,I;T	a6;a4:Q$12,I;A(I)(O*1),I;L	I,I;P	a5;B	D,I;T	a6;a5:F	4(J),W;B	64(D),S;C	I,I;A(W)(O*1),O;f	S,I;v	a9;B	56(D),W;n$4,I;B(W)(I*1),S;B	8(W)(I*1),H;B	Ty5(SB),J;f	S,J;P	a8
B	D,m+0(FP)
B(H),I;A	G,J;A	N,G;A	O,N;M	I
B	m+0(FP),I
K	40(I),$0;P	a7;a6:Q$32,80(I)
V
a7:
V
a8:B	S,D;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:AA	D,D;T	aa

TEXT ·Fn37175(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;X	a2;L	G,G;X	a2;L	N,N;X	a2
B	D,m+0(FP)
B	32(D),H;B	·_consts+1584(SB),W;A(H)(W*1),W;L	W,W;P	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A$10,J;B D,(c);A J,8a;M ·gcasmFwdFn15163(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H;B	·_consts+1584(SB),W;A	D,(H)(W*1);L	D,D;X	a2;B	G,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),N
a0:j	·_consts+1584(SB),H;A(H),H;A	N,I;R	O,O;A	G,N;A	J,G;A	H,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn15176(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;X	a2;a1:
V
a2:
V

TEXT ·Fn37187(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a1;B	32(D),G;A	J,H;A(H)(G*1),H;L	H,H;X	a0;F	20(H),J;A(J)(G*1),J;L	J,J;X	a5;T	a3;a0:R	D,D;T	a2;a1:R	D,D;a2:
A D,r0+16(FP)
V
a3:A$1,D;T	a2;a4:A	J,H;a5:F	8(H),J;A(J)(G*1),J;L	J,J;P	a7;a6:F	4(H),J;A(J)(G*1),J;L	J,J;P	a7;A	H,H;A(H)(G*1),H;L	H,H;P	a6;T	a8;a7:F	20(J),H;A(H)(G*1),H;L	H,H;X	a4;T	a3;a8:R	D,D;T	a2

TEXT ·Fn37194(SB),$80-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
q	AL,(D);B D,(c);M ·gcasmFwdFn15305(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a6;L	D,D;X	a8;A	D,64a;B	32(G),H
A	l1+12(FP),O
L	O,O;X	a1;F	296(D),W;A(W)(H*1),J;L	J,J;X	a0;A	W,68a;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn15097(SB)
B	m+0(FP),D
K	40(D),$0;P	a6;B	32(D),H;A	64a,D
B	m+0(FP),G
A	l1+12(FP),O
A	68a,W;a0:A	O,(H)(W*1);A	O,O;AB(H)(O*1);a1:F	32(D),O;A(H)(O*1),O;L	O,O;P	a2;F	288(D),O
A	l2+16(FP),W
A	W,S;r$1,W;A	W,(H)(O*1);A	S,O;s$1,S;F	16(D),W;A	S,Y;r$1,S;A	S,(H)(W*1);F	268(D),W;A	O,S;s$7,O;r$1,O;A	O,(H)(W*1);F	104(D),O;A	S,W;s$4,S;r$1,S;A	S,(H)(O*1);F	360(D),O;A(H)(O*1),S;r$8087648,S;A	W,Z;r$133921791,W;AE	S,W;A	W,(H)(O*1);F	276(D),O;r$6,Y;A	Z,W;s$24,Z;r$8,Z;AE	Y,Z;A	Z,(H)(O*1);As	W;F	364(D),O;A	W,S;s$12,W;r$1,W;A	W,(H)(O*1);F	208(D),O;s$8,S;r$1,S;A	S,(H)(O*1);T	a3;a2:A	D,J;B	G,D
A	l2+16(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn15649(SB);A	64a,D
B	m+0(FP),G
a3:A	D,J;R	N,N;A	N,I;B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn15294(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a6;L	D,D;P	a4;R	D,D;T	a5;a4:A	64a,J;A	D,G;B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn15264(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a6;a5:A	D,60a;B	H,D;A	64a,J;B D,(c);A J,8a;M ·gcasmFwdFn15304(SB)
B	m+0(FP),G
K	40(G),$0;X	a7;a6:R	D,D
A D,r0+32(FP)
V
a7:A	60a,D
A D,r0+32(FP)
V
a8:R	D,D
A D,r0+32(FP)
V

TEXT ·Fn37218(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;L	J,J;P	a0;R	W,W;T	a2;a0:F	12(J),W;A(H)(W*1),W;L	W,W;P	a1;R	W,W;T	a2;a1:Q$100,W;A(H)(W*1),W;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
L	G,G;P	a7;L	W,W;P	a6;L	J,J;P	a3;R	H,H;T	a5;a3:F	12(J),W;A(H)(W*1),W;L	W,W;P	a4;R	H,H;T	a5;a4:Q$100,W;A(H)(W*1),H;a5:A	H,J;R	G,G;A	G,N;A$9775766,I;A	G,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn37099(SB)
B	m+0(FP),D
K	40(D),$0;P	a8;R	J,J;B D,(c);A J,8a;M ·gcasmFwdFn16163(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a8
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;P	a8
V
a6:F	72(W),G;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn16163(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a8
A	l0+8(FP),J
A	D,H;B	G,D;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn16145(SB)
B	m+0(FP),H
K	40(H),$0;P	a8
V
a7:A	W,J;R	G,G;A	G,N;A$9726256,I;A	G,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn37099(SB)
B	m+0(FP),H
K	40(H),$0;X	a9;a8:
V
a9:B	32(H),D
A	l0+8(FP),G
Q$8,G;A$12,(D)(G*1)
V

TEXT ·Fn37292(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	aa;a0:F-32(O),I;A	I,80(D);L	J,J;X	a4
B	D,m+0(FP)
A	J,l0+8(FP)
F	20(J),I;A(I)(N*1),I;L	I,I;X	a1;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn16141(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),N
A	l0+8(FP),J
a1:F	24(J),I;A(I)(N*1),I;L	I,I;X	a2;B	·_consts+960(SB),O;j	O,N;C(N),N;B	64(D),O;f	O,N;v	a9;B	56(D),O;n$4,N;B(N)(O*1),W;B	8(N)(O*1),H;B	Ty3(SB),N;f	W,N;P	a8;B(H),G;A	I,J;k$-16;M	G;k$16
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),N
A	l0+8(FP),J
a2:j	·_consts+960(SB),N;C(N),I;B	64(D),N;f	N,I;v	a7;B	56(D),N;n$4,I;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty3(SB),I;f	O,I;P	a6;B(H),G;k$-16;M	G;k$16
B	m+0(FP),G
K	40(G),$0;X	a5;a3:
V
a4:B	D,G;a5:Q$32,80(G)
V
a6:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:B	W,D;B	N,J;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn37355(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
B	32(D),H;A	J,I;U(H)(I*1),N;K	N,$1;P	a1;F	16(J),N;B(H)(N*1),O;j	O,G;f	O,G;AH	a1;F	8(J),W;B(H)(W*1),W;f	W,G;AI	a1;Q$4,J;A(H)(J*1),J;L	J,J;X	a0;B	G,(H)(N*1);F(J)(O*1),D
A D,r0+24(FP)
V
a0:R	D,D
A D,r0+24(FP)
V
a1:u$0,(H)(I*1);R	D,D
A D,r0+24(FP)
V

TEXT ·Fn37357(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;U(G)(H*1),I;K	I,$1;P	a1;F	16(J),I;B(G)(I*1),N;f	N,$-5;AH	a1;Af	4(N),O;F	8(J),W;B(G)(W*1),W;f	W,O;AI	a1;F	4(J),H;A(H)(G*1),H;L	H,H;X	a0;B	O,(G)(I*1);Q	N,H;A	H,H;A(H)(G*1),D
A D,r0+16(FP)
V
a0:R	D,D
A D,r0+16(FP)
V
a1:u$0,(G)(H*1);R	D,D
A D,r0+16(FP)
V

TEXT ·Fn37358(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;U(G)(H*1),I;K	I,$1;P	a1;F	16(J),I;B(I)(G*1),N;f	N,$-9;AH	a1;Af	8(N),O;F	8(J),W;B(G)(W*1),W;f	W,O;AI	a1;F	4(J),H;A(G)(H*1),H;L	H,H;X	a0;B	O,(G)(I*1);Q	N,H;A	H,H;B(H)(G*1),D
B D,r0+16(FP)
V
a0:R	D,D
B D,r0+16(FP)
V
a1:u$0,(G)(H*1);R	D,D
B D,r0+16(FP)
V

TEXT ·Fn37367(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;A	J,H;U(D)(H*1),I;K	I,$1;P	a1;F	16(J),I;B(D)(I*1),N;f	N,$-5;AH	a1;Af	4(N),O;F	8(J),W;B(D)(W*1),W;f	W,O;AI	a1;F	4(J),H;A(D)(H*1),H;L	H,H;X	a0;B	O,(D)(I*1);Q	N,H;A	H,H;A	G,(D)(H*1)
V
a0:
V
a1:u$0,(D)(H*1)
V

TEXT ·Fn37368(SB),$0-24
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
B	32(D),D;A	J,H;U(D)(H*1),I;K	I,$1;P	a1;F	16(J),I;B(D)(I*1),N;f	N,$-9;AH	a1;Af	8(N),O;F	8(J),W;B(D)(W*1),W;f	W,O;AI	a1;F	4(J),H;A(D)(H*1),H;L	H,H;X	a0;B	O,(D)(I*1);Q	N,H;A	H,H;B	G,(D)(H*1)
V
a0:
V
a1:u$0,(D)(H*1)
V

TEXT ·Fn37369(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;A	J,H;U(D)(H*1),I;K	I,$1;P	a1;F	16(J),I;B(D)(I*1),N;f	N,$-1;X	a1;Af	1(N),O;F	8(J),W;B(D)(W*1),W;f	W,O;AI	a1;F	4(J),H;A(D)(H*1),H;L	H,H;X	a0;B	O,(D)(I*1);Q	N,H;A	H,H;u	CL,(D)(H*1)
V
a0:
V
a1:u$0,(D)(H*1)
V

TEXT ·Fn37403(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);A$16,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;L	D,D;X	a5
B	m+0(FP),G
B	32(G),H;F	10(D),I
A	l1+12(FP),J
AK	J,(H)(I*1);F	8(D),I
A	l0+8(FP),N
AK	N,(H)(I*1);F	4(D),I;A$768,(H)(I*1);A	D,I;A$0,(H)(I*1);L	J,J;P	a0;F	12(D),G;A$0,(H)(G*1);T	a3;a0:A	D,52a;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;L	D,D;P	a1
B	m+0(FP),D
R	J,J;A$14,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37398(SB)
B	m+0(FP),D
B	32(D),H;R	G,G;T	a2;a1:A	D,48a
B	m+0(FP),H
B	32(H),I;B	I,56a;A	D,J
A	l2+16(FP),G
A	l1+12(FP),N
B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A	48a,G;B	56a,H;a2:A	52a,J;F	12(J),I;A	G,(H)(I*1);L	G,G;X	a4;A	J,D;a3:
A D,r0+24(FP)
V
a4:B D,(c);A J,8a;M ·gcasmFwdFn38023(SB);R	D,D
A D,r0+24(FP)
V
a5:R	D,D
A D,r0+24(FP)
V

TEXT ·Fn37414(SB),$72-36
E
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),G
C l2+24(FP),N
C l3+28(FP),I
B	32(D),H;A	80(D),O;A	O,60a;F-16(O),W;A	W,80(D);F	48(J),W;B(H)(W*1),W;f	W,G;AH	a0;A$18,G;T	a4;a0:F	64(J),W;A	I,S;r$8,I;A(W)(H*1),W;L	I,I;P	a1;B	G,Y;y$4,G;F(W)(G*1),Z;F	4(Z),Z;A	Z,Z;A(Z)(H*1),Z;L	Z,Z;P	a5;T	a2;a1:B	G,Y;a2:y$4,Y;F(W)(Y*1),Z;A	Z,Z;A(Z)(H*1),Z;L	Z,Z;P	a3;A$18,G;T	a4;a3:L	I,I;P	a5;F(W)(Y*1),W;F	12(W),W;A	W,W;U(H)(W*1),W;AF$0,W;AD	a5;A$23,G;a4:
A	J,l0+8(FP)
Q$8,J;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37398(SB)
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),J
A	l2+24(FP),N
A	60a,O
A	l3+28(FP),S
R	Z,Z;a5:L	Z,Z;P	a6;R	G,G;T	aa;a6:F	56(Z),W;A(H)(W*1),H;F-4(O),G;F	8(J),I;A	H,J;A	S,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37517(SB);C 24a,D;L	D,D;P	a7
B	m+0(FP),D
A	60a,O;R	G,G;T	aa;a7:
A	l2+24(FP),G
L	G,G;X	a8
B	m+0(FP),H
B	32(H),J;A	60a,I;F-4(I),N;A(N)(J*1),N;A	G,G;A	N,(J)(G*1);T	a9;a8:
B	m+0(FP),H
A	60a,I;a9:A	I,O;A	D,G;B	H,D;aa:A	O,80(D);A	G,D
A D,r0+32(FP)
V

TEXT ·Fn37425(SB),$80-32
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
q	AL,(D);L	J,J;P	a0;B$-1,D;T	a4;a0:B	32(D),H;A	J,I;A(H)(I*1),O;L	O,O;X	a1;B$-1,D;T	a4;a1:An	N,N;Ad	a7;X	a6
B	D,m+0(FP)
A	J,l0+8(FP)
B	I,64a;F	12(J),I;A	I,60a;A(I)(H*1),J;B D,(c);A J,8a;A G,12a;B N,16a;M ·gcasmFwdFn37497(SB);B 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;An	D,D;AC	a4;B	32(H),G;A	60a,I;A(I)(G*1),J;L	J,J;P	a2;B	64a,H;A$18,(G)(H*1);R	H,H;T	a3;a2:B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn37471(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;A	D,H;A(H)(G*1),H;B	64a,I;A	H,(G)(I*1);F	4(D),H;A(H)(G*1),H;a3:
A	l0+8(FP),J
Q$4,J;A	H,(G)(J*1);B$-1,D;a4:
B D,r0+24(FP)
V
a5:R	D,D
B D,r0+24(FP)
V
a6:R	D,D
B D,r0+24(FP)
V
a7:F	4(J),G;A$0,(H)(G*1);A$18,(H)(I*1);B$-1,D
B D,r0+24(FP)
V

TEXT ·Fn37460(SB),$80-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	20(J),S;B$0,(H)(S*1);F	32(J),S;B$0,(H)(S*1);F	4(J),S;U(H)(S*1),S;F	20(J),Y;K	S,$1;P	a0;F	8(J),S;A(S)(H*1),G;F	12(J),S;A(S)(H*1),O;A	Y,J;A$8,N;A$-15,I;R	W,W;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn14994(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),G;T	a3;a0:A	Y,J;A$-15,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn15006(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:B	32(H),G;a3:L	D,D;X	a5
A	l0+8(FP),H
A	H,H;A(G)(H*1),H;L	H,H;X	a4;F	4(H),J;A	D,(G)(J*1);A	H,H;A$13,(G)(H*1);L	D,D;T	a5;a4:L	D,D;a5:AY	CL;U	CL,D
A D,r0+24(FP)
V

TEXT ·Fn37481(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);A$64,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;L	D,D;P	a1
A	l0+8(FP),H
L	H,H;X	a0;F	4(H),J;A$0,(G)(J*1);A	H,H;A$14,(G)(H*1);a0:R	D,D
A D,r0+16(FP)
V
a1:F	8(D),H;A$0,(G)(H*1);A	D,H;B$0,(G)(H*1);F	32(D),H;B$0,(G)(H*1);F	40(D),H;u$0,(G)(H*1);F	44(D),H;B$4294967296,J;B	J,(G)(H*1);F	12(D),H;F	20(D),J;A$0,(G)(J*1);A	H,H;B$0,(G)(H*1);F	56(D),H;B$0,(G)(H*1);F	52(D),H;AK$0,(G)(H*1)
A D,r0+16(FP)
V

TEXT ·Fn375(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,40a
B	m+0(FP),G
B	32(G),H
A	l0+8(FP),I
Q$60,I;A	I,44a;A(I)(H*1),J;L	J,J;X	a0;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	44a,H;A$0,(G)(H*1);B	D,G;a0:B	G,D
A	l1+12(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),G;A	44a,H;A	D,(G)(H*1);A	40a,D;L	D,D;X	a2
A	l1+12(FP),J
R	I,I;T	a3;a1:
V
a2:
V
a3:A(H)(G*1),N;F(I)(J*1),O;A	O,O;U(G)(O*1),O;F-97(O),W;Q	I,N;A	N,N;AB	I;A	O,S;r$95,O;K	W,$26;Ak	O,S;u	R10B,(G)(N*1);K	D,I;P	a3;T	a2

TEXT ·Fn3752(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	8(J),I;A(I)(H*1),N;K	G,N;AD	a2;F	1(G),O;K	N,O;v	a1;l	G,N;AG	N;y$2,N;L	N,N;X	a0;B	H,56a;A	I,52a;A	J,I;A(I)(H*1),H;F(H)(G*4),J;F(H)(G*4),G;F	4(G),G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);B	56a,H;A	52a,I;a0:A(I)(H*1),G;AG	G;a1:A	G,(H)(I*1);a2:
V

TEXT ·Fn37536(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
F	4(J),G;j	32(D),G;U(G),G;F	16(J),H;K	G,$1;P	a0;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn15061(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),G;T	a3;a0:A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn15065(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:B	32(G),G;a3:L	D,D;X	a7
A	l0+8(FP),H
A	H,H;F	7(D),J;A(G)(H*1),H;K	J,$11;AH	a4;B	·_consts+1592(SB),J;Q	D,J;U(G)(J*1),J;T	a5;a4:A$20,J;a5:L	H,H;X	a6;F	4(H),I;A$0,(G)(I*1);A	H,H;A	J,(G)(H*1);L	D,D;T	a7;a6:L	D,D;a7:AY	CL;U	CL,D
A D,r0+16(FP)
V

TEXT ·Fn37541(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),O;A	I,W;l	O,I;B	32(D),O;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:
B	D,m+0(FP)
F-32(W),I;A	I,80(D);K	J,$1;A$1,I;CMOVLLS	I,J;L	G,G;X	a1;A	G,W;A(W)(O*1),W;L	W,W;P	a2;a1:B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),I
T	a3;a2:F	8(G),S;B	64(D),Y;C	W,W;A(S)(O*1),O;f	Y,W;v	a6;B	56(D),S;n$4,W;B(S)(W*1),Y;B	8(S)(W*1),H;B	Ty8(SB),W;f	Y,W;P	a5;B(H),W;A	I,G;A	J,N;A	O,J;k$-24;M	W;k$24
B	m+0(FP),I
K	40(I),$0;P	a4;a3:Q$32,80(I)
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V
a5:B	Y,D;B	W,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn37543(SB),$96-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
B	32(D),H;A	G,S;A(S)(H*1),Y;l	Y,N;A	O,O;A(O)(H*1),Z;l	Z,W;K	W,N;Ay	N,W;L	W,W;X	a0;B	H,80a;B	S,72a;A	Y,56a;B	O,64a;A	Z,52a;A	W,60a;F(I)(Z*1),H;F(J)(Y*1),G;A	H,J;A	W,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);B	80a,H;B	64a,O;A	60a,W;B	72a,S;A	56a,Y;A	52a,Z;a0:F(W)(Z*1),G;A	G,(H)(O*1);F(W)(Y*1),G;A	G,(H)(S*1);A	W,D
A D,r0+32(FP)
V

TEXT ·Fn37546(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),O;F-32(S),W;A	W,80(D);A	N,W;B(O)(W*1),W;F	8(J),S;B(O)(S*1),S;f	S,W;X	a1;A$11,G;T	a3;a1:f	W,$-1;P	a2;R	G,G;T	a3;a2:A	J,W;F	40(J),S;j	O,S;C(S),S;B	64(D),Y;A(O)(W*1),J;f	Y,S;v	a6;B	56(D),O;n$4,S;B(O)(S*1),W;B	8(O)(S*1),H;B	Ty4(SB),O;f	W,O;P	a5
B	D,m+0(FP)
B(H),O;A	N,I;R	N,N;M	O
B	m+0(FP),O
K	40(O),$0;P	a4;A	D,G;B	O,D;a3:Q$32,80(D);A	G,D
A D,r0+24(FP)
V
a4:R	D,D
A D,r0+24(FP)
V
a5:B	W,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn37582(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	12(J),I;A(I)(H*1),I;K	I,$4;v	a0;A$1,G;T	a4;a0:F	16(J),N;A(N)(H*1),N;K	N,$4;v	a1;A$1,G;T	a4;a1:F(I)(N*1),O;K	O,$4;v	a2;A$1,G;T	a4;a2:Q$20,J;A(J)(H*1),J;K	J,$4;AH	a3;F(J)(J*4),O;Q	O,N;F(N)(N*8),N;Q	N,I;A	G,G;u	SIB,(H)(G*1);K	J,$4;a3:BF	CL;U	CL,G;a4:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn37595(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);L	J,J;X	a2;B	32(D),H;A	J,I;B(I)(H*1),I;f	I,$-1;X	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
R	I,I;T	a1;a0:Q$16,I
A	l1+12(FP),G
A	H,J;B	O,H;a1:A	I,36a;F(I)(J*1),I;F	8(I),I;A	I,I;B	I,40a;A(H)(I*1),J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37542(SB)
A	l0+8(FP),H
A	36a,I;F(I)(H*1),N
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),O;A	N,N;B$-1,(O)(N*1);B	40a,N;A$0,(O)(N*1);K	I,$48;X	a2;F(I)(H*1),N;F	16(N),N;A	N,N;B(N)(O*1),N;f	N,$-1;P	a0;a2:
V
a3:
V

TEXT ·Fn37707(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);A$48,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;L	D,D;X	a1
B	m+0(FP),G
B	32(G),G;F	8(D),H
A	l1+12(FP),J
A	J,(G)(H*1);K	J,$22;SETLE	SIB;U	SIB,I;K	J,$-131072;SETGE	BL;U	BL,J;L	I,J;P	a0;A$0,(G)(H*1);a0:F	16(D),H;B$0,(G)(H*1);F	12(D),H;u$0,(G)(H*1);F	4(D),H;u$1,(G)(H*1);A	D,H
A	l2+16(FP),J
A	J,(G)(H*1);F	24(D),H;B$0,(G)(H*1);F	32(D),H;B$0,(G)(H*1);F	40(D),H;B$0,(G)(H*1);a1:
A D,r0+24(FP)
V

TEXT ·Fn37714(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);A$48,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;L	D,D;X	a1
B	m+0(FP),G
B	32(G),G;F	8(D),H
A	l1+12(FP),J
A	J,(G)(H*1);K	J,$22;SETLE	SIB;U	SIB,I;K	J,$-131072;SETGE	BL;U	BL,J;L	I,J;P	a0;A$0,(G)(H*1);a0:F	16(D),H;B$0,(G)(H*1);F	12(D),H;u$0,(G)(H*1);F	4(D),H;u$0,(G)(H*1);A	D,H
A	l2+16(FP),J
A	J,(G)(H*1);F	24(D),H;B$0,(G)(H*1);F	32(D),H;B$0,(G)(H*1);F	40(D),H;B$0,(G)(H*1);a1:
A D,r0+24(FP)
V

TEXT ·Fn37728(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,60a;F-16(H),I;B	32(D),O;A	I,80(D);L	N,N;AC	a0;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37779(SB);C 24a,D;T	a1;a0:A	I,W;Q$-8,H;A	N,S;A$2199023256,Y;Ar	Y,S;AS$41,S;Al$1000,S,Y;l	Y,N;Al$1000000,N,Y;B	S,(O)(W*1);A	Y,(O)(H*1);A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37779(SB);C 24a,D;a1:A	60a,G
B	m+0(FP),H
A	G,80(H)
A D,r0+24(FP)
V

TEXT ·Fn3774(SB),$72-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;A	J,H;B	H,56a;A(H)(G*1),I;T	a2;a0:
V
a1:B	32(D),G;B	56a,H
A	l0+8(FP),J
A	44a,I;a2:F	16(I),N;A(N)(G*1),N;L	N,N;X	a4;A	I,40a;A	N,44a;A	I,H;B	H,48a;A(G)(H*1),J;B D,(c);A J,8a;M ·gcasmFwdFn4330(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H;B	48a,I;A	D,(H)(I*1);B	G,D;A	40a,J;B D,(c);A J,8a;M ·gcasmFwdFn4330(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;X	a1;a3:
V
a4:F	4(I),D;A$0,(G)(D*1);F	12(I),D;A$0,(G)(D*1);F	12(J),D;A$1,(G)(D*1);F	4(J),D;A(D)(G*1),D;A	D,(G)(H*1);T	a0

TEXT ·Fn37741(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;A	I,60a;F-16(I),O;A	O,80(D);F-4(I),O;A	N,(H)(O*1);F-8(I),O;A	G,(H)(O*1);F-8(I),G;Q$-12,I;A$1,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37748(SB);C 24a,D
B	m+0(FP),H
B	32(H),O;L	D,D;X	a0;B	·_consts+664(SB),G;K	D,$76;A$8,J;AQ	J,D;A	D,(O)(G*1);A	60a,G;A$-1,J;T	a1;a0:A	60a,G;F-12(G),J;A(O)(J*1),J;a1:A	G,80(H);A	J,D
A D,r0+24(FP)
V

TEXT ·Fn37743(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),I;A	I,60a;F-16(I),O;A	O,80(D);F-4(I),O;A	N,(H)(O*1);F-8(I),O;A	G,(H)(O*1);F-8(I),G;Q$-12,I;A$1,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn37750(SB);C 24a,D
B	m+0(FP),H
B	32(H),O;L	D,D;X	a0;B	·_consts+664(SB),G;K	D,$76;A$8,J;AQ	J,D;A	D,(O)(G*1);A	60a,G;A$-1,J;T	a1;a0:A	60a,G;F-12(G),J;A(O)(J*1),J;a1:A	G,80(H);A	J,D
A D,r0+24(FP)
V

TEXT ·Fn37765(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;j	·_consts+1600(SB),H;A(H),H;A	H,60a;L	J,J;P	a2;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,48a;F	1(D),J;A	J,52a
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;L	D,D;X	a1;A	48a,I;K	I,$-1;P	a0;L	D,D;T	a1;a0:A	D,56a;B	H,64a;A	D,J;A	52a,N;B	G,D;A	60a,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);A	56a,H;L	H,H;A	H,D;B	64a,H;a1:P	a3;j	·_consts+664(SB),H;A$48,(H);R	D,D
A D,r0+16(FP)
V
a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;F	1(D),G
A	l1+12(FP),H
K	H,G;AI	a4
B	m+0(FP),D
A	l0+8(FP),J
A	60a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37985(SB);C 16a,D
A	l0+8(FP),D
a3:
A D,r0+16(FP)
V
a4:
B	m+0(FP),G
B	32(G),G;j	·_consts+664(SB),G;A$68,(G);R	D,D
A D,r0+16(FP)
V

TEXT ·Fn37767(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,44a;F-32(G),H;A	H,80(D);Q$-24,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37746(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	a0;A	44a,G;T	a2;a0:A	44a,G;F-24(G),J;U(J)(I*1),J;K	J,$2;X	a1;A$59,D;T	a2;a1:F-16(G),J;U(J)(I*1),J;L$36,J;X	a3;A$59,D;a2:B	·_consts+664(SB),J;A	D,(I)(J*1);R	D,D;T	a4;a3:A$1,D;a4:A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn37770(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),G;A	G,76a;F-16(G),H;A	H,80(D);Q$-4,G;A$28254700,N;A$28254704,I;A$1,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn14097(SB);C 32a,D
B	m+0(FP),H
B	32(H),W;K	D,$-1;P	a0;B	·_consts+664(SB),G;A$44,(W)(G*1);A$-1,D;T	a1;a0:B	·_consts+1608(SB),I;A(W)(I*1),G;A	D,J
A	l1+12(FP),N
B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37757(SB);C 24a,D
B	m+0(FP),H
a1:A	76a,G;A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn37773(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,76a;F-16(G),H;A	H,80(D);Q$-4,G;A$28254700,N;A$28254704,I;A$1,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn14097(SB);C 32a,D
B	m+0(FP),H
B	32(H),W;K	D,$-1;P	a0;B	·_consts+664(SB),G;A$44,(W)(G*1);A$-1,D;T	a1;a0:B	·_consts+1608(SB),I;A(W)(I*1),G;A	D,J;B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37760(SB);C 16a,D
B	m+0(FP),H
a1:A	76a,G;A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn37774(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,76a;F-16(G),H;A	H,80(D);Q$-4,G;A$28254700,N;A$28254704,I;A$1,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn14097(SB);C 32a,D
B	m+0(FP),H
B	32(H),W;K	D,$-1;P	a0;B	·_consts+664(SB),G;A$44,(W)(G*1);A$-1,D;T	a1;a0:B	·_consts+1608(SB),I;A(W)(I*1),G;A	D,J;B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37761(SB);C 16a,D
B	m+0(FP),H
a1:A	76a,G;A	G,80(H)
A D,r0+16(FP)
V

TEXT ·Fn37957(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	72(J),I;A$-1,(H)(I*1);K	G,$2;P	a0;F	44(J),G;A$0,(H)(G*1);T	a2;a0:K	G,$1;v	a1;A$-1,D;T	a3;a1:P	a2;F	44(J),G;A(H)(G*1),G;L	G,G;X	a2;A$10,(H)(I*1);a2:A	J,G;AE$64,(H)(G*1);R	D,D;a3:
A D,r0+16(FP)
V

TEXT ·Fn37960(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;B	H,72a;A	80(D),I;A	I,64a;F-16(I),O;A	O,80(D);Q$-4,I;A	N,(H)(I*1);A	80(D),J;A	J,60a;Q$-128,J;A	J,68a;A	J,80(D);R	G,G;A$128,N;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);A	60a,H;F-52(H),I
A	l0+8(FP),O
B	72a,W;A	O,(W)(I*1);F-88(H),I;A	O,(W)(I*1);Q$-100,H;A$23810,(W)(H*1)
B	m+0(FP),D
A	68a,J
A	l1+12(FP),G
A	l2+16(FP),N
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn38018(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a0;R	D,D
A D,r0+24(FP)
V
a0:A	64a,G;A	G,80(H)
A D,r0+24(FP)
V

TEXT ·Fn37966(SB),$96-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	76(J),I;A	I,76a;A(H)(I*1),J;A	J,72a;Q$256,N;A	N,60a;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn37982(SB);C 24a,D;A	72a,G;A	D,H;l	G,D
B	m+0(FP),I
B	32(I),O;L	H,H;A	60a,H;t	D,H
A	l2+16(FP),D
K	D,H;Ay	H,D;L	D,D;X	a0;B	O,80a;A	H,64a;A	D,68a
A	l1+12(FP),J
A	D,N;B	I,D;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);A	68a,D;A	72a,G;A	64a,H;B	80a,O;a0:Q	G,H;A	76a,J;A	H,(O)(J*1)
A	l0+8(FP),J
F	8(J),I;A	H,(O)(I*1);F	4(J),H;Q	D,G;A	G,(O)(H*1)
A D,r0+24(FP)
V

TEXT ·Fn3799(SB),$0-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	N,N;X	a0;B	32(D),H;F-1(N),I;T	a2;a0:A$1,D
A D,r0+24(FP)
V
a1:AB	J;AB	G;AG	I;a2:A	J,N;U(N)(H*1),N;A	G,O;U(O)(H*1),O;B	·_consts+152(SB),W;Q	W,O;U(O)(H*1),O;K	O,N;P	a3;L	I,I;P	a1;K	O,N;a3:AY	CL;U	CL,D
A D,r0+24(FP)
V

TEXT ·Fn37990(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,I;A	J,N;U(N)(H*1),N;U(I)(H*1),I;L	N,N;X	a0;K	N,I;P	a0;AB	J;AB	G;T	a2;a0:l	I,N;A	N,D
A D,r0+16(FP)
V
a1:AB	J;AB	G;a2:A	G,I;A	J,N;U(N)(H*1),N;U(I)(H*1),I;L	N,N;X	a0;K	N,I;X	a1;T	a0

TEXT ·Fn37994(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;B	·_consts+1104(SB),I;A(I)(H*1),O;L	O,O;P	a0;A$28255024,(H)(I*1);A$28255024,O;a0:
A	G,l1+12(FP)
A	N,l2+16(FP)
K	J,$76;v	a1;R	J,J;a1:
B	D,m+0(FP)
B	·_consts+1112(SB),I;F(I)(J*2),I;A	I,I;w(H)(I*1),J;F	20(O),I;A(I)(H*1),G;Q$26781896,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37851(SB);C 16a,D;A	D,52a;A	D,J
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	32(H),I
A	l2+16(FP),N
K	D,N;AI	a4;L	N,N;P	a2;A$68,D;T	a5;a2:K	N,$1;X	a3;B	I,56a;AG	N;B	H,D
A	l1+12(FP),J
A	52a,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);B	56a,I
A	l2+16(FP),N
a3:
A	l1+12(FP),G
F(N)(G*1),G;F-1(G),G;A	G,G;u$0,(I)(G*1);A$68,D
A D,r0+24(FP)
V
a4:F	1(D),N;B	H,D
A	l1+12(FP),J
A	52a,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);R	D,D;a5:
A D,r0+24(FP)
V

TEXT ·Fn3828(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	44(J),G;F	40(J),H;A(H)(D*1),I;A(D)(G*1),G;L	I,I;X	a0;F	44(I),N;A	G,(D)(N*1);a0:L	G,G;X	a1;F	40(G),N;A	I,(D)(N*1);a1:F	48(J),I;A(I)(D*1),I;A	I,N;A(N)(D*1),O;K	O,J;P	a2;A(H)(D*1),H;A	H,(D)(N*1);a2:F	4(I),H;A(H)(D*1),I;K	I,J;P	a3;A	G,(D)(H*1);a3:
V

TEXT ·Fn3864(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),H;A	G,I;l	H,G;K	G,$65536;AC	a0;M Hp1(SB);T	a7;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;F-32(I),H;A	H,80(D);F	20(J),H;A	J,I;B	I,56a;A(I)(G*1),J;A(H)(G*1),G;A	G,52a;B D,(c);A J,8a;M ·gcasmFwdFn3907(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),I;L	D,D;P	a1;B	56a,H;A(H)(I*1),H;Q$52,H;A(H)(I*1),H
A	l0+8(FP),J
Q$164,J;A	H,(I)(J*1);R	D,D;T	a4;a1:A	52a,N;A	N,O;j	O,I;C(I),I;B	64(G),O;f	O,I;v	a6;B	56(G),O;n$4,I;B(O)(I*1),W;B	8(O)(I*1),H;B	Ty8(SB),J;f	W,J;P	a5;B(H),I
A	l0+8(FP),J
A	D,O;B	G,D;A	O,G;k$-24;M	I;k$24
B	m+0(FP),I
K	40(I),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	I,G;a4:Q$32,80(G)
A D,r0+16(FP)
V
a5:B	W,D;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn3908(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	12(J),I;A(I)(H*1),G;L	G,G;X	a5;F	68(G),N;A(N)(H*1),N;A	N,(H)(I*1);F	16(J),I;A(I)(H*1),N;K	N,G;P	a0;A$0,(H)(I*1);a0:
B	D,m+0(FP)
F	64(G),I;U(H)(I*1),I;K	I,$1;P	a3
A	J,l0+8(FP)
F	8(J),I;F	56(G),N;A(N)(H*1),N;A(I)(H*1),I;K	N,$11;P	a1;A$44,N;T	a2;a1:A$12,N;a2:A	G,44a;Q	G,N;A	N,N;A(N)(H*1),G;A	I,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn3782(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),H;A	44a,G
A	l0+8(FP),J
a3:A	J,I;A(H)(I*1),J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn3762(SB)
B	m+0(FP),H
K	40(H),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn393(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	176(J),H;j	32(D),H;B(H),J;B D,(c);B J,8a;A G,16a;M ·gcasmFwdFn359(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;A	D,56a;B	32(H),G
A	l0+8(FP),I
F	64(I),N
A	l1+12(FP),O
A	O,(G)(N*1);A	D,N;A(N)(G*1),N;F	56(I),O;A	N,(G)(O*1);F	8(D),N;A(N)(G*1),N;F	68(I),O;A	N,(G)(O*1);F	60(I),N;A	N,60a;A(N)(G*1),J;L	J,J;X	a0;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),G;A	56a,D
B	m+0(FP),H
a0:F	12(D),I;A(I)(G*1),J;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H;A	60a,I;A	D,(H)(I*1);B	G,D;A	56a,J;B D,(c);A J,8a;M ·gcasmFwdFn377(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:B	32(G),D
A	l0+8(FP),G
F	216(G),H;A$3,(D)(H*1);Q$192,G;A$1,(D)(G*1)
V

TEXT ·Fn3943(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;F	24(J),H;A(D)(H*1),I;L	I,I;X	a0;F	20(I),N;A	G,(D)(N*1);F	28(J),N;A(D)(N*1),N;T	a2;a0:F	28(J),N;A(D)(N*1),N;L	N,N;P	a1;R	N,N;T	a2;a1:F	32(N),O;A	G,(D)(O*1);a2:F	24(G),O;A	I,(D)(O*1);F	20(G),I;A	J,(D)(I*1);F	28(G),J;A	N,(D)(J*1);A	G,(D)(H*1)
V

TEXT ·Fn4140(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),I;F	108(J),N;A(N)(I*1),N;F	20(N),O;A(I)(O*1),W;K	W,$1;P	a3
B	D,m+0(FP)
A	N,56a;A	O,60a;F	4(N),W;A(W)(I*1),W;F	4(W),S;A(S)(I*1),J;F	140(J),S;A(S)(I*1),S;L	S,S;X	a0;B	64(D),I;C	S,S;f	I,S;v	a6;B	56(D),I;n$4,S;B(I)(S*1),Y;B	8(I)(S*1),H;B	Ty2(SB),I;f	Y,I;P	a5;A	W,52a;B(H),G;k$-24;M	G;k$24
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),I;A	52a,W;a0:A	W,G;A(I)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn4161(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:B	32(G),G;A	56a,H;F	24(H),J;A	D,(G)(J*1);A	60a,J;A$2,(G)(J*1);A	H,J;A(J)(G*1),J;Q$8,H;A(H)(G*1),H;Q$48,J;A	H,(G)(J*1);T	a4;a3:A$10,D;a4:
A D,r0+16(FP)
V
a5:B	Y,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AA	D,D

TEXT ·Fn4151(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	24(J),I;A(I)(H*1),O;K	O,G;P	a0;F	28(G),O;A(H)(O*1),O;A	O,(H)(I*1);a0:F	32(G),I;F	28(J),O;A(O)(H*1),W;A(I)(H*1),I;K	W,G;P	a1;A	I,(H)(O*1);a1:F	28(G),O;A(H)(O*1),W;L	W,W;X	a2;F	32(W),S;A	I,(H)(S*1);a2:L	I,I;X	a3;Q$28,I;A	W,(H)(I*1);a3:
B	D,m+0(FP)
B$0,(H)(O*1);A	G,J;A	N,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn4149(SB)
B	m+0(FP),H
K	40(H),$0;X	a4
V
a4:
V

TEXT ·Fn4158(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	128(J),H;u$0,(G)(H*1);F	4(J),H;A$0,(G)(H*1);A	J,H;A$3087,(G)(H*1);F	48(J),H;A$0,(G)(H*1);F	136(J),H;A$0,(G)(H*1);F	124(J),H;A$0,(G)(H*1);F	64(J),H;A(H)(G*1),H;F	68(J),I;A	H,(G)(I*1);F	28(J),H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn3777(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G
A	l0+8(FP),H
Q$36,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn3759(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G
A	l0+8(FP),H
Q$40,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn3759(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:B	32(G),D
A	l0+8(FP),G
Q$44,G;A(G)(D*1),G;L	G,G;X	a2;Q$8,G;A$0,(D)(G*1);a2:
V

TEXT ·Fn4162(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	48(J),H;A(H)(G*1),H;L	H,H;P	a0;R	G,G;T	a3;a0:F	16(H),J;A(J)(G*1),J;F	8(J),I;A(I)(G*1),I;Q$8,H;A(H)(G*1),H;K	I,$1;A$0,N;AQ	H,N;L	N,N;P	a2;L	I,I;P	a1;R	G,G;T	a3;a1:A	J,H;A(H)(G*1),H;F(H)(I*4),H;F-4(H),H;A	H,H;A(H)(G*1),H;L	H,H;P	a2;R	G,G;T	a3;a2:Q$12,H;A(H)(G*1),G;a3:A	G,D
A D,r0+16(FP)
V

TEXT ·Fn422(SB),$104-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
A	80(D),H;A	H,72a;F-16(H),S;Q$-4,H;j	32(D),H;A	S,80(D);A	O,(H);A$1,J;A	N,W;A	I,N;A	O,I;A	G,O;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn421(SB)
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),G;B	·_consts(SB),H;A(H)(G*1),H;L	H,H;X	a3;F	4(H),I;A(I)(G*1),I;Q$24,H;A	H,H;A	I,(G)(H*1);L	I,I;X	a0;F	8(I),H;T	a1;a0:R	H,H;a1:L	H,H;X	a3;Q$16,H;A(G)(H*1),G;L	G,G;P	a3;A	H,84a
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,68a;F	1(D),J;A	J,80a
B	m+0(FP),D
B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;L	D,D;X	a2;A	68a,I;K	I,$-1;X	a2;A	D,76a;B	H,88a;A	D,J;A	80a,N;B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M Hp5(SB);A	76a,D
B	m+0(FP),G
B	88a,H;a2:A	84a,J;A	D,(H)(J*1);B	G,D;a3:A	72a,G;A	G,80(D)
V
a4:
V

TEXT ·Fn4284(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;F	16(G),I;A(I)(H*1),I;Q$96,I;F	4(G),O;A(O)(H*1),O;A(I)(H*1),J;K	O,$37;X	a0;A	O,I;T	a1;a0:A	O,I;R	O,O;a1:K	I,$36;AH	a2;F(I)(I*4),O;y$3,O;Q$21376448,O;a2:
B	D,m+0(FP)
F	20(O),I;A(H)(I*1),I;K	I,$13;P	a3;A	O,I;U(I)(H*1),I;B	·_consts+160(SB),W;U(W)(H*1),W;K	W,I;AY	R10B;U	R10B,S;L	I,I;X	a5;K	W,I;P	a5;F	1(O),I;A$8785268,N;T	a8;a3:A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn4271(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4
A D,r0+24(FP)
V
a4:R	D,D
A D,r0+24(FP)
V
a5:L	S,S;X	a3
A	G,l1+12(FP)
A$9256590,G;A$13,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn3919(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a4;L	D,D;X	a6;B	32(H),I;F	28(D),N;A(N)(I*1),N
A	l1+12(FP),G
F	56(G),O;A	N,(I)(O*1);B	H,D;T	a3;a6:A$1,D
A D,r0+24(FP)
V
a7:AB	N;AB	I;a8:A	I,O;U(O)(H*1),O;A	N,W;U(W)(H*1),W;K	W,O;AY	R10B;U	R10B,S;L	O,O;X	a5;K	W,O;X	a7;T	a5

TEXT ·Fn4286(SB),$0-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;F	20(J),G;A(G)(D*1),G;F	8(G),H;A(H)(D*1),J;L	J,J;X	a0;A	G,G;A(G)(D*1),G;F(G)(J*4),G;F-4(G),G;T	a2;a0:
V
a1:Q$-4,G;A	I,J;a2:A	G,I;A(D)(I*1),I;K	I,$27983344;X	a3;F-1(J),I;K	J,$1;P	a1;A	I,(D)(H*1);T	a0;a3:F-1(J),G;A	G,(D)(H*1)
V

TEXT ·Fn4324(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	16(J),H;A(H)(G*1),H;F	8(H),J;A(J)(G*1),J;L	J,J;X	a0;A	H,H;A(H)(G*1),H;R	D,D;T	a3;a0:R	D,D;a1:
A D,r0+16(FP)
V
a2:Q$4,H;A	I,D;a3:A	H,I;A(I)(G*1),I;F	4(I),N;A(N)(G*1),N;K	N,$181;P	a4;F	12(I),N;A(N)(G*1),N;K	N,$2;X	a5;a4:F	1(D),I;K	J,I;P	a2;T	a0;a5:A	I,D;T	a1

TEXT ·Fn4349(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);K	G,J;v	a0;B	32(D),D;A	G,H;T	a2;a0:
V
a1:A	O,G;a2:F-4(G),I;A	I,I;U(I)(D*1),I;F	4(G),N;U(N)(D*1),N;F-8(G),O;K	N,I;AD	a3;A	G,I;B(I)(D*1),N;A	O,W;B(W)(D*1),S;B	S,(D)(I*1);B	N,(D)(W*1);K	H,G;v	a3;F	8(G),O;a3:K	J,O;AI	a1;T	a0

TEXT ·Fn4392(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A	G,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;K	D,$-1;P	a1
A	l1+12(FP),H
A	H,J;U(G)(J*1),J;L	J,J;P	a0;K	D,$-1
A	l0+8(FP),J
A	H,I;A	D,N;A$0,O;T	az;a0:
A	l0+8(FP),I
A	H,N;R	O,O;R	W,W;T	b1;a1:L	D,D;P	a2;K	D,$-1
A	l0+8(FP),J
A	l1+12(FP),I
A	D,N;A$0,O;T	az;a2:
A	l1+12(FP),H
A	l0+8(FP),J
A	H,I;A	D,N;R	O,O;T	a4;a3:Q	S,H;a4:A	H,W;U(W)(G*1),W;L	J,J;X	a7;F	16(J),S;A(G)(S*1),S;L	S,S;X	a5;Q	W,S;A	S,S;U(S)(G*1),S;T	a8;a5:F	20(J),S;A(G)(S*1),S;AF$1,S;AD	a6;A$2,S;T	a8;a6:AF$2,S;AD	a7;A$4,S;T	a8;a7:A$1,S;a8:K	S,D;AH	a9;l	S,D;K	W,$92;AQ	H,O;L	D,D;P	a3;K	N,$-1;T	az;a9:K	N,$-1;A$0,D;aa:P	ac;A	I,H;U(G)(H*1),H;L	H,H;X	ab;A	I,N;R	O,O;R	W,W;T	ar;ab:R	G,G;T	ae;ac:L	N,N;X	ad;A	I,H;R	O,O;T	ak;ad:R	G,G;ae:L	D,D;X	af;L	G,G;P	ah;L	D,D;af:X	ag;AB	D
A D,r0+16(FP)
V
ag:F	1(G),H;L	G,G;t	H,I;A	I,D
A D,r0+16(FP)
V
ah:K	G,D;AD	ai;AB	D
A D,r0+16(FP)
V
ai:F	1(G),D
A D,r0+16(FP)
V
aj:Q	S,I;ak:A	I,W;U(W)(G*1),W;L	J,J;X	an;F	16(J),S;A(G)(S*1),S;L	S,S;X	al;Q	W,S;A	S,S;U(S)(G*1),S;T	ao;al:F	20(J),S;A(G)(S*1),S;AF$1,S;AD	am;A$2,S;T	ao;am:AF$2,S;AD	an;A$4,S;T	ao;an:A$1,S;ao:K	S,N;AH	ap;l	S,N;K	W,$47;AQ	I,O;L	N,N;P	aj;A	H,I;A	O,G;T	ae;ap:A	H,I;R	G,G;T	ae;aq:F-1(H),S;A	O,H;A	S,O;ar:L	O,O;X	as;A	O,H;T	aw;as:U	DL,H;K	H,$47;AQ	I,W;L	J,J;X	av;F	16(J),O;A(G)(O*1),O;L	O,O;X	at;Q	O,H;A	H,H;U(H)(G*1),H;L	H,H;P	aw;T	ax;at:F	20(J),H;A(G)(H*1),H;AF$1,H;AD	au;A$2,H;T	aw;au:AF$2,H;AD	av;A$4,H;T	aw;av:A$1,H;aw:AB	I;A	I,O;U(O)(G*1),O;L	O,O;P	aq;T	ay;ax:A	N,I;R	G,G;T	ae;ay:A	N,I;A	W,G;T	ae;az:A	O,D;T	aa;b0:F-1(J),S;A	O,J;A	S,O;b1:L	O,O;X	b2;A	O,J;T	b6;b2:U	BL,J;K	J,$92;AQ	H,W;L	I,I;X	b5;F	16(I),O;A(G)(O*1),O;L	O,O;X	b3;Q	O,J;A	J,J;U(J)(G*1),J;L	J,J;P	b6;T	b7;b3:F	20(I),J;A(G)(J*1),J;AF$1,J;AD	b4;A$2,J;T	b6;b4:AF$2,J;AD	b5;A$4,J;T	b6;b5:A$1,J;b6:AB	H;A	H,O;U(O)(G*1),O;L	O,O;P	b0;T	b8;b7:K	D,$-1;A	I,J;A	N,I;A	D,N;A$0,D;T	aa;b8:K	D,$-1;A	I,J;A	N,I;A	D,N;A	W,O;T	az

TEXT ·Fn444(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);L	J,J;P	a0;R	N,N;T	a4;a0:B	32(D),G;A	J,H;A(G)(H*1),J;L	J,J;P	a1;R	N,N;T	a4;a1:F	4(J),H;A(H)(G*1),I;F-1(I),N;A	N,(G)(H*1);K	I,$1;P	a4;A	J,H;A(G)(H*1),H;L	H,H;X	a2;A	H,H;A$0,(G)(H*1);a2:F	8(J),H;A(H)(G*1),H;L	H,H;X	a3;A	H,H;A$0,(G)(H*1);a3:
B	D,m+0(FP)
B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;P	a5;R	N,N;a4:A	N,D
A D,r0+16(FP)
V
a5:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn445(SB),$40-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;Q$4,J;A(H)(J*1),I;L	I,I;P	a2;L	G,G;X	a1
B	D,m+0(FP)
A	G,l1+12(FP)
A	J,28a;B D,(c);M ·gcasmFwdFn11437(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;X	a0
V
a0:B	32(G),G;F	20(D),H;A$1,(G)(H*1);A	D,H
A	l1+12(FP),J
A	J,(G)(H*1);A	28a,H;A	D,(G)(H*1);F	24(D),H;AK$0,(G)(H*1);F	16(D),H;A$10237680,(G)(H*1);F	12(D),H;A$0,(G)(H*1);Q$4,D;B$4294967296,H;B	H,(G)(D*1)
V
a1:
V
a2:F	20(I),D;AB(H)(D*1)
V

TEXT ·Fn4477(SB),$64-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
q	AL,(D);L	G,G;P	a0;B	32(D),G;T	a1;a0:
A	G,l1+12(FP)
A$8846738,J;A$8192,G;A$9041418,N;R	I,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn10898(SB)
B	m+0(FP),D
K	40(D),$0;P	a6;B	32(D),H
A	l1+12(FP),J
F	16(J),I;A(I)(H*1),G;L	G,G;P	a5;B	H,G;a1:B	·_consts+176(SB),H;A(H)(G*1),H;L	H,H;X	a2;A	H,I;U(I)(G*1),I;L	I,I;P	a4;a2:B	·_consts+184(SB),H;A(H)(G*1),H;L	H,H;X	a3;A	H,I;U(I)(G*1),I;L	I,I;P	a4;a3:A$9370927,H;a4:A	H,52a;B	·_consts+168(SB),I;u$0,(G)(I*1);A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	52a,J;A	D,G
B	m+0(FP),D
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn4400(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a6;R	D,D
A D,r0+32(FP)
V
a5:B	·_consts+168(SB),I;u$1,(H)(I*1);Q$20,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn4400(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a7;a6:R	D,D
A D,r0+32(FP)
V
a7:
A D,r0+32(FP)
V

TEXT ·Fn449(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	G,G;u$0,(H)(G*1);F	12(J),I;A(I)(H*1),I;L	I,I;P	a0;A$9844351,D;T	a3;a0:B	G,40a;F	4(I),N;A(N)(H*1),N;K	N,$3;P	a1;F	24(I),N;A(N)(H*1),N;L	N,N;X	a5;a1:
B	D,m+0(FP)
B D,(c);A J,8a;M ·gcasmFwdFn15408(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;L	D,D;P	a2;A$9844351,D;T	a3;a2:B	32(G),G;B	40a,H;u$1,(G)(H*1);a3:
A D,r0+16(FP)
V
a4:R	D,D
A D,r0+16(FP)
V
a5:F	40(I),G;A(G)(H*1),G;L	G,G;A$9844351,D;t	G,D
A D,r0+16(FP)
V

TEXT ·Fn4522(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
F-32(O),I;A	I,80(D);K	J,$127;AH	a1;F	24(G),I;F	16(G),O;j	N,O;C(O),O;B	64(D),W;A(N)(I*1),G;f	W,O;v	a8;B	56(D),I;n$4,O;B(I)(O*1),N;B	8(I)(O*1),H;B	Ty0(SB),I;f	N,I;P	a7;B(H),I;k$-24;M	I;k$24
B	m+0(FP),I
K	40(I),$0;P	a2;L	D,D;AC	a4;A$-1,D;T	a6;a1:B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn4752(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:L	D,D;Ad	a5;B	H,I;a4:R	D,D;T	a6;a5:B	H,I;A$-1,D;a6:Q$32,80(I)
A D,r0+16(FP)
V
a7:B	N,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4605(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	28(J),N;U(I)(N*1),O;L$15,O;X	a1;F	24(J),O;F	16(J),W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),G;f	S,W;v	a8;B	56(D),I;n$4,W;B(W)(I*1),O;B	8(W)(I*1),H;B	Ty0(SB),I;f	O,I;P	a7
A	J,l0+8(FP)
A	N,28a;B(H),I;A$-1,J;M	I
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
A	28a,N;a1:A$0,(I)(N*1);F	20(J),N;A(N)(I*1),N;L	N,N;X	a3;F	24(J),O;B	64(D),W;C	N,N;A(I)(O*1),J;f	W,N;v	a6;B	56(D),I;n$4,N;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;f	O,I;P	a5;B(H),G;M	G
B	m+0(FP),G
K	40(G),$0;X	a4;a2:R	D,D
A D,r0+16(FP)
V
a3:B	D,G;a4:Q$32,80(G);R	D,D
A D,r0+16(FP)
V
a5:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4719(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	32(J),N;A(I)(N*1),O;L	O,O;X	a1;A$0,(I)(N*1);F	24(J),N;F	16(J),O;j	I,O;C(O),O;B	64(D),W;A(N)(I*1),G;f	W,O;v	a8;B	56(D),I;n$4,O;B(O)(I*1),N;B	8(O)(I*1),H;B	Ty0(SB),I;f	N,I;P	a7
A	J,l0+8(FP)
B(H),I;A$-1,J;M	I
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I
A	l0+8(FP),J
a1:F	20(J),N;A(N)(I*1),N;L	N,N;X	a3;F	24(J),O;B	64(D),W;C	N,N;A(I)(O*1),J;f	W,N;v	a6;B	56(D),I;n$4,N;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;f	O,I;P	a5;B(H),G;M	G
B	m+0(FP),G
K	40(G),$0;X	a4;a2:R	D,D
A D,r0+16(FP)
V
a3:B	D,G;a4:Q$32,80(G);R	D,D
A D,r0+16(FP)
V
a5:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	N,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4727(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
B	32(D),I;F-32(O),N;A	N,80(D);F	28(J),N;A(I)(N*1),O;L	O,O;X	a1;F	24(J),O;F	16(J),W;j	I,W;C(W),W;B	64(D),S;A(O)(I*1),G;f	S,W;v	a8;B	56(D),I;n$4,W;B(W)(I*1),O;B	8(W)(I*1),H;B	Ty0(SB),I;f	O,I;P	a7
A	J,l0+8(FP)
A	N,28a;B(H),I;A$-1,J;M	I
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),I;A	28a,N;A$0,(I)(N*1)
A	l0+8(FP),J
a1:F	20(J),N;A(N)(I*1),N;L	N,N;X	a3;F	24(J),O;B	64(D),W;C	N,N;A(I)(O*1),J;f	W,N;v	a6;B	56(D),I;n$4,N;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;f	O,I;P	a5;B(H),G;M	G
B	m+0(FP),G
K	40(G),$0;X	a4;a2:R	D,D
A D,r0+16(FP)
V
a3:B	D,G;a4:Q$32,80(G);R	D,D
A D,r0+16(FP)
V
a5:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4748(SB),$56-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;B	32(D),N;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:
B	D,m+0(FP)
F-32(O),I;A	I,80(D);K	J,$255;AH	a1;F	24(G),I;F	16(G),O;j	N,O;C(O),O;B	64(D),W;A(N)(I*1),G;f	W,O;v	a8;B	56(D),I;n$4,O;B(I)(O*1),N;B	8(I)(O*1),H;B	Ty0(SB),I;f	N,I;P	a7;B(H),I;k$-24;M	I;k$24
B	m+0(FP),I
K	40(I),$0;P	a2;L	D,D;AC	a4;A$-1,D;T	a6;a1:B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn4752(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:L	D,D;Ad	a5;B	H,I;a4:R	D,D;T	a6;a5:B	H,I;A$-1,D;a6:Q$32,80(I)
A D,r0+16(FP)
V
a7:B	N,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4861(SB),$56-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
q	AL,(D);L	G,G;P	a0;B	32(D),H;A$2,D;T	a3;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	I,l3+20(FP)
F	20(G),J;A	J,44a;A$8391696,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;P	a1
B	m+0(FP),G
B	32(G),H
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),N
A$2,D;T	a3;a1:
B	m+0(FP),D
A	44a,J;A$9138593,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;X	a2;A$-1,D;T	a4;a2:
B	m+0(FP),G
B	32(G),H
A	l1+12(FP),G
A	l3+20(FP),I
A	l2+16(FP),N
A$1,D;a3:B	·_consts+192(SB),J;A	D,(H)(J*1);F(I)(N*1),J;A	J,J;F	20(G),I;L	G,G;A$0,G;t	I,G;A	G,(H)(J*1);R	D,D;a4:
A D,r0+32(FP)
V

TEXT ·Fn4877(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	20(J),H;A(H)(G*1),J;L	J,J;X	a6
B	D,m+0(FP)
A	H,44a;A	J,40a;F	104(J),H;A(H)(G*1),G;A	G,36a;B D,(c);A J,8a;M ·gcasmFwdFn36509(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;A	36a,H;A	H,I;B	I,48a;U(I)(G*1),G;K	G,$1;P	a0;A	40a,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;T	a1;a0:A	40a,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;B	32(D),G;a1:B	48a,H;U(G)(H*1),G;K	G,$1;P	a2;A	36a,J;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;T	a5;a2:A	36a,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:B	32(G),G;a5:A	44a,D;A$0,(G)(D*1);a6:
V

TEXT ·Fn488(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A$8559508,J;B D,(c);A J,8a;M ·gcasmFwdFn11233(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$8559527,J;B D,(c);A J,8a;M ·gcasmFwdFn11233(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$8785150,J;B D,(c);A J,8a;M ·gcasmFwdFn11252(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$8570539,J;B D,(c);A J,8a;M ·gcasmFwdFn11252(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$9433088,J;B D,(c);A J,8a;M ·gcasmFwdFn11252(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$9425250,J;B D,(c);A J,8a;M ·gcasmFwdFn11252(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$9412251,J;B D,(c);A J,8a;M ·gcasmFwdFn11252(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$9402249,J;B D,(c);A J,8a;M ·gcasmFwdFn11252(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$8694144,J;A$218,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11251(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l1+12(FP),J
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn13408(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:R	D,D
A D,r0+16(FP)
V
a1:R	D,D
A D,r0+16(FP)
V

TEXT ·Fn4889(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;B	·_consts+200(SB),H;A(G)(H*1),H;L	H,H;X	a0;B	·_consts+208(SB),D;A(G)(D*1),D;A	J,J;A	D,(G)(J*1);T	a3;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B D,(c);M ·gcasmFwdFn11440(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H
A	l0+8(FP),O
A	O,O;B	O,48a;A	D,(H)(O*1);A	D,J;R	N,N;A	N,I;B	G,D;A$10,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn13253(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:
V
a2:B	32(H),G;B	48a,D;A(D)(G*1),D;B	·_consts+208(SB),J;A	D,(G)(J*1);B	·_consts+200(SB),D;A(G)(D*1),H;a3:j	·_consts+200(SB),G;F	1(H),D;A	D,(G)
V

TEXT ·Fn4895(SB),$80-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,I;B	I,64a;A(I)(H*1),O;L	O,O;P	a0;A$1,S;T	a1;a0:F	16(O),W;A(W)(H*1),W;F	1(W),S;F	4(J),Y;A(H)(Y*1),Y;K	Y,S;AH	a2;a1:
B	D,m+0(FP)
A	S,60a;A	S,G;R	N,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13743(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),H;B	64a,D;A(D)(H*1),O;F	16(O),G;A(G)(H*1),W;B	D,I;A	60a,S;a2:F(O)(W*1),D;F	20(D),D;A	D,D;u$-64,(H)(D*1);A(H)(I*1),D;Q$16,D;A	S,(H)(D*1)
V
a3:
V

TEXT ·Fn4972(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	16(J),I;A(I)(H*1),N;Q$-8,N;A	N,N;A(H)(N*1),H;L	H,H;P	a1
B	D,m+0(FP)
A	G,l1+12(FP)
A	I,44a;A$1,J;A$20,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;A	D,40a;B	H,D;A$1,J;B D,(c);A J,8a;M ·gcasmFwdFn10649(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),H;A	40a,J;A	J,I;A	D,(H)(I*1);L	D,D;P	a0;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),D
A	l1+12(FP),G
Q$8,G;A$2,(D)(G*1)
V
a0:B	G,D;A$1,J;A$12,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a2;B	32(H),G;F	8(D),H;A$1,(G)(H*1);A	D,H;A	40a,J;A	J,(G)(H*1);A	44a,H;A(H)(G*1),H;Q$-8,H;A	H,H;A	D,(G)(H*1);a1:
V
a2:
V

TEXT ·Fn5055(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	28(J),H;j	32(D),H;K(H),$0;X	a0;B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;P	a1
V
a0:
A	G,l1+12(FP)
B D,(c);M ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;B	32(G),H
A	l1+12(FP),J
F	8(J),O;A$775,(H)(O*1);A	J,O;A	D,(H)(O*1);B	·_consts+216(SB),O;B(H)(O*1),I;B	G,D;A$8801347,G;A$5,N;B D,(c);A J,8a;A G,12a;A N,16a;B I,24a;M ·gcasmFwdFn11550(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),H;j	·_consts+224(SB),H;B(H),I
A	l1+12(FP),J
A$8572601,G;A$13,N;B D,(c);A J,8a;A G,12a;A N,16a;B I,24a;M ·gcasmFwdFn11550(SB)
B	m+0(FP),D
K	40(D),$0;P	a1;B	32(D),H;j	·_consts+232(SB),H;B(H),I
A	l1+12(FP),J
A$8572615,G;A$13,N;B D,(c);A J,8a;A G,12a;A N,16a;B I,24a;M ·gcasmFwdFn11550(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:
V
a2:
V

TEXT ·Fn5260(SB),$40-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
A	80(D),S;A	96(D),Y;A	S,Z;l	Y,S;K	S,$65536;AC	a0;M Hp1(SB);T	a5;a0:B	32(D),S;F-32(Z),Y;A	Y,80(D);j	·_consts+240(SB),S;C(S),S;B	64(D),Y;f	Y,S;v	a4;B	56(D),Y;n$4,S;B(Y)(S*1),Z;B	8(Y)(S*1),H;B	Ty15(SB),S;f	Z,S;P	a3
B	D,m+0(FP)
A	G,l1+12(FP)
B(H),S;M	S
B	m+0(FP),S
K	40(S),$0;P	a2;L	D,D;P	a1;B	32(S),G;B	·_consts+248(SB),H;u$1,(G)(H*1);B	·_consts+256(SB),H
A	l1+12(FP),J
A	J,(G)(H*1);B	·_consts+264(SB),H;A$0,(G)(H*1);a1:Q$32,80(S)
A D,r0+32(FP)
V
a2:R	D,D
A D,r0+32(FP)
V
a3:B	Z,D;B	S,J;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:AA	D,D;T	a5

TEXT ·Fn5411(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;F	16(G),O;A(H)(O*1),O;K	O,$11;P	a0;F	20(G),O;F	23(G),W;A	W,W;B$8247308598697620849,S;XORQ(H)(O*1),S;B$7453010373643565426,O;XORQ(H)(W*1),O;Ah	O,S;An	S,S;P	a0;F	40(J),O;U(H)(O*1),H;L	H,H;P	a1;a0:B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn13558(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2
A D,r0+24(FP)
V
a1:
A	N,l2+16(FP)
R	J,J;A$8408560,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:
A	l2+16(FP),D
A D,r0+24(FP)
V

TEXT ·Fn5414(SB),$40-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F-8(J),H;A	H,H;A(H)(G*1),H;L	H,H;X	a0
A	J,l0+8(FP)
F	60(H),I;A$0,(G)(I*1);F	96(H),I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);F	96(H),I;K	N,$1;X	a1;Q$100,H;A(H)(G*1),G;L$-1008,G;P	a0;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
a0:B D,(c);A J,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),G
K	40(G),$0;P	a2
V
a1:A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn13596(SB)
B	m+0(FP),D
K	40(D),$0;P	a2
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn5437(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;Q$-32,G;A	G,36a;A	G,80(D);B D,(c);M ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	32a,G;F-12(G),I;A$9066992,(H)(I*1);F-16(G),I;A$9257282,(H)(I*1);Q$-16,G;A$2,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	32a,I;Q$-28,I;A$9432956,(H)(I*1);A	36a,G;A	G,I;A$8742534,(H)(I*1);A$2,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B D,(c);M ·gcasmFwdFn9008(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn11006(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:A	32a,D;A	D,80(G)
V

TEXT ·Fn5447(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a6;a0:B	32(D),O;F-32(S),W;A	W,80(D);F	4(J),W;A(W)(O*1),W;A(O)(W*1),W;A(W)(O*1),W;F	864(W),S;A(S)(O*1),S;Q$208,S;j	S,O;C(O),O;B	64(D),S;f	S,O;v	a5;B	56(D),S;n$4,O;B(S)(O*1),Y;B	8(S)(O*1),H;B	Ty4(SB),O;f	Y,O;P	a4
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),O;A	W,J;A$1,G;R	N,N;A	N,I;k$-24;M	O;k$24
B	m+0(FP),O
K	40(O),$0;P	a1;L	D,D;X	a3;A	D,52a;B	O,D
A	l0+8(FP),J
R	G,G;A$9124145,N;A$383,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn5440(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:A	52a,D;B	H,O;a3:Q$32,80(O);L	D,D;AY	CL;U	CL,D
A D,r0+16(FP)
V
a4:B	Y,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:AA	D,D;T	a6

TEXT ·Fn5448(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),O;A	96(D),W;A	O,S;l	W,O;K	O,$65536;AC	a0;M Hp1(SB);T	a6;a0:B	32(D),O;F-32(S),W;A	W,80(D);F	4(J),W;A(W)(O*1),W;A(O)(W*1),W;A(W)(O*1),W;F	864(W),S;A(S)(O*1),S;Q$208,S;j	S,O;C(O),O;B	64(D),S;f	S,O;v	a5;B	56(D),S;n$4,O;B(S)(O*1),Y;B	8(S)(O*1),H;B	Ty4(SB),O;f	Y,O;P	a4
B	D,m+0(FP)
A	J,l0+8(FP)
B(H),O;A	W,J;R	G,G;A	G,N;A	G,I;k$-24;M	O;k$24
B	m+0(FP),O
K	40(O),$0;P	a1;L	D,D;X	a3;A	D,52a;B	O,D
A	l0+8(FP),J
R	G,G;A$9124145,N;A$396,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn5440(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+16(FP)
V
a2:A	52a,D;B	H,O;a3:Q$32,80(O);L	D,D;AY	CL;U	CL,D
A D,r0+16(FP)
V
a4:B	Y,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:AA	D,D;T	a6

TEXT ·Fn5544(SB),$88-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	4(J),W;A(W)(H*1),W;F	48(W),S;A(S)(H*1),S;K	S,$2;AH	a0;B	·_consts+272(SB),Y;F(Y)(S*4),S;A	S,S;A(S)(H*1),S;T	a1;a0:A$9249486,S;a1:
B	D,m+0(FP)
A	W,W;A(W)(H*1),J;A	S,G;R	N,N;A	N,I;A	I,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn22904(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;X	a4;A	D,76a;B	H,D
A	l0+8(FP),J
R	G,G;A$9124219,N;A$266,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn5529(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:A	76a,G;L	G,G;a4:AY	CL;U	CL,D
A D,r0+16(FP)
V

TEXT ·Fn5567(SB),$56-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	20(J),H;A	H,44a;A(G)(H*1),J;A	J,40a;T	a1;a0:A	40a,J;a1:B D,(c);A J,8a;M ·gcasmFwdFn36648(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;L	D,D;X	a2;A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn36628(SB)
B	m+0(FP),D
K	40(D),$0;X	a0;T	a3;a2:B	G,D;A	40a,J;B D,(c);A J,8a;M ·gcasmFwdFn36601(SB)
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),D;A	44a,G;A$0,(D)(G*1);B	·_consts+280(SB),G;DECQ(D)(G*1);B	·_consts+288(SB),G;DECQ(D)(G*1)
V
a3:
V

TEXT ·Fn5573(SB),$48-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A	J,H;A	G,J;A	H,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn13408(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;A$27991944,J;B D,(c);A J,8a;M ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;A$44,H;T	a2;a0:R	D,D
A D,r0+16(FP)
V
a1:Q$4,H;a2:B	·_consts+288(SB),I;Q	H,I;A(I)(G*1),J;F	4(J),I;U(G)(I*1),I;AF$6,I;AI	a3;A	J,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a3;A	H,36a;B D,(c);A J,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,H;a3:K	H,$84;P	a1;R	D,D
A D,r0+16(FP)
V

TEXT ·Fn563(SB),$0-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;R	D,D;a0:A	J,I;U(H)(I*1),I;L	I,I;X	a3;K	I,$10;X	a1;K	I,$13;P	a2;a1:AB	J;AB	D;T	a0;a2:A	G,N;u	SIB,(H)(N*1);AB	J;AB	G;T	a0;a3:A	G,G;u$0,(H)(G*1)
A D,r0+16(FP)
V

TEXT ·Fn5746(SB),$32-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	28(J),H;j	32(D),H;K(H),$0;X	a0;B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;P	a1
V
a0:
A	G,l1+12(FP)
B D,(c);M ·gcasmFwdFn11437(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:
V
a2:B	32(G),G;F	16(D),H;A$5,(G)(H*1);F	8(D),H;B$0,(G)(H*1);A	D,H;B$94489280513,J;B	J,(G)(H*1);F	25(D),H;u$0,(G)(H*1)
A	l1+12(FP),H
F	8(H),J;A$262,(G)(J*1);A	H,H;A	D,(G)(H*1);B	·_consts+296(SB),H;A(G)(H*1),H;F	20(D),J;A	H,(G)(J*1);B	·_consts+304(SB),H;U(G)(H*1),H;Q$24,D;u	DL,(G)(D*1)
V

TEXT ·Fn5752(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
F	28(J),H;j	32(D),H;K(H),$0;X	a0;B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;P	a2
V
a0:
A	G,l1+12(FP)
B D,(c);M ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),H
A	l1+12(FP),J
F	8(J),I;A$775,(H)(I*1);A	J,J;A	D,(H)(J*1);B	G,D;B D,(c);M ·gcasmFwdFn5844(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H;B	·_consts+312(SB),I;U(H)(I*1),I;K	I,$1;P	a1
A	l1+12(FP),J
A$9166347,G;A$2,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11572(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H;a1:j	·_consts+320(SB),H;U(H),H;K	H,$1;P	a3
A	l1+12(FP),J
A$9405182,G;A$5,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11572(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn5809(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),O;A(H)(O*1),O;L	O,O;P	a1;F	16(J),O;A(O)(H*1),O;F	20(O),W;A(H)(W*1),W;A(W)(H*1),W;l	W,O;A	O,O;A(H)(O*1),O;L	O,O;P	a0;B	·_consts+328(SB),O;A(O)(H*1),J;R	G,G;A$8521345,N;R	I,I;B D,(c);A J,8a;B G,16a;A N,24a;A I,28a;M ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a2
V
a0:F	16(O),D;A(H)(D*1),D;F	8(G),J;A$4,(H)(J*1);A	G,G;A$4294905344,J;Aw	J,D;B	D,(H)(G*1)
V
a1:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn5834(SB),$80-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	80(D),H;F-16(H),I;A	I,80(D);A	I,N;B$0,(G)(N*1);F	16(J),O;A(G)(O*1),W;L	W,W;P	a3;F	8(J),W;U(G)(W*1),G;L	G,G;X	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,48a;A	I,52a;B	N,64a;A	O,60a;B D,(c);M ·gcasmFwdFn9457(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a0;B	32(G),H;A	48a,N;F-4(N),I;A	I,56a;A	D,(H)(I*1);Q$-4,N;B	G,D;A	52a,J
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn9452(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;A	56a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn9459(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:B	32(G),D;B	64a,H;A(H)(D*1),H;L	H,H;P	a2;B	G,D;A	48a,H;T	a3;a2:A	60a,J;A	H,(D)(J*1);B	G,D;A	48a,H;a3:A	H,80(D)
V

TEXT ·Fn5951(SB),$72-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,56a;Q$-128,H;A	H,60a;A	H,80(D);B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37754(SB);C 16a,D;L	D,D;P	a0
B	m+0(FP),D
R	G,G;T	a4;a0:
B	m+0(FP),D
A	60a,J;A$128,G;A$9516204,N;R	I,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn11088(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a2
A	l2+16(FP),H
L	H,H;P	a1;A$-1,G;T	a4;a1:B	32(D),H;j	·_consts+336(SB),H;A(H),J;A	60a,G;R	N,N;B D,(c);A J,8a;A G,12a;B N,16a;M ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a3;a2:R	D,D
A D,r0+24(FP)
V
a3:B	H,D;A$-1,G;a4:A	56a,H;A	H,80(D);A	G,D
A D,r0+24(FP)
V

TEXT ·Fn6461(SB),$88-44
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
C l4+24(FP),O
C l5+28(FP),W
C l6+32(FP),S
C l7+36(FP),Y
A	80(D),G;A	G,72a;F-16(G),H;F	28(J),Y;j	32(D),Y;A	H,80(D);K(Y),$0;X	a0;B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;P	a1;A$-1,D;T	a3;a0:
A	N,l2+16(FP)
A	I,l3+20(FP)
A	O,l4+24(FP)
A	W,l5+28(FP)
A	S,l6+32(FP)
A	H,76a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	72a,I;Q$-12,I;A	D,(H)(I*1);A	76a,W;A	W,I
A	l3+20(FP),N
A	N,(H)(I*1);B	G,D
A	l2+16(FP),J
A	l6+32(FP),G
A	l4+24(FP),N
A$9263237,I;A$8635180,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;M ·gcasmFwdFn6514(SB);C 32a,D
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+40(FP)
V
a2:B	32(G),H
A	l5+28(FP),J
A	J,J;A	D,(H)(J*1);R	D,D;a3:A	72a,H;A	H,80(G)
A D,r0+40(FP)
V

TEXT ·Fn6478(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;A	I,O;F-4(N),W;A	W,(H)(O*1);A$9223099,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),O;K	D,$-1;P	a0
A	l1+12(FP),D
Q$8,D;A$2,(O)(D*1);T	a2;a0:A	60a,W;Q$-4,W;A(W)(O*1),G;F	16(G),W;A(W)(O*1),N;Q$20,G;B	H,D
A	l2+16(FP),J
A	l1+12(FP),I
B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn6502(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:
V
a2:A	60a,D;A	D,80(H)
V

TEXT ·Fn6479(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);B D,(c);A J,8a;M ·gcasmFwdFn6480(SB)
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),D
A	l1+12(FP),G
L	G,G;X	a0;F	4(G),H;U(H)(D*1),H;AF$6,H;AI	a0;A	G,H;AB(D)(H*1);a0:
A	l0+8(FP),H
F	16(H),J;A	G,(D)(J*1)
A	l2+16(FP),G
L	G,G;X	a1;F	4(G),J;U(J)(D*1),J;AF$6,J;AI	a1;A	G,J;AB(D)(J*1);a1:Q$20,H;A	G,(D)(H*1)
V
a2:
V

TEXT ·Fn6519(SB),$80-24
E
B m+0(FP),D
C l0+8(FP),J
z l1+16(FP),X0
A	80(D),I;A	I,64a;F-80(I),H;A	H,O;j	32(D),O;A	H,80(D);z	X0,(O);F-64(I),J;A	J,68a;A$64,G;A$8863009,N;A	H,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn11088(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;A	D,60a;B	H,D;A	68a,J;A$44,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn37989(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;A	D,N;U(I)(N*1),N;K	N,$44;A$0,N;AQ	D,N;L	N,N;X	a0;A	N,O;u$46,(I)(O*1);a0:B	H,D
A	l0+8(FP),J
A	68a,G;A	60a,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn6484(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:
V
a2:A	64a,D;A	D,80(H)
V

TEXT ·Fn667(SB),$40-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a6;a0:F-32(O),I;A	I,80(D);L	J,J;P	a1;A$333,J;a1:B	64(D),I;C	J,N;f	I,N;v	a5;B	56(D),I;n$4,N;B(I)(N*1),O;B	8(I)(N*1),H;B	Ty0(SB),I;f	O,I;P	a4
B	D,m+0(FP)
A	G,l1+12(FP)
A	J,28a;B(H),I;A$12,J;R	G,G;M	I
B	m+0(FP),I
K	40(I),$0;P	a3;L	D,D;X	a2;B	32(I),G;F	8(D),H;A$0,(G)(H*1);A	D,H;A	28a,J;A	J,(G)(H*1);F	4(D),H
A	l1+12(FP),J
L	J,J;A$332,N;t	J,N;A	N,(G)(H*1);a2:Q$32,80(I)
A D,r0+16(FP)
V
a3:R	D,D
A D,r0+16(FP)
V
a4:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:AA	D,D;T	a6

TEXT ·Fn6981(SB),$72-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
C l3+24(FP),I
A	80(D),H;F-16(H),I;A	I,80(D);An	N,N;P	a0;R	G,G;T	a4;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,48a;T	a2;a1:Af-1(H),N;A	48a,H
A	l0+8(FP),J
a2:B	N,56a;F-4(H),G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn6501(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;X	a3;A	D,52a;B	32(H),I;A	48a,O;Q$-4,O;A(I)(O*1),N
A	l1+12(FP),J
A	D,G;B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11572(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;A	52a,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;B	56a,H;f	H,$1;P	a1;A	48a,H;R	G,G;T	a4;a3:B	H,D;A	48a,H;A$-1,G;a4:A	H,80(D);A	G,D
A D,r0+32(FP)
V
a5:R	D,D
A D,r0+32(FP)
V

TEXT ·Fn7026(SB),$72-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
C l3+24(FP),I
A	80(D),H;F-16(H),I;A	I,80(D);An	N,N;X	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,48a;T	a2;a0:A	H,80(D);R	D,D
A D,r0+32(FP)
V
a1:Af-1(H),N;A	48a,H
A	l0+8(FP),J
a2:B	N,56a;F-4(H),G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn6501(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;X	a3;A	D,52a;A	D,J;B	H,D;B D,(c);A J,8a;M ·gcasmFwdFn37967(SB);z 16a,X0
B	m+0(FP),D
K	40(D),$0;P	a5
A	l1+12(FP),J
B D,(c);A J,8a;z X0,16a;M ·gcasmFwdFn11569(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;A	52a,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;X	a4;T	a5;a3:B	H,D
A	l1+12(FP),J
R	G,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11567(SB)
B	m+0(FP),D
K	40(D),$0;P	a5;a4:B	56a,H;f	H,$1;P	a1;A	48a,H;T	a0;a5:R	D,D
A D,r0+32(FP)
V

TEXT ·Fn7064(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(H)(I*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:A	I,D;U(H)(D*1),D;Q$8,G;K	D,$1;A$2,D;A$3,J;AQ	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7065(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(H)(I*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:A	I,D;U(H)(D*1),D;Q$8,G;K	D,$2;A$2,D;A$3,J;AQ	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7109(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	4(I),D;U(H)(D*1),D;Q$8,G;L	D,D;A$3,D;A$2,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7116(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	4(I),D;A(D)(H*1),D;Q$8,G;L$2,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7130(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	4(I),D;A(D)(H*1),D;Q$8,G;L$32,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7132(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	4(I),D;A(D)(H*1),D;Q$8,G;r$1,D;AE$2,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7133(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	4(I),D;A(D)(H*1),D;Q$8,G;L$4,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7137(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	4(I),D;A(D)(H*1),D;Q$8,G;L$16,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7149(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(H)(I*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	16(I),D;A(H)(D*1),D;Q$8,G;L	D,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7158(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	12(I),D;A(D)(H*1),D;Q$8,G;r$1,D;AE$2,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7159(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	12(I),D;A(D)(H*1),D;Q$8,G;L$4,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7160(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	12(I),D;A(D)(H*1),D;Q$8,G;L$2,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7161(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	12(I),D;A(D)(H*1),D;Q$8,G;L$32,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7180(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	16(I),D;A(D)(H*1),D;Q$8,G;L$4,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7201(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	16(I),D;A(D)(H*1),D;Q$8,G;r$1,D;AE$2,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7202(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	16(I),D;A(D)(H*1),D;Q$8,G;L$2,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7204(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	16(I),D;A(D)(H*1),D;Q$8,G;L$32,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7248(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(H)(I*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:A	I,D;A(H)(D*1),D;Q$8,G;L	D,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7249(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(H)(I*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:A	I,D;A(H)(D*1),D;Q$8,G;L	D,D;A$3,D;A$2,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7288(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	76(I),D;U(H)(D*1),D;Q$8,G;K	D,$1;A$2,D;A$3,J;AQ	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7289(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	76(I),D;U(H)(D*1),D;Q$8,G;K	D,$2;A$2,D;A$3,J;AQ	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7314(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;L	I,I;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(O)(H*1),H;K	H,I;X	a2;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a1:F	348(I),D;A(D)(H*1),D;Q$8,G;L	D,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1);a2:
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn7335(SB),$88-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	16(J),Y;A(Y)(H*1),Y;Q$-16,Y;A	Y,Y;A(Y)(H*1),Y;L	Y,Y;P	a1;B	·_consts+344(SB),I;A(I)(H*1),I;L	I,I;X	a0;Q$16,I;A(I)(H*1),I;B	·_consts+352(SB),O;A(H)(O*1),H;K	H,I;X	a3;a0:R	J,J;A$8521472,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a2
V
a1:F	24(Y),Z;A(Z)(H*1),N;Q$20,Y;A(Y)(H*1),S;R	I,I;A	I,O;A$64,W;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;A W,28a;A S,32a;M ·gcasmFwdFn7073(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn7493(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	N,N;X	a0;R	J,J;A$8989971,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;R	D,D
A D,r0+24(FP)
V
a0:
A	G,l1+12(FP)
B D,(c);M ·gcasmFwdFn11443(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;A	D,52a;A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn13459(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:B	32(G),G
A	l1+12(FP),H
A	H,H;A(G)(H*1),J;A	J,I;AB(G)(I*1);A	52a,D;F	64(D),I;A$23378320,(G)(I*1);F	56(D),I;A$776,(G)(I*1);F	48(D),I;A	J,(G)(I*1);A(G)(H*1),H;F	80(D),J;Q$-72,H;A	H,(G)(J*1)
A D,r0+24(FP)
V

TEXT ·Fn7585(SB),$56-8
E
B m+0(FP),D
B	32(D),G;B	·_consts+360(SB),H;A$0,(G)(H*1);B	·_consts+368(SB),H;A$0,(G)(H*1);B	·_consts+376(SB),H;A$0,(G)(H*1);B	·_consts+384(SB),H;A(G)(H*1),J;L	J,J;X	a0;B D,(c);A J,8a;M ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),H;j	·_consts+384(SB),H;A(H),H;T	a1;a0:B D,(c);M ·gcasmFwdFn11440(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a2;B	32(G),H;j	·_consts+384(SB),H;A	D,(H);A	D,H;B	G,D;a1:A	H,J;R	G,G;A$501,N;A	G,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn13253(SB)
B	m+0(FP),H
K	40(H),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn7686(SB),$48-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;L	G,G;X	a2;F	8(J),I;A(I)(H*1),H;L	H,H;P	a0;R	H,H;T	a5;a0:
A	J,l0+8(FP)
A	H,J;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;X	a1;R	H,H;T	a5;a1:
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),J
A	l2+16(FP),N
a2:L	N,N;X	a7;F	36(J),I;A(H)(I*1),I;L	I,I;P	a4;R	G,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn15433(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a6;L	D,D;P	a3;R	H,H;T	a5;a3:B	32(H),N;A	D,I;B	H,D;B	N,H
A	l2+16(FP),N
a4:Q$8,I;A(I)(H*1),J;A	N,G;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;AY	DL;U	DL,H;a5:A	H,D
A D,r0+24(FP)
V
a6:R	D,D
A D,r0+24(FP)
V
a7:A$1,D
A D,r0+24(FP)
V

TEXT ·Fn7688(SB),$56-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	J,J;X	a0
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	32(D),H;T	a2;a0:R	D,D
A D,r0+24(FP)
V
a1:A	I,J;a2:F	8(J),I;A(I)(H*1),I;L	I,I;X	a6;A	J,44a;A	I,J;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D
B	m+0(FP),H
B	32(H),I;L	D,D;X	a3;B	H,D
A	l1+12(FP),G
A	44a,J
A	l2+16(FP),N
B	I,H;T	a6;a3:A	44a,D;F	36(D),N;A(N)(I*1),N
A	l2+16(FP),G
L	G,G;X	a4;L	N,N;P	a5;a4:AE	G,N;L	N,N;X	a7
A	l1+12(FP),G
A	D,J
A	l2+16(FP),N
B	I,H
B	m+0(FP),D
T	a6;a5:Q$8,N;A(N)(I*1),J;B	H,D;B D,(c);A J,8a;A G,12a;M ·Fn37990(SB);C 16a,D;L	D,D;X	a8
B	m+0(FP),D
B	32(D),H
A	l1+12(FP),G
A	44a,J
A	l2+16(FP),N
a6:F	24(J),I;A(I)(H*1),I;L	I,I;P	a1;T	a0;a7:
A D,r0+24(FP)
V
a8:A	44a,D
A D,r0+24(FP)
V

TEXT ·Fn7703(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;Q$-32,G;A	G,36a;A	G,80(D);B D,(c);M ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	32a,G;F-12(G),I;A$9066992,(H)(I*1);F-16(G),I;A$8493721,(H)(I*1);Q$-16,G;A$2,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	32a,I;Q$-28,I;A$9066992,(H)(I*1);A	36a,G;A	G,I;A$8654724,(H)(I*1);A$2,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B D,(c);M ·gcasmFwdFn9008(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn11006(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:A	32a,D;A	D,80(G)
V

TEXT ·Fn7735(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,56a;F-16(N),I;A	I,80(D);B	·_consts+392(SB),O;U(H)(O*1),O;F	8(G),W;F-1(N),S;A	S,60a;F	28(J),Y;A	I,Z;F-1(N),d;L	O,O;A$2,O;A$3,g;t	g,O;A	O,(H)(W*1);u$1,(H)(S*1);A(H)(Y*1),J;A	d,(H)(Z*1);A$9136266,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;P	a0;B	32(H),D;A	60a,G;U(D)(G*1),G;B	·_consts+392(SB),J;u	CL,(D)(J*1);a0:A	56a,D;A	D,80(H)
V
a1:
V

TEXT ·Fn7746(SB),$24-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a1;F	16(J),D;A(D)(H*1),D;F	528(D),J;A(J)(H*1),J;F	532(D),I;A(I)(H*1),I;Q$536,D;A(D)(H*1),D;F	8(G),N;A	D,(H)(N*1);F	4(G),N;A	I,(H)(N*1);A	G,G;A	J,(H)(G*1);L$65280,D;X	a0;A	J,D;AB(H)(D*1);a0:
V
a1:
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a2
V
a2:
V

TEXT ·Fn7747(SB),$24-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a1;F	16(J),D;A(D)(H*1),D;F	544(D),J;A(J)(H*1),J;F	548(D),I;A(I)(H*1),I;Q$552,D;A(D)(H*1),D;F	8(G),N;A	D,(H)(N*1);F	4(G),N;A	I,(H)(N*1);A	G,G;A	J,(H)(G*1);L$65280,D;X	a0;A	J,D;AB(H)(D*1);a0:
V
a1:
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a2
V
a2:
V

TEXT ·Fn7748(SB),$24-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a1;F	16(J),D;A(D)(H*1),D;F	560(D),J;A(J)(H*1),J;F	564(D),I;A(I)(H*1),I;Q$568,D;A(D)(H*1),D;F	8(G),N;A	D,(H)(N*1);F	4(G),N;A	I,(H)(N*1);A	G,G;A	J,(H)(G*1);L$65280,D;X	a0;A	J,D;AB(H)(D*1);a0:
V
a1:
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a2
V
a2:
V

TEXT ·Fn7749(SB),$24-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a1;F	16(J),D;A(D)(H*1),D;F	576(D),J;A(J)(H*1),J;F	580(D),I;A(I)(H*1),I;Q$584,D;A(D)(H*1),D;F	8(G),N;A	D,(H)(N*1);F	4(G),N;A	I,(H)(N*1);A	G,G;A	J,(H)(G*1);L$65280,D;X	a0;A	J,D;AB(H)(D*1);a0:
V
a1:
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a2
V
a2:
V

TEXT ·Fn7752(SB),$24-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a1;F	16(J),D;A(D)(H*1),D;F	480(D),J;A(J)(H*1),J;F	484(D),I;A(I)(H*1),I;Q$488,D;A(D)(H*1),D;F	8(G),N;A	D,(H)(N*1);F	4(G),N;A	I,(H)(N*1);A	G,G;A	J,(H)(G*1);L$65280,D;X	a0;A	J,D;AB(H)(D*1);a0:
V
a1:
B	D,m+0(FP)
B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a2
V
a2:
V

TEXT ·Fn7816(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,48a;Q$-16,H;A	H,52a;A	H,80(D);A	N,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn7817(SB);B 16a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),I
A	l2+16(FP),J
F	56(J),O;A(I)(O*1),O;L	O,O;P	a2;Af-2147483648(D),O;B$-4294967297,W;f	W,O;AD	a0
A	l1+12(FP),G
A	G,G;A	D,(I)(G*1);T	a2;a0:A	52a,N;A	N,O;A$8482089,(I)(O*1);B	H,D;A$8635152,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn7818(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:
V
a2:A	48a,D;A	D,80(H)
V

TEXT ·Fn783(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;A	J,H;A(H)(G*1),J;A	J,32a;F	8(J),H;A(H)(G*1),H;L	H,H;X	a0;F	4(H),I;U(I)(G*1),I;AF$6,I;AI	a0;A	H,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a0;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G;A	32a,J;a0:F	32(J),H;U(H)(G*1),G;K	G,$1;X	a1;A	H,36a;Q$24,J;B D,(c);A J,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;P	a2;B	32(D),G;A	36a,H;A$0,(G)(H*1);A	32a,J;a1:B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a3;a2:
V
a3:
V

TEXT ·Fn7851(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	H,48a;Q$-16,H;A	H,52a;A	H,80(D);A	N,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn7817(SB);B 16a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),I
A	l2+16(FP),J
F	56(J),O;A(I)(O*1),O;L	O,O;P	a2;f	D,$65536;AD	a0;B	D,G;y$8,D;s$8,G;AE	G,D
A	l1+12(FP),G
A	G,G;AK	D,(I)(G*1);T	a2;a0:A	52a,N;A	N,O;A$8668030,(I)(O*1);B	H,D;A$8635152,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn7818(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:
V
a2:A	48a,D;A	D,80(H)
V

TEXT ·Fn786(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;F-24(I),O;A	O,O;A(H)(O*1),O;L	O,O;X	a2;Q$-20,I;A	I,I;A(I)(H*1),I;F	8(I),O;U(H)(O*1),O;L	O,O;X	a2;A	I,D;A(D)(H*1),D;L	D,D;P	a0;R	D,D;T	a1;a0:Q$144,D;w(H)(D*1),D;a1:F	8(G),J;A$4,(H)(J*1);A	G,G;C	D,D;B	D,(H)(G*1)
V
a2:R	J,J;A$9048336,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn802(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	G,32a;Q$-32,G;A	G,36a;A	G,80(D);B D,(c);M ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	32a,G;F-12(G),I;A$9066992,(H)(I*1);F-16(G),I;A$8467095,(H)(I*1);Q$-16,G;A$2,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),H;A	32a,I;Q$-28,I;A$24559936,(H)(I*1);A	36a,G;A	G,I;A$8405158,(H)(I*1);A$2,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B D,(c);M ·gcasmFwdFn9008(SB)
B	m+0(FP),D
K	40(D),$0;P	a0
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn11006(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:A	32a,D;A	D,80(G)
V

TEXT ·Fn8043(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;F-12(N),O;F-8(N),W;A	W,(H)(O*1);A	I,O;F-4(N),W;A	W,(H)(O*1);A$8391203,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;K	D,$-1;X	a1;B	32(H),O
A	l0+8(FP),W
Q$16,W;A(W)(O*1),G;A	60a,W;F-4(W),S;A(S)(O*1),N;Q$-8,W;A(W)(O*1),I;B	H,D;R	J,J;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn8044(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:A	60a,D;A	D,80(H)
V

TEXT ·Fn8067(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,64a;F-16(N),I;A	I,80(D);F-4(N),O;A	O,68a;A$0,(H)(O*1);F	28(J),O;A(O)(H*1),J;A	I,O;F-4(N),W;A	W,(H)(O*1);A$8391991,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;K	D,$-1;X	a1;B	32(H),W
A	l0+8(FP),S
Q$16,S;A(S)(W*1),G;A	68a,S;A(S)(W*1),O;Q$-56,G;B	H,D
A	l1+12(FP),J
A$8465830,N;A$6,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn8065(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:A	64a,D;A	D,80(H)
V

TEXT ·Fn8068(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,64a;F-16(N),I;A	I,80(D);F-4(N),O;A	O,68a;A$0,(H)(O*1);F	28(J),O;A(O)(H*1),J;A	I,O;F-4(N),W;A	W,(H)(O*1);A$8391991,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;K	D,$-1;X	a1;B	32(H),W
A	l0+8(FP),S
Q$16,S;A(S)(W*1),G;A	68a,S;A(S)(W*1),O;Q$-56,G;B	H,D
A	l1+12(FP),J
A$8465795,N;A$6,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn8065(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:A	64a,D;A	D,80(H)
V

TEXT ·Fn8077(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),G;F	28(J),H;A(G)(H*1),H;L	H,H;X	a0;B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;P	a5
V
a0:F	16(J),H;A(H)(G*1),J;A	J,40a;Q$-56,J;A	J,44a;B D,(c);A J,8a;M ·gcasmFwdFn8039(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a5;B	32(G),H;A	D,I;A	40a,N;Q$-36,N;A	N,N;A(N)(H*1),N;A(I)(H*1),J;K	N,$-1;X	a4;B	·_consts+400(SB),I;F(N)(N*2),N;y$2,N;Q(H)(I*1),N;F	20(J),I;F	8(J),O;U(O)(H*1),O;Q$4,N;A(I)(H*1),I;AF$2,O;AD	a2;L	I,I;X	a1;F	16(J),O;A(H)(O*1),O;Q$8,O;R	D,D;T	ac;a1:A	N,I;A$0,(H)(I*1);T	a6;a2:L	I,I;X	a3;F	16(J),O;A(H)(O*1),O;Q$8,O;R	D,D;T	a8;a3:A	N,I;A$0,(H)(I*1);T	a6;a4:B	G,D;A	44a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn8050(SB)
B	m+0(FP),H
K	40(H),$0;P	a5
V
a5:
V
a6:B	G,D;A	J,G;A	44a,J;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn8051(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a5
V
a7:Q$32,O;A	W,D;a8:A	O,W;U(W)(H*1),W;L	W,W;P	a9;F	1(D),W;K	I,W;P	a7;T	aa;a9:A	N,I;A	D,(H)(I*1);T	a6;aa:A	I,D;T	a9;ab:Q$16,O;A	W,D;ac:A	O,W;U(W)(H*1),W;L	W,W;P	a9;F	1(D),W;K	I,W;P	ab;T	aa

TEXT ·Fn8100(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F-36(J),H;A	H,H;A(H)(G*1),H;K	H,$-1;X	a3;B	·_consts+400(SB),I;A(G)(I*1),I;F(H)(H*2),N;F(I)(N*4),O;A	O,O;A(O)(G*1),W;F-1(W),S;K	S,$-3;AH	a0;Q$10,W;U(W)(G*1),S;K	S,$255;X	a0;AG	S;u	R10B,(G)(W*1);a0:A$0,(G)(O*1);F(I)(N*4),I;F	8(I),I;A	I,I;A(I)(G*1),I;K	I,H;X	a1;A	H,32a;A	N,36a;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn13277(SB)
B	m+0(FP),D
B	32(D),G;A	32a,H
A	l0+8(FP),J
A	36a,N;a1:B	·_consts+408(SB),I;A(I)(G*1),O;AG	O;K	H,O;P	a3;L	H,H;X	a2;B	·_consts+400(SB),O;A(G)(O*1),O;F(O)(N*4),N;F-12(N),N;T	a9;a2:R	H,H;T	a7;a3:F-40(J),H;A	H,H;A(H)(G*1),H;L	H,H;X	a4;F	4(H),I;U(I)(G*1),I;AF$6,I;AI	a4;A	H,I;A(I)(G*1),N;F-1(N),O;A	O,(G)(I*1);K	N,$1;P	a4;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn13315(SB)
B	m+0(FP),D
K	40(D),$0;P	a5
A	l0+8(FP),J
a4:B D,(c);A J,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),D
K	40(D),$0;P	a5
A	l0+8(FP),J
Q$-56,J;B D,(c);A J,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),G
K	40(G),$0;X	a6;a5:
V
a6:
V
a7:A	H,(G)(I*1);T	a3;a8:AG	H;Q$-12,N;a9:A	N,O;A(G)(O*1),O;L	O,O;P	a7;K	H,$1;P	a8;R	H,H;T	a7

TEXT ·Fn8102(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
F	48(J),G;j	32(D),G;A(G),J;A	J,48a;Q$-56,J;A	J,44a;B D,(c);A J,8a;M ·gcasmFwdFn8039(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H;A	D,I;A	48a,N;Q$-36,N;A	N,N;A(N)(H*1),O;A(I)(H*1),J;K	O,$-1;P	a0;A	J,52a;B	N,56a;B	G,D;A	44a,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn8050(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),H;B	56a,G;A(G)(H*1),O;A	52a,J;a0:B	·_consts+400(SB),G;F	20(J),I;F(O)(O*2),N;y$2,N;Q(H)(G*1),N;F	4(N),G;A	G,G;F	8(J),N;A(N)(H*1),N;r$4,N;A(I)(H*1),I;A(H)(G*1),G;L	N,N;P	a1;K	G,I;AD	a7;F	16(J),O;A	G,W;y$5,W;Q(H)(O*1),W;F	8(W),O;T	ab;a1:K	G,I;AD	a2;F	16(J),O;A	G,W;y$4,W;Q(H)(O*1),W;F	8(W),O;T	a6;a2:A$3,D;T	a4;a3:R	D,D
A D,r0+16(FP)
V
a4:K	D,$3;A$0,D;A$-1,G;AQ	G,D
A D,r0+16(FP)
V
a5:Q$16,O;a6:A	O,W;U(W)(H*1),W;L	W,W;P	a7;AB	G;K	I,G;P	a5;A$3,D;T	a4;a7:K	G,I;A$2,O;A$3,W;CMOVLCC	W,O;L	N,N;X	a8;A	O,D;T	a4;a8:K	G,I;AI	a9;A	O,D;T	a4;a9:Q$16,J;y$5,G;Q(H)(J*1),G;Q$24,G;A(H)(G*1),G;L	G,G;A$2,D;A$1,G;t	G,D;T	a4;aa:Q$32,O;ab:A	O,W;U(W)(H*1),W;L	W,W;P	a7;AB	G;K	I,G;P	aa;A$3,D;T	a4

TEXT ·Fn8151(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,64a;F-16(N),I;A	I,80(D);F	16(J),O;B	·_consts+416(SB),W;A(W)(H*1),W;F-4(N),S;A	S,68a;F	28(J),Y;A	I,Z;F-4(N),d;A(O)(H*1),O;A	O,60a;A	W,(H)(S*1);A(Y)(H*1),J;A	d,(H)(Z*1);A$9320220,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;K	D,$-1;X	a0;B	32(H),D;A	68a,G;A(G)(D*1),G;A	60a,J;Q$-4136,J;A	J,J;A	G,(D)(J*1);a0:A	64a,D;A	D,80(H)
V
a1:
V

TEXT ·Fn8152(SB),$80-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,64a;F-16(N),I;A	I,80(D);F	16(J),O;B	·_consts+424(SB),W;A(W)(H*1),W;F-4(N),S;A	S,68a;F	28(J),Y;A	I,Z;F-4(N),d;A(O)(H*1),O;A	O,60a;A	W,(H)(S*1);A(Y)(H*1),J;A	d,(H)(Z*1);A$9320220,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a1;K	D,$-1;X	a0;B	32(H),D;A	68a,G;A(G)(D*1),G;A	60a,J;Q$-4132,J;A	J,J;A	G,(D)(J*1);a0:A	64a,D;A	D,80(H)
V
a1:
V

TEXT ·Fn8160(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	16(J),O;F	28(J),W;A(W)(H*1),J;A	I,W;F-8(N),S;A(O)(H*1),O;A	O,56a;A	S,(H)(W*1);A$8805266,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;K	D,$-1;X	a0;B	32(H),D;A	56a,G;Q$-4144,G;A	60a,J;F-8(J),I;B(I)(D*1),I;A	G,G;B(G)(D*1),N;r$32752,I;Aw$-32753,N;Ah	N,I;B	I,(D)(G*1);T	a1;a0:A	60a,J;a1:A	J,80(H)
V
a2:
V

TEXT ·Fn8204(SB),$80-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,60a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;As	G;s$30,G;r$1,G;l	G,H;y$4,H;F	4216(H),J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,56a;B	32(G),H;B	H,64a;A	D,J;A$116,N;B	G,D;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;M Hp19(SB);B	·_consts+416(SB),H;B	64a,I;A(H)(I*1),H;A	56a,J;F	32(J),O;A	H,(I)(O*1);B	·_consts+424(SB),H;A(H)(I*1),H;F	36(J),O;A	H,(I)(O*1);Q$4168,J;A	J,52a
B	m+0(FP),D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),G;B	·_consts+432(SB),H;A	56a,J;Q	J,H;A$0,(G)(H*1);A	60a,H;A(H)(G*1),H;L	H,H;X	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AF$1,N;AD	a0;F	216(I),N;A(N)(G*1),N;L	N,N;P	a1;a0:F	32(I),N;T	a2;a1:B	·_consts+40(SB),O;A(O)(G*1),O;Q	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	H,O;y$4,H;A	I,I;U(I)(G*1),I;Q$4200,J;Q	N,H;K	I,$1;P	ab;A	O,I;r$3,O;L	O,O;P	a9;T	a5;a3:R	D,D
A D,r0+16(FP)
V
a4:A	52a,D
A D,r0+16(FP)
V
a5:AG	I;r$268435455,I;K	I,$3;AD	a7;T	a4;a6:Q$64,J;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(J),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	J,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(J),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(J),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(J),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(J),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(J),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(J),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,H;P	a6;T	a4;a8:AG	O;a9:F	8(N),W;B(W)(G*1),W;F	8(J),S;B	W,(G)(S*1);A	N,W;B(W)(G*1),W;A	J,S;B	W,(G)(S*1);Q$16,J;Q$16,N;K	O,$1;P	a8;T	a5;aa:Q$16,J;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),W;A	W,W;A(W)(G*1),W;F	8(J),S;A	S,S;A	W,(G)(S*1);F	4(J),S;A	S,S;A	I,(G)(S*1);A	J,I;A	O,(G)(I*1);L$65280,W;X	ac;A	O,I;AB(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(J),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,H;P	aa;T	a4

TEXT ·Fn8270(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	80(D),N;A	N,60a;F-16(N),I;A	I,80(D);F	28(J),O;A(O)(H*1),J;F-12(N),O;F-8(N),W;A	W,(H)(O*1);A	I,O;F-4(N),W;A	W,(H)(O*1);A$8391203,G;A	I,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a0;K	D,$-1;X	a1;B	32(H),I
A	l0+8(FP),O
Q$16,O;A(O)(I*1),J;A	60a,O;F-4(O),W;A(W)(I*1),G;Q$-8,O;A(O)(I*1),N;Q$-32,J;B	H,D;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn8271(SB)
B	m+0(FP),H
K	40(H),$0;X	a1;a0:
V
a1:A	60a,D;A	D,80(H)
V

TEXT ·Fn8329(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	N,N;X	a0;R	J,J;A$8989971,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;R	D,D
A D,r0+24(FP)
V
a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
B D,(c);M ·gcasmFwdFn11444(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;A	D,52a;A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn13459(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:B	32(G),G
A	l1+12(FP),H
A	H,H;A(G)(H*1),H;A	H,J;AB(G)(J*1);A	52a,D;F	80(D),J
A	l0+8(FP),I
A	I,(G)(J*1);F	64(D),J;A$23407904,(G)(J*1);F	96(D),J;A$0,(G)(J*1);F	56(D),J;A$776,(G)(J*1);F	48(D),J;A	H,(G)(J*1)
A D,r0+24(FP)
V

TEXT ·Fn8334(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);L	N,N;X	a0;R	J,J;A$8989971,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a1;R	D,D
A D,r0+24(FP)
V
a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
B D,(c);M ·gcasmFwdFn11444(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;P	a1;A	D,52a;A	D,J;B	G,D;B D,(c);A J,8a;M ·gcasmFwdFn13459(SB)
B	m+0(FP),G
K	40(G),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:B	32(G),G
A	l1+12(FP),H
A	H,H;A(G)(H*1),H;A	H,J;AB(G)(J*1);A	52a,D;F	80(D),J
A	l0+8(FP),I
A	I,(G)(J*1);F	64(D),J;A$23408800,(G)(J*1);F	96(D),J;A$0,(G)(J*1);F	56(D),J;A$776,(G)(J*1);F	48(D),J;A	H,(G)(J*1)
A D,r0+24(FP)
V

TEXT ·Fn8343(SB),$64-12
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;F	48(J),I;A(I)(H*1),I;Q$-16,I;A	I,I;A(I)(H*1),I;F	20(I),O;A(O)(H*1),O;AF$0,O;AD	a0;A$9477748,G;T	a1;a0:AF$1,O;AD	a2;A$9478948,G;a1:B	·_consts+440(SB),I;A(I)(H*1),J;R	N,N;B D,(c);A J,8a;A G,12a;B N,16a;M ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3
V
a2:
A	J,l0+8(FP)
F	48(J),N;A	I,J;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn8297(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;P	a3
A	l0+8(FP),J
B D,(c);A J,8a;M ·gcasmFwdFn13434(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn839(SB),$88-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
B	32(D),H;B	·_consts+8(SB),W;B(H)(W*1),S;An	S,S;P	a0;L	N,N;A$16384,S;t	N,S;A	S,S;B	S,(H)(W*1);a0:
B	D,m+0(FP)
B	·_consts+16(SB),W;u$1,(H)(W*1);A	I,O;A	N,I;A$445,N;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn10974(SB);C 32a,D
B	m+0(FP),H
K	40(H),$0;P	a1;L	D,D;X	a3;A	D,76a;B	H,D;A$1,J;A$136,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),I;F	36(D),N;A$435,(I)(N*1);F	32(D),N;A$436,(I)(N*1);A	76a,J;A	D,G;B	H,D;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn10979(SB)
B	m+0(FP),H
K	40(H),$0;X	a2;a1:R	D,D
A D,r0+24(FP)
V
a2:A	76a,D;a3:
A D,r0+24(FP)
V

TEXT ·Fn840(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;B	·_consts+24(SB),O;A(H)(O*1),O;L	O,O;P	a0;R	H,H;T	a1;a0:B	·_consts+32(SB),O;A(H)(O*1),H;a1:L	H,H;AW	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A$8738873,N;A$23,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn10981(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;X	a2;A$-1,D;T	a8;a2:B	H,D
A	l0+8(FP),J
A	l1+12(FP),G
A$8663255,N;A$12,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn10981(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;X	a3;A$-1,D;T	a8;a3:B	H,D
A	l0+8(FP),J
A	l1+12(FP),G
A$8663328,N;A$17,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn10981(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a5;L	D,D;X	a4;A$-1,D;T	a8;a4:B	H,D
A	l0+8(FP),J
A	l1+12(FP),G
A$8658363,N;A$12,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn10981(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;X	a6;a5:R	D,D
A D,r0+16(FP)
V
a6:L	D,D;X	a7;A$-1,D;T	a8;a7:R	D,D;a8:
A D,r0+16(FP)
V

TEXT ·Fn8514(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;B	·_consts+448(SB),I;A(H)(I*1),I;L	I,I;P	a2;L	G,G;X	a0;F	8(G),I;U(I)(H*1),I;K	I,$8;P	a0;F-16(J),I;A	I,I;U(H)(I*1),I;AF$1,I;AD	a1;a0:B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13566(SB)
B	m+0(FP),H
K	40(H),$0;P	a3
V
a1:A	G,I;A(H)(I*1),G;Q$-88,J;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn8470(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a3
V
a2:R	J,J;A$9035678,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn859(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	4(J),I;A(I)(H*1),J;L	G,G;X	a3;A	J,48a;A	J,I;A(I)(H*1),N;L	N,N;P	a0;A$-1,G;T	a1;a0:B	I,56a;A	N,J;B D,(c);A J,8a;M ·gcasmFwdFn15025(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a4;B	32(G),H;B	56a,I;A$0,(H)(I*1);A	48a,J;A	D,G
B	m+0(FP),D
a1:A	G,44a;F	4(J),I;A(I)(H*1),H;L	H,H;X	a2;A	I,52a;A	H,J;A$3,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11207(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;P	a4;B	32(D),G;A	52a,H;A$0,(G)(H*1);A	48a,J;a2:B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;P	a4;A	44a,D
A D,r0+16(FP)
V
a3:B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:R	D,D
A D,r0+16(FP)
V
a5:A$-1,D
A D,r0+16(FP)
V

TEXT ·Fn862(SB),$32-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),I
A	80(D),O;A	96(D),W;A	O,S;l	W,O;B	32(D),W;K	O,$65536;AC	a0;M Hp1(SB);T	a6;a0:F-32(S),O;A	O,80(D);K	G,$6;X	a1;K	G,$11;P	a2;a1:F	4(J),O;A(O)(W*1),O;Q$4,O;A(O)(W*1),J;A	J,O;A(O)(W*1),O;Q$32,O;j	W,O;C(O),O;B	64(D),W;f	W,O;v	a5;B	56(D),W;n$4,O;B(W)(O*1),S;B	8(W)(O*1),H;B	Ty4(SB),O;f	S,O;P	a4
B	D,m+0(FP)
B(H),O;M	O
B	m+0(FP),O
K	40(O),$0;X	a3;R	D,D
A D,r0+24(FP)
V
a2:B	D,O;A$-2,D;a3:Q$32,80(O)
A D,r0+24(FP)
V
a4:B	S,D;B	O,J;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:AA	D,D;T	a6

TEXT ·Fn871(SB),$64-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
C l3+24(FP),I
q	AL,(D);L	G,G;P	a0;A$-1,D;T	a2;a0:B	32(D),H;Q$8,G;A(G)(H*1),J;L	J,J;P	a1;A$-1,D;T	a2;a1:
B	D,m+0(FP)
A	J,52a;B D,(c);A J,8a;M ·gcasmFwdFn14996(SB);C 16a,D;L	D,D;P	a3
B	m+0(FP),G
B	32(G),G;A	52a,H;F	4(H),J;A$0,(G)(J*1);F	77(H),J;u$1,(G)(J*1);F	56(H),J;A(J)(G*1),J;A	H,I;A	J,(G)(I*1);F	64(H),J;B(G)(J*1),J;Q$12,H;B	J,(G)(H*1);R	D,D;a2:
A D,r0+32(FP)
V
a3:
B	m+0(FP),D
R	J,J;A$2,G;A$8892041,N;A	J,I;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn10898(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;A$-1,D
A D,r0+32(FP)
V
a4:R	D,D
A D,r0+32(FP)
V

TEXT ·Fn8735(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;X	a1;B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a0
V
a0:
V
a1:
A	G,l1+12(FP)
B	·_consts+456(SB),I;A(I)(H*1),J;A$8827380,G;A$12,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13251(SB);C 24a,D
B	m+0(FP),H
B	32(H),H;L	D,D;P	a2;R	D,D;T	a3;a2:A	D,D;A(D)(H*1),D;Q$20,D;A	D,D;A(D)(H*1),D;B	·_consts+464(SB),G;A(G)(H*1),G;L	D,D;P	a3;A	G,D;a3:L	D,D;X	a5
A	l1+12(FP),G
A	G,J;A	D,(H)(J*1);F	4(D),J;U(H)(J*1),J;AF$6,J;AD	a4;F	8(G),D;A$6,(H)(D*1)
V
a4:A	D,D;AB(H)(D*1);F	8(G),D;A$262,(H)(D*1)
V
a5:
A	l1+12(FP),D
Q$8,D;A$2,(H)(D*1)
V

TEXT ·Fn8893(SB),$32-36
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B l2+16(FP),N
C l3+24(FP),I
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a7;a0:B	32(D),I;F-32(O),N;A	N,80(D);F	8(G),N;A(N)(I*1),N;F	140(N),O;A$0,(I)(O*1);A	N,N;A(N)(I*1),J;L	J,J;X	a2;F	8(J),N;A(N)(I*1),I;L	I,I;X	a2;B	64(D),N;C	I,I;f	N,I;v	a6;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),H;B	Ty2(SB),I;f	O,I;P	a5
B	D,m+0(FP)
B(H),G;M	G
B	m+0(FP),G
K	40(G),$0;P	a4;L	D,D;X	a1;B	G,D;A$-1,G;T	a3;a1:B	G,D;a2:R	G,G;a3:Q$32,80(D);A	G,D
A D,r0+32(FP)
V
a4:R	D,D
A D,r0+32(FP)
V
a5:B	O,D;B	I,J;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:AA	D,D;T	a7

TEXT ·Fn9047(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),G;F-24(G),I;A	I,I;U(I)(H*1),I;K	I,$1;P	a0;F-16(G),I;A	I,I;A(H)(I*1),J;L	J,J;X	a0;Q$-56,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn9028(SB)
B	m+0(FP),H
K	40(H),$0;P	a4;T	a1;a0:F-23(G),I;A	I,I;U(I)(H*1),I;L	I,I;X	a2;a1:
V
a2:B	·_consts+472(SB),I;A(I)(H*1),J;A$8667612,G;R	N,N;B D,(c);A J,8a;A G,12a;B N,16a;M ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a4
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn9214(SB),$72-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;j	·_consts+480(SB),H;A(H),N;R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13505(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;P	a4;B	32(H),O;B	·_consts+488(SB),W;A(W)(O*1),N;B	·_consts+496(SB),W;A(W)(O*1),I;B	H,D
A	l0+8(FP),J
R	G,G;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;M ·gcasmFwdFn13506(SB);C 24a,D
B	m+0(FP),H
K	40(H),$0;P	a2;L	D,D;P	a0;R	D,D;T	a4;a0:B	32(H),G;F	116(D),J;A	J,60a;A(J)(G*1),I;L	I,I;X	a1;Q$20,I;A(I)(G*1),G;L	G,G;X	a1;A	G,D;T	a4;a1:B	H,D;B D,(c);M ·gcasmFwdFn11243(SB);C 8a,D
B	m+0(FP),G
K	40(G),$0;X	a3;a2:R	D,D
A D,r0+16(FP)
V
a3:B	32(G),G;F	24(D),H;A(H)(G*1),H;A	60a,J;A	H,(G)(J*1);a4:
A D,r0+16(FP)
V

TEXT ·Fn928(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;A	J,I;F	8(J),N;A(N)(H*1),O;F	4(J),W;A(H)(W*1),S;A(I)(H*1),J;K	S,O;P	a0
B	D,m+0(FP)
A	G,l1+12(FP)
B	I,48a;A	N,44a;F(O)(O*1),I;A	I,(H)(W*1);y$3,O;A	O,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11463(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;P	a1;B	32(H),H;B	48a,G;A	D,(H)(G*1);A	44a,G;A(G)(H*1),O;A	G,N;A	D,J
A	l1+12(FP),G
a0:F	1(O),D;A	D,(H)(N*1);F(J)(O*4),D;A	D,D;A	G,(H)(D*1)
V
a1:
V

TEXT ·Fn935(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
B	32(D),G;F	24(J),H;A	H,52a;A(H)(G*1),H;F	16(J),I;A(I)(G*1),G;As	G;s$30,G;r$1,G;l	G,H;y$4,H;F	144(H),J;B D,(c);A J,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
K	40(G),$0;P	a3;A	D,48a;F	96(D),J;A	J,44a;B	G,D
A	l0+8(FP),G
B D,(c);A J,8a;A G,12a;M ·Fn13598(SB)
B	m+0(FP),H
K	40(H),$0;P	a3;B	32(H),G;A	48a,H;F	120(H),J;A$0,(G)(J*1);A	52a,J;A(J)(G*1),J;L	J,J;X	a4
A	l0+8(FP),I
F	19(I),N;U(N)(G*1),N;AF$1,N;AD	a0;F	216(I),N;A(N)(G*1),N;L	N,N;P	a1;a0:F	32(I),N;T	a2;a1:B	·_consts+40(SB),O;A(O)(G*1),O;Q	N,O;A	O,O;A(O)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	J,O;y$4,J;A	I,I;U(I)(G*1),I;F	128(H),W;Q	N,J;K	I,$1;P	ab;A	O,I;r$3,O;L	O,O;P	a9;T	a5;a3:R	D,D
A D,r0+16(FP)
V
a4:F	116(H),J;A$27970192,(G)(J*1);F	48(H),J;B$0,(G)(J*1);F	28(H),J;B$0,(G)(J*1);A	H,H;AK$0,(G)(H*1);A	44a,D
A D,r0+16(FP)
V
a5:AG	I;r$268435455,I;K	I,$3;AD	a7;T	a4;a6:Q$64,W;A	I,N;a7:F	8(N),I;B(I)(G*1),I;F	8(W),O;B	I,(G)(O*1);A	N,I;B(I)(G*1),I;A	W,O;B	I,(G)(O*1);F	24(N),I;A	I,I;B(I)(G*1),I;F	24(W),O;A	O,O;B	I,(G)(O*1);F	16(N),I;A	I,I;B(I)(G*1),I;F	16(W),O;A	O,O;B	I,(G)(O*1);F	40(N),I;A	I,I;B(I)(G*1),I;F	40(W),O;A	O,O;B	I,(G)(O*1);F	32(N),I;A	I,I;B(I)(G*1),I;F	32(W),O;A	O,O;B	I,(G)(O*1);F	48(N),I;A	I,I;B(I)(G*1),I;F	48(W),O;A	O,O;B	I,(G)(O*1);F	56(N),I;A	I,I;B(I)(G*1),I;F	56(W),O;A	O,O;B	I,(G)(O*1);F	64(N),I;K	I,J;P	a6;T	a4;a8:AG	O;a9:F	8(N),S;B(S)(G*1),S;F	8(W),Y;B	S,(G)(Y*1);A	N,S;B(S)(G*1),S;A	W,Y;B	S,(G)(Y*1);Q$16,W;Q$16,N;K	O,$1;P	a8;T	a5;aa:Q$16,W;A	I,N;ab:F	4(N),I;A	I,I;A(I)(G*1),I;A	N,O;A(O)(G*1),O;F	8(N),S;A	S,S;A(S)(G*1),S;F	8(W),Y;A	Y,Y;A	S,(G)(Y*1);F	4(W),Y;A	Y,Y;A	I,(G)(Y*1);A	W,I;A	O,(G)(I*1);L$65280,S;X	ac;A	O,I;AB(G)(I*1);ac:F	12(N),I;A	I,I;A(I)(G*1),I;F	12(W),O;A	O,O;A	I,(G)(O*1);F	16(N),I;K	I,J;P	aa;T	a4

TEXT ·Fn9368(SB),$72-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;K	I,$1;P	a2;F	56(J),I;U(H)(I*1),I;Q$48,J;K	I,$5;P	a0;A	J,D;z(H)(D*1),X0;T	a1;a0:
A	G,l1+12(FP)
B D,(c);A J,8a;M ·gcasmFwdFn13654(SB);z 16a,X0
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H
A	l1+12(FP),G
a1:F	8(G),D;A$5,(H)(D*1);A	G,D;z	X0,(H)(D*1)
V
a2:A$1,J;A	J,G;B D,(c);A J,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;P	a3;A$1,J;R	G,G;A	G,N;A	G,I;A	G,O;B D,(c);A J,8a;A G,12a;A N,16a;A I,20a;A O,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),H
K	40(H),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn945(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a2;F	16(J),I;A(H)(I*1),J;F-96(J),I;A	I,O;w(O)(H*1),O;L	O,O;X	a1;F-32(J),N;A	N,N;w(N)(H*1),N;L	N,N;P	a0
A	G,l1+12(FP)
A	J,52a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn946(SB)
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H
A	l1+12(FP),G
A	52a,J;a0:F-24(J),D;A	D,D;B(H)(D*1),D;F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1)
V
a1:R	J,J;A$8641966,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a3
V
a2:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn947(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a2;F	16(J),I;A(H)(I*1),J;F-96(J),I;A	I,O;w(O)(H*1),O;L	O,O;X	a1;F-32(J),N;A	N,N;w(N)(H*1),N;L	N,N;P	a0
A	G,l1+12(FP)
A	J,52a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn946(SB)
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H
A	l1+12(FP),G
A	52a,J;a0:F-16(J),D;A	D,D;A(H)(D*1),D;F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1)
V
a1:R	J,J;A$8641966,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a3
V
a2:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn948(SB),$64-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(H)(I*1),I;L	I,I;P	a2;F	16(J),I;A(H)(I*1),J;F-96(J),I;A	I,O;w(O)(H*1),O;L	O,O;X	a1;F-32(J),N;A	N,N;w(N)(H*1),N;L	N,N;P	a0
A	G,l1+12(FP)
A	J,52a;A	I,J;B D,(c);A J,8a;M ·gcasmFwdFn946(SB)
B	m+0(FP),G
K	40(G),$0;P	a3;B	32(G),H
A	l1+12(FP),G
A	52a,J;a0:F-8(J),D;A	D,D;B(H)(D*1),D;F	8(G),J;A$4,(H)(J*1);A	G,G;B	D,(H)(G*1)
V
a1:R	J,J;A$8641966,G;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a3
V
a2:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a4;a3:
V
a4:
V

TEXT ·Fn9520(SB),$48-12
E
B m+0(FP),D
C l0+8(FP),J
q	AL,(D);B D,(c);A J,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G
A	l0+8(FP),H
Q$-4,H;A	H,H;A(H)(G*1),I;L	I,I;X	a1;F	8(I),N;A(N)(G*1),O;F-1(O),W;A	W,(G)(N*1);K	O,$1;P	a1;B	H,32a;F	4(I),H;A(H)(G*1),J;B D,(c);A J,8a;M ·Fn14434(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;B	32a,H;A(H)(G*1),H;Q$4,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;B	32a,H;A(G)(H*1),H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn14746(SB)
B	m+0(FP),D
K	40(D),$0;P	a0;B	32(D),G;B	32a,H;A(H)(G*1),J;B D,(c);A J,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
K	40(G),$0;X	a1;a0:
V
a1:
V

TEXT ·Fn9559(SB),$56-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),H;F	28(J),I;A(I)(H*1),I;L	I,I;P	a3;F	16(J),I;A(I)(H*1),I;F-4(I),O;A	O,O;A(O)(H*1),O;L	O,O;X	a1;F-8(I),W;A	W,W;A(W)(H*1),W;Q$12,O;A(O)(H*1),O;K	O,W;X	a0;A$9047372,G;T	a2;a0:F-16(I),D;A	D,D;A(D)(H*1),D;Q$12,D;A(D)(H*1),D;Q$8,G;L	D,D;A$2,D;A$3,J;t	J,D;A	D,(H)(G*1)
V
a1:A$9022647,G;a2:R	J,J;A	J,N;B D,(c);A J,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),H
K	40(H),$0;P	a4
V
a3:B D,(c);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
K	40(G),$0;X	a5;a4:
V
a5:
V

TEXT ·Fn9756(SB),$0-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
B	32(D),D;A	J,H;U(D)(H*1),I;K	I,$1;P	a0;AB	J;U(D)(J*1),J;T	a2;a0:K	I,$2;P	a1;F	2(J),I;U(D)(I*1),I;F	1(J),N;U(D)(N*1),N;Q	N,N;F(N)(N*4),N;F(N)(I*1),J;T	a2;a1:K	I,$3;P	a3;F	3(J),I;U(I)(D*1),I;F	2(J),N;U(D)(N*1),N;F	1(J),O;U(D)(O*1),O;Q	N,N;F(N)(N*4),N;Al$100,O,O;Q	O,N;F(N)(I*1),J;a2:A	G,G;u	BL,(D)(G*1);a3:u$0,(D)(H*1)
V

TEXT ·Fn9884(SB),$64-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A$20,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,52a
B	m+0(FP),G
B	32(G),H;F	16(D),I;A$0,(H)(I*1);F	8(D),I;A$0,(H)(I*1);F	4(D),I
A	l1+12(FP),N
A	N,(H)(I*1);F	12(D),I
A	l0+8(FP),J
A	J,(H)(I*1);A	J,H;y$2,H;B	G,D;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	52a,G;A	G,H
B	m+0(FP),I
j	32(I),H;A	D,(H)
A	l0+8(FP),H
L	H,H;AN	a2;a0:A	G,D
A D,r0+16(FP)
V
a1:AG	H;F	4(I),D;B	G,I;a2:A	H,44a;A	D,48a;B	I,D;A$16,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;F	8(D),I;A$7674,(H)(I*1);F	12(D),I;A$0,(H)(I*1);A	D,I;B$0,(H)(I*1);A	48a,I;A	I,N;A	D,(H)(N*1);A	44a,H;K	H,$1;P	a1;A	52a,G;T	a0

TEXT ·Fn9886(SB),$64-28
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
C l2+16(FP),N
q	AL,(D);A$20,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,52a
B	m+0(FP),G
B	32(G),H;F	16(D),I;A$0,(H)(I*1);F	4(D),I
A	l1+12(FP),N
A	N,(H)(I*1);F	12(D),I
A	l0+8(FP),J
A	J,(H)(I*1);A	J,H;y$2,H;B	G,D;A	H,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	52a,I;A	I,N;A	D,(H)(N*1)
A	l0+8(FP),N
L	N,N;AN	a2;a0:F	8(I),G
A	l2+16(FP),J
A	J,(H)(G*1);A	I,D
A D,r0+24(FP)
V
a1:AG	N;F	4(I),D;a2:A	N,44a;A	D,48a;B	G,D;A$16,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;F	8(D),I;A$7674,(H)(I*1);F	12(D),I;A$0,(H)(I*1);A	D,I;B$0,(H)(I*1);A	48a,I;A	I,N;A	D,(H)(N*1);A	44a,N;K	N,$1;P	a1;A	52a,I;T	a0

TEXT ·Fn9915(SB),$48-16
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
q	AL,(D);A$8,J;B D,(c);A J,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;F	4(D),H;A$0,(G)(H*1);A	D,H
A	l1+12(FP),I
A	I,(G)(H*1);B	·_consts+504(SB),H;A(H)(G*1),H;A	H,I;A(G)(I*1),I
A	l0+8(FP),N
K	I,N;v	a0;Q$4,H;A	N,J;s$3,N;Q(G)(H*1),N;A	N,H;U(G)(H*1),H;A	J,I;r$7,J;B	G,N;B	J,G;A$1,O;y	G,O;r	H,O;T	a1;a0:A	N,I;B	G,N;R	O,O;a1:L	O,O;X	a2;B	·_consts+512(SB),G;F(G)(I*4),G;A	G,G;A(N)(G*1),H;L	H,H;P	a4;A	D,(N)(G*1)
V
a2:M Hp1(SB);a3:AA	D,D;T	a3;a4:F	4(H),G;A(G)(N*1),H;L	H,H;P	a4;A	D,(N)(G*1)
V

TEXT ·Fn9916(SB),$32-20
E
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),G
A	80(D),I;A	96(D),N;A	I,O;l	N,I;K	I,$65536;AC	a0;M Hp1(SB);T	a9;a0:B	32(D),I;F-32(O),N;A	N,80(D);B	·_consts+504(SB),N;A(N)(I*1),N;A	N,O;A(I)(O*1),O;K	O,J;v	a1;Q$4,N;A	J,O;s$3,J;Q(I)(N*1),J;A	J,N;U(I)(N*1),N;A	O,W;r$7,O;A	G,H;B	O,G;A$1,S;y	G,S;r	N,S;T	a2;a1:A	G,H;A	J,W;R	S,S;a2:L	S,S;P	a3;A$2,G;T	a6;a3:B	·_consts+520(SB),N;F(N)(W*4),N;A	N,N;A(I)(N*1),I;L	I,I;X	a4;B	64(D),N;C	I,I;f	N,I;v	a8;B	56(D),N;n$4,I;B(N)(I*1),O;B	8(N)(I*1),I;B	Ty2(SB),J;f	O,J;P	a7
B	D,m+0(FP)
B(I),G;A	H,J;B	I,H;M	G
B	m+0(FP),G
K	40(G),$0;X	a5;R	D,D
A D,r0+16(FP)
V
a4:B	D,G;A$2,D;a5:A	D,H;B	G,D;A	H,G;a6:Q$32,80(D);A	G,D
A D,r0+16(FP)
V
a7:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:AA	D,D;T	a9

DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_fff0000000000000+0(SB)/8,$0xfff0000000000000
GLOBL ·gcf64_fff0000000000000(SB),RODATA|NOPTR,$8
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
DATA ·gcf64_3fc3333333333333+0(SB)/8,$0x3fc3333333333333
GLOBL ·gcf64_3fc3333333333333(SB),RODATA|NOPTR,$8
DATA ·gcf64_43846a3eddf8cd80+0(SB)/8,$0x43846a3eddf8cd80
GLOBL ·gcf64_43846a3eddf8cd80(SB),RODATA|NOPTR,$8
DATA ·gcf64_c384763b62073280+0(SB)/8,$0xc384763b62073280
GLOBL ·gcf64_c384763b62073280(SB),RODATA|NOPTR,$8
DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn25799_jtpc(SB),NOSPLIT,$0-8
Af ·Fn25799(SB),D
B D,ret+0(FP)
V
