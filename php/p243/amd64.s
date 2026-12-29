//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp3 ·gcasmH3
#define Hp69 ·gcasmH69
#define Hp9 ·gcasmH9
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
#define C AX
#define D LEAL
#define E MOVLQSX
#define F DX
#define G CX
#define H SI
#define I CMPL
#define J BX
#define K TESTL
#define L R10
#define M R8
#define N CALL
#define O DI
#define P R11
#define Q NO_LOCAL_POINTERS
#define R JNE
#define S R9
#define T MOVBLZX
#define U JMP
#define V ADDL
#define W XORL
#define X R12
#define Y JEQ
#define Z R13
#define c RET
#define d SP
#define f R15
#define g MOVWLZX
#define j ADJSP
#define k CMPQ
#define l ADDQ
#define n BYTE
#define q ANDL
#define r SUBL
#define s MOVB
#define t INCL
#define u CMOVLNE
#define v MOVBQSX
#define w SHRL
#define y JLS
#define z SHLQ
#define AA SHLL
#define AB LONG
#define AC JGE
#define AD JCS
#define AE ORL
#define AF JHI
#define AG JGT
#define AH MOVW
#define AI BTL
#define AJ JCC
#define AK DECL
#define AM ROLL
#define AN LEAQ
#define AO MOVWQSX
#define AP XCHGL
#define AQ TESTB
#define AR SETEQ
#define AS CMOVLEQ
#define AT JLE
#define AU NEGL
#define AV CMOVLLT
#define AW MOVSD
#define AY SETNE
#define AZ JLT
#define Aa CMOVLCS
#define Ac UCOMISD
#define Ad IMUL3L
#define Af TESTQ
#define Ag SETCS
#define Ah NEGQ
#define Aj CMOVLLS
#define Ak SHRQ
#define Al SETLT
#define Am SARL
#define An BSRQ
#define Aq SETGE
#define Ar CMOVLGE
#define As CMOVLHI
#define At IMUL3Q
#define Au IMULQ
#define Av CMOVLGT
TEXT ·Fn10163(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;A	80(C),M;A	M,68a;D-32(M),S;A	S,80(C);B	·_consts+880(SB),S;A(S)(F*1),S;D-8(M),L;A	S,(F)(L*1);B	·_consts+888(SB),S;B(S)(F*1),S;D-16(M),L;A	L,76a;B	S,(F)(L*1);B	·_consts+896(SB),S;B(S)(F*1),S;D-24(M),L;B	S,(F)(L*1);V$-24,M;A	M,72a;A$9230287,G;A$7,O;A	J,H;A$28082188,J;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn10164(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A$28082204,J;A$9195895,G;A$4,O
A	l0+8(FP),H
A	72a,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn10164(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A$28082220,J;A$9182097,G;A$5,O
A	l0+8(FP),H
A	72a,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn10164(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A$28082236,J;A$9304530,G;A$7,O
A	l0+8(FP),H
A	72a,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn10164(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A$28082252,J;A$9220544,G;A$6,O
A	l0+8(FP),H
A	72a,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn10164(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A$28082268,J;A$9178821,G;A$4,O
A	l0+8(FP),H
A	72a,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn10164(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A$28082300,J;A$9247156,G;A$8,O
A	l0+8(FP),H
A	72a,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn10164(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A$28082284,J;A$9183299,G;A$8,O
A	l0+8(FP),H
A	72a,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn10164(SB)
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:W	C,C
A C,r0+16(FP)
c
a1:B	32(F),G;A	76a,J;A(J)(G*1),C;A	68a,G;A	G,80(F)
A C,r0+16(FP)
c

TEXT ·Fn10191(SB),$128-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	80(C),J;A	J,68a;D-64(J),H;A	H,72a;A	H,80(C);B	·_consts+904(SB),H;A(H)(F*1),H;D-8(J),M;A	H,(F)(M*1);B	·_consts+912(SB),H;B(H)(F*1),H;D-16(J),M;A	M,92a;B	H,(F)(M*1);B	·_consts+920(SB),H;B(H)(F*1),H;D-24(J),M;B	H,(F)(M*1);D	28(G),H;g(F)(H*1),H;D-32(J),M;w$1,H;A	H,(F)(M*1);D-24(J),F;A	F,88a;D-32(J),O;A	F,J;A$9844101,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn9948(SB)
B	m+0(FP),C
I	40(C),$0;R	ai;B	32(C),F
A	l1+12(FP),H
V$24,H;A(H)(F*1),H;A	68a,O;D-48(O),M;A	H,(F)(M*1);V$-48,O;A	88a,J;A$9844101,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn9948(SB)
B	m+0(FP),C
I	40(C),$0;R	ai;B	32(C),F;A	68a,H;D-20(H),M;A	M,84a;A(M)(F*1),G;K	G,G;Y	a0;A	88a,S;A	S,L;A(L)(F*1),L;K	L,L;Y	a0;D-1(G),P;D	4(L),X;I	X,P;y	a2;a0:A	92a,H;A(F)(H*1),J;V$1028,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	92a,O;A	C,(H)(O*1);A	84a,M;V$1028,(H)(M*1);A	88a,S;A	S,L;A(L)(H*1),L;K	L,L;Y	a1;B	H,F;A	C,X
B	m+0(FP),C
U	a3;a1:A	C,P;s$0,(H)(P*1);B	H,F;A	C,X;W	L,L
B	m+0(FP),C
U	a3;a2:A	92a,P;A(F)(P*1),X;a3:B	F,104a;D(X)(L*1),J;A$9844181,G;A$4,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	92a,F;B	104a,H;A(H)(F*1),F;A	88a,M;A	M,M;B	M,96a;V(H)(M*1),F;V$4,F;A	F,F;s$0,(H)(F*1);V$4,(H)(M*1)
B	m+0(FP),C
A	l2+16(FP),J
W	G,G;A	G,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn9978(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ai;B	32(F),H;K	C,C;Y	aa;A	C,64a;A	C,M;D	8(C),S;A	S,80a;A	84a,L;A(H)(L*1),P;A(M)(H*1),O;A	O,60a;A(S)(H*1),G;A	G,76a;K	P,P;Y	a4;B	96a,M;A(H)(M*1),X;K	X,X;Y	a4;D-1(P),Z;D(O)(X*1),f;I	Z,f;AJ	a6;a4:A	92a,M;A(H)(M*1),J;D(P)(O*1),G;D	1024(G),G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	92a,O;A	C,(H)(O*1);A	84a,M;A(M)(H*1),S;A	60a,L;D(S)(L*1),S;D	1024(S),S;A	S,(H)(M*1);B	96a,S;A(S)(H*1),P;K	P,P;Y	a5;A	76a,G;A	L,O;B	S,M;A	80a,S;A	84a,L;A	C,Z;A	P,X;A	64a,C;A	92a,P;U	a7;a5:A	C,P;s$0,(H)(P*1);A	76a,G;A	L,O;B	S,M;A	80a,S;A	84a,L;A	92a,P;A	C,Z;W	X,X;A	64a,C;U	a7;a6:A	92a,P;A(H)(P*1),Z;a7:K	O,O;Y	a8;B	H,112a;D(X)(Z*1),J;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	64a,C
B	m+0(FP),F
B	112a,H;A	60a,O;B	96a,M;A	80a,S;A	84a,L;A	92a,P;a8:A(H)(P*1),X;V(H)(M*1),X;V	O,X;A	X,X;s$0,(H)(X*1);V	O,(H)(M*1);D	12(C),X;A(H)(X*1),Z;D-1(Z),f;A	f,(H)(X*1);I	Z,$1;R	ae;A(H)(S*1),J;K	J,J;Y	a9;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);A	64a,C
B	m+0(FP),F
a9:A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),H;B	C,F;B	96a,M;A	84a,L;A	92a,P;U	ae;aa:A	84a,M;A(H)(M*1),G;K	G,G;Y	ab;B	96a,S;A(H)(S*1),L;K	L,L;Y	ab;D-1(G),P;D	3(L),X;I	X,P;y	ac;ab:A	92a,O;A(H)(O*1),J;V$1027,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	92a,O;A	C,(H)(O*1);A	84a,M;V$1027,(H)(M*1);B	96a,S;A(S)(H*1),L;K	L,L;R	ad;A	C,P;s$0,(H)(P*1);W	L,L;U	ad;ac:A	92a,P;A(H)(P*1),C;ad:B	H,104a;D(C)(L*1),J;B	F,C;A$9335120,G;A$3,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	92a,F;B	104a,H;A(H)(F*1),M;B	96a,S;V(H)(S*1),M;V$3,M;A	M,M;s$0,(H)(M*1);V$3,(H)(S*1)
B	m+0(FP),F
B	S,M;A	84a,L;A	92a,P;ae:A(H)(L*1),G;K	G,G;Y	af;A(H)(M*1),S;K	S,S;Y	af;D-1(G),X;D	1(S),Z;I	Z,X;y	ag;af:A(H)(P*1),J;V$1025,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	92a,O;A	C,(H)(O*1);A	84a,M;V$1025,(H)(M*1);B	96a,M;A(M)(H*1),S;K	S,S;R	ah;A	C,L;s$0,(H)(L*1);W	S,S;U	ah;ag:A(H)(P*1),C;ah:B	H,104a;D(C)(S*1),J;B	F,C;A$9843598,G;A$1,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	92a,F;B	104a,H;A(H)(F*1),M;B	96a,S;V(H)(S*1),M;t	M;A	M,M;s$0,(H)(M*1);t(H)(S*1)
A	l0+8(FP),M
A	M,M;B	M,96a;A(H)(M*1),J;A(H)(F*1),F;A	72a,O;A	O,M;A	F,(H)(M*1)
B	m+0(FP),C
A$8635152,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn9881(SB)
B	m+0(FP),C
I	40(C),$0;R	ai;B	32(C),G;B	96a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn9882(SB)
B	m+0(FP),C
I	40(C),$0;Y	aj;ai:
c
aj:B	32(C),G;A	92a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);A	68a,G
B	m+0(FP),F
A	G,80(F)
c

TEXT ·Fn10207(SB),$136-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	80(C),H;D-32(H),M;A	M,80(C);B	·_consts+928(SB),S;A(S)(F*1),S;D-8(H),L;A	S,(F)(L*1);B	·_consts+936(SB),S;B(S)(F*1),S;D-16(H),L;B	S,(F)(L*1);B	·_consts+944(SB),S;B(S)(F*1),S;D-24(H),P;B	S,(F)(P*1);D	204(O),S;T(F)(S*1),S;AI$0,S;AJ	au;D	48(O),S;A(F)(S*1),F;K	F,F;Y	au
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,76a;A	M,72a;A	L,100a;D	72(O),J;W	G,G;A	G,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn9978(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ar;K	C,C;R	a0;B	F,C;A	76a,H;U	au;a0:A	C,68a;A	76a,J;V$-24,J;A	J,96a;B	F,C
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn10206(SB)
B	m+0(FP),C
I	40(C),$0;R	ar;B	32(C),F;A	76a,H;D-20(H),M;A	M,92a;A(M)(F*1),G;K	G,G;Y	a1;A	96a,S;A	S,L;A(L)(F*1),L;K	L,L;Y	a1;D-1(G),P;D	1(L),X;I	X,P;y	a3;a1:A	100a,H;A(F)(H*1),J;V$1025,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	100a,O;A	C,(H)(O*1);A	92a,M;V$1025,(H)(M*1);A	96a,S;A	S,L;A(L)(H*1),L;K	L,L;Y	a2;A	O,P;B	H,F;A	C,X
B	m+0(FP),C
A	76a,H;U	a4;a2:A	C,P;s$0,(H)(P*1);A	O,P;B	H,F;A	C,X;W	L,L
B	m+0(FP),C
A	76a,H;U	a4;a3:A	100a,P;A(F)(P*1),X;a4:V	X,L;A	L,L;s$40,(F)(L*1);A(F)(P*1),L;A	S,S;B	S,104a;V(F)(S*1),L;t	L;A	L,L;s$0,(F)(L*1);A(F)(S*1),L;D	1(L),X;A	X,(F)(S*1);A	68a,Z;A	Z,f;D	8(Z),G;A	G,88a;A(F)(M*1),J;A(F)(f*1),O;A	O,60a;A(G)(F*1),f;A	f,84a;K	J,J;Y	a5;I	L,$-1;Y	a5;D-1(J),H;D(L)(O*1),L;D	1(L),L;I	L,H;y	a7;a5:A(F)(P*1),F;D(J)(O*1),G;D	1024(G),G;A	F,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	100a,O;A	C,(H)(O*1);A	92a,M;A(M)(H*1),S;A	60a,L;D(S)(L*1),S;D	1024(S),S;A	S,(H)(M*1);B	104a,S;A(S)(H*1),P;K	P,P;Y	a6;A	88a,G;A	L,O;A	68a,Z;A	84a,f;B	H,F;A	C,H;A	P,X
B	m+0(FP),C
A	100a,P;U	a8;a6:A	C,P;s$0,(H)(P*1);A	88a,G;A	L,O;A	100a,P;A	68a,Z;A	84a,f;B	H,F;A	C,H;W	X,X
B	m+0(FP),C
U	a8;a7:A(F)(P*1),H;a8:K	O,O;Y	a9;B	F,112a;D(X)(H*1),J;A	f,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB)
B	m+0(FP),C
A	88a,G;B	112a,F;A	60a,O;A	92a,M;B	104a,S;A	100a,P;A	68a,Z;a9:A(F)(P*1),H;V(F)(S*1),H;V	O,H;A	H,H;s$0,(F)(H*1);A(F)(S*1),H;D(H)(O*1),L;A	L,(F)(S*1);A(F)(M*1),X;K	X,X;Y	aa;K	L,L;Y	aa;D-1(X),f;D(H)(O*1),H;D	4(H),H;I	H,f;y	ac;aa:A(F)(P*1),J;D	1028(X),G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	100a,O;A	C,(H)(O*1);A	92a,M;V$1028,(H)(M*1);B	104a,S;A(S)(H*1),L;K	L,L;Y	ab;B	H,F;A	C,H
B	m+0(FP),C
U	ad;ab:A	C,P;s$0,(H)(P*1);B	H,F;A	C,H;W	L,L
B	m+0(FP),C
U	ad;ac:A(F)(P*1),H;ad:B	F,112a;D(H)(L*1),J;A$9611024,G;A$4,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	100a,F;B	112a,H;A(H)(F*1),M;B	104a,S;V(H)(S*1),M;V$4,M;A	M,M;s$0,(H)(M*1);V$4,(H)(S*1);A	68a,J;D	12(J),M;A(H)(M*1),L;D-1(L),P;A	P,(H)(M*1);I	L,$1;R	af;A	88a,G;A(H)(G*1),G;K	G,G;Y	ae
B	m+0(FP),C
A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);A	68a,J;ae:
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);af:
A	l2+16(FP),J
V$56,J
B	m+0(FP),C
W	G,G;A	G,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn9978(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ar;B	32(F),H;K	C,C;Y	am;A	C,64a;A	C,M;D	8(C),S;A	S,88a;A	92a,L;A(L)(H*1),P;A(M)(H*1),O;A	O,56a;A(S)(H*1),G;A	G,80a;K	P,P;Y	ag;B	104a,M;A(H)(M*1),X;K	X,X;Y	ag;D-1(P),Z;D(X)(O*1),f;I	Z,f;AJ	ai;ag:A	100a,M;A(H)(M*1),J;D(P)(O*1),G;D	1024(G),G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	100a,O;A	C,(H)(O*1);A	92a,M;A(M)(H*1),S;A	56a,L;D(S)(L*1),S;D	1024(S),S;A	S,(H)(M*1);B	104a,S;A(S)(H*1),P;K	P,P;Y	ah;A	80a,G;A	L,O;B	S,M;A	88a,S;A	92a,L;A	C,Z;A	P,X;A	64a,C;A	100a,P;U	aj;ah:A	C,P;s$0,(H)(P*1);A	80a,G;A	L,O;B	S,M;A	88a,S;A	92a,L;A	100a,P;A	C,Z;W	X,X;A	64a,C;U	aj;ai:A	100a,P;A(H)(P*1),Z;aj:K	O,O;Y	ak;B	H,120a;D(X)(Z*1),J;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	64a,C
B	m+0(FP),F
B	120a,H;A	56a,O;B	104a,M;A	88a,S;A	92a,L;A	100a,P;ak:A(H)(P*1),X;V(H)(M*1),X;V	O,X;A	X,X;s$0,(H)(X*1);V	O,(H)(M*1);D	12(C),X;A(H)(X*1),Z;D-1(Z),f;A	f,(H)(X*1);I	Z,$1;R	an;A(H)(S*1),J;K	J,J;Y	al;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);A	64a,C
B	m+0(FP),F
al:A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),H;B	C,F;B	104a,M;A	92a,L;A	100a,P;U	an;am:B	104a,M;A	92a,L;A	100a,P;an:A(H)(L*1),G;K	G,G;Y	ao;A(H)(M*1),S;K	S,S;Y	ao;D-1(G),X;D	2(S),Z;I	Z,X;y	ap;ao:A(H)(P*1),J;V$1026,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	100a,O;A	C,(H)(O*1);A	92a,M;V$1026,(H)(M*1);B	104a,M;A(M)(H*1),S;K	S,S;R	aq;A	C,L;s$0,(H)(L*1);W	S,S;U	aq;ap:A(H)(P*1),C;aq:B	H,112a;D(C)(S*1),J;B	F,C;A$9825777,G;A$2,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	100a,F;B	112a,H;A(H)(F*1),M;B	104a,S;V(H)(S*1),M;V$2,M;A	M,M;s$0,(H)(M*1);V$2,(H)(S*1)
A	l0+8(FP),M
A	M,M;B	M,104a;A(H)(M*1),J;A(H)(F*1),F;A	72a,O;A	O,M;A	F,(H)(M*1)
B	m+0(FP),C
A$8635152,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn9881(SB)
B	m+0(FP),C
I	40(C),$0;R	ar;B	32(C),G;B	104a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn9882(SB)
B	m+0(FP),C
I	40(C),$0;Y	as;ar:
c
as:B	32(C),G;A	100a,F;A(F)(G*1),J;K	J,J;R	at;A	76a,H;U	au;at:B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
A	76a,H;au:A	H,80(C)
c

TEXT ·Fn10330(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),F;A	H,M;r	F,M;I	M,$65536;AC	a0;N Hp9(SB);U	ab;a0:
B	C,m+0(FP)
A	G,l1+12(FP)
A	H,60a;B	32(C),F;D-32(H),M;A	M,80(C);D	28(J),S;A(S)(F*1),S;D	24(J),L;T(F)(L*1),L;B	·_consts+952(SB),P;A(P)(F*1),P;D-28(H),X;A	P,(F)(X*1);A	M,P;D-12(H),X;A	X,(F)(P*1);D-24(H),P;D-4(H),X;A	X,(F)(P*1);D-20(H),P;D-8(H),X;A	X,(F)(P*1);D	16(J),F;I	L,$8;A$0,G;AS	F,G;A	S,J;A$8603560,O;A	M,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11539(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a6;I	C,$-1;R	a1;A	60a,M;U	a8;a1:B	32(F),H;A	60a,M;D-12(M),S;A(H)(S*1),S;A(S)(H*1),S;V$-8,S;A	S,S;A(S)(H*1),S;K	S,S;Y	a5;D-4(M),O;A(O)(H*1),J;K	J,J;R	a2;A$-1,C;U	a4;a2:D	24(S),O;A	O,68a;A(O)(H*1),S;K	S,S;Y	a3;B	·_consts+960(SB),L;l	L,H;E(H),H;B	64(F),L;k	L,H;y	aa;B	56(F),L;z$4,H;B(L)(H*1),C;B	8(L)(H*1),H;B	Ty0(SB),L;k	C,L;R	a9;A	J,64a;B(H),G;B	F,C;A	S,J;B	H,F;j$-32;N	G;j$32
B	m+0(FP),C
I	40(C),$0;R	a6;B	C,F;A	64a,J;a3:B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn15578(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),H;A	68a,F;A	C,(H)(F*1);K	C,C;A$-1,C;A$0,F;u	F,C;B	G,F;A	60a,M;a4:
A	l1+12(FP),G
V$8,G;I	C,$-1;A$3,C;A$2,J;AS	J,C;A	C,(H)(G*1);U	a8;a5:B	F,C;W	J,J;A$8520852,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
c
a7:A	60a,M;a8:A	M,80(F)
c
a9:B	L,J;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:U	ab

TEXT ·Fn10456(SB),$104-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,72a;D-16(O),H;A	H,80(C);D	28(J),M;A(M)(F*1),J;A	H,M;D-4(O),S;A	S,(F)(M*1);A$8685424,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;I	C,$-1;Y	a8;B	32(F),H;A	72a,M;V$-4,M;A	M,84a;A(M)(H*1),M;A(M)(H*1),J;B	·_consts+968(SB),M;A(M)(H*1),O;B	F,C;A$8401704,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13504(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;K	C,C;Y	a8;B	32(F),G;A	C,J;A(G)(J*1),H;K	H,H;R	a0
A	l1+12(FP),J
A$2,C;U	a7;a0:D	8(C),H;B(H)(G*1),O;D	16(C),M;B(G)(M*1),M;k	M,O;AF	a1
A	l1+12(FP),J
A$2,C;U	a7;a1:B	J,88a;A	H,80a;B	F,C;B C,(d);N ·gcasmFwdFn11442(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a5;A	C,76a;B	32(G),F;B	88a,M;A(M)(F*1),J;A	80a,M;B(M)(F*1),F;D	8(C),H;B	G,C;B	F,G;W	O,O;B C,(d);A J,8a;B G,16a;A O,24a;A H,28a;N ·gcasmFwdFn37510(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a5;K	C,C;Y	a2;A	76a,J;U	a3;a2:B	32(F),H;A	84a,M;A(M)(H*1),M;A(M)(H*1),M;V$8,M;B(M)(H*1),M;A	76a,S;V$72,S;B	M,(H)(S*1);B	88a,M;A(M)(H*1),J;A	80a,M;B(M)(H*1),G;B	F,C;W	O,O;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn37423(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),H;A	76a,J;A	J,O;A	C,(H)(O*1);K	C,C;R	a4;a3:B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),C;B	G,F
A	l1+12(FP),J
B	C,G;A$2,C;U	a7;a4:A	80a,O;INCQ(H)(O*1);B	·_consts+976(SB),O;A(O)(H*1),G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13502(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
c
a6:B	32(F),G
A	l1+12(FP),J
A	J,H;A	C,(G)(H*1);A$265,C;a7:V$8,J;A	C,(G)(J*1);a8:A	72a,C;A	C,80(F)
c

TEXT ·Fn10507(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,72a;D-96(O),H;A	H,80(C);D	28(J),M;A(M)(F*1),J;D-84(O),M;D-80(O),S;A	S,(F)(M*1);D-88(O),M;D-72(O),S;A	S,(F)(M*1);D-92(O),M;D-76(O),S;A	S,(F)(M*1);A	H,M;D-68(O),S;A	S,(F)(M*1);A$8549570,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;I	C,$-1;Y	a6;B	32(F),M
A	l0+8(FP),S
V$16,S;A(S)(M*1),S;V$-32,S;A	S,S;A(S)(M*1),S;K	S,S;Y	a4;A	S,L;A(L)(M*1),J;K	J,J;Y	a4;V$14,S;T(M)(S*1),S;I	S,$1;Y	a3;A	72a,H;D-80(H),S;A(S)(M*1),S;K	S,S;Y	a2;D-76(H),S;A(S)(M*1),S;K	S,S;R	a0;B	F,C;A$1,J;B C,(d);A J,8a;N ·gcasmFwdFn11516(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	G,F;U	a6;a0:A	J,76a;D-68(H),S;A(S)(M*1),G;V$-64,H;B	F,C;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37509(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),H;K	C,C;Y	a1
A	l1+12(FP),C
V$8,C;A$2,(H)(C*1);U	a6;a1:A	72a,M;D-48(M),S;B(H)(S*1),G;V$-72,M;A(M)(H*1),O;B	F,C;A	76a,J;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn37417(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),G
A	l1+12(FP),J
V$8,J;K	C,C;A$3,C;A$2,H;u	H,C;A	C,(G)(J*1);U	a6;a2:B	F,C;A$2,J;B C,(d);A J,8a;N ·gcasmFwdFn11516(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	G,F;U	a6;a3:B	F,C;W	J,J;A$9049254,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;U	a6;a4:B	F,C;A$8521288,J;W	G,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
c
a6:A	72a,C;A	C,80(F)
c

TEXT ·Fn10539(SB),$56-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;l	·_consts+984(SB),F;T(F),F;A	F,44a;K	F,F;A$1,H;A$9,M;u	M,H;V	G,H;K	O,O;Y	a0;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn11413(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),G;U	a1;a0:A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),G;a1:
A	l0+8(FP),F
A	F,J;T(G)(J*1),J;K	C,C;A$0,H;A$8,O;u	O,H;A	44a,O;K	O,O;A$0,M;u	H,M;D(C)(M*1),H;K	J,J;Y	a3
A	l1+12(FP),M
K	M,M;Y	a2;t	F;D-1(M),S;A	H,L;U	aa;a2:K	O,O;A	H,F;U	a5;a3:K	O,O;A	H,F
A	l1+12(FP),M
U	a5;a4:W	C,C
A C,r0+24(FP)
c
a5:A	H,J;s$0,(G)(J*1);Y	a8;A	C,J;A	M,(G)(J*1);B	·_consts+992(SB),J;T(G)(J*1),J;I	J,$1;R	a8;B	·_consts+1000(SB),J;A(G)(J*1),J;K	J,J;Y	a8
A	l2+16(FP),H
K	H,H;Y	a6;A$82,C;U	a7;a6:A$81,C;a7:A	J,H;A(G)(H*1),H;I	H,C;Y	a8;D(J)(C*8),J;D	8(J),J;A	J,J;INCQ(G)(J*1);a8:A	F,C
A C,r0+24(FP)
c
a9:t	F;AK	S;A	H,P;A	J,H;A	P,J;aa:A	H,P;s	BL,(G)(P*1);D	1(H),J;A	F,H;T(G)(H*1),H;K	H,H;Y	ab;K	S,S;R	a9;K	O,O;A	L,F;A	J,H;U	a5;ab:K	O,O;A	L,F;A	J,H;U	a5

TEXT ·Fn10703(SB),$88-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
A	80(C),S;A	96(C),L;A	S,P;r	L,S;I	S,$65536;AC	a0;N Hp9(SB);U	ak;a0:B	32(C),S;D-16(P),L;A	L,80(C);A	G,L;A(L)(S*1),X;V$112,X;l	X,S;E(S),S;B	64(C),X;k	X,S;y	aj;B	56(C),X;z$4,S;B(S)(X*1),Z;B	8(S)(X*1),F;B	Ty2(SB),S;k	Z,S;R	ai
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
A	P,68a;B	L,72a;B(F),S;D-3(P),L;A	G,J;A	L,G;A$3,O;j$-24;N	S;j$24
B	m+0(FP),S
I	40(S),$0;R	a5;I	C,$1;R	a1;A$1,C;U	a7;a1:B	32(S),H;A	68a,O;D-3(O),M;g(H)(M*1),M;D-1(O),L;T(H)(L*1),L;AA$16,L;AE	L,M;K	M,M;Y	a4;B	·_consts+1008(SB),L;l	L,H;E(H),H;B	64(S),L;k	L,H;y	ah;B	56(S),L;z$4,H;B(H)(L*1),C;B	8(H)(L*1),F;B	Ty3(SB),J;k	C,J;R	ag;A	M,60a;B(F),G;B	S,C
A	l2+16(FP),J
j$-24;N	G;j$24
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),S;B	72a,L;A(L)(S*1),L;V$112,L;l	L,S;E(S),S;B	64(G),L;k	L,S;y	af;B	56(G),L;z$4,S;B(S)(L*1),P;B	8(S)(L*1),F;B	Ty2(SB),J;k	P,J;R	ae;A	C,64a;B(F),S
A	l1+12(FP),J
A	l2+16(FP),O
A	l3+20(FP),H
A	l4+24(FP),M
A	C,L;B	G,C;A	L,G;j$-24;N	S;j$24
B	m+0(FP),S
I	40(S),$0;R	a5;I	C,$1;R	a2;B	32(S),H;A$1,C;U	a3;a2:B	S,C;A	60a,J;B C,(d);A J,8a;N ·gcasmFwdFn10761(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),M
A	l0+8(FP),S
V$8,S;A(S)(M*1),S;D	20(S),L;A	C,(M)(L*1);A	C,L;V$44,S;l	M,S;E(S),S;B	64(G),P;A(L)(M*1),J;k	P,S;y	ad;B	56(G),M;z$4,S;B(S)(M*1),C;B	8(S)(M*1),F;B	Ty4(SB),M;k	C,M;R	ac;B(F),M;B	G,C;A	60a,G;A	64a,O
A	l2+16(FP),H
j$-24;N	M;j$24
B	m+0(FP),M
I	40(M),$0;R	a5;B	32(M),H;B	M,S;a3:A	64a,J;K	J,J;Y	a7;l	·_consts+1016(SB),H;E(H),H;B	64(S),O;k	O,H;y	ab;B	56(S),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty0(SB),H;k	M,H;R	aa;A	C,56a;B(F),G;B	S,C;j$-24;N	G;j$24
B	m+0(FP),G
I	40(G),$0;R	a5;B	G,S;A	56a,C;U	a7;a4:B	S,C
A	l2+16(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn10761(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),S
A	l0+8(FP),L
V$8,L;A(L)(S*1),L;V$20,L;A	C,(S)(L*1);A	C,L;B	72a,P;A(S)(P*1),P;V$112,P;l	S,P;E(P),P;B	64(G),X;A(L)(S*1),S;k	X,P;y	a9;B	56(G),L;z$4,P;B(P)(L*1),C;B	8(P)(L*1),F;B	Ty2(SB),J;k	C,J;R	a8;B(F),L;B	G,C
A	l1+12(FP),J
A	S,G
A	l2+16(FP),O
A	l3+20(FP),H
A	l4+24(FP),M
j$-24;N	L;j$24
B	m+0(FP),S
I	40(S),$0;Y	a6;a5:W	C,C
A C,r0+32(FP)
c
a6:I	C,$1;AR	CL;T	CL,C;a7:A	68a,G;A	G,80(S)
A C,r0+32(FP)
c
a8:B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);aa:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:B	M,J;B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);ae:B	P,C;B	Ty1(SB),G;N	Tsig(SB);af:N	Tbnd(SB);ag:B	Ty1(SB),G;N	Tsig(SB);ah:N	Tbnd(SB);ai:B	Z,C;B	S,J;B	Ty1(SB),G;N	Tsig(SB);aj:N	Tbnd(SB);ak:AP	C,C;U	ak

TEXT ·Fn10866(SB),$144-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),X;A	F,Z;r	X,F;I	F,$65536;AC	a0;N Hp9(SB);U	ab;a0:
B	C,m+0(FP)
A	G,l1+12(FP)
A	Z,124a;B	32(C),F;D-16(Z),X;A	X,112a;A	X,80(C);A	J,X;A(X)(F*1),X;D	4(J),Z;A(Z)(F*1),O;D	788(J),Z;A(Z)(F*1),H;D	136(J),Z;A(Z)(F*1),M;A	X,Z;A(Z)(F*1),L;A	L,108a;D	4(X),Z;A(Z)(F*1),P;A$14,56a;D	700(J),S;A	G,J;A	X,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;A P,36a;A 56a,X;A X,40a;N ·gcasmFwdFn10846(SB);E 48a,C
B	m+0(FP),F
I	40(F),$0;R	a5;K	C,C;Y	a1;A$1,C;U	a8;a1:B	32(F),M
A	l1+12(FP),S
A	S,L;A(L)(M*1),J;K	J,J;R	a2;A$2120,C;U	a3;a2:I	J,$1;R	a4;A$2123,C;a3:A	112a,H;A	H,S;A	C,(M)(S*1);B	F,C;W	J,J;A$2,G;A$9514357,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;W	J,J;A$2,G;A$9038190,O;A	J,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;A$1,C;U	a8;a4:D	16(S),H;D-1(J),O;A	O,(M)(H*1);B	·_consts+1008(SB),O;l	M,O;E(O),O;B	64(F),M;k	M,O;y	aa;B	56(F),M;z$4,O;B(M)(O*1),C;B	8(M)(O*1),O;B	Ty3(SB),M;k	C,M;R	a9;A	H,120a;B(O),G;B	F,C;B	O,F;j$-56;N	G;j$56
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:W	C,C
A C,r0+16(FP)
c
a6:B	32(G),F
A	l1+12(FP),H
V$12,H;A	C,(F)(H*1);A	120a,M;A(M)(F*1),O;K	O,O;Y	a7;B	F,128a;A	H,116a;A	108a,F;t	F;A	C,J;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB)
B	m+0(FP),G
B	128a,F;A	116a,H;A	120a,M;a7:A(H)(F*1),J;V(F)(M*1),J;A	J,J;s$0,(F)(J*1);B	G,F;W	C,C;a8:A	124a,G;A	G,80(F)
A C,r0+16(FP)
c
a9:B	M,J;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:U	ab

TEXT ·Fn1092(SB),$104-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,76a;D-32(O),H;A	H,80(C);D-8(O),M;A	M,84a;B$-1,(F)(M*1);D	28(J),M;A(M)(F*1),J;A	H,M;D-8(O),S;A	S,(F)(M*1);A$8784403,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a2;I	C,$-1;Y	a3;B	32(F),H;A	84a,M;B(H)(M*1),J;k	J,$-1;Y	a1;k	J,$4;AD	a0;B	F,C;A$1,J;A$9314091,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;U	a3;a0:B	F,C
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn1093(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;U	a3;a1:B	F,C;B C,(d);N ·gcasmFwdFn13254(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F
A	l1+12(FP),H
D	8(H),O;A$775,(F)(O*1);A	H,H;B	H,88a;A	C,(F)(H*1);A	C,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn13263(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A	76a,G;V$-24,G;A	G,80a;W	J,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn1093(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F;B	88a,H;A(H)(F*1),J;W	G,G;A	80a,O;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn13303(SB);E 32a,C
B	m+0(FP),C
I	40(C),$0;R	a2;A$1,J;A	80a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn1093(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F;B	88a,H;A(H)(F*1),J;A$1,G;A	80a,O;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn13303(SB);E 32a,C
B	m+0(FP),C
I	40(C),$0;R	a2;A$2,J;A	80a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn1093(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F;B	88a,H;A(H)(F*1),J;A$2,G;A	80a,O;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn13303(SB);E 32a,C
B	m+0(FP),C
I	40(C),$0;R	a2;A$3,J;A	80a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn1093(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F;B	88a,H;A(H)(F*1),J;A$3,G;A	80a,O;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn13303(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:A	76a,C;A	C,80(F)
c

TEXT ·Fn10992(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,56a;D-16(H),O;A	O,80(C);D	28(J),M;A(F)(M*1),M;K	M,M;R	a4;B	·_consts+1024(SB),M;A(F)(M*1),M;K	M,M;R	a0;V$8,G;A$2,(F)(G*1);U	a5;a0:A	O,64a;D	24(M),S;A(S)(F*1),J;K	J,J;R	a1;B	·_consts+32(SB),M;A(M)(F*1),M;A$6,J;U	a2;a1:
A	G,l1+12(FP)
A	J,68a;D	16(M),G;V$28,J;q$-8,J;A(G)(F*1),G;A	G,52a;B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a6;A	C,60a;B	32(G),F;B	F,72a;D	16(C),H;A	68a,O;A	O,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B$94489280513,M;B	M,(F)(H*1);D	20(C),J;B	G,C;A	52a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	60a,M;A	68a,F;D(F)(M*1),F;D	20(F),F;A	F,F;B	72a,H;s$0,(H)(F*1)
B	m+0(FP),C
A	l1+12(FP),G
B	H,F;A$262,J;a2:D	8(G),H;A	J,(F)(H*1);A	G,G;A	M,(F)(G*1);A$16,J;B C,(d);A J,8a;N ·gcasmFwdFn10967(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a6;K	C,C;Y	a3;B	G,C;A	56a,H;U	a5;a3:B	32(G),F;B	·_consts+1024(SB),M;A(F)(M*1),M;A	M,S;A(S)(F*1),S;V$8,M;A(M)(F*1),M;A	56a,L;V$-12,L;A	M,(F)(L*1);A	64a,H;A	H,M;V$20,S;A	S,(F)(M*1);B	G,C;A$8786758,J;A$8,G;A$9535716,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,C;A	56a,H;U	a5;a4:B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;B	G,C;A	56a,H;a5:A	H,80(C)
c
a6:
c

TEXT ·Fn11165(SB),$112-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	4(J),H;A(H)(F*1),H;K	G,G;Y	a8
A	J,l0+8(FP)
A	H,88a;A	H,G;A(G)(F*1),O;K	O,O;Y	a1;D	8(H),M;T(M)(F*1),M;AI$0,M;AJ	a0;B	·_consts+848(SB),G;A$0,(F)(G*1);A	O,J;B C,(d);A J,8a;N ·Fn14083(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	aa;B	32(G),F;K$127,C;R	a2;w$8,C;T	AL,C;U	a2;a0:B	G,96a;A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn37923(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	aa;B	32(G),F;B	96a,S;A$0,(F)(S*1);U	a2;a1:D	4(H),G;A(F)(G*1),F;I	F,$-1;Y	a7;A	G,92a;A	F,J;B C,(d);A J,8a;N ·gcasmFwdFn14042(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	92a,H;A$-1,(F)(H*1);a2:A	88a,J;D	16(J),S;A(S)(F*1),L;K	L,L;R	a3;A	J,H;A	C,G
B	m+0(FP),C
A	l0+8(FP),J
U	a9;a3:A	S,92a;A	C,84a;A	80(G),F;A	F,76a;D-16(F),S;A	S,80(G);D	20(L),J;V$-4,F;B	G,C;A	F,G;A$28254700,O;A$28254704,H;A$1,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn14097(SB);E 32a,C
B	m+0(FP),F
B	32(F),S;I	C,$-1;R	a4;B	·_consts+848(SB),G;A$44,(S)(G*1);U	a5;a4:B	·_consts+1032(SB),H;A(H)(S*1),G;A	C,J;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37760(SB);E 16a,C
B	m+0(FP),C
B	32(C),S;B	C,F;a5:A	76a,G;A	G,80(F);A	92a,G;A(S)(G*1),J;D	4(J),H;T(S)(H*1),H;AI$6,H;AD	a6;A	J,H;A(S)(H*1),O;D-1(O),M;A	M,(S)(H*1);I	O,$1;R	a6;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),S;A	92a,G;B	C,F;a6:A$0,(S)(G*1);B	F,C
A	l0+8(FP),J
A	88a,H;B	S,F;A	84a,G;U	a9;a7:W	C,C
A C,r0+16(FP)
c
a8:A	H,G;B$-4294967296,O;B	O,(F)(G*1);W	G,G;a9:A	G,80a;D	80(J),O;T(O)(F*1),F;AI$0,F;AD	ac;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	ab;aa:W	C,C
A C,r0+16(FP)
c
ab:A	80a,C
A C,r0+16(FP)
c
ac:A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);A	80a,C
A C,r0+16(FP)
c

TEXT ·Fn11471(SB),$72-20
Q
B m+0(FP),C
E l0+8(FP),J
A	80(C),G;A	G,48a;V$-16,G;A	G,60a;A	G,80(C);B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;I	C,$-1;R	a0
B	m+0(FP),C
B	32(C),F;B	·_consts+1040(SB),H;A(F)(H*1),H;V$172,H;T(F)(H*1),J;A	60a,O;A	O,H;A$-1,(F)(H*1);A$9545943,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11410(SB)
B	m+0(FP),F
I	40(F),$0;R	a1;W	C,C;U	a3;a0:D	1(C),J;A	J,56a
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;Y	a2;a1:W	C,C
A C,r0+16(FP)
c
a2:A	C,52a;A	C,J;A	56a,O;B	G,C
A	l0+8(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB)
B	m+0(FP),F
A	52a,C;a3:A	48a,G;A	G,80(F)
A C,r0+16(FP)
c

TEXT ·Fn11578(SB),$88-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
A	80(C),G;A	G,48a;V$-16,G;A	G,56a;A	G,80(C);D	28(M),J;q$-8,J;B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;D	16(C),H
A	l4+24(FP),O
A	O,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B$94489280513,M;B	M,(F)(H*1);K	O,O;Y	a0;A	C,52a;B	F,72a;D	20(C),J;B	G,C
A	l3+20(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	52a,C
B	m+0(FP),G
B	72a,F
A	l4+24(FP),O
a0:D(C)(O*1),H;D	20(H),H;A	H,H;s$0,(F)(H*1);A	48a,H;V$-8,H;A$262,(F)(H*1);A	56a,H;A	H,H;A	C,(F)(H*1)
A	l2+16(FP),J
V$28,J;q$-8,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;A	C,60a;B	32(G),M;D	16(C),S
A	l2+16(FP),O
A	O,(M)(S*1);D	8(C),S;B$0,(M)(S*1);A	C,S;B	S,64a;B$94489280513,L;B	L,(M)(S*1);K	O,O;Y	a1;B	M,72a;D	20(C),J;B	G,C
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	60a,C
B	m+0(FP),G
A	l2+16(FP),O
B	72a,M;B	64a,S;a1:D(C)(O*1),L;D	20(L),L;A	L,L;s$0,(M)(L*1)
A	l0+8(FP),L
A	L,L;A(L)(M*1),J;D	20(J),L;A(L)(M*1),L;V$24,L;l	L,M;E(M),M;B	64(G),L;k	L,M;y	a6;B	56(G),L;z$4,M;B(L)(M*1),P;B	8(L)(M*1),F;B	Ty4(SB),M;k	P,M;R	a5;B(F),M;A	56a,O;W	H,H;A	C,S;B	G,C;A	S,G;j$-24;N	M;j$24
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),G;A	60a,J;D	4(J),F;T(G)(F*1),F;AI$6,F;AD	a2;B	64a,F;A(F)(G*1),H;D-1(H),O;A	O,(G)(F*1);I	H,$1;R	a2;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;a2:A	56a,J;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
c
a4:A	48a,C;A	C,80(G)
c
a5:B	P,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);AP	C,C

TEXT ·Fn11743(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),S;A(S)(F*1),S;I	S,$2;AJ	a4
A	G,l1+12(FP)
K	S,S;Y	a3;D	56(J),S;T(S)(F*1),S;D	48(J),L;I	S,$6;Y	a1;I	S,$8;Y	a0;A$9,G;A$1,F;A$32,J;U	a5;a0:A	L,H;A(F)(H*1),H;V$16,H;A(H)(F*1),H;K	H,H;R	ab;U	a3;a1:A	L,68a;A	L,G;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn12028(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a6;K	C,C;Y	a2;B	32(G),F
A	l1+12(FP),G
A	C,H;U	ab;a2:B	G,C;A$9,G;A$1,F;A$32,J;A	68a,L;U	a5;a3:A$8192,J;A$9041838,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),C;B	·_consts+48(SB),G;A(C)(G*1),G;K	G,G;R	a7;B	·_consts+664(SB),G;A(G)(C*1),G;K	G,G;R	ae;U	a8;a4:W	J,J;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$1,G;W	F,F;W	J,J;W	L,L;a5:W	O,O;A	J,H;A	L,M;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a6
c
a6:
c
a7:
c
a8:W	G,G;a9:K	G,G;R	aa
A	l1+12(FP),G
B	C,F;U	ad;aa:B	C,F;A	G,H
A	l1+12(FP),G
ab:D	8(H),C;A(C)(F*1),C;K	C,C;Y	ad;V$4,C;A(F)(C*1),C;A	G,J;A	C,(F)(J*1);D	4(C),J;T(F)(J*1),J;AI$6,J;AD	ac;A	C,C;t(F)(C*1);D	8(G),C;A$262,(F)(C*1);U	a7;ac:D	8(G),C;A$6,(F)(C*1)
c
ad:D	8(G),C;A$2,(F)(C*1)
c
ae:D	12(G),F;A(F)(C*1),F;K	F,F;Y	af;D	12(F),J;A	F,F;T(F)(C*1),F;A(J)(C*1),J;I	F,$1;R	ah;K	J,J;R	ag;af:V$32,G;A(G)(C*1),G;K	G,G;R	ae;U	a8;ag:A	J,G;U	a9;ah:A	J,G;U	a9

TEXT ·Fn11798(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),S;A(S)(F*1),S;D-3(S),L;I	L,$-3;y	a9;B	·_consts+1048(SB),L;A(L)(F*1),L;V$84,L;D	56(J),P;T(P)(F*1),P;A(L)(F*1),L;D	48(J),X;I	P,$8;Y	a1;I	P,$1;R	a0;W	P,P;U	a2;a0:A$9,G;A$1,F;A$19,J;U	aa;a1:A	X,P;A(P)(F*1),P;a2:I	S,$1;R	a3;W	F,F;U	a7;a3:D	72(J),S;T(S)(F*1),S;D	64(J),L;I	S,$8;R	a4;A	L,S;A(F)(S*1),F;W	L,L;U	a7;a4:I	S,$1;R	a5;W	F,F;W	L,L;U	a7;a5:I	S,$6;R	a6;A	L,S;A(F)(S*1),L;W	F,F;U	a7;a6:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	L,68a;A	P,64a;A	L,J;A$2,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ab;K	C,C;Y	a8
A	l1+12(FP),G
A	l0+8(FP),J
A	64a,P;W	F,F;A	C,L
B	m+0(FP),C
a7:D	16(J),S;A	G,J;A	S,G;A	P,O;A	F,H;A	L,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11797(SB)
B	m+0(FP),F
I	40(F),$0;R	ab
c
a8:B	F,C;A$9,G;A$2,F;A$35,J;A	68a,X;U	aa;a9:A$1,J;A$2,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;A$1,G;W	F,F;W	J,J;W	X,X;aa:W	O,O;A	J,H;A	X,M;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	ab
c
ab:
c

TEXT ·Fn11820(SB),$40-8
Q
B m+0(FP),C
B	32(C),G;B	·_consts+1056(SB),F;A(F)(G*1),J;K	J,J;Y	a1;D	4(J),F;A(F)(G*1),F;AI$6,F;AD	a1;A	J,H;A(H)(G*1),O;D-1(O),M;A	M,(G)(H*1);I	O,$1;R	a1;AI$7,F;AJ	a0;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),G;U	a1;a0:B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G;a1:l	·_consts+1056(SB),G;A$0,(G);A$28088568,J;B C,(d);A J,8a;N ·gcasmFwdFn13757(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;A$28088900,J;B C,(d);A J,8a;N ·gcasmFwdFn13757(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;A$28088968,J;B C,(d);A J,8a;N ·gcasmFwdFn13757(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G;B	·_consts+1064(SB),F;A(G)(F*1),J;K	J,J;Y	a2;B C,(d);A J,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G;l	·_consts+1064(SB),G;A(G),J;B C,(d);A J,8a;N ·gcasmFwdFn11459(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G;B	·_consts+1064(SB),F;A$0,(G)(F*1);a2:B	·_consts+1072(SB),F;A(G)(F*1),J;K	J,J;Y	a3;B C,(d);A J,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G;l	·_consts+1072(SB),G;A(G),J;B C,(d);A J,8a;N ·gcasmFwdFn11459(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G;B	·_consts+1072(SB),F;A$0,(G)(F*1);a3:B	·_consts+1080(SB),F;A(G)(F*1),J;K	J,J;Y	a6;B C,(d);A J,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G;l	·_consts+1080(SB),G;A(G),J;B C,(d);A J,8a;N ·gcasmFwdFn11459(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
c
a5:B	32(G),G;B	·_consts+1080(SB),C;A$0,(G)(C*1);a6:l	·_consts+1088(SB),G;A$0,(G)
c

TEXT ·Fn12023(SB),$80-40
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
E l6+32(FP),L
E l7+36(FP),P
B	32(C),F;A	80(C),X;A	X,48a;D-96(X),Z;A	Z,56a;A	Z,80(C);D-32(X),Z;A	G,(F)(Z*1);D-64(X),Z;A$48,(F)(Z*1);D-28(X),Z;A	M,(F)(Z*1);D-16(X),M;A	M,52a;D-40(X),Z;D-20(X),f;D-36(X),C;D-24(X),O;D-48(X),J;D-72(X),G;A	G,68a;D-84(X),G;A	G,64a;D-76(X),G;A	G,60a;D-64(X),G;V$-84,X;K	H,H;u	H,M;A	M,(F)(Z*1);A	L,(F)(f*1);A	S,(F)(C*1);A	P,(F)(O*1);A$0,(F)(J*1);A	68a,H
A	l1+12(FP),O
A	O,(F)(H*1);A	64a,H
A	l0+8(FP),O
A	O,(F)(H*1);A	60a,H
A	l2+16(FP),O
A	O,(F)(H*1)
B	m+0(FP),C
A	G,J;A	X,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn12021(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a6;I	C,$-1;Y	a0
A	l3+20(FP),G
K	G,G;U	a1;a0:B	32(F),H;B	·_consts+48(SB),M;A(H)(M*1),M;K	M,M;Y	a3
A	l3+20(FP),G
K	G,G;a1:R	a2;B	F,C;A	52a,J;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;B	G,F;a2:A	48a,C;A	C,80(F)
c
a3:
A	l0+8(FP),M
D	12(M),S;A(S)(H*1),S;K	S,S;Y	a4;V$4,S;A(S)(H*1),S;V$20,S;A$9362338,C;U	a5;a4:A$9844351,C;A$9844351,S;a5:V$8,M;A(M)(H*1),M;A	48a,L;D-92(L),P;A	C,(H)(P*1);A	56a,O;A	O,P;A	S,(H)(P*1);D-88(L),S;V$20,M;A	M,(H)(S*1);B	F,C;A$16,J;A$8605961,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;N Hp9(SB);U	a7;a6:
c
a7:U	a7

TEXT ·Fn12381(SB),$96-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	J,S;A	G,(F)(S*1);D	4(G),L;A(L)(F*1),P;D(P)(J*1),X;D	8(X),X;A	X,X;T(X)(F*1),X;V	J,P;I	X,$12;R	a0;A	P,X;A(X)(F*1),P;a0:B	S,80a;A	L,76a;D	8(G),X;A	X,72a;D	32(G),Z;A	Z,68a;A(Z)(F*1),f;D(f)(J*1),H;D	8(H),H;A	H,H;T(H)(F*1),H;A(X)(F*1),O;V	J,f;I	H,$12;R	a1;A	f,H;A(H)(F*1),f;a1:
B	C,m+0(FP)
A	J,l0+8(FP)
D(O)(J*1),F;A	f,O;A	G,H;A	J,M;A	P,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn12382(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G;A	76a,F;A(F)(G*1),F
A	l0+8(FP),H
D(F)(H*1),O;D	9(O),O;A	O,O;T(O)(G*1),O;V	H,F;K	O,O;Y	a2;A	F,F;A(F)(G*1),O;A(O)(G*1),M;D-1(M),S;A	S,(G)(O*1);I	M,$1;R	a2;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn13802(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G
A	l0+8(FP),H
a2:A	72a,F;A(G)(F*1),F;D(F)(H*1),O;D	9(O),O;A	O,O;T(G)(O*1),O;V	H,F;K	O,O;Y	a3;A	F,F;A(G)(F*1),O;A(O)(G*1),M;D-1(M),S;A	S,(G)(O*1);I	M,$1;R	a3;A(G)(F*1),J;B C,(d);A J,8a;N ·gcasmFwdFn13802(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G
A	l0+8(FP),H
a3:A	68a,F;A(G)(F*1),F;D(F)(H*1),O;D	9(O),O;A	O,O;T(G)(O*1),O;V	H,F;K	O,O;Y	a6;A	F,F;A(G)(F*1),H;A(G)(H*1),O;D-1(O),M;A	M,(G)(H*1);I	O,$1;R	a6;A(G)(F*1),J;B C,(d);A J,8a;N ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:W	C,C
A C,r0+16(FP)
c
a5:B	32(G),G;a6:B	80a,F;A(G)(F*1),C;V$56,C
A C,r0+16(FP)
c

TEXT ·Fn12495(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,60a;D-16(O),M;A	M,80(C);A	J,M;B	M,72a;A	G,(F)(M*1);D	8(G),M;A(M)(F*1),M;A(M)(F*1),M;D	40(J),S;A(S)(F*1),H;D	12(G),S;V$4,J;V$-4,O;V(F)(S*1),H;A	M,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn12109(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),G;K	C,C;R	a0;B	72a,J;A(J)(G*1),G;U	a6;a0:A	C,64a
A	l1+12(FP),J
D	4(J),H;A(H)(G*1),H
A	l0+8(FP),O
D(O)(H*1),M;D	8(M),M;A	M,M;B	M,72a;T(G)(M*1),S;V	O,H;A	H,68a;K	S,S;R	a1;A$1,(G)(M*1);U	a2;a1:I	S,$10;R	a2;A	H,H;A(H)(G*1),O;t(G)(O*1);A(H)(G*1),H;U	a5;a2:B	F,C;B C,(d);N ·gcasmFwdFn11437(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:W	C,C
A C,r0+16(FP)
c
a4:B	32(G),F;A	C,J;B$111669149698,H;B	H,(F)(J*1);D	24(C),J;A$0,(F)(J*1);B	72a,J;A(J)(F*1),H;A$778,(F)(J*1);A	68a,J;A	J,J;B(F)(J*1),O;A	C,(F)(J*1);D	16(C),J;A	H,(F)(J*1);D	8(C),J;B	O,(F)(J*1)
A	l1+12(FP),J
A	C,H;A	64a,C;B	F,O;B	G,F;B	O,G;a5:D	8(C),O;A$778,(G)(O*1);A	C,O;A	H,(G)(O*1);D	28(J),G;a6:A	60a,J;A	J,80(F);A	G,C
A C,r0+16(FP)
c

TEXT ·Fn12883(SB),$56-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	J,H;A	G,(F)(H*1);B	·_consts+48(SB),H;A(F)(H*1),H;K	H,H;R	a5
B	C,m+0(FP)
A	J,l0+8(FP)
D	16(G),H;A(H)(F*1),H;D	27(G),O;T(F)(O*1),O;q$1,H;I	O,$18;Y	a3;I	O,$34;R	a2;K	H,H;Y	a1;B	·_consts+1096(SB),H;A(F)(H*1),O;D-1(O),M;A	M,(F)(H*1);D	36(G),H;A(H)(F*1),H;I	O,$1;R	a0;A	H,40a;B	·_consts+1096(SB),G;A$65536,(F)(G*1);B	120(C),G;B	128(C),F;B	712(G),G;B	C,J;B	F,C;j$-24;N	G;j$24
B	m+0(FP),C
B	32(C),F
A	l0+8(FP),J
A	40a,H;a0:l	·_consts+1104(SB),F;T(F),F;I	F,$1;Y	a6;A	H,G;U	a5;a1:D	56(G),C
A C,r0+16(FP)
c
a2:D	12(G),O;A(O)(F*1),O;D(J)(O*1),J;D	8(J),J;A	J,J;AE$2,H;A	H,(F)(J*1);D	28(G),C
A C,r0+16(FP)
c
a3:K	H,H;R	a8;B	·_consts+1096(SB),H;A(F)(H*1),O;D-1(O),M;A	M,(F)(H*1);D	36(G),H;A(H)(F*1),H;I	O,$1;R	a4;A	H,44a;B	·_consts+1096(SB),G;A$65536,(F)(G*1);B	120(C),G;B	128(C),F;B	712(G),G;B	C,J;B	F,C;j$-24;N	G;j$24
B	m+0(FP),C
B	32(C),F
A	l0+8(FP),J
A	44a,H;a4:l	·_consts+1104(SB),F;T(F),F;I	F,$1;Y	a6;A	H,G;a5:A	G,C
A C,r0+16(FP)
c
a6:A	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn12112(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a7;W	C,C
A C,r0+16(FP)
c
a7:
A C,r0+16(FP)
c
a8:D	56(G),C
A C,r0+16(FP)
c

TEXT ·Fn1290(SB),$128-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(C);B C,(d);N ·gcasmFwdFn11452(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	aq;A	C,112a;B	32(G),F
A	l1+12(FP),H
D	4(H),M;A	H,H
A	l0+8(FP),S
V$8,S;A	S,116a;A(S)(F*1),J;A(M)(F*1),M;A	M,80a;A(H)(F*1),F;A	F,100a;B	G,C;W	G,G;W	O,O;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn11225(SB);E 32a,C
B	m+0(FP),C
I	40(C),$0;R	aq;B	32(C),G;A	116a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn11213(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	aq;K	C,C;Y	a0;A	112a,C;U	ar;a0:B	32(G),F;A	112a,C;A$1024,J;U	a2;a1:B	32(G),F;A	92a,C;A	76a,J;a2:A	C,92a;A	J,76a;A	116a,M;A(F)(M*1),J;A$15,O;W	H,H;A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11221(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	aq;K	C,C;Y	ap;B	32(F),H;A	92a,C;A	C,G;U	a4;a3:A	M,C;a4:D	1(C),M;A	C,S;l	H,S;v(S),S;T	R9B,L;I	L,$32;R	a5;A	M,C;U	a4;a5:D-14(S),P;I	P,$-6;AF	a3;I	L,$43;R	a6;A$1,C;U	a7;a6:I	L,$45;R	a8;W	C,C;a7:A	M,L;l	H,L;v(L),S;U	a9;a8:A	C,M;A$1,C;a9:V$-48,S;I	S,$9;AF	aa;t	M;W	J,J;U	b3;aa:W	J,J;ab:A	J,O;AU	J;K	C,C;u	J,O;A	76a,M;I	M,O;AF	ac;I	O,$-1025;AF	as;A	O,88a;D	1024(O),H;A	H,108a;B	F,C;A	G,J;A	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11463(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	aq;B	32(F),H;A	88a,O;A	C,G;A	108a,M;ac:A	G,96a;A	M,72a;A	116a,M;A(H)(M*1),J;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11211(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	aq;B	32(F),M;A	80a,S;I	C,S;R	ae;K	S,S;Y	ad;A	96a,G;A	100a,L;A	G,C;A	L,J;A	S,H;U	b0;ad:W	C,C;U	ay;ae:A	116a,S;A(S)(M*1),J;B	F,C;A	96a,G;A$15,O;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11221(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	aq;K	C,C;Y	at;B	32(F),H;A	96a,G;A	G,C;U	ag;af:A	M,G;ag:D	1(G),M;A	G,S;l	H,S;v(S),S;T	R9B,L;I	L,$32;R	ah;A	M,G;U	ag;ah:D-14(S),P;I	P,$-6;AF	af;I	L,$43;R	ai;A$1,G;U	aj;ai:I	L,$45;R	ak;W	G,G;aj:A	M,L;l	H,L;v(L),S;U	al;ak:A	G,M;A$1,G;al:V$-48,S;I	S,$9;AF	am;t	M;W	J,J;U	ax;am:W	J,J;an:A	J,O;AU	J;K	G,G;u	J,O;A	72a,M;I	M,O;AF	ao;I	O,$-1025;AF	au;A	O,84a;D	1024(O),G;A	G,104a;A	C,J;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11463(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	aq;B	32(F),H;A	84a,O;A	104a,M;ao:A	C,92a;A	M,76a;A	116a,M;A(H)(M*1),J;A	C,G;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11211(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	aq;B	32(C),G;A	116a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn11213(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	aq;K	C,C;Y	a1;U	av;ap:B	F,G;A	92a,C;U	ar;aq:W	C,C
A C,r0+16(FP)
c
ar:A	C,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	aq;W	C,C
A C,r0+16(FP)
c
as:B	F,G;A	92a,C;U	ar;at:B	F,G;A	96a,C;U	ar;au:B	F,G;U	ar;av:A	92a,C;U	ar;aw:t	M;A	L,J;ax:D(J)(J*1),L;D(L)(L*4),L;r	S,L;A	M,S;l	H,S;v(S),S;V$-48,S;I	S,$10;AD	aw;A	L,J;U	an;ay:K	C,C;R	ae;B	F,C;A	96a,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	aq;A$1,C
A C,r0+16(FP)
c
az:AK	S;t	G;t	L;b0:A	G,P;T(P)(M*1),P;A	L,X;T(X)(M*1),X;I	X,P;R	b1;I	S,$1;R	az;A	H,S;W	C,C;U	ay;b1:r	X,P;A	H,S;A	P,C;U	ay;b2:t	M;A	L,J;b3:D(J)(J*1),L;D(L)(L*4),L;r	S,L;A	M,S;l	H,S;v(S),S;V$-48,S;I	S,$10;AD	b2;A	L,J;U	ab

TEXT ·Fn13088(SB),$56-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	4(G),H;D	25(G),O;T(O)(F*1),M;A(H)(F*1),S;K$6,M;Y	a2;I	M,$2;R	a0;D(S)(J*1),M;U	a5;a0:D(S)(J*1),M;D	8(M),M;A	M,M;T(F)(M*1),M;V	J,S;I	M,$10;Y	a1;A	S,M;U	a5;a1:A	S,M;A(F)(M*1),S;V$8,S;A	S,M;U	a5;a2:D(S)(J*1),M;D	8(M),M;A	M,M;T(F)(M*1),M;D(S)(J*1),L;K	M,M;Y	a4;I	M,$10;R	a3;A	L,M;A(F)(M*1),L;V$8,L;A	L,M;U	a5;a3:A	L,M;U	a5;a4:A	H,44a;A	O,40a;A	J,G;A	S,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn12090(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	44a,H;A	40a,O;A$28089048,M;a5:D	8(M),S;T(S)(F*1),S;I	S,$7;R	a6;A	M,M;A(F)(M*1),M;V$24,M;A(F)(M*1),M;K	M,M;A$3,M;A$2,S;u	S,M;U	a7;a6:A$2,M;a7:T(F)(O*1),O;K$6,O;Y	a8;A(F)(H*1),H;D(J)(H*1),O;D	9(O),O;A	O,O;T(F)(O*1),O;V	J,H;K	O,O;Y	a8;A	H,H;A(F)(H*1),O;A(O)(F*1),S;D-1(S),L;A	L,(F)(O*1);I	S,$1;R	a8;A	M,36a;A(F)(H*1),J;B C,(d);A J,8a;N ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;R	a9;B	32(G),F
A	l1+12(FP),G
A	l0+8(FP),J
A	36a,M;a8:D	12(G),H;A(H)(F*1),H;D(H)(J*1),J;D	8(J),J;A	J,J;A	M,(F)(J*1);D	28(G),C
A C,r0+16(FP)
c
a9:W	C,C
A C,r0+16(FP)
c

TEXT ·Fn13091(SB),$56-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	4(G),H;D	25(G),O;T(O)(F*1),M;A(H)(F*1),S;K$6,M;Y	a2;I	M,$2;R	a0;D(S)(J*1),M;U	a5;a0:D(S)(J*1),M;D	8(M),M;A	M,M;T(F)(M*1),M;V	J,S;I	M,$10;Y	a1;A	S,M;U	a5;a1:A	S,M;A(F)(M*1),S;V$8,S;A	S,M;U	a5;a2:D(S)(J*1),M;D	8(M),M;A	M,M;T(F)(M*1),M;D(S)(J*1),L;K	M,M;Y	a4;I	M,$10;R	a3;A	L,M;A(F)(M*1),L;V$8,L;A	L,M;U	a5;a3:A	L,M;U	a5;a4:A	H,44a;A	O,40a;A	J,G;A	S,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn12090(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	44a,H;A	40a,O;A$28089048,M;a5:D	8(M),S;T(S)(F*1),S;I	S,$7;R	a6;A	M,M;A(F)(M*1),M;V$24,M;A(F)(M*1),M;K	M,M;A$2,M;A$3,S;u	S,M;U	a7;a6:A$3,M;a7:T(F)(O*1),O;K$6,O;Y	a8;A(F)(H*1),H;D(J)(H*1),O;D	9(O),O;A	O,O;T(F)(O*1),O;V	J,H;K	O,O;Y	a8;A	H,H;A(F)(H*1),O;A(O)(F*1),S;D-1(S),L;A	L,(F)(O*1);I	S,$1;R	a8;A	M,36a;A(F)(H*1),J;B C,(d);A J,8a;N ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;R	a9;B	32(G),F
A	l1+12(FP),G
A	l0+8(FP),J
A	36a,M;a8:D	12(G),H;A(H)(F*1),H;D(H)(J*1),J;D	8(J),J;A	J,J;A	M,(F)(J*1);D	28(G),C
A C,r0+16(FP)
c
a9:W	C,C
A C,r0+16(FP)
c

TEXT ·Fn1352(SB),$80-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;K	J,J;R	a0;W	H,H;U	a2;a0:A	J,H;A(H)(F*1),H;K	H,H;R	a1;W	H,H;U	a2;a1:A	H,H;A(H)(F*1),H;a2:
B	C,m+0(FP)
K	H,H;Y	a7
A	G,l1+12(FP)
V$72,H;A(H)(F*1),H;K	H,H;R	a5;V$4,J;A(J)(F*1),J;K	J,J;Y	a3;V$24,J;T(F)(J*1),J;I	J,$2;Y	a4;a3:V$8,G;A$1,(F)(G*1);W	C,C
A C,r0+16(FP)
c
a4:B C,(d);N ·gcasmFwdFn11437(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),G;D	16(C),F;A$11,(G)(F*1);D	8(C),F;B$0,(G)(F*1);A	C,F;B$94489280513,J;B	J,(G)(F*1);D	31(C),F;s$0,(G)(F*1)
A	l1+12(FP),F
D	8(F),J;A$262,(G)(J*1);A	F,F;A	C,(G)(F*1);B	·_consts+56(SB),F;B(G)(F*1),F;D	20(C),J;B	F,(G)(J*1);B	·_consts+64(SB),F;A(F)(G*1),F;D	27(C),J;A	F,(G)(J*1);W	C,C
A C,r0+16(FP)
c
a5:A	H,52a;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,60a;D	28(C),J;q$-8,J
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;D	16(C),H;A	60a,O;A	O,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B$94489280513,M;B	M,(F)(H*1);K	O,O;Y	a6;A	C,56a;B	F,64a;D	20(C),J;B	G,C;A	52a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	56a,C;B	64a,F;A	60a,O;a6:
A	l1+12(FP),G
D	8(G),J;A$262,(F)(J*1);A	G,G;A	C,(F)(G*1);D(C)(O*1),G;D	20(G),G;A	G,G;s$0,(F)(G*1);W	C,C
A C,r0+16(FP)
c
a7:A$11,J;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	C,C
A C,r0+16(FP)
c
a9:A$-1,C
A C,r0+16(FP)
c

TEXT ·Fn13618(SB),$56-12
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;A	J,H;A(H)(F*1),J;A	J,H;T(H)(F*1),H;I	H,$2;Y	a8;A	J,36a;D	8(J),H;A(H)(F*1),H;D	4(H),O;T(O)(F*1),O;AI$6,O;AD	a0;A	H,O;A(O)(F*1),M;D-1(M),S;A	S,(F)(O*1);I	M,$1;R	a0;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),F;A	36a,J;a0:D	12(J),H;A(F)(H*1),H;K	H,H;R	a4;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13620(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),G;A	36a,J;D	32(J),F;A(F)(G*1),H;K	H,H;R	a1;B	G,F;U	a4;a1:D	4(H),O;T(O)(G*1),M;AI$6,M;AD	a3;A	H,M;A(M)(G*1),S;D-1(S),L;A	L,(G)(M*1);I	S,$1;R	a3;A	F,44a;A	H,32a;A	O,40a;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn13313(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),G;A	40a,F;T(F)(G*1),G;AI$7,G;AJ	a2;A	32a,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),G;A	44a,F;A	36a,J;U	a3;a2:A	32a,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),G;A	44a,F;A	36a,J;a3:A$0,(G)(F*1);B	G,F;a4:D	40(J),G;A(G)(F*1),H;K	H,H;Y	a6;D	4(H),O;T(F)(O*1),O;AI$6,O;AD	a5;A	H,O;A(F)(O*1),M;D-1(M),S;A	S,(F)(O*1);I	M,$1;R	a5;A	G,44a;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),F;A	44a,G;A	36a,J;a5:A$0,(F)(G*1);a6:D	7(J),G;T(G)(F*1),G;AI$1,G;AD	a7;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);a7:
c
a8:B C,(d);A J,8a;N ·gcasmFwdFn13619(SB)
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:
c
aa:
c

TEXT ·Fn14013(SB),$64-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;I	J,$4;R	a1;B	·_consts+1112(SB),H;T(F)(H*1),H;K	H,H;R	a0;B	F,48a;A$28118064,J;A$255,G;A$256,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB);B	·_consts+1128(SB),F;B	48a,H;B$1024,(H)(F*1);B	·_consts+1120(SB),F;B$1024,(H)(F*1);B	·_consts+1136(SB),F;B$8388608,(H)(F*1);B	·_consts+1144(SB),F;B$8388608,(H)(F*1);B	·_consts+1112(SB),F;s$1,(H)(F*1);A$1024,C
A C,r0+16(FP)
c
a0:B	·_consts+1120(SB),G;A(F)(G*1),C
A C,r0+16(FP)
c
a1:I	J,$250;AF	a7;B	·_consts+1152(SB),G;D(G)(J*2),G;A	G,G;l	F,G;AO(G),G;K	G,G;Y	a7;I	G,$-2;AG	a8;T	CL,F;D-1(F),J;I	J,$3;AG	a4;I	F,$1;R	a2;A$200809,G;U	a8;a2:I	F,$2;R	a3;A$131072,G;U	a8;a3:I	F,$4;R	a8;A$65536,G;U	a8;a4:D-6(F),J;I	J,$1;AF	a5;A$1,G;U	a8;a5:I	F,$10;R	a6;W	G,G;U	a8;a6:I	F,$11;R	a8;A$2147483647,G;U	a8;a7:B	·_consts+848(SB),J;A$28,(F)(J*1);A$-1,G;a8:A	G,C
A C,r0+16(FP)
c

TEXT ·Fn14045(SB),$104-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,84a;D-16(H),M;A	M,80(C);A	J,M;A(M)(F*1),J;K	J,J;Y	a2;B	M,88a;A	J,80a;A$9843598,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37992(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	80a,O;D(C)(O*1),M;A	M,M;T(M)(H*1),S;K	S,S;Y	a0;s$0,(H)(M*1);D(C)(O*1),M;D	1(M),M;U	a1;a0:W	M,M;a1:B	88a,S;A	M,(H)(S*1);B	F,C
A	l1+12(FP),G
A	O,J;B	H,F;A	84a,H;a2:D-4(H),M;A	J,(F)(M*1);K	J,J;R	a3;W	G,G;U	b3;a3:A	J,M;T(F)(M*1),M;K	M,M;R	a4;W	G,G;U	b3;a4:D-4(H),M;A	M,M;B	M,88a;A(F)(M*1),J;A	J,76a;K	J,J;Y	a7;A$9844189,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37992(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	76a,J;D(C)(J*1),O;A	O,O;T(O)(H*1),M;K	M,M;Y	a5;s$0,(H)(O*1);D(C)(J*1),M;D	1(M),M;K	J,J;U	a6;a5:K	J,J;A$0,M;a6:B	88a,S;A	M,(H)(S*1);B	F,C
A	l1+12(FP),G
B	S,M;B	H,F;A	84a,H;a7:R	a8;W	G,G;U	b3;a8:A(F)(M*1),S;A	S,72a;K	S,S;Y	ab;A	S,J;A$9844189,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37992(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	72a,O;D(C)(O*1),M;A	M,M;T(M)(H*1),S;K	S,S;Y	a9;s$0,(H)(M*1);D(C)(O*1),M;D	1(M),M;K	O,O;U	aa;a9:K	O,O;A$0,M;aa:B	88a,S;A	M,(H)(S*1);B	F,C
A	l1+12(FP),G
A	76a,J;B	S,M;A	O,S;B	H,F;A	84a,H;ab:R	ac;W	G,G;U	b3;ac:A(F)(M*1),L;A	L,68a;K	L,L;Y	af;A	L,J;A$9844189,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37992(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	68a,O;D(C)(O*1),M;A	M,M;T(M)(H*1),S;K	S,S;Y	ad;s$0,(H)(M*1);D(C)(O*1),M;D	1(M),M;K	O,O;U	ae;ad:K	O,O;A$0,M;ae:B	88a,S;A	M,(H)(S*1);B	F,C
A	l1+12(FP),G
A	76a,J;B	S,M;A	72a,S;A	O,L;B	H,F;A	84a,H;af:R	ag;W	G,G;U	b3;ag:A(F)(M*1),P;A	P,64a;K	P,P;Y	aj;A	P,J;A$9844189,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37992(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	64a,O;D(C)(O*1),M;A	M,M;T(M)(H*1),S;K	S,S;Y	ah;s$0,(H)(M*1);D(C)(O*1),M;D	1(M),M;K	O,O;U	ai;ah:K	O,O;A$0,M;ai:B	88a,S;A	M,(H)(S*1);B	F,C
A	l1+12(FP),G
A	76a,J;B	S,M;A	72a,S;A	68a,L;A	O,P;B	H,F;A	84a,H;aj:R	ak;W	G,G;U	b3;ak:A(F)(M*1),X;K	X,X;Y	an;A	X,56a;A	X,J;A$9844189,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37992(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	56a,O;D(C)(O*1),M;A	M,M;T(M)(H*1),S;K	S,S;Y	al;s$0,(H)(M*1);D(C)(O*1),M;D	1(M),M;K	O,O;U	am;al:K	O,O;A$0,M;am:B	88a,S;A	M,(H)(S*1);B	F,C
A	l1+12(FP),G
A	76a,J;B	S,M;A	72a,S;A	68a,L;A	64a,P;B	H,F;A	84a,H;an:R	ao;W	G,G;U	b3;ao:A(F)(M*1),F;A	F,60a;K	F,F;Y	ar;A	F,J;A$9844189,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37992(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	60a,O;D(C)(O*1),M;A	M,M;T(M)(H*1),S;K	S,S;Y	ap;s$0,(H)(M*1);D(C)(O*1),M;D	1(M),M;K	O,O;U	aq;ap:K	O,O;A$0,M;aq:B	88a,S;A	M,(H)(S*1);B	F,C
A	l1+12(FP),G
A	O,F;A	76a,J;A	84a,H;A	72a,S;A	68a,L;A	64a,P;ar:R	as;W	G,G;U	b3;as:W	G,G;A$10,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37980(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	at;B	32(F),H
A	l1+12(FP),M
A	M,M;A	C,(H)(M*1);B	F,C;A	72a,J;W	G,G;A$10,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37980(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	at;B	32(F),G
A	l1+12(FP),J
D	4(J),H;A	C,(G)(H*1);A	68a,L;U	av;at:W	C,C
A C,r0+16(FP)
c
au:A	H,L;av:D	1(L),H;A	L,O;l	G,O;v(O),O;T	DIB,M;I	M,$32;R	aw;A	H,L;U	av;aw:D-14(O),S;I	S,$-6;AF	au;I	M,$43;R	ax;A$1,C;U	ay;ax:I	M,$45;R	az;W	C,C;ay:A	H,M;l	G,M;v(M),O;U	b0;az:A$1,C;A	L,H;b0:V$-48,O;I	O,$9;AF	b1;t	H;W	M,M;U	b5;b1:W	H,H;b2:D	16(J),O;A	60a,M;A	M,(G)(O*1);D	12(J),O;A	64a,M;A	M,(G)(O*1);V$8,J;A	H,O;AU	H;K	C,C;u	H,O;A	O,(G)(J*1);B	F,C;A	84a,H;A$1,G;b3:A	H,80(C);A	G,C
A C,r0+16(FP)
c
b4:t	H;b5:V	M,M;D(M)(M*4),M;r	O,M;A	H,O;l	G,O;v(O),O;V$-48,O;I	O,$10;AD	b4;A	M,H;U	b2

TEXT ·Fn14083(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;A	80(C),F;D-32(F),H;A	H,80(C);B	·_consts+1160(SB),O;A(O)(G*1),O;K	O,O;Y	a0
A	J,l0+8(FP)
A	F,64a;A	H,72a;A	O,M;A(M)(G*1),M;I	M,J;R	ac;A$28119984,M;U	a2;a0:B	·_consts+848(SB),J;A$12,(G)(J*1);A$-1,G;a1:A	F,80(C);A	G,C
A C,r0+16(FP)
c
a2:
B	C,m+0(FP)
D	8(O),F;A(F)(G*1),F;A	M,H;A	F,(G)(H*1);D	4(O),F;A(F)(G*1),G;A	G,60a;A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
A	l0+8(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn37923(SB);E 16a,C
B	m+0(FP),J
I	40(J),$0;R	a8;B	32(J),F;a3:A	64a,H;D-4(H),S;A	S,76a;A$0,(F)(S*1);D-16(H),L;B$0,(F)(L*1);D-24(H),L;B$0,(F)(L*1);A	72a,M;A	M,L;B$0,(F)(L*1);U	a5;a4:A	64a,H;A	72a,M;a5:B	120(J),F;B	128(J),C;B	368(F),F;V$-4,H;A	60a,G;W	O,O;j$-24;N	F;j$24;I	C,$-27;R	a6;A	C,68a
B	m+0(FP),C
B C,(d);N ·gcasmFwdFn14117(SB);E 8a,C
B	m+0(FP),J
I	40(J),$0;R	a8;K	C,C;R	a4;B	32(J),F;A	68a,C;U	a7;a6:
B	m+0(FP),J
B	32(J),F;K	C,C;AC	aa;a7:B	·_consts+848(SB),S;A	C,L;AU	C;A	C,(F)(S*1);I	L,$-27;Y	a3;U	a9;a8:W	C,C
A C,r0+16(FP)
c
a9:B	J,C;A	64a,F;A$-1,G;U	a1;aa:A	76a,H;A(H)(F*1),G;B	J,C;A	64a,F;U	a1;ab:A	M,O;ac:D	8(O),M;A(M)(G*1),M;K	M,M;Y	a0;A	M,S;A(S)(G*1),S;I	S,J;R	ab;D	8(O),S;A	M,O;A	S,M;U	a2

TEXT ·Fn14222(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,O;r	H,F;I	F,$65536;AC	a0;N Hp9(SB);U	ad;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,76a;B	32(C),F;D-80(O),H;A	H,80(C);D-68(O),H;A	H,72a;A$0,(F)(H*1);D-64(O),G;A	G,68a;A$3,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn14217(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a5;K	C,C;R	a1;B	F,C;U	a9;a1:B	32(F),H;l	·_consts+1168(SB),H;A(H),H;A	H,64a;B	F,C;A	68a,J;A$28152320,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C;K	C,C;R	a2
B	m+0(FP),C
B	32(C),L;A	64a,G;U	a4;a2:
B	m+0(FP),C
A	64a,J;B C,(d);A J,8a;N ·gcasmFwdFn32794(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),F;l	·_consts+1176(SB),F;s$0,(F);A	76a,G;V$-68,G;A	68a,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn33809(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),H;B	·_consts+1168(SB),O;A	C,(H)(O*1);A	72a,O;A(O)(H*1),M;K	M,M;AT	a3;B	·_consts+1168(SB),O;A$0,(H)(O*1);B	F,C;U	a9;a3:A	C,60a;B	F,C;A$28152320,J;A	68a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37985(SB);E 16a,C
B	m+0(FP),C
B	32(C),L;A	60a,G;a4:A	76a,S;D-68(S),P;A	P,X;A(L)(X*1),X;K	X,X;AG	a7;A	G,X;A(L)(X*1),X;V$148,X;l	X,L;E(L),L;B	64(C),X;k	X,L;y	ac;B	56(C),X;z$4,L;B(X)(L*1),Z;B	8(X)(L*1),F;B	Ty5(SB),J;k	Z,J;R	ab;B(F),L;A	G,J
A	l0+8(FP),G
A$-1,O
A	l1+12(FP),H
A	O,M;A	P,S;j$-24;N	L;j$24
B	m+0(FP),L
I	40(L),$0;Y	a6;a5:W	C,C
A C,r0+16(FP)
c
a6:B	32(L),F;A	76a,S;B	F,L;A	C,G
B	m+0(FP),C
U	a8;a7:W	G,G;a8:A	72a,F;A(L)(F*1),F;K	F,F;AG	a9;K	G,G;R	aa;a9:
A	l0+8(FP),J
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C;A	76a,S;A	C,G
B	m+0(FP),C
aa:A	S,80(C);A	G,C
A C,r0+16(FP)
c
ab:B	Z,C;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:U	ad

TEXT ·Fn14250(SB),$64-8
Q
B m+0(FP),C
B	32(C),G;B	·_consts+1184(SB),F;B	·_consts+1192(SB),H;A(H)(G*1),H;A(G)(F*1),J;K	H,H;AT	a0;A	J,44a;A	H,F;AA$4,H;D(J)(H*1),H;D-16(H),H;t	F;U	a7;a0:B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),G;B	·_consts+1184(SB),F;B$0,(G)(F*1);B	·_consts+1200(SB),F;A(G)(F*1),F;K	F,F;AG	a2;a1:
c
a2:D-1(F),H;B	·_consts+1200(SB),O;A	H,(G)(O*1);B	·_consts+1208(SB),H;D(F)(F*2),F;AA$2,F;V(G)(H*1),F;D-8(F),H;V$-4,F;A(G)(F*1),F;A(G)(H*1),J;K	F,F;AT	a3;A	J,36a;A	F,H;AA$4,F;D(J)(F*1),F;D-16(F),F;t	H;U	a5;a3:B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),G;B	·_consts+1200(SB),F;A(G)(F*1),F;K	F,F;AG	a2;U	a1;a4:
B	m+0(FP),C
B	32(C),O;A	48a,F;V$-16,F;A	G,H;B	O,G;a5:A	H,32a;A	F,48a;A	F,F;A(G)(F*1),J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);A	32a,G;AK	G;I	G,$1;AF	a4
B	m+0(FP),C
A	36a,J;U	a3;a6:
B	m+0(FP),C
B	32(C),O;A	52a,H;V$-16,H;A	G,F;B	O,G;a7:A	F,40a;A	H,52a;A	H,F;A(G)(F*1),J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);A	40a,G;AK	G;I	G,$1;AF	a6
B	m+0(FP),C
A	44a,J;U	a0

TEXT ·Fn14272(SB),$88-8
Q
B m+0(FP),C
B	32(C),F;B	·_consts+1216(SB),M;A(F)(M*1),M;K	M,M;R	a1;B	·_consts+1224(SB),M;B	·_consts+1232(SB),S;A(S)(F*1),O;A(M)(F*1),J;K	O,O;Y	a0;A	J,76a;B	·_consts+1240(SB),M;A(M)(F*1),F;A$1,G;A	J,H;A	F,J;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37951(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G;l	·_consts+1232(SB),G;A$0,(G);A	76a,J;a0:B C,(d);A J,8a;N ·gcasmFwdFn37926(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F;l	·_consts+1296(SB),F;A(F),G;A	G,72a;A$7,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37942(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a2;A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn37926(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a2
c
a1:B	·_consts+1248(SB),G;A$2,(F)(G*1);B	·_consts+1256(SB),G;A(F)(G*1),G;B	·_consts+1264(SB),H;A	G,(F)(H*1);B	·_consts+1272(SB),G;A(G)(F*1),G;B	·_consts+1280(SB),H;D(H)(G*4),G;A	G,G;A(G)(F*1),J;A	J,68a;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,64a
B	m+0(FP),C
B C,(d);N ·gcasmFwdFn14256(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F;l	·_consts+1256(SB),F;A(F),F;A	F,60a;A	68a,J;A	64a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn14257(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:B	32(F),C;B	·_consts+1184(SB),G;B	·_consts+1192(SB),F;A(F)(C*1),F;AA$4,F;V(C)(G*1),F;D-8(F),G;A	G,G;A	60a,J;A	J,(C)(G*1);B	·_consts+1256(SB),G;A(C)(G*1),G;V$-4,F;A	F,F;A	G,(C)(F*1);B	·_consts+1264(SB),G;A(C)(G*1),G;B	·_consts+1288(SB),F;A	G,(C)(F*1)
c

TEXT ·Fn14291(SB),$144-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	G,H;T(H)(F*1),H;K	H,H;Y	a0
B	C,m+0(FP)
A	J,l0+8(FP)
W	H,H;W	M,M;U	a3;a0:W	C,C;a1:D	4(J),G;A	O,(F)(G*1);A	J,G;A	C,(F)(G*1)
c
a2:
A	l0+8(FP),J
B	H,F;A	M,G;A	S,H;A	C,M
B	m+0(FP),C
a3:A	O,60a;A	H,88a;A	M,56a;A	G,96a;A	80(C),S;A	S,108a;D-32(S),L;A	L,80(C);B	·_consts+1304(SB),P;T(F)(P*1),P;K	P,P;Y	a4;B	·_consts+1328(SB),X;T(X)(F*1),X;K	X,X;Y	a4;D-8(S),X;B$0,(F)(X*1);D-16(S),X;B$0,(F)(X*1);D-24(S),X;B$0,(F)(X*1);A	L,L;B$0,(F)(L*1);A$8390834,L;U	as;a4:v	R11B,F;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37989(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;a5:A	C,76a;A	108a,G;A	G,80(F);A	96a,G;r	G,C;A	C,92a;A$-104,J;U	a7;a6:D	8(O),J;B	F,H;B	G,F;a7:A	J,72a;B	·_consts+1312(SB),G;V	J,G;A(H)(G*1),J;A	J,52a;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	92a,H;I	C,H;R	ad;K	H,H;R	a8;W	C,C;U	ac;a8:A	52a,O;A	O,M;T(M)(F*1),M;K	M,M;Y	a9;t	O;D-1(H),S;A	96a,L;A	L,C;U	am;a9:A	96a,C;aa:W	F,F;ab:A	C,68a;B	G,C;A	F,J;B C,(d);A J,8a;N ·gcasmFwdFn37838(SB);E 16a,C;A	C,100a;A	68a,G;A	G,G
B	m+0(FP),C
l	32(C),G;T(G),J;B C,(d);A J,8a;N ·gcasmFwdFn37838(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	100a,H;r	C,H;A	H,C;A	92a,H;ac:K	C,C;Y	ah;ad:A	72a,O;I	O,$-8;R	a6;A	88a,F;D(H)(F*1),F;D	2(F),F;B	G,C;A	56a,J;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11469(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	aj;B	32(F),H;A	88a,M;K	M,M;Y	ae;D(M)(C*1),S;A	S,S;s$124,(H)(S*1);t	M;U	af;ae:W	M,M;af:A	92a,O;K	O,O;Y	ag;A	C,64a;B	H,128a;A	M,112a;D(M)(C*1),J;B	F,C;A	96a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	64a,C
B	m+0(FP),F
B	128a,H;A	92a,O;A	112a,M;ag:D(M)(O*1),S;D(S)(C*1),L;A	L,L;s$0,(H)(L*1);A	60a,O;U	ai;ah:B	·_consts+1320(SB),S;A	72a,L;V	L,S;A(F)(S*1),O;A	60a,S;AE	S,O;B	F,H;A	56a,C;A	88a,S;B	G,F;ai:A	76a,M;A	M,L;T(L)(H*1),L;I	L,$124;AR	R10B;T	R10B,L;V	L,M;A	M,L;T(L)(H*1),L;K	L,L;R	a2;U	ak;aj:
c
ak:A	O,G;AE$8388608,G;K	C,C;u	G,O
A	l0+8(FP),J
B	H,F;U	a1;al:t	O;AK	S;am:A	L,P;T(F)(P*1),P;K	P,P;Y	aq;K	S,S;Y	ap;I	M,P;Y	an;A	L,84a;A	P,124a;A	O,120a;A	M,80a;A	S,116a;B	G,C;A	M,J;B C,(d);A J,8a;N ·gcasmFwdFn37838(SB);E 16a,C;A	C,104a
B	m+0(FP),C
A	124a,J;B C,(d);A J,8a;N ·gcasmFwdFn37838(SB);E 16a,C;A	104a,G;I	C,G;R	ao
B	m+0(FP),C
B	32(C),F;A	96a,C
B	m+0(FP),G
A	92a,H;A	120a,O;A	116a,S;A	84a,L;an:A	O,M;T(F)(M*1),M;t	L;K	M,M;R	al;A	L,C;U	aa;ao:
B	m+0(FP),G
A	80a,F;A	84a,C;U	ab;ap:A	M,F;A	L,C;U	ab;aq:A	M,F;A	L,C;U	ab;ar:t	L;A	f,G;A	O,P;A	60a,O;as:A	P,X;w$3,P;q$28,P;D(P)(S*1),P;D-32(P),P;A	P,P;AN(F)(P*1),Z;E(Z),Z;E	X,X;A	G,f;B	X,G;A$1,O;AA	G,O;E	O,O;ORQ	O,Z;A	Z,(F)(P*1);A	L,O;T(O)(F*1),O;K	O,O;R	ar;A	f,G;T(G)(F*1),G;K	G,G;Y	at;A	f,O;U	av;at:A	f,C;B	F,H
B	m+0(FP),F
U	a5;au:A	G,f;A	L,G;av:A	G,L;w$3,G;q$28,G;D(G)(S*1),G;D-32(G),G;A	G,G;A(F)(G*1),G;E	L,L;AI	L,G;AD	aw;D	1(f),G;A	G,L;T(L)(F*1),L;K	L,L;R	au;A	G,C;B	F,H
B	m+0(FP),F
U	a5;aw:A	f,C;B	F,H
B	m+0(FP),F
U	a5

TEXT ·Fn14426(SB),$72-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
A	80(C),H;A	96(C),M;A	H,S;r	M,H;I	H,$65536;AC	a0;N Hp9(SB);U	aj;a0:
B	C,m+0(FP)
A	S,60a;D-32(S),H;B	32(C),M;A	H,80(C);K	G,G;R	a3;A	H,56a;B	·_consts+1336(SB),L;A(L)(M*1),M;K	M,M;Y	a1;B	64(C),L;E	M,M;k	L,M;y	ai;B	56(C),L;z$4,M;B(M)(L*1),P;B	8(M)(L*1),F;B	Ty3(SB),J;k	P,J;R	ah;B(F),G;A	O,J;j$-32;N	G;j$32
B	m+0(FP),G
I	40(G),$0;R	aa;B	32(G),H;U	a2;a1:A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C
B	m+0(FP),G
B	32(G),H;a2:K	C,C;R	a8;B	·_consts+1344(SB),M;A(H)(M*1),M;K	M,M;R	a7;A	56a,O;A	O,F;A$9599258,(H)(F*1);B	·_consts+1296(SB),F;A(H)(F*1),J;B	G,C;A$9740230,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37939(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	aa;A$2,J;B C,(d);A J,8a;N ·gcasmFwdFn37793(SB)
B	m+0(FP),G
I	40(G),$0;R	aa;N Hp9(SB);U	ag;a3:B	·_consts+1352(SB),H;A(H)(M*1),H;K	H,H;Y	a4;B	64(C),M;E	H,H;k	M,H;y	af;B	56(C),M;z$4,H;B(H)(M*1),L;B	8(H)(M*1),F;B	Ty6(SB),J;k	L,J;R	ae;B(F),H;A	G,J;A	O,G;j$-32;N	H;j$32
B	m+0(FP),H
I	40(H),$0;R	aa;B	32(H),M;U	a5;a4:A	G,J;A	O,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),M;B	F,H;a5:K	C,C;Y	a6;B	H,G;U	a8;a6:B	·_consts+1344(SB),S;A(M)(S*1),S;K	S,S;Y	a9;B	H,G;A	S,M;a7:B	64(G),H;E	M,O;k	H,O;y	ad;B	56(G),H;z$4,O;B(O)(H*1),C;B	8(O)(H*1),F;B	Ty0(SB),J;k	C,J;R	ac;B(F),H;B	G,C;A$9599258,J;j$-32;N	H;j$32
B	m+0(FP),G
I	40(G),$0;R	aa;W	C,C;a8:A	60a,F;A	F,80(G)
A C,r0+24(FP)
c
a9:A	60a,O;D-16(O),F;A$9599258,(M)(F*1);B	·_consts+1296(SB),F;A(M)(F*1),J;V$-16,O;B	H,C;A$9740230,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37939(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	aa;A$2,J;B C,(d);A J,8a;N ·gcasmFwdFn37793(SB)
B	m+0(FP),G
I	40(G),$0;R	aa;N Hp9(SB);U	ab;aa:W	C,C
A C,r0+24(FP)
c
ab:U	ab;ac:B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);ae:B	L,C;B	Ty1(SB),G;N	Tsig(SB);af:N	Tbnd(SB);ag:AP	C,C;U	ag;ah:B	P,C;B	Ty1(SB),G;N	Tsig(SB);ai:N	Tbnd(SB);aj:U	aj

TEXT ·Fn14592(SB),$72-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),M;B	·_consts+1360(SB),S;V	J,S;A(M)(S*1),S;K	S,S;Y	a4;D	12(G),S;A(M)(S*1),S;K	S,S;R	a3;A	O,S;A(M)(S*1),S;A	H,L;A(M)(L*1),L;I	L,S;Y	a2;K	S,S;Y	a1;K	L,L;Y	a0;A	S,P;T(P)(M*1),P;A	L,X;T(X)(M*1),X;I	X,P;R	ai;t	S;t	L;U	al;a0:W	S,S;U	a5;a1:W	S,S;U	a5;a2:A$1,S;U	a5;a3:A	O,S;A(M)(S*1),S;A	H,L;A(M)(L*1),L;I	L,S;AR	R9B;T	R9B,S;U	a5;a4:A$1,S;a5:
B	C,m+0(FP)
D	12(G),L;A(M)(L*1),P;K	P,P;R	a6
A	J,l0+8(FP)
A	G,l1+12(FP)
A	S,48a;A	O,P;B	P,56a;A(M)(P*1),X;K	X,X;Y	a8;D	28(G),Z;A(M)(Z*1),Z;I	Z,X;Y	a8;B	·_consts+1368(SB),Z;V	J,Z;A(M)(Z*1),Z;A	Z,f;A(M)(f*1),f;V$8,f;l	f,M;E(M),M;B	64(C),f;k	f,M;y	ah;B	56(C),f;z$4,M;B(M)(f*1),F;B	8(M)(f*1),M;B	Ty7(SB),f;k	F,f;R	ag
A	O,l2+16(FP)
A	H,l3+20(FP)
A	L,52a;B(M),H;A	Z,J;A	X,G;B	M,F;j$-24;N	H;j$24
B	m+0(FP),C
I	40(C),$0;R	ac;B	32(C),H;A	52a,O;A(H)(O*1),O;K	O,O;Y	a7
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	48a,S;B	H,M
A	l3+20(FP),H
a6:A	H,H;A(M)(H*1),H;A	O,O;A	H,(M)(O*1);U	ab;a7:
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,S;B	56a,P;B	H,M
A	l3+20(FP),H
a8:A	H,H;A(M)(H*1),H;K	H,H;Y	a9;D	28(G),O;A(M)(O*1),O;I	O,H;R	aa;a9:A	H,(M)(P*1);U	ab;aa:B	·_consts+1368(SB),F;V	J,F;A(M)(F*1),J;A	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn14437(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),M;B	56a,H;A	C,(M)(H*1);B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	48a,S;ab:K	S,S;R	ad;B	·_consts+1360(SB),H;V	J,H;A(M)(H*1),H;K	H,H;Y	ad;B	64(C),O;E	H,H;k	O,H;y	af;B	56(C),O;z$4,H;B(O)(H*1),M;B	8(O)(H*1),F;B	Ty7(SB),H;k	M,H;R	ae;B(F),H;j$-24;N	H;j$24
B	m+0(FP),H
I	40(H),$0;Y	ad;ac:
c
ad:
c
ae:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);af:N	Tbnd(SB);ag:B	F,C;B	f,J;B	Ty1(SB),G;N	Tsig(SB);ah:N	Tbnd(SB);ai:v	R12B,S;v	R11B,L;I	L,S;A$-1,S;A$1,L;Av	L,S;aj:K	S,S;AR	R10B;T	R10B,S;U	a5;ak:t	S;t	L;A	X,P;al:K	P,P;Y	am;A	L,P;T(P)(M*1),P;A	S,X;T(X)(M*1),X;I	X,P;Y	ak;A	X,F;A	P,X;A	F,P;U	ai;am:W	S,S;U	aj

TEXT ·Fn14644(SB),$136-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	O,O;Y	a1;B	32(C),F;A	O,H;A(H)(F*1),M;K	M,M;Y	a0
B	C,m+0(FP)
A	G,l1+12(FP)
B	H,120a;D	20(J),S;A(S)(F*1),S;A	S,68a;V$4,O;A	O,64a;W	J,J;U	a5;a0:A$-1,C;W	G,G;U	a2;a1:A$-1,C;W	G,G;a2:I	C,$-1;AR	DL;T	DL,F;q	G,F;a3:A	F,C
A C,r0+24(FP)
c
a4:V$4,H;A	60a,J;t	J;B	G,C;A	68a,S;A	O,M;A	H,O;a5:A	M,76a;A	J,60a;A	O,116a;A	S,G;l	F,G;v(G),J;A	J,112a;B C,(d);A J,8a;N ·gcasmFwdFn14713(SB);E 16a,C;A	C,100a;A	76a,G;A	G,G
B	m+0(FP),C
l	32(C),G;v(G),J;B C,(d);A J,8a;N ·gcasmFwdFn14713(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	100a,H;I	C,H;R	a6;A	112a,C;A	76a,J;A	68a,H;U	aq;a6:A	68a,C;A	76a,J;a7:A	C,H;l	F,H;v(H),H;A	J,O;l	F,O;v(O),O;I	O,H;A$-1,H;A$1,O;AV	O,H;a8:K	H,H;Y	a9;A	116a,H;A	H,O;A(F)(O*1),O;K	O,O;R	a4;A$-1,C;U	aa;a9:A	60a,C;aa:B	120a,H;A(F)(H*1),H;K	H,H;Y	ab;A	C,84a
A	l1+12(FP),M
V$20,M;A(F)(M*1),M;A	M,56a;A	64a,J;W	O,O;U	ag;ab:A$-1,G;W	F,F;ac:I	G,$-1;Y	ad;A	F,G;U	a2;ad:K	C,C;AZ	ae;A$-1,F;U	a3;ae:A	F,G;U	a2;af:A	80a,S;t	S;D	4(H),J;A	56a,M;A	O,H;A	S,O;ag:A	H,72a;A	O,80a;A	J,52a;A	M,H;l	H,F;v(F),J;A	J,116a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn14713(SB);E 16a,C;A	C,92a;A	72a,G;A	G,G
B	m+0(FP),C
l	32(C),G;v(G),J;B C,(d);A J,8a;N ·gcasmFwdFn14713(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	92a,H;I	C,H;R	ah;A	116a,C;A	72a,J;A	56a,H;U	an;ah:A	56a,C;A	72a,J;ai:A	C,H;l	F,H;v(H),H;A	J,O;l	F,O;v(O),O;I	O,H;A$-1,H;A$1,C;AV	C,H;aj:K	H,H;Y	ak;A	52a,H;A	H,O;A(F)(O*1),O;K	O,O;R	af;A	84a,C;U	ab;ak:A	80a,G;A	84a,F;A	G,J;AE	F,G;K	G,G;AC	al;K	J,J;Aq	SIB;T	SIB,H;A	F,C;A	J,G;A	H,F;U	ac;al:I	J,F;A$-1,G;As	G,C
A C,r0+24(FP)
c
am:A	116a,C;A	104a,J;A	108a,H;an:T	AL,O;K	O,O;Y	ao;A	J,104a;t	H;A	H,108a;A	H,H;l	H,F;v(F),J;A	J,116a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn14713(SB);E 16a,C;A	C,88a;A	104a,G;t	G;A	G,104a;A	G,G
B	m+0(FP),C
l	32(C),G;v(G),J;B C,(d);A J,8a;N ·gcasmFwdFn14713(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	88a,H;I	C,H;Y	am;A	108a,C;A	104a,J;U	ai;ao:A$1,C;W	H,H;U	aj;ap:A	112a,C;A	44a,J;A	48a,H;aq:T	AL,O;K	O,O;Y	ar;A	J,44a;t	H;A	H,48a;A	H,H;l	H,F;v(F),J;A	J,112a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn14713(SB);E 16a,C;A	C,96a;A	44a,G;t	G;A	G,44a;A	G,G
B	m+0(FP),C
l	32(C),G;v(G),J;B C,(d);A J,8a;N ·gcasmFwdFn14713(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	96a,H;I	C,H;Y	ap;A	48a,C;A	44a,J;U	a7;ar:W	H,H;U	a8

TEXT ·Fn14684(SB),$72-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,O;r	H,F;B	32(C),H;I	F,$65536;AZ	a0;D-32(O),F;A	F,80(C);K	G,G;Y	a2
B	C,m+0(FP)
A	J,l0+8(FP)
U	a4;a0:N Hp9(SB);a1:AP	C,C;U	a1;a2:V$32,80(C)
c
a3:A	F,G;a4:A	G,52a;D	12(G),F;A	F,60a;A(H)(F*1),O;K	O,O;Y	a5;A	O,G;B C,(d);A J,8a;A G,12a;N ·Fn14684(SB)
B	m+0(FP),C
I	40(C),$0;R	ad;B	32(C),H;A	52a,G;A	60a,F
A	l0+8(FP),J
a5:D	28(G),O;A(O)(H*1),M;K	M,M;Y	ac;V$20,M;A(M)(H*1),M;I	M,$10136;R	ac;A(H)(F*1),M;K	M,M;Y	ac;D	8(M),S;A(H)(S*1),S;K	S,S;R	ac;D	60(M),S;A(H)(S*1),S;K	S,S;Y	ac;A	O,56a;D	12(M),O;B(H)(O*1),S;B	S,(H)(F*1);A$0,(H)(O*1);A	M,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn14716(SB)
B	m+0(FP),C
I	40(C),$0;R	ad;B	32(C),H;A	60a,O;A(O)(H*1),O;K	O,O;Y	a6;A	52a,M;U	ag;a6:A$27832384,G;U	a8;a7:V$256,G;a8:D-96(G),O;A	O,M;A(M)(H*1),M;I	M,$15;Y	a9;D-64(G),O;A	O,M;A(M)(H*1),M;I	M,$15;Y	ab;D-32(G),O;A	O,M;A(M)(H*1),M;I	M,$15;Y	ab;A	G,O;A(O)(H*1),O;I	O,$15;Y	aa;D	32(G),O;A	O,M;A(M)(H*1),M;I	M,$15;Y	ab;D	64(G),O;A	O,M;A(M)(H*1),M;I	M,$15;Y	ab;D	96(G),O;A	O,M;A(M)(H*1),M;I	M,$15;Y	ab;D	128(G),O;A	O,M;A(M)(H*1),M;I	M,$15;Y	ab;D	160(G),O;I	O,$27837152;AD	a7;W	O,O;U	ab;a9:A	O,G;aa:A	G,O;ab:B	·_consts+1368(SB),M
A	l0+8(FP),S
V	S,M;A(M)(H*1),J;A	52a,M;D	32(M),L;A	J,P;A(P)(H*1),P;V$8,P;l	H,P;E(P),P;B	64(C),X;A(L)(H*1),G;k	X,P;y	af;B	56(C),H;z$4,P;B(H)(P*1),X;B	8(H)(P*1),F;B	Ty7(SB),H;k	X,H;R	ae;A	L,60a;A	O,48a;B(F),H;j$-24;N	H;j$24
B	m+0(FP),C
I	40(C),$0;R	ad;B	32(C),F;B	·_consts+1368(SB),H
A	l0+8(FP),O
V	O,H;A(H)(F*1),J;A	48a,H;V$4,H;A(H)(F*1),G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn14437(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ad;B	32(F),H;A	52a,O;D	60(O),M;A$1,(H)(M*1);A	56a,M;A	48a,S;A	S,(H)(M*1);A	60a,M;A	C,(H)(M*1);B	F,C;A	O,G
A	l0+8(FP),J
ac:D	8(G),F;A(H)(F*1),F;K	F,F;R	a3;U	a2;ad:
c
ae:B	X,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);af:N	Tbnd(SB);ag:A	O,S;A	M,(H)(S*1);V$8,O;A(O)(H*1),O;K	O,O;R	ag;U	a6

TEXT ·Fn14725(SB),$96-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),H;A	G,M;T(M)(H*1),M;K	M,M;Y	a0
B	C,m+0(FP)
A	J,l0+8(FP)
U	a2;a0:
c
a1:A	M,G;A	S,M;a2:D	88(J),S;A(S)(H*1),L;D	92(J),P;A(P)(H*1),X;D	2(X),Z;I	L,Z;AF	a8;A	S,76a;A	L,64a;A	P,72a;A	G,52a;A	M,48a;A	L,F;U	a4;a3:A	O,L;a4:D(L)(L*1),Z;K	L,L;A$8192,O;u	Z,O;A	O,60a;I	F,O;y	a5;D	124(J),L;A(H)(L*1),L;A	L,X;A(H)(X*1),X;V$12,X;l	X,H;E(H),H;B	64(C),X;k	X,H;y	ad;B	56(C),X;z$4,H;B(H)(X*1),Z;B	8(H)(X*1),H;B	Ty7(SB),X;k	Z,X;R	ac;B(H),O;A	L,J;A$9832655,G;B	H,F;j$-24;N	O;j$24
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),H;A	72a,M;A(M)(H*1),X;A	52a,G;A	64a,F
A	l0+8(FP),J
A	60a,O;A	48a,M;A	76a,S;A	72a,P;a5:D	2(X),L;I	O,L;y	a3;D	124(J),L;A(H)(L*1),L;D	84(J),X;A	L,Z;A(H)(Z*1),Z;V$4,Z;l	H,Z;E(Z),Z;B	64(C),f;A(H)(X*1),H;k	f,Z;y	ab;B	56(C),f;z$4,Z;B(Z)(f*1),F;B	8(Z)(f*1),Z;B	Ty8(SB),f;k	F,f;R	aa;A	X,68a;B(Z),M;A	L,J;A	H,G;B	Z,F;j$-24;N	M;j$24
B	m+0(FP),H
I	40(H),$0;R	a9;B	32(H),M;K	C,C;R	a6;B	H,C;A	52a,G
A	l0+8(FP),J
A	72a,P;B	M,H;A	48a,M;U	a8;a6:A	76a,S;A(S)(M*1),L;A	60a,O;A	O,P;r	L,P;K	P,P;Y	a7;A	C,56a;B	M,80a;D(L)(C*1),J;B	H,C;W	G,G;A	P,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB);A	56a,C
B	m+0(FP),H
A	60a,O;B	80a,M;A	76a,S;a7:A	O,(M)(S*1);A	68a,S;A	C,(M)(S*1);B	H,C;A	52a,G
A	l0+8(FP),J
A	72a,P;B	M,H;A	48a,M;a8:A(H)(P*1),S;D	1(S),L;A	L,(H)(P*1);D	84(J),L;A(H)(L*1),X;V	X,S;A	S,S;s	R8B,(H)(S*1);A(H)(L*1),M;V(H)(P*1),M;A	M,M;s$0,(H)(M*1);D	1(G),M;A	M,S;T(H)(S*1),S;K	S,S;R	a1;U	a0;a9:
c
aa:B	F,C;B	f,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:B	Z,C;B	X,J;B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);AP	C,C

TEXT ·Fn14793(SB),$0-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;K	O,O;Y	a5;D	12(J),H;A	G,(F)(H*1);D	16(J),H;D	4(G),M;A	M,(F)(H*1);I	O,$4;AD	a1;D(O)(G*1),H;D-4(H),H;D	8(J),M;A	H,(F)(M*1);A	H,H;A(F)(H*1),H;A	J,M;A	H,(F)(M*1);D(O)(G*1),G;D-1(G),G;A	G,G;T(F)(G*1),G;K	G,G;R	a0;D	4(J),G;A$0,(F)(G*1);A$-1,C
A C,r0+24(FP)
c
a0:V$4,J;A	G,G;AN(G)(G*1),G;AN	1(G),G;An	G,G;l$-32,G;Ah	G;W$31,G;V$-8,G;AU	G;A	G,(F)(J*1);A	O,C
A C,r0+24(FP)
c
a1:D	8(J),H;A	G,(F)(H*1);A	G,H;T(H)(F*1),H;A	J,M;A	H,(F)(M*1);I	O,$2;Y	a2;I	O,$3;R	a3;D	2(G),S;T(S)(F*1),S;AA$16,S;AE	S,H;A	H,(F)(M*1);a2:D	1(G),S;T(S)(F*1),S;AA$8,S;V	S,H;A	H,(F)(M*1);a3:D(O)(G*1),G;D-1(G),G;A	G,G;T(F)(G*1),G;K	G,G;R	a4;D	4(J),G;A$0,(F)(G*1);A$-20,C
A C,r0+24(FP)
c
a4:V$4,J;A	O,C;AA$3,O;A	G,G;AN(G)(G*1),G;AN	1(G),G;An	G,G;l$-32,G;Ah	G;r	O,G;V$9,G;A	G,(F)(J*1)
A C,r0+24(FP)
c
a5:D	16(J),G;A$0,(F)(G*1);D	8(J),G;B$0,(F)(G*1);A	J,G;B$0,(F)(G*1);A$-72,C
A C,r0+24(FP)
c

TEXT ·Fn1492(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),S;A(S)(F*1),S;I	S,$2;R	a1;B	·_consts+72(SB),S;D	56(J),L;T(L)(F*1),L;D	48(J),M;A(S)(F*1),S;I	L,$8;R	a3;A	M,L;A(L)(F*1),L;K	S,S;Y	a5;D	16(L),P;A(F)(P*1),P;I	P,S;Y	a5;D	16(S),X;T(F)(X*1),X;AI$0,X;AJ	a9;D	312(P),X;A(X)(F*1),X;K	X,X;Y	a0;V$328,P;A(P)(F*1),P;AK	X;U	ac;a0:W	X,X;U	aa;a1:A$2,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A$1,J;W	G,G;A	G,O;A	G,H;A	G,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a2:
c
a3:K	S,S;R	a4;A$9,J;A$1,G;W	O,O;A$18,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a4:V$4,S;A(S)(F*1),O;V$20,O;A$3,J;A$1,G;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a5:D-8(L),H;A	H,H;D	72(J),M;T(M)(F*1),M;D	64(J),S;A(H)(F*1),G;I	M,$6;R	a6;A	S,H;A(H)(F*1),F;U	a7;a6:
A	J,l0+8(FP)
A	S,64a;A	G,68a;A	S,J;A$2,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a2;K	C,C;Y	a8;A	68a,G
A	l0+8(FP),J
A	C,F
B	m+0(FP),C
a7:A	F,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn1491(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a8:B	F,C;A$9,J;A$2,G;W	O,O;A$4,H;A	64a,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a9:V$8,P;A(P)(F*1),P;I	P,S;AR	R12B;T	R12B,X;Y	aa;K	P,P;R	a9;aa:K	X,X;Y	a3;U	a5;ab:V$4,P;AK	X;ac:A	P,Z;A(F)(Z*1),Z;I	Z,S;AR	R13B;T	R13B,Z;Y	ad;K	X,X;R	ab;A	Z,X;U	aa;ad:A	Z,X;U	aa

TEXT ·Fn15022(SB),$96-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
A	80(C),F;D-64(F),S;B	32(C),L;A	S,80(C);K	G,G;R	a0;A$-2,G;U	a9;a0:K	O,O;AR	R9B;T	R9B,S;K	H,H;AY	R11B;T	R11B,P;K	S,P;Y	a1;A$-2,G;U	a9;a1:A	G,S;A(S)(L*1),P;K	P,P;A$1,X;u	J,X;K	X,X;R	a2;A$-2,G;U	a9;a2:
B	C,m+0(FP)
A	J,l0+8(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
A	F,60a;B	S,80a;A	P,44a;A$0,(L)(S*1);D-16(F),H;A$0,(L)(H*1);D-24(F),H;B$0,(L)(H*1);D-56(F),J;A	J,76a;A	M,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn14993(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	aa;K	C,C;Y	a3;A	C,G;B	F,C;A	60a,F;U	a9;a3:B	32(F),O;A	60a,M;D-40(M),S;A	S,72a;A$0,(O)(S*1);D-44(M),L;A	L,68a
A	l0+8(FP),X
A	X,(O)(L*1);D-52(M),Z;A	Z,64a;A$0,(O)(Z*1);D-56(M),f;A	M,C
A	l2+16(FP),M
A	M,(O)(f*1);W	G,G
A	l3+20(FP),J
A	44a,H;U	a5;a4:A	72a,S;A(S)(H*1),G;A	60a,C;A	68a,L
A	l0+8(FP),X
A	64a,Z;A	56a,J;B	H,O;A	52a,H;a5:K	G,G;R	a6;A	H,(O)(S*1);W	H,H;a6:A	H,52a;A(O)(Z*1),M;K	M,M;R	a7;A	J,(O)(Z*1);A$4,O;W	J,J;U	a8;a7:K	J,J;A$4,O;A$0,M;u	M,O;a8:A	J,56a;B	F,C;A	76a,J;A	O,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn14998(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	aa;B	32(F),H;K	C,C;Y	a4;A	C,48a;A	68a,G;A(G)(H*1),G
A	l0+8(FP),O
r	O,G;B	80a,O;A	G,(H)(O*1);B	F,C;A	76a,J;B C,(d);A J,8a;N ·gcasmFwdFn14995(SB);E 16a,C;A	48a,G;I	G,$1;A$0,C;u	G,C
B	m+0(FP),G
I	40(G),$0;R	aa;A	60a,F;A	C,J;B	G,C;A	J,G;a9:A	F,80(C);A	G,C
A C,r0+32(FP)
c
aa:W	C,C
A C,r0+32(FP)
c

TEXT ·Fn15035(SB),$104-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;D	32(J),F;A	F,92a;A(F)(G*1),G;A	G,76a;D(G)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),J
D	36(J),H;A	C,(F)(H*1);K	C,C;Y	a4;D	44(J),O;A(O)(F*1),M;K	M,M;R	a3;A	C,72a;A	H,88a;A	O,84a;B	G,C;A	76a,J;B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),J
D	40(J),H;A	C,(F)(H*1);K	C,C;R	a0;B	G,C;A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
A	l0+8(FP),J
A$-4,G;A$8402340,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15027(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;A$-1,C
A C,r0+16(FP)
c
a0:A	H,80a;D	152(J),L;A$0,(F)(L*1);D	144(J),L;B$0,(F)(L*1);D	80(J),L;A(L)(F*1),L;D	84(J),P;A(P)(F*1),S;V$112,J;B	G,C;A	L,G;A$8,O;A$31,H;A	O,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;N ·gcasmFwdFn14994(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),G;K	C,C;R	a2
A	l0+8(FP),F
D	112(F),J;A$0,(G)(J*1);A	92a,J;A(J)(G*1),J;D	28(F),H;A	J,(G)(H*1);A	84a,H;A(H)(G*1),H;K	H,H;R	a1;D	128(F),H;A	J,(G)(H*1);A	80a,J;A(J)(G*1),J;D	124(F),H;A	J,(G)(H*1);V$4,F;A	J,(G)(F*1);a1:W	C,C
A C,r0+16(FP)
c
a2:A	80a,H;A(H)(G*1),J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),G;A	88a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
A	l0+8(FP),J
A$-4,G;A$8402340,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15027(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;A$-1,C
A C,r0+16(FP)
c
a3:D	28(J),G;A	76a,J;A	J,(F)(G*1);W	C,C
A C,r0+16(FP)
c
a4:B	G,C;A$-4,G;A$8402340,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15027(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:W	C,C
A C,r0+16(FP)
c
a6:A$-1,C
A C,r0+16(FP)
c

TEXT ·Fn15049(SB),$56-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
B	32(C),F;D	8(G),S;A(S)(F*1),S;K	M,M;R	a0;D	4(J),C;A(F)(C*1),C;D	4(S),J;A(F)(J*1),J;I	J,C;Y	a6;A	G,J;A(F)(J*1),J;V$4,J;A(J)(F*1),J;I	J,C;Y	a2;U	a7;a0:I	J,S;Y	a6
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
D	4(J),H;A(F)(H*1),J;A	J,44a;D	4(S),H;A(F)(H*1),G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	a5
A	l1+12(FP),O
A	O,M;A(H)(M*1),M
A	l0+8(FP),S
I	S,M;R	a1;A	O,G
A	l2+16(FP),O
B	H,F
A	l3+20(FP),H
U	a2;a1:D	4(M),O;A(H)(O*1),G;B	F,C;A	44a,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C;K	C,C;R	a7
B	m+0(FP),C
B	32(C),H
A	l1+12(FP),G
A	l2+16(FP),O
B	H,F
A	l3+20(FP),H
a2:D	16(G),C;A(C)(F*1),C;I	C,O;Y	a4;D	20(G),C;A(C)(F*1),J;I	J,O;Y	a4;A	O,(F)(C*1);D	32(G),C;A	H,(F)(C*1);D	40(G),C;t(F)(C*1);D	36(G),C;A(C)(F*1),C;I	C,$1;R	a3;D	24(G),C;A(C)(F*1),C;I	C,$2;R	a3;D	54(G),C;s$1,(F)(C*1);a3:D	44(G),C;A$4,(F)(C*1);U	a7;a4:I	H,$1;R	a7;D	32(G),C;A$1,(F)(C*1)
c
a5:
A	l1+12(FP),G
A	l2+16(FP),O
B	H,F
A	l3+20(FP),H
a6:D	4(G),C;A(C)(F*1),C;I	C,O;R	a7;D	28(G),C;A(C)(F*1),G;I	G,$1;R	a8;a7:
c
a8:A	H,(F)(C*1)
c

TEXT ·Fn15191(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	312(J),H;A(H)(F*1),H;I	H,G;Y	a1;K	G,G;Y	a0;D	296(J),H;A(H)(F*1),H;V$24,H;A(F)(H*1),H;A	H,O;W$15104,H;AM$15,O;W	C,C;U	a6;a0:D	484(J),G;A(F)(G*1),G;D	20(G),J;A(J)(F*1),J;I	J,$2147483647;R	a3;W	C,C;U	a2;a1:W	C,C;a2:
A C,r0+16(FP)
c
a3:D	24(G),H;A(F)(H*1),H;I	H,J;AT	a4;W	C,C;U	a2;a4:A	G,G;D(J)(J*4),J;AA$2,J;V(F)(G*1),J;A	J,G;A(G)(F*1),C;U	a2;a5:V	H,M;D(M)(M*8),H;D(O)(H*1),M;AM$7,M;D(M)(M*4),O;V$2,C;a6:D(G)(C*1),M;A	M,M;T(M)(F*1),M;K	M,M;Y	a7;V	M,H;D(H)(H*8),H;V	H,O;AM$7,O;D(O)(O*4),O;I	C,$-2;Y	a7;D(G)(C*1),M;D	1(M),M;A	M,M;T(M)(F*1),M;K	M,M;R	a5;a7:D	484(J),M;A(F)(M*1),M;D	4(M),S;A(S)(F*1),S;W	O,H;A	O,L;AM$14,O;V	O,H;W	H,L;A	H,O;AM$26,H;V	L,H;W	H,O;A	H,L;AM$5,H;V	O,H;W	H,L;AM$24,H;V	L,H;K	S,S;Y	a8;D	12(M),O;A(O)(F*1),O;D-1(S),L;AE$-2147483648,H;q	H,L;D(O)(L*8),P;A	P,X;A(X)(F*1),X;K	X,X;R	aa;W	C,C;U	a2;a8:W	C,C;U	a2;a9:A	P,X;A	O,P;A	C,O;aa:D	4(P),Z;A(Z)(F*1),Z;I	Z,$2147483647;Y	ab;I	X,H;R	ab;D	336(J),X;A(X)(F*1),X;D(X)(Z*8),X;A	X,X;A(F)(X*1),X;I	X,G;Y	ae;ab:t	L;I	S,L;A$0,X;AS	X,L;R	ac;A	O,C;U	ad;ac:V$8,P;A	O,C;A	P,O;ad:A	O,P;A(P)(F*1),P;K	P,P;R	a9;W	C,C;U	a2;ae:A	Z,J;A	M,G;U	a3

TEXT ·Fn152(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;D	16(J),F;A(F)(G*1),F;A	F,48a;D	24(F),H;A	H,68a;A(H)(G*1),J;V$16,F;A(F)(G*1),G;NOTL	G;w$30,G;q$1,G;r	G,J;AA$4,J;V$80,J;B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;A	C,52a;B	32(G),F;D	24(C),H;A	H,64a;B$0,(F)(H*1);D	16(C),H;A	H,60a;B$0,(F)(H*1);D	8(C),H;A	H,56a;B$0,(F)(H*1);A	C,H;B	H,72a;B$0,(F)(H*1);D	32(C),J;A	J,44a;B	G,C;A	48a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13598(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;A	52a,H;D	56(H),O;A$0,(F)(O*1);A	68a,O;A(O)(F*1),O;K	O,O;Y	a4;A	48a,M;D	19(M),S;T(S)(F*1),S;AI$1,S;AJ	a0;D	216(M),S;A(S)(F*1),S;K	S,S;R	a1;a0:D	32(M),S;U	a2;a1:B	·_consts(SB),L;A(L)(F*1),L;V	S,L;A	L,L;A(L)(F*1),S;a2:A	S,S;A(S)(F*1),S;A	O,L;AA$4,O;A	M,M;T(M)(F*1),M;D	64(H),P;V	S,O;I	M,$1;R	af;A	L,M;q$3,L;K	L,L;R	ad;U	a9;a3:W	C,C
A C,r0+16(FP)
c
a4:A	44a,J
A	l0+8(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13604(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),G
A	l0+8(FP),F
D-8(F),H;A	H,H;T(G)(H*1),H;A	64a,O;s	SIB,(G)(O*1);D-12(F),H;A	H,H;A(H)(G*1),H;A	52a,O;D	20(O),M;A	H,(G)(M*1);D-7(F),H;A	H,H;g(G)(H*1),H;D	25(O),M;AH	H,(G)(M*1);D-28(F),H;A	H,H;A(H)(G*1),H;D	4(O),M;A	H,(G)(M*1);D-32(F),H;A	H,H;A(H)(G*1),J;K	J,J;Y	a5;B C,(d);A J,8a;N ·gcasmFwdFn371(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;B	72a,H;A	C,(F)(H*1);B	G,C;A	52a,O;B	F,G
A	l0+8(FP),F
a5:D-24(F),H;A	H,H;A(G)(H*1),J;K	J,J;Y	a6;B C,(d);A J,8a;N ·gcasmFwdFn371(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;A	56a,H;A	C,(F)(H*1);B	G,C;A	52a,O;B	F,G
A	l0+8(FP),F
a6:D-20(F),H;A	H,H;A(G)(H*1),J;K	J,J;Y	a7;B C,(d);A J,8a;N ·gcasmFwdFn371(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;A	52a,H;V$12,H;A	C,(F)(H*1);B	G,C;B	F,G
A	l0+8(FP),F
a7:V$-16,F;A	F,F;A(G)(F*1),J;K	J,J;Y	a8;B C,(d);A J,8a;N ·gcasmFwdFn374(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),G;A	60a,F;A	C,(G)(F*1);a8:A	44a,C
A C,r0+16(FP)
c
a9:AK	M;q$268435455,M;I	M,$3;AJ	ab;U	a4;aa:V$64,P;A	M,S;ab:D	8(S),M;B(M)(F*1),M;D	8(P),L;B	M,(F)(L*1);A	S,M;B(M)(F*1),M;A	P,L;B	M,(F)(L*1);D	24(S),M;A	M,M;B(M)(F*1),M;D	24(P),L;A	L,L;B	M,(F)(L*1);D	16(S),M;A	M,M;B(M)(F*1),M;D	16(P),L;A	L,L;B	M,(F)(L*1);D	40(S),M;A	M,M;B(M)(F*1),M;D	40(P),L;A	L,L;B	M,(F)(L*1);D	32(S),M;A	M,M;B(M)(F*1),M;D	32(P),L;A	L,L;B	M,(F)(L*1);D	48(S),M;A	M,M;B(M)(F*1),M;D	48(P),L;A	L,L;B	M,(F)(L*1);D	56(S),M;A	M,M;B(M)(F*1),M;D	56(P),L;A	L,L;B	M,(F)(L*1);D	64(S),M;I	M,O;R	aa;U	a4;ac:AK	L;ad:D	8(S),X;B(X)(F*1),X;D	8(P),Z;B	X,(F)(Z*1);A	S,X;B(X)(F*1),X;A	P,Z;B	X,(F)(Z*1);V$16,P;V$16,S;I	L,$1;R	ac;U	a9;ae:V$16,P;A	M,S;af:D	4(S),M;A	M,M;A(M)(F*1),M;A	S,L;A(L)(F*1),L;D	8(S),X;A	X,X;A(X)(F*1),X;D	8(P),Z;A	Z,Z;A	X,(F)(Z*1);D	4(P),Z;A	Z,Z;A	M,(F)(Z*1);A	P,M;A	L,(F)(M*1);K$65280,X;Y	ag;A	L,M;t(F)(M*1);ag:D	12(S),M;A	M,M;A(M)(F*1),M;D	12(P),L;A	L,L;A	M,(F)(L*1);D	16(S),M;I	M,O;R	ae;U	a4

TEXT ·Fn15232(SB),$80-12
Q
B m+0(FP),C
E l0+8(FP),J
AQ	AL,(C);K	J,J;Y	a7;B	32(C),F;D	361(J),H;T(F)(H*1),H;AI$1,H;AD	a1;A	J,H;A(H)(F*1),H;K	H,H;Y	a1;D	108(H),M;A(M)(F*1),M;I	M,$-554844497;R	a1;D	116(H),M;A(M)(F*1),M;K	M,M;R	a0;D	120(H),M;A(M)(F*1),M;K	M,M;R	a0;D	56(H),M;A(M)(F*1),M;K	M,M;R	a1;V$60,H;A(H)(F*1),H;K	H,H;R	a1;a0:D	324(J),H;A$1,(F)(H*1);a1:
B	C,m+0(FP)
A	J,l0+8(FP)
D	296(J),H;A	H,68a;A(H)(F*1),J;A$8792038,G;A$3,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15102(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),H
A	l0+8(FP),M
V$312,M;A	M,64a;A	C,(H)(M*1);A	68a,M;A(M)(H*1),J;B	F,C;A$8565601,G;A$5,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15102(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),H
A	l0+8(FP),M
V$316,M;A	M,60a;A	C,(H)(M*1);A	68a,M;A(M)(H*1),J;B	F,C;A$8994066,G;A$36,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15102(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),G
A	l0+8(FP),J
D	320(J),H;A	C,(G)(H*1);A	64a,H;A(H)(G*1),H;K	H,H;Y	a2;A	60a,H;A(H)(G*1),H;K	H,H;Y	a2;K	C,C;R	a5;a2:B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn15273(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
c
a4:B	32(G),G
A	l0+8(FP),J
a5:A	68a,C;A(G)(C*1),C;D	360(J),F;A(F)(G*1),F;K$524288,F;A$100000000,F;A$0,H;u	H,F;K	C,C;Y	a6;V$28,C;A	F,(G)(C*1);a6:D	136(J),C;A(C)(G*1),F;V$104,J;A(J)(G*1),J;q$-5,F;K	J,J;A$4,J;u	J,H;AE	H,F;A	F,(G)(C*1);a7:
c

TEXT ·Fn1526(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
A	80(C),F;D-48(F),S;B	32(C),L;A	S,80(C);I	O,$1;R	a0;D	32(J),P;T(L)(P*1),P;I	P,$1;R	a0;A	G,P;A(L)(P*1),P;I	P,$4;Y	a8;a0:
B	C,m+0(FP)
A	F,68a;A	G,P;A	J,X;A(L)(P*1),P;A(X)(L*1),J;I	M,$1;AF	a3;I	P,$35;AF	a1;B	·_consts+80(SB),X;D(X)(P*4),P;A	P,P;A(L)(P*1),P;U	a2;a1:A$8646069,P;a2:D-36(F),X;A	H,(L)(X*1);D-40(F),X;A	O,(L)(X*1);V$-44,F;A	J,(L)(F*1);A	S,F;A	P,(L)(F*1);A	O,G;A	H,O;A$9723826,H;A	S,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn422(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,C;A	68a,F;U	a8;a3:I	P,$35;AF	a4;B	·_consts+80(SB),S;D(S)(P*4),S;A	S,S;A(L)(S*1),S;U	a5;a4:A$8646069,S;a5:D-16(F),P;A	P,P;D(M)(H*1),X;D-1(X),X;A	X,(L)(P*1);D-20(F),P;A	H,(L)(P*1);D-24(F),P;A	O,(L)(P*1);D-28(F),P;A	J,(L)(P*1);D-32(F),P;A	S,(L)(P*1);D-32(F),M;A	O,G;A	H,O;A$9723727,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn422(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
c
a7:B	F,C;A	68a,F;a8:A	F,80(C)
c

TEXT ·Fn1577(SB),$104-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;D	12(O),S;A(F)(S*1),L;K	L,L;R	a3;D	4(J),M;A(M)(F*1),S;K	S,S;Y	a0;A$8565601,L;U	a4;a0:
A	J,l0+8(FP)
A	M,84a;B	·_consts+88(SB),G;A(G)(F*1),G;A	G,76a;B C,(d);N ·gcasmFwdFn11440(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a5;A	C,80a;B	32(G),F;D	16(C),H;A$29,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B	H,88a;B$94489280513,M;B	M,(F)(H*1);D	49(C),H;s$0,(F)(H*1);B	·_consts+96(SB),H;B(H)(F*1),H;D	20(C),M;B	H,(F)(M*1);B	·_consts+104(SB),H;B(H)(F*1),H;D	28(C),M;B	H,(F)(M*1);B	·_consts+112(SB),H;B(H)(F*1),H;D	36(C),M;B	H,(F)(M*1);B	·_consts+120(SB),H;B(H)(F*1),H;D	41(C),M;B	H,(F)(M*1)
A	l0+8(FP),J
A	C,O;B	G,C;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn1571(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),M;D	16(C),S;A	76a,L;A	L,(M)(S*1);A	84a,S;A	C,(M)(S*1);A	80a,J;D	4(J),L;T(M)(L*1),L;AI$6,L;AJ	a1
A	l1+12(FP),G
A	l2+16(FP),O
A	C,S;A$8565601,L;B	M,F
B	m+0(FP),C
U	a4;a1:B	88a,L;A(L)(M*1),P;D-1(P),X;A	X,(M)(L*1);I	P,$1;Y	a2
A	l1+12(FP),G
A	l2+16(FP),O
A	C,S;A$8565601,L;B	M,F
B	m+0(FP),C
U	a4;a2:B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),F;A	84a,M;A(M)(F*1),S
A	l1+12(FP),G
A	l2+16(FP),O
A$8565601,L;U	a4;a3:A	S,84a;A$8565601,G;A$5,O;A$9437078,H;A$29,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn1575(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),M;A	84a,L;A(L)(M*1),L
A	l1+12(FP),G
A	l2+16(FP),O
A	C,S;B	M,F
B	m+0(FP),C
a4:D	8(O),M;A(F)(M*1),H;A	G,J;A	S,G;A	L,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn15420(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5
A C,r0+24(FP)
c
a5:W	C,C
A C,r0+24(FP)
c

TEXT ·Fn15787(SB),$176-20
Q
B m+0(FP),C
E l0+8(FP),J
A	80(C),G;A	G,152a;V$-16,G;A	G,156a;A	G,80(C);B C,(d);A J,8a;N ·gcasmFwdFn15788(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;A	C,F;q$-1024,C;I	C,$55296;Y	a0;A	F,C;U	a6;a0:B	32(G),X
A	l0+8(FP),J
D	4(J),Z;A(Z)(X*1),f;D	1(f),C;A	C,(X)(Z*1);D	1(f),H;T(H)(X*1),H;I	H,$92;R	a2;D	2(f),C;A	C,(X)(Z*1);V$2,f;T(f)(X*1),f;I	f,$117;R	a2;A	F,164a;A	Z,160a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn15788(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;A	C,F;q$-1024,C;I	C,$56320;R	a1;A	164a,J;AA$10,J;D(J)(F*1),C;D-56613888(C),C;U	a6;a1:B	32(G),X;A	160a,F;A(F)(X*1),C
A	l0+8(FP),J
a2:D	12(J),F;A	F,160a;A$1450,(X)(F*1);A	J,F;A(X)(F*1),F;A	156a,Z;A	Z,f;A$8498472,(X)(f*1);B$36500659305971712,X;B	X,80a;A	F,88a;A$0,92a;r	F,C;A	C,96a;A$9740734,100a;A	Z,104a;B	G,C;W	J,J;A	J,G;A	G,O;A	G,H;A	G,M;A$14,S;A$1450,L;A$3,P;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;A P,36a;A 80a,X;A X,40a;A 84a,X;A X,44a;A 88a,X;A X,48a;A 92a,X;A X,52a;A 96a,X;A X,56a;A 100a,X;A X,60a;A 104a,X;A X,64a;N ·gcasmFwdFn15158(SB);E 72a,C
B	m+0(FP),F
I	40(F),$0;R	a4;K	C,C;AZ	a3;B	F,G;A$-1,C;U	a6;a3:B	32(F),S;A	160a,L;A$2,(S)(L*1);B	F,C;W	J,J;A	J,G;A	G,O;A$14,H;A	G,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:W	C,C
A C,r0+16(FP)
c
a5:B	F,G;A$-1,C;a6:A	152a,F;A	F,80(G)
A C,r0+16(FP)
c

TEXT ·Fn15948(SB),$104-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
A	80(C),F;A	96(C),X;A	F,Z;r	X,F;B	32(C),X;I	F,$65536;AZ	a0;D-32(Z),F;A	F,80(C);K	O,O;Y	a2
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
U	a5;a0:N Hp9(SB);a1:AP	C,C;U	a1;a2:W	G,G;a3:V$32,80(C);A	G,C
A C,r0+24(FP)
c
a4:A	F,O;a5:D	4(O),F;A(F)(X*1),F;K	F,F;Y	a8;A	O,84a;a6:A	F,Z;A(X)(Z*1),Z;I	Z,$1;Y	a8;I	G,F;Y	a9;D	48(F),Z;A(Z)(X*1),f;A	f,H;q$65664,f;I	f,$128;R	a7;A	F,88a;A	Z,92a;AE$65536,H;A	H,(X)(Z*1);A	F,H;U	ab;a7:V$64,F;A(F)(X*1),F;K	F,F;R	a6;a8:A	O,F;A(X)(F*1),F;K	F,F;R	a4;U	a2;a9:A	G,O;W	H,H;A$8682739,M;A	H,S;A	H,L;A	H,P;A$3003,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;A P,36a;N ·gcasmFwdFn15919(SB)
B	m+0(FP),F
I	40(F),$0;R	aa;B	F,C;A$3003,G;U	a3;aa:W	C,C
A C,r0+24(FP)
c
ab:A	F,M;A(X)(M*1),M;I	M,$4;R	ac;D	92(F),M;A(M)(X*1),M;K	M,M;R	ad;V$64,F;A(F)(X*1),F;K	F,F;R	ab;W	M,M;U	ad;ac:W	M,M;ad:A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·Fn15948(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	aa;B	32(F),X;A	92a,Z;W$65536,(X)(Z*1);K	C,C;R	ae;B	F,C
A	l1+12(FP),G
A	88a,F
A	l0+8(FP),J
A	84a,O;U	a7;ae:A	C,G;B	F,C;U	a3

TEXT ·Fn16048(SB),$128-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	80(C),H;A	H,96a;D-16(H),M;A	M,80(C);D-4(H),M;A	M,116a;A$0,(F)(M*1);D-4(H),F;A	J,G;W	O,O;A	F,J;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15903(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F;A	116a,H;A(H)(F*1),J;A$9814586,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15592(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;B	32(F),X;A	116a,Z;A	C,(X)(Z*1)
A	l2+16(FP),f
K	f,f;R	a0;W	X,X;U	a1;a0:A	C,104a;D	12(f),G;V$16,f;A(f)(X*1),f;A(G)(X*1),X;K	f,f;R	a3;K	X,X;Y	a2;a1:B$0,48a
A	l0+8(FP),J
A$2,G
A	l1+12(FP),O
W	H,H;A	H,M;A	C,S;A	X,L;A	H,P;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;A P,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;N ·gcasmFwdFn15894(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),H;U	a7;a2:W	G,G;U	a4;a3:A	X,112a;A	f,100a;B	F,C;A$8391101,J;B C,(d);A J,8a;N ·gcasmFwdFn15578(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;A	C,J;B	G,C;A	100a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15592(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;A	C,J;A$8390771,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15592(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;A	112a,G;K	G,G;R	a5;A	C,G;a4:B	F,C;A	G,J;A$9542285,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15592(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;U	a6;a5:A	C,J;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15592(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;a6:A	C,108a;B$0,48a
A	l0+8(FP),J
A$2,G
A	l1+12(FP),O
W	H,H;A	H,M;A	104a,S;A	C,L;A	H,P;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;A P,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;N ·gcasmFwdFn15894(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),H;A	108a,J;K	J,J;Y	a7;B	·_consts+960(SB),O;l	O,H;E(H),H;B	64(C),O;k	O,H;y	ae;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty0(SB),H;k	M,H;R	ad;B(F),G;j$-48;N	G;j$48
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),H;a7:A	116a,O;A(H)(O*1),J;K	J,J;Y	a9;B	·_consts+960(SB),O;l	O,H;E(H),H;B	64(C),O;k	O,H;y	ac;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty0(SB),H;k	M,H;R	ab;B(F),G;j$-48;N	G;j$48
B	m+0(FP),G
I	40(G),$0;Y	aa;a8:
c
a9:B	C,G;aa:A	96a,C;A	C,80(G)
c
ab:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ae:N	Tbnd(SB);AP	C,C

TEXT ·Fn16091(SB),$80-20
Q
B m+0(FP),C
E l0+8(FP),J
AQ	AL,(C);K	J,J;Y	a0
B	C,m+0(FP)
A	J,l0+8(FP)
B	32(C),F;W	G,G;U	a2;a0:A$-1,C
A C,r0+16(FP)
c
a1:D(C)(J*1),H;B	G,C
A	l0+8(FP),J
A	H,G;a2:D	4(J),H;A(H)(F*1),O;K	O,O;R	a3;W	O,O;U	a4;a3:A	O,O;A(F)(O*1),O;A(O)(F*1),O;a4:K	O,O;Y	aj;V$8,O;A(O)(F*1),O;K	O,O;Y	ai;A	G,56a;V$4,O;A(O)(F*1),O;D-7(O),M;I	M,$3;AG	a9;A	H,60a;I	O,$7;Y	a6;I	O,$8;Y	a5;I	M,$2;AZ	af;B C,(d);A J,8a;N ·gcasmFwdFn16094(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ah;B	32(G),F;A	56a,J;U	ac;a5:A	J,H;A(F)(H*1),J;A$9165802,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15573(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ah;K	C,C;AZ	ae;B	32(F),H;A	56a,O;D(O)(C*1),G;B	F,C
A	l0+8(FP),J
B	H,F;a6:A	G,52a;A	J,H;B	H,64a;A(F)(H*1),J;A$9358281,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15573(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ah;B	32(F),H
A	l0+8(FP),O
D	16(O),M;A(H)(M*1),M;K	M,M;Y	a7;K	C,C;AZ	ad;A	C,48a;B	64a,O;A(O)(H*1),J;B	F,C;A$9843598,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15573(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ah;B	32(F),H;A	48a,O;A	52a,M;D(M)(O*1),G;U	a8;a7:A	52a,G;a8:A	G,40a;A	C,44a;A	60a,G;A(H)(G*1),J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn15479(SB)
B	m+0(FP),C
I	40(C),$0;R	ah;B	32(C),F;B	C,G;A	44a,C;A	40a,J;U	ac;a9:I	M,$5;AT	ab;D-13(O),F;I	F,$2;y	aa;I	O,$16;R	af;B C,(d);A J,8a;N ·gcasmFwdFn16092(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ah;B	32(G),F;A	56a,J;U	ac;aa:B C,(d);A J,8a;N ·gcasmFwdFn16096(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ah;B	32(G),F;A	56a,J;U	ac;ab:B C,(d);A J,8a;N ·gcasmFwdFn16095(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ah;B	32(G),F;A	56a,J;ac:K	C,C;AC	a1;U	ag;ad:A$-1,C
A C,r0+16(FP)
c
ae:A$-1,C
A C,r0+16(FP)
c
af:A	G,C
A C,r0+16(FP)
c
ag:A$-1,C
A C,r0+16(FP)
c
ah:W	C,C
A C,r0+16(FP)
c
ai:A	G,C
A C,r0+16(FP)
c
aj:A	G,C
A C,r0+16(FP)
c

TEXT ·Fn16098(SB),$96-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(C);K	J,J;R	a0;A$-1,G;U	am;a0:K	G,G;R	a1;A$-1,G;U	am;a1:B	32(C),F;A	G,H;T(F)(H*1),H;K	H,H;R	a2;A$-1,G;U	am;a2:D	4(J),H;A(H)(F*1),H;K	H,H;R	a3;W	M,M;U	a4;a3:A	H,M;A(F)(M*1),M;A(F)(M*1),M;a4:K	M,M;R	a5;A$-1,G;U	am;a5:V$8,M;A(M)(F*1),M;K	M,M;R	a6;A$-1,G;U	am;a6:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
V$4,M;A	M,76a;A(F)(M*1),S;I	S,$1;R	a7;W	H,H;U	ae;a7:I	S,$2;R	al;K	H,H;R	a8;W	H,H;U	a9;a8:A	H,H;A(F)(H*1),H;A(F)(H*1),H;a9:K	H,H;R	aa;A$-1,G;U	am;aa:V$8,H;A(H)(F*1),H;K	H,H;R	ab;A$-1,G;U	am;ab:V$4,H;A(F)(H*1),S;I	S,$2;Y	ac;A$-1,G;U	am;ac:A$1,(F)(H*1);A	J,H;A(H)(F*1),F;D	28(J),O;A	F,J;A$1,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15539(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ai;K	C,C;AC	ad;A$-1,G;U	am;ad:B	32(F),H
A	l0+8(FP),J
B	H,F;A	C,H
B	m+0(FP),C
ae:A	H,72a;A	J,H;B	H,80a;A(F)(H*1),J;A$9718121,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15573(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ai;K	C,C;AC	af;A$-1,G;U	am;af:A	C,68a;B	32(F),H;B	80a,O;A(O)(H*1),J;B	F,C
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15573(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ai;K	C,C;AC	ag;A$-1,G;U	am;ag:A	C,64a;B	32(F),H;B	80a,O;A(O)(H*1),J;B	F,C;A$9359020,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15573(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ai;K	C,C;AC	ah;A$-1,G;U	am;ah:A	C,60a;B	32(F),H;B	80a,M;A(M)(H*1),J
A	l0+8(FP),O
V$28,O;B	F,C;A$1,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15539(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	aj;ai:W	C,C
A C,r0+16(FP)
c
aj:K	C,C;AC	ak;A$-1,G;U	am;ak:B	32(F),G;A	76a,F;A$2,(G)(F*1);A	68a,G;A	72a,F;V	F,G;A	64a,F;V	F,G;A	60a,F;V	F,G;V	C,G;U	am;al:A$-1,G;am:A	G,C
A C,r0+16(FP)
c

TEXT ·Fn16168(SB),$96-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	J,J;Y	a2;K	G,G;Y	a1
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
B	32(C),L;K	O,O;R	a9;A	G,P;T(L)(P*1),P;K	P,P;Y	a0;D	1(G),X;A$5381,F;U	aq;a0:A$5,F;U	a4;a1:W	C,C;U	a3;a2:W	C,C;a3:
A C,r0+24(FP)
c
a4:B	·_consts+1376(SB),P;V	F,P;T(P)(L*1),P;I	P,$255;Y	a9;U	a6;a5:B	F,C
A	l1+12(FP),G
A	L,F;B	H,L;a6:A	F,72a;T	R11B,F;A	F,84a;B	·_consts+1384(SB),H;D(H)(F*8),F;A	F,F;A(L)(F*1),J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	ae;A	72a,L;I	L,$62;AG	a7;t	L;U	a8;a7:W	L,L;a8:B	·_consts+1376(SB),P;V	L,P;T(P)(H*1),P;I	P,$255;R	a5;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
B	H,L;a9:D	112(J),P;A(P)(L*1),P;K	P,P;Y	aa;D	116(J),H;B	64(C),M;E	P,S;A(H)(L*1),H;k	M,S;y	ao;B	56(C),M;z$4,S;B(M)(S*1),L;B	8(M)(S*1),F;B	Ty8(SB),M;k	L,M;R	an;B(F),M;A	H,J;j$-40;N	M;j$40
B	m+0(FP),H
I	40(H),$0;R	ad;K	C,C;R	a3;B	32(H),L;B	H,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
aa:D	40(J),F;A(F)(L*1),J;K	J,J;Y	ac;A	80(C),S;D-16(S),F;A	F,80(C);D	4(J),F;A(F)(L*1),F;K	F,F;Y	ab;D	16(J),F;A(L)(F*1),F;A	G,P;T(L)(P*1),P;A	F,X;W$15104,F;AM$15,X;K	P,P;Y	ag;D	1(G),Z;U	am;ab:W	G,G;U	af;ac:W	C,C;U	a3;ad:W	C,C
A C,r0+24(FP)
c
ae:B	·_consts+1392(SB),G;A	84a,F;D(G)(F*8),G;A	G,G;A(G)(H*1),C
A C,r0+24(FP)
c
af:A	S,80(C);A	G,C;U	a3;ag:D(F)(F*8),F;D(F)(X*1),P;AM$7,P;D(P)(P*4),P;K	O,O;Y	ah;A	O,X;T(X)(L*1),X;K	X,X;Y	ah;D	1(O),Z;U	ak;ah:A	S,76a;D(F)(F*8),F;D(F)(P*1),L;D-4(S),P;D-4(S),X;A	X,80a;AM$7,L;D(L)(L*4),L;W	L,F;A	L,X;AM$14,L;V	L,F;W	F,X;A	F,L;AM$26,F;V	X,F;W	F,L;A	F,X;AM$5,F;V	L,F;W	F,X;AM$24,F;D(F)(X*1),M;W	H,H;A	P,S;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;N ·gcasmFwdFn15170(SB);E 32a,C
B	m+0(FP),F
B	32(F),L;A	80a,P;A(P)(L*1),P;K	P,P;R	ai;B	F,C;A	76a,S;W	G,G;U	af;ai:D	16(C),J;A(J)(L*1),G;B	F,C;A	76a,S;U	af;aj:t	Z;ak:T	R12B,X;V	X,F;D(F)(F*8),F;V	F,P;A	Z,X;T(X)(L*1),X;AM$7,P;D(P)(P*4),P;K	X,X;R	aj;U	ah;al:t	Z;A	P,H;A	X,P;A	H,X;am:T	R11B,P;V	P,F;D(F)(F*8),F;D(F)(X*1),P;A	Z,X;T(X)(L*1),X;AM$7,P;D(P)(P*4),P;K	X,X;R	al;A	P,X;U	ag;an:B	L,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);ao:N	Tbnd(SB);ap:t	X;A	P,F;A	Z,P;aq:A	F,Z;AA$2,F;D(Z)(F*8),Z;T	R11B,P;V	Z,P;A	X,Z;T(Z)(L*1),Z;K	Z,Z;R	ap;q$63,P;A	P,F;U	a4

TEXT ·Fn16203(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(C);K	J,J;Y	a4;B	32(C),F;V$12,J;A(J)(F*1),J;K	J,J;Y	a4;K	G,G;Y	a0;D	4(G),H;A(H)(F*1),H;I	H,$2;Y	a2;I	H,$18;Y	a2;D	12(G),O;A(O)(F*1),O;K	O,O;Y	a2;U	a5;a0:D	4(J),G;A(G)(F*1),G;D	4(G),H;A(H)(F*1),H;I	H,$2;R	a1;V$20,G;A(G)(F*1),G;K	G,G;Y	a4;D	4(G),O;A(O)(F*1),H;U	a2;a1:I	H,$18;R	a2;A	G,G;A(G)(F*1),G;K	G,G;Y	a4;D	4(G),H;A(H)(F*1),H;I	H,$18;Y	a4;a2:I	H,$9;Y	a4;D	24(G),H;A(H)(F*1),H;K	H,H;R	a3;V$20,G;A(G)(F*1),G;K	G,G;Y	a4;A	J,J;A(J)(F*1),J;U	a6;a3:A	H,O;U	a5;a4:W	O,O;a5:A	O,C
A C,r0+16(FP)
c
a6:I	G,J;Y	a4;D	24(G),H;A(H)(F*1),H;K	H,H;Y	a7;D	4(G),O;A(F)(O*1),O;I	O,$9;R	a8;a7:V$20,G;A(G)(F*1),G;K	G,G;R	a6;U	a4;a8:A	H,O;U	a5

TEXT ·Fn16376(SB),$88-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),G;A	80(C),F;A	F,56a;D-16(F),H;A	H,80(C);V$-4,F;A	F,76a;A$0,(G)(F*1);A$24127332,J;B C,(d);A J,8a;N ·gcasmFwdFn17197(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;A	C,60a;K	C,C;R	a0;B	G,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;A$9121103,J;A$867,G;A$8810782,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;A$20,J;A$524320,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;W	G,G;U	a3;a0:A	C,J;A$3,O
A	l1+12(FP),H
B	G,C;A$108,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17205(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;K	C,C;AG	a1;B	F,C;W	G,G;U	a3;a1:A	56a,G;V$-4,G;A	G,72a;B	F,C;A	60a,J;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn19140(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;K	C,C;Y	a2;B	32(F),G;U	a6;a2:B	F,C;B C,(d);N ·gcasmFwdFn17914(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;A$1,G;a3:A	G,64a;A	60a,J;B C,(d);A J,8a;N ·gcasmFwdFn17198(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G;A	76a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn20024(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;A	56a,F;A	F,80(G);A	64a,C
A C,r0+24(FP)
c
a4:W	C,C
A C,r0+24(FP)
c
a5:B	32(F),G;a6:A	76a,H;A(G)(H*1),O;V$40,O;A(O)(G*1),J;K	J,J;Y	ab;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn19983(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;K	C,C;Y	aa;A	C,68a
A	l2+16(FP),J
A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18716(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a4;K	C,C;Y	a7;B	F,C;A	68a,J;B C,(d);A J,8a;N ·gcasmFwdFn19982(SB)
B	m+0(FP),C
I	40(C),$0;Y	a8;U	a4;a7:B	F,C
A	l0+8(FP),J
A	68a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn19448(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a4;K	C,C;Y	a9;B	F,C
A	l2+16(FP),J
A	68a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18714(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a4;a8:A	60a,J;A	72a,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn19140(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;K	C,C;R	a5;U	a2;a9:B	F,C;A	68a,J;B C,(d);A J,8a;N ·gcasmFwdFn19982(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;W	G,G;U	a3;aa:B	G,C;W	G,G;U	a3;ab:B	F,C;W	G,G;U	a3

TEXT ·Fn1699(SB),$96-28
Q
B m+0(FP),C
E l0+8(FP),J
B l1+16(FP),G
E l2+24(FP),O
B	32(C),F;A	80(C),M;D-16(M),S;A	S,80(C);A	J,L;A(L)(F*1),P;K	P,P;R	a0;W	P,P;U	a2;a0:A	P,P;A(P)(F*1),P;K	P,P;R	a1;W	P,P;U	a2;a1:A	P,P;A(P)(F*1),P;a2:Af	G,G;AZ	a5;K	P,P;Y	a5
B	C,m+0(FP)
A	J,l0+8(FP)
B	G,l1+16(FP)
A	O,l2+24(FP)
A	M,64a;A	S,76a;B	L,80a;A	P,72a;A	P,O;B	G,H;A	J,G;A	S,J;B C,(d);A J,8a;A G,12a;A O,16a;B H,24a;N ·gcasmFwdFn1681(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;A	76a,H;A	H,H;A(H)(F*1),H;K	H,H;R	a8;A	72a,H;V$12,H;A(H)(F*1),H;K	H,H;R	a7;U	a4;a3:
c
a4:
A	l2+24(FP),O
A	64a,M;a5:D	8(O),G;A$1,(F)(G*1);a6:A	M,80(C)
c
a7:D	4(H),M;A(M)(F*1),M;I	M,$1;Y	a8;V$24,H;A(H)(F*1),H;K	H,H;R	a7;U	a4;a8:A	64a,M;D-8(M),S;B(F)(S*1),L;Af	L,L;AG	ac;a9:B	L,(F)(S*1);D	4(H),S;A(S)(F*1),S;I	S,$1;Y	aa
A	l2+24(FP),O
U	a5;aa:A	H,68a;B	80a,M;A(M)(F*1),O;A	H,J
A	l2+24(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn1735(SB)
B	m+0(FP),C
I	40(C),$0;R	a3
A	l0+8(FP),J
A	68a,G
B	l1+16(FP),O
A	l2+24(FP),H
B C,(d);A J,8a;A G,12a;B O,16a;A H,24a;N ·gcasmFwdFn1682(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;B	F,C;A	64a,M;U	a6;ab:B	P,L;ac:V$24,H;A(H)(F*1),H;K	H,H;Y	ad;D	4(H),P;A(P)(F*1),P;I	P,$1;R	ac;AN-1(L),P;k	L,$1;AG	ab;B	P,L;U	a9;ad:AN-1(L),G;B	G,(F)(S*1)
A	l2+24(FP),O
U	a5

TEXT ·Fn17018(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(C);I	J,$2147483647;AD	a0;A$2147483647,F;U	a1;a0:A	J,F;a1:B	32(C),H;A	G,G;A(H)(G*1),O;A	O,M;q$10519,O;A	O,S;AE$8192,O;I	M,S;AS	S,O;AI$0,O;AJ	a2;D-48(F),M;A	O,S;q$10518,S;I	M,$10;Aa	O,S;I	J,$32;AS	O,S;U	a3;a2:A	O,S;a3:AI$1,S;AJ	a6;I	F,$127;AF	a4;B	·_consts+1400(SB),O;D(O)(F*2),F;A	F,F;g(H)(F*1),F;AI$11,F;Ag	DL;T	DL,F;U	a5;a4:W	F,F;a5:A	S,O;q$16381,O;K	F,F;u	S,O;U	a7;a6:A	S,O;a7:A	O,F;q$16367,O;I	J,$128;Aa	F,O;A	O,F;q$16379,O;I	J,$255;As	O,F;A	F,O;q$14335,F;I	J,$65535;As	F,O;AI$13,O;AJ	a8;A	O,F;q$8191,O;I	J,$1114111;AF	a8;q$2095104,J;I	J,$55296;Y	a8;A	F,O;U	a9;a8:K	O,O;Y	aa;a9:A	O,(H)(G*1);A$1,C
A C,r0+16(FP)
c
aa:A$-1,C
A C,r0+16(FP)
c

TEXT ·Fn17091(SB),$128-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
B	32(C),F;A	80(C),M;A	M,88a;D-16(M),S;A	S,80(C);D	4(O),S;A(S)(F*1),S;D-4(M),L;A	L,108a;A	S,(F)(L*1);D-4(M),F;A	F,104a;W	G,G;A	O,H;A	F,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17093(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;I	C,$-1;Y	a3;B	32(F),M;A	108a,S;A(S)(M*1),S
A	l3+20(FP),L
I	L,$-1;AS	S,L;I	C,$-2;A$0,P;A$2,X;AS	X,P;A$0,X;A	C,Z;AS	X,C
A	l1+12(FP),f
K	f,f;Y	a8;D	3(S),G;E	G,J;A	G,H;B	J,G;A	S,O;A$1,S;AA	G,S;K$1572865,S;Y	a0;I	H,$20;SETLS	R9B;T	R9B,S;U	a1;a0:W	S,S;a1:A	Z,100a;A	O,96a;A	C,84a;A	P,68a;A	L,80a;K	S,S;R	a6;I	Z,$-2;A$32,S;AS	S,X
A	l4+24(FP),S
q$192,S;A	f,G;AE	X,S;A(G)(M*1),X;I	L,$30;AG	a2;A	L,J;q$31,L;AE	S,L;A	X,S;s	R10B,(M)(S*1);D	1(X),S;U	aq;a2:AE$31,S;A	X,J;s	R9B,(M)(J*1);A	L,J;A$-1,H;U	aj;a3:W	C,C;U	a5;a4:W	C,C
A C,r0+32(FP)
c
a5:A	88a,G;A	G,80(F)
A C,r0+32(FP)
c
a6:A	f,S;B	S,112a;A(S)(M*1),G;B	F,C
A	l0+8(FP),J
A	104a,O
A	l2+16(FP),H
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17093(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),J;A	100a,H;I	H,$-2;R	a7;B	112a,H;A(H)(J*1),O;A	O,M;AH$0,(J)(M*1);V$2,O;A	O,(J)(H*1);A	84a,C;A	96a,S;A	80a,L;A	68a,P;U	a8;a7:B	112a,O;V	H,(J)(O*1);A	84a,C;A	96a,S;A	80a,L;A	68a,P;a8:D	3(S),J;E	J,G;A$1,H;AA	G,H;K$1572865,H;Y	a9;I	J,$20;SETLS	CL;T	CL,G;U	aa;a9:W	G,G;aa:K	G,G;R	a5;K	C,C;AZ	ac;I	L,$31;AZ	ab;A$1,G;U	ah;ab:A$1,G;U	ad;ac:A$-1,C;U	a5;ad:I	P,$2;Y	ae;t	G;I	C,$128;AD	af;A	C,J;U	ag;ae:V$3,G;af:A	C,J;W$2147483647,C;V	G,J;I	G,C;A$-1,G;Ar	G,J;A	J,C;U	a5;ag:t	G;w$8,C;K	C,C;R	ag;A	J,C;U	af;ah:t	G;w$7,L;K	L,L;R	ah;U	ad;ai:A	S,H;aj:D	1(H),S;w$7,L;K	L,L;R	ai;A	J,L;q$127,J;D(H)(X*1),O;D	2(O),O;A	O,O;s	BL,(M)(O*1);D(X)(H*1),J;I	H,$-1;Y	ap;A	S,O;q$3,S;K	S,S;Y	ak;A	C,92a;W	C,C;A	C,64a;A	92a,C;U	b3;ak:A	O,J;A	L,S;al:I	J,$4;AJ	am;A	S,L;U	ap;am:D-3(O),J;U	ao;an:V$-4,J;A	80a,S;A	100a,Z;ao:A	L,76a;D(X)(J*1),O;w$14,L;AE$128,L;D(J)(X*1),S;D	2(S),S;A	S,S;s	R10B,(M)(S*1);A	76a,S;A	S,L;w$7,S;AE$128,S;D(J)(X*1),Z;D	3(Z),Z;A	Z,Z;s	R9B,(M)(Z*1);A	L,S;w$21,L;AE$128,L;D(J)(X*1),Z;D	1(Z),Z;A	Z,Z;s	R10B,(M)(Z*1);w$28,S;A	S,L;AE$128,S;A	O,Z;s	R9B,(M)(Z*1);D	3(J),S;I	S,$4;AG	an;A	80a,L;A	100a,Z;ap:D(H)(X*1),S;D	3(S),S;A	L,J;A	96a,O;aq:I	P,$2;Y	as;I	C,$127;AT	ar;A	C,H;W	L,L;A$1,X;U	au;ar:A	S,L;s	AL,(M)(L*1);t	S;A	S,(M)(G*1);U	a6;as:A	S,L;s$-128,(M)(L*1);t	S;A	S,(M)(G*1);U	a6;at:t	X;A	P,L;A	68a,P;au:D	1(L),P;w$8,C;K	C,C;R	at;A	P,C;AE$128,P;A	S,J;s	R11B,(M)(J*1);K$3,C;Y	av;A	X,60a;A	H,C;W	J,J;U	b1;av:A	H,J;aw:I	L,$3;AD	ax;D-3(C),P;U	az;ax:D(S)(L*1),S;D	2(S),S;A	S,(M)(G*1);A	J,C;A	80a,J;A	68a,P;U	a6;ay:V$-4,P;A	100a,Z;W	H,H;az:A	H,72a;D(S)(P*1),X;A	X,X;D	3(P),C;AM$16,H;A	72a,Z;W	Z,H;q$-16711936,H;w$8,H;AM$24,Z;W	H,Z;A	Z,(M)(X*1);I	C,$4;AG	ay;A	100a,Z;U	ax;b0:A	60a,X;A	P,J;b1:D(S)(L*1),P;D(P)(J*1),P;D	1(P),P;A	P,P;s	SIB,(M)(P*1);w$8,H;D-1(J),P;q$3,X;AU	X;I	X,P;R	b0;D(L)(J*1),P;A	C,J;A	P,C;U	aw;b2:A	L,S;A	100a,Z;A	108a,L;A	F,64a
B	m+0(FP),F
b3:w$7,L;A	L,108a;AE$128,L;A	64a,Z;D(J)(Z*1),F;D	1(F),F;A	F,F;s	R10B,(M)(F*1);D-1(Z),F;A	S,L;AU	S;I	S,F;R	b2;D(H)(Z*1),F;A	O,J;A	80a,S;A	100a,Z;A	F,O;A	108a,L
B	m+0(FP),F
U	al

TEXT ·Fn17247(SB),$96-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	J,M;B	M,72a;A(M)(F*1),S;K	S,S;Y	a7;D	4(J),L;A(L)(F*1),P;I	G,P;R	a0;A$1,C;U	ab;a0:A	L,68a;AJ	a1;D	8(J),P;A(P)(F*1),F;K	F,F;Y	a1;W	C,C;U	ab;a1:A	S,J;A$9124117,O;A$134,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn18828(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a2;W	C,C;U	ab;a2:B	32(F),H
A	l0+8(FP),M
D	8(M),S;A(S)(H*1),S;K	S,S;Y	a5;D	16(M),S;A(S)(H*1),L;V$12,M;A(M)(H*1),M;I	M,L;y	a3;A	68a,M
A	l1+12(FP),Z
U	a6;a3:A	68a,M;A(M)(H*1),O;A	O,P;r	L,P
A	l1+12(FP),X
A	X,Z;r	O,X;K	P,P;Y	a4;A	C,60a;B	H,80a;A	S,64a;A	X,56a;D(L)(C*1),G;D(G)(X*1),J;B	F,C;A	P,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	60a,C;B	80a,H;A	68a,M;A	64a,S;A	56a,X
A	l1+12(FP),Z
a4:V	X,(H)(S*1);U	a6;a5:D	12(M),G;B$0,(H)(G*1);A	68a,M
A	l1+12(FP),Z
a6:A	Z,(H)(M*1);B	72a,G;A	C,(H)(G*1);U	aa;a7:A	G,J;A$9124117,G;A$37,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18826(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	C,C
A C,r0+16(FP)
c
a9:B	32(F),G;B	72a,F;A	C,(G)(F*1);K	C,C;Y	ac
A	l0+8(FP),F
D	16(F),J;A$0,(G)(J*1);D	4(F),J
A	l1+12(FP),H
A	H,(G)(J*1);V$8,F;B$0,(G)(F*1);aa:A$1,C;ab:
A C,r0+16(FP)
c
ac:W	C,C
A C,r0+16(FP)
c

TEXT ·Fn17445(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
AQ	AL,(C);K	G,G;Y	ac
B	C,m+0(FP)
A	H,l3+20(FP)
B	32(C),F;A	G,M;D-3(J),S;A(M)(F*1),M;I	S,$7;AG	a6;I	J,$3;Y	a5;I	J,$10;R	ac;A	M,60a;A	M,J;B C,(d);A J,8a;N ·gcasmFwdFn17525(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	aa;B	32(G),F;K	C,C;R	a0
A	l3+20(FP),H
W	C,C;U	a3;a0:A	C,H;A(H)(F*1),O;K	O,O;R	a1;B	H,64a;B	G,C;A$4,J;B C,(d);A J,8a;N ·gcasmFwdFn17054(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	aa;B	32(G),F;B	64a,H;A	C,(F)(H*1);K	C,C;Y	a2;A	C,O;a1:
A	l3+20(FP),H
D	8(H),M;A	M,M;D	8(O),S;A	S,(F)(M*1);V$12,O;A(F)(O*1),M;q$-49,M;AE$16,M;A	M,(F)(O*1);A$1,C;U	a3;a2:B	G,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;A$9125192,J;A$35,G;A$8781594,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;A$46,J;A$524334,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F;B	C,G
A	l3+20(FP),H
W	C,C;a3:K	C,C;AT	a4;B	G,C;A	60a,M;U	a7;a4:W	C,C
A C,r0+24(FP)
c
a5:D	12(M),H;A(H)(F*1),J;A$9135452,G;A$377,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;R	aa;U	ac;a6:I	J,$11;Y	a9;I	J,$12;R	a8;a7:A	H,H;A(F)(H*1),G;A	M,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn17527(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	aa;B	32(F),G
A	l3+20(FP),F
V$4,F;A	C,(G)(F*1);K	C,C;R	ac;W	C,C
A C,r0+24(FP)
c
a8:I	J,$13;R	ac;a9:V$4,H;A(H)(F*1),G;A	M,J;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17528(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:W	C,C
A C,r0+24(FP)
c
ab:K	C,C;AG	ac;W	C,C
A C,r0+24(FP)
c
ac:A$1,C
A C,r0+24(FP)
c

TEXT ·Fn17462(SB),$104-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),M;A	96(C),S;A	M,L;r	S,M;B	32(C),S;I	M,$65536;AC	a0;N Hp9(SB);U	ab;a0:D-16(L),M;A	M,80(C);K	H,H;R	a1;A	L,G;B	C,F;W	C,C;U	a8;a1:A	H,P;A(P)(S*1),P;D	8(P),X;A(X)(S*1),X;D-12(L),Z;A	X,(S)(Z*1);D	12(P),X;A(X)(S*1),X;A	M,Z;A	X,(S)(Z*1);D	16(P),X;A(X)(S*1),Z;D-8(L),f;A	Z,(S)(f*1);D	4(P),Z;A(Z)(S*1),f;D	16(f),F;A(F)(S*1),F;V$16,F;l	F,S;E(S),S;B	64(C),F;k	F,S;y	aa;B	56(C),F;z$4,S;B(F)(S*1),J;B	8(F)(S*1),F;B	Ty4(SB),S;k	J,S;R	a9
B	C,m+0(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	L,76a;A	P,60a;A	X,72a;A	Z,68a;B(F),S;A$11,J;A	P,G;A	f,O;A	M,H;j$-32;N	S;j$32
B	m+0(FP),M
I	40(M),$0;R	a5;K	C,C;AG	a2;A	76a,G;B	M,F;W	C,C;U	a8;a2:B	32(M),F;A	60a,H;A	H,H;B	H,88a;A(H)(F*1),J;A	68a,H;A(H)(F*1),O;B	M,C;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17086(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;K	C,C;AC	a3;A	76a,G;W	C,C;U	a8;a3:A	C,J;A$9130604,G;A$217,O;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18826(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),H;A	76a,G;D-4(G),M;A	C,(H)(M*1);K	C,C;R	a4;W	C,C;U	a8;a4:A	60a,M;V$20,M;A	M,64a;A	C,(H)(M*1)
A	l1+12(FP),M
A	M,M;B	M,80a;A	C,(H)(M*1);B	88a,M;A(M)(H*1),J;A	68a,M;A(M)(H*1),O;V$-4,G;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17086(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:W	C,C
A C,r0+24(FP)
c
a6:B	32(F),G;A	72a,J;A(G)(J*1),J;A(J)(G*1),H;K	H,H;R	a7;A	76a,G;W	C,C;U	a8;a7:B	80a,O;A	H,(G)(O*1)
A	l2+16(FP),H
A	H,H;r(G)(J*1),C;A	64a,J;V(G)(J*1),C;A	C,(G)(H*1);A	76a,G;A$1,C;a8:A	G,80(F)
A C,r0+24(FP)
c
a9:B	J,C;B	S,J;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:AP	C,C;U	ab

TEXT ·Fn17615(SB),$88-12
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;D	20(J),H;A(H)(F*1),M;K	M,M;Y	a1;A$0,(F)(H*1);K	J,J;Y	a0;D	4(J),H;A(H)(F*1),S;K	S,S;Y	a0;A$0,(F)(H*1);D	80(S),H;A$0,(F)(H*1);a0:
B	C,m+0(FP)
A	M,64a;D	4(M),H;A(H)(F*1),S;K	S,S;Y	a2;A	H,76a;W	G,G;U	a5;a1:
c
a2:A	M,H;A(F)(H*1),J;A$9127379,G;A$47,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;A	64a,J;A$9127379,G;A$48,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a1;a3:
c
a4:A	64a,M;A	H,G;a5:A	G,52a;A	M,H;D(G)(G*2),M;AA$2,M;V(F)(H*1),M;A	M,60a;A	M,H;A(F)(H*1),J;A$9127379,G;A$39,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;A	60a,H;D	8(H),M;A(M)(F*1),S;K	S,S;Y	a6;A	M,72a;A$4,G;W	J,J;U	a8;a6:V$4,H;A(F)(H*1),J;A$9127379,G;A$44,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;A	52a,H;t	H;A	76a,M;A(M)(F*1),S;I	S,H;AF	a4;A	64a,M;U	a2;a7:A	56a,G;V$8,G;A	H,J;A	60a,H;a8:A	G,56a;A	J,48a;V$4,H;A	H,68a;A(F)(H*1),H;D(G)(H*1),H;D-4(H),H;A	H,H;A(F)(H*1),J;A$9127379,G;A$41,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;A	68a,H;A(H)(F*1),H;A	56a,M;V	M,H;A	H,H;A(H)(F*1),J;A$9127379,G;A$42,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;A	48a,H;t	H;A	72a,M;A(M)(F*1),S;I	S,H;AF	a7;A	60a,H;U	a6

TEXT ·Fn17752(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,M;r	H,F;I	F,$65536;AC	a0;N Hp9(SB);U	ad;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
D-32(M),F;A	F,80(C);A$56,J;A$9128716,G;A$74,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18827(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a8;A	C,68a;B	32(F),H;D	44(C),M
A	l0+8(FP),S
A	S,(H)(M*1);D	28(C),M;A$1,(H)(M*1)
A	l1+12(FP),J
K	J,J;Y	a1;B	F,C;A$9128716,G;A$86,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18840(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;B	32(F),H;A	68a,O;D	48(O),M;A	C,(H)(M*1);K	C,C;Y	a6;A	O,C;a1:D	24(C),M;A$4,(H)(M*1);D	4(C),M;A$1,(H)(M*1);B	·_consts+1408(SB),M;A(M)(H*1),M;A	C,S;B	S,72a;A	M,(H)(S*1);D	36(C),O;A$8,J;A	C,G;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18786(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;R	a2;A$524303,C;A$98,G;U	a5;a2:B	32(F),H;B	72a,O;A(O)(H*1),O;V$8,O;A(O)(H*1),H;K	H,H;R	a3;B	F,G;A	68a,C;U	aa;a3:B	64(F),O;E	H,H;k	O,H;y	ac;B	56(F),O;z$4,H;B(O)(H*1),C;B	8(O)(H*1),H;B	Ty3(SB),J;k	C,J;R	ab;B(H),G;B	F,C;A	68a,J;B	H,F;j$-32;N	G;j$32
B	m+0(FP),G
I	40(G),$0;R	a7;K	C,C;Y	a4;A	68a,C;U	aa;a4:B	G,F;A$786693,C;A$104,G;a5:A	C,64a;A	G,60a;B	F,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;A$9128716,J;A	60a,G;A$8481554,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;A$16,J;A	64a,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	C,F;A	68a,O;a6:B	F,C;A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn17726(SB)
B	m+0(FP),G
I	40(G),$0;Y	a9;a7:W	C,C
A C,r0+16(FP)
c
a8:B	F,G;a9:W	C,C;aa:V$32,80(G)
A C,r0+16(FP)
c
ab:B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:U	ad

TEXT ·Fn17753(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),M;A	96(C),S;A	M,L;r	S,M;I	M,$65536;AC	a0;N Hp9(SB);U	ab;a0:
B	C,m+0(FP)
A	L,68a;B	32(C),M;D-16(L),S;A	S,80(C);D-4(L),S;A	G,(M)(S*1);D-8(L),P;A$0,(M)(P*1);A	H,X;A(X)(M*1),X;V$36,X;A(X)(M*1),M;K	M,M;Y	a6;K	G,G;AZ	a5;B	64(C),X;E	M,M;k	X,M;y	aa;B	56(C),X;z$4,M;B(X)(M*1),Z;B	8(X)(M*1),F;B	Ty4(SB),M;k	Z,M;R	a9
A	J,l0+8(FP)
A	G,l1+12(FP)
A	S,64a;A	P,60a;B(F),M;D-8(L),J;D-12(L),G;j$-24;N	M;j$24
B	m+0(FP),M
I	40(M),$0;R	a8;K	C,C;R	a1;W	G,G;U	a7;a1:B	32(M),F;A	68a,S;D-12(S),L;A(L)(F*1),G
A	l1+12(FP),L
I	L,G;y	a2;A	64a,L;A	G,(F)(L*1);A	G,C;U	a3;a2:A	G,C;A	64a,L
A	l1+12(FP),G
a3:A	60a,P;A(P)(F*1),J;K	G,G;Y	a4;A	C,56a;A	J,52a;B	M,C;A	G,O;A	J,G
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	56a,C;A	52a,J
B	m+0(FP),M
a4:A	C,G;A$9128716,O;A$147,H;B	M,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;B	32(F),G;A	64a,J;A(J)(G*1),G;B	F,M;U	a7;a5:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9128716,J;A$135,G;A$8413640,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$16,J;A$161,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;B	F,M;W	G,G;U	a7;a6:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9128716,J;A$131,G;A$8413640,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$16,J;A$152,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;B	F,M;W	G,G;a7:A	68a,F;A	F,80(M);A	G,C
A C,r0+24(FP)
c
a8:W	C,C
A C,r0+24(FP)
c
a9:B	Z,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:U	ab

TEXT ·Fn1777(SB),$88-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),F;A	96(C),M;A	F,S;r	M,F;I	F,$65536;AZ	a0
B	C,m+0(FP)
A	J,l0+8(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
D-32(S),F;B	32(C),M;A	F,80(C);U	a3;a0:N Hp9(SB);a1:AP	C,C;U	a1;a2:D	24(G),F;A(M)(F*1),G;a3:D	4(G),F;A(M)(F*1),F;I	F,$1;R	a5;A	G,56a;D	48(G),F;A(F)(M*1),S;K	S,S;Y	a4;A	F,68a;W	L,L;U	a8;a4:D	12(G),F;A(F)(M*1),F;K	F,F;Y	a5;D	16(G),S;A(S)(M*1),O;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·Fn1777(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;B	32(C),M;A	56a,G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
a5:I	O,G;R	a2;V$32,80(C)
c
a6:
c
a7:A	S,L;A	X,S;a8:A	S,P;A(M)(P*1),X;D	8(S),Z;A(Z)(M*1),Z;K	Z,Z;Y	ae;A	S,60a;B	P,72a;A	X,64a;A	L,52a;A	H,J;A	Z,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15434(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),M;K	C,C;R	a9;B	F,C;A	56a,G;A	68a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	64a,X;A	60a,S;U	ae;a9:A	60a,G;D	12(G),S;A(S)(M*1),S;K	S,S;Y	ab;D	12(C),L;A(L)(M*1),L;I	L,S;R	aa;A$1,C;U	ai;aa:K	L,L;R	ag;W	C,C;U	ai;ab:B	72a,H;A$0,(M)(H*1);A	52a,H;K	H,H;R	ac;A	68a,O;A	64a,S;A	S,(M)(O*1);U	ad;ac:A	H,O;A	64a,S;A	S,(M)(O*1);ad:B	F,C
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn414(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;B	32(C),M;A	56a,G;A	68a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	64a,X;A	52a,S;ae:K	X,X;R	a7;U	a4;af:t	L;t	S;ag:A	L,P;T(P)(M*1),P;A	S,X;T(X)(M*1),X;I	X,P;R	ah;K	P,P;R	af;A$1,C;U	ai;ah:W	C,C;ai:K	C,C;R	ab;B	F,C;A	56a,G;A	68a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	64a,X;A	60a,S;U	ae

TEXT ·Fn17776(SB),$72-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
A	80(C),F;A	96(C),S;A	F,L;r	S,F;I	F,$65536;AC	a0;N Hp9(SB);U	a9;a0:
B	C,m+0(FP)
B	32(C),F;D-32(L),S;A	S,80(C);A	J,S;A(S)(F*1),L;D	68(L),P;A(P)(F*1),P;K	P,P;Y	a4;A	G,P;A(P)(F*1),P;I	P,L;R	a3
A	O,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
B	S,56a;D	16(J),L;A(L)(F*1),L;K	L,L;Y	a1;D	4(G),P;A(P)(F*1),F;K	F,F;Y	a1;I	F,L;R	a3;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn17777(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a6;K	C,C;R	a2;B	32(F),S;B	56a,L;A(L)(S*1),L;V$68,L;l	L,S;E(S),S;B	64(F),L;k	L,S;y	a8;B	56(F),L;z$4,S;B(L)(S*1),C;B	8(L)(S*1),S;B	Ty2(SB),J;k	C,J;R	a7;B(S),L;B	F,C
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),O
A	l3+20(FP),H
A	l4+24(FP),M
B	S,F;j$-24;N	L;j$24
B	m+0(FP),S
I	40(S),$0;R	a6;U	a5;a2:B	F,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$9134136,J;A$942,G;A$8586172,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$16,J;A$106,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,S;W	C,C;U	a5;a3:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$9134136,J;A$938,G;A$8586172,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$16,J;A$101,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,S;W	C,C;U	a5;a4:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$9134136,J;A$934,G;A$8586172,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$16,J;A$786689,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,S;W	C,C;a5:V$32,80(S)
A C,r0+32(FP)
c
a6:W	C,C
A C,r0+32(FP)
c
a7:B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:U	a9

TEXT ·Fn17805(SB),$80-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
A	80(C),F;A	96(C),J;A	F,L;r	J,F;I	F,$65536;AC	a0;N Hp9(SB);U	ah;a0:
B	C,m+0(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
A	S,l5+28(FP)
A	L,68a;B	32(C),G;D-16(L),F;A	F,80(C);D-8(L),F;A	H,(G)(F*1);D-12(L),F;A	F,64a;A$0,(G)(F*1);B C,(d);N ·gcasmFwdFn17704(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),F;A	68a,J;D-4(J),H;A	C,(F)(H*1);K	C,C;R	a1;A$-1,C;U	a7;a1:A	H,60a;D-4(J),F;D-8(J),H;B	G,C;A	F,J;A	H,G
A	l4+24(FP),O
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17706(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;K	C,C;R	a2;W	L,L;A$-1,C;U	a6;a2:B	32(F),H;A	60a,O;A(O)(H*1),J;A	68a,G;V$-12,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn17707(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),M;A	64a,S;A(S)(M*1),L
A	l4+24(FP),P
I	C,P;R	a4;K	P,P;Y	a3
A	l3+20(FP),H
A	L,C;U	af;a3:W	C,C;U	a8;a4:A$-1,C;U	a6;a5:W	C,C
A C,r0+32(FP)
c
a6:A	C,56a;B	F,C;A	L,J;A$9127215,G;A$437,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),G;A	60a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn17705(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;A	68a,J;A	56a,C;a7:A	J,80(G)
A C,r0+32(FP)
c
a8:K	C,C;Y	a9;A$-1,C;U	a6;a9:
A	l5+28(FP),H
A	H,L;A(L)(M*1),L;V$56,L;A(L)(M*1),L;A	60a,P;A(P)(M*1),O;K	L,L;Y	aa;B	64(F),M;E	L,L;k	M,L;y	ad;B	56(F),M;z$4,L;B(M)(L*1),C;B	8(M)(L*1),M;B	Ty4(SB),J;k	C,J;R	ac;B(M),S;B	F,C
A	l1+12(FP),J
A	l2+16(FP),G
B	M,F;j$-32;N	S;j$32
B	m+0(FP),M
I	40(M),$0;R	a5;B	32(M),F;U	ab;aa:B	F,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;A$9130372,J;A$31,G;A$8410669,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;A$16,J;A$152,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),F;B	C,M;A$-1,C;ab:A	64a,H;A(F)(H*1),L;B	M,F;U	a6;ac:B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);ae:AK	P;t	H;t	L;af:A	H,X;T(X)(M*1),X;A	L,Z;T(Z)(M*1),Z;I	Z,X;R	ag;I	P,$1;R	ae;A	C,L;W	C,C;U	a8;ag:r	Z,X;A	C,L;A	X,C;U	a8;ah:U	ah

TEXT ·Fn17871(SB),$80-20
Q
B m+0(FP),C
E l0+8(FP),J
A	80(C),F;A	96(C),H;A	F,M;r	H,F;I	F,$65536;AC	a0;N Hp9(SB);U	a8;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
D-32(M),F;A	F,80(C);A$32,J;A$9133673,G;A$334,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18827(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;K	C,C;Y	a4;A	C,60a;B	32(F),G
A	l0+8(FP),H
D	24(H),O;B(O)(G*1),O;D	24(C),M;B	O,(G)(M*1);D	16(H),O;B(O)(G*1),O;D	16(C),M;B	O,(G)(M*1);D	8(H),O;B(O)(G*1),O;D	8(C),M;B	O,(G)(M*1);A	H,H;B(H)(G*1),J;B	J,64a;A	C,H;B	J,(G)(H*1);D	20(J),H;t(G)(H*1);B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn17883(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),H;K	C,C;R	a1;W	O,O;U	a2;a1:D	108(C),O;A(H)(O*1),O;a2:B	64a,M;D	24(M),S;l	S,H;E(H),H;B	64(G),S;k	S,H;y	a7;B	56(G),S;z$4,H;B(S)(H*1),C;B	8(S)(H*1),F;B	Ty3(SB),J;k	C,J;R	a6;B(F),H;B	G,C;A	O,J;j$-32;N	H;j$32
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;A	60a,J;D	4(J),H;A	C,(F)(H*1);K	C,C;R	a5;B	G,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;A$9133673,J;A$347,G;A$8688349,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;A$60,J;A$786691,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	64a,J;B C,(d);A J,8a;N ·gcasmFwdFn17881(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;A	60a,J;A$9133673,G;A$355,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:W	C,C
A C,r0+16(FP)
c
a4:B	F,G;W	J,J;a5:V$32,80(G);A	J,C
A C,r0+16(FP)
c
a6:B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:U	a8

TEXT ·Fn18016(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
AQ	AL,(C);D-713(J),G;E	G,G;k	G,$21;AF	ae;AN ·Fn18016_jt17(SB),F;U(F)(G*8);n$0x0F;n$0x1F;n$0x80;AB$0x8E466F81;n$0x0F;n$0x1F;n$0x80;AB$0x71B9907E;U a0;n$0x0F;n$0x1F;n$0x80;AB$0x8E3D27FF;n$0x0F;n$0x1F;n$0x80;AB$0x71C2D800;U a7;n$0x0F;n$0x1F;n$0x80;AB$0x8E48AA71;n$0x0F;n$0x1F;n$0x80;AB$0x71B7558E;U a1;n$0x0F;n$0x1F;n$0x80;AB$0x8E403FD5;n$0x0F;n$0x1F;n$0x80;AB$0x71BFC02A;U a2;n$0x0F;n$0x1F;n$0x80;AB$0x8E404BBA;n$0x0F;n$0x1F;n$0x80;AB$0x71BFB445;U a3;n$0x0F;n$0x1F;n$0x80;AB$0x8E435CC4;n$0x0F;n$0x1F;n$0x80;AB$0x71BCA33B;U a4;n$0x0F;n$0x1F;n$0x80;AB$0x8E3AE7F6;n$0x0F;n$0x1F;n$0x80;AB$0x71C51809;U a5;n$0x0F;n$0x1F;n$0x80;AB$0x8E3AF3DB;n$0x0F;n$0x1F;n$0x80;AB$0x71C50C24;U a6;n$0x0F;n$0x1F;n$0x80;AB$0x8E6350CE;n$0x0F;n$0x1F;n$0x80;AB$0x719CAF31;U a8;n$0x0F;n$0x1F;n$0x80;AB$0x8E6355E7;n$0x0F;n$0x1F;n$0x80;AB$0x719CAA18;U a9;n$0x0F;n$0x1F;n$0x80;AB$0x8E658A0B;n$0x0F;n$0x1F;n$0x80;AB$0x719A75F4;U aa;n$0x0F;n$0x1F;n$0x80;AB$0xCFB1703A;n$0x0F;n$0x1F;n$0x80;AB$0x304E8FC5;U ab;n$0x0F;n$0x1F;n$0x80;AB$0xCFB16455;n$0x0F;n$0x1F;n$0x80;AB$0x304E9BAA;U ac;n$0x0F;n$0x1F;n$0x80;AB$0xCFAE534B;n$0x0F;n$0x1F;n$0x80;AB$0x3051ACB4;U ad;a0:A$24172312,G;U	ag;a1:A$24172328,G;U	ag;a2:A$24172336,G;U	ag;a3:A$24172264,G;U	ag;a4:A$24172224,G;U	ag;a5:A$24172272,G;U	ag;a6:A$24172232,G;U	ag;a7:W	G,G;U	ai;a8:A$24172280,G;U	ag;a9:A$24172240,G;U	ag;aa:A$24172288,G;U	ag;ab:A$24172248,G;U	ag;ac:A$24172296,G;U	ag;ad:A$24172256,G;U	ag;ae:I	J,$409;R	af;A$24172304,G;U	ag;af:I	J,$415;R	ah;A$24172320,G;ag:B	32(C),F;A	G,G;A(F)(G*1),G;U	ai;ah:W	G,G;ai:A	G,C
A C,r0+16(FP)
c

TEXT ·Fn18048(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,O;r	H,F;B	32(C),H;I	F,$65536;AC	a0;N Hp9(SB);U	ad;a0:
B	C,m+0(FP)
D-32(O),F;A	F,80(C);K	G,G;R	a1;A$1268,G;A$111,F;U	a7;a1:A	G,F;A(F)(H*1),O;K	O,O;R	a2;A$1268,G;A$111,F;U	a7;a2:D	36(O),M;A(M)(H*1),M;K	M,M;R	a3;A$1273,G;A$111,F;U	a7;a3:V$88,O;A(O)(H*1),H;K	H,H;R	a4;A$1278,G;A$190,F;U	a7;a4:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	F,64a;B C,(d);A J,8a;N ·gcasmFwdFn18027(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F;B	F,72a
A	l0+8(FP),J
A	l1+12(FP),G
A$152,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB)
A	l0+8(FP),F
V$144,F;B	72a,H;A$0,(H)(F*1)
A	l1+12(FP),M
D	148(M),S;A(S)(H*1),S;K	S,S;Y	a5;D	20(S),O;A(O)(H*1),O;K	O,O;R	a5;D	40(S),O;t(H)(O*1);a5:D	144(M),O;B	64a,M;A(M)(H*1),M;V$88,M;l	H,M;E(M),M
B	m+0(FP),C
B	64(C),S;A(O)(H*1),J;k	S,M;y	ac;B	56(C),H;z$4,M;B(H)(M*1),O;B	8(H)(M*1),H;B	Ty3(SB),M;k	O,M;R	ab;A	F,60a;B(H),G;B	H,F;j$-24;N	G;j$24
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;A	60a,J;A	C,(F)(J*1);K	C,C;Y	a6;A$1,C;U	aa;a6:B	G,C;A$1294,G;A$190,F;a7:A	F,52a;A	G,56a;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9133085,J;A	56a,G;A$8406035,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$6,J;A	52a,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	C,C
A C,r0+16(FP)
c
a9:B	F,G;W	C,C;aa:V$32,80(G)
A C,r0+16(FP)
c
ab:B	O,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:U	ad

TEXT ·Fn18090(SB),$136-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;A	80(C),M;A	M,80a;D-64(M),S;A	S,96a;A	S,80(C);D-8(M),L;A	L,108a;A	H,(F)(L*1);D-32(M),H;B$0,(F)(H*1);D-40(M),H;B$0,(F)(H*1);D-48(M),H;A	H,104a;B$0,(F)(H*1);D-56(M),P;A	P,100a;B$0,(F)(P*1);A	S,X;B	X,120a;B$0,(F)(X*1);A$9328761,Z;U	a1;a0:A	88a,O;t	O;A	76a,Z;t	Z;B	G,C;a1:A	O,88a;A	Z,76a;A	O,G;B	G,112a;l	F,G;v(G),J;B C,(d);A J,8a;N ·gcasmFwdFn18778(SB);E 16a,C;A	C,72a;A	76a,G;A	G,G
B	m+0(FP),C
l	32(C),G;v(G),J;B C,(d);A J,8a;N ·gcasmFwdFn18778(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	72a,H;I	C,H;R	a2;B	112a,M;T(M)(F*1),M;K	M,M;R	a0;A	H,C;U	a3;a2:A	C,J;A	H,C;A	J,H;a3:I	C,H;R	a4;A	108a,H;A(H)(F*1),M;D	4(M),S;A	S,(F)(H*1);A	M,H;A(H)(F*1),H;A	80a,M;D-12(M),S;A	H,(F)(S*1);D-52(M),H;B$-4294967292,S;B	S,(F)(H*1);D-12(M),H;A	100a,S;A	H,(F)(S*1);D-60(M),H;A$2,(F)(H*1);B	120a,H;A$8541551,(F)(H*1);U	ac;a4:
A	l2+16(FP),C
A$9323131,J;U	a6;a5:A	84a,C;t	C;A	68a,J;t	J;a6:A	C,84a;A	J,68a;A	C,H;B	H,112a;l	H,F;v(F),J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn18778(SB);E 16a,C;A	C,64a;A	68a,G;A	G,G
B	m+0(FP),C
l	32(C),G;v(G),J;B C,(d);A J,8a;N ·gcasmFwdFn18778(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	64a,H;I	C,H;R	a7;B	112a,M;T(M)(F*1),M;K	M,M;R	a5;A	H,C;U	a8;a7:A	C,J;A	H,C;A	J,H;a8:I	C,H;Y	a9;A	80a,M;U	ac;a9:A	108a,H;A(H)(F*1),M;D	4(M),S;A	S,(F)(H*1);A	M,H;A(H)(F*1),J;K	J,J;R	aa;W	C,C;U	ab;aa:A	J,60a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	60a,J;ab:A	104a,H;A$-1,(F)(H*1);A	80a,H;D-52(H),M;A	C,(F)(M*1);A	100a,M;A	J,(F)(M*1);D-60(H),M;A$4,(F)(M*1);B	120a,M;A$8687675,(F)(M*1);A	H,M;ac:D-4(M),H;A	H,108a;A$0,(F)(H*1);B	G,C
A	l0+8(FP),J
A	l2+16(FP),G
A	l1+12(FP),O
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18620(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ag;K	C,C;Y	af;A	C,92a;A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn18611(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ag;K	C,C;AG	ad;A	92a,C;B	G,F;U	af;ad:B	G,C;A	92a,J;A	96a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18629(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ag;K	C,C;R	ae;A	92a,C;U	af;ae:A	80a,G;V$-4,G;B	F,C;A	92a,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18612(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	ag;A	92a,C
B	m+0(FP),F
af:A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn18622(SB)
B	m+0(FP),G
I	40(G),$0;Y	ah;ag:W	C,C
A C,r0+24(FP)
c
ah:B	32(G),F;A	108a,J;A(J)(F*1),C;A	80a,F;A	F,80(G)
A C,r0+24(FP)
c

TEXT ·Fn18177(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;D-64(H),M;A	M,80(C);D-32(H),M;B$0,(F)(M*1);D-52(H),S;A$0,(F)(S*1);D-20(H),L;I	H,$20;Y	a0;D	8(J),P;A	P,P;A(P)(F*1),P;A	L,X;A	P,(F)(X*1);a0:I	H,$16;Y	a1;D-16(H),P;D	12(J),X;A(X)(F*1),X;A	P,P;A	X,(F)(P*1);a1:I	H,$12;Y	a2;D-12(H),P;D	16(J),X;A(X)(F*1),X;A	P,P;A	X,(F)(P*1);a2:D	20(J),P;A(P)(F*1),P;D-8(H),X;A	P,(F)(X*1);I	H,$40;Y	a3;D-40(H),P;D	24(J),X;A(X)(F*1),X;A	P,P;A	X,(F)(P*1);a3:I	H,$52;Y	a4;D-52(H),P;D	28(J),X;A(X)(F*1),X;A	P,P;A	X,(F)(P*1);a4:I	H,$56;Y	a5;D-56(H),P;D	32(J),X;A(X)(F*1),X;A	P,P;A	X,(F)(P*1);a5:
B	C,m+0(FP)
A	H,72a;A(S)(F*1),S;D-48(H),P;A	S,(F)(P*1);D-56(H),P;A(P)(F*1),X;I	X,$-1;R	a6;W	S,S;U	aa;a6:D-40(H),X;A(X)(F*1),X;K	X,X;R	a7;W	S,S;U	aa;a7:K	S,S;AG	a8;W	S,S;U	aa;a8:
A	G,l1+12(FP)
A	L,64a;A	P,76a;D-36(H),G;A$8,(F)(G*1);D-48(H),G;A	G,(F)(M*1);B C,(d);N ·gcasmFwdFn17308(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	ad;B	32(G),F;A	72a,H;D-28(H),O;A	C,(F)(O*1);K	C,C;R	a9;W	C,C;U	af;a9:A	C,68a;A	76a,H;A(H)(F*1),F;A	C,J;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn17316(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ad;K	C,C;Y	ab;B	32(F),H;A	72a,M;D-32(M),S;B	F,C
A	l1+12(FP),G
A	64a,L;B	H,F;A	M,H;aa:V$-4,H;A	S,(F)(H*1);A	L,J;A$24179272,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17089(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ad;B	32(F),G;A	72a,H;D-28(H),O;A(O)(G*1),G;U	ac;ab:A	68a,G;W	C,C;ac:A	C,60a;B	F,C;A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn17307(SB)
B	m+0(FP),G
I	40(G),$0;Y	ae;ad:W	C,C
A C,r0+16(FP)
c
ae:A	72a,H;A	60a,C;af:A	H,80(G)
A C,r0+16(FP)
c

TEXT ·Fn1849(SB),$88-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
A	J,F;l	32(C),F;A(F),J;K	H,H;A$9844351,G;u	H,G;A	G,60a;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C;K	C,C;Y	a1
B	m+0(FP),G
B	32(G),F;A	C,H;A(H)(F*1),H;D	20(H),O;A(O)(F*1),O;K	O,O;Y	a0;V$16,H;A	O,M;AA$4,O;V(F)(H*1),O;A	M,H;W	C,C;U	a4;a0:W	C,C;U	a2;a1:W	C,C;a2:
A C,r0+32(FP)
c
a3:Ah	O;B	O,H;A	56a,O;a4:DECQ	H;V$-16,O;Ah	H;U	a6;a5:INCQ	H;V$-16,O;a6:D	8(O),M;A	M,M;T(F)(M*1),M;K	M,M;R	a7;Af	H,H;R	a5;U	a2;a7:A	O,56a;A	C,64a;B	H,72a;A	O,H;A(F)(H*1),J;A	J,68a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C
A	l1+12(FP),J
A	68a,G;A	C,O
B	m+0(FP),C
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C
B	m+0(FP),G
B	32(G),F;K	C,C;R	a8;A	60a,H;U	aa;a8:A	C,H;A(H)(F*1),J;A	60a,H;I	J,H;Y	aa;B	G,C;A	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	a9;B	F,G
A	l2+16(FP),J
A	64a,C;B	H,F;A	60a,H;U	ad;a9:B	F,G;B	H,F;A	60a,H;aa:
A	l2+16(FP),J
A	68a,C;I	J,C;Y	ag;K	J,J;R	ab;A	C,O;T(F)(O*1),O;K	O,O;R	ac;U	ae;ab:A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C;K	C,C;Y	af
B	m+0(FP),C
B	32(C),F;A	68a,C
B	m+0(FP),G
A	l2+16(FP),J
A	60a,H;ac:A	64a,O;K	O,O;u	O,C;ad:B	72a,O;Af	O,O;R	a3;U	a2;ae:
A C,r0+32(FP)
c
af:A	68a,C
A C,r0+32(FP)
c
ag:
A C,r0+32(FP)
c

TEXT ·Fn18507(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18496(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a6;K	C,C;AT	a8;B	32(F),H
A	l2+16(FP),O
D	4(O),M;A(H)(M*1),M;I	M,$2;Y	a0;W	C,C;U	a8;a0:
A	l0+8(FP),J
I	J,$1;R	a3;D	20(O),M;A(M)(H*1),S;K	S,S;R	a1;A$8501600,C;U	a2;a1:I	S,$1;R	a5;A$8873764,C;a2:A$0,(H)(M*1);D	24(O),M;A	C,(H)(M*1);B	F,C;A$1,J
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18495(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a6
A C,r0+24(FP)
c
a3:B	F,C
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18495(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a6
A	l0+8(FP),H
I	H,$7;R	a8;K	C,C;AT	a8;A	C,64a;B	32(F),H
A	l2+16(FP),O
V$24,O;A	O,68a;A(O)(H*1),J;A	J,60a;B	F,C;A$8501600,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C;K	C,C;R	a4
B	m+0(FP),G
B	32(G),G
A	l2+16(FP),F
V$20,F;A$0,(G)(F*1);U	aa;a4:
B	m+0(FP),C
A	60a,J;A$8873764,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	a9
A	l2+16(FP),G
V$20,G;A$4294967294,J;B	J,(H)(G*1);a5:B	F,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$9131175,J;A$1134,G;A$9112936,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$6,J;A$147,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:W	C,C
A C,r0+24(FP)
c
a7:A$-2,C;a8:
A C,r0+24(FP)
c
a9:
A	l2+16(FP),F
V$20,F;A$1,(H)(F*1);B	H,G;aa:A	68a,F;A$0,(G)(F*1);A	64a,C
A C,r0+24(FP)
c

TEXT ·Fn18587(SB),$48-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;I	J,$1033;AG	a5;I	J,$407;AG	a2;I	J,$6;Y	a1;I	J,$28;Y	a0;I	J,$116;R	a6;B	·_consts+1432(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
a0:B	·_consts+1424(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
a1:B	·_consts+1416(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
a2:I	J,$912;Y	a4;D-913(J),F;I	F,$6;y	a6;I	J,$920;Y	a3;I	J,$408;R	a6;B	·_consts+1496(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
a3:B	·_consts+1448(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
a4:B	·_consts+1440(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
a5:I	J,$1034;Y	ac;I	J,$1035;Y	ab;I	J,$1087;Y	aa;I	J,$1088;Y	a9;I	J,$1172;Y	a8;a6:
B	C,m+0(FP)
B C,(d);A J,8a;N ·gcasmFwdFn19057(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;Y	a7;W	C,C
A C,r0+16(FP)
c
a7:
A C,r0+16(FP)
c
a8:B	·_consts+1456(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
a9:B	·_consts+1480(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
aa:B	·_consts+1488(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
ab:B	·_consts+1464(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c
ac:B	·_consts+1472(SB),F;A(F)(G*1),C
A C,r0+16(FP)
c

TEXT ·Fn18698(SB),$80-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
B	32(C),F;A	80(C),H;A	H,56a;D-80(H),M;A	M,80(C);V$-52,H;A	H,68a;A$0,(F)(H*1);A	G,O;A$9323131,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18620(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;A	C,64a
A	l2+16(FP),J
K	J,J;R	a0;B	32(F),G;W	H,H;U	a1;a0:B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C
B	m+0(FP),G
B	32(G),F
A	l2+16(FP),J
B	F,G;A	C,H;A	64a,C
B	m+0(FP),F
a1:A	56a,O;D-48(O),M;D-32(O),S;A$-1,(G)(S*1);D-36(O),S;A	H,(G)(S*1);D-40(O),H;A	J,(G)(H*1);D-44(O),H;A$4,(G)(H*1);A	M,H;A$8687675,(G)(H*1);D-72(O),H;D-56(O),S;A$0,(G)(S*1);D-64(O),L;B$0,(G)(L*1);A	H,H;B$0,(G)(H*1);A(G)(S*1),H;D-12(O),S;A	H,(G)(S*1);B(G)(L*1),H;D-20(O),S;B	H,(G)(S*1);D-72(O),H;B(H)(G*1),H;D-28(O),S;B	H,(G)(S*1);K	C,C;Y	a5;A	M,60a;A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn18609(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a7;K	C,C;AG	a2;A	64a,C;B	G,F;U	a5;a2:B	G,C;A	64a,J;A	60a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18629(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;AG	a3;A	64a,C;U	a5;a3:A	56a,G;V$-52,G;B	F,C;A	64a,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18614(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;AG	a4;A	64a,C;U	a5;a4:B	32(F),H;A	68a,M;A(M)(H*1),J;B	F,C
A	l3+20(FP),G
A	l4+24(FP),O
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18595(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;I	C,$1;Y	a6;A	64a,C;a5:A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn18622(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),G;A	68a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn18570(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;A$9131902,J;A$122,G;A$8413997,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;A$15,J;A$786691,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a7;W	C,C;U	a9;a6:B	F,C;A	64a,J;B C,(d);A J,8a;N ·gcasmFwdFn18622(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:W	C,C
A C,r0+32(FP)
c
a8:B	32(G),F;A	68a,J;A(J)(F*1),F;A	F,C;B	G,F;a9:A	56a,G;A	G,80(F)
A C,r0+32(FP)
c

TEXT ·Fn18856(SB),$64-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	G,G;R	a0;W	C,C;U	ad;a0:B	32(C),F;D	20(J),H;A(F)(H*1),H;K	H,H;R	a1;W	C,C;U	ad;a1:D	16(J),H;A(H)(F*1),M;D	12(J),S;A(S)(F*1),S;r	S,M;I	G,M;y	a2;W	C,C;U	ad;a2:A	J,M;A(M)(F*1),L;K	L,L;Y	a4;A	L,P;A(P)(F*1),P;A	P,X;r	S,P;I	G,P;y	a4
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,44a;B	M,48a;I	G,X;As	G,X;D(X)(X*1),G;I	G,$256;A$256,F;Aj	F,G;K	X,X;A$-1,F;AV	F,G;A	L,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn17402(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ae;K	C,C;R	a3;W	C,C;U	ad;a3:B	32(F),F
A	l1+12(FP),G
A	l0+8(FP),J
A	44a,H
A	l2+16(FP),O
B	48a,M;a4:K	O,O;R	a5;A$1,C;U	ad;a5:D	4(J),S;A(F)(S*1),S;K	S,S;R	a7;A(F)(M*1),M;K	M,M;R	a6;W	H,H;U	ac;a6:V$4,M;A(F)(M*1),M;K	M,M;R	a8;W	H,H;U	ac;a7:A	S,M;a8:D	24(J),S;T(F)(S*1),L;AI$0,L;AJ	a9;A(F)(H*1),H;V$8,J;V	M,H;r(F)(J*1),H;U	aa;a9:V$8,J;A(F)(J*1),J;D(M)(J*1),H;aa:A	O,J;A	H,(F)(J*1);T(F)(S*1),J;AI$0,J;AD	ab;A$1,C;U	ad;ab:r	G,H;ac:A	O,G;A	H,(F)(G*1);A$1,C;ad:
A C,r0+24(FP)
c
ae:W	C,C
A C,r0+24(FP)
c

TEXT ·Fn18958(SB),$80-12
Q
B m+0(FP),C
E l0+8(FP),J
AQ	AL,(C);K	J,J;Y	a3
B	C,m+0(FP)
A	J,l0+8(FP)
B	32(C),F;D	36(J),H;T(F)(H*1),M;AE$2,M;s	R8B,(F)(H*1);D	20(J),H;A(H)(F*1),J;A$9131519,G;A$295,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F
A	l0+8(FP),H
D	4(H),O;A(O)(F*1),J;K	J,J;Y	a0;D	24(J),O;A$11659,(F)(O*1);a0:A$11660,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn19451(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F
A	l0+8(FP),H
D	8(H),O;A(O)(F*1),J;K	J,J;Y	a1;D	24(J),O;A$11661,(F)(O*1);a1:A$11662,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn19451(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G
A	l0+8(FP),F
V$12,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn19031(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),G
A	l0+8(FP),F
V$16,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn19031(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F
A	l0+8(FP),H
D	28(H),M;A(M)(F*1),S;K	S,S;Y	a2;A	M,68a;A$12,G;W	J,J;U	a6;a2:V$24,H;A(F)(H*1),J;A$9131519,G;A$305,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a4
A	l0+8(FP),J
A$9131519,G;A$306,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;a3:
c
a4:
c
a5:A	64a,G;V$20,G;A	H,J
A	l0+8(FP),H
a6:A	G,64a;A	J,56a;V$24,H;A(F)(H*1),H;A	H,52a;D(G)(H*1),H;D-12(H),H;A	H,H;A(H)(F*1),J;A$9131519,G;A$282,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB);A	52a,F;A	64a,H;D(H)(F*1),M
B	m+0(FP),C
I	40(C),$0;R	a4;A	M,60a;B	32(C),M;D(H)(F*1),F;D-8(F),F;A	F,F;A(F)(M*1),J;A$9131519,G;A$283,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F;A	60a,H;A	H,H;A(H)(F*1),J;K	J,J;Y	a7;D	24(J),H;A$11657,(F)(H*1);a7:A$11658,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn19451(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F;A	56a,H;t	H;A	68a,M;A(M)(F*1),S;I	S,H;AF	a5
A	l0+8(FP),H
U	a2

TEXT ·Fn19072(SB),$72-20
Q
B m+0(FP),C
E l0+8(FP),J
AQ	AL,(C);K	J,J;Y	a9;B	32(C),G;D	20(J),F;T(G)(F*1),G;AI$0,G;AJ	a8
B	C,m+0(FP)
A	J,l0+8(FP)
A	F,60a;B C,(d);N ·gcasmFwdFn17015(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a6;K	C,C;Y	a5;A	C,56a;B	32(G),F;A	60a,M;A(M)(F*1),M;D	20(C),S;AE$13,M;A	M,(F)(S*1)
A	l0+8(FP),M
D	12(M),S;A(S)(F*1),L;K	L,L;AT	a0;A	S,60a;V$16,M;A(M)(F*1),J;B	G,C;A	L,G;A$9133958,O;A$37,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn18843(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),H;A	56a,J;D	16(J),M;A	C,(H)(M*1);K	C,C;Y	a2;A	60a,M;A(M)(H*1),L;A	J,C;B	F,G
A	l0+8(FP),M
B	H,F;a0:D	12(C),H;A	L,(F)(H*1);D	8(M),H;A(F)(H*1),H;D	8(C),S;A	H,(F)(S*1);D	4(M),H;A(H)(F*1),J;K	J,J;Y	a1;B	G,C;A$9133958,G;A$43,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18840(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),H;A	56a,J;D	4(J),M;A	C,(H)(M*1);K	C,C;Y	a2;A	J,C;B	F,G
A	l0+8(FP),M
B	H,F;a1:A	M,H;A(F)(H*1),J;K	J,J;Y	a4;B	G,C;A$9133958,G;A$46,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18840(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),G;A	56a,J;A	J,H;A	C,(G)(H*1);K	C,C;R	a3;a2:B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn17014(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;U	a9;a3:A	J,C
A C,r0+16(FP)
c
a4:
A C,r0+16(FP)
c
a5:B	G,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$9133958,J;A$29,G;A$8688420,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$8,J;A$524301,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:W	C,C
A C,r0+16(FP)
c
a7:W	C,C
A C,r0+16(FP)
c
a8:A	J,C
A C,r0+16(FP)
c
a9:W	C,C
A C,r0+16(FP)
c

TEXT ·Fn19278(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),F;A	96(C),M;A	F,S;r	M,F;I	F,$65536;AC	a0;N Hp9(SB);U	ad;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
D-32(S),G;A	G,80(C);B C,(d);N ·gcasmFwdFn19274(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a8;K	C,C;Y	a1;I	C,$27910808;R	a5;a1:B	G,C
A	l0+8(FP),J
A$5,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18739(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a2;W	C,C;U	aa;a2:B	32(F),S;D	12(C),L;A(L)(S*1),J;K	J,J;Y	a3;B	F,C;A$1,G
A	l1+12(FP),O
A	l2+16(FP),H
A	l3+20(FP),M
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn18979(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a8;U	aa;a3:
A	l0+8(FP),J
A	C,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn19279(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a4;W	C,C;U	aa;a4:A	C,J
A	l1+12(FP),G
A	l2+16(FP),O
A	l3+20(FP),H
W	M,M;A	M,S;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;N ·gcasmFwdFn19266(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a8;U	aa;a5:
A	l2+16(FP),H
K	H,H;AZ	a7;B	32(G),O;D	4(C),M;A(M)(O*1),O;K	O,O;Y	a6;B	64(G),M;E	O,O;k	M,O;y	ac;B	56(G),M;z$4,O;B(M)(O*1),C;B	8(M)(O*1),F;B	Ty6(SB),J;k	C,J;R	ab;B(F),O;B	G,C
A	l1+12(FP),J
A	H,G;j$-40;N	O;j$40
B	m+0(FP),H
I	40(H),$0;R	a8;B	H,F;U	aa;a6:B	G,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9134113,J;A$370,G;A$8429725,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$36,J;A$101,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;A$-1,C;U	aa;a7:B	G,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9134113,J;A$365,G;A$8429725,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$36,J;A$105,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	C,C
A C,r0+24(FP)
c
a9:A$-1,C;aa:V$32,80(F)
A C,r0+24(FP)
c
ab:B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:U	ad

TEXT ·Fn19282(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),F;A	96(C),M;A	F,S;r	M,F;I	F,$65536;AC	a0;N Hp9(SB);U	ad;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
D-32(S),G;A	G,80(C);B C,(d);N ·gcasmFwdFn19274(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a8;K	C,C;Y	a1;I	C,$27910808;R	a5;a1:B	G,C
A	l0+8(FP),J
A$5,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18739(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a2;W	C,C;U	aa;a2:B	32(F),S;D	12(C),L;A(L)(S*1),J;K	J,J;Y	a3;B	F,C;W	G,G
A	l1+12(FP),O
A	l2+16(FP),H
A	l3+20(FP),M
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn18979(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a8;U	aa;a3:
A	l0+8(FP),J
A	C,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn19283(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a4;W	C,C;U	aa;a4:A	C,J
A	l1+12(FP),G
A	l2+16(FP),O
A	l3+20(FP),H
W	M,M;A	M,S;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;N ·gcasmFwdFn19266(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a8;U	aa;a5:
A	l2+16(FP),H
K	H,H;AZ	a7;B	32(G),O;D	4(C),M;A(M)(O*1),O;K	O,O;Y	a6;B	64(G),M;E	O,O;k	M,O;y	ac;B	56(G),M;z$4,O;B(M)(O*1),C;B	8(M)(O*1),F;B	Ty6(SB),J;k	C,J;R	ab;B(F),O;B	G,C
A	l1+12(FP),J
A	H,G;j$-40;N	O;j$40
B	m+0(FP),H
I	40(H),$0;R	a8;B	H,F;U	aa;a6:B	G,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9134113,J;A$413,G;A$8429744,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$36,J;A$101,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;A$-1,C;U	aa;a7:B	G,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9134113,J;A$408,G;A$8429744,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$36,J;A$105,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	C,C
A C,r0+24(FP)
c
a9:A$-1,C;aa:V$32,80(F)
A C,r0+24(FP)
c
ab:B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:U	ad

TEXT ·Fn19298(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;D	20(J),H;A(H)(F*1),H;D	4(J),M;A(M)(F*1),S;r	S,H;I	O,H;AF	a5;A	J,H;A(H)(F*1),L;K	L,L;Y	a4;K	O,O;Y	a3
A	G,l1+12(FP)
A	M,52a;B	H,56a;D	24(J),P;A(F)(P*1),F;I	F,S;y	a0;D(S)(L*1),F;I	G,F;Y	a2;a0:
A	O,l2+16(FP)
A	O,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn19297(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a6;K	C,C;Y	a1;B	32(F),H;B	H,64a;B	56a,M;A(M)(H*1),J;A	52a,M;V(H)(M*1),J;B	F,C
A	l1+12(FP),G
A	l2+16(FP),O
B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	52a,F
A	l2+16(FP),H
B	64a,M;V	H,(M)(F*1);U	a3;a1:W	C,C
A C,r0+24(FP)
c
a2:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$9127656,J;A$320,G;A$9076581,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$36,J;A$786691,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;W	C,C
A C,r0+24(FP)
c
a3:A$1,C
A C,r0+24(FP)
c
a4:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$9127656,J;A$306,G;A$9076581,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$36,J;A$786691,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;W	C,C
A C,r0+24(FP)
c
a5:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$9127656,J;A$301,G;A$9076581,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$36,J;A$106,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:W	C,C
A C,r0+24(FP)
c
a7:W	C,C
A C,r0+24(FP)
c

TEXT ·Fn1943(SB),$128-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	80(C),S;D-16(S),X;A	X,80(C);D	4(J),Z;A(Z)(F*1),Z;D	16(J),f;A(f)(F*1),f;AK	f;q	O,f;D(Z)(f*4),Z;A	Z,Z;A(Z)(F*1),Z;I	Z,$-1;Y	a0
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	S,108a;A	X,112a;U	a2;a0:W	G,G;a1:A	S,80(C);A	G,C
A C,r0+24(FP)
c
a2:A	J,f;AA$5,Z;V(F)(f*1),Z;D	12(Z),f;A(f)(F*1),f;I	f,O;R	a6;A	Z,116a;D	8(Z),f;T(f)(F*1),f;I	f,$8;R	a5;A	Z,f;A(f)(F*1),f;D	16(f),H;A(F)(H*1),H;B	·_consts+128(SB),M;A(M)(F*1),M;I	M,H;Y	a9;D	16(M),L;T(F)(L*1),L;AI$0,L;AJ	a4;D	312(H),L;A(L)(F*1),L;K	L,L;R	a3;W	P,P;U	ae;a3:D	328(H),P;A(P)(F*1),P;AK	L;U	ag;a4:A	H,L;U	ac;a5:A	Z,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13691(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a7;B	32(F),X;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	108a,S;A	116a,Z;B	X,F;A	112a,X;a6:V$28,Z;A(Z)(F*1),Z;I	Z,$-1;R	a2;U	a0;a7:B	F,C;A	108a,S;A	116a,G;U	a1;a8:W	C,C
A C,r0+24(FP)
c
a9:D	8(G),M;T(M)(F*1),M;I	M,$8;R	a6;A	G,M;A(M)(F*1),M;V$16,M;A(F)(M*1),M;I	M,H;R	a6;A$0,56a;A	f,J;W	O,O;A$6,M;A	X,S;A$1,L;A	G,P;A	H,G;A$8571510,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;A P,36a;A 56a,X;A X,40a;N ·gcasmFwdFn13433(SB);E 48a,C
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F;A	108a,X;D-8(X),Z;T(Z)(F*1),Z;I	Z,$2;R	aa
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	X,S;A	112a,X;A	116a,Z;U	a6;aa:I	Z,$3;Y	ab;A	112a,J;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	108a,S;A	112a,X;A	116a,Z;U	a6;ab:A	X,S;A	116a,G;U	a1;ac:V$8,H;A(H)(F*1),H;I	H,M;AR	R11B;T	R11B,P;Y	ad;K	H,H;R	ac;ad:A	L,H;ae:K	P,P;R	a9;U	a5;af:V$4,P;AK	L;A	108a,S;ag:A	P,S;A(F)(S*1),S;I	S,M;AR	R9B;T	R9B,S;Y	ah;K	L,L;R	af;A	H,L;A	S,P;A	108a,S;U	ad;ah:A	H,L;A	S,P;A	108a,S;U	ad

TEXT ·Fn19525(SB),$88-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	80(C),O;A	O,64a;D-32(O),H;A	H,68a;A	H,80(C);D-12(O),H;A$9844351,(F)(H*1);D-16(O),H;A$4,(F)(H*1);V$-16,O;A$9613464,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17237(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a9;K	C,C;AG	a0;W	C,C;U	ab;a0:B	32(F),H
A	l1+12(FP),O
A	O,O;B	O,72a;A(O)(H*1),G;B	F,C
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn17011(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;K	C,C;AG	a1;W	C,C;U	ab;a1:B	32(F),H
A	l2+16(FP),M
K	M,M;Y	a3;A	64a,M;V$-28,M;A$9844351,(H)(M*1);A	68a,O;A	O,M;A$4,(H)(M*1);B	F,C
A	l0+8(FP),J
A$9361630,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17237(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a9;K	C,C;AG	a2;W	C,C;U	ab;a2:B	32(F),H;a3:B	72a,G;A(H)(G*1),J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn19065(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a9;K	C,C;Y	a5;A	64a,O;D-8(O),F;V$-4,O;A	C,J;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn19074(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a9;K	C,C;R	a4;B	F,G;U	a5;a4:B	32(F),G;A	64a,H;V$-4,H;A(H)(G*1),J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn18383(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a9;K	C,C;Y	a5;B	32(G),S;D	84(C),L;A(L)(S*1),S;K	S,S;R	a8;a5:B	G,C
A	l0+8(FP),J
A$9843598,G;A$1,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17210(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a9;I	C,$1;AR	SIB;T	SIB,H
A	l2+16(FP),G
K	G,G;R	a6;A	H,C;U	ab;a6:I	C,$1;Y	a7;A	H,C;U	ab;a7:B	F,C
A	l0+8(FP),J
A$8,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn19526(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a9;U	ab;a8:B	64(G),L;E	S,S;k	L,S;y	ad;B	56(G),L;z$4,S;B(L)(S*1),C;B	8(L)(S*1),F;B	Ty2(SB),J;k	C,J;R	ac;B(F),S;B	G,C
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),O
A$8,H;W	M,M;j$-32;N	S;j$32
B	m+0(FP),S
I	40(S),$0;Y	aa;a9:W	C,C
A C,r0+24(FP)
c
aa:B	S,F;ab:A	64a,G;A	G,80(F)
A C,r0+24(FP)
c
ac:B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);AP	C,C

TEXT ·Fn1971(SB),$96-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	J,H;A(H)(F*1),J;A	G,G;A	80(C),H;A	H,56a;V$-16,H;A(G)(F*1),G;A	G,72a;A	H,80(C);B C,(d);A J,8a;N ·gcasmFwdFn1939(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a0;A	C,68a;B	32(G),F;A	72a,H;D	8(H),M;A(M)(F*1),M;K	M,M;Y	a1;A	M,64a;A	H,H;A(H)(F*1),H;A	H,60a;A	H,J;U	a3;a0:W	C,C
A C,r0+16(FP)
c
a1:A	56a,F;A	F,80(G);B	G,C;A$1,J;A$4,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11470(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a0;B	32(F),G;A	C,F;A	68a,J;A	J,(G)(F*1)
A C,r0+16(FP)
c
a2:A	S,M;a3:D	8(H),S;A	S,S;T(F)(S*1),S;K	S,S;Y	a6;A	H,80a;A	56a,O;V$-4,O;A	C,J;B	G,C;A	H,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn1954(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a0;B	32(F),H;A	56a,O;D-4(O),M;A(M)(H*1),J;K	C,C;Y	a4;D	24(J),M;T(M)(H*1),S;K	S,S;Y	a4;A	J,76a;A	M,84a;V$16,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;B	32(C),H;A	84a,F;A$0,(H)(F*1);B	C,F;A	76a,J;A	56a,O;a4:A	80a,M;D	16(M),S;A	S,S;A(S)(H*1),S;D	20(M),L;A	L,L;A(L)(H*1),L;D	24(M),P;A	P,P;A(P)(H*1),P;D	24(J),X;A	P,(H)(X*1);D	20(J),X;A	L,(H)(X*1);D	16(J),L;A	S,(H)(L*1);K$65280,P;R	a5;A	68a,C;B	F,G;A	60a,J;B	H,F;A	M,H;A	64a,M;U	a6;a5:A	S,S;t(H)(S*1);A	68a,C;B	F,G;A	60a,J;B	H,F;A	M,H;A	64a,M;a6:V$32,H;A	M,S;AA$5,M;V	J,M;I	H,M;AD	a2;U	a1

TEXT ·Fn19810(SB),$112-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	F,64a;D-16(F),H;B	32(C),M;A	H,80(C);K	G,G;A$0,S;u	J,S;K	S,S;Y	a0;A	J,S;A(S)(M*1),S;K	S,S;Y	a3;A	G,L;A	S,P;A(M)(P*1),X;A(L)(M*1),Z;K	X,X;AT	a3
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,76a;A	S,84a;B	L,96a;A	Z,68a;B	P,88a;A	X,60a;W	O,O;U	a5;a0:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;A$9120913,J;A$122,G;A$8635682,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;A$11,J;A$786690,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a1;W	C,C;U	a2;a1:W	C,C
A C,r0+16(FP)
c
a2:A	64a,G;A	G,80(F)
A C,r0+16(FP)
c
a3:B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn19809(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a1;U	a2;a4:B	96a,L;A	H,O;A	76a,H;a5:K	O,O;AC	a6;W	f,f;U	a8;a6:A(M)(P*1),f;I	f,O;AG	a7;W	f,f;U	a8;a7:D	4(S),f;A(M)(f*1),f;D(f)(O*4),f;A	f,f;A(M)(f*1),f;a8:A	f,f;A(M)(f*1),f;D	12(f),H;A(M)(H*1),H;A	H,72a;D	12(Z),L;A(M)(L*1),L;r	L,H;K	H,H;R	aa;A	72a,H;K	H,H;R	a9;W	H,H;U	aa;a9:A	O,80a;D	16(f),F;A(M)(F*1),J;D	16(Z),F;A(M)(F*1),G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37983(SB);E 24a,C
B	m+0(FP),F
B	32(F),M
A	l1+12(FP),G
A	64a,F
A	l0+8(FP),J
A	80a,O;A	84a,S;B	88a,P;A	60a,X;A	68a,Z;A	C,H
B	m+0(FP),C
aa:K	H,H;Y	ab;D	1(O),H;I	X,H;R	a4;U	a3;ab:I	O,$-1;Y	a3;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;A$9120913,J;A$126,G;A$8635682,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),G;B	96a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn19065(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a1;A	C,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn19057(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F;A	76a,H;A	H,M;A	C,(F)(M*1);B	G,C;A$11,J;A$140,G;A$8607885,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a1;W	C,C;U	a2

TEXT ·Fn19813(SB),$112-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
A	80(C),F;A	F,76a;D-16(F),S;B	32(C),L;A	S,80(C);K	J,J;Y	a1;A	J,P;A(P)(L*1),L;K	L,L;Y	a5
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
A	S,84a;A	L,92a;A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn19055(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a2;K	C,C;Y	a4;B	32(G),F;A	92a,S;A	S,L;A(L)(F*1),P;K	P,P;AT	a0;A	C,80a;B	L,96a;A	P,72a;W	J,J;U	a7;a0:B	G,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	l4+24(FP),M
U	a5;a1:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A$9120913,J;A$194,G;A$9313398,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A$11,J;A$786690,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;W	C,C;U	a3;a2:W	C,C
A C,r0+32(FP)
c
a3:A	76a,G;A	G,80(F)
A C,r0+32(FP)
c
a4:B	G,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A$9120913,J;A$198,G;A$9313398,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a2
A	l1+12(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn19057(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F;A	84a,H;A	H,M;A	C,(F)(M*1);B	G,C;A$11,J;A$140,G;A$8607885,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;W	C,C;U	a3;a5:B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn19812(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a2;U	a3;a6:A	X,J;a7:K	J,J;AC	a8;W	X,X;U	aa;a8:A(F)(L*1),X;I	X,J;AG	a9;W	X,X;U	aa;a9:D	4(S),X;A(F)(X*1),X;D(X)(J*4),X;A	X,X;A(F)(X*1),X;aa:A	X,X;A(F)(X*1),X;D	12(X),Z;A(F)(Z*1),O;D	12(C),Z;A(F)(Z*1),Z;A	O,f;r	Z,f;K	f,f;R	ac;K	O,O;R	ab;W	f,f;U	ac;ab:A	J,88a;D	16(X),H;A(F)(H*1),J;D	16(C),H;A(F)(H*1),F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37983(SB);E 24a,C
B	m+0(FP),F
B	32(F),H;B	F,G;A	88a,J;A	92a,S;B	96a,L;A	72a,P;B	H,F;A	C,f;A	80a,C;ac:K	f,f;Y	ad;D	1(J),X;I	P,X;R	a6;B	G,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	l4+24(FP),M
U	a5;ad:I	J,$-1;R	a4;B	G,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	l4+24(FP),M
U	a5

TEXT ·Fn20035(SB),$72-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),F;A	96(C),M;A	F,S;r	M,F;I	F,$65536;AZ	a0
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
B	32(C),F;D-32(S),M;A	M,80(C);B	·_consts+1504(SB),M;B	·_consts+1512(SB),S;B	·_consts+1520(SB),L;B	·_consts+1528(SB),P;B	·_consts+1536(SB),X;B	·_consts+1544(SB),Z;B	·_consts+1552(SB),f;B	·_consts+1560(SB),O;B	·_consts+1568(SB),J;B	·_consts+1576(SB),H;A(M)(F*1),M;A(F)(S*1),S;A(F)(L*1),L;A(F)(P*1),P;A(F)(X*1),X;A(F)(Z*1),Z;A(F)(f*1),f;A(F)(O*1),O;A(F)(J*1),J;A(F)(H*1),H;U	a3;a0:N Hp9(SB);a1:AP	C,C;U	a1;a2:D	4(G),C;A	C,C;A(F)(C*1),M;B	·_consts+1504(SB),C;A	M,(F)(C*1);V$8,G;a3:A	G,C;A(C)(F*1),C;I	C,$43;AG	a8;I	C,$40;AG	a5;K	C,C;Y	a4;I	C,$40;R	ae;K	M,M;R	ae;U	a2;a4:
A	l1+12(FP),G
W	C,C;W	J,J;U	ag;a5:I	C,$41;R	a6;K	S,S;R	ae;D	4(G),C;A	C,C;A(F)(C*1),S;B	·_consts+1512(SB),C;A	S,(F)(C*1);V$8,G;U	a3;a6:I	C,$42;R	a7;K	L,L;R	ae;D	4(G),C;A	C,C;A(F)(C*1),L;B	·_consts+1520(SB),C;A	L,(F)(C*1);V$8,G;U	a3;a7:K	P,P;R	ae;D	4(G),C;A	C,C;A(F)(C*1),P;B	·_consts+1528(SB),C;A	P,(F)(C*1);V$8,G;U	a3;a8:I	C,$46;AG	ab;I	C,$44;R	a9;K	O,O;R	ae;D	4(G),C;A	C,C;A(F)(C*1),O;B	·_consts+1560(SB),C;A	O,(F)(C*1);V$8,G;U	a3;a9:I	C,$45;R	aa;K	J,J;R	ae;D	4(G),C;A	C,C;A(F)(C*1),J;B	·_consts+1568(SB),C;A	J,(F)(C*1);V$8,G;U	a3;aa:K	H,H;R	ae;D	4(G),C;A	C,C;A(F)(C*1),H;B	·_consts+1576(SB),C;A	H,(F)(C*1);U	ae;ab:I	C,$48;R	ac;K	Z,Z;R	ae;D	4(G),C;A	C,C;A(F)(C*1),Z;B	·_consts+1544(SB),C;A	Z,(F)(C*1);V$8,G;U	a3;ac:I	C,$49;R	ad;K	X,X;R	ae;D	4(G),C;A	C,C;A(F)(C*1),X;B	·_consts+1536(SB),C;A	X,(F)(C*1);V$8,G;U	a3;ad:I	C,$50;R	ae;K	f,f;R	ae;D	4(G),C;A	C,C;A(F)(C*1),f;B	·_consts+1552(SB),C;A	f,(F)(C*1);V$8,G;U	a3;ae:V$8,G;U	a3;af:D	4(G),H;A	H,H;A(F)(H*1),J;V$8,G;ag:A	G,H;A(H)(F*1),H;K	H,H;Y	ai;I	H,$2;Y	af;I	H,$4;R	ah;D	4(G),H;A	H,H;A(F)(H*1),C;ah:V$8,G;U	ag;ai:K	C,C;R	aj
B	m+0(FP),G
W	C,C;U	at;aj:A	J,52a;A	C,44a
B	m+0(FP),C
B C,(d);N ·gcasmFwdFn22815(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	ar;B	32(G),F
A	l3+20(FP),H
A	H,H;B	H,56a;A	C,(F)(H*1);K	C,C;R	ak;W	C,C;U	aq;ak:B	G,C;B C,(d);N ·gcasmFwdFn20054(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	ar;B	32(G),H;B	56a,O;A(H)(O*1),H;K	C,C;Y	ap;B	64(G),M;A	44a,S;E	S,S;k	M,S;y	av;B	56(G),M;z$4,S;B(M)(S*1),L;B	8(M)(S*1),F;B	Ty3(SB),J;k	L,J;R	au;A	C,48a;A	H,40a;B(F),H;B	G,C
A	l0+8(FP),J
j$-16;N	H;j$16
B	m+0(FP),G
I	40(G),$0;R	ar;B	32(G),F;A	40a,J;K	J,J;Y	al;V$4,J;A	C,(F)(J*1);al:B	56a,J;A(F)(J*1),H;K	H,H;Y	am;A	H,H
A	l0+8(FP),O
A	O,(F)(H*1);am:A(F)(J*1),H;K	H,H;Y	an;V$8,H;A	48a,O;A	O,(F)(H*1);an:A(F)(J*1),J;K	J,J;Y	ao;V$12,J;A	52a,H;A	H,(F)(J*1);ao:
A	l2+16(FP),J
A	J,J;A$24364016,(F)(J*1);A$1,C;U	at;ap:A	H,C;aq:A	C,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn22816(SB)
B	m+0(FP),G
I	40(G),$0;Y	as;ar:W	C,C
A C,r0+24(FP)
c
as:B	32(G),F;B	56a,J;A$0,(F)(J*1);W	C,C;at:V$32,80(G)
A C,r0+24(FP)
c
au:B	L,C;B	Ty1(SB),G;N	Tsig(SB);av:N	Tbnd(SB);AP	C,C

TEXT ·Fn20159(SB),$0-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),C;D	15(J),F;T(F)(C*1),H;T	CL,O;V	O,H;s	SIB,(C)(F*1);A	G,F;w$8,G;w$8,H;A	H,O;AE	G,H;K	H,H;Y	a0;T	CL,G;V	O,G;D	14(J),H;T(H)(C*1),O;V	O,G;s	CL,(C)(H*1);A	F,H;w$16,F;w$8,G;A	G,O;AE	F,G;K	G,G;Y	a0;T	DL,G;V	O,G;D	13(J),F;T(F)(C*1),O;V	O,G;s	CL,(C)(F*1);w$24,H;w$8,G;A	G,F;AE	H,G;K	G,G;Y	a0;D(H)(F*1),G;D	12(J),F;T(F)(C*1),H;V	H,G;s	CL,(C)(F*1);w$8,G;K	G,G;Y	a0;D	11(J),G;T(G)(C*1),F;t	F;s	DL,(C)(G*1);w$8,F;K	F,F;Y	a0;D	10(J),G;T(G)(C*1),F;t	F;s	DL,(C)(G*1);w$8,F;K	F,F;Y	a0;D	9(J),G;T(G)(C*1),F;t	F;s	DL,(C)(G*1);w$8,F;K	F,F;Y	a0;D	8(J),G;T(G)(C*1),F;t	F;s	DL,(C)(G*1);a0:
c

TEXT ·Fn20218(SB),$64-44
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
E l6+32(FP),L
A	80(C),P;A	96(C),X;A	P,Z;r	X,P;I	P,$65536;AC	a0;N Hp9(SB);U	ac;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	S,l5+28(FP)
B	32(C),P;D-32(Z),X;A	X,80(C);D	788(J),X;B$0,(P)(X*1);D	80(J),X;T(P)(X*1),Z;q$253,Z;V	L,L;AE	L,Z;s	R13B,(P)(X*1);K	H,H;Y	a4
A	G,l1+12(FP)
A	O,l2+16(FP)
D	64(J),F;A(F)(P*1),L;I	L,M;Y	a2;D-16(M),L;I	L,$-16;y	a1;A	M,(P)(F*1);U	a2;a1:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9134324,J;A$120,G;A$8499742,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$57,J;A$109,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;W	C,C;U	a9;a2:A	H,G;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn20546(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a3;W	C,C;U	a9;a3:B	32(F),P
A	l0+8(FP),J
D	776(J),H;A$1,(P)(H*1);B	F,C
A	l1+12(FP),G
A	l2+16(FP),O
A	l5+28(FP),S
a4:K	G,G;Y	a7;D	60(J),H;A(P)(H*1),H;I	H,O;R	a6;D	112(J),H;A(P)(H*1),H;l	P,H;E(H),H;B	64(C),M;k	M,H;y	ab;B	56(C),M;z$4,H;B(M)(H*1),L;B	8(M)(H*1),F;B	Ty8(SB),H;k	L,H;R	aa;B(F),H;j$-32;N	H;j$32
B	m+0(FP),H
I	40(H),$0;R	a8;K	C,C;R	a5;B	H,F;W	C,C;U	a9;a5:B	H,C
A	l0+8(FP),J
A	l5+28(FP),S
U	a7;a6:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9134324,J;A$131,G;A$8499742,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$57,J;A$105,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;W	C,C;U	a9;a7:A	S,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn20229(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	C,C
A C,r0+40(FP)
c
a9:V$32,80(F)
A C,r0+40(FP)
c
aa:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:U	ac

TEXT ·Fn20300(SB),$64-44
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
E l6+32(FP),L
A	80(C),P;A	96(C),X;A	P,Z;r	X,P;I	P,$65536;AZ	a6
B	C,m+0(FP)
A	J,l0+8(FP)
A	S,l5+28(FP)
B	32(C),P;D-32(Z),X;A	X,80(C);D	80(J),X;T(X)(P*1),Z;q$253,Z;D(L)(L*1),f;AE	Z,f;s	R15B,(P)(X*1);K	H,H;Y	a0
A	G,l1+12(FP)
A	O,l2+16(FP)
A	L,l6+32(FP)
A	H,G;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn20546(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;Y	a5;B	32(F),P;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	l5+28(FP),S
A	l6+32(FP),L
a0:K	G,G;Y	aa;D	60(J),H;A(P)(H*1),H;I	H,O;R	a4;K	L,L;R	a1;B	·_consts+1584(SB),H;A(P)(H*1),H;K	H,H;R	ac;a1:A	O,H;w$1,H;D(H)(G*1),M;K	H,H;Y	a3;I	H,$1;Y	a2;W	F,F;W	L,L;U	ak;a2:W	F,F;W	H,H;U	ah;a3:W	F,F;U	ab;a4:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9122595,J;A$91,G;A$8498952,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$57,J;A$105,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;W	C,C;U	a9;a5:W	C,C;U	a9;a6:N Hp9(SB);a7:AP	C,C;U	a7;a8:W	C,C
A C,r0+40(FP)
c
a9:V$32,80(F)
A C,r0+40(FP)
c
aa:A	S,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn20307(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;U	a9;ab:K	F,F;Y	ae;ac:D	112(J),H;A(P)(H*1),H;l	P,H;E(H),H;B	64(C),M;k	M,H;y	ag;B	56(C),M;z$4,H;B(M)(H*1),L;B	8(M)(H*1),F;B	Ty8(SB),H;k	L,H;R	af;B(F),H;j$-32;N	H;j$32
B	m+0(FP),H
I	40(H),$0;R	a8;K	C,C;Y	ad;B	H,C
A	l0+8(FP),J
A	l5+28(FP),S
U	aa;ad:B	H,F;W	C,C;U	a9;ae:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9122595,J;A$60,G;A$8671106,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$57,J;A$149,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;W	C,C;U	a9;af:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ag:N	Tbnd(SB);ah:D(G)(F*1),L;A	L,L;T(P)(L*1),L;V	F,M;A	M,M;T(P)(M*1),M;W	M,L;AE	L,H;ai:A	H,F;U	ab;aj:A	X,H;A	S,F
A	l5+28(FP),S
ak:D(G)(F*1),X;A	X,X;T(P)(X*1),X;D(M)(F*1),Z;A	Z,Z;T(P)(Z*1),Z;D(F)(G*1),f;D	1(f),f;A	f,f;T(P)(f*1),f;D(F)(M*1),S;D	1(S),S;A	S,S;T(P)(S*1),S;W	Z,X;AE	X,L;W	S,f;AE	f,L;D	2(F),S;A	H,X;q$-2,H;I	H,S;R	aj;AI$1,O;AD	al
A	l5+28(FP),S
A	L,H;U	ai;al:A	S,F;A	L,H
A	l5+28(FP),S
U	ah

TEXT ·Fn20476(SB),$80-44
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
E l6+32(FP),L
A	80(C),P;A	96(C),X;A	P,Z;r	X,P;I	P,$65536;AC	a0;N Hp9(SB);U	ad;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	S,l5+28(FP)
B	32(C),P;D-32(Z),X;A	X,80(C);D	72(J),X;A$0,(P)(X*1);D	108(J),X;A$0,(P)(X*1);D	80(J),X;A	X,60a;T(X)(P*1),Z;A	Z,f;q$253,Z;V	L,L;AE	Z,L;s	R10B,(P)(X*1);K	H,H;R	a1;AI$2,f;AJ	a2;D	56(J),H;A(H)(P*1),H;V$-2,H;I	H,$2;AF	a2;D	64(J),H;A(H)(P*1),H;K	H,H;Y	a2;B	P,64a;D	32(J),F;A	J,G;A	H,O;A	F,J;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB)
B	m+0(FP),C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	l5+28(FP),S
A	60a,X;B	64a,P;U	a2;a1:A	H,G;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn20546(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a6;K	C,C;Y	a8;B	32(F),P;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	l5+28(FP),S
A	60a,X;a2:K	G,G;Y	a5;D	60(J),H;A(P)(H*1),H;I	H,O;R	a4;D	112(J),H;A(P)(H*1),H;l	P,H;E(H),H;B	64(C),M;k	M,H;y	ac;B	56(C),M;z$4,H;B(M)(H*1),L;B	8(M)(H*1),F;B	Ty8(SB),H;k	L,H;R	ab;B(F),H;j$-32;N	H;j$32
B	m+0(FP),H
I	40(H),$0;R	a6;K	C,C;R	a3;W	G,G;U	a9;a3:B	32(H),F;A	60a,O;T(O)(F*1),M;AE$8,M;s	R8B,(F)(O*1);B	H,C
A	l0+8(FP),J
A	l5+28(FP),S
U	a5;a4:B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$9125554,J;A$100,G;A$8498978,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;A$57,J;A$105,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;W	G,G;U	aa;a5:A	S,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn20536(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:W	C,C
A C,r0+40(FP)
c
a7:K	C,C;AY	CL;T	CL,G;B	F,H;U	a9;a8:B	F,H;W	G,G;a9:B	H,F;aa:V$32,80(F);A	G,C
A C,r0+40(FP)
c
ab:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:U	ad

TEXT ·Fn20602(SB),$80-44
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
E l6+32(FP),L
E l7+36(FP),P
B	32(C),F;I	P,$255;y	a0;W	C,C;U	ab;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	O,l2+16(FP)
A	M,l4+24(FP)
A	S,l5+28(FP)
A	L,l6+32(FP)
B	F,64a;K	S,S;A$0,X;u	L,X;V	M,X;D(P)(X*1),Z;D(P)(X*1),X;D	1(X),X;K	P,P;R	a1
A	G,l1+12(FP)
A	H,l3+20(FP)
A	P,l7+36(FP)
A	Z,60a;A	X,48a;N ·gcasmH219(SB)
A	l7+36(FP),C
K	C,C
A	l1+12(FP),G
B	64a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	l4+24(FP),M
A	l5+28(FP),S
A	l6+32(FP),L
A	C,P;A	48a,X;A	60a,Z
B	m+0(FP),C
a1:Y	ac;B	C,f;A	X,C;B	F,X;W	F,F;DIVL	P;r	F,Z;D	1(Z),F;I	G,F;A	H,C;A$0,H;Aa	G,H;K	H,H;Y	a2;W	C,C;U	ab;a2:K	J,J;R	a6;K	O,O;R	a5;B	f,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;A$9132071,J;A$132,G;A$9077054,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;A$57,J;A$786690,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:W	C,C
A C,r0+40(FP)
c
a4:W	C,C
A C,r0+40(FP)
c
a5:A	O,G;A	F,(X)(G*1);A$1,C
A C,r0+40(FP)
c
a6:A	F,52a;A	Z,60a;D	1(J),H;s	R11B,(X)(H*1);A	J,H;s$1,(X)(H*1);K	M,M;Y	a7;V$2,J;A	C,G;A	M,O;B	f,C;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	52a,F
A	l0+8(FP),J
A	l2+16(FP),O
A	l4+24(FP),M
A	l5+28(FP),S
A	l6+32(FP),L
B	64a,X;A	60a,Z
B	m+0(FP),f
a7:D(M)(J*1),H;D	2(H),H;V	J,M;K	S,S;Y	a8;K	L,L;Y	a8;A	M,56a;B	f,C;A	H,J;A	S,G;A	L,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB)
A	l6+32(FP),F
A	56a,H;D(H)(F*1),H;D	2(H),H;A	52a,F
A	l0+8(FP),J
A	l2+16(FP),O
B	64a,X;A	60a,Z
B	m+0(FP),f
a8:A	H,M;r	J,H;I	H,F;Y	a9;r	H,Z;I	Z,$-1;Y	a9;D	1(Z),O;B	f,C;A	M,J;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB);A	52a,F
A	l2+16(FP),O
B	64a,X;a9:K	O,O;R	aa;A$1,C;U	ab;aa:A	O,G;A	F,(X)(G*1);A$1,C;ab:
A C,r0+40(FP)
c
ac:N	Tdiv(SB);AP	C,C

TEXT ·Fn21386(SB),$128-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
A	80(C),F;A	F,92a;V$-1040,F;A	F,80(C);B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;N ·gcasmFwdFn21387(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a2
A	l3+20(FP),G
I	G,$6;Y	a1;I	G,$16;Y	a0;W	C,C;U	aa;a0:B	F,C
A	l2+16(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn17052(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;B	G,F;W	C,C;U	aa;a1:B	F,C
A	l2+16(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn17014(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;B	G,F;W	C,C;U	aa;a2:B	32(F),L;A	92a,J;D-1028(J),P;A$0,(L)(P*1)
A	l5+28(FP),S
A	S,X;A(X)(L*1),X;K	X,X;R	a3;W	X,X;U	a4;a3:V$4,X;A(X)(L*1),X;a4:D	12(S),Z;A(L)(Z*1),L;K	L,L;R	a5;W	G,G;U	a7;a5:A	C,104a;A	P,116a;A	Z,112a;A	X,96a;D-1024(J),L;A	L,108a;D-1028(J),O;V$16,S;B	F,C;A	L,J;A$1024,G;W	H,H;A$1,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;N ·gcasmFwdFn18942(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a6;B	F,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$9118415,J;A$129,G;A$9366083,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$57,J;A$159,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A	104a,C
B	m+0(FP),F
W	G,G;U	a7;a6:B	32(F),P;A	112a,X;A(X)(P*1),G;A	116a,X;A(X)(P*1),H;B	F,C;A$-1,J;A	108a,O;W	M,M;A	104a,S;A	96a,L;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;N ·gcasmFwdFn19166(SB);E 40a,C
B	m+0(FP),F
I	40(F),$0;R	a8;A	C,88a;B	32(F),H;A	116a,O;A(O)(H*1),G;B	F,C;A	108a,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18832(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A	104a,C
B	m+0(FP),F
A	88a,G;a7:A	G,100a;A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn17071(SB)
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:W	C,C
A C,r0+32(FP)
c
a9:B	G,F;A	100a,C;aa:A	92a,G;A	G,80(F)
A C,r0+32(FP)
c

TEXT ·Fn21583(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
A	J,F;l	32(C),F;A(F),F;A	F,60a;A$48,J;A$9135365,G;A$108,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18827(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a8;A	C,64a;B	32(F),M;A	C,S;B	S,72a;A	60a,L;A	L,(M)(S*1)
A	l0+8(FP),S
D	12(S),L;A(L)(M*1),J;V$16,S;A(S)(M*1),G;D	12(C),O;D	16(C),H;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn20074(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;R	a0;A	64a,J;U	a6;a0:B	32(F),M
A	l0+8(FP),S
D	4(S),L;A(L)(M*1),J;V$8,S;A(S)(M*1),G;A	64a,O;D	4(O),M;D	8(O),H;B	F,C;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn20074(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;R	a1;A	64a,J;U	a6;a1:B	32(F),G
A	l0+8(FP),H
D	36(H),O;A(O)(G*1),J;K	J,J;R	a2;W	C,C;U	a3;a2:A	O,68a;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn17989(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;K	C,C;Y	a4;A	68a,H;A(H)(F*1),H;B	F,G;A	H,C
B	m+0(FP),F
A	l0+8(FP),H
a3:A	64a,J;D	32(J),O;D	32(H),M;D	36(J),S;A	C,(G)(S*1);A	M,M;A(G)(M*1),M;A	O,O;A	M,(G)(O*1);A$1,C;U	a5;a4:A	64a,J
A	l0+8(FP),H
W	C,C;B	F,G
B	m+0(FP),F
a5:K	C,C;R	a9;a6:V$32,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn20067(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),F;A	64a,H;V$12,H;A(H)(F*1),J;A$9135365,G;A$131,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),F;A	64a,M;D	4(M),S;A(S)(F*1),J;V$8,M;A	M,68a;A(M)(F*1),G;A$9135365,O;A$133,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),F;A	64a,J;D	40(J),H;B$0,(F)(H*1);D	32(J),H;B$0,(F)(H*1);D	24(J),H;B$0,(F)(H*1);D	16(J),H;B$0,(F)(H*1);A	68a,H;B$0,(F)(H*1);B	72a,H;B$0,(F)(H*1);A$9135365,G;A$143,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:W	C,C
A C,r0+16(FP)
c
a8:W	C,C
A C,r0+16(FP)
c
a9:D	24(H),F;B(G)(F*1),F;D	24(J),O;B	F,(G)(O*1);D	40(H),F;A(G)(F*1),F;D	40(J),H;A	F,(G)(H*1);A	J,C
A C,r0+16(FP)
c

TEXT ·Fn21592(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
A	J,F;l	32(C),F;A(F),F;A	F,60a;A$48,J;A$9131056,G;A$146,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18827(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a8;A	C,64a;B	32(F),M;A	C,S;B	S,72a;A	60a,L;A	L,(M)(S*1)
A	l0+8(FP),S
D	20(S),L;A(L)(M*1),J;V$24,S;A(S)(M*1),G;D	20(C),O;D	24(C),H;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn20074(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;R	a0;A	64a,J;U	a6;a0:B	32(F),M
A	l0+8(FP),S
D	12(S),L;A(L)(M*1),J;V$16,S;A(S)(M*1),G;A	64a,O;D	12(O),M;D	16(O),H;B	F,C;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn20074(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;R	a1;A	64a,J;U	a6;a1:B	32(F),G
A	l0+8(FP),H
D	8(H),O;A(O)(G*1),J;K	J,J;R	a2;W	C,C;U	a3;a2:A	O,68a;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn17989(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;K	C,C;Y	a4;A	68a,H;A(H)(F*1),H;B	F,G;A	H,C
B	m+0(FP),F
A	l0+8(FP),H
a3:A	64a,J;D	4(J),O;D	4(H),M;D	8(J),S;A	C,(G)(S*1);A	M,M;A(G)(M*1),M;A	O,O;A	M,(G)(O*1);A$1,C;U	a5;a4:A	64a,J
A	l0+8(FP),H
W	C,C;B	F,G
B	m+0(FP),F
a5:K	C,C;R	a9;a6:V$4,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn20067(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),F;A	64a,H;V$20,H;A(H)(F*1),J;A$9131056,G;A$156,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),F;A	64a,M;D	12(M),S;A(S)(F*1),J;V$16,M;A	M,68a;A(M)(F*1),G;A$9131056,O;A$157,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn18831(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),F;A	64a,J;D	40(J),H;B$0,(F)(H*1);D	32(J),H;B$0,(F)(H*1);D	24(J),H;B$0,(F)(H*1);A	68a,H;B$0,(F)(H*1);D	8(J),H;B$0,(F)(H*1);B	72a,H;B$0,(F)(H*1);A$9131056,G;A$167,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:W	C,C
A C,r0+16(FP)
c
a8:W	C,C
A C,r0+16(FP)
c
a9:D	32(H),F;B(G)(F*1),F;D	32(J),O;B	F,(G)(O*1);D	40(H),F;A(G)(F*1),F;D	40(J),H;A	F,(G)(H*1);A	J,C
A C,r0+16(FP)
c

TEXT ·Fn21734(SB),$96-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;D-16(F),H;B	32(C),O;A	H,80(C);K	J,J;Y	a2;K	G,G;Y	a1;A	G,M;A(M)(O*1),M;K	M,M;Y	a0
B	C,m+0(FP)
A	J,l0+8(FP)
A	F,48a;A	H,76a;W	S,S;U	a5;a0:A$1,G;U	a3;a1:A$1,G;U	a3;a2:W	G,G;a3:A	F,80(C);A	G,C
A C,r0+16(FP)
c
a4:A	M,G;A	L,M;a5:A	M,L;T(O)(L*1),L;I	L,$111;R	a7;A	M,68a;A	G,72a;A	S,60a;D	1(M),G;A$8730607,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	a6;B	F,C;A	72a,G;A	48a,F
A	l0+8(FP),J
B	H,O;A	60a,S;A	76a,H;U	a7;a6:A	60a,O;K	O,O;R	ab;B	F,C;A	72a,G;A	48a,F
A	l0+8(FP),J
B	H,O;A	G,S;A	76a,H;a7:D	20(G),M;A	M,L;A(O)(L*1),L;K	L,L;R	a4;K	S,S;R	a8;A$1,G;U	a3;a8:D	4(S),G;A(O)(G*1),G;I	G,$4;Y	a9;W	G,G;U	a3;a9:D	8(S),G;A(G)(O*1),G;K	G,G;R	aa;W	G,G;U	a3;aa:A$9288171,H;U	af;ab:B	F,C;B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	ac;A$9110747,J;A$108,G;A$8672806,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	ac;B	32(C),F;A	76a,H;A	H,M;A	68a,S;A	S,(F)(M*1);A$57,J;A$252,G;A$9040380,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ad;ac:W	C,C
A C,r0+16(FP)
c
ad:B	F,C;A	48a,F;W	G,G;U	a3;ae:A	64a,H;t	H;A	56a,M;t	M;B	G,C;B	F,O;A	M,G;af:A	H,64a;A	G,56a;A	H,G;B	G,80a;l	O,G;v(G),J;B C,(d);A J,8a;N ·gcasmFwdFn18778(SB);E 16a,C;A	C,52a;A	56a,G;A	G,G
B	m+0(FP),C
l	32(C),G;v(G),J;B C,(d);A J,8a;N ·gcasmFwdFn18778(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	52a,H;I	C,H;R	ag;B	80a,O;T(O)(F*1),O;K	O,O;R	ae;A	H,C;U	ah;ag:A	C,J;A	H,C;A	J,H;ah:I	C,H;Y	ai;B	G,C;A	48a,F;W	G,G;U	a3;ai:
A	l0+8(FP),J
V$8,J;A$0,(F)(J*1);B	G,C;A	48a,F;A$1,G;U	a3

TEXT ·Fn21812(SB),$72-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	J,J;R	a0;W	C,C;U	ai;a0:B	32(C),F;D	24(J),M;A(M)(F*1),M;I	M,$2;R	a1;A$24168152,H;U	a3;a1:I	M,$4;R	a2;A$24168144,H;U	a3;a2:I	M,$6;R	a4;A$24168160,H;a3:D	4(H),M;A(M)(F*1),M;U	a5;a4:W	M,M;a5:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
K	M,M;Y	a7;A	G,J;A	O,G;A$8525067,O;A	M,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn18889(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ah;K	C,C;R	a6;W	C,C;U	ai;a6:B	32(F),M;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
B	M,F;a7:D	32(J),M;A(M)(F*1),S;q$24576,S;K	S,S;R	a8;A$24168112,H;U	ab;a8:I	S,$16384;Y	aa;I	S,$8192;Y	a9;W	S,S;U	ac;a9:A$24168120,H;U	ab;aa:A$24168128,H;ab:D	4(H),S;A(S)(F*1),S;ac:A	M,60a;K	S,S;Y	ae;A	G,J;A	O,G;A$8810535,O;A	S,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn18889(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ah;K	C,C;R	ad;W	C,C;U	ai;ad:B	32(F),M;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
B	M,F;A	60a,M;ae:D	20(J),S;A(S)(F*1),S;AI$1,S;AJ	ag;A	G,J;A	O,G;A$9114262,O;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn18888(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ah;K	C,C;R	af;W	C,C;U	ai;af:B	32(F),M;B	F,C
A	l1+12(FP),G
A	l2+16(FP),O
B	M,F;A	60a,M;ag:A(F)(M*1),H;w$12,H;q$1,H;A	G,J;A	O,G;A$8862317,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn18888(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	ai;ah:W	C,C
A C,r0+24(FP)
c
ai:
A C,r0+24(FP)
c

TEXT ·Fn21952(SB),$96-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;D-16(F),H;B	32(C),O;A	H,80(C);K	J,J;Y	a0;K	G,G;Y	a2;A	G,M;A(M)(O*1),O;K	O,O;Y	a2
B	C,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,76a;W	M,M;U	a4;a0:W	G,G;a1:A	F,80(C);A	G,C
A C,r0+16(FP)
c
a2:A$1,G;U	a1;a3:A	S,O;A	M,G;A	C,M;B	F,C;a4:A	O,68a;A	G,72a;A	M,64a;A$8594220,J;A	O,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C;K	C,C;Y	a5;A	64a,C;U	a6;a5:A	64a,F;K	F,F;R	aa;A	72a,C;a6:
B	m+0(FP),F
B	32(F),H;A	72a,M;V$20,M;A	M,S;A(S)(H*1),S;K	S,S;R	a3;K	C,C;R	a7;B	F,C;A	60a,F;U	a2;a7:D	4(C),M;A(H)(M*1),M;I	M,$4;Y	a8;B	F,C;A	60a,F;W	G,G;U	a1;a8:A	C,84a
A	l0+8(FP),M
V$4,M;A	M,80a;A(M)(H*1),J;B	F,C;A$9121716,G;A$640,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;B	32(C),F;A	84a,H;V$8,H;A(H)(F*1),J;A$9121716,G;A$641,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18840(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ab;B	32(F),G;A	80a,J;A	C,(G)(J*1);K	C,C;R	a9;B	F,C;A	60a,F;W	G,G;U	a1;a9:B	F,C;A	60a,F;U	a2;aa:
B	m+0(FP),C
B C,(d);N ·gcasmFwdFn17928(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;A$9109683,J;A$305,G;A$8675713,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn17929(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;B	32(C),F;A	76a,H;A	H,M;A	68a,S;A	S,(F)(M*1);A$57,J;A$252,G;A$9040380,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ac;ab:W	C,C
A C,r0+16(FP)
c
ac:B	F,C;A	60a,F;W	G,G;U	a1

TEXT ·Fn22537(SB),$96-44
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
E l6+32(FP),L
A	80(C),F;D-32(F),P;B	32(C),X;A	P,80(C);K	M,M;R	a0;A	L,H;A	G,(X)(H*1);U	aa;a0:I	H,$255;y	a1;W	J,J;U	aa;a1:D(H)(G*1),M;D	2(M),M;I	G,M;y	a2;W	J,J;U	aa;a2:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
A	S,l5+28(FP)
A	F,72a;A	L,L;A	M,(X)(L*1);I	M,$1025;AD	a4;A	M,80a;A	M,J;A$9134450,G;A$267,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18827(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;R	a3;B	F,C;A	72a,F;W	J,J;U	aa;a3:A	72a,F;A	80a,M;A	C,S
B	m+0(FP),C
a4:A	S,76a;D-28(F),J;A	J,84a;A	S,G;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18862(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a5;B	F,C;A	84a,J;W	G,G;A$1,O;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn18870(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a5
A	l3+20(FP),H
A	H,G;B	F,C;A	84a,J;A$1,O;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn18870(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a5;B	F,C;A	84a,J
A	l2+16(FP),G
A	l3+20(FP),O
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18872(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a5;B	F,C;A	84a,J
A	l0+8(FP),G
A	l1+12(FP),O
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18872(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a5;B	F,C;A	84a,J;B C,(d);A J,8a;N ·gcasmFwdFn18868(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a7;K	C,C;R	a9;B	G,F;a5:
A	l5+28(FP),H
A	76a,J;I	H,J;Y	a6;B	F,C;A$9134450,G;A$278,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18829(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	C,F;a6:B	F,C;A	84a,J;B C,(d);A J,8a;N ·gcasmFwdFn18876(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:W	C,C
A C,r0+40(FP)
c
a8:B	G,C;A	72a,F;W	J,J;U	aa;a9:B	G,C;A	72a,F;A	76a,J;aa:A	F,80(C);A	J,C
A C,r0+40(FP)
c

TEXT ·Fn22840(SB),$120-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;A	80(C),P;A	P,84a;D-16(P),X;A	X,80(C);D	108(J),X;A	X,108a;A(X)(F*1),Z;D-4(P),f;A	f,104a;A	Z,(F)(f*1);D	80(J),Z;AN(F)(Z*1),M;v(M),S;K	S,S;AZ	a0;I	H,$268435456;AD	a3
A	J,l0+8(FP)
A	Z,100a;U	a6;a0:D	116(J),P;A(P)(F*1),P;D	48(J),X;A(X)(F*1),L;D	32(J),M;w$1,S;q$1,S;A	O,J;A	H,O;A	P,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;N ·gcasmFwdFn22760(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),G;a1:A	104a,J;A(G)(J*1),J;A	108a,H;A	J,(G)(H*1);A	84a,G;A	G,80(F);A$1,C
A C,r0+24(FP)
c
a2:W	C,C
A C,r0+24(FP)
c
a3:K	H,H;R	a4;B	F,G;B	C,F;U	a1;a4:D	116(J),P;A(F)(P*1),P;T(F)(Z*1),S;D	48(J),X;A(F)(X*1),L;AA$3,H;D	32(J),M;w$1,S;q$1,S;A	O,J;A	H,O;A	P,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;N ·gcasmFwdFn22760(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),G;U	a1;a5:
A	l0+8(FP),J
A	Z,G;A	X,O;A	F,H;A	100a,Z;B	P,F;a6:A	O,92a;A	G,96a;A	H,88a;D	116(J),P;A(F)(P*1),H;T(F)(Z*1),S;D	48(J),P;A(F)(P*1),L;D	32(J),M;w$1,S;q$1,S;A	O,J;A$-2147483648,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;N ·gcasmFwdFn22760(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A	88a,F;V$-268435456,F;B	32(C),P;A	92a,X;V$268435456,X;A	96a,Z;V$268435456,Z;I	F,$268435455;AF	a5
A	l0+8(FP),J
A	104a,f;A	F,H;B	P,F;A	Z,G;A	X,O;A	84a,P;A	108a,X;A	100a,Z;U	a3

TEXT ·Fn22856(SB),$64-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	G,G;Y	a0
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
D(O)(O*4),H;B	32(C),M;AA$2,H;U	a2;a0:
c
a1:V$-20,H;a2:D(H)(G*1),S;D-19(S),S;A	S,S;l	M,S;v(S),S;I	S,$-7;AG	a3;A	H,52a;D(H)(G*1),F;D-4(F),F;A	F,F;A(M)(F*1),O;A	S,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn23059(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),M
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,H;a3:I	H,$20;R	a1;D	356(J),H;A(M)(H*1),H;I	H,G;y	a4;D	348(J),H;A(M)(H*1),H;I	H,G;y	a8;D	352(J),H;A(M)(H*1),H;I	H,G;y	a7;a4:D	528(J),H;A(M)(H*1),H;K	H,H;R	a6;B	·_consts+1592(SB),H;A(M)(H*1),H;K	H,H;Y	a5;B	·_consts+1608(SB),H;l	M,H;E(H),H;B	64(C),O;k	O,H;y	ad;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty3(SB),J;k	M,J;R	ac;B(F),H;A	G,J;j$-24;N	H;j$24
B	m+0(FP),G
I	40(G),$0;R	a9;B	32(G),M;B	·_consts+1616(SB),H;r	C,(M)(H*1);B	·_consts+1624(SB),H;AK(M)(H*1);B	G,C
A	l1+12(FP),G
a5:l	·_consts+1600(SB),M;E(M),H;B	64(C),O;k	O,H;y	ab;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty0(SB),J;k	M,J;R	aa;B(F),H;A	G,J;j$-24;N	H;j$24
B	m+0(FP),G
I	40(G),$0;R	a9;U	a0;a6:B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn22852(SB)
B	m+0(FP),F
I	40(F),$0;R	a9
c
a7:D	336(J),C;A(M)(C*1),F;A	G,J;A	F,(M)(J*1);A	G,(M)(C*1)
c
a8:D	344(J),C;A(M)(C*1),F;A	G,J;A	F,(M)(J*1);A	G,(M)(C*1)
c
a9:
c
aa:B	M,C;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:B	M,C;B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);AP	C,C

TEXT ·Fn22887(SB),$72-12
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),H;A	80(C),G;D-352(G),O;A	O,80(C);D	18(J),M;T(H)(M*1),M;AI$7,M;AD	a8;D	12(J),M;B	·_consts+1632(SB),S;l	H,S;E(S),S;B	64(C),L;A(M)(H*1),H;k	L,S;y	ac;B	56(C),M;z$4,S;B(S)(M*1),L;B	8(S)(M*1),F;B	Ty6(SB),M;k	L,M;R	ab
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,48a;A	O,52a;B(F),O;V$-288,G;A	H,J;j$-24;N	O;j$24
B	m+0(FP),H
I	40(H),$0;R	a6;B	32(H),M;K	C,C;R	a5;A	48a,O;D-272(O),S;B(S)(M*1),S;k	S,$1;AF	a4;I	S,$1;R	a3
A	l0+8(FP),S
D	8(S),L;A(M)(L*1),P;K	P,P;R	a0;B	H,C;A	O,G;U	a8;a0:V$32,S;B	·_consts+1640(SB),P;l	M,P;E(P),P;B	64(H),X;A(M)(S*1),J;k	X,P;y	aa;B	56(H),M;z$4,P;B(P)(M*1),C;B	8(P)(M*1),F;B	Ty6(SB),M;k	C,M;R	a9;A	L,60a;A	S,56a;B(F),M;D-144(O),G;B	H,C;j$-24;N	M;j$24
B	m+0(FP),H
I	40(H),$0;R	a6;B	32(H),F;K	C,C;R	a1;A	48a,O;D-136(O),M;B(M)(F*1),M;A	60a,S;A(S)(F*1),S;V$8,S;B(F)(S*1),S;k	S,M;R	a2;B	H,C;A	O,G;U	a8;a1:A	48a,O;a2:A	56a,M;A(M)(F*1),M;D-320(O),S;A	M,(F)(S*1);V$-320,O;B	H,C;A$28,J;A$8625545,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn22847(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,C;A	48a,G;U	a8;a3:
A	l0+8(FP),F
V$32,F;A(M)(F*1),F;D-336(O),S;A	F,(M)(S*1);V$-336,O;B	H,C;A$28,J;A$8625573,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn22847(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,C;A	48a,G;U	a8;a4:
A	l0+8(FP),F
V$32,F;A(M)(F*1),F;A	52a,O;A	O,S;A	F,(M)(S*1);B	H,C;A$28,J;A$8627416,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn22847(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,C;A	48a,G;U	a8;a5:
A	l0+8(FP),F
V$32,F;A(M)(F*1),F;A	48a,O;D-304(O),S;A	F,(M)(S*1);V$-304,O;B	H,C;A$28,J;A$8618230,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn22847(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
c
a7:B	F,C;A	48a,G;a8:A	G,80(C)
c
a9:B	M,J;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:B	L,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);AP	C,C

TEXT ·Fn23214(SB),$96-20
Q
B m+0(FP),C
E l0+8(FP),J
A	80(C),G;A	96(C),F;A	G,H;r	F,G;I	G,$65536;AC	a0;N Hp9(SB);U	ac;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
B	32(C),G;D-32(H),F;A	F,80(C);D	69(J),F;T(G)(F*1),G;A	G,84a;B C,(d);A J,8a;N ·gcasmFwdFn23008(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),G;A	84a,F;K	F,F;Y	a1
A	l0+8(FP),F
D	32(F),J;B(G)(J*1),J;V$56,F;B	J,(G)(F*1);W	G,G;U	a7;a1:
A	l0+8(FP),F
D	44(F),H;A(G)(H*1),J;V$56,F;A	F,80a;B	J,(G)(F*1);l$17,J;B C,(d);B J,8a;N ·gcasmFwdFn22859(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a5;K	C,C;R	a2;B	G,C;A$7,G;U	a7;a2:A	C,76a;B	32(G),F;A	80a,S;A(S)(F*1),O
A	l0+8(FP),J
A	C,H;W	M,M;B	G,C;A	M,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn23065(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),H;K	C,C;R	a3;A	80a,G;A(G)(H*1),G;A	76a,J;D(G)(J*1),O;D(G)(J*1),M;D	16(M),M;A	M,M;s$0,(H)(M*1);D(G)(J*1),G;D	8(G),G;A	G,G;B$0,(H)(G*1);A	O,G;B$0,(H)(G*1)
A	l0+8(FP),G
V$16,G;A	J,(H)(G*1);B	F,C;W	G,G;U	a7;a3:A	C,72a;B	·_consts+1592(SB),O;A(H)(O*1),O;K	O,O;Y	a4;B	·_consts+1608(SB),O;l	O,H;E(H),H;B	64(F),O;k	O,H;y	ab;B	56(F),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),H;B	Ty3(SB),J;k	M,J;R	aa;B(H),G;B	F,C;A	76a,J;B	H,F;j$-40;N	G;j$40
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),H;B	·_consts+1616(SB),O;r	C,(H)(O*1);B	·_consts+1624(SB),O;AK(H)(O*1);A	72a,C;B	G,F;a4:l	·_consts+1600(SB),H;E(H),H;B	64(F),O;k	O,H;y	a9;B	56(F),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),H;B	Ty0(SB),J;k	M,J;R	a8;B(H),G;B	F,C;A	76a,J;B	H,F;j$-40;N	G;j$40
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:W	C,C
A C,r0+16(FP)
c
a6:B	G,C;A	72a,G;a7:V$32,80(C);A	G,C
A C,r0+16(FP)
c
a8:B	M,C;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);aa:B	M,C;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:U	ac

TEXT ·Fn23325(SB),$64-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(C);K	G,G;Y	a0
B	C,m+0(FP)
A	G,l1+12(FP)
B	32(C),H;A	G,O;A(O)(H*1),M;K	M,M;AT	a1
A	J,l0+8(FP)
B	O,48a;D	12(G),F;W	H,H;U	ae;a0:
c
a1:K	J,J;Y	a3;D	356(J),M;A(H)(M*1),M;I	M,G;y	a2;D	348(J),M;A(H)(M*1),M;I	M,G;y	a7;D	352(J),M;A(H)(M*1),M;I	M,G;y	a6;a2:D	528(J),O;A(H)(O*1),O;K	O,O;R	a5;a3:B	·_consts+1592(SB),O;A(H)(O*1),O;K	O,O;Y	a4;B	·_consts+1608(SB),O;l	O,H;E(H),H;B	64(C),O;k	O,H;y	ac;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty3(SB),J;k	M,J;R	ab;B(F),H;A	G,J;j$-16;N	H;j$16
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),H;B	·_consts+1616(SB),O;r	C,(H)(O*1);B	·_consts+1624(SB),O;AK(H)(O*1);B	G,C
A	l1+12(FP),G
a4:l	·_consts+1600(SB),H;E(H),H;B	64(C),O;k	O,H;y	aa;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty0(SB),J;k	M,J;R	a9;B(F),H;A	G,J;j$-16;N	H;j$16
B	m+0(FP),G
I	40(G),$0;R	a8;U	a0;a5:B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn22852(SB)
B	m+0(FP),F
I	40(F),$0;R	a8
c
a6:D	336(J),C;A(H)(C*1),F;A	F,(H)(O*1);A	G,(H)(C*1)
c
a7:D	344(J),C;A(H)(C*1),F;A	F,(H)(O*1);A	G,(H)(C*1)
c
a8:
c
a9:B	M,C;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:B	M,C;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:A	44a,F;V$24,F
A	l0+8(FP),J
A	O,H;ae:A	F,44a;A	H,40a;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn23324(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),H;A	40a,O;t	O;B	48a,M;A(M)(H*1),S;I	S,O;AG	ad
A	l1+12(FP),G
A	l0+8(FP),J
B	M,O;U	a1

TEXT ·Fn2338(SB),$40-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
D	28(J),F;l	32(C),F;I(F),$0;Y	a0;B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a1
c
a0:
A	G,l1+12(FP)
B C,(d);N ·gcasmFwdFn13254(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F
A	l1+12(FP),J
D	8(J),H;A$775,(F)(H*1);A	J,H;A	C,(F)(H*1);B	G,C;A$8482294,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8767399,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8524692,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8686747,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8748927,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8785502,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8797373,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8693284,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$9117932,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8850815,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$9053471,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$9073226,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8558211,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8558206,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8436966,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8797395,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8785570,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8481379,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8524580,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8596289,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a1
A	l1+12(FP),J
A$8812701,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:
c
a2:
c

TEXT ·Fn23491(SB),$72-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;D	52(G),M;A	M,60a;D	8(O),S;g(S)(F*1),L;A(M)(F*1),G;K	L,L;Y	a0;K	G,G;R	a2;a0:K	G,G;Y	a1;A	G,L;A(F)(L*1),L;U	a3;a1:AH$1,(F)(S*1);A	J,O;A(O)(F*1),J;A	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn23443(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a7;B	32(F),G;A	60a,F;A	C,(G)(F*1)
c
a2:A	G,P;A(F)(P*1),P;I	P,L;AC	a5;A	P,L;a3:D	1(L),P;AH	P,(F)(S*1);D	4(G),S;A(F)(S*1),S;I	S,L;AG	a4;A	J,M;A(M)(F*1),J;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn23509(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;B	32(F),G;A	60a,F;A	C,(G)(F*1)
c
a4:A	G,C;A	P,(F)(C*1);AA$4,L;D(L)(G*1),C;D	20(C),C;A	C,C;A$0,(F)(C*1);D(L)(G*1),C;D	12(C),C;A	C,C;B$0,(F)(C*1);D(L)(G*1),C;D	8(C),C;A	C,C;A	H,(F)(C*1);A	G,(F)(M*1)
c
a5:A	L,O;AA$4,L;D(L)(G*1),M;D-8(M),M;A	M,M;A(F)(M*1),M;K	M,M;Y	a6
A	H,l3+20(FP)
A	G,56a;A	S,60a;A	J,H;A(F)(H*1),J;A	M,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn22853(SB)
B	m+0(FP),F
I	40(F),$0;R	a7;B	32(F),F;A	60a,C;g(C)(F*1),L;A	56a,G
A	l3+20(FP),H
A	L,O;a6:AA$4,O;D(O)(G*1),C;D-8(C),C;A	C,C;A	H,(F)(C*1)
c
a7:
c

TEXT ·Fn23718(SB),$104-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),M;A	M,80a;D-16(M),S;A	S,80(C);A	J,S;D-4(M),L;A(S)(F*1),J;A$0,(F)(L*1);K	G,G;R	a0;W	G,G;W	F,F;U	ad;a0:A	L,92a;D	84(J),S;T(S)(F*1),O;V$-4,M;A$67,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn23082(SB);E 32a,C
B	m+0(FP),C
I	40(C),$0;R	ae;B	32(C),F;A	92a,M;A(M)(F*1),M;K	M,M;R	a1;W	G,G;W	F,F;U	ad;a1:D	16(M),S;g(F)(S*1),S;K$36,S;Y	a2;A	M,G;B(G)(F*1),G;U	ac;a2:AI$3,S;AJ	a9;A	M,G;AW(F)(G*1),X0;AW	·gcf64_c3dfffffffffffff(SB),X1;Ac	X0,X1;y	a3;B$-9223372036854775808,G;U	ac;a3:AW	·gcf64_43dfffffffffffff(SB),X1;Ac	X1,X0;y	a4;B$9223372036854775807,G;U	ac;a4:Ac	X0,X0;R	a5;JPC	a6;a5:W	G,G;U	ac;a6:AW	·gcf64_c3e0000000000000(SB),X1;Ac	X0,X1;AD	a7;B$-9223372036854775808,G;U	ac;a7:AW	·gcf64_43e0000000000000(SB),X1;Ac	X1,X0;AD	a8;B$9223372036854775807,G;U	ac;a8:CVTTSD2SQ	X0,G;U	ac;a9:K$18,S;R	aa;W	G,G;U	ac;aa:D	8(M),S;A(F)(S*1),L;K	L,L;R	ab;W	G,G;U	ac;ab:A	M,88a;A	80(C),G;A	G,76a;D-16(G),L;A	L,80(C);D-8(G),L;A	L,92a;B$0,(F)(L*1);A(S)(F*1),J;D	12(M),S;A(S)(F*1),O;V$18,M;T(M)(F*1),H;V$-8,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn23037(SB);E 24a,C
B	m+0(FP),C
B	32(C),F;A	92a,M;B(M)(F*1),G;A	76a,F;A	F,80(C);A	88a,M;ac:K	G,G;SETGT	CL;T	CL,G;A	G,F;A	M,G;ad:A	F,84a;A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn22976(SB)
B	m+0(FP),G
I	40(G),$0;Y	af;ae:W	C,C
A C,r0+16(FP)
c
af:A	80a,F;A	F,80(G);A	84a,C
A C,r0+16(FP)
c

TEXT ·Fn23733(SB),$80-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;D	4(G),M;T(M)(F*1),M;AI$5,M;AD	a0
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	O,M;U	a2;a0:
c
a1:D	12(O),S;A	S,S;A(S)(F*1),O;a2:A	O,S;T(S)(F*1),S;a3:D-139(S),L;E	L,L;k	L,$39;AF	a6;AN ·Fn23733_jt102(SB),P;U(P)(L*8);n$0x0F;n$0x1F;n$0x80;AB$0x0848AAC9;n$0x0F;n$0x1F;n$0x80;AB$0xF7B75536;U a8;n$0x0F;n$0x1F;n$0x80;AB$0x0D44DC2D;n$0x0F;n$0x1F;n$0x80;AB$0xF2BB23D2;U a7;n$0x0F;n$0x1F;n$0x80;AB$0x03079534;n$0x0F;n$0x1F;n$0x80;AB$0xFCF86ACB;U ab;n$0x0F;n$0x1F;n$0x80;AB$0x0D3F844E;n$0x0F;n$0x1F;n$0x80;AB$0xF2C07BB1;U a4;n$0x0F;n$0x1F;n$0x80;AB$0x0D394A70;n$0x0F;n$0x1F;n$0x80;AB$0xF2C6B58F;U a5;n$0x0F;n$0x1F;n$0x80;AB$0x08407174;n$0x0F;n$0x1F;n$0x80;AB$0xF7BF8E8B;U a9;n$0x0F;n$0x1F;n$0x80;AB$0x083A452E;n$0x0F;n$0x1F;n$0x80;AB$0xF7C5BAD1;U aa;a4:D	44(O),L;A(F)(L*1),L;K	L,L;Y	a7;U	ac;a5:D	1(O),L;T(F)(L*1),L;I	L,$88;R	a7;U	a9;a6:I	S,$36;Y	ai;a7:D	5(O),L;g(L)(F*1),L;K$1056,L;R	a1;I	S,$176;R	ag;D	2(O),S;T(S)(F*1),S;I	S,$176;R	a3;U	ag;a8:D	20(O),S;A(F)(S*1),S;V$20,S;A(F)(S*1),S;V$8,S;A	S,S;A(S)(F*1),O;U	a2;a9:D	20(O),S;A(F)(S*1),S;V$8,S;A	S,S;A(S)(F*1),O;U	a2;aa:D	12(O),S;A(S)(F*1),S;V$20,S;A(S)(F*1),S;V$20,S;D	32(O),L;l	F,L;AO(L),L;AA$4,L;V(F)(S*1),L;D	8(L),S;A	S,S;A(F)(S*1),O;U	a2;ab:D	44(O),S;A(F)(S*1),S;U	ad;ac:A	L,S;ad:V$32,O;l	F,O;AO(O),O;K	O,O;AC	ae;A$68,O;U	ah;ae:D	34(S),L;l	F,L;AO(L),L;I	L,O;AG	af;A$68,O;U	ah;af:V$4,S;D(O)(O*2),O;AA$2,O;V(F)(S*1),O;V$5,O;l	F,O;v(O),O;U	aj;ag:t	O;T(F)(O*1),O;ah:v	DIB,O;U	aj;ai:
A	H,l3+20(FP)
D	8(O),H;A(H)(F*1),J;W	G,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn23415(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;v	AL,O;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),M
B	H,F
A	l3+20(FP),H
aj:K	O,O;R	a0;A	J,O;B	O,64a;A(F)(O*1),J;A	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn23080(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	al;B	32(F),H;K	C,C;Y	ak;D	12(C),M;A(M)(H*1),M;I	M,$15583;R	a0;ak:
A	l0+8(FP),M
D	8(M),S;A(S)(H*1),L;K	L,L;AT	am
A	l1+12(FP),P
D	28(P),X;D	24(M),Z;A(X)(H*1),X;A(Z)(H*1),Z;U	b9;al:
c
am:A	S,60a
A	l1+12(FP),G
A	G,C;U	ao;an:D	12(G),L;A	L,L;A(L)(H*1),G;ao:A	G,L;T(L)(H*1),L;ap:D-139(L),P;E	P,P;k	P,$39;AF	as;AN ·Fn23733_jt689(SB),J;U(J)(P*8);n$0x0F;n$0x1F;n$0x80;AB$0x6B20E25A;n$0x0F;n$0x1F;n$0x80;AB$0x94DF1DA5;U au;n$0x0F;n$0x1F;n$0x80;AB$0x985247D2;n$0x0F;n$0x1F;n$0x80;AB$0x67ADB82D;U at;n$0x0F;n$0x1F;n$0x80;AB$0x67504A99;n$0x0F;n$0x1F;n$0x80;AB$0x98AFB566;U ax;n$0x0F;n$0x1F;n$0x80;AB$0x985DCA44;n$0x0F;n$0x1F;n$0x80;AB$0x67A235BB;U aq;n$0x0F;n$0x1F;n$0x80;AB$0x9860D635;n$0x0F;n$0x1F;n$0x80;AB$0x679F29CA;U ar;n$0x0F;n$0x1F;n$0x80;AB$0x6B2314CB;n$0x0F;n$0x1F;n$0x80;AB$0x94DCEB34;U av;n$0x0F;n$0x1F;n$0x80;AB$0x6B318B64;n$0x0F;n$0x1F;n$0x80;AB$0x94CE749B;U aw;aq:D	44(G),P;A(H)(P*1),P;K	P,P;Y	at;U	ay;ar:D	1(G),P;T(H)(P*1),P;I	P,$88;R	at;U	av;as:I	L,$36;Y	b4;at:D	5(G),P;g(P)(H*1),P;K$1056,P;R	an;I	L,$176;R	b2;D	2(G),L;T(L)(H*1),L;I	L,$176;R	ap;U	b2;au:D	20(G),L;A(H)(L*1),L;V$20,L;A(H)(L*1),L;V$8,L;A	L,L;A(L)(H*1),G;U	ao;av:D	20(G),L;A(H)(L*1),L;V$8,L;A	L,L;A(L)(H*1),G;U	ao;aw:D	12(G),L;A(L)(H*1),L;V$20,L;A(L)(H*1),L;V$20,L;D	32(G),P;l	H,P;AO(P),P;AA$4,P;V(H)(L*1),P;D	8(P),L;A	L,L;A(L)(H*1),G;U	ao;ax:D	44(G),L;A(H)(L*1),L;U	az;ay:A	P,L;az:D	32(G),P;l	H,P;AO(P),P;K	P,P;AC	b0;A$68,L;U	b3;b0:D	34(L),X;l	H,X;AO(X),X;I	X,P;AG	b1;A$68,L;U	b3;b1:V$4,L;D(P)(P*2),P;AA$2,P;V(H)(L*1),P;D	5(P),L;l	H,L;v(L),L;U	b5;b2:D	1(G),L;T(H)(L*1),L;b3:v	R10B,L;U	b5;b4:D	8(G),O;A(O)(H*1),J;B	F,C;W	G,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn23415(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;v	AL,L
A	l1+12(FP),C
A	l0+8(FP),M
A	60a,S;b5:I	L,$65;AG	b6;D	16(M),L;A$1,(H)(L*1);b6:A(H)(S*1),L;t	L;A	L,(H)(S*1);B	64a,S;A(H)(S*1),S;A(H)(S*1),J;V$24,M;A	M,56a;A(H)(M*1),G;AA$3,L;A	L,O;B	F,C;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn23239(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	al;B	32(F),G;A	56a,F;A	C,(G)(F*1);K	C,C;Y	b7;A	60a,F;A(F)(G*1),F;D(C)(F*8),J;D-4(J),J;A	J,J
A	l2+16(FP),H
A	H,(G)(J*1);D(C)(F*8),C;D-8(C),C;A	C,C
A	l1+12(FP),F
A	F,(G)(C*1);U	a0;b7:A	60a,C;A$0,(G)(C*1)
c
b8:AK	L;V$8,Z;b9:A	Z,f;A(f)(H*1),f;D	28(f),C;A(C)(H*1),C;I	C,X;R	ba;V$32,f;g(f)(H*1),f;D	32(P),C;g(C)(H*1),C;I	C,f;Y	a0;ba:I	L,$1;R	b8;U	am

TEXT ·Fn23771(SB),$104-32
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
B	32(C),F;D	8(J),P;A(P)(F*1),P;K	P,P;R	a1
A	O,l2+16(FP)
A	M,l4+24(FP)
D	120(J),L;A(L)(F*1),L;K	L,L;R	a0;A	J,L;A(L)(F*1),L;V$80,L;T(L)(F*1),L;AI$3,L;AD	a0;D	27(J),L;g(F)(L*1),P;AE$128,P;AH	P,(F)(L*1);a0:B C,(d);A J,8a;N ·gcasmFwdFn23043(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	l4+24(FP),M
A	l5+28(FP),S
A	C,P
B	m+0(FP),C
a1:D	120(J),X;A(F)(X*1),X;K	X,X;R	a2;A	J,X;a2:A	P,92a;r$-128,X;A(X)(F*1),X;K	X,X;R	a9;U	a4;a3:
c
a4:A	M,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn23770(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),P
A	l0+8(FP),X
A	X,Z;A(Z)(P*1),Z;V$68,Z;A$-1,(P)(Z*1);K	C,C;Y	a8;a5:
A	l1+12(FP),Z
A	Z,Z;A(P)(Z*1),Z;K	Z,Z;Y	a6;A	X,Z;A(P)(Z*1),Z;V$33,Z;T(Z)(P*1),Z;AI$5,Z;SETCC	R13B;T	R13B,Z;U	a7;a6:W	Z,Z;a7:A	Z,88a;V$48,X;A(X)(P*1),M;t	M;A	M,(P)(X*1);D	8(C),X;A(X)(P*1),S;B	F,C;A	92a,J;A$50,G
A	l3+20(FP),O
A	l5+28(FP),H
A$-4,L;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;N ·gcasmFwdFn23478(SB);E 40a,C
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),C;A	92a,G;D	108(G),F;A(F)(C*1),F;K	F,F;AT	a8;V$104,G;D(F)(F*4),F;AA$2,F;V(C)(G*1),F;D-18(F),G;A	G,G;A	88a,F;AH	F,(C)(G*1);a8:
c
a9:A	X,Z;A(F)(Z*1),Z;I	Z,G;R	aa;D	12(X),Z;A(Z)(F*1),Z;I	Z,M;Y	ab;aa:V$4,X;A(X)(F*1),X;K	X,X;R	a9;U	a4;ab:B	F,P;A	X,C
B	m+0(FP),F
A	J,X;U	a5

TEXT ·Fn23818(SB),$104-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	O,S;A(S)(F*1),S;D	16(S),L;g(F)(L*1),L;K$36,L;Y	a0;A	S,S;B(S)(F*1),S;U	aa;a0:AI$3,L;AJ	a7;A	S,S;AW(F)(S*1),X0;AW	·gcf64_c3dfffffffffffff(SB),X1;Ac	X0,X1;y	a1;B$-9223372036854775808,S;U	aa;a1:AW	·gcf64_43dfffffffffffff(SB),X1;Ac	X1,X0;y	a2;B$9223372036854775807,S;U	aa;a2:Ac	X0,X0;R	a3;JPC	a4;a3:W	S,S;U	aa;a4:AW	·gcf64_c3e0000000000000(SB),X1;Ac	X0,X1;AD	a5;B$-9223372036854775808,S;U	aa;a5:AW	·gcf64_43e0000000000000(SB),X1;Ac	X1,X0;AD	a6;B$9223372036854775807,S;U	aa;a6:CVTTSD2SQ	X0,S;U	aa;a7:K$18,L;R	a8;W	S,S;U	aa;a8:D	8(S),L;A(F)(L*1),P;K	P,P;R	a9;W	S,S;U	aa;a9:A	80(C),G;A	G,76a;D-16(G),M;A	M,80(C);D-8(G),M;A	M,84a;B$0,(F)(M*1);A(L)(F*1),J;D	12(S),M;A(M)(F*1),O;D	18(S),M;T(F)(M*1),H;V$-8,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn23037(SB);E 24a,C
B	m+0(FP),C
B	32(C),F;A	84a,M;B(M)(F*1),S;A	76a,M;A	M,80(C)
A	l0+8(FP),J
aa:A	J,L;A(F)(L*1),L;D	20(L),P;A(F)(P*1),P;V$120,P;l	F,P;E(P),P;k	S,$1;A$1,X;CMOVQLE	X,S;k	P,S;AC	ab;D	20(J),S;A$18,(F)(S*1);A	L,J;A$8861223,G;B$-1,O;A$1,H;W	M,M;B C,(d);A J,8a;A G,12a;B O,16a;A H,24a;A M,28a;N ·gcasmFwdFn22917(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	ad
c
ab:B	S,88a;B	S,J;B C,(d);B J,8a;N ·gcasmFwdFn22859(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ad;K	C,C;R	ac;B	G,C
A	l0+8(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn22993(SB)
B	m+0(FP),G
I	40(G),$0;R	ad
c
ac:A	C,80a;B	88a,J;A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn22879(SB)
B	m+0(FP),C
I	40(C),$0;R	ad
A	l0+8(FP),J
A	80a,G;B	88a,O;W	H,H;A$15565,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn22991(SB)
B	m+0(FP),F
I	40(F),$0;Y	ae;ad:
c
ae:
c

TEXT ·Fn2384(SB),$96-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,76a;D-32(O),H;A	H,80(C);D	28(J),M;A(M)(F*1),J;B	·_consts+136(SB),M;A(M)(F*1),M;D-28(O),S;A	M,(F)(S*1);A	H,M;D-4(O),S;A	S,(F)(M*1);D-24(O),M;D-8(O),S;A	S,(F)(M*1);D-20(O),M;D-12(O),S;A	S,(F)(M*1);A$8696296,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;I	C,$-1;Y	a3;B	32(F),S;A	76a,L;D-4(L),P;A(S)(P*1),P;A(P)(S*1),P;V$-8,P;A	P,P;A(P)(S*1),J;K	J,J;R	a0;B	·_consts+144(SB),H;A(H)(S*1),J;B	F,C;A$9048492,G;W	O,O;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn11970(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;U	a3;a0:D-8(L),P;A(P)(S*1),H;V$-12,L;A(L)(S*1),M;B	F,C;A$9182649,G;A$4,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn2418(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a4;K	C,C;R	a1;B	32(F),C
A	l1+12(FP),G
V$8,G;A$2,(C)(G*1);U	a3;a1:A	C,84a;B	F,C;B C,(d);N ·gcasmFwdFn13254(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),F
A	l1+12(FP),J
D	8(J),H;A$775,(F)(H*1);A	J,H;A	C,(F)(H*1);A	84a,H;A	H,O;A(O)(F*1),F;K	F,F;Y	a2;D	4(H),O;U	a6;a2:B	G,C;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;B	G,F;a3:A	76a,C;A	C,80(F)
c
a4:
c
a5:D	4(H),O;B	C,G
A	l1+12(FP),J
a6:A	O,80a;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F;A	80a,H;A	H,O;A(O)(F*1),F;K	F,F;R	a5;B	C,G;A	84a,H;U	a2

TEXT ·Fn23910(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;A	80(C),G;D-16(G),H;A	H,80(C);D	12(J),O;A(O)(F*1),O;V$104,O;D	16(J),M;A(M)(F*1),M;D(M)(M*4),M;AA$2,M;V(F)(O*1),M;A	M,O;T(F)(O*1),O;I	O,$67;Y	a0;A$1,F;U	a5;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,72a;D	2(M),O;g(F)(O*1),O;D	4(J),M;A(M)(F*1),M;V$32,M;A(M)(F*1),M;A	H,S;A	M,(F)(S*1);D-12(G),M;K$8,O;A$8428721,S;A$8746581,L;u	L,S;K$4,O;A$8481018,O;u	O,S;A	S,(F)(M*1);A$8616067,J;A	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn22877(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a3;A	C,76a;B	32(F),S
A	l0+8(FP),L
D	20(L),P;A$1,(S)(P*1);A	L,L;A(L)(S*1),J;A	C,G;B$-1,O;A$1,H;A$-1,M;B	F,C;B C,(d);A J,8a;A G,12a;B O,16a;A H,24a;A M,28a;N ·gcasmFwdFn22917(SB);E 32a,C
B	m+0(FP),C
I	40(C),$0;R	a3;A	76a,J;K	J,J;R	a1;A	72a,G;W	F,F;U	a5;a1:B	32(C),H;B	·_consts+1592(SB),O;A(H)(O*1),O;K	O,O;Y	a2;B	·_consts+1608(SB),O;l	O,H;E(H),H;B	64(C),O;k	O,H;y	a9;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty3(SB),H;k	M,H;R	a8;B(F),G;j$-40;N	G;j$40
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),H;B	·_consts+1616(SB),O;r	C,(H)(O*1);B	·_consts+1624(SB),O;AK(H)(O*1);B	G,C;A	76a,J;a2:l	·_consts+1600(SB),H;E(H),H;B	64(C),O;k	O,H;y	a7;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty0(SB),H;k	M,H;R	a6;B(F),G;j$-40;N	G;j$40
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:W	C,C
A C,r0+16(FP)
c
a4:B	G,C;A	72a,G;W	F,F;a5:A	G,80(C);A	F,C
A C,r0+16(FP)
c
a6:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);AP	C,C

TEXT ·Fn23957(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	36(J),H;A(H)(F*1),O;I	G,O;AF	a2;D	52(J),M;A(M)(F*1),S;A	O,L;r	G,O;I	S,O;y	a0;B	C,O;A	G,C;B	F,P;W	F,F;DIVL	S;A	L,C;A	F,L;W	F,F;DIVL	S;U	a1;a0:w$1,S;D-1(S),O;B	F,P;A	O,F;A	S,L;B	C,O;a1:B	O,64a
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,52a;A	M,48a;A	F,36a;U	a4;a2:
c
a3:D	1(L),C;W	F,F;DIVL	S;A	F,L;A	36a,F;a4:A	L,44a;D	56(J),S;A(S)(P*1),S;D(S)(L*4),S;U	a6;a5:B	32(C),P
A	l1+12(FP),G
A	36a,F
A	l0+8(FP),J
A	52a,H;B	C,O;A	48a,M;A	44a,L;A	40a,S;a6:A	S,X;A(X)(P*1),Z;K	Z,Z;Y	a9;D	8(Z),f;A(P)(f*1),f;I	f,G;AJ	a7;D	16(Z),S;U	a6;a7:A	S,40a;D	16(Z),f;A(f)(P*1),f;A	f,(P)(X*1);D	48(J),X;AK(P)(X*1);D	24(Z),X;A(P)(X*1),f;K	f,f;Y	a8;D	28(Z),C;A(P)(C*1),C;D	24(C),H;A	f,(P)(H*1);D	28(f),H;A	C,(P)(H*1);A$0,(P)(X*1);D	20(Z),H;A(H)(P*1),H;V$44,H;AK(P)(H*1);a8:B	O,C;A	Z,J;B C,(d);A J,8a;N ·gcasmFwdFn23955(SB);B	64a,C;I	40(C),$0;Y	a5;U	ab;a9:I	L,F;Y	ac;A(P)(M*1),S;K	S,S;R	aa;B	P,56a;A	S,32a;N ·gcasmH219(SB);A	32a,C;K	C,C
A	l1+12(FP),G
A	36a,F
A	l0+8(FP),J
A	52a,H;B	64a,O;A	48a,M;A	C,S;A	44a,L;B	56a,P;aa:R	a3;U	ad;ab:
c
ac:D-1(G),C;A	C,(P)(H*1);U	a2;ad:N	Tdiv(SB);AP	C,C

TEXT ·Fn23959(SB),$120-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
A	80(C),F;A	F,76a;V$-16,F;A	F,88a;D	24(J),S;l	32(C),S;A	F,80(C);A(S),J;A	J,80a;A$-1,O;A$1,H;W	M,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn23093(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a3;K	C,C;R	a1;B	32(F),H;A	88a,G;A	G,O
A	l1+12(FP),M
A	M,(H)(O*1);B	F,C;A$8635152,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn22877(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a3;K	C,C;R	a0;A$7,C;U	a8;a0:A	80a,J
A	l1+12(FP),G
A$-1,O;A	C,H;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn23092(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;K	C,C;R	a8;a1:B	F,C
A	l1+12(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,72a
B	m+0(FP),C
B C,(d);N ·gcasmFwdFn22857(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a3;K	C,C;Y	a2;B	G,F;A$7,C;U	a8;a2:A	72a,F;t	F;A	F,84a;A	F,J;l$24,J;B	J,96a;B	G,C;B C,(d);B J,8a;N ·gcasmFwdFn22859(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;I	40(G),$0;Y	a4;a3:W	C,C
A C,r0+32(FP)
c
a4:K	C,C;R	a5;B	G,F;A$7,C;U	a8;a5:A	C,92a;B	F,104a;B	96a,O;K	O,O;Y	a6;A	C,J;B	G,C;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB);A	92a,C
B	m+0(FP),G
B	104a,F;a6:D	24(C),J;D	4(C),H;A	J,(F)(H*1);A	72a,H;I	H,$-1;Y	a7;B	G,C
A	l1+12(FP),G
A	84a,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	92a,C
B	m+0(FP),G
B	104a,F;a7:D	16(C),J
A	l4+24(FP),H
A	H,(F)(J*1);D	12(C),J
A	l3+20(FP),H
A	H,(F)(J*1);D	8(C),J
A	l2+16(FP),H
A	H,(F)(J*1);A	C,J
A	l0+8(FP),H
A	H,(F)(J*1);D	40(H),J;A(F)(J*1),H;A	C,(F)(J*1);D	20(C),J;A	H,(F)(J*1);B	G,F;W	C,C;a8:A	76a,G;A	G,80(F)
A C,r0+32(FP)
c

TEXT ·Fn241(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,68a;D-16(H),M;A	M,80(C);D	28(J),S;A(S)(F*1),S;I	S,$1;R	a5
A	G,l1+12(FP)
D	56(J),S;T(F)(S*1),S;D	48(J),L;I	S,$4;R	a0;A	L,S;B(S)(F*1),S;D-8(H),L;B	S,(F)(L*1);U	a1;a0:
A	J,l0+8(FP)
A	M,76a;A	L,72a;D-8(H),G;A	L,J;A$1,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11526(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;Y	a4;B	32(F),M;A	68a,L;D-8(L),P;B(P)(M*1),S;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	L,H;B	M,F;A	76a,M;a1:k	S,$1000000;AJ	a3;D	16(J),O;A(F)(O*1),J;D-8(J),O;A	O,O;A(F)(O*1),O;K	O,O;R	a2;D	16(J),G;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn195(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;A	68a,H;U	a7;a2:B C,(d);A J,8a;N ·gcasmFwdFn132(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;D-8(C),J;A	J,J;A(J)(F*1),J;A	68a,H;D-8(H),O;l	F,O;E(O),O;V$48,J;B	O,(F)(J*1)
A	l1+12(FP),J
D	8(J),O;A$776,(F)(O*1);A	J,J;A	C,(F)(J*1);U	a7;a3:A	M,L;B	S,(F)(L*1);B	·_consts+8(SB),S;A(F)(S*1),J;A$1,G;A$8758357,O;A	M,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;B	F,G;A	68a,H;U	a7;a4:B	F,C;A$9,G;A$1,F;A	72a,J;U	a6;a5:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$1,G;W	F,F;W	J,J;a6:W	O,O;A	O,H;A	J,M;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;B	F,G;A	68a,H;a7:A	H,80(G)
c
a8:
c

TEXT ·Fn24106(SB),$96-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	J,J;A(J)(F*1),H;K	H,H;R	a5;D	28(G),H;A(F)(H*1),H;A(H)(F*1),H;D	68(H),O;A(O)(F*1),O;I	O,$1;Y	a4;D	44(G),M;A(M)(F*1),M;K	M,M;Y	a3;A	M,M;A(M)(F*1),M;K	M,M;Y	a2;K	O,O;Y	a1;V$16,H;A(H)(F*1),H;I	H,$100;AG	a0;D	48(G),O;A$15718,(F)(O*1);D	40(G),O;A(O)(F*1),M;I	M,H;AJ	a5;K	M,M;A$64,S;u	M,S;E	S,M;U	a7;a0:D	48(G),C;A$15719,(F)(C*1);U	a5;a1:D	48(G),C;A$15717,(F)(C*1)
c
a2:D	48(G),C;A$15716,(F)(C*1)
c
a3:D	48(G),C;A$15715,(F)(C*1)
c
a4:D	48(G),C;A$15714,(F)(C*1)
c
a5:
c
a6:l	M,M;a7:A	H,S;k	M,S;AD	a6
B	C,m+0(FP)
B	J,80a;A	O,68a;B	M,72a;V$32,G;A	G,64a;A(G)(F*1),G;A	G,60a;B C,(d);N ·gcasmFwdFn22857(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a9;K	C,C;Y	a8;B	32(G),C;U	ab;a8:B	G,C;A	60a,J;B	72a,G;B C,(d);A J,8a;B G,16a;N ·gcasmFwdFn22861(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:
c
aa:B	32(F),G;K	C,C;R	ac;B	G,C;ab:B	80a,G;A$7,(C)(G*1)
c
ac:A	64a,F;A	C,(G)(F*1);A	68a,C;B	72a,F;A	F,(G)(C*1)
c

TEXT ·Fn24203(SB),$64-20
Q
B m+0(FP),C
E l0+8(FP),J
A	80(C),G;A	96(C),F;A	G,H;r	F,G;I	G,$65536;AC	a0;N Hp9(SB);U	af;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
D-32(H),G;A	G,80(C);B C,(d);A J,8a;N ·gcasmFwdFn24204(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),H
A	l0+8(FP),O
D	56(O),M;A(M)(H*1),J;K	J,J;Y	a2;B	·_consts+1592(SB),M;A(H)(M*1),M;K	M,M;Y	a1;B	·_consts+1608(SB),M;l	M,H;E(H),H;B	64(C),M;k	M,H;y	ae;B	56(C),M;z$4,H;B(H)(M*1),S;B	8(H)(M*1),F;B	Ty3(SB),H;k	S,H;R	ad;A	J,52a;B(F),G;j$-24;N	G;j$24
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),H;B	·_consts+1616(SB),O;r	C,(H)(O*1);B	·_consts+1624(SB),O;AK(H)(O*1);B	G,C;A	52a,J
A	l0+8(FP),O
a1:l	·_consts+1600(SB),H;E(H),H;B	64(C),M;k	M,H;y	ac;B	56(C),M;z$4,H;B(H)(M*1),S;B	8(H)(M*1),F;B	Ty0(SB),H;k	S,H;R	ab;B(F),G;j$-24;N	G;j$24
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),H
A	l0+8(FP),O
a2:D	56(O),G;D	64(O),F;A$0,(H)(F*1);A	G,G;B$0,(H)(G*1);D	4(O),G;A(G)(H*1),J;B C,(d);A J,8a;N ·gcasmFwdFn22907(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),H;B	·_consts+1592(SB),O;A(H)(O*1),O;K	O,O;Y	a3;B	·_consts+1608(SB),O;l	O,H;E(H),H;B	64(C),O;k	O,H;y	aa;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty3(SB),J;k	M,J;R	a9;B(F),G
A	l0+8(FP),J
j$-24;N	G;j$24
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),H;B	·_consts+1616(SB),O;r	C,(H)(O*1);B	·_consts+1624(SB),O;AK(H)(O*1);U	a4;a3:B	C,G;a4:l	·_consts+1600(SB),H;E(H),H;B	64(G),O;k	O,H;y	a8;B	56(G),O;z$4,H;B(H)(O*1),C;B	8(H)(O*1),F;B	Ty0(SB),J;k	C,J;R	a7;B(F),H;B	G,C
A	l0+8(FP),J
j$-24;N	H;j$24
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:W	C,C
A C,r0+16(FP)
c
a6:V$32,80(G);W	C,C
A C,r0+16(FP)
c
a7:B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:B	M,C;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:B	S,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:B	S,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ae:N	Tbnd(SB);af:U	af

TEXT ·Fn24247(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
AQ	AL,(C);K	J,J;Y	a0;B	32(C),G;W	C,C;U	a2;a0:W	C,C
A C,r0+16(FP)
c
a1:t	C;a2:D(C)(J*1),F;A	F,F;T(F)(G*1),F;B	·_consts+1648(SB),H;V	C,H;T(H)(G*1),H;I	H,F;R	a3;K	F,F;R	a1;U	a8;a3:B	·_consts+1656(SB),O;V	O,F;T(F)(G*1),F;V	O,H;T(H)(G*1),H;I	H,F;Y	a1;W	C,C;U	a5;a4:t	C;a5:D(C)(J*1),F;A	F,F;T(F)(G*1),F;B	·_consts+1664(SB),H;V	C,H;T(H)(G*1),H;I	H,F;Y	a6;V	O,F;T(F)(G*1),F;V	O,H;T(H)(G*1),H;I	H,F;Y	a4;U	a7;a6:K	F,F;R	a4;U	a8;a7:W	C,C;U	aa;a8:A$1,C
A C,r0+16(FP)
c
a9:t	C;aa:D(C)(J*1),F;A	F,F;T(F)(G*1),F;B	·_consts+1672(SB),H;V	C,H;T(H)(G*1),H;I	H,F;Y	ab;V	O,F;T(F)(G*1),F;V	O,H;T(H)(G*1),H;I	H,F;Y	a9;U	ac;ab:K	F,F;R	a9;U	a8;ac:W	C,C
A C,r0+16(FP)
c

TEXT ·Fn2426(SB),$104-32
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	J,J;R	a0;B$-1,C;U	a5;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A$2,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn2419(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a4;K	C,C;R	a1;B$-1,C;U	a5;a1:B	F,C
A	l0+8(FP),J
A$9288040,G;A$4,O
A	l1+12(FP),H
A	l2+16(FP),M
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn2415(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a4;K	C,C;R	a2;B$-1,C;U	a5;a2:B	32(F),G
A	l0+8(FP),J
D	144(J),H;A	H,84a;A$0,(G)(H*1);B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn2408(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;K	C,C;Y	a3;B	32(G),F
A	l0+8(FP),J
D	148(J),H;A	H,72a;U	a7;a3:B$-1,C;U	a5;a4:W	C,C
B C,r0+24(FP)
c
a5:
B C,r0+24(FP)
c
a6:B	32(G),F
A	l0+8(FP),J
A	72a,H;a7:A	H,M;T(F)(M*1),M;D-48(M),S;T	R9B,S;I	S,$9;AF	a8;D	149(J),S;T(S)(F*1),S;D-48(S),L;T	R10B,L;I	L,$9;AF	a8;D	150(J),L;T(L)(F*1),L;D-48(L),P;T	R11B,P;I	P,$9;AF	a8;D	151(J),P;T(P)(F*1),P;I	P,$32;Y	a9;a8:B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn2408(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;K	C,C;R	a6;U	ac;a9:B	F,88a;A	L,80a;Ad$100,M,M;V	S,S;D(S)(S*4),S;V	S,M;A	M,76a;D(M)(L*1),M;D-5328(M),M;A	84a,S;A	M,(F)(S*1);D	152(J),F;B	G,C;A	H,J;A	F,G;A$4092,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);B	·_consts+152(SB),F
A	l0+8(FP),H
V	H,F;B	88a,H;A(H)(F*1),M;A	80a,S;A	76a,L;V	L,S;K	M,M;Y	aa;D-4(M),G;A	G,(H)(F*1);aa:I	S,$5541;R	ab;A	72a,G;U	ae;ab:B$-1,C;U	a5;ac:B$-1,C;U	a5;ad:A	F,G;ae:D	1(G),F;A	G,J;l	H,J;v(J),J;T	BL,O;I	O,$32;R	af;A	F,G;U	ae;af:D-14(J),M;I	M,$-6;AF	ad;I	O,$43;R	ag;A$1,C;U	ah;ag:I	O,$45;R	ai;W	C,C;ah:A	F,O;l	H,O;v(O),J;U	aj;ai:A$1,C;A	G,F;aj:D-48(J),G;I	G,$9;AF	ak;t	F;W	J,J;U	an;ak:W	G,G;al:B	G,F;Ah	G;K	C,C;CMOVQNE	G,F;B	F,C;U	a5;am:t	F;A	O,G;an:l	J,J;AN(J)(J*4),J;A	F,O;l	H,O;v(O),O;V$-48,O;A	G,G;SUBQ	G,J;I	O,$10;AD	am;B	J,G;U	al

TEXT ·Fn246(SB),$104-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,72a;D-16(H),O;A	O,80(C);D	28(J),M;A(F)(M*1),M;I	M,$1;R	a5
A	G,l1+12(FP)
A	O,88a;D	56(J),M;T(F)(M*1),M;V$48,J;A	J,80a;I	M,$6;R	a0;A	J,M;A(M)(F*1),M;K	M,M;R	a1;W	J,J;U	a2;a0:A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;Y	a4;B	32(F),G;A	C,M;B	G,F
B	m+0(FP),C
a1:A	M,84a;D	16(M),G;A(G)(F*1),G;A	G,68a;D	20(M),J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	68a,G;I	C,G;R	a3
B	m+0(FP),C
B	32(C),F
A	l1+12(FP),G
A	84a,J;a2:A	J,76a;l	·_consts+16(SB),F;A(F),F;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11547(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F
A	l1+12(FP),H
A	H,H;A(H)(F*1),J;V$-24,J;A	72a,O;V$-4,O;A	76a,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn247(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a7;B	32(F),M;A	72a,S;V$-4,S;A	S,92a;A(S)(M*1),S;A	88a,H;A	H,L;A	S,(M)(L*1);B	F,C;W	J,J;A$2,G;A$8635152,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),G;A	92a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a8
A	l1+12(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),C
A	l1+12(FP),F
V$8,F;A$2,(C)(F*1);B	G,F;U	a7;a3:
B	m+0(FP),F
a4:B	F,C;A$9,G;A$1,F;A$16,J;A	80a,H;U	a6;a5:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$1,G;W	F,F;W	J,J;W	H,H;a6:W	O,O;A	H,M;A	J,H;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;a7:A	72a,C;A	C,80(F)
c
a8:
c

TEXT ·Fn24678(SB),$40-12
Q
B m+0(FP),C
E l0+8(FP),J
A	80(C),H;A	96(C),O;A	H,M;r	O,H;B	32(C),O;I	H,$65536;AZ	a0;D-32(M),H;A	H,80(C);K	J,J;Y	a2;D	12(J),H;A(H)(O*1),M;K	M,M;Y	a2
B	C,m+0(FP)
A	J,l0+8(FP)
A	H,28a;U	a3;a0:N Hp9(SB);a1:AP	C,C;U	a1;a2:V$32,80(C)
c
a3:D	4(J),M;A(M)(O*1),M;K	M,M;Y	a9;A	M,S;A(O)(S*1),L;K	L,L;Y	a9;A	L,P;A(O)(P*1),X;I	X,M;R	a5;D	12(M),X;A(O)(X*1),X;A	X,(O)(P*1);K	X,X;Y	a4;D	8(X),P;A$0,(O)(P*1);U	a8;a4:D	4(L),P;A$0,(O)(P*1);U	a8;a5:D	12(M),P;D	8(M),X;A(O)(X*1),X;A(O)(P*1),P;K	X,X;Y	a6;D	12(X),Z;A	P,(O)(Z*1);a6:K	P,P;R	a7;D	4(L),P;A	X,(O)(P*1);U	a8;a7:V$8,P;A	X,(O)(P*1);a8:D	12(L),P;AK(O)(P*1);D	8(M),P;B$0,(O)(P*1);V$4,M;V$8,L;A(O)(M*1),G;B$0,(O)(S*1);A(O)(L*1),M;K	M,M;Y	a9;B	64(C),O;E	M,M;k	O,M;y	ac;B	56(C),O;z$4,M;B(O)(M*1),S;B	8(O)(M*1),F;B	Ty7(SB),O;k	S,O;R	ab;B(F),H;W	J,J;N	H
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),O
A	l0+8(FP),J
A	28a,H;a9:A(O)(H*1),M;K	M,M;R	a3;U	a2;aa:
c
ab:B	S,C;B	O,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);AP	C,C

TEXT ·Fn24679(SB),$80-12
Q
B m+0(FP),C
E l0+8(FP),J
AQ	AL,(C);K	J,J;Y	a4
B	C,m+0(FP)
A	J,l0+8(FP)
B	32(C),H;D	28(J),O;A(O)(H*1),O;K	O,O;Y	a0;D	32(J),M;B	64(C),S;E	O,O;A(M)(H*1),H;k	S,O;y	ac;B	56(C),M;z$4,O;B(O)(M*1),S;B	8(O)(M*1),F;B	Ty0(SB),O;k	S,O;R	ab;B(F),G;A	H,J;j$-24;N	G;j$24
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),H
A	l0+8(FP),J
a0:D	24(J),G;B$0,(H)(G*1);D	16(J),G;B$0,(H)(G*1);D	100(J),G;A$0,(H)(G*1);D	92(J),G;B$0,(H)(G*1);D	64(J),G;B$0,(H)(G*1);D	36(J),G;A$0,(H)(G*1);D	8(J),G;A$0,(H)(G*1);D	360(J),G;A	G,60a;A$1,(H)(G*1);D	72(J),G;A$0,(H)(G*1);D	12(J),G;A	G,56a;q$-5,(H)(G*1);D	32(J),G;A	J,(H)(G*1);D	40(J),G;A(G)(H*1),J;B C,(d);A J,8a;N ·gcasmFwdFn25070(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),H;A	56a,O;T(H)(O*1),O;AI$0,O;AJ	a1
A	l0+8(FP),G
V$44,G;A(G)(H*1),J;B C,(d);A J,8a;N ·gcasmFwdFn25070(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),H;a1:
A	l0+8(FP),O
D	48(O),M;B	·_consts+1680(SB),S;l	H,S;E(S),S;B	64(C),L;A(M)(H*1),J;k	L,S;y	aa;B	56(C),H;z$4,S;B(S)(H*1),L;B	8(S)(H*1),F;B	Ty0(SB),H;k	L,H;R	a9;A	M,56a;B(F),G;j$-24;N	G;j$24
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),H;A	56a,O;A$0,(H)(O*1)
A	l0+8(FP),O
D	56(O),M;B	·_consts+1680(SB),S;l	H,S;E(S),S;B	64(C),L;A(M)(H*1),J;k	L,S;y	a8;B	56(C),H;z$4,S;B(S)(H*1),L;B	8(S)(H*1),F;B	Ty0(SB),H;k	L,H;R	a7;A	M,56a;B(F),G;j$-24;N	G;j$24
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),H;A	56a,O;A$0,(H)(O*1)
A	l0+8(FP),O
D	52(O),M;B	·_consts+1680(SB),S;l	H,S;E(S),S;B	64(C),L;A(M)(H*1),J;k	L,S;y	a6;B	56(C),H;z$4,S;B(S)(H*1),M;B	8(S)(H*1),F;B	Ty0(SB),H;k	M,H;R	a5;B(F),G;j$-24;N	G;j$24
B	m+0(FP),C
I	40(C),$0;Y	a3;a2:
c
a3:
A	l0+8(FP),J
D	72(J),F;A	F,52a;B	32(C),F;B	F,64a;W	G,G;A$368,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB);A	52a,F;A	F,F;B	64a,H;B$0,(H)(F*1);A	60a,F;A$1,(H)(F*1)
A	l0+8(FP),F
V$80,F;B$0,(H)(F*1);a4:
c
a5:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:B	S,C;B	O,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);AP	C,C

TEXT ·Fn24801(SB),$64-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),F;D-16(F),M;B	32(C),S;A	M,80(C);K	G,G;Y	a1;B	·_consts+1688(SB),L;T(L)(S*1),L;K	L,L;Y	a0;A	G,P;A$8559509,X;U	bf;a0:A	G,L;U	a3;a1:W	G,G;a2:A	F,80(C);A	G,C
A C,r0+24(FP)
c
a3:A	G,P;T(P)(S*1),P;K	P,P;AR	R11B;T	R11B,P;a4:K	P,P;R	a6;B	·_consts+1696(SB),P;T(P)(S*1),P;K	P,P;Y	a5;A	L,G;A$8835364,X;U	bc;a5:A	L,G;U	a9;a6:A	O,G;T(S)(G*1),J;I	J,$3;Y	a7;I	J,$8;R	a8;a7:W	G,G;U	a2;a8:s$2,(S)(G*1);W	G,G;U	a2;a9:A	L,L;T(L)(S*1),L;K	L,L;AR	R10B;T	R10B,L;aa:K	L,L;R	ac;B	·_consts+1704(SB),L;T(L)(S*1),L;K	L,L;Y	ab;A	G,P;A$9384651,X;U	b9;ab:A	G,L;U	ad;ac:A	O,J;s$7,(S)(J*1);W	G,G;U	a2;ad:A	G,P;T(P)(S*1),P;K	P,P;AR	R11B;T	R11B,P;ae:K	P,P;R	ag;B	·_consts+1712(SB),P;T(P)(S*1),P;K	P,P;Y	af;A	L,G;A$9154851,X;U	b6;af:A	L,G;U	ah;ag:A	O,J;s$5,(S)(J*1);W	G,G;U	a2;ah:A	L,L;T(L)(S*1),L;K	L,L;AR	R10B;T	R10B,L;ai:K	L,L;R	ak;B	·_consts+1720(SB),L;T(L)(S*1),L;K	L,L;Y	aj;A	G,P;A$9389172,X;U	b3;aj:A	G,L;U	al;ak:A	O,J;s$6,(S)(J*1);W	G,G;U	a2;al:A	G,P;T(P)(S*1),P;K	P,P;AR	R11B;T	R11B,P;am:K	P,P;R	ao;B	·_consts+1744(SB),P;T(P)(S*1),P;K	P,P;Y	an;A	L,G;A$8572876,X;U	b0;an:A	L,G;U	ap;ao:A	O,J;s$4,(S)(J*1);W	G,G;U	a2;ap:A	L,L;T(L)(S*1),L;K	L,L;AR	R10B;T	R10B,L;aq:K	L,L;R	ao;B	·_consts+1736(SB),L;T(L)(S*1),L;K	L,L;Y	ar;A$8688730,P;U	ax;ar:A	G,L;T(L)(S*1),L;K	L,L;AR	R10B;T	R10B,L;as:K	L,L;Y	au;A	O,G;T(S)(G*1),J;I	J,$1;R	at;W	G,G;U	a2;at:s$0,(S)(G*1);W	G,G;U	a2;au:
B	C,m+0(FP)
A	F,52a;A	M,F;A	H,(S)(F*1);A$9565146,G;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn24486(SB)
B	m+0(FP),F
I	40(F),$0;R	av;B	F,C;A	52a,F;A$7,G;U	a2;av:W	C,C
A C,r0+24(FP)
c
aw:t	P;A	X,G;ax:B	·_consts+1728(SB),X;V	X,L;T(L)(S*1),L;A	G,Z;T(Z)(S*1),Z;V	Z,X;T(X)(S*1),X;I	X,L;R	ay;A	P,L;T(L)(S*1),L;D	1(G),X;K	L,L;R	aw;A	X,G;U	ar;ay:W	L,L;U	as;az:t	X;b0:B	·_consts+1728(SB),Z;V	Z,P;T(P)(S*1),P;A	L,f;T(f)(S*1),f;V	f,Z;T(Z)(S*1),Z;I	Z,P;R	b1;A	X,P;T(P)(S*1),P;t	L;K	P,P;R	az;U	ap;b1:W	L,L;U	aq;b2:t	X;A	Z,G;b3:B	·_consts+1728(SB),Z;V	Z,L;T(L)(S*1),L;A	G,f;T(f)(S*1),f;V	f,Z;T(Z)(S*1),Z;I	Z,L;R	b4;A	X,L;T(L)(S*1),L;D	1(G),Z;K	L,L;R	b2;A	P,L;A	Z,G;U	al;b4:A	P,L;W	P,P;U	am;b5:t	X;b6:B	·_consts+1728(SB),Z;V	Z,P;T(P)(S*1),P;A	L,f;T(f)(S*1),f;V	f,Z;T(Z)(S*1),Z;I	Z,P;R	b7;A	X,P;T(P)(S*1),P;t	L;K	P,P;R	b5;U	ah;b7:W	L,L;U	ai;b8:t	X;A	Z,G;b9:B	·_consts+1728(SB),Z;V	Z,L;T(L)(S*1),L;A	G,f;T(f)(S*1),f;V	f,Z;T(Z)(S*1),Z;I	Z,L;R	ba;A	X,L;T(L)(S*1),L;D	1(G),Z;K	L,L;R	b8;A	P,L;A	Z,G;U	ad;ba:A	P,L;W	P,P;U	ae;bb:t	X;bc:B	·_consts+1728(SB),Z;V	Z,P;T(P)(S*1),P;A	L,f;T(f)(S*1),f;V	f,Z;T(Z)(S*1),Z;I	Z,P;R	bd;A	X,P;T(P)(S*1),P;t	L;K	P,P;R	bb;U	a9;bd:W	L,L;U	aa;be:t	X;A	Z,G;bf:A	G,Z;T(Z)(S*1),Z;B	·_consts+1728(SB),f;V	f,L;T(L)(S*1),L;V	f,Z;T(Z)(S*1),Z;I	Z,L;R	bg;A	X,L;T(L)(S*1),L;D	1(G),Z;K	L,L;R	be;A	P,L;A	Z,G;U	a3;bg:A	P,L;W	P,P;U	a4

TEXT ·Fn24818(SB),$104-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	F,64a;V$-16,F;A	F,68a;A	F,80(C);B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn24804(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ac;K	C,C;R	ae;B	32(F),G
A	l0+8(FP),J
D	277(J),H;T(G)(H*1),H;AI$1,H;AJ	a0;W	C,C;U	ae;a0:D	1050(J),H;g(H)(G*1),O;K	O,O;R	a1;W	C,C;U	ae;a1:D	456(J),O;B(O)(G*1),G;Af	G,G;R	a2;W	C,C;U	ae;a2:A	H,76a;A	O,72a;V$1256,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn24960(SB);E 16a,C;K	C,C;Y	a3
B	m+0(FP),F
W	C,C;U	ae;a3:
A	l0+8(FP),J
V$1152,J
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn24960(SB);E 16a,C;K	C,C;Y	a4
B	m+0(FP),F
W	C,C;U	ae;a4:
B	m+0(FP),C
B	32(C),F
A	l0+8(FP),J
D	1344(J),M;B(M)(F*1),M;Af	M,M;AC	a5
A	l1+12(FP),H
U	ab;a5:A	72a,S;B(S)(F*1),L;D	1584(J),P;k	L,M;AT	aa;A	P,M;B(F)(M*1),L;Af	L,L;R	a6
A	l1+12(FP),H
D	8(H),S;B(S)(F*1),S;D	1592(J),L;B	S,(F)(L*1);A	H,S;B(S)(F*1),S;B	S,(F)(M*1);U	ab;a6:
A	l1+12(FP),H
A	H,M;B(F)(M*1),M;SUBQ	L,M;B$9223372036854774,L;k	L,M;AC	a7;B$9223372036854775807,G;U	a9;a7:B$-9223372036854774,L;k	L,M;AT	a8;B$-9223372036854775808,G;U	a9;a8:B	F,88a;B	M,80a;D	8(H),G;A(F)(G*1),C;D	1592(J),G;r(F)(G*1),C;A$1000,J;A C,(d);A J,4a;N ·gcasmH284(SB);E 8a,C;B	80a,G;At$1000,G,G;E	C,F;l	F,G
B	m+0(FP),C
B	88a,F
A	l0+8(FP),J
A	l1+12(FP),H
A	72a,S;a9:A	76a,M;g(M)(F*1),M;Ad$1000,M,L;A	L,L;k	G,L;AZ	ab;B(S)(F*1),H;A	64a,S;V$-8,S;A	M,(F)(S*1);A	68a,O;A	O,M;B	H,(F)(M*1);A$8599758,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn24486(SB)
B	m+0(FP),F
I	40(F),$0;R	ac;A$28,C;U	ae;aa:A	P,M;B$0,(F)(M*1)
A	l1+12(FP),H
ab:A$5,G;A$1000,O;B C,(d);A J,8a;A G,12a;B O,16a;A H,24a;N ·gcasmFwdFn24764(SB)
B	m+0(FP),F
I	40(F),$0;Y	ad;ac:W	C,C
A C,r0+16(FP)
c
ad:W	C,C;ae:A	64a,G;A	G,80(F)
A C,r0+16(FP)
c

TEXT ·Fn24823(SB),$112-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	80(C),H;A	H,76a;D-16(H),M;A	M,80(C);D	16(J),M;A(M)(F*1),M;V$216,M;V$-8,H;A(M)(F*1),M;A	M,72a;A	O,(F)(H*1);A	G,J;A	O,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn24728(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;K	C,C;R	a0;A$27,C;U	a8;a0:A	C,92a;B	32(F),G;A	76a,H;V$-4,H;A	H,100a;A$0,(G)(H*1);A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	92a,G;U	a2;a1:A	80a,S;A	88a,L;D(L)(S*1),G;A	84a,C;r	S,C;a2:A	G,88a;A	C,84a;A	76a,M;V$-4,M
A	l0+8(FP),J
A	C,O;W	H,H
B	m+0(FP),C
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn25145(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a9;B	32(F),M;K	C,C;R	a6;A	100a,S;A(S)(M*1),H;B	F,C
A	l0+8(FP),J
A$4,G;A	88a,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn24485(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),H;A	100a,O;A(O)(H*1),M;A	84a,S;I	S,M;Y	a5;A	M,80a
A	l0+8(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn24802(SB);E 16a,C
A	l0+8(FP),J
A	C,G
B	m+0(FP),C
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn24396(SB);B 16a,C;Af	C,C;AZ	a4;B$9223372036854775807,F;CMOVQEQ	F,C;A$-1,J;A	72a,G;B	C,O
B	m+0(FP),C
B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn24986(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a9;B	32(F),S;K	C,C;AZ	a3;R	a1;A$28,C;U	a7;a3:A$55,C;U	a7;a4:
B	m+0(FP),C
B	32(C),M;B	C,F;B	M,S;A$28,C;U	a7;a5:B	C,F;B	H,S;W	C,C;U	a7;a6:B	M,S;a7:l	·_consts+1680(SB),S;E(S),H;B	64(F),O;k	O,H;y	ab;B	56(F),O;z$4,H;B(O)(H*1),M;B	8(O)(H*1),H;B	Ty0(SB),J;k	M,J;R	aa;A	C,96a;B(H),G;B	F,C;A	92a,J;B	H,F;j$-40;N	G;j$40
B	m+0(FP),G
I	40(G),$0;R	a9;B	G,F;A	96a,C;a8:A	76a,G;A	G,80(F)
A C,r0+24(FP)
c
a9:W	C,C
A C,r0+24(FP)
c
aa:B	M,C;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);AP	C,C

TEXT ·Fn25306(SB),$104-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	80(C),H;D-16(H),M;A	M,80(C);D	8(J),S;A(S)(F*1),S;V$120,S;A(S)(F*1),L;K	L,L;R	a0;W	G,G;U	ae;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,76a;A	M,88a;A	S,92a;D	4(J),H;A(H)(F*1),J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn24334(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ac;I	C,$-1;R	a1;B	F,C;A	76a,H;W	G,G;U	ae;a1:A	C,84a;B	32(F),S;A	92a,L;T(L)(S*1),S;AI$1,S;AJ	a6
A	l1+12(FP),J
A	l2+16(FP),G
A	C,O;A$2,H;A$1,M;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn24996(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	ac
A	l1+12(FP),J
K	J,J;R	a2;A	76a,H;A	C,G;B	F,C;U	ae;a2:B	32(F),M;D	1075(J),S;T(S)(M*1),S;AI$6,S;AD	a3;A	76a,H;A	C,G;B	F,C;U	ae;a3:D	2064(J),S;A(S)(M*1),S;K	S,S;Y	a4;V$4,S;A(M)(S*1),S;K	S,S;AG	a4;A	76a,H;A	C,G;B	F,C;U	ae;a4:
A	l0+8(FP),G
A	G,S;A(S)(M*1),S;V$8,S;A(M)(S*1),S;K	S,S;AG	a5;A	76a,H;A	C,G;B	F,C;U	ae;a5:A$9093928,H;U	ab;a6:
A	l1+12(FP),J
A	l2+16(FP),G
A	C,O;A$1,H;A$2,M;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn24996(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	ac
A	l1+12(FP),J
K	J,J;R	a7;A	76a,H;A	C,G;B	F,C;U	ae;a7:B	32(F),M;D	1075(J),S;T(S)(M*1),S;AI$6,S;AD	a8;A	76a,H;A	C,G;B	F,C;U	ae;a8:D	2064(J),S;A(S)(M*1),S;K	S,S;Y	a9;V$4,S;A(M)(S*1),S;K	S,S;AG	a9;A	76a,H;A	C,G;B	F,C;U	ae;a9:
A	l0+8(FP),G
A	G,S;A(S)(M*1),S;V$8,S;A(M)(S*1),S;K	S,S;AG	aa;A	76a,H;A	C,G;B	F,C;U	ae;aa:A$9094000,H;ab:A	C,80a;A	88a,S;A	S,L;A	84a,P;A	P,(M)(L*1);B	F,C;A	H,O;A	S,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn24491(SB)
B	m+0(FP),F
I	40(F),$0;Y	ad;ac:W	C,C
A C,r0+24(FP)
c
ad:B	F,C;A	76a,H;A	80a,G;ae:A	H,80(C);A	G,C
A C,r0+24(FP)
c

TEXT ·Fn25313(SB),$64-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),O;A	H,M;r	O,H;I	H,$65536;AC	a0;N Hp9(SB);U	af;a0:B	32(C),H;D-32(M),O;A	O,80(C);D	8(J),O;A(O)(H*1),M;K	M,M;Y	a2;A	M,S;A(S)(H*1),S;V$56,S;l	S,H;E(H),H;B	64(C),S;k	S,H;y	ae;B	56(C),S;z$4,H;B(H)(S*1),L;B	8(H)(S*1),F;B	Ty7(SB),H;k	L,H;R	ad
B	C,m+0(FP)
A	J,l0+8(FP)
A	O,52a;A	M,44a;B(F),H;j$-16;N	H;j$16
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),G;A	44a,J;D	108(J),F;B$0,(G)(F*1);D	124(J),F;T(F)(G*1),H;q$253,H;s	SIB,(G)(F*1);V$4,J;B C,(d);A J,8a;N ·gcasmFwdFn24796(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;A	44a,J;V$8,J;B C,(d);A J,8a;N ·gcasmFwdFn24796(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),H;A	44a,O;D	12(O),M;B	·_consts+1680(SB),S;l	H,S;E(S),S;B	64(C),L;A(M)(H*1),J;k	L,S;y	ac;B	56(C),H;z$4,S;B(S)(H*1),L;B	8(S)(H*1),F;B	Ty0(SB),H;k	L,H;R	ab;A	M,48a;B(F),G;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),H;A	48a,O;A$0,(H)(O*1);A	44a,O;D	16(O),M;B	·_consts+1680(SB),S;l	H,S;E(S),S;B	64(C),L;A(M)(H*1),J;k	L,S;y	aa;B	56(C),H;z$4,S;B(S)(H*1),L;B	8(S)(H*1),F;B	Ty0(SB),H;k	L,H;R	a9;A	M,48a;B(F),G;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),G;A	44a,F;D	24(F),H;s$0,(G)(H*1);A	48a,H;B$0,(G)(H*1);V$40,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn25349(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),H;A	44a,O;D	64(O),M;B	·_consts+1680(SB),S;l	H,S;E(S),S;B	64(C),L;A(M)(H*1),J;k	L,S;y	a8;B	56(C),H;z$4,S;B(S)(H*1),L;B	8(S)(H*1),F;B	Ty0(SB),H;k	L,H;R	a7;A	M,48a;B(F),G;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),G;A	48a,F;A$0,(G)(F*1);A	44a,J;V$68,J;B C,(d);A J,8a;N ·gcasmFwdFn24276(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),H;A	44a,O;D	32(O),M;B	·_consts+1680(SB),S;l	H,S;E(S),S;B	64(C),L;A(M)(H*1),J;k	L,S;y	a6;B	56(C),H;z$4,S;B(S)(H*1),M;B	8(S)(H*1),F;B	Ty0(SB),H;k	M,H;R	a5;B(F),G;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),H;l	·_consts+1680(SB),H;E(H),H;B	64(C),O;k	O,H;y	a4;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty0(SB),J;k	M,J;R	a3;B(F),G;A	44a,J;j$-16;N	G;j$16
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),H;A	52a,C;A$0,(H)(C*1);B	G,C
A	l0+8(FP),J
U	a2;a1:
c
a2:D	17(J),G;T(G)(H*1),F;q$254,F;s	DL,(H)(G*1);V$32,80(C)
c
a3:B	M,C;B	Ty1(SB),G;N	Tsig(SB);a4:N	Tbnd(SB);a5:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ae:N	Tbnd(SB);af:AP	C,C;U	af

TEXT ·Fn25500(SB),$96-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),L;D	1236(J),P;A(P)(L*1),P;K	P,P;Y	a0;D	1352(J),M;B	64(C),S;E	P,P;A(M)(L*1),M;k	S,P;y	ah;B	56(C),S;z$4,P;B(S)(P*1),L;B	8(S)(P*1),F;B	Ty4(SB),S;k	L,S;R	ag
A	O,l2+16(FP)
B(F),S;A	M,H;j$-40;N	S;j$40
B	m+0(FP),M
I	40(M),$0;R	af;K	C,C;R	ae;B	32(M),L;B	M,C
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
a0:D	533(O),F;E	F,F;k	F,$28;AF	a7;AN ·Fn25500_jt182(SB),G;U(G)(F*8);n$0x0F;n$0x1F;n$0x80;AB$0xAA60926A;n$0x0F;n$0x1F;n$0x80;AB$0x559F6D95;U a1;n$0x0F;n$0x1F;n$0x80;AB$0xB8A50AEA;n$0x0F;n$0x1F;n$0x80;AB$0x475AF515;U a6;n$0x0F;n$0x1F;n$0x80;AB$0xB8AD538A;n$0x0F;n$0x1F;n$0x80;AB$0x4752AC75;U a8;n$0x0F;n$0x1F;n$0x80;AB$0xB8A1EDFB;n$0x0F;n$0x1F;n$0x80;AB$0x475E1204;U a2;n$0x0F;n$0x1F;n$0x80;AB$0xB8A1E216;n$0x0F;n$0x1F;n$0x80;AB$0x475E1DE9;U a3;n$0x0F;n$0x1F;n$0x80;AB$0xB89EE20A;n$0x0F;n$0x1F;n$0x80;AB$0x47611DF5;U a4;n$0x0F;n$0x1F;n$0x80;AB$0xB8A7EFC6;n$0x0F;n$0x1F;n$0x80;AB$0x47581039;U a5;a1:A$7,G;U	a9;a2:A$3,G;U	a9;a3:A$9,G;U	a9;a4:A$6,G;U	a9;a5:A$5,G;U	a9;a6:A$1,G;U	a9;a7:I	O,$-107;R	a8;A$8,G;U	a9;a8:A$2,G;a9:D	1624(J),F;T(L)(F*1),P;AI$0,P;AD	ac;A	F,84a;D	1500(J),P;D	492(J),X;A(L)(P*1),P;A$15,(L)(X*1);K	H,H;R	aa;W	O,O;U	ab;aa:A	P,76a;A	G,80a;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	80a,G
A	l0+8(FP),J
A	l3+20(FP),H
A	76a,P;A	C,O
B	m+0(FP),C
ab:A	O,M;A$1,S;A	G,O;A	P,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;N ·gcasmFwdFn25474(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	af;K	C,C;R	ad;B	32(F),G;A	84a,F;T(F)(G*1),J;AE$1,J;s	BL,(G)(F*1);ac:W	C,C;ad:
A C,r0+24(FP)
c
ae:A$-902,C
A C,r0+24(FP)
c
af:W	C,C
A C,r0+24(FP)
c
ag:B	L,C;B	S,J;B	Ty1(SB),G;N	Tsig(SB);ah:N	Tbnd(SB);AP	C,C

TEXT ·Fn26049(SB),$128-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;D	20(J),M;D	8(J),S;A	S,84a;A(S)(F*1),L;A(M)(F*1),M;K	L,L;Y	a0;A	J,P;A(F)(P*1),P;A	L,X;U	ap;a0:A	M,60a;D	12(J),P;A(P)(F*1),X;I	X,L;R	a5;D	4(J),X;A(F)(X*1),X;IMULL	L,X;AE	X,L;K	L,L;AC	a1;W	P,P;U	a6;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	P,80a;A	X,56a;A	J,G;B	G,96a;D(X)(X*1),J;A(F)(G*1),G;A	G,76a;B C,(d);A J,8a;N ·gcasmFwdFn25953(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;K	C,C;R	a2;B	G,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	60a,M;W	P,P;U	a6;a2:B	F,104a;B	96a,H;A	C,(F)(H*1);A	56a,O;K	O,O;Y	a3;D(C)(O*1),J;B	G,C;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB);A	56a,O;K	O,O
B	m+0(FP),G
B	104a,F;B	96a,H;a3:Y	a4;A(H)(F*1),J;B	G,C;A	76a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB)
B	m+0(FP),G
B	104a,F;a4:A	80a,H;A(H)(F*1),O;V	O,O;A	O,(F)(H*1);B	G,C;A	76a,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),F;A	84a,G;A(G)(F*1),L
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	60a,M;A	G,S
A	l1+12(FP),G
a5:D	1(L),P;A	P,(F)(S*1);A	J,S;D	4(J),P;A(F)(P*1),P;IMULL	L,P;V(F)(S*1),P;a6:K	P,P;Y	ae;D	36(J),S;T(F)(S*1),L;I	L,$126;AF	ad;D	8(P),X;A	M,(F)(X*1);t	L;A	P,X;s	R10B,(F)(X*1);s	R10B,(F)(S*1);D	4(G),S;A(F)(S*1),L;V$4,P;A	L,(F)(P*1);D	28(J),L;A(F)(L*1),L;K	M,M;R	a7;W	G,G;U	ac;a7:A(F)(S*1),P;A	P,Z;NOTL	P;I	M,P;y	a8;A$26,G;U	ac;a8:B	X,96a;A	S,84a;D(Z)(M*1),P;A	G,f;A(F)(f*1),J;D	4(J),G;A(F)(G*1),G;I	G,P;AJ	ab;A	P,Z;q$1048575,P;D-1048576(P),G;AU	G;K	P,P;A$0,P;u	G,P;A	P,G;NOTL	P;I	P,Z;AJ	a9;A$26,G;U	ac;a9:A	L,64a;B	f,88a;V	Z,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn25954(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	aa
A	l2+16(FP),O
B	96a,X;A	C,G;B	H,F
B	m+0(FP),C
A	l3+20(FP),H
U	ac;aa:B	88a,M;A(M)(H*1),J;A	84a,M;A(M)(H*1),P;B	F,C;A	60a,M;A	64a,L;B	H,F;A	P,Z;ab:B	F,104a;A	J,H;V(F)(H*1),Z;A	Z,J;A	L,G;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	84a,F;A	60a,H;B	104a,M;V	H,(M)(F*1)
B	m+0(FP),C
A	l3+20(FP),H
A	l2+16(FP),O
B	96a,X;W	G,G;B	M,F;ac:K	G,G;R	am;T(F)(X*1),G;U	af;ad:A$24,C
A C,r0+24(FP)
c
ae:A$26,C
A C,r0+24(FP)
c
af:D	8(O),M;A(M)(F*1),S;D	12(O),L;A(F)(L*1),P;I	P,S;R	ak;D	4(O),P;A(F)(P*1),P;IMULL	S,P;AE	P,S;K	S,S;AC	ag;W	O,O;U	al;ag:A	M,84a;A	L,80a;A	P,52a;A	G,72a;A	O,G;B	G,96a;D(P)(P*1),J;A(F)(G*1),G;A	G,68a;B C,(d);A J,8a;N ·gcasmFwdFn25953(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;K	C,C;R	ah;A	72a,G
A	l3+20(FP),H
W	O,O;U	al;ah:B	F,112a;B	96a,H;A	C,(F)(H*1);A	52a,O;K	O,O;Y	ai;D(C)(O*1),J;B	G,C;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB);A	52a,O;K	O,O
B	m+0(FP),G
B	112a,F;B	96a,H;ai:Y	aj;A(H)(F*1),J;B	G,C;A	68a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB)
B	m+0(FP),G
B	112a,F;aj:A	80a,H;A(H)(F*1),O;V	O,O;A	O,(F)(H*1);B	G,C;A	68a,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;A	84a,G;A(G)(F*1),S
A	l3+20(FP),H
A	l2+16(FP),O
A	G,M;A	72a,G;ak:D	1(S),J;A	J,(F)(M*1);A	O,J;V$4,O;A(F)(O*1),O;IMULL	S,O;V(F)(J*1),O;al:K	O,O;Y	an;D	4(O),J;A	H,(F)(J*1);A	O,J;s	CL,(F)(J*1);W	G,G;am:A	G,C
A C,r0+24(FP)
c
an:A$26,C
A C,r0+24(FP)
c
ao:AK	L;V$12,P;ap:D	8(P),Z;A	Z,Z;A(Z)(F*1),Z;I	Z,M;R	av;A	G,Z;A(F)(Z*1),Z;D	4(P),f;A	f,f;D	28(J),C;A(Z)(F*1),Z;A(f)(F*1),f;A(C)(F*1),C;K	M,M;R	aq;W	C,C;U	au;aq:V	f,Z;A	M,f;U	as;ar:AK	M;t	Z;t	C
A	l3+20(FP),H
A	84a,S;as:A	Z,H;T(H)(F*1),H;A	C,S;T(S)(F*1),S;I	S,H;R	at;I	M,$1;R	ar
A	l3+20(FP),H
A	f,M;A	84a,S;W	C,C;U	au;at:r	S,H;A	f,M;A	84a,S;A	H,C
A	l3+20(FP),H
au:K	C,C;Y	aw
B	m+0(FP),C
av:I	L,$1;R	ao;A	X,L;U	a0;aw:A	P,G;T(G)(F*1),G;K	G,G;Y	ax
B	m+0(FP),C
U	af;ax:A$29,C
A C,r0+24(FP)
c

TEXT ·Fn26904(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	J,J;Y	a2;B	32(C),F;A	J,H;A(H)(F*1),H;K	H,H;AT	a0;A	H,M;U	a1;a0:A	H,M;W	H,H;a1:W	S,S;A$8,L;U	a5;a2:A$-1,C;a3:
A C,r0+24(FP)
c
a4:t	S;V$12,L;a5:I	S,H;Y	a6;D	4(J),P;A(F)(P*1),P;V	L,P;A	P,P;A(F)(P*1),P;K	P,P;R	a4;U	a7;a6:A	H,S;a7:I	S,M;R	a8;A$-1,C;U	a3;a8:D	4(J),H;A(F)(H*1),M;D(S)(S*2),S;D(M)(S*4),L;A	L,L;D(M)(S*4),P;D	4(P),P;A	P,P;A(F)(P*1),P;A(L)(F*1),L;I	G,P;y	ad
B	C,m+0(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,60a;A	S,56a;K	L,L;Y	a9;D-4(L),G;A	G,G;A(G)(F*1),J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),F
A	l1+12(FP),G
A	60a,H
A	l2+16(FP),O
A	56a,S;a9:I	G,$2147418101;AF	aa;A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn26112(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;K	C,C;R	ab
A	l1+12(FP),G
A	60a,H
A	l2+16(FP),O
A	56a,S;aa:W	C,C;U	ac;ab:A	C,52a;B	F,64a;A	C,J
A	l1+12(FP),O
B	G,C;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB)
A	l1+12(FP),G
A	60a,H
A	l2+16(FP),O
A	56a,S;B	64a,F;A	52a,C;ac:A(F)(H*1),J;D(J)(S*4),H;A	H,H;A	C,(F)(H*1);K	C,C;Y	ae;D(J)(S*4),H;D	4(H),H;A	H,H;A	G,(F)(H*1);A	J,M;A	G,P;A	C,L;ad:D	4(O),G;A	P,(F)(G*1);A	O,G;A	L,(F)(G*1);D(M)(S*4),G;D(M)(S*4),J;D	8(J),J;A	J,J;A$1,(F)(J*1);D	8(O),J;A	G,(F)(J*1);W	C,C;U	a3;ae:D(J)(S*4),G;D	4(G),G;A	G,G;A$0,(F)(G*1);A$-1,C
A C,r0+24(FP)
c

TEXT ·Fn27127(SB),$192-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;D	8(O),H;A	H,56a;A$3,M;W	S,S;U	a1;a0:Ag	DL;T	DL,F;A	F,108a;r	X,L;A	H,J;A	L,G;A	Z,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn27038(SB);A	92a,M;E	M,G;A	108a,F;AA	G,F;E	F,S;A	88a,F;E	F,F
B	m+0(FP),C
B	32(C),H;ORQ	F,S;AK	M
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
B	H,F;A	56a,H;a1:K	M,M;AZ	a2;A	M,92a;A	S,88a;D	24(O),L;A(F)(L*1),L;D	28(O),P;g(F)(P*1),F;A	F,P;q$-256,F;w$1,F;D	4(F),X;A	X,Z;AA$16,X;A	X,84a;I	L,X;A$0,f;Aa	f,X;AD	a0;r	F,P;D-4(P),F;A	84a,P;I	L,P;A	F,Z;U	a0;a2:A	J,H;B	H,176a;A	S,(F)(H*1);AA$4,S;B	·_consts+1752(SB),M;V	S,M;A(F)(M*1),M;K	M,M;R	a3;D	4(J),M;A$0,(F)(M*1);D	8(G),M;g(F)(M*1),F;A	F,156a;W	M,M;W	S,S;U	ap;a3:A	S,136a;D	4(G),M;g(F)(M*1),F;A	F,156a;W	M,M;W	L,L;U	a5;a4:B	168a,G;A$1,P;AA	G,P;E	P,P;B	160a,X;AN(P)(X*1),L;A	72a,M;t	M
B	m+0(FP),C
A	l1+12(FP),G
A	156a,F
A	l0+8(FP),J
B	176a,H
A	l2+16(FP),O
A	136a,S;a5:A	L,100a;E	L,P;D	3(M),X;K	M,M;A$4,Z;u	X,Z;E	Z,X;A	G,f;B	X,G;A$3,H;AA	G,H;E	H,H;l	P,H;I	H,$127;AG	a6;A	M,72a;A	Z,68a;B	G,168a;B	P,160a;A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn27066(SB);E 16a,C;K	C,C;R	a4
B	m+0(FP),C
A	l2+16(FP),J
A	68a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn27065(SB);E 16a,C;A	100a,F;V	C,F
B	m+0(FP),C
A	l0+8(FP),J
A	l2+16(FP),O
A	136a,S
A	l1+12(FP),f
A	F,H;A	156a,F;U	aa;a6:D-128(L),H;AU	H;g	H,M;I	M,$2;AJ	a7;W	G,G;U	a9;a7:A	M,152a;g	H,F;AN(F)(F*1),F;AN	1(F),F;An	F,G;l$-32,G;Ah	G;W$31,G;A	G,124a;A	O,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn27065(SB);E 16a,C;A	124a,F;E	F,G;A$2,F;AA	G,F;A	152a,H;r	H,F;I	C,F;AC	a8;A	156a,F
A	l0+8(FP),J
A	l2+16(FP),O
A	136a,S;A	100a,L
A	l1+12(FP),f
A	C,G
B	m+0(FP),C
U	a9;a8:A	C,148a;A	F,120a
B	m+0(FP),C
A	l2+16(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn27066(SB);E 16a,C;A	148a,G;V	G,G;A	120a,F;r	F,G;V	G,C;A	156a,F
A	l0+8(FP),J
A	l2+16(FP),O
A	136a,S;A	100a,L
A	l1+12(FP),f
A	C,G
B	m+0(FP),C
a9:D(G)(L*1),H;aa:V$96,F;g	F,F;D(F)(F*1),M;I	M,$128;AF	ab;g	H,G;A	F,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn26914(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;U	ac;ab:V$-127,F;AU	F;g	F,J;g	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn26914(SB);E 16a,C;V$-127,C
B	m+0(FP),F
B	32(F),H;AU	C;ac:g	C,O
A	l0+8(FP),M
D	4(M),S;D-96(O),L;A	L,(H)(S*1);B	·_consts+1760(SB),S;A	136a,L;V	L,S;A(S)(H*1),S;K	S,S;Y	ad
A	l1+12(FP),O
D	8(O),S;g(H)(S*1),H;A	H,156a;W	C,C;W	G,G;U	ag;ad:D-224(O),C;AU	C;I	C,$-32;A$-32,G;CMOVLLE	G,C;I	C,$95;A$95,G;Ar	G,C;ae:D	8(M),G;A	C,(H)(G*1)
A	l1+12(FP),G
D	8(G),F;A	C,(H)(F*1);B	176a,C;B(H)(C*1),C;A	G,G;B	C,(H)(G*1)
c
af:B	168a,G;A$1,S;AA	G,S;E	S,S;B	160a,L;AN(S)(L*1),G;A	64a,C;t	C
B	m+0(FP),F
A	156a,H
A	l1+12(FP),O
A	l0+8(FP),M
ag:A	G,96a;E	G,S;D	3(C),L;K	C,C;A$4,P;u	L,P;E	P,L;A	G,J;B	L,G;A$3,X;AA	G,X;E	X,X;l	S,X;I	X,$127;AG	ah;A	C,64a;A	P,60a;B	G,168a;B	S,160a;B	F,C
A	l2+16(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn27066(SB);E 16a,C;K	C,C;R	af
B	m+0(FP),C
A	l2+16(FP),J
A	60a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn27065(SB);E 16a,C;A	96a,F;V	C,F;A	156a,H
A	l1+12(FP),O
A	l0+8(FP),M
A	F,S
B	m+0(FP),F
U	al;ah:D-128(J),S;AU	S;g	S,L;I	L,$2;AJ	ai;W	C,C;U	ak;ai:A	L,144a;g	S,H;AN(H)(H*1),H;AN	1(H),H;An	H,G;l$-32,G;Ah	G;W$31,G;A	G,116a;B	F,C
A	l2+16(FP),J
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn27065(SB);E 16a,C;A	116a,F;E	F,G;A$2,F;AA	G,F;A	144a,H;r	H,F;I	C,F;AC	aj
B	m+0(FP),F
A	96a,J;A	156a,H
A	l1+12(FP),O
A	l0+8(FP),M
U	ak;aj:A	C,140a;A	F,112a
B	m+0(FP),C
A	l2+16(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn27066(SB);E 16a,C;A	140a,G;V	G,G;A	112a,F;r	F,G;V	G,C
B	m+0(FP),F
A	96a,J;A	156a,H
A	l1+12(FP),O
A	l0+8(FP),M
ak:D(C)(J*1),S;al:V$32,H;g	H,J;D(J)(J*1),H;I	H,$128;AF	am;g	S,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn26914(SB);E 16a,C
B	m+0(FP),F
B	32(F),F;U	an;am:D-127(J),H;AU	H;g	H,J;g	S,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn26914(SB);E 16a,C;V$-127,C
B	m+0(FP),F
B	32(F),F;AU	C;an:g	C,C;V$-32,C
A	l0+8(FP),M
B	F,H;U	ae;ao:B	168a,G;A$1,L;AA	G,L;E	L,L;B	160a,P;AN(L)(P*1),S;A	80a,M;t	M
B	m+0(FP),C
A	l1+12(FP),G
A	156a,F
A	l0+8(FP),J
B	176a,H
A	l2+16(FP),O
ap:A	S,104a;E	S,L;D	3(M),P;K	M,M;A$4,X;u	P,X;E	X,P;A	G,Z;B	P,G;A$3,f;AA	G,f;E	f,f;l	L,f;I	f,$127;AG	aq;A	M,80a;A	X,76a;B	G,168a;B	L,160a;A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn27066(SB);E 16a,C;K	C,C;R	ao
B	m+0(FP),C
A	l2+16(FP),J
A	76a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn27065(SB);E 16a,C;A	104a,F;V	C,F
B	m+0(FP),C
A	l0+8(FP),J
B	176a,H
A	l1+12(FP),Z
A	F,O;A	156a,F;U	au;aq:D-128(S),M;AU	M;g	M,L;I	L,$2;AJ	ar;W	G,G;U	at;ar:A	L,52a;g	M,F;AN(F)(F*1),F;AN	1(F),F;An	F,G;l$-32,G;Ah	G;W$31,G;A	G,132a;A	O,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn27065(SB);E 16a,C;A	132a,F;E	F,G;A$2,F;AA	G,F;A	52a,H;r	H,F;I	C,F;AC	as;A	156a,F
A	l0+8(FP),J
B	176a,H;A	104a,S
A	l1+12(FP),Z
A	C,G
B	m+0(FP),C
U	at;as:A	C,48a;A	F,128a
B	m+0(FP),C
A	l2+16(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn27066(SB);E 16a,C;A	48a,G;V	G,G;A	128a,F;r	F,G;V	G,C;A	156a,F
A	l0+8(FP),J
B	176a,H;A	104a,S
A	l1+12(FP),Z
A	C,G
B	m+0(FP),C
at:D(G)(S*1),O;au:V$32,F;g	F,F;D(F)(F*1),M;I	M,$128;AF	av;g	O,G;A	F,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn26914(SB);E 16a,C
B	m+0(FP),F
B	32(F),F;U	aw;av:V$-127,F;AU	F;g	F,J;g	O,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn26914(SB);E 16a,C;V$-127,C
B	m+0(FP),F
B	32(F),F;AU	C;aw:g	C,C;V$-32,C
A	l0+8(FP),M
B	F,H;U	ae

TEXT ·Fn27227(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;D-16(F),H;A	H,72a;B	32(C),M;A	H,80(C);K	G,G;Y	a0;A	G,S;s$0,(M)(S*1);a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	F,60a;D	8(J),H;A	H,76a;A(H)(M*1),J;D-4(F),G;A$10,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37981(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),M;A	76a,S;A(S)(M*1),J;A	J,S;T(S)(M*1),S;K	S,S;Y	a1;A	60a,S;D-4(S),L;A(M)(L*1),L;T(L)(M*1),L;K	L,L;R	a3
A	l0+8(FP),L
D	16(L),P;A(M)(P*1),P;V$16,P;A(M)(P*1),P;U	aa;a1:A	60a,S;U	a3;a2:W	C,C
A C,r0+16(FP)
c
a3:A	J,64a
A	l0+8(FP),L
D	16(L),P;A(M)(P*1),P;V$16,P;A(M)(P*1),P;U	a5;a4:A	68a,P;V$8,P;A	64a,J;A	60a,S
A	l0+8(FP),L
B	H,M;a5:A	P,X;A(M)(X*1),G;K	G,G;Y	a6;A	P,68a;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;R	a4;A	68a,G;V$4,G;A	G,G;A(G)(H*1),C;A	60a,S;U	a8;a6:
A	l1+12(FP),P
K	P,P;R	a7;W	C,C;U	a8;a7:V$4,L;A(L)(M*1),L;V$-12,S;A	J,(M)(S*1);A	72a,H;A	H,S;A	L,(M)(S*1);B	F,C;A	P,J;A$200,G;A$9827104,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37958(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a2;A	60a,S;W	C,C;a8:A	S,80(F)
A C,r0+16(FP)
c
a9:V$8,P;aa:A	P,X;A(X)(M*1),X;K	X,X;Y	a3;D	4(P),X;A	X,X;A(X)(M*1),X;I	X,C;R	a9;U	a8

TEXT ·Fn27385(SB),$40-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),M;A	H,S;r	M,H;I	H,$65536;AC	a0;N Hp9(SB);U	a9;a0:B	32(C),H;D-32(S),M;A	M,80(C);D	2824(J),L;A(L)(H*1),L;V$228,L;A(L)(H*1),O;B	·_consts+1768(SB),L;V	O,L;A(L)(H*1),L;V$28,L;A	G,P;A(P)(H*1),P;D	24(P),X;A(X)(H*1),X;D-8(S),Z;D	16(P),f;D-16(S),G;D	8(P),F;D-24(S),J;A	P,P;A	M,M;T(H)(L*1),L;A	X,(H)(Z*1);B(f)(H*1),X;B	X,(H)(G*1);B(F)(H*1),X;B	X,(H)(J*1);B(P)(H*1),P;B	P,(H)(M*1);I	O,$-590360;Y	a5;B	·_consts+1776(SB),P;V	O,P;A	L,(H)(P*1);A(Z)(H*1),L;B	·_consts+1784(SB),P;V	O,P;A	L,(H)(P*1);B(G)(H*1),P;B	·_consts+1792(SB),X;V	O,X;B	P,(H)(X*1);B(J)(H*1),P;B	·_consts+1800(SB),X;V	O,X;B	P,(H)(X*1);B(M)(H*1),M;B	·_consts+1808(SB),P;V	O,P;B	M,(H)(P*1);B	64(C),H;E	M,M;k	H,M;y	a8;B	56(C),H;z$4,M;B(H)(M*1),P;B	8(H)(M*1),F;B	Ty8(SB),J;k	P,J;R	a7
B	C,m+0(FP)
A	S,28a;A	O,24a;B(F),H;D	590368(O),G;V$590372,O;A	L,J;N	H
B	m+0(FP),H
I	40(H),$0;R	a4;I	C,$1;Y	a3;B	32(H),G;I	C,$2;R	a1;B	·_consts+1816(SB),F;A	24a,J;V	J,F;A$1,(G)(F*1);I	C,$2;U	a2;a1:A	24a,J;a2:AY	DL;B	·_consts+1824(SB),O;V	O,J;T	DL,F;A	F,(G)(J*1);W	C,C;a3:A	28a,S;A	C,G;B	H,C;U	a6;a4:W	C,C
A C,r0+16(FP)
c
a5:A$8,G;a6:A	S,80(C);A	G,C
A C,r0+16(FP)
c
a7:B	P,C;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:AP	C,C;U	a9

TEXT ·Fn27622(SB),$40-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
A	80(C),F;D-16(F),H;A	J,M;Am$31,J;A	J,S;NOTL	J;W	M,S;V	S,J;A	J,S;Am$3,J;B	32(C),L;A	H,80(C);K	J,J;Y	a0;A	J,J;AN(J)(J*1),J;AN	1(J),J;An	J,J;l$-32,J;Ah	J;W$31,J;U	a1;a0:W	J,J;a1:K	J,J;Y	a2;D	2(J),H;E	H,H;A	G,P;B	H,G;A$-2,X;AA	G,X;U	a3;a2:A	G,P;W	X,X;a3:
B	C,m+0(FP)
A	M,28a
A	O,l2+16(FP)
A	F,12a;D-4(F),H;A	H,H;V	X,S;A	S,(L)(H*1);D-4(F),H;D	58(P),S;A	S,S;g(L)(S*1),X;A	X,Z;w$4,X;A(L)(H*1),H;V$4,X;D	54(P),f;W	G,G;U	a5;a4:D	1(C),G;V$2,f;A	12a,F;A	28a,M;a5:A	G,0a;A	f,C;w$31,M;g(L)(C*1),F;I	G,M;AC	a6;D-32768(F),M;AU	M;E	X,O;B	O,G;Am	G,M;V	M,F
A	l2+16(FP),O
A	F,M;U	a7;a6:E	X,M;B	M,G;A	F,M;w	G,F;r	F,M;a7:AH	M,(L)(C*1);A	0a,C;K	C,C;R	a4;A	P,28a;g(L)(S*1),C;D	22(P),F;A	F,F;I	Z,$32;Ag	R8B;T	R8B,M;V	M,C;AH	C,(L)(S*1);g(L)(F*1),C;A	C,M;w$4,C;V$5,C;A	P,G;W	S,S;U	a9;a8:t	S;V$2,P;A	28a,G;a9:A	P,X;g(L)(X*1),Z;I	J,S;AT	aa;D-32768(Z),f;AU	f;E	C,O;B	O,G;Am	G,f;D(Z)(f*1),O;A	O,f
A	l2+16(FP),O
U	ab;aa:E	C,f;B	f,G;A	Z,f;w	G,Z;r	Z,f;ab:AH	f,(L)(X*1);I	S,$9;R	a8;A	H,4a;g(L)(F*1),C;A	H,S;Am$3,H;I	M,$32;Ag	R8B;T	R8B,M;V	M,C;AH	C,(L)(F*1);K	J,J;Y	ac;A	28a,C;D	78(C),F;W	G,G;U	aw;ac:A	28a,C;D	76(C),F;A	F,F;g(L)(F*1),M;A	M,P;w$4,M;V$4,M;D	72(C),X;W	G,G;U	ae;ad:D	1(S),G;V$2,X;A	4a,S;ae:A	G,20a;A	X,Z;v	SIB,f;g(L)(Z*1),S;I	G,f;AC	af;D-32768(S),f;AU	f;E	M,C;B	C,G;Am	G,f;D(S)(f*1),C;A	C,f;A	28a,C;U	ag;af:E	M,f;B	f,G;A	S,f;w	G,S;r	S,f;ag:AH	f,(L)(Z*1);A	20a,S;K	S,S;R	ad;g(L)(F*1),M;I	P,$32;Ag	R9B;T	R9B,S;V	S,M;AH	M,(L)(F*1);ah:K	O,O;AZ	ak;K	J,J;Y	ai;D	44(C),F;U	aj;ai:V	H,H;D(H)(H*4),H;D(H)(C*1),F;D	24(F),F;aj:D	8(F),H;A	H,H;g(L)(H*1),M;A	M,S;w$4,M;V$5,M;A	4a,P;W	G,G;U	am;ak:A	12a,C
B	m+0(FP),G
A	C,80(G)
c
al:D	1(P),G;V$2,F;A	Z,P;am:A	G,16a;A	F,X;A	P,Z;w$1,P;q$3,P;g(L)(X*1),f;I	G,P;AC	an;D-32768(f),P;AU	P;E	M,C;B	C,G;Am	G,P;D(f)(P*1),C;A	C,P;A	28a,C;U	ao;an:E	M,P;B	P,G;A	f,P;w	G,f;r	f,P;ao:AH	P,(L)(X*1);A	16a,P;I	P,$2;R	al;g(L)(H*1),F;I	S,$32;Ag	R8B;T	R8B,M;V	M,F;AH	F,(L)(H*1);K	O,O;Y	ak;K	J,J;Y	ap;A$66,G;U	aq;ap:A$60,G;aq:D(G)(C*1),F;D	4(F),F;A	F,F;g(L)(F*1),J;A	J,H;w$4,J;V	G,C;V$4,J;W	G,G;U	as;ar:D	1(Z),G;V$2,C;A	M,Z;as:A	C,O;A	Z,M;q$1,Z;g(L)(O*1),S;I	G,Z;AC	at;D-32768(S),P;AU	P;E	J,X;A	G,Z;B	X,G;Am	G,P;V	P,S;U	au;at:E	J,P;A	G,X;B	P,G;A	S,Z;w	G,Z;r	Z,S;A	X,Z;au:AH	S,(L)(O*1);K	Z,Z;R	ar;g(L)(F*1),C;I	H,$32;Ag	CL;T	CL,G;V	G,C;AH	C,(L)(F*1);U	ak;av:g(L)(M*1),P;A	8a,G;t	G;D	6(Z),F;I	X,$32;Ag	R12B;T	R12B,X;V	X,P;AH	P,(L)(M*1);A	C,H
A	l2+16(FP),O
A	4a,S;A	28a,C;aw:I	J,G;Y	ah;A	G,8a;D	4(F),M;A	M,M;g(L)(M*1),P;A	P,X;w$4,P;V$4,P;A	F,Z;W	f,f;U	ay;ax:t	f;V$2,F;A	8a,G;A	C,H
A	l2+16(FP),O
A	4a,S;ay:A	F,S;E	G,C;B	C,G;A	H,C;w	G,H;q$1,H;g(L)(S*1),G;A	G,24a;I	f,H;AC	az;D-32768(G),H;AU	H;E	P,O;B	O,G;Am	G,H;A	24a,O;V	O,H;U	b0;az:E	P,H;B	H,G;A	24a,O;A	O,H;w	G,O;r	O,H;b0:AH	H,(L)(S*1);K	f,f;R	ax;U	av

TEXT ·Fn29444(SB),$0-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),C;D	240(J),F;U	a1;a0:D	216(F),H;A	H,H;AW	X3,(C)(H*1);V$240,F;a1:I	G,F;y	a8;D-224(F),H;A	H,H;AW(C)(H*1),X0;D	16(F),H;A	H,H;AW(C)(H*1),X1;D	32(F),H;A	H,H;AW(C)(H*1),X2;MOVUPS	X1,X3;SUBSD	X2,X1;MULSD	X0,X1;AW	·gcf64_3f50624dd2f1a9fc(SB),X2;Ac	X2,X1;y	a2;SQRTSD	X1,X1;U	a3;a2:AW	·gcf64_3fa030dc4ea03a72(SB),X1;a3:D	208(F),H;A	H,H;AW(C)(H*1),X4;SUBSD	X4,X0;Ac	X2,X0;AF	a4;AW	·gcf64_3f50624dd2f1a9fc(SB),X0;a4:SUBSD	X4,X3;Ac	X2,X3;AF	a5;AW	·gcf64_3f50624dd2f1a9fc(SB),X3;a5:DIVSD	X0,X1;DIVSD	X3,X0;SQRTSD	X0,X0;MULSD	X1,X0;AW	·gcf64_3ff0000000000000(SB),X1;Ac	X1,X0;y	a6;AW	·gcf64_3ff0000000000000(SB),X3;U	a7;a6:MOVUPS	X0,X3;a7:XORPS	X4,X4;Ac	X0,X4;y	a0;XORPS	X3,X3;U	a0;a8:D	216(J),G;B$4607182418800017408,F;B	F,(C)(G*1)
c

TEXT ·Fn29478(SB),$88-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;I	J,$7;Y	a0;W	H,H;U	a7;a0:A	O,H;g(H)(F*1),H;A	G,M;g(M)(F*1),F;V$5,H;g	H,G;V$5,F;g	F,O;A$16,J;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn27485(SB);E 24a,C;W	G,G;W	F,F;A$-1,J;U	a2;a1:D	1(O),G;A	H,J;a2:E	F,H;K	G,G;A$1,M;u	G,M;E	M,M;A	G,O;B	M,G;A$3,S;AA	G,S;E	S,S;l	H,S;I	S,$16;AC	a3;A$1,F;AA	G,F;E	F,F;l	H,F;D	1(J),H;I	C,F;AC	a1;I	H,$1;A$1,F;Aj	F,H;D(O)(H*1),F;D	1(F),F;U	a6;a3:D-16(F),H;AU	H;g	H,M;I	M,$2;AD	a4;r	F,C;g	C,F;g	H,H;AN(H)(H*1),H;AN	1(H),H;An	H,H;l$-32,H;Ah	H;W$31,H;E	H,G;A$2,S;AA	G,S;r	M,S;I	F,S;Aq	DL;T	DL,F;V	H,F;U	a5;a4:W	F,F;a5:V	O,F;a6:
B	m+0(FP),C
B	32(C),H
A	l1+12(FP),G
A	l2+16(FP),O
A	F,J;B	H,F;A	J,H;a7:A	H,68a;D	2(O),H;g(H)(F*1),H;D	2(G),M;g(M)(F*1),F;V$23,H;g	H,G;V$23,F;g	F,O;A$32,J;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn27485(SB);E 24a,C;W	G,G;W	F,F;A$-1,J;U	a9;a8:A	M,G;A	H,J;a9:E	F,H;D	1(G),M;K	G,G;A$2,S;u	M,S;E	S,S;A	G,O;B	S,G;A$3,L;AA	G,L;E	L,L;l	H,L;I	L,$32;AC	aa;A$1,F;AA	G,F;E	F,F;l	H,F;D	1(J),H;I	C,F;AC	a8;I	H,$1;A$1,F;Aj	F,H;D(O)(H*1),F;D	2(F),F;U	ad;aa:D-32(F),H;AU	H;g	H,M;I	M,$2;AD	ab;r	F,C;g	C,F;g	H,H;AN(H)(H*1),H;AN	1(H),H;An	H,H;l$-32,H;Ah	H;W$31,H;E	H,G;A$2,S;AA	G,S;r	M,S;I	F,S;Aq	DL;T	DL,F;V	H,F;U	ac;ab:W	F,F;ac:V	O,F;ad:A	F,64a
B	m+0(FP),C
B	32(C),F
A	l2+16(FP),H
V$4,H;g(H)(F*1),H
A	l1+12(FP),M
V$4,M;g(M)(F*1),F;V$17,H;g	H,G;V$17,F;g	F,O;A$64,J;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn27485(SB);E 24a,C;W	G,G;W	F,F;A$-1,J;U	af;ae:D	1(O),G;A	H,J;af:E	F,H;D	2(G),M;K	G,G;A$3,S;u	M,S;E	S,M;A	G,O;B	M,G;A$3,S;AA	G,S;E	S,S;l	H,S;I	S,$64;AC	ag;A$1,F;AA	G,F;E	F,F;l	H,F;D	1(J),H;I	C,F;AC	ae;I	H,$1;A$1,F;Aj	F,H;D(O)(H*1),F;D	3(F),F;U	aj;ag:D-64(F),H;AU	H;g	H,M;I	M,$2;AD	ah;r	F,C;g	C,F;g	H,H;AN(H)(H*1),H;AN	1(H),H;An	H,H;l$-32,H;Ah	H;W$31,H;E	H,G;A$2,S;AA	G,S;r	M,S;I	F,S;Aq	DL;T	DL,F;V	H,F;U	ai;ah:W	F,F;ai:V	O,F;aj:A	68a,H;A	64a,M;V	M,H
B	m+0(FP),C
B	32(C),M;V	H,F
A	l0+8(FP),H
I	H,$7;R	aq;A	F,76a
A	l2+16(FP),F
V$16,F;g(F)(M*1),F
A	l1+12(FP),H
V$16,H;g(H)(M*1),H;V$5,F;g	F,G;D	5(H),F;g	F,O;A$16,J;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn27485(SB);E 24a,C;W	G,G;W	F,F;A$-1,J;U	al;ak:D	1(O),G;A	H,J;al:E	F,H;K	G,G;A$1,M;u	G,M;E	M,M;A	G,O;B	M,G;A$3,S;AA	G,S;E	S,S;l	H,S;I	S,$16;AC	am;A$1,F;AA	G,F;E	F,F;l	H,F;D	1(J),H;I	C,F;AC	ak;I	H,$1;A$1,F;Aj	F,H;D(O)(H*1),F;D	1(F),F;U	ap;am:D-16(F),H;AU	H;g	H,M;I	M,$2;AD	an;r	F,C;g	C,F;g	H,H;AN(H)(H*1),H;AN	1(H),H;An	H,H;l$-32,H;Ah	H;W$31,H;E	H,G;A$2,S;AA	G,S;r	M,S;I	F,S;Aq	DL;T	DL,F;V	H,F;U	ao;an:W	F,F;ao:V	O,F;ap:
B	m+0(FP),C
B	32(C),M;A	76a,H;V	H,F;aq:A	F,72a
A	l2+16(FP),F
V$18,F;g(F)(M*1),F
A	l1+12(FP),H
V$18,H;g(H)(M*1),H;V$23,F;g	F,G;D	23(H),F;g	F,O;A$32,J;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn27485(SB);E 24a,C;W	G,G;W	F,F;A$-1,J;U	as;ar:A	M,G;A	H,J;as:E	F,H;D	1(G),M;K	G,G;A$2,S;u	M,S;E	S,S;A	G,O;B	S,G;A$3,L;AA	G,L;E	L,L;l	H,L;I	L,$32;AC	at;A$1,F;AA	G,F;E	F,F;l	H,F;D	1(J),H;I	C,F;AC	ar;I	H,$1;A$1,F;Aj	F,H;D(O)(H*1),F;D	2(F),F;U	aw;at:D-32(F),H;AU	H;g	H,M;I	M,$2;AD	au;r	F,C;g	C,F;g	H,H;AN(H)(H*1),H;AN	1(H),H;An	H,H;l$-32,H;Ah	H;W$31,H;E	H,G;A$2,S;AA	G,S;r	M,S;I	F,S;Aq	DL;T	DL,F;V	H,F;U	av;au:W	F,F;av:V	O,F;aw:A	F,60a
B	m+0(FP),C
B	32(C),F
A	l2+16(FP),H
V$20,H;g(H)(F*1),H
A	l1+12(FP),M
V$20,M;g(M)(F*1),F;V$17,H;g	H,G;V$17,F;g	F,O;A$64,J;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn27485(SB);E 24a,C;W	G,G;W	F,F;A$-1,J;U	ay;ax:D	1(M),G;ay:E	F,H;D	2(G),O;K	G,G;A$3,M;u	O,M;E	M,O;A	G,M;B	O,G;A$3,S;AA	G,S;E	S,S;l	H,S;I	S,$64;AC	az;A$1,F;AA	G,F;E	F,F;l	H,F;t	J;I	C,F;AC	ax;I	J,$1;A$1,G;Aj	G,J;D(M)(J*1),G;D	3(G),G;U	b2;az:D-64(F),J;AU	J;g	J,H;I	H,$2;AD	b0;r	F,C;g	C,F;g	J,J;AN(J)(J*1),J;AN	1(J),J;An	J,J;l$-32,J;Ah	J;W$31,J;E	J,G;A$2,O;AA	G,O;r	H,O;I	F,O;Aq	DL;T	DL,F;V	J,F;U	b1;b0:W	F,F;b1:D(F)(M*1),G;b2:A	72a,F;A	60a,J;V	J,F;D(G)(F*1),C
A C,r0+24(FP)
c

TEXT ·Fn29618(SB),$96-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;A	80(C),S;A	S,68a;D-16(S),L;A	L,80(C);B	·_consts+1832(SB),L;V	J,L;A(L)(F*1),L;A(L)(F*1),O;D	2(O),L;T(F)(L*1),L;I	L,$19;Y	a0;I	L,$21;R	a2;a0:D	155(O),P;g(F)(P*1),F;D-4(S),P;D	16(O),X;w$4,F;q$3,F;V$-21,L;T	R10B,L;D	11376(J),M;D	12(O),Z;A	Z,84a;V$-4,S;A	S,80a;I	L,$2;Ag	R9B;T	R9B,S;D(S)(F*1),H;A	P,J;A$1,G;A	X,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn27629(SB)
B	m+0(FP),F
B	32(F),S;A	84a,L;A(S)(L*1),L;A	80a,P;A(S)(P*1),S;I	S,L;Y	a1;B	F,C;A	68a,S;U	a8;a1:B	F,C;A	68a,S;W	G,G;U	aa;a2:A	O,72a;I	L,$24;Y	a6;A	L,P;q$253,L;I	L,$20;Y	a4;I	P,$16;R	a8;D	155(O),L;g(F)(L*1),H;D-4(S),F;V$16,O;w$4,H;q$3,H;D	11376(J),M;A	F,J;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn27629(SB)
B	m+0(FP),F
B	32(F),S;A	72a,L;V$8,L;A(S)(L*1),L;A	68a,P;D-4(P),X;A(S)(X*1),S;I	S,L;R	a3;B	F,C;A	P,S;W	G,G;U	aa;a3:B	F,C;A	P,S;U	a8;a4:D	155(O),L;g(F)(L*1),F;D-4(S),L;D	16(O),X;w$4,F;q$3,F;V$-21,P;T	R11B,P;D	11376(J),M;D	8(O),Z;A	Z,84a;V$-4,S;A	S,80a;I	P,$2;Ag	R9B;T	R9B,S;D(S)(F*1),H;A	L,J;W	G,G;A	X,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn27629(SB)
B	m+0(FP),F
B	32(F),S;A	84a,L;A(S)(L*1),L;A	80a,P;A(S)(P*1),S;I	S,L;Y	a5;B	F,C;A	68a,S;U	a8;a5:B	F,C;A	68a,S;W	G,G;U	aa;a6:
A	J,l0+8(FP)
D	155(O),L;g(F)(L*1),H;D-4(S),F;V$16,O;w$4,H;q$3,H;D	11376(J),M;A	M,76a;A	F,J;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn27629(SB)
B	m+0(FP),C
B	32(C),F;B	·_consts+1832(SB),S
A	l0+8(FP),L
V	L,S;A(S)(F*1),S;A(F)(S*1),O;D	155(O),S;g(F)(S*1),S;D	2(O),L;T(F)(L*1),F;A	68a,J;D-8(J),L;V$16,O;w$4,S;q$3,S;V$-21,F;T	DL,F;A	72a,P;V$8,P;A	P,84a;D-4(J),P;A	P,80a;I	F,$2;Ag	DL;T	DL,F;D(F)(S*1),H;A	L,J;A$1,G;A	76a,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn27629(SB)
B	m+0(FP),F
B	32(F),S;A	84a,L;A(S)(L*1),L;A	80a,P;A(S)(P*1),P;I	P,L;R	a7;B	F,C;A	68a,S;W	G,G;U	aa;a7:A	72a,G;V$12,G;A(S)(G*1),G;A	68a,J;D-8(J),H;A(H)(S*1),H;I	H,G;Y	a9;B	F,C;A	J,S;a8:A$1,G;U	aa;a9:B	F,C;A	J,S;W	G,G;aa:A	S,80(C);A	G,C
A C,r0+16(FP)
c

TEXT ·Fn2983(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;B	F,64a;W	G,G;A$88,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB)
A	l1+12(FP),J
K	J,J;R	a0
B	m+0(FP),C
B	64a,F;U	a3;a0:
B	m+0(FP),C
A$9072615,G;A$4,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C
B	m+0(FP),F
B	32(F),H;K	C,C;R	a1;B	F,C;B	H,F;U	a3;a1:D	8(C),M;T(M)(H*1),M;I	M,$10;R	a2;A	C,S;A(H)(S*1),C;D	16(C),S;T(S)(H*1),M;V$8,C;a2:T	R8B,M;I	M,$4;Y	a5;B	F,C;W	J,J;A$8192,G;A$9435162,O;A	J,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F;a3:B	F,64a
A	l0+8(FP),J
W	G,G;A$88,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB)
A	l0+8(FP),F
D	16(F),H;B$-4417276706812531889,M;B	64a,S;B	M,(S)(H*1);D	8(F),H;B$6983438078262162902,M;B	M,(S)(H*1);V$32,F;B$7046029288634856825,H;B	H,(S)(F*1)
c
a4:
c
a5:B	H,72a;A	C,M;B(H)(M*1),H;B	H,56a;B	F,C
A	l0+8(FP),J
W	G,G;A$88,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB)
A	l0+8(FP),F
D	24(F),H;B	56a,M;B	72a,S;B	M,(S)(H*1);D	16(F),H;B$-4417276706812531889,L;l	M,L;B	L,(S)(H*1);D	8(F),H;B$6983438078262162902,L;l	M,L;B	L,(S)(H*1);V$32,F;B$7046029288634856825,H;l	M,H;B	H,(S)(F*1)
c

TEXT ·Fn29884(SB),$32-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),C;B	·_consts+1840(SB),F;B	·_consts+1848(SB),H;B	·_consts+1856(SB),M;B	·_consts+1864(SB),S;A(F)(C*1),F;A(H)(C*1),H;A(M)(C*1),M;A	M,0a;A(S)(C*1),S;V$-2,J;A$16,L;U	a1;a0:V	G,J;AK	L;a1:A	J,P;T(P)(C*1),P;D	3(J),X;A	X,X;T(X)(C*1),X;r	X,P;D(P)(S*1),X;A	X,X;T(X)(C*1),X;D	1(J),Z;A	Z,Z;B	Z,16a;T(Z)(C*1),f;A	f,4a;D	2(J),Z;A	Z,Z;B	Z,8a;T(Z)(C*1),Z;r	Z,f;V	S,f;A	f,f;T(f)(C*1),f;D(X)(f*4),X;D(O)(O*1),f;AE$1,f;I	X,f;AG	a2;V	M,P;A	P,P;l	C,P;v(P),P;A	4a,X;A	Z,f;r	X,Z;D(Z)(Z*2),Z;D(Z)(P*1),M;D	4(M),M;Am$3,M;V	H,M;A	M,M;l	C,M;v(M),M;D(Z)(P*1),P;D	3(P),P;Am$3,P;V	H,P;A	P,P;l	C,P;v(P),P;V	F,X;V	X,P;A	P,P;T(P)(C*1),P;B	16a,X;s	R11B,(C)(X*1);r	M,f;D(f)(F*1),M;A	M,M;T(M)(C*1),M;B	8a,P;s	R8B,(C)(P*1);A	0a,M;a2:I	L,$1;R	a0
c

TEXT ·Fn3030(SB),$88-12
Q
B m+0(FP),C
E l0+8(FP),J
A	80(C),G;A	96(C),F;A	G,H;r	F,G;I	G,$65536;AZ	a1
B	C,m+0(FP)
A	H,76a;B	32(C),F;D-2096(H),M;A	M,72a;A	M,80(C);B	·_consts+160(SB),S;A(S)(F*1),S;K	S,S;Y	a0;B	·_consts+168(SB),L;A(L)(F*1),L;D-2048(H),P;V$24,L;AA$5,S;U	a6;a0:D-2048(H),G;U	a3;a1:N Hp9(SB);a2:AP	C,C;U	a2;a3:A	G,G;s$0,(F)(G*1);B C,(d);N ·gcasmFwdFn9005(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F;A	76a,G;D-2076(G),H;A$9066992,(F)(H*1);D-2080(G),H;A$8466735,(F)(H*1);V$-2080,G;A$2,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn9007(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F;A	72a,G;A	G,H;A$8589646,(F)(H*1);A	76a,H;D-2092(H),O;V$-2048,H;A	H,(F)(O*1);A$2,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn9007(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B C,(d);N ·gcasmFwdFn9008(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;A	76a,C;A	C,80(G)
c
a4:
c
a5:V$-32,S;V$32,L;a6:D-16(L),X;A	X,X;T(F)(X*1),X;K	X,X;Y	a7;A	L,64a;A	S,60a;A	P,68a;A	L,M;A(F)(M*1),M;D-2064(H),S;V$20,M;A	M,(F)(S*1);A	H,G;r	P,G;V$-2064,H;A	P,J;A$9604756,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11086(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),M;A	68a,S;D(C)(S*1),P;B	F,C;A	76a,H;A	60a,S;A	64a,L;B	M,F;A	72a,M;a7:I	S,$32;R	a5;A	P,G;U	a3

TEXT ·Fn30487(SB),$0-32
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
B	32(C),C;A	O,G;A(G)(C*1),G;A	H,F;A(F)(C*1),F;D(F)(G*1),J;g	J,J;A	M,L;A	J,(C)(L*1);I	S,$1;Y	a1;D-1(S),L;AI$0,L;AJ	a0;D	4(O),P;D	4(H),X;A(X)(C*1),F;V	F,G;V(C)(P*1),G;g	G,J;D	4(M),G;A	J,(C)(G*1);V$4,O;V$4,H;V$4,M;D-2(S),L;a0:I	S,$2;Y	a1;D	8(O),G;V$8,H;D	8(M),O;U	a3;a1:
c
a2:V$-2,L;V$8,G;V$8,H;V$8,O;A	F,J;A	S,F;a3:r	F,J;D-4(H),F;A	F,F;A(F)(C*1),F;D-4(G),M;A	M,M;A(M)(C*1),M;D-4(O),S;A	S,S;V	J,F;V	M,F;g	F,F;A	F,(C)(S*1);A	G,F;A	H,S;A(C)(S*1),S;V	M,J;V	S,J;V(C)(F*1),J;g	J,F;A	O,J;A	F,(C)(J*1);I	L,$2;R	a2;U	a1

TEXT ·Fn30536(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;D	420(J),F;A(F)(G*1),F;V$12,F;A(F)(G*1),F;K	F,F;Y	a0;W	G,G;U	ai;a0:D	76(J),F;A(F)(G*1),F;K	F,F;Y	a1;W	G,G;U	ai;a1:D	300(J),F;A(F)(G*1),F;K	F,F;Y	a2;W	G,G;U	ai;a2:D	40(J),F;A(F)(G*1),F;I	F,$3;Y	a3;W	G,G;U	ai;a3:D	36(J),F;A(F)(G*1),F;I	F,$3;Y	a4;W	G,G;U	ai;a4:D	44(J),F;A(F)(G*1),F;D-6(F),H;I	H,$10;AD	a5;I	F,$2;R	a6;a5:D	120(J),H;A(G)(H*1),H;B	·_consts+1872(SB),O;D(O)(F*4),F;A	F,F;A(F)(G*1),F;I	F,H;Y	a7;W	G,G;U	ai;a6:I	F,$16;R	ah;D	120(J),F;A(G)(F*1),F;I	F,$3;R	ag;a7:D	216(J),F;A(F)(G*1),F;D	8(F),H;A(H)(G*1),H;I	H,$2;Y	a8;W	G,G;U	ai;a8:D	92(F),H;A(H)(G*1),H;I	H,$1;Y	a9;W	G,G;U	ai;a9:D	176(F),H;A(H)(G*1),H;I	H,$1;Y	aa;W	G,G;U	ai;aa:D	12(F),H;A(H)(G*1),H;I	H,$2;AT	ab;W	G,G;U	ai;ab:D	96(F),H;A(H)(G*1),H;I	H,$1;Y	ac;W	G,G;U	ai;ac:D	180(F),H;A(H)(G*1),H;I	H,$1;Y	ad;W	G,G;U	ai;ad:D	36(F),H;A(H)(G*1),H;V$316,J;A(J)(G*1),J;I	J,H;Y	ae;W	G,G;U	ai;ae:D	120(F),J;A(J)(G*1),J;I	J,H;Y	af;W	G,G;U	ai;af:V$204,F;A(F)(G*1),G;I	G,H;AR	CL;T	CL,G;U	ai;ag:W	G,G;U	ai;ah:W	G,G;ai:A	G,C
A C,r0+16(FP)
c

TEXT ·Fn30582(SB),$72-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
E l6+32(FP),L
A	80(C),P;A	96(C),X;A	P,Z;r	X,P;I	P,$65536;AC	a0;N Hp9(SB);U	ae;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	S,l5+28(FP)
B	32(C),P;D-32(Z),X;A	X,80(C);D	432(J),X;A(X)(P*1),X;A	X,48a;D	32(X),Z;A	Z,60a;A(Z)(P*1),f;K	f,f;Y	a1;D	20(X),F;A(F)(P*1),F;U	a2;a1:D	16(X),L;D	28(X),f;D	24(X),F;D	4(J),M;A(M)(P*1),M;V$28,M;l	P,M;E(M),M;B	64(C),S;A(L)(P*1),L;A(f)(P*1),f;A(F)(P*1),P;k	S,M;y	ad;B	56(C),S;z$4,M;B(M)(S*1),F;B	8(M)(S*1),S;B	Ty2(SB),Z;k	F,Z;R	ac
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
B(S),X;A	L,G;A	f,O;A	P,H;A$1,M;B	S,F;N	X
B	m+0(FP),S
I	40(S),$0;R	a3;B	32(S),P;A	48a,X;D	20(X),Z;A	C,(P)(Z*1);A	60a,Z;A(Z)(P*1),f
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	l5+28(FP),S
A	C,F
B	m+0(FP),C
a2:D	24(X),M;D	452(J),L;A(L)(P*1),L;V$4,L;l	P,L;E(L),L;B	64(C),S;A(P)(M*1),P;k	S,L;y	ab;A	M,56a;B	56(C),S;z$4,L;B(L)(S*1),M;B	8(L)(S*1),S;A	f,L;B	Ty9(SB),f;k	M,f;R	aa;A	L,52a;B(S),Z;V$32,X;A	F,M;A	P,L;B	S,F;A	X,S;N	Z
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),M;A	60a,S;A(S)(M*1),H;A	52a,L;I	L,H;AJ	a5;A	48a,P;D	20(P),X
A	l0+8(FP),J
D	460(J),Z;A(Z)(M*1),Z;V$4,Z;l	M,Z;E(Z),Z;B	64(C),f;A(X)(M*1),M;r	L,H;k	f,Z;y	a9;B	56(C),X;z$4,Z;B(Z)(X*1),f;B	8(Z)(X*1),F;B	Ty10(SB),X;k	f,X;R	a8;A	H,44a;B(F),S;D(M)(L*4),G;W	O,O;N	S
B	m+0(FP),M
I	40(M),$0;Y	a4;a3:
c
a4:B	32(M),C
A	l5+28(FP),G
A	G,G;A	44a,F;V	F,(C)(G*1);A	60a,G;A(G)(C*1),H;U	a6;a5:A	S,G;B	M,F;B	C,M;B	F,C;a6:A	56a,F;A(C)(F*1),F;I	H,F;AD	a7;A$0,(C)(G*1);A	48a,G;V$28,G;V	F,(C)(G*1);a7:V$32,80(M)
c
a8:B	f,C;B	X,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);aa:B	M,C;B	f,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:B	F,C;B	Z,J;B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);ae:U	ae

TEXT ·Fn30586(SB),$72-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
E l6+32(FP),L
A	80(C),P;A	96(C),X;A	P,Z;r	X,P;I	P,$65536;AC	a0;N Hp9(SB);U	ae;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	S,l5+28(FP)
B	32(C),P;D-32(Z),X;A	X,80(C);D	432(J),X;A(X)(P*1),X;A	X,48a;D	32(X),Z;A	Z,60a;A(Z)(P*1),f;K	f,f;Y	a1;D	20(X),F;A(F)(P*1),F;U	a2;a1:D	16(X),L;D	28(X),f;D	24(X),F;D	4(J),M;A(M)(P*1),M;V$28,M;l	P,M;E(M),M;B	64(C),S;A(L)(P*1),L;A(f)(P*1),f;A(F)(P*1),P;k	S,M;y	ad;B	56(C),S;z$4,M;B(M)(S*1),F;B	8(M)(S*1),S;B	Ty2(SB),Z;k	F,Z;R	ac
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
B(S),X;A	L,G;A	f,O;A	P,H;A$1,M;B	S,F;N	X
B	m+0(FP),S
I	40(S),$0;R	a3;B	32(S),P;A	48a,X;D	20(X),Z;A	C,(P)(Z*1);A	60a,Z;A(Z)(P*1),f
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
A	l5+28(FP),S
A	C,F
B	m+0(FP),C
a2:D	24(X),M;D	452(J),L;A(L)(P*1),L;V$8,L;l	P,L;E(L),L;B	64(C),S;A(P)(M*1),P;k	S,L;y	ab;A	M,56a;B	56(C),S;z$4,L;B(L)(S*1),M;B	8(L)(S*1),S;A	f,L;B	Ty9(SB),f;k	M,f;R	aa;A	L,52a;B(S),Z;V$32,X;A	F,M;A	P,L;B	S,F;A	X,S;N	Z
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),M;A	60a,S;A(S)(M*1),H;A	52a,L;I	L,H;AJ	a5;A	48a,P;D	20(P),X
A	l0+8(FP),J
D	460(J),Z;A(Z)(M*1),Z;V$8,Z;l	M,Z;E(Z),Z;B	64(C),f;A(X)(M*1),M;r	L,H;k	f,Z;y	a9;B	56(C),X;z$4,Z;B(Z)(X*1),f;B	8(Z)(X*1),F;B	Ty10(SB),X;k	f,X;R	a8;A	H,44a;B(F),S;D(M)(L*4),G;W	O,O;N	S
B	m+0(FP),M
I	40(M),$0;Y	a4;a3:
c
a4:B	32(M),C
A	l5+28(FP),G
A	G,G;A	44a,F;V	F,(C)(G*1);A	60a,G;A(G)(C*1),H;U	a6;a5:A	S,G;B	M,F;B	C,M;B	F,C;a6:A	56a,F;A(C)(F*1),F;I	H,F;AD	a7;A$0,(C)(G*1);A	48a,G;V$28,G;V	F,(C)(G*1);a7:V$32,80(M)
c
a8:B	f,C;B	X,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);aa:B	M,C;B	f,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:B	F,C;B	Z,J;B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);ae:U	ae

TEXT ·Fn30995(SB),$0-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;V$532,J;A(J)(F*1),J;K	J,J;Y	a1;A	J,H;A(F)(H*1),H;K	H,H;Y	a0
A	G,l1+12(FP)
D	4(J),M;V$136,J;A(M)(F*1),M;A(J)(F*1),J;W	C,C;W	S,S;U	a2;a0:A$-1,C
A C,r0+24(FP)
c
a1:A$6,C
A C,r0+24(FP)
c
a2:K	M,M;R	a3;A$65536,X;U	aa;a3:A	O,L;W	P,P;A$65536,X;U	a5;a4:V$4,O;a5:I	G,P;AF	a6;w$1,X;U	a8;a6:A	O,Z;A(F)(Z*1),Z;E	P,f;B	f,G;A	S,f;w	G,S;D-65536(Z),G;AU	G;K$1,S;u	Z,G;K	G,G;AT	a9;I	G,$65535;y	a7
A	l1+12(FP),G
A	f,S;U	a8;a7:A	G,S;A	X,X;Au	S,X;l$32768,X;Ak$16,X
A	l1+12(FP),G
A	f,S;a8:t	P;I	M,P;R	a4;A	L,O;U	aa;a9:
A	l1+12(FP),G
A	L,O;A	f,S;W	X,X;aa:D(J)(S*4),L;A	L,L;A(F)(L*1),P;I	P,X;Y	ab;A	X,(F)(L*1);A$1,C;ab:t	S;I	H,S;R	a2;D-1(C),G;v	CL,C
A C,r0+24(FP)
c

TEXT ·Fn31577(SB),$56-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),M;A	80(C),H;A	H,28a;D-16(H),S;A	S,80(C);D	8(O),S;A	S,44a;B$0,(M)(S*1);A	O,L;B$0,(M)(L*1);D	4(J),L;A(L)(M*1),P;D	128(P),X;A(X)(M*1),X;V$52,X;A(X)(M*1),X;K	X,X;R	a9;I	G,$255;y	a0;A$18,G;U	a4;a0:D	532(J),P;A(P)(M*1),P;D	1188(P),X;A(X)(M*1),Z;K	Z,Z;R	a1;A$18,G;U	a4;a1:D	3084(P),Z;A(M)(Z*1),Z;l	Z,M;E(M),M;B	64(C),Z;k	Z,M;y	ae;B	56(C),Z;z$4,M;B(M)(Z*1),f;B	8(M)(Z*1),F;B	Ty3(SB),M;k	f,M;R	ad
A	J,l0+8(FP)
A	L,40a;A	P,32a;A	X,36a;B(F),H;A	G,J;N	H
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),M;A	32a,S;V$20,S;A(S)(M*1),S;K	S,S;Y	a2;A	36a,L;A(L)(M*1),L;W	F,F;U	a6;a2:B	G,C;A	28a,H;A$18,G;U	a4;a3:W	C,C
A C,r0+24(FP)
c
a4:A	H,80(C);A	G,C
A C,r0+24(FP)
c
a5:V$2,L;A	P,F;a6:A	L,P;g(M)(P*1),P;I	C,P;Y	a7;D	1(F),P;I	S,P;R	a5;B	G,C;A	28a,H;A$18,G;U	a4;a7:K	F,F;AC	a8;B	G,C;A	28a,H;A$18,G;U	a4;a8:A	40a,S;A(S)(M*1),P;B	G,C
A	l0+8(FP),J
A	28a,H
A	l2+16(FP),O
A	44a,S;A	F,G;a9:D	596(J),L;l	L,M;E(M),M;B	64(C),L;k	L,M;y	ac;B	56(C),L;z$4,M;B(M)(L*1),X;B	8(M)(L*1),F;B	Ty4(SB),J;k	X,J;R	ab;B(F),M;D-4(H),O;V$-8,H;A	P,J;N	M
B	m+0(FP),M
I	40(M),$0;R	a3;K	C,C;Y	aa;A	28a,H;A	C,G;B	M,C;U	a4;aa:B	32(M),F;A	28a,H;D-4(H),J;A(J)(F*1),J
A	l2+16(FP),O
D	4(O),S;A	J,(F)(S*1);V$12,O;A	J,(F)(O*1);D-8(H),O;A(O)(F*1),O;V	J,O;K	J,J;A$0,J;u	O,J;A	44a,O;A	J,(F)(O*1);B	M,C;W	G,G;U	a4;ab:B	X,C;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:B	f,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);ae:N	Tbnd(SB);AP	C,C

TEXT ·Fn3170(SB),$104-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,68a;D-16(H),M;A	M,80(C);D	28(J),M;A(F)(M*1),M;I	M,$1;R	ad
A	G,l1+12(FP)
D	56(J),M;T(F)(M*1),M;V$48,J;I	M,$4;R	a0;A	J,O;B(O)(F*1),O;D-8(H),M;B	O,(F)(M*1);U	a1;a0:A	J,72a;D-8(H),G;A$1,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11526(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ag;K	C,C;Y	ac;B	32(F),G;A	68a,H;D-8(H),M;B(M)(G*1),O;B	F,C;B	G,F
A	l1+12(FP),G
a1:I	O,$31;AF	a2;B	·_consts+176(SB),M;D(M)(O*4),O;A	O,O;A(F)(O*1),F;U	aa;a2:D	128(O),M;I	M,$8;AF	a3;B	·_consts+184(SB),M;D(M)(O*4),O;A	O,O;A(F)(O*1),F;U	aa;a3:D-65536(O),M;I	M,$34;AF	a4;B	·_consts+192(SB),M;D(M)(O*4),O;A	O,O;A(F)(O*1),F;U	aa;a4:D-65792(O),M;I	M,$32;AF	a5;B	·_consts+200(SB),M;D(M)(O*4),O;A	O,O;A(F)(O*1),F;U	aa;a5:D-66048(O),M;I	M,$13;AF	a6;B	·_consts+208(SB),M;D(M)(O*4),O;A	O,O;A(F)(O*1),F;U	aa;a6:D-66304(O),M;I	M,$21;AF	a7;B	·_consts+216(SB),M;D(M)(O*4),O;A	O,O;A(F)(O*1),F;U	aa;a7:D-66560(O),M;I	M,$8;AF	a8;B	·_consts+224(SB),M;D(M)(O*4),O;A	O,O;A(F)(O*1),F;U	aa;a8:B	O,M;q$-2,O;I	O,$66816;R	a9;B	·_consts+232(SB),O;D(O)(M*4),O;A	O,O;A(F)(O*1),F;U	aa;a9:A$9160398,F;aa:A	F,84a;A	F,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,80a;D	28(C),J;q$-8,J
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ag;B	32(G),F;D	16(C),H;A	80a,O;A	O,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B$94489280513,M;B	M,(F)(H*1);K	O,O;Y	ab;A	C,76a;B	F,88a;D	20(C),J;B	G,C;A	84a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	76a,C
B	m+0(FP),G
B	88a,F;A	80a,O;ab:
A	l1+12(FP),J
D	8(J),H;A$262,(F)(H*1);A	J,J;A	C,(F)(J*1);D(C)(O*1),C;D	20(C),C;A	C,C;s$0,(F)(C*1);U	af;ac:B	F,C;A$9,G;A$1,F;A	72a,J;U	ae;ad:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	ag;A$1,G;W	F,F;W	J,J;ae:W	O,O;A	O,H;A	J,M;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	ag;B	F,G;af:A	68a,C;A	C,80(G)
c
ag:
c

TEXT ·Fn31718(SB),$48-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),O;A	H,M;r	O,H;I	H,$65536;AC	a0;N Hp9(SB);U	aj;a0:B	32(C),H;D-32(M),O;A	O,80(C);A	G,O;A(O)(H*1),M;K	M,M;AT	a1;W	F,F;U	ac;a1:D	136(J),M;A(M)(H*1),M;A	M,S;A(S)(H*1),S;V$36,S;l	S,H;E(H),H;B	64(C),S;k	S,H;y	ai;B	56(C),S;z$4,H;B(H)(S*1),L;B	8(H)(S*1),F;B	Ty3(SB),H;k	L,H;R	ah
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	O,32a;B(F),G;A	M,J;N	G
B	m+0(FP),G
I	40(G),$0;R	a7;K	C,C;R	a2;B	G,C;W	F,F;U	ac;a2:B	32(G),H;B	32a,O;A(O)(H*1),M;K	M,M;AT	a3;B	G,C;W	F,F;U	ac;a3:
A	l0+8(FP),J
D	140(J),M;A	M,28a;T(M)(H*1),S;AI$0,S;AD	a6;A	J,S;A(S)(H*1),S;V$124,S;l	S,H;E(H),H;B	64(G),S;k	S,H;y	ag;B	56(G),S;z$4,H;B(H)(S*1),C;B	8(H)(S*1),F;B	Ty7(SB),H;k	C,H;R	af;B(F),H;B	G,C
A	l1+12(FP),G
N	H
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),H;B	32a,O;A(O)(H*1),M;K	M,M;AT	a4;W	F,F;U	ac;a4:A	28a,M;T(M)(H*1),S;A	S,L;q$20,S;I	S,$4;A$-12,S;A$-10,P;AS	P,S;q	L,S;AE$1,S;s	R9B,(H)(M*1);A(O)(H*1),L;K	L,L;AT	a5;W	F,F;U	ac;a5:B	C,G
A	l0+8(FP),J
a6:AI$1,S;AD	ab;A	J,S;A(H)(S*1),S;r$-128,S;l	S,H;E(H),H;B	64(G),S;k	S,H;y	ae;B	56(G),S;z$4,H;B(H)(S*1),C;B	8(H)(S*1),F;B	Ty7(SB),H;k	C,H;R	ad;B(F),H;B	G,C
A	l1+12(FP),G
N	H
B	m+0(FP),H
I	40(H),$0;Y	a8;a7:W	C,C
A C,r0+16(FP)
c
a8:B	32(H),G;B	32a,F;A(F)(G*1),J;K	J,J;AT	a9;B	H,C;W	F,F;U	ac;a9:A	28a,J;T(J)(G*1),O;AE$6,O;s	DIB,(G)(J*1);A(F)(G*1),F;K	F,F;AT	aa;B	H,C;W	F,F;U	ac;aa:
A	l0+8(FP),J
B	G,C;B	H,G;B	C,H;ab:D	68(J),F;A(F)(H*1),F;K	F,F;AY	DL;T	DL,F;B	G,C;ac:V$32,80(C);A	F,C
A C,r0+16(FP)
c
ad:B	H,J;B	Ty1(SB),G;N	Tsig(SB);ae:N	Tbnd(SB);af:B	H,J;B	Ty1(SB),G;N	Tsig(SB);ag:N	Tbnd(SB);ah:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ai:N	Tbnd(SB);aj:AP	C,C;U	aj

TEXT ·Fn32018(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;D	8(J),F;A(F)(G*1),F;D	4(J),H;l	G,H;AO(H),H;A	H,O;w$5,H;K	O,O;AV	F,H;I	H,$1;R	a1;D	16(J),F;A(G)(F*1),F;AI$1,O;AJ	a0;D	6(J),F;a0:A	F,F;g(F)(G*1),F;V$-72,F;g	F,F;I	F,$36;AJ	a9;B	·_consts+1880(SB),J;D(J)(F*4),F;A	F,F;A(G)(F*1),G;U	a5;a1:I	H,$2;R	a9;D	16(J),F;A(G)(F*1),F;AI$1,O;AJ	a2;D	6(J),F;a2:A	F,J;g(J)(G*1),J;I	J,$72;R	a4;V$2,F;g(G)(F*1),G;I	G,$98;Y	a3;I	G,$66;R	a9;A$9,C
A C,r0+16(FP)
c
a3:A$8,C
A C,r0+16(FP)
c
a4:D-73(J),H;I	H,$1;y	a9;I	J,$75;R	a7;V$2,F;g(G)(F*1),G;I	G,$98;R	a6;A$6,G;a5:A	G,C
A C,r0+16(FP)
c
a6:I	G,$66;R	a9;A$7,C
A C,r0+16(FP)
c
a7:I	J,$104;R	a9;V$2,F;g(G)(F*1),G;I	G,$98;Y	a8;I	G,$66;R	a9;A$5,C
A C,r0+16(FP)
c
a8:A$4,C
A C,r0+16(FP)
c
a9:A$-1,C
A C,r0+16(FP)
c

TEXT ·Fn32096(SB),$104-32
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
B	32(C),F;A	S,S;A(F)(S*1),L;K	L,L;AG	a8;D	144(J),L;A(L)(F*1),P;D	280(J),X;A(X)(F*1),Z;I	Z,P;Y	a0;D	140(J),C;A(C)(F*1),C;U	a7;a0:K	P,P;AT	a1
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
A	M,l4+24(FP)
B	S,80a;A	L,76a;A	P,60a;A	X,72a;A	P,J;AA$5,J;B C,(d);A J,8a;N ·gcasmFwdFn34278(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),F;K	C,C;R	a2;B	80a,S;a1:A$7,(F)(S*1)
c
a2:A	C,56a
A	l0+8(FP),H
D	140(H),M;A	M,68a;A	76a,S;A(S)(F*1),L;A	60a,P;D(P)(P*1),O;A	O,52a;A(M)(F*1),J;I	L,P;Av	P,L;I	L,O;A	O,P;AV	L,P;AA$4,P;K	P,P;Y	a3;B	F,88a;A	J,48a;A	P,O;A	C,F;B	G,C;A	J,H;A	F,J;A	H,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	56a,C
B	m+0(FP),G
B	88a,F;A	48a,J
A	l0+8(FP),H
A	52a,O;A	68a,M;A	76a,S;a3:V$148,H;T(F)(H*1),L;K	L,L;Y	a6;A	H,64a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
c
a5:B	32(G),F;A	56a,C;A	64a,H;A	52a,O;A	68a,M;A	76a,S;a6:s$1,(F)(H*1);A	O,(F)(S*1);A	C,(F)(M*1);A	72a,G;A(F)(G*1),Z
A	l3+20(FP),H
A	l2+16(FP),O
A	l4+24(FP),M
A	G,X
A	l1+12(FP),G
a7:AA$4,Z;D(Z)(C*1),J;D(Z)(C*1),S;D	12(S),S;A	S,S;A	M,(F)(S*1);D(Z)(C*1),M;D	8(M),M;A	M,M;A	H,(F)(M*1);D(Z)(C*1),C;D	4(C),C;A	C,C;A	O,(F)(C*1);A	J,C;A	G,(F)(C*1);t(F)(X*1);a8:
c

TEXT ·Fn32132(SB),$40-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),M;A	96(C),S;A	M,L;r	S,M;I	M,$65536;AC	a0;N Hp9(SB);U	ah;a0:B	32(C),M;D-32(L),S;A	S,80(C);A	G,S;A(S)(M*1),L;K	L,L;AT	a1;W	G,G;U	ae;a1:D	101(J),L;A	L,L;l	M,L;v(L),L;D	119(J),P;A	P,P;l	M,P;v(P),P;I	P,L;AC	a2;A$1,F;U	a3;a2:A$19,F;a3:D	117(J),L;A	L,L;l	M,L;v(L),L;D(F)(J*1),P;D	100(P),P;A	P,P;l	M,P;v(P),P;I	P,L;A$17,L;AV	L,F;I	F,$1;R	a9;D	100(J),G;l	M,G;v(G),G;K	G,G;AT	a6;D	4(J),G;A(G)(M*1),G;K	G,G;R	a5;D	101(J),G;l	M,G;v(G),G;K	G,G;AG	a4;W	G,G;U	ae;a4:D	8(J),G;A(M)(G*1),G;AK	G;AU	G;U	ae;a5:I	G,$1;R	a8;a6:D	101(J),G;l	M,G;v(G),G;K	G,G;AG	a7;A$1970,G;U	ae;a7:D	8(J),F;A(M)(F*1),G;U	ae;a8:A$1,(M)(S*1);W	G,G;U	ae;a9:I	F,$17;R	ab;D	72(J),L;D	16(J),P;A	J,X;A(X)(M*1),X;V$180,X;l	M,X;E(X),X;B	64(C),Z;A(L)(M*1),L;A(P)(M*1),O;k	Z,X;y	ag;B	56(C),M;z$4,X;B(M)(X*1),P;B	8(M)(X*1),F;B	Ty4(SB),M;k	P,M;R	af
B	C,m+0(FP)
B	S,24a;B(F),M;A	G,H;A	L,G;N	M
B	m+0(FP),M
I	40(M),$0;R	aa;B	32(M),G;B	24a,F;A(F)(G*1),G;K	G,G;A$0,G;CMOVLLE	C,G;B	M,C;U	ae;aa:W	C,C
A C,r0+16(FP)
c
ab:I	F,$19;R	ad;D	119(J),G;l	M,G;v(G),G;K	G,G;AG	ac;A$1970,G;U	ae;ac:D	80(J),F;A(F)(M*1),G;U	ae;ad:A$1970,G;ae:V$32,80(C);A	G,C
A C,r0+16(FP)
c
af:B	P,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);ag:N	Tbnd(SB);ah:AP	C,C;U	ah

TEXT ·Fn3221(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,O;r	H,F;I	F,$65536;AC	a0;N Hp9(SB);U	aa;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,76a;B	32(C),G;D-16(O),F;A	F,68a;A	F,80(C);D-4(O),F;A	F,72a;A$0,(G)(F*1);W	J,J;B C,(d);A J,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F
A	l0+8(FP),M
D	28(M),S;A(S)(F*1),J;D	24(M),S;T(F)(S*1),S;B	·_consts+240(SB),L;A(L)(F*1),L;A	76a,P;D-12(P),X;A	L,(F)(X*1);A	68a,H;A	H,L;V$-4,P;A	P,(F)(L*1);D	16(M),F;I	S,$8;A$0,G;AS	F,G;A$9242667,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11539(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;I	C,$-1;Y	a5;B	32(F),G;A	72a,H;A(G)(H*1),H;A(H)(G*1),J;A	J,64a;V$-32,J;A	J,60a;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),H;A	64a,M;V$-24,M;A	M,M;A(M)(H*1),J;K	J,J;Y	a3;A	J,O;A(O)(H*1),O;V$64,O;l	O,H;E(H),H;B	64(C),O;k	O,H;y	a9;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty3(SB),H;k	M,H;R	a8;B(F),G;j$-32;N	G;j$32
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),H;K	C,C;R	a1
A	l1+12(FP),C
V$8,C;A$1,(H)(C*1);B	G,F;U	a5;a1:A	C,O;A(O)(H*1),O;V$12,O;l	O,H;E(H),H;B	64(G),O;k	O,H;y	a7;B	56(G),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty3(SB),J;k	M,J;R	a6;B(F),H;A	C,J;B	G,C;j$-32;N	H;j$32
B	m+0(FP),G
I	40(G),$0;R	a4;K	C,C;R	a2;B	G,C;A	60a,J;A$7,G;A$8684495,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn3102(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),C
A	l1+12(FP),G
V$8,G;A$2,(C)(G*1);U	a5;a2:
A	l1+12(FP),J
A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn3317(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;U	a5;a3:W	J,J;A$8656298,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
c
a5:A	76a,C;A	C,80(F)
c
a6:B	M,C;B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);aa:U	aa

TEXT ·Fn3228(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
A	80(C),F;D-32(F),H;D	4(O),M;l	32(C),M;A	H,80(C);I(M),$0;AT	a0;W	S,S;U	a5;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	F,60a;A	H,64a;A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C
A	l0+8(FP),J
A	l1+12(FP),G
A	C,O
B	m+0(FP),C
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C;K	C,C;R	a1
B	m+0(FP),C
A	60a,F;W	S,S;U	a5;a1:
B	m+0(FP),F
B	32(F),M;D	8(C),S;T(S)(M*1),S;I	S,$10;R	a2;A	C,L;A(L)(M*1),C;D	16(C),L;T(L)(M*1),S;V$8,C;a2:T	R9B,S;I	S,$4;R	a4;A	C,S;B(M)(S*1),S;AN-2147483648(S),L;B$-4294967297,P;k	P,L;AJ	a3;B	F,C;A	60a,F;U	a5;a3:A	60a,J;D-24(J),L
A	l1+12(FP),P
A	P,(M)(L*1);A	64a,H;A	H,L;B	S,(M)(L*1);V$-4,J;B	F,C;W	G,G;A$9563720,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn13850(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a6;B	32(C),F;A	60a,H;V$-4,H;A	H,68a;A(H)(F*1),O
A	l2+16(FP),J
A$1,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn3102(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;B	32(C),G;A	68a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;B	G,C;A	60a,F;W	S,S;U	a5;a4:A	60a,J;D-16(J),S
A	l1+12(FP),L
A	L,(M)(S*1);D-4(J),M;D-16(J),H;B	F,C;A	M,J;W	G,G;A$9563540,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn13850(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a6;B	32(C),F;A	60a,H;V$-4,H;A	H,68a;A(H)(F*1),O
A	l2+16(FP),J
A$1,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn3102(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;B	32(C),G;A	68a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;B	G,C;A	60a,F;W	S,S;a5:A	F,80(C);A	S,C
A C,r0+24(FP)
c
a6:W	C,C
A C,r0+24(FP)
c

TEXT ·Fn32302(SB),$48-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(C);I	G,J;Y	ab;B	32(C),F;A	J,H;A(H)(F*1),H;V$-4,H;A	H,H;A(H)(F*1),H;V$4,H;A(F)(H*1),H;A	G,O;A(O)(F*1),O;V$-4,O;A	O,O;A(O)(F*1),O;V$4,O;A(F)(O*1),O;I	O,H;R	aa;D	4(J),H;A(H)(F*1),H;K	H,H;Y	a0;V$52,H;A(H)(F*1),H;K	H,H;A$9844351,O;u	H,O;U	a4;a0:D	10(J),H;l	F,H;v(H),H;K	H,H;AC	a1;A$-1,H;U	a3;a1:D	8(J),O;l	F,O;AO(O),O;K	O,O;AC	a2;A$-1,H;U	a3;a2:B	·_consts+1888(SB),M;D(M)(H*4),H;A	H,H;A(H)(F*1),H;V	O,H;a3:B	·_consts+1896(SB),M;D(M)(H*4),H;A	H,H;A(H)(F*1),O;a4:D	4(G),H;A(H)(F*1),H;K	H,H;Y	a5;V$52,H;A(H)(F*1),F;K	F,F;A$9844351,H;u	F,H;U	a9;a5:D	10(G),H;l	F,H;v(H),H;K	H,H;AC	a6;A$-1,H;U	a8;a6:D	8(G),M;l	F,M;AO(M),M;K	M,M;AC	a7;A$-1,H;U	a8;a7:B	·_consts+1888(SB),S;D(S)(H*4),H;A	H,H;A(H)(F*1),H;V	M,H;a8:B	·_consts+1896(SB),M;D(M)(H*4),M;A	M,M;A(M)(F*1),H;a9:A	O,J;A	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C;K	C,C;AR	DL;T	DL,C
A C,r0+16(FP)
c
aa:W	C,C
A C,r0+16(FP)
c
ab:A$1,C
A C,r0+16(FP)
c

TEXT ·Fn32372(SB),$0-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),C;D	2(G),F;g(C)(F*1),F;D	2(J),H;AH	F,(C)(H*1);A	G,F;g(C)(F*1),F;AO	F,H;K	H,H;AT	a1;I	H,$4;AD	a0;W	O,O;U	a6;a0:W	O,O;U	a2;a1:A	J,G;AH	F,(C)(G*1)
c
a2:D(G)(O*4),G;D	4(G),G;D(J)(O*4),O;D	4(O),O;q$3,H;U	a4;a3:AK	H;V$4,G;V$4,O;a4:A	G,M;A(C)(M*1),M;A	O,S;A	M,(C)(S*1);I	H,$1;R	a3;U	a1;a5:A	M,H;a6:D(O)(G*1),M;D	4(M),M;A	M,M;A(C)(M*1),M;D(O)(J*1),S;D	4(S),S;A	S,S;A	M,(C)(S*1);D(O)(G*1),M;D	8(M),M;A	M,M;A(C)(M*1),M;D(O)(J*1),S;D	8(S),S;A	S,S;A	M,(C)(S*1);D(O)(G*1),M;D	12(M),M;A	M,M;A(C)(M*1),M;D(O)(J*1),S;D	12(S),S;A	S,S;A	M,(C)(S*1);D(O)(G*1),M;D	16(M),M;A	M,M;A(C)(M*1),M;D(O)(J*1),S;D	16(S),S;A	S,S;A	M,(C)(S*1);V$16,O;A	H,M;AA$2,H;q$131056,H;I	H,O;R	a5;K$3,M;Y	a1;A	M,O;q$32764,O;A	M,H;U	a2

TEXT ·Fn32381(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	2(J),H;l	F,H;AO(H),H;A	J,O;l	F,O;AO(O),O;D(H)(O*1),M;D	2(G),S;l	F,S;AO(S),S;A	G,L;l	F,L;AO(L),L;V	S,L;I	L,M;AG	a2;AZ	a1;I	S,H;A	H,P;AV	S,H;I	H,M;AC	a0;A	M,X;AA$2,X;A	S,Z;AA$2,S;r	S,X;V	X,G;D(J)(O*4),J;A	M,C;W	O,O;U	a4;a0:W	C,C
A C,r0+16(FP)
c
a1:A$1,C
A C,r0+16(FP)
c
a2:A$-1,C
A C,r0+16(FP)
c
a3:V$-4,G;V$-4,J;a4:I	M,P;AG	a5;W	S,S;U	a7;a5:I	M,C;AT	a6;W	S,S;U	a7;a6:A	J,S;A(S)(F*1),S;a7:I	M,Z;AG	a8;W	X,X;U	aa;a8:I	M,L;AT	a9;W	X,X;U	aa;a9:A	G,X;A(X)(F*1),X;aa:I	X,S;A$1,S;Aa	S,O;A$-1,X;As	X,O;R	ab;AK	M;I	H,M;AZ	a3;W	C,C
A C,r0+16(FP)
c
ab:A	O,C
A C,r0+16(FP)
c

TEXT ·Fn32438(SB),$48-12
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;D	8(J),F;s$1,(G)(F*1);A	J,F;s$1,(G)(F*1);V$12,J;B C,(d);A J,8a;N ·gcasmFwdFn31830(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0;B	32(C),G
A	l0+8(FP),J
D	720(J),F;s$1,(G)(F*1);D	652(J),F;AH$2,(G)(F*1);D	648(J),F;A$26254004,(G)(F*1);D	588(J),F;AH$2,(G)(F*1);D	584(J),F;A$26254004,(G)(F*1);D	524(J),F;AH$2,(G)(F*1);D	520(J),F;A$26254004,(G)(F*1);D	460(J),F;AH$2,(G)(F*1);D	456(J),F;A$26254004,(G)(F*1);D	440(J),F;s$1,(G)(F*1);D	376(J),F;AH$2,(G)(F*1);D	372(J),F;A$26254004,(G)(F*1);D	364(J),F;s$1,(G)(F*1);D	304(J),F;AH$2,(G)(F*1);D	300(J),F;A$26254004,(G)(F*1);D	240(J),F;AH$2,(G)(F*1);D	236(J),F;A$26254004,(G)(F*1);D	176(J),F;AH$2,(G)(F*1);D	172(J),F;A$26254004,(G)(F*1);D	112(J),F;AH$2,(G)(F*1);D	108(J),F;A$26254004,(G)(F*1);D	36(J),F;s$1,(G)(F*1);D	32(J),F;A$0,(G)(F*1);B C,(d);A J,8a;N ·gcasmFwdFn32439(SB)
B	m+0(FP),G
I	40(G),$0;Y	a1;a0:
c
a1:
c

TEXT ·Fn32473(SB),$104-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	80(C),M;D-16(M),S;A	S,80(C);A	O,L;A(L)(F*1),P;K	P,P;AG	a7;A	G,P;A(P)(F*1),P;D-51200(P),X;K	X,X;AZ	a6;B	·_consts+1904(SB),Z;A(Z)(F*1),Z;I	Z,X;AT	a6
B	C,m+0(FP)
A	J,l0+8(FP)
A	O,l2+16(FP)
A	M,56a;A	S,64a;B	L,88a;D	80(J),X;A	X,76a;A$0,(F)(X*1);B	·_consts+1912(SB),Z;A(Z)(F*1),Z;D(Z)(P*4),P;D-204800(P),P;A	P,P;A(P)(F*1),P;D	28(J),Z;A	Z,72a;A(F)(Z*1),f;s$0,(F)(f*1);D-8(M),f;A	f,f;A	P,(F)(f*1);K	P,P;R	a0;D-4(M),P;A$0,(F)(P*1);U	a1;a0:B	f,80a;A	P,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	56a,H;D-4(H),O;A	C,(F)(O*1);B	G,C
A	l0+8(FP),J
A	l2+16(FP),O
A	H,M;B	80a,f;a1:V$28,J;A	J,60a;A(F)(f*1),G;V$-4,M;A(F)(M*1),F;A	O,H;A	F,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn34270(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F
A	l0+8(FP),M
A	M,S;A(S)(F*1),L;D	8(M),P;A(P)(F*1),X;I	X,L;AT	a4;B	S,80a;A	P,68a;V$4,M;B	·_consts+1920(SB),S;A(S)(F*1),S;A	M,M;A(M)(F*1),M;A(P)(F*1),P;A	64a,X;A	X,X;A	56a,Z;V$-12,Z;I	P,L;A	P,f;Av	L,P;K	L,L;A$0,O;Ar	P,O;V	O,M;A	M,(F)(X*1);r	O,f;I	S,f;AV	S,f;K	S,S;A$0,O;Ar	f,O;A	O,(F)(Z*1);A(X)(F*1),G;A	60a,J
A	l2+16(FP),H
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn34270(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:B	32(F),C
A	l0+8(FP),M
B	80a,S;A	68a,P;B	C,G;B	F,C;B	G,F;a4:B	88a,G;A(F)(G*1),G;K	G,G;AT	a5;A	56a,M;U	a7;a5:A$0,(F)(S*1);A	76a,G;A(F)(G*1),G;A	G,(F)(P*1);A	72a,G;A(F)(G*1),G;D	4(M),J;A	G,(F)(J*1);A	56a,M;U	a7;a6:A$1,(F)(L*1);a7:A	M,80(C)
c

TEXT ·Fn32730(SB),$104-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),M;A	96(C),S;A	M,L;r	S,M;I	M,$65536;AC	a0;N Hp9(SB);U	ad;a0:B	32(C),M;D-48(L),S;A	S,80(C);D	20(J),P;A(P)(M*1),P;A	P,X;A(X)(M*1),X;V$8,X;l	X,M;E(M),M;B	64(C),X;k	X,M;y	ac;B	56(C),X;z$4,M;B(M)(X*1),Z;B	8(M)(X*1),F;B	Ty10(SB),M;k	Z,M;R	ab
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
A	L,84a;A	S,80a;B(F),M;A	P,J;j$-32;N	M;j$32
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),G
A	l3+20(FP),F
A	F,H;A(G)(H*1),G;K	G,G;AT	a1;A	84a,G;U	a5;a1:B	H,88a
A	l1+12(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn32434(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),G
A	l0+8(FP),F
V$16,F;A(F)(G*1),G;A	G,68a
A	l1+12(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn32416(SB);AW 16a,X0
B	m+0(FP),C
I	40(C),$0;R	a3
A	l2+16(FP),O
V$96,O;A	80a,J;A	68a,G
A	l3+20(FP),H
B C,(d);A J,8a;A G,12a;AW X0,16a;A O,24a;A H,28a;N ·gcasmFwdFn33853(SB)
B	m+0(FP),C
I	40(C),$0;R	a3
A	l2+16(FP),J
V$336,J
A	l0+8(FP),G
V$4,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn32290(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),M;B	88a,S;A(S)(M*1),H;K	H,H;AG	a2;A	80a,J
A	l1+12(FP),G
A	l2+16(FP),O
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn32725(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),M;a2:A	80a,H;A	H,H;A(M)(H*1),O;K	O,O;AT	a4;B	H,88a;A	84a,S;W	G,G;W	F,F;U	a7;a3:
c
a4:A	84a,G;D-36(G),F;T(M)(F*1),F;K	F,F;Y	a5;V$-44,G;A(M)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;B	G,C;A	84a,G;a5:A	G,80(C)
c
a6:V$4,G;A	L,F;a7:D-44(S),L;A(M)(L*1),L;V	G,L;A	L,L;A(L)(M*1),J;K	J,J;Y	a8;A	J,O;A(O)(M*1),O;V$4,O;l	M,O;E(O),O;B	64(C),M;k	M,O;y	aa;B	56(C),M;z$4,O;B(O)(M*1),L;B	8(O)(M*1),O;B	Ty0(SB),M;k	L,M;R	a9;A	G,76a;A	F,72a;B(O),G;B	O,F;j$-32;N	G;j$32
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),M;B	88a,H;A(H)(M*1),O;A	76a,G;A	72a,F;A	84a,S;a8:D	1(F),L;I	O,L;AG	a6;U	a4;a9:B	L,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:B	Z,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:AP	C,C;U	ad

TEXT ·Fn32774(SB),$112-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
A	80(C),F;A	96(C),H;A	F,M;r	H,F;I	F,$65536;AC	a0;N Hp9(SB);U	ad;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	M,92a;D-128(M),G;A	G,80(C);D-96(M),J;B C,(d);A J,8a;N ·gcasmFwdFn32037(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),M
A	l2+16(FP),H
D	4(H),S
A	l0+8(FP),J
A	J,L;A(L)(M*1),P;V$80,P;l	M,P;E(P),P;B	64(G),X;A(S)(M*1),M;k	X,P;y	ac;B	56(G),X;z$4,P;B(P)(X*1),Z;B	8(P)(X*1),F;B	Ty10(SB),P;k	Z,P;R	ab;A	C,64a;A	S,88a;A	M,60a;B	L,96a;B(F),M;A	C,O;B	G,C
A	l1+12(FP),G
j$-32;N	M;j$32
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),H;A	88a,M;A(M)(H*1),S;A	60a,L;I	S,L;R	a1;B	C,F;W	C,C;U	a4;a1:A	92a,G;D-108(G),S;A$0,(H)(S*1);B	96a,P;A(P)(H*1),P;V$144,P;l	P,H;E(H),H;B	64(C),P;k	P,H;y	aa;B	56(C),P;z$4,H;B(H)(P*1),X;B	8(H)(P*1),F;B	Ty11(SB),J;k	X,J;R	a9;A	S,84a;B(F),H;D-104(G),M;A	M,80a;D-108(G),O;A	O,76a
A	l0+8(FP),J
A	M,G;j$-32;N	H;j$32
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),G;A	84a,F;A(F)(G*1),G;K	G,G;AT	a2;B	C,F;W	C,C;U	a4;a2:A$112,J;B C,(d);A J,8a;N ·gcasmFwdFn34278(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),F;K	C,C;R	a3;A	88a,H;A	60a,O;A	O,(F)(H*1);B	G,F;W	C,C;U	a4;a3:A	92a,O;D-112(O),M;A	M,72a;A	80a,S;A	S,(F)(M*1);V$-112,O;A	C,J;A	76a,H;B	G,C;A	64a,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn31822(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),H;A	72a,O;A(O)(H*1),O;A	92a,M;D-116(M),S;A	O,(H)(S*1);A	84a,O;A(O)(H*1),O;K	O,O;AT	a4;A	88a,O;A	60a,S;A	S,(H)(O*1);A	C,O;A(O)(H*1),O;V$4,O;l	O,H;E(H),H;B	64(F),O;k	O,H;y	a8;B	56(F),O;z$4,H;B(H)(O*1),S;B	8(H)(O*1),H;B	Ty0(SB),J;k	S,J;R	a7;B(H),G;A	C,J;B	F,C;B	H,F;j$-32;N	G;j$32
B	m+0(FP),C
I	40(C),$0;R	a5;B	C,F;W	C,C;a4:A	C,68a;B	F,C;A	64a,J;B C,(d);A J,8a;N ·gcasmFwdFn32044(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:W	C,C
A C,r0+24(FP)
c
a6:A	92a,F;A	F,80(G);A	68a,C
A C,r0+24(FP)
c
a7:B	S,C;B	Ty1(SB),G;N	Tsig(SB);a8:N	Tbnd(SB);a9:B	X,C;B	Ty1(SB),G;N	Tsig(SB);aa:N	Tbnd(SB);ab:B	Z,C;B	P,J;B	Ty1(SB),G;N	Tsig(SB);ac:N	Tbnd(SB);ad:U	ad

TEXT ·Fn32841(SB),$48-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	4(G),H;B(F)(H*1),H;D	4(J),O;B	H,(F)(O*1);V$12,J;V$12,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$76,J
A	l1+12(FP),G
V$76,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0;B	32(C),F
A	l1+12(FP),G
D	140(G),H;T(F)(H*1),H
A	l0+8(FP),J
D	140(J),O;s	SIB,(F)(O*1);V$144,J;V$144,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$208,J
A	l1+12(FP),G
V$208,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$272,J
A	l1+12(FP),G
V$272,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$336,J
A	l1+12(FP),G
V$336,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$400,J
A	l1+12(FP),G
V$400,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$464,J
A	l1+12(FP),G
V$464,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$528,J
A	l1+12(FP),G
V$528,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$592,J
A	l1+12(FP),G
V$592,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$656,J
A	l1+12(FP),G
V$656,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$720,J
A	l1+12(FP),G
V$720,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35529(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0
A	l0+8(FP),J
V$784,J
A	l1+12(FP),G
V$784,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn34265(SB)
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:W	C,C
A C,r0+16(FP)
c
a1:
A	l0+8(FP),C
A C,r0+16(FP)
c

TEXT ·Fn3292(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),G;A	G,64a;V$-80,G;A	G,80(C);W	J,J;B C,(d);A J,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),F
A	l0+8(FP),J
D	28(J),M;A(F)(M*1),M;I	M,$1;R	a5;D	56(J),M;T(F)(M*1),M;V$48,J;I	M,$6;R	a0;A	J,M;A(M)(F*1),M;U	a1;a0:A	J,68a;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a4;B	32(F),M;B	M,F;A	C,M
B	m+0(FP),C
a1:D	16(M),S;A(S)(F*1),O;A	64a,J;D-4(J),S;A	S,76a;A$0,(F)(S*1);D-64(J),S;AH$2,(F)(S*1);D-68(J),S;A$26254004,(F)(S*1);D-68(J),F;A	F,72a;D	20(M),G;D-4(J),H;A	F,J;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn3115(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;I	C,$-1;R	a2;B	32(F),H;A	76a,O;A(O)(H*1),J;B	F,C;A$9383050,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn3101(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),G
A	l1+12(FP),F
V$8,F;A$1,(G)(F*1);U	a3;a2:B	F,C;A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn33567(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a7;A	C,J;A$1,O;B	G,C
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn3282(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;a3:A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn35521(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a7;U	a9;a4:B	F,C;A$9,G;A$1,F;A$4,J;A	68a,H;U	a6;a5:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;A$1,G;W	F,F;W	J,J;W	H,H;a6:W	O,O;A	H,M;A	J,H;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
c
a8:B	F,G;a9:A	64a,C;A	C,80(G)
c

TEXT ·Fn32925(SB),$80-12
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),H;D	120(J),O;A	O,68a;A(O)(H*1),M;K	M,M;Y	a0;A	M,S;A(S)(H*1),S;V$4,S;l	S,H;E(H),H;B	64(C),S;k	S,H;y	aj;B	56(C),S;z$4,H;B(H)(S*1),L;B	8(H)(S*1),F;B	Ty0(SB),H;k	L,H;R	ai;B(F),G;A	M,J;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),H
A	l0+8(FP),J
A	68a,O;a0:D	124(J),M;A(M)(H*1),M;K	M,M;Y	a1;A	M,S;A(H)(S*1),S;V$4,S;l	S,H;E(H),H;B	64(C),S;k	S,H;y	ah;B	56(C),S;z$4,H;B(H)(S*1),L;B	8(H)(S*1),F;B	Ty0(SB),H;k	L,H;R	ag;B(F),G;A	M,J;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),H
A	l0+8(FP),J
A	68a,O;a1:D	132(J),M;A	M,64a;A(M)(H*1),S;K	S,S;Y	a2;A	S,L;A(H)(L*1),L;V$4,L;l	L,H;E(H),H;B	64(C),L;k	L,H;y	af;B	56(C),L;z$4,H;B(H)(L*1),P;B	8(H)(L*1),F;B	Ty0(SB),H;k	P,H;R	ae;B(F),G;A	S,J;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),H
A	l0+8(FP),J
A	68a,O;A	64a,M;a2:D	144(J),S;A	S,60a;A(S)(H*1),L;K	L,L;Y	a3;A	L,P;A(H)(P*1),P;V$4,P;l	P,H;E(H),H;B	64(C),P;k	P,H;y	ad;B	56(C),P;z$4,H;B(H)(P*1),X;B	8(H)(P*1),F;B	Ty0(SB),H;k	X,H;R	ac;B(F),G;A	L,J;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),H
A	l0+8(FP),J
A	68a,O;A	64a,M;A	60a,S;a3:D	136(J),L;A(L)(H*1),P;K	P,P;Y	a5;D	140(J),X;AN(H)(X*1),Z;AO(Z),Z;K	Z,Z;AT	a6;A	L,56a;A	X,52a;W	G,G;W	F,F;U	a8;a4:
c
a5:D	140(J),C;AH$0,(H)(C*1);B$0,(H)(M*1);B$0,(H)(O*1);B$0,(H)(S*1);D	128(J),C;AH$0,(H)(C*1)
c
a6:A	P,J;B C,(d);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),H
A	l0+8(FP),J
A	68a,O;A	64a,M;A	60a,S;U	a5;a7:V$4,G;A	P,F;a8:A(H)(L*1),P;V	G,P;A	P,P;A(P)(H*1),P;K	P,P;Y	a9;A	P,Z;A(Z)(H*1),Z;V$4,Z;l	Z,H;E(H),H;B	64(C),Z;k	Z,H;y	ab;B	56(C),Z;z$4,H;B(H)(Z*1),f;B	8(H)(Z*1),H;B	Ty0(SB),Z;k	f,Z;R	aa;A	G,48a;A	F,44a;B(H),G;A	P,J;B	H,F;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),H;A	52a,O;AN(O)(H*1),M;AO(M),Z;A	48a,G;A	44a,F
A	l0+8(FP),J
A	68a,O;A	64a,M;A	60a,S;A	56a,L;A	52a,X;a9:D	1(F),P;I	Z,P;AG	a7;A(H)(L*1),P;U	a6;aa:B	f,C;B	Z,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:B	X,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);ae:B	P,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);af:N	Tbnd(SB);ag:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ah:N	Tbnd(SB);ai:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);aj:N	Tbnd(SB);AP	C,C

TEXT ·Fn3293(SB),$72-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(C);W	J,J;B C,(d);A J,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F
A	l0+8(FP),M
D	28(M),S;A(S)(F*1),S;I	S,$1;R	a1;B	·_consts+16(SB),S;D	56(M),L;T(L)(F*1),L;V$48,M;A(S)(F*1),S;I	L,$8;R	a3;A	M,L;A(L)(F*1),G;K	S,S;Y	a5;D	16(G),L;A(L)(F*1),L;I	L,S;Y	a5;D	16(S),P;T(P)(F*1),P;AI$0,P;AJ	a8;D	312(L),P;A(P)(F*1),P;K	P,P;Y	a0;V$328,L;A(L)(F*1),L;AK	P;U	ab;a0:W	P,P;U	a9;a1:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A$1,J;W	G,G;A	G,O;A	G,H;A	G,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a2:
c
a3:K	S,S;R	a4;A$9,J;A$1,G;W	O,O;A$18,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a4:V$4,S;A(S)(F*1),O;V$20,O;A$3,J;A$1,G;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a5:D-24(G),M;A	M,S;T(S)(F*1),S;K	S,S;Y	a7;D-20(G),S;A	S,S;A(S)(F*1),J;A	M,G;W	O,O;A	O,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn3164(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a2;K	C,C;Y	a6;A	C,J
A	l1+12(FP),G
A$1,O;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn3282(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a6:B	32(F),C
A	l1+12(FP),G
V$8,G;A$1,(C)(G*1)
c
a7:W	J,J;A$9036343,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a8:V$8,L;A(L)(F*1),L;I	L,S;AR	R11B;T	R11B,P;Y	a9;K	L,L;R	a8;a9:K	P,P;Y	a3;U	a5;aa:V$4,L;AK	P;ab:A	L,X;A(X)(F*1),X;I	X,S;AR	R12B;T	R12B,X;Y	ac;K	P,P;R	aa;A	X,P;U	a9;ac:A	X,P;U	a9

TEXT ·Fn33120(SB),$88-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;D-16(H),M;A	M,80(C);D	8(G),M;A	M,76a;A(M)(F*1),S;D	4(G),L;AN(F)(L*1),P;AO(P),P;A	P,X;w$5,P;g(L)(F*1),Z;K	X,X;AV	S,P;AI$0,Z;AJ	a0;A$255,P;U	aa;a0:AO	Z,X;K	X,X;AZ	a1;A	X,S;w$5,S;a1:K	S,S;AT	a2;W	O,O;U	a3;a2:A	S,O;a3:r	O,S;D	16(G),Z;A(Z)(F*1),Z;I	P,S;AV	P,S;K	P,P;A$0,P;Ar	S,P;I	P,$5;Al	R9B;SETGT	R15B;A$5,M;AV	P,M;T	R9B,S;T	R15B,P;r	S,P;K	M,M;AG	a4;A	76a,M;U	aa;a4:AI$1,X;AJ	a5;D	6(G),Z;a5:D(Z)(O*2),S;I	S,$25874306;R	a6;A	76a,M;U	aa;a6:t	M;A$25874306,O;U	a8;a7:V$2,S;V$2,O;a8:A	S,X;g(X)(F*1),X;A	O,Z;g(Z)(F*1),Z;I	Z,X;R	a9;AK	M;I	M,$1;AG	a7;A	76a,M;U	aa;a9:r	Z,X;w$15,X;AE$1,X;A	76a,M;A	X,P;aa:D-4(H),S;A$25874306,(F)(S*1);v	R11B,S;K	S,S;Y	ac;D	4(J),S;A(S)(F*1),S;K	S,S;Y	ab
B	C,m+0(FP)
A	G,l1+12(FP)
A	H,68a;A	L,72a;U	ae;ab:W	G,G;U	ad;ac:A$1,G;ad:A	H,80(C);A	G,C
A C,r0+16(FP)
c
ae:D	8(S),P;g(F)(P*1),X;AI$0,X;AJ	af;g(F)(L*1),P;AI$0,P;AJ	ag;U	ah;af:g(F)(L*1),Z;AI$0,Z;AD	ag;D	12(S),f;A(f)(F*1),f;A(F)(M*1),J;AO	X,X;A	X,O;w$5,X;AO	Z,Z;A	Z,60a;w$5,Z;K	O,O;AV	f,X;A	60a,f;K	f,f;AV	J,Z;I	Z,X;R	ag;A	S,64a;D	16(G),H;A(F)(H*1),H;D	20(S),M;A(M)(F*1),J;g(F)(P*1),F;D(X)(X*1),O;D	6(G),M;V$10,S;K$2,f;u	M,H;K$2,F;u	S,J;A	H,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37983(SB);E 24a,C;K	C,C;Y	aj
B	m+0(FP),C
B	32(C),F
A	l1+12(FP),G
A	68a,H;A	76a,M;A	64a,S;A	72a,L;ag:V$68,S;A(S)(F*1),S;K	S,S;R	ae;U	ai;ah:A$1,G;U	ad;ai:W	G,G;U	ad;aj:
B	m+0(FP),C
A	68a,H;U	ac

TEXT ·Fn33169(SB),$120-12
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;A	80(C),F;D-32(F),H;A	H,80(C);A	J,H;A(H)(G*1),G;K	G,G;AG	af
B	C,m+0(FP)
A	J,l0+8(FP)
A	F,76a;B	H,104a;A$164,J;B C,(d);A J,8a;N ·gcasmFwdFn34278(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ad;K	C,C;R	a0;B	32(G),C;B	104a,F;A$7,(C)(F*1);B	G,C;A	76a,F;U	af;a0:A	C,J;B	G,C;W	G,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn33155(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ad;B	32(F),L;D	20(C),P;A(P)(L*1),P;K	P,P;R	a1;B	104a,H;A$7,(L)(H*1);U	ab;a1:A	C,96a;D	124(C),M;B	F,C;A$8794451,J;A$8442964,G;A$9142848,O;A$21466,H
A	l0+8(FP),S
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;N ·gcasmFwdFn35224(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	ad;B	32(F),S;B	104a,L;A(L)(S*1),P;A	96a,H;D	136(H),X;A	C,(S)(X*1);K	P,P;AT	a2;A	H,C;B	S,L;U	ab;a2:K	C,C;R	a3;W	C,C;U	a5;a3:D	4(C),P;A(P)(S*1),J;K	J,J;R	a4;W	C,C;U	a5;a4:A	X,100a;A	J,92a;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn35210(SB);E 16a,C
B	m+0(FP),G
B	32(G),S;A	92a,F;V	C,F;A	96a,H;B	104a,L;A	100a,X;A	F,C;B	G,F;a5:A(S)(X*1),P;K	P,P;R	a6;A$-1,G;U	a9;a6:D	4(P),X;A(S)(X*1),J;K	J,J;R	a7;A$-1,G;U	a9;a7:V$24,P;A(P)(S*1),S;K	S,S;AC	a8;A$-1,G;U	a9;a8:A	S,84a;A	C,88a;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn35210(SB);E 16a,C;A	84a,G;r	C,G;A	88a,C
B	m+0(FP),F
A	96a,H;a9:W	J,J;A	G,O
A	l0+8(FP),M
A	C,G;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn33166(SB)
B	m+0(FP),C
I	40(C),$0;R	ad;B	32(C),H;B	104a,O;A(O)(H*1),O;K	O,O;AT	aa;A	96a,C
B	m+0(FP),F
B	H,L;U	ab;aa:A$31,J;A$21467,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn33793(SB)
B	m+0(FP),C
I	40(C),$0;R	ad;A$56,J;B C,(d);A J,8a;N ·gcasmFwdFn34278(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ad;K	C,C;R	ac;B	32(G),L;A	96a,C;B	G,F;ab:A	C,H;A(L)(H*1),H;V$4,H;l	L,H;E(H),H;B	64(F),O;k	O,H;y	ah;B	56(F),O;z$4,H;B(O)(H*1),M;B	8(O)(H*1),H;B	Ty0(SB),J;k	M,J;R	ag;B(H),G;A	C,J;B	F,C;B	H,F;j$-40;N	G;j$40
B	m+0(FP),G
I	40(G),$0;R	ad;B	G,C;A	76a,F;U	af;ac:A	C,80a;B	G,C;B C,(d);N ·gcasmFwdFn34415(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	ad;A	80a,J;A	96a,O;A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn33171(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	ae;ad:
c
ae:B	32(F),G;D	8(C),J;t(G)(J*1);B	·_consts+1928(SB),J;A	C,(G)(J*1);B	F,C;A	76a,F;af:A	F,80(C)
c
ag:B	M,C;B	Ty1(SB),G;N	Tsig(SB);ah:N	Tbnd(SB);AP	C,C

TEXT ·Fn33271(SB),$104-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;D-144(H),O;A	O,80(C);A	G,O;A(O)(F*1),M;K	M,M;AG	aa;D	172(J),M;A(M)(F*1),S;K	S,S;R	aa
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,60a;B	O,88a;A	M,84a;D-68(H),S;A$25879992,(F)(S*1);D-64(H),L;A	L,72a;D-60(H),P;AH$8,(F)(P*1);A	L,X;A$26254004,(F)(X*1);D-68(H),X;A	X,X;A(X)(F*1),X;K	X,X;R	a0;AH$2,(F)(P*1);U	a3;a0:A	S,80a;A	P,76a;A	X,64a;A	X,J;B C,(d);A J,8a;N ·gcasmFwdFn35766(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	76a,H;g(F)(H*1),O;I	C,$1023;AG	a1;q$31,O;A	C,M;AA$5,C;AE	O,C;A	60a,J;A	C,O;A	M,C;U	a2;a1:A	60a,J;D-56(J),M;A	C,(F)(M*1);AE$-32,O;a2:D-48(J),M;A	64a,S;A	S,(F)(M*1);AH	O,(F)(H*1);D-52(J),H;D	1(C),O;A	O,(F)(H*1);B	G,C
A	l0+8(FP),J
A	60a,H;A	80a,S;a3:A(F)(S*1),O;D-136(H),M;A	O,(F)(M*1);D	168(J),O;A(O)(F*1),G;D-132(H),J;V$900,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35514(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;A	C,68a;B	32(F),M;D	8(C),S;A(S)(M*1),S;D	4(C),L;l	L,M;AO(M),H;A	H,M;w$5,M;K	H,H;AV	S,M;A	72a,J;A	C,G;W	O,O;A	M,H;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn35560(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a8;A	68a,J;B C,(d);A J,8a;N ·gcasmFwdFn35521(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a8;A$96,J;B C,(d);A J,8a;N ·gcasmFwdFn34278(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;K	C,C;R	a5;B	32(G),F;B	88a,H;A(H)(F*1),O;K	O,O;AT	a4;B	G,F;U	a7;a4:A$7,(F)(H*1);B	G,F;U	a7;a5:A	C,J;A	72a,O
A	l1+12(FP),H
B	G,C
A	l0+8(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn33066(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;B	32(F),G;B	88a,H;A(H)(G*1),H;K	H,H;AG	a6;A	84a,H;A	C,(G)(H*1);U	a7;a6:A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn33070(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;A	C,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	C,F;a7:B	F,C;A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn35521(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:
c
a9:B	G,C;A	60a,H;aa:A	H,80(C)
c

TEXT ·Fn33272(SB),$104-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;D-144(H),O;A	O,80(C);A	G,O;A(O)(F*1),M;K	M,M;AG	aa;D	176(J),M;A(M)(F*1),S;K	S,S;R	aa
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,60a;B	O,88a;A	M,84a;D-68(H),S;A$25880004,(F)(S*1);D-64(H),L;A	L,72a;D-60(H),P;AH$8,(F)(P*1);A	L,X;A$26254004,(F)(X*1);D-68(H),X;A	X,X;A(X)(F*1),X;K	X,X;R	a0;AH$2,(F)(P*1);U	a3;a0:A	S,80a;A	P,76a;A	X,64a;A	X,J;B C,(d);A J,8a;N ·gcasmFwdFn35766(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	76a,H;g(F)(H*1),O;I	C,$1023;AG	a1;q$31,O;A	C,M;AA$5,C;AE	O,C;A	60a,J;A	C,O;A	M,C;U	a2;a1:A	60a,J;D-56(J),M;A	C,(F)(M*1);AE$-32,O;a2:D-48(J),M;A	64a,S;A	S,(F)(M*1);AH	O,(F)(H*1);D-52(J),H;D	1(C),O;A	O,(F)(H*1);B	G,C
A	l0+8(FP),J
A	60a,H;A	80a,S;a3:A(F)(S*1),O;D-136(H),M;A	O,(F)(M*1);D	168(J),O;A(O)(F*1),G;D-132(H),J;V$964,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35514(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;A	C,68a;B	32(F),M;D	8(C),S;A(S)(M*1),S;D	4(C),L;l	L,M;AO(M),H;A	H,M;w$5,M;K	H,H;AV	S,M;A	72a,J;A	C,G;W	O,O;A	M,H;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn35560(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a8;A	68a,J;B C,(d);A J,8a;N ·gcasmFwdFn35521(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a8;A$96,J;B C,(d);A J,8a;N ·gcasmFwdFn34278(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;K	C,C;R	a5;B	32(G),F;B	88a,H;A(H)(F*1),O;K	O,O;AT	a4;B	G,F;U	a7;a4:A$7,(F)(H*1);B	G,F;U	a7;a5:A	C,J;A	72a,O
A	l1+12(FP),H
B	G,C
A	l0+8(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn33066(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;B	32(F),G;B	88a,H;A(H)(G*1),H;K	H,H;AG	a6;A	84a,H;A	C,(G)(H*1);U	a7;a6:A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn33070(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;A	C,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	C,F;a7:B	F,C;A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn35521(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:
c
a9:B	G,C;A	60a,H;aa:A	H,80(C)
c

TEXT ·Fn33505(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(C);K	G,G;AT	a6;B	32(C),F;D-1(G),H;D	8(J),O;A(O)(F*1),O;D	4(J),M;AN(F)(M*1),S;AO(S),S;A	S,L;w$5,S;K	L,L;AV	O,S;I	S,H;y	a1;D	16(J),H;A(F)(H*1),H;AI$1,L;AJ	a0;D	6(J),H;a0:D(H)(G*2),H;D-2(H),H;A	H,H;g(H)(F*1),H;U	a2;a1:A$65535,H;a2:I	H,$127;AF	a3;B	·_consts+1936(SB),S;V	H,S;T(F)(S*1),S;I	S,$255;A$38,L;AS	L,S;v	R9B,S;U	a4;a3:A$38,S;a4:I	S,$38;Y	a5;g(F)(M*1),M;AO	M,L;A	L,P;w$5,L;D(G)(G*1),X;D-4(X),X;K	P,P;AV	O,L;W	C,C;U	a9;a5:W	C,C;U	a7;a6:W	C,C
A C,r0+16(FP)
c
a7:
A C,r0+16(FP)
c
a8:V$-2,X;A	P,C;a9:D(G)(C*1),O;D-2(O),O;I	O,L;AJ	ab;D	16(J),O;A(F)(O*1),O;AI$1,M;AJ	aa;D	6(J),O;aa:V	X,O;A	O,O;g(O)(F*1),O;U	ac;ab:A$65535,O;ac:g	O,O;D-1(C),P;I	H,O;Y	a8;AU	P;A	S,G;A$1,F;z	G,F;B$17187585530,J;BTQ	G,J;Ag	BL;T	BL,J;I	P,$3;Al	SIB;T	SIB,H;Af$503840772,F;AY	DL;T	DL,F;q	F,H;AE	H,J;K	J,J;AR	DL;T	DL,C;U	a7

TEXT ·Fn33981(SB),$72-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),M;A	96(C),S;A	M,L;r	S,M;I	M,$65536;AC	a0;N Hp9(SB);U	ac;a0:B	32(C),M;D-32(L),S;A	S,80(C);D	12(O),S;D	80(J),L;A(L)(M*1),P;A(S)(M*1),X;K	P,P;AG	a1;D	8(O),G;A	X,(M)(G*1);U	a9;a1:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
A	S,60a;A	X,48a;A	L,56a;D	8(O),P;A	P,52a;A(P)(M*1),Z;A	Z,32a;A	X,F;W	f,f;W	F,F;A	F,40a;W	F,F;A	F,28a;A	X,F;U	a3;a2:A	40a,F;V$4,F
A	l0+8(FP),J
A	l2+16(FP),O
A	G,X;A	L,f;A	F,40a;A	Z,28a
A	l1+12(FP),G
A	48a,F;A	56a,L;A	32a,Z;a3:A	Z,(M)(P*1);I	X,Z;Y	a8;D	76(J),F;A(F)(M*1),F;A	40a,Z;V	Z,F;A	F,F;A(F)(M*1),F;A	F,J;A(J)(M*1),J;V$44,J;l	J,M;E(M),M;B	64(C),J;k	J,M;y	ab;B	56(C),J;z$4,M;B(J)(M*1),Z;B	8(J)(M*1),M;B	Ty10(SB),J;k	Z,J;R	aa;A	X,44a;A	f,36a;B(M),S;A	F,J;B	M,F;N	S
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),M
A	l3+20(FP),H
K	H,H;R	a5;A	60a,S;A(M)(S*1),L;A	52a,P;A(P)(M*1),X;I	X,L;Y	a4;A	L,(M)(P*1);A	L,G;U	a6;a4:A	L,G;U	a6;a5:A	52a,S;A(S)(M*1),L;A	60a,P;A(M)(P*1),X;A	L,(M)(P*1);A	P,S;A	52a,P;A	L,G;A	X,L;a6:A	36a,X;A	44a,Z;r	Z,X;A	28a,Z;t	Z;A	56a,f;A(f)(M*1),F;V	X,L;I	F,Z;AG	a2;A	48a,F;A	L,f;U	a8;a7:
c
a8:D(f)(F*1),G;A	G,(M)(S*1);a9:V$32,80(C)
c
aa:B	Z,C;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:U	ac

TEXT ·Fn34168(SB),$80-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,O;r	H,F;I	F,$65536;AC	a0;N Hp9(SB);U	aa;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,68a;B	32(C),F;D-16(O),H;A	H,80(C);A	J,H;A$25894384,(F)(H*1);V$4,J;V$4,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35514(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a5;A	C,60a;B	32(F),M
A	l0+8(FP),S
D	68(S),L;A	L,64a;A$0,(M)(L*1)
A	l1+12(FP),L
V$72,L;A(L)(M*1),L;V$72,S;A	L,(M)(S*1);A	68a,G;D-2(G),S;AH$0,(M)(S*1);V$-2,G;A	C,J;W	O,O;A$1,H;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn35502(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),H
A	l0+8(FP),O
D	12(O),M;A(M)(H*1),S;D	8(O),L;AN(L)(H*1),P;AO(P),P;A	P,X;w$5,P;K	X,X;AV	S,P;I	P,$1;R	a1;AI$0,X;AD	a3;a1:K	P,P;Y	a4;D-1(P),S;I	P,$1024;AG	a2;q$31,X;AA$5,S;AE	X,S;AH	S,(H)(L*1);U	a4;a2:A	S,(H)(M*1);AE$65504,X;AH	X,(H)(L*1);U	a4;a3:A	60a,M;V$4,M;T(H)(M*1),S;AI$0,S;AJ	a4;AH$2,(H)(M*1);a4:
A	l1+12(FP),M
V$68,M;A(M)(H*1),J;K	J,J;Y	a7;A	J,M;A(M)(H*1),M;V$12,M;l	M,H;E(H),H;B	64(C),M;k	M,H;y	a9;B	56(C),M;z$4,H;B(M)(H*1),S;B	8(M)(H*1),F;B	Ty3(SB),H;k	S,H;R	a8;B(F),G;j$-32;N	G;j$32
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:W	C,C
A C,r0+16(FP)
c
a6:B	32(G),F;A	64a,J;A	C,(F)(J*1);B	G,C
A	l0+8(FP),O
a7:A	68a,G;A	G,80(C);A	O,C
A C,r0+16(FP)
c
a8:B	S,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);aa:U	aa

TEXT ·Fn3419(SB),$56-28
Q
B m+0(FP),C
B l0+8(FP),J
E l1+16(FP),G
AN-4(J),F;B	32(C),H;k	F,$44;AF	a3
B	C,m+0(FP)
D-1(F),O;I	O,$11;AG	a1;I	O,$3;AG	a0;I	O,$2;y	a3;I	F,$4;R	aa;A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn34341(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ab
A C,r0+24(FP)
c
a0:I	O,$10;AT	a3;I	F,$12;R	aa;A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn34496(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ab
A C,r0+24(FP)
c
a1:I	O,$27;AG	a2;I	O,$26;AT	a3;I	F,$28;R	aa;A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn34335(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ab
A C,r0+24(FP)
c
a2:I	O,$42;AG	a4;a3:A	G,G;A$1,(H)(G*1);W	C,C
A C,r0+24(FP)
c
a4:I	F,$44;R	aa;A	G,F;A(F)(H*1),O;K	O,O;AG	a8;B	·_consts+248(SB),O;A(O)(H*1),O;I	O,$2;Y	a5
A	G,l1+16(FP)
B	F,40a;A$28249764,J;B C,(d);A J,8a;N ·gcasmFwdFn35370(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ab;K	C,C;R	a6;B	32(G),H;B	40a,F;a5:B	·_consts+256(SB),G;A(H)(G*1),G;K	G,G;AT	a7;A	G,(H)(F*1);U	a7;a6:B	G,C;A$8868398,J
A	l1+16(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn34333(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;B	32(C),G;B	40a,F;A(F)(G*1),F;B	·_consts+256(SB),H;A	F,(G)(H*1);A$28249764,J;B C,(d);A J,8a;N ·gcasmFwdFn35371(SB)
B	m+0(FP),G
I	40(G),$0;R	ab;B	32(G),H;a7:l	·_consts+264(SB),H;A(H),G;U	a9;a8:W	G,G;a9:D	4(G),F;K	G,G;A$0,C;u	F,C
A C,r0+24(FP)
c
aa:A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn34497(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;Y	ac;ab:W	C,C
A C,r0+24(FP)
c
ac:
A C,r0+24(FP)
c

TEXT ·Fn34449(SB),$80-20
Q
B m+0(FP),C
E l0+8(FP),J
A	J,G;l	32(C),G;A(G),J;B C,(d);A J,8a;N ·gcasmFwdFn35641(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G
A	l0+8(FP),F
D	4(F),H;A(H)(G*1),J;K	J,J;Y	a1;D	8(J),H;T(G)(H*1),H;K	H,H;Y	a0;A	J,68a;A	J,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A	68a,J;a0:B C,(d);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G
A	l0+8(FP),F
a1:D	264(F),H;A(H)(G*1),J;K	J,J;Y	a3;D-4(J),H;A	H,O;A(G)(O*1),O;K	O,O;Y	a9;A	J,64a;A	H,48a;Ad$28,O,O;U	ab;a2:W	C,C
A C,r0+16(FP)
c
a3:V$276,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G
A	l0+8(FP),J
D	280(J),F;A(F)(G*1),F;K	F,F;Y	a4;D-4(F),H;A	H,O;A(O)(G*1),O;K	O,O;Y	a5;A	F,56a;A	H,44a;Ad$28,O,O;U	a7;a4:V$16,J;B C,(d);A J,8a;N ·gcasmFwdFn32234(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G
A	l0+8(FP),F
V$12,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G
A	l0+8(FP),F
V$8,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn35245(SB)
B	m+0(FP),G
I	40(G),$0;R	a2
A	l0+8(FP),C
A C,r0+16(FP)
c
a5:A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),C
I	40(C),$0;R	a2
A	l0+8(FP),J
U	a4;a6:V$-28,O;a7:D(O)(F*1),M;D-16(M),M;A	M,M;A(G)(M*1),M;K	M,M;Y	a8;A	O,52a;D(O)(F*1),J;D-28(J),J;B C,(d);A J,8a;N ·gcasmFwdFn34468(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G;A	56a,F
A	l0+8(FP),J
A	44a,H;A	52a,O;a8:I	O,$28;R	a6;U	a5;a9:A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn33742(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G
A	l0+8(FP),F
U	a3;aa:V$-28,O;ab:D(O)(J*1),M;D-16(M),M;A	M,M;A(G)(M*1),M;K	M,M;Y	ac;A	O,60a;D(O)(J*1),J;D-28(J),J;B C,(d);A J,8a;N ·gcasmFwdFn34468(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G
A	l0+8(FP),F
A	64a,J;A	48a,H;A	60a,O;ac:I	O,$28;R	aa;U	a9

TEXT ·Fn34502(SB),$72-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;A	80(C),H;A	H,56a;D-16(H),O;A	O,80(C);D-4(H),O;A$0,(F)(O*1);B	·_consts+1944(SB),M;A(M)(F*1),M;I	M,$2;Y	a0;A	O,60a;A$28250084,J;B C,(d);A J,8a;N ·gcasmFwdFn35370(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a2;K	C,C;R	a1;B	32(G),F;B	G,C
A	l0+8(FP),J
A	56a,H;A	60a,O;a0:B	·_consts+1952(SB),M;A(F)(M*1),M;K	M,M;AT	a4;A	M,(F)(O*1);U	a4;a1:A	56a,J;V$-4,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn34495(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F;l	·_consts+1960(SB),F;A	C,(F);B	G,C;A$15,J;A$22369,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn34999(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),G;A	60a,F;A(F)(G*1),F;B	·_consts+1952(SB),H;A	F,(G)(H*1);A$28250084,J;B C,(d);A J,8a;N ·gcasmFwdFn35371(SB)
B	m+0(FP),C
I	40(C),$0;Y	a3;a2:W	C,C
A C,r0+16(FP)
c
a3:B	32(C),F
A	l0+8(FP),J
A	56a,H;A	60a,O;a4:B	·_consts+1960(SB),M;A(M)(F*1),M;K	M,M;Y	a5;A	M,M;A(F)(M*1),M;U	a6;a5:W	M,M;a6:A(F)(O*1),O;K	O,O;AT	a7;W	G,G;U	at;a7:D	4(M),O;g(O)(F*1),O;I	J,O;AC	a8;W	G,G;U	at;a8:I	J,$65535;AF	aa;D	40(M),O;A	J,G;w$8,J;V(F)(O*1),J;A	J,O;T(F)(O*1),O;K	O,O;R	a9;W	G,G;U	at;a9:A	G,S;w$5,S;q$7,S;AI	S,O;AD	ab;W	G,G;U	at;aa:A	J,G;ab:A	M,44a;A	G,O;q$-1024,O;I	O,$55296;Y	ag;D	32(M),O;A(F)(O*1),J;D	4(J),O;A(F)(O*1),O;I	G,$65535;AF	ac;A	J,S;A	G,L;w$5,G;q$134217726,G;V(F)(S*1),G;A	G,S;g(F)(S*1),S;A	L,P;q$63,L;V	L,S;A	P,G;U	af;ac:I	G,$1114111;AF	ae;D	16(J),S;A(F)(S*1),S;I	S,G;AG	ad;D	12(J),L;A(F)(L*1),S;V$-2,S;U	af;ad:A	O,52a;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35190(SB);E 16a,C
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),G
A	52a,O;A	44a,M;B	H,F;A	C,S
B	m+0(FP),C
A	56a,H;U	af;ae:D	12(J),L;A(F)(L*1),S;AK	S;af:D(O)(S*2),O;A	O,O;g(F)(O*1),O;D	22(M),S;g(F)(S*1),S;I	S,O;AF	ao;I	O,$64512;AD	ai;w$1,O;T	DIB,G;A	G,F;AA$5,G;D(F)(G*8),G;U	at;ag:D	22(M),O;g(F)(O*1),O;I	O,$1;y	ah;A$1,O;U	ao;ah:A$1,O;ai:D	30(M),S;g(S)(F*1),S;I	O,S;AD	aj;W	G,G;U	at;aj:D	26(M),S;g(F)(S*1),S;I	O,S;AJ	ao;A	O,S;q$6,O;I	O,$3;AD	as;D	32(M),O;A(F)(O*1),J;D	4(J),O;D	24(M),L;g(L)(F*1),L;w$3,S;V	S,G;r	L,G;A(F)(O*1),O;I	G,$65535;AF	ak;A	J,J;A	G,S;w$5,G;q$134217726,G;V(F)(J*1),G;A	G,G;g(F)(G*1),G;q$63,S;V	S,G;U	an;ak:I	G,$1114111;AF	am;D	16(J),S;A(F)(S*1),S;I	S,G;AG	al;V$12,J;A(F)(J*1),G;V$-2,G;U	an;al:A	O,48a;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn35190(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	48a,O;A	44a,M;A	C,G;B	F,C;B	H,F;A	56a,H;U	an;am:V$12,J;A(F)(J*1),G;AK	G;an:D(O)(G*2),G;A	G,G;g(F)(G*1),O;ao:g	O,G;D	10(M),J;g(J)(F*1),J;I	J,G;AD	ap;W	G,G;U	at;ap:D	12(M),J;g(J)(F*1),J;AE$1,J;I	G,J;R	aq;W	G,G;U	at;aq:D	36(M),J;D	22(M),S;V$26,M;g(F)(M*1),M;A(J)(F*1),J;g(F)(S*1),S;I	M,G;AF	ar;r	M,O;V	S,O;ar:q$65534,O;D(O)(J*1),G;A	G,G;g(F)(G*1),G;A	G,M;w$8,G;AI$7,M;AJ	at;D(O)(J*1),J;D-1(J),J;A	J,J;T(F)(J*1),F;AA$8,F;AE	F,G;U	at;as:w$1,O;A	O,G;at:A	H,80(C);A	G,C
A C,r0+16(FP)
c

TEXT ·Fn34728(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,O;r	H,F;B	32(C),H;I	F,$65536;AC	a0;N Hp9(SB);U	ae;a0:D-32(O),F;A	F,80(C);K	G,G;Y	a7;A	G,F;A(F)(H*1),O;I	O,$3;Y	a7;I	O,$6;Y	a7
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	F,72a;D	8(G),F;A	F,68a;A(F)(H*1),G;B C,(d);A J,8a;A G,12a;N ·Fn34728(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F
A	l1+12(FP),H
V$12,H;A	H,64a;A(H)(F*1),G
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;N ·Fn34728(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F;B	72a,H;A(H)(F*1),M;I	M,$8;R	a1;A	68a,M;A(M)(F*1),M;V$112,M;A(M)(F*1),M;D	4(M),S;A(S)(F*1),L;K	L,L;Y	a7;A	M,52a;A	S,68a;W	G,G;U	aa;a1:q$-2,M;I	M,$10;R	a7
A	l1+12(FP),H
D	112(H),M;A(F)(M*1),S;D	4(S),L;A(F)(L*1),L;K	L,L;Y	a7;A	M,68a;W	G,G;U	a3;a2:A	H,G
A	l1+12(FP),H
a3:A	G,56a;K	G,G;AC	a4;W	S,S;U	a6;a4:D	4(S),L;A(F)(L*1),L;I	L,G;AG	a5;W	S,S;U	a6;a5:V$12,S;A(F)(S*1),S;D(S)(G*4),S;A	S,S;A(F)(S*1),S;a6:D	116(S),M;A(F)(M*1),G;V$108,H;A(F)(H*1),O
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn34729(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F;A	56a,H;t	H;A	68a,M;A(M)(F*1),S;D	4(S),L;A(L)(F*1),L;I	L,H;AF	a2;a7:V$32,80(C)
c
a8:
c
a9:A	52a,M;A	68a,S;A	H,G;B	72a,H;aa:A	G,60a;K	G,G;AC	ab;W	L,L;U	ad;ab:A(F)(S*1),L;I	L,G;AG	ac;W	L,L;U	ad;ac:D	12(M),L;A(F)(L*1),L;D(L)(G*4),L;A	L,L;A(F)(L*1),L;ad:D	116(L),H;A(F)(H*1),G;A	64a,H;A(F)(H*1),H;V$108,H;A(F)(H*1),O
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn34729(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F;A	60a,H;t	H;A	68a,M;A(M)(F*1),S;I	S,H;AF	a9;B	72a,H;A(H)(F*1),M;U	a1;ae:U	ae

TEXT ·Fn34924(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;I	J,$55295;AF	a0;A	J,H;w$4,J;q$268435454,J;B	·_consts+1968(SB),O;V	O,J;g(J)(F*1),J;A	H,O;q$31,H;D(H)(J*4),J;A	O,M;U	a5;a0:I	J,$65535;AF	a3;I	J,$56320;AJ	a1;A$640,C;U	a2;a1:W	C,C;a2:A	J,H;w$4,J;q$268435454,J;D(C)(J*1),O;B	·_consts+1968(SB),M;V	M,O;g(O)(F*1),O;A	H,M;q$31,H;D(H)(O*4),J;U	a5;a3:I	J,$1114111;y	a4;A	J,M;A$4756,J;U	a5;a4:A	J,H;w$10,J;q$4194302,J;B	·_consts+1976(SB),O;V	J,O;g(O)(F*1),O;A	H,M;w$4,H;q$126,H;D(H)(O*2),H;B	·_consts+1968(SB),O;V	O,H;g(H)(F*1),H;A	M,O;q$31,M;D(M)(H*4),J;A	O,M;a5:B	·_consts+1968(SB),H;D(H)(J*2),J;A	J,J;g(J)(F*1),F;E	F,G;A$1,F;AA	G,F;K$28672,F;Y	a7;I	M,$160;Y	a6;I	M,$8239;Y	a6;I	M,$8199;Y	a6;A$1,G;U	a9;a6:W	C,C
A C,r0+16(FP)
c
a7:D-9(M),G;I	G,$22;y	a8;W	G,G;U	a9;a8:D-28(M),G;I	G,$-14;Ag	CL;T	CL,G;a9:A	G,C
A C,r0+16(FP)
c

TEXT ·Fn35141(SB),$64-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
D	8(G),F;l	32(C),F;T(F),F;K	F,F;R	a4
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A$48,J;B C,(d);A J,8a;N ·gcasmFwdFn34278(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a0;B	32(G),F
A	l0+8(FP),H
D	8(H),O;A	C,(F)(O*1);K	C,C;Y	a3;V$44,H;A$65535,(F)(H*1);A	C,H;A$65534,(F)(H*1);D	25(C),H;s$0,(F)(H*1)
A	l1+12(FP),H
V$12,H;A(H)(F*1),H;q$15,H;I	H,$8;y	a2;A	O,52a;A	C,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Y	a1;a0:
c
a1:B	32(G),C
A	l2+16(FP),G
A	G,G;A$1,(C)(G*1);A	52a,G;A$0,(C)(G*1)
c
a2:A	C,48a;A	H,44a;D	24(C),O;s$1,(F)(O*1);B	·_consts+1984(SB),O;B(O)(F*1),O;D	26(C),M;B	O,(F)(M*1);B	·_consts+1992(SB),O;B(O)(F*1),O;D	33(C),M;B	O,(F)(M*1);D(H)(H*2),H;B	·_consts+2000(SB),O;D(O)(H*4),O;A	O,O;A(O)(F*1),O;D	20(C),M;A	O,(F)(M*1);D	16(C),M;A	O,(F)(M*1);D	12(C),M;A	O,(F)(M*1);B	·_consts+2008(SB),O;D(O)(H*4),H;A	H,H;g(F)(H*1),H;AA$7,H;D	8(C),O;AH	H,(F)(O*1);D	4(C),O;AH	H,(F)(O*1);D	6(C),O;AH	H,(F)(O*1);D	26(C),J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C
B	m+0(FP),G
B	32(G),G;A	48a,F;D(F)(C*1),H;D	26(H),H;A	44a,O;AE$48,O;A	H,H;s	DIB,(G)(H*1);D(F)(C*1),H;D	27(H),H;A	H,H;s$0,(G)(H*1);V$44,F;A$0,(G)(F*1)
c
a3:
A	l2+16(FP),C
A	C,C;A$7,(F)(C*1);a4:
c

TEXT ·Fn35160(SB),$64-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,O;r	H,F;I	F,$65536;AZ	a0;B	32(C),F;D-32(O),H;A	H,80(C);AA$10,G;D(G)(J*1),H;D	644(H),H;A	H,H;A(F)(H*1),H;A	H,O;q$15728640,H;D(G)(J*1),M;K	O,O;Al	DIB;T	DIB,O;I	H,$7340032;AY	SIB;T	SIB,H;K	O,H;R	a2;D(G)(J*1),H;D	260(H),H;A	H,H;A(F)(H*1),H;A	H,O;q$15728640,H;K	O,O;Al	DIB;T	DIB,O;I	H,$7340032;AY	SIB;T	SIB,H;K	O,H;R	a2;W	G,G;U	a5;a0:N Hp9(SB);a1:AP	C,C;U	a1;a2:A$1,G;a3:V$32,80(C);A	G,C
A C,r0+16(FP)
c
a4:V$8,G;a5:D(G)(M*1),H;A	H,H;A(H)(F*1),H;A	H,O;q$15728640,H;K	O,O;Al	DIB;T	DIB,O;I	H,$7340032;AY	SIB;T	SIB,H;K	O,H;R	a2;D(G)(M*1),H;D	4(H),H;A	H,H;A(H)(F*1),H;A	H,O;q$15728640,H;K	O,O;Al	DIB;T	DIB,O;I	H,$7340032;AY	SIB;T	SIB,H;K	O,H;R	a2;I	G,$1016;R	a4
B	C,m+0(FP)
A	J,l0+8(FP)
A	M,52a;W	G,G;U	a7;a6:V$4,G;a7:D(G)(M*1),H;A	H,H;A(F)(H*1),H;K	H,H;AZ	a8;A	80(C),O;A	96(C),S;A	O,L;r	S,O;I	O,$65536;AZ	a9;D-32(L),O;A	O,80(C);w$24,H;AA$10,H;D(H)(J*1),O;D	644(O),O;A	O,O;A(F)(O*1),O;A	O,S;q$15728640,O;D(H)(J*1),L;K	S,S;Al	R9B;T	R9B,S;I	O,$7340032;AY	DIB;T	DIB,O;K	S,O;R	ae;D(H)(J*1),H;D	260(H),H;A	H,H;A(F)(H*1),H;A	H,O;q$15728640,H;K	O,O;Al	DIB;T	DIB,O;I	H,$7340032;AY	SIB;T	SIB,H;K	O,H;R	ae;W	H,H;U	ad;a8:I	G,$1020;R	a6;U	aa;a9:N Hp9(SB);U	ab;aa:W	G,G;U	a3;ab:U	ab;ac:V$8,H;ad:D(H)(L*1),O;A	O,O;A(O)(F*1),O;A	O,S;q$15728640,O;K	S,S;Al	R9B;T	R9B,S;I	O,$7340032;AY	DIB;T	DIB,O;K	S,O;R	ae;D(H)(L*1),O;D	4(O),O;A	O,O;A(O)(F*1),O;A	O,S;q$15728640,O;K	S,S;Al	R9B;T	R9B,S;I	O,$7340032;AY	DIB;T	DIB,O;K	S,O;R	ae;I	H,$1016;R	ac;A	G,44a;A	L,48a;W	H,H;U	ah;ae:A$1,H;af:V$32,80(C);K	H,H;Y	a8;U	a2;ag:V$4,H;ah:D(H)(L*1),O;A	O,O;A(F)(O*1),O;K	O,O;AZ	ai;A	H,40a;w$24,O;A	O,G;B C,(d);A J,8a;A G,12a;N ·Fn35160(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;R	aj;B	F,C;A	44a,G
A	l0+8(FP),J
A	52a,M;A	48a,L;B	H,F;A	40a,H;ai:I	H,$1020;R	ag;W	H,H;U	af;aj:B	F,C;A	44a,G
A	l0+8(FP),J
A	52a,M;B	H,F;U	ae

TEXT ·Fn35271(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	O,O;AT	a0;A	O,F;q$7,O;B	32(C),C;K	O,O;R	a2;A	F,H;U	a3;a0:
c
a1:AK	O;a2:A	J,H;T(C)(H*1),H;A	G,M;AH	H,(C)(M*1);V$2,G;t	J;I	O,$1;R	a1;A	F,O;q$-8,O;A	F,H;A	O,F;a3:I	H,$8;AD	a0;V$8,F;U	a5;a4:V$8,J;V$16,G;a5:A	J,H;T(C)(H*1),H;A	G,O;AH	H,(C)(O*1);D	1(J),H;A	H,H;T(C)(H*1),H;D	2(G),O;A	O,O;AH	H,(C)(O*1);D	2(J),H;A	H,H;T(C)(H*1),H;D	4(G),O;A	O,O;AH	H,(C)(O*1);D	3(J),H;A	H,H;T(C)(H*1),H;D	6(G),O;A	O,O;AH	H,(C)(O*1);D	4(J),H;A	H,H;T(C)(H*1),H;D	8(G),O;A	O,O;AH	H,(C)(O*1);D	5(J),H;A	H,H;T(C)(H*1),H;D	10(G),O;A	O,O;AH	H,(C)(O*1);D	6(J),H;A	H,H;T(C)(H*1),H;D	12(G),O;A	O,O;AH	H,(C)(O*1);D	7(J),H;A	H,H;T(C)(H*1),H;D	14(G),O;A	O,O;AH	H,(C)(O*1);V$-8,F;I	F,$8;AG	a4;U	a0

TEXT ·Fn35337(SB),$56-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(C);K	G,G;AZ	a0;B	32(C),F;A	G,C;U	a2;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;K	C,C;AZ	a1
B	m+0(FP),J
B	32(J),F
A	l0+8(FP),J
A	C,G;U	a2;a1:A	C,44a
B	m+0(FP),C
A	l0+8(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),J
A	C,G;A	44a,C;a2:D-5(G),H;I	H,$3;AF	a3;A	J,H;U	ab;a3:I	C,$4;Y	a4;W	C,C;U	a9;a4:A	J,G;T(F)(G*1),G;V$-48,G;T	CL,G;I	G,$9;y	a5;W	C,C;U	a9;a5:D	1(J),G;AN(F)(G*1),H;v(H),H;q$223,H;V$-65,H;T	SIB,H;I	H,$26;AD	a6;T(F)(G*1),G;V$-48,G;T	CL,G;I	G,$9;y	a6;W	C,C;U	a9;a6:D	2(J),G;AN(F)(G*1),H;v(H),H;q$223,H;V$-65,H;T	SIB,H;I	H,$26;AD	a7;T(F)(G*1),G;V$-48,G;T	CL,G;I	G,$9;y	a7;W	C,C;U	a9;a7:D	3(J),G;AN(F)(G*1),J;v(J),J;q$223,J;V$-65,J;T	BL,J;I	J,$26;AD	a8;T(F)(G*1),G;V$-48,G;T	CL,G;I	G,$9;y	a8;W	C,C;U	a9;a8:A$1,C;a9:
A C,r0+16(FP)
c
aa:AK	G;t	J;ab:A	J,O;AN(F)(O*1),M;v(M),M;q$223,M;V$-65,M;T	R8B,M;I	M,$26;AD	ac;T(F)(O*1),O;V$-48,O;T	DIB,O;I	O,$9;AF	ad;ac:I	G,$1;R	aa;A$1,C;U	a9;ad:A	H,J;U	a3

TEXT ·Fn35425(SB),$32-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),O;A	H,M;r	O,H;I	H,$65536;AZ	a0;B	32(C),H;D-32(M),O;A	O,80(C);D	24(J),O;A(O)(H*1),O;K	O,O;Y	a7;U	a2;a0:N Hp9(SB);a1:AP	C,C;U	a1;a2:A	O,M;A(H)(M*1),M;V$8,M;l	M,H;E(H),H;B	64(C),M;k	M,H;y	a5;B	56(C),M;z$4,H;B(M)(H*1),S;B	8(M)(H*1),F;B	Ty6(SB),J;k	S,J;R	a4
B	C,m+0(FP)
B(F),H;A	O,J;N	H
B	m+0(FP),H
I	40(H),$0;Y	a3;W	C,C
A C,r0+16(FP)
c
a3:V$32,80(H)
A C,r0+16(FP)
c
a4:B	S,C;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:D	4(O),J;a7:D	48(J),O;A(O)(H*1),O;K	O,O;Y	a8;D	28(O),M;A(M)(H*1),M;K	M,M;Y	a6;A	M,O;U	a2;a8:I	G,$1114111;AG	ac;D	8(J),F;A(F)(H*1),F;A	F,O;A(O)(H*1),O;I	O,G;AG	ab;V$16,J;A(J)(H*1),J;D-1(J),O;I	J,$2;AZ	aa;D(F)(J*4),J;D-8(J),J;A	J,J;A(J)(H*1),J;I	J,G;AT	a9;A	O,J;w$1,O;K	O,O;Y	ae;W	M,M;U	ag;a9:A	O,J;U	ae;aa:A	O,J;U	ae;ab:W	J,J;U	ae;ac:W	G,G;ad:B	C,H;A	G,C;U	a3;ae:q$1,J;A	J,G;U	ad;af:A	O,S;A	J,O;A	S,J;ag:D(F)(O*4),S;A	S,S;A(S)(H*1),S;I	S,G;AG	ah;A	O,M;ah:AG	ai;A	J,O;ai:D(M)(O*1),J;w$1,J;I	M,J;R	af;A	O,J;U	ae

TEXT ·Fn35960(SB),$72-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	80(C),M;A	M,56a;D-16(M),S;A	S,80(C);B	·_consts+2016(SB),L;T(F)(L*1),L;AI$0,L;AJ	a0
A	G,l1+12(FP)
A	O,l2+16(FP)
A	S,60a;A$1,J;A$9758246,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn36001(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	56a,M;A	60a,S;a0:K	J,J;Y	a7;A	J,L;A(F)(L*1),L;V$48,L;g(F)(L*1),L;I	L,$2;R	a6;K	G,G;Y	a5;K	O,O;Y	a4;D	28(O),H;A(F)(H*1),H;D	24(O),L;A(F)(L*1),L;I	L,H;R	a1;W	G,G;U	a3;a1:A	S,H;V$-4,M;A	M,(F)(H*1);A	O,J;A$8389922,G;A	S,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn36063(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;B	32(F),G;I	C,$-1;R	a2
A	l0+8(FP),J
V$4,J;A$-4,(G)(J*1);B	F,C;A	56a,M;W	G,G;U	a3;a2:A	56a,J;D-4(J),H;A(H)(G*1),G;B	F,C;A	J,M;a3:A	M,80(C);A	G,C
A C,r0+24(FP)
c
a4:A$9260470,J;A$9123806,G;A$106,O;A$8886809,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;N Hp9(SB);U	ac;a5:A$9260256,J;A$9123806,G;A$105,O;A$8886809,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;N Hp9(SB);U	ab;a6:A$9560263,J;A$9123806,G;A$104,O;A$8886809,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;N Hp9(SB);U	aa;a7:A$9260851,J;A$9123806,G;A$103,O;A$8886809,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;N Hp9(SB);U	a9;a8:W	C,C
A C,r0+24(FP)
c
a9:U	a9;aa:U	aa;ab:U	ab;ac:U	ac

TEXT ·Fn3597(SB),$56-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),G;A	G,44a;V$-16,G;A	G,80(C);W	J,J;B C,(d);A J,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn3572(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
c
a1:B	32(F),G;I	C,$-1;R	a2;A	44a,C;A$1,J;U	a9;a2:A	44a,C;D-4(C),J;A(J)(G*1),J;I	J,$55295;AF	a3;A	J,H;w$4,J;q$268435454,J;B	·_consts+280(SB),O;V	O,J;g(J)(G*1),J;q$31,H;D(H)(J*4),J;U	a8;a3:I	J,$65535;AF	a6;I	J,$56320;AJ	a4;A$640,H;U	a5;a4:W	H,H;a5:A	J,O;w$4,J;q$268435454,J;V	J,H;B	·_consts+280(SB),M;V	M,H;g(H)(G*1),H;q$31,O;D(O)(H*4),J;U	a8;a6:I	J,$1114111;y	a7;A$6052,J;U	a8;a7:A	J,H;w$10,J;q$4194302,J;B	·_consts+272(SB),O;V	J,O;g(O)(G*1),O;A	H,M;w$4,H;q$126,H;D(H)(O*2),H;B	·_consts+280(SB),O;V	O,H;g(H)(G*1),H;q$31,M;D(M)(H*4),J;a8:B	·_consts+280(SB),H;D(H)(J*2),J;A	J,J;g(G)(J*1),J;B	·_consts+288(SB),H;D(H)(J*4),J;A	J,J;A(G)(J*1),J;w$8,J;K$1,J;A$2,J;A$3,H;u	H,J;a9:
A	l1+12(FP),H
V$8,H;A	J,(G)(H*1);A	C,80(F)
c

TEXT ·Fn3598(SB),$56-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),G;A	G,44a;V$-16,G;A	G,80(C);W	J,J;B C,(d);A J,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn3572(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
c
a1:B	32(F),G;I	C,$-1;R	a2;A	44a,C;A$1,J;U	aa;a2:A	44a,C;D-4(C),J;A(G)(J*1),J;I	J,$55295;AF	a3;A	J,H;w$4,J;q$268435454,J;B	·_consts+304(SB),O;V	O,J;g(J)(G*1),J;q$31,H;D(H)(J*4),J;U	a9;a3:I	J,$65535;AF	a6;I	J,$56320;AJ	a4;A$640,H;U	a5;a4:W	H,H;a5:A	J,O;w$4,J;q$268435454,J;V	J,H;B	·_consts+304(SB),M;V	M,H;g(H)(G*1),H;q$31,O;D(O)(H*4),J;U	a9;a6:I	J,$1114111;y	a7;A$3596,J;U	a9;a7:I	J,$919551;y	a8;A$13540,J;U	a9;a8:A	J,H;w$10,J;q$4194302,J;B	·_consts+296(SB),O;V	J,O;g(O)(G*1),O;A	H,M;w$4,H;q$126,H;D(H)(O*2),H;B	·_consts+304(SB),O;V	O,H;g(H)(G*1),H;q$31,M;D(M)(H*4),J;a9:B	·_consts+304(SB),H;D(H)(J*2),J;A	J,J;g(J)(G*1),J;q$3,J;I	J,$1;A$2,J;A$3,H;AS	H,J;aa:
A	l1+12(FP),H
V$8,H;A	J,(G)(H*1);A	C,80(F)
c

TEXT ·Fn3599(SB),$56-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),G;A	G,44a;V$-16,G;A	G,80(C);W	J,J;B C,(d);A J,8a;N ·gcasmFwdFn3096(SB)
B	m+0(FP),C
I	40(C),$0;R	a0;A	44a,G;V$-4,G
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn3572(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:
c
a1:B	32(F),G;I	C,$-1;R	a2;A	44a,C;A$1,J;U	aa;a2:A	44a,C;D-4(C),J;A(G)(J*1),J;I	J,$55295;AF	a3;A	J,H;w$4,J;q$268435454,J;B	·_consts+304(SB),O;V	O,J;g(J)(G*1),J;q$31,H;D(H)(J*4),J;U	a9;a3:I	J,$65535;AF	a6;I	J,$56320;AJ	a4;A$640,H;U	a5;a4:W	H,H;a5:A	J,O;w$4,J;q$268435454,J;V	J,H;B	·_consts+304(SB),M;V	M,H;g(H)(G*1),H;q$31,O;D(O)(H*4),J;U	a9;a6:I	J,$1114111;y	a7;A$3596,J;U	a9;a7:I	J,$919551;y	a8;A$13540,J;U	a9;a8:A	J,H;w$10,J;q$4194302,J;B	·_consts+296(SB),O;V	J,O;g(O)(G*1),O;A	H,M;w$4,H;q$126,H;D(H)(O*2),H;B	·_consts+304(SB),O;V	O,H;g(H)(G*1),H;q$31,M;D(M)(H*4),J;a9:B	·_consts+304(SB),H;D(H)(J*2),J;A	J,J;g(J)(G*1),J;q$3,J;I	J,$2;A$2,J;A$3,H;AS	H,J;aa:
A	l1+12(FP),H
V$8,H;A	J,(G)(H*1);A	C,80(F)
c

TEXT ·Fn36104(SB),$64-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
AQ	AL,(C);K	J,J;Y	a2;B	32(C),F;A	J,M;g(F)(M*1),M;I	M,$3;R	a1;K	G,G;Y	a6
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
D	8(J),M;A(M)(F*1),M;D	8(J),S;K	M,M;Y	a0;A	M,L;A(L)(F*1),L;I	L,O;AG	ac;U	aa;a0:W	F,F;U	a7;a1:A$9560313,J;A$9130324,G;A$181,O;A$8700980,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;N Hp9(SB);U	a5;a2:A$9260885,J;A$9130324,G;A$180,O;A$8700980,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;N Hp9(SB);U	a4;a3:
c
a4:U	a4;a5:U	a5;a6:
c
a7:A	S,52a;A	F,48a;A$20,J;B C,(d);A J,8a;N ·gcasmFwdFn36086(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;K	C,C;Y	a6;B	32(G),H;D	12(C),O;A$0,(H)(O*1);D	16(C),O;A	48a,M;A	M,(H)(O*1);D	8(C),O
A	l1+12(FP),M
A	M,(H)(O*1);D	4(C),O
A	l0+8(FP),S
A	S,(H)(O*1);A	C,O
A	l2+16(FP),S
A	S,(H)(O*1);A	52a,O;A	O,O;A	C,(H)(O*1);A	M,O;A(O)(H*1),H;K	H,H;Y	a6;B	64(G),O;E	H,H;k	O,H;y	a9;B	56(G),O;z$4,H;B(O)(H*1),M;B	8(O)(H*1),F;B	Ty6(SB),J;k	M,J;R	a8;B(F),H;A	C,J;B	G,C
A	l3+20(FP),G
j$-24;N	H;j$24
B	m+0(FP),H
I	40(H),$0;R	a3;U	a6;a8:B	M,C;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);aa:A	M,F;U	a7;ab:A	S,M;ac:D	16(M),S;A(S)(F*1),S;K	S,S;Y	ad;A	S,L;A(L)(F*1),L;I	L,O;AG	ab;D	16(M),F;A	S,M;A	F,S;U	aa;ad:D	16(M),S;W	F,F;U	a7

TEXT ·Fn36122(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;D	8(J),F;A(F)(G*1),F;D	12(J),H;A(H)(G*1),H;I	H,F;y	a1;A	H,O;r	F,H;A	F,M;r	O,F;A	H,O;q$7,H;I	F,$-8;AF	a0
A	J,l0+8(FP)
q$-8,O;W	C,C;U	a6;a0:W	C,C;U	a4;a1:W	C,C;a2:A	J,F;g(G)(F*1),F;V$4,J;A	C,H;w$5,C;V	C,H;V(G)(J*1),H;D(H)(F*1),C
A C,r0+16(FP)
c
a3:AK	H;t	M;A	F,C;a4:A	M,F;T(F)(G*1),F;Ad$997,C,O;V	O,F;I	H,$1;R	a3;A	F,C;U	a2;a5:V$-8,O;A	J,M;A	F,C
A	l0+8(FP),J
a6:D	7(M),F;A	F,F;T(F)(G*1),F;D	6(M),S;A	S,S;T(S)(G*1),S;D	5(M),L;A	L,L;T(L)(G*1),L;D	4(M),P;A	P,P;T(P)(G*1),P;D	3(M),X;A	X,X;T(X)(G*1),X;D	2(M),Z;A	Z,Z;T(Z)(G*1),Z;D	1(M),f;A	f,f;T(f)(G*1),f;A	M,J;T(J)(G*1),J;Ad$997,C,C;V	C,J;Ad$997,J,J;V	f,J;Ad$997,J,J;V	Z,J;Ad$997,J,J;V	X,J;Ad$997,J,J;V	P,J;Ad$997,J,J;V	L,J;Ad$997,J,J;V	S,J;Ad$997,J,J;V	J,F;D	8(M),J;I	O,$8;R	a5;K	H,H;Y	a7;A	F,C;A	J,M
A	l0+8(FP),J
U	a4;a7:
A	l0+8(FP),J
A	F,C;U	a2

TEXT ·Fn36520(SB),$88-12
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;A	80(C),H;A	H,60a;D-32(H),O;A	O,80(C);D	20(J),M;A	M,76a;A(M)(F*1),S;K	S,S;Y	a1;D	12(J),O;D	16(J),L;A(L)(F*1),G;A(F)(O*1),F;D-1(G),O;I	F,O;AD	a5;A	L,72a;V$8,G;A	G,64a;A	G,F;AA$2,F;A	S,J;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38025(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	76a,O;A	C,(H)(O*1);K	C,C;R	a0;A	60a,O;D-16(O),M;A$9555537,(H)(M*1);B	·_consts+1296(SB),M;A(H)(M*1),J;V$-16,O;B	F,C;A$9742251,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37939(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),H;A	76a,G;A(G)(H*1),C;a0:A	72a,G;A(H)(G*1),J;D(C)(J*4),O;D(C)(J*4),M;D	24(M),M;A	M,M;B$0,(H)(M*1);D(C)(J*4),M;D	16(M),M;A	M,M;B$0,(H)(M*1);D(C)(J*4),C;D	8(C),C;A	C,C;B$0,(H)(C*1);A	O,C;B$0,(H)(C*1);A	64a,C;A	C,(H)(G*1);B	F,C;A	60a,H;U	a5;a1:
A	J,l0+8(FP)
A	O,68a;A$4,J;B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	76a,H;A	C,(F)(H*1);K	C,C;R	a4;A	68a,O;A	O,H;A$9555537,(F)(H*1);B	·_consts+1296(SB),H;A(F)(H*1),J;B	G,C;A$9742251,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37939(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
c
a3:B	32(F),G;A	76a,J;A(J)(G*1),C;B	G,J;B	F,G;B	J,F;a4:A	C,C;A$0,(F)(C*1)
A	l0+8(FP),C
V$12,C;B$4294967296,J;B	J,(F)(C*1);B	G,C;A	60a,H;a5:A	H,80(C)
c

TEXT ·Fn36627(SB),$120-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	J,J;R	a0;W	C,C;U	a2;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
D(G)(G*4),J;AA$2,J;A	J,92a;B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C;K	C,C;Y	a1;A	C,80a
B	m+0(FP),G
B	32(G),F;W	J,J;W	H,H;A	92a,O;U	a4;a1:W	C,C;a2:
A C,r0+24(FP)
c
a3:A	84a,J;V$20,J;A	80a,C;B	H,F;A	G,H
B	m+0(FP),G
a4:A	J,84a;A	H,72a;A	O,60a;D(C)(J*1),H
A	l0+8(FP),O
D(O)(J*1),M;A	M,M;A(F)(M*1),M;A	H,H;A	M,(F)(H*1);D(C)(J*1),H;D	16(H),H;A	H,H;s$0,(F)(H*1);D(C)(J*1),H;D	12(H),H;A	H,H;A$0,(F)(H*1);D(J)(O*1),H;D	8(H),H;A	H,H;A(F)(H*1),H;D(J)(C*1),M;D	8(M),M;A	M,M;A	H,(F)(M*1);D(J)(O*1),H;D	4(H),H;A	H,H;B	H,96a;A(F)(H*1),J;A	J,56a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,88a;D	1(C),J;A	J,68a
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;K	C,C;Y	a6;A	88a,H;I	H,$-1;R	a5;K	C,C;U	a6;a5:A	C,76a;B	F,104a;A	C,J;A	68a,O;B	G,C;A	56a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	76a,F;K	F,F;A	F,C
B	m+0(FP),G
B	104a,F;a6:A	80a,J;A	84a,H;D(H)(J*1),O;D	4(O),O;A	O,O;A	C,(F)(O*1);Y	a7;B	96a,H;A(H)(F*1),J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	72a,G;t	G
B	m+0(FP),F
B	32(F),H;A	60a,O;D(C)(O*1),M;D(C)(O*1),O;D	1(O),O
A	l1+12(FP),S
I	S,G;R	a3
A	l2+16(FP),G
A	G,G;V(H)(G*1),M;D	1(M),F;A	F,(H)(G*1);A	80a,C;U	a2;a7:K	H,H;Y	a8;D(J)(H*1),H;D-16(H),H;A	72a,O;t	O;U	aa;a8:B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);W	C,C
A C,r0+24(FP)
c
a9:
B	m+0(FP),C
B	32(C),F;A	64a,H;V$-20,H;A	G,O;B	C,G;aa:A	H,64a;A	O,52a;A	H,H;A(F)(H*1),J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);A	52a,G;AK	G;I	G,$1;AG	a9
B	m+0(FP),G
A	80a,J;U	a8

TEXT ·Fn36857(SB),$112-12
Q
B m+0(FP),C
A	80(C),F;A	F,80a;V$-16,F;A	F,64a;A	F,80(C);W	J,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn14212(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a0;B	32(F),H;A	C,G;A$9324597,J;U	a2;a0:W	C,C
A C,r0+8(FP)
c
a1:t	C;t	J;a2:A	C,O;T(O)(H*1),O;A	J,M;T(M)(H*1),M;I	M,O;R	a3;A	O,P;U	a4;a3:D-65(O),S;T	R9B,S;D-65(M),L;T	R10B,L;A	O,P;AE$32,O;A	M,X;AE$32,M;I	S,$26;Aa	O,P;I	L,$26;Aa	M,X;I	X,P;R	a5;a4:K	P,P;R	a1;W	P,P;U	a6;a5:r	X,P;a6:K	P,P;Y	a7;A	G,C;A$9174115,J;U	aa;a7:W	C,C;a8:A	80a,G;A	G,80(F)
A C,r0+8(FP)
c
a9:t	G;t	J;aa:A	G,O;T(O)(H*1),O;A	J,M;T(M)(H*1),M;I	M,O;R	ab;A	O,P;U	ac;ab:D-65(O),S;T	R9B,S;D-65(M),L;T	R10B,L;A	O,P;AE$32,O;A	M,X;AE$32,M;I	S,$26;Aa	O,P;I	L,$26;Aa	M,X;I	X,P;R	ad;ac:K	P,P;R	a9;W	P,P;U	ae;ad:r	X,P;ae:K	P,P;R	af;W	C,C;U	a8;af:A	C,92a;A$1,J;A	C,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37853(SB);E 16a,C;K	C,C;Y	am;A	C,72a
B	m+0(FP),G
B	32(G),F;A	C,H;A(F)(H*1),F;K	F,F;A$9272088,J;A$9370927,F;u	F,J;A	J,60a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,76a;D	1(C),J;A	J,88a
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C;A	C,68a
B	m+0(FP),G
B	32(G),F;K	C,C;R	ag;A	72a,J;K	J,J;U	ai;ag:A	76a,H;I	H,$-1;R	ah;A	72a,J;K	J,J;U	ai;ah:B	F,96a;A	C,J;A	88a,O;B	G,C;A	60a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	72a,J;K	J,J;A	68a,C
B	m+0(FP),G
B	96a,F;ai:AY	SIB;T	SIB,H;I	J,$26797160;AY	R8B;T	R8B,M;q	M,H;I	J,$26797184;AY	R8B;T	R8B,M;q	M,H;I	J,$28255296;AY	R8B;T	R8B,M;q	H,M;I	J,$28255320;AY	SIB;T	SIB,H;K	M,H;R	aj;K	C,C;U	ak;aj:B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),F;A	68a,J;K	J,J;A	J,C
B	m+0(FP),G
ak:Y	al;A$-880,J;U	ao;al:B	G,F;A$-1,C;U	a8;am:
B	m+0(FP),F
A$-1,C;U	a8;an:V$8,J;A	O,C;ao:B	·_consts+2024(SB),H;V	J,H;A(F)(H*1),H;A	C,O;U	aq;ap:t	C;t	H;aq:A	C,M;T(F)(M*1),M;A	H,S;T(F)(S*1),S;I	S,M;R	ar;A	M,X;U	as;ar:D-65(M),L;T	R10B,L;D-65(S),P;T	R11B,P;A	M,X;AE$32,M;A	S,Z;AE$32,S;I	L,$26;Aa	M,X;I	P,$26;Aa	S,Z;I	Z,X;R	at;as:K	X,X;R	ap;W	X,X;U	au;at:r	Z,X;au:K	X,X;Y	av;I	J,$-8;R	an;A	80a,H;V$-12,H;A	O,(F)(H*1);A	64a,O;A	O,H;A	92a,M;A	M,(F)(H*1);B	·_consts+1296(SB),H;A(F)(H*1),J;A	J,84a;B	G,C;A$9585594,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn36870(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a0;A$10,J;A	84a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37942(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a0;A	68a,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
A$-1,C;U	a8;av:A	J,56a;B	G,C;A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);B	·_consts+2032(SB),G;A	56a,F;V	F,G
B	m+0(FP),F
l	32(F),G;A(G),C;U	a8

TEXT ·Fn36947(SB),$112-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B l2+16(FP),O
E l3+24(FP),H
B	32(C),F;A	80(C),J;A	J,56a;V$-192,J;q$-64,J;A	J,68a;A	J,80(C);D	84(J),M;B$0,(F)(M*1);D	92(J),M;B$0,(F)(M*1);D	100(J),M;A$0,(F)(M*1);D	144(J),M;s$0,(F)(M*1);D	120(J),M;B$0,(F)(M*1);D	16(H),M;A	M,M;A(M)(F*1),M;D	104(J),S;A	M,(F)(S*1);D	20(H),M;A	M,M;B(M)(F*1),M;D	108(J),S;B	M,(F)(S*1);D	28(H),M;A	M,M;A(M)(F*1),M;D	116(J),S;A	M,(F)(S*1);A	H,M;A(M)(F*1),M;D	64(J),S;q$67108863,M;A	M,(F)(S*1);D	3(H),M;A	M,M;A(M)(F*1),M;D	68(J),S;w$2,M;q$67108611,M;A	M,(F)(S*1);D	6(H),M;A	M,M;A(M)(F*1),M;D	72(J),S;w$4,M;q$67092735,M;A	M,(F)(S*1);D	9(H),M;A	M,M;A(M)(F*1),M;D	76(J),S;w$6,M;q$66076671,M;A	M,(F)(S*1);V$12,H;A	H,H;A(H)(F*1),H;D	80(J),M;w$8,H;q$1048575,H;A	H,(F)(M*1);V$64,J;A	J,64a;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn36945(SB)
B	m+0(FP),C
B	32(C),F;A	68a,G;D	120(G),H;A	H,H;B(H)(F*1),O;Af	O,O;Y	a1;D(O)(G*1),H;D	128(H),H;A	H,H;s$1,(F)(H*1);AN	1(O),H;k	H,$15;AF	a0;D-15(O),H;AU	H;K	H,H;Y	a0;B	F,96a;D(O)(G*1),J;D	129(J),J;W	G,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB)
B	m+0(FP),C
A	68a,G;B	96a,F;a0:D	128(G),H;D	144(G),M;A	M,M;s$1,(F)(M*1);A	64a,J;A	H,G;A$16,O;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn36951(SB)
B	m+0(FP),C
B	32(C),F;A	68a,G;a1:D	116(G),H;A	H,H;A(H)(F*1),H;B	H,88a;D	112(G),O;A	O,O;A(O)(F*1),O;D	108(G),M;A	M,M;A(M)(F*1),M;D	84(G),S;A	S,S;D	100(G),L;A	L,L;D	96(G),P;A	P,P;D	92(G),X;A	X,X;D	88(G),Z;A	Z,Z;A(Z)(F*1),Z;A	Z,f;w$26,Z;V(F)(X*1),Z;A	Z,52a;A	Z,X;w$26,Z;V(F)(P*1),Z;A	Z,P;w$26,Z;V(F)(L*1),Z;A	Z,60a;A	Z,L;w$26,Z;D(Z)(Z*4),Z;V(F)(S*1),Z;A	Z,S;q$67108863,Z;V$5,Z;q$67108863,f;A	S,J;w$26,S;V	f,S;A	Z,f;w$26,Z;V	S,Z;A	Z,80a;q$67108863,X;w$26,Z;V	Z,X;A	X,76a;A	P,Z;q$67108863,P;w$26,X;V	X,P;A	P,X;w$26,P;q$67108863,L;D(L)(P*1),C;D(P)(L*1),L;D-67108864(L),L;A	L,P;Am$31,L;w$31,P;AK	P;q	L,S;A	80a,H;q	P,H;q$67108863,H;AE	S,H;A	H,S;AA$26,H;q	P,f;q$67108863,f;q	L,J;q$67108863,J;AE	J,f;AE	f,H;A	H,72a;D	104(G),f;A	f,f;A(f)(F*1),f;V	H,f;D	48(G),J;A	J,84a;A	J,J;A	f,(F)(J*1);B	F,J;A	52a,F;q	L,F;q$67108863,F;A	76a,H;q	P,H;q$67108863,H;AE	H,F;w$6,S;A	F,H;AA$20,F;AE	S,F;D	52(G),S;A	S,S;q	L,Z;q$67108863,Z;q	P,X;q$67108863,X;AE	X,Z;A	Z,X;AA$14,Z;w$12,H;AE	Z,H;D	56(G),Z;A	Z,Z;q	C,P;B	Z,C;A	60a,Z;q	Z,L;AE	L,P;AA$8,P;w$18,X;AE	P,X;D	60(G),L;A	L,L;A	F,F;l	M,F;A	H,H;l	O,H;A	X,O;B	88a,M;l	M,O;A	72a,M;I	M,f;SETHI	R8B;T	R8B,M;l	M,F;A	F,(J)(S*1);Ak$32,F;l	H,F;B	F,H;Ak$32,F;l	O,F;A	H,(J)(C*1);A	F,(J)(L*1)
B	m+0(FP),C
A	64a,J;A$88,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37037(SB)
B	m+0(FP),F
B	32(F),H;A	80(F),O;D-4(O),M
A	l0+8(FP),S
A	S,(H)(M*1);D-8(O),S;A	84a,L;A	L,(H)(S*1);V$-10,O;AH$0,(H)(O*1);W	C,C;U	a3;a2:V$2,C;a3:g(O)(H*1),G;A(M)(H*1),J;D(C)(J*1),L;A	L,L;T(L)(H*1),L;A(S)(H*1),P;D(C)(P*1),X;A	X,X;T(X)(H*1),X;W	X,L;AE	G,L;AH	L,(H)(O*1);g	L,G;D(C)(J*1),J;D	1(J),J;A	J,J;T(J)(H*1),J;D(C)(P*1),L;D	1(L),L;A	L,L;T(L)(H*1),L;W	L,J;AE	G,J;AH	J,(H)(O*1);I	C,$14;R	a2;g	J,G;AK	G;AH	G,(H)(O*1);B	·_consts+2040(SB),J;g(J)(H*1),J;g	G,G;w$2,J;w$15,G;W	J,G;AH	G,(H)(O*1);A	56a,J;A	J,80(F);g	G,C;AK	C
A C,r0+32(FP)
c

TEXT ·Fn36948(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	G,H;A(F)(H*1),H;A	J,O;q$67108863,H;A	H,(F)(O*1);D	3(G),H;A	H,H;A(F)(H*1),H;D	4(J),O;A	O,O;w$2,H;q$67108611,H;A	H,(F)(O*1);D	6(G),H;A	H,H;A(F)(H*1),H;D	8(J),O;A	O,O;w$4,H;q$67092735,H;A	H,(F)(O*1);D	9(G),H;A	H,H;A(F)(H*1),H;D	12(J),O;A	O,O;w$6,H;q$66076671,H;A	H,(F)(O*1);D	12(G),H;A	H,H;A(F)(H*1),H;D	20(J),O;A	O,O;B$0,(F)(O*1);D	28(J),O;A	O,O;B$0,(F)(O*1);D	36(J),O;A	O,O;A$0,(F)(O*1);D	16(J),O;A	O,O;w$8,H;q$1048575,H;A	H,(F)(O*1);D	16(G),H;A	H,H;A(F)(H*1),H;D	40(J),O;A	O,O;A	H,(F)(O*1);D	20(G),H;A	H,H;A(F)(H*1),H;D	44(J),O;A	O,O;A	H,(F)(O*1);D	24(G),H;A	H,H;A(F)(H*1),H;D	48(J),O;A	O,O;A	H,(F)(O*1);V$28,G;A	G,G;A(F)(G*1),G;D	80(J),H;A	H,H;s$0,(F)(H*1);D	56(J),H;A	H,H;B$0,(F)(H*1);V$52,J;A	J,J;A	G,(F)(J*1);W	C,C
A C,r0+16(FP)
c

TEXT ·Fn37227(SB),$88-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
A	80(C),F;A	96(C),M;A	F,S;r	M,F;I	F,$65536;AC	a0;N Hp9(SB);U	at;a0:B	32(C),F;D-32(S),M;A	M,80(C);D	84(J),M;A(M)(F*1),S;K	S,S;Y	a6;D	72(H),S;A(S)(F*1),S;K	S,S;Y	a6
B	C,m+0(FP)
A	J,l0+8(FP)
A	O,l2+16(FP)
A	M,76a;D	68(H),S;A	S,72a;A(S)(F*1),F;K	F,F;R	a1
A	G,l1+12(FP)
A	O,G;A$8939413,O;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37138(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;K	C,C;Y	a5
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	C,F
B	m+0(FP),C
a1:A	F,64a;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37137(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;A	C,68a;K	C,C;R	a2;B	32(F),S;U	aj;a2:B	F,C;A$9357749,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;K	C,C;AT	a4;A	68a,O;A	O,S;T(S)(F*1),S;K	S,S;Y	a3;B	·_consts+2048(SB),L;T(L)(F*1),P;A	O,J;U	al;a3:A	O,C;B	F,S;B	G,F;U	aj;a4:A	68a,C;U	a8;a5:B	F,C
A	l0+8(FP),J
W	G,G
A	l2+16(FP),O
A$9756104,H;A	G,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn37099(SB)
B	m+0(FP),F
I	40(F),$0;R	a7;B	F,C;a6:V$32,80(C)
c
a7:
c
a8:K	C,C;Y	a9;B	G,C
A	l0+8(FP),J
W	G,G
A	l2+16(FP),O
A$9726014,H;A	G,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn37099(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),H;U	ac;a9:A	76a,H;A(F)(H*1),H;V$32,H;A(F)(H*1),J;B	G,C;A	64a,G;A	68a,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15377(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a7;B	32(F),H;K	C,C;R	aa;B	F,C;U	ac;aa:A	76a,O;A(O)(H*1),J;K	J,J;Y	ab;A	C,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15399(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),H;U	ac;ab:A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn15359(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),H;ac:A	72a,O;A(H)(O*1),O;A	64a,J;I	O,J;Y	ad;B	·_consts+960(SB),O;l	O,H;E(H),H;B	64(C),O;k	O,H;y	ai;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty0(SB),H;k	M,H;R	ah;B(F),G;j$-32;N	G;j$32
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),H;A	68a,J;K	J,J;U	ae;ad:A	68a,J;K	J,J;ae:Y	a6;l	·_consts+960(SB),H;E(H),H;B	64(C),O;k	O,H;y	ag;B	56(C),O;z$4,H;B(H)(O*1),M;B	8(H)(O*1),F;B	Ty0(SB),H;k	M,H;R	af;B(F),G;j$-32;N	G;j$32
B	m+0(FP),G
I	40(G),$0;R	a7;B	G,C;U	a6;af:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ag:N	Tbnd(SB);ah:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ai:N	Tbnd(SB);aj:B	F,G;W	C,C;B	S,F;U	a8;ak:t	O;al:T	R9B,S;I	P,S;R	ao;I	O,$9357749;Y	ap;W	H,H;U	an;am:t	H;an:D(H)(O*1),S;A	S,S;T(S)(F*1),S;D(L)(H*1),X;T(X)(F*1),X;I	X,S;R	ao;D-1(C),X;I	H,X;Y	ar;K	S,S;R	am;U	aq;ao:D	1(O),S;T(S)(F*1),S;K	S,S;R	ak;U	as;ap:A	O,C;U	a8;aq:A	O,C;U	a8;ar:A	O,C;U	a8;as:A	J,C;B	F,S;B	G,F;U	aj;at:U	at

TEXT ·Fn37250(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
AQ	AL,(C);K	O,O;Y	a4;B	32(C),F;D	4(O),S;A(S)(F*1),S;I	S,$1;R	a3
B	C,m+0(FP)
D	12(O),S;A(S)(F*1),S;K	S,S;R	a2;D	12(H),M;A(M)(F*1),G;K	G,G;R	a0;D	36(O),S;A(S)(F*1),S;K	S,S;R	ab;W	C,C;U	a5;a0:A	G,S;T(S)(F*1),S;I	S,$120;R	ab;I	G,$8792038;R	a1;A$1,J;U	aa;a1:A	G,J;A$8792038,S;U	a8;a2:A	G,O;A$9795416,H;W	M,M;A	M,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn37099(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;W	C,C
A C,r0+24(FP)
c
a3:W	C,C;U	a5;a4:W	C,C;a5:
A C,r0+24(FP)
c
a6:W	C,C
A C,r0+24(FP)
c
a7:t	G;t	S;a8:A	G,L;T(L)(F*1),L;A	S,P;T(P)(F*1),P;I	P,L;R	a9;K	L,L;R	a7;A	J,G;A$1,J;U	aa;a9:A	J,G;W	J,J;aa:K	J,J;R	ac;ab:
A	H,l3+20(FP)
A	M,68a;D	48(O),S;A(S)(F*1),S;K	S,S;Y	ad;K	G,G;U	am;ac:W	C,C;U	a5;ad:
A	O,l2+16(FP)
A	O,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15433(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),H;K	C,C;Y	ag;D	8(C),M;A(M)(H*1),M
A	l3+20(FP),S
D	8(S),L;A(H)(L*1),L;I	L,M;Y	af;K	M,M;Y	ae;K	L,L;R	aj;W	C,C;U	ah;ae:W	C,C;U	ah;af:A$1,C;U	ah;ag:
A	l3+20(FP),M
V$8,M;A(H)(M*1),G;A	68a,M;A(H)(M*1),O;B	F,C
A	l2+16(FP),J
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15353(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a6;U	a5;ah:K	C,C;Y	ag;W	C,C;U	a5;ai:t	M;t	L;aj:A	M,P;T(P)(H*1),P;A	L,X;T(X)(H*1),X;I	X,P;R	ak;K	P,P;R	ai;A$1,C;U	ah;ak:W	C,C;U	ah;al:K	G,G;am:AY	R10B;D	12(S),P;A(P)(F*1),P;T	R10B,L;K	P,P;AR	R12B;T	R12B,X;I	X,L;Y	at;I	P,G;Y	au;K	P,P;R	an;W	J,J;U	as;an:K	G,G;R	ao;W	J,J;U	as;ao:A	G,J;U	aq;ap:t	P;t	G;aq:A	P,L;T(L)(F*1),L;A	G,X;T(X)(F*1),X;I	X,L;R	ar;K	L,L;R	ap;A	J,G;A$1,J;U	as;ar:A	J,G;W	J,J;as:K	J,J;R	au;at:A	S,S;A(S)(F*1),S;K	S,S;R	al;U	ad;au:D	8(S),G;A(G)(F*1),G;D	8(H),J;A(F)(J*1),J;I	J,G;Y	av;K	G,G;Y	av;K	J,J;R	ax;av:W	C,C
A C,r0+24(FP)
c
aw:t	G;t	J;ax:A	G,H;T(H)(F*1),H;A	J,O;T(O)(F*1),O;I	O,H;R	av;K	H,H;R	aw;U	av

TEXT ·Fn37283(SB),$112-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),O;A	H,M;r	O,H;I	H,$65536;AC	a0;N Hp9(SB);U	b3;a0:B	32(C),H;D-16(M),O;A	O,80(C);l	·_consts+2056(SB),H;E(H),H;B	64(C),O;k	O,H;y	b2;B	56(C),O;z$4,H;B(H)(O*1),S;B	8(H)(O*1),F;B	Ty3(SB),H;k	S,H;R	b1
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,84a;B(F),G;A$16,J;j$-24;N	G;j$24
B	m+0(FP),G
I	40(G),$0;R	a2;A	C,52a;B	32(G),H;K	C,C;R	a1;B	·_consts+2064(SB),M;B	·_consts+2072(SB),S;l	H,S;E(S),S;B	64(G),L;A(M)(H*1),J;k	L,S;y	b0;B	56(G),H;z$4,S;B(S)(H*1),M;B	8(S)(H*1),F;B	Ty11(SB),H;k	M,H;R	az;B(F),H;B	G,C;A$9722269,G;W	O,O;j$-24;N	H;j$24
B	m+0(FP),H
I	40(H),$0;R	a2;B	H,C;A	84a,O;U	a5;a1:D	8(C),F;B$0,(H)(F*1);A	C,F;B	F,96a;B$0,(H)(F*1)
A	l0+8(FP),F
A	F,F;B	F,88a;A(F)(H*1),J;B	G,C
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37163(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),H;B	96a,M;A	C,(H)(M*1);A	84a,M;V$-4,M;A	C,(H)(M*1);A	C,J;A$23571,G
A	l0+8(FP),O
B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15181(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F;A	84a,O;D-8(O),H
A	l0+8(FP),M
A	M,(F)(H*1);B	88a,H;A(F)(H*1),H;K	H,H;Y	a3;D	8(H),M;A(M)(F*1),M;K	M,M;R	a4;U	ay;a2:W	C,C
A C,r0+16(FP)
c
a3:W	M,M;a4:K	M,M;Y	a5
A	l1+12(FP),G
U	a7;a5:A	O,80(C);A	52a,C
A C,r0+16(FP)
c
a6:A	H,M;a7:A	M,60a;K	M,M;Y	ao;D	172(M),H;A(F)(H*1),H;K	H,H;Y	ao;K	G,G;R	a8;W	H,H;U	an;a8:D	4(H),S;A(F)(S*1),S;K	S,S;R	a9;W	H,H;U	an;a9:D	16(H),L;A(F)(L*1),L;A	G,P;T(F)(P*1),P;A	L,X;W$15104,L;AM$15,X;K	P,P;Y	aa;D	1(G),Z;U	ax;aa:A	H,P;A(F)(P*1),P;D(L)(L*8),L;D(L)(L*8),Z;V	X,L;AK	S;AM$7,L;D(L)(L*4),L;V	Z,L;AM$7,L;D(L)(L*4),L;W	L,Z;A	L,X;AM$14,L;V	Z,L;W	L,X;A	L,Z;AM$26,L;V	X,L;W	L,Z;A	L,X;AM$5,L;V	Z,L;W	L,X;AM$24,L;V	X,L;A	S,X;q	L,S;D(S)(S*4),Z;D(P)(Z*4),Z;A	Z,f;A(F)(f*1),f;K	f,f;R	ab;W	H,H;U	an;ab:A	H,56a;A	P,76a;A	L,72a;A	X,80a;A	S,68a;W	J,J;U	ad;ac:A	Z,f;A	L,Z;A	72a,L;ad:AE$-2147483648,L;I	f,L;R	ah;A	Z,64a;A	J,48a;D	4(Z),L;D	12(H),f;A(F)(f*1),f;A(F)(L*1),L;K	f,f;Y	ae;I	G,L;R	ae;D	8(Z),f;A(F)(f*1),f;K	f,f;R	ae;D	12(Z),f;A(F)(f*1),f;K	f,f;Y	am;ae:A	L,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	af;B	F,C
A	l1+12(FP),G
A	48a,J;A	84a,O;A	60a,M;A	68a,S;A	76a,P;A	80a,X;A	64a,Z;B	H,F;A	56a,H;U	ah;af:A	64a,M;D	8(M),S;A(S)(H*1),S;K	S,S;Y	ag;B	F,C
A	l1+12(FP),G
A	48a,J;A	84a,O;A	68a,S;A	76a,P;A	80a,X;A	M,Z;B	H,F;A	56a,H;A	60a,M;U	ah;ag:D	12(M),S;A(S)(H*1),S;K	S,S;Y	al;B	F,C
A	l1+12(FP),G
A	48a,J;A	84a,O;A	68a,S;A	76a,P;A	80a,X;A	M,Z;B	H,F;A	56a,H;A	60a,M;ah:D(S)(J*1),L;D	1(L),L;D(S)(J*1),f;K	L,X;Y	ai;D	20(Z),L;U	aj;ai:A	P,L;aj:A	L,Z;A(F)(Z*1),Z;K	Z,Z;Y	ak;t	J;r	Z,f;t	f;q	X,f;I	f,J;AJ	ac;W	H,H;U	an;ak:W	H,H;U	an;al:B	F,C
A	l1+12(FP),G
A	84a,O;A	M,Z;B	H,F;A	60a,M;am:D	16(Z),H;A(F)(H*1),H;an:K	H,H;Y	ao;V$4,H;A(F)(H*1),H;K	H,H;R	ap;ao:W	H,H;ap:K	H,H;R	aq;K	M,M;U	ar;aq:V$-8,O;A	H,J;A$23572,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn15181(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F;A	60a,H;K	H,H
A	l1+12(FP),G
A	84a,O;A	H,M;ar:Y	as;D	8(M),H;A(F)(H*1),H;K	H,H;R	at;U	av;as:W	H,H;at:K	H,H;R	a6;U	a5;au:A	H,M;av:D	4(M),H;A(F)(H*1),H;K	H,H;R	at;A	M,H;A(F)(H*1),H;K	H,H;R	au;U	as;aw:t	Z;A	P,J;A	X,P;A	J,X;ax:T	R11B,P;V	P,L;D(L)(L*8),L;D(L)(X*1),P;A	Z,X;T(F)(X*1),X;AM$7,P;D(P)(P*4),P;K	X,X;R	aw;A	P,X;U	aa;ay:D	4(H),M;A(M)(F*1),M;K	M,M;R	a4;A	H,H;A(H)(F*1),H;K	H,H;R	ay;U	a3;az:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);b0:N	Tbnd(SB);b1:B	S,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);b2:N	Tbnd(SB);b3:AP	C,C;U	b3

TEXT ·Fn37488(SB),$96-20
Q
B m+0(FP),C
E l0+8(FP),J
A	80(C),F;A	96(C),M;A	F,S;r	M,F;I	F,$65536;AC	a0;N Hp9(SB);U	ai;a0:B	32(C),F;D-32(S),M;A	M,80(C);D	40(J),M;T(F)(M*1),M;K	M,M;Y	a1;A$-1,G;U	ah;a1:D	36(J),M;A(M)(F*1),M;I	M,$3;R	a3;I	J,$-12;Y	a2;D	12(J),G;V$16,J;A$0,(F)(J*1);A	G,G;A$23,(F)(G*1);a2:A$-1,G;U	ah;a3:D	32(J),M;A(M)(F*1),S;K	S,S;Y	a5;D	24(J),G;B(F)(G*1),G;AI$6,G;AD	a7;I	J,$-12;Y	a4;D	12(J),G;V$16,J;A$0,(F)(J*1);A	G,G;A$29,(F)(G*1);a4:A$-1,G;U	ah;a5:
B	C,m+0(FP)
A	J,l0+8(FP)
A	M,76a;A	J,S;B	S,80a;A(S)(F*1),F;K	F,F;Y	a6;A	F,J;B C,(d);A J,8a;N ·Fn37488(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ab;K	C,C;AZ	ac;B	G,C
A	l0+8(FP),J
a6:W	G,G;W	O,O;A	G,H;B C,(d);A J,8a;A G,12a;B O,16a;A H,24a;N ·gcasmFwdFn37455(SB);B 32a,C
B	m+0(FP),F
I	40(F),$0;R	ab;B	32(F),G;Af	C,C;AZ	a9;B	F,C
A	l0+8(FP),J
A	76a,M;B	G,F;a7:D	52(J),G;AH$0,(F)(G*1);I	J,$-12;Y	a8;D	12(J),G;A	G,G;B$0,(F)(G*1);a8:D	56(J),G;B$0,(F)(G*1);t(F)(M*1);W	G,G;U	ah;a9:B	80a,H;A(H)(G*1),J;K	J,J;R	aa;B	F,C;A$-1,G;U	ah;aa:B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn37456(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ab;B	G,C;A$-1,G;U	ah;ab:W	C,C
A C,r0+16(FP)
c
ac:B	32(G),F;B	80a,H;A(H)(F*1),J
A	l0+8(FP),H
D	12(H),O;K	J,J;R	ad;I	H,$-12;Y	ag;A	O,J;A$18,(F)(J*1);W	C,C;U	af;ad:A	O,72a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn37471(SB);E 16a,C
A	l0+8(FP),G
I	G,$-12;R	ae
B	m+0(FP),G
U	ag;ae:
B	m+0(FP),J
B	32(J),F;A	C,H;A(H)(F*1),H;A	72a,O;A	O,O;A	H,(F)(O*1);D	4(C),H;A(H)(F*1),H;A	H,C;A	G,H;B	J,G;af:D	16(H),J;A	C,(F)(J*1);ag:B	G,C;A$-1,G;ah:V$32,80(C);A	G,C
A C,r0+16(FP)
c
ai:U	ai

TEXT ·Fn37628(SB),$0-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
AQ	AL,(C);q$-4,M;K	M,M;Y	a0;B	32(C),F;W	C,C;U	a1;a0:W	C,C
A C,r0+32(FP)
c
a1:D(C)(H*1),J;A	J,J;A(F)(J*1),S;A	S,L;q$-67108864,S;D(C)(G*1),P;I	S,$-1811939328;R	a2;w$2,P;A	P,S;AU	P;K	O,O;u	S,P;D(L)(P*1),S;q$67108863,S;AE$-1811939328,S;U	a3;a2:A	L,S;q$-1627389952,L;I	L,$-1879048192;R	a4;A	S,L;w$3,S;D	131072(S),X;K$1835008,X;R	a4;w$12,P;A	P,X;AU	P;A	L,Z;w$29,L;q$3,L;q$2097148,S;AE	L,S;q$-1879048161,Z;K	O,O;u	X,P;V	P,S;A	S,L;AA$29,L;AE	Z,L;A	S,P;AA$3,P;q$2097120,P;AE	L,P;q$131072,S;AU	S;q$14680064,S;AE	P,S;a3:A	S,(F)(J*1);a4:V$4,C;I	M,C;AF	a1
A C,r0+32(FP)
c

TEXT ·Fn37631(SB),$16-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
AQ	AL,(C);q$-4,M;K	M,M;Y	a0;A	M,4a;B	32(C),F;A	G,J;AU	G;W	C,C;U	a3;a0:W	C,C;a1:
A C,r0+32(FP)
c
a2:V$-4,G;A	S,C;a3:D(H)(C*1),S;A	S,S;T(S)(F*1),L;I	L,$127;Y	a4;I	L,$64;R	a6;D(C)(H*1),P;D	1(P),P;A	P,P;T(F)(P*1),P;I	P,$64;AD	a5;U	a6;a4:D(C)(H*1),P;D	1(P),P;A	P,P;T(F)(P*1),P;I	P,$192;AD	a6;a5:D(H)(C*1),X;D	3(X),X;A	X,X;T(X)(F*1),Z;D(H)(C*1),f;D	2(f),f;A	f,f;T(f)(F*1),M;AA$16,P;AA$24,L;AE	P,L;AA$8,M;AE	L,M;AE	Z,M;D(C)(H*1),L;D	1(L),L;A	L,L;D(J)(C*1),P;K	O,O;A	G,Z;u	P,G;D(G)(M*4),G;A	G,M;w$2,G;s	CL,(F)(X*1);A	M,P;w$10,M;s	R8B,(F)(f*1);AA$7,P;Am$9,P;q$1069547520,P;A	P,M;w$24,P;AE$64,P;s	R11B,(F)(S*1);q$4128768,G;AE	M,G;w$16,G;s	CL,(F)(L*1);A	Z,G;A	4a,M;a6:D	4(C),S;I	M,S;AF	a2;A	S,C;U	a1

TEXT ·Fn37674(SB),$64-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B l2+16(FP),O
E l3+24(FP),H
B	32(C),F;D	16(J),M;A(F)(M*1),S;I	S,$23743;Y	a0;A	M,44a;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37545(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+24(FP),H
B	l2+16(FP),O
A	44a,M;a0:A$23743,(F)(M*1);A	J,M;A(F)(M*1),S;K	S,S;Y	a1;D	80(S),M;B(F)(M*1),M;U	a2;a1:B	M,48a;A$184,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37541(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a5;K	C,C;Y	a4;B	32(F),H
A	l0+8(FP),O
D	36(O),S;A$23744,(H)(S*1);D	24(O),S;A$23745,(H)(S*1);V$20,O;A$23746,(H)(O*1);B	48a,O;A	C,(H)(O*1);D	8(C),O;B$-1,(H)(O*1);D	80(C),O;B$32768,(H)(O*1);D	16(C),O;B$0,(H)(O*1);A	C,O;B$0,(H)(O*1);D	24(C),O;B$0,(H)(O*1);D	32(C),O;B$0,(H)(O*1);D	40(C),O;B$0,(H)(O*1)
A	l1+12(FP),G
B	l2+16(FP),O
A$32768,M;A	C,S;B	H,F
B	m+0(FP),C
A	l3+24(FP),H
a2:k	O,M;AJ	a3;A	S,40a;A	S,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37545(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),F;A	40a,G;D	80(G),J;B$32768,(F)(J*1)
A	l3+24(FP),H
B	l2+16(FP),O
A	G,S;a3:D	96(S),G;A$0,(F)(G*1);D	88(S),G;B$0,(F)(G*1);D	56(S),G;A$0,(F)(G*1);D	52(S),G;s	SIB,(F)(G*1);D	48(S),G;A$0,(F)(G*1);D	64(S),G;B$0,(F)(G*1);D	72(S),G;k	O,$1;A$1,J;CMOVQLS	J,O;B	O,(F)(G*1);W	C,C
A C,r0+32(FP)
c
a4:A$5,C
A C,r0+32(FP)
c
a5:W	C,C
A C,r0+32(FP)
c

TEXT ·Fn37820(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;D	28(J),F;A(F)(G*1),F;D	24(J),H;A(H)(G*1),H;D	6(H),O;A	H,M;r	F,H;D	369(H),S;A	O,O;B	O,L;z$32,O;At$613566757,L,L;l	O,L;RCRQ$1,L;Ak$34,L;D(L)(L*2),O;D(L)(O*2),O;r	O,M;r	M,F;t	F;A	F,F;B	F,O;z$32,F;At$613566757,O,O;l	F,O;RCRQ$1,O;Ak$34,O;A	S,F;B	F,M;z$32,F;At$613566757,M,M;l	F,M;RCRQ$1,M;Ak$34,M;D(M)(M*2),F;D(M)(F*2),F;A	H,M;r	F,H;D	369(H),F;I	F,$3;Ag	DL;T	DL,F;V	O,F;I	F,$53;Y	a3;K	F,F;R	a7;D	6(M),F;A	F,F;B	F,H;z$32,F;At$613566757,H,H;l	F,H;RCRQ$1,H;Ak$34,H;D(H)(H*2),F;D(H)(F*2),F;r	F,M;I	M,$-2;Y	a1;I	M,$-1;R	a2;D	20(J),F;A(G)(F*1),G;E	G,F;B	F,J;SARQ$63,F;A$2748779070,H;Au	H,J;SARQ$40,J;r	F,J;Ad$400,J,F;r	F,G;A	G,F;q$3,G;I	G,$1;Y	a0;A$52,F;U	a7;a0:D	1899(F),G;g	G,G;Ad$-1030792151,G,G;A	G,F;AM$30,G;I	G,$42949672;AF	a1;AM$28,F;I	F,$10737418;y	a1;A$52,F;U	a7;a1:A$53,C
A C,r0+16(FP)
c
a2:A$52,F;U	a7;a3:D	371(M),F;A	F,F;B	F,H;z$32,F;At$613566757,H,H;l	F,H;RCRQ$1,H;Ak$34,H;D(H)(H*2),F;D(H)(F*2),F;r	F,M;I	M,$-368;R	a5;D	20(J),F;A(G)(F*1),G;D-2000(G),F;I	G,$2147481747;Av	F,G;K$3,G;R	a6;D	1900(G),F;E	F,F;B	F,J;SARQ$63,F;A$2748779070,H;Au	J,H;B	H,J;SARQ$40,H;r	F,H;Ad$400,H,H;SARQ$38,J;r	F,J;Ad$100,J,F;A	G,J;r	F,G;r	H,J;I	G,$-1900;Y	a4;A$53,F;U	a7;a4:I	J,$-1900;R	a6;A$53,F;U	a7;a5:I	M,$-367;R	a6;A$53,F;U	a7;a6:A$1,F;a7:A	F,C
A C,r0+16(FP)
c

TEXT ·Fn37947(SB),$120-36
Q
B m+0(FP),C
E l0+8(FP),J
B l1+16(FP),G
E l2+24(FP),O
A	80(C),H;A	96(C),M;A	H,S;r	M,H;I	H,$65536;AZ	a5
B	C,m+0(FP)
A	J,l0+8(FP)
A	O,l2+24(FP)
B	32(C),H;D-32(S),M;A	M,80(C);D	68(J),M;A(M)(H*1),M;K	M,M;AZ	a4
B	G,l1+16(FP)
B	·_consts+2080(SB),S;A(S)(H*1),S;I	S,$28255056;Y	a0;A	M,80a;B C,(d);N ·gcasmFwdFn37797(SB)
B	m+0(FP),C
B	32(C),H
B	l1+16(FP),G
A	l0+8(FP),J
A	l2+24(FP),O
A	80a,M;a0:B	·_consts+2088(SB),S;A(S)(H*1),S;q$-1073741825,M;I	S,M;Y	a3;D	68(J),M;A	M,L;A(H)(L*1),P;K	P,P;A	S,X;u	P,S;A	S,(H)(L*1);Y	a2;AE$1073741824,X;K	S,S;A	X,P;u	S,X;A	X,(H)(L*1);Y	a1;A	M,72a;B	L,104a;A	P,92a;U	an;a1:A$1,F;U	al;a2:A$1,F;U	al;a3:W	F,F;U	al;a4:A$1,F;U	a7;a5:N Hp9(SB);a6:AP	C,C;U	a6;a7:I	O,$3;AD	a8;B	·_consts+848(SB),G;A$28,(H)(G*1);A$-1,G;U	af;a8:I	O,$1;R	a9;D	8(J),M;A(H)(M*1),M;K	M,M;Y	a9;D	4(J),S;A(H)(S*1),S;r	S,M;E	M,M;SUBQ	M,G;a9:A	F,64a;D	20(J),M;A(H)(M*1),S;D	24(J),L;A(H)(L*1),P;I	P,S;Y	aa;D	32(J),S;l	S,H;E(H),H;B	64(C),S;k	S,H;y	ak;B	56(C),S;z$4,H;B(H)(S*1),P;B	8(H)(S*1),H;B	Ty8(SB),S;k	P,S;R	aj;A	M,88a;A	L,84a;B	G,96a;B(H),M;W	G,G;A	G,O;B	H,F;j$-32;N	M;j$32
B	m+0(FP),C
I	40(C),$0;R	ab;B	32(C),H;A	88a,M;A(M)(H*1),M;K	M,M;Y	ae;B	96a,G;A	64a,F
A	l0+8(FP),J
A	l2+24(FP),O
A	84a,L;aa:A$0,(H)(L*1);D	16(J),M;B$0,(H)(M*1);D	36(J),M;l	M,H;E(H),H;B	64(C),M;k	M,H;y	ai;B	56(C),M;z$4,H;B(H)(M*1),S;B	8(H)(M*1),H;B	Ty12(SB),M;k	S,M;R	ah;B(H),M;B	H,F;j$-32;N	M;j$32
B	m+0(FP),H
I	40(H),$0;Y	ac;ab:W	C,C
A C,r0+32(FP)
c
ac:B	32(H),G;Af	C,C;AC	ad;B	H,C;A	64a,F
A	l0+8(FP),J
B	G,H;A$-1,G;U	af;ad:
A	l0+8(FP),F
D	4(F),J;B$0,(G)(J*1);A	F,J;q$-17,(G)(J*1);B	H,C;A	F,J;B	G,H;A	64a,F;W	G,G;U	af;ae:A	64a,F
A	l0+8(FP),J
A$-1,G;af:K	F,F;R	ag;D	68(J),F;A	F,F;A$0,(H)(F*1);ag:V$32,80(C);A	G,C
A C,r0+32(FP)
c
ah:B	S,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);ai:N	Tbnd(SB);aj:B	P,C;B	S,J;B	Ty1(SB),G;N	Tsig(SB);ak:N	Tbnd(SB);al:K	F,F;AR	R8B;T	R8B,F;U	a7;am:A	X,P;an:AI$30,S;AD	ao;A	S,X;AE$1073741824,S;A(H)(L*1),Z;I	X,Z;AS	S,Z;A	Z,(H)(L*1);R	as;ao:A	80(C),X;D-16(X),Z;A	Z,80(C);A$-100,F;U	aq;ap:V$4,F;aq:A(H)(L*1),Z;I	Z,S;R	ar;D-4(X),Z;A$0,(H)(Z*1);A(H)(L*1),f;I	f,S;R	ar;A$0,(H)(Z*1);A(H)(L*1),f;I	f,S;R	ar;A$0,(H)(Z*1);A(H)(L*1),f;I	f,S;R	ar;A$0,(H)(Z*1);I	F,$-4;R	ap;A(H)(L*1),Z;I	Z,S;R	ar;A	X,76a;A	S,68a;U	au;ar:A	X,80(C);as:A(H)(L*1),S;K	S,S;A	P,X;u	S,P;A	P,(H)(L*1);R	am;A$1,F;U	al;at:A	72a,M;A	G,S;au:A	M,J;A	S,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn38010(SB);E 24a,C
B	m+0(FP),C
B	32(C),F;B	104a,H;A(H)(F*1),M;A	68a,G;I	M,G;Y	at
B	l1+16(FP),G
A	l0+8(FP),J
A	l2+24(FP),O
A	72a,M;B	H,L;A	92a,P;A	76a,X;B	F,H;U	ar

TEXT ·Fn3853(SB),$64-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;V$56,G;A(F)(G*1),G;I	G,$18;R	ab
B	C,m+0(FP)
A	J,l0+8(FP)
B C,(d);A J,8a;N ·gcasmFwdFn3865(SB)
B	m+0(FP),C
I	40(C),$0;R	a4
A	l0+8(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn3864(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),F;K	C,C;Y	aa;D	56(C),H;A(H)(F*1),H;I	H,$1;Y	a3;I	H,$2;Y	a2;I	H,$18;R	a7;B	G,C
A	l0+8(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn3865(SB)
B	m+0(FP),C
I	40(C),$0;R	a4
A	l0+8(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn3864(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),F;K	C,C;Y	a1;D	56(C),H;A(H)(F*1),H;I	H,$1;Y	a0;I	H,$2;R	a7
A	l0+8(FP),J
A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn3855(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),G;U	a6;a0:
A	l0+8(FP),J
A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn3854(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),G;U	a6;a1:
A	l0+8(FP),G
A	G,J;A(J)(F*1),J;V$52,J;A(J)(F*1),J;D	160(G),H;s$0,(F)(H*1);V$164,G;A	J,(F)(G*1);A$1,C
A C,r0+24(FP)
c
a2:
A	l0+8(FP),J
A$2717,O;A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn3856(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),G;U	a6;a3:
A	l0+8(FP),J
A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn3852(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:W	C,C
A C,r0+24(FP)
c
a5:B	32(F),G;a6:K	C,C;Y	a8;I	C,$2;Y	a9;B	G,F;a7:
A	l0+8(FP),G
D	164(G),J;A$12,(F)(J*1);V$20,G;A(F)(G*1),G;V$51,G;s$1,(F)(G*1);a8:A$1,C
A C,r0+24(FP)
c
a9:
A	l0+8(FP),F
D	160(F),J;s$0,(G)(J*1);V$164,F;A$2,(G)(F*1);A$1,C
A C,r0+24(FP)
c
aa:
A	l0+8(FP),G
A	G,J;A(J)(F*1),J;V$52,J;A(J)(F*1),J;D	160(G),H;s$0,(F)(H*1);V$164,G;A	J,(F)(G*1);A$1,C
A C,r0+24(FP)
c
ab:D	20(J),G;A(G)(F*1),G;V$32,J;A(J)(F*1),J;A	J,H;A(H)(F*1),H;D	4(G),O;A	H,(F)(O*1);V$4,J;A(J)(F*1),J;V$16,G;A	J,(F)(G*1);A$1,C
A C,r0+24(FP)
c

TEXT ·Fn3870(SB),$48-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;D	60(G),H;A(H)(F*1),H;D	32(O),M;A(M)(F*1),S;I	S,H;AF	a9;D	4(G),S;A(S)(F*1),S;V	H,S;A	S,(F)(M*1);D	56(G),M;A(M)(F*1),M;D	44(O),S;A(S)(F*1),S;I	S,M;R	a0;D	36(O),S;A(S)(F*1),S;K	S,S;Y	a8;a0:D-2(M),S;E	S,S;k	S,$25;AF	a9
A	G,l1+12(FP)
A	O,l2+16(FP)
AN ·Fn3870_jt130(SB),L;U(L)(S*8);n$0x0F;n$0x1F;n$0x80;AB$0x7BE23FE7;n$0x0F;n$0x1F;n$0x80;AB$0x841DC018;U a2;n$0x0F;n$0x1F;n$0x80;AB$0x84F2FDA6;n$0x0F;n$0x1F;n$0x80;AB$0x7B0D0259;U a9;n$0x0F;n$0x1F;n$0x80;AB$0x7BE2309C;n$0x0F;n$0x1F;n$0x80;AB$0x841DCF63;U a1;n$0x0F;n$0x1F;n$0x80;AB$0x810ED499;n$0x0F;n$0x1F;n$0x80;AB$0x7EF12B66;U a7;n$0x0F;n$0x1F;n$0x80;AB$0x7BDF2145;n$0x0F;n$0x1F;n$0x80;AB$0x8420DEBA;U a3;n$0x0F;n$0x1F;n$0x80;AB$0x81350281;n$0x0F;n$0x1F;n$0x80;AB$0x7ECAFD7E;U a8;a1:A$22,F;U	a4;a2:A$24,F;U	a4;a3:A$26,F;a4:
B	C,m+0(FP)
A	J,l0+8(FP)
A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn3809(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),G;K	C,C;Y	a5
A	l0+8(FP),F
V$164,F;A	C,(G)(F*1);W	C,C
A C,r0+24(FP)
c
a5:
A	l2+16(FP),F
V$36,F;t(G)(F*1)
A	l1+12(FP),C
A C,r0+24(FP)
c
a6:W	C,C
A C,r0+24(FP)
c
a7:D	36(O),H;A(H)(F*1),O;K	O,O;Y	a9;V$44,J;A(J)(F*1),S;V$-4,S;A	S,L;A(L)(F*1),L;I	L,M;R	a9;A	S,(F)(J*1);D-1(O),J;A	J,(F)(H*1);A	G,C
A C,r0+24(FP)
c
a8:D	49(O),M;s$1,(F)(M*1);A	O,O;A$2721,(F)(O*1);D	108(J),O;A	H,(F)(O*1);D	48(J),G;a9:A	G,C
A C,r0+24(FP)
c

TEXT ·Fn395(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	36(J),H;A(H)(F*1),O;D	8(O),M;A(F)(M*1),S;I	S,$16;R	a0;A	H,60a;A	M,56a;A	O,H;B	H,64a;A(H)(F*1),J;A$512,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11463(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a5;A	C,44a;B	32(F),G;A	56a,H;A(G)(H*1),O;D	1(O),M;A	M,(G)(H*1);B	64a,H;A	C,(G)(H*1);AA$4,O;A	O,52a;D(C)(O*1),H;D	4(H),H;A	H,H;A$-1,(G)(H*1);D(C)(O*1),H;D	8(H),H;A	H,H;s$0,(G)(H*1);B	F,C;A$9054088,J;B C,(d);A J,8a;N ·Fn11471(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),F;A	52a,H;A	44a,M;D(M)(H*1),H;D	12(H),H;A	H,H;A	C,(F)(H*1);A	60a,H;A(H)(F*1),O;D	8(O),H;A(F)(H*1),S;B	G,C
A	l1+12(FP),G
A	l0+8(FP),J
a0:I	S,$16;AG	a4;A	O,H;D-1(S),M;A(F)(H*1),L;K	M,S;R	a1;B	H,64a;A	O,48a;A	S,F;AA$5,S;K	F,F;A$16,G;u	S,G;A	L,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11463(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),G;B	64a,H;A	C,(G)(H*1);A	48a,H;D	8(H),O;A(G)(O*1),S
A	l0+8(FP),J
A	H,O;B	G,F;A	C,L
B	m+0(FP),C
A	l1+12(FP),G
a1:D	8(O),H;D	1(S),O;A	O,(F)(H*1);D	20(J),H;A(H)(F*1),H;AA$4,S;K	H,H;R	a2;D(S)(L*1),H;D	4(H),H;A	H,H;A$0,(F)(H*1);W	H,H;U	a3;a2:D	8(J),O;A(O)(F*1),O;D(S)(L*1),M;D	4(M),M;A	M,M;A	H,P;r	O,H;A	H,(F)(M*1);A	P,H;T(F)(H*1),H;a3:A	L,40a;A	S,52a;D(L)(S*1),O;D	8(O),O;A	O,O;s	SIB,(F)(O*1);A	G,J;B C,(d);A J,8a;N ·Fn11471(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),G;A	52a,F;A	40a,J;D(J)(F*1),F;D	12(F),F;A	F,F;A	C,(G)(F*1);a4:
c
a5:
c

TEXT ·Fn4069(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	G,H;A(H)(F*1),M;I	O,M;y	a0
B	C,m+0(FP)
A	J,l0+8(FP)
A	O,l2+16(FP)
B	F,64a;B	H,56a;U	a1;a0:W	C,C
A C,r0+24(FP)
c
a1:A	M,M;A(M)(F*1),M;I	M,$127;AF	a2;D	12(J),S;A(F)(S*1),L;D	8(J),P;A(F)(P*1),P;I	P,L;Y	a6;D	1(L),P;A	P,(F)(S*1);D	4(J),S;A(F)(S*1),S;V	L,S;A	S,S;s	R8B,(F)(S*1);U	a5;a2:A	M,S;q$-128,M;I	M,$63360;R	a3;D	12(J),M;A(F)(M*1),L;D	8(J),P;A(F)(P*1),P;I	P,L;Y	a7;D	1(L),P;A	P,(F)(M*1);D	4(J),M;A(F)(M*1),M;V	L,M;A	M,M;s	R9B,(F)(M*1);U	a5;a3:D	16(J),M;A(M)(F*1),G;K	G,G;Y	a9;D	8(J),M;D	20(J),S;A(S)(F*1),L;D	12(J),P;A(F)(P*1),X;A(F)(M*1),M;D(L)(X*1),Z;I	M,Z;AD	a8;K	L,L;Y	a4;A	S,52a;A	P,48a;D	4(J),H;A(F)(H*1),F;D(F)(X*1),J;A	L,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB)
B	m+0(FP),C
B	64a,F
A	l0+8(FP),J
B	56a,H
A	l2+16(FP),O
A	52a,S;A	48a,P;a4:A(F)(P*1),M;V(F)(S*1),M;A	M,(F)(P*1);a5:A(H)(F*1),M;V$4,M;A	M,(F)(H*1);I	O,M;AF	a1;U	a0;a6:A$15,C
A C,r0+24(FP)
c
a7:A$15,C
A C,r0+24(FP)
c
a8:A$15,C
A C,r0+24(FP)
c
a9:A$1,C
A C,r0+24(FP)
c

TEXT ·Fn4300(SB),$64-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	40(G),H;A(H)(F*1),H;I	H,$84;R	a0;D	24(G),H;A(H)(F*1),H;K	H,H;R	ae;U	ac;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn4265(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),H
A	l0+8(FP),J
D	16(J),O;A(O)(H*1),M;D	8(M),S;A(S)(H*1),S;K	S,S;Y	a8;A	M,M;A(M)(H*1),M;D(M)(S*4),M;D-4(M),M;A	M,M;A(M)(H*1),M;K	M,M;Y	a8;A	O,52a;U	a2;a1:B	G,C
A	l0+8(FP),J
a2:D	12(M),S;A	S,48a;A(S)(H*1),L;I	L,$3;R	a3;D	4(M),L;A(L)(H*1),L;V$-128,L;I	L,$5;AD	a8;a3:A	M,J;B C,(d);A J,8a;N ·gcasmFwdFn4266(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a9;B	32(G),H;K	C,C;R	a7;A	48a,O;A(O)(H*1),O;I	O,$2;Y	a6;A	52a,O;A(O)(H*1),M;V$8,M;A(M)(H*1),S;K	S,S;Y	a4;AK	S;A	S,(H)(M*1);a4:A(O)(H*1),M;D	8(M),S;A(S)(H*1),S;K	S,S;Y	a5;A	M,M;A(M)(H*1),M;D(M)(S*4),M;D-4(M),M;A	M,M;A(M)(H*1),M;K	M,M;R	a1;B	G,C
A	l0+8(FP),J
U	a8;a5:B	G,C
A	l0+8(FP),J
U	a8;a6:B	G,C
A	l0+8(FP),J
U	a8;a7:B	G,C
A	l0+8(FP),J
a8:D	48(J),O;l	O,H;E(H),H;B	64(C),O;k	O,H;y	ab;B	56(C),O;z$4,H;B(O)(H*1),M;B	8(O)(H*1),F;B	Ty6(SB),H;k	M,H;R	aa;B(F),H
A	l1+12(FP),G
j$-24;N	H;j$24
B	m+0(FP),H
I	40(H),$0;R	a9
A C,r0+16(FP)
c
a9:W	C,C
A C,r0+16(FP)
c
aa:B	M,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn4301(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9
A C,r0+16(FP)
c
ad:A	O,G;ae:D	16(H),M;A(M)(F*1),M;K	M,M;R	af;A	G,O;U	ah;af:V$28,M;A(M)(F*1),M;I	M,$29;y	ag;A	G,O;U	ah;ag:E	M,M;A	G,O;B	M,G;A$1,S;AA	G,S;K$536872000,S;R	ai;ah:V$28,H;A(H)(F*1),H;K	H,H;R	ad;A	O,G;U	ac;ai:A	O,G;U	a0

TEXT ·Fn4764(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;B	·_consts+312(SB),F;A(F)(G*1),F;I	F,J;Y	aa;B	·_consts+320(SB),F;A(F)(G*1),F;I	F,J;Y	a9;B	·_consts+328(SB),F;A(F)(G*1),F;I	F,J;Y	a8;B	·_consts+336(SB),F;A(F)(G*1),F;I	F,J;Y	a7;B	·_consts+344(SB),F;A(F)(G*1),F;I	F,J;Y	a6;B	·_consts+352(SB),F;A(F)(G*1),F;I	F,J;Y	a5;B	·_consts+360(SB),F;A(F)(G*1),F;I	F,J;Y	a4;B	·_consts+368(SB),F;A(F)(G*1),F;I	F,J;Y	a3;B	·_consts+376(SB),F;A(F)(G*1),F;I	F,J;Y	a2;B	·_consts+384(SB),F;A(F)(G*1),F;I	F,J;Y	a1;B	·_consts+392(SB),F;A(F)(G*1),F;I	F,J;R	a0;A$23255388,C
A C,r0+16(FP)
c
a0:B	·_consts+400(SB),F;A(F)(G*1),G;I	G,J;A$0,C;A$23255220,G;AS	G,C
A C,r0+16(FP)
c
a1:A$23255360,C
A C,r0+16(FP)
c
a2:A$23255416,C
A C,r0+16(FP)
c
a3:A$23255248,C
A C,r0+16(FP)
c
a4:A$23255108,C
A C,r0+16(FP)
c
a5:A$23255136,C
A C,r0+16(FP)
c
a6:A$23255332,C
A C,r0+16(FP)
c
a7:A$23255304,C
A C,r0+16(FP)
c
a8:A$23255192,C
A C,r0+16(FP)
c
a9:A$23255164,C
A C,r0+16(FP)
c
aa:A$23255276,C
A C,r0+16(FP)
c

TEXT ·Fn4765(SB),$0-20
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;B	·_consts+312(SB),F;A(F)(G*1),F;I	F,J;R	a0;A$23255276,C;U	ac;a0:B	·_consts+320(SB),F;A(F)(G*1),F;I	F,J;R	a1;A$23255164,C;U	ac;a1:B	·_consts+328(SB),F;A(F)(G*1),F;I	F,J;R	a2;A$23255192,C;U	ac;a2:B	·_consts+336(SB),F;A(F)(G*1),F;I	F,J;R	a3;A$23255304,C;U	ac;a3:B	·_consts+344(SB),F;A(F)(G*1),F;I	F,J;R	a4;A$23255332,C;U	ac;a4:B	·_consts+352(SB),F;A(F)(G*1),F;I	F,J;R	a5;A$23255136,C;U	ac;a5:B	·_consts+360(SB),F;A(F)(G*1),F;I	F,J;R	a6;A$23255108,C;U	ac;a6:B	·_consts+368(SB),F;A(F)(G*1),F;I	F,J;R	a7;A$23255248,C;U	ac;a7:B	·_consts+376(SB),F;A(F)(G*1),F;I	F,J;R	a8;A$23255416,C;U	ac;a8:B	·_consts+384(SB),F;A(F)(G*1),F;I	F,J;R	a9;A$23255360,C;U	ac;a9:B	·_consts+392(SB),F;A(F)(G*1),F;I	F,J;R	aa;A$23255388,C;U	ac;aa:B	·_consts+400(SB),F;A(F)(G*1),F;I	F,J;Y	ab;A$9844351,G;U	ad;ab:A$23255220,C;ac:D	4(C),F;A(G)(F*1),G;ad:A	G,C
A C,r0+16(FP)
c

TEXT ·Fn4931(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,60a;D-32(O),H;A	H,68a;A	H,80(C);D-4(O),M;A	M,76a;A$0,(F)(M*1);D	16(J),M;D	28(J),S;A(S)(F*1),J;A	H,S;D-4(O),L;A(M)(F*1),M;A	M,64a;A	L,(F)(S*1);A$8391137,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a2;I	C,$-1;Y	a5;B	32(F),H;A	64a,M;D-7(M),S;A	S,S;T(H)(S*1),S;I	S,$1;R	a4;A	76a,S;A(S)(H*1),G;K	G,G;R	a0;D-24680(M),O;A	O,O;B(H)(O*1),O;D-24672(M),S;A	S,S;A(H)(S*1),S
A	l1+12(FP),L
D	8(L),P;A	S,(H)(P*1);A	L,S;B	O,(H)(S*1);U	a1;a0:D-24680(M),S;A	S,S;B(H)(S*1),S;V$-24672,M;A	M,M;A(H)(M*1),M;A	60a,O;D-16(O),L;A	M,(H)(L*1);D-24(O),M;B	S,(H)(M*1);V$-24,O;A	O,72a;B	F,C
A	l1+12(FP),J
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn4934(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a2;A	C,56a;B	F,C;A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;B	32(C),F;A	56a,H;K	H,H;R	a3;A	64a,M;B	F,H;B	C,F;a1:D-24672(M),O;A	O,O;A$0,(H)(O*1);B	F,C
A	l0+8(FP),J
A	68a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn4932(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a2:
c
a3:
A	l1+12(FP),G
V$8,G;A$1,(F)(G*1);B	C,F;U	a5;a4:
A	l1+12(FP),C
V$8,C;A$2,(H)(C*1);a5:A	60a,C;A	C,80(F)
c

TEXT ·Fn495(SB),$64-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
D	28(J),F;l	32(C),F;I(F),$0;Y	a0;B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a7
c
a0:
A	G,l1+12(FP)
B C,(d);N ·gcasmFwdFn13254(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F
A	l1+12(FP),J
D	8(J),M;A$775,(F)(M*1);A	J,M;A	C,(F)(M*1);B	G,C;A$8943196,G;A$17,O;A$8779494,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a7
A	l1+12(FP),J
A$8437856,G;A$21,O;A$9302017,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a7
A	l1+12(FP),J
A$8651656,G;A$16,O;A$8533930,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a7
A	l1+12(FP),J
A$8437835,G;A$20,O;A$9229000,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a7
A	l1+12(FP),J
A$8651783,G;A$19,O;A$8890939,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a7
A	l1+12(FP),J
A$9153883,G;A$25,O;A$8785137,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),F;l	·_consts+24(SB),F;A(F),J;A$8943049,G;A$14,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C
B	m+0(FP),F
B	32(F),H;K	C,C;R	a1;W	M,M;U	a2;a1:A	C,M;A(M)(H*1),M;V$20,M;A	M,M;A(M)(H*1),M;B	·_consts+32(SB),S;A(S)(H*1),S;K	M,M;R	a2;A	S,M;a2:D	4(M),S;T(S)(H*1),S;AI$6,S;AD	a3;A	M,S;t(H)(S*1);a3:B	F,C
A	l1+12(FP),J
A$8943038,G;A$10,O;A	M,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11554(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),F;l	·_consts+24(SB),F;A(F),J;A$8827115,G;A$14,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C
B	m+0(FP),F
B	32(F),H;K	C,C;R	a4;W	M,M;U	a5;a4:A	C,M;A(M)(H*1),M;V$20,M;A	M,M;A(M)(H*1),M;B	·_consts+32(SB),S;A(S)(H*1),S;K	M,M;R	a5;A	S,M;a5:D	4(M),S;T(S)(H*1),S;AI$6,S;AD	a6;A	M,S;t(H)(S*1);a6:B	F,C
A	l1+12(FP),J
A$8827104,G;A$10,O;A	M,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11554(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:
c
a8:
c

TEXT ·Fn4955(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),F;A	H,M;r	F,M;I	M,$65536;AC	a0;N Hp9(SB);U	aa;a0:
B	C,m+0(FP)
A	G,l1+12(FP)
A	H,60a;B	32(C),F;D-48(H),M;A	M,68a;A	M,80(C);D	28(J),M;A(M)(F*1),M;D	24(J),S;T(F)(S*1),S;B	·_consts+408(SB),L;A(L)(F*1),L;D-12(H),P;A	L,(F)(P*1);D-16(H),L;D-4(H),P;A	P,(F)(L*1);V$-16,H;D	16(J),F;I	S,$8;A$0,G;AS	F,G;A	M,J;A$9242667,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11539(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;I	C,$-1;R	a1;B	F,G;U	a7;a1:B	32(F),H;A	60a,O;D-4(O),M;A(H)(M*1),M;A(M)(H*1),M;D-8(M),S;A	S,S;A(S)(H*1),S;K	S,S;Y	a4;D	8(S),L;A(H)(L*1),L;I	L,$1;y	a3;A	S,M;A(M)(H*1),J;D	80(J),M;l	M,H;E(H),H;B	64(F),M;k	M,H;y	a9;B	56(F),M;z$4,H;B(M)(H*1),C;B	8(M)(H*1),H;B	Ty3(SB),M;k	C,M;R	a8;B(H),G;B	F,C;B	H,F;j$-32;N	G;j$32
B	m+0(FP),G
I	40(G),$0;R	a5;K	C,C;R	a2;B	32(G),C
A	l1+12(FP),F
V$8,F;A$2,(C)(F*1);U	a7;a2:A	C,64a;B	G,C
A	l1+12(FP),J
B C,(d);A J,8a;N ·gcasmFwdFn11549(SB)
B	m+0(FP),C
I	40(C),$0;R	a5
A	l1+12(FP),J
A	64a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn4956(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,G;U	a7;a3:V$16,M;A(H)(M*1),M;V$4,M;A(H)(M*1),M;D-32(O),S;A	M,(H)(S*1);V$-32,O;B	F,C;W	J,J;A$9022407,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,G;U	a7;a4:V$16,M;A(H)(M*1),M;V$4,M;A(H)(M*1),M;A	68a,O;A	O,S;A	M,(H)(S*1);B	F,C;W	J,J;A$9048228,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
c
a6:B	F,G;a7:A	60a,C;A	C,80(G)
c
a8:B	M,J;B	Ty1(SB),G;N	Tsig(SB);a9:N	Tbnd(SB);aa:U	aa

TEXT ·Fn4964(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),F;A	H,M;r	F,M;I	M,$65536;AC	a0;N Hp9(SB);U	a7;a0:
B	C,m+0(FP)
A	H,60a;B	32(C),F;D-48(H),M;A	M,64a;A	M,80(C);D	28(J),M;A(M)(F*1),M;D	24(J),S;T(F)(S*1),S;B	·_consts+408(SB),L;A(L)(F*1),L;D-12(H),P;A	L,(F)(P*1);D-16(H),L;D-4(H),P;A	P,(F)(L*1);V$-16,H;D	16(J),F;I	S,$8;A$0,G;AS	F,G;A	M,J;A$9242667,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11539(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;I	C,$-1;Y	a4;B	32(F),H;A	60a,O;D-4(O),M;A(M)(H*1),S;A(S)(H*1),S;D-8(S),L;A	L,L;A(L)(H*1),L;K	L,L;Y	a2;D	8(L),P;A(H)(P*1),P;I	P,$1;y	a1;A	L,S;A(S)(H*1),J;D	108(J),S;l	S,H;E(H),H;B	64(F),S;k	S,H;y	a6;B	56(F),S;z$4,H;B(S)(H*1),C;B	8(S)(H*1),H;B	Ty6(SB),S;k	C,S;R	a5;A	M,68a;B(H),O;B	F,C;W	G,G;B	H,F;j$-32;N	O;j$32
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),G;A	68a,F;A(F)(G*1),F;A(F)(G*1),F;V$-8,F;A	F,F;B	F,72a;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),C;B	72a,F;A$0,(C)(F*1);B	G,F;U	a4;a1:D	16(S),M;A(H)(M*1),M;V$4,M;A(H)(M*1),M;D-32(O),S;A	M,(H)(S*1);V$-32,O;B	F,C;W	J,J;A$9022407,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;U	a4;a2:D	16(S),M;A(H)(M*1),M;V$4,M;A(H)(M*1),M;A	64a,O;A	O,S;A	M,(H)(S*1);B	F,C;W	J,J;A$9048228,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
c
a4:A	60a,C;A	C,80(F)
c
a5:B	S,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn4994(SB),$72-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),F;A	H,M;r	F,M;I	M,$65536;AC	a0;N Hp9(SB);U	a7;a0:
B	C,m+0(FP)
A	G,l1+12(FP)
A	H,56a;B	32(C),F;D-48(H),M;A	M,60a;A	M,80(C);D	28(J),M;A(M)(F*1),M;D	24(J),S;T(F)(S*1),S;B	·_consts+416(SB),L;A(L)(F*1),L;D-12(H),P;A	L,(F)(P*1);D-16(H),L;D-4(H),P;A	P,(F)(L*1);V$-16,H;D	16(J),F;I	S,$8;A$0,G;AS	F,G;A	M,J;A$9242667,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11539(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;I	C,$-1;Y	a4;B	32(F),H;A	56a,O;D-4(O),M;A(M)(H*1),M;A(M)(H*1),M;D-8(M),S;A	S,S;A(S)(H*1),S;K	S,S;Y	a2;D	8(S),L;A(H)(L*1),L;I	L,$1;y	a1;A	S,M;A(M)(H*1),M;A(M)(H*1),J;D	4(J),M;A(M)(H*1),M;V$100,M;l	M,H;E(H),H;B	64(F),M;k	M,H;y	a6;B	56(F),M;z$4,H;B(M)(H*1),C;B	8(M)(H*1),H;B	Ty3(SB),M;k	C,M;R	a5;B(H),G;B	F,C;B	H,F;j$-32;N	G;j$32
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F
A	l1+12(FP),J
D	8(J),H;A$4,(F)(H*1);A	J,J;A	C,C;B	C,(F)(J*1);B	G,F;U	a4;a1:V$16,M;A(H)(M*1),M;V$4,M;A(H)(M*1),M;D-32(O),S;A	M,(H)(S*1);V$-32,O;B	F,C;W	J,J;A$9022407,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;U	a4;a2:V$16,M;A(H)(M*1),M;V$4,M;A(H)(M*1),M;A	60a,O;A	O,S;A	M,(H)(S*1);B	F,C;W	J,J;A$9048228,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
c
a4:A	56a,C;A	C,80(F)
c
a5:B	M,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn4997(SB),$72-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),F;A	H,M;r	F,M;I	M,$65536;AC	a0;N Hp9(SB);U	a7;a0:
B	C,m+0(FP)
A	G,l1+12(FP)
A	H,56a;B	32(C),F;D-48(H),M;A	M,60a;A	M,80(C);D	28(J),M;A(M)(F*1),M;D	24(J),S;T(F)(S*1),S;B	·_consts+416(SB),L;A(L)(F*1),L;D-12(H),P;A	L,(F)(P*1);D-16(H),L;D-4(H),P;A	P,(F)(L*1);V$-16,H;D	16(J),F;I	S,$8;A$0,G;AS	F,G;A	M,J;A$9242667,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11539(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;I	C,$-1;Y	a4;B	32(F),H;A	56a,O;D-4(O),M;A(M)(H*1),M;A(M)(H*1),M;D-8(M),S;A	S,S;A(S)(H*1),S;K	S,S;Y	a2;D	8(S),L;A(H)(L*1),L;I	L,$1;y	a1;A	S,M;A(M)(H*1),M;A(M)(H*1),J;D	4(J),M;A(M)(H*1),M;V$96,M;l	M,H;E(H),H;B	64(F),M;k	M,H;y	a6;B	56(F),M;z$4,H;B(M)(H*1),C;B	8(M)(H*1),H;B	Ty3(SB),M;k	C,M;R	a5;B(H),G;B	F,C;B	H,F;j$-32;N	G;j$32
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F
A	l1+12(FP),J
D	8(J),H;A$4,(F)(H*1);A	J,J;A	C,C;B	C,(F)(J*1);B	G,F;U	a4;a1:V$16,M;A(H)(M*1),M;V$4,M;A(H)(M*1),M;D-32(O),S;A	M,(H)(S*1);V$-32,O;B	F,C;W	J,J;A$9022407,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;U	a4;a2:V$16,M;A(H)(M*1),M;V$4,M;A(H)(M*1),M;A	60a,O;A	O,S;A	M,(H)(S*1);B	F,C;W	J,J;A$9048228,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
c
a4:A	56a,C;A	C,80(F)
c
a5:B	M,J;B	Ty1(SB),G;N	Tsig(SB);a6:N	Tbnd(SB);a7:U	a7

TEXT ·Fn5111(SB),$144-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,O;r	H,F;I	F,$65536;AC	a0;N Hp9(SB);U	aj;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,116a;B	32(C),G;D-16(O),F;A	F,104a;A	F,80(C);D-4(J),F;A	F,F;B	F,128a;A(F)(G*1),F;A	F,92a;V$24,F;A(F)(G*1),J;t	J;B C,(d);A J,8a;N ·gcasmFwdFn13257(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),S;A	92a,L;D	20(L),P;A(P)(S*1),P;K	P,P;Y	a2;A	C,80a;V$16,L;A(L)(S*1),L;V$24,L;AA$5,P;B	128a,X;U	a4;a1:W	C,C
A C,r0+16(FP)
c
a2:
A	l1+12(FP),F
A	F,F;A$1,(S)(F*1);A	116a,F;A	F,80(G)
A C,r0+16(FP)
c
a3:V$-32,P;V$32,L;a4:D-16(L),Z;A	Z,Z;T(S)(Z*1),Z;K	Z,Z;Y	a9;A	L,100a;A	P,76a;A	L,Z;A(S)(X*1),f;A(Z)(S*1),J;A	J,108a;K	f,f;Y	a7;D	8(J),Z;B(Z)(S*1),F;Af	F,F;R	a5;A	f,88a;A	Z,112a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn13772(SB);B 16a,C
B	m+0(FP),C
B	32(C),S;A	112a,G;B(G)(S*1),F;A	80a,C
B	m+0(FP),G
A	108a,J;A	100a,L;A	76a,P;B	128a,X;A	88a,f;a5:D	16(f),Z;A(S)(Z*1),Z;V$12,f;A(S)(f*1),f;AE	F,f;D(Z)(f*4),f;A	f,f;A(f)(S*1),f;I	f,$-1;Y	a6;D(Z)(f*1),H;D	24(H),H;A	H,H;A(H)(S*1),H;V	Z,f;I	H,J;Y	ae;A	Z,84a;B	F,120a;U	af;a6:W	F,F;U	aa;a7:B	G,C;A	J,G;A$3,O;W	H,H;A	104a,M
A	l0+8(FP),J
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn13554(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a1;I	C,$28089048;R	a8;B	32(F),S;A	80a,C;B	F,G;A	100a,L;A	76a,P;B	128a,X;U	a9;a8:A	80a,J;A	108a,G;A	C,O;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13284(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),S;A	80a,C
B	m+0(FP),G
A	100a,L;A	76a,P;B	128a,X;a9:I	P,$32;R	a3;U	a2;aa:K	F,F;Y	a7;A	F,H;A(S)(H*1),H;l	S,H;E(H),H;B	64(G),M;k	M,H;y	ad;B	56(G),M;z$4,H;B(M)(H*1),S;B	8(M)(H*1),F;B	Ty8(SB),H;k	S,H;R	ac;B(F),H
A	l0+8(FP),J
V$-8,J;B	G,C;A	104a,G;A$1,O;j$-40;N	H;j$40
B	m+0(FP),H
I	40(H),$0;R	a1;K	C,C;Y	ab;B	32(H),S;A	80a,C;B	H,G;A	100a,L;A	76a,P;B	128a,X;U	a9;ab:B	H,F;A	104a,C;U	a8;ac:B	S,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);ae:A	f,F;U	aa;af:D	16(f),O;B(S)(O*1),O;k	O,F;R	ag;K	H,H;Y	ag;D	16(H),O;A(S)(O*1),O;D	16(J),M;A(S)(M*1),M;I	M,O;R	ag;A	f,96a;D	20(H),F;D	20(J),H;B	G,C;A	F,J;A	H,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37983(SB);E 24a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	ai;A	80a,C;B	F,G;B	120a,F;A	108a,J;A	100a,L;A	76a,P;B	128a,X;A	84a,Z;A	96a,f;B	H,S;ag:V$12,f;A(S)(f*1),f;I	f,$-1;Y	ah;D(f)(Z*1),H;D	24(H),H;A	H,H;A(S)(H*1),H;V	Z,f;I	H,J;R	af;U	ae;ah:W	F,F;U	aa;ai:A	80a,C;B	F,G;A	108a,J;A	100a,L;A	76a,P;B	128a,X;B	H,S;A	96a,f;U	ae;aj:U	aj

TEXT ·Fn5183(SB),$96-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;A	J,M;A(M)(F*1),S;D	320(G),L;A(L)(F*1),P;I	P,S;AJ	a7;D	316(G),P;A(P)(F*1),X;r	X,S;A	S,(F)(M*1);D(S)(H*1),M;D	24(M),M;A	M,M;A(M)(F*1),X;A(L)(F*1),Z;D(S)(H*1),J;I	Z,X;AJ	a7
B	C,m+0(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	H,l3+20(FP)
A	L,76a;A	P,72a;A	S,68a;A(P)(F*1),S;r	S,X;A	X,(F)(M*1);B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn5182(SB)
B	m+0(FP),C
I	40(C),$0;R	a6;B	32(C),F
A	l3+20(FP),H
A	68a,S;D(S)(H*1),L;D	16(L),L;A	L,L;A(L)(F*1),J;K	J,J;Y	a3;B	·_consts+424(SB),P;A(P)(F*1),P;D	152(P),X;A(X)(F*1),X;I	X,J;AF	a0;V$156,P;A(P)(F*1),P;I	P,J;AF	a1;a0:A	72a,P;A(P)(F*1),X;r	X,J;U	a2;a1:B	L,80a
A	l2+16(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn5171(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),S
A	l3+20(FP),H
B	80a,L;A	72a,P;B	S,F;A	C,J
B	m+0(FP),C
A	68a,S;a2:A	J,(F)(L*1);U	a4;a3:A	72a,P;a4:D(S)(H*1),L;D	20(L),L;A	L,L;A(F)(L*1),X;K	X,X;Y	a5;A	76a,Z;A(F)(Z*1),Z;I	Z,X;AJ	a5;A(F)(P*1),S;A	X,P;r	S,X;A	X,(F)(L*1);D(X)(H*1),F;I	S,P;A$0,J;u	F,J
A	l1+12(FP),G
A	l2+16(FP),O
A$3887,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn5173(SB)
B	m+0(FP),C
I	40(C),$0;R	a6
A	l3+20(FP),H
A	68a,S;a5:D(S)(H*1),J;D	28(J),J
A	l1+12(FP),G
A	l2+16(FP),O
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn5186(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
c
a7:
c

TEXT ·Fn5311(SB),$104-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,68a;D-16(H),M;A	M,80(C);D	28(J),M;A(F)(M*1),M;I	M,$1;R	a6
A	G,l1+12(FP)
D	56(J),M;T(F)(M*1),M;V$48,J;I	M,$4;R	a0;A	J,O;B(O)(F*1),O;D-8(H),M;B	O,(F)(M*1);U	a1;a0:A	J,76a;D-8(H),G;A$1,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11526(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a9;K	C,C;Y	a5;B	32(F),H;A	68a,M;D-8(M),S;B(S)(H*1),O;B	F,C
A	l1+12(FP),G
B	H,F;A	M,H;a1:B	·_consts+432(SB),M;A(F)(M*1),S;K	S,S;R	a2;A$28255024,(F)(M*1);A$28255024,S;a2:I	O,$76;y	a3;W	O,O;a3:B	·_consts+440(SB),H;D(H)(O*2),H;A	H,H;g(F)(H*1),J;D	20(S),H;A(F)(H*1),G;V$26781896,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37851(SB);E 16a,C;A	C,72a;A	C,J
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,84a;D	28(C),J;q$-8,J
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;B	32(F),H;D	16(C),M;A	84a,O;A	O,(H)(M*1);D	8(C),M;B$0,(H)(M*1);A	C,M;B$94489280513,S;B	S,(H)(M*1);K	O,O;Y	a4;A	C,80a;B	H,88a;D	20(C),J;B	F,C;A	72a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	80a,C
B	m+0(FP),F
B	88a,H;A	84a,O;a4:
A	l1+12(FP),G
D	8(G),J;A$262,(H)(J*1);A	G,G;A	C,(H)(G*1);D(C)(O*1),C;D	20(C),C;A	C,C;s$0,(H)(C*1);U	a8;a5:B	F,C;A$9,G;A$1,F;A	76a,J;U	a7;a6:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;A$1,G;W	F,F;W	J,J;a7:W	O,O;A	O,H;A	J,M;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a9;a8:A	68a,C;A	C,80(F)
c
a9:
c

TEXT ·Fn5336(SB),$96-12
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),G;A	80(C),F;A	F,56a;D-48(F),H;A	H,80a;A	H,80(C);V$-4,F;A	F,84a;A$0,(G)(F*1);A$9844351,J;B C,(d);A J,8a;N ·Fn11471(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a1;A	C,68a;B	G,C;B C,(d);N ·gcasmFwdFn9005(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),F;A	56a,G;D-12(G),H;A$9066992,(F)(H*1);D-16(G),H;A$8466922,(F)(H*1);V$-16,G;A$2,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn9007(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),F;B	·_consts+448(SB),M;A(M)(F*1),M;K	M,M;Y	a0;B	·_consts+456(SB),S;A(S)(F*1),S;AA$5,M;A	68a,L;W	G,G;U	a4;a0:W	G,G;A	68a,J;U	a2;a1:
c
a2:A	J,60a;A	80a,H;A	H,O;A$8551626,(F)(O*1);A	56a,O;V$-44,O;D	2(G),M;K	G,G;A$9844351,S;u	M,S;A	S,(F)(O*1);A$2,J;A	H,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn9007(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),G;A	84a,F;A(F)(G*1),G;K	G,G;A	60a,J;u	G,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B C,(d);N ·gcasmFwdFn9008(SB)
B	m+0(FP),G
I	40(G),$0;R	a1;A	56a,C;A	C,80(G)
c
a3:V$-32,M;V$32,S;a4:D	8(S),P;A	P,P;T(F)(P*1),P;K	P,P;Y	a5;A	S,76a;A	M,64a;A	L,72a;A	S,M;A(F)(M*1),M;A(F)(M*1),M;A	56a,J;D-28(J),S;A	M,(F)(S*1);D-32(J),M;A	L,(F)(M*1);D-4(J),F;D-32(J),H;A	F,J;W	G,G;A$8633810,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn13850(SB);E 24a,C
B	m+0(FP),C
I	40(C),$0;R	a1;A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),F;A	84a,M;A(M)(F*1),G;A	64a,M;A	76a,S;A	G,L;a5:I	M,$32;R	a3;A	L,J;U	a2

TEXT ·Fn5369(SB),$72-12
Q
B m+0(FP),C
E l0+8(FP),J
A	80(C),H;A	96(C),O;A	H,M;r	O,H;I	H,$65536;AC	a0;N Hp9(SB);U	ag;a0:B	32(C),H;D-32(M),O;A	O,80(C);D-8(J),O;A	O,O;A(O)(H*1),O;K	O,O;Y	a8
B	C,m+0(FP)
A	J,l0+8(FP)
A	O,44a;D	4(O),M;A(M)(H*1),S;K	S,S;Y	a5;A	O,S;A(H)(S*1),L;K	L,L;Y	a5;D	24(L),P;A(H)(P*1),P;K	P,P;Y	a5;D	16(O),X;T(H)(X*1),Z;AI$0,Z;AJ	a1;D	48(O),f;A(H)(f*1),f;I	f,$2;AF	a5;a1:A	M,52a;A	X,48a;V$56,L;A(L)(H*1),L;K	L,L;Y	a3;B	64(C),H;E	L,L;k	H,L;y	af;B	56(C),H;z$4,L;B(L)(H*1),P;B	8(L)(H*1),F;B	Ty3(SB),H;k	P,H;R	ae;B	S,56a;B(F),G;A	O,J;j$-16;N	G;j$16
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),H;K	C,C;R	a2;B	G,C
A	l0+8(FP),J
A	44a,O;A	52a,M;U	a5;a2:B	56a,O;A(H)(O*1),O;V$24,O;A(H)(O*1),P;B	G,C
A	l0+8(FP),J
A	44a,O;A	52a,M;A	48a,X;U	a4;a3:AI$4,Z;AJ	a5;a4:B	64(C),H;E	P,S;k	H,S;y	ad;B	56(C),H;z$4,S;B(S)(H*1),L;B	8(S)(H*1),F;B	Ty3(SB),H;k	L,H;R	ac;B(F),G;A	O,J;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a7;B	32(C),H;A	48a,O;T(H)(O*1),M;q$239,M;s	R8B,(H)(O*1)
A	l0+8(FP),J
A	44a,O;A	52a,M;a5:D	16(O),S;T(H)(S*1),S;AI$0,S;AJ	a6;D	48(O),S;A(H)(S*1),S;I	S,$2;AF	a6;A(H)(M*1),M;K	M,M;Y	a6;A	O,M;A(H)(M*1),M;K	M,M;Y	a6;V$52,M;A(M)(H*1),H;K	H,H;Y	a6;B	64(C),M;E	H,H;k	M,H;y	ab;B	56(C),M;z$4,H;B(H)(M*1),S;B	8(H)(M*1),F;B	Ty0(SB),H;k	S,H;R	aa;B(F),G;A	O,J;j$-16;N	G;j$16
B	m+0(FP),C
I	40(C),$0;R	a7
A	l0+8(FP),J
a6:B C,(d);A J,8a;N ·gcasmFwdFn13600(SB)
B	m+0(FP),C
I	40(C),$0;R	a7;A	44a,J;W	G,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn5371(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a7:
c
a8:B	C,F;a9:V$32,80(F)
c
aa:B	S,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ad:N	Tbnd(SB);ae:B	P,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);af:N	Tbnd(SB);ag:U	ag

TEXT ·Fn579(SB),$104-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),G;A	80(C),F;A	F,60a;D-16(F),H;A	H,80(C);V$-4,F;A	F,84a;A	O,(G)(F*1);B C,(d);A J,8a;N ·gcasmFwdFn18625(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	aa;K	C,C;R	a0;W	C,C;U	ac;a0:A	C,72a;A	C,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn18398(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	aa;K	C,C;AT	a3;B	G,C;A	72a,J
A	l1+12(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn18399(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	aa;K	C,C;AG	a1;B	F,G;U	a3;a1:
A	l2+16(FP),H
K	H,H;Y	a2;A	H,O;U	a5;a2:A	60a,O;V$-4,O;B	F,C;A	72a,J;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18400(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	aa;K	C,C;AG	a4;B	F,G;a3:B	G,C;B C,(d);N ·gcasmFwdFn492(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;W	G,G;U	a9;a4:B	32(F),G;A	84a,H;A(H)(G*1),O;a5:A	O,64a;D	28(O),J;q$-8,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	aa;A	C,76a;B	32(G),F;D	16(C),H;A	H,80a;A	64a,M;A	M,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B	H,88a;B$94489280513,M;B	M,(F)(H*1);D	20(C),F;A	60a,O;V$-4,O;B	G,C;A	72a,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn18400(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	aa;K	C,C;AT	a6;B	32(F),G;A	84a,H;A(H)(G*1),H;A	80a,O;A	H,(G)(O*1);A	76a,C;D(H)(C*1),H;D	20(H),H;A	H,H;s$0,(G)(H*1);B	F,C;A	76a,G;U	a9;a6:B	F,C;B C,(d);N ·gcasmFwdFn492(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),G;A	76a,J;D	4(J),F;T(G)(F*1),F;AI$6,F;AJ	a7;W	G,G;U	a9;a7:B	88a,F;A(F)(G*1),H;D-1(H),O;A	O,(G)(F*1);I	H,$1;Y	a8;W	G,G;U	a9;a8:B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;W	G,G;a9:A	G,68a;A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn18622(SB)
B	m+0(FP),G
I	40(G),$0;Y	ab;aa:W	C,C
A C,r0+24(FP)
c
ab:A	68a,C;ac:A	60a,F;A	F,80(G)
A C,r0+24(FP)
c

TEXT ·Fn5941(SB),$72-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	J,F;l	32(C),F;A(F),H;K	H,H;Y	a0;A	G,J;A$8939413,G;A$4,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;U	a1;a0:A	G,J;A$8939413,G;A$4,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11551(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;a1:
A	l0+8(FP),M
D	4(M),S;A(S)(F*1),H;K	H,H;Y	a2
A	l1+12(FP),J
A$8996763,G;A$6,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;U	a3;a2:
A	l1+12(FP),J
A$8996763,G;A$6,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11551(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;a3:
A	l0+8(FP),M
V$8,M;A(M)(F*1),H
A	l1+12(FP),J
A$9016816,G;A$3,O;B C,(d);A J,8a;A G,12a;A O,16a;B H,24a;N ·gcasmFwdFn11550(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F
A	l0+8(FP),M
V$12,M;A(M)(F*1),H
A	l1+12(FP),J
A$9019853,G;A$3,O;B C,(d);A J,8a;A G,12a;A O,16a;B H,24a;N ·gcasmFwdFn11550(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F
A	l0+8(FP),M
D	16(M),S;A(S)(F*1),H;K	H,H;Y	a4
A	l1+12(FP),J
A$8560670,G;A$5,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;U	a5;a4:
A	l1+12(FP),J
A$8560670,G;A$5,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11551(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;a5:
A	l0+8(FP),M
D	20(M),S;A(S)(F*1),H;K	H,H;Y	a6
A	l1+12(FP),J
A$8651901,G;A$3,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;U	a7;a6:
A	l1+12(FP),J
A$8651901,G;A$3,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11551(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;a7:
A	l0+8(FP),M
V$24,M;A(M)(F*1),H;K	H,H;Y	a8
A	l1+12(FP),J
A$8794721,G;A$5,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),F
I	40(F),$0;R	a9
c
a8:
A	l1+12(FP),J
A$8794721,G;A$5,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11551(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:
c
aa:
c

TEXT ·Fn6284(SB),$72-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,56a;D-16(H),M;A	M,80(C);D	28(J),S;A(S)(F*1),S;D	24(J),L;T(L)(F*1),L;B	·_consts+464(SB),P;A(P)(F*1),P;D-12(H),X;A	P,(F)(X*1);A	M,P;D-4(H),X;A	X,(F)(P*1);D	16(J),F;I	L,$8;A$0,G;AS	F,G;A	S,J;A$9242667,O;A	M,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11539(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),H;I	C,$-1;R	a0;A	56a,M;A$2,C;U	a7;a0:A	56a,M;D-4(M),S;A(S)(H*1),S;D	8(S),L;T(L)(H*1),L;I	L,$8;R	a4;A	S,S;A(S)(H*1),S;V$-8,S;A	S,S;A(S)(H*1),S;K	S,S;Y	a4;D	176(S),G;A(G)(H*1),J;K	J,J;R	a1;A$3,C;U	a7;a1:D	4(J),O;A(O)(H*1),O;AI$6,O;AD	a3;A	J,S;A(S)(H*1),L;D-1(L),P;A	P,(H)(S*1);I	L,$1;R	a3;A	G,60a;AI$7,O;AJ	a2;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),H;B	G,F;A	56a,M;A	60a,G;U	a3;a2:B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),H;B	G,F;A	56a,M;A	60a,G;a3:A$0,(H)(G*1);A$3,C;U	a7;a4:B	·_consts+472(SB),M;A(M)(H*1),J;B	F,C;A$8421528,G;W	O,O;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn11970(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
c
a6:B	32(F),H;A	56a,M;A$2,C;a7:
A	l1+12(FP),G
V$8,G;A	C,(H)(G*1);A	M,80(F)
c

TEXT ·Fn6428(SB),$64-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;A	H,M;A(M)(F*1),M;K	M,M;Y	a0;A	G,J;A$9310656,G;A$9,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
a0:D	4(H),M;A(M)(F*1),M;K	M,M;Y	a1;A	G,J;A$9183190,G;A$8,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
a1:D	8(H),M;A(M)(F*1),M;K	M,M;Y	a2;A	G,J;A$9275058,G;A$8,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
a2:D	28(H),M;A(M)(F*1),M;I	M,$1;Y	a3;I	M,$2;R	a4;A	G,J;A$9320840,G;A$4,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
U	a4;a3:A	G,J;A$9320918,G;A$3,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
a4:D	16(H),M;B(F)(M*1),S;Af	S,S;Y	a6;A	M,52a;A	G,J;A$9187542,G;A$5,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F;A	52a,H;B(F)(H*1),G
A	l1+12(FP),J
B C,(d);A J,8a;B G,16a;N ·gcasmFwdFn6521(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F
A	l3+20(FP),H
D	24(H),M;T(F)(M*1),M;I	M,$1;Y	a5
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
U	a6;a5:
A	l1+12(FP),J
A$9168895,G;A$3,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
a6:D	32(H),M;A(M)(F*1),M;K	M,M;Y	a9;V$36,H;A(H)(F*1),F;K	F,F;Y	a9;A	H,52a;I	M,$1;R	a7;A	G,J;A$9295379,G;A$5,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F;U	a8;a7:A	G,J;A$9183199,G;A$9,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6484(SB)
B	m+0(FP),C
I	40(C),$0;R	aa;B	32(C),F;a8:A	52a,M;A(F)(M*1),G
A	l1+12(FP),J
A	l0+8(FP),O
A	l2+16(FP),H
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn6526(SB)
B	m+0(FP),F
I	40(F),$0;R	aa;a9:
c
aa:
c

TEXT ·Fn6494(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
A	80(C),F;A	F,60a;V$-272,F;A	F,56a;A	F,80(C);A$1,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn6486(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;B	32(F),G;I	C,$-1;R	a0
A	l1+12(FP),J
A	J,J;A$-1,(G)(J*1);A$-1,C;U	a9;a0:
A	l0+8(FP),H
A	H,H;B	H,64a;A(H)(G*1),J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn11218(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;T	AL,F;B	32(G),M;I	F,$255;Y	a1
A	l0+8(FP),S
D	196(S),L;t(M)(L*1);U	a2;a1:
A	l0+8(FP),S
a2:
A	l1+12(FP),L
A	L,L;D-36(F),P;v	AL,X;A	X,(M)(L*1);I	P,$22;y	a3;I	F,$255;B	G,C;U	a4;a3:E	P,L;B	G,C;B	L,G;A$1,P;AA	G,P;K$4194369,P;R	a6;I	F,$255;a4:Y	a5
A	l2+16(FP),G
A	G,G;B$0,(M)(G*1);B	C,F;A	60a,O;U	aj;a5:B	·_consts+472(SB),F;A(F)(M*1),J;A$8512405,G;W	O,O;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn11970(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;U	a7;a6:B	64a,F;A(F)(M*1),J;A	60a,H;V$-4,H;A	56a,G;A$255,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11221(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;Y	a7;B	32(F),G
A	l0+8(FP),J
V$196,J;A(J)(G*1),H;A	60a,O;D-4(O),M;V(G)(M*1),H;A	H,(G)(J*1);A	56a,J;U	ab;a7:A$-1,C;U	a9;a8:W	C,C
A C,r0+24(FP)
c
a9:A	60a,G;A	G,80(F)
A C,r0+24(FP)
c
aa:A	H,J;ab:D	1(J),H;A	J,M;l	G,M;v(M),M;T	R8B,S;I	S,$32;R	ac;A	H,J;U	ab;ac:D-14(M),L;I	L,$-6;AF	aa;I	S,$43;R	ad;A$1,C;U	ae;ad:I	S,$45;R	af;W	C,C;ae:A	H,S;l	G,S;v(S),M;U	ag;af:A	J,H;A$1,C;ag:D-48(M),J;I	J,$9;AF	ah;t	H;W	M,M;U	al;ah:W	J,J;ai:
A	l2+16(FP),H
A	H,H;B	J,M;Ah	J;K	C,C;CMOVQNE	J,M;B	M,(G)(H*1);aj:W	C,C;U	a9;ak:t	H;A	S,J;al:l	M,M;AN(M)(M*4),M;A	H,S;l	G,S;v(S),S;V$-48,S;A	J,J;SUBQ	J,M;I	S,$10;AD	ak;B	M,J;U	ai

TEXT ·Fn6538(SB),$152-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,92a;D-32(H),O;A	O,80(C);D	8(G),O;A	O,132a;A$2,(F)(O*1);D-4(H),M;A$0,(F)(M*1);D-4(H),M;A	M,108a;K	J,J;R	a0;A	M,S;A(S)(F*1),F;K	F,F;Y	a3;A	F,J;a0:A	J,104a;A$9718121,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38005(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	104a,O;D(O)(C*1),J;A	J,O;T(O)(H*1),O;K	O,O;R	a1;A	108a,G;A	G,O;A$0,(H)(O*1);B	F,C
A	l1+12(FP),G
A	92a,H;A	132a,O;A	108a,M;W	F,F;U	a4;a1:A	J,120a;B	F,C;A$9718121,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37992(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	120a,O;D(C)(O*1),M;A	M,M;T(M)(H*1),S;K	S,S;Y	a2;s$0,(H)(M*1);A	108a,G;A	G,M;D(C)(O*1),S;D	1(S),S;A	S,(H)(M*1);B	F,C
A	l1+12(FP),G
A	92a,H;A	132a,O;A	108a,M;A	120a,F;U	a4;a2:A	108a,G;A	G,M;A$0,(H)(M*1);B	F,C
A	l1+12(FP),G
A	92a,H;A	132a,O;A	108a,M;A	120a,F;U	a4;a3:W	F,F;a4:K	F,F;Y	ah;A	F,116a;B C,(d);N ·gcasmFwdFn13254(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	ai;B	32(G),H;A	132a,O;A$775,(H)(O*1)
A	l1+12(FP),O
A	O,M;A	C,(H)(M*1);A	116a,C;U	a6;a5:B	C,G;A	O,C;a6:A	C,128a;A	C,J;B	G,C;A$61,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37989(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	C,O;T(O)(H*1),O;I	O,$61;Y	a7;W	C,C;a7:K	C,C;Y	ab;D	1(C),M;l	H,M;v(M),M;D	1(C),J;I	M,$57;AG	a8;A	C,124a;A	J,100a;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	92a,O;D-16(O),G;D-24(O),H;A	100a,J;A	G,O;W	M,M;A	M,S;A	M,L;A	C,G
B	m+0(FP),C
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;N ·gcasmFwdFn13637(SB);E 40a,C
B	m+0(FP),G
I	40(G),$0;R	ai;B	32(G),F;I	C,$4;Y	aa;I	C,$5;Y	a9;A	124a,C;B	G,F;A	100a,J;a8:A	128a,G;r	G,C;A	C,O;A	J,H;B	F,C
A	l1+12(FP),J
B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11555(SB)
B	m+0(FP),C
I	40(C),$0;R	ai;B	32(C),F;U	ac;a9:A	92a,H;V$-24,H;AW(F)(H*1),X0;A	124a,O;A	128a,F;r	F,O;B	G,C
A	l1+12(FP),J
A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;AW X0,24a;N ·gcasmFwdFn11553(SB)
B	m+0(FP),C
I	40(C),$0;R	ai;B	32(C),F;U	ac;aa:A	92a,M;V$-16,M;B(F)(M*1),H;A	124a,O;A	128a,F;r	F,O;B	G,C
A	l1+12(FP),J
A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;B H,24a;N ·gcasmFwdFn11550(SB)
B	m+0(FP),C
I	40(C),$0;R	ai;B	32(C),F;U	ac;ab:B	F,C
A	l1+12(FP),J
A	128a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11571(SB)
B	m+0(FP),C
I	40(C),$0;R	ai;B	32(C),F;ac:A	108a,H;A	H,O;A(F)(O*1),J;K	J,J;R	ad;W	O,O;U	ag;ad:B	O,136a;A	J,96a;A$9718121,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn38005(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	96a,O;D(O)(C*1),J;A	J,O;T(O)(H*1),O;K	O,O;R	ae;B	136a,O;A$0,(H)(O*1);B	F,C;A	108a,H;W	O,O;U	ag;ae:A	J,112a;B	F,C;A$9718121,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37992(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;A	112a,O;D(C)(O*1),M;A	M,M;T(M)(H*1),S;K	S,S;Y	af;s$0,(H)(M*1);D(C)(O*1),M;D	1(M),M;B	136a,S;A	M,(H)(S*1);B	F,C;A	108a,H;U	ag;af:B	136a,M;A$0,(H)(M*1);B	F,C;A	108a,H;ag:K	O,O;R	a5;A	92a,H;ah:A	H,80(C)
c
ai:
c

TEXT ·Fn6592(SB),$72-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
A	80(C),G;A	G,48a;D-32(G),F;A	F,80(C);V$-4,G;A	O,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn6499(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ab;B	32(F),H;K	C,C;AC	a1
A	l2+16(FP),O
V$148,O;g(O)(H*1),O;K	O,O;R	a0
A	l1+12(FP),G
V$8,G;A$2,(H)(G*1);A	48a,G;A$-1,C;U	aa;a0:B	F,C
A	l3+20(FP),J
W	G,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11567(SB)
B	m+0(FP),F
I	40(F),$0;R	ab;A	48a,G;A$-1,C;U	aa;a1:A	48a,G;D-4(G),O;A(O)(H*1),J;K	J,J;AG	a2;D-16(G),O;A$7,(H)(O*1);D-24(G),O;A$23707240,(H)(O*1);U	a7;a2:A	J,60a;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn13257(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ab;B	32(G),F;A	48a,H;D-16(H),O;A$775,(F)(O*1);D-24(H),O;A	C,(F)(O*1);A	60a,C;U	a4;a3:D-1(H),F;B	C,G;A	48a,H;A	F,C;a4:A	C,52a;D-8(H),F;B	G,C
A	l2+16(FP),J
A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn6501(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ab;K	C,C;R	a5;A	48a,J;V$-24,J;B	F,C;W	G,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11567(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;B	32(C),F;U	a6;a5:A	C,56a;A	C,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn37967(SB);AW 16a,X0
B	m+0(FP),C
I	40(C),$0;R	ab;A	48a,J;V$-24,J;B C,(d);A J,8a;AW X0,16a;N ·gcasmFwdFn11569(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;A	56a,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;B	32(C),F;a6:A	52a,H;I	H,$1;R	a3;A	48a,G;B	F,H;B	C,F;a7:
A	l2+16(FP),O
V$148,O;g(H)(O*1),O;K	O,O;R	a8;D-16(G),J;A(H)(J*1),J
A	l1+12(FP),O
D	8(O),M;A	J,(H)(M*1);D-24(G),J;B(H)(J*1),J;A	O,O;B	J,(H)(O*1);U	a9;a8:
A	l3+20(FP),O
A	O,O;A(H)(O*1),J;V$-24,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13302(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ab;A	48a,G;a9:W	C,C;aa:A	G,80(F)
A C,r0+32(FP)
c
ab:W	C,C
A C,r0+32(FP)
c

TEXT ·Fn6604(SB),$64-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
AQ	AL,(C);B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C;K	C,C;Y	a3
B	m+0(FP),G
B	32(G),F;D	8(C),H;T(H)(F*1),H;I	H,$6;R	a0;A	C,H;A(H)(F*1),H;D	4(H),O;T(O)(F*1),O;AI$6,O;AD	a1;A	H,O;t(F)(O*1);U	a1;a0:A	C,J;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn13655(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a4;K	C,C;Y	a3;B	32(G),F;A	C,H;a1:D	16(H),O;A(O)(F*1),O;I	O,$4;R	a5;I	H,$8879586;R	a2;W	S,S;U	an;a2:D	20(H),M;A$8879606,C;A$4,J;U	al;a3:
c
a4:
c
a5:I	O,$3;R	a7;I	H,$8578796;R	a6;W	S,S;U	aj;a6:D	20(H),M;A$8578816,C;A$3,J;U	ah;a7:I	O,$1;R	a9;I	H,$9426730;Y	a8;D	20(H),O;A$9426750,C;A$1,J;U	ae;a8:W	C,C;U	ac;a9:W	C,C;aa:
A	l3+20(FP),O
A	O,O;A	C,(F)(O*1);D	4(H),O;A(F)(O*1),O;AI$6,O;AD	a3;A	H,M;A(F)(M*1),S;D-1(S),L;A	L,(F)(M*1);I	S,$1;R	a3;AI$7,O;AD	ab;B	G,C;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;U	a3;ab:B	G,C;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
c
ac:K	C,C;AR	DIB;T	DIB,C;U	aa;ad:AK	J;t	O;t	C;ae:A	O,M;T(M)(F*1),M;B	·_consts+480(SB),S;V	S,M;T(M)(F*1),M;A	C,L;T(L)(F*1),L;V	L,S;T(S)(F*1),S;I	S,M;R	af;I	J,$1;R	ad;W	C,C;U	ac;af:r	S,M;A	M,C;U	ac;ag:AK	J;t	M;t	C;ah:A	M,S;T(S)(F*1),S;B	·_consts+480(SB),L;V	L,S;T(S)(F*1),S;A	C,P;T(P)(F*1),P;V	P,L;T(L)(F*1),L;I	L,S;R	ai;I	J,$1;R	ag;W	S,S;U	aj;ai:r	L,S;aj:K	S,S;R	a7;A$1,C;U	aa;ak:AK	J;t	M;t	C;al:A	M,S;T(S)(F*1),S;B	·_consts+480(SB),L;V	L,S;T(S)(F*1),S;A	C,P;T(P)(F*1),P;V	P,L;T(L)(F*1),L;I	L,S;R	am;I	J,$1;R	ak;W	S,S;U	an;am:r	L,S;an:K	S,S;R	a5;A$1,C;U	aa

TEXT ·Fn6990(SB),$112-24
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;A	80(C),J;A	J,76a;D-16(J),M;A	M,80(C);B	·_consts+488(SB),S;V	O,S;A(S)(F*1),S;A	O,L;A(L)(F*1),P;V$186,P;T(F)(P*1),P;D	186(S),X;s	R11B,(F)(X*1);D-8(J),P;B$0,(F)(P*1);A	M,X;B$0,(F)(X*1);B	·_consts+496(SB),Z;V	O,Z;A(F)(Z*1),Z;I	Z,$42;R	a1
A	G,l1+12(FP)
A	O,l2+16(FP)
A	M,80a;B	L,96a;A	P,84a;B	X,88a;B	·_consts+504(SB),L;V	O,L;B(L)(F*1),O;K	H,H;AY	DL;T	DL,H;A	M,J;A	S,G;B C,(d);A J,8a;A G,12a;B O,16a;A H,24a;N ·gcasmFwdFn6553(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),H;K	C,C;AZ	a0;B	F,C
A	l1+12(FP),G
A	76a,J
A	l2+16(FP),O
A	80a,M;B	96a,L;A	84a,P;B	88a,X;B	H,F;U	a2;a0:B	F,C
A	l1+12(FP),G
A	76a,J
A	l2+16(FP),O
A	80a,M;B	96a,L;A	84a,P;B	88a,X;B	H,F;a1:A$2,(F)(P*1);a2:A(F)(L*1),H;V$148,H;g(F)(H*1),H;I	H,$1;Y	a5;T(F)(P*1),H;A(F)(X*1),O;I	H,$10;Y	a3;D-12(J),H;B(H)(F*1),H;D	4(G),M;B	H,(F)(M*1);A	G,G;A	O,(F)(G*1);U	a8;a3:D	8(O),H;A(F)(H*1),H;D	12(O),S;A(S)(F*1),S;V$16,O;A(O)(F*1),O;D	8(G),L;A	O,(F)(L*1);D	4(G),L;A	S,(F)(L*1);A	G,G;A	H,(F)(G*1);K$65280,O;Y	a4;A	H,G;t(F)(G*1);a4:A	M,J;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;B	G,C;A	76a,J;U	a8;a5:B	·_consts+512(SB),H;V	O,H;A(H)(F*1),J;A	M,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13301(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
c
a7:B	F,C;A	76a,J;a8:A	J,80(C)
c

TEXT ·Fn7060(SB),$64-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),H;A(H)(F*1),H;K	H,H;R	a7;D	16(J),H;A(H)(F*1),H;D-16(H),M;A	M,M;A(M)(F*1),M;K	M,M;R	a1;B	·_consts+48(SB),H;A(H)(F*1),H;K	H,H;Y	a0;V$16,H;A(H)(F*1),H;B	·_consts+520(SB),M;A(M)(F*1),F;I	F,H;Y	a6;a0:W	J,J;A$8521472,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a8
c
a1:D-24(H),O;A	O,O;T(O)(F*1),O;K	O,O;Y	a6;V$-32,H;A	H,H;A(H)(F*1),H;I	H,$-48;Y	a6;V$60,H;A(H)(F*1),H;K	H,H;Y	a6;A	H,52a;D	16(H),O;A(O)(F*1),O;AI$28,O;AJ	a2;A$27996660,J;U	a3;a2:A$27996664,J;a3:
A	G,l1+12(FP)
A	J,H;A(H)(F*1),F;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11547(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;B	32(F),C
A	l1+12(FP),G
A	G,G;A(G)(C*1),F;D-8(F),J;A	J,J;A$0,(C)(J*1);D-16(F),J;A	J,J;A	52a,H;A	H,(C)(J*1);V$-12,F;A	F,F;A	H,(C)(F*1);A(G)(C*1),G;D	4(H),F;A(F)(C*1),F;D	32(G),J;A	F,(C)(J*1);D	4(F),J;T(J)(C*1),J;AI$6,J;AJ	a4;A$6,F;U	a5;a4:A	F,F;t(C)(F*1);A$262,F;a5:V$40,G;A	F,(C)(G*1);a6:
c
a7:B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:
c
a9:
c

TEXT ·Fn7121(SB),$96-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,52a;D-32(H),M;A	M,80(C);D	28(J),S;A(S)(F*1),S;K	S,S;R	a3;D	16(J),S;A(S)(F*1),S;V$-16,S;A	S,S;A(S)(F*1),S;K	S,S;R	a1;B	·_consts+48(SB),M;A(M)(F*1),M;K	M,M;Y	a0;V$16,M;A(M)(F*1),M;B	·_consts+520(SB),S;A(S)(F*1),F;I	F,M;Y	a5;a0:W	J,J;A$8521472,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;B	F,C;A	52a,H;U	a5;a1:
A	G,l1+12(FP)
A	M,72a;A	S,64a;B C,(d);N ·gcasmFwdFn13254(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),F
A	l1+12(FP),H
D	8(H),M;A$775,(F)(M*1);A	H,H;A	C,(F)(H*1);A	64a,M;A	M,M;A(M)(F*1),M;A	M,S;A(S)(F*1),S;K	S,S;R	a2;B	G,C;A	52a,H;U	a5;a2:B	H,80a;A	M,60a;A	S,56a;D	4(M),L;U	a7;a3:B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;B	G,C;A	52a,H;U	a5;a4:
c
a5:A	H,80(C)
c
a6:B	32(C),P;B	C,G;B	80a,H;A	56a,S;A	F,L;B	P,F;a7:A	L,68a;A	L,P;B(F)(P*1),P;A	52a,X;D-24(X),Z;B	P,(F)(Z*1);BTQ$53,P;AJ	a8;Ak$32,P;D-20(X),f;q$-2097153,P;A	P,(F)(f*1);a8:B(Z)(F*1),H;A	72a,J;A	J,M;B	H,(F)(M*1);D-16(X),F;A	F,76a;B	G,C;A	F,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7101(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),F;B	80a,H;A(H)(F*1),J;A	76a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13301(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a4;A	68a,F;V$8,F;A	56a,H;A	60a,M;D(M)(H*8),S;D	4(S),S;I	S,F;AF	a6;A	52a,H;U	a5

TEXT ·Fn7200(SB),$64-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,48a;D-16(H),M;A	M,80(C);D	28(J),S;A(S)(F*1),S;K	S,S;R	a6;D	16(J),S;A(S)(F*1),S;D-16(S),L;A	L,L;A(L)(F*1),L;K	L,L;R	a1;B	·_consts+48(SB),M;A(M)(F*1),M;K	M,M;Y	a0;V$16,M;A(M)(F*1),M;B	·_consts+520(SB),S;A(S)(F*1),F;I	F,M;Y	a7;a0:W	J,J;A$8521472,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;B	F,C;A	48a,H;U	a7;a1:D	16(L),O;A(O)(F*1),O;K$268435539,O;Y	a2;V$8,G;A$2,(F)(G*1);U	a7;a2:D	236(L),O;A(O)(F*1),O;K	O,O;Y	a3;D	4(O),J;A(J)(F*1),J;V$8,G;q$1,J;AE$2,J;A	J,(F)(G*1);U	a7;a3:D-24(S),O;A	O,O;T(F)(O*1),O;K	O,O;Y	a4;D-32(S),J;A	J,J;A(J)(F*1),J;V$20,J;A(J)(F*1),J;V$12,J;A(J)(F*1),J;V$8,G;K	J,J;A$2,J;A$3,O;u	O,J;A	J,(F)(G*1);U	a7;a4:
A	G,l1+12(FP)
A	M,52a;A	M,J;A	L,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11547(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;Y	a5;B	F,C;A	48a,H;U	a7;a5:B	32(F),G;A	52a,J;A	J,H;A(H)(G*1),H;D	4(H),O;AE$256,(G)(O*1);V$20,H;A(H)(G*1),H;V$12,H;A(H)(G*1),H
A	l1+12(FP),O
V$8,O;K	H,H;A$2,H;A$3,M;u	M,H;A	H,(G)(O*1);B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;B	G,C;A	48a,H;U	a7;a6:B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;B	G,C;A	48a,H;a7:A	H,80(C)
c
a8:
c

TEXT ·Fn7230(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),H;A(H)(F*1),H;K	H,H;R	a4;D	16(J),H;A(H)(F*1),H;V$-16,H;A	H,H;A(H)(F*1),H;K	H,H;R	a1;B	·_consts+48(SB),H;A(H)(F*1),H;K	H,H;Y	a0;V$16,H;A(H)(F*1),H;B	·_consts+520(SB),M;A(M)(F*1),F;I	F,H;Y	a3;a0:W	J,J;A$8521472,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5
c
a1:A	H,O;T(F)(O*1),O;I	O,$1;R	a3;V$364,H;A(H)(F*1),H;K	H,H;Y	a3
A	G,l1+12(FP)
A	H,60a;B	·_consts+528(SB),H;A(H)(F*1),F;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11547(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),G
A	l1+12(FP),F
A	F,F;A(F)(G*1),H;D-16(H),O;A	O,O;A	60a,M;A	M,(G)(O*1);V$-12,H;A	H,H;B$0,(G)(H*1);D	20(M),H;A(H)(G*1),J;A	J,52a;A(F)(G*1),G;A	G,56a;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,68a;D	28(C),J;q$-8,J
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),F;D	16(C),H;A	68a,O;A	O,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B$94489280513,M;B	M,(F)(H*1);K	O,O;Y	a2;A	C,64a;B	F,72a;D	20(C),J;B	G,C;A	52a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	64a,C;B	72a,F;A	68a,O;a2:D(C)(O*1),G;D	20(G),G;A	G,G;s$0,(F)(G*1);A	56a,G;D	40(G),J;A$262,(F)(J*1);V$32,G;A	C,(F)(G*1);a3:
c
a4:B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:
c
a6:
c

TEXT ·Fn7317(SB),$96-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	F,76a;V$-32,F;A	F,80a;A	F,80(C);A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn7152(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;B	·_consts+48(SB),M;A(F)(M*1),M;K	M,M;R	a5
A	l0+8(FP),M
V$16,M;A	M,84a;A(M)(F*1),S;D-16(S),L;A	L,L;A(L)(F*1),L;K	L,L;Y	a0;D	12(L),P;T(F)(P*1),P;AI$6,P;AD	a1;D	32(S),M;A(M)(F*1),M;D	24(L),S;A(S)(F*1),S;V$4,S;A(S)(F*1),S;A	76a,H;D-16(H),L;A	S,(F)(L*1);D-12(H),S;A	M,(F)(S*1);B	·_consts+520(SB),M;A(F)(M*1),J;V$-16,H;W	G,G;A$8907171,O;B C,(d);A J,8a;B G,16a;A O,24a;A H,28a;N ·gcasmFwdFn11991(SB);E 32a,C
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;A	84a,M;U	a1;a0:W	J,J;A$8521472,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;A	84a,M;a1:B	·_consts+48(SB),S;A(F)(S*1),S;K	S,S;R	a5;A(F)(M*1),M;D-16(M),S;A	S,S;A(F)(S*1),S;K	S,S;Y	a2;V$24,S;A(F)(S*1),S;D	348(S),L;A(L)(F*1),L;K	L,L;R	a5;V$32,M;A(F)(M*1),M;V$4,S;A(F)(S*1),S;A	80a,H;A	H,L;A	S,(F)(L*1);A	76a,S;V$-28,S;A	M,(F)(S*1);B	·_consts+520(SB),M;A(F)(M*1),J;W	G,G;A$8907131,O;B C,(d);A J,8a;B G,16a;A O,24a;A H,28a;N ·gcasmFwdFn11991(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a3;B	F,C;U	a5;a2:W	J,J;A$8521472,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
c
a4:B	F,C;a5:A	76a,G;A	G,80(C)
c

TEXT ·Fn7319(SB),$96-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),S;A(S)(F*1),S;I	S,$1;R	a1;B	·_consts+536(SB),S;D	56(J),L;T(L)(F*1),L;D	48(J),M;A(F)(S*1),S;I	L,$8;R	a3;D	16(J),L;A(L)(F*1),J;K	S,S;Y	a5;A	M,L;A(L)(F*1),L;V$16,L;A(L)(F*1),L;I	L,S;Y	a5;D	16(S),P;T(P)(F*1),P;AI$0,P;AJ	a7;D	312(L),P;A(P)(F*1),P;K	P,P;Y	a0;V$328,L;A(L)(F*1),L;AK	P;U	aa;a0:W	P,P;U	a8;a1:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A$1,J;W	G,G;A	G,O;A	G,H;A	G,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a2:
c
a3:K	S,S;R	a4;A$9,J;A$1,G;W	O,O;A$18,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a4:V$4,S;A(S)(F*1),O;V$20,O;A$3,J;A$1,G;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a5:D-12(J),G;A	G,G;A(G)(F*1),H;D-32(J),O;K	H,H;Y	a6;A	M,76a;A	O,68a;B	G,80a;A	J,72a;A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F;B	80a,G;A	72a,J;A	68a,O;A	76a,M;a6:D-8(J),C;A	C,C;A$3,(F)(C*1);A	M,C;A(F)(C*1),C;A	C,H;t(F)(H*1);V$-24,J;A	J,J;A$776,(F)(J*1);A	O,J;A	C,(F)(J*1);B	·_consts+536(SB),C;A(F)(C*1),C;A	C,(F)(G*1)
c
a7:V$8,L;A(L)(F*1),L;I	L,S;AR	R11B;T	R11B,P;Y	a8;K	L,L;R	a7;a8:K	P,P;R	a5;U	a3;a9:V$4,L;AK	P;aa:A	L,X;A(X)(F*1),X;I	X,S;AR	R12B;T	R12B,X;Y	ab;K	P,P;R	a9;A	X,P;U	a8;ab:A	X,P;U	a8

TEXT ·Fn7425(SB),$80-36
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
E l4+24(FP),M
E l5+28(FP),S
B	32(C),F;A	80(C),H;A	H,56a;D-16(H),M;A	M,80(C);D-4(H),M;A$0,(F)(M*1);I	S,$16;R	a0;B	·_consts+552(SB),L;T(L)(F*1),L;AI$0,L;AD	a7;a0:B	·_consts+544(SB),L;A(F)(L*1),L;I	L,$2;Y	a6;A	M,60a;I	S,$8;Y	a1;B	·_consts+560(SB),S;T(S)(F*1),F;AI$0,F;AD	a5;a1:D	20(G),J;D-4(H),G;A$10,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn37979(SB);B 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8;k	C,$4;R	a2;B	32(F),M;U	a3;a2:B	C,64a;B	F,C;A$8729643,J;A$8192,G;A$9043404,O;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;B	32(C),M;B	64a,C
B	m+0(FP),F
a3:A	60a,S;A(M)(S*1),S;K	S,S;Y	a4;AN-7(C),L;k	L,$-3;AD	a4;A	S,S;T(S)(M*1),S;K	S,S;R	a4;B	·_consts+568(SB),G;B	C,(M)(G*1);W	C,C;U	aa;a4:B	F,C;W	J,J;A$2,G;A$9384487,O;A	J,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;A$-1,C;U	aa;a5:A$8485191,J;B C,(d);A J,8a;N ·gcasmFwdFn7365(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;B	G,F;A$-1,C;U	aa;a6:A$2,J;A$8875545,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn7367(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;A$-1,C;U	aa;a7:W	J,J;A$8767830,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:W	C,C
A C,r0+32(FP)
c
a9:A$-1,C;aa:A	56a,G;A	G,80(F)
A C,r0+32(FP)
c

TEXT ·Fn7457(SB),$96-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,76a;D-32(O),H;A	H,80(C);D	28(J),M;A(M)(F*1),J;B	·_consts+576(SB),M;A(M)(F*1),M;D-28(O),S;A	M,(F)(S*1);A	H,M;D-16(O),S;A	S,(F)(M*1);D-24(O),M;D-12(O),S;A	S,(F)(M*1);D-20(O),M;D-8(O),S;A	S,(F)(M*1);A$8805097,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),J
I	40(J),$0;R	a5;I	C,$-1;Y	a3;B	32(J),F;A	76a,S;D-16(S),L;A(F)(L*1),L;A(L)(F*1),L;D-19(L),P;A	P,P;T(F)(P*1),P;AI$4,P;AD	a2;D-8(S),P;B(P)(F*1),O;Af	O,O;AZ	a1;D-8(L),P;A	P,P;B(P)(F*1),P;k	P,O;AZ	a1;V$-16,L;A	L,L;A(L)(F*1),L;V$-12,L;A	L,L;A(L)(F*1),G;V$-12,S;A(S)(F*1),H;SUBQ	O,P;D	16(H),S;A(F)(S*1),M;B	120(J),F;B	128(J),C;B	464(F),F;V$20,H;k	M,P;CMOVQGT	P,M;B	M,80a;j$-32;N	F;j$32;K	C,C;Y	a0;N Hp9(SB);U	a6;a0:
B	m+0(FP),C
B	32(C),G
A	l1+12(FP),F
D	8(F),J;A$4,(G)(J*1);A	F,F;B	80a,J;B	J,(G)(F*1);U	a4;a1:B	J,C;A$3,J;A$8961243,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,C;U	a4;a2:B	J,C;W	J,J;A$8760634,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,C;U	a4;a3:B	J,C;a4:A	76a,G;A	G,80(C)
c
a5:
c
a6:U	a6

TEXT ·Fn7547(SB),$72-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn7527(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a3;A	C,56a;B	32(G),F
A	l1+12(FP),H
K	H,H;R	a2;B	·_consts+592(SB),H;T(H)(F*1),H;AI$2,H;AD	a0;B	·_consts+600(SB),H;A(F)(H*1),H;B	·_consts+608(SB),M;A(M)(F*1),M;AE$999998,M;D(H)(M*4),M;A	M,M;A(M)(F*1),M;I	M,$-1;R	al;W	H,H;U	ak;a0:B	·_consts+616(SB),H;A(F)(H*1),H;k	H,$999998;y	a1;B	·_consts+600(SB),H;A(F)(H*1),H;D	15999976(H),M;T(M)(F*1),M;K	M,M;Y	a1;V$15999968,H;U	ak;a1:W	J,J;U	ai;a2:D	44(C),M;A(M)(F*1),M;K	M,M;R	ad;U	a4;a3:
c
a4:W	J,J;a5:K	J,J;Y	a8;B	·_consts+584(SB),H;A(F)(H*1),H;D	12(J),M;A(F)(M*1),M;V$40,M;A(F)(M*1),O;A	H,J;A	C,F;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7635(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;K	C,C;Y	a7
A	l1+12(FP),H
I	C,H;Y	a6;B	32(F),M;A	C,G;U	aa;a6:A	56a,C;B	F,G;U	a8;a7:A	56a,C;B	F,G
A	l1+12(FP),H
a8:
A	l0+8(FP),J
A	C,O;B	G,C;A	H,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7529(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3
c
a9:A	S,C;aa:K	C,C;Y	ac;D	16(C),S;A(S)(M*1),S;K	S,S;Y	ac;A	S,L;A(L)(M*1),L;I	L,$3;Y	ac;V$28,S;A(S)(M*1),S;I	G,S;Y	ab;I	C,S;R	a9;W	G,G;U	ac;ab:W	G,G;ac:K	G,G;u	G,H;A	56a,C;B	F,G;U	a8;ad:D	8(M),S;A(S)(F*1),J;K	J,J;Y	ag;A	M,60a;B	G,C;A$8922776,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	ae;A	56a,C;B	F,G;A	60a,M;B	H,F
A	l1+12(FP),H
U	ag;ae:A	60a,M;D	36(M),S;A(S)(H*1),S;K	S,S;R	af;A	56a,C;B	F,G;B	H,F
A	l1+12(FP),H
U	ag;af:D	8(S),O;A(O)(H*1),J;B	F,C;A$8991167,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37990(SB);E 16a,C
B	m+0(FP),F
B	32(F),H;K	C,C;Y	ah;A	56a,C;B	F,G;A	60a,M;B	H,F
A	l1+12(FP),H
ag:V$24,M;A(M)(F*1),M;K	M,M;R	ad;U	a4;ah:A	56a,C;B	F,G;A	60a,J;B	H,F
A	l1+12(FP),H
U	a5;ai:K	J,J;Y	aj;A	J,H;A(H)(F*1),F
A	l0+8(FP),J
A	C,O;B	G,C;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7529(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3
c
aj:B	G,C;A$1,J;A$8857045,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13870(SB)
B	m+0(FP),C
I	40(C),$0;R	a3
A	l0+8(FP),J
W	G,G;A	56a,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7529(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3
c
ak:A	H,J;U	ai;al:D(M)(H*1),S;D	16(S),S;A	S,S;B(F)(S*1),S;D(M)(H*1),L;k	S,$999998;R	am;D(M)(H*1),S;D	24(S),S;A	S,S;A(S)(F*1),S;K	S,S;Y	an;am:D(M)(H*1),M;D	12(M),M;A	M,M;A(M)(F*1),M;I	M,$-1;R	al;W	H,H;U	ak;an:A	L,J;U	ai

TEXT ·Fn7797(SB),$72-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),S;A(S)(F*1),S;I	S,$2;AJ	a1;K	S,S;Y	a3;D	56(J),S;T(S)(F*1),S;D	48(J),M;I	S,$8;R	a4;A	M,L;B	·_consts+624(SB),P;A(F)(P*1),P;A(F)(L*1),L;K	P,P;Y	a6;D	16(L),X;A(F)(X*1),X;I	X,P;Y	a6;D	16(P),Z;T(F)(Z*1),Z;AI$0,Z;AJ	a8;D	312(X),Z;A(Z)(F*1),Z;K	Z,Z;Y	a0;V$328,X;A(X)(F*1),X;AK	Z;U	ab;a0:W	Z,Z;U	a9;a1:W	J,J;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a2;A$1,J;W	G,G;A	G,O;A	G,H;A	G,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a2:
c
a3:B	·_consts+632(SB),C;A$0,(F)(C*1)
c
a4:T	R9B,S;I	S,$1;Y	a3;B	·_consts+624(SB),S;A(F)(S*1),S;K	S,S;R	a5;A$9,J;A$1,G;W	O,O;A$19,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a5:V$4,S;A(S)(F*1),O;V$20,O;A$4,J;A$1,G;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a6:D-32(L),M;A	M,M;A(M)(F*1),M;K	M,M;AC	a7;W	J,J;A$1,G;A$9049039,O;A	J,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a7:D-24(L),C;A	C,C;A$0,(F)(C*1)
c
a8:V$8,X;A(X)(F*1),X;I	X,P;AR	R13B;T	R13B,Z;Y	a9;K	X,X;R	a8;a9:K	Z,Z;Y	a4;U	a6;aa:V$4,X;AK	Z;ab:A	X,f;A(f)(F*1),f;I	f,P;AR	R15B;T	R15B,f;Y	ac;K	Z,Z;R	aa;A	f,Z;U	a9;ac:A	f,Z;U	a9

TEXT ·Fn7859(SB),$80-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
A	80(C),F;A	96(C),H;A	F,M;r	H,F;I	F,$65536;AC	a0;N Hp9(SB);U	a8;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	M,68a;B	32(C),F;D-64(M),H;A	H,60a;A	H,80(C);D	4(J),H;A	H,64a;A(H)(F*1),H;D	8(J),O;A(O)(F*1),G;A	H,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn7866(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),M;K	C,C;Y	a3;A	C,S;A(S)(M*1),S;V$12,S
A	l0+8(FP),L
A	L,P;A(P)(M*1),P;I	P,S;AJ	a1;A	68a,O;D-40(O),H;D-48(O),L;V$-48,O;A	P,P;A	S,S;B	P,(M)(H*1);B	S,(M)(L*1);B	F,C
A	l2+16(FP),J
A$9011234,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7834(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;U	a5;a1:A	C,56a;A	68a,H;D-20(H),S;A	P,(M)(S*1);D-8(H),S;A$13,(M)(S*1);D-16(H),S;D-20(H),L;A	L,(M)(S*1);V$-16,H;B	F,C
A	l2+16(FP),J
A$8763111,G;A$8,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn13291(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),H;K	C,C;Y	a2;A	56a,M;V$16,M;l	M,H;E(H),H;B	64(F),M;k	M,H;y	a7;B	56(F),M;z$4,H;B(M)(H*1),C;B	8(M)(H*1),H;B	Ty11(SB),J;k	C,J;R	a6;B(H),M
A	l0+8(FP),J
V$12,J;B	F,C
A	l1+12(FP),G
A	l2+16(FP),O
B	H,F;j$-32;N	M;j$32
B	m+0(FP),C
I	40(C),$0;R	a4
A	l2+16(FP),J
A$8763111,G;A$8,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13311(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;U	a5;a2:A	68a,O;D-32(O),M;A$8763045,(H)(M*1);V$-32,O;B	F,C
A	l2+16(FP),J
A$8635152,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7834(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;U	a5;a3:A	64a,H;B(M)(H*1),H;A	60a,O;A	O,S;B	H,(M)(S*1);B	F,C
A	l2+16(FP),J
A$9032230,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7834(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
c
a5:A	68a,C;A	C,80(F)
c
a6:B	Ty1(SB),G;N	Tsig(SB);a7:N	Tbnd(SB);a8:U	a8

TEXT ·Fn7865(SB),$88-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;A	80(C),M;A	M,56a;D-32(M),S;A	S,80(C);D	4(H),L;A(F)(L*1),L;I	L,$1;Y	a2;I	L,$2;R	a1;D-8(M),L;A	L,68a;B$0,(F)(L*1);D-16(M),L;A	L,64a;B$0,(F)(L*1);V$-24,M;A	M,60a;B$0,(F)(M*1);A	S,M;B	M,72a;B$0,(F)(M*1);A	S,J;A	O,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7863(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;K	C,C;R	a0;W	C,C;U	a6;a0:B	32(F),G;B	72a,J;B(J)(G*1),J
A	l0+8(FP),H
D	24(H),O;D	16(H),M;D	8(H),S;A	H,H;B	J,(G)(H*1);A	68a,J;B(J)(G*1),J;B	J,(G)(O*1);A	64a,J;B(J)(G*1),J;B	J,(G)(M*1);A	60a,J;B(J)(G*1),J;B	J,(G)(S*1);AH$2,(G)(H*1)
A	l1+12(FP),J
A	J,J;A$32,(G)(J*1);A$1,C;U	a6;a1:A$8512191,J;W	G,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;W	C,C;U	a6;a2:V$-24,M;A	M,68a;B$0,(F)(M*1);A	S,M;B	M,72a;B$0,(F)(M*1);A	S,J;A	O,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn7864(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:W	C,C
A C,r0+24(FP)
c
a4:K	C,C;R	a5;W	C,C;U	a6;a5:B	32(F),G;B	72a,J;B(J)(G*1),J
A	l0+8(FP),H
A	H,O;B	J,(G)(O*1);A	68a,J;B(J)(G*1),J;V$8,H;B	J,(G)(H*1);AH$1,(G)(O*1)
A	l1+12(FP),J
A	J,J;A$16,(G)(J*1);A$1,C;a6:A	56a,G;A	G,80(F)
A C,r0+24(FP)
c

TEXT ·Fn788(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,64a;D-16(H),M;A	M,80(C);D-8(H),M;B$0,(F)(M*1);D	28(J),S;A(S)(F*1),S;I	S,$1;R	a8
A	G,l1+12(FP)
D	16(J),S;D	56(J),L;T(L)(F*1),L;A(S)(F*1),S;V$48,J;I	L,$4;R	a0;A	J,L;B(F)(L*1),L;B	L,(F)(M*1);U	a1;a0:A	M,76a;A	S,68a;A	J,72a;D-8(H),G;A$1,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11526(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ab;K	C,C;Y	a7;B	32(F),H;B	F,C
A	l1+12(FP),G
A	76a,M;A	68a,S;B	H,F;A	64a,H;a1:D-24(S),L;A	L,L;A(F)(L*1),L;K	L,L;Y	a6;V$-20,S;A	S,S;A(S)(F*1),S;D	8(S),L;T(L)(F*1),L;K	L,L;Y	a6;A	S,O;A(O)(F*1),J;K	J,J;R	a2;W	O,O;U	a4;a2:D	120(J),O;A(O)(F*1),O;K	O,O;R	a3;W	O,O;U	a4;a3:D	144(J),O;g(F)(O*1),O;a4:K	O,O;R	a5;V$8,G;A$2,(F)(G*1);U	aa;a5:A(F)(M*1),G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn23019(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ab;B	32(F),G
A	l1+12(FP),J
D	8(J),H;A$4,(G)(H*1);A	J,J;E	C,C;B	C,(G)(J*1);B	F,C;A	64a,H;U	aa;a6:W	J,J;A$9048336,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	ab;B	F,C;A	64a,H;U	aa;a7:B	F,C;A$9,G;A$1,F;A	72a,J;U	a9;a8:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;A$1,G;W	F,F;W	J,J;a9:W	O,O;A	O,H;A	J,M;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	ab;B	F,C;A	64a,H;aa:A	H,80(C)
c
ab:
c

TEXT ·Fn7941(SB),$112-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,92a;D-16(O),H;A	H,80(C);D	28(J),M;A(M)(F*1),J;D-12(O),M;D-8(O),S;A	S,(F)(M*1);A	H,M;D-4(O),S;A	S,(F)(M*1);A$8635180,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),M;I	C,$-1;Y	a2;A	92a,S;D-8(S),L;A(M)(L*1),L;I	L,$32;Y	a0;B	·_consts+640(SB),S;A(S)(M*1),J;B	F,C;A$1,G;A$8840332,O;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;U	a5;a0:B	F,C;B C,(d);N ·gcasmFwdFn11443(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a3;A	C,100a;B	32(G),F;D	16(C),L;A$64,(F)(L*1);D	8(C),L;B$0,(F)(L*1);A	C,L;B$94489280513,P;B	P,(F)(L*1);D	20(C),J;A	J,96a;A	92a,L;V$-4,L;A(L)(F*1),O;B	G,C;A$32,G;A$32,H;W	M,M;A	M,S;B C,(d);A J,8a;A G,12a;A O,16a;B H,24a;A M,32a;A S,36a;N ·gcasmFwdFn36904(SB);E 40a,C
B	m+0(FP),C
I	40(C),$0;R	a3;A	100a,J;V$52,J;A	96a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn36997(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a3;K	C,C;R	a1;B	32(F),C
A	l1+12(FP),G
A	G,J;A	100a,H;A	H,(C)(J*1);D	84(H),J;s$0,(C)(J*1);D	4(H),J;A(J)(C*1),J;V$8,G;K$64,J;A$262,J;A$6,H;u	H,J;A	J,(C)(G*1);U	a5;a1:B	F,C;A	100a,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),F;l	·_consts+640(SB),F;A(F),J;A$8647430,G;W	O,O;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn11970(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;U	a5;a2:B	·_consts+48(SB),G;A(G)(M*1),J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
c
a4:B	G,F;a5:A	92a,C;A	C,80(F)
c

TEXT ·Fn7957(SB),$144-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,80a;D-96(O),H;A	H,80(C);D	28(J),M;A(M)(F*1),J;D-92(O),M;D-88(O),S;A	S,(F)(M*1);A	H,M;D-84(O),S;A	S,(F)(M*1);A$8635180,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),M;I	C,$-1;Y	a1;A	80a,J;D-88(J),S;A(M)(S*1),S;I	S,$32;Y	a0;B	·_consts+640(SB),S;A(S)(M*1),J;B	F,C;A$1,G;A$8838509,O;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;U	a2;a0:D-84(J),H;V$-80,J;A	J,68a;A(H)(M*1),H;A	H,72a;B	F,C;A$24,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn37028(SB)
B	m+0(FP),C
I	40(C),$0;R	a3;B	32(C),G;B	G,128a;A	80a,F;D-68(F),J;A	J,J;D-72(F),H;A	H,H;D-76(F),O;A	O,O;A	72a,M;D	28(M),S;A	S,S;D	24(M),L;A	L,L;D	20(M),P;A	P,P;D	16(M),X;A	X,X;D	12(M),Z;A	Z,Z;D	8(M),f;A	f,f;D	4(M),C;A	C,C;A	68a,F;A	F,F;A	M,M;A(J)(G*1),J;A(H)(G*1),H;A(O)(G*1),O;A(S)(G*1),S;A(L)(G*1),L;A(P)(G*1),P;A(X)(G*1),X;A(Z)(G*1),Z;A(f)(G*1),f;A(C)(G*1),C;A(F)(G*1),F;A(M)(G*1),M;A	C,112a;A$1634760805,C;A	C,60a;A$857760878,C;A	C,64a;A$2036477234,C;A	C,56a;A$1797285236,C;A	C,104a;A$10,C;A	C,96a;A	112a,C;U	a5;a1:B	·_consts+48(SB),G;A(G)(M*1),J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;B	G,F;a2:A	80a,C;A	C,80(F)
c
a3:
c
a4:W	J,M;W	X,Z;W	S,f;W	F,C;AM$7,M;AM$7,Z;AM$7,f;AM$7,C;AK	G;A	L,64a;A	F,L;A	H,104a;A	G,96a;B	128a,G;A	124a,F;A	120a,H;A	P,F;A	J,P;A	F,J;A	124a,F;a5:A	P,100a;A	L,108a;A	60a,G;V	M,G;W	G,F;A	104a,P;V	Z,P;W	P,J;A	56a,L;V	f,L;A	L,84a;W	L,H;A	64a,L;V	C,L;W	L,O;AM$16,F;V	F,X;W	X,M;AM$12,M;V	M,G;A	G,92a;W	G,F;AM$8,F;A	F,124a;V	F,X;W	X,M;AM$7,M;AM$16,J;V	J,S;W	S,Z;AM$12,Z;V	Z,P;D(P)(M*1),G;A	G,88a;W	J,P;AM$16,H;A	108a,J;V	H,J;W	J,f;AM$12,f;A	84a,F;V	f,F;W	F,H;AM$8,H;W	H,G;V	H,J;A	J,76a;W	J,f;AM$16,G;AM$16,O;A	100a,H;V	O,H;W	H,C;AM$12,C;V	C,L;W	L,O;AM$8,O;V	O,H;D(H)(G*1),J;W	J,M;W	H,C;AM$12,M;A	88a,H;V	M,H;W	H,G;AM$8,G;A	G,120a;V	G,J;AM$8,P;V	P,S;W	S,Z;AM$7,Z;V	Z,F;W	F,O;AM$16,O;V	O,X;W	X,Z;AM$12,Z;V	Z,F;A	F,56a;W	F,O;AM$8,O;V	O,X;AM$7,f;V	f,L;A	124a,G;W	L,G;AM$16,G;V	G,S;W	S,f;AM$12,f;V	f,L;W	L,G;AM$8,G;A	G,124a;V	G,S;AM$7,C;A	92a,G;V	C,G;W	G,P;AM$16,P;A	76a,F;V	P,F;W	F,C;AM$12,C;V	C,G;A	G,60a;W	G,P;AM$8,P;V	P,F;A	96a,G;I	G,$1;R	a4;A	80a,G;D-52(G),F;A	F,116a;A	F,F;A	60a,J;B	128a,M;A	J,(M)(F*1);D-24(G),F;A	F,F;A	P,(M)(F*1);D-28(G),F;A	F,F;A	120a,J;A	J,(M)(F*1);D-32(G),F;A	F,F;A	O,(M)(F*1);D-36(G),F;A	F,F;A	124a,J;A	J,(M)(F*1);D-40(G),F;A	F,F;A	H,(M)(F*1);D-44(G),F;A	F,F;A	56a,J;A	J,(M)(F*1);D-48(G),F;A	F,F;A	L,(M)(F*1);D-20(G),F;A	F,F;A$1,(M)(F*1);D-64(G),F;A	F,F;B(M)(F*1),F;D-8(G),J;A	J,J;B$0,(M)(J*1);V$-16,G;A	G,G;B	F,(M)(G*1)
B	m+0(FP),C
B C,(d);N ·gcasmFwdFn13254(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F
A	l1+12(FP),J
D	8(J),H;A$775,(F)(H*1);A	J,H;A	C,(F)(H*1);B	G,C;A	116a,G;A$52,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11572(SB)
B	m+0(FP),C
I	40(C),$0;R	a3
A	l1+12(FP),J
A	68a,G;A$24,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11572(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;U	a2

TEXT ·Fn7983(SB),$128-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,56a;D-80(O),H;A	H,80(C);D	28(J),M;A(M)(F*1),J;D-76(O),M;D-8(O),S;A	S,(F)(M*1);A	H,M;D-4(O),S;A	S,(F)(M*1);A$8635180,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	b5;I	C,$-1;Y	b6;B	32(F),M;A	56a,J;D-8(J),S;A(M)(S*1),S;I	S,$16;R	b4;D-4(J),H;A(H)(M*1),H;A	H,68a;A	80(F),G;A	H,S;D	8(H),L;A	L,L;A(M)(L*1),P;A$4294901760,X;XORQ	X,P;ORQ(M)(S*1),P;D-64(J),X;A	X,72a;D-64(G),Z;A	Z,64a;Af	P,P;Y	b3;D	1(H),P;A	P,P;T(P)(M*1),P;T(S)(M*1),S;D	3(H),f;A	f,f;T(f)(M*1),f;D	2(H),C;A	C,C;T(C)(M*1),C;AE	f,C;AE	P,S;K	C,C;R	a2;K	S,S;Y	a0;A$1,C;U	a1;a0:A$2,C;a1:AY	R9B;T	R9B,S;W	P,P;A$-1,O;U	a5;a2:K	S,S;Y	a3;A$-1,C;U	a4;a3:A$0,C;a4:AR	R11B;T	R11B,P;A$-1,S;A	C,O;W	C,C;a5:D	5(H),f;A	f,f;T(f)(M*1),f;D	4(H),J;A	J,J;T(J)(M*1),J;AE	J,f;K	f,f;Y	a8;I	P,C;AD	a6;A	P,C;a6:AD	a7;A	O,S;a7:A$-1,J;W	f,f;U	aa;a8:K	S,S;AC	a9;A$2,S;a9:D	1(C),f;A	S,J;A	P,C;A	O,S;aa:D	7(H),P;A	P,P;T(P)(M*1),P;D	6(H),O;A	O,O;T(O)(M*1),O;AE	P,O;K	O,O;Y	ad;I	C,f;AD	ab;A	C,f;ab:AD	ac;A	S,J;ac:A$-1,C;W	P,P;U	af;ad:K	J,J;AC	ae;A$3,J;ae:D	1(f),P;A	C,f;A	J,C;A	S,J;af:D	9(H),S;A	S,S;T(S)(M*1),S;T(L)(M*1),L;AE	S,L;K	L,L;Y	ai;I	f,P;AD	ag;A	f,P;ag:AD	ah;A	J,C;ah:A$-1,J;W	S,S;U	ak;ai:K	C,C;AC	aj;A$4,C;aj:D	1(P),S;A	f,P;A	J,O;A	C,J;A	O,C;ak:D	11(H),L;A	L,L;T(L)(M*1),L;D	10(H),f;A	f,f;T(f)(M*1),f;AE	f,L;K	L,L;Y	an;I	P,S;AD	al;A	P,S;al:AD	am;A	C,J;am:A$-1,C;W	O,O;U	ap;an:K	J,J;AC	ao;A$5,J;ao:t	S;A	S,O;A	P,S;A	C,L;A	J,C;A	L,J;ap:D	13(H),L;A	L,L;T(M)(L*1),L;D	12(H),P;A	P,P;T(M)(P*1),P;AE	P,L;K	L,L;Y	as;I	S,O;AD	aq;A	S,O;aq:AD	ar;A	J,C;ar:A$-1,J;W	L,L;U	au;as:K	C,C;AC	at;A$6,C;at:D	1(O),L;A	S,O;A	J,P;A	C,J;A	P,C;au:D	15(H),S;A	S,S;T(M)(S*1),S;D	14(H),P;A	P,P;T(M)(P*1),P;AE	P,S;K	S,S;Y	ax;I	O,L;AD	av;A	O,L;av:AD	aw;A	C,J;aw:W	S,S;A$-1,C;U	az;ax:K	J,J;AC	ay;A$7,J;ay:D	1(L),S;A	O,L;A	J,P;A	C,J;A	P,C;az:I	S,L;AF	b0;A	J,C;b0:AF	b1;A	L,S;b1:I	S,$2;AJ	b2;A$-1,C;b2:D(C)(S*1),L;A	Z,J;W	O,O;U	cc;b3:D	12(H),S;A	S,S;T(M)(S*1),S;A	Z,C;W	O,O;A$1,L;U	b8;b4:B	·_consts+640(SB),S;A(M)(S*1),J;B	F,C;A$1,G;A$8840850,O;W	H,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;Y	b6;b5:
c
b6:A	56a,C;A	C,80(F)
c
b7:t	Z;t	L
B	m+0(FP),F
A	72a,X;A	f,O;B	J,S;A	56a,J;b8:A	S,92a;D(O)(G*1),P;D-4(P),P;A	P,P;D	1(O),f;A	S,J;A$3435973837,F;Au	F,J;Ak$35,J;D(J)(J*1),X;D(X)(X*4),X;r	X,S;AE$48,S;s	R9B,(M)(P*1);A	92a,S;I	S,$9;AF	b7;I	O,$2147483646;y	b9;A	C,J;U	be;b9:D	1(Z),S;K$3,S;Y	ba;D-5(G),S;W	J,J;U	ca;ba:A	C,J;bb:I	O,$3;AD	be;D(f)(G*1),S;D-8(S),S;U	bd;bc:V$-4,S;A	P,C;bd:D	3(C),L;A	S,P;T(P)(M*1),P;A	L,X;s	R11B,(M)(X*1);D	3(S),P;A	P,P;T(P)(M*1),P;A	C,X;s	R11B,(M)(X*1);D	2(S),P;A	P,P;T(P)(M*1),P;D	1(C),X;A	X,X;s	R11B,(M)(X*1);D	1(S),P;A	P,P;T(P)(M*1),P;D	2(C),X;A	X,X;s	R11B,(M)(X*1);D	4(C),P;I	Z,L;R	bc;A	P,C;be:A	C,S;s$46,(M)(S*1);D	13(H),S;A	S,S;T(S)(M*1),S;D	1(C),L;A	L,O;W	P,P;A$1,X;U	bg;bf:t	X;t	L;A	68a,H;A	f,P;B	J,S;A	64a,J;bg:A	S,84a;D(P)(G*1),Z;D-4(Z),Z;A	Z,Z;D	1(P),f;A	S,J;Au	F,J;Ak$35,J;D(J)(J*1),H;D(H)(H*4),H;r	H,S;AE$48,S;s	R9B,(M)(Z*1);A	84a,H;I	H,$9;AF	bf;I	P,$2147483646;AF	bk;A	L,H;r	C,L;K$3,L;Y	bh;D-5(G),S;W	J,J;U	c8;bh:I	P,$3;AD	bk;D(f)(G*1),S;D-8(S),S;U	bj;bi:V$-4,S;A	P,O;bj:D	3(S),L;A	L,L;T(L)(M*1),L;A	O,P;s	R10B,(M)(P*1);D	2(S),L;A	L,L;T(L)(M*1),L;D	1(O),P;A	P,P;s	R10B,(M)(P*1);D	1(S),L;A	L,L;T(L)(M*1),L;D	2(O),P;A	P,P;s	R10B,(M)(P*1);D	3(O),L;A	S,P;T(P)(M*1),P;A	L,X;s	R11B,(M)(X*1);D	4(O),P;I	H,L;R	bi;A	P,O;bk:A	O,H;s$46,(M)(H*1);A	68a,H;D	14(H),S;A	S,S;T(S)(M*1),S;D	1(O),L;A	L,C;W	J,J;A$1,P;U	bm;bl:t	P;t	L;A	68a,H;A	Z,J;B	f,S;bm:A	S,80a;D(J)(G*1),X;D-4(X),X;A	X,X;D	1(J),Z;A	S,f;Au	F,f;Ak$35,f;D(f)(f*1),H;D(H)(H*4),H;r	H,S;AE$48,S;s	R9B,(M)(X*1);A	80a,H;I	H,$9;AF	bl;I	J,$2147483646;AF	bq;A	L,H;r	O,L;K$3,L;Y	bn;D-5(G),S;W	C,C;U	c6;bn:I	J,$3;AD	bq;D(Z)(G*1),S;D-8(S),S;U	bp;bo:V$-4,S;A	P,C;bp:D	3(S),L;A	L,L;T(L)(M*1),L;A	C,P;s	R10B,(M)(P*1);D	2(S),L;A	L,L;T(L)(M*1),L;D	1(C),P;A	P,P;s	R10B,(M)(P*1);D	1(S),L;A	L,L;T(L)(M*1),L;D	2(C),P;A	P,P;s	R10B,(M)(P*1);D	3(C),L;A	S,P;T(P)(M*1),P;A	L,X;s	R11B,(M)(X*1);D	4(C),P;I	H,L;R	bo;A	P,C;bq:A	C,H;s$46,(M)(H*1);A	68a,H;V$15,H;A	H,H;T(H)(M*1),H;D	1(C),S;A	S,J;W	O,O;A$1,L;U	bs;br:t	L;t	S;A	X,O;B	Z,H;bs:A	H,76a;D(O)(G*1),P;D-4(P),P;A	P,P;D	1(O),X;A	H,Z;Au	F,Z;Ak$35,Z;D(Z)(Z*1),f;D(f)(f*4),f;r	f,H;AE$48,H;s	SIB,(M)(P*1);A	76a,H;I	H,$9;AF	br;I	O,$2147483646;AF	bt;A	S,F;r	C,S;K$3,S;Y	c0;D-5(G),H;W	J,J;U	c4;bt:r	G,J;D	64(J),F;I	F,$46;AJ	bu;D	65(J),H;U	by;bu:W	C,C;bv:K	C,C;R	bw;B	·_consts+640(SB),F;A(M)(F*1),J
B	m+0(FP),C
A$8647430,G;W	O,O;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn11970(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	b5;U	b6;bw:
B	m+0(FP),C
A	72a,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,100a;D	28(C),J;q$-8,J
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	b5;B	32(G),F;D	16(C),H;A	100a,O;A	O,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B$94489280513,M;B	M,(F)(H*1);K	O,O;Y	bx;A	C,96a;B	F,112a;D	20(C),J;B	G,C;A	72a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	96a,C
B	m+0(FP),G
B	112a,F;A	100a,O;bx:
A	l1+12(FP),J
D	8(J),H;A$262,(F)(H*1);A	J,J;A	C,(F)(J*1);D(C)(O*1),C;D	20(C),C;A	C,C;s$0,(F)(C*1);B	G,F;U	b6;by:K	H,H;Y	bz;B	M,112a;A	F,60a
B	m+0(FP),C
A	72a,J;A	64a,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	60a,F;B	112a,M;bz:A	56a,H;D(F)(H*1),F;D-64(F),F;A	F,F;s$0,(M)(F*1);A	72a,C;U	bv;c0:I	O,$3;AD	bt;D(X)(G*1),H;D-8(H),H;U	c2;c1:V$-4,H;A	L,J;c2:D	3(H),S;A	S,S;T(S)(M*1),S;A	J,L;s	R9B,(M)(L*1);D	2(H),S;A	S,S;T(S)(M*1),S;D	1(J),L;A	L,L;s	R9B,(M)(L*1);D	1(H),S;A	S,S;T(S)(M*1),S;D	2(J),L;A	L,L;s	R9B,(M)(L*1);D	3(J),S;A	H,L;T(L)(M*1),L;A	S,P;s	R10B,(M)(P*1);D	4(J),L;I	F,S;R	c1;A	L,J;U	bt;c3:AK	H;A	P,L;A	S,J;c4:D(O)(H*1),S;D	1(S),S;A	S,S;T(S)(M*1),S;D(J)(C*1),P;D	1(P),P;A	P,P;s	R9B,(M)(P*1);D	1(J),S;A	L,P;q$3,L;I	L,S;R	c3;A	O,X;r	J,X;D(J)(C*1),J;D	2(J),J;U	c0;c5:AK	S;A	X,P;A	L,C;c6:D(J)(S*1),L;D	1(L),L;A	L,L;T(L)(M*1),L;D(C)(O*1),X;D	1(X),X;A	X,X;s	R10B,(M)(X*1);D	1(C),L;A	P,X;q$3,P;I	P,L;R	c5;A	J,Z;r	C,Z;D(C)(O*1),C;D	2(C),C;U	bn;c7:AK	S;A	Z,X;A	L,J;c8:D(P)(S*1),L;D	1(L),L;A	L,L;T(L)(M*1),L;D(J)(C*1),Z;D	1(Z),Z;A	Z,Z;s	R10B,(M)(Z*1);D	1(J),L;A	X,Z;q$3,X;I	X,L;R	c7;A	P,f;r	J,f;D(J)(C*1),O;D	2(O),O;U	bh;c9:AK	S;A	X,L;A	P,J;ca:D(O)(S*1),P;D	1(P),P;A	P,P;T(P)(M*1),P;D(J)(G*1),X;D-64(X),X;A	X,X;s	R11B,(M)(X*1);D	1(J),P;A	L,X;q$3,L;I	L,P;R	c9;A	O,f;r	J,f;D(J)(G*1),S;D-63(S),S;A	C,J;A	S,C;U	bb;cb:A	Z,O;A	P,Z;cc:I	O,C;R	cd;A	Z,P;AH$14906,(M)(P*1);D	2(Z),P;D(C)(S*1),O;D-1(O),O;U	cn;cd:K	O,O;Y	ce;I	O,L;AR	R11B;T	R11B,P;K	C,C;Aq	R15B;T	R15B,f;K	P,f;R	ce;A	Z,P;s$58,(M)(P*1);t	Z;ce:D(H)(O*2),P;A	P,P;T(P)(M*1),P;A	P,108a;D(H)(O*2),f;D	1(f),f;A	f,f;T(f)(M*1),f;A	f,104a;q$15,f;A	f,88a;D	87(f),J;D-4(G),F;AA$8,P;A	104a,X;AE	X,P;AE$48,f;A	88a,H;I	H,$10;Aa	f,J;s	BL,(M)(F*1);I	P,$16;AJ	cf;A	Z,F;A$1,J;U	ci;cf:A	X,F;w$4,X;D	87(X),H;D-3(G),P;AE$48,X;I	F,$160;Aa	X,H;s	SIB,(M)(P*1);A	108a,F;K	F,F;R	cg;D	1(Z),F;A$2,J;A	F,H;A	Z,F;A	H,Z;U	ci;cg:A	F,H;q$15,F;D	87(F),P;D-2(G),X;A	F,f;AE$48,F;I	f,$10;Aa	F,P;s	R11B,(M)(X*1);I	H,$16;AJ	ch;D	2(Z),F;A$3,J;A	F,H;A	Z,F;A	H,Z;U	ci;ch:A	H,F;w$4,H;D	87(H),P;D-1(G),X;AE$48,H;D	3(Z),f;I	F,$160;Aa	H,P;s	R11B,(M)(X*1);A	Z,F;A	f,Z;A$4,J;ci:A	Z,H;r	F,Z;D	1(Z),P;q$3,P;K	P,P;R	cq;cj:I	Z,$3;AJ	ck;A	64a,J;A	68a,H;A	72a,X;A	F,P
B	m+0(FP),F
U	cn;ck:D(J)(G*1),P;D-8(P),P;U	cm;cl:V$-4,P;cm:D	3(P),X;A	X,X;T(X)(M*1),X;A	F,Z;s	R12B,(M)(Z*1);D	2(P),X;A	X,X;T(X)(M*1),X;D	1(F),Z;A	Z,Z;s	R12B,(M)(Z*1);D	1(P),X;A	X,X;T(X)(M*1),X;D	2(F),Z;A	Z,Z;s	R12B,(M)(Z*1);D	3(F),X;A	P,Z;T(Z)(M*1),Z;A	X,f;s	R13B,(M)(f*1);V$4,F;I	H,X;R	cl;A	64a,J;A	68a,H;A	72a,X;A	F,P
B	m+0(FP),F
cn:D	1(O),Z;I	Z,$8;AZ	cb;r	G,P;D	64(P),H;I	H,$46;AJ	co;A	H,F;U	by;co:W	C,C;U	bv;cp:AK	P;A	X,J;cq:D(J)(G*1),X;D-5(X),X;A	X,X;T(X)(M*1),X;A	F,f;s	R12B,(M)(f*1);t	F;D-1(J),X;I	P,$1;R	cp;A	X,J;U	cj

TEXT ·Fn8017(SB),$80-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
B	32(C),F;A	O,H;A$4,(F)(H*1);A	G,M;A$67108864,(F)(M*1);K	J,J;R	a0;W	C,C;U	ai;a0:
B	C,m+0(FP)
A	J,l0+8(FP)
B	H,64a;B	M,56a;A$8455635,G;A$11,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C;K	C,C;Y	a4
B	m+0(FP),F
B	32(F),H;D	8(C),M;T(M)(H*1),M;I	M,$4;R	a1;A	C,M;B(M)(H*1),M;U	a2;a1:A	C,J;W	G,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13641(SB);B 16a,C
B	m+0(FP),F
I	40(F),$0;R	ag;B	32(F),H;B	C,M;a2:AN-8(M),S;k	S,$2097144;y	a3;A$8960349,C;U	af;a3:AA$10,M;B	56a,S;A	M,(H)(S*1);U	a5;a4:
B	m+0(FP),F
a5:B	F,C
A	l0+8(FP),J
A$8455745,G;A$9,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C;K	C,C;R	a6
B	m+0(FP),F
U	a9;a6:
B	m+0(FP),F
B	32(F),H;D	8(C),M;T(M)(H*1),M;I	M,$4;R	a7;A	C,M;B(M)(H*1),M;U	a8;a7:A	C,J;W	G,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13641(SB);B 16a,C
B	m+0(FP),F
I	40(F),$0;R	ag;B	32(F),H;B	C,M;a8:B	64a,S;A	M,(H)(S*1);K	M,M;Y	ae;a9:B	F,C
A	l0+8(FP),J
A$8600508,G;A$7,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13251(SB);E 24a,C;K	C,C;R	aa;W	C,C;U	ai;aa:
B	m+0(FP),F
B	32(F),H;D	8(C),O;T(O)(H*1),O;I	O,$4;R	ab;A	C,O;B(O)(H*1),H;U	ac;ab:A	C,J;W	G,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13641(SB);B 16a,C
B	m+0(FP),F
I	40(F),$0;R	ag;B	C,H;ac:k	H,$1;R	ad;W	C,C;U	ai;ad:A$8727586,C;U	af;ae:A$8962003,C;af:A	C,J;W	G,G;B	F,C;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;Y	ah;ag:W	C,C
A C,r0+24(FP)
c
ah:A$-1,C;ai:
A C,r0+24(FP)
c

TEXT ·Fn8080(SB),$72-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
D	16(J),G;l	32(C),G;A(G),J;A	J,48a;V$-56,J;A	J,44a;B C,(d);A J,8a;N ·gcasmFwdFn8039(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),F
A	l0+8(FP),H
V$28,H;A(F)(H*1),H;K	H,H;R	a4;A	C,H;A	48a,O;V$-36,O;A	O,O;A(O)(F*1),M;A(H)(F*1),J;I	M,$-1;R	a0;A	J,52a;B	O,56a;B	G,C;A	44a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn8050(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),F;B	56a,C;A(C)(F*1),M;A	52a,J;a0:B	·_consts+648(SB),C;D	20(J),G;D(M)(M*2),H;AA$2,H;V(F)(C*1),H;D	4(H),C;A	C,C;D	8(J),H;A(H)(F*1),H;A(G)(F*1),G;A(C)(F*1),C;AI$2,H;AJ	a2;I	C,G;AJ	a1;D	16(J),O;A	C,M;AA$4,M;V(F)(O*1),M;D	8(M),O;U	ai;a1:W	C,C;U	a6;a2:I	C,G;AJ	a3;D	16(J),O;A	C,M;AA$5,M;V(F)(O*1),M;D	8(M),O;U	ad;a3:W	C,C;U	a6;a4:B	G,C;B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a5
c
a5:
c
a6:K	C,C;Y	ab;D	8(C),G;T(G)(F*1),G;I	G,$12;R	a7;A	C,C;A(C)(F*1),C;D	8(C),G;T(G)(F*1),G;K	G,G;Y	aa;a7:D	8(C),G;A(G)(F*1),G;K$65280,G;Y	a9;T	CL,G;I	G,$10;R	a8;A	C,C;A(C)(F*1),C;D	17(C),G;T(G)(F*1),G;V$8,C;K	G,G;Y	a9;a8:A	C,G;A(F)(G*1),G;t(F)(G*1);a9:A	C,G;B(F)(G*1),G;V$8,C;A(F)(C*1),C
A	l1+12(FP),J
D	8(J),H;A	C,(F)(H*1);A	J,C;B	G,(F)(C*1)
c
aa:
A	l1+12(FP),C
V$8,C;A$1,(F)(C*1)
c
ab:
A	l1+12(FP),C
V$8,C;A$1,(F)(C*1)
c
ac:V$32,O;ad:A	O,M;T(M)(F*1),M;K	M,M;R	ae;t	C;I	G,C;R	ac;W	C,C;U	a6;ae:I	C,G;AD	af;W	C,C;U	a6;af:D	16(J),G;A(F)(G*1),G;AI$2,H;AJ	ag;AA$4,C;V	G,C;U	a6;ag:AA$5,C;V	G,C;U	a6;ah:V$16,O;ai:A	O,M;T(M)(F*1),M;K	M,M;R	ae;t	C;I	G,C;R	ah;W	C,C;U	a6

TEXT ·Fn8149(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,52a;D-4096(H),O;A	O,80(C);D	28(J),M;A(M)(F*1),M;K	M,M;R	a6
A	G,l1+12(FP)
A	O,64a;D	16(J),M;A(M)(F*1),J;D-4148(J),M;A	M,M;A(M)(F*1),M;I	M,$1;R	a1;D-4152(J),M;A	M,M;A(F)(M*1),M;K	M,M;R	a1;D-4100(J),M;A	M,M;T(F)(M*1),M;K	M,M;Y	a1;A	J,68a;V$-4168,J;B C,(d);A J,8a;N ·gcasmFwdFn8125(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;I	C,$-1;R	a0;B	G,C;A	52a,H;U	a7;a0:B	32(G),F;B	G,C
A	l1+12(FP),G
A	68a,J;A	52a,H;A	64a,O;a1:D-4156(J),M;A	M,M;A(M)(F*1),M;K	M,M;R	a2;D-4152(J),M;A	M,M;A(F)(M*1),M;K	M,M;Y	a3;a2:D	20(M),J;A	O,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13814(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a8;K	C,C;R	a4;B	32(F),C
A	l1+12(FP),G
A	52a,H;B	C,J;B	F,C;B	J,F;a3:V$8,G;A$2,(F)(G*1);U	a7;a4:B	F,C;A	64a,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,60a;D	28(C),J;q$-8,J
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;D	16(C),H;A	60a,O;A	O,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B$94489280513,M;B	M,(F)(H*1);K	O,O;Y	a5;A	C,56a;B	F,72a;D	20(C),J;B	G,C;A	64a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	56a,C
B	m+0(FP),G
B	72a,F;A	60a,O;a5:
A	l1+12(FP),J
D	8(J),H;A$262,(F)(H*1);A	J,J;A	C,(F)(J*1);D(C)(O*1),C;D	20(C),C;A	C,C;s$0,(F)(C*1);B	G,C;A	52a,H;U	a7;a6:B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;B	G,C;A	52a,H;a7:A	H,80(C)
c
a8:
c

TEXT ·Fn8180(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),H;A(H)(F*1),H;K	H,H;R	a8;D	16(J),H;A(H)(F*1),G;D-4128(G),H;A	H,H;A(H)(F*1),H;K	H,H;Y	a7;A	G,60a;D-4096(G),H;A	H,H;B	H,64a;A(H)(F*1),O;V$16,J;A	J,56a;D-4168(G),M;A	M,52a;K	O,O;R	a1;D-4104(G),O;A	O,O;T(O)(F*1),O;K	O,O;R	a3;A	M,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn8172(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;I	C,$-1;Y	a6;B	32(F),H;B	64a,O;A(O)(H*1),M;K	M,M;R	a0;B	F,C;A	60a,G;A	56a,J;A	52a,M;B	H,F;U	a3;a0:B	F,C;A	60a,G;A	56a,J;B	H,F;A	M,O;B	64a,H;A	52a,M;a1:D	4(O),S;T(S)(F*1),S;AI$6,S;AD	a2;A	O,S;A(F)(S*1),L;D-1(L),P;A	P,(F)(S*1);I	L,$1;R	a2;A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;A	60a,G;A	56a,J;B	64a,H;A	52a,M;a2:A$0,(F)(H*1);a3:D-4104(G),H;A	H,H;T(F)(H*1),O;K	O,O;Y	a4;B	H,64a;D-4112(G),J;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;B	64a,H;A$0,(F)(H*1);A	60a,G;A	56a,J;A	52a,M;a4:D-4144(G),H;A	H,H;T(F)(H*1),H;AI$1,H;AJ	a5;A	M,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn8172(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;B	32(F),F;A	60a,G;a5:D-4088(G),C;A	C,C;INCQ(F)(C*1);a6:
c
a7:W	J,J;A$9022530,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a9
c
a8:B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:
c
aa:
c

TEXT ·Fn8194(SB),$112-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,76a;D-32(O),H;A	H,80(C);D	16(J),M;D-16(O),S;A	S,84a;D	28(J),L;A	H,P;D-8(O),X;D-28(O),Z;D-16(O),f;A(M)(F*1),M;A	M,80a;B$0,(F)(S*1);A(L)(F*1),J;A	X,(F)(P*1);A	f,(F)(Z*1);A$8784366,G;A	H,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11538(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a4;I	C,$-1;Y	a5;B	32(F),H;A	80a,J;D-4128(J),M;A	M,M;A(H)(M*1),S;K	S,S;Y	a3;B	M,96a;D-4096(J),S;A	S,S;A(S)(H*1),L;K	L,L;Y	a1;D	4(L),P;T(P)(H*1),P;AI$6,P;AD	a0;A	L,P;A(P)(H*1),X;D-1(X),Z;A	Z,(H)(P*1);I	X,$1;R	a0;B	S,88a;B	F,C;A	L,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),H;B	C,F;A	80a,J;B	96a,M;B	88a,S;a0:A$0,(H)(S*1);a1:D-4104(J),S;A	S,S;T(H)(S*1),L;K	L,L;Y	a2;B	S,88a;V$-4112,J;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),C
I	40(C),$0;R	a4;B	32(C),H;B	88a,F;A$0,(H)(F*1);B	C,F;B	96a,M;a2:A(H)(M*1),J;A	76a,M;V$-8,M;B(H)(M*1),G;A	84a,M;A(H)(M*1),O;B	F,C;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn11225(SB);E 32a,C
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),G
A	l1+12(FP),J
D	8(J),H;A$4,(G)(H*1);A	J,J;E	C,C;B	C,(G)(J*1);U	a5;a3:B	F,C;W	J,J;A$9022530,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
c
a5:A	76a,C;A	C,80(F)
c

TEXT ·Fn8218(SB),$104-12
Q
B m+0(FP),C
E l0+8(FP),J
B	32(C),F;D	96(J),H;A(H)(F*1),G;A	G,76a;D	48(G),H;B$0,(F)(H*1);D	24(G),H;D	40(G),M;A	M,84a;A(M)(F*1),S;B(F)(H*1),H;B	H,88a;K	S,S;Y	a0;A	S,J;W	G,G;W	O,O;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn11225(SB);E 32a,C
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),F;A	76a,G
A	l0+8(FP),J
B	88a,H;A	84a,M;a0:D	68(G),O;A	O,72a;U	a2;a1:
c
a2:D	16(G),S;A(S)(F*1),L;K	L,L;Y	a5;D	4(L),P;A(P)(F*1),P;AI$6,P;AD	a4;A	L,X;A(F)(X*1),Z;D-1(Z),f;A	f,(F)(X*1);I	Z,$1;R	a4;A	S,80a;AI$7,P;AJ	a3;A	L,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),C
B	32(C),F;A	76a,G
A	l0+8(FP),J
B	88a,H;A	72a,O;A	84a,M;A	80a,S;U	a4;a3:A	L,J;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),F;A	76a,G
A	l0+8(FP),J
B	88a,H;A	72a,O;A	84a,M;A	80a,S;a4:A$0,(F)(S*1);a5:A(F)(M*1),S;K	S,S;Y	a7;A	S,J;A	O,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11240(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a1;B	32(F),H;K	C,C;Y	a6;B	F,C;A	76a,G
A	l0+8(FP),J
A	72a,O;A	84a,M;B	H,F;B	88a,H;U	a8;a6:B	F,C;A	76a,G
A	l0+8(FP),J
A	72a,O;A	84a,M;B	H,F;B	88a,H;a7:A	O,S;s$0,(F)(S*1);a8:AI$12,H;AJ	a9;A	O,S;T(F)(S*1),S;I	S,$46;R	a9;D	69(G),S;T(F)(S*1),S;K	S,S;Y	a2;I	S,$46;R	a9;D	70(G),S;T(F)(S*1),S;K	S,S;Y	a2;a9:D	88(J),G;T(F)(G*1),F;K	F,F;Y	aa;A	G,84a;V$80,J;B C,(d);A J,8a;N ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),C;A	84a,G;A$0,(C)(G*1);aa:
c

TEXT ·Fn8271(SB),$64-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
AQ	AL,(C);K	G,G;Y	a7;B	32(C),F;D	8(G),H;T(H)(F*1),H;I	H,$4;R	a0;A	G,H;B(H)(F*1),H;U	a1;a0:
A	J,l0+8(FP)
A	O,l2+16(FP)
A	G,J;B C,(d);A J,8a;N ·gcasmFwdFn8268(SB);B 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;B	·_consts+48(SB),H;A(F)(H*1),H;K	H,H;R	a5
A	l0+8(FP),J
A	l2+16(FP),O
B	C,H;B	G,C;a1:A	J,M;B(F)(M*1),M;k	M,H;y	a6;D	8(J),G;AA$4,H;D	9(O),M;T(F)(M*1),M;V(F)(G*1),H;K	M,M;Y	a2;A	O,G;A(F)(G*1),G;t(F)(G*1);a2:D	9(H),G;T(F)(G*1),G;K	G,G;Y	a4;A	O,G;A(F)(G*1),G;V$4,O;B(O)(F*1),O;D	4(H),M;B	O,(F)(M*1);A	H,H;A(F)(H*1),J;A	G,(F)(H*1);A	J,G;A(F)(G*1),H;D-1(H),O;A	O,(F)(G*1);I	H,$1;Y	a3;D	4(J),G;A(G)(F*1),G;K$-1008,G;R	a5;B C,(d);A J,8a;N ·gcasmFwdFn13207(SB)
B	m+0(FP),G
I	40(G),$0;R	a8
c
a3:B C,(d);A J,8a;N ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;R	a8
c
a4:A	O,C;B(F)(C*1),C;D	8(O),G;A(F)(G*1),G;D	8(H),J;A	G,(F)(J*1);A	H,G;B	C,(F)(G*1);a5:
c
a6:B	·_consts+656(SB),H;A(H)(F*1),J;A$8961318,G;W	O,O;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn11970(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a8
c
a7:W	J,J;A$8423851,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:
c
a9:
c

TEXT ·Fn8351(SB),$112-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),X;A	96(C),Z;A	X,f;r	Z,X;I	X,$65536;AC	a0;N Hp9(SB);U	ac;a0:
B	C,m+0(FP)
B	32(C),X;D-32(f),Z;A	Z,80(C);D	28(J),Z;A(Z)(X*1),Z;K	Z,Z;R	a1;D	16(J),Z;A(Z)(X*1),f;D-88(f),F;A	F,F;A(F)(X*1),J;K	J,J;Y	a4
A	G,l1+12(FP)
A	f,88a;D-84(f),J;A	J,J;A(J)(X*1),J;K	J,J;AZ	a7;A	Z,92a;B	F,96a;D(J)(J*4),H;AA$3,H;D	1(J),O;U	a6;a1:B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
c
a3:V$32,80(G)
c
a4:D	8(G),F;A$2,(X)(F*1);B	C,G;U	a3;a5:A	84a,H;V$-40,H;B	G,C
A	l1+12(FP),G
B	96a,F;A	88a,f;A	Z,O;A	92a,Z;a6:A(X)(F*1),M;V	H,M;A	M,M;A(M)(X*1),J;D	64(J),M;A(M)(X*1),M;V$4,M;l	X,M;E(M),M;B	64(C),S;k	S,M;y	ab;B	56(C),S;z$4,M;B(S)(M*1),L;B	8(S)(M*1),M;B	Ty3(SB),S;k	L,S;R	aa;A	H,84a;A	O,80a;B(M),G;B	M,F;j$-40;N	G;j$40
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),X;K	C,C;Y	a9;A	80a,Z;AK	Z;K	Z,Z;AG	a5;B	G,C
A	l1+12(FP),G
A	92a,Z;A	88a,f;a7:D-60(f),F;A	F,F;A(F)(X*1),J;K	J,J;Y	a8;D-68(f),F;A	F,F;T(X)(F*1),F;I	F,$1;R	a8;A(X)(Z*1),G;D-36(f),F;A	F,F;A(F)(X*1),O;W	H,H;A	H,M;A	H,S;A	H,L;A	H,P;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;A S,28a;A L,32a;A P,36a;N ·Fn12023(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),X;B	F,C
A	l1+12(FP),G
A	88a,f;a8:D-68(f),F;A	F,F;s$0,(X)(F*1);U	a4;a9:
A	l1+12(FP),C
V$8,C;A$3,(X)(C*1);U	a3;aa:B	L,C;B	S,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:U	ac

TEXT ·Fn8596(SB),$112-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),S;A	S,68a;D-16(S),L;A	L,80(C);D	28(J),P;A(P)(F*1),P;I	P,$1;R	a5;D	56(J),P;T(P)(F*1),P;D	48(J),X;I	P,$10;R	a0;A	X,P;A(P)(F*1),X;V$8,X;a0:D	8(X),P;T(P)(F*1),Z;I	Z,$7;Y	a1;A$9,G;A$1,F;A$6,J;U	a6;a1:
A	G,l1+12(FP)
A	L,76a;A	X,80a;A	X,H;A(H)(F*1),J;A	J,O;A(O)(F*1),M;I	M,$2;AD	a3;A	P,84a;B	H,96a;A	J,72a;B	O,88a;B C,(d);A J,8a;N ·gcasmFwdFn13279(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;A	84a,S;A$775,(F)(S*1);B	96a,L;A	C,(F)(L*1);A	72a,L;V$4,L;T(L)(F*1),L;AI$6,L;AJ	a2;B	G,C;A	68a,S;U	a3;a2:B	88a,L;AK(F)(L*1);T(S)(F*1),S;I	S,$7;R	a4;B	G,C;A	68a,S;a3:D-8(S),G;A	G,84a;A$23313120,(F)(G*1);B C,(d);N ·gcasmFwdFn5987(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;A	68a,H;V$-4,H;A	C,(F)(H*1);A	84a,H;B(F)(H*1),H;A	76a,J;A	J,O;B	H,(F)(O*1);B	G,C;A	80a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn8595(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;B	32(F),C
A	l1+12(FP),G
V$8,G;A$3,(C)(G*1);U	a7;a4:B	G,C;A$9,G;A$1,F;A$6,J;A	80a,X;U	a6;a5:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a8;A$1,G;W	F,F;W	J,J;W	X,X;a6:W	O,O;A	J,H;A	X,M;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a8;a7:A	68a,C;A	C,80(F)
c
a8:
c

TEXT ·Fn8695(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),H;A(F)(H*1),H;I	H,$1;R	a3
A	G,l1+12(FP)
D	56(J),H;T(H)(F*1),H;V$48,J;I	H,$6;R	a0;A	J,H;A(H)(F*1),H;U	a1;a0:A	J,68a;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a5;K	C,C;Y	a2;B	32(F),H
A	l1+12(FP),G
B	H,F;A	C,H
B	m+0(FP),C
a1:B	·_consts+664(SB),M;A(M)(F*1),M;K	M,M;R	ab;U	a6;a2:B	F,C;A$9,G;A$1,F;A$4,J;A	68a,H;U	a4;a3:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;A$1,G;W	F,F;W	J,J;W	H,H;a4:W	O,O;A	H,M;A	J,H;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a5
c
a5:
c
a6:W	F,F;a7:A	F,72a;A	H,J;A	F,G;A$512,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11945(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a5;K	C,C;Y	aa;B	32(F),H;A	C,O;A(O)(H*1),O;D	4(C),M;A(M)(H*1),M;D	8(C),S;A(S)(H*1),S
A	l1+12(FP),J
D	8(J),L;A	S,(H)(L*1);D	4(J),P;A	M,(H)(P*1);A	J,M;A	O,(H)(M*1);K$65280,S;Y	a9;D	4(O),M;A(M)(H*1),M;A	M,S;q$15,M;q$128,S;I	M,$8;A$0,M;u	S,M;K	M,M;R	a8;A	O,O;t(H)(O*1);U	a9;a8:A	L,76a;B	F,C;B C,(d);A J,8a;N ·gcasmFwdFn13807(SB)
B	m+0(FP),C
I	40(C),$0;R	a5;B	32(C),H;B	C,F
A	l1+12(FP),J
A	76a,L;a9:T(H)(L*1),H;I	H,$11;R	aa;B	F,C;A	72a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn12019(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a5;aa:
c
ab:D	12(M),S;A(S)(F*1),S;K	S,S;Y	ac;D	12(S),L;A	S,S;T(F)(S*1),S;A(L)(F*1),L;I	S,$1;R	ae;K	L,L;R	ad;ac:V$32,M;A(M)(F*1),M;K	M,M;R	ab;U	a6;ad:A	L,F;U	a7;ae:A	L,F;U	a7

TEXT ·Fn8704(SB),$120-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),O;A	O,92a;D-16(O),M;A	M,80(C);D	28(J),S;A(F)(S*1),S;I	S,$1;R	aa
A	G,l1+12(FP)
D	56(J),S;T(F)(S*1),S;V$48,J;I	S,$4;R	a0;A	J,S;B(S)(F*1),S;D-8(O),L;B	S,(F)(L*1);U	a1;a0:A	M,76a;A	J,72a;D-8(O),G;A$1,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11526(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ad;K	C,C;Y	a9;B	32(F),M;A	92a,L;D-8(L),P;B(P)(M*1),S;B	F,C
A	l1+12(FP),G
A	L,O;B	M,F;A	76a,M;a1:B$4294967296,L;k	S,L;AJ	a8;B	S,104a;A	80(C),M;D-16(M),L;A	L,80(C);A	L,L;D-8(M),P;B$0,(F)(P*1);A	S,X;B	X,(F)(L*1);A	80(C),J;D-112(J),X;A	X,80a;A	X,80(C);D-16(J),Z;D-24(J),f;D-40(J),H;D-48(J),X;D-8(J),O;B$0,(F)(O*1);D-32(J),S;B$0,(F)(S*1);B$0,(F)(Z*1);B$0,(F)(f*1);B$0,(F)(H*1);B$0,(F)(X*1);AH$0,(F)(O*1);B	·_consts+672(SB),X;A(F)(X*1),X;A	X,(F)(S*1);A(F)(P*1),S;I	S,$999999999;y	a2;A$28,S;U	a7;a2:A	M,88a;A	J,84a;B(F)(L*1),L;Af	L,L;AC	a3;W	L,L;U	a6;a3:A	f,100a;A	S,68a;D-92(J),O;D-92(J),H;A	H,96a;A$0,(F)(H*1);A	80a,J;B	L,G;B C,(d);A J,8a;B G,16a;A O,24a;N ·gcasmFwdFn37734(SB)
B	m+0(FP),C
B	32(C),F;A	84a,J;D-104(J),H;B(H)(F*1),H;B	H,M;q$1,H;B	H,S;Ah	H;XORQ	H,M;Af	M,M;AY	R8B;T	R8B,M;A	96a,L;AE(F)(L*1),M;K	M,M;Y	a4;A	100a,f;B$-1,L;U	a6;a4:Af	H,H;AC	a5;A	100a,f;B$-1,L;U	a6;a5:A	80a,M;A	M,M;B(M)(F*1),M;A	68a,L;A	L,L;l	M,L;k	M,L;SETHI	R8B;T	R8B,M;SUBQ	S,M;B	M,S;q$1,M;Ah	M;XORQ	M,S;Af	M,M;B$-1,M;CMOVQLT	M,L;Af	S,S;CMOVQNE	M,L;A	100a,f;a6:B	L,(F)(f*1);D-48(J),F;D-88(J),G;D-52(J),H;A	F,J;A$1,O;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn37752(SB);E 24a,C
B	m+0(FP),F
B	32(F),M;A	84a,S;V$-80,S;g(M)(S*1),S;AE	C,S;g	S,S;K	S,S;A$0,S;A$58,L;u	L,S;B	F,C
A	l1+12(FP),G
B	M,F;A	88a,M;a7:A	M,80(C);D	8(G),J;A$4,(F)(J*1);A	G,G;K	S,S;A$0,J;B	104a,H;u	H,J;A	J,J;B	J,(F)(G*1);U	ac;a8:A	M,H;A$-1,(F)(H*1);A$1,J;A$8446915,G;A	M,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;R	ad;B	F,C;U	ac;a9:B	F,C;A$9,G;A$1,F;A	72a,J;U	ab;aa:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	ad;A$1,G;W	F,F;W	J,J;ab:W	O,O;A	O,H;A	J,M;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	ad;B	F,C;ac:A	92a,G;A	G,80(C)
c
ad:
c

TEXT ·Fn8729(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,64a;D-16(H),O;A	O,80(C);D	28(J),M;A(F)(M*1),M;I	M,$1;R	a6
A	G,l1+12(FP)
A	O,72a;D	56(J),M;T(F)(M*1),M;V$48,J;I	M,$6;R	a0;A	J,M;A(M)(F*1),F;U	a1;a0:A	J,68a;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;K	C,C;Y	a5;A	64a,H;A	C,F
B	m+0(FP),C
a1:D-4(H),G;A	F,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn13418(SB);B 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;B	32(F),H
A	l1+12(FP),M
D	8(M),S;A$4,(H)(S*1);A	M,M;B	C,(H)(M*1);A	64a,M;D-4(M),S;A(S)(H*1),L;K	L,L;Y	a8;A	S,76a;A	72a,O;A	O,M;A	L,(H)(M*1);B	F,C;A$2,J;A$9204975,G;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13870(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),G;A	76a,F;A(F)(G*1),J;D	4(J),F;A(F)(G*1),F;AI$6,F;AJ	a2;B	C,F;A	64a,M;U	a8;a2:A	J,H;A(H)(G*1),O;D-1(O),M;A	M,(G)(H*1);I	O,$1;Y	a3;B	C,F;A	64a,M;U	a8;a3:AI$7,F;AJ	a4;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB)
B	m+0(FP),F
A	64a,M;U	a8;a4:B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a9;B	G,F;A	64a,M;U	a8;a5:B	F,C;A$9,G;A$1,F;A$4,J;A	68a,H;U	a7;a6:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;A$1,G;W	F,F;W	J,J;W	H,H;a7:W	O,O;A	H,M;A	J,H;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a9;A	64a,M;a8:A	M,80(F)
c
a9:
c

TEXT ·Fn9006(SB),$64-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,40a;D-16(H),O;A	O,80(C);D-4(H),O;A	O,52a;A	G,(F)(O*1);B	·_consts+680(SB),M;A(F)(M*1),M;K	M,M;R	a0;A$9358253,J;A$14,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),F
A	l0+8(FP),J
A	40a,H;A	52a,O;a0:K	J,J;AT	a2;W	G,G;U	a5;a1:
c
a2:l	·_consts+680(SB),F;I(F),$0;R	a3;A$9782703,J;A$6,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a1;B	F,C;A	40a,H;a3:A	H,80(C)
c
a4:A	O,J;A	52a,O;A	H,G;A	40a,H;a5:A(F)(O*1),M;D	4(M),S;A	S,(F)(O*1);A	M,M;A(F)(M*1),M;K	M,M;Y	a6;A	M,S;T(F)(S*1),S;K	S,S;R	a7;a6:A$9718121,M;a7:A	M,48a;A	G,44a;B	·_consts+680(SB),S;A(F)(S*1),F;K	F,F;R	a8;A$9339112,J;A$4,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a1;A	48a,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	48a,J;A	C,G
B	m+0(FP),C
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a1;A$9339153,J;A$5,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),F;U	aa;a8:A	M,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	48a,J;A	C,G
B	m+0(FP),C
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a1
A	l0+8(FP),F
D-1(F),H;A	44a,O;I	O,H;AC	a9;A$9611024,J;A$4,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),F;U	aa;a9:A$9843598,J;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn10962(SB);E 16a,C
B	m+0(FP),C
I	40(C),$0;R	a1;B	32(C),F;aa:A	44a,H;t	H
A	l0+8(FP),O
I	O,H;R	a4;A	40a,H;U	a2

TEXT ·Fn902(SB),$72-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),G;A	80(C),F;A	F,48a;D-16(F),J;A	J,80(C);B	·_consts+40(SB),J;t(G)(J*1);V$-8,F;A	F,60a;B$0,(G)(F*1);B C,(d);N ·gcasmFwdFn9457(SB);E 8a,C
B	m+0(FP),G
I	40(G),$0;R	a9;B	32(G),F;A	48a,J;D-12(J),H;A	H,56a;A	C,(F)(H*1);D-8(J),F;D-12(J),O;B	G,C;A	F,J
A	l2+16(FP),G
B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn9452(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),G;A	56a,F;A(F)(G*1),J;B C,(d);A J,8a;N ·gcasmFwdFn9459(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;B	32(C),F;B	·_consts+40(SB),H;AK(F)(H*1);B	·_consts+48(SB),H;A(F)(H*1),H;A	60a,O;A(O)(F*1),J;K	H,H;Y	a3;K	J,J;R	a0;W	G,G;U	ab;a0:D	4(J),G;T(G)(F*1),G;AI$6,G;AJ	a1;W	G,G;U	ab;a1:A	J,G;A(G)(F*1),H;D-1(H),O;A	O,(F)(G*1);I	H,$1;R	a2;W	G,G;U	a8;a2:W	G,G;U	ab;a3:K	J,J;R	a4;W	G,G;U	ab;a4:D	16(J),H;A(H)(F*1),G;V$20,J;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11472(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;B	32(F),G
A	l0+8(FP),H
A	H,H;A	C,(G)(H*1);K	C,C;R	a5;B	F,C;W	G,G;U	ab;a5:A	60a,H;A(H)(G*1),H;D	16(H),O;A(O)(G*1),O
A	l1+12(FP),M
A	M,M;A	O,(G)(M*1);D	4(H),O;T(O)(G*1),O;AI$6,O;AJ	a6;B	F,C;A$1,G;U	ab;a6:A	H,O;A(O)(G*1),M;D-1(M),S;A	S,(G)(O*1);I	M,$1;Y	a7;B	F,C;A$1,G;U	ab;a7:B	F,C;A	H,J;A$1,G;a8:A	G,52a;B C,(d);A J,8a;N ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:W	C,C
A C,r0+24(FP)
c
aa:B	G,C;A	52a,G;ab:A	48a,F;A	F,80(C);A	G,C
A C,r0+24(FP)
c

TEXT ·Fn9024(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),H;A(H)(F*1),H;I	H,$2;AJ	a9
A	G,l1+12(FP)
K	H,H;R	a0;A$9154951,H;U	a3;a0:D	56(J),H;T(F)(H*1),H;V$48,J;I	H,$6;R	a1;A	J,H;A(H)(F*1),H;U	a2;a1:A	J,68a;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ab;K	C,C;Y	a8;B	32(F),H
A	l1+12(FP),G
B	H,F;A	C,H
B	m+0(FP),C
a2:D	16(H),M;A(F)(M*1),M;I	M,$1;R	a7;V$20,H;a3:A	H,H;T(F)(H*1),F;D-97(F),H;E	H,M;A	G,J;B	M,G;A$1,S;AA	G,S;K$2502657,S;Y	a4;I	H,$21;SETLS	SIB;T	SIB,H;U	a5;a4:W	H,H;a5:K	H,H;R	a6;A$1,J;A$9583418,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;R	ab
c
a6:v	DL,J;B C,(d);A J,8a;N ·gcasmFwdFn9009(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ab;B	32(G),G
A	l1+12(FP),F
A	F,J;A	C,(G)(J*1);V$4,C;A(C)(G*1),C;V$8,F;K$64,C;A$262,C;A$6,J;u	J,C;A	C,(G)(F*1)
c
a7:A$1,J;A$8660953,G;W	O,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;R	ab
c
a8:B	F,C;A$9,G;A$1,F;A$4,J;A	68a,H;U	aa;a9:W	J,J;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;A$1,G;W	F,F;W	J,J;W	H,H;aa:W	O,O;A	H,M;A	J,H;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	ab
c
ab:
c

TEXT ·Fn9044(SB),$80-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),M;D	32(J),S;T(S)(M*1),S;I	S,$1;R	ab;D	40(J),S;A(S)(M*1),L;K	L,L;Y	ab
A	J,l0+8(FP)
A	G,l1+12(FP)
A	S,68a;A	L,L;D	44(J),P;A(P)(M*1),P;A(L)(M*1),L;A	L,64a;K	P,P;AZ	a0;D	16(L),X;T(X)(M*1),X;AI$0,X;AJ	a0;A	L,X;A(X)(M*1),X;V$20,X;l	X,M;E(M),M;B	64(C),X;k	X,M;y	af;B	56(C),X;z$4,M;B(X)(M*1),Z;B	8(X)(M*1),F;B	Ty4(SB),M;k	Z,M;R	ae;A	P,60a;B(F),M;A	G,O;A	J,H;A	L,J;A	P,G;j$-32;N	M;j$32
B	m+0(FP),M
I	40(M),$0;R	ac;B	32(M),F;K	C,C;A$0,C;A$-1,S;u	S,C
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,S;A	64a,L;A	60a,P;B	F,M;A	C,F
B	m+0(FP),C
U	a1;a0:D	8(L),F;A$3,(M)(F*1);A$-1,F;a1:K	F,F;Y	a5;K	L,L;R	a2;A$3,F;U	a3;a2:D	8(L),F;A(M)(F*1),F;a3:I	F,$5;Y	a4;K	L,L;U	a8;a4:A	G,O;A	J,H;A	L,J;A	P,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn11105(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),H;K	C,C;R	a7
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,S;B	H,M;a5:D	34(J),F;s$0,(M)(F*1);D	4(J),F;A	G,(M)(F*1);D	36(J),F;A(F)(M*1),F;K	F,F;Y	a6;q$65,G;I	G,$1;R	a6;A	F,G;A(M)(G*1),G;K	G,G;Y	a6;A(M)(S*1),G;V$8,G;s$1,(M)(G*1);a6:W	C,C
A C,r0+16(FP)
c
a7:A	64a,S;K	S,S;B	F,C;A	S,L;B	H,M;a8:R	a9;A$3,F;U	aa;a9:D	8(L),F;A(M)(F*1),F;aa:B	·_consts+696(SB),H;A(M)(H*1),J;A	F,O;A$8778240,G;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn11970(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ac;A$-1,C
A C,r0+16(FP)
c
ab:B	·_consts+688(SB),F;A(F)(M*1),J;A$8667581,G;W	O,O;B C,(d);A J,8a;A G,12a;B O,16a;N ·gcasmFwdFn11970(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	ad;ac:W	C,C
A C,r0+16(FP)
c
ad:A$-1,C
A C,r0+16(FP)
c
ae:B	Z,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);af:N	Tbnd(SB);AP	C,C

TEXT ·Fn9172(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),F;A	96(C),H;A	F,O;r	H,F;I	F,$65536;AC	a0;N Hp9(SB);U	ag;a0:
B	C,m+0(FP)
B	32(C),F;D-32(O),H;A	H,80(C);D	28(J),H;A(F)(H*1),H;I	H,$2;R	aa
A	G,l1+12(FP)
D	56(J),H;T(H)(F*1),H;D	48(J),O;I	H,$6;R	a1;A	O,H;A(H)(F*1),H;U	a3;a1:
A	J,l0+8(FP)
A	O,76a;A	O,J;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ad;K	C,C;R	a2;A$1,C;A	76a,G;U	a9;a2:B	32(F),H
A	l1+12(FP),G
A	l0+8(FP),J
B	H,F;A	C,H
B	m+0(FP),C
a3:A	H,64a;D	72(J),O;T(O)(F*1),O;V$64,J;I	O,$6;R	a4;A	J,O;A(F)(O*1),F;U	a5;a4:A	J,72a;A$2,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ad;K	C,C;Y	a8;A	C,F
B	m+0(FP),C
a5:A	F,68a;A	F,J;A$23613164,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn9169(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ad;B	32(F),H;K	C,C;R	a6
A	l1+12(FP),C
V$8,C;A$2,(H)(C*1);U	ac;a6:D	8(C),O;A(O)(H*1),O;K	O,O;R	a7
A	l1+12(FP),C
V$8,C;A$3,(H)(C*1);U	ac;a7:B	64(F),H;E	O,O;k	H,O;y	af;B	56(F),H;z$4,O;B(H)(O*1),C;B	8(H)(O*1),H;B	Ty6(SB),J;k	C,J;R	ae;B(H),O;B	F,C;A	64a,J;A	68a,G;B	H,F;j$-32;N	O;j$32
B	m+0(FP),H
I	40(H),$0;R	ad;B	32(H),G
A	l1+12(FP),F
V$8,F;K	C,C;A$2,C;A$3,J;u	J,C;A	C,(G)(F*1);B	H,F;U	ac;a8:A$2,C;A	72a,G;a9:A$9,J;A$4,H;U	ab;aa:A$2,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	ad;B	C,F;A$1,J;W	C,C;W	H,H;W	G,G;ab:W	O,O;A	G,M;A	C,G;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	ad;ac:V$32,80(F)
c
ad:
c
ae:B	Ty1(SB),G;N	Tsig(SB);af:N	Tbnd(SB);ag:U	ag

TEXT ·Fn9275(SB),$96-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),M;A(M)(F*1),M;D-3(M),S;I	S,$-3;y	a9
A	G,l1+12(FP)
D	56(J),S;T(S)(F*1),S;D	48(J),L;I	S,$6;R	a0;A	L,S;A(S)(F*1),S;U	a2;a0:
A	J,l0+8(FP)
A	M,68a;A	L,80a;A	L,J;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ab;K	C,C;R	a1;A$1,C;A	80a,G;U	a5;a1:B	32(F),M
A	l1+12(FP),G
A	l0+8(FP),J
B	M,F;A	C,S
B	m+0(FP),C
A	68a,M;a2:D	16(S),L;A(L)(F*1),L;I	M,$1;R	a3;W	M,M;W	F,F;U	a8;a3:D	72(J),M;T(M)(F*1),M;V$64,J;I	M,$6;R	a4;A	J,M;A(F)(M*1),M;U	a7;a4:A	S,76a;A	L,84a;A	J,72a;A$2,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ab;K	C,C;R	a6;A$2,C;A	72a,G;a5:A$9,J;A$4,H;U	aa;a6:B	32(F),M
A	l1+12(FP),G
A	76a,S;A	84a,L;B	M,F;A	C,M
B	m+0(FP),C
a7:D	16(M),P;A(P)(F*1),F;V$20,M;a8:D	20(S),J;A	L,G;A	M,O;A	F,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn9274(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ab;B	32(F),G
A	l1+12(FP),F
A	F,J;A	C,(G)(J*1);V$4,C;A(C)(G*1),C;V$8,F;K$64,C;A$262,C;A$6,J;u	J,C;A	C,(G)(F*1)
c
a9:A$1,J;A$2,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;B	C,F;A$1,J;W	C,C;W	H,H;W	G,G;aa:W	O,O;A	G,M;A	C,G;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	ab
c
ab:
c

TEXT ·Fn9363(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;A	80(C),H;A	H,64a;D-16(H),M;A	M,80(C);D	28(J),M;A(F)(M*1),M;I	M,$2;R	a8
A	G,l1+12(FP)
D	56(J),M;T(M)(F*1),M;D	48(J),S;I	M,$4;R	a0;A	S,O;B(F)(O*1),O;D-8(H),M;B	O,(F)(M*1);U	a1;a0:
A	J,l0+8(FP)
A	S,76a;D-8(H),G;A	S,J;A$1,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11526(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ab;K	C,C;Y	a6;B	32(F),H;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
B	H,F;A	64a,H;a1:D	72(J),O;T(O)(F*1),O;V$64,J;I	O,$6;R	a2;A	J,O;A(F)(O*1),O;U	a3;a2:A	J,72a;A$2,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ab;K	C,C;Y	a5;B	32(F),H
A	l1+12(FP),G
B	H,F;A	C,O
B	m+0(FP),C
A	64a,H;a3:B	·_consts+704(SB),M;T(M)(F*1),M;K	M,M;R	a4;A	O,68a;B	·_consts+712(SB),H;A(H)(F*1),J;W	G,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn14009(SB)
B	m+0(FP),C
B	32(C),F;l	·_consts+704(SB),F;s$1,(F);A	68a,O;a4:A	O,J;B C,(d);A J,8a;N ·gcasmFwdFn11025(SB)
B	m+0(FP),G
I	40(G),$0;R	ab;B	32(G),C
A	l1+12(FP),F
V$8,F;A$3,(C)(F*1);U	aa;a5:A	72a,C;A$2,G;A$4,J;U	a7;a6:A	76a,C;A$1,G;W	J,J;a7:A$9,H;U	a9;a8:A$2,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	ab;B	C,F;A$1,H;W	G,G;W	J,J;W	C,C;a9:W	O,O;A	C,M;B	F,C;A	J,F;A	H,J;A	F,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	ab;B	F,G;aa:A	64a,C;A	C,80(G)
c
ab:
c

TEXT ·Fn9500(SB),$80-20
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),J;A	96(C),F;A	J,H;r	F,H;I	H,$65536;AC	a0;N Hp9(SB);U	a6;a0:
B	C,m+0(FP)
A	J,56a;B	32(C),F;B	F,64a;D-384(J),F;A	F,80(C);V$-376,J;A	J,60a;W	G,G;A$376,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB);B	64a,F;l	·_consts+720(SB),F;E(F),F
B	m+0(FP),C
B	64(C),H;k	H,F;y	a5;B	56(C),H;z$4,F;B(H)(F*1),M;B	8(H)(F*1),F;B	Ty8(SB),J;k	M,J;R	a4;B(F),H;A$8402691,J;A$16,G;A$1,O;j$-32;N	H;j$32
B	m+0(FP),H
I	40(H),$0;R	a1;B	32(H),F;A	56a,M;D-16(M),S;A$0,(F)(S*1);D-96(M),S;A$23768808,(F)(S*1);V$-372,M;A	C,(F)(M*1);B	H,C;A	60a,J;W	G,G;A$536879136,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn11597(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	a1;B	32(F),H;B	H,64a;B	·_consts+728(SB),M;A	C,(H)(M*1);D	292(C),M;A$7366,(H)(M*1);D	280(C),M;A$28080744,(H)(M*1);B	F,C;A$28080744,J;A$23768808,G;A$104,O;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);B	·_consts+736(SB),F;B	64a,H;A$7367,(H)(F*1);B	·_consts+744(SB),F;A$7368,(H)(F*1);B	·_consts+752(SB),F;A$24,(H)(F*1);B	·_consts+760(SB),F;A$207,(H)(F*1);B	·_consts+768(SB),F;A$0,(H)(F*1)
B	m+0(FP),C
A$8779536,J;A$28080848,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11015(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:W	C,C
A C,r0+16(FP)
c
a2:I	C,$-1;R	a3;B	32(F),G;l	·_consts+776(SB),G;B$10000,(G);a3:A	56a,G;A	G,80(F);W	C,C
A C,r0+16(FP)
c
a4:B	M,C;B	Ty1(SB),G;N	Tsig(SB);a5:N	Tbnd(SB);a6:U	a6

TEXT ·Fn9581(SB),$80-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
B	32(C),F;D	28(J),H;A(F)(H*1),H;K	H,H;R	a7;D	16(J),H;A(H)(F*1),H;D	40(H),M;T(F)(M*1),M;K	M,M;Y	a6;V$32,H;I	M,$10;R	a0;A	H,O;A(O)(F*1),H;V$8,H;a0:A	H,H;B(F)(H*1),H;k	H,$255;AT	a5;D-260(H),O;I	O,$151;AF	a1;B	·_consts+792(SB),O;D(O)(H*4),H;D-1040(H),H;A	H,H;A(H)(F*1),H;U	a2;a1:W	H,H;a2:K	H,H;Y	a4
A	G,l1+12(FP)
A	H,52a;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,60a;D	28(C),J;q$-8,J
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn11462(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;D	16(C),H;A	60a,O;A	O,(F)(H*1);D	8(C),H;B$0,(F)(H*1);A	C,H;B$94489280513,M;B	M,(F)(H*1);K	O,O;Y	a3;A	C,56a;B	F,64a;D	20(C),J;B	G,C;A	52a,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	56a,C;B	64a,F;A	60a,O;a3:
A	l1+12(FP),G
D	8(G),J;A$262,(F)(J*1);A	G,G;A	C,(F)(G*1);D(C)(O*1),C;D	20(C),C;A	C,C;s$0,(F)(C*1)
c
a4:D	8(G),C;A$1,(F)(C*1)
c
a5:T	SIB,C;B	·_consts+784(SB),J;D(J)(C*4),C;A	C,C;A(C)(F*1),C;D	8(G),J;A$6,(F)(J*1);A	G,G;A	C,(F)(G*1)
c
a6:W	J,J;A$8726495,G;A	J,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a8
c
a7:B C,(d);N ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:
c
a9:
c

TEXT ·Fn9606(SB),$88-16
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
A	80(C),H;A	96(C),O;A	H,M;r	O,H;I	H,$65536;AC	a0;N Hp9(SB);U	ac;a0:
B	C,m+0(FP)
A	M,76a;B	32(C),H;D-16(M),O;A	O,80(C);D	28(J),S;A(H)(S*1),S;I	S,$1;R	a6
A	G,l1+12(FP)
A	O,72a;D	56(J),S;T(S)(H*1),S;D	48(J),L;I	S,$6;R	a1;A	L,S;A(S)(H*1),S;K	S,S;R	a3;A$1,S;U	a4;a1:I	S,$1;R	a2;A$1,S;U	a4;a2:
A	J,l0+8(FP)
A	L,68a;A	L,J;A$1,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11520(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;K	C,C;Y	a5;B	32(F),H
A	l1+12(FP),G
A	l0+8(FP),J
A	72a,O;A	76a,M;A	C,S;B	F,C;a3:A	O,L;A	S,(H)(L*1);V$4,S;T(S)(H*1),S;K$64,S;A$262,S;A$6,L;u	L,S;a4:D-8(M),L;A	S,(H)(L*1);D	16(J),S;A(S)(H*1),J;D	20(J),S;A(S)(H*1),S;V$12,S;l	S,H;E(H),H;B	64(C),S;k	S,H;y	ab;B	56(C),S;z$4,H;B(S)(H*1),L;B	8(S)(H*1),F;B	Ty3(SB),H;k	L,H;R	aa;B(F),G;j$-32;N	G;j$32
B	m+0(FP),G
I	40(G),$0;R	a9;K	C,C;Y	a8;B	32(G),F
A	l1+12(FP),H
D	8(H),O;A$776,(F)(O*1);A	H,H;A	C,(F)(H*1);D-4(C),H;A	H,H;A(H)(F*1),J;B	G,C;A	72a,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn9678(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	a9;B	F,G;U	a8;a5:B	F,C;A$9,G;A$1,F;A$5,J;A	68a,H;U	a7;a6:A$1,J;A	J,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn11502(SB)
B	m+0(FP),C
I	40(C),$0;R	a9;A$1,G;W	F,F;W	J,J;W	H,H;a7:W	O,O;A	H,M;A	J,H;A	G,J;A	F,G;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a9;B	F,G;a8:A	76a,C;A	C,80(G)
c
a9:
c
aa:B	L,C;B	H,J;B	Ty1(SB),G;N	Tsig(SB);ab:N	Tbnd(SB);ac:U	ac

TEXT ·Fn9808(SB),$72-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
A	80(C),H;A	96(C),M;A	H,S;r	M,H;B	32(C),M;I	H,$65536;AZ	ae;D-16(S),H;A	H,80(C);K	J,J;Y	ad;K	G,G;AR	SIB;T	SIB,H;K	O,O;AY	R10B;T	R10B,L;I	H,L;Y	ac;B	·_consts+800(SB),H;A(H)(M*1),H;K	H,H;R	a0;W	H,H;U	a4;a0:B	·_consts+808(SB),H;A(H)(M*1),H;K	H,H;R	a1;W	H,H;U	a4;a1:B	·_consts+816(SB),H;A(H)(M*1),H;K	H,H;R	a2;W	H,H;U	a4;a2:B	·_consts+824(SB),H;A(H)(M*1),H;K	H,H;R	a3;W	H,H;U	a4;a3:B	·_consts+832(SB),H;A(M)(H*1),H;K	H,H;AY	SIB;T	SIB,H;a4:I	H,$1;R	ab;K	G,G;Y	ah;D	16(J),H;A(H)(M*1),H;K	H,H;Y	a5;A$1,H;U	a7;a5:D	24(J),H;A(H)(M*1),H;K	H,H;Y	a6;A$1,H;U	a7;a6:D	28(J),H;A(H)(M*1),H;K	H,H;AY	SIB;T	SIB,H;a7:K	H,H;Y	aa;K	O,O;Y	a9;I	O,G;y	a8;A	G,F;U	as;a8:A$1,F;U	aq;a9:W	F,F;U	aq;aa:A$12,G;U	ag;ab:A$10,G;U	ag;ac:A$2,G;U	ag;ad:A$2,G;U	ag;ae:N Hp9(SB);af:AP	C,C;U	af;ag:A	S,80(C);A	G,C
A C,r0+24(FP)
c
ah:
B	C,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	O,l2+16(FP)
A	S,60a;D	76(J),H;A(H)(M*1),L;I	L,$1;R	ai;D	8(J),L;A(M)(L*1),L;D	12(J),P;A(P)(M*1),P;I	P,L;Y	ai;B	·_consts+832(SB),P;l	P,M;E(M),M;B	64(C),P;k	P,M;y	ap;B	56(C),P;z$4,M;B(P)(M*1),X;B	8(P)(M*1),F;B	Ty7(SB),M;k	X,M;R	ao;A	H,56a;B(F),H;A$23633176,J;A	L,G;j$-32;N	H;j$32
B	m+0(FP),C
I	40(C),$0;R	am;B	32(C),M
A	l1+12(FP),G
A	l0+8(FP),J
A	56a,H
A	l2+16(FP),O
A	60a,S;ai:D	8(J),F;B$0,(M)(F*1);K	G,G;R	aj;W	G,G;U	ag;aj:A(M)(H*1),F;K	F,F;R	al;A$23633176,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn9771(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	am;K	C,C;Y	ak;A	60a,S;A	C,G;B	F,C;U	ag;ak:B	32(F),M;B	F,C
A	l1+12(FP),G
A	l0+8(FP),J
A	l2+16(FP),O
A	60a,S;al:D-4(S),F;A	O,(M)(F*1);D-8(S),F;A	G,(M)(F*1);V$8,J;D-8(S),G;A$23633176,O;B C,(d);A J,8a;A G,12a;A O,16a;N ·gcasmFwdFn9741(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	an;am:W	C,C
A C,r0+24(FP)
c
an:K	C,C;A$3,G;A$0,J;u	J,G;B	F,C;A	60a,S;U	ag;ao:B	X,C;B	M,J;B	Ty1(SB),G;N	Tsig(SB);ap:N	Tbnd(SB);aq:K	F,F;R	ah;A$1,G;U	ag;ar:A	H,O;A	L,G;as:A	G,H;T(H)(M*1),H;D-33(H),L;I	L,$26;AG	ax;I	L,$3;AG	at;I	H,$33;Y	az;I	H,$36;Y	az;U	b5;at:I	H,$37;R	aw;A	O,H;r	G,O;I	O,$3;AZ	b3;D	1(G),L;T(L)(M*1),L;D-48(L),P;I	P,$9;y	au;D-65(L),P;I	P,$5;y	au;V$-97,L;I	L,$5;AF	b2;au:D	2(G),L;T(L)(M*1),L;D-48(L),P;I	P,$9;y	av;D-65(L),P;I	P,$5;y	av;V$-97,L;I	L,$5;AF	b1;av:V$2,G;U	b0;aw:V$-38,H;I	H,$8;y	az;I	L,$15;AC	az;U	b5;ax:I	L,$57;AG	ay;I	H,$61;Y	az;I	L,$32;AC	az;U	b5;ay:I	H,$95;Y	az;D-97(H),L;I	L,$25;y	az;I	H,$126;R	b5;az:A	O,H;b0:D	1(G),L;I	H,L;AF	ar;U	b4;b1:A	F,G;A	H,O;W	F,F;U	aq;b2:A	F,G;A	H,O;W	F,F;U	aq;b3:A	F,G;A	H,O;W	F,F;U	aq;b4:A	F,G;A	H,O;A$1,F;U	aq;b5:A	F,G;W	F,F;U	aq

TEXT ·Fn9880(SB),$104-28
Q
B m+0(FP),C
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),O
E l3+20(FP),H
B	32(C),F;A	80(C),S;A	S,72a;D-16(S),L;A	L,80(C);B	·_consts+840(SB),P;T(P)(F*1),P;I	P,$1;R	ab
A	G,l1+12(FP)
A	H,l3+20(FP)
A	H,P;T(P)(F*1),P;I	P,$97;R	a0;D	1(H),P;T(P)(F*1),P;I	P,$98;R	a0;D	2(H),P;T(P)(F*1),P;K	P,P;Y	aa;a0:K	O,O;Y	a1;A	L,H;A	O,(F)(H*1);A$8391776,J;A	L,G;B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn9949(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;Y	a3;U	ac;a1:A$8391801,J;B C,(d);A J,8a;N ·gcasmFwdFn37997(SB);E 16a,C;A	C,68a;D	1(C),J;A	J,88a
B	m+0(FP),C
B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C;K	C,C;Y	a2;A	68a,F;I	F,$-1;Y	a2;A	C,84a;A	C,J;A$8391801,G;A	88a,O
B	m+0(FP),C
B C,(d);A J,8a;A G,12a;A O,16a;N Hp3(SB);A	84a,C;a2:
B	m+0(FP),F
a3:A	C,80a
A	l0+8(FP),H
V$12,H
A	l1+12(FP),J
A	l3+20(FP),G
A	C,O;B	F,C;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn9863(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;R	ac;A	C,92a;B	F,C;A	80a,J;B C,(d);A J,8a;N ·gcasmFwdFn38023(SB);A	92a,J;K	J,J;R	a4
B	m+0(FP),F
W	G,G;U	ae;a4:
B	m+0(FP),C
B	32(C),F
A	l0+8(FP),H
D	4(H),O;A	J,(F)(O*1);A	H,O;A$2,(F)(O*1);D	68(J),O;A(F)(O*1),O;K	O,O;AC	a5;D	56(J),O;A(O)(F*1),O;U	a7;a5:B C,(d);A J,8a;N ·gcasmFwdFn37920(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;A	92a,J;D	56(J),H;A(H)(F*1),H;K	C,C;R	a6;B	G,C;A	H,O
A	l0+8(FP),H
U	a7;a6:A	H,76a;B	G,C;B C,(d);A J,8a;N ·gcasmFwdFn37921(SB)
B	m+0(FP),C
B	32(C),F;A	92a,J
A	l0+8(FP),H
A	76a,O;a7:K	O,O;AC	a8;l	·_consts+848(SB),F;A$8,(F);A$-1,O;a8:A	O,J
A	l3+20(FP),G
B C,(d);A J,8a;A G,12a;N ·gcasmFwdFn15026(SB);E 16a,C
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),G
A	l0+8(FP),H
V$8,H;A	C,(G)(H*1);K	C,C;Y	a9;A$1,G;U	ae;a9:B	F,C;A	92a,J;B C,(d);A J,8a;N ·gcasmFwdFn37923(SB);E 16a,C
B	m+0(FP),G
I	40(G),$0;R	ac;B	G,F;W	G,G;U	ae;aa:
A	O,l2+16(FP)
W	J,J;A$3,G;A$9332638,O;A$8946813,H;A	J,M;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;A M,24a;N ·gcasmFwdFn9927(SB)
B	m+0(FP),C
I	40(C),$0;R	ac;B	32(C),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),O
ab:A	J,M;A$1,(F)(M*1);D	12(J),F;A	G,J;A	H,G;A	F,H;B C,(d);A J,8a;A G,12a;A O,16a;A H,20a;N ·gcasmFwdFn9863(SB);E 24a,C
B	m+0(FP),F
I	40(F),$0;Y	ad;ac:W	C,C
A C,r0+24(FP)
c
ad:B	32(F),G
A	l0+8(FP),J
V$4,J;A	C,(G)(J*1);K	C,C;AY	CL;T	CL,G;ae:A	72a,J;A	J,80(F);A	G,C
A C,r0+24(FP)
c

TEXT ·Fn9970(SB),$80-12
Q
B m+0(FP),C
AQ	AL,(C);A$36,J;B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;D	24(C),H;A$1,(F)(H*1);D	12(C),H;A$0,(F)(H*1);D	16(C),H;B$0,(F)(H*1);B	·_consts+856(SB),H;A(H)(F*1),H;A	C,O;A	H,(F)(O*1);B	·_consts+864(SB),M;A(M)(F*1),M;D	4(C),S;A	M,(F)(S*1);B	·_consts+872(SB),L;A(L)(F*1),L;D	8(C),P;A	L,(F)(P*1);I	H,$-1;R	a0;A$2147483647,J;U	a1;a0:K	H,H;AG	a2;W	J,J;a1:A	J,(F)(O*1);a2:I	M,$-1;R	a3;A$2147483647,J;U	a4;a3:K	M,M;AG	a5;W	J,J;a4:A	J,(F)(S*1);a5:I	L,$-1;R	a6;A$1023,J;U	a9;a6:I	L,$1023;AT	a7;A$1023,J;U	a9;a7:K	L,L;AT	a8;A	L,J;U	aa;a8:W	J,J;a9:A	J,(F)(P*1);aa:A	C,60a;I	J,$-1;R	ab;W	H,H;U	ac;ab:D	1(J),F;A	F,H;AE$16,F;A	H,H;z$4,H;I	F,$65536;AD	ac;B	H,F;Ak$32,F;K	F,F;A$-1,F;u	F,H;ac:A	H,56a;B	G,C;A	H,J;B C,(d);A J,8a;N ·gcasmFwdFn38022(SB);E 16a,C
B	m+0(FP),G
B	32(G),F;K	C,C;Y	ad;D-4(C),H;A	H,H;T(F)(H*1),H;K$3,H;Y	ad;A	56a,O;K	O,O;Y	ad;A	C,52a;B	F,64a;A	C,J;B	G,C;W	G,G;B C,(d);A J,8a;A G,12a;A O,16a;N Hp69(SB);A	52a,C;B	64a,F;ad:A	60a,G;D	32(G),J;A$0,(F)(J*1);D	28(G),J;A	C,(F)(J*1);A	G,C
A C,r0+8(FP)
c

DATA ·gcf64_c3dfffffffffffff+0(SB)/8,$0xc3dfffffffffffff
GLOBL ·gcf64_c3dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_43dfffffffffffff+0(SB)/8,$0x43dfffffffffffff
GLOBL ·gcf64_43dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f50624dd2f1a9fc+0(SB)/8,$0x3f50624dd2f1a9fc
GLOBL ·gcf64_3f50624dd2f1a9fc(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fa030dc4ea03a72+0(SB)/8,$0x3fa030dc4ea03a72
GLOBL ·gcf64_3fa030dc4ea03a72(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn18016_jtpc(SB),NOSPLIT,$0-8
AN ·Fn18016(SB),C
B C,ret+0(FP)
c
TEXT ·Fn23733_jtpc(SB),NOSPLIT,$0-8
AN ·Fn23733(SB),C
B C,ret+0(FP)
c
TEXT ·Fn25500_jtpc(SB),NOSPLIT,$0-8
AN ·Fn25500(SB),C
B C,ret+0(FP)
c
TEXT ·Fn3870_jtpc(SB),NOSPLIT,$0-8
AN ·Fn3870(SB),C
B C,ret+0(FP)
c
