//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp169 ·gcasmH169
#define Hp23 ·gcasmH23
#define Hp32 ·gcasmH32
#define Hp46 ·gcasmH46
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
#define C LEAL
#define D AX
#define E MOVLQSX
#define F DX
#define G CX
#define H SI
#define I CMPL
#define J R10
#define K BX
#define L TESTL
#define M DI
#define N R8
#define O R9
#define P R11
#define Q MOVBLZX
#define R CALL
#define S NO_LOCAL_POINTERS
#define T R12
#define U JMP
#define V JNE
#define W ADDL
#define X XORL
#define Y R13
#define Z JEQ
#define c R15
#define d RET
#define f MOVWLZX
#define g SP
#define j SUBL
#define k CMPQ
#define l ANDL
#define n MOVB
#define q ADJSP
#define r BYTE
#define s ADDQ
#define t CMOVLNE
#define u SHRL
#define v MOVSD
#define w INCL
#define y JLS
#define z SHLL
#define AA BTL
#define AB MOVBQSX
#define AC JCC
#define AD SHLQ
#define AE JCS
#define AF ORL
#define AG JHI
#define AH DECL
#define AI JGT
#define AJ MOVWQSX
#define AK IMULL
#define AM LONG
#define AN JLE
#define AO SETNE
#define AP JGE
#define AQ MOVUPS
#define AR SETEQ
#define AS MOVW
#define AT NEGL
#define AU XCHGL
#define AV TESTB
#define AW IMUL3L
#define AY SARL
#define AZ CMOVLEQ
#define Aa CMOVLLT
#define Ac JLT
#define Ad LEAQ
#define Af CMOVLGT
#define Ag NOTL
#define Ah XORPS
#define Aj TESTQ
#define Ak IMULQ
#define Al SETGT
#define Am ROLL
#define An SETGE
#define Aq UCOMISD
#define Ar SHRQ
#define As MULSD
#define At SETHI
#define Au SETLT
#define Av SARQ
#define Aw DIVSD
TEXT ·Fn10102(SB),$144-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),K;A	K,112a;W$-16,K;A	K,96a;A	G,F;s	32(D),F;A	K,80(D);A(F),G;A	G,92a;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9966(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),F;A	112a,H;C-8(H),M;Q(M)(F*1),M;L	M,M;Z	a3;A	M,124a;A	92a,H;W$8,H;A(H)(F*1),K;A$8574157,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37990(SB);E 16a,D;L	D,D;AR	DL;Q	DL,F;A	124a,H;I	H,$1;AR	SIB;Q	SIB,H;L	F,H;Z	a0
B	m+0(FP),D
U	a3;a0:
B	m+0(FP),D
A	92a,K;A	96a,G;X	M,M
A	l2+16(FP),H
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn9983(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),G;A	112a,H;C-7(H),M;Q(M)(G*1),M;L	M,M;Z	a1;A	96a,M;A	M,M;A(M)(G*1),N;A(N)(G*1),O;C-1(O),J;A	J,(G)(N*1);I	O,$1;V	a1;A	D,68a;A(M)(G*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	68a,D
B	m+0(FP),F
A	112a,H;a1:L	D,D;Z	a2
A	l0+8(FP),K
W$12,K;U	as;a2:B	F,D;a3:A$24,K;B D,(g);A K,8a;R ·gcasmFwdFn38022(SB);E 16a,D;A	D,100a
B	m+0(FP),G
B	32(G),F;C	4(D),H;B$0,(F)(H*1);A	D,H;A$8394058,(F)(H*1);C	12(D),H;B$0,(F)(H*1);C	20(D),H;A$0,(F)(H*1)
A	l2+16(FP),H
C	20(H),M;A	M,120a;A$0,(F)(M*1);A	92a,K;C	8(K),N;A(N)(F*1),N;Q(N)(F*1),F;I	F,$58;AO	R8B;Q	R8B,N;I	F,$36;AO	DL;Q	DL,F;L	N,F;V	a4;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn9955(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;U	a5;a4:B	G,D;B D,(g);R ·gcasmFwdFn9951(SB);E 8a,D;A	D,80a;A	D,K;A$36,G
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9945(SB)
B	m+0(FP),D
A	80a,K;A	92a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9943(SB)
B	m+0(FP),D
B	32(D),F;B	D,G;A	80a,D;a5:A	D,104a;C	8(D),H;A	H,116a;A(F)(H*1),M;A	D,N;B	N,128a;W(F)(N*1),M;C-2(M),O;A	O,O;Q(O)(F*1),O;I	O,$58;V	a6;AH	M;A	M,M;Q(M)(F*1),M;I	M,$58;V	a6;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn9950(SB)
B	m+0(FP),D
B	32(D),F;A	104a,D
B	m+0(FP),G
A	116a,H;B	128a,N;a6:A	80(G),M;A	M,108a;C-16(M),O;A	O,84a;A	O,80(G);A	120a,J;A(F)(J*1),P;L	P,P;V	a8;A(F)(N*1),P;A(F)(H*1),K;L	P,P;Z	an;A	K,T;A	P,Y;U	ap;a7:
d
a8:A$1,(F)(J*1);B	G,D;A$8939413,K;B D,(g);A K,8a;R ·gcasmFwdFn9992(SB);E 16a,D;A	D,76a;A	D,K;A$8857443,G;A$8,M;A$9393127,H;A$6,N;X	O,O
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;R ·gcasmFwdFn9991(SB)
B	m+0(FP),D
B	32(D),G;A	116a,F;A(F)(G*1),K;B	128a,F;A(F)(G*1),G;A	108a,M;W$-4,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn9871(SB);E 24a,D;A	108a,G;W$-4,G
B	m+0(FP),F
s	32(F),G;A(G),M;A	76a,K;A	D,G;A$1,H;X	N,N;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn9996(SB)
B	m+0(FP),D
A	100a,K;A	76a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9994(SB)
B	m+0(FP),D
B	32(D),G;a9:A	84a,F;A	F,80(D);A	120a,F;A(G)(F*1),H;L	H,H;V	aa;B	128a,H;A(G)(H*1),M;A	116a,N;A(G)(N*1),K;L	M,M;Z	aj;A	K,O;A	M,J;U	al;aa:A$1,(G)(F*1);A$8934155,K;B D,(g);A K,8a;R ·gcasmFwdFn9992(SB);E 16a,D;A	D,72a;A	D,K;A$8857443,G;A$8,M;A$9393127,H;A$6,N;X	O,O
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;R ·gcasmFwdFn9991(SB)
B	m+0(FP),D
B	32(D),G;A	116a,F;A(F)(G*1),K;B	128a,F;A(F)(G*1),G;A	108a,M;W$-4,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn9871(SB);E 24a,D;A	108a,G;W$-4,G
B	m+0(FP),F
s	32(F),G;A(G),M;A	72a,K;A	D,G;A$1,H;X	N,N;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn9996(SB)
B	m+0(FP),D
A	100a,K;A	72a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9994(SB)
B	m+0(FP),D
B	32(D),G;ab:A	108a,F;A	F,80(D);A	104a,K;C	12(K),F;A(G)(F*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;V	ad;A	116a,F;A(G)(F*1),G;L	G,G;Z	ac;A	G,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	104a,K;ac:B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
ad:A$20,K;B D,(g);A K,8a;R ·gcasmFwdFn38022(SB);E 16a,D;A	D,88a
B	m+0(FP),G
B	32(G),F;C	4(D),H;A$4,(F)(H*1);A	D,H;A$8922776,(F)(H*1);B	G,D;A$9022244,K;A$13,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9952(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	88a,H;C	16(H),M;A$0,(F)(M*1);C	12(H),M;A$0,(F)(M*1);C	8(H),M;A	D,(F)(M*1);A	100a,M;C	8(M),N;U	af;ae:C	12(K),N;af:A	N,D;A(D)(F*1),K;L	K,K;V	ae;A	H,(F)(D*1)
A	l0+8(FP),D
W$12,D;U	ah;ag:C	16(K),D;ah:A	D,D;A(D)(F*1),K;L	K,K;V	ag;A	M,(F)(D*1);ai:A	112a,D;A	D,80(G)
d
aj:A	M,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9988(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;B	128a,M;A(M)(H*1),N;A	100a,K;A$8934155,G;A$8,M;A	D,H;A$1,O;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;R ·gcasmFwdFn9991(SB)
B	m+0(FP),D
B	32(D),G;U	ab;ak:AH	M;w	K;al:A	K,P;s	G,P;AB(P),P;I	P,$31;AN	am;I	M,$1;V	ak;A	O,K;A	J,M;U	aj;am:
A	l2+16(FP),M
W$16,M;A(G)(M*1),M;L	M,M;V	aa;A	O,K;A	J,M;U	aj;an:B	G,D;A	P,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9988(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;B	128a,M;A(M)(H*1),N;A	100a,K;A$8939413,G;A$4,M;A	D,H;A$1,O;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;R ·gcasmFwdFn9991(SB)
B	m+0(FP),D
B	32(D),G;U	a9;ao:AH	P;w	K;ap:A	K,c;s	F,c;AB(c),c;I	c,$31;AN	aq;I	P,$1;V	ao;A	T,K;A	Y,P;U	an;aq:
A	l2+16(FP),P
C	16(P),c;A(F)(c*1),c;L	c,c;V	a8;A	T,K;A	Y,P;U	an;ar:C	16(M),K;as:A	K,K;A(G)(K*1),M;L	M,M;V	ar;A	D,(G)(K*1);B	F,G;U	ai

TEXT ·Fn10171(SB),$96-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;B	·_consts+528(SB),N;Q(N)(F*1),O;L	O,O;Z	a3;n$0,(F)(N*1);B	·_consts+536(SB),N;A(F)(N*1),H;L	H,H;Z	a1;B	·_consts+544(SB),N;Q(N)(F*1),N;L	N,N;V	a0;A$9763568,K;A$32,G;A$1,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a4;A$3,K;A$1,G;A$9317785,M;A$8475272,H;X	N,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn9927(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;a0:s	·_consts+536(SB),F;A(F),K;B D,(g);A K,8a;R ·gcasmFwdFn37923(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;B	·_consts+536(SB),G;A$0,(F)(G*1);a1:s	·_consts+552(SB),F;A(F),K;A	K,68a;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;A	D,76a;C	28(D),K;l$-8,K
B	m+0(FP),D
B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F;C	16(D),H;A	76a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);L	M,M;Z	a2;A	D,72a;B	F,80a;C	20(D),K;B	G,D;A	68a,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	72a,D;B	80a,F;A	76a,M;a2:
A	l1+12(FP),G
A	G,K;A	D,(F)(K*1);C(D)(M*1),D;C	20(D),D;A	D,D;n$0,(F)(D*1);C	8(G),D;A$262,(F)(D*1)
d
a3:A$8,K;A$9033743,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
d
a5:B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1)
d

TEXT ·Fn10296(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;A	H,N;C-8(M),O;A	O,(F)(N*1);A$8805266,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;I	D,$-1;V	a0;A	60a,O;U	ac;a0:B	32(F),H
A	l0+8(FP),N
W$16,N;A(N)(H*1),N;W$-16,N;A	N,N;A(N)(H*1),N;L	N,N;Z	a9;A	60a,O;C-8(O),J;C	20(N),P;A(P)(H*1),P;A(J)(H*1),J;L	P,P;V	a1;A$-1,N;U	a7;a1:C-1(J),T;I	T,$1;AI	a4;I	J,$1;V	a3;C	276(P),N;A(N)(H*1),N;L	N,N;Z	a2;A$1,N;U	a7;a2:C	104(P),N;A(N)(H*1),N;L	N,N;AO	R8B;Q	R8B,N;U	a7;a3:I	J,$2;V	a6;C	276(P),J;A(J)(H*1),N;u$2,N;l$1,N;U	a7;a4:I	J,$3;V	a5;C	8(N),J;A(J)(H*1),N;U	a7;a5:I	J,$4;V	a6;C	16(P),N;A(N)(H*1),N;U	a7;a6:A$-1,N;a7:I	N,$-1;Z	a8
A	l1+12(FP),D
W$8,D;L	N,N;A$2,G;A$3,K;t	K,G;A	G,(H)(D*1);U	ac;a8:B	F,D;A$1,K;A$8393050,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;V	aa;A	60a,O;U	ac;a9:B	F,D;X	K,K;A$9146206,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	ab;aa:
d
ab:A	60a,O;ac:A	O,80(F)
d

TEXT ·Fn10364(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,68a;C-64(H),N;A	N,72a;A	N,80(D);C	28(K),N;A(N)(F*1),N;C	24(K),O;Q(O)(F*1),O;B	·_consts+560(SB),J;A(J)(F*1),J;C-44(H),P;A	J,(F)(P*1);C-32(H),J;A	J,J;C-9(H),P;A	P,(F)(J*1);C-48(H),J;C-16(H),P;A	P,(F)(J*1);C-40(H),J;C-4(H),P;A	P,(F)(J*1);C-36(H),J;C-8(H),P;A	P,(F)(J*1);W$-48,H;C	16(K),F;I	O,$8;A$0,G;AZ	F,G;A	N,K;A$9137558,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;I	D,$-1;Z	a8;B	32(F),H;A	68a,N;C-16(N),O;A(H)(O*1),O;A(O)(H*1),O;W$-8,O;A	O,O;A(O)(H*1),K;L	K,K;Z	a6;C-4(N),O;A(O)(H*1),J;L	J,J;V	a0;A$-1,D;U	a4;a0:A	K,60a;A	O,76a;A	J,64a;B	F,D;A	J,K;A$-1,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	a1;A$1,N;U	a3;a1:A	64a,N;I	D,N;V	a2;A$1,N;U	a3;a2:A	D,N;Q(N)(H*1),N;L	N,N;AO	R8B;Q	R8B,N;a3:A	60a,K;A	76a,O;A	N,D;A	68a,N;a4:L	D,D;Z	a5;A	72a,M;A	M,J;A$8938838,(H)(J*1);A(H)(O*1),O;W$-60,N;A	O,(H)(N*1);B	F,D;A$2,K;A$8759905,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;U	a8;a5:W$-9,N;Q(H)(N*1),G;A(H)(O*1),M;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn16110(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),G
A	l1+12(FP),K
W$8,K;I	D,$-1;A$3,D;A$2,H;AZ	H,D;A	D,(G)(K*1);U	a8;a6:B	F,D;X	K,K;A$8520852,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:
d
a8:A	68a,D;A	D,80(F)
d

TEXT ·Fn10489(SB),$104-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,64a;C-16(M),H;A	H,80(D);C-8(M),N;A	N,84a;B$0,(F)(N*1);C-12(M),N;A	N,80a;A$0,(F)(N*1);C	28(K),N;A(N)(F*1),K;A	H,N;C-8(M),O;A	O,(F)(N*1);A$8784403,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;I	D,$-1;V	a0;A	64a,O;U	ab;a0:B	32(F),N
A	l0+8(FP),O
W$16,O;A(O)(N*1),O;W$-32,O;A	O,O;A(O)(N*1),O;L	O,O;Z	a8;A	O,O;A(O)(N*1),H;L	H,H;Z	a8;A	84a,O;A(O)(N*1),M;A	80(F),G;C-16(G),O;A	O,80(F);AA$3,M;AE	a1;C	36(H),O;A(O)(N*1),O;L	O,O;V	a2;a1:C	32(H),J;A(J)(N*1),O;a2:A	G,60a;W$-4,G;W$8,H;B	F,D;A	O,K;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37517(SB);E 24a,D
B	m+0(FP),F
B	32(F),N;A	64a,O;I	O,$12;V	a3;A	60a,H;U	a5;a3:L	D,D;V	a4;A	60a,H;U	a5;a4:C-12(O),G;A	60a,H;C-4(H),M;A(M)(N*1),M;A	G,G;A	M,(N)(G*1);a5:A	H,80(F);L	D,D;V	a6
A	l1+12(FP),D
W$8,D;A$2,(N)(D*1);U	ab;a6:A	D,68a;A	80a,G;A(G)(N*1),K;A	K,76a;W$28,K;l$-8,K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F;C	16(D),H;A	76a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);L	M,M;Z	a7;A	D,72a;B	F,88a;C	20(D),K;B	G,D;A	68a,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	72a,D
B	m+0(FP),G
B	88a,F;A	76a,M;a7:
A	l1+12(FP),K
C	8(K),H;A$262,(F)(H*1);A	K,K;A	D,(F)(K*1);C(M)(D*1),D;C	20(D),D;A	D,D;n$0,(F)(D*1);B	G,F;A	64a,O;U	ab;a8:B	F,D;A$8521288,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:
d
aa:A	64a,O;ab:A	O,80(F)
d

TEXT ·Fn10560(SB),$104-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),T;A	96(D),Y;A	T,c;j	Y,T;I	T,$65536;AP	a0;R Hp32(SB);U	ah;a0:
A	M,l2+16(FP)
B	32(D),T;C-16(c),Y;A	Y,80(D);C	8(K),Y;A	Y,84a;A(Y)(T*1),F;C	76(F),H;s	T,H;C	72(F),N;s	T,N;E(N),N;C-4(c),O;C	136(K),J;C	88(K),P;C	788(K),Y;C	864(K),M;A	M,80a;E(H),H;B	H,88a;A	G,(T)(O*1);A(M)(T*1),G;W$180,G;B	64(D),O;A(J)(T*1),M;A(P)(T*1),H;A(Y)(T*1),Y;A(T)(G*1),T;k	O,N;y	ag;B	56(D),G;AD$4,N;B(N)(G*1),O;B	8(N)(G*1),G;A	c,N;B	Ty0(SB),c;k	O,c;V	af
B	D,m+0(FP)
A	K,l0+8(FP)
A	N,76a;A	J,72a;A	P,68a;C	700(K),O;A	O,60a;B(G),c;A	Y,0a;A	T,4a;A	K,8a;C-4(N),T;A	F,K;X	N,N;A	M,J;A	H,P;B	G,F;A$12,G;A	T,M;A$4,H;R	c
B	m+0(FP),T
I	40(T),$0;V	a4;B	32(T),Y
A	l2+16(FP),c
L	c,c;Z	a2;L	D,D;Z	a1;L	c,c;U	a2;a1:B	64(T),D;A	84a,c;A(Y)(c*1),K;A	72a,c;A(Y)(c*1),O;A	68a,c;A(Y)(c*1),J;B	88a,Y;k	D,Y;y	ae;B	56(T),D;AD$4,Y;B(Y)(D*1),F;B	8(Y)(D*1),Y;B	Ty1(SB),c;k	F,c;V	ad;B(Y),c
A	l0+8(FP),P
j$-128,P;B	T,D;A$4,G;X	M,M;A$12,H;A$1,N;B	Y,F;R	c
B	m+0(FP),T
I	40(T),$0;V	a4;B	32(T),Y
A	l2+16(FP),H
L	H,H;a2:A	D,64a;Z	a3;A	68a,H;A(Y)(H*1),K;C	24(K),H;A(Y)(H*1),H;W$4,H;s	Y,H;E(H),H;B	64(T),M;k	M,H;y	ac;B	56(T),M;AD$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),H;k	N,H;V	ab;B(F),G;B	T,D;R	G
B	m+0(FP),G
I	40(G),$0;V	a4;A	64a,D;B	G,T;U	a6;a3:L	D,D;V	a6
A	l0+8(FP),H
C	704(H),M;A(Y)(M*1),M;W$4,M;s	Y,M;E(M),M;B	64(T),N;k	N,M;y	aa;B	56(T),N;AD$4,M;B(M)(N*1),O;B	8(M)(N*1),F;B	Ty3(SB),K;k	O,K;V	a9;B(F),H;B	T,D;A	60a,K;A$6,G;R	H
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	80a,M;A(H)(M*1),M;W$180,M;s	M,H;E(H),H;B	64(D),M;k	M,H;y	a8;B	56(D),M;AD$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty4(SB),K;k	N,K;V	a7;B(F),G
A	l0+8(FP),K
R	G
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:A	64a,D;B	G,T;a6:A	76a,G;A	G,80(T)
A D,r0+24(FP)
d
a7:B	N,D;B	Ty5(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	O,D;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ac:R	Tbnd(SB);ad:B	F,D;B	c,K;B	Ty5(SB),G;R	Tsig(SB);ae:R	Tbnd(SB);af:B	O,D;B	c,K;B	Ty5(SB),G;R	Tsig(SB);ag:R	Tbnd(SB);ah:U	ah

TEXT ·Fn10631(SB),$72-20
S
B m+0(FP),D
E l0+8(FP),K
AV	AL,(D);L	K,K;Z	a0
B	D,m+0(FP)
A	K,l0+8(FP)
B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;s	·_consts+568(SB),F;E(F),F;B	64(G),H;k	H,F;y	ae;B	56(G),H;AD$4,F;B(H)(F*1),M;B	8(H)(F*1),F;B	Ty4(SB),K;k	M,K;V	ad;B(F),H;C	6(D),K;B	G,D;q$-24;R	H;q$24
B	m+0(FP),G
I	40(G),$0;V	a1;B	32(G),F;C	2(D),N;n$42,(F)(N*1);A	D,N;AS$12064,(F)(N*1)
A	l0+8(FP),N
A	N,O;Q(O)(F*1),O;C	3(D),J;L	O,O;Z	a2;A	D,60a;w	N;X	K,K;U	a4;a0:X	D,D
A D,r0+16(FP)
d
a1:X	D,D
A D,r0+16(FP)
d
a2:C	2(J),G;n$0,(F)(G*1);A	J,G;AS$12074,(F)(G*1)
A D,r0+16(FP)
d
a3:w	N;a4:C-48(O),P;Q	R11B,P;I	P,$10;AE	a9;A	O,P;l$-33,O;W$-65,O;Q	R9B,O;I	O,$26;AC	a5;A	P,O;U	a9;a5:C-32(P),O;E	O,T;B	G,H;B	T,G;A$1,Y;z	G,Y;L$536879105,Y;Z	a6;I	O,$29;SETLS	R9B;Q	R9B,O;U	a7;a6:X	O,O;a7:L	O,O;Z	a8;B	H,G;A	P,O;U	a9;a8:I	P,$95;V	aa;B	H,G;A	P,O;a9:A	J,P;n	R9B,(F)(P*1);w	J;U	ac;aa:L	K,K;V	ab;A	N,52a;A	J,56a;B	H,D;X	K,K;A$2,G;A$8554348,M;A	K,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),F;A	60a,D
B	m+0(FP),H
A	52a,N;A	56a,J;ab:B	H,G;A$1,K;ac:A	N,O;Q(F)(O*1),O;L	O,O;V	a3;U	a2;ad:B	M,D;B	Ty5(SB),G;R	Tsig(SB);ae:R	Tbnd(SB);AU	D,D

TEXT ·Fn10715(SB),$80-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;C-16(N),O;A	O,80(D);A	H,J;A(J)(F*1),P;L	M,M;V	a0;B$-2,T;U	a8;a0:A	P,T;Q(T)(F*1),Y;I	Y,$250;AG	a1;C	1(P),Y;A	Y,(F)(J*1);Q(T)(F*1),T;U	a8;a1:I	Y,$251;V	a2;C	1(P),Y;A	Y,(F)(J*1);B$-1,T;U	a8;a2:I	Y,$252;V	a4;I	M,$3;AC	a3;B$-2,T;U	a8;a3:C	3(P),Y;A	Y,(F)(J*1);C	1(P),Y;f(Y)(F*1),T;U	a8;a4:I	Y,$253;V	a6;I	M,$4;AC	a5;B$-2,T;U	a8;a5:C	4(P),Y;A	Y,(F)(J*1);C	1(P),Y;f(Y)(F*1),T;C	3(P),Y;Q(Y)(F*1),Y;AD$16,Y;ORQ	Y,T;U	a8;a6:I	M,$9;AC	a7;B$-2,T;U	a8;a7:C	9(P),T;A	T,(F)(J*1);C	1(P),T;A(F)(T*1),T;a8:
B	D,m+0(FP)
A	K,l0+8(FP)
A	N,60a;Aj	T,T;Z	ac;B	J,64a;L	M,M;Z	a9;A(J)(F*1),Y;j	Y,P;W	M,P;I	T,P;AG	ab;a9:k	T,$3;y	aa;A(J)(F*1),H;A	H,P;s	F,P;C	3(H),Y;C	2(H),c;W	T,H;AJ(P),P;Q(Y)(F*1),T;Q(c)(F*1),Y;A	H,(F)(J*1);U	ad;aa:X	K,K;A$2,G;A$8922278,M;A	K,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;V	ae;B	32(F),D;B	64a,G;A$0,(D)(G*1);U	ag;ab:X	K,K;A$2,G;A$8513877,M;A	K,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;V	ae;B	32(F),D;B	64a,G;A$0,(D)(G*1);U	ag;ac:X	T,T;X	Y,Y;X	P,P;ad:C-8(N),H;A	T,(F)(H*1);C-12(N),H;A	Y,(F)(H*1);A	O,H;A	P,(F)(H*1);X	K,K;A$8443290,G;A	O,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13852(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	af;ae:
d
af:B	32(F),G
A	l0+8(FP),K
A	K,H;A	D,(G)(H*1);W$4,D;A(D)(G*1),D;W$8,K;L$64,D;A$262,D;A$6,H;t	H,D;A	D,(G)(K*1);ag:A	60a,D;A	D,80(F)
d

TEXT ·Fn10869(SB),$112-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),J;A	96(D),P;A	J,T;j	P,J;I	J,$65536;AP	a0;R Hp32(SB);U	a9;a0:
B	D,m+0(FP)
A	T,92a;B	32(D),J;C-32(T),P;A	P,80(D);C	788(K),P;C	4(K),Y;A	K,c;C	136(K),F;C	20(G),K;A(K)(J*1),H;C	5(H),M;A	M,76a;A(P)(J*1),N;A	N,68a;A(Y)(J*1),P;A	P,64a;A(c)(J*1),Y;A	Y,72a;A(F)(J*1),O;A	O,60a;I	M,$32769;AC	a1;C	20(H),c;l$-16,c;A	T,F;j	c,T;W$-32,T;A	T,80(D);U	a2;a1:
A	G,l1+12(FP)
A	K,88a;A	M,K;B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),J
A	l1+12(FP),G
A	92a,F;A	88a,K;A	76a,M;A	68a,N;A	60a,O;A	64a,P;A	72a,Y;A	D,T
B	m+0(FP),D
a2:A	T,80a;C	14(G),c;Q(J)(c*1),c;I	c,$1;V	a3;C	4(T),c;n$2,(J)(c*1);A$1,c;U	a4;a3:A(J)(K*1),c;L	c,c;Z	a4;B	J,96a;A	c,84a;C	16(G),F;A(F)(J*1),G;C	4(T),K;A	c,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
B	m+0(FP),D
A	92a,F;A	76a,M;A	68a,N;A	60a,O;B	96a,J;A	64a,P;A	80a,T;A	72a,Y;A	84a,c;a4:C	8(Y),G;A(G)(J*1),G;W$52,G;s	G,J;E(J),J;B	64(D),G;k	G,J;y	a8;B	56(D),G;AD$4,J;B(G)(J*1),K;B	8(G)(J*1),J;A	P,G;B	Ty6(SB),P;k	K,P;V	a7;B(J),P;A	Y,K;A	T,M;A	c,H;B	J,F;q$-24;R	P;q$24
B	m+0(FP),J
I	40(J),$0;V	a6;A	76a,G;I	G,$32769;AE	a5;A	D,56a;B	J,D;A	80a,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a6;A	56a,D;B	G,J;a5:A	92a,G;A	G,80(J)
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d
a7:B	K,D;B	P,K;B	Ty5(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:U	a9

TEXT ·Fn10900(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;A	H,N;C-8(M),O;A	O,(F)(N*1);A$8805266,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;I	D,$-1;Z	a3;B	32(F),G;A	60a,H;W$-8,H;B(H)(G*1),K;B	F,D;B D,(g);B K,8a;R ·gcasmFwdFn13647(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a1;A	D,64a;B	G,D;B D,(g);R ·gcasmFwdFn11438(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a1;A	D,68a;B	32(G),F;C	16(D),N;A$18,(F)(N*1);C	8(D),N;B$0,(F)(N*1);A	D,N;B	N,72a;B$94489280513,O;B	O,(F)(N*1);C	38(D),N;n$0,(F)(N*1);B	·_consts+576(SB),N;B(N)(F*1),N;C	20(D),O;B	N,(F)(O*1);B	·_consts+584(SB),N;B(N)(F*1),N;C	28(D),O;B	N,(F)(O*1);B	·_consts+592(SB),N;f(F)(N*1),N;C	36(D),O;AS	N,(F)(O*1);A	D,K;A$1,M;A$16,H;B	G,D;A	64a,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn13409(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;B	32(F),G
A	l1+12(FP),H
W$8,H;A	68a,K;C	4(K),M;L	D,D;A$3,N;A$2,O;t	O,N;A	N,(G)(H*1);Q(M)(G*1),H;AA$6,H;AE	a0;B	72a,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;V	a0;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),G;B	D,F;a0:A	64a,K;C	4(K),H;Q(G)(H*1),H;AA$6,H;AE	a3;A	K,H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;V	a3;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a2;a1:
d
a2:B	G,F;a3:A	60a,D;A	D,80(F)
d

TEXT ·Fn10956(SB),$48-8
S
B m+0(FP),D
B	32(D),G;B	·_consts+600(SB),F;Q(G)(F*1),F;AA$4,F;AC	a4;B D,(g);R ·gcasmFwdFn10957(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),G;B	·_consts+616(SB),F;B$0,(G)(F*1);B	·_consts+624(SB),F;X$1048576,(G)(F*1);B	·_consts+632(SB),F;A(G)(F*1),F;L	F,F;Z	a3;B	·_consts+640(SB),H;A(G)(H*1),H;L	H,H;AI	a0;X	F,F;U	a1;a0:B	·_consts+648(SB),M;A(G)(M*1),M;AH	H;AK	M,H;W	H,F;a1:L	F,F;V	a8;U	a3;a2:
d
a3:A$28086616,K;B D,(g);A K,8a;R ·gcasmFwdFn13757(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),G;a4:B	·_consts+608(SB),F;A(F)(G*1),K;L	K,K;Z	a7;C	4(K),F;A(F)(G*1),F;AA$6,F;AE	a6;A	K,H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;V	a6;AA$7,F;AC	a5;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;U	a6;a5:B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),G;a6:s	·_consts+608(SB),G;A$0,(G);a7:
d
a8:B	·_consts+640(SB),H;AH(G)(H*1);B	·_consts+616(SB),H;A$0,(G)(H*1);A	F,F;A(G)(F*1),K;L	K,K;Z	a9;A	K,36a;A$0,(G)(F*1);B D,(g);A K,8a;R ·gcasmFwdFn10958(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A	36a,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),G;a9:B	·_consts+640(SB),F;A(G)(F*1),F;L	F,F;AI	aa;X	F,F;U	ab;aa:B	·_consts+632(SB),H;B	·_consts+648(SB),M;A(G)(M*1),M;AH	F;AK	M,F;W(G)(H*1),F;ab:L	F,F;V	a8;U	a3

TEXT ·Fn10986(SB),$104-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-48(M),H;A	H,80(D);C-4(M),N;A	N,92a;A$0,(F)(N*1);C-16(M),N;A	N,88a;B$0,(F)(N*1);C-24(M),N;A	N,84a;B$112,(F)(N*1);C	28(K),N;A(N)(F*1),K;A	H,N;C-4(M),O;A	O,(F)(N*1);C-44(M),N;C-16(M),O;A	O,(F)(N*1);C-40(M),N;C-24(M),O;A	O,(F)(N*1);A$8792746,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;I	D,$-1;Z	a8;B	32(F),O;A	88a,J;B(O)(J*1),P;Aj	P,P;AP	a0;B$0,(O)(J*1);X	P,P;a0:A	92a,J;A(J)(O*1),K;A	84a,J;A(J)(O*1),N;L	K,K;Z	a1;B	F,D;B	P,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn10977(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;U	a2;a1:B	F,D;A$23672256,K;A$22,G;A$8496,M;B	P,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn10974(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a4;a2:A	D,80a;A	D,K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn10975(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;L	D,D;Z	a6;A	80a,K;L	K,K;Z	a3;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn10958(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A	80a,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	D,G;a3:B	G,D;A$8786758,K;A$8,G;A$8670720,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
d
a5:B	32(F),D;A$2,G;U	a7;a6:B	32(G),D;B	G,F;A$3,G;a7:
A	l1+12(FP),K
W$8,K;A	G,(D)(K*1);a8:A	76a,D;A	D,80(F)
d

TEXT ·Fn11095(SB),$128-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;AA$6,M;AE	ac
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
C	20(K),H;A(F)(H*1),H;B	H,104a;A(H)(F*1),K;E	G,G;B	G,96a;B D,(g);A K,8a;B G,16a;R ·gcasmFwdFn13327(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	a0;X	M,M;U	a1;a0:A	D,M;A(M)(H*1),M;a1:L	M,M;V	ab;B	104a,M;A(M)(H*1),M;A	M,76a;A	80(F),N;A	N,72a;C-16(N),O;A	O,84a;A	O,80(F);C	56(M),J;A	J,92a;Q(J)(H*1),H;I	H,$1;V	a2;B	F,D;A$20,K;B D,(g);A K,8a;R ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	a3;C-4(D),H;A	H,H;Q(H)(F*1),H;L$3,H;Z	a3;A	D,80a;B	F,112a;A	D,K;A$20,M;B	G,D;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);A	80a,D
B	m+0(FP),G
B	112a,F;U	a3;a2:B	F,D;A$1,K;A$20,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11470(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),H;B	F,G;B	H,F;a3:L	D,D;Z	a8;A	D,88a;C	12(D),H;n$1,(F)(H*1);A	D,H
A	l1+12(FP),N
A	N,(F)(H*1);C	16(D),H;A$0,(F)(H*1);C	4(D),H;B$0,(F)(H*1);A	72a,H;W$-8,H;A$13,(F)(H*1);A	84a,M;A	M,H;A	D,(F)(H*1);B	G,D;A	76a,K;B	96a,G;B D,(g);A K,8a;B G,16a;A M,24a;R ·gcasmFwdFn13297(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),G;L	D,D;Z	a4;A	88a,D;B	G,K;B	F,G;B	K,F;U	a9;a4:A	92a,H;Q(H)(G*1),G;I	G,$1;V	a5;B	F,D;A	88a,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;U	a8;a5:B	F,D;A	88a,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a7;a6:X	D,D
A D,r0+24(FP)
d
a7:B	32(G),F;a8:X	D,D;a9:A	72a,K;A	K,80(G);L	D,D;V	aa
A	l0+8(FP),G
W$8,G;A$2,(F)(G*1);A$-1,D
A D,r0+24(FP)
d
aa:C	8(D),G
A	l3+20(FP),K
A	K,(F)(G*1);C	4(D),G
A	l2+16(FP),K
A	K,(F)(G*1);X	D,D
A D,r0+24(FP)
d
ab:
A	l0+8(FP),G
W$8,G;A$4,(H)(G*1);A$-1,D
A D,r0+24(FP)
d
ac:C	8(K),G;A$11,(F)(G*1);A$-1,D
A D,r0+24(FP)
d

TEXT ·Fn11185(SB),$72-8
S
B m+0(FP),D
B	32(D),F;A	80(D),H;A	H,52a;C-16(H),N;A	N,80(D);B	·_consts+656(SB),O;A(F)(O*1),O;I	O,$1000;AC	a4;I	O,$7;AG	a0;C(O)(O*2),G;z$2,G;W$28009988,G;U	a3;a0:B	·_consts+680(SB),M;C-8(O),N;B	·_consts+688(SB),J;A(F)(J*1),J;A(F)(M*1),K;I	J,N;y	a1;A	O,G;U	a2;a1:A	O,60a;C(J)(J*1),F;L	J,J;A$8,H;t	F,H;A	H,56a;C(H)(H*2),G;z$2,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),G;B	·_consts+688(SB),H;A	56a,M;A	M,(G)(H*1);B	·_consts+680(SB),H;A	D,(G)(H*1);B	·_consts+656(SB),H;A(G)(H*1),O;A	52a,H;A	D,K;B	F,D;B	G,F;A	60a,G;a2:C(G)(G*2),M;C(K)(M*4),G;C-96(G),G;a3:C	8(G),K;A$0,(F)(K*1);A	G,K;B$0,(F)(K*1);B	·_consts+672(SB),K;A	G,(F)(K*1);B	·_consts+656(SB),G;C	1(O),K;A	K,(F)(G*1);U	a5;a4:A	N,J;A	O,(F)(J*1);X	K,K;A$2,G;A$8739785,M;A	N,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),D;s	·_consts+664(SB),D;w(D);B	F,D;A	52a,H;a5:A	H,80(D)
d
a6:
d

TEXT ·Fn11205(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AV	AL,(D);L	M,M;Z	a0;A$168,K;B D,(g);A K,8a;R ·gcasmFwdFn11413(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ah;B	32(G),F
A	l2+16(FP),H
L	H,H;U	a1;a0:B D,(g);R ·gcasmFwdFn11447(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	ah;B	32(G),F
A	l2+16(FP),H
L	H,H;a1:A	D,60a;B	F,64a;AO	DL;n	DL,59a;C	8(D),K;B	G,D;X	G,G;A$160,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);A	60a,K;C	80(K),F;Q	59a,H;Q	SIB,H;B	64a,N;AS	H,(N)(F*1);C	4(K),F
A	l1+12(FP),H
A	H,(N)(F*1);A	K,F
A	l0+8(FP),H
A	H,(N)(F*1);B	·_consts+696(SB),F;A(N)(F*1),F;C	152(K),H;A	F,(N)(H*1);C	48(K),F;A	K,(N)(F*1);C	24(K),F;A	K,(N)(F*1);B	·_consts+704(SB),F;Q(N)(F*1),F;I	F,$1;V	a2;C	100(K),F;A$4,(N)(F*1)
A	l2+16(FP),F
L	F,F;U	a3;a2:
A	l2+16(FP),F
L	F,F;a3:Z	a4
B	m+0(FP),D
A	F,K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;s	·_consts+712(SB),F;A(F),H
A	l2+16(FP),K
A	60a,M;A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn13514(SB);E 24a,D
B	m+0(FP),G
I	40(G),$0;V	ah;L	D,D;Z	ai;B	32(G),F
A	l2+16(FP),H
L	H,H;A	60a,K;B	F,N;a4:Z	a5;A$27830728,D;U	a6;a5:A$27830724,D;a6:A	D,F;A(N)(F*1),G
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn13502(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ah;B	32(F),G;A	60a,H;C	104(H),M;A	D,(G)(M*1);C	82(H),M
A	l3+20(FP),N
A	M,O;X	N,M;L$3,M;Z	a7;A$15,D;U	al;a7:L$3,N;V	a8;A$15,D;U	ag;a8:A	N,M;Q(M)(G*1),M;A	O,J;n	DIB,(G)(J*1);L	M,M;V	a9;A$15,D;U	an;a9:C	1(N),M;C	83(H),O;L$3,M;V	aa;A	M,N;A$14,D;U	ag;aa:A	M,J;Q(J)(G*1),J;A	O,P;n	R10B,(G)(P*1);L	J,J;V	ab;A	M,N;A$14,D;U	an;ab:C	2(N),M;C	84(H),O;L$3,M;V	ac;A	M,N;A$13,D;U	ag;ac:A	M,J;Q(J)(G*1),J;A	O,P;n	R10B,(G)(P*1);L	J,J;V	ad;A	M,N;A$13,D;U	an;ad:C	3(N),M;C	85(H),O;L$3,M;V	ae;A	M,N;A$12,D;U	ag;ae:A	M,J;Q(J)(G*1),J;A	O,P;n	R10B,(G)(P*1);L	J,J;V	af;A	M,N;A$12,D;U	an;af:C	86(H),O;C	4(N),M;A	M,N;A$11,D;ag:A	N,M;Q(M)(G*1),M;L	M,M;Z	al;U	ak;ah:X	D,D
A D,r0+24(FP)
d
ai:B	G,D;A	60a,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB);X	D,D
A D,r0+24(FP)
d
aj:A	M,D;ak:A	N,M;A(M)(G*1),M;C-16843008(M),J;AT	J;AF	M,J;l$-2139062144,J;I	J,$-2139062144;V	an;A	O,J;A	M,(G)(J*1);C-4(D),M;W$4,O;W$4,N;I	M,$3;AG	aj;A	M,D;al:L	D,D;V	an;U	ao;am:AH	D;A	M,O;an:A	N,M;Q(M)(G*1),M;A	O,J;n	DIB,(G)(J*1);L	M,M;Z	ao;C	1(O),M;w	N;I	D,$1;V	am;A	M,O;ao:A	O,H;n$0,(G)(H*1);B	F,D;A	N,K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),G;A	60a,D;C	156(D),F;A$0,(G)(F*1);C	128(D),F;A$0,(G)(F*1);C	116(D),F;A$0,(G)(F*1);C	108(D),F;B$0,(G)(F*1);C	72(D),F;A$0,(G)(F*1);C	56(D),F;B$0,(G)(F*1)
A D,r0+24(FP)
d

TEXT ·Fn11521(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,O;j	N,H;I	H,$65536;AP	a0;R Hp32(SB);U	af;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	O,60a;B	32(D),H;C-16(O),N;A	N,80(D);C	8(K),J;Q(J)(H*1),P;I	P,$5;AG	a5;I	P,$1;V	a2;A	J,56a;A$8850815,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11522(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	a1;B	F,D;A	60a,O;X	K,K;U	ac;a1:B	32(F),G;A	56a,H;Q(H)(G*1),H;I	H,$6;Z	a3;B	F,D
A	l0+8(FP),K
a2:B D,(g);A K,8a;R ·gcasmFwdFn13646(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F;B	F,D;B	G,F;B	D,G;a3:B	·_consts+256(SB),K;A(G)(K*1),K;L	K,K;Z	a4;B	F,D;A	60a,O;X	K,K;U	ac;a4:
A	l0+8(FP),K
A	K,K;A(G)(K*1),G;B	F,D;A	60a,O;A	G,K;U	ac;a5:I	P,$8;Z	a6;X	K,K;U	ac;a6:A	K,J;A(J)(H*1),P;C	20(P),T;A(T)(H*1),T;W$72,T;s	T,H;E(H),H;B	64(D),T;k	T,H;y	ae;B	56(D),T;AD$4,H;B(T)(H*1),Y;B	8(T)(H*1),F;B	Ty7(SB),H;k	Y,H;V	ad;A	N,48a;B	J,64a;A	P,52a;B(F),H;A	P,K;A	N,G;A$6,M;q$-24;R	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a9;L	D,D;Z	a7;B	H,D;A	60a,O;X	K,K;U	ac;a7:B	32(H),G;A	52a,K;A	K,F;A(F)(G*1),M;C-1(M),N;A	N,(G)(F*1);I	M,$1;Z	a8;C	4(K),F;A(F)(G*1),F;L$-1008,F;V	ab;B	H,D;B D,(g);A K,8a;R ·gcasmFwdFn13207(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F;B	G,H;B	F,G;U	ab;a8:B	H,D;B D,(g);A K,8a;R ·gcasmFwdFn13596(SB)
B	m+0(FP),G
I	40(G),$0;Z	aa;a9:X	D,D
A D,r0+16(FP)
d
aa:B	32(G),F;B	G,H;B	F,G;ab:A	60a,F;C-12(F),K;B(G)(K*1),K
A	l0+8(FP),M
W$4,M;B	K,(G)(M*1);A	48a,K;A	K,K;A(G)(K*1),K;B	64a,M;A	K,(G)(M*1);B	H,D;A	F,O;ac:A	O,80(D);A	K,D
A D,r0+16(FP)
d
ad:B	Y,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ae:R	Tbnd(SB);af:U	af

TEXT ·Fn11539(SB),$72-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;C-32(F),N;B	32(D),O;A	N,80(D);L	G,G;Z	a2;B	·_consts+720(SB),J;A(O)(J*1),J;W$12,J;A(O)(J*1),J;W$12,J;A(O)(J*1),J;L	J,J;Z	a2;C	8(G),J;Q(O)(J*1),J;I	J,$8;V	a2;C	4(H),J;A	H,P;C-4(F),T;A	J,(O)(T*1);A(O)(P*1),J;C	8(H),P;A	P,(O)(T*1);A	G,(O)(J*1);C	4(H),J;A(J)(O*1),J;C	1(M),P;L	J,J;Z	a3;A	G,T;A(T)(O*1),T;W$16,T;A(T)(O*1),T;I	T,J;Z	a3;C	16(J),Y;Q(O)(Y*1),Y;AA$0,Y;AC	a1;C	312(T),Y;A(Y)(O*1),Y;L	Y,Y;Z	a0;C	328(T),c;A(c)(O*1),c;AH	Y;U	am;a0:X	Y,Y;U	a7;a1:A	T,G;U	a5;a2:C-4(F),N;A	H,(O)(N*1);A	M,P;a3:A	F,60a;C-4(F),M;A	P,G;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11535(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;A	60a,G;A	G,80(F)
A D,r0+24(FP)
d
a4:X	D,D
A D,r0+24(FP)
d
a5:W$8,T;A(T)(O*1),T;I	T,J;AR	R13B;Q	R13B,Y;Z	a6;L	T,T;V	a5;a6:A	G,T;a7:L	Y,Y;V	a3;C	4(T),H;B	·_consts+720(SB),P;A(O)(P*1),P;A(H)(O*1),H;L	P,P;V	a8;X	T,T;U	ad;a8:C	12(P),T;A(O)(T*1),T;A	T,Y;Q(O)(Y*1),Y;I	Y,$1;Z	aa;A	P,c;A(O)(c*1),c;C	24(c),G;Q(O)(G*1),G;l$252,G;I	G,$204;V	a9;B	·_consts+728(SB),G;A(O)(G*1),G;W$16,c;A(O)(c*1),c;C(G)(c*4),c;A	c,c;A(O)(c*1),T;A	T,c;Q(O)(c*1),Y;a9:I	Y,$1;V	ab;aa:W$8,T;A(T)(O*1),T;W$20,T;U	ad;ab:I	Y,$2;V	ac;W$8,T;A(T)(O*1),T;C	20(T),Y;L	T,T;A$8749315,T;t	Y,T;U	ad;ac:X	T,T;ad:W$4,J;A(J)(O*1),J;L	P,P;V	ae;X	P,P;U	aj;ae:C	12(P),Y;A(O)(Y*1),Y;A	Y,c;Q(O)(c*1),c;I	c,$1;Z	ag;A	P,P;A(O)(P*1),P;C	24(P),G;Q(O)(G*1),G;l$252,G;I	G,$204;V	af;B	·_consts+728(SB),G;A(O)(G*1),G;W$16,P;A(O)(P*1),P;C(G)(P*4),P;A	P,P;A(O)(P*1),Y;A	Y,P;Q(O)(P*1),c;af:I	c,$1;V	ah;ag:C	8(Y),P;A(P)(O*1),P;W$20,P;U	aj;ah:I	c,$2;V	ai;C	8(Y),P;A(P)(O*1),P;C	20(P),Y;L	P,P;A$8749315,P;t	Y,P;U	aj;ai:X	P,P;aj:C-20(F),Y;A	P,(O)(Y*1);C-24(F),P;A	J,(O)(P*1);W$-28,F;A	T,(O)(F*1);A	N,F;A	H,(O)(F*1);A$16,K;A$9553073,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;R Hp32(SB);ak:AU	D,D;U	ak;al:W$4,c;AH	Y;am:A	c,G;A(O)(G*1),G;I	G,J;AR	CL;Q	CL,G;Z	an;L	Y,Y;V	al;A	G,Y;A	T,G;U	a6;an:A	G,Y;A	T,G;U	a6

TEXT ·Fn11590(SB),$64-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;A	N,52a;C-64(N),O;A	O,80(D);C	20(M),J;A(F)(J*1),J;I	J,K;V	a1;L	K,K;Z	a6;A	M,J;A(F)(J*1),J;L$768,J;V	a0;I	K,$1;Z	a6;L$3072,J;Z	a6;a0:C	4(G),J;A(F)(J*1),J;C	8(M),P;A(F)(P*1),P;W$-60,N;A	P,(F)(N*1);A	O,N;A	J,(F)(N*1);A	H,K;A$8989767,G;A	O,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;B	F,D;A	52a,N;U	a6;a1:C	8(M),O;C	4(G),J;A(F)(O*1),O;A(F)(J*1),J;L	K,K;Z	a3;I	K,$1;V	a2;C-12(N),P;A	O,(F)(P*1);C-16(N),O;A	J,(F)(O*1);C-16(N),M;A	H,K;A$8487661,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;B	F,D;A	52a,N;U	a6;a2:C-40(N),P;A$2,(F)(P*1);C-44(N),P;A	O,(F)(P*1);C-48(N),O;A	J,(F)(O*1);C-48(N),M;A	H,K;A$8536396,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;B	F,D;A	52a,N;U	a6;a3:C-28(N),P;A	O,(F)(P*1);C-32(N),O;A	J,(F)(O*1);C-32(N),M;A	H,K;A$8537008,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
d
a5:B	F,D;A	52a,N;a6:A	N,80(D)
d

TEXT ·Fn11741(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C-4(M),N;A	N,68a;A$0,(F)(N*1);C	28(K),N;A(N)(F*1),K;A	H,N;C-4(M),O;A	O,(F)(N*1);A$8696621,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;I	D,$-1;Z	a3;B	32(F),H;A	68a,N;A(N)(H*1),N;L	N,N;V	a0;B	·_consts+720(SB),N;A(N)(H*1),N;L	N,N;V	a8;U	a4;a0:A	N,D;A(D)(H*1),D;W$16,D;A(D)(H*1),D;W$4,D;A(H)(D*1),D
A	l1+12(FP),G
A	G,K;A	D,(H)(K*1);C	4(D),K;Q(K)(H*1),K;AA$6,K;AC	a1;C	8(G),D;A$6,(H)(D*1);U	a3;a1:A	D,D;w(H)(D*1);C	8(G),D;A$262,(H)(D*1);U	a3;a2:
d
a3:A	60a,D;A	D,80(F)
d
a4:X	D,D;a5:L	D,D;Z	a7;A	D,64a;B	F,D;A$8192,K;A$9041897,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),D;B	·_consts+256(SB),G;A(D)(G*1),G;L	G,G;V	a3;A	64a,G;W$4,G;A(G)(D*1),G
A	l1+12(FP),K
A	K,H;A	G,(D)(H*1);C	4(G),H;Q(H)(D*1),H;AA$6,H;AE	a6;A	G,G;w(D)(G*1);C	8(K),G;A$262,(D)(G*1);U	a3;a6:C	8(K),G;A$6,(D)(G*1);U	a3;a7:B	F,D;X	K,K;A$8548889,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;U	a3;a8:C	12(N),O;A(O)(H*1),O;L	O,O;Z	a9;C	12(O),J;A	O,O;Q(O)(H*1),O;A(J)(H*1),J;I	O,$1;V	ab;L	J,J;V	aa;a9:W$32,N;A(N)(H*1),N;L	N,N;V	a8;U	a4;aa:A	J,D;U	a5;ab:A	J,D;U	a5

TEXT ·Fn11790(SB),$136-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),T;C	27(K),Y;Q(Y)(F*1),Y;A(T)(F*1),N;AA$3,Y;AC	a0;C	44(K),T;A(T)(F*1),T;U	a1;a0:X	T,T;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
C	12(K),Y;A	Y,116a;C	16(K),c;A(c)(F*1),c;C	204(c),H;C	208(c),M;C	54(c),O;Q(O)(F*1),O;C	48(K),J;A(Y)(F*1),P;A	P,96a;W$48,c;A(H)(F*1),H;A(M)(F*1),M;L	N,N;A$0,F;t	J,F;AA$2,O;AC	a3;A	N,108a;A	c,92a;A	H,88a;A	M,84a;A	T,104a;A	F,100a;B D,(g);R ·gcasmFwdFn11446(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a5;A	D,112a;B	32(G),F;B	F,120a;A	D,K;A$156,M;B	G,D;A	92a,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	112a,F;C	8(F),H;B	120a,N;A(H)(N*1),H;C	4(H),O;Q(O)(N*1),O;AA$6,O;AC	a2
B	m+0(FP),D
A	l1+12(FP),G
A	100a,F;A	88a,H;A	84a,M;A	108a,N;A	104a,T;A	112a,c;U	a3;a2:A	H,T;w(N)(T*1)
B	m+0(FP),D
A	l1+12(FP),G
A	100a,F;A	88a,H;A	84a,M;A	108a,N;A	104a,T;A	112a,c;a3:A	c,K;A	F,O;A	T,J;X	P,P;A	G,F;A	H,G;A	F,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;A P,36a;R ·gcasmFwdFn12023(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn12748(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	96a,K;C	8(K),F;A(F)(G*1),F;C	4(F),H;Q(H)(G*1),H;AA$6,H;AE	a4;A	F,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;V	a4;A	F,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A	96a,K;a4:B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:
d
a6:B	32(G),D;A	116a,G;A$0,(D)(G*1)
d

TEXT ·Fn12112(SB),$48-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;AP	a0;R Hp32(SB);U	ac;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+736(SB),M;n$0,(H)(M*1);A	K,M;A	G,(H)(M*1);B	·_consts+744(SB),N;Q(N)(H*1),N;I	N,$1;Z	a7;B	·_consts+752(SB),N;A(N)(H*1),N;L	N,N;V	a5;B	·_consts+760(SB),M;A(M)(H*1),H;L	H,H;Z	a6;B	64(D),M;E	H,H;k	M,H;y	ab;B	56(D),M;AD$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;k	N,H;V	aa;B(F),G;q$-8;R	G;q$8
B	m+0(FP),G
I	40(G),$0;V	a8;B	32(G),F;B	·_consts+256(SB),K;A(K)(F*1),K;L	K,K;Z	a4;B	·_consts+768(SB),K;A(K)(F*1),K;L	K,K;Z	a4;C	27(K),H;Q(H)(F*1),H;L$6,H;Z	a4;C	24(K),H;Q(H)(F*1),H;C-54(H),M;I	M,$18;AG	a1;E	M,M;B	G,D;B	M,G;A$1,N;z	G,N;L$262147,N;Z	a2;B	D,G;U	a4;a1:B	G,D;a2:I	H,$147;V	a3;B	D,G;U	a4;a3:B	·_consts+720(SB),G;A(F)(G*1),G;W$12,K;W(F)(K*1),G;W$8,G;A$0,(F)(G*1);B	D,G;a4:B	·_consts+720(SB),K;A(F)(K*1),K;A(K)(F*1),F;AF$1,F;B	G,D;A	F,G;U	a6;a5:B	M,32a;B D,(g);R ·gcasmFwdFn11491(SB)
B	m+0(FP),G
I	40(G),$0;V	a8;B	32(G),F;B	32a,K;A(K)(F*1),F;B	G,D;A	F,G;a6:W$32,80(D);A	G,D
A D,r0+16(FP)
d
a7:B D,(g);R ·gcasmFwdFn12022(SB)
B	m+0(FP),G
I	40(G),$0;V	a8;R Hp32(SB);U	a9;a8:X	D,D
A D,r0+16(FP)
d
a9:U	a9;aa:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn12403(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	4(G),N;A(N)(F*1),O;C(O)(K*1),J;C	8(J),J;A	J,J;Q(J)(F*1),J;W	K,O;I	J,$12;V	a0;A	O,J;A(J)(F*1),O;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,60a;A	K,J;B	J,64a;A	G,(F)(J*1);C	8(O),P;Q(P)(F*1),P;I	P,$10;Z	a1;A	O,P;U	a2;a1:A	O,O;A(O)(F*1),O;C	24(O),P;A(F)(P*1),F;C	8(O),P;L	F,F;V	a3;a2:A	P,56a;A	P,K;B D,(g);A K,8a;R ·gcasmFwdFn13702(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	56a,F;U	a4;a3:A	P,52a;A	G,M;A	K,H;A	O,K;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn13169(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	52a,F;a4:
A	l1+12(FP),H
C	27(H),M;Q(M)(G*1),M;L	M,M;V	a5
A	l0+8(FP),O
U	a6;a5:A	F,M;A(G)(M*1),M;C	4(F),N;A(N)(G*1),N;W$12,H;A(H)(G*1),H
A	l0+8(FP),O
C(H)(O*1),J;W$8,F;A(G)(F*1),F;C(H)(O*1),P;C	8(P),P;A	P,P;A	F,(G)(P*1);C(O)(H*1),H;C	4(H),H;A	H,H;A	N,(G)(H*1);A	J,H;A	M,(G)(H*1);L$65280,F;Z	a6;A	M,F;w(G)(F*1);a6:A	60a,F;A(G)(F*1),F;C(O)(F*1),H;C	9(H),H;A	H,H;Q(G)(H*1),H;W	O,F;L	H,H;Z	a9;A	F,F;A(G)(F*1),H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;V	a9;A(G)(F*1),K;B D,(g);A K,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:X	D,D
A D,r0+16(FP)
d
a8:B	32(G),G;a9:B	64a,F;A(G)(F*1),D;W$28,D
A D,r0+16(FP)
d

TEXT ·Fn12409(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	4(G),N;A(N)(F*1),O;C(O)(K*1),J;C	8(J),J;A	J,J;Q(J)(F*1),J;W	K,O;I	J,$12;V	a0;A	O,J;A(J)(F*1),O;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,60a;A	K,J;B	J,64a;A	G,(F)(J*1);C	8(O),P;Q(P)(F*1),P;I	P,$10;Z	a1;A	O,P;U	a2;a1:A	O,O;A(O)(F*1),O;C	24(O),P;A(F)(P*1),F;C	8(O),P;L	F,F;V	a3;a2:A	P,56a;A	P,K;B D,(g);A K,8a;R ·gcasmFwdFn13704(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	56a,F;U	a4;a3:A	P,52a;A	G,M;A	K,H;A	O,K;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn13169(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	52a,F;a4:
A	l1+12(FP),H
C	27(H),M;Q(M)(G*1),M;L	M,M;V	a5
A	l0+8(FP),O
U	a6;a5:A	F,M;A(G)(M*1),M;C	4(F),N;A(N)(G*1),N;W$12,H;A(H)(G*1),H
A	l0+8(FP),O
C(H)(O*1),J;W$8,F;A(G)(F*1),F;C(H)(O*1),P;C	8(P),P;A	P,P;A	F,(G)(P*1);C(O)(H*1),H;C	4(H),H;A	H,H;A	N,(G)(H*1);A	J,H;A	M,(G)(H*1);L$65280,F;Z	a6;A	M,F;w(G)(F*1);a6:A	60a,F;A(G)(F*1),F;C(O)(F*1),H;C	9(H),H;A	H,H;Q(G)(H*1),H;W	O,F;L	H,H;Z	a9;A	F,F;A(G)(F*1),H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;V	a9;A(G)(F*1),K;B D,(g);A K,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:X	D,D
A D,r0+16(FP)
d
a8:B	32(G),G;a9:B	64a,F;A(G)(F*1),D;W$28,D
A D,r0+16(FP)
d

TEXT ·Fn1264(SB),$64-12
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;AP	a0;R Hp32(SB);U	ab;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	44(K),M;A(M)(H*1),N;L	N,N;Z	a1;W$12,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	aa;B	56(D),N;AD$4,H;B(N)(H*1),O;B	8(N)(H*1),F;B	Ty2(SB),H;k	O,H;V	a9;A	M,52a;B(F),G;q$-24;R	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H;A	52a,F;A$0,(H)(F*1)
A	l0+8(FP),K
a1:C	4(K),F;A(F)(H*1),M;C	4(M),N;Q(N)(H*1),N;AA$6,N;AE	a3;C	40(K),N;A	M,O;A(O)(H*1),J;C-1(J),P;A(H)(N*1),N;A	P,(H)(O*1);I	J,$1;V	a3;A	F,52a;AA$5,N;AC	a2;A	M,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;A	52a,F
A	l0+8(FP),K
U	a3;a2:A	M,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H;A	52a,F
A	l0+8(FP),K
a3:A$0,(H)(F*1);C	12(K),F;A(H)(F*1),F;L	F,F;Z	a4;C	48(K),M;A(H)(M*1),M;I	M,F;Z	a4;C	40(K),M;A(H)(M*1),H;L$32,H;A$11,G;A$19,H;t	H,G;A	F,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11207(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H
A	l0+8(FP),K
a4:C	48(K),F;A(H)(F*1),F;L	F,F;Z	a5;C	40(K),M;A(H)(M*1),H;L$32,H;A$11,G;A$19,H;t	H,G;A	F,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11207(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H
A	l0+8(FP),K
a5:C	40(K),G;Q(H)(G*1),G;AA$5,G;AC	a6;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),G
U	a8;a6:B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:
d
a8:W$32,80(G)
d
a9:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:U	ab

TEXT ·Fn12986(SB),$56-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	4(G),H;A(H)(F*1),H;C	8(H),M;Q(M)(F*1),M;I	M,$4;Z	a1;I	M,$10;V	a0;A	H,N;A(N)(F*1),H;C	16(H),N;Q(N)(F*1),M;W$8,H;a0:Q	DIB,M;I	M,$4;V	a4;a1:C	8(G),M;A(F)(M*1),M;A(M)(F*1),M;A	H,H;C	8(M),N;Q(N)(F*1),N;B(F)(H*1),H;AA$2,N;AE	a2;C	16(M),N;A(F)(N*1),N;W$12,M;A(M)(F*1),M;AF	H,M;C(N)(M*4),M;A	M,M;A(M)(F*1),M;I	M,$-1;V	ac;X	H,H;U	a5;a2:C	20(M),N;A(F)(N*1),N;k	H,N;AC	a3;W$16,M;z$4,H;W(F)(M*1),H;C	8(H),M;Q(M)(F*1),M;L	M,M;V	a5;a3:X	H,H;U	a5;a4:C	28(G),D
A D,r0+16(FP)
d
a5:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
B	·_consts+776(SB),M;A(F)(M*1),N;C-1(N),O;L	H,H;Z	a7;A	O,(F)(M*1);A	H,H;A(H)(F*1),H;I	N,$1;V	a6;A	H,44a;B	·_consts+776(SB),G;A$65536,(F)(G*1);B	120(D),G;B	128(D),F;B	712(G),G;B	D,K;B	F,D;q$-24;R	G;q$24
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),K
A	44a,H;a6:s	·_consts+736(SB),F;Q(F),F;W	G,H;I	F,$1;Z	a9;U	aa;a7:A	O,(F)(M*1);C	16(G),H;A(H)(F*1),H;I	N,$1;V	a8;A	H,40a;B	·_consts+776(SB),G;A$65536,(F)(G*1);B	120(D),G;B	128(D),F;B	712(G),G;B	D,K;B	F,D;q$-24;R	G;q$24
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),K
A	40a,H;a8:s	·_consts+736(SB),F;Q(F),F;W	G,H;I	F,$1;V	aa;a9:A	H,G;B D,(g);A K,8a;A G,12a;R ·Fn12112(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ab;A	D,H;aa:A	H,D
A D,r0+16(FP)
d
ab:X	D,D
A D,r0+16(FP)
d
ac:C(M)(N*1),O;C	16(O),O;A	O,O;B(F)(O*1),O;C(M)(N*1),J;k	O,H;V	ad;C(M)(N*1),O;C	24(O),O;A	O,O;A(F)(O*1),O;L	O,O;Z	ae;ad:C(M)(N*1),M;C	12(M),M;A	M,M;A(M)(F*1),M;I	M,$-1;V	ac;X	H,H;U	a5;ae:A	J,H;U	a5

TEXT ·Fn13029(SB),$72-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	12(K),H;A(H)(F*1),H;W$72,H;A(H)(F*1),H;AA$0,H;AC	a0;B	·_consts+272(SB),M;A(M)(F*1),M;W	H,M;A	M,M;A(M)(F*1),H;a0:L	H,H;Z	a7;W$16,H;A(H)(F*1),H;C	16(G),M;W(F)(M*1),H;C	8(H),M;Q(F)(M*1),M;I	M,$1;Z	a6
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,52a;C	4(G),H;A(H)(F*1),H;A	H,40a;A	K,M;B	M,56a;A	G,(F)(M*1);W	H,K;A	K,48a;B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;A	52a,H;A	H,H;A(F)(H*1),M;w(F)(M*1);A(H)(F*1),H;A	40a,M
A	l0+8(FP),K
C(K)(M*1),M;C	8(M),M;A	M,M;A$778,(F)(M*1);A	48a,M;A	M,M;A	H,(F)(M*1);B	·_consts+256(SB),H;A(F)(H*1),H;L	H,H;V	a5;B	·_consts+776(SB),H;A(F)(H*1),M;C-1(M),N;A	N,(F)(H*1)
A	l1+12(FP),H
W$8,H;A(H)(F*1),G;I	M,$1;V	a1;A	G,44a;B	·_consts+776(SB),G;A$65536,(F)(G*1);B	120(D),G;B	128(D),F;B	712(G),G;B	D,K;B	F,D;q$-24;R	G;q$24
B	m+0(FP),D
B	32(D),F;A	44a,G
A	l0+8(FP),K
a1:s	·_consts+736(SB),F;Q(F),F;I	F,$1;V	a4;B D,(g);A K,8a;A G,12a;R ·Fn12112(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:A	D,G;a4:A	G,D
A D,r0+16(FP)
d
a5:B	56a,G;A(G)(F*1),D
A D,r0+16(FP)
d
a6:C	28(G),D
A D,r0+16(FP)
d
a7:C	28(G),D
A D,r0+16(FP)
d

TEXT ·Fn13199(SB),$64-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,52a;C-16(M),H;A	H,80(D);C	28(K),N;A(F)(N*1),N;L	N,N;V	a9;C	16(K),N;A(N)(F*1),N;C	72(N),O;A(O)(F*1),O;I	O,$3;Z	a1;L	O,O;Z	a0;A$9053982,G;U	a3;a0:A$9034141,G;U	a3;a1:C	48(N),O;Q(O)(F*1),O;AA$0,O;AC	a2;A$8715522,G;U	a3;a2:AA$1,O;AC	a4;A$8647150,G;a3:A	H,N;A	G,(F)(N*1);B	·_consts+784(SB),N;A(N)(F*1),K;A$8626433,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	ab;B	F,D;A	52a,M;U	aa;a4:C	208(N),K;A(K)(F*1),K;C	200(N),H;L$65280,K;V	a5;A	H,K;U	a8;a5:Q	BL,K;I	K,$10;V	a6;A	H,K;A(F)(K*1),K;C	17(K),H;Q(H)(F*1),H;W$8,K;L	H,H;Z	a8;U	a7;a6:A	H,K;a7:A	K,N;A(F)(N*1),N;w(F)(N*1);a8:A	K,H;B(F)(H*1),H;W$8,K;A(K)(F*1),K;C	8(G),N;A	K,(F)(N*1);A	G,G;B	H,(F)(G*1);U	aa;a9:B D,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	ab;B	G,D;A	52a,M;aa:A	M,80(D)
d
ab:
d

TEXT ·Fn13260(SB),$88-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),O;C(O)(O*1),J;I	O,$33554432;AC	a4;A	N,76a;A	J,64a;C	12(K),H;A	H,72a;C	16(K),P;A	P,68a;C	4(K),T;Q(F)(T*1),T;A(H)(F*1),Y;A(P)(F*1),c;AA$7,T;AE	a1;C	20(K),T;A(T)(F*1),F;A	Y,T;z$2,Y;z$4,F;z$5,O;j	Y,F;AF$8,O;C(c)(T*4),K;L	G,G;Z	a0;A	O,G;A	F,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11478(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),G;U	a2;a0:A	O,G;A	F,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11464(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),G;U	a2;a1:C(c)(Y*4),K;z$5,O;AF$8,O;A	O,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11469(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),G;a2:L	D,D;V	a3;A$-1,D;U	a5;a3:A	76a,K;A	64a,H;A	H,(G)(K*1);A	72a,K;A(G)(K*1),K;z$2,K;j	K,D;A	68a,K;A	D,(G)(K*1);X	D,D;U	a5;a4:C-12(M),N;B$137438953504,O;B	O,(F)(N*1);A	H,N;A	J,(F)(N*1);A	G,K;A$9514060,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11410(SB)
B	m+0(FP),F
I	40(F),$0;V	a6;A$-1,D;a5:A	60a,G;A	G,80(F)
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn13489(SB),$80-12
S
B m+0(FP),D
E l0+8(FP),K
AV	AL,(D);B D,(g);R ·gcasmFwdFn11435(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a2;A	D,60a;B	32(G),F
A	l0+8(FP),H
C	8(H),M;B(M)(F*1),M;C	8(D),N;B	M,(F)(N*1);A	H,M;B(M)(F*1),N;A	D,O;B	O,64a;B	N,(F)(O*1);A(M)(F*1),K;W$4,H;A(H)(F*1),F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11472(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),N;B	64a,O;A	D,(N)(O*1);B	·_consts+792(SB),O;A(N)(O*1),O;B	·_consts+800(SB),J;A(J)(N*1),P;I	P,O;AN	a0;B	·_consts+824(SB),D;A(N)(D*1),D;U	a5;a0:C	64(P),T;w	O;A	P,Y;Ag	P;I	O,T;Aa	T,O;W	P,O;l$-64,O;C(O)(Y*1),M;C	64(M),M;A	M,(N)(J*1);B	·_consts+808(SB),O;B	·_consts+816(SB),J;Q(N)(J*1),J;A(N)(O*1),K;I	J,$1;V	a1;B	F,D;A$4,G;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11468(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),G;U	a4;a1:B	F,D;A$4,G;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11467(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:
d
a3:B	32(F),G;a4:B	·_consts+808(SB),F;A	D,(G)(F*1);B	·_consts+792(SB),F;A(G)(F*1),O;C(D)(O*4),D;B	G,N;a5:B	·_consts+824(SB),G;C	4(D),F;A	F,(N)(G*1);B	·_consts+792(SB),G;C	1(O),F;A	F,(N)(G*1);A	D,D;A	60a,G;A	G,(N)(D*1)
d

TEXT ·Fn13490(SB),$48-12
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),G;A	K,F;A(F)(G*1),K;A	K,32a;C	40(K),F;Q(G)(F*1),F;AA$2,F;AC	a1;A	K,F;A(G)(F*1),F;A	F,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Z	a0;C	4(F),H;A(H)(G*1),G;L$-1008,G;V	a6;A	F,K;B D,(g);A K,8a;R ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	32a,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a7
d
a0:A	F,K;B D,(g);A K,8a;R ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	32a,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a7
d
a1:W$24,K;B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	32a,K;C	12(K),F;A(F)(G*1),F;L	F,F;Z	a3;A	F,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Z	a2;C	4(F),H;A(H)(G*1),G;L$-1008,G;V	a3;A	F,K;B D,(g);A K,8a;R ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	32a,K;U	a3;a2:A	F,K;B D,(g);A K,8a;R ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A	32a,K;a3:B D,(g);A K,8a;R ·gcasmFwdFn11603(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	32a,K;C	16(K),F;A(F)(G*1),H;L	H,H;Z	a5;A	F,36a;A	H,M;A(M)(G*1),N;C-1(N),O;A	O,(G)(M*1);I	N,$1;Z	a4;C	4(H),M;A(M)(G*1),M;L$-1008,M;V	a5;A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	36a,F;A	32a,K;U	a5;a4:A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),G;A	36a,F;A	32a,K;a5:A$0,(G)(F*1);C	8(K),F;B$0,(G)(F*1);A	K,F;B$0,(G)(F*1);a6:B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:
d
a8:
d

TEXT ·Fn13951(SB),$96-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-32(M),H;A	H,72a;A	H,80(D);C-4(M),H;A	H,76a;A$0,(F)(H*1);C	28(K),H;A(H)(F*1),K;C-12(M),H;C-8(M),N;A	N,(F)(H*1);C-16(M),H;C-4(M),N;A	N,(F)(H*1);W$-16,M;A$8635180,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;I	D,$-1;Z	a7;B	32(F),N;A	60a,O;C-8(O),J;A(J)(N*1),M;A	80(F),J;C-16(J),P;A	76a,T;A(T)(N*1),G;A	P,80(F);I	M,$255;y	a0;A$5,D;U	a2;a0:B	·_consts+832(SB),T;A(N)(T*1),T;L	T,T;V	a1;A$2,D;U	a2;a1:B	N,80a;A	M,68a;A	J,56a;A	P,64a;w	M;B	F,D;A$28116896,K;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);B	·_consts+840(SB),F;A	68a,H;B	80a,N;A	H,(N)(F*1);A	64a,F;A	F,F;A$28116896,(N)(F*1)
B	m+0(FP),F
A	60a,O;A	56a,J;X	D,D;a2:A	J,80(F);L	D,D;V	a3;A$3,D;U	a6;a3:A	72a,H;A	H,O;B	·_consts+848(SB),J;C(J)(D*4),J;A	J,J;A(J)(N*1),J;A	J,(N)(O*1);B	F,D;X	K,K;A$2,G;A$8623424,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
d
a5:B	32(F),N;A	60a,O;A$2,D;a6:
A	l1+12(FP),G
W$8,G;A	D,(N)(G*1);U	a8;a7:A	60a,O;a8:A	O,80(F)
d

TEXT ·Fn14179(SB),$80-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B l2+16(FP),M
B	32(D),F;A	80(D),N;A	N,60a;C-32(N),O;A	O,80(D);C	8(G),O;A(O)(F*1),O;I	O,$1;V	a2;A	G,O;A(F)(O*1),O;L	O,O;Z	a1;C	12(G),J;A(J)(F*1),J;L	O,O;AI	a0;X	P,P;U	ai;a0:A	J,H;X	P,P;U	ag;a1:X	H,H;U	aa;a2:A	G,O;s	F,O;E(O),O;IMUL3Q	$28,O,O;k	M,O;AE	a3;A	K,H;A$0,(F)(H*1);C	8(K),H;A$0,(F)(H*1);C	4(K),H;A(H)(F*1),M;L	M,M;AN	a9;z$2,M;L	M,M;Z	a9;C	12(K),H;A(F)(H*1),K;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB)
B	m+0(FP),D
A	60a,N;U	a9;a3:X	H,H;A	K,F;A	G,K;B	M,G;A	F,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn31603(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;V	a4;B	F,D;A	60a,N;U	a9;a4:I	D,$-2;V	a7;B	F,D;A$9722699,K;B D,(g);A K,8a;R ·gcasmFwdFn14149(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;R Hp32(SB);U	a6;a5:
d
a6:U	a6;a7:B	F,D;B D,(g);R ·gcasmFwdFn14151(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;R Hp32(SB);a8:AU	D,D;U	a8;a9:A	N,80(D)
d
aa:
A	K,l0+8(FP)
B	M,l2+16(FP)
A	H,56a;E	O,O;IMUL3Q	$28,O,O;k	M,O;AE	ab;A	K,O;A$0,(F)(O*1);C	8(K),O;A$0,(F)(O*1);C	4(K),O;A(O)(F*1),O;L	O,O;AN	ac;z$2,O;L	O,O;Z	ac;B	F,64a;C	12(K),H;A(F)(H*1),K;X	G,G;A	O,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB)
B	m+0(FP),D
B	64a,F
A	l0+8(FP),K
A	56a,H
B	l2+16(FP),M
A	60a,N;U	ac;ab:X	H,H;A	K,F;A	G,K;B	M,G;A	F,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn31603(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;V	ad;B	32(F),H;B	F,D
A	l0+8(FP),K
B	l2+16(FP),M
A	60a,N;B	H,F;A	56a,H;ac:E	H,H;k	M,H;y	a9;C-4(N),H;A$0,(F)(H*1);C-12(N),H;B$1,(F)(H*1);C-20(N),H;A$1,(F)(H*1);C-28(N),H;B$12884901889,O;B	O,(F)(H*1);C-16(N),H;C-12(N),O;A	O,(F)(H*1);C-28(N),M;A	K,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn14156(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;B	F,D;A	60a,N;U	a9;ad:I	D,$-2;V	a7;B	F,D;A$9722699,K;B D,(g);A K,8a;R ·gcasmFwdFn14149(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;R Hp32(SB);ae:AU	D,D;U	ae;af:W$4,J;ag:A	J,T;A(T)(F*1),T;L	T,T;V	ah;w	P;I	O,P;V	af;A	H,J;A	O,P;U	ai;ah:A	H,J;ai:C(J)(P*4),J;A	J,J;A(J)(F*1),J;AW$28,P,P;AA$0,J;AE	aj;U	al;aj:A	P,H;U	aa;ak:u$4,T;A	T,J;al:A	J,T;l$15,J;B	·_consts+856(SB),Y;C(Y)(J*4),Y;A	Y,Y;W(F)(Y*1),P;L	J,J;Z	ak;U	aj

TEXT ·Fn14293(SB),$56-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	8(K),H;Q(H)(F*1),M;L	M,M;V	a0;C	4(K),M;A(M)(F*1),N;A	K,O;A(F)(O*1),J;j	J,N;I	N,$4;AE	a0;A	J,N;A(N)(F*1),N;C	4(J),P;A	P,(F)(O*1);A(M)(F*1),M;j	J,M;W$-4,M;I	N,M;AC	a0;X	M,M;U	a1;a0:n$1,(F)(H*1);A$1,M;X	N,N;a1:L	M,M;V	a2;A	K,M;A(M)(F*1),O;C(N)(O*1),N;C	1(N),N;A	N,(F)(M*1);U	a3;a2:A$9844351,O;a3:A	G,M;A	O,(F)(M*1);Q(H)(F*1),M;L	M,M;V	a4;C	4(K),M;A(M)(F*1),N;A	K,O;A(F)(O*1),J;j	J,N;I	N,$4;AE	a4;A	J,N;A(N)(F*1),N;C	4(J),P;A	P,(F)(O*1);A(M)(F*1),M;j	J,M;W$-4,M;I	N,M;AC	a4;X	M,M;U	a5;a4:n$1,(F)(H*1);A$1,M;X	N,N;a5:L	M,M;V	a6;A	K,M;A(M)(F*1),O;C(N)(O*1),N;C	1(N),N;A	N,(F)(M*1);U	a7;a6:A$9844351,O;a7:C	4(G),M;A	O,(F)(M*1);Q(H)(F*1),M;L	M,M;V	a8;C	4(K),M;A(M)(F*1),M;A	K,N;A(F)(N*1),O;j	O,M;I	M,$3;y	a8;A	O,M;W$4,O;A(M)(F*1),M;A	O,(F)(N*1);U	a9;a8:n$1,(F)(H*1);X	M,M;a9:C	20(G),N;A	M,(F)(N*1);Q(H)(F*1),M;L	M,M;V	aa;C	4(K),M;A(M)(F*1),M;A	K,N;A(F)(N*1),O;j	O,M;I	M,$3;y	aa;A	O,M;W$4,O;A(M)(F*1),M;A	O,(F)(N*1);U	ab;aa:n$1,(F)(H*1);X	M,M;ab:C	24(G),N;A	M,(F)(N*1);Q(H)(F*1),M;L	M,M;V	ac;C	4(K),M;A(M)(F*1),N;A	K,O;A(F)(O*1),J;j	J,N;I	N,$4;AE	ac;A	J,N;A(N)(F*1),N;C	4(J),P;A	P,(F)(O*1);A(M)(F*1),M;j	J,M;W$-4,M;I	N,M;AC	ac;X	M,M;U	ad;ac:n$1,(F)(H*1);A$1,M;X	N,N;ad:L	M,M;V	ae;A	K,M;A(M)(F*1),O;C(N)(O*1),N;C	1(N),N;A	N,(F)(M*1);U	af;ae:A$9844351,O;af:C	8(G),M;A	O,(F)(M*1);Q(H)(F*1),M;L	M,M;V	ag;C	4(K),M;A(M)(F*1),N;A	K,O;A(F)(O*1),J;j	J,N;I	N,$4;AE	ag;A	J,N;A(N)(F*1),N;C	4(J),P;A	P,(F)(O*1);A(M)(F*1),M;j	J,M;W$-4,M;I	N,M;AC	ag;X	M,M;U	ah;ag:n$1,(F)(H*1);A$1,M;X	N,N;ah:L	M,M;V	ai;A	K,M;A(M)(F*1),O;C(N)(O*1),N;C	1(N),N;A	N,(F)(M*1);U	aj;ai:A$9844351,O;aj:C	12(G),M;A	O,(F)(M*1);Q(H)(F*1),M;L	M,M;V	ak;C	4(K),M;A(M)(F*1),N;A	K,O;A(F)(O*1),J;j	J,N;I	N,$4;AE	ak;A	J,N;A(N)(F*1),N;C	4(J),P;A	P,(F)(O*1);A(M)(F*1),M;j	J,M;W$-4,M;I	N,M;AC	ak;X	M,M;U	al;ak:n$1,(F)(H*1);A$1,M;X	N,N;al:L	M,M;V	am;A	K,M;A(M)(F*1),O;C(N)(O*1),N;C	1(N),N;A	N,(F)(M*1);U	an;am:A$9844351,O;an:C	16(G),M;A	O,(F)(M*1);Q(H)(F*1),M;L	M,M;V	ao;C	4(K),M;A(M)(F*1),M;A	K,N;A(F)(N*1),O;j	O,M;I	M,$3;y	ao;A	O,M;W$4,O;A(M)(F*1),M;A	O,(F)(N*1);U	ap;ao:n$1,(F)(H*1);X	M,M;ap:
A	K,l0+8(FP)
C	28(G),N;A	M,(F)(N*1);Q(H)(F*1),M;L	M,M;V	aq;C	4(K),M;A(M)(F*1),M;A	K,N;A(F)(N*1),O;j	O,M;I	M,$3;y	aq;A	O,M;W$4,O;A(M)(F*1),M;A	O,(F)(N*1);U	ar;aq:n$1,(F)(H*1);X	M,M;ar:
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,44a;Q(H)(F*1),H;C	32(G),N;A	N,40a;L	H,H;A$0,H;t	H,M;A	M,(F)(N*1);C	1(M),K;A$16,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11492(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	as;B	32(F),G
A	l1+12(FP),F
W$36,F;A	D,(G)(F*1);A	40a,D;A(D)(G*1),K;L	K,K;Z	at;A	F,40a
A	l0+8(FP),K
A	44a,H;A$8,M;X	N,N;U	av;as:
d
at:
d
au:W$16,M;av:A(F)(G*1),O;Q(H)(G*1),J;C(M)(O*1),P;L	J,J;V	ax;C	4(K),J;A(J)(G*1),T;A	K,Y;A(G)(Y*1),c;j	c,T;I	T,$4;AE	ax;A	c,T;A(T)(G*1),T;C	4(c),F;A	F,(G)(Y*1);A(J)(G*1),F;j	c,F;W$-4,F;I	T,F;AC	aw;A	40a,F;X	J,J;U	ay;aw:A	40a,F;ax:n$1,(G)(H*1);A$1,J;X	T,T;ay:L	J,J;V	az;A	K,J;A(J)(G*1),Y;C(T)(Y*1),T;C	1(T),T;A	T,(G)(J*1);U	b0;az:A$9844351,Y;b0:C(M)(O*1),J;C-8(J),J;A	J,J;A	Y,(G)(J*1);Q(H)(G*1),J;L	J,J;V	b2;C	4(K),J;A(J)(G*1),T;A	K,Y;A(G)(Y*1),c;j	c,T;I	T,$4;AE	b2;A	c,T;A(T)(G*1),T;C	4(c),F;A	F,(G)(Y*1);A(J)(G*1),F;j	c,F;W$-4,F;I	T,F;AC	b1;A	40a,F;X	J,J;U	b3;b1:A	40a,F;b2:n$1,(G)(H*1);A$1,J;X	T,T;b3:L	J,J;V	b4;A	K,J;A(J)(G*1),Y;C(T)(Y*1),T;C	1(T),T;A	T,(G)(J*1);U	b5;b4:A$9844351,Y;b5:C(M)(O*1),J;C-4(J),J;A	J,J;A	Y,(G)(J*1);Q(H)(G*1),J;L	J,J;V	b6;C	4(K),J;A(J)(G*1),J;A	K,T;A(G)(T*1),Y;j	Y,J;I	J,$3;y	b6;A	Y,J;W$4,Y;A(J)(G*1),J;A	Y,(G)(T*1);U	b7;b6:n$1,(G)(H*1);X	J,J;b7:C(M)(O*1),O;C	4(O),O;A	O,O;A	J,(G)(O*1);Q(H)(G*1),O;L	O,O;V	b8;C	4(K),O;A(O)(G*1),J;A	K,T;A(G)(T*1),Y;j	Y,J;I	J,$4;AE	b8;A	Y,J;A(J)(G*1),J;C	4(Y),c;A	c,(G)(T*1);A(O)(G*1),O;j	Y,O;W$-4,O;I	J,O;AC	b8;X	O,O;U	b9;b8:n$1,(G)(H*1);A$1,O;X	J,J;b9:L	O,O;V	ba;A	K,O;A(O)(G*1),T;C(J)(T*1),J;C	1(J),J;A	J,(G)(O*1);U	bb;ba:A$9844351,T;bb:A	P,O;A	T,(G)(O*1);w	N;A(D)(G*1),O;I	O,N;AG	au;U	at

TEXT ·Fn14324(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
B l1+16(FP),G
B	32(D),F;A	80(D),M;A	M,72a;C-16(M),H;A	H,76a;A	H,80(D);B	·_consts+864(SB),N;A(F)(N*1),N;L	N,N;Z	a2;C	8(K),O;C	8(N),J;Q(J)(F*1),J;A(F)(O*1),O;AA$2,J;AE	a0;C	16(N),J;A(J)(F*1),J;C	12(N),P;A(P)(F*1),P;AF	O,P;C(J)(P*4),P;A	P,P;A(P)(F*1),P;I	P,$-1;V	aa;X	O,O;U	a8;a0:C	20(N),J;A(J)(F*1),J;k	J,O;y	a1;C	16(N),J;z$4,O;W(F)(J*1),O;C	8(O),J;Q(J)(F*1),J;L	J,J;V	a8;a1:X	O,O;U	a8;a2:C-8(M),K;A$4,(F)(K*1);A	H,K;B	G,(F)(K*1);B D,(g);R ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;s	·_consts+864(SB),F;A	D,(F);A	D,K;X	M,M;A	M,H;B	G,D;A$8,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn13253(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;B	·_consts+864(SB),H;A(F)(H*1),N;a3:
A	l0+8(FP),H
W$8,H;A(F)(H*1),G;A	N,K;A	76a,M;B D,(g);A K,8a;B G,16a;A M,24a;R ·gcasmFwdFn13303(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;A	72a,H;C-8(H),N;A$13,(F)(N*1);A	76a,M;A	M,N
A	l0+8(FP),O
A	O,(F)(N*1);B	·_consts+872(SB),N;A(N)(F*1),F;L	F,F;V	a4;B D,(g);R ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;s	·_consts+872(SB),F;A	D,(F);A	D,K;X	M,M;A	M,H;B	G,D;A$8,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn13253(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H;s	·_consts+872(SB),H;A(H),F;A	76a,M;a4:A	F,K
B	l1+16(FP),G
B D,(g);A K,8a;B G,16a;A M,24a;R ·gcasmFwdFn13303(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:X	D,D
A D,r0+24(FP)
d
a6:A$1,D;a7:A	72a,G;A	G,80(F)
A D,r0+24(FP)
d
a8:L	O,O;V	a9;C-8(M),O;A$4,(F)(O*1);A	H,O;B	G,(F)(O*1);U	a3;a9:B	120(D),F;B	128(D),H;B	272(F),F;B	D,K;B	H,D;q$-40;R	F;q$40
B	m+0(FP),F
X	D,D;U	a7;aa:C(P)(J*1),T;C	16(T),T;A	T,T;B(F)(T*1),T;C(P)(J*1),Y;k	T,O;V	ab;C(P)(J*1),T;C	24(T),T;A	T,T;A(T)(F*1),T;L	T,T;Z	ac;ab:C(P)(J*1),P;C	12(P),P;A	P,P;A(P)(F*1),P;I	P,$-1;V	aa;X	O,O;U	a8;ac:A	Y,O;U	a8

TEXT ·Fn14596(SB),$72-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,O;j	N,H;B	32(D),N;I	H,$65536;Ac	a4;C-32(O),H;A	H,80(D);I	G,$103;AG	a6;B	·_consts+880(SB),H;W	K,H;A(N)(H*1),H;L	H,H;Z	a3;C(K)(G*4),H;C	72(H),H;A	H,H;A(H)(N*1),H;I	M,H;Z	a2;L	M,M;Z	a1;L	H,H;Z	a0;A	H,O;Q(N)(O*1),O;A	M,J;Q(N)(J*1),J;I	J,O;V	ak;w	H;C	1(M),J;U	an;a0:X	F,F;U	a7;a1:X	F,F;U	a7;a2:A$1,F;U	a7;a3:A$1,F;U	a7;a4:R Hp32(SB);a5:AU	D,D;U	a5;a6:W$32,80(D)
d
a7:
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,l2+16(FP)
A	F,60a;A	G,H;z$5,H;A	H,56a;B	·_consts+888(SB),O;W	H,O;A(O)(N*1),O;C(K)(G*4),J;C	72(J),J;A	J,52a;L	O,O;V	a8;A	J,O;A(N)(O*1),G;L	G,G;Z	a8;B	·_consts+896(SB),O;W	H,O;A(O)(N*1),O;I	O,G;Z	a8;B	·_consts+904(SB),O;W	K,O;A(N)(O*1),O;A	O,P;A(N)(P*1),P;W$8,P;s	P,N;E(N),N;B	64(D),P;k	P,N;y	aj;B	56(D),P;AD$4,N;B(N)(P*1),T;B	8(N)(P*1),N;B	Ty3(SB),P;k	T,P;V	ai;B(N),H;A	O,K;B	N,F;q$-24;R	H;q$24
B	m+0(FP),D
I	40(D),$0;V	ae;B	32(D),N;A	60a,F
A	l0+8(FP),K
A	56a,H
A	l2+16(FP),M
A	52a,J;a8:L	M,M;V	a9;X	G,G;U	ab;a9:A	M,O;Q(N)(O*1),O;L	O,O;V	aa;X	G,G;U	ab;aa:C	1(M),K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),N;C	1(D),F;B	G,D
A	l0+8(FP),K
A	56a,H
A	l2+16(FP),M
A	52a,J;A	F,G;A	60a,F;ab:L	G,G;V	ac;X	G,G;U	ad;ac:B	·_consts+904(SB),F;W	K,F;A(N)(F*1),K;A	M,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn14437(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ae;B	32(F),N;A	60a,F
A	l0+8(FP),K
A	56a,H;A	52a,J;A	D,G
B	m+0(FP),D
ad:A	J,M;A	G,(N)(M*1);L	F,F;V	a6;B	·_consts+880(SB),M;W	K,M;A(N)(M*1),M;L	M,M;Z	a6;B	64(D),N;E	M,M;k	N,M;y	ah;B	56(D),N;AD$4,M;B(M)(N*1),O;B	8(M)(N*1),F;B	Ty3(SB),M;k	O,M;V	ag;B(F),M;C	24002304(H),G;q$-24;R	M;q$24
B	m+0(FP),H
I	40(H),$0;Z	af;ae:
d
af:B	H,D;U	a6;ag:B	O,D;B	M,K;B	Ty5(SB),G;R	Tsig(SB);ah:R	Tbnd(SB);ai:B	T,D;B	P,K;B	Ty5(SB),G;R	Tsig(SB);aj:R	Tbnd(SB);ak:AB	R10B,H;AB	R9B,O;I	O,H;A$-1,H;A$1,O;Af	O,H;al:L	H,H;AR	SIB;Q	SIB,F;U	a7;am:w	H;w	J;A	P,O;an:L	O,O;Z	ao;A	J,O;Q(O)(N*1),O;A	H,P;Q(P)(N*1),P;I	P,O;Z	am;A	O,J;A	P,O;U	ak;ao:X	H,H;U	al

TEXT ·Fn14606(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),M;A	96(D),F;A	M,H;j	F,H;I	H,$65536;AP	a0;R Hp32(SB);U	ac;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,56a;B	32(D),F;C-16(M),H;A	H,80(D);C-4(M),H;A	H,68a;A$0,(F)(H*1);W$-4,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn14600(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	a7;A	D,64a;B	32(F),H
A	l1+12(FP),M
A	M,M;A(M)(H*1),G;A	68a,M;A(M)(H*1),M;I	G,$103;y	a1
A	l0+8(FP),K
U	a3;a1:B	·_consts+880(SB),N
A	l0+8(FP),K
W	K,N;A(N)(H*1),N;C(K)(G*4),O;C	72(O),O;L	M,M;AO	R10B;Q	R10B,J;L	N,N;Z	a2;A	O,O;A(H)(O*1),P;A	J,(H)(O*1);I	P,J;Z	a3;B	64(F),H;E	N,N;k	H,N;y	ab;B	56(F),H;AD$4,N;B(N)(H*1),O;B	8(N)(H*1),H;B	Ty3(SB),N;k	O,N;V	aa;A	M,60a;B(H),M;z$5,G;W$24002304,G;B	F,D;B	H,F;q$-32;R	M;q$32
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	64a,D
B	m+0(FP),F
A	l0+8(FP),K
A	60a,M;U	a3;a2:A	O,N;A	J,(H)(N*1);a3:L	M,M;Z	a7;B	·_consts+880(SB),M;W	K,M;A(H)(M*1),M;L	M,M;Z	a6;C	224(K),N;A(H)(N*1),O;A$1,(H)(N*1);I	O,$1;Z	a7;B	64(F),H;E	M,M;k	H,M;y	a9;B	56(F),H;AD$4,M;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty3(SB),M;k	N,M;V	a8;B(H),M;B	F,D;A$24003520,G;B	H,F;q$-32;R	M;q$32
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:X	D,D
A D,r0+16(FP)
d
a5:A	64a,D;B	H,F;U	a7;a6:C	224(K),G;A$1,(H)(G*1);a7:A	56a,G;A	G,80(F)
A D,r0+16(FP)
d
a8:B	N,D;B	M,K;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	O,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn14650(SB),$64-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
AV	AL,(D);L	M,M;Z	a6;B	32(D),F;C	24(M),N;A(N)(F*1),N;L	N,N;Z	a5;L	G,G;Z	a2;C	28(G),O;A(O)(F*1),O;L	O,O;Z	a2;A	O,O;A(O)(F*1),O;I	O,$39;V	a0;C	4(M),J;A(J)(F*1),J;L	J,J;Z	a0;A	J,J;A(J)(F*1),J;I	J,$33;Z	a8;I	J,$128;Z	a8;a0:I	O,$36;V	a2;A	N,O;Q(O)(F*1),O;I	O,$43;Z	a1;I	O,$45;V	a2;a1:w	N;a2:C	20(M),O;A(O)(F*1),O;L	O,O;Z	a4
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,52a;A	O,K;A$8428400,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37990(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	a3;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),M
B	H,F;A	52a,N;U	a4;a3:A	52a,O;A	O,J;Q(J)(H*1),J;I	J,$45;AR	R10B;Q	R10B,J;C(O)(J*1),N;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),M
B	H,F;a4:A	N,O;Q(O)(F*1),O;L	O,O;Z	a8;w	N;U	aa;a5:A$598,F;U	a7;a6:A$598,F;a7:A	F,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn14611(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8
d
a8:
d
a9:w	N;aa:AB	R9B,O;I	O,$127;AG	ab;B	·_consts+912(SB),J;C(J)(O*4),O;A	O,O;A(F)(O*1),O;l$1,O;U	ac;ab:X	O,O;ac:L	O,O;Z	ad;A	N,O;Q(O)(F*1),O;L	O,O;V	a9;U	a8;ad:A$555,F;U	a7

TEXT ·Fn14671(SB),$96-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),N;A	96(D),O;A	N,J;j	O,N;B	32(D),O;I	N,$65536;AP	a0;R Hp32(SB);U	au;a0:
B	D,m+0(FP)
C-32(J),N;A	N,80(D);L	M,M;Z	a3;C	24(M),N;A(N)(O*1),J;L	J,J;Z	a3
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,84a;A	J,H;Q(H)(O*1),H;L	H,H;V	a1;X	F,F;U	a2;a1:C	1(J),K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),O;C	1(D),F;B	G,D
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),M
A	84a,N;a2:B	·_consts+904(SB),H;W	K,H;A(O)(H*1),H;A	H,J;A(O)(J*1),J;s	J,O;E(O),O;B	64(D),J;k	J,O;y	at;B	56(D),J;AD$4,O;B(O)(J*1),P;B	8(O)(J*1),O;B	Ty8(SB),J;k	P,J;V	as;B(O),M;C	1(F),G;A	H,K;B	O,F;q$-24;R	M;q$24
B	m+0(FP),H
I	40(H),$0;V	a5;B	32(H),M;A	D,N;n$0,(M)(N*1);A	84a,O;A(O)(M*1),O;A	O,J;Q(J)(M*1),J;n	R10B,(M)(N*1);L	J,J;Z	a8;X	G,G;U	a7;a3:A$598,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn14611(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;a4:W$32,80(F)
d
a5:
d
a6:w	G;a7:C(G)(O*1),N;C	1(N),N;A	N,N;Q(N)(M*1),N;C(G)(D*1),J;C	1(J),J;A	J,J;n	R8B,(M)(J*1);L	N,N;V	a6;a8:A	D,80a;L	D,D;V	a9;B	·_consts+920(SB),N;A(M)(N*1),N;L	N,N;V	aa;X	G,G;U	ad;a9:A	D,N;aa:A	N,64a;B	H,D;A	N,K;A$9718121,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn38005(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	64a,M;C(D)(M*1),K;A	K,M;Q(M)(H*1),M;L	M,M;V	ab;B	·_consts+920(SB),M;A$0,(H)(M*1);A	80a,D;X	G,G;B	H,M;B	F,H;U	ad;ab:A	K,72a;B	F,D;A$9718121,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37992(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	72a,M;C(D)(M*1),N;A	N,N;Q(N)(H*1),O;L	O,O;Z	ac;B	·_consts+920(SB),O;C(D)(M*1),J;C	1(J),J;A	J,(H)(O*1);n$0,(H)(N*1);A	80a,D;A	M,G;B	H,M;B	F,H;U	ad;ac:B	·_consts+920(SB),N;A$0,(H)(N*1);A	80a,D;B	H,M;A	72a,G;B	F,H;ad:L	G,G;Z	ae;X	F,F;U	ai;ae:B	·_consts+904(SB),N
A	l0+8(FP),O
W	O,N;A(M)(N*1),K;A	K,N;A(M)(N*1),N;W$8,N;s	N,M;E(M),M;B	64(H),N;k	N,M;y	ag;B	56(H),N;AD$4,M;B(M)(N*1),O;B	8(M)(N*1),F;B	Ty3(SB),M;k	O,M;V	af;B(F),M;A	D,G;B	H,D;q$-24;R	M;q$24
B	m+0(FP),H
I	40(H),$0;V	a5;B	H,F;U	a4;af:B	O,D;B	M,K;B	Ty5(SB),G;R	Tsig(SB);ag:R	Tbnd(SB);ah:X$1,F;ai:A	F,60a;AA$0,F;AE	an;A	G,76a;B	H,D;A	G,K;A$58,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	D,M;Q(M)(H*1),M;I	M,$58;A$0,M;AZ	D,M;L	M,M;Z	am;A	76a,K;L	K,K;V	aj;X	D,D;U	al;aj:A	K,N;Q(N)(H*1),N;L	N,N;V	ak;X	D,D;U	al;ak:A	M,56a;w	K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),H;C	1(D),F;A	76a,K;A	56a,M;A	F,D;B	G,F;al:C(D)(K*1),N;C-1(N),N;I	N,M;V	am;A	80a,D;A	60a,F;B	H,M
B	m+0(FP),H
U	an;am:B	F,D
A	l0+8(FP),K
A	l1+12(FP),G
A	l2+16(FP),M
A$555,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn14611(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),M;A	80a,D;A	60a,F
B	m+0(FP),H
an:B	·_consts+920(SB),N;A(M)(N*1),K;L	K,K;V	ao;X	G,G;U	ar;ao:A	K,52a;B	H,D;A$9718121,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn38005(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	52a,M;C(D)(M*1),K;A	K,M;Q(M)(H*1),M;L	M,M;V	ap;B	·_consts+920(SB),M;A$0,(H)(M*1);A	80a,D;A	60a,F;X	G,G;B	H,M
B	m+0(FP),H
U	ar;ap:A	K,68a;B	F,D;A$9718121,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37992(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	68a,M;C(D)(M*1),N;A	N,N;Q(N)(H*1),O;L	O,O;Z	aq;B	·_consts+920(SB),O;C(D)(M*1),J;C	1(J),J;A	J,(H)(O*1);n$0,(H)(N*1);A	80a,D;A	60a,F;A	M,G;B	H,M
B	m+0(FP),H
U	ar;aq:B	·_consts+920(SB),N;A$0,(H)(N*1);A	80a,D;A	60a,F;B	H,M;A	68a,G
B	m+0(FP),H
ar:L	G,G;V	ah;U	ae;as:B	P,D;B	J,K;B	Ty5(SB),G;R	Tsig(SB);at:R	Tbnd(SB);au:U	au

TEXT ·Fn14680(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;j	H,F;I	F,$65536;Ac	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
B	32(D),F;C-32(N),H;A	H,80(D);C	12(G),H;A(H)(F*1),H;L	H,H;Z	a4;U	a3;a0:R Hp32(SB);a1:AU	D,D;U	a1;a2:
A	l0+8(FP),K
a3:A	H,64a;A	H,G;B D,(g);A K,8a;A G,12a;R ·Fn14680(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;A	64a,H;W$8,H;A(H)(F*1),H;L	H,H;V	a2
A	l1+12(FP),G
A	l0+8(FP),K
a4:C	20(G),H;A(F)(H*1),N;L	N,N;V	al;U	a6;a5:
d
a6:X	M,M;a7:L	M,M;Z	a9;C	24(M),N;A(N)(F*1),O;L	O,O;V	a8;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn14722(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;U	aa;a8:A	H,76a;A	M,68a;A	N,72a;C	32(G),H;A(H)(F*1),G;A	O,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn14674(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),H;A	76a,N;A(H)(N*1),N;L	N,N;V	ai;U	ab;a9:B	D,F;aa:W$32,80(F)
d
ab:X	G,G;ac:L	G,G;V	ad;B	·_consts+904(SB),M
A	l0+8(FP),N
W	N,M;A(M)(H*1),K;A	68a,M;W$20,M;A	K,O;A(O)(H*1),O;W$8,O;s	H,O;E(O),O;B	64(F),J;A(M)(H*1),G;k	J,O;y	ah;B	56(F),H;AD$4,O;B(O)(H*1),J;B	8(O)(H*1),H;B	Ty3(SB),O;k	J,O;V	ag;A	D,60a;A	M,76a;B(H),M;B	F,D;B	H,F;q$-32;R	M;q$32
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H;B	·_consts+904(SB),M
A	l0+8(FP),N
W	N,M;A(M)(H*1),K;A	K,M;A(M)(H*1),M;W$8,M;s	H,M;E(M),M;B	64(D),O;A	72a,J;A(J)(H*1),G;k	O,M;y	af;B	56(D),H;AD$4,M;B(M)(H*1),O;B	8(M)(H*1),F;B	Ty3(SB),H;k	O,H;V	ae;B(F),H;q$-32;R	H;q$32
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;B	·_consts+904(SB),H
A	l0+8(FP),M
W	M,H;A(H)(F*1),K;A$8549002,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn14437(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),H;A	76a,M;A	D,(H)(M*1);B	·_consts+904(SB),M
A	l0+8(FP),N
W	N,M;A(M)(H*1),K;B	F,D;A	60a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn14437(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),G;A	72a,K;A	D,(G)(K*1);U	aa;ad:
A	l0+8(FP),K
A	D,M;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn14637(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),K
A	l1+12(FP),G
A	68a,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn14722(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;U	aa;ae:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);af:R	Tbnd(SB);ag:B	J,D;B	O,K;B	Ty5(SB),G;R	Tsig(SB);ah:R	Tbnd(SB);ai:C	4(N),O;A(O)(H*1),O;L	O,O;Z	aj;A	O,O;A(O)(H*1),O;I	O,$26;Z	ak;aj:A	N,N;A(N)(H*1),N;L	N,N;V	ai;U	ab;ak:A	N,G;U	ac;al:C	4(N),O;A(O)(F*1),O;L	O,O;Z	am;A	O,O;A(F)(O*1),O;I	O,$145;Z	an;am:A	N,N;A(F)(N*1),N;L	N,N;V	al;U	a6;an:A	N,M;U	a7

TEXT ·Fn14688(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;j	H,F;B	32(D),H;I	F,$65536;Ac	a0;C-16(M),F;A	F,80(D);L	G,G;Z	a2
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,68a;U	a4;a0:R Hp32(SB);a1:AU	D,D;U	a1;a2:A	M,80(D)
d
a3:A	F,G;a4:A	G,52a;C	12(G),F;A(F)(H*1),F;L	F,F;Z	a5;A	F,G;B D,(g);A K,8a;A G,12a;R ·Fn14688(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),H;A	52a,G
A	l0+8(FP),K
A	68a,M;a5:L	G,G;V	a6;X	F,F;U	a7;a6:C	44(G),F;A(H)(F*1),F;I	F,$4;AR	DL;Q	DL,F;a7:L	F,F;Z	a8;C	84(K),F;A(H)(F*1),N;C	36(G),O;A(H)(O*1),O;C	40(G),J;A(H)(J*1),P;C(N)(O*1),T;I	P,O;y	ae;A	F,64a;A	J,60a;U	ab;a8:C	8(G),F;A(F)(H*1),F;L	F,F;V	a3;U	a2;a9:
d
aa:A	52a,G;A	64a,F
A	l0+8(FP),K
A	N,J;A	M,O;A	D,T
B	m+0(FP),D
A	68a,M;ab:A(H)(F*1),N;W	O,N;A	N,P;s	H,P;AB(P),P;Q	R11B,Y;C-4(M),c;A	Y,(H)(c*1);L	P,P;AP	ad;A	O,48a;A	c,56a;A	T,40a;C-4(M),G;A	N,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn14453(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),H;A	56a,M;A(M)(H*1),N;A	48a,O;W	D,O;I	N,$160;Z	ac;B	F,D;A	40a,T;A	N,Y;U	ad;ac:A$32,(H)(M*1);B	F,D;A	40a,T;A$32,Y;ad:A	O,44a;A	T,K;A	Y,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn14454(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),H;A	44a,M;w	M;A	60a,N;A(N)(H*1),O;I	O,M;AG	aa;A	64a,M;A(M)(H*1),M;A	52a,G
A	l0+8(FP),K
A	N,J;A	D,T;A	M,N;B	F,D;A	68a,M;ae:j	N,T;A	T,(H)(J*1);U	a8

TEXT ·Fn1469(SB),$96-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),M;A	M,68a;C-32(M),H;A	H,76a;A	H,80(D);C	28(K),H;A(H)(F*1),K;C-12(M),H;C-8(M),N;A	N,(F)(H*1);C-16(M),H;C-4(M),N;A	N,(F)(H*1);W$-16,M;A$9240641,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;I	D,$-1;Z	a5;B	32(F),H;A	68a,N;C-4(N),O;A(O)(H*1),J;L	J,J;V	a0;B	·_consts+40(SB),P;A(P)(H*1),J;A	J,(H)(O*1);a0:W$16,J;A(J)(H*1),J;L	J,J;Ac	a3;C-8(N),J;A(J)(H*1),P;W$16,P;A(H)(P*1),P;L	P,P;Ac	a2
A	l0+8(FP),P
W$16,P;A(P)(H*1),P;C-16(P),T;A	T,Y;A(Y)(H*1),Y;L	Y,Y;V	a1;C	16(P),N;A(H)(N*1),N;W$4,N;A(N)(H*1),N;A	76a,M;A	M,O;A	N,(H)(O*1);B	F,D;X	K,K;A$9202913,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	a5;a1:A	O,84a;A	J,80a;A	T,72a;B	F,D
A	l1+12(FP),K
A	l2+16(FP),G
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F
A	l1+12(FP),J
A	J,J;A(J)(F*1),G;A	80a,J;A(J)(F*1),H;A	84a,J;A(J)(F*1),N;W$-16,G;A	72a,K;X	M,M;A$10399680,O;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;R ·gcasmFwdFn1672(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	a5;a2:B	F,D;A$2,K;A$8841766,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	a5;a3:B	F,D;A$1,K;A$8841766,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
d
a5:A	68a,D;A	D,80(F)
d

TEXT ·Fn1504(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,52a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),N;L	N,N;V	a1;C	16(K),N;A(N)(F*1),N;C-16(N),O;A	O,J;A(J)(F*1),J;L	J,J;V	a0;W$16,N;A(N)(F*1),N;W$4,N;A(N)(F*1),N;A	H,O;A	N,(F)(O*1);X	K,K;A$9202913,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;U	a3;a0:
A	G,l1+12(FP)
A	O,68a;A	J,G;C-12(N),K;A(K)(F*1),K;W$12,K;A(G)(F*1),G;A	G,64a;A(K)(F*1),G;A	G,48a;B D,(g);R ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a2;A	D,60a;A	48a,K;W$8,K;A	K,56a;B	32(G),F
A	l1+12(FP),N
C	8(N),O;A$775,(F)(O*1);A	N,N;A	D,(F)(N*1);A	64a,M;A	68a,H;A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn1503(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;A	64a,N;C	12(N),O;A(O)(F*1),O;L	O,O;V	a5;B	D,F;U	a3;a1:B D,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a2;B	G,F;U	a3;a2:
d
a3:A	52a,D;A	D,80(F)
d
a4:A	J,O;a5:C	4(O),J;A(F)(J*1),P;I	P,$1;V	a8;A	O,72a;A	J,76a;A	56a,K;A	60a,G;A	O,M;A	68a,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn1503(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;A	76a,N;A(N)(F*1),N;I	N,$1;Z	a6;A	64a,N;A	72a,O;U	a8;a6:A	72a,N;C	12(N),O;A(O)(F*1),O;L	O,O;Z	a7;A	64a,N;U	a5;a7:A	64a,N;A	72a,O;a8:C	24(O),J;A(F)(J*1),J;L	J,J;V	a4;W$20,O;A(F)(O*1),O;I	O,N;Z	a9;L	O,O;V	a8;X	K,K;A$9479599,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;U	a3;a9:B	D,F;U	a3

TEXT ·Fn15285(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
AV	AL,(D);L	K,K;V	a0;X	D,D;U	a9;a0:L	G,G;AP	a1;X	D,D;U	a9;a1:B	32(D),F;I	G,$128;AE	a8;I	G,$2048;AC	a2;A$192,D;A$6,H;X	M,M;X	N,N;U	a5;a2:I	G,$65536;AC	a3;A$224,D;A$12,H;A$6,M;X	N,N;U	a5;a3:I	G,$1114111;y	a4;X	D,D;U	a9;a4:A$240,D;A$18,H;A$12,M;A$1,N;a5:E	H,H;A	G,O;B	H,G;A	O,J;u	G,O;AF	D,O;A	K,H;n	R9B,(F)(H*1);E	M,G;A	J,H;u	G,J;l$63,J;AF$128,J;C	1(K),O;n	R10B,(F)(O*1);I	H,$2048;AE	a7;C-6(M),O;E	O,G;A	H,O;u	G,H;l$63,H;AF$128,H;C	2(K),J;n	SIB,(F)(J*1);L	N,N;V	a6;A$3,D
A D,r0+16(FP)
d
a6:C-12(M),H;E	H,G;u	G,O;l$63,O;AF$128,O;W$3,K;n	R9B,(F)(K*1);A$4,D
A D,r0+16(FP)
d
a7:A$2,D
A D,r0+16(FP)
d
a8:A	K,K;n	CL,(F)(K*1);A$1,D;a9:
A D,r0+16(FP)
d

TEXT ·Fn1529(SB),$120-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
B	32(D),T;A	80(D),Y;A	Y,92a;C-16(Y),c;A	c,80(D);C	68(H),c;A(c)(T*1),c;L	c,c;Z	a2;C	32(H),c;A(c)(T*1),c;A(c)(T*1),c;I	c,$8;V	a0;C	76(H),c;A(c)(T*1),c;L	c,c;Z	a2;a0:C	52(H),c;A(c)(T*1),c;A	c,F;z$2,c;L	c,c;Z	a1;B	T,104a;A	F,100a;C	36(H),F;A(F)(T*1),F;C	44(H),N;A(N)(T*1),N;W$48,H;A(H)(T*1),G;C(F)(N*4),K;A	c,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	100a,F
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	l5+28(FP),O
B	104a,T;A	92a,Y;a1:C	44(H),c;W	F,(T)(c*1);a2:C	44(H),c;A(c)(T*1),F;L	F,F;Z	a3;C	4192(H),J;C-4(Y),P;A	J,(T)(P*1);C	88(H),J;A(J)(T*1),J;W$4,J;s	T,J;E(J),J;B	64(D),P;k	P,J;y	ac;B	56(D),P;AD$4,J;B(P)(J*1),T;B	8(P)(J*1),J;B	Ty7(SB),P;k	T,P;V	ab;A	c,96a;B(J),N;C	4(H),K;C-4(Y),G;C(H)(F*4),M;C	4192(M),M;B	J,F;q$-48;R	N;q$48
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),T
A	l1+12(FP),G
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	l5+28(FP),O
A	92a,Y;A	96a,c;a3:C	4(H),F;A(F)(T*1),F;A(T)(F*1),F;I	F,$8;V	a5;C	28(H),F;A(F)(T*1),F;L	F,F;Z	a5;C	12(H),F;C	16(H),J;A(T)(J*1),P;A(F)(T*1),F;C	3(P),G;I	F,G;AC	a4
A	l1+12(FP),G
U	a5;a4:C	8(H),F;A(F)(T*1),F;C(F)(P*1),G;B	·_consts+48(SB),K;Q(T)(K*1),K;C(F)(P*1),F;C	2(F),F;A	F,F;n	BL,(T)(F*1);B	·_consts+56(SB),F;f(T)(F*1),F;A	G,G;AS	F,(T)(G*1);W$3,(T)(J*1)
A	l1+12(FP),G
A	l0+8(FP),K
a5:C	16(H),F;A(T)(F*1),F;L	F,F;Z	a9;A(T)(c*1),T;C	96(H),Y;A	F,H;A	N,J;A	O,P;A	Y,N;A	T,O;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;A P,36a;R ·gcasmFwdFn1531(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:X	D,D
A D,r0+32(FP)
d
a7:L	D,D;V	a8;B	F,D;A	92a,Y;X	G,G;U	aa;a8:B	F,D;A	92a,Y;a9:A$1,G;aa:A	Y,80(D);A	G,D
A D,r0+32(FP)
d
ab:B	T,D;B	P,K;B	Ty5(SB),G;R	Tsig(SB);ac:R	Tbnd(SB);AU	D,D

TEXT ·Fn1537(SB),$232-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;j	H,F;I	F,$65536;AP	a0;R Hp32(SB);U	cc;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,180a;C-16(M),F;A	F,80(D);A	G,K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	180a,H;C-4(H),M
A	l1+12(FP),N
A	N,(F)(M*1)
A	l0+8(FP),M
C	12(M),O;A	O,176a;W	D,N;A	N,76a;A(O)(F*1),J;U	a2;a1:B	H,G;A	180a,H
A	l0+8(FP),M
B	N,F;A	76a,N;a2:B	F,192a;A	J,96a;C-4(H),P;C	36(J),T;A	T,172a;A$0,(F)(T*1);A	P,P;B	P,184a;C	33(J),Y;A	Y,168a;Q(Y)(F*1),c;A(P)(F*1),D;A	D,68a;I	c,$1;V	a6;n$0,(F)(Y*1);C	16(J),c;A(F)(c*1),c;L	c,c;Z	a5;C	8(J),K;C	20(J),P;A(F)(P*1),T;C	12(J),O;A(F)(O*1),H;A(F)(K*1),K;C(H)(T*1),M;I	K,M;AE	a4;z$2,T;L	T,T;Z	a3;A	P,164a;A	O,160a;C	4(J),N;A(F)(N*1),F;C(F)(H*4),K;B	G,D;A	c,G;A	T,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	68a,D
B	m+0(FP),G
B	192a,F;A	76a,N;A	160a,O;A	96a,J;A	164a,P;A	168a,Y;a3:A(F)(O*1),H;W(F)(P*1),H;A	H,(F)(O*1);A	180a,H
A	l0+8(FP),M
A	176a,O;B	184a,P;A	172a,T;U	a6;a4:n$1,(F)(Y*1);A	180a,H
A	l0+8(FP),M
A	176a,O;A$15,D;U	bf;a5:A$1,D;U	bf;a6:C	40(J),c;A	c,164a;A(c)(F*1),K;L	K,K;Z	ae;I	D,N;AC	ad;C	12(J),T;A(F)(T*1),G;C	8(J),P;A(F)(P*1),P;I	P,G;y	ac;A$0,(F)(c*1);C	44(J),O;Q(F)(O*1),H;L	H,H;Z	a7;A	D,M;Q(M)(F*1),M;I	M,H;AE	a8;C	45(J),H;Q(F)(H*1),H;I	H,M;AE	a8;n$0,(F)(O*1);C	24(J),H;A(F)(H*1),O;l$63,M;z$6,O;AF	M,O;A	O,(F)(H*1);AH	K;w	D
A	l0+8(FP),M
a7:A	180a,H;A	176a,O;A	172a,T;A	G,112a;A	P,108a;A$1,H;A	H,104a
B	m+0(FP),G
B	184a,P;A	180a,H;U	ag;a8:A$0,(F)(c*1);n$0,(F)(O*1);C	16(J),H;A(F)(H*1),H;L	H,H;Z	ab;C	20(J),O;A(F)(O*1),M;C(M)(G*1),c;I	P,c;AE	aa;z$2,M;L	M,M;Z	a9;A	K,56a;A	T,160a;A	G,64a;A	P,52a;A	O,156a;C	4(J),N;A(F)(N*1),F;C(F)(G*4),K
B	m+0(FP),D
A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	68a,D;A	64a,G;B	192a,F;A	56a,K;A	76a,N;A	156a,O;A	96a,J;A	52a,P;A	160a,T;A	168a,Y;a9:A(F)(T*1),H;W(F)(O*1),H;A	H,(F)(T*1);A	180a,H
A	l0+8(FP),M
A	176a,O;A	172a,T;A	164a,c;A	G,128a;A	P,124a
B	m+0(FP),G
B	184a,P;U	af;aa:n$1,(F)(Y*1);B	184a,H;A	D,(F)(H*1)
B	m+0(FP),G
A	180a,H
A	l0+8(FP),M
A	176a,O;A$15,D;U	bf;ab:
B	m+0(FP),G
A	180a,H
A	l0+8(FP),M
A	176a,O;A$1,D;U	bf;ac:
B	m+0(FP),G
A$15,D;U	bf;ad:A$14,(F)(T*1);A$14,D;U	bf;ae:A	D,148a;X	D,D;A	D,128a;X	D,D;A	D,124a;A	148a,D;af:A	D,144a;A	128a,D;A	D,112a;A	144a,D;A	D,140a;A	124a,D;A	D,108a;B	G,216a;X	G,G;A	G,104a;A	144a,D;B	216a,G;ag:A	D,136a;A	112a,D;A	D,60a;B	G,208a;A	104a,G;A	G,132a;B	F,200a;A	108a,F;A	F,100a;A	136a,D;B	208a,G;B	200a,F;U	ai;ah:A	176a,O;A	168a,Y;A	K,60a;A$1,O;A	O,132a;A	T,100a;A	H,K;A	180a,H;A	172a,T;A	176a,O;ai:A	132a,Y;L	Y,Y;V	ak;I	D,N;AC	bp;C	12(J),Y;A	Y,160a;A(F)(Y*1),K;U	ap;aj:
B	m+0(FP),G
A	D,K;A	O,D;A	176a,O;ak:I	D,N;AC	be;A	D,Y;s	F,Y;AB(Y),Y;I	Y,$-64;AP	al;C	24(J),G;A(F)(G*1),O;l$63,Y;z$6,O;AF	O,Y;A	Y,(F)(G*1);C	1(D),O;C-1(K),D;I	K,$1;V	aj;C	12(J),G;A	60a,H;C	1(H),K;A	K,(F)(G*1);C	4(J),G;A(F)(G*1),G;C(G)(H*4),G;A	G,G;A	Y,(F)(G*1)
B	m+0(FP),G
A	100a,Y;A	D,K;A	O,D;A	H,O;U	an;al:A$0,(F)(c*1);C	16(J),Y;A(F)(Y*1),Y;L	Y,Y;Z	bd;A	Y,120a;C	20(J),T;A(F)(T*1),c;A	60a,O;C(c)(O*1),H;A	100a,Y;I	Y,H;AE	bc;z$2,c;L	c,c;Z	am;A	D,72a;A	T,160a;A	K,48a;C	4(J),H;A(F)(H*1),F;C(F)(O*4),K;B	G,D;A	120a,G;A	c,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	72a,D
B	m+0(FP),G
B	192a,F;A	48a,K
A	l0+8(FP),M
A	76a,N;A	60a,O;A	96a,J;B	184a,P;A	160a,T;A	100a,Y;am:C	12(J),H;A(F)(H*1),c;W(F)(T*1),c;A	c,(F)(H*1);an:A	180a,H;A	176a,O;A	172a,T;A	168a,Y;A	164a,c;X	H,H;A	H,132a;A	180a,H;U	ai;ao:A	180a,H;A	172a,T;A	O,K;A	176a,O;ap:C	8(J),T;A(F)(T*1),T;I	K,T;AC	cb;A	D,80a;A	D,O;s	F,O;AB(O),O;w	D;Q	R9B,H;L	O,O;Ac	aq;C	1(K),O;A	O,(F)(Y*1);C	4(J),T;A(F)(T*1),T;C(T)(K*4),T;A	T,T;A	H,(F)(T*1);U	b2;aq:A	D,152a;I	O,$-33;AG	as;I	O,$-63;AG	b3;C	16(J),H;A(F)(H*1),H;L	H,H;Z	br;C	20(J),O;A(F)(O*1),M;C(K)(M*1),P;I	T,P;AE	bq;z$2,M;L	M,M;Z	ar;A	O,156a;C	4(J),N;A(F)(N*1),F;C(F)(K*4),K;B	G,D;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	152a,D
B	m+0(FP),G
B	192a,F;A	76a,N;A	156a,O;A	96a,J;A	160a,Y;A	164a,c;ar:A(F)(Y*1),H;W(F)(O*1),H;A	H,(F)(Y*1)
A	l0+8(FP),M
B	184a,P;A	H,O;U	b2;as:I	O,$-17;AG	aw;C	24(J),M;l$15,O;A	O,(F)(M*1);I	D,N;Z	bw;I	H,$224;V	au;A	D,H;Q(F)(H*1),H;C	64(H),O;Q	R9B,O;I	O,$223;AG	b4;A$0,(F)(c*1);C	44(J),H;n$0,(F)(H*1);C	16(J),H;A(F)(H*1),H;L	H,H;Z	bt;C	20(J),O;A(F)(O*1),M;C(M)(K*1),c;I	T,c;AE	bs;z$2,M;L	M,M;Z	at;A	O,156a;C	4(J),N;A(F)(N*1),F;C(F)(K*4),K;B	G,D;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	152a,D
B	m+0(FP),G
B	192a,F;A	76a,N;A	156a,O;A	96a,J;B	184a,P;A	160a,Y;at:A(F)(Y*1),H;W(F)(O*1),H;A	H,(F)(Y*1)
A	l0+8(FP),M
A	164a,c;A	H,O;U	b2;au:I	H,$237;V	b6;A	D,H;s	F,H;AB(H),H;I	H,$-96;Ac	b5;A$0,(F)(c*1);C	44(J),H;n$0,(F)(H*1);C	16(J),H;A(F)(H*1),H;L	H,H;Z	bv;C	20(J),O;A(F)(O*1),M;C(M)(K*1),c;I	T,c;AE	bu;z$2,M;L	M,M;Z	av;A	O,156a;C	4(J),N;A(F)(N*1),F;C(F)(K*4),K;B	G,D;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	152a,D
B	m+0(FP),G
B	192a,F;A	76a,N;A	156a,O;A	96a,J;B	184a,P;A	160a,Y;av:A(F)(Y*1),H;W(F)(O*1),H;A	H,(F)(Y*1)
A	l0+8(FP),M
A	164a,c;A	H,O;U	b2;aw:I	O,$-12;AG	b0;C	24(J),M;l$7,O;A	O,(F)(M*1);I	D,N;Z	c4;I	H,$240;V	ay;A	D,H;Q(F)(H*1),H;C	64(H),O;Q	R9B,O;I	O,$207;AG	b7;A$0,(F)(c*1);C	44(J),H;n$0,(F)(H*1);C	16(J),H;A(F)(H*1),H;L	H,H;Z	c1;C	20(J),O;A(F)(O*1),M;C(M)(K*1),c;I	T,c;AE	c0;z$2,M;L	M,M;Z	ax;A	O,156a;C	4(J),N;A(F)(N*1),F;C(F)(K*4),K;B	G,D;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	152a,D
B	m+0(FP),G
B	192a,F;A	76a,N;A	156a,O;A	96a,J;B	184a,P;A	160a,Y;ax:A(F)(Y*1),H;W(F)(O*1),H;A	H,(F)(Y*1)
A	l0+8(FP),M
A	164a,c;A	H,O;U	b2;ay:I	H,$244;V	ba;A	D,H;s	F,H;AB(H),H;I	H,$-112;Ac	b8;A$0,(F)(c*1);C	44(J),H;n$0,(F)(H*1);C	16(J),H;A(F)(H*1),H;L	H,H;Z	c3;C	20(J),O;A(F)(O*1),M;C(M)(K*1),c;I	T,c;AE	c2;z$2,M;L	M,M;Z	az;A	O,156a;C	4(J),N;A(F)(N*1),F;C(F)(K*4),K;B	G,D;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	152a,D
B	m+0(FP),G
B	192a,F;A	76a,N;A	156a,O;A	96a,J;B	184a,P;A	160a,Y;az:A(F)(Y*1),H;W(F)(O*1),H;A	H,(F)(Y*1)
A	l0+8(FP),M
A	164a,c;A	H,O;U	b2;b0:C	16(J),H;A(F)(H*1),H;L	H,H;Z	ca;C	20(J),O;A(F)(O*1),M;C(K)(M*1),P;I	T,P;AE	c9;z$2,M;L	M,M;Z	b1;A	O,156a;C	4(J),N;A(F)(N*1),F;C(F)(K*4),K;B	G,D;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	152a,D
B	m+0(FP),G
B	192a,F;A	76a,N;A	156a,O;A	96a,J;A	160a,Y;A	164a,c;b1:A(F)(Y*1),H;W(F)(O*1),H;A	H,(F)(Y*1)
A	l0+8(FP),M
B	184a,P;A	H,O;b2:I	D,N;V	ao;U	c8;b3:C	24(J),H;l$31,O;A	O,(F)(H*1);A$1,H;U	ah;b4:l$63,H;A	H,(F)(M*1);A	80a,D;W$2,D
A	l0+8(FP),M
A$1,H;U	ah;b5:l$31,H;AF$832,H;A	H,(F)(M*1);A	80a,D;W$2,D
A	l0+8(FP),M
A$1,H;U	ah;b6:A$2,H;U	bb;b7:l$63,H;A	H,(F)(M*1);U	b9;b8:l$15,H;AF$256,H;A	H,(F)(M*1);b9:A	80a,D;W$2,D
A	l0+8(FP),M
A$2,H;U	ah;ba:A$3,H;bb:
A	l0+8(FP),M
U	ah;bc:A	168a,H;n$1,(F)(H*1);A	D,(F)(P*1);A	180a,H;A	176a,O;A$15,D;U	bf;bd:A$1,D;U	bf;be:A	D,(F)(P*1);A$14,(F)(T*1);A	K,(F)(c*1);A$14,D;bf:A	D,84a;C	16(M),J;A(J)(F*1),J;A	J,116a;C-8(H),P;A	J,(F)(P*1);A(F)(O*1),P;W$12,P;C	8(M),T;A	T,172a;A(F)(P*1),P;A	P,88a;A(T)(F*1),Y;U	bh;bg:A	84a,D;B	H,G;A	180a,H
A	l0+8(FP),M
A	176a,O;A	88a,P;A	172a,T;B	N,F;A	J,Y;A	76a,N;A	116a,J;bh:A	M,c;A(c)(F*1),c;W$4,c;s	F,c;E(c),c;B	64(G),F;k	F,c;y	bo;B	56(G),F;AD$4,c;B(F)(c*1),K;B	8(F)(c*1),F;B	Ty7(SB),c;k	K,c;V	bn;B(F),N;W$-8,H;C(J)(P*4),M;B	G,D;A	Y,K;A	H,G;q$-24;R	N;q$24
B	m+0(FP),H
I	40(H),$0;V	bk;B	32(H),N
A	l0+8(FP),O
C	24(O),J;C	20(O),P;A	172a,T;A(N)(T*1),Y;W$12,Y;C	28(O),c;s	N,c;E(c),c;B	64(H),G;A(J)(N*1),K;A(P)(N*1),J;A(N)(Y*1),M;k	G,c;y	bm;B	56(H),N;AD$4,c;B(N)(c*1),P;B	8(N)(c*1),F;B	Ty7(SB),N;k	P,N;V	bl;A	D,92a;B(F),N;B	H,D;A	J,G;q$-24;R	N;q$24
B	m+0(FP),H
I	40(H),$0;V	bk;L	D,D;V	bi;B	32(H),N;A	172a,O;A(N)(O*1),J;C	12(J),P;A$0,(N)(P*1);A	92a,P;I	P,$15;Z	bg;A	176a,O;A(N)(O*1),J;C	12(J),P;A$0,(N)(P*1);A	84a,P;I	P,$15;Z	a1;X	D,D;U	bj;bi:A$-1,D;bj:A	180a,G;A	G,80(H)
A D,r0+16(FP)
d
bk:X	D,D
A D,r0+16(FP)
d
bl:B	P,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);bm:R	Tbnd(SB);bn:B	K,D;B	c,K;B	Ty5(SB),G;R	Tsig(SB);bo:R	Tbnd(SB);bp:A	D,(F)(P*1);X	D,D;U	bf;bq:A	80a,D;A	180a,H
A	l0+8(FP),M
A	176a,O;B	184a,P;U	cb;br:A	180a,H;A	176a,O;A$1,D;U	bf;bs:A	168a,J;n$1,(F)(J*1);A	D,(F)(P*1);A	180a,H
A	l0+8(FP),M
A	176a,O;A$15,D;U	bf;bt:A	180a,H
A	l0+8(FP),M
A	176a,O;A$1,D;U	bf;bu:A	168a,J;n$1,(F)(J*1);A	D,(F)(P*1);A	180a,H
A	l0+8(FP),M
A	176a,O;A$15,D;U	bf;bv:A	180a,H
A	l0+8(FP),M
A	176a,O;A$1,D;U	bf;bw:I	H,$224;V	bx;A$191,K;A$160,H;U	by;bx:I	H,$237;V	bz;A$159,K;A$128,H;by:C	45(J),O;n	BL,(F)(O*1);C	44(J),O;n	SIB,(F)(O*1);bz:A	D,(F)(P*1);A	172a,J;A$14,(F)(J*1);A$2,(F)(c*1);A	180a,H
A	l0+8(FP),M
A	176a,O;A$14,D;U	bf;c0:A	168a,J;n$1,(F)(J*1);A	D,(F)(P*1);A	180a,H
A	l0+8(FP),M
A	176a,O;A$15,D;U	bf;c1:A	180a,H
A	l0+8(FP),M
A	176a,O;A$1,D;U	bf;c2:A	168a,J;n$1,(F)(J*1);A	D,(F)(P*1);A	180a,H
A	l0+8(FP),M
A	176a,O;A$15,D;U	bf;c3:A	180a,H
A	l0+8(FP),M
A	176a,O;A$1,D;U	bf;c4:I	H,$240;V	c5;A$191,K;A$144,H;U	c6;c5:I	H,$244;V	c7;A$143,K;A$128,H;c6:C	45(J),O;n	BL,(F)(O*1);C	44(J),O;n	SIB,(F)(O*1);c7:A	D,(F)(P*1);A	172a,J;A$14,(F)(J*1);A$3,(F)(c*1);A	180a,H
A	l0+8(FP),M
A	176a,O;A$14,D;U	bf;c8:A	180a,H;A	176a,O;A	N,D;U	bp;c9:A	80a,D;A	180a,H
A	l0+8(FP),M
A	176a,O;B	184a,P;U	cb;ca:A	180a,H;A	176a,O;A$1,D;U	bf;cb:A	D,(F)(P*1);A$15,D;U	bf;cc:U	cc

TEXT ·Fn15582(SB),$0-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;L	K,K;V	a2;I	M,G;Z	a1;L	G,G;Z	a0;L	M,M;V	af;X	D,D
A D,r0+24(FP)
d
a0:X	D,D
A D,r0+24(FP)
d
a1:A$1,D
A D,r0+24(FP)
d
a2:L	G,G;Z	a4;L	M,M;Z	a3;A	K,H;Q(H)(F*1),H;w	K;U	a7;a3:X	D,D;U	a5;a4:X	D,D;a5:
A D,r0+24(FP)
d
a6:w	M;w	K;a7:Q	SIB,H;A	M,N;Q(N)(F*1),N;I	N,H;V	aa;L	H,H;Z	a8;A	K,H;Q(H)(F*1),H;L	H,H;V	a6;a8:C	1(M),K;A	K,K;Q(K)(F*1),K;I	K,$58;V	a9;X	D,D;U	ac;a9:X	D,D;U	a5;aa:X	D,D;U	a5;ab:w	D;ac:C(D)(G*1),K;A	K,K;Q(K)(F*1),K;C(D)(M*1),H;C	2(H),H;A	H,H;Q(H)(F*1),H;I	H,K;V	ad;L	K,K;V	ab;A$1,D;U	a5;ad:X	D,D
A D,r0+24(FP)
d
ae:w	G;w	M;af:A	G,K;Q(K)(F*1),K;A	M,H;Q(H)(F*1),H;I	H,K;V	ag;L	K,K;V	ae;A$1,D;U	a5;ag:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn15685(SB),$120-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;B	F,96a;A	80(D),K;A	K,60a;C-112(K),F;A	F,80(D);W$-100,K;A	K,92a;X	G,G;A$100,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);A	60a,F;C-92(F),H
A	l0+8(FP),N
B	96a,O;A	N,(O)(H*1);C	12(N),H;A(H)(O*1),H;L	H,H;Z	a0;A	H,H;A(H)(O*1),M;C-100(F),H;A	M,(O)(H*1);U	a1;a0:
A	l2+16(FP),M
a1:B	·_consts+928(SB),H;A(H)(O*1),K
A	l3+20(FP),H
L	H,H;A$32,H;A$33,N;t	N,H;L	K,K;Z	a4;A	K,72a;A	M,64a;A	H,76a
B	m+0(FP),D
B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;C-61(D),G
B	m+0(FP),F
B	32(F),H;I	G,$-60;AE	a3;A	D,80a;B	H,104a;A	60a,N;C-8(N),O;A	O,88a;A	D,(H)(O*1);Q	AL,J;L	J,J;V	a2;A	J,56a;R ·gcasmH104(SB);A	56a,D;L	D,D
B	m+0(FP),F
B	104a,H;A	60a,N;A	88a,O;A	D,J;A	80a,D;a2:Z	a9;C-12(N),P;A	P,84a;A	D,G;A$60,D;B	F,K;X	F,F;DIVL	J;A	D,(H)(P*1);X	D,D;U	a8;a3:A	60a,F;A	64a,M;B	H,O;A	76a,H;a4:AA$0,H;AC	a5;C-80(F),N;A$1,(O)(N*1);a5:B	·_consts+936(SB),N;A(O)(N*1),N;A	H,J;AF$4,H;W$-88,F;L	N,N;t	H,J;A	J,(O)(F*1)
B	m+0(FP),D
A	92a,K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn15668(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a6
d
a6:A	60a,D;A	D,80(F)
d
a7:A	80a,G
B	m+0(FP),K
A	60a,N;A	88a,O;A	F,D;a8:A	D,68a;A(O)(H*1),F;AK	D,F;C(F)(N*1),F;C-76(F),F;B	K,D;A	F,K;A	G,M;A	72a,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	68a,F;w	F;B	104a,H;A	84a,N;A(N)(H*1),O;I	O,F;AI	a7
B	m+0(FP),F
U	a3;a9:R	Tdiv(SB);AU	D,D

TEXT ·Fn1575(SB),$104-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AV	AL,(D);C	28(M),K;l$-8,K;B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;A	D,68a;B	32(G),F;C	16(D),H
A	l2+16(FP),M
A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B	H,80a;B$94489280513,N;B	N,(F)(H*1);L	M,M;Z	a0;B	F,88a;C	20(D),K;B	G,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	68a,D
B	m+0(FP),G
B	88a,F
A	l2+16(FP),M
a0:C(D)(M*1),H;C	20(H),H;A	H,H;n$0,(F)(H*1)
A	l4+24(FP),K
W$28,K;l$-8,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;A	D,64a;B	32(G),F;C	16(D),H
A	l4+24(FP),M
A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B	H,72a;B$94489280513,N;B	N,(F)(H*1);L	M,M;Z	a1;B	F,88a;C	20(D),K;B	G,D
A	l3+20(FP),G
B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	64a,D
B	m+0(FP),G
B	88a,F
A	l4+24(FP),M
a1:C(D)(M*1),H;C	20(H),H;A	H,H;n$0,(F)(H*1)
A	l0+8(FP),K
A	D,M;B	G,D;A	68a,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn1571(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;A	D,60a;B	32(F),G;A	68a,K;C	4(K),H;Q(H)(G*1),H;AA$6,H;AE	a2;B	80a,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;V	a2;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G;A	60a,D
B	m+0(FP),F
a2:A	64a,K;C	4(K),H;Q(G)(H*1),H;AA$6,H;AE	a5;B	72a,H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;V	a5;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:X	D,D
A D,r0+32(FP)
d
a4:A	60a,D;a5:
A D,r0+32(FP)
d

TEXT ·Fn16147(SB),$72-24
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),H;A	H,48a;C-32(H),F;B	32(D),N;A	F,80(D);L	K,K;Z	a5
A	K,l0+8(FP)
C	20(K),F;A(F)(N*1),O;L	O,O;AN	a4;C-1(O),J;A	J,(N)(F*1);C	28(K),F;A(F)(N*1),F;I	O,$1;Z	a0;C(F)(O*4),J;C-8(J),J;A	J,J;A(J)(N*1),J;U	a1;a0:X	J,J;a1:C	16(K),P;A	J,(N)(P*1);C(F)(O*4),F;C-4(F),F;A	F,F;A(F)(N*1),G;A$0,(N)(F*1);L	G,G;Z	a4;A	G,F;A(N)(F*1),F;I	F,$3;V	a2;C	16(G),F;v(N)(F*1),X0;U	a3;a2:A	G,52a;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn16148(SB);v 16a,X0
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),N;A	52a,G
A	l0+8(FP),K
a3:v	X0,56a;C	12(K),F;A(F)(N*1),K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn16146(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;v	56a,X0;U	a6;a4:C-16(H),F;A$9007568,(N)(F*1);W$-16,H;A$10,G;A$9742251,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn16140(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),D
A	l0+8(FP),G
W$8,G;A$10,(D)(G*1);Ah	X0,X0;U	a6;a5:A	F,O;A$9007568,(N)(O*1);X	K,K;A$10,G;A$9742251,M;A	F,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn16140(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;Ah	X0,X0;a6:A	48a,D;A	D,80(F)
v X0,r0+16(FP)
d
a7:Ah	X0,X0
v X0,r0+16(FP)
d

TEXT ·Fn16197(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
AV	AL,(D);L	K,K;Z	a8;B	32(D),F;W$12,K;A(K)(F*1),K;L	K,K;Z	a7;W$4,K;A(K)(F*1),D;L	G,G;Z	a6;L	D,D;Z	a5;C	4(D),K;A(K)(F*1),K;I	K,$2;Z	a4;I	K,$18;Z	a4;C	4(G),K;A(F)(K*1),K;I	K,$18;Z	a3;C	12(G),K;A(K)(F*1),K;L	K,K;V	a0;A	G,K;U	a1;a0:C	4(K),H;A(H)(F*1),H;I	H,$14;Z	a1;I	H,$17;V	a9;A	G,K;a1:I	K,D;Z	a2;C	24(K),G;A(G)(F*1),G;L	G,G;V	af;U	ab;a2:X	D,D
A D,r0+16(FP)
d
a3:X	D,D
A D,r0+16(FP)
d
a4:X	K,K;U	a9;a5:X	D,D
A D,r0+16(FP)
d
a6:
A D,r0+16(FP)
d
a7:X	D,D
A D,r0+16(FP)
d
a8:X	D,D
A D,r0+16(FP)
d
a9:A	K,D
A D,r0+16(FP)
d
aa:A	G,K;ab:C	20(K),G;A(G)(F*1),G;L	G,G;Z	ad;I	G,D;Z	ac;C	24(G),K;A(K)(F*1),K;L	K,K;Z	aa;U	a9;ac:X	D,D
A D,r0+16(FP)
d
ad:X	D,D
A D,r0+16(FP)
d
ae:A	K,G;af:C	4(G),K;A(K)(F*1),K;I	K,$14;Z	ag;I	K,$17;V	ah;ag:C	24(G),K;A(K)(F*1),K;L	K,K;V	ae;A	G,K;U	ab;ah:A	G,K;U	a9

TEXT ·Fn16337(SB),$88-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AV	AL,(D);L	K,K;V	a0;X	D,D;U	aa;a0:B	32(D),P;A	K,T;A(T)(P*1),Y;L	Y,Y;Z	a1;X	D,D;U	aa;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
B	·_consts+944(SB),Y;A$0,(P)(Y*1);C	320(K),Y;A(Y)(P*1),c;L	c,c;Z	a7;A(T)(P*1),c;L	c,c;V	a7;B	T,72a;A	Y,68a;W$2708,K;B D,(g);A K,8a;R ·gcasmFwdFn16669(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ac;B	32(G),P;L	D,D;Z	a2;B	G,D
A	l1+12(FP),G
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
U	a7;a2:
A	l0+8(FP),K
C	2760(K),T;A(T)(P*1),T;L	T,T;Z	a3;B	G,D
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
U	a7;a3:B	72a,T;A(T)(P*1),T;L	T,T;Z	a4;X	T,T;U	a5;a4:C	128(K),T;A(T)(P*1),T;a5:L	T,T;Z	a6;B	G,D
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
U	a7;a6:B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn16897(SB)
B	m+0(FP),D
I	40(D),$0;V	ac;B	32(D),P;A	68a,T;A$0,(P)(T*1)
A	l0+8(FP),K
C	328(K),T;w(P)(T*1);C	324(K),T;w(P)(T*1)
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
a7:C	332(K),T;A$1,(P)(T*1);C	12(K),Y;A(Y)(P*1),c;W$72,c;s	c,P;E(P),P;B	64(D),c;k	c,P;y	ah;B	56(D),c;AD$4,P;B(P)(c*1),F;B	8(P)(c*1),P;B	Ty9(SB),c;k	F,c;V	ag;A	T,68a;A	Y,64a;B(P),T;A	H,O;A	N,J;B	P,F;A	G,H;A	M,N;A$23,G;X	M,M;q$-24;R	T;q$24
B	m+0(FP),P
I	40(P),$0;V	ac;B	32(P),T;I	D,$-1;Z	a8;A	68a,Y;U	a9;a8:A	68a,Y;A(Y)(T*1),c;I	c,$2;Z	ab;a9:A$0,(T)(Y*1);aa:
A D,r0+32(FP)
d
ab:
A	l0+8(FP),K
C	136(K),Y;w(T)(Y*1);A	64a,c;A(c)(T*1),c;W$72,c;s	c,T;E(T),T;B	64(P),c;k	c,T;y	af;B	56(P),c;AD$4,T;B(T)(c*1),D;B	8(T)(c*1),F;B	Ty9(SB),T;k	D,T;V	ae;A	Y,68a;B(F),T;B	P,D;A$23,G;X	M,M
A	l1+12(FP),H
A	l2+16(FP),N
A	l3+20(FP),O
A	l4+24(FP),J
q$-24;R	T;q$24
B	m+0(FP),P
I	40(P),$0;Z	ad;ac:X	D,D
A D,r0+32(FP)
d
ad:B	32(P),G;A	68a,F;AH(G)(F*1)
A D,r0+32(FP)
d
ae:B	T,K;B	Ty5(SB),G;R	Tsig(SB);af:R	Tbnd(SB);ag:B	F,D;B	c,K;B	Ty5(SB),G;R	Tsig(SB);ah:R	Tbnd(SB);AU	D,D

TEXT ·Fn1644(SB),$104-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,88a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),N;I	N,$1;V	a7
A	G,l1+12(FP)
C	56(K),N;Q(N)(F*1),N;C	48(K),O;I	N,$6;Z	a2;I	N,$1;V	a0;X	N,N;U	a5;a0:
A	K,l0+8(FP)
A	H,72a;A	O,68a;A	O,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a1;B	32(F),H
A	l1+12(FP),G
A	l0+8(FP),K
A	88a,M;A	D,N;B	H,F
B	m+0(FP),D
A	72a,H;U	a3;a1:B	F,D;A$9,G;A$1,F;A$5,K;A	68a,H;U	a8;a2:A	O,N;A(N)(F*1),N;L	N,N;V	a3;X	N,N;U	a5;a3:C	16(N),O;A(F)(O*1),O;L	O,O;Z	a4;W$20,N;U	a5;a4:X	N,N;a5:C	16(K),O;A(O)(F*1),O;C-16(O),J;A	J,J;A(J)(F*1),J;L	J,J;Z	a6;A	N,80a;A	J,H;A(H)(F*1),H;U	ac;a6:C	16(O),N;A(N)(F*1),N;W$4,N;A(F)(N*1),N;A	H,O;A	N,(F)(O*1);X	K,K;A$9202913,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;U	aa;a7:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$1,G;X	F,F;X	K,K;X	H,H;a8:X	M,M;A	H,N;A	K,H;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:
d
aa:A	88a,D;A	D,80(F)
d
ab:
A	l1+12(FP),G
A	88a,M;A	80a,N;A	D,H
B	m+0(FP),D
ac:C	4(H),O;A(F)(O*1),O;C-1(O),J;I	J,$8;AI	ad;I	O,$1;Z	ar;I	O,$9;V	ae;U	af;ad:I	O,$11;Z	aj;I	O,$13;Z	af;I	O,$14;Z	aj;ae:W$20,H;A(F)(H*1),H;L	H,H;Z	ah;C	4(H),O;A(F)(O*1),O;I	O,$1;Z	ac;U	ag;af:A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn15418(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;V	ab;U	ai;U	ar;ag:X	K,K;U	ak;ah:X	K,K;U	ak;ai:B	G,D
A	l1+12(FP),G
A	88a,M;A	80a,N;X	K,K;U	ak;aj:X	K,K;ak:I	K,N;Z	am;L	N,N;Z	al;L	K,K;V	ap;X	K,K;U	an;al:X	K,K;U	an;am:A$1,K;an:W$8,G;L	K,K;A$2,K;A$3,H;t	H,K;A	K,(F)(G*1);B	D,F;U	aa;ao:w	N;w	K;ap:A	N,H;Q(F)(H*1),H;A	K,O;Q(F)(O*1),O;I	O,H;V	aq;L	H,H;V	ao;A$1,K;U	an;aq:X	K,K;U	an;ar:A	H,76a;C	36(H),O;A(F)(O*1),J;L	J,J;Z	as;A	O,92a;C	12(J),H;A(F)(H*1),K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn15581(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	au;B	F,D
A	l1+12(FP),G
A	88a,M;A	80a,N;B	H,F;A	76a,H;as:C	44(H),O;A(O)(F*1),O;L	O,O;V	ax;at:W$20,H;A(F)(H*1),H;L	H,H;Z	aw;C	4(H),O;A(F)(O*1),O;I	O,$1;Z	ar;U	av;au:A	92a,O;A(O)(H*1),O;W$8,O;A(O)(H*1),K;B	F,D
A	l1+12(FP),G
A	88a,M;A	80a,N;B	H,F;U	ak;av:X	K,K;U	ak;aw:X	K,K;U	ak;ax:C	36(O),J;A(F)(J*1),K;L	K,K;Z	b0;A	O,84a;A	J,92a;B	·_consts+64(SB),H;A(H)(F*1),G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn1579(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	ay;B	F,D
A	l1+12(FP),G
A	88a,M;A	80a,N;A	84a,O;B	H,F;A	76a,H;U	b0;ay:A	92a,M;A(M)(H*1),M;W$12,M;A(M)(H*1),M;L	M,M;Z	az;B	F,D
A	l1+12(FP),G
A	88a,M;A	80a,N;A	84a,O;B	H,F;A	76a,H;U	b0;az:A	84a,M;W$8,M;A(M)(H*1),K;B	F,D;A$8565601,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn15581(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	b1;B	F,D
A	l1+12(FP),G
A	88a,M;A	80a,N;A	84a,O;B	H,F;A	76a,H;b0:W$24,O;A(O)(F*1),O;L	O,O;V	ax;U	at;b1:A	84a,D;W$12,D;A(D)(H*1),D;L	D,D;Z	b2;W$40,D;A(D)(H*1),D;A	D,G;Q(G)(H*1),G;L	G,G;Z	b2
A	l1+12(FP),G
A	88a,M;A	80a,N;A	D,K;B	F,D;B	H,F;U	ak;b2:B	F,D
A	l1+12(FP),G
A	88a,M;A	80a,N;X	K,K;B	H,F;U	ak

TEXT ·Fn16627(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	8(K),N;A(N)(F*1),F;L	F,F;V	a0;X	D,D;U	a4;a0:AA$0,F;AC	a1;X	D,D;U	a4;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,68a;u$1,F;I	F,$128;A$128,N;CMOVLCC	N,F;A	F,64a;A	F,K;A$2,G;A$9134275,M;A$3692,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18720(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;Z	a2;A	D,60a;B	32(F),H;A	68a,N;A(N)(H*1),O;A	64a,J
A	l0+8(FP),P
A	D,G;X	K,K;U	a6;a2:X	D,D;U	a4;a3:X	D,D
A D,r0+24(FP)
d
a4:
A D,r0+24(FP)
d
a5:W$2,D;A	T,K;a6:I	O,$2;AE	a7;A	P,T;A(T)(H*1),Y;A	Y,c;f(H)(c*1),c;W$-2,O;A	O,(H)(N*1);W$2,Y;A	Y,(H)(T*1);A	c,T;z$8,c;u$8,T;AF	T,c;A	D,T;AS	c,(H)(T*1);C	1(K),T;I	J,T;V	a5;U	a8;a7:I	K,J;V	a9;a8:
A	l1+12(FP),N
A	N,N;B	N,72a;A(N)(H*1),K;B	F,D;A$9134275,G;A$3702,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),G
A	l2+16(FP),F
A	F,F;A	64a,K;A	K,(G)(F*1);B	72a,F;A	60a,K;A	K,(G)(F*1);A$1,D;U	a4;a9:B	F,D;A	G,K;A$9134275,G;A$3698,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	D,D
A D,r0+24(FP)
d

TEXT ·Fn16802(SB),$96-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;C	924(K),H;A$0,(F)(H*1);C	2212(K),N;C	2208(K),O;C	464(K),J;A(J)(F*1),J;A(N)(F*1),N;A(O)(F*1),O;L	J,J;Z	a0;C	596(K),J;A(J)(F*1),J;L	J,J;V	ac;a0:
A	K,l0+8(FP)
A	H,84a;C	2396(K),J;A(J)(F*1),J;L	J,J;V	a3;C	2296(K),J;A(J)(F*1),J;L	O,O;V	a1;L	J,J;V	a2;A$2,D
A D,r0+32(FP)
d
a1:L	J,J;V	a2;A	O,J;U	a6;a2:C	2300(K),P;A(P)(F*1),N;U	a6;a3:I	J,$1;V	a5;L	O,O;Z	a4;A	O,J;U	a6;a4:A$2,D
A D,r0+32(FP)
d
a5:L	O,O;Z	ab;A	O,J;a6:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,76a;A	J,80a;A	G,K;A$16,G;A$2,M;B D,(g);A K,8a;B G,16a;A M,24a;R ·gcasmFwdFn18870(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;Z	a7;B	F,D
A	l1+12(FP),K
A$2,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn18859(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;Z	a7;B	F,D
A	l1+12(FP),K
A	80a,G;A	76a,M;A$2,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18873(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;Z	a7;B	F,D
A	l1+12(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn18860(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;L	D,D;V	aa;B	G,F;a7:B	F,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$9121362,K;A$599,G;A$8710129,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a8
A	l0+8(FP),K
A$80,G;A$786691,M;X	H,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:X	D,D
A D,r0+32(FP)
d
a9:X	D,D
A D,r0+32(FP)
d
aa:B	32(G),G;A	84a,F;A$1,(G)(F*1);A$1,D
A D,r0+32(FP)
d
ab:A$2,D
A D,r0+32(FP)
d
ac:A$2,D
A D,r0+32(FP)
d

TEXT ·Fn16828(SB),$72-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;C	8(G),H;A(H)(F*1),N;I	N,$2;AE	a4;A	G,G;A(F)(G*1),O;C	1(O),J;A	O,P;C-2(N),T;W$2,O;Q(J)(F*1),J;Q(F)(P*1),P;A	T,(F)(H*1);A	O,(F)(G*1);I	N,$2;V	a4;z$8,P;AF	J,P;I	P,$772;V	a3;I	M,$2048;V	a0;A$1,D;U	a2;a0:C	36(K),G;A$772,(F)(G*1);B D,(g);A K,8a;R ·gcasmFwdFn16676(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;L	D,D;Z	a1;A$1,D;U	a2;a1:B	G,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$9121362,K;A$2146,G;A$8564350,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),K
A$80,G;A$786691,M;X	H,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;X	D,D;a2:
A D,r0+32(FP)
d
a3:B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$9121362,K;A$2135,G;A$8564350,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),K
A$47,G;A$116,M;X	H,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;X	D,D
A D,r0+32(FP)
d
a4:B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$9121362,K;A$2125,G;A$8564350,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),K
A$50,G;A$159,M;X	H,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:X	D,D
A D,r0+32(FP)
d
a6:X	D,D
A D,r0+32(FP)
d

TEXT ·Fn16845(SB),$72-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;C	8(G),H;A(H)(F*1),M;L	M,M;Z	a2;A	G,G;A(F)(G*1),N;A	N,O;Q(F)(O*1),O;C-1(M),J;A	J,(F)(H*1);C	1(N),P;A	P,(F)(G*1);I	O,J;AG	a2;j	O,M;AH	M;A	M,(F)(H*1);C(N)(O*1),H;C	1(H),H;A	H,(F)(G*1);C	828(K),G;A(F)(G*1),G;I	G,O;V	a1;L	O,O;Z	a0;C	764(K),G;U	a7;a0:X	G,G;U	a4;a1:B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9123752,K;A$66,G;A$8894620,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a3
A	l0+8(FP),K
A$40,G;A$337,M;X	H,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	D,D
A D,r0+32(FP)
d
a2:B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9123752,K;A$60,G;A$8894620,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a3
A	l0+8(FP),K
A$50,G;A$336,M;X	H,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	D,D
A D,r0+32(FP)
d
a3:X	D,D
A D,r0+32(FP)
d
a4:L	G,G;Z	a5;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9123752,K;A$80,G;A$8894620,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a3
A	l0+8(FP),K
A$40,G;A$337,M;X	H,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	D,D
A D,r0+32(FP)
d
a5:C	900(K),G;A$1,(F)(G*1);A$1,D
A D,r0+32(FP)
d
a6:AH	O;w	P;w	G;a7:A	P,H;Q(H)(F*1),H;A	G,M;Q(M)(F*1),M;I	M,H;V	a8;I	O,$1;V	a6;X	G,G;U	a4;a8:j	M,H;A	H,G;U	a4

TEXT ·Fn16956(SB),$96-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	F,76a;W$-16,F;A	F,80(D);A	M,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn20023(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;AP	a0;B	F,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A$9133899,K;A$985,G;A$8513245,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
A$80,G;A$524295,M;X	H,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;X	D,D;U	a6;a0:A	D,80a;A	76a,M;W$-4,M;A	M,84a
A	l1+12(FP),K
A	D,G;A$3,H;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18857(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	a3;B	F,D
A	l2+16(FP),K
A	84a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn20023(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;A	80a,O;I	D,O;V	a3
A	l0+8(FP),K
C	12(K),O;B	32(F),J;A(J)(O*1),O;C	116(O),P;A(J)(P*1),P;W$40,P;Q(J)(P*1),P;AA$3,P;AE	a1;A	O,O;A(J)(O*1),O;I	O,$772;Ac	a1;I	O,$65536;Z	a1;B	F,D
A	l1+12(FP),G
A$4096,M
A	l2+16(FP),H
A	l3+20(FP),N
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16753(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	a2;a1:A$1,D;U	a6;a2:X	D,D;U	a6;a3:B	F,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A$9133899,K;A$991,G;A$8513245,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
A$80,G;A$786691,M;X	H,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:X	D,D;a6:A	76a,G;A	G,80(F)
A D,r0+24(FP)
d

TEXT ·Fn17472(SB),$56-20
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),G;U	a1;a0:w	K;a1:A	K,F;Q(G)(F*1),F;L	F,F;Z	a7;I	F,$34;Z	a4;AB	DL,F;I	F,$127;AG	a2;B	·_consts+952(SB),H;C(H)(F*2),F;A	F,F;f(F)(G*1),F;AA$3,F;SETCS	DL;Q	DL,F;U	a3;a2:X	F,F;a3:L	F,F;V	a0;U	a5;a4:C	1(K),F;A	F,H;Q(H)(G*1),G;L	G,G;Z	a7;A	F,K;a5:
B	D,m+0(FP)
A	K,44a;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;L	D,D;AN	a6
B	m+0(FP),G
B	32(G),G;A	44a,F;C(D)(F*1),K;C-1(K),K;A	K,H;Q(H)(G*1),H;C(D)(F*1),M;I	H,$34;Z	a9;C(D)(F*1),K;C-2(K),K;U	ad;a6:X	D,D;U	a8;a7:X	D,D
A D,r0+16(FP)
d
a8:
A D,r0+16(FP)
d
a9:C-2(M),H;I	F,H;V	aa;X	D,D;U	a8;aa:A	K,K;n$0,(G)(K*1);ab:A	F,D;U	a8;ac:AH	K;A	M,H;ad:AB	SIB,H;I	H,$127;AG	ae;B	·_consts+952(SB),M;C(M)(H*2),H;A	H,H;f(H)(G*1),H;AA$3,H;SETCS	SIB;Q	SIB,H;U	af;ae:X	H,H;af:L	H,H;Z	ab;C	1(K),H;A	H,M;n$0,(G)(M*1);I	K,F;AE	ag;A	K,M;Q(M)(G*1),M;I	M,$34;V	ac;A	H,M;U	a9;ag:X	D,D;U	a8

TEXT ·Fn17525(SB),$56-20
S
B m+0(FP),D
E l0+8(FP),K
A	K,G;s	32(D),G;A(G),K;B D,(g);A K,8a;R ·gcasmFwdFn19065(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5
A	l0+8(FP),F
W$4,F;B	32(G),K;I	D,$204;AI	a3;C-21(D),H;I	H,$1;AI	a0;I	D,$21;Z	a7;I	D,$22;V	a4;A	F,G;A(K)(G*1),G;W$8,G;A(K)(G*1),D;W$4,D
A D,r0+16(FP)
d
a0:I	D,$23;Z	a2;I	D,$25;Z	a1;I	D,$26;V	a4;A	F,G;A(K)(G*1),G;W$4,G;A(G)(K*1),D;W$8,D
A D,r0+16(FP)
d
a1:A	F,G;A(K)(G*1),G;W$8,G;A(K)(G*1),D;W$4,D
A D,r0+16(FP)
d
a2:A	F,G;A(K)(G*1),G;W$12,G;A(K)(G*1),D;W$8,D
A D,r0+16(FP)
d
a3:I	D,$205;Z	ab;I	D,$786;Z	aa;I	D,$1059;Z	a9;a4:A	F,F;A(K)(F*1),D;A	D,F;A(K)(F*1),F;I	F,$4;Z	a8;B	G,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$9133598,K;A$301,G;A$8482859,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$46,K;A$152,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:X	F,F;a7:A	F,D
A D,r0+16(FP)
d
a8:W$4,D
A D,r0+16(FP)
d
a9:A	F,G;A(K)(G*1),G;W$12,G;A(K)(G*1),D;W$8,D
A D,r0+16(FP)
d
aa:A	F,G;A(K)(G*1),G;W$12,G;A(K)(G*1),D;W$4,D
A D,r0+16(FP)
d
ab:A	F,G;A(K)(G*1),G;W$20,G;A(G)(K*1),D;W$4,D
A D,r0+16(FP)
d

TEXT ·Fn17685(SB),$104-44
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
E l6+32(FP),J
AV	AL,(D);I	H,$1;AG	a0;B	32(D),F;C	8(K),P;A(P)(F*1),P;W$4,P;A(P)(F*1),P;L	P,P;Z	a0;C	12(K),P;A(P)(F*1),P;W$4,P;A(P)(F*1),P;L	P,P;V	a1;a0:B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;R ·gcasmFwdFn17791(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;V	aa
A D,r0+40(FP)
d
a1:L	M,M;Z	a2;L	H,H;Z	a9;L	M,M;a2:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
A	O,l5+28(FP)
A	J,l6+32(FP)
V	a3;I	H,$1;Z	a8;a3:
A	K,l0+8(FP)
B D,(g);A K,8a;R ·gcasmFwdFn17759(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	aa;L	D,D;V	a4;B	G,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;A$9127586,K;A$902,G;A$8784546,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;A$16,K;A$524304,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	aa;X	D,D
A D,r0+40(FP)
d
a4:A	D,92a
A	l0+8(FP),K
A	l2+16(FP),M
X	H,H
A	l6+32(FP),N
A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn17790(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	aa;L	D,D;V	a5;X	G,G;U	a7;a5:B	32(F),O
A	l5+28(FP),J
A	J,J;A(O)(J*1),M
A	l4+24(FP),J
A	J,J;A(O)(J*1),H;B	F,D
A	l0+8(FP),K
A	l1+12(FP),G
A	l6+32(FP),N
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn17790(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	aa;L	D,D;V	a6;X	G,G;U	a7;a6:B	F,D
A	l0+8(FP),K
A	l1+12(FP),G
A	92a,M;A	G,H
A	l6+32(FP),N
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn17778(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	aa;L	D,D;AO	CL;Q	CL,G;a7:A	G,88a;B	F,D;A	92a,K;B D,(g);A K,8a;R ·gcasmFwdFn17756(SB)
B	m+0(FP),G
I	40(G),$0;V	aa;A	88a,D
A D,r0+40(FP)
d
a8:A	O,O;A(F)(O*1),M;A	N,O;A(F)(O*1),H;A	J,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn17790(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	aa
A D,r0+40(FP)
d
a9:X	H,H;A	J,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn17790(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Z	ab;aa:X	D,D
A D,r0+40(FP)
d
ab:
A D,r0+40(FP)
d

TEXT ·Fn17698(SB),$96-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),N;A	N,56a;C-16(N),O;A	O,80(D);A	G,O;B	O,80a;A(O)(F*1),O;C-4(N),J;A	J,68a;A	O,(F)(J*1);C-4(N),G;X	K,K;A$24167288,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17080(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;L	D,D;V	a0;B	F,D;X	K,K;A$24167288,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17094(SB)
B	m+0(FP),F
I	40(F),$0;V	a6;X	D,D;U	a8;a0:A	D,64a;A	D,K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn17697(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;L	D,D;Z	a5;B	32(G),F;A	64a,H;A	H,N;A(F)(N*1),N;I	N,$1;V	a1;C	24(D),N;A$1,(F)(N*1);a1:A	D,60a;A	D,K;X	M,M;B	G,D;A	M,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17632(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;L	D,D;Z	a4
A	l0+8(FP),H
L	H,H;V	a2;B	F,D;U	a3;a2:B	32(F),G;A	H,H;B	H,72a;A(H)(G*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn17755(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F;B	72a,H;A	60a,M;A	M,(F)(H*1);a3:A	64a,K;A$24167288,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17094(SB)
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),G;A	68a,K;A(K)(G*1),K;B	80a,H;A	K,(G)(H*1);A	60a,D;U	a8;a4:B	F,D;A	60a,K;B D,(g);A K,8a;R ·gcasmFwdFn17755(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A	64a,K;A$24167288,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17094(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A$9135555,K;A$895,G;A$8553110,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A$16,K;A$129,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	a6;X	D,D;U	a8;a5:B	G,D;A	64a,K;A$24167288,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17094(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:X	D,D
A D,r0+24(FP)
d
a7:X	D,D;a8:A	56a,G;A	G,80(F)
A D,r0+24(FP)
d

TEXT ·Fn17842(SB),$104-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	96(D),N;A	F,O;j	N,F;B	32(D),N;I	F,$65536;AP	a0;R Hp32(SB);U	as;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
C-32(O),F;A	F,80(D);L	H,H;Z	a1;X	F,F;U	a2;a1:C	104(K),G;A(G)(N*1),K;B D,(g);A K,8a;R ·gcasmFwdFn17283(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;L	D,D;Z	a4;A	D,H;A	H,F;B	G,D;a2:A	H,80a;A	F,68a;A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn17286(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A	80a,K;B D,(g);A K,8a;R ·gcasmFwdFn17288(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),F;L	D,D;V	a3;X	D,D;U	ac;a3:A	D,76a;U	a8;a4:X	D,D;a5:W$32,80(G)
A D,r0+24(FP)
d
a6:X	D,D
A D,r0+24(FP)
d
a7:A	H,D;B	F,G;B	O,F;a8:
A	l0+8(FP),H
W$40,H;A	H,84a;A(H)(F*1),F;A	D,K;A	80a,M;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17649(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),O;L	D,D;Z	ab;A	76a,H;C	4(H),J;A(O)(J*1),J;L	J,J;Z	a7
A	l0+8(FP),K
A	K,J;A(J)(O*1),P;j$-128,P;s	P,O;E(O),O;B	64(F),P;k	P,O;y	ar;B	56(F),P;AD$4,O;B(O)(P*1),D;B	8(O)(P*1),O;B	Ty10(SB),P;k	D,P;V	aq;B	J,88a;B(O),J;B	F,D
A	l1+12(FP),G
A	l2+16(FP),M
A	80a,N;B	O,F;q$-32;R	J;q$32
B	m+0(FP),O
I	40(O),$0;V	a6;B	32(O),F;L	D,D;V	a9;B	O,G;X	D,D;U	ac;a9:A	84a,N;A(N)(F*1),M;B	O,D
A	l1+12(FP),K
A	K,G;A	80a,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17364(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;L	D,D;Z	aa;B	32(F),O;B	88a,J;A(J)(O*1),J;j$-128,J;s	J,O;E(O),O;B	64(F),J;k	J,O;y	ap;B	56(F),J;AD$4,O;B(O)(J*1),D;B	8(O)(J*1),O;B	Ty10(SB),K;k	D,K;V	ao;B(O),J;B	F,D
A	l0+8(FP),K
A	l1+12(FP),G
A	G,M;A	76a,H;A	80a,N;B	O,F;q$-32;R	J;q$32
B	m+0(FP),O
I	40(O),$0;V	a6;B	32(O),F;L	D,D;AO	CL;Q	CL,G;A	G,D;B	O,G;U	ac;aa:B	F,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A$9127565,K;A$1405,G;A$8437743,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A$16,K;A$165,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F;B	D,G;X	D,D;U	ac;ab:B	F,G;B	O,F;X	D,D;ac:A	D,72a;A	80a,H;L	H,H;Z	ag;C	36(H),M;A(F)(M*1),N;L	N,N;V	af;C	24(H),M;A(F)(M*1),N;C-1(N),O;A	O,(F)(M*1);C	32(H),M;A(F)(M*1),O;C	20(H),J;A(F)(J*1),J;C(J)(N*4),N;C-4(N),N;A	N,N;A(F)(N*1),N;I	N,O;AC	ah;A	O,J;j	N,O;C	12(H),P;A(F)(P*1),T;A	T,Y;j	O,T;A	T,(F)(P*1);C-1(Y),P;l$15,P;AA$0,O;AC	ae;AH	O;L	P,P;Z	ad;AH	P;U	ae;ad:C	4(H),T;A(F)(T*1),Y;W$320,Y;A(F)(Y*1),Y;A	Y,(F)(T*1);A$15,P;ae:C	1(N),T;I	J,T;V	aj;U	ah;af:C-1(N),H;A	H,(F)(M*1);ag:B	G,D;A	68a,K;B D,(g);A K,8a;R ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;V	a6;A	72a,D;U	a5;ah:W$40,H;A$0,(F)(H*1);A	N,(F)(M*1);U	ag;ai:W$-2,O;A	J,P;aj:L	P,P;V	ak;C	4(H),J;A(F)(J*1),P;W$320,P;A(F)(P*1),P;A	P,(F)(J*1);A$15,J;U	al;ak:C-1(P),J;al:L	J,J;Z	am;AH	J;U	an;am:C	4(H),P;A(F)(P*1),T;W$320,T;A(F)(T*1),T;A	T,(F)(P*1);A$15,J;an:I	O,$2;V	ai;U	ah;ao:B	Ty5(SB),G;R	Tsig(SB);ap:R	Tbnd(SB);aq:B	P,K;B	Ty5(SB),G;R	Tsig(SB);ar:R	Tbnd(SB);as:U	as

TEXT ·Fn17900(SB),$96-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	12(K),H;A(H)(F*1),H;C	12(G),M;A(M)(F*1),M;I	M,H;V	a1
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
C	8(K),H;A(H)(F*1),H;C	8(G),M;A(M)(F*1),M;L	M,M;A$0,N;t	H,N;L	N,N;V	a3;L	H,H;V	a0;L	M,M;AO	SIB;Q	SIB,H;U	a6;a0:A$-1,D
A D,r0+16(FP)
d
a1:A$1,D;A$-1,G;Af	G,D
A D,r0+16(FP)
d
a2:A	76a,H;w	H;A	64a,M;w	M;B	G,D;a3:A	H,76a;A	M,64a;A	H,G;B	G,80a;s	F,G;AB(G),K;B D,(g);A K,8a;R ·gcasmFwdFn18778(SB);E 16a,D;A	D,60a;A	64a,G;A	G,G
B	m+0(FP),D
s	32(D),G;AB(G),K;B D,(g);A K,8a;R ·gcasmFwdFn18778(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	60a,H;I	D,H;V	a4;B	80a,M;Q(M)(F*1),M;L	M,M;V	a2;A	H,D;U	a5;a4:A	D,K;A	H,D;A	K,H;a5:j	H,D
A	l1+12(FP),G
A	l0+8(FP),K
A	D,H
B	m+0(FP),D
a6:L	H,H;V	am;A	K,H;A(F)(H*1),H;A	G,M;A(F)(M*1),M;L	M,M;A$0,N;t	H,N;L	N,N;V	a9;L	H,H;V	a7;L	M,M;AO	SIB;Q	SIB,H;U	ac;a7:A$-1,D
A D,r0+16(FP)
d
a8:A	72a,H;w	H;A	56a,M;w	M;B	G,D;a9:A	H,72a;A	M,56a;A	H,G;B	G,80a;s	F,G;AB(G),K;B D,(g);A K,8a;R ·gcasmFwdFn18778(SB);E 16a,D;A	D,52a;A	56a,G;A	G,G
B	m+0(FP),D
s	32(D),G;AB(G),K;B D,(g);A K,8a;R ·gcasmFwdFn18778(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	52a,H;I	D,H;V	aa;B	80a,M;Q(M)(F*1),M;L	M,M;V	a8;A	H,D;U	ab;aa:A	D,K;A	H,D;A	K,H;ab:j	H,D
A	l1+12(FP),G
A	l0+8(FP),K
A	D,H
B	m+0(FP),D
ac:L	H,H;V	am;C	4(K),H;A(F)(H*1),H;C	4(G),M;A(F)(M*1),M;L	M,M;A$0,N;t	H,N;L	N,N;V	af;L	H,H;V	ad;L	M,M;AO	SIB;Q	SIB,H;U	ai;ad:A$-1,D
A D,r0+16(FP)
d
ae:A	68a,H;w	H;A	48a,M;w	M;B	G,D;af:A	H,68a;A	M,48a;A	H,G;B	G,80a;s	F,G;AB(G),K;B D,(g);A K,8a;R ·gcasmFwdFn18778(SB);E 16a,D;A	D,44a;A	48a,G;A	G,G
B	m+0(FP),D
s	32(D),G;AB(G),K;B D,(g);A K,8a;R ·gcasmFwdFn18778(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	44a,H;I	D,H;V	ag;B	80a,M;Q(M)(F*1),M;L	M,M;V	ae;A	H,D;U	ah;ag:A	D,K;A	H,D;A	K,H;ah:j	H,D
A	l0+8(FP),K
A	D,H;B	G,D
A	l1+12(FP),G
ai:L	H,H;V	am;C	16(K),H;A(F)(H*1),K;C	16(G),H;A(F)(H*1),G;L	G,G;A$0,F;t	K,F;L	F,F;V	al;L	K,K;Z	aj;A$-1,G;U	ak;aj:L	G,G;AO	CL;Q	CL,G;ak:A	G,D
A D,r0+16(FP)
d
al:B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37990(SB);E 16a,D;A	D,H;am:A	H,D
A D,r0+16(FP)
d

TEXT ·Fn17914(SB),$72-8
S
B m+0(FP),D
AV	AL,(D);B D,(g);R ·gcasmFwdFn17915(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a6;L	D,D;Z	a0;A	D,52a;B	32(G),F;A$-64,K;U	a2;a0:
d
a1:C	4(H),K;A	52a,D
B	m+0(FP),G
a2:C(K)(D*1),H;C	384(H),H;A	H,H;Q(F)(H*1),N;AA$0,N;AC	a3;C(K)(D*1),N;C	256(N),N;A	N,N;A(F)(N*1),N;L	N,N;Z	a5;A	N,N;n$0,(F)(N*1);A$1,M;U	a4;a3:C(K)(D*1),N;C	256(N),N;A	N,N;A$0,(F)(N*1);C(K)(D*1),N;C	320(N),N;A	N,N;A$0,(F)(N*1);X	M,M;a4:A	M,(F)(H*1);a5:A	K,48a;C(K)(D*1),H;C	512(H),H;A	H,H;A$-1,(F)(H*1);C(K)(D*1),H;C	192(H),H;A	H,H;A$0,(F)(H*1);C(K)(D*1),H;C	64(H),H;A	H,H;A$0,(F)(H*1);C(K)(D*1),H;C	128(H),H;A	H,H;A$0,(F)(H*1);C(K)(D*1),H;C	448(H),H;A	H,H;B	H,56a;A(F)(H*1),K;B	G,D;A$8835466,G;A$109,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F;B	56a,H;A$0,(F)(H*1);A	52a,H;A	48a,N;C(N)(H*1),H;C	576(H),H;A	H,H;B	H,56a;A(H)(F*1),K;A$8835466,G;A$111,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F;B	56a,H;A$0,(F)(H*1);A	48a,H;I	H,$-4;V	a1;A	52a,D;W$576,D;B$0,(F)(D*1);U	a0;a6:
d

TEXT ·Fn18012(SB),$64-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;C-80(H),M;A	M,80(D);C-4(H),M;A	G,(F)(M*1);L	K,K;Z	a3;C	1(K),M;Q(F)(M*1),M;AA$3,M;AC	a3;C	16(K),M;A(M)(F*1),M;L	M,M;V	a0;C	60(K),M;A(M)(F*1),M;I	M,$408;V	a2;a0:L	G,G;AN	a6;C-48(H),G;C-36(H),M;B$-4294967292,N;B	N,(F)(M*1);C-40(H),M;C-4(H),N;A	N,(F)(M*1);C-44(H),M;A$2,(F)(M*1);A	G,M;A$8762434,(F)(M*1);C-68(H),M;C-52(H),N;A$0,(F)(N*1);C-60(H),O;B$0,(F)(O*1);A	M,M;B$0,(F)(M*1);A(F)(N*1),M;C-12(H),N;A	M,(F)(N*1);B(F)(O*1),M;C-20(H),N;B	M,(F)(N*1);C-68(H),M;B(M)(F*1),M;W$-28,H;B	M,(F)(H*1);B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn18632(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;I	D,$-2;Z	a1;A	52a,H;A	D,G;B	F,D;U	a7;a1:B	F,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A$9127468,K;A$171,G;A$8762370,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A$6,K;A$147,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;B	F,D;A	52a,H;U	a6;a2:A$-1,G;U	a7;a3:B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A$9127468,K;A$26,G;A$8572996,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A$6,K;A$147,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:X	D,D
A D,r0+16(FP)
d
a5:B	F,D;A	52a,H;a6:A$-2,G;a7:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn18245(SB),$96-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;A	N,60a;C-32(N),O;A	O,80(D);C	8(G),J;A(J)(F*1),J;L	J,J;V	a0;X	J,J;U	a1;a0:
A	H,l3+20(FP)
A	O,84a;A	J,K;B D,(g);A K,8a;R ·gcasmFwdFn17304(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	60a,N;A	84a,O;A	D,J
B	m+0(FP),D
a1:L	H,H;V	a2;X	H,H;U	a6;a2:I	H,$2;V	a5;C	64(G),H;C	68(G),P;A(F)(P*1),P;A(F)(H*1),H;L	P,P;Z	a6;A	H,72a;A	P,68a;A	J,80a;A	M,G;A$128,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17217(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;V	a3;X	G,G;U	ad;a3:B	32(F),H;A	60a,M;C-12(M),N;A	80a,O;A	O,(H)(N*1);C-16(M),N;A$8419125,(H)(N*1);W$-16,M;B	F,D
A	l0+8(FP),K
A$9823661,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17237(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;AN	a4;A	68a,D;A	72a,G;U	a8;a4:X	G,G;U	ad;a5:C	64(G),P;A(F)(P*1),H;a6:A	H,76a;A	O,H;A	J,(F)(H*1);A$9823639,G;A	O,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17237(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;AI	a7;X	G,G;U	ad;a7:X	D,D;A	76a,G;a8:A	G,64a
A	l0+8(FP),K
A$9360579,G;A	D,M
A	l2+16(FP),H
B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18163(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;V	a9;X	G,G;U	ad;a9:B	F,D
A	l0+8(FP),K
A$9614554,G;A	64a,M
A	l2+16(FP),H
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18163(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;V	aa;X	G,G;U	ad;aa:
A	l1+12(FP),G
W$8,G;B	F,D
A	l0+8(FP),K
A	l2+16(FP),M
B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18680(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	ac;ab:X	D,D
A D,r0+24(FP)
d
ac:L	D,D;AO	CL;Q	CL,G;ad:A	60a,K;A	K,80(F);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn18365(SB),$56-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;L	G,G;V	a4;C	8(K),G;A(F)(G*1),G;A(F)(G*1),G;I	G,$1034;V	a0;A$32,D;U	a3;a0:I	G,$1035;V	a1;A	M,G;A$56,(F)(G*1);U	ag;a1:I	G,$1087;V	a2;A$32,D;U	a3;a2:A$57,D;a3:A	M,G;A	D,(F)(G*1);U	ag;a4:C	12(K),H;A(H)(F*1),H;L	H,H;V	a5;X	D,D;U	ah;a5:W$68,H;A(H)(F*1),H;L	H,H;V	a6;X	D,D;U	ah;a6:A	M,N;C	8(K),O;A(F)(O*1),O;A(F)(O*1),O;A(F)(N*1),J;I	O,$1034;V	a7;A$32,K;U	aa;a7:I	O,$1035;V	a8;A$56,K;U	aa;a8:I	O,$1087;V	a9;A$32,K;U	aa;a9:A$57,K;aa:I	K,J;y	ab;X	D,D;U	ah;ab:I	O,$1034;V	ac;A$32,K;U	af;ac:I	O,$1035;V	ad;A$56,K;U	af;ad:I	O,$1087;V	ae;A$32,K;U	af;ae:A$57,K;af:A	K,(F)(N*1);A	K,M;A	G,K;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);ag:A$1,D;ah:
A D,r0+24(FP)
d

TEXT ·Fn1859(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	4(K),H;A(H)(F*1),H;L	H,H;Z	a0;C	20(H),N;A(N)(F*1),N;L	N,N;Z	a0
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,60a;W$16,H;A(H)(F*1),H;A	H,56a;A	H,K;U	a2;a0:
d
a1:A	O,N;a2:C	8(H),O;Q(O)(F*1),O;L	O,O;Z	a9;A	H,O;A(F)(O*1),O;C	20(O),J;A(F)(J*1),J;L	J,J;Z	a9;A	H,72a;C	24(H),P;W$16,O;z$5,J;A	J,52a;C-32(J),T;A(P)(F*1),P;A	P,64a;A(F)(O*1),O;A	O,68a;AA$5,T;AE	a4;C	8(O),T;Q(T)(F*1),T;L	T,T;Z	a3;C	24(O),H;A(H)(F*1),M;A	G,K;A	P,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn10395(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;B	32(D),F
A	l1+12(FP),G
A	56a,K;A	72a,H;A	60a,N;A	68a,O;A	52a,J;A	64a,P;a3:C	32(O),T;U	a5;a4:A	O,T;a5:I	J,$32;Z	a9;a6:A	T,76a;C	8(T),Y;A	Y,Y;Q(F)(Y*1),Y;L	Y,Y;Z	a7;C	24(T),H;A	H,H;A(F)(H*1),M;A	G,K;A	P,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn10395(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;B	32(D),F
A	l1+12(FP),G
A	56a,K;A	72a,H;A	60a,N;A	68a,O;A	52a,J;A	64a,P;A	76a,T;a7:C	40(T),Y;A	Y,Y;Q(F)(Y*1),Y;L	Y,Y;Z	a8;C	56(T),H;A	H,H;A(F)(H*1),M;A	G,K;A	P,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn10395(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;B	32(D),F
A	l1+12(FP),G
A	56a,K;A	72a,H;A	60a,N;A	68a,O;A	52a,J;A	64a,P;A	76a,T;a8:W$64,T;C(J)(O*1),Y;I	T,Y;V	a6;a9:W$32,H;A	N,O;z$5,N;W	K,N;I	H,N;V	a1;U	a0;aa:
d

TEXT ·Fn1863(SB),$136-32
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
AV	AL,(D);L	M,M;V	a0;X	K,K;A$8486464,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),D
I	40(D),$0;Z	a9;U	ab;a0:
A	K,l0+8(FP)
A	M,l2+16(FP)
C-1(M),F;A	F,112a;A	G,K;A	F,G;A	H,M;A	N,H;A	O,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn1864(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	ab;B	32(F),H
A	l1+12(FP),M
L	M,M;V	a1;X	O,O;U	a5;a1:C	20(M),N;A(N)(H*1),O;L	O,O;AI	a2;X	O,O;U	a5;a2:C-1(O),J;A	J,(H)(N*1);C	28(M),N;A(N)(H*1),N;I	O,$1;Z	a3;C(N)(O*4),J;C-8(J),J;A	J,J;A(J)(H*1),J;U	a4;a3:X	J,J;a4:C	16(M),P;A	J,(H)(P*1);C(N)(O*4),N;C-4(N),N;A	N,N;A(N)(H*1),O;A$0,(H)(N*1);a5:A	D,108a;A	O,104a;C	24(O),N;A(N)(H*1),K;L	K,K;V	a6;B	F,D;A$8850238,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn13878(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;X	F,F;U	a7;a6:A	K,100a
A	l0+8(FP),G
A	G,G;A(G)(H*1),G;A	G,120a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
A	l0+8(FP),K
A	120a,G
A	l1+12(FP),M
A	108a,H;A	112a,N;A	100a,O;A	D,J
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;R ·gcasmFwdFn1865(SB);E 40a,D
B	m+0(FP),G
I	40(G),$0;V	ab;L	D,D;AR	DL;Q	DL,F;B	G,D;a7:A	F,96a;A	104a,K;B D,(g);A K,8a;R ·gcasmFwdFn16142(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;A	108a,K;L	K,K;Z	a8
A	l2+16(FP),F
I	F,$1;Z	ac;B	32(D),H;A	K,G;A	112a,F;U	ae;a8:A	96a,G;L	G,G;V	aa;a9:A$9844351,K;B D,(g);A K,8a;R ·gcasmFwdFn16175(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ab
A	l1+12(FP),K
A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn16145(SB)
B	m+0(FP),F
I	40(F),$0;V	ab;aa:
d
ab:
d
ac:B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;U	a8;ad:C-1(H),M;A	116a,K;W$16,K;A	108a,G;B	F,H;A	M,F;ae:A	K,116a;A	F,92a;C	8(K),M;A	M,M;Q(H)(M*1),M;W$-7,M;Q	DIB,M;I	M,$1;AG	ag
A	l0+8(FP),M
C	8(M),N;A(N)(H*1),H;L	H,H;V	af;A	N,124a;B D,(g);R ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	ab;B	32(G),F;A	124a,M;A	D,(F)(M*1);A	116a,K;A	D,H;B	G,D;af:A	K,G;A	H,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn13302(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	ab;B	32(D),F;U	ah;ag:B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;B	32(D),F;ah:A	92a,H;I	H,$1;V	ad;A	108a,K;U	ac

TEXT ·Fn18750(SB),$88-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AV	AL,(D);L	N,N;Z	a7;B	32(D),F;A	N,N;A$1,(F)(N*1);L	M,M;Z	a0;C	12(H),N;A(N)(F*1),N;L	N,N;V	a0;A$1,G;U	a6;a0:C	96(K),N;A(F)(N*1),N;A(N)(F*1),N;I	N,$1;V	a4;A	G,N;u$3,N;C	92(K),O;A(O)(F*1),J;I	J,N;AG	a3
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,68a;A	O,64a;C	88(K),O;A	O,60a;A(O)(F*1),K;C	1(N),G;A	G,56a;A$9131519,M;A$2042,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18828(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;V	a1;X	D,D;U	a5;a1:B	32(F),H;A	60a,N;A	D,(H)(N*1);A	64a,N;A(N)(H*1),O;A	68a,M;A	M,J;j	O,J;I	J,$-1;Z	a2;B	H,72a;C	1(J),M;C(D)(O*1),K;B	F,D;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);B	72a,H;A	68a,M;A	64a,N;a2:A	56a,K;A	K,(H)(N*1)
A	l1+12(FP),G
A	l0+8(FP),K
A	M,N;B	H,F;a3:W$88,K;A(F)(K*1),K;W	N,K;A	K,K;Q(F)(K*1),H;E	H,H;l$7,G;A$1,M;z	G,M;E	M,M;ORQ	M,H;n	SIB,(F)(K*1);A$1,D;U	a5;a4:X	D,D;a5:L	D,D;AO	CL;Q	CL,G;a6:A	G,D
A D,r0+32(FP)
d
a7:B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$9129582,K;A$92,G;A$8719764,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$15,K;A$786690,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:X	D,D
A D,r0+32(FP)
d
a9:X	D,D
A D,r0+32(FP)
d

TEXT ·Fn19012(SB),$96-12
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),G;A	80(D),F;C-32(F),H;A	H,80(D);C	12(K),H;A(G)(H*1),H;L	H,H;Z	a6
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,44a;A	K,H;A(H)(G*1),H;L	H,H;V	a0;X	M,M;U	a1;a0:A	H,56a;A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),K
A	56a,H;B	F,G;A	D,M
B	m+0(FP),D
A	44a,F;a1:C-20(F),N;C-4(F),O;A	O,76a;A$-1,(G)(O*1);C-8(F),J;A	J,72a;A	M,(G)(J*1);C-12(F),M;A	M,68a;A	H,(G)(M*1);C-16(F),H;A	H,64a;A$4,(G)(H*1);A	N,N;B	N,80a;A$8906213,(G)(N*1);A(G)(O*1),P;C	32(K),T;A	P,(G)(T*1);B(G)(M*1),P;C	24(K),T;B	P,(G)(T*1);C-20(F),P;A	P,60a;B(G)(P*1),T;C	16(K),Y;B	T,(G)(Y*1);C	4(K),T;A(T)(G*1),T;L	T,T;V	a2;X	Y,Y;U	a3;a2:A	T,52a;A	T,K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),K
A	64a,H;A	68a,M;B	80a,N;A	76a,O;A	72a,J;A	60a,P;A	52a,T;B	F,G;A	D,Y
B	m+0(FP),D
A	44a,F;a3:A$-1,(G)(O*1);A	Y,(G)(J*1);A	T,(G)(M*1);A$4,(G)(H*1);A$8916620,(G)(N*1);A(G)(O*1),T;C	52(K),Y;A	T,(G)(Y*1);B(G)(M*1),T;C	44(K),Y;B	T,(G)(Y*1);B(G)(P*1),T;C	36(K),Y;B	T,(G)(Y*1);C	8(K),T;A(T)(G*1),T;L	T,T;V	a4;X	Y,Y;U	a5;a4:A	T,48a;A	T,K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),K
A	64a,H;A	68a,M;B	80a,N;A	76a,O;A	72a,J;A	60a,P;A	48a,T;A	D,Y;B	G,D;B	F,G;A	44a,F;a5:A$-1,(G)(O*1);A	Y,(G)(J*1);A	T,(G)(M*1);A$4,(G)(H*1);A$9106932,(G)(N*1);A(G)(O*1),H;C	72(K),N;A	H,(G)(N*1);B(G)(M*1),H;C	64(K),M;B	H,(G)(M*1);B(G)(P*1),H;C	56(K),M;B	H,(G)(M*1);A$3,H;U	a7;a6:X	H,H;a7:C-20(F),M;C-4(F),N;A$0,(G)(N*1);C-12(F),O;B$0,(G)(O*1);A	M,M;B$0,(G)(M*1);C(H)(H*4),H;A(G)(N*1),M;C(K)(H*4),N;C	32(N),N;A	N,N;A	M,(G)(N*1);B(G)(O*1),M;C(K)(H*4),N;C	24(N),N;A	N,N;B	M,(G)(N*1);C-20(F),M;B(G)(M*1),M;C(K)(H*4),K;C	16(K),K;A	K,K;B	M,(G)(K*1);A	F,80(D)
d

TEXT ·Fn19016(SB),$48-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;C-128(H),N;B	32(D),O;A	N,80(D);L	K,K;Z	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,24a;C-64(H),J;A$0,(O)(J*1);C	20(K),J;A(J)(O*1),J;A	N,N;A	J,(O)(N*1);X	F,F;X	N,N;U	a1;a0:A	H,80(D)
d
a1:C(H)(F*4),J;C-64(J),J;A	J,J;A(J)(O*1),P;I	P,$16;Ac	a2;Ar$4,N;AH	F;U	a5;a2:C(H)(F*4),T;C-128(T),T;A	T,T;A(T)(O*1),T;C	1(P),Y;A	Y,(O)(J*1);L	T,T;Z	a5;C(T)(P*4),J;A	J,J;A(J)(O*1),J;L	J,J;Z	a5;ANDQ$-16,N;A	K,T;A(T)(O*1),T;AH	T;E	P,P;ORQ	N,P;I	F,T;AP	a3;C(H)(F*4),T;C-124(T),T;A	T,T;A	J,(O)(T*1);C(H)(F*4),J;C-60(J),J;A	J,J;A$0,(O)(J*1);w	F;AD$4,P;B	P,N;U	a5;a3:L	G,G;V	a4;B	P,N;U	a5;a4:B	64(D),N;E	G,O;k	N,O;y	a8;B	56(D),N;AD$4,O;B(N)(O*1),T;B	8(N)(O*1),N;B	Ty11(SB),O;k	T,O;V	a7;A	F,28a;B	P,32a;B(N),H;B	P,K;A	J,G;B	N,F;R	H
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),O
A	l1+12(FP),G
A	l0+8(FP),K
A	24a,H
A	l2+16(FP),M
A	28a,F;B	32a,N;a5:L	F,F;AP	a1;U	a0;a6:
d
a7:B	T,D;B	O,K;B	Ty5(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);AU	D,D

TEXT ·Fn19323(SB),$104-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),M;C-16(M),F;B	32(D),O;A	F,80(D);I	G,$3;Z	a0;A$-2,G;U	a9;a0:C	12(K),J;A(J)(O*1),J;W$68,J;A(J)(O*1),K;L	K,K;V	a1;A	H,G;A$672,(O)(G*1);A$1,G;U	a9;a1:
B	D,m+0(FP)
A	H,l3+20(FP)
A	M,76a;A	F,88a;C-4(M),J;A	J,92a;A$0,(O)(J*1);C-8(M),G;C-12(M),O;C-4(M),N;A	O,M;A	F,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn19353(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a5;B	32(F),G;A	88a,K;A	K,K;A(K)(G*1),K;L	K,K;AP	a2;A$596,D;A$150,G;U	a4;a2:A	92a,K;A(K)(G*1),K;I	K,$1;V	a3;A	76a,K;C-8(K),H;A(G)(H*1),H;A(H)(G*1),H
A	l3+20(FP),M
A	M,M;A	H,(G)(M*1);B	F,D;A	K,M;A$2,G;U	a9;a3:A$604,D;A$139,G;a4:A	G,84a;A	D,80a;B	F,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$9128779,K;A	80a,G;A$8780798,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$4,K;A	84a,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;U	a6;a5:B	F,D;a6:B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$9128779,K;A$431,G;A$8785600,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$4,K;A$786691,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:X	D,D
A D,r0+24(FP)
d
a8:B	F,D;A	76a,M;X	G,G;a9:A	M,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn194(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(O)(F*1),O;I	O,$1;V	a1;B	·_consts(SB),O;C	56(K),J;Q(J)(F*1),J;C	48(K),N;A(O)(F*1),O;I	J,$8;V	a3;A	N,J;A(J)(F*1),J;L	O,O;Z	a5;C	16(J),P;A(F)(P*1),P;I	P,O;Z	a5;C	16(O),T;Q(T)(F*1),T;AA$0,T;AC	a8;C	312(P),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,P;A(P)(F*1),P;AH	T;U	ab;a0:X	T,T;U	a9;a1:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,K;X	G,G;A	G,M;A	G,H;A	G,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	O,O;V	a4;A$9,K;A$1,G;X	M,M;A$18,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,O;A(O)(F*1),M;W$20,M;A$3,K;A$1,G;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-8(J),H;A	H,H;A(H)(F*1),M;L	M,M;Z	a7
A	G,l1+12(FP)
B	H,72a;C	16(K),H;A(H)(F*1),H;B	·_consts+8(SB),M;A(M)(F*1),F;L	H,H;t	H,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a2;L	D,D;V	a6;B	32(F),G
A	l1+12(FP),H
A	H,H;B	72a,M;A(M)(G*1),K;A(H)(G*1),G;A	G,68a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn371(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),G;A	68a,F;W$-8,F;A	F,F;A	D,(G)(F*1);a6:
d
a7:C	16(J),G;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn195(SB)
B	m+0(FP),G
I	40(G),$0;V	a2
d
a8:W$8,P;A(P)(F*1),P;I	P,O;AR	R12B;Q	R12B,T;Z	a9;L	P,P;V	a8;a9:L	T,T;Z	a3;U	a5;aa:W$4,P;AH	T;ab:A	P,Y;A(Y)(F*1),Y;I	Y,O;AR	R13B;Q	R13B,Y;Z	ac;L	T,T;V	aa;A	Y,T;U	a9;ac:A	Y,T;U	a9

TEXT ·Fn19430(SB),$272-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),O;A	O,132a;C-32(O),J;A	J,84a;A	J,80(D);C	4(M),P;A	P,252a;A(P)(F*1),T;C	16(M),Y;A	Y,248a;Q(Y)(F*1),c;C-1(T),J;AA$2,c;AC	a1;C	8(M),c;A(c)(F*1),c;L	c,c;AN	a0;A	T,188a;A	M,O;A(F)(O*1),O;B	D,256a;X	D,D;A	D,168a;X	D,D;A	D,172a;B	256a,D;U	bx;a0:X	F,F;U	bv;a1:L	T,T;V	a2;X	F,F;U	a3;a2:A	M,c;A(F)(c*1),c;C(c)(T*4),T;C-4(T),T;A	T,T;A(T)(F*1),F;A	F,T;u$16,F;z$5,J;L	F,F;A$0,c;A$16,O;t	O,c;A	T,O;t	F,T;A	T,F;u$8,T;L	T,T;A$0,P;A$8,Y;t	Y,P;t	T,F;A	F,T;u$4,F;L	F,F;A$0,G;A$4,M;t	M,G;t	F,T;A	T,F;u$2,T;L	T,T;A$0,M;A$2,H;t	H,M;t	T,F;L	O,O;AO	SIB;Q	SIB,H;AF	H,J;AF	c,J;AF	P,J;AF	G,J;AF	M,J;I	F,$1;At	CL;Q	CL,G;W	J,G;A	G,F;a3:C	7(F),D;A$8,K;A D,(g);A K,4a;R Hp169(SB);E 8a,D;A	D,116a
B	m+0(FP),D
A	l3+20(FP),K
A$9420218,G
A	l4+24(FP),M
B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18003(SB);E 24a,D
B	m+0(FP),G
I	40(G),$0;V	ac;L	D,D;Z	ab;A	D,148a;B	32(G),F
A	l2+16(FP),N
A	l0+8(FP),O
I	N,O;Z	ae;L	N,N;A$0,J;t	O,J;L	J,J;V	a4;L	N,N;AR	R10B;Q	R10B,J;L	O,O;AR	R11B;Q	R11B,P;j	P,J;A	248a,T;A	252a,c;A	J,Y;U	br;a4:A	N,J;A	O,P;C	16(O),T;Q(T)(F*1),T;A(F)(J*1),J;A(P)(F*1),P;AA$2,T;AE	a6;A	248a,T;Q(F)(T*1),Y;AA$2,Y;AE	a7;C	4(O),Y;A(F)(Y*1),Y;A	252a,c;A(F)(c*1),K;A	Y,H;j	K,Y;L	Y,Y;V	br;L	H,H;AI	a5;X	Y,Y;U	br;a5:C(J)(H*4),J;C-4(J),J;C	1(H),Y;C(P)(H*4),P;C-4(P),P;U	bt;a6:A	248a,T;a7:C	4(O),Y;A(F)(Y*1),Y;A	252a,c;A(F)(c*1),K;I	K,Y;AN	a8;A	Y,H;U	a9;a8:A	Y,H;A	K,Y;a9:A	Y,128a;A	80(G),M;L	Y,Y;AI	aa;I	K,H;A	D,236a;A$0,D;A	D,228a;A	236a,D;U	be;aa:A	J,80a;A	P,76a;A	D,240a;X	D,D;A	D,136a;U	bd;ab:X	D,D;U	ad;ac:X	D,D
A D,r0+32(FP)
d
ad:A	132a,F;A	F,80(G)
A D,r0+32(FP)
d
ae:
A	l1+12(FP),J
I	N,J;Z	am;L	N,N;A$0,P;t	J,P;L	P,P;Z	al;A	N,N;A	J,P;C	16(J),T;Q(T)(F*1),T;A(F)(N*1),N;A(P)(F*1),P;AA$2,T;AE	ah;A	248a,T;Q(F)(T*1),T;AA$2,T;AE	ah;C	4(J),T;A(F)(T*1),T;A	252a,Y;A(F)(Y*1),Y;A	T,c;j	Y,T;L	T,T;V	ag;L	c,c;AN	af;C(N)(c*4),N;C-4(N),N;C	1(c),T;C(P)(c*4),P;C-4(P),P;U	ba;af:X	H,H;U	b6;ag:A	T,H;U	b6;ah:C	4(J),T;A(F)(T*1),T;A	252a,Y;A(F)(Y*1),Y;I	Y,T;AN	ai;A	T,K;U	aj;ai:A	T,K;A	Y,T;aj:A	Y,112a;A	T,124a;A	80(G),c;L	T,T;AI	ak;I	Y,K;A$0,H;U	az;ak:A	P,H;A	N,M;X	H,H;A	H,140a;A	P,H;U	ay;al:L	N,N;AR	DL;Q	DL,F;L	J,J;AR	R8B;Q	R8B,N;j	N,F;U	aw;am:B	G,D;A	116a,K;A$2,G;A$9133775,M;A$42,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18720(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ac;L	D,D;Z	av;A	D,120a;A	116a,M;L	M,M;AP	an;A$-1,G;U	ao;an:
A	l0+8(FP),K
A	D,G;X	H,H;A$1,N;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn17320(SB);E 32a,D
B	m+0(FP),F
A	116a,M;A	D,G;A	120a,D;ao:L	G,G;AP	ap;X	G,G;U	au;ap:L	M,M;AP	aq;A$-1,G;U	ar;aq:C(D)(M*1),G;B	F,D
A	l1+12(FP),K
X	H,H;A$1,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn17320(SB);E 32a,D
B	m+0(FP),F
A	116a,M;A	D,G;A	120a,D;ar:L	G,G;AP	as;X	G,G;U	au;as:C(M)(M*1),G;A	D,K;A	84a,M;X	H,H;A	148a,N;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn18001(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	ac;L	D,D;V	at;X	G,G;A	120a,D;U	au;at:B	F,D;A	84a,K;A$20,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17317(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ac;A	D,G;A	120a,D;au:A	G,92a;A	D,88a;B	F,D;A	148a,K;B D,(g);A K,8a;R ·gcasmFwdFn17981(SB)
B	m+0(FP),D
I	40(D),$0;V	ac;A	88a,K;A$9133775,G;A$51,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;V	ac;B	F,G;A	92a,D;U	ad;av:X	G,G;X	D,D;U	au;aw:L	F,F;Ac	am;B	G,F;U	av;ax:AH	T;W$4,P;A	180a,N;W$4,N
A	l0+8(FP),O
A	l1+12(FP),J
A	Y,140a;A	112a,Y;ay:A	N,180a;A	P,J;A(J)(F*1),J;A	J,100a;A	N,O;A(O)(F*1),O;A	O,96a;X	O,J;A	100a,Y;j	O,Y;X	O,Y;AF	J,Y;A	100a,N;X	N,Y;AY$31,Y;A	Y,176a;C-4(c),D;Ag	Y;j	N,O;X	N,O;AF	J,O;A	96a,N;X	O,N;AY$31,N;A	N,O;Ag	N;A	N,(F)(D*1);A	140a,J;l	J,Y;A	176a,J;AF	J,Y;l	N,Y;l$1,O;AF	O,Y;I	T,$1;V	ax;A	112a,N;I	N,K;A	148a,D;A	M,N
A	l0+8(FP),O
A	l1+12(FP),J
A	H,P;A	124a,T;A	Y,H;A	112a,Y;az:AP	b4;A	N,208a;A	K,M;j	T,K;AA$0,K;AC	b0;C(P)(T*4),J;A	J,J;A(F)(J*1),J;C-4(c),O;C	1(T),D;L	J,J;A$-1,J;A$0,N;t	N,J;A	J,204a;Ag	J;A	J,(F)(O*1);l$1,J;A	204a,O;l	O,H;AF	J,H;A	208a,N
A	l0+8(FP),O
A	l1+12(FP),J
A	D,T;A	148a,D;b0:I	K,$1;V	b1;I	Y,M;A	124a,T;U	b4;b1:C(P)(T*4),P;A	M,K;j	T,M;U	b3;b2:W$-2,M;W$8,P;A	208a,N
A	l0+8(FP),O
A	l1+12(FP),J
A	Y,H;A	112a,Y;b3:A	P,T;A(T)(F*1),T;C-4(c),J;C	4(P),O;A	O,O;L	T,T;A$-1,T;A$0,N;t	N,T;A	T,200a;Ag	T;A	T,(F)(J*1);A(O)(F*1),O;l$1,T;A	200a,Y;l	H,Y;AF	T,Y;L	O,O;A$-1,O;t	N,O;A	O,T;Ag	O;A	O,(F)(J*1);l$1,O;l	T,Y;AF	O,Y;I	M,$2;V	b2;A	112a,O;I	O,K;A	208a,N
A	l1+12(FP),J
A	124a,T;A	Y,H;A	O,Y
A	l0+8(FP),O
b4:AN	b6;A	Y,P;j	T,Y;AA$0,Y;AC	b5;C(N)(T*4),K;A	K,K;A(F)(K*1),K;C-4(c),M;w	T;L	K,K;A	J,K;A$-1,J;A$0,O;t	O,J;A	J,196a;Ag	J;A	J,(F)(M*1);A	196a,O;l	O,H;AF	J,H
A	l0+8(FP),O
A	K,J;b5:I	Y,$1;Z	b6;C(N)(T*4),N;j	T,P;U	b8;b6:A	H,F;U	aw;b7:W$-2,P;W$8,N;A	M,J;A	O,H
A	l0+8(FP),O
b8:A	N,T;A(T)(F*1),T;C-4(c),Y;C	4(N),K;A	K,K;L	T,T;A$-1,T;A	J,M;A$0,J;t	J,T;A	T,192a;Ag	T;A	T,(F)(Y*1);A(K)(F*1),K;A	192a,O;l	H,O;AF	T,O;L	K,K;A$-1,T;t	J,T;A	T,K;Ag	T;A	T,(F)(Y*1);l	K,O;AF	T,O;I	P,$2;V	b7;A	M,J;A	O,H
A	l0+8(FP),O
U	b6;b9:W$-4,N;W$-4,P;ba:A	P,Y;A(Y)(F*1),Y;A	N,c;A(c)(F*1),c;I	c,Y;V	bb;AH	T;I	T,$2;AP	b9;X	H,H;U	b6;bb:A$-1,H;A$1,F;CMOVLCS	F,H;U	b6;bc:AH	Y;W$4,P;W$4,J
A	l0+8(FP),O
A	248a,T;A	c,136a;A	252a,c;bd:A	P,O;A(O)(F*1),O;A	O,108a;A	J,D;A(D)(F*1),D;A	D,104a;X	D,O;A	108a,c;j	D,c;X	D,c;AF	O,c;A	108a,T;X	T,c;AY$31,c;A	c,144a;Ag	c;j	T,D;X	D,T;AF	O,T;A	104a,O;X	T,O;AY$31,O;C-4(M),T;A	O,D;Ag	O;A	O,(F)(T*1);A	136a,T;l	T,c;A	144a,T;AF	T,c;l	O,c;l$1,D;AF	D,c;I	Y,$1;V	bc;I	K,H;A	148a,D
A	l0+8(FP),O
A	80a,J;A	76a,P;A	248a,T;A	128a,Y;A	c,228a;A	252a,c;be:Ac	bf;A	228a,H;U	bl;bf:A	H,244a;j	Y,H;AA$0,H;AC	bg;C(P)(Y*4),O;A	O,O;A(F)(O*1),O;C-4(M),D;C	1(Y),G;L	O,O;A$-1,O;A$0,c;t	c,O;A	O,224a;Ag	O;A	O,(F)(D*1);l$1,O;A	228a,T;A	224a,N;l	N,T;AF	O,T;A	148a,D
A	l2+16(FP),N
A	l0+8(FP),O
A	252a,c;A	T,184a;A	G,Y
B	m+0(FP),G
A	248a,T;U	bh;bg:A	D,232a;A	228a,D;A	D,184a;A	232a,D;bh:I	H,$1;V	bi;A	244a,P;I	K,P;A	128a,Y;A	184a,H;U	bl;bi:C(P)(Y*4),P;A	O,H;A	244a,O;j	Y,O;A	184a,Y;U	bk;bj:W$-2,O;W$8,P
B	m+0(FP),G
A	l0+8(FP),H
A	248a,T;A	252a,c;A	N,Y
A	l2+16(FP),N
bk:A	P,H;A(H)(F*1),H;C-4(M),D;C	4(P),G;A	G,G;L	H,H;A	c,H;A$-1,c;A$0,T;t	T,c;A	c,220a;Ag	c;A	c,(F)(D*1);A(G)(F*1),G;l$1,c;A	220a,N;l	Y,N;AF	c,N;L	G,G;A$-1,Y;t	T,Y;A	Y,c;Ag	Y;A	Y,(F)(D*1);l$1,Y;l	c,N;AF	Y,N;I	O,$2;V	bj;A	244a,O;I	K,O;A	148a,D
B	m+0(FP),G
A	l0+8(FP),O
A	248a,T;A	128a,Y;A	H,c;A	N,H
A	l2+16(FP),N
bl:AI	bm;A	H,Y;U	br;bm:A	K,P;j	Y,K;AA$0,K;AC	bn;C(J)(Y*4),O;A	O,O;A(F)(O*1),O;C-4(M),D;w	Y;L	O,O;A$-1,O;A$0,c;t	c,O;A	O,216a;Ag	O;A	O,(F)(D*1);A	216a,T;l	T,H;AF	O,H;A	148a,D
A	l0+8(FP),O
A	248a,T;A	252a,c;bn:I	K,$1;V	bo;A	H,Y;U	br;bo:C(J)(Y*4),J;j	Y,P;U	bq;bp:W$-2,P;W$8,J
A	l0+8(FP),O
A	252a,c;A	T,H;A	248a,T;bq:A	J,Y;A(Y)(F*1),Y;C-4(M),K;C	4(J),O;A	O,O;L	Y,Y;A$-1,Y;A$0,c;t	c,Y;A	Y,212a;Ag	Y;A	Y,(F)(K*1);A(O)(F*1),O;A	212a,T;l	H,T;AF	Y,T;L	O,O;A$-1,O;t	c,O;A	O,Y;Ag	O;A	O,(F)(K*1);l	Y,T;AF	O,T;I	P,$2;V	bp
A	l0+8(FP),O
A	252a,c;A	T,Y;A	248a,T;br:L	Y,Y;Ac	ae;B	G,F;U	av;bs:W$-4,J;W$-4,P;bt:A	P,K;A(K)(F*1),K;A	J,H;A(H)(F*1),H;I	H,K;V	bu;AH	Y;I	Y,$2;AP	bs;X	Y,Y;U	br;bu:A$-1,Y;A$1,J;CMOVLCS	J,Y;U	br;bv:L	T,T;A$0,J;t	F,J;A	J,F;U	a3;bw:AH	c;W$4,O;AH	J
A	l2+16(FP),M
A	l4+24(FP),N
A	252a,P;A	188a,T;A	248a,Y;A	H,168a;A	G,172a
A	l1+12(FP),G
A	l3+20(FP),H
bx:A	O,P;A(P)(F*1),P;A	P,164a;u$16,P;L	P,P;A	164a,Y;t	P,Y;A	Y,160a;A$0,P;A$16,G;t	G,P;u$8,Y;L	Y,Y;A	160a,M;t	Y,M;A	M,156a;A$0,Y;A$8,H;t	H,Y;u$4,M;L	M,M;A	156a,N;t	M,N;A	N,152a;A$0,M;A$4,T;t	T,M;u$2,N;L	N,N;A$0,T;A$2,H;t	H,T;A	152a,H;t	N,H;L	J,J;A$-1,N;A	168a,G;t	G,N;Z	by;X	G,G;U	bz;by:A	164a,G;L	G,G;AO	CL;Q	CL,G;AF	G,P;AF	Y,P;AF	M,P;AF	T,P;I	H,$1;At	CL;Q	CL,G;W	P,G;bz:A	N,H;Ag	N;l$32,N;A	172a,M;W	N,M;W	M,G;I	c,$1;V	bw
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	132a,O;A	252a,P;A	188a,T;A	248a,Y;A	G,F
A	l1+12(FP),G
U	bv

TEXT ·Fn19486(SB),$88-12
S
B m+0(FP),D
A	80(D),F;A	96(D),H;A	F,N;j	H,F;I	F,$65536;AP	a0;R Hp32(SB);U	aa;a0:
B	D,m+0(FP)
C-32(N),F;A	F,80(D);A$28,K;A$9133983,G;A$25,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;Z	a6;A	D,64a;B	F,D;B D,(g);R ·gcasmFwdFn19029(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;A	64a,M;C	24(M),H;A	D,(F)(H*1);L	D,D;V	a1;B	G,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$9133983,K;A$32,G;A$9000749,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$40,K;A$524303,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$33,G;U	a4;a1:A	H,68a;B	·_consts+960(SB),H;A(H)(F*1),H;A	M,N;B	N,72a;C	12(M),O;A	O,60a;L	H,H;A$24348320,J;t	H,J;A	J,(F)(N*1);B	G,D;A$11,K;A	M,G;A	O,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18786(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;Z	a2;A	64a,D;U	a7;a2:B	32(F),H;A	64a,K;C	20(K),M;Q(H)(M*1),M;AA$1,M;AC	a3;C	8(K),M;B	72a,N;A(N)(H*1),N;W$28,N;s	H,N;E(N),N;B	64(F),O;A(M)(H*1),G;k	O,N;y	a9;B	56(F),H;AD$4,N;B(H)(N*1),D;B	8(H)(N*1),H;B	Ty3(SB),M;k	D,M;V	a8;B(H),M;B	F,D;B	H,F;q$-32;R	M;q$32
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H;B	D,F;A	64a,K;a3:C	4(K),M;A(M)(H*1),K;B	F,D;A$11941,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn19451(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$11,K;A	64a,G;A	60a,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18789(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	68a,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn19031(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$81,G;a4:A	64a,K;A	G,M;A$9133983,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:X	D,D
A D,r0+8(FP)
d
a6:X	D,D;a7:W$32,80(F)
A D,r0+8(FP)
d
a8:B	M,K;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:U	aa

TEXT ·Fn19577(SB),$80-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),M;A	M,60a;C-32(M),N;A	N,80(D);C-16(M),O;A	O,O;A$9844351,(F)(O*1);C-24(M),O;A	G,(F)(O*1);C-28(M),O;A$9844351,(F)(O*1);A	N,O;A	H,(F)(O*1);C-20(M),O;W$2,H;A	H,(F)(O*1);A$8605303,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17237(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a0;B	32(D),F;A$24351424,G;X	K,K;A$9045658,H;U	a2;a0:
d
a1:C	12(H),G;A$1,K;A	M,H;a2:A	G,M;A(M)(F*1),M;L	M,M;AP	a3
A	l2+16(FP),N
X	M,M;U	a7;a3:
A	l2+16(FP),N
L	N,N;V	a4;X	M,M;U	a7;a4:A	M,O;u$3,M;A	N,J;A(F)(J*1),J;I	J,M;AI	a5;X	M,M;U	a7;a5:C	8(N),J;A(F)(J*1),J;L	J,J;V	a6;X	M,M;U	a7;a6:W	J,M;A	M,M;Q(M)(F*1),M;l$7,O;A	G,J;B	O,G;A$128,P;u	G,P;L	P,M;AO	DIB;Q	DIB,M;A	J,G;a7:L	M,M;Z	ad;a8:A	G,68a;L	K,K;Z	a9;A	H,64a
A	l0+8(FP),K
A$9716809,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17213(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a0;A	64a,H;a9:
A	l0+8(FP),K
A	H,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17213(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a0;B	32(D),F;A	68a,H;C	16(H),M;A(M)(F*1),M;L	M,M;V	a1;aa:A$9843598,G;ab:
A	l0+8(FP),K
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17213(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a0;A	60a,D;A	D,80(F)
d
ac:A	M,G;ad:C	16(G),H;A	H,H;A(H)(F*1),H;L	H,H;Z	aj;C	12(G),M;A	M,O;A(O)(F*1),G;L	G,G;AP	ae;X	O,O;U	ai;ae:L	N,N;V	af;X	O,O;U	ai;af:A	G,O;u$3,O;A	N,J;A(F)(J*1),J;I	J,O;AI	ag;X	O,O;U	ai;ag:C	8(N),J;A(F)(J*1),J;L	J,J;V	ah;X	O,O;U	ai;ah:W	J,O;A	O,O;Q(O)(F*1),O;l$7,G;A$128,J;u	G,J;L	J,O;AO	R9B;Q	R9B,O;ai:L	O,O;Z	ac;A	M,G;U	a8;aj:L	K,K;V	aa;A$9790002,G;U	ab

TEXT ·Fn19594(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),G;A	G,48a;C-16(G),F;A	F,60a;B	32(D),H;A	F,80(D);L	M,M;V	a0;A$-1,H;U	a1;a0:A	M,N;A(N)(H*1),H;a1:
B	D,m+0(FP)
A	H,56a;A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn19436(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;L	D,D;Z	a2;C	20(D),H;A$12027,(F)(H*1);L	D,D;a2:Z	a3;A	56a,H;L	H,H;AN	a4;A	D,68a
A	l2+16(FP),M
L	M,M;A$0,K;U	a7;a3:B	G,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$9120759,K;A$105,G;A$9305654,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$34,K;A$524303,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;X	K,K;B D,(g);A K,8a;R ·gcasmFwdFn19439(SB)
B	m+0(FP),G
I	40(G),$0;V	a5;X	D,D;a4:A	48a,F;A	F,80(G)
A D,r0+24(FP)
d
a5:X	D,D
A D,r0+24(FP)
d
a6:B	32(D),N
A	l2+16(FP),M
L	M,M;A	68a,D
B	m+0(FP),G
A	F,K;B	N,F;a7:V	a8;X	N,N;U	ab;a8:L	K,K;AP	a9;X	N,N;U	ab;a9:A	M,N;A(F)(N*1),N;I	N,K;AI	aa;X	N,N;U	ab;aa:C	4(M),N;A(F)(N*1),N;C(N)(K*4),N;A	N,N;A(F)(N*1),N;ab:A	K,64a;C	8(N),O;A(F)(O*1),O;L	O,O;V	ac;W$4,N;A(F)(N*1),O;ac:A	O,52a;B	G,D;A	O,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn19059(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;Z	ad;A	68a,K;A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn19448(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5;A	64a,F;w	F;A	56a,H;I	H,F;V	a6;B	D,G;A	68a,D;U	a4;ad:B	F,D;A	68a,K;A$12028,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn19451(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A$9120759,K;A$118,G;A$9305654,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;A	60a,H;A	H,N;A	52a,O;A	O,(F)(N*1);A$34,K;A$110,G;A$8635152,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;B	F,G;X	D,D;U	a4

TEXT ·Fn196(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(O)(F*1),O;I	O,$1;V	a1;B	·_consts+16(SB),O;C	56(K),J;Q(J)(F*1),J;C	48(K),N;A(O)(F*1),O;I	J,$8;V	a3;A	N,J;A(J)(F*1),J;L	O,O;Z	a5;C	16(J),P;A(F)(P*1),P;I	P,O;Z	a5;C	16(O),T;Q(T)(F*1),T;AA$0,T;AC	a8;C	312(P),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,P;A(P)(F*1),P;AH	T;U	ab;a0:X	T,T;U	a9;a1:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,K;X	G,G;A	G,M;A	G,H;A	G,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	O,O;V	a4;A$9,K;A$1,G;X	M,M;A$18,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,O;A(O)(F*1),M;W$20,M;A$3,K;A$1,G;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-8(J),H;A	H,H;A(H)(F*1),M;L	M,M;Z	a7
A	G,l1+12(FP)
B	H,72a;C	16(K),H;A(H)(F*1),H;B	·_consts+8(SB),M;A(M)(F*1),F;L	H,H;t	H,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a2;L	D,D;V	a6;B	32(F),G
A	l1+12(FP),H
A	H,H;B	72a,M;A(M)(G*1),K;A(H)(G*1),G;A	G,68a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn371(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),G;A	68a,F;W$-8,F;A	F,F;A	D,(G)(F*1);a6:
d
a7:C	16(J),G;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn195(SB)
B	m+0(FP),G
I	40(G),$0;V	a2
d
a8:W$8,P;A(P)(F*1),P;I	P,O;AR	R12B;Q	R12B,T;Z	a9;L	P,P;V	a8;a9:L	T,T;Z	a3;U	a5;aa:W$4,P;AH	T;ab:A	P,Y;A(Y)(F*1),Y;I	Y,O;AR	R13B;Q	R13B,Y;Z	ac;L	T,T;V	aa;A	Y,T;U	a9;ac:A	Y,T;U	a9

TEXT ·Fn19628(SB),$112-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);L	G,G;V	a0;X	G,G;U	a5;a0:
B	D,m+0(FP)
A	F,60a;A	G,H;A(H)(N*1),O;L	O,O;Z	a3;AI	a1;X	G,G;U	a5;a1:
A	K,l0+8(FP)
B	H,96a;C-2(F),H;A	H,68a;C	8(G),O;A	O,84a;A(N)(O*1),O;Q(O)(N*1),O;A	O,J;l$15,O;B	·_consts+968(SB),P;W	P,O;Q(N)(O*1),O;AH	F;A	F,80a;n	R9B,(N)(F*1);u$4,J;B	·_consts+968(SB),F;W	J,F;Q(N)(F*1),F;A	H,O;B	O,88a;n	DL,(N)(O*1);A	H,G;A$2,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17210(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;I	D,$2;V	a4;B	32(F),H;B	96a,N;A(N)(H*1),O;I	O,$2;AP	a2;B	F,D;A	60a,F;A$2,G;U	a5;a2:A$1,D;A$2,G;U	a8;a3:A$9436744,G;A$1,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17210(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;I	D,$1;V	a4;B	F,D;A	60a,F;A$1,G;U	a5;a4:B	F,D;A	60a,F;A$-1,G;a5:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d
a7:A	N,D;A	P,G;B	O,N;a8:A	D,76a;AW$-1963413621,D,O;I	O,$122713351;AG	a9;A	G,72a;B	F,D
A	l0+8(FP),K
A$9774521,G;A$2,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17210(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;I	D,$2;V	a4;B	32(F),H;A	72a,G;W$2,G;A	76a,D;a9:A	G,64a;A	84a,N;A(H)(N*1),N;W	D,N;A	N,N;Q(H)(N*1),N;A	N,O;l$15,N;B	·_consts+968(SB),J;W	J,N;Q(H)(N*1),N;A	80a,J;n	R8B,(H)(J*1);u$4,O;B	·_consts+968(SB),N;W	O,N;Q(H)(N*1),N;B	88a,O;n	R8B,(H)(O*1);B	F,D
A	l0+8(FP),K
A	68a,G;A$2,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17210(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;I	D,$2;V	a4;B	32(F),H;A	76a,N;w	N;B	96a,O;A(O)(H*1),J;A	64a,P;W$2,P;I	J,N;AI	a7;B	F,D;A	60a,F;A	P,G;U	a5

TEXT ·Fn19696(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;A	N,60a;C-48(N),O;A	O,64a;A	O,80(D);C-12(N),O;A$9844351,(F)(O*1);C-16(N),O;A	H,(F)(O*1);C-16(N),F;A	M,K;A$9612375,G;A	F,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17237(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F
A	l1+12(FP),H
A	H,N;A(N)(F*1),G;L	G,G;Z	a0
A	l2+16(FP),K
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17067(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a2;U	a1;a0:
A	l2+16(FP),K
A$8889996,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17237(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2;a1:
A	l2+16(FP),K
A$9843598,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17213(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;A	60a,M;C-28(M),H;A$9844351,(F)(H*1);C-32(M),H
A	l3+20(FP),N
A	N,(F)(H*1);W$-32,M
A	l2+16(FP),K
A$9614019,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17237(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F
A	l1+12(FP),H
W$4,H;A	H,68a;A(F)(H*1),H;A(H)(F*1),G
A	l2+16(FP),K
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17011(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;A	68a,H;A(H)(F*1),H;W$4,H;A(H)(F*1),H;L	H,H;Z	a4;C	8(H),N;A(N)(F*1),N;L	N,N;Z	a4;A	H,H;A(H)(F*1),H;A	60a,O;C-36(O),J;A	N,(F)(J*1);C-40(O),N;A	H,(F)(N*1);C-44(O),H;A$9844351,(F)(H*1);A	64a,M;A	M,H
A	l3+20(FP),N
A	N,(F)(H*1)
A	l2+16(FP),K
A$8604891,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17237(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:X	D,D
A D,r0+24(FP)
d
a3:B	F,D;a4:A	60a,G;A	G,80(D);A$1,D
A D,r0+24(FP)
d

TEXT ·Fn19734(SB),$64-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	132(G),H;A(H)(F*1),H;A	H,N;l$2,H;L	M,M;Z	a5;L	H,H;Z	a0;C	136(G),K;Q(F)(K*1),K;AA$2,K;AC	a4;a0:AA$0,N;AE	a3;A	N,K;l$8256,N;I	N,$8256;A$4,M;A$3,N;AZ	N,M;Z	ad;L	H,H;V	ad;AA$3,K;AC	a1;W$144,G;Q(G)(F*1),G;L$7,G;V	a2;a1:X	D,D
A D,r0+24(FP)
d
a2:A$5,D
A D,r0+24(FP)
d
a3:u$4,N;l$1,N;A	N,D
A D,r0+24(FP)
d
a4:X	D,D
A D,r0+24(FP)
d
a5:L	H,H;Z	a8;AA$2,N;AE	a6;X	M,M;U	ad;a6:C	136(G),H;A(F)(H*1),H;L	H,H;V	a7;X	M,M;U	ad;a7:L$-193,H;Z	a9;X	M,M;U	ad;a8:AA$2,N;AC	ag;a9:C	140(G),H;A(H)(F*1),F;I	F,$64;V	af
B	D,m+0(FP)
A	G,l1+12(FP)
A	G,K;A$126,G;A$-1,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn19840(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ae;L	D,D;Ac	ac;B	32(F),H
A	l1+12(FP),M
W$56,M;A(M)(H*1),K;A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn19877(SB);E 16a,D;L	D,D;V	aa;X	G,G;U	ab;aa:
B	m+0(FP),G
B	32(G),G;C	4(D),F;A(F)(G*1),G;L	G,G;Al	CL;Q	CL,G;ab:L	G,G;V	ac;X	M,M;U	ad;ac:A$1,M;ad:A	M,D
A D,r0+24(FP)
d
ae:X	D,D
A D,r0+24(FP)
d
af:X	D,D
A D,r0+24(FP)
d
ag:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn19752(SB),$96-20
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),F;A	F,72a;C-96(F),H;B	32(D),N;A	H,80(D);L	K,K;Z	a7;I	F,$92;Z	a0;C-92(F),H;C	12(K),O;A(O)(N*1),O;A	H,H;A	O,(N)(H*1);a0:
A	K,l0+8(FP)
I	F,$88;Z	a1;C-88(F),H;C	16(K),O;A(O)(N*1),O;A	H,H;A	O,(N)(H*1);a1:C-92(F),H;A(H)(N*1),K;W$-88,F;A(F)(N*1),M;A$9420218,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18003(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	a2;X	D,D;U	a8;a2:A	D,80a;B	F,D;A$4,K;B D,(g);A K,8a;R ·gcasmFwdFn17054(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;L	D,D;Z	a6;A	D,76a;B	32(G),F;A	72a,M;I	M,$4;Z	a3;C-4(M),O
A	l0+8(FP),J
W$4,J;A(J)(F*1),J;C	8(J),P;A(P)(F*1),P;A	O,O;A	P,(F)(O*1);A	J,O;A(O)(F*1),O;C-8(M),J;A	J,J;A	O,(F)(J*1);a3:C-4(M),O;A(O)(F*1),K;C-8(M),O;A(O)(F*1),F;C-80(M),O;A	O,84a;C-84(M),H;B	G,D;A	F,G;A	O,M;A	80a,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn18001(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a4;B	32(F),H;A	72a,N;W$-84,N;A(N)(H*1),M;B	F,D;A	76a,K;A	84a,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17049(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	a5;a4:B	F,D;A	80a,K;B D,(g);A K,8a;R ·gcasmFwdFn17981(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A	76a,K;B D,(g);A K,8a;R ·gcasmFwdFn17052(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	G,F;X	D,D;U	a8;a5:B	F,D;A	80a,K;B D,(g);A K,8a;R ·gcasmFwdFn17981(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	G,F;A	76a,D;U	a8;a6:B	G,D;A	80a,K;B D,(g);A K,8a;R ·gcasmFwdFn17981(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	G,F;X	D,D;U	a8;a7:B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$9132669,K;A$66,G;A$8829703,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$34,K;A$114,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;X	D,D;a8:A	72a,G;A	G,80(F)
A D,r0+16(FP)
d
a9:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn19799(SB),$96-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	16(M),H;A(H)(F*1),N;I	N,$16;Z	a6;L	G,G;Z	a3;I	G,$5;AP	a0;X	D,D;U	az;a0:I	N,$12;AN	a1;X	D,D;U	a7;a1:W	K,G;A	G,G;Q(G)(F*1),G;L	G,G;Z	a2;X	D,D;U	a7;a2:
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,84a;A	N,64a;A	K,G;C(N)(M*1),O;A	O,52a;Q(G)(F*1),G;X	F,F;U	a9;a3:C	20(M),G;A(G)(F*1),K;I	K,$-1;V	a4;A	N,(F)(G*1);U	a5;a4:I	K,N;Z	a5;X	D,D;U	a7;a5:C	24(M),G;w(F)(G*1);A$1,D
A D,r0+24(FP)
d
a6:X	D,D;a7:
A D,r0+24(FP)
d
a8:B	G,D;A	P,G;A	N,K;A	O,F;a9:A	F,44a;A	K,60a;AB	CL,K;B D,(g);A K,8a;R ·gcasmFwdFn18776(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	ad;A	60a,H;A	H,M;s	F,M;AB(M),M;A	44a,N;W	N,N;C(N)(N*4),N;C(M)(N*1),O;C-48(O),O;W	N,M;I	O,$255;AG	ac;C	1(H),N;A	N,J;Q(J)(F*1),P;L	P,P;Z	aa;I	P,$46;Z	aa;I	M,$48;V	a8;X	D,D;U	ae;aa:A	52a,M;A	M,M;n	R9B,(F)(M*1);Q(J)(F*1),M;I	M,$46;Z	ab;X	D,D;U	ae;ab:C	2(H),M;A	M,M;Q(M)(F*1),F;W$4,H;X	D,D;U	ai;ac:X	D,D;U	ae;ad:X	D,D;ae:L	D,D;V	af;X	D,D;U	a7;af:A	84a,G;W$4,(F)(G*1);ag:A$1,D;U	a7;ah:w	H;A	J,F;A	O,D;ai:A	D,80a;A	H,68a;AB	DL,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn18776(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	am;A	68a,H;C-2(H),M;A	M,M;s	F,M;AB(M),M;A	80a,N;W	N,N;C(N)(N*4),N;C(M)(N*1),O;C-48(O),O;W	N,M;I	O,$255;AG	al;C-1(H),N;A	N,N;Q(N)(F*1),J;L	J,J;Z	aj;I	J,$46;Z	aj;I	M,$48;V	ah;X	D,D;U	ae;aj:
A	l2+16(FP),M
A	64a,J;C(J)(M*1),P;C	1(P),P;A	P,P;n	R9B,(F)(P*1);Q(N)(F*1),N;I	N,$46;Z	ak;X	D,D;U	ae;ak:A	H,N;Q(N)(F*1),F;X	D,D;U	ao;al:X	D,D;U	ae;am:X	D,D;U	ae;an:A	P,F;A	N,H;A	O,D;ao:A	D,76a;A	H,56a;AB	DL,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn18776(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	as;A	56a,H;A	H,M;s	F,M;AB(M),M;A	76a,N;W	N,N;C(N)(N*4),N;C(M)(N*1),O;C-48(O),O;W	N,M;I	O,$255;AG	ar;C	1(H),N;A	N,J;Q(J)(F*1),P;L	P,P;Z	ap;I	P,$46;Z	ap;I	M,$48;V	an;X	D,D;U	ae;ap:
A	l2+16(FP),M
A	64a,N;C(N)(M*1),P;C	2(P),P;A	P,P;n	R9B,(F)(P*1);Q(J)(F*1),O;I	O,$46;Z	aq;X	D,D;U	ae;aq:W$2,H;A	H,O;Q(O)(F*1),F;X	D,D;U	au;ar:X	D,D;U	ae;as:X	D,D;U	ae;at:A	J,F;A	O,D;au:A	D,72a;A	H,48a;AB	DL,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn18776(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	ax;A	48a,H;A	H,M;s	F,M;AB(M),M;A	72a,N;W	N,N;C(N)(N*4),N;C(N)(M*1),O;C-48(O),O;W	N,M;I	O,$255;AG	aw;w	H;A	H,N;Q(N)(F*1),J;L	J,J;Z	av;I	J,$46;Z	av;I	M,$48;V	at;X	D,D;U	ae;av:
A	l2+16(FP),G
A	64a,K;C(K)(G*1),G;C	3(G),G;A	G,G;n	R9B,(F)(G*1);Q(N)(F*1),G;L	G,G;AR	CL;Q	CL,D;U	ae;aw:X	D,D;U	ae;ax:X	D,D;U	ae;ay:AH	G;w	K;az:A	K,O;Q(O)(F*1),O;W$-48,O;Q	R9B,O;I	O,$54;AG	b0;B	·_consts+976(SB),J;C(J)(O*4),O;A	O,O;A(O)(F*1),O;U	b1;b0:A$-1,O;b1:L	O,O;Ac	b2;z$4,D;AB	R9B,O;AF	O,D;I	G,$1;V	ay;A	D,G;z$8,D;l$65280,G;u$8,G;AF	D,G;C(N)(M*1),K;A	K,K;AS	G,(F)(K*1);W$2,(F)(H*1);U	ag;b2:X	D,D;U	a7

TEXT ·Fn198(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(O)(F*1),O;I	O,$1;V	a1;B	·_consts+8(SB),O;C	56(K),J;Q(J)(F*1),J;C	48(K),N;A(O)(F*1),O;I	J,$8;V	a3;A	N,J;A(J)(F*1),J;L	O,O;Z	a5;C	16(J),P;A(F)(P*1),P;I	P,O;Z	a5;C	16(O),T;Q(T)(F*1),T;AA$0,T;AC	a8;C	312(P),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,P;A(P)(F*1),P;AH	T;U	ab;a0:X	T,T;U	a9;a1:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,K;X	G,G;A	G,M;A	G,H;A	G,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	O,O;V	a4;A$9,K;A$1,G;X	M,M;A$18,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,O;A(O)(F*1),M;W$20,M;A$3,K;A$1,G;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-8(J),H;A	H,H;A(H)(F*1),M;L	M,M;Z	a7
A	G,l1+12(FP)
B	H,72a;C	16(K),H;A(H)(F*1),H;B	·_consts(SB),M;A(M)(F*1),F;L	H,H;t	H,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a2;L	D,D;V	a6;B	32(F),G
A	l1+12(FP),H
A	H,H;B	72a,M;A(M)(G*1),K;A(H)(G*1),G;A	G,68a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn371(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),G;A	68a,F;W$-8,F;A	F,F;A	D,(G)(F*1);a6:
d
a7:C	16(J),G;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn195(SB)
B	m+0(FP),G
I	40(G),$0;V	a2
d
a8:W$8,P;A(P)(F*1),P;I	P,O;AR	R12B;Q	R12B,T;Z	a9;L	P,P;V	a8;a9:L	T,T;Z	a3;U	a5;aa:W$4,P;AH	T;ab:A	P,Y;A(Y)(F*1),Y;I	Y,O;AR	R13B;Q	R13B,Y;Z	ac;L	T,T;V	aa;A	Y,T;U	a9;ac:A	Y,T;U	a9

TEXT ·Fn19824(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
AV	AL,(D);L	K,K;V	a0;B	D,F;A$193,D;A$786690,G;U	ac;a0:L	G,G;V	a1;X	D,D;U	ad;a1:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	32(D),F;AA$2,M;AC	a7;A	K,H;A(H)(F*1),N;L	N,N;AN	a7;B	H,72a;X	N,N;U	a3;a2:B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),M
B	H,F;B	O,H;a3:A	N,68a;L	N,N;AP	a4;X	F,F;U	a6;a4:A(F)(H*1),O;I	O,N;AI	a5;X	F,F;U	a6;a5:C	4(K),O;A(F)(O*1),O;C(O)(N*4),O;A	O,O;A(F)(O*1),F;a6:A	F,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn19822(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ag;L	D,D;Z	af;B	32(F),H;A	68a,N;w	N;B	72a,O;A(O)(H*1),J;I	J,N;AI	a2;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),M
B	H,F;a7:AA$3,M;AC	a8;A	G,K;B D,(g);A K,8a;R ·gcasmFwdFn19899(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ag;L	D,D;V	ae;B	32(G),F;B	G,D
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),M
a8:A	M,H;l$1,H;A	H,56a;L	H,H;Z	a9;C	112(G),N;A(F)(N*1),O;C	1(O),J;A	J,(F)(N*1);L	O,O;AI	a9;X	D,D;U	ad;a9:u$1,M;l$1,M;AH	M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn19443(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ag;L	D,D;Z	aa;A$1,D;U	ad;aa:A	56a,G;L	G,G;V	ab;A$226,D;A$524303,G;U	ac;ab:B	F,D
A	l1+12(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn20024(SB)
B	m+0(FP),D
I	40(D),$0;V	ag;B	D,F;A$226,D;A$524303,G;ac:A	G,64a;A	D,60a;B	F,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	ag;A$9124805,K;A	60a,G;A$8470542,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	ag;A$11,K;A	64a,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	ag;X	D,D;ad:
A D,r0+24(FP)
d
ae:Al	CL;Q	CL,D
A D,r0+24(FP)
d
af:A$1,D
A D,r0+24(FP)
d
ag:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn199(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(O)(F*1),O;I	O,$1;V	a1;B	·_consts+16(SB),O;C	56(K),J;Q(J)(F*1),J;C	48(K),N;A(O)(F*1),O;I	J,$8;V	a3;A	N,J;A(J)(F*1),J;L	O,O;Z	a5;C	16(J),P;A(F)(P*1),P;I	P,O;Z	a5;C	16(O),T;Q(T)(F*1),T;AA$0,T;AC	a8;C	312(P),T;A(T)(F*1),T;L	T,T;Z	a0;W$328,P;A(P)(F*1),P;AH	T;U	ab;a0:X	T,T;U	a9;a1:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A$1,K;X	G,G;A	G,M;A	G,H;A	G,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a2:
d
a3:L	O,O;V	a4;A$9,K;A$1,G;X	M,M;A$18,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a4:W$4,O;A(O)(F*1),M;W$20,M;A$3,K;A$1,G;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a2
d
a5:C-8(J),H;A	H,H;A(H)(F*1),M;L	M,M;Z	a7
A	G,l1+12(FP)
B	H,72a;C	16(K),H;A(H)(F*1),H;B	·_consts(SB),M;A(M)(F*1),F;L	H,H;t	H,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a2;L	D,D;V	a6;B	32(F),G
A	l1+12(FP),H
A	H,H;B	72a,M;A(M)(G*1),K;A(H)(G*1),G;A	G,68a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn371(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),G;A	68a,F;W$-8,F;A	F,F;A	D,(G)(F*1);a6:
d
a7:C	16(J),G;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn195(SB)
B	m+0(FP),G
I	40(G),$0;V	a2
d
a8:W$8,P;A(P)(F*1),P;I	P,O;AR	R12B;Q	R12B,T;Z	a9;L	P,P;V	a8;a9:L	T,T;Z	a3;U	a5;aa:W$4,P;AH	T;ab:A	P,Y;A(Y)(F*1),Y;I	Y,O;AR	R13B;Q	R13B,Y;Z	ac;L	T,T;V	aa;A	Y,T;U	a9;ac:A	Y,T;U	a9

TEXT ·Fn20259(SB),$72-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	76(K),H;A(H)(F*1),H;L	H,H;Z	a0;C	20(H),N;A(N)(F*1),N;L	N,N;V	a0;W$40,H;w(F)(H*1);a0:B	F,56a;C	72(K),H;A(H)(F*1),H;L	H,H;Z	a1;C	20(H),N;A(N)(F*1),N;L	N,N;V	a1;W$40,H;w(F)(H*1);a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A$88,M;A	K,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
A	l1+12(FP),F
C	56(F),H;A	H,52a;B	56a,N;A$0,(N)(H*1);C	48(F),O;B$0,(N)(O*1);C	16(F),J
A	l0+8(FP),P
C	16(P),T;C	24(P),Y;B(Y)(N*1),Y;C	24(F),c;B	Y,(N)(c*1);A	T,T;B(T)(N*1),T;A	J,J;B	T,(N)(J*1);A(O)(N*1),J;L	J,J;V	a2;A	O,48a
B	m+0(FP),D
B D,(g);R ·gcasmFwdFn18029(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F;A	48a,H;A	D,(F)(H*1);L	D,D;Z	a8
A	l0+8(FP),P
A	D,J;B	F,N;a2:C	48(P),F;A(N)(F*1),G
B	m+0(FP),D
A	J,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn18048(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;V	a3;X	D,D;U	a9;a3:B	32(F),G;A	52a,H;A(H)(G*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn18459(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),G
A	l0+8(FP),F
W$56,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn18460(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:X	D,D
A D,r0+16(FP)
d
a5:B	32(G),G;A	52a,F;A	D,(G)(F*1);L	D,D;V	a6;X	D,D;U	a9;a6:
A	l0+8(FP),F
W$52,F;A(F)(G*1),F
A	l1+12(FP),K
W$52,K;A	F,(G)(K*1);L	F,F;V	a7;A$1,D;U	a9;a7:W$16,F;w(G)(F*1);A$1,D;U	a9;a8:X	D,D;a9:L	D,D;AO	CL;Q	CL,D
A D,r0+16(FP)
d

TEXT ·Fn20507(SB),$208-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;A	N,108a;C-16(N),O;A	O,80(D);C	108(K),O;A	O,180a;A(O)(F*1),J;C-4(N),P;A	P,176a;A	J,(F)(P*1);I	H,$1073741824;AE	a0;C	32(K),J;A	J,100a;C	384(K),T;A	T,152a;C	256(K),Y;A	Y,148a;C	128(K),c;A	c,144a;U	aa;a0:L	H,H;Z	a1;C-4(N),J;C	80(K),T;Q(F)(T*1),T;A	80(D),Y;A	Y,132a;C-16(Y),c;A	c,80(D);A	J,J;B	J,192a;A(F)(J*1),c;C	128(K),N;A	N,128a;C	256(K),O;A	O,124a;C	384(K),P;A	P,120a;C	32(K),J;A	J,96a;l$7,c;AA$1,T;AE	a7;U	a3;a1:A(F)(P*1),G;A	G,(F)(O*1);A	N,80(D);A$1,D
A D,r0+24(FP)
d
a2:AH	H;w	M;w	G;A	124a,O;A	N,c;A	128a,N;a3:L	c,c;V	a4;A	H,112a;A	G,156a;A	M,160a;A	c,72a;A	J,J;B	J,184a;B(F)(J*1),J;C-8(Y),T;A	T,172a;B	J,(F)(T*1);C-8(Y),K;A	N,G;A	O,M;A	P,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn20499(SB)
B	m+0(FP),D
B	32(D),F;A	172a,N;B(F)(N*1),N;B	184a,O;B	N,(F)(O*1);A	156a,G
A	l0+8(FP),K
A	112a,H;A	160a,M;A	128a,N;A	124a,O;A	96a,J;A	120a,P;A	132a,Y;A	72a,c;a4:C(c)(K*1),T;C	32(T),T;A	M,N;Q(F)(N*1),N;A	T,T;Q(F)(T*1),O;n	R8B,(F)(T*1);X	O,N;A	G,O;n	R8B,(F)(O*1);C	1(c),N;l$7,N;I	H,$1;V	a2;a5:B	192a,G;A	N,(F)(G*1);A	Y,80(D);A	108a,N;A	180a,O;A	176a,P;U	a1;a6:AH	H;w	M;w	G;A	124a,O;A	120a,P;A	N,c;A	128a,N;a7:L	c,c;V	a8;A	H,116a;A	G,164a;A	M,168a;A	c,76a;A	J,J;B	J,184a;B(F)(J*1),J;C-8(Y),T;A	T,172a;B	J,(F)(T*1);C-8(Y),K;A	N,G;A	O,M;A	P,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn20499(SB)
B	m+0(FP),D
B	32(D),F;A	172a,N;B(F)(N*1),N;B	184a,O;B	N,(F)(O*1);A	164a,G
A	l0+8(FP),K
A	116a,H;A	168a,M;A	128a,N;A	124a,O;A	96a,J;A	120a,P;A	132a,Y;A	76a,c;a8:C(c)(K*1),T;C	32(T),T;A	M,N;Q(F)(N*1),N;A	G,O;A	T,T;Q(F)(T*1),P;X	N,P;n	R11B,(F)(O*1);n	R11B,(F)(T*1);C	1(c),N;l$7,N;I	H,$1;V	a6;U	a5;a9:A	176a,P;A	148a,Y;A	144a,c;A	N,G;A	O,M;A	T,H;A	108a,N;A	180a,O;A	152a,T;aa:A	G,92a;A	M,88a;A	H,68a;C-4(N),O;C	80(K),P;Q(F)(P*1),P;A	80(D),N;A	N,104a;C-16(N),H;A	H,80(D);A	O,O;B	O,192a;A(F)(O*1),H;l$7,H;AA$1,P;AC	ab;A	G,P;A$1073741824,G;A	G,140a;A	P,G;U	ah;ab:A	G,P;A$1073741824,G;A	G,136a;A	P,G;U	ad;ac:C-1(Y),H;w	M;w	G;A	148a,Y;A	144a,c;A	H,136a;A	T,H;A	152a,T;ad:L	H,H;V	ae;A	G,52a;A	M,56a;A	H,80a;C-8(N),K;W$-8,N;A	N,172a;A	J,O;B	O,184a;B(F)(O*1),O;B	O,(F)(N*1);A	c,G;A	Y,M;A	T,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn20499(SB)
B	m+0(FP),D
B	32(D),F;A	172a,N;B(F)(N*1),N;B	184a,O;B	N,(F)(O*1);A	52a,G
A	l0+8(FP),K
A	80a,H;A	56a,M;A	104a,N;B	192a,O;A	100a,J;A	92a,P;A	152a,T;A	148a,Y;A	144a,c;ae:C(K)(H*1),T;C	32(T),T;A	T,T;Q(F)(T*1),Y;A	M,c;Q(F)(c*1),c;n	R15B,(F)(T*1);X	c,Y;A	G,T;n	R13B,(F)(T*1);C	1(H),T;l$7,T;A	136a,Y;I	Y,$1;V	ac;af:A	T,(F)(O*1);A	N,80(D);C	1073741824(P),N;A	88a,O;W$1073741824,O;A	68a,P;C-1073741824(P),T;I	P,$1073741824;Ac	a9;A	176a,P;A	T,H;A	N,G;A	O,M;A	108a,N;A	180a,O;U	a0;ag:C-1(T),H;w	M;w	G;A	152a,T;A	148a,Y;A	144a,c;A	H,140a;A	J,H;A	100a,J;ah:L	H,H;V	ai;A	G,60a;A	M,64a;A	H,84a;C-8(N),O;A	O,172a;C-8(N),K;A	J,N;B	N,184a;B(F)(N*1),N;B	N,(F)(O*1);A	c,G;A	Y,M;A	T,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn20499(SB)
B	m+0(FP),D
B	32(D),F;A	172a,N;B(F)(N*1),N;B	184a,O;B	N,(F)(O*1);A	60a,G
A	l0+8(FP),K
A	84a,H;A	64a,M;A	104a,N;B	192a,O;A	100a,J;A	92a,P;A	152a,T;A	148a,Y;A	144a,c;ai:C(K)(H*1),T;C	32(T),T;A	M,Y;Q(F)(Y*1),Y;A	G,c;A	T,T;Q(F)(T*1),J;X	J,Y;n	R13B,(F)(c*1);n	R13B,(F)(T*1);C	1(H),J;l$7,J;A	140a,T;I	T,$1;V	ag;A	J,T;A	100a,J;U	af

TEXT ·Fn21016(SB),$112-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),O;A	O,76a;C-16(O),J;A	J,80(D);A	K,J;B	J,96a;A(J)(F*1),J;C-4(O),P;A	P,92a;A	J,(F)(P*1);C-4(O),K;A	K,88a;X	M,M;A	M,H;A$1,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn20003(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a6;L	D,D;V	a0;B	F,D;X	G,G;U	a8;a0:A	D,80a;B	32(F),G;A	D,H;A(H)(G*1),G;I	G,$116;Z	a1;B	F,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A$9133819,K;A$836,G;A$8481697,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A$6,K;A$129,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;X	F,F;U	a3;a1:A	D,K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn18580(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;L	D,D;V	a2;B	G,D;X	F,F;U	a3;a2:B	32(G),F;C	80(D),H;A(H)(F*1),M;C	1(M),N;A	N,(F)(H*1);L	M,M;A$0,F;Af	D,F;B	G,D;a3:A	F,84a;A	80a,K;B D,(g);A K,8a;R ·gcasmFwdFn18570(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;A	84a,K;L	K,K;V	a4;X	G,G;U	a8;a4:B	32(D),F;W$8,K;A	76a,M;C-8(M),N;C-12(M),H;A	92a,O;A(O)(F*1),F;A	F,72a;A	88a,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18670(SB)
B	m+0(FP),D
B	32(D),F;A	92a,N;A(N)(F*1),N;L	N,N;Z	a5;A	76a,G;C-8(G),H;A(H)(F*1),H;L	H,H;Z	a5;C-12(G),H;A(H)(F*1),H;L	H,H;Z	a5;B	96a,K;A	72a,H;A	H,(F)(K*1);A	84a,G;U	a8;a5:A	84a,K;B D,(g);A K,8a;R ·gcasmFwdFn18226(SB)
B	m+0(FP),G
I	40(G),$0;Z	a7;a6:X	D,D
A D,r0+24(FP)
d
a7:B	G,D;X	G,G;a8:A	76a,F;A	F,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn2141(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),H;A(F)(H*1),H;L	H,H;V	a0;C	16(K),H;A(H)(F*1),H;W$-8,H;A	H,H;A(F)(H*1),H;A	80(D),K;C-16(K),N;A	N,80(D);C	8(G),O;A$4,(F)(O*1);A	G,O;B$0,(F)(O*1);A(H)(F*1),H;C	8(H),O;A(O)(F*1),O;L	O,O;Z	a2
A	G,l1+12(FP)
A	K,60a;A	N,76a;A	O,68a;A	H,H;A(H)(F*1),H;A	H,64a;A	H,M;U	a4;a0:B D,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a1
d
a1:
d
a2:A	K,80(D)
d
a3:A	J,O;a4:C	8(H),J;A	J,J;Q(F)(J*1),P;L	P,P;Z	a7;A	H,72a;W$-4,P;I	P,$1;y	a6;C	4(H),P;A	P,P;A(P)(F*1),P;A	H,T;A(T)(F*1),T;A(J)(F*1),J;C-8(K),Y;A	J,(F)(Y*1);C-12(K),Y;A	P,(F)(Y*1);A	N,P;A	T,(F)(P*1);L$65280,J;Z	a5;A	T,J;w(F)(J*1);a5:A	N,K;B D,(g);A K,8a;R ·gcasmFwdFn13636(SB)
B	m+0(FP),D
I	40(D),$0;V	a1
A	l1+12(FP),K
A	K,G;A	76a,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13656(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),F
A	l1+12(FP),G
A	60a,K;A	72a,H;A	64a,M;A	76a,N;A	68a,O;U	a7;a6:A	G,K;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13656(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),F
A	l1+12(FP),G
A	60a,K;A	72a,H;A	64a,M;A	76a,N;A	68a,O;a7:W$32,H;A	O,J;z$5,O;W	M,O;I	H,O;AE	a3;U	a2

TEXT ·Fn21520(SB),$80-12
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),G;C	88(K),F;A	F,60a;C	64(K),H;A	H,56a;C	92(K),M;A(M)(G*1),K;A(F)(G*1),F;A	F,52a;A(H)(G*1),G;A	G,48a;B D,(g);A K,8a;R ·gcasmFwdFn17981(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G
A	l0+8(FP),F
W$96,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn18470(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),H
W$100,H;A(H)(F*1),K;A$9135325,G;A$1134,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),K
C	8(K),N;A(N)(F*1),N;L	N,N;Z	a0;C	12(K),O;A(O)(F*1),G;A	N,K;A$9135325,M;A$1137,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),K
a0:C	16(K),N;A(N)(F*1),N;L	N,N;Z	a1;C	20(K),O;A(O)(F*1),G;A	N,K;A$9135325,M;A$1140,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),K
a1:C	24(K),N;A(N)(F*1),N;L	N,N;Z	a2;C	28(K),O;A(O)(F*1),G;A	N,K;A$9135325,M;A$1143,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),K
a2:C	32(K),N;A(N)(F*1),N;L	N,N;Z	a5;C	36(K),O;A(O)(F*1),G;A	N,K;A$9135325,M;A$1146,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Z	a4;a3:
d
a4:B	32(D),F
A	l0+8(FP),K
a5:B	F,64a;X	G,G;A$104,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);A	56a,F;A	48a,H;B	64a,N;A	H,(N)(F*1)
A	l0+8(FP),F
C	56(F),H;A$19,(N)(H*1);C	48(F),H;B$4294967297,O;B	O,(N)(H*1);C	40(F),H;B$34359738371,O;B	O,(N)(H*1);W$4,F;A$64,(N)(F*1);A	60a,F;A	52a,H;A	H,(N)(F*1)
d

TEXT ·Fn21805(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	8(K),H;W$8,G;C	44(K),M;A(M)(F*1),K;A(H)(F*1),H;A	H,56a;A(G)(F*1),G;A	G,60a;B D,(g);A K,8a;R ·gcasmFwdFn17281(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	af;L	D,D;Z	ae;A	D,64a;B	32(G),F
A	l2+16(FP),N
AA$2,N;AE	a0;A	60a,O;A$1,K;U	a3;a0:A	56a,K;L	K,K;V	a1;A	60a,O;X	K,K;U	a3;a1:A	60a,O;L	O,O;V	a2;X	K,K;U	a3;a2:A	D,M;B	G,D;A	O,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17771(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	af;B	32(F),N;L	D,D;AR	R9B;Q	R9B,O;A	64a,D;B	F,G;B	N,F;A	O,K
A	l2+16(FP),N
A	60a,O;a3:L$3,N;Z	ah;AA$1,N;AE	a4
A	l1+12(FP),J
A	l0+8(FP),T
U	a5;a4:
A	l1+12(FP),J
C	12(J),P
A	l0+8(FP),T
C	12(T),Y;A(F)(Y*1),Y;A(F)(P*1),M;L	Y,Y;Z	a5;L	M,M;V	ac;a5:AA$0,N;AC	ab;C	16(J),H;C	16(T),M;A(F)(M*1),M;A(F)(H*1),H;L	M,M;Z	aa;L	H,H;Z	a9;L	K,K;Z	a8;L	M,M;Z	a7;C	12(M),N;A(F)(N*1),N;C	12(H),O;A(F)(O*1),O;L	N,N;A$1,J;A$-1,P;t	P,J;I	O,N;V	ak;C	4(M),O;A(F)(O*1),O;C	4(H),T;A(F)(T*1),T;I	T,O;Ac	ak;L	N,N;A$1,N;t	N,P;I	T,O;AI	al;L	O,O;AN	a6;A	M,M;A(F)(M*1),M;A	H,H;A(F)(H*1),H;C(M)(O*4),M;C-4(M),M;C(H)(O*4),H;C-4(H),H;C	1(O),N;U	an;a6:X	F,F;U	aj;a7:A$-1,F;U	aj;a8:X	K,K;A$1,F;U	ai;a9:X	F,F;U	ai;aa:X	F,F;U	ai;ab:X	F,F;U	ai;ac:L	K,K;V	ad;X	K,K;A$1,F;U	ai;ad:A	O,K;A	D,H;B	G,D;A	Y,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17772(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	af;L	D,D;AR	CL;Q	CL,K;A	64a,D;B	F,G;A$1,F;U	ai;ae:X	D,D;U	ag;af:X	D,D
A D,r0+24(FP)
d
ag:
A D,r0+24(FP)
d
ah:A	K,68a;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;V	af;A	68a,D;U	ag;ai:l	F,K;U	ah;aj:L	F,F;AR	SIB;Q	SIB,K;A$1,F;U	ai;ak:A	J,F;U	aj;al:A	P,J;U	ak;am:W$-4,M;W$-4,H;an:A	M,O;A(F)(O*1),O;A	H,T;A(F)(T*1),T;I	T,O;AE	ak;AG	al;AH	N;I	N,$2;AP	am;X	F,F;U	aj

TEXT ·Fn21806(SB),$72-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
AV	AL,(D);L$135,G;Z	af
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	32(D),G;C	44(K),F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn17281(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ab;L	D,D;Z	ad;A	D,60a
A	l1+12(FP),F
AA$2,F;AE	a0;A$1,H;U	a2;a0:B	32(G),H
A	l0+8(FP),N
C	8(N),O;C	32(N),J;A(J)(H*1),J;A(O)(H*1),K;AA$13,J;AC	a1;u$14,J;l$1,J;A	D,M;B	G,D;A	J,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17632(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;Al	SIB;Q	SIB,H;A	60a,D;B	F,G
A	l1+12(FP),F
U	a2;a1:A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17633(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;AO	DIB;Q	DIB,H;A	60a,D;B	F,G
A	l1+12(FP),F
a2:AA$1,F;AC	a6
A	l2+16(FP),M
I	M,$1;V	a4;L	H,H;V	a3;X	H,H;U	a6;a3:
A	l0+8(FP),K
A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17735(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;AO	DIB;Q	DIB,H;A	60a,D;B	F,G
A	l1+12(FP),F
U	a6;a4:L	H,H;V	a5;X	H,H;U	a6;a5:
A	l0+8(FP),K
A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17736(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;AO	DIB;Q	DIB,H;A	60a,D;B	F,G
A	l1+12(FP),F
a6:AA$0,F;AC	a8;L	H,H;V	a7;X	H,H;U	aa;a7:B	G,D
A	l0+8(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn17737(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ab;L	D,D;AO	DL;Q	DL,H;A	60a,D
A	l1+12(FP),F
a8:l$3,F;I	F,$3;V	aa;L	H,H;V	a9;X	H,H;U	aa;a9:
A	l0+8(FP),K
A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17738(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;AO	CL;Q	CL,H;A	60a,D;B	F,G;aa:A	H,56a;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;Z	ac;ab:X	D,D
A D,r0+24(FP)
d
ac:A	56a,D;U	ae;ad:X	D,D;ae:
A D,r0+24(FP)
d
af:A$1,D
A D,r0+24(FP)
d

TEXT ·Fn22098(SB),$112-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),G;A	G,88a;W$-544,G;C	8(K),F;A	F,F;s	32(D),F;A	G,80(D);A(F),K;B D,(g);A K,8a;R ·gcasmFwdFn18081(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3
A	l2+16(FP),H
C-513(H),F;I	F,$-510;y	a2;L	D,D;AI	a0;B	G,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9119955,K;A$289,G;A$8411888,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$57,K;A$166,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;X	D,D;U	a5;a0:A	D,92a;A	88a,K;C-528(K),F;A	F,100a;C-532(K),N;B	G,D;A	F,K;A	N,G
A	l1+12(FP),M
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn20601(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;Z	a1;B	32(F),T;A	88a,Y;W$-532,Y;A	Y,96a;A(Y)(T*1),N
A	l0+8(FP),M
W$20,M;B	F,D;X	K,K;A$672,G;A	100a,H;A	K,O;A	K,J;A	92a,P;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;A P,36a;R ·gcasmFwdFn20602(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;Z	a1;B	32(F),T;A	96a,Y;A(Y)(T*1),N
A	l0+8(FP),K
W$32,K;B	F,D;A$672,G;X	M,M;A	100a,H;A	M,O;A	M,J;A	92a,P;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;A P,36a;R ·gcasmFwdFn20602(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;Z	a1;A$1,D;U	a5;a1:X	D,D;U	a5;a2:B	G,D;B D,(g);R ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$9119955,K;A$266,G;A$8411888,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;A$57,K;A$105,G;X	M,M;A	M,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:X	D,D
A D,r0+24(FP)
d
a4:X	D,D;a5:A	88a,G;A	G,80(F)
A D,r0+24(FP)
d

TEXT ·Fn22696(SB),$64-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	68(K),N;A(N)(F*1),N;I	H,N;AE	a0
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,8a;C	128(K),O;A	O,24a;X	J,J;U	a2;a0:A$1,D
A D,r0+24(FP)
d
a1:B	H,D;A	N,G;A	Y,H
A	l2+16(FP),M
A	P,N;A	O,J;A	24a,O;a2:A	80(D),P;A	P,16a;C-16(P),T;A	T,80(D);C(J)(M*1),T;A	T,T;A(F)(T*1),T;A	T,4a;C-8(P),Y;C(J)(M*1),c;C	4(c),c;A	c,c;C-4(P),M;C-8(P),D;A	O,O;A	D,D;Am$16,T;A	4a,P;X	P,T;l$-16711936,T;u$8,T;Am$24,P;X	T,P;C(J)(G*1),T;A	P,(F)(Y*1);A(F)(c*1),P;A	P,c;Am$16,P;X	c,P;l$-16711936,P;u$8,P;Am$24,c;X	P,c;A	c,(F)(M*1);A(O)(F*1),O;A(D)(F*1),P;A	P,c;u$16,P;A	P,52a;AK	O,P;A(F)(M*1),H;L	P,P;Z	a3;f	P,O;u$16,P;j	P,O;A	O,P;u$16,O;j	O,P;U	a4;a3:A	52a,N;C(N)(O*1),N;C-1(N),N;AT	N;A	N,P;A	8a,N;a4:A	H,40a;A	J,12a;C	136(K),O;u$16,H;C	132(K),N;C	140(K),G;A(G)(F*1),G;A	G,36a;A	40a,J;f	J,J;AK	J,G;W(F)(O*1),H;A(N)(F*1),N;L	G,G;Z	a5;f	G,O;u$16,G;j	G,O;A	O,G;u$16,O;j	O,G;U	a6;a5:A	36a,O;C(O)(J*1),G;C-1(G),G;AT	G;a6:C	144(K),O;A(O)(F*1),O;A	O,32a;A	P,J;X	H,P;f	P,P;AK	P,O;W	c,N;L	O,O;Z	a7;f	O,P;u$16,O;j	O,P;A	P,O;u$16,P;j	P,O;U	a8;a7:A	32a,c;C(c)(P*1),O;C-1(O),O;AT	O;a8:A	G,P;X	N,G;W	O,G;f	G,G;C	148(K),c;A(c)(F*1),c;A	c,28a;AK	G,c;L	c,c;Z	a9;f	c,G;u$16,c;j	c,G;A	G,c;u$16,G;j	G,c;U	aa;a9:A	T,c;A	28a,T;C(T)(G*1),G;C-1(G),G;AT	G;A	c,T;A	G,c;aa:X	c,J;f	J,G;C	152(K),J;A(J)(F*1),J;A	J,48a;AK	G,J;W	c,O;L	J,J;Z	ab;f	J,G;u$16,J;j	J,G;A	G,J;u$16,G;j	G,J;U	ac;ab:A	T,J;A	48a,T;C(T)(G*1),G;C-1(G),G;AT	G;A	J,T;A	G,J;ac:A	T,44a;A	Y,52a;C	160(K),G;X	O,N;C	156(K),T;C	164(K),Y;A(Y)(F*1),Y;X	O,P;f	P,O;A	Y,P;AK	O,Y;W(F)(G*1),N;A(T)(F*1),G;L	Y,Y;Z	ad;f	Y,O;u$16,Y;j	Y,O;A	O,P;u$16,O;j	O,P;U	ae;ad:C(P)(O*1),P;C-1(P),P;AT	P;ae:X	H,c;C	168(K),H;A(H)(F*1),H;A	J,O;X	N,J;f	J,J;A	H,T;AK	J,H;W	c,G;L	H,H;Z	af;f	H,J;u$16,H;j	H,J;A	J,H;u$16,J;j	J,H;U	ag;af:C(T)(J*1),H;C-1(H),H;AT	H;ag:A	P,J;X	G,P;W	H,P;f	P,P;C	172(K),T;A(T)(F*1),T;A	T,Y;AK	P,T;L	T,T;Z	ah;f	T,P;u$16,T;j	T,P;A	P,T;u$16,P;j	P,T;U	ai;ah:C(Y)(P*1),T;C-1(T),T;AT	T;ai:X	T,O;f	O,O;C	176(K),P;A(P)(F*1),P;A	P,Y;AK	O,P;W	T,H;L	P,P;Z	aj;f	P,O;u$16,P;j	P,O;A	O,P;u$16,O;j	O,P;U	ak;aj:C(Y)(O*1),P;C-1(P),P;AT	P;ak:C	184(K),O;X	H,G;C	180(K),Y;C	188(K),c;A(c)(F*1),c;X	H,J;f	J,H;A	c,J;AK	H,c;W(F)(O*1),G;A(Y)(F*1),O;L	c,c;Z	al;f	c,H;u$16,c;j	c,H;A	H,J;u$16,H;j	H,J;U	am;al:C(J)(H*1),J;C-1(J),J;AT	J;am:X	N,T;C	192(K),H;A(H)(F*1),H;A	P,N;X	G,P;f	P,P;A	H,Y;AK	P,H;W	T,O;L	H,H;Z	an;f	H,P;u$16,H;j	H,P;A	P,H;u$16,P;j	P,H;U	ao;an:C(Y)(P*1),H;C-1(H),H;AT	H;ao:A	J,P;X	O,J;W	H,J;f	J,J;C	196(K),T;A(T)(F*1),T;A	T,Y;AK	J,T;L	T,T;Z	ap;f	T,J;u$16,T;j	T,J;A	J,T;u$16,J;j	J,T;U	aq;ap:C(Y)(J*1),T;C-1(T),T;AT	T;aq:X	T,N;f	N,N;C	200(K),J;A(J)(F*1),J;A	J,Y;AK	N,J;W	T,H;L	J,J;Z	ar;f	J,N;u$16,J;j	J,N;A	N,J;u$16,N;j	N,J;U	as;ar:C(Y)(N*1),J;C-1(J),J;AT	J;as:C	208(K),N;X	H,O;C	204(K),Y;C	212(K),c;A(c)(F*1),c;X	H,P;f	P,H;A	c,P;AK	H,c;W(F)(N*1),O;A(Y)(F*1),N;L	c,c;Z	at;f	c,H;u$16,c;j	c,H;A	H,P;u$16,H;j	H,P;U	au;at:C(P)(H*1),P;C-1(P),P;AT	P;au:X	G,T;C	216(K),G;A(G)(F*1),G;A	J,H;X	O,J;f	J,J;A	G,Y;AK	J,G;W	T,N;L	G,G;Z	av;f	G,J;u$16,G;j	G,J;A	J,G;u$16,J;j	J,G;U	aw;av:C(Y)(J*1),G;C-1(G),G;AT	G;aw:A	P,J;X	N,P;W	G,P;f	P,P;C	220(K),T;A(T)(F*1),T;A	T,Y;AK	P,T;L	T,T;Z	ax;f	T,P;u$16,T;j	T,P;A	P,T;u$16,P;j	P,T;U	ay;ax:C(Y)(P*1),T;C-1(T),T;AT	T;ay:X	T,H;f	H,H;C	224(K),P;A(P)(F*1),P;A	P,Y;AK	H,P;W	T,G;L	P,P;Z	az;f	P,H;u$16,P;j	P,H;A	H,P;u$16,H;j	H,P;U	b0;az:C(Y)(H*1),P;C-1(P),P;AT	P;b0:C	232(K),H;X	G,N;C	228(K),Y;C	236(K),c;A(c)(F*1),c;X	G,J;f	J,G;A	c,J;AK	G,c;W(F)(H*1),N;A(Y)(F*1),H;L	c,c;Z	b1;f	c,G;u$16,c;j	c,G;A	G,J;u$16,G;j	G,J;U	b2;b1:C(J)(G*1),J;C-1(J),J;AT	J;b2:X	O,T;C	240(K),G;A(G)(F*1),G;A	P,O;X	N,P;f	P,P;A	G,Y;AK	P,G;W	T,H;L	G,G;Z	b3;f	G,P;u$16,G;j	G,P;A	P,G;u$16,P;j	P,G;U	b4;b3:C(Y)(P*1),G;C-1(G),G;AT	G;b4:A	J,P;X	H,J;W	G,J;f	J,J;C	244(K),T;A(T)(F*1),T;A	T,Y;AK	J,T;L	T,T;Z	b5;f	T,J;u$16,T;j	T,J;A	J,T;u$16,J;j	J,T;U	b6;b5:C(Y)(J*1),T;C-1(T),T;AT	T;b6:X	T,O;f	O,O;C	248(K),J;A(J)(F*1),J;A	J,Y;AK	O,J;W	T,G;L	J,J;Z	b7;f	J,O;u$16,J;j	J,O;A	O,J;u$16,O;j	O,J;U	b8;b7:C(Y)(O*1),J;C-1(J),J;AT	J;b8:C	256(K),O;X	G,H;C	252(K),Y;C	260(K),c;A(c)(F*1),c;X	G,P;f	P,G;A	c,P;AK	G,c;W(F)(O*1),H;A(Y)(F*1),O;L	c,c;Z	b9;f	c,G;u$16,c;j	c,G;A	G,P;u$16,G;j	G,P;U	ba;b9:C(P)(G*1),P;C-1(P),P;AT	P;ba:X	N,T;C	264(K),G;A(G)(F*1),G;A	J,N;X	H,J;f	J,J;A	G,Y;AK	J,G;W	T,O;L	G,G;Z	bb;f	G,J;u$16,G;j	G,J;A	J,G;u$16,J;j	J,G;U	bc;bb:C(Y)(J*1),G;C-1(G),G;AT	G;bc:A	P,J;X	O,P;W	G,P;f	P,P;C	268(K),T;A(T)(F*1),T;A	T,Y;AK	P,T;L	T,T;Z	bd;f	T,P;u$16,T;j	T,P;A	P,T;u$16,P;j	P,T;U	be;bd:C(Y)(P*1),T;C-1(T),T;AT	T;be:X	T,N;f	N,N;C	272(K),P;A(P)(F*1),P;A	P,Y;AK	N,P;W	T,G;L	P,P;Z	bf;f	P,N;u$16,P;j	P,N;A	N,P;u$16,N;j	N,P;U	bg;bf:C(Y)(N*1),P;C-1(P),P;AT	P;bg:C	280(K),N;X	G,O;C	276(K),Y;C	284(K),c;A(c)(F*1),c;X	G,J;f	J,G;A	c,J;AK	G,c;W(F)(N*1),O;A(Y)(F*1),N;L	c,c;Z	bh;f	c,G;u$16,c;j	c,G;A	G,J;u$16,G;j	G,J;U	bi;bh:C(J)(G*1),J;C-1(J),J;AT	J;bi:X	H,T;C	288(K),G;A(G)(F*1),G;A	P,H;X	O,P;f	P,P;A	G,Y;AK	P,G;W	T,N;L	G,G;Z	bj;f	G,P;u$16,G;j	G,P;A	P,G;u$16,P;j	P,G;U	bk;bj:C(Y)(P*1),G;C-1(G),G;AT	G;bk:A	J,P;X	N,J;W	G,J;f	J,J;C	292(K),T;A(T)(F*1),T;A	T,Y;AK	J,T;L	T,T;Z	bl;f	T,J;u$16,T;j	T,J;A	J,T;u$16,J;j	J,T;U	bm;bl:C(Y)(J*1),T;C-1(T),T;AT	T;bm:X	T,H;f	H,H;C	296(K),J;A(J)(F*1),J;A	J,Y;AK	H,J;W	T,G;L	J,J;Z	bn;f	J,H;u$16,J;j	J,H;A	H,J;u$16,H;j	H,J;U	bo;bn:C(Y)(H*1),J;C-1(J),J;AT	J;bo:C	304(K),H;X	G,N;C	300(K),Y;C	308(K),c;A(c)(F*1),c;X	G,P;f	P,G;A	c,P;AK	G,c;W(F)(H*1),N;A(Y)(F*1),H;L	c,c;Z	bp;f	c,G;u$16,c;j	c,G;A	G,P;u$16,G;j	G,P;U	bq;bp:C(P)(G*1),P;C-1(P),P;AT	P;bq:X	O,T;C	312(K),G;A(G)(F*1),G;A	J,O;X	N,J;f	J,J;A	G,Y;AK	J,G;W	T,H;L	G,G;Z	br;f	G,J;u$16,G;j	G,J;A	J,G;u$16,J;j	J,G;U	bs;br:C(Y)(J*1),G;C-1(G),G;AT	G;bs:A	P,J;X	H,P;W	G,P;f	P,P;C	316(K),T;A(T)(F*1),T;A	T,Y;AK	P,T;L	T,T;Z	bt;f	T,P;u$16,T;j	T,P;A	P,T;u$16,P;j	P,T;U	bu;bt:C(Y)(P*1),T;C-1(T),T;AT	T;bu:X	T,O;f	O,O;C	320(K),P;A(P)(F*1),P;A	P,Y;AK	O,P;W	T,G;L	P,P;Z	bv;f	P,O;u$16,P;j	P,O;A	O,P;u$16,O;j	O,P;U	bw;bv:C(Y)(O*1),P;C-1(P),P;AT	P;bw:C	328(K),O;C	324(K),Y;C	332(K),c;A(c)(F*1),c;A	c,20a;X	G,J;f	J,J;AK	J,c;A(O)(F*1),O;A(Y)(F*1),Y;L	c,c;Z	bx;f	c,J;u$16,c;j	c,J;A	J,c;u$16,J;j	J,c;U	by;bx:A	K,c;A	20a,K;C(K)(J*1),K;C-1(K),K;AT	K;A	K,J;A	c,K;A	J,c;by:f	c,J;X	N,T;C(O)(T*1),N;z$16,N;AF	J,N;A	N,(F)(M*1);X	H,G;W	Y,G;f	G,G;z$16,P;AF	G,P;A	P,(F)(D*1);A	52a,G;A(G)(F*1),G;A	44a,H;A	H,H
A	l1+12(FP),N
A	12a,O;C(O)(N*1),J;C	4(J),J;A	J,J;A	8a,P;W	P,O
A	l3+20(FP),T
A	T,Y;j	P,T;A	G,c;Am$16,G;X	c,G;l$-16711936,G;u$8,G;Am$24,c;X	G,c;A	c,(F)(H*1);A(F)(M*1),G;A	G,H;Am$16,G;X	H,G;l$-16711936,G;u$8,G;Am$24,H;X	G,H;A	H,(F)(J*1);A	16a,G
B	m+0(FP),H
A	G,80(H);I	T,O;AC	a1;U	a0

TEXT ·Fn22947(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	8(K),H;Q(H)(F*1),H;L	H,H;V	a0;X	J,J;U	aa;a0:
B	D,m+0(FP)
C	4(K),N;A(N)(F*1),N;A	K,O;A(O)(F*1),O;C	4(N),J;A	O,(F)(J*1);I	H,$2;V	a7
A	K,l0+8(FP)
A	N,H;A(H)(F*1),H;C	44(H),O;A(O)(F*1),J;L	J,J;V	a4
A	G,l1+12(FP)
A	N,56a;A	O,68a;C	108(H),J;w(F)(J*1);C	17(H),J;A	J,64a;Q(J)(F*1),P;I	P,$2;V	a1;C	4(H),P;Q(P)(F*1),P;L	P,P;Z	a1;C	5(H),P;Q(P)(F*1),P;I	P,$1;Z	a5;a1:A	H,60a;C	20(H),N;Q(N)(F*1),G;A	H,K;A$1,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn22959(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;Q	AL,G;B	32(F),H;I	G,$10;Z	a2;I	G,$13;V	a3;a2:A	64a,G;n$6,(H)(G*1);A	68a,G;A	D,(H)(G*1);A	60a,G;W$220,G;L	D,D;A$15574,M;A$15573,N;t	N,M;A	M,(H)(G*1)
A	l1+12(FP),G
A	l0+8(FP),K
A	56a,N;A	D,J;B	H,F
B	m+0(FP),D
U	a4;a3:
A	l1+12(FP),G
A	l0+8(FP),K
A	56a,N;A	D,J;B	H,F
B	m+0(FP),D
a4:L	G,G;V	a6;L	J,J;V	aa;U	a6;a5:n$1,(F)(J*1);a6:C	20(N),G;n$1,(F)(G*1);C	20(K),G;AH(F)(G*1);C	64(N),G;A	G,68a;A(G)(F*1),K;B D,(g);A K,8a;R ·gcasmFwdFn22962(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),G;A	68a,F;A$0,(G)(F*1)
A	l0+8(FP),K
a7:B D,(g);A K,8a;R ·gcasmFwdFn22963(SB)
B	m+0(FP),G
I	40(G),$0;Z	a9;a8:X	D,D
A D,r0+16(FP)
d
a9:X	J,J;aa:A	J,D
A D,r0+16(FP)
d

TEXT ·Fn22972(SB),$56-12
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),H;C	492(K),M;A(M)(H*1),N;L	N,N;Z	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,44a;U	a1;a0:C	93(K),D;n$0,(H)(D*1);C	504(K),D;B$0,(H)(D*1)
d
a1:C	24(N),O;A(O)(H*1),O;A	O,(H)(M*1);C	356(K),O;A(O)(H*1),O;I	O,N;y	a3;C	348(K),O;A(O)(H*1),O;I	O,N;AG	a2;A	N,O;C	344(K),J;A(J)(H*1),P;A	P,(H)(O*1);A	N,(H)(J*1);U	a6;a2:C	352(K),O;A(O)(H*1),O;I	O,N;AG	a3;A	N,O;C	336(K),J;A(J)(H*1),P;A	P,(H)(O*1);A	N,(H)(J*1);U	a6;a3:C	528(K),O;A(O)(H*1),O;L	O,O;Z	a4;A	N,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn22852(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H
A	l0+8(FP),K
A	44a,M;U	a6;a4:B	·_consts+984(SB),O;A(O)(H*1),O;L	O,O;Z	a5;B	·_consts+1000(SB),O;s	O,H;E(H),H;B	64(D),O;k	O,H;y	ab;B	56(D),O;AD$4,H;B(H)(O*1),J;B	8(H)(O*1),F;B	Ty4(SB),H;k	J,H;V	aa;A	N,40a;B(F),G;A	N,K;q$-16;R	G;q$16
B	m+0(FP),G
I	40(G),$0;V	a7;B	32(G),H;B	·_consts+1008(SB),M;j	D,(H)(M*1);B	·_consts+1016(SB),M;AH(H)(M*1);B	G,D
A	l0+8(FP),K
A	44a,M;A	40a,N;a5:s	·_consts+992(SB),H;E(H),H;B	64(D),O;k	O,H;y	a9;B	56(D),O;AD$4,H;B(H)(O*1),J;B	8(H)(O*1),F;B	Ty2(SB),H;k	J,H;V	a8;B(F),G;A	N,K;q$-16;R	G;q$16
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H
A	l0+8(FP),K
A	44a,M;a6:A(H)(M*1),N;L	N,N;V	a1;U	a0;a7:
d
a8:B	J,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	J,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);AU	D,D

TEXT ·Fn230(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,48a;C-16(H),M;A	M,80(D);A	K,N;A(N)(F*1),N;C-8(N),O;A	O,O;A(O)(F*1),K;L	K,K;Z	a4;B	O,72a;A	G,N;A(N)(F*1),N;C-20(N),J;A	J,J;A(J)(F*1),J;I	J,$1;Z	a2;I	J,$2;V	a1;A	K,52a;C-16(N),G;W$-8,N;B(N)(F*1),N;C-8(H),J;B	N,(F)(J*1);A	G,G;B(G)(F*1),G;A	M,M;B	M,64a;B	G,(F)(M*1);C	60(K),G;A	G,60a;A(G)(F*1),N;L	N,N;Z	a0;A	J,56a;A	N,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F;A	56a,J;a0:A(F)(J*1),K;B D,(g);A K,8a;R ·gcasmFwdFn11471(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),F;A	60a,H;A	D,(F)(H*1);A	52a,H;C	216(H),M;A$2,(F)(M*1);C	192(H),M;A$1,(F)(M*1);C	64(H),M;A$0,(F)(M*1);B	64a,M;B(M)(F*1),M;C	56(H),N;A	M,(F)(N*1);A	48a,M;C-4(M),N;A(N)(F*1),N;W$68,H;A	N,(F)(H*1);B	G,D;B	72a,O;U	a3;a1:I	J,$3;V	a3;C-16(N),H;A	H,H;A(F)(H*1),G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn393(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F;B	72a,O;U	a3;a2:C-16(N),H;A	H,H;B(H)(F*1),G;B D,(g);A K,8a;B G,16a;R ·gcasmFwdFn392(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F;B	72a,O;a3:A(F)(O*1),K;C	176(K),H;B(H)(F*1),G;B D,(g);A K,8a;B G,16a;R ·gcasmFwdFn391(SB)
B	m+0(FP),F
I	40(F),$0;V	a6;U	a5;a4:C	16(N),G;A(G)(F*1),K;B D,(g);A K,8a;R ·gcasmFwdFn195(SB)
B	m+0(FP),G
I	40(G),$0;V	a6;B	G,F;a5:A	48a,D;A	D,80(F)
d
a6:
d

TEXT ·Fn23127(SB),$96-28
S
B m+0(FP),D
E l0+8(FP),K
B l1+16(FP),G
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;AP	a0;R Hp32(SB);U	ad;a0:B	32(D),H;C-32(N),M;A	M,80(D);C	40(K),O;A(O)(H*1),O;L	O,O;AN	a1;A	O,O;Ad(O)(G*1),J;Ad(O)(G*1),P;Ad-1(P),P;B	D,G;B	P,D;CQO;IDIVQ	O;SUBQ	F,J;Ad-1(J),O;U	a2;a1:B	G,O;B	D,G;a2:B	G,80a
A	K,l0+8(FP)
A	N,68a;A	M,64a;B	O,72a;C	12(K),J;A(J)(H*1),J;A	J,52a;U	a4;a3:B	H,G
A	l0+8(FP),K
A	68a,N;B	72a,O;A	52a,J;B	M,H;A	64a,M;a4:s	·_consts+1024(SB),H;E(H),H;B	64(G),P;k	P,H;y	ac;B	56(G),P;AD$4,H;B(P)(H*1),D;B	8(P)(H*1),F;B	Ty12(SB),H;k	D,H;V	ab;B(F),H;B	G,D;A	J,K;B	O,G;q$-24;R	H;q$24;B	80a,H;I	40(H),$0;V	aa;B	32(H),M;B	·_consts+944(SB),N;A(N)(M*1),N;L	D,D;AP	a5;I	N,$27;Z	a3;L	D,D;a5:V	a6;X	D,D;U	a9;a6:
A	l0+8(FP),F
C	20(F),O;A	N,(M)(O*1);W$32,F;B	·_consts+1032(SB),O;A(O)(M*1),J;A(F)(M*1),F;L	J,J;V	a7;A$28255024,(M)(O*1);A$28255024,J;a7:A	N,60a;A	F,56a;I	N,$76;y	a8;X	N,N;a8:B	·_consts+1040(SB),F;C(F)(N*2),F;A	F,F;f(M)(F*1),K;C	20(J),F;A(F)(M*1),G;W$26781896,K;B	H,D;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37851(SB);E 16a,D;B	80a,F;B	32(F),H;A	68a,M;C-16(M),N;A	N,N;A	D,(H)(N*1);C-20(M),N;C-24(M),O;W$-28,M;A	64a,J;A	J,P;A	56a,T;L	T,T;A$9844351,Y;t	T,Y;A	Y,(H)(N*1);A$8897231,(H)(O*1);A	60a,N;A	N,(H)(M*1);A$44176,(H)(P*1);B	F,D;A$1546,K;A$8633691,G;A	J,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn22847(SB);B	80a,F;I	40(F),$0;V	aa;B	F,H;A$1546,D;a9:A	68a,G;A	G,80(H)
A D,r0+24(FP)
d
aa:X	D,D
A D,r0+24(FP)
d
ab:B	H,K;B	Ty5(SB),G;R	Tsig(SB);ac:R	Tbnd(SB);ad:U	ad

TEXT ·Fn23226(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),F;A	K,N;A(N)(F*1),G;A	G,60a;C	24(G),N;A(N)(F*1),O;L	O,O;AN	a0;A	N,68a;C	96(G),J;A	J,64a;A(J)(F*1),P;X	H,H;X	M,M;U	a3;a0:C	8(K),O;A(O)(F*1),O;C	104(G),J;A	O,(F)(J*1);C	52(K),O;A(O)(F*1),O;C	108(G),J;A	O,(F)(J*1);C	12(K),O;A(O)(F*1),O;C	88(G),J;A	O,(F)(J*1);C	56(K),O;A(O)(F*1),O;C	20(G),J;A	O,(F)(J*1);C	16(K),O;A(O)(F*1),O;C	96(G),J;A	O,(F)(J*1);C	44(K),O;A(O)(F*1),O;A	O,(F)(N*1);A	G,N;A(N)(F*1),N;C	32(K),O;B(O)(F*1),O;C	40(N),J;B	O,(F)(J*1);C	72(K),O;B(O)(F*1),O;C	40(G),J;B	O,(F)(J*1);C	80(K),O;B(O)(F*1),O;C	104(N),J;B	O,(F)(J*1);W$228,G;A	N,K;A$-1,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn23228(SB)
B	m+0(FP),F
I	40(F),$0;V	a1;B	32(F),G
A	l0+8(FP),F
C	40(F),K;A(K)(G*1),H;A	60a,M;W$228,M;A	H,(G)(M*1);A$0,(G)(K*1);W$48,F;A(F)(G*1),D
A D,r0+16(FP)
d
a1:X	D,D
A D,r0+16(FP)
d
a2:W$4,H;A	T,M;a3:C(H)(P*1),T;A	T,T;A(T)(F*1),T;L	T,T;Z	a4;A	H,56a;A	M,52a;A	G,K;A	T,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn23227(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),F;A	64a,N;A(N)(F*1),P;A	56a,J;C(P)(J*1),T;A	T,T;A$0,(F)(T*1);A	68a,T;A(T)(F*1),O;A	60a,G
A	l0+8(FP),K
A	J,H;A	52a,M;A	T,N;A	64a,J;a4:C	1(M),T;I	O,T;AI	a2;U	a0

TEXT ·Fn23279(SB),$0-24
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),G;A	K,F;Q(F)(G*1),F;L	F,F;V	a2;C	116(K),F;A(F)(G*1),F;C	8(F),H;Q(H)(G*1),H;L	H,H;Z	a1;W$24,F;C	68(K),H;s	G,H;AB(H),H;f(F)(G*1),F;L	H,H;AN	a3;I	H,$4;AE	a0;C	132(K),M;X	D,D;U	a8;a0:X	D,D;U	a4;a1:B$-1,D
B D,r0+16(FP)
d
a2:X	D,D
B D,r0+16(FP)
d
a3:B	F,D
B D,r0+16(FP)
d
a4:C(K)(D*4),K;C	120(K),K;l$3,H;U	a6;a5:AH	H;W$4,K;a6:A	K,M;A(M)(G*1),M;W$24,M;f(M)(G*1),M;INCQ	M;Ak	M,F;I	H,$1;V	a5;U	a3;a7:W$16,M;A	O,H;A	F,D;B	N,F;a8:A	M,N;A(N)(G*1),N;W$24,N;f(N)(G*1),N;C-4(M),O;A	O,O;A(O)(G*1),O;W$24,O;f(O)(G*1),O;C-8(M),J;A	J,J;A(J)(G*1),J;W$24,J;f(J)(G*1),J;C-12(M),P;A	P,P;A(P)(G*1),P;W$24,P;f(P)(G*1),P;INCQ	N;INCQ	O;INCQ	J;INCQ	P;Ak	P,F;Ak	J,F;Ak	O,F;Ak	F,N;C	4(D),F;A	H,O;l$124,H;I	H,F;V	a7;L$3,O;Z	a9;A	O,H;A	F,D;B	N,F;U	a4;a9:B	N,F;U	a3

TEXT ·Fn23371(SB),$48-20
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),G;A	96(D),F;A	G,H;j	F,G;I	G,$65536;AP	a0;R Hp32(SB);U	ae;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
C-32(H),G;A	G,80(D);B D,(g);A K,8a;R ·gcasmFwdFn23372(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H
A	l0+8(FP),G
C	36(G),M;A(M)(H*1),K;L	K,K;Z	a3;C	356(K),M;A(M)(H*1),M;I	M,G;y	a2;C	348(K),M;A(M)(H*1),M;I	M,G;AG	a1;C	344(K),F;A(F)(H*1),K;A	G,M;A	K,(H)(M*1);A	G,(H)(F*1);U	a9;a1:C	352(K),M;A(M)(H*1),M;I	M,G;y	a8;a2:C	528(K),M;A(M)(H*1),M;L	M,M;V	a5;a3:B	·_consts+984(SB),M;A(M)(H*1),M;L	M,M;Z	a4;B	·_consts+1000(SB),M;s	M,H;E(H),H;B	64(D),M;k	M,H;y	ad;B	56(D),M;AD$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty4(SB),K;k	N,K;V	ac;B(F),H;A	G,K;q$-16;R	H;q$16
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),H;B	·_consts+1008(SB),M;j	D,(H)(M*1);B	·_consts+1016(SB),M;AH(H)(M*1);B	G,D
A	l0+8(FP),G
a4:s	·_consts+992(SB),H;E(H),H;B	64(D),M;k	M,H;y	ab;B	56(D),M;AD$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),K;k	N,K;V	aa;B(F),H;A	G,K;q$-16;R	H;q$16
B	m+0(FP),G
I	40(G),$0;V	a6;B	G,D;U	a9;a5:B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn22852(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:B	F,D;U	a9;a8:C	336(K),F;A(F)(H*1),K;A	G,M;A	K,(H)(M*1);A	G,(H)(F*1);a9:W$32,80(D);X	D,D
A D,r0+16(FP)
d
aa:B	N,D;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:B	N,D;B	Ty5(SB),G;R	Tsig(SB);ad:R	Tbnd(SB);ae:U	ae

TEXT ·Fn23387(SB),$88-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
C	12(K),F;s	32(D),F;A(F),F;A	F,76a;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn23375(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a0;B	32(F),O
A	l0+8(FP),K
C	35(K),J;Q(J)(O*1),J;L	J,J;V	a1;L	D,D;AN	a1;C-1(D),P;A	76a,T;U	a6;a0:X	D,D
A D,r0+16(FP)
d
a1:
A	l1+12(FP),P
L	P,P;Z	a3;L	J,J;Z	a2;B	F,D;A	P,K;B D,(g);A K,8a;R ·gcasmFwdFn22993(SB)
B	m+0(FP),D
I	40(D),$0;V	a0;B	D,F
A	l0+8(FP),K
U	a3;a2:C	20(P),J;A$1,(O)(J*1);A	P,J;A(O)(J*1),K;B	F,D;A$9243949,G;B$-1,M;A$1,H;A$-1,N;B D,(g);A K,8a;A G,12a;B M,16a;A H,24a;A N,28a;R ·gcasmFwdFn22917(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;V	a0;B	D,F
A	l0+8(FP),K
a3:B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn23377(SB)
B	m+0(FP),G
I	40(G),$0;V	a0;A$1,D;a4:
A D,r0+16(FP)
d
a5:w	P;a6:C(P)(T*1),Y;C	1(Y),Y;A	Y,Y;Q(Y)(O*1),Y;B	·_consts+1048(SB),c;W	Y,c;Q(c)(O*1),c;C(P)(T*1),D;L	c,c;V	a5;L	Y,Y;Z	a7;X	G,G;U	a9;a7:X	D,D
A D,r0+16(FP)
d
a8:L	c,c;AO	R15B;Q	R15B,c;C(c)(Y*1),G;a9:C(G)(D*1),Y;C	1(Y),Y;A	Y,Y;Q(Y)(O*1),Y;C-9(Y),c;I	c,$22;AI	aa;I	c,$4;y	ab;I	c,$5;Ac	ae;U	aq;aa:I	Y,$32;V	ac;ab:w	G;U	a9;ac:C-33(Y),c;I	c,$13;y	aq;I	Y,$47;V	ae;C(G)(D*1),Y;C	2(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$42;V	ad;C(G)(D*1),Y;C	3(Y),Y;A	Y,Y;Q(O)(Y*1),Y;L	Y,Y;Z	aq;C	4(G),Y;U	at;ad:I	Y,$47;V	aq;C	2(G),Y;U	an;ae:C-194(Y),c;I	c,$31;AI	ag;I	Y,$194;V	af;C(G)(D*1),Y;C	2(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$160;V	aq;W$2,G;U	a9;af:I	Y,$225;V	aq;C(G)(D*1),Y;C	2(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$154;V	aq;C(G)(D*1),Y;C	3(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$128;V	aq;W$3,G;U	a9;ag:I	Y,$226;V	ak;C(G)(D*1),Y;C	2(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$128;V	aj;C(G)(D*1),Y;C	3(Y),Y;A	Y,Y;Q(O)(Y*1),Y;AB	R13B,c;L	c,c;AP	aq;I	Y,$139;AE	ah;W$-168,Y;I	Y,$7;AG	aq;E	Y,Y;A	G,H;B	Y,G;A$1,c;z	G,c;L$131,c;V	ai;U	ap;ah:A	G,H;ai:C	3(H),G;U	a9;aj:I	Y,$129;V	aq;C(G)(D*1),Y;C	3(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$159;V	aq;W$3,G;U	a9;ak:I	Y,$227;V	al;C(G)(D*1),Y;C	2(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$128;V	aq;C(G)(D*1),Y;C	3(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$128;V	aq;W$3,G;U	a9;al:I	Y,$239;V	aq;C(G)(D*1),Y;C	2(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$187;V	aq;C(G)(D*1),Y;C	3(Y),Y;A	Y,Y;Q(O)(Y*1),Y;I	Y,$191;V	aq;W$3,G;U	a9;am:w	Y;an:C(Y)(D*1),c;C	1(c),c;A	c,c;Q(c)(O*1),c;I	c,$226;Z	ao;I	c,$13;AG	am;E	c,G;A$1,H;z	G,H;L$9217,H;Z	am;U	a8;ao:C(Y)(D*1),c;C	2(c),c;A	c,c;Q(c)(O*1),c;I	c,$128;V	am;C(Y)(D*1),c;C	3(c),c;A	c,c;Q(c)(O*1),c;A	c,G;l$254,c;I	c,$168;V	am;W$2,Y;A	G,c;U	a8;ap:A	H,G;aq:C(G)(P*1),Y;C(Y)(T*1),T;C	1(T),T;A	T,T;Q(T)(O*1),T;C(G)(P*1),P;C	1(P),P;L	T,T;Z	ar
A	l1+12(FP),J
L	J,J;Z	a3;C	20(J),P;A$1,(O)(P*1);A	J,J;A(O)(J*1),K;B	F,D;A$9243949,G;B$-1,M;A$1,H;A$-1,N;B D,(g);A K,8a;A G,12a;B M,16a;A H,24a;A N,28a;R ·gcasmFwdFn22917(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;V	a0;B	D,F
A	l0+8(FP),K
U	a3;ar:C	37(K),T;n$1,(O)(T*1);L	P,P;AN	a1;X	D,D;U	a4;as:w	Y;at:C(Y)(D*1),c;A	c,c;Q(c)(O*1),c;I	c,$47;Z	au;L	c,c;V	as;U	aq;au:C(Y)(D*1),c;C-1(c),c;A	c,c;Q(c)(O*1),c;I	c,$42;V	as;A	Y,G;U	a9

TEXT ·Fn2343(SB),$64-24
S
B m+0(FP),D
E l0+8(FP),K
B l1+16(FP),G
AV	AL,(D);Aj$524,G;Z	a3
B	D,m+0(FP)
A	K,l0+8(FP)
B	G,l1+16(FP)
B	32(D),G;A	K,F;B	F,48a;A(F)(G*1),F;A	F,40a;W$16,F;A(F)(G*1),K;W$28,K;l$-8,K;B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a1;B	32(G),F;A	D,H;B$94489280513,M;B	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);B	48a,H;A(H)(F*1),M;W$16,M;A(M)(F*1),M;L	M,M;Z	a0
B	l1+16(FP),N
A	40a,O;X	K,K;X	J,J;U	a5;a0:X	K,K;U	a2;a1:
d
a2:A	D,44a;C	16(D),H;A	K,(F)(H*1);C(K)(D*1),H;C	20(H),H;A	H,H;n$0,(F)(H*1);B	G,D
A	l0+8(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;V	a1;B	32(G),D
A	l0+8(FP),G
W$8,G;A$262,(D)(G*1);B	48a,G;A	44a,F;A	F,(D)(G*1);a3:
d
a4:A	P,K;a5:C(K)(O*1),P;C	20(P),P;A	P,P;Q(F)(P*1),P;I	P,$126;At	R12B;Q	R12B,T;AA$3,N;SETCS	R13B;Q	R13B,Y;L	Y,T;V	a6;AA$2,N;SETCC	R12B;Q	R12B,T;I	P,$31;At	R13B;Q	R13B,Y;AF	Y,T;L	T,T;Z	a6;AA$9,N;SETCC	R12B;Q	R12B,T;I	P,$96;AO	R13B;Q	R13B,Y;AF	Y,T;L	T,T;Z	a6;C(J)(D*1),T;C	20(T),T;A	T,T;n	R11B,(F)(T*1);w	J;a6:C	1(K),P;I	M,P;AG	a4;A	J,K;U	a2

TEXT ·Fn235(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,56a;C-64(H),N;A	N,80(D);C	28(K),O;A(O)(F*1),O;C	24(K),J;Q(F)(J*1),J;B	·_consts+8(SB),P;A(P)(F*1),P;C-60(H),T;A	P,(F)(T*1);C-48(H),P;A	P,P;C-32(H),T;A	T,(F)(P*1);A	N,P;C-4(H),T;A	T,(F)(P*1);C-56(H),P;C-16(H),T;A	T,(F)(P*1);C-52(H),P;C-24(H),T;A	T,(F)(P*1);C	16(K),F;I	J,$8;A$0,G;AZ	F,G;A	O,K;A$8794554,M;A	N,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;I	D,$-1;Z	a4;B	32(F),H;A	56a,M;C-4(M),N;A	N,60a;A(N)(H*1),O;A(O)(H*1),O;C-8(O),J;A	J,J;A(J)(H*1),K;L	K,K;V	a0;C	16(O),G;A(G)(H*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn195(SB)
B	m+0(FP),G
I	40(G),$0;V	a1;B	32(G),D;U	a3;a0:C-32(M),N;B(N)(H*1),N;C	16(K),O;B	N,(H)(O*1);C-24(M),N;B(N)(H*1),N;C	8(K),O;B	N,(H)(O*1);W$-16,M;B(M)(H*1),M;A	K,N;B	M,(H)(N*1);B	F,D;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn387(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:
d
a2:B	32(F),D;B	F,G;a3:A	60a,F;A(D)(F*1),F;A(D)(F*1),F;A	F,K;w(D)(K*1)
A	l1+12(FP),K
C	8(K),H;A$776,(D)(H*1);A	K,K;A	F,(D)(K*1);U	a5;a4:B	F,G;a5:A	56a,D;A	D,80(G)
d

TEXT ·Fn23686(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),J;A	80(D),P;C-48(P),T;A	T,80(D);A	K,Y;A(Y)(J*1),Y;C	181(Y),c;Q(J)(c*1),c;L	c,c;Z	a0;X	K,K;U	a8;a0:A	T,68a;C	368(Y),c;C	16(Y),F;A	H,N;z$4,H;W(J)(F*1),H;A	H,F;C	260(K),H;C	364(Y),O;s	J,O;E(O),O;B	64(D),T;A(c)(J*1),c;A(F)(J*1),F;A(H)(J*1),J;k	T,O;y	aa;B	56(D),T;AD$4,O;B(T)(O*1),H;B	8(T)(O*1),T;A	Y,O;B	Ty6(SB),Y;k	H,Y;V	a9
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,76a;A	P,56a;A	O,72a;A	F,60a;B(T),P;A	c,K;A	M,H;A	F,N;A	J,O;B	T,F;A	G,M;A$20,G;q$-24;R	P;q$24
B	m+0(FP),J
I	40(J),$0;V	a5;I	D,$1;Z	a2;L$-3,D;V	a1;A	56a,P;A	D,K;B	J,D;U	a8;a1:A	D,64a;B	J,D
A	l0+8(FP),K
A$8720278,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn22913(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),G;A$1,D;A	64a,K;U	a7;a2:B	32(J),F;A	56a,G;C-12(G),H
A	l2+16(FP),M
A	M,(F)(H*1);C-16(G),H
A	l1+12(FP),M
A	M,(F)(H*1);W$-16,G;B	J,D;A$8610122,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn22877(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),H;A	76a,N;L	N,N;V	a3;A	72a,N;W$20,N;A(H)(N*1),N;I	N,$3;Ac	a4;a3:A	56a,G;C-28(G),M;A	D,(H)(M*1);C-32(G),M;A	60a,N;A	N,(H)(M*1);W$-32,G;B	F,D;A$8391964,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn22877(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	32(F),H;a4:A	68a,M;A	M,N;A	D,(H)(N*1);B	F,D
A	l0+8(FP),K
A$9035594,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn22913(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:X	D,D
A D,r0+24(FP)
d
a6:B	32(F),G;A$23,D;A$1,K;a7:
A	l0+8(FP),H
W$12,H;A	D,(G)(H*1);B	F,D;A	56a,P;a8:A	P,80(D);A	K,D
A D,r0+24(FP)
d
a9:B	H,D;B	Y,K;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);AU	D,D

TEXT ·Fn23763(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	K,H;A(F)(H*1),H;L	H,H;Z	a0;C	16(G),M;Q(M)(F*1),M;U	a2;a0:A	K,D
A D,r0+16(FP)
d
a1:A	H,D;A	K,H;A	D,K;a2:C	16(H),N;Q(N)(F*1),N;I	N,M;V	a5;C	17(H),N;Q(N)(F*1),N;C	17(G),O;Q(O)(F*1),O;I	O,N;V	a5;C	41(H),N;Q(N)(F*1),N;AA$6,N;AC	a3;C	46(G),N;f(F)(N*1),N;L	N,N;V	a3;C	40(G),N;A(N)(F*1),N;l$513,N;I	N,$513;V	a3;A	G,N;B(F)(N*1),N;A	H,O;B(F)(O*1),O;ANDQ	N,O;k	N,O;Z	a0;a3:A	G,N;B(F)(N*1),N;A	H,O;B(F)(O*1),O;B	O,J;ANDQ	N,O;k	J,O;V	a4;C	18(H),J;s	F,J;AJ(J),J;C	18(G),P;s	F,P;AJ(P),P;I	P,J;Ac	a4;C	20(H),J;s	F,J;AJ(J),J;C	20(G),P;s	F,P;AJ(P),P;I	P,J;Ac	a4;C	22(H),J;s	F,J;AJ(J),J;C	22(G),P;s	F,P;AJ(P),P;I	P,J;AP	a6;a4:k	N,O;V	a5;C	20(H),N;s	F,N;AJ(N),N;C	20(G),O;s	F,O;AJ(O),O;I	O,N;AI	a5;C	22(H),N;s	F,N;AJ(N),N;C	22(G),O;s	F,O;AJ(O),O;I	O,N;AN	a0;a5:C	56(H),K;A(K)(F*1),K;W$56,H;L	K,K;V	a1;A	H,K;U	a0;a6:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn23974(SB),$88-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	M,O;A(O)(F*1),J;C	16(J),P;f(F)(P*1),P;A	P,T;B$281474976776193,Y;BTQ	T,Y;AC	a4
A	K,l0+8(FP)
AA$1,P;AC	a0;C	18(J),T;Q(T)(F*1),T;I	T,$1;Z	a2;a0:AA$4,P;AC	a1;C	12(J),T;A(F)(T*1),T;AA$10,P;AC	a3;A	J,J;A(J)(F*1),J;W	J,T;U	a3;a1:AA$0,P;AE	a4;B	O,72a;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn22983(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),O
A	l0+8(FP),K
A	D,T;B	O,F
B	m+0(FP),D
B	72a,O;U	a3;a2:W$12,J;A(F)(J*1),J;A	J,T;a3:I	T,$1;AI	a5;a4:C	20(K),O;A$1,(F)(O*1);A	K,O;A(F)(O*1),K;A$9555586,G;B$-1,M;A$1,H;A$-1,N;B D,(g);A K,8a;A G,12a;B M,16a;A H,24a;A N,28a;R ·gcasmFwdFn22917(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a8
d
a5:A(F)(O*1),K;B D,(g);A K,8a;R ·gcasmFwdFn22979(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;L	D,D;Z	a7;B	32(G),F;C	1(D),H;Q(H)(F*1),H;A	D,M;Q(M)(F*1),M;AD$8,M
A	l0+8(FP),N
A	N,N;A(N)(F*1),K;C	17(K),N;Q(N)(F*1),N;ORQ	M,H;L$144,N;Z	a6;B	G,D;B	H,G;B D,(g);A K,8a;B G,16a;R ·gcasmFwdFn22916(SB)
B	m+0(FP),F
I	40(F),$0;V	a8
d
a6:C	16(K),D;AS$4,(F)(D*1);A	K,D;B	H,(F)(D*1)
d
a7:B	G,D
A	l0+8(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn22993(SB)
B	m+0(FP),G
I	40(G),$0;Z	a9;a8:
d
a9:
d

TEXT ·Fn24020(SB),$88-20
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),F;A	80(D),H;A	H,56a;C-48(H),N;A	N,64a;A	N,80(D);C	8(K),N;A$0,(F)(N*1);A	K,N;A(N)(F*1),N;A	N,60a;A	N,O;B	O,72a;A(O)(F*1),K;C	8(N),O;A	O,68a;A(O)(F*1),O;W$12,N;A(N)(F*1),N;C-4(H),J;A	N,(F)(J*1);C-8(H),J;A	O,(F)(J*1);C-12(H),J;A	N,(F)(J*1);C-16(H),N;A	O,(F)(N*1);W$-16,H;X	G,G;A$9359909,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn23985(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;V	a4;B	32(F),N;A	60a,O;C	56(O),J;A(J)(N*1),J;L	J,J;Z	a0;B	72a,O;A(O)(N*1),K;A	68a,O;B(O)(N*1),O;A	56a,H;C-32(H),J;B	O,(N)(J*1);W$-32,H;B	F,D;X	G,G;A$9360292,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn23985(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;V	a4;B	32(F),N;A	60a,O;a0:W$36,O;A(O)(N*1),O;I	O,$3;V	a1;B	72a,O;A(N)(O*1),K;A	68a,O;B(N)(O*1),O;A	64a,H;A	H,J;B	O,(N)(J*1);B	F,D;X	G,G;A$9359997,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn23985(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;L	D,D;V	a4;B	32(F),N;a1:
A	l0+8(FP),G
W$4,G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn24054(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;L	D,D;Z	a2;B	G,F;U	a4;a2:B	G,D
A	l0+8(FP),K
A$8742621,G;X	M,M;A$4,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn24034(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:X	D,D
A D,r0+16(FP)
d
a4:A	56a,G;A	G,80(F)
A D,r0+16(FP)
d

TEXT ·Fn24057(SB),$96-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B l2+16(FP),M
B	32(D),F;C	4(G),H;A(H)(F*1),N;C	9(N),O;C	8(G),J;A(J)(F*1),P;I	P,O;AE	a0;A	G,G;A(F)(G*1),G;U	a4;a0:L	P,P;A$64,N;t	P,N;E	N,N;U	a2;a1:s	N,N;a2:A	O,P;k	N,P;AE	a1
B	D,m+0(FP)
A	K,l0+8(FP)
B	M,l2+16(FP)
A	H,68a;A	J,64a;B	N,72a;A	G,G;B	G,80a;A(F)(G*1),G;A	G,60a;B D,(g);R ·gcasmFwdFn22857(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	aa;L	D,D;Z	a3;B	32(G),D;U	a9;a3:B	G,D;A	60a,K;B	72a,G;B D,(g);A K,8a;B G,16a;R ·gcasmFwdFn22861(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;B	32(F),G;L	D,D;Z	a8;B	80a,K;A	D,(G)(K*1);A	64a,K;B	72a,H;A	H,(G)(K*1);A	68a,K;A(K)(G*1),N;A	K,H
B	l2+16(FP),M
A	D,O;B	F,D;B	G,F;A	O,G;a4:C(G)(N*1),K;k	M,$127;y	a7;k	M,$16383;y	a6;B$72057594037927935,O;k	M,O;AG	a5;A	80(D),D;C-13(D),G;X	N,N;A$1,O;U	ad;a5:C(G)(N*1),D;C	8(D),D;A	D,D;n	DIB,(F)(D*1);B	M,D;u$8,M;AF$128,M;C(G)(N*1),O;C	7(O),O;A	O,O;n	DIB,(F)(O*1);B	D,M;u$15,D;AF$128,D;C(G)(N*1),O;C	6(O),O;A	O,O;n	AL,(F)(O*1);B	M,D;u$22,M;AF$128,M;C(G)(N*1),O;C	5(O),O;A	O,O;n	DIB,(F)(O*1);B	D,M;Ar$29,D;AF$128,D;C(G)(N*1),O;C	4(O),O;A	O,O;n	AL,(F)(O*1);B	M,D;Ar$36,M;AF$128,M;C(G)(N*1),O;C	3(O),O;A	O,O;n	DIB,(F)(O*1);B	D,M;Ar$43,D;AF$128,D;C(G)(N*1),O;C	2(O),O;A	O,O;n	AL,(F)(O*1);B	M,D;Ar$50,M;AF$128,M;C(N)(G*1),G;C	1(G),G;A	G,G;n	DIB,(F)(G*1);Ar$57,D;AF$128,D;A	K,G;n	AL,(F)(G*1);A$9,D;U	ab;a6:B	M,D;l$127,M;C(N)(G*1),G;C	1(G),G;A	G,G;n	DIB,(F)(G*1);u$7,D;AF$128,D;A	K,G;n	AL,(F)(G*1);A$2,D;U	ab;a7:A	K,D;n	DIB,(F)(D*1);A$1,D;U	ab;a8:B	G,D;a9:
A	l0+8(FP),G
A	G,G;A$7,(D)(G*1)
d
aa:
d
ab:W	D,(F)(H*1)
d
ac:w	O;w	G;A	M,N;B	J,M;ad:B	M,J;AF$128,M;C(N)(D*1),P;C-10(P),P;A	P,P;n	DIB,(F)(P*1);C	1(N),M;Ar$7,J;Aj	J,J;V	ac;C-10(D),J;Q(F)(J*1),P;l$127,P;n	R11B,(F)(J*1);A	O,J;l$3,O;I	J,$4;AE	ae;X	P,P;U	ak;ae:X	G,G;af:W	K,G;C(N)(D*1),D;C-10(D),D;U	ah;ag:AH	O;w	G;AH	D;ah:A	D,K;Q(F)(K*1),K;A	G,N;n	BL,(F)(N*1);I	O,$1;V	ag;ai:A	M,D;U	ab;aj:W$-4,G;A	T,J;ak:C(K)(P*1),T;C	3(G),Y;A	Y,Y;Q(F)(Y*1),Y;A	T,T;n	R13B,(F)(T*1);C	2(G),T;A	T,T;Q(F)(T*1),T;C(P)(K*1),Y;C	1(Y),Y;A	Y,Y;n	R12B,(F)(Y*1);C	1(G),T;A	T,T;Q(F)(T*1),T;C(K)(P*1),Y;C	2(Y),Y;A	Y,Y;n	R12B,(F)(Y*1);A	G,T;Q(F)(T*1),T;C(K)(P*1),Y;C	3(Y),Y;A	Y,Y;n	R12B,(F)(Y*1);W$4,P;A	J,T;l$-4,J;I	J,P;V	aj;L	O,O;Z	ai;A	P,G;Ag	P;C(N)(P*1),N;C	1(N),N;U	af

TEXT ·Fn24637(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),N;A	80(D),O;C-16(O),J;A	J,80(D);C-4(O),J;A$0,(N)(J*1);B	·_consts+1056(SB),P;s	P,N;E(N),N;B	64(D),P;k	P,N;y	a6;B	56(D),P;AD$4,N;B(P)(N*1),T;B	8(P)(N*1),F;B	Ty8(SB),N;k	T,N;V	a5
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	O,56a;A	J,68a;B(F),H;A$1,K;A$148,G;q$-32;R	H;q$32
B	m+0(FP),H
I	40(H),$0;V	a2;L	D,D;V	a0;B	H,D;X	K,K;B D,(g);A K,8a;R ·gcasmFwdFn24606(SB)
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),F;X	K,K;A$27,D;U	a4;a0:A	D,64a;B	32(H),F;C	72(D),N;A	N,O;B$0,(F)(O*1);C	80(D),O;A$0,(F)(O*1);C	84(D),O;A$640,(F)(O*1);C	8(D),O;C	16(D),J;C	28(D),P;C	36(D),T;C	24(D),Y;A	O,O;C	32(D),c;C	20(D),G;C	40(D),K;C	76(D),M;A$16384,(F)(M*1);B$0,(F)(J*1);A$640,(F)(P*1);A$0,(F)(T*1);A$0,(F)(Y*1);B$0,(F)(O*1);A$16384,(F)(c*1);A	N,(F)(G*1);A(M)(F*1),O;C	48(D),J;B$0,(F)(J*1);C	60(D),J;A$1,(F)(J*1);C	68(D),J;A$0,(F)(J*1);C	56(D),J;A$0,(F)(J*1);A	K,J;B$0,(F)(J*1);C	64(D),J;A	O,(F)(J*1);C	52(D),O;A	N,(F)(O*1);C	88(D),N;C	100(D),O;A$102400,(F)(O*1);C	96(D),O;A$0,(F)(O*1);A	N,N;B$0,(F)(N*1);C	104(D),N;C	116(D),O;A$0,(F)(O*1);C	108(D),O;A$16240,(F)(O*1);A	N,N;A$0,(F)(N*1);C	112(D),N;A$63,(F)(N*1);C	136(D),N;A$2147483647,(F)(N*1);C	144(D),N;Q(F)(N*1),O;l$252,O;A	56a,K;W$-4,K
A	l3+20(FP),J
L	J,J;A$1,J;A$3,P;t	P,J;AF	J,O;n	R9B,(F)(N*1);A$27921348,G;A	D,M;B	H,D;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn24308(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;L	D,D;Z	a1;A	D,60a;B	F,D;A	64a,K;B D,(g);A K,8a;R ·gcasmFwdFn24606(SB)
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),F;X	K,K;A	60a,D;U	a4;a1:B	32(F),N;A	68a,O;A(O)(N*1),H;B	F,D
A	l1+12(FP),K
A	l2+16(FP),G
X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn24309(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:X	D,D
A D,r0+24(FP)
d
a3:B	32(F),G;A	68a,K;A(K)(G*1),K;X	D,D;B	G,H;B	F,G;B	H,F;a4:
A	l0+8(FP),H
A	H,H;A	K,(F)(H*1);A	56a,F;A	F,80(G)
A D,r0+24(FP)
d
a5:B	T,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);AU	D,D

TEXT ·Fn24717(SB),$112-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B l2+16(FP),M
A	80(D),H;C-4128(H),F;B	32(D),O;A	F,80(D);Aj	M,M;AI	a0;X	G,G;U	a9;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B	M,l2+16(FP)
A	H,80a;A	F,92a;C	8(G),J;A(J)(O*1),J;A	J,88a;X	G,G;U	a2;a1:B	F,D;A	92a,F
A	l0+8(FP),K
A	80a,H;B	J,M;A	88a,J;B	P,G;a2:B	M,P;SUBQ	G,M;k	M,$4096;AN	a3;A$4096,M;a3:B	G,96a;A	M,84a;C	16(J),T;A(O)(T*1),T;A	T,76a;U	a5;a4:B	F,D;A	80a,H;A	84a,M;A	76a,T;a5:B	·_consts+1072(SB),F;C(F)(H*1),F;C-4128(F),F;A	F,F;n$0,(O)(F*1);C-4112(H),G;AH	H;A	T,K;X	N,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn24703(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	aa;B	32(F),O;I	D,$-2;Z	a4;C-1(D),J;A	D,P;B	96a,T;s	T,P;A	84a,T;I	T,J;y	a8
B	l2+16(FP),J
k	J,P;AI	a1;A	88a,H;W$24,H;B(O)(H*1),N;Aj	N,N;AI	a6;B	F,D;A	80a,H;X	G,G;U	a9;a6:SUBQ	J,N;B	N,(O)(H*1);Aj	N,N;AN	a7;B	F,D;A	80a,H;X	G,G;U	a9;a7:B	F,D
A	l0+8(FP),K
A$9075466,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn24486(SB)
B	m+0(FP),F
I	40(F),$0;V	aa;B	F,D;A	80a,H;A$18,G;U	a9;a8:A	92a,M;A	M,H;B	P,(O)(H*1);B	F,D
A	l0+8(FP),K
A$8454731,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn24486(SB)
B	m+0(FP),F
I	40(F),$0;V	aa;B	F,D;A	80a,H;A$26,G;a9:A	H,80(D);A	G,D
A D,r0+24(FP)
d
aa:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn24793(SB),$88-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),O;A	80(D),J;A	J,60a;C-64(J),P;A	P,80(D);A	N,P;A(P)(O*1),T;L	T,T;Z	a1;A$0,(O)(P*1);C	12(T),P;A(P)(O*1),Y;L	Y,Y;Z	a0;C-1(Y),c;A	c,(O)(P*1);I	Y,$1;V	a1;a0:B	·_consts+1064(SB),P;s	P,O;E(O),O;B	64(D),P;k	P,O;y	ad;B	56(D),P;AD$4,O;B(O)(P*1),Y;B	8(O)(P*1),F;B	Ty2(SB),O;k	Y,O;V	ac
A	G,l1+12(FP)
A	M,l2+16(FP)
B(F),G;A	T,K;q$-32;R	G;q$32
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),O
A	l1+12(FP),G
A	l2+16(FP),M
A	60a,J;a1:C-16(J),F;A	F,76a;C-24(J),H;A	H,72a;C-32(J),N;C-40(J),P;C-48(J),T;C-52(J),Y;W$-8,J;A	J,68a;B$0,(O)(J*1);B$0,(O)(F*1);B$0,(O)(H*1);B$0,(O)(N*1);B$0,(O)(P*1);A	M,(O)(T*1);A	G,(O)(Y*1);A	M,K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	68a,H
A	l3+20(FP),M
AS	M,(F)(H*1);A	60a,H;C-44(H),M;A	D,(F)(M*1);C-52(H),F;A	F,64a;B	G,D
A	l0+8(FP),K
A	F,G;A$1,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn24794(SB);E 24a,D
B	m+0(FP),G
I	40(G),$0;V	a4;L	D,D;Z	a2;B	32(G),H;U	a3;a2:B	G,D;A	64a,K
A	l4+24(FP),G
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn24795(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;B	F,G;a3:B	·_consts+1064(SB),M;s	H,M;E(M),M;B	64(G),N;A	72a,O;A(H)(O*1),K;k	N,M;y	ab;B	56(G),H;AD$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;k	N,H;V	aa;A	D,56a;B(F),H;B	G,D;q$-32;R	H;q$32
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	60a,M;C-20(M),N;B	·_consts+1064(SB),O;s	H,O;E(O),O;B	64(D),J;A(N)(H*1),K;k	J,O;y	a9;B	56(D),H;AD$4,O;B(O)(H*1),N;B	8(O)(H*1),F;B	Ty2(SB),H;k	N,H;V	a8;B(F),G;q$-32;R	G;q$32
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;B	·_consts+1064(SB),M;s	H,M;E(M),M;B	64(D),N;A	76a,O;A(O)(H*1),K;k	N,M;y	a7;B	56(D),H;AD$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;k	N,H;V	a6;B(F),G;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:X	D,D
A D,r0+32(FP)
d
a5:A	60a,F;A	F,80(G);A	56a,D
A D,r0+32(FP)
d
a6:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:B	Y,D;B	O,K;B	Ty5(SB),G;R	Tsig(SB);ad:R	Tbnd(SB);AU	D,D

TEXT ·Fn249(SB),$96-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(F)(O*1),O;I	O,$1;V	a6;C	56(K),O;Q(O)(F*1),O;C	48(K),J;I	O,$7;Z	a0;A$9,G;A$1,F;A$6,K;U	a7;a0:
A	G,l1+12(FP)
A	J,H;B	·_consts+24(SB),M;A(M)(F*1),M;A(H)(F*1),F;A	F,76a;A	G,K;A	M,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),F
A	l1+12(FP),H
A	H,H;A(H)(F*1),F;A	F,72a;A	76a,K;A$8916319,G;A$13,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13251(SB);E 24a,D;L	D,D;V	a1
B	m+0(FP),F
U	a4;a1:A	D,84a
B	m+0(FP),D
A	76a,K;A$8926112,G;A$8,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13251(SB);E 24a,D;L	D,D;V	a2
B	m+0(FP),F
U	a4;a2:
B	m+0(FP),F
B	32(F),H;A	84a,N;C	8(N),O;Q(O)(H*1),O;I	O,$4;V	a4;A	N,N;B(H)(N*1),N;s$-4,N;k	N,$-3;AE	a4;C	8(D),N;Q(N)(H*1),N;I	N,$6;V	a4;A	D,G;A(G)(H*1),K;A	K,80a;C	16(K),G;A(G)(H*1),G;A	G,68a;W$20,K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;A	68a,G;I	D,G;Z	a3
B	m+0(FP),F
U	a4;a3:A	72a,K;W$-24,K
B	m+0(FP),D
A	80a,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn247(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;V	a5;a4:B	F,D;X	K,K;A$8521981,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;a5:
d
a6:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$1,G;X	F,F;X	K,K;X	J,J;a7:X	M,M;A	K,H;A	J,N;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a8
d
a8:
d

TEXT ·Fn24986(SB),$72-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B l2+16(FP),M
A	80(D),F;A	F,56a;C-32(F),H;A	G,N;l	K,G;B	32(D),O;A	H,80(D);I	G,$-1;Z	a5;I	K,$-1;Z	a0;C-28(F),J;A$513,(O)(J*1);A	H,J;A	K,(O)(J*1);I	K,$-1;a0:
A	K,l0+8(FP)
A	N,60a;AO	R10B;Q	R10B,J;I	N,$-1;Z	a1;C(F)(J*8),P;C-32(P),P;C(F)(J*8),T;C-28(T),T;A	T,T;A$514,(O)(T*1);A	P,P;A	N,(O)(P*1);w	J;a1:A	H,K;A	J,G;B D,(g);A K,8a;A G,12a;B M,16a;R ·gcasmFwdFn24987(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;AI	a2;A	56a,K;A	D,N;U	a6;a2:B	32(F),G
A	l0+8(FP),K
I	K,$-1;V	a3;A	60a,K;I	K,$-1;A	56a,K;A$0,N;A$0,D;U	a4;a3:A	56a,K;C-26(K),H;f(H)(G*1),H;L$12289,H;AO	DIB;Q	DIB,M;A	M,N;AF$4,M;L$16896,H;t	M,N;A	60a,H;I	H,$-1;A$1,D;a4:Z	a6;C(K)(D*8),H;C-26(H),H;A	H,H;f(H)(G*1),D;A	D,G;l$2,G;AF	N,G;A	G,H;AF$4,G;L$29184,D;t	G,H;A	H,N;U	a6;a5:B	M,K;B D,(g);B K,8a;R ·gcasmFwdFn25429(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a7;B	G,F;A	56a,K;A	D,N;a6:A	K,80(F);A	N,D
A D,r0+24(FP)
d
a7:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn25082(SB),$96-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;A	F,60a;W$-16,F;A	F,72a;A	F,80(D);A$8398560,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn24524(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;V	a0;A$2,D;U	a9;a0:A	D,64a;B	32(F),H
A	l0+8(FP),M
W$16,M;A(M)(H*1),K;B	F,D;A$8746156,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn25192(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),N
A	l1+12(FP),O
A	O,O;n$0,(N)(O*1);L	D,D;V	a1;A$2,D;U	a4;a1:A	D,68a;B	O,80a
A	l0+8(FP),K
A	D,G;X	M,M;A	M,H;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn24830(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),H;A	68a,N;W$108,N;A(N)(H*1),N;B	80a,O;Ad(H)(O*1),J;A	N,P;AF	D,N;L	P,P;AR(J);L	N,N;Z	a2;B	H,N;U	a4;a2:A	64a,N;A	N,N;A(N)(H*1),N;L	N,N;V	a3;B	H,N;X	D,D;U	a4;a3:B	F,D
A	l0+8(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn25138(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H;B	D,F;B	80a,O;B	H,N;X	D,D;a4:
A	l0+8(FP),K
C	1075(K),H;Q(H)(N*1),H;AA$6,H;AC	a9;C	2064(K),H;A(H)(N*1),H;L	H,H;Z	a5;W$4,H;A(H)(N*1),H;L	H,H;AN	a9;B	·_consts+1080(SB),H;A(N)(H*1),H;L	H,H;AI	a6;U	a9;a5:B	·_consts+1080(SB),H;A(N)(H*1),H;L	H,H;AN	a9;a6:A	D,76a;Q(N)(O*1),H;A	60a,O;W$-12,O;A	H,(N)(O*1);A	72a,M;A	M,H;A	D,(N)(H*1);B	F,D;A$9093593,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn24499(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:X	D,D
A D,r0+16(FP)
d
a8:A	76a,D;a9:A	60a,G;A	G,80(F)
A D,r0+16(FP)
d

TEXT ·Fn25135(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;A	96(D),O;A	N,J;j	O,N;I	N,$65536;AP	a0;R Hp32(SB);U	ac;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	J,68a;B	32(D),N;C-16(J),O;A	O,64a;A	O,80(D);C	16(K),P;A(P)(N*1),P;W$36,P;A(P)(N*1),P;W$4,P;A(P)(N*1),P;W$48,P;A(P)(N*1),P;L	P,P;Z	a1;B	64(D),N;E	P,P;k	N,P;y	ab;B	56(D),N;AD$4,P;B(N)(P*1),T;B	8(N)(P*1),F;B	Ty13(SB),N;k	T,N;V	aa;B(F),N;q$-32;R	N;q$32
B	m+0(FP),N
I	40(N),$0;V	a7;B	32(N),F
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	64a,O;A	68a,J;B	F,N;A	D,G
B	m+0(FP),D
U	a3;a1:L	M,M;V	a2;L	H,H;V	a2;X	G,G;U	a3;a2:L	H,H;A$1,F;A$129,N;t	N,F;A	M,H;A	G,M;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn25019(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),H
A	l0+8(FP),K
A	l2+16(FP),M
A	64a,O;A	68a,J;B	H,N;A	D,G;B	F,D
A	l3+20(FP),H
a3:L	H,H;Z	a4;L	G,G;V	a4;C	277(K),F;f(N)(F*1),P;AF$24,P;AS	P,(N)(F*1);a4:C	1075(K),F;Q(N)(F*1),F;AA$6,F;AC	a9;C	2064(K),F;A(N)(F*1),F;L	F,F;Z	a5;W$4,F;A(N)(F*1),F;L	F,F;AN	a9;B	·_consts+1088(SB),F;A(N)(F*1),F;L	F,F;AI	a6;U	a9;a5:B	·_consts+1088(SB),F;A(N)(F*1),F;L	F,F;AN	a9;a6:A	G,60a;C-8(J),F;A	G,(N)(F*1);C-12(J),F;A	H,(N)(F*1);A	O,F;A	M,(N)(F*1);A$9104069,G;A	O,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn24496(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:X	D,D
A D,r0+24(FP)
d
a8:B	F,D;A	60a,G;A	68a,J;a9:A	J,80(D);A	G,D
A D,r0+24(FP)
d
aa:B	T,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn25237(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);C	17(K),O;Q(O)(F*1),O;AA$0,O;AE	a9;C	8(K),O;A(O)(F*1),M;C	30(M),O;Q(O)(F*1),J;AA$0,J;AE	a9
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,60a;A	M,64a;L	G,G;Z	a3;C	1075(G),P;Q(P)(F*1),P;AA$6,P;AC	a3;C	2064(G),P;A(P)(F*1),P;L	P,P;Z	a0;W$4,P;A(F)(P*1),P;L	P,P;AN	a3;a0:A	K,P;A(P)(F*1),P;W$8,P;A(P)(F*1),P;L	P,P;AN	a3;A	O,68a;C	4(M),J;A(J)(F*1),J;C	4(J),P;W$20,J;C	28(M),T;Q(T)(F*1),T;A(P)(F*1),P;f(F)(J*1),J;I	T,$7;AG	a1;B	·_consts+1096(SB),Y;C(Y)(T*4),T;A	T,T;A(T)(F*1),T;U	a2;a1:A$9335120,T;a2:
A	K,l0+8(FP)
C-8(H),O;A	T,(F)(O*1);C-12(H),O;A	J,(F)(O*1);A	N,O;A	P,(F)(O*1);A$8607411,M;A	N,H;A	K,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn24491(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;A	68a,H;Q(H)(F*1),J
A	l1+12(FP),G
A	l0+8(FP),K
A	64a,M;A	H,O;a3:AF$1,J;n	R10B,(F)(O*1);B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn25235(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:B	32(F),H;A	64a,M;C	8(M),N;A	D,(H)(N*1);L	D,D;V	a6;A	M,M;A(M)(H*1),M;L	M,M;V	a6;B	F,D;A	60a,H;U	a9;a6:
A	l1+12(FP),M
C	20(M),N;A(N)(H*1),K;L	K,K;V	a7;B	F,D;A	60a,H;U	a9;a7:W$4,M;A(M)(H*1),G;I	G,$-1;V	a8;B	F,D;A	60a,H;U	a9;a8:W$48,K;B	F,D;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn25155(SB)
B	m+0(FP),D
A	60a,H;a9:A	H,80(D);X	D,D
A D,r0+24(FP)
d

TEXT ·Fn25459(SB),$80-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AV	AL,(D);L	M,M;Z	a5
B	D,m+0(FP)
B	32(D),F;C-1(M),N;A	K,O;A(O)(F*1),O;C	8(O),J;A(J)(F*1),J;C	16(O),P;j(F)(P*1),J;I	J,N;AC	a1;A$9426715,K;A$9131746,G;A$1233,M;A$9077171,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;V	a0;R Hp32(SB);U	a6;a0:
d
a1:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,52a;A	P,60a;C	12(O),G;A	G,56a;A(G)(F*1),H;A	H,M;B(F)(M*1),M;C-1(H),N;A	N,N;B	M,(F)(N*1);C	8(H),M;Q(F)(M*1),M;W$7,H;A	H,H;n	DIB,(F)(H*1);A(G)(F*1),H;C-1(H),M;A	M,(F)(G*1);W$3,H;Q(H)(F*1),M;AF$8,M;n	DIB,(F)(H*1);A(F)(G*1),G;A(G)(F*1),K;B D,(g);A K,8a;R ·gcasmFwdFn2322(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	56a,H;A(H)(F*1),H;A	H,48a;W$3,H;Q(H)(F*1),K
A	l2+16(FP),F
z$8,F;W	D,F;l$-256,F;AF	F,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn2322(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	48a,H;A	H,H;A	D,(F)(H*1)
A	l3+20(FP),H
L	H,H;V	a3;A	56a,H;A(H)(F*1),H;W$9,H;A	52a,M;n	DIB,(F)(H*1)
A	l2+16(FP),H
I	H,$1;Z	a2;B	F,64a;A	60a,H;A(H)(F*1),K;B	G,D;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);B	64a,F
A	l2+16(FP),H
a2:A	60a,D;A(D)(F*1),G;C(G)(H*1),G;C-1(G),G;A	G,(F)(D*1);U	a4;a3:
A	l2+16(FP),H
a4:
A	l1+12(FP),D
A	D,G;W	H,(F)(G*1);W$9,D;Q(D)(F*1),G;AF$8,G;n	CL,(F)(D*1);a5:
d
a6:U	a6

TEXT ·Fn25859(SB),$64-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,44a;C-64(H),M;A	M,80(D);C	228(K),N;A	N,52a;A(N)(F*1),O;L	O,O;Z	a1;A	M,J;A	O,P;Am$16,O;X	P,O;l$-16711936,O;u$8,O;Am$24,P;X	P,O;A	O,(F)(J*1);I	H,$64;Z	a9;B	·_consts+1104(SB),O;Q(O)(F*1),O;L	O,O;Z	a0;A$4,J;A$8781302,P;U	ac;a0:A$4,O;U	aa;a1:C	244(K),M;B$0,(F)(M*1);C	232(K),M;B$0,(F)(M*1);C	672(K),M;A(M)(F*1),M;l$12,M;C	448(K),O;s	F,O;C	220(K),J;C	232(K),P;I	M,$12;AO(O);A$15,M;A$0,O;t	O,M;Q(J)(F*1),F;AA$1,F;AE	a2;A	J,48a;A	P,K;A	M,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn15006(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),G;L	D,D;V	a3;A	48a,K;AF$2,(G)(K*1);U	a6;a2:A	P,K;A	M,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn15005(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),G;L	D,D;Z	a6;a3:
A	l0+8(FP),K
W$256,K;A(G)(K*1),H;L	H,H;V	a7;C	7(D),H;I	H,$9;AG	a4;B	·_consts+1112(SB),H;C(H)(D*4),H;C	28(H),H;A	H,H;A(G)(H*1),H;U	a5;a4:A$8984415,H;a5:A	H,(G)(K*1);U	a7;a6:A	52a,K
A	l1+12(FP),H
A	H,(G)(K*1);X	D,D;a7:A	44a,G;A	G,80(F)
A D,r0+16(FP)
d
a8:X	D,D
A D,r0+16(FP)
d
a9:A	M,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn25813(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	32(D),F;A	52a,N;A$0,(F)(N*1)
A	l1+12(FP),G
A	l0+8(FP),K
A	44a,H;U	a1;aa:C(O)(H*1),O;C-64(O),O;A	O,O;n$0,(F)(O*1);U	a9;ab:w	P;A	J,T;A	O,J;A	T,O;ac:C(J)(H*1),T;C-64(T),T;A	T,T;n	R9B,(F)(T*1);C	1(J),O;A	P,J;Q(J)(F*1),J;L	J,J;Z	aa;I	O,$63;AE	ab;U	aa

TEXT ·Fn26013(SB),$64-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,52a;C-32(M),H;A	H,80(D);A	K,N;A(N)(F*1),N;C	4(N),O;A(O)(F*1),O;C	4(K),J;A(J)(F*1),P;j	P,O;I	O,$4;AE	a2;A	N,H;A(H)(F*1),H;C(H)(P*1),N;C(H)(P*1),O;C	3(O),O;A	O,O;C(H)(P*1),T;C	2(T),T;A	T,T;C(H)(P*1),H;C	1(H),H;A	H,H;A	N,N;W$4,P;Q(O)(F*1),O;Q(T)(F*1),T;Q(H)(F*1),H;Q(N)(F*1),N;A	P,(F)(J*1);L	G,G;Z	a0;A	G,J;z$8,T;z$16,H;AF	T,H;AF	O,H;A	H,(F)(J*1);a0:L	N,N;V	a1;A$1,G;U	a5;a1:C	12(K),H;A(F)(H*1),H;C	16(K),O;A(F)(O*1),O;C-8(M),J;A	N,(F)(J*1);C-12(M),N;A$0,(F)(N*1);C-16(M),N;A	O,(F)(N*1);W$-16,M;A	H,K;A$8445432,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn25952(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	a4;a2:C	12(K),N;A(F)(N*1),N;C	16(K),O;A(F)(O*1),O;C-28(M),J;A$4,(F)(J*1);A	H,J;A	O,(F)(J*1);A	N,K;A$9334741,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn25952(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:X	D,D
A D,r0+16(FP)
d
a4:B	F,D;A	52a,M;X	G,G;a5:A	M,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn26152(SB),$0-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;B	·_consts+1120(SB),H;W	K,H;A(H)(F*1),H;L	H,H;V	a0;C	15380(K),H;X	D,D;U	a3;a0:B	·_consts+1128(SB),H;W	K,H;A(H)(F*1),H;A	G,G;A	H,(F)(G*1);B	·_consts+1136(SB),G;W	K,G;A(G)(F*1),G;A	M,K;A	G,(F)(K*1);A$1,D;a1:
A D,r0+24(FP)
d
a2:A	G,N;A	O,(F)(N*1);W$4,H;w	D;a3:B	·_consts+1144(SB),N;W	K,N;A(N)(F*1),N;I	N,D;AN	a4;B	·_consts+1152(SB),N;W	K,N;A(F)(N*1),N;W$32,N;A(F)(N*1),N;A	H,O;A(F)(O*1),O;C-4(H),J;A	J,J;j(F)(J*1),O;AK	N,O;L	D,D;Z	a2;A	G,N;A(F)(N*1),N;I	N,O;Z	a2;X	D,D
A D,r0+24(FP)
d
a4:C	15640(K),G;X	D,D;U	a6;a5:A	M,H;A	O,(F)(H*1);W$4,G;w	D;a6:B	·_consts+1160(SB),H;W	K,H;A(H)(F*1),H;I	H,D;SETLE	SIB;Q	SIB,H;AN	a7;B	·_consts+1152(SB),N;W	K,N;A(F)(N*1),N;W$32,N;A(F)(N*1),N;A	G,O;A(F)(O*1),O;C-4(G),J;A	J,J;j(F)(J*1),O;AK	N,O;L	D,D;Z	a5;A	M,N;A(F)(N*1),N;I	N,O;Z	a5;A	H,D;U	a1;a7:A	H,D;U	a1

TEXT ·Fn2621(SB),$152-32
S
B m+0(FP),D
v l0+8(FP),X0
v l1+16(FP),X1
AV	AL,(D);v	·gcf64_c008000000000000(SB),X2;Aq	X0,X2;y	a0;Ah	X3,X3;U	b0;a0:
B	D,m+0(FP)
v	X0,l0+8(FP)
Ah	X1,X1;Aq	X0,X1;y	ag;A	80(D),K;A	K,92a;C-16(K),G;A	G,80a;v	·gcf64_c00921fb54442d18(SB),X3;As	X0,X3;v	X3,128a;B	X3,F;Ar$32,F;l$2147483647,F;A	G,80(D);I	F,$1072243195;AG	a2;I	F,$1045430272;AC	a1;AQ	X3,X4;U	a7;a1:AQ	X3,X0;X	K,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0
B	m+0(FP),D
A	80a,G;A	92a,K;Ah	X1,X1;v	·gcf64_c008000000000000(SB),X2;v	128a,X4;AQ	X0,X3
v	l0+8(FP),X0
U	a7;a2:I	F,$2146435072;AE	a3;AQ	X3,X4;SUBSD	X3,X4;AQ	X4,X5;AQ	X3,X4;AQ	X5,X3;U	a7;a3:AQ	X3,X0;A	G,K;B D,(g);v X0,8a;A K,16a;R ·gcasmFwdFn37864(SB);E 24a,D
B	m+0(FP),G
B	32(G),F;A	92a,H;C-8(H),M;A	80a,N;A	N,O;l$3,D;v(F)(M*1),X1;v(F)(O*1),X0;I	D,$1;Z	a6;I	D,$2;Z	a5;I	D,$3;V	a4;B	G,D;B D,(g);v X0,8a;v X1,16a;R ·gcasmFwdFn37863(SB);v 24a,X0;B	X0,G;BTCQ$63,G;B	G,X3
B	m+0(FP),D
A	80a,G;A	92a,K
v	l0+8(FP),X0
Ah	X1,X1;v	·gcf64_c008000000000000(SB),X2;v	128a,X4;U	a7;a4:B	G,D;A$1,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0
B	m+0(FP),D
A	80a,G;A	92a,K;Ah	X1,X1;v	·gcf64_c008000000000000(SB),X2;v	128a,X4;AQ	X0,X3
v	l0+8(FP),X0
U	a7;a5:B	G,D;A$1,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0;B	X0,G;BTCQ$63,G;B	G,X0
B	m+0(FP),D
A	80a,G;A	92a,K;Ah	X1,X1;v	·gcf64_c008000000000000(SB),X2;v	128a,X4;AQ	X0,X3
v	l0+8(FP),X0
U	a7;a6:B	G,D;B D,(g);v X0,8a;v X1,16a;R ·gcasmFwdFn37863(SB);v 24a,X0
B	m+0(FP),D
A	80a,G;A	92a,K;Ah	X1,X1;v	·gcf64_c008000000000000(SB),X2;v	128a,X4;AQ	X0,X3
v	l0+8(FP),X0
a7:A	K,80(D);Aw	X4,X3;Aw	X2,X0;Aq	X1,X0;V	a8;JPC	b0;a8:v	X3,136a;v	·gcf64_400921fb54442d18(SB),X2;As	X2,X0;v	X0,120a;B	X0,F;Ar$32,F;l$2147483647,F;A	G,80(D);I	F,$1072243195;AG	aa;I	F,$1045430272;AC	a9;AQ	X0,X1;U	af;a9:X	K,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0
B	m+0(FP),D
A	92a,K;v	120a,X1;v	136a,X3;U	af;aa:I	F,$2146435072;AE	ab;AQ	X0,X1;SUBSD	X0,X1;AQ	X1,X2;AQ	X0,X1;AQ	X2,X0;U	af;ab:A	G,K;B D,(g);v X0,8a;A K,16a;R ·gcasmFwdFn37864(SB);E 24a,D
B	m+0(FP),G
B	32(G),F;A	92a,H;C-8(H),M;A	80a,N;A	N,N;l$3,D;v(F)(M*1),X1;v(F)(N*1),X0;I	D,$1;Z	ae;I	D,$2;Z	ad;I	D,$3;V	ac;B	G,D;B D,(g);v X0,8a;v X1,16a;R ·gcasmFwdFn37863(SB);v 24a,X0;B	X0,G;BTCQ$63,G;B	G,X0
B	m+0(FP),D
A	92a,K;v	120a,X1;v	136a,X3;U	af;ac:B	G,D;A$1,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0
B	m+0(FP),D
A	92a,K;v	120a,X1;v	136a,X3;U	af;ad:B	G,D;A$1,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0;B	X0,G;BTCQ$63,G;B	G,X0
B	m+0(FP),D
A	92a,K;v	120a,X1;v	136a,X3;U	af;ae:B	G,D;B D,(g);v X0,8a;v X1,16a;R ·gcasmFwdFn37863(SB);v 24a,X0
B	m+0(FP),D
A	92a,K;v	120a,X1;v	136a,X3;af:A	K,80(D);Aw	X1,X0;As	X3,X0
v X0,r0+24(FP)
d
ag:v	·gcf64_4008000000000000(SB),X2;Aq	X0,X2;y	az;Aq	X1,X0;V	ah;JPC	ap;ah:A	80(D),K;A	K,88a;C-16(K),G;v	·gcf64_400921fb54442d18(SB),X3;As	X0,X3;v	X3,112a;B	X3,F;Ar$32,F;l$2147483647,F;A	G,80(D);I	F,$1072243195;AG	aj;I	F,$1045430272;AC	ai;AQ	X3,X4;U	ao;ai:AQ	X3,X0;X	K,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0
B	m+0(FP),D
A	88a,K;Ah	X1,X1;v	·gcf64_4008000000000000(SB),X2;v	112a,X4;AQ	X0,X3
v	l0+8(FP),X0
U	ao;aj:I	F,$2146435072;AE	ak;AQ	X3,X4;SUBSD	X3,X4;AQ	X4,X5;AQ	X3,X4;AQ	X5,X3;U	ao;ak:A	G,76a;AQ	X3,X0;A	G,K;B D,(g);v X0,8a;A K,16a;R ·gcasmFwdFn37864(SB);E 24a,D
B	m+0(FP),G
B	32(G),F;A	88a,H;C-8(H),M;A	76a,N;A	N,N;l$3,D;v(F)(M*1),X1;v(F)(N*1),X0;I	D,$1;Z	an;I	D,$2;Z	am;I	D,$3;V	al;B	G,D;B D,(g);v X0,8a;v X1,16a;R ·gcasmFwdFn37863(SB);v 24a,X0;B	X0,G;BTCQ$63,G;B	G,X3
B	m+0(FP),D
A	88a,K
v	l0+8(FP),X0
Ah	X1,X1;v	·gcf64_4008000000000000(SB),X2;v	112a,X4;U	ao;al:B	G,D;A$1,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0
B	m+0(FP),D
A	88a,K;Ah	X1,X1;v	·gcf64_4008000000000000(SB),X2;v	112a,X4;AQ	X0,X3
v	l0+8(FP),X0
U	ao;am:B	G,D;A$1,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0;B	X0,G;BTCQ$63,G;B	G,X0
B	m+0(FP),D
A	88a,K;Ah	X1,X1;v	·gcf64_4008000000000000(SB),X2;v	112a,X4;AQ	X0,X3
v	l0+8(FP),X0
U	ao;an:B	G,D;B D,(g);v X0,8a;v X1,16a;R ·gcasmFwdFn37863(SB);v 24a,X0
B	m+0(FP),D
A	88a,K;Ah	X1,X1;v	·gcf64_4008000000000000(SB),X2;v	112a,X4;AQ	X0,X3
v	l0+8(FP),X0
ao:A	K,80(D);Aw	X4,X3;U	aq;ap:v	·gcf64_3ff0000000000000(SB),X3;aq:Aw	X2,X0;Aq	X1,X0;V	ar;JPC	b0;ar:v	X3,96a;A	80(D),K;A	K,84a;C-16(K),G;v	·gcf64_400921fb54442d18(SB),X2;As	X2,X0;v	X0,104a;B	X0,F;Ar$32,F;l$2147483647,F;A	G,80(D);I	F,$1072243195;AG	at;I	F,$1045430272;AC	as;AQ	X0,X1;U	ay;as:X	K,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0
B	m+0(FP),D
A	84a,K;v	104a,X1;v	96a,X3;U	ay;at:I	F,$2146435072;AE	au;AQ	X0,X1;SUBSD	X0,X1;AQ	X1,X2;AQ	X0,X1;AQ	X2,X0;U	ay;au:A	G,72a;A	G,K;B D,(g);v X0,8a;A K,16a;R ·gcasmFwdFn37864(SB);E 24a,D
B	m+0(FP),G
B	32(G),F;A	84a,H;C-8(H),M;A	72a,N;A	N,N;l$3,D;v(F)(M*1),X1;v(F)(N*1),X0;I	D,$1;Z	ax;I	D,$2;Z	aw;I	D,$3;V	av;B	G,D;B D,(g);v X0,8a;v X1,16a;R ·gcasmFwdFn37863(SB);v 24a,X0;B	X0,G;BTCQ$63,G;B	G,X0
B	m+0(FP),D
A	84a,K;v	104a,X1;v	96a,X3;U	ay;av:B	G,D;A$1,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0
B	m+0(FP),D
A	84a,K;v	104a,X1;v	96a,X3;U	ay;aw:B	G,D;A$1,K;B D,(g);v X0,8a;v X1,16a;A K,24a;R ·gcasmFwdFn37865(SB);v 32a,X0;B	X0,G;BTCQ$63,G;B	G,X0
B	m+0(FP),D
A	84a,K;v	104a,X1;v	96a,X3;U	ay;ax:B	G,D;B D,(g);v X0,8a;v X1,16a;R ·gcasmFwdFn37863(SB);v 24a,X0
B	m+0(FP),D
A	84a,K;v	104a,X1;v	96a,X3;ay:A	K,80(D);Aw	X1,X0;As	X0,X3;U	b0;az:Ah	X3,X3;b0:AQ	X3,X0
v X0,r0+24(FP)
d

TEXT ·Fn26853(SB),$272-32
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
B	32(D),F;C-8(K),P;A$4,K;U	a1;a0:
A	l1+12(FP),G
A	112a,T;C(T)(G*2),P;A	88a,K;AH	K
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	l5+28(FP),O
a1:L	K,K;Z	a4;A	K,88a;A	P,112a;B	F,256a;A	H,T;Q(F)(T*1),T;A	M,Y;Q(F)(Y*1),Y;A	P,c;f(F)(c*1),c;A	c,204a;C	2(P),J;A	J,J;B	J,248a;f(F)(J*1),M;A	M,200a;C	4(P),D;A	D,104a;A	D,D;B	D,240a;f(F)(D*1),H;A	H,196a;C	6(P),K;A	K,100a;A	K,K;B	K,232a;f(F)(K*1),G;A	G,192a;C	8(P),K;A	K,96a;A	K,K;B	K,224a;f(F)(K*1),K;C	10(P),D;A	D,92a;A	D,D;B	D,216a;f(F)(D*1),D;A	D,188a;C	12(P),J;A	J,J;B	J,208a;f(F)(J*1),J;A	J,184a;W$14,P;A	P,P;f(F)(P*1),P;A	P,180a;W$-8,O;j	D,H;A	H,164a;AY$31,H;j	K,G;A	G,160a;AY$31,G;A	G,156a;E	O,O;B	O,G;z	G,T;A	T,84a;j	J,P;A	P,152a;AY$31,P;j	D,J;A	J,148a;AY$31,J;j	K,D;A	D,144a;AY$31,D;A	196a,F;A	192a,T;j	T,F;A	F,140a;AY$31,F;A	F,136a;j	M,c;A	c,132a;AY$31,c;A	196a,T;j	T,M;A	M,128a;AY$31,M;A	164a,T;X	H,T;j	H,T;u$1,T;A	c,H;A	160a,c;A	156a,F;X	F,c;j	F,c;C(T)(c*2),F;z	G,Y;A	152a,T;X	P,T;j	P,T;A	148a,P;X	J,P;j	J,P;A	144a,c;X	D,c;j	D,c;A	c,D;A	140a,c;A	P,J;A	136a,P;X	P,c;j	P,c;A	c,176a;A	132a,P;X	H,P;j	H,P;A	P,H;A	128a,P;X	M,P;j	M,P;A	P,172a;A	N,M;A	84a,P;AJ	P,P;A	P,108a;AJ	Y,Y;B	256a,c;Q(c)(M*1),M;A	M,168a;A$65536,c;z	G,c;A	c,G;A	180a,c;A	c,O;j	K,c;A	c,124a;A	204a,c;A	192a,P;j	P,c;A	c,120a;A	184a,c;j	K,c;A	c,116a;A	200a,c;j	P,c;I	F,Y;SETLE	DL;Q	DL,F;A	108a,Y;I	Y,T;An	R12B;Q	R12B,T;I	Y,J;An	R10B;Q	R10B,J;I	Y,D;An	R8B;Q	R8B,N;A	176a,P;I	Y,P;An	DIB;Q	DIB,M;I	Y,H;An	SIB;Q	SIB,H;A	172a,P;I	Y,P;An	R11B;Q	R11B,P;l	P,H;l	M,H;l	N,H;l	J,H;l	H,T;l	T,F;AT	F;L	F,F;Z	a2;AY$16,G;A	124a,P;A	P,T;AY$31,P;A	120a,Y;A	Y,H;AY$31,Y;A	F,M;A	116a,F;A	F,N;AY$31,F;A	c,J;AY$31,c;X	P,T;j	P,T;X	Y,H;j	Y,H;X	F,N;j	F,N;X	c,J;j	c,J;I	G,T;An	DL;Q	DL,F;I	G,H;An	R11B;Q	R11B,P;I	G,N;An	R12B;Q	R12B,T;I	G,J;An	R13B;Q	R13B,Y;A	176a,c;I	G,c;An	R15B;Q	R15B,c;I	G,D;An	AL;Q	AL,D;l	D,c;l	Y,c;l	T,c;l	c,P;L	F,P;Z	a3;A	204a,P;C(P)(P*2),T;A	192a,Y;W	Y,T;A	200a,c;C(T)(c*2),T;A	P,D;A	196a,P;W	P,T;C(T)(K*1),T;C	4(T),T;u$3,T;A	P,G;B	248a,P;B	256a,F;AS	T,(F)(P*1);C(c)(Y*1),P;C(D)(G*1),T;C(P)(T*2),T;W	K,T;A	P,H;A	188a,P;C(P)(T*1),T;C	4(T),T;u$3,T;A	P,M;B	240a,P;AS	T,(F)(P*1);C(K)(D*1),P;W	c,P;W	G,P;C(P)(Y*2),P;W	M,P;A	184a,T;C(T)(P*1),P;C	4(P),P;u$3,P;B	232a,c;AS	P,(F)(c*1);C(H)(G*1),P;C(P)(K*2),P;W	M,P;W	T,P;C(P)(O*1),P;C	4(P),P;u$3,P;B	224a,c;AS	P,(F)(c*1);C(K)(Y*1),P;C(P)(G*1),Y;W	T,Y;C(M)(O*1),c;C(Y)(c*2),Y;C	4(Y),Y;u$3,Y;B	216a,c;AS	Y,(F)(c*1);W	M,P;W	O,P;W	O,T;C(P)(T*2),P;C	4(P),P;u$3,P;B	208a,T;AS	P,(F)(T*1)
B	m+0(FP),D
U	a0;a2:A	F,M;a3:
B	m+0(FP),D
A	M,K;A	168a,G;A	104a,M;A	100a,H;A	96a,N;A	92a,O
A	l5+28(FP),J
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;R ·gcasmFwdFn26836(SB)
B	m+0(FP),D
B	32(D),F;U	a0;a4:
d

TEXT ·Fn26928(SB),$264-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-160(H),M;A	M,80(D);A	G,M;A(M)(F*1),M;L	M,M;Z	ac;B	·_consts+1168(SB),N;W	K,N;A(N)(F*1),N;L	N,N;Z	ab
B	D,m+0(FP)
A	H,100a;A	M,72a;W$16,N;C-148(H),O;A	O,96a;C	72(M),J;A(J)(F*1),J;A	J,112a;C-108(H),P;A	P,228a;C	76(M),T;C-104(H),Y;A	Y,224a;C	80(M),c;C-100(H),G;A	G,220a;C	48(M),K;C-132(H),D;A	D,216a;C	52(M),D;A	D,212a;C-124(H),D;A	D,208a;C	56(M),D;A	D,204a;C	36(M),D;A	D,200a;A	O,O;B	O,240a;C	40(M),O;A	O,196a;C-140(H),O;A	O,192a;C-144(H),O;A	O,188a;C	68(M),O;A	O,184a;C-136(H),O;A	O,180a;C	64(M),O;A	O,176a;C-128(H),O;A	O,172a;C-20(H),O;A	O,168a;C-120(H),O;A	O,164a;C	84(M),O;A	O,160a;C-116(H),O;A	O,156a;C	88(M),O;A	O,152a;C-112(H),O;A	O,148a;C	12(M),O;A	O,144a;C-44(H),O;A	O,140a;C	16(M),O;A	O,136a;C-40(H),O;A	O,132a;C	28(M),O;A	O,128a;C-28(H),O;A	O,124a;C	24(M),O;W$-32,H;W$9,M;A(F)(N*1),N;B	N,232a;A	J,(F)(P*1);A(T)(F*1),T;A	T,108a;A	T,(F)(Y*1);A(c)(F*1),c;A	c,104a;A	c,(F)(G*1);A(K)(F*1),K;A	216a,N;A	K,(F)(N*1);A	212a,N;A(N)(F*1),N;A	208a,P;A	N,(F)(P*1);A	204a,P;B(P)(F*1),P;A(D)(F*1),D;B	240a,J;A	D,(F)(J*1);A	196a,J;A(J)(F*1),J;A	192a,Y;A	J,(F)(Y*1);A	176a,Y;A(Y)(F*1),T;W	T,D;E	T,T;B	T,G;u	G,D;A	188a,T;A	D,(F)(T*1);A	184a,T;A(T)(F*1),G;W	G,J;E	G,G;u	G,J;A	180a,c;A	J,(F)(c*1);A(Y)(F*1),J;W	J,K;E	J,J;B	J,G;u	G,K;A	172a,J;A	K,(F)(J*1);A	168a,J;B	P,(F)(J*1);A(T)(F*1),J;W	J,N;E	J,G;u	G,N;A	164a,J;A	N,(F)(J*1);A	160a,N;A(N)(F*1),N;A	156a,J;A	N,(F)(J*1);A	152a,P;A(P)(F*1),P;A	148a,T;A	P,(F)(T*1);A	144a,c;A(c)(F*1),c;A	Y,K;A	140a,Y;A	c,(F)(Y*1);A	136a,Y;B(Y)(F*1),Y;A	132a,c;B	Y,(F)(c*1);A	128a,Y;B(Y)(F*1),Y;A	124a,c;B	Y,(F)(c*1);A(O)(F*1),O;n	R9B,(F)(H*1);Q(M)(F*1),H;AA$3,H;AE	a0;X	H,H;U	a1;a0:A	104a,H;u$1,H;A	220a,M;A	H,(F)(M*1);A	108a,H;u$1,H;A	224a,M;A	H,(F)(M*1);A	112a,H;u$1,H;A	228a,M;A	H,(F)(M*1);AY$1,P;A	P,(F)(T*1);AY$1,N;A	N,(F)(J*1);A$8,H;a1:B	F,248a;A	100a,G;C-8(G),M;A	H,(F)(M*1);B(K)(F*1),H;C-56(G),M;B	H,(F)(M*1);A	72a,H;j$-128,H;A(H)(F*1),H;W$-4,G;A	H,(F)(G*1);A	200a,G;A(G)(F*1),G;W$31,G;l$-32,G;j	G,N;A	N,D;A$2,K;A D,(g);A K,4a;R Hp169(SB);E 8a,D;A	100a,G;C-64(G),F;A	72a,H;A	H,H;L	D,D;A$0,M;Af	D,M;B	248a,N;A	M,(N)(F*1);A(H)(N*1),F;B	232a,H;A(H)(N*1),K;A	K,92a;I	F,$7;AG	a8;C(K)(F*4),F;B	·_consts+1192(SB),H;W	H,F;A(F)(N*1),F;L	F,F;Z	a8;B	·_consts+1184(SB),H;W	K,H;A(H)(N*1),H;W$77,H;C	1236(F),O;A(O)(N*1),O;A	192a,J;A(J)(N*1),J;Q(H)(N*1),H;I	J,O;Z	a2;X	O,O;U	a5;a2:C	1228(F),O;A	O,O;A(O)(N*1),O;B	240a,J;A(J)(N*1),J;I	J,O;Z	a3;X	O,O;U	a5;a3:C	1240(F),O;A(O)(N*1),O;A	180a,J;A(J)(N*1),J;I	J,O;Z	a4;X	O,O;U	a5;a4:C	1232(F),O;A(O)(N*1),O;A	188a,J;A(J)(N*1),J;I	J,O;AR	R9B;Q	R9B,O;a5:L	O,O;Z	a7;A	F,88a;C	1368(F),O;Q(O)(N*1),O;L	H,H;A$3,H;A$1,J;t	J,H;A	H,76a;AA$3,O;AC	a6;X	D,D;U	al;a6:X	D,D;U	ag;a7:W$334644,K
B	m+0(FP),D
A$1,G;A$8565110,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn26096(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),G;B	·_consts+1176(SB),K;A	92a,H;W	H,K;A(G)(K*1),G;U	ae;a8:W$334644,K
B	m+0(FP),D
A$1,G;A$8932990,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn26096(SB)
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:X	D,D
A D,r0+16(FP)
d
aa:B	32(F),K;B	·_consts+1176(SB),H;A	92a,M;W	M,H;A(K)(H*1),G;U	ae;ab:A$1,G;U	ad;ac:A$8,G;ad:A	H,80(D);A	G,D
A D,r0+16(FP)
d
ae:B	F,D;A	100a,H;U	ad;af:w	D;ag:I	D,H;Z	aj;A	D,80a;C(G)(D*4),O;C-108(O),O;A	O,O;C(F)(D*4),J;C	1268(J),J;A	J,J;A(O)(N*1),O;A(N)(J*1),J;L	D,D;AO	R11B;Q	R11B,P;A	P,52a;X	K,K;U	ai;ah:C(G)(P*4),T;C-116(T),T;A	T,T;C(F)(P*4),Y;C	1260(Y),Y;A	Y,Y;W(N)(T*1),O;W(N)(Y*1),J;w	K;ai:C(F)(P*4),T;C	1236(T),T;A	T,T;A(N)(T*1),T;I	T,K;AN	af;C(F)(P*4),T;C	1228(T),T;A	T,T;A(T)(N*1),M;L	M,M;Z	ah;A	K,116a;A	J,120a;A	O,56a
B	m+0(FP),D
A	O,K;A	J,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	80a,D;A	100a,G;A	88a,F;A	116a,K;A	76a,H;B	248a,N;A	56a,O;A	120a,J;A	52a,P;U	ah;aj:
B	m+0(FP),D
A	96a,K;A	H,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn26132(SB)
B	m+0(FP),F
X	G,G;U	ae;ak:w	D;al:I	D,H;Z	aj;A	D,84a;C(G)(D*4),O;C-108(O),O;A	O,O;C(F)(D*4),J;C	1268(J),J;A	J,J;A(O)(N*1),O;A(N)(J*1),J;L	D,D;AO	R11B;Q	R11B,P;A	P,48a;X	K,K;U	an;am:C(G)(P*4),T;C-116(T),T;A	T,T;C(F)(P*4),Y;C	1260(Y),Y;A	Y,Y;W(N)(T*1),O;W(N)(Y*1),J;w	K;an:C(F)(P*4),T;C	1236(T),T;A	T,T;A(N)(T*1),T;I	T,K;AN	ak;C(F)(P*4),T;C	1228(T),T;A	T,T;A(T)(N*1),T;C(T)(T*1),M;L	M,M;Z	am;A	K,60a;A	J,64a;A	O,68a;C(O)(O*1),K;C(J)(J*1),G
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	84a,D;A	100a,G;A	88a,F;A	60a,K;A	76a,H;B	248a,N;A	68a,O;A	64a,J;A	48a,P;U	am

TEXT ·Fn27064(SB),$104-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
X	F,F;X	N,N;U	a1;a0:B	88a,G;A$1,O;z	G,O;E	O,O;B	80a,J;Ad(O)(J*1),N;A	68a,F;w	F
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
a1:L	F,F;Z	a2;C(M)(F*1),O;C-1(O),O;U	a3;a2:A	M,O;a3:A	N,76a;E	O,J;A	G,P;B	J,G;A$3,T;z	G,T;E	T,T;E	N,Y;s	Y,T;I	P,T;AN	a4;A	F,68a;A	O,64a;B	G,88a;B	Y,80a;W$8,K;B D,(g);A K,8a;R ·gcasmFwdFn27037(SB);E 16a,D;L	D,D;V	a0;A	64a,D;X	G,G;U	ai;a4:A	P,F;j	N,P;f	P,M;I	M,$2;AE	a5;A	M,60a;f	P,O;Ad(O)(O*1),O;Ad	1(O),O;BSRQ	O,O;s$-32,O;NEGQ	O;X$31,O;A	O,44a;A	O,G;X	J,J;U	af;a5:X	D,D;a6:C(D)(N*1),G;a7:C(H)(H*1),K;I	F,K;AE	aa;f	G,F;I	F,K;AG	a9;AA$0,G;AE	a8;u$1,F;W	H,F;U	a9;a8:C	1(F),G;u$1,G;j	G,H;A	H,F;a9:f	F,G;U	ad;aa:A	F,K;j	H,F;AH	F;f	F,F;f	G,H;C(F)(F*1),M;I	H,M;AG	ac;AA$0,G;AE	ab;u$1,H;W	F,H;U	ac;ab:C	1(H),G;u$1,G;j	G,F;A	F,H;ac:f	H,F;j	F,K;C-1(K),G;ad:f	G,D
A D,r0+24(FP)
d
ae:A	O,56a;B D,(g);A K,8a;R ·gcasmFwdFn27066(SB);E 16a,D;A	72a,G;E	G,J;A	56a,O;AH	O;E	O,G;z	G,D;E	D,G;ORQ	G,J
B	m+0(FP),D
A	44a,G
A	l1+12(FP),F
A	l0+8(FP),K
A	l3+20(FP),H
A	60a,M;A	76a,N;af:A	J,72a;L	O,O;AI	ae;E	G,G;A$2,O;z	G,O;j	M,O;I	J,O;AP	ag;A	J,D;U	a6;ag:A	O,40a;W$8,K;B D,(g);A K,8a;R ·gcasmFwdFn27037(SB);E 16a,D;A	72a,G;W	G,G;A	40a,F;j	F,G;W	G,D
A	l1+12(FP),F
A	l3+20(FP),H
A	76a,N;U	a6;ah:A	D,52a;A	G,48a
B	m+0(FP),D
A	l0+8(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn27066(SB);E 16a,D;A	48a,G;E	G,G;A	52a,F;AH	F;E	F,H;B	G,K;B	H,G;z	G,D;E	D,G;ORQ	K,G;A	F,D;ai:L	D,D;AI	ah;A	76a,K;W	K,G
A	l1+12(FP),F
A	l3+20(FP),H
U	a7

TEXT ·Fn2732(SB),$96-32
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
B	32(D),F;C	4(G),J;A(J)(F*1),J;I	N,J;Ac	a2;A	G,P;A(P)(F*1),P;W	J,P;I	N,P;AP	a2;C	12(G),P;A(P)(F*1),P;C(H)(P*1),T;L	H,H;Au	R13B;Q	R13B,Y;I	P,T;Al	R15B;Q	R15B,c;X	Y,c;L	c,c;Z	a0;AY$31,T;X$-2147483648,T;a0:I	H,T;AP	a2
B	D,m+0(FP)
A	K,l0+8(FP)
A	T,72a;C	8(G),Y;A(Y)(F*1),c;C(M)(c*1),T;L	M,M;Au	AL;Q	AL,D;I	c,T;Al	BL;Q	BL,K;X	D,K;L	K,K;Z	a1;AY$31,T;X$-2147483648,T;a1:I	M,T;AP	a2
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	O,l5+28(FP)
A	J,80a;A	P,76a;A	Y,84a;A	c,68a;A	T,64a;A	H,D;X	K,K;U	a4;a2:
d
a3:w	H
A	l2+16(FP),M
A	76a,P;A	68a,c;A	N,K
A	l4+24(FP),N
a4:A	H,60a;A	K,56a;j	J,N;AK	P,c;AK	c,N;A	M,c;U	a6;a5:w	N
A	l2+16(FP),c
A	P,M;A	76a,P;a6:C	16(G),c;A(F)(Y*1),P;AK	K,P;W(F)(c*1),P;W	N,P;A	P,P;Q(F)(P*1),P;L	P,P;Z	a7;A	M,48a;A	N,52a
B	m+0(FP),D
A	l0+8(FP),K
A	M,G;A	H,M;A	O,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn2721(SB)
B	m+0(FP),D
B	32(D),F
A	l3+20(FP),D
A	l1+12(FP),G
A	56a,K;A	60a,H;A	48a,M;A	52a,N
A	l5+28(FP),O
A	80a,J;A	64a,T;A	84a,Y;a7:C	1(M),P;I	T,P;V	a5;C	1(K),N;A	72a,P;j	D,P;I	P,N;V	a3;U	a2

TEXT ·Fn27460(SB),$104-40
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
E l6+32(FP),J
E l7+36(FP),P
B	32(D),F;B	F,88a;A	P,J;C	56(M),T;C	12(P),Y;W$8,P;C	68(M),c;A(c)(F*1),c;s	F,c;W$44,M;A(M)(F*1),M;s	F,M;z$2,G;A(F)(J*1),J;A	J,60a;A(T)(F*1),T;B	T,80a;A(Y)(F*1),Y;A	Y,52a;A(P)(F*1),P;A	P,48a;AJ(c),c;A	c,68a;AJ(M),M;B	M,72a;L	G,G;Z	a0
B	D,m+0(FP)
A	G,56a;A	H,K;A	G,M;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);A	56a,M;L	M,M
B	m+0(FP),D
A	M,G;B	88a,F
A	l0+8(FP),K
A	l3+20(FP),H
B	72a,M
A	l4+24(FP),N
A	l5+28(FP),O
A	60a,J;A	48a,P;B	80a,T;A	52a,Y;A	68a,c;a0:Z	a1;A	N,K;A	G,M;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);B	88a,F
A	l0+8(FP),K
A	l3+20(FP),H
B	72a,M
A	l4+24(FP),N
A	l5+28(FP),O
A	60a,J;A	48a,P;B	80a,T;A	52a,Y;A	68a,c;a1:L	P,P;Z	a2;A	P,D;Q(F)(D*1),D;U	a3;a2:A$32,D;a3:L	Y,Y;Z	a4;A	Y,P;Q(F)(P*1),P;U	a5;a4:A$32,P;a5:A	K,K;A(F)(K*1),K;A	K,Y;AY$31,K;A	K,64a;s	F,T;AJ(T),T;X	Y,K;u$31,Y;W	Y,K;E	J,Y;B	Y,G;A$1,F;z	G,F;AY$1,F;W	T,F;AY	G,F;W	K,F;Ak	M,D;C-21(J),K;AT	K;A	H,H;A	O,M;A	N,N;AK	c,P;C	16(P),O;AY$5,O;E	F,F;Ak	D,F;A	K,D;B	D,G;Av	G,F;A	64a,D;B	F,K;X	D,F;j	D,F;AK	K,O;B	Y,G;AY	G,O;X	D,O;j	D,O;B	88a,D;A	F,(D)(H*1);L	K,K;AO	DL;Q	DL,F;AS	F,(D)(M*1);A	O,(D)(N*1)
d

TEXT ·Fn27615(SB),$0-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
B	32(D),F;C	4048(K),J;A(F)(J*1),J;A(J)(F*1),J;C	155(J),P;f(F)(P*1),P;A	P,T;l$7,P;C(K)(P*4),P;B	·_consts+1200(SB),Y;W	Y,P;A(P)(F*1),P;L	P,P;Z	a0;X	G,G;U	ab;a0:E	N,N;A	G,D;B	N,G;A$1,P;z	G,P;L$399376,P;Z	a1;X	G,G;U	ab;a1:L	D,D;V	a2;C	4072(K),G;W$4076,K;A(F)(K*1),K;AK	K,M;W(F)(G*1),M;C(H)(M*1),G;A	G,G;Q(G)(F*1),G;U	ab;a2:AA$7,T;AE	a3;C	16(J),Y;s	F,Y;AB(Y),Y;L	Y,Y;AN	a5;a3:C	4072(K),Y;C	4076(K),c;A(F)(c*1),c;AW$1336,D,D;C(K)(D*1),G;C	24(G),G;A	G,G;s	F,G;E(G),G;C(K)(D*1),K;C	20(K),K;A	K,K;s	F,K;E(K),K;z	G,M;AK	c,M;W(F)(Y*1),M;E	M,M;B	K,G;z	G,H;E	H,K;s	M,K;A	K,K;Q(K)(F*1),K;AA$7,T;AC	a4;A$1,H;U	a6;a4:C	16(J),H;s	F,H;AB(H),H;L	H,H;Al	SIB;Q	SIB,H;U	a6;a5:C	3(J),M;Q(M)(F*1),M;B	·_consts+1208(SB),J;W	J,M;Q(M)(F*1),M;B	·_consts+1216(SB),J;W	J,M;Q(M)(F*1),K;X	H,H;a6:L$99848,P;V	aa;L	H,H;Z	a7;A$1,D;U	a8;a7:A$2,D;a8:L	O,O;Z	a9;A	D,H;U	aa;a9:B	N,G;A$394756,M;u	G,M;l$1,M;C(H)(H*1),N;AF	N,M;B	·_consts+1224(SB),N;W	N,M;Q(M)(F*1),H;aa:Q	SIB,H;z$6,H;Q	BL,M;C(H)(M*4),H;B	·_consts+1232(SB),M;W	M,H;A(H)(F*1),F;L	F,F;A$0,G;t	K,G;ab:Q	CL,D
A D,r0+32(FP)
d

TEXT ·Fn2876(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	96(D),H;A	F,N;j	H,F;I	F,$65536;AP	a0;R Hp32(SB);U	ad;a0:
B	D,m+0(FP)
B	32(D),F;C-32(N),H;A	H,80(D);C	32(K),H;A(H)(F*1),N;C(N)(M*8),O;A	O,(F)(H*1);C	36(K),H;A(H)(F*1),J;A	M,P;u$29,P;A	N,T;u$3,N;l$127,N;C-128(N),Y;AT	Y;I	T,O;At	R9B;Q	R9B,O;W	J,O;W	P,O;A	O,(F)(H*1);I	M,Y;AC	a1;X	F,F;U	a4;a1:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,52a;A	Y,56a;C	172(K),H;A	H,60a;s	H,F;B	F,64a;C(N)(K*1),K;C	40(K),K;A	Y,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);B	64a,F;E(F),F
B	m+0(FP),D
B	64(D),H;k	H,F;y	ac;B	56(D),H;AD$4,F;B(F)(H*1),M;B	8(F)(H*1),F;B	Ty3(SB),K;k	M,K;V	ab
A	l0+8(FP),G
C	40(G),H;B(F),M;A	G,K;A	H,G;q$-24;R	M;q$24
B	m+0(FP),D
I	40(D),$0;V	a8;A	52a,H;X$255,H
A	l2+16(FP),M
I	M,H;y	a2;B	32(D),H;A	56a,G;U	a7;a2:A	56a,G;a3:
A	l0+8(FP),K
A	G,F;X	N,N
A	l1+12(FP),G
a4:j	F,M;L	M,M;Z	a5;C(N)(K*1),K;C	40(K),K;W	F,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
B	m+0(FP),D
a5:W$32,80(D)
d
a6:B	32(D),N;A	H,G;B	N,H;a7:A	60a,N;s	N,H;E(H),H;B	64(D),O;k	O,H;y	aa;B	56(D),O;AD$4,H;B(H)(O*1),J;B	8(H)(O*1),F;B	Ty3(SB),K;k	J,K;V	a9;A	G,48a;B(F),H
A	l1+12(FP),M
W	M,G
A	l0+8(FP),K
q$-24;R	H;q$24
B	m+0(FP),D
I	40(D),$0;V	a8;A	48a,H;C	255(H),N;j$-128,H
A	l2+16(FP),M
I	M,N;AG	a6;A	H,G;U	a3;a8:
d
a9:B	J,D;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:B	M,D;B	Ty5(SB),G;R	Tsig(SB);ac:R	Tbnd(SB);ad:U	ad

TEXT ·Fn29072(SB),$72-12
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),G;B	·_consts+1240(SB),F;W	K,F;Q(F)(G*1),F;A	F,52a;A$261936,H;A$1,M;U	a1;a0:W$4,H;a1:I	H,$261964;Z	ad;C(K)(H*1),N;A	N,N;A(G)(N*1),O;I	H,$261948;Z	a2;A$1,J;U	ac;a2:A	H,40a;B	N,56a;A	O,44a;A	M,48a;B D,(g);A K,8a;R ·gcasmFwdFn27568(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;V	a3
A	l0+8(FP),K
X	H,H;U	a6;a3:B	·_consts+1248(SB),H
A	l0+8(FP),K
W	K,H;A(H)(F*1),H;L	H,H;Z	a4;X	H,H;U	a6;a4:B	·_consts+1256(SB),H;W	K,H;Q(H)(F*1),H;I	H,$1;V	a5;A$1,H;U	a6;a5:B	·_consts+1264(SB),H;W	K,H;A(H)(F*1),H;I	H,$1;Al	SIB;Q	SIB,H;a6:L	H,H;Z	a7;A	K,H;B	·_consts+1272(SB),M;W(F)(H*1),M;A	M,H;A(H)(F*1),H;L	H,H;Z	a8;a7:B	G,D;A	40a,H;B	56a,N;A	44a,O;B	F,G;A	48a,M;A	M,J;A	52a,F;U	ac;a8:A	44a,H;L	H,H;V	a9;B	G,D;B	56a,N;A	H,O;B	F,G;A	48a,M;A	M,J;A	52a,F;A	40a,H;U	ac;a9:C	1244(H),M;A(M)(F*1),M;B	·_consts+1280(SB),N;W	K,N;A(N)(F*1),N;C(K)(N*4),N;C	244140(N),N;A	N,N;A(N)(F*1),N;C	1244(N),O;A(O)(F*1),O;I	O,M;V	aa;C	1252(H),M;A(M)(F*1),M;W$1252,N;A(N)(F*1),N;I	N,M;AR	DIB;Q	DIB,M;U	ab;aa:X	M,M;ab:A	52a,N;AF	N,M;B	G,D;B	56a,N;A	H,O;B	F,G;A	M,J;A	52a,F;A	40a,H;ac:L	O,O;Z	a0;AA$0,J;AC	a0;A$0,(G)(N*1);A	O,N;AH(G)(N*1);U	a0;ad:
d

TEXT ·Fn291(SB),$96-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(F)(O*1),O;I	O,$1;V	a2;C	56(K),O;Q(O)(F*1),O;I	O,$7;Z	a0;C	48(K),F;A$9,G;A$1,K;A$6,H;U	a3;a0:C	16(K),H;A	H,84a;A(H)(F*1),H;C	48(K),M;A(M)(F*1),G;A	G,76a;C-32(H),K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn288(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	a1;B	32(F),H;A	76a,N;C	20(N),O;A(O)(H*1),O;L	O,O;Z	a5;C	16(N),J;A(J)(H*1),J;X	D,D;U	a7;a1:B	F,D;X	K,K;A$8522407,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a4
d
a2:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A$1,G;X	K,K;X	H,H;X	F,F;a3:X	M,M;A	F,N;A	K,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a4
d
a4:
d
a5:
d
a6:AH	O;A	P,J;a7:C	8(N),P;Q(P)(H*1),P;AA$2,P;AC	a8;C	16(J),P;U	a9;a8:C	24(J),T;A(T)(H*1),D;C	32(J),P;a9:L	D,D;Z	an;C	8(J),T;Q(T)(H*1),T;L	T,T;Z	an;I	T,$10;Z	an;C	16(D),T;A(T)(H*1),T;C-3(T),Y;I	Y,$4;AI	af;I	T,$3;V	ab;C	20(D),T;f(H)(T*1),T;C	22(D),Y;A	Y,Y;Q(Y)(H*1),Y;X$28261,T;X$100,Y;AF	T,Y;L	Y,Y;Z	aa;X	T,T;U	am;aa:A$1,T;U	am;ab:I	T,$5;V	ad;C	20(D),T;A(H)(T*1),T;C	24(D),Y;A	Y,Y;Q(Y)(H*1),Y;X$1918989427,T;X$116,Y;AF	T,Y;L	Y,Y;Z	ac;X	T,T;U	am;ac:A$1,T;U	am;ad:I	T,$7;V	al;C	20(D),T;A(H)(T*1),T;C	23(D),Y;A	Y,Y;A(H)(Y*1),Y;X$1920103779,T;X$1953391986,Y;AF	T,Y;L	Y,Y;Z	ae;X	T,T;U	am;ae:A$1,T;U	am;af:I	Y,$8;AI	aj;I	T,$8;V	ah;C	20(D),T;B(H)(T*1),T;B$7809653462537629289,Y;k	T,Y;Z	ag;X	T,T;U	am;ag:A$1,T;U	am;ah:I	T,$11;V	al;C	20(D),T;B(H)(T*1),T;C	23(D),Y;A	Y,Y;B(H)(Y*1),Y;B$7954890152741135730,c;XORQ	c,T;B$8315161612809040501,c;XORQ	c,Y;ORQ	T,Y;Aj	Y,Y;Z	ai;X	T,T;U	am;ai:A$1,T;U	am;aj:I	T,$16;V	ak;C	20(D),T;B(H)(T*1),T;C	28(D),Y;A	Y,Y;B(H)(Y*1),Y;B$6874010861743337065,c;XORQ	c,T;B$7310575178854198885,c;XORQ	c,Y;ORQ	T,Y;Aj	Y,Y;AR	R12B;Q	R12B,T;U	am;ak:I	T,$18;V	al;C	20(D),T;B(H)(T*1),T;C	28(D),Y;A	Y,Y;B(H)(Y*1),Y;C	36(D),c;A	c,c;f(H)(c*1),c;B	F,G;B$6874010861743337065,F;XORQ	F,T;B$7017839073089909875,F;XORQ	F,Y;ORQ	T,Y;XORQ$25972,c;ORQ	Y,c;Aj	c,c;AR	R12B;Q	R12B,T;B	G,F;U	am;al:X	T,T;am:L	T,T;V	an;A	D,72a;A	P,80a;A	O,68a;A	84a,N;A(H)(N*1),K;A	D,G;A	J,M;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn208(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	72a,D
B	m+0(FP),F
A	76a,N;A	68a,O;A	80a,P;an:I	O,$1;V	a6;U	a5

TEXT ·Fn29112(SB),$0-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
B	32(D),F;C	4048(K),J;A(F)(J*1),J;A(J)(F*1),J;C	155(J),P;f(F)(P*1),P;A	P,T;l$7,P;C(K)(P*4),P;B	·_consts+1200(SB),Y;W	Y,P;A(P)(F*1),P;L	P,P;Z	a0;X	G,G;U	ab;a0:E	N,N;A	G,D;B	N,G;A$1,P;z	G,P;L$399376,P;Z	a1;X	G,G;U	ab;a1:L	D,D;V	a2;C	4072(K),G;W$4076,K;A(F)(K*1),K;AK	K,M;W(F)(G*1),M;C(H)(M*1),G;A	G,G;Q(G)(F*1),G;U	ab;a2:AA$7,T;AE	a3;C	16(J),Y;s	F,Y;AB(Y),Y;L	Y,Y;AN	a5;a3:C	4072(K),Y;C	4076(K),c;A(F)(c*1),c;AW$1336,D,D;C(K)(D*1),G;C	24(G),G;A	G,G;s	F,G;E(G),G;C(K)(D*1),K;C	20(K),K;A	K,K;s	F,K;E(K),K;z	G,M;AK	c,M;W(F)(Y*1),M;E	M,M;B	K,G;z	G,H;E	H,K;s	M,K;A	K,K;Q(K)(F*1),K;AA$7,T;AC	a4;A$1,H;U	a6;a4:C	16(J),H;s	F,H;AB(H),H;L	H,H;Al	SIB;Q	SIB,H;U	a6;a5:C	3(J),M;Q(M)(F*1),M;B	·_consts+1288(SB),J;W	J,M;Q(M)(F*1),M;B	·_consts+1296(SB),J;W	J,M;Q(M)(F*1),K;X	H,H;a6:L$99848,P;V	aa;L	H,H;Z	a7;A$1,D;U	a8;a7:A$2,D;a8:L	O,O;Z	a9;A	D,H;U	aa;a9:B	N,G;A$394756,M;u	G,M;l$1,M;C(H)(H*1),N;AF	N,M;B	·_consts+1304(SB),N;W	N,M;Q(M)(F*1),H;aa:Q	SIB,H;z$6,H;Q	BL,M;C(H)(M*4),H;B	·_consts+1312(SB),M;W	M,H;A(H)(F*1),F;L	F,F;A$0,G;t	K,G;ab:Q	CL,D
A D,r0+32(FP)
d

TEXT ·Fn29138(SB),$88-20
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),F;A	80(D),H;C-32(H),N;A	N,80(D);B	·_consts+1320(SB),N;W	K,N;A(F)(N*1),N;I	N,$2;Ac	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,76a;B	·_consts+1328(SB),N;W	K,N;A(N)(F*1),N;B	·_consts+1336(SB),O;W	K,O;A(O)(F*1),O;C	243744(K),G;A	G,60a;L	N,N;A$0,J;Af	N,J;A	J,56a;L	O,O;A$0,N;Af	O,N;A	N,52a;X	M,M;X	O,O;U	a3;a0:A$1,G;a1:A	H,80(D);A	G,D
A D,r0+16(FP)
d
a2:w	M;a3:I	M,J;Z	a6;A	M,68a;X	P,P;U	a5;a4:A	O,72a;A	P,64a;C-24(H),K;A	K,48a;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn26144(SB)
B	m+0(FP),D
A	48a,K;A	60a,G;A	64a,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn26145(SB)
B	m+0(FP),D
B	32(D),F;B	·_consts+1344(SB),H
A	l0+8(FP),K
W	K,H;Q(H)(F*1),H;A	76a,N;C-20(N),O;A	48a,J;A	J,J;A(J)(F*1),J;B	·_consts+1352(SB),P;W	H,P;Q(P)(F*1),P;Ag	J;W(F)(O*1),J;E	J,O;E	P,G;A$1,J;z	G,J;E	J,J;s	J,O;AY	G,O;C-12(N),J;C-16(N),P;A(P)(F*1),P;B	·_consts+1360(SB),T;W	T,H;Q(H)(F*1),H;Ag	P;W(F)(J*1),P;E	P,J;E	H,G;A$1,H;z	G,H;E	H,H;s	J,H;AY	G,H;w	H;AY$1,H;A	64a,P;w	P;I	H,O;Aa	H,O;A	72a,H;W	H,O;A	60a,G;A	N,H;A	68a,M;A	52a,N;A	56a,J;a5:I	P,N;V	a4;U	a2;a6:B	·_consts+1320(SB),M;W	M,K;A(F)(K*1),F;I	O,F;Af	F,O;A	O,G;U	a1

TEXT ·Fn29316(SB),$0-32
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
B	32(D),D;L	H,H;Z	a0;A	H,F;B$0,(D)(F*1);a0:
A	G,l1+12(FP)
A	M,l2+16(FP)
L	N,N;A$0,F;Af	N,F;I	O,$1;A$1,N;CMOVLLE	N,O;X	N,N;U	a2;a1:w	N;a2:I	N,F;Z	a7;C(K)(N*2),J;A	J,J;s	D,J;AJ(J),P;A	G,T;s	D,T;AJ(T),T;C(N)(M*1),Y;A	Y,Y;n$0,(D)(Y*1);j	T,P;A	P,T;AY$31,P;X	P,T;C	2(G),c;j	P,T;A$1,P;U	a4;a3:W$2,c;w	P
A	l2+16(FP),M
A	G,T
A	l1+12(FP),G
a4:I	P,O;Z	a6;AJ(J),M;A	c,G;s	D,G;AJ(G),G;j	G,M;A	M,G;AY$31,M;X	M,G;j	M,G;I	T,G;y	a5;n	R11B,(D)(Y*1);U	a3;a5:A	T,G;U	a3;a6:L	H,H;Z	a1;A	H,J;AK	T,T;A	T,P;s	P,(D)(J*1);U	a1;a7:
d

TEXT ·Fn29359(SB),$128-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	K,H;A(H)(F*1),H;B	·_consts+1368(SB),M;W	K,M;Q(M)(F*1),M;C(H)(M*1),N;C	256(N),N;A	N,N;C(H)(M*4),M;C	1008(M),M;A	M,M;B	·_consts+1376(SB),O;W	K,O;B	·_consts+1384(SB),J;W	H,J;B	·_consts+1392(SB),P;W	K,P;A(P)(F*1),P;W$72,P;B	·_consts+1400(SB),T;W	K,T;B	·_consts+1408(SB),Y;W	K,Y;Q(Y)(F*1),Y;Q(N)(F*1),N;A(M)(F*1),M;Q(O)(F*1),O;A(J)(F*1),J;A(P)(F*1),P;A(T)(F*1),T;L	Y,Y;Z	a0;Q	CL,Y;C(K)(Y*4),Y;C	253668(Y),Y;A	Y,Y;Q(Y)(F*1),Y;AA$0,Y;AC	a0;z$4,G;C(G)(K*1),G;C	253540(G),G;A	G,G;s	F,G;AJ(G),G;W	T,G;L	G,G;A$0,T;Af	G,T;I	T,$255;A$255,G;CMOVLGE	G,T;a0:B	·_consts+1416(SB),G;W	K,G;B	·_consts+1424(SB),Y;W	K,Y;A(Y)(F*1),Y;A(G)(F*1),G;I	Y,$1;y	a1;A$1,H;U	a5;a1:L	Y,Y;Z	a2;X	H,H;U	a5;a2:B	·_consts+1432(SB),Y;W	K,Y;Q(Y)(F*1),Y;L	Y,Y;Z	a3;X	H,H;U	a5;a3:B	·_consts+1440(SB),Y;W	Y,H;A(H)(F*1),H;L	H,H;V	a4;X	H,H;U	a5;a4:B	·_consts+1256(SB),H;W	K,H;Q(F)(H*1),H;I	H,$1;AO	SIB;Q	SIB,H;a5:
B	D,m+0(FP)
A	K,l0+8(FP)
B	F,112a;A	P,96a;A	N,108a;A	O,104a;A	G,100a;A	H,92a;A	T,88a;I	M,$6;Ac	a6;A$6,M;a6:A	J,84a;A	M,80a;A	J,D;A$100,K;A D,(g);A K,4a;R Hp169(SB);E 8a,D;A	84a,G;I	G,$1599;AN	a7;A$15,D;a7:A	D,76a;B	·_consts+1448(SB),F
A	l0+8(FP),O
W	O,F;B	112a,J;A(F)(J*1),H;B	·_consts+1256(SB),F;W	O,F;Q(J)(F*1),N
B	m+0(FP),D
A	96a,K;A	108a,G;A	88a,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn29522(SB);E 32a,D;AU	D,D;E	D,F;A	104a,O;L	O,O;Z	a8;A	100a,G;L	G,G;V	a8;A	92a,G;L	G,G;Z	a8
B	m+0(FP),G
B	32(G),G;B	·_consts+1456(SB),K;A	80a,H;C(K)(H*4),K;A	K,K;s	G,K;E(K),K;Ak	K,F;Av$7,F;B	·_consts+1464(SB),K;A	76a,H;C(K)(H*4),K;A	K,K;s	K,G;E(G),G;Ak	F,G;Av$7,G;s	G,F;a8:k	F,$2147483647;A$2147483647,G;B	F,K;CMOVQGE	G,F;Aj	K,K;AI	a9;A$1,F;a9:A	F,D
A D,r0+16(FP)
d

TEXT ·Fn29384(SB),$0-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),D;A	G,F;A(F)(D*1),F;I	F,$2147483647;Z	a2;A	M,N;A(N)(D*1),N;I	N,$2147483647;Z	a2;C	8(G),O;B(O)(D*1),O;B$9223372036854775807,J;k	O,J;Z	a2;C	8(M),P;B(P)(D*1),P;k	P,J;Z	a2;W$16,G;B(G)(D*1),G;k	G,J;Z	a2;C	16(M),G;B(G)(D*1),G;k	G,J;Z	a2;SUBQ	P,O;C	8(H),G;B	O,(D)(G*1);j	N,F;A	H,G;A	F,(D)(G*1);L	F,F;Ac	a0;AD$7,O;E	K,G;A	F,F;Ak	G,F;Ad	256(F),G;Av$9,G;s	O,G;U	a1;a0:AD$7,O;AT	F;E	K,K;A	F,F;Ak	K,F;s$256,F;Av$9,F;SUBQ	F,O;B	O,G;a1:C	16(H),F;B	G,(D)(F*1)
d
a2:C	32(H),G;n$0,(D)(G*1);C	24(H),G;B$9223372036854775807,F;B	F,(D)(G*1);C	16(H),G;B	F,(D)(G*1);C	8(H),G;B	F,(D)(G*1);A	H,G;B$2147483647,(D)(G*1)
d

TEXT ·Fn29627(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;B	F,72a;B	·_consts+1472(SB),H;W	K,H;Q(F)(H*1),H;C	360(G),N;n	SIB,(F)(N*1);C	320(G),N;A	N,68a;A	H,(F)(N*1);B	·_consts+1480(SB),H;W	K,H;A(F)(H*1),H;A(H)(F*1),F;A	G,K;A	F,G;A$160,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);B	·_consts+1472(SB),F
A	l0+8(FP),H
W	H,F;B	72a,N;Q(N)(F*1),F;A	68a,O;A	F,(N)(O*1);B	·_consts+1480(SB),F;W	H,F;A(N)(F*1),F;A(F)(N*1),F;C	16(F),O;A	O,O;s	N,O;W$17,F;s	N,F;AB(F),F;AB(O),O;L	F,F;AN	a0;I	O,$5;Au	AL;Q	AL,D;I	F,$5;SETCC	CL;Q	CL,G;L	D,G;V	a1;X	D,D;U	a3;a0:B	·_consts+1496(SB),D
A	l1+12(FP),G
C	184(G),F;C	176(G),K;C	168(G),M;C	160(G),J;C	192(G),P;C	236(G),T;C	200(G),Y;A	Y,68a;C	204(G),c;A	c,64a;C	212(G),c;A	c,60a;C	220(G),c;A	c,56a;W$228,G;A	G,52a;AB	R9B,O;Q	R9B,O;A	O,48a;z$5,O;W	H,O;W	O,D;B(N)(D*1),D;A	48a,G;C(H)(G*8),c;C(H)(G*2),Y;W	H,G;B	D,(N)(F*1);B	·_consts+1504(SB),D;W	O,D;B(N)(D*1),D;B	D,(N)(K*1);B	·_consts+1512(SB),D;W	O,D;B(N)(D*1),D;B	D,(N)(M*1);B	·_consts+1520(SB),D;W	O,D;B(N)(D*1),D;B	D,(N)(J*1);B	·_consts+1528(SB),D;W	c,D;B(N)(D*1),D;B	D,(N)(P*1);B	·_consts+1536(SB),D;W	Y,D;f(N)(D*1),D;AS	D,(N)(T*1);B	·_consts+1544(SB),D;W	G,D;Q(N)(D*1),D;A	68a,G;n	AL,(N)(G*1);B	·_consts+1552(SB),D;W	H,D;B(N)(D*1),D;A	64a,G;B	D,(N)(G*1);B	·_consts+1560(SB),D;W	H,D;B(N)(D*1),D;A	60a,G;B	D,(N)(G*1);B	·_consts+1568(SB),D;W	H,D;B(N)(D*1),D;A	56a,G;B	D,(N)(G*1);B	·_consts+1576(SB),D;W	H,D;B(N)(D*1),D;A	52a,G;B	D,(N)(G*1)
d
a1:C(O)(F*4),O;C-13(O),O;U	a0;a2:w	D;a3:I	D,$9;Z	a1;B	·_consts+1488(SB),G;W	D,G;Q(G)(N*1),G;Q	R9B,K;I	G,K;V	a2;B	·_consts+1584(SB),G;W	D,G;Q(G)(N*1),G;Q	DL,K;I	G,K;V	a2;C	20(D),O;U	a0

TEXT ·Fn29753(SB),$0-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
B	32(D),F;C	4048(K),J;A(F)(J*1),J;A(J)(F*1),J;C	155(J),P;f(F)(P*1),P;A	P,T;l$7,P;C(K)(P*4),P;B	·_consts+1200(SB),Y;W	Y,P;A(P)(F*1),P;L	P,P;Z	a0;X	G,G;U	ab;a0:E	N,N;A	G,D;B	N,G;A$1,P;z	G,P;L$399376,P;Z	a1;X	G,G;U	ab;a1:L	D,D;V	a2;C	4072(K),G;W$4076,K;A(F)(K*1),K;AK	K,M;W(F)(G*1),M;C(H)(M*1),G;A	G,G;Q(G)(F*1),G;U	ab;a2:AA$7,T;AE	a3;C	16(J),Y;s	F,Y;AB(Y),Y;L	Y,Y;AN	a5;a3:C	4072(K),Y;C	4076(K),c;A(F)(c*1),c;C	1360(K),D;s	F,D;E(D),D;W$1356,K;s	F,K;E(K),K;B	D,G;z	G,M;AK	c,M;W(F)(Y*1),M;E	M,M;B	K,G;z	G,H;E	H,K;s	M,K;A	K,K;Q(K)(F*1),K;AA$7,T;AC	a4;A$1,H;U	a6;a4:C	16(J),H;s	F,H;AB(H),H;L	H,H;Al	SIB;Q	SIB,H;U	a6;a5:C	3(J),M;Q(M)(F*1),M;B	·_consts+1592(SB),J;W	J,M;Q(M)(F*1),M;B	·_consts+1600(SB),J;W	J,M;Q(M)(F*1),K;X	H,H;a6:L$99848,P;V	aa;L	H,H;Z	a7;A$1,D;U	a8;a7:A$2,D;a8:L	O,O;Z	a9;A	D,H;U	aa;a9:B	N,G;A$394756,M;u	G,M;l$1,M;C(H)(H*1),N;AF	N,M;B	·_consts+1608(SB),N;W	N,M;Q(M)(F*1),H;aa:Q	SIB,H;z$6,H;Q	BL,M;C(H)(M*4),H;B	·_consts+1616(SB),M;W	M,H;A(H)(F*1),F;L	F,F;A$0,G;t	K,G;ab:Q	CL,D
A D,r0+32(FP)
d

TEXT ·Fn29787(SB),$0-36
S
B m+0(FP),D
B l0+8(FP),K
E l1+16(FP),G
E l2+20(FP),M
E l3+24(FP),H
E l4+28(FP),N
B	32(D),F;L	H,H;A$0,D;Af	H,D;A	M,O;X	J,J;U	a1;a0:w	J;W$8,M;a1:I	J,D;Z	a2;A	M,P;B(F)(P*1),T;k	T,K;AN	a0;C(O)(H*8),M;C-16(M),M;AH	H;U	a7;a2:C(O)(N*8),H;A	H,H;B(H)(F*1),H;Ah	X0,X0;CVTSQ2SD	K,X0;Ah	X1,X1;CVTSQ2SD	H,X1;B$9223372036854775807,M;k	H,M;AO	SIB;Q	SIB,H;Aq	X1,X0;At	R8B;Q	R8B,N;L	H,N;V	a3;A	G,G;B(G)(F*1),H;k	K,M;Z	a4;Ah	X1,X1;CVTSQ2SD	H,X1;v	·gcf64_3ff8000000000000(SB),X2;As	X2,X1;Aq	X1,X0;y	a4;a3:A$1,D
A D,r0+32(FP)
d
a4:k	K,H;AP	a5;B	K,(F)(G*1);a5:X	D,D
A D,r0+32(FP)
d
a6:A	M,T;B(F)(T*1),T;C	8(M),Y;A	Y,Y;B	T,(F)(Y*1);W$-8,M;AH	H;a7:I	H,J;AI	a6;B	K,(F)(P*1);U	a2

TEXT ·Fn29892(SB),$0-12
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),D;C-28(K),G;A	G,G;Q(G)(D*1),G;C-30(K),F;A	F,F;Q(F)(D*1),F;C-29(K),H;A	H,H;Q(H)(D*1),H;C(F)(H*2),M;C(G)(M*1),G;C	2(G),G;u$2,G;C	99(K),M;n	CL,(D)(M*1);C-31(K),M;A	M,M;Q(D)(M*1),M;C(M)(F*2),N;C(H)(N*1),H;C	2(H),H;u$2,H;C	98(K),N;n	SIB,(D)(N*1);C-32(K),N;A	N,N;Q(D)(N*1),N;W	N,F;C(F)(M*2),F;C	2(F),F;u$2,F;C	97(K),O;n	DL,(D)(O*1);C-33(K),O;A	O,O;Q(D)(O*1),O;W	O,M;C(M)(N*2),M;C	2(M),M;u$2,M;C	96(K),N;n	DIB,(D)(N*1);C	67(K),N;n	CL,(D)(N*1);C	66(K),N;n	SIB,(D)(N*1);C	65(K),N;n	DL,(D)(N*1);C	64(K),N;n	DIB,(D)(N*1);C	35(K),N;n	CL,(D)(N*1);C	34(K),N;n	SIB,(D)(N*1);C	33(K),N;n	DL,(D)(N*1);C	32(K),N;n	DIB,(D)(N*1);C	3(K),N;n	CL,(D)(N*1);C	2(K),G;n	SIB,(D)(G*1);C	1(K),G;n	DL,(D)(G*1);A	K,G;n	DIB,(D)(G*1)
d

TEXT ·Fn29967(SB),$32-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),D;C	8(K),F;A(F)(D*1),F;L	F,F;AN	a0
A	K,l0+8(FP)
C	52(K),H;A(H)(D*1),H;AK	F,H;X	M,M;U	a1;a0:
d
a1:I	M,H;AP	a2;A	M,12a;C	12(K),N;C	80(K),O;C	40(K),J;C	36(K),P;A(D)(N*1),N;A(O)(D*1),O;A(J)(D*1),J;A	J,0a;A(P)(D*1),P;A	M,T;X	Y,Y;X	c,c;A	T,8a;U	a4;a2:w	M;I	F,M;V	a1;U	a0;a3:AT	J;A	J,J;Ak	N,J;A$2147483648,T;Ad(J)(T*1),c;Ar$32,c;A	0a,J;A	12a,T;A	K,8a
A	l0+8(FP),K
a4:W	P,Y;L	Y,Y;AI	a6;B	D,16a;X	D,D;A	D,4a;B	16a,D;U	a7;a5:A	K,M
A	l0+8(FP),K
a6:C(F)(M*1),K;W	G,M;A	M,M;Q(D)(M*1),M;W	M,c;j	J,Y;L	Y,Y;AI	a5;AK	Y,M;A	M,4a;A	K,M
A	l0+8(FP),K
a7:A	8a,K;C(O)(K*4),T;A	T,T;AK	J,c;A	4a,J;W	J,c;A	c,(D)(T*1);W	F,K;I	H,K;AI	a3
A	l0+8(FP),K
A	12a,M;U	a2

TEXT ·Fn29997(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
AV	AL,(D);L	M,M;AN	a1;B	32(D),D;I	M,$1;Z	a0;X	F,F;U	a4;a0:X	F,F;U	a2;a1:
d
a2:A	K,H;Q(D)(H*1),H;C	1(K),M;Q(M)(D*1),M;W$2,K;Q(K)(D*1),K;AW$16839,H,H;AW$33059,M,M;W	M,H;AW$6420,K,K;C(K)(H*1),K;C	1081344(K),K;u$16,K;W	F,G;A	G,G;n	BL,(D)(G*1);U	a1;a3:A	H,M;a4:C(G)(F*1),H;A	K,N;Q(N)(D*1),N;C	1(K),O;A	O,O;Q(O)(D*1),O;C	2(K),J;A	J,J;Q(J)(D*1),J;AW$16839,N,N;AW$33059,O,O;W	O,N;AW$6420,J,O;C(O)(N*1),N;C	1081344(N),N;u$16,N;A	H,H;n	R8B,(D)(H*1);C	3(K),H;A	H,H;Q(H)(D*1),H;C	4(K),N;A	N,N;Q(N)(D*1),N;C	5(K),O;A	O,O;Q(O)(D*1),O;AW$16839,H,H;AW$33059,N,N;W	N,H;AW$6420,O,N;C(N)(H*1),H;C	1081344(H),H;u$16,H;C(G)(F*1),N;C	1(N),N;A	N,N;n	SIB,(D)(N*1);W$6,K;W$2,F;A	M,H;l$2147483646,M;I	M,F;V	a3;AA$0,H;AC	a1;U	a2

TEXT ·Fn29998(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
AV	AL,(D);L	M,M;AN	a1;B	32(D),D;I	M,$1;Z	a0;X	F,F;U	a4;a0:X	F,F;U	a2;a1:
d
a2:C	2(K),H;Q(H)(D*1),H;C	1(K),M;Q(M)(D*1),M;A	K,K;Q(D)(K*1),K;AW$16839,H,H;AW$33059,M,M;W	M,H;AW$6420,K,K;C(K)(H*1),K;C	1081344(K),K;u$16,K;W	F,G;A	G,G;n	BL,(D)(G*1);U	a1;a3:A	H,M;a4:C(G)(F*1),H;C	2(K),N;A	N,N;Q(N)(D*1),N;C	1(K),O;A	O,O;Q(O)(D*1),O;A	K,J;Q(J)(D*1),J;AW$16839,N,N;AW$33059,O,O;W	O,N;AW$6420,J,O;C(O)(N*1),N;C	1081344(N),N;u$16,N;A	H,H;n	R8B,(D)(H*1);C	5(K),H;A	H,H;Q(H)(D*1),H;C	4(K),N;A	N,N;Q(N)(D*1),N;C	3(K),O;A	O,O;Q(O)(D*1),O;AW$16839,H,H;AW$33059,N,N;W	N,H;AW$6420,O,N;C(N)(H*1),H;C	1081344(H),H;u$16,H;C(G)(F*1),N;C	1(N),N;A	N,N;n	SIB,(D)(N*1);W$6,K;W$2,F;A	M,H;l$2147483646,M;I	M,F;V	a3;AA$0,H;AC	a1;U	a2

TEXT ·Fn30001(SB),$64-20
S
B m+0(FP),D
E l0+8(FP),K
AV	AL,(D);L	K,K;Z	a7
B	D,m+0(FP)
B	32(D),H;A	K,M;A(M)(H*1),M;L	M,M;Z	a1;C	52(K),M;A(M)(H*1),M;L	M,M;Z	a7;C	56(K),N;C	12(K),O;C	8(K),J;B	·_consts+1624(SB),P;A(H)(P*1),P;B	·_consts+1632(SB),T;A(H)(T*1),T;A(N)(H*1),N;A(H)(O*1),O;A(H)(J*1),G;I	T,P;Z	a0;B	·_consts+1656(SB),J;A$18828,(H)(J*1);B	·_consts+1664(SB),J;A$18829,(H)(J*1);B	·_consts+1672(SB),J;A$18830,(H)(J*1);B	·_consts+1680(SB),J;A$18831,(H)(J*1);B	·_consts+1688(SB),J;A$18832,(H)(J*1);B	·_consts+1696(SB),J;A$18833,(H)(J*1);B	·_consts+1704(SB),J;A$18834,(H)(J*1);B	·_consts+1712(SB),J;A$18835,(H)(J*1);B	·_consts+1720(SB),J;A$18836,(H)(J*1);B	·_consts+1640(SB),J;A$18837,(H)(J*1);B	·_consts+1648(SB),J;A$18838,(H)(J*1);B	·_consts+1728(SB),J;A$18839,(H)(J*1);B	·_consts+1632(SB),J;A	P,(H)(J*1);a0:L	O,O;AN	a7;A	N,32a;A	G,28a;w	O;W$3,M;U	ab;a1:C	36(K),M;A(M)(H*1),M;L	M,M;Z	a7;C	40(K),N;C	8(K),O;C	12(K),J;B	·_consts+1624(SB),P;A(H)(P*1),P;B	·_consts+1632(SB),T;A(H)(T*1),T;A(N)(H*1),N;A(H)(O*1),G;A(H)(J*1),O;I	T,P;Z	a2;B	·_consts+1656(SB),J;A$18828,(H)(J*1);B	·_consts+1664(SB),J;A$18829,(H)(J*1);B	·_consts+1672(SB),J;A$18830,(H)(J*1);B	·_consts+1680(SB),J;A$18831,(H)(J*1);B	·_consts+1688(SB),J;A$18832,(H)(J*1);B	·_consts+1696(SB),J;A$18833,(H)(J*1);B	·_consts+1704(SB),J;A$18834,(H)(J*1);B	·_consts+1712(SB),J;A$18835,(H)(J*1);B	·_consts+1720(SB),J;A$18836,(H)(J*1);B	·_consts+1640(SB),J;A$18837,(H)(J*1);B	·_consts+1648(SB),J;A$18838,(H)(J*1);B	·_consts+1728(SB),J;A$18839,(H)(J*1);B	·_consts+1632(SB),J;A	P,(H)(J*1);a2:L	O,O;AN	a7;A	N,24a;A	G,52a;w	O;U	a4;a3:B	32(H),J;A	24a,N;A	44a,P;W	N,P;B	H,D;A	52a,G;B	J,H;A	M,O;A	P,M;a4:s	·_consts+1640(SB),H;E(H),H;B	64(D),J;k	J,H;y	a9;B	56(D),J;AD$4,H;B(H)(J*1),P;B	8(H)(J*1),F;B	Ty8(SB),K;k	P,K;V	a8;A	O,36a;A	M,44a;B(F),H;A	M,K;R	H
B	m+0(FP),H
I	40(H),$0;V	a6;L	D,D;V	a5;A	36a,M;AH	M;I	M,$1;AI	a3;U	a7;a5:A$1,D
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d
a7:X	D,D
A D,r0+16(FP)
d
a8:B	P,D;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	32(H),J;A	32a,N;A	48a,P;C(P)(N*4),P;B	H,D;A	28a,G;B	J,H;A	M,O;A	P,M;ab:s	·_consts+1648(SB),H;E(H),H;B	64(D),J;k	J,H;y	ae;B	56(D),J;AD$4,H;B(H)(J*1),P;B	8(H)(J*1),F;B	Ty8(SB),K;k	P,K;V	ad;A	O,40a;A	M,48a;B(F),H;A	M,K;R	H
B	m+0(FP),H
I	40(H),$0;V	a6;L	D,D;V	ac;A	40a,M;AH	M;I	M,$1;AI	aa;U	a7;ac:A$1,D
A D,r0+16(FP)
d
ad:B	P,D;B	Ty5(SB),G;R	Tsig(SB);ae:R	Tbnd(SB);AU	D,D

TEXT ·Fn30067(SB),$0-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
AV	AL,(D);L	G,G;AN	a1;B	32(D),D;I	G,$1;Z	a0;A	K,F;X	H,H;U	a4;a0:X	G,G;U	a2;a1:
d
a2:C(K)(G*4),G;A	G,G;A(G)(D*1),F;A	F,K;u$8,F;A	K,H;j	F,K;Q	BL,K;A	H,M;l$-16711936,H;AF	K,H;z$16,F;j	F,M;l$16711680,M;AF	H,M;A	M,(D)(G*1);U	a1;a3:W$8,K;A	M,G;a4:A	K,M;A(M)(D*1),N;A	N,O;u$8,N;A	O,J;j	N,O;Q	R9B,O;A	J,P;l$-16711936,J;AF	O,J;z$16,N;j	N,P;l$16711680,P;AF	J,P;A	P,(D)(M*1);C	4(K),M;A	M,M;A(M)(D*1),N;A	N,O;u$8,N;A	O,J;j	N,O;Q	R9B,O;A	J,P;l$-16711936,J;AF	O,J;z$16,N;j	N,P;l$16711680,P;AF	J,P;A	P,(D)(M*1);W$2,H;A	G,M;l$2147483646,G;I	G,H;V	a3;AA$0,M;AC	a1;A	F,K;A	H,G;U	a2

TEXT ·Fn30081(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
AV	AL,(D);L	M,M;AN	a1;B	32(D),D;A	M,F;l$3,M;I	F,$4;AE	a0;X	H,H;X	N,N;U	a6;a0:X	F,F;U	a2;a1:
d
a2:C(G)(F*4),G;C(K)(F*4),F;U	a4;a3:AH	M;W$4,G;W$4,F;a4:A	G,K;A(D)(K*1),H;A	F,N;W(D)(N*1),H;A	H,(D)(K*1);I	M,$1;V	a3;U	a1;a5:W$16,H;A	O,F;a6:C(G)(H*1),O;A	O,O;A(D)(O*1),J;C(K)(H*1),P;A	P,P;W(D)(P*1),J;A	J,(D)(O*1);C(H)(G*1),O;C	4(O),O;C(H)(K*1),J;C	4(J),J;A	J,J;A	O,O;A(D)(O*1),P;W(D)(J*1),P;A	P,(D)(O*1);C(H)(G*1),O;C	8(O),O;A	O,O;A(D)(O*1),J;C(H)(K*1),P;C	8(P),P;A	P,P;W(D)(P*1),J;A	J,(D)(O*1);C(H)(G*1),O;C	12(O),O;C(H)(K*1),J;C	12(J),J;A	J,J;A	O,O;A(D)(O*1),P;W(D)(J*1),P;A	P,(D)(O*1);W$4,N;A	F,O;l$2147483644,F;I	F,N;V	a5;L	M,M;Z	a1;A	N,F;U	a2

TEXT ·Fn30129(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	60(K),H;A(H)(F*1),H;E	M,N;E	G,O;Ak	N,O;L	H,H;Z	a0;C(G)(G*1),H;C	2(H),H;u$2,H;C(H)(G*2),H;C	2(H),H;A	H,N;U	a2;a0:C	52(K),H;A(H)(F*1),H;L	H,H;V	a1;X	M,M;X	N,N;X	H,H;U	a3;a1:X	H,H;X	N,N;a2:W$3,M;u$2,M;C	3(G),J;u$2,J;Ak	J,M;a3:
A	K,l0+8(FP)
A	G,l1+12(FP)
B	O,48a;A	H,40a;s	O,N;C	24(K),J;A	J,44a;A(J)(F*1),P;Ad(N)(M*1),T;B	T,64a;Ad(N)(M*1),M;Ad	16(M),M;B	M,56a;L	P,P;Z	a4;C	28(K),N;A(F)(N*1),N;k	N,M;AC	ac;a4:
B	D,m+0(FP)
A	P,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	44a,F;B$0,(G)(F*1);B	64a,H;k	H,$-16;Z	a7;B	56a,K;Aj	K,K;V	a5;B	G,72a;R ·gcasmH104(SB);B	56a,K;Aj	K,K
B	m+0(FP),D
B	72a,G;A	44a,F;a5:Z	ad;B	K,H;AD$2,H;B	D,M;A$2147418112,D;A	F,N;X	F,F;DIVQ	K;A$4294967295,F;k	F,H;AC	a6;X	D,D;U	a9;a6:k	D,$4;AC	a8;X	D,D;U	a9;a7:B	56a,K;B	D,M;a8:B	K,G;z$2,G;B	M,D;A	G,K;B D,(g);A K,8a;R ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),G;B	56a,K;A	44a,N;a9:L	D,D;V	ab
A	l0+8(FP),F
W$4,F;A(G)(F*1),F;W$92,F;A(G)(F*1),K;L	K,K;V	aa;A$1,(G)(F*1);aa:X	D,D
A D,r0+24(FP)
d
ab:
A	l0+8(FP),F
C	28(F),H;A	K,(G)(H*1);A	D,(G)(N*1);C	12(F),K;A$0,(G)(K*1);A	F,K;A	40a,H;B	48a,O;B	G,F;A	D,P
A	l1+12(FP),G
ac:C	32(K),M;A	G,(F)(M*1);C	8(K),G;A	P,(F)(G*1);C(P)(O*4),G;C	31(G),G;l$-32,G;C	16(K),M;A	G,(F)(M*1);W$20,K;C(G)(H*4),G;C	28(G),G;l$-32,G;A	G,(F)(K*1);A$1,D
A D,r0+24(FP)
d
ad:R	Tdiv(SB);AU	D,D

TEXT ·Fn30195(SB),$96-32
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
L	O,O;AN	a1
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	O,F;l$3,O;L	O,O;V	a0;A	F,O;U	a5;a0:A	F,84a;U	a3;a1:
d
a2:AH	O;A	P,K;A	J,M;a3:L	N,N;Z	a4;A	K,80a;A	M,76a;A	O,64a;A	K,G;A	M,K;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	84a,F;A	80a,K
A	l3+20(FP),H
A	76a,M
A	l4+24(FP),N
A	64a,O;a4:C(H)(M*1),J;C(G)(K*1),P;I	O,$1;V	a2;A	F,O;l$-4,O;A	J,M;A	P,K;A	O,T;A	F,O;A	T,F;a5:I	O,$4;AE	a1;W$4,F;U	a7;a6:C(O)(G*2),O;C(K)(H*2),M;A	O,K;a7:A	F,60a;A	K,72a;A	M,68a;L	N,N;Z	a8;A	K,G;A	M,K;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	60a,F;A	72a,K
A	l3+20(FP),H
A	68a,M
A	l4+24(FP),N
a8:C(G)(K*1),O;C(H)(M*1),J;L	N,N;Z	a9;A	J,K;A	O,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
A	l4+24(FP),M
L	M,M
B	m+0(FP),D
A	l1+12(FP),G
A	60a,F;A	72a,K
A	l3+20(FP),H
A	68a,M
A	l4+24(FP),N
a9:C(K)(G*2),O;A	O,56a;C(M)(H*2),K;A	K,52a;Z	aa;A	O,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	60a,F;A	52a,K
A	l3+20(FP),H
A	l4+24(FP),N
A	56a,O;aa:C(G)(O*1),J;C(H)(K*1),P;L	N,N;Z	ab;A	P,K;A	J,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	60a,F;A	52a,K
A	l3+20(FP),H
A	l4+24(FP),N
A	56a,O;ab:W$-4,F;I	F,$4;AI	a6;U	a1

TEXT ·Fn30742(SB),$56-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;j	M,H;B	32(D),M;I	H,$65536;Ac	a0;C-32(N),H;A	H,80(D);L	K,K;Z	a2
B	D,m+0(FP)
C	20(K),H;A	H,36a;C	4(K),N;A(N)(M*1),N;A(H)(M*1),O;L	N,N;Z	a3
A	G,l1+12(FP)
I	N,$1;Z	a8;A	N,28a;A	N,J;l$-2,N;U	ae;a0:R Hp32(SB);a1:AU	D,D;U	a1;a2:W$32,80(D)
d
a3:L	O,O;Z	a4;C	8(G),N;s	N,M;E(M),M;B	64(D),N;k	N,M;y	a7;B	56(D),N;AD$4,M;B(M)(N*1),J;B	8(M)(N*1),F;B	Ty3(SB),K;k	J,K;V	a6;B(F),H;A	G,K;A	O,G;R	H
B	m+0(FP),H
I	40(H),$0;V	a5;B	32(H),M;B	H,D;A	36a,H;a4:A$0,(M)(H*1);U	a2;a5:
d
a6:B	J,D;B	Ty5(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:A	O,N;A(M)(N*1),O;L	O,O;Z	a9;C	8(G),J;s	J,M;E(M),M;B	64(D),J;k	J,M;y	ac;B	56(D),J;AD$4,M;B(M)(J*1),P;B	8(M)(J*1),F;B	Ty3(SB),K;k	P,K;V	ab;B	N,40a;B(F),H;A	G,K;A	O,G;R	H
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),M
A	l1+12(FP),G
A	36a,H;B	40a,N;a9:A$0,(M)(N*1);aa:A(M)(H*1),O;U	a3;ab:B	P,D;B	Ty5(SB),G;R	Tsig(SB);ac:R	Tbnd(SB);ad:W$-2,N;ae:A	O,32a;A	N,24a;A	O,P;A(M)(P*1),T;L	T,T;Z	af;C	8(G),Y;s	Y,M;E(M),M;B	64(D),Y;k	Y,M;y	ak;B	56(D),Y;AD$4,M;B(M)(Y*1),c;B	8(M)(Y*1),F;B	Ty3(SB),K;k	c,K;V	aj;B	P,40a;B(F),H;A	G,K;A	T,G;R	H
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),M
A	l1+12(FP),G
A	36a,H;A	24a,N;A	32a,O;A	28a,J;B	40a,P;af:A$0,(M)(P*1);C	4(O),P;A	P,P;A(M)(P*1),T;L	T,T;Z	ag;C	8(G),Y;s	Y,M;E(M),M;B	64(D),Y;k	Y,M;y	ai;B	56(D),Y;AD$4,M;B(M)(Y*1),c;B	8(M)(Y*1),F;B	Ty3(SB),K;k	c,K;V	ah;B	P,40a;B(F),H;A	G,K;A	T,G;R	H
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),M
A	l1+12(FP),G
A	36a,H;A	24a,N;A	32a,O;A	28a,J;B	40a,P;ag:A$0,(M)(P*1);W$8,O;I	N,$2;V	ad;AA$0,J;AC	aa;U	a8;ah:B	c,D;B	Ty5(SB),G;R	Tsig(SB);ai:R	Tbnd(SB);aj:B	c,D;B	Ty5(SB),G;R	Tsig(SB);ak:R	Tbnd(SB);AU	D,D

TEXT ·Fn30877(SB),$72-12
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;j	M,H;B	32(D),M;I	H,$65536;AP	a0;R Hp32(SB);U	aa;a0:C-32(N),H;A	H,80(D);L	K,K;Z	a4
B	D,m+0(FP)
A	K,l0+8(FP)
C	580(K),H;C	104(K),N;A	N,60a;C	100(K),O;C	764(K),J;A(J)(M*1),J;A(H)(M*1),H;A(N)(M*1),P;A	P,52a;A(O)(M*1),O;A	O,44a;L	J,J;Z	a1;C	760(K),T;B	64(D),Y;E	J,J;A(T)(M*1),M;k	Y,J;y	a9;B	56(D),T;AD$4,J;B(J)(T*1),Y;B	8(J)(T*1),F;B	Ty2(SB),J;k	Y,J;V	a8;A	H,56a;B(F),G;A	M,K;q$-16;R	G;q$16
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),M
A	l0+8(FP),K
A	56a,H;A	60a,N;A	44a,O;A	52a,P;a1:L	H,H;Z	a2;W$12,H;s	M,H;E(H),H;B	64(D),M;k	M,H;y	a7;B	56(D),M;AD$4,H;B(H)(M*1),J;B	8(H)(M*1),F;B	Ty2(SB),H;k	J,H;V	a6;B(F),G;q$-16;R	G;q$16
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),M
A	l0+8(FP),K
A	60a,N;a2:A(M)(N*1),F;C	820(K),G;A	F,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn30820(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),H
C	816(H),M;A$0,(F)(M*1);A	60a,M;A(M)(F*1),M;A	M,48a;W$28,M;A(M)(F*1),K;W$840,H;A	H,60a;A(H)(F*1),G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn30730(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	60a,H;A$0,(F)(H*1)
A	l0+8(FP),G
W$824,G;A	48a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn30820(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),H
W$756,H;A(H)(F*1),G;A	44a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn30730(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),G
C	752(G),H;B$0,(F)(H*1);W$740,G;A	52a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn30820(SB)
B	m+0(FP),D
I	40(D),$0;V	a3
A	l0+8(FP),G
W$748,G;A	52a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn30820(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G
A	l0+8(FP),K
C	744(K),F;A$0,(G)(F*1);C	736(K),F;A$0,(G)(F*1);B D,(g);A K,8a;R ·gcasmFwdFn30878(SB)
B	m+0(FP),G
I	40(G),$0;Z	a5;a3:
d
a4:B	D,G;a5:W$32,80(G)
d
a6:B	J,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:B	Y,D;B	J,K;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:U	aa

TEXT ·Fn31001(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),G;C	532(K),F;A(F)(G*1),F;L	F,F;Z	a1;A	F,K;A(K)(G*1),K;L	K,K;Z	a2;C	136(F),H;W$140,F;A	K,M;l$3,K;A(H)(G*1),H;A(F)(G*1),F;I	M,$4;AE	a0;X	D,D;X	N,N;U	a7;a0:X	D,D;U	a3;a1:A$6,D
A D,r0+16(FP)
d
a2:X	D,D
A D,r0+16(FP)
d
a3:C(F)(D*4),F;C(H)(D*4),H;U	a5;a4:AH	K;W$4,F;W$4,H;a5:A	F,M;A(G)(M*1),M;A	H,N;A	M,(G)(N*1);I	K,$1;V	a4;U	a2;a6:W$16,D;A	O,M;a7:C(D)(H*1),O;C(D)(F*1),J;A	J,J;A(G)(J*1),J;A	O,O;A	J,(G)(O*1);C(D)(F*1),O;C	4(O),O;A	O,O;A(G)(O*1),O;C(D)(H*1),J;C	4(J),J;A	J,J;A	O,(G)(J*1);C(D)(F*1),O;C	8(O),O;A	O,O;A(G)(O*1),O;C(D)(H*1),J;C	8(J),J;A	J,J;A	O,(G)(J*1);C(D)(F*1),O;C	12(O),O;A	O,O;A(G)(O*1),O;C(D)(H*1),J;C	12(J),J;A	J,J;A	O,(G)(J*1);W$4,N;A	M,O;l$-4,M;I	M,N;V	a6;L	K,K;Z	a2;A	N,D;U	a3

TEXT ·Fn31071(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;A	96(D),O;A	N,J;j	O,N;I	N,$65536;Ac	a9
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	32(D),N;C-32(J),O;A	O,80(D);C	760(K),O;A(O)(N*1),O;C	24(O),J;Q(N)(J*1),J;I	J,$2;Z	a6;C	3080(O),J;A(J)(N*1),J;L	J,J;Z	a5;C	1188(O),P;C(G)(G*1),T;W(N)(P*1),T;A	T,P;f(N)(P*1),K;I	K,$65535;Z	a4;I	K,$391;AE	a1;C-391(K),G;C	1356(O),F;A(N)(F*1),F;I	F,G;y	a0;C	1360(O),G;A(G)(N*1),G;C(G)(K*4),G;C-1564(G),G;A	G,G;A(G)(N*1),G;U	a2;a0:X	G,G;U	aj;a1:C	20(J),O;s	O,N;E(N),N;B	64(D),O;k	O,N;y	aq;B	56(D),O;AD$4,N;B(N)(O*1),J;B	8(N)(O*1),F;B	Ty4(SB),N;k	J,N;V	ap;B(F),G;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;V	ah;B	32(G),N
A	l3+20(FP),H
A	l2+16(FP),M
A	D,F;B	G,D;A	F,G;a2:L	G,G;Z	a3;I	H,$2;AC	ao;U	am;a3:X	G,G;U	aj;a4:X	G,G;U	aj;a5:A$11,G;U	aj;a6:
A	K,l0+8(FP)
A	G,l1+12(FP)
C	96(K),F;A(F)(N*1),F;W$4,F;A(F)(N*1),F;L	F,F;V	a7;X	F,F;U	ae;a7:C	16(F),O;A(O)(N*1),O;L	O,O;V	a8;X	F,F;U	ae;a8:A	F,68a;A	O,60a;C	20(F),J;U	ac;a9:R Hp32(SB);aa:AU	D,D;U	aa;ab:
B	m+0(FP),D
B	32(D),M;B	M,N;A	F,J;ac:A	J,64a;A	J,F;A(F)(N*1),F;A	F,56a;A	F,F;A(F)(N*1),F;W$8,F;A(F)(N*1),K;A$8482298,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37990(SB);E 16a,D;L	D,D;Z	ad;A	64a,F;W$4,F;A	60a,H;A	68a,N;C(N)(H*4),O;C	20(O),O;I	O,F;AG	ab
B	m+0(FP),D
X	F,F;U	ae;ad:
B	m+0(FP),D
A	56a,F;ae:A	F,K;A$8518190,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn30793(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ah;L	D,D;V	af;B	F,D;A$11,G;U	aj;af:B	32(F),N;A	D,O;A(O)(N*1),N;L	N,N;V	ag;B	F,D;A$11,G;U	aj;ag:B	64(F),O;E	N,N;k	O,N;y	al;B	56(F),O;AD$4,N;B(N)(O*1),D;B	8(N)(O*1),N;B	Ty13(SB),K;k	D,K;V	ak;B(N),O;B	F,D
A	l0+8(FP),K
A	l1+12(FP),G
A	l2+16(FP),M
A	l3+20(FP),H
B	N,F;q$-32;R	O;q$32
B	m+0(FP),N
I	40(N),$0;Z	ai;ah:X	D,D
A D,r0+24(FP)
d
ai:A	D,G;B	N,D;aj:W$32,80(D);A	G,D
A D,r0+24(FP)
d
ak:B	Ty5(SB),G;R	Tsig(SB);al:R	Tbnd(SB);am:A	M,F;n$0,(N)(F*1);X	G,G;U	aj;an:w	G;A	F,H;A	K,M;ao:A	G,F;Q(N)(F*1),F;L	F,F;Z	am;A	M,K;n	DL,(N)(K*1);C-1(H),F;C	1(M),K;I	F,$1;AG	an;A	K,M;U	am;ap:B	J,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);aq:R	Tbnd(SB);AU	D,D

TEXT ·Fn31208(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
AV	AL,(D);I	G,$65535;y	a0;X	G,G;U	a8;a0:B	32(D),F;W$16,K;A	G,H;u$8,G;A(F)(K*1),K;L	G,G;V	a2;C(K)(H*2),G;C	6(G),G;C(K)(H*2),M;C	7(M),M;A	M,M;Q(M)(F*1),M;A	G,G;Q(G)(F*1),G;AF	G,M;L	M,M;V	a1;C	518(K),G;U	a4;a1:X	G,G;U	a8;a2:C(K)(G*2),M;C	6(M),M;A	M,M;Q(M)(F*1),M;C(K)(G*2),G;C	7(G),G;A	G,G;Q(G)(F*1),G;z$8,M;l$248,G;AF	M,G;L	G,G;V	a3;X	G,G;U	a8;a3:C(K)(G*1),G;C	518(G),G;a4:C	1(G),K;Q(K)(F*1),K;A	G,M;Q(M)(F*1),M;Q	SIB,H;z$8,M;AF	M,K;j	K,H;C	3(G),K;Q(K)(F*1),K;C	2(G),M;Q(M)(F*1),M;z$8,M;AF	M,K;I	K,H;AG	a5;X	G,G;U	a8;a5:C	7(G),K;Q(K)(F*1),K;C	6(G),M;Q(M)(F*1),M;z$8,M;AF	M,K;L	K,K;V	a6;X	G,G;U	a8;a6:W	G,K;C(K)(H*2),M;C	6(M),M;A	M,M;Q(M)(F*1),M;C(K)(H*2),K;C	7(K),K;A	K,K;Q(K)(F*1),K;z$8,M;AF	K,M;L	M,M;V	a7;X	G,G;U	a8;a7:C	5(G),K;Q(K)(F*1),K;W$4,G;Q(G)(F*1),G;z$8,G;AF	G,K;C(M)(K*1),G;f	G,G;a8:A	G,D
A D,r0+16(FP)
d

TEXT ·Fn31242(SB),$0-12
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),D;C	44(K),G;A(G)(D*1),F;C	48(K),H;A(H)(D*1),H;I	H,F;y	a0;C	16(K),M;C	36(K),N;A(N)(D*1),O;A	K,J;C(F)(F*2),P;z$2,P;A(J)(D*1),J;W(D)(M*1),P;C	1(O),M;U	a2;a0:C	32(K),G;n$0,(D)(G*1)
d
a1:W$12,P;A	Y,M;a2:C	16(P),O;A	O,O;A(O)(D*1),O;C	20(P),T;A	T,T;A(T)(D*1),T;A	O,Y;Am$16,O;X	Y,O;l$-16711936,O;u$8,O;Am$24,Y;X	O,Y;A	T,O;Am$16,T;X	O,T;l$-16711936,T;u$8,T;Am$24,O;X	T,O;I	M,Y;CMOVLHI	M,Y;I	Y,O;AG	a3;C	24(P),M;A	M,M;A(M)(D*1),M;A	M,O;Am$16,M;X	O,M;l$-16711936,M;u$8,M;Am$24,O;X	M,O;L	O,O;Z	a3;C	16(J),M;A(D)(M*1),M;I	M,O;AG	a4;a3:w	F;I	H,F;V	a1;U	a0;a4:A	F,(D)(G*1);C	40(K),G;A	O,(D)(G*1);A	Y,(D)(N*1)
d

TEXT ·Fn31281(SB),$64-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;L	G,G;Z	a3;I	G,$1;Z	a1;C	152(K),O;f(F)(O*1),O;L	O,O;Z	a0;C	156(K),J;A(J)(F*1),J;A	J,P;U	aa;a0:A$142,D;U	a8;a1:C	152(K),O;C	144(K),J;C	4(K),P;f(P)(F*1),P;C	140(K),T;A(T)(F*1),T;f(F)(O*1),O;A(J)(F*1),J;I	T,P;AI	a2;X	P,P;a2:C(J)(P*4),J;A	J,J;A(J)(F*1),J;z$4,O;W	J,M;AF$12,O;U	a4;a3:C	104(K),J;A(F)(J*1),J;W$4,J;A(J)(F*1),O;a4:L	N,N;Z	a5;A	N,N;A(N)(F*1),J;L	J,J;Z	a7;A	J,O;a5:
B	D,m+0(FP)
C	104(K),N;A(F)(N*1),K;A	M,G;A	H,M;A	O,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn30816(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a6;X	D,D
A D,r0+32(FP)
d
a6:
A D,r0+32(FP)
d
a7:A	O,(F)(N*1);X	D,D;a8:
A D,r0+32(FP)
d
a9:A	T,O;aa:A	J,T;A(F)(T*1),T;I	T,G;V	ab;C	12(J),T;A	T,T;A(T)(F*1),T;L	T,T;V	ac;ab:W$16,J;A	O,T;z$4,O;W	P,O;I	J,O;AE	a9;U	ad;ac:W$8,J;A	J,J;A(J)(F*1),J;W	J,M;A	T,O;U	a4;ad:A$142,D;U	a8

TEXT ·Fn31446(SB),$80-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	4(K),N;A(N)(F*1),N;A	N,O;AT	N;A	K,J;s	F,J;E(J),G;l	N,H;AY	G,H;L	H,H;Ac	a4;C(M)(O*1),O;C-1(O),O;l	N,O;AY	G,O;C	108(K),N;A(N)(F*1),N;I	N,O;Ac	a4;C	120(K),J;A(J)(F*1),J;L	O,O;AI	a0;X	O,O;a0:A	O,P;u$3,O;C(O)(J*1),T;I	N,H;AI	a1;A	N,H;a1:A	H,G;l$7,G;l$7,P;AY$3,H;A	H,M;j	O,M;A$-128,N;AY	G,N;B	P,G;A$255,P;u	G,P;L	M,M;AN	a3;A	T,T;Q(F)(T*1),Y;AF	Y,P;n	R11B,(F)(T*1);I	M,$1;Z	a2;B	F,64a;A	J,60a;A	N,56a;A	H,52a;AH	M;C(O)(J*1),K;C	1(K),K;A$255,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);A	52a,O;AH	O;B	64a,F;A	56a,N;A	60a,J;a2:C(O)(J*1),D;C	1(D),D;A	D,D;Q(F)(D*1),G;AF	G,N;n	R8B,(F)(D*1)
d
a3:A	T,D;Q(F)(D*1),G;l	N,P;AF	G,P;n	R11B,(F)(D*1);a4:
d

TEXT ·Fn3162(SB),$96-12
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),G;A	96(D),F;A	G,H;j	F,G;I	G,$65536;AP	a0;R Hp32(SB);U	aa;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,76a;C-16(H),G;A	G,80(D);X	K,K;B D,(g);A K,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),H
A	l0+8(FP),K
C	64(K),M;A(M)(H*1),M;W$24,M;s	M,H;E(H),H;B	64(D),M;k	M,H;y	a9;B	56(D),M;AD$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),H;k	N,H;V	a8;B(F),G;q$-24;R	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),G
A	l0+8(FP),F
W$96,F;A(F)(G*1),K;A	K,60a;W$-16,K;A	K,56a;B D,(g);A K,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),H
A	l0+8(FP),N
C	48(N),O;A(O)(H*1),K;A	K,O;A(O)(H*1),O;W$20,O;s	O,H;E(H),H;B	64(D),O;k	O,H;y	a7;B	56(D),O;AD$4,H;B(H)(O*1),J;B	8(H)(O*1),F;B	Ty7(SB),H;k	J,H;V	a6;A	60a,M;W$-12,M;A	M,64a;B(F),H;A	76a,G;W$-4,G;q$-24;R	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a3;B	32(H),F;A	64a,M;A	M,M;A(M)(F*1),N;B	·_consts+72(SB),O;A	N,(F)(O*1);A(F)(M*1),M;L	M,M;AI	a2;L	D,D;Z	a5;A	D,52a;A	76a,G;W$-4,G;A(G)(F*1),K;A	K,72a;W$28,K;l$-8,K;B	H,D;B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F;C	16(D),H;A	72a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);L	M,M;Z	a1;A	D,68a;B	F,80a;C	20(D),K;B	G,D;A	52a,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	68a,D
B	m+0(FP),G
B	80a,F;A	72a,M;a1:
A	l0+8(FP),K
C	88(K),H;A$262,(F)(H*1);W$80,K;A	D,(F)(K*1);C(M)(D*1),D;C	20(D),D;A	D,D;n$0,(F)(D*1);B	G,H;U	a5;a2:B	H,D;A	56a,K;A$8492247,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn3104(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:B	F,H;a5:A	76a,D;A	D,80(H)
d
a6:B	J,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a7:R	Tbnd(SB);a8:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:U	aa

TEXT ·Fn31686(SB),$48-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,O;j	N,H;I	H,$65536;AP	a0;R Hp32(SB);U	ag;a0:B	32(D),H;C-32(O),N;A	N,80(D);A	M,N;A(N)(H*1),O;L	O,O;AN	a1;X	G,G;U	ab;a1:I	G,$24;AE	a2;A$1,(H)(N*1);X	G,G;U	ab;a2:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
B	N,32a;C	140(K),O;A	O,28a;Q(O)(H*1),J;AA$0,J;AE	a5;A	K,J;A(J)(H*1),J;W$124,J;s	J,H;E(H),H;B	64(D),J;k	J,H;y	af;B	56(D),J;AD$4,H;B(H)(J*1),P;B	8(H)(J*1),F;B	Ty3(SB),H;k	P,H;V	ae
A	M,l2+16(FP)
B(F),H;A	M,G;R	H
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H;B	32a,M;A(M)(H*1),N;L	N,N;AN	a3;X	G,G;U	ab;a3:A	28a,N;Q(N)(H*1),O;A	O,J;l$20,O;I	O,$4;A$-12,O;A$-10,P;AZ	P,O;l	J,O;AF$1,O;n	R9B,(H)(N*1);A(M)(H*1),J;L	J,J;AN	a4;X	G,G;U	ab;a4:
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),M
B	32a,N;A	O,J;A	28a,O;a5:AA$1,J;AE	aa;A	K,J;A(H)(J*1),J;j$-128,J;s	J,H;E(H),H;B	64(D),J;k	J,H;y	ad;B	56(D),J;AD$4,H;B(H)(J*1),P;B	8(H)(J*1),F;B	Ty3(SB),H;k	P,H;V	ac;B(F),H;A	M,G;R	H
B	m+0(FP),H
I	40(H),$0;Z	a7;a6:X	D,D
A D,r0+24(FP)
d
a7:B	32(H),G;B	32a,F;A(F)(G*1),K;L	K,K;AN	a8;B	H,D;X	G,G;U	ab;a8:A	28a,K;Q(K)(G*1),M;AF$6,M;n	DIB,(G)(K*1);A(F)(G*1),F;L	F,F;AN	a9;B	H,D;X	G,G;U	ab;a9:B	H,D
A	l0+8(FP),K
B	G,H
A	l1+12(FP),G
aa:C(K)(G*4),G;C	4(G),G;A	G,G;A(H)(G*1),G;ab:W$32,80(D);A	G,D
A D,r0+24(FP)
d
ac:B	P,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ad:R	Tbnd(SB);ae:B	P,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);af:R	Tbnd(SB);ag:U	ag

TEXT ·Fn31768(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),M;A	M,80(D);A	G,G;A(F)(G*1),M;L	M,M;AN	a0;X	G,G;U	a8;a0:C	101(K),M;A	M,M;s	F,M;AB(M),M;C	100(K),N;A	N,N;s	F,N;AB(N),N;C	119(K),O;A	O,O;s	F,O;AB(O),O;I	N,M;Au	DIB;Q	DIB,M;C(M)(K*1),N;C	100(N),N;A	N,N;s	F,N;AB(N),N;I	O,N;A$19,N;Aa	M,N;I	N,$19;V	a2;C	119(K),G;s	F,G;AB(G),G;L	G,G;AI	a1;A$1,G;U	a8;a1:C	80(K),G;A(G)(F*1),G;U	a8;a2:C	100(K),M;s	F,M;AB(M),M;L	M,M;AN	a3;C	4(K),M;A(M)(F*1),M;U	a4;a3:A$1,M;a4:C-8(H),N;A	M,(F)(N*1);C	101(K),O;s	F,O;AB(O),O;Ad(N)(F*1),J;L	O,O;AN	a5;W$8,K;A(K)(F*1),K;U	a6;a5:A$1,K;a6:C-4(H),O;A	K,(F)(O*1);C-1(M),P;C-8(H),T;A	T,T;A	P,(F)(T*1);I	M,P;Al	DIB;Q	DIB,M;X$1,M;L	M,M;V	a7;E(J),M;IMUL3Q	$60,M,M;A	M,(F)(T*1);s$-2147483648,M;B$-4294967296,J;k	J,M;AG	a7;A(N)(F*1),M;C(K)(M*1),N;C-4(H),J;A	J,J;A	N,(F)(J*1);L	M,M;Au	DIB;Q	DIB,M;I	K,N;Al	BL;Q	BL,K;X	K,M;L	M,M;V	a7;A(O)(F*1),K;C-2637(K),M;A	M,(F)(J*1);I	K,M;Al	BL;Q	BL,K;X$1,K;L	K,K;V	a7;A(O)(F*1),G;U	a8;a7:A$1,(F)(G*1);X	G,G;a8:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn3177(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),O;A	O,64a;C-16(O),J;A	J,80(D);C	28(K),P;A(F)(P*1),P;I	P,$4;V	a8
A	K,l0+8(FP)
A	G,l1+12(FP)
C	56(K),P;Q(P)(F*1),P;C	48(K),T;I	P,$4;V	a0;A	T,P;B(P)(F*1),P;C-8(O),T;B	P,(F)(T*1);U	a1;a0:A	J,76a;A	T,72a;C-8(O),G;A	T,K;A$1,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;Z	a6;B	32(F),O;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	76a,J;B	O,F;A	64a,O;a1:C	72(K),P;Q(P)(F*1),P;I	P,$7;Z	a2;C	64(K),F;A$9,G;A$2,K;A$6,H;U	a9;a2:C	88(K),N;Q(N)(F*1),N;C	80(K),P;I	N,$4;V	a3;A	P,N;B(F)(N*1),N;A	J,J;B	N,(F)(J*1);U	a4;a3:A	P,68a;A	P,K;A	J,G;A$3,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;Z	a5;B	32(F),N;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	64a,O;B	N,F;a4:C-8(O),N;B(F)(N*1),M;C	16(K),F;C	96(K),H;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;B M,16a;A H,24a;R ·gcasmFwdFn3175(SB)
B	m+0(FP),F
I	40(F),$0;V	ab;U	aa;a5:A$3,D;A	68a,G;U	a7;a6:A$1,D;A	72a,G;a7:A	D,K;X	H,H;A	G,F
B	m+0(FP),D
A$9,G;U	a9;a8:A$4,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;A$1,G;X	K,K;X	H,H;X	F,F;a9:X	M,M;A	F,N;A	K,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	ab;aa:A	64a,D;A	D,80(F)
d
ab:
d

TEXT ·Fn31791(SB),$120-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;Ac	a2;B	32(D),H;C-32(N),M;A	M,80(D);A	G,M;A(M)(H*1),N;L	N,N;AI	a1
B	D,m+0(FP)
A	G,l1+12(FP)
B	M,96a;B	·_consts+1736(SB),N;A(N)(H*1),O;I	O,$-1;Z	a0;B	N,88a;C	104(K),J;s	H,J;C	105(K),P;s	H,P;AB(J),J;AB(P),P;X	F,F;A$25831284,T;U	aj;a0:A$24,F;U	a5;a1:X	G,G;U	a4;a2:R Hp32(SB);a3:AU	D,D;U	a3;a4:W$32,80(D);A	G,D
A D,r0+16(FP)
d
a5:I	F,$2;V	a6;C	12(K),F;A(F)(H*1),G;U	a4;a6:A	K,N;A(N)(H*1),N;W$12,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	ah;B	56(D),N;AD$4,H;B(H)(N*1),O;B	8(H)(N*1),F;B	Ty4(SB),H;k	O,H;V	ag
A	K,l0+8(FP)
B(F),G;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;V	aa;A	D,80a;A	D,K;X	M,M;B	G,D;A$2,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn31688(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;A	80a,K;A$22,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn31688(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;A	80a,K;A$5,G;A$1,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn31688(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;B	32(D),N
A	l0+8(FP),O
C	96(O),J;A	80a,K;A	K,P;A(P)(N*1),T;W$36,T;s	N,T;E(T),T;B	64(D),Y;A(J)(N*1),M;k	Y,T;y	af;B	56(D),N;AD$4,T;B(T)(N*1),J;B	8(T)(N*1),F;B	Ty14(SB),N;k	J,N;V	ae;B	P,88a;B(F),N;A$2,G
A	l1+12(FP),H
q$-32;R	N;q$32
B	m+0(FP),D
I	40(D),$0;V	aa;B	32(D),H;B	96a,N;A(N)(H*1),O;L	O,O;AN	a7;X	G,G;U	a9;a7:A	80a,K;A$22,G
A	l1+12(FP),M
B D,(g);A K,8a;A G,12a;A M,16a;R ·Fn31686(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;B	32(F),H
A	l0+8(FP),N
C	122(N),O;n$1,(H)(O*1);W$92,N;A	D,(H)(N*1);B	F,D;A	80a,K;A$2,G
A	l1+12(FP),M
B D,(g);A K,8a;A G,12a;A M,16a;R ·Fn31686(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	aa;B	32(F),H;B	96a,M;A(M)(H*1),M;L	M,M;AN	a8;B	F,D;X	G,G;U	a9;a8:
A	l0+8(FP),M
C	102(M),N;n$1,(H)(N*1);W$12,M;A	D,(H)(M*1);A	D,G;B	F,D;a9:B	88a,M;A(H)(M*1),M;W$4,M;s	M,H;E(H),H;B	64(D),M;k	M,H;y	ad;B	56(D),M;AD$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),K;k	N,K;V	ac;A	G,56a;B(F),G;A	80a,K;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;Z	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:B	G,D;A	56a,G;U	a4;ac:B	N,D;B	Ty5(SB),G;R	Tsig(SB);ad:R	Tbnd(SB);ae:B	J,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);af:R	Tbnd(SB);ag:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ah:R	Tbnd(SB);ai:w	F;C	384(G),T
A	l1+12(FP),G
B	96a,M;A	N,O;B	88a,N;aj:A	T,68a;C(F)(F*2),Y;z$7,Y;A	T,c;X	T,T;A	T,64a;X	c,c;A	c,76a;A$24,T;A	T,72a;A	68a,T;A	T,c;U	al;ak:W$32,T
A	l1+12(FP),G
A	N,64a;A	c,76a;A	O,72a;B	88a,N;A	68a,c;A	M,O;B	96a,M;al:A	64a,M;z$5,M;W	Y,M;I	O,$31;Al	CL;Q	CL,G;C(M)(G*4),M;C	25831280(M),M;A	M,M;A(M)(H*1),M;I	M,$-1;V	am;X	M,M;U	ap;am:C(T)(G*4),G;B	D,104a;X	D,D;A	D,60a;B	104a,D;U	ao;an:W$4,G;A	68a,c;A	M,60a;A	D,M
B	m+0(FP),D
ao:C(K)(M*1),M;C	100(M),M;A	M,M;s	H,M;AB(M),M;L	M,M;Z	at;A	G,D;A(D)(H*1),D;A	60a,c;I	c,M;Af	c,M;I	D,$-1;V	an
B	m+0(FP),D
A	68a,c;ap:A	c,G;A	76a,c;I	M,c;AI	aq;A	72a,O;U	au;aq:I	O,$32;AP	ar;A	O,84a;U	as;ar:l$31,O;I	O,$5;AO	AL;Q	AL,D;I	P,J;Al	CL;Q	CL,G;AF	G,D;L	D,D;A	72a,N;t	O,N;A	J,G;A$5,J;t	O,J
B	m+0(FP),D
A	N,O;A	J,84a;B	88a,N;A	G,J;A	68a,G;as:A	84a,N;I	O,N;AZ	M,c;U	au;at:A	c,G;A	72a,O;A	76a,c;au:A	64a,M;w	M;A	M,N;z$5,M;C(M)(Y*1),M;C	25831280(M),M;A	M,M;A(M)(H*1),M;I	M,$-1;V	ak;B	88a,M;C(M)(Y*1),N;C	384(N),N;A	N,N;A(N)(H*1),N;I	N,$-1;Z	av;I	O,$24;Z	ai;av:
A	l1+12(FP),G
B	96a,M;A	O,F;U	a5

TEXT ·Fn32154(SB),$72-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	96(D),N;A	F,O;j	N,F;I	F,$65536;AP	a0;R Hp32(SB);U	ac;a0:B	32(D),F;C-32(O),N;A	N,80(D);A	H,N;A(F)(N*1),F;L	F,F;AI	a8
B	D,m+0(FP)
I	G,$23;AO	DL;Q	DL,F;I	G,$2;AO	R8B;Q	R8B,N;L	F,N;V	a5
A	K,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A$2,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·Fn31686(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;A	D,60a;B	F,D
A	l0+8(FP),K
A$1,G
A	l3+20(FP),M
B D,(g);A K,8a;A G,12a;A M,16a;R ·Fn31686(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;E	D,H;Ad(H)(H*2),H;B	H,N;AD$2,H;Ad	17(H),O;B	O,J;Av$63,O;B$-2912643801112034465,D;B	F,G;Ak	J;Ad(F)(N*4),F;Ad	17(F),F;Av$4,F;SUBQ	O,F;Ad(F)(F*8),N;Ad(F)(N*2),F;SUBQ	F,H;Ad	17(H),F;Aj	F,F;A$12,H;B$-7,N;CMOVQLT	N,H;k	H,F;A$13,N;A$12,O;Af	O,N
A	l2+16(FP),D
A	D,K;B	F,M;CDQ;IDIVL	N;A	60a,N;C(F)(N*1),O;k	H,M;AN	a4;L	K,K;AN	a2;I	N,$4;AN	a1;L	K,K;U	a2;a1:I	O,$5;AP	a3;L	K,K;a2:Au	DL;Q	DL,F;I	O,$6;Au	SIB;Q	SIB,H;l	H,F;I	N,$5;Al	SIB;Q	SIB,H;l	F,H;j	H,O;U	a4;a3:C(F)(N*1),O;C	1(O),O;a4:C	13(O),F;E	F,F;B	F,H;Av$63,F;A$2643056798,N;Ak	N,H;Av$35,H;j	F,H;C(H)(H*2),F;C(H)(F*4),F;j	F,O;C	13(O),M;B	G,D
A	l0+8(FP),K
A$2,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn31688(SB)
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H
A	l0+8(FP),K
A	K,N;A(H)(N*1),N;W$204,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	ab;B	56(D),N;AD$4,H;B(N)(H*1),O;B	8(N)(H*1),F;B	Ty15(SB),H;k	O,H;V	aa;B(F),H;A$5,G
A	l3+20(FP),M
q$-32;R	H;q$32
B	m+0(FP),H
I	40(H),$0;Z	a9;U	a6;a5:B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn31701(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:
d
a7:B	F,H;U	a9;a8:B	D,H;a9:W$32,80(H)
d
aa:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn32365(SB),$88-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;A	F,56a;W$-144,F;A	F,80(D);A	G,K;A$25842296,G;A$25853244,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;V	a0;X	D,D;U	a7;a0:A	D,60a;B	32(F),H;A	56a,K;C-4(K),N;A$0,(H)(N*1);C-68(K),H;A	H,76a
A	l0+8(FP),G
W$80,G;C-4(K),M;A	M,72a;B	F,D;A	H,K;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn32713(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;A	56a,K;W$-132,K;A	K,68a;A	60a,G;W$80,G;A	72a,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn32713(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;A	56a,H;C-64(H),N;f(N)(F*1),O;AA$0,O;AC	a1;C-128(H),G;f(G)(F*1),G;U	a4;a1:C-128(H),J;f(J)(F*1),J;AA$0,J;AC	a2;X	G,G;U	a4;a2:C-60(H),P;A(P)(F*1),P;C-124(H),T;A(T)(F*1),T;AJ	O,O;A	O,Y;u$5,O;AJ	J,J;A	J,c;u$5,J;L	Y,Y;Aa	P,O;L	c,c;Aa	T,J;I	J,O;Z	a3;X	G,G;U	a4;a3:C-116(H),J;A(J)(F*1),G;C-52(H),J;A(J)(F*1),K;f(N)(F*1),F;C(O)(O*1),M;C-126(H),N;W$-62,H;L$2,c;t	N,G;L$2,F;t	H,K;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn37983(SB);E 24a,D;L	D,D;AR	DL;Q	DL,G
B	m+0(FP),D
a4:A	G,64a;A	68a,K;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5;A	76a,K;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:B	G,F;A	64a,D;a7:A	56a,G;A	G,80(F);l$1,D
A D,r0+16(FP)
d

TEXT ·Fn32443(SB),$64-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;B	F,48a;C	12(G),H;A(F)(H*1),H;C	12(K),N;A	H,(F)(N*1);C	4(G),H;B(H)(F*1),H;C	4(K),N;B	H,(F)(N*1);C	16(K),H;C	20(K),N;A	H,H;C	24(G),O;C	24(K),J;C	26(G),P;C	26(K),T;C	20(G),Y;A(F)(Y*1),c;A	c,(F)(N*1);A$25849780,(F)(H*1);f(F)(O*1),H;AS	H,(F)(J*1);Q(F)(P*1),H;n	SIB,(F)(T*1);A$0,(F)(Y*1);C	28(K),H;C	32(K),N;A	H,H;C	36(G),O;C	36(K),J;C	38(G),P;C	38(K),T;C	32(G),Y;A(F)(Y*1),c;A	c,(F)(N*1);A$25849780,(F)(H*1);f(F)(O*1),H;AS	H,(F)(J*1);Q(F)(P*1),H;n	SIB,(F)(T*1);A$0,(F)(Y*1);W$40,K;W$40,G;A$69,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
A	l0+8(FP),F
C	112(F),H
A	l1+12(FP),N
C	112(N),O;A	O,O;B	48a,J;A(J)(O*1),O;A	H,H;A	O,(J)(H*1);C-1(O),H;I	H,$1;AG	a0;C	116(N),D;A(J)(D*1),G;C	116(F),K;A	G,(J)(K*1);A$0,(J)(D*1);a0:C	128(N),D;B(J)(D*1),D;C	128(F),G;B	D,(J)(G*1);C	120(N),D;B(J)(D*1),D;C	120(F),G;B	D,(J)(G*1);C	136(F),D;C	136(N),G;A	G,G;B(J)(G*1),G;A	D,D;B	G,(J)(D*1);C	144(N),D;A(J)(D*1),D;C	144(F),G;A	D,(J)(G*1);C	140(N),D;A$0,(J)(D*1);C	148(F),D;C	148(N),G;A	D,D;C	152(N),K;C	152(F),H;C	156(N),M;C	156(F),O;A	G,G;A(J)(G*1),P;A	P,(J)(D*1);f(J)(K*1),D;AS	D,(J)(H*1);A(J)(M*1),D;A	D,(J)(O*1);A$0,(J)(G*1);C	160(F),D;C	160(N),G;A	G,G;A(J)(G*1),K;A	D,D;A	K,(J)(D*1);C	164(N),D;f(J)(D*1),D;C	164(F),K;AS	D,(J)(K*1);C	168(N),D;A(J)(D*1),D;C	168(F),K;A	D,(J)(K*1);A$0,(J)(G*1);C	180(N),D;A(J)(D*1),D;C	180(F),G;A	D,(J)(G*1);C	172(N),D;B(J)(D*1),D;C	172(F),G;B	D,(J)(G*1);C	184(F),D;A	D,D;A$25897020,(J)(D*1);C	188(F),D;A	D,D;n$0,(J)(D*1);C	188(N),G;A	G,G;Q(J)(G*1),K;L	K,K;Z	a3;I	K,$1;Z	a2;I	K,$2;Z	a1;R Hp32(SB);U	a4;a1:n$2,(J)(D*1);C	212(N),D;A(J)(D*1),D;C	212(F),K;A	D,(J)(K*1);n$0,(J)(G*1);C	197(N),D;A(J)(D*1),D;C	197(F),G;A	D,(J)(G*1);C	189(N),D;B(J)(D*1),D;C	189(F),G;B	D,(J)(G*1);C	205(N),D;f(J)(D*1),D;C	205(F),G;AS	D,(J)(G*1);C	201(N),D;A(J)(D*1),D;C	201(F),G;A	D,(J)(G*1);C	207(N),D;A(J)(D*1),D;C	207(F),G;A	D,(J)(G*1);U	a3;a2:C	212(N),K;B(J)(K*1),K;C	212(F),H;B	K,(J)(H*1);C	204(N),K;B(J)(K*1),K;C	204(F),H;B	K,(J)(H*1);C	196(N),K;B(J)(K*1),K;W$196,F;B	K,(J)(F*1);B(J)(G*1),G;B	G,(J)(D*1);a3:
d
a4:U	a4

TEXT ·Fn32448(SB),$64-12
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;AP	a0;R Hp32(SB);U	a7;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	224(K),M;A(M)(H*1),M;L	M,M;Z	a1;A	M,K;B D,(g);A K,8a;R ·gcasmFwdFn32446(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H
A	l0+8(FP),K
a1:C	236(K),M;A(M)(H*1),M;L	M,M;Z	a3;A	M,52a;C	2388(M),N;A(N)(H*1),N;L	N,N;Z	a2;A	N,O;A(O)(H*1),O;W$4,O;s	O,H;E(H),H;B	64(D),O;k	O,H;y	a6;B	56(D),O;AD$4,H;B(O)(H*1),J;B	8(O)(H*1),F;B	Ty2(SB),H;k	J,H;V	a5;B(F),G;A	N,K;q$-24;R	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a4;A	52a,M;a2:C	268(M),K;B D,(g);A K,8a;R ·gcasmFwdFn31912(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),G;A	52a,K;C	4(K),F;A$25857024,(G)(F*1);W$200,K;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;A	52a,K;W$136,K;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;A	52a,K;W$72,K;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;A	52a,K;W$8,K;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;A	52a,K;B D,(g);A K,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
a3:W$184,K;B D,(g);A K,8a;R ·gcasmFwdFn34397(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
W$160,K;B D,(g);A K,8a;R ·gcasmFwdFn32724(SB)
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
W$148,K;B D,(g);A K,8a;R ·gcasmFwdFn32724(SB)
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
W$136,K;B D,(g);A K,8a;R ·gcasmFwdFn32607(SB)
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
W$112,K;B D,(g);A K,8a;R ·gcasmFwdFn32717(SB)
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
W$28,K;B D,(g);A K,8a;R ·gcasmFwdFn32298(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
W$16,K;B D,(g);A K,8a;R ·gcasmFwdFn32298(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;W$32,80(G)
d
a4:
d
a5:B	J,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn32542(SB),$88-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),K;A	K,56a;C-32(K),F;A	F,80(D);W$-28,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn31828(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;A	D,68a
A	l0+8(FP),K
W$4,K;A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn31828(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),F
A	l2+16(FP),N
C	4(N),O;Q(O)(F*1),O;L	O,O;Z	a2;I	O,$1;Z	a1;I	O,$2;Z	a0;R Hp32(SB);U	aa;a0:W$28,N;A(N)(F*1),N;W$4,N;A(N)(F*1),N;L	N,N;A$9844351,O;t	N,O;U	a4;a1:W$19,N;U	a3;a2:A$9844351,N;a3:A	N,O;a4:A	56a,N;C-8(N),J;A	J,J;A	O,(F)(J*1);L	O,O;V	a5;C-4(N),O;A$0,(F)(O*1);U	a6;a5:B	J,72a;A	O,K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	56a,H;C-4(H),M;A	D,(F)(M*1);B	G,D;B	72a,J;a6:
A	l0+8(FP),K
C	76(K),N;A$0,(F)(N*1);C	28(K),N;A$40,(F)(N*1);C	24(K),N;C	33(K),O;A	O,(F)(N*1);C	32(K),N;AS$0,(F)(N*1);B(F)(J*1),M;W$24,K;B	M,G;Ar$32,M
A	l4+24(FP),H
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn34270(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),G
A	l0+8(FP),K
C	148(K),F;AS$2,(G)(F*1);C	144(K),F;A$26254004,(G)(F*1);C	84(K),F;AS$2,(G)(F*1);C	80(K),F;A$26254004,(G)(F*1);W$80,K;A	K,64a;B D,(g);A K,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),D
I	40(D),$0;V	a9
A	l0+8(FP),K
W$144,K;A	K,60a;B D,(g);A K,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A	68a,K;B D,(g);A K,8a;R ·gcasmFwdFn32298(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),F
A	l3+20(FP),G
C	2424(G),H;Q(H)(F*1),H;L	H,H;Z	a7;W$516,G;A	64a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35527(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),F
A	l3+20(FP),G
a7:C	2425(G),H;Q(H)(F*1),F;L	F,F;Z	a8;W$580,G;A	60a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35527(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	F,D;a8:A	56a,G;A	G,80(D)
A	l0+8(FP),D
A D,r0+32(FP)
d
a9:X	D,D
A D,r0+32(FP)
d
aa:U	aa

TEXT ·Fn3269(SB),$0-40
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;L	N,N;Ac	a0;W	K,G;W	N,K;j	H,G;U	a2;a0:A	N,O;AT	N;W	K,G;I	H,N;y	a1;j	H,G;U	a4;a1:W	O,G;A	O,N;a2:I	H,$1;V	a3;I	G,K;AE	a5;L	N,N;A$0,H;Af	N,H;A	M,M;W	G,H;Q(M)(F*1),M;j	K,H;U	af;a3:A	N,O;a4:I	K,G;AG	a5;L	O,O;A$0,N;Af	O,N;W	G,N;j	K,N;U	a7;a5:B$-1,D
B D,r0+32(FP)
d
a6:AH	N;a7:L	H,H;V	a8;X	P,P;U	ac;a8:A	G,D;A	M,O;A	H,J;U	aa;a9:AH	H;w	G;w	M;aa:A	G,P;Q(P)(F*1),P;A	M,T;Q(T)(F*1),T;I	T,P;V	ab;I	H,$1;V	a9;A	D,G;A	J,H;A	O,M;X	P,P;U	ac;ab:j	T,P;A	D,G;A	J,H;A	O,M;ac:L	P,P;Z	ad;AH	G;I	K,G;y	a6;U	a5;ad:E	N,D
B D,r0+32(FP)
d
ae:AH	H;af:A	G,N;Q(N)(F*1),N;I	N,M;Z	ag;AH	G;I	K,G;y	ae;U	a5;ag:E	H,D
B D,r0+32(FP)
d

TEXT ·Fn32731(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;Ac	a0
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);A	K,M;A$25861576,(H)(M*1);C	52(K),M;A(M)(H*1),N;L	N,N;AN	a2;A	M,68a;X	G,G;X	F,F;U	ad;a0:R Hp32(SB);a1:AU	D,D;U	a1;a2:C	64(K),M;Q(M)(H*1),M;L	M,M;Z	a3;C	56(K),G;A(H)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H
A	l0+8(FP),K
a3:C	4(K),M;A(H)(M*1),N;L	N,N;AN	a5;A	M,68a;X	G,G;X	F,F;U	a8;a4:X	D,D
A D,r0+16(FP)
d
a5:C	16(K),G;Q(G)(H*1),G;L	G,G;Z	a6;C	8(K),G;A(H)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;V	a4;B	G,D
A	l0+8(FP),K
a6:W$32,80(D);A	K,D
A D,r0+16(FP)
d
a7:W$4,G;A	O,F;a8:C	8(K),O;A(H)(O*1),O;W	G,O;A	O,O;A(O)(H*1),O;L	O,O;Z	a9;A	O,N;A(N)(H*1),N;W$4,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	ab;B	56(D),N;AD$4,H;B(N)(H*1),J;B	8(N)(H*1),H;B	Ty2(SB),N;k	J,N;V	aa;A	G,60a;A	F,52a;B(H),G;A	O,K;B	H,F;q$-24;R	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	68a,M;A(M)(H*1),N;A	60a,G;A	52a,F
A	l0+8(FP),K
a9:C	1(F),O;I	N,O;AI	a7;U	a5;aa:B	J,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:W$4,G;A	O,F;ad:C	56(K),O;A(H)(O*1),O;W	G,O;A	O,O;A(H)(O*1),O;L	O,O;Z	ae;A	G,64a;A	F,56a;A	O,K;B D,(g);A K,8a;R ·gcasmFwdFn32732(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	68a,M;A(M)(H*1),N;A	64a,G;A	56a,F
A	l0+8(FP),K
ae:C	1(F),O;I	N,O;AI	ac;U	a2

TEXT ·Fn32733(SB),$80-12
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;Ac	a0
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);A	K,M;A$25861576,(H)(M*1);C	52(K),M;A(M)(H*1),N;L	N,N;AN	a2;A	M,68a;X	G,G;X	F,F;U	ad;a0:R Hp32(SB);a1:AU	D,D;U	a1;a2:C	64(K),M;Q(M)(H*1),M;L	M,M;Z	a3;C	56(K),G;A(H)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H
A	l0+8(FP),K
a3:C	4(K),M;A(H)(M*1),N;L	N,N;AN	a5;A	M,68a;X	G,G;X	F,F;U	a8;a4:
d
a5:C	16(K),G;Q(G)(H*1),G;L	G,G;Z	a6;C	8(K),G;A(H)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a4
A	l0+8(FP),K
a6:B D,(g);A K,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),G
I	40(G),$0;V	a4;W$32,80(G)
d
a7:W$4,G;A	O,F;a8:C	8(K),O;A(H)(O*1),O;W	G,O;A	O,O;A(O)(H*1),O;L	O,O;Z	a9;A	O,N;A(N)(H*1),N;W$4,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	ab;B	56(D),N;AD$4,H;B(N)(H*1),J;B	8(N)(H*1),H;B	Ty2(SB),N;k	J,N;V	aa;A	G,60a;A	F,52a;B(H),G;A	O,K;B	H,F;q$-24;R	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	68a,M;A(M)(H*1),N;A	60a,G;A	52a,F
A	l0+8(FP),K
a9:C	1(F),O;I	N,O;AI	a7;U	a5;aa:B	J,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:W$4,G;A	O,F;ad:C	56(K),O;A(H)(O*1),O;W	G,O;A	O,O;A(H)(O*1),O;L	O,O;Z	ae;A	G,64a;A	F,56a;A	O,K;B D,(g);A K,8a;R ·gcasmFwdFn32732(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	68a,M;A(M)(H*1),N;A	64a,G;A	56a,F
A	l0+8(FP),K
ae:C	1(F),O;I	N,O;AI	ac;U	a2

TEXT ·Fn32830(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;j	H,F;I	F,$65536;AP	a0;R Hp32(SB);U	ab;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,68a;B	32(D),F;C-64(M),H;A	H,56a;A	H,80(D);C	4(K),H;A	H,64a;A(H)(F*1),K;W$72,G;A	G,52a;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn32828(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	a6;B	32(F),H
A	l0+8(FP),M
W$8,M;A	M,60a;A(M)(H*1),K
A	l1+12(FP),G
W$136,G;A	G,48a;B	F,D;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn32828(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;L	D,D;Z	a6;B	32(F),H
A	l1+12(FP),G
C	76(G),M;Q(M)(H*1),M;AA$0,M;AC	a1;A	68a,M;W$-60,M;AS$2,(H)(M*1);A	56a,G;A	G,M;A$26254004,(H)(M*1);B	F,D;A	52a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35529(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;A	56a,K;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H
A	l1+12(FP),G
B	D,F;a1:C	140(G),M;Q(M)(H*1),M;AA$0,M;AC	a2;A	68a,M;W$-60,M;AS$2,(H)(M*1);A	56a,G;A	G,M;A$26254004,(H)(M*1);B	F,D;A	48a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35529(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;A	56a,K;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H
A	l1+12(FP),G
B	D,F;a2:
A	l0+8(FP),M
W$12,M;C	68(G),N;A(N)(H*1),O;AF(H)(M*1),O;A	O,(H)(N*1);A	64a,M;A(H)(M*1),K;L	K,K;Z	a3;A	K,M;A(H)(M*1),M;W$20,M;s	M,H;E(H),H;B	64(F),M;k	M,H;y	aa;B	56(F),M;AD$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty3(SB),M;k	D,M;V	a9;B(H),M;B	F,D;B	H,F;q$-24;R	M;q$24
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H
A	l1+12(FP),G
B	D,F;a3:A	60a,M;A(H)(M*1),K;L	K,K;Z	a6;A	K,M;A(H)(M*1),M;W$20,M;s	M,H;E(H),H;B	64(F),M;k	M,H;y	a8;B	56(F),M;AD$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty3(SB),M;k	D,M;V	a7;B(H),M;B	F,D;B	H,F;q$-24;R	M;q$24
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:
d
a5:B	H,F;a6:A	68a,D;A	D,80(F)
d
a7:B	M,K;B	Ty5(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	M,K;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:U	ab

TEXT ·Fn33111(SB),$104-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	96(D),O;A	F,J;j	O,F;I	F,$65536;Ac	af
A	M,l2+16(FP)
B	32(D),F;C-48(J),O;A	O,80(D);C	16(K),O;Q(F)(O*1),O;L	O,O;Z	a2;I	O,$1;Z	a1;I	O,$2;Z	a0;R Hp32(SB);U	al;a0:C	40(K),O;A(O)(F*1),O;W$4,O;A(F)(O*1),F;L	F,F;A$9844351,O;t	F,O;U	a4;a1:C	31(K),F;U	a3;a2:A$9844351,F;a3:A	F,O;a4:
B	D,m+0(FP)
A	J,84a;C-36(J),K;A	O,G;X	M,M;A	M,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn34401(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	ac;A	D,76a;A	D,K;X	G,G
A	l2+16(FP),M
B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn33112(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ac;A	D,80a;L	D,D;V	a5;B	32(F),G
A	l2+16(FP),H
A	H,M;A(M)(G*1),N;L	N,N;AI	a5;A$7,(G)(M*1);a5:B	F,D;A	76a,K;B D,(g);A K,8a;R ·gcasmFwdFn34397(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	ac;B	32(D),H
A	l2+16(FP),M
A	M,M;A(M)(H*1),N;L	N,N;AN	a6;A	80a,K;L	K,K;U	aa;a6:B	M,88a;A$20,K;B D,(g);A K,8a;R ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	ac;B	32(G),H;L	D,D;V	a8;B	88a,M;A(M)(H*1),N;L	N,N;AN	a7;A	80a,K;L	K,K;B	G,D;U	aa;a7:A$7,(H)(M*1);A	80a,K;L	K,K;B	G,D;U	aa;a8:C	12(D),M;A$0,(H)(M*1);C	4(D),M;B$0,(H)(M*1);C	16(D),M;A	80a,N;A	N,(H)(M*1);A	D,M;A$25874276,(H)(M*1);B	88a,M;A(M)(H*1),M;L	M,M;AI	a9;C	8(D),F;w(H)(F*1);U	ae;a9:E	25874280(H),H;B	64(G),M;k	M,H;y	ak;B	56(G),M;AD$4,H;B(H)(M*1),O;B	8(H)(M*1),F;B	Ty2(SB),K;k	O,K;V	aj;B(F),H;A	D,K;B	G,D;q$-40;R	H;q$40
B	m+0(FP),D
I	40(D),$0;V	ac;B	32(D),H;A	80a,K;L	K,K;aa:V	ab;B	D,G;X	D,D;U	ae;ab:A	K,M;A(H)(M*1),M;W$4,M;s	M,H;E(H),H;B	64(D),M;k	M,H;y	ai;B	56(D),M;AD$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),H;k	N,H;V	ah;B(F),G;q$-40;R	G;q$40
B	m+0(FP),G
I	40(G),$0;Z	ad;ac:X	D,D
A D,r0+24(FP)
d
ad:X	D,D;ae:A	84a,F;A	F,80(G)
A D,r0+24(FP)
d
af:R Hp32(SB);ag:AU	D,D;U	ag;ah:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ai:R	Tbnd(SB);aj:B	O,D;B	Ty5(SB),G;R	Tsig(SB);ak:R	Tbnd(SB);al:U	al

TEXT ·Fn33194(SB),$112-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	96(D),N;A	F,O;j	N,F;I	F,$65536;AP	a0;R Hp32(SB);U	ac;a0:
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	O,92a;C-48(O),F;A	F,80(D);A	G,K;A$25987672,G;A$25987892,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;A	D,80a
A	l2+16(FP),O
L	O,O;Z	a2;B	32(F),J;C	4(O),P;f(J)(P*1),T;AA$0,T;AC	a1;Q(J)(P*1),O;AA$0,O;AC	a2;AS$2,(J)(P*1);U	a2;a1:W$8,O;A(O)(J*1),O;AJ	T,T;A	T,Y;u$5,T;L	Y,Y;Aa	O,T;L	T,T;Z	a2;l$30,Y;AS	Y,(J)(P*1);a2:A	92a,K;W$-36,K;B	F,D;A$9844351,G;X	M,M;A	M,H;A	H,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn34401(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),H;A	80a,K;A	K,M;A(M)(H*1),M;W$44,M;s	M,H;E(H),H;B	64(F),M;k	M,H;y	ab;B	56(F),M;AD$4,H;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty8(SB),M;k	N,M;V	aa;A	D,88a;B(H),M;A	D,G;B	F,D;B	H,F;q$-40;R	M;q$40
B	m+0(FP),D
I	40(D),$0;V	a8;A	88a,K
A	l3+20(FP),G
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn33805(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),G
A	l3+20(FP),H
A	H,H;A(G)(H*1),G;L	G,G;AI	a3;A	D,84a;B	H,96a;B	F,D;A$64,K;B D,(g);A K,8a;R ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;L	D,D;V	a5;B	32(G),F;B	96a,H;A$7,(F)(H*1);A	84a,D;B	G,F;a3:L	D,D;V	a4;X	D,D;U	a7;a4:X	G,G;U	a6;a5:A	D,K;B	G,D;A	84a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn33365(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a8;A	D,G;A	84a,D;a6:A	G,76a;A	D,K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn34825(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;B	D,F;A	76a,D;a7:A	D,72a;B	F,D;A	88a,K;B D,(g);A K,8a;R ·gcasmFwdFn34397(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a9;a8:X	D,D
A D,r0+24(FP)
d
a9:A	92a,F;A	F,80(G);A	72a,D
A D,r0+24(FP)
d
aa:B	N,D;B	M,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn33355(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),H;A	96(D),O;A	H,J;j	O,H;I	H,$65536;AP	a0;R Hp32(SB);U	b7;a0:B	32(D),H;C-32(J),O;A	O,80(D);C-4(J),P;A	G,(H)(P*1);A	M,T;A(T)(H*1),Y;W$44,Y;s	Y,H;E(H),H;B	64(D),Y;k	Y,H;y	b6;B	56(D),Y;AD$4,H;B(H)(Y*1),c;B	8(H)(Y*1),F;B	Ty15(SB),H;k	c,H;V	b5
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
A	J,52a;A	O,28a;A	P,48a;B	T,64a;B(F),H;C-28(J),K;A	K,44a;A	M,G;A	N,M;R	H
B	m+0(FP),D
I	40(D),$0;V	aa;B	32(D),H;A	28a,G;A	G,N;A$0,(H)(N*1);A	52a,O;C-12(O),J;A(J)(H*1),P;L	P,P;AI	a1
A	l2+16(FP),K
A	44a,P;X	F,F;U	a9;a1:A	44a,P;A	P,T;A(T)(H*1),T;L	T,T;Z	a3
A	l2+16(FP),K
C	4(K),Y;A(H)(Y*1),Y;C	20(Y),c;A(c)(H*1),c;A	T,T;f(T)(H*1),T;I	c,T;AN	a2;C	4(Y),c;A(H)(c*1),c;W	c,T;U	a5;a2:C	12(Y),F;A(F)(H*1),F;W	F,T;j	c,T;U	a5;a3:
A	l2+16(FP),K
C	4(K),T;C-24(O),Y;A(Y)(H*1),Y;A(Y)(H*1),Y;A(H)(T*1),T;L	Y,Y;Ac	a4;C	4(T),c;A(H)(c*1),c;W	c,Y;A	T,F;A	Y,T;A	F,Y;U	a5;a4:C	12(T),c;l$2147483647,Y;W(H)(c*1),Y;A	T,F;A	Y,T;A	F,Y;a5:C-4(O),c;A	c,c;A	T,(H)(c*1);C-20(O),T;A(T)(H*1),T;L	T,T;Z	a7;A	T,T;f(T)(H*1),T;C	32(Y),c;A(c)(H*1),c;I	c,T;AI	a6;W$28,Y;j	c,T;W(H)(Y*1),T;a6:AF$1610612736,T;U	a8;a7:C-16(O),Y;A(Y)(H*1),Y;A(Y)(H*1),T;a8:C	12(K),Y;A	T,(H)(Y*1);A$1,F;a9:L	F,F;Z	ab;B	N,56a;A	J,40a;A	48a,T;A$1,F;U	ad;aa:
d
ab:A	O,80(D)
d
ac:w	F;A	28a,G;B	56a,N;ad:A(H)(T*1),Y;U	af;ae:A	28a,G;B	56a,N;A	c,Y;af:C	1(Y),c;A	Y,M;s	H,M;AB(M),M;Q	DIB,N;I	N,$32;V	ag;B	56a,N;A	c,Y;U	af;ag:C-14(M),G;I	G,$-6;AG	ae;I	N,$43;V	ah;A$1,G;U	ai;ah:I	N,$45;V	aj;X	G,G;ai:A	c,N;s	H,N;AB(N),M;U	ak;aj:A	Y,c;A$1,G;ak:C-48(M),N;I	N,$9;AG	al;C	1(c),Y;X	M,M;U	b4;al:X	M,M;am:L	G,G;Z	an;AT	M;an:I	M,$-2;AP	ao
A	l0+8(FP),Y
U	aq;ao:C	2(M),N
A	l0+8(FP),Y
C	8(Y),c;A(c)(H*1),c;I	c,N;AN	aq;C(M)(M*2),N;C	4(Y),c;A(H)(c*1),G;C(G)(N*4),Y;C	32(Y),Y;A	Y,Y;A(H)(Y*1),Y;C(G)(N*4),G;C	24(G),G;L	Y,Y;Z	ap
A	l0+8(FP),Y
U	aq;ap:A	G,Y;A	M,(H)(Y*1);B	64a,Y;A(H)(Y*1),G;W$16,G;s	G,H;E(H),H;B	64(D),G;k	G,H;y	b2;B	56(D),G;AD$4,H;B(H)(G*1),M;B	8(H)(G*1),H;B	Ty7(SB),Y;k	M,Y;V	b1;A	N,36a;A	c,32a;A	F,24a;B(H),N;A	28a,G
A	l4+24(FP),M
B	H,F;R	N
B	m+0(FP),H
I	40(H),$0;V	aa;B	32(H),N;A	32a,O;A(O)(N*1),O;A	36a,J;C(O)(J*4),P;C	32(P),P;A	P,P;A	D,(N)(P*1);B	56a,P;A(P)(N*1),T;C(O)(J*4),O;C	28(O),O;A	O,O;A	T,(N)(O*1);B	H,D;A	24a,F
A	l2+16(FP),K
A	52a,O;A	40a,J;A	44a,P;A	48a,T
A	l0+8(FP),Y
B	N,H;aq:L	F,F;AP	ar;X	G,G;U	b0;ar:A(H)(J*1),N;I	N,F;AI	as;X	G,G;U	b0;as:A	P,N;A(H)(N*1),N;L	N,N;Z	au;C	4(K),c;A(H)(c*1),c;C	20(c),G;A(H)(G*1),G;C(N)(F*2),N;A	N,N;f(H)(N*1),N;I	G,N;AN	at;C	4(c),G;A(H)(G*1),G;W	G,N;U	aw;at:C	12(c),M;A(H)(M*1),M;W	M,N;j	G,N;U	aw;au:C	4(K),N;C-24(O),c;A(H)(c*1),c;C(c)(F*4),c;A	c,c;A(H)(c*1),c;A(H)(N*1),N;L	c,c;Ac	av;C	4(N),G;A(H)(G*1),G;W	G,c;A	N,G;A	c,N;A	G,c;U	aw;av:C	12(N),G;l$2147483647,c;W(H)(G*1),c;A	N,G;A	c,N;A	G,c;aw:C-4(O),G;A	G,G;A	N,(H)(G*1);C-20(O),N;A(H)(N*1),N;L	N,N;Z	ay;C(N)(F*2),N;A	N,N;f(H)(N*1),N;C	32(c),G;A(H)(G*1),G;I	G,N;AI	ax;W$28,c;j	G,N;W(H)(c*1),N;ax:AF$1610612736,N;U	az;ay:C-16(O),c;A(H)(c*1),c;C(c)(F*4),c;A	c,c;A(H)(c*1),N;az:C	12(K),c;A	N,(H)(c*1);A$1,G;b0:L	G,G;V	ac;U	ab;b1:B	M,D;B	Y,K;B	Ty5(SB),G;R	Tsig(SB);b2:R	Tbnd(SB);b3:w	Y;A	c,M;b4:C(M)(M*1),c;C(c)(c*4),c;j	N,c;A	Y,N;s	H,N;AB(N),N;W$-48,N;I	N,$10;AE	b3;A	c,M;U	am;b5:B	c,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);b6:R	Tbnd(SB);b7:AU	D,D;U	b7

TEXT ·Fn33371(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-96(H),M;A	M,80(D);A	G,G;A(G)(F*1),F;L	F,F;AN	a0;X	G,G;U	a7;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,52a;B	G,64a;A$152,K;B D,(g);A K,8a;R ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;L	D,D;V	a1;B	64a,K;A$7,(F)(K*1);B	G,D;A	52a,H;X	G,G;U	a7;a1:C	24(D),N;B$0,(F)(N*1);C	20(D),N;n$0,(F)(N*1);C	12(D),N;B$4294967321,O;B	O,(F)(N*1);C	32(D),N;B$0,(F)(N*1);C	40(D),N;B$0,(F)(N*1);C	48(D),N;B$4785074604081152,O;B	O,(F)(N*1);C	8(D),N;C	52(D),O;A	O,(F)(N*1);C	4(D),N;A$26253776,(F)(N*1);A	D,N;A$26253720,(F)(N*1)
A	l0+8(FP),N
W$4,N;A(N)(F*1),N;C	16(N),O;A(O)(F*1),J;L	J,J;V	a2;A	52a,H;A	D,F;B	G,D;A	F,G;U	a7;a2:A	D,56a;A	52a,K;C-8(K),J;B$0,(F)(J*1);C-68(K),J;AS$2,(F)(J*1);C-76(K),J;A	D,(F)(J*1);C-84(K),J;B$0,(F)(J*1);C-72(K),J;A$26254004,(F)(J*1);B	64a,J;A(J)(F*1),P;L	P,P;AI	a3;C-84(K),H;A	H,J;A	N,(F)(J*1);C-4(K),J;A	J,60a;A	P,(F)(J*1);A(O)(F*1),O;C-80(K),J;A	O,(F)(J*1);A	N,N;A(N)(F*1),K;B	G,D;X	G,G;A$21405,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn35848(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	60a,F;A(F)(G*1),F;B	64a,H;A	F,(G)(H*1);B	D,G;A	52a,K;a3:W$-72,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;B	64a,F;A(F)(G*1),G;L	G,G;AI	a4;A	52a,H;A	56a,G;U	a7;a4:A	56a,K;B D,(g);A K,8a;R ·gcasmFwdFn35414(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:B	G,D;A	52a,H;X	G,G;a7:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn33456(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
AV	AL,(D);I	G,K;Z	a1;L	M,M;AN	a0
B	D,m+0(FP)
B	32(D),F;A	M,H;z$6,M;A	M,64a;w	H;U	a4;a0:A$1,D;U	a2;a1:A$1,D;a2:
A D,r0+24(FP)
d
a3:W$-64,K;W$-64,G;a4:C(K)(M*1),N;C-60(N),N;A	N,N;f(N)(F*1),N;AA$0,N;AC	a5;C(G)(M*1),N;C-60(N),N;A	N,N;f(F)(N*1),N;AA$0,N;AE	a6;U	a7;a5:C(G)(M*1),O;C-60(O),O;A	O,O;f(F)(O*1),O;AA$0,O;AE	ab;C(K)(M*1),J;C-56(J),J;A	J,J;A(J)(F*1),J;C(G)(M*1),P;C-56(P),P;A	P,P;A(P)(F*1),P;AJ	N,N;A	N,T;u$5,N;AJ	O,O;A	O,Y;u$5,O;L	T,T;Aa	J,N;L	Y,Y;Aa	P,O;I	O,N;V	aa;A	K,60a;A	H,56a;A	G,68a;C(G)(M*1),H;C-48(H),H;A	H,H;A(H)(F*1),H;C(K)(M*1),O;C-48(O),O;A	O,O;A(O)(F*1),O;C(K)(M*1),J;C-60(J),J;A	J,J;f(J)(F*1),F;W	N,N;C(G)(M*1),J;C-58(J),J;C(K)(M*1),P;C-58(P),P;L$2,Y;t	J,H;L$2,F;t	P,O;A	O,K;A	H,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn37983(SB);E 24a,D;L	D,D;V	a9
B	m+0(FP),D
B	32(D),F;A	68a,G;A	60a,K;A	56a,H;A	64a,M;a6:AH	H;I	H,$1;AI	a3;U	a8;a7:X	D,D
A D,r0+24(FP)
d
a8:A$1,D;U	a2;a9:X	D,D;U	a2;aa:X	D,D;U	a2;ab:X	D,D;U	a2

TEXT ·Fn33549(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	4(G),H;f(H)(F*1),M;s	F,H;AA$0,M;AC	a0;X	N,N;U	bh;a0:C	8(G),N;A(N)(F*1),N;AJ	M,M;A	M,O;u$5,M;L	O,O;Aa	N,M;L	M,M;V	a1;X	N,N;U	bh;a1:C	8(K),M;A(M)(F*1),M;C	4(K),O;A(F)(O*1),O;I	O,M;V	a2;X	N,N;U	bh;a2:A	K,J;A(F)(J*1),J;C	8(J),P;A(P)(F*1),P;C	4(J),T;s	F,T;AJ(T),T;A	T,Y;u$5,T;L	Y,Y;Aa	P,T;I	O,T;AE	a3;A$65535,D;U	a6;a3:C	16(J),P;A(P)(F*1),P;AA$1,Y;AC	a4;C	6(J),c;U	a5;a4:A	P,c;a5:C(c)(O*2),c;A	c,c;f(c)(F*1),c;A	c,D;l$64512,c;I	c,$55296;V	a6;C	1(O),c;I	M,c;AI	a7;a6:A	D,M;l$63488,D;I	D,$55296;V	ac;A$-1,M;U	ac;a7:I	O,T;AE	a8;A$65535,J;U	ab;a8:AA$1,Y;AC	a9;C	6(J),P;a9:C(P)(O*2),M;A	M,M;f(M)(F*1),M;A	M,J;l$63488,M;I	M,$55296;V	ab;AA$10,J;AE	aa;I	T,c;Z	ab;C(P)(O*2),M;C	2(M),M;A	M,M;f(M)(F*1),M;A	M,O;l$64512,M;I	M,$56320;V	ab;z$10,J;C(O)(J*1),M;C-56613888(M),M;U	ac;aa:L	O,O;AN	ab;C(P)(O*2),M;C-2(M),M;A	M,M;f(M)(F*1),M;A	M,O;l$64512,M;I	M,$55296;V	ab;z$10,O;C(J)(O*1),M;C-56613888(M),M;A	M,J;ab:A	J,M;ac:AJ(H),H;A	H,O;u$5,H;L	O,O;Aa	N,H;L	H,H;V	ad;A$65535,J;U	af;ad:C	16(G),N;A(N)(F*1),N;AA$1,O;AC	ae;C	6(G),N;ae:A	N,O;f(O)(F*1),O;A	O,J;l$63488,O;I	O,$55296;V	af;AA$10,J;AE	af;I	H,$1;Z	af;C	2(N),H;A	H,H;f(H)(F*1),H;A	H,N;l$64512,H;I	H,$56320;V	af;z$10,J;C(N)(J*1),H;C-56613888(H),H;U	ag;af:A	J,H;ag:I	H,M;AR	R8B;Q	R8B,N;Z	bh;W$12,K;Q(K)(F*1),K;AA$0,K;AC	bh;I	M,$55295;AG	ah;A	M,K;u$4,M;l$268435454,M;B	·_consts+1752(SB),N;W	N,M;f(M)(F*1),M;A	K,N;l$31,K;C(K)(M*4),K;A	N,O;U	an;ah:I	M,$65535;AG	ak;I	M,$56320;AC	ai;A$640,D;U	aj;ai:X	D,D;aj:A	M,N;u$4,M;l$268435454,M;W	D,M;B	·_consts+1752(SB),O;W	O,M;f(M)(F*1),M;A	N,O;l$31,N;C(N)(M*4),K;U	an;ak:I	M,$1114111;y	al;A	M,O;A$3596,K;U	an;al:I	M,$919551;y	am;A	M,O;A$13540,K;U	an;am:A	M,N;u$10,M;l$4194302,M;B	·_consts+1744(SB),O;W	O,M;f(M)(F*1),M;A	N,O;u$4,N;l$126,N;C(N)(M*2),M;B	·_consts+1752(SB),N;W	N,M;f(M)(F*1),M;A	O,N;l$31,O;C(O)(M*4),K;A	N,O;an:B	·_consts+1752(SB),M;C(M)(K*2),K;A	K,K;f(K)(F*1),K;AA$3,K;AE	ao;AA$1,K;AC	ay;AJ	K,K;AY$7,K;W	O,K;A	K,O;U	ay;ao:A	K,N;u$3,K;l$8190,K;B	·_consts+1760(SB),J;W	K,J;s	F,J;AJ(J),J;L	J,J;AP	aq;I	O,$73;V	ap;A$305,O;U	ay;ap:I	O,$304;Z	ax;aq:AA$9,J;AE	ay;l$2,N;L$16,J;A$0,P;t	N,P;L	P,P;V	au;AA$1,J;AE	ar;AA$0,J;AC	ay;X	D,D;U	as;ar:A$1,D;as:E	D,G;A$-1,N;z	G,N;E	N,N;NOTQ	N;l	J,N;f	N,N;B	·_consts+1768(SB),O;W	O,N;Q(N)(F*1),N;AA$8,J;AE	at;C(K)(N*2),N;C	26021906(N),N;A	N,N;f(N)(F*1),K;A	K,O;U	ay;at:C(K)(N*4),O;C	26021906(O),O;A	O,O;f(O)(F*1),O;C(K)(N*4),K;C	26021908(K),K;A	K,K;f(K)(F*1),K;z$16,O;AF	O,K;A	K,O;U	ay;au:A	J,N;l$15,J;B	·_consts+1768(SB),P;W	P,J;Q(J)(F*1),J;AA$8,N;AE	av;C(K)(J*2),K;C	26021906(K),K;A	K,K;f(K)(F*1),K;U	aw;av:C(K)(J*4),P;C	26021906(P),P;A	P,P;f(P)(F*1),P;C(K)(J*4),J;C	26021908(J),J;A	J,J;f(J)(F*1),K;z$16,P;AF	P,K;aw:A	K,J;AT	K;L$1024,N;t	K,J;W	J,O;U	ay;ax:A$105,O;ay:I	H,$55295;AG	az;A	H,K;u$4,H;l$268435454,H;W	M,H;f(H)(F*1),H;A	K,N;l$31,K;C(K)(H*4),K;A	N,J;U	b5;az:I	H,$65535;AG	b2;I	H,$56320;AC	b0;A$640,D;U	b1;b0:X	D,D;b1:A	H,N;u$4,H;l$268435454,H;W	D,H;W	M,H;f(H)(F*1),H;A	N,J;l$31,N;C(N)(H*4),K;U	b5;b2:I	H,$1114111;y	b3;A	H,J;A$3596,K;U	b5;b3:I	H,$919551;y	b4;A	H,J;A$13540,K;U	b5;b4:A	H,N;u$10,H;l$4194302,H;B	·_consts+1744(SB),J;W	J,H;f(H)(F*1),H;A	N,J;u$4,N;l$126,N;C(N)(H*2),H;W	M,H;f(H)(F*1),H;A	J,N;l$31,J;C(J)(H*4),K;A	N,J;b5:C(M)(K*2),K;A	K,K;f(K)(F*1),K;AA$3,K;AE	b6;AA$1,K;AC	bg;AJ	K,G;AY$7,G;W	J,G;A	G,J;U	bg;b6:A	K,H;u$3,K;l$8190,K;B	·_consts+1760(SB),M;W	K,M;s	F,M;AJ(M),M;L	M,M;AP	b8;I	J,$73;V	b7;A$305,J;U	bg;b7:I	J,$304;Z	bf;b8:AA$9,M;AE	bg;l$2,H;L$16,M;A$0,N;t	H,N;L	N,N;V	bc;AA$1,M;AE	b9;AA$0,M;AC	bg;X	D,D;U	ba;b9:A$1,D;ba:E	D,G;A$-1,H;z	G,H;E	H,H;NOTQ	H;l	M,H;f	H,H;B	·_consts+1768(SB),N;W	N,H;Q(H)(F*1),H;AA$8,M;AE	bb;C(K)(H*2),K;C	26021906(K),K;A	K,K;f(K)(F*1),G;A	G,J;U	bg;bb:C(K)(H*4),G;C	26021906(G),G;A	G,G;f(G)(F*1),G;C(K)(H*4),K;C	26021908(K),K;A	K,K;f(K)(F*1),H;z$16,G;AF	G,H;A	H,J;U	bg;bc:A	M,G;l$15,M;B	·_consts+1768(SB),H;W	M,H;Q(H)(F*1),H;AA$8,G;AE	bd;C(K)(H*2),K;C	26021906(K),K;A	K,K;f(K)(F*1),F;U	be;bd:C(K)(H*4),M;C	26021906(M),M;A	M,M;f(M)(F*1),M;C(K)(H*4),K;C	26021908(K),K;A	K,K;f(K)(F*1),F;z$16,M;AF	M,F;be:A	F,K;AT	F;L$1024,G;t	F,K;W	K,J;U	bg;bf:A$105,J;bg:I	J,O;AR	CL;Q	CL,N;bh:A	N,D
A D,r0+16(FP)
d

TEXT ·Fn3355(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;j	H,F;I	F,$65536;AP	a0;R Hp32(SB);U	a7;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,76a;B	32(D),G;C-16(M),F;A	F,68a;A	F,80(D);C-4(M),F;A	F,72a;A$0,(G)(F*1);X	K,K;B D,(g);A K,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),N
C	28(N),O;A(O)(F*1),K;C	24(N),O;Q(F)(O*1),O;B	·_consts+80(SB),J;A(J)(F*1),J;A	76a,P;C-12(P),T;A	J,(F)(T*1);A	68a,H;A	H,J;W$-4,P;A	P,(F)(J*1);C	16(N),F;I	O,$8;A$0,G;AZ	F,G;A$9242667,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a4;B	32(F),G;A	72a,H;A(G)(H*1),H;A(H)(G*1),K;A	K,64a;W$-16,K;A	K,56a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),H;A	64a,G;C-8(G),N;A	N,N;A(N)(H*1),K;L	K,K;Z	a2;A	K,M;A(M)(H*1),M;W$48,M;s	M,H;E(H),H;B	64(D),M;k	M,H;y	a6;B	56(D),M;AD$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty8(SB),H;k	N,H;V	a5;W$-12,G;A	G,60a;B(F),H;q$-32;R	H;q$32
B	m+0(FP),H
I	40(H),$0;V	a3;B	32(H),F;B	·_consts+72(SB),M;A	60a,N;A	N,N;A(N)(F*1),O;A	O,(F)(M*1);A(F)(N*1),M;L	M,M;AI	a1
A	l1+12(FP),G
W$8,G;L	D,D;A$2,D;A$3,K;t	K,D;A	D,(F)(G*1);B	H,F;U	a4;a1:B	H,D;A	56a,K;A$9001414,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn3104(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);U	a4;a2:X	K,K;A$8684739,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:A	76a,D;A	D,80(F)
d
a5:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn33640(SB),$72-20
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;AP	a0;R Hp32(SB);U	ab;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);A	K,M;A$25886072,(H)(M*1);C	188(K),M;A(M)(H*1),M;L	M,M;Z	a1;A	M,N;A(N)(H*1),N;W$4,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	aa;B	56(D),N;AD$4,H;B(H)(N*1),O;B	8(H)(N*1),F;B	Ty2(SB),H;k	O,H;V	a9;B(F),G;A	M,K;q$-24;R	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H
A	l0+8(FP),K
a1:C	40(K),M;A(M)(H*1),M;L	M,M;Z	a2;A	M,N;A(H)(N*1),N;W$4,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	a8;B	56(D),N;AD$4,H;B(H)(N*1),O;B	8(H)(N*1),F;B	Ty2(SB),H;k	O,H;V	a7;B(F),G;A	M,K;q$-24;R	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H
A	l0+8(FP),K
a2:C	44(K),G;A(G)(H*1),K;B D,(g);A K,8a;R ·gcasmFwdFn35245(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G
A	l0+8(FP),F
W$48,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn35245(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G
A	l0+8(FP),F
W$236,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),K
W$200,K;B D,(g);A K,8a;R ·gcasmFwdFn33685(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G
A	l0+8(FP),K
C	196(K),F;A(F)(G*1),H;L	H,H;Z	a3;A	F,52a;A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn35245(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;A	52a,F;A$0,(G)(F*1)
A	l0+8(FP),K
a3:C	192(K),F;A	F,F;A(G)(F*1),H;L	H,H;Z	a4;B	F,56a;U	a6;a4:W$120,K;B D,(g);A K,8a;R ·gcasmFwdFn34827(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),K
W$52,K;B D,(g);A K,8a;R ·gcasmFwdFn34827(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5
A	l0+8(FP),K
W$4,K;B D,(g);A K,8a;R ·gcasmFwdFn34397(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;W$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
d
a5:X	D,D
A D,r0+16(FP)
d
a6:A	H,F;A(G)(F*1),G;A	G,48a;A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),G;B	56a,F;A	48a,H;A	H,(G)(F*1);L	H,H;V	a6
A	l0+8(FP),K
U	a4;a7:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:U	ab

TEXT ·Fn3366(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),G;A	80(D),F;A	F,60a;C-32(F),H;A	H,68a;A	H,80(D);W$-12,F;A	F,76a;A$0,(G)(F*1);X	K,K;B D,(g);A K,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F
A	l0+8(FP),N
C	28(N),O;A(O)(F*1),K;C	24(N),O;A	O,72a;Q(O)(F*1),O;B	·_consts+80(SB),J;A(J)(F*1),J;A	60a,P;C-28(P),T;A	J,(F)(T*1);A	68a,H;A	H,J;C-12(P),T;A	T,(F)(J*1);C-24(P),J;W$-8,P;A	P,(F)(J*1);C	16(N),F;I	O,$8;A$0,G;AZ	F,G;A$8805101,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a4;B	32(F),H;A	60a,N;C-8(N),O;B(H)(O*1),J;k	J,$2;AE	a0;A	72a,N;Q(N)(H*1),H;I	H,$8;A$2,K;A$1,H;AZ	H,K;B	F,D;A$9183956,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	a4;a0:A	O,72a;A	76a,G;A(H)(G*1),G;A(G)(H*1),K;A	K,64a;W$-16,K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	64a,H;W$-8,H;A	H,H;A(H)(F*1),H;L	H,H;Z	a2;A	72a,G;A(G)(F*1),G;I	G,$1;AG	a1;C	140(H),K;Q(K)(F*1),H;l$31,H;z$5,G;AF	G,H;n	SIB,(F)(K*1);a1:
A	l1+12(FP),G
W$8,G;A$3,(F)(G*1);B	D,F;U	a4;a2:X	K,K;A$8684739,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:A	60a,D;A	D,80(F)
d

TEXT ·Fn33678(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	N,O;A(O)(F*1),F;L	F,F;AI	a5
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
B	O,72a;A$76,K;B D,(g);A K,8a;R ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),F;L	D,D;V	a0;B	72a,D;A(D)(F*1),G;L	G,G;AI	a5;A$7,(F)(D*1)
d
a0:A	D,64a;C	8(D),H;AS$2,(F)(H*1);C	68(D),H
A	l2+16(FP),N
A	N,(F)(H*1);A	D,H
A	l1+12(FP),N
A	N,(F)(H*1);C	4(D),H;A$26254004,(F)(H*1);C	4(D),K;A	K,60a;B	G,D
A	l3+20(FP),G
X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn35515(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),F;A	64a,G;C	72(G),H;n$0,(F)(H*1);B	72a,H;A(H)(F*1),N;L	N,N;AI	a4
A	l0+8(FP),N
W$4,N;A(N)(F*1),F;L	F,F;V	a2;A	N,68a;A$24,K;B D,(g);A K,8a;R ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;L	D,D;V	a1;B	32(G),F;B	72a,H;A$7,(F)(H*1);A	68a,H;A$0,(F)(H*1);B	G,D;U	a4;a1:A	D,K;X	M,M
A	l4+24(FP),H
B	G,D;A$21795,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn35873(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),H;A	68a,N;A	D,(H)(N*1);B	72a,O;A(O)(H*1),O;L	O,O;AI	a3;A	64a,G;A	D,F
B	m+0(FP),D
a2:A	F,K
A	l4+24(FP),M
B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn35879(SB)
B	m+0(FP),F
I	40(F),$0;V	a6
d
a3:A	D,M;A(M)(H*1),M;W$4,M;s	M,H;E(H),H;B	64(F),M;k	M,H;y	a8;B	56(F),M;AD$4,H;B(M)(H*1),O;B	8(M)(H*1),H;B	Ty2(SB),K;k	O,K;V	a7;B(H),G;A	D,K;B	F,D;B	H,F;q$-32;R	G;q$32
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),G;A	68a,F;A$0,(G)(F*1);a4:A	60a,K;B D,(g);A K,8a;R ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a6;A	64a,K;B D,(g);A K,8a;R ·gcasmFwdFn33742(SB)
B	m+0(FP),G
I	40(G),$0;V	a6;a5:
d
a6:
d
a7:B	O,D;B	Ty5(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);AU	D,D

TEXT ·Fn33688(SB),$96-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
AV	AL,(D);A	G,K;B D,(g);A K,8a;R ·gcasmFwdFn35554(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a1;B	32(G),F
A	l2+16(FP),H
A	H,M;A(F)(M*1),N;L	N,N;AN	a0;A$25886564,D;U	a2;a0:A	D,60a;B	M,80a
A	l0+8(FP),H
W$4,H;A	H,68a;A(H)(F*1),K;A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35250(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a1;L	D,D;V	a2;B	32(F),N;A	60a,O;X	D,D;U	a4;a1:X	D,D
A D,r0+24(FP)
d
a2:
A D,r0+24(FP)
d
a3:W$2,D;a4:C(D)(O*1),J;A	J,J;f(N)(J*1),J;L	J,J;V	a3;AY$1,D
A	l0+8(FP),J
A	J,J;A(J)(N*1),P;C	4(P),T;A(T)(N*1),T;C-2000(T),Y;AT	Y;I	Y,D;AI	a6;I	D,$2000;Ac	a5;B	80a,G;A$5,(N)(G*1);A$25886564,D;U	a2;a5:A	D,56a;B	J,72a;A	P,52a;B	F,D;A$4008,K;B D,(g);A K,8a;R ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a1;B	32(G),F;L	D,D;Z	a7;B	72a,N;A	D,(F)(N*1);C	4(D),O;A$0,(F)(O*1);A	D,O;A	52a,J;A	J,(F)(O*1);A	60a,O;B	N,J;A	D,P;X	T,T;B	F,N;A	56a,D;B	G,F;a6:C(P)(T*2),Y;C(P)(T*2),M;C	8(M),M;X	G,G;U	a9;a7:B	80a,G;A$7,(F)(G*1);B	72a,G;A$0,(F)(G*1);A$25886564,D;U	a2;a8:W$2,G;a9:C(G)(O*1),P;A	P,P;f(N)(P*1),P;C(G)(Y*1),T;C	8(T),T;A	T,T;AS	P,(N)(T*1);L	P,P;V	a8;A	M,64a;A(N)(J*1),O;W$4,O;A(N)(O*1),J;C(D)(J*1),J;C	1(J),J;A	J,(N)(O*1);A	68a,O;A(N)(O*1),K;B	F,D;A	M,G
A	l2+16(FP),H
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn35252(SB)
B	m+0(FP),F
I	40(F),$0;V	a1;A	64a,D;U	a2

TEXT ·Fn33720(SB),$104-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),O;C-16(O),J;A	J,80(D);A	G,J;A(J)(F*1),P;L	P,P;AI	a1;C-4(O),P;A$-1,(F)(P*1);C	48(K),T;A(T)(F*1),Y;C-4(O),c;A	c,c;A(c)(F*1),H;C	1(H),M;C	28(Y),N;A(N)(F*1),N;I	N,M;AI	a0;X	Y,Y;U	a5;a0:A	Y,Y;C(H)(H*2),H;z$2,H;W(F)(Y*1),H;C	12(H),Y;U	a3;a1:A	O,80(D)
d
a2:W$12,Y;A	H,M;a3:A	Y,H;A(H)(F*1),H;L	H,H;AP	a4;C	1(M),H;I	N,H;AI	a2;X	Y,Y;U	a5;a4:A	M,(F)(c*1);a5:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	O,68a;B	J,88a;B	c,80a;L	Y,Y;Z	a6;A	P,76a;A	T,72a;U	al;a6:A$-1,(F)(P*1);C	44(K),P;A(P)(F*1),T;A(F)(c*1),Y;C	1(Y),H;C	28(T),M;A(F)(M*1),M;I	M,H;AI	a7;X	T,T;U	ab;a7:A	T,T;C(Y)(Y*2),Y;z$2,Y;W(F)(T*1),Y;C	12(Y),T;U	a9;a8:W$12,T;A	Y,H;a9:A	T,Y;A(F)(Y*1),Y;L	Y,Y;AP	aa;C	1(H),Y;I	M,Y;AI	a8;X	T,T;U	ab;aa:A	H,(F)(c*1);ab:L	T,T;Z	a1;A	P,76a;ac:C	4(T),Y;A(Y)(F*1),Y;I	Y,$25886724;Z	ad;C	8(T),O;A(F)(O*1),M;C	56(K),H;A	Y,K;A	G,N;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn33722(SB)
B	m+0(FP),D
I	40(D),$0;V	ak;B	32(D),F;B	88a,O;A(O)(F*1),J;L	J,J;AI	aj
A	l1+12(FP),G
A	l0+8(FP),K
A	68a,O;B	88a,J;A	76a,P;B	80a,c;ad:A(F)(P*1),T;A(F)(c*1),Y;C	1(Y),H;C	28(T),M;A(F)(M*1),M;I	M,H;AI	ae;X	T,T;U	ai;ae:A	T,T;C(Y)(Y*2),Y;z$2,Y;W(F)(T*1),Y;C	12(Y),T;U	ag;af:W$12,T;A	Y,H;ag:A	T,Y;A(F)(Y*1),Y;L	Y,Y;AP	ah;C	1(H),Y;I	M,Y;AI	af;X	T,T;U	ai;ah:A	H,(F)(c*1);ai:L	T,T;V	ac;U	a1;aj:A	68a,O;U	a1;ak:
d
al:C	4(Y),H;A(H)(F*1),H;I	H,$25886724;Z	am;C	8(Y),O;A(F)(O*1),F;C	56(K),O;A	H,K;X	M,M;A	O,H;A	G,N;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn33722(SB)
B	m+0(FP),D
I	40(D),$0;V	ak;B	32(D),F;B	88a,O;A(O)(F*1),J;L	J,J;AI	as
A	l1+12(FP),G
A	l0+8(FP),K
A	68a,O;B	88a,J;A	76a,P;A	72a,T;B	80a,c;am:A(F)(T*1),Y;A(F)(c*1),H;C	1(H),M;C	28(Y),N;A(F)(N*1),N;I	N,M;AI	an;X	Y,Y;U	ar;an:A	Y,Y;C(H)(H*2),H;z$2,H;W(F)(Y*1),H;C	12(H),Y;U	ap;ao:W$12,Y;A	H,M;ap:A	Y,H;A(F)(H*1),H;L	H,H;AP	aq;C	1(M),H;I	N,H;AI	ao;X	Y,Y;U	ar;aq:A	M,(F)(c*1);ar:L	Y,Y;V	al;U	a6;as:A	68a,O;U	a1

TEXT ·Fn33837(SB),$48-20
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;AP	a0;R Hp32(SB);U	ac;a0:B	32(D),H;C-32(N),M;A	M,80(D);C	380(K),M;A(M)(H*1),N;I	N,$2;AI	a3;C	376(K),N;A(N)(H*1),O;C	44(O),J;s	J,H;E(H),H;B	64(D),J;k	J,H;y	ab;B	56(D),J;AD$4,H;B(H)(J*1),P;B	8(H)(J*1),F;B	Ty4(SB),H;k	P,H;V	aa
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,36a;A	N,32a;B(F),G;A	O,K;R	G
B	m+0(FP),G
I	40(G),$0;V	a2;A	D,H;l$-1024,D;B	32(G),M;I	D,$56320;V	a1;A	36a,F;A(F)(M*1),F;I	F,$2;V	a7
A	l0+8(FP),F
W$388,F;w(M)(F*1);U	a7;a1:L	H,H;Ac	a7;A	32a,N;A(N)(M*1),K;C	48(K),N;s	N,M;E(M),M;B	64(G),N;k	N,M;y	a9;B	56(G),N;AD$4,M;B(M)(N*1),D;B	8(M)(N*1),F;B	Ty4(SB),M;k	D,M;V	a8;A	H,28a;B(F),H;B	G,D;R	H
B	m+0(FP),G
I	40(G),$0;V	a2;A	28a,H;U	a7;a2:X	D,D
A D,r0+16(FP)
d
a3:C	388(K),G;A(G)(H*1),F;C	408(K),M;A(M)(H*1),M;C	404(K),N;s	H,N;AJ(N),N;A	N,O;u$5,N;L	O,O;Aa	M,N;I	F,N;AE	a4;B	D,G;A$65535,H;U	a7;a4:C	416(K),M;A(M)(H*1),M;AA$1,O;AC	a5;C	406(K),M;a5:C(M)(F*2),K;A	K,K;f(H)(K*1),K;A	K,M;l$64512,K;I	K,$56320;Z	a6;B	D,G;A	M,H;U	a7;a6:w	F;A	F,(H)(G*1);B	D,G;A	M,H;a7:W$32,80(G);f	H,D
A D,r0+16(FP)
d
a8:B	M,K;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:B	P,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:AU	D,D;U	ac

TEXT ·Fn34221(SB),$64-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;C-16(N),O;B	32(D),J;A	O,80(D);I	G,$127;AG	a0;C-4(N),O;n	CL,(J)(O*1);A$1,O;U	a5;a0:I	G,$2047;AG	a1;A	G,O;u$6,G;AF$192,G;C-4(N),P;n	CL,(J)(P*1);A$1,F;U	a4;a1:I	G,$65535;AG	a2;A	G,O;u$12,G;C-3(N),P;AF$-32,G;A$2,F;U	a3;a2:A	G,O;u$12,O;l$63,O;AF$128,O;C-3(N),T;n	R9B,(J)(T*1);A	G,O;u$18,O;C-2(N),P;AF$-16,O;A$3,F;A	O,T;A	G,O;A	T,G;a3:A	O,T;u$6,O;l$63,O;AF$128,O;A	P,P;n	R9B,(J)(P*1);C-4(N),O;n	CL,(J)(O*1);A	T,O;a4:l$63,O;AF$128,O;C(F)(N*1),P;C-4(P),P;A	P,P;n	R9B,(J)(P*1);C	1(F),O;a5:
B	D,m+0(FP)
A	N,48a;L	H,H;Z	a6
A	M,l2+16(FP)
A	O,52a;A	K,G;A	O,M;A	H,K;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn34293(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),J
A	l2+16(FP),M
A	48a,N;A	52a,O;a6:A	M,H;A(J)(H*1),H;W$8,H;s	J,H;E(H),H;B	64(D),J;k	J,H;y	a9;B	56(D),J;AD$4,H;B(J)(H*1),P;B	8(J)(H*1),F;B	Ty15(SB),K;k	P,K;V	a8;B(F),H;C-4(N),G;A	M,K;A	O,M;q$-24;R	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a7;A	48a,D;A	D,80(H)
d
a7:
d
a8:B	P,D;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);AU	D,D

TEXT ·Fn34251(SB),$104-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	24(K),N;A(N)(F*1),O;L	O,O;Z	a0
A	K,l0+8(FP)
C	12(K),J;A(J)(F*1),J;C(J)(G*8),J;A	J,J;C	8(K),P;A(F)(P*1),P;C	32(K),T;A(T)(F*1),Y;W	H,Y;C	28(K),c;A(c)(F*1),G;A(J)(F*1),J;A(P)(F*1),P;I	G,Y;Ac	a2;U	a1;a0:C	32(K),G;A(F)(G*1),D
A D,r0+24(FP)
d
a1:A	Y,(F)(T*1);L	H,H;Z	a0;B	F,88a;A	J,F;AY$31,J;j	Y,G;C(G)(O*1),K;X	J,F;j	J,F;W	P,F;C(M)(F*1),G;C	1(G),G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
A	l0+8(FP),K
B	88a,F;U	a0;a2:W	G,G;I	G,Y;AN	a2
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,84a;A	J,64a;A	P,52a;A	T,80a;A	Y,72a;A	c,76a;A	G,60a;A	G,K;B D,(g);A K,8a;R ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a5;B	32(G),F;L	D,D;Z	a4;A	D,68a;A	80a,H;A(H)(F*1),M;A	84a,N;A(F)(N*1),K;L	M,M;Z	a3;A	K,56a;A	76a,H;A(H)(F*1),F;A	60a,H;j	M,H;W	D,H;j	M,F;W	K,F;B	G,D;A	H,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
B	m+0(FP),G
A	56a,K;a3:B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F;A	76a,N;A	60a,G;A	G,(F)(N*1);A	84a,N;A	68a,O;A	O,(F)(N*1)
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	64a,J;A	52a,P;A	80a,T;A	72a,Y;U	a1;a4:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:X	D,D
A D,r0+24(FP)
d
a6:B	32(G),G;A	84a,F;B$0,(G)(F*1);A	80a,F;A(F)(G*1),D
A D,r0+24(FP)
d

TEXT ·Fn34362(SB),$144-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),O;C-80(O),J;A	J,80(D);A	N,P;A(P)(F*1),T;L	T,T;AN	a0;A	O,T;X	G,G;U	ab;a0:L	H,H;Ac	aa;L	M,M;V	a1;L	H,H;V	aa;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	O,108a;A	J,116a;B	P,128a;L	K,K;V	a2;B D,(g);R ·gcasmFwdFn34392(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F;A	108a,O;A	D,K;B	G,D;a2:C-4(O),G;A	G,124a;A$0,(F)(G*1);C-68(O),G;A	G,120a;A	K,(F)(G*1);B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	108a,K;C-64(K),H;A	D,(F)(H*1);A	120a,H;B(F)(H*1),H;A	116a,M;A	M,N;B	H,(F)(N*1);C-60(K),F;C-4(K),H;B	G,D;A	F,K;A	M,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn35305(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),F;A	124a,T;A(T)(F*1),T;L	T,T;AN	a3;B	128a,G;A$1,(F)(G*1);A	108a,T;X	G,G;U	a8;a3:A	108a,T;C-8(T),Y;A(Y)(F*1),Y;L	Y,Y;V	a7
A	l4+24(FP),G
L	G,G;Z	a6;B	128a,G;A(G)(F*1),H;L	H,H;AI	a6
A	l3+20(FP),M
L	M,M;AN	a4
A	l2+16(FP),M
A	M,M;AS$0,(F)(M*1);I	H,$-124;V	a6;X	K,K;U	a5;a4:A$-124,K;a5:A	K,(F)(G*1);a6:X	G,G;U	a8;a7:W$-60,T;A(T)(F*1),O
A	l4+24(FP),F
A	F,56a;A$8745638,K
A	l1+12(FP),G
A$25896572,M;X	H,H;A	O,N
A	l2+16(FP),J
A	l3+20(FP),P
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;A P,36a;A 56a,T;A T,40a;R ·gcasmFwdFn34361(SB);E 48a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),G;A	108a,T;B	G,F;A	D,G
B	m+0(FP),D
a8:C-52(T),H;Q(F)(H*1),H;L	H,H;Z	ab;A	G,112a;C-60(T),G;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	G,D;A	108a,T;A	112a,G;U	ab;a9:X	D,D
A D,r0+32(FP)
d
aa:A$1,(F)(P*1);A	O,T;X	G,G;ab:A	T,80(D);A	G,D
A D,r0+32(FP)
d

TEXT ·Fn34363(SB),$144-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),O;C-80(O),J;A	J,80(D);A	N,P;A(P)(F*1),T;L	T,T;AN	a0;A	O,T;X	G,G;U	ab;a0:L	H,H;Ac	aa;L	M,M;V	a1;L	H,H;V	aa;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	O,108a;A	J,116a;B	P,128a;L	K,K;V	a2;B D,(g);R ·gcasmFwdFn34392(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F;A	108a,O;A	D,K;B	G,D;a2:C-4(O),G;A	G,124a;A$0,(F)(G*1);C-68(O),G;A	G,120a;A	K,(F)(G*1);B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	108a,K;C-64(K),H;A	D,(F)(H*1);A	120a,H;B(F)(H*1),H;A	116a,M;A	M,N;B	H,(F)(N*1);C-60(K),F;C-4(K),H;B	G,D;A	F,K;A	M,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn35306(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),F;A	124a,T;A(T)(F*1),T;L	T,T;AN	a3;B	128a,G;A$1,(F)(G*1);A	108a,T;X	G,G;U	a8;a3:A	108a,T;C-8(T),Y;A(Y)(F*1),Y;L	Y,Y;V	a7
A	l4+24(FP),G
L	G,G;Z	a6;B	128a,G;A(G)(F*1),H;L	H,H;AI	a6
A	l3+20(FP),M
L	M,M;AN	a4
A	l2+16(FP),M
A	M,M;AS$0,(F)(M*1);I	H,$-124;V	a6;X	K,K;U	a5;a4:A$-124,K;a5:A	K,(F)(G*1);a6:X	G,G;U	a8;a7:W$-60,T;A(T)(F*1),O
A	l4+24(FP),F
A	F,56a;A$8859707,K
A	l1+12(FP),G
A$25896582,M;X	H,H;A	O,N
A	l2+16(FP),J
A	l3+20(FP),P
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;A P,36a;A 56a,T;A T,40a;R ·gcasmFwdFn34361(SB);E 48a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),G;A	108a,T;B	G,F;A	D,G
B	m+0(FP),D
a8:C-52(T),H;Q(F)(H*1),H;L	H,H;Z	ab;A	G,112a;C-60(T),G;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	G,D;A	108a,T;A	112a,G;U	ab;a9:X	D,D
A D,r0+32(FP)
d
aa:A$1,(F)(P*1);A	O,T;X	G,G;ab:A	T,80(D);A	G,D
A D,r0+32(FP)
d

TEXT ·Fn34667(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;j	H,F;I	F,$65536;AP	a0;R Hp32(SB);U	ab;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,68a;B	32(D),G;C-16(M),F;A	F,80(D);C-4(M),F;A$0,(G)(F*1);C	240(K),F;A(F)(G*1),F;C	536(F),H;AS$0,(G)(H*1);C	24(F),H;A$0,(G)(H*1);C	20(F),H;A$0,(G)(H*1);C	16(F),H;A$0,(G)(H*1);W$8,F;B$0,(G)(F*1);C	244(K),F;A(F)(G*1),K;C	28(K),F;B$0,(G)(F*1);C	24(K),F;A$-1,(G)(F*1);C	36(K),F;B$0,(G)(F*1);W$4,K;B D,(g);A K,8a;R ·gcasmFwdFn24989(SB)
A	l0+8(FP),K
W$112,K;A	68a,M;W$-4,M
B	m+0(FP),D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn35803(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H
A	l1+12(FP),M
C	4(M),N;f(H)(N*1),N;AJ	N,O;L$17,N;Z	a1;X	N,N;U	a3;a1:AA$1,O;AC	a2;C	6(M),N;U	a3;a2:C	16(M),J;A(J)(H*1),N;a3:
A	l0+8(FP),K
C	264(K),J;A	68a,P;C-8(P),T;A	N,(H)(T*1);W$8,M;A(M)(H*1),M;A	O,N;u$5,O;C	272(K),Y;B$0,(H)(Y*1);C-8(P),Y;A	Y,Y;A(Y)(H*1),Y;C	284(K),c;A	Y,(H)(c*1);C	280(K),c;C	268(K),G;C-12(P),F;C	260(K),P;L	N,N;Aa	M,O;L	O,O;A$0,M;Af	O,M;L	Y,Y;A$0,N;t	M,N;A	N,(H)(c*1);A	N,(H)(G*1);A(T)(H*1),M;A	M,(H)(F*1);A(P)(H*1),M;I	M,J;Z	a4;L	M,M;Z	a4;A	M,N;A(N)(H*1),N;W$4,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	aa;B	56(D),N;AD$4,H;B(H)(N*1),O;B	8(H)(N*1),F;B	Ty2(SB),H;k	O,H;V	a9;A	J,60a;A	P,64a;B(F),G;A	M,K;q$-32;R	G;q$32
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H
A	l0+8(FP),K
A	60a,J;A	64a,P;a4:A	J,(H)(P*1);A	K,M;A(H)(M*1),M;W$40,M;s	M,H;E(H),H;B	64(D),M;k	M,H;y	a8;B	56(D),M;AD$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty4(SB),H;k	N,H;V	a7;B(F),G;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:
d
a6:A	68a,D;A	D,80(G)
d
a7:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:U	ab

TEXT ·Fn34695(SB),$48-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	8(K),H;A(H)(F*1),H;C(K)(H*4),M;C	24(M),M;A	M,N;A(N)(F*1),N;I	G,N;Ac	a3;C	12(K),O;A(O)(F*1),O;C(K)(O*4),J;C	24(J),J;A	J,P;A(P)(F*1),P;I	G,P;AI	a2;I	G,N;Z	a1;I	G,P;Z	a0;I	O,H;Z	a7
A	K,l0+8(FP)
A	G,l1+12(FP)
B	F,32a;U	a9;a0:C	20(K),G;A	O,(F)(G*1);U	a6;a1:C	20(K),G;A	H,(F)(G*1);U	a5;a2:X	D,D;U	a4;a3:X	D,D;a4:
A D,r0+16(FP)
d
a5:A	M,G;A(F)(G*1),G;W$16,K;A	G,(F)(K*1);A$1,D;U	a4;a6:A	J,M;U	a5;a7:C-1(H),G;l$127,G;C	20(K),H;A	G,(F)(H*1);C(K)(G*4),J;C	24(J),J;U	a6;a8:A	H,O;A	G,H;a9:A	H,28a;A	O,24a;C(H)(O*1),G;I	O,H;A$0,F;A$128,H;Aa	H,F;C(F)(G*1),D;A$2,K;A D,(g);A K,4a;R Hp169(SB);E 8a,D;A	D,G;l$127,D
A	l0+8(FP),F
C(F)(D*4),H;C	24(H),H;A	H,H;B	32a,M;A(M)(H*1),H
A	l1+12(FP),N
I	H,N;AN	aa;A	28a,G;U	ab;aa:w	G;l$127,G;I	H,N;ab:A	24a,H;Af	D,H;I	G,H;V	a8;A	F,K;A	G,H;B	M,F;U	a7

TEXT ·Fn34771(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AV	AL,(D);B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn34740(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;A	D,68a;B	32(F),H;C	68(D),M
A	l4+24(FP),N
A	N,(H)(M*1);A	D,M;A$25987840,(H)(M*1);C	72(D),K;B	F,D
A	l2+16(FP),G
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35514(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;A	D,64a;B	32(F),G;A	68a,K;C	204(K),H;AS$2,(G)(H*1);C	200(K),H;A$26254004,(G)(H*1);C	140(K),H;AS$2,(G)(H*1);C	136(K),H;A$26254004,(G)(H*1);W$136,K;A	K,60a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn35503(SB)
B	m+0(FP),D
I	40(D),$0;V	a5
A	l3+20(FP),G
L	G,G;V	a0;A	68a,K;U	a4;a0:B	32(D),F;A	68a,K;C	80(K),H;A(H)(F*1),H;C	76(K),N;s	F,N;AJ(N),N;A	N,O;u$5,N;L	O,O;Aa	H,N;L	N,N;Z	a4;C	4(G),H;s	F,H;AJ(H),H;AA$0,O;AC	a1;AA$0,H;AC	a3;U	a4;a1:AA$0,H;AE	a3;C	8(G),O;A(O)(F*1),O;A	H,J;u$5,H;L	J,J;Aa	O,H;I	H,N;V	a3;C	16(G),H;A(H)(F*1),H;A	64a,O;C	16(O),P;A(P)(F*1),K;C	4(O),P;f(F)(P*1),F;C(N)(N*1),M;C	6(G),N;W$6,O;L$2,J;t	N,H;L$2,F;t	O,K;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn37983(SB);E 24a,D;L	D,D;V	a2
B	m+0(FP),D
A	68a,K;U	a4;a2:
B	m+0(FP),D
A	l3+20(FP),G
a3:A	60a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35527(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a5;A	68a,K;a4:W$200,K;A	64a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35527(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:
d
a6:
d

TEXT ·Fn34833(SB),$96-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),F;A	F,60a;C-16(F),O;B	32(D),J;A	O,80(D);L	N,N;AI	a0;A	N,O;U	a1;a0:A	N,O;z$2,N;L	N,N;Z	a1
A	K,l0+8(FP)
B	J,80a;A	H,K;A$255,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	60a,F
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),O
B	80a,J;a1:L	M,M;V	a2;A$-1,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn35505(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a4;U	a3;a2:A	G,F;f(F)(J*1),F;Ag	F;C(F)(M*1),G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn35505(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3
A	l2+16(FP),N
I	N,$2;Ac	a4;A	D,72a;B	32(F),O
A	l3+20(FP),J
A	l4+24(FP),P
A	l1+12(FP),T
A$1,G;U	a6;a3:
d
a4:A	60a,D;A	D,80(F)
d
a5:A	Y,G;a6:C(T)(G*2),Y;A	Y,Y;f(O)(Y*1),H;I	H,$257;AC	a8;I	P,H;AN	a7;C	8(D),Y;A(O)(Y*1),Y;C	4(D),c;s	O,c;AJ(c),c;A	c,K;u$5,c;C(J)(H*4),H;A	H,H;L	K,K;Aa	Y,c;A	c,(O)(H*1);a7:C	1(G),Y;U	a9;a8:A	G,68a;A	H,76a;C(T)(G*2),G;C	2(G),G;A	G,64a;W$-256,H;A	D,K;X	M,M;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn35502(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),O;A	60a,F;C-4(F),N;A	64a,J;A	J,(O)(N*1);A	76a,N;A	68a,J;C(J)(N*1),Y;C-255(Y),Y;A	72a,D
B	m+0(FP),F
A	l2+16(FP),N
A	l3+20(FP),J
A	l4+24(FP),P
A	l1+12(FP),T
a9:I	N,Y;AI	a5;U	a4

TEXT ·Fn35148(SB),$64-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),H;A	96(D),N;A	H,O;j	N,H;I	H,$65536;AP	a0;R Hp32(SB);U	aj;a0:B	32(D),H;C-32(O),N;A	N,80(D);A	G,N;C	8(G),O;s	H,O;E(O),O;B	64(D),J;A(N)(H*1),K;k	J,O;y	ai;B	56(D),H;AD$4,O;B(O)(H*1),J;B	8(O)(H*1),F;B	Ty15(SB),H;k	J,H;V	ah
B	D,m+0(FP)
A	G,l1+12(FP)
B	N,48a;B(F),H;X	G,G;A$160,M;R	H
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),H;X	G,G;A$2304,F;U	a3;a1:
d
a2:w	G;j$-128,F;a3:A	G,36a;A	F,32a;C(G)(G*2),M;B	·_consts+1776(SB),N;C(N)(M*4),M;A	M,M;A(H)(M*1),M;A	M,28a;X	K,K;U	a5;a4:w	K;a5:B	·_consts+1784(SB),N;W	K,N;Q(H)(N*1),N;l	M,N;I	G,$6;AR	R9B;Q	R9B,O;I	K,$49;AR	R10B;Q	R10B,J;l	J,O;AF	O,N;L	N,N;Z	a6
A	l1+12(FP),N
C	4(N),O;s	H,O;E(O),O;B	64(D),J;B	48a,P;A(H)(P*1),H;k	J,O;y	ag;B	56(D),J;AD$4,O;B(O)(J*1),T;B	8(O)(J*1),O;B	Ty3(SB),J;k	T,J;V	af;A	K,40a;B(O),M;C(K)(F*1),G;A	H,K;B	O,F;R	M
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),H;A	36a,G;A	32a,F;A	40a,K;A	28a,M;a6:I	K,$127;V	a4;I	G,$8;V	a2
A	l1+12(FP),M
W$4,M;Ad(H)(M*1),N;E(N),N;B	64(D),O;B	48a,J;A(H)(J*1),K;k	O,N;y	ae;B	56(D),H;AD$4,N;B(N)(H*1),O;B	8(N)(H*1),F;B	Ty3(SB),H;k	O,H;V	ad;A	M,44a;B(F),H;A$2404,G;R	H
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),H;A	44a,M;Ad(H)(M*1),N;E(N),N;B	64(D),O;B	48a,J;A(J)(H*1),K;k	O,N;y	ac;B	56(D),H;AD$4,N;B(N)(H*1),O;B	8(N)(H*1),F;B	Ty3(SB),H;k	O,H;V	ab;B(F),H;A$2405,G;R	H
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),H;A	44a,M;Ad(H)(M*1),N;E(N),N;B	64(D),O;B	48a,J;A(J)(H*1),K;k	O,N;y	aa;B	56(D),H;AD$4,N;B(N)(H*1),O;B	8(N)(H*1),F;B	Ty3(SB),H;k	O,H;V	a9;B(F),H;A$8204,G;R	H
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),H;A	44a,M;s	H,M;E(M),M;B	64(D),N;B	48a,O;A(O)(H*1),K;k	N,M;y	a8;B	56(D),H;AD$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty3(SB),H;k	N,H;V	a7;B(F),H;A$8205,G;R	H
B	m+0(FP),H
I	40(H),$0;V	a1;W$32,80(H)
d
a7:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a8:R	Tbnd(SB);a9:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ac:R	Tbnd(SB);ad:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ae:R	Tbnd(SB);af:B	T,D;B	J,K;B	Ty5(SB),G;R	Tsig(SB);ag:R	Tbnd(SB);ah:B	J,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ai:R	Tbnd(SB);aj:AU	D,D;U	aj

TEXT ·Fn35287(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);L	M,M;Z	ae;A	M,H;A(N)(H*1),M;L	M,M;AI	ae;L	K,K;V	a0;A$1,(N)(H*1);U	ae;a0:C	8(K),M;A(M)(N*1),O;C	20(K),J;A(J)(N*1),P;W	O,O;L	P,P;AO	R11B;Q	R11B,P;AF	P,O;I	G,O;Z	ae;A	G,O;l$-7,G;I	G,$1;Z	ad;A	O,G;u$1,O;C	16(K),P;A(P)(N*1),P;I	P,O;Ac	ad;A	O,(N)(M*1);C	12(K),M;I	G,$4;A$-1,P;A	O,T;CMOVLCC	P,O;A	O,(N)(M*1);AA$0,G;AE	a1;A$0,(N)(J*1);U	ae;a1:C-1(T),G;C-4(F),M;A	G,(N)(M*1);A	K,G;A(G)(N*1),G;C(T)(G*1),K;C-1(K),K;A	K,K;s	N,K;AB(K),K;L	K,K;AP	ac;A	K,M;l$192,K;I	K,$128;V	a8;C-4(F),K;A	K,K;A(K)(N*1),O;L	O,O;AN	a8;C(O)(G*1),P;C-1(P),P;A	P,P;Q(P)(N*1),P;C	62(P),T;Q	R12B,T;C-1(O),Y;I	T,$50;AG	a5;I	P,$223;AG	a2;A	Y,(N)(K*1);l$63,M;z$6,P;AF	P,M;C-12288(M),G;U	ab;a2:Q	DIB,G;I	P,$239;AG	a3;u$5,G;l$15,P;l$5,G;C	9432376(P),M;U	a4;a3:u$4,G;l$11,G;l$7,P;C	26275337(G),M;A	P,G;a4:A	M,M;Q(M)(N*1),M;E	G,G;AA	G,M;AC	a8;A	Y,(N)(K*1);A$65533,G;U	ab;a5:L	Y,Y;AN	a8;AB	R11B,T;I	T,$-65;AI	a8;C(O)(G*1),T;C-2(T),T;A	T,T;Q(T)(N*1),T;C	32(T),Y;Q	R13B,Y;l$63,M;C-2(O),c;I	Y,$20;AG	a7;I	T,$239;AG	a6;l$15,T;B	·_consts+1800(SB),G;W	T,G;Q(G)(N*1),G;A	P,O;u$5,P;E	P,P;AA	P,G;AC	a8;A	c,(N)(K*1);z$6,O;l$4032,O;z$12,T;AF	T,O;AF	O,M;U	aa;a6:u$4,P;B	·_consts+1792(SB),G;W	P,G;Q(G)(N*1),G;l$7,T;AA	T,G;AC	a8;A	c,(N)(K*1);A$65533,G;U	ab;a7:L	c,c;AN	a8;AB	R12B,Y;I	Y,$-65;AI	a8;C(O)(G*1),G;C-3(G),G;A	G,G;Q(G)(N*1),G;C	16(G),Y;Q	R13B,Y;I	Y,$4;AG	a8;A	T,Y;u$4,T;B	·_consts+1792(SB),c;W	c,T;Q(T)(N*1),T;A	G,c;l$7,G;AA	G,T;AE	a9;a8:A$65533,M;U	aa;a9:C-3(O),G;A	G,(N)(K*1);l$7,c;z$12,Y;l$258048,Y;z$18,c;AF	Y,c;z$6,P;l$4032,P;AF	P,M;AF	c,M;aa:A	M,G;ab:I	G,$65535;AN	ac;A	G,(N)(J*1);U	ae;ac:A$8,(N)(H*1);U	ae;ad:A$8,(N)(H*1);ae:A	F,80(D)
d

TEXT ·Fn35315(SB),$64-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),N;C-32(N),O;A	O,80(D);C	52(K),O;A$0,(F)(O*1);C	4(K),O;A$40,(F)(O*1);C	8(K),O;AS$0,(F)(O*1);A	K,O;C	9(K),J;A	J,(F)(O*1);A	M,O;A(F)(O*1),O;L	O,O;AI	a0
B	D,m+0(FP)
A	N,52a;C-16(N),O;C-12(N),J;A	K,(F)(J*1);A	O,J;A$25895284,(F)(J*1);A	G,J;B(F)(J*1),J;C-24(N),P;B	J,(F)(P*1);C-8(N),P;B	J,(F)(P*1);C-24(N),K;A	O,G;A	M,H;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn35314(SB)
B	m+0(FP),F
I	40(F),$0;V	a1;B	F,D;A	52a,N;a0:A	N,80(D)
d
a1:
d

TEXT ·Fn3534(SB),$48-24
S
B m+0(FP),D
E l0+8(FP),K
AV	AL,(D);L	K,K;Z	a7
B	D,m+0(FP)
A	K,l0+8(FP)
B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;L	D,D;Z	a7
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),F
A	F,K;Q(K)(G*1),K;I	K,$95;AO	SIB;Q	SIB,H;I	K,$45;AO	BL;Q	BL,K;L	H,K;V	a0;I	D,$3;AC	a1;a0:I	D,$1;V	a2;U	a7;a1:C	2(F),K;Q(K)(G*1),K;I	K,$45;Z	a6;I	K,$95;Z	a5;a2:C	1(F),K;Q(K)(G*1),K;I	K,$45;Z	a4;I	K,$95;Z	a3;I	D,$2;Z	a7;A$4,K;A$2,H;U	aa;a3:X	D,D;U	a8;a4:X	D,D;U	a8;a5:A$1,D;U	a8;a6:A$1,D;U	a8;a7:B$-1,D;a8:
B D,r0+16(FP)
d
a9:w	K;aa:C(K)(F*1),M;C-2(M),M;A	M,M;Q(M)(G*1),M;C(K)(F*1),N;I	M,$95;AO	R9B;Q	R9B,O;I	M,$45;AO	DIB;Q	DIB,M;L	O,M;V	ab;I	D,K;y	ab;A	N,M;Q(M)(G*1),M;I	M,$95;AO	R8B;Q	R8B,N;I	M,$45;AO	DIB;Q	DIB,M;L	N,M;Z	ac;ab:INCQ	H;A	D,M;k	M,H;V	a9;U	a7;ac:Ad	1(H),D
B D,r0+16(FP)
d

TEXT ·Fn35429(SB),$48-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),G;B	G,32a;C	16(K),F;A(G)(F*1),D;A	D,28a;A$2,K;A D,(g);A K,4a;R Hp169(SB);E 8a,D;A	28a,G;I	G,$2;Ac	a0
A	l0+8(FP),G
C	8(G),F;B	32a,K;A(F)(K*1),F
A	l1+12(FP),H
U	ag;a0:
A	l0+8(FP),G
W$44,G;B	32a,F;A(G)(F*1),G;L	G,G;Z	a2;C	4(G),K;A(F)(K*1),H;L	H,H;AN	a1
A	l1+12(FP),M
X	D,D;U	a5;a1:X	D,D;U	a3;a2:X	D,D;a3:
A D,r0+16(FP)
d
a4:A	N,D;a5:L	D,D;AP	a6;X	N,N;U	a8;a6:A(F)(K*1),N;I	N,D;AI	a7;X	N,N;U	a8;a7:C	12(G),N;A(N)(F*1),N;C(N)(D*4),N;A	N,N;A(N)(F*1),N;a8:C	4(N),O;f(F)(O*1),J;s	F,O;I	J,$32;AE	ad;C	8(N),J;A(J)(F*1),J;AJ(O),O;A	O,P;u$5,O;L	P,P;Aa	J,O;L	O,O;V	a9;A$65535,P;U	ab;a9:C	16(N),J;A(F)(J*1),J;AA$1,P;AC	aa;C	6(N),J;aa:A	J,N;f(N)(F*1),N;A	N,P;l$63488,N;I	N,$55296;V	ab;AA$10,P;AE	ab;I	O,$1;Z	ab;C	2(J),N;A	N,N;f(N)(F*1),N;A	N,O;l$64512,N;I	N,$56320;V	ab;z$10,P;C(P)(O*1),N;C-56613888(N),N;U	ac;ab:A	P,N;ac:Q	R8B,N;I	M,N;Z	ae;ad:C	1(D),N;I	H,N;AI	a4;X	D,D;U	a3;ae:A$1,D
A D,r0+16(FP)
d
af:AH	D;W$8,F;ag:A	F,M;A(M)(K*1),M;C	4(F),N;A	N,N;A(N)(K*1),N;AH	N;A	M,O;X	N,M;Q	R9B,O;Q	R8B,N;I	M,$255;AG	ah;I	H,O;AE	ai;I	H,N;AG	ai;U	aj;ah:I	H,O;AC	al;I	H,N;y	ak;ai:I	D,$1;V	af;U	a0;aj:A$1,D
A D,r0+16(FP)
d
ak:A$1,D;U	a3;al:A$1,D;U	a3

TEXT ·Fn35450(SB),$72-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-16(F),N;B	32(D),O;A	N,80(D);L	M,M;Z	a0;C-127(G),N;I	N,$-95;SETCS	R8B;Q	R8B,N;U	a8;a0:I	G,$32;AP	a1;A$1,N;U	a8;a1:I	G,$127;AC	a2;X	N,N;U	a8;a2:I	G,$160;AC	a3;A$1,N;U	a8;a3:I	G,$55296;AC	a4;X	N,N;U	a8;a4:A	G,N;l$65534,N;I	N,$65534;V	a5;A$1,N;U	a8;a5:I	G,$57344;AC	a6;A$1,N;U	a8;a6:C-64976(G),N;I	N,$32;AC	a7;A$1,N;U	a8;a7:I	G,$1114111;At	R8B;Q	R8B,N;a8:
B	D,m+0(FP)
A	F,60a;L	N,N;V	ai
A	K,l0+8(FP)
A	G,l1+12(FP)
C-36(G),N;I	N,$9;AI	a9;I	G,$36;Z	ab;I	G,$38;Z	ab;I	G,$45;Z	ab;U	ac;a9:I	N,$58;AI	aa;I	G,$58;Z	ab;I	N,$55;AP	ab;U	ac;aa:I	G,$123;Z	ab;I	G,$125;V	ac;ab:C-4(F),N;AS$92,(O)(N*1);C-4(F),G;X	M,M;A$1,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn35502(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	ak
A	l1+12(FP),G
A	l0+8(FP),K
U	ah;ac:L	G,G;AP	ad;X	N,N;U	ag;ad:I	G,$255;AG	ae;B	·_consts+1808(SB),N;W	G,N;Q(O)(N*1),N;u$2,N;l$1,N;U	ag;ae:C-8206(G),N;I	N,$27;y	af;X	N,N;U	ag;af:C-8232(G),N;I	N,$-24;SETCS	R8B;Q	R8B,N;ag:L	N,N;Z	ah;C-2(F),N;AS$92,(O)(N*1);C-2(F),G;X	M,M;A$1,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn35502(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	ak
A	l1+12(FP),G
A	l0+8(FP),K
ah:B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35532(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ak;U	aj;ai:B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn35836(SB)
B	m+0(FP),F
I	40(F),$0;V	ak;aj:A	60a,D;A	D,80(F)
d
ak:
d

TEXT ·Fn35491(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;X	D,D;U	a1;a0:A	M,M;n	R9B,(F)(M*1);w	G;C	2(H),D;a1:C(K)(D*1),H;C(D)(K*1),M;C-1(M),M;U	a3;a2:A	O,G;a3:A	G,N;Q(F)(N*1),N;I	N,$32;V	a5;C	1(G),O;L	D,D;V	a4;A	O,G;U	a3;a4:A	M,J;Q(F)(J*1),J;I	J,$32;Z	a2;U	a6;a5:L	N,N;Z	ab;a6:A	H,H;n	R8B,(F)(H*1);A	D,H;AF$1,D;C(D)(K*1),M;C(D)(K*1),N;C-1(N),N;w	G;U	a8;a7:w	G;a8:A	G,O;Q(F)(O*1),O;I	O,$32;V	a9;A	N,J;Q(F)(J*1),J;I	J,$32;Z	a7;U	aa;a9:L	O,O;Z	ag;aa:I	H,$126;V	a0;U	af;ab:L	D,D;AR	CL;Q	CL,G;ac:L	G,G;Z	ad;X	D,D;U	ae;ad:A	M,G;Q(F)(G*1),G;I	G,$32;AR	CL;Q	CL,G;j	G,D;ae:C(D)(K*1),G;A	G,G;n$0,(F)(G*1);A$1,D
A D,r0+16(FP)
d
af:X	D,D
A D,r0+16(FP)
d
ag:X	G,G;A	N,M;U	ac

TEXT ·Fn35555(SB),$48-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	4(K),H;f(F)(H*1),N;AA$4,N;AE	a7
B	D,m+0(FP)
A	H,36a;L	G,G;V	a1;AA$2,N;AC	a0;C	16(K),G;A(F)(G*1),M;W$-4,M;A	M,M;A(F)(M*1),N;C-1(N),O;A	O,(F)(M*1);I	N,$1;V	a0;A(G)(F*1),K;W$-4,K;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F;A	36a,H;a0:AS$2,(F)(H*1)
d
a1:
A	K,l0+8(FP)
L	M,M;AP	a3;AA$2,N;AC	a2;C	16(K),G;A(F)(G*1),M;W$-4,M;A	M,M;A(F)(M*1),N;C-1(N),O;A	O,(F)(M*1);I	N,$1;V	a2;A(G)(F*1),K;W$-4,K;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F
A	l0+8(FP),K
A	36a,H;a2:AS$1,(F)(H*1);C	12(K),D;B$0,(F)(D*1)
d
a3:AA$2,N;AC	a6;C	16(K),N;A(F)(N*1),O;W$-4,O;A	O,O;A(F)(O*1),J;C-1(J),P;A	P,(F)(O*1);I	J,$1;V	a6
A	G,l1+12(FP)
A	M,l2+16(FP)
A(N)(F*1),K;W$-4,K;B D,(g);A K,8a;R ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:
d
a5:B	32(G),F
A	l1+12(FP),G
A	l0+8(FP),K
A	36a,H
A	l2+16(FP),M
a6:C	16(K),D;A	G,(F)(D*1);AS$0,(F)(H*1);C	12(K),D;A	M,(F)(D*1);a7:
d

TEXT ·Fn35651(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AV	AL,(D);L	H,H;Z	be;B	32(D),F;A	H,O;A(O)(F*1),J;L	J,J;AI	bd;L	K,K;Z	bc;C	104(K),J;A(J)(F*1),P;C	108(K),T;A(T)(F*1),T;AH	T;I	P,T;Z	bb;C	1(P),T;A	T,(F)(J*1);C	88(K),Y;A(Y)(F*1),Y;A	Y,c;u$28,Y;E	Y,N;k	N,$14;AG	bd
B	D,m+0(FP)
A	M,l2+16(FP)
Ad ·Fn35651_jt130(SB),M;U(M)(N*8);r$0x0F;r$0x1F;r$0x80;AM$0xA9B6D7EF;r$0x0F;r$0x1F;r$0x80;AM$0x56492810;U am;r$0x0F;r$0x1F;r$0x80;AM$0x8F85C957;r$0x0F;r$0x1F;r$0x80;AM$0x707A36A8;U ba;r$0x0F;r$0x1F;r$0x80;AM$0xC602F032;r$0x0F;r$0x1F;r$0x80;AM$0x39FD0FCD;U a1;r$0x0F;r$0x1F;r$0x80;AM$0xC600BC0E;r$0x0F;r$0x1F;r$0x80;AM$0x39FF43F1;U a0;r$0x0F;r$0x1F;r$0x80;AM$0x867A29B1;r$0x0F;r$0x1F;r$0x80;AM$0x7985D64E;U ay;r$0x0F;r$0x1F;r$0x80;AM$0x8BC48D94;r$0x0F;r$0x1F;r$0x80;AM$0x743B726B;U bd;a0:A	T,M;A	H,N;A	G,H;A	c,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn35652(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	b8
A D,r0+24(FP)
d
a1:C	4(K),O;A(F)(O*1),O;L	T,T;AP	a2;A$-1,O;U	al;a2:l$268435455,c;I	Y,$2;V	a8;L	c,c;V	a3;A$-1,O;U	al;a3:C	24(O),Y;A(F)(Y*1),Y;C(Y)(c*4),c;A	c,M;f(F)(M*1),M;I	M,T;AG	a4;A$-1,O;U	al;a4:
A	l2+16(FP),T
L	T,T;Z	a7;C	40(O),N;A(F)(N*1),N;C(c)(P*2),D;C	4(D),D;A	D,D;f(D)(F*1),D;I	N,D;AN	a5;C(D)(Y*1),O;U	a6;a5:C	32(O),Y;A(F)(Y*1),Y;C(D)(Y*1),O;j	N,O;a6:A	T,T;A	O,(F)(T*1)
B	m+0(FP),D
a7:C(c)(M*2),O;Ag	M;l$1,M;C(O)(M*2),O;C(O)(P*4),O;C	6(O),O;A	O,O;A(O)(F*1),O;U	al;a8:I	Y,$4;V	ae;L	c,c;V	a9;A$-1,O;U	al;a9:C	24(O),Y;A(F)(Y*1),Y;C(Y)(c*4),c;A	c,M;A(F)(M*1),M;I	M,T;AI	aa;A$-1,O;U	al;aa:
A	l2+16(FP),T
L	T,T;Z	ad;C(c)(P*4),N;C	8(N),N;A	N,N;A(F)(N*1),N;L	N,N;Ac	ab;C(N)(Y*1),O;U	ac;ab:C	32(O),Y;l$2147483647,N;W(F)(Y*1),N;A	N,O;ac:A	T,T;A	O,(F)(T*1);ad:C(c)(M*4),O;C(O)(P*4),O;C	8(O),O;A	O,O;A(O)(F*1),O;U	al;ae:I	Y,$5;V	ak;C	28(O),Y;W	c,c;W(F)(Y*1),c;A	c,Y;f(F)(Y*1),Y;I	Y,T;AG	af;A$-1,O;U	al;af:
A	l2+16(FP),T
L	T,T;Z	ai;C	40(O),M;A(F)(M*1),M;C(c)(P*2),N;C	4(N),N;A	N,N;f(N)(F*1),N;I	M,N;AN	ag;C	24(O),M;A(F)(M*1),M;W	N,M;U	ah;ag:C	32(O),D;A(F)(D*1),D;W	N,D;j	M,D;A	D,M
B	m+0(FP),D
ah:A	T,T;A	M,(F)(T*1);ai:C(c)(P*2),P;C	2(P),P;C(P)(Y*2),P;C	2(P),P;A	P,P;f(P)(F*1),P;C	52(O),T;A(T)(F*1),T;I	T,P;AI	aj;W$48,O;j	T,P;W(F)(O*1),P;aj:AF$1610612736,P;A	P,O;U	al;ak:A$-1,O;al:A(J)(F*1),M;A	H,N;A	G,H;A	O,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn35652(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	b8
A D,r0+24(FP)
d
am:C	4(K),H;A	c,M;l$-268435456,c;A(F)(H*1),H;I	c,$1610612736;V	as;l$268435455,M;C	48(H),N;A(N)(F*1),N;I	N,M;AN	an;W$44,H;W	M,M;W(F)(H*1),M;U	ao;an:W$28,H;j	N,M;W	M,M;W(F)(H*1),M;ao:A	M,H;f(H)(F*1),H;A	H,N;l$64512,H;I	H,$56320;V	ar;I	N,$57326;AG	ap;W$2,M;l$1023,N;U	aw;ap:I	N,$57342;AG	aq;C	2(M),K;f(F)(K*1),K;z$16,N;AF	K,N;W$4,M;W$537985024,N;U	aw;aq:C	4(M),K;f(K)(F*1),N;C	2(M),K;f(F)(K*1),K;z$16,K;W$6,M;AF	K,N;U	aw;ar:
A	G,l1+12(FP)
A	M,76a;A	M,K;B D,(g);A K,8a;R ·gcasmFwdFn35766(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	76a,M;A	D,N;U	aw;as:I	M,$268435455;y	at;X	M,M;X	N,N;U	aw;at:L	M,M;Z	au;C	24(H),K;A(F)(K*1),K;C(K)(M*4),K;U	av;au:A$26272368,K;av:A	K,H;A(H)(F*1),N;C	4(K),M;aw:L	G,G;Z	ax;A	G,G;A	N,(F)(G*1);ax:A	M,D
A D,r0+24(FP)
d
ay:C	4(K),O;A(F)(O*1),O;L	T,T;AP	az;A$-1,J;U	b6;az:l$268435455,c;I	Y,$8;V	b2;L	c,c;V	b0;A$-1,J;U	b6;b0:W$24,O;A(F)(O*1),O;C(O)(c*4),O;A	O,J;A(J)(F*1),J;I	J,T;AI	b1;A$-1,J;U	b6;b1:C(O)(P*4),O;C	8(O),O;A	O,O;A(O)(F*1),F;U	b7;b2:I	Y,$9;V	b5;C	28(O),J;C(c)(c*1),Y;W(F)(J*1),Y;A	Y,J;f(F)(J*1),J;I	J,T;AG	b3;A$-1,J;U	b6;b3:C(Y)(P*2),J;C	4(J),J;A	J,J;f(J)(F*1),J;C	52(O),P;A(P)(F*1),P;I	P,J;AI	b4;W$48,O;j	P,J;W(F)(O*1),J;b4:AF$1610612736,J;U	b6;b5:A$-1,J;b6:A	J,F;b7:A	T,M;A	H,N;A	G,H;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn35652(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Z	b9;b8:X	D,D
A D,r0+24(FP)
d
b9:
A D,r0+24(FP)
d
ba:A$17,(F)(O*1);U	bd;bb:A$8,(F)(O*1);X	D,D
A D,r0+24(FP)
d
bc:A$1,(F)(O*1);X	D,D
A D,r0+24(FP)
d
bd:X	D,D
A D,r0+24(FP)
d
be:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn35713(SB),$0-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AV	AL,(D);L	G,G;AP	a0;X	D,D;U	aa;a0:B	32(D),F;C	16(K),N;A(F)(N*1),N;I	N,G;AI	a1;X	D,D;U	aa;a1:A	K,N;A(N)(F*1),N;L	N,N;Z	a3;C	4(H),O;A(F)(O*1),O;C	20(O),J;A(J)(F*1),J;C(N)(G*2),N;A	N,N;f(N)(F*1),N;I	J,N;AN	a2;C	4(O),J;A(F)(J*1),J;W	J,N;U	a6;a2:C	12(O),P;A(F)(P*1),P;W	P,N;j	J,N;U	a6;a3:C	4(H),N;C	4(K),O;A(O)(F*1),O;C(O)(G*4),O;A	O,O;A(O)(F*1),O;A(F)(N*1),N;L	O,O;Ac	a4;C	4(N),J;A(F)(J*1),J;W	J,O;U	a5;a4:C	12(N),J;l$2147483647,O;W(F)(J*1),O;a5:A	N,D;A	O,N;A	D,O;a6:A	M,M;A	N,(F)(M*1);C	8(K),M;A(M)(F*1),M;L	M,M;Z	a8;C(M)(G*2),G;A	G,G;f(G)(F*1),G;C	32(O),K;A(K)(F*1),K;I	K,G;AI	a7;C	28(O),M;j	K,G;W(F)(M*1),G;a7:AF$1610612736,G;U	a9;a8:W$12,K;A(F)(K*1),K;C(K)(G*4),K;A	K,K;A(F)(K*1),G;a9:C	12(H),K;A	G,(F)(K*1);A$1,D;aa:
A D,r0+24(FP)
d

TEXT ·Fn36014(SB),$80-12
S
B m+0(FP),D
B	32(D),G;A	80(D),F;A	F,48a;C-4096(F),H;A	H,80(D);s	·_consts+1816(SB),G;A(G),G;L	G,G;V	a7;A	H,64a;A$9303019,K;B D,(g);A K,8a;R ·gcasmFwdFn37783(SB);E 16a,D;L	D,D;Z	a1
B	m+0(FP),G
B	32(G),F;A	D,H;Q(H)(F*1),F;L	F,F;Z	a2;A	D,60a;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;C	1(D),G;I	G,$4096;AE	a0
B	m+0(FP),D
B	32(D),F;X	G,G;U	a6;a0:
B	m+0(FP),D
A	64a,K;A	60a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37991(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;B	H,F;A	D,G
B	m+0(FP),D
U	a6;a1:
B	m+0(FP),G
a2:B	G,D;A$9298737,K;B D,(g);A K,8a;R ·gcasmFwdFn37783(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;V	a3;B	G,D;X	G,G;U	a6;a3:A	D,H;Q(H)(F*1),H;L	H,H;V	a4;B	G,D;X	G,G;U	a6;a4:A	D,56a;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;C	6(D),G;I	G,$4096;AE	a5
B	m+0(FP),D
B	32(D),F;X	G,G;U	a6;a5:
B	m+0(FP),D
A	64a,K;A	56a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37991(SB);E 16a,D;A	D,68a;A	D,K
B	m+0(FP),D
B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;A	68a,K;C(D)(K*1),F;A	F,F
B	m+0(FP),D
s	32(D),F;AS$47,(F);B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	68a,G;C(D)(G*1),M;B	·_consts+1824(SB),N;Q(H)(N*1),N;C(D)(G*1),O;C	4(O),O;A	O,O;n	R8B,(H)(O*1);B	·_consts+1832(SB),N;A(H)(N*1),N;A	M,M;A	N,(H)(M*1);B	F,D;B	H,F;a6:L	G,G;Z	a9;a7:A	G,52a;A	G,K;B D,(g);A K,8a;R ·gcasmFwdFn19303(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	ac;B D,(g);R ·gcasmFwdFn19277(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	ac;L	D,D;V	a8;B	32(G),F;s	·_consts+1840(SB),F;I(F),$0;Z	ab;B	G,D;A$-1,K;A$9773997,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn36001(SB)
B	m+0(FP),D
I	40(D),$0;V	ac;B	D,G;U	ab;a8:B	G,D;A	52a,K;B D,(g);A K,8a;R ·gcasmFwdFn19304(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	ac;B	D,G;U	ab;a9:s	·_consts+1840(SB),F;I(F),$0;V	aa;B	D,G;U	ab;aa:A$-1,K;A$9776529,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn36001(SB)
B	m+0(FP),D
I	40(D),$0;V	ac;B	D,G;ab:B	G,D;A$524288,K;B D,(g);B K,8a;R ·gcasmFwdFn16409(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	ac;A$1124,K;A$8880088,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn17226(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	ad;ac:X	D,D
A D,r0+8(FP)
d
ad:B	32(F),G;C	8(D),K;A$10958,(G)(K*1);C	12(D),K;A$23100,(G)(K*1);C	16(D),K;A$10960,(G)(K*1);C	20(D),K;A$23101,(G)(K*1);C	24(D),K;A$23102,(G)(K*1);C	28(D),K;A$23103,(G)(K*1);C	32(D),K;A$23104,(G)(K*1);C	36(D),K;A$23105,(G)(K*1);C	40(D),K;A$23106,(G)(K*1);B	·_consts+1848(SB),K;A	D,(G)(K*1);A	48a,G;A	G,80(F);X	D,D
A D,r0+8(FP)
d

TEXT ·Fn3608(SB),$56-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),G;A	G,44a;W$-16,G;A	G,80(D);X	K,K;B D,(g);A K,8a;R ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;V	a0;A	44a,G;W$-4,G
A	l0+8(FP),K
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn3572(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	a1;a0:
d
a1:B	32(F),K;I	D,$-1;V	a2;A	44a,D;A$1,H;U	a9;a2:A	44a,D;C-4(D),H;A(K)(H*1),H;I	H,$55295;AG	a3;A	H,M;u$4,H;l$268435454,H;B	·_consts+96(SB),N;W	N,H;f(H)(K*1),H;l$31,M;C(M)(H*4),H;U	a8;a3:I	H,$65535;AG	a6;I	H,$56320;AC	a4;A$640,G;U	a5;a4:X	G,G;a5:A	H,M;u$4,H;l$268435454,H;C(G)(H*1),N;B	·_consts+96(SB),O;W	O,N;f(N)(K*1),N;l$31,M;C(M)(N*4),H;U	a8;a6:I	H,$1114111;y	a7;A$4756,H;U	a8;a7:A	H,M;u$10,H;l$4194302,H;B	·_consts+88(SB),N;W	H,N;f(N)(K*1),N;A	M,O;u$4,M;l$126,M;C(M)(N*2),M;B	·_consts+96(SB),N;W	N,M;f(M)(K*1),M;l$31,O;C(O)(M*4),H;a8:B	·_consts+96(SB),M;C(M)(H*2),H;A	H,H;f(H)(K*1),H;E	H,G;A$821559296,H;u	G,H;L$1,H;A$2,H;A$3,M;t	M,H;a9:
A	l1+12(FP),G
W$8,G;A	H,(K)(G*1);A	D,80(F)
d

TEXT ·Fn36082(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-160(F),N;B	32(D),O;A	N,80(D);L	G,G;Z	a4;A	G,J;f(O)(J*1),J;I	J,$2;V	a3;AA$4,K;AC	a2
A	G,l1+12(FP)
I	M,$1;V	a0;C	20(G),H;C	28(G),J;A(O)(J*1),J;C	24(G),P;A(O)(P*1),P;A(O)(H*1),H;A	J,T;j	P,J;U	a1;a0:C	28(G),T;C	24(G),Y;A(O)(Y*1),J;C	20(G),Y;A(O)(Y*1),H;A(O)(T*1),T;A	J,P;j	H,J;a1:A	F,60a;A	J,64a;C-148(F),Y;A	J,(O)(Y*1);C-152(F),J;A	T,(O)(J*1);C-156(F),J;A	P,(O)(J*1);A	N,J;A	H,(O)(J*1);C-144(F),K;A	K,68a;A$9763996,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn37959(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),H;s	·_consts+1856(SB),H;E(H),H;B	64(D),M;k	M,H;y	a9;B	56(D),M;AD$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),K;k	N,K;V	a8;B(F),G;A	68a,K;q$-32;R	G;q$32
B	m+0(FP),D
I	40(D),$0;V	a5;B	32(D),F
A	l1+12(FP),H
W$24,H;A(H)(F*1),K;A	64a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn36081(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;B	F,D;A	60a,F;a2:A	F,80(D)
d
a3:A$9560245,K;A$9121416,G;A$241,M;A$8690432,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;R Hp32(SB);U	a7;a4:A$9260470,K;A$9121416,G;A$240,M;A$8690432,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;R Hp32(SB);U	a6;a5:
d
a6:U	a6;a7:U	a7;a8:B	N,D;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);AU	D,D

TEXT ·Fn36084(SB),$64-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),N;A	96(D),O;A	N,J;j	O,N;B	32(D),O;I	N,$65536;Ac	a0;C-32(J),N;A	N,80(D);L	K,K;Z	a2
B	D,m+0(FP)
A	K,N;A(N)(O*1),N;L	N,N;Z	a3
A	K,l0+8(FP)
A	G,l1+12(FP)
C	4(K),J;U	ab;a0:R Hp32(SB);a1:AU	D,D;U	a1;a2:W$32,80(D)
d
a3:L	G,G;Z	a5;B	·_consts+1864(SB),N;A(O)(N*1),N;L	N,N;Z	a5;W$12,N;A(O)(N*1),N;L	N,N;Z	a4;B	64(D),H;E	N,M;k	H,M;y	a9;B	56(D),H;AD$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty3(SB),H;k	N,H;V	a8;B(F),H;q$-24;R	H;q$24
B	m+0(FP),H
I	40(H),$0;V	a6;B	H,D;U	a2;a4:A$9436563,K;A$9118406,G;A$157,M;A$8431971,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;V	a6;R Hp32(SB);U	a7;a5:B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
U	a2;a6:
d
a7:U	a7;a8:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:C	4(O),P
A	l1+12(FP),G
A	l0+8(FP),K
B	N,O;A	J,N;A	P,J;ab:A	J,52a;L	G,G;Z	ac;B	·_consts+1864(SB),P;A(O)(P*1),P;L	P,P;Z	ac;W$12,P;A(O)(P*1),O;L	O,O;Z	ae;B	64(D),H;E	O,M;k	H,M;y	ai;B	56(D),H;AD$4,M;B(M)(H*1),O;B	8(M)(H*1),F;B	Ty3(SB),H;k	O,H;V	ah;B(F),H;A	N,K;q$-24;R	H;q$24
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),N;U	ad;ac:A	N,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),N;ad:A	52a,O;A	O,J;A(N)(J*1),J;L	J,J;V	aa;U	af;ae:A$9436563,K;A$9118406,G;A$157,M;A$8431971,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;V	a6;R Hp32(SB);U	ag;af:
A	l1+12(FP),G
A	l0+8(FP),K
B	N,O;U	a3;ag:U	ag;ah:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ai:R	Tbnd(SB);AU	D,D

TEXT ·Fn3640(SB),$64-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	64(K),H;Q(H)(F*1),H;AA$0,H;AC	a1;B D,(g);R ·gcasmFwdFn13255(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),G;L	D,D;V	a0
A	l1+12(FP),F
W$8,F;A$1,(G)(F*1);U	a9;a0:
A	l1+12(FP),F
C	8(F),K;A$775,(G)(K*1);A	F,F;A	D,(G)(F*1);X	D,D
A D,r0+16(FP)
d
a1:B	·_consts+104(SB),G;A(G)(F*1),G;A	G,40a;C	24(G),H;A(H)(F*1),K;W$16,G;A(G)(F*1),G;Ag	G;u$30,G;l$1,G;j	G,K;z$4,K;W$48,K;B D,(g);A K,8a;R ·gcasmFwdFn11474(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),F;L	D,D;Z	a6;A	D,44a;C	16(D),H;A	H,52a;A	40a,M;A	M,(F)(H*1);A	D,H;B$34359738369,N;B	N,(F)(H*1);C	12(D),H;A$0,(F)(H*1);C	24(D),H;A$0,(F)(H*1);C	280(M),H;A(H)(F*1),H;C	20(D),M;A	M,48a;A	H,(F)(M*1);A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn13595(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:B	32(G),G;A	40a,F;W$19,F;Q(F)(G*1),F;AA$6,F;AC	a4;A	52a,F;A(F)(G*1),F;W$24,F;A(F)(G*1),F;z$4,F;A	44a,K;C(F)(K*1),F;C	40(F),F;A	F,F;B$0,(G)(F*1);L	K,K;U	a5;a4:A	44a,F;L	F,F;A	F,K;a5:A	48a,H;A$23768808,(G)(H*1);A	K,D;B	G,F;a6:Z	a7
A	l1+12(FP),G
A	G,K;A	D,(F)(K*1);A$776,K;U	a8;a7:
A	l1+12(FP),G
A$1,K;a8:W$8,G;A	K,(F)(G*1);L	D,D;Z	a9;X	D,D;U	aa;a9:A$-1,D;aa:
A D,r0+16(FP)
d

TEXT ·Fn36735(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),F;A	F,56a;C-16(F),O;B	32(D),J;A	O,80(D);L	N,N;Z	a0;A$9576728,M;U	a5;a0:
A	K,l0+8(FP)
A	O,64a;A	H,F;W(J)(F*1),M;A	M,60a;A$9582283,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn36870(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2
A	l1+12(FP),M
L	M,M;AN	a1;B	32(D),F;A	60a,N;X	G,G;X	K,K;U	a7;a1:X	G,G;U	a3;a2:
d
a3:I	M,G;AI	a4
A	l0+8(FP),K
A$9582284,M;U	a5;a4:A	60a,F;C(G)(F*1),K;A	M,F;j	G,F;A$1,G;A	F,M
A	l0+8(FP),H
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2
A	l0+8(FP),K
A$9582284,M;a5:A	M,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn36870(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),D
A	l3+20(FP),G
A	G,G
A	l1+12(FP),K
W	K,(D)(G*1);A	56a,D;A	D,80(F)
d
a6:A	O,G;a7:C(G)(N*1),O;A	O,O;Q(F)(O*1),J;W$-32,J;Q	R10B,J;I	J,$95;AE	a8;A	G,68a;B	O,72a;C(K)(N*1),F;A	G,M;j	K,M;A	F,K;A$1,G
A	l0+8(FP),H
B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;B	72a,H;Q(H)(F*1),H;A	64a,M;A	M,N;A	H,(F)(N*1)
A	l0+8(FP),K
A$8432143,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn36870(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;A	68a,K;C	1(K),N;A	K,G
A	l1+12(FP),M
A	N,K;A	60a,N;a8:C	1(G),O;I	M,O;V	a6;A	K,G;U	a3

TEXT ·Fn36795(SB),$96-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),F;A	96(D),O;A	F,J;j	O,F;B	32(D),O;I	F,$65536;AP	a0;R Hp32(SB);U	ab;a0:C-16(J),F;A	F,80(D);C-44032(K),F;I	F,$11171;AG	a1;f	F,G;AW$-1227133513,G,G;Am$30,G;I	G,$153391689;A$2,G;A$3,F;CMOVLHI	F,G;U	a9;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
A	J,84a;C-4(J),F;A	K,(O)(F*1);C-4(J),K;A$26633248,G;A$6843,M;A$8,H;A$23389,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn37970(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	aa;L	D,D;V	a2;B	F,D;A	84a,J;A$1,G;U	a9;a2:B	32(F),H;C	5(D),M;Q(H)(M*1),M;A	M,N;l$31,M;L	M,M;V	a3;B	F,D;A	84a,J;A$1,G;U	a9;a3:L$32,N;A$1,O
A	l1+12(FP),G
t	G,O;L	O,O;V	a4;B	F,D;A	84a,J;A$1,G;U	a9;a4:C	6(D),O;f(H)(O*1),O;AA$6,N;AC	a5;B	·_consts+1872(SB),N;A	O,(H)(N*1);A$1,M;A$28253536,N;U	a6;a5:z$2,O;C	26688000(O),N;a6:X	D,D;U	a8;a7:B	32(F),O;AH	M;A	80a,N;W$4,N
A	l1+12(FP),G
A	H,D;B	O,H;a8:A	N,80a;A	M,72a;A	D,76a;A	N,M;A(H)(M*1),K;B	F,D;B D,(g);A K,8a;A G,12a;R ·Fn36795(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	aa;A	76a,H;W	D,H;A	72a,M;I	M,$1;V	a7;B	F,D;A	84a,J;A	H,G;a9:A	J,80(D);A	G,D
A D,r0+16(FP)
d
aa:X	D,D
A D,r0+16(FP)
d
ab:U	ab

TEXT ·Fn36928(SB),$96-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;C-16(H),M;A	M,80(D);C	236(K),M;A	M,M;B	M,72a;Q(M)(F*1),N;L	N,N;V	a2;C	224(K),N;A	N,N;A(F)(N*1),O;C	228(K),J;A	J,J;A(J)(F*1),P;I	P,O;V	a0;B	N,64a;B	J,56a;B D,(g);A K,8a;R ·gcasmFwdFn36922(SB)
B	m+0(FP),D
B	32(D),F;B	64a,G;A$0,(F)(G*1);B	56a,G;A(G)(F*1),P
A	l0+8(FP),K
A	52a,H;B	72a,M;B	G,J;X	O,O
A	l1+12(FP),G
a0:C-1(P),N;I	O,N;V	a1;C-1(H),N;n$-122,(F)(N*1);U	a7;a1:C-1(H),N;n$6,(F)(N*1);W	K,O;C-1(H),P;A$1,T;U	a6;a2:B D,(g);A K,8a;R ·gcasmFwdFn36922(SB)
B	m+0(FP),D
B	32(D),G;a3:
A	l0+8(FP),F
C	232(F),H;A	H,H;A(G)(H*1),M;L	M,M;Z	a4;B	G,80a
A	l1+12(FP),K
A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB)
B	m+0(FP),D
B	80a,G
A	l0+8(FP),F
a4:B	72a,K;n$1,(G)(K*1);W$224,F;A	F,F;A$0,(G)(F*1);A	52a,G;A	G,80(D)
d
a5:AH	T;w	O;w	P
A	l1+12(FP),G
a6:A	O,Y;Q(F)(Y*1),c;A	P,G;Q(F)(G*1),G;X	G,c;n	R15B,(F)(Y*1);I	T,$1;V	a5;n$-128,(F)(N*1);A(F)(J*1),O;AH	O
A	l1+12(FP),G
a7:C(O)(K*1),N;C-1(H),O;A$1,J;U	a9;a8:AH	J;w	N;w	O;a9:A	N,P;Q(F)(P*1),T;A	O,Y;Q(F)(Y*1),Y;X	Y,T;n	R12B,(F)(P*1);I	J,$1;V	a8;B D,(g);A K,8a;R ·gcasmFwdFn36922(SB)
B	m+0(FP),D
B	32(D),G;U	a3

TEXT ·Fn3695(SB),$56-20
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),F;A	80(D),G;A	G,44a;C-16(G),H;A	H,80(D);C	8(K),M;Q(M)(F*1),M;C-2(M),N;I	N,$1;AI	a1;I	M,$2;Z	a0;I	M,$3;V	a2;B D,(g);R ·gcasmFwdFn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	an;B	32(G),F;C	24(D),K;n$0,(F)(K*1);C	16(D),K;B$4995989882368163844,H;B	H,(F)(K*1);C	8(D),K;B$0,(F)(K*1);A	D,K;B$94489280513,H;B	H,(F)(K*1);A	D,K;B	G,D;A	44a,G;U	ap;a0:B D,(g);R ·gcasmFwdFn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	an;B	32(G),F;C	16(D),K;A$5,(F)(K*1);C	8(D),K;B$0,(F)(K*1);A	D,K;B$94489280513,H;B	H,(F)(K*1);C	25(D),K;n$0,(F)(K*1);B	·_consts+112(SB),K;A(K)(F*1),K;C	20(D),H;A	K,(F)(H*1);B	·_consts+120(SB),K;Q(F)(K*1),K;C	24(D),H;n	BL,(F)(H*1);A	D,K;B	G,D;A	44a,G;U	ap;a1:I	M,$4;Z	am;I	M,$6;Z	al;I	M,$8;Z	am;a2:I	M,$10;V	a3;A	K,N;A(F)(N*1),K;C	16(K),N;Q(N)(F*1),M;W$8,K;a3:Q	DIB,M;W$-2,M;E	M,M;k	M,$17;AG	aj;Ad ·Fn3695_jt364(SB),N;U(N)(M*8);r$0x0F;r$0x1F;r$0x80;AM$0x76215195;r$0x0F;r$0x1F;r$0x80;AM$0x89DEAE6A;U a4;r$0x0F;r$0x1F;r$0x80;AM$0x7629B8CB;r$0x0F;r$0x1F;r$0x80;AM$0x89D64734;U a5;r$0x0F;r$0x1F;r$0x80;AM$0x7629ACE6;r$0x0F;r$0x1F;r$0x80;AM$0x89D65319;U a6;r$0x0F;r$0x1F;r$0x80;AM$0x7627865A;r$0x0F;r$0x1F;r$0x80;AM$0x89D879A5;U a7;r$0x0F;r$0x1F;r$0x80;AM$0x7B57422D;r$0x0F;r$0x1F;r$0x80;AM$0x84A8BDD2;U a8;r$0x0F;r$0x1F;r$0x80;AM$0x7B5A569D;r$0x0F;r$0x1F;r$0x80;AM$0x84A5A962;U a9;r$0x0F;r$0x1F;r$0x80;AM$0x7B5A4905;r$0x0F;r$0x1F;r$0x80;AM$0x84A5B6FA;U aa;r$0x0F;r$0x1F;r$0x80;AM$0x7B4BB3D6;r$0x0F;r$0x1F;r$0x80;AM$0x84B44C29;U ab;r$0x0F;r$0x1F;r$0x80;AM$0x7B5415F3;r$0x0F;r$0x1F;r$0x80;AM$0x84ABEA0C;U ag;r$0x0F;r$0x1F;r$0x80;AM$0x7B4EC9F9;r$0x0F;r$0x1F;r$0x80;AM$0x84B13606;U ac;r$0x0F;r$0x1F;r$0x80;AM$0x7B4ECBAC;r$0x0F;r$0x1F;r$0x80;AM$0x84B13453;U ad;r$0x0F;r$0x1F;r$0x80;AM$0x7B51DCB6;r$0x0F;r$0x1F;r$0x80;AM$0x84AE2349;U ae;r$0x0F;r$0x1F;r$0x80;AM$0x7B5421D8;r$0x0F;r$0x1F;r$0x80;AM$0x84ABDE27;U af;r$0x0F;r$0x1F;r$0x80;AM$0x7B710325;r$0x0F;r$0x1F;r$0x80;AM$0x848EFCDA;U ah;r$0x0F;r$0x1F;r$0x80;AM$0x7B70F740;r$0x0F;r$0x1F;r$0x80;AM$0x848F08BF;U ai;a4:A$8905609,K;U	ak;a5:A$8879606,K;U	ak;a6:A$8482294,K;U	ak;a7:A$8524692,K;U	ak;a8:A$8850815,K;U	ak;a9:A$8423666,K;U	ak;aa:A	K,M;A(M)(F*1),M;W$16,M;A(M)(F*1),M;W$4,M;A(M)(F*1),M;W$20,M;A	M,K;U	ak;ab:A$8987399,K;U	ak;ac:A$8952984,K;U	ak;ad:A$8952703,K;U	ak;ae:A$9017202,K;U	ak;af:A$9023364,K;U	ak;ag:R Hp32(SB);U	aq;ah:A$8787396,K;U	ak;ai:A$8524527,K;U	ak;aj:A$8793884,K;ak:A	H,M;A	K,(F)(M*1);A$8755219,K;A	H,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn13878(SB)
B	m+0(FP),F
I	40(F),$0;V	an;B	F,D;A	44a,G;X	K,K;U	ap;al:A	K,K;A(F)(K*1),K;C	4(K),H;Q(H)(F*1),H;AA$6,H;AE	ap;A	K,H;w(F)(H*1);U	ap;am:B D,(g);A K,8a;R ·gcasmFwdFn13649(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	ao;an:X	D,D
A D,r0+16(FP)
d
ao:A	D,K;B	G,D;A	44a,G;ap:A	G,80(D);A	K,D
A D,r0+16(FP)
d
aq:U	aq

TEXT ·Fn37435(SB),$88-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AV	AL,(D);A	M,F;AF	H,M;L	M,M;V	a0;X	D,D;U	ak;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	F,60a
A	H,l3+20(FP)
A	N,l4+24(FP)
C(H)(F*1),K;B D,(g);A K,8a;R ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	ai;A	D,56a;A	60a,M;A	M,H
A	l0+8(FP),N
L	N,N;Z	a7;A	N,O;Q(O)(F*1),J;I	J,$1;V	a2;C	16(N),J;B(F)(J*1),P;s	P,H;k	P,H;AG	a2;C	8(N),T;B(F)(T*1),T;k	T,H;AE	a2;W$4,N;A(N)(F*1),N;L	N,N;Z	a1;B	H,(F)(J*1);C(P)(N*1),H;U	a3;a1:X	H,H;U	a3;a2:n$0,(F)(O*1);X	H,H;a3:L	H,H;Z	a5;L	M,M;Z	a4;B	F,72a;A	D,K;B	G,D;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	56a,D;B	72a,F;A	60a,M;a4:
A	l3+20(FP),G
L	G,G;V	a8;U	ak;a5:
A	l4+24(FP),H
L	H,H;Z	a6;C	4(H),M;A$0,(F)(M*1);A	H,H;A$14,(F)(H*1);a6:A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB);X	D,D
A D,r0+32(FP)
d
a7:B	H,64a
A	l1+12(FP),K
B	H,M;A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;B M,16a;R ·gcasmFwdFn37497(SB);B 24a,D
B	m+0(FP),F
I	40(F),$0;V	ah;B	32(F),G;Aj	D,D;Ac	ac;B	64a,H;k	D,H;AE	aa
A	l3+20(FP),F
L	F,F;Z	a9;A	56a,D;A	60a,M;B	G,F;a8:C(M)(D*1),G;A	G,K;n$0,(F)(K*1);L	M,M;Z	ak;A	D,K;U	am;a9:A	56a,D;U	ak;aa:
A	l4+24(FP),H
L	H,H;Z	ab;C	4(H),M;A$0,(G)(M*1);A	H,H;A$17,(G)(H*1);ab:B	F,D;A	56a,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB);X	D,D
A D,r0+32(FP)
d
ac:
A	l1+12(FP),K
L	K,K;V	ad
A	l4+24(FP),H
L	H,H;Z	ag;A	H,M;A$18,(G)(M*1);X	M,M;U	af;ad:B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn37471(SB);E 16a,D
A	l4+24(FP),G
L	G,G;V	ae
B	m+0(FP),F
U	ag;ae:
B	m+0(FP),F
B	32(F),H;A	D,M;A(M)(H*1),M;A	G,N;A	M,(H)(N*1);C	4(D),M;A(M)(H*1),M;B	H,D;A	G,H;B	D,G;af:W$4,H;A	M,(G)(H*1);ag:B	F,D;A	56a,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB);X	D,D
A D,r0+32(FP)
d
ah:X	D,D
A D,r0+32(FP)
d
ai:
A	l4+24(FP),G
L	G,G;Z	aj;C	4(G),K;A$0,(F)(K*1);A	G,G;A$14,(F)(G*1);aj:X	D,D
A D,r0+32(FP)
d
ak:
A D,r0+32(FP)
d
al:A	H,D;am:A	D,H;Q(F)(H*1),M;L	M,M;V	an;n$32,(F)(H*1);an:C	1(D),H;I	H,G;AE	al;A	K,D;U	ak

TEXT ·Fn37519(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AV	AL,(D);L	G,G;Z	ab
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,l3+20(FP)
u$11,M;l$3,M;I	M,$1;V	a0;A$2,F;U	a1;a0:I	M,$2;V	a2;A$4,F;a1:X	M,M;U	a5;a2:I	M,$3;V	a4;L	H,H;Z	a3;B	32(D),G;C	4(H),F;A$0,(G)(F*1);A	H,F;A$18,(G)(F*1);a3:X	D,D
A D,r0+24(FP)
d
a4:A	M,F;A$1,M;a5:
B	D,m+0(FP)
A	F,56a;A	M,60a;A$20,K;B D,(g);A K,8a;R ·gcasmFwdFn38022(SB);E 16a,D;L	D,D;V	a7
A	l3+20(FP),G
L	G,G;Z	a6
B	m+0(FP),F
B	32(F),F;C	4(G),K;A$0,(F)(K*1);A	G,G;A$14,(F)(G*1);a6:X	D,D
A D,r0+24(FP)
d
a7:A	D,52a
A	l1+12(FP),K
w	K
B	m+0(FP),D
B D,(g);A K,8a;R ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	52a,K;A	K,H;A	D,(F)(H*1);L	D,D;Z	aa;A	D,48a;B	F,72a;B	H,64a;A	D,K
A	l1+12(FP),M
B	G,D
A	l0+8(FP),G
B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	52a,D;C	16(D),F;B	72a,H;A$0,(H)(F*1);C	8(D),F;B$0,(H)(F*1);C	4(D),N
A	l1+12(FP),O
AS	O,(H)(N*1);A	48a,J;W	J,O;A	O,O;n$0,(H)(O*1);A	60a,O;L	O,O;V	a9;A(F)(H*1),M;L	M,M;V	ac;f(H)(N*1),M;L	M,M;Z	a8;B	64a,N;A(N)(H*1),O;X	G,G;A$1,K;X	J,J;U	an;a8:X	G,G;A$1,K;U	ae;a9:
A D,r0+24(FP)
d
aa:B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB);X	D,D
A D,r0+24(FP)
d
ab:X	D,D
A D,r0+24(FP)
d
ac:I	M,$5;V	ad;B	64a,G;A(G)(H*1),K
B	m+0(FP),D
B D,(g);A K,8a;R ·gcasmFwdFn38023(SB);A	52a,G;W$12,G
B	m+0(FP),D
s	32(D),G;A(G),K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	52a,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
A	l3+20(FP),G
L	G,G;Z	ab
B	m+0(FP),F
B	32(F),F;C	4(G),K;A$0,(F)(K*1);A	G,G;A$18,(F)(G*1);U	ab;ad:
A D,r0+24(FP)
d
ae:X	M,M;af:A	56a,N;I	N,$1;AI	ai;L	N,N;V	ah;A	K,N;Ag	K;AF	G,K;AA$0,K;AE	ag;A$1,G;U	al;ag:L	G,N;A$3,G;A$4,N;t	N,G;L	M,M;t	N,G;U	al;ah:I	N,$1;V	ak;L	G,G;A$1,M;A$5,G;t	G,M;L	K,K;t	M,G;U	al;ai:I	N,$3;AI	aj;L	M,M;A$2,G;A$5,M;t	M,G;U	al;aj:I	N,$5;V	ak;A$5,G;U	al;ak:A$4,G;al:A	G,(H)(F*1);A	G,M;U	ac;am:A	P,G;an:C(O)(G*1),P;A	P,P;Q(H)(P*1),P;AB	R11B,T;L	T,T;Ac	ar;I	P,$31;AG	ax;E	P,T;A	G,Y;B	T,G;A$1,c;z	G,c;L$9728,c;Z	ao;I	P,$13;SETLS	R11B;Q	R11B,P;U	ap;ao:X	P,P;ap:L	P,P;Z	aq;A	Y,G;U	ax;aq:A	Y,G;A$1,J;U	ax;ar:A	P,T;l$224,P;I	P,$192;V	as;A$1,K;X	T,T;U	au;as:A	T,Y;l$240,T;I	T,$224;V	at;A$2,K;A$1,T;U	au;at:l$248,Y;I	Y,$240;V	b2;A$3,K;X	T,T;au:C(G)(K*1),Y;I	M,Y;y	b1;C(G)(O*1),c;C	1(c),c;A	c,c;s	H,c;AB(c),c;I	c,$-64;AP	b0;I	P,$192;V	av;A	Y,G;X	K,K;U	ax;av:C(G)(O*1),P;C	2(P),P;A	P,P;s	H,P;AB(P),P;I	P,$-65;AI	az;L	T,T;Z	aw;A	Y,G;X	K,K;U	ax;aw:C(G)(O*1),P;C	3(P),P;A	P,P;s	H,P;AB(P),P;I	P,$-64;AP	ay;A	Y,G;X	K,K;ax:C	1(G),P;I	M,P;AG	am;A	J,G;U	ae;ay:X	K,K;A$1,M;A	J,G;U	af;az:X	K,K;A$1,M;A	J,G;U	af;b0:X	K,K;A$1,M;A	J,G;U	af;b1:X	K,K;A$1,M;A	J,G;U	af;b2:X	K,K;A$1,M;A	J,G;U	af

TEXT ·Fn37625(SB),$0-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AV	AL,(D);I	N,$4;AE	a0
A	H,l3+20(FP)
B	32(D),F;X	D,D;U	a3;a0:X	D,D;a1:
A D,r0+32(FP)
d
a2:A	K,D;a3:C(D)(H*1),K;C	1(K),K;A	K,K;Q(K)(F*1),O;A	O,J;l$248,O;C(D)(H*1),P;I	O,$240;V	a6;C(D)(H*1),O;C	3(O),O;A	O,O;Q(O)(F*1),T;A	T,Y;l$248,T;I	T,$248;V	a6;A	P,P;Q(P)(F*1),T;C(D)(H*1),c;C	2(c),c;A	c,c;Q(c)(F*1),H;z$8,Y;l$1792,Y;z$19,J;l$3670016,J;z$11,T;AF	J,T;AF	T,Y;AF	H,Y;L	M,M;Z	a4;C(D)(G*1),H;C(H)(Y*2),H;C	4(H),H;U	a5;a4:C(Y)(Y*1),H;C(D)(G*1),J;j	J,H;W$-4,H;a5:A	H,J;u$12,H;n	SIB,(F)(P*1);A	J,H;u$1,J;n	R10B,(F)(c*1);A	H,J;u$9,H;AF$248,H;n	SIB,(F)(O*1);u$20,J;l$7,J;AF$240,J;n	R10B,(F)(K*1);W$2,D
A	l3+20(FP),H
a6:C	2(D),K;C-4(N),O;I	O,K;AC	a2;A	K,D;U	a1

TEXT ·Fn37723(SB),$120-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AV	AL,(D);C	8(K),F;L	G,G;Z	a0;C-260(M),H;f	H,H;I	H,$65533;AE	a0;L	N,N;V	a2;a0:I	K,$-8;Z	a1;B	32(D),G;W$12,K;A$0,(G)(K*1);A	F,F;A$18,(G)(F*1);a1:X	D,D
A D,r0+32(FP)
d
a2:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
A	F,80a;A$52,K;B D,(g);A K,8a;R ·gcasmFwdFn38022(SB);E 16a,D;L	D,D;V	a4
A	l0+8(FP),G
I	G,$-8;Z	a3
B	m+0(FP),F
B	32(F),F;W$12,G;A$0,(F)(G*1);A	80a,G;A	G,G;A$14,(F)(G*1);a3:X	D,D
A D,r0+32(FP)
d
a4:A	D,84a
B	m+0(FP),D
A	l4+24(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	1(D),K;A	K,68a
B	m+0(FP),D
B D,(g);A K,8a;R ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	a6;A	60a,N;I	N,$-1;V	a5;L	D,D;U	a6;a5:A	D,76a;B	F,104a;A	D,K;A	68a,M;B	G,D
A	l4+24(FP),G
B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	76a,F;L	F,F;A	F,D
B	m+0(FP),G
B	104a,F;a6:A	84a,H;A	H,N;A	D,(F)(N*1);V	a8;B	G,D;A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
A	l0+8(FP),G
I	G,$-8;Z	a7
B	m+0(FP),F
B	32(F),F;W$12,G;A$0,(F)(G*1);A	80a,G;A	G,G;A$14,(F)(G*1);a7:X	D,D
A D,r0+32(FP)
d
a8:B	N,96a;C	28(H),N;A	N,92a;B$0,(F)(N*1);C	4(H),N
A	l2+16(FP),O
AS	O,(F)(N*1);C	40(H),N;C	48(H),O;A	O,88a;A$0,(F)(O*1);A	N,N;B$0,(F)(N*1);C	36(H),N;n$0,(F)(N*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
A$23798,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn37486(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ac;L	D,D;V	ae;B	32(F),G;B	96a,H;A(H)(G*1),K;A	K,64a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	a9;B	F,104a;A	64a,K;A	D,M;B	G,D;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB)
B	m+0(FP),G
B	104a,F;a9:B	96a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	88a,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	88a,F;A$0,(G)(F*1);A	92a,F;A(F)(G*1),K;L	K,K;Z	ab;C	1(K),F;Q(G)(F*1),F;I	F,$1;V	aa;A	K,72a;C	4(K),F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	72a,K;aa:B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;ab:A	84a,F;W$32,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn37720(SB)
B	m+0(FP),D
I	40(D),$0;Z	ad;ac:X	D,D
A D,r0+32(FP)
d
ad:A	84a,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB);X	D,D;ae:
A D,r0+32(FP)
d

TEXT ·Fn3795(SB),$104-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	G,H;A(H)(F*1),N;L	N,N;Z	aa
B	D,m+0(FP)
A	K,O;B	O,80a;A(O)(F*1),J;L	J,J;V	a2
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	H,72a;C	4(G),H;A(F)(H*1),G;w	G;A	M,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn3779(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),H
A	l0+8(FP),N
C	4(N),O;A$0,(H)(O*1);B	80a,O;A	D,(H)(O*1);L	D,D;V	a0;X	D,D;U	a7;a0:A	D,J;n$0,(H)(J*1);A(H)(O*1),J;L	J,J;V	a1;X	D,D;U	a7;a1:B	72a,P;A(H)(P*1),P;B	F,D
A	l1+12(FP),G
A	N,K
A	l2+16(FP),M
B	H,F;A	P,N;a2:C	4(G),H;A(F)(H*1),H;L	H,H;Z	a9;C	4(K),P;A(F)(P*1),T;C	2(H),Y;AT	Y;I	T,Y;AG	a8;A	H,64a;A	P,68a;C(H)(T*1),Y;C	1(Y),Y;C-4(J),c;A	c,c;A(F)(c*1),c;I	c,Y;AC	a6;A	N,60a;A	M,K;A	J,G;A	Y,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn3781(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:X	D,D
A D,r0+24(FP)
d
a4:L	D,D;V	a5;X	D,D;U	a7;a5:B	32(F),H;B	80a,N;A	D,(H)(N*1);A	68a,O;A(H)(O*1),T;A	60a,N;A	D,J;B	F,D;B	H,F;A	64a,H;a6:B	F,88a;C(J)(T*1),K;A	K,56a;A	N,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	68a,F;B	88a,H;A(H)(F*1),N;A	64a,O;W	O,N;A	N,(H)(F*1);B	80a,F;A(H)(F*1),F;W	N,F;A	F,F;n$0,(H)(F*1);A	56a,D;a7:
A D,r0+24(FP)
d
a8:X	D,D
A D,r0+24(FP)
d
a9:A	J,D
A D,r0+24(FP)
d
aa:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn3905(SB),$56-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;W$56,G;A(G)(F*1),G;I	G,$2;V	a5
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
C	20(K),G;A	G,44a;A(G)(F*1),O;C	12(K),J;A(J)(F*1),J;I	J,O;AC	a0;W$36,O;A(O)(F*1),J;L	J,J;Z	a0;C	44(K),P;A(P)(F*1),T;W$-4,T;A	T,Y;A(Y)(F*1),Y;I	Y,$24;V	a0;A	T,(F)(P*1);AH	J;A	J,(F)(O*1);a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B D,(g);A K,8a;R ·gcasmFwdFn3865(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),G
A	l0+8(FP),K
C	16(K),F;A	44a,H;A(H)(G*1),M;A(F)(G*1),F;C	52(M),N;I	F,N;AG	a4;B D,(g);A K,8a;R ·gcasmFwdFn3906(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a2;a1:X	D,D
A D,r0+32(FP)
d
a2:B	32(G),G
A	l0+8(FP),F
W$164,F;A	D,(G)(F*1);L	D,D;Z	a3;X	F,F;U	a6;a3:A	44a,F;A(F)(G*1),M;A	F,H;a4:C	52(M),F;A	F,(G)(H*1);C	12(M),K
A	l3+20(FP),H
A	H,(G)(K*1)
A	l2+16(FP),K
C	8(K),H;A(H)(G*1),H;C	72(M),N;B$0,(G)(N*1);C	84(M),N;B$0,(G)(N*1);C	80(M),N;A	K,(G)(N*1);C	68(M),K
A	l4+24(FP),N
A	N,(G)(K*1);C	64(M),K;A$0,(G)(K*1);C	60(M),K;A$2722,(G)(K*1);C	56(M),K;A	H,(G)(K*1);C	92(M),K;B$0,(G)(K*1);C	100(M),K;A$0,(G)(K*1);C	52(M),K;A$2723,(G)(K*1);U	a6;a5:X	F,F;a6:A	F,D
A D,r0+32(FP)
d

TEXT ·Fn3932(SB),$104-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	84(K),H;A	H,92a;A(H)(F*1),K;A$124,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn3780(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a1;L	D,D;Z	a0;A	D,40a;B	32(F),G
A	l0+8(FP),F
C	88(F),K;B(K)(G*1),K;C	88(D),H;B	K,(G)(H*1);C	100(F),K;B(K)(G*1),K;C	100(D),H;B	K,(G)(H*1);C	80(D),K;A$21377928,(G)(K*1);C	76(D),K;A$2752,(G)(K*1);C	72(D),K;A$2751,(G)(K*1);C	68(D),K;A$2750,(G)(K*1);C	44(D),K;C	12(D),H;C	4(D),M;C	84(D),N;C	96(F),O;C	96(D),J;C	108(F),P;C	108(D),T;C	112(F),Y;C	122(F),c;A	c,88a;C	122(D),c;A	c,84a;C	52(F),c;A	c,80a;W$116,F;A	F,76a;C	120(D),F;A	F,72a;C	116(D),F;A	F,68a;C	16(D),F;A	F,64a
A	l1+12(FP),F
C	52(F),c;A	c,60a;C	52(D),c;A	c,56a;C	60(F),c;A	c,52a;C	60(D),c;A	c,48a;C	112(F),c;A	c,44a;C	112(D),c;W$56,F;W$56,D;A$0,(G)(D*1);A$9,(G)(K*1);A$0,(G)(H*1);A$3,(G)(M*1);A	92a,K;A(K)(G*1),K;A	K,(G)(N*1);A(O)(G*1),K;A	K,(G)(J*1);A(P)(G*1),K;A	K,(G)(T*1);A(Y)(G*1),K;A	K,(G)(c*1);A	88a,K;Q(G)(K*1),K;A	84a,H;n	BL,(G)(H*1);A	80a,K;A(K)(G*1),K;A	56a,H;A	K,(G)(H*1);A	76a,K;A(K)(G*1),K;A	72a,M;AS$257,(G)(M*1);A	68a,M;A	K,(G)(M*1);A	64a,K
A	l0+8(FP),M
A	M,(G)(K*1);A	60a,K;A(K)(G*1),K;A	K,(G)(H*1);A	52a,K;A(K)(G*1),K;A	48a,H;A	K,(G)(H*1);A	44a,K;A(K)(G*1),K;A	K,(G)(c*1);A(F)(G*1),F;A	F,(G)(D*1);A	40a,D;a0:
A D,r0+16(FP)
d
a1:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn4157(SB),$56-20
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),F;A	96(D),H;A	F,M;j	H,F;B	32(D),H;I	F,$65536;AP	a0;R Hp32(SB);U	a7;a0:C-32(M),F;A	F,80(D);L	K,K;Z	a5;C	144(K),F;A(F)(H*1),M;L	M,M;Z	a5
B	D,m+0(FP)
A	K,l0+8(FP)
C	140(K),N;A(N)(H*1),O;L	O,O;Z	a1;A	F,44a;A	N,40a;A	O,K;B D,(g);A K,8a;R ·Fn4157(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H;A	40a,F;A$0,(H)(F*1);A	44a,N;A(N)(H*1),M
A	l0+8(FP),K
A	F,G;A	N,F;A	G,N;a1:C-1(M),O;A	O,(H)(F*1);I	M,$1;V	a5;A(H)(N*1),F;L	F,F;V	a4;C	120(K),F;A(F)(H*1),M;AA$0,M;AC	a2;A	F,44a;C	16(K),G;A	G,40a;A(G)(H*1),K;B D,(g);A K,8a;R ·gcasmFwdFn3770(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),H;A	40a,F;A	D,(H)(F*1);A	44a,F;A(F)(H*1),M;B	G,D
A	l0+8(FP),K
a2:AA$1,M;AC	a3;C	20(K),G;A	G,44a;A(H)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn3770(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	32(G),H;A	44a,F;A	D,(H)(F*1);B	G,D
A	l0+8(FP),K
a3:C	28(K),F;A(F)(H*1),K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn3778(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),G
A	l0+8(FP),F
W$36,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn3760(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),G
A	l0+8(FP),F
W$40,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn3760(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),G
A	l0+8(FP),F
W$64,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn4330(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a6;B	32(D),H
A	l0+8(FP),K
a4:C	44(K),F;A	F,44a;A(F)(H*1),K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn3743(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a6;B	32(F),G;A	44a,H;A	D,(G)(H*1);B	F,D
A	l0+8(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn4330(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a6;B	G,D;a5:W$32,80(D);X	D,D
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d
a7:U	a7

TEXT ·Fn4281(SB),$0-20
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),G;C	16(K),F;A(F)(G*1),F;C	8(F),K;A(K)(G*1),K;L	K,K;Z	a0;A	F,F;A(F)(G*1),F;U	a3;a0:X	D,D;a1:
A D,r0+16(FP)
d
a2:AH	K;W$4,F;a3:A	F,H;A(H)(G*1),H;W$4,H;A(H)(G*1),H;C-31(H),M;I	M,$82;AI	a5;I	M,$13;AI	a4;I	H,$31;Z	a8;I	H,$44;V	a7;U	a8;a4:I	H,$53;Z	a8;I	H,$101;Z	a8;I	H,$113;V	a7;U	a8;a5:I	M,$126;AI	a6;C-142(H),N;I	N,$1;y	a8;I	H,$145;Z	a8;I	M,$123;Ac	a7;U	a8;a6:C-179(H),M;I	M,$1;y	a8;C-184(H),M;I	M,$2;y	a8;I	H,$189;Z	a8;a7:I	K,$1;V	a2;U	a0;a8:A$1,D;U	a1

TEXT ·Fn4282(SB),$64-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	16(K),H;A(H)(F*1),N;C	8(N),O;A(F)(O*1),O;L	O,O;V	a9;X	M,M;a0:A	H,52a;A	N,N;A(N)(F*1),N;C(N)(M*4),N;C-4(N),N;A	N,N;A(N)(F*1),N;C	4(N),O;A(O)(F*1),O;I	O,$145;V	a1;W$12,N;A(N)(F*1),N;I	N,$2;Z	a2;a1:
B	D,m+0(FP)
C	36(K),H;A(H)(F*1),K;A$22,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn4291(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),F;A	52a,H;a2:A(F)(H*1),D;C	8(D),G;A(F)(G*1),K;L	K,K;Z	a4;A	D,D;A(D)(F*1),D;C(D)(K*4),D;C-4(D),D;U	a6;a3:
d
a4:
d
a5:AH	K;W$-4,D;a6:A	D,H;A(H)(F*1),H;C	4(H),M;A(F)(M*1),M;I	M,$145;V	a7;W$12,H;A(F)(H*1),H;I	H,$2;Z	a8;a7:I	K,$1;V	a5;A$0,(F)(G*1);U	a4;a8:C-1(K),D;A	D,(F)(G*1);U	a4;a9:A	N,J;A(J)(F*1),J;C(J)(O*4),O;C-4(O),O;A	O,O;A(O)(F*1),O;C	4(O),J;A(J)(F*1),J;C-113(J),P;I	P,$30;AI	aa;I	J,$113;Z	ad;C-114(J),O;I	O,$27;y	af;I	P,$29;AP	ad;U	ac;aa:I	P,$32;AI	ab;I	J,$144;Z	af;I	J,$145;V	ac;W$12,O;A(O)(F*1),O;I	O,$2;V	ad;U	af;ab:I	P,$40;AN	af;C-154(J),O;I	O,$3;y	ad;ac:I	J,$44;Z	ad;I	J,$53;V	af;ad:W$8,N;A(N)(F*1),O;L	O,O;Z	ae;AH	O;A	O,(F)(N*1);ae:A(H)(F*1),N;C	8(N),O;A(F)(O*1),O;L	O,O;V	a9;af:C	8(N),O;A(O)(F*1),M;U	a0

TEXT ·Fn4430(SB),$104-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;L	M,M;Z	a7;C	16(K),O;A(O)(F*1),O;I	H,$22922128;Z	a0;I	G,O;AC	a7;a0:
B	D,m+0(FP)
C	20(H),J;A(J)(F*1),J;l$7,J;L	J,J;Z	a4;AK	J,G;I	O,G;y	a3;AK	M,J;j	G,O;C(G)(K*1),H;C	20(H),H;I	J,O;CMOVLCS	J,O;I	O,$2;AC	a2;L	O,O;V	a1;B	·_consts+40(SB),G;A(F)(G*1),D
A D,r0+24(FP)
d
a1:A	H,G;Q(F)(G*1),G;B	·_consts+128(SB),K;C(K)(G*4),G;A	G,G;A(G)(F*1),D
A D,r0+24(FP)
d
a2:A	H,76a;A	O,84a;A	O,K;A$1,G;A$24,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11465(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a5;A	D,80a;B	32(F),H;B	H,88a;C	16(D),N;A	84a,M;A	M,(H)(N*1);C	8(D),N;B$0,(H)(N*1);A	D,N;B$94489280513,O;B	O,(H)(N*1);C	20(D),K;B	F,D;A	76a,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	84a,F;A	80a,D;C(D)(F*1),F;C	20(F),F;A	F,F;B	88a,H;n$0,(H)(F*1)
A D,r0+24(FP)
d
a3:B	·_consts+40(SB),G;A(F)(G*1),D
A D,r0+24(FP)
d
a4:W$20,K;A	H,N;A	M,H;A	G,M;A	O,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn4424(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:X	D,D
A D,r0+24(FP)
d
a6:
A D,r0+24(FP)
d
a7:B	·_consts+40(SB),G;A(F)(G*1),D
A D,r0+24(FP)
d

TEXT ·Fn4787(SB),$104-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),H;A(H)(F*1),H;L	H,H;V	a8;C	16(K),H;A(H)(F*1),H;C-16(H),N;A	N,O;A(O)(F*1),J;L	J,J;V	a0;X	K,K;A$9058008,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a9
d
a0:
A	G,l1+12(FP)
A	H,64a;A	N,60a;B	O,88a;C-8(H),G;A	G,G;B	G,80a;B$0,(F)(G*1);B D,(g);R ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F
A	l1+12(FP),H
C	8(H),N;A	N,68a;A$775,(F)(N*1);A	H,N;B	N,72a;A	D,(F)(N*1);B	G,D;A	60a,K;A$3554,G;X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn4785(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),G;A	64a,H;W$-4,H;A	H,H;A$0,(G)(H*1);B	80a,M;A	D,(G)(M*1);I	D,$15;AI	a1;L	D,D;Z	a7;I	D,$15;Z	a7;U	a2;a1:C-21(D),M;I	M,$1;y	a7;I	D,$24;Z	a7;I	D,$32;Z	a7;a2:B	88a,M;A(M)(G*1),M;L	M,M;V	a3;X	M,M;U	a5;a3:W$540,M;A(M)(G*1),M;L	M,M;V	a4;X	M,M;U	a5;a4:W$24,M;A(M)(G*1),M;a5:A	M,(G)(H*1)
A	l1+12(FP),H
W$9,H;Q(G)(H*1),H;L	H,H;Z	a6;B	72a,H;A(G)(H*1),M;A(M)(G*1),N;C-1(N),O;A	O,(G)(M*1);I	N,$1;V	a6;A(H)(G*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),G;a6:A	68a,D;A$2,(G)(D*1);a7:
d
a8:B D,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	aa;a9:
d
aa:
d

TEXT ·Fn4871(SB),$152-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B l3+24(FP),H
B	32(D),F;A	80(D),P;A	P,104a;C-16(P),T;A	T,108a;A	T,80(D);A	K,Y;A(Y)(F*1),K;A	K,112a;Aj	H,H;AI	a0;X	H,H;U	a1;a0:k	H,$2592001;AE	a1
B	H,l3+24(FP)
C-32(P),H;A	H,80(D);C-24(P),H;A	H,116a;B$0,(F)(H*1);C-24(P),M;X	K,K;A$1000000000,G;B D,(g);A K,8a;B G,16a;A M,24a;R ·gcasmFwdFn37745(SB);E 32a,D
B	m+0(FP),F
B	32(F),H;A	116a,N;B(H)(N*1),N;Ar$1,N;B$-8543223759426509416,D;B	F,G;MULQ	N;Ar$28,F
B	l3+24(FP),N
s	N,F;A	108a,N;A	N,80(G);B	G,D
A	l1+12(FP),G
A	112a,K
A	l2+16(FP),M
A	104a,P;A	N,T;B	F,O;B	H,F;B	O,H;a1:L	K,K;Z	a4;B	H,128a;B	·_consts+136(SB),Y;Q(F)(Y*1),Y;I	Y,$1;Z	a2;A$1,N;U	a3;a2:A$29,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn36448(SB);B 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;B	D,136a;B	F,D;A	112a,K;A$21,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn36448(SB);B 16a,D
B	m+0(FP),F
I	40(F),$0;V	a5;Ad	1(D),P;B	136a,T;Ak	P,T;B	32(F),P;INCQ	T;B	F,D
A	l1+12(FP),G
A	112a,K;B	128a,H
A	l2+16(FP),M
B	T,N;B	P,F;A	104a,P;A	108a,T;a3:Ad	1(N),Y;U	a9;a4:X	K,K;A$2,G;A$8883298,M;A	K,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:X	D,D
A D,r0+32(FP)
d
a6:A$-1,D;a7:A	104a,G;A	G,80(F)
A D,r0+32(FP)
d
a8:B	32(D),P
A	l1+12(FP),G
A	112a,K;B	128a,H
A	l2+16(FP),M
B	F,Y;B	P,F;a9:B	Y,120a;C	16(G),P;A(P)(F*1),P;C	16(M),T;A(T)(F*1),N;W$20,G;C	20(M),F;A	P,M;B	H,O;X	J,J;A	F,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;B O,32a;A J,40a;R ·gcasmFwdFn36551(SB);E 48a,D
B	m+0(FP),F
I	40(F),$0;V	a5;L	D,D;Z	ad;B	32(F),N;A	112a,O;C	540(O),J;A(J)(N*1),J;L	J,J;Z	ab;C	28(J),P;A(N)(P*1),P;L	P,P;Z	aa;C	32(J),P;Q(P)(N*1),P;L	P,P;Z	aa;W$32,J;U	ac;aa:C	20(J),G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn36554(SB);E 16a,D
B	m+0(FP),G
B	32(G),N;B	G,F;A	D,J;U	ac;ab:B	F,D;X	K,K;B D,(g);A K,8a;R ·gcasmFwdFn36554(SB);E 16a,D
B	m+0(FP),G
B	32(G),N;B	G,F;A	D,J;ac:A	108a,H;A	H,O;A	J,(N)(O*1);B	F,D;X	K,K;A$2,G;A$8630733,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;V	a5;B	120a,F;DECQ	F;k	F,$1;AI	a8;B	D,F;U	a6;ad:X	D,D;U	a7

TEXT ·Fn4911(SB),$64-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	16(K),H;A	H,52a;B(F)(H*1),N;Aj	N,N;AN	a0
A	M,l2+16(FP)
B	·_consts+144(SB),N;W	K,N;A(F)(N*1),N;L	N,N;V	a9;X	F,F;U	a4;a0:A	K,N;A(N)(F*1),N;a1:A	N,48a;A	M,H;A	N,(F)(H*1);I	G,$65536;A$65536,F;A	G,K;CMOVLCC	F,K;B D,(g);A K,8a;R ·gcasmFwdFn13257(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),G;A	48a,F;C	8(F),K;A$775,(G)(K*1);A	F,F;A	D,(G)(F*1)
A	l1+12(FP),F
L	F,F;Z	a2;A	52a,K;B(K)(G*1),H;Ad	1(H),M;B	M,(G)(K*1)
A	l0+8(FP),K
C(K)(H*8),K;C	24(K),K;A	K,K;A	F,F;B	F,(G)(K*1);a2:X	D,D
A D,r0+24(FP)
d
a3:X	D,D
A D,r0+24(FP)
d
a4:A	F,44a;A$16400,K;B D,(g);A K,8a;R ·gcasmFwdFn11454(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F;C	8(D),H;A$0,(F)(H*1);A	D,H;B$0,(F)(H*1);B	·_consts+152(SB),H
A	l0+8(FP),M
W	M,H;A(F)(H*1),N;L	N,N;V	a5;A	D,(F)(H*1);U	a6;a5:A	44a,H;W$8,H;A	D,(F)(H*1);a6:B	·_consts+144(SB),H;W	M,H;A	D,(F)(H*1);X	K,K;a7:A	D,H;Ad	1(K),O;B	O,(F)(H*1);z$4,K;C(D)(K*1),N;C	16(N),N;B	G,D
A	l1+12(FP),G
A	l2+16(FP),M
U	a1;a8:A	O,N;a9:A	N,O;B(O)(F*1),O;k	O,$1024;V	aa;C	8(N),O;A(O)(F*1),O;L	O,O;V	a8;A	N,F;U	a4;aa:B	D,G;A	K,M;A	N,D;B	O,K;U	a7

TEXT ·Fn4963(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),F;A	H,N;j	F,N;I	N,$65536;AP	a0;R Hp32(SB);U	a7;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,56a;B	32(D),F;C-48(H),N;A	N,60a;A	N,80(D);C	28(K),N;A(N)(F*1),N;C	24(K),O;Q(F)(O*1),O;B	·_consts+160(SB),J;A(J)(F*1),J;C-12(H),P;A	J,(F)(P*1);C-16(H),J;C-4(H),P;A	P,(F)(J*1);W$-16,H;C	16(K),F;I	O,$8;A$0,G;AZ	F,G;A	N,K;A$9242667,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a4;B	32(F),H;A	56a,M;C-4(M),N;A(H)(N*1),N;A(N)(H*1),N;C-8(N),O;A	O,O;A(O)(H*1),O;L	O,O;Z	a2;C	8(O),J;A(H)(J*1),J;I	J,$1;y	a1;A	O,N;A(N)(H*1),K;C	76(K),N;s	N,H;E(H),H;B	64(F),N;k	N,H;y	a6;B	56(F),N;AD$4,H;B(N)(H*1),D;B	8(N)(H*1),H;B	Ty4(SB),N;k	D,N;V	a5;B(H),G;B	F,D;B	H,F;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F
A	l1+12(FP),K
C	8(K),H;A$4,(F)(H*1);A	K,K;A	D,D;B	D,(F)(K*1);B	G,F;U	a4;a1:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;C-32(M),O;A	N,(H)(O*1);W$-32,M;B	F,D;X	K,K;A$9022407,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	a4;a2:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;A	60a,M;A	M,O;A	N,(H)(O*1);B	F,D;X	K,K;A$9048228,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:A	56a,D;A	D,80(F)
d
a5:B	N,K;B	Ty5(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn4978(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),F;A	H,N;j	F,N;I	N,$65536;AP	a0;R Hp32(SB);U	a7;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,56a;B	32(D),F;C-48(H),N;A	N,60a;A	N,80(D);C	28(K),N;A(N)(F*1),N;C	24(K),O;Q(F)(O*1),O;B	·_consts+168(SB),J;A(J)(F*1),J;C-12(H),P;A	J,(F)(P*1);C-16(H),J;C-4(H),P;A	P,(F)(J*1);W$-16,H;C	16(K),F;I	O,$8;A$0,G;AZ	F,G;A	N,K;A$9242667,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a4;B	32(F),H;A	56a,M;C-4(M),N;A(N)(H*1),N;A(N)(H*1),N;C-8(N),O;A	O,O;A(O)(H*1),O;L	O,O;Z	a2;C	8(O),J;A(H)(J*1),J;I	J,$1;y	a1;A	O,N;A(N)(H*1),N;A(N)(H*1),K;C	4(K),N;A(N)(H*1),N;W$24,N;s	N,H;E(H),H;B	64(F),N;k	N,H;y	a6;B	56(F),N;AD$4,H;B(N)(H*1),D;B	8(N)(H*1),H;B	Ty4(SB),N;k	D,N;V	a5;B(H),G;B	F,D;B	H,F;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F
A	l1+12(FP),K
W$8,K;L	D,D;A$2,D;A$3,H;t	H,D;A	D,(F)(K*1);B	G,F;U	a4;a1:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;C-32(M),O;A	N,(H)(O*1);W$-32,M;B	F,D;X	K,K;A$9022407,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	a4;a2:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;A	60a,M;A	M,O;A	N,(H)(O*1);B	F,D;X	K,K;A$9048228,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:A	56a,D;A	D,80(F)
d
a5:B	N,K;B	Ty5(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn4980(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),F;A	H,N;j	F,N;I	N,$65536;AP	a0;R Hp32(SB);U	a7;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,56a;B	32(D),F;C-48(H),N;A	N,60a;A	N,80(D);C	28(K),N;A(N)(F*1),N;C	24(K),O;Q(F)(O*1),O;B	·_consts+160(SB),J;A(J)(F*1),J;C-12(H),P;A	J,(F)(P*1);C-16(H),J;C-4(H),P;A	P,(F)(J*1);W$-16,H;C	16(K),F;I	O,$8;A$0,G;AZ	F,G;A	N,K;A$9242667,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a4;B	32(F),H;A	56a,M;C-4(M),N;A(H)(N*1),N;A(N)(H*1),N;C-8(N),O;A	O,O;A(O)(H*1),O;L	O,O;Z	a2;C	8(O),J;A(H)(J*1),J;I	J,$1;y	a1;A	O,N;A(N)(H*1),K;C	60(K),N;s	N,H;E(H),H;B	64(F),N;k	N,H;y	a6;B	56(F),N;AD$4,H;B(N)(H*1),D;B	8(N)(H*1),H;B	Ty4(SB),N;k	D,N;V	a5;B(H),G;B	F,D;B	H,F;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F
A	l1+12(FP),K
C	8(K),H;A$4,(F)(H*1);A	K,K;A	D,D;B	D,(F)(K*1);B	G,F;U	a4;a1:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;C-32(M),O;A	N,(H)(O*1);W$-32,M;B	F,D;X	K,K;A$9022407,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	a4;a2:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;A	60a,M;A	M,O;A	N,(H)(O*1);B	F,D;X	K,K;A$9048228,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:A	56a,D;A	D,80(F)
d
a5:B	N,K;B	Ty5(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn4998(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),F;A	H,N;j	F,N;I	N,$65536;AP	a0;R Hp32(SB);U	a7;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,56a;B	32(D),F;C-48(H),N;A	N,60a;A	N,80(D);C	28(K),N;A(N)(F*1),N;C	24(K),O;Q(F)(O*1),O;B	·_consts+168(SB),J;A(J)(F*1),J;C-12(H),P;A	J,(F)(P*1);C-16(H),J;C-4(H),P;A	P,(F)(J*1);W$-16,H;C	16(K),F;I	O,$8;A$0,G;AZ	F,G;A	N,K;A$9242667,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a4;B	32(F),H;A	56a,M;C-4(M),N;A(N)(H*1),N;A(N)(H*1),N;C-8(N),O;A	O,O;A(O)(H*1),O;L	O,O;Z	a2;C	8(O),J;A(H)(J*1),J;I	J,$1;y	a1;A	O,N;A(N)(H*1),N;A(N)(H*1),K;C	4(K),N;A(N)(H*1),N;W$40,N;s	N,H;E(H),H;B	64(F),N;k	N,H;y	a6;B	56(F),N;AD$4,H;B(N)(H*1),D;B	8(N)(H*1),H;B	Ty4(SB),N;k	D,N;V	a5;B(H),G;B	F,D;B	H,F;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F
A	l1+12(FP),K
W$8,K;L	D,D;A$3,D;A$2,H;t	H,D;A	D,(F)(K*1);B	G,F;U	a4;a1:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;C-32(M),O;A	N,(H)(O*1);W$-32,M;B	F,D;X	K,K;A$9022407,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	a4;a2:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;A	60a,M;A	M,O;A	N,(H)(O*1);B	F,D;X	K,K;A$9048228,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:A	56a,D;A	D,80(F)
d
a5:B	N,K;B	Ty5(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn5007(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),F;A	H,N;j	F,N;I	N,$65536;AP	a0;R Hp32(SB);U	a7;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,56a;B	32(D),F;C-48(H),N;A	N,60a;A	N,80(D);C	28(K),N;A(N)(F*1),N;C	24(K),O;Q(F)(O*1),O;B	·_consts+168(SB),J;A(J)(F*1),J;C-12(H),P;A	J,(F)(P*1);C-16(H),J;C-4(H),P;A	P,(F)(J*1);W$-16,H;C	16(K),F;I	O,$8;A$0,G;AZ	F,G;A	N,K;A$9242667,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;I	D,$-1;Z	a4;B	32(F),H;A	56a,M;C-4(M),N;A(N)(H*1),N;A(N)(H*1),N;C-8(N),O;A	O,O;A(O)(H*1),O;L	O,O;Z	a2;C	8(O),J;A(H)(J*1),J;L	J,J;Z	a1;A	O,N;A(N)(H*1),N;A(N)(H*1),K;C	4(K),N;A(N)(H*1),N;W$108,N;s	N,H;E(H),H;B	64(F),N;k	N,H;y	a6;B	56(F),N;AD$4,H;B(N)(H*1),D;B	8(N)(H*1),H;B	Ty4(SB),N;k	D,N;V	a5;B(H),G;B	F,D;B	H,F;q$-32;R	G;q$32
B	m+0(FP),G
I	40(G),$0;V	a3;B	32(G),F
A	l1+12(FP),K
C	8(K),H;A$4,(F)(H*1);A	K,K;A	D,D;B	D,(F)(K*1);B	G,F;U	a4;a1:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;C-32(M),O;A	N,(H)(O*1);W$-32,M;B	F,D;X	K,K;A$9022407,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	a4;a2:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;A	60a,M;A	M,O;A	N,(H)(O*1);B	F,D;X	K,K;A$9048228,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
d
a4:A	56a,D;A	D,80(F)
d
a5:B	N,K;B	Ty5(SB),G;R	Tsig(SB);a6:R	Tbnd(SB);a7:U	a7

TEXT ·Fn5024(SB),$96-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),K;A	K,68a;C-48(K),F;A	F,72a;C-20(K),N;s	32(D),N;A	F,80(D);A	H,(N);W$-24,K;A	M,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13849(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;B	·_consts+176(SB),N;Q(F)(N*1),N;AA$1,N;AE	a0;A	72a,H;A	H,N
A	l0+8(FP),O
A	O,(F)(N*1);A	68a,N;C-44(N),O
A	l1+12(FP),J
A	J,(F)(O*1);C-24(N),O;A	O,84a;A(O)(F*1),O;W$-40,N;A	O,(F)(N*1);X	K,K;A$2,G;A$8632170,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),G;A	84a,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;V	a2;U	a3;a0:B	·_consts+184(SB),H;A(F)(H*1),G;A	68a,K;W$-16,K;A	K,80a;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;A	68a,O;C-24(O),J;A	J,84a;A(J)(F*1),N;L	N,N;Z	a1;B	·_consts+184(SB),J;A(F)(J*1),K;W$-16,O;A(O)(F*1),G;A$8965495,M;A$7,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11637(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;A	68a,O;a1:B	·_consts+184(SB),J;A(F)(J*1),K;W$-16,O;A	O,76a;A(F)(O*1),G
A	l0+8(FP),F
L	F,F;A$9432357,N;t	F,N;A$8891539,M;A$8,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11637(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),G;A	84a,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;B	·_consts+184(SB),O;A(F)(O*1),K;A	76a,O;A(O)(F*1),G
A	l1+12(FP),F
E	F,N;A$8984818,M;A$4,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;B N,24a;R ·gcasmFwdFn11635(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;A	80a,K;B D,(g);A K,8a;R ·gcasmFwdFn11994(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	68a,D;A	D,80(G)
d

TEXT ·Fn5084(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,O;j	N,H;I	H,$65536;AP	a0;R Hp32(SB);U	ab;a0:
B	D,m+0(FP)
A	O,60a;B	32(D),H;C-16(O),N;A	N,80(D);A	K,J;A(J)(H*1),J;L	J,J;V	a2;L	M,M;Z	a1;A$-1,G;U	a8;a1:C	24(K),F;A(F)(H*1),F;W$4,F;A(F)(H*1),F;A	N,O;A	F,(H)(O*1);X	K,K;A$9048228,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;B	F,D;A	60a,O;A$-1,G;U	a8;a2:C	8(J),N;A(H)(N*1),N;L	N,N;V	a4;L	M,M;Z	a3;A$-1,G;U	a8;a3:X	K,K;A$8505515,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;B	F,D;A	60a,O;A$-1,G;U	a8;a4:A	J,M;A(H)(M*1),M;A(M)(H*1),K;C	4(K),M;A(M)(H*1),M;W$112,M;s	M,H;E(H),H;B	64(D),M;k	M,H;y	aa;B	56(D),M;AD$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty4(SB),H;k	N,H;V	a9
A	G,l1+12(FP)
B(F),G;q$-24;R	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a5;A	D,48a;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;A	D,56a;C	28(D),K;l$-8,K
B	m+0(FP),D
B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:X	D,D
A D,r0+24(FP)
d
a6:B	32(G),F;C	16(D),H;A	56a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);L	M,M;Z	a7;A	D,52a;B	F,64a;C	20(D),K;B	G,D;A	48a,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	52a,D
B	m+0(FP),G
B	64a,F;A	56a,M;a7:
A	l1+12(FP),K
C	8(K),H;A$262,(F)(H*1);A	K,K;A	D,(F)(K*1);C(D)(M*1),K;C	20(K),K;A	K,K;n$0,(F)(K*1);B	G,D;A	60a,O;X	G,G;a8:A	O,80(D);A	G,D
A D,r0+24(FP)
d
a9:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:U	ab

TEXT ·Fn5086(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,O;j	N,H;I	H,$65536;AP	a0;R Hp32(SB);U	ab;a0:
B	D,m+0(FP)
A	O,60a;B	32(D),H;C-16(O),N;A	N,80(D);A	K,J;A(J)(H*1),J;L	J,J;V	a2;L	M,M;Z	a1;A$-1,G;U	a8;a1:C	24(K),F;A(F)(H*1),F;W$4,F;A(F)(H*1),F;A	N,O;A	F,(H)(O*1);X	K,K;A$9048228,G;A	N,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;B	F,D;A	60a,O;A$-1,G;U	a8;a2:C	8(J),N;A(H)(N*1),N;L	N,N;V	a4;L	M,M;Z	a3;A$-1,G;U	a8;a3:X	K,K;A$8505515,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a5;B	F,D;A	60a,O;A$-1,G;U	a8;a4:A	J,M;A(H)(M*1),M;A(M)(H*1),K;C	4(K),M;A(M)(H*1),M;W$116,M;s	M,H;E(H),H;B	64(D),M;k	M,H;y	aa;B	56(D),M;AD$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty4(SB),H;k	N,H;V	a9
A	G,l1+12(FP)
B(F),G;q$-24;R	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a5;A	D,48a;A	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;A	D,56a;C	28(D),K;l$-8,K
B	m+0(FP),D
B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:X	D,D
A D,r0+24(FP)
d
a6:B	32(G),F;C	16(D),H;A	56a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);L	M,M;Z	a7;A	D,52a;B	F,64a;C	20(D),K;B	G,D;A	48a,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);A	52a,D
B	m+0(FP),G
B	64a,F;A	56a,M;a7:
A	l1+12(FP),K
C	8(K),H;A$262,(F)(H*1);A	K,K;A	D,(F)(K*1);C(D)(M*1),K;C	20(K),K;A	K,K;n$0,(F)(K*1);B	G,D;A	60a,O;X	G,G;a8:A	O,80(D);A	G,D
A D,r0+24(FP)
d
a9:B	N,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);aa:R	Tbnd(SB);ab:U	ab

TEXT ·Fn5186(SB),$80-24
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	96(D),N;A	F,O;j	N,F;I	F,$65536;AP	a0;R Hp32(SB);U	ad;a0:
B	D,m+0(FP)
B	32(D),F;C-32(O),N;A	N,80(D);C	4(K),N;A(N)(F*1),N;AA$22,N;AC	a4;A	K,N;A(F)(N*1),O;L	O,O;Z	a2;C	316(G),J;A(F)(J*1),J;A	O,P;j	J,O;A	O,(F)(N*1);I	J,P;Z	a1;C(H)(O*1),N;U	a3;a1:X	N,N;U	a3;a2:X	N,N;a3:A	N,O;A(O)(F*1),F;L	F,F;Z	a9
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,60a;A	F,52a;C	4(N),O;U	ac;a4:AA$24,N;AC	a9;A	K,H;A(F)(H*1),K;L	K,K;V	a5;X	K,K;U	a8;a5:B	·_consts+192(SB),N;A(N)(F*1),N;C	152(N),O;A(O)(F*1),O;I	O,K;AG	a6;W$156,N;A(N)(F*1),N;I	N,K;AG	a7;a6:W$316,G;A(F)(G*1),G;j	G,K;U	a8;a7:B	H,64a;A	M,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn5171(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	aa;B	32(F),G;B	64a,H;A	D,K;B	F,D;B	G,F;a8:A	K,(F)(H*1);a9:W$32,80(D)
d
aa:
d
ab:
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),M
A	F,O;ac:A	O,56a;A	O,K;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn5186(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;A	56a,F;W$8,F;A	52a,N;A	60a,O;C(O)(N*8),J;C	4(J),J;I	J,F;AG	ab;U	a9;ad:U	ad

TEXT ·Fn5395(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),M;A	96(D),F;A	M,H;j	F,H;I	H,$65536;AP	a0;R Hp32(SB);U	aj;a0:
B	D,m+0(FP)
A	M,56a;B	32(D),F;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),N;L	N,N;V	a3;C	16(K),N;A(N)(F*1),N;C-32(N),O;A	O,O;A(O)(F*1),J;L	J,J;V	a1;W$16,N;A(N)(F*1),N;W$4,N;A(N)(F*1),N;A	H,O;W$20,N;A	N,(F)(O*1);X	K,K;A$9022203,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	a5;a1:
A	G,l1+12(FP)
A	N,52a;B	O,72a;B D,(g);R ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a4;B	32(G),F
A	l1+12(FP),K
C	8(K),H;A$775,(F)(H*1);A	K,H;B	H,64a;A	D,(F)(H*1);A	52a,F;W$-88,F;A	F,48a;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11571(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;A	48a,N;A	N,N;Q(N)(H*1),N;L	N,N;Z	a2;A	52a,G;C-87(G),O;A$9432357,F;A$5,K;U	ae;a2:A$9432357,G;X	F,F;U	a6;a3:B D,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a4;B	G,F;U	a5;a4:
d
a5:A	56a,D;A	D,80(F)
d
a6:A	G,N;Q(N)(H*1),N;I	F,N;Z	a7;B	72a,N;A(H)(N*1),K;A	K,N;A(N)(H*1),N;W$36,N;A(N)(H*1),N;L	N,N;Z	a7;B	64(D),H;E	N,N;k	H,N;y	ac;B	56(D),H;AD$4,N;B(H)(N*1),O;B	8(H)(N*1),F;B	Ty15(SB),H;k	O,H;V	ab;B(F),H;A	52a,G;W$-96,G
A	l1+12(FP),M
q$-24;R	H;q$24
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),H;a7:B	64a,G;A(H)(G*1),G;W$24,G;A(G)(H*1),G;I	G,$2;AN	a8;B	D,F;U	a5;a8:W$-3,G;AT	G;I	G,$1;A$1,F;CMOVLLE	F,G;U	aa;a9:AH	G;aa:A	G,60a
A	l1+12(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn11566(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;A	60a,G;I	G,$1;V	a9;B	D,F;U	a5;ab:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ac:R	Tbnd(SB);ad:w	O;AH	K;A	J,F;ae:A	F,J;Q(J)(H*1),J;I	N,J;V	ah;L	J,J;Z	ag;L	K,K;Z	af;A	O,N;Q(N)(H*1),N;C	1(F),J;L	N,N;V	ad;X	N,N;U	ai;af:A	F,J;U	ai;ag:A	F,J;U	ai;ah:A	F,J;ai:A	J,G;A	N,F;U	a6;aj:U	aj

TEXT ·Fn5796(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(O)(F*1),O;I	O,$2;AC	a7;L	O,O;V	a0;X	N,N;U	a1;a0:C	56(K),O;Q(O)(F*1),O;C	48(K),J;I	O,$7;V	a6;A	J,N;A(N)(F*1),N;a1:C	16(K),O;A(O)(F*1),O;C	20(O),J;A(F)(J*1),J;A(J)(F*1),J;j	J,O;A	O,O;A(O)(F*1),K;L	K,K;Z	a5;C	248(K),O;Q(O)(F*1),O;L	O,O;Z	a2;A$1,F;U	a3;a2:C	256(K),O;A(F)(O*1),F;L	F,F;AO	DL;Q	DL,F;a3:L	F,F;Z	a4;W$240,K;A	N,M;A$9142767,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn5835(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;a4:
d
a5:B	·_consts+200(SB),N;A(N)(F*1),K;X	G,G;A$8520894,M;X	H,H;B D,(g);A K,8a;B G,16a;A M,24a;A H,28a;R ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a9
d
a6:A$9,G;A$1,F;A$6,K;U	a8;a7:X	K,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$1,G;X	F,F;X	K,K;X	J,J;a8:X	M,M;A	K,H;A	J,N;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a9
d
a9:
d

TEXT ·Fn6029(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),H;A(H)(F*1),H;L	H,H;V	a0
A	G,l1+12(FP)
B	·_consts+208(SB),H;B	·_consts+216(SB),M;A(F)(M*1),M;A(F)(H*1),K;L	M,M;AN	a2;A	K,40a;C	4(K),H;U	a9;a0:B D,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a1
d
a1:
d
a2:B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	·_consts+216(SB),F;A$0,(G)(F*1);B	·_consts+208(SB),F;A$0,(G)(F*1);B	·_consts+224(SB),F;B	·_consts+232(SB),H;A(G)(H*1),M;A(F)(G*1),F;L	M,M;AN	a3;A	F,44a;X	K,K;U	a7;a3:A$0,(G)(H*1);L	F,F;Z	a5;a4:A	F,D;A$0,(G)(D*1);a5:
A	l1+12(FP),D
W$8,D;A$3,(G)(D*1)
d
a6:A	52a,H;W$4,H;A	F,K;A	H,F;a7:A	F,52a;A	K,32a;A	F,F;B	F,56a;A(G)(F*1),F;A(G)(F*1),K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	56a,F;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	32a,F;w	F;B	·_consts+232(SB),H;A(G)(H*1),M;I	M,F;AI	a6;A$0,(G)(H*1);A	44a,F;U	a4;a8:
B	m+0(FP),D
B	32(D),F;C-1(G),M;A	48a,H;W$8,H;a9:A	H,48a;A	M,36a;A	H,G;A(F)(G*1),K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB);A	36a,G;I	G,$1;V	a8
B	m+0(FP),D
A	40a,K;U	a2

TEXT ·Fn6285(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-16(H),N;A	N,80(D);C	28(K),O;A(O)(F*1),O;C	24(K),J;Q(J)(F*1),J;B	·_consts+240(SB),P;A(P)(F*1),P;C-12(H),T;A	P,(F)(T*1);A	N,P;C-4(H),T;A	T,(F)(P*1);C	16(K),F;I	J,$8;A$0,G;AZ	F,G;A	O,K;A$9242667,M;A	N,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·Fn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),H;I	D,$-1;V	a0
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);A	60a,N;U	a6;a0:A	60a,N;C-4(N),O;A(O)(H*1),O;C	8(O),J;Q(J)(H*1),J;I	J,$8;V	a3;A	O,O;A(O)(H*1),O;W$-8,O;A	O,O;A(O)(H*1),O;L	O,O;Z	a3;C	148(O),D;f(H)(D*1),D;AA$1,D;AC	a1
A	l1+12(FP),D
C	8(D),G;A$4,(H)(G*1);A	D,D;B$2,(H)(D*1);U	a6;a1:AA$0,D;AC	a2
A	l1+12(FP),D
C	8(D),G;A$4,(H)(G*1);A	D,D;B$1,(H)(D*1);U	a6;a2:
A	l1+12(FP),D
C	8(D),G;A$4,(H)(G*1);A	D,D;B$0,(H)(D*1);U	a6;a3:B	·_consts+248(SB),N;A(N)(H*1),K;B	F,D;A$8421528,G;X	M,M;B D,(g);A K,8a;A G,12a;B M,16a;R ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
d
a5:B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);A	60a,N;a6:A	N,80(F)
d

TEXT ·Fn7074(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),H;A(H)(F*1),H;L	H,H;V	a8;C	16(K),H;A(H)(F*1),H;W$-16,H;A	H,H;A(H)(F*1),H;L	H,H;V	a1;B	·_consts+256(SB),H;A(H)(F*1),H;L	H,H;Z	a0;W$16,H;A(H)(F*1),H;B	·_consts+264(SB),N;A(N)(F*1),F;I	F,H;Z	a3;a0:X	K,K;A$8521472,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a9
d
a1:A	H,K;Q(F)(K*1),K;I	K,$2;V	a2;C	76(H),K;A(K)(F*1),M;L	M,M;V	a4;a2:C	8(G),D;A$7,(F)(D*1);A	G,D;A$23707240,(F)(D*1);a3:
d
a4:
A	G,l1+12(FP)
A	H,52a;A	K,60a;B D,(g);R ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F
A	l1+12(FP),H
C	8(H),N;A$775,(F)(N*1);A	H,H;A	D,(F)(H*1);A	52a,N;W$72,N;A(N)(F*1),O;AA$0,O;AC	a5;B	·_consts+272(SB),J;A(F)(J*1),J;W	O,J;A	J,J;A(J)(F*1),O;a5:L	O,O;V	a7;B	H,64a;A	N,56a;A	60a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn13279(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),F;A	56a,H;A(H)(F*1),N;AA$0,N;AC	a6;B	·_consts+272(SB),H;A(F)(H*1),H;W	N,H;A	H,H;A	D,(F)(H*1);B	64a,H;A	D,O;U	a7;a6:A	D,(F)(H*1);B	64a,H;A	D,O;a7:A(F)(H*1),K;B	G,D;A	O,G;A$1836,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13322(SB)
B	m+0(FP),F
I	40(F),$0;V	a9
d
a8:B D,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Z	aa;a9:
d
aa:
d

TEXT ·Fn7353(SB),$80-12
S
B m+0(FP),D
B	32(D),F;A	80(D),K;A	K,60a;W$-256,K;A	K,68a;A	K,80(D);s	·_consts+280(SB),F;A(F),G;A$1,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn5951(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a1;I	D,$-1;V	a0;X	D,D;U	a3;a0:B	32(F),G;s	·_consts+280(SB),G;A(G),K;A	K,64a;W$28,K;l$-8,K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a1;B	32(G),F;C	16(D),K;A	64a,H;A	H,(F)(K*1);C	8(D),K;B$0,(F)(K*1);A	D,K;B$94489280513,M;B	M,(F)(K*1);C	20(D),K;L	H,H;Z	a2;B	·_consts+288(SB),M;s	F,M;AB(M),M;A	68a,N;X	O,O;X	J,J;U	a5;a1:X	D,D
A D,r0+8(FP)
d
a2:A	K,K;n$0,(F)(K*1);B	G,F;a3:A	60a,G;A	G,80(F)
A D,r0+8(FP)
d
a4:f	J,J;j	M,O;u	G,J;AH	H;B	Y,G;a5:I	O,M;AP	a6;A	N,P;Q(F)(P*1),P;E	J,J;E	O,T;B	G,Y;B	T,G;z	G,P;E	P,P;W$8,O;ORQ	P,J;w	N;U	a7;a6:B	G,Y;a7:E	M,G;A$-1,P;z	G,P;E	P,P;NOTQ	P;l	J,P;f	P,P;B	·_consts+296(SB),T;W	T,P;Q(F)(P*1),P;A	K,T;n	R11B,(F)(T*1);w	K;I	H,$1;V	a4;B	Y,G;U	a2

TEXT ·Fn7422(SB),$72-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
A	80(D),F;A	F,48a;C-16(F),N;B	32(D),J;A	N,80(D);I	O,$16;V	a0;B	·_consts+312(SB),P;Q(P)(J*1),P;AA$0,P;AE	a7;a0:B	·_consts+304(SB),P;A(J)(P*1),P;I	P,$2;Z	a6
A	K,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	O,l5+28(FP)
A	N,56a;I	O,$8;Z	a1;B	·_consts+320(SB),P;Q(P)(J*1),P;AA$0,P;AE	a5;a1:
A	G,l1+12(FP)
C	16(G),F;A(F)(J*1),F;A	F,52a;C	20(G),K;A	K,60a;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	52a,H;I	D,H;Z	a3
A	l5+28(FP),N
I	N,$8;V	a2;A$-1,D;U	aa;a2:
A	l0+8(FP),N
A	N,N;A(N)(F*1),N;A	56a,H;A	H,O;A	N,(F)(O*1);B	G,D;X	K,K;A$2,G;A$8582612,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;B	F,G;A$-1,D;U	aa;a3:L	H,H;Z	a4;B	G,D;A$8729643,K;A$8192,G;A$9043542,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),G;B	G,D;B	F,G;B	D,F;a4:
A	l2+16(FP),K
A	l3+20(FP),H
W	H,K;A	K,K
A	l1+12(FP),H
L	H,H;A$0,H;A	60a,M;t	M,H;A	H,(F)(K*1);X	D,D;U	aa;a5:A$8485191,K;B D,(g);A K,8a;R ·gcasmFwdFn7365(SB)
B	m+0(FP),G
I	40(G),$0;V	a8;A$-1,D;U	aa;a6:A$2,K;A$8875545,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn7367(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;B	F,G;A$-1,D;U	aa;a7:X	K,K;A$8767830,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:X	D,D
A D,r0+32(FP)
d
a9:B	F,G;A$-1,D;aa:A	48a,F;A	F,80(G)
A D,r0+32(FP)
d

TEXT ·Fn7466(SB),$88-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),O
E l6+32(FP),J
B	32(D),G;C	64(K),F;C	88(K),H;A(H)(G*1),H;A	H,56a;C	24(H),M;A	M,68a;A(M)(G*1),K;W$16,H;A(H)(G*1),H;Ag	H;u$30,H;l$1,H;j	H,K;z$4,K;W$120,K;A(F)(G*1),G;A	G,64a;B D,(g);A K,8a;R ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a3;A	D,60a;B	32(G),F;B	F,72a;A	D,K;A$72,M;B	G,D;X	G,G;B D,(g);A K,8a;A G,12a;A M,16a;R Hp46(SB);A	60a,K;C	64(K),F;A	64a,H;B	72a,N;A	H,(N)(F*1);W$72,K;A	K,52a
B	m+0(FP),D
A	56a,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn13598(SB)
B	m+0(FP),D
I	40(D),$0;V	a3;B	32(D),F;A	60a,K;C	96(K),H;A$0,(F)(H*1);A	68a,H;A(H)(F*1),H;L	H,H;Z	a4;A	56a,N;C	19(N),O;Q(O)(F*1),O;AA$1,O;AC	a0;C	216(N),O;A(O)(F*1),O;L	O,O;V	a1;a0:C	32(N),O;U	a2;a1:B	·_consts+272(SB),J;A(J)(F*1),J;W	O,J;A	J,J;A(J)(F*1),O;a2:A	O,O;A(O)(F*1),O;A	H,J;z$4,H;A	N,N;Q(N)(F*1),N;C	104(K),P;W	O,H;I	N,$1;V	af;A	J,N;l$3,J;L	J,J;V	ad;U	a9;a3:
d
a4:C	28(K),H
A	l3+20(FP),N
A	N,(F)(H*1)
A	l0+8(FP),H
W$4,H;A(H)(F*1),H;C	4(K),N;A	H,(F)(N*1);W$20,H;w(F)(H*1)
A	l4+24(FP),H
L	H,H;Z	a6;C	4(H),N;Q(N)(F*1),N;AA$6,N;AE	a5;A	H,N;w(F)(N*1);a5:C	16(K),N;A	H,(F)(N*1);a6:
A	l5+28(FP),H
L	H,H;Z	a8;C	20(H),N;Q(N)(F*1),N;L	N,N;Z	a8;C	4(H),N;Q(N)(F*1),N;AA$6,N;AE	a7;A	H,N;w(F)(N*1);a7:C	24(K),N
A	l6+32(FP),O
A	O,(F)(N*1);C	20(K),N;A	H,(F)(N*1);a8:
A	l1+12(FP),G
X	M,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn443(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),D
A	l2+16(FP),G
C	8(G),F;A$776,(D)(F*1);A	G,G;A	52a,F;A	F,(D)(G*1)
d
a9:AH	N;l$268435455,N;I	N,$3;AC	ab;U	a4;aa:W$64,P;A	N,O;ab:C	8(O),N;B(N)(F*1),N;C	8(P),J;B	N,(F)(J*1);A	O,N;B(N)(F*1),N;A	P,J;B	N,(F)(J*1);C	24(O),N;A	N,N;B(N)(F*1),N;C	24(P),J;A	J,J;B	N,(F)(J*1);C	16(O),N;A	N,N;B(N)(F*1),N;C	16(P),J;A	J,J;B	N,(F)(J*1);C	40(O),N;A	N,N;B(N)(F*1),N;C	40(P),J;A	J,J;B	N,(F)(J*1);C	32(O),N;A	N,N;B(N)(F*1),N;C	32(P),J;A	J,J;B	N,(F)(J*1);C	48(O),N;A	N,N;B(N)(F*1),N;C	48(P),J;A	J,J;B	N,(F)(J*1);C	56(O),N;A	N,N;B(N)(F*1),N;C	56(P),J;A	J,J;B	N,(F)(J*1);C	64(O),N;I	N,H;V	aa;U	a4;ac:AH	J;ad:C	8(O),T;B(T)(F*1),T;C	8(P),Y;B	T,(F)(Y*1);A	O,T;B(T)(F*1),T;A	P,Y;B	T,(F)(Y*1);W$16,P;W$16,O;I	J,$1;V	ac;U	a9;ae:W$16,P;A	N,O;af:C	4(O),N;A	N,N;A(N)(F*1),N;A	O,J;A(J)(F*1),J;C	8(O),T;A	T,T;A(T)(F*1),T;C	8(P),Y;A	Y,Y;A	T,(F)(Y*1);C	4(P),Y;A	Y,Y;A	N,(F)(Y*1);A	P,N;A	J,(F)(N*1);L$65280,T;Z	ag;A	J,N;w(F)(N*1);ag:C	12(O),N;A	N,N;A(N)(F*1),N;C	12(P),J;A	J,J;A	N,(F)(J*1);C	16(O),N;I	N,H;V	ae;U	a4

TEXT ·Fn7599(SB),$96-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
AV	AL,(D);A	G,K;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;A	D,52a
B	m+0(FP),D
A	l0+8(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;A	D,80a
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),K
U	a1;a0:C	1(D),K;A	80a,D;B	F,G;B	H,F;a1:A	52a,H;L	H,H;V	a2;X	M,M;U	a6;a2:A	K,60a;A	K,M;Q(F)(M*1),M;L	M,M;Z	a3;C	1(K),N;C-1(H),O
A	l1+12(FP),J
A	J,P;U	aj;a3:
A	l1+12(FP),F
a4:X	M,M;a5:A	F,56a;B	G,D;A	M,K;B D,(g);A K,8a;R ·gcasmFwdFn37838(SB);E 16a,D;A	D,72a;A	56a,G;A	G,G
B	m+0(FP),D
s	32(D),G;Q(G),K;B D,(g);A K,8a;R ·gcasmFwdFn37838(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	72a,H;j	D,H;A	80a,D;A	60a,K;A	H,M;A	52a,H;a6:L	M,M;Z	a8;B	G,D;A$10,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	D,M;Q(M)(H*1),M;I	M,$10;Z	a7;X	D,D;a7:L	D,D;V	a0;X	D,D
A D,r0+24(FP)
d
a8:W	K,H;U	aa;a9:w	H;aa:A	H,M;Q(F)(M*1),M;I	M,$32;AO	R8B;Q	R8B,N;I	M,$9;AO	DIB;Q	DIB,M;L	N,M;Z	a9;A	H,40a;B	G,D;A	H,K;A$10,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),F;A	D,H;Q(H)(F*1),H;I	H,$10;Z	ab;X	D,D;ab:L	D,D;Z	ad;A	40a,G;I	D,G;y	ae;C-1(D),K;A	K,H;Q(H)(F*1),H;I	H,$13;Z	ac;A	D,K;ac:I	K,G;AG	ah;U	af;ad:A	80a,G
A	l0+8(FP),K
C(K)(G*1),D;A	40a,G;ae:
A	l2+16(FP),K
A	K,K;j	G,D;A	D,(F)(K*1);A	G,D
A D,r0+24(FP)
d
af:A	K,D;U	ae;ag:A	H,K;ah:C-1(K),H;A	H,M;Q(M)(F*1),M;I	M,$32;AO	R8B;Q	R8B,N;I	M,$9;AO	DIB;Q	DIB,M;L	N,M;V	af;I	G,H;AE	ag;A	H,D;U	ae;ai:w	N;AH	O;aj:A	J,T;Q(F)(T*1),T;L	T,T;Z	an;L	O,O;Z	am;I	M,T;Z	ak;A	J,68a;A	T,84a;A	N,48a;A	M,64a;A	O,44a;B	G,D;A	M,K;B D,(g);A K,8a;R ·gcasmFwdFn37838(SB);E 16a,D;A	D,76a
B	m+0(FP),D
A	84a,K;B D,(g);A K,8a;R ·gcasmFwdFn37838(SB);E 16a,D;A	76a,G;I	D,G;V	al
B	m+0(FP),D
B	32(D),F;A	80a,D
B	m+0(FP),G
A	60a,K;A	52a,H;A	48a,N;A	44a,O;A	68a,J
A	l1+12(FP),P
ak:A	N,M;Q(F)(M*1),M;w	J;L	M,M;V	ai;A	J,F;U	a4;al:
B	m+0(FP),G
A	64a,M;A	68a,F;U	a5;am:A	J,F;U	a5;an:A	J,F;U	a5

TEXT ·Fn7635(SB),$96-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),G;A	G,60a;C-16(G),F;A	F,80(D);C-4(G),F;C-8(G),H;A	M,K;A	F,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn7692(SB)
B	m+0(FP),D
I	40(D),$0;V	ac;B	32(D),F;A	60a,H;W$-8,H;A	H,84a;A(H)(F*1),G
A	l1+12(FP),K
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn15433(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ac;L	D,D;V	a4
A	l2+16(FP),K
L	K,K;V	a0;X	G,G;U	a1;a0:B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;L	D,D;A$0,G;Af	D,G
B	m+0(FP),F
A	l2+16(FP),K
a1:A	G,68a;B	F,D;A	G,M;A	K,G;A$27997528,K;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13251(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	a9
A	l0+8(FP),N
L	N,N;V	a2;X	D,D;U	ab;a2:W$64,N;A(N)(H*1),K;L	K,K;V	a3;X	D,D;U	ab;a3:B	F,D
A	l2+16(FP),G
A	68a,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13251(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;V	a9;X	D,D;U	ab;a4:B	32(F),H;C	8(D),N;A(N)(H*1),G;A	60a,N;W$-4,N;A	N,80a;A(N)(H*1),M;B	F,D
A	l0+8(FP),K
B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn7636(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ac;B	32(F),G;L	D,D;Z	a5;B	G,H;U	ab;a5:A	80a,H;A(H)(G*1),K;A	K,72a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn37997(SB);E 16a,D;A	D,64a;A$27997528,K;A	72a,G;A	D,M
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13251(SB);E 24a,D
B	m+0(FP),G
B	32(G),F;L	D,D;Z	a6;B	F,H;B	G,F;U	a9;a6:
A	l0+8(FP),H
L	H,H;V	a7;B	F,H;X	D,D;B	G,F;U	ab;a7:W$64,H;A(H)(F*1),K;L	K,K;V	a8;B	F,H;X	D,D;B	G,F;U	ab;a8:B	G,D;A	72a,G;A	64a,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13251(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	aa;a9:A	D,G;A(G)(H*1),D;U	ab;aa:X	D,D;ab:A	84a,G;A(H)(G*1),K;L	K,K;Z	ae;A	D,76a;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	ad;ac:X	D,D
A D,r0+24(FP)
d
ad:A	76a,D;B	G,F;ae:A	60a,G;A	G,80(F)
A D,r0+24(FP)
d

TEXT ·Fn7806(SB),$80-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;C-32(H),M;A	M,80(D);C	8(K),N;Q(N)(F*1),N;I	N,$4;V	a1;A	K,M;B(F)(M*1),M;B$4294967296,N;k	M,N;AC	a0;A	G,G;A	M,(F)(G*1);X	G,G;U	ac;a0:C-16(H),M;A$-1,(F)(M*1);C-16(H),G;A$8446794,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;V	aa;B	F,D;A	52a,H;A$-1,G;U	ac;a1:
A	G,l1+12(FP)
A	M,68a;I	N,$6;V	a2;A	K,N;A(N)(F*1),F;X	K,K;U	a4;a2:B D,(g);A K,8a;R ·gcasmFwdFn13649(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	aa;L	D,D;V	a3;B	G,D;A	52a,H;A$-1,G;U	ac;a3:A	D,F;A	F,K;B	G,D;a4:A	K,64a;C	20(F),K;A	K,56a;B D,(g);A K,8a;R ·gcasmFwdFn14050(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	aa;B	32(G),F;L	D,D;Z	a5
A	l1+12(FP),H
A	H,H;A	D,(F)(H*1);X	D,D;U	a6;a5:A	68a,H;A	H,N;A	56a,O;A	O,(F)(N*1);B	G,D;X	K,K;A$2,G;A$9005285,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;V	aa;B	32(D),F;B	D,G;A$-1,D;a6:A	64a,K;L	K,K;V	a7;A	52a,H;A	D,F;B	G,D;A	F,G;U	ac;a7:C	4(K),H;Q(F)(H*1),H;AA$6,H;AC	a8;A	52a,H;A	D,F;B	G,D;A	F,G;U	ac;a8:A	K,H;A(F)(H*1),M;C-1(M),N;A	N,(F)(H*1);I	M,$1;Z	a9;A	52a,H;A	D,F;B	G,D;A	F,G;U	ac;a9:A	D,60a;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:B	G,D;A	52a,H;A	60a,G;ac:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn7895(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;C-12(M),N;C-8(M),O;A	O,(F)(N*1);A	H,N;C-4(M),O;A	O,(F)(N*1);A$8635180,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),N;I	D,$-1;Z	a1;A	60a,O;C-8(O),J;A(N)(J*1),J;I	J,$64;Z	a0;B	·_consts+328(SB),O;A(O)(N*1),K;B	F,D;A$1,G;A$8839414,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;B	F,G;A	60a,K;U	a4;a0:B	F,D;B D,(g);R ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),F;C	16(D),K;A$32,(F)(K*1);C	8(D),K;B$0,(F)(K*1);A	D,K;B$94489280513,H;B	H,(F)(K*1);A	60a,K;C-4(K),H;A(H)(F*1),H;C	24(H),M;B(M)(F*1),M;C	16(H),N;B(N)(F*1),N;C	8(H),O;B(O)(F*1),O;A	H,H;B(H)(F*1),H;C	52(D),J;n$0,(F)(J*1)
A	l1+12(FP),J
C	8(J),P;A$262,(F)(P*1);A	J,J;A	D,(F)(J*1);C	20(D),J;B	H,(F)(J*1);C	28(D),H;B	O,(F)(H*1);C	36(D),H;B	N,(F)(H*1);W$44,D;B	M,(F)(D*1);U	a4;a1:B	·_consts+256(SB),G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	60a,K;a4:A	K,80(G)
d

TEXT ·Fn7896(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;C-12(M),N;C-8(M),O;A	O,(F)(N*1);A	H,N;C-4(M),O;A	O,(F)(N*1);A$8635180,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),N;I	D,$-1;Z	a1;A	60a,O;C-8(O),J;A(N)(J*1),J;I	J,$64;Z	a0;B	·_consts+328(SB),O;A(O)(N*1),K;B	F,D;A$1,G;A$8839414,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;B	F,G;A	60a,K;U	a4;a0:B	F,D;B D,(g);R ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),F;C	16(D),K;A$32,(F)(K*1);C	8(D),K;B$0,(F)(K*1);A	D,K;B$94489280513,H;B	H,(F)(K*1);A	60a,K;C-4(K),H;A(H)(F*1),H;C	56(H),M;B(M)(F*1),M;C	48(H),N;B(N)(F*1),N;C	40(H),O;B(O)(F*1),O;W$32,H;B(H)(F*1),H;C	52(D),J;n$0,(F)(J*1)
A	l1+12(FP),J
C	8(J),P;A$262,(F)(P*1);A	J,J;A	D,(F)(J*1);C	20(D),J;B	H,(F)(J*1);C	28(D),H;B	O,(F)(H*1);C	36(D),H;B	N,(F)(H*1);W$44,D;B	M,(F)(D*1);U	a4;a1:B	·_consts+256(SB),G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	60a,K;a4:A	K,80(G)
d

TEXT ·Fn7907(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;C-12(M),N;C-8(M),O;A	O,(F)(N*1);A	H,N;C-4(M),O;A	O,(F)(N*1);A$8635180,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),N;I	D,$-1;Z	a1;A	60a,O;C-8(O),J;A(N)(J*1),J;I	J,$96;Z	a0;B	·_consts+328(SB),O;A(O)(N*1),K;B	F,D;A$1,G;A$8839513,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;B	F,G;A	60a,K;U	a4;a0:B	F,D;B D,(g);R ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),F;C	16(D),K;A$32,(F)(K*1);C	8(D),K;B$0,(F)(K*1);A	D,K;B$94489280513,H;B	H,(F)(K*1);A	60a,K;C-4(K),H;A(H)(F*1),H;C	88(H),M;B(M)(F*1),M;C	80(H),N;B(N)(F*1),N;C	72(H),O;B(O)(F*1),O;W$64,H;B(H)(F*1),H;C	52(D),J;n$0,(F)(J*1)
A	l1+12(FP),J
C	8(J),P;A$262,(F)(P*1);A	J,J;A	D,(F)(J*1);C	20(D),J;B	H,(F)(J*1);C	28(D),H;B	O,(F)(H*1);C	36(D),H;B	N,(F)(H*1);W$44,D;B	M,(F)(D*1);U	a4;a1:B	·_consts+256(SB),G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	60a,K;a4:A	K,80(G)
d

TEXT ·Fn7911(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-48(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;C-28(M),N;A	N,N;C-20(M),O;A	O,(F)(N*1);C-32(M),N;A	N,N;C-8(M),O;A	O,(F)(N*1);C-36(M),N;C-16(M),O;A	O,(F)(N*1);C-40(M),N;C-4(M),O;A	O,(F)(N*1);C-44(M),N;C-24(M),O;A	O,(F)(N*1);A	H,N;C-12(M),O;A	O,(F)(N*1);A$8543686,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),N;I	D,$-1;Z	a3;A	76a,O;C-24(O),J;A(J)(N*1),J;I	J,$64;V	a2;C-20(O),J;A(J)(N*1),J;I	J,$32;Z	a0;B	·_consts+328(SB),O;A(N)(O*1),K;B	F,D;A$3,G;A$8838962,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	a6;a0:C-12(O),J;A(J)(N*1),K;C-4(O),J;A(J)(N*1),G;C-16(O),J;A(N)(J*1),M;W$-8,O;A(O)(N*1),H;B	F,D;B D,(g);A K,8a;A G,12a;B M,16a;A H,24a;R ·gcasmFwdFn37000(SB);E 32a,D
B	m+0(FP),F
B	32(F),N;L	D,D;Z	a1
A	l1+12(FP),D
W$8,D;A$2,(N)(D*1);U	a6;a1:
A	l1+12(FP),D
W$8,D;A$3,(N)(D*1);U	a6;a2:B	·_consts+328(SB),O;A(N)(O*1),K;B	F,D;A$1,G;A$8837528,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	a6;a3:B	·_consts+256(SB),G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:
d
a5:B	G,F;a6:A	76a,D;A	D,80(F)
d

TEXT ·Fn7943(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;C-12(M),N;C-8(M),O;A	O,(F)(N*1);A	H,N;C-4(M),O;A	O,(F)(N*1);A$8635180,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),N;I	D,$-1;Z	a1;A	60a,O;C-8(O),J;A(N)(J*1),J;I	J,$64;Z	a0;B	·_consts+328(SB),O;A(O)(N*1),K;B	F,D;A$1,G;A$8839464,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;B	F,G;A	60a,K;U	a4;a0:B	F,D;B D,(g);R ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),F;C	16(D),K;A$32,(F)(K*1);C	8(D),K;B$0,(F)(K*1);A	D,K;B$94489280513,H;B	H,(F)(K*1);A	60a,K;C-4(K),H;A(H)(F*1),H;C	24(H),M;B(M)(F*1),M;C	16(H),N;B(N)(F*1),N;C	8(H),O;B(O)(F*1),O;A	H,H;B(H)(F*1),H;C	52(D),J;n$0,(F)(J*1)
A	l1+12(FP),J
C	8(J),P;A$262,(F)(P*1);A	J,J;A	D,(F)(J*1);C	20(D),J;B	H,(F)(J*1);C	28(D),H;B	O,(F)(H*1);C	36(D),H;B	N,(F)(H*1);W$44,D;B	M,(F)(D*1);U	a4;a1:B	·_consts+256(SB),G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	60a,K;a4:A	K,80(G)
d

TEXT ·Fn7944(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;C-12(M),N;C-8(M),O;A	O,(F)(N*1);A	H,N;C-4(M),O;A	O,(F)(N*1);A$8635180,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a2;B	32(F),N;I	D,$-1;Z	a1;A	60a,O;C-8(O),J;A(N)(J*1),J;I	J,$64;Z	a0;B	·_consts+328(SB),O;A(O)(N*1),K;B	F,D;A$1,G;A$8839464,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a2;B	F,G;A	60a,K;U	a4;a0:B	F,D;B D,(g);R ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a2;B	32(G),F;C	16(D),K;A$32,(F)(K*1);C	8(D),K;B$0,(F)(K*1);A	D,K;B$94489280513,H;B	H,(F)(K*1);A	60a,K;C-4(K),H;A(H)(F*1),H;C	56(H),M;B(M)(F*1),M;C	48(H),N;B(N)(F*1),N;C	40(H),O;B(O)(F*1),O;W$32,H;B(H)(F*1),H;C	52(D),J;n$0,(F)(J*1)
A	l1+12(FP),J
C	8(J),P;A$262,(F)(P*1);A	J,J;A	D,(F)(J*1);C	20(D),J;B	H,(F)(J*1);C	28(D),H;B	O,(F)(H*1);C	36(D),H;B	N,(F)(H*1);W$44,D;B	M,(F)(D*1);U	a4;a1:B	·_consts+256(SB),G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:
d
a3:A	60a,K;a4:A	K,80(G)
d

TEXT ·Fn7969(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-32(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;C-20(M),N;C-16(M),O;A	O,(F)(N*1);C-24(M),N;C-8(M),O;A	O,(F)(N*1);C-28(M),N;C-12(M),O;A	O,(F)(N*1);A	H,N;C-4(M),O;A	O,(F)(N*1);A$8549570,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a3;B	32(F),N;I	D,$-1;Z	a2;A	56a,O;C-12(O),J;A(J)(N*1),J;I	J,$32;V	a1;C-16(O),J;A(J)(N*1),J;I	J,$32;Z	a0;B	·_consts+328(SB),O;A(N)(O*1),K;B	F,D;A$2,G;A$8839874,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	a5;a0:B	F,D;B D,(g);R ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a3;A	D,60a;B	32(G),F;C	16(D),H;A$32,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);A	56a,H;C-4(H),N;A(N)(F*1),N;W$-8,H;A(H)(F*1),M;C	20(D),K;B	G,D;A	N,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn36986(SB)
B	m+0(FP),F
B	32(F),H
A	l1+12(FP),N
C	8(N),O;A$262,(H)(O*1);A	N,N;A	60a,O;A	O,(H)(N*1);C	52(O),N;n$0,(H)(N*1);U	a5;a1:B	·_consts+328(SB),O;A(N)(O*1),K;B	F,D;A$1,G;A$8839874,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a3;U	a5;a2:B	·_consts+256(SB),G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Z	a4;a3:
d
a4:B	G,F;a5:A	56a,D;A	D,80(F)
d

TEXT ·Fn8008(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(K),N;A(N)(F*1),K;C-12(M),N;C-8(M),O;A	O,(F)(N*1);A	H,N;C-4(M),O;A	O,(F)(N*1);A$8635180,G;A	H,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),N;I	D,$-1;Z	a2;A	60a,O;C-8(O),J;A(N)(J*1),J;I	J,$64;Z	a0;B	·_consts+328(SB),O;A(O)(N*1),K;B	F,D;A$1,G;A$8840473,M;X	H,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;V	a4;U	a3;a0:B	F,D;A$3608,K;B D,(g);A K,8a;R ·gcasmFwdFn11454(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a4;A	D,68a;B	32(G),F;C	16(D),H;A$3584,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);C	20(D),H;A	H,64a;A	60a,N;W$-4,N;A(N)(F*1),M;C	2420(D),K;B	G,D;A	H,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn36931(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	a1;A	80(F),G;W$-4,G;A	64a,M;A	M,(H)(G*1);X	D,D;U	a6;a1:
A	l1+12(FP),D
C	8(D),G;A$262,(H)(G*1);A	D,D;A	68a,G;A	G,(H)(D*1);C	3604(G),D;n$0,(H)(D*1);U	a3;a2:B	·_consts+256(SB),G;A(G)(N*1),K;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;V	a4;B	G,F;a3:A	60a,D;A	D,80(F)
d
a4:
d
a5:W$4,D;a6:A(G)(H*1),M;W	D,M;A	M,M;n$0,(H)(M*1);A(G)(H*1),M;C(M)(D*1),M;C	1(M),M;A	M,M;n$0,(H)(M*1);A(G)(H*1),M;C(M)(D*1),M;C	2(M),M;A	M,M;n$0,(H)(M*1);A(G)(H*1),M;C(M)(D*1),M;C	3(M),M;A	M,M;n$0,(H)(M*1);I	D,$3580;V	a5;B	F,D;A	68a,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a4;B	32(D),F;s	·_consts+328(SB),F;A(F),K;A$8647430,G;X	M,M;B D,(g);A K,8a;A G,12a;B M,16a;R ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;U	a3

TEXT ·Fn8376(SB),$56-12
S
B m+0(FP),D
E l0+8(FP),K
A	80(D),H;A	96(D),M;A	H,N;j	M,H;I	H,$65536;AP	a0;R Hp32(SB);U	ac;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	24(K),M;A(M)(H*1),M;L	M,M;Z	a1;C	64(M),N;A(N)(H*1),N;W$24,N;A(N)(H*1),N;L	N,N;Z	a1;B	64(D),H;E	N,N;k	H,N;y	ab;B	56(D),H;AD$4,N;B(H)(N*1),O;B	8(H)(N*1),F;B	Ty2(SB),H;k	O,H;V	aa;B(F),G;A	M,K;q$-16;R	G;q$16
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H
A	l0+8(FP),K
a1:C	40(K),G;Q(G)(H*1),F;L	F,F;Z	a2;A	G,44a;W$32,K;B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H;A	44a,G;A$0,(H)(G*1)
A	l0+8(FP),K
a2:C	56(K),G;Q(G)(H*1),F;L	F,F;Z	a3;A	G,44a;W$48,K;B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H;A	44a,G;A$0,(H)(G*1)
A	l0+8(FP),K
a3:C	72(K),G;A(G)(H*1),G;l$-2,G;I	G,$2;V	a9;C	88(K),G;A(G)(H*1),F;L	F,F;Z	a6;C	4(F),M;A(M)(H*1),M;AA$6,M;AE	a5;A	F,N;A(N)(H*1),O;C-1(O),J;A	J,(H)(N*1);I	O,$1;V	a5;A	G,44a;AA$7,M;AC	a4;A	F,K;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;A	44a,G
A	l0+8(FP),K
U	a5;a4:A	F,K;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;B	32(D),H;A	44a,G
A	l0+8(FP),K
a5:A$0,(H)(G*1);a6:C	104(K),G;Q(G)(H*1),F;L	F,F;Z	a9;A	G,44a;W$96,K;B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Z	a8;a7:
d
a8:B	32(G),D;A	44a,F;A$0,(D)(F*1);B	G,D;a9:W$32,80(D)
d
aa:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn8440(SB),$64-12
S
B m+0(FP),D
E l0+8(FP),K
B	32(D),H;U	a1;a0:B	32(G),H;B	G,D
A	l0+8(FP),K
a1:C	24(K),M;A(M)(H*1),N;L	N,N;Z	a2;C	64(N),O;A(H)(O*1),O;W$4,O;s	O,H;E(H),H;B	64(D),O;k	O,H;y	ah;B	56(D),O;AD$4,H;B(H)(O*1),J;B	8(H)(O*1),F;B	Ty4(SB),H;k	J,H;V	ag;A	M,52a;B(F),G;A	N,K;q$-24;R	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a9;L	D,D;Z	a3;B	32(G),H;B	G,D
A	l0+8(FP),K
a2:C	96(K),M;A(M)(H*1),M;C	64(M),N;A(H)(N*1),N;W$16,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	ab;B	56(D),N;AD$4,H;B(H)(N*1),O;B	8(H)(N*1),F;B	Ty2(SB),H;k	O,H;V	aa;B(F),G;A	M,K;q$-24;R	G;q$24
B	m+0(FP),D
I	40(D),$0;V	a9
A	l0+8(FP),K
B D,(g);A K,8a;R ·gcasmFwdFn8439(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a9;L	D,D;Z	a0;U	a8;a3:B	G,D
A	l0+8(FP),K
B D,(g);A K,8a;R ·Fn8376(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),H;A	52a,M;A(M)(H*1),K;C	64(K),N;A(N)(H*1),N;W$8,N;s	N,H;E(H),H;B	64(D),N;k	N,H;y	af;B	56(D),N;AD$4,H;B(H)(N*1),O;B	8(H)(N*1),F;B	Ty4(SB),H;k	O,H;V	ae;B(F),G;q$-24;R	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),H;L	D,D;V	a4
A	l0+8(FP),J
U	a5;a4:A	D,M;A(M)(H*1),M;C	4(D),N;A(N)(H*1),N;C	8(D),O;A(O)(H*1),O
A	l0+8(FP),J
C	40(J),P;A	O,(H)(P*1);C	36(J),P;A	N,(H)(P*1);C	32(J),N;A	M,(H)(N*1);L$65280,O;Z	a5;A	M,M;w(H)(M*1);a5:A	52a,M;A(M)(H*1),K;C	64(K),M;A(M)(H*1),M;W$12,M;A(M)(H*1),M;L	M,M;Z	a6;B	64(G),H;E	M,M;k	H,M;y	ad;B	56(G),H;AD$4,M;B(M)(H*1),D;B	8(M)(H*1),F;B	Ty3(SB),H;k	D,H;V	ac;C	48(J),H;A	H,48a;B(F),M;B	G,D;A	H,G;q$-24;R	M;q$24
B	m+0(FP),D
I	40(D),$0;V	a9;B	32(D),G;s	·_consts+256(SB),G;I(G),$0;Z	a8;A	48a,K;B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;V	a9;B	32(G),H
A	l0+8(FP),J
X	D,D;U	a7;a6:C	64(J),D;B(H)(D*1),D;C	48(J),G;B	D,(H)(G*1);A$4,D;a7:C	56(J),G;A	D,(H)(G*1);a8:
d
a9:
d
aa:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:B	H,K;B	Ty5(SB),G;R	Tsig(SB);ad:R	Tbnd(SB);ae:B	O,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);af:R	Tbnd(SB);ag:B	J,D;B	H,K;B	Ty5(SB),G;R	Tsig(SB);ah:R	Tbnd(SB);AU	D,D

TEXT ·Fn8471(SB),$112-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;C-48(H),T;A	T,80(D);C	80(G),Y;A(Y)(F*1),Y;L	Y,Y;V	a0;C	8(K),G;A$0,(F)(G*1);C	8(M),G;A(F)(G*1),G;A	K,K;B	G,(F)(K*1);X	G,G;U	am;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,84a;A	T,88a;B	·_consts+336(SB),T;w(F)(T*1);C-8(H),T;A$776,(F)(T*1);C-16(H),T;A	M,(F)(T*1);C-24(H),T;A	T,100a;A$0,(F)(T*1);C	104(G),T;A	T,96a;A(T)(F*1),M;W$88,G;C-32(H),F;A	F,92a;C-16(H),O;A	Y,K;A	F,H;A$1,N;X	J,J;A	J,P;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;A O,28a;A J,32a;A P,36a;R ·gcasmFwdFn12023(SB)
B	m+0(FP),D
I	40(D),$0;V	an;B	32(D),F;B	·_consts+336(SB),H;AH(F)(H*1);A	100a,H;Q(F)(H*1),H;I	H,$6;Z	al;L	H,H;Z	ak;A	96a,M;A(M)(F*1),M;W$4,M;A(M)(F*1),M;I	H,$10;V	a1;A	92a,N;A	N,O;A(O)(F*1),O;C	16(O),J;Q(J)(F*1),H;W$8,O;U	a2;a1:A	92a,N;A	N,O;a2:Q	SIB,H;W$-2,H;E	H,H;k	H,$17;AG	ai;Ad ·Fn8471_jt318(SB),G;U(G)(H*8);r$0x0F;r$0x1F;r$0x80;AM$0xB89A15DB;r$0x0F;r$0x1F;r$0x80;AM$0x4765EA24;U a3;r$0x0F;r$0x1F;r$0x80;AM$0xB8972001;r$0x0F;r$0x1F;r$0x80;AM$0x4768DFFE;U a4;r$0x0F;r$0x1F;r$0x80;AM$0xB89F5E6F;r$0x0F;r$0x1F;r$0x80;AM$0x4760A190;U a5;r$0x0F;r$0x1F;r$0x80;AM$0xB89F6DBA;r$0x0F;r$0x1F;r$0x80;AM$0x47609245;U a6;r$0x0F;r$0x1F;r$0x80;AM$0xB89C44E6;r$0x0F;r$0x1F;r$0x80;AM$0x4763BB19;U a7;r$0x0F;r$0x1F;r$0x80;AM$0xB8A5969A;r$0x0F;r$0x1F;r$0x80;AM$0x475A6965;U a8;r$0x0F;r$0x1F;r$0x80;AM$0xB8A27B5E;r$0x0F;r$0x1F;r$0x80;AM$0x475D84A1;U a9;r$0x0F;r$0x1F;r$0x80;AM$0xB87A179F;r$0x0F;r$0x1F;r$0x80;AM$0x4785E860;U aa;r$0x0F;r$0x1F;r$0x80;AM$0xBC6F1AFD;r$0x0F;r$0x1F;r$0x80;AM$0x4390E502;U af;r$0x0F;r$0x1F;r$0x80;AM$0xBC66A7E2;r$0x0F;r$0x1F;r$0x80;AM$0x4399581D;U ab;r$0x0F;r$0x1F;r$0x80;AM$0xBC66B3C7;r$0x0F;r$0x1F;r$0x80;AM$0x43994C38;U ac;r$0x0F;r$0x1F;r$0x80;AM$0xBC69CB9D;r$0x0F;r$0x1F;r$0x80;AM$0x43963462;U ad;r$0x0F;r$0x1F;r$0x80;AM$0xBC6CE00D;r$0x0F;r$0x1F;r$0x80;AM$0x43931FF2;U ae;r$0x0F;r$0x1F;r$0x80;AM$0xBC5B519E;r$0x0F;r$0x1F;r$0x80;AM$0x43A4AE61;U ag;r$0x0F;r$0x1F;r$0x80;AM$0xBC5E67C1;r$0x0F;r$0x1F;r$0x80;AM$0x43A1983E;U ah;a3:A$8905609,G;U	aj;a4:A$8879606,G;U	aj;a5:A$8482294,G;U	aj;a6:A$8524692,G;U	aj;a7:A$8850815,G;U	aj;a8:A$8423666,G;U	aj;a9:A	O,H;A(H)(F*1),H;W$16,H;A(H)(F*1),H;W$4,H;A(H)(F*1),H;W$20,H;A	H,G;U	aj;aa:A$8987399,G;U	aj;ab:A$8952984,G;U	aj;ac:A$8952703,G;U	aj;ad:A$9017202,G;U	aj;ae:A$9023364,G;U	aj;af:R Hp32(SB);U	ao;ag:A$8787396,G;U	aj;ah:A$8524527,G;U	aj;ai:A$8793884,G;aj:A	84a,H;W$-44,H;A	G,(F)(H*1);A	88a,G;A	G,H;A	M,(F)(H*1);A$9054713,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn13878(SB)
B	m+0(FP),D
I	40(D),$0;V	an;A	92a,K;B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;V	an;B	G,D;A	84a,H;A$-1,G;U	am;ak:A	84a,H;A$-1,G;U	am;al:A	84a,G;C-32(G),K;A(K)(F*1),K
A	l0+8(FP),H
W$8,H;A	K,(F)(H*1);A	G,H;X	G,G;am:A	H,80(D);A	G,D
A D,r0+24(FP)
d
an:X	D,D
A D,r0+24(FP)
d
ao:U	ao

TEXT ·Fn8614(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(O)(F*1),O;I	O,$1;V	a6;C	56(K),O;Q(O)(F*1),J;C	48(K),P;I	J,$7;V	a5;A	P,H;A(H)(F*1),H;C	24(H),M;A(M)(F*1),M;L	M,M;Z	a4
A	G,l1+12(FP)
C	8(H),N;Q(N)(F*1),N;AA$2,N;AC	a0;C	20(H),N;A(N)(F*1),N;I	N,M;V	a0;C	40(H),N;B(F)(N*1),N;A	M,M;k	N,M;Z	a1;a0:A	H,K;B D,(g);A K,8a;R ·gcasmFwdFn13323(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a8;B	32(G),G
A	l1+12(FP),F
C	8(F),K;A$775,(G)(K*1);A	F,F;A	D,(G)(F*1);U	a2;a1:C	52(K),D;A(D)(F*1),D;A(O)(F*1),K;C	8(G),M;A	K,(F)(M*1);C	4(G),M;A	D,(F)(M*1);A	G,D;A	H,(F)(D*1);L$65280,K;V	a3;a2:
d
a3:A	H,D;w(F)(D*1)
d
a4:C	8(G),D;A$7,(F)(D*1);A	G,D;A$23707240,(F)(D*1)
d
a5:A$9,G;A$1,F;A$6,K;U	a7;a6:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a8;A$1,G;X	F,F;X	K,K;X	P,P;a7:X	M,M;A	K,H;A	P,N;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a8
d
a8:
d

TEXT ·Fn8830(SB),$104-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;C-16(H),N;A	N,80(D);C-8(H),N;B$0,(F)(N*1);C	28(K),O;A(O)(F*1),O;I	O,$2;AC	a6
A	G,l1+12(FP)
A	N,76a;L	O,O;V	a0;A$1,F;U	a4;a0:C	56(K),O;Q(F)(O*1),O;W$48,K;I	O,$4;Z	a3;I	O,$1;V	a1;B$0,(F)(N*1);A$1,F;U	a4;a1:A	K,68a;C-8(H),G;A$1,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;V	a2;B	F,D;A$1,G;A$9,F;A	68a,K;U	a7;a2:B	F,D;X	F,F;U	a4;a3:A	K,M;B(F)(M*1),M;B	M,(F)(N*1);X	F,F;a4:A	F,72a;A$63,K;B D,(g);A K,8a;R ·gcasmFwdFn13998(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;B	·_consts+344(SB),H;A(F)(H*1),M;I	M,$-1;V	a5;A	D,(F)(H*1);a5:A	76a,H;A(H)(F*1),K
A	l1+12(FP),F
C	8(F),H;A	H,76a;A	F,F;B	F,88a;E	D,F;B	F,80a;A	72a,F;L	F,F;t	D,K;B	G,D;B D,(g);A K,8a;R ·gcasmFwdFn13998(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	76a,H;A$4,(F)(H*1);B	88a,H;B	80a,M;B	M,(F)(H*1);U	a8;a6:X	K,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;X	G,G;A$1,F;X	K,K;a7:X	M,M;A	G,H;A	K,N;A	F,K;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	F,G;a8:A	64a,D;A	D,80(G)
d
a9:
d

TEXT ·Fn9055(SB),$48-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;B	·_consts+352(SB),H;A(F)(H*1),H;B	·_consts+360(SB),N;A	H,(F)(N*1);C-31(K),H;A	H,H;Q(F)(H*1),H;L	H,H;Z	a1;B	·_consts+360(SB),H;A(F)(H*1),H;B	·_consts+368(SB),N;A(F)(N*1),N;I	N,H;V	a0
A	K,l0+8(FP)
A$28090392,K;B D,(g);A K,8a;R ·gcasmFwdFn13218(SB)
B	m+0(FP),D
I	40(D),$0;V	a2;B	32(D),F;B	·_consts+360(SB),G;A(F)(G*1),H
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),M
a0:C-36(K),N;A	N,N;A(N)(F*1),N;C-40(K),O;A	O,O;A(O)(F*1),O;C-32(K),J;A	J,J;A(J)(F*1),J;C	8(H),P;A	J,(F)(P*1);C	4(H),J;A	N,(F)(J*1);A	H,H;A	O,(F)(H*1);B	·_consts+360(SB),H;W$16,(F)(H*1);a1:C-56(K),H;A	H,H;A(F)(H*1),H;L	H,H;Z	a5;B	·_consts+360(SB),N;A(F)(N*1),N;B	·_consts+368(SB),O;A(F)(O*1),O;I	O,N;V	a4;A	H,36a;A$28090392,K;B D,(g);A K,8a;R ·gcasmFwdFn13218(SB)
B	m+0(FP),G
I	40(G),$0;Z	a3;a2:X	D,D
A D,r0+24(FP)
d
a3:B	32(G),F;B	·_consts+360(SB),G;A(F)(G*1),N
A	l1+12(FP),G
A	36a,H
A	l2+16(FP),M
a4:C	8(N),K;A$776,(F)(K*1);A	N,K;W$8,H;A	H,(F)(K*1);B	·_consts+360(SB),K;W$16,(F)(K*1);a5:B	·_consts+352(SB),K;A(F)(K*1),K;A	G,G;A	K,(F)(G*1);B	·_consts+360(SB),G;A(F)(G*1),G;A	M,H;j	K,G;AY$4,G;A	G,(F)(H*1);X	D,D
A D,r0+24(FP)
d

TEXT ·Fn9183(SB),$88-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),O;A	O,64a;C-16(O),J;A	J,80(D);C-8(O),J;B$15,(F)(J*1);C	28(K),P;A(P)(F*1),P;C-3(P),T;I	T,$-3;y	a4;C	56(K),T;Q(T)(F*1),T;C	48(K),Y;I	T,$9;Z	a0;A$9,G;A$1,F;A$14,K;U	a5;a0:
A	G,l1+12(FP)
A	J,76a;I	P,$1;Z	a2;C	72(K),H;Q(H)(F*1),H;W$64,K;I	H,$4;V	a1;A	K,H;B(F)(H*1),H;B	H,(F)(J*1);U	a2;a1:A	Y,68a;A	K,72a;C-8(O),G;A$2,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a3;B	32(F),H;B	F,D;A	68a,Y;B	H,F;a2:A	Y,H;A(F)(H*1),K;B	·_consts+376(SB),H;A(H)(F*1),M;A$8546585,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13504(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a7;L	D,D;Z	a6;B	32(F),H;A	D,M;A(M)(H*1),K;A	76a,M;A(M)(H*1),G;B	F,D;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn14081(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a7;B	32(F),G
A	l1+12(FP),K
W$8,K;L	D,D;A$3,D;A$2,H;t	H,D;A	D,(G)(K*1);U	a6;a3:B	F,D;A$9,G;A$2,F;X	K,K;A	72a,Y;U	a5;a4:A$1,K;A$2,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a7;A$1,G;X	F,F;X	K,K;X	Y,Y;a5:X	M,M;A	K,H;A	Y,N;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;a6:A	64a,D;A	D,80(F)
d
a7:
d

TEXT ·Fn9316(SB),$72-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;A	H,52a;C-16(H),N;A	N,60a;A	N,80(D);A	G,O;C	8(G),J;Q(J)(F*1),P;A(O)(F*1),O;I	P,$6;V	a0;A	G,N;A	60a,G;U	a3;a0:A	N,P;A	O,(F)(P*1);A(J)(F*1),J;C-8(H),T;A	J,(F)(T*1);C	4(G),Y;A(Y)(F*1),Y;C-12(H),c;A	Y,(F)(c*1);L$65280,J;Z	a1;A	O,O;w(F)(O*1);Q(T)(F*1),J;a1:Q	R10B,O;I	O,$6;V	a2;A(P)(F*1),O;A	N,G;U	a3;a2:
A	K,l0+8(FP)
A	M,l2+16(FP)
A	N,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11532(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a7;B	32(F),H;A	60a,G
A	l0+8(FP),K
A	l2+16(FP),M
B	H,F;A	G,N;A	D,O
B	m+0(FP),D
A	52a,H;a3:A	N,56a;C	8(M),J;Q(J)(F*1),J;I	J,$7;V	a5;C	16(O),J;A(F)(J*1),J;L	J,J;V	a4;C	8(K),M;A$6,(F)(M*1);B	·_consts+40(SB),M;A(M)(F*1),M;A	K,O;A	M,(F)(O*1);U	a6;a4:A	M,H;A(F)(H*1),M;A	O,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn9313(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A	60a,G;A	52a,H;A	56a,N;U	a6;a5:A$2,K;A$6,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11508(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A	60a,G;A	52a,H;A	56a,N;a6:I	N,G;V	ab;U	a8;a7:B	F,D;A$1,K;A$4,G;A	60a,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11508(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A	60a,N;a8:A	N,K;B D,(g);A K,8a;R ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Z	aa;a9:
d
aa:B	G,D;A	52a,H;ab:A	H,80(D)
d

TEXT ·Fn9350(SB),$96-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(O)(F*1),M;I	M,$1;y	a9
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,80a;C	56(K),O;Q(O)(F*1),O;C	48(K),J;I	O,$6;V	a0;A	J,O;A(O)(F*1),O;U	a2;a0:A	J,76a;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;V	a1;A$1,D;A	76a,G;U	a4;a1:B	32(F),O
A	l1+12(FP),G
A	l0+8(FP),K
A	80a,M;B	O,F;A	D,O
B	m+0(FP),D
a2:C	72(K),J;Q(J)(F*1),J;C	64(K),P;I	J,$6;V	a3;A	P,J;A(F)(J*1),J;U	a6;a3:A	P,84a;A	O,72a;A	P,K;A$2,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;V	a5;A$2,D;A	84a,G;a4:A$9,K;A$4,H;U	aa;a5:B	32(F),O
A	l1+12(FP),G
A	l0+8(FP),K
A	80a,M;A	84a,P;B	O,F;A	D,J
B	m+0(FP),D
A	72a,O;a6:C	27(K),T;Q(T)(F*1),F;AA$3,F;AC	a7;I	M,$2;A$2,F;t	M,F;A$10,K;A	F,D;X	H,H;A	P,G
B	m+0(FP),F
U	aa;a7:C-2(M),F;W$20,O;W$20,J;C	80(K),P;I	M,$2;A$0,H;t	P,H;A	O,K;A	F,M;A	G,N;A	J,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn9189(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	ab;I	D,$-3;V	a8;B	F,D;B D,(g);R ·gcasmFwdFn11495(SB)
B	m+0(FP),G
I	40(G),$0;V	ab;a8:
d
a9:A$2,K;A$-1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;B	D,F;A$1,K;X	D,D;X	H,H;X	G,G;aa:X	M,M;A	G,N;A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	ab
d
ab:
d

TEXT ·Fn942(SB),$72-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,O;j	N,H;I	H,$65536;AP	a0;R Hp32(SB);U	aa;a0:
B	D,m+0(FP)
B	32(D),H;C-32(O),N;A	N,80(D);C	28(K),N;A(N)(H*1),N;L	N,N;V	a5;C	16(K),N;A(N)(H*1),K;C-96(K),N;A	N,O;f(H)(O*1),O;L	O,O;Z	a4;C-60(K),M;A	M,M;A(M)(H*1),O;C-68(K),J;A	J,J;A(J)(H*1),P;W$8,P;A(H)(P*1),P;I	P,O;V	a2;C-80(K),O;A	O,O;s	O,H;E(H),H;B	64(D),O;k	O,H;y	a9;B	56(D),O;AD$4,H;B(O)(H*1),P;B	8(O)(H*1),F;B	Ty4(SB),K;k	P,K;V	a8
A	G,l1+12(FP)
B	M,56a;B	J,48a;B(F),G;A	N,K;q$-24;R	G;q$24
B	m+0(FP),G
I	40(G),$0;V	a7;L	D,D;Z	a1;B	32(G),H;B	56a,D;A(D)(H*1),O;B	G,D
A	l1+12(FP),G
B	48a,J;U	a2;a1:B	G,D;X	K,K;A$8640622,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;U	a6;a2:A(H)(J*1),F;A(H)(F*1),F;C(F)(O*4),F;A	F,F;A(H)(F*1),F;C	8(F),K;A(H)(K*1),K;C	12(F),M;A(M)(H*1),M;W$16,F;A(F)(H*1),F;C	8(G),N;A	F,(H)(N*1);C	4(G),N;A	M,(H)(N*1);A	G,G;A	K,(H)(G*1);L$65280,F;Z	a3;A	K,G;w(H)(G*1);B	D,F;U	a6;a3:B	D,F;U	a6;a4:X	K,K;A$8641966,G;A	K,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;V	a7;U	a6;a5:B D,(g);R ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;V	a7;B	G,F;a6:W$32,80(F)
d
a7:
d
a8:B	P,D;B	Ty5(SB),G;R	Tsig(SB);a9:R	Tbnd(SB);aa:U	aa

TEXT ·Fn9466(SB),$104-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),O;A	O,80a;C-16(O),J;A	J,72a;A	J,80(D);C	8(M),P;B(P)(F*1),T;Aj	T,T;V	a0
A	G,l1+12(FP)
A	P,84a;A	M,K;B D,(g);A K,8a;R ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),F;A	84a,G;B(G)(F*1),T
A	l1+12(FP),G
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	80a,O;A	72a,J;a0:C	16(G),P;A(F)(P*1),P;C	12(G),Y;A(F)(Y*1),Y;AF	T,Y;C(P)(Y*4),Y;A	Y,Y;A(Y)(F*1),Y;I	Y,$-1;V	a1;X	Y,Y;U	a7;a1:C(P)(Y*1),c;C	24(c),c;A	c,c;A(c)(F*1),c;W	P,Y;I	M,c;Z	a7;A	P,60a;B	T,88a;a2:C	16(Y),G;B(F)(G*1),G;k	G,T;V	a4;L	c,c;Z	a4;C	16(c),G;A(F)(G*1),G;C	16(M),H;A(F)(H*1),H;I	H,G;Z	a3
A	l3+20(FP),H
U	a4;a3:A	Y,68a;C	20(c),K;C	20(M),F;A	G,M;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;L	D,D;Z	a6;B	F,D
A	l0+8(FP),K
A	l2+16(FP),M
A	l4+24(FP),N
A	80a,O;A	72a,J;A	60a,P;B	88a,T;A	68a,Y;B	H,F
A	l3+20(FP),H
a4:W$12,Y;A(F)(Y*1),Y;I	Y,$-1;Z	a5;C(Y)(P*1),c;C	24(c),c;A	c,c;A(F)(c*1),c;W	P,Y;I	M,c;V	a2;U	a7;a5:X	Y,Y;U	a7;a6:B	F,D
A	l0+8(FP),K
A	l2+16(FP),M
A	l4+24(FP),N
A	80a,O;A	72a,J;B	H,F;A	68a,Y
A	l3+20(FP),H
a7:L	Y,Y;Z	af;C	8(Y),P;Q(F)(P*1),P;I	P,$12;V	a9;A	Y,P;A(F)(P*1),G;C	8(G),P;Q(F)(P*1),P;L	P,P;V	aa;A	N,H;A(F)(H*1),H;C	15(H),M;Q(F)(M*1),M;AA$6,M;AC	a8;A	G,76a;U	ap;a8:C	16(H),K;A(F)(K*1),K;C	224(K),M;j	H,G;C-32(G),H;AY$2,H;W(F)(M*1),H;A	H,H;A(F)(H*1),H;L	H,H;V	ah;C	124(K),H;A(F)(H*1),H;L	H,H;Z	aj;W$120,K;A(F)(K*1),K;z$5,H;U	am;a9:A	Y,G;aa:A	G,64a;A	G,F;A	M,G;A	F,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13284(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ad;B	32(F),N;L	D,D;Z	ac;A	64a,G;C	9(G),K;Q(K)(N*1),K;L	K,K;V	ab;B	F,D;A	80a,O;X	G,G;U	ag;ab:A	G,G;A(G)(N*1),G;w(N)(G*1);B	F,D;A	80a,O;X	G,G;U	ag;ac:A	72a,H;A	H,O
A	l3+20(FP),J
A	J,(N)(O*1);B	F,D;X	K,K;A$2,G;A$8590101,M;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Z	ae;ad:X	D,D
A D,r0+32(FP)
d
ae:B	F,D;A	80a,O;X	G,G;U	ag;af:A$-1,G;ag:A	O,80(D);A	G,D
A D,r0+32(FP)
d
ah:C	28(H),G;A(G)(F*1),G;L$33554431,G;Z	ai;X	G,G;U	ag;ai:A$-1,G;U	ag;aj:X	G,G;ak:L	G,G;Z	ai;A	G,H;U	ah;al:W$-32,H;W$32,K;am:C	8(K),M;A	M,M;Q(F)(M*1),M;L	M,M;Z	an;A	K,M;A(F)(M*1),M;A	M,N;A(F)(N*1),N;I	N,G;Z	ao;an:I	H,$32;V	al;U	aj;ao:A	M,G;U	ak;ap:A	G,M;j	H,M;W$-32,M;AY$4,M;L	M,M;Ac	aq;C	16(H),N;A(F)(N*1),N;C	24(N),J;A(F)(J*1),J;I	J,M;AI	at;aq:C	12(H),M;A(F)(M*1),M;L	M,M;Ac	as;I	M,$1073741824;AE	ar;W$8,H;A(F)(H*1),G;A$28089768,K;B D,(g);A K,8a;B G,16a;R ·gcasmFwdFn13327(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;A	D,M;A(M)(H*1),M;A(M)(H*1),M;C	12(M),N;A(N)(H*1),N;B	F,D;A	76a,G;A	80a,O;B	H,F;A	M,H;A	N,M;ar:AA$30,M;AE	ap;C	16(H),M;A(F)(M*1),M;W$224,M;A	G,N;j	H,N;W$-32,N;AY$2,N;W(F)(M*1),N;A	N,M;A(F)(M*1),M;L	M,M;V	av;U	au;as:X	M,M;U	av;at:W$224,N;A(F)(N*1),N;C(N)(M*4),M;A	M,M;A(F)(M*1),M;L	M,M;V	av;au:A	H,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn13597(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	80a,O;A	D,M;B	F,D;B	H,F;av:A	M,G;U	ak

TEXT ·Fn9583(SB),$96-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,64a;C-16(N),O;A	O,80(D);C-8(N),O;B$0,(F)(O*1);C	28(K),J;A(J)(F*1),J;C-3(J),P;I	P,$-3;y	a8
A	G,l1+12(FP)
A	O,84a;C	56(K),P;Q(P)(F*1),P;C	48(K),T;I	P,$6;V	a0;A	T,P;A(P)(F*1),P;U	a1;a0:
A	K,l0+8(FP)
A	J,72a;A	T,80a;A	T,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;Z	a6;B	32(F),N
A	l1+12(FP),G
A	l0+8(FP),K
A	84a,O;A	72a,J;B	N,F;A	D,P
B	m+0(FP),D
A	64a,N;a1:I	J,$1;V	a2;X	J,J;U	a4;a2:C	72(K),J;Q(F)(J*1),J;W$64,K;I	J,$4;V	a3;A	K,J;B(F)(J*1),J;B	J,(F)(O*1);U	a4;a3:A	K,76a;A	P,68a;C-8(N),G;A$2,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	ab;L	D,D;Z	a5;B	32(F),N;A	84a,O;B(O)(N*1),J;B	F,D
A	l1+12(FP),G
A	68a,P;a4:A	G,K;A	P,G;B	J,M;X	H,H;B D,(g);A K,8a;A G,12a;B M,16a;A H,24a;R ·gcasmFwdFn9575(SB)
B	m+0(FP),F
I	40(F),$0;V	ab;U	aa;a5:A	76a,D;A$2,G;X	K,K;U	a7;a6:A	80a,D;A$1,G;A$4,K;a7:A$9,H;U	a9;a8:A$1,K;A$2,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	ab;B	D,F;A$1,H;X	G,G;X	K,K;X	D,D;a9:X	M,M;A	D,N;B	F,D;A	K,F;A	H,K;A	F,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	ab;aa:A	64a,D;A	D,80(F)
d
ab:
d

TEXT ·Fn9655(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(F)(O*1),O;I	O,$1;V	a7
A	K,l0+8(FP)
A	G,l1+12(FP)
C	56(K),O;Q(F)(O*1),O;C	48(K),J;I	O,$6;V	a0;A	J,O;A(O)(F*1),O;L	O,O;V	a3;U	a1;a0:I	O,$1;V	a2;a1:C	16(K),N;A(F)(N*1),G;C	16(G),N;A(F)(N*1),K;A$8934007,M;A$8,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11632(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),D;U	a4;a2:A	J,68a;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a6;B	32(F),O
A	l0+8(FP),K
B	O,F;A	D,O
B	m+0(FP),D
a3:C	16(K),J;A(F)(J*1),G;C	16(G),J;A(F)(J*1),K;A$8934007,M;A$8,H;A	O,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11636(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),D;a4:
A	l0+8(FP),G
C	16(G),F;A(D)(F*1),F;C	20(G),K;A(K)(D*1),K;W$24,G;A(G)(D*1),G
A	l1+12(FP),H
C	8(H),M;A	G,(D)(M*1);C	4(H),M;A	K,(D)(M*1);A	H,K;A	F,(D)(K*1);L$65280,G;Z	a5;A	F,G;w(D)(G*1);a5:
d
a6:B	F,D;A$9,G;A$1,F;A$5,K;A	68a,H;U	a8;a7:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$1,G;X	F,F;X	K,K;X	H,H;a8:X	M,M;A	H,N;A	K,H;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a9
d
a9:
d

TEXT ·Fn9656(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(F)(O*1),O;I	O,$1;V	a7
A	K,l0+8(FP)
A	G,l1+12(FP)
C	56(K),O;Q(F)(O*1),O;C	48(K),J;I	O,$6;V	a0;A	J,O;A(O)(F*1),O;L	O,O;V	a3;U	a1;a0:I	O,$1;V	a2;a1:C	16(K),N;A(F)(N*1),G;C	16(G),N;A(F)(N*1),K;A$8998892,M;A$8,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11632(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),D;U	a4;a2:A	J,68a;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a6;B	32(F),O
A	l0+8(FP),K
B	O,F;A	D,O
B	m+0(FP),D
a3:C	16(K),J;A(F)(J*1),G;C	16(G),J;A(F)(J*1),K;A$8998892,M;A$8,H;A	O,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11636(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),D;a4:
A	l0+8(FP),G
C	16(G),F;A(D)(F*1),F;C	20(G),K;A(K)(D*1),K;W$24,G;A(G)(D*1),G
A	l1+12(FP),H
C	8(H),M;A	G,(D)(M*1);C	4(H),M;A	K,(D)(M*1);A	H,K;A	F,(D)(K*1);L$65280,G;Z	a5;A	F,G;w(D)(G*1);a5:
d
a6:B	F,D;A$9,G;A$1,F;A$5,K;A	68a,H;U	a8;a7:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$1,G;X	F,F;X	K,K;X	H,H;a8:X	M,M;A	H,N;A	K,H;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a9
d
a9:
d

TEXT ·Fn9660(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(F)(O*1),O;I	O,$1;V	a7
A	K,l0+8(FP)
A	G,l1+12(FP)
C	56(K),O;Q(F)(O*1),O;C	48(K),J;I	O,$6;V	a0;A	J,O;A(O)(F*1),O;L	O,O;V	a3;U	a1;a0:I	O,$1;V	a2;a1:C	16(K),N;A(F)(N*1),G;C	16(G),N;A(F)(N*1),K;A$8404567,M;A$5,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11632(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),D;U	a4;a2:A	J,68a;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a6;B	32(F),O
A	l0+8(FP),K
B	O,F;A	D,O
B	m+0(FP),D
a3:C	16(K),J;A(F)(J*1),G;C	16(G),J;A(F)(J*1),K;A$8404567,M;A$5,H;A	O,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11636(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),D;a4:
A	l0+8(FP),G
C	16(G),F;A(D)(F*1),F;C	20(G),K;A(K)(D*1),K;W$24,G;A(G)(D*1),G
A	l1+12(FP),H
C	8(H),M;A	G,(D)(M*1);C	4(H),M;A	K,(D)(M*1);A	H,K;A	F,(D)(K*1);L$65280,G;Z	a5;A	F,G;w(D)(G*1);a5:
d
a6:B	F,D;A$9,G;A$1,F;A$5,K;A	68a,H;U	a8;a7:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$1,G;X	F,F;X	K,K;X	H,H;a8:X	M,M;A	H,N;A	K,H;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a9
d
a9:
d

TEXT ·Fn9661(SB),$80-16
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;C	28(K),O;A(F)(O*1),O;I	O,$1;V	a7
A	K,l0+8(FP)
A	G,l1+12(FP)
C	56(K),O;Q(F)(O*1),O;C	48(K),J;I	O,$6;V	a0;A	J,O;A(O)(F*1),O;L	O,O;V	a3;U	a1;a0:I	O,$1;V	a2;a1:C	16(K),N;A(F)(N*1),G;C	16(G),N;A(F)(N*1),K;A$8490075,M;A$8,H;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn11632(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),D;U	a4;a2:A	J,68a;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a9;L	D,D;Z	a6;B	32(F),O
A	l0+8(FP),K
B	O,F;A	D,O
B	m+0(FP),D
a3:C	16(K),J;A(F)(J*1),G;C	16(G),J;A(F)(J*1),K;A$8490075,M;A$8,H;A	O,N;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11636(SB)
B	m+0(FP),F
I	40(F),$0;V	a9;B	32(F),D;a4:
A	l0+8(FP),G
C	16(G),F;A(D)(F*1),F;C	20(G),K;A(K)(D*1),K;W$24,G;A(G)(D*1),G
A	l1+12(FP),H
C	8(H),M;A	G,(D)(M*1);C	4(H),M;A	K,(D)(M*1);A	H,K;A	F,(D)(K*1);L$65280,G;Z	a5;A	F,G;w(D)(G*1);a5:
d
a6:B	F,D;A$9,G;A$1,F;A$5,K;A	68a,H;U	a8;a7:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;V	a9;A$1,G;X	F,F;X	K,K;X	H,H;a8:X	M,M;A	H,N;A	K,H;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;V	a9
d
a9:
d

TEXT ·Fn9665(SB),$64-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
AV	AL,(D);A$28081412,K;A$8192,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn3776(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a1;L	D,D;V	a0;B	32(F),G;B	·_consts+384(SB),H;A$0,(G)(H*1);B	·_consts+392(SB),H;B$0,(G)(H*1);B	·_consts+400(SB),H;A$28081412,(G)(H*1);B	F,D;A$28081712,K;B D,(g);A K,8a;R ·gcasmFwdFn4335(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;V	a1;L	D,D;Z	a2;B	G,F;a0:B	F,D;A$28081712,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn4337(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),G;B	·_consts+416(SB),F;B$0,(G)(F*1);B	·_consts+424(SB),F;B$0,(G)(F*1);B	·_consts+432(SB),F;B$0,(G)(F*1);B	·_consts+440(SB),F;B$0,(G)(F*1);B	·_consts+448(SB),F;B$0,(G)(F*1);B D,(g);R ·gcasmFwdFn4353(SB)
B	m+0(FP),D
I	40(D),$0;V	a1;B	32(D),F;B	·_consts+392(SB),H;B$0,(F)(H*1);B	·_consts+456(SB),H;B$0,(F)(H*1);B	·_consts+384(SB),H;A$0,(F)(H*1);A$28081412,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn3778(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a1;B	32(F),G;B	·_consts+464(SB),F;B$0,(G)(F*1);B	·_consts+472(SB),F;A$0,(G)(F*1);A$-1,D;U	a3;a1:X	D,D
A D,r0+16(FP)
d
a2:B	32(G),F;B	F,48a;B	G,D;A$28081456,K;A$22464464,G;A$256,M;B D,(g);A K,8a;A G,12a;A M,16a;R Hp23(SB);B	48a,F;s	·_consts+408(SB),F;n$-1,(F);X	D,D;a3:I	D,$-1;A$0,D;A$-1,G;AZ	G,D
A D,r0+16(FP)
d

TEXT ·Fn9754(SB),$88-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);L	K,K;V	a0;A$1,G;U	d8;a0:L	G,G;V	a1;A$1,G;U	d8;a1:I	M,G;AG	a2;A$1,G;U	d8;a2:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	F,56a;C-4(F),H;n$0,(N)(H*1);A	G,H;Q(H)(N*1),H;C-48(H),O;C-4(F),J;A	J,36a;I	O,$1;AI	a8;I	H,$48;Z	a7;I	H,$49;V	a9;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
A	l1+12(FP),F
C	1(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	a3;A	56a,F
A	l0+8(FP),K
A	36a,J;A	N,H;B	M,N;A	H,M;U	an;a3:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	a4;A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),M
U	an;a4:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
A	l1+12(FP),F
C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	a5;A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	an;a5:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	a6;A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),M
U	an;a6:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),M
A	l1+12(FP),F
W$3,F
A	l0+8(FP),K
A	36a,J;A	F,H;B	M,N;A	56a,F
A	l2+16(FP),M
U	an;a7:A	J,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),M
A	l1+12(FP),F
w	F
A	l0+8(FP),K
A	36a,J;A	F,H;B	M,N;A	56a,F
A	l2+16(FP),M
U	an;a8:I	H,$50;Z	ad;W$-51,H;I	H,$6;y	aa;a9:X	H,H;U	an;aa:Q	R9B,G;A	J,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
A	l1+12(FP),F
C	1(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	ab;A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	an;ab:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	ac;A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),M
U	an;ac:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),N
A	l1+12(FP),M
W$2,M;A	56a,F
A	l0+8(FP),K
A	36a,J;A	M,H
A	l2+16(FP),M
U	an;ad:A	J,K;A$2,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
A	l1+12(FP),F
C	1(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	ae;A	56a,F
A	l0+8(FP),K
A	36a,J;A	N,H;B	M,N;A	H,M;U	an;ae:A	H,O;Q(M)(O*1),O;C-48(O),J;I	J,$4;y	aj;I	O,$53;Z	ag;W$-54,O;I	O,$3;AG	af;A$1,G;U	al;af:A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),M
U	an;ag:A	36a,K;A$5,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
A	l1+12(FP),F
C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	ah;A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	an;ah:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,J;I	J,$6;AC	ai;A$2,G;A	O,J;U	al;ai:A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),M
U	an;aj:Q	R10B,G;A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
A	l1+12(FP),F
C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	ak;A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	an;ak:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,J;I	J,$10;AC	am;A$2,G;A	O,J;al:A	G,68a;Q	R10B,G;A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),M;A	68a,F
A	l1+12(FP),H
C(H)(F*1),F;C	1(F),F
A	l0+8(FP),K
A	36a,J;A	F,H;B	M,N;A	56a,F
A	l2+16(FP),M
U	an;am:A	56a,F
A	l0+8(FP),K
A	36a,J;B	M,N
A	l2+16(FP),M
an:L	H,H;V	ao;A$1,G;U	d8;ao:I	M,H;AG	ap;A$1,G;U	d8;ap:A	H,O;Q(N)(O*1),O;I	O,$46;Z	aq;A$1,G;U	d8;aq:A	J,O;Q(N)(O*1),P;I	P,$1;V	ar;C-3(F),P;Q(N)(P*1),P;U	at;ar:I	P,$2;V	as;C-2(F),T;Q(N)(T*1),T;C-3(F),Y;Q(N)(Y*1),Y;W	Y,Y;C(Y)(Y*4),Y;C(Y)(T*1),P;U	at;as:I	P,$3;V	au;C-1(F),T;Q(N)(T*1),T;C-2(F),Y;Q(N)(Y*1),Y;C-3(F),c;Q(N)(c*1),c;W	Y,Y;C(Y)(Y*4),Y;AW$100,c,c;W	c,Y;C(T)(Y*1),P;at:A	K,T;n	R11B,(N)(T*1);au:B	O,72a;n$0,(N)(O*1);C	1(H),P;I	M,P;AG	av;X	H,H;U	bg;av:A	H,48a;A	P,P;Q(N)(P*1),P;C-48(P),T;I	T,$1;AI	b1;I	P,$48;Z	b0;I	P,$49;V	b2;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	48a,F;C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	aw;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	N,H;B	M,N;A	H,M;U	bg;aw:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	ax;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	bg;ax:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	48a,F;C	3(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	ay;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	bg;ay:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	az;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	bg;az:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),M;A	48a,F;W$4,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	F,H;B	M,N;A	56a,F
A	l2+16(FP),M
U	bg;b0:A	J,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),M;A	48a,F;W$2,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	F,H;B	M,N;A	56a,F
A	l2+16(FP),M
U	bg;b1:I	P,$50;Z	b6;W$-51,P;I	P,$6;y	b3;b2:X	H,H;U	bg;b3:Q	R12B,G;A	J,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	48a,F;C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	b4;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	bg;b4:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	b5;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	bg;b5:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),N;A	48a,M;W$3,M;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	M,H
A	l2+16(FP),M
U	bg;b6:A	J,K;A$2,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	48a,F;C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	b7;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	N,H;B	M,N;A	H,M;U	bg;b7:A	H,O;Q(M)(O*1),O;C-48(O),J;I	J,$4;y	bc;I	O,$53;Z	b9;W$-54,O;I	O,$3;AG	b8;A$1,G;U	be;b8:A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	bg;b9:A	36a,K;A$5,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	48a,F;C	3(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	ba;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	bg;ba:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,J;I	J,$6;AC	bb;A$2,G;A	O,J;U	be;bb:A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	bg;bc:Q	R10B,G;A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	48a,F;C	3(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	bd;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	bg;bd:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,J;I	J,$10;AC	bf;A$2,G;A	O,J;be:A	G,64a;Q	R10B,G;A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),M;A	64a,F;A	48a,H;C(H)(F*1),F;C	2(F),F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	F,H;B	M,N;A	56a,F
A	l2+16(FP),M
U	bg;bf:A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
bg:L	H,H;V	bh;A$1,G;U	d8;bh:I	M,H;AG	bi;A$1,G;U	d8;bi:A	H,P;Q(N)(P*1),P;I	P,$46;Z	bj;A$1,G;U	d8;bj:Q(N)(O*1),P;I	P,$1;V	bk;C-3(F),P;Q(N)(P*1),P;U	bm;bk:I	P,$2;V	bl;C-2(F),T;Q(N)(T*1),T;C-3(F),Y;Q(N)(Y*1),Y;W	Y,Y;C(Y)(Y*4),Y;C(Y)(T*1),P;U	bm;bl:I	P,$3;V	bn;C-1(F),T;Q(N)(T*1),T;C-2(F),Y;Q(N)(Y*1),Y;C-3(F),c;Q(N)(c*1),c;W	Y,Y;C(Y)(Y*4),Y;AW$100,c,c;W	c,Y;C(T)(Y*1),P;bm:C	1(K),T;A	T,T;n	R11B,(N)(T*1);bn:n$0,(N)(O*1);C	1(H),P;I	M,P;AG	bo;X	H,H;U	c9;bo:A	H,44a;A	P,P;Q(N)(P*1),P;C-48(P),T;I	T,$1;AI	bu;I	P,$48;Z	bt;I	P,$49;V	bv;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	44a,F;C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	bp;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	N,H;B	M,N;A	H,M;U	c9;bp:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	bq;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	c9;bq:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	44a,F;C	3(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	br;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	c9;br:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	bs;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	c9;bs:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),M;A	44a,F;W$4,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	F,H;B	M,N;A	56a,F
A	l2+16(FP),M
U	c9;bt:A	J,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),M;A	44a,F;W$2,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	F,H;B	M,N;A	56a,F
A	l2+16(FP),M
U	c9;bu:I	P,$50;Z	bz;W$-51,P;I	P,$6;y	bw;bv:X	H,H;U	c9;bw:Q	R12B,G;A	J,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	44a,F;C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	bx;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	c9;bx:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	by;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	c9;by:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),N;A	44a,M;W$3,M;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	M,H
A	l2+16(FP),M
U	c9;bz:A	J,K;A$2,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	44a,F;C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	c0;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	N,H;B	M,N;A	H,M;U	c9;c0:A	H,O;Q(M)(O*1),O;C-48(O),J;I	J,$4;y	c5;I	O,$53;Z	c2;W$-54,O;I	O,$3;AG	c1;A$1,G;U	c7;c1:A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	c9;c2:A	36a,K;A$5,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	44a,F;C	3(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	c3;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	c9;c3:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,J;I	J,$6;AC	c4;A$2,G;A	O,J;U	c7;c4:A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
U	c9;c5:Q	R10B,G;A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	44a,F;C	3(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	c6;A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),H
A	H,M;U	c9;c6:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,J;I	J,$10;AC	c8;A$2,G;A	O,J;c7:A	G,60a;Q	R10B,G;A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),D
B	32(D),M;A	60a,F;A	44a,H;C(H)(F*1),F;C	2(F),F
A	l0+8(FP),K
B	72a,O;A	36a,J;A	F,H;B	M,N;A	56a,F
A	l2+16(FP),M
U	c9;c8:A	56a,F
A	l0+8(FP),K
B	72a,O;A	36a,J;B	M,N
A	l2+16(FP),M
c9:L	H,H;V	ca;A$1,G;U	d8;ca:I	M,H;AG	cb;A$1,G;U	d8;cb:A	H,P;Q(N)(P*1),P;I	P,$46;Z	cc;A$1,G;U	d8;cc:Q(N)(O*1),P;I	P,$1;V	cd;C-3(F),P;Q(N)(P*1),P;U	cf;cd:I	P,$2;V	ce;C-2(F),T;Q(N)(T*1),T;C-3(F),Y;Q(N)(Y*1),Y;W	Y,Y;C(Y)(Y*4),Y;C(Y)(T*1),P;U	cf;ce:I	P,$3;V	cg;C-1(F),T;Q(N)(T*1),T;C-2(F),Y;Q(N)(Y*1),Y;C-3(F),c;Q(N)(c*1),c;W	Y,Y;C(Y)(Y*4),Y;AW$100,c,c;W	c,Y;C(T)(Y*1),P;cf:C	2(K),T;A	T,T;n	R11B,(N)(T*1);cg:n$0,(N)(O*1);C	1(H),P;I	M,P;AG	ch;X	H,H;U	d2;ch:A	H,40a;A	P,P;Q(N)(P*1),P;C-48(P),T;I	T,$1;AI	cn;I	P,$48;Z	cm;I	P,$49;V	co;A	J,K;A$1,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	40a,F;C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	ci;A	56a,F
A	l0+8(FP),K
B	72a,O;A	N,H;B	M,N;A	H,M;U	d2;ci:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	cj;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,G;A	N,M;B	G,N;U	d2;cj:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	40a,F;C	3(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	ck;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,N
A	l2+16(FP),H
A	H,M;U	d2;ck:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	cl;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,G;A	N,M;B	G,N;U	d2;cl:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),F
B	32(F),M;A	40a,H;W$4,H;B	F,D;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,N
A	l2+16(FP),M
U	d2;cm:A	J,K;X	G,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),F
B	32(F),M;A	40a,H;W$2,H;B	F,D;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,N
A	l2+16(FP),M
U	d2;cn:I	P,$50;Z	cs;W$-51,P;I	P,$6;y	cp;co:X	H,H;U	d2;cp:Q	R12B,G;A	J,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	40a,F;C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	cq;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,N
A	l2+16(FP),H
A	H,M;U	d2;cq:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,G;I	G,$9;y	cr;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,G;A	N,M;B	G,N;U	d2;cr:A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),F
B	32(F),N;A	40a,M;W$3,M;B	F,D;A	56a,F
A	l0+8(FP),K
B	72a,O;A	M,H
A	l2+16(FP),M
U	d2;cs:A	J,K;A$2,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	40a,F;C	2(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	ct;A	56a,F
A	l0+8(FP),K
B	72a,O;A	N,H;B	M,N;A	H,M;U	d2;ct:A	H,O;Q(M)(O*1),O;C-48(O),J;I	J,$4;y	cy;I	O,$53;Z	cv;W$-54,O;I	O,$3;AG	cu;A$1,G;U	d0;cu:A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,G;A	N,M;B	G,N;U	d2;cv:A	36a,K;A$5,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	40a,F;C	3(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	cw;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,N
A	l2+16(FP),H
A	H,M;U	d2;cw:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,J;I	J,$6;AC	cx;A	O,J;A$2,G;U	d0;cx:A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,G;A	N,M;B	G,N;U	d2;cy:Q	R10B,G;A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB);A	40a,F;C	3(F),H
B	m+0(FP),D
B	32(D),M
A	l2+16(FP),N
I	N,H;AG	cz;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,N
A	l2+16(FP),H
A	H,M;U	d2;cz:A	H,O;Q(M)(O*1),O;W$-48,O;Q	R9B,J;I	J,$10;AC	d1;A	O,J;A$2,G;d0:A	G,52a;Q	R10B,G;A	36a,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9757(SB)
B	m+0(FP),F
B	32(F),M;A	40a,H;A	52a,N;C(N)(H*1),H;C	2(H),H;B	F,D;A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,N
A	l2+16(FP),M
U	d2;d1:A	56a,F
A	l0+8(FP),K
B	72a,O;B	M,G;A	N,M;B	G,N;d2:I	M,H;Z	d3;A$1,G;U	d8;d3:Q(N)(O*1),G;I	G,$1;V	d4;C-3(F),G;Q(N)(G*1),G;U	d6;d4:I	G,$2;V	d5;C-2(F),H;Q(N)(H*1),H;C-3(F),M;Q(N)(M*1),M;W	M,M;C(M)(M*4),M;C(M)(H*1),G;U	d6;d5:I	G,$3;V	d7;C-1(F),H;Q(N)(H*1),H;C-2(F),M;Q(N)(M*1),M;C-3(F),J;Q(N)(J*1),J;W	M,M;C(M)(M*4),M;AW$100,J,J;W	J,M;C(H)(M*1),G;d6:W$3,K;A	K,K;n	CL,(N)(K*1);d7:n$0,(N)(O*1);X	G,G;d8:A	F,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn9777(SB),$80-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	96(D),N;A	F,O;j	N,F;B	32(D),N;I	F,$65536;AP	a0;R Hp32(SB);U	ac;a0:C-32(O),F;A	F,80(D);I	M,G;y	a1
B	D,m+0(FP)
A	K,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	·_consts+480(SB),F;A(F)(N*1),F;A	F,60a;U	a3;a1:W$32,80(D);A	M,D
A D,r0+24(FP)
d
a2:B	H,D
A	l3+20(FP),H
A	c,G;B	F,N;A	Y,F;a3:A	G,O;Q(N)(O*1),N;I	N,$47;V	a9;w	G;A	G,68a;B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;R ·gcasmFwdFn9775(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a8;L	D,D;Z	a7;B	32(F),H
A	l3+20(FP),K
C	4(K),N;s	N,H;E(H),H;B	64(F),N;k	N,H;y	ab;B	56(F),N;AD$4,H;B(N)(H*1),O;B	8(N)(H*1),H;B	Ty7(SB),N;k	O,N;V	aa;A	D,64a;B(H),N;B	F,D;A$1,G;A$16,M;B	H,F;q$-32;R	N;q$32
B	m+0(FP),H
I	40(H),$0;V	a8;B	32(H),F;L	D,D;Z	a6;C	4(D),N;A	D,O
A	l0+8(FP),K
A	K,J;A	64a,P;A	68a,T;I	P,T;A	60a,Y;A	P,c;AZ	Y,P;A	P,(F)(N*1);AZ	Y,T;A	T,(F)(O*1);A(J)(F*1),N;C	48(N),O;A(F)(O*1),J;L	J,J;Z	a4;W$52,N;A(N)(F*1),O;W$8,O;A	D,(F)(O*1);A	D,(F)(N*1);U	a5;a4:W$52,N;A	D,(F)(N*1);A	D,(F)(O*1);a5:
A	l2+16(FP),M
I	c,M;AE	a2;B	H,D;U	a1;a6:
A	l0+8(FP),M
A	M,M;A(M)(F*1),K;B	H,D
A	l3+20(FP),G
B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9780(SB)
B	m+0(FP),F
I	40(F),$0;V	a8;B	32(F),G
A	l0+8(FP),K
W$4,K;B$3,(G)(K*1);B	F,D;X	M,M;U	a1;a7:B	F,D;X	M,M;U	a1;a8:X	D,D
A D,r0+24(FP)
d
a9:A	G,M;U	a1;aa:B	O,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);ab:R	Tbnd(SB);ac:U	ac

TEXT ·Fn9806(SB),$72-28
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,O;j	N,H;B	32(D),N;I	H,$65536;Ac	ab;C-16(O),H;A	H,80(D);L	K,K;Z	aa;L	G,G;AR	SIB;Q	SIB,H;L	M,M;AO	R10B;Q	R10B,J;I	H,J;Z	a9;B	·_consts+488(SB),H;A(H)(N*1),H;L	H,H;V	a0;X	H,H;U	a4;a0:B	·_consts+496(SB),H;A(H)(N*1),H;L	H,H;V	a1;X	H,H;U	a4;a1:B	·_consts+504(SB),H;A(H)(N*1),H;L	H,H;V	a2;X	H,H;U	a4;a2:B	·_consts+512(SB),H;A(H)(N*1),H;L	H,H;V	a3;X	H,H;U	a4;a3:B	·_consts+520(SB),H;A(N)(H*1),H;L	H,H;AO	SIB;Q	SIB,H;a4:I	H,$1;V	a8;L	G,G;Z	ae;I	M,G;y	a7;A	G,H;Q(H)(N*1),H;C-65(H),J;I	J,$25;y	a5;W$-97,H;I	H,$25;AG	a6;a5:C	1(G),H;I	M,H;AG	aq;A$1,F;U	ap;a6:X	F,F;U	ap;a7:X	F,F;U	ap;a8:A$10,G;U	ad;a9:A$2,G;U	ad;aa:A$2,G;U	ad;ab:R Hp32(SB);ac:AU	D,D;U	ac;ad:A	O,80(D);A	G,D
A D,r0+24(FP)
d
ae:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	O,60a;C	76(K),H;A(H)(N*1),J;I	J,$1;Z	af;L	G,G;U	ah;af:A	K,J;A(N)(J*1),J;C	4(K),P;A(P)(N*1),P;I	P,J;V	ag;L	G,G;U	ah;ag:B	·_consts+520(SB),P;s	P,N;E(N),N;B	64(D),P;k	P,N;y	ao;B	56(D),P;AD$4,N;B(P)(N*1),T;B	8(P)(N*1),F;B	Ty3(SB),N;k	T,N;V	an;A	H,56a;B(F),H;A$23633176,K;A	J,G;q$-32;R	H;q$32
B	m+0(FP),D
I	40(D),$0;V	al;B	32(D),N
A	l1+12(FP),F
L	F,F;A	F,G
A	l0+8(FP),K
A	56a,H
A	l2+16(FP),M
A	60a,O;ah:A	K,F;B$0,(N)(F*1);Z	ak;A(N)(H*1),F;L	F,F;V	aj;A$23633176,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9771(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	al;L	D,D;Z	ai;A	60a,O;A	D,G;B	F,D;U	ad;ai:B	32(F),N;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),M
A	60a,O;aj:C-4(O),F;A	M,(N)(F*1);C-8(O),F;A	G,(N)(F*1);C-8(O),G;A$23633176,M;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn9741(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	al;L	D,D;A$3,G;A$0,K;t	K,G;B	F,D;A	60a,O;U	ad;ak:A$23633176,G;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn9749(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Z	am;al:X	D,D
A D,r0+24(FP)
d
am:I	D,$1;A$0,G;A$3,K;t	K,G;B	F,D;A	60a,O;U	ad;an:B	T,D;B	N,K;B	Ty5(SB),G;R	Tsig(SB);ao:R	Tbnd(SB);ap:L	F,F;V	ae;A$1,G;U	ad;aq:A	H,J;Q(J)(N*1),J;C-43(J),P;I	P,$3;AI	ar;I	J,$43;Z	as;I	P,$2;AP	as;U	at;ar:C-48(J),P;I	P,$9;y	as;C-65(J),P;I	P,$25;y	as;W$-97,J;I	J,$25;AG	at;as:w	H;I	M,H;V	aq;A$1,F;U	ap;at:X	F,F;U	ap

TEXT ·Fn988(SB),$88-36
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;B	·_consts+32(SB),O;A(O)(F*1),O;W$92,O;A(O)(F*1),O;I	G,O;Z	a1;C	16(G),J;A(J)(F*1),J;C	16(O),P;A(F)(P*1),P;I	P,J;V	a5;L	J,J;Z	a0;C	20(G),P;W$20,O;A	J,T;U	aa;a0:X	O,O;U	a8;a1:C-16(K),H;A	H,H;A(H)(F*1),M;L	M,M;V	a2
A	N,l4+24(FP)
B	H,72a;C-8(K),H;A	H,H;A(H)(F*1),H;C-12(K),M;A	M,M;A(F)(M*1),G;A	H,K;B D,(g);A K,8a;A G,12a;R ·gcasmFwdFn1051(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),F;B	72a,G;A	D,(F)(G*1)
A	l4+24(FP),N
A	D,M;a2:A	N,G;A	M,(F)(G*1);C	4(M),G;Q(G)(F*1),G;AA$6,G;AC	a3;C	8(N),G;A$6,(F)(G*1);A	N,D
A D,r0+32(FP)
d
a3:A	M,G;w(F)(G*1);C	8(N),G;A$262,(F)(G*1);A	N,D
A D,r0+32(FP)
d
a4:X	D,D
A D,r0+32(FP)
d
a5:I	J,$5;V	a6;C	20(G),O;A(O)(F*1),O;C	24(G),J;A	J,J;Q(J)(F*1),J;X$1818321779,O;X$101,J;AF	J,O;L	O,O;Z	a7;a6:B D,(g);A K,8a;A G,12a;A M,16a;A H,20a;A N,24a;R ·gcasmFwdFn13554(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;V	a4
A D,r0+32(FP)
d
a7:C-12(K),G;A	G,G;A(F)(G*1),G;C	8(N),K;A$4,(F)(K*1);A	N,K;B	G,(F)(K*1);A	N,D
A D,r0+32(FP)
d
a8:L	O,O;V	a5;U	a1;a9:AH	J;w	P;w	O;aa:A	P,Y;Q(Y)(F*1),Y;A	O,c;Q(c)(F*1),c;I	c,Y;V	ab;I	J,$1;V	a9;A	T,J;X	O,O;U	a8;ab:j	c,Y;A	T,J;A	Y,O;U	a8

TEXT ·Fn9918(SB),$88-20
S
B m+0(FP),D
E l0+8(FP),K
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),M;A	M,80(D);C	16(G),N;A(N)(F*1),N;C(G)(N*1),N;C	19(N),N;A	N,N;Q(N)(F*1),N;I	N,$125;Z	a0;C	4(G),K;Q(K)(F*1),K;AA$6,K;AE	a6;A	G,K;w(F)(K*1);U	a6;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,56a;A	M,64a;B D,(g);R ·gcasmFwdFn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;V	a4;A	D,68a
A	l1+12(FP),F
W$20,F;B	32(G),H;C	16(D),N;A$8,(H)(N*1);C	8(D),N;B$0,(H)(N*1);A	D,N;B	N,72a;B$94489280513,O;B	O,(H)(N*1);C	28(D),N;n$0,(H)(N*1);A	F,F;B(F)(H*1),F;C	20(D),N;B	F,(H)(N*1)
A	l0+8(FP),F
C	108(F),N;B(N)(H*1),N;W$104,F;A(F)(H*1),F;A	56a,O;C-12(O),J;W$20,F;A	F,(H)(J*1);C-8(O),F;B	N,(H)(F*1);A	64a,M;A	M,F;C	20(D),N;A	N,(H)(F*1);B	G,D;X	K,K;A$8390265,G;B D,(g);A K,8a;A G,12a;A M,16a;R ·gcasmFwdFn13852(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;V	a4;B	32(F),G;A	68a,K;C	4(K),H;A(H)(G*1),H;AA$6,H;AC	a1;A	56a,H;A	D,G;B	F,D;U	a6;a1:B	72a,M;A(M)(G*1),N;C-1(N),O;A	O,(G)(M*1);I	N,$1;Z	a2;A	56a,H;A	D,G;B	F,D;U	a6;a2:A	D,60a;AA$7,H;AC	a3;B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	56a,H;A	60a,G;U	a6;a3:B	F,D;B D,(g);A K,8a;R ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:X	D,D
A D,r0+16(FP)
d
a5:B	G,D;A	56a,H;A	60a,G;a6:A	H,80(D);A	G,D
A D,r0+16(FP)
d

DATA ·gcf64_c008000000000000+0(SB)/8,$0xc008000000000000
GLOBL ·gcf64_c008000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c00921fb54442d18+0(SB)/8,$0xc00921fb54442d18
GLOBL ·gcf64_c00921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_4008000000000000+0(SB)/8,$0x4008000000000000
GLOBL ·gcf64_4008000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff8000000000000+0(SB)/8,$0x3ff8000000000000
GLOBL ·gcf64_3ff8000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn35651_jtpc(SB),NOSPLIT,$0-8
Ad ·Fn35651(SB),D
B D,ret+0(FP)
d
TEXT ·Fn3695_jtpc(SB),NOSPLIT,$0-8
Ad ·Fn3695(SB),D
B D,ret+0(FP)
d
TEXT ·Fn8471_jtpc(SB),NOSPLIT,$0-8
Ad ·Fn8471(SB),D
B D,ret+0(FP)
d
