//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp0 ·gcasmH0
#define Hp1 ·gcasmH1
#define Hp10 ·gcasmH10
#define Hp219 ·gcasmH219
#define Hp236 ·gcasmH236
#define Hp55 ·gcasmH55
#define Popcnt runtime·x86HasPOPCNT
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
#define E LEAL
#define F DX
#define G SI
#define H CX
#define I NO_LOCAL_POINTERS
#define J BX
#define K CMPL
#define L TESTL
#define M DI
#define N R8
#define O CALL
#define P R10
#define Q XORL
#define R ADDL
#define S R9
#define T JNE
#define U JMP
#define V R11
#define W MOVBLZX
#define X R12
#define Y JEQ
#define Z R13
#define c RET
#define d R15
#define f SP
#define g CMPQ
#define j ADDQ
#define k SUBL
#define l MOVWLZX
#define n ADJSP
#define q INCL
#define r ANDL
#define s SHLQ
#define t BYTE
#define u CMOVLNE
#define v SHRL
#define w JLS
#define y SHLL
#define z DECL
#define AA MOVBQSX
#define AB MOVB
#define AC TESTB
#define AD JGE
#define AE IMULL
#define AF MOVSD
#define AG ROLL
#define AH JCS
#define AI MOVW
#define AJ LEAQ
#define AK XCHGL
#define AM CMOVLGT
#define AN BTL
#define AO JCC
#define AP IMULQ
#define AQ UCOMISD
#define AR MOVWQSX
#define AS JGT
#define AT LONG
#define AU SHRQ
#define AV TESTQ
#define AW JLE
#define AY ORL
#define AZ SETEQ
#define Aa CMOVLLT
#define Ac IMUL3L
#define Ad JHI
#define Af JLT
#define Ag NEGL
#define Ah CMOVLEQ
#define Aj XORPS
#define Ak SARL
#define Al SETNE
#define Am SUBQ
#define An SARQ
#define Aq MOVSS
#define Ar CMOVLLE
#define As CVTSQ2SD
#define At NOTL
#define Au CMOVLCS
#define Av SETHI
#define Aw CVTSS2SD
#define Ay IMUL3Q
#define Az CVTTSD2SL
#define BA CMOVLLS
#define BB NEGQ
#define BC CVTSL2SD
#define BD SETCC
#define BE CMOVQGE
#define BF SETGT
TEXT ·Fn10065(SB),$32-12
I
B m+0(FP),D
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a7;a0:B	32(D),G;E-32(N),M;A	M,80(D);B	·_consts+832(SB),M;A(G)(M*1),M;L	M,M;Y	a2;B	64(D),G;C	M,M;g	G,M;w	a6;B	56(D),G;s$4,M;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty0(SB),J;g	N,J;T	a5
B	D,m+0(FP)
B(F),H;O	H
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),G;U	a3;a1:Q	D,D
A D,r0+8(FP)
c
a2:B	D,H;Q	D,D;a3:B	·_consts+840(SB),F;W(G)(F*1),F;AN$2,F;AO	a4;B	·_consts+848(SB),F;A$0,(G)(F*1);B	·_consts+856(SB),F;AB$0,(G)(F*1);B	·_consts+864(SB),F;A$1,(G)(F*1);B	·_consts+872(SB),F;B$0,(G)(F*1);B	·_consts+880(SB),F;B$0,(G)(F*1);B	·_consts+888(SB),F;A$0,(G)(F*1);B	·_consts+896(SB),F;AB$1,(G)(F*1);a4:R$32,80(H)
A D,r0+8(FP)
c
a5:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:AK	D,D;U	a7

TEXT ·Fn10077(SB),$136-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),N;A	N,68a;E-32(N),S;A	S,80(D);B	·_consts+904(SB),P;A(P)(F*1),P;L	P,P;Y	a3
A	J,l0+8(FP)
A	H,l1+12(FP)
B	F,120a;A	S,100a;E	16(H),V;A(V)(F*1),V;K	H,$-20;Y	a1;E	20(H),X;L	V,V;T	a0;A$5381,Z;U	ai;a0:A	X,G;A$5381,M;U	ah;a1:A	P,V;R$12,P;A(F)(P*1),P;A(F)(V*1),V;L	P,P;T	a2;A	V,108a;A	P,104a;O Hp1(SB);A	104a,D;L	D,D
A	l1+12(FP),H
B	120a,F
A	l0+8(FP),J
A	68a,N;A	100a,S;A	D,P;A	108a,V
B	m+0(FP),D
a2:Y	af;B	D,G;A$-1237862857,D;B	F,M;Q	F,F;DIVL	P;E(V)(F*4),F;Q	D,D;Q	P,P;U	a6;a3:A	S,P;E	20(H),V;A	V,(F)(P*1);A$2,J;A$10,H;Q	M,M;A$9444130,G;A	S,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn9927(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;Q	D,D;a4:A	68a,H;A	H,80(F)
A D,r0+16(FP)
c
a5:Q	D,D
A D,r0+16(FP)
c
a6:A	F,F;A(M)(F*1),F;A(F)(M*1),F;L	F,F;Y	a7;A	P,88a;A	D,80a;U	aa;a7:Q	D,D;a8:L	D,D;T	a9;B	G,D;B	M,F;U	a3;a9:E-8(N),F;A	H,(M)(F*1);E-16(N),F;A(M)(F*1),F;E-4(N),S;A	F,(M)(S*1);E-12(N),F;A	J,(M)(F*1);E	24(J),F;A(M)(F*1),J;E-12(N),H;B	G,D;A$7709,M;Q	G,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn9891(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;A$1,D;U	a4;aa:A	F,V;A(M)(V*1),V;E	12(V),X;A(M)(X*1),X;K	H,$-20;T	ab;L	X,X;Y	ac;E	4(V),X;A(M)(X*1),X;K	X,P;T	ac;U	ae;ab:K	X,$1;Y	ac;E	8(V),X;A(X)(M*1),X;K	X,D;T	ac;A	P,X;W(X)(M*1),X;E	4(V),Z;A(M)(Z*1),Z;A	Z,d;W(d)(M*1),d;K	d,X;T	ac;A	F,76a;A	V,92a;A	P,J;A	Z,H;A	D,M;B	G,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	ad;A	80a,D
A	l1+12(FP),H
A	76a,F
A	l0+8(FP),J
A	68a,N;A	100a,S;A	88a,P;B	G,M
B	m+0(FP),G
ac:R$8,F;A(F)(M*1),F;L	F,F;T	aa;Q	D,D;U	a8;ad:
A	l1+12(FP),H
A	l0+8(FP),J
A	68a,N;A	100a,S;A	92a,V;B	G,M;B	F,G;ae:A	V,F;A(M)(F*1),F;E-16(N),P;A	P,P;A	F,(M)(P*1);A$1,D;U	a8;af:O	Tdiv(SB);ag:A	Z,M;ah:A	X,Z;j	F,Z;AA(Z),Z;A	M,d;y$2,M;E(d)(M*8),d;Q	d,Z;q	X;E(H)(V*1),d;E	20(d),d;K	d,X;Ad	ag;A	G,X;ai:A	P,d;R$12,P;A(F)(P*1),P;A(F)(d*1),d;L	P,P;T	aj;A	X,96a;A	V,84a;A	d,116a;A	P,112a;A	Z,72a;O Hp1(SB);A	112a,D;L	D,D
A	l1+12(FP),H
B	120a,F
A	l0+8(FP),J
A	68a,N;A	100a,S;A	D,P;A	84a,V;A	96a,X;A	72a,Z;A	116a,d
B	m+0(FP),D
aj:Y	ak;B	D,G;A	Z,D;B	F,M;Q	F,F;DIVL	P;E(d)(F*4),F;A	V,D;A	X,P;U	a6;ak:O	Tdiv(SB);AK	D,D

TEXT ·Fn10149(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,56a;E-32(M),G;A	G,80(D);E-8(M),N;B$2,(F)(N*1);B	·_consts+840(SB),S;W(F)(S*1),S;AN$0,S;AH	a0;A	G,N;A$8690115,(F)(N*1);A$2,J;A$9565637,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13870(SB)
B	m+0(FP),F
K	40(F),$0;Y	a8;U	a1;a0:
A	H,l1+12(FP)
A	N,60a;E	28(J),G;A(G)(F*1),J;E-16(M),G;E-8(M),N;A	N,(F)(G*1);R$-16,M;A$8784403,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:
c
a2:K	D,$-1;Y	a8;B	32(F),D;A	60a,H;A(H)(D*1),H;L	H,H;AD	a3;Q	J,J;U	a7;a3:B	·_consts+912(SB),J;A(J)(D*1),J;L	J,J;T	a4;Q	J,J;U	a7;a4:E	4(J),G;A(G)(D*1),G;K	G,H;Ad	a5;Q	J,J;U	a7;a5:At	H;R	G,H;K	G,H;Ad	a6;Q	J,J;U	a7;a6:E	12(J),G;R$8,J;A(J)(D*1),J;AE	H,J;R(D)(G*1),J;a7:L	J,J;Y	a8;E	68(J),H;j	D,H;C(H),H
A	l1+12(FP),J
E	8(J),G;A$4,(D)(G*1);A	J,J;B	H,(D)(J*1);a8:A	56a,D;A	D,80(F)
c

TEXT ·Fn10206(SB),$88-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),H;A	H,48a;R$-32,H;A	H,56a;A	H,80(D);B D,(f);O ·gcasmFwdFn9959(SB);B 8a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),F;B	·_consts+920(SB),G;Am(F)(G*1),D;AV	D,D;Af	a0;Aj	X0,X0;As	D,X0;U	a1;a0:B	D,G;r$1,D;AU$1,G;ORQ	D,G;Aj	X0,X0;As	G,X0;ADDSD	X0,X0;a1:A	48a,M;E-16(M),G;R$-16,M;AF	·gcf64_41cdcd6500000000(SB),X1;DIVSD	X1,X0;AF	X0,(F)(G*1);B	H,D
A	l0+8(FP),J
A$9608831,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn9948(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),F;B	·_consts+928(SB),G;A(G)(F*1),G;R$8,G;A	G,G;A(G)(F*1),G;A	56a,M;A	M,N;A	G,(F)(N*1)
A	l0+8(FP),J
A$9603936,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn9948(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),F
A	l1+12(FP),G
R$28,G;l(G)(F*1),N;K	N,$2;AH	a3;A	G,68a;Q	H,H;U	a8;a2:
c
a3:
A	l0+8(FP),G
E	4(G),N;A	N,68a;A(F)(N*1),H;L	H,H;Y	a4;A	G,S;A(F)(S*1),S;L	S,S;Y	a4;E-1(H),P;E	5(S),V;K	V,P;w	a5;a4:R$1029,H;R$8,G;A	G,64a;A(F)(G*1),J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	64a,M;A	D,(G)(M*1);A	68a,M;R$1029,(G)(M*1)
A	l0+8(FP),M
A	M,N;A(N)(G*1),N;L	N,N;T	a6;A	D,N;AB$0,(G)(N*1);Q	N,N;U	a6;a5:E	8(G),N;A(F)(N*1),N;B	F,G;A	N,D;A	S,N
B	m+0(FP),F
a6:B	G,72a;E(D)(N*1),J;B	F,D;A$9610951,H;A$5,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB)
A	l0+8(FP),F
E	8(F),G;B	72a,N;A(N)(G*1),G;A	F,F;R(N)(F*1),G;R$5,G;A	G,G;AB$0,(N)(G*1);R$5,(N)(F*1);A	48a,F
B	m+0(FP),G
A	F,80(G)
c
a7:
B	m+0(FP),D
B	N,F;A	G,H;A	S,G;a8:A	H,52a
A	l0+8(FP),N
E	4(N),S;A	S,64a;A(F)(S*1),P;L	P,P;Y	a9;A	N,V;A(F)(V*1),V;L	V,V;Y	a9;E-1(P),X;E	2(V),Z;K	Z,X;w	ab;a9:E	8(N),G;A	G,60a;A(F)(G*1),J;E	1026(P),H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	60a,M;A	D,(G)(M*1);A	64a,M;R$1026,(G)(M*1)
A	l0+8(FP),M
A	M,N;A(N)(G*1),N;L	N,N;Y	aa;B	G,F;A	D,S;A	N,V
B	m+0(FP),D
U	ac;aa:A	D,N;AB$0,(G)(N*1);B	G,F;A	D,S;Q	V,V
B	m+0(FP),D
U	ac;ab:E	8(N),S;A(F)(S*1),S;ac:B	F,72a;E(S)(V*1),J;A$9718109,H;A$2,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB)
A	l0+8(FP),F
E	8(F),G;B	72a,N;A(N)(G*1),G;A	F,S;R(N)(S*1),G;R$2,G;A	G,G;AB$0,(N)(G*1);R$2,(N)(S*1);A	52a,G;q	G;A	68a,S;l(N)(S*1),P;v$1,P;K	P,G;Ad	a7
B	m+0(FP),D
B	N,F;U	a3

TEXT ·Fn10275(SB),$88-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),G;A	96(D),N;A	G,S;k	N,S;K	S,$65536;AD	a0;O Hp0(SB);U	a9;a0:
B	D,m+0(FP)
A	G,64a;B	32(D),N;E-16(G),S;A	S,80(D);E	28(J),P;A(P)(N*1),P;L	P,P;T	a1;E	36(J),F;A(N)(F*1),P;L	P,P;Y	a4
A	J,l0+8(FP)
A	F,76a;A	S,F;A	H,(N)(F*1);E-12(G),F;A	M,(N)(F*1);E-4(G),J;Q	H,H;A$9357742,M;A	S,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn13850(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H
A	l0+8(FP),F
R$8,F;A	64a,G;R$-4,G;A	G,72a;A(G)(H*1),J;A	J,68a;A(F)(H*1),H;A	H,60a;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	76a,G;j	G,F;C(F),F;B	64(H),G;g	G,F;w	a8;B	56(H),G;s$4,F;B(F)(G*1),N;B	8(F)(G*1),F;B	Ty2(SB),J;g	N,J;T	a7;B(F),G;A	60a,J;A	D,M;B	H,D;A	68a,H;n$-32;O	G;n$32
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;A	72a,F;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;B	H,D;A	64a,G;U	a4;a1:E	8(J),S;B	64(D),V;C	P,P;A(S)(N*1),J;g	V,P;w	a6;B	56(D),N;s$4,P;B(P)(N*1),S;B	8(P)(N*1),F;B	Ty2(SB),N;g	S,N;T	a5;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a3;a2:
c
a3:B	G,D;A	64a,G;a4:A	G,80(D)
c
a5:B	S,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:U	a9

TEXT ·Fn10285(SB),$128-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;L	G,G;Y	a3;A	G,S;A(S)(F*1),P;K	P,$28085400;Y	a2;B	S,112a;E	8(H),P;B(F)(P*1),V;AV	V,V;T	a0;A	P,92a;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),F;A	92a,H;B(H)(F*1),V
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A	l4+24(FP),N
B	112a,S;a0:B	·_consts+936(SB),P;A(F)(P*1),P;B	·_consts+944(SB),X;A(F)(X*1),X;AY	V,X;E(P)(X*4),X;A	X,X;A(X)(F*1),X;K	X,$-1;Y	a1;E(P)(X*1),Z;E	24(Z),Z;A	Z,Z;A(Z)(F*1),Z;R	P,X;K	H,Z;Y	ag;A	P,80a;B	V,104a;U	ah;a1:Q	P,P;U	af;a2:E	4(G),S;A(S)(F*1),F;L	F,F;Y	a7;U	a9;a3:E	8(H),S;B(F)(S*1),P;AV	P,P;T	a4;A	S,92a;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),F;A	92a,H;B(H)(F*1),P
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A	l4+24(FP),N
a4:B	·_consts+936(SB),S;A(F)(S*1),S;B	·_consts+944(SB),V;A(F)(V*1),V;AY	P,V;E(S)(V*4),V;A	V,V;A(V)(F*1),V;K	V,$-1;Y	a5;E(S)(V*1),X;E	24(X),X;A	X,X;A(X)(F*1),X;R	S,V;K	H,X;Y	aa;A	S,76a;B	P,96a;U	ab;a5:Q	S,S;a6:L	S,S;Y	a7;A	S,G;A(F)(G*1),F;U	a9;a7:B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn13554(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a8
A D,r0+32(FP)
c
a8:Q	D,D
A D,r0+32(FP)
c
a9:R$-16,J;A	F,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn10325(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a8;K	D,$-1
A	l4+24(FP),D
A$28089048,H;Ah	H,D
A D,r0+32(FP)
c
aa:A	V,S;U	a6;ab:E	16(V),Z;B(F)(Z*1),Z;g	Z,P;T	ac;L	X,X;Y	ac;E	16(X),Z;A(Z)(F*1),Z;E	16(H),d;A(F)(d*1),d;K	d,Z;T	ac;A	V,84a;E	20(X),J;R$20,H;A	Z,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	ae;B	F,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
A	76a,S;B	96a,P;A	84a,V;B	G,F
A	l3+20(FP),G
ac:R$12,V;A(V)(F*1),V;K	V,$-1;Y	ad;E(V)(S*1),X;E	24(X),X;A	X,X;A(F)(X*1),X;R	S,V;K	H,X;T	ab;U	aa;ad:Q	S,S;U	a6;ae:B	F,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
B	G,F;A	84a,V
A	l3+20(FP),G
U	aa;af:L	P,P;Y	a7;A	P,P;A(F)(P*1),P;R$4,G;A	P,(F)(G*1);A$28085400,(F)(S*1);A	P,F;U	a9;ag:A	X,P;U	af;ah:E	16(X),d;B(F)(d*1),d;g	d,V;T	aj;L	Z,Z;Y	aj;E	16(Z),d;A(d)(F*1),d;E	16(H),J;A(F)(J*1),J;K	J,d;Y	ai
A	l0+8(FP),J
U	aj;ai:A	X,88a;E	20(Z),J;R$20,H;A	d,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	al;B	F,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
B	112a,S;A	80a,P;B	104a,V;A	88a,X;B	G,F
A	l3+20(FP),G
aj:R$12,X;A(X)(F*1),X;K	X,$-1;Y	ak;E(X)(P*1),Z;E	24(Z),Z;A	Z,Z;A(F)(Z*1),Z;R	P,X;K	H,Z;T	ah;U	ag;ak:Q	P,P;U	af;al:B	F,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
B	112a,S;B	G,F;A	88a,X
A	l3+20(FP),G
U	ag

TEXT ·Fn10297(SB),$24-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a7;E	16(J),D;A(D)(F*1),D;R$-16,D;A	D,D;A(D)(F*1),D;L	D,D;Y	a5;E	8(D),J;A(J)(F*1),J;K	J,$2;T	a0;k$-128,D;A(D)(F*1),D;L	D,D;AZ	AL;W	AL,D;U	a4;a0:K	J,$4;T	a1;E	148(D),J;A(J)(F*1),J;L	J,J;AZ	BL;W	BL,D;U	a4;a1:R$20,D;A(D)(F*1),D;L	D,D;T	a2;Q	D,D;U	a4;a2:E	104(D),J;A(J)(F*1),J;K	J,$1;Y	a3;Q	D,D;U	a4;a3:R$100,D;A(D)(F*1),D;a4:K	D,$1;Y	a6;a5:E	8(H),D;A$2,(F)(D*1)
c
a6:E	8(H),D;A$3,(F)(D*1)
c
a7:
B	D,m+0(FP)
B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a8
c
a8:
c

TEXT ·Fn10372(SB),$96-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
E	28(J),F;j	32(D),F;K(F),$0;Y	a0;B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a5
c
a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
B D,(f);O ·gcasmFwdFn11434(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a5;A	D,84a;B	32(H),F;A	D,N;B$0,(F)(N*1);A$7931,J;A	D,M;Q	G,G;B	H,D;A$7932,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn15561(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;T	a1;B	F,D;A	84a,J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;U	a4;a1:A	D,80a;A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn16081(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;L	D,D;Y	a3;A	D,76a;B	32(H),F
A	l0+8(FP),S
R$16,S;A(S)(F*1),F;B	H,D
A	l1+12(FP),J
A	F,H;Q	M,M;A	M,G;A	G,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11548(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;Y	a2;B	F,D;A	76a,J;B D,(f);A J,8a;O ·gcasmFwdFn16088(SB)
B	m+0(FP),H
K	40(H),$0;T	a5
c
a2:B	32(F),D
A	l1+12(FP),H
A	H,H;A(H)(D*1),H;E-4(H),F;A	F,F;A	84a,J;A	J,(D)(F*1);R$-8,H;A	H,H;A	76a,F;A	F,(D)(H*1)
c
a3:B	H,D;A	80a,J;B D,(f);A J,8a;O ·gcasmFwdFn15550(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a5;a4:Q	J,J;A$8658443,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:
c
a6:
c

TEXT ·Fn10389(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),P;A	96(D),V;A	P,X;k	V,P;K	P,$65536;AD	a0;O Hp0(SB);U	ac;a0:
B	D,m+0(FP)
B	32(D),P;E-32(X),V;A	V,80(D);B	·_consts+952(SB),V;A(P)(V*1),V;L	V,V;Y	a6;L	J,J;T	a1;Q	V,V;U	a3;a1:E	12(J),V;A(V)(P*1),V;L	V,V;T	a2;Q	V,V;U	a3;a2:R$100,V;A(V)(P*1),V;a3:L	V,V;T	a4;A$9724488,F;U	a7;a4:R$132,V;A(V)(P*1),V;L	V,V;T	a5;A$9729172,F;U	a7;a5:E	44(V),F;A(F)(P*1),N;E	32(V),F;A	H,M;Q	G,G;A$8008,S;A	J,H;A	F,J;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn1863(SB)
B	m+0(FP),F
K	40(F),$0;Y	a9;U	a8;a6:A$9774871,F;a7:B	·_consts+960(SB),G;B	·_consts+968(SB),N;j	P,N;C(N),N;B	64(D),S;A(G)(P*1),G;g	S,N;w	ab;B	56(D),S;s$4,N;B(S)(N*1),P;B	8(S)(N*1),N;B	Ty2(SB),S;g	P,S;T	aa
A	J,l0+8(FP)
A	H,l1+12(FP)
B(N),S;A	G,J;A	F,H;Q	M,M;B	N,F;n$-32;O	S;n$32
B	m+0(FP),D
K	40(D),$0;T	a8
A	l0+8(FP),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn1856(SB)
B	m+0(FP),F
K	40(F),$0;Y	a9;a8:
c
a9:R$32,80(F)
c
aa:B	P,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:U	ac

TEXT ·Fn10391(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),P;A	96(D),V;A	P,X;k	V,P;K	P,$65536;AD	a0;O Hp0(SB);U	ac;a0:
B	D,m+0(FP)
B	32(D),P;E-32(X),V;A	V,80(D);B	·_consts+952(SB),V;A(P)(V*1),V;L	V,V;Y	a6;L	J,J;T	a1;Q	V,V;U	a3;a1:E	12(J),V;A(V)(P*1),V;L	V,V;T	a2;Q	V,V;U	a3;a2:R$100,V;A(V)(P*1),V;a3:L	V,V;T	a4;A$9724488,F;U	a7;a4:R$132,V;A(V)(P*1),V;L	V,V;T	a5;A$9729172,F;U	a7;a5:E	44(V),F;A(F)(P*1),N;E	32(V),F;A	H,M;A$1,G;A$8008,S;A	J,H;A	F,J;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn1863(SB)
B	m+0(FP),F
K	40(F),$0;Y	a9;U	a8;a6:A$9774871,F;a7:B	·_consts+960(SB),G;B	·_consts+968(SB),N;j	P,N;C(N),N;B	64(D),S;A(G)(P*1),G;g	S,N;w	ab;B	56(D),S;s$4,N;B(S)(N*1),P;B	8(S)(N*1),N;B	Ty2(SB),S;g	P,S;T	aa
A	J,l0+8(FP)
A	H,l1+12(FP)
B(N),S;A	G,J;A	F,H;Q	M,M;B	N,F;n$-32;O	S;n$32
B	m+0(FP),D
K	40(D),$0;T	a8
A	l0+8(FP),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn1856(SB)
B	m+0(FP),F
K	40(F),$0;Y	a9;a8:
c
a9:R$32,80(F)
c
aa:B	P,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:U	ac

TEXT ·Fn10406(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),S;A	96(D),P;A	S,V;k	P,S;K	S,$65536;AD	a0;O Hp0(SB);U	ac;a0:
B	D,m+0(FP)
B	32(D),S;E-32(V),P;A	P,80(D);B	·_consts+952(SB),P;A(S)(P*1),P;L	P,P;Y	a6;L	J,J;T	a1;Q	P,P;U	a3;a1:E	12(J),P;A(P)(S*1),P;L	P,P;T	a2;Q	P,P;U	a3;a2:R$100,P;A(P)(S*1),P;a3:L	P,P;T	a4;A$9724488,F;U	a7;a4:R$132,P;A(P)(S*1),P;L	P,P;T	a5;A$9729172,F;U	a7;a5:E	44(P),F;A(F)(S*1),G;E	32(P),F;A	H,M;A$8008,N;A	J,H;A	F,J;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn1866(SB)
B	m+0(FP),F
K	40(F),$0;Y	a9;U	a8;a6:A$9774871,F;a7:B	·_consts+960(SB),G;B	·_consts+968(SB),N;j	S,N;C(N),N;B	64(D),P;A(G)(S*1),G;g	P,N;w	ab;B	56(D),S;s$4,N;B(S)(N*1),P;B	8(S)(N*1),N;B	Ty2(SB),S;g	P,S;T	aa
A	J,l0+8(FP)
A	H,l1+12(FP)
B(N),S;A	G,J;A	F,H;Q	M,M;B	N,F;n$-32;O	S;n$32
B	m+0(FP),D
K	40(D),$0;T	a8
A	l0+8(FP),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn1856(SB)
B	m+0(FP),F
K	40(F),$0;Y	a9;a8:
c
a9:R$32,80(F)
c
aa:B	P,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:U	ac

TEXT ·Fn10425(SB),$64-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;A	80(D),G;A	G,52a;E-32(G),N;A	N,80(D);A	J,S;A(S)(F*1),S;A	S,P;A(P)(F*1),P;K	P,$1;Y	a2;K	P,$6;Y	a1;K	P,$7;T	a0;E	4(S),N;A(F)(N*1),N;E-16(G),S;A	N,(F)(S*1);R$-16,G;Q	J,J;A$2,H;A$8623389,M;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;U	a3;a0:Q	J,J;A$2,H;A$8647445,M;A	J,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;U	a3;a1:R$4,S;A(F)(S*1),S;A	N,P;A	S,(F)(P*1);Q	J,J;A$2,H;A$8623407,M;A	N,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;U	a3;a2:Q	J,J;A$2,H;A$8842862,M;A	J,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;a3:A	52a,D;A	D,80(F)
c
a4:
c

TEXT ·Fn10462(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,60a;E-16(M),G;A	G,80(D);E	28(J),N;A(N)(F*1),J;A	G,N;E-4(M),S;A	S,(F)(N*1);A$8685424,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;Y	a4;B	32(F),G;A	60a,N;R$-4,N;A(G)(N*1),N;A(N)(G*1),J;B	·_consts+976(SB),N;A(N)(G*1),M;B	F,D;A$8399737,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13504(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;L	D,D;Y	a4;B	32(F),H;A	D,J;A(J)(H*1),J;L	J,J;Y	a2;E	72(D),J;B	·_consts+984(SB),G;W(G)(H*1),G;B(J)(H*1),J;AN$2,G;AH	a0;B	·_consts+992(SB),G;A(H)(G*1),G;B	·_consts+1000(SB),M;A(M)(H*1),M;AY	J,M;E(G)(M*4),M;A	M,M;A(M)(H*1),M;K	M,$-1;T	a8;Q	J,J;U	a6;a0:B	·_consts+1008(SB),G;A(H)(G*1),G;g	J,G;AO	a1;B	·_consts+992(SB),G;y$4,J;R(H)(G*1),J;E	8(J),G;W(G)(H*1),G;L	G,G;T	a6;a1:Q	J,J;U	a6;a2:A$2,D;U	a5;a3:
c
a4:A	60a,D;A	D,80(F)
c
a5:
A	l1+12(FP),J
R$8,J;A	D,(H)(J*1);U	a4;a6:L	J,J;T	a7;A$2,D;U	a5;a7:E	40(D),J;B(J)(H*1),J
A	l1+12(FP),G
A	G,M;B	J,(H)(M*1);A$4,D;U	a5;a8:E(M)(G*1),N;E	16(N),N;A	N,N;B(H)(N*1),N;E(M)(G*1),S;g	N,J;T	a9;E(M)(G*1),N;E	24(N),N;A	N,N;A(N)(H*1),N;L	N,N;Y	aa;a9:E(M)(G*1),M;E	12(M),M;A	M,M;A(M)(H*1),M;K	M,$-1;T	a8;Q	J,J;U	a6;aa:A	S,J;U	a6

TEXT ·Fn10463(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,60a;E-16(M),G;A	G,80(D);E	28(J),N;A(N)(F*1),J;A	G,N;E-4(M),S;A	S,(F)(N*1);A$8685424,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;Y	a4;B	32(F),G;A	60a,N;R$-4,N;A(G)(N*1),N;A(N)(G*1),J;B	·_consts+976(SB),N;A(N)(G*1),M;B	F,D;A$8399737,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13504(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;L	D,D;Y	a4;B	32(F),H;A	D,J;A(J)(H*1),J;L	J,J;Y	a2;E	72(D),J;B	·_consts+984(SB),G;W(G)(H*1),G;B(J)(H*1),J;AN$2,G;AH	a0;B	·_consts+992(SB),G;A(H)(G*1),G;B	·_consts+1000(SB),M;A(M)(H*1),M;AY	J,M;E(G)(M*4),M;A	M,M;A(M)(H*1),M;K	M,$-1;T	a8;Q	J,J;U	a6;a0:B	·_consts+1008(SB),G;A(H)(G*1),G;g	J,G;AO	a1;B	·_consts+992(SB),G;y$4,J;R(H)(G*1),J;E	8(J),G;W(G)(H*1),G;L	G,G;T	a6;a1:Q	J,J;U	a6;a2:A$2,D;U	a5;a3:
c
a4:A	60a,D;A	D,80(F)
c
a5:
A	l1+12(FP),J
R$8,J;A	D,(H)(J*1);U	a4;a6:L	J,J;T	a7;A$2,D;U	a5;a7:E	32(D),J;B(J)(H*1),J
A	l1+12(FP),G
A	G,M;B	J,(H)(M*1);A$4,D;U	a5;a8:E(M)(G*1),N;E	16(N),N;A	N,N;B(H)(N*1),N;E(M)(G*1),S;g	N,J;T	a9;E(M)(G*1),N;E	24(N),N;A	N,N;A(N)(H*1),N;L	N,N;Y	aa;a9:E(M)(G*1),M;E	12(M),M;A	M,M;A(M)(H*1),M;K	M,$-1;T	a8;Q	J,J;U	a6;aa:A	S,J;U	a6

TEXT ·Fn10530(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;j	·_consts+1016(SB),H;W(H),H;A	H,44a;E	8(J),F;L	H,H;A	J,H;u	F,H;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;A	44a,F;L	F,F;Y	a3;B	32(H),H;A	D,J
A	l0+8(FP),G
A	G,(H)(J*1);B	·_consts+1024(SB),J;W(H)(J*1),J;K	J,$1;Y	a0;L	F,F;U	a3;a0:B	·_consts+1032(SB),J;A(J)(H*1),J;L	J,J;T	a1;L	F,F;U	a3;a1:A	J,M;A(M)(H*1),M;K	M,$65;Y	a2;E	528(J),N;INCQ(H)(N*1);K	M,$66;T	a2;L	F,F;U	a3;a2:R$536,J;A	G,G;j	G,(H)(J*1);L	F,F;a3:A$0,H;A$8,F;u	F,H;L	D,D;A$0,F;u	H,F;R	F,D
A D,r0+16(FP)
c
a4:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn1066(SB),$48-12
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;A	H,32a;R$-64,H;A	H,36a;A	H,80(D);B D,(f);O ·gcasmFwdFn9005(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),F;A	32a,H;E-12(H),G;A$9067000,(F)(G*1);E-16(H),G;A$8467885,(F)(G*1);R$-16,H;A$2,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),F;A	32a,H;E-28(H),G;A$9439326,(F)(G*1);E-32(H),G;A$8466417,(F)(G*1);R$-32,H;A$2,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),F;A	32a,H;E-44(H),G;A$8544322,(F)(G*1);E-48(H),G;A$8466367,(F)(G*1);R$-48,H;A$2,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),F;A	32a,G;R$-60,G;A$9364353,(F)(G*1);A	36a,H;A	H,G;A$8743735,(F)(G*1);A$2,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn9007(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B D,(f);O ·gcasmFwdFn9008(SB)
B	m+0(FP),H
K	40(H),$0;Y	a1;a0:
c
a1:A	32a,D;A	D,80(H)
c

TEXT ·Fn10787(SB),$40-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	ae;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	32(D),G;E-32(N),M;A	M,80(D);E	20(J),M;A	M,28a;A(M)(G*1),N;L	N,N;Y	a1;E	4(N),S;A(G)(S*1),S;R$28,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	ad;B	56(D),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),F;B	Ty3(SB),G;g	P,G;T	ac;B(F),H;A	N,J;O	H
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;A	28a,M;A$0,(G)(M*1)
A	l1+12(FP),H
A	l0+8(FP),J
a1:E	8(J),N;E	116(J),S;j	G,S;C(S),S;B	64(D),P;A(N)(G*1),G;g	P,S;w	ab;B	56(D),N;s$4,S;B(S)(N*1),P;B	8(S)(N*1),F;B	Ty4(SB),N;g	P,N;T	aa;B(F),M;A	G,H;O	M
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),N;A	28a,S;A	D,(N)(S*1);E	4(D),P;A(P)(N*1),P;R$20,P;j	P,N;C(N),N;B	64(G),P;g	P,N;w	a9;B	56(G),P;s$4,N;B(N)(P*1),V;B	8(N)(P*1),F;B	Ty5(SB),J;g	V,J;T	a8;B(F),N;A	D,J
A	l1+12(FP),H
A	l0+8(FP),M
B	G,D;O	N
B	m+0(FP),G
K	40(G),$0;T	a2;K	D,$1;T	a4;B	32(G),M;A	28a,N;A(N)(M*1),J;E	4(J),S;A(M)(S*1),S;R$28,S;j	S,M;C(M),M;B	64(G),S;g	S,M;w	a7;B	56(G),S;s$4,M;B(M)(S*1),D;B	8(M)(S*1),F;B	Ty3(SB),M;g	D,M;T	a6;B(F),H;B	G,D;O	H
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:Q	D,D
A D,r0+16(FP)
c
a3:B	32(H),F;A	28a,J;A$0,(F)(J*1);A$1,D;U	a5;a4:B	G,H;Q	D,D;a5:R$32,80(H)
A D,r0+16(FP)
c
a6:B	M,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	V,D;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	P,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);ae:U	ae

TEXT ·Fn1097(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,56a;E-48(M),G;A	G,60a;A	G,80(D);E	28(J),G;A(G)(F*1),J;E-32(M),G;E-8(M),N;A	N,(F)(G*1);R$-32,M;A$8805266,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;Y	a5;B	32(F),G;A	56a,N;E-8(N),S;B(G)(S*1),S;B$-78435229598420,P;j	S,P;B$-78435229598419,V;g	V,P;w	a0;Q	D,D;Q	S,S;Q	V,V;U	a2;a0:s$2,S;AJ	128179(S),P;B$-1897111711448462412,D;B	F,H;MULQ	P;AU$17,F;Ay$146097,F,P;Am	P,S;j$128179,S;AY$3,S;A	S,P;A$3010298776,V;AP	V,P;AU$42,P;E-21474836(P),V;Ag	V;A	V,V;g	V,F;AO	a1;B	H,F;Q	D,D;Q	S,S;Q	V,V;U	a2;a1:Ac$1461,P,V;k	V,S;Ac$100,F,F;R	P,F;A	S,P;v$2,S;E(S)(S*4),V;E(S)(S*4),S;E	2(S),S;l	S,S;B	S,X;s$32,S;A$2891383213,Z;AP	Z,X;j	X,S;RCRQ$1,S;AU$39,S;Ac$153,S,X;k	X,V;R$2,V;W	R11B,V;A$3435973837,X;AP	X,V;AU$34,V;q	V;K	P,$1223;Av	R10B;A$3,X;A$-9,Z;CMOVLHI	Z,X;W	R10B,P;R	P,F;R	X,S;K	F,$4801;A$-4800,P;A$-4801,X;Aa	X,P;R	P,F;A	F,D;B	H,F;a2:E-12(N),P;A	P,P;A	D,(G)(P*1);E-16(N),P;A	P,P;A	S,(G)(P*1);E-20(N),S;A	S,S;A	V,(G)(S*1);E-16(N),S;A(S)(G*1),S;A	60a,M;A	M,P;A	S,(G)(P*1);E-20(N),S;A(S)(G*1),S;E-44(N),P;A	S,(G)(P*1);E-12(N),S;A(S)(G*1),S;R$-40,N;A	S,(G)(N*1);B	F,D;Q	J,J;A$8821570,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13852(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	32(F),H
A	l1+12(FP),J
E	8(J),G;A$262,(H)(G*1);A	J,J;A	D,(H)(J*1);a5:A	56a,D;A	D,80(F)
c

TEXT ·Fn1099(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,56a;E-48(M),G;A	G,60a;A	G,80(D);E	28(J),G;A(G)(F*1),J;E-32(M),G;E-8(M),N;A	N,(F)(G*1);R$-32,M;A$8805266,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;K	D,$-1;Y	a4;B	32(F),G;A	56a,N;E-8(N),S;B(G)(S*1),S;B$-784368370350,P;j	S,P;B$-784368370349,V;g	V,P;Ad	a0;s$2,S;AJ	128331(S),P;B$7411525510792270225,D;B	F,H;MULQ	P;j	P,F;RCRQ$1,F;AU$10,F;Ay$1461,F,P;Am	P,S;j$128331,S;B	S,P;AU$2,S;E(S)(S*4),V;E(S)(S*4),S;E	2(S),S;l	S,S;B	S,X;s$32,S;A$2891383213,Z;AP	X,Z;j	Z,S;RCRQ$1,S;AU$39,S;Ac$153,S,X;k	X,V;R$2,V;W	R11B,V;A$3435973837,X;AP	X,V;AU$34,V;q	V;g	P,$1223;Av	R10B;A$3,X;A$-9,Z;CMOVLHI	Z,X;W	R10B,P;R	P,F;R	X,S;K	F,$4801;A$-4800,P;A$-4801,X;Au	X,P;R	P,F;U	a1;a0:B	F,H;Q	F,F;Q	S,S;Q	V,V;a1:E-12(N),P;A	P,P;A	F,(G)(P*1);E-16(N),F;A	F,F;A	S,(G)(F*1);E-20(N),F;A	F,F;A	V,(G)(F*1);E-16(N),F;A(F)(G*1),F;A	60a,M;A	M,S;A	F,(G)(S*1);E-20(N),F;A(F)(G*1),F;E-44(N),S;A	F,(G)(S*1);E-12(N),F;A(F)(G*1),F;R$-40,N;A	F,(G)(N*1);B	H,D;Q	J,J;A$8821570,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13852(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:
c
a3:B	32(F),H
A	l1+12(FP),J
E	8(J),G;A$262,(H)(G*1);A	J,J;A	D,(H)(J*1);a4:A	56a,D;A	D,80(F)
c

TEXT ·Fn1104(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,56a;E-48(M),G;A	G,60a;A	G,80(D);E	28(J),G;A(G)(F*1),J;E-32(M),G;E-8(M),N;A	N,(F)(G*1);R$-32,M;A$8805266,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;K	D,$-1;Y	a4;B	32(F),G;A	56a,N;E-8(N),S;B(G)(S*1),S;AJ-2380953(S),P;g	P,$-5113;AH	a0;y$2,S;E	823(S),P;l	P,P;A$3010298776,V;AP	V,P;AU$42,P;Ac$1461,P,V;k	V,S;R$823,S;l	S,V;v$2,V;l	S,S;A$2290649225,X;AP	X,S;AU$38,S;AP	V,X;AU$36,X;Ac$30,X,X;k	X,V;q	V;q	S;U	a1;a0:Q	P,P;Q	S,S;Q	V,V;a1:E-12(N),X;A	X,X;A	P,(G)(X*1);E-16(N),P;A	P,P;A	S,(G)(P*1);E-20(N),S;A	S,S;A	V,(G)(S*1);E-16(N),S;A(S)(G*1),S;A	60a,M;A	M,P;A	S,(G)(P*1);E-20(N),S;A(S)(G*1),S;E-44(N),P;A	S,(G)(P*1);E-12(N),S;A(S)(G*1),S;R$-40,N;A	S,(G)(N*1);B	F,D;Q	J,J;A$8821570,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13852(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:
c
a3:B	32(F),H
A	l1+12(FP),J
E	8(J),G;A$262,(H)(G*1);A	J,J;A	D,(H)(J*1);a4:A	56a,D;A	D,80(F)
c

TEXT ·Fn11080(SB),$112-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;Af	a3;B	32(D),G;E-16(N),M;A	M,80(D);B	·_consts+1040(SB),M;A(M)(G*1),M;L	M,M;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,100a;L	H,H;Y	a1
A	H,l1+12(FP)
A	M,60a;A	J,F;W(F)(G*1),F;L	F,F;Y	a0;E	1(J),S;E-1(H),P;A$9166596,V;U	aj;a0:A$9166596,F;U	ag;a1:Q	F,F;U	a6;a2:Q	H,H;U	a5;a3:O Hp0(SB);a4:AK	D,D;U	a4;a5:A	N,80(D);A	H,D
A D,r0+16(FP)
c
a6:L	F,F;T	a7;Q	H,H;U	a5;a7:B	64(D),G;C	M,M;g	G,M;w	af;B	56(D),G;s$4,M;B(M)(G*1),S;B	8(M)(G*1),F;B	Ty4(SB),G;g	S,G;T	ae;B(F),G;n$-24;O	G;n$24
B	m+0(FP),G
K	40(G),$0;T	aa;L	D,D;T	a8;B	G,D;A	100a,N;Q	H,H;U	a5;a8:A	D,J;B	G,D;B D,(f);A J,8a;O ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	aa;B	32(H),F;A	100a,G;E-4(G),M;A	D,(F)(M*1);B	·_consts+1048(SB),N;A(N)(F*1),F;L	F,F;T	a9;A	G,N;A	D,F;B	H,D;A	F,H;U	a5;a9:A	M,96a;A	F,56a;A	D,J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	64(H),F;A	56a,G;C	G,G;g	F,G;w	ad;B	56(H),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),F;B	Ty6(SB),J;g	P,J;T	ac;B(F),S;A	100a,M;R$-4,M;A$3,J;A	D,G;Q	N,N;B	H,D
A	l0+8(FP),H
n$-24;O	S;n$24
B	m+0(FP),S
K	40(S),$0;Y	ab;aa:Q	D,D
A D,r0+16(FP)
c
ab:B	32(S),F;A	96a,J;A(J)(F*1),H;B	S,D;A	100a,N;U	a5;ac:B	P,D;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);af:O	Tbnd(SB);ag:Q	G,G;ah:A	F,72a;A	G,J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	D,84a;A	72a,H;A	H,H
B	m+0(FP),D
j	32(D),H;W(H),J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	84a,F;k	D,F
B	m+0(FP),D
A	l1+12(FP),H
A	l0+8(FP),J
A	60a,M;A	100a,N;U	a6;ai:q	S;z	P;aj:A	V,X;W(G)(X*1),X;L	X,X;Y	an;L	P,P;Y	am;K	F,X;Y	ak;A	V,80a;A	X,92a;A	S,68a;A	F,76a;A	P,64a;A	F,J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	D,88a
B	m+0(FP),D
A	92a,J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	88a,H;K	D,H;T	al
B	m+0(FP),D
B	32(D),G
A	l1+12(FP),H
A	l0+8(FP),J
A	60a,M;A	100a,N;A	68a,S;A	64a,P;A	80a,V;ak:A	S,F;W(G)(F*1),F;q	V;L	F,F;T	ai;A	V,F;U	ag;al:
B	m+0(FP),D
A	76a,G;A	80a,F;U	ah;am:A	F,G;A	V,F;U	ah;an:A	F,G;A	V,F;U	ah

TEXT ·Fn11108(SB),$56-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;E	20(J),F;A(F)(H*1),F;L	F,F;Y	a1;E	8(J),G;E	16(J),M;A(G)(H*1),G;A	G,36a;A(M)(H*1),M;U	a5;a0:
c
a1:B D,(f);A J,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H
A	l0+8(FP),J
E	56(J),F;W(F)(H*1),H;K	H,$1;Y	a2;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;U	a0;a2:B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
c
a3:
c
a4:A	G,N;y$2,N;r$16,N;k	N,M;R$32,M;z	F;a5:E	8(M),N;A	N,N;W(H)(N*1),N;L	N,N;Y	a7;A	M,44a;A	F,40a;A	M,N;E	56(J),S;W(H)(S*1),S;A(H)(N*1),H;K	S,$1;T	a6;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;A	40a,F
A	l0+8(FP),J
A	36a,G;A	44a,M;U	a7;a6:A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H;A	40a,F
A	l0+8(FP),J
A	36a,G;A	44a,M;a7:K	F,$1;T	a4;U	a1

TEXT ·Fn11167(SB),$104-36
I
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),H
C l2+24(FP),M
C l3+28(FP),G
B	32(D),F;E	4(J),X;A(X)(F*1),X;E	8(X),Z;W(F)(Z*1),Z;AN$5,Z;AH	a2;E	116(J),X;A(X)(F*1),X;L	X,X;Y	a0;R$20,X;A(X)(F*1),F;U	a1;a0:Q	F,F;a1:Q	J,J;A	F,H;A$8,M;A$2,G;A$1,N;A$6,S;A$8782214,P;A	J,V;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn11192(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;A$-1,D
A D,r0+32(FP)
c
a2:
A	G,l3+28(FP)
E	4(X),N;A(N)(F*1),J;L	J,J;Af	a4;B D,(f);A J,8a;B H,16a;A M,24a;O ·gcasmFwdFn14067(SB);B 32a,D;g	D,$-1;Y	a3
B	m+0(FP),H
B	32(H),H
A	l3+28(FP),F
A	F,F;B	D,(H)(F*1);Q	D,D
A D,r0+32(FP)
c
a3:A$-1,D
A D,r0+32(FP)
c
a4:A	X,G;B	G,88a;A(G)(F*1),J;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37948(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;A	D,84a;B	32(F),H;B	88a,G;A(G)(H*1),J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn37949(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a6;a5:Q	D,D
A D,r0+32(FP)
c
a6:B	32(H),H
A	l3+28(FP),F
A	F,F;C	D,J;B	J,(H)(F*1);A	84a,D
A D,r0+32(FP)
c

TEXT ·Fn11174(SB),$96-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
A	80(D),P;A	96(D),V;A	P,X;k	V,P;B	32(D),V;K	P,$65536;AD	a0;O Hp0(SB);U	af;a0:
B	D,m+0(FP)
E-32(X),P;A	P,80(D);AN$12,G;AO	a1;B	·_consts+1056(SB),P;A(P)(V*1),P;R$16,P;j	V,P;C(P),P;B	64(D),V;g	V,P;w	ae;B	56(D),V;s$4,P;B(V)(P*1),X;B	8(V)(P*1),F;B	Ty7(SB),J;g	X,J;T	ad;B(F),P;A$23672848,J;n$-40;O	P;n$40
B	m+0(FP),P
K	40(P),$0;Y	ac;U	a8;a1:
A	M,l2+16(FP)
AN$10,G;AH	a2
A	H,l1+12(FP)
A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn10881(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a8;L	D,D;T	aa;B	H,D
A	l1+12(FP),H
a2:A	80(D),F;A	F,76a;E-16(F),S;A	S,80(D);R$-4,F;A	H,J;A	F,H;A$28254700,M;A$28254704,G;A$1,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn14097(SB);C 32a,D
B	m+0(FP),F
B	32(F),S;K	D,$-1;T	a3;B	·_consts+1072(SB),N;A$44,(S)(N*1);Q	D,D;U	a6;a3:B	·_consts+1064(SB),G;A(G)(S*1),H;A	D,J;A$67117060,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37757(SB);C 24a,D;K	D,$-1;T	a4;Q	D,D;U	a5;a4:A	D,80a;A	D,J
B	m+0(FP),D
B D,(f);A J,8a;O ·gcasmFwdFn14072(SB);C 16a,D;L	D,D;T	a5
B	m+0(FP),D
A	80a,J;B D,(f);A J,8a;O ·gcasmFwdFn14042(SB);C 16a,D;Q	D,D;a5:
B	m+0(FP),F
a6:A	76a,N;A	N,80(F);L	D,D;T	a7;B	F,H;U	aa;a7:A	D,84a;A$23673068,J;A	D,H;Q	M,M
A	l2+16(FP),G
B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn11205(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a9;a8:Q	D,D
A D,r0+32(FP)
c
a9:L	D,D;T	ab;B	32(F),H;A	84a,G;A	G,M;A(M)(H*1),M;A	M,72a;R$16,G;A(G)(H*1),J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB);A	84a,H;R$32,H
B	m+0(FP),D
j	32(D),H;A(H),J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	84a,J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	72a,J;B D,(f);A J,8a;O ·gcasmFwdFn14042(SB);C 16a,D
B	m+0(FP),H
aa:B	H,F;Q	D,D;ab:B	F,P;ac:R$32,80(P)
A D,r0+32(FP)
c
ad:B	X,D;B	Ty1(SB),H;O	Tsig(SB);ae:O	Tbnd(SB);af:U	af

TEXT ·Fn11175(SB),$136-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;A	80(D),N;A	N,120a;E-272(N),S;A	S,96a;A	S,80(D);A	H,P;W(P)(F*1),P;L	P,P;Y	a0;E	1(H),V;A$9439286,X;A$6,Z;U	ac;a0:A$9439286,F;a1:Q	P,P;a2:A	F,92a;A	P,J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	D,112a;A	92a,H;A	H,H
B	m+0(FP),D
j	32(D),H;W(H),J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	112a,H;K	D,H;A$7,H;A$0,F;u	F,H
A	l1+12(FP),F
E(H)(F*1),J;A	J,80a
B	m+0(FP),D
B D,(f);A J,8a;O ·gcasmFwdFn10881(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a8;L	D,D;Y	a3;Q	D,D;U	aa;a3:A	80(H),F;A	F,108a;E-16(F),S;A	S,80(H);R$-4,F;B	H,D;A	80a,J;A	F,H;A$28254700,M;A$28254704,G;A$1,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn14097(SB);C 32a,D
B	m+0(FP),F
B	32(F),S;K	D,$-1;T	a4;B	·_consts+1072(SB),G;A$44,(S)(G*1);A$-1,D;U	a5;a4:B	·_consts+1064(SB),G;A(S)(G*1),H;A	D,J;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37760(SB);C 16a,D
B	m+0(FP),F
B	32(F),S;a5:A	108a,G;A	G,80(F);K	D,$-1;T	a7
A	l2+16(FP),G
AN$3,G;AH	a6;B	F,H;Q	D,D;U	aa;a6:j	·_consts+1072(SB),S;A(S),J;A	120a,H;R$-256,H;B	F,D;A$256,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn10949(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a8;B	32(F),X;A	96a,V;A	V,Z;A	D,(X)(Z*1);B	F,D
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A$2,G;A$1,N;A$24,S;A$8635152,P;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn11192(SB)
B	m+0(FP),F
K	40(F),$0;T	a8;B	F,H;Q	D,D;U	aa;a7:B	F,D;A$1,J;Q	H,H;A	H,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn8856(SB)
B	m+0(FP),F
K	40(F),$0;Y	a9;a8:Q	D,D
A D,r0+24(FP)
c
a9:B	F,H;A$1,D;aa:A	120a,F;A	F,80(H)
A D,r0+24(FP)
c
ab:q	V;z	Z;ac:A	X,d;W(F)(d*1),d;L	d,d;Y	ag;L	Z,Z;Y	af;K	P,d;Y	ad;A	X,104a;A	d,124a;A	V,88a;A	P,100a;A	Z,84a;A	P,J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	D,116a
B	m+0(FP),D
A	124a,J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	116a,H;K	D,H;T	ae
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A	120a,N;A	96a,S;A	88a,V;A	104a,X;A	84a,Z;ad:A	V,P;W(F)(P*1),P;q	X;L	P,P;T	ab;A	X,F;U	a1;ae:
B	m+0(FP),D
A	100a,P;A	104a,F;U	a2;af:A	X,F;U	a2;ag:A	X,F;U	a2

TEXT ·Fn11479(SB),$64-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;A	80(D),N;A	N,52a;E-16(N),S;A	S,80(D);B	·_consts+928(SB),P;A(F)(P*1),P;R$172,P;A	G,V;A	M,X;A	H,Z;AP	Z,X;j	X,V;W(F)(P*1),X;AB	R12B,51a;AB$1,(F)(P*1);B$4294967296,P;g	P,V;Ad	a0;E-8(N),P;A	G,(F)(P*1);E-12(N),G;A	M,(F)(G*1);A	S,G;A	H,(F)(G*1);A$1,J;A$9513995,H;A	S,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11410(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),H;Q	D,D;U	a3;a0:B	V,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11463(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:Q	D,D
A D,r0+24(FP)
c
a2:B	32(F),H;a3:B	·_consts+928(SB),J;A(H)(J*1),J;R$172,J;W	51a,G;AB	SIB,(H)(J*1);A	52a,H;A	H,80(F)
A D,r0+24(FP)
c

TEXT ·Fn11492(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	M,48a;E-16(M),F;A	J,G;A	H,N;AP	N,G;B	G,N;AU$32,G;B	32(D),S;A	F,80(D);AV	G,G;Y	a0;B	·_consts+928(SB),G;A(S)(G*1),G;R$172,G;W(S)(G*1),G;A	F,N;A	J,(S)(N*1);E-12(M),N;A	H,(S)(N*1);E-8(M),N;A$0,(S)(N*1);A	G,J;A$9513995,H;A	F,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11410(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;Q	D,D;U	a2;a0:B	N,56a;B	N,J;B D,(f);A J,8a;O ·gcasmFwdFn38022(SB);C 16a,D;L	D,D;B	56a,M;A$0,H;B	M,F;u	H,F;L	F,F;T	a3;L	M,M;T	a1
B	m+0(FP),F
U	a2;a1:A	D,52a;A	D,J
B	m+0(FP),D
B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB)
B	m+0(FP),F
A	52a,D;a2:A	48a,H;A	H,80(F)
A D,r0+16(FP)
c
a3:
B	m+0(FP),D
B D,(f);O ·gcasmFwdFn11422(SB)
B	m+0(FP),H
K	40(H),$0;T	a4;O Hp0(SB);U	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:U	a5

TEXT ·Fn11550(SB),$88-32
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B l3+24(FP),G
B	32(D),F;A	80(D),N;A	N,76a;E-32(N),S;A	S,80(D);E-16(N),S;A$4,(F)(S*1);E-24(N),S;B	G,(F)(S*1);A	J,S;A	H,P;AJ(P)(F*1),V;AA(V),V;A(F)(S*1),J;K	V,$57;AS	a3;K	V,$47;AS	a0;K	V,$45;T	a3;E	1(H),S;W(S)(F*1),S;R$-58,S;W	R9B,S;K	S,$246;AH	a3;a0:W(F)(P*1),S;K	S,$45;AZ	R11B;W	R11B,V;E(V)(H*1),X;A	X,X;j	F,X;AA(X),X;K	M,$1;Av	R13B;W	R13B,Z;g	X,$48;AZ	R15B;W	R15B,d;L	Z,d;T	a2;A	M,Z;k	V,Z;K	Z,$19;AS	a1;K	S,$45;A$1,S;A$2,Z;Ah	Z,S;E-8(N),Z;j$-48,X;A	Z,Z;B	X,(F)(Z*1);K	M,S;Y	a7;A	V,S;At	V;R	M,V;E(S)(H*1),S;E	1(S),S;U	ac;a1:Q	G,G;U	a6;a2:Q	G,G;U	a6;a3:E-24(N),G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn13293(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;a4:A	76a,D;A	D,80(F)
c
a5:
c
a6:L	G,G;Y	a3;E-8(N),G;B(F)(G*1),H;E-24(N),M;B D,(f);A J,8a;B H,16a;A M,24a;O ·gcasmFwdFn13303(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a5;U	a4;a7:W(F)(P*1),S;K	S,$45;T	a9;AJ-1(X),S;AV	S,S;AD	a8;Q	G,G;U	a6;a8:BB	X;B	X,(F)(Z*1);U	aa;a9:AV	X,X;AD	aa;Q	G,G;U	a6;aa:A$1,G;U	a6;ab:z	V;q	S;ac:A	S,d;W(F)(d*1),d;R$-48,d;W	R15B,G;K	G,$9;Ad	ad;j	X,X;AJ(X)(X*4),X;A	d,d;W	R15B,d;j	d,X;B	X,(F)(Z*1);K	V,$1;T	ab;U	a7;ad:Q	G,G;U	a6

TEXT ·Fn11552(SB),$88-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;A	80(D),N;A	N,76a;E-32(N),S;A	S,80(D);E-16(N),S;A	J,P;A	H,V;AJ(V)(F*1),X;L	G,G;A$2,Z;A$3,d;u	d,Z;A	Z,(F)(S*1);AA(X),S;A(F)(P*1),J;K	S,$57;AS	a3;K	S,$47;AS	a0;K	S,$45;T	a3;E	1(H),S;W(S)(F*1),S;R$-58,S;W	R9B,S;K	S,$246;AH	a3;a0:W(F)(V*1),S;K	S,$45;AZ	R10B;W	R10B,P;E(P)(H*1),X;A	X,X;j	F,X;AA(X),X;K	M,$1;Av	R13B;W	R13B,Z;g	X,$48;AZ	R15B;W	R15B,d;L	Z,d;T	a2;A	M,Z;k	P,Z;K	Z,$19;AS	a1;K	S,$45;A$1,S;A$2,Z;Ah	Z,S;E-8(N),Z;j$-48,X;A	Z,Z;B	X,(F)(Z*1);K	M,S;Y	a7;A	P,S;At	P;R	M,P;E(S)(H*1),S;E	1(S),S;U	ac;a1:Q	G,G;U	a6;a2:Q	G,G;U	a6;a3:E-24(N),G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn13293(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;a4:A	76a,D;A	D,80(F)
c
a5:
c
a6:L	G,G;Y	a3;E-8(N),G;B(F)(G*1),H;E-24(N),M;B D,(f);A J,8a;B H,16a;A M,24a;O ·gcasmFwdFn13303(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a5;U	a4;a7:W(F)(V*1),S;K	S,$45;T	a9;AJ-1(X),S;AV	S,S;AD	a8;Q	G,G;U	a6;a8:BB	X;B	X,(F)(Z*1);U	aa;a9:AV	X,X;AD	aa;Q	G,G;U	a6;aa:A$1,G;U	a6;ab:z	P;q	S;ac:A	S,d;W(F)(d*1),d;R$-48,d;W	R15B,G;K	G,$9;Ad	ad;j	X,X;AJ(X)(X*4),X;A	d,d;W	R15B,d;j	d,X;B	X,(F)(Z*1);K	P,$1;T	ab;U	a7;ad:Q	G,G;U	a6

TEXT ·Fn11553(SB),$88-32
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AF l3+24(FP),X0
B	32(D),F;A	80(D),G;A	G,76a;E-32(G),N;A	N,80(D);E-16(G),N;A$5,(F)(N*1);E-24(G),N;AF	X0,(F)(N*1);A	J,N;A	H,S;AJ(S)(F*1),P;AA(P),P;A(F)(N*1),J;K	P,$57;AS	a3;K	P,$47;AS	a0;K	P,$45;T	a3;E	1(H),N;W(N)(F*1),N;R$-58,N;W	R8B,N;K	N,$246;AH	a3;a0:W(F)(S*1),N;K	N,$45;AZ	R10B;W	R10B,P;E(P)(H*1),V;A	V,V;j	F,V;AA(V),V;K	M,$1;Av	R12B;W	R12B,X;g	V,$48;AZ	R13B;W	R13B,Z;L	X,Z;T	a2;A	M,X;k	P,X;K	X,$19;AS	a1;K	N,$45;A$1,N;A$2,X;Ah	X,N;E-8(G),X;j$-48,V;A	X,X;B	V,(F)(X*1);K	M,N;Y	a7;A	P,N;At	P;R	M,P;E(N)(H*1),N;E	1(N),N;U	ac;a1:Q	N,N;U	a6;a2:Q	N,N;U	a6;a3:R$-24,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn13293(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;a4:A	76a,D;A	D,80(F)
c
a5:
c
a6:L	N,N;Y	a3;E-8(G),N;B(F)(N*1),H;E-24(G),M;B D,(f);A J,8a;B H,16a;A M,24a;O ·gcasmFwdFn13303(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a5;U	a4;a7:W(F)(S*1),N;K	N,$45;T	a9;AJ-1(V),N;AV	N,N;AD	a8;Q	N,N;U	a6;a8:BB	V;B	V,(F)(X*1);U	aa;a9:AV	V,V;AD	aa;Q	N,N;U	a6;aa:A$1,N;U	a6;ab:z	P;q	N;ac:A	N,Z;W(F)(Z*1),Z;R$-48,Z;W	R13B,d;K	d,$9;Ad	ad;j	V,V;AJ(V)(V*4),V;A	Z,Z;W	R13B,Z;j	Z,V;B	V,(F)(X*1);K	P,$1;T	ab;U	a7;ad:Q	N,N;U	a6

TEXT ·Fn11747(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,60a;E-16(M),G;A	G,80(D);E-4(M),N;A	N,68a;A$0,(F)(N*1);E	28(J),N;A(N)(F*1),J;A	G,N;E-4(M),S;A	S,(F)(N*1);A$9324597,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;K	D,$-1;Y	a3;B	F,D;B D,(f);O ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),F
A	l1+12(FP),G
E	8(G),N;A$775,(F)(N*1);A	G,N;A	D,(F)(N*1);A	68a,N;A(N)(F*1),J;E	17(J),S;W(S)(F*1),S;AN$4,S;AH	a0;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn11543(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;L	D,D;T	a1;B	32(H),F
A	l1+12(FP),G
A	68a,N;a0:B	·_consts+952(SB),S;A(S)(F*1),S;L	S,S;T	a6;U	a4;a1:B	H,F;U	a3;a2:
c
a3:A	60a,D;A	D,80(F)
c
a4:Q	D,D;a5:A	D,64a;A(F)(N*1),F;A	D,J;Q	M,M;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn11748(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),F;A	68a,N;A(N)(F*1),H;A	64a,J;A$1,M
A	l1+12(FP),G
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn11748(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;U	a3;a6:E	12(S),P;A(P)(F*1),P;L	P,P;Y	a7;E	12(P),V;A	P,P;W(F)(P*1),P;A(V)(F*1),V;K	P,$1;T	a9;L	V,V;T	a8;a7:R$32,S;A(S)(F*1),S;L	S,S;T	a6;U	a4;a8:A	V,D;U	a5;a9:A	V,D;U	a5

TEXT ·Fn11967(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
A	80(D),F;A	F,56a;E-16(F),S;R$-4,F;j	32(D),F;A	S,80(D);A	N,(F);Q	J,J;A	G,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13851(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;A	D,60a;B	32(F),N;B	·_consts+1080(SB),S;W(N)(S*1),S;K	S,$1;T	a0
A	l0+8(FP),J
A	l1+12(FP),H
A	l2+16(FP),M
A	D,G;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn13613(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),N;A	60a,D
B	m+0(FP),F
a0:j	·_consts+1088(SB),N;C(N),N;B	64(F),S;g	S,N;w	a6;B	56(F),S;s$4,N;B(S)(N*1),P;B	8(S)(N*1),N;B	Ty8(SB),J;g	P,J;T	a5;B(N),S
A	l0+8(FP),J
A	l1+12(FP),H
A	l2+16(FP),M
A	D,G;B	F,D;B	N,F;n$-32;O	S;n$32
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;A	60a,J;E	4(J),F;A(F)(H*1),F;AN$6,F;AH	a4;A	J,G;A(G)(H*1),M;E-1(M),N;A	N,(H)(G*1);K	M,$1;T	a4;AN$7,F;AO	a1;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
U	a4;a1:B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:
c
a3:B	H,D;a4:A	56a,H;A	H,80(D)
c
a5:B	P,D;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);AK	D,D

TEXT ·Fn12015(SB),$0-12
I
B m+0(FP),D
B	32(D),H;B	·_consts+1096(SB),F;A(F)(H*1),F;L	F,F;T	a0;B	·_consts+952(SB),F;A(F)(H*1),F;L	F,F;T	a1;Q	F,F;a0:A	F,D
A D,r0+8(FP)
c
a1:E	12(F),J;A(J)(H*1),J;L	J,J;Y	a2;A	J,G;W(H)(G*1),G;K	G,$1;T	a3;a2:R$32,F;A(F)(H*1),F;L	F,F;T	a1;U	a4;a3:R$104,J;A(J)(H*1),F;U	a0;a4:Q	F,F;U	a0

TEXT ·Fn12048(SB),$56-40
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
B	32(D),F;A	80(D),X;E-16(X),Z;A	Z,80(D);E	8(J),Z;A(Z)(F*1),Z;A	G,G;R$20,Z;A	Z,(F)(G*1);E	12(J),G;A(F)(G*1),Z;L	Z,Z;Y	a0;A	N,N;A$9362338,(F)(N*1);A(G)(F*1),N;R$4,N;A(F)(N*1),N;R$20,N;U	a1;a0:A	N,Z;A$9844351,(F)(Z*1);A$9844351,N;a1:
B	D,m+0(FP)
A	X,44a;A	S,M;A	N,(F)(M*1);A(G)(F*1),G;E	4(H),M;B(F)(M*1),M;E-8(X),N;B	M,(F)(N*1);E-8(X),J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11832(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	am;B	32(F),H
A	l6+32(FP),J
A	J,J;A	D,(H)(J*1)
A	l2+16(FP),D
L	D,D;Y	ak;E	8(D),J;W(J)(H*1),J;K	J,$10;T	a2;A	D,D;A(D)(H*1),M;E	16(M),D;W(D)(H*1),J;R$8,M;U	a3;a2:A	D,M;a3:W	BL,D;R$-2,D;C	D,D;g	D,$17;Ad	aj;AJ ·Fn12048_jt267(SB),J;U(J)(D*8);t$0x0F;t$0x1F;t$0x80;AT$0x6C6EFFEE;t$0x0F;t$0x1F;t$0x80;AT$0x93910011;U a4;t$0x0F;t$0x1F;t$0x80;AT$0x6C43860C;t$0x0F;t$0x1F;t$0x80;AT$0x93BC79F3;U a5;t$0x0F;t$0x1F;t$0x80;AT$0x6C469716;t$0x0F;t$0x1F;t$0x80;AT$0x93B968E9;U a6;t$0x0F;t$0x1F;t$0x80;AT$0x6C46A661;t$0x0F;t$0x1F;t$0x80;AT$0x93B9599E;U a7;t$0x0F;t$0x1F;t$0x80;AT$0x719F6E2C;t$0x0F;t$0x1F;t$0x80;AT$0x8E6091D3;U a8;t$0x0F;t$0x1F;t$0x80;AT$0x719C8284;t$0x0F;t$0x1F;t$0x80;AT$0x8E637D7B;U a9;t$0x0F;t$0x1F;t$0x80;AT$0x719C7A05;t$0x0F;t$0x1F;t$0x80;AT$0x8E6385FA;U aa;t$0x0F;t$0x1F;t$0x80;AT$0x71AAF404;t$0x0F;t$0x1F;t$0x80;AT$0x8E550BFB;U ab;t$0x0F;t$0x1F;t$0x80;AT$0x71A27F36;t$0x0F;t$0x1F;t$0x80;AT$0x8E5D80C9;U ag;t$0x0F;t$0x1F;t$0x80;AT$0x71AAE81F;t$0x0F;t$0x1F;t$0x80;AT$0x8E5517E0;U ac;t$0x0F;t$0x1F;t$0x80;AT$0x71A7E4AD;t$0x0F;t$0x1F;t$0x80;AT$0x8E581B52;U ad;t$0x0F;t$0x1F;t$0x80;AT$0x71A4BF3F;t$0x0F;t$0x1F;t$0x80;AT$0x8E5B40C0;U ae;t$0x0F;t$0x1F;t$0x80;AT$0x71A4CE8A;t$0x0F;t$0x1F;t$0x80;AT$0x8E5B3175;U af;t$0x0F;t$0x1F;t$0x80;AT$0x7187E4BE;t$0x0F;t$0x1F;t$0x80;AT$0x8E781B41;U ah;t$0x0F;t$0x1F;t$0x80;AT$0x7185A302;t$0x0F;t$0x1F;t$0x80;AT$0x8E7A5CFD;U ai;a4:A$8905609,D;U	al;a5:A$8879606,D;U	al;a6:A$8482294,D;U	al;a7:A$8524692,D;U	al;a8:A$8850815,D;U	al;a9:A$8423666,D;U	al;aa:A	M,D;A(D)(H*1),D;R$16,D;A(D)(H*1),D;R$4,D;A(H)(D*1),D;R$20,D;U	al;ab:A$8987399,D;U	al;ac:A$8952984,D;U	al;ad:A$8952703,D;U	al;ae:A$9017202,D;U	al;af:A$9023364,D;U	al;ag:O Hp0(SB);U	an;ah:A$8787396,D;U	al;ai:A$8524527,D;U	al;aj:A$8793884,D;U	al;ak:A$8926596,D;al:
A	l7+36(FP),J
A	J,J;A	D,(H)(J*1);A	44a,D;A	D,80(F)
c
am:
c
an:U	an

TEXT ·Fn12141(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	8(H),N;A(N)(F*1),N;E	4(H),S;A(S)(F*1),M;E	8(M),S;A(S)(F*1),S;E(N)(J*1),G;K	S,$4;T	a0;E(N)(J*1),N;E	8(N),N;A	N,N;A(F)(N*1),N;K	N,$4;Y	a1;a0:B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn12140(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3
A D,r0+16(FP)
c
a1:E	12(H),N;A	G,G;B(G)(F*1),G;AJ	1(G),S;A(N)(F*1),N;g	S,$1;Ad	a5;K	S,$1;Y	a2;Q	D,D;U	a9;a2:B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn12142(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:
A D,r0+16(FP)
c
a5:A	M,M;B(M)(F*1),D;g	G,$-1;T	a6;Q	D,D;U	a9;a6:B	F,M;g	G,$-1;T	a7;BB	D;Q	F,F;U	a8;a7:CQO;IDIVQ	G;a8:B	F,D;B	M,F;a9:E(N)(J*1),G;E(N)(J*1),J;E	8(J),J;A	J,J;A$4,(F)(J*1);A	G,J;B	D,(F)(J*1);E	28(H),D
A D,r0+16(FP)
c

TEXT ·Fn12143(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	8(H),N;E	4(H),S;A(S)(F*1),S;E(S)(J*1),P;E	8(P),P;A	P,P;A(F)(P*1),P;A(N)(F*1),G;E(S)(J*1),M;K	P,$4;T	a0;E	8(G),N;A(N)(F*1),N;K	N,$4;Y	a1;a0:B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn12140(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3
A D,r0+16(FP)
c
a1:E	12(H),N;A	G,G;B(G)(F*1),G;AJ	1(G),S;A(N)(F*1),N;g	S,$1;Ad	a5;K	S,$1;Y	a2;Q	D,D;U	a9;a2:B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn12142(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:
A D,r0+16(FP)
c
a5:A	M,M;B(M)(F*1),D;g	G,$-1;T	a6;Q	D,D;U	a9;a6:B	F,M;g	G,$-1;T	a7;BB	D;Q	F,F;U	a8;a7:CQO;IDIVQ	G;a8:B	F,D;B	M,F;a9:E(N)(J*1),G;E(N)(J*1),J;E	8(J),J;A	J,J;A$4,(F)(J*1);A	G,J;B	D,(F)(J*1);E	28(H),D
A D,r0+16(FP)
c

TEXT ·Fn12380(SB),$88-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	J,S;A	H,(F)(S*1);E	4(H),P;A(P)(F*1),V;E(V)(J*1),X;E	8(X),X;A	X,X;W(X)(F*1),X;R	J,V;K	X,$12;T	a0;A	V,X;A(X)(F*1),V;a0:B	S,72a;A	P,68a;E	8(H),X;E	32(H),Z;A(Z)(F*1),Z;E(Z)(J*1),d;E	8(d),d;A	d,d;W(d)(F*1),G;A(X)(F*1),X;E(Z)(J*1),M;L	G,G;T	a1;A$1,(F)(d*1);a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,G;A	J,N;A	V,J;A	X,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn12379(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;A	68a,F;A(F)(H*1),F
A	l0+8(FP),G
E(G)(F*1),M;E	9(M),M;A	M,M;W(M)(H*1),M;R	G,F;L	M,M;Y	a4;A	F,F;A(H)(F*1),G;A(G)(H*1),M;E-1(M),N;A	N,(H)(G*1);K	M,$1;T	a4;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:Q	D,D
A D,r0+16(FP)
c
a3:B	32(H),H;a4:B	72a,F;A(H)(F*1),D;R$56,D
A D,r0+16(FP)
c

TEXT ·Fn12392(SB),$88-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	J,S;B	S,72a;A	H,(F)(S*1);E	8(H),P;A(P)(F*1),P;E(P)(J*1),V;E	8(V),V;A	V,V;W(V)(F*1),V;E(P)(J*1),X;L	V,V;T	a0
A	H,l1+12(FP)
A	J,H;A	P,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn12090(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),F
A	l1+12(FP),H
A	l0+8(FP),J
B	72a,S;A$28089048,X;a0:E	32(H),P;A	P,68a;A(P)(F*1),V;E(V)(J*1),Z;E	8(Z),Z;A	Z,Z;W(F)(Z*1),Z;R	J,V;K	Z,$12;T	a1;A	V,Z;A(F)(Z*1),V;a1:E	16(J),F;A	V,M;A	H,G;A	J,N;A	F,J;A	X,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn12390(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;A	68a,F;A(F)(H*1),F
A	l0+8(FP),G
E(G)(F*1),M;E	9(M),M;A	M,M;W(M)(H*1),M;R	G,F;L	M,M;Y	a4;A	F,F;A(H)(F*1),G;A(G)(H*1),M;E-1(M),N;A	N,(H)(G*1);K	M,$1;T	a4;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn13802(SB)
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:Q	D,D
A D,r0+16(FP)
c
a3:B	32(H),H;a4:B	72a,F;A(H)(F*1),D;R$56,D
A D,r0+16(FP)
c

TEXT ·Fn12463(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	4(H),G;A(G)(F*1),G;E	8(H),M;A(M)(F*1),M;E(M)(J*1),N;E	8(N),N;A	N,N;W(N)(F*1),S;R	J,G;R	J,M;K	S,$6;T	a1;A	M,J;A(J)(F*1),J;E	4(J),M;W(M)(F*1),M;AN$6,M;AH	a0;A	J,M;q(F)(M*1);a0:E	16(H),M;A(M)(F*1),M;E(G)(M*4),G;A	G,G;A	J,(F)(G*1);U	a3;a1:
B	D,m+0(FP)
A	H,l1+12(FP)
A	G,40a;A	J,S;B	S,48a;A	H,(F)(S*1);W(N)(F*1),F;L	F,F;T	a2;A	M,44a;B D,(f);A J,8a;O ·gcasmFwdFn12086(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A	44a,M;a2:A	M,J;B D,(f);A J,8a;O ·gcasmFwdFn13655(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;B	32(H),F
A	l1+12(FP),J
R$16,J;A(J)(F*1),J;A	40a,G;E(G)(J*4),J;A	J,J;A	D,(F)(J*1);B	48a,J;A(J)(F*1),H;a3:E	28(H),D
A D,r0+16(FP)
c
a4:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn12738(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	J,G;B	G,48a;A	H,(F)(G*1);E	4(H),N;A(N)(F*1),N;E(J)(N*1),S;E	8(S),S;A	S,S;W(S)(F*1),S;R	J,N;K	S,$8;Y	a4;K	S,$10;T	a0;A	N,N;A(N)(F*1),N;E	16(N),S;W(S)(F*1),S;K	S,$8;Y	a3;a0:L	S,S;T	a1;B D,(f);A J,8a;O ·gcasmFwdFn12084(SB)
B	m+0(FP),D
K	40(D),$0;T	a6;B	32(D),F;B	·_consts+544(SB),G;A(F)(G*1),G;L	G,G;T	a2;a1:Q	J,J;A$8542591,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a6;B	32(F),F;a2:B	48a,H;A(F)(H*1),D
A D,r0+16(FP)
c
a3:R$8,N;a4:E	9(N),H;W(H)(F*1),H;L	H,H;Y	a5;A	N,H;A(F)(H*1),H;q(F)(H*1);a5:A	N,J;B D,(f);A J,8a;O ·gcasmFwdFn11994(SB)
B	m+0(FP),H
K	40(H),$0;Y	a7;a6:Q	D,D
A D,r0+16(FP)
c
a7:B	32(H),H;B	48a,F;A(F)(H*1),D
A D,r0+16(FP)
c

TEXT ·Fn12931(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	J,G;A	H,(F)(G*1);E	8(J),M;A(M)(F*1),M;E	204(M),N;W(N)(F*1),F;AN$1,F;AO	a0;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn12917(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a1
A D,r0+16(FP)
c
a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
B	G,48a;A	M,44a;E	56(M),J;B D,(f);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A	44a,J;R$72,J;B D,(f);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),H
K	40(H),$0;Y	a2;a1:Q	D,D
A D,r0+16(FP)
c
a2:B	32(H),H;A	44a,F;E	80(F),J;A$4,(H)(J*1);E	64(F),J;A$1,(H)(J*1);E	112(F),J;B(H)(J*1),G;INCQ	G;E	72(F),M;B	G,(H)(M*1);B	G,(H)(J*1)
A	l1+12(FP),J
E	27(J),G;W(G)(H*1),G;L	G,G;Y	a3;E	12(J),G;A(G)(H*1),G
A	l0+8(FP),M
E(M)(G*1),N;R$104,F;A	N,(H)(F*1);E(M)(G*1),F;E	8(F),F;A	F,F;A$1,(H)(F*1);U	a4;a3:R$104,F;A$0,(H)(F*1);a4:B	48a,F;A	J,(H)(F*1);A$1,D
A D,r0+16(FP)
c

TEXT ·Fn13022(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	4(H),G;A(G)(F*1),G;R$8,G;W(F)(G*1),G;K	G,$2;AO	a6;E	12(H),G;E	16(H),M;A(M)(F*1),M;r$3,M;A(G)(F*1),G;L	M,M;T	a0;A$1,M;U	a2;a0:K	M,$1;T	a1;A$2,M;U	a2;a1:A$3,M;a2:
B	D,m+0(FP)
E(J)(G*1),G;E	8(G),G;A	G,G;A	M,(F)(G*1);B	·_consts+1104(SB),G;A(F)(G*1),M;E-1(M),N;A	N,(F)(G*1);E	8(H),G;A(G)(F*1),H;K	M,$1;T	a3
A	J,l0+8(FP)
A	H,44a;B	·_consts+1104(SB),H;A$65536,(F)(H*1);B	120(D),H;B	128(D),F;B	712(H),H;B	D,J;B	F,D;n$-24;O	H;n$24
B	m+0(FP),D
B	32(D),F;A	44a,H
A	l0+8(FP),J
a3:j	·_consts+1112(SB),F;W(F),F;K	F,$1;T	a4;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn12112(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;A	D,H;a4:A	H,D
A D,r0+16(FP)
c
a5:Q	D,D
A D,r0+16(FP)
c
a6:E	28(H),D
A D,r0+16(FP)
c

TEXT ·Fn13023(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	4(H),G;A(G)(F*1),G;E(G)(J*1),G;E	8(G),G;A	G,G;W(F)(G*1),G;K	G,$2;AO	a6;E	12(H),G;E	16(H),M;A(M)(F*1),M;r$3,M;A(G)(F*1),G;L	M,M;T	a0;A$1,M;U	a2;a0:K	M,$1;T	a1;A$2,M;U	a2;a1:A$3,M;a2:
B	D,m+0(FP)
E(G)(J*1),G;E	8(G),G;A	G,G;A	M,(F)(G*1);B	·_consts+1104(SB),G;A(F)(G*1),M;E-1(M),N;A	N,(F)(G*1);E	8(H),G;A(G)(F*1),H;K	M,$1;T	a3
A	J,l0+8(FP)
A	H,44a;B	·_consts+1104(SB),H;A$65536,(F)(H*1);B	120(D),H;B	128(D),F;B	712(H),H;B	D,J;B	F,D;n$-24;O	H;n$24
B	m+0(FP),D
B	32(D),F;A	44a,H
A	l0+8(FP),J
a3:j	·_consts+1112(SB),F;W(F),F;K	F,$1;T	a4;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn12112(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;A	D,H;a4:A	H,D
A D,r0+16(FP)
c
a5:Q	D,D
A D,r0+16(FP)
c
a6:E	28(H),D
A D,r0+16(FP)
c

TEXT ·Fn1316(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,56a;E-32(M),G;A	G,60a;A	G,80(D);E	28(J),G;A(G)(F*1),J;E-12(M),G;E-8(M),N;A	N,(F)(G*1);E-16(M),G;E-4(M),N;A	N,(F)(G*1);R$-16,M;A$8635180,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G;K	D,$-1;Y	a3
A	l0+8(FP),N
R$16,N;A(N)(G*1),N;E-16(N),S;A	S,S;A(S)(G*1),S;L	S,S;T	a0;R$16,N;A(N)(G*1),N;R$4,N;A(N)(G*1),N;A	60a,M;A	M,S;A	N,(G)(S*1);B	F,D;Q	J,J;A$9202913,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G;U	a3;a0:A	S,N;A(N)(G*1),J;A	56a,N;E-4(N),S;A(S)(G*1),H;R$-8,N;A(N)(G*1),M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn15445(SB)
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:
c
a2:B	32(F),G;a3:
A	l1+12(FP),D
R$8,D;A$3,(G)(D*1);A	56a,D;A	D,80(F)
c

TEXT ·Fn13274(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	20(J),G;E	8(J),M;W(M)(F*1),M;A(F)(G*1),G;AN$2,M;AO	a0;K	H,G;AO	a1;R$16,J;A	H,M;y$4,M;R(F)(J*1),M;E	8(M),J;U	a6;a0:K	H,G;AO	a1;R$16,J;A	H,M;y$5,M;R(F)(J*1),M;E	8(M),J;U	a3;a1:A	H,D
A D,r0+16(FP)
c
a2:R$32,J;a3:A	J,M;W(M)(F*1),M;L	M,M;T	a1;q	H;K	G,H;T	a2;a4:A	G,H;U	a1;a5:R$16,J;a6:A	J,M;W(M)(F*1),M;L	M,M;T	a1;q	H;K	G,H;T	a5;U	a4

TEXT ·Fn1331(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;L	J,J;T	a0;Q	G,G;U	a2;a0:A	J,G;A(G)(F*1),G;L	G,G;T	a1;Q	G,G;U	a2;a1:A	G,G;A(G)(F*1),G;a2:
B	D,m+0(FP)
L	G,G;Y	a5;R$60,G;A(G)(F*1),J;L	J,J;Y	a4
A	H,l1+12(FP)
A	J,52a;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a;E	28(D),J;r$-8,J
B	m+0(FP),D
B D,(f);A J,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a6;B	32(H),F;E	16(D),G;A	60a,M;A	M,(F)(G*1);E	8(D),G;B$0,(F)(G*1);A	D,G;B$94489280513,N;B	N,(F)(G*1);L	M,M;Y	a3;A	D,56a;B	F,64a;E	20(D),J;B	H,D;A	52a,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	56a,D;B	64a,F;A	60a,M;a3:
A	l1+12(FP),H
E	8(H),J;A$262,(F)(J*1);A	H,H;A	D,(F)(H*1);E(D)(M*1),H;E	20(H),H;A	H,H;AB$0,(F)(H*1);Q	D,D
A D,r0+16(FP)
c
a4:R$8,H;A$1,(F)(H*1);Q	D,D
A D,r0+16(FP)
c
a5:A$11,J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),F
K	40(F),$0;Y	a7;a6:Q	D,D
A D,r0+16(FP)
c
a7:A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn1333(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	96(D),G;A	F,M;k	G,F;K	F,$65536;AD	a0;O Hp0(SB);U	ac;a0:E-32(M),F;B	32(D),G;A	F,80(D);L	J,J;T	a1;Q	F,F;U	a3;a1:A	J,F;A(F)(G*1),F;L	F,F;T	a2;Q	F,F;U	a3;a2:A	F,F;A(F)(G*1),F;a3:
B	D,m+0(FP)
L	F,F;Y	a7;E	8(H),M;W(G)(M*1),M;K	M,$1;Y	a4;A	F,56a;A	H,H;A(H)(G*1),J;R$20,J;A	J,52a;B D,(f);A J,8a;O ·gcasmFwdFn15124(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a9;L	D,D;T	a5;B	H,D;a4:A$8856294,J;Q	H,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13880(SB)
B	m+0(FP),F
K	40(F),$0;T	a9;A$-1,D;U	a8;a5:A	D,J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn15129(SB)
B	m+0(FP),D
K	40(D),$0;T	a9;B	32(D),G;A	56a,M;R$60,M;A	M,60a;A(M)(G*1),J;L	J,J;Y	a6;B	·_consts+16(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	ab;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty3(SB),G;g	S,G;T	aa;B(F),H;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a9;a6:A	52a,J;B D,(f);A J,8a;O ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a9;B	32(H),F;A	60a,J;A	D,(F)(J*1);B	H,F;Q	D,D;U	a8;a7:A$11,J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),F
K	40(F),$0;T	a9;A$-1,D;a8:R$32,80(F)
A D,r0+16(FP)
c
a9:Q	D,D
A D,r0+16(FP)
c
aa:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:U	ac

TEXT ·Fn1336(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;L	J,J;T	a0;Q	G,G;U	a2;a0:A	J,G;A(G)(F*1),G;L	G,G;T	a1;Q	G,G;U	a2;a1:A	G,G;A(G)(F*1),G;a2:
B	D,m+0(FP)
L	G,G;Y	a5;R$56,G;A(G)(F*1),J;L	J,J;Y	a4
A	H,l1+12(FP)
A	J,52a;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a;E	28(D),J;r$-8,J
B	m+0(FP),D
B D,(f);A J,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a6;B	32(H),F;E	16(D),G;A	60a,M;A	M,(F)(G*1);E	8(D),G;B$0,(F)(G*1);A	D,G;B$94489280513,N;B	N,(F)(G*1);L	M,M;Y	a3;A	D,56a;B	F,64a;E	20(D),J;B	H,D;A	52a,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	56a,D;B	64a,F;A	60a,M;a3:
A	l1+12(FP),H
E	8(H),J;A$262,(F)(J*1);A	H,H;A	D,(F)(H*1);E(D)(M*1),H;E	20(H),H;A	H,H;AB$0,(F)(H*1);Q	D,D
A D,r0+16(FP)
c
a4:R$8,H;A$1,(F)(H*1);Q	D,D
A D,r0+16(FP)
c
a5:A$11,J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn1428(SB)
B	m+0(FP),F
K	40(F),$0;Y	a7;a6:Q	D,D
A D,r0+16(FP)
c
a7:A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn13417(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a1;B	32(D),H;E	16(J),F;A(H)(F*1),F;K	F,$4;T	a2;K	J,$8879586;T	a0;Q	N,N;U	au;a0:E	20(J),G;A$8879606,D;A$4,M;U	as;a1:Q	D,D
A D,r0+16(FP)
c
a2:K	F,$3;T	a4;K	J,$8578796;T	a3;Q	N,N;U	aq;a3:E	20(J),G;A$8578816,D;A$3,M;U	ao;a4:K	F,$2;T	aa;K	J,$8746093;T	a5;Q	M,M;U	a9;a5:E	20(J),F;A$8746113,D;A$2,G;U	a7;a6:z	G;q	F;q	D;a7:A	F,M;W(M)(H*1),M;B	·_consts+1120(SB),N;R	N,M;W(M)(H*1),M;A	D,S;W(S)(H*1),S;R	S,N;W(N)(H*1),N;K	N,M;T	a8;K	G,$1;T	a6;Q	M,M;U	a9;a8:k	N,M;a9:L	M,M;Y	ab;aa:E	20(J),F;U	ad;ab:A$1,D
A D,r0+16(FP)
c
ac:A	J,F;ad:E	1(F),J;A	F,G;j	H,G;AA(G),G;W	SIB,M;K	M,$32;T	ae;A	J,F;U	ad;ae:E-14(G),N;K	N,$-6;Ad	ac;K	M,$43;T	af;A$1,D;U	ag;af:K	M,$45;T	ah;Q	D,D;ag:A	J,M;j	H,M;AA(M),G;U	ai;ah:A	F,J;A$1,D;ai:E-48(G),F;K	F,$9;Ad	aj;q	J;Q	G,G;U	am;aj:Q	H,H;ak:A	H,F;Ag	H;L	D,D;u	H,F;L	F,F;Al	CL;W	CL,D
A D,r0+16(FP)
c
al:q	J;am:R	G,G;E(G)(G*4),G;k	F,G;A	J,F;j	H,F;AA(F),F;R$-48,F;K	F,$10;AH	al;A	G,H;U	ak;an:z	M;q	G;q	D;ao:A	G,N;W(N)(H*1),N;B	·_consts+1120(SB),S;R	S,N;W(N)(H*1),N;A	D,P;W(P)(H*1),P;R	P,S;W(S)(H*1),S;K	S,N;T	ap;K	M,$1;T	an;Q	N,N;U	aq;ap:k	S,N;aq:L	N,N;T	a4;A$1,D
A D,r0+16(FP)
c
ar:z	M;q	G;q	D;as:A	G,N;W(N)(H*1),N;B	·_consts+1120(SB),S;R	S,N;W(N)(H*1),N;A	D,P;W(P)(H*1),P;R	P,S;W(S)(H*1),S;K	S,N;T	at;K	M,$1;T	ar;Q	N,N;U	au;at:k	S,N;au:L	N,N;T	a2;A$1,D
A D,r0+16(FP)
c

TEXT ·Fn13424(SB),$40-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;Af	a3;E-16(N),G;B	32(D),M;A	G,80(D);K	H,$1;T	a0;E	38(J),S;W(M)(S*1),S;K	S,$1;Y	a1;a0:E	20(J),S;A(S)(M*1),S;L	S,S;T	a2;U	ah;a1:E	24(J),P;A(P)(M*1),S;a2:R$20,S;A	S,H;U	a6;a3:O Hp0(SB);a4:AK	D,D;U	a4;a5:A	P,S;a6:E	1(S),P;A	S,V;j	M,V;AA(V),V;W	R11B,X;K	X,$32;T	a7;A	P,S;U	a6;a7:E-14(V),Z;K	Z,$-6;Ad	a5;K	X,$43;T	a8;A$1,F;U	a9;a8:K	X,$45;T	aa;Q	F,F;a9:A	P,X;j	M,X;AA(X),V;U	ab;aa:A	S,P;A$1,F;ab:E-48(V),S;K	S,$9;Ad	ac;q	P;Q	J,J;U	an;ac:Q	J,J;ad:
B	D,m+0(FP)
A	N,28a;A	J,S;Ag	J;L	F,F;u	J,S;K	S,$-1;T	ae;B	·_consts+792(SB),G;j	M,G;C(G),G;B	64(D),M;g	M,G;w	al;B	56(D),M;s$4,G;B(G)(M*1),S;B	8(G)(M*1),F;B	Ty4(SB),J;g	S,J;T	ak;B(F),G;A$9035563,J;A$9,H;O	G
B	m+0(FP),G
K	40(G),$0;T	af;B	G,D;A	28a,N;U	ah;ae:A	G,S;A	H,(M)(S*1);B	·_consts+1128(SB),S;j	S,M;C(M),M;B	64(D),S;g	S,M;w	aj;B	56(D),S;s$4,M;B(M)(S*1),P;B	8(M)(S*1),F;B	Ty4(SB),J;g	P,J;T	ai;B(F),M;A$8635152,J;A	G,H;O	M
B	m+0(FP),G
K	40(G),$0;Y	ag;af:
c
ag:B	G,D;A	28a,N;ah:A	N,80(D)
c
ai:B	P,D;B	Ty1(SB),H;O	Tsig(SB);aj:O	Tbnd(SB);ak:B	S,D;B	Ty1(SB),H;O	Tsig(SB);al:O	Tbnd(SB);am:q	P;A	V,J;an:E(J)(J*1),V;E(V)(V*4),V;k	S,V;A	P,S;j	M,S;AA(S),S;R$-48,S;K	S,$10;AH	am;A	V,J;U	ad

TEXT ·Fn13450(SB),$64-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),N;A	G,S;k	N,G;K	G,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
B	32(D),G;E-32(S),N;A	N,80(D);E	28(J),N;A(G)(N*1),N;L	N,N;T	a3;E	16(J),N;A(N)(G*1),N;E	48(N),S;A(S)(G*1),J;L	J,J;Y	a2;R$52,N;AB$1,(G)(N*1);E	64(J),N;A(N)(G*1),N;R$20,N;A(N)(G*1),N;L	N,N;T	a1;E	72(J),F;B(G)(F*1),F;AV	F,F;Y	a4;Q	J,J;A$8858025,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;B	F,D;U	a4;a1:B	64(D),G;C	N,M;g	G,M;w	a7;B	56(D),G;s$4,M;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty3(SB),G;g	N,G;T	a6;A	S,52a;B(F),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),D;A	52a,F;A(F)(D*1),F;R$72,F;B$0,(D)(F*1);B	H,D;U	a4;a2:Q	J,J;A$9022345,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;B	F,D;U	a4;a3:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a5;B	H,D;a4:R$32,80(D)
c
a5:
c
a6:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn13503(SB),$48-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),F;E-32(F),N;B	32(D),S;A	N,80(D);L	J,J;Y	a1;E	16(J),P;A(P)(S*1),P;K	M,P;T	a0;E	20(J),H;A(S)(H*1),H;U	aj;a0:K	G,P;Y	ai;a1:L	H,H;T	a2;Q	H,H;U	aj;a2:B	·_consts+952(SB),G;A(S)(G*1),G;E-4(F),M;L	G,G;T	a3;K	F,$4;T	a5;A$9844351,G;U	aa;a3:E	12(G),P;A(P)(S*1),P;A	P,V;W(V)(S*1),V;K	V,$1;Y	a7;A	G,G;A(G)(S*1),G;E	24(G),X;W(S)(X*1),X;r$252,X;K	X,$204;T	a4;B	·_consts+1136(SB),X;A(S)(X*1),X;R$16,G;A(G)(S*1),G;E(X)(G*4),G;A	G,G;A(G)(S*1),P;A	P,G;W(G)(S*1),V;a4:E-1(V),G;W	SIB,G;K	G,$1;w	a7;K	F,$4;Y	a6;a5:A	M,G;A$9844351,(S)(G*1);A$9844351,G;U	aa;a6:A$9844351,G;U	aa;a7:E	12(P),G;A(G)(S*1),G;K	F,$4;Y	a8;A	M,M;L	G,G;A$9844351,P;A$9362338,V;u	V,P;A	P,(S)(M*1);a8:L	G,G;T	a9;A$9844351,G;U	aa;a9:R$4,G;A(G)(S*1),G;R$20,G;aa:E-4(F),M;B	·_consts+952(SB),P;A(S)(P*1),P;A(M)(S*1),M;L	P,P;T	ab;Q	P,P;U	ag;ab:E	12(P),V;A(S)(V*1),V;A	V,X;W(X)(S*1),X;K	X,$1;Y	ad;A	P,P;A(P)(S*1),P;E	24(P),Z;W(S)(Z*1),Z;r$252,Z;K	Z,$204;T	ac;B	·_consts+1136(SB),Z;A(S)(Z*1),Z;R$16,P;A(S)(P*1),P;E(Z)(P*4),P;A	P,P;A(P)(S*1),V;A	V,P;W(P)(S*1),X;ac:K	X,$1;T	ae;ad:E	8(V),P;A(P)(S*1),P;R$20,P;U	ag;ae:K	X,$2;T	af;E	8(V),P;A(P)(S*1),P;E	20(P),V;L	P,P;A$8749315,P;u	V,P;U	ag;af:Q	P,P;ag:
B	D,m+0(FP)
A	F,36a;E-20(F),V;A	H,(S)(V*1);E-24(F),V;A	P,(S)(V*1);R$-28,F;A	M,(S)(F*1);A	N,F;A	G,(S)(F*1);A$8987082,J;A	N,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13878(SB)
B	m+0(FP),F
K	40(F),$0;T	ah;B	F,D;A	36a,F;Q	H,H;U	aj;ah:Q	D,D
A D,r0+24(FP)
c
ai:R$20,J;A(S)(J*1),H;aj:A	F,80(D);A	H,D
A D,r0+24(FP)
c

TEXT ·Fn13760(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;E	28(J),G;B$0,(F)(G*1);E	36(J),N;A$0,(F)(N*1);E	20(J),N;B$0,(F)(N*1);E	12(J),S;B$0,(F)(S*1);E	4(J),S;B$0,(F)(S*1);A	J,S;A	H,(F)(S*1);AB$1,(F)(G*1);L	M,M;T	a0;Q	D,D;U	a2;a0:
B	D,m+0(FP)
A	M,l2+16(FP)
A	N,60a;A	M,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	D,56a;E	28(D),J;r$-8,J
B	m+0(FP),D
B D,(f);A J,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),F;E	16(D),G;A	56a,M;A	M,(F)(G*1);E	8(D),G;B$0,(F)(G*1);A	D,G;B$94489280513,N;B	N,(F)(G*1);L	M,M;Y	a1;A	D,52a;B	F,64a;E	20(D),J;B	H,D
A	l2+16(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	52a,D;B	64a,F;A	56a,M;a1:E(D)(M*1),H;E	20(H),H;A	H,H;AB$0,(F)(H*1);A	60a,N;a2:A	D,(F)(N*1)
c
a3:
c

TEXT ·Fn13761(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	32(J),G;B$0,(F)(G*1);E	24(J),G;B$0,(F)(G*1);E	16(J),G;B$0,(F)(G*1);E	8(J),G;B$0,(F)(G*1);A	J,G;B$0,(F)(G*1);L	H,H;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	D,52a;E	28(D),J;r$-8,J
B	m+0(FP),D
B D,(f);A J,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),F;E	16(D),G;A	52a,M;A	M,(F)(G*1);E	8(D),G;B$0,(F)(G*1);A	D,G;B$94489280513,N;B	N,(F)(G*1);L	M,M;Y	a0;A	D,48a;B	F,56a;E	20(D),J;B	H,D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	48a,D;B	56a,F;A	52a,M;a0:E(D)(M*1),H;E	20(H),H;A	H,H;AB$0,(F)(H*1)
A	l0+8(FP),H
R$20,H;A	D,(F)(H*1)
c
a1:
c
a2:E	20(J),D;A$0,(F)(D*1)
c

TEXT ·Fn13868(SB),$40-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;W	Popcnt(SB),G;L	G,G;Y	a0;Q	D,D;POPCNTL	J,D;U	a1;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
B	F,24a;A	J,D;A D,(f);O ·gcasmBitsOnesCount32(SB);B 8a,D
A	l1+12(FP),H
B	24a,F
A	l0+8(FP),J
A	l2+16(FP),M
a1:K	D,$1;T	a4;BTSQ$32,J;BSFQ	J,D;K	D,$14;Ad	a3;C	D,D;A	H,J;B	D,H;A$1,G;y	H,G;L$30671,G;Y	a5;B	·_consts+1144(SB),D;W(D)(F*1),D;L	D,D;T	a2;B	·_consts+952(SB),D;A(F)(D*1),D;L	D,D;Y	a5;B	·_consts+1096(SB),H;A(H)(F*1),H;L	H,H;T	ad;L	D,D;T	a9;Q	H,H;U	ad;a2:B	·_consts+1160(SB),D;A(D)(F*1),D;A	J,H;A	D,(F)(H*1);B	·_consts+1168(SB),D;A(D)(F*1),D;U	a8;a3:A	H,J;U	a5;a4:A	H,J;a5:A	M,D;A$0,(F)(D*1);A	J,D;A$0,(F)(D*1);a6:B	·_consts+736(SB),D;A(D)(F*1),D;R$44,D;A(D)(F*1),D;A	J,H;A	D,(F)(H*1);a7:
c
a8:A	M,H;A	D,(F)(H*1);A	J,D;A(F)(D*1),D;L	D,D;Y	a6;U	a7;a9:E	12(D),H;A(H)(F*1),H;L	H,H;Y	aa;A	H,G;W(F)(G*1),G;K	G,$1;T	ab;aa:R$32,D;A(F)(D*1),D;L	D,D;T	a9;U	ac;ab:E	104(H),D;A(D)(F*1),H;U	ad;ac:Q	H,H;ad:A	J,D;A	H,(F)(D*1);B	·_consts+1152(SB),D;B(F)(D*1),D;g	D,$-1;T	a8;B	·_consts+952(SB),D;A(F)(D*1),D;L	D,D;T	ae;Q	D,D;U	a8;ae:E	12(D),H;A(H)(F*1),H;L	H,H;Y	af;A	H,G;W(F)(G*1),G;K	G,$1;T	ag;af:R$32,D;A(F)(D*1),D;L	D,D;T	ae;U	ak;ag:A	D,D;A(F)(D*1),D;L	D,D;T	ah;R$68,H;A(H)(F*1),H;R$20,H;A(H)(F*1),D;U	a8;ah:B	·_consts+544(SB),H;A(H)(F*1),H;L	H,H;Y	ai;E	24(D),H;W(H)(F*1),H;K	H,$149;T	ai;E	20(D),H;A(F)(H*1),H;L	H,H;T	ai;B	·_consts+1176(SB),H;A(H)(F*1),H;L	H,H;T	aj;ai:E	20(D),H;A(F)(H*1),D;U	a8;aj:R$20,H;A(H)(F*1),D;U	a8;ak:Q	D,D;U	a8

TEXT ·Fn13948(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;E	20(J),N;A(N)(F*1),N;E	228(N),S;A	S,60a;B	·_consts+1184(SB),P;B(F)(P*1),P;A(S)(F*1),V;AV	P,P;AW	a0;E(M)(V*1),X;K	P,X;AH	a3;a0:
B	D,m+0(FP)
A	M,l2+16(FP)
R$224,N;A	N,56a;A(N)(F*1),J;A$1,H;A	M,G;A	V,M;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn11468(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),G;A	56a,N;A	D,(G)(N*1)
A	l2+16(FP),M
L	M,M;Y	a1;B	G,64a;A	60a,N;A(N)(G*1),G;E(D)(G*1),J;B	F,D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);B	64a,G
A	l2+16(FP),M
a1:A	60a,H;R	M,(G)(H*1);Q	D,D
A D,r0+24(FP)
c
a2:Q	D,D
A D,r0+24(FP)
c
a3:E	44(N),H;AI$257,(F)(H*1);E	14(J),H;l(H)(F*1),H;R$12,J;l(J)(F*1),J;E	68(N),G;Ac$100,J,J;R	J,H;A	H,(F)(G*1);A$1,D
A D,r0+24(FP)
c

TEXT ·Fn14012(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;K	J,$16;AO	a1;B	·_consts+1192(SB),G;W(F)(G*1),G;L	G,G;T	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
B	F,48a;A$28118064,J;A$255,H;A$256,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);B	·_consts+1200(SB),F;B	48a,G;B$1024,(G)(F*1);B	·_consts+1208(SB),F;B$1024,(G)(F*1);B	·_consts+1216(SB),F;B$8388608,(G)(F*1);B	·_consts+1224(SB),F;B$8388608,(G)(F*1);B	·_consts+1192(SB),F;AB$1,(G)(F*1)
A	l1+12(FP),H
B	G,F
A	l0+8(FP),J
a0:y$4,J;B	·_consts+1232(SB),G;R	J,G;B(G)(F*1),G;E	8(H),M;B	G,(F)(M*1);B	·_consts+1240(SB),G;R	G,J;B(J)(F*1),J;A	H,H;B	J,(F)(H*1);Q	D,D
A D,r0+16(FP)
c
a1:B	·_consts+1072(SB),H;A$28,(F)(H*1);A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn14079(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;A	80(D),N;A	N,48a;E-32(N),S;A	S,56a;A	S,80(D);E-4(N),P;A	P,60a;A$0,(F)(P*1);E-16(N),V;B$0,(F)(V*1);E-24(N),V;B$0,(F)(V*1);A	S,V;B$0,(F)(V*1);U	a1;a0:B	J,D;A	48a,N;A	56a,S;a1:B	120(D),F;B	128(D),P;B	368(F),F;E-4(N),G;B	D,J;A$-1,H;Q	M,M;A	S,N;B	P,D;n$-16;O	F;n$16;K	D,$-27;T	a3;A	D,52a
B	m+0(FP),D
B D,(f);O ·gcasmFwdFn14117(SB);C 8a,D
B	m+0(FP),J
K	40(J),$0;T	a2;L	D,D;T	a0;B	32(J),H;A	52a,D;B	H,F;B	J,H;U	a4;a2:Q	D,D
A D,r0+16(FP)
c
a3:
B	m+0(FP),H
B	32(H),F;L	D,D;Af	a4
A	l0+8(FP),J
L	J,J;Y	a5;L	D,D;Y	a5;A	60a,G;A(F)(G*1),G;A	J,J;A	G,(F)(J*1);U	a5;a4:j	·_consts+1072(SB),F;Ag	D;A	D,(F);A$-1,D;a5:A	48a,F;A	F,80(H)
A D,r0+16(FP)
c

TEXT ·Fn1409(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,60a;E-32(M),G;A	G,64a;A	G,80(D);E-4(M),G;A	G,68a;A$0,(F)(G*1);E	28(J),G;A(G)(F*1),J;E-12(M),G;E-4(M),N;A	N,(F)(G*1);E-16(M),G;E-8(M),N;A	N,(F)(G*1);R$-16,M;A$9511338,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;K	D,$-1;Y	a2;B	32(F),G
A	l0+8(FP),N
R$16,N;A(N)(G*1),J;E-16(J),N;A	N,S;A(G)(S*1),S;L	S,S;T	a0;E	16(J),N;A(N)(G*1),N;R$4,N;A(N)(G*1),N;A	64a,M;A	M,S;A	N,(G)(S*1);B	F,D;Q	J,J;A$9202913,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;U	a2;a0:A	60a,S;R$-8,S;A(S)(G*1),H;A	68a,S;A(S)(G*1),M;B	F,D;A	N,J;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn1722(SB)
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:
c
a2:A	60a,D;A	D,80(F)
c

TEXT ·Fn14150(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;B	32(D),M;K	G,$65536;AD	a0;O Hp0(SB);U	ae;a0:
B	D,m+0(FP)
E-32(N),G;A	G,80(D);A	J,J;s$2,J;B	J,G;AU$32,G;AV	G,G;T	a8;j	·_consts+1248(SB),M;A(M),G;K	G,$10090;Y	a1;B	64(D),M;C	G,G;g	M,G;w	ad;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),F;B	Ty9(SB),G;g	N,G;T	ac;B	J,64a;B(F),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;T	a9;B	64a,M;L	M,M;Y	a6;A	D,52a;A	D,J;B	H,D;Q	H,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB)
B	m+0(FP),H
A	52a,D;U	a6;a1:K	J,$1;A$1,H;BA	H,J;A	J,56a;B D,(f);A J,8a;O ·gcasmFwdFn38022(SB);C 16a,D;L	D,D;T	a2
B	m+0(FP),F
U	a5;a2:
B	m+0(FP),F
B	32(F),G;E-4(D),N;A	N,N;W(G)(N*1),G;L$3,G;T	a3;L	D,D;U	a5;a3:A	56a,M;L	M,M;T	a4;L	D,D;U	a5;a4:A	D,60a;A	D,J;Q	H,H;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);A	60a,F;L	F,F;A	F,D
B	m+0(FP),F
a5:Y	a7;B	F,H;a6:R$32,80(H)
A D,r0+16(FP)
c
a7:B	F,D;A$9722699,J;B D,(f);A J,8a;O ·gcasmFwdFn14149(SB)
B	m+0(FP),H
K	40(H),$0;T	a9;O Hp0(SB);U	ab;a8:B D,(f);O ·gcasmFwdFn14151(SB)
B	m+0(FP),H
K	40(H),$0;T	a9;O Hp0(SB);U	aa;a9:Q	D,D
A D,r0+16(FP)
c
aa:U	aa;ab:U	ab;ac:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);ae:U	ae

TEXT ·Fn142(SB),$88-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),N;A	N,76a;E-16(N),F;E-8(J),S;A	S,S;j	32(D),S;A	F,80(D);W(S),S;L	S,S;T	a0;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn13588(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a6;U	a5;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A$3,M;A	F,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn147(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a5;K	D,$28089048;Y	a4
A	l2+16(FP),H
L	H,H;T	a1;B	32(F),H;E	8(D),J;W(H)(J*1),H;K	H,$1;Al	CL;W	CL,D;U	a6;a1:K	H,$1;Y	a3;K	H,$2;T	a2;A$1,D;U	a6;a2:Q	D,D;U	a6;a3:A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn13668(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	H,F;U	a6;a4:B	F,D
A	l0+8(FP),J
A	l1+12(FP),H
A	l2+16(FP),M
A	l3+20(FP),G
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn13588(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:Q	D,D
A D,r0+24(FP)
c
a6:A	76a,H;A	H,80(F)
A D,r0+24(FP)
c

TEXT ·Fn14509(SB),$64-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	96(D),G;A	F,N;k	G,F;K	F,$65536;Af	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;E-32(N),G;A	G,80(D);B	·_consts+1256(SB),G;R	J,G;A(G)(F*1),G;R$-4,G;K	G,$-3;AH	a2;E	20(H),G;A(G)(F*1),G;L	G,G;T	ad;U	a7;a0:O Hp0(SB);a1:AK	D,D;U	a1;a2:E	12(H),G;A(G)(F*1),F;L	F,F;T	a5;a3:R$32,80(D)
c
a4:
A	l0+8(FP),J
a5:A	F,52a;A	F,H;B D,(f);A J,8a;A H,12a;O ·Fn14509(SB)
B	m+0(FP),D
K	40(D),$0;T	a6;B	32(D),F;A	52a,G;R$8,G;A(G)(F*1),F;L	F,F;T	a4;U	a3;a6:
c
a7:Q	G,G;a8:L	G,G;Y	a2;R$24,G;A(G)(F*1),G;L	G,G;T	aa;U	a2;a9:q	G;aa:A	G,N;j	F,N;AA(N),N;L	N,N;Y	a2;K	N,$127;Ad	ab;B	·_consts+1264(SB),S;E(S)(N*4),N;A	N,N;A(N)(F*1),N;v$3,N;r$1,N;U	ac;ab:Q	N,N;ac:L	N,N;T	a9
A	H,l1+12(FP)
A$723,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn14610(SB)
B	m+0(FP),D
K	40(D),$0;T	a6;B	32(D),F
A	l1+12(FP),H
A	l0+8(FP),J
U	a2;ad:E	4(G),N;A(N)(F*1),N;L	N,N;Y	ae;A	N,N;A(F)(N*1),N;K	N,$145;Y	a8;ae:A	G,G;A(G)(F*1),G;L	G,G;T	ad;U	a7

TEXT ·Fn14520(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;B	·_consts+1256(SB),G;R	J,G;A(G)(F*1),G;R$-4,G;K	G,$-3;AH	a5;E	28(H),G;A(G)(F*1),G;L	G,G;Y	a5;A	G,G;A(G)(F*1),F;E-52(F),G;K	G,$1;AS	a1;K	F,$52;T	a0;A$685,F;U	a4;a0:K	F,$53;T	a2;A$689,F;U	a4;a1:K	G,$23;AW	a5;K	F,$76;T	a2;A$687,F;U	a4;a2:K	F,$94;T	a3;A$688,F;U	a4;a3:K	F,$6;T	a5;A$686,F;a4:
B	D,m+0(FP)
A	F,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn14610(SB)
B	m+0(FP),F
K	40(F),$0;T	a6;a5:
c
a6:
c

TEXT ·Fn14586(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),N;A	96(D),S;A	N,P;k	S,N;K	N,$65536;AD	a0;O Hp0(SB);U	ad;a0:E-32(P),N;A	N,80(D);L	H,H;T	a1;Q	H,H;U	a9;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
U	a3;a2:B	G,D
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A	N,H;a3:B	64(D),N;C	M,S;g	N,S;w	ac;B	56(D),N;s$4,S;B(N)(S*1),P;B	8(N)(S*1),F;B	Ty5(SB),N;g	P,N;T	ab;A	H,60a;B(F),N;A	G,M;n$-32;O	N;n$32
B	m+0(FP),G
K	40(G),$0;T	aa;B	32(G),N;A	60a,S;E	12(S),P;A(P)(N*1),H;L	H,H;Y	a4;L$-3,D;T	a4;B	G,D
A	l0+8(FP),J
A	l2+16(FP),M
A	l3+20(FP),G
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·Fn14586(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	aa;B	32(F),N;B	F,G;A	60a,S;a4:E-2(D),P;K	P,$1;w	a8;K	D,$4;T	a5;A	S,H;U	a6;a5:K	D,$5;Y	a7;E	8(S),H;a6:A	H,S;A(N)(S*1),N;L	N,N;T	a2;B	G,D;Q	H,H;U	a9;a7:B	G,D;A$5,H;U	a9;a8:B	G,D;Q	H,H;a9:R$32,80(D);A	H,D
A D,r0+24(FP)
c
aa:Q	D,D
A D,r0+24(FP)
c
ab:B	P,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);ac:O	Tbnd(SB);ad:U	ad

TEXT ·Fn15091(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AC	AL,(D);L	J,J;T	a0;A$115,D;U	a5;a0:L	H,H;T	a1;A$115,D;U	a5;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
L	M,M;Af	a2;B	32(D),F;U	a3;a2:A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;L	D,D;A$0,M;AM	D,M;B	H,D
A	l1+12(FP),H
A	l0+8(FP),J
a3:L	M,M;Y	a8;A	M,48a;E	8(J),G;A(F)(G*1),G;E	4(J),N;A	N,52a;A(F)(N*1),S;k	S,G;K	M,G;AH	a4;A	M,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15090(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;Af	a6;B	32(F),G;A	52a,N;A(N)(G*1),S;B	F,D
A	l1+12(FP),H
A	l0+8(FP),J
A	48a,M;B	G,F;a4:B	F,64a;A	J,G;B	G,56a;R(F)(G*1),S;A	S,J;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	52a,F;B	64a,G;A(G)(F*1),N;A	48a,S;R	S,N;A	N,(G)(F*1);B	56a,F;A(G)(F*1),F;R	N,F;A	F,F;AB$0,(G)(F*1);Q	D,D;a5:
A D,r0+24(FP)
c
a6:A$2,D
A D,r0+24(FP)
c
a7:Q	D,D
A D,r0+24(FP)
c
a8:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn15273(SB),$72-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a4;B	32(D),F;E	172(J),S;A$-1,(F)(S*1);E	84(J),S;A$2,(F)(S*1);E	212(J),S;A$2,(F)(S*1);E	12(J),S;A$0,(F)(S*1);E	496(J),S;A(S)(F*1),S;L	S,S;Y	a0;A$500,H;Q	G,G;U	a3;a0:A	J,S;A(S)(F*1),S;E	108(S),P;A(F)(P*1),P;K	P,$-554844497;T	a1;E	124(S),P;A(P)(F*1),P;L	P,P;Y	a1;Q	S,S;U	a2;a1:R$88,S;A(S)(F*1),S;Q	P,P;a2:A$4,H;A	S,G;A	P,S;a3:E(J)(H*1),P;A	P,P;A(P)(F*1),M;E	384(J),N;A	S,J;A	G,H;A$1,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),F
K	40(F),$0;T	a5
c
a4:Q	J,J;A	J,H;A	H,M;A$1,G;A	H,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn15147(SB)
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:
c
a6:
c

TEXT ·Fn15362(SB),$0-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;E	20(J),H;A(H)(D*1),F;L	F,F;Y	a3;E	4(J),G;A(G)(D*1),G;K	G,$2;T	a0;R$44,F;A(F)(D*1),G;K	G,J;T	a2;E	24(J),G;A(D)(G*1),G;A	G,(D)(F*1);U	a2;a0:E	12(F),G;A(G)(D*1),M;K	M,J;T	a1;E	24(J),M;A(D)(M*1),M;A	M,(D)(G*1);a1:R$16,F;A(F)(D*1),G;K	G,J;T	a2;E	28(J),G;A(D)(G*1),G;A	G,(D)(F*1);a2:A$0,(D)(H*1);a3:E	28(J),H;E	24(J),F;A(D)(F*1),J;A(D)(H*1),H;L	J,J;Y	a4;E	28(J),G;A	H,(D)(G*1);a4:L	H,H;Y	a5;R$24,H;A	J,(D)(H*1);a5:B$0,(D)(F*1)
c

TEXT ·Fn15383(SB),$64-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
AC	AL,(D);L	J,J;T	a0;Q	D,D;U	a9;a0:L	M,M;T	a1;Q	D,D;U	a9;a1:B	32(D),F;E	4(J),N;A(N)(F*1),N;E-1(N),S;K	S,$8;AS	a3;K	N,$1;T	a2;L	H,H;T	a4;E	36(J),N;A(N)(F*1),H;U	a4;a2:K	N,$9;Y	a4;U	a8;a3:K	N,$11;Y	a4;K	N,$13;T	a8;a4:
B	D,m+0(FP)
A	J,l0+8(FP)
E	32(J),N;A(N)(F*1),J;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn15380(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;T	a5;Q	D,D;U	a9;a5:B	32(F),H;E	20(D),F
A	l0+8(FP),J
A	J,(H)(F*1);E	12(J),F;A(H)(F*1),G;L	G,G;T	a6;R$16,J;A	D,(H)(J*1);A	D,(H)(F*1);U	a9;a6:E	16(J),F;A(F)(H*1),J;E	24(J),G;A	D,(H)(G*1);E	28(D),G;A	J,(H)(G*1);A	D,(H)(F*1);U	a9;a7:Q	D,D
A D,r0+24(FP)
c
a8:Q	D,D;a9:
A D,r0+24(FP)
c

TEXT ·Fn15597(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a1;L	H,H;AW	a0;B	32(D),F;A	J,D;U	a4;a0:Q	D,D;U	a2;a1:Q	D,D;a2:
A D,r0+16(FP)
c
a3:z	H;a4:A	J,G;W(F)(G*1),G;L	G,G;Y	a8;AA	SIB,M;q	J;L	M,M;AD	a7;AN$6,G;AO	a7;U	a6;a5:R	G,G;a6:A	J,M;W(F)(M*1),M;L	M,M;Y	a7;q	J;AN$5,G;AH	a5;a7:K	H,$1;AS	a3;a8:k	D,J;L	J,J;A$0,D;AM	J,D;U	a2

TEXT ·Fn15599(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a2;L	H,H;Af	a1;Y	a0;B	32(D),F;U	a5;a0:A	J,D
A D,r0+16(FP)
c
a1:Q	D,D;U	a3;a2:Q	D,D;a3:
A D,r0+16(FP)
c
a4:z	H;a5:A	J,G;W(F)(G*1),G;L	G,G;Y	aa;AA	SIB,M;q	J;L	M,M;AD	a8;A	G,M;r$192,G;K	G,$192;Y	a7;U	a9;a6:R	M,M;q	J;a7:AN$6,M;AO	a8;A	J,G;j	F,G;AA(G),G;K	G,$-64;Af	a6;U	ab;a8:K	H,$1;T	a4;U	ac;a9:Q	D,D
A D,r0+16(FP)
c
aa:Q	D,D
A D,r0+16(FP)
c
ab:Q	D,D
A D,r0+16(FP)
c
ac:A	J,D;U	a3

TEXT ·Fn15616(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;E-32(F),G;B	32(D),N;A	G,80(D);L	J,J;Y	a9;L	H,H;Y	a8;E	4(H),G;A(G)(N*1),G;K	G,$18;Y	a1;A	J,G;A(G)(N*1),G;L	G,G;AW	a0;R$8,J;A(J)(N*1),J;U	ak;a0:Q	H,H;U	aa;a1:E	16(H),G;B(G)(N*1),G;E-8(F),S;B	G,(N)(S*1);E	8(H),G;B(G)(N*1),G;E-16(F),S;B	G,(N)(S*1);A	H,G;B(G)(N*1),G;E-24(F),S;B	G,(N)(S*1);L	M,M;T	a2;Q	M,M;U	a3;a2:E	4(M),G;A(G)(N*1),G;K	G,$2;T	a3;E	20(M),G;A(G)(N*1),M;a3:A	M,(N)(S*1);K	F,$24;Y	a7;E-20(F),G;A(G)(N*1),G;E-24(F),M;K	G,$18;Y	a5;A	J,H;A(N)(H*1),H;L	H,H;AW	a4;R$8,J;A(J)(N*1),J;U	ah;a4:Q	H,H;U	aa;a5:A	J,G;A(N)(G*1),S;L	S,S;AW	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,48a;A	M,44a;B	G,56a;Q	H,H;Q	P,P;U	ac;a6:Q	H,H;U	aa;a7:Q	H,H;U	aa;a8:A$1,H;U	aa;a9:A$1,H;aa:A	F,80(D);A	H,D
A D,r0+24(FP)
c
ab:R$4,H;ac:E	8(J),V;A(N)(V*1),V;R	H,V;A	V,V;A(V)(N*1),V;E	4(V),X;A(N)(X*1),X;K	X,$18;T	ad;K	V,M;Y	af;A	M,X;A(X)(N*1),X;L	X,X;Y	ad;A	V,Z;A(N)(Z*1),Z;K	Z,X;T	ad;A	H,40a;A	P,52a;R$-12,F;A(F)(N*1),J;E	12(V),F;A(F)(N*1),H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15581(SB);C 16a,D;L	D,D;T	ae
B	m+0(FP),D
B	32(D),N;B	56a,F;A(F)(N*1),S;A	40a,H;A	48a,F
A	l0+8(FP),J
B	56a,G;A	44a,M;A	52a,P;ad:q	P;K	S,P;AS	ab;Q	H,H;U	aa;ae:
B	m+0(FP),D
A	48a,F;A$1,H;U	aa;af:A$1,H;U	aa;ag:z	H;R$4,J;ah:A	J,G;A(G)(N*1),G;K	G,M;Y	ai;K	H,$1;T	ag;Q	H,H;U	aa;ai:A$1,H;U	aa;aj:z	G;R$4,J;ak:A	J,M;A(M)(N*1),M;K	M,H;Y	al;K	G,$1;T	aj;Q	H,H;U	aa;al:A$1,H;U	aa

TEXT ·Fn15720(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a5;B	32(D),H;E	64(J),F;A(F)(H*1),F;L	F,F;Y	a4;E	68(J),G;A(G)(H*1),G;L	G,G;T	a0;A	F,G;a0:E	4(G),F;A(H)(F*1),F;K	F,$1;T	a3;E	16(J),F;A(F)(H*1),F;K	F,$2;Y	a2;K	F,$4;Y	a2;E	44(G),F;A(F)(H*1),F;L	F,F;T	a1;Q	J,J;U	a9;a1:Q	D,D;U	a8;a2:Q	D,D;U	a6;a3:Q	D,D;U	a6;a4:Q	D,D;U	a6;a5:A$-1,D
A D,r0+16(FP)
c
a6:
A D,r0+16(FP)
c
a7:A	J,D;a8:E	1(D),J;R$24,F;A(F)(H*1),F;L	F,F;T	a7;a9:E	48(G),F;z	J;aa:q	J;A	F,F;A(F)(H*1),F;L	F,F;T	aa;A	J,D;U	a6

TEXT ·Fn15840(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a1;L	H,H;Y	a0;B	32(D),F;E	84(J),G;A(F)(G*1),G;L	G,G;T	a4;A$-1,D;U	a2;a0:A$-1,D;U	a2;a1:A$-1,D;a2:
A D,r0+16(FP)
c
a3:q	H;a4:A	H,N;W(F)(N*1),N;K	N,$10;AS	a5;L	N,N;Y	a6;K	N,$9;AD	a3;U	a7;a5:K	N,$13;Y	a3;K	N,$32;Y	a3;U	a7;a6:A$1,D;U	a2;a7:
B	D,m+0(FP)
A	J,l0+8(FP)
A$8450980,H;A	J,M;A	G,J;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn15741(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a9;L	D,D;Af	a8;A$1,D;U	a2;a8:B	F,D
A	l0+8(FP),J
A$39,H;A$9608182,M;Q	G,G;A	G,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn15828(SB)
B	m+0(FP),F
K	40(F),$0;Y	aa;a9:Q	D,D
A D,r0+16(FP)
c
aa:A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn15891(SB),$112-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;A	96(D),G;A	F,N;k	G,F;K	F,$65536;AD	a0;O Hp0(SB);U	aa;a0:E-32(N),F;A	F,80(D);L	J,J;Y	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A$9716496,J;B D,(f);A J,8a;O ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;A	D,J;B	H,D
A	l2+16(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15592(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;A	D,J;A$9822789,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15592(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	32(F),X
A	l0+8(FP),J
A	J,Z;A(X)(Z*1),Z;K	Z,$1;T	a1;A$3069,H;U	a2;a1:K	Z,$2;T	a3;A$1818,H;a2:A	D,100a;B$0,48a;A	H,M;Q	G,G;A	G,N;A	D,S
A	l1+12(FP),P
A	G,V;B	F,D;A$2,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;O ·gcasmFwdFn15894(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;B	32(D),X;A	100a,D
B	m+0(FP),F
a3:L	D,D;T	a4;B	F,D;U	a7;a4:j	·_consts+16(SB),X;C(X),G;B	64(F),M;g	M,G;w	a9;B	56(F),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),G;B	Ty3(SB),J;g	N,J;T	a8;B(G),H;A	D,J;B	F,D;B	G,F;n$-48;O	H;n$48
B	m+0(FP),H
K	40(H),$0;Y	a6;a5:
c
a6:B	H,D;a7:R$32,80(D)
c
a8:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn15900(SB),$64-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),G;A	J,N;B	N,48a;A(G)(N*1),J;L	J,J;Y	a0;B	·_consts+16(SB),S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a9;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),F;B	Ty3(SB),G;g	P,G;T	a8;B(F),H;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F;B	48a,G;A$0,(F)(G*1)
A	l1+12(FP),H
A	l2+16(FP),M
B	G,N;a0:L	H,H;T	a1;L	M,M;T	a7;Q	H,H;U	a2;a1:A$8391101,J;B D,(f);A J,8a;O ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;B	32(H),F;B	48a,G;A	D,(F)(G*1);A	D,J;B	H,D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15592(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),G;B	48a,M;A	D,(G)(M*1);A	D,J;A$8390771,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15592(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),G;B	48a,M;A	D,(G)(M*1)
A	l2+16(FP),H
L	H,H;T	a3;A	D,H;B	F,D;a2:A	H,J;A$9542285,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15592(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),H;U	a6;a3:A	D,J;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15592(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+24(FP)
c
a5:B	32(F),H;a6:B	48a,F;A	D,(H)(F*1);A	D,M;a7:A	M,D
A D,r0+24(FP)
c
a8:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);AK	D,D

TEXT ·Fn15940(SB),$136-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;K	H,$14;Y	a6;K	H,$17;T	a5;L	J,J;Y	a4;L	M,M;Y	a3;E	4(J),N;A(F)(N*1),N;K	G,N;T	a0;A$1,H;U	ag;a0:L	G,G;T	a1;Q	H,H;U	ag;a1:L	N,N;T	a2;Q	H,H;U	ag;a2:A	G,H;U	ae;a3:Q	D,D
A D,r0+24(FP)
c
a4:Q	D,D
A D,r0+24(FP)
c
a5:Q	D,D;U	ac;a6:L	J,J;T	a7;Q	D,D;U	ac;a7:L	M,M;T	a8;Q	D,D;U	ac;a8:E	4(J),M;A(F)(M*1),H;A	G,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15581(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a9
A	l0+8(FP),M
R$40,M;A(M)(G*1),J;B	F,D
A	l2+16(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15177(SB);C 16a,D;L	D,D;T	ac
B	m+0(FP),D
B	32(D),G;B	D,F;a9:
A	l0+8(FP),H
R$48,H;A	H,124a;A(G)(H*1),J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn15184(SB);C 16a,D;K	D,$2;AD	aa;Q	D,D;U	ac;aa:
B	m+0(FP),D
B	32(D),F;A	124a,G;A(F)(G*1),J
A	l3+20(FP),F
L	F,F;A$9582942,H;u	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15177(SB);C 16a,D;L	D,D;T	ab;Q	D,D;U	ac;ab:
B	m+0(FP),F
B	32(F),G;E	52(D),M;A(M)(G*1),M;R$40,M;A(M)(G*1),J;B	F,D
A	l2+16(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15177(SB);C 16a,D;ac:
A D,r0+24(FP)
c
ad:q	G;q	N;ae:A	G,S;W(S)(F*1),S;A	N,P;W(P)(F*1),P;K	P,S;T	af;L	S,S;T	ad;A	H,G;A$1,H;U	ag;af:A	H,G;Q	H,H;ag:L	H,H;Y	aj;E	56(J),N;A(N)(F*1),N;L	N,N;T	ah;Q	N,N;U	c4;ah:E	4(N),S;A(F)(S*1),S;L	S,S;T	ai;Q	N,N;U	c4;ai:E	16(N),P;A(F)(P*1),P;A	M,V;W(F)(V*1),V;A	P,X;Q$15104,P;AG$15,X;L	V,V;Y	br;E	1(M),Z;U	c6;aj:E	48(J),N;A(F)(N*1),N;L	N,N;T	ak;A$-1,S;U	al;ak:E	8(N),S;A(S)(F*1),S;al:K	S,$2;Af	ar;L	G,G;Y	am;L	N,N;U	an;am:L	N,N;A$9582942,G;an:T	ao;Q	G,G;U	b5;ao:L	G,G;T	ap;Q	G,G;U	b5;ap:E	4(N),S;A(F)(S*1),S;L	S,S;T	aq;Q	G,G;U	b5;aq:E	16(N),P;A(F)(P*1),P;A	G,V;W(V)(F*1),V;A	P,X;Q$15104,P;AG$15,X;L	V,V;Y	as;E	1(G),Z;U	bq;ar:Q	D,D
A D,r0+24(FP)
c
as:A	N,V;A(F)(V*1),V;E(P)(P*8),P;E(P)(P*8),Z;R	X,P;z	S;AG$7,P;E(P)(P*4),P;R	Z,P;AG$7,P;E(P)(P*4),P;Q	P,Z;A	P,X;AG$14,P;R	Z,P;Q	P,X;A	P,Z;AG$26,P;R	X,P;Q	P,Z;A	P,X;AG$5,P;R	Z,P;Q	P,X;AG$24,P;R	X,P;A	S,X;r	P,S;E(S)(S*4),Z;E(V)(Z*4),Z;A	Z,d;A(F)(d*1),d;L	d,d;T	at;Q	G,G;U	b5;at:A	N,108a;A	V,104a;A	P,100a;A	X,120a;A	S,96a;A	G,52a;Q	H,H;U	av;au:A	Z,d;A	P,Z;A	J,P;av:A	P,J;AY$-2147483648,P;K	d,P;T	az;A	Z,60a;A	H,112a;E	4(Z),P;E	12(N),d;A(F)(d*1),d;A(F)(P*1),P;L	d,d;Y	aw;K	G,P;T	aw;E	8(Z),d;A(F)(d*1),d;L	d,d;T	aw;E	12(Z),d;A(F)(d*1),d;L	d,d;Y	b4;aw:A	P,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	ax;B	F,D;A	112a,H;A	100a,J
A	l2+16(FP),M
A	108a,N;A	96a,S;A	104a,V;A	120a,X;A	60a,Z;B	G,F;A	52a,G;U	az;ax:A	60a,M;E	8(M),N;A(G)(N*1),N;L	N,N;Y	ay;B	F,D;A	112a,H;A	100a,J;A	108a,N;A	96a,S;A	104a,V;A	120a,X;A	M,Z;B	G,F;A	52a,G
A	l2+16(FP),M
U	az;ay:E	12(M),N;A(G)(N*1),N;L	N,N;Y	b3;B	F,D;A	112a,H;A	100a,J;A	108a,N;A	96a,S;A	104a,V;A	120a,X;A	M,Z;B	G,F;A	52a,G
A	l2+16(FP),M
az:E(H)(S*1),P;E	1(P),P;E(S)(H*1),d;L	P,X;Y	b0;E	20(Z),P;U	b1;b0:A	V,P;b1:A	P,Z;A(F)(Z*1),Z;L	Z,Z;Y	b2;q	H;k	Z,d;q	d;r	X,d;K	d,H;AO	au;Q	G,G;U	b5;b2:Q	G,G;U	b5;b3:B	F,D;A	M,Z;B	G,F
A	l2+16(FP),M
b4:E	16(Z),G;A(F)(G*1),G;b5:L	G,G;Y	b8;R$52,G;A(F)(G*1),G;R$56,G;A(F)(G*1),G;L	G,G;Y	b7;E	4(G),N;A(F)(N*1),N;L	N,N;Y	b6;E	16(G),S;A(F)(S*1),S;A	M,P;W(F)(P*1),P;A	S,V;Q$15104,S;AG$15,V;L	P,P;Y	ba;E	1(M),X;U	bo;b6:Q	D,D;U	b9;b7:Q	D,D;U	b9;b8:Q	D,D;U	ac;b9:
A D,r0+24(FP)
c
ba:A	G,P;A(F)(P*1),P;E(S)(S*8),S;E(S)(S*8),X;R	V,S;z	N;AG$7,S;E(S)(S*4),S;R	X,S;AG$7,S;E(S)(S*4),S;Q	S,X;A	S,V;AG$14,S;R	X,S;Q	S,V;A	S,X;AG$26,S;R	V,S;Q	S,X;A	S,V;AG$5,S;R	X,S;Q	S,V;AG$24,S;R	V,S;A	N,V;r	S,N;E(N)(N*4),X;E(P)(X*4),X;A	X,Z;A(F)(Z*1),Z;L	Z,Z;Y	bb;A	G,44a;A	P,72a;A	S,68a;A	V,120a;A	N,64a;Q	H,H;U	bd;bb:Q	D,D;U	b9;bc:A	X,Z;A	S,X;A	d,S;bd:A	S,d;AY$-2147483648,S;K	Z,S;T	bh;A	X,56a;A	H,92a;E	4(X),S;E	12(G),Z;A(F)(Z*1),Z;A(F)(S*1),J;L	Z,Z;Y	be;K	M,J;T	be;E	8(X),S;A(F)(S*1),S;L	S,S;T	be;E	12(X),S;A(F)(S*1),S;L	S,S;Y	bl;be:A	M,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	bf;B	F,D;A	92a,H
A	l2+16(FP),M
A	64a,N;A	72a,P;A	120a,V;A	56a,X;A	68a,d;B	G,F;A	44a,G;U	bh;bf:A	56a,M;E	8(M),N;A(G)(N*1),N;L	N,N;Y	bg;B	F,D;A	92a,H;A	64a,N;A	72a,P;A	120a,V;A	M,X;A	68a,d;B	G,F;A	44a,G
A	l2+16(FP),M
U	bh;bg:E	12(M),N;A(G)(N*1),N;L	N,N;Y	bm;B	F,D;A	92a,H;A	64a,N;A	72a,P;A	120a,V;A	M,X;A	68a,d;B	G,F;A	44a,G
A	l2+16(FP),M
bh:E(H)(N*1),S;E	1(S),S;E(N)(H*1),Z;L	S,V;Y	bi;E	20(X),S;U	bj;bi:A	P,S;bj:A	S,X;A(F)(X*1),X;L	X,X;Y	bk;q	H;k	X,Z;q	Z;r	V,Z;K	Z,H;AO	bc;Q	D,D;U	b9;bk:Q	D,D;U	b9;bl:A	X,M;B	F,G;bm:E	16(M),H;A(G)(H*1),D;U	b9;bn:q	X;A	P,H;A	V,P;A	H,V;bo:W	R10B,P;R	P,S;E(S)(S*8),S;E(S)(V*1),P;A	X,V;W(F)(V*1),V;AG$7,P;E(P)(P*4),P;L	V,V;T	bn;A	P,V;U	ba;bp:q	Z;A	V,H;A	X,V;A	H,X;bq:W	R11B,V;R	V,P;E(P)(P*8),P;E(P)(X*1),V;A	Z,X;W(X)(F*1),X;AG$7,V;E(V)(V*4),V;L	X,X;T	bp;A	V,X;U	as;br:A	N,V;A(F)(V*1),V;E(P)(P*8),P;E(P)(P*8),Z;R	X,P;z	S;AG$7,P;E(P)(P*4),P;R	Z,P;AG$7,P;E(P)(P*4),P;Q	P,Z;A	P,X;AG$14,P;R	Z,P;Q	P,X;A	P,Z;AG$26,P;R	X,P;Q	P,Z;A	P,X;AG$5,P;R	Z,P;Q	P,X;AG$24,P;R	X,P;A	S,X;r	P,S;E(S)(S*4),Z;E(V)(Z*4),Z;A	Z,d;A(F)(d*1),d;L	d,d;T	bs;Q	N,N;U	c4;bs:A	N,48a;A	V,88a;A	P,84a;A	X,120a;A	S,80a;Q	H,H;U	bu;bt:A	Z,d;A	P,Z;A	84a,P;bu:AY$-2147483648,P;K	d,P;T	by;A	Z,76a;A	H,116a;E	4(Z),P;E	12(N),d;A(F)(d*1),d;A(F)(P*1),P;L	d,d;Y	bv;K	M,P;T	bv;E	8(Z),d;A(F)(d*1),d;L	d,d;T	bv;E	12(Z),d;A(F)(d*1),d;L	d,d;Y	c3;bv:A	P,J;A	M,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	bw;B	F,D;A	116a,H
A	l0+8(FP),J
A	l2+16(FP),M
A	48a,N;A	80a,S;A	88a,V;A	120a,X;A	76a,Z;B	G,F
A	l3+20(FP),G
U	by;bw:A	76a,M;E	8(M),N;A(G)(N*1),N;L	N,N;Y	bx;B	F,D;A	116a,H
A	l0+8(FP),J
A	48a,N;A	80a,S;A	88a,V;A	120a,X;A	M,Z;B	G,F
A	l3+20(FP),G
A	l2+16(FP),M
U	by;bx:E	12(M),N;A(G)(N*1),N;L	N,N;Y	c2;B	F,D;A	116a,H
A	l0+8(FP),J
A	48a,N;A	80a,S;A	88a,V;A	120a,X;A	M,Z;B	G,F
A	l3+20(FP),G
A	l2+16(FP),M
by:E(H)(S*1),P;E	1(P),P;E(S)(H*1),d;L	P,X;Y	bz;E	20(Z),P;U	c0;bz:A	V,P;c0:A	P,Z;A(F)(Z*1),Z;L	Z,Z;Y	c1;q	H;k	Z,d;q	d;r	X,d;K	d,H;AO	bt;Q	N,N;U	c4;c1:Q	N,N;U	c4;c2:B	F,D
A	l0+8(FP),J
A	M,Z;B	G,F
A	l3+20(FP),G
A	l2+16(FP),M
c3:E	16(Z),N;A(F)(N*1),N;c4:L	N,N;Y	aj;A	N,D;U	ac;c5:q	Z;A	V,H;A	X,V;A	H,X;c6:W	R11B,V;R	V,P;E(P)(P*8),P;E(P)(X*1),V;A	Z,X;W(X)(F*1),X;AG$7,V;E(V)(V*4),V;L	X,X;T	c5;A	V,X;U	br

TEXT ·Fn15963(SB),$56-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;E	176(J),N;A(N)(F*1),S;K	S,$-1;Y	a1;E	96(J),P;A(P)(F*1),V;K	V,S;AS	a0;A$-1,(F)(N*1);U	a1;a0:E-1(V),D;A	D,(F)(P*1)
c
a1:E	108(J),N;A(N)(F*1),N;E	12(N),S;A(S)(F*1),S;K	H,S;T	a2;A$1,H;U	a7;a2:L	S,S;T	a3;Q	H,H;U	a7;a3:L	H,H;T	a5;Q	H,H;U	a7;a4:q	S;q	H;a5:A	S,P;W(P)(F*1),P;A	H,V;W(V)(F*1),V;K	V,P;T	a6;L	P,P;T	a4;A$1,H;U	a7;a6:Q	H,H;a7:
B	D,m+0(FP)
A	J,l0+8(FP)
L	H,H;Y	aa;R$16,N;A(N)(F*1),N;K	G,N;Y	a9;L	N,N;Y	a8;L	G,G;T	ah;Q	H,H;U	af;a8:Q	H,H;U	af;a9:A$1,H;U	af;aa:A$8603626,H;A$8831898,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·Fn15891(SB)
B	m+0(FP),D
K	40(D),$0;T	ac;ab:
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn15960(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	ac;L	D,D;AD	ae;B	H,D
A	l0+8(FP),J
A$8603626,H;A$9554963,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·Fn15891(SB)
B	m+0(FP),F
K	40(F),$0;Y	ad;ac:
c
ad:B	32(F),D
A	l0+8(FP),H
E	52(H),F;A$-1,(D)(F*1);R$40,H;A(H)(D*1),H;L	H,H;Y	ae;E	212(H),F;A$2,(D)(F*1);E	84(H),F;A(D)(F*1),J;L	J,J;T	ae;E	388(H),J;A$111,(D)(J*1);A$111,(D)(F*1);R$12,H;A$0,(D)(H*1);ae:
c
af:L	H,H;T	ab;U	aa;ag:q	N;q	G;ah:A	N,S;W(S)(F*1),S;A	G,P;W(P)(F*1),P;K	P,S;T	ai;L	S,S;T	ag;A$1,H;U	af;ai:Q	H,H;U	af

TEXT ·Fn16069(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	H,G;A	J,M;A(M)(F*1),J;A	J,44a;q	J;A	J,40a;A(G)(F*1),F;A	F,52a;A$9433450,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;L	D,D;Y	a0
B	m+0(FP),D
B	32(D),F;U	a1;a0:A	52a,J;q	J
B	m+0(FP),D
A$9433450,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;L	D,D;Y	a4
B	m+0(FP),D
B	32(D),F;a1:A	44a,G;A	G,G;W(G)(F*1),G;A	52a,H;A	H,M;W(M)(F*1),M;K	M,G;T	a3
A	l0+8(FP),M
R$4,M;A(M)(F*1),M
A	l1+12(FP),N
R$4,N;A(N)(F*1),F;K	G,$45;A$1,G;A$-1,N;Ah	N,G;K	F,M;Y	a2;k	F,M;AE	M,G;A	G,D
A D,r0+16(FP)
c
a2:A	G,48a;q	H;A	40a,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;A	48a,F;AE	F,D
A D,r0+16(FP)
c
a3:k	G,M;A	M,D
A D,r0+16(FP)
c
a4:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn16281(SB),$64-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a2;B	32(D),H;A	J,F;A(F)(H*1),F;L	F,F;T	a2
B	D,m+0(FP)
A	J,l0+8(FP)
E	940(J),F;A	F,52a;A(F)(H*1),G;L	G,G;Y	a0;B D,(f);A J,8a;O ·gcasmFwdFn16282(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H;A	52a,F;A(F)(H*1),F;R$272,F;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn16307(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H;A	52a,F;A(F)(H*1),F;R$276,F;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn16307(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H;A	52a,F
A	l0+8(FP),J
a0:E	2776(J),G;A(G)(H*1),H;L	H,H;Y	a1;A	G,48a;R$2708,J;B D,(f);A J,8a;O ·gcasmFwdFn16659(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H;A	48a,F;A(F)(H*1),F;R$4,F;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn16307(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),F;A	48a,G;A(G)(F*1),J;A$9135660,H;A$47,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H;A	48a,F;A$0,(H)(F*1)
A	l0+8(FP),J
a1:B D,(f);A J,8a;O ·gcasmFwdFn16323(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),F;A	52a,G;A(G)(F*1),J;A$9134311,H;A$161,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;B	32(F),D;A	52a,H;A$0,(D)(H*1);a2:
c
a3:
c

TEXT ·Fn16457(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),G;E-16(G),F;B	32(D),N;A	F,80(D);L	J,J;Y	a0;A	J,F;A(N)(F*1),F;L	F,F;A$0,F;A	J,N;u	F,N;U	a1;a0:Q	N,N;a1:
B	D,m+0(FP)
A	G,56a;L	M,M;AD	a3;A	N,60a;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$9133944,J;A$2479,H;A$9089741,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$20,J;A$271,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;A	60a,H;L	H,H;T	a2;A	56a,J;A$-1,D;U	a6;a2:B	32(F),J;R$124,H;A$1,(J)(H*1);A	56a,J;A$-1,D;U	a6;a3:R$-4,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn16453(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+24(FP)
c
a5:B	32(F),H;A	56a,J;E-4(J),G;A(H)(G*1),H;L	D,D;AM	H,D;a6:A	J,80(F)
A D,r0+24(FP)
c

TEXT ·Fn16460(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),G;E-16(G),F;B	32(D),N;A	F,80(D);L	J,J;Y	a0;A	J,F;A(N)(F*1),F;L	F,F;A$0,F;A	J,N;u	F,N;U	a1;a0:Q	N,N;a1:
B	D,m+0(FP)
A	G,56a;L	M,M;AD	a3;A	N,60a;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$9133944,J;A$2821,H;A$8889860,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$20,J;A$271,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;A	60a,H;L	H,H;T	a2;A	56a,J;A$-1,D;U	a6;a2:B	32(F),J;R$124,H;A$1,(J)(H*1);A	56a,J;A$-1,D;U	a6;a3:R$-4,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn16459(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+24(FP)
c
a5:B	32(F),H;A	56a,J;E-4(J),G;A(H)(G*1),H;L	D,D;AM	H,D;a6:A	J,80(F)
A D,r0+24(FP)
c

TEXT ·Fn16539(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;T	a0;Q	D,D;U	a5;a0:B	32(D),F;A	J,N;A(F)(N*1),F;L	F,F;Y	a1;Q	D,D;U	a5;a1:
B	D,m+0(FP)
L	H,H;T	a2;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$9134436,J;A$41,H;A$8897613,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$20,J;A$786690,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;Q	D,D
A D,r0+16(FP)
c
a2:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	H,M;A$1,G;Q	H,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn16638(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;K	D,$1;Y	a3;A	D,60a;B	F,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$9134436,J;A$47,H;A$8897613,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$20,J;A	60a,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;Q	D,D
A D,r0+16(FP)
c
a3:B	32(F),G
A	l0+8(FP),N
E	1784(N),S;A(S)(G*1),J;R$4,N;A(N)(G*1),M;B	F,D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn16540(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:
A D,r0+16(FP)
c

TEXT ·Fn16631(SB),$120-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;A$9328761,G;U	a1;a0:A	100a,M;q	M;A	80a,G;q	G;B	H,D;a1:A	M,100a;A	G,80a;A	M,H;B	H,104a;j	F,H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,76a;A	80a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	76a,G;K	D,G;T	a2;B	104a,M;W(M)(F*1),M;L	M,M;T	a0;A	G,D;U	a3;a2:A	D,J;A	G,D;A	J,G;a3:K	D,G;Y	a4
A	l2+16(FP),D
A$9207618,J;U	a6;a4:
A	l0+8(FP),D
A	D,D;A$6,(F)(D*1)
c
a5:A	96a,D;q	D;A	72a,J;q	J;a6:A	D,96a;A	J,72a;A	D,G;B	G,104a;j	G,F;AA(F),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,68a;A	72a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	68a,G;K	D,G;T	a7;B	104a,M;W(M)(F*1),M;L	M,M;T	a5;A	G,D;U	a8;a7:A	D,J;A	G,D;A	J,G;a8:K	D,G;Y	a9
A	l2+16(FP),D
A$9207622,J;U	ab;a9:
A	l0+8(FP),D
A	D,D;A$912,(F)(D*1)
c
aa:A	92a,D;q	D;A	64a,J;q	J;ab:A	D,92a;A	J,64a;A	D,G;B	G,104a;j	G,F;AA(F),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,60a;A	64a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	60a,G;K	D,G;T	ac;B	104a,M;W(M)(F*1),M;L	M,M;T	aa;A	G,D;U	ad;ac:A	D,J;A	G,D;A	J,G;ad:K	D,G;Y	a9
A	l2+16(FP),D
A$9328846,J;U	af;ae:A	88a,D;q	D;A	56a,J;q	J;af:A	D,88a;A	J,56a;A	D,G;B	G,104a;j	G,F;AA(F),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,52a;A	56a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	52a,G;K	D,G;T	ag;B	104a,M;W(M)(F*1),M;L	M,M;T	ae;A	G,D;U	ah;ag:A	D,J;A	G,D;A	J,G;ah:K	D,G;Y	ai
A	l2+16(FP),D
A$9328844,J;U	ak;ai:
A	l0+8(FP),D
A	D,D;A$116,(F)(D*1)
c
aj:A	84a,D;q	D;A	48a,J;q	J;ak:A	D,84a;A	J,48a;A	D,G;B	G,104a;j	G,F;AA(F),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,44a;A	48a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	44a,G;K	D,G;T	al;B	104a,M;W(M)(F*1),M;L	M,M;T	aj;A	G,D;U	am;al:A	D,J;A	G,D;A	J,G;am:K	D,G;Y	aq;B	H,D
A	l2+16(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn19060(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	an;B	32(H),F
A	l1+12(FP),G
A	G,G;A	D,(F)(G*1);L	D,D;T	ap;B	G,104a;B	H,D
A	l2+16(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn19061(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	ao;an:
c
ao:B	32(H),H;B	104a,F;A	D,(H)(F*1);ap:
c
aq:
A	l0+8(FP),D
A	D,D;A$408,(F)(D*1)
c

TEXT ·Fn16755(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),H;E	60(J),F;A(F)(H*1),F;L	F,F;T	a3;E	2008(J),F;B(H)(F*1),H;AN$2,H;AO	a0;A$1,D;U	aa;a0:L	M,M;Y	a1;A$1,D;U	aa;a1:AN$18,H;AO	a2;A$1,D;U	aa;a2:A$1183,H;U	a7;a3:E	2608(J),F;A(F)(H*1),F;L	F,F;T	a4;A$1,D;U	aa;a4:L	M,M;Y	a5;A$1,D;U	aa;a5:E	2008(J),F;B(H)(F*1),H;AN$18,H;AO	a6;A$1,D;U	aa;a6:A$1195,H;a7:
B	D,m+0(FP)
A	H,68a;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a8;A$9123030,J;A	68a,H;A$8894663,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a8
A	l0+8(FP),J
A$40,H;A$338,M;Q	G,G;A	G,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),F
K	40(F),$0;Y	a9;a8:Q	D,D
A D,r0+24(FP)
c
a9:Q	D,D;aa:
A D,r0+24(FP)
c

TEXT ·Fn16758(SB),$40-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	ac;a0:B	32(D),G;E-32(N),M;A	M,80(D);E	1896(J),M;A(M)(G*1),N;L	N,N;Y	a7;R$768,N;W(N)(G*1),S;K	S,$255;T	a1;AB$0,(G)(N*1);U	a7;a1:E-1(S),N;W	R8B,N;K	N,$3;Ad	a7;E	2728(J),N;E	2720(J),P;A(P)(G*1),P;R$80,P;j	G,P;C(P),P;B	64(D),V;C	S,H;A(N)(G*1),G;A$256,N;y	H,N;g	V,P;w	ab;B	56(D),S;s$4,P;B(P)(S*1),V;B	8(P)(S*1),F;B	Ty10(SB),S;g	V,S;T	aa
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,28a;B(F),M;A	G,J;A	N,H;O	M
B	m+0(FP),D
K	40(D),$0;T	a5;B	32(D),G
A	l0+8(FP),M
E	2724(M),N;A(N)(G*1),N;R$80,N;E	2732(M),S;A	28a,P;A(P)(G*1),P;j	G,N;A(S)(G*1),J;L	P,P;Y	a2;E	768(P),S;W(S)(G*1),S;E-1(S),P;W	R10B,P;K	P,$3;w	a3;a2:R$2044,M;A(M)(G*1),G;U	a4;a3:C	S,H;A$256,G;y	H,G;a4:C(N),M;B	64(D),N;g	N,M;w	a9;B	56(D),N;s$4,M;B(M)(N*1),S;B	8(M)(N*1),F;B	Ty10(SB),M;g	S,M;T	a8;B(F),M;A	G,H;O	M
B	m+0(FP),G
K	40(G),$0;Y	a6;a5:Q	D,D
A D,r0+24(FP)
c
a6:B	G,D;a7:R$32,80(D);A$1,D
A D,r0+24(FP)
c
a8:B	S,D;B	M,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	V,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:AK	D,D;U	ac

TEXT ·Fn16786(SB),$96-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;E	60(J),G;A(G)(F*1),G;L	G,G;Y	a4;L	J,J;T	a0;Q	G,G;U	a2;a0:A	J,G;A(G)(F*1),G;L	G,G;Y	a1;Q	G,G;U	a2;a1:E	2000(J),G;A(G)(F*1),G;L	G,G;T	a2;E	4(J),N;A(N)(F*1),N;R$184,N;A(N)(F*1),G;a2:L	G,G;Y	a4;A	G,80a;A	G,J;B D,(f);A J,8a;O ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;L	D,D;Y	a3;B	H,D
A	l1+12(FP),H
A	l0+8(FP),J
A	80a,G;U	a7;a3:B	H,D
A	l1+12(FP),H
A	l0+8(FP),J
a4:L	J,J;T	a5;Q	G,G;U	a7;a5:A	J,G;A(F)(G*1),G;L	G,G;Y	a6;Q	G,G;U	a7;a6:E	1996(J),G;A(F)(G*1),G;L	G,G;T	a7;E	4(J),N;A(F)(N*1),N;R$180,N;A(F)(N*1),G;a7:L	G,G;T	a8;A$2,D;U	af;a8:A	G,N;A(F)(N*1),F;L	F,F;T	a9;A$2,D;U	af;a9:A	G,84a;A	H,J;A$47,H;A$2,M;B D,(f);A J,8a;B H,16a;A M,24a;O ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	ad;L	D,D;T	aa;A$1567,D;U	ac;aa:B	F,D
A	l1+12(FP),J
A$2,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18859(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	ad;L	D,D;T	ab;A$1567,D;U	ac;ab:B	F,D
A	l0+8(FP),J
A	84a,H
A	l1+12(FP),M
B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn16969(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	ad;L	D,D;Y	ah;B	F,D
A	l1+12(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn18860(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	ad;L	D,D;T	ag;B	H,F;A$1577,D;ac:A	D,76a;B	F,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	ad;A$9123030,J;A	76a,H;A$8594439,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	ad
A	l0+8(FP),J
A$80,H;A$786691,M;Q	G,G;A	G,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),F
K	40(F),$0;Y	ae;ad:Q	D,D
A D,r0+32(FP)
c
ae:Q	D,D;af:
A D,r0+32(FP)
c
ag:A$1,D
A D,r0+32(FP)
c
ah:Q	D,D
A D,r0+32(FP)
c

TEXT ·Fn16868(SB),$80-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;E	2576(J),G;A(G)(F*1),G;K	G,$1;Y	a0;A$2,D;U	a7;a0:
A	J,l0+8(FP)
E	952(J),G;A(G)(F*1),G;L	G,G;Y	a3;E	12(J),G;A(G)(F*1),G;E	116(G),N;A(N)(F*1),N;R$40,N;W(F)(N*1),N;AN$3,N;AO	a1;A$2,D;U	a7;a1:A	G,G;A(G)(F*1),F;K	F,$772;AD	a2;A$2,D;U	a7;a2:K	F,$65536;T	a3;A$2,D;U	a7;a3:
B	D,m+0(FP)
A	H,l1+12(FP)
A	H,J;Q	H,H;A$2,M;B D,(f);A J,8a;B H,16a;A M,24a;O ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;Y	a4;B	F,D
A	l1+12(FP),J
Q	H,H;A$2,M;B D,(f);A J,8a;B H,16a;A M,24a;O ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;Y	a4;A$1,D;U	a7;a4:B	F,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$9123752,J;A$1621,H;A$8935591,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a5
A	l0+8(FP),J
A$80,H;A$786691,M;Q	G,G;A	G,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn16899(SB)
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:Q	D,D
A D,r0+32(FP)
c
a6:Q	D,D;a7:
A D,r0+32(FP)
c

TEXT ·Fn1720(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;E	4(J),G;A	G,60a;A(G)(F*1),N;L	N,N;T	a0;B	·_consts+24(SB),N;A(N)(F*1),F;U	a3;a0:R$24,N;W(F)(N*1),N;l	N,N;K	N,$2;T	a1;A$27972648,N;U	a2;a1:A$27972584,N;a2:A	N,N;A(N)(F*1),F;a3:
B	D,m+0(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	H,J;A	M,H;A	F,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn1721(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a8;L	D,D;T	a9;B	32(F),N
A	l0+8(FP),S
L	S,S;T	a4;Q	S,S;U	a6;a4:A	S,S;A(S)(N*1),S;L	S,S;T	a5;Q	S,S;U	a6;a5:A	S,S;A(S)(N*1),S;a6:A	60a,P;A(P)(N*1),J;L	J,J;Y	a7;E	8(J),V;A(V)(N*1),X;K	X,$-1;Y	a7;q	X;A	X,(N)(V*1);a7:A	S,56a;B	F,D;A	S,H
A	l1+12(FP),M
A	l2+16(FP),G
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn1715(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a8;L	D,D;Y	a9;B	32(F),N;A	60a,S;A(S)(N*1),J;A	D,H;A	56a,M;Q	G,G;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn1717(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a9;a8:
c
a9:
c

TEXT ·Fn17590(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	H,J;A$9137603,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17250(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;T	a1;B	F,D;B D,(f);O ·gcasmFwdFn17921(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a2;A	D,64a;B	H,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	64a,F;L	F,F;A$8388607,G;A$2147483647,N;Aa	N,G;r	G,F;K	F,$128;T	a0;A$9130627,J;A$179,H;A$9077761,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$14,J;A$114,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;Q	D,D
A D,r0+24(FP)
c
a0:A$9130627,J;A$181,H;A$9077761,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$14,J;A$524290,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;Q	D,D
A D,r0+24(FP)
c
a1:A	D,68a
A	l0+8(FP),J
A	D,H
A	l2+16(FP),M
B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17580(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;A	D,60a;B	F,D;A	68a,J;B D,(f);A J,8a;O ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:Q	D,D
A D,r0+24(FP)
c
a3:A	60a,D
A D,r0+24(FP)
c

TEXT ·Fn17592(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;A	F,60a;R$-16,F;A	F,68a;A	F,80(D);B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17569(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;L	D,D;T	a3;A	D,64a;B	F,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),F
L	F,F;T	a0;A$9134044,J;A$313,H;A$8847020,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$14,J;A$106,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;A	64a,D;U	a3;a0:A$9134044,J;A$316,H;A$8847020,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F;A	60a,N;R$-12,N
A	l2+16(FP),S
A	S,(F)(N*1);A	68a,G;A	G,N
A	l1+12(FP),S
L	S,S;A$9844351,P;u	S,P;A	P,(F)(N*1);A$14,J;A$108,H;A$8607876,M;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:Q	D,D
A D,r0+24(FP)
c
a2:A	64a,D;a3:A	60a,H;A	H,80(F)
A D,r0+24(FP)
c

TEXT ·Fn1767(SB),$56-12
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;A	96(D),F;A	H,G;k	F,H;B	32(D),F;K	H,$65536;Af	a0;E-32(G),H;A	H,80(D);L	J,J;Y	a2
B	D,m+0(FP)
U	a4;a0:O Hp0(SB);a1:AK	D,D;U	a1;a2:R$32,80(D)
c
a3:A	H,J;a4:E	24(J),H;A(H)(F*1),H;A	H,36a;A	J,G;A(G)(F*1),G;L	G,G;Y	a5;R$8,G;A(G)(F*1),G;L	G,G;T	a9;a5:E	4(J),G;A(G)(F*1),M;K	M,$5;Y	aa;A	J,44a;A	G,40a;E	12(J),H;A(H)(F*1),J;B D,(f);A J,8a;O ·Fn1767(SB)
B	m+0(FP),D
K	40(D),$0;T	ab;B	32(D),F;A	40a,G;A(G)(F*1),G;C	G,H;A$1,M;y	H,M;L$214028,M;Y	a6;K	G,$17;SETLS	CL;W	CL,H;U	a7;a6:Q	H,H;a7:L	H,H;Y	a8;A	36a,H;U	aa;a8:A	44a,H;R$44,H;A(H)(F*1),J;B D,(f);A J,8a;O ·Fn1767(SB)
B	m+0(FP),D
K	40(D),$0;T	ab;B	32(D),F;A	36a,H;U	aa;a9:B D,(f);A J,8a;O ·gcasmFwdFn15401(SB)
B	m+0(FP),D
K	40(D),$0;T	ab;B	32(D),F;A	36a,H;aa:L	H,H;T	a3;U	a2;ab:
c

TEXT ·Fn17729(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a2;B	32(D),G;E	8(J),M;A(G)(M*1),M;L	M,M;Y	a2;A	J,M;A(M)(G*1),M;R$32,M;A(M)(G*1),G;L	G,G;Y	a0;B	64(D),M;C	G,G;g	M,G;w	a6;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),F;B	Ty9(SB),G;g	N,G;T	a5
A	J,l0+8(FP)
B(F),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;T	a3;K	D,$1;T	a1;B	32(H),H
A	l0+8(FP),F
R$52,F;q(H)(F*1);A$1,D
A D,r0+16(FP)
c
a0:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$9118823,J;A$202,H;A$8413865,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$16,J;A$152,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;Q	D,D;a1:
A D,r0+16(FP)
c
a2:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$9118823,J;A$190,H;A$8413865,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$16,J;A$786690,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:Q	D,D
A D,r0+16(FP)
c
a5:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);AK	D,D

TEXT ·Fn18001(SB),$80-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
AC	AL,(D);A$24,J;A$9121063,H;A$107,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;T	a0;Q	D,D;U	a7;a0:A	D,64a;B	32(F),G;E	8(D),N;A	N,68a;AY$1,(G)(N*1);A	D,J
A	l4+24(FP),H
Q	M,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17987(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;T	a1;B	32(F),G;Q	M,M;U	a3;a1:B	F,D;A	64a,J
A	l0+8(FP),H
A	l1+12(FP),M
B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17992(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;T	a2;B	32(F),G;Q	M,M;U	a3;a2:B	F,D;A	64a,J
A	l2+16(FP),H
A	l3+20(FP),M
B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17994(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	32(F),G;L	D,D;Al	DIB;W	DIB,M;a3:A	M,60a;A	68a,N;A(G)(N*1),N;AN$10,N;AH	a4;A	64a,H;R$12,H;A	H,68a;A(H)(G*1),J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn18622(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;B	32(D),F;A	68a,G;A$0,(F)(G*1);B	D,F;a4:B	F,D;A	64a,J;Q	H,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17980(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A	64a,J;A$24,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18832(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A	64a,J;A$9121063,H;A$116,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:Q	D,D
A D,r0+32(FP)
c
a6:A	60a,D;a7:
A D,r0+32(FP)
c

TEXT ·Fn18056(SB),$104-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
B	32(D),F;A	80(D),X;A	X,88a;E-64(X),Z;A	Z,80(D);E-20(X),Z;A	Z,92a;A$0,(F)(Z*1);E-40(X),Z;A	J,(F)(Z*1);E-40(X),J;A	H,M;Q	G,G;A	P,V;A	G,H;A	S,P;A	N,S;A	H,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn18052(SB);C 40a,D
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F;A	88a,M;E-44(M),G
A	l3+20(FP),N
A	N,(F)(G*1);E-48(M),G
A	l2+16(FP),N
A	N,(F)(G*1);E-52(M),G
A	l1+12(FP),N
A	N,(F)(G*1);A	92a,G;A(G)(F*1),J;L	J,J;Y	a0;R$-52,M;A$11331,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn19226(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;a0:
A	l0+8(FP),J
Q	H,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18739(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a1;A	88a,M;R$-52,M;A	D,J;A$11331,H;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn19226(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H;A	92a,F;A(F)(H*1),J;L	J,J;Y	a3;B D,(f);A J,8a;O ·gcasmFwdFn19216(SB)
B	m+0(FP),H
K	40(H),$0;Y	a2;a1:
c
a2:B	H,D;a3:A	88a,H;A	H,80(D)
c

TEXT ·Fn1809(SB),$64-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);B D,(f);A J,8a;O ·gcasmFwdFn13600(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),H
A	l0+8(FP),J
E-16(J),F;A	F,G;A(G)(H*1),G;L	G,G;Y	a5;A	F,52a;A	G,M;E	4(G),N;A(N)(H*1),S;E-1(S),P;A(M)(H*1),V;A	P,(H)(N*1);K	S,$1;T	a2;A(M)(H*1),M;L	M,M;Y	a0;A	M,M;A$0,(H)(M*1);a0:A	V,48a;A	S,44a;E	8(G),M;A(M)(H*1),M;L	M,M;Y	a1;A	M,M;A$0,(H)(M*1);a1:A	G,J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A	44a,H;K	H,$1;A	52a,F
A	l0+8(FP),J
A	48a,V;a2:T	a3;A	V,J;B D,(f);A J,8a;O ·gcasmFwdFn447(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A	52a,F;a3:A	F,J;B D,(f);A J,8a;O ·gcasmFwdFn446(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
R$-80,J;B D,(f);A J,8a;O ·gcasmFwdFn13313(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),H
A	l0+8(FP),F
R$-24,F;A	F,F;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:
c
a5:
c

TEXT ·Fn18173(SB),$88-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(D),F;A	J,P;B	P,72a;A(F)(P*1),F;L	F,F;T	a4
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	S,l5+28(FP)
B D,(f);O ·gcasmFwdFn17309(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),F;B	72a,P;A	D,(F)(P*1);L	D,D;T	a0;Q	D,D;U	a8;a0:B	H,D
A	l0+8(FP),J
A	l1+12(FP),H
A	l2+16(FP),M
A	J,G;A	J,N
A	l5+28(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn18169(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	32(F),H;L	D,D;T	a7;B	72a,G;A(G)(H*1),J;L	J,J;T	a1;Q	D,D;U	a8;a1:
A	l5+28(FP),M
R$20,M;W(H)(M*1),H;AN$0,H;AH	a2;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn17307(SB)
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),H;U	a3;a2:B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn17305(SB)
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),H;a3:B	72a,F;A$0,(H)(F*1);Q	D,D
A D,r0+32(FP)
c
a4:A	J,G;A	J,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn18169(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:Q	D,D
A D,r0+32(FP)
c
a6:L	D,D;Y	a9;B	32(F),H;a7:B	72a,F;A(H)(F*1),F;R$16,F;AY$4,(H)(F*1);A$1,D;a8:
A D,r0+32(FP)
c
a9:Q	D,D
A D,r0+32(FP)
c

TEXT ·Fn18293(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	64(H),G;E	4(H),M;A(M)(F*1),J;E	8(H),M;A(M)(F*1),H;A(G)(F*1),F;A	F,56a;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17752(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;T	a0;B	F,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$9128758,J;A$603,H;A$8773342,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$16,J;A$524304,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;Q	D,D
A D,r0+16(FP)
c
a0:A	D,60a;A	D,J
A	l0+8(FP),H
B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17719(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;Y	a1;B	F,D;A	60a,J
A	l0+8(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17720(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;Y	a1;B	F,D;A	60a,J
A	l0+8(FP),H
A$1,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17718(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;Y	a1;B	F,D;A	56a,J;A$408,H;A	60a,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18579(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;Y	a1;A$1,D;U	a4;a1:B	F,D;A	60a,J;B D,(f);A J,8a;O ·gcasmFwdFn17726(SB)
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:Q	D,D
A D,r0+16(FP)
c
a3:Q	D,D;a4:
A D,r0+16(FP)
c

TEXT ·Fn1840(SB),$120-40
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
AC	AL,(D);A	N,J;B D,(f);A J,8a;O ·gcasmFwdFn15124(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a8;A	D,88a
A	l0+8(FP),J
Q	M,M;A	D,F;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn15558(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a8;L	D,D;T	a0;B	F,D;A	88a,J;B D,(f);A J,8a;O ·gcasmFwdFn15129(SB)
B	m+0(FP),H
K	40(H),$0;T	a8;B$-1,D
B D,r0+32(FP)
c
a0:A	D,100a;B	32(F),N;E	4(D),S;A(S)(N*1),J;A	D,S;A(S)(N*1),H;A	H,84a;B	F,D
A	l4+24(FP),M
A$32,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn15666(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a8;B	32(F),P;L	D,D;Y	a6
A	l2+16(FP),M
L	M,M;T	a1;Q	V,V;U	a3;a1:A	M,V;A(V)(P*1),V;L	V,V;T	a2;Q	V,V;U	a3;a2:R$8,V;A(V)(P*1),V;a3:L	V,V;Y	a4;R$4,V;A(V)(P*1),V;R$12,V;A(V)(P*1),P;U	a5;a4:Q	P,P;a5:A	D,96a;A	D,J;A	100a,H
A	l3+20(FP),G
Q	N,N;A	P,S;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn1845(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a8;A	D,80a;B	F,D;A	100a,J;B D,(f);A J,8a;O ·gcasmFwdFn15551(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a8;A	D,76a;B	H,D;A	96a,J;B D,(f);A J,8a;O ·gcasmFwdFn15681(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a8;A	76a,F;A	80a,G;AY	G,F;B	32(H),P;AY	F,D;U	a7;a6:B	F,H;A$-1,D;a7:A	D,92a;A	84a,F;R$120,F;B(P)(F*1),F;B	F,104a;B	H,D;A	100a,J;B D,(f);A J,8a;O ·gcasmFwdFn15550(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a9;a8:Q	D,D
B D,r0+32(FP)
c
a9:A	92a,H;L	H,H;AD	aa;C	H,H;U	ab;aa:B	104a,H;A$4294967295,F;ANDQ	F,H;ab:B	H,D
B D,r0+32(FP)
c

TEXT ·Fn18520(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),H;E	24(M),F;A	F,60a;A(F)(H*1),J;A	J,56a;B D,(f);A J,8a;O ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;K	D,$116;Y	a1;K	D,$28;T	a0;B	H,D;A	56a,J;B D,(f);A J,8a;O ·gcasmFwdFn18583(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),F;E	8(D),G;A(G)(F*1),G;U	a2;a0:B	H,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$9131175,J;A$1748,H;A$8696247,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$6,J;A$224,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;Q	D,D
A D,r0+24(FP)
c
a1:B	H,D;A	56a,J;B D,(f);A J,8a;O ·gcasmFwdFn18581(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),F;E	8(D),N;A(N)(F*1),G;a2:L	G,G;T	a3;Q	D,D;U	a6;a3:
A	l2+16(FP),M
E	32(M),N;A(F)(N*1),N;R$4,N;A(F)(N*1),N;K	N,$2;Y	a4;Q	D,D;U	a6;a4:A	60a,N;A	G,(F)(N*1);B	H,D
A	l0+8(FP),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:Q	D,D
A D,r0+24(FP)
c
a6:
A D,r0+24(FP)
c

TEXT ·Fn18528(SB),$96-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),H;A	80(D),F;A	F,60a;R$-48,F;A	F,76a;A	F,80(D);E	24(M),F;A	F,84a;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a7;B	32(H),F;K	D,$6;Y	a1;A	84a,G;A(G)(F*1),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a7;K	D,$912;Y	a0;Q	D,D;U	aa;a0:B	32(H),F;a1:A	84a,G;A(F)(G*1),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a7;B	32(H),F;E	72(D),G;A	G,80a;A(G)(F*1),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn19452(SB);C 16a,D;L	D,D;A$0,H;AM	D,H;L	H,H;T	a2
B	m+0(FP),H
U	a9;a2:
B	m+0(FP),D
B	32(D),H;A	80a,F;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;L	D,D;AW	a3;A	D,64a;Q	J,J;A	76a,G;U	ac;a3:Q	D,D;a4:L	D,D;Y	a9;A	76a,G;A	G,G;A(F)(G*1),G;L	G,G;T	a5;Q	D,D;U	aa;a5:
A	l2+16(FP),M
E	32(M),N;A(F)(N*1),N;R$4,N;A(F)(N*1),N;K	N,$2;Y	a6;Q	D,D;U	aa;a6:A	84a,N;A	G,(F)(N*1);B	H,D
A	l0+8(FP),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a8;a7:Q	D,D
A D,r0+24(FP)
c
a8:B	F,H;U	aa;a9:Q	D,D;aa:A	60a,F;A	F,80(H)
A D,r0+24(FP)
c
ab:R$4,N;B	F,H;A	M,J;B	G,F;A	N,G;ac:A	J,68a;A	G,72a;A	80a,G;A(F)(G*1),F;B	H,D;A	J,H;A	F,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	D,M;A(M)(G*1),M;A	72a,N;A	N,S;A	M,(G)(S*1);A	68a,M;q	M;A	64a,S;K	S,M;T	ab;B	F,H;A$1,D;B	G,F;U	a4

TEXT ·Fn18562(SB),$96-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,76a;E-16(M),G;A	G,80(D);E-8(M),G;A	G,84a;B$0,(F)(G*1);R$-8,M;A	H,J;A$11586,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18437(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;L	D,D;Y	a2;B	32(F),S;A	76a,P;E-4(P),V;A(S)(V*1),V;L	V,V;T	a2;A	84a,V;A(S)(V*1),M;L	M,M;T	a0;A$-1,D;U	a1;a0:A	M,80a;B	F,D;A	M,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),F
A	80a,M;a1:
A	l0+8(FP),J
Q	H,H;A	D,G
A	l1+12(FP),N
B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn18561(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;U	a3;a2:B	F,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$9133819,J;A$1614,H;A$8495742,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$6,J;A$786691,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:Q	D,D;a5:A	76a,H;A	H,80(F)
A D,r0+16(FP)
c

TEXT ·Fn18642(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;T	a0;Q	J,J;U	a2;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A$16,J;A$9133619,H;A$39,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;L	D,D;T	a1;Q	J,J;U	a2;a1:A	D,60a;B	32(F),H;A	D,J;A$1,(H)(J*1);B	F,D;B D,(f);O ·gcasmFwdFn19029(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a4;B	32(H),F;A	60a,J;E	4(J),G;A	D,(F)(G*1);L	D,D;Y	a3
A	l0+8(FP),H
E	16(H),G;q(F)(G*1);E	12(J),G;A	H,(F)(G*1);a2:A	J,D
A D,r0+16(FP)
c
a3:B	H,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$9133619,J;A$47,H;A$9107820,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$6,J;A$524303,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;Q	J,J;B D,(f);A J,8a;O ·gcasmFwdFn19031(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A	60a,J;A$9133619,H;A$60,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn18665(SB),$104-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AC	AL,(D);B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18664(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	ae;L	D,D;Y	ad;B	32(F),H
A	l2+16(FP),G
A	G,G;A(G)(H*1),M;L	M,M;Y	a0;A$1,D;U	ag;a0:
A	l0+8(FP),M
E	4(M),N;A(N)(H*1),H;L	H,H;T	a1;A$1,D;U	ag;a1:B	G,88a;A	N,84a;B	F,D;Q	J,J;B D,(f);A J,8a;O ·gcasmFwdFn17281(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	ae;L	D,D;T	a2;Q	D,D;U	ag;a2:A	D,80a;A	D,J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn17286(SB)
B	m+0(FP),D
K	40(D),$0;T	ae;A	80a,J;B D,(f);A J,8a;O ·gcasmFwdFn17288(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	ae;B	32(H),F;L	D,D;T	a3;Q	D,D;U	a9;a3:A	D,76a;A	84a,S;A(S)(F*1),M
A	l0+8(FP),S
A	S,S;A(S)(F*1),G;A	D,J;A	80a,N;B	H,D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn17298(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	ae;B	32(F),H;L	D,D;T	a4;B	H,F;Q	D,D
B	m+0(FP),H
U	a9;a4:A	76a,G;E	4(G),M;A(M)(H*1),M;K	M,$1;Y	a5;Q	G,G;U	a7;a5:A	G,M;A(H)(M*1),M;A(M)(H*1),M;K	M,$1;Y	a6;Q	G,G;U	a7;a6:R$12,G;A(G)(H*1),G;L	G,G;AZ	SIB;W	SIB,G;a7:L	G,G;Y	a8;B	H,F;A$1,D
B	m+0(FP),H
U	a9;a8:B	88a,G;AY$4,(H)(G*1);B	H,F;A$1,D
B	m+0(FP),H
a9:A	D,72a;A	80a,J;E	36(J),G;A(F)(G*1),M;L	M,M;T	ac;E	24(J),G;A(F)(G*1),M;E-1(M),N;A	N,(F)(G*1);E	32(J),G;A(F)(G*1),N;E	20(J),S;A(F)(S*1),S;E(S)(M*4),M;E-4(M),M;A	M,M;A(F)(M*1),M;K	M,N;AO	ah;E	12(J),S;A(F)(S*1),P;A	N,V;k	M,N;A	P,X;k	N,P;A	P,(F)(S*1);E-1(X),S;r$15,S;AN$0,N;AO	ab;z	N;L	S,S;Y	aa;z	S;U	ab;aa:E	4(J),P;A(F)(P*1),X;R$320,X;A(F)(X*1),X;A	X,(F)(P*1);A$15,S;ab:E	1(M),P;K	V,P;T	aj;U	ah;ac:z	M;A	M,(F)(G*1);U	af;ad:Q	D,D
A D,r0+24(FP)
c
ae:Q	D,D
A D,r0+24(FP)
c
af:B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),H
K	40(H),$0;T	ae;A	72a,D;ag:
A D,r0+24(FP)
c
ah:E	40(J),N;A$0,(F)(N*1);A	M,(F)(G*1);U	af;ai:R$-2,N;aj:L	S,S;T	ak;E	4(J),S;A(F)(S*1),P;R$320,P;A(F)(P*1),P;A	P,(F)(S*1);A$15,S;U	al;ak:z	S;al:L	S,S;Y	am;z	S;U	an;am:E	4(J),P;A(F)(P*1),V;R$320,V;A(F)(V*1),V;A	V,(F)(P*1);A$15,S;an:K	N,$2;T	ai;U	ah

TEXT ·Fn18701(SB),$128-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A$9380530,F;U	a1;a0:A	108a,J;q	J;A	88a,G;q	G;B	H,D;B	F,H;A	G,F;a1:A	J,108a;A	F,88a;A	J,F;B	F,112a;j	F,H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,84a;A	88a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	84a,G;K	D,G;T	a2;B	112a,M;W(M)(F*1),M;L	M,M;T	a0;A	G,D;U	a3;a2:A	D,J;A	G,D;A	J,G;a3:K	D,G;Y	a4
A	l0+8(FP),D
A$9392426,J;U	a6;a4:A$24243824,D
A D,r0+16(FP)
c
a5:A	104a,D;q	D;A	80a,J;q	J;a6:A	D,104a;A	J,80a;A	D,G;B	G,112a;j	G,F;AA(F),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,76a;A	80a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	76a,G;K	D,G;T	a7;B	112a,M;W(M)(F*1),M;L	M,M;T	a5;A	G,D;U	a8;a7:A	D,J;A	G,D;A	J,G;a8:K	D,G;Y	a9
A	l0+8(FP),D
A$9422879,J;U	ab;a9:A$24243860,D
A D,r0+16(FP)
c
aa:A	100a,D;q	D;A	72a,J;q	J;ab:A	D,100a;A	J,72a;A	D,G;B	G,112a;j	G,F;AA(F),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,68a;A	72a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	68a,G;K	D,G;T	ac;B	112a,M;W(M)(F*1),M;L	M,M;T	aa;A	G,D;U	ad;ac:A	D,J;A	G,D;A	J,G;ad:K	D,G;Y	ae
A	l0+8(FP),D
A$9364157,J;U	ag;ae:A$24243896,D
A D,r0+16(FP)
c
af:A	96a,D;q	D;A	64a,J;q	J;ag:A	D,96a;A	J,64a;A	D,G;B	G,112a;j	G,F;AA(F),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,60a;A	64a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	60a,G;K	D,G;T	ah;B	112a,M;W(M)(F*1),M;L	M,M;T	af;A	G,D;U	ai;ah:A	D,J;A	G,D;A	J,G;ai:K	D,G;Y	aj
A	l0+8(FP),D
A$9368451,J;U	al;aj:A$24243932,D
A D,r0+16(FP)
c
ak:A	92a,G;q	G;A	56a,J;q	J;B	D,H;A	G,D;al:A	D,92a;A	J,56a;A	D,G;B	G,112a;j	G,F;AA(F),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	D,52a;A	56a,H;A	H,H
B	m+0(FP),D
j	32(D),H;AA(H),J;B D,(f);A J,8a;O ·gcasmFwdFn18778(SB);C 16a,D;A	52a,H;K	D,H;T	am
B	m+0(FP),D
B	32(D),F;B	112a,G;W(G)(F*1),G;L	G,G;T	ak;A	H,F;U	an;am:A	H,F;A	D,H
B	m+0(FP),D
an:K	F,H;Y	aq;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	ao;A$9127827,J;A$168,H;A$8873701,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	ao;A$57,J;A$176,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	ap;ao:Q	D,D
A D,r0+16(FP)
c
ap:Q	D,D
A D,r0+16(FP)
c
aq:A$24243968,D
A D,r0+16(FP)
c

TEXT ·Fn18805(SB),$40-8
I
B m+0(FP),D
AC	AL,(D);B D,(f);O ·gcasmFwdFn19029(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a0;B	32(H),F;B	·_consts+1272(SB),G;A	D,(F)(G*1);L	D,D;Y	a1;B	H,D;B D,(f);O ·gcasmFwdFn19029(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a0;B	32(H),F;B	·_consts+1280(SB),G;A	D,(F)(G*1);L	D,D;Y	a1;Q	D,D;A$-2048,J;A$3,G;U	a4;a0:
c
a1:j	·_consts+1272(SB),F;A(F),J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn19031(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),H;B	·_consts+1272(SB),F;A$0,(H)(F*1);B	·_consts+1280(SB),F;A(H)(F*1),J;B D,(f);A J,8a;O ·gcasmFwdFn19031(SB)
B	m+0(FP),H
K	40(H),$0;T	a0;B	32(H),F;B	·_consts+1280(SB),D;A$0,(F)(D*1);Q	D,D;a2:j	·_consts+1328(SB),F;A	D,(F)
c
a3:R$32,J;R$4,G;E	4(N),D;a4:B	·_consts+1288(SB),M;R	J,M;W(M)(F*1),M;A	D,N;y$3,D;L	M,M;Y	a8;B	·_consts+1296(SB),M;R	J,M;W(M)(F*1),M;L	M,M;Y	a7;B	·_consts+1304(SB),M;R	J,M;W(M)(F*1),M;L	M,M;Y	a6;B	·_consts+1312(SB),M;R	J,M;W(M)(F*1),M;L	M,M;Y	a5;K	J,$-32;T	a3;Q	D,D;U	aa;a5:E	28164088(J),M;U	a9;a6:z	G;E	28162032(D),M;U	a9;a7:R$-2,G;E	28162024(D),M;U	a9;a8:R$-3,G;E	28162016(D),M;a9:E	4(M),N;AB$1,(F)(N*1);B	·_consts+1336(SB),N;A	G,(F)(N*1);A	M,G;A$0,(F)(G*1);A$1,D;aa:L	D,D;Y	a1;Q	D,D;A$-2048,J;A$3,G;U	ac;ab:R$32,J;R$4,G;E	4(N),D;ac:B	·_consts+1288(SB),M;R	J,M;W(M)(F*1),M;A	D,N;y$3,D;L	M,M;Y	ag;B	·_consts+1296(SB),M;R	J,M;W(M)(F*1),M;L	M,M;Y	af;B	·_consts+1304(SB),M;R	J,M;W(M)(F*1),M;L	M,M;Y	ae;B	·_consts+1312(SB),M;R	J,M;W(M)(F*1),M;L	M,M;Y	ad;K	J,$-32;T	ab;Q	D,D;U	ai;ad:E	28164088(J),M;U	ah;ae:z	G;E	28162032(D),M;U	ah;af:R$-2,G;E	28162024(D),M;U	ah;ag:R$-3,G;E	28162016(D),M;ah:E	4(M),N;AB$1,(F)(N*1);B	·_consts+1344(SB),N;A	G,(F)(N*1);A	M,G;A$0,(F)(G*1);A$1,D;ai:L	D,D;Y	a1;B	·_consts+1320(SB),H;AB$1,(F)(H*1);A$1,D;U	a2

TEXT ·Fn18821(SB),$80-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);A$28161988,J;A$11641,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn19032(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;Y	a3;B	32(F),G;B	·_consts+1352(SB),N;A(N)(G*1),N;L	N,N;Y	a3;B	·_consts+1360(SB),N;A(N)(G*1),N;L	N,N;Y	a3;E	4(N),S;A(G)(S*1),S;A(S)(G*1),S;K	S,$1;T	a3;A	N,N;A(N)(G*1),N;L	N,N;T	a0;A$-1,S;U	a1;a0:A	N,S;A(G)(S*1),S;a1:L	S,S;AW	a3;L	N,N
A	l0+8(FP),S
A$0,D;U	a5;a2:
c
a3:
c
a4:L	N,N;A	V,D;a5:T	a6;Q	P,P;U	a9;a6:L	D,D;AD	a7;Q	P,P;U	a9;a7:A	N,P;A(G)(P*1),P;K	P,D;AS	a8;Q	P,P;U	a9;a8:E	4(N),P;A(G)(P*1),P;E(P)(D*4),P;A	P,P;A(P)(G*1),P;a9:K	S,P;Y	ac;L	N,N;T	aa;A$-1,P;U	ab;aa:A	N,P;A(G)(P*1),P;ab:E	1(D),V;K	P,V;AS	a4;U	a3;ac:L	N,N;Y	a3;L	D,D;Af	a3;A	N,S;A(G)(S*1),P;K	D,P;AD	a3;E	4(N),V;A(G)(V*1),V;E-1(P),X;E(V)(D*4),J;K	D,X;Y	ae;A	D,X;At	D;E(D)(P*1),M;y$2,M;L	M,M;Y	ad;B	G,64a;A	N,52a;B	S,56a;E(V)(X*4),H;E	4(H),H;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);B	64a,G;A	52a,N;B	56a,S;ad:A(G)(S*1),D;E-1(D),H;U	af;ae:A	D,H;A	P,D;af:A	H,(G)(S*1);E	8(N),H;A(H)(G*1),F;L	F,F;Al	DL;W	DL,F;K	D,$3;SETLT	AL;W	AL,D;AY	D,F;A	F,(G)(H*1);U	a3

TEXT ·Fn18923(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a4;B	32(D),F;E	16(J),G;A$0,(F)(G*1);L	H,H;T	a0;Q	M,M;U	a1;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,52a;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	32(H),F
A	l1+12(FP),H
A	l0+8(FP),J
A	52a,G;A	D,M
B	m+0(FP),D
a1:E	4(J),N;A(F)(N*1),N;K	N,$6;T	a3;A	M,(F)(G*1);R$8,J;A(F)(J*1),J;L	J,J;Y	a2;A	J,J;A	H,(F)(J*1);a2:A$1,D
A D,r0+16(FP)
c
a3:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$9123201,J;A$1513,H;A$8802052,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$15,J;A$129,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;Q	D,D
A D,r0+16(FP)
c
a4:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$9123201,J;A$1525,H;A$8636362,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$15,J;A$786690,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:Q	D,D
A D,r0+16(FP)
c
a6:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn18939(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AC	AL,(D);L	H,H;A$0,F;u	J,F;L	F,F;Y	a1
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
B	32(D),F;A	J,N;B	N,56a;A(F)(N*1),S;K	S,$1;T	a0;E	4(J),N;A(N)(F*1),N;E	8(J),S;A(S)(F*1),H;A	N,J;A$9131314,M;A$21,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),F
A	l0+8(FP),J
a0:E	16(J),N;A(N)(F*1),N;E	20(J),S;A	S,52a;A(S)(F*1),H;A	N,J;A$9131314,M;A$29,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),H;A	52a,F;A$0,(H)(F*1)
A	l0+8(FP),F
E	12(F),J;B$0,(H)(J*1);E	8(F),J
A	l2+16(FP),G
A	G,(H)(J*1);R$4,F
A	l1+12(FP),J
A	J,(H)(F*1);B	56a,F;A$2,(H)(F*1);A$1,D
A D,r0+24(FP)
c
a1:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$9131314,J;A$55,H;A$9140140,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$15,J;A$786690,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:Q	D,D
A D,r0+24(FP)
c
a3:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn18940(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AC	AL,(D);L	H,H;A$0,F;u	J,F;L	F,F;Y	a1
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
B	32(D),F;A	J,N;B	N,56a;A(F)(N*1),S;K	S,$1;T	a0;E	4(J),N;A(N)(F*1),N;E	8(J),S;A(S)(F*1),H;A	N,J;A$9131314,M;A$21,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),F
A	l0+8(FP),J
a0:E	16(J),N;A(N)(F*1),N;E	20(J),S;A	S,52a;A(S)(F*1),H;A	N,J;A$9131314,M;A$29,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),H;A	52a,F;A$0,(H)(F*1)
A	l0+8(FP),F
E	12(F),J;B$0,(H)(J*1);E	8(F),J
A	l2+16(FP),G
A	G,(H)(J*1);R$4,F
A	l1+12(FP),J
A	J,(H)(F*1);B	56a,F;A$3,(H)(F*1);A$1,D
A D,r0+24(FP)
c
a1:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$9131314,J;A$69,H;A$9140091,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$15,J;A$786690,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:Q	D,D
A D,r0+24(FP)
c
a3:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn19235(SB),$64-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	96(D),G;A	F,M;k	G,F;K	F,$65536;AD	a0;O Hp0(SB);U	a7;a0:B	32(D),F;E-32(M),G;A	G,80(D);E	8(H),G;A(G)(F*1),M;A	M,N;y$13,M;Q	N,M;A	M,N;v$17,M;Q	N,M;A	M,N;y$5,M;Q	N,M;A	M,(F)(G*1);AN$0,N;AH	a1;R$4,H;q(F)(H*1);U	a3;a1:
B	D,m+0(FP)
A	H,G;A(G)(F*1),F;A	J,H;A	F,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18715(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;L	D,D;T	a2;B	F,D;U	a3;a2:B	32(F),G;E	8(D),M;E	16(D),N;j	G,N;C(N),N;B	64(F),S;A(M)(G*1),J;g	S,N;w	a6;B	56(F),G;s$4,N;B(G)(N*1),M;B	8(G)(N*1),G;B	Ty3(SB),N;g	M,N;T	a5;A	D,52a;B(G),H;B	F,D;B	G,F;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a4;A	52a,J;A$9118368,H;A$232,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;B	F,D;a3:R$32,80(D)
c
a4:
c
a5:B	M,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:U	a7

TEXT ·Fn19299(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	H,H;T	a0;Q	F,F;U	a3;a0:
B	D,m+0(FP)
B	32(D),F;E	20(J),G;A(G)(F*1),G;E	4(J),M;k(F)(M*1),G;K	H,G;Ad	a4;A	J,G;A(F)(G*1),F;L	F,F;T	a1;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$9127656,J;A$363,H;A$8747731,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$36,J;A$786691,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;Q	D,D
A D,r0+16(FP)
c
a1:A	M,52a;B	G,56a;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn19297(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;T	a2;Q	F,F;U	a3;a2:B	32(F),H;B	56a,F;A(F)(H*1),F;A	52a,J;R(H)(J*1),F;a3:A	F,D
A D,r0+16(FP)
c
a4:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$9127656,J;A$358,H;A$8747731,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$36,J;A$125,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:Q	D,D
A D,r0+16(FP)
c
a6:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn1944(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	12(J),G;A(G)(F*1),G;K	H,G;AO	a1;E	8(J),M;A(M)(F*1),M;K	M,G;Y	a0;E	20(J),G;A(G)(F*1),G;K	H,G;AH	a0;K	G,M;AO	a1;A	J,J;A(F)(J*1),J;A	G,N;y$5,N;R	J,N;U	a3;a0:A	J,J;y$5,H;R(F)(J*1),H;A	H,D
A D,r0+16(FP)
c
a1:Q	D,D
A D,r0+16(FP)
c
a2:A	S,M;a3:E	8(N),S;A	S,S;W(F)(S*1),S;L	S,S;Y	a4;K	H,G;Y	a5;q	G;a4:R$32,N;A	M,S;y$5,M;R	J,M;K	N,M;AH	a2;U	a1;a5:A	N,D
A D,r0+16(FP)
c

TEXT ·Fn19707(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;A	80(D),N;A	N,56a;E-16(N),S;A	S,80(D);R$-12,N;A$9844351,(F)(N*1);A	S,N;A	G,(F)(N*1);A	M,J;A$8605332,H;A	S,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17237(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F
A	l1+12(FP),G
A	G,N;A(N)(F*1),S;L	S,S;Y	a0;B	N,64a
A	l2+16(FP),J
A$9613865,H;A$12,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17210(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F;B	64a,G;A(G)(F*1),H
A	l2+16(FP),J
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17487(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F
A	l1+12(FP),G
E	4(G),N;A(N)(F*1),N;L	N,N;Y	a0
A	l2+16(FP),J
A$9716809,H;A$2,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17210(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F
A	l1+12(FP),G
a0:R$4,G;A(F)(G*1),F;L	F,F;Y	a3;A	G,60a
A	l2+16(FP),J
A$9612872,H;A$11,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17210(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F;A	60a,G;A(G)(F*1),H
A	l2+16(FP),J
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17487(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:Q	D,D
A D,r0+24(FP)
c
a2:B	F,D;a3:A	56a,H;A	H,80(D);A$1,D
A D,r0+24(FP)
c

TEXT ·Fn19723(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	40(J),G;A(G)(F*1),J;E	28(H),G;A	G,44a;A(G)(F*1),H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn19817(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;Y	a0;A$29,D;U	a8;a0:B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn19715(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a7;L	D,D;T	a1;A$1,D;U	a8;a1:B	H,D
A	l1+12(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn19715(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a7;L	D,D;T	a2;A$1,D;U	a8;a2:B	32(H),F
A	l1+12(FP),G
A	l0+8(FP),M
K	G,M;Y	aa;E	28(M),G;A(G)(F*1),J;A	44a,G;A(F)(G*1),F;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn19817(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;B	32(F),G;L	D,D;Y	a3
A	l1+12(FP),H
A	l0+8(FP),J
U	a6;a3:
A	l0+8(FP),J
E	8(J),M;A(M)(G*1),M;r$256,M
A	l1+12(FP),H
E	8(H),N;A(N)(G*1),N;r$256,N;K	N,M;Y	a4;L	M,M;A$1,M;A$-1,N;u	N,M;U	a5;a4:A	M,40a;R$4,J;R$4,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17056(SB);C 16a,D;A	D,M;Ag	D
B	m+0(FP),F
B	32(F),G;A	40a,N;L	N,N;u	D,M
A	l1+12(FP),H
A	l0+8(FP),J
a5:L	M,M;Y	a9;a6:E	152(H),M;A(M)(G*1),H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn19716(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;T	a8;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn19828(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a7;A	D,J;B	H,D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn19717(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a8;a7:Q	D,D
A D,r0+16(FP)
c
a8:
A D,r0+16(FP)
c
a9:A	J,M;B	G,F;aa:E	133(M),H;W(F)(H*1),H;L$32,H;A$7,D;A$0,H;u	H,D
A D,r0+16(FP)
c

TEXT ·Fn19787(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
L	H,H;Y	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	H,J;Q	H,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17003(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a3;A	D,68a;L	D,D;T	a0;A$524301,H;A$189,J;U	a1;a0:A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn19784(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;L	D,D;T	a2;B	H,F;A$524322,H;A$191,J;a1:A	H,60a;A	J,56a;B	F,D;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$9127126,J;A	56a,H;A$9232727,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$34,J;A	60a,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A	68a,J;B D,(f);A J,8a;O ·gcasmFwdFn17307(SB)
B	m+0(FP),H
K	40(H),$0;T	a3
c
a2:A	D,64a;B	H,D;A	68a,J;B D,(f);A J,8a;O ·gcasmFwdFn17307(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A	64a,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
A	l0+8(FP),J
A	64a,H;A	D,M
A	l2+16(FP),G
B	m+0(FP),D
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn19781(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a3;A	64a,J;A$9127126,H;A$262,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:
c
a5:
c

TEXT ·Fn20038(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;L	H,H;Y	a2;A	H,G;A(G)(F*1),G;L	G,G;Y	a2;U	a1;a0:B	F,D;A	N,G;A	M,H;a1:A	H,52a;A$8939413,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a3;A	52a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	a0;B	F,D
A	l1+12(FP),H
B	G,F;a2:Q	J,J;U	a4;a3:B	F,D
A	l1+12(FP),H
A	52a,J;B	G,F;a4:L	J,J;T	a5;L	H,H;U	a6;a5:A$8677041,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	a7;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;a6:Y	aa;A	H,G;A(F)(G*1),G;L	G,G;Y	aa;U	a9;a7:Q	D,D
A D,r0+16(FP)
c
a8:B	F,D;A	N,G;A	M,H;a9:A	H,48a;A$8742621,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	ab;A	48a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	a8;B	F,D
A	l1+12(FP),H
B	G,F;aa:Q	J,J;U	ac;ab:B	F,D
A	l1+12(FP),H
A	48a,J;B	G,F;ac:L	J,J;T	ad;L	H,H;U	ae;ad:A$9402502,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	af;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;ae:Y	ai;A	H,G;A(F)(G*1),G;L	G,G;Y	ai;U	ah;af:Q	D,D
A D,r0+16(FP)
c
ag:B	F,D;A	N,G;A	M,H;ah:A	H,44a;A$8701694,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	aj;A	44a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	ag;B	F,D
A	l1+12(FP),H
B	G,F;ai:Q	J,J;U	ak;aj:B	F,D
A	l1+12(FP),H
A	44a,J;B	G,F;ak:L	J,J;T	al;L	H,H;U	am;al:A$9402502,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	an;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;am:Y	aq;A	H,G;A(F)(G*1),F;L	F,F;Y	aq;U	ap;an:Q	D,D
A D,r0+16(FP)
c
ao:A	G,H;ap:A	H,40a;A$8530283,J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;L	D,D;Y	ar
B	m+0(FP),D
B	32(D),F;A	40a,G;R$20,G;A	G,M;A(M)(F*1),F;L	F,F;T	ao;aq:Q	H,H;U	as;ar:
B	m+0(FP),D
A	40a,H;as:L	H,H;Y	av;A	H,J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18897(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	au;at:Q	D,D
A D,r0+16(FP)
c
au:L	D,D;Y	aw;av:A$1,D
A D,r0+16(FP)
c
aw:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn20042(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;L	H,H;Y	a2;A	H,G;A(G)(F*1),G;L	G,G;Y	a2;U	a1;a0:B	F,D;A	N,G;A	M,H;a1:A	H,52a;A$8939413,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a3;A	52a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	a0;B	F,D
A	l1+12(FP),H
B	G,F;a2:Q	J,J;U	a4;a3:B	F,D
A	l1+12(FP),H
A	52a,J;B	G,F;a4:L	J,J;T	a5;L	H,H;U	a6;a5:A$8676994,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	a7;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;a6:Y	aa;A	H,G;A(F)(G*1),G;L	G,G;Y	aa;U	a9;a7:Q	D,D
A D,r0+16(FP)
c
a8:B	F,D;A	N,G;A	M,H;a9:A	H,48a;A$8742621,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	ab;A	48a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	a8;B	F,D
A	l1+12(FP),H
B	G,F;aa:Q	J,J;U	ac;ab:B	F,D
A	l1+12(FP),H
A	48a,J;B	G,F;ac:L	J,J;T	ad;L	H,H;U	ae;ad:A$9402502,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	af;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;ae:Y	ai;A	H,G;A(F)(G*1),G;L	G,G;Y	ai;U	ah;af:Q	D,D
A D,r0+16(FP)
c
ag:B	F,D;A	N,G;A	M,H;ah:A	H,44a;A$8701694,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	aj;A	44a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	ag;B	F,D
A	l1+12(FP),H
B	G,F;ai:Q	J,J;U	ak;aj:B	F,D
A	l1+12(FP),H
A	44a,J;B	G,F;ak:L	J,J;T	al;L	H,H;U	am;al:A$9402502,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	an;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;am:Y	aq;A	H,G;A(F)(G*1),F;L	F,F;Y	aq;U	ap;an:Q	D,D
A D,r0+16(FP)
c
ao:A	G,H;ap:A	H,40a;A$8530283,J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;L	D,D;Y	ar
B	m+0(FP),D
B	32(D),F;A	40a,G;R$20,G;A	G,M;A(M)(F*1),F;L	F,F;T	ao;aq:Q	H,H;U	as;ar:
B	m+0(FP),D
A	40a,H;as:L	H,H;Y	av;A	H,J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18897(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	au;at:Q	D,D
A D,r0+16(FP)
c
au:L	D,D;Y	aw;av:A$1,D
A D,r0+16(FP)
c
aw:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn20047(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;L	H,H;Y	a2;A	H,G;A(G)(F*1),G;L	G,G;Y	a2;U	a1;a0:B	F,D;A	N,G;A	M,H;a1:A	H,52a;A$8939413,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a3;A	52a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	a0;B	F,D
A	l1+12(FP),H
B	G,F;a2:Q	J,J;U	a4;a3:B	F,D
A	l1+12(FP),H
A	52a,J;B	G,F;a4:L	J,J;T	a5;L	H,H;U	a6;a5:A$8676970,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	a7;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;a6:Y	aa;A	H,G;A(F)(G*1),G;L	G,G;Y	aa;U	a9;a7:Q	D,D
A D,r0+16(FP)
c
a8:B	F,D;A	N,G;A	M,H;a9:A	H,48a;A$8742621,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	ab;A	48a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	a8;B	F,D
A	l1+12(FP),H
B	G,F;aa:Q	J,J;U	ac;ab:B	F,D
A	l1+12(FP),H
A	48a,J;B	G,F;ac:L	J,J;T	ad;L	H,H;U	ae;ad:A$9402502,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	af;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;ae:Y	ai;A	H,G;A(F)(G*1),G;L	G,G;Y	ai;U	ah;af:Q	D,D
A D,r0+16(FP)
c
ag:B	F,D;A	N,G;A	M,H;ah:A	H,44a;A$8701694,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	aj;A	44a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	ag;B	F,D
A	l1+12(FP),H
B	G,F;ai:Q	J,J;U	ak;aj:B	F,D
A	l1+12(FP),H
A	44a,J;B	G,F;ak:L	J,J;T	al;L	H,H;U	am;al:A$9402502,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	an;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;am:Y	aq;A	H,G;A(F)(G*1),F;L	F,F;Y	aq;U	ap;an:Q	D,D
A D,r0+16(FP)
c
ao:A	G,H;ap:A	H,40a;A$8530283,J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;L	D,D;Y	ar
B	m+0(FP),D
B	32(D),F;A	40a,G;R$20,G;A	G,M;A(M)(F*1),F;L	F,F;T	ao;aq:Q	H,H;U	as;ar:
B	m+0(FP),D
A	40a,H;as:L	H,H;Y	av;A	H,J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18897(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	au;at:Q	D,D
A D,r0+16(FP)
c
au:L	D,D;Y	aw;av:A$1,D
A D,r0+16(FP)
c
aw:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn20051(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;L	H,H;Y	a2;A	H,G;A(G)(F*1),G;L	G,G;Y	a2;U	a1;a0:B	F,D;A	N,G;A	M,H;a1:A	H,52a;A$8939413,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a3;A	52a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	a0;B	F,D
A	l1+12(FP),H
B	G,F;a2:Q	J,J;U	a4;a3:B	F,D
A	l1+12(FP),H
A	52a,J;B	G,F;a4:L	J,J;T	a5;L	H,H;U	a6;a5:A$8677019,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	a7;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;a6:Y	aa;A	H,G;A(F)(G*1),G;L	G,G;Y	aa;U	a9;a7:Q	D,D
A D,r0+16(FP)
c
a8:B	F,D;A	N,G;A	M,H;a9:A	H,48a;A$8742621,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	ab;A	48a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	a8;B	F,D
A	l1+12(FP),H
B	G,F;aa:Q	J,J;U	ac;ab:B	F,D
A	l1+12(FP),H
A	48a,J;B	G,F;ac:L	J,J;T	ad;L	H,H;U	ae;ad:A$9402502,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	af;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;ae:Y	ai;A	H,G;A(F)(G*1),G;L	G,G;Y	ai;U	ah;af:Q	D,D
A D,r0+16(FP)
c
ag:B	F,D;A	N,G;A	M,H;ah:A	H,44a;A$8701694,J;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	aj;A	44a,M;R$20,M;A	M,N;A(N)(G*1),N;L	N,N;T	ag;B	F,D
A	l1+12(FP),H
B	G,F;ai:Q	J,J;U	ak;aj:B	F,D
A	l1+12(FP),H
A	44a,J;B	G,F;ak:L	J,J;T	al;L	H,H;U	am;al:A$9402502,H;B D,(f);A J,8a;A H,12a;O ·Fn18923(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	at;L	D,D;Y	an;B	32(F),G
A	l1+12(FP),M
L	M,M;B	F,D;A	M,H;B	G,F;am:Y	aq;A	H,G;A(F)(G*1),F;L	F,F;Y	aq;U	ap;an:Q	D,D
A D,r0+16(FP)
c
ao:A	G,H;ap:A	H,40a;A$8530283,J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;L	D,D;Y	ar
B	m+0(FP),D
B	32(D),F;A	40a,G;R$20,G;A	G,M;A(M)(F*1),F;L	F,F;T	ao;aq:Q	H,H;U	as;ar:
B	m+0(FP),D
A	40a,H;as:L	H,H;Y	av;A	H,J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18897(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	au;at:Q	D,D
A D,r0+16(FP)
c
au:L	D,D;Y	aw;av:A$1,D
A D,r0+16(FP)
c
aw:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn2009(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;E	76(J),F;W(H)(F*1),F;K	F,$1;T	a0;E	48(J),F;B(F)(H*1),F;B	·_consts+32(SB),G;B	F,(H)(G*1);E	40(J),F;B(F)(H*1),F;B	·_consts+40(SB),G;B	F,(H)(G*1);E	32(J),F;B(F)(H*1),F;B	·_consts+48(SB),G;B	F,(H)(G*1);E	24(J),F;B(F)(H*1),F;B	·_consts+56(SB),G;B	F,(H)(G*1);E	16(J),F;B(F)(H*1),F;B	·_consts+64(SB),G;B	F,(H)(G*1);E	8(J),F;B(F)(H*1),F;B	·_consts+72(SB),G;B	F,(H)(G*1);E	56(J),F;B(F)(H*1),F;B	·_consts+80(SB),G;B	F,(H)(G*1);E	64(J),F;B(F)(H*1),F;B	·_consts+88(SB),G;B	F,(H)(G*1);E	72(J),F;A(H)(F*1),F;B	·_consts+96(SB),J;A	F,(H)(J*1);A$1263,D;U	a1;a0:A$1262,D;a1:
A D,r0+16(FP)
c

TEXT ·Fn20240(SB),$56-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
A	80(D),G;A	96(D),N;A	G,P;k	N,G;K	G,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
B	32(D),G;E-32(P),N;A	N,80(D);E	4(J),N;W(G)(N*1),P;AY$1,P;AB	R10B,(G)(N*1);L	H,H;Y	a3;E	8(J),N;A(G)(N*1),N;K	N,M;T	a2;E	80(J),N;A(G)(N*1),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a9;B	56(D),N;s$4,G;B(N)(G*1),P;B	8(N)(G*1),F;B	Ty5(SB),G;g	P,G;T	a8
A	J,l0+8(FP)
A	S,l5+28(FP)
B(F),G;n$-24;O	G;n$24
B	m+0(FP),G
K	40(G),$0;T	a4;L	D,D;T	a1;Q	D,D;U	a6;a1:B	G,D
A	l0+8(FP),J
A	l5+28(FP),S
U	a3;a2:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$9120612,J;A$91,H;A$8498916,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$57,J;A$105,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;Q	D,D;U	a7;a3:A	S,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn20241(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+32(FP)
c
a5:B	F,G;a6:B	G,F;a7:R$32,80(F)
A D,r0+32(FP)
c
a8:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn20242(SB),$56-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
A	80(D),G;A	96(D),N;A	G,P;k	N,G;K	G,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
B	32(D),G;E-32(P),N;A	N,80(D);E	4(J),N;W(G)(N*1),P;r$254,P;AB	R10B,(G)(N*1);L	H,H;Y	a3;E	8(J),N;A(G)(N*1),N;K	N,M;T	a2;E	80(J),N;A(G)(N*1),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a9;B	56(D),N;s$4,G;B(N)(G*1),P;B	8(N)(G*1),F;B	Ty5(SB),G;g	P,G;T	a8
A	J,l0+8(FP)
A	S,l5+28(FP)
B(F),G;n$-24;O	G;n$24
B	m+0(FP),G
K	40(G),$0;T	a4;L	D,D;T	a1;Q	D,D;U	a6;a1:B	G,D
A	l0+8(FP),J
A	l5+28(FP),S
U	a3;a2:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$9120612,J;A$91,H;A$8498916,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$57,J;A$105,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;Q	D,D;U	a7;a3:A	S,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn20241(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+32(FP)
c
a5:B	F,G;a6:B	G,F;a7:R$32,80(F)
A D,r0+32(FP)
c
a8:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn20311(SB),$128-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;v$1,M;A	M,116a;E	80(J),G;W(G)(F*1),G;E	128(J),N;A	N,76a;A	M,S;y$3,M;A	M,80a;AN$1,G;AO	a8;L	H,H;Y	aq;K	J,$-128;Y	aq;K	M,$128;Y	a1;K	M,$256;T	a0;K	M,$128;U	a1;a0:K	M,$192;T	aq;K	M,$128;a1:T	a2;E	368(J),G;A$10,(F)(G*1);U	a4;a2:K	M,$192;T	a3;E	368(J),G;A$12,(F)(G*1);U	a4;a3:E	368(J),G;A$14,(F)(G*1);a4:A	H,G;A(G)(F*1),G;A	G,108a;A	N,P;E	4(H),V;E	132(J),X;E	8(H),Z;E	136(J),d;E	12(H),D;E	140(J),N;AG$16,G;A	108a,S;Q	S,G;r$-16711936,G;v$8,G;AG$24,S;Q	G,S;A	S,(F)(P*1);A(V)(F*1),G;A	G,P;AG$16,G;Q	P,G;r$-16711936,G;v$8,G;AG$24,P;Q	G,P;A	P,(F)(X*1);A(Z)(F*1),G;A	G,V;AG$16,G;Q	V,G;r$-16711936,G;v$8,G;AG$24,V;Q	G,V;A	V,(F)(d*1);A(D)(F*1),G;A	G,X;AG$16,G;Q	X,G;r$-16711936,G;v$8,G;AG$24,X;Q	G,X;A	X,(F)(N*1);K	M,$128;T	a5;A$-160,D;A$24399120,G;U	ax;a5:E	16(H),G;A(G)(F*1),G;E	144(J),N;E	20(H),Z;E	148(J),d;A	G,D;AG$16,G;Q	D,G;r$-16711936,G;v$8,G;AG$24,D;Q	G,D;A	D,(F)(N*1);A(Z)(F*1),G;A	G,N;AG$16,G;Q	N,G;r$-16711936,G;v$8,G;AG$24,N;Q	G,N;A	N,(F)(d*1);K	M,$192;T	a6;A$-168,D;A$24399120,G;U	au;a6:E	24(H),G;A(G)(F*1),G;E	152(J),N;E	28(H),Z;E	156(J),d;A	G,D;AG$16,G;Q	D,G;r$-16711936,G;v$8,G;AG$24,D;Q	G,D;A	D,(F)(N*1);A(Z)(F*1),G;A	G,N;AG$16,G;Q	N,G;r$-16711936,G;v$8,G;AG$24,N;Q	G,N;A	N,(F)(d*1);K	M,$256;Y	a7;A	76a,N;A	116a,S;U	aq;a7:A$-192,D;A$24399120,G;U	as;a8:
B	D,m+0(FP)
A	H,J;A	M,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn20155(SB);C 24a,D
B	m+0(FP),F
B	32(F),F;A$12492,D;a9:
A	l0+8(FP),H
E	632(H),J;A	D,(F)(J*1);A	116a,J
A	l1+12(FP),G
E(G)(J*1),M;E	376(H),N;L	M,M;Y	ai;K	H,$-376;Y	ai;A	80a,S;K	S,$128;Y	ab;K	S,$256;T	aa;K	S,$128;U	ab;aa:K	S,$192;T	ai;K	S,$128;ab:T	ac;E	616(H),P;A$10,(F)(P*1);U	ae;ac:K	S,$192;T	ad;E	616(H),P;A$12,(F)(P*1);U	ae;ad:E	616(H),P;A$14,(F)(P*1);ae:A	N,72a;A	M,M;A(M)(F*1),M;A	M,92a;A	N,P;E(G)(J*1),V;E	4(V),V;A	V,V;E	380(H),X;E(G)(J*1),Z;E	8(Z),Z;A	Z,Z;E	384(H),d;E(G)(J*1),D;E	12(D),D;A	D,D;E	388(H),N;AG$16,M;A	92a,H;Q	H,M;r$-16711936,M;v$8,M;AG$24,H;Q	M,H;A	H,(F)(P*1);A(V)(F*1),M;A	M,P;AG$16,M;Q	P,M;r$-16711936,M;v$8,M;AG$24,P;Q	M,P;A	P,(F)(X*1);A(Z)(F*1),M;A	M,V;AG$16,M;Q	V,M;r$-16711936,M;v$8,M;AG$24,V;Q	M,V;A	V,(F)(d*1);A(D)(F*1),M;A	M,X;AG$16,M;Q	X,M;r$-16711936,M;v$8,M;AG$24,X;Q	M,X;A	X,(F)(N*1);K	S,$128;T	af
A	l0+8(FP),J
A$-160,D;A$24399120,G;U	ap;af:A	H,112a;E(G)(J*1),M;E	16(M),M;A	M,M;A(M)(F*1),M;A	M,88a
A	l0+8(FP),N
E	392(N),Z;E(G)(J*1),d;E	20(d),d;A	d,d;E	396(N),D;AG$16,M;A	88a,H;Q	H,M;r$-16711936,M;v$8,M;AG$24,H;Q	M,H;A	H,(F)(Z*1);A(d)(F*1),H;A	H,M;AG$16,H;Q	M,H;r$-16711936,H;v$8,H;AG$24,M;Q	H,M;A	M,(F)(D*1);K	S,$192;T	ag;A	112a,H;A$-168,D;A$24399120,J;U	am;ag:E(G)(J*1),H;E	24(H),H;A	H,H;A(H)(F*1),H;E	400(N),M;E(G)(J*1),J;E	28(J),J;A	J,J;E	404(N),G;A	H,Z;AG$16,H;Q	Z,H;r$-16711936,H;v$8,H;AG$24,Z;Q	H,Z;A	Z,(F)(M*1);A(J)(F*1),H;A	H,J;AG$16,H;Q	J,H;r$-16711936,H;v$8,H;AG$24,J;Q	H,J;A	J,(F)(G*1);K	S,$256;T	ah;A	112a,H;A$-192,D;A$24399120,G;U	ak;ah:A	N,H;A	72a,N;ai:E	640(H),J;A$0,(F)(J*1);E	628(H),J;A	N,(F)(J*1);E	624(H),J;A	76a,G;A	G,(F)(J*1);R$636,H;A$12432,(F)(H*1);A$1,D
A D,r0+24(FP)
c
aj:W	R12B,M;B	·_consts+1368(SB),Z;E(Z)(M*4),M;A	M,M;W(F)(M*1),J;E(N)(D*1),M;E	584(M),M;A	M,M;A	X,Z;v$22,Z;r$1020,Z;B	·_consts+1376(SB),d;R	d,Z;W(F)(Z*1),Z;A	X,d;v$14,d;r$1020,d;B	·_consts+1384(SB),H;R	H,d;W(F)(d*1),d;A	X,H;v$6,H;r$1020,H;B	·_consts+1392(SB),G;R	G,H;W(F)(H*1),H;y$24,Z;Q(F)(M*1),Z;y$16,d;Q	d,Z;y$8,H;Q	H,Z;Q	Z,J;E(N)(D*1),M;E	616(M),M;A	M,M;A	J,(F)(M*1);E(N)(D*1),M;E	588(M),M;A	M,M;A(F)(M*1),M;Q	M,J;E(N)(D*1),M;E	620(M),M;A	M,M;A	J,(F)(M*1);E(N)(D*1),M;E	592(M),M;A	M,M;A(M)(F*1),M;Q	M,J;E(N)(D*1),M;E	624(M),M;A	M,M;A	J,(F)(M*1);A	56a,M;Q	M,J;E(N)(D*1),M;E	628(M),M;A	M,M;A	J,(F)(M*1);R$32,D;A	100a,G;R$4,G;A	S,H;ak:A	G,100a;A	J,56a;A	G,M;A	J,S;v$22,J;r$1020,J;B	·_consts+1368(SB),Z;R	Z,J;W(F)(J*1),J;A	S,Z;v$14,S;r$1020,S;B	·_consts+1376(SB),d;R	d,S;W(F)(S*1),S;A	Z,d;v$6,Z;r$1020,Z;B	·_consts+1384(SB),G;R	Z,G;W(F)(G*1),G;W	R15B,Z;B	·_consts+1392(SB),d;E(d)(Z*4),Z;A	Z,Z;W(F)(Z*1),Z;y$24,S;Q	H,S;y$16,G;Q	G,S;y$8,Z;Q	Z,S;Q	J,S;Q(F)(M*1),S;E(N)(D*1),H;E	600(H),H;A	H,H;A	S,(F)(H*1);Q	S,P;E(N)(D*1),H;E	604(H),H;A	H,H;A	P,(F)(H*1);Q	P,V;E(N)(D*1),H;E	608(H),H;A	H,H;A	V,(F)(H*1);Q	V,X;E(N)(D*1),H;E	612(H),H;A	H,H;A	X,(F)(H*1);L	D,D;T	aj;A	N,H;A	72a,N;U	ai;al:E(D)(N*1),G;E	560(G),G;A	G,G;A(F)(G*1),M;Q	X,M;E(D)(N*1),G;E	584(G),G;A	G,G;A	M,(F)(G*1);A	60a,G;Q	G,M;E(D)(N*1),G;E	588(G),G;A	G,G;A	M,(F)(G*1);R$24,D;A	84a,J;R$4,J;am:A	J,84a;A	M,60a;A	J,G;A	M,S;v$22,M;r$1020,M;B	·_consts+1368(SB),Z;R	Z,M;W(F)(M*1),M;A	S,Z;v$14,S;r$1020,S;B	·_consts+1376(SB),d;R	d,S;W(F)(S*1),S;A	Z,d;v$6,Z;r$1020,Z;B	·_consts+1384(SB),J;R	Z,J;W(F)(J*1),J;W	R15B,Z;B	·_consts+1392(SB),d;E(d)(Z*4),Z;A	Z,Z;W(F)(Z*1),Z;y$24,S;Q	S,H;y$16,J;Q	J,H;y$8,Z;Q	Z,H;Q	M,H;Q(F)(G*1),H;E(N)(D*1),J;E	568(J),J;A	J,J;A	H,(F)(J*1);Q	H,P;E(N)(D*1),J;E	572(J),J;A	J,J;A	P,(F)(J*1);Q	P,V;E(N)(D*1),J;E	576(J),J;A	J,J;A	V,(F)(J*1);Q	V,X;E(N)(D*1),J;E	580(J),J;A	J,J;A	X,(F)(J*1);L	D,D;T	al;an:A	N,H;A	72a,N;U	ai;ao:R$16,D;R$4,G;ap:A	G,M;E(J)(D*1),N;E	548(N),N;A	N,N;A(N)(F*1),N;A	N,S;v$14,N;r$1020,N;B	·_consts+1376(SB),P;R	P,N;W(F)(N*1),N;A	S,P;v$6,S;r$1020,S;B	·_consts+1384(SB),V;R	V,S;W(F)(S*1),S;W	R10B,V;B	·_consts+1392(SB),X;E(X)(V*4),V;A	V,V;W(F)(V*1),V;A	P,X;v$22,P;r$1020,P;B	·_consts+1368(SB),Z;R	Z,P;W(F)(P*1),P;y$24,N;Q	N,H;y$16,S;Q	S,H;y$8,V;Q	V,H;Q	P,H;Q(F)(M*1),H;E(J)(D*1),M;E	552(M),M;A	M,M;A	H,(F)(M*1);E(J)(D*1),M;E	540(M),M;A	M,M;A(M)(F*1),M;Q	H,M;E(J)(D*1),N;E	556(N),N;A	N,N;A	M,(F)(N*1);E(J)(D*1),N;E	544(N),N;A	N,N;A(N)(F*1),N;Q	M,N;E(D)(J*1),M;E	560(M),M;A	M,M;A	N,(F)(M*1);E(J)(D*1),M;E	564(M),M;A	M,M;Q	N,X;A	X,(F)(M*1);K	D,$-16;T	ao;A	J,N;U	an;aq:A$12432,D;U	a9;ar:W	R12B,Z;B	·_consts+1368(SB),d;E(d)(Z*4),Z;A	Z,Z;W(F)(Z*1),N;E(J)(D*1),Z;E	336(Z),Z;A	Z,Z;A	X,d;v$22,d;r$1020,d;B	·_consts+1376(SB),H;R	H,d;W(F)(d*1),d;A	X,H;v$14,H;r$1020,H;B	·_consts+1384(SB),G;R	G,H;W(F)(H*1),H;A	X,G;v$6,G;r$1020,G;B	·_consts+1392(SB),S;R	S,G;W(F)(G*1),G;y$24,d;Q(F)(Z*1),d;y$16,H;Q	H,d;y$8,G;Q	G,d;Q	d,N;E(J)(D*1),Z;E	368(Z),Z;A	Z,Z;A	N,(F)(Z*1);E(J)(D*1),Z;E	340(Z),Z;A	Z,Z;A(Z)(F*1),Z;Q	Z,N;E(J)(D*1),Z;E	372(Z),Z;A	Z,Z;A	N,(F)(Z*1);E(J)(D*1),Z;E	344(Z),Z;A	Z,Z;A(Z)(F*1),Z;Q	Z,N;E(J)(D*1),Z;E	376(Z),Z;A	Z,Z;A	N,(F)(Z*1);A	64a,Z;Q	Z,N;E(J)(D*1),Z;E	380(Z),Z;A	Z,Z;A	N,(F)(Z*1);R$32,D;A	96a,G;R$4,G
A	l1+12(FP),H
A	M,S;A	80a,M;as:A	G,96a;A	N,64a;A	G,Z;A	N,d;v$22,N;r$1020,N;B	·_consts+1368(SB),M;R	N,M;W(F)(M*1),M;A	d,N;v$14,d;r$1020,d;B	·_consts+1376(SB),H;R	d,H;W(F)(H*1),H;A	N,d;v$6,N;r$1020,N;B	·_consts+1384(SB),G;R	N,G;W(F)(G*1),G;W	R15B,N;B	·_consts+1392(SB),d;E(d)(N*4),N;A	N,N;W(F)(N*1),N;y$24,H;Q	S,H;y$16,G;Q	G,H;y$8,N;Q	N,H;Q	H,M;Q(F)(Z*1),M;E(J)(D*1),H;E	352(H),H;A	H,H;A	M,(F)(H*1);Q	M,P;E(J)(D*1),H;E	356(H),H;A	H,H;A	P,(F)(H*1);Q	P,V;E(J)(D*1),H;E	360(H),H;A	H,H;A	V,(F)(H*1);Q	V,X;E(J)(D*1),H;E	364(H),H;A	H,H;A	X,(F)(H*1);L	D,D;T	ar
A	l1+12(FP),H
A	80a,M;A	76a,N;A	116a,S;U	aq;at:E(J)(D*1),Z;E	312(Z),Z;A	Z,Z;A(Z)(F*1),N;Q	X,N;E(J)(D*1),Z;E	336(Z),Z;A	Z,Z;A	N,(F)(Z*1);A	68a,Z;Q	Z,N;E(J)(D*1),Z;E	340(Z),Z;A	Z,Z;A	N,(F)(Z*1);R$24,D;A	104a,G;R$4,G
A	l1+12(FP),H
A	M,S;A	80a,M;au:A	G,104a;A	N,68a;A	G,Z;A	N,d;v$22,N;r$1020,N;B	·_consts+1368(SB),M;R	N,M;W(F)(M*1),M;A	d,N;v$14,d;r$1020,d;B	·_consts+1376(SB),H;R	d,H;W(F)(H*1),H;A	N,d;v$6,N;r$1020,N;B	·_consts+1384(SB),G;R	N,G;W(F)(G*1),G;W	R15B,N;B	·_consts+1392(SB),d;E(d)(N*4),N;A	N,N;W(F)(N*1),N;y$24,H;Q	S,H;y$16,G;Q	G,H;y$8,N;Q	N,H;Q	H,M;Q(F)(Z*1),M;E(J)(D*1),H;E	320(H),H;A	H,H;A	M,(F)(H*1);Q	M,P;E(J)(D*1),H;E	324(H),H;A	H,H;A	P,(F)(H*1);Q	P,V;E(J)(D*1),H;E	328(H),H;A	H,H;A	V,(F)(H*1);Q	V,X;E(J)(D*1),H;E	332(H),H;A	H,H;A	X,(F)(H*1);L	D,D;T	at;av:
A	l1+12(FP),H
A	80a,M;A	76a,N;A	116a,S;U	aq;aw:R$16,D;R$4,G;A	M,S;A	80a,M;ax:A	G,N;E(J)(D*1),P;E	300(P),P;A	P,P;A(P)(F*1),P;A	P,V;v$14,P;r$1020,P;B	·_consts+1376(SB),X;R	X,P;W(F)(P*1),P;A	V,X;v$6,V;r$1020,V;B	·_consts+1384(SB),Z;R	Z,V;W(F)(V*1),V;W	R12B,Z;B	·_consts+1392(SB),d;E(d)(Z*4),Z;A	Z,Z;W(F)(Z*1),Z;A	X,d;v$22,X;r$1020,X;B	·_consts+1368(SB),M;R	X,M;W(F)(M*1),M;y$24,P;Q	S,P;y$16,V;Q	V,P;y$8,Z;Q	Z,P;Q	P,M;Q(F)(N*1),M;E(J)(D*1),N;E	304(N),N;A	N,N;A	M,(F)(N*1);E(J)(D*1),N;E	292(N),N;A	N,N;A(N)(F*1),N;Q	M,N;E(J)(D*1),S;E	308(S),S;A	S,S;A	N,(F)(S*1);E(J)(D*1),S;E	296(S),S;A	S,S;A(S)(F*1),S;Q	N,S;E(J)(D*1),N;E	312(N),N;A	N,N;A	S,(F)(N*1);E(J)(D*1),N;E	316(N),N;A	N,N;Q	S,d;A	d,(F)(N*1);K	D,$-16;T	aw;U	av

TEXT ·Fn20405(SB),$64-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
A	80(D),P;A	96(D),V;A	P,X;k	V,P;K	P,$65536;AD	a0;O Hp0(SB);U	a9;a0:B	32(D),P;E-32(X),V;A	V,80(D);E	696(J),V;A(P)(V*1),V;K	V,$3;Y	a4;L	S,S;T	a1;A	M,H;A$0,(P)(H*1);A$1,H;U	a6;a1:
B	D,m+0(FP)
E	112(J),V;A(P)(V*1),V;K	S,G;Ad	a2;R$12,V;j	V,P;C(P),P;B	64(D),V;g	V,P;w	a8;B	56(D),V;s$4,P;B(V)(P*1),X;B	8(V)(P*1),F;B	Ty6(SB),P;g	X,P;T	a7;B(F),P;A	N,G;A	S,N;n$-24;O	P;n$24
B	m+0(FP),S
K	40(S),$0;T	a3;L	D,D;Al	CL;W	CL,H;U	a5;a2:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$9134896,J;A$295,H;A$8667158,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$57,J;A$106,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;B	F,D;Q	H,H;U	a6;a3:Q	D,D
A D,r0+32(FP)
c
a4:B	D,S;Q	H,H;a5:B	S,D;a6:R$32,80(D);A	H,D
A D,r0+32(FP)
c
a7:B	X,D;B	P,J;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:U	a9

TEXT ·Fn20406(SB),$64-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),S;A	96(D),P;A	S,V;k	P,S;K	S,$65536;AD	a0;O Hp0(SB);U	a9;a0:
B	D,m+0(FP)
B	32(D),S;E-32(V),P;A	P,80(D);E	112(J),P;E	80(J),V;W(S)(V*1),V;A(S)(P*1),P;AN$1,V;AH	a1;E	684(J),V;A(S)(V*1),V;L	V,V;Y	a3;a1:R$12,P;j	P,S;C(S),S;B	64(D),P;g	P,S;w	a8;B	56(D),P;s$4,S;B(P)(S*1),V;B	8(P)(S*1),F;B	Ty6(SB),S;g	V,S;T	a7
A	J,l0+8(FP)
A	M,l2+16(FP)
B(F),S;Q	G,G;A	G,N;n$-24;O	S;n$24
B	m+0(FP),S
K	40(S),$0;T	a4;L	D,D;AW	a2;B	32(S),H
A	l0+8(FP),F
R$696,F;A$3,(H)(F*1)
A	l2+16(FP),F
A	F,F;A$0,(H)(F*1);L	D,D;a2:BF	CL;W	CL,H;U	a6;a3:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$9134896,J;A$337,H;A$8803310,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$57,J;A$119,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+24(FP)
c
a5:B	F,S;Q	H,H;a6:R$32,80(S);A	H,D
A D,r0+24(FP)
c
a7:B	V,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:U	a9

TEXT ·Fn2078(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,56a;E-32(M),G;A	G,60a;A	G,80(D);E-8(M),G;A	G,68a;B$0,(F)(G*1);E	28(J),G;A(G)(F*1),J;E-16(M),G;E-8(M),N;A	N,(F)(G*1);R$-16,M;A$8805266,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;K	D,$-1;Y	a2;B	32(F),G;A	68a,N;B(N)(G*1),S;AV	S,S;AD	a0;A	60a,M;A	M,N;A	S,(G)(N*1);B	·_consts+104(SB),N;A(N)(G*1),J;B	F,D;A$8758513,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn1920(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;U	a2;a0:
A	l0+8(FP),H
R$16,H;A	H,64a;A(H)(G*1),J;R$-8,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn1922(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F;A	64a,G;A(G)(F*1),G;R$-8,G;A	G,G;A(G)(F*1),J;A	68a,G;B(G)(F*1),H;B D,(f);A J,8a;B H,16a;O ·gcasmFwdFn1924(SB)
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:
c
a2:A	56a,D;A	D,80(F)
c

TEXT ·Fn20880(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	8(H),N;A(N)(F*1),N;L	N,N;T	a1;E	12(H),G;A(F)(G*1),G;E	12(J),N;A	G,(F)(N*1);E	8(J),G;A(F)(G*1),G;L	G,G;T	a0;E	16(J),H;A$0,(F)(H*1);Q	D,D;U	a5;a0:B	D,F;U	a2;a1:
A	H,l1+12(FP)
A	N,J;A$112,H;A$9129270,M;A$506,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn18843(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;B	32(F),G
A	l0+8(FP),N
E	8(N),S;A	D,(G)(S*1);L	D,D;Y	a7
A	l1+12(FP),S
R$12,S;A(G)(S*1),S;E	12(N),P;A	S,(G)(P*1);a2:B	F,D;A$216,J;A$9129270,H;A$517,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:B	32(F),H
A	l0+8(FP),F
E	16(F),J;A	D,(H)(J*1);L	D,D;Y	a6;A	F,J;A$216,D;B	H,F;a5:E	20(J),H;A	D,(F)(H*1);A$1,D
A D,r0+16(FP)
c
a6:Q	D,D
A D,r0+16(FP)
c
a7:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn2125(SB),$64-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(F)(G*1),G;L	G,G;T	a1;E	16(J),G;A(G)(F*1),G;R$-8,G;A	G,G;A(F)(G*1),G;A(G)(F*1),G;E	12(G),N;A(N)(F*1),N;E-1(N),S;K	N,S;w	a3;E	8(G),P;A(P)(F*1),P;K	P,N;Y	a0;E	20(G),N;A(N)(F*1),N;K	N,S;Ad	a0;K	N,P;AO	a3;A	G,G;A(G)(F*1),G;A	N,V;y$5,V;R	G,V;U	a8;a0:A	G,G;y$5,S;R(F)(G*1),S;U	a4;a1:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
c
a2:
c
a3:Q	S,S;a4:L	S,S;T	a5
A	H,l1+12(FP)
A	S,52a;B	·_consts+112(SB),G;A(G)(F*1),J;A$8891695,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn1920(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),F;A	52a,D;L	D,D
A	l1+12(FP),H
A	D,S;a5:Y	a6;A	S,D;A(F)(D*1),D;E	4(S),J;A(F)(J*1),J;E	8(S),G;A(F)(G*1),G;E	8(H),M;A	G,(F)(M*1);E	4(H),M;A	J,(F)(M*1);A	H,H;A	D,(F)(H*1);L$65280,G;Y	a6;A	D,D;q(F)(D*1);a6:
c
a7:A	X,P;a8:E	8(V),X;A	X,X;W(F)(X*1),X;L	X,X;Y	a9;K	N,S;Y	aa;q	N;a9:R$32,V;A	P,X;y$5,P;R	G,P;K	V,P;AH	a7;U	a3;aa:A	V,S;U	a4

TEXT ·Fn21368(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;A	80(D),N;A	N,60a;E-16(N),S;A	S,80(D);E	4(J),P;E	144(J),V;A(V)(F*1),J;A(P)(F*1),P;A	P,64a;L	J,J;Y	a2;L	H,H;Y	a0
A	H,l1+12(FP)
E	52(P),N;A(N)(F*1),H;A$9123696,M;A$282,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn18843(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),H
A	l1+12(FP),J
A	J,J;A	D,(H)(J*1);L	D,D;Y	a1;B	F,D;A	60a,N;A	64a,P;B	H,F;a0:E	52(P),H;A(F)(H*1),H;U	a3;a1:B	F,D;A	60a,N;Q	H,H;U	a3;a2:A	S,68a;B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A$9123696,J;A$277,H;A$8413130,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F;A	64a,N;A	N,N;A(N)(F*1),N;A	68a,G;A	G,S;A	N,(F)(S*1);A$57,J;A$220,H;A$8954404,M;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;B	F,D;A	60a,N;Q	H,H;a3:A	N,80(D);A	H,D
A D,r0+24(FP)
c
a4:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn21401(SB),$72-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
AC	AL,(D);L	G,G;T	a8;L$3,N;T	a0;Q	D,D;U	a7;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
B D,(f);O ·gcasmFwdFn18566(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a9;L	D,D;T	a1;Q	F,F;U	a6;a1:A	D,60a;A	D,J;B	H,D
A	l2+16(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18582(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a9;L	D,D;T	a2;A	60a,D;B	F,H;Q	F,F;U	a6;a2:B	32(F),G
A	l0+8(FP),M
A	M,M;A(G)(M*1),J;B	F,D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a9;L	D,D;T	a3;A	60a,D;B	F,H;Q	F,F;U	a6;a3:A	D,56a
A	l4+24(FP),G
AN$0,G;AH	a4;A	D,J;A	60a,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn21050(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a9;U	a5;a4:A	D,J;A	60a,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn21048(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a9;a5:A	D,48a;B	F,D;A	56a,J;B D,(f);A J,8a;O ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a9;A	60a,D
B	m+0(FP),H
A	48a,F;a6:A	F,52a;A	D,J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18570(SB)
B	m+0(FP),H
K	40(H),$0;T	a9;A	52a,D;a7:
A D,r0+40(FP)
c
a8:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a9;A$9123217,J;A$230,H;A$8982970,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a9;A$57,J;A$524550,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	aa;a9:Q	D,D
A D,r0+40(FP)
c
aa:Q	D,D
A D,r0+40(FP)
c

TEXT ·Fn21404(SB),$72-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
AC	AL,(D);L	G,G;T	a8;L$3,N;T	a0;Q	D,D;U	a7;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
B D,(f);O ·gcasmFwdFn18566(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a9;L	D,D;T	a1;Q	F,F;U	a6;a1:A	D,60a;A	D,J;B	H,D
A	l2+16(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18490(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a9;L	D,D;T	a2;A	60a,D;B	F,H;Q	F,F;U	a6;a2:B	32(F),G
A	l0+8(FP),M
A	M,M;A(G)(M*1),J;B	F,D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn20062(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a9;L	D,D;T	a3;A	60a,D;B	F,H;Q	F,F;U	a6;a3:A	D,56a
A	l4+24(FP),G
AN$0,G;AH	a4;A	D,J;A	60a,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn21050(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a9;U	a5;a4:A	D,J;A	60a,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn21048(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a9;a5:A	D,48a;B	F,D;A	56a,J;B D,(f);A J,8a;O ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a9;A	60a,D
B	m+0(FP),H
A	48a,F;a6:A	F,52a;A	D,J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn18570(SB)
B	m+0(FP),H
K	40(H),$0;T	a9;A	52a,D;a7:
A D,r0+40(FP)
c
a8:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a9;A$9123217,J;A$234,H;A$8982952,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a9;A$57,J;A$524550,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	aa;a9:Q	D,D
A D,r0+40(FP)
c
aa:Q	D,D
A D,r0+40(FP)
c

TEXT ·Fn21476(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	H,H;T	a0;Q	D,D;U	a7;a0:L	J,J;T	a1;Q	D,D;U	a7;a1:
B	D,m+0(FP)
B	32(D),F;E	4(J),G;A(G)(F*1),G;K	H,$-8;Y	a9;K	G,$-8;Y	a9
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,52a;E	8(H),M;R$8,G;E	12(H),N;A	N,60a;A	M,M;A(M)(F*1),J;A	G,G;A(G)(F*1),H;A(F)(N*1),F;A	F,56a;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17326(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a2;Q	M,M;U	a5;a2:
A	l1+12(FP),M
R$16,M;A(M)(G*1),J;A	52a,M;R$16,M;A(M)(G*1),H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17326(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a3;Q	M,M;U	a5;a3:A	56a,M;L	M,M;T	a4;A$1,M;U	a5;a4:A	60a,M;A(G)(M*1),J;A	52a,M;R$12,M;A(M)(G*1),H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17326(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;AZ	DIB;W	DIB,M;a5:L	M,M;Y	a8
A	l1+12(FP),H
E	84(H),M;A(G)(M*1),N;E	1(N),S;A	S,(G)(M*1);L	N,N;AS	a6;Q	D,D;U	a7;a6:
A	l0+8(FP),H
R$8,H;A	H,60a;A(G)(H*1),J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn18147(SB)
B	m+0(FP),H
K	40(H),$0;T	aa;B	32(H),H;A	60a,F
A	l1+12(FP),J
A	J,(H)(F*1);A$1,D;a7:
A D,r0+16(FP)
c
a8:B	F,D;a9:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	aa;A$9129468,J;A$168,H;A$8569737,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	aa;A$57,J;A$203,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	ab;aa:Q	D,D
A D,r0+16(FP)
c
ab:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn21546(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	F,60a;E-32(F),G;B	32(D),N;A	G,80(D);L	J,J;T	a0;Q	G,G;U	a1;a0:E	4(J),G;A(N)(G*1),G;a1:
B	D,m+0(FP)
A	G,64a;A$68,J;A$9130851,H;A$110,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a6;L	D,D;T	a2;Q	D,D;U	a8;a2:A	D,68a;B	32(F),N;A	D,S
A	l0+8(FP),P
A	P,(N)(S*1)
A	l1+12(FP),J
L	J,J;T	a3;Q	H,H;U	a4;a3:B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	32(H),N;B	H,F
A	l1+12(FP),J
A	D,H;A	68a,D;a4:A	60a,S;E-20(S),P;E-4(S),V;A$-1,(N)(V*1);E-8(S),V;A	H,(N)(V*1);E-12(S),V;A	J,(N)(V*1);R$-16,S;A$4,(N)(S*1);A	P,S;A$8464842,(N)(S*1);E	8(D),J;B	F,D;A	P,H;Q	M,M;A	64a,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn20070(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a6;L	D,D;Y	a5;B	32(F),H;A	68a,D;E	64(D),J;A$1,(H)(J*1);U	a8;a5:B	F,D;A	68a,J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn21534(SB)
B	m+0(FP),D
K	40(D),$0;T	a6;A	68a,J;A$9130851,H;A$123,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
K	40(F),$0;Y	a7;a6:Q	D,D
A D,r0+16(FP)
c
a7:Q	D,D;a8:A	60a,H;A	H,80(F)
A D,r0+16(FP)
c

TEXT ·Fn21640(SB),$88-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,F;B	F,72a;E	4(J),G;A	G,68a;A(G)(H*1),J;A(F)(H*1),H;A	H,52a;B D,(f);A J,8a;O ·gcasmFwdFn18459(SB)
B	m+0(FP),D
K	40(D),$0;T	a0
A	l0+8(FP),J
R$8,J;B D,(f);A J,8a;O ·gcasmFwdFn20067(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),F
A	l0+8(FP),N
E	16(N),S;A(S)(F*1),J;R$20,N;A	N,64a;A(N)(F*1),H;A$9130650,M;A$374,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),F
A	l0+8(FP),N
E	24(N),S;A(S)(F*1),J;R$28,N;A	N,60a;A(N)(F*1),H;A$9130650,M;A$375,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),F
A	l0+8(FP),N
E	32(N),S;A(S)(F*1),J;R$36,N;A	N,56a;A(N)(F*1),H;A$9130650,M;A$376,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn18831(SB)
B	m+0(FP),F
K	40(F),$0;Y	a1;a0:
c
a1:B	32(F),D
A	l0+8(FP),H
E	44(H),F;A$0,(D)(F*1);A	56a,F;B$0,(D)(F*1);A	60a,F;B$0,(D)(F*1);A	64a,F;B$0,(D)(F*1);R$12,H;B$0,(D)(H*1);A	68a,H;B$0,(D)(H*1);B	72a,H;A	52a,F;A	F,(D)(H*1)
c

TEXT ·Fn21694(SB),$80-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
E	8(J),H;j	32(D),H;A(H),J;B D,(f);A J,8a;O ·gcasmFwdFn17770(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;K	40(H),$0;T	a3;B	F,64a;R$7,D;A$8,J;A D,(f);A J,4a;O Hp219(SB);C 8a,D
A	l4+24(FP),H
K	D,H;AZ	DL;W	DL,F
A	l3+20(FP),G
K	D,G;SETLS	SIB;W	SIB,G;L	F,G;T	a0
B	m+0(FP),D
B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$9126502,J;A$523,H;A$8775071,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A$57,J;A$142,H;A$9017709,M;Q	G,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;Q	D,D
A D,r0+32(FP)
c
a0:
A	l1+12(FP),H
R$44,H;B	64a,F;A(H)(F*1),J
B	m+0(FP),D
B D,(f);A J,8a;O ·gcasmFwdFn17281(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;L	D,D;T	a1;Q	H,H;U	a5;a1:A	D,60a
A	l1+12(FP),J
A	D,F;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17736(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a3;A	D,56a;B	F,D;A	60a,J;B D,(f);A J,8a;O ·gcasmFwdFn17285(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;A	56a,F;L	F,F;T	a2;Q	H,H;U	a5;a2:B	32(D),F
A	l1+12(FP),N
R$12,N;A(N)(F*1),M
A	l2+16(FP),J
A	l4+24(FP),H
A	l0+8(FP),G
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17753(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+32(FP)
c
a4:L	D,D;BF	CL;W	CL,H;a5:A	H,D
A D,r0+32(FP)
c

TEXT ·Fn21808(SB),$64-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
AC	AL,(D);AN$2,H;AH	a0;Q	N,N;U	a7;a0:L	J,J;T	a1;Q	N,N;U	a7;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	M,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17719(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	32(F),G
A	l0+8(FP),J
E	8(J),N;A(G)(N*1),N;L	N,N;T	a2;Q	N,N;U	a7;a2:R$16,N;A(G)(N*1),G;K	G,$1172;AZ	SIB;W	SIB,G
A	l3+20(FP),N
K	N,G;Y	a3;Q	N,N;U	a7;a3:L	D,D;Al	SIB;W	SIB,G
A	l1+12(FP),M
L$3,M;AZ	R8B;W	R8B,N;r	N,G;L$3,M;Y	a4;L	D,D;Y	a4;A	M,G;r$1,G;B	F,D
A	l2+16(FP),H
A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17718(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;Al	DIB;W	DIB,G
A	l0+8(FP),J
A	l1+12(FP),M
a4:AN$7,M;BD	R8B;W	R8B,N;r	G,N;AN$7,M;AO	a7;L	G,G;Y	a7;B	F,D
A	l2+16(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn17720(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:Q	D,D
A D,r0+24(FP)
c
a6:L	D,D;Al	CL;W	CL,N;a7:A	N,D
A D,r0+24(FP)
c

TEXT ·Fn2188(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a3;E	16(J),G;A(G)(F*1),G;R$-80,G;A	G,G;A(G)(F*1),G;E	8(G),N;A(N)(F*1),N;L	N,N;Y	a0;A	G,D;A(D)(F*1),D;U	a1;a0:
A	H,l1+12(FP)
B	·_consts+112(SB),G;A(G)(F*1),J;A$8891695,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn1920(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),F
A	l1+12(FP),H
Q	D,D;a1:L	D,D;Y	a2;A	D,J;A(F)(J*1),J;E	4(D),G;A(F)(G*1),G;R$8,D;A(F)(D*1),D;E	8(H),M;A	D,(F)(M*1);E	4(H),M;A	G,(F)(M*1);A	H,H;A	J,(F)(H*1);L$65280,D;Y	a2;A	J,D;q(F)(D*1);a2:
c
a3:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:
c
a5:
c

TEXT ·Fn22077(SB),$88-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;A	80(D),M;A	M,60a;E-64(M),G;A	G,80(D);E-16(M),G;B$0,(F)(G*1);E-24(M),G;B$0,(F)(G*1);E-32(M),G;A	G,76a;B$0,(F)(G*1);E-40(M),G;A	G,72a;B$0,(F)(G*1);E-48(M),G;B$0,(F)(G*1);E-52(M),G;A	G,68a;A$0,(F)(G*1);E	4(J),G;A	G,64a;A(G)(F*1),J;R$-52,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18039(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;L	D,D;T	a0;Q	D,D;U	a4;a0:B	32(F),G;A	68a,M;A$16,(G)(M*1);A	76a,M;A$-1,(G)(M*1);A	60a,H;E-48(H),M;E-36(H),N;A$16,(G)(N*1);A	72a,N
A	l1+12(FP),S
A	S,(G)(N*1);E-44(H),N;A$5,(G)(N*1);A	M,N;A$8862253,(G)(N*1);A	64a,N;A(N)(G*1),J;B	F,D;A	M,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn18046(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:Q	D,D
A D,r0+24(FP)
c
a2:L	D,D;T	a3;Q	D,D;U	a4;a3:B	32(F),H;A	68a,J;A(J)(H*1),J
A	l2+16(FP),G
A	G,G;A	J,(H)(G*1);A$1,D;a4:A	60a,H;A	H,80(F)
A D,r0+24(FP)
c

TEXT ·Fn22242(SB),$56-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;E-80(F),G;B	32(D),N;A	G,80(D);L	J,J;T	a0;Q	H,H;U	a6;a0:E	16(J),G;W(G)(N*1),S;AN$0,S;AO	a1;Q	H,H;U	a6;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,40a;A	G,44a;E-48(F),G;E-32(F),S;A$-1,(N)(S*1);E-36(F),S;A	M,(N)(S*1);E-40(F),M;A	H,(N)(M*1);E-44(F),M;A$5,(N)(M*1);A	G,M;A$8909969,(N)(M*1);E-68(F),M;E-52(F),S;A$0,(N)(S*1);E-60(F),P;B$0,(N)(P*1);A	M,M;B$0,(N)(M*1);A(N)(S*1),M;E-12(F),S;A	M,(N)(S*1);B(P)(N*1),M;E-20(F),S;B	M,(N)(S*1);E-68(F),M;B(M)(N*1),M;R$-28,F;B	M,(N)(F*1);A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22235(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a3;L	D,D;T	a2;B	32(F),H;Q	D,D;U	a5;a2:B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn22236(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a4;a3:Q	D,D
A D,r0+24(FP)
c
a4:B	32(H),F;B	F,J;B	H,F;B	J,H;a5:A	44a,J;W(H)(J*1),G;AY$2,G;AB	SIB,(H)(J*1);A	D,H;B	F,D;A	40a,F;a6:A	F,80(D);A	H,D
A D,r0+24(FP)
c

TEXT ·Fn22303(SB),$96-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;A	80(D),H;E-80(H),G;A	G,80(D);E-68(H),G;A$0,(F)(G*1);L	J,J;T	a0;Q	F,F;U	a6;a0:E	336(J),N;A(N)(F*1),F;L	F,F;T	a1;Q	F,F;U	a6;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,76a;A	G,84a;E-64(H),G;A	G,80a;E-68(H),M;A	F,J;A	G,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17994(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;L	D,D;T	a2;B	F,D;A	76a,H;Q	F,F;U	a6;a2:B	32(F),S
A	l0+8(FP),P
E	348(P),V;E	344(P),X;E	340(P),Z;A(Z)(S*1),Z;A	84a,d;A(d)(S*1),H;A(V)(S*1),G;A(X)(S*1),M;K	H,Z;A$0,V;u	Z,V;L	V,V;Y	a3;B	F,D;A	76a,H;Q	F,F;U	a6;a3:R$8,P;A(P)(S*1),N;B	F,D;A	80a,J;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn17808(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:A	76a,H;A	D,J;B	F,D;A	J,F;a6:A	H,80(D);A	F,D
A D,r0+16(FP)
c

TEXT ·Fn22368(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);A$532,J;A$9129973,H;A$794,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;T	a0;Q	F,F;U	a6;a0:A	D,60a;B	32(F),G;B	G,64a;A	D,J
A	l0+8(FP),H
A$532,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	60a,F;E	4(F),G;B	64a,N;A$0,(N)(G*1)
A	l0+8(FP),S
R$4,S;A(S)(N*1),P;L	P,P;Y	a4;E	80(P),H;A(H)(N*1),J;E	1(J),M;A	M,(N)(H*1);L	J,J;AW	a1;A(S)(N*1),H;U	a5;a1:
B	m+0(FP),D
B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$9129973,J;A$802,H;A$8425279,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A$57,J;A$786691,H;Q	M,M;A	M,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;Q	J,J;B D,(f);A J,8a;O ·gcasmFwdFn18343(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	60a,J;A$9129973,H;A$783,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:Q	D,D
A D,r0+16(FP)
c
a3:Q	D,D
A D,r0+16(FP)
c
a4:Q	H,H;a5:A	H,(N)(G*1);a6:A	F,D
A D,r0+16(FP)
c

TEXT ·Fn22371(SB),$56-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;L	H,H;Y	a0;A	H,N;W(N)(F*1),N;L	N,N;T	a6;a0:
A	G,l3+20(FP)
L	M,M;T	a1;E	4(J),N;A(N)(F*1),F;L	F,F;T	a4;a1:
A	J,l0+8(FP)
A	M,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22363(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;T	a2;Q	D,D;U	a5;a2:B	32(F),G
A	l0+8(FP),J
E	4(J),M;A(G)(M*1),M;R$76,M;A(M)(G*1),M;K	M,$2;Y	a3;Q	D,D;U	a5;a3:E	268(J),M;A$1,(G)(M*1);E	272(J),M;W(M)(G*1),N;r$224,N;AB	R8B,(G)(M*1);B	F,D
A	l3+20(FP),G
a4:A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22364(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;a5:
A D,r0+24(FP)
c
a6:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a7;A$9129973,J;A$716,H;A$8498611,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a7;A$57,J;A$122,H;A$8563597,M;Q	G,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a8;a7:Q	D,D
A D,r0+24(FP)
c
a8:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn22389(SB),$56-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;L	H,H;Y	a0;A	H,N;W(N)(F*1),N;L	N,N;T	a6;a0:
A	G,l3+20(FP)
L	M,M;T	a1;E	4(J),N;A(N)(F*1),F;L	F,F;T	a4;a1:
A	J,l0+8(FP)
A	M,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22363(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;T	a2;Q	D,D;U	a5;a2:B	32(F),G
A	l0+8(FP),J
E	4(J),M;A(G)(M*1),M;R$76,M;A(M)(G*1),M;K	M,$3;Y	a3;Q	D,D;U	a5;a3:E	268(J),M;A$4,(G)(M*1);E	272(J),M;W(M)(G*1),N;r$228,N;AB	R8B,(G)(M*1);B	F,D
A	l3+20(FP),G
a4:A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22364(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;a5:
A D,r0+24(FP)
c
a6:B D,(f);O ·gcasmFwdFn17928(SB)
B	m+0(FP),D
K	40(D),$0;T	a7;A$9129973,J;A$750,H;A$8498642,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn17929(SB)
B	m+0(FP),D
K	40(D),$0;T	a7;A$57,J;A$122,H;A$8563597,M;Q	G,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17930(SB)
B	m+0(FP),F
K	40(F),$0;Y	a8;a7:Q	D,D
A D,r0+24(FP)
c
a8:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn22451(SB),$56-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;E-80(F),G;B	32(D),N;A	G,80(D);L	J,J;T	a0;Q	H,H;U	a6;a0:E	16(J),G;W(G)(N*1),S;AN$0,S;AO	a1;Q	H,H;U	a6;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,40a;A	G,44a;E-48(F),G;E-32(F),S;A$-1,(N)(S*1);E-36(F),S;A	M,(N)(S*1);E-40(F),M;A	H,(N)(M*1);E-44(F),M;A$5,(N)(M*1);A	G,M;A$8909969,(N)(M*1);E-68(F),M;E-52(F),S;A$0,(N)(S*1);E-60(F),P;B$0,(N)(P*1);A	M,M;B$0,(N)(M*1);A(N)(S*1),M;E-12(F),S;A	M,(N)(S*1);B(P)(N*1),M;E-20(F),S;B	M,(N)(S*1);E-68(F),M;B(M)(N*1),M;R$-28,F;B	M,(N)(F*1);A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22441(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a3;L	D,D;T	a2;B	32(F),H;Q	D,D;U	a5;a2:B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn22442(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a4;a3:Q	D,D
A D,r0+24(FP)
c
a4:B	32(H),F;B	F,J;B	H,F;B	J,H;a5:A	44a,J;W(H)(J*1),G;AY$2,G;AB	SIB,(H)(J*1);A	D,H;B	F,D;A	40a,F;a6:A	F,80(D);A	H,D
A D,r0+24(FP)
c

TEXT ·Fn22836(SB),$48-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),S;A	96(D),P;A	S,V;k	P,S;K	S,$65536;AD	a0;O Hp0(SB);U	ab;a0:B	32(D),S;E-32(V),P;A	P,80(D);E	68(J),P;A(P)(S*1),P;K	G,P;AH	a2
B	D,m+0(FP)
E	52(J),V;A(V)(S*1),V;L	V,V;Y	a1;E	116(J),P;E	80(J),X;B	64(D),Z;C	V,V;A(P)(S*1),P;W(S)(X*1),N;g	Z,V;w	aa;B	56(D),S;s$4,V;B(V)(S*1),X;B	8(V)(S*1),F;B	Ty11(SB),J;g	X,J;T	a9;B(F),S;v$1,N;r$1,N;A	M,J;A	G,M;A	P,G;O	S
B	m+0(FP),S
K	40(S),$0;Y	a3;U	a6;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	P,32a;Q	F,F;U	a5;a2:B	D,S;a3:R$32,80(S);A$1,D
A D,r0+24(FP)
c
a4:B	32(D),S
A	l1+12(FP),H
A	l0+8(FP),J
A	P,G
A	l2+16(FP),M
A	32a,P;A	N,F;a5:E	116(J),N;E	48(J),V;j	S,V;C(V),V;B	64(D),X;A(S)(N*1),N;g	X,V;w	a8;B	56(D),S;s$4,V;B(V)(S*1),X;B	8(V)(S*1),S;B	Ty2(SB),V;g	X,V;T	a7;A	F,36a;B(S),G;E(F)(M*1),J;R	F,H;A	N,M;B	S,F;O	G
B	m+0(FP),D
K	40(D),$0;T	a6;A	32a,G;A	36a,N;R	G,N
A	l3+20(FP),S
A	S,P;k	G,S;K	S,N;AO	a4;U	a2;a6:Q	D,D
A D,r0+24(FP)
c
a7:B	X,D;B	V,J;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	X,D;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);ab:U	ab

TEXT ·Fn22903(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a5
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;A	J,G;E	136(J),M;B(F)(M*1),M;A(F)(G*1),F;A	F,44a;AV	M,M;AW	a0;A	J,H;A	F,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22910(SB)
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
a0:B D,(f);A J,8a;O ·gcasmFwdFn22911(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;B	32(H),F
A	l0+8(FP),G
E	36(G),M;A$0,(F)(M*1);E	151(G),M;AB$1,(F)(M*1);E	40(G),M;B$0,(F)(M*1);E	148(G),M;AI$-254,(F)(M*1);E	28(G),M;B$-4294967295,N;B	N,(F)(M*1);E	64(G),M;B$0,(F)(M*1);R$48,G;A$0,(F)(G*1);L	D,D;T	a1;A	44a,J;E	87(J),G;W(F)(G*1),F;L	F,F;T	a2;Q	D,D;U	a3;a1:A	44a,J;a2:A	D,F;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22912(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;a3:
A D,r0+16(FP)
c
a4:Q	D,D
A D,r0+16(FP)
c
a5:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn23001(SB),$40-12
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	aa;a0:B	32(D),G;E-32(N),M;A	M,80(D);R$-8,J;A	J,M;B(G)(M*1),N;g	N,$2;AH	a1;AJ-1(N),H;B	H,(G)(M*1);U	a5;a1:
B	D,m+0(FP)
B	·_consts+1400(SB),M;A(G)(M*1),M;L	M,M;Y	a2;B	·_consts+1408(SB),M;j	M,G;C(G),G;B	64(D),M;g	M,G;w	a9;B	56(D),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty9(SB),G;g	N,G;T	a8;A	J,28a;B(F),H;O	H
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),G;B	·_consts+1416(SB),M;k	D,(G)(M*1);B	·_consts+1424(SB),M;z(G)(M*1);B	H,D;A	28a,J;a2:j	·_consts+1432(SB),G;C(G),G;B	64(D),M;g	M,G;w	a7;B	56(D),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty3(SB),G;g	N,G;T	a6;B(F),H;O	H
B	m+0(FP),H
K	40(H),$0;Y	a4;a3:
c
a4:B	H,D;a5:R$32,80(D)
c
a6:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn23019(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a7
B	D,m+0(FP)
B	32(D),F;E	120(J),G;A(G)(F*1),G;L	G,G;Y	a0;E	144(J),M;l(M)(F*1),M;K	H,M;AH	a1;a0:
A	J,l0+8(FP)
A	J,G;A(G)(F*1),J;E	64(J),G;A$25,(F)(G*1);A$25,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22921(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F
A	l0+8(FP),J
A$24564760,G;U	a2;a1:E(H)(H*4),M;E(G)(M*8),G;a2:R$16,G;l(G)(F*1),G;r$63,G;B	·_consts+1440(SB),M;R	M,G;A	J,M;E	36(J),N;A	N,44a;A(N)(F*1),H;W(G)(F*1),G;A	G,40a;A(F)(M*1),J;L	H,H;T	a3;E	87(J),M;W(M)(F*1),M;L	M,M;T	a3;Q	D,D;U	a6;a3:B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn22912(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:B	32(F),F;A	40a,G;A	44a,N;a6:A	D,(F)(N*1);A	G,D
A D,r0+16(FP)
c
a7:A$5,D
A D,r0+16(FP)
c

TEXT ·Fn23183(SB),$40-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	aa;a0:B	32(D),G;E-32(N),M;A	M,80(D);E	12(J),M;A(M)(G*1),M;L	M,M;Y	a1
B	D,m+0(FP)
U	a3;a1:R$32,80(D);Q	D,D
A D,r0+16(FP)
c
a2:B	32(D),N;B	N,G;A	24a,M;a3:A	M,N;A(N)(G*1),N;A	N,24a;B	·_consts+1400(SB),S;A(G)(S*1),S;L	S,S;Y	a4;B	·_consts+1408(SB),S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a9;B	56(D),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),F;B	Ty9(SB),J;g	P,J;T	a8;A	M,28a;B(F),H;A	M,J;O	H
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),G;B	·_consts+1416(SB),M;k	D,(G)(M*1);B	·_consts+1424(SB),M;z(G)(M*1);B	H,D;A	28a,M;A	24a,N;a4:j	·_consts+1432(SB),G;C(G),G;B	64(D),S;g	S,G;w	a7;B	56(D),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),F;B	Ty3(SB),J;g	P,J;T	a6;B(F),H;A	M,J;O	H
B	m+0(FP),D
K	40(D),$0;T	a5;A	24a,G;L	G,G;T	a2;U	a1;a5:Q	D,D
A D,r0+16(FP)
c
a6:B	P,D;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	P,D;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn23315(SB),$88-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	96(D),G;A	F,M;k	G,F;K	F,$65536;Af	ae;B	32(D),F;E-32(M),G;A	G,80(D);A	J,G;A(G)(F*1),N;L	N,N;Y	ac;K	H,$2;Af	ab;A	96(D),N;A	M,S;k	N,M;R$-32,M;K	M,$65536;Af	aa
B	D,m+0(FP)
A	J,l0+8(FP)
B	G,72a;E-64(S),M;A	M,80(D);A(G)(F*1),M;E-1(H),N;L	M,M;T	a0;Q	M,M;U	a3;a0:K	N,$2;AD	a1;E	8(M),S;A(S)(F*1),P;A	P,(F)(G*1);B$0,(F)(S*1);U	a3;a1:
A	H,l1+12(FP)
A	N,48a;R$-2,H;A	H,44a;B D,(f);A J,8a;A H,12a;O ·Fn23315(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	72a,M;A(M)(G*1),N;L	N,N;T	a2
A	l1+12(FP),H
A	l0+8(FP),J
A	48a,N;B	G,F;A	D,M
B	m+0(FP),D
B	72a,G;U	a3;a2:A	N,60a;E	12(N),S;A	D,(G)(S*1);R$8,N;A	N,68a;A(N)(G*1),N;A	N,(G)(M*1);B	F,D
A	l0+8(FP),J
A	44a,H;B D,(f);A J,8a;A H,12a;O ·Fn23315(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	68a,M;A	D,(G)(M*1);B	F,D
A	l1+12(FP),H
A	l0+8(FP),J
A	48a,N;B	G,F;A	60a,M;B	72a,G;a3:R$32,80(D);A(F)(G*1),S;L	S,S;Y	a9;E	12(S),P;A	M,(F)(P*1);E	8(S),M;A(F)(M*1),P;A	P,(F)(G*1);A	80(D),P;A	96(D),V;A	P,X;k	V,P;K	P,$65536;AD	a4;O Hp0(SB);U	ah;a4:E-32(X),P;A	P,80(D);A(F)(G*1),P;L	P,P;T	a5;Q	P,P;U	a8;a5:K	N,$2;AD	a6;E	8(P),H;A(F)(H*1),J;A	J,(F)(G*1);B$0,(F)(H*1);U	a8;a6:A	S,56a;A	M,68a;R$-2,H;A	H,40a;B D,(f);A J,8a;A H,12a;O ·Fn23315(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	72a,M;A(M)(G*1),N;L	N,N;T	a7;A	68a,M;A	56a,S;A	D,P;B	F,D;B	G,F;U	a8;a7:A	N,52a;E	12(N),S;A	D,(G)(S*1);R$8,N;A	N,64a;A(N)(G*1),N;A	N,(G)(M*1);B	F,D
A	l0+8(FP),J
A	40a,H;B D,(f);A J,8a;A H,12a;O ·Fn23315(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;A	64a,M;A	D,(G)(M*1);B	F,D;A	68a,M;A	56a,S;A	52a,P;B	G,F;a8:R$32,80(D);A	P,(F)(M*1);U	ad;a9:A	M,S;U	ad;aa:O Hp0(SB);U	ag;ab:E	8(N),H;A(H)(F*1),J;A	J,(F)(G*1);B$0,(F)(H*1);A	N,S;U	ad;ac:Q	S,S;ad:R$32,80(D);A	S,D
A D,r0+16(FP)
c
ae:O Hp0(SB);af:AK	D,D;U	af;ag:U	ag;ah:U	ah

TEXT ·Fn23326(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a5;a0:
B	D,m+0(FP)
B	32(D),G;E-32(N),M;A	M,80(D);E	4(J),M;A(M)(G*1),M;A	J,N;A(G)(N*1),N;E	4(M),S;A	N,(G)(S*1);A	M,M;A(G)(M*1),M;R$228,M;A(M)(G*1),M;E	24(M),N;A	H,(G)(N*1);B	·_consts+1448(SB),N;j	G,N;E	52(M),S;C(N),N;A(S)(G*1),J;L	H,H;AD	a1;B	N,56a;A	J,52a;E	36(M),F;A(F)(G*1),F;R$32,M;R(G)(M*1),F;C	H,D;s$10,D;BB	D;C	F,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;g	D,$1000000000;A$1000000000,H;BE	H,D;A	52a,J;B	56a,N;B	D,H
B	m+0(FP),D
a1:B	64(D),G;g	G,N;w	a4;B	56(D),G;s$4,N;B(G)(N*1),M;B	8(G)(N*1),F;B	Ty10(SB),G;g	M,G;T	a3;B(F),G;n$-24;O	G;n$24
B	m+0(FP),G
K	40(G),$0;Y	a2
c
a2:R$32,80(G)
c
a3:B	M,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a4:O	Tbnd(SB);a5:U	a5

TEXT ·Fn2339(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,64a;E-16(M),G;A	G,80(D);E	28(J),N;A(N)(F*1),J;E-12(M),N;E-4(M),S;A	S,(F)(N*1);A	G,N;E-8(M),S;A	S,(F)(N*1);A$8635180,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a0;K	D,$-1;Y	a1;B	32(F),G;A	64a,M;E-8(M),N;A(N)(G*1),H;A	H,60a;A$-252,D;U	a3;a0:
c
a1:A	64a,D;A	D,80(F)
c
a2:E	12(M),D;A	60a,H;a3:A	D,68a;B	·_consts+120(SB),M;R	D,M;A(M)(G*1),J;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a4;A	68a,M;K	M,$-12;T	a2
A	l1+12(FP),H
A$2,D;U	a5;a4:B	·_consts+128(SB),D;A	68a,H;R	H,D;j	G,D;C(D),D
A	l1+12(FP),H
A	H,J;B	D,(G)(J*1);A$4,D;a5:R$8,H;A	D,(G)(H*1);U	a1

TEXT ·Fn23731(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	H,G;W(G)(F*1),G;K	G,$168;T	a4;R$24,J;A(F)(J*1),J;E	16(J),G;A(G)(F*1),G;E	28(H),M;A(F)(M*1),M;K	M,G;T	a4;E	32(H),G;j	F,G;AR(G),G;L	G,G;Af	a4;E	44(H),M;A(M)(F*1),M;E	28(M),N;W(F)(N*1),N;L$96,N;Y	a0;E	4(M),N;E(G)(G*2),S;y$2,S;R(F)(N*1),S;E	10(S),N;W(N)(F*1),N;L$96,N;T	a1;a0:K	G,$63;A$63,M;CMOVLCC	M,G;A	G,H;A$1,G;s	H,G;U	a3;a1:E	34(M),G;j	F,G;AR(G),H;g	H,$63;AW	a2;B$-1,G;U	a3;a2:B$-1,G;s	H,G;NOTQ	G;a3:E	24(J),H;ORQ	G,(F)(H*1);a4:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn2390(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,60a;E-32(M),G;A	G,80(D);E	28(J),N;A(N)(F*1),J;B	·_consts+136(SB),N;A(N)(F*1),N;E-28(M),S;A	N,(F)(S*1);A	G,N;E-4(M),S;A	S,(F)(N*1);E-24(M),N;E-5(M),S;A	S,(F)(N*1);A$9140414,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;K	D,$-1;Y	a3;B	32(F),G;A	60a,N;E-4(N),S;A(G)(S*1),S;A(S)(G*1),S;R$-8,S;A	S,S;A(S)(G*1),J;L	J,J;T	a0;B	·_consts+144(SB),N;A(N)(G*1),J;B	F,D;A$9048492,H;Q	M,M;B D,(f);A J,8a;A H,12a;B M,16a;O ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;U	a3;a0:E-5(N),M;W(G)(M*1),H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn2422(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:
c
a2:B	32(F),H
A	l1+12(FP),J
R$8,J;L	D,D;A$2,D;A$3,G;u	G,D;A	D,(H)(J*1);a3:A	60a,D;A	D,80(F)
c

TEXT ·Fn24049(SB),$32-12
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;B	32(D),M;K	G,$65536;AD	a0;O Hp0(SB);U	ae;a0:E-32(N),G;A	G,80(D);L	J,J;Y	a6;E	32(J),G;A	J,N;A(N)(M*1),N;A(M)(G*1),G;L	N,N;Y	a1;A$24,H;U	a2;a1:A$8,H;a2:E(H)(J*1),N;A	N,N;j	N,M;C(M),M;B	64(D),N;g	N,M;w	ad;B	56(D),N;s$4,M;B(M)(N*1),S;B	8(M)(N*1),F;B	Ty3(SB),M;g	S,M;T	ac
B	D,m+0(FP)
A	J,l0+8(FP)
B(F),H;A	G,J;O	H
B	m+0(FP),D
K	40(D),$0;T	a5;B	32(D),G;B	·_consts+1400(SB),M;A(M)(G*1),M;L	M,M;Y	a3;B	·_consts+1408(SB),M;j	M,G;C(G),G;B	64(D),M;g	M,G;w	ab;B	56(D),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty9(SB),J;g	N,J;T	aa;B(F),H
A	l0+8(FP),J
O	H
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),G;B	·_consts+1416(SB),M;k	D,(G)(M*1);B	·_consts+1424(SB),M;z(G)(M*1);U	a4;a3:B	D,H;a4:j	·_consts+1432(SB),G;C(G),G;B	64(H),M;g	M,G;w	a9;B	56(H),M;s$4,G;B(G)(M*1),D;B	8(G)(M*1),F;B	Ty3(SB),J;g	D,J;T	a8;B(F),G;B	H,D
A	l0+8(FP),J
O	G
B	m+0(FP),H
K	40(H),$0;Y	a7;a5:
c
a6:B	D,H;a7:R$32,80(H)
c
a8:B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:B	N,D;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	S,D;B	M,J;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);ae:AK	D,D;U	ae

TEXT ·Fn24328(SB),$48-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),S;A	80(D),G;E-16(G),P;A	P,80(D);E	192(H),P;A(P)(S*1),P;L	P,P;T	a1;Q	H,H;a0:A	G,80(D);W	CL,D
A D,r0+16(FP)
c
a1:A	P,V;A(V)(S*1),V;E	4(V),X;A(X)(S*1),X;AN$4,X;AH	a3;L$3,X;T	a2;R$4,P;A(P)(S*1),P;L	P,P;T	a1;Q	H,H;U	a0;a2:Q	H,H;U	a0;a3:E-4(G),X;A$0,(S)(X*1);R$52,V;j	V,S;C(S),S;B	64(D),V;g	V,S;w	a6;B	56(D),V;s$4,S;B(V)(S*1),Z;B	8(V)(S*1),F;B	Ty6(SB),S;g	Z,S;T	a5
B	D,m+0(FP)
A	G,32a;A	X,36a;B(F),S;R$-4,G;A	J,H;A$9,M;Q	N,N;A	P,J;O	S
B	m+0(FP),S
K	40(S),$0;T	a4;B	32(S),F;A	36a,J;A(J)(F*1),F;K	F,$255;A$0,H;BA	F,H;L	D,D;A$0,F;u	F,H;B	S,D;A	32a,G;U	a0;a4:Q	D,D
A D,r0+16(FP)
c
a5:B	Z,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);AK	D,D

TEXT ·Fn24426(SB),$56-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),N;A	80(D),S;E-16(S),P;A	P,80(D);E-12(S),P;E-8(S),V;B$0,(N)(V*1);A	P,P;A	H,(N)(P*1);A	H,X;A(X)(N*1),X;L	X,X;Y	a3;E-4(S),Z;A(Z)(N*1),d;L	d,d;Y	a0;A	d,d;A(d)(N*1),d;A	d,(N)(Z*1);L	d,d;T	a5;a0:A(V)(N*1),d;E	16(H),F;A(F)(N*1),F;K	F,d;w	a3;E(X)(d*4),X;U	a2;a1:R$4,X
A	l1+12(FP),H
a2:A	X,H;A(H)(N*1),H;L	H,H;T	a4;q	d;K	F,d;T	a1
A	l1+12(FP),H
a3:Q	d,d;U	a5;a4:A	H,(N)(Z*1);E	1(d),X;A	X,(N)(V*1);A	H,d
A	l1+12(FP),H
a5:L	d,d;Y	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	S,28a;A	V,36a;B	P,40a;U	a9;a6:Q	H,H;a7:A	S,80(D);A	H,D
A D,r0+24(FP)
c
a8:A	F,d;a9:E	4(d),X;A(N)(P*1),Z;A	Z,d;A(d)(N*1),d;A(N)(X*1),X;L	d,d;Y	ae;E-4(S),F;A(N)(F*1),S;L	S,S;Y	aa;A	S,S;A(S)(N*1),S;A	S,(N)(F*1);L	S,S;Y	aa;A	S,F;A	28a,S;U	ag;aa:A(N)(V*1),S;R$16,Z;A(N)(Z*1),Z;K	Z,S;Ad	ab;A	28a,S;U	ae;ab:E(d)(S*4),d;U	ad;ac:R$4,d;B	40a,P;ad:A	d,P;A(N)(P*1),P;L	P,P;T	af;q	S;K	Z,S;T	ac;A	28a,S;B	40a,P;ae:Q	F,F;U	ag;af:A	P,(N)(F*1);q	S;A	S,(N)(V*1);A	28a,S;A	P,F;B	40a,P;ag:A	F,32a;A(X)(N*1),X;U	ai;ah:B	32(N),Z;B	N,D
A	l1+12(FP),H
A	32a,F
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A	28a,S;B	40a,P;A	36a,V;A	24a,X;B	Z,N;ai:L	X,X;Y	aj;E	4(X),Z;R$12,X;B	64(D),d;C	G,V;A(N)(Z*1),Z;A(N)(X*1),N;g	d,V;w	ao;B	56(D),X;s$4,V;B(X)(V*1),d;B	8(X)(V*1),V;B	Ty12(SB),X;g	d,X;T	an;A	N,24a;B(V),N;A	M,G;B	V,F;A	Z,M;A	J,S;A	H,J;A	S,H;O	N
B	m+0(FP),N
K	40(N),$0;T	al;K	D,$1;T	ah;U	ak;aj:L	F,F;T	a8;U	am;ak:B	N,D;A	28a,S;A$1,H;U	a7;al:Q	D,D
A D,r0+24(FP)
c
am:Q	H,H;U	a7;an:B	d,D;B	X,J;B	Ty1(SB),H;O	Tsig(SB);ao:O	Tbnd(SB);AK	D,D

TEXT ·Fn24464(SB),$72-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;E	4(J),F;A	F,52a;A	J,G;A(G)(H*1),G;A(F)(H*1),H;A	H,48a;L	G,G;Y	a0;A	G,J;B D,(f);A J,8a;O ·gcasmFwdFn25480(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
a0:R$8,J;B D,(f);A J,8a;O ·gcasmFwdFn24276(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
R$40,J;B D,(f);A J,8a;O ·gcasmFwdFn24276(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
R$72,J;B D,(f);A J,8a;O ·gcasmFwdFn24796(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),H
A	l0+8(FP),F
R$76,F;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn24599(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
R$80,J;B D,(f);A J,8a;O ·gcasmFwdFn24276(SB)
B	m+0(FP),D
K	40(D),$0;T	a1
A	l0+8(FP),J
R$112,J;B D,(f);A J,8a;O ·gcasmFwdFn24276(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),G
A	l0+8(FP),M
E	144(M),N;B	·_consts+1456(SB),S;j	G,S;C(S),S;B	64(D),P;A(N)(G*1),J;g	P,S;w	a6;B	56(D),G;s$4,S;B(S)(G*1),N;B	8(S)(G*1),F;B	Ty3(SB),G;g	N,G;T	a5;B(F),H;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F;B	F,56a
A	l0+8(FP),J
Q	H,H;A$176,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);A	52a,F;A	48a,G;B	56a,N;A	G,(N)(F*1);B	·_consts+1456(SB),F;j	N,F;C(F),F
B	m+0(FP),D
B	64(D),G;g	G,F;w	a4;B	56(D),G;s$4,F;B(F)(G*1),M;B	8(F)(G*1),F;B	Ty3(SB),J;g	M,J;T	a3;B(F),H
A	l0+8(FP),J
n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;Y	a2;a1:
c
a2:
c
a3:B	M,D;B	Ty1(SB),H;O	Tsig(SB);a4:O	Tbnd(SB);a5:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);AK	D,D

TEXT ·Fn24466(SB),$96-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;A	80(D),S;A	S,80a;E-16(S),P;A	P,80(D);E	8(N),P;A(P)(F*1),J;A	J,84a;E	4(J),P;R$40,J;R$-4,S;A(P)(F*1),F;A	F,76a;A$16171,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn24288(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),G;L	D,D;Y	a3;K	D,$81;T	a0;A	84a,H;R$172,H;W(G)(H*1),J;AY$8,J;AB	BL,(G)(H*1);A	80a,H;A$-504,J;U	a5;a0:B	F,D;A	76a,J;A$9147739,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn24486(SB)
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:Q	D,D
A D,r0+32(FP)
c
a2:A	80a,H;A$-902,J;U	a5;a3:A	80a,H;E-4(H),J;A(J)(G*1),J;L	J,J;T	a4;A$-504,J;U	a5;a4:A$-902,G;Aa	G,J;a5:A	H,80(F);A	J,D
A D,r0+32(FP)
c

TEXT ·Fn24541(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,F;A(F)(H*1),F;A	F,G;A(G)(H*1),G;L	G,G;Y	a1;E	8(J),M;A(M)(H*1),N;L	N,N;Y	a0;A	N,N;A(N)(H*1),N;A	N,(H)(M*1);L	N,N;T	a2;a0:R$4,J;A(J)(H*1),N;R$16,F;A(F)(H*1),F;K	F,N;w	a1;E(G)(N*4),G;U	a4;a1:Q	N,N;a2:A	N,D
A D,r0+16(FP)
c
a3:R$4,G;a4:A	G,S;A(H)(S*1),D;L	D,D;T	a5;q	N;K	F,N;T	a3;U	a1;a5:A	D,(H)(M*1);E	1(N),F;A	F,(H)(J*1)
A D,r0+16(FP)
c

TEXT ·Fn24651(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	4(J),G;A(G)(F*1),G;E	4(H),M;A(M)(F*1),M;L	G,G;Y	a0;A$1,N;U	a1;a0:L	M,M;AZ	R8B;W	R8B,N;z	N;a1:E	20(J),S;E	20(H),P;A(S)(F*1),S;A(P)(F*1),P;L	G,G;Y	a6;L	M,M;Y	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	S,44a;A	P,40a;A	J,G;A(G)(F*1),J;A	H,G;A(G)(F*1),H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;L	D,D;Y	a2;A	D,M;U	a5;a2:A	44a,F;L	F,F;Y	a3;A	40a,G;A$1,M;U	a4;a3:A	40a,G;L	G,G;AZ	DIB;W	DIB,M;z	M;L	F,F;a4:Y	a5;L	G,G;Y	a5
A	l0+8(FP),F
R$16,F
A	l1+12(FP),G
R$16,G
B	m+0(FP),D
B	32(D),M;A	F,F;A(F)(M*1),J;A	G,F;A(F)(M*1),H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;A	D,M;a5:A	M,N;a6:A	N,D
A D,r0+16(FP)
c

TEXT ·Fn24883(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),D;E	12(J),F;AI$0,(D)(F*1);E	4(J),F;B$0,(D)(F*1);A	J,F;A	M,(D)(F*1);E	16(J),F;AI$0,(D)(F*1);E	32(M),F;l(D)(F*1),F;E	14(J),G;AI	F,(D)(G*1);R$304,H;A(D)(H*1),H;E	18(J),F;W(D)(F*1),J;r$248,J;AY$1,J;AB	BL,(D)(F*1);K	H,$1;Y	a0;A	H,F;y$2,H;A	F,J;y$3,F;r$64,F;A	J,M;r$1,J;Ag	J;r$3,J;A	H,N;r$8,H;AY	J,H;AY	H,F;A	F,H;AY$384,F;r$16,N;L$64,M;u	F,H;AY	H,N;L	N,N;Y	a0;AI	N,(D)(G*1);a0:
c

TEXT ·Fn24908(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;A	F,56a;R$-32,F;A	F,60a;E	16(J),G;j	32(D),G;A	F,80(D);A(G),J;A$8746239,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn25192(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),N
A	l2+16(FP),S
R$4,S;A(N)(S*1),S;L	D,D;T	a0;A$2,D;U	a3;a0:L	S,S;Y	a1;A	S,P;W(N)(P*1),P;A	56a,G;E-16(G),V
A	l1+12(FP),X
A	X,(N)(V*1);E-12(G),V;R$-16,G;L	P,P;A$9359020,P;u	S,P;A	P,(N)(V*1)
A	l0+8(FP),J
A	D,H;A$8612899,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn24897(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;U	a3;a1:A	60a,G;A	G,S
A	l1+12(FP),P
A	P,(N)(S*1)
A	l0+8(FP),J
A	D,H;A$8620404,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn24897(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:Q	D,D
A D,r0+24(FP)
c
a3:A	56a,H;A	H,80(F)
A D,r0+24(FP)
c

TEXT ·Fn24944(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;A	F,56a;R$-32,F;A	F,60a;E	16(J),G;j	32(D),G;A	F,80(D);A(G),J;A$8746280,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn25192(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),N
A	l2+16(FP),S
R$4,S;A(N)(S*1),S;L	D,D;T	a0;A$2,D;U	a3;a0:L	S,S;Y	a1;A	S,P;W(N)(P*1),P;A	56a,G;E-16(G),V
A	l1+12(FP),X
A	X,(N)(V*1);E-12(G),V;R$-16,G;L	P,P;A$9359020,P;u	S,P;A	P,(N)(V*1)
A	l0+8(FP),J
A	D,H;A$8612888,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn24833(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;U	a3;a1:A	60a,G;A	G,S
A	l1+12(FP),P
A	P,(N)(S*1)
A	l0+8(FP),J
A	D,H;A$8620378,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn24833(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:Q	D,D
A D,r0+24(FP)
c
a3:A	56a,H;A	H,80(F)
A D,r0+24(FP)
c

TEXT ·Fn24965(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),D;E	72(J),F;W(D)(F*1),G;A	G,N;r$1,G;K	H,G;Y	a1;E	8(M),G;B(G)(D*1),S;E	64(J),P;B	S,(D)(P*1);A	M,M;B(D)(M*1),S;E	56(J),V;B	S,(D)(V*1);r$254,N;AY	H,N;AB	R8B,(D)(F*1);L	H,H;Y	a0;E	40(J),H;B$0,(D)(H*1);U	a1;a0:E	48(J),H;B$0,(D)(H*1);E	32(J),H;B$1000000,(D)(H*1);A	J,H;B(D)(H*1),H;E	16(J),F;B	H,(D)(F*1);E	8(J),F;B(F)(D*1),F;E	24(J),N;B	F,(D)(N*1);E	40(J),F;B	H,(D)(F*1);E	56(J),H;B(D)(M*1),F;A	H,H;B	F,(D)(H*1);B(G)(D*1),H;B	H,(D)(P*1)
c
a1:
c

TEXT ·Fn24977(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	ab;a0:B	32(D),G;E-32(N),M;A	M,80(D);j	·_consts+1464(SB),G;C(G),G;B	64(D),M;g	M,G;w	aa;B	56(D),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty4(SB),G;g	N,G;T	a9
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B(F),G;A$1,J;A$32,H;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;T	a4;L	D,D;T	a1;A$27,H;U	a6;a1:B	32(G),F;E	12(D),N;A$1000000,(F)(N*1);E	8(D),N;A$0,(F)(N*1);A	D,N;B$0,(F)(N*1)
A	l1+12(FP),J
A$8746218,H;A	D,M;B	G,D;A$16375,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn25190(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;L	D,D;Y	a2;B	F,G;A$27,H;U	a6;a2:B	32(F),G;j	·_consts+1464(SB),G;C(G),G;B	64(F),M;g	M,G;w	a8;B	56(F),M;s$4,G;B(G)(M*1),D;B	8(G)(M*1),G;B	Ty4(SB),J;g	D,J;T	a7;B(G),M;B	F,D;A$1,J;A$8,H;B	G,F;n$-32;O	M;n$32
B	m+0(FP),G
K	40(G),$0;T	a4;L	D,D;T	a3;A$27,H;U	a6;a3:
A	l0+8(FP),J
A$8398601,H;A	D,M;B	G,D;A$16376,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn24522(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:L	D,D;A$0,H;A$27,J;u	J,H;B	F,G;a6:R$32,80(G);A	H,D
A D,r0+16(FP)
c
a7:B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);ab:AK	D,D;U	ab

TEXT ·Fn25089(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;A	F,56a;R$-32,F;A	F,60a;E	16(J),G;j	32(D),G;A	F,80(D);A(G),J;A$8746156,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn25192(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),N
A	l2+16(FP),S
R$4,S;A(N)(S*1),S;L	D,D;T	a0;A$2,D;U	a3;a0:L	S,S;Y	a1;A	S,P;W(N)(P*1),P;A	56a,G;E-16(G),V
A	l1+12(FP),X
A	X,(N)(V*1);E-12(G),V;R$-16,G;L	P,P;A$9359020,P;u	S,P;A	P,(N)(V*1)
A	l0+8(FP),J
A	D,H;A$8612888,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn24833(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;U	a3;a1:A	60a,G;A	G,S
A	l1+12(FP),P
A	P,(N)(S*1)
A	l0+8(FP),J
A	D,H;A$8620378,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn24833(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:Q	D,D
A D,r0+24(FP)
c
a3:A	56a,H;A	H,80(F)
A D,r0+24(FP)
c

TEXT ·Fn25099(SB),$40-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
A	80(D),S;A	96(D),P;A	S,V;k	P,S;K	S,$65536;AD	a0;O Hp0(SB);U	a8;a0:E-32(V),S;B	32(D),P;A	S,80(D);K	M,$11;T	a1;E	8(J),S;A(S)(P*1),S;L	S,S;Y	a2;E	36(S),H;A(H)(P*1),H;E	20(H),F;l(P)(F*1),F;A	G,J;A	F,(P)(J*1);R$4,H;A(H)(P*1),H;A	N,F;A	H,(P)(F*1);Q	H,H;U	a4;a1:K	M,$15;T	a2;A	N,H;A$0,(P)(H*1);Q	H,H;U	a4;a2:E	4(J),S;A(S)(P*1),J;L	J,J;T	a3;A$48,H;U	a4;a3:A	J,S;A(P)(S*1),S;R$52,S;j	P,S;C(S),S;B	64(D),P;g	P,S;w	a7;B	56(D),P;s$4,S;B(P)(S*1),V;B	8(P)(S*1),F;B	Ty6(SB),S;g	V,S;T	a6
B	D,m+0(FP)
B(F),S;O	S
B	m+0(FP),S
K	40(S),$0;T	a5;A	D,H;B	S,D;a4:R$32,80(D);A	H,D
A D,r0+32(FP)
c
a5:Q	D,D
A D,r0+32(FP)
c
a6:B	V,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:AK	D,D;U	a8

TEXT ·Fn25158(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	8(J),G;A(G)(F*1),M;E	4(J),N;A(N)(F*1),N;K	N,M;w	a0;A	J,J;A(F)(J*1),J;A	M,S;y$6,S;E(J)(M*8),J;Ag	S;U	a3;a0:A$-1,D;A$-1,J;Q	M,M;a1:A	H,H;A	D,(F)(H*1);A	J,(F)(G*1);A	M,D
A D,r0+16(FP)
c
a2:R$8,J;R$-64,S;a3:A	J,P;B(F)(P*1),P;AV	P,P;T	a4;q	M;K	N,M;T	a2;U	a0;a4:BSFQ	P,D;k	S,D;A	M,J;A$1,M;U	a1

TEXT ·Fn25193(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;E	4(J),F;A(H)(F*1),F;L	F,F;Y	a3;E	20(J),F;A(F)(H*1),F;L	F,F;T	a0;E	44(J),F;A(F)(H*1),F;L	F,F;Y	a2;a0:R$144,F;A(F)(H*1),D;K	J,D;Y	a1;E	432(J),F;B(F)(H*1),F;E	432(D),G;B	F,(H)(G*1);E	440(J),F;B(H)(F*1),F;E	440(D),G;B	F,(H)(G*1);E	1000(J),F;B(H)(F*1),F;E	1000(D),G;B	F,(H)(G*1);E	952(J),F;B(H)(F*1),F;E	952(D),G;B	F,(H)(G*1);E	976(J),F;B(H)(F*1),F;E	976(D),G;B	F,(H)(G*1);E	1076(J),F;A(F)(H*1),F;E	1076(D),J;A(J)(H*1),G;r$-3,G;r$2,F;AY	F,G;A	G,(H)(J*1);a1:
A D,r0+16(FP)
c
a2:A	J,D
A D,r0+16(FP)
c
a3:A	J,D
A D,r0+16(FP)
c

TEXT ·Fn25346(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),F;E-32(F),N;B	32(D),S;A	N,80(D);L	M,M;T	a0;Q	P,P;U	a5;a0:A	M,P;W(S)(P*1),P;L	P,P;Y	a5
B	D,m+0(FP)
A	F,60a;K	P,$47;Y	a1
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	N,68a;A	M,J;Q	H,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37794(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;T	a2
A	l3+20(FP),N
A	N,N;AB$1,(G)(N*1);B	F,D
A	l1+12(FP),H
A	60a,F
A	l0+8(FP),J
A	l2+16(FP),M
A	68a,N;B	G,S;a1:R$-28,F;A	M,(S)(F*1);A	N,F;A	H,(S)(F*1);A$8610180,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25396(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;A	D,P;B	F,D;A	60a,F;U	a5;a2:A	D,64a;A	60a,M;E-12(M),N;A	D,(G)(N*1);E-16(M),N
A	l1+12(FP),S
A	S,(G)(N*1);R$-16,M;B	F,D
A	l0+8(FP),J
A$8610180,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25396(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+24(FP)
c
a4:A	D,56a;B	F,D;A	64a,J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	60a,F;A	56a,P;a5:A	F,80(D);A	P,D
A D,r0+24(FP)
c

TEXT ·Fn25347(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;A	80(D),G;E-64(G),N;A	N,80(D);E	4(M),S;A(F)(S*1),P;L	P,P;Y	a4
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	G,60a;A	N,64a;A	S,68a;E-48(G),N;A	H,(F)(N*1);E-48(G),M;A$9510123,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25396(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;Y	a0;A	60a,G;A	D,H;B	F,D;U	a6;a0:B	32(F),G
A	l2+16(FP),N
A	N,N;A(N)(G*1),H;A	68a,N;A(N)(G*1),M;A	60a,J;R$-32,J;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25063(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;Y	a1;A	60a,G;A	D,H;B	F,D;U	a6;a1:B	32(F),G;Q	D,D;U	a3;a2:B	32(F),N;E	1(G),D;B	N,G;a3:A	D,56a;A	60a,N;E(D)(N*1),N;E-32(N),N;A	N,N;W(G)(N*1),N;A	64a,M;A	M,S;A	N,(G)(S*1);B	F,D
A	l0+8(FP),J
A$8432604,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25396(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;T	a5;A	56a,G;K	G,$31;T	a2;B	F,D;A	60a,G;a4:Q	H,H;U	a6;a5:A	60a,G;A	D,H;B	F,D;a6:A	G,80(D);A	H,D
A D,r0+24(FP)
c
a7:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn25365(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;E	16(J),G;A	G,68a;A(G)(F*1),J;A$8746260,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn25192(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),G
A	l1+12(FP),N
L	N,N;T	a0;L	D,D;Y	a0
A	l0+8(FP),J
A	D,H;A$52,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25384(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G;B	D,F;a0:A	68a,M;A(G)(M*1),J;B	F,D;A$8746260,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn25192(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;A	D,64a;B	F,D
A	l0+8(FP),J
A$8398643,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn24524(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;A	64a,H;L	H,H;T	a1;A$2,D;U	a7;a1:L	D,D;T	a2;A$2,D;U	a7;a2:
A	l1+12(FP),N
L	N,N;T	a3
A	l0+8(FP),J
A	D,M;Q	G,G;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn25366(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;A	D,N;a3:A	N,60a;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn24803(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:Q	D,D
A D,r0+24(FP)
c
a5:L	D,D;Y	a6;A$42,D;U	a7;a6:B	32(H),H
A	l0+8(FP),F
R$199,F;W(H)(F*1),J;r$252,J;AB	BL,(H)(F*1);A	60a,D;a7:
A D,r0+24(FP)
c

TEXT ·Fn25424(SB),$0-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;E	4(J),H;A(H)(D*1),F;L	F,F;Y	a0;A	J,J;A(D)(J*1),G;z	F;U	a2;a0:
c
a1:z	F;a2:A	G,M;W(D)(M*1),M;K	M,$32;Al	R8B;W	R8B,N;K	M,$9;Al	DIB;W	DIB,M;L	M,N;T	a3;A	F,(D)(H*1);q	G;A	G,(D)(J*1);L	F,F;T	a1;U	a0;a3:A(D)(J*1),J;U	a5;a4:z	F;a5:E(F)(J*1),G;A	G,G;W(D)(G*1),G;K	G,$32;Al	DIB;W	DIB,M;K	G,$9;Al	SIB;W	SIB,G;L	G,M;T	a0;A	F,(D)(H*1);L	F,F;T	a4;U	a0

TEXT ·Fn25509(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	56(J),N;A(N)(F*1),N;L	N,N;Y	a0;A	H,S;A(S)(F*1),S;R$1623,S;W(S)(F*1),S;L	S,S;AZ	R9B;W	R9B,S;Q	N,S;AN$0,S;AO	a1;a0:E	12(H),S;A(F)(S*1),S;L	S,S;Y	a6;U	a2;a1:E	12(H),S;A(F)(S*1),S;L	S,S;T	a6;a2:E	92(J),S;W(S)(F*1),S;AN$1,S;AH	a6;E	8(H),S;A(S)(F*1),S;K	S,N;AD	a6;E	40(J),N;A(N)(F*1),S;L	S,S;T	a4;R$4,H;A(H)(F*1),G;L	G,G;Y	a3;A	G,(F)(N*1);a3:A	J,(F)(H*1);U	a6;a4:
B	D,m+0(FP)
A$9260152,J;A$9125777,H;A$2447,M;A$9108566,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;O Hp0(SB);U	a7;a5:Q	D,D
A D,r0+16(FP)
c
a6:Q	D,D
A D,r0+16(FP)
c
a7:U	a7

TEXT ·Fn25600(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;E	76(J),F;A(F)(H*1),F;R$328,F;A(F)(H*1),F;L	F,F;T	a2;a0:Q	D,D
A D,r0+16(FP)
c
a1:A	G,F;a2:A	F,G;A(G)(H*1),G;E	16(F),M;A(M)(H*1),D;K	D,$5;AH	a4;E	12(F),M;A(M)(H*1),M;E	1(M),N;A	N,N;A(N)(H*1),N;A	M,M;W(M)(H*1),M;A	N,S;AG$16,N;Q	S,N;r$-16711936,N;v$8,N;AG$24,S;Q	S,N;K	M,$94;T	a3;E	28(J),M;A(H)(M*1),M;K	M,N;T	a4;U	a5;a3:K	M,$95;T	a4;E	28(J),M;A(H)(M*1),M;K	M,N;T	a4;E	66(J),M;W(M)(H*1),M;K	M,$2;Y	a5;a4:L	G,G;T	a1;U	a0;a5:R$20,F;A(F)(H*1),H;k	H,D
A D,r0+16(FP)
c

TEXT ·Fn25671(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;A	96(D),G;A	F,N;k	G,F;K	F,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
E-32(N),F;A	F,80(D);A$56,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn25725(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;Y	a4;A	D,60a;B	32(F),G;E	36(D),M;A$16614,(G)(M*1);E	32(D),M;A$16615,(G)(M*1);E	40(D),M
A	l0+8(FP),N
A	N,(G)(M*1)
A	l1+12(FP),G
L	G,G;Y	a1;A	D,J;A$-1,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn14993(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	32(F),G;U	a2;a1:A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn15007(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),G;B	H,F;a2:L	D,D;Y	a3
A	l0+8(FP),H
E	12(H),M;j	M,G;C(G),G;B	64(F),M;g	M,G;w	a9;B	56(F),M;s$4,G;B(M)(G*1),D;B	8(M)(G*1),G;B	Ty10(SB),J;g	D,J;T	a8;B(G),M;B	F,D;A	60a,J;B	G,F;n$-32;O	M;n$32
B	m+0(FP),G
K	40(G),$0;T	a5;A$-40,D;U	a7;a3:
A	l2+16(FP),H
A	H,H;A	60a,J;A	J,(G)(H*1);B	F,G;Q	D,D;U	a7;a4:B	F,D
A	l0+8(FP),J
A$-6,H;A$8738681,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25714(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:Q	D,D
A D,r0+24(FP)
c
a6:B	F,G;a7:R$32,80(G)
A D,r0+24(FP)
c
a8:B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn25877(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;A	F,60a;E-16(F),G;A	G,80(D);L	J,J;Y	a2;E-9(F),H;A	H,68a;A$9,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25836(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),F
A	l0+8(FP),J
E	220(J),G;E	391(J),N;W(F)(N*1),N;A(G)(F*1),G;AN$5,N;AO	a0;r$768,G;K	G,$768;Al	SIB;W	SIB,G;U	a1;a0:AN$11,G;BD	R8B;W	R8B,G;a1:L	G,G;Y	a2;E	416(J),G;A	G,64a;A(G)(F*1),J;A	68a,H;A$9,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn14991(SB);C 24a,D
B	m+0(FP),F
B	32(F),G;A	64a,N;A	D,(G)(N*1);B	F,D
A	l0+8(FP),J
a2:Q	H,H;A	H,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25846(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+24(FP)
c
a4:L	D,D;T	a6;B	32(F),H;A	60a,J;E-9(J),G;E-5(J),M;E-1(J),N;A(G)(H*1),G;A(M)(H*1),M;W(H)(N*1),N
A	l0+8(FP),S
L	S,S;Y	a5
A	l1+12(FP),S
L	S,S;Y	a5;E	160(S),P;AB	R8B,(H)(P*1);E	156(S),N;E	152(S),P;R$8,S;A	M,V;AG$16,M;Q	V,M;r$-16711936,M;v$8,M;AG$24,V;Q	M,V;A	G,M;AG$16,G;Q	M,G;r$-16711936,G;v$8,G;AG$24,M;Q	G,M;A	V,(H)(N*1);A	M,(H)(P*1);AY$128,(H)(S*1);a5:A$3,D;U	a7;a6:A	60a,J;Q	D,D;a7:A	J,80(F)
A D,r0+24(FP)
c

TEXT ·Fn26004(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;E-16(M),G;A	G,80(D);A	J,N;A(N)(F*1),N;E	4(N),S;A(S)(F*1),S;E	4(J),P;A(P)(F*1),V;k	V,S;K	S,$3;w	a0;A	N,J;A(J)(F*1),J;R	V,J;A	J,J;A(J)(F*1),J;A	H,H;A	J,(F)(H*1);R$4,(F)(P*1);A	J,G;AG$16,J;Q	G,J;r$-16711936,J;v$8,J;AG$24,G;Q	G,J;A	J,(F)(H*1);A$1,H;U	a1;a0:
B	D,m+0(FP)
A	M,52a;E	12(J),N;A(N)(F*1),N;E	16(J),S;A(S)(F*1),S;E-12(M),P;A$4,(F)(P*1);A	G,P;A	S,(F)(P*1);A	N,J;A$9334741,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn25952(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;B	F,D;A	52a,M;Q	H,H;a1:A	M,80(D);A	H,D
A D,r0+16(FP)
c
a2:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn26021(SB),$112-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	4(J),G;A(G)(F*1),M;K	M,$-1;T	a0;A$26,D;U	aa;a0:A	J,N;A(N)(F*1),S;E	4(S),P;A(P)(F*1),V;K	V,M;Ad	a9;E	1(M),X;r$1048575,X;E-1048576(X),Z;Ag	Z;L	X,X;A$0,X;u	Z,X;A	X,Z;At	X;K	M,X;AH	a1;A$26,D;U	aa;a1:E(Z)(M*1),J;E	1(J),J;R	Z,M;K	V,J;Y	a7
B	D,m+0(FP)
A	H,l1+12(FP)
A	G,76a;B	N,88a;A	P,72a;K	M,$-1;T	a2;Q	M,M;Q	J,J;U	a6;a2:A	S,68a;A	J,64a;B D,(f);A J,8a;O ·gcasmFwdFn25953(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;L	D,D;T	a3
A	l1+12(FP),H
A	76a,G;B	88a,N;A$26,D;U	a8;a3:A	72a,G;A(G)(F*1),N;L	N,N;T	a4;A	68a,S;A	64a,M;A	D,J;B	H,D;U	a6;a4:A	64a,M;K	N,M;A	M,S;Au	N,S;L	S,S;T	a5;A	68a,S;A	D,J;B	H,D;U	a6;a5:A	D,60a;B	F,96a;A	68a,G;A	G,G;A(G)(F*1),F;A	D,J;A	S,M;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB)
B	m+0(FP),D
A	68a,S;B	96a,F;A	64a,M;A	60a,J;a6:A	M,56a;A	J,52a;A	S,H;B	H,80a;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),F;A	72a,H;A	56a,G;A	G,(F)(H*1);B	80a,H;A	52a,G;A	G,(F)(H*1)
A	l1+12(FP),H
A	76a,G;B	88a,N;a7:Q	D,D;a8:L	D,D;T	aa;A(F)(N*1),S;A(F)(G*1),M;a9:A	S,J;R(F)(J*1),M;A	M,J;AB	CL,(F)(J*1);q(F)(G*1);Q	D,D;aa:
A D,r0+16(FP)
c

TEXT ·Fn26022(SB),$112-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	4(J),G;A(G)(F*1),M;K	M,$-3;w	a0;A$26,D;U	aa;a0:E	2(M),N;A	J,S;A(S)(F*1),P;E	4(P),V;A(V)(F*1),X;K	X,N;AO	a9;A	N,Z;r$1048575,N;E-1048576(N),d;Ag	d;L	N,N;A$0,N;u	d,N;A	N,d;At	N;K	N,Z;AO	a1;A$26,D;U	aa;a1:E(d)(M*1),J;E	2(J),J;R	d,M;K	X,J;Y	a7
B	D,m+0(FP)
A	H,l1+12(FP)
A	G,76a;B	S,88a;A	V,72a;K	M,$-2;T	a2;Q	M,M;Q	J,J;U	a6;a2:A	P,64a;A	J,68a;B D,(f);A J,8a;O ·gcasmFwdFn25953(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;L	D,D;T	a3
A	l1+12(FP),H
A	76a,G;B	88a,S;A$26,D;U	a8;a3:A	72a,G;A(G)(F*1),N;L	N,N;T	a4;A	64a,P;A	68a,M;A	D,J;B	H,D;U	a6;a4:A	68a,M;K	N,M;A	M,S;Au	N,S;L	S,S;T	a5;A	64a,P;A	D,J;B	H,D;U	a6;a5:A	D,60a;B	F,96a;A	64a,G;A	G,G;A(G)(F*1),F;A	D,J;A	S,M;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB)
B	m+0(FP),D
A	64a,P;B	96a,F;A	68a,M;A	60a,J;a6:A	M,56a;A	J,52a;A	P,H;B	H,80a;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),F;A	72a,H;A	56a,G;A	G,(F)(H*1);B	80a,H;A	52a,G;A	G,(F)(H*1)
A	l1+12(FP),H
A	76a,G;B	88a,S;a7:Q	D,D;a8:L	D,D;T	aa;a9:A	H,J;y$8,H;v$8,J;AY	J,H;A(F)(S*1),J;A(J)(F*1),J;R(F)(G*1),J;A	J,J;AI	H,(F)(J*1);R$2,(F)(G*1);Q	D,D;aa:
A D,r0+16(FP)
c

TEXT ·Fn26023(SB),$112-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	4(J),G;A(G)(F*1),M;K	M,$-5;w	a0;A$26,D;U	aa;a0:E	4(M),N;A	J,S;A(S)(F*1),P;E	4(P),V;A(V)(F*1),X;K	X,N;AO	a9;A	N,Z;r$1048575,N;E-1048576(N),d;Ag	d;L	N,N;A$0,N;u	d,N;A	N,d;At	N;K	N,Z;AO	a1;A$26,D;U	aa;a1:E(d)(M*1),J;E	4(J),J;R	d,M;K	X,J;Y	a7
B	D,m+0(FP)
A	H,l1+12(FP)
A	G,76a;B	S,88a;A	V,72a;K	M,$-4;T	a2;Q	M,M;Q	J,J;U	a6;a2:A	P,64a;A	J,68a;B D,(f);A J,8a;O ·gcasmFwdFn25953(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;L	D,D;T	a3
A	l1+12(FP),H
A	76a,G;B	88a,S;A$26,D;U	a8;a3:A	72a,G;A(G)(F*1),N;L	N,N;T	a4;A	64a,P;A	68a,M;A	D,J;B	H,D;U	a6;a4:A	68a,M;K	N,M;A	M,S;Au	N,S;L	S,S;T	a5;A	64a,P;A	D,J;B	H,D;U	a6;a5:A	D,60a;B	F,96a;A	64a,G;A	G,G;A(G)(F*1),F;A	D,J;A	S,M;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB)
B	m+0(FP),D
A	64a,P;B	96a,F;A	68a,M;A	60a,J;a6:A	M,56a;A	J,52a;A	P,H;B	H,80a;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),F;A	72a,H;A	56a,G;A	G,(F)(H*1);B	80a,H;A	52a,G;A	G,(F)(H*1)
A	l1+12(FP),H
A	76a,G;B	88a,S;a7:Q	D,D;a8:L	D,D;T	aa;a9:A(F)(S*1),J;A(J)(F*1),J;R(F)(G*1),J;A	J,J;A	H,M;AG$16,H;Q	M,H;r$-16711936,H;v$8,H;AG$24,M;Q	M,H;A	H,(F)(J*1);R$4,(F)(G*1);Q	D,D;aa:
A D,r0+16(FP)
c

TEXT ·Fn26024(SB),$112-28
I
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),H
B	32(D),F;E	4(J),G;A(G)(F*1),M;K	M,$-9;w	a0;A$26,D;U	aa;a0:E	8(M),N;A	J,S;A(S)(F*1),P;E	4(P),V;A(V)(F*1),X;K	X,N;AO	a9;A	N,Z;r$1048575,N;E-1048576(N),d;Ag	d;L	N,N;A$0,N;u	d,N;A	N,d;At	N;K	N,Z;AO	a1;A$26,D;U	aa;a1:E(d)(M*1),J;E	8(J),J;R	d,M;K	X,J;Y	a7
B	D,m+0(FP)
B	H,l1+16(FP)
A	G,76a;B	S,88a;A	V,72a;K	M,$-8;T	a2;Q	M,M;Q	J,J;U	a6;a2:A	P,64a;A	J,68a;B D,(f);A J,8a;O ·gcasmFwdFn25953(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;L	D,D;T	a3
B	l1+16(FP),H
A	76a,G;B	88a,S;A$26,D;U	a8;a3:A	72a,G;A(G)(F*1),N;L	N,N;T	a4;A	64a,P;A	68a,M;A	D,J;B	H,D;U	a6;a4:A	68a,M;K	N,M;A	M,S;Au	N,S;L	S,S;T	a5;A	64a,P;A	D,J;B	H,D;U	a6;a5:A	D,60a;B	F,96a;A	64a,G;A	G,G;A(G)(F*1),F;A	D,J;A	S,M;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB)
B	m+0(FP),D
A	64a,P;B	96a,F;A	68a,M;A	60a,J;a6:A	M,56a;A	J,52a;A	P,H;B	H,80a;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),F;A	72a,H;A	56a,G;A	G,(F)(H*1);B	80a,H;A	52a,G;A	G,(F)(H*1)
B	l1+16(FP),H
A	76a,G;B	88a,S;a7:Q	D,D;a8:L	D,D;T	aa;a9:A(F)(S*1),J;A(J)(F*1),J;R(F)(G*1),J;A	J,J;B	H,M;s$56,H;B	M,N;r$65280,M;s$40,M;ORQ	H,M;B	N,H;r$16711680,N;s$24,N;A$4278190080,S;ANDQ	H,S;s$8,S;ORQ	N,S;ORQ	M,S;B	H,M;AU$8,H;A$4278190080,N;ANDQ	N,H;B	M,N;AU$24,M;r$16711680,M;ORQ	M,H;B	N,M;AU$40,N;r$65280,N;AU$56,M;ORQ	N,M;ORQ	H,M;ORQ	M,S;B	S,(F)(J*1);R$8,(F)(G*1);Q	D,D;aa:
A D,r0+24(FP)
c

TEXT ·Fn26214(SB),$80-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;A	M,N;A(N)(F*1),S;L	S,S;T	a3
A	H,l1+12(FP)
A	G,l3+20(FP)
B	·_consts+1472(SB),S;R	J,S;A(S)(F*1),S;A	S,P;g	P,$2147418093;w	a0;Q	M,M;U	a2;a0:B	N,64a;E	19(S),J;B D,(f);A J,8a;O ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;L	D,D;T	a1;B	H,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
B	64a,N;Q	M,M;U	a2;a1:E	19(D),N;r$-16,N;E-4(N),S;A	S,S;A	D,(F)(S*1);B	H,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	N,M;B	64a,N;a2:A	M,(F)(N*1);L	M,M;T	a3;E	44(J),N;A(F)(N*1),J;A$2,H;A$8863582,M;Q	G,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn26098(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
a3:E	14172(J),M;U	a6;a4:
c
a5:R$4,H;R$4,M;z	G;a6:L	G,G;Y	a8;A	H,N;A(F)(N*1),S;L	S,S;T	a5;A	G,52a;B	N,64a;A	M,56a;A	H,60a;A	M,G;A(F)(G*1),H;A$8,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26111(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	64a,M;A	D,(G)(M*1);L	D,D;Y	a7;B	F,D;A	60a,H
A	l0+8(FP),J
A	56a,M;B	G,F;A	52a,G;U	a5;a7:
A	l0+8(FP),N
R$44,N;A(N)(G*1),J;B	F,D;A$2,H;A$9160231,M;Q	G,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn26098(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F;A	60a,H
A	l0+8(FP),J
A	52a,G;A	56a,M;U	a5;a8:
c

TEXT ·Fn26323(SB),$0-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),D;Q	F,F;U	a1;a0:E(S)(H*4),J;R$64,M;R$2,F;a1:K	N,F;w	a4;A	J,S;Q	P,P;U	a3;a2:E(J)(H*2),V;A	V,V;l(V)(D*1),V;E	2(J),X;A	X,X;l(X)(D*1),X;A	J,Z;l(Z)(D*1),Z;E(J)(H*2),d;E	2(d),d;A	d,d;l(d)(D*1),d;R	Z,X;R	X,V;R	d,V;R	V,V;E(M)(P*1),X;A	X,X;AI	V,(D)(X*1);R$4,J;R$2,P;a3:K	G,P;Ad	a2;U	a0;a4:
c

TEXT ·Fn26372(SB),$72-40
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
B	32(D),F;Q	X,X;Q	Z,Z;U	a1;a0:E(N)(X*1),d;A	d,d;W(d)(F*1),d;R	d,Z;q	X;a1:K	M,X;T	a0;A	G,N;U	a3;a2:A	S,X;W(X)(F*1),X;R	X,Z;q	S;z	G;a3:L	G,G;T	a2
B	D,m+0(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	N,60a
A	P,l6+32(FP)
A	V,l7+36(FP)
A	Z,56a;A	N,F;U	a5;a4:R	H,J;z	N;a5:L	N,N;Y	a6;L	M,M;Y	a4;A	J,52a;A	N,48a;R	M,F;v$1,F;E(F)(Z*1),H;C	P,F;A	H,G;B	F,H;v	H,G;AE	V,G;v$16,G;A	G,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB)
B	m+0(FP),D
A	l1+12(FP),H
A	60a,F;A	52a,J
A	l2+16(FP),M
A	48a,N
A	l6+32(FP),P
A	l7+36(FP),V
A	56a,Z;U	a4;a6:
c

TEXT ·Fn26519(SB),$0-32
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(D),D;E(S)(G*1),F;E-1(F),F;A	F,F;W(D)(F*1),F;Q	S,S;U	a1;a0:R	H,J;q	S;a1:K	G,S;Y	a4;E(G)(S*1),P;E	24792236(P),P;A	P,P;W(D)(P*1),P;Q	V,V;U	a3;a2:E(V)(N*1),X;A	X,X;W(D)(X*1),X;AE	P,X;A	P,Z;Ag	Z;W	R13B,Z;AE	F,Z;E(Z)(X*1),X;E	128(X),X;v$8,X;E(V)(J*1),Z;A	Z,Z;AB	R12B,(D)(Z*1);q	V;a3:K	M,V;T	a2;U	a0;a4:
c

TEXT ·Fn26685(SB),$24-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;A	G,D;Q	S,S;U	a1;a0:A	N,P;l(F)(P*1),P;R	P,S;R$2,N;z	G;a1:L	G,G;T	a0;A	D,G;v$1,D;R	S,D;L	G,G;T	a2
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,4a;B	F,8a;A	D,0a;O Hp1(SB);A	4a,D;L	D,D
A	l1+12(FP),H
B	8a,F
A	l0+8(FP),J
A	D,G
A	l2+16(FP),M
A	0a,D;a2:Y	a8;B	F,N;Q	F,F;DIVL	G;Q	F,F;U	a4;a3:E(J)(H*2),J;q	F;a4:K	G,F;Y	a7;Q	S,S;U	a6;a5:E(S)(J*1),P;A	P,P;AI	D,(N)(P*1);R$2,S;a6:E(M)(M*1),P;K	S,P;T	a5;U	a3;a7:
c
a8:O	Tdiv(SB);AK	D,D

TEXT ·Fn26725(SB),$24-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;A	M,D;Q	S,S;U	a1;a0:A	N,P;l(F)(P*1),P;R	P,S;R$2,N;z	M;a1:L	M,M;T	a0;A	D,M;v$1,D;R	S,D;L	M,M;T	a2
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,4a
A	G,l3+20(FP)
B	F,8a;A	D,0a;O Hp1(SB);A	4a,D;L	D,D
A	l1+12(FP),H
B	8a,F
A	l0+8(FP),J
A	l3+20(FP),G
A	D,M;A	0a,D;a2:Y	a8;B	F,N;Q	F,F;DIVL	M;Q	F,F;U	a4;a3:E(J)(H*2),J;q	F;a4:K	G,F;Y	a7;Q	S,S;U	a6;a5:E(S)(J*1),P;A	P,P;AI	D,(N)(P*1);R$2,S;a6:E(M)(M*1),P;K	S,P;T	a5;U	a3;a7:
c
a8:O	Tdiv(SB);AK	D,D

TEXT ·Fn2676(SB),$0-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;L	M,M;Y	a0;A	M,S;A$0,(F)(S*1);a0:L	G,G;Y	a1;A	G,S;A$0,(F)(S*1);a1:L	N,N;Y	a2;A	N,S;A$0,(F)(S*1);a2:L	J,J;Y	a4;A	J,J;A(J)(F*1),J;L	J,J;Y	a3;L	H,H;T	ad;L	M,M;U	a6;a3:A$-6,D;U	a5;a4:A$-6,D;a5:
A D,r0+32(FP)
c
a6:Y	a7;A	J,H;A(H)(F*1),H;A	M,M;A	H,(F)(M*1);L	G,G;U	a8;a7:L	G,G;a8:Y	a9;E	4(J),H;A(H)(F*1),H;A	G,G;A	H,(F)(G*1);L	N,N;U	aa;a9:L	N,N;aa:T	ab;Q	D,D;U	a5;ab:E	8(J),H;A(H)(F*1),H;A	N,J;A	H,(F)(J*1);Q	D,D;U	a5;ac:z	H;ad:R$12,J;A(J)(F*1),J;L	J,J;Y	ae;K	H,$1;T	ac;L	M,M;U	a6;ae:A$-6,D;U	a5

TEXT ·Fn26818(SB),$16-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
k	G,M;A	M,F;Ak$31,M;A	G,X;k	N,G;A	G,Z;Ak$31,G;A	P,d;k	S,P;A	P,D;Ak$31,P;k	d,V;A	V,4a;Ak$31,V;k	d,X;A	X,d;Ak$31,X;k	S,N;A	N,S;Ak$31,N;Q	M,F;k	M,F;Q	G,Z;k	G,Z;Q	P,D;k	P,D;A	4a,G;Q	V,G;k	V,G;Q	X,d;k	X,d;v$1,d;Q	N,S;k	N,S;E(d)(S*2),M;K	J,F;BD	DL;W	DL,F;K	J,Z;BD	R8B;W	R8B,N;r	N,F;K	J,D;BD	R8B;W	R8B,D;r	F,D;K	J,G;BD	DL;W	DL,F;r	F,D;K	H,M;BD	CL;W	CL,H;r	H,D;Ag	D
A D,r0+40(FP)
c

TEXT ·Fn26834(SB),$184-32
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(D),F;E(H)(H*1),P;A	P,68a;Q	V,V;U	a1;a0:A	G,72a;A	108a,J;k	G,J;B	F,D
A	l5+28(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26837(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;C	D,M;B	152a,N;j	N,M;B	136a,N;AI	M,(G)(N*1);A	112a,G;A	72a,M;E(M)(G*1),J;B	F,D
A	l5+28(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26837(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;C	D,M;B	152a,N;j	N,M;B	168a,N;AI	M,(G)(N*1);A	76a,V;R$2,V;B	F,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
A	l5+28(FP),S
A	68a,P;B	G,F
A	l3+20(FP),G
a1:K	V,$8;Y	a3;A	V,76a;A	G,G;W(F)(G*1),G;A	M,M;W(F)(M*1),M;A	H,X;y$2,H;A	J,Z;k	H,J;E(V)(J*1),d;A	Z,H;k	P,Z;E(V)(Z*1),P;A	P,P;B	P,144a;l(F)(P*1),P;E(V)(H*1),Z;E(H)(X*2),X;R	X,V;A	V,V;B	V,136a;l(F)(V*1),V;A	V,116a;E-8(S),X;C	X,H;y	H,G;A	G,60a;A	N,N;W(F)(N*1),N;A	d,X;B	X,168a;l(F)(X*1),X;A	X,132a;A	X,d;k	V,X;A	X,J;Ak$31,X;k	P,d;A	d,64a;Ak$31,d;A$128,S;y	H,S;A	S,80a;A	132a,G;k	S,G;k	S,V;y	H,N;A	N,56a;A	Z,Z;B	Z,160a;l(F)(Z*1),F;k	F,P;A	P,Z;Ak$31,P;A	116a,N;k	F,N;A	N,F;Ak$31,N;Q	X,J;k	X,J;v$1,J;Q	P,Z;k	P,Z;E(J)(Z*2),P;A	P,128a;y	H,M;A	64a,P;Q	d,P;k	d,P;A	P,124a;Q	N,F;k	N,F;A	F,120a;C	S,F;B	F,152a;A	60a,F;AR	F,F;A	F,52a;AR	G,J;A	J,112a;AR	V,F;A	F,108a;A	J,G;k	F,G;A	56a,F;AR	F,F;A	F,104a;AR	M,F;A	F,40a;A	G,J
A	l5+28(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26837(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;B	144a,M;l(G)(M*1),M;A	132a,N;k	M,N;A	N,S;Ak$31,N;B	160a,P;l(P)(G*1),G;A	116a,P;k	G,P;A	P,V;Ak$31,P;Q	N,S;k	N,S;Q	P,V;k	P,V;A	80a,N;k	N,G;k	N,M;AR	G,G;A	G,100a;AR	M,M;A	M,96a;k	M,G;E(G)(G*2),G;A	104a,M;K	M,S;SETGE	R8B;W	R8B,N;A	N,48a;K	M,V;SETGE	DIB;W	DIB,M;A	M,44a;A	128a,S;A	40a,P;K	S,P;SETLE	R9B;W	R9B,S;A	52a,P;A	124a,V;K	P,V;SETGE	R11B;W	R11B,V;A	120a,X;K	P,X;SETGE	R10B;W	R10B,P;r	P,V;r	S,V;Ag	V;A	V,116a;L	N,M;A$0,M;u	M,D;E(D)(G*1),J;B	F,D
A	l5+28(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26837(SB);C 16a,D;A	116a,J;r	D,J;E	4(J),F;E	3(J),G;A	G,116a
B	m+0(FP),D
A	F,J
A	l5+28(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26837(SB);C 16a,D;A	D,88a
B	m+0(FP),D
A	116a,J
A	l5+28(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26837(SB);C 16a,D;A	D,84a;A	88a,F;Ak$3,F;A	F,92a;A	100a,J;k	F,J
B	m+0(FP),D
A	l5+28(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26837(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;C	D,M;B	152a,N;j	N,M;B	160a,N;AI	M,(G)(N*1);A	84a,G;Ak$3,G;A	96a,M;E(G)(M*1),J;B	F,D
A	l5+28(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26837(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;C	D,M;B	152a,N;j	N,M;B	144a,S;AI	M,(G)(S*1);A	48a,G;A	44a,M;L	G,M;Y	a2;A	92a,G;q	G;Ak$1,G;U	a0;a2:Q	G,G;U	a0;a3:
c

TEXT ·Fn26890(SB),$0-32
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(D),D;L	N,N;A$0,F;AM	N,F;L	S,S;A$0,N;AM	S,N;Q	S,S;U	a1;a0:E(V)(H*2),J;E(X)(G*2),M;q	S;A	P,N;a1:K	S,F;Y	a4;A	N,P;A	J,V;A	M,X;U	a3;a2:A	M,Z;l(D)(Z*1),Z;A	J,d;AI	Z,(D)(d*1);R$2,M;z	N;R$2,J;a3:L	N,N;T	a2;U	a0;a4:
c

TEXT ·Fn26891(SB),$160-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;E	480(H),X;B	·_consts+1480(SB),Z;R	H,Z;A(Z)(F*1),Z;E	28(Z),d;R$77,Z;W(Z)(F*1),Z;A(X)(F*1),X;A	X,112a;W(d)(F*1),d;A	d,140a;E	24(M),G;E	40(J),N;L	Z,Z;A$3,Z;A	X,S;A$1,X;u	X,Z;K	Z,$3;A$3,X;CMOVLGE	X,Z;A	Z,124a;Q	P,P;U	a1;a0:A	N,X;A(F)(X*1),M;E-4(G),X;A	X,X;A(F)(X*1),X;A	G,Z;A(F)(Z*1),Z;E	4(G),H;R$1336,G;A	G,136a;E	1(P),G;A	G,132a;E	4(N),G;A	G,120a;L	P,P;BF	SIB;W	SIB,G;E(J)(G*4),N;E	16(N),N;A	N,N;A(F)(N*1),N;E(J)(G*4),S;E	24(S),S;A	S,S;A(F)(S*1),S;E(J)(G*4),J;E	32(J),J;A	J,J;A(F)(J*1),F;A$0,56a;A	X,60a;A	Z,64a;A	H,J;A	d,H;A	N,G;A	S,N;A	F,S;Q	P,P;A	P,V;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;A 56a,X;A X,40a;A 60a,X;A X,44a;A 64a,X;A X,48a;O ·gcasmFwdFn26793(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),M
A	112a,S;A	124a,Z;A	140a,d;A	132a,P;A	136a,G;A	120a,N;a1:K	P,Z;T	a0;B	F,144a;E	15(S),D;A$16,J;A D,(f);A J,4a;O Hp219(SB);C 8a,D;L	D,D;A$0,V;AM	D,V;A	V,116a;Q	D,D;B	144a,H;U	a3;a2:B	32(D),H;A	128a,F;q	F;A	116a,V;A	F,D;a3:K	D,V;Y	a4;A	D,128a;B	·_consts+1488(SB),F
A	l1+12(FP),M
R	M,F;A(H)(F*1),N;E	14156(M),F;E	14144(M),G;A	M,J
A	l2+16(FP),H
A	F,M;A	D,S;A$17315,P;Q	V,V
B	m+0(FP),D
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn26888(SB)
B	m+0(FP),D
K	40(D),$0;Y	a2
c
a4:
c

TEXT ·Fn27159(SB),$96-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;B	·_consts+1496(SB),S;R	J,S;W(S)(F*1),S;L	S,S;Y	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
E	484(J),S;E	4(H),P;E	480(J),V;A	H,X;A(S)(F*1),S;A	S,84a;A(P)(F*1),S;A	S,68a;A(V)(F*1),S;A	S,56a;A(X)(F*1),F;A	F,64a;A	G,M;A	N,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn27179(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a0;A	D,60a;B	32(F),G
A	l0+8(FP),N
R$216,N;A(N)(G*1),N;R$80,N;A	84a,S;A	68a,P;A	S,V;k	P,S;B	·_consts+1504(SB),X
A	l2+16(FP),Z
R	Z,X;W(X)(G*1),M;A	56a,X;A	64a,d;k	d,X;B	·_consts+1512(SB),H;R	H,Z;W(Z)(G*1),Z;AE	V,d;R	d,P;R(G)(N*1),P;K	M,S;AM	S,M;A	M,80a;K	Z,X;AM	X,Z;L	Z,Z;A$0,G;AM	Z,G;U	a3;a0:Q	D,D
A D,r0+32(FP)
c
a1:Q	D,D
A D,r0+32(FP)
c
a2:R	V,P;z	G;a3:L	G,G;Y	a4;L	M,M;Y	a2;A	P,76a;A	G,72a;W	AL,H;B	F,D;A	P,J;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);A	60a,D
B	m+0(FP),F
A	72a,G;A	80a,M;A	76a,P;A	84a,V;U	a2;a4:
A D,r0+32(FP)
c

TEXT ·Fn27181(SB),$96-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(D),F;B	·_consts+1480(SB),P;R	J,P;A(P)(F*1),P;E	32(P),V;A(V)(F*1),V;z	V;AY	S,N;A	G,S;W(S)(F*1),S;R$28,P;W(P)(F*1),P;r	N,V;K	P,S;T	a0;R$132,G;W(G)(F*1),F;L	F,F;T	a2;L	V,V;Y	a1;U	a2;a0:L	V,V;T	a2;a1:
B	D,m+0(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
E	8(H),J;A	J,84a;A	M,H;A$4,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn27039(SB);C 24a,D
B	m+0(FP),F
B	32(F),G
A	l1+12(FP),J
E	32(J),N;W(N)(G*1),N;L	N,N;Y	a3
A	l2+16(FP),M
E	8(M),N;A	N,N;l(N)(G*1),S;A	S,P;v$4,S;R$5,S;Q	H,H;U	aa;a2:Q	D,D
A D,r0+32(FP)
c
a3:K	D,$3;Af	a4;A$3,D;Q	H,H;U	a6;a4:L	D,D;Y	a2;A	D,80a;B	F,D;A	84a,J;B D,(f);A J,8a;O ·gcasmFwdFn27037(SB);C 16a,D;A	80a,H;A	H,F;Ag	H;L	D,D;u	H,F;A	F,D
A D,r0+32(FP)
c
a5:A	D,72a;A	H,68a;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn27066(SB);C 16a,D;A	68a,H;C	H,H;A	72a,F;z	F;C	F,G;B	H,J;B	G,H;y	H,D;C	D,H;ORQ	J,H
A	l1+12(FP),J
A	F,D
B	m+0(FP),F
a6:L	D,D;AS	a5;E	1(H),G;A	G,56a;A	G,D;Q	H,H;U	a8;a7:A	G,64a;A	H,60a;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn27066(SB);C 16a,D;A	60a,H;C	H,H;A	64a,G;z	G;C	G,F;B	H,J;B	F,H;y	H,D;C	D,H;ORQ	J,H;A	56a,D
B	m+0(FP),F
A	l1+12(FP),J
a8:L	G,G;AS	a7;C	H,G;C	D,H;A$1,M;y	H,M;C	M,M;AJ(G)(M*1),D;q	D;U	a4;a9:E	1(X),H;R$2,M;aa:A	M,V;AA	AL,X;l(V)(G*1),Z;K	H,X;AD	ab;A	H,76a;E-32768(Z),X;Ag	X;C	S,d;B	d,H;Ak	H,X;R	Z,X;A	X,d;A	76a,X;U	ac;ab:C	S,d;A	H,X;B	d,H;A	Z,d;v	H,Z;k	Z,d;ac:AI	d,(G)(V*1);K	X,$2;T	a9;l(N)(G*1),M;K	P,$32;SETCS	R9B;W	R9B,S;R	S,M;AI	M,(G)(N*1);U	a3

TEXT ·Fn27375(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	H,H;A(H)(F*1),H;A	H,G;A(G)(F*1),G;L	G,G;AD	a0;A$8,D;U	a6;a0:R$4,H;A(H)(F*1),H;L	H,H;AD	a1;A$8,D;U	a6;a1:R$2824,J;A(J)(F*1),J;B	·_consts+1520(SB),M;R	J,M;A(M)(F*1),M;K	M,G;AS	a2;A$8,D;U	a6;a2:B	·_consts+1528(SB),M;R	J,M;A(M)(F*1),M;K	M,H;AS	a3;A$8,D;U	a6;a3:R$228,J;A(J)(F*1),J;B	·_consts+1536(SB),M;R	J,M;A(M)(F*1),M;K	M,G;AS	a4;A$8,D;U	a6;a4:B	·_consts+1544(SB),M;R	J,M;A(M)(F*1),M;K	M,H;AS	a5;A$8,D;U	a6;a5:B	·_consts+1552(SB),M;R	J,M;A	H,(F)(M*1);B	·_consts+1560(SB),M;R	J,M;A	G,(F)(M*1);B	·_consts+1568(SB),M;R	J,M;A	H,(F)(M*1);B	·_consts+1576(SB),H;R	J,H;A	G,(F)(H*1);Q	D,D;a6:
A D,r0+16(FP)
c

TEXT ·Fn27393(SB),$144-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	2824(J),G;A(G)(F*1),G;E	228(G),M;A(M)(F*1),M;B	·_consts+1584(SB),N;R	M,N;A(N)(F*1),N;L	N,N;Y	a0;Q	N,N;U	a4;a0:A	M,N;B	·_consts+1592(SB),S;R(F)(N*1),S;A	S,N;A(N)(F*1),N;L	N,N;Y	a1;B	·_consts+1600(SB),N;R	M,N;W(F)(N*1),N;K	N,$1;Y	a1;Q	N,N;U	a4;a1:B	·_consts+1608(SB),N;R	M,N;A(N)(F*1),N;L	N,N;Y	a2;Q	N,N;U	a4;a2:B	·_consts+1600(SB),N;R	M,N;W(F)(N*1),N;K	N,$1;T	a3;A$1,N;U	a4;a3:B	·_consts+1536(SB),N;R	M,N;A(F)(N*1),N;K	N,$1;BF	R8B;W	R8B,N;a4:L	N,N;T	a5;A$8,D;U	aw;a5:B	·_consts+1616(SB),N;R	M,N;A(N)(F*1),N;K	N,$1;Y	a6;A$8,D;U	aw;a6:A	M,N;B	·_consts+1624(SB),S;R(F)(N*1),S;A	S,S;A(S)(F*1),S;L	S,S;Y	a7;A$8,D;U	aw;a7:E	208(G),S;A(S)(F*1),S;K	S,$1;Y	a8;A$8,D;U	aw;a8:E	232(G),S;A(S)(F*1),S;L	S,S;Y	a9;A$8,D;U	aw;a9:
B	D,m+0(FP)
B	F,128a;A	G,64a;A	M,68a;B	N,120a;A	H,H;A(H)(F*1),H;E	308(J),G;A	H,(F)(G*1);B	·_consts+1632(SB),G;R	M,G;Ac$1000,H,H;C	H,H;B	H,(F)(G*1);B	·_consts+1632(SB),H;R	M,H;B(F)(H*1),D;B	D,96a;B	·_consts+1640(SB),H;R	M,H;B(H)(F*1),H;AP	H,D;A$1000,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;B	·_consts+1648(SB),H;A	64a,F;R	F,H;B	128a,G;B	D,(G)(H*1);B	·_consts+1656(SB),H;A	68a,M;R	M,H;B	·_consts+1664(SB),N;R	M,N;B(N)(G*1),D;B(H)(G*1),H;B	H,112a;AV	D,D;T	aa;B	96a,D;A$8,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;U	ab;aa:B	96a,H;AP	H,D;A$1000,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;ab:B	·_consts+1672(SB),H;A	64a,F;R	F,H;B	128a,G;B	D,(G)(H*1);B	112a,D;AV	D,D;T	ac;B	96a,D;A$8,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;U	ad;ac:B	96a,H;AP	H,D;A$1000,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;ad:B	·_consts+1680(SB),F;A	64a,G;R	G,F;B	128a,M;B	D,(M)(F*1);B	·_consts+1688(SB),F;R	G,F;B(F)(M*1),N;g	D,N;B	D,S;CMOVQGT	N,D;B	D,(M)(F*1);B	·_consts+1696(SB),F;R	G,F;B(F)(M*1),G;g	S,G;CMOVQGT	G,S;B	S,(M)(F*1);B	·_consts+1704(SB),F;A	68a,G;R	G,F;AF(M)(F*1),X0;AF	·gcf64_3fb999999999999a(SB),X1;AQ	X0,X1;w	ae;AF	·gcf64_403e000000000000(SB),X0;ae:AF	X0,(M)(F*1);B	·_consts+1712(SB),F;R	G,F;A(F)(M*1),J;B	·_consts+1720(SB),F;R	G,F;A(F)(M*1),H
B	m+0(FP),D
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn26207(SB);C 16a,D;A	D,72a
B	m+0(FP),D
B	32(D),F;B	·_consts+1728(SB),G;A	68a,M;R	M,G;A(G)(F*1),G;A	G,56a;B	·_consts+1736(SB),N;R	M,N;A	G,(F)(N*1);B	·_consts+1632(SB),G;R	M,G;B(G)(F*1),G;B	·_consts+1704(SB),N;R	N,M;AF(F)(M*1),X0;AF	X0,88a;Aj	X1,X1;As	G,X1;DIVSD	X0,X1;MOVUPS	X1,X0;B D,(f);AF X0,8a;O ·gcasmFwdFn37889(SB);AF 16a,X0;AF	·gcf64_41dfffffffc00000(SB),X1;AQ	X1,X0;AH	af;AF	·gcf64_41dfffffffc00000(SB),X0;af:AQ	X0,X0;T	ag;JPC	ah;ag:Q	H,H;U	ak;ah:AF	·gcf64_c1e0000000000000(SB),X1;AQ	X0,X1;AH	ai;A$-2147483648,H;U	ak;ai:AF	·gcf64_41e0000000000000(SB),X1;AQ	X1,X0;AH	aj;A$2147483647,H;U	ak;aj:Az	X0,H;ak:
B	m+0(FP),F
B	32(F),F;B	F,128a;B	·_consts+1744(SB),G;A	68a,M;R	M,G;A	H,(F)(G*1);B	·_consts+1752(SB),G;R	M,G;j	G,F;C(F),D;A	72a,F;Ac$250,F,F;A	F,84a;C	H,H;B	H,104a;AP	H,D;A$100,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;B	·_consts+1760(SB),H;A	68a,F;R	F,H;g	D,$2147483647;A$2147483647,G;BE	G,D;K	D,$200;A$200,G;Ar	G,D;B	128a,G;A	D,(G)(H*1);B	·_consts+1768(SB),H;R	F,H;j	G,H;C(H),D;B	104a,H;AP	H,D;A$100,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;B	·_consts+1776(SB),H;A	68a,J;R	J,H;g	D,$2147483647;A$2147483647,F;BE	F,D;A	84a,F;K	D,F;Aa	F,D;K	D,$2025000;A$2025000,F;Ar	F,D;B	128a,F;A	D,(F)(H*1);B	·_consts+1784(SB),H;R	J,H;A(H)(F*1),H;L	H,H;T	al;B	·_consts+1832(SB),G;R	J,G;A(G)(F*1),G;B	·_consts+1840(SB),M;R	J,M;A(M)(F*1),H
B	m+0(FP),D
A	G,J;AF	88a,X0;B D,(f);A J,8a;A H,12a;AF X0,16a;O ·gcasmFwdFn29488(SB);C 24a,D
B	m+0(FP),F
B	32(F),G;A	68a,J;B	G,F;A	D,H;al:A	56a,G;L	G,G;T	ar;AF	88a,X0;AF	·gcf64_3fe8000000000000(SB),X1;MULSD	X1,X0;AQ	X0,X0;T	am;JPC	an;am:Q	G,G;U	aq;an:AF	·gcf64_c1e0000000000000(SB),X1;AQ	X0,X1;AH	ao;A$-2147483648,G;U	aq;ao:AF	·gcf64_41e0000000000000(SB),X1;AQ	X1,X0;AH	ap;A$2147483647,G;U	aq;ap:Az	X0,G;aq:B	·_consts+1736(SB),M;R	J,M;K	G,$32;A$32,N;CMOVLGE	N,G;A	G,S;r$1,G;R	G,S;K	H,S;A	H,G;Aa	S,G;K	G,$32;Ar	N,G;A	G,(F)(M*1);ar:B	·_consts+1592(SB),M;B	120a,N;R(F)(N*1),M;A	M,M;A(F)(M*1),M;B	·_consts+1792(SB),S;R	J,S;E	1(G),P;L	M,M;A$250,M;u	P,M;A	M,(F)(S*1);K	G,M;AW	as;B	·_consts+1736(SB),S;R	J,S;A	M,(F)(S*1);U	at;as:A	G,M;at:B	·_consts+1800(SB),G;R	J,G;K	M,H;AM	H,M;A	M,(F)(G*1);B	·_consts+1808(SB),H;R	J,H;A(F)(H*1),H;B	·_consts+1536(SB),G;R	J,G;A(F)(G*1),G;K	G,H;AO	av;A(F)(N*1),H;B	·_consts+1624(SB),G;R	H,G;A(F)(G*1),G;L	G,G;Y	au
B	m+0(FP),D
B D,(f);A J,8a;O ·gcasmFwdFn29684(SB);U	av;au:A	H,60a;B	F,128a;B	·_consts+1816(SB),H;R	J,H;A(F)(H*1),H;Ak$1,H;A	H,80a;B	·_consts+1744(SB),H;R	J,H;A(F)(H*1),D;A	D,76a;A$3,J;A D,(f);A J,4a;O Hp219(SB);C 8a,D;A	80a,H;K	D,H;SETLE	DL;W	DL,F;A	76a,G;K	G,H;SETGE	CL;W	CL,H;L	F,H;T	av;B	·_consts+1824(SB),H;A	68a,F;R	F,H;B	128a,F;B$0,(F)(H*1);B	·_consts+1672(SB),H;A	60a,J;R	J,H;B(F)(H*1),H;B	·_consts+1688(SB),G;R	J,G;B	H,(F)(G*1);B	·_consts+1696(SB),G;R	G,J;B	H,(F)(J*1);av:Q	D,D;aw:
A D,r0+16(FP)
c

TEXT ·Fn274(SB),$88-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a3;E	16(J),G;A(G)(F*1),G;E-20(G),M;A	M,M;A(M)(F*1),N;L	N,N;Y	a2
A	H,l1+12(FP)
B	M,64a;R$-28,G;A	G,G;A(G)(F*1),F;A	H,J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11547(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),H
A	l1+12(FP),F
A	F,F;A(F)(H*1),H;A	H,52a;B D,(f);O ·gcasmFwdFn368(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a4;A	52a,F;R$-8,F;B	32(H),G;B	G,72a;A	F,F;B	F,56a;A	D,(G)(F*1);B	64a,F;A(F)(G*1),F;A	D,J;A$224,M;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);B	72a,F;B	64a,G;A(G)(F*1),N;E	60(N),S;A(S)(F*1),J;L	J,J;T	a0;B	56a,H;B	F,G;U	a1;a0:
B	m+0(FP),D
B D,(f);A J,8a;O ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;B	32(H),G;B	56a,H;A(H)(G*1),F;R$60,F;A	D,(G)(F*1);B	64a,D;A(D)(G*1),N;a1:E	64(N),D;A(D)(G*1),D;L	D,D;Y	a2;A(G)(H*1),H;R$64,H;A	D,(G)(H*1);a2:
c
a3:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:
c
a5:
c

TEXT ·Fn27433(SB),$0-32
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(D),D;L	G,G;A$0,F;AM	G,F;L	N,N;A$0,G;AM	N,G;Q	N,N;U	a1;a0:C	S,H;AR	Z,Z;Ak	H,Z;AI	Z,(D)(P*1);E	1(X),H;q	N;A	V,G;a1:K	N,F;Y	a4;E(J)(N*2),P;A	P,P;AI$0,(D)(P*1);A	G,V;A	H,X;Q	Z,Z;U	a3;a2:A	H,d;W(D)(d*1),d;R	d,Z;AI	Z,(D)(P*1);R	M,H;z	G;a3:L	G,G;T	a2;U	a0;a4:
c

TEXT ·Fn27596(SB),$16-40
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
B	32(D),D;L	J,J;A$0,F;AM	J,F;A	F,4a;L	H,H;A$0,J;AM	H,J;Q	H,H;U	a1;a0:E(X)(G*2),M;R	S,N;R	V,P;q	H;a1:K	H,F;Y	a4;A	M,X;Q	Z,Z;U	a3;a2:E(Z)(N*1),d;A	d,d;W(d)(D*1),d;E(Z)(P*1),F;A	F,F;W(F)(D*1),F;k	F,d;A	M,F;AI	d,(D)(F*1);q	Z;R$2,M;A	4a,F;a3:K	Z,J;T	a2;U	a0;a4:
c

TEXT ·Fn27599(SB),$168-40
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
B	32(D),F;B	·_consts+1848(SB),X;E(X)(S*4),X;A	X,X;A(X)(F*1),X;A	X,156a;B	·_consts+1856(SB),Z;E(Z)(S*4),Z;A	Z,Z;A(Z)(F*1),Z;A	Z,152a;E(H)(H*8),d;E(J)(d*8),S;A	S,S;A(S)(F*1),S;B	·_consts+1864(SB),D;R	M,D;W(F)(D*1),D;E(J)(d*8),X;E	24(X),X;A	X,X;A(X)(F*1),X;A	X,148a;E(J)(d*8),d;E	40(d),d;A	d,d;A(d)(F*1),d;Ac$1336,H,Z;E(Z)(J*1),X;E	252(X),X;A	X,X;A(X)(F*1),X;E(Z)(J*1),Z;E	268(Z),Z;A	Z,Z;A(Z)(F*1),F;A	F,72a;A	H,76a;A	M,80a;A	G,84a;A	N,88a;A	P,92a;A	V,96a;A	D,Z;AE	N,D;R	G,D;E(S)(D*8),D;A	d,P;AE	N,d;R	G,d;A	Z,H;A	148a,Z;E(Z)(d*4),S;AE	N,F;R	G,F;E(X)(F*4),V;A	152a,M;A	D,G;A	H,N
B	m+0(FP),D
A	156a,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;A 72a,X;A X,40a;A 76a,X;A X,44a;A 80a,X;A X,48a;A 84a,X;A X,52a;A 88a,X;A X,56a;A 92a,X;A X,60a;A 96a,X;A X,64a;O ·gcasmFwdFn27598(SB)
c

TEXT ·Fn27634(SB),$0-40
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
B	32(D),D;L	S,S;A$0,F;AM	S,F;L	N,N;A$0,S;AM	N,S;Q	N,N;Q	X,X;Q	Z,Z;U	a1;a0:R	H,J;R	G,M;q	N;a1:K	N,F;Y	a4;Q	d,d;U	a3;a2:E(d)(J*1),P;A	P,P;W(P)(D*1),P;E(d)(M*1),V;A	V,V;W(V)(D*1),V;k	V,P;A	P,V;AE	P,P;R	V,Z;R	P,X;q	d
A	l6+32(FP),P
A	l7+36(FP),V
a3:K	d,S;T	a2;U	a0;a4:A	V,H;A	Z,(D)(H*1);A	P,H;A	X,(D)(H*1)
c

TEXT ·Fn27639(SB),$128-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
A	80(D),F;A	F,100a;E-65792(F),X;A	X,92a;B	32(D),Z;A	X,80(D);E-33024(F),d;A	d,84a;B	D,112a;Q	D,D;A	D,80a;B	112a,D;U	a1;a0:E(H)(J*1),J;E-128(J),J;R$256,d;E	1(X),F;A	92a,X;A	F,80a;A	100a,F;a1:A	80a,X;K	X,$129;Y	a4;B	D,104a;Q	D,D;A	D,88a;B	104a,D;U	a3;a2:B	·_consts+1872(SB),N;E(N)(M*2),N;A	N,N;W(N)(Z*1),N;A	J,S;W(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(M*2),P;A	P,P;W(P)(Z*1),P;AE	N,S;E(d)(F*1),N;A	N,N;q	J;A	J,D;W(D)(Z*1),D;AE	P,D;E(S)(D*1),D;E	64(D),D;v$7,D;AI	D,(Z)(N*1);E	2(F),D;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	D,88a
B	m+0(FP),D
a3:A	88a,F;K	F,$256;T	a2;U	a0;a4:E-49408(F),X;A	84a,d;A	X,H;Q	J,J;U	a6;a5:k$-128,X;q	J;a6:K	J,$128;Y	a9;Q	M,M;U	a8;a7:A	d,F;l(F)(Z*1),F;B	·_consts+1872(SB),N;E(N)(G*2),N;A	N,N;W(N)(Z*1),N;E	256(d),S;A	S,S;l(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(G*2),P;A	P,P;W(P)(Z*1),P;AE	N,F;AE	P,S;E(S)(F*1),F;E	64(F),F;v$7,F;E(X)(M*1),N;A	N,N;AB	DL,(Z)(N*1);R$2,d;q	M;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
a8:K	M,$128;T	a7;U	a5;a9:A	92a,X;A	X,J;Q	G,G;U	ab;aa:k$-128,X;k$-128,V;k$-128,H;q	G;ab:K	G,$128;Y	ae;Q	M,M;U	ad;ac:E(M)(V*1),d;A	d,d;W(d)(Z*1),d;E(M)(H*1),F;A	F,F;W(F)(Z*1),F;E(d)(F*1),d;E	1(d),d;v$1,d;E(M)(X*1),F;A	F,F;AB	R15B,(Z)(F*1);q	M;A	100a,F;ad:K	M,$128;T	ac;U	aa;ae:A	80(D),V;A	V,96a;E-16(V),F;A	F,80(D);R$-4,V;A$128,H;A	N,M;A	S,G;A	H,N;A	H,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·Fn27634(SB)
B	m+0(FP),F
B	32(F),X;A	96a,Z;R$-4,Z;j	X,Z;C(Z),Z
A	l6+32(FP),d
A	d,d;A(X)(d*1),D;A	100a,X;A	X,80(F);AP	Z,Z;AU$14,Z;k	Z,D
A D,r0+40(FP)
c

TEXT ·Fn27643(SB),$128-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
A	80(D),F;A	F,100a;E-33024(F),X;A	X,92a;B	32(D),Z;A	X,80(D);E-16640(F),d;A	d,84a;B	D,112a;Q	D,D;A	D,80a;B	112a,D;U	a1;a0:E(H)(J*1),J;E-128(J),J;R$256,d;E	1(X),F;A	92a,X;A	F,80a;A	100a,F;a1:A	80a,X;K	X,$65;Y	a4;B	D,104a;Q	D,D;A	D,88a;B	104a,D;U	a3;a2:B	·_consts+1872(SB),N;E(N)(M*2),N;A	N,N;W(N)(Z*1),N;A	J,S;W(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(M*2),P;A	P,P;W(P)(Z*1),P;AE	N,S;E(d)(F*1),N;A	N,N;q	J;A	J,D;W(D)(Z*1),D;AE	P,D;E(S)(D*1),D;E	64(D),D;v$7,D;AI	D,(Z)(N*1);E	2(F),D;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	D,88a
B	m+0(FP),D
a3:A	88a,F;K	F,$256;T	a2;U	a0;a4:E-24832(F),X;A	84a,d;A	X,H;Q	J,J;U	a6;a5:k$-128,X;q	J;a6:K	J,$64;Y	a9;Q	M,M;U	a8;a7:A	d,F;l(F)(Z*1),F;B	·_consts+1872(SB),N;E(N)(G*2),N;A	N,N;W(N)(Z*1),N;E	256(d),S;A	S,S;l(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(G*2),P;A	P,P;W(P)(Z*1),P;AE	N,F;AE	P,S;E(S)(F*1),F;E	64(F),F;v$7,F;E(X)(M*1),N;A	N,N;AB	DL,(Z)(N*1);R$2,d;q	M;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
a8:K	M,$128;T	a7;U	a5;a9:A	92a,X;A	X,J;Q	G,G;U	ab;aa:k$-128,X;k$-128,V;k$-128,H;q	G;ab:K	G,$64;Y	ae;Q	M,M;U	ad;ac:E(M)(V*1),d;A	d,d;W(d)(Z*1),d;E(M)(H*1),F;A	F,F;W(F)(Z*1),F;E(d)(F*1),d;E	1(d),d;v$1,d;E(M)(X*1),F;A	F,F;AB	R15B,(Z)(F*1);q	M;A	100a,F;ad:K	M,$128;T	ac;U	aa;ae:A	80(D),V;A	V,96a;E-16(V),F;A	F,80(D);R$-4,V;A$128,H;A	N,M;A	S,G;A	H,N;A$64,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·Fn27634(SB)
B	m+0(FP),F
B	32(F),X;A	96a,Z;R$-4,Z;j	X,Z;C(Z),Z
A	l6+32(FP),d
A	d,d;A(X)(d*1),D;A	100a,X;A	X,80(F);AP	Z,Z;AU$13,Z;k	Z,D
A D,r0+40(FP)
c

TEXT ·Fn27646(SB),$128-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
A	80(D),F;A	F,100a;E-32896(F),X;A	X,92a;B	32(D),Z;A	X,80(D);E-16512(F),d;A	d,84a;B	D,112a;Q	D,D;A	D,80a;B	112a,D;U	a1;a0:E(H)(J*1),J;E-64(J),J;k$-128,d;E	1(X),F;A	92a,X;A	F,80a;A	100a,F;a1:A	80a,X;K	X,$129;Y	a4;B	D,104a;Q	D,D;A	D,88a;B	104a,D;U	a3;a2:B	·_consts+1872(SB),N;E(N)(M*2),N;A	N,N;W(N)(Z*1),N;A	J,S;W(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(M*2),P;A	P,P;W(P)(Z*1),P;AE	N,S;E(d)(F*1),N;A	N,N;q	J;A	J,D;W(D)(Z*1),D;AE	P,D;E(S)(D*1),D;E	64(D),D;v$7,D;AI	D,(Z)(N*1);E	2(F),D;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	D,88a
B	m+0(FP),D
a3:A	88a,F;K	F,$128;T	a2;U	a0;a4:E-24704(F),X;A	84a,d;A	X,H;Q	J,J;U	a6;a5:R$64,X;q	J;a6:K	J,$128;Y	a9;Q	M,M;U	a8;a7:A	d,F;l(F)(Z*1),F;B	·_consts+1872(SB),N;E(N)(G*2),N;A	N,N;W(N)(Z*1),N;E	128(d),S;A	S,S;l(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(G*2),P;A	P,P;W(P)(Z*1),P;AE	N,F;AE	P,S;E(S)(F*1),F;E	64(F),F;v$7,F;E(X)(M*1),N;A	N,N;AB	DL,(Z)(N*1);R$2,d;q	M;A	100a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
a8:K	M,$64;T	a7;U	a5;a9:A	92a,X;A	X,J;Q	G,G;U	ab;aa:R$64,X;R$64,V;R$64,H;q	G;ab:K	G,$128;Y	ae;Q	M,M;U	ad;ac:E(M)(V*1),d;A	d,d;W(d)(Z*1),d;E(M)(H*1),F;A	F,F;W(F)(Z*1),F;E(d)(F*1),d;E	1(d),d;v$1,d;E(M)(X*1),F;A	F,F;AB	R15B,(Z)(F*1);q	M;A	100a,F;ad:K	M,$64;T	ac;U	aa;ae:A	80(D),V;A	V,96a;E-16(V),F;A	F,80(D);R$-4,V;A$64,H;A	N,M;A	S,G;A	H,N;A$128,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·Fn27634(SB)
B	m+0(FP),F
B	32(F),X;A	96a,Z;R$-4,Z;j	X,Z;C(Z),Z
A	l6+32(FP),d
A	d,d;A(X)(d*1),D;A	100a,X;A	X,80(F);AP	Z,Z;AU$13,Z;k	Z,D
A D,r0+40(FP)
c

TEXT ·Fn27758(SB),$136-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
A	80(D),F;A	F,108a;E-12416(F),X;A	X,100a;B	32(D),Z;A	X,80(D);E(J)(J*1),d;E-4224(F),J;A	J,88a;B	D,120a;Q	D,D;A	D,84a;B	120a,D;U	a1;a0:E(d)(H*2),F;A	96a,d;E(F)(d*1),d;E-128(d),d;k$-128,J;E	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;K	X,$33;Y	a4;B	D,112a;A$64,D;A	D,80a;Q	D,D;A	D,96a;B	112a,D;U	a3;a2:B	·_consts+1872(SB),N;E(N)(M*2),N;A	N,N;W(N)(Z*1),N;A	96a,S;E(d)(S*1),P;A	P,P;l(Z)(P*1),P;B	·_consts+1880(SB),D;E(D)(M*2),D;A	D,D;W(D)(Z*1),D;E(d)(S*1),V;E	2(V),V;A	V,V;l(V)(Z*1),V;AE	N,P;AE	D,V;E(V)(P*1),D;E	64(D),D;v$7,D;E(S)(J*1),N;A	N,N;AI	D,(Z)(N*1);E	2(S),D;z	F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	l7+36(FP),V
A	F,80a;A	D,96a
B	m+0(FP),D
A	108a,F;a3:A	80a,F;L	F,F;T	a2;U	a0;a4:E-8320(F),X;A	88a,J;A	X,H;Q	M,M;U	a6;a5:A	92a,d;R	d,J;k$-128,X;q	M;a6:K	M,$32;Y	a9;A$64,d;Q	d,d;A	d,92a;A$64,d;U	a8;a7:B	·_consts+1872(SB),F;E(F)(G*2),F;A	F,F;W(F)(Z*1),F;A	92a,N;E(J)(N*1),S;A	S,S;l(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(G*2),P;A	P,P;W(P)(Z*1),P;E(J)(N*1),D;E	128(D),D;A	D,D;l(D)(Z*1),D;AE	F,S;AE	D,P;E(P)(S*1),D;E	64(D),D;v$7,D;E(N)(X*1),F;A	F,F;AI	D,(Z)(F*1);E	2(N),D;z	d;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	D,92a
B	m+0(FP),D
a8:L	d,d;T	a7;U	a5;a9:r$-2,H;E(V)(V*1),X;A	100a,J;A	J,d;r$-2,d;Q	G,G;U	ab;aa:k$-128,H;k$-128,X;k$-128,d;q	G;ab:K	G,$32;Y	ae;A$64,M;Q	V,V;U	ad;ac:E(V)(X*1),F;A	F,F;l(F)(Z*1),F;E(V)(H*1),N;A	N,N;l(Z)(N*1),N;E(F)(N*1),F;E	1(F),F;v$1,F;E(V)(d*1),N;A	N,N;AI	F,(Z)(N*1);R$2,V;z	M;A	108a,F
A	l4+24(FP),N
ad:L	M,M;T	ac;U	aa;ae:v$1,J;A	80(D),V;A	V,104a;E-16(V),F;A	F,80(D);R$-4,V;A$64,H;A	N,M;A	S,G;A	H,N;A$32,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;R$-4,Z;j	X,Z;C(Z),Z
A	l6+32(FP),d
A	d,d;A(X)(d*1),D;A	108a,X;A	X,80(F);AP	Z,Z;AU$11,Z;k	Z,D
A D,r0+40(FP)
c

TEXT ·Fn27759(SB),$136-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
A	80(D),F;A	F,108a;E-12416(F),X;A	X,100a;B	32(D),Z;A	X,80(D);E(J)(J*1),d;E-4224(F),J;A	J,88a;B	D,120a;Q	D,D;A	D,84a;B	120a,D;U	a1;a0:E(d)(H*2),F;A	96a,d;E(F)(d*1),d;E-128(d),d;k$-128,J;E	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;K	X,$33;Y	a4;B	D,112a;A$64,D;A	D,80a;Q	D,D;A	D,96a;B	112a,D;U	a3;a2:B	·_consts+1872(SB),N;E(N)(M*2),N;A	N,N;W(N)(Z*1),N;A	96a,S;E(d)(S*1),P;A	P,P;l(Z)(P*1),P;B	·_consts+1880(SB),D;E(D)(M*2),D;A	D,D;W(D)(Z*1),D;E(d)(S*1),V;E	2(V),V;A	V,V;l(V)(Z*1),V;AE	N,P;AE	D,V;E(V)(P*1),D;E	64(D),D;v$7,D;E(S)(J*1),N;A	N,N;AI	D,(Z)(N*1);E	2(S),D;z	F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	l7+36(FP),V
A	F,80a;A	D,96a
B	m+0(FP),D
A	108a,F;a3:A	80a,F;L	F,F;T	a2;U	a0;a4:E-8320(F),X;A	88a,J;A	X,H;Q	M,M;U	a6;a5:A	92a,d;R	d,J;k$-128,X;q	M;a6:K	M,$32;Y	a9;A$64,d;Q	d,d;A	d,92a;A$64,d;U	a8;a7:B	·_consts+1872(SB),F;E(F)(G*2),F;A	F,F;W(F)(Z*1),F;A	92a,N;E(J)(N*1),S;A	S,S;l(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(G*2),P;A	P,P;W(P)(Z*1),P;E(J)(N*1),D;E	128(D),D;A	D,D;l(D)(Z*1),D;AE	S,F;AE	P,D;E(D)(F*1),D;E	64(D),D;v$7,D;E(N)(X*1),F;A	F,F;AI	D,(Z)(F*1);E	2(N),D;z	d;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	D,92a
B	m+0(FP),D
a8:L	d,d;T	a7;U	a5;a9:r$-2,H;E(V)(V*1),X;A	100a,J;A	J,d;r$-2,d;Q	G,G;U	ab;aa:k$-128,H;k$-128,X;k$-128,d;q	G;ab:K	G,$32;Y	ae;A$64,M;Q	V,V;U	ad;ac:E(V)(X*1),F;A	F,F;l(F)(Z*1),F;E(V)(H*1),N;A	N,N;l(Z)(N*1),N;E(F)(N*1),F;E	1(F),F;v$1,F;E(V)(d*1),N;A	N,N;AI	F,(Z)(N*1);R$2,V;z	M;A	108a,F
A	l4+24(FP),N
ad:L	M,M;T	ac;U	aa;ae:v$1,J;A	80(D),V;A	V,104a;E-16(V),F;A	F,80(D);R$-4,V;A$64,H;A	N,M;A	S,G;A	H,N;A$32,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;E-4(Z),d;j	X,d;C(d),d;B	d,D
A	l6+32(FP),d
A	d,d;A(X)(d*1),X;A	Z,80(F);AP	D,D;AU$11,D;Am	D,X;AV	X,X;AD	af;Q	X,X;af:A	108a,H;A	H,80(F);A	X,D
A D,r0+40(FP)
c

TEXT ·Fn27760(SB),$136-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
A	80(D),F;A	F,108a;E-12416(F),X;A	X,100a;B	32(D),Z;A	X,80(D);E(J)(J*1),d;E-4224(F),J;A	J,88a;B	D,120a;Q	D,D;A	D,84a;B	120a,D;U	a1;a0:E(d)(H*2),F;A	96a,d;E(F)(d*1),d;E-128(d),d;k$-128,J;E	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;K	X,$33;Y	a4;B	D,112a;A$64,D;A	D,80a;Q	D,D;A	D,96a;B	112a,D;U	a3;a2:B	·_consts+1872(SB),N;E(N)(M*2),N;A	N,N;W(N)(Z*1),N;A	96a,S;E(d)(S*1),P;A	P,P;l(Z)(P*1),P;B	·_consts+1880(SB),D;E(D)(M*2),D;A	D,D;W(D)(Z*1),D;E(d)(S*1),V;E	2(V),V;A	V,V;l(V)(Z*1),V;AE	N,P;AE	D,V;E(V)(P*1),D;E	64(D),D;v$7,D;E(S)(J*1),N;A	N,N;AI	D,(Z)(N*1);E	2(S),D;z	F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	l7+36(FP),V
A	F,80a;A	D,96a
B	m+0(FP),D
A	108a,F;a3:A	80a,F;L	F,F;T	a2;U	a0;a4:E-8320(F),X;A	88a,J;A	X,H;Q	M,M;U	a6;a5:A	92a,d;R	d,J;k$-128,X;q	M;a6:K	M,$32;Y	a9;A$64,d;Q	d,d;A	d,92a;A$64,d;U	a8;a7:B	·_consts+1872(SB),F;E(F)(G*2),F;A	F,F;W(F)(Z*1),F;A	92a,N;E(J)(N*1),S;A	S,S;l(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(G*2),P;A	P,P;W(P)(Z*1),P;E(J)(N*1),D;E	128(D),D;A	D,D;l(D)(Z*1),D;AE	S,F;AE	P,D;E(D)(F*1),D;E	64(D),D;v$7,D;E(N)(X*1),F;A	F,F;AI	D,(Z)(F*1);E	2(N),D;z	d;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	D,92a
B	m+0(FP),D
a8:L	d,d;T	a7;U	a5;a9:r$-2,H;E(V)(V*1),X;A	100a,J;A	J,d;r$-2,d;Q	G,G;U	ab;aa:k$-128,H;k$-128,X;k$-128,d;q	G;ab:K	G,$32;Y	ae;A$64,M;Q	V,V;U	ad;ac:E(V)(X*1),F;A	F,F;l(F)(Z*1),F;E(V)(H*1),N;A	N,N;l(Z)(N*1),N;E(F)(N*1),F;E	1(F),F;v$1,F;E(V)(d*1),N;A	N,N;AI	F,(Z)(N*1);R$2,V;z	M;A	108a,F
A	l4+24(FP),N
ad:L	M,M;T	ac;U	aa;ae:v$1,J;A	80(D),V;A	V,104a;E-16(V),F;A	F,80(D);R$-4,V;A$64,H;A	N,M;A	S,G;A	H,N;A$32,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;E-4(Z),d;j	X,d;C(d),d;B	d,D
A	l6+32(FP),d
A	d,d;A(X)(d*1),X;A	Z,80(F);AP	D,D;AU$11,D;Am	D,X;AV	X,X;AD	af;Q	X,X;af:A	108a,H;A	H,80(F);A	X,D
A D,r0+40(FP)
c

TEXT ·Fn27911(SB),$136-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
A	80(D),F;A	F,108a;E-6272(F),X;A	X,100a;B	32(D),Z;A	X,80(D);E(J)(J*1),d;E-2176(F),J;A	J,88a;B	D,120a;Q	D,D;A	D,84a;B	120a,D;U	a1;a0:E(d)(H*2),F;A	96a,d;E(F)(d*1),d;E-128(d),d;k$-128,J;E	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;K	X,$17;Y	a4;B	D,112a;A$64,D;A	D,80a;Q	D,D;A	D,96a;B	112a,D;U	a3;a2:B	·_consts+1872(SB),N;E(N)(M*2),N;A	N,N;W(N)(Z*1),N;A	96a,S;E(d)(S*1),P;A	P,P;l(Z)(P*1),P;B	·_consts+1880(SB),D;E(D)(M*2),D;A	D,D;W(D)(Z*1),D;E(d)(S*1),V;E	2(V),V;A	V,V;l(V)(Z*1),V;AE	N,P;AE	D,V;E(V)(P*1),D;E	64(D),D;v$7,D;E(S)(J*1),N;A	N,N;AI	D,(Z)(N*1);E	2(S),D;z	F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	l7+36(FP),V
A	F,80a;A	D,96a
B	m+0(FP),D
A	108a,F;a3:A	80a,F;L	F,F;T	a2;U	a0;a4:E-4224(F),X;A	88a,J;A	X,H;Q	M,M;U	a6;a5:A	92a,d;R	d,J;k$-128,X;q	M;a6:K	M,$16;Y	a9;A$64,d;Q	d,d;A	d,92a;A$64,d;U	a8;a7:B	·_consts+1872(SB),F;E(F)(G*2),F;A	F,F;W(F)(Z*1),F;A	92a,N;E(J)(N*1),S;A	S,S;l(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(G*2),P;A	P,P;W(P)(Z*1),P;E(J)(N*1),D;E	128(D),D;A	D,D;l(D)(Z*1),D;AE	F,S;AE	D,P;E(P)(S*1),D;E	64(D),D;v$7,D;E(N)(X*1),F;A	F,F;AI	D,(Z)(F*1);E	2(N),D;z	d;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	D,92a
B	m+0(FP),D
a8:L	d,d;T	a7;U	a5;a9:r$-2,H;E(V)(V*1),X;A	100a,J;A	J,d;r$-2,d;Q	G,G;U	ab;aa:k$-128,H;k$-128,X;k$-128,d;q	G;ab:K	G,$16;Y	ae;A$64,M;Q	V,V;U	ad;ac:E(V)(X*1),F;A	F,F;l(F)(Z*1),F;E(V)(H*1),N;A	N,N;l(Z)(N*1),N;E(F)(N*1),F;E	1(F),F;v$1,F;E(V)(d*1),N;A	N,N;AI	F,(Z)(N*1);R$2,V;z	M;A	108a,F
A	l4+24(FP),N
ad:L	M,M;T	ac;U	aa;ae:v$1,J;A	80(D),V;A	V,104a;E-16(V),F;A	F,80(D);R$-4,V;A$64,H;A	N,M;A	S,G;A	H,N;A$16,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn27713(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;R$-4,Z;j	X,Z;C(Z),Z
A	l6+32(FP),d
A	d,d;A(X)(d*1),D;A	108a,X;A	X,80(F);AP	Z,Z;AU$10,Z;k	Z,D
A D,r0+40(FP)
c

TEXT ·Fn27912(SB),$136-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
A	80(D),F;A	F,108a;E-6272(F),X;A	X,100a;B	32(D),Z;A	X,80(D);E(J)(J*1),d;E-2176(F),J;A	J,88a;B	D,120a;Q	D,D;A	D,84a;B	120a,D;U	a1;a0:E(d)(H*2),F;A	96a,d;E(F)(d*1),d;E-128(d),d;k$-128,J;E	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;K	X,$17;Y	a4;B	D,112a;A$64,D;A	D,80a;Q	D,D;A	D,96a;B	112a,D;U	a3;a2:B	·_consts+1872(SB),N;E(N)(M*2),N;A	N,N;W(N)(Z*1),N;A	96a,S;E(d)(S*1),P;A	P,P;l(Z)(P*1),P;B	·_consts+1880(SB),D;E(D)(M*2),D;A	D,D;W(D)(Z*1),D;E(d)(S*1),V;E	2(V),V;A	V,V;l(V)(Z*1),V;AE	N,P;AE	D,V;E(V)(P*1),D;E	64(D),D;v$7,D;E(S)(J*1),N;A	N,N;AI	D,(Z)(N*1);E	2(S),D;z	F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	l7+36(FP),V
A	F,80a;A	D,96a
B	m+0(FP),D
A	108a,F;a3:A	80a,F;L	F,F;T	a2;U	a0;a4:E-4224(F),X;A	88a,J;A	X,H;Q	M,M;U	a6;a5:A	92a,d;R	d,J;k$-128,X;q	M;a6:K	M,$16;Y	a9;A$64,d;Q	d,d;A	d,92a;A$64,d;U	a8;a7:B	·_consts+1872(SB),F;E(F)(G*2),F;A	F,F;W(F)(Z*1),F;A	92a,N;E(J)(N*1),S;A	S,S;l(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(G*2),P;A	P,P;W(P)(Z*1),P;E(J)(N*1),D;E	128(D),D;A	D,D;l(D)(Z*1),D;AE	S,F;AE	P,D;E(D)(F*1),D;E	64(D),D;v$7,D;E(N)(X*1),F;A	F,F;AI	D,(Z)(F*1);E	2(N),D;z	d;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	D,92a
B	m+0(FP),D
a8:L	d,d;T	a7;U	a5;a9:r$-2,H;E(V)(V*1),X;A	100a,J;A	J,d;r$-2,d;Q	G,G;U	ab;aa:k$-128,H;k$-128,X;k$-128,d;q	G;ab:K	G,$16;Y	ae;A$64,M;Q	V,V;U	ad;ac:E(V)(X*1),F;A	F,F;l(F)(Z*1),F;E(V)(H*1),N;A	N,N;l(Z)(N*1),N;E(F)(N*1),F;E	1(F),F;v$1,F;E(V)(d*1),N;A	N,N;AI	F,(Z)(N*1);R$2,V;z	M;A	108a,F
A	l4+24(FP),N
ad:L	M,M;T	ac;U	aa;ae:v$1,J;A	80(D),V;A	V,104a;E-16(V),F;A	F,80(D);R$-4,V;A$64,H;A	N,M;A	S,G;A	H,N;A$16,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn27715(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;E-4(Z),d;j	X,d;C(d),d;B	d,D
A	l6+32(FP),d
A	d,d;A(X)(d*1),X;A	Z,80(F);AP	D,D;AU$10,D;Am	D,X;AV	X,X;AD	af;Q	X,X;af:A	108a,H;A	H,80(F);A	X,D
A D,r0+40(FP)
c

TEXT ·Fn27913(SB),$136-44
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
C l7+36(FP),V
A	80(D),F;A	F,108a;E-6272(F),X;A	X,100a;B	32(D),Z;A	X,80(D);E(J)(J*1),d;E-2176(F),J;A	J,88a;B	D,120a;Q	D,D;A	D,84a;B	120a,D;U	a1;a0:E(d)(H*2),F;A	96a,d;E(F)(d*1),d;E-128(d),d;k$-128,J;E	1(X),F;A	100a,X;A	F,84a;A	108a,F;a1:A	84a,X;K	X,$17;Y	a4;B	D,112a;A$64,D;A	D,80a;Q	D,D;A	D,96a;B	112a,D;U	a3;a2:B	·_consts+1872(SB),N;E(N)(M*2),N;A	N,N;W(N)(Z*1),N;A	96a,S;E(d)(S*1),P;A	P,P;l(Z)(P*1),P;B	·_consts+1880(SB),D;E(D)(M*2),D;A	D,D;W(D)(Z*1),D;E(d)(S*1),V;E	2(V),V;A	V,V;l(V)(Z*1),V;AE	N,P;AE	D,V;E(V)(P*1),D;E	64(D),D;v$7,D;E(S)(J*1),N;A	N,N;AI	D,(Z)(N*1);E	2(S),D;z	F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	l7+36(FP),V
A	F,80a;A	D,96a
B	m+0(FP),D
A	108a,F;a3:A	80a,F;L	F,F;T	a2;U	a0;a4:E-4224(F),X;A	88a,J;A	X,H;Q	M,M;U	a6;a5:A	92a,d;R	d,J;k$-128,X;q	M;a6:K	M,$16;Y	a9;A$64,d;Q	d,d;A	d,92a;A$64,d;U	a8;a7:B	·_consts+1872(SB),F;E(F)(G*2),F;A	F,F;W(F)(Z*1),F;A	92a,N;E(J)(N*1),S;A	S,S;l(S)(Z*1),S;B	·_consts+1880(SB),P;E(P)(G*2),P;A	P,P;W(P)(Z*1),P;E(J)(N*1),D;E	128(D),D;A	D,D;l(D)(Z*1),D;AE	S,F;AE	P,D;E(D)(F*1),D;E	64(D),D;v$7,D;E(N)(X*1),F;A	F,F;AI	D,(Z)(F*1);E	2(N),D;z	d;A	108a,F
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),P
A	D,92a
B	m+0(FP),D
a8:L	d,d;T	a7;U	a5;a9:r$-2,H;E(V)(V*1),X;A	100a,J;A	J,d;r$-2,d;Q	G,G;U	ab;aa:k$-128,H;k$-128,X;k$-128,d;q	G;ab:K	G,$16;Y	ae;A$64,M;Q	V,V;U	ad;ac:E(V)(X*1),F;A	F,F;l(F)(Z*1),F;E(V)(H*1),N;A	N,N;l(Z)(N*1),N;E(F)(N*1),F;E	1(F),F;v$1,F;E(V)(d*1),N;A	N,N;AI	F,(Z)(N*1);R$2,V;z	M;A	108a,F
A	l4+24(FP),N
ad:L	M,M;T	ac;U	aa;ae:v$1,J;A	80(D),V;A	V,104a;E-16(V),F;A	F,80(D);R$-4,V;A$64,H;A	N,M;A	S,G;A	H,N;A$16,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn27717(SB)
B	m+0(FP),F
B	32(F),X;A	104a,Z;E-4(Z),d;j	X,d;C(d),d;B	d,D
A	l6+32(FP),d
A	d,d;A(X)(d*1),X;A	Z,80(F);AP	D,D;AU$10,D;Am	D,X;AV	X,X;AD	af;Q	X,X;af:A	108a,H;A	H,80(F);A	X,D
A D,r0+40(FP)
c

TEXT ·Fn2834(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,56a;E-48(M),G;A	G,60a;A	G,80(D);E	28(J),G;A(G)(F*1),J;B	·_consts+152(SB),G;A(G)(F*1),G;E-28(M),N;A	G,(F)(N*1);E-32(M),G;E-4(M),N;A	N,(F)(G*1);E-24(M),G;E-16(M),N;A	N,(F)(G*1);R$-32,M;A$8805101,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;K	D,$-1;Y	a2;B	32(F),G;A	56a,N;E-16(N),S;B(G)(S*1),H;B$137438953408,S;g	H,S;AH	a0;A	60a,M;A	M,N;B$277025390591,S;B	S,(G)(N*1);B	F,D;A$2,J;A$9106312,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11511(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;U	a2;a0:E-4(N),M;A(G)(M*1),M;A(M)(G*1),J;R$-16,J;B	F,D;B D,(f);A J,8a;B H,16a;O ·gcasmFwdFn14184(SB)
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:
c
a2:A	56a,D;A	D,80(F)
c

TEXT ·Fn29114(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),D;E-1(M),F;E(J)(M*2),G;A	G,G;l(D)(G*1),N;A	N,S;v$4,N;K	F,$1;A$1,P;Ar	P,F;K	M,$3;BF	DIB;W	DIB,M;E(M)(N*1),M;E	4(M),M;Q	N,N;U	a1;a0:R$2,J;A	d,H;a1:A	J,P;l(D)(P*1),V;K	H,N;AW	a2;E-32768(V),X;Ag	X;C	M,Z;A	H,d;B	Z,H;Ak	H,X;R	X,V;U	a3;a2:C	M,X;A	H,Z;B	X,H;A	V,d;v	H,d;k	d,V;A	Z,d;a3:AI	V,(D)(P*1);q	N;K	F,N;T	a0;l(D)(G*1),H;K	S,$32;SETCS	DL;W	DL,F;R	F,H;AI	H,(D)(G*1)
c

TEXT ·Fn29116(SB),$0-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AC	AL,(D);L	M,M;Y	a0;A$0,F;AM	M,F;B	32(D),G;A	H,H;A(H)(G*1),H;Q	D,D;U	a3;a0:Q	D,D;a1:W	AL,D
A D,r0+24(FP)
c
a2:R$2,H;z	F;A	M,D;a3:L	F,F;Y	a5;A	H,M;j	G,M;AR(M),M;E(J)(M*4),M;A	M,M;A(M)(G*1),M;L	M,M;Y	a4;A	M,N;Ak$31,M;Q	M,N;k	M,N;E(N)(D*1),M;K	M,$7;AW	a2;U	a6;a4:A	D,M;U	a2;a5:A	D,M;a6:A	J,H;A(H)(G*1),H;K	M,$7;A$7,F;CMOVLGE	F,M;E	16(M),F;A	M,D;AY$8,M;L	H,H;u	F,D;Aa	M,D;U	a1

TEXT ·Fn29253(SB),$0-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AC	AL,(D);L	J,J;Y	a5;y$4,M;B	32(D),F;E(M)(J*1),G;E	8(G),G;L	H,H;Af	a1;A	G,G;A(F)(G*1),G;K	G,H;AS	a0;Q	H,H;U	a4;a0:E(M)(J*1),G;E	12(G),G;A	G,G;A(F)(G*1),G;R	G,H;A	J,G;A(F)(G*1),G;K	G,H;A$0,M;Ar	G,M;k	M,H;U	a3;a1:E	48(J),G;W(F)(G*1),G;A	H,N;Ag	H;K	G,H;AO	a2;Q	H,H;U	a4;a2:E(M)(J*1),H;E	12(H),H;A	H,H;A(F)(H*1),H;R	N,H;L	H,H;AD	a3;A	J,G;A(F)(G*1),G;R	G,H;a3:R$40,J;Ac$176,H,H;R(F)(J*1),H;a4:A	H,D
A D,r0+24(FP)
c
a5:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn29315(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E(J)(H*2),G;A	G,G;l(G)(F*1),G;L	H,H;Y	a0;E(J)(H*2),J;E-2(J),J;A	J,J;l(J)(F*1),J;R$32768,J;Ag	J;l	J,J;U	a1;a0:Q	J,J;a1:R$32768,G;Ag	G;l	G,G;k	J,G;K	G,$4;AS	a2;A$4,G;a2:l	G,J;K	J,$32767;AH	a3;A$32767,J;a3:B	·_consts+1888(SB),G;A	J,M;AJ(M)(M*1),M;AJ	1(M),M;BSRQ	M,M;j$-32,M;BB	M;Q$31,M;R$-14,M;Ag	M;C	M,H;y	H,J;y$8,J;R$16384,J;v$15,J;E-255(J),N;Ag	N;v$23,N;AY	J,N;W	R8B,J;E(G)(J*2),J;A	J,J;l(J)(F*1),F;y$9,M;E(M)(F*1),D
A D,r0+16(FP)
c

TEXT ·Fn29323(SB),$104-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;A	80(D),N;E-64(N),S;A	S,80(D);E	49(J),S;A	S,84a;E-32(N),P;A	P,56a;E	16(J),V;W(S)(F*1),X;L	M,M;AS	a0;L	X,X;A$0,Z;u	X,Z;A	P,H;U	aq;a0:
A	H,l1+12(FP)
B	F,88a;A	N,60a;A	V,52a;A	X,80a;E-48(N),J;Q	H,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);A	60a,F;E-96(F),G;A	G,64a;E-72(F),N;B	88a,S;B$0,(S)(N*1);E-80(F),N;B$0,(S)(N*1);E-88(F),N;B$0,(S)(N*1);A	G,N;B$0,(S)(N*1);A	80a,N;L	N,N;A$0,P;u	N,P;A	P,48a
A	l2+16(FP),M
A	52a,V
A	l1+12(FP),X
Q	D,D;Q	H,H;U	a2;a1:q	D;A	Z,G;A	J,P;A	d,V;a2:K	M,D;BF	BL;W	BL,J;K	H,N;SETLT	R13B;W	R13B,Z;L	J,Z;Y	a5;A	P,J;A	G,Z;A	V,d;U	a4;a3:z	P;R$4,G;R$2,V;A	48a,J;A	64a,Z;a4:L	P,P;Y	a1;A	V,J;l(J)(S*1),J;E(X)(D*2),Z;A	Z,Z;l(Z)(S*1),Z;K	Z,J;T	a3;A	G,J;A$1,(S)(J*1);E(D)(F*1),J;E-48(J),J;A	J,J;AB$1,(S)(J*1);q	H;A	48a,J;A	64a,Z;U	a1;a5:Q	D,D;U	a7;a6:R$2,V;R$4,G;z	P;a7:L	P,P;Y	a8;A	G,J;A(S)(J*1),J;L	J,J;T	a6;A	V,J;l(S)(J*1),J;E(F)(D*4),X;E-32(X),X;A	X,X;A	J,(S)(X*1);q	D;U	a6;a8:L	D,D;AS	a9
B	m+0(FP),J
A	l3+20(FP),V
Q	H,H;U	ai;a9:K	D,$1;T	aa
B	m+0(FP),J
A	l3+20(FP),V
A	V,H;U	ai;aa:
B	m+0(FP),J
A	80(J),G;E-1(D),P;A	P,D;Q	H,H;Q	V,V;U	ac;ab:E(V)(F*1),X;E-32(X),X;E(V)(F*1),Z;E-28(Z),Z;A	Z,Z;A(S)(Z*1),Z;A	X,X;k(S)(X*1),Z;E(V)(G*1),X;E-32(X),X;A	X,X;A	Z,(S)(X*1);R$4,V;z	P;K	H,Z;Aa	Z,H;ac:L	P,P;T	ab;E	1(H),P;K	P,$2;Af	ad;A	H,P;AJ(P)(P*1),P;AJ	1(P),P;BSRQ	P,P;j$-32,P;BB	P;R$-32,P;Ag	P;U	ae;ad:Q	P,P;ae:
A	l3+20(FP),V
E-3(V),X;A	56a,Z;A	Z,Z;C	V,H;A$1,d;y	H,d;R$-32,G;E	2(V),H;k(S)(Z*1),d;K	P,X;AM	P,X;U	ag;af:R	X,H;z	D;R$4,G;K	P,X;AM	X,P;A	P,X;ag:L	D,D;Y	ai;A	G,P;k(S)(P*1),d;K	d,$2;Af	ah;E-1(d),P;A	P,P;AJ(P)(P*1),P;AJ	1(P),P;BSRQ	P,P;j$-32,P;BB	P;R$-32,P;Ag	P;U	af;ah:Q	P,P;U	af;ai:A	H,76a;E-52(F),G;E-56(F),P;A	84a,X;W(X)(S*1),X;A	P,P;E-4(V),Z;A	Z,(S)(P*1);A	G,G;A$0,(S)(G*1)
A	l0+8(FP),Z
R$32,Z;K	X,$1;A$1,d;BA	d,X;z	X;Q	D,D;Q	D,D;A	D,68a;Q	D,D;U	ak;aj:z	X;K	D,d;Aa	d,D;A	76a,H;A$1,d;A	M,68a;A	72a,Z
A	l2+16(FP),M
ak:L	X,X;Y	am;E	2(Z),H;A	H,72a;A	H,M;l(M)(S*1),M;A	Z,Z;l(Z)(S*1),Z;k	Z,M;A	M,Z;Ak$31,M;Q	M,Z;k	M,Z;C	V,M;B	M,H;y	H,d;k	Z,d;K	d,Z;AM	Z,d;L	d,d;T	al;A	68a,M;q	M;A	M,(S)(G*1);U	aj;al:A	68a,M;U	aj;am:L	D,D;AW	an;A	D,G;AJ(G)(G*1),G;AJ	1(G),G;BSRQ	G,G;j$-32,G;BB	G;R$-32,G;Ag	G;U	ao;an:Q	G,G;ao:A(S)(P*1),P;E-52(F),X;A(X)(S*1),S;A	F,80(J);A	V,F;k	S,V;E-1(N),J;AE	F,N;R	M,H;K	G,P;AM	G,P;E	1(P),F;AE	F,J;E(V)(J*1),F;E	2(F),F;K	F,N;Aa	F,N;E(H)(N*1),D;y$9,D;R$512,D
A D,r0+24(FP)
c
ap:A	V,d;l(F)(d*1),d;A	P,M;A	d,(F)(M*1);R$2,V;R$4,P;z	Z
A	l2+16(FP),M
aq:L	Z,Z;T	ap;B	F,S;A	X,D;A	N,F;A	D,N;U	a8

TEXT ·Fn29366(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),D;E-2(M),F;E(J)(M*2),G;A	G,G;l(D)(G*1),N;A	N,S;v$4,N;K	M,F;A$0,P;CMOVLCC	F,P;K	M,$3;Av	DL;W	DL,F;E(F)(N*1),F;E	4(F),F;Q	M,M;U	a1;a0:R$2,J;A	d,H;a1:A	J,N;l(D)(N*1),V;K	H,M;AW	a2;E-32768(V),X;Ag	X;C	F,Z;A	H,d;B	Z,H;Ak	H,X;R	X,V;U	a3;a2:C	F,X;A	H,Z;B	X,H;A	V,d;v	H,d;k	d,V;A	Z,d;a3:AI	V,(D)(N*1);q	M;E	1(P),N;K	N,M;T	a0;l(D)(G*1),H;K	S,$32;SETCS	DL;W	DL,F;R	F,H;AI	H,(D)(G*1)
c

TEXT ·Fn29379(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),D;A	M,F;y$5,M;E(M)(H*1),G;E(M)(H*1),N;E	24(N),N;A	N,N;B(N)(D*1),N;E	24(J),S;B	N,(D)(S*1);E(M)(H*1),N;E	16(N),N;A	N,N;B(N)(D*1),N;E	16(J),S;B	N,(D)(S*1);E(M)(H*1),M;E	8(M),M;A	M,M;B(M)(D*1),M;E	8(J),N;B	M,(D)(N*1);A	G,G;B(G)(D*1),G;A	J,M;B	G,(D)(M*1);E(H)(F*8),G;E	928(G),G;A	G,G;B(G)(D*1),G;E	32(J),M;B	G,(D)(M*1);E(H)(F*2),G;E	1224(G),G;A	G,G;l(D)(G*1),G;E	76(J),M;AI	G,(D)(M*1);E(F)(H*1),F;E	1160(F),F;A	F,F;W(D)(F*1),F;E	40(J),G;AB	DL,(D)(G*1);E	1192(H),F;B(F)(D*1),F;E	44(J),G;B	F,(D)(G*1);E	1200(H),F;B(F)(D*1),F;E	52(J),G;B	F,(D)(G*1);E	1208(H),F;B(F)(D*1),F;E	60(J),G;B	F,(D)(G*1);R$1216,H;B(H)(D*1),H;E	68(J),F;B	H,(D)(F*1)
c

TEXT ·Fn29398(SB),$0-32
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(D),D;E	16(J),F;A	S,(D)(F*1);E	12(J),F;A	N,(D)(F*1);E	8(J),F;A	G,(D)(F*1);E	4(J),F;A	M,(D)(F*1);A	J,F;A$0,(D)(F*1);E	20(J),F;L	M,M;A$0,J;AM	M,J;L	H,H;Y	a4;U	a1;a0:A	H,G;A(D)(G*1),G;A	F,M;A	G,(D)(M*1);R$4,F;R$4,H;z	J;a1:L	J,J;T	a0;a2:
c
a3:A	F,H;A$0,(D)(H*1);R$4,F;z	J;a4:L	J,J;T	a3;U	a2

TEXT ·Fn294(SB),$80-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
A	80(D),F;E-16(F),N;B	32(D),S;A	N,80(D);L	H,H;Y	a1;B	·_consts(SB),P;A(P)(S*1),P;L	P,P;T	a0;A$10236884,P;a0:
B	D,m+0(FP)
A	F,48a;E	4(P),V;A(V)(S*1),V;L	V,V;Y	a3
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	N,64a;A	P,60a;z	V;Q	J,J;U	a7;a1:E(G)(M*1),J;A	J,J;E	20(H),G;L	H,H;A$0,H;u	G,H;A	H,(S)(J*1);Q	H,H;a2:A	F,80(D);A	H,D
A D,r0+32(FP)
c
a3:Q	J,J;a4:L	J,J;T	a1;A	N,P;A	H,(S)(P*1);B	·_consts+8(SB),P;A(S)(P*1),P;R$-12,F;L	P,P;A$9320635,V;u	P,V;A	V,(S)(F*1);Q	J,J;A$2,H;A$9089348,M;A	N,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;B	F,D;A	48a,F;A$-1,H;U	a2;a5:Q	D,D
A D,r0+32(FP)
c
a6:B	F,D
A	l1+12(FP),H
A	60a,P;B	G,S;a7:A	J,56a;A	V,52a;E	8(P),F;A(F)(S*1),F;E(J)(V*1),G;v$1,G;A	G,68a;E(F)(G*8),F;A	F,F;A(S)(F*1),F;E	20(H),J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn382(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;AD	a8;A	68a,V;z	V;A	56a,J;U	a9;a8:Y	aa;A	68a,J;q	J;A	52a,V;a9:K	V,J;AD	a6;B	F,D
A	l1+12(FP),H
A	48a,F
A	l2+16(FP),M
A	64a,N;B	G,S
A	l3+20(FP),G
U	a3;aa:B	F,D
A	l1+12(FP),H
A	48a,F
A	l2+16(FP),M
A	64a,N;A$1,J;B	G,S
A	l3+20(FP),G
U	a4

TEXT ·Fn29418(SB),$104-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	96(D),G;A	F,N;k	G,F;K	F,$65536;AD	a0;O Hp0(SB);U	ag;a0:
B	D,m+0(FP)
A	H,l1+12(FP)
E-32(N),F;B	32(D),G;A	F,80(D);U	a2;a1:
B	m+0(FP),D
R$32,80(D);A	64a,F;R$16,F;A(N)(F*1),J
A	l1+12(FP),H
B	N,G;a2:A	J,64a;B	G,88a;E	24(H),F;A	F,76a;B(G)(F*1),F;E	44(J),N;B	F,(G)(N*1);E	16(H),F;A	F,72a;B(G)(F*1),F;E	36(J),N;B	F,(G)(N*1);E	8(H),F;A	F,68a;B(G)(F*1),F;E	28(J),N;B	F,(G)(N*1);A	H,F;B	F,80a;B(G)(F*1),F;E	20(J),N;B	F,(G)(N*1);R$52,J;Q	H,H;A$48,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);A	64a,F;A	F,G;B	88a,N;W(N)(G*1),G;K	G,$3;AH	aa;E	4(F),G
B	m+0(FP),D
A	80(D),S;A	96(D),P;A	S,V;k	P,S;A(N)(G*1),G;K	S,$65536;Af	a9;E-32(V),S;A	S,80(D);U	a4;a3:R$4,F;A(N)(F*1),J
B	m+0(FP),D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·Fn29418(SB);A	60a,F;R$8,F
B	m+0(FP),D
j	32(D),F;A(F),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·Fn29418(SB);A	60a,F;R$12,F
B	m+0(FP),D
j	32(D),F;A(F),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·Fn29418(SB)
B	m+0(FP),D
B	32(D),N;A	60a,F;R$16,F;A(F)(N*1),G;a4:A	G,60a;B	N,88a;A	76a,F;B(N)(F*1),F;E	44(G),S;B	F,(N)(S*1);A	72a,F;B(N)(F*1),F;E	36(G),S;B	F,(N)(S*1);A	68a,F;B(N)(F*1),F;E	28(G),S;B	F,(N)(S*1);B	80a,F;B(N)(F*1),F;E	20(G),S;B	F,(N)(S*1);E	52(G),J;Q	H,H;A$48,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);A	60a,F;A	F,G;B	88a,N;W(N)(G*1),G;K	G,$3;AO	a3
B	m+0(FP),D
A	80(D),F;E	32(F),G;A	G,80(D);A	64a,G;E	8(G),S;A	96(D),P;A	F,V;k	P,F;R$32,F;A(N)(S*1),S;K	F,$65536;Af	ac;A	V,80(D);U	a6;a5:R$4,F;A(N)(F*1),J
B	m+0(FP),D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·Fn29418(SB);A	56a,F;R$8,F
B	m+0(FP),D
j	32(D),F;A(F),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·Fn29418(SB);A	56a,F;R$12,F
B	m+0(FP),D
j	32(D),F;A(F),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·Fn29418(SB)
B	m+0(FP),D
B	32(D),N;A	56a,F;R$16,F;A(F)(N*1),S;a6:A	S,56a;B	N,88a;A	76a,F;B(N)(F*1),F;E	44(S),G;B	F,(N)(G*1);A	72a,F;B(N)(F*1),F;E	36(S),G;B	F,(N)(G*1);A	68a,F;B(N)(F*1),F;E	28(S),G;B	F,(N)(G*1);B	80a,F;B(N)(F*1),F;E	20(S),G;B	F,(N)(G*1);E	52(S),J;Q	H,H;A$48,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);A	56a,F;A	F,G;B	88a,N;W(N)(G*1),G;K	G,$3;AO	a5
B	m+0(FP),D
A	80(D),F;E	32(F),G;A	G,80(D);A	64a,G;E	12(G),S;A	96(D),P;A	F,V;k	P,F;R$32,F;A(N)(S*1),S;K	F,$65536;Af	ae;A	V,80(D);U	a8;a7:R$4,F;A(N)(F*1),J
B	m+0(FP),D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·Fn29418(SB);A	52a,F;R$8,F
B	m+0(FP),D
j	32(D),F;A(F),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·Fn29418(SB);A	52a,F;R$12,F
B	m+0(FP),D
j	32(D),F;A(F),J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·Fn29418(SB)
B	m+0(FP),D
B	32(D),N;A	52a,F;R$16,F;A(F)(N*1),S;a8:A	S,52a;B	N,88a;A	76a,F;B(N)(F*1),F;E	44(S),G;B	F,(N)(G*1);A	72a,F;B(N)(F*1),F;E	36(S),G;B	F,(N)(G*1);A	68a,F;B(N)(F*1),F;E	28(S),G;B	F,(N)(G*1);B	80a,F;B(N)(F*1),F;E	20(S),G;B	F,(N)(G*1);E	52(S),J;Q	H,H;A$48,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);A	52a,F;A	F,G;B	88a,N;W(N)(G*1),G;K	G,$3;AO	a7;U	a1;a9:O Hp0(SB);U	ab;aa:
B	m+0(FP),D
R$32,80(D)
c
ab:U	ab;ac:O Hp0(SB);ad:AK	D,D;U	ad;ae:O Hp0(SB);af:AK	D,D;U	af;ag:U	ag

TEXT ·Fn2943(SB),$0-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),D;E	72(J),H;B$0,(D)(H*1);E	64(J),H;B$0,(D)(H*1);E	56(J),H;B$5167115440072839076,F;B	F,(D)(H*1);E	48(J),H;B$-2662702644619276377,F;B	F,(D)(H*1);E	40(J),H;B$-8163818279084223215,F;B	F,(D)(H*1);E	32(J),H;B$7436329637833083697,F;B	F,(D)(H*1);E	24(J),H;B$1526699215303891257,F;B	F,(D)(H*1);E	16(J),H;B$-7973340178411365097,F;B	F,(D)(H*1);E	8(J),H;B$7105036623409894663,F;B	F,(D)(H*1);A	J,H;B$-3766243637369397544,F;B	F,(D)(H*1)
c

TEXT ·Fn29447(SB),$40-52
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
AF l5+32(FP),X0
AF l6+40(FP),X1
AC	AL,(D);K	G,M;AW	a3;AF	·gcf64_3feff7ced916872b(SB),X2;AQ	X2,X0;AH	a2;AF	·gcf64_3feccccccccccccd(SB),X0;AQ	X1,X0;w	a1;B	32(D),F;B	·_consts+1896(SB),G;R	J,G;A(F)(G*1),G;A	G,M;k	H,G;K	H,M;A$0,M;Aa	G,M;K	N,M;AS	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
A	N,l4+24(FP)
B	F,24a;L	N,N;A$0,G;AM	N,G;A	G,16a;Q	D,D;U	a6;a0:Q	D,D;U	a4;a1:Q	D,D;U	a4;a2:Q	D,D;U	a4;a3:Q	D,D;a4:
A D,r0+48(FP)
c
a5:E	1(P),D;B	M,F;a6:K	D,G;Y	ae;E(D)(H*1),M;B	·_consts+1904(SB),S;R	J,S;A(S)(F*1),S;Ag	S;K	S,M;AW	a7;B	F,M;A	D,P;Q	F,F;U	ad;a7:B	·_consts+1896(SB),S;R	J,S;A(F)(S*1),S;K	S,M;AS	a8;B	F,M;A	D,P;Q	F,F;U	ad;a8:B	·_consts+1912(SB),S;R	J,S;B	·_consts+1920(SB),P;R	J,P;A(P)(F*1),P;B	·_consts+1928(SB),V;R	J,V;A(V)(F*1),V;A(S)(F*1),S;R	P,M;L	V,V;T	a9;A	D,20a;A	S,12a;A	V,8a;A	M,4a;O Hp1(SB);A	20a,D
A	l1+12(FP),H
B	24a,F
A	l0+8(FP),J
A	16a,G;A	4a,M
A	l4+24(FP),N
A	12a,S;A	8a,V;AF	·gcf64_3feff7ced916872b(SB),X2;a9:K	V,$-1;T	aa;B	F,M;A	D,P;Q	F,F;U	ac;aa:L	V,V;Y	ag;A	D,P;A	M,D;B	F,M;K	V,$-1;T	ab;Ag	D;Q	F,F;U	ac;ab:CDQ;IDIVL	V;ac:Ac$240,F,F;R	S,F;ad:E	56(F),S;AF(M)(S*1),X0;R$64,F;j	M,F;SUBSD(F),X0;AQ	X0,X2;w	a5;U	af;ae:A	G,P;af:K	N,P;AZ	CL;W	CL,D;U	a4;ag:O	Tdiv(SB);AK	D,D

TEXT ·Fn29449(SB),$96-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;B	F,80a;A	80(D),N;A	N,64a;E-16(N),S;A	S,80(D);E-4(N),S;A	S,68a;A$0,(F)(S*1);Q	P,P;U	a1;a0:A	68a,S;A(S)(F*1),P
B	m+0(FP),D
A	64a,N;a1:A	H,V;B	V,72a;A(V)(F*1),X;K	P,X;AD	a9;K	X,$2;Af	a9;Ac$56,P,Z;E(Z)(J*1),d;E(Z)(J*1),D;E	4(D),D;A	D,D;A(D)(F*1),D;A	d,d;k(F)(d*1),D;E	1(D),d;K	G,d;AW	a2;E(Z)(J*1),Z;E	48(Z),Z;A	Z,Z;A(Z)(F*1),Z;K	Z,M;Y	a3;a2:q	P;A	P,(F)(S*1)
B	m+0(FP),D
U	a1;a3:E-4(N),P;A	P,P;A(P)(F*1),Z;z	X;Ac$56,Z,d;E(d)(J*1),D;K	Z,X;A$0,X;A$2,N;u	N,X;L	Z,Z;A$1,S;u	X,S;K	S,$2;A$1,X;Ah	N,X;K	S,$1;T	a4;A	D,D;A(D)(F*1),D;E(J)(d*1),d;E	56(d),d;A	d,d;A	D,(F)(d*1);q	Z;K	S,$1;U	a6;a4:K	S,$2;T	a5;E(J)(d*1),D;E	60(D),D;A	D,D;A(D)(F*1),D;E(d)(J*1),d;E-52(d),d;A	d,d;A	D,(F)(d*1);K	S,$1;U	a6;a5:E(d)(J*1),D;E	4(D),D;A	D,D;A(D)(F*1),D;E(d)(J*1),d;E-52(d),d;A	d,d;A	D,(F)(d*1);K	S,$1;a6:A	X,52a;A	Z,(F)(P*1);AZ	R9B;A(V)(F*1),Z;k	X,Z;A	Z,(F)(V*1);A(P)(F*1),P;W	R9B,S;k	S,P;Ac$56,P,S;R	J,S;U	a8;a7:A	P,48a;A	S,56a;Ac$56,X,F;E(F)(S*1),H
B	m+0(FP),D
A	S,J;A$56,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);B	80a,F;B	72a,V;A(V)(F*1),Z;A	56a,S;R$56,S;A	48a,P;q	P
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A$2,N;A	52a,X;a8:K	P,Z;Af	a7;U	a0;a9:A	80(D),G;A	G,60a;E-16(G),S;A	S,80(D);E-4(G),S;A	S,68a;A$0,(F)(S*1);Q	M,M;U	ab;aa:q	M;A	M,(F)(S*1);ab:A(F)(V*1),P;K	P,M;AW	ae;L	M,M;AW	ac;Ac$56,M,P;E(J)(P*1),X;E-8(X),X;A	X,X;A(X)(F*1),X;E(J)(P*1),P;E	48(P),P;A	P,P;A(P)(F*1),P;K	X,P;T	ac;K	P,$2;T	ad;ac:Ac$56,M,P;E(J)(P*1),X;E(J)(P*1),P;E	4(P),P;A	P,P;A(P)(F*1),P;A	X,X;A(X)(F*1),X;K	X,P;AW	aa;ad:R$-4,G;A	H,M;A	J,H;Q	J,J;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn29452(SB)
B	m+0(FP),D
B	32(D),F;A	68a,S;A(S)(F*1),M
A	l1+12(FP),H
A	l0+8(FP),J
A	60a,G;A	64a,N;B	72a,V;U	ab;ae:A	N,80(D)
c

TEXT ·Fn2947(SB),$0-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),D;E	72(J),H;B$0,(D)(H*1);E	64(J),H;B$0,(D)(H*1);E	56(J),H;B$6620516959819538809,F;B	F,(D)(H*1);E	48(J),H;B$2270897969802886507,F;B	F,(D)(H*1);E	40(J),H;B$-7276294671716946913,F;B	F,(D)(H*1);E	32(J),H;B$5840696475078001361,F;B	F,(D)(H*1);E	24(J),H;B$-6534734903238641935,F;B	F,(D)(H*1);E	16(J),H;B$4354685564936845355,F;B	F,(D)(H*1);E	8(J),H;B$-4942790177534073029,F;B	F,(D)(H*1);A	J,H;B$7640891576956012808,F;B	F,(D)(H*1)
c

TEXT ·Fn2948(SB),$0-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),D;E	72(J),H;B$0,(D)(H*1);E	64(J),H;B$0,(D)(H*1);E	56(J),H;B$1060366662362279074,F;B	F,(D)(H*1);E	48(J),H;B$3098927326965381290,F;B	F,(D)(H*1);E	40(J),H;B$-4729309413028513390,F;B	F,(D)(H*1);E	32(J),H;B$-7626776825740460061,F;B	F,(D)(H*1);E	24(J),H;B$-7622211418569250115,F;B	F,(D)(H*1);E	16(J),H;B$2563595384472711505,F;B	F,(D)(H*1);E	8(J),H;B$-6965556091613846334,F;B	F,(D)(H*1);A	J,H;B$2463787394917988140,F;B	F,(D)(H*1)
c

TEXT ·Fn2949(SB),$0-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),D;E	72(J),H;B$0,(D)(H*1);E	64(J),H;B$0,(D)(H*1);E	56(J),H;B$1230299281376055969,F;B	F,(D)(H*1);E	48(J),H;B$4583966954114332360,F;B	F,(D)(H*1);E	40(J),H;B$8638871050018654530,F;B	F,(D)(H*1);E	32(J),H;B$1111592415079452072,F;B	F,(D)(H*1);E	24(J),H;B$7466358040605728719,F;B	F,(D)(H*1);E	16(J),H;B$2160240930085379202,F;B	F,(D)(H*1);E	8(J),H;B$8350123849800275158,F;B	F,(D)(H*1);A	J,H;B$-8341449602262348382,F;B	F,(D)(H*1)
c

TEXT ·Fn29505(SB),$56-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;B	·_consts+1936(SB),N;R	J,N;A	H,(F)(N*1);B	·_consts+1712(SB),N;R	J,N;A(N)(F*1),N;B	·_consts+1944(SB),S;R	J,S;A(S)(F*1),S;K	S,N;Y	a0;A$1,N;U	a2;a0:B	·_consts+1952(SB),S;R	J,S;A(S)(F*1),S;K	S,N;Y	a1;A$1,N;U	a2;a1:B	·_consts+1960(SB),N;R	J,N;A(N)(F*1),N;B	·_consts+1968(SB),S;R	J,S;A(S)(F*1),S;K	S,N;Al	R8B;W	R8B,N;a2:
A	J,l0+8(FP)
B	F,40a;L	N,N;T	a3;A	G,S;U	ab;a3:B	·_consts+1616(SB),N;R	J,N;A(N)(F*1),N;K	N,$1;T	a4;A	G,S;U	ab;a4:B	·_consts+1840(SB),N;R	J,N;A(N)(F*1),N;B	·_consts+1832(SB),S;R	J,S;A(S)(F*1),S;AE	S,N;A	G,S;AE	M,G;Aj	X0,X0;BC	N,X0;Aj	X1,X1;BC	G,X1;DIVSD	X1,X0;Aj	X1,X1;BC	H,X1;MULSD	X1,X0;AF	·gcf64_41dfffffffc00000(SB),X1;AQ	X1,X0;AH	a5;AF	·gcf64_41dfffffffc00000(SB),X0;a5:AQ	X0,X0;T	a6;JPC	a7;a6:Q	H,H;U	aa;a7:AF	·gcf64_c1e0000000000000(SB),X1;AQ	X0,X1;AH	a8;A$-2147483648,H;U	aa;a8:AF	·gcf64_41e0000000000000(SB),X1;AQ	X1,X0;AH	a9;A$2147483647,H;U	aa;a9:Az	X0,H;aa:B	·_consts+1936(SB),G;R	J,G;A	H,(F)(G*1);ab:AE	M,S;C	H,D;s$12,D;C	S,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;B	·_consts+1976(SB),H
A	l0+8(FP),F
R	F,H;g	D,$2147483647;A$2147483647,F;BE	F,D;B	40a,F;A	D,(F)(H*1)
c

TEXT ·Fn29542(SB),$0-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
B	32(D),D;K	G,M;A	M,F;CMOVLHI	G,M;U	a1;a0:q	F;A	G,N;a1:K	F,M;Y	a5;A	N,G;U	a3;a2:A	P,(D)(V*1);q	N;A	Z,P;a3:W	R8B,V;K	S,V;AH	a0;E(J)(F*4),X;Ac$676,V,V;R	X,V;A	V,V;A(D)(V*1),X;K	H,F;Y	a4;q	X;K	P,X;A	P,Z;AM	X,P;U	a2;a4:A	X,Z;Ak$4,X;k	X,Z;A	Z,X;A	P,Z;A	X,P;U	a2;a5:
c

TEXT ·Fn29595(SB),$56-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;E	24(H),G;W(G)(F*1),G;K	G,$1;T	a0;B	·_consts+1984(SB),H;R	J,H;Aq(F)(H*1),X0;Aw	X0,X0;AF	·gcf64_4059000000000000(SB),X1;DIVSD	X1,X0;U	a8;a0:K	G,$2;T	a1;B	·_consts+1992(SB),H;R	J,H;Aq(F)(H*1),X1;Aw	X1,X0;AF	·gcf64_4059000000000000(SB),X1;DIVSD	X1,X0;U	a8;a1:E	2(H),G;W(G)(F*1),G;K	G,$23;Al	R8B;W	R8B,N;K	G,$15;Al	SIB;W	SIB,G;L	N,G;T	ae;B	·_consts+2000(SB),G;R	J,G;Aq(F)(G*1),X0;Aj	X1,X1;UCOMISS	X0,X1;AH	a2;Aj	X0,X0;U	a7;a2:B	·_consts+2008(SB),G;R	J,G;W(G)(F*1),G;L	G,G;Y	a3;Aj	X0,X0;U	a7;a3:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
Aq	X0,44a;E	16(H),G;j	F,G;AA(G),G;E(G)(G*8),G;E(J)(G*4),G;E	258792(G),G;A	G,G;W(G)(F*1),F;A	H,J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn29617(SB);C 16a,D;L	D,D;Y	a4;Aq	44a,X0;Aq	·gcf32_42c80000(SB),X1;DIVSS	X1,X0
A	l2+16(FP),M
U	a7;a4:
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),J
E	17(J),G;j	F,G;AA(G),G;L	G,G;AS	a5
A	l2+16(FP),M
Aj	X0,X0;U	a7;a5:E(G)(G*8),G
A	l0+8(FP),M
E(M)(G*4),G;E	258792(G),G;A	G,G;W(G)(F*1),H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn29617(SB);C 16a,D;L	D,D;T	a6
A	l2+16(FP),M
Aj	X0,X0;U	a7;a6:Aq	44a,X0;Aq	·gcf32_42c80000(SB),X1;DIVSS	X1,X0
A	l2+16(FP),M
a7:Aw	X0,X0;a8:Aj	X1,X1;AQ	X0,X1;AO	ae;Aj	X1,X1;BC	M,X1;MULSD	X1,X0;AF	·gcf64_3fe0000000000000(SB),X1;ADDSD	X1,X0;AQ	X0,X0;T	a9;JPC	aa;a9:Q	H,H;U	ad;aa:AF	·gcf64_c1e0000000000000(SB),X1;AQ	X0,X1;AH	ab;A$-2147483648,H;U	ad;ab:AF	·gcf64_41e0000000000000(SB),X1;AQ	X1,X0;AH	ac;A$2147483647,H;U	ad;ac:Az	X0,H;ad:R	H,M;ae:A	M,D
A D,r0+24(FP)
c

TEXT ·Fn29685(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,F;A(F)(H*1),F;B	·_consts+1624(SB),G;R	F,G;A(G)(H*1),G;L	G,G;Y	a0;A$590000,D;U	a1;a0:A$243760,D;a1:R	D,J;A	J,J;A(J)(H*1),J;Q	D,D;A$2147483647,G;U	a3;a2:R$4,D;A	N,J;a3:K	D,$28;Y	a5;E(F)(D*1),M;B	·_consts+2016(SB),N;R	M,N;A(N)(H*1),N;L	N,N;Y	a4;B	·_consts+2024(SB),N;R	N,M;A(M)(H*1),M;E(F)(M*4),M;E	80348(M),M;A	M,M;A(M)(H*1),M;A	J,N;k	M,J;q	J;K	G,J;AM	J,G;U	a2;a4:A	J,N;U	a2;a5:A	G,D
A D,r0+16(FP)
c

TEXT ·Fn29692(SB),$64-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
AC	AL,(D);L	N,N;T	a0;A$1,D;U	aa;a0:L	S,S;Y	a1;A$1,D;U	aa;a1:
A	M,l2+16(FP)
A	G,l3+20(FP)
B	32(D),F;B	F,48a;E	8(H),G;A	H,H;B(F)(H*1),H;E	16(J),M;A(M)(F*1),D;R$63,D;E	24(J),M;A	M,36a;Aj	X0,X0;CVTSQ2SS	H,X0;Aq	X0,28a;B(G)(F*1),H;B	H,40a;A$64,J;A D,(f);A J,4a;O Hp219(SB);C 8a,D;A	D,32a;B	48a,H;A	36a,F;A(F)(H*1),D;R$63,D;A$64,J;A D,(f);A J,4a;O Hp219(SB);C 8a,D;A	32a,H;AE	D,H;K	H,$1;A$1,F;Ar	F,H;A	H,H;Aj	X0,X0;CVTSQ2SS	H,X0;Aq	28a,X1;DIVSS	X0,X1
A	l3+20(FP),H
K	H,$8;T	a2;A$25074960,D;U	a4;a2:K	H,$10;T	a3;A$25075472,D;U	a4;a3:K	H,$12;T	a7;A$25075984,D;a4:
A	l2+16(FP),H
L	H,H;AS	a5;Q	H,H;a5:K	H,$255;Af	a6;A$255,H;a6:E(D)(H*2),H;A	H,H;B	48a,F;l(F)(H*1),H;U	a8;a7:A$65535,H;a8:AR	H,H;Aj	X2,X2;CVTSL2SS	H,X2;Aq	·gcf32_3f333333(SB),X3;MULSS	X2,X3;MULSS	X3,X2;UCOMISS	X1,X2;w	a9;B	40a,H;Aj	X2,X2;CVTSQ2SS	H,X2;DIVSS	X0,X2;MOVUPS	X1,X0;MULSS	X1,X1;SUBSS	X1,X2;SQRTSS	X2,X1;Aw	X1,X1;Aw	X0,X0;AF	·gcf64_3ff3333333333333(SB),X2;MULSD	X2,X0;AQ	X1,X0;w	a9;A$1,D;U	aa;a9:Q	D,D;aa:
A D,r0+32(FP)
c

TEXT ·Fn29705(SB),$0-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;B	·_consts+2032(SB),N;E(N)(G*4),G;A	G,G;A	J,N;j	F,N;R$2,J;j	F,J;A(F)(G*1),G;AR(N),N;AR(J),J;L	M,M;A$0,S;AM	M,S;U	a1;a0:R$8,H;z	S;a1:L	S,S;Y	a2;E	2(H),M;A	M,M;j	F,M;AR(M),M;k	J,M;A	M,P;Ak$31,M;Q	M,P;k	M,P;K	G,P;AW	a0;A	H,M;j	F,M;AR(M),M;k	N,M;A	M,P;Ak$31,M;Q	M,P;k	M,P;K	G,P;w	a0;A$1,D;U	a3;a2:Q	D,D;a3:
A D,r0+24(FP)
c

TEXT ·Fn29805(SB),$40-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;E-32(G),M;A	M,80(D);E-8(G),M;B$0,(F)(M*1);E-16(G),N;B$0,(F)(N*1);E-20(G),S;A	S,S;A	J,(F)(S*1);E-6(H),S;R$80,J;K	S,$3;AS	a1;K	H,$6;T	a0;Q	H,H;U	ai;a0:E-7(H),S;K	S,$1;w	a4;K	H,$9;T	a3;Q	H,H;U	ag;a1:K	S,$6;AS	a2;K	S,$5;AW	a4;K	H,$12;T	a3;Q	H,H;U	ae;a2:K	S,$8;AW	a4;K	H,$15;T	a3;E-16(G),H;Q	S,S;U	ac;a3:K	H,$3;Y	a5;a4:Q	H,H;U	aa;a5:Q	H,H;U	a7;a6:E(H)(G*1),S;E-16(S),S;A	S,S;A	J,(F)(S*1);R$144,J;R$4,H;a7:K	H,$16;T	a6;a8:A	G,8a;A(N)(F*1),H;E-12(G),J;A(J)(F*1),J;E-20(G),N;A(N)(F*1),N;E	16(N),S;E	8(H),P;A	P,20a;A(F)(P*1),V;E	24(N),X;q	V;A	V,(F)(X*1);E	4(H),V;E	20(N),X;A	J,Z;A	S,S;E-4(G),d;E	32(N),D;E	40(N),G;E	36(N),P;A	D,D;B	D,24a;E	48(N),D;A	D,4a;A	H,H;E	64(N),D;A	D,0a;E	8(J),D;A	D,16a;E	72(N),D;R$4,J;A	J,12a;A(F)(J*1),J;R(F)(V*1),J;A	J,(F)(X*1);A(F)(Z*1),J;R(F)(H*1),J;A	J,(F)(S*1);A(M)(F*1),J;A(d)(F*1),M;E	8(J),S;A(F)(S*1),S;q	S;A	S,(F)(G*1);E	4(M),G;A(F)(G*1),S;E	4(J),X;R(F)(X*1),S;A	S,(F)(P*1);A	J,J;A	M,M;A(F)(M*1),S;R(F)(J*1),S;B	24a,P;A	S,(F)(P*1);A	20a,S;A(F)(S*1),S;q	S;A	0a,P;A	P,P;E	56(N),d;A	S,(F)(d*1);A(F)(X*1),S;R(F)(V*1),S;E	8(N),V;A	V,20a;E	68(N),X;E	52(N),V;A	S,(F)(V*1);A(F)(J*1),J;R(F)(H*1),J;E	4(N),H;A	4a,S;A	S,S;A	J,(F)(S*1);A	16a,J;A(F)(J*1),J;q	J;A	J,(F)(D*1);A(F)(G*1),D;A	12a,J;R(F)(J*1),D;A	D,(F)(X*1);A(F)(M*1),D;R(F)(Z*1),D;A	D,(F)(P*1);A(d)(F*1),D;q	D;A	20a,J;A	D,(F)(J*1);A(X)(F*1),D;R(F)(V*1),D;A	D,(F)(H*1);A(F)(P*1),D;A	N,H;R(F)(S*1),D;A	D,(F)(H*1);A	8a,D
B	m+0(FP),H
A	D,80(H)
c
a9:E(H)(G*1),S;E-16(S),S;A	S,S;A	J,(F)(S*1);R$16,J;R$4,H;aa:K	H,$16;T	a9;U	a8;ab:A	J,P;A(F)(P*1),P;A	H,V;R	S,P;A	P,(F)(V*1);R$43664,S;R$4,H;ac:K	S,$174656;T	ab;U	a8;ad:E(H)(G*1),S;E-16(S),S;A	S,S;A	J,(F)(S*1);R$10896,J;R$4,H;ae:K	H,$16;T	ad;U	a8;af:E(H)(G*1),S;E-16(S),S;A	S,S;A	J,(F)(S*1);R$2704,J;R$4,H;ag:K	H,$16;T	af;U	a8;ah:E(H)(G*1),S;E-16(S),S;A	S,S;A	J,(F)(S*1);R$656,J;R$4,H;ai:K	H,$16;T	ah;U	a8

TEXT ·Fn29859(SB),$48-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
AC	AL,(D);L	S,S;AW	a1
B	D,m+0(FP)
B	32(D),V;K	S,$1;Y	a0
A	H,l1+12(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
A	P,l6+32(FP)
A	S,X;r$2147483646,S;U	a6;a0:j	·_consts+2040(SB),V;C(V),S;B	64(D),V;g	V,S;w	a4;B	56(D),V;s$4,S;B(S)(V*1),X;B	8(S)(V*1),F;B	Ty8(SB),S;g	X,S;T	a3;B(F),S;A	M,H;A	N,M;A	P,G;O	S
B	m+0(FP),N
K	40(N),$0;T	a2;a1:
c
a2:
c
a3:B	X,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);a4:O	Tbnd(SB);a5:R$-2,Z;A	V,H;A	S,G;B	N,V;A	P,M;A	X,J;A	Z,S
A	l4+24(FP),N
A	l6+32(FP),P
A	l5+28(FP),X
a6:j	·_consts+2040(SB),V;C(V),V;B	64(D),Z;g	Z,V;w	aa;B	56(D),Z;s$4,V;B(V)(Z*1),d;B	8(V)(Z*1),F;B	Ty8(SB),V;g	d,V;T	a9;A	S,28a;A	M,32a;A	J,36a;B(F),S;A	M,H;A	N,M;A	P,G;O	S
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),N;j	·_consts+2040(SB),N;C(N),N;B	64(D),S;A	36a,P
A	l1+12(FP),V
E(V)(P*1),J;A	32a,X
A	l3+20(FP),Z
E(Z)(X*1),H;g	S,N;w	a8;B	56(D),S;s$4,N;B(N)(S*1),d;B	8(N)(S*1),F;B	Ty8(SB),N;g	d,N;T	a7;B(F),N
A	l4+24(FP),M
A	l6+32(FP),G
O	N
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),N
A	l3+20(FP),S
A	32a,P;E(P)(S*2),P
A	l1+12(FP),V
A	36a,X;E(X)(V*2),X;A	28a,Z;K	Z,$2;T	a5
A	l5+28(FP),S
AN$0,S;AO	a1;B	N,V;A	P,M;A	X,J
A	l4+24(FP),N
A	l6+32(FP),P
U	a0;a7:B	d,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	d,D;B	V,J;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);AK	D,D

TEXT ·Fn29956(SB),$0-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
AC	AL,(D);L	M,M;AW	a0;B	32(D),D;R$-4,H;U	a2;a0:
c
a1:z	M;R$4,J;R$4,G;A	F,H;a2:E	4(H),F;A	F,N;A(N)(D*1),N;A	H,H;A(H)(D*1),H;A	N,S;Q	H,N;v$1,N;r$2139062143,N;r	S,H;R	N,H;A	J,N;A(N)(D*1),N;A	G,S;A	H,P;r$-16711936,H;A	N,V;r$-16711936,N;R	N,H;r$-16711936,H;r$16711935,P;r$16711935,V;E(V)(P*1),N;r$16711935,N;AY	N,H;A	H,(D)(S*1);K	M,$1;T	a1;U	a0

TEXT ·Fn29957(SB),$0-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
AC	AL,(D);L	M,M;AW	a0;B	32(D),D;E-4(G),F;A	F,F;A(D)(F*1),F;U	a2;a0:
c
a1:z	M;R$4,J;R$4,H;R$4,G;a2:A	H,N;A(N)(D*1),N;A	N,S;Q	F,N;v$1,N;r$2139062143,N;r	S,F;R	N,F;A	J,N;A(N)(D*1),N;A	F,S;r$-16711936,F;A	N,P;r$-16711936,N;R	N,F;r$-16711936,F;r$16711935,S;r$16711935,P;E(P)(S*1),N;r$16711935,N;AY	N,F;A	G,N;A	F,(D)(N*1);K	M,$1;T	a1;U	a0

TEXT ·Fn30057(SB),$24-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;E	40(J),H;A(D)(H*1),H;B	H,8a;E	96(J),F;A(F)(D*1),F;E	92(J),G;A(G)(D*1),G;E	100(J),M;A(M)(D*1),M;E	104(J),N;A(N)(D*1),N;E	108(J),S;A(S)(D*1),S;E	112(J),P;A(P)(D*1),P;E	116(J),V;A(V)(D*1),V;E	120(J),X;A(X)(D*1),X;E	124(J),Z;A(Z)(D*1),Z;E	128(J),d;A(d)(D*1),d;E	132(J),H;A(H)(D*1),H;A	H,4a;E	136(J),H;A(H)(D*1),H;A	H,0a;E	144(J),H;A(H)(D*1),H;R$152,J;A(J)(D*1),J;y$13,F;y$12,G;AY	F,G;y$14,M;AY	G,M;y$15,N;AY	M,N;y$18,S;AY	N,S;y$19,P;AY	S,P;y$22,V;AY	P,V;y$23,X;AY	V,X;y$24,Z;AY	X,Z;y$3,d;AY	Z,d;A	4a,F;y$7,F;AY	d,F;A	0a,G;y$11,G;AY	F,G;y$17,H;AY	G,H;y$21,J;AY	H,J;B	8a,H;A	J,(D)(H*1)
c

TEXT ·Fn30068(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AC	AL,(D);L	M,M;AW	a0;B	32(D),D;E	2(J),F;j	D,F;E	1(J),G;j	D,G;A	J,J;j	D,J;AA(F),F;AA(G),G;AA(J),J;U	a2;a0:
c
a1:z	M;R$4,H;A	X,J;a2:A	H,N;A(D)(N*1),S;A	S,P;v$16,S;A	P,V;y$16,P;Ak$24,P;A	J,X;AE	P,J;v$5,J;A	S,Z;k	J,S;y$16,S;r$16711680,S;A	V,J;r$-16711936,V;AY	S,V;AE	G,P;v$5,P;AA	R13B,S;AE	F,S;v$5,S;R	P,S;k	S,J;W	BL,J;AY	V,J;A	J,(D)(N*1);K	M,$1;T	a1;U	a0

TEXT ·Fn30077(SB),$64-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),G;L	H,H;AW	a0
B	D,m+0(FP)
Q	F,F;Q	M,M;U	a3;a0:Q	D,D;Q	H,H;a1:B	·_consts+2048(SB),F;E(F)(D*8),F;A	F,F;B(G)(F*1),D;Am	H,D
B D,r0+16(FP)
c
a2:z	H;R$4,J;a3:A	J,N;A(G)(N*1),N;L	N,N;Y	a6;K	N,$255;Ad	a4;B	·_consts+2048(SB),S;E(S)(N*8),S;A	S,S;B(G)(S*1),S;U	a5;a4:B	·_consts+2056(SB),S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	ad;B	56(D),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),G;B	Ty13(SB),S;g	P,S;T	ac;A	J,32a;A	N,36a;B	M,40a;A	F,28a;A	H,24a;B(G),H;A	N,J;B	G,F;O	H
B	m+0(FP),H
K	40(H),$0;T	a7;B	32(H),G;A	24a,H;A	28a,F;A	32a,J;B	40a,M;A	36a,N;B	D,S
B	m+0(FP),D
a5:R	N,F;j	S,M;a6:K	H,$1;T	a2;K	F,$255;w	a9;B	·_consts+2056(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	ab;B	56(D),N;s$4,G;B(G)(N*1),S;B	8(G)(N*1),G;B	Ty13(SB),J;g	S,J;T	aa;B	M,48a;B(G),H;A	F,J;B	G,F;O	H
B	m+0(FP),H
K	40(H),$0;Y	a8;a7:Q	D,D
B D,r0+16(FP)
c
a8:B	48a,H;Am	H,D
B D,r0+16(FP)
c
a9:A	F,D;B	M,H;U	a1;aa:B	S,D;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	P,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);AK	D,D

TEXT ·Fn30114(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;AS	a0;A$4432,F;U	a1;a0:C	J,H;A$4,F;y	H,F;C	F,F;j$4432,F;a1:
A	J,l0+8(FP)
C	F,H;AV	H,H;Y	a3;B	D,G;A$2147418112,D;A	F,M;Q	F,F;DIVQ	H;B	32(G),F;A$4294967295,N;g	N,H;AO	a2;Q	D,D;U	a5;a2:AV	D,D;T	a4;Q	D,D;U	a5;a3:B	D,G;A	F,M;a4:B	G,40a;B	G,D;A	M,J;B D,(f);A J,8a;O ·gcasmFwdFn38022(SB);C 16a,D;B	40a,H;B	32(H),F
A	l0+8(FP),J
a5:L	D,D;Y	a6;E	3240(D),H;B$-1,(F)(H*1);E	3236(D),H;A	J,(F)(H*1);E	3248(D),H;AI$-1,(F)(H*1);E	3304(D),H;A$16843009,(F)(H*1);E	3308(D),H;AB$1,(F)(H*1);E	3256(D),H;B$0,(F)(H*1);E	3264(D),H;B$0,(F)(H*1);E	3272(D),H;B$0,(F)(H*1);E	3280(D),H;B$0,(F)(H*1);E	3288(D),H;B$0,(F)(H*1);E	3296(D),H;B$0,(F)(H*1);A	D,H;E	3312(D),J;A	J,(F)(H*1);a6:
A D,r0+16(FP)
c

TEXT ·Fn3016(SB),$48-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
E	28(J),F;j	32(D),F;K(F),$0;Y	a0;B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a1
c
a0:
A	H,l1+12(FP)
B D,(f);O ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),F
A	l1+12(FP),J
E	8(J),G;A$775,(F)(G*1);A	J,G;A	D,(F)(G*1);B	·_consts+160(SB),G;A(G)(F*1),G;L	G,G;Y	a2;B	·_consts+168(SB),M;A(M)(F*1),M;R$24,M;y$5,G;U	a4;a1:
c
a2:
c
a3:R$-32,G;R$32,M;a4:E-16(M),N;A	N,N;W(F)(N*1),N;L	N,N;Y	a6;A	M,36a;A	G,32a;A	M,N;A(F)(N*1),N;E	4(N),S;W(S)(F*1),S;AN$6,S;AH	a5;A	N,S;q(F)(S*1);a5:B	H,D;A	N,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11570(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F;B	D,H
A	l1+12(FP),J
A	32a,G;A	36a,M;a6:K	G,$32;T	a3;U	a2

TEXT ·Fn30161(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	16(J),G;B$0,(F)(G*1);E	8(J),N;B$-34359738368,S;B	S,(F)(N*1);A	J,N;B$254,(F)(N*1);E	24(J),N;B$0,(F)(N*1);L	H,H;Y	a4
B	D,m+0(FP)
A	G,60a;A	N,56a;K	H,$1024;A$1024,S;BA	S,H;A	H,48a;A	H,S;g	S,$2147418112;w	a0;Q	M,M;U	a1;a0:
A	J,l0+8(FP)
A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	48a,H
A	l0+8(FP),J
A	60a,G;A	56a,N;A	D,M
B	m+0(FP),D
a1:L	M,M;Y	a3;A	M,52a;E	20(J),S;A(F)(S*1),S;L	S,S;Y	a2;B	F,64a;E	16(J),G;A	G,G;A(F)(G*1),H;A	M,J;A	S,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB)
B	m+0(FP),D
B	64a,F;A	60a,G;a2:A(F)(G*1),J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),H;A	56a,F;A	48a,G;A	G,(H)(F*1);A	60a,F;A	52a,G;A	G,(H)(F*1);U	a4;a3:E	28(J),H;A$1,(F)(H*1);Q	D,D
A D,r0+16(FP)
c
a4:A$1,D
A D,r0+16(FP)
c

TEXT ·Fn3031(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	J,M;A$21323536,J;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13406(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$9511182,J;A$21324724,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11119(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a1;K	D,$-1;T	a0;A$-1,D;U	a3;a0:B	F,D;A$9257369,J;A$10,H;A$8707918,M;A$1,G
A	l1+12(FP),N
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11939(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;T	a1;A$9247308,J;A$13,H;A$8707918,M;A$1,G
A	l1+12(FP),N
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11939(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;T	a1;A$9196266,J;A$24,H;A$1,M;A$1,G
A	l1+12(FP),N
B D,(f);A J,8a;A H,12a;B M,16a;A G,24a;A N,28a;O ·gcasmFwdFn11936(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;T	a1;A$9227013,J;A$35,H;A$2,M;A$1,G
A	l1+12(FP),N
B D,(f);A J,8a;A H,12a;B M,16a;A G,24a;A N,28a;O ·gcasmFwdFn11936(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;T	a1;A$8663311,J;A$16,H;A$2081,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn10983(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;A$8663311,J;A$16,H;A$2082,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn10982(SB)
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:Q	D,D
A D,r0+16(FP)
c
a2:Q	D,D;a3:
A D,r0+16(FP)
c

TEXT ·Fn30526(SB),$64-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),V;A	96(D),X;A	V,Z;k	X,V;K	V,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
B	32(D),V;E-32(Z),X;A	X,80(D);E	424(J),X;A(X)(V*1),X;A	X,48a;E	56(X),Z;A	Z,52a;A(Z)(V*1),d;L	d,d;T	a1;E	428(J),N;A(N)(V*1),N;R$12,N;j	V,N;C(N),N;B	64(D),S;g	S,N;w	a9;B	56(D),S;s$4,N;B(N)(S*1),P;B	8(N)(S*1),F;B	Ty4(SB),N;g	P,N;T	a8
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
B(F),G;E	16(X),H;O	G
B	m+0(FP),G
K	40(G),$0;T	a2;L	D,D;Y	a5;B	32(G),V;A	52a,X;A$1,(V)(X*1);B	G,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A	48a,X;A	52a,Z;a1:E	316(J),d;E	432(J),F;A(F)(V*1),F;R$4,F;j	V,F;C(F),F;B	64(D),N;A(d)(V*1),V;g	N,F;w	a7;B	56(D),d;s$4,F;B(F)(d*1),N;B	8(F)(d*1),F;B	Ty14(SB),d;g	N,d;T	a6;A	V,44a;B(F),Z;E	16(X),d;R$60,X;A	H,N;A	M,S;A	G,P;A	d,H;A	X,M;A	V,G;O	Z
B	m+0(FP),V
K	40(V),$0;Y	a3;a2:
c
a3:B	32(V),D;A	48a,H;R$60,H;A(H)(D*1),H;A	44a,F;K	H,F;AO	a4;B	V,G;U	a5;a4:A	52a,H;B$0,(D)(H*1);B	V,G;a5:R$32,80(G)
c
a6:B	N,D;B	d,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	P,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn30530(SB),$64-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),V;A	96(D),X;A	V,Z;k	X,V;K	V,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
B	32(D),V;E-32(Z),X;A	X,80(D);E	424(J),X;A(X)(V*1),X;A	X,48a;E	56(X),Z;A	Z,52a;A(Z)(V*1),d;L	d,d;T	a1;E	428(J),N;A(N)(V*1),N;R$16,N;j	V,N;C(N),N;B	64(D),S;g	S,N;w	a9;B	56(D),S;s$4,N;B(N)(S*1),P;B	8(N)(S*1),F;B	Ty4(SB),N;g	P,N;T	a8
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
B(F),G;E	16(X),H;O	G
B	m+0(FP),G
K	40(G),$0;T	a2;L	D,D;Y	a5;B	32(G),V;A	52a,X;A$1,(V)(X*1);B	G,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A	48a,X;A	52a,Z;a1:E	316(J),d;E	432(J),F;A(F)(V*1),F;R$8,F;j	V,F;C(F),F;B	64(D),N;A(d)(V*1),V;g	N,F;w	a7;B	56(D),d;s$4,F;B(F)(d*1),N;B	8(F)(d*1),F;B	Ty14(SB),d;g	N,d;T	a6;A	V,44a;B(F),Z;E	16(X),d;R$60,X;A	H,N;A	M,S;A	G,P;A	d,H;A	X,M;A	V,G;O	Z
B	m+0(FP),V
K	40(V),$0;Y	a3;a2:
c
a3:B	32(V),D;A	48a,H;R$60,H;A(H)(D*1),H;A	44a,F;K	H,F;AO	a4;B	V,G;U	a5;a4:A	52a,H;B$0,(D)(H*1);B	V,G;a5:R$32,80(G)
c
a6:B	N,D;B	d,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	P,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn30534(SB),$64-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),V;A	96(D),X;A	V,Z;k	X,V;K	V,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
B	32(D),V;E-32(Z),X;A	X,80(D);E	424(J),X;A(X)(V*1),X;A	X,48a;E	56(X),Z;A	Z,52a;A(Z)(V*1),d;L	d,d;T	a1;E	428(J),N;A(N)(V*1),N;R$20,N;j	V,N;C(N),N;B	64(D),S;g	S,N;w	a9;B	56(D),S;s$4,N;B(N)(S*1),P;B	8(N)(S*1),F;B	Ty4(SB),N;g	P,N;T	a8
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
B(F),G;E	16(X),H;O	G
B	m+0(FP),G
K	40(G),$0;T	a2;L	D,D;Y	a5;B	32(G),V;A	52a,X;A$1,(V)(X*1);B	G,D
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A	48a,X;A	52a,Z;a1:E	316(J),d;E	432(J),F;A(F)(V*1),F;R$12,F;j	V,F;C(F),F;B	64(D),N;A(d)(V*1),V;g	N,F;w	a7;B	56(D),d;s$4,F;B(F)(d*1),N;B	8(F)(d*1),F;B	Ty14(SB),d;g	N,d;T	a6;A	V,44a;B(F),Z;E	16(X),d;R$60,X;A	H,N;A	M,S;A	G,P;A	d,H;A	X,M;A	V,G;O	Z
B	m+0(FP),V
K	40(V),$0;Y	a3;a2:
c
a3:B	32(V),D;A	48a,H;R$60,H;A(H)(D*1),H;A	44a,F;K	H,F;AO	a4;B	V,G;U	a5;a4:A	52a,H;B$0,(D)(H*1);B	V,G;a5:R$32,80(G)
c
a6:B	N,D;B	d,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	P,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn30594(SB),$0-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),D;E	312(J),H;A(H)(D*1),F;L	F,F;AW	a0;A	G,G;A(D)(G*1),G;Q	N,N;U	a1;a0:
c
a1:E	112(J),S;A(S)(D*1),S;L	S,S;Y	a2;E(G)(N*4),F;A	F,F;E(M)(N*4),P;A	P,P;A(F)(D*1),F;A(P)(D*1),P;A	F,V;U	a4;a2:q	N;K	F,N;AS	a1;U	a0;a3:q	P;a4:A	P,X;W(D)(X*1),X;E	1(F),Z;A	Z,Z;AB	R12B,(D)(Z*1);A	F,Z;AB	R12B,(D)(Z*1);R$2,F;E(V)(S*1),X;K	F,X;AH	a3;A(H)(D*1),F;U	a2

TEXT ·Fn30764(SB),$0-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a0;L	H,H;Y	a0;B	32(D),D;E	4(J),F;AJ(F)(D*1),G;C(G),G;E	12(H),M;j	D,M;C(M),M;AP	G,M;A	J,J;AJ(J)(D*1),N;C(N),N;E	8(H),S;j	D,S;C(S),S;AP	N,S;B	M,P;An$63,M;AJ(M)(P*1),M;AJ	32768(M),M;AU$16,M;B	S,P;An$63,S;AJ(S)(P*1),S;AJ	32768(S),S;AU$16,S;R	S,M;A	M,(D)(F*1);E	4(H),F;j	D,F;C(F),F;AP	G,F;A	H,H;j	D,H;C(H),H;AP	H,N;B	F,H;An$63,F;AJ(F)(H*1),H;AJ	32768(H),H;AU$16,H;B	N,F;An$63,N;AJ(N)(F*1),F;AJ	32768(F),F;AU$16,F;R	F,H;A	H,(D)(J*1);a0:
c

TEXT ·Fn30936(SB),$0-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),D;A	J,H;A(D)(H*1),H;E	176(H),F;W(D)(F*1),F;AN$3,F;AO	a0;E	56(J),F;j	D,F;C(F),F;E	70(H),G;j	D,G;AR(G),G;AP	F,G;E	60(J),M;B	G,N;An$63,G;AJ(G)(N*1),G;AJ	32768(G),G;AU$16,G;R$32,G;r$-64,G;A	G,(D)(M*1);E	72(H),G;j	D,G;AR(G),G;AP	F,G;E	64(J),M;B	G,N;An$63,G;AJ(G)(N*1),G;AJ	32768(G),G;AU$16,G;R$32,G;r$-64,G;A	G,(D)(M*1);R$74,H;j	D,H;AR(H),H;AP	H,F;E	68(J),H;B	F,J;An$63,F;AJ(F)(J*1),F;AJ	32768(F),F;AU$16,F;R$32,F;r$-64,F;A	F,(D)(H*1);a0:
c

TEXT ·Fn30976(SB),$80-12
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	ag;a0:B	32(D),G;E-32(N),M;A	M,80(D);E	40(J),M;A(M)(G*1),N;A(G)(N*1),N;L	N,N;Y	a3
B	D,m+0(FP)
A	M,68a;A	J,N;A(N)(G*1),N;E	552(N),S;R$96,N;A(N)(G*1),N;R$4,N;A(N)(G*1),N;A(S)(G*1),S;L	N,N;T	a1;Q	H,H;U	a7;a1:E	16(N),P;A(P)(G*1),P;L	P,P;T	a2;Q	H,H;U	a7;a2:A	S,56a;A	N,64a;A	P,52a;E	20(N),F;U	a5;a3:R$32,80(D)
c
a4:B	F,D;A	M,F;a5:A	F,60a;A	F,F;A(F)(G*1),F;A	F,48a;A	F,F;A(F)(G*1),F;R$8,F;A(F)(G*1),J;A$8657792,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a6;A	60a,M;R$4,M;A	52a,N;A	64a,S;E(S)(N*4),P;E	20(P),P;K	P,M;Ad	a4;B	F,D;A	68a,M;A	56a,S;Q	H,H;U	a7;a6:B	F,D;A	68a,M;A	56a,S;A	48a,H;a7:L	H,H;Y	ab;L	S,S;Y	ab;A	S,N;A(G)(N*1),N;L	N,N;Y	ab;B	64(D),G;C	N,N;g	G,N;w	af;B	56(D),G;s$4,N;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty9(SB),J;g	S,J;T	ae;B(F),G;A	H,J;n$-24;O	G;n$24
B	m+0(FP),H
K	40(H),$0;T	a9;B	32(H),G;L	D,D;T	a8;B	H,D;A	68a,M;U	ab;a8:A	68a,M;A(M)(G*1),N;E	8(D),S;j	G,S;C(S),S;B	64(H),P;A(N)(G*1),J;g	P,S;w	ad;B	56(H),G;s$4,S;B(S)(G*1),D;B	8(S)(G*1),F;B	Ty3(SB),G;g	D,G;T	ac;B(F),G;B	H,D;n$-24;O	G;n$24
B	m+0(FP),H
K	40(H),$0;Y	aa;a9:
c
aa:B	32(H),G;B	H,D;A	68a,M;ab:A(G)(M*1),H;A$0,(G)(H*1);U	a3;ac:B	G,J;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	S,D;B	Ty1(SB),H;O	Tsig(SB);af:O	Tbnd(SB);ag:U	ag

TEXT ·Fn3098(SB),$104-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;T	a0;A$27981276,J;a0:A	J,72a;B	32(D),H;E	4(J),F;A(F)(H*1),F;K	F,$31;Ad	a1;B	·_consts+176(SB),G;E(G)(F*4),F;A	F,F;A(F)(H*1),H;U	a9;a1:E	128(F),G;K	G,$8;Ad	a2;B	·_consts+184(SB),G;E(G)(F*4),F;A	F,F;A(F)(H*1),H;U	a9;a2:E-65536(F),G;K	G,$34;Ad	a3;B	·_consts+192(SB),G;E(G)(F*4),F;A	F,F;A(F)(H*1),H;U	a9;a3:E-65792(F),G;K	G,$32;Ad	a4;B	·_consts+200(SB),G;E(G)(F*4),F;A	F,F;A(F)(H*1),H;U	a9;a4:E-66048(F),G;K	G,$13;Ad	a5;B	·_consts+208(SB),G;E(G)(F*4),F;A	F,F;A(F)(H*1),H;U	a9;a5:E-66304(F),G;K	G,$21;Ad	a6;B	·_consts+216(SB),G;E(G)(F*4),F;A	F,F;A(F)(H*1),H;U	a9;a6:E-66560(F),G;K	G,$8;Ad	a7;B	·_consts+224(SB),G;E(G)(F*4),F;A	F,F;A(F)(H*1),H;U	a9;a7:A	F,G;r$-2,F;K	F,$66816;T	a8;B	·_consts+232(SB),F;E(F)(G*4),F;A	F,F;A(F)(H*1),H;U	a9;a8:A$9160398,H;a9:
B	D,m+0(FP)
A	H,84a;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	72a,G;A	G,G;A(G)(F*1),J;L	J,J;Y	aa;E	16(J),P;A(P)(F*1),F;R$20,J;A$9614983,M;A$2,G;A	84a,N;A	D,S;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn13786(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	ab
A D,r0+16(FP)
c
aa:A	D,80a;E	28(D),J;r$-8,J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	ac;ab:Q	D,D
A D,r0+16(FP)
c
ac:B	32(H),F;E	16(D),G;A	80a,M;A	M,(F)(G*1);E	8(D),G;B$0,(F)(G*1);A	D,G;B$94489280513,N;B	N,(F)(G*1);L	M,M;Y	ad;A	D,76a;B	F,88a;E	20(D),J;B	H,D;A	84a,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	76a,D;B	88a,F;A	80a,M;ad:E(D)(M*1),H;E	20(H),H;A	H,H;AB$0,(F)(H*1)
A D,r0+16(FP)
c

TEXT ·Fn31101(SB),$80-12
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	ag;a0:B	32(D),G;E-32(N),M;A	M,80(D);E	40(J),M;A(M)(G*1),N;A(G)(N*1),N;L	N,N;Y	a3
B	D,m+0(FP)
A	M,68a;A	J,N;A(N)(G*1),N;E	320(N),S;R$96,N;A(N)(G*1),N;R$4,N;A(N)(G*1),N;A(S)(G*1),S;L	N,N;T	a1;Q	H,H;U	a7;a1:E	16(N),P;A(P)(G*1),P;L	P,P;T	a2;Q	H,H;U	a7;a2:A	S,56a;A	N,64a;A	P,52a;E	20(N),F;U	a5;a3:R$32,80(D)
c
a4:B	F,D;A	M,F;a5:A	F,60a;A	F,F;A(F)(G*1),F;A	F,48a;A	F,F;A(F)(G*1),F;R$8,F;A(F)(G*1),J;A$8657792,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	a6;A	60a,M;R$4,M;A	52a,N;A	64a,S;E(S)(N*4),P;E	20(P),P;K	P,M;Ad	a4;B	F,D;A	68a,M;A	56a,S;Q	H,H;U	a7;a6:B	F,D;A	68a,M;A	56a,S;A	48a,H;a7:L	H,H;Y	ab;L	S,S;Y	ab;A	S,N;A(G)(N*1),N;L	N,N;Y	ab;B	64(D),G;C	N,N;g	G,N;w	af;B	56(D),G;s$4,N;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty9(SB),J;g	S,J;T	ae;B(F),G;A	H,J;n$-24;O	G;n$24
B	m+0(FP),H
K	40(H),$0;T	a9;B	32(H),G;L	D,D;T	a8;B	H,D;A	68a,M;U	ab;a8:A	68a,M;A(M)(G*1),N;E	8(D),S;j	G,S;C(S),S;B	64(H),P;A(N)(G*1),J;g	P,S;w	ad;B	56(H),G;s$4,S;B(S)(G*1),D;B	8(S)(G*1),F;B	Ty3(SB),G;g	D,G;T	ac;B(F),G;B	H,D;n$-24;O	G;n$24
B	m+0(FP),H
K	40(H),$0;Y	aa;a9:
c
aa:B	32(H),G;B	H,D;A	68a,M;ab:A(G)(M*1),H;A$0,(G)(H*1);U	a3;ac:B	G,J;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);ae:B	S,D;B	Ty1(SB),H;O	Tsig(SB);af:O	Tbnd(SB);ag:U	ag

TEXT ·Fn31119(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	16(J),G;A(G)(F*1),G;L	G,G;Y	a0;R$20,J;A(J)(F*1),J;A	G,M;v$1,M;Q	D,D;U	a2;a0:Q	D,D
A D,r0+16(FP)
c
a1:A	P,H;A	S,G;a2:A	M,N;y$4,M;R	J,M;A	M,M;A(M)(F*1),M;K	H,M;Y	a8;Ad	a3;A	N,G;a3:w	a4;E	1(N),D;a4:A	G,S;k	D,G;v$1,G;A	H,P;k	M,H;R	N,H;R	D,G;K	D,H;w	a5;A	G,M;U	a6;a5:A	G,M;A	H,G;a6:K	S,H;w	a7;A	G,M;a7:K	D,S;AH	a1;U	a0;a8:E	1(N),D
A D,r0+16(FP)
c

TEXT ·Fn3115(SB),$112-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),F;A	F,80a;E-16(F),N;B	32(D),S;A	N,80(D);L	M,M;AD	a0;A	G,H;A$15,(S)(H*1);U	a6;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
E	1(M),H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn35525(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;B	32(F),V
A	l3+20(FP),P
A	P,X;B	X,96a;A$0,(V)(X*1);A	80a,M;E-4(M),X;A	X,92a;A$0,(V)(X*1)
A	l0+8(FP),X
E	12(X),Z;A	Z,88a;A(Z)(V*1),H;R$4,X;A	X,84a;l(X)(V*1),V;R$-4,M;L$2,V;A$29,V;u	V,H;A	D,J
A	l1+12(FP),G
A	l2+16(FP),N
A$-1,S;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;O ·gcasmFwdFn35784(SB)
B	m+0(FP),D
B	32(D),F;A	92a,V;A(V)(F*1),V;K	V,$-1;Af	a4;A	84a,H;l(H)(F*1),G;AN$4,G;AO	a4;A	88a,M;A(M)(F*1),M;L$2,G;A$29,N;u	N,M;K	V,$-1;T	a3
A	l0+8(FP),J
E	16(J),N;A(N)(F*1),N;AN$1,G;AO	a1;E	6(J),N;a1:L	M,M;AW	a2;A	N,S;U	ae;a2:A	N,M;U	ad;a3:K	V,M;Aa	V,M;U	aa;a4:B	96a,H;A(F)(H*1),H;L	H,H;AS	a5;Q	H,H;U	a9;a5:
A	l0+8(FP),J
a6:B D,(f);A J,8a;O ·gcasmFwdFn35503(SB)
B	m+0(FP),H
K	40(H),$0;Y	a8;a7:Q	D,D
A D,r0+24(FP)
c
a8:B	H,D;A$-1,H;a9:A	80a,F;A	F,80(D);A	H,D
A D,r0+24(FP)
c
aa:K	M,$1023;AS	ab;r$31,G;y$5,M;AY	M,G
A	l0+8(FP),J
U	ac;ab:
A	l0+8(FP),J
E	8(J),N;A	M,(F)(N*1);AY$-32,G;ac:r$65519,G;AI	G,(F)(H*1);U	a4;ad:k	M,N;Ak$1,N;A	N,M;U	aa;ae:A	N,P;l(P)(F*1),P;L	P,P;Y	af;R$2,N;E(S)(M*2),P;K	P,N;Ad	ae;A	S,M;U	ad;af:A	S,M;U	ad

TEXT ·Fn31200(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	16(J),G;A(G)(F*1),G;L	G,G;Y	a0;R$20,J;A(J)(F*1),J;A	G,M;v$1,M;Q	D,D;U	a2;a0:Q	D,D
A D,r0+16(FP)
c
a1:A	P,H;A	M,N;A	G,M;A	N,G;a2:E(J)(M*8),N;A	N,N;A(F)(N*1),N;K	H,N;Y	a9;AH	a3;E	1(M),D;K	H,N;a3:AO	a4;A	M,G;U	a5;a4:A	G,S;A	M,G;A	S,M;a5:E(D)(M*1),S;A	H,P;k	N,H;R	G,H;v$1,S;K	D,H;w	a6;A	S,G;U	a7;a6:A	S,G;A	H,S;a7:K	M,H;w	a8;A	S,G;a8:K	M,D;Ad	a1;U	a0;a9:E(J)(M*8),H;E	4(H),H;A	H,H;l(F)(H*1),H;q	H;l	H,D
A D,r0+16(FP)
c

TEXT ·Fn3153(SB),$64-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	96(D),G;A	F,M;k	G,F;K	F,$65536;AD	a0;O Hp0(SB);U	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
E-32(M),H;A	H,80(D);Q	J,J;B D,(f);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),H
A	l0+8(FP),F
E	28(F),G;A(H)(G*1),G;L	G,G;Y	a1;B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a4;U	a6;a1:R$16,F;A(F)(H*1),J;A	J,52a;R$-16,J;B D,(f);A J,8a;O ·gcasmFwdFn3096(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G;A	52a,N;R$-8,N;A	N,N;A(N)(G*1),J;L	J,J;Y	a3;E	64(J),M;A(M)(G*1),M;R$12,M;A(M)(G*1),M;L	M,M;Y	a2;B	64(D),G;C	M,M;g	G,M;w	a8;B	56(D),G;s$4,M;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty10(SB),G;g	N,G;T	a7;B(F),G
A	l1+12(FP),H
n$-24;O	G;n$24
B	m+0(FP),G
K	40(G),$0;T	a4;B	G,H;U	a6;a2:E	72(J),H;B(G)(H*1),H
A	l1+12(FP),F
E	8(F),J;A$4,(G)(J*1);A	F,F;B	H,(G)(F*1);B	D,H;U	a6;a3:Q	J,J;A$8641336,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:
c
a5:B	F,H;a6:R$32,80(H)
c
a7:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:U	a9

TEXT ·Fn31600(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,F;A(F)(H*1),F;L	F,F;Y	a1;R$12,J;A(J)(H*1),J;L	F,F;AS	a0;Q	G,G;U	a5;a0:A	J,D;Q	G,G;U	a3;a1:Q	D,D
A D,r0+16(FP)
c
a2:R$4,J;a3:A	J,M;A(H)(M*1),M;L	M,M;T	a4;q	G;K	F,G;T	a2;A	D,J;A	F,G;U	a5;a4:A	D,J;a5:E(J)(G*4),F;A	F,F;A(F)(H*1),F;Ac$28,G,J;AN$0,F;AH	a6;U	a8;a6:A	J,D
A D,r0+16(FP)
c
a7:v$4,G;A	G,F;a8:A	F,G;r$15,F;B	·_consts+2064(SB),M;E(M)(F*4),M;A	M,M;R(H)(M*1),J;L	F,F;Y	a7;U	a6

TEXT ·Fn31621(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	H,H;AW	a2;B	32(D),F;A	J,G;A(F)(G*1),N;K	N,H;AW	a0;E	12(J),N;A(F)(N*1),N;Q	J,J;U	a4;a0:A$0,(F)(G*1);E	8(J),G;A$0,(F)(G*1);E	4(J),G;A(G)(F*1),M;L	M,M;AW	a1;y$2,M;L	M,M;Y	a1;E	12(J),G;A(F)(G*1),J;Q	H,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);a1:
c
a2:
c
a3:A	S,J;a4:E(N)(H*4),S;A	S,S;A(F)(S*1),S;A	N,P;A	S,(F)(P*1);R$4,N;E	1(J),S;A(F)(G*1),M;A	M,P;k	H,P;K	P,S;AS	a3;A	M,S;k	J,S;z	S;L	S,S;AW	a6;y$2,S;L	S,S;Y	a5
A	H,l1+12(FP)
B	F,56a;B	G,48a;A	N,J;Q	H,H;A	S,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB)
A	l1+12(FP),H
B	56a,F;B	48a,G;a5:A(F)(G*1),M;a6:k	H,M;A	M,(F)(G*1);U	a2

TEXT ·Fn31681(SB),$48-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a9;a0:B	32(D),G;E-32(N),M;A	M,80(D);A	H,M;A(M)(G*1),N;L	N,N;AW	a1;B	D,G;Aj	X1,X1;U	a6;a1:E	140(J),N;W(N)(G*1),S;AN$0,S;AH	a5;A	J,S;A(G)(S*1),S;R$124,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a8;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),F;B	Ty10(SB),G;g	P,G;T	a7
B	D,m+0(FP)
A	J,l0+8(FP)
B	M,32a;A	N,28a;B(F),G;O	G
B	m+0(FP),G
K	40(G),$0;T	a4;B	32(G),D;B	32a,H;A(H)(D*1),F;L	F,F;AW	a2;Aj	X1,X1;U	a6;a2:A	28a,F;W(F)(D*1),J;A	J,M;r$20,J;K	J,$4;A$-12,J;A$-10,N;Ah	N,J;r	M,J;AY$1,J;AB	BL,(D)(F*1);A(H)(D*1),H;L	H,H;AW	a3;Aj	X1,X1;U	a6;a3:
A	l0+8(FP),J
B	D,H;B	G,D;B	H,G;U	a5;a4:Aj	X0,X0
AF X0,r0+16(FP)
c
a5:E	128(J),H;AF(G)(H*1),X1;B	D,G;a6:R$32,80(G);MOVUPS	X1,X0
AF X0,r0+16(FP)
c
a7:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:AK	D,D;U	a9

TEXT ·Fn3179(SB),$88-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;E	28(H),G;A(F)(G*1),G;K	G,$1;T	a3
A	J,l0+8(FP)
A	M,l2+16(FP)
E	16(H),G;E	56(H),N;W(F)(N*1),N;A(G)(F*1),G;A	G,72a;E	48(H),S;K	N,$6;T	a0;A	S,H;A(H)(F*1),H;U	a1;a0:A	S,76a;A	S,J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11520(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;Y	a2;A	72a,G;A	D,H;B	F,D;a1:A	H,68a;E-8(G),J;B D,(f);A J,8a;O ·gcasmFwdFn3105(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A	72a,J;R$-56,J;A	68a,M;R$20,M
A	l0+8(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn3180(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	32(F),H
A	l2+16(FP),F
R$8,F;L	D,D;A$2,D;A$3,J;u	J,D;A	D,(H)(F*1)
c
a2:B	F,D;A$9,H;A$1,F;A$4,J;A	76a,G;U	a4;a3:A$1,J;A	J,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$1,H;Q	F,F;Q	J,J;Q	G,G;a4:Q	M,M;A	G,N;A	J,G;A	H,J;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
K	40(F),$0;T	a5
c
a5:
c

TEXT ·Fn31806(SB),$88-40
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
A	80(D),G;A	96(D),N;A	G,S;k	N,G;B	32(D),N;K	G,$65536;AD	a0;O Hp0(SB);U	a8;a0:E-32(S),G;A	G,80(D);L	M,M;Af	a1;A	M,G;A$2643056798,S;AP	S,G;AU$35,G;E(G)(G*2),S;E(G)(S*4),S;k	S,M;U	a2;a1:At	M;A	M,S;A$2643056798,P;AP	P,S;AU$35,S;E(S)(S*2),P;E(S)(P*4),P;k	M,P;At	S;E	12(P),M;C	S,G;a2:A	J,S;A(N)(S*1),S;R$228,S;j	S,N;C(N),N;B	64(D),S;C	H,P;AJ(G)(P*1),V;g	S,N;w	a7;B	56(D),S;s$4,N;B(S)(N*1),X;B	8(S)(N*1),F;B	Ty9(SB),N;g	X,N;T	a6
B	D,m+0(FP)
B	P,56a;B	V,72a;A	M,52a;B	G,64a;B(F),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;T	a5;A	D,48a;B	72a,F;AV	F,F;Af	a3;B	F,D;A$4,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;U	a4;a3:B	56a,H;B	64a,F;AJ(F)(H*1),D;AJ	1(D),D;A$4,J;B D,(f);B J,8a;O Hp236(SB);B 16a,D;DECQ	D;a4:
B	m+0(FP),H
R$32,80(H);A	52a,H;Ac$30,H,H;B	72a,F;Ay$365,F,F;A	H,H;j	F,H;A	48a,F;C	F,F;j	F,H;AJ(D)(H*1),D;AJ-1(D),D
B D,r0+32(FP)
c
a5:Q	D,D
B D,r0+32(FP)
c
a6:B	X,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:AK	D,D;U	a8

TEXT ·Fn31849(SB),$32-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;B	32(D),M;K	G,$65536;AD	a0;O Hp0(SB);U	ae;a0:E-32(N),G;A	G,80(D);K	H,J;T	a1;A$1,H;U	a9;a1:A	J,G;A(G)(M*1),G;R$-4,G;A	G,G;A(G)(M*1),G;R$4,G;A(G)(M*1),G;A	H,N;A(N)(M*1),N;R$-4,N;A	N,N;A(N)(M*1),N;R$4,N;A(N)(M*1),N;K	N,G;T	a8;E	76(J),G;A(G)(M*1),G;L	G,G;T	a2;Q	H,H;U	a9;a2:E	76(H),N;A	G,S;A(S)(M*1),S;R$20,S;j	M,S;C(S),S;B	64(D),P;A(N)(M*1),M;g	P,S;w	ad;B	56(D),N;s$4,S;B(S)(N*1),P;B	8(S)(N*1),F;B	Ty4(SB),N;g	P,N;T	ac
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B(F),N;A	G,J;A	M,H;O	N
B	m+0(FP),G
K	40(G),$0;T	a5;L	D,D;T	a3;B	G,D;Q	H,H;U	a9;a3:B	32(G),M
A	l0+8(FP),N
E	80(N),S;A(S)(M*1),J;L	J,J;T	a4;B	G,D;Q	H,H;U	a9;a4:
A	l1+12(FP),S
E	80(S),P;A	J,V;A(V)(M*1),V;R$12,V;j	M,V;C(V),V;B	64(G),X;A(P)(M*1),H;g	X,V;w	ab;B	56(G),M;s$4,V;B(V)(M*1),D;B	8(V)(M*1),F;B	Ty4(SB),M;g	D,M;T	aa;B(F),M;B	G,D;O	M
B	m+0(FP),G
K	40(G),$0;Y	a6;a5:Q	D,D
A D,r0+16(FP)
c
a6:L	D,D;T	a7;B	G,D;Q	H,H;U	a9;a7:B	32(G),H
A	l0+8(FP),F
R$88,F;A(F)(H*1),F
A	l1+12(FP),J
R$88,J;A(J)(H*1),H;K	H,F;AZ	CL;W	CL,H;B	G,D;U	a9;a8:Q	H,H;a9:R$32,80(D);A	H,D
A D,r0+16(FP)
c
aa:B	M,J;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	P,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);ae:AK	D,D;U	ae

TEXT ·Fn31870(SB),$48-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	ab;a0:B	32(D),G;E-16(M),N;A	N,80(D);E	76(J),N;A(N)(G*1),N;L	N,N;Y	a1;R$140,N;W(G)(N*1),N;E-4(M),S;A$0,(G)(S*1);AN$4,N;AH	a2;Q	H,H;U	a6;a1:E-4(M),N;A$0,(G)(N*1);a2:A	J,N;A(N)(G*1),S;R$112,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	aa;B	56(D),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),F;B	Ty5(SB),G;g	P,G;T	a9
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,24a;B	N,32a;B(F),G;R$-4,M;A	M,28a;Q	H,H;O	G
B	m+0(FP),G
K	40(G),$0;T	a4;L	D,D;T	a3;B	G,D;A	24a,M;Q	H,H;U	a6;a3:B	32(G),N;B	32a,S;A(S)(N*1),S;R$112,S;j	S,N;C(N),N;B	64(G),S;g	S,N;w	a8;B	56(G),S;s$4,N;B(N)(S*1),D;B	8(N)(S*1),F;B	Ty5(SB),J;g	D,J;T	a7;B(F),N;B	G,D
A	l0+8(FP),J
A$1,H;A	28a,M;O	N
B	m+0(FP),G
K	40(G),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:L	D,D;Al	CL;W	CL,H;B	G,D;A	24a,M;a6:A	M,80(D);A	H,D
A D,r0+16(FP)
c
a7:B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);ab:AK	D,D;U	ab

TEXT ·Fn31901(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	H,G;A	J,N;A(N)(F*1),N;E	4(N),S;l(S)(F*1),S;A(G)(F*1),G;AN$0,S;AO	a0;E	4(G),H;l(F)(H*1),H;A	H,F;U	a3;a0:E	4(G),P;l(F)(P*1),P;AN$0,P;AO	a1;Q	F,F;U	a3;a1:E	8(N),V;A(V)(F*1),V;E	8(G),X;A(X)(F*1),X;AR	S,Z;A	Z,d;v$5,Z;AR	P,P;A	P,H;v$5,P;L	d,d;Aa	V,Z;L	H,H;Aa	X,P;K	P,Z;Y	a2;Q	F,F;U	a3;a2:E	16(G),P;A(P)(F*1),P;R$6,G;E	16(N),V;A(V)(F*1),J;E	6(N),F;E(Z)(Z*1),M;L$2,H;u	G,P;L$2,S;u	F,J;A	P,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,D;L	D,D;AZ	DL;W	DL,F;a3:r$1,F;A	F,D
A D,r0+16(FP)
c

TEXT ·Fn32007(SB),$48-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;Af	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;E-32(N),M;A	M,80(D);A	J,M;A$25840664,(G)(M*1);Q	H,H;U	a3;a0:O Hp0(SB);a1:AK	D,D;U	a1;a2:R$8,H;a3:A	H,28a;E(H)(J*1),M;E	4(M),M;A	M,M;A(M)(G*1),N;L	N,N;Y	a4;A	N,S;A(S)(G*1),S;R$4,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	aa;B	56(D),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),F;B	Ty3(SB),G;g	P,G;T	a9;B	M,32a;B(F),H;A	N,J;O	H
B	m+0(FP),D
K	40(D),$0;T	a6;B	32(D),G;B	32a,M;A$0,(G)(M*1);A	28a,H
A	l0+8(FP),J
a4:E(H)(J*1),M;E	8(M),M;A	M,M;A(M)(G*1),N;L	N,N;Y	a5;A	N,S;A(S)(G*1),S;R$4,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a8;B	56(D),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),F;B	Ty3(SB),G;g	P,G;T	a7;B	M,32a;B(F),H;A	N,J;O	H
B	m+0(FP),D
K	40(D),$0;T	a6;B	32(D),G;B	32a,M;A$0,(G)(M*1);A	28a,H
A	l0+8(FP),J
a5:K	H,$200;T	a2;R$32,80(D);A	J,D
A D,r0+16(FP)
c
a6:Q	D,D
A D,r0+16(FP)
c
a7:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);AK	D,D

TEXT ·Fn32108(SB),$0-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	H,H;Y	a3;B	32(D),D;E	16(J),F;A(F)(D*1),F;L	F,F;AS	a3;E	12(J),F;A(F)(D*1),J;E	4(J),G;A(D)(G*1),G;L	G,G;AW	a3;R$16,J;A(D)(J*1),J;E(J)(G*4),J;E-4(J),J;A	J,J;R	H,(D)(J*1);E-2(G),J;A(F)(D*1),F;K	G,$1;T	a0;Q	M,M;U	a2;a0:E	4(F),M;A(D)(M*1),M;K	M,J;AS	a1;Q	M,M;U	a2;a1:E	16(F),M;A(D)(M*1),M;E(M)(G*4),M;E-8(M),M;A	M,M;A(D)(M*1),M;a2:L	J,J;Af	a3;E	4(F),N;A(D)(N*1),N;K	N,J;AW	a3;R$16,F;A(D)(F*1),F;E(F)(G*4),F;E-8(F),F;A	F,F;R	M,H;A	H,(D)(F*1);a3:
c

TEXT ·Fn32244(SB),$48-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),N;A	96(D),S;A	N,P;k	S,N;K	N,$65536;AD	a0;O Hp0(SB);U	ac;a0:B	32(D),N;E-16(P),S;A	S,80(D);A	G,G;A(G)(N*1),V;L	V,V;AW	a1;Q	F,F;U	a8;a1:A	J,V;A(V)(N*1),V;R$228,V;j	V,N;C(N),N;B	64(D),V;g	V,N;w	ab;B	56(D),V;s$4,N;B(V)(N*1),X;B	8(V)(N*1),F;B	Ty9(SB),N;g	X,N;T	aa
B	D,m+0(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	P,28a;A	S,24a;B	G,32a;B(F),H;O	H
B	m+0(FP),H
K	40(H),$0;T	a9;B	32(H),F;A	28a,J;E-8(J),G;A$0,(F)(G*1);A	24a,M;A	M,M;B$0,(F)(M*1);B	·_consts+2072(SB),N;B	32a,S;A(S)(F*1),P;A(N)(F*1),N;L	P,P;AS	a4;E	8(N),P;A(P)(F*1),P;K	D,P;Af	a2;k	P,D;E	4(N),P;A(P)(F*1),P;K	P,D;AW	a2;A	N,N;A(N)(F*1),N;E(N)(D*4),N;A	N,N;A(N)(F*1),N;L	N,N;T	a3;a2:A$1,(F)(S*1);U	a4;a3:W	R8B,P;A	P,(F)(G*1);E-12(J),P;A	N,V;v$8,N;W	R8B,N;A	N,(F)(P*1);A	V,N;Ak$16,V;K	N,$-2147483391;A$-1,N;Ah	N,V;A	V,(F)(M*1);a4:A(F)(S*1),N;L	N,N;AW	a5;B	H,D;A	J,P;Q	F,F;U	a8;a5:A(M)(F*1),M
A	l1+12(FP),N
K	M,N;Y	a6;B	H,D;A	J,P;A$1,F;U	a8;a6:E-12(J),M;A(M)(F*1),M;z	M
A	l2+16(FP),N
K	N,M;Y	a7;B	H,D;A	J,P;A$1,F;U	a8;a7:A(G)(F*1),F;B	H,D;A	J,P;a8:A	P,80(D);A	F,D
A D,r0+24(FP)
c
a9:Q	D,D
A D,r0+24(FP)
c
aa:B	X,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:AK	D,D;U	ac

TEXT ·Fn32268(SB),$96-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AC	AL,(D);A$284,J;B D,(f);A J,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),F;L	D,D;T	a0
A	l0+8(FP),D
A	D,H;A$0,(F)(H*1)
A	l2+16(FP),H
A	H,H;A(H)(F*1),J;L	J,J;AS	a4;A$7,(F)(H*1)
A D,r0+24(FP)
c
a0:A	D,72a;A	D,G;B	G,80a;A$25842336,(F)(G*1);E	4(D),J;A	J,76a;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn32068(SB);C 16a,D
B	m+0(FP),D
B	32(D),H;A	72a,F;E	280(F),G;A$0,(H)(G*1);E	148(F),G;AB$0,(H)(G*1);E	144(F),G;A$8,(H)(G*1);E	140(F),G;E	152(F),M;A	M,(H)(G*1);E	136(F),G;AB$0,(H)(G*1)
A	l0+8(FP),G
A	G,M;A	F,(H)(M*1);B	80a,N;A$25849244,(H)(N*1)
A	l2+16(FP),N
A	N,S;A(S)(H*1),S;L	S,S;AW	a1;A	G,D;U	a4;a1:B	M,80a;R$132,F;A(F)(H*1),H;A	76a,J
A	l1+12(FP),M
A$49,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn32077(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),F;B	80a,P;A(P)(F*1),J
A	l1+12(FP),P
E	8(P),V;A(V)(F*1),V;R$4,P;j	P,F;AR(F),N;A	N,F;v$5,F;L	N,N;Aa	V,F;A$4099,H;Q	M,M;A$-1,G;A	F,N
A	l2+16(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn32096(SB)
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:Q	D,D
A D,r0+24(FP)
c
a3:
A	l0+8(FP),D
a4:
A D,r0+24(FP)
c

TEXT ·Fn324(SB),$0-40
I
B m+0(FP),D
B l0+8(FP),J
B l1+16(FP),H
B l2+24(FP),M
AC	AL,(D);B	J,F;An$63,J;B	D,G;B$-6640827866535438581,D;B	F,N;AP	F;j	N,F;B	F,S;An$6,F;Am	J,F;Ay$100,F,F;An$8,S;Am	J,S;Ay$400,S,J;B	N,S;Am	F,N;B	S,F;Am	J,S;AV$3,F;T	a1;AV	N,N;Y	a0;A$9854368,D;U	a2;a0:AV	S,S;T	a1;A$9854368,D;U	a2;a1:A$9854432,D;a2:B	32(G),F;E(D)(H*4),H;A	H,H;j	F,H;C(H),H;B	N,F;An$63,N;r$100,N;j	N,F;B	S,J;An$63,S;r$400,S;j	S,J;AJ(M)(F*1),G;AU$2,F;j	G,F;l	J,J;AU$1,J;A$2748779070,G;AP	G,J;AU$37,J;R	J,J;A	J,J;Am	J,F;AJ(H)(F*1),J;AJ(F)(H*1),H;AJ	6(H),H;B$5270498306774157605,D;AP	H;An$1,F;An$63,H;Am	H,F;AJ(F)(F*2),H;AJ(F)(H*2),H;Am	H,J;AJ	6(J),H;An$63,H;r$7,H;AJ(H)(J*1),D;AJ	6(D),D
B D,r0+32(FP)
c

TEXT ·Fn32433(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	56(J),G;W(F)(G*1),M;K	M,$1;T	a4;E	52(J),M;A(M)(F*1),N;L	N,N;AS	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,68a;A	M,64a;A	N,56a;A$2,J;B D,(f);A J,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;A	D,52a;B	32(H),F
A	l0+8(FP),G
E	48(G),N;A	N,60a;A(N)(F*1),J;A	J,48a;A	56a,M;L	M,M;Y	a0;A	D,F;B	H,D;A	J,G;A	F,J;A	G,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	52a,D
B	m+0(FP),H
A	48a,J
A	l0+8(FP),G
A	56a,M;A	60a,N;a0:E-1(M),F;Ag	F;L	F,F;Y	a1;E(M)(D*1),J;B	H,D;Q	H,H;A	F,M;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB)
B	m+0(FP),H
A	48a,J;a1:B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),F;A	64a,D;A$2,(F)(D*1);A	60a,D;A	52a,H;A	H,(F)(D*1)
A	l1+12(FP),H
A	l0+8(FP),J
A	68a,G;a2:AB$1,(F)(G*1);E	48(J),D;A(F)(D*1),D;AB	CL,(F)(D*1)
c
a3:
c
a4:E	48(J),D;B(F)(D*1),J;ANDQ$-16,J;C	H,H;ORQ	J,H;B	H,(F)(D*1)
c

TEXT ·Fn32543(SB),$104-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;A	80(D),G;A	G,76a;E-16(G),S;A	S,80(D);E	84(H),S;W(F)(S*1),S;AN$0,S;AH	a0;R$80,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	aa;A	76a,G;U	ac;a0:
A	J,l0+8(FP)
E-4(G),S;A	S,92a;A$0,(F)(S*1);E	16(H),J;A	J,80a;E	24(H),S;A(S)(F*1),H;R$-4,G;A	M,N;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn35199(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	aa;A	80a,H;K	D,H;Y	a9;B	32(F),H;A	76a,G;E-8(G),M;A	D,(H)(M*1)
A	l0+8(FP),N
E	4(N),S;A	N,P;E-8(G),V;A	V,V;A	92a,X;A(X)(H*1),X;AI$8,(H)(S*1);A$26254004,(H)(P*1);A(V)(H*1),J;L	J,J;T	a1;AI$2,(H)(S*1);U	a8;a1:K	X,$-1;Af	a2;Y	a4;E(J)(X*2),D;A	D,D;l(D)(H*1),D;L	D,D;Y	a3;a2:AI$1,(H)(S*1);E	12(N),D;B$0,(H)(D*1);U	a8;a3:A$8,D;U	a5;a4:A	M,92a;A	S,88a;A	J,84a;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn35766(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	88a,G;l(G)(F*1),M;A	84a,J
A	l0+8(FP),N
A	G,S;A	D,X;A	M,D;A	76a,G;A	92a,M;B	F,P;B	H,F;B	P,H;a5:K	X,$1023;AS	a6;r$31,D;A	X,P;y$5,X;AY	X,D;U	a7;a6:E	8(N),P;A	X,(H)(P*1);AY$-32,D;A	X,P;a7:E	16(N),V;A	J,(H)(V*1);AI	D,(H)(S*1);E	12(N),D;E	1(P),J;A	J,(H)(D*1);a8:A(H)(M*1),D;E-12(G),J;A	D,(H)(J*1);U	ac;a9:B	F,D
A	l0+8(FP),J
A$3,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn35508(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	ab;aa:
c
ab:A	76a,G;ac:A	G,80(F)
c

TEXT ·Fn32574(SB),$32-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	af;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;E-32(N),M;A	M,80(D);A	J,M;A$25857312,(G)(M*1);E	4(J),M;A(M)(G*1),M;L	M,M;Y	a1;A	M,N;A(N)(G*1),N;R$4,N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	ae;B	56(D),N;s$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty3(SB),G;g	S,G;T	ad;B(F),H;A	M,J;O	H
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
a1:E	8(J),M;A(M)(G*1),M;L	M,M;Y	a2;A	M,N;A(G)(N*1),N;R$4,N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	ac;B	56(D),N;s$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty3(SB),G;g	S,G;T	ab;B(F),H;A	M,J;O	H
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
a2:E	12(J),M;A(M)(G*1),M;L	M,M;Y	a3;A	M,N;A(G)(N*1),N;R$4,N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	aa;B	56(D),N;s$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty3(SB),G;g	S,G;T	a9;B(F),H;A	M,J;O	H
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
a3:E	16(J),M;A(M)(G*1),M;L	M,M;Y	a6;A	M,N;A(G)(N*1),N;R$4,N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a8;B	56(D),N;s$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty3(SB),G;g	S,G;T	a7;B(F),H;A	M,J;O	H
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:B	H,D
A	l0+8(FP),J
a6:R$32,80(D);A	J,D
A D,r0+16(FP)
c
a7:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);ac:O	Tbnd(SB);ad:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);ae:O	Tbnd(SB);af:U	af

TEXT ·Fn32630(SB),$48-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;E	12(J),F;AB$0,(H)(F*1);E	8(J),F;A$25858472,(H)(F*1);E	4(J),F;A$25858428,(H)(F*1);A	J,F;A$25858376,(H)(F*1);R$44,J;B D,(f);A J,8a;O ·gcasmFwdFn31830(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a0;Q	D,D
A D,r0+16(FP)
c
a0:B	32(H),H
A	l0+8(FP),D
E	116(D),F;A$0,(H)(F*1);E	68(D),F;A$40,(H)(F*1);E	64(D),F;E	73(D),J;A	J,(H)(F*1);E	268(D),F;AI$2,(H)(F*1);E	264(D),F;A$26254004,(H)(F*1);E	188(D),F;AI$2,(H)(F*1);E	184(D),F;A$26254004,(H)(F*1);E	124(D),F;AI$2,(H)(F*1);E	120(D),F;A$26254004,(H)(F*1);E	72(D),F;AI$0,(H)(F*1)
A D,r0+16(FP)
c

TEXT ·Fn32695(SB),$112-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),N;E	8(H),S;A(S)(N*1),P;E	12(H),V;A	M,X;A(X)(N*1),Z;R$8,Z;j	N,Z;C(Z),Z;B	64(D),d;R(N)(V*1),P;g	d,Z;w	ad;B	56(D),N;s$4,Z;B(Z)(N*1),d;B	8(Z)(N*1),F;B	Ty4(SB),N;g	d,N;T	ac
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	S,92a;A	V,88a;A	P,84a;B	X,96a;E-1(P),H;B(F),G;A	M,J;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;T	a4;A	D,72a;B	32(G),F;A	80(G),N;E-16(N),S;A	S,80(G);A	88a,S;A(S)(F*1),P;L	P,P;Y	a1;A	N,60a;A	92a,N;A(N)(F*1),J
A	l1+12(FP),M
R$8,M;A	D,H;B	G,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn34595(SB);C 24a,D;A	D,56a
A	l1+12(FP),M
E	32(M),F
B	m+0(FP),D
j	32(D),F;A(F),J;R$32,M;A	72a,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn34595(SB);C 24a,D;A	56a,F;AY	F,D;W	AL,F;L	F,F;Y	a0
B	m+0(FP),G
A	60a,N;U	a1;a0:
B	m+0(FP),D
B	32(D),F;A	92a,G;A(G)(F*1),J;A	88a,G;A(G)(F*1),H;A	60a,M;R$-4,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn34595(SB);C 24a,D
B	m+0(FP),G
A	60a,N;a1:A	N,80(G);B	G,D
A	l0+8(FP),J
A	l1+12(FP),H
A	l3+20(FP),M
B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn32696(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G;A	88a,M;A(M)(G*1),N;L	N,N;Y	a9
A	l3+20(FP),S
A	S,P;A(P)(G*1),P;L	P,P;AS	a8;A	92a,P;A(P)(G*1),V;E(V)(N*1),N;E-1(N),N;A	84a,H;A	72a,V;E(V)(H*1),X;E-1(X),X;K	X,N;Y	a7;B	96a,N;A(N)(G*1),N;R$8,N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	ab;B	56(D),N;s$4,G;B(G)(N*1),X;B	8(G)(N*1),F;B	Ty4(SB),J;g	X,J;T	aa;B(F),G
A	l2+16(FP),J
n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;T	a4;A	72a,F;K	D,F;Y	a6;A	D,68a;B	32(G),N;A	80(G),S;E-16(S),P;A	P,80(G);A	88a,P;A(P)(N*1),V;A	D,H;k	F,H;L	V,V;Y	a3;A	H,64a;A	S,80a;A	92a,F;A(F)(N*1),J
A	l1+12(FP),M
R$8,M;B	G,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn34595(SB);C 24a,D;A	D,76a
A	l1+12(FP),M
E	32(M),F
B	m+0(FP),D
j	32(D),F;A(F),J;R$32,M;A	64a,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn34595(SB);C 24a,D;A	76a,F;AY	F,D;W	AL,F;L	F,F;Y	a2
B	m+0(FP),G
A	80a,S;U	a3;a2:
B	m+0(FP),D
B	32(D),F;A	92a,G;A(G)(F*1),J;A	88a,G;A(G)(F*1),H;A	80a,M;R$-4,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn34595(SB);C 24a,D
B	m+0(FP),G
A	80a,S;a3:A	S,80(G);B	G,D
A	l0+8(FP),J
A	l1+12(FP),H
A	l3+20(FP),M
B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn32696(SB)
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+24(FP)
c
a5:A	68a,D
A D,r0+24(FP)
c
a6:A	F,D
A D,r0+24(FP)
c
a7:A	V,D
A D,r0+24(FP)
c
a8:A	72a,D
A D,r0+24(FP)
c
a9:A	72a,D
A D,r0+24(FP)
c
aa:B	X,D;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	d,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);AK	D,D

TEXT ·Fn32916(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);K	H,J;Y	a8;B	32(D),F;A	J,G;A(G)(F*1),G;R$-4,G;A	G,G;A(G)(F*1),G;R$4,G;A(F)(G*1),G;A	H,M;A(M)(F*1),M;R$-4,M;A	M,M;A(M)(F*1),M;R$4,M;A(F)(M*1),M;K	M,G;Y	a0;Q	H,H;U	a7;a0:E	4(J),G;A(G)(F*1),G;E	4(H),M;A(M)(F*1),M;K	M,G;Y	a1;Q	H,H;U	a7;a1:E	8(J),G;A(G)(F*1),G;E	8(H),M;A(F)(M*1),M;K	M,G;Y	a2;Q	H,H;U	a7;a2:E	12(J),G;A(F)(G*1),G;E	12(H),M;A(F)(M*1),M;K	M,G;Y	a3;Q	H,H;U	a7;a3:E	16(J),G;A(F)(G*1),G;E	16(H),M;A(F)(M*1),M;K	M,G;Y	a4;Q	H,H;U	a7;a4:E	20(J),G;A(F)(G*1),G;E	20(H),M;A(F)(M*1),M;K	M,G;Y	a5;Q	H,H;U	a7;a5:E	24(J),G;A(F)(G*1),G;E	24(H),M;A(F)(M*1),M;K	M,G;Y	a6;Q	H,H;U	a7;a6:R$28,J;A(F)(J*1),J;R$28,H;A(F)(H*1),H;K	H,J;AZ	CL;W	CL,H;a7:A	H,D
A D,r0+16(FP)
c
a8:A$1,D
A D,r0+16(FP)
c

TEXT ·Fn32980(SB),$32-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	aa;a0:B	32(D),G;E-32(N),M;A	M,80(D);A	J,M;A(M)(G*1),M;R$-4,M;A	M,M;A(M)(G*1),M;R$4,M;A(G)(M*1),M;A	H,N;A(N)(G*1),N;R$-4,N;A	N,N;A(N)(G*1),N;R$4,N;A(G)(N*1),N;K	N,M;Y	a1;B	D,G;Q	D,D;U	a5;a1:E	4(J),M;A(M)(G*1),M;E	4(H),N;A(N)(G*1),N;K	N,M;Y	a2;B	D,G;Q	D,D;U	a5;a2:E	8(J),M;A(M)(G*1),M;E	8(H),N;A(N)(G*1),N;L	M,M;AZ	DIB;W	DIB,M;L	N,N;Al	R8B;W	R8B,N;K	M,N;T	a3;B	D,G;Q	D,D;U	a5;a3:E	12(H),M;E	12(J),N;A(N)(G*1),J;A(M)(G*1),H;L	J,J;T	a4;L	H,H;AZ	CL;W	CL,H;U	a6;a4:A	J,M;A(M)(G*1),M;R$12,M;j	M,G;C(G),G;B	64(D),M;g	M,G;w	a9;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),F;B	Ty4(SB),G;g	N,G;T	a8
B	D,m+0(FP)
B(F),G;O	G
B	m+0(FP),G
K	40(G),$0;T	a7;a5:A	D,H;B	G,D;a6:R$32,80(D);A	H,D
A D,r0+16(FP)
c
a7:Q	D,D
A D,r0+16(FP)
c
a8:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:AK	D,D;U	aa

TEXT ·Fn3320(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	aa;a0:B	32(D),G;E-32(N),M;A	M,80(D);E	16(J),M;B	·_consts+240(SB),N;A(N)(G*1),N;R$292,N;j	G,N;C(N),N;B	64(D),S;A(M)(G*1),G;g	S,N;w	a9;B	56(D),M;s$4,N;B(N)(M*1),S;B	8(N)(M*1),F;B	Ty9(SB),M;g	S,M;T	a8
B	D,m+0(FP)
A	J,l0+8(FP)
B(F),H;A	G,J;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;T	a3;A	D,52a;A	D,J;B	H,D
A	l0+8(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13604(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),G
A	l0+8(FP),N
R$-8,N;A	N,N;A(N)(G*1),J;L	J,J;Y	a2;A	J,M;A(M)(G*1),M;R$12,M;j	M,G;C(G),G;B	64(D),M;g	M,G;w	a7;B	56(D),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty9(SB),G;g	N,G;T	a6;B(F),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;T	a3;L	D,D;Y	a1;B	32(H),F;A	52a,J;E-8(J),G;A	G,G;A	D,(F)(G*1);U	a5;a1:B	H,D;Q	J,J;A$8684670,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;B	F,H;A	52a,J;U	a5;a2:Q	J,J;A$8684699,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:B	F,H;A	52a,J;a5:R$32,80(H);A	J,D
A D,r0+16(FP)
c
a6:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	S,D;B	M,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:AK	D,D;U	aa

TEXT ·Fn33409(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;E	24(J),F;A(F)(H*1),G;R$28,J;A(J)(H*1),J;K	J,G;T	a0;A$-1,S;U	a2;a0:E	2(G),M;A	M,(H)(F*1);A	G,N;l(N)(H*1),N;L	J,J;T	a1;L	N,N;Y	a3;a1:A	N,S;r$64512,N;K	N,$55296;T	a2;K	J,M;Y	a2;A	M,J;l(J)(H*1),J;A	J,M;r$64512,J;K	J,$56320;T	a2;E	4(G),J;A	J,(H)(F*1);y$10,S;E(S)(M*1),N;E-56613888(N),N;A	N,S;a2:A	S,D
A D,r0+16(FP)
c
a3:A$0,(H)(F*1);A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn33529(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),F;A	96(D),G;A	F,N;k	G,F;K	F,$65536;AD	a0;O Hp0(SB);U	ab;a0:B	32(D),F;E-32(N),G;A	G,80(D);A	M,G;A(G)(F*1),N;L	N,N;AS	a2;A	H,N;r$-256,H;K	H,$256;Y	a1;A$1,(F)(G*1);U	a3;a1:E	88(J),S;A	N,(F)(S*1);U	a3;a2:A	H,N;a3:A(G)(F*1),S;L	S,S;AS	a8;R$-258,N;K	N,$2;Ad	a8;E	356(J),N;A(N)(F*1),S;L	S,S;T	a8
B	D,m+0(FP)
B	G,56a;A	N,52a;A$0,(F)(G*1);R$284,J;A	M,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn34212(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	32(F),G;A	52a,M;A	D,(G)(M*1);B	56a,N;A(N)(G*1),N;L	N,N;AS	a4;B	F,D;U	a8;a4:L	D,D;Y	a7;A	D,N;A(G)(N*1),N;R$4,N;j	N,G;C(G),G;B	64(F),N;g	N,G;w	aa;B	56(F),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),G;B	Ty3(SB),J;g	S,J;T	a9;B(G),H;A	D,J;B	F,D;B	G,F;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;Y	a6;a5:
c
a6:B	32(H),G;B	H,F;A	52a,M;a7:A$0,(G)(M*1);B	F,D;a8:R$32,80(D)
c
a9:B	S,D;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);ab:U	ab

TEXT ·Fn33658(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;A	96(D),F;A	H,G;k	F,H;K	H,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;E-32(G),F;A	F,80(D);A	J,F;A$25886316,(H)(F*1);A$28249056,J;B D,(f);A J,8a;O ·gcasmFwdFn35368(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G
A	l0+8(FP),M
E	4(M),N;A(N)(G*1),S;L	S,S;Y	a5;E	4(S),P;A(G)(P*1),V;K	V,$1;AS	a4;A	S,P;A(P)(G*1),J;L	J,J;Y	a1;A	J,S;A(S)(G*1),S;R$4,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a7;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),F;B	Ty3(SB),G;g	P,G;T	a6;A	N,44a;B(F),H;n$-16;O	H;n$16
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;A	44a,F;A(F)(H*1),S;a1:A	S,J;B D,(f);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;Y	a3;a2:Q	D,D
A D,r0+16(FP)
c
a3:B	32(D),G;U	a5;a4:E-1(V),H;A	H,(G)(P*1);a5:j	·_consts+2080(SB),G;A(G),J;B D,(f);A J,8a;O ·gcasmFwdFn37808(SB)
B	m+0(FP),H
R$32,80(H)
A	l0+8(FP),D
A D,r0+16(FP)
c
a6:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn33659(SB),$56-12
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;A	96(D),F;A	H,G;k	F,H;K	H,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;E-32(G),F;A	F,80(D);A	J,F;A$25886316,(H)(F*1);A$28249056,J;B D,(f);A J,8a;O ·gcasmFwdFn35368(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),M
E	4(M),N;A(N)(G*1),S;L	S,S;Y	a3;E	4(S),P;A(G)(P*1),V;K	V,$1;AS	a2;A	S,P;A(P)(G*1),J;L	J,J;Y	a1;A	J,S;A(S)(G*1),S;R$4,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a7;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),F;B	Ty3(SB),G;g	P,G;T	a6;A	N,44a;B(F),H;n$-16;O	H;n$16
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),H;A	44a,F;A(F)(H*1),S;a1:A	S,J;B D,(f);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G;U	a3;a2:E-1(V),H;A	H,(G)(P*1);a3:j	·_consts+2080(SB),G;A(G),J;B D,(f);A J,8a;O ·gcasmFwdFn37808(SB)
B	m+0(FP),D
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:
c
a5:R$32,80(H)
c
a6:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn33712(SB),$80-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AF l2+16(FP),X0
C l3+24(FP),M
AC	AL,(D);A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn34199(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a0;L	D,D;Y	a1;B	32(H),F;E	4(D),P;A(F)(P*1),P;L	P,P;AW	a1
AF	l2+16(FP),X0
Q	J,J;U	a4;a0:Q	D,D
A D,r0+32(FP)
c
a1:B	H,D
A	l3+24(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn35503(SB)
B	m+0(FP),H
K	40(H),$0;T	a0;a2:
A	l3+24(FP),D
A D,r0+32(FP)
c
a3:A	V,J;a4:L	J,J;AD	a5;Q	V,V;U	a7;a5:K	J,P;Af	a6;Q	V,V;U	a7;a6:E	12(D),V;A(V)(F*1),V;E(V)(J*4),V;A	V,V;A(V)(F*1),V;a7:E	8(V),X;AF(F)(X*1),X1;AQ	X1,X0;AH	a8;E	16(V),X;AF(F)(X*1),X1;AQ	X0,X1;Ad	a9;a8:E	1(J),V;K	P,V;AS	a3;U	a1;a9:A	V,P
A	l3+24(FP),J
E	4(J),V;W(F)(V*1),X;A(P)(F*1),G;AJ(F)(V*1),P;AN$0,X;AO	aa;AI$2,(F)(V*1);aa:E	8(J),V;A(F)(V*1),F;AR(P),M;A	M,P;v$5,P;L	M,M;Aa	F,P;B	H,D;Q	H,H;A	P,M;A	H,N;A$-1,S;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn35518(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;Y	a2;U	a0

TEXT ·Fn3374(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	F,40a;E-80(F),G;A	G,80(D);L	H,H;AW	a0;A	H,J;A$8897031,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn3101(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;Q	D,D;U	a7;a0:
A	J,l0+8(FP)
A	G,48a;B D,(f);O ·gcasmFwdFn166(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a5;A	40a,J;E-72(J),F;B	32(H),G;A	D,M;A(G)(M*1),M;A	F,F;A	M,(G)(F*1);L	M,M;T	a1;E-68(J),M;A$0,(G)(M*1);U	a2;a1:B	F,56a;B	H,D;A	M,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	32(H),G;A	40a,J;E-68(J),F;A	D,(G)(F*1);B	56a,F;a2:B(G)(F*1),F;A	48a,M;A	M,N;B	F,(G)(N*1);R$-64,J;A	J,52a;B	H,D;A	M,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn35523(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;B	32(D),F;A	40a,G;E-60(G),M;W(F)(M*1),F;r$1,F;A	F,44a;L	F,F;Y	a3;A$1,J;A$9551156,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn3101(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;U	a4;a3:A	52a,J;B D,(f);A J,8a;O ·gcasmFwdFn33567(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5
A	l0+8(FP),J
A	D,F;B	H,D;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn31676(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;a4:A	52a,J;B D,(f);A J,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a6;a5:Q	D,D
A D,r0+16(FP)
c
a6:A	44a,F;L	F,F;AZ	DL;W	DL,F;A	F,D;B	H,F;a7:A	40a,H;A	H,80(F)
A D,r0+16(FP)
c

TEXT ·Fn33966(SB),$96-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);A$5,J;A$22007,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn33793(SB)
B	m+0(FP),D
K	40(D),$0;T	a0;A$56,J;B D,(f);A J,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a0;B	32(H),F;L	D,D;Y	a5;A	D,S;A$0,(F)(S*1)
A	l0+8(FP),N
A	N,P;A(P)(F*1),V;L	V,V;AS	a4;A	D,68a;B	S,80a;B	P,72a;E	4(D),J;A	J,64a;B	H,D;A$20619,H;A$20620,M;Q	G,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn35243(SB)
B	m+0(FP),F
K	40(F),$0;Y	a1;a0:
c
a1:B	32(F),D;B	72a,H;A(H)(D*1),H;L	H,H;AW	a2;B	80a,H;A	68a,F;U	a3;a2:B	80a,H;A	64a,F;A	F,(D)(H*1);A	68a,F;E	20(F),J;A$20621,(D)(J*1);a3:B	H,S;B	D,J;A	F,D;B	J,F;a4:B	·_consts+2088(SB),H;A	D,(F)(H*1);A(F)(S*1),D;R$20,D;A$20621,(F)(D*1)
c
a5:
A	l0+8(FP),D
A	D,D;A$7,(F)(D*1);B	·_consts+2088(SB),D;A$0,(F)(D*1)
c

TEXT ·Fn33980(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	96(D),G;A	F,M;k	G,F;K	F,$65536;AD	a0;O Hp0(SB);U	a7;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,68a;B	32(D),F;E-160(M),G;A	G,80(D);E-152(M),G;A	G,60a;E-128(M),N;B$0,(F)(N*1);E-132(M),N;AB$0,(F)(N*1);E-140(M),N;B$4294967321,S;B	S,(F)(N*1);E-120(M),N;B$0,(F)(N*1);E-112(M),N;B$0,(F)(N*1);E-104(M),N;B$4785074604081152,S;B	S,(F)(N*1);E-144(M),N;E-100(M),S;A	S,(F)(N*1);R$-148,M;A$26253776,(F)(M*1);A	G,G;A$26253720,(F)(G*1);A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn35438(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G
A	l0+8(FP),M
E	80(M),N;A(N)(G*1),S;L	S,S;AW	a1;A	N,64a;Q	H,H;Q	F,F;U	a4;a1:A	60a,J;B D,(f);A J,8a;O ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;A	68a,F;A	F,80(H)
A	l1+12(FP),D
A D,r0+16(FP)
c
a2:Q	D,D
A D,r0+16(FP)
c
a3:A	56a,H;R$4,H;A	M,F
A	l0+8(FP),M
a4:E	76(M),S;A(S)(G*1),S;R	H,S;A	S,S;A(S)(G*1),J;A	J,S;A(S)(G*1),S;R$64,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a6;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),G;B	Ty4(SB),S;g	P,S;T	a5;A	H,56a;A	F,52a;B(G),M;A	60a,H;B	G,F;n$-24;O	M;n$24
B	m+0(FP),G
K	40(G),$0;T	a2
A	l1+12(FP),J
A	D,H;B	G,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn35434(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;A	52a,M;q	M;A	64a,N;A(N)(G*1),S;K	S,M;AS	a3;U	a1;a5:B	P,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:U	a7

TEXT ·Fn34028(SB),$80-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
A	80(D),N;A	96(D),S;A	N,P;k	S,N;K	N,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
A	P,68a;B	32(D),N;E-64(P),S;A	S,56a;A	S,80(D);E	84(J),V;A(V)(N*1),X;L	X,X;AD	a1;Q	F,F;U	a3;a1:E	88(J),Z;A(Z)(N*1),d;K	d,X;T	a2;Q	F,F;U	a3;a2:A	H,F;A(F)(N*1),F;R$20,F;j	F,N;C(N),N;B	64(D),F;g	F,N;w	a9;B	56(D),F;s$4,N;B(N)(F*1),J;B	8(N)(F*1),F;B	Ty8(SB),N;g	J,N;T	a8
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	V,64a;A	Z,60a;B(F),N;A	H,J;A	X,H;A	d,M;n$-24;O	N;n$24
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),N;A	60a,S;A(S)(N*1),S;A	64a,P;k(N)(P*1),S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),M
A	68a,P;A	S,F;A	56a,S;a3:E-60(P),V;AI$2,(N)(V*1);A	S,V;A$26254004,(N)(V*1);A	H,V;A(N)(V*1),V;R$16,V;j	V,N;C(N),N;B	64(D),V;g	V,N;w	a7;B	56(D),V;s$4,N;B(N)(V*1),X;B	8(N)(V*1),N;B	Ty8(SB),J;g	X,J;T	a6;A	F,52a;B(N),P;A	H,J;A	M,H;A	G,M;A	S,G;B	N,F;n$-24;O	P;n$24
B	m+0(FP),D
K	40(D),$0;T	a4;A	56a,J;B D,(f);A J,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:Q	D,D
A D,r0+32(FP)
c
a5:A	68a,F;A	F,80(H);A	52a,D
A D,r0+32(FP)
c
a6:B	X,D;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	J,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn34029(SB),$80-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
A	80(D),N;A	96(D),S;A	N,P;k	S,N;K	N,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
A	P,68a;B	32(D),N;E-64(P),S;A	S,56a;A	S,80(D);E	76(J),V;A(V)(N*1),X;L	X,X;AD	a1;Q	F,F;U	a3;a1:E	80(J),Z;A(Z)(N*1),d;K	d,X;T	a2;Q	F,F;U	a3;a2:A	H,F;A(F)(N*1),F;R$20,F;j	F,N;C(N),N;B	64(D),F;g	F,N;w	a9;B	56(D),F;s$4,N;B(N)(F*1),J;B	8(N)(F*1),F;B	Ty8(SB),N;g	J,N;T	a8
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	V,64a;A	Z,60a;B(F),N;A	H,J;A	X,H;A	d,M;n$-24;O	N;n$24
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),N;A	60a,S;A(S)(N*1),S;A	64a,P;k(N)(P*1),S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),M
A	68a,P;A	S,F;A	56a,S;a3:E-60(P),V;AI$2,(N)(V*1);A	S,V;A$26254004,(N)(V*1);A	H,V;A(N)(V*1),V;R$16,V;j	V,N;C(N),N;B	64(D),V;g	V,N;w	a7;B	56(D),V;s$4,N;B(N)(V*1),X;B	8(N)(V*1),N;B	Ty8(SB),J;g	X,J;T	a6;A	F,52a;B(N),P;A	H,J;A	M,H;A	G,M;A	S,G;B	N,F;n$-24;O	P;n$24
B	m+0(FP),D
K	40(D),$0;T	a4;A	56a,J;B D,(f);A J,8a;O ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:Q	D,D
A D,r0+32(FP)
c
a5:A	68a,F;A	F,80(H);A	52a,D
A D,r0+32(FP)
c
a6:B	X,D;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	J,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn34164(SB),$96-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),H;A	H,72a;R$-16,H;A	H,80(D);A$148,J;B D,(f);A J,8a;O ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a0;L	D,D;Y	a3;A	D,76a;A	D,J;B	H,D
A	l0+8(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn34168(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a0;A	D,80a;B	32(F),G;A	D,M;A$25894216,(G)(M*1);E	80(D),J
A	l0+8(FP),H
R$80,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),F
A	l0+8(FP),S
R$144,S;A(F)(S*1),S;A	80a,P;R$144,P;A	S,(F)(P*1);A	72a,N;E-4(N),S;A	S,84a;A$0,(F)(S*1);R$-4,N;A$20423,J;A$20424,H;Q	M,M;A$7,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn35242(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;Y	a1;a0:Q	D,D
A D,r0+16(FP)
c
a1:B	32(F),H;A	80a,J;R$76,J;A	D,(H)(J*1);A	84a,J;A(H)(J*1),J;L	J,J;AS	a2;E	20(D),J;A$22208,(H)(J*1);a2:A	76a,D;B	F,H;a3:A	72a,F;A	F,80(H)
A D,r0+16(FP)
c

TEXT ·Fn3417(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,56a;E-16(G),N;A	N,80(D);E	28(J),S;A(S)(F*1),S;E	24(J),P;W(F)(P*1),P;E-4(G),V;A	V,60a;A$0,(F)(V*1);B	·_consts+248(SB),V;A(V)(F*1),V;E-12(G),X;A	V,(F)(X*1);A	N,V;E-4(G),X;A	X,(F)(V*1);E	16(J),F;K	P,$8;A$0,H;Ah	F,H;A	S,J;A$9242667,M;A	N,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a0;K	D,$-1;Y	a2;B	32(F),H;A	60a,G;A(H)(G*1),G;A(G)(H*1),J;R$-32,J;B	F,D;B D,(f);A J,8a;O ·Fn3098(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a1;a0:
c
a1:B	32(H),F
A	l1+12(FP),J
A	J,G;A	D,(F)(G*1);R$4,D;A(D)(F*1),D;R$8,J;L$64,D;A$262,D;A$6,G;u	G,D;A	D,(F)(J*1);B	H,F;a2:A	56a,D;A	D,80(F)
c

TEXT ·Fn34265(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	8(J),G;W(F)(G*1),N;L	N,N;Y	a0
B	D,m+0(FP)
A	G,52a;A	J,H;A(H)(F*1),J;B D,(f);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),F
A	l1+12(FP),H
A	l0+8(FP),J
A	52a,G;a0:E	4(H),N;A(N)(F*1),M;E	4(J),S;A	M,(F)(S*1);E	8(H),S;W(F)(S*1),P;AB	R10B,(F)(G*1);A	H,G;A(F)(G*1),P;E	9(H),V;K	P,V;T	a1;E	9(J),G;A	J,N;A	G,(F)(N*1);L	M,M;Y	a2;B	F,56a;A	G,J;A	V,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB)
A	l1+12(FP),H
B	56a,F
A	l0+8(FP),J
U	a2;a1:A	J,D;A	P,(F)(D*1);AB$0,(F)(S*1);A$40,(F)(N*1);A	V,(F)(G*1);a2:E	52(H),D;A(F)(D*1),H;R$52,J;A	H,(F)(J*1);A$0,(F)(D*1)
c
a3:
c

TEXT ·Fn34301(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;E-32(N),M;A	M,80(D);A	J,M;A$25895844,(G)(M*1);E	112(J),M;A(M)(G*1),N;E	12(N),S;A(S)(G*1),P;E-1(P),V;A	V,(G)(S*1);K	P,$1;AS	a1;A	N,S;A(S)(G*1),S;R$4,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a9;B	56(D),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),F;B	Ty3(SB),G;g	P,G;T	a8;A	M,52a;B(F),H;A	N,J;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
A	52a,M;a1:A$0,(G)(M*1);E	120(J),M;A(M)(G*1),M;L	M,M;Y	a2;A	M,J;B D,(f);A J,8a;O ·gcasmFwdFn35801(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
a2:E	116(J),M;A(M)(G*1),M;L	M,M;Y	a3;A	M,N;A(G)(N*1),N;R$4,N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty3(SB),G;g	S,G;T	a6;B(F),H;A	M,J;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
a3:B D,(f);A J,8a;O ·gcasmFwdFn34215(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:R$32,80(H)
A D,r0+16(FP)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn34302(SB),$64-12
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	aa;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;E-32(N),M;A	M,80(D);A	J,M;A$25895844,(G)(M*1);E	112(J),M;A(M)(G*1),N;E	12(N),S;A(S)(G*1),P;E-1(P),V;A	V,(G)(S*1);K	P,$1;AS	a1;A	N,S;A(S)(G*1),S;R$4,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a9;B	56(D),S;s$4,G;B(G)(S*1),P;B	8(G)(S*1),F;B	Ty3(SB),G;g	P,G;T	a8;A	M,52a;B(F),H;A	N,J;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
A	52a,M;a1:A$0,(G)(M*1);E	120(J),M;A(M)(G*1),M;L	M,M;Y	a2;A	M,J;B D,(f);A J,8a;O ·gcasmFwdFn35801(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G
A	l0+8(FP),J
a2:E	116(J),M;A(M)(G*1),M;L	M,M;Y	a3;A	M,N;A(G)(N*1),N;R$4,N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty3(SB),G;g	S,G;T	a6;B(F),H;A	M,J;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a4
A	l0+8(FP),J
a3:B D,(f);A J,8a;O ·gcasmFwdFn34215(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;A	D,J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:
c
a5:R$32,80(H)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);aa:U	aa

TEXT ·Fn34369(SB),$112-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;A	80(D),S;E-16(S),V;A	V,80(D);E-4(S),V;A	V,100a;A$0,(F)(V*1);E-8(S),X;A	X,96a;A$0,(F)(X*1);A	J,Z;E	8(J),d;W(d)(F*1),d;A(Z)(F*1),Z;L	d,d;Y	a2;K	d,$1;Y	a1;K	d,$2;Y	a0;O Hp0(SB);U	a9;a0:E	32(J),d;A(d)(F*1),d;R$4,d;A(d)(F*1),F;L	F,F;A$9844351,d;u	F,d;A	d,F;U	a3;a1:E	23(J),F;U	a3;a2:A$9844351,F;a3:
B	D,m+0(FP)
A	S,92a;E-8(S),V;E-4(S),P;A	Z,J;A	G,N;A	V,S;A	M,G;A	H,M;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;O ·gcasmFwdFn34460(SB);C 40a,D
B	m+0(FP),F
K	40(F),$0;T	a6;B	32(F),P;A	100a,V;A(P)(V*1),V;L	V,V;AS	a5
A	l4+24(FP),J
E	4(J),V;W(V)(P*1),X;A	96a,Z;A(Z)(P*1),S;AJ(P)(V*1),Z;AN$0,X;AO	a4;AI$2,(P)(V*1);a4:E	8(J),V;A(V)(P*1),P;AR(Z),M;A	M,V;v$5,V;L	M,M;Aa	P,V;Q	H,H;A	V,M;A	D,G;A	H,N;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn35518(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	a6;U	a8;a5:B	F,D
A	l4+24(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn35503(SB)
B	m+0(FP),H
K	40(H),$0;Y	a7;a6:
c
a7:B	H,F;a8:A	92a,D;A	D,80(F)
c
a9:U	a9

TEXT ·Fn34436(SB),$64-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);B D,(f);A J,8a;O ·gcasmFwdFn35245(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G
A	l0+8(FP),M
E	52(M),N;A(N)(G*1),J;L	J,J;Y	a1;E	8(J),H;W(H)(G*1),H;L	H,H;Y	a0;A	J,48a;A	J,H;A(H)(G*1),J;B D,(f);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	48a,J;a0:B D,(f);A J,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G
A	l0+8(FP),M
a1:E	56(M),N;A(N)(G*1),S;L	S,S;AW	a3;A	N,52a;Q	H,H;Q	F,F;U	a6;a2:
c
a3:E	68(M),H;W(H)(G*1),H;L	H,H;Y	a4;E	60(M),H;A(G)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn34280(SB)
B	m+0(FP),H
K	40(H),$0;T	a2;a4:
c
a5:R$4,H;A	P,F;a6:E	60(M),P;A(G)(P*1),P;R	H,P;A	P,P;A(P)(G*1),J;L	J,J;Y	a7;A	J,S;A(S)(G*1),S;R$4,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a9;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),G;B	Ty3(SB),S;g	P,S;T	a8;A	H,44a;A	F,40a;B(G),H;B	G,F;n$-16;O	H;n$16
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;A	52a,M;A(M)(G*1),S;A	44a,H;A	40a,F
A	l0+8(FP),M
A	52a,N;a7:E	1(F),P;K	S,P;AS	a5;U	a3;a8:B	P,D;B	S,J;B	Ty1(SB),H;O	Tsig(SB);a9:O	Tbnd(SB);AK	D,D

TEXT ·Fn34499(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,F;A(F)(H*1),G;L	G,G;AW	a0;Q	H,H;U	a7;a0:B	·_consts+2096(SB),G;A(G)(H*1),G;K	G,$2;Y	a1
B	D,m+0(FP)
A	J,l0+8(FP)
B	F,40a;A$28250084,J;B D,(f);A J,8a;O ·gcasmFwdFn35370(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;L	D,D;T	a2;B	32(H),H;B	40a,F;a1:B	·_consts+2104(SB),J;A(H)(J*1),J;L	J,J;AW	a5;A	J,(H)(F*1);U	a5;a2:B	H,D
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn34495(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),F;j	·_consts+2112(SB),F;A	D,(F);B	H,D;A$15,J;A$22369,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn34999(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H;B	40a,F;A(F)(H*1),F;B	·_consts+2104(SB),G;A	F,(H)(G*1);A$28250084,J;B D,(f);A J,8a;O ·gcasmFwdFn35371(SB)
B	m+0(FP),H
K	40(H),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:B	32(H),H;a5:B	·_consts+2112(SB),F;A(F)(H*1),F;L	F,F;T	a6;Q	H,H;U	a7;a6:A	F,F;A(H)(F*1),H;a7:A	H,D
A D,r0+16(FP)
c

TEXT ·Fn34607(SB),$64-12
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;E-32(N),M;A	M,80(D);A	J,M;B	M,48a;A$25983160,(G)(M*1);E	764(J),N;A(N)(G*1),N;L	N,N;Y	a1;A	N,S;A(S)(G*1),S;R$4,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a5;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),F;B	Ty3(SB),G;g	P,G;T	a4;B(F),H;A	N,J;n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
a1:R$612,J;B D,(f);A J,8a;O ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
R$460,J;B D,(f);A J,8a;O ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
R$308,J;B D,(f);A J,8a;O ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
R$156,J;B D,(f);A J,8a;O ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;B	48a,F;A$25983124,(H)(F*1)
A	l0+8(FP),J
R$4,J;B D,(f);A J,8a;O ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn33742(SB)
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:
c
a3:R$32,80(H)
c
a4:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a5:O	Tbnd(SB);a6:U	a6

TEXT ·Fn34777(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a7;a0:
B	D,m+0(FP)
A	H,l1+12(FP)
A	N,60a;B	32(D),G;E-16(N),M;A	M,80(D);E	204(J),M;W(G)(M*1),S;AN$0,S;AH	a1;A	J,S;A(S)(G*1),S;R$36,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a6;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),F;B	Ty4(SB),G;g	P,G;T	a5
A	J,l0+8(FP)
A	M,56a;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;T	a2;B	32(G),F;B	·_consts+2120(SB),N;l(F)(N*1),N;A	60a,H;E-2(H),S;AI	N,(F)(S*1);R$-2,H;A	D,J;Q	M,M;B	G,D;A$1,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn35502(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),N
A	l0+8(FP),H
E	208(H),S;A(S)(N*1),S;A	56a,P;j	P,N;AR(N),G;A	G,N;v$5,N;R$200,H;L	G,G;Aa	S,N;A	D,J;Q	M,M;A	N,G;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn35560(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a4;U	a2;a1:A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn35503(SB)
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:Q	D,D
A D,r0+16(FP)
c
a3:B	H,F;a4:A	60a,H;A	H,80(F)
A	l1+12(FP),D
A D,r0+16(FP)
c
a5:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:U	a7

TEXT ·Fn34786(SB),$96-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),N;A	96(D),S;A	N,P;k	S,N;K	N,$65536;AD	a0;O Hp0(SB);U	ad;a0:B	32(D),N;E-48(P),S;A	S,80(D);A	J,S;A(S)(N*1),V;R$24,V;j	V,N;C(N),N;B	64(D),V;g	V,N;w	ac;B	56(D),V;s$4,N;B(N)(V*1),X;B	8(N)(V*1),F;B	Ty5(SB),N;g	X,N;T	ab
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	P,68a;B	S,80a;B(F),N;A	G,M;n$-24;O	N;n$24
B	m+0(FP),G
K	40(G),$0;T	a2;L	D,D;T	a1;Q	D,D;U	a4;a1:B	32(G),M
A	l1+12(FP),J
A	J,N;A(N)(M*1),S;R$40,S;j	S,M;C(M),M;B	64(G),S;g	S,M;w	aa;B	56(G),S;s$4,M;B(M)(S*1),D;B	8(M)(S*1),F;B	Ty9(SB),M;g	D,M;T	a9;B	N,72a;B(F),H;B	G,D;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;T	a2;A	D,60a;A	68a,J;R$-36,J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn34399(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;B	72a,M;A(M)(G*1),M;R$48,M;j	M,G;C(G),G;B	64(H),M;g	M,G;w	a8;B	56(H),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty4(SB),J;g	N,J;T	a7;A	D,64a;B(F),G
A	l1+12(FP),J
A	D,M;B	H,D;A	M,H;n$-24;O	G;n$24
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),S;B	80a,P;A(P)(S*1),P;R$28,P;j	P,S;C(S),S;B	64(D),P;g	P,S;w	a6;B	56(D),P;s$4,S;B(S)(P*1),V;B	8(S)(P*1),F;B	Ty6(SB),J;g	V,J;T	a5;B(F),S
A	l0+8(FP),J
A	64a,H;A	60a,M
A	l2+16(FP),G
A	l3+20(FP),N
n$-24;O	S;n$24
B	m+0(FP),S
K	40(S),$0;T	a2;A	D,56a;B	S,D;A	64a,J;B D,(f);A J,8a;O ·gcasmFwdFn34397(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:Q	D,D
A D,r0+24(FP)
c
a3:B	H,G;A	56a,D;a4:A	68a,H;A	H,80(G)
A D,r0+24(FP)
c
a5:B	V,D;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	M,J;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);ab:B	X,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);ac:O	Tbnd(SB);ad:AK	D,D;U	ad

TEXT ·Fn3481(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	112(J),G;A	G,52a;A(G)(F*1),J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn35788(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),G;L	D,D;Y	a5;A	52a,M;A(M)(G*1),J;E	40(J),N;A(N)(G*1),N;E	44(J),S;A(S)(G*1),S;K	S,N;AW	a0;E	48(J),S;E(N)(N*1),P;R(G)(S*1),P;A	P,S;l(G)(S*1),S;K	S,$55295;w	a1;a0:B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn35795(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),G;A	52a,M;A(M)(G*1),J;E	40(J),M;A(M)(G*1),N;B	H,F;A	D,S;a1:
A	l0+8(FP),M
R$116,M;A	S,(G)(M*1);E	28(J),M;A(M)(G*1),M;K	M,N;AD	a4;E	52(J),M;A(M)(G*1),M;R$40,M;j	M,G;C(G),G;B	64(F),M;g	M,G;w	a7;B	56(F),M;s$4,G;B(M)(G*1),D;B	8(M)(G*1),G;B	Ty13(SB),M;g	D,M;T	a6;B(G),H;B	F,D;B	G,F;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:Q	D,D
A D,r0+16(FP)
c
a3:
A D,r0+16(FP)
c
a4:E	32(J),H;A	N,D;j(G)(H*1),D
A D,r0+16(FP)
c
a5:
A	l0+8(FP),H
R$116,H;A$-1,(G)(H*1);A$-1,D
A D,r0+16(FP)
c
a6:B	M,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);AK	D,D

TEXT ·Fn34993(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;E	8(J),F;A(F)(H*1),G;E	16(J),M;A(M)(H*1),M;K	M,G;AS	a0;A$65535,P;U	a1;a0:E	1(G),N;A	N,(H)(F*1);R$20,J;A(J)(H*1),J;E(J)(G*2),S;A	S,S;l(S)(H*1),S;A	S,P;r$64512,S;K	S,$55296;T	a1;K	M,N;Y	a1;E(J)(G*2),J;E	2(J),J;A	J,J;l(J)(H*1),J;A	J,M;r$64512,J;K	J,$56320;T	a1;E	2(G),J;A	J,(H)(F*1);y$10,P;E(P)(M*1),S;E-56613888(S),S;A	S,P;a1:A	P,D
A D,r0+16(FP)
c

TEXT ·Fn35184(SB),$0-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),D;E	75(J),F;j	D,F;AA(F),G;A	G,M;a0:L	G,G;AS	a1;A$7,G;U	a2;a1:z	G;a2:E(G)(J*1),N;E	76(N),N;A	N,N;W(D)(N*1),N;W	CL,S;K	N,S;T	a0;K	G,$7;Y	a3;E	1(G),N;U	a4;a3:Q	N,N;a4:K	N,M;T	a7;a5:E(G)(J*1),F;E	76(F),F;A	F,F;AB	CL,(D)(F*1)
c
a6:A	N,M;A	G,N;A	M,G;a7:E(N)(J*1),M;E	76(M),M;A	M,M;W(D)(M*1),M;E(G)(J*1),G;E	76(G),G;A	G,G;AB	DIB,(D)(G*1);K	N,$7;Y	a8;E	1(N),G;U	a9;a8:Q	G,G;a9:AA(F),M;K	G,M;T	a6;A	N,G;U	a5

TEXT ·Fn35205(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	8(J),G;A(G)(F*1),G;E	8(H),M;A(M)(F*1),M;K	M,G;A	M,N;AM	G,M;L	M,M;AW	a0;R$4,H;R$4,J;A(H)(F*1),H;A(J)(F*1),J;U	a5;a0:K	N,G;a1:AS	a2;SETLT	CL;W	CL,H;U	a3;a2:A$-1,D
A D,r0+16(FP)
c
a3:A	H,D
A D,r0+16(FP)
c
a4:z	M;R$2,J;R$2,H;a5:A	J,S;l(S)(F*1),S;A	H,P;l(P)(F*1),P;K	P,S;Ad	a7;AH	a6;K	M,$1;T	a4;K	N,G;U	a1;a6:A$1,D
A D,r0+16(FP)
c
a7:A$-1,H;U	a3

TEXT ·Fn3553(SB),$88-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;A	80(D),G;E-16(G),N;A	N,80(D);E	104(J),N;W(N)(F*1),S;E	96(J),P;L	S,S;T	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,56a;A	P,60a;A	N,76a;E-4(G),N;A	N,72a;A$0,(F)(N*1);E	80(J),N;A(N)(F*1),N;A	N,64a;E	8(N),S;A(S)(F*1),S;E	120(J),P;A(P)(F*1),H;R$12,N;A	N,68a;A(N)(F*1),M;R$-4,G;A	S,J;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn35653(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),G;A	68a,M;A	D,(G)(M*1);A	72a,M;A(G)(M*1),M;L	M,M;AS	a6
A	l0+8(FP),M
E	84(M),N;W(N)(G*1),N;K	N,$1;T	a2;L	D,D;T	a0;Q	H,H;U	a1;a0:A	D,H;A(H)(G*1),H;a1:B	F,D;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a4;B	32(H),F
A	l0+8(FP),G
R$112,G;A	D,(F)(G*1);U	a3;a2:B	F,H;a3:B	H,D;A	60a,J;A	64a,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn3558(SB)
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:B	F,D;A	56a,G;A	60a,P;U	a7;a6:A	76a,H;A$0,(G)(H*1);B	F,D;A	56a,G;A	60a,P;a7:A	G,80(D);A	P,D
A D,r0+16(FP)
c

TEXT ·Fn35822(SB),$0-24
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;E	80(J),F;B(F)(H*1),G;AV	G,G;AD	a1;E	60(J),G;E	16(J),M;B(M)(H*1),N;E(N)(N*1),S;R(H)(G*1),S;A	S,G;l(G)(H*1),G;L	G,G;Y	a0;E	2(S),G;B	N,D;U	a4;a0:B	N,D;U	a2;a1:B	G,D
B D,r0+16(FP)
c
a2:E	44(J),M;A	N,(H)(M*1);B	D,(H)(F*1);E	28(J),F;A	N,(H)(F*1);E	8(J),F;r$-3,(H)(F*1);B	D,G;U	a1;a3:R$2,G;B	S,D;a4:q	N;AJ	1(D),S;A	G,P;l(P)(H*1),P;L	P,P;T	a3;B	S,(H)(M*1);B	S,D;U	a2

TEXT ·Fn35884(SB),$32-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	H,H;Af	a0;B	32(D),G;E	4(J),M;A(M)(G*1),N;K	H,N;AD	a0;E	12(J),S;A(S)(G*1),P;E(P)(H*4),P;A	P,P;z	N;A(G)(P*1),P;K	H,N;AO	a1;A	H,N;y$2,N;U	a5;a0:
c
a1:A	N,(G)(M*1);L	P,P;Y	a0;E	16(J),M;A(M)(G*1),G;L	G,G;Y	a0;B	64(D),M;C	G,G;g	M,G;w	a3;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),F;B	Ty3(SB),J;g	N,J;T	a2
B	D,m+0(FP)
B(F),H;A	P,J;O	H
B	m+0(FP),H
K	40(H),$0;Y	a0
c
a2:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a3:O	Tbnd(SB);a4:R$4,N;A	V,H;a5:A(S)(G*1),V;E(N)(V*1),X;E(N)(V*1),V;E	4(V),V;A	V,V;A(G)(V*1),V;A	X,X;A	V,(G)(X*1);E	1(H),V;A(M)(G*1),X;z	X;K	X,V;AS	a4;A	X,N;U	a1

TEXT ·Fn35956(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a2;B	32(D),F;A	J,N;A(N)(F*1),N;R$48,N;l(F)(N*1),N;K	N,$2;T	a1;L	H,H;Y	a0;E	4(H),J;A(J)(F*1),J;K	J,$100;T	a8;U	a7;a0:A$9260606,J;A$9118395,H;A$36,M;A$8399015,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;O Hp0(SB);U	a6;a1:A$9560263,J;A$9118395,H;A$35,M;A$8399015,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;O Hp0(SB);U	a5;a2:A$9260851,J;A$9118395,H;A$34,M;A$8399015,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn37790(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;O Hp0(SB);U	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:U	a4;a5:U	a5;a6:U	a6;a7:A	H,D
A D,r0+16(FP)
c
a8:R$12,H;A(H)(F*1),H;L	H,H;Y	a9;E	4(H),J;A(J)(F*1),J;K	J,$100;T	a8;U	a7;a9:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn36051(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a4;L	H,H;Y	a3;B	32(D),F;A	J,G;W(G)(F*1),G;E-127(G),M;W	DIB,M;K	M,$162;AH	a2;K	G,$58;Y	a1;K	G,$60;Y	a1;E(H)(J*1),H;E-1(H),H;A	H,H;W(H)(F*1),H;R$-33,H;W	CL,H;K	H,$93;Ad	a0;E	1(J),H;U	a7;a0:A$1,D;U	a5;a1:A$1,D;U	a5;a2:A$1,D;U	a5;a3:A$-1,D;U	a5;a4:A$-1,D;a5:
A D,r0+16(FP)
c
a6:q	H;A	J,G;a7:E-32(G),J;W	BL,J;K	J,$95;AO	a8;A	H,J;W(J)(F*1),J;L	J,J;T	a6;Q	D,D;U	a5;a8:A$1,D;U	a5

TEXT ·Fn36096(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a1
A	J,l0+8(FP)
L	H,H;Y	a0;B	32(D),F;Q	G,G;U	a7;a0:A$1,H;Q	F,F;U	a3;a1:B D,(f);O ·gcasmFwdFn36077(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),H;A	D,F;A$1,(H)(F*1);Q	D,D
A D,r0+16(FP)
c
a2:Q	D,D
A D,r0+16(FP)
c
a3:A	F,52a;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;L	D,D;Y	a5;A	52a,M;L	M,M;Y	a4;A	D,48a;B	F,56a;A	D,J;B	H,D
A	l0+8(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	48a,D;B	56a,F;A	52a,M;a4:E(M)(D*1),H;A	H,H;AB$0,(F)(H*1);U	a6;a5:B	H,D;B D,(f);O ·gcasmFwdFn36077(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),H;A	D,F;A$2,(H)(F*1);Q	D,D
A D,r0+16(FP)
c
a6:
A D,r0+16(FP)
c
a7:E(G)(J*1),M;A	M,M;W(F)(M*1),M;L	M,M;Y	a8;q	G;K	H,G;T	a7;U	a9;a8:A	G,H;a9:K	H,$-1;T	aa;Q	D,D;U	a6;aa:E	1(H),G;A	H,F;A	G,H;U	a3

TEXT ·Fn36131(SB),$40-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),G;A	96(D),N;A	G,S;k	N,G;B	32(D),N;K	G,$65536;AD	a0;O Hp0(SB);U	ae;a0:E-32(S),G;A	G,80(D);K	M,H;Ad	a1;Q	H,H;U	a8;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	H,F;U	a3;a2:B	32(H),N;B	H,D
A	l1+12(FP),F
A	l0+8(FP),J
A	G,H;a3:E	20(J),G;j	N,G;C(G),G;B	64(D),N;g	N,G;w	ad;B	56(D),N;s$4,G;B(G)(N*1),S;B	8(G)(N*1),G;B	Ty4(SB),N;g	S,N;T	ac;A	H,28a;B(G),N;A	H,J;A	M,H;B	G,F;O	N
B	m+0(FP),G
K	40(G),$0;T	a9;A	D,M;r$-33,D;E-65(D),N;K	N,$26;AO	a4;A	28a,J
A	l1+12(FP),N
U	a5;a4:E-48(M),N;K	M,$95;Al	R9B;W	R9B,S;K	N,$9;Av	R8B;W	R8B,N;L	S,N;T	a7
A	l1+12(FP),N
A	28a,J;K	N,J;T	a5;K	M,$58;AH	a6;a5:B	32(G),M
A	l0+8(FP),S
A	S,P;j	P,M;C(M),M;B	64(G),P;g	P,M;w	ab;B	56(G),P;s$4,M;B(M)(P*1),D;B	8(M)(P*1),F;B	Ty9(SB),M;g	D,M;T	aa;B(F),H;B	G,D;O	H
B	m+0(FP),H
K	40(H),$0;T	a9;A	28a,G;R	D,G
A	l2+16(FP),M
K	M,G;Ad	a2;B	H,D;A$1,H;U	a8;a6:B	G,D;Q	H,H;U	a8;a7:B	G,D;Q	H,H;a8:R$32,80(D);A	H,D
A D,r0+24(FP)
c
a9:Q	D,D
A D,r0+24(FP)
c
aa:B	M,J;B	Ty1(SB),H;O	Tsig(SB);ab:O	Tbnd(SB);ac:B	S,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);ad:O	Tbnd(SB);ae:U	ae

TEXT ·Fn36244(SB),$40-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;Af	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
E-32(N),G;B	32(D),M;A	G,80(D);A	H,F;U	a3;a0:O Hp0(SB);a1:AK	D,D;U	a1;a2:B	32(H),M;A	28a,G;R	D,G;B	H,D
A	l1+12(FP),F
A	l0+8(FP),J
A	G,H;a3:A	H,G;W(G)(M*1),G;L	G,G;T	a4;E	12(J),G;A(M)(G*1),G;K	G,$1;Y	a7;K	G,$2;Af	a4;E	1(H),N;q	G;U	a9;a4:A	J,G;j	M,G;C(G),G;B	64(D),M;g	M,G;w	a6;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),G;B	Ty9(SB),M;g	N,M;T	a5;A	H,28a;B(G),M;A	H,J;B	G,F;O	M
B	m+0(FP),H
K	40(H),$0;Y	a2;Q	D,D
A D,r0+16(FP)
c
a5:B	N,D;B	M,J;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:R$32,80(D);k	F,H;A	H,D
A D,r0+16(FP)
c
a8:q	N;a9:A	N,S;W(S)(M*1),S;L	S,S;T	a4;z	G;K	G,$2;AS	a8;U	a7

TEXT ·Fn36245(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
A	80(D),N;A	96(D),S;A	N,P;k	S,N;K	N,$65536;AD	a0;O Hp0(SB);U	a9;a0:
B	D,m+0(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	P,44a;E-16(P),N;B	32(D),S;A	N,80(D);A$-208,F;U	a2;a1:B	32(N),V;E	8(S),F;B	N,D
A	l1+12(FP),H
A	l2+16(FP),M
A	44a,P;B	V,S;a2:B	·_consts+2128(SB),N;R	F,N;A(N)(S*1),N;E-4(P),V;A	N,(S)(V*1);B	·_consts+2136(SB),X;R	F,X;B	64(D),Z;C	H,d;A(X)(S*1),J;g	Z,d;w	a8;B	56(D),S;B	d,X;s$4,d;B(d)(S*1),Z;B	8(d)(S*1),S;A	N,G;B	Ty12(SB),N;g	Z,N;T	a7;A	F,28a;A	G,40a;A	V,36a;A	J,24a;B	X,56a;B	d,48a;B(S),N;E-4(P),H;A	H,32a;A	M,G;B	S,F;A$1,M;O	N
B	m+0(FP),N
K	40(N),$0;T	a4;L	D,D;T	a3;B	32(N),S;A	36a,P;A	24a,V;A	V,(S)(P*1);B	64(N),S;B	56a,P;g	S,P;w	a6;B	56(N),S;B	48a,P;B(P)(S*1),D;B	8(P)(S*1),F;B	Ty12(SB),J;g	D,J;T	a5;B(F),S;B	N,D;A	40a,J;A	32a,H;A$1,M
A	l2+16(FP),G
O	S
B	m+0(FP),N
K	40(N),$0;T	a4;L	D,D;T	a3;A	28a,S;K	S,$-8;T	a1;Q	D,D;a3:A	44a,H;A	H,80(N)
A D,r0+24(FP)
c
a4:Q	D,D
A D,r0+24(FP)
c
a5:B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	Z,D;B	N,J;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:U	a9

TEXT ·Fn36330(SB),$32-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a8;a0:B	32(D),G;E-32(N),M;A	M,80(D);j	·_consts+2144(SB),G;C(G),G;B	64(D),M;g	M,G;w	a7;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),F;B	Ty9(SB),G;g	N,G;T	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B(F),H;O	H
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),F
A	l0+8(FP),J
A	J,G;W(G)(F*1),G;K	D,$1;Y	a2;K	D,$2;Af	a2;E	1(J),M
A	l1+12(FP),N
K	N,M;w	a2;Q	M,M;U	a4;a1:Q	D,D
A D,r0+16(FP)
c
a2:R$32,80(H);A	G,D
A D,r0+16(FP)
c
a3:q	M;A	S,G;a4:E(J)(M*1),S;E	1(S),S;A	S,S;W(S)(F*1),S;y$8,G;AY	G,S;E	2(M),G;K	D,G;AW	a5;E(J)(M*1),G;E	2(G),G;K	N,G;Ad	a3;A	S,G;U	a2;a5:A	S,G;U	a2;a6:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:AK	D,D;U	a8

TEXT ·Fn36332(SB),$40-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a7;a0:E-32(N),G;B	32(D),M;A	G,80(D);L$16711680,J;Y	a1;A	J,G;v$8,J;E	1(H),N;AB	BL,(M)(N*1);A	G,N;v$16,G;A	H,S;AB	SIB,(M)(S*1);E	2(H),G;A	H,F;A	N,J;A	G,H;U	a3;a1:L$65280,J;T	a2;A	H,F;U	a3;a2:A	J,G;v$8,J;A	H,N;AB	BL,(M)(N*1);E	1(H),N;A	H,F;A	G,J;A	N,H;a3:A	H,G;AB	BL,(M)(G*1);B	·_consts+2144(SB),G;j	M,G;C(G),G;B	64(D),M;k	F,H;g	M,G;w	a6;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),G;B	Ty9(SB),J;g	N,J;T	a5
B	D,m+0(FP)
A	H,28a;B(G),H;A	F,J;B	G,F;O	H
B	m+0(FP),H
K	40(H),$0;Y	a4;Q	D,D
A D,r0+16(FP)
c
a4:R$32,80(H);A	28a,H;q	H;K	D,H;A$-400,F;u	F,H;A	H,D
A D,r0+16(FP)
c
a5:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:AK	D,D;U	a7

TEXT ·Fn36341(SB),$32-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a8;a0:B	32(D),G;E-32(N),M;A	M,80(D);j	·_consts+2152(SB),G;C(G),G;B	64(D),M;g	M,G;w	a7;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),F;B	Ty9(SB),G;g	N,G;T	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B(F),H;O	H
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),F
A	l0+8(FP),J
A	J,G;W(G)(F*1),G;K	D,$1;Y	a2;K	D,$2;Af	a2;E	1(J),M
A	l1+12(FP),N
K	N,M;w	a2;Q	M,M;U	a4;a1:Q	D,D
A D,r0+16(FP)
c
a2:R$32,80(H);A	G,D
A D,r0+16(FP)
c
a3:q	M;A	S,G;a4:E(J)(M*1),S;E	1(S),S;A	S,S;W(S)(F*1),S;y$8,G;AY	G,S;E	2(M),G;K	D,G;AW	a5;E(J)(M*1),G;E	2(G),G;K	N,G;Ad	a3;A	S,G;U	a2;a5:A	S,G;U	a2;a6:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:AK	D,D;U	a8

TEXT ·Fn36348(SB),$40-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;B	32(D),M;K	G,$65536;Af	a1;E-32(N),G;A	G,80(D);K	H,J;w	a3;A	H,G;W(G)(M*1),G;B	·_consts+2160(SB),N;R	N,G;W(G)(M*1),G;L	G,G;Y	a0;A	H,F;U	aa;a0:A	H,F;U	a4;a1:O Hp0(SB);a2:AK	D,D;U	a2;a3:R$32,80(D);A	H,D
A D,r0+16(FP)
c
a4:B	·_consts+2152(SB),G;j	M,G;C(G),G;B	64(D),M;g	M,G;w	a8;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),G;B	Ty9(SB),J;g	N,J;T	a7
B	D,m+0(FP)
A	F,28a;A	H,24a;B(G),M;A	H,J;B	G,F;O	M
B	m+0(FP),H
K	40(H),$0;T	a6;A	24a,F;E(F)(D*1),J;A	28a,G;K	G,J;AH	a5;k	J,G;r$-2,G;E(G)(J*1),F;a5:B	H,D;A	F,H;U	a3;a6:Q	D,D
A D,r0+16(FP)
c
a7:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,H;aa:E-1(H),G;A	G,N;W(N)(M*1),N;B	·_consts+2168(SB),S;E(S)(N*4),N;A	N,N;A(M)(N*1),N;K	N,$1;AW	a4;K	J,G;AH	a9;A	G,H;U	a4

TEXT ·Fn36424(SB),$40-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;B	32(D),M;K	G,$65536;Af	a1;E-32(N),G;A	G,80(D);K	H,J;w	a3;A	H,G;W(G)(M*1),G;B	·_consts+2176(SB),N;R	N,G;W(G)(M*1),G;L	G,G;Y	a0;A	H,F;U	aa;a0:A	H,F;U	a4;a1:O Hp0(SB);a2:AK	D,D;U	a2;a3:R$32,80(D);A	H,D
A D,r0+16(FP)
c
a4:B	·_consts+2184(SB),G;j	M,G;C(G),G;B	64(D),M;g	M,G;w	a8;B	56(D),M;s$4,G;B(M)(G*1),N;B	8(M)(G*1),G;B	Ty9(SB),J;g	N,J;T	a7
B	D,m+0(FP)
A	F,28a;A	H,24a;B(G),M;A	H,J;B	G,F;O	M
B	m+0(FP),H
K	40(H),$0;T	a6;A	24a,F;E(F)(D*1),J;A	28a,G;K	G,J;AH	a5;k	J,G;r$-2,G;E(G)(J*1),F;a5:B	H,D;A	F,H;U	a3;a6:Q	D,D
A D,r0+16(FP)
c
a7:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,H;aa:E-1(H),G;A	G,N;W(N)(M*1),N;R$95,N;W	R8B,N;K	N,$94;AO	a4;K	J,G;AH	a9;A	G,H;U	a4

TEXT ·Fn36609(SB),$64-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),F;A	F,48a;R$-16,F;A	F,52a;A	F,80(D);A$8464049,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;L	D,D;T	a0
B	m+0(FP),H
B	32(H),F
A	l1+12(FP),J
A	J,J;A$196610,(F)(J*1);A$1,D;U	a3;a0:
B	m+0(FP),D
A	l0+8(FP),J
A$9433049,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D;L	D,D;T	a1
B	m+0(FP),H
B	32(H),F
A	l1+12(FP),J
A	J,J;A$196608,(F)(J*1);A$1,D;U	a3;a1:
B	m+0(FP),D
A	l0+8(FP),J
A$9412165,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;T	a2
A	l1+12(FP),H
A	H,H;A$196610,(G)(H*1);B	F,H;A$1,D;U	a3;a2:A	48a,N;R$-12,N
A	l0+8(FP),S
A	S,(G)(N*1);A	52a,M;A	M,N
A	l3+20(FP),S
A	S,(G)(N*1);B	F,D
A	l2+16(FP),J
A$9594108,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn36713(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;B	F,H;Q	D,D;a3:A	48a,F;A	F,80(H)
A D,r0+24(FP)
c
a4:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn36765(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;A	80(D),M;A	M,52a;E-16(M),G;A	G,80(D);E	24(J),N;A(N)(F*1),N;L	N,N;Y	a0;E	20(J),N;A(N)(F*1),N;A	G,S;A	N,(F)(S*1);R$4,J;A$8850325,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn36745(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F
A	l0+8(FP),J
E	4(J),G;A(G)(F*1),G;A	J,N;A	G,(F)(N*1);A	52a,M;a0:E	16(J),G;A(G)(F*1),N;q	N;A	N,(F)(G*1);K	N,$9;Af	a1;R$4,J;A$9028173,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn36745(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),H
A	l0+8(FP),J
E	4(J),G;A(G)(H*1),G;A	J,M;A	G,(H)(M*1);B	F,D;A	52a,M;B	H,F;a1:E	12(J),H;A(H)(F*1),H;L	H,H;Y	a2;A	J,H;A(F)(H*1),H;L	H,H;A$0,H;A$23,F;u	F,H;U	a3;a2:A$23,H;a3:A	M,80(D);A	H,D
A D,r0+16(FP)
c
a4:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn3678(SB),$72-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),P
B	32(D),F;A	80(D),V;A	V,60a;E-16(V),X;A	X,80(D);E-8(V),X;A	M,(F)(X*1);E-12(V),X;A	G,(F)(X*1);E-4(V),X;A	H,(F)(X*1);L	H,H;Af	a0
A	M,l2+16(FP)
A	S,l5+28(FP)
A$3,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn35998(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a3;A	60a,M;R$-4,M
A	l0+8(FP),J
A$3,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn35999(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),M
A	l5+28(FP),S
A	l6+32(FP),P
A	60a,V;a0:L	M,M;Af	a1;A$4,H;A	S,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn35998(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a3;A	60a,M;R$-8,M
A	l0+8(FP),J
A$4,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn35999(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a3
A	l0+8(FP),J
A	l3+20(FP),G
A	l6+32(FP),P
A	60a,V;a1:L	G,G;Af	a2;A$2,H;A	P,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn35998(SB);C 24a,D
B	m+0(FP),D
K	40(D),$0;T	a3;A	60a,M;R$-12,M
A	l0+8(FP),J
A$2,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn35999(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;B	F,D;A	60a,V;a2:A	V,80(D)
c
a3:
c

TEXT ·Fn36840(SB),$0-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	H,H;AW	a0;B	32(D),F;A	J,D;U	a2;a0:A	J,D;a1:k	D,J;A	J,D
A D,r0+16(FP)
c
a2:A	J,G;j	F,G;AA(G),G;L	G,G;Af	a3;Y	a1;A$1,M;U	a6;a3:K	G,$-113;T	a4;A$3,M;U	a5;a4:A$2,M;a5:K	M,H;Ad	a1;E	1(J),N;W(N)(F*1),N;R$95,N;W	R8B,N;K	N,$94;AO	a1;K	G,$-113;T	a6;E	2(J),G;W(G)(F*1),G;R$95,G;W	SIB,G;K	G,$94;AO	a1;a6:k	M,H;R	M,J;L	H,H;AS	a2;U	a1

TEXT ·Fn36862(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;A	80(D),N;A	N,48a;E-32(N),S;A	S,80(D);E-12(N),S;B$0,(F)(S*1);E-4(N),S;A	S,60a;AB$0,(F)(S*1);E-25(N),S;E-20(N),P;A	P,56a;E-24(N),V;A	V,52a;E-16(N),X;R$-24,N;L	H,H;u	J,S;A	S,(F)(P*1);A	S,(F)(V*1);K	H,$1;A$1,P;BA	P,H;E(H)(S*1),S;E-1(S),S;A	S,(F)(X*1);A	N,J;A	M,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn36863(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),H;A	52a,J;A(J)(H*1),J;A	J,G;AB$0,(H)(G*1);A	48a,G;E-8(G),M;A	60a,N;W(H)(N*1),N;A	56a,S;A(S)(H*1),S;A(M)(H*1),H;A	G,80(F);L	N,N;Y	a0;A$-1,H;U	a1;a0:k	S,J;R	J,H;a1:A	H,D
A D,r0+24(FP)
c
a2:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn36955(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;AN$2,H;AO	a1;A	J,H;A(F)(H*1),H;L	H,H;Y	a3;R$4,H;A	H,H;A(H)(F*1),H;E	16(J),G;A	G,G;A(G)(F*1),G;y$10,G;A	80(D),M;R$-4,M;A	H,(F)(M*1);L	G,G;Y	a3;K	G,$4;AH	a0;Q	H,H;U	ac;a0:Q	H,H;Q	G,G;U	aa;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
E	4(J),H;A	H,H;B	H,40a;A(H)(F*1),J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;B	40a,F;A$0,(H)(F*1)
A	l0+8(FP),F
A	F,F;B	F,40a;A(H)(F*1),J;L	J,J;Y	a2;A	J,G;A(G)(H*1),H;L	H,H;Y	a2;A	J,36a;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	36a,J;a2:B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),H;B	40a,F;A$0,(H)(F*1)
c
a3:E	4(J),H;A	H,H;A(F)(H*1),H;L	H,H;Y	a1;E	20(J),G;A	G,G;A(G)(F*1),G;y$3,G;A	80(D),M;R$-4,M;A	H,(F)(M*1);L	G,G;Y	a1;K	G,$4;AH	a4;Q	H,H;U	a8;a4:Q	H,H;Q	G,G;U	a6;a5:z	G;q	H;a6:A(M)(F*1),N;R	H,N;A	N,N;AB$0,(F)(N*1);K	G,$1;T	a5;U	a1;a7:A	N,G;a8:A(M)(F*1),N;R	H,N;A	N,N;AB$0,(F)(N*1);A(M)(F*1),N;E(N)(H*1),N;E	1(N),N;A	N,N;AB$0,(F)(N*1);A(M)(F*1),N;E(N)(H*1),N;E	2(N),N;A	N,N;AB$0,(F)(N*1);A(M)(F*1),N;E(N)(H*1),N;E	3(N),N;A	N,N;AB$0,(F)(N*1);R$4,H;A	G,N;r$-4,G;K	G,H;T	a7;U	a1;a9:z	G;q	H;aa:A(M)(F*1),N;R	H,N;A	N,N;AB$0,(F)(N*1);K	G,$1;T	a9;U	a3;ab:A	N,G;ac:A(M)(F*1),N;R	H,N;A	N,N;AB$0,(F)(N*1);A(M)(F*1),N;E(N)(H*1),N;E	1(N),N;A	N,N;AB$0,(F)(N*1);A(M)(F*1),N;E(N)(H*1),N;E	2(N),N;A	N,N;AB$0,(F)(N*1);A(M)(F*1),N;E(N)(H*1),N;E	3(N),N;A	N,N;AB$0,(F)(N*1);R$4,H;A	G,N;r$-4,G;K	G,H;T	ab;U	a3

TEXT ·Fn37066(SB),$0-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),D;A$-1024,F;U	a1;a0:R$32,F;a1:E(F)(J*1),G;E	1024(G),G;A	G,G;B(D)(G*1),M;E(F)(H*1),N;E	1024(N),N;A	N,N;XORQ(D)(N*1),M;B	M,(D)(G*1);E(F)(J*1),G;E	1032(G),G;A	G,G;B(D)(G*1),M;E(F)(H*1),N;E	1032(N),N;A	N,N;XORQ(D)(N*1),M;B	M,(D)(G*1);E(F)(J*1),G;E	1040(G),G;A	G,G;B(D)(G*1),M;E(F)(H*1),N;E	1040(N),N;A	N,N;XORQ(D)(N*1),M;B	M,(D)(G*1);E(F)(J*1),G;E	1048(G),G;A	G,G;B(D)(G*1),M;E(F)(H*1),N;E	1048(N),N;A	N,N;XORQ(D)(N*1),M;B	M,(D)(G*1);K	F,$-32;T	a0
c

TEXT ·Fn3707(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,60a;E-16(M),G;A	G,80(D);E	28(J),N;A(N)(F*1),J;B	·_consts+256(SB),N;A(N)(F*1),N;E-12(M),S;A	N,(F)(S*1);A	G,N;E-8(M),S;A	S,(F)(N*1);A$9242667,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;Y	a0;A	60a,H;U	a4;a0:B	32(F),G;A	60a,M;E-8(M),N;A(G)(N*1),N;A(N)(G*1),N;R$-24,N;A	N,N;A(N)(G*1),J;L	J,J;T	a1;B	F,D;Q	J,J;A$9048938,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;A	60a,H;U	a4;a1:R$-4,M;B	F,D;A$49,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn35998(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:
c
a3:B	32(F),D;A	60a,H;E-4(H),J;j	D,J;C(J),J
A	l1+12(FP),G
E	8(G),M;A$4,(D)(M*1);A	G,G;B	J,(D)(G*1);a4:A	H,80(F)
c

TEXT ·Fn37140(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a6;B	32(D),H;E	236(J),F;A(F)(H*1),F;A	F,G;A(G)(H*1),M;L	M,M;Y	a0;E	24(M),J;A(J)(H*1),N;A	N,(H)(G*1);B$0,(H)(J*1);R$4,F;A(F)(H*1),J;L	J,J;AW	a5;z	J;A	J,(H)(F*1);A	M,D
A D,r0+16(FP)
c
a0:
B	D,m+0(FP)
A	J,l0+8(FP)
Q	J,J;B D,(f);A J,8a;O ·gcasmFwdFn15365(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;L	D,D;T	a1;Q	M,M;U	a5;a1:A	D,44a;B	32(H),F
A	l0+8(FP),G
R$204,G;A(G)(F*1),G;E	80(D),M;A	G,(F)(M*1);L	G,G;Y	a2;A	G,G;q(F)(G*1);a2:B	H,D;A$8497659,J;B D,(f);A J,8a;O ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:B	32(H),H;A	44a,F;E	8(F),J;A	D,(H)(J*1);E	20(F),J;A$0,(H)(J*1);E	32(F),J;A	F,(H)(J*1);A	F,M;a5:A	M,D
A D,r0+16(FP)
c
a6:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn37162(SB),$88-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	96(D),G;A	F,M;k	G,F;K	F,$65536;AD	a0;O Hp0(SB);U	ab;a0:
B	D,m+0(FP)
A	H,l1+12(FP)
E-32(M),F;A	F,80(D);A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;j	·_consts+2192(SB),F;C(F),F;B	64(H),G;g	G,F;w	aa;B	56(H),G;s$4,F;B(F)(G*1),M;B	8(F)(G*1),F;B	Ty9(SB),J;g	M,J;T	a9;E	1(D),J;A	J,72a;B(F),G;B	H,D;n$-32;O	G;n$32
B	m+0(FP),H
K	40(H),$0;T	a4;L	D,D;T	a1;B	H,D;Q	J,J;A	J,H;A	H,M;A$9742451,G;A	H,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn37099(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;Q	D,D;U	a6;a1:A	D,76a;B	H,D
A	l1+12(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D;A	72a,H;K	D,H;AO	a2;A	D,68a
B	m+0(FP),D
A	76a,J
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37991(SB);C 16a,D;A	68a,F;A	72a,G;K	F,G;a2:AO	a3
B	m+0(FP),F
A	76a,D;U	a6;a3:
B	m+0(FP),D
Q	J,J;A	J,H;A	H,M;A$9767916,G;A	H,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn37099(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),G;j	·_consts+16(SB),G;C(G),G;B	64(D),M;g	M,G;w	a8;B	56(D),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty3(SB),J;g	N,J;T	a7;B(F),H;A	76a,J;n$-32;O	H;n$32
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:B	H,F;Q	D,D;a6:R$32,80(F)
A D,r0+16(FP)
c
a7:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:B	M,D;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);ab:U	ab

TEXT ·Fn37223(SB),$80-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
AC	AL,(D);L	J,J;Y	a2;L	M,M;Y	a2
B	D,m+0(FP)
L	G,G;Y	a3;B	32(D),F;E	224(J),S;A(S)(F*1),P;L	P,P;T	a0;Q	H,H;A$9811956,G;A	H,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn37099(SB)
B	m+0(FP),F
K	40(F),$0;T	a4
c
a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	S,68a;E	4(P),G;A(G)(F*1),M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37131(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;L	D,D;Y	a1;B	32(F),S;E	32(D),P;A	68a,V;A(V)(S*1),X;A	X,64a;A	D,(S)(V*1);A(P)(S*1),M
A	l0+8(FP),J
A	l1+12(FP),H
A	D,G;Q	N,N;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn37241(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),D;A	68a,H;A	64a,F;A	F,(D)(H*1)
c
a1:B	F,D
A	l0+8(FP),J
A	l1+12(FP),H
Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37240(SB)
B	m+0(FP),F
K	40(F),$0;T	a4;a2:
c
a3:Q	H,H;A$9814792,G;A	H,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn37099(SB)
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:
c
a5:
c

TEXT ·Fn37226(SB),$80-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
AC	AL,(D);L	G,G;Y	a6;B	32(D),F;E	12(M),S;A(S)(F*1),S;L	S,S;Y	a6
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
U	a1;a0:B	F,D
A	l0+8(FP),J
A	l2+16(FP),M
B	S,F;A	P,S;a1:E	4(S),P;A(P)(F*1),V;R$-3,V;K	V,$2;AO	a7;A	S,64a;A	P,68a;E	80(J),G;A(G)(F*1),J;E	40(S),G;A(G)(F*1),H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15368(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a8;B	32(F),S;A	68a,P;A(S)(P*1),P;K	P,$4;T	a2;L	D,D;Y	a5;U	a3;a2:E	8(D),G;A$24056021,(S)(G*1);a3:
A	l0+8(FP),G
E	84(G),M;A(M)(S*1),J;L	J,J;T	a4;A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn15359(SB)
B	m+0(FP),D
K	40(D),$0;T	a8;B	32(D),S;B	D,F;U	a5;a4:A	D,H;B	F,D;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn15399(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a8;B	32(D),S;B	D,F;a5:A	64a,P;R$24,P;A(P)(S*1),P;L	P,P;T	a0;a6:
c
a7:Q	H,H;A$9747777,G;A	H,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn37099(SB)
B	m+0(FP),F
K	40(F),$0;Y	a9;a8:
c
a9:
c

TEXT ·Fn37376(SB),$152-28
I
B m+0(FP),D
C l0+8(FP),J
B l1+16(FP),H
B	32(D),F;E	48(J),N;B(N)(F*1),N;g	N,H;w	a7;E	24(J),N;W(N)(F*1),N;E	8(J),G;AN$1,N;AH	a5
B	D,m+0(FP)
A	J,l0+8(FP)
B	H,l1+16(FP)
A	G,92a;Q	M,M;B D,(f);A J,8a;B H,16a;A M,24a;A G,28a;O ·gcasmFwdFn37387(SB);C 32a,D
B	m+0(FP),F
B	32(F),N;L	D,D;T	a0;Q	D,D;U	a1;a0:E	48(D),S;A(S)(N*1),J;B	F,D;Q	H,H;A	H,M;A	92a,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn37517(SB);C 24a,D
B	m+0(FP),F
B	32(F),N;a1:L	D,D;Y	a4
A	l0+8(FP),G
E	92(G),S;A(N)(S*1),S;L	S,S;Y	a3;E	8(S),P;B(N)(P*1),V;AV	V,V;Y	ae;A	D,V;W(N)(V*1),V;L	V,V;T	a2;A$5381,V;U	ai;a2:E	1(D),X;A$5381,H;U	ah;a3:B	F,D;A	92a,J;A$18,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37398(SB);Q	D,D;U	aa;a4:A$-1,D;U	a9;a5:K	J,$-8;Y	a6;E	12(J),H;A$0,(F)(H*1);A	G,H;A$25,(F)(H*1);a6:A$-1,D
A D,r0+24(FP)
c
a7:K	J,$-8;Y	a8;E	8(J),H;R$12,J;A$0,(F)(J*1);A	H,H;A$18,(F)(H*1);a8:A$-1,D
A D,r0+24(FP)
c
a9:
A D,r0+24(FP)
c
aa:L	D,D;T	ab;A$-1,D;U	a9;ab:
B	m+0(FP),D
A	l0+8(FP),J
B	l1+16(FP),H
A$1,M;B D,(f);A J,8a;B H,16a;A M,24a;O ·gcasmFwdFn37522(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;T	ad;L	D,D;Y	ac;A$-1,D;U	a9;ac:B	32(F),H
A	l0+8(FP),F
R$64,F
B	l1+16(FP),J
y$4,J;R(H)(F*1),J;E	12(J),F;AB$1,(H)(F*1);Q	D,D;U	a9;ad:Q	D,D
A D,r0+24(FP)
c
ae:B	F,D;A	92a,J;A$9,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37398(SB);af:Q	D,D;U	aa;ag:q	X;A	V,H;A	Z,V;ah:A	H,Z;y$2,H;E(Z)(H*8),Z;W	R11B,V;R	Z,V;A	X,Z;W(N)(Z*1),Z;L	Z,Z;T	ag;ai:A	D,88a;A	P,116a;A	V,84a;E	16(S),X;A	X,112a;A	S,S;B	S,128a;A(N)(S*1),Z;A(N)(X*1),d;L	Z,Z;T	aj;A	d,104a;A	Z,100a;B	N,136a;O Hp1(SB);A	100a,D;L	D,D
B	m+0(FP),F
A	l0+8(FP),G
B	136a,N;B	128a,S;A	116a,P;A	84a,V;A	112a,X;A	D,Z;A	104a,d;A	88a,D;aj:Y	b3;A	D,H;A	V,D;B	F,J;Q	F,F;DIVL	Z;E(d)(F*4),F;A	F,F;A(N)(F*1),Z;L	Z,Z;Y	ak;B	F,120a;Q	D,D;U	am;ak:B	J,F;U	ae;al:A	Z,D;A	d,Z;am:E	28(Z),d;A(N)(d*1),d;K	d,V;T	an;A	Z,96a;A	D,80a;A	Z,F;A(N)(F*1),F;B	J,D;A	H,J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	ao;A	88a,H;B	120a,F
B	m+0(FP),J
B	128a,S;A	116a,P;A	84a,V;A	112a,X;A	96a,Z;B	G,N
A	l0+8(FP),G
an:E	24(Z),d;A(N)(d*1),d;L	d,d;T	al;B	J,F;U	ae;ao:A	96a,J;E	8(J),N;B(N)(G*1),N;g	N,$-1;T	au;E	24(J),H;A(H)(G*1),H;A	80a,M;L	M,M;Y	ap;R$24,M;A	H,(G)(M*1);U	aq;ap:B	120a,M;A	H,(G)(M*1);aq:B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;A	116a,F;B(H)(F*1),G;DECQ	G;B	G,(H)(F*1);B	128a,M;A(M)(H*1),J;K	J,$257;AH	av;AV	G,G;Af	ar;Aj	X0,X0;As	G,X0;U	as;ar:B	G,N;r$1,G;AU$1,N;ORQ	G,N;Aj	X0,X0;As	N,X0;ADDSD	X0,X0;as:A	J,G;Aj	X1,X1;As	G,X1;AF	·gcf64_3f847ae147ae147b(SB),X2;MULSD	X2,X1;AQ	X1,X0;AO	av;A	J,G;v$1,G;K	J,G;Y	ay;A	J,76a;A	G,108a;A	G,J;A$4,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn38024(SB);C 16a,D;L	D,D;Y	at;A	D,72a
B	m+0(FP),H
B	32(H),F;A	116a,G;B(G)(F*1),G;A	112a,M;A(M)(F*1),J;AV	G,G;Y	ax;A	76a,G;A	108a,N;Q	S,S;U	az;at:
B	m+0(FP),D
A	92a,J;A$14,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37398(SB);Q	D,D;U	aw;au:E	16(J),N;B$-1,(G)(N*1);B	F,D;av:A$1,D;U	aa;aw:L	D,D;Y	af
B	m+0(FP),D
U	av;ax:B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;B	128a,F;A	108a,G;A	G,(H)(F*1);A	112a,F;A	72a,G;A	G,(H)(F*1);ay:A$1,D;U	aw;az:E(J)(S*4),P;A	P,P;A(P)(F*1),P;L	P,P;T	b2;b0:q	S;K	G,S;T	az;U	ax;b1:A	d,D;B	Z,F;A	X,P;b2:E	24(P),V;A(V)(F*1),X;E	28(P),Z;A(Z)(F*1),Z;A	D,d;A	Z,D;B	F,Z;Q	F,F;DIVL	N;E(d)(F*4),F;A	F,F;A(F)(Z*1),D;A	D,(Z)(V*1);A	P,(Z)(F*1);L	X,X;T	b1;A	d,D;B	Z,F;U	b0;b3:O	Tdiv(SB);AK	D,D

TEXT ·Fn3744(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;E	8(J),G;A(G)(F*1),H;E	4(J),N;A(F)(N*1),S;K	S,H;w	a0;A	J,N;A(F)(N*1),N;U	a3;a0:K	H,$-129;w	a1;Q	J,J;U	a4;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,60a;A	N,56a;A	J,G;B	G,64a;A(F)(G*1),G;k$-128,H;A	H,48a;E	12(J),M;A(M)(F*1),F;AE	F,H;y$2,H;A	G,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn4328(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;T	a2;Q	J,J;U	a4;a2:B	32(F),G;A	56a,N;A	48a,S;A	S,(G)(N*1);B	64a,N;A	D,(G)(N*1);A	60a,N;A(N)(G*1),H
A	l0+8(FP),J
A	D,M;B	F,D;B	G,F;A	N,G;A	M,N;a3:E	1(H),S;A	S,(F)(G*1);E	12(J),G;A(F)(G*1),M;AE	M,H;E(H)(N*1),J;L	M,M;Y	a4;A	J,52a;Q	H,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp55(SB);A	52a,J;a4:A	J,D
A D,r0+16(FP)
c
a5:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn37445(SB),$56-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a3
B	D,m+0(FP)
B	32(D),G;E	4(J),M;A(M)(G*1),M;L	M,M;Y	a1;E	32(J),N;AF(G)(N*1),X1;E	48(J),N;AF(G)(N*1),X0;E	56(J),N;AF(G)(N*1),X2;E	40(J),N;AF(G)(N*1),X3;SUBSD	X0,X2;ADDSD	X2,X0;MOVUPS	X0,X2;SUBSD	X3,X2;AQ	X1,X2;Ad	a0;AF	·gcf64_3ff0000000000000(SB),X1;AQ	X3,X1;w	a1;AQ	X1,X0;T	a1;JPS	a1;a0:A	J,S;E	12(J),P;B	64(D),V;C	M,M;A(S)(G*1),S;A(P)(G*1),H;g	V,M;w	a7;B	56(D),G;s$4,M;B(M)(G*1),P;B	8(M)(G*1),F;B	Ty15(SB),G;g	P,G;T	a6
A	J,l0+8(FP)
AF	X0,40a;A	N,36a;B(F),G;A	S,J;O	G
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),G;A	36a,M;AF	40a,X0;AF	X0,(G)(M*1)
A	l0+8(FP),J
a1:E	16(J),M;A(M)(G*1),M;L	M,M;Y	a3;A	J,N;E	24(J),S;B	64(D),P;C	M,M;A(G)(N*1),J;A(S)(G*1),H;g	P,M;w	a5;B	56(D),G;s$4,M;B(M)(G*1),N;B	8(M)(G*1),F;B	Ty4(SB),G;g	N,G;T	a4;B(F),G;O	G
B	m+0(FP),G
K	40(G),$0;Y	a3;a2:
c
a3:
c
a4:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a5:O	Tbnd(SB);a6:B	P,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);AK	D,D

TEXT ·Fn37678(SB),$48-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);L	J,J;Y	a0;B	32(D),H;U	a1;a0:
B	D,m+0(FP)
A$312,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37541(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a3;L	D,D;Y	a2;B	32(F),H;A	D,J;a1:E	8(J),F;B$0,(H)(F*1);A	J,F;A$0,(H)(F*1);E	16(J),F;B$0,(H)(F*1);E	24(J),F;B$0,(H)(F*1);E	32(J),F;B$0,(H)(F*1);E	144(J),F;B$0,(H)(F*1);E	152(J),F;B$0,(H)(F*1);E	160(J),F;B$0,(H)(F*1);E	168(J),F;B$0,(H)(F*1);E	288(J),F;B$0,(H)(F*1);E	296(J),F;B$0,(H)(F*1);E	304(J),F;B$0,(H)(F*1);E	136(J),F;B$0,(H)(F*1);B	·_consts+2200(SB),F;B(H)(F*1),F;E	128(J),G;B	F,(H)(G*1);B	·_consts+2208(SB),F;B(H)(F*1),F;E	120(J),G;B	F,(H)(G*1);B	·_consts+2216(SB),F;B(H)(F*1),F;E	112(J),G;B	F,(H)(G*1);B	·_consts+2224(SB),F;B(H)(F*1),F;E	104(J),G;B	F,(H)(G*1);E	272(J),F;B$0,(H)(F*1);B	·_consts+2200(SB),F;B(H)(F*1),F;E	264(J),G;B	F,(H)(G*1);B	·_consts+2208(SB),F;B(H)(F*1),F;E	256(J),G;B	F,(H)(G*1);B	·_consts+2216(SB),F;B(H)(F*1),F;E	248(J),G;B	F,(H)(G*1);B	·_consts+2224(SB),F;B(H)(F*1),F;E	240(J),G;B	F,(H)(G*1);A	J,D
A D,r0+16(FP)
c
a2:Q	D,D
A D,r0+16(FP)
c
a3:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn378(SB),$64-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;E	12(J),F;A(F)(H*1),G;L	G,G;AW	a0;A	F,52a;A$12,G;Q	M,M;U	a6;a0:E	4(J),F;A(H)(F*1),J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H
A	l0+8(FP),F
E	8(F),G;A(G)(H*1),M;L	M,M;AW	a1;A	G,52a;A$12,J;Q	M,M;U	a4;a1:A	F,F;A(H)(F*1),J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a2
A	l0+8(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
c
a2:
c
a3:A	44a,J;R$16,J;A	F,M
A	l0+8(FP),F
a4:A	J,44a;A	M,36a;A	F,F;A(H)(F*1),F;R	J,F;A	F,F;A(F)(H*1),J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;A	36a,F;q	F;A	52a,G;A(G)(H*1),M;K	M,F;AS	a3
A	l0+8(FP),F
U	a1;a5:A	48a,N;R$16,N
A	l0+8(FP),J
A	N,G;A	F,M;a6:A	G,48a;A	M,40a;E	4(J),F;A(H)(F*1),F;R	G,F;A	F,F;A(H)(F*1),J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;A	40a,F;q	F;A	52a,G;A(G)(H*1),M;K	M,F;AS	a5
A	l0+8(FP),J
U	a0

TEXT ·Fn37955(SB),$88-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;B	·_consts+2232(SB),G;A(F)(G*1),G;L	G,G;Af	a4
A	J,l0+8(FP)
B	·_consts+2240(SB),N;A(N)(F*1),N;K	N,$28255056;Y	a0;A	G,60a;B D,(f);O ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),J
A	60a,G;a0:B	·_consts+2248(SB),N;A(N)(F*1),N;r$-1073741825,G;K	N,G;Y	a3;B	·_consts+2232(SB),G;A(F)(G*1),S;L	S,S;A	N,P;u	S,N;A	N,(F)(G*1);Y	a2;B	·_consts+2232(SB),G;A(F)(G*1),N;AY$1073741824,P;L	N,N;A	P,S;u	N,P;A	P,(F)(G*1);Y	a1;A	S,76a;U	ad;a1:A$1,H;U	a5;a2:A$1,H;U	a5;a3:Q	H,H;U	a5;a4:Q	H,H;a5:A	H,64a;A$27963360,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37943(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;B	32(F),G;L	D,D;Af	aa;B	·_consts+2256(SB),M;A(M)(G*1),M;K	M,$10;Y	a6;B	·_consts+2264(SB),M;A(M)(G*1),N;B	·_consts+2272(SB),S;A(S)(G*1),S;K	S,N;T	a9;a6:B	F,D;A$27963360,J;A$10,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn37941(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a8;a7:
c
a8:B	32(F),G;U	aa;a9:E	1(N),D;A	D,(G)(M*1);A	N,D;AB$10,(G)(D*1);aa:A	64a,D;L	D,D;Y	ab;j	·_consts+2232(SB),G;A$0,(G);ab:
c
ac:A	P,S;ad:AN$30,N;AH	ae;A	N,G;AY$1073741824,N;B	·_consts+2232(SB),P;A(F)(P*1),V;K	G,V;Ah	N,V;A	V,(F)(P*1);T	ai;ae:A	80(D),G;E-16(G),P;A	P,80(D);A$-100,H;U	ag;af:R$4,H;ag:B	·_consts+2232(SB),P;A(F)(P*1),P;K	P,N;T	ah;E-4(G),P;A$0,(F)(P*1);B	·_consts+2232(SB),V;A(F)(V*1),V;K	V,N;T	ah;A$0,(F)(P*1);B	·_consts+2232(SB),V;A(F)(V*1),V;K	V,N;T	ah;A$0,(F)(P*1);B	·_consts+2232(SB),V;A(F)(V*1),V;K	V,N;T	ah;A$0,(F)(P*1);K	H,$-4;T	af;B	·_consts+2232(SB),P;A(F)(P*1),P;K	P,N;T	ah;A	G,72a;A	N,68a;U	ak;ah:A	G,80(D);ai:B	·_consts+2232(SB),G;A(F)(G*1),N;L	N,N;A	S,P;u	N,S;A	S,(F)(G*1);T	ac;A$1,H;U	a5;aj:A	H,N;ak:A$27963428,J;A	N,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn38010(SB);C 24a,D
B	m+0(FP),D
B	32(D),F;B	·_consts+2232(SB),G;A(F)(G*1),G;A	68a,H;K	G,H;Y	aj
A	l0+8(FP),J
A	72a,G;A	76a,S;U	ah

TEXT ·Fn37962(SB),$104-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);K	J,$-1;Y	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	32(D),F;E	68(H),G;A(G)(F*1),G;L	G,G;Af	a4;B	·_consts+2240(SB),N;A(N)(F*1),N;K	N,$28255056;Y	a0;A	G,76a;B D,(f);O ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),H
A	l0+8(FP),J
A	76a,G;a0:B	·_consts+2248(SB),N;A(N)(F*1),N;r$-1073741825,G;K	N,G;Y	a3;E	68(H),G;A	G,S;A(F)(S*1),P;L	P,P;A	N,V;u	P,N;A	N,(F)(S*1);Y	a2;AY$1073741824,V;L	N,N;A	V,P;u	N,V;A	V,(F)(S*1);Y	a1;A	G,68a;B	S,88a;A	P,84a;U	ad;a1:A$1,G;U	a6;a2:A$1,G;U	a6;a3:Q	G,G;U	a6;a4:Q	G,G;U	a6;a5:
c
a6:E	4(H),M;A(F)(M*1),N;L	G,G;L	N,N;T	a8;A	G,60a;A	M,80a;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn37928(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	ab;B	32(H),D;A	80a,H;A(H)(D*1),F;L	F,F;T	a7;A	60a,H;L	H,H
A	l1+12(FP),H
B	D,F;U	aa;a7:
A	l0+8(FP),J
A	60a,G;A	H,M;A	F,N
A	l1+12(FP),H
B	D,F;a8:E	40(H),D;A(D)(F*1),D;R$-8,D;K	N,D;w	a9;E-1(N),D;A	D,(F)(M*1);A	D,D;AB	BL,(F)(D*1);A	H,D;r$-17,(F)(D*1);L	G,G;Y	a5;E	68(H),D;A	D,D;A$0,(F)(D*1);U	a5;a9:L	G,G;aa:Y	a5;E	68(H),D;A	D,D;A$0,(F)(D*1)
c
ab:
c
ac:A	V,P;ad:AN$30,N;AH	ae;A	N,V;AY$1073741824,N;A(F)(S*1),X;K	V,X;Ah	N,X;A	X,(F)(S*1);T	ai;ae:A	80(D),V;E-16(V),X;A	X,80(D);A$-100,M;U	ag;af:R$4,M;ag:A(F)(S*1),X;K	X,N;T	ah;E-4(V),X;A$0,(F)(X*1);A(F)(S*1),Z;K	Z,N;T	ah;A$0,(F)(X*1);A(F)(S*1),Z;K	Z,N;T	ah;A$0,(F)(X*1);A(F)(S*1),Z;K	Z,N;T	ah;A$0,(F)(X*1);K	M,$-4;T	af;A(F)(S*1),X;K	X,N;T	ah;A	V,72a;A	N,64a;U	ak;ah:A	V,80(D);ai:A(F)(S*1),N;L	N,N;A	P,V;u	N,P;A	P,(F)(S*1);T	ac;A$1,G;U	a6;aj:A	68a,G;A	H,N;ak:A	G,J;A	N,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn38010(SB);C 24a,D
B	m+0(FP),D
B	32(D),F;B	88a,G;A(G)(F*1),N;A	64a,H;K	N,H;Y	aj
A	l1+12(FP),H
A	l0+8(FP),J
A	68a,G;B	88a,S;A	84a,P;A	72a,V;U	ah

TEXT ·Fn3822(SB),$80-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;E	4(J),G;A	G,68a;E	8(J),M;A	M,64a;A(M)(F*1),M;R$4,M;A(F)(M*1),J;A(G)(F*1),F;A	F,56a;A$12,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn3779(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;L	D,D;T	a0;B	32(F),H
A	l0+8(FP),F
E	160(F),J;AB$0,(H)(J*1);E	164(F),J;A$2,(H)(J*1);U	a4;a0:A	D,60a
A	l0+8(FP),J
A	l1+12(FP),H
A	D,M;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn3862(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),G
A	l0+8(FP),M
E	164(M),N;A	D,(G)(N*1);L	D,D;T	a1;A	56a,H;R$4,H;A(H)(G*1),H;R$4,H;A(H)(G*1),H;R$28,H;A	60a,F;A	F,(G)(H*1);E	8(F),H;A$0,(G)(H*1);A	M,F;B	G,H;U	a4;a1:A	64a,M;A(M)(G*1),M;R$4,M;A(M)(G*1),J;B	F,D;A	60a,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn3782(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a3;a2:Q	D,D
A D,r0+24(FP)
c
a3:B	32(F),G
A	l0+8(FP),F
B	G,H;a4:A	68a,J;A(H)(J*1),J;A	J,G;A$0,(H)(G*1);E	164(F),G;A(H)(G*1),G;L	G,G;Y	a5;R$4,J;A$0,(H)(J*1);R$20,F;A(H)(F*1),F;E	51(F),J;AB$1,(H)(J*1);E	28(F),J;A(H)(J*1),J;A(J)(H*1),J;R$4,F;A	J,(H)(F*1);A$1,D
A D,r0+24(FP)
c
a5:R$20,F;A(H)(F*1),F;R$4,F;A$2682,(H)(F*1);A$1,D
A D,r0+24(FP)
c

TEXT ·Fn4227(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;E	72(J),G;A(G)(F*1),N;E	68(J),S;A(S)(F*1),P;E	1(P),V;K	N,V;AO	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,60a;A	S,56a;A	P,44a;E	64(J),G;A	G,52a;A(G)(F*1),J;A	J,40a;k	J,N;A	N,48a;E	4097(N),H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn4328(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),H;A	52a,F;A	D,(H)(F*1);L	D,D;Y	a1;A	48a,J;E(D)(J*1),J;E	4097(J),J;A	60a,G;A	J,(H)(G*1);A	44a,J;A	40a,G;k	G,J;E(D)(J*1),P
A	l0+8(FP),J
A	56a,S;B	H,F
A	l1+12(FP),H
a0:A	P,G;AB$10,(F)(G*1);E	1(P),G;A	G,(F)(S*1);A	H,G;W(F)(G*1),G;E	4(J),M;A(M)(F*1),M;A	J,J;A	M,(F)(J*1);K	G,$10;AZ	DL;W	DL,F;E(F)(H*1),D
A D,r0+24(FP)
c
a1:
A	l0+8(FP),F
R$124,F;A$2,(H)(F*1)
A	l2+16(FP),D
A D,r0+24(FP)
c
a2:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn4287(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	20(J),G;A(G)(F*1),N;E	8(N),S;A(F)(S*1),S;L	S,S;Y	a0;A	N,N;A(F)(N*1),N;A	S,J;Q	M,M;U	a2;a0:
c
a1:z	S;R$-4,M;a2:E(N)(J*4),P;E(M)(P*1),V;E-4(V),V;A	V,X;A(F)(X*1),X;R	M,P;K	X,H;Y	a3;K	S,$1;T	a1;U	a0;a3:Ag	M;L	M,M;Y	a4;B	F,56a;A	G,52a;A	V,J;A	P,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);B	56a,F;A	52a,G;a4:A(G)(F*1),D;R$8,D;z(F)(D*1);U	a0

TEXT ·Fn4319(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	16(J),G;A(G)(F*1),N;E	8(N),S;A(F)(S*1),S;L	S,S;Y	a0;A	N,N;A(F)(N*1),N;A	S,J;Q	M,M;U	a2;a0:
c
a1:z	S;R$-4,M;a2:E(N)(J*4),P;E(M)(P*1),V;E-4(V),V;A	V,X;A(F)(X*1),X;R	M,P;K	X,H;Y	a3;K	S,$1;T	a1;U	a0;a3:Ag	M;L	M,M;Y	a4;B	F,56a;A	G,52a;A	V,J;A	P,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);B	56a,F;A	52a,G;a4:A(G)(F*1),D;R$8,D;z(F)(D*1);U	a0

TEXT ·Fn4325(SB),$0-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
B	32(D),F;R$16,J;A(J)(F*1),J;E	8(J),G;A(G)(F*1),G;L	G,G;Y	a0;A	J,J;A(J)(F*1),J;E-1(G),N;E(J)(G*4),J;E-4(J),J;Ag	N;U	a5;a0:L	M,M;T	a1;Q	H,H;U	a3;a1:Q	D,D;Q	H,H;a2:A	M,J;A	D,(F)(J*1);a3:A	H,D
A D,r0+24(FP)
c
a4:q	N;R$-4,J;a5:A	J,G;A(G)(F*1),G;E	4(G),S;A(S)(F*1),S;K	S,H;T	a6;E	12(G),S;A(S)(F*1),S;K	S,$2;Y	a7;a6:L	N,N;T	a4;U	a0;a7:L	M,M;T	a8;A	G,H;U	a3;a8:Ag	N;A	N,D;A	G,H;U	a2

TEXT ·Fn4365(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	52(H),G;A	G,60a;A(G)(F*1),M;L	M,M;Y	a0
A	J,l0+8(FP)
E	84(H),G;A(G)(F*1),F;E	52(H),J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn3790(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F
A	l1+12(FP),G
E	64(G),M;AB$0,(F)(M*1);E	56(G),M;B$0,(F)(M*1);A	G,H
A	l0+8(FP),J
A	60a,G;a0:E	64(J),M;W(F)(M*1),M;E	64(H),N;AB	DIB,(F)(N*1);E	52(J),M;A(M)(F*1),N;L	N,N;Y	a2;A	M,56a;E	60(J),G;A(F)(G*1),G;E	60(H),M;A	G,(F)(M*1);E	84(H),G;A(F)(G*1),G;E	56(J),M;A	M,52a;A(F)(M*1),H;q	H;A	G,J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn3779(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),G;A	60a,N;A	D,(G)(N*1);L	D,D;Y	a3;A	52a,N;A(N)(G*1),M;K	M,$-1;Y	a1;B	G,64a;q	M;A	56a,N;A(N)(G*1),H;A	D,J;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);B	64a,G;A	52a,N;a1:A(N)(G*1),H
A	l1+12(FP),F
R$56,F;A	H,(G)(F*1);a2:Q	D,D
A D,r0+16(FP)
c
a3:A$2,D
A D,r0+16(FP)
c
a4:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn4394(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),H;A	96(D),F;A	H,J;k	F,H;K	H,$65536;AD	a0;O Hp0(SB);U	a6;a0:
B	D,m+0(FP)
B	32(D),H;E-32(J),F;A	F,80(D);B	·_consts+264(SB),F;A(H)(F*1),F;B	·_consts+272(SB),J;A	F,(H)(J*1);B	·_consts+280(SB),F;A(F)(H*1),F;B	·_consts+288(SB),J;A	F,(H)(J*1);B	·_consts+296(SB),F;B(H)(F*1),F;B	·_consts+304(SB),J;B	F,(H)(J*1);B	·_consts+312(SB),F;A$0,(H)(F*1);B D,(f);O ·gcasmFwdFn4395(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),N;B	·_consts+320(SB),S;A(S)(N*1),J;L	J,J;Y	a1;R$16,J;Q	H,H;A$3321,M;A	H,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn13253(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),N;a1:B	·_consts+264(SB),G;B	·_consts+328(SB),M;j	N,M;C(M),M;B	64(D),S;A(N)(G*1),J;g	S,M;w	a5;B	56(D),G;s$4,M;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty9(SB),G;g	N,G;T	a4;B(F),H;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:Q	D,D
A D,r0+16(FP)
c
a3:R$32,80(H);Q	D,D
A D,r0+16(FP)
c
a4:B	N,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a5:O	Tbnd(SB);a6:U	a6

TEXT ·Fn448(SB),$64-12
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a7
B	D,m+0(FP)
B	32(D),H;A	J,F;A(F)(H*1),G;L	G,G;Y	a4;E	4(G),M;A(M)(H*1),N;E-1(N),S;A	S,(H)(M*1);K	N,$1;T	a2;A	G,M;A(M)(H*1),M;L	M,M;Y	a0;A	M,N;A$0,(H)(N*1);a0:
A	J,l0+8(FP)
B	F,48a;A	M,40a;E	8(G),N;A(N)(H*1),N;L	N,N;Y	a1;A	N,N;A$0,(H)(N*1);a1:A	G,J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A	40a,J;B D,(f);A J,8a;O ·gcasmFwdFn447(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;B	32(D),H;B	48a,F
A	l0+8(FP),J
U	a3;a2:R$8,G;A(H)(G*1),M;K	M,J;T	a3;A$0,(H)(G*1);a3:A$0,(H)(F*1);a4:E	4(J),F;A(F)(H*1),J;L	J,J;Y	a7;A	F,44a;B D,(f);A J,8a;O ·gcasmFwdFn416(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a6;a5:
c
a6:B	32(H),D;A	44a,H;A$0,(D)(H*1);a7:
c

TEXT ·Fn4498(SB),$88-20
I
B m+0(FP),D
C l0+8(FP),J
AC	AL,(D);L	J,J;Y	a1;B	32(D),H;A	J,F;W(F)(H*1),F;L	F,F;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A$22570104,F;A$22569872,G;U	a4;a0:A$-1,D;U	a2;a1:A$-1,D;a2:
A D,r0+16(FP)
c
a3:R$8,G;a4:A	F,M;W(H)(M*1),M;L	M,M;Y	a5;A	G,60a;U	a7;a5:E	8(G),F;A(F)(H*1),F;L	F,F;T	a3;A$-1,D;U	a2;a6:B	H,D
A	l0+8(FP),J
B	F,H;A	G,F;A	60a,G;a7:A	F,72a;A	F,M;W(H)(M*1),M;L	M,M;Y	a8;E	1(F),N;A	J,S;U	ad;a8:Q	H,H;a9:A	J,56a;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	D,44a;A	56a,H;A	H,H
B	m+0(FP),D
j	32(D),H;W(H),J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	44a,H;K	D,H;Y	aa
B	m+0(FP),D
A	72a,J;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;A	72a,G;E(G)(D*1),G;E	1(G),G;A	G,M;W(M)(F*1),M;L	M,M;T	a6;B	H,D
A	l0+8(FP),J
A	60a,G;B	F,H;U	a5;aa:A	60a,H;R$4,H
B	m+0(FP),F
B	32(F),F;A(H)(F*1),H;L	H,H;T	ab;A$-1,D;U	a2;ab:B	·_consts+320(SB),J;A(F)(J*1),J;A	H,(F)(J*1);Q	D,D;U	a2;ac:q	N;A	P,J;ad:A	J,P;W(H)(P*1),P;L	P,P;Y	ag;K	M,P;Y	ae;A	J,68a;A	N,52a;A	M,64a;A	P,76a;A	M,J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	D,48a
B	m+0(FP),D
A	76a,J;B D,(f);A J,8a;O ·gcasmFwdFn37838(SB);C 16a,D;A	48a,H;K	D,H;T	af
B	m+0(FP),D
B	32(D),H;A	72a,F;A	68a,J;A	60a,G;A	52a,N
A	l0+8(FP),S
ae:A	N,M;W(H)(M*1),M;E	1(J),P;L	M,M;T	ac;Q	H,H;A	P,J;U	a9;af:
B	m+0(FP),D
A	64a,H;A	68a,J;U	a9;ag:A	M,H;U	a9

TEXT ·Fn4523(SB),$0-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;E(N)(S*1),P;L	S,S;Y	a1;L	G,G;Y	a0;A	M,D;U	a3;a0:A	M,D;U	a2;a1:A	M,D;a2:A	N,(F)(J*1);k	N,P;A	P,(F)(H*1);k	D,M;Ak$2,M;A	M,D
A D,r0+32(FP)
c
a3:A	N,S;j	F,S;AA(S),S;W	R9B,V;A	M,X;R$4,M;q	N;L	S,S;A$-1,S;Aa	S,V;A	V,(F)(X*1);K	N,P;AO	a2;E(D)(G*4),V;K	V,M;Ad	a3;U	a2

TEXT ·Fn4558(SB),$96-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;A	M,N;A(N)(F*1),S;A	H,P;A(P)(F*1),V;A	S,X;k	V,S;K	G,S;Ad	a0;Q	D,D;U	a1;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	N,80a;B	P,72a;E	24(J),N;A	N,68a;A(N)(F*1),J;k	J,X;A	X,64a;E-20(X),F;v$1,F;K	G,F;Au	F,G;A	G,60a;E(G)(X*1),M;E-20(M),M;A$1,H;A$21,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·Fn11479(SB);C 24a,D;A	64a,F;A	60a,N;R	N,F
B	m+0(FP),N
K	40(N),$0;T	a3;B	32(N),H;L	D,D;T	a2;B	72a,F;A(H)(F*1),F
A	l0+8(FP),J
A	J,G;A	F,(H)(G*1);B	80a,F;A(F)(H*1),F;R$4,J;A	F,(H)(J*1);A$-1,D;a1:
A D,r0+24(FP)
c
a2:B	72a,J;A(H)(J*1),G;A	68a,M;k(H)(M*1),G;R	D,G;A	G,(H)(J*1);A	D,(H)(M*1);R	D,F;B	80a,J;A	F,(H)(J*1);Q	D,D
A D,r0+24(FP)
c
a3:Q	D,D
A D,r0+24(FP)
c

TEXT ·Fn490(SB),$72-12
I
B m+0(FP),D
C l0+8(FP),J
A	J,H;j	32(D),H;B$0,(H);B D,(f);O ·gcasmFwdFn18736(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),F
A	l0+8(FP),G
R$12,G;A	D,(F)(G*1);B	H,D;A$164,J;A$9120782,H;A$486,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;T	a0;B	32(F),N;U	a2;a0:A	D,60a;A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn18734(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a5;L	D,D;Y	a1;B	32(H),F;A	60a,D;B	F,N;B	H,F;U	a3;a1:B	H,D;A	60a,J;A$9120782,H;A$489,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn18829(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;B	32(D),N;B	D,F;a2:Q	D,D;a3:
A	l0+8(FP),S
E	16(S),P;A	D,(N)(P*1);L	D,D;T	a4;E	12(S),D;U	a7;a4:A	D,J;Q	H,H;A	H,M;A$50,G;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn17610(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;Y	a6;a5:
c
a6:B	32(F),N
A	l0+8(FP),D
E	16(D),H;A	D,S;A	H,D;a7:E	8(S),H;E	20(S),F;A$0,(N)(F*1);A	D,D;A(N)(D*1),D;A	H,H;A	D,(N)(H*1)
c

TEXT ·Fn4921(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,60a;E-16(M),G;A	G,80(D);B	·_consts+336(SB),N;W(N)(F*1),N;E-1(M),S;A	S,68a;AB	R8B,(F)(S*1);E	16(J),N;E	28(J),S;A(S)(F*1),J;A	G,S;E-1(M),P;A(N)(F*1),N;A	N,64a;A	P,(F)(S*1);B	·_consts+344(SB),N;B	·_consts+352(SB),S;W(N)(F*1),N;AB	R8B,59a;W(S)(F*1),F;AB	DL,58a;A$9136266,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;K	D,$-1;Y	a0;B	32(F),D;A	68a,H;W(D)(H*1),H;A	64a,J;E-7(J),G;A	G,G;W	58a,M;AB	DIB,(D)(G*1);E-8(J),G;A	G,G;W	59a,M;AB	DIB,(D)(G*1);R$-16,J;A	J,J;B	H,(D)(J*1);a0:A	60a,D;A	D,80(F)
c
a1:
c

TEXT ·Fn5099(SB),$64-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,52a;E-16(M),G;A	G,80(D);E	28(J),N;A(N)(F*1),N;L	N,N;T	a3;E	16(J),N;A(N)(F*1),N;E-8(N),S;A	S,S;A(S)(F*1),S;L	S,S;Y	a0;E	8(S),P;A(P)(F*1),P;K	P,$1;w	a2;A	S,J;A(J)(F*1),G;L	G,G;Y	a0;R$36,G;A(G)(F*1),G;L	G,G;T	a1;a0:R$8,H;A$2,(F)(H*1);U	a4;a1:A	G,(F)(J*1);R$8,H;A$3,(F)(H*1);U	a4;a2:R$16,N;A(N)(F*1),N;R$4,N;A(N)(F*1),N;A	G,S;A	N,(F)(S*1);Q	J,J;A$9022407,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;B	F,D;A	52a,M;U	a4;a3:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a5;B	H,D;A	52a,M;a4:A	M,80(D)
c
a5:
c

TEXT ·Fn5130(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;A	80(D),M;E-16(M),G;A	G,80(D);E	8(J),N;W(F)(N*1),N;K	N,$8;T	a2;A	J,N;A(N)(F*1),N;E	16(N),S;A(F)(S*1),S;B	·_consts+360(SB),P;A(P)(F*1),P;K	P,S;Y	a4;E	16(P),V;W(F)(V*1),V;AN$0,V;AO	a1;E	312(S),V;A(V)(F*1),V;L	V,V;Y	a0;E	328(S),X;A(X)(F*1),X;z	V;U	ac;a0:Q	V,V;U	aa;a1:A	S,H;U	a8;a2:Q	H,H;a3:A	M,80(D);A	H,D
A D,r0+16(FP)
c
a4:R$-8,N;A	N,N;A(N)(F*1),N;L	N,N;Y	a6;A	N,H;A(H)(F*1),H;L	H,H;T	a5;Q	H,H;U	a3;a5:A	H,J;A(J)(F*1),H;U	a3;a6:
B	D,m+0(FP)
A	M,52a;E	4(S),N;A(N)(F*1),N;A	G,S;A	N,(F)(S*1);Q	J,J;A$9048228,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a7;B	F,D;A	52a,M;Q	H,H;U	a3;a7:Q	D,D
A D,r0+16(FP)
c
a8:R$8,S;A(F)(S*1),S;K	S,P;AZ	R11B;W	R11B,V;Y	a9;L	S,S;T	a8;a9:A	H,S;aa:L	V,V;T	a4;Q	H,H;U	a3;ab:R$4,X;z	V;ac:A	X,Z;A(F)(Z*1),Z;K	Z,P;AZ	R13B;W	R13B,Z;Y	ad;L	V,V;T	ab;A	S,H;A	Z,V;U	a9;ad:A	S,H;A	Z,V;U	a9

TEXT ·Fn5439(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;A	80(D),G;E-16(G),N;A	N,80(D);E	8(J),S;W(F)(S*1),S;K	S,$8;T	a1;A	J,S;A(S)(F*1),S;E	16(S),P;A(F)(P*1),P;B	·_consts+368(SB),V;A(V)(F*1),V;K	V,P;Y	a3;E	16(V),X;W(F)(X*1),X;AN$0,X;AO	a6;E	312(P),X;A(X)(F*1),X;L	X,X;Y	a0;R$328,P;A(P)(F*1),P;z	X;U	a9;a0:Q	X,X;U	a7;a1:Q	H,H;a2:A	G,80(D);A	H,D
A D,r0+16(FP)
c
a3:R$-8,S;A	S,S;A(S)(F*1),S;E	60(S),P;A(P)(F*1),P;K	P,$23284448;T	a4;E	4(S),J;A(F)(J*1),J;A(J)(F*1),H;U	a2;a4:
B	D,m+0(FP)
A	G,52a;A	P,S;A(S)(F*1),S;A	N,P;A	S,(F)(P*1);Q	J,J;A$2,H;A$8611372,M;A	N,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;B	F,D;A	52a,G;Q	H,H;U	a2;a5:Q	D,D
A D,r0+16(FP)
c
a6:R$8,P;A(F)(P*1),P;K	P,V;AZ	R12B;W	R12B,X;Y	a7;L	P,P;T	a6;a7:L	X,X;T	a3;Q	H,H;U	a2;a8:R$4,P;z	X;a9:A	P,Z;A(F)(Z*1),Z;K	Z,V;AZ	R13B;W	R13B,Z;Y	aa;L	X,X;T	a8;A	Z,X;U	a7;aa:A	Z,X;U	a7

TEXT ·Fn5580(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;E-32(F),G;B	32(D),M;A	G,80(D);L	J,J;Y	a2;B	·_consts+376(SB),N;W(N)(M*1),N;AN$0,N;AH	a2
B	D,m+0(FP)
A	F,48a;A	G,56a;E	8(J),N;A	N,60a;A(M)(N*1),M;L	M,M;T	a0
A	H,l1+12(FP)
B D,(f);O ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),F;A	60a,G;A	D,(F)(G*1);B	H,D
A	l1+12(FP),H
a0:A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn5583(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),F;B	·_consts+384(SB),N;W(N)(F*1),N;K	N,$1;T	a1;A	D,52a;A	56a,G;A	G,N;A	D,(F)(N*1);B	H,D;Q	J,J;A$8,H;A$9204975,M;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),F;A	52a,D
B	m+0(FP),H
a1:A	48a,G;E-16(G),M;A	D,(F)(M*1);E	4(D),M;A(M)(F*1),M;E-8(G),N;R$-16,G;L$64,M;A$262,M;A$6,S;u	S,M;A	M,(F)(N*1);A	60a,M;A(F)(M*1),J;B	H,D;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a3;B	F,D;A	48a,F;a2:A	F,80(D)
c
a3:
c

TEXT ·Fn5689(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B l2+16(FP),M
A	80(D),F;A	F,52a;E-16(F),G;A	J,N;j	32(D),N;A	G,80(D);A(N),N;R$20,N;AN$10,M;AO	a0;A	H,J;A	N,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn36635(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;L	D,D;Y	a5;A$1,D;U	a9;a0:A	G,56a;A	H,J;A	N,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn36649(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a7;B	32(F),N;L	D,D;T	a1;A$7,S;U	a2;a1:E	28(D),S;A(S)(N*1),S;a2:K	S,$1;Y	a6;A	D,60a;L	D,D;T	a3;A$9844351,P;U	a4;a3:E	128(D),S;A(S)(N*1),S;L	S,S;A$9844351,P;u	S,P;a4:A	56a,G;A	G,S;A	P,(N)(S*1);B	F,D;Q	J,J;A$2,H;A$8635152,M;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),D
K	40(D),$0;T	a7;A	60a,J;B D,(f);A J,8a;O ·gcasmFwdFn36628(SB)
B	m+0(FP),H
K	40(H),$0;T	a7;B	H,F;a5:Q	D,D;U	a9;a6:A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn36628(SB)
B	m+0(FP),H
K	40(H),$0;Y	a8;a7:Q	D,D
A D,r0+24(FP)
c
a8:B	H,F;A$1,D;a9:A	52a,H;A	H,80(F)
A D,r0+24(FP)
c

TEXT ·Fn5717(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+400(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+400(SB),V;A(P)(V*1),G;B	F,D;Q	M,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5719(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+408(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+408(SB),V;A(P)(V*1),G;B	F,D;A$1,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5720(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+416(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+416(SB),V;A(P)(V*1),G;B	F,D;A$2,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5721(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+424(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+424(SB),V;A(P)(V*1),G;B	F,D;A$3,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5722(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+432(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+432(SB),V;A(P)(V*1),G;B	F,D;A$4,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5723(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+440(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+440(SB),V;A(P)(V*1),G;B	F,D;A$5,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5724(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+448(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+448(SB),V;A(P)(V*1),G;B	F,D;A$6,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5725(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+456(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+456(SB),V;A(P)(V*1),G;B	F,D;A$7,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5726(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+464(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+464(SB),V;A(P)(V*1),G;B	F,D;A$8,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5727(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+472(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+472(SB),V;A(P)(V*1),G;B	F,D;A$9,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5728(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+480(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+480(SB),V;A(P)(V*1),G;B	F,D;A$10,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5729(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+488(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+488(SB),V;A(P)(V*1),G;B	F,D;A$11,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5730(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+496(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+496(SB),V;A(P)(V*1),G;B	F,D;A$15,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5731(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+504(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+504(SB),V;A(P)(V*1),G;B	F,D;A$13,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5734(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+512(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+512(SB),V;A(P)(V*1),G;B	F,D;A$16,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5735(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),M;A	96(D),G;A	M,N;k	G,N;K	N,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	M,68a;B	32(D),G;E-16(M),N;A	N,80(D);B	·_consts+392(SB),S;W(G)(S*1),S;L	S,S;T	a1;B	·_consts+520(SB),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a7;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty10(SB),G;g	S,G;T	a6;B(F),G;n$-32;O	G;n$32
B	m+0(FP),G
K	40(G),$0;Y	a5;U	a3;a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
E	28(J),F;A(F)(G*1),J;E-12(M),F;E-8(M),S;A	S,(G)(F*1);A	N,F;E-4(M),S;A	S,(G)(F*1);A$8696614,H;A	N,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a3;K	D,$-1;T	a2;B	F,G;U	a5;a2:B	32(F),P;A	68a,V;E-4(V),X;A(X)(P*1),J;R$-8,V;A(V)(P*1),H;B	·_consts+520(SB),V;A(P)(V*1),G;B	F,D;A$17,M
A	l0+8(FP),N
A	l1+12(FP),S
B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn5718(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:
c
a4:B	F,G;a5:A	68a,D;A	D,80(G)
c
a6:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn5827(SB),$56-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	80(D),F;A	F,36a;E-16(F),G;A	G,80(D);E	16(J),M;A(M)(H*1),N;L	N,N;Y	a2;E	4(N),S;A(S)(H*1),S;AN$6,S;AH	a1;A	N,P;A(P)(H*1),V;E-1(V),X;A	X,(H)(P*1);K	V,$1;T	a1
A	J,l0+8(FP)
A	G,40a;A	M,44a;AN$7,S;AO	a0;A	N,J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;A	36a,F
A	l0+8(FP),J
A	40a,G;A	44a,M;U	a1;a0:A	N,J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),H;A	36a,F
A	l0+8(FP),J
A	40a,G;A	44a,M;a1:A$0,(H)(M*1);a2:E	8(J),M;W(H)(M*1),N;L	N,N;Y	a5;A(M)(H*1),N;A$0,(H)(M*1);R$-8,F;A	N,(H)(F*1);A	J,F;B(H)(F*1),F;A	G,M;B	F,(H)(M*1);A	G,J;B D,(f);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),H
K	40(H),$0;Y	a4;a3:
c
a4:B	H,D;A	36a,F;a5:A	F,80(D)
c

TEXT ·Fn5887(SB),$96-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;E	269(J),F;W(F)(H*1),G;AN$0,G;AO	a0;B	·_consts+528(SB),G;E	264(J),M;A(M)(H*1),M;E(M)(M*2),M;y$2,M;R(H)(G*1),M;U	a1;a0:E	220(J),M;a1:A	M,G;A(G)(H*1),G;L	G,G;T	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,76a;A	J,F;B	F,80a;A(F)(H*1),J;R$20,J;B D,(f);A J,8a;O ·gcasmFwdFn10881(SB);C 16a,D
B	m+0(FP),H
K	40(H),$0;T	a3;L	D,D;Y	a2;Q	G,G;U	a5;a2:B	32(H),F;B	80a,S;A(S)(F*1),J;R$20,J;B	H,D;A$9137603,H;A$18,M;Q	G,G;A	G,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11241(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:B	32(F),H;A	76a,F;W(F)(H*1),F;AN$0,F;AO	a6;B	·_consts+528(SB),F
A	l0+8(FP),J
R$264,J;A(J)(H*1),J;E(J)(J*2),J;y$2,J;R(H)(F*1),J;A	J,F;A	D,(H)(F*1);A	D,G;a5:A	G,D
A D,r0+16(FP)
c
a6:
A	l0+8(FP),F
R$220,F;A	D,(H)(F*1)
A D,r0+16(FP)
c

TEXT ·Fn5956(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),F;A	F,40a;E-16(F),G;A	G,48a;A	G,80(D);A$8,M;U	a1;a0:E	4(F),M
A	l0+8(FP),J
a1:A	M,44a;R	M,J;A$4,H;B D,(f);A J,8a;A H,12a;O ·Fn5988(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;B	32(F),G;A	48a,H;A	H,M;B	M,56a;A	D,(G)(M*1);E	4(D),M;A(G)(M*1),M;A	40a,N;R$-8,N;A	N,52a;L$64,M;A$262,M;A$6,S;u	S,M;A	M,(G)(N*1);B	F,D
A	l1+12(FP),J
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2;A	44a,F;K	F,$2500;T	a0;B	32(D),F;A	52a,G;A$4,(F)(G*1)
A	l0+8(FP),G
A	G,G;A(G)(F*1),G;B	56a,M;B	G,(F)(M*1)
A	l1+12(FP),J
A	48a,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),F;A	52a,G;A$4,(F)(G*1)
A	l0+8(FP),G
R$4,G;A(G)(F*1),G;B	56a,M;B	G,(F)(M*1)
A	l1+12(FP),J
A	48a,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a2;A	40a,H;A	H,80(F);A$1,D
A D,r0+16(FP)
c
a2:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn5964(SB),$16-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,4a;E-16(G),M;A	M,80(D);A	H,N;B(F)(N*1),S;E	8(H),P;B(F)(P*1),V;B	S,X;AU$32,S;A$4294967295,Z;ANDQ	X,Z;A$2681009733,d;AP	Z,d;B	d,H;AU$32,d;A$2681009733,D;AP	S,D;j	d,D;Ay$1132846948,Z,Z;A$4294967295,d;ANDQ	D,d;j	d,Z;E-8(G),d;B$2549297995355413924,G;AP	X,G;B$4865540595714422341,X;AP	V,X;j	X,G;Ay$1132846948,S,S;j	S,G;AU$32,D;j	G,D;B	Z,G;AU$32,Z;j	Z,D;B	D,(F)(d*1);A	M,D;A$4294967295,M;ANDQ	H,M;s$32,G;ORQ	G,M;B	M,(F)(D*1);E	8(J),G;B$8,(F)(G*1);B(F)(D*1),D;B$1442695040888963407,G;j	D,G;B	G,(F)(N*1);A	J,J;g	D,G;Av	AL;W	AL,D;j(F)(d*1),D;B$6364136223846793005,M;AJ(M)(D*1),H;B	H,(F)(P*1);XORQ	H,G;AU$58,H;RORQ	H,G;B	G,(F)(J*1);A	4a,D
B	m+0(FP),F
A	D,80(F)
c

TEXT ·Fn5966(SB),$72-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,40a;E-32(G),M;A	M,80(D);E	8(J),M;B(M)(F*1),M;E-8(G),N;A	N,60a;B	M,(F)(N*1);E-8(G),J;A	J,56a;A$8,H;B D,(f);A J,8a;A H,12a;O ·Fn5988(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),G;A	40a,H;E-24(H),M;A	M,52a;A	D,(G)(M*1);E	4(D),M;A(M)(G*1),M;E-16(H),N;A	N,48a;R$-24,H;A	H,44a;L$64,M;A$262,M;A$6,S;u	S,M;A	M,(G)(N*1);B	F,D
A	l1+12(FP),J
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),D
K	40(D),$0;T	a0;B	32(D),F
A	l0+8(FP),G
A	G,G;B(G)(F*1),G;A	60a,M;B	G,(F)(M*1);A	56a,J;A$8,H;B D,(f);A J,8a;A H,12a;O ·Fn5988(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a0;B	32(F),G;A	52a,M;A	D,(G)(M*1);E	4(D),M;A(M)(G*1),M;L$64,M;A$262,M;A$6,N;u	N,M;A	48a,N;A	M,(G)(N*1);B	F,D
A	l1+12(FP),J
A	44a,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;Y	a1;a0:Q	D,D
A D,r0+16(FP)
c
a1:A	40a,H;A	H,80(F);A$1,D
A D,r0+16(FP)
c

TEXT ·Fn5985(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a7;a0:B	32(D),G;E-32(N),M;A	M,80(D);E	16(J),M;A(M)(G*1),M;E	292(M),N;j	N,G;C(G),G;B	64(D),N;g	N,G;w	a6;B	56(D),N;s$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty9(SB),G;g	S,G;T	a5
B	D,m+0(FP)
A	J,l0+8(FP)
B(F),H;A	M,J;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;T	a3;A	D,52a;B	32(H),F
A	l0+8(FP),G
E-8(G),N;A	N,N;A(N)(F*1),N;E-8(D),S;A	S,S;A	N,(F)(S*1);E-4(G),S;A	S,S;A(S)(F*1),S;L	S,S;Y	a2;E-4(D),P;A	P,P;A	N,N;A(N)(F*1),M;A(P)(F*1),J;L	M,M;Y	a1;B	F,64a;B	P,56a;A	J,48a;B	H,D;A	S,H;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	52a,D
B	m+0(FP),H
B	64a,F;A	48a,J
A	l0+8(FP),G
B	56a,P;a1:A	J,(F)(P*1);a2:A	D,J;B	H,D;A	G,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13604(SB)
B	m+0(FP),F
K	40(F),$0;Y	a4;a3:Q	D,D
A D,r0+16(FP)
c
a4:R$32,80(F);A	52a,D
A D,r0+16(FP)
c
a5:B	S,D;B	G,J;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:AK	D,D;U	a7

TEXT ·Fn5988(SB),$64-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);A	H,J;A$2,H;A$24,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11465(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;B	32(F),H;E	16(D),F
A	l1+12(FP),J
E(J)(J*1),G;A	G,(H)(F*1);E	8(D),F;B$0,(H)(F*1);A	D,F;B$94489280513,G;B	G,(H)(F*1);L	J,J;Y	a0
A	l0+8(FP),F
Q	G,G;U	a4;a0:Q	F,F;U	a2;a1:Q	D,D
A D,r0+16(FP)
c
a2:E(F)(D*1),F;E	20(F),F;A	F,F;AB$0,(H)(F*1)
A D,r0+16(FP)
c
a3:z	J;q	F;a4:A	F,M;W(H)(M*1),M;A	M,N;r$15,M;B	·_consts+536(SB),S;R	S,M;W(M)(H*1),M;E(D)(G*1),S;E	21(S),S;A	S,S;AB	DIB,(H)(S*1);v$4,N;B	·_consts+536(SB),M;R	N,M;W(M)(H*1),M;E(D)(G*1),N;E	20(N),N;A	N,N;AB	DIB,(H)(N*1);R$2,G;K	J,$1;T	a3;A	G,F;U	a2

TEXT ·Fn6012(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
A	N,60a;B	32(D),G;E-16(N),M;A	M,80(D);E	28(J),S;A(S)(G*1),S;L	S,S;T	a3;E	16(J),S;A(S)(G*1),S;E-12(S),P;A	P,P;R$-16,S;A	S,S;A(S)(G*1),S;R$4,S;j	G,S;C(S),S;B	64(D),V;A(P)(G*1),G;g	V,S;w	a7;B	56(D),P;s$4,S;B(P)(S*1),V;B	8(P)(S*1),F;B	Ty10(SB),J;g	V,J;T	a6
A	H,l1+12(FP)
A	M,56a;B(F),N;A	M,J;A	G,H;n$-32;O	N;n$32
B	m+0(FP),D
K	40(D),$0;T	a5;B	32(D),F;B	·_consts+544(SB),G;A(G)(F*1),G;L	G,G;Y	a1;A	60a,G;U	a4;a1:A	60a,G;E-8(G),N;A(N)(F*1),N;K	N,$9;AO	a2
A	l1+12(FP),H
E	8(H),J;A$4,(F)(J*1);A	56a,J;A	J,J;B(F)(J*1),J;A	H,H;AU$1,J;B	J,(F)(H*1);U	a4;a2:B	·_consts+552(SB),G;A(G)(F*1),J;A$8482053,H;Q	M,M;B D,(f);A J,8a;A H,12a;B M,16a;O ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	F,D;A	60a,G;U	a4;a3:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a5;B	H,D;A	60a,G;a4:A	G,80(D)
c
a5:
c
a6:B	V,D;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn6354(SB),$88-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(D),F;A	80(D),M;A	M,72a;E-48(M),G;A	G,76a;A	G,80(D);E	28(J),G;A(G)(F*1),J;E-24(M),G;E-12(M),N;A	N,(F)(G*1);E-28(M),G;E-8(M),N;A	N,(F)(G*1);E-32(M),G;E-4(M),N;A	N,(F)(G*1);R$-32,M;A$8391577,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;K	D,$-1;T	a0;A$-1,D;U	a3;a0:B	32(F),P;A	72a,V;E-4(V),X;A(X)(P*1),X;A	76a,S;A	S,Z;A	X,(P)(Z*1);E-8(V),X;A(X)(P*1),X;E-44(V),Z;A	X,(P)(Z*1);E-12(V),X;A(X)(P*1),X;R$-40,V;A	X,(P)(V*1);B	F,D
A	l1+12(FP),J
A	l5+28(FP),H
A	l3+20(FP),M
A	l2+16(FP),G
A$8437987,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn6514(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:Q	D,D
A D,r0+32(FP)
c
a2:B	32(F),H
A	l4+24(FP),J
A	J,J;A	D,(H)(J*1);Q	D,D;a3:A	72a,H;A	H,80(F)
A D,r0+32(FP)
c

TEXT ·Fn6363(SB),$88-36
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(D),F;A	80(D),M;A	M,72a;E-48(M),G;A	G,76a;A	G,80(D);E	28(J),G;A(G)(F*1),J;E-24(M),G;E-16(M),N;A	N,(F)(G*1);E-28(M),G;E-8(M),N;A	N,(F)(G*1);E-32(M),G;E-4(M),N;A	N,(F)(G*1);R$-32,M;A$8997911,H;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;K	D,$-1;T	a0;A$-1,D;U	a3;a0:B	32(F),P;A	72a,V;E-4(V),X;A(X)(P*1),X;A	76a,S;A	S,Z;A	X,(P)(Z*1);E-8(V),X;A(X)(P*1),X;E-44(V),Z;A	X,(P)(Z*1);E-16(V),X;AF(P)(X*1),X0;R$-40,V;AF	X0,(P)(V*1);B	F,D
A	l1+12(FP),J
A	l5+28(FP),H
A	l3+20(FP),M
A	l2+16(FP),G
A$8866463,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;O ·gcasmFwdFn6514(SB);C 32a,D
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:Q	D,D
A D,r0+32(FP)
c
a2:B	32(F),H
A	l4+24(FP),J
A	J,J;A	D,(H)(J*1);Q	D,D;a3:A	72a,H;A	H,80(F)
A D,r0+32(FP)
c

TEXT ·Fn6525(SB),$96-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
C l4+24(FP),N
B	32(D),F;R$136,G;A(G)(F*1),S;A	S,60a;L	S,S;Y	a2
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
A	G,76a;E	16(S),G;A(G)(F*1),F;A	F,72a;E(F)(M*1),J;E	1(J),J;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11470(SB);C 16a,D;A	72a,F
A	l2+16(FP),M
R	M,F
B	m+0(FP),G
K	40(G),$0;T	a4;A	F,56a;A	D,64a;B	32(G),N;B	N,80a;A	76a,S;A(S)(N*1),H;E	16(H),S;A(S)(N*1),S;L	S,S;Y	a0;A	S,52a;R$20,H;A	D,J;A	S,M;B	G,D;B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB);A	64a,D;A	56a,F
B	m+0(FP),G
A	l2+16(FP),M
B	80a,N;A	52a,S;a0:L	M,M;T	a1;B	G,D
A	l0+8(FP),J
A	l4+24(FP),N
A	60a,S;B	80a,F;A	56a,M;A	64a,H;U	a2;a1:E(D)(S*1),J;B	G,D
A	l1+12(FP),H
B D,(f);A J,8a;A H,12a;A M,16a;O Hp10(SB)
B	m+0(FP),D
A	l0+8(FP),J
A	l4+24(FP),N
A	60a,S;B	80a,F;A	56a,M;A	64a,H;a2:L	N,N;Y	a5;L	M,M;AS	a3;Q	G,G;U	a8;a3:Q	G,G;U	a7;a4:
c
a5:A	H,68a;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn6484(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;A	60a,H;L	H,H;Y	a6;A	68a,J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;T	a4;a6:
c
a7:E(G)(H*1),P;A	P,P;W(F)(P*1),P;K	P,$123;Y	a8;q	G;K	M,G;T	a7;L	M,M;U	a9;a8:K	G,M;T	ac;L	M,M;a9:AW	ab;K	M,$1;Y	aa;A	M,G;r$2147483646,G;A	H,P;Q	V,V;U	az;aa:A	H,G;Q	P,P;U	ax;ab:Q	G,G;U	ao;ac:E	1(G),P;K	M,P;AS	ad;L	M,M;U	al;ad:Q	P,P;U	af;ae:A	V,G;af:E(G)(H*1),V;E(V)(P*1),X;E	1(X),X;A	X,X;W(F)(X*1),X;K	X,$125;Y	ag;q	P;A	G,V;At	G;R	M,G;K	P,G;T	ae;L	M,M;U	al;ag:At	G;R	M,G;K	P,G;T	ah;L	M,M;U	al;ah:L	P,P;Y	ak;L	P,P;AW	aj;K	P,$1;Y	ai;A	P,G;r$2147483646,P;Q	X,X;U	av;ai:Q	G,G;U	at;aj:Q	G,G;U	ao;ak:L	M,M;al:AW	an;K	M,$1;Y	am;A	M,G;r$2147483646,G;A	H,P;Q	V,V;U	ar;am:A	H,G;Q	P,P;U	ap;an:Q	G,G;ao:r$16383,G;A	N,N;AI	G,(F)(N*1);U	a5;ap:A	H,V;W(F)(V*1),V;A	P,X;r$65280,P;v$8,P;Q	P,V;B	·_consts+560(SB),P;E(P)(V*2),P;A	P,P;l(F)(P*1),P;y$8,X;Q	P,X;A	G,H;A	X,G;U	ao;aq:R$-2,G;A	V,H;A	X,V;ar:E	1(H),X;A	X,X;W(F)(X*1),X;A	H,Z;W(F)(Z*1),Z;A	V,d;r$65280,V;v$8,V;Q	Z,V;B	·_consts+560(SB),Z;E(Z)(V*2),V;A	V,V;l(F)(V*1),V;y$8,d;Q	V,d;r$65280,d;v$8,d;Q	d,X;E(Z)(X*2),X;A	X,X;l(F)(X*1),X;y$8,V;Q	V,X;E	2(H),V;K	G,$2;T	aq;AN$0,M;AH	as;A	P,H;A	X,G;U	ao;as:A	P,G;A	X,P;A	V,H;U	ap;at:E	1(V),P;W(F)(P*1),P;A	G,V;r$65280,V;v$8,V;Q	V,P;B	·_consts+560(SB),V;E(V)(P*2),P;A	P,P;l(F)(P*1),P;y$8,G;Q	P,G;U	ao;au:R$-2,P;A	S,X;A	60a,S;av:E	1(V),Z;A	Z,Z;W(F)(Z*1),Z;A	X,d;r$65280,X;v$8,X;Q	X,Z;B	·_consts+560(SB),X;E(X)(Z*2),Z;A	Z,Z;l(F)(Z*1),Z;R$2,V;A	V,S;W(F)(S*1),S;y$8,d;Q	Z,d;r$65280,d;v$8,d;Q	d,S;E(X)(S*2),S;A	S,S;l(F)(S*1),S;y$8,Z;Q	Z,S;K	P,$2;T	au;AN$0,G;AH	aw;A	S,G;A	60a,S;U	ao;aw:A	S,G;A	60a,S;U	at;ax:A	H,V;W(F)(V*1),V;A	P,X;r$65280,P;v$8,P;Q	P,V;B	·_consts+560(SB),P;E(P)(V*2),P;A	P,P;l(F)(P*1),P;y$8,X;Q	P,X;A	G,H;A	X,G;U	ao;ay:R$-2,G;A	X,H;az:E	1(H),X;A	X,X;W(F)(X*1),X;A	H,Z;W(F)(Z*1),Z;A	V,d;r$65280,V;v$8,V;Q	V,Z;B	·_consts+560(SB),V;E(V)(Z*2),Z;A	Z,Z;l(F)(Z*1),Z;y$8,d;Q	Z,d;r$65280,d;v$8,d;Q	d,X;E(V)(X*2),V;A	V,V;l(F)(V*1),V;y$8,Z;Q	Z,V;E	2(H),X;K	G,$2;T	ay;AN$0,M;AH	b0;A	P,H;A	V,G;U	ao;b0:A	P,G;A	V,P;A	X,H;U	ax

TEXT ·Fn6549(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
A	80(D),F;A	96(D),N;A	F,S;k	N,F;K	F,$65536;AD	a0;O Hp0(SB);U	ab;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,l2+16(FP)
A	G,l3+20(FP)
A	S,60a;E-16(S),F;A	F,80(D);E-4(S),F;A	H,J;A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn6501(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a6;B	32(F),G;L	D,D;T	a1;Q	N,N;U	a4;a1:A	D,H;W(G)(H*1),H;A	H,56a;A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a6;B	32(D),G;A	56a,M;K	M,$43;AZ	R8B;W	R8B,N
A	l3+20(FP),S
L	S,S;T	a2;B	D,F;U	a4;a2:K	M,$43;Y	a3;B	D,F;U	a4;a3:B	64(D),G;C	S,M;g	G,M;w	aa;B	56(D),G;s$4,M;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty3(SB),J;g	N,J;T	a9;B(F),H
A	l1+12(FP),J
n$-24;O	H;n$24
B	m+0(FP),D
K	40(D),$0;T	a6;B	32(D),G;B	D,F;A$1,N;a4:
A	l1+12(FP),M
R$148,M;l(G)(M*1),M;L	M,M;T	a5
A	l0+8(FP),H
R$8,H;L	N,N;A$2,J;A$3,M;u	M,J;A	J,(G)(H*1);U	a8;a5:A	N,52a;B	F,D
A	l2+16(FP),J
A	N,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11567(SB)
B	m+0(FP),F
K	40(F),$0;Y	a7;a6:Q	D,D
A D,r0+24(FP)
c
a7:A	52a,N;a8:A	60a,H;A	H,80(F);E-1(N),D
A D,r0+24(FP)
c
a9:B	N,D;B	Ty1(SB),H;O	Tsig(SB);aa:O	Tbnd(SB);ab:U	ab

TEXT ·Fn6994(SB),$56-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
AC	AL,(D);K	G,$-559038242;T	a3;B	32(D),F;A	M,G;A(F)(G*1),G;R$148,G;B	·_consts+568(SB),N;R	M,N;A(F)(N*1),N;l(F)(G*1),G;K	N,$58;Y	a1;l	G,G;K	G,$1;T	a0;E	81960(M),J;Q	H,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11567(SB)
B	m+0(FP),F
K	40(F),$0;T	a4
c
a0:E	8(H),D;A$2,(F)(D*1)
c
a1:l	G,G;K	G,$1;T	a2;B	·_consts+576(SB),G;R	M,G;B(F)(G*1),H;E	81960(M),J;B D,(f);A J,8a;B H,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),F
K	40(F),$0;T	a4
c
a2:B	·_consts+576(SB),D;R	M,D;B(F)(D*1),D;E	8(H),J;A$4,(F)(J*1);A	H,H;B	D,(F)(H*1)
c
a3:A	M,J;A	J,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn6976(SB)
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:
c
a5:
c

TEXT ·Fn7023(SB),$64-24
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
C l3+20(FP),G
B	32(D),F;B	·_consts+568(SB),N;R	M,N;A(F)(N*1),N;K	N,$58;T	a3;A	G,N;A(N)(F*1),S;B(F)(S*1),P;B	·_consts+576(SB),V;R	M,V;j(F)(V*1),P;B	P,(F)(S*1);E	8(G),S;l(S)(F*1),S;L	S,S;Y	a2;A	M,S;A(S)(F*1),S;R$148,S;l(S)(F*1),S;K	S,$1;Y	a0;A(N)(F*1),M;B(F)(M*1),M;E	8(H),S;A$4,(F)(S*1);A	H,H;B	M,(F)(H*1);U	a1;a0:B	N,48a;A(N)(F*1),G;B(F)(G*1),H;E	81960(M),J;B D,(f);A J,8a;B H,16a;O ·gcasmFwdFn11565(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F;B	48a,N;a1:A(F)(N*1),J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a4
A	l3+20(FP),G
a2:A	G,J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;T	a4
c
a3:Q	J,J;A$2,H;A$9008149,M;A	J,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn10898(SB)
B	m+0(FP),D
K	40(D),$0;T	a4
A	l3+20(FP),J
B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:
c
a5:
c

TEXT ·Fn7063(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),S;A(S)(F*1),S;L	S,S;T	a4;E	16(J),S;A(S)(F*1),S;E-16(S),P;A	P,P;A(P)(F*1),P;L	P,P;T	a1;B	·_consts+544(SB),G;A(G)(F*1),G;L	G,G;Y	a0;R$16,G;A(G)(F*1),G;B	·_consts+584(SB),N;A(N)(F*1),F;K	F,G;Y	a2;a0:Q	J,J;A$8521472,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a5
c
a1:E-24(S),V;A	V,V;W(F)(V*1),V;L	V,V;T	a3;A	H,J;A	P,H;Q	M,M;A	M,G;A	G,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11813(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;a2:
c
a3:E-32(S),D;A	D,D;A(D)(F*1),D;A	D,J;q(F)(J*1);E	8(H),J;A$776,(F)(J*1);A	H,H;A	D,(F)(H*1)
c
a4:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a6;a5:
c
a6:
c

TEXT ·Fn7071(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a5;E	16(J),G;A(G)(F*1),G;R$-16,G;A	G,G;A(F)(G*1),G;L	G,G;T	a1;B	·_consts+544(SB),G;A(G)(F*1),G;L	G,G;Y	a0;R$16,G;A(G)(F*1),G;B	·_consts+584(SB),N;A(N)(F*1),F;K	F,G;Y	a4;a0:Q	J,J;A$8521472,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a6
c
a1:E	40(G),D;A(D)(F*1),D;L	D,D;Y	a3;A	H,J;A	D,(F)(J*1);E	4(D),J;W(F)(J*1),J;AN$6,J;AH	a2;A	D,D;q(F)(D*1);E	8(H),D;A$262,(F)(D*1)
c
a2:E	8(H),D;A$6,(F)(D*1)
c
a3:E	8(H),D;A$2,(F)(D*1);a4:
c
a5:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a7;a6:
c
a7:
c

TEXT ·Fn7145(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a6;E	16(J),G;A(G)(F*1),G;E-16(G),N;A	N,N;A(N)(F*1),N;L	N,N;T	a1;B	·_consts+544(SB),G;A(G)(F*1),G;L	G,G;Y	a0;R$16,G;A(G)(F*1),G;B	·_consts+584(SB),N;A(N)(F*1),F;K	F,G;Y	a5;a0:Q	J,J;A$8521472,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a7
c
a1:E	6(N),D;W(F)(D*1),D;AN$5,D;AH	a2;A$2,D;U	a4;a2:E-12(G),D;A	D,D;A(D)(F*1),D;R$228,D;A(D)(F*1),D;L	D,D;T	a3;A$2,D;U	a4;a3:R$12,D;A(F)(D*1),D;E	12(N),J;A(F)(J*1),J;K	J,D;A$2,D;A$3,J;Ah	J,D;a4:R$8,H;A	D,(F)(H*1);a5:
c
a6:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a8;a7:
c
a8:
c

TEXT ·Fn7155(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(F)(G*1),G;L	G,G;T	a5;E	16(J),G;A(G)(F*1),G;E	40(G),N;W(N)(F*1),S;L	S,S;Y	a4;A(N)(F*1),D;E	32(G),J;L$65280,D;T	a0;A	J,D;U	a3;a0:W	AL,D;K	D,$10;T	a1;A	J,D;A(F)(D*1),D;E	17(D),J;W(J)(F*1),J;R$8,D;L	J,J;Y	a3;U	a2;a1:A	J,D;a2:A	D,G;A(F)(G*1),G;q(F)(G*1);a3:A	D,J;B(F)(J*1),J;R$8,D;A(D)(F*1),D;E	8(H),G;A	D,(F)(G*1);A	H,D;B	J,(F)(D*1)
c
a4:Q	J,J;A$8726406,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a6
c
a5:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a7;a6:
c
a7:
c

TEXT ·Fn7156(SB),$64-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,52a;E-16(G),N;A	N,80(D);E	28(J),N;A(F)(N*1),N;L	N,N;T	a3;E	16(J),N;A(N)(F*1),N;R$-16,N;A	N,N;A(N)(F*1),N;L	N,N;T	a1;B	·_consts+544(SB),N;A(N)(F*1),N;L	N,N;Y	a0;R$16,N;A(N)(F*1),N;B	·_consts+584(SB),S;A(S)(F*1),F;K	F,N;Y	a4;a0:Q	J,J;A$8521472,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;B	F,D;A	52a,G;U	a4;a1:E	32(N),S;A(S)(F*1),S;L$33554431,S;T	a2;R$8,H;A$1,(F)(H*1);U	a4;a2:R$28,N;B(F)(N*1),N;E-8(G),S;B	N,(F)(S*1);E-8(G),J;A$1,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn7101(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;B	F,D;A	52a,G;U	a4;a3:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a5;B	H,D;A	52a,G;a4:A	G,80(D)
c
a5:
c

TEXT ·Fn7165(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a5;E	16(J),G;A(G)(F*1),G;R$-16,G;A	G,G;A(F)(G*1),G;L	G,G;T	a1;B	·_consts+544(SB),G;A(G)(F*1),G;L	G,G;Y	a0;R$16,G;A(G)(F*1),G;B	·_consts+584(SB),N;A(N)(F*1),F;K	F,G;Y	a4;a0:Q	J,J;A$8521472,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a6
c
a1:E	16(G),D;A(D)(F*1),D;L	D,D;Y	a3;A	H,J;A	D,(F)(J*1);E	4(D),J;W(F)(J*1),J;AN$6,J;AH	a2;A	D,D;q(F)(D*1);E	8(H),D;A$262,(F)(D*1)
c
a2:E	8(H),D;A$6,(F)(D*1)
c
a3:E	8(H),D;A$2,(F)(D*1);a4:
c
a5:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a7;a6:
c
a7:
c

TEXT ·Fn7184(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a5;E	16(J),G;A(G)(F*1),G;R$-16,G;A	G,G;A(F)(G*1),G;L	G,G;T	a1;B	·_consts+544(SB),G;A(G)(F*1),G;L	G,G;Y	a0;R$16,G;A(G)(F*1),G;B	·_consts+584(SB),N;A(N)(F*1),F;K	F,G;Y	a4;a0:Q	J,J;A$8521472,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a6
c
a1:E	356(G),D;A(D)(F*1),D;L	D,D;Y	a3;A	H,J;A	D,(F)(J*1);E	4(D),J;W(F)(J*1),J;AN$6,J;AH	a2;A	D,D;q(F)(D*1);E	8(H),D;A$262,(F)(D*1)
c
a2:E	8(H),D;A$6,(F)(D*1)
c
a3:E	8(H),D;A$2,(F)(D*1);a4:
c
a5:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a7;a6:
c
a7:
c

TEXT ·Fn7194(SB),$96-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,56a;E-16(M),G;A	G,80(D);E	28(J),N;A(N)(F*1),J;A	G,N;E-4(M),S;A	S,(F)(N*1);A$9223099,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;K	D,$-1;Y	a5;B	32(F),G
A	l0+8(FP),N
R$16,N;A(N)(G*1),N;R$-16,N;A	N,N;A(N)(G*1),N;L	N,N;Y	a2;A	56a,S;E-4(S),P;A(P)(G*1),H;A	H,72a;E	8(H),P;B(P)(G*1),V;AV	V,V;T	a0;A	N,60a;A	P,76a;B	F,D;A	H,J;B D,(f);A J,8a;O ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),G;A	76a,H;B(H)(G*1),V;A	72a,H;B	D,F;A	60a,N;A	56a,S;a0:E	176(N),P;A(P)(G*1),P;R$172,N;A(N)(G*1),N;AY	V,N;E(P)(N*4),N;A	N,N;A(N)(G*1),N;K	N,$-1;Y	a1;E(P)(N*1),X;E	24(X),X;A	X,X;A(X)(G*1),X;R	P,N;K	X,H;Y	a7;A	P,64a;B	V,80a;U	a8;a1:Q	D,D;U	a6;a2:B	·_consts+544(SB),N;A(N)(G*1),N;L	N,N;Y	a3;R$16,N;A(N)(G*1),N;B	·_consts+584(SB),S;A(S)(G*1),G;K	G,N;Y	a5;a3:B	F,D;Q	J,J;A$8521472,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:
c
a5:A	56a,D;A	D,80(F)
c
a6:
A	l1+12(FP),H
R$8,H;L	D,D;A$2,D;A$3,J;u	J,D;A	D,(G)(H*1);U	a5;a7:A	N,D;U	a6;a8:E	16(N),Z;B(G)(Z*1),Z;g	Z,V;T	a9;L	X,X;Y	a9;E	16(X),Z;A(G)(Z*1),M;E	16(H),Z;A(G)(Z*1),Z;K	Z,M;T	a9;A	N,68a;E	20(X),J;R$20,H;B	F,D;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),G;L	D,D;Y	ab;A	72a,H;A	68a,N;A	56a,S;A	64a,P;B	80a,V;a9:R$12,N;A(N)(G*1),N;K	N,$-1;Y	aa;E(N)(P*1),X;E	24(X),X;A	X,X;A(G)(X*1),X;R	P,N;K	X,H;T	a8;U	a7;aa:Q	D,D;U	a6;ab:A	56a,S;A	68a,N;U	a7

TEXT ·Fn731(SB),$56-12
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),H;A	J,F;A(F)(H*1),F;L	F,F;Y	a0
B	D,m+0(FP)
A	F,44a;E	4(F),G;A(G)(H*1),J;L	J,J;Y	a1;E	16(F),G;A(G)(H*1),G;K	G,$-1;Y	a3;A	J,40a;q	G;A	J,M;U	a5;a0:
c
a1:A	F,F;A(H)(F*1),J;B D,(f);A J,8a;O ·gcasmFwdFn641(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;A	44a,J;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB);U	a0;a2:
c
a3:B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;A	44a,F;U	a1;a4:z	G;R$4,J;a5:A	J,N;A(N)(H*1),N;L	N,N;Y	a6;E	4(N),S;W(H)(S*1),S;AN$6,S;AH	a6;A	N,S;A(S)(H*1),P;E-1(P),V;A	V,(H)(S*1);K	P,$1;T	a6;A	J,36a;A	G,32a;A	N,J;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),H;A	44a,F;A	36a,J;A	32a,G;A	40a,M;a6:K	G,$1;T	a4;A	M,J;U	a3

TEXT ·Fn7330(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a3;E	16(J),G;A(G)(F*1),G;R$-16,G;A	G,G;A(G)(F*1),G;L	G,G;T	a1;B	·_consts+544(SB),G;A(G)(F*1),G;L	G,G;Y	a0;R$16,G;A(G)(F*1),G;B	·_consts+584(SB),N;A(N)(F*1),F;K	F,G;Y	a2;a0:Q	J,J;A$8521472,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a4
c
a1:A	G,D;A(F)(D*1),D;E	4(G),J;A(J)(F*1),J;R$8,G;A(F)(G*1),G;E	8(H),M;A	G,(F)(M*1);E	4(H),M;A	J,(F)(M*1);A	H,H;A	D,(F)(H*1);L$65280,G;Y	a2;A	D,D;q(F)(D*1);a2:
c
a3:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:
c
a5:
c

TEXT ·Fn7331(SB),$56-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a5;E	16(J),G;A(G)(F*1),G;R$-16,G;A	G,G;A(F)(G*1),G;L	G,G;T	a1;B	·_consts+544(SB),G;A(G)(F*1),G;L	G,G;Y	a0;R$16,G;A(G)(F*1),G;B	·_consts+584(SB),N;A(N)(F*1),F;K	F,G;Y	a4;a0:Q	J,J;A$8521472,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a6
c
a1:E	20(G),D;A(D)(F*1),D;L	D,D;Y	a3;A	H,J;A	D,(F)(J*1);E	4(D),J;W(F)(J*1),J;AN$6,J;AH	a2;A	D,D;q(F)(D*1);E	8(H),D;A$262,(F)(D*1)
c
a2:E	8(H),D;A$6,(F)(D*1)
c
a3:E	8(H),D;A$2,(F)(D*1);a4:
c
a5:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a7;a6:
c
a7:
c

TEXT ·Fn7494(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
B	32(D),F;A	J,G;A(G)(F*1),J;A	J,56a;E-72(J),G;A	G,60a;A	G,N;B	N,64a;A(N)(F*1),S;L	S,S;Y	a0;A	S,S;A(S)(F*1),S;L	S,S;T	a1;a0:Q	J,J;A$9022258,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F;A	56a,J;A	60a,G;B	64a,N;Q	S,S;a1:E-44(J),P;A	P,P;A(P)(F*1),P;L	P,P;Y	a6;A(F)(N*1),N;L	N,N;Y	a3;A	N,N;A(N)(F*1),N;L	N,N;Y	a3;K	P,$3;Ad	a2;B	·_consts+592(SB),S;R	P,S;W(F)(S*1),S;R	N,S;A	S,S;A(S)(F*1),N;a2:A	G,J;A	N,H;Q	M,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn7461(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;U	a7;a3:Q	J,J;A$9022258,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:Q	D,D
A D,r0+16(FP)
c
a6:A	S,D;a7:
A D,r0+16(FP)
c

TEXT ·Fn7717(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,56a;E-16(M),G;A	G,80(D);E	28(J),N;A(N)(F*1),J;A	G,N;E-4(M),S;A	S,(F)(N*1);A$8707474,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a2;K	D,$-1;T	a0;B	F,H;A	56a,F;U	a4;a0:B	32(F),G
A	l0+8(FP),N
R$16,N;A(N)(G*1),N;R$-8,N;A	N,N;A(N)(G*1),J;L	J,J;T	a1;B	F,D;Q	J,J;A$8520821,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a2;B	F,H;A	56a,F;U	a4;a1:A	J,60a;E	56(J),H;A$3,(G)(H*1);R$32,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),H
K	40(H),$0;Y	a3;a2:
c
a3:B	32(H),D;A	56a,F;E-4(F),J;A(D)(J*1),J;A(J)(D*1),J;A	J,G;q(D)(G*1);A	60a,G;E	40(G),M;A$776,(D)(M*1);R$32,G;A	J,(D)(G*1);a4:A	F,80(H)
c

TEXT ·Fn8091(SB),$96-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,80a;E-16(G),X;A	X,80(D);E-8(J),Z;A	Z,Z;A(Z)(F*1),Z;L	Z,Z;Y	a3;A	X,84a;E	16(J),d;A(d)(F*1),M;A	J,H;A	X,G;Q	N,N;A	N,S;A	N,P;A	N,V;A	Z,J;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;O ·gcasmFwdFn12023(SB)
B	m+0(FP),D
K	40(D),$0;T	a4;B	32(D),F;A	80a,G;E-8(G),M;W(F)(M*1),M;L	M,M;T	a0
A	l1+12(FP),H
A	H,H;B$0,(F)(H*1);A$-1,H;U	a7;a0:K	M,$4;T	a1;A	84a,J;A	J,H;B(F)(H*1),H;U	a2;a1:A	84a,J;Q	H,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13641(SB);B 16a,D
B	m+0(FP),F
K	40(F),$0;T	a4;B	32(F),H;A	84a,J;B	H,F;B	D,H
B	m+0(FP),D
a2:
A	l1+12(FP),G
A	G,G;B	H,(F)(G*1);B D,(f);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),H
K	40(H),$0;Y	a6;U	a4;a3:R$-56,J;B D,(f);A J,8a;O ·gcasmFwdFn8063(SB);B 16a,D
B	m+0(FP),H
K	40(H),$0;Y	a5;a4:Q	D,D
A D,r0+16(FP)
c
a5:B	32(H),F
A	l1+12(FP),J
A	J,J;B	D,(F)(J*1);a6:B	H,D;A	80a,G;Q	H,H;a7:A	G,80(D);A	H,D
A D,r0+16(FP)
c

TEXT ·Fn8191(SB),$104-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),M;A	M,84a;E-32(M),G;A	G,80(D);E	16(J),N;E-4(M),S;A	S,92a;E-16(M),P;A	P,88a;E	28(J),V;A	G,X;E-16(M),Z;E-28(M),d;E-4(M),H;A(N)(F*1),N;A	N,80a;A$0,(F)(S*1);B$0,(F)(P*1);A(V)(F*1),J;A	Z,(F)(X*1);A	H,(F)(d*1);A$8391123,H;A	G,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a1;K	D,$-1;Y	a2;B	32(F),S;A	80a,P;R$-4128,P;A	P,P;A(P)(S*1),J;L	J,J;T	a0;B	F,D;Q	J,J;A$9022530,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;U	a2;a0:A	88a,P;B(S)(P*1),H;A	92a,P;A(P)(S*1),G;B	F,D;A$1,M
A	l1+12(FP),N
B D,(f);A J,8a;B H,16a;A M,24a;A G,28a;A N,32a;O ·gcasmFwdFn8806(SB)
B	m+0(FP),F
K	40(F),$0;Y	a2;a1:
c
a2:A	84a,D;A	D,80(F)
c

TEXT ·Fn8248(SB),$72-28
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),M
AC	AL,(D);L	M,M;Y	a0;Q	J,J;A$8989971,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a1;Q	D,D
A D,r0+24(FP)
c
a0:B	32(D),F;A	H,H;B	H,56a;A(H)(F*1),H;A	H,48a;B D,(f);O ·gcasmFwdFn11443(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a1;A	D,52a;A	D,J;B	H,D;B D,(f);A J,8a;O ·gcasmFwdFn13459(SB)
B	m+0(FP),H
K	40(H),$0;Y	a2;a1:Q	D,D
A D,r0+24(FP)
c
a2:B	32(H),H;B	56a,F;A(F)(H*1),F;A	F,J;q(H)(J*1);A	52a,D;E	56(D),J;A$776,(H)(J*1);E	48(D),J;A	F,(H)(J*1);E	64(D),F;A$23406112,(H)(F*1);A	48a,F;E-16(F),J;A	J,J;A(J)(H*1),J;E	84(D),G;A	J,(H)(G*1);E-20(F),J;A	J,J;A(J)(H*1),J;E	80(D),G;A	J,(H)(G*1);R$-12,F;A	F,F;A(F)(H*1),F;E	88(D),G;r$3,F;A	F,(H)(G*1);L	J,J;Y	a3;E	20(J),F;q(H)(F*1);a3:
A D,r0+24(FP)
c

TEXT ·Fn8317(SB),$24-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a3;E	16(J),D;A(D)(F*1),D;R$-16,D;A	D,D;A(D)(F*1),D;E	16(D),J;A(F)(J*1),J;L	J,J;Y	a2;A	D,D;A(D)(F*1),D;E	8(D),J;A(J)(F*1),J;L$65280,J;Y	a1;W	BL,J;K	J,$10;T	a0;A	D,D;A(D)(F*1),D;E	17(D),J;W(F)(J*1),J;R$8,D;L	J,J;Y	a1;a0:A	D,J;A(F)(J*1),J;q(F)(J*1);a1:A	D,J;B(F)(J*1),J;R$8,D;A(D)(F*1),D;E	8(H),G;A	D,(F)(G*1);A	H,D;B	J,(F)(D*1)
c
a2:E	8(H),D;A$1,(F)(D*1)
c
a3:
B	D,m+0(FP)
B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a4
c
a4:
c

TEXT ·Fn8387(SB),$128-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),S;A	S,108a;E-16(S),X;A	X,80(D);E	28(J),Z;A(Z)(F*1),Z;L	Z,Z;T	a1;E	16(J),Z;A(Z)(F*1),d;E-56(d),J;A	J,J;A(J)(F*1),J;K	J,$-1;T	a0;Q	J,J;A$9057933,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a3;B	F,D;A	108a,S;U	a2;a0:
A	H,l1+12(FP)
A	X,112a;A	Z,116a;E-128(d),Z;A	Z,Z;A(Z)(F*1),J;E-112(d),Z;A	Z,Z;A(Z)(F*1),H;A$0,56a;Q	M,M;A$8761118,G;A$11,N;A	X,S;A	M,P;A	M,V;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;A S,28a;A P,32a;A V,36a;A 56a,X;A X,40a;O ·gcasmFwdFn13433(SB);C 48a,D
B	m+0(FP),D
K	40(D),$0;T	a3;B	32(D),F;A	108a,S;E-8(S),P;W(F)(P*1),P;L	P,P;Y	a2;A	116a,S;A(S)(F*1),S;R$16,S;A(S)(F*1),H
A	l1+12(FP),J
A$1,M;A	112a,G;Q	N,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11548(SB);C 32a,D
B	m+0(FP),D
K	40(D),$0;T	a3;A	112a,J;B D,(f);A J,8a;O ·gcasmFwdFn13803(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	H,D;A	108a,S;U	a2;a1:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a3;B	H,D;A	108a,S;a2:A	S,80(D)
c
a3:
c

TEXT ·Fn8474(SB),$80-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,60a;E-16(G),N;A	N,80(D);B	·_consts+600(SB),S;A(F)(S*1),S;L	S,S;T	a4;E	72(J),S;W(F)(S*1),S;AN$2,S;AH	a0;E	8(H),G;A(F)(G*1),H;B D,(f);A J,8a;B H,16a;O ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a6;U	a5;a0:
A	J,l0+8(FP)
A	N,68a;A	H,M;A	J,H;A	N,J;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn8471(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a6;K	D,$-1;T	a1;A$-1,D;U	a5;a1:B	32(F),G;A	60a,M;E-8(M),N;A(G)(N*1),H;L	H,H;Y	a2;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13309(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a6;U	a3;a2:A	68a,M;A	M,M;B(G)(M*1),H;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;B H,16a;O ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a6;a3:A	D,64a;B	F,D;A	68a,J;B D,(f);A J,8a;O ·gcasmFwdFn8472(SB)
B	m+0(FP),H
K	40(H),$0;T	a6;B	H,F;A	64a,D;U	a5;a4:Q	J,J;A$9035678,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a6;A$-1,D;a5:A	60a,H;A	H,80(F)
A D,r0+16(FP)
c
a6:Q	D,D
A D,r0+16(FP)
c

TEXT ·Fn8652(SB),$48-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
B	32(D),G;E-32(N),M;A	M,80(D);A	H,M;A	J,N;A(M)(G*1),M;A(N)(G*1),N;Q	H,H;U	a2;a1:A	28a,S;R$32,S;R$32,N;A	32a,H;R$4,H;B	G,D;B	M,G;A	S,M;a2:B	·_consts+608(SB),S;A(S)(G*1),S;R	H,S;A	S,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a7;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),F;B	Ty4(SB),J;g	P,J;T	a6;A	H,32a;A	M,28a;A	N,36a;B(F),G;A	N,J;A	M,H;O	G
B	m+0(FP),G
K	40(G),$0;T	a5;L	D,D;T	a3;B	32(G),M;A	36a,N;E	40(N),S;A	S,S;W(M)(S*1),S;L	S,S;T	a1;E	44(N),H;A(H)(M*1),H;A	28a,F;R$44,F;A(F)(M*1),F;K	F,H;SETCS	CL;Av	DL;W	DL,F;W	CL,H;k	F,H;U	a4;a3:A$1,H;A$-1,F;Ar	F,H;a4:R$32,80(G);A	H,D
A D,r0+16(FP)
c
a5:Q	D,D
A D,r0+16(FP)
c
a6:B	P,D;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn8687(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(F)(G*1),G;K	G,$1;T	a3
A	H,l1+12(FP)
E	56(J),G;W(F)(G*1),G;R$48,J;K	G,$6;T	a0;A	J,G;A(G)(F*1),G;U	a1;a0:A	J,68a;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11520(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;Y	a2;B	32(F),G;B	G,F;A	D,G
B	m+0(FP),D
a1:E	16(G),M;A(M)(F*1),H;E	20(G),J;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn8685(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	32(F),H
A	l1+12(FP),F
A	F,J;A	D,(H)(J*1);R$4,D;A(D)(H*1),D;R$8,F;L$64,D;A$262,D;A$6,J;u	J,D;A	D,(H)(F*1)
c
a2:B	F,D;A$9,H;A$1,F;A$4,J;A	68a,G;U	a4;a3:A$1,J;A	J,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$1,H;Q	F,F;Q	J,J;Q	G,G;a4:Q	M,M;A	G,N;A	J,G;A	H,J;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
K	40(F),$0;T	a5
c
a5:
c

TEXT ·Fn9031(SB),$24-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a6;B	·_consts+616(SB),D;R$16,J;A(J)(F*1),J;R$-8,J;A	J,J;A(J)(F*1),J;W(D)(F*1),D;K	J,$1;Y	a3;AN$0,D;AH	a0;Q	D,D;U	a5;a0:B	·_consts+624(SB),D;A(F)(D*1),D;L	D,D;T	a1;Q	D,D;U	a5;a1:E-2(J),D;B	·_consts+632(SB),J;A(J)(F*1),J;K	J,D;Y	a2;Q	D,D;U	a5;a2:B	·_consts+640(SB),D;W(F)(D*1),D;U	a5;a3:B	·_consts+624(SB),J;A(F)(J*1),J;L	J,J;Al	BL;W	BL,J;L	J,D;T	a4;Q	D,D;U	a5;a4:B	·_consts+640(SB),D;W(F)(D*1),D;a5:R$8,H;L$1,D;A$2,D;A$3,J;u	J,D;A	D,(F)(H*1)
c
a6:
B	D,m+0(FP)
B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	a7
c
a7:
c

TEXT ·Fn9149(SB),$32-16
I
B m+0(FP),D
AC	AL,(D);B D,(f);O ·gcasmFwdFn11079(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a3;B	32(H),F;B	·_consts+648(SB),J;B(F)(J*1),G;g	G,$-1;Y	a0;B	·_consts+656(SB),M;B(F)(M*1),M;g	M,$-1;T	a1;a0:L	D,D;T	a2;B	H,D;B D,(f);O ·gcasmFwdFn14085(SB);C 8a,D
B	m+0(FP),H
B	32(H),F;j	·_consts+648(SB),F;A	D,J;B	J,(F);B	H,D;B D,(f);O ·gcasmFwdFn14086(SB);C 8a,D
B	m+0(FP),H
B	32(H),H;B	·_consts+656(SB),F;A	D,J;B	J,(H)(F*1);B	·_consts+648(SB),F;B(H)(F*1),G;a1:B	G,D
B D,r0+8(FP)
c
a2:E	28(D),H;A(H)(F*1),H;B	H,(F)(J*1);E	32(D),J;A(J)(F*1),J;B	·_consts+656(SB),G;B	J,(F)(G*1);E	8(D),J;B(J)(F*1),J;B	·_consts+664(SB),G;B	J,(F)(G*1);E	88(D),J;B(J)(F*1),J;B	·_consts+672(SB),G;B	J,(F)(G*1);B	H,D
B D,r0+8(FP)
c
a3:Q	D,D
B D,r0+8(FP)
c

TEXT ·Fn9158(SB),$56-20
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
AC	AL,(D);R$20,J;R$20,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn8767(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;Y	a4;B	32(F),H
A	l1+12(FP),G
E	16(G),M;A(M)(H*1),M;K	M,$12;w	a1;E	16(D),N;A(N)(H*1),N;K	N,M;T	a0;Q	J,J;Q	M,M;U	ab;a0:A$-1,J;U	a7;a1:E	4(D),G;A(H)(G*1),H;AN$6,H;AO	a2;Q	D,D;U	a6;a2:AN$7,H;AH	a3;A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;T	a5;Q	D,D
A D,r0+16(FP)
c
a3:A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB);Q	D,D
A D,r0+16(FP)
c
a4:Q	D,D;U	a6;a5:Q	D,D
A D,r0+16(FP)
c
a6:
A D,r0+16(FP)
c
a7:E	4(D),G;A(H)(G*1),H;AN$6,H;AH	a9;A	J,44a;AN$7,H;AO	a8;A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn38023(SB);A	44a,J;U	a9;a8:A	D,J;B	F,D;B D,(f);A J,8a;O ·gcasmFwdFn11415(SB)
B	m+0(FP),H
K	40(H),$0;T	a5;A	44a,J;a9:L	J,J;AZ	CL;W	CL,D;U	a6;aa:A	P,N;A	S,J;ab:E(J)(D*1),S;E	20(S),S;A	S,S;W(S)(H*1),S;E(J)(G*1),P;E	20(P),P;A	P,P;W(P)(H*1),P;E(J)(D*1),V;E	21(V),V;A	V,V;W(V)(H*1),V;E(J)(G*1),X;E	21(X),X;A	X,X;W(X)(H*1),X;Q	S,P;AY	P,M;Q	X,V;AY	V,M;E	2(J),S;A	N,P;r$-2,N;K	N,S;T	aa;AN$0,P;AO	ac;E(J)(D*1),N;E	22(N),N;A	N,N;W(N)(H*1),N;E(J)(G*1),G;E	22(G),G;A	G,G;W(G)(H*1),G;Q	N,G;AY	G,M;ac:A	M,J;U	a7

TEXT ·Fn9174(SB),$48-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
E	28(J),F;j	32(D),F;K(F),$0;Y	a0;B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a1
c
a0:
A	H,l1+12(FP)
B D,(f);O ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),F
A	l1+12(FP),J
E	8(J),G;A$775,(F)(G*1);A	J,G;A	D,(F)(G*1);B	·_consts+680(SB),G;A(G)(F*1),G;L	G,G;Y	a2;B	·_consts+688(SB),M;A(M)(F*1),M;R$24,M;y$5,G;U	a4;a1:
c
a2:
c
a3:R$-32,G;R$32,M;a4:E-16(M),N;A	N,N;W(F)(N*1),N;L	N,N;Y	a6;A	M,36a;A	G,32a;A	M,N;A(F)(N*1),N;E	4(N),S;W(S)(F*1),S;AN$6,S;AH	a5;A	N,S;q(F)(S*1);a5:B	H,D;A	N,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11570(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F;B	D,H
A	l1+12(FP),J
A	32a,G;A	36a,M;a6:K	G,$32;T	a3;U	a2

TEXT ·Fn9206(SB),$48-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
E	28(J),F;j	32(D),F;K(F),$0;Y	a0;B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a1
c
a0:
A	H,l1+12(FP)
B D,(f);O ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a1;B	32(H),F
A	l1+12(FP),J
E	8(J),G;A$775,(F)(G*1);A	J,G;A	D,(F)(G*1);B	·_consts+696(SB),G;A(G)(F*1),G;L	G,G;Y	a2;B	·_consts+704(SB),M;A(M)(F*1),M;R$24,M;y$5,G;U	a4;a1:
c
a2:
c
a3:R$-32,G;R$32,M;a4:E-16(M),N;A	N,N;W(F)(N*1),N;L	N,N;Y	a6;A	M,36a;A	G,32a;A	M,N;A(F)(N*1),N;E	4(N),S;W(S)(F*1),S;AN$6,S;AH	a5;A	N,S;q(F)(S*1);a5:B	H,D;A	N,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11570(SB)
B	m+0(FP),D
K	40(D),$0;T	a1;B	32(D),F;B	D,H
A	l1+12(FP),J
A	32a,G;A	36a,M;a6:K	G,$32;T	a3;U	a2

TEXT ·Fn9207(SB),$48-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
E	28(J),F;j	32(D),F;K(F),$0;Y	a0;B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a2
c
a0:
A	H,l1+12(FP)
B D,(f);O ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	a2;B	32(H),F
A	l1+12(FP),J
E	8(J),G;A$775,(F)(G*1);A	J,G;A	D,(F)(G*1);B	·_consts+712(SB),G;A(G)(F*1),G;L	G,G;T	a1;A$28087856,G;a1:E	20(G),M;A(M)(F*1),M;L	M,M;Y	a3;R$16,G;A(G)(F*1),G;R$24,G;y$5,M;U	a5;a2:
c
a3:
c
a4:R$-32,M;R$32,G;a5:E-16(G),N;A	N,N;W(F)(N*1),N;L	N,N;Y	a7;A	G,N;A(F)(N*1),N;L	N,N;Y	a7;A	G,36a;A	M,32a;E	4(N),S;W(S)(F*1),S;AN$6,S;AH	a6;A	N,S;q(F)(S*1);a6:B	H,D;A	N,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11570(SB)
B	m+0(FP),D
K	40(D),$0;T	a2;B	32(D),F;B	D,H
A	l1+12(FP),J
A	36a,G;A	32a,M;a7:K	M,$32;T	a4;U	a3

TEXT ·Fn9270(SB),$80-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(F)(G*1),G;K	G,$1;T	a3
A	H,l1+12(FP)
E	56(J),G;W(F)(G*1),G;R$48,J;K	G,$6;T	a0;A	J,G;A(G)(F*1),F;U	a1;a0:A	J,68a;A$1,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11520(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;L	D,D;Y	a2;A	D,F
B	m+0(FP),D
a1:A	F,J;Q	H,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn13712(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a5;B	32(F),H
A	l1+12(FP),F
A	F,J;A	D,(H)(J*1);R$4,D;A(D)(H*1),D;R$8,F;L$64,D;A$262,D;A$6,J;u	J,D;A	D,(H)(F*1)
c
a2:B	F,D;A$9,H;A$1,F;A$4,J;A	68a,G;U	a4;a3:A$1,J;A	J,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;T	a5;A$1,H;Q	F,F;Q	J,J;Q	G,G;a4:Q	M,M;A	G,N;A	J,G;A	H,J;A	F,H;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
K	40(F),$0;T	a5
c
a5:
c

TEXT ·Fn9364(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(F)(G*1),G;K	G,$1;T	ac
A	H,l1+12(FP)
E	56(J),G;W(F)(G*1),G;z	G;C	G,G;g	G,$8;Ad	a9;AJ ·Fn9364_jt74(SB),M;U(M)(G*8);t$0x0F;t$0x1F;t$0x80;AT$0x6CCDD527;t$0x0F;t$0x1F;t$0x80;AT$0x93322AD8;U a0;t$0x0F;t$0x1F;t$0x80;AT$0x035471E6;t$0x0F;t$0x1F;t$0x80;AT$0xFCAB8E19;U a1;t$0x0F;t$0x1F;t$0x80;AT$0x03523A5C;t$0x0F;t$0x1F;t$0x80;AT$0xFCADC5A3;U a2;t$0x0F;t$0x1F;t$0x80;AT$0x034C14E2;t$0x0F;t$0x1F;t$0x80;AT$0xFCB3EB1D;U a3;t$0x0F;t$0x1F;t$0x80;AT$0x033D9E49;t$0x0F;t$0x1F;t$0x80;AT$0xFCC261B6;U a4;t$0x0F;t$0x1F;t$0x80;AT$0x0340C204;t$0x0F;t$0x1F;t$0x80;AT$0xFCBF3DFB;U a5;t$0x0F;t$0x1F;t$0x80;AT$0xFE0AF881;t$0x0F;t$0x1F;t$0x80;AT$0x01F5077E;U a6;t$0x0F;t$0x1F;t$0x80;AT$0xFE07D160;t$0x0F;t$0x1F;t$0x80;AT$0x01F82E9F;U a7;a0:B	·_consts+736(SB),J;A(F)(J*1),J;R$168,J;A(J)(F*1),J;U	aa;a1:B	·_consts+736(SB),G;A(F)(G*1),G;R$172,G;A(G)(F*1),J;U	aa;a2:B	·_consts+736(SB),G;A(F)(G*1),G;R$176,G;A(G)(F*1),J;U	aa;a3:B	·_consts+736(SB),G;A(F)(G*1),G;R$180,G;A(G)(F*1),J;U	aa;a4:B	·_consts+736(SB),G;A(F)(G*1),G;R$120,G;A(G)(F*1),J;U	aa;a5:B	·_consts+736(SB),G;A(F)(G*1),G;R$184,G;A(G)(F*1),J;U	aa;a6:B	·_consts+736(SB),G;A(F)(G*1),G;R$16,G;A(G)(F*1),J;U	aa;a7:E	48(J),H;A	H,H;A(H)(F*1),J;B D,(f);A J,8a;O ·gcasmFwdFn13513(SB);C 16a,D
B	m+0(FP),H
B	32(H),F;B	·_consts+736(SB),G;A(F)(G*1),G;L	D,D;Y	a8;R$188,G;A(G)(F*1),J;B	H,D
A	l1+12(FP),H
U	aa;a8:E	192(G),J;A(J)(F*1),J;B	H,D
A	l1+12(FP),H
U	aa;a9:Q	J,J;aa:L	J,J;T	ab;B D,(f);O ·gcasmFwdFn11438(SB);C 8a,D
B	m+0(FP),H
K	40(H),$0;T	ad;B	32(H),H;E	16(D),F;A$12,(H)(F*1);E	8(D),F;B$0,(H)(F*1);A	D,F;B$94489280513,J;B	J,(H)(F*1);E	32(D),F;AB$0,(H)(F*1)
A	l1+12(FP),F
E	8(F),J;A$262,(H)(J*1);A	F,F;A	D,(H)(F*1);B	·_consts+720(SB),F;B(H)(F*1),F;E	20(D),J;B	F,(H)(J*1);B	·_consts+728(SB),F;A(F)(H*1),F;R$28,D;A	F,(H)(D*1)
c
ab:E	8(H),D;A$6,(F)(D*1);A	H,D;A	J,(F)(D*1)
c
ac:A$1,J;A	J,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11502(SB)
B	m+0(FP),D
K	40(D),$0;T	ad;A$1,J;Q	H,H;A	H,M;A	H,G;A	H,N;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;A N,24a;O ·gcasmFwdFn11503(SB)
B	m+0(FP),F
K	40(F),$0;Y	ae;ad:
c
ae:
c

TEXT ·Fn941(SB),$64-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),N;A	G,S;k	N,G;K	G,$65536;AD	a0;O Hp0(SB);U	a8;a0:
B	D,m+0(FP)
B	32(D),G;E-32(S),N;A	N,80(D);E	28(J),N;A(N)(G*1),N;L	N,N;T	a3;E	16(J),N;A(N)(G*1),J;E-96(J),N;A	N,S;l(G)(S*1),S;L	S,S;Y	a2;E-68(J),M;A	M,M;A(M)(G*1),S;R$8,S;A(G)(S*1),S;E-60(J),P;A	P,P;A(P)(G*1),P;K	P,S;T	a1;E-80(J),S;A	S,S;j	S,G;C(G),G;B	64(D),S;g	S,G;w	a7;B	56(D),S;s$4,G;B(S)(G*1),P;B	8(S)(G*1),F;B	Ty9(SB),J;g	P,J;T	a6
A	H,l1+12(FP)
B	M,48a;B(F),H;A	N,J;n$-24;O	H;n$24
B	m+0(FP),H
K	40(H),$0;T	a5;B	32(H),G;B	H,D
A	l1+12(FP),H
B	48a,M;a1:A(G)(M*1),F;R$8,F;A(G)(F*1),F;R$8,H;L	F,F;A$2,F;A$3,J;u	J,F;A	F,(G)(H*1);U	a4;a2:Q	J,J;A$8641966,H;A	J,M;B D,(f);A J,8a;A H,12a;A M,16a;O ·gcasmFwdFn13876(SB)
B	m+0(FP),F
K	40(F),$0;T	a5;B	F,D;U	a4;a3:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;T	a5;B	H,D;a4:R$32,80(D)
c
a5:
c
a6:B	P,D;B	Ty1(SB),H;O	Tsig(SB);a7:O	Tbnd(SB);a8:U	a8

TEXT ·Fn9546(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,60a;E-16(G),N;A	N,80(D);E	28(J),S;A(S)(F*1),S;E	24(J),P;W(F)(P*1),P;B	·_consts+744(SB),V;A(V)(F*1),V;E-12(G),X;A	V,(F)(X*1);A	N,V;E-4(G),X;A	X,(F)(V*1);E	16(J),F;K	P,$8;A$0,H;Ah	F,H;A	S,J;A$9242667,M;A	N,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;L	D,D;T	a2;B	32(F),D;A	60a,H;E-4(H),J;A(J)(D*1),J;A(J)(D*1),J;R$-4,J;A	J,J;A(J)(D*1),J;A(J)(D*1),J;L	J,J;Y	a0;B	·_consts+752(SB),G;R	G,J;A(J)(D*1),J;U	a1;a0:A$-1,J;a1:
A	l1+12(FP),G
E	8(G),M;A$4,(D)(M*1);A	G,G;A	J,J;B	J,(D)(G*1);U	a3;a2:A	60a,H;a3:A	H,80(F)
c
a4:
c

TEXT ·Fn9547(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,60a;E-16(G),N;A	N,80(D);E	28(J),S;A(S)(F*1),S;E	24(J),P;W(F)(P*1),P;B	·_consts+744(SB),V;A(V)(F*1),V;E-12(G),X;A	V,(F)(X*1);A	N,V;E-4(G),X;A	X,(F)(V*1);E	16(J),F;K	P,$8;A$0,H;Ah	F,H;A	S,J;A$9242667,M;A	N,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;L	D,D;T	a2;B	32(F),D;A	60a,H;E-4(H),J;A(J)(D*1),J;A(J)(D*1),J;R$-4,J;A	J,J;A(J)(D*1),J;A(J)(D*1),J;L	J,J;Y	a0;B	·_consts+760(SB),G;R	G,J;A(J)(D*1),J;U	a1;a0:A$-1,J;a1:
A	l1+12(FP),G
E	8(G),M;A$4,(D)(M*1);A	G,G;A	J,J;B	J,(D)(G*1);U	a3;a2:A	60a,H;a3:A	H,80(F)
c
a4:
c

TEXT ·Fn9548(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,60a;E-16(G),N;A	N,80(D);E	28(J),S;A(S)(F*1),S;E	24(J),P;W(F)(P*1),P;B	·_consts+744(SB),V;A(V)(F*1),V;E-12(G),X;A	V,(F)(X*1);A	N,V;E-4(G),X;A	X,(F)(V*1);E	16(J),F;K	P,$8;A$0,H;Ah	F,H;A	S,J;A$9242667,M;A	N,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;L	D,D;T	a2;B	32(F),D;A	60a,H;E-4(H),J;A(J)(D*1),J;A(J)(D*1),J;R$-4,J;A	J,J;A(J)(D*1),J;A(J)(D*1),J;L	J,J;Y	a0;B	·_consts+768(SB),G;R	G,J;A(J)(D*1),J;U	a1;a0:A$-1,J;a1:
A	l1+12(FP),G
E	8(G),M;A$4,(D)(M*1);A	G,G;A	J,J;B	J,(D)(G*1);U	a3;a2:A	60a,H;a3:A	H,80(F)
c
a4:
c

TEXT ·Fn9549(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;A	80(D),G;A	G,60a;E-16(G),N;A	N,80(D);E	28(J),S;A(S)(F*1),S;E	24(J),P;W(F)(P*1),P;B	·_consts+744(SB),V;A(V)(F*1),V;E-12(G),X;A	V,(F)(X*1);A	N,V;E-4(G),X;A	X,(F)(V*1);E	16(J),F;K	P,$8;A$0,H;Ah	F,H;A	S,J;A$9242667,M;A	N,G;B D,(f);A J,8a;A H,12a;A M,16a;A G,20a;O ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),F
K	40(F),$0;T	a4;L	D,D;T	a2;B	32(F),D;A	60a,H;E-4(H),J;A(J)(D*1),J;A(J)(D*1),J;R$-4,J;A	J,J;A(J)(D*1),J;A(J)(D*1),J;L	J,J;Y	a0;B	·_consts+776(SB),G;R	G,J;A(J)(D*1),J;U	a1;a0:A$-1,J;a1:
A	l1+12(FP),G
E	8(G),M;A$4,(D)(M*1);A	G,G;A	J,J;B	J,(D)(G*1);U	a3;a2:A	60a,H;a3:A	H,80(F)
c
a4:
c

TEXT ·Fn9613(SB),$48-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
B	32(D),F;E	28(J),G;A(G)(F*1),G;L	G,G;T	a8;E	16(J),G;A(G)(F*1),G;R$-4,G;A	G,G;A(G)(F*1),G;E	16(G),M;A(M)(F*1),M;L	M,M;T	a0;A$1,D;U	a7;a0:E	20(G),M;A(M)(F*1),M;L	M,M;T	a1;A$1,D;U	a7;a1:
A	H,l1+12(FP)
B	·_consts+784(SB),M;E	24(G),N;A(N)(F*1),N;A(M)(F*1),J;L	N,N;Y	a2;A$1,F;U	a6;a2:E	28(G),M;A(M)(F*1),M;L	M,M;Y	a3;A$2,F;U	a6;a3:E	32(G),M;A(M)(F*1),M;L	M,M;Y	a4;R$36,G;A(G)(F*1),F;L	F,F;T	a5;a4:A$4,F;U	a6;a5:A$3,F;a6:A	F,H;B D,(f);A J,8a;A H,12a;O ·gcasmFwdFn11960(SB);C 16a,D
B	m+0(FP),F
K	40(F),$0;T	a9;B	32(F),F;A	D,H;q(F)(H*1)
A	l1+12(FP),H
A	H,J;A	D,(F)(J*1);A$776,D;a7:R$8,H;A	D,(F)(H*1)
c
a8:B D,(f);O ·gcasmFwdFn11501(SB)
B	m+0(FP),H
K	40(H),$0;Y	aa;a9:
c
aa:
c

TEXT ·Fn9815(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a9;a0:
B	D,m+0(FP)
E-32(N),G;B	32(D),M;A	G,80(D);K	H,$1;T	a1;E	38(J),G;W(M)(G*1),G;L	G,G;T	a2;a1:E	20(J),G;A(M)(G*1),G;L	G,G;T	a2;B	·_consts+792(SB),G;j	M,G;C(G),G;B	64(D),M;g	M,G;w	a8;B	56(D),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty4(SB),J;g	N,J;T	a7;B(F),G;A$9335841,J;A$1,H;n$-24;O	G;n$24
B	m+0(FP),G
K	40(G),$0;T	a3;U	a4;a2:B	·_consts+792(SB),H;j	M,H;C(H),H;B	H,56a;B	·_consts+800(SB),H;A(H)(M*1),H;B	·_consts+808(SB),F;E(F)(H*4),H;A	H,H;A(H)(M*1),J;A	J,52a;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	64(H),F;B	56a,G;g	F,G;w	a6;B	56(H),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty4(SB),J;g	N,J;T	a5;B(F),G;A	52a,J;A	D,M;B	H,D;A	M,H;n$-24;O	G;n$24
B	m+0(FP),G
K	40(G),$0;Y	a4;a3:
c
a4:R$32,80(G)
c
a5:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:U	a9

TEXT ·Fn9816(SB),$72-16
I
B m+0(FP),D
C l0+8(FP),J
C l1+12(FP),H
A	80(D),G;A	96(D),M;A	G,N;k	M,G;K	G,$65536;AD	a0;O Hp0(SB);U	a9;a0:
B	D,m+0(FP)
E-32(N),G;B	32(D),M;A	G,80(D);K	H,$1;T	a1;E	38(J),G;W(M)(G*1),G;L	G,G;T	a2;a1:E	20(J),G;A(M)(G*1),G;L	G,G;T	a2;B	·_consts+792(SB),G;j	M,G;C(G),G;B	64(D),M;g	M,G;w	a8;B	56(D),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty4(SB),J;g	N,J;T	a7;B(F),G;A$9335841,J;A$1,H;n$-24;O	G;n$24
B	m+0(FP),G
K	40(G),$0;T	a3;U	a4;a2:B	·_consts+792(SB),H;j	M,H;C(H),H;B	H,56a;B	·_consts+816(SB),H;A(H)(M*1),H;B	·_consts+824(SB),F;E(F)(H*4),H;A	H,H;A(H)(M*1),J;A	J,52a;B D,(f);A J,8a;O ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),H
B	64(H),F;B	56a,G;g	F,G;w	a6;B	56(H),M;s$4,G;B(G)(M*1),N;B	8(G)(M*1),F;B	Ty4(SB),J;g	N,J;T	a5;B(F),G;A	52a,J;A	D,M;B	H,D;A	M,H;n$-24;O	G;n$24
B	m+0(FP),G
K	40(G),$0;Y	a4;a3:
c
a4:R$32,80(G)
c
a5:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a6:O	Tbnd(SB);a7:B	N,D;B	Ty1(SB),H;O	Tsig(SB);a8:O	Tbnd(SB);a9:U	a9

DATA ·gcf64_41cdcd6500000000+0(SB)/8,$0x41cdcd6500000000
GLOBL ·gcf64_41cdcd6500000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb999999999999a+0(SB)/8,$0x3fb999999999999a
GLOBL ·gcf64_3fb999999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_403e000000000000+0(SB)/8,$0x403e000000000000
GLOBL ·gcf64_403e000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41dfffffffc00000+0(SB)/8,$0x41dfffffffc00000
GLOBL ·gcf64_41dfffffffc00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe8000000000000+0(SB)/8,$0x3fe8000000000000
GLOBL ·gcf64_3fe8000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3feff7ced916872b+0(SB)/8,$0x3feff7ced916872b
GLOBL ·gcf64_3feff7ced916872b(SB),RODATA|NOPTR,$8
DATA ·gcf64_3feccccccccccccd+0(SB)/8,$0x3feccccccccccccd
GLOBL ·gcf64_3feccccccccccccd(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_42c80000+0(SB)/4,$0x42c80000
GLOBL ·gcf32_42c80000(SB),RODATA|NOPTR,$4
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_3f333333+0(SB)/4,$0x3f333333
GLOBL ·gcf32_3f333333(SB),RODATA|NOPTR,$4
DATA ·gcf64_3ff3333333333333+0(SB)/8,$0x3ff3333333333333
GLOBL ·gcf64_3ff3333333333333(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f847ae147ae147b+0(SB)/8,$0x3f847ae147ae147b
GLOBL ·gcf64_3f847ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn12048_jtpc(SB),NOSPLIT,$0-8
AJ ·Fn12048(SB),D
B D,ret+0(FP)
c
TEXT ·Fn9364_jtpc(SB),NOSPLIT,$0-8
AJ ·Fn9364(SB),D
B D,ret+0(FP)
c
