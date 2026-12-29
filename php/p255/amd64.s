//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp4 ·gcasmH4
#define Hp49 ·gcasmH49
#define Hp75 ·gcasmH75
#define Hp9 ·gcasmH9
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
#define D LEAL
#define E AX
#define F DX
#define G SI
#define H CX
#define I CMPL
#define J BX
#define K TESTL
#define L NO_LOCAL_POINTERS
#define M R10
#define N R8
#define O DI
#define P CALL
#define Q JMP
#define R MOVBLZX
#define S R9
#define T ADDL
#define U JNE
#define V R11
#define W XORL
#define X R12
#define Y BYTE
#define Z JEQ
#define c RET
#define d R13
#define f R15
#define g SP
#define j LONG
#define k CMPQ
#define l CMOVLNE
#define n ADDQ
#define q MOVWLZX
#define r ADJSP
#define s ANDL
#define t SUBL
#define u INCL
#define v SHLQ
#define w MOVBQSX
#define y JCC
#define z JLS
#define AA ORL
#define AB MOVB
#define AC SHLL
#define AD SHRL
#define AE BTL
#define AF MOVSD
#define AG MOVW
#define AH TESTB
#define AI JCS
#define AJ JHI
#define AK JGE
#define AM DECL
#define AN XCHGL
#define AO MOVWQSX
#define AP SETNE
#define AQ JGT
#define AR SETEQ
#define AS ROLL
#define AT LEAQ
#define AU NOTL
#define AV JLE
#define AW CMOVLEQ
#define AY SARL
#define AZ TESTQ
#define Aa JLT
#define Ac CMOVLGT
#define Ad MULSD
#define Af SHRQ
#define Ag NEGL
#define Ah ADDSD
#define Aj CMOVLLT
#define Ak IMULL
#define Al UCOMISD
#define Am IMUL3L
#define An IMULQ
#define Aq CMOVLCS
#define Ar MOVUPS
#define As ORQ
#define At IMUL3Q
#define Au SUBQ
#define Av SUBSD
#define Aw SARQ
#define Ay SETLT
#define Az ANDQ
#define BA CMOVLCC
#define BB CMOVQHI
#define BC SETGT
#define BD SETHI
#define BE XORPS
#define BF CMOVLHI
TEXT ·Fn10000(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,64a;D-192(G),O;A	O,76a;A	O,80(E);D-160(G),O;A	J,(F)(O*1);D-156(G),O;A	H,(F)(O*1);D-160(G),H;A$8606821,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9949(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;A	E,72a;A	64a,H;T$-144,H;A	E,J;B	F,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14104(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),S;I	E,$-1;Z	a1;A	64a,N;D-120(N),M;A(S)(M*1),M;s$61440,M;I	M,$16384;U	a0;A$1,E;Q	a4;a0:D-176(N),M;A	72a,V;A	V,(S)(M*1);T$-176,N;B	F,E;A$8,J;A$3,H;A$9229618,O;A$8400957,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn9927(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;Q	a3;a1:A	76a,N;A	N,M;A	72a,V;A	V,(S)(M*1);B	F,E;A$8,J;A$10,H;A$9229396,O;A$8457163,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn9927(SB)
B	m+0(FP),E
I	40(E),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:B	E,F;W	E,E;a4:A	E,68a;B	F,E;A	72a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);A	64a,H
B	m+0(FP),F
A	H,80(F);A	68a,E
A E,r0+16(FP)
c

TEXT ·Fn10063(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),O;A	96(E),F;A	O,G;t	F,G;I	G,$65536;AK	a0;P Hp4(SB);Q	ad;a0:B	32(E),F;D-16(O),G;A	G,80(E);B	·_consts+760(SB),N;R(N)(F*1),N;AE$2,N;AI	a1;A$2,J;Q	a9;a1:B	·_consts+768(SB),N;R(N)(F*1),N;AE$0,N;AI	a2;A$2,J;Q	a9;a2:
B	E,m+0(FP)
A	H,l1+12(FP)
A	O,60a;D	28(J),N;A(N)(F*1),J;A	G,N;D-4(O),S;A	S,(F)(N*1);A$8391991,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a7;I	E,$-1;U	a3;B	F,E;A	60a,O;Q	aa;a3:B	32(F),N;B	·_consts+776(SB),S;A(S)(N*1),S;K	S,S;U	a4;W	S,S;Q	a6;a4:D	4(S),M;A(M)(N*1),M;K	M,M;U	a5;W	S,S;Q	a6;a5:AM	M;D	12(S),V;T$8,S;A(S)(N*1),S;Ak	M,S;T(N)(V*1),S;a6:D	72(S),M;T$68,S;A	60a,V;D-4(V),X;B	·_consts+784(SB),d;A(d)(N*1),d;T$36,d;n	N,d;C(d),d;B	64(F),f;A(M)(N*1),H;A(S)(N*1),O;A(X)(N*1),G;k	f,d;z	ac;B	56(F),N;v$4,d;B(N)(d*1),E;B	8(N)(d*1),N;B	Ty0(SB),J;k	E,J;U	ab;B(N),S;B	F,E;A$28082012,J;B	N,F;r$-32;P	S;r$32
B	m+0(FP),N
I	40(N),$0;Z	a8;a7:
c
a8:B	32(N),F;B	N,E
A	l1+12(FP),H
A	60a,O;A$3,J;a9:T$8,H;A	J,(F)(H*1);aa:A	O,80(E)
c
ab:B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);ad:Q	ad

TEXT ·Fn10177(SB),$48-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;D	144(J),F;A(F)(H*1),G;K	G,G;Z	a2;D	4(G),O;A(O)(H*1),O;AE$6,O;AI	a1;A	G,N;A(N)(H*1),S;D-1(S),M;A	M,(H)(N*1);I	S,$1;U	a1
A	J,l0+8(FP)
A	F,36a;AE$7,O;y	a0;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	36a,F
A	l0+8(FP),J
Q	a1;a0:A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H;A	36a,F
A	l0+8(FP),J
a1:A$0,(H)(F*1);a2:D	140(J),F;A(F)(H*1),J;K	J,J;Z	a7;D	4(J),G;A(H)(G*1),G;AE$6,G;AI	a6;A	J,O;A(H)(O*1),N;D-1(N),S;A	S,(H)(O*1);I	N,$1;U	a6;A	F,36a;AE$7,G;y	a3;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),H;A	36a,F;Q	a6;a3:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:
c
a5:B	32(H),H;A	36a,F;a6:A$0,(H)(F*1);a7:
c

TEXT ·Fn10276(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),F;A	96(E),G;A	F,O;t	G,F;I	F,$65536;AK	a0;P Hp4(SB);Q	a9;a0:B	32(E),F;D-32(O),G;A	G,80(E);D	36(J),G;A(F)(G*1),F;K	F,F;Z	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,60a;K	H,H;U	a1;W	F,F;Q	a2;a1:A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;K	E,E;A$0,H;Ac	E,H
B	m+0(FP),E
A	H,F;a2:A	F,56a;D	8(F),J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;A	E,52a;B	32(H),G;A	E,N;A$757932348,(G)(N*1);A	56a,O;K	O,O;Z	a3;B	G,64a;D	4(E),J;B	H,E
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	52a,E
B	m+0(FP),H
B	64a,G;A	56a,O;a3:D(E)(O*1),N;D	7(N),N;A	N,N;AB$0,(G)(N*1);D(E)(O*1),N;D	4(N),N;B	·_consts+792(SB),S;R(G)(S*1),S;D(E)(O*1),M;D	6(M),M;A	M,M;AB	R9B,(G)(M*1);B	·_consts+800(SB),S;q(G)(S*1),S;A	N,N;AG	S,(G)(N*1)
A	l0+8(FP),N
T$8,N;A	60a,S;n	G,S;C(S),S;B	64(H),M;A(G)(N*1),J;k	M,S;z	a8;B	56(H),G;v$4,S;B(G)(S*1),N;B	8(G)(S*1),F;B	Ty2(SB),G;k	N,G;U	a7;T$7,O;B(F),G;A	E,N;B	H,E;A	N,H;r$-24;P	G;r$24
B	m+0(FP),E
I	40(E),$0;U	a4;A	52a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a6;a4:
c
a5:B	E,H;a6:T$32,80(H)
c
a7:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:Q	a9

TEXT ·Fn10453(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	H,40a;T$-64,H;A	H,44a;A	H,80(E);B E,(g);P ·gcasmFwdFn9005(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;A	40a,H;D-12(H),G;A$9066992,(F)(G*1);D-16(H),G;A$8693309,(F)(G*1);T$-16,H;A$2,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$9396249,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;Z	a0;A	40a,H;D-28(H),O;A$9396249,(G)(O*1);D-32(H),O;A$8741084,(G)(O*1);T$-32,H;B	F,E;A$2,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;A	40a,H;D-44(H),G;A$9396249,(F)(G*1);D-48(H),G;A$8740912,(F)(G*1);T$-48,H;A$2,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;Q	a1;a0:A	40a,O;T$-60,O;A$9396249,(G)(O*1);A	44a,H;A	H,O;A$8741318,(G)(O*1);B	F,E;A$2,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;a1:B E,(g);P ·gcasmFwdFn9008(SB)
B	m+0(FP),H
I	40(H),$0;Z	a3;a2:
c
a3:A	40a,E;A	E,80(H)
c

TEXT ·Fn10491(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,56a;D-32(O),G;A	G,80(E);D-16(O),N;A	N,60a;B$0,(F)(N*1);D	28(J),N;A(N)(F*1),J;A	G,N;D-8(O),S;A	S,(F)(N*1);D-28(O),N;D-16(O),S;A	S,(F)(N*1);A$8784366,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;I	E,$-1;U	a0;A	56a,E;Q	a6;a0:B	32(F),G
A	l0+8(FP),O
T$16,O;A(O)(G*1),O;T$-32,O;A	O,O;A(O)(G*1),O;K	O,O;Z	a3;A	O,O;A(O)(G*1),O;K	O,O;Z	a3;A	56a,E;D-8(E),H;A	60a,J;A(J)(G*1),J;A(H)(G*1),H;AE$3,J;y	a1;A$20,J;Q	a2;a1:A$24,J;a2:T	O,J;A	J,J
A	l1+12(FP),O
D	8(O),N;A	O,O;A(J)(G*1),J;A$4,(G)(N*1);K	H,J;AP	CL;R	CL,H;C	H,H;B	H,(G)(O*1);Q	a6;a3:B	F,E;A$8521288,J;W	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
c
a5:A	56a,E;a6:A	E,80(F)
c

TEXT ·Fn10538(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;n	·_consts+808(SB),F;R(F),F;A	F,60a;K	F,F;A$1,G;A$9,N;l	N,G;T	H,G;K	O,O;Z	a0;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn11413(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a1;B	32(H),F;Q	a3;a0:A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:B	32(H),F;a3:K	E,E;A$0,G;A$8,N;l	N,G;A	60a,N;K	N,N;A$0,S;l	G,S;D(E)(S*1),J
A	l1+12(FP),O
K	O,O;U	a4;K	N,N;Q	a5;a4:A	E,56a;A	J,52a;B	F,64a;B	H,E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	60a,F;K	F,F;A	56a,E;B	64a,F;A	52a,J
A	l1+12(FP),O
a5:Z	a8;A	E,H;A	O,(F)(H*1);B	·_consts+816(SB),H;R(F)(H*1),H;I	H,$1;U	a8;B	·_consts+824(SB),H;A(F)(H*1),H;K	H,H;Z	a8
A	l2+16(FP),G
K	G,G;Z	a6;A$86,E;Q	a7;a6:A$85,E;a7:A	H,G;A(F)(G*1),G;I	G,E;Z	a8;D(H)(E*8),H;D	8(H),H;A	H,H;INCQ(F)(H*1);a8:A	J,E
A E,r0+24(FP)
c

TEXT ·Fn10555(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),O;A	96(E),X;A	O,d;t	X,d;I	d,$65536;AK	a0;P Hp4(SB);Q	a7;a0:B	32(E),X;D-16(O),d;A	d,80(E);D	8(J),d;A	d,68a;A(d)(X*1),f;D	76(f),F;n	X,F;D	72(f),G;n	X,G;C(G),G;D-2(O),N;D	136(J),S;D	88(J),M;D	788(J),V;D	864(J),d;C(F),F;B	F,72a;AG	H,(X)(N*1);A(d)(X*1),d;T$180,d;B	64(E),H;A(S)(X*1),N;A(M)(X*1),F;A(V)(X*1),V;A(d)(X*1),X;k	H,G;z	a6;B	56(E),d;v$4,G;B(G)(d*1),H;B	8(G)(d*1),d;A	f,G;B	Ty3(SB),f;k	H,f;U	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	O,56a;A	S,64a;A	M,60a;B(d),f;A	V,0a;A	X,4a;A	J,8a;T$-2,O;D	700(J),S;A	G,J;A$27,H;A$2,G;A	N,M;A	F,V;B	d,F;W	N,N;P	f
B	m+0(FP),X
I	40(X),$0;U	a1;K	E,E;U	a2;B	32(X),d;B	64(X),f;B	X,E;A	68a,X;A(X)(d*1),J;A	64a,X;A(X)(d*1),S;A	60a,X;A(X)(d*1),M;B	72a,X;k	f,X;z	a4;B	56(E),d;v$4,X;B(X)(d*1),f;B	8(X)(d*1),F;B	Ty4(SB),X;k	f,X;U	a3;B(F),X
A	l0+8(FP),V
t$-128,V;A$5,H;W	O,O;A$27,G;A$1,N;P	X
B	m+0(FP),X
I	40(X),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:A	56a,H;A	H,80(X)
A E,r0+16(FP)
c
a3:B	f,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:B	H,E;B	f,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AN	E,E;Q	a7

TEXT ·Fn10561(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),O;A	96(E),X;A	O,d;t	X,d;I	d,$65536;AK	a0;P Hp4(SB);Q	a7;a0:B	32(E),X;D-16(O),d;A	d,80(E);D	8(J),d;A	d,68a;A(d)(X*1),f;D	76(f),F;n	X,F;D	72(f),G;n	X,G;C(G),G;D-1(O),N;D	136(J),S;D	88(J),M;D	788(J),V;D	864(J),d;C(F),F;B	F,72a;AB	CL,(X)(N*1);A(d)(X*1),d;T$180,d;B	64(E),H;A(S)(X*1),N;A(M)(X*1),F;A(V)(X*1),V;A(d)(X*1),X;k	H,G;z	a6;B	56(E),d;v$4,G;B(G)(d*1),H;B	8(G)(d*1),d;A	f,G;B	Ty3(SB),f;k	H,f;U	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	O,56a;A	S,64a;A	M,60a;B(d),f;A	V,0a;A	X,4a;A	J,8a;AM	O;D	700(J),S;A	G,J;A$7,H;A$1,G;A	N,M;A	F,V;B	d,F;W	N,N;P	f
B	m+0(FP),X
I	40(X),$0;U	a1;K	E,E;U	a2;B	32(X),d;B	64(X),f;B	X,E;A	68a,X;A(X)(d*1),J;A	64a,X;A(X)(d*1),S;A	60a,X;A(X)(d*1),M;B	72a,X;k	f,X;z	a4;B	56(E),d;v$4,X;B(X)(d*1),f;B	8(X)(d*1),F;B	Ty4(SB),X;k	f,X;U	a3;B(F),X
A	l0+8(FP),V
t$-128,V;A$4,H;W	O,O;A$7,G;A$1,N;P	X
B	m+0(FP),X
I	40(X),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:A	56a,H;A	H,80(X)
A E,r0+16(FP)
c
a3:B	f,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);a4:P	Tbnd(SB);a5:B	H,E;B	f,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AN	E,E;Q	a7

TEXT ·Fn10603(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;D	788(J),F;A(F)(H*1),F;A	F,64a;A	80(E),G;A	G,56a;T$-48,G;A	G,72a;A	G,80(E);A	F,F;B	F,80a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn13257(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a3;B	32(H),F
A	l1+12(FP),N
D	8(N),S;A$775,(F)(S*1);A	N,S;A	E,(F)(S*1);B	80a,S;A(S)(F*1),M;K	M,M;Z	a0;W	E,E;W	J,J;Q	a2;a0:A	56a,E;A	E,80(H)
c
a1:A	68a,M;T$8,M;B	E,H;A	M,E;A	N,J;a2:A	E,68a;A	J,60a;A	64a,N;D(E)(N*1),N;D	8(N),N;A	N,N;B(F)(N*1),N;A	72a,G;A	G,S;B	N,(F)(S*1);A	56a,J;T$-32,J;A	J,76a;B	H,E;A$25,H;A$8442292,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn11088(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),F;B	·_consts+832(SB),N;A	68a,S;T	S,N;A(N)(F*1),H;B	·_consts+840(SB),N;T	S,N;A(N)(F*1),O
A	l1+12(FP),J
A	76a,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),F;A	60a,N;u	N;B	80a,S;A(S)(F*1),M;I	M,N;AJ	a1;B	E,H;Q	a0;a3:
c

TEXT ·Fn10637(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	724(J),G;A(G)(F*1),G;A	G,O;AA(F)(O*1),H;D	4(J),O;A	J,J;A(J)(F*1),J;A	H,N;AA$696965,H;A(O)(F*1),O;K	J,J;Z	a0;T$8,J;A(F)(J*1),J;T$8,J;R(F)(J*1),J;AA$696997,N;K$1,J;l	N,H;a0:K	O,O;Z	a2;A	O,J;A(F)(J*1),J;D	24(J),O;A(O)(F*1),O;K	O,O;U	a1;D	28(J),O;A(O)(F*1),O;K	O,O;U	a1;D	32(J),O;A(O)(F*1),O;K	O,O;U	a1;D	36(J),O;A(O)(F*1),O;K	O,O;U	a1;T$40,J;A(J)(F*1),J;K	J,J;Z	a2;a1:AA$2048,H;a2:D	24(G),J;A(F)(J*1),J;K	J,J;Z	a3;T$24,J;A(J)(F*1),F;A	H,J;AA$1048576,J;K	F,F;l	J,H;a3:A	H,E
A E,r0+16(FP)
c

TEXT ·Fn10660(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	ac;a0:B	32(E),G;D-32(S),N;A	N,80(E);B	·_consts+848(SB),N;A	J,S;A(G)(S*1),M;A(N)(G*1),H;K	M,M;Z	a4;D	4(J),N;B	·_consts+856(SB),M;n	G,M;C(M),M;B	64(E),V;R(G)(N*1),O;k	V,M;z	ab;B	56(E),G;v$4,M;B(M)(G*1),V;B	8(M)(G*1),F;B	Ty5(SB),G;k	V,G;U	aa
B	E,m+0(FP)
A	J,l0+8(FP)
B	S,32a;A	N,28a;B(F),G;AC$2,H;T$12,H;A$1,J;P	G
B	m+0(FP),G
I	40(G),$0;U	a2;K	E,E;U	a1;B	G,E;Q	a4;a1:B	32(G),O;A	28a,N;R(O)(N*1),N;D	4(E),S;AB	R8B,(O)(S*1)
A	l0+8(FP),N
T$8,N;A(N)(O*1),N;D	8(E),S;A	N,(O)(S*1);B	32a,N;A(N)(O*1),J;D	864(J),N;A(N)(O*1),N;T$164,N;n	N,O;C(O),O;B	64(G),N;k	N,O;z	a9;B	56(G),N;v$4,O;B(O)(N*1),M;B	8(O)(N*1),F;B	Ty6(SB),O;k	M,O;U	a8;A	E,24a;A	S,28a;B(F),H;B	G,E;P	H
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),G;A	24a,J;A	J,O;A	E,(G)(O*1);K	E,E;U	a5;A	28a,O;A(O)(G*1),O;T$8,O;n	O,G;C(G),G;B	64(H),O;k	O,G;z	a7;B	56(H),O;v$4,G;B(G)(O*1),E;B	8(G)(O*1),F;B	Ty7(SB),G;k	E,G;U	a6;B(F),G;B	H,E;P	G
B	m+0(FP),H
I	40(H),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:B	H,E;a4:B	E,H;W	J,J;a5:T$32,80(H);A	J,E
A E,r0+16(FP)
c
a6:B	G,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	M,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	V,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ab:P	Tbnd(SB);ac:AN	E,E;Q	ac

TEXT ·Fn10663(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:B	32(E),G;D-32(S),N;A	N,80(E);B	·_consts+848(SB),N;B	·_consts+856(SB),S;n	G,S;C(S),S;B	64(E),M;A(N)(G*1),G;k	M,S;z	a9;B	56(E),N;v$4,S;B(S)(N*1),M;B	8(S)(N*1),F;B	Ty5(SB),N;k	M,N;U	a8
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,N;AC$2,G;T$12,G;s$-8,G;A	G,48a;B(F),S;D(G)(N*4),H;D	128(H),H;A	J,O;A$1,J;r$-24;P	S;r$24
B	m+0(FP),G
I	40(G),$0;U	a1;K	E,E;Z	a3;B	32(G),O;D	4(E),N
A	l0+8(FP),S
AB	R9B,(O)(N*1);A	48a,N;D(N)(E*1),M;D(N)(E*1),V;D	53(V),V;A	V,V;AB	R9B,(O)(V*1);A	E,S;A	M,(O)(S*1);B	·_consts+864(SB),M;n	M,O;C(O),O;B	64(G),M;k	M,O;z	a7;B	56(G),M;v$4,O;B(O)(M*1),V;B	8(O)(M*1),F;B	Ty8(SB),J;k	V,J;U	a6;A	E,52a;B	S,56a;B(F),H;B	G,E;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;U	a1;B	32(H),F;B	F,64a;A	52a,F;A	48a,G;D(G)(F*1),J;D	56(J),J;A$72,O;A	E,F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	64a,F;B	56a,G;A(G)(F*1),G;T$56,G;n	G,F;C(F),F
B	m+0(FP),E
B	64(E),G;k	G,F;z	a5;B	56(E),G;v$4,F;B(F)(G*1),N;B	8(F)(G*1),F;B	Ty2(SB),J;k	N,J;U	a4;B(F),G;A	52a,J
A	l1+12(FP),H
A	l2+16(FP),O
r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:A	52a,E;a3:T$32,80(G)
A E,r0+24(FP)
c
a4:B	N,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	V,E;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	M,E;B	N,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:AN	E,E;Q	aa

TEXT ·Fn10758(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;B	32(E),O;I	G,$65536;AK	a0;P Hp4(SB);Q	ab;a0:D-32(N),G;A	G,80(E);K	J,J;Z	a2;A	J,G;A(G)(O*1),G;K	G,G;Z	a2
B	E,m+0(FP)
D	44(G),N;A(N)(O*1),S;K	S,S;Z	a1
A	J,l0+8(FP)
A	N,52a;T$36,G;A(G)(O*1),M;K	M,M;Z	a6;A	G,48a;W	H,H;W	F,F;Q	aa;a1:D	4(J),G;A(O)(G*1),G;T$164,G;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a5;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty7(SB),G;k	N,G;U	a4;B(F),H;r$-16;P	H;r$16
B	m+0(FP),H
I	40(H),$0;U	a3;B	H,E;a2:T$32,80(E)
c
a3:
c
a4:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:D	4(J),G;A(O)(G*1),G;T$136,G;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a8;B	56(E),O;v$4,G;B(G)(O*1),M;B	8(G)(O*1),F;B	Ty9(SB),G;k	M,G;U	a7;B(F),G;A	S,H;r$-16;P	G;r$16
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),O;A	52a,G;A$0,(O)(G*1)
A	l0+8(FP),J
Q	a1;a7:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:A	44a,H;T$24,H;A	52a,N;A	O,F;B	G,O;aa:A	H,44a;A	F,40a;A(O)(N*1),F;D(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),G;A	40a,O;u	O;A	48a,N;A(N)(G*1),S;I	S,O;AJ	a9;A	52a,N;A(N)(G*1),S
A	l0+8(FP),J
B	G,O;Q	a6;ab:Q	ab

TEXT ·Fn10914(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	H,S;B	S,88a;A	J,(F)(S*1);A	80(E),S;A	S,76a;D-16(S),M;A	M,80(E);T$-4,S;A	S,84a;A$0,(F)(S*1);T$20,J;A$65705,O;A	H,G;W	N,N;A$9137603,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11241(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;U	a0;W	H,H;Q	a8;a0:A	E,80a;A	76a,O;T$-4,O;A	E,J;A$-1073741824,H;A$8,G;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn11115(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;I	E,$-1;Z	a1;B	32(F),H;A	84a,J;A(J)(H*1),H;Q	a8;a1:B	F,E;A	80a,J;A$3,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11207(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a6
A	l1+12(FP),H
K	H,H;U	a2;B	E,F;W	H,H;Q	a8;a2:B	32(E),H;B	88a,F;A(H)(F*1),J;K	J,J;U	a3;B	E,F;W	H,H;Q	a8;a3:D	4(J),F;R(H)(F*1),F;AE$6,F;y	a4;B	E,F;W	H,H;Q	a8;a4:A	J,F;A(F)(H*1),G;D-1(G),O;A	O,(H)(F*1);I	G,$1;Z	a5;B	E,F;W	H,H;Q	a8;a5:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a7;a6:W	E,E
A E,r0+16(FP)
c
a7:B	H,F;W	H,H;a8:A	76a,J;A	J,80(F);A	H,E
A E,r0+16(FP)
c

TEXT ·Fn10993(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(F)(G*1),G;K	G,G;U	a3;B	·_consts+872(SB),G;A(G)(F*1),G;K	G,G;Z	a2;D	24(G),O;A(O)(F*1),J;K	J,J;U	a0;B	·_consts+488(SB),E;A(E)(F*1),E;A$6,J;Q	a1;a0:
A	H,l1+12(FP)
A	J,60a;D	16(G),H;T$28,J;s$-8,J;A(H)(F*1),H;A	H,52a;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;A	E,56a;B	32(H),F;B	F,64a;D	16(E),G;A	60a,O;A	O,(F)(G*1);D	8(E),G;B$0,(F)(G*1);A	E,G;B$94489280513,N;B	N,(F)(G*1);D	20(E),J;B	H,E;A	52a,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	60a,F;A	56a,E;D(E)(F*1),F;D	20(F),F;A	F,F;B	64a,G;AB$0,(G)(F*1)
A	l1+12(FP),H
B	G,F;A$262,J;a1:D	8(H),G;A	J,(F)(G*1);A	H,H;A	E,(F)(H*1)
c
a2:D	8(H),E;A$2,(F)(E*1)
c
a3:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:
c
a5:
c

TEXT ·Fn11157(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);A$1,J;A$40,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11470(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a0;A	E,68a;B	32(F),N;D	24(E),S;A$0,(N)(S*1);D	8(E),S
A	l0+8(FP),M
A	M,(N)(S*1);D	4(E),S
A	l1+12(FP),V
A	V,(N)(S*1);I	M,$4;A$9140521,G;A$9140529,N;AW	N,G;I	M,$1;A$9137603,N;AW	N,G;A	G,60a;A$23672896,J;A	E,H;W	O,O;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn11205(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a0;A	E,64a;B	32(F),H;D	100(E),J;AA$2,(H)(J*1);B	F,E;B E,(g);P ·gcasmFwdFn11435(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a0;B	32(H),F;D	8(E),N
A	l0+8(FP),S
A	S,(F)(N*1);D	4(E),N;A$0,(F)(N*1);B	·_consts+488(SB),N;A(N)(F*1),N;A	E,S;A	N,(F)(S*1);A$23672860,J;W	O,O;A	60a,G;A	E,F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn11205(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a1;a0:W	E,E
A E,r0+16(FP)
c
a1:B	32(F),H;A	68a,F;A	F,F;A	E,(H)(F*1);D	100(E),F;A(F)(H*1),J;A	J,G;AA$2,J;A	J,(H)(F*1);D	156(E),J;A	64a,O;A	O,(H)(J*1);D	80(E),J;q(H)(J*1),N;AA$16,N;AG	N,(H)(J*1);AA$130,G;A	G,(H)(F*1);A	O,E
A E,r0+16(FP)
c

TEXT ·Fn11159(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	J,F;n	32(E),F;R(F),F;D-97(F),G;I	G,$2;AQ	a1;I	F,$97;U	a0;A$4097,F;Q	a4;a0:I	F,$99;U	a6;A$4096,F;Q	a4;a1:I	F,$114;U	a2;A$1,G;W	F,F;Q	a5;a2:I	F,$119;U	a3;A$36864,F;Q	a4;a3:I	F,$120;U	a6;A$20480,F;a4:W	G,G;a5:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,52a;A	F,56a;A$43,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E;A	E,44a;A	56a,F;AA$268435456,F;A	F,48a;A	E,F
B	m+0(FP),E
n	32(E),F;R(F),F;A	F,60a
A	l0+8(FP),J
A$110,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),F
B	32(F),F;A	E,G;R(F)(G*1),G
A	l1+12(FP),O
A	O,O;A	56a,N;AA$335544320,N;A	52a,S;K	S,S;A	48a,S;A$67108864,M;l	M,S;A	60a,M;I	M,$43;A$0,M;A	44a,V;AW	V,M;K	M,M;l	N,S;A	S,N;AA$4,S;I	G,$110;A$0,G;AW	E,G;K	G,G;l	S,N;A	N,(F)(O*1);W	E,E;Q	a7;a6:A$-1,E;a7:
A E,r0+16(FP)
c

TEXT ·Fn1126(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),S;A(F)(S*1),S;I	S,$1;U	a2;D	56(J),S;R(S)(F*1),S;I	S,$6;U	a1;D	48(J),E;A(E)(F*1),E;D	16(E),J;A(J)(F*1),J;K	J,J;Z	a0;D	20(E),G;Q	a5;a0:D	8(H),E;A$2,(F)(E*1)
c
a1:T$48,J;A$662,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;U	a3
c
a2:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$1,J;W	H,H;A	H,O;A	H,G;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
c
a4:
c
a5:A	G,O;R(O)(F*1),O;AA$32,O;T$-97,O;R	DIB,O;I	O,$26;y	a6;u	G;D(E)(J*1),O;D	20(O),O;I	O,G;AJ	a5;D	8(H),E;A$3,(F)(E*1)
c
a6:D	8(H),E;A$2,(F)(E*1)
c

TEXT ·Fn1128(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),S;A(F)(S*1),S;I	S,$1;U	a2;D	56(J),S;R(S)(F*1),S;I	S,$6;U	a1;D	48(J),E;A(E)(F*1),E;D	16(E),J;A(J)(F*1),J;K	J,J;Z	a0;D	20(E),G;Q	a5;a0:D	8(H),E;A$2,(F)(E*1)
c
a1:T$48,J;A$664,O;A$1,G;W	N,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;U	a3
c
a2:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$1,J;W	H,H;A	H,O;A	H,G;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
c
a4:
c
a5:A	G,O;R(O)(F*1),O;T$-48,O;R	DIB,O;I	O,$10;y	a6;u	G;D(E)(J*1),O;D	20(O),O;I	O,G;AJ	a5;D	8(H),E;A$3,(F)(E*1)
c
a6:D	8(H),E;A$2,(F)(E*1)
c

TEXT ·Fn1129(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),S;A(F)(S*1),S;I	S,$1;U	a2;D	56(J),S;R(S)(F*1),S;I	S,$6;U	a1;D	48(J),E;A(E)(F*1),E;D	16(E),J;A(J)(F*1),J;K	J,J;Z	a0;D	20(E),G;Q	a5;a0:D	8(H),E;A$2,(F)(E*1)
c
a1:T$48,J;A$665,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;U	a3
c
a2:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$1,J;W	H,H;A	H,O;A	H,G;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
c
a4:
c
a5:A	G,O;R(O)(F*1),O;T$-97,O;R	DIB,O;I	O,$26;y	a6;u	G;D(E)(J*1),O;D	20(O),O;I	O,G;AJ	a5;D	8(H),E;A$3,(F)(E*1)
c
a6:D	8(H),E;A$2,(F)(E*1)
c

TEXT ·Fn1130(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),S;A(F)(S*1),S;I	S,$1;U	a2;D	56(J),S;R(S)(F*1),S;I	S,$6;U	a1;D	48(J),E;A(E)(F*1),E;D	16(E),J;A(J)(F*1),J;K	J,J;Z	a0;D	20(E),G;Q	a5;a0:D	8(H),E;A$2,(F)(E*1)
c
a1:T$48,J;A$666,O;A$1,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;U	a3
c
a2:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$1,J;W	H,H;A	H,O;A	H,G;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
c
a4:
c
a5:A	G,O;R(O)(F*1),O;T$-33,O;R	DIB,O;I	O,$94;y	a6;u	G;D(E)(J*1),O;D	20(O),O;I	O,G;AJ	a5;D	8(H),E;A$3,(F)(E*1)
c
a6:D	8(H),E;A$2,(F)(E*1)
c

TEXT ·Fn1131(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),S;A(F)(S*1),S;I	S,$1;U	a2;D	56(J),S;R(S)(F*1),S;I	S,$6;U	a1;D	48(J),E;A(E)(F*1),E;D	16(E),J;A(J)(F*1),J;K	J,J;Z	a0;D	20(E),G;Q	a5;a0:D	8(H),E;A$2,(F)(E*1)
c
a1:T$48,J;A$667,O;A$1,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;U	a3
c
a2:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$1,J;W	H,H;A	H,O;A	H,G;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
c
a4:
c
a5:A	G,O;R(O)(F*1),O;T$-32,O;R	DIB,O;I	O,$95;y	a6;u	G;D(E)(J*1),O;D	20(O),O;I	O,G;AJ	a5;D	8(H),E;A$3,(F)(E*1)
c
a6:D	8(H),E;A$2,(F)(E*1)
c

TEXT ·Fn1133(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),S;A(F)(S*1),S;I	S,$1;U	a2;D	56(J),S;R(S)(F*1),S;I	S,$6;U	a1;D	48(J),E;A(E)(F*1),E;D	16(E),J;A(J)(F*1),J;K	J,J;Z	a0;D	20(E),G;Q	a5;a0:D	8(H),E;A$2,(F)(E*1)
c
a1:T$48,J;A$669,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;U	a3
c
a2:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$1,J;W	H,H;A	H,O;A	H,G;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
c
a4:
c
a5:A	G,O;R(O)(F*1),O;D-9(O),N;I	N,$5;SETCC	R8B;R	R8B,N;I	O,$32;AP	DIB;R	DIB,O;K	N,O;U	a6;u	G;D(E)(J*1),O;D	20(O),O;I	O,G;AJ	a5;D	8(H),E;A$3,(F)(E*1)
c
a6:D	8(H),E;A$2,(F)(E*1)
c

TEXT ·Fn11338(SB),$112-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),F;A	96(E),N;A	F,S;t	N,F;I	F,$65536;Aa	a0;B	32(E),F;D-32(S),N;A	N,80(E);D(J)(G*4),N;A	N,N;A(N)(F*1),S;I	S,$-1;U	a2;D	8(O),S;Am$56,G,M;T(F)(S*1),M;A$-2,(F)(N*1);D	16(M),V;A(V)(F*1),X;K	X,X;Z	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
B	N,96a;A	S,84a;A	M,72a;A	V,80a;W	G,G;W	X,X;Q	a5;a0:P Hp4(SB);a1:AN	E,E;Q	a1;a2:T$32,80(E)
c
a3:A	H,H;A(F)(H*1),J;D	1(J),G;A	G,(F)(H*1);A	J,(F)(N*1);Q	a2;a4:T$4,G;A	N,X;B	96a,N;a5:A	M,d;A(d)(F*1),d;T	G,d;A	d,d;A	80(E),f;A	f,48a;A	96(E),N;t	N,f;A(d)(F*1),N;I	f,$65536;Aa	a7;A	48a,d;T$-32,d;A	d,80(E);D(J)(N*4),d;A	d,d;A(F)(d*1),f;I	f,$-1;U	a6;Am$56,N,N;T(F)(S*1),N;A$-2,(F)(d*1);D	16(N),f;A	f,76a;A(F)(f*1),f;K	f,f;Z	ac;A	G,68a;B	d,88a;A	N,64a;A	X,56a;W	f,f;W	f,f;A	f,52a;W	f,f;Q	ab;a6:T$32,80(E);D	1(X),N;A(F)(V*1),X;I	X,N;AJ	a4;Q	a9;a7:P Hp4(SB);a8:AN	E,E;Q	a8;a9:B	96a,N;Q	a3;aa:A	60a,f;T$4,f
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),O
A	N,52a;A	64a,N;ab:A	f,60a;A	N,N;A(N)(F*1),N;T	f,N;A	N,N;A(N)(F*1),G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·Fn11338(SB)
B	m+0(FP),E
B	32(E),F;A	52a,N;u	N;A	76a,S;A(S)(F*1),M;I	M,N;AJ	aa
A	l1+12(FP),H
A	l0+8(FP),J
A	68a,G
A	l2+16(FP),O
A	84a,S;A	72a,M;A	80a,V;A	56a,X;B	88a,d;ac:A	H,N;A(F)(N*1),f;D	1(f),O;A	O,(F)(N*1);A	f,(F)(d*1)
A	l2+16(FP),O
Q	a6

TEXT ·Fn1134(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),S;A(F)(S*1),S;I	S,$1;U	a2;D	56(J),S;R(S)(F*1),S;I	S,$6;U	a1;D	48(J),E;A(E)(F*1),E;D	16(E),J;A(J)(F*1),J;K	J,J;Z	a0;D	20(E),G;Q	a5;a0:D	8(H),E;A$2,(F)(E*1)
c
a1:T$48,J;A$670,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;U	a3
c
a2:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$1,J;W	H,H;A	H,O;A	H,G;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:
c
a4:
c
a5:A	G,O;R(O)(F*1),O;T$-65,O;R	DIB,O;I	O,$26;y	a6;u	G;D(E)(J*1),O;D	20(O),O;I	O,G;AJ	a5;D	8(H),E;A$3,(F)(E*1)
c
a6:D	8(H),E;A$2,(F)(E*1)
c

TEXT ·Fn11488(SB),$80-12
L
B m+0(FP),E
B	32(E),H;B	·_consts+688(SB),F;A(F)(H*1),J;A	J,F;A(H)(F*1),G;K	G,G;Z	a0;D	232(J),G;D	228(J),O;D	224(J),N;D	216(J),S;D	220(J),M;A(H)(G*1),G;A(H)(O*1),O;A(H)(N*1),N;A(H)(S*1),S;A(H)(M*1),M;Q	a1;a0:W	S,S;W	M,M;W	N,N;W	O,O;W	G,G;a1:
B	E,m+0(FP)
A	J,60a;B	F,64a;A	S,48a;A	M,56a;A	O,44a;A	G,40a;A	N,52a;A$0,(H)(F*1);B E,(g);A J,8a;P ·gcasmFwdFn11416(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a6;B	32(H),H;A	52a,F;K	F,F;Z	a2;A	56a,J;A	48a,G;Q	a4;a2:A	56a,J;K	J,J;Z	a3;A	48a,G;Q	a4;a3:A	48a,G;K	G,G;U	a4;W	F,F;Q	a5;a4:A	60a,O;D	232(O),N;A	40a,S;A	S,(H)(N*1);D	228(O),N;A	44a,S;A	S,(H)(N*1);D	224(O),N;A	F,(H)(N*1);D	220(O),F;A	J,(H)(F*1);D	216(O),F;A	G,(H)(F*1);A$1,F;a5:B	64a,J;A	F,(H)(J*1)
A E,r0+8(FP)
c
a6:W	E,E
A E,r0+8(FP)
c

TEXT ·Fn11575(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),H;A	H,52a;D-16(H),F;A	F,56a;T$-8,H;n	32(E),H;A	F,80(E);A$1,(H);D	28(O),J;s$-8,J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a1;A	E,60a;B	32(H),N;D	16(E),S
A	l2+16(FP),O
A	O,(N)(S*1);D	8(E),S;B$0,(N)(S*1);A	E,S;B	S,64a;B$94489280513,M;B	M,(N)(S*1);K	O,O;Z	a0;B	N,72a;D	20(E),J;B	H,E
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	60a,E
B	m+0(FP),H
A	l2+16(FP),O
B	72a,N;B	64a,S;a0:D(E)(O*1),M;D	20(M),M;A	M,M;AB$0,(N)(M*1)
A	l0+8(FP),M
A	M,M;A(M)(N*1),J;D	20(J),M;A(M)(N*1),M;T$24,M;n	M,N;C(N),N;B	64(H),M;k	M,N;z	a5;B	56(H),M;v$4,N;B(M)(N*1),V;B	8(M)(N*1),F;B	Ty0(SB),N;k	V,N;U	a4;B(F),N;A	56a,O;W	G,G;A	E,S;B	H,E;A	S,H;r$-24;P	N;r$24
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;A	60a,J;D	4(J),F;R(H)(F*1),F;AE$6,F;AI	a3;B	64a,F;A(F)(H*1),G;D-1(G),O;A	O,(H)(F*1);I	G,$1;U	a3;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a2;a1:
c
a2:B	H,E;a3:A	52a,H;A	H,80(E)
c
a4:B	V,E;B	N,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);AN	E,E

TEXT ·Fn11621(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),H;A	H,60a;T$-16,H;A	H,68a;A	H,80(E);D	28(O),J;s$-8,J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;B	32(H),F;D	16(E),G
A	l2+16(FP),O
A	O,(F)(G*1);D	8(E),G;B$0,(F)(G*1);A	E,G;B$94489280513,N;B	N,(F)(G*1);K	O,O;Z	a0;A	E,64a;B	F,72a;D	20(E),J;B	H,E
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,E
B	m+0(FP),H
B	72a,F
A	l2+16(FP),O
a0:D(E)(O*1),G;D	20(G),G;A	G,G;AB$0,(F)(G*1);A	60a,G;D-8(G),N;A$262,(F)(N*1);A	68a,N;A	N,S;A	E,(F)(S*1);B	·_consts+880(SB),S;A(S)(F*1),S;T$32,S;A(S)(F*1),S;K	S,S;U	a1;W	F,F;Q	a3;a1:T$12,S;A(S)(F*1),S;K	S,S;U	a2;W	F,F;Q	a3;a2:T$4,S;A(S)(F*1),F;AD$31,F;a3:B	H,E
A	l0+8(FP),J
A	N,H;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11612(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
c
a5:A	60a,E;A	E,80(F)
c

TEXT ·Fn11633(SB),$80-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),H;n	·_consts+888(SB),H;D	28(G),F;s$-8,F;A(H),G;A	G,48a;A	J,(H);A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a1;A	E,52a;B	32(H),G;D	16(E),N
A	l3+20(FP),O
A	O,(G)(N*1);D	8(E),N;B$0,(G)(N*1);A	E,N;B	N,56a;B$94489280513,S;B	S,(G)(N*1);K	O,O;Z	a0;B	G,64a;D	20(E),J;B	H,E
A	l2+16(FP),H
B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	52a,E
B	m+0(FP),H
B	64a,G
A	l3+20(FP),O
B	56a,N;a0:D(E)(O*1),S;D	20(S),S;A	S,S;AB$0,(G)(S*1)
A	l1+12(FP),J
D	20(J),S;A(S)(G*1),S;T$44,S;n	S,G;C(G),G;B	64(H),S;k	S,G;z	a5;B	56(H),S;v$4,G;B(S)(G*1),M;B	8(S)(G*1),F;B	Ty2(SB),G;k	M,G;U	a4;B(F),G;W	O,O;A	E,N;B	H,E;A	N,H;r$-24;P	G;r$24
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;A	52a,J;D	4(J),F;R(H)(F*1),F;AE$6,F;AI	a3;B	56a,F;A(F)(H*1),G;D-1(G),O;A	O,(H)(F*1);I	G,$1;U	a3;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a2;a1:
c
a2:B	32(H),H;a3:n	·_consts+888(SB),H;A	48a,E;A	E,(H)
c
a4:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);AN	E,E

TEXT ·Fn11707(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	20(J),G;A(G)(F*1),G;K	G,G;Z	a0;T$16,J;A(J)(F*1),J;AC$4,G;Q	a3;a0:W	E,E;a1:
A E,r0+16(FP)
c
a2:T$-16,G;T$16,J;a3:D	8(J),O;A	O,O;R(O)(F*1),O;K	O,O;Z	a9;A	J,O;A(F)(O*1),O;I	H,O;Z	a9;D	20(O),N;A(N)(F*1),N;D	20(H),S;A(F)(S*1),S;I	S,N;U	a9;T$4,O;A(O)(F*1),O;D	4(H),N;A(N)(F*1),N;I	N,O;Z	aa;D	16(O),S;A(F)(S*1),S;D	16(N),M;A(F)(M*1),M;I	M,S;U	a9;K	S,S;U	a4;W	M,M;Q	a8;a4:T$20,O;T$20,N;Q	a6;a5:AM	S;u	O;u	N;a6:A	O,M;R(M)(F*1),M;A	N,V;R(V)(F*1),V;I	V,M;U	a7;I	S,$1;U	a5;W	M,M;Q	a8;a7:t	V,M;a8:K	M,M;Z	ab;a9:I	G,$16;U	a2;Q	a0;aa:A$1,E;Q	a1;ab:A$1,E;Q	a1

TEXT ·Fn11971(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B l2+16(FP),O
B	32(E),F;A	80(E),G;A	G,48a;D-32(G),O;A	O,56a;A	O,80(E);n	·_consts+896(SB),F;A(F),H;D-16(G),F;K	J,J;l	J,H;A	H,52a;A	F,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F
A	l1+12(FP),N
K	N,N;Z	a0;A	56a,G;A	G,S;A	N,(F)(S*1);T$4,N;A(N)(F*1),N;A	48a,S;D-24(S),M;T$-16,S;K$64,N;A$262,N;A$6,V;l	V,N;A	N,(F)(M*1);A(S)(F*1),H;B	·_consts+720(SB),N;A(F)(N*1),N;T$112,N;A(N)(F*1),O;A	52a,J;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn11630(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;a0:
B	l2+16(FP),N
AZ	N,N;Z	a1;A	48a,S;D-24(S),M;A$4,(F)(M*1);A	56a,G;A	G,M;B	N,(F)(M*1);D-16(S),N;A(F)(N*1),H;B	·_consts+720(SB),N;A(F)(N*1),N;T$108,N;A(F)(N*1),O;A	52a,J;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn11630(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;a1:A	48a,H;T$-16,H;A	H,60a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn11965(SB)
B	m+0(FP),H
I	40(H),$0;Z	a3;a2:W	E,E
A E,r0+24(FP)
c
a3:B	32(H),F;A	60a,J;A(J)(F*1),E;A	48a,F;A	F,80(H)
A E,r0+24(FP)
c

TEXT ·Fn12016(SB),$0-12
L
B m+0(FP),E
B	32(E),H;B	·_consts+904(SB),F;B(H)(F*1),E;k	E,$-1;U	a0;B	·_consts+880(SB),F;A(F)(H*1),F;K	F,F;U	a2;W	E,E;Q	a1;a0:
A E,r0+8(FP)
c
a1:
A E,r0+8(FP)
c
a2:D	12(F),J;A(J)(H*1),J;K	J,J;Z	a3;A	J,G;R(G)(H*1),G;I	G,$1;U	a4;a3:T$32,F;A(F)(H*1),F;K	F,F;U	a2;Q	a8;a4:A	F,F;A(F)(H*1),F;K	F,F;Z	a7;B	·_consts+192(SB),J;A(J)(H*1),J;K	J,J;Z	a5;D	24(F),J;R(J)(H*1),J;I	J,$149;U	a5;D	20(F),J;A(H)(J*1),J;K	J,J;U	a5;B	·_consts+912(SB),J;A(J)(H*1),J;K	J,J;U	a6;a5:T$20,F;A(H)(F*1),E;Q	a1;a6:D	20(J),F;A(F)(H*1),E
A E,r0+8(FP)
c
a7:D	68(J),F;A(F)(H*1),F;T$20,F;A(F)(H*1),E
A E,r0+8(FP)
c
a8:W	E,E;Q	a1

TEXT ·Fn12071(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),O;A	O,60a;D-16(O),F;A	F,68a;D	24(J),G;n	32(E),G;A	F,80(E);A(G),J;T$-4,O;W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn12068(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a3;I	E,$-1;Z	a5;B	32(F),G
A	l0+8(FP),N
T$12,N;A(N)(G*1),N;A	68a,O;A	O,S
A	l1+12(FP),M
A	M,(G)(S*1);A	60a,S;D-4(S),M;A(M)(G*1),M;A	M,64a;T$-12,S;A	M,(G)(S*1);s$-256,N;I	N,$2147483392;A$8192,J;A$16384,G;AW	G,J;B	F,E;A$9198612,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),H;A	64a,J;D	4(J),F;A(F)(H*1),F;AE$6,F;y	a0;B	E,F;Q	a5;a0:A	J,G;A(G)(H*1),O;D-1(O),N;A	N,(H)(G*1);I	O,$1;Z	a1;B	E,F;Q	a5;a1:AE$7,F;y	a2;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),F
Q	a5;a2:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a4;a3:
c
a4:B	H,F;a5:A	60a,E;A	E,80(F)
c

TEXT ·Fn1224(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),S;A	S,76a;D-16(S),M;A	M,80(E);D	28(J),V;A(F)(V*1),V;K	V,V;Z	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;Q	a1;a0:
A	H,l1+12(FP)
B	·_consts+96(SB),V;A(V)(F*1),V;D	16(J),X;A(X)(F*1),H;A	V,J;A$8939413,O;A$4,G;A$1,N;A	M,S;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn11640(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:
c
a2:B	32(F),H;D	8(E),J;A(J)(H*1),J;K$65280,J;Z	a4;R	BL,J;I	J,$10;U	a3;A	E,E;A(E)(H*1),E;D	17(E),J;R(H)(J*1),J;T$8,E;K	J,J;Z	a4;a3:A	E,J;A(H)(J*1),J;u(H)(J*1);a4:A	E,J;B(H)(J*1),J;T$8,E;A(E)(H*1),E
A	l1+12(FP),G
D	8(G),O;A	E,(H)(O*1);A	G,E;B	J,(H)(E*1);B	F,H;a5:A	76a,E;A	E,80(H)
c

TEXT ·Fn1225(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),S;A	S,76a;D-16(S),M;A	M,80(E);D	28(J),V;A(F)(V*1),V;K	V,V;Z	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;Q	a1;a0:
A	H,l1+12(FP)
B	·_consts+96(SB),V;A(V)(F*1),V;D	16(J),X;A(X)(F*1),H;A	V,J;A$8931317,O;A$4,G;A$1,N;A	M,S;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn11640(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:
c
a2:B	32(F),H;D	8(E),J;A(J)(H*1),J;K$65280,J;Z	a4;R	BL,J;I	J,$10;U	a3;A	E,E;A(E)(H*1),E;D	17(E),J;R(H)(J*1),J;T$8,E;K	J,J;Z	a4;a3:A	E,J;A(H)(J*1),J;u(H)(J*1);a4:A	E,J;B(H)(J*1),J;T$8,E;A(E)(H*1),E
A	l1+12(FP),G
D	8(G),O;A	E,(H)(O*1);A	G,E;B	J,(H)(E*1);B	F,H;a5:A	76a,E;A	E,80(H)
c

TEXT ·Fn1226(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),S;A	S,76a;D-16(S),M;A	M,80(E);D	28(J),V;A(F)(V*1),V;K	V,V;Z	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;Q	a1;a0:
A	H,l1+12(FP)
B	·_consts+96(SB),V;A(V)(F*1),V;D	16(J),X;A(X)(F*1),H;A	V,J;A$8933533,O;A$8,G;A$1,N;A	M,S;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn11640(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:
c
a2:B	32(F),H;D	8(E),J;A(J)(H*1),J;K$65280,J;Z	a4;R	BL,J;I	J,$10;U	a3;A	E,E;A(E)(H*1),E;D	17(E),J;R(H)(J*1),J;T$8,E;K	J,J;Z	a4;a3:A	E,J;A(H)(J*1),J;u(H)(J*1);a4:A	E,J;B(H)(J*1),J;T$8,E;A(E)(H*1),E
A	l1+12(FP),G
D	8(G),O;A	E,(H)(O*1);A	G,E;B	J,(H)(E*1);B	F,H;a5:A	76a,E;A	E,80(H)
c

TEXT ·Fn12377(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	12(H),G;A(G)(F*1),G;D	4(H),O;A(O)(F*1),O;D(O)(J*1),N;D	8(N),N;A	N,N;R(F)(N*1),S;D(G)(J*1),M;T	J,O;K	S,S;Z	a2;A(F)(N*1),N;K$65280,N;Z	a1;R	R8B,N;I	N,$10;U	a0;A	O,O;A(F)(O*1),O;D	17(O),N;R(N)(F*1),N;T$8,O;K	N,N;Z	a1;a0:A	O,N;A(F)(N*1),N;u(F)(N*1);a1:A	O,N;B(F)(N*1),N;T$8,O;A(O)(F*1),O;D(G)(J*1),J;D	8(J),J;A	J,J;A	O,(F)(J*1);A	M,J;B	N,(F)(J*1);Q	a3;a2:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,36a;A	J,G;B	G,40a;A	H,(F)(G*1);B E,(g);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),H
I	40(H),$0;U	a4;B	32(H),F
A	l0+8(FP),J
A	36a,G;D(G)(J*1),J;D	8(J),J;A	J,J;A$1,(F)(J*1);B	40a,J;A(J)(F*1),H;a3:D	28(H),E
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn12404(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	4(H),G;A(G)(F*1),G;D(G)(J*1),O;D	8(O),O;A	O,O;R(F)(O*1),O;T	J,G;I	O,$12;U	a0;A	G,N;A(F)(N*1),G;D	8(G),N;R(N)(F*1),O;a0:R	DIB,O;I	O,$4;U	a3;A	G,O;B(F)(O*1),N;AT	1(N),S;k	N,S;AV	a1;T$8,G;A$5,(F)(G*1);B$4890909195324358656,S;A$5,G;Q	a2;a1:T$8,G;A(F)(G*1),G;a2:B	S,(F)(O*1);D	12(H),O;A(O)(F*1),O;D(O)(J*1),N;D(O)(J*1),M;D	8(M),M;A	M,M;A	G,(F)(M*1);B	S,G;Af$32,S;D(O)(J*1),J;D	4(J),J;A	J,J;A	S,(F)(J*1);A	N,J;A	G,(F)(J*1);D	28(H),E
A E,r0+16(FP)
c
a3:
B	E,m+0(FP)
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn12403(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a4;W	E,E
A E,r0+16(FP)
c
a4:
A E,r0+16(FP)
c

TEXT ·Fn1248(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	12(J),N;D	40(J),S;D	8(J),M;A(F)(M*1),M;A	M,68a;A(N)(F*1),N;A	N,64a;A(S)(F*1),F;I	M,$1;Z	a0;A	F,60a;A	N,J;A$10,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn11214(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;U	a3;B	F,E;A	60a,F
A	l0+8(FP),J
A	64a,N;A	68a,M;a0:AE$5,F;y	a1;A$48,J;B E,(g);A J,8a;P ·gcasmFwdFn11413(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;B	32(H),H;A	68a,F;I	F,$1;Q	a2;a1:B E,(g);P ·gcasmFwdFn11439(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a4;B	32(H),H;A	68a,F;I	F,$1;a2:AR	DL;R	DL,F;D	8(E),J;B$0,(H)(J*1);D	40(E),G;B$0,(H)(G*1);D	32(E),G;B$0,(H)(G*1);D	24(E),G;B$0,(H)(G*1);D	16(E),G;B$0,(H)(G*1);A	E,G;B$0,(H)(G*1);D	12(E),G;A	F,(H)(G*1);A	64a,F;A	F,(H)(J*1);Q	a6;a3:B	F,E;W	J,J;A$2,H;A$8782241,O;A	J,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:B	32(F),H;W	E,E;a6:
A	l0+8(FP),F
A	F,F;A	E,(H)(F*1);K	E,E;A$-1,E;A$0,H;l	H,E
A E,r0+16(FP)
c

TEXT ·Fn12483(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,60a;D-16(O),N;A	N,80(E);A	J,N;B	N,64a;A	H,(F)(N*1);D	8(H),N;A(F)(N*1),N;A(N)(F*1),N;D	40(J),S;A(S)(F*1),G;D	12(H),S;T$4,J;T$-4,O;T(F)(S*1),G;A	N,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn12109(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a3;B	32(F),H;K	E,E;U	a0;B	64a,J;A(H)(J*1),H;Q	a2;a0:
A	l1+12(FP),J
D	4(J),G;A(G)(H*1),G;A	G,O;A(O)(H*1),O;D	4(G),N;A(N)(H*1),N;T$8,G;A(G)(H*1),G;D	8(E),S;A	G,(H)(S*1);D	4(E),S;A	N,(H)(S*1);A	E,N;A	O,(H)(N*1);K$65280,G;Z	a1;A	O,G;u(H)(G*1);a1:D	28(J),H;a2:A	60a,J;A	J,80(F);A	H,E
A E,r0+16(FP)
c
a3:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn12747(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	J,G;A	H,(F)(G*1);D	8(J),G;A(G)(F*1),F;A	F,52a;A$8,J;A$8990128,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A	52a,H;K	H,H;Z	a1;B	32(E),H
A	l1+12(FP),F
T$4,F;A(F)(H*1),H;A	H,48a;B E,(g);P ·gcasmFwdFn11437(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),F;A	E,G;B$111669149697,O;B	O,(F)(G*1);A	48a,G;A	G,O;B(F)(O*1),N;D	8(G),S;A(F)(S*1),S;D	24(E),M;A$0,(F)(M*1);D	16(E),M;A	S,(F)(M*1);D	8(E),S;B	N,(F)(S*1);A	52a,N;D	8(N),S;A$778,(F)(S*1);A	N,S;A	E,(F)(S*1);T$9,G;R(F)(G*1),G;K	G,G;U	a0;B	H,E;A	N,H;Q	a1;a0:A(F)(O*1),G;u(F)(G*1);B	H,E;A	N,H;a1:
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn12748(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn12476(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:
A E,r0+16(FP)
c

TEXT ·Fn12943(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	4(H),G;A(G)(F*1),G;D(J)(G*1),O;D	12(O),O;A	O,O;A(O)(F*1),O;T	J,G;I	O,$-1;Z	a2;B	·_consts+920(SB),G;A(F)(G*1),N;D-1(N),S;A	S,(F)(G*1);D	12(J),G;A(G)(F*1),G;T$68,G;A(G)(F*1),G;I	N,$1;U	a0;A	O,68a;A	G,64a;B	·_consts+920(SB),H;A$65536,(F)(H*1);B	120(E),H;B	128(E),F;B	712(H),H;B	E,J;B	F,E;r$-32;P	H;r$32
B	m+0(FP),E
B	32(E),F
A	l1+12(FP),H
A	l0+8(FP),J
A	64a,G;A	68a,O;a0:n	·_consts+928(SB),F;R(F),F;I	F,$1;U	a1;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn12112(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a3
A E,r0+16(FP)
c
a1:Am$28,O,H;D(H)(G*1),E;D	28(E),E
A E,r0+16(FP)
c
a2:A	G,G;A(G)(F*1),O;B	·_consts+192(SB),N;A	O,(F)(N*1);A$0,(F)(G*1);D	8(H),G;A(G)(F*1),G;A	G,60a;D	12(J),G;A(G)(F*1),G;T$68,G;A(G)(F*1),F;A	H,E;t	F,E;A$28,J;A E,(g);A J,4a;P Hp49(SB);C 8a,E
A	l0+8(FP),J
A	l1+12(FP),H
A	60a,O;A	E,G
B	m+0(FP),E
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn12896(SB);C 24a,E
B	m+0(FP),H
I	40(H),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:
A E,r0+16(FP)
c

TEXT ·Fn12996(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;D-16(G),O;A	O,80(E);A	J,N;A	H,(F)(N*1);D	4(H),S;A(S)(F*1),S;D	8(S),M;R(M)(F*1),M;I	M,$8;Z	aj;I	M,$10;U	a0;A	S,V;A(F)(V*1),S;D	16(S),V;R(V)(F*1),M;T$8,S;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,36a;B	N,40a;R	R10B,M;T$-2,M;C	M,M;k	M,$17;AJ	ag;AT ·Fn12996_jt138(SB),V;Q(V)(M*8);Y$0x0F;Y$0x1F;Y$0x80;j$0xC139A277;Y$0x0F;Y$0x1F;Y$0x80;j$0x3EC65D88;Q a1;Y$0x0F;Y$0x1F;Y$0x80;j$0xC13EF53D;Y$0x0F;Y$0x1F;Y$0x80;j$0x3EC10AC2;Q a2;Y$0x0F;Y$0x1F;Y$0x80;j$0xC14202E1;Y$0x0F;Y$0x1F;Y$0x80;j$0x3EBDFD1E;Q a3;Y$0x0F;Y$0x1F;Y$0x80;j$0xC1168C65;Y$0x0F;Y$0x1F;Y$0x80;j$0x3EE9739A;Q a4;Y$0x0F;Y$0x1F;Y$0x80;j$0xC1199F22;Y$0x0F;Y$0x1F;Y$0x80;j$0x3EE660DD;Q a5;Y$0x0F;Y$0x1F;Y$0x80;j$0xD09EFE10;Y$0x0F;Y$0x1F;Y$0x80;j$0x2F6101EF;Q a6;Y$0x0F;Y$0x1F;Y$0x80;j$0xD09BEB53;Y$0x0F;Y$0x1F;Y$0x80;j$0x2F6414AC;Q a7;Y$0x0F;Y$0x1F;Y$0x80;j$0xD0AA8FCD;Y$0x0F;Y$0x1F;Y$0x80;j$0x2F557032;Q a8;Y$0x0F;Y$0x1F;Y$0x80;j$0xD0B5E2AB;Y$0x0F;Y$0x1F;Y$0x80;j$0x2F4A1D54;Q ad;Y$0x0F;Y$0x1F;Y$0x80;j$0xD0AA8235;Y$0x0F;Y$0x1F;Y$0x80;j$0x2F557DCA;Q a9;Y$0x0F;Y$0x1F;Y$0x80;j$0xD0A768AC;Y$0x0F;Y$0x1F;Y$0x80;j$0x2F589753;Q aa;Y$0x0F;Y$0x1F;Y$0x80;j$0xD0AFAF99;Y$0x0F;Y$0x1F;Y$0x80;j$0x2F505066;Q ab;Y$0x0F;Y$0x1F;Y$0x80;j$0xD0AD79C2;Y$0x0F;Y$0x1F;Y$0x80;j$0x2F52863D;Q ac;Y$0x0F;Y$0x1F;Y$0x80;j$0xD0B2D1A1;Y$0x0F;Y$0x1F;Y$0x80;j$0x2F4D2E5E;Q ae;Y$0x0F;Y$0x1F;Y$0x80;j$0xCBB6CFD1;Y$0x0F;Y$0x1F;Y$0x80;j$0x3449302E;Q af;a1:A$8905609,S;Q	ah;a2:A$8879606,S;Q	ah;a3:A$8482294,S;Q	ah;a4:A$8524692,S;Q	ah;a5:A$8850815,S;Q	ah;a6:A$8423666,S;Q	ah;a7:A	S,S;A(S)(F*1),S;T$16,S;A(S)(F*1),S;T$4,S;A(S)(F*1),S;T$20,S;Q	ah;a8:A$8987399,S;Q	ah;a9:A$8952984,S;Q	ah;aa:A$8952703,S;Q	ah;ab:A$9017202,S;Q	ah;ac:A$9023364,S;Q	ah;ad:P Hp4(SB);Q	am;ae:A$8787396,S;Q	ah;af:A$8524527,S;Q	ah;ag:A$8793884,S;ah:
B	E,m+0(FP)
A	O,G;A	S,(F)(G*1);A$8753820,J;A	O,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13878(SB)
B	m+0(FP),F
I	40(F),$0;U	ai;B	32(F),H
A	l1+12(FP),J
T$12,J;A(J)(H*1),J
A	l0+8(FP),G
T	G,J;B	F,E;A	36a,G;B	40a,N;B	H,F;A	J,H;W	J,J;Q	al;ai:W	E,E
A E,r0+16(FP)
c
aj:T$12,H;A(H)(F*1),H;T	J,H;A	S,J;A(F)(J*1),J;T$16,J;A(F)(J*1),J;T$4,J;A(J)(F*1),J;A	H,O;A	J,(F)(O*1);D	4(J),O;R(F)(O*1),O;AE$6,O;y	ak;A$6,J;Q	al;ak:A	J,O;u(F)(O*1);A$262,J;al:T$8,H;A	J,(F)(H*1);A(F)(N*1),H;A	G,80(E);D	28(H),E
A E,r0+16(FP)
c
am:Q	am

TEXT ·Fn12998(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	J,G;B	G,56a;A	H,(F)(G*1);D	12(J),N;A(N)(F*1),S;T$12,S;A(F)(S*1),F;K	F,F;U	a0;W	J,J;A$8548889,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),H
A	l1+12(FP),F
T$12,F;A(H)(F*1),F
A	l0+8(FP),J
D(F)(J*1),F;D	8(F),F;A	F,F;A$0,(H)(F*1);B	56a,F;A(F)(H*1),E
A E,r0+16(FP)
c
a0:A	N,52a;A$8192,J;A$9041897,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:B	32(F),H
A	l1+12(FP),E
D	12(E),F;A(H)(F*1),F
A	l0+8(FP),J
D(J)(F*1),G;A	52a,O;A(O)(H*1),O;T$12,O;A(H)(O*1),O;T$4,O;A(O)(H*1),O;A	G,G;A	O,(H)(G*1);D	4(O),G;R(H)(G*1),G;AE$6,G;y	a3;A$6,G;Q	a4;a3:A	O,G;u(H)(G*1);A$262,G;a4:D(F)(J*1),F;D	8(F),F;A	F,F;A	G,(H)(F*1);B	·_consts+192(SB),F;A(F)(H*1),F;K	F,F;Z	a5;B	56a,F;A(F)(H*1),E
A E,r0+16(FP)
c
a5:T$28,E
A E,r0+16(FP)
c

TEXT ·Fn13242(SB),$48-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);W	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13221(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H
A	l0+8(FP),J
D	200(J),F;A(F)(H*1),F;K	F,F;Z	a1;D	6(F),G;R(G)(H*1),G;AE$6,G;y	a1;D-48(F),G;A	G,O;A(O)(H*1),N;D-1(N),S;A	S,(H)(O*1);I	N,$1;Z	a0;T$-44,F;A	F,F;A(F)(H*1),H;K$-1008,H;U	a1;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
Q	a1;a0:A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
a1:T$56,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
T$72,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H
A	l0+8(FP),J
D	96(J),F;R(F)(H*1),F;K	F,F;Z	a2;T$88,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H
A	l0+8(FP),J
a2:D	140(J),F;A(H)(F*1),F;I	F,$2;AI	a3;D	144(J),F;A	F,36a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H;A	36a,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
a3:B E,(g);A J,8a;P ·gcasmFwdFn13600(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:
c
a5:
c

TEXT ·Fn13245(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;D	48(J),F;A(F)(H*1),J;A	J,44a;D	64(J),F;R(F)(H*1),F;K	F,F;U	a0;D	48(J),F;A(H)(F*1),F;K	F,F;Z	a0;D	136(J),F;A(F)(H*1),F;K	F,F;U	a0;B E,(g);A J,8a;P ·gcasmFwdFn13228(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;A	44a,J;D	204(J),F;R(F)(H*1),G;AA$4,G;AB	SIB,(H)(F*1);a0:D	136(J),F;A(H)(F*1),F;K	F,F;Z	a2;D	148(J),G;A(G)(H*1),O;K	O,O;Z	a5;Q	a3;a1:W	E,E
A E,r0+16(FP)
c
a2:D	48(J),F;A(H)(F*1),H;K	H,H;A$-1,E;A$0,H;l	H,E
A E,r0+16(FP)
c
a3:D	48(O),F;A(F)(H*1),F;K	F,F;U	a2;B E,(g);A J,8a;P ·gcasmFwdFn13227(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a1;B	32(H),H;A	44a,J;Q	a2;a4:A	O,F;a5:D	136(F),O;A(O)(H*1),O;K	O,O;U	a4;D	148(F),O;A(O)(H*1),N;K	N,N;Z	a6;T$148,N;A$0,(H)(N*1);A$0,(H)(O*1);a6:A	J,(H)(O*1);A	F,(H)(G*1);A	F,O;Q	a3

TEXT ·Fn13280(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;B	·_consts+936(SB),G;A(G)(F*1),G;K	G,G;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	·_consts+648(SB),O;A(F)(O*1),O;A$8,N;Q	a2;a0:
c
a1:AM	G;T$12,N;a2:D(N)(O*1),S;D-8(S),S;A	S,S;A(F)(S*1),S;I	S,J;U	a3;A	N,44a;A	G,40a;D(N)(O*1),G;D-4(G),G;A	G,G;A(G)(F*1),F;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13275(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a4;B	32(F),G;B	·_consts+648(SB),N;A(G)(N*1),O;A	44a,N;D(N)(O*1),S;A	S,S;A(S)(G*1),M;D(E)(E*2),V;D(O)(V*4),V;D	8(V),V;A	V,V;A	M,(G)(V*1);A	E,(G)(S*1);B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
B	G,F;A	40a,G;a3:I	G,$1;U	a1;Q	a0;a4:
c

TEXT ·Fn13329(SB),$0-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;D	20(J),F;D	8(J),G;R(G)(E*1),G;A(F)(E*1),F;AE$2,G;y	a1;K	F,F;Z	a0;T$16,J;A(E)(J*1),J;T$8,J;W	G,G;Q	a8;a0:A	H,H;A$0,(E)(H*1)
c
a1:K	F,F;Z	a2;T$16,J;A(E)(J*1),J;T$8,J;W	G,G;Q	a4;a2:A	H,H;A$0,(E)(H*1)
c
a3:T$32,J;a4:A	J,O;R(O)(E*1),O;K	O,O;U	a5;u	G;I	F,G;U	a3;Q	a6;a5:A	H,H;A	G,(E)(H*1)
c
a6:A	F,G;Q	a5;a7:T$16,J;a8:A	J,O;R(O)(E*1),O;K	O,O;U	a5;u	G;I	F,G;U	a7;Q	a6

TEXT ·Fn13427(SB),$88-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
A	80(E),O;A	O,60a;D-16(O),F;A	F,68a;A	J,G;n	32(E),G;A	F,80(E);T$-4,O;A(G),F;A	F,56a;A	H,J;W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13419(SB);B 24a,E
B	m+0(FP),F
I	40(F),$0;U	a3;B	32(F),G;A	60a,N;D-4(N),S;A(S)(G*1),S;K	S,S;Z	a5;B	E,72a;A	S,64a;A	68a,O;A	O,M;A	56a,V;A	V,(G)(M*1);T$-12,N;A	S,(G)(N*1);B	F,E;A$2,J;A$9204944,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),H;A	64a,J;D	4(J),F;A(F)(H*1),F;AE$6,F;y	a0;B	E,F;A	60a,N;B	H,G;B	72a,E;Q	a5;a0:A	J,G;A(G)(H*1),O;D-1(O),N;A	N,(H)(G*1);I	O,$1;Z	a1;B	E,F;A	60a,N;B	H,G;B	72a,E;Q	a5;a1:AE$7,F;y	a2;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),G;B	72a,E;B	H,F;A	60a,N;Q	a5;a2:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a4;a3:W	E,E
A E,r0+32(FP)
c
a4:B	32(H),G;B	72a,E;B	H,F;A	60a,N;a5:AZ	E,E;AK	a6;A$-1,E;Q	a7;a6:
A	l2+16(FP),H
A	l3+20(FP),J
T	J,H;A	H,H;B	E,(G)(H*1);W	E,E;a7:A	N,80(F)
A E,r0+32(FP)
c

TEXT ·Fn13448(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
B	32(E),G;D-32(S),N;A	N,80(E);D	28(J),N;A(N)(G*1),N;K	N,N;U	a3;D	16(J),N;A(N)(G*1),N;D	48(N),S;A(S)(G*1),J;K	J,J;Z	a2;D	52(N),O;R(G)(O*1),N;K	N,N;U	a1;AB$1,(G)(O*1);D	64(J),O;A(O)(G*1),O;T$20,O;A(O)(G*1),O;K	O,O;Z	a1;B	64(E),G;C	O,O;k	G,O;z	a9;B	56(E),G;v$4,O;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty7(SB),G;k	N,G;U	a8;A	S,52a;B(F),H;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;B	·_consts+192(SB),O;A(O)(G*1),O;K	O,O;U	a4;A	52a,O;A(O)(G*1),J;a1:D	72(J),O;INCQ(G)(O*1);D	64(J),O;A(G)(O*1),O;T$16,O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a7;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty7(SB),G;k	N,G;U	a6;B(F),H;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;U	a5;B	H,E;Q	a4;a2:W	J,J;A$9022345,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;Q	a4;a3:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a5;B	H,E;a4:T$32,80(E)
c
a5:
c
a6:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn13449(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
B	32(E),G;D-32(S),N;A	N,80(E);D	28(J),N;A(N)(G*1),N;K	N,N;U	a3;D	16(J),N;A(N)(G*1),N;D	48(N),S;A(S)(G*1),J;K	J,J;Z	a2
A	H,l1+12(FP)
D	52(N),O;R(G)(O*1),N;K	N,N;U	a1;AB$1,(G)(O*1);D	64(J),O;A(O)(G*1),O;T$20,O;A(O)(G*1),O;K	O,O;Z	a1;B	64(E),G;C	O,O;k	G,O;z	a9;B	56(E),G;v$4,O;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty7(SB),G;k	N,G;U	a8;A	S,52a;B(F),H;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;B	·_consts+192(SB),O;A(O)(G*1),O;K	O,O;U	a4;A	52a,O;A(O)(G*1),J
A	l1+12(FP),H
a1:D	64(J),O;A(O)(G*1),O;T$4,O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a7;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty6(SB),G;k	N,G;U	a6;B(F),H;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;U	a5;B	32(H),F
A	l1+12(FP),J
T$8,J;K	E,E;A$3,E;A$2,G;l	G,E;A	E,(F)(J*1);B	H,E;Q	a4;a2:W	J,J;A$9022345,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;Q	a4;a3:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a5;B	H,E;a4:T$32,80(E)
c
a5:
c
a6:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn13484(SB),$80-12
L
B m+0(FP),E
B	32(E),F;A	80(E),J;D-288(J),N;A	N,80(E);B	·_consts+944(SB),S;A(S)(F*1),S;K	S,S;U	a0;W	H,H;Q	a6;a0:A	N,64a;AQ	a1;W	V,V;Q	a2;a1:B	·_consts+952(SB),M;B	·_consts+960(SB),V;A(V)(F*1),V;AM	S;Ak	S,V;T(F)(M*1),V;a2:
B	E,m+0(FP)
A	J,56a;D	4(V),N;A	V,S;n	F,S;w(S),S;D-272(J),M;D-256(J),V;A	V,68a;D-272(J),G;A(N)(F*1),N;A	N,60a;A	S,(F)(M*1);A	V,J;A$256,H;A$9575499,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37958(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;B	32(F),N;B	·_consts+968(SB),S;A(N)(S*1),S;A	60a,M;I	S,M;Z	a3;A	64a,G;A	G,S;A	M,(N)(S*1);A	56a,N;D(E)(N*1),J;D-256(J),J;D-256(E),H;Ag	H;B	F,E;A$9100818,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37958(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),N;B	E,F;a3:n	·_consts+976(SB),N;A(N),J;B	F,E;A	68a,H;W	O,O;B E,(g);A J,8a;A H,12a;B O,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:W	E,E
A E,r0+8(FP)
c
a5:B	F,E;A	56a,J;A$-1,H;a6:A	J,80(E);A	H,E
A E,r0+8(FP)
c

TEXT ·Fn13517(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	ad;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
D-32(S),G;B	32(E),N;A	G,80(E);A	J,F;Q	a2;a1:B	G,E
A	l1+12(FP),H
A	l0+8(FP),F
B	O,N;A	44a,J
A	l2+16(FP),O
a2:A	J,G;A(N)(G*1),J;K	J,J;Z	a7;B	64(E),G;C	O,N;k	G,N;z	ac;B	56(E),G;v$4,N;B(N)(G*1),S;B	8(N)(G*1),G;B	Ty10(SB),N;k	S,N;U	ab;A	J,44a;T$8,J;A	J,40a;B(G),O;B	G,F;r$-16;P	O;r$16
B	m+0(FP),G
I	40(G),$0;U	a6;B	32(G),O;K	E,E;Z	a1;A	44a,J;D	4(J),N;A(N)(O*1),N;A	J,S;A(S)(O*1),S
A	l0+8(FP),M
D	16(M),V;K	N,N;A	M,X;l	N,M;A	M,M;A	S,(O)(M*1);K	S,S;A	X,M;l	S,X;D	4(X),S;A	N,(O)(S*1);A(V)(O*1),N;K	N,N;Z	a3;B	64(G),O;C	N,N;k	O,N;z	aa;B	56(G),O;v$4,N;B(N)(O*1),E;B	8(N)(O*1),F;B	Ty7(SB),O;k	E,O;U	a9;B(F),H;B	G,E;A	40a,J;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),O;A	44a,J;B	E,G
A	l0+8(FP),M
a3:D	20(M),H;R(O)(H*1),H;K	H,H;Z	a4;B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),F;Q	a5;a4:B	G,E;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;U	a6;B	32(H),F;a5:
A	l0+8(FP),E
T$8,E;AM(F)(E*1);Q	a8;a6:
c
a7:B	E,H;a8:T$32,80(H)
c
a9:B	O,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	S,E;B	N,J;B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);ad:Q	ad

TEXT ·Fn13562(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,60a;D-32(O),G;A	G,64a;A	G,80(E);A	J,G;B	G,72a;u(F)(G*1);D	16(J),G;A	G,68a;A(G)(F*1),G;T$4,G;A(G)(F*1),G;D-12(O),N;A	H,(F)(N*1);D-16(O),N;A	G,(F)(N*1);T$-16,O;A$8192,J;A$9045022,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;B	72a,F;A(F)(H*1),G;D-1(G),O;A	O,(H)(F*1);I	G,$1;U	a3;A	G,56a;A	68a,F;A(F)(H*1),H;A	H,52a
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F;B	·_consts+192(SB),G;A(F)(G*1),G;K	G,G;Z	a0;A	56a,H;I	H,$1;Q	a3;a0:A	52a,G;T$4,G;A(G)(F*1),G;A	60a,N;T$-28,N
A	l1+12(FP),S
A	S,(F)(N*1);A	64a,O;A	O,N;A	G,(F)(N*1);W	J,J;A$9200340,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:A	56a,H;I	H,$1;B	F,E;a3:A	60a,H;A	H,80(E);AP	CL;R	CL,E
A E,r0+16(FP)
c

TEXT ·Fn1359(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,60a;D-32(O),G;A	G,68a;A	G,80(E);D	28(J),G;A(G)(F*1),J;D-12(O),G;D-4(O),N;A	N,(F)(G*1);D-16(O),G;D-8(O),N;A	N,(F)(G*1);T$-16,O;A$8635180,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;I	E,$-1;Z	a3;B	32(F),G
A	l0+8(FP),N
T$16,N;A(N)(G*1),N;D-16(N),S;A	S,M;A(M)(G*1),M;K	M,M;U	a0;T$16,N;A(N)(G*1),N;T$4,N;A(N)(G*1),N;A	68a,O;A	O,S;A	N,(G)(S*1);B	F,E;W	J,J;A$9202913,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a2;Q	a3;a0:A	S,64a;A	M,O;A(O)(G*1),J;A	60a,O;T$-8,O;A(O)(G*1),H;B	F,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15389(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;U	a1;B	F,E;A$11,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;U	a2;Q	a3;a1:A	E,J
A	l1+12(FP),H
A	64a,O;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn1735(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:
c
a3:A	60a,E;A	E,80(F)
c

TEXT ·Fn13758(SB),$40-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),G;K	J,J;U	a0;B	·_consts+1000(SB),N;A(G)(N*1),N;K	N,N;AV	a1;u	N;Q	a8;a0:I	J,$1;U	a1;B	·_consts+1000(SB),N;A(G)(N*1),N;K	N,N;AV	a1;W	F,F;Q	a3;a1:
c
a2:B	G,E
A	l1+12(FP),H
B	O,G;A	N,F
A	l2+16(FP),O
a3:B	·_consts+984(SB),N;B	·_consts+992(SB),S;B	64(E),M;C	H,V;A(G)(N*1),N;A(G)(S*1),G;k	M,V;z	a6;B	56(E),S;v$4,V;B(V)(S*1),M;B	8(V)(S*1),S;B	Ty10(SB),J;k	M,J;U	a5;A	F,24a;B(S),M;Ak	F,G;D(G)(N*1),J;A	O,H;B	S,F;P	M
B	m+0(FP),G
I	40(G),$0;U	a4;K	E,E;U	a1;B	32(G),O;A	24a,N;u	N;B	·_consts+1000(SB),S;A(O)(S*1),S;I	S,N;AQ	a2;Q	a1;a4:
c
a5:B	M,E;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:B	32(G),S;B	G,E
A	l1+12(FP),H
B	S,G;A	O,N
A	l2+16(FP),O
a8:B	·_consts+984(SB),S;B	·_consts+992(SB),M;B	64(E),V;C	H,X;A(G)(S*1),S;A(G)(M*1),G;k	V,X;z	aa;B	56(E),M;v$4,X;B(X)(M*1),V;B	8(X)(M*1),F;B	Ty10(SB),J;k	V,J;U	a9;A	N,28a;B(F),M;T$-2,N;Ak	G,N;D(N)(S*1),J;A	O,H;P	M
B	m+0(FP),G
I	40(G),$0;U	a4;K	E,E;U	a1;A	28a,O;AM	O;I	O,$2;AK	a7;Q	a1;a9:B	V,E;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);AN	E,E

TEXT ·Fn13822(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;B	·_consts+104(SB),G;A(F)(G*1),G;B	·_consts+112(SB),N;A	G,(F)(N*1);D-36(J),G;A	G,G;A(G)(F*1),G;K	G,G;Z	a0
B	E,m+0(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
D-40(J),N;A	N,N;A(N)(F*1),N;AC$5,G;Q	a2;a0:B	·_consts+104(SB),E;A(F)(E*1),E;A	H,H;A	E,(F)(H*1);B	·_consts+112(SB),H;A(F)(H*1),H;A	O,J;t	E,H;AY$4,H;A	H,(F)(J*1)
c
a1:T$-32,G;T$32,N;a2:D	8(N),S;A	S,S;R(F)(S*1),S;K	S,S;Z	a4;B	·_consts+112(SB),S;A(F)(S*1),S;B	·_consts+120(SB),M;A(F)(M*1),M;I	M,S;U	a3;A	N,36a;A	G,32a;A$28090392,J;B E,(g);A J,8a;P ·gcasmFwdFn13218(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),F;B	·_consts+112(SB),H;A(F)(H*1),S
A	l1+12(FP),H
A	32a,G
A	l2+16(FP),O
A	36a,N;a3:A	S,S;A	N,(F)(S*1);B	·_consts+112(SB),S;A(F)(S*1),S;T$8,S;A$13,(F)(S*1);B	·_consts+112(SB),S;T$16,(F)(S*1);a4:I	G,$32;U	a1;Q	a0;a5:
c

TEXT ·Fn13831(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,60a;D-16(O),G;A	G,80(E);D	28(J),N;A(N)(F*1),J;A	G,N;D-4(O),S;A	S,(F)(N*1);A$8391991,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;I	E,$-1;Z	a5;B	32(F),G;A	60a,N;D-4(N),S;A(S)(G*1),S;D	8(S),M;R(M)(G*1),M;I	M,$10;U	a0;A	S,V;A(V)(G*1),S;D	16(S),V;R(V)(G*1),M;T$8,S;a0:R	R10B,M;I	M,$8;U	a3
A	l0+8(FP),M
T$16,M;A(M)(G*1),H;A	S,S;A(S)(G*1),J;D-48(H),S;R(S)(G*1),S;A	J,M;AD$3,M;AE$2,S;AI	a1;D-40(H),S;A(S)(G*1),S;D-44(H),V;A(V)(G*1),V;AA	M,V;D(S)(V*4),V;A	V,V;A(V)(G*1),V;I	V,$-1;U	a8;W	M,M;Q	a7;a1:D-36(H),S;A(G)(S*1),S;k	S,M;z	a2;D-40(H),S;AC$4,M;T(G)(S*1),M;D	8(M),S;R(S)(G*1),G;K	G,G;U	a7;a2:W	E,E;Q	a6;a3:B	F,E;A$8521776,J;W	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13878(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
c
a5:A	60a,E;A	E,80(F)
c
a6:K	E,E;Z	a5;T$-56,H;AA$1,H;B	F,E;A$1,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13817(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;Q	a5;a7:A	M,E;Q	a6;a8:D(V)(S*1),X;D	16(X),X;A	X,X;B(G)(X*1),X;D(V)(S*1),d;k	X,M;U	a9;D(V)(S*1),X;D	24(X),X;A	X,X;A(G)(X*1),X;K	X,X;Z	aa;a9:D(V)(S*1),V;D	12(V),V;A	V,V;A(V)(G*1),V;I	V,$-1;U	a8;W	M,M;Q	a7;aa:A	d,E;Q	a6

TEXT ·Fn14010(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,68a;D-16(G),N;A	N,80(E);D-4(G),N;A	H,(F)(N*1);A	80(E),N;T$-16,N;A	N,80(E);B	·_consts+1008(SB),S;B	·_consts+1016(SB),M;A(M)(F*1),M;A(S)(F*1),F;A	F,76a;K	M,M;Z	a1
A	J,l0+8(FP)
A	H,l1+12(FP)
A	N,72a;A	M,J;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37943(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;n	·_consts+1024(SB),F;R(F),F;AE$0,F;y	a0;B	120(E),F;B	128(E),N;B	376(F),F;B	E,J;W	H,H;A	H,O;A	H,G;B	N,E;r$-32;P	F;r$32;A	72a,O;A	O,F
B	m+0(FP),N
n	32(N),F;A	E,(F);B	N,E;A	76a,J;A$9160673,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn37939(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a2;a0:A$9614983,J;A$2,H;A$1,O;A	76a,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37951(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a2
A	l1+12(FP),H
A	76a,F
A	l0+8(FP),J
a1:A	H,O;A	J,H;A	F,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn38011(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a2;A$10,J;A	76a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37942(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;A	68a,E;A	E,80(F)
c
a2:
c

TEXT ·Fn14046(SB),$136-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	J,G;B	G,104a;A(G)(F*1),J;K	J,J;Z	a2;A	J,52a;A$9718121,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37992(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	52a,O;D(E)(O*1),N;A	N,N;R(N)(G*1),S;K	S,S;Z	a0;AB$0,(G)(N*1);D(E)(O*1),N;D	1(N),N;K	O,O;Q	a1;a0:K	O,O;A$0,N;a1:B	104a,S;A	N,(G)(S*1);B	F,E
A	l1+12(FP),H
A	O,J;B	S,G
A	l2+16(FP),O
a2:Z	a3;D	8(H),F;A	F,68a;D	4(H),N;A	N,60a;Q	a5;a3:W	E,E
A E,r0+24(FP)
c
a4:B	F,E;a5:A	J,72a;A$47,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	E,O;R(O)(G*1),O;I	O,$47;Z	a6;W	E,E;a6:K	E,E;Z	a7;A	E,N;AB$0,(G)(N*1);D	1(E),N;Q	ac;a7:B	104a,O;A(O)(G*1),J;K	J,J;Z	aa;A	J,92a;B	F,E;A$9718121,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37992(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	92a,O;D(E)(O*1),N;A	N,N;R(N)(G*1),S;K	S,S;Z	a8;AB$0,(G)(N*1);D(E)(O*1),N;D	1(N),N;K	O,O;Q	a9;a8:K	O,O;A$0,N;a9:B	104a,S;A	N,(G)(S*1);A	O,J;B	S,O;aa:U	a4;Q	a3;ab:A	S,N;ac:D	1(N),S;A	N,M;n	G,M;w(M),M;R	R10B,V;I	V,$32;U	ad;A	S,N;Q	ac;ad:D-14(M),X;I	X,$-6;AJ	ab;I	V,$43;U	ae;A$1,E;Q	af;ae:I	V,$45;U	ag;W	E,E;af:A	S,V;n	G,V;w(V),M;Q	ah;ag:A$1,E;A	N,S;ah:D-48(M),N;I	N,$9;AJ	ai;u	S;W	H,H;Q	d8;ai:W	H,H;aj:B	G,112a
A	l2+16(FP),N
A	N,N;A	H,S;Ag	H;A	72a,M;A	M,M;B	M,96a;n	G,M;B	M,120a;K	E,E;l	H,S;A	S,(G)(N*1);B	F,E
A	l1+12(FP),J
W	H,H;A$128,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB);B	120a,F;w(F),F;D-48(F),G;I	G,$9;z	ak;A	60a,F;A	72a,N
A	l1+12(FP),S
B	112a,M;Q	b7;ak:A	72a,N;D	1(N),S;B	112a,M;n	M,S;w(S),S;D-48(S),V;I	V,$9;z	al;A$1,E;Q	ar;al:I	F,$48;U	am;A	60a,F
A	l1+12(FP),S
Q	b7;am:D	2(N),G;n	M,G;w(G),G;D-48(G),V;T	F,F;D(F)(F*4),F;D(S)(F*1),X;D(S)(F*1),F;D-528(F),F;I	V,$10;y	an;D(X)(X*1),S;D(S)(S*4),S;D(G)(S*1),F;D-5328(F),F;an:I	F,$255;z	ao;A	60a,F
A	l1+12(FP),S
Q	b7;ao:I	V,$10;y	ap;A$3,E;Q	aq;ap:A$2,E;aq:A	F,G;ar:A	60a,F;A	F,S;AB	SIB,(M)(S*1);D(N)(E*1),G;A	G,S;R(S)(M*1),S;I	S,$46;Z	as
A	l1+12(FP),S
Q	b7;as:D(N)(E*1),S;D	1(S),S;A	S,S;n	M,S;w(S),S;D-48(S),V;I	V,$9;z	at
A	l1+12(FP),S
Q	b7;at:D(N)(E*1),X;D	2(X),X;A	X,X;n	M,X;w(X),X;D-48(X),d;I	d,$9;z	au;A$1,E;Q	b0;au:I	S,$48;U	av
A	l1+12(FP),S
Q	b7;av:D(N)(E*1),V;D	3(V),V;A	V,V;n	M,V;w(V),V;D-48(V),d;T	S,S;D(S)(S*4),S;D(X)(S*1),f;D(X)(S*1),S;D-528(S),S;I	d,$10;y	aw;D(f)(f*1),X;D(X)(X*4),X;D(V)(X*1),S;D-5328(S),S;aw:I	S,$255;z	ax
A	l1+12(FP),S
Q	b7;ax:I	d,$10;y	ay;A$3,E;Q	az;ay:A$2,E;az:A	S,V;b0:
A	l1+12(FP),S
D	5(S),X;AB	R11B,(M)(X*1);D(G)(E*1),V;D	1(V),V;A	V,V;R(V)(M*1),V;D(G)(E*1),X;I	V,$46;U	b7;D(G)(E*1),V;D	2(V),V;A	V,V;n	M,V;w(V),V;D-48(V),d;I	d,$9;AJ	b7;D(G)(E*1),f;D	3(f),f;A	f,f;n	M,f;w(f),f;D-48(f),H;I	H,$9;z	b1;A$1,E;Q	b5;b1:I	V,$48;Z	b7;D(G)(E*1),G;D	4(G),G;A	G,G;n	M,G;w(G),G;D-48(G),d;T	V,V;D(V)(V*4),V;D(f)(V*1),E;D(f)(V*1),V;D-528(V),V;I	d,$10;y	b2;D(E)(E*1),f;D(f)(f*4),f;D(G)(f*1),V;D-5328(V),V;b2:I	V,$255;AJ	b7;I	d,$10;y	b3;A$3,E;Q	b4;b3:A$2,E;b4:A	V,d;b5:D	6(S),G;AB	R13B,(M)(G*1);D(X)(E*1),G;D	2(G),G;A	G,G;R(G)(M*1),G;D(X)(E*1),V;I	G,$46;U	b7;D(X)(E*1),G;D	3(G),G;A	G,G;n	M,G;w(G),G;D-48(G),d;I	d,$9;AJ	b7;D(X)(E*1),f;D	4(f),f;A	f,f;n	M,f;w(f),f;D-48(f),H;I	H,$9;AJ	ba;I	G,$48;Z	b7;D(X)(E*1),X;D	5(X),X;A	X,X;n	M,X;w(X),X;D-48(X),d;T	G,G;D(G)(G*4),G;D(f)(G*1),E;D(f)(G*1),G;D-528(G),G;I	d,$10;y	b6;D(E)(E*1),f;D(f)(f*4),f;D(X)(f*1),G;D-5328(G),G;b6:I	G,$255;z	b8;b7:W	G,G;Q	bc;b8:I	d,$10;y	b9;A$3,E;Q	bb;b9:A$2,E;Q	bb;ba:A	d,G;A$1,E;bb:D	7(S),X;AB	SIB,(M)(X*1);D(V)(E*1),G;D	3(G),G;A	G,G;R(G)(M*1),G;K	G,G;AR	SIB;R	SIB,G;bc:I	G,$1;Z	bg;B	96a,G;R(G)(M*1),G;I	G,$58;U	be;D	1(N),V;R(M)(V*1),V;I	V,$58;U	bd;D	1(N),J;Q	bf;bd:
B	m+0(FP),E
A	68a,O;W	G,G;Q	d5;be:A	N,J;bf:
B	m+0(FP),E
A	80(E),N;D-16(N),V;A$-1,H;W	O,O;Q	bj;bg:A$1,E;bh:A	S,H;AG	E,(M)(H*1);A$1,E
A E,r0+24(FP)
c
bi:D	1(f),O;A	G,J;A	X,G;bj:R	SIB,X;I	X,$58;AR	R12B;R	R12B,X;K	H,H;Ay	R13B;R	R13B,d;K	X,d;U	bs;w	SIB,G;D-48(G),X;I	X,$10;AI	bk;AA$32,G;D-97(G),X;I	X,$5;AJ	c1;D-87(G),X;bk:D	1(J),G;n	M,G;w(G),G;D-48(G),f;I	f,$10;AI	bl;AA$32,G;D-97(G),f;I	f,$5;AJ	bq;D-87(G),f;bl:AC$4,X;D	2(J),G;n	M,G;w(G),G;D-48(G),F;T	f,X;I	F,$10;AI	bn;AA$32,G;D-97(G),F;I	F,$5;z	bm;A	60a,F;A$2,G;Q	br;bm:D-87(G),F;bn:AC$4,X;D	3(J),G;n	M,G;w(G),G;D-48(G),f;T	X,F;I	f,$10;AI	bp;AA$32,G;D-97(G),X;I	X,$5;z	bo;A$3,G;A	F,X;A	60a,F;Q	br;bo:D-87(G),f;bp:AC$4,F;D(f)(F*1),X;A	60a,F;A$4,G;Q	br;bq:A$1,G;br:A	O,f;s$7,O;T	O,O;AA	V,O;A	O,O;AG	X,(M)(O*1);D(J)(G*1),X;A	X,X;R(X)(M*1),X;K	X,X;Z	bx;I	f,$7;Z	bw;I	X,$58;U	bt;D(J)(G*1),X;D	1(X),X;A	X,X;R(X)(M*1),X;D(J)(G*1),G;D	1(G),G;Q	bi;bs:A	O,G;s$7,O;D(O)(O*1),X;AA	V,X;A	X,X;AG$0,(M)(X*1);D	1(J),X;R(M)(X*1),X;D	1(J),d;K	X,X;Z	c2;I	G,$7;Z	c1;A	G,f;A	d,G;A	f,H;Q	bi;bt:I	X,$46;Z	bu;A	68a,O;W	G,G;Q	d5;bu:I	f,$5;SETLS	SIB;R	SIB,G;K	G,d;Z	bv;A	68a,O;W	G,G;Q	d5;bv:D	1(f),O;A	O,G;s$7,G;T	G,G;AA	V,G;A	G,G;AG$0,(M)(G*1);K	X,X;Q	bz;bw:A	68a,O;W	G,G;Q	d5;bx:K	H,H;Aa	by;K	X,X;A	f,O;Q	bz;by:I	f,$7;U	c0;K	X,X;A	f,O;bz:AR	SIB;R	SIB,G;K	H,H;Aa	c5;Q	c3;c0:A	68a,O;W	G,G;Q	d5;c1:A	68a,O;W	G,G;Q	d5;c2:A	G,O;A	O,H;A	d,J;A$1,G;c3:A	N,64a;A	V,56a;A	J,84a;A	G,80a;A	O,X;t	H,O;D(O)(O*1),d;D(N)(H*2),f;D-16(f),f;D(N)(H*2),H;I	d,$-2;Z	c4;A	f,76a;A	X,88a;D(O)(O*1),O;D	2(O),O;D(X)(X*1),F;t	F,H;D-2(H),J;A	f,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB)
B	m+0(FP),E
A	60a,F;A	84a,J;A	80a,G;A	64a,N
A	l1+12(FP),S
B	112a,M;A	56a,V;A	88a,X;A	76a,f;c4:I	X,$6;AQ	c5;D-7(X),F;Ag	F;I	F,$1;A$1,G;CMOVLLE	G,F;D(F)(F*1),O;A	f,J;W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB)
B	m+0(FP),E
A	60a,F;A	64a,N
A	l1+12(FP),S
B	112a,M;A	56a,V;A	80a,G;A	84a,J;c5:A	V,O;q(O)(M*1),O;A	O,V;AC$8,O;AD$8,V;AA	O,V;A	68a,O;A	O,X;AG	V,(M)(X*1);D-14(N),V;q(V)(M*1),V;A	V,X;AC$8,V;AD$8,X;AA	V,X;D	10(S),V;AG	X,(M)(V*1);D-12(N),V;q(V)(M*1),V;A	V,X;AC$8,V;AD$8,X;AA	V,X;D	12(S),V;AG	X,(M)(V*1);D-10(N),V;q(V)(M*1),V;A	V,X;AC$8,V;AD$8,X;AA	V,X;D	14(S),V;AG	X,(M)(V*1);D-8(N),V;q(V)(M*1),V;A	V,X;AC$8,V;AD$8,X;AA	V,X;D	16(S),V;AG	X,(M)(V*1);D-6(N),V;q(V)(M*1),V;A	V,X;AC$8,V;AD$8,X;AA	V,X;D	18(S),V;AG	X,(M)(V*1);D-4(N),V;q(V)(M*1),V;A	V,X;AC$8,V;AD$8,X;AA	V,X;D	20(S),V;AG	X,(M)(V*1);T$-2,N;q(N)(M*1),N;A	N,X;AC$8,N;AD$8,X;AA	N,X;D	22(S),N;AG	X,(M)(N*1);K	G,G;U	d4;A	J,G;n	M,G;w(G),G;D-48(G),X;I	X,$9;z	c6;W	G,G;Q	d5;c6:D	1(J),d;n	M,d;w(d),d;D-48(d),f;I	f,$9;z	c7;A$1,H;Q	cd;c7:I	G,$48;U	c8;W	G,G;Q	d5;c8:D	2(J),X;n	M,X;w(X),X;D-48(X),f;T	G,G;D(G)(G*4),G;D(d)(G*1),H;D(d)(G*1),G;D-528(G),G;I	f,$10;y	c9;D(H)(H*1),d;D(d)(d*4),d;D(X)(d*1),G;D-5328(G),G;c9:I	G,$255;z	ca;W	G,G;Q	d5;ca:I	f,$10;y	cb;A$3,H;Q	cc;cb:A$2,H;cc:A	G,X;cd:AB	R12B,(M)(V*1);D(H)(J*1),G;A	G,V;R(V)(M*1),V;I	V,$46;Z	ce;W	G,G;Q	d5;ce:D(H)(J*1),V;D	1(V),V;A	V,V;n	M,V;w(V),V;D-48(V),X;I	X,$9;z	cf;W	G,G;Q	d5;cf:D(H)(J*1),d;D	2(d),d;A	d,d;n	M,d;w(d),d;D-48(d),f;I	f,$9;z	cg;A$1,H;Q	cm;cg:I	V,$48;U	ch;W	G,G;Q	d5;ch:D(H)(J*1),X;D	3(X),X;A	X,X;n	M,X;w(X),X;D-48(X),f;T	V,V;D(V)(V*4),V;D(d)(V*1),H;D(d)(V*1),V;D-528(V),V;I	f,$10;y	ci;D(H)(H*1),d;D(d)(d*4),d;D(X)(d*1),V;D-5328(V),V;ci:I	V,$255;z	cj;W	G,G;Q	d5;cj:I	f,$10;y	ck;A$3,H;Q	cl;ck:A$2,H;cl:A	V,X;cm:D	21(S),V;AB	R12B,(M)(V*1);D(G)(H*1),V;D	1(V),V;A	V,V;R(V)(M*1),V;D(G)(H*1),X;I	V,$46;Z	cn;W	G,G;Q	d5;cn:D(G)(H*1),V;D	2(V),V;A	V,V;n	M,V;w(V),V;D-48(V),d;I	d,$9;z	co;W	G,G;Q	d5;co:D(G)(H*1),f;D	3(f),f;A	f,f;n	M,f;w(f),f;D-48(f),J;I	J,$9;z	cp;A$1,H;Q	cv;cp:I	V,$48;U	cq;W	G,G;Q	d5;cq:D(G)(H*1),G;D	4(G),G;A	G,G;n	M,G;w(G),G;D-48(G),d;T	V,V;D(V)(V*4),V;D(f)(V*1),H;D(f)(V*1),V;D-528(V),V;I	d,$10;y	cr;D(H)(H*1),f;D(f)(f*4),f;D(G)(f*1),V;D-5328(V),V;cr:I	V,$255;z	cs;W	G,G;Q	d5;cs:I	d,$10;y	ct;A$3,H;Q	cu;ct:A$2,H;cu:A	V,d;cv:AB	R13B,(M)(N*1);D(X)(H*1),G;D	2(G),G;A	G,G;R(G)(M*1),G;D(X)(H*1),N;I	G,$46;Z	cw;W	G,G;Q	d5;cw:D(X)(H*1),G;D	3(G),G;A	G,G;n	M,G;w(G),G;D-48(G),V;I	V,$9;z	cx;W	G,G;Q	d5;cx:D(X)(H*1),d;D	4(d),d;A	d,d;n	M,d;w(d),d;D-48(d),f;I	f,$9;AJ	d2;I	G,$48;U	cy;W	G,G;Q	d5;cy:D(X)(H*1),V;D	5(V),V;A	V,V;n	M,V;w(V),V;D-48(V),X;T	G,G;D(G)(G*4),G;D(d)(G*1),f;D(d)(G*1),G;D-528(G),G;I	X,$10;y	cz;D(f)(f*1),d;D(d)(d*4),d;D(V)(d*1),G;D-5328(G),G;cz:I	G,$255;z	d0;W	G,G;Q	d5;d0:I	X,$10;y	d1;A$3,H;Q	d3;d1:A$2,H;Q	d3;d2:A	V,G;A$1,H;d3:D	23(S),V;AB	SIB,(M)(V*1);D(N)(H*1),G;D	3(G),G;A	G,G;R(G)(M*1),G;K	G,G;AR	SIB;R	SIB,G;Q	d5;d4:A$1,G;d5:I	G,$1;Z	d6;B	E,F;B	M,G;Q	a7;d6:A$2,E;Q	bh;d7:u	S;A	M,H;d8:D(H)(H*1),M;D(M)(M*4),M;t	N,M;A	S,N;n	G,N;w(N),N;T$-48,N;I	N,$10;AI	d7;A	M,H;Q	aj

TEXT ·Fn14226(SB),$80-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;D	144(J),F;A(F)(H*1),G;K	G,G;Z	a0;A	F,68a;D	100(J),O;D	76(J),N;A(N)(H*1),S;A(O)(H*1),M;Ag	S;I	M,S;Z	a5;A	O,64a;A	N,60a;W	G,G;W	S,S;Q	a7;a0:D	140(J),F;A(F)(H*1),G;I	G,$-1;Z	a1;A	F,68a;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn14353(SB);C 16a,E
B	m+0(FP),E
B	32(E),H;A	68a,F;A$-1,(H)(F*1)
A	l0+8(FP),J
a1:D	136(J),F;A	F,68a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	68a,F;A$0,(H)(F*1)
A	l0+8(FP),F
D	100(F),G;A(G)(H*1),O;K	O,O;Z	a2;A	G,68a;A$4,J;W	O,O;Q	a4;a2:T$96,F;A	F,68a;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	68a,F;B$0,(H)(F*1)
A	l0+8(FP),F
T$104,F;A	F,68a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	68a,F;A$0,(H)(F*1)
A	l0+8(FP),F
T$112,F;A	F,68a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),F
D	128(F),G;B$0,(H)(G*1);D	120(F),G;B$0,(H)(G*1);A	68a,G;B$0,(H)(G*1);T$64,F;A	F,68a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),H;A	68a,F;B$0,(H)(F*1)
c
a3:A	56a,J;T$12,J;A	F,O
A	l0+8(FP),F
a4:A	O,44a;A	J,56a;T$96,F;A	F,64a;A(H)(F*1),F;D(J)(F*1),F;D-4(F),F;A	F,F;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	64a,F;A(F)(H*1),F;A	56a,G;T	G,F;A	F,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	44a,F;u	F;A	68a,G;A(G)(H*1),O;I	O,F;AJ	a3
A	l0+8(FP),F
Q	a2;a5:A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	68a,F;A$0,(H)(F*1)
A	l0+8(FP),J
Q	a0;a6:A	52a,O;T$12,O;A	O,G;A	F,S;A	68a,F;a7:A	S,48a;A	G,52a;A(H)(F*1),F;T	G,F;A	F,F;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	48a,F;u	F;A	64a,G;A(G)(H*1),O;A	60a,N;T(H)(N*1),O;I	O,F;AJ	a6;A	68a,F;A(F)(H*1),G;Q	a5

TEXT ·Fn1451(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,56a;D-32(O),G;A	G,68a;A	G,80(E);D	28(J),G;A(G)(F*1),J;D-12(O),G;D-4(O),N;A	N,(F)(G*1);D-16(O),G;D-8(O),N;A	N,(F)(G*1);T$-16,O;A$8635180,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;I	E,$-1;Z	a2;B	32(F),N
A	l0+8(FP),S
T$16,S;A(S)(N*1),J;D-16(J),S;A	S,M;A(M)(N*1),M;K	M,M;U	a0;D	16(J),G;A(G)(N*1),G;T$4,G;A(G)(N*1),G;A	68a,O;A	O,S;A	G,(N)(S*1);B	F,E;W	J,J;A$9202913,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a1;Q	a2;a0:A	J,64a;A	M,M;A(M)(N*1),H;A	H,60a;A	56a,M;D-8(M),V;A(V)(N*1),O;T$-4,M;A(M)(N*1),G;B	F,E;A	S,J;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn1446(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;K	E,E;Z	a2;B	32(F),G;A	64a,N;T$-12,N;A	N,N;A(N)(G*1),O;A	60a,J;A	E,H;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn1450(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:
c
a2:A	56a,E;A	E,80(F)
c

TEXT ·Fn14511(SB),$48-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),F;A	96(E),G;A	F,O;t	G,F;I	F,$65536;Aa	a3;D-32(O),F;B	32(E),G;A	F,80(E);K	H,H;Z	a2;D	28(H),F;A(F)(G*1),F;K	F,F;Z	a2;A	F,F;A(F)(G*1),F;I	F,$61;U	a0;B	·_consts+1040(SB),F;T	J,F;u(G)(F*1);Q	a2;a0:D-62(F),O;I	O,$14;z	a2;I	F,$77;Z	a1;I	F,$118;U	a2;a1:B	·_consts+1048(SB),F;T	J,F;u(G)(F*1);a2:D	12(H),F;A(F)(G*1),F;K	F,F;Z	a5
B	E,m+0(FP)
A	J,l0+8(FP)
Q	a6;a3:P Hp4(SB);a4:AN	E,E;Q	a4;a5:T$32,80(E)
c
a6:A	80(E),O;A	96(E),N;A	O,S;t	N,O;I	O,$65536;Aa	ad;D-32(S),O;A	O,80(E);K	F,F;Z	a9;D	28(F),O;A(G)(O*1),O;K	O,O;Z	a9;A	O,O;A(G)(O*1),O;I	O,$61;U	a7;B	·_consts+1040(SB),O;T	J,O;u(G)(O*1);Q	a9;a7:D-62(O),N;I	N,$14;z	a9;I	O,$77;Z	a8;I	O,$118;U	a9;a8:B	·_consts+1048(SB),O;T	J,O;u(G)(O*1);a9:D	12(F),O;A(G)(O*1),O;K	O,O;Z	ac;A	F,36a;Q	ab;aa:
A	l0+8(FP),J
A	G,O;ab:A	O,32a;A	O,H;B E,(g);A J,8a;A H,12a;P ·Fn14511(SB)
B	m+0(FP),E
B	32(E),F;A	32a,G;T$8,G;A(G)(F*1),G;K	G,G;U	aa
A	l0+8(FP),J
B	F,G;A	36a,F;ac:T$32,80(E);T$8,F;A(G)(F*1),F;K	F,F;U	a6;Q	a5;ad:P Hp4(SB);ae:AN	E,E;Q	ae

TEXT ·Fn14559(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	J,J;Z	a0;B	32(E),F;D	12(J),S;A(S)(F*1),S;K	S,S;U	a8;a0:W	F,F;a1:
B	E,m+0(FP)
A	O,l2+16(FP)
K	F,F;Z	a2
A	J,l0+8(FP)
A$565,G;W	N,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),E
I	40(E),$0;U	a3
A	l0+8(FP),J
A	l2+16(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14716(SB)
B	m+0(FP),F
I	40(F),$0;U	a3
c
a2:
A	H,l1+12(FP)
A$566,G;W	N,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),F
I	40(F),$0;U	a3;B	32(F),E
A	l1+12(FP),H
Q	a5;a3:
c
a4:A	H,F;A(F)(E*1),H;a5:K	H,H;Z	a4;D	28(H),F;A(F)(E*1),F;K	F,F;Z	a4;A	F,F;A(F)(E*1),F;I	F,$48;U	a4;D	4(H),F;A(F)(E*1),J
A	l2+16(FP),G
D	4(G),O;A	J,(E)(O*1);A	G,(E)(F*1);D	8(G),F;A	H,(E)(F*1);A	H,F;A(F)(E*1),F;A	G,J;A	F,(E)(J*1);A(O)(E*1),J;K	J,J;Z	a6;T$8,J;A	G,(E)(J*1);a6:T$12,F;A(F)(E*1),J;I	J,H;U	a7;A	G,(E)(F*1);a7:
c
a8:D	44(S),M;A(M)(F*1),M;I	M,$1;Z	a9;T$8,S;A(S)(F*1),S;K	S,S;U	a8;Q	a0;a9:A	S,F;Q	a1

TEXT ·Fn14571(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	H,G;A(F)(G*1),G;T$-5,G;AS$31,G;I	G,$3;AQ	a2;K	G,G;Z	a1;I	G,$3;U	a5;D	416(J),G;A(G)(F*1),G;D-1(G),N;I	N,$4;y	a0;B	·_consts+1056(SB),N;D(N)(G*1),G;D-1(G),G;A	G,G;R(F)(G*1),F;Q	a3;a0:D	8(H),G;A(F)(G*1),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14616(SB)
B	m+0(FP),F
I	40(F),$0;U	a8
c
a1:A$4,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn14572(SB)
B	m+0(FP),F
I	40(F),$0;U	a8
c
a2:I	G,$8;Z	a7;I	G,$17;U	a4;A$2,F;a3:A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn14572(SB)
B	m+0(FP),F
I	40(F),$0;U	a8
c
a4:I	G,$30;Z	a6;a5:D	8(H),G;A(F)(G*1),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14616(SB)
B	m+0(FP),F
I	40(F),$0;U	a8
c
a6:A$8,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn14572(SB)
B	m+0(FP),F
I	40(F),$0;U	a8
c
a7:A$1,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn14572(SB)
B	m+0(FP),F
I	40(F),$0;Z	a9;a8:
c
a9:
c

TEXT ·Fn14574(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	484(J),G;A(G)(F*1),G;K	G,G;Z	a0;D	924(J),E;A(E)(F*1),E;T$28,H;A	E,(F)(H*1);Q	a3;a0:D	32(H),G;A(G)(F*1),O;K	O,O;Z	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,76a;D	924(J),H;A	H,68a;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn14573(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),G;K	E,E;Z	a1
A	l1+12(FP),H
T$28,H;A	E,(G)(H*1);Q	a3;a1:A	76a,O;A(O)(G*1),J;K	J,J;Z	a3;A	J,72a;B	F,E;A$45,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	E,O;R(G)(O*1),O;I	O,$45;A$0,O;AW	E,O;K	O,O;Z	a3;A	72a,N;t	N,O;K	O,O;AV	a3
A	l0+8(FP),J
D	416(J),N;A(N)(G*1),N;K	N,N;Z	a3;A	76a,N;A(N)(G*1),O;B	F,E;A$24002656,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·Fn14571(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;A	76a,G;A(G)(F*1),O
A	l0+8(FP),J
A	68a,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn14573(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),S
A	l1+12(FP),O
D	28(O),M;A	E,(S)(M*1);B	F,E
A	l0+8(FP),J
A	O,H;A$564,G;W	N,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:
c
a3:
c

TEXT ·Fn14700(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
A	80(E),F;A	96(E),S;A	F,M;t	S,F;I	F,$65536;Aa	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
D-32(M),F;B	32(E),S;A	F,80(E);Q	a3;a0:P Hp4(SB);a1:AN	E,E;Q	a1;a2:A	M,O;a3:D	8(O),F;A(S)(F*1),M;A	M,68a;D	28(O),V;A(V)(S*1),V;K	V,V;Z	a4;A	V,V;A(S)(V*1),V;I	V,$103;Z	a5;a4:D	12(O),F;A(S)(F*1),O;K	O,O;Z	ae;u	N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·Fn14700(SB)
B	m+0(FP),E
I	40(E),$0;U	af;B	32(E),S
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l4+24(FP),N
A	68a,M;Q	ae;a5:K	G,G;Z	ad;D	4(O),V;A(V)(S*1),X;K	X,X;Z	a6;D	8(X),d;A	M,(S)(d*1);a6:K	M,M;Z	a7;D	4(M),d;A	X,(S)(d*1);a7:A	O,X;A(S)(X*1),d;K	d,d;Z	aa;D	12(d),f;A(S)(f*1),N;I	N,O;U	a8;A	M,(S)(f*1);a8:T$16,d;A(S)(d*1),f;I	f,O;Z	a9
A	l4+24(FP),N
Q	aa;a9:A(V)(S*1),f;A	f,(S)(d*1)
A	l4+24(FP),N
aa:A$0,(S)(F*1);B$0,(S)(X*1);A	H,(S)(X*1);D	16(H),F;A(S)(F*1),X;A	X,(S)(V*1);K	X,X;Z	ab;D	8(X),V;A	O,(S)(V*1);A	O,(S)(F*1);Q	ac;ab:D	12(H),V;A	O,(S)(V*1);A	O,(S)(F*1);ac:A$611,G;W	N,N;A	H,F;A	O,H;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),E
I	40(E),$0;U	af;B	32(E),S
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l4+24(FP),N
A	68a,M;Q	ae;ad:A$577,G;W	N,N;A	H,F;A	O,H;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),E
I	40(E),$0;U	af;B	32(E),S
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l4+24(FP),N
A	68a,M;ae:K	M,M;U	a2;T$32,80(E)
c
af:
c

TEXT ·Fn14799(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	O,O;Aa	a1;B	32(E),F;Z	a0;D	8(J),G;A	H,E;W	N,N;W	S,S;Q	a6;a0:W	E,E;W	G,G;Q	a3;a1:W	E,E;a2:
A E,r0+24(FP)
c
a3:D(J)(E*4),J;D	4(J),J;A	J,J;R(J)(F*1),J;D(H)(E*4),H;A	H,H;A(H)(F*1),H;Ak	J,H;T	G,H;a4:AD$3,H;A	H,E;Q	a2;a5:T$8,G;T$8,H;a6:D-4(G),M;A	M,M;R(M)(F*1),M;A	H,V;A(V)(F*1),V;A	G,X;R(X)(F*1),X;D	4(H),d;A	d,d;A(d)(F*1),d;Ak	V,M;T	M,N;Ak	d,X;T	X,N;T$2,S;D	1(O),M;s$-2,M;I	M,S;U	a5;AE$0,O;y	a7;A	N,H;Q	a4;a7:A	E,H;A	S,E;A	N,G;Q	a3

TEXT ·Fn149(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;D	16(H),N;A(N)(F*1),N;I	N,$1;U	a0;D	20(H),N;R(F)(N*1),N;T$-100,N;I	N,$21;AJ	a4;C	N,N;A	H,S;B	N,H;A$1,M;AC	H,M;K$2130485,M;U	a2;A	S,H;Q	a4;a0:I	N,$4;U	a1;D	20(H),N;A(F)(N*1),N;I	N,$1937334628;Z	a2;Q	a4;a1:I	N,$6;U	a4;D	20(H),N;A(F)(N*1),N;D	24(H),S;A	S,S;q(F)(S*1),S;W$1702260329,N;W$29810,S;AA	S,N;K	N,N;U	a4;a2:K	G,G;U	a3;W	E,E;Q	a5;a3:D	8(G),H;A$0,(F)(H*1);A	G,H;B$0,(F)(H*1);W	E,E
A E,r0+24(FP)
c
a4:
B	E,m+0(FP)
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13568(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;a5:
A E,r0+24(FP)
c
a6:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn1490(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,56a;D-48(O),G;A	G,64a;A	G,80(E);D	28(J),G;A(G)(F*1),J;D-28(O),G;D-8(O),N;A	N,(F)(G*1);D-32(O),G;D-4(O),N;A	N,(F)(G*1);T$-32,O;A$9208792,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ae;I	E,$-1;Z	af;B	32(F),N;A	56a,S;D-4(S),M;A(M)(N*1),J;A	J,60a;D	16(J),M;A	M,68a;A(M)(N*1),V;I	V,$11;U	a1;T$20,J;B	F,E;A$11,H;A$8747646,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;U	a0;A$1,E;Q	a8;a0:A	68a,S;A(S)(N*1),V;A	60a,J;A	56a,S;A	68a,M;a1:I	V,$10;U	a3;T$20,J;B	F,E;A$10,H;A$8747635,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;U	a2;A$2,E;Q	a8;a2:A	68a,S;A(S)(N*1),V;A	60a,J;A	56a,S;A	68a,M;a3:I	V,$9;U	a5;T$20,J;B	F,E;A$9,H;A$9006939,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;U	a4;A$3,E;Q	a8;a4:A	68a,S;A(S)(N*1),V;A	60a,J;A	56a,S;a5:I	V,$8;Z	a6;A$-1,E;Q	a9;a6:T$20,J;B	F,E;A$8,H;A$9006521,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;Z	a7;A	56a,S;A$-1,E;Q	a9;a7:A$4,E;a8:A	56a,G;D-12(G),S;A	S,S;A	E,(N)(S*1);A	G,S;W	E,E;a9:K	E,E;Z	ad
A	l0+8(FP),G
T$16,G;A(N)(G*1),G;D-16(G),M;A	M,M;A(N)(M*1),M;K	M,M;Z	ac;T$-12,G;A	G,G;A(N)(G*1),G;K	G,G;Z	aa;T$4,G;A(N)(G*1),G;K	G,G;U	ab;aa:A$10401464,G;ab:T$9,G;R(N)(G*1),H;B	F,E;A$12,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;U	ae;Q	af;ac:T$16,G;A(N)(G*1),G;T$4,G;A(N)(G*1),G;A	64a,O;A	O,S;A	G,(N)(S*1);B	F,E;W	J,J;A$9202913,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	ae;Q	af;ad:D-12(S),G;A(N)(G*1),H;D-8(S),G;A(N)(G*1),O;B	F,E
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn1491(SB)
B	m+0(FP),F
I	40(F),$0;Z	af;ae:
c
af:A	56a,E;A	E,80(F)
c

TEXT ·Fn15097(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;B	32(E),O;I	G,$65536;AK	a0;P Hp4(SB);Q	ae;a0:D-32(N),G;A	G,80(E);K	J,J;Z	a5;A	J,G;A(G)(O*1),N;D-1(N),S;A	S,(O)(G*1);I	N,$1;AQ	a5
B	E,m+0(FP)
A	J,l0+8(FP)
D	20(J),G;A(G)(O*1),G;K	G,G;Z	a1;A	G,J;B E,(g);A J,8a;P ·Fn15097(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),O
A	l0+8(FP),J
a1:D	4(J),G;A(G)(O*1),G;K	G,G;Z	a2;B	·_consts+1064(SB),N;n	N,O;C(O),O;B	64(E),N;k	N,O;z	ad;B	56(E),N;v$4,O;B(O)(N*1),S;B	8(O)(N*1),F;B	Ty7(SB),O;k	S,O;U	ac;B(F),H;A	G,J;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),O
A	l0+8(FP),J
a2:D	16(J),G;A(G)(O*1),G;K	G,G;U	a9;Q	a4;a3:
c
a4:n	·_consts+1064(SB),O;C(O),G;B	64(E),O;k	O,G;z	a7;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty7(SB),G;k	N,G;U	a6;B(F),H;r$-16;P	H;r$16
B	m+0(FP),H
I	40(H),$0;U	a3;B	H,E;a5:T$32,80(E)
c
a6:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:
A	l0+8(FP),J
B	G,O;A	44a,G;a9:A	G,N;A(O)(N*1),N;B	·_consts+1064(SB),S;n	S,O;C(O),O;B	64(E),S;k	S,O;z	ab;B	56(E),S;v$4,O;B(O)(S*1),M;B	8(O)(S*1),F;B	Ty7(SB),O;k	M,O;U	aa;A	N,44a;B(F),H;A	G,J;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),G;A	44a,O;K	O,O;U	a8
A	l0+8(FP),J
B	G,O;Q	a4;aa:B	M,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	S,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);ad:P	Tbnd(SB);ae:Q	ae

TEXT ·Fn1521(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D-16(J),G;A	G,G;A(F)(G*1),G;A(G)(F*1),N;K	N,N;Z	a3;B	·_consts+104(SB),N;A(F)(N*1),N;B	·_consts+112(SB),S;A	N,(F)(S*1);B	·_consts+112(SB),N;A(F)(N*1),N;B	·_consts+120(SB),S;A(S)(F*1),S;A(G)(F*1),G;I	S,N;U	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,60a;A$28090392,J;B E,(g);A J,8a;P ·gcasmFwdFn13218(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),F;B	·_consts+112(SB),H;A(F)(H*1),N
A	l1+12(FP),H
A	l0+8(FP),J
A	60a,G
A	l2+16(FP),O
a0:D	8(N),S;A$776,(F)(S*1);A	N,N;T$16,G;A	G,(F)(N*1);B	·_consts+112(SB),G;T$16,(F)(G*1);B	·_consts+104(SB),G;A(F)(G*1),G;A	H,H;A	G,(F)(H*1);B	·_consts+112(SB),H;A(F)(H*1),H;A	O,O;t	G,H;AY$4,H;A	H,(F)(O*1);D	24(J),H;A(H)(F*1),H;K	H,H;U	a1;D	16(J),H;A(H)(F*1),H;T$24,H;A(H)(F*1),H;K	H,H;Z	a2;a1:B E,(g);A J,8a;P ·gcasmFwdFn13540(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4
A E,r0+24(FP)
c
a2:W	E,E
A E,r0+24(FP)
c
a3:B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13542(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:
A E,r0+24(FP)
c

TEXT ·Fn15262(SB),$40-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	J,J;Z	a3;B	32(E),F;D	32(J),G;A(F)(G*1),G;K	G,G;Z	a2;D	288(J),G;A$1,(F)(G*1);A	H,G;s$256,H;D	208(J),O;A	H,N;AD$8,H;D	360(J),S;A	G,M;s$74000869,G;K	H,H;AR	R11B;R	R11B,V;A	V,(F)(O*1);A(S)(F*1),O;s$6889572,O;AA	O,G;A	G,(F)(S*1);K	N,N;Z	a0;A	J,G;A(G)(F*1),G;T$72,G;A$10349,(F)(G*1);a0:AE$19,M;y	a1;D	296(J),G;A(G)(F*1),G;K	G,G;Z	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,J;W	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15099(SB)
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),J
a1:D	364(J),E;A$0,(F)(E*1)
c
a2:D	288(J),E;A	H,G;s$1,H;A	H,(F)(E*1);A	G,E;AD$1,G;D	16(J),H;A	G,O;s$1,G;A	G,(F)(H*1);D	268(J),H;A	E,G;AD$7,E;s$1,E;A	E,(F)(H*1);D	104(J),E;A	G,H;AD$4,G;s$1,G;A	G,(F)(E*1);D	360(J),E;A(E)(F*1),G;s$8087648,G;A	H,N;s$133921791,H;AA	G,H;A	H,(F)(E*1);D	276(J),E;s$6,O;A	N,H;AD$24,N;s$8,N;AA	O,N;A	N,(F)(E*1);AU	H;D	364(J),E;A	H,G;AD$12,H;s$1,H;A	H,(F)(E*1);D	208(J),E;AD$8,G;s$1,G;A	G,(F)(E*1)
c
a3:
c

TEXT ·Fn15278(SB),$112-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;D-32(F),X;D-1(H),d;C	d,d;B	32(E),f;A	X,80(E);k	d,$117;AJ	br;AT ·Fn15278_jt50(SB),G;Q(G)(d*8);Y$0x0F;Y$0x1F;Y$0x80;j$0xFAFEDB27;Y$0x0F;Y$0x1F;Y$0x80;j$0x050124D8;Q a0;Y$0x0F;Y$0x1F;Y$0x80;j$0xF26E481E;Y$0x0F;Y$0x1F;Y$0x80;j$0x0D91B7E1;Q de;Y$0x0F;Y$0x1F;Y$0x80;j$0xFB0117CA;Y$0x0F;Y$0x1F;Y$0x80;j$0x04FEE835;Q a1;Y$0x0F;Y$0x1F;Y$0x80;j$0xFB0F8AFD;Y$0x0F;Y$0x1F;Y$0x80;j$0x04F07502;Q a2;Y$0x0F;Y$0x1F;Y$0x80;j$0xFB126AC0;Y$0x0F;Y$0x1F;Y$0x80;j$0x04ED953F;Q a3;Y$0x0F;Y$0x1F;Y$0x80;j$0x79C6FF6E;Y$0x0F;Y$0x1F;Y$0x80;j$0x86390091;Q a4;Y$0x0F;Y$0x1F;Y$0x80;j$0x79C3E94B;Y$0x0F;Y$0x1F;Y$0x80;j$0x863C16B4;Q a5;Y$0x0F;Y$0x1F;Y$0x80;j$0x79CCFC20;Y$0x0F;Y$0x1F;Y$0x80;j$0x863303DF;Q a6;Y$0x0F;Y$0x1F;Y$0x80;j$0x79CA18F7;Y$0x0F;Y$0x1F;Y$0x80;j$0x8635E708;Q a7;Y$0x0F;Y$0x1F;Y$0x80;j$0x79D2524C;Y$0x0F;Y$0x1F;Y$0x80;j$0x862DADB3;Q a8;Y$0x0F;Y$0x1F;Y$0x80;j$0x79D01C75;Y$0x0F;Y$0x1F;Y$0x80;j$0x862FE38A;Q a9;Y$0x0F;Y$0x1F;Y$0x80;j$0x79D881F8;Y$0x0F;Y$0x1F;Y$0x80;j$0x86277E07;Q aa;Y$0x0F;Y$0x1F;Y$0x80;j$0x79D5796D;Y$0x0F;Y$0x1F;Y$0x80;j$0x862A8692;Q ab;Y$0x0F;Y$0x1F;Y$0x80;j$0x79B02352;Y$0x0F;Y$0x1F;Y$0x80;j$0x864FDCAD;Q ac;Y$0x0F;Y$0x1F;Y$0x80;j$0x79AD1095;Y$0x0F;Y$0x1F;Y$0x80;j$0x8652EF6A;Q ad;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B6BAC85;Y$0x0F;Y$0x1F;Y$0x80;j$0x9494537A;Q ae;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B6EBBDC;Y$0x0F;Y$0x1F;Y$0x80;j$0x94914423;Q af;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B71097D;Y$0x0F;Y$0x1F;Y$0x80;j$0x948EF682;Q ag;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B740470;Y$0x0F;Y$0x1F;Y$0x80;j$0x948BFB8F;Q ah;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B77215F;Y$0x0F;Y$0x1F;Y$0x80;j$0x9488DEA0;Q ai;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B7D2BA9;Y$0x0F;Y$0x1F;Y$0x80;j$0x9482D456;Q aj;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B7F684C;Y$0x0F;Y$0x1F;Y$0x80;j$0x948097B3;Q ak;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B82853B;Y$0x0F;Y$0x1F;Y$0x80;j$0x947D7AC4;Q al;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B8597F8;Y$0x0F;Y$0x1F;Y$0x80;j$0x947A6807;Q am;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F3E719E;Y$0x0F;Y$0x1F;Y$0x80;j$0x90C18E61;Q an;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F3B54AF;Y$0x0F;Y$0x1F;Y$0x80;j$0x90C4AB50;Q ao;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F3841F2;Y$0x0F;Y$0x1F;Y$0x80;j$0x90C7BE0D;Q ap;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F36054F;Y$0x0F;Y$0x1F;Y$0x80;j$0x90C9FAB0;Q aq;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F49BDB0;Y$0x0F;Y$0x1F;Y$0x80;j$0x90B6424F;Q ar;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F46B1BF;Y$0x0F;Y$0x1F;Y$0x80;j$0x90B94E40;Q as;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F43BD98;Y$0x0F;Y$0x1F;Y$0x80;j$0x90BC4267;Q at;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F4187C1;Y$0x0F;Y$0x1F;Y$0x80;j$0x90BE783E;Q au;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F552858;Y$0x0F;Y$0x1F;Y$0x80;j$0x90AAD7A7;Q av;Y$0x0F;Y$0x1F;Y$0x80;j$0x6F522D65;Y$0x0F;Y$0x1F;Y$0x80;j$0x90ADD29A;Q aw;Y$0x0F;Y$0x1F;Y$0x80;j$0x87C6422D;Y$0x0F;Y$0x1F;Y$0x80;j$0x7839BDD2;Q ax;Y$0x0F;Y$0x1F;Y$0x80;j$0x87C0DB03;Y$0x0F;Y$0x1F;Y$0x80;j$0x783F24FC;Q ay;Y$0x0F;Y$0x1F;Y$0x80;j$0x87C317A6;Y$0x0F;Y$0x1F;Y$0x80;j$0x783CE859;Q az;Y$0x0F;Y$0x1F;Y$0x80;j$0x87D18AD9;Y$0x0F;Y$0x1F;Y$0x80;j$0x782E7526;Q b0;Y$0x0F;Y$0x1F;Y$0x80;j$0x87D4A462;Y$0x0F;Y$0x1F;Y$0x80;j$0x782B5B9D;Q b1;Y$0x0F;Y$0x1F;Y$0x80;j$0x87CC6B0D;Y$0x0F;Y$0x1F;Y$0x80;j$0x783394F2;Q b2;Y$0x0F;Y$0x1F;Y$0x80;j$0x87CEA0E4;Y$0x0F;Y$0x1F;Y$0x80;j$0x78315F1B;Q b3;Y$0x0F;Y$0x1F;Y$0x80;j$0x87DD10B1;Y$0x0F;Y$0x1F;Y$0x80;j$0x7822EF4E;Q b4;Y$0x0F;Y$0x1F;Y$0x80;j$0x87DFFE0C;Y$0x0F;Y$0x1F;Y$0x80;j$0x782001F3;Q b5;Y$0x0F;Y$0x1F;Y$0x80;j$0x8D0A8E2E;Y$0x0F;Y$0x1F;Y$0x80;j$0x72F571D1;Q b6;Y$0x0F;Y$0x1F;Y$0x80;j$0x8D077B71;Y$0x0F;Y$0x1F;Y$0x80;j$0x72F8848E;Q b7;Y$0x0F;Y$0x1F;Y$0x80;j$0x8D108E46;Y$0x0F;Y$0x1F;Y$0x80;j$0x72EF71B9;Q b8;Y$0x0F;Y$0x1F;Y$0x80;j$0x8D0D7EEF;Y$0x0F;Y$0x1F;Y$0x80;j$0x72F28110;Q b9;Y$0x0F;Y$0x1F;Y$0x80;j$0x8CFF15EE;Y$0x0F;Y$0x1F;Y$0x80;j$0x7300EA11;Q ba;Y$0x0F;Y$0x1F;Y$0x80;j$0x8CFBFFCB;Y$0x0F;Y$0x1F;Y$0x80;j$0x73040034;Q bb;Y$0x0F;Y$0x1F;Y$0x80;j$0x8D052DD0;Y$0x0F;Y$0x1F;Y$0x80;j$0x72FAD22F;Q bc;Y$0x0F;Y$0x1F;Y$0x80;j$0x8D221B02;Y$0x0F;Y$0x1F;Y$0x80;j$0x72DDE4FD;Q bd;Y$0x0F;Y$0x1F;Y$0x80;j$0x8D1F04DF;Y$0x0F;Y$0x1F;Y$0x80;j$0x72E0FB20;Q be;Y$0x0F;Y$0x1F;Y$0x80;j$0x7F0B303F;Y$0x0F;Y$0x1F;Y$0x80;j$0x80F4CFC0;Q bf;Y$0x0F;Y$0x1F;Y$0x80;j$0x7F0E42FC;Y$0x0F;Y$0x1F;Y$0x80;j$0x80F1BD03;Q bg;Y$0x0F;Y$0x1F;Y$0x80;j$0x7F115FEB;Y$0x0F;Y$0x1F;Y$0x80;j$0x80EEA014;Q bh;Y$0x0F;Y$0x1F;Y$0x80;j$0x7F147CDA;Y$0x0F;Y$0x1F;Y$0x80;j$0x80EB8325;Q bi;Y$0x0F;Y$0x1F;Y$0x80;j$0x7EFFE0C7;Y$0x0F;Y$0x1F;Y$0x80;j$0x81001F38;Q bj;Y$0x0F;Y$0x1F;Y$0x80;j$0x7F02F6EA;Y$0x0F;Y$0x1F;Y$0x80;j$0x80FD0915;Q bk;Y$0x0F;Y$0x1F;Y$0x80;j$0x7F060641;Y$0x0F;Y$0x1F;Y$0x80;j$0x80F9F9BE;Q bl;Y$0x0F;Y$0x1F;Y$0x80;j$0x7F08F702;Y$0x0F;Y$0x1F;Y$0x80;j$0x80F708FD;Q bm;Y$0x0F;Y$0x1F;Y$0x80;j$0x7EF48051;Y$0x0F;Y$0x1F;Y$0x80;j$0x810B7FAE;Q bn;Y$0x0F;Y$0x1F;Y$0x80;j$0xA0542738;Y$0x0F;Y$0x1F;Y$0x80;j$0x5FABD8C7;Q c7;Y$0x0F;Y$0x1F;Y$0x80;j$0x7EF78FA8;Y$0x0F;Y$0x1F;Y$0x80;j$0x81087057;Q bo;Y$0x0F;Y$0x1F;Y$0x80;j$0x82DDEE8C;Y$0x0F;Y$0x1F;Y$0x80;j$0x7D221173;Q bp;Y$0x0F;Y$0x1F;Y$0x80;j$0x82DBB1E9;Y$0x0F;Y$0x1F;Y$0x80;j$0x7D244E16;Q bq;a0:A$8647430,G;Q	df;a1:A$8394469,G;Q	df;a2:A$8488001,G;Q	df;a3:A$8883099,G;Q	df;a4:A$8883134,G;Q	df;a5:A$8884539,G;Q	df;a6:A$8661031,G;Q	df;a7:A$8487946,G;Q	df;a8:A$8836601,G;Q	df;a9:A$8836639,G;Q	df;aa:A$8507920,G;Q	df;ab:A$9577189,G;Q	df;ac:A$8938179,G;Q	df;ad:A$9577214,G;Q	df;ae:A$8857146,G;Q	df;af:A$9599145,G;Q	df;ag:A$9581444,G;Q	df;ah:A$9039009,G;Q	df;ai:A$8580054,G;Q	df;aj:A$9039038,G;Q	df;ak:A$9038932,G;Q	df;al:A$9038962,G;Q	df;am:A$8937370,G;Q	df;an:A$8913724,G;Q	df;ao:A$8731552,G;Q	df;ap:A$8730778,G;Q	df;aq:A$8730860,G;Q	df;ar:A$9038819,G;Q	df;as:A$9038897,G;Q	df;at:A$9038859,G;Q	df;au:A$9051539,G;Q	df;av:A$9038780,G;Q	df;aw:A$9048598,G;Q	df;ax:A$8507841,G;Q	df;ay:A$9039574,G;Q	df;az:A$8482982,G;Q	df;b0:A$8939402,G;Q	df;b1:A$8730820,G;Q	df;b2:A$9038742,G;Q	df;b3:A$8845402,G;Q	df;b4:A$8845089,G;Q	df;b5:A$9576873,G;Q	df;b6:A$9002826,G;Q	df;b7:A$9576886,G;Q	df;b8:A$9572346,G;Q	df;b9:A$8938641,G;Q	df;ba:A$9525911,G;Q	df;bb:A$8856671,G;Q	df;bc:A$8926623,G;Q	df;bd:A$9038705,G;Q	df;be:A$9051353,G;Q	df;bf:A$9076110,G;Q	df;bg:A$8807405,G;Q	df;bh:A$8507878,G;Q	df;bi:A$8690002,G;Q	df;bj:A$9023870,G;Q	df;bk:A$9038396,G;Q	df;bl:A$8741849,G;Q	df;bm:A$8842295,G;Q	df;bn:A$9074777,G;Q	df;bo:A$8597662,G;Q	df;bp:A$8396496,G;Q	df;bq:A$8507981,G;Q	df;br:D-1500(H),d;C	d,d;k	d,$57;AJ	de;AT ·Fn15278_jt749(SB),G;Q(G)(d*8);Y$0x0F;Y$0x1F;Y$0x80;j$0xDB5AAF64;Y$0x0F;Y$0x1F;Y$0x80;j$0x24A5509B;Q bs;Y$0x0F;Y$0x1F;Y$0x80;j$0xDB5DC3D4;Y$0x0F;Y$0x1F;Y$0x80;j$0x24A23C2B;Q bt;Y$0x0F;Y$0x1F;Y$0x80;j$0xDB6C3707;Y$0x0F;Y$0x1F;Y$0x80;j$0x2493C8F8;Q bu;Y$0x0F;Y$0x1F;Y$0x80;j$0xDB6F1D96;Y$0x0F;Y$0x1F;Y$0x80;j$0x2490E269;Q bv;Y$0x0F;Y$0x1F;Y$0x80;j$0xE9B0850C;Y$0x0F;Y$0x1F;Y$0x80;j$0x164F7AF3;Q bw;Y$0x0F;Y$0x1F;Y$0x80;j$0xE9AD97B1;Y$0x0F;Y$0x1F;Y$0x80;j$0x1652684E;Q bx;Y$0x0F;Y$0x1F;Y$0x80;j$0xE9AB61DA;Y$0x0F;Y$0x1F;Y$0x80;j$0x16549E25;Q by;Y$0x0F;Y$0x1F;Y$0x80;j$0xE9A84F1D;Y$0x0F;Y$0x1F;Y$0x80;j$0x1657B0E2;Q bz;Y$0x0F;Y$0x1F;Y$0x80;j$0xE9BC077E;Y$0x0F;Y$0x1F;Y$0x80;j$0x1643F881;Q c0;Y$0x0F;Y$0x1F;Y$0x80;j$0xE9B9D1A7;Y$0x0F;Y$0x1F;Y$0x80;j$0x16462E58;Q c1;Y$0x0F;Y$0x1F;Y$0x80;j$0xE9B6BEEA;Y$0x0F;Y$0x1F;Y$0x80;j$0x16494115;Q c2;Y$0x0F;Y$0x1F;Y$0x80;j$0xE9B3A8C7;Y$0x0F;Y$0x1F;Y$0x80;j$0x164C5738;Q c3;Y$0x0F;Y$0x1F;Y$0x80;j$0xE999C420;Y$0x0F;Y$0x1F;Y$0x80;j$0x16663BDF;Q c4;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5DDE8BB;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A221744;Q c5;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5E0FEDE;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A1F0121;Q c6;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5E41BCD;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A1BE432;Q c7;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5E6FEF6;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A190109;Q c8;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5E94265;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A16BD9A;Q c9;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5EC51BC;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A13AE43;Q ca;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5EF78DD;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A108722;Q cb;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5F28168;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A0D7E97;Q cc;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5C70C9F;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A38F360;Q cd;Y$0x0F;Y$0x1F;Y$0x80;j$0xE5CA1F5C;Y$0x0F;Y$0x1F;Y$0x80;j$0x1A35E0A3;Q ce;Y$0x0F;Y$0x1F;Y$0x80;j$0x101B1F45;Y$0x0F;Y$0x1F;Y$0x80;j$0xEFE4E0BA;Q cf;Y$0x0F;Y$0x1F;Y$0x80;j$0x101E2E9C;Y$0x0F;Y$0x1F;Y$0x80;j$0xEFE1D163;Q cg;Y$0x0F;Y$0x1F;Y$0x80;j$0x10207C3D;Y$0x0F;Y$0x1F;Y$0x80;j$0xEFDF83C2;Q ch;Y$0x0F;Y$0x1F;Y$0x80;j$0x10237730;Y$0x0F;Y$0x1F;Y$0x80;j$0xEFDC88CF;Q ci;Y$0x0F;Y$0x1F;Y$0x80;j$0x1026941F;Y$0x0F;Y$0x1F;Y$0x80;j$0xEFD96BE0;Q cj;Y$0x0F;Y$0x1F;Y$0x80;j$0x102C9E69;Y$0x0F;Y$0x1F;Y$0x80;j$0xEFD36196;Q ck;Y$0x0F;Y$0x1F;Y$0x80;j$0x102EDB0C;Y$0x0F;Y$0x1F;Y$0x80;j$0xEFD124F3;Q cl;Y$0x0F;Y$0x1F;Y$0x80;j$0x1031F7FB;Y$0x0F;Y$0x1F;Y$0x80;j$0xEFCE0804;Q cm;Y$0x0F;Y$0x1F;Y$0x80;j$0x10350AB8;Y$0x0F;Y$0x1F;Y$0x80;j$0xEFCAF547;Q cn;Y$0x0F;Y$0x1F;Y$0x80;j$0x13EDE45E;Y$0x0F;Y$0x1F;Y$0x80;j$0xEC121BA1;Q co;Y$0x0F;Y$0x1F;Y$0x80;j$0x13EAC76F;Y$0x0F;Y$0x1F;Y$0x80;j$0xEC153890;Q cp;Y$0x0F;Y$0x1F;Y$0x80;j$0x13E7B4B2;Y$0x0F;Y$0x1F;Y$0x80;j$0xEC184B4D;Q cq;Y$0x0F;Y$0x1F;Y$0x80;j$0x13E5780F;Y$0x0F;Y$0x1F;Y$0x80;j$0xEC1A87F0;Q cr;Y$0x0F;Y$0x1F;Y$0x80;j$0x13F93070;Y$0x0F;Y$0x1F;Y$0x80;j$0xEC06CF8F;Q cs;Y$0x0F;Y$0x1F;Y$0x80;j$0x13F6247F;Y$0x0F;Y$0x1F;Y$0x80;j$0xEC09DB80;Q ct;Y$0x0F;Y$0x1F;Y$0x80;j$0x13F33058;Y$0x0F;Y$0x1F;Y$0x80;j$0xEC0CCFA7;Q cu;Y$0x0F;Y$0x1F;Y$0x80;j$0x13F0FA81;Y$0x0F;Y$0x1F;Y$0x80;j$0xEC0F057E;Q cv;Y$0x0F;Y$0x1F;Y$0x80;j$0x14049B18;Y$0x0F;Y$0x1F;Y$0x80;j$0xEBFB64E7;Q cw;Y$0x0F;Y$0x1F;Y$0x80;j$0x1401A1D8;Y$0x0F;Y$0x1F;Y$0x80;j$0xEBFE5E27;Q cx;Y$0x0F;Y$0x1F;Y$0x80;j$0x19320E63;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6CDF19C;Q cy;Y$0x0F;Y$0x1F;Y$0x80;j$0x1935299F;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6CAD660;Q cz;Y$0x0F;Y$0x1F;Y$0x80;j$0x19353737;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6CAC8C8;Q d0;Y$0x0F;Y$0x1F;Y$0x80;j$0x192C0E4B;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6D3F1B4;Q d1;Y$0x0F;Y$0x1F;Y$0x80;j$0x192F2987;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6D0D678;Q d2;Y$0x0F;Y$0x1F;Y$0x80;j$0x192F1DA2;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6D0E25D;Q d3;Y$0x0F;Y$0x1F;Y$0x80;j$0x1926AFA0;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6D9505F;Q d4;Y$0x0F;Y$0x1F;Y$0x80;j$0x1929D50E;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6D62AF1;Q d5;Y$0x0F;Y$0x1F;Y$0x80;j$0x192086C0;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6DF793F;Q d6;Y$0x0F;Y$0x1F;Y$0x80;j$0x192092A5;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6DF6D5A;Q d7;Y$0x0F;Y$0x1F;Y$0x80;j$0x1923A715;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6DC58EA;Q d8;Y$0x0F;Y$0x1F;Y$0x80;j$0x1948EF98;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6B71067;Q d9;Y$0x0F;Y$0x1F;Y$0x80;j$0x1948E719;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6B718E6;Q da;Y$0x0F;Y$0x1F;Y$0x80;j$0x194C0921;Y$0x0F;Y$0x1F;Y$0x80;j$0xE6B3F6DE;Q db;Y$0x0F;Y$0x1F;Y$0x80;j$0x1E766EC8;Y$0x0F;Y$0x1F;Y$0x80;j$0xE1899137;Q dc;Y$0x0F;Y$0x1F;Y$0x80;j$0x1E735A58;Y$0x0F;Y$0x1F;Y$0x80;j$0xE18CA5A7;Q dd;bs:A$8649245,G;Q	df;bt:A$9067831,G;Q	df;bu:A$8953029,G;Q	df;bv:A$8638062,G;Q	df;bw:A$8965354,G;Q	df;bx:A$8398486,G;Q	df;by:A$9065352,G;Q	df;bz:A$8586881,G;Q	df;c0:A$9074315,G;Q	df;c1:A$8646801,G;Q	df;c2:A$8533453,G;Q	df;c3:A$8545393,G;Q	df;c4:A$8959873,G;Q	df;c5:A$8544986,G;Q	df;c6:A$8796114,G;Q	df;c7:A$8487519,G;Q	df;c8:A$8644837,G;Q	df;c9:A$8401125,G;Q	df;ca:A$8592207,G;Q	df;cb:A$8572677,G;Q	df;cc:A$8825046,G;Q	df;cd:A$8842196,G;Q	df;ce:A$8778210,G;Q	df;cf:A$8992791,G;Q	df;cg:A$8400506,G;Q	df;ch:A$8645244,G;Q	df;ci:A$8954023,G;Q	df;cj:A$8994910,G;Q	df;ck:A$8992767,G;Q	df;cl:A$9035292,G;Q	df;cm:A$8400999,G;Q	df;cn:A$8394202,G;Q	df;co:A$9032687,G;Q	df;cp:A$8730351,G;Q	df;cq:A$8545182,G;Q	df;cr:A$9027454,G;Q	df;cs:A$8925436,G;Q	df;ct:A$8959337,G;Q	df;cu:A$8778283,G;Q	df;cv:A$8808976,G;Q	df;cw:A$8546509,G;Q	df;cx:A$8453898,G;Q	df;cy:A$8807967,G;Q	df;cz:A$8396465,G;Q	df;d0:A$8645848,G;Q	df;d1:A$8647644,G;Q	df;d2:A$8647964,G;Q	df;d3:A$8452425,G;Q	df;d4:A$8794115,G;Q	df;d5:A$8647886,G;Q	df;d6:A$8512433,G;Q	df;d7:A$9039155,G;Q	df;d8:A$9045684,G;Q	df;d9:A$8806164,G;Q	df;da:A$8901802,G;Q	df;db:A$8901728,G;Q	df;dc:A$8409473,G;Q	df;dd:A$8787806,G;Q	df;de:A$8965022,G;df:K	J,J;U	dg;A$3,d;A$1,N;Q	di;dg:D	32(J),d;A(f)(d*1),d;K	d,d;U	dh;A$3,d;A$1,N;Q	di;dh:I	H,$32;A$3,d;B	f,N;A$2,f;AW	f,d;B	N,f;A$5,N;di:
B	E,m+0(FP)
A	F,100a;K	O,O;U	dj;A	X,F;A	G,(f)(F*1);A$9742251,48a;A	X,52a;A	H,O;A	d,G;W	S,S;A	S,M;A	S,V;A	N,H;A	S,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;P ·gcasmFwdFn15275(SB)
B	m+0(FP),F
I	40(F),$0;Z	dl;Q	dk;dj:D-12(F),X;A	O,(f)(X*1);D-16(F),X;A	G,(f)(X*1);A$9740193,48a;T$-16,F;A	F,52a;A	d,G;W	S,S;A	S,M;A	S,V;A	H,F;A	N,H;A	O,X;A	F,O;A	X,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;A 48a,X;A X,40a;A 52a,X;A X,44a;P ·gcasmFwdFn15275(SB)
B	m+0(FP),F
I	40(F),$0;Z	dl;dk:
c
dl:A	100a,E;A	E,80(F)
c

TEXT ·Fn15381(SB),$40-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	a8;a0:B	32(E),G;D-32(N),O;A	O,80(E);n	·_consts+1072(SB),G;C(G),G;B	64(E),O;k	O,G;z	a7;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty6(SB),G;k	N,G;U	a6
B	E,m+0(FP)
A	J,l0+8(FP)
B(F),H;A$60,J;P	H
B	m+0(FP),H
I	40(H),$0;U	a1;K	E,E;Z	a3;B	32(H),G;D	32(E),O;B$0,(G)(O*1);A	E,N;B$0,(G)(N*1);D	56(E),N;A$0,(G)(N*1);D	48(E),N;B$0,(G)(N*1);D	40(E),N;B$0,(G)(N*1);D	24(E),N;B$0,(G)(N*1);D	16(E),N;B$0,(G)(N*1);D	8(E),N;B$0,(G)(N*1)
A	l0+8(FP),N
A	N,(G)(O*1);D	4(E),O;A$11,(G)(O*1);B	·_consts+1080(SB),O;A(G)(O*1),O;K	O,O;Z	a3;B	·_consts+1088(SB),O;A(G)(O*1),G;K	G,G;Z	a3;B	64(H),O;C	G,G;k	O,G;z	a5;B	56(H),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty7(SB),J;k	N,J;U	a4;A	E,28a;B(F),G;A	E,J;B	H,E;P	G
B	m+0(FP),H
I	40(H),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:A	28a,E;a3:T$32,80(H)
A E,r0+16(FP)
c
a4:B	N,E;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:AN	E,E;Q	a8

TEXT ·Fn1544(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;K	J,J;U	a0;W	G,G;Q	a2;a0:A	J,G;A(G)(F*1),G;K	G,G;U	a1;W	G,G;Q	a2;a1:A	G,G;A(G)(F*1),G;a2:
B	E,m+0(FP)
K	G,G;Z	a3;T$12,G;A(G)(F*1),G;K	G,G;Z	a6;Q	a5;a3:A$11,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;A$-1,E
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c
a5:D	4(G),N;A(N)(F*1),N;I	N,$1;Z	a7;T$24,G;A(G)(F*1),G;K	G,G;U	a5;a6:W	G,G;a7:K	G,G;Z	ag
A	J,l0+8(FP)
A	H,l1+12(FP)
B	·_consts+128(SB),N;D	36(G),S;A(S)(F*1),S;A(F)(N*1),N;K	S,S;U	a8;W	X,X;W	O,O;Q	ad;a8:D	16(S),M;A(M)(F*1),V;I	V,N;U	a9;A$1,O;Q	ad;a9:K$1,V;A$0,X;l	X,V;K	V,V;Z	aa;W	O,O;Q	ad;aa:A	G,60a;A	N,56a;A	M,68a;D	8(S),G;A(F)(G*1),J;A	N,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15581(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	ab;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
W	X,X;B	G,F;W	O,O;A	60a,G;Q	ad;ab:A	68a,N;A(N)(G*1),S;K	S,S;Z	ac;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
W	X,X;B	G,F;A$1,O;A	60a,G;Q	ad;ac:A	56a,S;A	S,(G)(N*1);B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
W	X,X;B	G,F;A$1,O;A	60a,G;ad:K	O,O;Z	ag;D	8(G),N;A(F)(N*1),N;I	N,$8792282;U	ae;A$1,O;Q	ak;ae:K	N,N;U	af;W	O,O;Q	ak;af:A$8792282,O;Q	ai;ag:A	J,O;W	J,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn1768(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;W	E,E
A E,r0+16(FP)
c
ah:u	N;u	O;ai:A	N,S;R(F)(S*1),S;A	O,M;R(F)(M*1),M;I	M,S;U	aj;K	S,S;U	ah;A$1,O;Q	ak;aj:W	O,O;ak:K	O,O;Z	ag;T$12,G;A(F)(G*1),G;K	G,G;Z	ag;al:D	4(G),N;A(N)(F*1),N;I	N,$1;U	ay;B	·_consts+128(SB),N;D	36(G),S;A(F)(S*1),S;A(F)(N*1),N;K	S,S;U	am;W	X,X;W	O,O;Q	ar;am:D	16(S),M;A(F)(M*1),V;I	V,N;U	an;A$1,O;Q	ar;an:K$1,V;A$0,X;l	X,V;K	V,V;Z	ao;W	O,O;Q	ar;ao:A	G,64a;A	N,52a;A	M,68a;D	8(S),G;A(F)(G*1),J;A	N,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15581(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	ap;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
W	X,X;B	G,F;W	O,O;A	64a,G;Q	ar;ap:A	68a,N;A(N)(G*1),S;K	S,S;Z	aq;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
W	X,X;B	G,F;A$1,O;A	64a,G;Q	ar;aq:A	52a,S;A	S,(G)(N*1);B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
W	X,X;B	G,F;A$1,O;A	64a,G;ar:K	O,O;Z	ay;D	8(G),N;A(F)(N*1),N;I	N,$9090332;U	as;A$1,O;Q	ax;as:K	N,N;U	at;W	O,O;Q	ax;at:A$9090332,O;Q	av;au:u	N;u	O;av:A	N,S;R(F)(S*1),S;A	O,M;R(F)(M*1),M;I	M,S;U	aw;K	S,S;U	au;A$1,O;Q	ax;aw:W	O,O;ax:K	O,O;U	az;ay:T$24,G;A(F)(G*1),G;K	G,G;U	al;Q	ag;az:A	J,O;A	G,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn1768(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;W	E,E
A E,r0+16(FP)
c

TEXT ·Fn15471(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,F;A(H)(F*1),J;A	J,G;R(G)(H*1),G;D-48(G),O;R	DIB,O;I	O,$9;z	a0;A$1,E;Q	a9;a0:D	1(J),O;R(O)(H*1),O;D-48(O),N;R	R8B,N;I	N,$9;z	a1;u	J;Q	a7;a1:I	G,$48;U	a2;A$1,E;Q	a9;a2:D	2(J),N;R(N)(H*1),N;T$-48,N;R	R8B,N;I	N,$9;z	a3;T$2,J;Q	a7;a3:I	G,$49;U	a4;T$3,J;Q	a7;a4:I	G,$50;U	a8;I	O,$52;AJ	a5;T$3,J;Q	a7;a5:I	O,$53;Z	a6;A$1,E;Q	a9;a6:T$3,J;a7:A	J,(H)(F*1);W	E,E;Q	a9;a8:A$1,E;a9:
A E,r0+16(FP)
c

TEXT ·Fn15575(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),F;D-1024(F),G;B	32(E),N;A	G,80(E);K	J,J;Z	aa;A	G,S;W	J,G;K$3,G;Z	a0;A	S,H;A$1023,G;Q	ao;a0:K$3,J;U	a1;A	S,H;A$1023,G;Q	a5;a1:A	J,G;R(G)(N*1),G;A	S,M;AB	SIB,(N)(M*1);K	G,G;Z	a9;D	1(J),G;D-1023(F),M;K$3,G;U	a2;A	S,H;A	G,J;A	M,S;A$1022,G;Q	a5;a2:A	G,G;R(G)(N*1),G;A	M,V;AB	SIB,(N)(V*1);K	G,G;Z	a8;D	2(J),G;D-1022(F),M;K$3,G;U	a3;A	S,H;A	G,J;A	M,S;A$1021,G;Q	a5;a3:A	G,G;R(G)(N*1),G;A	M,V;AB	SIB,(N)(V*1);K	G,G;Z	a7;D	3(J),G;D-1021(F),M;K$3,G;U	a4;A	S,H;A	G,J;A	M,S;A$1020,G;Q	a5;a4:A	G,G;R(G)(N*1),G;A	M,V;AB	SIB,(N)(V*1);K	G,G;Z	a6;D-1020(F),G;T$4,J;A	S,H;A	G,S;A$1019,G;a5:A	J,M;R(M)(N*1),M;K	M,M;U	an;Q	ac;a6:A	S,H;A$1020,G;A	M,S;Q	ac;a7:A	S,H;A$1021,G;A	M,S;Q	ac;a8:A	S,H;A$1022,G;A	M,S;Q	ac;a9:A	S,H;A$1023,G;Q	ac;aa:W	H,H;ab:A	F,80(E);A	H,E
A E,r0+16(FP)
c
ac:
B	E,m+0(FP)
A	F,48a;A	H,52a;K	G,G;Z	ad;B	N,56a;A	S,J;W	H,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB)
B	m+0(FP),E
A	52a,H;A	48a,F;B	56a,N;ad:AM	F;AB$0,(N)(F*1);A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	48a,G;D(G)(E*1),O;D-1024(O),O;K	E,E;Z	ae;A	52a,N;Q	al;ae:A	O,N;R(N)(F*1),N;I	N,$47;Z	af;A$9510092,N;Q	ah;af:A	52a,N;I	O,N;U	ag;D-1023(G),O;AB$0,(F)(O*1);Q	ah;ag:A	O,O;AB$0,(F)(O*1);ah:B	·_consts+1096(SB),O;n	F,O;C(O),O;B	64(H),S;k	S,O;z	ak;B	56(H),S;v$4,O;B(S)(O*1),E;B	8(S)(O*1),F;B	Ty6(SB),J;k	E,J;U	aj;B(F),G;B	H,E;A	N,J;r$-24;P	G;r$24
B	m+0(FP),H
I	40(H),$0;U	ai;A	48a,F;A	E,J;B	H,E;A	J,H;Q	ab;ai:W	E,E
A E,r0+16(FP)
c
aj:B	Ty1(SB),H;P	Tsig(SB);ak:P	Tbnd(SB);al:A	O,S;R(S)(F*1),S;I	S,$47;Z	af;AM	O;I	O,N;AJ	al;Q	ae;am:A	M,J;an:A	J,M;A(N)(M*1),M;D-16843008(M),V;Ag	V;AA	M,V;s$-2139062144,V;I	V,$-2139062144;U	aq;A	S,V;A	M,(N)(V*1);T$-4,G;T$4,S;D	4(J),M;I	G,$3;AJ	am;A	M,J;ao:K	G,G;U	aq;Q	ar;ap:AM	G;u	J;aq:A	J,M;R(M)(N*1),M;A	S,V;AB	R10B,(N)(V*1);K	M,M;Z	ac;u	S;I	G,$1;U	ap;ar:W	G,G;Q	ac

TEXT ·Fn15606(SB),$88-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),G;D	28(J),N;A(N)(G*1),N;K	N,N;Z	a4
A	J,l0+8(FP)
A	N,52a;D	16(N),S;A	S,60a;A(S)(G*1),M;K	M,M;Z	a1;D	12(N),V;A(V)(G*1),O;AC$2,O;K	O,O;Z	a0;B	G,64a;A	M,J;W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB)
B	m+0(FP),E
A	l0+8(FP),J
B	64a,G;A	52a,N;A	60a,S;a0:B	·_consts+1064(SB),O;n	G,O;C(O),O;B	64(E),M;A(S)(G*1),G;k	M,O;z	ae;B	56(E),M;v$4,O;B(O)(M*1),V;B	8(O)(M*1),F;B	Ty7(SB),O;k	V,O;U	ad;B(F),H;A	G,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
A	52a,N;A	60a,S;a1:D	20(N),M;A(M)(G*1),V;K	V,V;Z	a3;D	12(N),X;A(G)(X*1),O;AC$2,O;K	O,O;Z	a2;B	G,72a;A	M,56a;A	V,J;W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB)
B	m+0(FP),E
A	l0+8(FP),J
B	72a,G;A	52a,N;A	60a,S;A	56a,M;a2:B	·_consts+1064(SB),O;n	G,O;C(O),O;B	64(E),V;A(M)(G*1),G;k	V,O;z	ac;B	56(E),M;v$4,O;B(O)(M*1),V;B	8(O)(M*1),F;B	Ty7(SB),O;k	V,O;U	ab;B(F),H;A	G,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
A	52a,N;A	60a,S;a3:B$0,(G)(S*1);D	8(N),O;B$0,(G)(O*1);A	N,O;B$0,(G)(O*1);B	·_consts+1064(SB),O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	aa;B	56(E),O;v$4,G;B(G)(O*1),S;B	8(G)(O*1),F;B	Ty7(SB),G;k	S,G;U	a9;B(F),H;A	N,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
a4:n	·_consts+1064(SB),G;C(G),G;B	64(E),O;k	O,G;z	a8;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty7(SB),G;k	N,G;U	a7;B(F),H;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:
c
a6:
c
a7:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	V,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	V,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);ae:P	Tbnd(SB);AN	E,E

TEXT ·Fn15698(SB),$32-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),N;A	96(E),S;A	N,M;t	S,N;I	N,$65536;AK	a0;P Hp4(SB);Q	ad;a0:
B	E,m+0(FP)
B	32(E),N;D-32(M),S;A	S,80(E);D	188(J),S;A(S)(N*1),S;K	S,S;Z	a1;D	112(J),G;B	64(E),O;C	S,S;A(N)(G*1),J;k	O,S;z	ac;B	56(E),G;v$4,S;B(S)(G*1),O;B	8(S)(G*1),F;B	Ty9(SB),G;k	O,G;U	ab;B(F),G;P	G
B	m+0(FP),G
I	40(G),$0;Z	a8;Q	a5;a1:D	108(J),S;A(S)(N*1),S;K	S,S;Z	a7;D	12(H),M;D	112(J),V;D	8(H),X;A	H,d;A(d)(N*1),d;A(M)(N*1),M;A(N)(V*1),V;A(X)(N*1),H;I	d,$4;Z	a2;I	d,$23;U	a3;a2:I	M,$1;A$2,M;A$1,X;AW	X,M;Q	a4;a3:I	M,$1;A$4,M;A$3,X;AW	X,M;a4:D	20(J),X;B	64(E),d;C	S,S;A(X)(N*1),G;k	d,S;z	aa;B	56(E),N;v$4,S;B(S)(N*1),X;B	8(S)(N*1),F;B	Ty11(SB),J;k	X,J;U	a9;B(F),N;A	V,J;A	M,O;P	N
B	m+0(FP),N
I	40(N),$0;Z	a6;a5:
c
a6:B	N,G;Q	a8;a7:B	E,G;a8:T$32,80(G)
c
a9:B	X,E;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	O,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);ad:Q	ad

TEXT ·Fn16022(SB),$120-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;A	80(E),J;A	J,96a;D-16(J),G;A	G,100a;A	G,80(E);D-4(J),G;A	G,108a;A$0,(F)(G*1);D	36(O),G;A	G,104a;A(G)(F*1),F;T$-4,J;A	O,H;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn15902(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F
A	l3+20(FP),X
A	X,X;A(X)(F*1),X;D-1000(X),d;A	104a,f;A(f)(F*1),H;A	108a,f;A(f)(F*1),N;I	d,$11;AJ	a0;B	·_consts+1104(SB),d;D(d)(X*4),X;D-4000(X),X;A	X,X;A(X)(F*1),X;Q	a1;a0:A$8650182,X;a1:A	96a,d;T$-12,d;A	X,(F)(d*1);A	100a,d;A	d,f;A	N,(F)(f*1);A	d,48a
A	l0+8(FP),J
A	l1+12(FP),O
A$2,G;A	X,S;W	M,M;A$9814548,V;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;A 48a,X;A X,40a;P ·gcasmFwdFn15910(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),G;A	108a,O;A(O)(G*1),J;K	J,J;Z	a3;B	·_consts+1064(SB),O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a6;B	56(E),O;v$4,G;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty7(SB),G;k	N,G;U	a5;B(F),H;r$-48;P	H;r$48
B	m+0(FP),H
I	40(H),$0;Z	a4;a2:
c
a3:B	E,H;a4:A	96a,E;A	E,80(H)
c
a5:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AN	E,E

TEXT ·Fn16060(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a0;B	32(E),H;W	F,F;Q	a3;a0:W	E,E;a1:
A E,r0+16(FP)
c
a2:u	F;a3:D(F)(J*1),G;A	G,G;R(G)(H*1),G;K	G,G;Z	a0;A	F,44a;D-9(G),O;I	O,$1;z	a4;I	G,$13;U	a2;a4:
B	E,m+0(FP)
B E,(g);A J,8a;P ·gcasmFwdFn15578(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a5;K	E,E;Z	a0;B	32(H),F;A	44a,J;D(E)(J*1),G;A	G,G;R(G)(F*1),G;D(E)(J*1),J;D	1(J),J;Q	a7;a5:W	E,E
A E,r0+16(FP)
c
a6:u	J;a7:I	G,$13;AJ	a8;C	G,H;A$1,G;AC	H,G;K$9728,G;Z	a8;D-1(J),G;A	G,G;AB$32,(F)(G*1);a8:A	J,G;R(G)(F*1),G;K	G,G;U	a6;Q	a1

TEXT ·Fn16096(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;U	a0;A$-1,E;Q	af;a0:B	32(E),F;D	4(J),G;A(G)(F*1),N;K	N,N;U	a1;W	N,N;Q	a2;a1:A	N,N;A(F)(N*1),N;A(N)(F*1),N;a2:K	N,N;U	a3;A$-1,E;Q	af;a3:T$8,N;A(N)(F*1),N;K	N,N;U	a4;A$-1,E;Q	af;a4:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,68a;T$4,N;A(N)(F*1),N;I	N,$13;Z	a5;I	N,$14;Z	a7;I	N,$15;U	a6;a5:W	H,H;Q	a9;a6:A$-1,E;Q	af;a7:A	J,G;A(G)(F*1),F;D	28(J),O;A	F,J;A$1,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn15539(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ad;K	E,E;AK	a8;A$-1,E;Q	af;a8:B	32(F),G
A	l0+8(FP),J
B	G,F;A	E,H
B	m+0(FP),E
a9:A	H,64a;A	J,G;B	G,72a;A(F)(G*1),J;A$9358281,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15573(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	ad;K	E,E;AK	aa;A$-1,E;Q	af;aa:B	32(F),G
A	l0+8(FP),O
T$16,O;A(G)(O*1),O;A	64a,N;T	E,N;K	O,O;Z	ac;A	N,60a;B	72a,O;A(O)(G*1),J;B	F,E;A$9843598,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15573(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	ad;K	E,E;AK	ab;A$-1,E;Q	af;ab:B	32(F),G;A	60a,H;D(H)(E*1),N;ac:A	N,56a;A	68a,H;A(G)(H*1),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn15479(SB)
B	m+0(FP),H
I	40(H),$0;Z	ae;ad:W	E,E
A E,r0+16(FP)
c
ae:A	56a,E;af:
A E,r0+16(FP)
c

TEXT ·Fn16113(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	J,J;Z	a0;B	32(E),G;D	12(J),O;A(O)(G*1),O;K	O,O;U	af;Q	a2;a0:A$-1,E;a1:
A E,r0+16(FP)
c
a2:W	F,F;a3:K	F,F;U	a4;A$-1,E;Q	a1;a4:D	4(F),O;A(O)(G*1),N;I	N,$18;U	a5;A$-1,E;Q	a1;a5:D	32(F),N;A(N)(G*1),N;K	N,N;U	a6;A$-1,E;Q	a1;a6:B	·_consts+1072(SB),S;n	S,G;C(G),G;B	64(E),S;k	S,G;z	ae;B	56(E),S;v$4,G;B(S)(G*1),M;B	8(S)(G*1),G;B	Ty6(SB),J;k	M,J;U	ad
B	E,m+0(FP)
A	H,l1+12(FP)
A	F,60a;A	O,68a;A	N,52a;B(G),H;A$92,J;B	G,F;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;U	ab;K	E,E;U	a7;A$-1,E;Q	a1;a7:A	E,64a;B	32(H),F;B	F,72a;D	16(E),J;B	H,E;W	H,H;A$76,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB);A	64a,J;D	56(J),F
A	l1+12(FP),G
B	72a,N;A	G,(N)(F*1);D	12(J),F;A$0,(N)(F*1);D	4(J),F;B$0,(N)(F*1);A	J,F;A	52a,G;A	G,(N)(F*1);A	68a,F;A(F)(N*1),F;I	F,$18;U	a8
B	m+0(FP),F
A$-1,E;Q	aa;a8:
B	m+0(FP),E
A	60a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn16112(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	ab;K	E,E;AK	a9;A	64a,J;Q	aa;a9:B	32(F),H;A	64a,J;D	40(J),G;A(G)(H*1),H;K	H,H;A$-1,H;Ac	H,E;aa:A	E,56a;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn16111(SB)
B	m+0(FP),H
I	40(H),$0;Z	ac;ab:W	E,E
A E,r0+16(FP)
c
ac:A	56a,E;Q	a1;ad:B	M,E;B	Ty1(SB),H;P	Tsig(SB);ae:P	Tbnd(SB);af:D	4(O),N;A(N)(G*1),N;I	N,$1;Z	ag;T$24,O;A(O)(G*1),O;K	O,O;U	af;Q	a2;ag:A	O,F;Q	a3

TEXT ·Fn16172(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	J,J;Z	a2;K	H,H;Z	a1;B	32(E),F;I	H,$8792038;U	a0;A$1,G;Q	a7;a0:A	H,G;A$8792038,O;Q	a5;a1:W	E,E;Q	a3;a2:W	E,E;a3:
A E,r0+16(FP)
c
a4:u	H;u	O;a5:A	H,N;R(N)(F*1),N;A	O,S;R(S)(F*1),S;I	S,N;U	a6;K	N,N;U	a4;A	G,H;A$1,G;Q	a7;a6:A	G,H;W	G,G;a7:K	G,G;U	a8;D	56(J),G;A(G)(F*1),G;K	G,G;Z	ae;D	60(J),O;A(O)(F*1),O;K	O,O;AV	ae;A	O,N;W	S,S;W	M,M;Q	aa;a8:A$8994066,E;Q	a3;a9:T$4,S;aa:D(G)(S*1),V;A	V,V;A(V)(F*1),V;K	V,V;Z	ad;D	12(V),O;A(O)(F*1),O;I	H,O;U	ab;A$1,O;Q	az;ab:K	O,O;U	ac;W	O,O;Q	az;ac:A	H,X;Q	ax;ad:u	M;I	O,M;AQ	a9;ae:D	88(J),G;A(G)(F*1),G;K	G,G;Z	ag;D	4(G),O;A(O)(F*1),O;K	O,O;Z	af;D	16(G),N;A(N)(F*1),N;A	H,S;R(S)(F*1),S;A	N,M;W$15104,N;AS$15,M;K	S,S;Z	ah;D	1(H),V;Q	av;af:W	E,E;Q	a3;ag:W	E,E;Q	a3;ah:A	G,S;A(S)(F*1),S;D(N)(N*8),N;D(N)(N*8),V;T	M,N;AM	O;AS$7,N;D(N)(N*4),N;T	V,N;AS$7,N;D(N)(N*4),N;W	N,V;A	N,M;AS$14,N;T	V,N;W	N,M;A	N,V;AS$26,N;T	M,N;W	N,V;A	N,M;AS$5,N;T	V,N;W	N,M;AS$24,N;T	M,N;A	O,M;s	N,O;D(O)(O*4),V;D(S)(V*4),V;A	V,X;A(X)(F*1),X;K	X,X;Z	ai
B	E,m+0(FP)
A	H,l1+12(FP)
A	G,48a;A	S,64a;A	N,60a;A	M,68a;A	O,56a;W	J,J;Q	ak;ai:W	E,E;Q	a3;aj:A	V,X;A	N,V;A	f,J;A	d,N;ak:A	N,d;AA$-2147483648,N;I	X,N;U	ao;A	V,52a;A	J,44a;D	4(V),N;D	12(G),X;A(F)(X*1),X;A(F)(N*1),N;K	X,X;Z	al;I	H,N;U	al;D	8(V),X;A(F)(X*1),X;K	X,X;U	al;D	12(V),X;A(F)(X*1),X;K	X,X;Z	as;al:A	N,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;Z	am;B	F,E
A	l1+12(FP),H
A	44a,J;A	56a,O;A	64a,S;A	68a,M;A	52a,V;A	60a,d;B	G,F;A	48a,G;Q	ao;am:A	52a,O;D	8(O),N;A(N)(G*1),N;K	N,N;Z	an;B	F,E
A	l1+12(FP),H
A	44a,J;A	64a,S;A	68a,M;A	O,V;A	60a,d;B	G,F;A	48a,G;A	56a,O;Q	ao;an:D	12(O),N;A(N)(G*1),N;K	N,N;Z	at;B	F,E
A	l1+12(FP),H
A	44a,J;A	64a,S;A	68a,M;A	O,V;A	60a,d;B	G,F;A	48a,G;A	56a,O;ao:D(O)(J*1),N;D	1(N),N;D(O)(J*1),X;K	N,M;Z	ap;D	20(V),N;Q	aq;ap:A	S,N;aq:A	N,V;A(F)(V*1),V;K	V,V;Z	ar;D	1(J),f;t	V,X;u	X;s	M,X;I	X,f;y	aj;W	E,E;Q	a3;ar:W	E,E;Q	a3;as:A	V,O;B	F,G;at:D	16(O),H;A(G)(H*1),E;Q	a3;au:u	V;A	S,J;A	M,S;A	J,M;av:R	R9B,S;T	S,N;D(N)(N*8),N;D(N)(M*1),S;A	V,M;R(M)(F*1),M;AS$7,S;D(S)(S*4),S;K	M,M;U	au;A	S,M;Q	ah;aw:u	O;u	H;ax:A	O,d;R(d)(F*1),d;A	H,f;R(f)(F*1),f;I	f,d;U	ay;K	d,d;U	aw;A	X,H;A$1,O;Q	az;ay:A	X,H;W	O,O;az:K	O,O;U	b0;A	N,O;Q	ad;b0:D	8(V),H;A(H)(F*1),E
A E,r0+16(FP)
c

TEXT ·Fn16286(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;D	940(J),N;A(N)(F*1),S;D	352(S),M;A(M)(F*1),V;u	V;A	V,(F)(M*1);I	V,$3;AI	a9;K	J,J;U	a0;W	S,S;Q	a2;a0:A	J,S;A(F)(S*1),S;K	S,S;Z	a1;W	S,S;Q	a2;a1:D	2008(J),S;B(F)(S*1),S;a2:AE$12,S;y	a3;A(N)(F*1),S;Q	a9;a3:A	N,68a;K	J,J;U	a4;W	F,F;Q	a7;a4:A	J,S;A(F)(S*1),S;K	S,S;Z	a5;W	F,F;Q	a7;a5:D	48(J),S;A(S)(F*1),S;K	S,S;U	a6;D	44(J),S;A(S)(F*1),F;Q	a7;a6:A	S,J;B E,(g);A J,8a;P ·gcasmFwdFn14761(SB);C 16a,E;A	E,F
B	m+0(FP),E
a7:A	F,J;A$47,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17205(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ab;B	32(F),H;A	68a,J;A(J)(H*1),J;D	284(J),G;A(G)(H*1),O;I	O,E;AJ	a8;B	F,E;A	J,S;B	H,F
A	l0+8(FP),J
Q	a9;a8:A	E,(H)(G*1);B	F,E;A	J,S;B	H,F
A	l0+8(FP),J
a9:D	352(S),H;A(H)(F*1),H;I	H,$13;y	aa;W	E,E;Q	ad;aa:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	ab;A$9134311,J;A$372,H;A$8769419,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	ab
A	l0+8(FP),J
A$-1,H;A$312,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	ac;ab:W	E,E
A E,r0+16(FP)
c
ac:A$-1,E;ad:
A E,r0+16(FP)
c

TEXT ·Fn16316(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	296(J),G;A(G)(F*1),G;K	G,G;U	a3;K	O,O;AK	a0;A$59,H;A$237,F;Q	a5;a0:
A	O,l2+16(FP)
D	292(J),G;A(G)(F*1),J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17210(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;AQ	a1;B	F,E;A$64,H;A$786691,F;Q	a5;a1:
A	l2+16(FP),H
I	E,H;Z	a2;B	F,E;A$64,H;A$786691,F;Q	a5;a2:A$1,E;Q	a8;a3:A	G,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17992(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;Z	a4;A$1,E;Q	a8;a4:B	F,E;A$70,H;A$786691,F;a5:A	F,68a;A	H,64a;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A$9133198,J;A	64a,H;A$9117916,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a6
A	l0+8(FP),J
A$80,H;A	68a,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:W	E,E
A E,r0+24(FP)
c
a7:W	E,E;a8:
A E,r0+24(FP)
c

TEXT ·Fn16341(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;D	2016(J),N;A(N)(F*1),N;K	H,H;A$32,S;A$64,M;l	M,S;K	N,S;Z	a0
A	J,l0+8(FP)
A	80(E),O;A	O,72a;D-16(O),G;A	G,80(E);D-8(O),G;A	G,76a;B$0,(F)(G*1);T$-8,O;W	J,J;A$1000000000,H;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn37745(SB);C 32a,E
B	m+0(FP),F
B	32(F),G;A	76a,N;B(G)(N*1),N
A	l2+16(FP),H
A	H,S
A	l0+8(FP),M
T$4,M;T$4,H;Af$1,N;B$-8543223759426509416,E;B	F,J;MULQ	N;Af$28,F;B	F,N;AS$16,F;W	N,F;s$-16711936,F;AD$8,F;AS$24,N;W	N,F;A	72a,N;A	N,80(J);A	F,(G)(S*1);A(M)(G*1),F;A(F)(G*1),F;B	J,E;A	F,J;A$28,O;W	G,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn19282(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),H;Q	a3;a0:D	4(J),N;A(N)(F*1),N;A(N)(F*1),J;A	O,H;A$32,O;W	G,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn19282(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:B	32(F),H;a3:K	E,E;AV	a6
A	l3+20(FP),F
I	F,$1;U	a4;B$91288358664752964,F;Q	a5;a4:I	F,$2;U	a6;B$19230764626825028,F;a5:
A	l2+16(FP),J
T$24,J;A	J,J;B	F,(H)(J*1);a6:
A E,r0+24(FP)
c

TEXT ·Fn16387(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	24(H),G;A(G)(F*1),G;R	Popcnt(SB),N;K	N,N;Z	a0;W	N,N;POPCNTL	G,N;Q	a1;a0:
A	J,l0+8(FP)
B	F,64a;A	G,60a;A	G,E;A E,(g);P ·gcasmBitsOnesCount32(SB);B 8a,E;B	64a,F
A	l0+8(FP),J
A	60a,G
A	l2+16(FP),O
B	E,N
B	m+0(FP),E
a1:I	N,$1;Z	a2;W	H,H;Q	a7;a2:BTSQ$32,G;BSFQ	G,G;D-6(G),N;I	N,$20;AI	a3;I	G,$4;AQ	a6;a3:D(J)(G*4),H;D	736(H),H;A	H,H;A(H)(F*1),H;K	H,H;U	a4;W	E,E;Q	aa;a4:D	36(H),N;A(N)(F*1),N;K	N,N;Z	a5;D	20(H),N;A(N)(F*1),N;K	N,N;U	a5;T$40,H;u(F)(H*1);a5:D(J)(G*4),H;D	736(H),H;A	H,H;A(H)(F*1),H;Q	a7;a6:I	G,$5;Z	a8;W	H,H;a7:A	O,J;A	H,(F)(J*1);Q	a9;a8:A	J,G;A(G)(F*1),G;D	672(J),N;A(N)(F*1),O;A	G,J;A$9260975,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18049(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ac;B	32(F),H
A	l2+16(FP),F
A	F,F;A	E,(H)(F*1);K	E,E;Z	ab;a9:A$1,E;aa:
A E,r0+24(FP)
c
ab:W	E,E
A E,r0+24(FP)
c
ac:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn16468(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	J,J;Z	a4;B	32(E),F;A	J,N;A(F)(N*1),N;K	N,N;U	a3
B	E,m+0(FP)
A	J,l0+8(FP)
K	H,H;Z	a2;K	O,O;Z	a1;I	O,$2;AI	a0;W	G,G;Q	a9;a0:A$1,E;Q	a5;a1:A$3939,H;W	G,G;W	O,O;Q	a6;a2:A$3939,H;W	G,G;W	O,O;Q	a6;a3:A$1,E;Q	a5;a4:A$1,E;a5:
A E,r0+24(FP)
c
a6:A	O,64a;A	G,60a;D	2208(J),G;A	G,68a;A(F)(G*1),J;A	H,O;A$9133944,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a7;B	32(F),H
A	l0+8(FP),F
T$2212,F;A	60a,J;A	J,(H)(F*1);A	68a,F;A	64a,J;A	J,(H)(F*1);W	E,E;Q	a5;a7:W	E,E
A E,r0+24(FP)
c
a8:A	N,G;a9:D(G)(H*1),N;A	N,N;R(F)(N*1),N;K	N,N;Z	ac;D(N)(G*1),N;D	1(N),N;I	O,N;AJ	a8;Z	aa;A$1,E;Q	a5;aa:
A	O,l2+16(FP)
A	H,J;A	O,H;A$9133944,O;A$3948,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn18843(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a7;K	E,E;U	ab;A$1,E;Q	a5;ab:B	32(F),N
A	l0+8(FP),J
A$3951,H;B	N,F
A	l2+16(FP),G
A	E,O
B	m+0(FP),E
Q	a6;ac:A$1,E;Q	a5

TEXT ·Fn16515(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	J,G;A(G)(F*1),O;AE$1,O;y	a0;B	G,88a;A$9113661,O;Q	aa;a0:AE$0,O;y	a2;A	H,J;A$8696961,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E;K	E,E;U	a1;A$1,H;Q	a8;a1:
B	m+0(FP),E
A	l1+12(FP),H
a2:A	H,J;A$58,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	E,O;R(O)(G*1),O;I	O,$58;A$0,O;AW	E,O;K	O,O;Z	a3;W	H,H;Q	a8;a3:
A	l0+8(FP),N
D	12(N),S;A(S)(G*1),J;K	J,J;U	a5;T$16,N;A(N)(G*1),J;K	J,J;U	a4;A$1,E;Q	a6;a4:B	F,E;A$92,H;W	O,O
A	l1+12(FP),G
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn16434(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a7;Q	a6;a5:B	F,E;A$92,H;W	O,O
A	l1+12(FP),G
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn16463(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a7;a6:K	E,E;BC	CL;R	CL,H;Q	a8;a7:W	E,E
A E,r0+16(FP)
c
a8:A	H,E
A E,r0+16(FP)
c
a9:A	76a,G;u	G;A	68a,O;u	O;B	H,E;A	G,H;aa:A	H,76a;A	O,68a;A	H,H;B	H,80a;n	F,H;w(H),J;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E;A	E,64a;A	68a,H;A	H,H
B	m+0(FP),E
n	32(E),H;w(H),J;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	64a,G;I	E,G;U	ab;B	80a,O;R(O)(F*1),O;K	O,O;U	a9;A	G,E;Q	ac;ab:A	E,J;A	G,E;A	J,G;ac:I	E,G;U	ad;A$1,H;Q	a8;ad:
A	l1+12(FP),E
A$9113662,J;Q	af;ae:A	72a,E;u	E;A	60a,J;u	J;af:A	E,72a;A	J,60a;A	E,G;B	G,80a;n	G,F;w(F),J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E;A	E,56a;A	60a,H;A	H,H
B	m+0(FP),E
n	32(E),H;w(H),J;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	56a,G;I	E,G;U	ag;B	80a,O;R(O)(F*1),O;K	O,O;U	ae;A	G,E;Q	ah;ag:A	E,J;A	G,E;A	J,G;ah:I	E,G;U	ai;A$1,H;Q	a8;ai:B	88a,G;A(G)(F*1),O;B	H,E
A	l1+12(FP),H
A	l0+8(FP),J
Q	a0

TEXT ·Fn16555(SB),$72-12
L
B m+0(FP),E
AH	AL,(E);A$2097152,J;B E,(g);B J,8a;P ·gcasmFwdFn16409(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a0;K	E,E;Z	a1;B	H,E;A$808,J;A$9122809,H;A$108,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a0;K	E,E;Z	a1;A	E,60a;B	32(F),H;D	688(E),J;B$304000000000,G;B	G,(H)(J*1);D	680(E),J;A$1,(H)(J*1);D	768(E),J;AB$-1,(H)(J*1);B	F,E;B E,(g);P ·gcasmFwdFn19039(SB);B 8a,E
B	m+0(FP),H
I	40(H),$0;U	a0;B	32(H),F;A	60a,O;D	800(O),G;A$1,(F)(G*1);D	696(O),G;B	E,(F)(G*1);B$304000000000,G;n	E,G;D	704(O),N;D	728(O),S;k	E,G;B$-1,M;BB	M,G;B	G,(F)(N*1);B	H,E;A$2,J;A	O,H;A	S,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18786(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a0;K	E,E;U	a2;B	F,E;A	60a,J;A$9122809,H;A$125,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a1;a0:W	E,E
A E,r0+8(FP)
c
a1:W	E,E
A E,r0+8(FP)
c
a2:A	60a,E
A E,r0+8(FP)
c

TEXT ·Fn16610(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	1784(J),G;A(G)(F*1),G;D	18(G),O;q(F)(O*1),O;s$3,O;I	O,$1;Z	a5;I	O,$2;Z	a4;I	O,$3;Z	a3;D	60(J),O;A(F)(O*1),O;I	O,$1;U	a0;D	44(G),O;A(O)(F*1),O;K	O,O;U	a2;a0:D	36(G),O;A(O)(F*1),O;K	O,O;U	a1;T$4,J;A(J)(F*1),J;D	972(J),G;A(G)(F*1),G;A	H,H;A	G,(F)(H*1);D	964(J),H;A(H)(F*1),E
A E,r0+16(FP)
c
a1:A	H,H;A	O,(F)(H*1);D	40(G),H;A(H)(F*1),E
A E,r0+16(FP)
c
a2:A	H,H;A	O,(F)(H*1);D	48(G),H;A(H)(F*1),E
A E,r0+16(FP)
c
a3:A	H,H;A$24119700,(F)(H*1);A$2,E
A E,r0+16(FP)
c
a4:A	H,H;A$24119702,(F)(H*1);A$1,E
A E,r0+16(FP)
c
a5:A	H,H;A$24119700,(F)(H*1);A$1,E
A E,r0+16(FP)
c

TEXT ·Fn1667(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,64a;D-16(G),N;A	N,80(E);D	28(J),N;A(F)(N*1),N;I	N,$1;U	a3;D	56(J),N;R(F)(N*1),N;D	48(J),S;I	N,$4;U	a0;A	S,N;B(N)(F*1),N;D-8(G),S;B	N,(F)(S*1);Q	a1;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	S,68a;D-8(G),H;A	S,J;A$1,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11526(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;Z	a2;B	32(F),G;A	64a,S;D-8(S),M;B(M)(G*1),N;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
B	G,F;a1:D	16(J),G;A(G)(F*1),G;T$-16,G;A	G,G;A(F)(G*1),J;A	H,O;B	N,H;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn1673(SB)
B	m+0(FP),F
I	40(F),$0;U	a6;Q	a5;a2:B	F,E;A$9,H;A$1,F;A	68a,J;Q	a4;a3:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A$1,H;W	F,F;W	J,J;a4:W	O,O;A	O,G;A	J,N;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;U	a6;a5:A	64a,E;A	E,80(F)
c
a6:
c

TEXT ·Fn16752(SB),$96-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(E),M;D	1784(J),V;A(V)(M*1),V;T$72,V;A(V)(M*1),V;I	V,$-31;Z	a2
A	O,l2+16(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
D	31(V),F;A	F,72a;W	M,M;Q	a1;a0:B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),O
A	l4+24(FP),N
a1:A	M,80a;A	N,S;A	G,N;A	O,G;A	H,O;A	M,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn16751(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;Z	a4;A	80a,M;u	M;A	72a,V;I	M,V;U	a0;B	32(F),M;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),O
A	l5+28(FP),S
a2:K	S,S;Z	a3;D	12(O),G;A$-1116,F;Q	a8;a3:A$1,E;Q	a6;a4:W	E,E;Q	a6;a5:W	E,E
A E,r0+32(FP)
c
a6:
A E,r0+32(FP)
c
a7:T$36,F;T$28,G;a8:B	·_consts+1112(SB),N;T	F,N;A(N)(M*1),N;K	N,N;Z	a9;B	·_consts+1120(SB),S;T	F,S;A(S)(M*1),S;K	S,H;Z	a9;A	G,S;B	64(E),V;C	N,N;A(S)(M*1),O;k	V,N;z	ac;B	56(E),S;v$4,N;B(S)(N*1),M;B	8(S)(N*1),N;B	Ty5(SB),S;k	M,S;U	ab;A	F,84a;A	G,76a;B(N),G;B	N,F;r$-40;P	G;r$40
B	m+0(FP),G
I	40(G),$0;U	a5;K	E,E;Z	aa;B	32(G),M;B	G,E
A	l1+12(FP),H
A	84a,F
A	l0+8(FP),J
A	76a,G;a9:I	F,$-36;U	a7;A$1,E;Q	a6;aa:W	E,E
A E,r0+32(FP)
c
ab:B	M,E;B	S,J;B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);AN	E,E

TEXT ·Fn16761(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),H;D	60(J),F;A(F)(H*1),F;K	F,F;U	a5;D	2144(J),F;A(F)(H*1),F;K	F,F;Z	a4;D	2140(J),F;A(F)(H*1),F;K	F,F;Z	a3;D	2152(J),F;A(F)(H*1),F;K	F,F;Z	a2;D	2148(J),G;A(G)(H*1),G;K	G,G;Z	a1;D	608(J),O;A(O)(H*1),O;D	16(O),N;A(N)(H*1),N;T$20,O;A(O)(H*1),O;s$4,N;s$8,O;AA	O,N;K	N,N;Z	a0
A	J,l0+8(FP)
Q	a8;a0:A$1,E;Q	a6;a1:A$1,E;Q	a6;a2:A$1,E;Q	a6;a3:A$1,E;Q	a6;a4:A$1,E;Q	a6;a5:A$1,E;a6:
A E,r0+24(FP)
c
a7:AM	G;u	F;a8:A	F,O;R(H)(O*1),O;K	O,O;Z	a9;I	G,$1;U	a7;Q	aa;a9:K	G,G;Z	aa;A$1,E;Q	a6;aa:
B	E,m+0(FP)
B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	ab;A$9123030,J;A$1385,H;A$8543315,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	ab
A	l0+8(FP),J
A$47,H;A$157,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	ac;ab:W	E,E
A E,r0+24(FP)
c
ac:W	E,E;Q	a6

TEXT ·Fn16801(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;D	4(J),G;A(F)(G*1),G;T$444,G;A(G)(F*1),G;K	G,G;U	a0;A$2,E;Q	a6;a0:D	464(J),G;A(G)(F*1),G;K	G,G;Z	a1;D	596(J),G;A(G)(F*1),G;K	G,G;Z	a1;A$2,E;Q	a6;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
I	O,$128;U	a2;D	60(J),G;A(G)(F*1),G;K	G,G;U	a2;D	2284(J),G;A(G)(F*1),G;K	G,G;Z	a2;D	2436(J),G;A(G)(F*1),F;K	F,F;U	a2;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn16749(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a4;I	E,$2;AI	a6;B	F,E
A	l1+12(FP),H
a2:A	H,J;A$13172,H;A$2,O;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;Z	a3;B	F,E
A	l1+12(FP),J
W	H,H;A$2,O;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;Z	a3;A$1,E;Q	a6;a3:B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$9121362,J;A$551,H;A$8710083,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
A$80,H;A$786691,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:W	E,E
A E,r0+32(FP)
c
a5:W	E,E;a6:
A E,r0+32(FP)
c

TEXT ·Fn16815(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;D	2620(J),G;A(G)(F*1),G;K	G,G;Z	a6
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
I	O,$128;U	a0;D	60(J),G;A(G)(F*1),G;K	G,G;U	a0;D	2284(J),G;A(G)(F*1),G;K	G,G;Z	a0;D	2436(J),G;A(G)(F*1),F;K	F,F;U	a0;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn16749(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a4;I	E,$2;AI	a1;B	F,E
A	l1+12(FP),H
a0:A	H,J;A$49,H;A$2,O;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;Z	a3;B	F,E
A	l1+12(FP),J
A$2,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18859(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;Z	a3;B	F,E
A	l1+12(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn18860(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;K	E,E;Z	a2;B	32(H),H
A	l0+8(FP),F
T$2616,F;A$1,(H)(F*1);A$1,E;a1:
A E,r0+32(FP)
c
a2:B	H,F;a3:B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$9121362,J;A$1569,H;A$8821783,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
A$80,H;A$786691,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:W	E,E
A E,r0+32(FP)
c
a5:W	E,E
A E,r0+32(FP)
c
a6:A$2,E
A E,r0+32(FP)
c

TEXT ·Fn16847(SB),$72-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;D	8(H),G;A(F)(G*1),O;I	O,$1;U	a2;A	H,H;A(F)(H*1),O;A	O,N;R(F)(N*1),N;A$0,(F)(G*1);D	1(O),G;A	G,(F)(H*1);D-1(N),H;R	CL,H;I	H,$4;y	a1;D	1896(J),H;A(H)(F*1),H;T$768,H;R(F)(H*1),J;I	J,$255;U	a0;AB	R8B,(F)(H*1);a0:A$1,E
A E,r0+32(FP)
c
a1:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$9123752,J;A$198,H;A$8762510,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a3
A	l0+8(FP),J
A$47,H;A$232,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;U	a3;W	E,E
A E,r0+32(FP)
c
a2:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$9123752,J;A$191,H;A$8762510,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a3
A	l0+8(FP),J
A$50,H;A$110,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:W	E,E
A E,r0+32(FP)
c
a4:W	E,E
A E,r0+32(FP)
c

TEXT ·Fn16860(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	936(J),G;AG	H,(F)(G*1);D	930(J),G;AG	H,(F)(G*1);D	1896(J),G;A(G)(F*1),G;T$724,G;A	H,(F)(G*1);B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn16345(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),G
A	l0+8(FP),N
D	932(N),S;A	E,(G)(S*1);K	E,E;U	a0;B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$9123752,J;A$637,H;A$8687268,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
A$80,H;A$314,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;U	a2;W	E,E
A E,r0+24(FP)
c
a0:
A	l2+16(FP),N
A	N,S;A(S)(G*1),H;T$8,N;A(N)(G*1),O;A	E,J;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn16641(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;AV	a1;A$1,E;Q	a4;a1:B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$9123752,J;A$644,H;A$8687268,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
A$47,H;A$108,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:W	E,E
A E,r0+24(FP)
c
a3:W	E,E;a4:
A E,r0+24(FP)
c

TEXT ·Fn16867(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
D	900(J),F;n	32(E),F;I(F),$0;Z	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	H,J;A$65281,H;A$2,O;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;Z	a1;B	F,E
A	l1+12(FP),J
A$2,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18859(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;Z	a1;B	F,E
A	l1+12(FP),J
A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18859(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;Z	a1;B	32(F),G
A	l0+8(FP),H
D	828(H),N;A(N)(G*1),O;T$764,H;B	F,E
A	l1+12(FP),J
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18872(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;Z	a1;B	32(F),G
A	l0+8(FP),H
D	896(H),N;A(N)(G*1),O;T$832,H;B	F,E
A	l1+12(FP),J
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18872(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;Z	a1;B	F,E
A	l1+12(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn18860(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;K	E,E;U	a0;B	H,F;Q	a1;a0:B	H,E
A	l1+12(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn18860(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;K	E,E;U	a4;B	H,F;a1:B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$9123752,J;A$1598,H;A$8894681,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
A$80,H;A$786691,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:W	E,E
A E,r0+32(FP)
c
a3:W	E,E
A E,r0+32(FP)
c
a4:A$1,E
A E,r0+32(FP)
c
a5:A$2,E
A E,r0+32(FP)
c

TEXT ·Fn16877(SB),$96-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;D	2228(J),G;A(G)(F*1),N;K	N,N;U	a0;A$2,E;Q	a7;a0:D	608(J),N;A(N)(F*1),N;D	28(N),S;A(S)(F*1),S;I	S,$64;Z	a8
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
T$24,N;A(N)(F*1),N;R	Popcnt(SB),S;K	S,S;Z	a1;W	S,S;POPCNTL	N,S;Q	a2;a1:B	F,80a;A	G,76a;A	N,72a;A	N,E;A E,(g);P ·gcasmBitsOnesCount32(SB);B 8a,E
A	l1+12(FP),H
B	80a,F
A	l0+8(FP),J
A	76a,G;A	72a,N;B	E,S
B	m+0(FP),E
a2:I	S,$1;U	a3;BTSQ$32,N;BSFQ	N,N;I	N,$23;AJ	a3;C	N,N;A	H,O;B	N,H;A$1,S;AC	H,S;K$12846084,S;U	a8;A	O,H;a3:A	H,J;A$22,H;A$2,O;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;Z	a4;B	F,E
A	l1+12(FP),J
W	H,H;A$2,O;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;Z	a4;A$1,E;Q	a7;a4:B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$9123752,J;A$1898,H;A$8772056,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a5
A	l0+8(FP),J
A$80,H;A$786691,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:W	E,E
A E,r0+32(FP)
c
a6:W	E,E;a7:
A E,r0+32(FP)
c
a8:A$0,(F)(G*1);A$2,E
A E,r0+32(FP)
c

TEXT ·Fn16887(SB),$88-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;D	2282(J),G;R(G)(F*1),N;K	N,N;Z	a6;D	2283(J),N;R(N)(F*1),N;I	N,$1;U	a5;B	·_consts+1128(SB),N;T	J,N;A(F)(N*1),N;K	N,N;Z	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,76a;A	H,J;A$20,H;A$2,O;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;Z	a1;B	F,E
A	l1+12(FP),J
A$2,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18859(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;Z	a1;B	32(F),G;A	76a,N;R(G)(N*1),H;B	F,E
A	l1+12(FP),J
A$1,O;B E,(g);A J,8a;B H,16a;A O,24a;P ·gcasmFwdFn18870(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;Z	a1;B	F,E
A	l1+12(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn18860(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;K	E,E;Z	a0;A$1,E;Q	a4;a0:B	H,F;a1:B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$9123752,J;A$2404,H;A$8915767,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
A$80,H;A$786691,O;W	G,G;A	G,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:W	E,E
A E,r0+32(FP)
c
a3:W	E,E;a4:
A E,r0+32(FP)
c
a5:AG$0,(F)(G*1);A$2,E
A E,r0+32(FP)
c
a6:D	2283(J),H;AB$0,(F)(H*1);A$2,E
A E,r0+32(FP)
c

TEXT ·Fn17087(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;A	80(E),S;A	S,72a;D-16(S),M;A	M,80(E);D-4(S),M;A	J,(F)(M*1);K	H,H;Z	a0;A	H,M;A(F)(M*1),F;K	F,F;Z	a1;a0:D-4(S),J;A	G,N;A$-1,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn17088(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;Z	a5;Q	a3;a1:
A	O,l2+16(FP)
A	G,l3+20(FP)
B	M,88a;D-4(S),J;A	J,84a;W	H,H;A	G,N;A$-1,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn17088(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a3;K	E,E;AV	a5;A	E,80a;A	E,J;A$9133127,H;A$65,O;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a3;K	E,E;U	a2;A$-1,E;Q	a5;a2:A	E,76a;B	32(F),S;A	72a,H;D-8(H),M;A	E,(S)(M*1);T$-8,H;B	F,E;A	84a,J
A	l2+16(FP),O
A$-1,G
A	l3+20(FP),N
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn17088(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:W	E,E
A E,r0+24(FP)
c
a4:B	32(F),H;B	88a,J;A	76a,G;A	G,(H)(J*1);A	80a,E;a5:A	72a,H;A	H,80(F)
A E,r0+24(FP)
c

TEXT ·Fn17146(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	J,J;U	a0;W	E,E;Q	a7;a0:K	H,H;U	a1;W	E,E;Q	a7;a1:
B	E,m+0(FP)
A	H,l1+12(FP)
B	32(E),F;A	J,G;B	G,64a;A(G)(F*1),O;K	O,O;Z	a2
A	J,l0+8(FP)
A	O,J;B E,(g);A J,8a;P ·gcasmFwdFn17014(SB)
B	m+0(FP),E
I	40(E),$0;U	a9;B	32(E),F
A	l1+12(FP),H
A	l0+8(FP),J
B	64a,G;a2:A$0,(F)(G*1);D	4(J),O;A	O,60a;A(O)(F*1),J;K	J,J;Z	a3;B E,(g);A J,8a;P ·gcasmFwdFn17124(SB)
B	m+0(FP),E
I	40(E),$0;U	a9;B	32(E),F
A	l1+12(FP),H
B	64a,G;A	60a,O;a3:A$0,(F)(O*1);A	H,N;A(F)(N*1),J;K	J,J;Z	a4;B E,(g);A J,8a;P ·gcasmFwdFn19072(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a9;B	32(H),F;B	64a,G;A	E,(F)(G*1);K	E,E;Z	a8;B	H,E
A	l1+12(FP),H
A	60a,O;a4:T$4,H;A(F)(H*1),F;K	F,F;Z	a6;A	H,56a;A$24126376,J;B E,(g);A J,8a;P ·gcasmFwdFn17099(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a9;B	32(H),F;A	60a,G;A	E,(F)(G*1);K	E,E;U	a5;W	E,E;Q	a7;a5:A	56a,G;A(G)(F*1),G;A	G,N;A(N)(F*1),N;T$4,G;A(G)(F*1),O;A	E,J;B	H,E;A	N,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17037(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a9;K	E,E;U	a6;W	E,E;Q	a7;a6:A$1,E;a7:
A E,r0+16(FP)
c
a8:W	E,E
A E,r0+16(FP)
c
a9:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn17174(SB),$88-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);A$5,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn19019(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;Z	a2;A	E,64a;B	32(F),G;A	E,N;A(N)(G*1),S;K	S,S;Z	aa;A	S,M;A(M)(G*1),V;K	V,V;U	a0;W	S,S;Q	a1;a0:D-1(V),X;A	X,(G)(M*1);D	8(S),M;A(G)(M*1),X;T$4,S;K	X,X;AP	R12B;R	R12B,X;I	V,$3;Ay	R13B;R	R13B,d;AA	d,X;A	X,(G)(M*1);A(S)(G*1),S;D(S)(V*4),S;D-4(S),S;A	S,S;A(S)(G*1),S;a1:K	S,S;Z	aa;B	N,72a;Q	a6;a2:B	F,E;A$4,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn19019(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a4;A	E,68a;B	F,E;A$4,J;A$1,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn19022(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;Z	a3;B	F,E;A	68a,J;A$9133043,H;A$74,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;a3:
c
a4:
c
a5:A	N,S;B	F,G;B	E,F;a6:A	S,60a;D	8(S),N;A(N)(G*1),J;B	F,E;A$9133043,H;A$95,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A	60a,J;A$9133043,H;A$97,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),F;B	72a,G;A(F)(G*1),N;K	N,N;U	a7;W	N,N;Q	a9;a7:A	N,S;A(S)(F*1),M;K	M,M;U	a8;W	N,N;Q	a9;a8:D-1(M),V;A	V,(F)(S*1);D	8(N),S;A(F)(S*1),V;T$4,N;K	V,V;AP	R11B;R	R11B,V;I	M,$3;Ay	R12B;R	R12B,X;AA	X,V;A	V,(F)(S*1);A(N)(F*1),N;D(N)(M*4),N;D-4(N),N;A	N,N;A(N)(F*1),N;a9:K	N,N;U	a5;B	G,N;B	F,G;B	E,F;aa:A(G)(N*1),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn19439(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A	64a,J;A$9133043,H;A$413,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$5,J;A$1,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn19022(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a4;B	E,F;Q	a2

TEXT ·Fn17238(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	80(E),J;A	J,60a;D-528(J),N;A	N,72a;A	N,80(E);D-4(J),S;A	O,(F)(S*1);D-8(J),S;A	S,76a;A	O,(F)(S*1);A	N,J;A	O,G;A	H,O;A$512,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37964(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a3;K	E,E;AK	a0;A$-1,E;Q	a4;a0:I	E,$512;AI	a2;D	1(E),J;A	J,64a;B	F,E;A$9121425,H;A$218,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a3;K	E,E;U	a1;A$-1,E;Q	a4;a1:A	E,68a;B	32(F),N;A	76a,S;A(N)(S*1),G;A	E,J;A	64a,H
A	l1+12(FP),O
B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37964(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a3
A	l0+8(FP),J
A	68a,H;A	E,O;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17210(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a3;A	E,56a;B	F,E;A	68a,J;A$9121425,H;A$224,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a3;A	56a,E;Q	a4;a2:
A	l0+8(FP),J
A	72a,H;A	E,O;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17210(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:W	E,E
A E,r0+24(FP)
c
a4:A	60a,H;A	H,80(F)
A E,r0+24(FP)
c

TEXT ·Fn17504(SB),$56-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	8(J),G;A(F)(G*1),G;I	G,$1;U	a9;T$4,J;A(J)(F*1),J;T$4,J;A(F)(J*1),J;K	H,H;Z	a0;A	H,G;A$0,(F)(G*1);a0:K	O,O;Z	a1;A	O,G;A$0,(F)(G*1);a1:A	J,G;A(F)(G*1),G;K	G,G;U	a2;A$1,E;Q	a8;a2:I	G,$1;U	a3;A$1,E;Q	a8;a3:I	G,$2;U	a7;K	H,H;Z	a4;D	4(J),G;A(F)(G*1),G;A(G)(F*1),G;A	H,H;A	G,(F)(H*1);K	O,O;Q	a5;a4:K	O,O;a5:U	a6;A$1,E;Q	a8;a6:D	4(J),H;A(F)(H*1),H;T$4,H;A(H)(F*1),H;A	O,J;A	H,(F)(J*1);A$1,E;Q	a8;a7:W	E,E;a8:
A E,r0+24(FP)
c
a9:
B	E,m+0(FP)
B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	aa;A$9128476,J;A$59,H;A$9020663,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	aa;A$46,J;A$181,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	ab;aa:W	E,E
A E,r0+24(FP)
c
ab:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn17547(SB),$112-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;D	12(J),S;A(S)(F*1),M;K	M,M;U	a0;A$-1,M;Q	a1;a0:A	M,M;A(M)(F*1),M;a1:D	24(J),V;A(V)(F*1),X;K	X,X;U	a2;A$-1,X;Q	a3;a2:A	X,X;A(X)(F*1),X;a3:
B	E,m+0(FP)
A	S,100a;A	V,96a;A	X,84a;A	M,88a;A$-56,H;Q	a5;a4:B	32(F),V;D	8(S),H;B	F,E;A	100a,S;A	88a,M;B	V,F;a5:A	H,92a;B	·_consts+1136(SB),V;T	H,V;A(V)(F*1),J;A	J,80a;B	·_consts+1144(SB),V;T	H,V;A(V)(F*1),H;A	H,76a;A(F)(S*1),G;K	M,M;BC	DL;R	DL,N;A$1,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn17548(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a7;K	E,E;Z	a6;B	32(F),S;A	96a,M;A(M)(S*1),G;A	84a,S;K	S,S;BC	R9B;R	R9B,N;B	F,E;A	80a,J;A	76a,H;A$2,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn17548(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a7;K	E,E;Z	a6;A	92a,S;I	S,$-8;U	a4;A$1,E
A E,r0+16(FP)
c
a6:B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;A$9120892,J;A$268,H;A$8584043,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;A$46,J;A$161,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a7;W	E,E
A E,r0+16(FP)
c
a7:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn17602(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;D-16(F),G;A	G,80(E);K	J,J;U	a0;W	H,H;Q	a7;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	F,60a;D-4(F),H;A$10,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn37980(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a5;B	32(F),G;A	60a,O;D-4(O),N;A(G)(N*1),N;K	N,N;Z	a1;A	N,S;R(G)(S*1),G;K	G,G;Z	a1
A	l0+8(FP),G
A	l1+12(FP),S
T	S,G;I	N,G;Z	a1;B	F,E;A	O,F;W	H,H;Q	a7;a1:K	E,E;AK	a2;A$760,E;A$187,H;Q	a4;a2:
A	l2+16(FP),J
A	E,H;B	F,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17075(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;Z	a3;B	F,E;A	60a,F;A$1,H;Q	a7;a3:A$764,E;A$524301,H;a4:A	H,64a;A	E,68a;B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$9126126,J;A	68a,H;A$9140011,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$13,J;A	64a,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:B	F,E;A	60a,F;W	H,H;a7:A	F,80(E);A	H,E
A E,r0+24(FP)
c

TEXT ·Fn1764(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;D	24(J),F;A	F,84a;A(F)(H*1),F;D	16(J),G;A(G)(H*1),H;AU	H;AD$30,H;s$1,H;t	H,F;AC$4,F;D	64(F),J;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a0;B	32(H),F;D	8(E),G;B$0,(F)(G*1);A	E,N;B$0,(F)(N*1);B	·_consts+136(SB),N;A(N)(F*1),N
A	l0+8(FP),J
A	J,O;Q	a2;a0:W	E,E
A E,r0+16(FP)
c
a1:A	S,J;a2:A	J,S;R(S)(F*1),S;I	S,$1;U	a3;D	364(J),S;A(S)(F*1),S;T$84,S;A(S)(F*1),S;I	S,N;Z	a4;a3:D	8(J),S;A(S)(F*1),S;K	S,S;U	a1;a4:A	E,68a;A	G,80a;D	4(J),N;A(N)(F*1),J;A	J,72a;D	8(J),N;B(N)(F*1),S;AZ	S,S;U	a5;A	N,76a;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),F;A	76a,H;B(H)(F*1),S;A	68a,E
B	m+0(FP),H
A	72a,J;A	80a,G
A	l0+8(FP),O
a5:B	·_consts+144(SB),N;A(N)(F*1),N;B	·_consts+152(SB),M;A(M)(F*1),M;AA	S,M;D(N)(M*4),M;A	M,M;A(M)(F*1),M;I	M,$-1;Z	a6;D(N)(M*1),V;D	24(V),V;A	V,V;A(V)(F*1),V;T	N,M;I	V,J;Z	am;A	N,60a;B	S,88a;Q	an;a6:W	J,J;a7:K	J,J;Z	a8;A	J,N;A(F)(N*1),N;Q	a9;a8:W	N,N;a9:A	N,(F)(G*1);D	16(E),J;B	H,E;A	O,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),F
I	40(F),$0;U	a0;B	32(F),H;A	68a,E;D	40(E),F;A$0,(H)(F*1);A	84a,F;A(F)(H*1),F;K	F,F;Z	ad
A	l0+8(FP),J
D	19(J),G;R(G)(H*1),G;AE$1,G;y	aa;D	216(J),G;A(G)(H*1),G;K	G,G;U	ab;aa:D	32(J),G;Q	ac;ab:B	·_consts+160(SB),O;A(O)(H*1),O;T	G,O;A	O,O;A(O)(H*1),G;ac:A	G,G;A(G)(H*1),G;A	F,O;AC$4,F;A	J,J;R(J)(H*1),J;D	48(E),N;T	G,F;I	J,$1;U	ak;A	O,J;s$3,O;K	O,O;U	ai;Q	ae;ad:
A E,r0+16(FP)
c
ae:AM	J;s$268435455,J;I	J,$3;y	ag;Q	ad;af:T$64,N;A	J,G;ag:D	8(G),J;B(J)(H*1),J;D	8(N),O;B	J,(H)(O*1);A	G,J;B(J)(H*1),J;A	N,O;B	J,(H)(O*1);D	24(G),J;A	J,J;B(J)(H*1),J;D	24(N),O;A	O,O;B	J,(H)(O*1);D	16(G),J;A	J,J;B(J)(H*1),J;D	16(N),O;A	O,O;B	J,(H)(O*1);D	40(G),J;A	J,J;B(J)(H*1),J;D	40(N),O;A	O,O;B	J,(H)(O*1);D	32(G),J;A	J,J;B(J)(H*1),J;D	32(N),O;A	O,O;B	J,(H)(O*1);D	48(G),J;A	J,J;B(J)(H*1),J;D	48(N),O;A	O,O;B	J,(H)(O*1);D	56(G),J;A	J,J;B(J)(H*1),J;D	56(N),O;A	O,O;B	J,(H)(O*1);D	64(G),J;I	J,F;U	af;Q	ad;ah:AM	O;ai:D	8(G),S;B(S)(H*1),S;D	8(N),M;B	S,(H)(M*1);A	G,S;B(S)(H*1),S;A	N,M;B	S,(H)(M*1);T$16,N;T$16,G;I	O,$1;U	ah;Q	ae;aj:T$16,N;A	J,G;ak:D	4(G),J;A	J,J;A(J)(H*1),J;A	G,O;A(O)(H*1),O;D	8(G),S;A	S,S;A(S)(H*1),S;D	8(N),M;A	M,M;A	S,(H)(M*1);D	4(N),M;A	M,M;A	J,(H)(M*1);A	N,J;A	O,(H)(J*1);K$65280,S;Z	al;A	O,J;u(H)(J*1);al:D	12(G),J;A	J,J;A(J)(H*1),J;D	12(N),O;A	O,O;A	J,(H)(O*1);D	16(G),J;I	J,F;U	aj;Q	ad;am:A	M,J;Q	a7;an:D	16(M),X;B(F)(X*1),X;k	X,S;U	ao;K	V,V;Z	ao;D	16(V),X;A(F)(X*1),X;D	16(J),d;A(F)(d*1),d;I	d,X;U	ao;A	M,64a;D	20(V),F;D	20(J),G;B	H,E;A	F,J;A	G,H;A	X,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;Z	aq;A	68a,E;B	F,H;A	72a,J
A	l0+8(FP),O
A	60a,N;B	88a,S;A	64a,M;B	G,F;A	80a,G;ao:T$12,M;A(M)(F*1),M;I	M,$-1;Z	ap;D(M)(N*1),V;D	24(V),V;A	V,V;A(F)(V*1),V;T	N,M;I	V,J;U	an;Q	am;ap:W	J,J;Q	a7;aq:A	68a,E;B	F,H
A	l0+8(FP),O
B	G,F;A	64a,M;A	80a,G;Q	am

TEXT ·Fn17690(SB),$328-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;K	J,J;A$0,N;A$24165648,S;l	S,N;K	N,N;U	a0;K	J,J;AR	R8B;R	R8B,N;Q	ak;a0:A	J,N;B	·_consts+1152(SB),S;B	·_consts+1160(SB),M;R(M)(F*1),M;A(F)(N*1),N;A(S)(F*1),S;AE$2,M;AI	a2;D	16(J),M;R(F)(M*1),M;AE$2,M;AI	a2;B	·_consts+1168(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;A	M,X;t	V,M;K	M,M;U	aj;K	X,X;AQ	a1;W	M,M;Q	aj;a1:D(N)(X*4),N;D-4(N),N;D	1(X),M;D(S)(X*4),S;D-4(S),S;Q	dj;a2:B	·_consts+1168(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;I	V,M;AV	a3;A	M,X;Q	a4;a3:A	M,X;A	V,M;a4:A	N,272a;A	M,88a;A	80(E),d;K	M,M;AQ	a5;I	V,X;A$0,f;Q	a8;a5:A	S,268a;A	S,f;W	S,S;A	S,144a;A	f,S;Q	a7;a6:AM	M;T$4,S;T$4,N
A	l2+16(FP),O
A	H,V;A	268a,f;A	G,144a
A	l1+12(FP),H
A	l3+20(FP),G
a7:A	S,H;A(H)(F*1),H;A	H,312a;A	N,O;A(O)(F*1),O;A	O,308a;W	O,H;A	312a,G;t	O,G;W	O,G;AA	H,G;A	312a,f;W	f,G;AY$31,G;A	G,252a;AU	G;t	f,O;W	f,O;AA	H,O;A	308a,f;W	f,O;AY$31,O;A	O,f;AU	O;D-4(d),H;A	O,(F)(H*1);A	V,H;A	144a,V;s	V,G;A	252a,V;AA	V,G;s	O,G;s$1,f;AA	f,G;I	M,$1;U	a6;I	H,X
A	l2+16(FP),O
A	272a,N;A	268a,S;A	88a,M;A	H,V;A	G,f
A	l1+12(FP),H
A	l3+20(FP),G
a8:A	d,96a;AK	ad;A	X,316a;t	M,X;AE$0,X;y	a9;D(S)(M*4),H;A	H,H;A(F)(H*1),H;D-4(d),O;D	1(M),G;K	H,H;A$-1,N;A$0,d;l	d,N;A	N,264a;AU	N;A	N,(F)(O*1);s$1,N;A	264a,d;s	d,f;AA	N,f
A	l1+12(FP),H
A	l2+16(FP),O
A	272a,N;A	96a,d;A	G,M
A	l3+20(FP),G
a9:I	X,$1;U	aa;A	316a,S;I	V,S;A	88a,M;Q	ad;aa:D(S)(M*4),S;A	316a,X;t	M,X;Q	ac;ab:T$-2,X;T$8,S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
A	N,f;A	272a,N;ac:A	S,M;A(M)(F*1),M;D-4(d),H;D	4(S),O;A	O,O;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,260a;AU	M;A	M,(F)(H*1);A(O)(F*1),O;s$1,M;A	260a,N;s	f,N;AA	M,N;K	O,O;A$-1,M;l	G,M;A	M,f;AU	M;A	M,(F)(H*1);s$1,M;s	f,N;AA	M,N;I	X,$2;U	ab;A	316a,S;I	V,S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
A	88a,M;A	N,f;A	272a,N;ad:AQ	ae;A	f,M;Q	aj;ae:A	V,S;t	M,V;AE$0,V;y	af;D(N)(M*4),X;A	X,X;A(F)(X*1),X;D-4(d),H;u	M;K	X,X;A$-1,X;A$0,G;l	G,X;A	X,196a;AU	X;A	X,(F)(H*1);A	196a,G;s	G,f;AA	X,f
A	l1+12(FP),H
A	l3+20(FP),G
af:I	V,$1;U	ag;A	f,M;Q	aj;ag:D(N)(M*4),N;t	M,S;Q	ai;ah:T$-2,S;T$8,N
A	l3+20(FP),G
A	d,f;A	96a,d;ai:A	N,M;A(M)(F*1),M;D-4(d),V;D	4(N),X;A	X,X;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,192a;AU	M;A	M,(F)(V*1);A(X)(F*1),X;A	192a,d;s	f,d;AA	M,d;K	X,X;A$-1,M;l	G,M;A	M,X;AU	M;A	M,(F)(V*1);s	X,d;AA	M,d;I	S,$2;U	ah
A	l3+20(FP),G
A	d,M;aj:A	M,N;ak:
A	J,l0+8(FP)
K	N,N;Z	ar;K	J,J;A$0,N;A$24165668,S;l	S,N;K	N,N;U	al;K	J,J;AR	R8B;R	R8B,N;Q	bc;al:A	J,N;B	·_consts+1176(SB),S;B	·_consts+1184(SB),M;R(M)(F*1),M;A(F)(N*1),N;A(S)(F*1),S;AE$2,M;AI	an;D	16(J),M;R(F)(M*1),M;AE$2,M;AI	an;B	·_consts+1192(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;A	M,X;t	V,M;K	M,M;U	bb;K	X,X;AQ	am;W	M,M;Q	bb;am:D(N)(X*4),N;D-4(N),N;D	1(X),M;D(S)(X*4),S;D-4(S),S;Q	dg;an:B	·_consts+1192(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;I	V,M;AV	ao;A	M,X;Q	ap;ao:A	M,X;A	V,M;ap:A	N,188a;A	M,84a;A	80(E),d;K	M,M;AQ	aq;I	V,X;A$0,f;Q	b0;aq:A	S,184a;A	S,f;W	S,S;A	S,124a;A	f,S;Q	az;ar:A$11137,N;as:K	N,N;A$24168228,N;A$24168456,S;l	S,N;K	G,G;U	at;W	F,F;Q	au;at:D	48(G),S;A(S)(F*1),F;au:
B	E,m+0(FP)
A	F,J;W	H,H;A	N,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17754(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	av;K	E,E;Z	aw;A	E,256a;A	E,J
A	l0+8(FP),H
A	l1+12(FP),O
A	l2+16(FP),G
A	l3+20(FP),N
B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn17768(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	av;K	E,E;U	ax;B	F,E;A	256a,J;B E,(g);A J,8a;P ·gcasmFwdFn17755(SB)
B	m+0(FP),H
I	40(H),$0;Z	aw;av:W	E,E
A E,r0+24(FP)
c
aw:W	E,E
A E,r0+24(FP)
c
ax:A	256a,E
A E,r0+24(FP)
c
ay:AM	M;T$4,S;T$4,N
A	l2+16(FP),O
A	H,V;A	184a,f;A	G,124a
A	l1+12(FP),H
A	l3+20(FP),G
az:A	S,H;A(H)(F*1),H;A	H,304a;A	N,O;A(O)(F*1),O;A	O,300a;W	O,H;A	304a,G;t	O,G;W	O,G;AA	H,G;A	304a,f;W	f,G;AY$31,G;A	G,132a;AU	G;t	f,O;W	f,O;AA	H,O;A	300a,f;W	f,O;AY$31,O;A	O,f;AU	O;D-4(d),H;A	O,(F)(H*1);A	V,H;A	124a,V;s	V,G;A	132a,V;AA	V,G;s	O,G;s$1,f;AA	f,G;I	M,$1;U	ay;I	H,X
A	l2+16(FP),O
A	188a,N;A	184a,S;A	84a,M;A	H,V;A	G,f
A	l1+12(FP),H
A	l3+20(FP),G
b0:A	d,92a;AK	b5;A	X,316a;t	M,X;AE$0,X;y	b1;D(S)(M*4),H;A	H,H;A(F)(H*1),H;D-4(d),O;D	1(M),G;K	H,H;A$-1,N;A$0,d;l	d,N;A	N,180a;AU	N;A	N,(F)(O*1);s$1,N;A	180a,d;s	d,f;AA	N,f
A	l1+12(FP),H
A	l2+16(FP),O
A	188a,N;A	92a,d;A	G,M
A	l3+20(FP),G
b1:I	X,$1;U	b2;A	316a,S;I	V,S;A	84a,M;Q	b5;b2:D(S)(M*4),S;A	316a,X;t	M,X;Q	b4;b3:T$-2,X;T$8,S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
A	N,f;A	188a,N;b4:A	S,M;A(M)(F*1),M;D-4(d),H;D	4(S),O;A	O,O;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,176a;AU	M;A	M,(F)(H*1);A(O)(F*1),O;s$1,M;A	176a,N;s	f,N;AA	M,N;K	O,O;A$-1,M;l	G,M;A	M,f;AU	M;A	M,(F)(H*1);s$1,M;s	f,N;AA	M,N;I	X,$2;U	b3;A	316a,S;I	V,S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
A	84a,M;A	N,f;A	188a,N;b5:AQ	b6;A	f,M;Q	bb;b6:A	V,S;t	M,V;AE$0,V;y	b7;D(N)(M*4),X;A	X,X;A(F)(X*1),X;D-4(d),H;u	M;K	X,X;A$-1,X;A$0,G;l	G,X;A	X,172a;AU	X;A	X,(F)(H*1);A	172a,G;s	G,f;AA	X,f
A	l1+12(FP),H
A	l3+20(FP),G
b7:I	V,$1;U	b8;A	f,M;Q	bb;b8:D(N)(M*4),N;t	M,S;Q	ba;b9:T$-2,S;T$8,N
A	l3+20(FP),G
A	d,f;A	92a,d;ba:A	N,M;A(M)(F*1),M;D-4(d),V;D	4(N),X;A	X,X;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,168a;AU	M;A	M,(F)(V*1);A(X)(F*1),X;A	168a,d;s	f,d;AA	M,d;K	X,X;A$-1,M;l	G,M;A	M,X;AU	M;A	M,(F)(V*1);s	X,d;AA	M,d;I	S,$2;U	b9
A	l3+20(FP),G
A	d,M;bb:A	M,N;bc:K	N,N;Z	bj;K	J,J;A$0,N;A$24165688,S;l	S,N;K	N,N;U	bd;K	J,J;AR	R8B;R	R8B,N;Q	by;bd:A	J,N;B	·_consts+1200(SB),S;B	·_consts+1208(SB),M;R(M)(F*1),M;A(F)(N*1),N;A(S)(F*1),S;AE$2,M;AI	bf;D	16(J),M;R(F)(M*1),M;AE$2,M;AI	bf;B	·_consts+1216(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;A	M,X;t	V,M;K	M,M;U	bx;K	X,X;AQ	be;W	M,M;Q	bx;be:D(N)(X*4),N;D-4(N),N;D	1(X),M;D(S)(X*4),S;D-4(S),S;Q	dd;bf:B	·_consts+1216(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;I	V,M;AV	bg;A	M,X;Q	bh;bg:A	M,X;A	V,M;bh:A	N,164a;A	M,80a;A	80(E),d;K	M,M;AQ	bi;I	V,X;A$0,f;Q	bm;bi:A	S,160a;A	S,f;W	S,S;A	S,116a;A	f,S;Q	bl;bj:A$11138,N;Q	as;bk:AM	M;T$4,S;T$4,N;A	H,V;A	O,X;A	160a,f;A	G,116a
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
bl:A	S,H;A(H)(F*1),H;A	H,296a;A	N,O;A(O)(F*1),O;A	O,292a;W	O,H;A	296a,G;t	O,G;W	O,G;AA	H,G;A	296a,f;W	f,G;AY$31,G;A	G,128a;AU	G;t	f,O;W	O,f;AA	H,f;A	V,H;A	292a,V;W	V,f;AY$31,f;A	f,V;AU	f;D-4(d),O;A	f,(F)(O*1);A	X,O;A	116a,X;s	X,G;A	128a,X;AA	X,G;s	f,G;s$1,V;AA	V,G;I	M,$1;U	bk;I	H,O;A	164a,N;A	160a,S;A	80a,M;A	H,V;A	O,X;A	G,f
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
bm:A	d,104a;AK	br;A	X,316a;t	M,X;AE$0,X;y	bn;D(S)(M*4),H;A	H,H;A(F)(H*1),H;D-4(d),O;D	1(M),G;K	H,H;A$-1,N;A$0,d;l	d,N;A	N,156a;AU	N;A	N,(F)(O*1);s$1,N;A	156a,d;s	d,f;AA	N,f
A	l1+12(FP),H
A	l2+16(FP),O
A	164a,N;A	104a,d;A	G,M
A	l3+20(FP),G
bn:I	X,$1;U	bo;A	316a,S;I	V,S;A	80a,M;Q	br;bo:D(S)(M*4),S;A	316a,X;t	M,X;Q	bq;bp:T$-2,X;T$8,S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
A	N,f;A	164a,N;bq:A	S,M;A(M)(F*1),M;D-4(d),H;D	4(S),O;A	O,O;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,152a;AU	M;A	M,(F)(H*1);A(O)(F*1),O;s$1,M;A	152a,N;s	f,N;AA	M,N;K	O,O;A$-1,M;l	G,M;A	M,f;AU	M;A	M,(F)(H*1);s$1,M;s	f,N;AA	M,N;I	X,$2;U	bp;A	316a,S;I	V,S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
A	80a,M;A	N,f;A	164a,N;br:AQ	bs;A	f,M;Q	bx;bs:A	V,S;t	M,V;AE$0,V;y	bt;D(N)(M*4),X;A	X,X;A(F)(X*1),X;D-4(d),H;u	M;K	X,X;A$-1,X;A$0,G;l	G,X;A	X,148a;AU	X;A	X,(F)(H*1);A	148a,G;s	G,f;AA	X,f
A	l1+12(FP),H
A	l3+20(FP),G
bt:I	V,$1;U	bu;A	f,M;Q	bx;bu:D(N)(M*4),N;t	M,S;Q	bw;bv:T$-2,S;T$8,N
A	l3+20(FP),G
A	d,f;A	104a,d;bw:A	N,M;A(M)(F*1),M;D-4(d),V;D	4(N),X;A	X,X;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,248a;AU	M;A	M,(F)(V*1);A(X)(F*1),X;A	248a,d;s	f,d;AA	M,d;K	X,X;A$-1,M;l	G,M;A	M,X;AU	M;A	M,(F)(V*1);s	X,d;AA	M,d;I	S,$2;U	bv
A	l3+20(FP),G
A	d,M;bx:A	M,N;by:K	N,N;Z	c5;K	J,J;A$0,N;A$24165708,S;l	S,N;K	N,N;U	bz;K	J,J;AR	R8B;R	R8B,N;Q	ck;bz:A	J,N;B	·_consts+1224(SB),S;B	·_consts+1232(SB),M;R(M)(F*1),M;A(F)(N*1),N;A(S)(F*1),S;AE$2,M;AI	c1;D	16(J),M;R(F)(M*1),M;AE$2,M;AI	c1;B	·_consts+1240(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;A	M,X;t	V,M;K	M,M;U	cj;K	X,X;AQ	c0;W	M,M;Q	cj;c0:D(N)(X*4),N;D-4(N),N;D	1(X),M;D(S)(X*4),S;D-4(S),S;Q	da;c1:B	·_consts+1240(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;I	V,M;AV	c2;A	M,X;Q	c3;c2:A	M,X;A	V,M;c3:A	N,244a;A	M,76a;A	80(E),d;K	M,M;AQ	c4;I	V,X;A$0,f;Q	c8;c4:A	S,240a;A	S,f;W	S,S;A	S,120a;A	f,S;Q	c7;c5:A$11139,N;Q	as;c6:AM	M;T$4,S;T$4,N;A	H,V;A	O,X;A	240a,f;A	G,120a
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
c7:A	S,H;A(H)(F*1),H;A	H,288a;A	N,O;A(O)(F*1),O;A	O,284a;W	O,H;A	288a,G;t	O,G;W	O,G;AA	H,G;A	288a,f;W	f,G;AY$31,G;A	G,140a;AU	G;t	f,O;W	O,f;AA	H,f;A	V,H;A	284a,V;W	V,f;AY$31,f;A	f,V;AU	f;D-4(d),O;A	f,(F)(O*1);A	X,O;A	120a,X;s	X,G;A	140a,X;AA	X,G;s	f,G;s$1,V;AA	V,G;I	M,$1;U	c6;I	H,O;A	244a,N;A	240a,S;A	76a,M;A	H,V;A	O,X;A	G,f
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
c8:A	d,100a;AK	cd;A	X,316a;t	M,X;AE$0,X;y	c9;D(S)(M*4),H;A	H,H;A(F)(H*1),H;D-4(d),O;D	1(M),G;K	H,H;A$-1,N;A$0,d;l	d,N;A	N,236a;AU	N;A	N,(F)(O*1);s$1,N;A	236a,d;s	d,f;AA	N,f
A	l1+12(FP),H
A	l2+16(FP),O
A	244a,N;A	100a,d;A	G,M
A	l3+20(FP),G
c9:I	X,$1;U	ca;A	316a,S;I	V,S;A	76a,M;Q	cd;ca:D(S)(M*4),S;A	316a,X;t	M,X;Q	cc;cb:T$-2,X;T$8,S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
A	N,f;A	244a,N;cc:A	S,M;A(M)(F*1),M;D-4(d),H;D	4(S),O;A	O,O;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,232a;AU	M;A	M,(F)(H*1);A(O)(F*1),O;s$1,M;A	232a,N;s	f,N;AA	M,N;K	O,O;A$-1,M;l	G,M;A	M,f;AU	M;A	M,(F)(H*1);s$1,M;s	f,N;AA	M,N;I	X,$2;U	cb;A	316a,S;I	V,S
A	l1+12(FP),H
A	l3+20(FP),G
A	l2+16(FP),O
A	76a,M;A	N,f;A	244a,N;cd:AQ	ce;A	f,M;Q	cj;ce:A	V,S;t	M,V;AE$0,V;y	cf;D(N)(M*4),X;A	X,X;A(F)(X*1),X;D-4(d),H;u	M;K	X,X;A$-1,X;A$0,G;l	G,X;A	X,228a;AU	X;A	X,(F)(H*1);A	228a,G;s	G,f;AA	X,f
A	l1+12(FP),H
A	l3+20(FP),G
cf:I	V,$1;U	cg;A	f,M;Q	cj;cg:D(N)(M*4),N;t	M,S;Q	ci;ch:T$-2,S;T$8,N
A	l3+20(FP),G
A	d,f;A	100a,d;ci:A	N,M;A(M)(F*1),M;D-4(d),V;D	4(N),X;A	X,X;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,224a;AU	M;A	M,(F)(V*1);A(X)(F*1),X;A	224a,d;s	f,d;AA	M,d;K	X,X;A$-1,M;l	G,M;A	M,X;AU	M;A	M,(F)(V*1);s	X,d;AA	M,d;I	S,$2;U	ch
A	l3+20(FP),G
A	d,M;cj:A	M,N;ck:K	N,N;Z	cs;K	J,J;A$0,N;A$24165728,S;l	S,N;K	N,N;Z	cr;A	J,N;B	·_consts+1248(SB),S;B	·_consts+1256(SB),M;R(M)(F*1),M;A(F)(N*1),N;A(S)(F*1),S;AE$2,M;AI	cn;D	16(J),M;R(F)(M*1),M;AE$2,M;AI	cn;B	·_consts+1264(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;A	M,X;t	V,M;K	M,M;U	cm;K	X,X;AV	cl;D(N)(X*4),N;D-4(N),N;D	1(X),M;D(S)(X*4),S;D-4(S),S;Q	d7;cl:W	f,f;Q	d3;cm:A	M,f;Q	d3;cn:B	·_consts+1264(SB),M;A(F)(M*1),M;D	4(J),V;A(F)(V*1),V;I	V,M;AV	co;A	M,X;Q	cp;co:A	M,X;A	V,M;cp:A	N,220a;A	M,72a;A	80(E),d;K	M,M;AQ	cq;I	V,X;A$0,f;Q	cw;cq:A	S,216a;A	S,f;W	S,S;A	S,112a;A	f,S;Q	cv;cr:K	J,J;AR	R8B;R	R8B,N;Q	ct;cs:A$11140,N;Q	as;ct:K	N,N;A$11141,N;A$0,S;l	S,N;Q	as;cu:AM	M;T$4,S;T$4,N
A	l2+16(FP),O
A	H,V;A	J,X;A	216a,f;A	G,112a
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
cv:A	S,H;A(H)(F*1),H;A	H,280a;A	N,J;A(J)(F*1),J;A	J,276a;W	J,H;A	280a,G;t	J,G;W	J,G;AA	H,G;A	280a,f;W	f,G;AY$31,G;A	G,136a;AU	G;D-4(d),O;t	f,J;W	J,f;AA	H,f;A	V,H;A	276a,V;W	V,f;AY$31,f;A	f,V;AU	f;A	f,(F)(O*1);A	X,J;A	112a,X;s	X,G;A	136a,X;AA	X,G;s	f,G;s$1,V;AA	V,G;I	M,$1;U	cu;I	H,J
A	l2+16(FP),O
A	220a,N;A	216a,S;A	72a,M;A	H,V;A	J,X;A	G,f
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
cw:AK	d1;A	X,316a;t	M,X;AE$0,X;y	cx;D(S)(M*4),H;A	H,H;A(F)(H*1),H;D-4(d),J;D	1(M),O;K	H,H;A$-1,G;A$0,N;l	N,G;A	G,212a;AU	G;A	G,(F)(J*1);s$1,G;A	212a,N;s	N,f;AA	G,f
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	220a,N;A	O,M
A	l2+16(FP),O
cx:I	X,$1;U	cy;A	316a,S;I	V,S;A	72a,M;Q	d1;cy:D(S)(M*4),S;A	316a,X;t	M,X;Q	d0;cz:T$-2,X;T$8,S
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	N,f;A	220a,N;d0:A	S,M;A(M)(F*1),M;D-4(d),H;D	4(S),J;A	J,J;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,208a;AU	M;A	M,(F)(H*1);A(J)(F*1),J;s$1,M;A	208a,N;s	f,N;AA	M,N;K	J,J;A$-1,M;l	G,M;A	M,f;AU	M;A	M,(F)(H*1);s$1,M;s	f,N;AA	M,N;I	X,$2;U	cz;A	316a,S;I	V,S
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	72a,M;A	N,f;A	220a,N;d1:AV	d3;A	V,S;t	M,V;AE$0,V;y	d2;D(N)(M*4),X;A	X,X;A(F)(X*1),X;D-4(d),H;u	M;K	X,X;A$-1,X;A$0,G;l	G,X;A	X,204a;AU	X;A	X,(F)(H*1);A	204a,G;s	G,f;AA	X,f
A	l1+12(FP),H
A	l3+20(FP),G
d2:I	V,$1;Z	d3;A	d,108a;D(N)(M*4),N;t	M,S;Q	d5;d3:A	f,N;Q	ct;d4:T$-2,S;T$8,N
A	l3+20(FP),G
A	d,f;A	108a,d;d5:A	N,M;A(M)(F*1),M;D-4(d),V;D	4(N),X;A	X,X;K	M,M;A$-1,M;A$0,G;l	G,M;A	M,200a;AU	M;A	M,(F)(V*1);A(X)(F*1),X;A	200a,d;s	f,d;AA	M,d;K	X,X;A$-1,M;l	G,M;A	M,X;AU	M;A	M,(F)(V*1);s	X,d;AA	M,d;I	S,$2;U	d4
A	l3+20(FP),G
A	d,f;Q	d3;d6:T$-4,N;T$-4,S;d7:A	S,V;A(V)(F*1),V;A	N,X;A(X)(F*1),X;I	X,V;U	d8;AM	M;I	M,$2;AK	d6;W	f,f;Q	d3;d8:A$-1,f;A$1,N;Aq	N,f;Q	d3;d9:T$-4,N;T$-4,S;da:A	S,V;A(V)(F*1),V;A	N,X;A(X)(F*1),X;I	X,V;U	db;AM	M;I	M,$2;AK	d9;W	M,M;Q	cj;db:A$-1,M;A$1,N;Aq	N,M;Q	cj;dc:T$-4,N;T$-4,S;dd:A	S,V;A(V)(F*1),V;A	N,X;A(X)(F*1),X;I	X,V;U	de;AM	M;I	M,$2;AK	dc;W	M,M;Q	bx;de:A$-1,M;A$1,N;Aq	N,M;Q	bx;df:T$-4,N;T$-4,S;dg:A	S,V;A(V)(F*1),V;A	N,X;A(X)(F*1),X;I	X,V;U	dh;AM	M;I	M,$2;AK	df;W	M,M;Q	bb;dh:A$-1,M;A$1,N;Aq	N,M;Q	bb;di:T$-4,N;T$-4,S;dj:A	S,V;A(V)(F*1),V;A	N,X;A(X)(F*1),X;I	X,V;U	dk;AM	M;I	M,$2;AK	di;W	M,M;Q	aj;dk:A$-1,M;A$1,N;Aq	N,M;Q	aj

TEXT ·Fn17734(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;B	32(E),O;I	G,$65536;AK	a0;P Hp4(SB);Q	a8;a0:
B	E,m+0(FP)
D-32(N),G;A	G,80(E);K	J,J;Z	a2;D	8(J),G;A(G)(O*1),G;K	G,G;Z	a2;D	12(J),N;A(O)(N*1),N;K	N,N;Z	a2;A	G,G;A(G)(O*1),G;T$172,G;A(G)(O*1),G;K	G,G;Z	a1;B	64(E),O;C	G,G;k	O,G;z	a7;B	56(E),O;v$4,G;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty6(SB),G;k	N,G;U	a6;B(F),H;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;Z	a5;Q	a3;a1:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$9118823,J;A$402,H;A$8413471,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$16,J;A$786689,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a3;B	F,H;W	E,E;Q	a5;a2:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$9118823,J;A$397,H;A$8413471,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$16,J;A$786690,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:B	F,H;W	E,E;a5:T$32,80(H)
A E,r0+16(FP)
c
a6:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:Q	a8

TEXT ·Fn18063(SB),$120-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
AH	AL,(E);K	G,G;U	a0;B	32(E),F;W	M,M;Q	a2;a0:A	G,J;A$58,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	E,O;R(G)(O*1),O;I	O,$58;A$0,O;AW	E,O;K	O,O;Z	a1
A	l3+20(FP),H
t	H,O;B	F,E
A	l5+28(FP),S
B	G,F;A	O,M;Q	a2;a1:B	F,E
A	l3+20(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),F
A	l5+28(FP),S
A	E,M;B	H,E;a2:A	M,100a;A	S,H;B	H,104a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn18764(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a9;K	E,E;U	a3;W	E,E;Q	aa;a3:A	E,J;A	100a,O;B	H,E
A	l3+20(FP),H
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18769(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a9;K	E,E;U	a4;W	E,E;Q	aa;a4:I	E,$8388607;z	a5;W	E,E;Q	aa;a5:B	32(F),V
A	l5+28(FP),X
D	4(X),d;A(d)(V*1),d;D-256(d),f;I	f,$-255;y	a6;W	E,E;Q	aa;a6:
A	l0+8(FP),f
K	f,f;U	a8;A	E,96a;A	d,92a;B	104a,G;A(G)(V*1),J;B	F,E;W	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18739(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a9;K	E,E;U	a7;W	E,E;Q	aa;a7:B	32(F),V
A	l5+28(FP),X
A	92a,d;A	E,f;A	96a,E;a8:D	32(X),H;A(H)(V*1),S;T$36,X;A(X)(V*1),M;AC$8,E;D(E)(d*1),O;B	F,E;A	f,J
A	l2+16(FP),H
A	l4+24(FP),G
A	l1+12(FP),N
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;P ·gcasmFwdFn19219(SB);C 40a,E
B	m+0(FP),F
I	40(F),$0;Z	aa;a9:W	E,E
A E,r0+32(FP)
c
aa:
A E,r0+32(FP)
c

TEXT ·Fn18078(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;A	80(E),O;D-64(O),G;A	G,80(E);A	J,G;A(G)(F*1),N;K	N,N;U	a0;W	S,S;Q	a5;a0:D	84(J),S;A(S)(F*1),S;K	S,S;AQ	a5;T$36,N;A(F)(N*1),N;K	N,N;Z	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	O,68a;D-48(O),N;A	N,64a;D-36(O),S;B$-4294967292,M;B	M,(F)(S*1);D-40(O),S;D-52(O),M;A	M,(F)(S*1);D-44(O),S;A$2,(F)(S*1);A	N,S;A$8762350,(F)(S*1);D-12(O),S;A$0,(F)(S*1);D-20(O),S;B$0,(F)(S*1);D-28(O),S;B$0,(F)(S*1);A(G)(F*1),G;D	144(J),S;A(S)(F*1),H;A	G,J;A	N,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18393(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;AQ	a1;B	F,E;A	68a,O;A$-1,S;Q	a5;a1:
A	l0+8(FP),H
T$84,H;A	H,60a;B	F,E;A	64a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18895(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:K	E,E;U	a4;B	F,E;A	68a,O;A$-1,S;Q	a5;a4:B	32(F),H;A	68a,J;D-52(J),G;A(G)(H*1),S;A	60a,G;A	G,G;A	S,(H)(G*1);B	F,E;A	J,O;a5:A	O,80(E);A	S,E
A E,r0+16(FP)
c

TEXT ·Fn18109(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	J,J;Z	a2;B	32(E),F;D	12(J),G;A(G)(F*1),J;K	J,J;Z	a1
A	H,l1+12(FP)
A	G,60a;B E,(g);A J,8a;P ·gcasmFwdFn19452(SB);C 16a,E;K	E,E;AV	a0;A	E,48a
B	m+0(FP),G
B	32(G),O;A	60a,N;W	H,H;A$1,F;Q	a6;a0:A$1,E;Q	a4;a1:A$1,E
A E,r0+16(FP)
c
a2:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$9128963,J;A$625,H;A$8569386,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A$59,J;A$786690,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a3;W	E,E
A E,r0+16(FP)
c
a3:W	E,E
A E,r0+16(FP)
c
a4:
A E,r0+16(FP)
c
a5:A	S,H;a6:A(O)(N*1),S;K	S,S;U	a7;W	S,S;Q	aa;a7:K	H,H;AK	a8;W	S,S;Q	aa;a8:A	S,M;A(O)(M*1),M;I	M,H;AQ	a9;W	S,S;Q	aa;a9:T$4,S;A(S)(O*1),S;D(S)(H*4),S;A	S,S;A(S)(O*1),S;aa:K	S,S;U	ab;A$0,M;Q	ac;ab:A	S,M;A(M)(O*1),M;ac:U	ad;W	S,S;Q	ae;ad:T$4,S;A(S)(O*1),S;ae:K	S,S;Z	af;T$40,M;A(M)(O*1),M;K	M,M;Z	af;B	64(G),O;C	M,M;k	O,M;z	ah;B	56(G),O;v$4,M;B(O)(M*1),V;B	8(O)(M*1),O;B	Ty10(SB),J;k	V,J;U	ag;A	F,52a;A	H,56a;B(O),N;B	G,E;A	S,J
A	l1+12(FP),H
B	O,F;r$-24;P	N;r$24
B	m+0(FP),G
I	40(G),$0;U	a3;B	32(G),O;K	E,E;A$0,F;A	52a,N;l	N,F;A	48a,E;A	56a,H;A	60a,N;af:D	1(H),S;I	E,S;U	a5;A	F,E;Q	a4;ag:B	V,E;B	Ty1(SB),H;P	Tsig(SB);ah:P	Tbnd(SB);AN	E,E

TEXT ·Fn18147(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),N;A	G,S;t	N,G;B	32(E),N;I	G,$65536;AK	a0;P Hp4(SB);Q	a7;a0:D-32(S),G;A	G,80(E);K	J,J;Z	a4;D	84(J),G;A(G)(N*1),S;D-1(S),M;A	M,(N)(G*1);I	S,$1;AQ	a4
B	E,m+0(FP)
A	J,l0+8(FP)
D	100(J),G;A(G)(N*1),G;K	G,G;Z	a1;T$20,G;A(G)(N*1),G;K	G,G;Z	a1;B	64(E),O;C	G,G;k	O,G;z	a6;B	56(E),O;v$4,G;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty6(SB),G;k	N,G;U	a5;B(F),H;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
a1:D	88(J),O;A	J,H;A$6,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18789(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),H
A	l0+8(FP),F
T$104,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
T$8,J;B E,(g);A J,8a;P ·gcasmFwdFn18668(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),H
A	l0+8(FP),F
T$68,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17305(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),H
A	l0+8(FP),F
T$72,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17305(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
A$9134025,H;A$138,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:
c
a3:B	F,E;a4:T$32,80(E)
c
a5:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:Q	a7

TEXT ·Fn18226(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),N;A	G,S;t	N,G;B	32(E),N;I	G,$65536;AK	a0;P Hp4(SB);Q	a7;a0:D-32(S),G;A	G,80(E);K	J,J;Z	a4;D	80(J),G;A(G)(N*1),S;D-1(S),M;A	M,(N)(G*1);I	S,$1;AQ	a4
B	E,m+0(FP)
A	J,l0+8(FP)
D	92(J),G;A(G)(N*1),G;K	G,G;Z	a1;T$28,G;A(G)(N*1),G;K	G,G;Z	a1;B	64(E),O;C	G,G;k	O,G;z	a6;B	56(E),O;v$4,G;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty6(SB),G;k	N,G;U	a5;B(F),H;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
a1:D	84(J),O;A	J,H;A$7,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18789(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),H
A	l0+8(FP),F
T$96,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
T$8,J;B E,(g);A J,8a;P ·gcasmFwdFn18668(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),H
A	l0+8(FP),F
T$64,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17305(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),H
A	l0+8(FP),F
T$68,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17305(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
A$9134197,H;A$211,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:
c
a3:B	F,E;a4:T$32,80(E)
c
a5:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:Q	a7

TEXT ·Fn1832(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,44a;T$-16,H;D	48(J),F;n	32(E),F;A	H,80(E);A(F),J;A	J,36a;T$-80,J;B E,(g);A J,8a;P ·gcasmFwdFn1813(SB)
B	m+0(FP),H
I	40(H),$0;U	a3;B	32(H),E;A	36a,F;D-20(F),J;A	J,J;A(E)(J*1),J
A	l0+8(FP),G
D	84(G),O;A(O)(E*1),O;I	O,J;AR	DIB;R	DIB,O;I	J,$-1;AP	BL;R	BL,J;K	O,J;U	a4;D	72(G),J;B$0,(E)(J*1);D-60(F),O;D-72(F),N;R(N)(E*1),S;A	44a,M;D-4(M),V;A(O)(E*1),X;AE$2,S;y	a1;K	X,X;Z	a0;D-64(F),S;A(E)(S*1),S;T$8,S;W	d,d;Q	at;a0:A	V,S;A$0,(E)(S*1);Q	a5;a1:K	X,X;Z	a2;D-64(F),S;A(E)(S*1),S;T$8,S;W	d,d;Q	ap;a2:A	V,S;A$0,(E)(S*1);Q	a5;a3:
c
a4:D	72(G),F;B(E)(F*1),F
A	l1+12(FP),J
D	8(J),G;A$4,(E)(G*1);A	J,J;B	F,(E)(J*1);A	44a,E;A	E,80(H)
c
a5:D-4(M),S;A(S)(E*1),X;D	80(G),d;A(d)(E*1),f;I	f,X;U	a7;Q	a4;a6:
B	m+0(FP),H
a7:INCQ(E)(J*1);A	V,X;B	X,48a;A(N)(E*1),f;A(O)(E*1),H;A(E)(X*1),X;A	X,40a;AE$2,f;y	a8;I	X,H;y	ai;D-64(F),M;AC$4,X;T(E)(M*1),X;D	8(X),M;A	40a,X;Q	an;a8:I	X,H;y	ai;D-64(F),M;AC$5,X;T(E)(M*1),X;D	8(X),M;A	40a,X;Q	aa;a9:T$32,M;A	G,X
A	l0+8(FP),G
aa:A	M,G;R(G)(E*1),G;K	G,G;U	ab;D	1(X),G;I	H,G;U	a9
A	l0+8(FP),G
A	44a,M;Q	ai;ab:I	X,H;AI	ac
A	l0+8(FP),G
A	44a,M;Q	ai;ac:D-1(H),G;AE$2,f;y	ad;I	X,G;Z	ah;A	X,G;AC$4,X;D-64(F),M;T(E)(M*1),X;D	24(X),M;u	G;Q	ak;ad:I	X,G;Z	ah;D-64(F),G;A	X,M;AC$5,X;T(E)(G*1),X;D	40(X),G;u	M;Q	af;ae:T$32,G;af:A	G,X;R(X)(E*1),X;K	X,X;U	ag;u	M;I	H,M;U	ae;Q	ah;ag:A	M,H;ah:B	48a,G;A	H,(E)(G*1)
A	l0+8(FP),G
A	44a,M;ai:A(S)(E*1),H;A(d)(E*1),X;I	X,H;U	a6
B	m+0(FP),H
Q	a4;aj:T$16,M;ak:A	M,X;R(X)(E*1),X;K	X,X;U	al;u	G;I	H,G;U	aj;Q	ah;al:A	G,H;Q	ah;am:T$16,M;A	G,X
A	l0+8(FP),G
an:A	M,G;R(G)(E*1),G;K	G,G;U	ab;D	1(X),G;I	H,G;U	am
A	l0+8(FP),G
A	44a,M;Q	ai;ao:T$32,S;ap:A	S,f;R(f)(E*1),f;K	f,f;U	aq;u	d;I	X,d;U	ao;Q	ar;aq:A	V,S;A	d,(E)(S*1);Q	a5;ar:A	X,d;Q	aq;as:T$16,S;at:A	S,f;R(f)(E*1),f;K	f,f;U	aq;u	d;I	X,d;U	as;Q	ar

TEXT ·Fn1845(SB),$112-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
A	80(E),H;A	H,92a;T$-32,H;A	H,80(E);B E,(g);P ·gcasmFwdFn11440(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a0;B	32(H),F;A	92a,N;T$-4,N;A	N,100a;A	E,(F)(N*1);A	E,J;W	O,O;A	O,G;B	H,E;A$8,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13253(SB)
B	m+0(FP),E
I	40(E),$0;U	a0;A	92a,J;T$-4,J;A	J,96a;A$8792038,H;W	O,O;A$8994066,G;A$36,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn1846(SB)
B	m+0(FP),E
I	40(E),$0;U	a0;B	32(E),F;A	92a,J;D-8(J),V;A$1,(F)(V*1);D-12(J),V
A	l5+28(FP),X
A	X,(F)(V*1);D-20(J),V
A	l0+8(FP),X
A	X,(F)(V*1);D-16(J),V
A	l1+12(FP),X
A	X,(F)(V*1);D-20(J),F;D-8(J),N
A	l3+20(FP),S
AM	S;A	F,J;A	96a,H
A	l2+16(FP),O
W	G,G
A	l4+24(FP),M
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;P ·gcasmFwdFn1847(SB);C 40a,E
B	m+0(FP),F
I	40(F),$0;U	a0;B	32(F),H;A	100a,G;A(H)(G*1),G;A(H)(G*1),O;D-1(O),N;A	N,(H)(G*1);I	O,$1;U	a2;A	E,88a;B	F,E;A	96a,J;B E,(g);A J,8a;P ·gcasmFwdFn1848(SB)
B	m+0(FP),H
I	40(H),$0;Z	a1;a0:W	E,E
A E,r0+32(FP)
c
a1:A	88a,E;B	H,F;a2:A	92a,H;A	H,80(F)
A E,r0+32(FP)
c

TEXT ·Fn18461(SB),$40-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),G;A	H,O;t	G,O;I	O,$65536;AK	a0;P Hp4(SB);Q	ae;a0:B	32(E),G;D-48(H),O;A	O,80(E);D-4(H),N;A$0,(G)(N*1);D	4(J),S;A(G)(S*1),M;K	M,M;U	a1;W	F,F;Q	a9;a1:
B	E,m+0(FP)
A	H,24a;A	N,28a;D-36(H),M;B$-4294967292,V;B	V,(G)(M*1);D-40(H),M;D-4(H),V;A	V,(G)(M*1);D-44(H),M;A$2,(G)(M*1);A	O,M;A$8872313,(G)(M*1);D-12(H),M;A$0,(G)(M*1);D-20(H),M;B$0,(G)(M*1);D-28(H),M;B$0,(G)(M*1);A	J,M;A(M)(G*1),M;D	60(M),V;A(V)(G*1),V;K	V,V;U	a4;D	56(M),S;A(S)(G*1),G;K	G,G;U	a2;W	F,F;Q	a9;a2:B	64(E),S;C	G,G;k	S,G;z	ad;B	56(E),S;v$4,G;B(G)(S*1),M;B	8(G)(S*1),F;B	Ty6(SB),J;k	M,J;U	ac;B(F),H;A	O,J;P	H
B	m+0(FP),H
I	40(H),$0;U	a5;K	E,E;Z	a3;B	32(H),F;Q	a8;a3:B	H,E;A	24a,H;W	F,F;Q	a9;a4:B	64(E),M;C	V,V;A(S)(G*1),J;k	M,V;z	ab;B	56(E),G;v$4,V;B(V)(G*1),S;B	8(V)(G*1),F;B	Ty10(SB),G;k	S,G;U	aa;B(F),G;A	O,H;P	G
B	m+0(FP),G
I	40(G),$0;Z	a6;a5:W	E,E
A E,r0+16(FP)
c
a6:K	E,E;U	a7;B	G,E;A	24a,H;W	F,F;Q	a9;a7:B	32(G),F;B	G,H;a8:A	28a,J;A(F)(J*1),F;B	H,E;A	24a,H;a9:A	H,80(E);A	F,E
A E,r0+16(FP)
c
aa:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	M,E;B	Ty1(SB),H;P	Tsig(SB);ad:P	Tbnd(SB);ae:Q	ae

TEXT ·Fn18555(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),H;D	24(O),F;A	F,60a;A(F)(H*1),J;A	J,56a;B E,(g);A J,8a;P ·gcasmFwdFn18585(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a7;I	E,$408;U	a6;B	H,E;A	56a,J;B E,(g);A J,8a;P ·gcasmFwdFn18493(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a7;B	32(H),F;K	E,E;U	a0;A$-1,G;Q	a2;a0:D	8(E),G;A(G)(F*1),G;K	G,G;U	a1;A$-1,G;Q	a2;a1:T$24,G;A(G)(F*1),G;a2:K	G,G;Aa	a5
A	l2+16(FP),O
D	32(O),N;A(N)(F*1),N;T$4,N;A(F)(N*1),N;I	N,$1;Z	a3;W	E,E;Q	a4;a3:A	60a,N;A$0,(F)(N*1);D	20(O),N;A	G,(F)(N*1);B	H,E
A	l0+8(FP),J
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18495(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a7;a4:
A E,r0+24(FP)
c
a5:B	H,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;A$9131175,J;A$1823,H;A$8569091,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;A$6,J;A$163,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a7;W	E,E
A E,r0+24(FP)
c
a6:B	H,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;A$9131175,J;A$1829,H;A$8569091,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;A$6,J;A$224,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:W	E,E
A E,r0+24(FP)
c
a8:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn1857(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,F;A(F)(H*1),G;K	G,G;Z	a0;A	G,44a;A$0,(H)(F*1);A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A	44a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H
A	l0+8(FP),J
a0:D	4(J),F;A(F)(H*1),G;K	G,G;Z	a2;A	G,52a;A$0,(H)(F*1);D	20(G),F;A(F)(H*1),F;K	F,F;Z	a4;D	16(G),O;A(O)(H*1),O;AC$5,F;Q	a6;a1:
c
a2:D	8(J),F;A(F)(H*1),J;K	J,J;Z	a3;A	J,40a;A$0,(H)(F*1);B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A	40a,J;B E,(g);A J,8a;P ·gcasmFwdFn11459(SB)
B	m+0(FP),H
I	40(H),$0;U	a1;a3:
c
a4:A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A	52a,J;B E,(g);A J,8a;P ·gcasmFwdFn11459(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H
A	l0+8(FP),J
Q	a2;a5:T$-32,F;T$32,O;a6:D	8(O),N;A	N,N;R(H)(N*1),N;K	N,N;Z	a7;A	O,48a;A	F,36a;A	O,F;A(H)(F*1),J;A	J,32a;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A	32a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;A	36a,F
A	l0+8(FP),J
A	52a,G;A	48a,O;a7:I	F,$32;U	a5;Q	a4

TEXT ·Fn18597(SB),$56-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
A	80(E),F;D-80(F),S;B	32(E),M;A	S,80(E);K	H,H;U	a0;W	N,N;Q	a5;a0:
B	E,m+0(FP)
A	N,l4+24(FP)
A	F,40a;D-48(F),N;D-32(F),S;A	S,44a;A$-1,(M)(S*1);D-36(F),S;A	G,(M)(S*1);D-40(F),G;A	O,(M)(G*1);D-44(F),G;A$5,(M)(G*1);A	N,G;A	H,(M)(G*1);D-68(F),G;D-52(F),O;A$0,(M)(O*1);D-60(F),S;B$0,(M)(S*1);A	G,G;B$0,(M)(G*1);A(O)(M*1),G;D-12(F),O;A	G,(M)(O*1);B(S)(M*1),G;D-20(F),O;B	G,(M)(O*1);D-68(F),G;B(G)(M*1),G;T$-28,F;B	G,(M)(F*1);A	N,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18593(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;U	a1;A	40a,J;W	N,N;Q	a4;a1:B	32(F),H;A	40a,J;I	J,$48;U	a2;A	44a,G;W	O,O;Q	a3;a2:A	44a,G;A(H)(G*1),O;I	O,$-1;AP	DIB;R	DIB,O;a3:K	O,O;AP	R8B;R	R8B,N
A	l4+24(FP),S
K	S,S;Z	a4;K	O,O;Z	a4;A(G)(H*1),G;A	S,O;A	G,(H)(O*1);A$1,N;a4:s	E,N;B	F,E;A	J,F;a5:A	F,80(E);A	N,E
A E,r0+32(FP)
c
a6:W	E,E
A E,r0+32(FP)
c

TEXT ·Fn18712(SB),$80-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),F;A	J,G;D	28(J),N;A(N)(F*1),S;A(G)(F*1),M;K	S,S;Z	a1;B	G,64a;A	N,60a;W	H,H;Q	a4;a0:
c
a1:D	52(J),G;A$0,(F)(G*1);A	M,J;A$9129249,H;A$92,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l0+8(FP),J
A$9129249,H;A$93,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a0;a2:
c
a3:A	V,H;a4:D(M)(H*4),V;A	V,V;A(V)(F*1),V;K	V,V;Z	a7;A	H,56a;Q	a6;a5:A	G,V;a6:D	4(V),G;A(G)(F*1),F;A	F,52a;A	V,J;A$9129249,H;A$108,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;A	52a,G;K	G,G;U	a5;A	60a,G;A(G)(F*1),S;B	64a,N;A(N)(F*1),M;A	56a,H
A	l0+8(FP),J
B	N,G;A	60a,N;a7:D(M)(H*4),V;A	V,V;A$0,(F)(V*1);D	1(H),V;I	S,V;AJ	a3;Q	a1

TEXT ·Fn18880(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
AH	AL,(E);A$40,J;A$9132556,H;A$55,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;K	E,E;Z	a0;A	E,60a;B	32(F),G;D	12(E),O;A$4,(G)(O*1);D	4(E),O
A	l3+20(FP),N
A	N,(G)(O*1);A	E,O
A	l1+12(FP),N
A	N,(G)(O*1);D	8(E),O;A$0,(G)(O*1);D	16(E),O;A$1,(G)(O*1)
A	l0+8(FP),O
A	O,N;u(G)(N*1);T$8,O;A(O)(G*1),J;A	E,H;B	F,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn19448(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;K	E,E;AQ	a3;B	F,E;A	60a,J;A$9132556,H;A$68,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	E,F;a0:B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A$9132556,J;A$80,H;A$8769491,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A$15,J;A$786690,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:W	E,E
A E,r0+24(FP)
c
a3:
A	l2+16(FP),H
A	H,H;A	60a,J;T$32,J;A	J,J;B	32(F),F;A(H)(F*1),H;A	H,(F)(J*1);A$1,E
A E,r0+24(FP)
c

TEXT ·Fn19040(SB),$48-8
L
B m+0(FP),E
B	32(E),H;n	·_consts+1272(SB),H;A$0,(H);B E,(g);P ·gcasmFwdFn19029(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a4;B	32(H),F;B	·_consts+1280(SB),G;A	E,(F)(G*1);K	E,E;U	a0;B	·_consts+1272(SB),G;A(F)(G*1),G;W	O,O;Q	a2;a0:B	H,E;A$11722,J;A$11723,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18710(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a4;B	32(F),H;K	E,E;Z	a1;D	24(E),G;A$11727,(H)(G*1);D	20(E),G;A$11726,(H)(G*1);D	12(E),G;A$11724,(H)(G*1);D	16(E),G;A$11725,(H)(G*1);a1:B	·_consts+1272(SB),O;A	E,(H)(O*1);B	·_consts+1280(SB),O;A(H)(O*1),O;A	E,G;B	H,F
B	m+0(FP),H
a2:K	G,G;Z	a3;A$1,E;Q	a6;a3:B	H,E;A	O,J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:
c
a5:B	32(H),F;B	·_consts+1280(SB),E;A$0,(F)(E*1);B	·_consts+1272(SB),E;A(F)(E*1),E;K	E,E;AP	AL;R	AL,E;W	O,O;a6:n	·_consts+1288(SB),F;K	O,O;AP	CL;R	CL,H;s	E,H;A	H,(F)
c

TEXT ·Fn19048(SB),$48-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;B	·_consts+1272(SB),G;A(F)(G*1),G;K	G,G;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	·_consts+1296(SB),O;A	J,(F)(O*1);T$48,G;B	·_consts+1272(SB),O;A(F)(O*1),O;T$48,O;A(G)(F*1),G;A	G,36a;A$0,(F)(O*1);B	·_consts+1272(SB),G;A(F)(G*1),J;A$11733,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18717(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),H;B	·_consts+1272(SB),F;A(H)(F*1),J
A	l0+8(FP),F
K	F,F;Aa	a1;D	48(J),E;A	36a,F;A	F,(H)(E*1);a0:
c
a1:B E,(g);A J,8a;P ·Fn18712(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),F;B	·_consts+1304(SB),G;A(F)(G*1),J;K	J,J;Z	a2;D	24(J),G;A$11734,(F)(G*1);a2:A$11735,H;B E,(g);A J,8a;A H,12a;P ·Fn19451(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),H;n	·_consts+1280(SB),H;A(H),J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),H
I	40(H),$0;Z	a4;a3:
c
a4:B	32(H),E;B	·_consts+1304(SB),H;A$0,(E)(H*1);B	·_consts+1272(SB),H;A$0,(E)(H*1);B	·_consts+1280(SB),H;A$0,(E)(H*1)
c

TEXT ·Fn19215(SB),$72-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),F;A	J,G;B	G,56a;A(G)(F*1),F;A$11822,H;A	J,O;A	F,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn19016(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;B	56a,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19014(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H
A	l0+8(FP),F
T$4,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F
A	l0+8(FP),O
D	16(O),G;A	G,52a;A(G)(F*1),J;T$16,O;A$11822,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn19016(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;A	52a,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19014(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H
A	l0+8(FP),F
T$20,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F
A	l0+8(FP),O
D	32(O),G;A	G,52a;A(G)(F*1),J;T$32,O;A$11822,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn19016(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;A	52a,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19014(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H
A	l0+8(FP),F
T$36,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F
A	l0+8(FP),O
D	48(O),G;A	G,52a;A(G)(F*1),J;T$48,O;A$11822,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn19016(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;A	52a,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19014(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H
A	l0+8(FP),F
T$52,F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
A$9118368,H;A$267,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a1;a0:
c
a1:
c

TEXT ·Fn19305(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);B E,(g);P ·gcasmFwdFn37763(SB)
B	m+0(FP),E
A$9303019,J;A$61,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;I	E,$9303019;Z	a3;B	·_consts+1312(SB),G;D(E)(G*1),G;D-9303019(G),G;A	G,G;R(G)(F*1),G;K	G,G;U	a2;B	·_consts+472(SB),G;A(F)(G*1),G;K	G,G;Z	a1;A	G,N;A(N)(F*1),N;K	N,N;Z	a0;A	E,60a;D-9303019(E),O;A	O,84a;D	4(G),F;Q	an;a0:W	E,E;Q	a4;a1:W	E,E;Q	a4;a2:W	E,E;Q	a4;a3:W	E,E;a4:K	E,E;Z	a6;A	E,G;R(F)(G*1),F;K	F,F;Z	a6;A	E,92a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;D	1(E),H;I	H,$4096;AI	a5;W	E,E;Q	ae;a5:
B	m+0(FP),E
A	l0+8(FP),J
A	92a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37985(SB);C 16a,E
A	l0+8(FP),E
Q	ae;a6:B	H,E;B E,(g);P ·gcasmFwdFn37763(SB)
B	m+0(FP),E
A$9298737,J;A$61,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;I	E,$9298737;Z	aa;B	·_consts+1320(SB),G;D(E)(G*1),G;D-9298737(G),G;A	G,G;R(G)(F*1),G;K	G,G;U	a9;B	·_consts+472(SB),G;A(F)(G*1),G;K	G,G;Z	a8;A	G,N;A(N)(F*1),N;K	N,N;Z	a7;A	E,56a;D-9298737(E),O;A	O,72a;D	4(G),F;Q	ah;a7:W	E,E;Q	ab;a8:W	E,E;Q	ab;a9:W	E,E;Q	ab;aa:W	E,E;ab:K	E,E;U	ac;W	E,E;Q	ae;ac:A	E,G;R(F)(G*1),F;K	F,F;U	ad;W	E,E;Q	ae;ad:A	E,88a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;D	6(E),H;I	H,$4096;AI	af;W	E,E;ae:
A E,r0+16(FP)
c
af:
B	m+0(FP),E
A	l0+8(FP),J
A	88a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37985(SB);C 16a,E
B	m+0(FP),E
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
A	l0+8(FP),J
D(E)(J*1),F;A	F,F
B	m+0(FP),E
n	32(E),F;AG$47,(F);B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
D(E)(G*1),O;B	·_consts+1328(SB),N;R(F)(N*1),N;D(E)(G*1),S;D	4(S),S;A	S,S;AB	R8B,(F)(S*1);B	·_consts+1336(SB),N;A(N)(F*1),N;A	O,O;A	N,(F)(O*1);A	G,E
A E,r0+16(FP)
c
ag:D	4(S),G;B	F,H;A	72a,O;A	M,N;A	G,F;ah:A	N,68a;A	F,64a;B	H,E;A$9298737,J;A	N,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn38000(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	ai;A	56a,N;A	68a,S;D(S)(N*1),M;D-9298737(M),M;A	M,M;R(M)(G*1),M;I	M,$61;U	aj;Q	ak;ai:A	56a,N;aj:A	64a,S;A	S,M;A(M)(G*1),M;K	M,M;U	ag;Q	al;ak:D(S)(N*1),E;D-9298736(E),E;B	F,H;B	G,F;Q	ab;al:B	F,H;B	G,F;W	E,E;Q	ab;am:D	4(S),G;B	F,H;A	84a,O;A	M,N;A	G,F;an:A	N,80a;A	F,76a;B	H,E;A$9303019,J;A	N,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn38000(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	ao;A	60a,N;A	80a,S;D(S)(N*1),M;D-9303019(M),M;A	M,M;R(M)(G*1),M;I	M,$61;U	ap;Q	aq;ao:A	60a,N;ap:A	76a,S;A	S,M;A(M)(G*1),M;K	M,M;U	am;Q	ar;aq:D(S)(N*1),E;D-9303018(E),E;B	F,H;B	G,F;Q	a4;ar:B	F,H;B	G,F;W	E,E;Q	a4

TEXT ·Fn19353(SB),$56-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
A	80(E),F;D-32(F),S;B	32(E),M;A	S,80(E);I	F,$20;Z	a0;D-20(F),S;B	·_consts+1344(SB),V;A(V)(M*1),V;D-4(F),X;A	V,(M)(X*1);B	·_consts+1352(SB),V;B(V)(M*1),V;D-12(F),X;B	V,(M)(X*1);B	·_consts+1360(SB),V;B(V)(M*1),V;A	S,S;B	V,(M)(S*1);a0:K	J,J;U	a1;W	H,H;Q	ac;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
A	F,44a;A	J,H;A(H)(M*1),J;B E,(g);A J,8a;P ·gcasmFwdFn17148(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a9;B	32(H),F
A	l1+12(FP),G
A	G,G;A	E,(F)(G*1);K	E,E;U	a2;B	H,E;A	44a,F;W	H,H;Q	ac;a2:
A	l0+8(FP),G
T$16,G;A(G)(F*1),J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn17148(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a9;B	32(H),F
A	l2+16(FP),G
A	G,G;A	E,(F)(G*1);K	E,E;U	a3;B	H,E;A	44a,F;W	H,H;Q	ac;a3:
A	l0+8(FP),G
D	8(G),O;A(O)(F*1),J;K	J,J;U	a5;A	44a,O;I	O,$20;U	a4;A$20,N;Q	a6;a4:D-8(O),N;A(N)(F*1),N;Q	a6;a5:B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn17001(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a9;B	32(H),F
A	l0+8(FP),G
A	44a,O;A	E,N;a6:
A	l3+20(FP),S
A	S,S;A	N,(F)(S*1);T$12,G;A(G)(F*1),J;K	J,J;U	a8;I	O,$20;U	a7;A$1,J;Q	ab;a7:D-4(O),J;A(F)(J*1),J;Q	ab;a8:B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn17001(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	aa;a9:W	E,E
A E,r0+32(FP)
c
aa:B	32(H),F;A	44a,O;A	E,J;ab:
A	l4+24(FP),G
A	G,G;A	J,(F)(G*1);B	H,E;A	O,F;A$1,H;ac:A	F,80(E);A	H,E
A E,r0+32(FP)
c

TEXT ·Fn19451(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),N;A	G,S;t	N,G;B	32(E),N;I	G,$65536;Aa	a0;D-32(S),G;A	G,80(E);K	J,J;Z	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	J,G;A(G)(N*1),S;K	S,S;AV	a3
A	H,l1+12(FP)
B	G,56a;W	F,F;W	O,O;Q	a6;a0:P Hp4(SB);a1:AN	E,E;Q	a1;a2:T$32,80(E)
c
a3:D	4(J),F;A(N)(F*1),J;A$9128290,H;A$478,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
A$9128290,H;A$479,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;B	F,E;Q	a2;a4:
c
a5:T$4,F;A	S,O;a6:D	4(J),S;A(N)(S*1),S;T	F,S;A	S,S;A(S)(N*1),S;K	S,S;Z	a8;A	F,52a;A	O,48a;D	24(J),M;A(M)(N*1),N;K	N,N;Z	a7;B	64(E),M;C	N,N;k	M,N;z	ac;B	56(E),M;v$4,N;B(N)(M*1),V;B	8(N)(M*1),N;B	Ty9(SB),M;k	V,M;U	ab;B(N),G;A	H,J;A	S,H;B	N,F;r$-24;P	G;r$24
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),N
A	l1+12(FP),H
A	52a,F
A	l0+8(FP),J
B	56a,G;A	48a,O;Q	a8;a7:B	64(E),N;C	H,M;k	N,M;z	aa;B	56(E),N;v$4,M;B(M)(N*1),V;B	8(M)(N*1),N;B	Ty7(SB),M;k	V,M;U	a9;B(N),H;A	S,J;B	N,F;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),N
A	l1+12(FP),H
A	52a,F
A	l0+8(FP),J
B	56a,G;A	48a,O;a8:D	1(O),S;A(N)(G*1),M;I	M,S;AQ	a5;Q	a3;a9:B	V,E;B	M,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	V,E;B	M,J;B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);AN	E,E

TEXT ·Fn19490(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
AH	AL,(E);K	J,J;Z	a3
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,l3+20(FP)
I	H,$3;AJ	a0;K	G,G;Z	a2;a0:A$36,J;A$9133983,H;A$108,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;Z	a1;B	32(F),H;D	32(E),F;A$0,(H)(F*1);D	4(E),F
A	l0+8(FP),J
A	J,(H)(F*1);D	8(E),F
A	l2+16(FP),J
A	J,(H)(F*1);D	12(E),F
A	l3+20(FP),J
A	J,(H)(F*1);A	E,F
A	l1+12(FP),J
A	J,(H)(F*1)
A E,r0+24(FP)
c
a1:W	E,E
A E,r0+24(FP)
c
a2:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$9133983,J;A$107,H;A$8474582,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$40,J;A$105,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;W	E,E
A E,r0+24(FP)
c
a3:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$9133983,J;A$103,H;A$8474582,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$40,J;A$786690,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn19500(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);A$12,J;A$9124096,H;A$110,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;Z	a5;A	E,68a;B	F,E;B E,(g);P ·gcasmFwdFn17400(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),F;A	68a,J;A	J,G;A	E,(F)(G*1);K	E,E;U	a0;A$524291,E;A$116,F;Q	a1;a0:B	G,72a;T$4,J;A$0,(F)(J*1);B	H,E;B E,(g);P ·gcasmFwdFn19029(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),F;A	68a,G;D	8(G),O;A	E,(F)(O*1);K	E,E;U	a4;B	72a,G;A(F)(G*1),J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn17401(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	E,H;A$524303,E;A$123,F;a1:A	E,64a;A	F,60a;B	H,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$9124096,J;A	60a,H;A$8651630,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$11,J;A	64a,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A	68a,J;A$9124096,H;A$130,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:W	E,E
A E,r0+16(FP)
c
a4:
A	l0+8(FP),H
T$12,H;A	G,(F)(H*1);A$1,E
A E,r0+16(FP)
c
a5:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn19621(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	H,G;A	J,O;A(O)(F*1),O;A	O,N;A(F)(N*1),N;A(G)(F*1),G;K	N,N;U	a5;D	4(G),N;T$4,O;A	G,G;A(F)(G*1),G;A(F)(N*1),H;A(F)(O*1),J;K	G,G;Z	a2;A	H,G;A(G)(F*1),H;D	4(J),G;A(F)(G*1),G;s$256,G;D	4(H),O;A(O)(F*1),F;s$256,F;I	F,G;Z	a0;K	G,G;A$1,H;A$-1,F;l	F,H;Q	a1;a0:A	G,48a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17056(SB);C 16a,E;A	E,H;Ag	E;A	48a,F;K	F,F;l	E,H;a1:A	H,E
A E,r0+16(FP)
c
a2:D	4(J),G;A(F)(G*1),G;s$256,G;D	4(H),O;A(F)(O*1),F;s$256,F;I	F,G;Z	a3;K	G,G;A$1,H;A$-1,F;l	F,H;Q	a4;a3:A	G,60a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17056(SB);C 16a,E;A	E,H;Ag	E;A	60a,F;K	F,F;l	E,H;a4:A	H,E
A E,r0+16(FP)
c
a5:I	N,$1;U	aa;A	G,N;A(F)(N*1),N;I	N,$1;U	aa;T$4,O;A(F)(O*1),N;A(F)(N*1),J;T$4,G;A(F)(G*1),N;A(N)(F*1),H;D	4(J),N;A(F)(N*1),N;s$256,N;D	4(H),S;A(S)(F*1),S;s$256,S;I	S,N;Z	a6;K	N,N;A$1,N;A$-1,S;l	S,N;Q	a7;a6:
B	E,m+0(FP)
A	O,68a;A	G,64a;A	N,56a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17056(SB);C 16a,E;A	E,N;Ag	E
B	m+0(FP),F
B	32(F),G;A	56a,O;K	O,O;l	E,N;B	F,E;A	68a,O;A$-1,S;B	G,F;A	64a,G;a7:K	N,N;U	ad;A(F)(O*1),O;T$4,O;A(F)(O*1),J;A(F)(G*1),G;T$4,G;A(F)(G*1),H;D	4(J),G;A(F)(G*1),G;s$256,G;D	4(H),O;A(F)(O*1),F;s$256,F;I	F,G;Z	a8;K	G,G;A$1,H;l	S,H;Q	a9;a8:A	G,52a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17056(SB);C 16a,E;A	E,H;Ag	E;A	52a,F;K	F,F;l	E,H;a9:A	H,E
A E,r0+16(FP)
c
aa:T$4,O;A(F)(O*1),O;A(F)(O*1),J;T$4,G;A(F)(G*1),H;D	4(J),G;A(F)(G*1),G;s$256,G;D	4(H),O;A(F)(O*1),F;s$256,F;I	F,G;Z	ab;K	G,G;A$1,H;A$-1,F;l	F,H;Q	ac;ab:A	G,44a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17056(SB);C 16a,E;A	E,H;Ag	E;A	44a,F;K	F,F;l	E,H;ac:A	H,N;ad:A	N,E
A E,r0+16(FP)
c

TEXT ·Fn19680(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	H,72a;D-64(H),F;B	32(E),G;A	F,80(E);K	J,J;U	a0;W	F,F;Q	a1;a0:A	J,F;A(F)(G*1),F;a1:
B	E,m+0(FP)
A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn19065(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a6;K	E,E;U	a2;A	72a,J;W	E,E;Q	ac;a2:B	32(H),F;A	72a,J;D-60(J),S;D-56(J),M;A	M,(F)(S*1);K	E,E;AK	a3;W	E,E;Q	ac;a3:A	M,76a;D-56(J),S;A	E,(F)(S*1);T$-60,J;B	H,E;A$24356064,H;A$73,O;A$4,G;A$12124,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn19067(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a6;B	32(F),H;K	E,E;Z	a4;A	E,J;A(J)(H*1),H;A	72a,J;A	H,E;B	F,H;Q	ac;a4:B	·_consts+1368(SB),G;A(H)(G*1),J;K	J,J;U	a5;B	F,H;A	72a,J;W	E,E;Q	ac;a5:B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn19455(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),F;n	·_consts+1368(SB),F;A(F),J;A	76a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn19446(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:W	E,E
A E,r0+16(FP)
c
a7:B	32(F),H;B	·_consts+1368(SB),J;A(H)(J*1),J;K	J,J;U	a8;W	H,H;Q	ab;a8:K	E,E;AK	a9;W	H,H;Q	ab;a9:A	J,G;A(H)(G*1),G;I	G,E;AQ	aa;W	H,H;Q	ab;aa:T$4,J;A(J)(H*1),J;D(J)(E*4),J;A	J,J;A(J)(H*1),H;ab:A	72a,J;A	H,E;B	F,H;ac:A	J,80(H)
A E,r0+16(FP)
c

TEXT ·Fn19774(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	80(E),G;D-16(G),N;A	N,80(E);D-4(G),N;A	O,(F)(N*1);K	H,H;U	a0;A$-1,S;Q	a1;a0:A	H,S;A(S)(F*1),S;a1:K	S,S;AV	a2
B	E,m+0(FP)
A	H,l1+12(FP)
A	G,56a;A	N,68a;K	H,H;A$0,J;Q	a4;a2:A	G,80(E);A	O,E
A E,r0+24(FP)
c
a3:K	F,F;A	56a,G;A	68a,N;A	O,J;B	H,F
A	l1+12(FP),H
a4:A	J,64a;U	a5;W	F,F;Q	a8;a5:K	J,J;AK	a6;W	F,F;Q	a8;a6:A	H,O;A(F)(O*1),O;I	O,J;AQ	a7;W	F,F;Q	a8;a7:D	4(H),O;A(F)(O*1),O;D(O)(J*4),O;A	O,O;A(F)(O*1),F;a8:A	F,60a;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn17001(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	af;I	E,$5;U	a9;A$24359824,E;Q	aa;a9:I	E,$17;U	ab;A$24359832,E;aa:B	32(H),F;D	4(E),G;A(G)(F*1),F;A	56a,O;T$-4,O;B	H,E;W	J,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn19780(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	af;B	32(E),H
A	l1+12(FP),F
K	F,F;Q	ac;ab:A	56a,O;T$-4,O;B	H,E;W	J,J;A	60a,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn19787(SB)
B	m+0(FP),E
I	40(E),$0;U	af;B	32(E),H
A	l1+12(FP),F
K	F,F;ac:U	ad;A$-1,G;Q	ae;ad:A	F,G;A(H)(G*1),G;ae:A	64a,O;u	O;I	G,O;AQ	a3;A	68a,F;A(H)(F*1),O;A	56a,G;Q	a2;af:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn19784(SB),$112-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;D	4(J),F;A(F)(H*1),F;D	16(J),G;R(G)(H*1),G;D-1(F),O;AE$2,G;y	a1;D	8(J),G;A(G)(H*1),G;K	G,G;AV	a0;B	H,96a;A	F,76a;A	J,N;A(H)(N*1),N;W	S,S;W	M,M;Q	az;a0:W	H,H;Q	ax;a1:K	F,F;U	a2;W	H,H;Q	a3;a2:A	J,G;A(H)(G*1),G;D(G)(F*4),F;D-4(F),F;A	F,F;A(F)(H*1),H;A	H,F;AD$16,H;AC$5,O;K	H,H;A$0,G;A$16,N;l	N,G;A	F,N;l	H,F;A	F,H;AD$8,F;K	F,F;A$0,S;A$8,M;l	M,S;l	F,H;A	H,F;AD$4,H;K	H,H;A$0,M;A$4,V;l	V,M;l	H,F;A	F,H;AD$2,F;K	F,F;A$0,V;A$2,X;l	X,V;l	F,H;K	N,N;AP	DL;R	DL,F;AA	F,O;AA	G,O;AA	S,O;AA	M,O;AA	O,V;I	H,$1;BD	CL;R	CL,H;T	V,H;a3:
B	E,m+0(FP)
I	H,$127;AQ	a4;B E,(g);A J,8a;P ·gcasmFwdFn17278(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	ac
A E,r0+16(FP)
c
a4:B E,(g);A J,8a;P ·gcasmFwdFn17277(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	ac;K	E,E;U	a5;W	E,E;Q	ah;a5:A	E,80a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;A	E,92a;D	3(E),J;A	J,88a
B	m+0(FP),E
A$9127126,H;A$148,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18826(SB);C 24a,E
B	m+0(FP),H
I	40(H),$0;U	ac;K	E,E;Z	ab;A	E,84a;B	32(H),F;A	80a,G;A	G,O;R(O)(F*1),O;I	O,$45;U	a8;A	88a,O;I	O,$2;AI	a6;A	92a,N;W	J,J;Q	av;a6:A	92a,N;I	N,$-3;U	a7;A$8432629,S;Q	at;a7:A	E,J;A$8432629,S;Q	as;a8:A	88a,O;I	O,$2;AI	a9;A	92a,N;W	J,J;Q	aq;a9:A	92a,N;I	N,$-3;U	aa;A$8432686,S;Q	ae;aa:A	E,J;A$8432686,S;Q	ad;ab:B	H,E;A	80a,J;A$9127126,H;A$150,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	ac;W	E,E
A E,r0+16(FP)
c
ac:W	E,E
A E,r0+16(FP)
c
ad:A	E,M;AB$0,(F)(M*1);ae:B	H,E;A	S,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),E
B	32(E),H;A	80a,F;af:A	92a,G;I	G,$-3;Z	ag;A	84a,O;A	88a,N;W	J,J;Q	aj;ag:A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),E
A	80a,J;A$9127126,H;A$162,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),H
I	40(H),$0;U	ac;A	84a,E;ah:
A E,r0+16(FP)
c
ai:A	S,J;aj:D(J)(O*1),S;A	S,M;R(H)(M*1),M;K	M,M;Z	ak;D	1(J),S;I	S,N;U	ai;Q	ag;ak:D	2(G),N;I	J,N;Z	al;W	N,N;Q	an;al:A	S,G;AB$0,(H)(G*1);Q	ag;am:A	V,J;A	M,N;an:D(F)(N*1),M;A	M,V;R(H)(V*1),V;D(N)(S*1),X;K	V,V;Z	ao;A	X,M;AB	R11B,(H)(M*1);D	1(N),M;A	J,V;AU	J;D(J)(G*1),X;D	3(X),X;I	X,M;U	am;D(F)(N*1),F;D	1(F),F;D(N)(S*1),S;D	1(S),S;Q	al;ao:A	X,S;A	M,F;Q	al;ap:A	S,J;aq:B	·_consts+1384(SB),S;T	J,S;R(S)(F*1),S;D(J)(E*1),M;K	S,S;Z	ar;A	M,M;AB	R9B,(F)(M*1);D	1(J),S;D	2(N),M;I	M,S;U	ap;D(J)(E*1),M;D	1(M),M;D	8432687(J),S;A	E,J;A	M,E;Q	ad;ar:D	8432686(J),S;A	E,J;A	M,E;Q	ad;as:A	E,M;AB$0,(F)(M*1);at:B	H,E;A	S,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),E
B	32(E),H;A	80a,F;D	1(F),G;A	G,F;Q	af;au:A	S,J;av:B	·_consts+1376(SB),S;T	J,S;R(S)(F*1),S;D(J)(E*1),M;K	S,S;Z	aw;A	M,M;AB	R9B,(F)(M*1);D	1(J),S;D	2(N),M;I	M,S;U	au;D(J)(E*1),M;D	1(M),M;D	8432630(J),S;A	E,J;A	M,E;Q	as;aw:D	8432629(J),S;A	E,J;A	M,E;Q	as;ax:K	F,F;A$0,F;l	H,F;A	F,H;Q	a3;ay:AM	G;A	72a,N;T$4,N;AM	O;A	F,S;A	H,M;B	96a,H;A	76a,F;az:A	N,72a;A	N,V;A(V)(H*1),V;A	V,X;AD$16,V;K	V,V;A	X,d;l	V,X;A	X,68a;A$0,V;A$16,f;l	f,V;AD$8,X;K	X,X;A	68a,F;l	X,F;A	F,64a;A$0,X;A$8,f;l	f,X;AD$4,F;K	F,F;A	64a,f;l	F,f;A	f,60a;A$0,F;A$4,H;l	H,F;AD$2,f;K	f,f;A$0,H;A$2,N;l	N,H;A	60a,N;l	f,N;K	O,O;A$-1,f;l	S,f;Z	b0;W	H,H;Q	b1;b0:K	d,d;AP	R9B;R	R9B,S;AA	S,V;AA	X,V;AA	F,V;AA	H,V;I	N,$1;BD	CL;R	CL,H;T	V,H;b1:A	f,F;AU	f;s$32,f;D(f)(M*1),N;T	N,H;I	G,$1;U	ay;A	76a,F;Q	ax

TEXT ·Fn19909(SB),$120-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;D-48(G),O;A	O,80(E);D	4(J),N;A(N)(F*1),N;I	N,$23;U	a0;A	J,N;A(F)(N*1),N;I	N,$13;Z	a1;W	H,H;Q	a4;a0:I	N,$24;U	a3;A	J,N;A(F)(N*1),N;I	N,$15;U	a2;a1:W	N,N;Q	a5;a2:W	H,H;Q	a4;a3:W	H,H;a4:A	G,80(E);A	H,E
A E,r0+16(FP)
c
a5:D	8(J),S;A(S)(F*1),S;D(N)(S*1),M;A	M,M;R(M)(F*1),M;T$-48,M;I	M,$10;y	an;u	N;A	J,M;A(M)(F*1),M;D-1(M),V;I	V,N;AQ	a5;D(M)(S*1),N;D-1(N),N;A	N,N;R(N)(F*1),F;I	F,$90;Z	a6;W	H,H;Q	a4;a6:
B	E,m+0(FP)
A	H,l1+12(FP)
A	G,56a;A	O,48a;D-64(G),F;A	F,80(E);K	J,J;U	a7;D-56(G),J;A	J,44a;B E,(g);A J,8a;P ·gcasmFwdFn37737(SB);B 16a,E
B	m+0(FP),E
B	32(E),H;A	56a,F;D-8(F),G;B$0,(H)(G*1);D-16(F),G;B$0,(H)(G*1);D-24(F),G;B$0,(H)(G*1);D-32(F),G;B$0,(H)(G*1);T$-40,F;B$0,(H)(F*1);A	48a,F;A	F,G;B$0,(H)(G*1);A	44a,J;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17483(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;K	E,E;AP	SIB;R	SIB,G;Q	a8;a7:A	J,H;A	O,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17490(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;B	F,H;B	G,F;A	E,G;a8:A	48a,O;A	O,80(H);K	G,G;U	a9;B	H,E;A	56a,G;W	H,H;Q	a4;a9:A	56a,G;D-28(G),N;A(F)(N*1),N;C	N,S;AT	1900(S),M;k	M,$9999;z	aa;W	E,E;Q	am;aa:D-36(G),V;A(F)(V*1),V;K	V,V;AQ	ab;W	E,E;Q	am;ab:D-32(G),X;A(F)(X*1),X;C	X,d;AT	1(d),f;k	f,$12;z	ac;W	E,E;Q	am;ac:B	S,64a;A	O,O;D-44(G),E;D-40(G),J;B	f,H;A$1,S;v	H,S;A(F)(O*1),O;A(F)(E*1),f;A(F)(J*1),E;AZ$5546,S;Z	ad;A$31,M;Q	ag;ad:AZ$2640,S;U	af;k	d,$1;Z	ae
B	m+0(FP),H
W	E,E;Q	am;ae:q	M,H;Am$-1030792151,H,H;A	H,S;AS$30,H;AS$28,S;I	H,$42949672;A$28,H;A$29,M;BB	M,H;K$3,N;A$28,N;CMOVQNE	N,H;I	S,$10737418;BB	H,M;Q	ag;af:A$30,M;ag:C	V,H;k	M,H;y	ah
B	m+0(FP),H
W	E,E;Q	am;ah:I	O,$59;AV	ai
B	m+0(FP),H
W	E,E;Q	am;ai:I	f,$59;AV	aj
B	m+0(FP),H
W	E,E;Q	am;aj:I	E,$23;AV	ak
B	m+0(FP),H
W	E,E;Q	am;ak:C	O,O;C	f,N;C	E,S;B	N,M;As	S,N;As	O,N;AZ	N,N;AK	al
B	m+0(FP),H
W	E,E;Q	am;al:B	F,104a
A	l1+12(FP),F
A	F,F;B	F,96a;At$3600,S,F;At$60,M,G;n	G,F;n	O,F;B	F,88a;I	X,$1;A$9,F;A$65533,G;CMOVQGT	G,F;AT(F)(d*1),F;AT	1(F),F;Am$153,F,F;T$2,F;q	F,F;A$3435973837,G;An	G,F;Af$34,F;n	F,H;B	H,80a;I	X,$2;Ay	CL;R	CL,H;B	64a,F;Au	H,F;B	F,72a;AT	1900(F),H;n$67037,F;AZ	H,H;CMOVQLT	F,H;AO	H,E;A$400,J;A E,(g);A J,4a;P Hp49(SB);C 8a,E;A	E,H;AO	H,H;At$-400,H,F;B	72a,G;AT(G)(F*1),O;AT(G)(F*1),F;AT	1900(F),F;At$146097,H,H;B	80a,G;n	G,H;At$365,O,G;n	G,H;B	H,80a;AO	F,E;A	E,60a;A$4,J;A E,(g);A J,4a;P Hp49(SB);C 8a,E;A	E,52a;A	60a,E;A$-100,J;A E,(g);A J,4a;P Hp49(SB);C 8a,E;A	52a,H;A	H,H;AO	H,H;B	80a,F;n	F,H;A	E,F;AO	F,F;n	F,H;At$86400,H,H;B	88a,F;n	F,H;B$-2243721600,F;n	F,H;B	96a,F;B	104a,G;B	H,(G)(F*1)
B	m+0(FP),H
A	56a,G;A$1,E;am:K	E,E;AP	DL;R	DL,F;B	H,E;A	F,H;Q	a4;an:W	H,H;Q	a4

TEXT ·Fn19936(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a4
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),F;D	40(J),G;A(G)(F*1),J;A$12028,H;B E,(g);A J,8a;A H,12a;P ·Fn19451(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),F
A	l0+8(FP),G
D	44(G),O;A	O,52a;A(O)(F*1),J;K	J,J;Z	a0;D	24(J),N;A$12255,(F)(N*1);a0:A$12256,H;B E,(g);A J,8a;A H,12a;P ·Fn19451(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),F;A	52a,G;A$0,(F)(G*1)
A	l0+8(FP),G
D	52(G),O;A	O,52a;A(O)(F*1),J;K	J,J;Z	a1;D	24(J),N;A$12255,(F)(N*1);a1:A$12256,H;B E,(g);A J,8a;A H,12a;P ·Fn19451(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),F;A	52a,G;A$0,(F)(G*1)
A	l0+8(FP),G
D	60(G),O;A	O,52a;A(O)(F*1),J;K	J,J;Z	a2;D	24(J),N;A$12255,(F)(N*1);a2:A$12256,H;B E,(g);A J,8a;A H,12a;P ·Fn19451(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),F;A	52a,G;A$0,(F)(G*1)
A	l0+8(FP),G
D	68(G),O;A	O,52a;A(O)(F*1),J;K	J,J;Z	a3;D	24(J),N;A$12255,(F)(N*1);a3:A$12256,H;B E,(g);A J,8a;A H,12a;P ·Fn19451(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),F;A	52a,G;A$0,(F)(G*1)
A	l0+8(FP),G
T$80,G;A(G)(F*1),J;A$9126223,H;A$375,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a5
A	l0+8(FP),J
A$9126223,H;A$376,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;a4:
c
a5:
c

TEXT ·Fn20078(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),F;D-16(F),N;D-4(F),S;n	32(E),S;A	N,80(E);A$0,(S);K	H,H;U	a0;W	H,H;Q	a7;a0:K	J,J;U	a1;W	H,H;Q	a7;a1:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,l3+20(FP)
A	F,56a;D-4(F),O;A	H,J;A	G,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn20075(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;U	a2;B	F,E;A	56a,F;W	H,H;Q	a7;a2:B	32(F),H
A	l1+12(FP),G
D	84(G),O;A(O)(H*1),N;D	1(N),S;A	S,(H)(O*1);K	N,N;AQ	a3;B	F,E;A	56a,F;W	H,H;Q	a7;a3:
A	l0+8(FP),G
T$4,G;A	G,60a;A(G)(H*1),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn19369(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),F
A	l0+8(FP),J
D	40(J),G;A$1,(F)(G*1);D	12(J),G
A	l3+20(FP),O
A	O,(F)(G*1);A	60a,G
A	l1+12(FP),O
A	O,(F)(G*1);D	88(O),G;A(G)(F*1),G;K$61440,G;U	a4;D	8(J),G;A$1,(F)(G*1)
A	l2+16(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn20086(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a5;A	E,H;B	F,E;A	56a,F;Q	a7;a4:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$9133150,J;A$130,H;A$8499843,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$57,J;A$786691,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:B	F,E;A	56a,F;W	H,H;a7:A	F,80(E);A	H,E
A E,r0+24(FP)
c

TEXT ·Fn20456(SB),$64-44
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),M
A	80(E),V;A	96(E),X;A	V,d;t	X,V;I	V,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	S,l5+28(FP)
B	32(E),V;D-32(d),X;A	X,80(E);D	80(J),X;R(V)(X*1),d;s$253,d;T	M,M;AA	M,d;AB	R13B,(V)(X*1);K	G,G;Z	a2
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,H;A	N,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn20546(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;U	a1;W	E,E;Q	a7;a1:B	32(F),V;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
A	l2+16(FP),O
A	l5+28(FP),S
a2:K	H,H;Z	a5;D	60(J),G;A(V)(G*1),G;I	G,O;U	a4;D	112(J),G;A(V)(G*1),G;n	V,G;C(G),G;B	64(E),N;k	N,G;z	a9;B	56(E),N;v$4,G;B(N)(G*1),M;B	8(N)(G*1),F;B	Ty5(SB),G;k	M,G;U	a8;B(F),G;r$-32;P	G;r$32
B	m+0(FP),G
I	40(G),$0;U	a6;K	E,E;U	a3;B	G,F;W	E,E;Q	a7;a3:B	G,E
A	l0+8(FP),J
A	l5+28(FP),S
Q	a5;a4:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A$9122646,J;A$54,H;A$8498965,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A$57,J;A$105,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a6;W	E,E;Q	a7;a5:A	S,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn20462(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:W	E,E
A E,r0+40(FP)
c
a7:T$32,80(F)
A E,r0+40(FP)
c
a8:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn20904(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;D	120(J),N;A	N,52a;A(N)(F*1),S;K	S,S;Z	a0;A	S,J;A$64,H;A$9126479,O;A$1630,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn18836(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),F
A	l0+8(FP),J
A	52a,N;a0:D	124(J),S;A(S)(F*1),S;K	S,S;Z	a1;A	J,N;A(F)(N*1),N;T$4,N;A(N)(F*1),H;A	S,J;A$9126479,O;A$1632,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn18836(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),F
A	l0+8(FP),J
A	52a,N;a1:D	32(J),S;A(S)(F*1),M;K	M,M;Z	a3;D	40(J),V;A(F)(V*1),V;K	V,V;Z	a2;A	S,48a;A	J,N;A(F)(N*1),N;T$8,N;A(N)(F*1),H;A	V,J;A$9126479,O;A$1641,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn18836(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),F;A	48a,G;A(G)(F*1),M;a2:A	M,J;A$9126479,H;A$1642,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;B	32(F),F
A	l0+8(FP),J
A	52a,N;a3:B$0,(F)(N*1);D	32(J),E;A	E,E;B$0,(F)(E*1);D	40(J),E;B$0,(F)(E*1);D	48(J),E;A$0,(F)(E*1)
c
a4:
c

TEXT ·Fn2093(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(F)(G*1),G;K	G,G;U	a3;D	16(J),G;A(G)(F*1),G;T$-8,G;A	G,G;A(G)(F*1),G;D	32(G),N;B(F)(N*1),N;AZ	N,N;Z	a0;A	G,E;D	8(G),J;B(J)(F*1),J;T$24,G;B(G)(F*1),G;DECQ	J;DECQ	G;Az	G,J;AC$4,J;T(F)(E*1),J;Q	a1;a0:
A	H,l1+12(FP)
B	·_consts+168(SB),G;A(G)(F*1),J;A$8891695,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn1920(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;B	32(F),F
A	l1+12(FP),H
W	J,J;a1:K	J,J;Z	a2;A	J,E;A(F)(E*1),E;D	4(J),G;A(F)(G*1),G;T$8,J;A(F)(J*1),J;D	8(H),O;A	J,(F)(O*1);D	4(H),O;A	G,(F)(O*1);A	H,H;A	E,(F)(H*1);K$65280,J;Z	a2;A	E,E;u(F)(E*1);a2:
c
a3:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:
c
a5:
c

TEXT ·Fn2118(SB),$104-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,60a;D-16(O),G;A	G,80(E);D-4(O),N;A	N,76a;A$0,(F)(N*1);D-8(O),N;A	N,72a;A$0,(F)(N*1);D	28(J),N;A(N)(F*1),J;A	G,N;D-4(O),S;A	S,(F)(N*1);D-12(O),N;D-8(O),S;A	S,(F)(N*1);A$9511338,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;I	E,$-1;Z	a1;B	32(F),H
A	l0+8(FP),G
T$16,G;A	G,68a;A(G)(H*1),G;T$-8,G;A	G,G;A(G)(H*1),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn1973(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),F;A	68a,G;A(G)(F*1),G;T$-8,G;A	G,G;A	72a,N;n	F,N;C(N),N;A(F)(G*1),G;A	76a,S;A(S)(F*1),S;AZ	N,N;Z	a0;B	G,88a;Q	a3;a0:B	E,F;a1:A	60a,E;A	E,80(F)
c
a2:B	32(E),M;AT-1(F),N;A	64a,S;T$16,S;B	88a,G;B	M,F;a3:A	S,64a;B	N,80a;A(F)(G*1),J;A	S,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn1956(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a4;B	80a,F;k	F,$1;U	a2;Q	a0;a4:
c

TEXT ·Fn21185(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;A	F,52a;D-16(F),G;B	32(E),O;A	G,80(E);K	J,J;Z	a0;D	68(J),N;A(N)(O*1),N;K	N,N;Z	a0;D-8(F),S;A	N,(O)(S*1);T$-4,F;A$0,(O)(F*1);D	72(J),F;A(F)(O*1),F;A	G,N;A	F,(O)(N*1);A	G,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17107(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;K	E,E;AK	a3;B	F,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A$9118415,J;A$826,H;A$8678867,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A$57,J;A$524301,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a1;W	E,E;Q	a3;a0:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A$9118415,J;A$816,H;A$8678867,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A$57,J;A$786690,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:W	E,E;a3:A	52a,H;A	H,80(F)
A E,r0+24(FP)
c

TEXT ·Fn21387(SB),$96-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(E),H;A	80(E),F;A	F,72a;D-16(F),G;A	G,80(E);T$-4,F;A	F,84a;A$0,(H)(F*1);A$24125804,J;B E,(g);A J,8a;P ·gcasmFwdFn17099(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;A	E,80a;K	E,E;Z	a1;B	64(H),G
A	l4+24(FP),N
C	N,N;k	G,N;z	a6;B	56(H),G;v$4,N;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty5(SB),J;k	S,J;U	a5;B(F),G;A	72a,N;T$-4,N;B	H,E
A	l0+8(FP),J
A	N,H
A	l5+28(FP),O
r$-40;P	G;r$40
B	m+0(FP),G
I	40(G),$0;U	a2;K	E,E;AQ	a0;B	G,H;Q	a1;a0:A	E,76a;B	G,E
A	l1+12(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn19055(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),F;A	84a,M;A(M)(F*1),N;A	80a,J
A	l3+20(FP),O
A	l2+16(FP),G
A	76a,S;A	E,F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn17072(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;U	a3;B	F,H;a1:B	H,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$9118415,J;A$107,H;A$8702519,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$57,J;A$524301,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A	80a,J;B E,(g);A J,8a;P ·gcasmFwdFn17071(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;A	84a,G;A(G)(F*1),J;A$9118415,H;A$109,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a2;W	E,E;Q	a4;a2:W	E,E
A E,r0+32(FP)
c
a3:A	80a,E;a4:A	72a,H;A	H,80(F)
A E,r0+32(FP)
c
a5:B	S,E;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AN	E,E

TEXT ·Fn21388(SB),$96-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(E),H;A	80(E),F;A	F,72a;D-16(F),G;A	G,80(E);T$-4,F;A	F,84a;A$0,(H)(F*1);A$24363064,J;B E,(g);A J,8a;P ·gcasmFwdFn17099(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;A	E,80a;K	E,E;Z	a1;B	64(H),G
A	l4+24(FP),N
C	N,N;k	G,N;z	a6;B	56(H),G;v$4,N;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty5(SB),J;k	S,J;U	a5;B(F),G;A	72a,N;T$-4,N;B	H,E
A	l0+8(FP),J
A	N,H
A	l5+28(FP),O
r$-40;P	G;r$40
B	m+0(FP),G
I	40(G),$0;U	a2;K	E,E;AQ	a0;B	G,H;Q	a1;a0:A	E,76a;B	G,E
A	l1+12(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn19055(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),F;A	84a,M;A(M)(F*1),N;A	80a,J
A	l3+20(FP),O
A	l2+16(FP),G
A	76a,S;A	E,F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn20006(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a2;K	E,E;U	a3;B	F,H;a1:B	H,E;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$9118415,J;A$171,H;A$8413080,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A$57,J;A$524299,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;A	80a,J;B E,(g);A J,8a;P ·gcasmFwdFn19998(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;A	84a,G;A(G)(F*1),J;A$9118415,H;A$173,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a2;W	E,E;Q	a4;a2:W	E,E
A E,r0+32(FP)
c
a3:A	80a,E;a4:A	72a,H;A	H,80(F)
A E,r0+32(FP)
c
a5:B	S,E;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AN	E,E

TEXT ·Fn21391(SB),$96-44
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),M
A	80(E),F;A	F,64a;D-16(F),N;B	32(E),S;A	N,80(E);K	G,G;Z	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$9133494,J;A$175,H;A$8982988,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$57,J;A$524550,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;W	E,E;Q	a7;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
D-4(F),G;A	G,84a;A$0,(S)(G*1);D-4(F),H;A	O,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17703(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a5;B	32(F),G;K	E,E;AQ	a1;A	84a,N;W	E,E;Q	a4;a1:A	84a,N;A(N)(G*1),S;K	S,S;U	a2;W	E,E;Q	a4;a2:A	E,72a;A	S,68a;B	F,E
A	l0+8(FP),J
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn20062(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;U	a3;B	32(F),G;A	84a,N;W	E,E;Q	a4;a3:A	E,76a;A	E,J;A	68a,H;A	72a,O;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17210(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a5;A	E,60a;B	F,E;A	76a,J;B E,(g);A J,8a;P ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;B	E,F;A	84a,N;A	60a,E;a4:A	E,80a;A(G)(N*1),J;B	F,E;A$9133494,H;A$97,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:W	E,E
A E,r0+40(FP)
c
a6:A	80a,E;a7:A	64a,H;A	H,80(F)
A E,r0+40(FP)
c

TEXT ·Fn21393(SB),$96-44
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),M
A	80(E),F;A	F,64a;D-16(F),N;B	32(E),S;A	N,80(E);K	G,G;Z	a0;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$9133494,J;A$177,H;A$8983003,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$57,J;A$524550,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;W	E,E;Q	a7;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
D-4(F),G;A	G,84a;A$0,(S)(G*1);D-4(F),H;A	O,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17703(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a5;B	32(F),G;K	E,E;AQ	a1;A	84a,N;W	E,E;Q	a4;a1:A	84a,N;A(N)(G*1),S;K	S,S;U	a2;W	E,E;Q	a4;a2:A	E,72a;A	S,68a;B	F,E
A	l0+8(FP),J
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn20062(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;U	a3;B	32(F),G;A	84a,N;W	E,E;Q	a4;a3:A	E,76a;A	E,J;A	68a,H;A	72a,O;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17210(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a5;A	E,60a;B	F,E;A	76a,J;B E,(g);A J,8a;P ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;B	E,F;A	84a,N;A	60a,E;a4:A	E,80a;A(G)(N*1),J;B	F,E;A$9133494,H;A$97,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:W	E,E
A E,r0+40(FP)
c
a6:A	80a,E;a7:A	64a,H;A	H,80(F)
A E,r0+40(FP)
c

TEXT ·Fn21400(SB),$104-44
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),M
AH	AL,(E);K	G,G;U	ab;AE$0,N;AI	a0;W	E,E;Q	aa;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	S,l5+28(FP)
A	M,l6+32(FP)
B E,(g);P ·gcasmFwdFn18566(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	ac;K	E,E;U	a1;W	F,F;Q	a9;a1:A	E,88a;A	E,J;B	H,E
A	l2+16(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18582(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	ac;K	E,E;U	a2;A	88a,E;B	F,H;W	F,F;Q	a9;a2:
A	l5+28(FP),H
K	H,H;U	a3;B	32(F),G;Q	a5;a3:
A	l0+8(FP),J
T$8,J;B	F,E
A	l6+32(FP),O
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18940(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ac;K	E,E;U	a4;A	88a,E;B	F,H;W	F,F;Q	a9;a4:B	32(F),G;a5:
A	l0+8(FP),O
A	O,N;A(N)(G*1),J;K	J,J;U	a6;W	G,G;Q	a7;a6:D	4(J),N;A(N)(G*1),G;a7:A	G,80a;B	F,E
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn20062(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	ac;K	E,E;U	a8;A	88a,E;B	F,H;W	F,F;Q	a9;a8:A	E,84a;B	32(F),S
A	l0+8(FP),G
D	4(G),M;A(M)(S*1),O;T$8,G;A	E,J;A	88a,H;A	80a,N;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn21056(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	ac;A	E,76a;B	F,E;A	84a,J;B E,(g);A J,8a;P ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	ac;A	88a,E
B	m+0(FP),H
A	76a,F;a9:A	F,92a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),H
I	40(H),$0;U	ac;A	92a,E;aa:
A E,r0+40(FP)
c
ab:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	ac;A$9123217,J;A$229,H;A$8982773,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	ac;A$57,J;A$524550,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	ad;ac:W	E,E
A E,r0+40(FP)
c
ad:W	E,E
A E,r0+40(FP)
c

TEXT ·Fn21403(SB),$104-44
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),M
AH	AL,(E);K	G,G;U	ab;AE$0,N;AI	a0;W	E,E;Q	aa;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	S,l5+28(FP)
A	M,l6+32(FP)
B E,(g);P ·gcasmFwdFn18566(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	ac;K	E,E;U	a1;W	F,F;Q	a9;a1:A	E,88a;A	E,J;B	H,E
A	l2+16(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn18490(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	ac;K	E,E;U	a2;A	88a,E;B	F,H;W	F,F;Q	a9;a2:
A	l5+28(FP),H
K	H,H;U	a3;B	32(F),G;Q	a5;a3:
A	l0+8(FP),J
T$8,J;B	F,E
A	l6+32(FP),O
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18940(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ac;K	E,E;U	a4;A	88a,E;B	F,H;W	F,F;Q	a9;a4:B	32(F),G;a5:
A	l0+8(FP),O
A	O,N;A(N)(G*1),J;K	J,J;U	a6;W	G,G;Q	a7;a6:D	4(J),N;A(N)(G*1),G;a7:A	G,80a;B	F,E
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn20062(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	ac;K	E,E;U	a8;A	88a,E;B	F,H;W	F,F;Q	a9;a8:A	E,84a;B	32(F),S
A	l0+8(FP),G
D	4(G),M;A(M)(S*1),O;T$8,G;A	E,J;A	88a,H;A	80a,N;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn21056(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	ac;A	E,76a;B	F,E;A	84a,J;B E,(g);A J,8a;P ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	ac;A	88a,E
B	m+0(FP),H
A	76a,F;a9:A	F,92a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),H
I	40(H),$0;U	ac;A	92a,E;aa:
A E,r0+40(FP)
c
ab:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	ac;A$9123217,J;A$233,H;A$8982758,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	ac;A$57,J;A$524550,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	ad;ac:W	E,E
A E,r0+40(FP)
c
ad:W	E,E
A E,r0+40(FP)
c

TEXT ·Fn21639(SB),$88-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;A	J,F;B	F,72a;D	4(J),G;A	G,68a;A(G)(H*1),J;A(F)(H*1),H;A	H,52a;B E,(g);A J,8a;P ·gcasmFwdFn18459(SB)
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$8,J;B E,(g);A J,8a;P ·gcasmFwdFn20067(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F
A	l0+8(FP),N
D	16(N),S;A(S)(F*1),J;T$20,N;A	N,64a;A(N)(F*1),H;A$9130650,O;A$374,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F
A	l0+8(FP),N
D	24(N),S;A(S)(F*1),J;T$28,N;A	N,60a;A(N)(F*1),H;A$9130650,O;A$375,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F
A	l0+8(FP),N
D	32(N),S;A(S)(F*1),J;T$36,N;A	N,56a;A(N)(F*1),H;A$9130650,O;A$376,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F
A	l0+8(FP),J
D	44(J),G;A$0,(F)(G*1);A	56a,G;B$0,(F)(G*1);A	60a,G;B$0,(F)(G*1);A	64a,G;B$0,(F)(G*1);D	12(J),G;B$0,(F)(G*1);A	68a,G;B$0,(F)(G*1);B	72a,G;A	52a,N;A	N,(F)(G*1);A$9130650,H;A$387,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;U	a1;a0:
c
a1:
c

TEXT ·Fn21754(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	J,J;U	a0;W	H,H;Q	a7;a0:K$7,H;Z	a8;B	32(E),F;AE$1,H;y	a1;A	H,G;s$1,H;W$1,H;R	CL,H;D	68(J),O;A(O)(F*1),O;K	O,O;AP	R8B;R	R8B,N;s	H,N;AE$0,G;y	a4;K	O,O;U	a3;Q	a4;a1:AE$0,H;AI	a2;AE$2,H;AI	a5;A$1,H;Q	a7;a2:A	H,G;a3:D	72(J),H;A(H)(F*1),H;K	H,H;AP	CL;R	CL,N;a4:AE$2,G;SETCC	CL;R	CL,H;s	N,H;AE$2,G;y	a7;K	N,N;Z	a7;a5:D	8(J),H;A(H)(F*1),H;K	H,H;U	a6;W	H,H;Q	a7;a6:T$16,J;A(J)(F*1),F;K	F,F;AP	DL;R	DL,H;a7:A	H,E
A E,r0+16(FP)
c
a8:A$1,E
A E,r0+16(FP)
c

TEXT ·Fn2178(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,56a;D-16(O),G;A	G,80(E);D-4(O),N;A	N,60a;A$0,(F)(N*1);D	28(J),N;A(N)(F*1),J;A	G,N;D-4(O),S;A	S,(F)(N*1);A$8391991,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a0;I	E,$-1;Z	a2;B	32(F),G
A	l0+8(FP),N
T$16,N;A(N)(G*1),N;T$-8,N;A	N,N;A(N)(G*1),J;A	60a,N;A(N)(G*1),H;B	F,E;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn1977(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a1;a0:
c
a1:K	E,E;Z	a2;B	32(F),H;A	E,J;A(J)(H*1),J;D	4(E),G;A(G)(H*1),G;T$8,E;A(E)(H*1),E
A	l1+12(FP),O
D	8(O),N;A	E,(H)(N*1);D	4(O),N;A	G,(H)(N*1);A	O,G;A	J,(H)(G*1);K$65280,E;Z	a2;A	J,E;u(H)(E*1);a2:A	56a,E;A	E,80(F)
c

TEXT ·Fn21780(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	J,J;U	a0;W	H,H;Q	a7;a0:K$7,H;Z	a8;B	32(E),F;AE$1,H;y	a1;A	H,G;s$1,H;W$1,H;R	CL,H;D	64(J),O;A(O)(F*1),O;K	O,O;AP	R8B;R	R8B,N;s	H,N;AE$0,G;y	a4;K	O,O;U	a3;Q	a4;a1:AE$0,H;AI	a2;AE$2,H;AI	a5;A$1,H;Q	a7;a2:A	H,G;a3:D	68(J),H;A(H)(F*1),H;K	H,H;AP	CL;R	CL,N;a4:AE$2,G;SETCC	CL;R	CL,H;s	N,H;AE$2,G;y	a7;K	N,N;Z	a7;a5:D	8(J),H;A(H)(F*1),H;K	H,H;U	a6;W	H,H;Q	a7;a6:T$16,J;A(J)(F*1),F;K	F,F;AP	DL;R	DL,H;a7:A	H,E
A E,r0+16(FP)
c
a8:A$1,E
A E,r0+16(FP)
c

TEXT ·Fn21895(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	J,J;Z	a6;K	H,H;Z	a5;B	32(E),F;D	4(J),G;A(G)(F*1),G;D	4(H),N;A(F)(N*1),N;I	N,G;U	a8;K$3,O;Z	a4;AE$1,O;y	a0;D	144(J),N;A(N)(F*1),N;K	N,N;Z	a0;D	144(H),S;A(S)(F*1),S;K	S,S;U	a3;a0:AE$0,O;y	a8;T$148,J;A(J)(F*1),J;K	J,J;Z	a8;T$148,H;A(H)(F*1),H;K	H,H;Z	a8;T$48,G;A(G)(F*1),G;K	G,G;Z	a2;I	G,$1;Z	a1;W	E,E;W	O,O;Q	ai;a1:W	E,E;W	G,G;Q	af;a2:W	E,E;Q	ae;a3:D	52(G),H;A(H)(F*1),H;K	H,H;U	ac;W	E,E;Q	a9;a4:A$1,E;Q	a7;a5:W	E,E;Q	a7;a6:W	E,E;a7:
A E,r0+24(FP)
c
a8:W	E,E;Q	a7;a9:K	E,E;U	a8;aa:A$1,E;Q	a7;ab:AM	H;u	N;u	S;ac:A	N,J;R(J)(F*1),J;A	S,G;R(G)(F*1),G;I	G,J;U	ad;I	H,$1;U	ab;W	E,E;Q	a9;ad:t	G,J;A	J,E;Q	a9;ae:K	E,E;Z	aa;Q	a8;af:T	E,J;A	J,J;R(J)(F*1),J;T	E,H;A	H,H;R(H)(F*1),H;W	H,J;AA	J,G;ag:A	G,E;Q	ae;ah:A	S,G;A	N,E;ai:D(E)(J*1),N;A	N,N;R(N)(F*1),N;D(E)(H*1),S;A	S,S;R(S)(F*1),S;D(E)(J*1),M;D	1(M),M;A	M,M;R(M)(F*1),M;D(E)(H*1),V;D	1(V),V;A	V,V;R(V)(F*1),V;W	S,N;AA	N,O;W	V,M;AA	M,O;D	2(E),N;A	G,S;s$-2,G;I	G,N;U	ah;AE$0,S;AI	aj;A	O,G;Q	ag;aj:A	N,E;A	O,G;Q	af

TEXT ·Fn22002(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	J,J;Z	a6;K	H,H;Z	a5;B	32(E),F;D	144(J),G;A(F)(G*1),G;D	144(H),N;A(F)(N*1),N;I	N,G;U	a8;K$3,O;Z	a4;AE$1,O;y	a0;D	128(J),N;A(N)(F*1),N;K	N,N;Z	a0;D	128(H),S;A(S)(F*1),S;K	S,S;U	a3;a0:AE$0,O;y	a8;D	140(J),O;A(O)(F*1),O;K	O,O;Z	a8;D	140(H),O;A(O)(F*1),O;K	O,O;Z	a8;T$44,G;A(F)(G*1),G;K	G,G;Z	a2;I	G,$1;Z	a1;W	E,E;W	O,O;Q	ai;a1:W	E,E;W	G,G;Q	af;a2:W	E,E;Q	ae;a3:D	44(G),H;A(F)(H*1),H;K	H,H;U	ac;W	E,E;Q	a9;a4:A$1,E;Q	a7;a5:W	E,E;Q	a7;a6:W	E,E;a7:
A E,r0+24(FP)
c
a8:W	E,E;Q	a7;a9:K	E,E;U	a8;aa:A$1,E;Q	a7;ab:AM	H;u	N;u	S;ac:A	N,J;R(J)(F*1),J;A	S,G;R(G)(F*1),G;I	G,J;U	ad;I	H,$1;U	ab;W	E,E;Q	a9;ad:t	G,J;A	J,E;Q	a9;ae:K	E,E;Z	aa;Q	a8;af:T	E,J;A	J,J;R(J)(F*1),J;T	E,H;A	H,H;R(H)(F*1),H;W	J,H;AA	H,G;ag:A	G,E;Q	ae;ah:A	S,G;A	N,E;ai:D(J)(E*1),N;A	N,N;R(N)(F*1),N;D(H)(E*1),S;A	S,S;R(S)(F*1),S;D(E)(J*1),M;D	1(M),M;A	M,M;R(M)(F*1),M;D(E)(H*1),V;D	1(V),V;A	V,V;R(V)(F*1),V;W	S,N;AA	N,O;W	V,M;AA	M,O;D	2(E),N;A	G,S;s$-2,G;I	G,N;U	ah;AE$0,S;AI	aj;A	O,G;Q	ag;aj:A	N,E;A	O,G;Q	af

TEXT ·Fn22182(SB),$104-44
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),M
B	32(E),F;A	J,X;A(F)(X*1),X;K	X,X;Z	a5
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
A	M,l6+32(FP)
D	12(J),X;A(F)(X*1),F;K	F,F;Z	a0;A	F,92a;T$16,J;W	H,H;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB);A	92a,O;K	O,O
B	m+0(FP),E
A	l1+12(FP),H
A	O,F
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),O
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),M
a0:Z	a1;T$80,J;A$1,H;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB)
B	m+0(FP),E
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),O
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),M
a1:A	M,V;A	S,M;A	N,S;A	G,N;A	O,G;A	H,O;W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;P ·gcasmFwdFn22183(SB);C 40a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;Z	a3
A	l4+24(FP),S
A	l2+16(FP),G
A	S,X;AA	G,X
A	l6+32(FP),V
AA	V,X;K	X,X;Z	a2;B	F,E
A	l0+8(FP),J
A$1,H
A	l1+12(FP),O
A	l3+20(FP),N
A	l5+28(FP),M
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;P ·gcasmFwdFn22183(SB);C 40a,E
B	m+0(FP),F
I	40(F),$0;U	a6;Q	a4;a2:A$1,E
A E,r0+40(FP)
c
a3:W	E,E;a4:
A E,r0+40(FP)
c
a5:B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A$9133386,J;A$131,H;A$8499706,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A$57,J;A$150,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:W	E,E
A E,r0+40(FP)
c
a7:W	E,E
A E,r0+40(FP)
c

TEXT ·Fn22238(SB),$104-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
AH	AL,(E);A	O,H;A$15017,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn22230(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;U	a0;W	E,E;Q	aa;a0:B	32(F),G
A	l1+12(FP),H
K	H,H;Z	a3;A	H,N;R(N)(G*1),N;K	N,N;Z	a1
A	l0+8(FP),O
D	284(O),N;Q	ac;a1:B	F,E
A	l0+8(FP),J
W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn22247(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;U	a2;W	E,E;Q	aa;a2:B	32(F),G;a3:
A	l0+8(FP),N
D	16(N),S;R(S)(G*1),M;s$253,M;AB	R10B,(G)(S*1);D	340(N),S;A	S,84a;A(S)(G*1),M;K	M,M;U	a4;B	F,E;B E,(g);P ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a8;B	32(H),F;A	84a,G;A	E,(F)(G*1);K	E,E;Z	a6
A	l0+8(FP),N
A	E,M;B	F,G;B	H,F;a4:T$336,N;A(N)(G*1),H;B	F,E;A	M,J
A	l3+20(FP),O
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17987(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;Z	a5;A$1,E;Q	aa;a5:B	32(F),H;A	84a,G;A(G)(H*1),H;Q	a7;a6:B	H,F;W	H,H;a7:B	F,E;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn17985(SB)
B	m+0(FP),H
I	40(H),$0;Z	a9;a8:W	E,E
A E,r0+32(FP)
c
a9:B	32(H),H;A	84a,F;A$0,(H)(F*1);W	E,E;aa:
A E,r0+32(FP)
c
ab:A	80a,N;u	N;A	76a,O;u	O;B	F,G;A	O,H
B	m+0(FP),F
ac:A	N,80a;A	H,76a;A	N,H;B	H,88a;n	G,H;w(H),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E;A	E,72a;A	76a,H;A	H,H
B	m+0(FP),E
n	32(E),H;w(H),J;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	72a,G;I	E,G;U	ad;B	88a,N;R(N)(F*1),N;K	N,N;U	ab;A	G,E;Q	ae;ad:A	E,J;A	G,E;A	J,G;ae:I	E,G;U	af;B	F,G;B	H,F;Q	a3;af:
A	l1+12(FP),H
B	m+0(FP),F
Q	a1

TEXT ·Fn22305(SB),$104-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
AH	AL,(E);A	O,H;A$15079,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn22297(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;U	a0;W	E,E;Q	aa;a0:B	32(F),G
A	l1+12(FP),H
K	H,H;Z	a3;A	H,N;R(N)(G*1),N;K	N,N;Z	a1
A	l0+8(FP),O
D	280(O),N;Q	ac;a1:B	F,E
A	l0+8(FP),J
W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn22314(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;U	a2;W	E,E;Q	aa;a2:B	32(F),G;a3:
A	l0+8(FP),N
D	16(N),S;R(S)(G*1),M;s$253,M;AB	R10B,(G)(S*1);D	336(N),S;A	S,84a;A(S)(G*1),M;K	M,M;U	a4;B	F,E;B E,(g);P ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a8;B	32(H),F;A	84a,G;A	E,(F)(G*1);K	E,E;Z	a6
A	l0+8(FP),N
A	E,M;B	F,G;B	H,F;a4:T$332,N;A(N)(G*1),H;B	F,E;A	M,J
A	l3+20(FP),O
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17987(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;Z	a5;A$1,E;Q	aa;a5:B	32(F),H;A	84a,G;A(G)(H*1),H;Q	a7;a6:B	H,F;W	H,H;a7:B	F,E;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn17985(SB)
B	m+0(FP),H
I	40(H),$0;Z	a9;a8:W	E,E
A E,r0+32(FP)
c
a9:B	32(H),H;A	84a,F;A$0,(H)(F*1);W	E,E;aa:
A E,r0+32(FP)
c
ab:A	80a,N;u	N;A	76a,O;u	O;B	F,G;A	O,H
B	m+0(FP),F
ac:A	N,80a;A	H,76a;A	N,H;B	H,88a;n	G,H;w(H),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E;A	E,72a;A	76a,H;A	H,H
B	m+0(FP),E
n	32(E),H;w(H),J;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	72a,G;I	E,G;U	ad;B	88a,N;R(N)(F*1),N;K	N,N;U	ab;A	G,E;Q	ae;ad:A	E,J;A	G,E;A	J,G;ae:I	E,G;U	af;B	F,G;B	H,F;Q	a3;af:
A	l1+12(FP),H
B	m+0(FP),F
Q	a1

TEXT ·Fn22395(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);A$16,J;A$9129874,H;A$66,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18827(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;Z	aa;B	32(F),G
A	l0+8(FP),N
K	N,N;U	a0;W	N,N;Q	a1;a0:T$4,N;A(N)(G*1),N;a1:A	E,76a;A	E,S;A	N,(G)(S*1)
A	l1+12(FP),O
K	O,O;Z	a2;A	N,68a;B	F,E;A	O,J;A$9129874,H;A$71,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18840(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;B	32(F),G;A	76a,N;D	4(N),S;A	E,(G)(S*1);K	E,E;Z	a3
A	l1+12(FP),O
A	68a,N;a2:B	F,E;A	N,J
A	l2+16(FP),H
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18468(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;U	a4;B	32(F),G;A	76a,N;a3:W	E,E;Q	a5;a4:A	E,72a;A	E,J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn18458(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a8;B	32(H),F;A	76a,G;D	12(G),N;A	E,(F)(N*1);K	E,E;U	a6;A	G,N;B	F,G;A	72a,E;B	H,F;a5:A	E,64a;T$4,N;A(G)(N*1),J;B	F,E;A$9129874,H;A$91,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a8;A	76a,J;A$9129874,H;A$92,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),E
I	40(E),$0;U	a8;A	64a,H;W	G,G;Q	a7;a6:B	H,E;A	72a,H;a7:A	G,60a;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn18470(SB)
B	m+0(FP),H
I	40(H),$0;Z	a9;a8:W	E,E
A E,r0+24(FP)
c
a9:A	60a,E;Q	ab;aa:W	E,E;ab:
A E,r0+24(FP)
c

TEXT ·Fn22442(SB),$96-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;A	80(E),H;D-80(H),G;A	G,80(E);D-68(H),G;A$0,(F)(G*1);K	J,J;U	a0;W	F,F;Q	a6;a0:D	24(J),N;A(N)(F*1),N;K	N,N;U	a1;W	F,F;Q	a6;a1:
B	E,m+0(FP)
A	H,72a;D	16(J),S;R(S)(F*1),F;AE$4,F;AI	a2;B E,(g);P ·gcasmFwdFn17928(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$9129927,J;A$1171,H;A$8803106,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$57,J;A$237,H;W	O,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;B	F,E;A	72a,H;W	F,F;Q	a6;a2:
A	J,l0+8(FP)
A	G,84a;A	S,80a;D-64(H),F;A	F,76a;D-68(H),O;A	N,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17994(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;U	a3;B	F,E;A	72a,H;W	F,F;Q	a6;a3:B	32(F),S;A	80a,M;R(M)(S*1),V;s$199,V;AB	R11B,(S)(M*1)
A	l0+8(FP),J
D	156(J),M;A(M)(S*1),H;D	160(J),M;A(M)(S*1),O;A	84a,M;A(M)(S*1),N;B	F,E;A	76a,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn22443(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:A	72a,H;A	E,J;B	F,E;A	J,F;a6:A	H,80(E);A	F,E
A E,r0+16(FP)
c

TEXT ·Fn22447(SB),$104-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
AH	AL,(E);A	O,H;A$15207,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn22435(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;U	a0;W	E,E;Q	aa;a0:B	32(F),G
A	l1+12(FP),H
K	H,H;Z	a3;A	H,N;R(N)(G*1),N;K	N,N;Z	a1
A	l0+8(FP),O
D	32(O),N;Q	ac;a1:
A	l0+8(FP),J
D	4(J),N;A(N)(G*1),O;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn22457(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;U	a2;W	E,E;Q	aa;a2:B	32(F),G;a3:
A	l0+8(FP),N
D	16(N),S;R(S)(G*1),M;s$253,M;AB	R10B,(G)(S*1);D	24(N),S;A	S,84a;A(S)(G*1),M;K	M,M;U	a4;B	F,E;B E,(g);P ·gcasmFwdFn17984(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a8;B	32(H),F;A	84a,G;A	E,(F)(G*1);K	E,E;Z	a6
A	l0+8(FP),N
A	E,M;B	F,G;B	H,F;a4:T$20,N;A(N)(G*1),H;B	F,E;A	M,J
A	l3+20(FP),O
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17987(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;Z	a5;A$1,E;Q	aa;a5:B	32(F),H;A	84a,G;A(G)(H*1),H;Q	a7;a6:B	H,F;W	H,H;a7:B	F,E;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn17985(SB)
B	m+0(FP),H
I	40(H),$0;Z	a9;a8:W	E,E
A E,r0+32(FP)
c
a9:B	32(H),H;A	84a,F;A$0,(H)(F*1);W	E,E;aa:
A E,r0+32(FP)
c
ab:A	80a,N;u	N;A	76a,O;u	O;B	F,G;A	O,H
B	m+0(FP),F
ac:A	N,80a;A	H,76a;A	N,H;B	H,88a;n	G,H;w(H),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E;A	E,72a;A	76a,H;A	H,H
B	m+0(FP),E
n	32(E),H;w(H),J;B E,(g);A J,8a;P ·gcasmFwdFn18778(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	72a,G;I	E,G;U	ad;B	88a,N;R(N)(F*1),N;K	N,N;U	ab;A	G,E;Q	ae;ad:A	E,J;A	G,E;A	J,G;ae:I	E,G;U	af;B	F,G;B	H,F;Q	a3;af:
A	l1+12(FP),H
B	F,G
B	m+0(FP),F
Q	a1

TEXT ·Fn22761(SB),$64-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),M
A	80(E),V;A	96(E),X;A	V,d;t	X,V;B	32(E),X;I	V,$65536;AK	a0;P Hp4(SB);Q	a7;a0:D-16(d),V;A	V,80(E);K	O,O;Z	a1
B	E,m+0(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
A	M,l6+32(FP)
A	d,44a;A	V,40a;A	V,f;AA$1,V;A	V,28a;Q	a3;a1:A	d,80(E)
c
a2:D-1(S),O;D	1(N),J;D	1(X),F;A	H,N;A	f,S
A	l6+32(FP),M
A	d,V;A	44a,d;A	40a,f;B	G,X;A	F,H
A	l3+20(FP),G
a3:D	8(N),F;B(F)(X*1),F;T$-8,d;B	F,(X)(d*1);A	N,d;B(X)(d*1),F;A	f,f;B	F,(X)(f*1);B	64(E),X;C	M,f;k	X,f;z	a6;B	56(E),X;v$4,f;B(X)(f*1),F;B	8(X)(f*1),X;B	Ty2(SB),f;k	F,f;U	a5;B	d,48a;A	O,24a;A	H,32a;A	J,36a;B(X),S;A	N,J;A	J,H;A	G,O;B	X,F;P	S
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),G;A	36a,N;A	N,S;R(S)(G*1),S;B	48a,M;R(G)(M*1),V;W	S,V;A	32a,X;A	X,d;AB	R11B,(G)(d*1);A	28a,d;D	7(d),f;B(f)(G*1),f
A	l4+24(FP),H
D	7(H),F;B	f,(G)(F*1);A	d,f;B(f)(G*1),f;B	f,(G)(M*1);D	15(H),M
A	l5+28(FP),f
K	f,f;l	V,S;AB	R9B,(G)(M*1);A	24a,S;I	S,$1;U	a2;A	44a,d;Q	a1;a4:
c
a5:B	F,E;B	f,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:Q	a7

TEXT ·Fn22844(SB),$120-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),S;D-16(S),F;B	32(E),X;A	F,80(E);K	G,G;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	S,84a;D	108(J),F;A	F,108a;A(F)(X*1),d;I	G,$1073741824;A$1073741824,f;A	G,N;BA	f,N;Q	a2;a0:A	S,80(E);A$1,E
A E,r0+24(FP)
c
a1:B	F,G;A	96a,F;T	J,F;A	F,O;A	92a,F;T	J,F
A	l0+8(FP),J
A	84a,S;A	O,H;A	d,N;A	F,O;A	X,d;B	G,X;A	f,G;a2:A	O,92a;A	H,96a;A	G,88a;A	N,100a;D-4(S),F;A	F,104a;A	d,(X)(F*1);D	116(J),F;A(F)(X*1),F;D	80(J),d;R(X)(d*1),M;D	48(J),d;A(d)(X*1),V;D	32(J),N;T$-4,S;AD$1,M;s$1,M;A	O,J;A	G,O;A	F,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;P ·gcasmFwdFn22759(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),F;A	104a,X;A(X)(F*1),X;A	108a,d;A	X,(F)(d*1);A	88a,f;A	100a,d;t	d,f;I	d,f;A	d,J;BF	f,d;K	f,f;U	a1;A	84a,S;Q	a0;a3:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn22962(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;B	32(E),O;I	G,$65536;AK	a0;P Hp4(SB);Q	ab;a0:D-32(N),G;A	G,80(E);K	J,J;Z	a1
B	E,m+0(FP)
A	J,l0+8(FP)
D	8(J),G;A(G)(O*1),G;K	G,G;Z	a2;A$12,H;Q	aa;a1:T$32,80(E)
c
a2:B	·_consts+1392(SB),G;A(G)(O*1),G;K	G,G;Z	a3;B	·_consts+1408(SB),G;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a8;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty6(SB),G;k	N,G;U	a7;B(F),H;r$-16;P	H;r$16
B	m+0(FP),H
I	40(H),$0;U	a4;B	32(H),O;B	·_consts+1416(SB),G;t	E,(O)(G*1);B	·_consts+1424(SB),G;AM(O)(G*1);B	H,E
A	l0+8(FP),J
a3:n	·_consts+1400(SB),O;C(O),G;B	64(E),O;k	O,G;z	a6;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty7(SB),G;k	N,G;U	a5;B(F),H;r$-16;P	H;r$16
B	m+0(FP),H
I	40(H),$0;U	a4;B	H,E;Q	a1;a4:
c
a5:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:D	4(O),H
A	l0+8(FP),J
B	G,O;aa:A	H,44a;T	J,H;A	H,H;A(O)(H*1),J;B E,(g);A J,8a;P ·Fn22962(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),G;A	44a,O;I	O,$508;U	a9
A	l0+8(FP),J
B	G,O;Q	a2;ab:Q	ab

TEXT ·Fn23007(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);B E,(g);A J,8a;P ·gcasmFwdFn23274(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a5;B	32(H),F;K	E,E;U	a0
A	l1+12(FP),G
A	G,G;A$0,(F)(G*1);Q	a4;a0:I	E,$16;U	a1
A	l1+12(FP),H
A	H,H;A$1,(F)(H*1);Q	a2;a1:
A E,r0+16(FP)
c
a2:W	E,E;Q	a1;a3:B	32(F),G;B	F,H;B	G,F;a4:
A	l0+8(FP),J
D	116(J),G;A(G)(F*1),G;D	8(G),O;R(O)(F*1),O;K	O,O;U	a2;D	56(G),O;D	26(G),N;q(N)(F*1),N;T$64,G;D	70(J),S;q(S)(F*1),S;T	S,S;T(F)(G*1),S;A	S,G;R(F)(G*1),G;u	S;R(S)(F*1),S;AC$8,G;AA	S,G;s	N,G;T(F)(O*1),G;A	G,G;A(F)(G*1),F;A	F,G;AS$16,F;W	G,F;s$-16711936,F;AD$8,F;AS$24,G;W	G,F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn23290(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;Z	a3;Q	a1;a5:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn23102(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
AH	AL,(E);K	O,O;Z	a1;K	N,N;Z	a0;I	G,H;A	G,F;Ac	H,G;K	G,G;AV	a3;B	32(E),J;u	G;Q	a5;a0:A$1,E
A E,r0+32(FP)
c
a1:K	N,N;A$0,F;A$-1,J;l	J,F;a2:t	G,H;K	F,F;l	F,H;A	H,E
A E,r0+32(FP)
c
a3:t	F,H;A	H,E
A E,r0+32(FP)
c
a4:u	O;u	N;a5:A	O,S;R(S)(J*1),S;K	S,S;Z	a6;B	·_consts+1432(SB),M;T	M,S;R(S)(J*1),S;A	N,V;R(J)(V*1),V;T	V,M;R(J)(M*1),M;I	M,S;U	a7;AM	G;I	G,$1;AJ	a4;Q	a3;a6:A	N,G;R(J)(G*1),G;B	·_consts+1432(SB),O;T	O,G;R(J)(G*1),M;W	S,S;a7:t	M,S;A	F,G;A	S,F;Q	a2

TEXT ·Fn23117(SB),$0-20
L
B m+0(FP),E
B l0+8(FP),J
AH	AL,(E);k	J,$8;AI	a1;k	J,$256;AI	a0;A$40,H;Q	a9;a0:A$40,H;Q	a7;a1:k	J,$2;AI	a2;A$40,H;Q	a5;a2:W	E,E;a3:AO	E,E
A E,r0+16(FP)
c
a4:B	F,J;a5:AT(J)(J*1),F;T$-10,H;k	J,$4;AI	a4;a6:B	32(E),J;s$7,F;B	·_consts+1440(SB),G;D(G)(F*2),F;A	F,F;q(J)(F*1),F;D(H)(F*1),E;D-10(E),E;Q	a3;a7:k	J,$16;y	a8;B	J,F;Q	a6;a8:B	J,F;Af$1,J;T$10,H;k	F,$31;AJ	a8;B	J,F;Q	a6;a9:B	J,F;Af$4,J;T$40,H;k	F,$4095;AJ	a9;Q	a7

TEXT ·Fn23162(SB),$56-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	80(E),G;D-16(G),N;A	N,80(E);D	4(J),S;A(S)(F*1),S;I	H,$36;Z	a2;I	H,$12;Z	a0;A$12,H;Q	a6;a0:
B	E,m+0(FP)
A	O,l2+16(FP)
A	G,44a;D	24(S),O;A(O)(F*1),O;A	S,S;B(F)(S*1),S;T$-8,G;B	S,(F)(G*1);A	N,G;A	O,(F)(G*1);A$9531655,J;A	N,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn22877(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),H
A	l2+16(FP),J
A	J,J;A	E,(H)(J*1);B	F,E;A	44a,G;Q	a5;a1:W	E,E
A E,r0+24(FP)
c
a2:A	O,H;B(F)(H*1),J;A	S,O;B(F)(O*1),O;k	O,J;AV	a4;AZ	J,J;Aa	a3;B	O,J;Q	a4;a3:D	16(S),J;B(J)(F*1),O;B	O,J;a4:D	16(S),O;B	J,(F)(O*1);B	J,(F)(H*1);a5:W	H,H;a6:A	G,80(E);A	H,E
A E,r0+24(FP)
c

TEXT ·Fn23528(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),F;A	96(E),G;A	F,O;t	G,F;B	32(E),G;I	F,$65536;Aa	a0;D-32(O),F;A	F,80(E);K	H,H;Z	a2;A	H,F;A(F)(G*1),O;K	O,O;AV	a2
B	E,m+0(FP)
A	J,l0+8(FP)
B	F,64a;D	52(H),O;W	H,H;Q	a4;a0:P Hp4(SB);a1:AN	E,E;Q	a1;a2:T$32,80(E)
c
a3:T$48,O;A	N,H;a4:D-28(O),N;A	N,N;A(G)(N*1),S;K	S,S;AK	a9;D	44(J),S;A(S)(G*1),M;D	1(M),V;A	V,(G)(S*1);A	M,(G)(N*1);D-31(O),N;A	N,N;R(G)(N*1),N;AE$2,N;y	a9;A	O,N;A(G)(N*1),N;A(G)(N*1),N;T$24,N;A	80(E),M;A	96(E),V;A	M,X;t	V,M;A(G)(N*1),N;I	M,$65536;Aa	aa;D-32(X),M;A	M,80(E);K	N,N;Z	a8;A	N,M;A(G)(M*1),V;K	V,V;AV	a8;A	O,48a;A	S,52a;B	M,56a;A	H,40a;T$52,N;W	V,V;Q	a6;a5:T$48,N;a6:D-28(N),X;A	X,X;A(G)(X*1),d;K	d,d;AK	a7;A(G)(S*1),d;D	1(d),f;A	f,(G)(S*1);A	d,(G)(X*1);D-31(N),X;A	X,X;R(G)(X*1),X;AE$2,X;y	a7;A	N,44a;A	V,36a;A	N,F;A(G)(F*1),F;A(F)(G*1),F;T$24,F;A(G)(F*1),H;B E,(g);A J,8a;A H,12a;P ·Fn23528(SB)
B	m+0(FP),E
B	32(E),G;A	40a,H;B	64a,F
A	l0+8(FP),J
A	48a,O;A	44a,N;A	52a,S;B	56a,M;A	36a,V;a7:u	V;A(G)(M*1),X;I	X,V;AQ	a5;a8:T$32,80(E);a9:D	1(H),N;A(G)(F*1),S;I	S,N;AQ	a3;Q	a2;aa:P Hp4(SB);ab:AN	E,E;Q	ab

TEXT ·Fn23680(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),F;A	H,G;t	F,H;B	32(E),F;I	H,$65536;Aa	a0;D-32(G),H;A	H,80(E);K	J,J;Z	a2;A	J,H;A(H)(F*1),H;K	H,H;AV	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,40a;W	G,G;Q	a3;a0:P Hp4(SB);a1:AN	E,E;Q	a1;a2:T$32,80(E)
c
a3:A	G,O;AC$4,G;D(J)(G*1),G;D	8(G),G;Q	a5;a4:T$12,G;a5:A	G,G;A(F)(G*1),G;D	4(G),N;AA$-2147483648,(F)(N*1);A	G,N;R(F)(N*1),N;I	N,$173;Z	a4;I	N,$139;U	a6;T$20,G;A(F)(G*1),G;T$20,G;A	80(E),N;A	96(E),S;A	N,M;t	S,N;A(F)(G*1),G;I	N,$65536;Aa	a7;D-32(M),N;A	N,80(E);K	G,G;Z	ad;A	G,N;A(F)(N*1),N;K	N,N;AV	ad;A	O,52a;A	G,44a;A	N,36a;W	S,S;Q	a9;a6:D	1(O),G;I	H,G;U	a3;Q	a2;a7:P Hp4(SB);a8:AN	E,E;Q	a8;a9:A	S,M;AC$4,S;D(S)(G*1),S;D	8(S),S;Q	ab;aa:T$12,S;ab:A	S,S;A(F)(S*1),S;D	4(S),V;AA$-2147483648,(F)(V*1);A	S,V;R(F)(V*1),V;I	V,$173;Z	aa;I	V,$139;U	ac;A	M,48a;D	20(S),H;A(F)(H*1),H;T$20,H;A(F)(H*1),J;B E,(g);A J,8a;P ·Fn23680(SB)
B	m+0(FP),E
B	32(E),F;A	40a,H
A	l0+8(FP),J
A	44a,G;A	52a,O;A	36a,N;A	48a,M;ac:D	1(M),S;I	N,S;U	a9;ad:T$32,80(E);Q	a6

TEXT ·Fn23704(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	24(J),N;A(N)(F*1),N;A	N,S;A(S)(F*1),M;K	M,M;AV	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
B	S,72a;T$8,N;W	G,G;Q	a4;a0:D	5(H),G;R(F)(G*1),G;AE$4,G;AI	a1;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn23461(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2
A E,r0+16(FP)
c
a1:D	20(J),H;AG$0,(F)(H*1);A$2,E
A E,r0+16(FP)
c
a2:W	E,E
A E,r0+16(FP)
c
a3:A	68a,V;T$16,V;B	F,E
A	l1+12(FP),H
B	N,F;A	V,N;A	S,G;a4:A	N,68a;A	G,64a;A	N,N;A(F)(N*1),O;A	O,60a;W	J,J;A$-1,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn23652(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),N;I	E,$1;AJ	a7
A	l0+8(FP),G
A	G,G;A(G)(N*1),J;A	J,56a;B	F,E;A	60a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn23081(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),N;K	E,E;Z	a5;A	E,S;Q	a6;a5:A	56a,S;A	S,S;A(S)(N*1),S;T$8,S;A(S)(N*1),S;K	S,S;Z	a9;a6:T$12,S;A(S)(N*1),S;I	S,$15583;Z	a8;a7:A	64a,S;u	S;B	72a,M;A(N)(M*1),V;I	V,S;AQ	a3;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
B	N,F;Q	a0;a8:A$1,E
A E,r0+16(FP)
c
a9:A$1,E
A E,r0+16(FP)
c

TEXT ·Fn23847(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),H;A	O,F;B	F,64a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn23035(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a5;D-3(E),G;I	G,$-2;AI	a8;B	32(H),G;B	64a,O;A(O)(G*1),J;D	16(J),O;q(G)(O*1),O;AE$3,O;y	a0;A	J,O;AF(G)(O*1),X1;Q	a3;a0:K$36,O;Z	a1;A	J,O;B(G)(O*1),O;BE	X1,X1;CVTSQ2SD	O,X1;Q	a3;a1:K$18,O;U	a2;BE	X1,X1;Q	a3;a2:B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn22865(SB);AF 16a,X0
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;B	E,H;Ar	X0,X1;a3:
A	l0+8(FP),O
D	4(O),N;A(N)(G*1),N;T$8,N;n	N,G;C(G),G;B	64(H),N;k	N,G;z	aa;B	56(H),N;v$4,G;B(N)(G*1),E;B	8(N)(G*1),F;B	Ty12(SB),J;k	E,J;U	a9;B(F),J;B	H,E;Ar	X1,X0;r$-24;P	J;r$24
B	m+0(FP),E
B	32(E),H
A	l0+8(FP),J
A	J,J;A(J)(H*1),J;D	17(J),G;R(H)(G*1),G;K$144,G;U	a4;D	16(J),E;AG$1,(H)(E*1);Q	a7;a4:AF	X0,56a;A	J,52a;B E,(g);A J,8a;P ·gcasmFwdFn22918(SB)
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:
c
a6:B	32(H),H;A	52a,J;AF	56a,X0;a7:Al	X0,X0;U	a8;JPS	a8;D	16(J),E;AG$8,(H)(E*1);A	J,E;AF	X0,(H)(E*1);a8:
c
a9:B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);AN	E,E

TEXT ·Fn23852(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),H;A	O,F;B	F,48a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn23035(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a7;D-3(E),F;I	F,$-2;AI	a9;B	32(H),F;B	48a,G;A(G)(F*1),J;D	16(J),G;q(F)(G*1),G;AE$3,G;y	a0;A	J,G;AF(F)(G*1),X0;Q	a3;a0:K$36,G;Z	a1;A	J,G;B(F)(G*1),G;BE	X0,X0;CVTSQ2SD	G,X0;Q	a3;a1:K$18,G;U	a2;BE	X0,X0;Q	a3;a2:B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn22865(SB);AF 16a,X0
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F;B	E,H;a3:BE	X1,X1;Al	X0,X1;z	a4;B$-1,G;Q	a5;a4:Al	X1,X0;BD	SIB;R	SIB,G;a5:
A	l0+8(FP),O
A	O,O;A(F)(O*1),J;D	17(J),O;R(F)(O*1),O;K$144,O;U	a6;D	16(J),E;AG$4,(F)(E*1);A	J,E;B	G,(F)(E*1);Q	a9;a6:B	H,E;B	G,H;B E,(g);A J,8a;B H,16a;P ·gcasmFwdFn22916(SB)
B	m+0(FP),F
I	40(F),$0;Z	a8;a7:
c
a8:
c
a9:
c

TEXT ·Fn23925(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	O,F;n	32(E),F;A(F),H;A$1,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn23915(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;Z	a6;A	E,76a;B	32(F),G
A	l2+16(FP),N
T$4,N;A(N)(G*1),H;B	F,E
A	l0+8(FP),J
W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn23915(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;Z	a4;A	E,72a;A	76a,J;W	H,H;A	E,O;A	H,G;A	H,N;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn23926(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;Z	a2;I	E,$3;Z	a1;B	32(F),S;I	E,$4;U	a0
A	l0+8(FP),M
D	20(M),V;A$1,(S)(V*1);A	M,M;A(M)(S*1),J;B	F,E;A$8693949,H;B$-1,O;A$1,G;A$-1,N;B E,(g);A J,8a;A H,12a;B O,16a;A G,24a;A N,28a;P ·gcasmFwdFn22917(SB);C 32a,E
B	m+0(FP),E
I	40(E),$0;U	a5;Q	a3;a0:
A	l0+8(FP),M
D	20(M),V;A$1,(S)(V*1);A	M,M;A(M)(S*1),J;B	F,E;A$9243949,H;B$-1,O;A$1,G;A$-1,N;B E,(g);A J,8a;A H,12a;B O,16a;A G,24a;A N,28a;P ·gcasmFwdFn22917(SB);C 32a,E
B	m+0(FP),E
I	40(E),$0;U	a5;Q	a3;a1:B	F,E
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn22993(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;Q	a3;a2:B	F,E
A	l0+8(FP),J
A	76a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn23916(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;a3:A	72a,J;B E,(g);A J,8a;P ·gcasmFwdFn23411(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	E,F;a4:B	F,E;A	76a,J;B E,(g);A J,8a;P ·gcasmFwdFn23411(SB)
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:
c
a6:
c

TEXT ·Fn23954(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;K	O,O;U	a0;A	J,G;A(F)(G*1),G;D	16(G),O;A(O)(F*1),O;D	4(G),N;A(F)(N*1),N;I	N,O;AI	a0;D	28(H),E;D	20(G),O;A	O,(F)(E*1);D	44(G),E;A(F)(E*1),G;D	28(G),O;A	H,(F)(O*1);D	24(H),O;A	G,(F)(O*1);T$44,J;u(F)(J*1);A	H,(F)(E*1)
c
a0:
B	E,m+0(FP)
D	20(H),G;A(G)(F*1),G;D	56(G),O;D	8(H),N;D	52(G),S;A(S)(F*1),S;A(O)(F*1),O;A(N)(F*1),N;K	S,S;U	a1
A	H,l1+12(FP)
B	F,48a;A	G,44a;A	O,40a;A	N,36a;A	S,32a;P ·gcasmH259(SB);A	32a,E;K	E,E
A	l1+12(FP),H
B	48a,F;A	44a,G;A	40a,O;A	36a,N;A	E,S
B	m+0(FP),E
a1:Z	a5;B	E,J;A	N,E;B	F,N;W	F,F;DIVL	S;D(O)(F*4),F;Q	a3;a2:A	S,F;a3:A	F,F;A(F)(N*1),O;D	16(O),S;I	H,O;U	a2;A	S,O;A(O)(N*1),O;A	O,(N)(F*1);D	48(G),F;AM(N)(F*1);B	J,E;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn23955(SB)
B	m+0(FP),H
I	40(H),$0;Z	a4
c
a4:
c
a5:P	Tdiv(SB);AN	E,E

TEXT ·Fn23986(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
D	12(J),H;n	32(E),H;A(H),H;A	H,52a;B E,(g);A J,8a;P ·gcasmFwdFn23987(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),F;K	E,E;Z	a0;W	H,H;Q	a6;a0:A	52a,J;T$16,J;A(J)(F*1),F;A	F,48a;B	H,E;B E,(g);P ·gcasmFwdFn22857(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a2;K	E,E;Z	a1;B	32(H),F;W	H,H;A$7,E;Q	a6;a1:A	48a,F;AC$2,F;A	F,68a;T$120,F;A	F,56a;A	F,J;B	H,E;B E,(g);B J,8a;P ·gcasmFwdFn22859(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:B	32(H),F;K	E,E;U	a4;W	H,H;A$7,E;Q	a6;a4:
A	l0+8(FP),G
T$24,G;A(G)(F*1),G;A	68a,N;I	N,$-120;Z	a5;A	E,64a;B	F,72a;A	G,60a;A	E,J;A	56a,O;B	H,E;W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB);A	64a,E;B	72a,F;A	60a,G;a5:D	8(E),H;D	120(E),J;A	J,(F)(H*1);D	52(G),H;A(H)(F*1),J;A	E,(F)(H*1);D	4(E),H;A	J,(F)(H*1);D	32(G),H;B(F)(H*1),J;INCQ	J;B	J,(F)(H*1);D	16(E),H;B	J,(F)(H*1);A	E,H;W	E,E;a6:
A	l1+12(FP),J
A	J,J;A	H,(F)(J*1)
A E,r0+16(FP)
c

TEXT ·Fn24039(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),H;D	24(J),F;A(F)(H*1),F;T$40,F;A(F)(H*1),F;K	F,F;Z	a0;Q	a2;a0:W	E,E;a1:
A E,r0+32(FP)
c
a2:D	4(F),J;A(J)(H*1),J;K	O,O;U	a3;K	J,J;U	a7;Q	a8;a3:K	J,J;Z	a7;A	O,E;Q	a5;a4:u	J;u	O;a5:A	O,S;R(S)(H*1),S;A	J,M;R(M)(H*1),M;I	M,S;U	a6;K	S,S;U	a4;Q	a8;a6:B	·_consts+1432(SB),V;T	V,S;R(S)(H*1),S;T	V,M;R(M)(H*1),M;I	M,S;Z	a4;A	E,O;a7:T$20,F;A(F)(H*1),F;K	F,F;U	a2;Q	a9;a8:A	G,J;A$15698,(H)(J*1);A	N,J;A	F,(H)(J*1);A$1,E;Q	a1;a9:W	E,E;Q	a1

TEXT ·Fn24101(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	80(E),G;A	G,64a;D-16(G),O;A	O,80(E);D	56(H),O;A(O)(F*1),N;K	N,N;AV	am;D	12(H),S;A(S)(F*1),M;D-1(N),V;D	64(H),X;D	24(H),d;D	44(J),f;A(F)(M*1),M;A	V,(F)(O*1);A(X)(F*1),O;D(O)(N*4),O;D-4(O),O;A	O,O;n	F,O;C(O),O;B	O,(F)(d*1);A	80(E),O;D-16(O),N;A	N,80(E);A(f)(F*1),N;K	N,N;U	ab;A	J,N;A(F)(N*1),N;T$68,N;A(F)(N*1),N;A(d)(F*1),V;I	N,$1;U	a4;D	100(H),N;AB$0,(F)(N*1);D	96(H),X;A$1,(F)(X*1);D	52(H),f;A(f)(F*1),f;A(S)(F*1),S;D	8(S),G;A(G)(F*1),G;I	G,f;Ac	f,G;I	V,G;Aa	a0;A	64a,G;A	V,N;Q	aa;a0:A	S,S;A(S)(F*1),S;D(S)(V*1),f;A	f,f;R(F)(f*1),f;K	f,f;Z	a1;A	64a,G;A	V,N;Q	aa;a1:AB$1,(F)(N*1);D	1(V),N;I	G,N;AV	a2;D(S)(V*1),G;D	1(G),G;A	G,G;R(G)(F*1),G;K	G,G;Z	a3;a2:A$0,(F)(X*1);A	64a,G;Q	aa;a3:A$1,(F)(X*1);T$2,V;A	64a,G;A	V,N;Q	aa;a4:A(S)(F*1),N;A(F)(N*1),N;D(N)(V*1),S;A	S,X;n	F,X;w(X),X;R	R12B,f;K	X,X;Aa	a5;D	1(V),N;Q	a9;a5:A	S,48a;D(N)(V*1),X;D	1(X),X;A	X,X;n	F,X;w(X),X;R	R12B,S;K	X,X;Aa	a6;AC$7,f;s$16256,f;AA	f,S;A$2,N;Q	a8;a6:D(N)(V*1),N;D	2(N),N;A	N,N;n	F,N;w(N),N;K	N,N;Aa	a7;AC$7,S;s$16256,S;AC$14,f;s$2080768,f;AA	f,S;AA	N,S;A$3,N;Q	a8;a7:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	M,60a;A	d,68a;A	O,56a;A	V,52a;D-8(O),H;A	48a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn24086(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	56a,O;D-8(O),N;A(G)(N*1),S;s$2147483647,S
A	l1+12(FP),H
A	l0+8(FP),J
A	60a,M;A	52a,V;A	68a,d;A	E,N;B	F,E;B	G,F;A	64a,G;a8:T	V,N;A	S,f;a9:D	96(H),S;A	f,V;AD$1,f;A	f,(F)(S*1);s$1,V;D	100(H),S;AB	R11B,(F)(S*1);aa:C	N,N;B	N,(F)(d*1);ab:A	O,80(E);A	J,J;A(F)(J*1),J;T$68,J;A(F)(J*1),J;A(F)(d*1),O;I	J,$1;Z	ac;D	96(H),J;A(F)(J*1),J;T	J,O;ac:D(O)(M*1),J;A	J,J;n	F,J;w(J),J;D-8(G),N;K	J,J;Aa	ad;A	N,O;A	J,J;R	BL,J;B	J,(F)(O*1);Q	al;ad:D(O)(M*1),S;D	1(S),S;A	S,S;n	F,S;w(S),S;R	BL,J;R	R9B,V;K	S,S;Aa	ae;A	N,O;AC$7,J;s$16256,J;AA	J,V;A	V,J;B	J,(F)(O*1);Q	al;ae:D(O)(M*1),S;D	2(S),S;A	S,S;n	F,S;w(S),S;A	S,X;s$127,S;AC$14,J;AA	S,J;s$2080895,J;K	X,X;Aa	af;A	N,O;AC$7,V;s$16256,V;AA	J,V;A	V,J;B	J,(F)(O*1);Q	al;af:D(O)(M*1),S;D	3(S),S;A	S,S;n	F,S;w(S),S;AC$14,V;A	S,X;s$127,S;AA	V,S;s$2080895,S;K	X,X;Aa	ag;A	N,O;AC$7,J;AA	J,S;A	S,J;B	J,(F)(O*1);Q	al;ag:D(O)(M*1),V;D	4(V),V;A	V,V;R(F)(V*1),V;A	J,X;AC$14,J;w	R11B,d;AA	J,V;K	d,d;Aa	ah;A	N,J;AC$7,S;AA	S,V;AD$18,X;v$32,X;A	V,O;As	X,O;B	O,(F)(J*1);Q	al;ah:A	S,44a;D(O)(M*1),J;D	5(J),J;A	J,J;n	F,J;w(J),J;R	BL,f;AC$14,S;AC$7,X;AA	S,f;A	44a,S;AA	X,S;K	J,J;Aa	ai;A	N,J;AC$7,V;s$266354560,V;AA	f,V;AD$18,S;v$32,S;A	V,O;As	S,O;B	O,(F)(J*1);Q	al;ai:D(O)(M*1),J;D	6(J),J;A	J,J;n	F,J;w(J),J;R	BL,X;AC$14,V;AA	X,V;K	J,J;Aa	aj;A	N,J;s$-266354561,V;AC$7,f;s$266354560,f;AA	f,V;AD$11,S;v$32,S;A	V,O;As	O,S;B	S,(F)(J*1);Q	al;aj:D(O)(M*1),J;D	7(J),J;A	J,J;n	F,J;w(J),J;R	BL,X;AC$14,f;AA	X,f;s$2080895,V;K	J,J;Aa	ak;A	N,J;s$-266354561,f;AC$7,V;AA	V,f;AD$4,S;v$32,S;A	f,O;As	O,S;B	S,(F)(J*1);Q	al;ak:D(O)(M*1),J;D	8(J),J;A	J,J;R(J)(F*1),J;A	N,O;AC$8,f;s$532709120,f;AC$15,V;AA	J,V;AA	V,f;AD$3,d;s$15,d;AC$4,S;AA	d,S;A	f,J;A	S,N;v$32,N;As	J,N;B	N,(F)(O*1);al:D-8(G),J;T$88,H;B(F)(H*1),O;Au(F)(J*1),O;B	O,(F)(H*1);Q	an;am:B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn24089(SB)
B	m+0(FP),F
I	40(F),$0;U	ao;B	F,E;A	64a,G;an:A	G,80(E)
c
ao:
c

TEXT ·Fn24233(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;D	6(J),G;R(G)(F*1),O;K	O,O;Z	a3;AB$0,(F)(G*1);D	36(J),G;A(G)(F*1),H;K	H,H;Z	a3;A	H,44a;A	H,G;D	136(H),O;B(F)(O*1),O;A(G)(F*1),F;A	F,40a;AZ	O,O;AV	a0;A	F,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn22910(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A	44a,H;a0:A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn22911(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;B	32(H),F;A	44a,G;D	36(G),O;A$0,(F)(O*1);D	151(G),O;AB$1,(F)(O*1);D	40(G),O;B$0,(F)(O*1);D	148(G),O;AG$-254,(F)(O*1);D	28(G),O;B$-4294967295,N;B	N,(F)(O*1);D	64(G),O;B$0,(F)(O*1);T$48,G;A$0,(F)(G*1);K	E,E;U	a1;A	40a,J;D	87(J),G;R(G)(F*1),F;K	F,F;U	a2;B	H,E
A	l0+8(FP),J
Q	a3;a1:A	40a,J;a2:A	E,F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn22912(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
a3:B E,(g);A J,8a;P ·gcasmFwdFn24234(SB)
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn24231(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4
A E,r0+16(FP)
c
a4:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn24347(SB),$0-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),E;D	4(J),F;AG$0,(E)(F*1);K	O,O;U	a0;K	H,H;Z	a2;T$20,H;A(E)(H*1),O;a0:D-16410(G),H;I	H,$-26;AI	a2;K	O,O;Z	a2;D	84(O),H;q(H)(E*1),N;K	N,N;Z	a1;D(N)(N*1),S;Q	a5;a1:W	S,S;Q	a3;a2:
c
a3:D(O)(S*2),S;D	86(S),S;A	S,S;AG	G,(E)(S*1);A	J,J;A	O,(E)(J*1);D	1(N),J;AG	J,(E)(H*1);AG	J,(E)(F*1);Q	a2;a4:T$-2,S;a5:D(O)(S*1),M;D	84(M),M;A	M,M;q(E)(M*1),M;I	G,M;Z	a2;I	S,$2;U	a4;I	N,$14;AJ	a2;A	N,S;Q	a3

TEXT ·Fn24438(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;W	F,F;Q	a2;a0:
c
a1:D	1(G),F;a2:A	F,G;AC$4,F;T	J,F;A	F,F;A(F)(H*1),F;K	F,F;Z	a4;A	G,52a;a3:D	4(F),G;D	12(F),O;A(O)(H*1),O;A	O,44a;A(G)(H*1),H;A	H,48a;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn24677(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;A	48a,O;D	44(O),N;B	·_consts+1448(SB),S;n	G,S;C(S),S;B	64(E),M;A(N)(G*1),J;k	M,S;z	af;B	56(E),G;v$4,S;B(S)(G*1),N;B	8(S)(G*1),F;B	Ty7(SB),G;k	N,G;U	ae;B(F),H;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;A	48a,O;D	40(O),N;B	·_consts+1448(SB),S;n	G,S;C(S),S;B	64(E),M;A(N)(G*1),J;k	M,S;z	ad;B	56(E),G;v$4,S;B(S)(G*1),N;B	8(S)(G*1),F;B	Ty7(SB),G;k	N,G;U	ac;B(F),H;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;A	48a,O;D	32(O),N;B	·_consts+1448(SB),S;n	G,S;C(S),S;B	64(E),M;A(N)(G*1),J;k	M,S;z	ab;B	56(E),G;v$4,S;B(S)(G*1),N;B	8(S)(G*1),F;B	Ty7(SB),G;k	N,G;U	aa;B(F),H;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;A	48a,O;D	36(O),N;B	·_consts+1448(SB),S;n	G,S;C(S),S;B	64(E),M;A(N)(G*1),J;k	M,S;z	a9;B	56(E),G;v$4,S;B(S)(G*1),N;B	8(S)(G*1),F;B	Ty7(SB),G;k	N,G;U	a8;B(F),H;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;n	·_consts+1448(SB),G;C(G),G;B	64(E),O;k	O,G;z	a7;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty7(SB),J;k	N,J;U	a6;B(F),H;A	48a,J;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),H;A	44a,F;K	F,F;U	a3
A	l0+8(FP),J
A	52a,G;a4:I	G,$62;U	a1;D	1016(J),E;A$0,(H)(E*1);Q	a0;a5:
c
a6:B	N,E;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);af:P	Tbnd(SB);AN	E,E

TEXT ·Fn24460(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	a9;a0:
B	E,m+0(FP)
B	32(E),G;D-32(S),N;A	N,80(E);D	17(J),N;R(G)(N*1),N;AE$0,N;y	a2;D	4(J),N;A(N)(G*1),J;K	J,J;U	a1;W	H,H;Q	a5;a1:A	J,N;A(N)(G*1),N;T$24,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	a8;B	56(E),N;v$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty5(SB),G;k	S,G;U	a7;B(F),G;r$-40;P	G;r$40
B	m+0(FP),G
I	40(G),$0;U	a6;A	E,H;B	G,E;Q	a5;a2:
A	H,l1+12(FP)
A	O,l2+16(FP)
D	8(J),F;A(G)(F*1),F;A(F)(G*1),F;A	F,76a;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn24334(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	76a,S;K	S,S;Z	a4;B	32(F),M;T$120,S;A(M)(S*1),S;I	S,$1;U	a3
A	l1+12(FP),J
A	l2+16(FP),H
A	E,O;A$2,G;A$1,N;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn24996(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	E,H;B	F,E;Q	a5;a3:
A	l1+12(FP),J
A	l2+16(FP),H
A	E,O;A$1,G;A$2,N;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn24996(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	E,H;B	F,E;Q	a5;a4:
A	l1+12(FP),J
A	l2+16(FP),H
A	E,O;A$2,G;A$1,N;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn24996(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	E,H;B	F,E;a5:T$32,80(E);A	H,E
A E,r0+24(FP)
c
a6:W	E,E
A E,r0+24(FP)
c
a7:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:Q	a9

TEXT ·Fn24461(SB),$40-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
A	80(E),S;A	96(E),M;A	S,V;t	M,S;I	S,$65536;AK	a0;P Hp4(SB);Q	aa;a0:B	32(E),S;D-32(V),M;A	M,80(E);D	8(J),M;A(M)(S*1),M;K	M,M;Z	a1;A	M,M;A(M)(S*1),M;Q	a2;a1:W	M,M;a2:I	O,$11;U	a3;K	M,M;Z	a4;A	M,M;A(M)(S*1),M;K	M,M;Z	a4;D	20(M),H;q(S)(H*1),H;A	G,F;A	H,(S)(F*1);D	4(M),H;A(H)(S*1),H;A	N,F;A	H,(S)(F*1);W	H,H;Q	a6;a3:I	O,$15;U	a4;A	N,H;A$0,(S)(H*1);W	H,H;Q	a6;a4:D	4(J),M;A(M)(S*1),J;K	J,J;U	a5;A$48,H;Q	a6;a5:A	J,M;A(M)(S*1),M;T$52,M;n	M,S;C(S),S;B	64(E),M;k	M,S;z	a9;B	56(E),M;v$4,S;B(M)(S*1),V;B	8(M)(S*1),F;B	Ty13(SB),S;k	V,S;U	a8
B	E,m+0(FP)
B(F),S;P	S
B	m+0(FP),S
I	40(S),$0;U	a7;A	E,H;B	S,E;a6:T$32,80(E);A	H,E
A E,r0+32(FP)
c
a7:W	E,E
A E,r0+32(FP)
c
a8:B	V,E;B	S,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:AN	E,E;Q	aa

TEXT ·Fn24518(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	4(J),G;A	G,G;A(G)(F*1),G;K	G,G;Z	a0
B	E,m+0(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
Q	a2;a0:
c
a1:A	S,G;a2:D	4(G),N;A(N)(F*1),N;D	12(G),S;A(S)(F*1),S;D	8(N),M;A(F)(M*1),M;I	M,O;U	ah;D	20(H),M;q(M)(F*1),M;D	4(N),V;q(V)(F*1),V;I	V,M;U	ah;A	G,56a;A	N,52a;A	S,68a;T$4,H;A(H)(F*1),J;A	J,64a;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;A	E,48a;A	52a,H;A	H,H
B	m+0(FP),E
n	32(E),H;A(H),J;A	J,60a;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	48a,G;K	G,G;Z	a3;A	64a,O;D(O)(G*1),N;D-1(N),N;A	N,N;R(N)(F*1),N;I	N,$46;AR	R8B;R	R8B,N;t	N,G;Q	a4;a3:A	64a,O;W	G,G;a4:I	E,G;Z	a5;B	H,E
A	l1+12(FP),H
A	l2+16(FP),O
A	68a,S;Q	ah;a5:K	O,O;U	a6;A	60a,G;Q	a7;a6:A	60a,G;K	G,G;U	a8;a7:AA	G,O;K	O,O;AR	SIB;R	SIB,G;K	E,E;AP	DIB;R	DIB,O;s	O,G;Q	af;a8:A	O,N;R(N)(F*1),N;K	E,E;Z	ac;K	N,N;Z	ac;u	O;Q	aa;a9:u	O;A	S,E;aa:B	·_consts+1456(SB),S;T	S,N;R(N)(F*1),N;A	G,M;R(M)(F*1),M;T	M,S;R(S)(F*1),S;I	S,N;U	ae;A	O,N;R(N)(F*1),N;u	G;D-1(E),S;K	N,N;Z	ab;I	E,$1;U	a9;A	S,E;Q	ac;ab:A	S,E;ac:K	E,E;U	ad;A$1,G;Q	af;ad:B	·_consts+1456(SB),O;T	O,N;R(N)(F*1),N;A	G,S;R(S)(F*1),S;T	S,O;R(O)(F*1),O;I	O,N;AR	DIB;R	DIB,G;Q	af;ae:W	G,G;af:K	G,G;U	ag;B	H,E
A	l1+12(FP),H
A	l2+16(FP),O
A	68a,S;Q	ah;ag:B	H,E;A	56a,J;B E,(g);A J,8a;P ·gcasmFwdFn24677(SB)
B	m+0(FP),E
I	40(E),$0;U	ai;B	32(E),G;n	·_consts+1448(SB),G;C(G),G;B	64(E),O;k	O,G;z	ak;B	56(E),O;v$4,G;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty7(SB),J;k	N,J;U	aj;B(F),H;A	52a,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	ai;B	32(E),F
A	l1+12(FP),H
A	l2+16(FP),O
A	68a,S;ah:K	S,S;U	a1;Q	a0;ai:
c
aj:B	N,E;B	Ty1(SB),H;P	Tsig(SB);ak:P	Tbnd(SB);AN	E,E

TEXT ·Fn24561(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
A	80(E),S;A	96(E),M;A	S,V;t	M,S;I	S,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
D-32(V),S;B	32(E),M;A	S,80(E);K$1,O;A$0,S;l	N,S;K	S,S;U	a2;D	4(H),S;A(S)(M*1),H;K	H,H;U	a1;A$23,H;Q	a7;a1:A	H,S;A(S)(M*1),S;T$16,S;n	M,S;C(S),S;B	64(E),M;k	M,S;z	a9;B	56(E),M;v$4,S;B(M)(S*1),V;B	8(M)(S*1),F;B	Ty13(SB),S;k	V,S;U	a8;B(F),S;r$-32;P	S;r$32
B	m+0(FP),S
I	40(S),$0;U	a4;A	E,H;B	S,E;Q	a7;a2:D	16(H),F;A(F)(M*1),S;K	S,S;Z	a6;I	S,$4;U	a3;B	·_consts+1464(SB),F;T	H,F;A	N,(M)(F*1);B	·_consts+1472(SB),F;T	H,F;A	G,(M)(F*1);A$4,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn24558(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;A	E,H;B	F,E;Q	a7;a3:A	F,68a;D	16408(H),J;B E,(g);A J,8a;P ·gcasmFwdFn15010(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:W	E,E
A E,r0+32(FP)
c
a5:B	32(H),F;A	68a,J;A$0,(F)(J*1);B	H,E;a6:A$23,H;a7:T$32,80(E);A	H,E
A E,r0+32(FP)
c
a8:B	V,E;B	S,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn24593(SB),$56-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;T$36,H;A(H)(F*1),H;T$10,H;R(H)(F*1),H;AE$2,H;y	a1;I	G,$5;A$5,H;A	G,J;BA	H,G;K	O,O;Z	a0;B	·_consts+1488(SB),H;R(H)(F*1),H;K	G,G;Z	aw;K	H,H;Z	aw;A$9437754,E;Q	az;a0:W	E,E;Q	at;a1:D	748(J),H;A(H)(F*1),H;K	H,H;U	a2;A$2,E;Q	ai;a2:
B	E,m+0(FP)
A	O,l2+16(FP)
A	G,l3+20(FP)
Q	a4;a3:B	H,E;A	G,H;a4:A	H,44a;A	H,H;A(F)(H*1),J;A	J,40a;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),F
A	l3+20(FP),G
I	E,G;A	G,O;Aq	E,G;A	40a,N;K	N,N;U	a5
A	l2+16(FP),S
Q	a6;a5:
A	l2+16(FP),S
K	S,S;U	a7;a6:AA	S,N;K	N,N;AR	R8B;R	R8B,N;K	G,G;AP	SIB;R	SIB,G;s	G,N;Q	ag;a7:A	N,M;R(M)(F*1),M;K	G,G;U	a8;A	S,E;Q	ad;a8:K	M,M;U	a9;A	S,E;Q	ad;a9:u	N;A	S,E;Q	ab;aa:u	N;A	V,G;ab:B	·_consts+1456(SB),V;T	V,M;R(M)(F*1),M;A	S,X;R(X)(F*1),X;T	X,V;R(V)(F*1),V;I	V,M;U	af;A	N,M;R(M)(F*1),M;u	S;D-1(G),V;K	M,M;Z	ac;I	G,$1;U	aa;A	V,G;Q	ad;ac:A	V,G;ad:K	G,G;U	ae;A	E,S;A$1,N;Q	ag;ae:A	S,G;R(G)(F*1),G;B	·_consts+1456(SB),S;T	S,M;R(M)(F*1),M;T	S,G;R(G)(F*1),G;I	G,M;AR	SIB;R	SIB,N;A	E,S;Q	ag;af:A	E,S;W	N,N;ag:K	N,N;U	ah;A	44a,G;T$4,G;A(G)(F*1),G;K	G,G;U	a3;A	O,G;A	S,O;A$2,E;Q	ai;ah:I	O,$4;AJ	ak;A	O,G;A	S,O;W	E,E;ai:I	G,$5;A$5,H;A	G,J;BA	H,G;K	O,O;Z	aj;B	·_consts+1480(SB),H;R(F)(H*1),H;K	G,G;Z	an;K	H,H;Z	an;A$9437748,N;Q	aq;aj:W	H,H;Q	am;ak:A$1,E;al:
A E,r0+24(FP)
c
am:K	H,H;Z	al;I	J,$4;BD	CL;R	CL,E;Q	al;an:K	G,G;U	ao;A$1,H;Q	am;ao:B	·_consts+1456(SB),G;D(G)(H*1),N;R(F)(N*1),N;A	O,O;R(F)(O*1),O;T	O,G;R(F)(G*1),F;I	F,N;AR	DL;R	DL,H;Q	am;ap:u	N;A	S,G;aq:A	O,S;R(F)(S*1),S;B	·_consts+1456(SB),M;T	M,H;R(F)(H*1),H;T	M,S;R(F)(S*1),S;I	S,H;U	as;A	N,H;R(F)(H*1),H;u	O;D-1(G),S;K	H,H;Z	ar;I	G,$1;U	ap;A	S,G;Q	an;ar:A	S,G;Q	an;as:W	H,H;Q	am;at:K	E,E;Z	au;I	J,$4;BD	CL;R	CL,H;Q	av;au:A$2,H;av:A	H,E
A E,r0+24(FP)
c
aw:K	G,G;U	ax;A$1,E;Q	at;ax:B	·_consts+1456(SB),G;T	G,H;R(H)(F*1),H;A	O,O;R(O)(F*1),O;T	O,G;R(G)(F*1),F;I	F,H;AR	CL;R	CL,E;Q	at;ay:u	E;A	N,G;az:B	·_consts+1456(SB),N;T	N,H;R(H)(F*1),H;A	O,S;R(S)(F*1),S;T	S,N;R(N)(F*1),N;I	N,H;U	b1;A	E,H;R(H)(F*1),H;u	O;D-1(G),N;K	H,H;Z	b0;I	G,$1;U	ay;A	N,G;Q	aw;b0:A	N,G;Q	aw;b1:W	E,E;Q	at

TEXT ·Fn24822(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;A	80(E),G;D-16(G),N;A	N,80(E);D-4(G),S;A$10000,(F)(S*1);D-8(G),S;A$0,(F)(S*1);A	N,S;B$0,(F)(S*1);A	J,M;R(M)(F*1),M;K	M,M;Z	a4
B	E,m+0(FP)
A	G,60a;A	N,68a;B	S,72a;Q	a1;a0:B	F,E;A	60a,G;A	S,M;A	N,J;A	68a,N;B	72a,S;a1:A	J,64a;D-127(M),F;R	DL,F;I	F,$162;AI	a2;I	M,$34;Z	a2;D-35(M),F;I	F,$3;z	a3;I	M,$39;Z	a2;I	M,$92;U	a3;a2:A	N,J;A$9165863,H;A$1,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn25394(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;U	a6;B	F,E;A	64a,J;A	68a,N;a3:A	J,H;A$1,O;A	N,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn25394(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a8;K	E,E;U	a5;B	32(F),G;A	64a,N;u	N;A	N,S;R(S)(G*1),S;K	S,S;U	a0;B	F,E;B	72a,S;B	G,F;A	60a,G;a4:A(F)(S*1),H;Q	a7;a5:B	F,E;A	60a,G;W	H,H;Q	a7;a6:B	F,E;A	60a,G;W	H,H;a7:A	G,80(E);A	H,E
A E,r0+16(FP)
c
a8:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn24864(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;D-16(F),G;B	32(E),N;A	G,80(E);K	J,J;Z	a2;D	152(H),S;R(S)(N*1),S;I	O,S;Z	a2;D	1075(J),M;R(M)(N*1),M;AE$6,M;y	a2
A	H,l1+12(FP)
D	2064(J),M;A(M)(N*1),M;K	M,M;Z	a0;T$4,M;A(M)(N*1),M;K	M,M;AV	a2;B	·_consts+1496(SB),M;A(N)(M*1),M;K	M,M;AQ	a1;Q	a2;a0:B	·_consts+1496(SB),M;A(N)(M*1),M;K	M,M;AV	a2;a1:
B	E,m+0(FP)
A	O,l2+16(FP)
A	F,52a;B	·_consts+1504(SB),M;D(M)(O*4),M;A	M,M;A(M)(N*1),M;T$-12,F;A	M,(N)(F*1);B	·_consts+1504(SB),F;D(F)(S*4),F;A	F,F;A(F)(N*1),F;A	G,S;A	F,(N)(S*1);A$9158798,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn24498(SB)
B	m+0(FP),F
I	40(F),$0;U	a3;B	32(F),N;B	F,E
A	l1+12(FP),H
A	52a,F
A	l2+16(FP),O
a2:T$152,H;AB	DIB,(N)(H*1);A	F,80(E)
c
a3:
c

TEXT ·Fn24920(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),F;A	F,56a;T$-1040,F;A	F,80(E);A$8398516,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn24524(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;U	a0;A	56a,N;A$2,E;Q	a7;a0:B	32(F),N;D	20(E),S;A(S)(N*1),N
A	l1+12(FP),O
I	O,N;AJ	a1;A	56a,N;W	E,E;Q	a7;a1:A	E,60a;A	S,68a;A	56a,H;D-1024(H),S;A	S,64a;A	O,M;t	N,M;D-1028(H),G;B	F,E
A	l0+8(FP),J
A	S,H;A	M,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn25146(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;Z	a2;A	56a,N;Q	a7;a2:B	32(F),G;A	56a,N;D-1028(N),S;A(S)(G*1),O;K	O,O;U	a3;A$56,E;Q	a7;a3:A	60a,J;T$16,J;B	F,E;A	64a,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn25394(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:K	E,E;Z	a6;A	56a,N;A$27,E;Q	a7;a6:B	32(F),H;A	68a,J;A(H)(J*1),H
A	l1+12(FP),J
I	H,J;A$0,E;A$81,H;Aq	H,E;A	56a,N;a7:A	N,80(F)
A E,r0+16(FP)
c

TEXT ·Fn25121(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	16(J),G;A	G,52a;A(G)(F*1),J;A	J,44a;A$8746177,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),G
A	l1+12(FP),H
A	H,O;B	O,56a;AB$0,(G)(O*1);K	E,E;U	a0;B	F,E
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25122(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;K	E,E;U	a6;B	F,E;A	44a,J;A$8746177,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;K	E,E;Z	a8;B	32(F),G;a0:A	E,40a;A	52a,O;A(G)(O*1),J;B	F,E;A$8746177,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25192(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),G;B	56a,O;AB$0,(G)(O*1);K	E,E;Z	a7;A	E,48a;A	E,J;W	H,H;B	F,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25123(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),G;A	48a,O;T$264,O;A(G)(O*1),O;I	O,$3;Z	a3;K	E,E;U	a3;B	F,E
A	l0+8(FP),J
A	l1+12(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25124(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:B	32(F),G;a3:K	E,E;U	a6;A	40a,H;T$272,H;A(G)(H*1),H;D	100(H),F;I	F,$107;AJ	a4;B	·_consts+1512(SB),F;T	F,H;R(G)(H*1),H;Q	a5;a4:A$42,H;a5:A	H,E;a6:
A E,r0+16(FP)
c
a7:A$2,E
A E,r0+16(FP)
c
a8:A$71,E
A E,r0+16(FP)
c

TEXT ·Fn25277(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;A	F,60a;T$-16,F;A	F,72a;A	H,H;n	32(E),H;A	F,80(E);AB$0,(H);A$6,J;B E,(g);A J,8a;P ·gcasmFwdFn18779(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),F;A	60a,N;T$-12,N;A	E,(F)(N*1);A	72a,G;A	G,N;A$9256246,(F)(N*1);B	H,E
A	l1+12(FP),J
A	l2+16(FP),H
A$8609615,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn24725(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2
A	l2+16(FP),G
D-2(G),N;I	E,N;y	a0;B	32(F),N
A	l1+12(FP),S
D(S)(E*1),M;D(S)(E*1),V;D	2(V),V;A	V,V;AB$0,(N)(V*1);A	M,M;AG$8250,(N)(M*1);t	E,G;D(S)(E*1),H;D	2(H),H;D-2(G),O;Q	a1;a0:
A	l1+12(FP),H
A	G,O;a1:A	H,76a;A	O,64a;B	F,E
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn17924(SB)
B	m+0(FP),E
I	40(E),$0;Z	a3;a2:W	E,E
A E,r0+24(FP)
c
a3:B	32(E),F;A	76a,J;A	J,G;R(F)(G*1),N;K	N,N;U	a5
A	l0+8(FP),N
K	N,N;A$8,O;A$13,N;l	N,O;A$8645983,H;A$8646096,N;l	N,H;A	64a,N;I	N,O;AJ	a4;K	N,N;Z	a5;AB$0,(F)(G*1);Q	a5;a4:B	F,80a;A	O,68a;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	76a,E;A	68a,F;T	E,F;A	F,F;B	80a,G;AB$0,(G)(F*1);A	E,J
B	m+0(FP),E
a5:A	60a,H;A	H,80(E);A	J,E
A E,r0+24(FP)
c

TEXT ·Fn2544(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),O;A	96(E),F;A	O,G;t	F,G;I	G,$65536;AK	a0;P Hp4(SB);Q	a6;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,56a;B	32(E),F;D-32(O),G;A	G,80(E);D-16(O),N;A	N,60a;B$0,(F)(N*1);D	28(J),N;A(N)(F*1),J;B	·_consts+176(SB),N;A(N)(F*1),N;D-28(O),S;A	N,(F)(S*1);D-24(O),N;D-16(O),S;A	S,(F)(N*1);A	G,N;D-4(O),S;A	S,(F)(N*1);I	J,$2;A$2,F;BA	F,J;A$9510999,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;I	E,$-1;Z	a3;B	32(F),G;A	60a,N;B(G)(N*1),N;k	N,$13;y	a1;B	·_consts+184(SB),O;D(O)(N*4),O;A	O,O;n	O,G;C(G),G;B	64(F),O;k	O,G;z	a5;B	56(F),O;v$4,G;B(O)(G*1),E;B	8(O)(G*1),G;B	Ty9(SB),J;k	E,J;U	a4;B(G),O;B	F,E
A	l0+8(FP),J
A	l1+12(FP),H
B	G,F;r$-32;P	O;r$32
B	m+0(FP),G
I	40(G),$0;U	a2;B	G,F;Q	a3;a1:B	F,E;A$2,J;A$8539128,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:
c
a3:A	56a,E;A	E,80(F)
c
a4:B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:Q	a6

TEXT ·Fn25493(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	48(H),N;A(F)(N*1),N;K	N,N;Z	a3;D	92(H),N;R(N)(F*1),S;AA	O,S;AB	R9B,(F)(N*1);D	94(H),N;R(N)(F*1),S;K	S,S;Z	a1;I	S,$1;U	a2;D	96(H),S;R(S)(F*1),F;s$127,F;I	F,$8;AI	a0;A$9214071,J;A$9125777,H;A$915,O;A$8874198,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;P Hp4(SB);Q	a7;a0:A	N,52a;AC$5,F;D(F)(J*1),J;D	72(J),J;T$4,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25467(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;B	32(F),E;A	52a,H;AB$0,(E)(H*1);a1:
c
a2:A$9426600,J;A$9125777,H;A$911,O;A$8874198,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;P Hp4(SB);Q	a6;a3:A$8778601,J;A$9127041,H;A$79,O;A$8778466,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;P Hp4(SB);Q	a5;a4:
c
a5:Q	a5;a6:Q	a6;a7:Q	a7

TEXT ·Fn25510(SB),$136-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),N;D	1624(J),S;R(S)(N*1),M;AE$0,M;AI	a9
A	J,l0+8(FP)
A	H,l1+12(FP)
A	S,108a;A	80(E),H;A	H,100a;T$-16,H;A	H,104a;A	H,80(E);A$26781864,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37733(SB);C 16a,E;I	E,$-1;Z	a0
B	m+0(FP),M
B	32(M),V;A	100a,X;D-8(X),d;n	V,d;C(d),d;A	104a,J;A	J,f;B(f)(V*1),f;At$1000000000,f,f;n	f,d;Q	a1;a0:
B	m+0(FP),E
W	J,J;B E,(g);A J,8a;P ·gcasmFwdFn37737(SB);B 16a,E;At$1000000000,E,H
B	m+0(FP),F
B	32(F),V;k	E,$-1;A$0,d;CMOVQNE	H,d;A	104a,J;B	F,M;A	100a,X;a1:
A	l0+8(FP),f
D	1416(f),E;Af$1,d;A	E,H;B$-8543223759426509416,E;MULQ	d;Af$28,F;A	J,80(M);B(V)(H*1),d;k	d,F;Z	a4;B	F,(V)(H*1);B	F,H;Au	d,H;k	d,F;A$1,F;CMOVQCC	F,H;B	H,120a;D	1400(f),F;B(V)(F*1),G;B	G,112a;B	M,E;W	O,O;B	O,N;B E,(g);A J,8a;B H,16a;B O,24a;B G,32a;B N,40a;P ·gcasmFwdFn38032(SB)
B	m+0(FP),E
B	32(E),F;A	100a,S;D-8(S),M;B(F)(M*1),M
A	l0+8(FP),J
D	1392(J),V;AZ	M,M;Z	a2;A	V,M;B(F)(M*1),M;D	1408(J),X;B	M,(F)(X*1);B	E,M;A	S,X;A	J,f;B	F,V;Q	a4;a2:D	1408(J),M;B(M)(F*1),X;B	120a,d;B	112a,f;An	f,d;B	d,f;NOTQ	d;k	X,d;z	a3;A	V,X;B(F)(X*1),X;B	X,(F)(M*1);B	E,M;A	S,X;A	J,f;B	F,V;Q	a4;a3:n	f,X;A	V,d;B(F)(d*1),d;k	d,X;BB	X,d;B	d,(F)(M*1);B	E,M;A	S,X;A	J,f;B	F,V;a4:A	X,80(M);D	1408(f),X;B(V)(X*1),d;AZ	d,d;Z	a5;DECQ	d;B	d,(V)(X*1);W	E,E;Q	a6;a5:A$-1,E;a6:K	E,E;U	a7;B	M,E
A	l1+12(FP),H
A	f,J;B	V,N;Q	a9;a7:A	108a,X;R(V)(X*1),d;AE$0,d;y	a8;B	M,E
A	l1+12(FP),H
A	f,J;B	V,N;Q	a9;a8:D	492(f),F;A$15,(V)(F*1);D	1500(f),F;A(F)(V*1),H;B	M,E;A	f,J;A$11,O;W	G,G;A	G,N;A$1,S;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn25474(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	ab;K	E,E;U	ae;B	32(F),N;A	108a,S;R(S)(N*1),M;AA$1,M;AB	R10B,(N)(S*1);B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
a9:D	492(J),S;A(N)(S*1),S;I	S,$15;U	aa;W	E,E;Q	ae;aa:D	1236(J),S;A(S)(N*1),S;K	S,S;Z	ad;D	1352(J),M;B	64(E),V;C	S,S;A(M)(N*1),G;k	V,S;z	ag;B	56(E),N;v$4,S;B(N)(S*1),M;B	8(N)(S*1),F;B	Ty0(SB),N;k	M,N;U	af;B(F),N;A$-505,O;r$-48;P	N;r$48
B	m+0(FP),N
I	40(N),$0;Z	ac;ab:W	E,E
A E,r0+16(FP)
c
ac:K	E,E;Z	ad;A$-902,E;Q	ae;ad:W	E,E;ae:
A E,r0+16(FP)
c
af:B	M,E;B	N,J;B	Ty1(SB),H;P	Tsig(SB);ag:P	Tbnd(SB);AN	E,E

TEXT ·Fn25531(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	H,H;Z	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
T$1332,J;A	J,48a;A$96,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25565(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;K	E,E;Z	a4;A	E,52a;B	32(F),G;D	85(E),O;B$0,(G)(O*1);D	80(E),O;B$0,(G)(O*1);D	72(E),O;B$0,(G)(O*1)
A	l2+16(FP),O
A	O,N;T$8,O;D	64(E),S;B$0,(G)(S*1);D	56(E),M;B$0,(G)(M*1);B(G)(N*1),N;A(G)(O*1),O;A	O,(G)(S*1);B	N,(G)(M*1);D	71(E),O;AB$0,(G)(O*1);D	69(E),O;AG$0,(G)(O*1);D	68(E),O;AB$1,(G)(O*1);D	12(E),O;A$0,(G)(O*1);D	10(E),O;AG$0,(G)(O*1);D	9(E),O;AB$0,(G)(O*1);D	8(E),O;AB$0,(G)(O*1);D	4(E),O
A	l1+12(FP),N
A	N,(G)(O*1);A	E,O;A$0,(G)(O*1)
A	l0+8(FP),J
A	E,H;B	F,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25482(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;K	E,E;U	a0;W	E,E;Q	a3;a0:A	E,44a;B	F,E;A	48a,J;A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn25566(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:A	44a,E;a3:
A E,r0+24(FP)
c
a4:A$-901,E
A E,r0+24(FP)
c
a5:A$-501,E
A E,r0+24(FP)
c

TEXT ·Fn25538(SB),$56-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;A	G,N;A(N)(F*1),S;K	S,S;Aa	a3;A	J,J;A(J)(F*1),G;A	S,M;W$2147483647,S;I	G,S;AV	a0;A$-524,E;Q	a2;a0:A	H,H;A	O,O;A(O)(F*1),S;A(F)(H*1),V;I	S,M;A	M,X;Aj	S,M;A	M,S;W$2147483647,M;I	V,M;AV	a1;A$-524,E;Q	a2;a1:T	X,G;A	G,(F)(J*1);t	S,(F)(O*1);T	S,(F)(H*1);t	S,(F)(N*1);W	E,E;a2:
A E,r0+24(FP)
c
a3:
B	E,m+0(FP)
A$9436171,J;A$9124310,H;A$228,O;A$8869742,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;P Hp4(SB);Q	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:Q	a5

TEXT ·Fn25582(SB),$0-24
L
B m+0(FP),E
C l0+8(FP),J
B l1+16(FP),H
B	32(E),F;A	80(E),G;D-16(G),O;A	O,80(E);D	24(J),N;B(N)(F*1),S;k	H,S;Z	a2;B	H,(F)(N*1);B	H,N;Au	S,H;k	N,S;A$1,N;CMOVQLS	N,H;D	8(J),N;B(N)(F*1),N;B	N,S;Af$32,N;B	H,M;Af$32,H;A$4294967295,V;Az	S,V;A$4294967295,X;Az	M,X;B	V,d;An	X,V;B	V,f;Af$32,V;An	H,d;n	d,V;An	N,X;A$4294967295,d;Az	V,d;n	d,X;D-8(G),d;An	H,N;Af$32,V;AT(V)(N*1),H;B	X,N;Af$32,X;n	X,H;B	H,(F)(d*1);A	O,H;A$4294967295,O;Az	O,f;v$32,N;As	N,f;B	f,(F)(H*1);B(F)(d*1),H;AZ	H,H;Z	a0;A	J,H;B(F)(H*1),H;T$16,J;B	H,(F)(J*1);Q	a2;a0:D	16(J),H;B(F)(H*1),O;An	S,M;B	M,N;NOTQ	M;k	O,M;z	a1;A	J,J;B(F)(J*1),J;B	J,(F)(H*1);Q	a2;a1:n	N,O;A	J,J;B(F)(J*1),J;k	J,O;BB	O,J;B	J,(F)(H*1);a2:A	G,80(E)
c

TEXT ·Fn25650(SB),$112-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	80(E),S;A	S,76a;D-16(S),M;A	M,80(E);A	N,N;B	N,96a;A(N)(F*1),M;K	M,M;Z	a0;A	M,J;B E,(g);A J,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F;B	96a,G;A$0,(F)(G*1)
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l2+16(FP),O
B	96a,N;A	76a,S;a0:B	·_consts+1520(SB),M;A(M)(F*1),V;K	V,V;U	a1;A$1,(F)(M*1);a1:D-4(S),G;A	G,84a;A	G,G;B	G,88a;A$0,(F)(G*1);A	H,J;A	O,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn17258(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a7;K	E,E;Z	a3;A	E,80a;A	E,J;A$16573,H
A	l3+20(FP),O
B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn19137(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a7;B	32(F),H;B	88a,G;A	E,(H)(G*1);B	F,E;A	80a,J;B E,(g);A J,8a;P ·gcasmFwdFn17198(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F;B	88a,M;A(M)(F*1),M;K	M,M;Z	a2;W	H,H;Q	a4;a2:B	E,F;a3:B	F,E
A	l0+8(FP),J
A	84a,H;A$9149530,O
A	l1+12(FP),G
A	l2+16(FP),N
A	l3+20(FP),S
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn25617(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a7;B	32(F),H;A	E,J;B	F,E;B	H,F;A	J,H;a4:K	H,H;U	a5;A	76a,H;D-4(H),J;A(F)(J*1),J;B	96a,G;A	J,(F)(G*1);W	F,F;Q	a6;a5:A	76a,H;A$-1,F;a6:A	H,80(E);A	F,E
A E,r0+32(FP)
c
a7:W	E,E
A E,r0+32(FP)
c

TEXT ·Fn25662(SB),$32-44
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),M
C l7+36(FP),V
A	80(E),O;A	96(E),X;A	O,d;t	X,O;I	O,$65536;AK	a0;P Hp4(SB);Q	ac;a0:B	32(E),O;D-32(d),X;A	X,80(E);D	4(J),X;n	X,O;C(O),O;B	64(E),X;k	X,O;z	ab;B	56(E),X;v$4,O;B(O)(X*1),d;B	8(O)(X*1),F;B	Ty10(SB),O;k	d,O;U	aa
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
A	M,l6+32(FP)
A	V,l7+36(FP)
B(F),G;A	J,H;A$140,J;P	G
B	m+0(FP),G
I	40(G),$0;U	a4;K	E,E;U	a1;A$-6,E;Q	a7;a1:B	32(G),O;A	E,N
A	l6+32(FP),S
A	S,(O)(N*1)
A	l1+12(FP),N
D	44(N),S;A(S)(O*1),S;D	4(E),M;A	S,(O)(M*1);T$16,N;A(O)(N*1),N;I	N,$64;U	a2;D	12(E),N
A	l4+24(FP),S
A	S,M;A(M)(O*1),M;D	28(E),V;A	M,(O)(V*1);D	4(S),M;A(M)(O*1),M;D	32(E),V;A	M,(O)(V*1);D	8(S),M;A(M)(O*1),M;D	36(E),V;A	M,(O)(V*1);D	12(S),M;A(M)(O*1),M;D	40(E),V;A	M,(O)(V*1);D	16(S),M;A	M,M;A(M)(O*1),M;D	44(E),V;A	M,(O)(V*1);D	20(S),M;A(M)(O*1),M;D	48(E),V;A	M,(O)(V*1);D	24(S),M;A(M)(O*1),M;D	52(E),V;A	M,(O)(V*1);D	28(S),M;A(M)(O*1),M;D	24(E),V;A$1797285236,(O)(V*1);D	20(E),V;A$2036477234,(O)(V*1);D	16(E),V;A$857760878,(O)(V*1);A	N,N;A$1634760805,(O)(N*1);D	56(E),N;A	M,(O)(N*1);D	76(E),N;D	32(S),M;A	M,M;A(M)(O*1),M;D	92(E),V;A	M,(O)(V*1);D	36(S),M;A(M)(O*1),M;D	96(E),V;A	M,(O)(V*1);D	40(S),M;A(M)(O*1),M;D	100(E),V;A	M,(O)(V*1);D	44(S),M;A(M)(O*1),M;D	104(E),V;A	M,(O)(V*1);D	48(S),M;A	M,M;A(M)(O*1),M;D	108(E),V;A	M,(O)(V*1);D	52(S),M;A(M)(O*1),M;D	112(E),V;A	M,(O)(V*1);D	56(S),M;A(M)(O*1),M;D	116(E),V;A	M,(O)(V*1);T$60,S;A(S)(O*1),S;D	88(E),M;A$1797285236,(O)(M*1);D	84(E),M;A$2036477234,(O)(M*1);D	80(E),M;A$857760878,(O)(M*1);A	N,N;A$1634760805,(O)(N*1);D	120(E),N;A	S,(O)(N*1);W	H,H;Q	a3;a2:A$-34,H;a3:K	H,H;Z	a6
A	l0+8(FP),H
D	12(H),N;n	N,O;C(O),O;B	64(G),N;k	N,O;z	a9;B	56(G),N;v$4,O;B(O)(N*1),S;B	8(O)(N*1),F;B	Ty9(SB),J;k	S,J;U	a8;B(F),O;A	E,J;B	G,E;P	O
B	m+0(FP),G
I	40(G),$0;Z	a5;a4:W	E,E
A E,r0+40(FP)
c
a5:A$-1,E;Q	a7;a6:
A	l3+20(FP),H
A	H,H;A$1,(O)(H*1)
A	l7+36(FP),H
A	H,H;A	E,(O)(H*1)
A	l5+28(FP),H
A	H,H;A$1,(O)(H*1);W	E,E;a7:T$32,80(G)
A E,r0+40(FP)
c
a8:B	S,E;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	d,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);ab:P	Tbnd(SB);ac:AN	E,E;Q	ac

TEXT ·Fn25729(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	J,J;U	a0;A$-1,E;Q	a6;a0:B	32(E),F;D	8(J),G;A(G)(F*1),G;A	J,N;A(N)(F*1),N;T	G,N;T$4,J;A(J)(F*1),S;t	S,N;I	N,$4;y	a1;A$-1,E;Q	a6;a1:I	G,N;y	a2;A$-1,E;Q	a6;a2:A	S,M;T$4,S;T$-4,N;A(M)(F*1),M;A	S,(F)(J*1);I	G,N;y	a3;A$-1,E;Q	a6;a3:A	M,G;AS$16,M;W	G,M;s$-16711936,M;AD$8,M;AS$24,G;W	G,M;I	M,N;z	a4;A$-1,E;Q	a6;a4:A	H,H;A	S,(F)(H*1);T	M,(F)(J*1);K	O,O;Z	a5;A	O,H;A	M,(F)(H*1);a5:W	E,E;a6:
A E,r0+24(FP)
c

TEXT ·Fn25768(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;D	4(J),G;A(G)(F*1),O;K	O,O;Z	a0;D	8(J),N;A(F)(N*1),N;Q	a2;a0:A	J,O;A$0,(F)(O*1);D	8(J),N;A(F)(N*1),S;D	16(J),M;A(F)(M*1),M;I	M,S;U	a1;W	E,E;Q	a5;a1:A	S,M;R(F)(M*1),M;u	S;A	S,(F)(N*1);A$8,(F)(G*1);A	M,(F)(O*1);A	S,N;A$8,O;a2:AE$0,N;AI	a3;A$1,E;Q	a5;a3:D	16(J),S;A(F)(S*1),S;I	S,N;U	a4;A$1,E;Q	a5;a4:A	N,S;R(F)(S*1),S;D	8(J),M;u	N;A	N,(F)(M*1);D	8(O),N;A	N,(F)(G*1);A	J,J;AT(F)(J*1),G;C(G),G;C	O,H;AC	H,S;C	S,O;As	O,G;A	G,(F)(J*1);A$1,E;a5:
A E,r0+16(FP)
c

TEXT ·Fn25806(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	a9;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
D-32(S),G;B	32(E),N;A	G,80(E);K	J,J;Z	a1;D	176(J),G;A(G)(N*1),G;K	G,G;Z	a1;B	64(E),O;C	G,G;k	O,G;z	a8;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty9(SB),G;k	N,G;U	a7
A	H,l1+12(FP)
B(F),G;r$-32;P	G;r$32
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),N
A	l1+12(FP),H
a1:A	80(E),O;T$-16,O;A	O,80(E);A	O,F;K	H,H;A$9055252,G;l	H,G;A	G,(N)(F*1);B	·_consts+1008(SB),F;A(N)(F*1),J;A	J,60a;A$8623538,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn37939(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a3;A$10,J;A	60a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37942(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a3
A	l0+8(FP),G
K	G,G;Z	a2;B	32(E),O;D	164(G),N;A(N)(O*1),N;K	N,N;Z	a2;T$168,G;A(G)(O*1),J;K	J,J;Z	a2;B	64(E),G;C	N,O;k	G,O;z	a6;B	56(E),G;v$4,O;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty9(SB),G;k	N,G;U	a5;B(F),G;A$1,H;r$-32;P	G;r$32
B	m+0(FP),G
I	40(G),$0;U	a3;a2:P Hp4(SB);Q	a4;a3:
c
a4:Q	a4;a5:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:Q	a9

TEXT ·Fn26017(SB),$112-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	O,O;U	a0;W	J,J;Q	ab;a0:B	32(E),F;D	4(J),G;A(G)(F*1),N;A	N,S;AU	N;I	O,N;z	a1;A$26,J;Q	ab;a1:
A	O,l2+16(FP)
A	G,76a;D(O)(S*1),N;A	J,M;A(M)(F*1),V;D	4(V),X;A(X)(F*1),d;I	d,N;y	a9;A	N,S;s$1048575,N;D-1048576(N),f;Ag	f;K	N,N;A$0,N;l	f,N;A	N,f;AU	N;I	N,S;y	a2;A$26,J;Q	ab;a2:D(f)(S*1),J;I	d,J;Z	a7
B	E,m+0(FP)
A	H,l1+12(FP)
B	M,88a;A	X,72a;K	J,J;U	a3;W	J,J;W	N,N;Q	a6;a3:A	V,68a;A	J,64a;B E,(g);A J,8a;P ·gcasmFwdFn25953(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;K	E,E;U	a4;B	H,E
A	l1+12(FP),H
A	76a,G
A	l2+16(FP),O
B	88a,M;A$26,J;Q	a8;a4:A	72a,G;A(G)(F*1),N;K	N,N;U	a5;A	68a,V;A	64a,J;A	E,N;B	H,E;Q	a6;a5:A	E,60a;B	F,96a;A	68a,G;A	G,G;A(G)(F*1),F;A	64a,O;I	N,O;A	O,G;Aq	N,G;A	E,J;A	G,O;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB)
B	m+0(FP),E
A	68a,V;B	96a,F;A	64a,J;A	60a,N;a6:A	J,56a;A	N,52a;A	V,H;B	H,80a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	72a,H;A	56a,G;A	G,(F)(H*1);B	80a,H;A	52a,G;A	G,(F)(H*1)
A	l1+12(FP),H
A	76a,G
A	l2+16(FP),O
B	88a,M;a7:W	J,J;a8:K	J,J;U	ab;A(F)(M*1),V;A(F)(G*1),N;Q	aa;a9:A	S,N;aa:B	F,96a;A	V,G;T(F)(G*1),N;A	N,J;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	76a,F
A	l2+16(FP),G
B	96a,N;T	G,(N)(F*1);W	J,J;ab:A	J,E
A E,r0+24(FP)
c

TEXT ·Fn26565(SB),$16-32
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(E),E;D(N)(O*2),F;D-2(F),F;A	F,F;D(O)(O*1),N;q(E)(F*1),F;W	M,M;Q	a1;a0:D(J)(H*2),J;u	M;a1:I	G,M;Z	a4;D	24792236(O),V;W	X,X;Q	a3;a2:A	V,d;R(E)(d*1),d;A	d,4a;D(S)(M*2),f;A	f,f;q(E)(f*1),f;Ag	d;R	R13B,d;Ak	F,d;A	d,0a;A	4a,d;Ak	f,d;A	0a,f;D(f)(d*1),d;D	128(d),d;AD$8,d;D(J)(X*1),f;A	f,f;AG	d,(E)(f*1);u	V;T$2,X;a3:I	X,N;U	a2;Q	a0;a4:
c

TEXT ·Fn26885(SB),$0-40
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
C l6+32(FP),M
C l7+36(FP),V
D(O)(O*1),F;Ak	S,G;D(F)(G*2),F;B	32(E),E;D(F)(N*2),F;K	M,M;A$0,G;Ac	M,G;K	V,V;A$0,O;Ac	V,O;W	N,N;Q	a1;a0:D(V)(H*2),J;D(X)(S*2),F;u	N;A	M,O;a1:I	N,G;Z	a4;A	O,M;A	J,V;A	F,X;Q	a3;a2:A	F,d;q(E)(d*1),d;A	J,f;AG	d,(E)(f*1);T$2,F;AM	O;T$2,J;a3:K	O,O;U	a2;Q	a0;a4:
c

TEXT ·Fn26896(SB),$80-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),F;W	H,H;Q	a2;a0:
c
a1:T$4,H;a2:I	H,$12;Z	a3;D(H)(J*1),G;A	G,G;A(F)(G*1),G;K	G,G;Z	a1;A	H,64a;D-4(G),H;A	H,H;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	64a,H
A	l0+8(FP),J
Q	a1;a3:D	32(J),G;A(F)(G*1),G;K	G,G;Z	a4;D-4(G),H;A	H,H;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F
A	l0+8(FP),J
a4:D	28(J),G;A(F)(G*1),N;K	N,N;Z	a5;A	G,68a;W	H,H;A$4,O;Q	a7;a5:W	H,H;A$48,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB);Q	a0;a6:u	H;T$392,O;a7:D	24(J),N;A(F)(N*1),N;AM	N;A(F)(G*1),S;I	H,N;AK	a9;A	O,56a;A	H,60a;D(O)(S*1),N;D-4(N),N;A	N,N;A(F)(N*1),N;T	O,S;K	N,N;Z	a8;A	S,52a;D-4(N),H;A	H,H;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	60a,H
A	l0+8(FP),J
A	68a,G;A	56a,O;A	52a,S;a8:A	S,N;A(N)(F*1),N;K	N,N;Z	a6;D-4(N),H;A	H,H;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	60a,H
A	l0+8(FP),J
A	68a,G;A	56a,O;Q	a6;a9:K	S,S;Z	a5;D-4(S),H;A	H,H;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),J
Q	a5

TEXT ·Fn26962(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	H,H;A(F)(H*1),H;K	H,H;Z	a6;B	·_consts+1528(SB),G;T	G,J;A(J)(F*1),J;K	J,J;Z	a5;A	H,H;A$0,(F)(H*1);T$16,J;A(F)(J*1),J;A(J)(F*1),J;B	·_consts+1536(SB),G;T	J,G;R(G)(F*1),G;K	G,G;U	a0;A$17,(F)(H*1);B	·_consts+1544(SB),G;T	J,G;A(F)(G*1),G;K	G,G;A$145,G;A$17,O;l	O,G;A	G,(F)(H*1);AA$64,G;Q	a3;a0:I	G,$2;U	a1;A$16,(F)(H*1);A$80,G;Q	a3;a1:I	G,$3;U	a2;A$32,(F)(H*1);A$96,G;Q	a3;a2:A$64,G;a3:B	·_consts+1552(SB),O;T	O,J;R(J)(F*1),J;I	J,$1;U	a4;A	G,(F)(H*1);a4:W	E,E
A E,r0+16(FP)
c
a5:A$1,E
A E,r0+16(FP)
c
a6:A$8,E
A E,r0+16(FP)
c

TEXT ·Fn27010(SB),$0-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;K	H,H;A$0,F;Ac	H,F;W	H,H;W	G,G;Q	a1;a0:D(G)(J*1),O;B	·_consts+1560(SB),N;T	O,N;AG$3,(E)(N*1);B	·_consts+1568(SB),N;T	O,N;A$-458749,(E)(N*1);B	·_consts+1576(SB),N;T	O,N;AG$15,(E)(N*1);B	·_consts+1584(SB),N;T	O,N;A$1048569,(E)(N*1);B	·_consts+1592(SB),N;T	O,N;B$1125869843120106,S;B	S,(E)(N*1);B	·_consts+1600(SB),N;T	N,O;B	S,(E)(O*1);D(H)(J*1),O;B	·_consts+1608(SB),N;T	N,O;B$137438953440,N;B	N,(E)(O*1);T$12,H;AM	F;T$32,G;a1:K	F,F;U	a0
c

TEXT ·Fn27011(SB),$0-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),E;D	24(J),F;K	G,G;A$0,N;Ac	G,N;W	S,S;Q	a1;a0:A	F,M;D-4(F),V;A	V,V;D-8(F),X;A	X,X;n	E,X;D	1(S),d;T$1336,F;K	S,S;A$0,f;l	O,f;A	f,(E)(M*1);A$0,M;l	H,M;A	M,(E)(V*1);AP(X);A	d,S;a1:I	S,N;U	a0;Am$1336,G,H;D(H)(J*1),H;D	24(H),H;I	G,$3;A$3,F;A	G,J;CMOVLLE	F,G;t	J,G;Q	a3;a2:D-4(H),F;A	F,F;B$4294967297,J;B	J,(E)(F*1);AM	G;T$1336,H;a3:K	G,G;U	a2
c

TEXT ·Fn27027(SB),$112-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;B	F,96a;T$9796,J;W	H,H;A$160,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB)
A	l0+8(FP),F
D	216(F),G;B	96a,N;A(G)(N*1),S;D	80(S),M;A(M)(N*1),J;K	J,J;Z	a1;D	260(S),M;A(M)(N*1),O;T$256,S;A(S)(N*1),S;Ak	S,O;K	O,O;Z	a0;A	G,92a
B	m+0(FP),E
W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB)
A	l0+8(FP),F
A	92a,G;B	96a,N;a0:A(G)(N*1),S;a1:T$1404,S;A	S,S;B$-280379760050175,M;B	M,(N)(S*1);A(G)(N*1),G;T$1412,G;AG$0,(N)(G*1);B	·_consts+1616(SB),G;T	F,G;AG$257,(N)(G*1);B	·_consts+1624(SB),G;T	F,G;B	M,(N)(G*1);B	·_consts+1632(SB),G;T	F,G;AG$0,(N)(G*1);B	·_consts+1640(SB),G;T	F,G;D	532(F),S;A(S)(N*1),S;A(N)(G*1),J;I	S,$21;AK	a2;W	G,G;Q	a4;a2:I	S,$61;y	a3;A$1,G;Q	a4;a3:I	S,$121;A$3,G;A$2,S;Aq	S,G;a4:A	G,60a;Am$390,G,H;T$25027856,H
B	m+0(FP),E
A$390,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$390,J;A	60a,F;Am$540,F,H;T$25029424,H
B	m+0(FP),E
A$540,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$930,J;A	60a,F;Am$2100,F,G;T$25031728,G;A	G,88a;Am$4200,F,G;T$25040128,G;A	G,84a;Am$56,F,G;T$25058400,G;A	G,80a;A	F,G;AC$6,F;T$25058624,F;A	F,76a;D(G)(G*8),H;A	H,72a;A	H,F;AC$2,F;D	25031584(F),H
B	m+0(FP),E
A$36,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$5990,J
B	m+0(FP),E
A	88a,H;A$2100,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$1790,J
B	m+0(FP),E
A	84a,H;A$4200,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$1470,J;A	72a,F;AC$3,F;T$25058880,F;A	F,88a;A	60a,F;D(F)(F*4),H;A	H,84a;A	H,F;AC$6,F;D	25056928(F),H
B	m+0(FP),E
A$320,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$966,J;A	84a,F;AC$4,F;T$25059168,F;A	F,84a;A	60a,F;Am$88,F,G;T$25059488,G;A	G,72a;D(F)(F*2),H;A	H,68a;A	H,F;AC$4,F;D	25058208(F),H
B	m+0(FP),E
A$48,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$1014,J
B	m+0(FP),E
A	80a,H;A$56,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$1070,J
B	m+0(FP),E
A	76a,H;A$64,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$1134,J
B	m+0(FP),E
A	88a,H;A$72,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$1206,J
B	m+0(FP),E
A	84a,H;A$80,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$1286,J
B	m+0(FP),E
A	72a,H;A$88,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$1374,J;A	68a,H;AC$5,H;T$25059840,H
B	m+0(FP),E
A$96,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;A	J,64a;T$9720,J
B	m+0(FP),E
A$25060560,H;A$112,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$9832,J
B	m+0(FP),E
A$25060672,H;A$112,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$9944,J
B	m+0(FP),E
A$25065840,H;A$630,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$10574,J
B	m+0(FP),E
A$25066480,H;A$630,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$14186,J
B	m+0(FP),E
A$25060784,H;A$700,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$14886,J
B	m+0(FP),E
A$25061488,H;A$128,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1648(SB),F;B	96a,G;B(F)(G*1),F;B	·_consts+1656(SB),N;A	64a,J;T	J,N;B	F,(G)(N*1);B	·_consts+1664(SB),F;B(F)(G*1),F;B	·_consts+1672(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+1680(SB),F;B(F)(G*1),F;B	·_consts+1688(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+1696(SB),F;B(F)(G*1),F;B	·_consts+1704(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+1712(SB),F;B(F)(G*1),F;B	·_consts+1720(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+1728(SB),F;B(F)(G*1),F;B	·_consts+1736(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+1744(SB),F;B(F)(G*1),F;B	·_consts+1752(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+1760(SB),F;B(F)(G*1),F;B	·_consts+1768(SB),N;T	J,N;B	F,(G)(N*1);T$11510,J
B	m+0(FP),E
A$25061680,H;A$54,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$11204,J
B	m+0(FP),E
A$25061744,H;A$126,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1776(SB),F;B	96a,G;A(F)(G*1),F;B	·_consts+1784(SB),N;A	64a,J;T	J,N;A	F,(G)(N*1);B	·_consts+1792(SB),F;B(F)(G*1),F;B	·_consts+1800(SB),N;T	J,N;B	F,(G)(N*1);T$11564,J
B	m+0(FP),E
A$25061888,H;A$54,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$11618,J
B	m+0(FP),E
A$25061952,H;A$36,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$11372,J
B	m+0(FP),E
A$25062000,H;A$108,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$11654,J
B	m+0(FP),E
A$25062112,H;A$126,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$11780,J
B	m+0(FP),E
A$25062240,H;A$36,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$11816,J
B	m+0(FP),E
A$25062288,H;A$36,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$8090,J
B	m+0(FP),E
A$25062336,H;A$36,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1808(SB),F;B	96a,G;A(F)(G*1),F;B	·_consts+1816(SB),N;A	64a,J;T	J,N;A	F,(G)(N*1);B	·_consts+1824(SB),F;B(F)(G*1),F;B	·_consts+1832(SB),N;T	J,N;B	F,(G)(N*1);T$8138,J
B	m+0(FP),E
A$25062384,H;A$36,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1840(SB),F;B	96a,G;q(F)(G*1),F;B	·_consts+1848(SB),N;A	64a,J;T	J,N;AG	F,(G)(N*1);B	·_consts+1856(SB),F;B(F)(G*1),F;B	·_consts+1864(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+1872(SB),F;B(F)(G*1),F;B	·_consts+1880(SB),N;T	J,N;B	F,(G)(N*1);T$9412,J
B	m+0(FP),E
A$25062464,H;A$176,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$9588,J
B	m+0(FP),E
A$25062640,H;A$132,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$8192,J
B	m+0(FP),E
A$25062784,H;A$144,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$8336,J
B	m+0(FP),E
A$25062928,H;A$132,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$8468,J
B	m+0(FP),E
A$25063072,H;A$748,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1888(SB),F;B	96a,G;B(F)(G*1),F;B	·_consts+1896(SB),N;A	64a,J;T	J,N;B	F,(G)(N*1);B	·_consts+1904(SB),F;B(F)(G*1),F;B	·_consts+1912(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+1920(SB),F;B(F)(G*1),F;B	·_consts+1928(SB),N;T	J,N;B	F,(G)(N*1);T$9240,J
B	m+0(FP),E
A$25063856,H;A$132,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$9372,J
B	m+0(FP),E
A$25064000,H;A$40,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1936(SB),F;B	96a,G;q(F)(G*1),F;B	·_consts+1944(SB),N;A	64a,J;T	J,N;AG	F,(G)(N*1);B	·_consts+1952(SB),F;B(F)(G*1),F;B	·_consts+1960(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+1968(SB),F;B(F)(G*1),F;B	·_consts+1976(SB),N;T	J,N;B	F,(G)(N*1);T$12562,J
B	m+0(FP),E
A$25064080,H;A$132,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1984(SB),F;A	64a,J;T	J,F;B	96a,G;B$667638587,(G)(F*1);B	·_consts+1992(SB),F;A(F)(G*1),F;B	·_consts+2000(SB),N;T	J,N;A	F,(G)(N*1);B	·_consts+2008(SB),F;B(F)(G*1),F;B	·_consts+2016(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+2024(SB),F;A(F)(G*1),F;B	·_consts+2032(SB),N;T	J,N;A	F,(G)(N*1);B	·_consts+2040(SB),F;q(F)(G*1),F;B	·_consts+2048(SB),N;T	J,N;AG	F,(G)(N*1);B	·_consts+2056(SB),F;A(F)(G*1),F;B	·_consts+2064(SB),N;T	J,N;A	F,(G)(N*1);B	·_consts+2072(SB),F;q(F)(G*1),F;B	·_consts+2080(SB),N;T	J,N;AG	F,(G)(N*1);T$12726,J
B	m+0(FP),E
A$25064240,H;A$112,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$12838,J
B	m+0(FP),E
A$25064352,H;A$780,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$14058,J
B	m+0(FP),E
A$25065136,H;A$128,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$13618,J
B	m+0(FP),E
A$25067120,H;A$440,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$15170,J
B	m+0(FP),E
A$25067568,H;A$5304,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,J;T$20474,J
B	m+0(FP),E
A$25072880,H;A$544,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+2088(SB),F;B	96a,G;q(F)(G*1),F;B	·_consts+2096(SB),N;A	64a,J;T	J,N;AG	F,(G)(N*1);B	·_consts+2104(SB),F;B(F)(G*1),F;B	·_consts+2112(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+2120(SB),F;B(F)(G*1),F;B	·_consts+2128(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+2136(SB),F;B(F)(G*1),F;B	·_consts+2144(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+2152(SB),F;B(F)(G*1),F;B	·_consts+2160(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+2168(SB),F;q(F)(G*1),F;B	·_consts+2176(SB),N;T	J,N;AG	F,(G)(N*1);B	·_consts+2184(SB),F;B(F)(G*1),F;B	·_consts+2192(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+2200(SB),F;B(F)(G*1),F;B	·_consts+2208(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+2216(SB),F;B(F)(G*1),F;B	·_consts+2224(SB),N;T	J,N;B	F,(G)(N*1);W	E,E;Q	a6;a5:D(E)(J*1),F;D	12508(F),F;B	·_consts+2232(SB),N;T	E,N;q(N)(G*1),N;D(E)(J*1),S;D	12524(S),S;A	S,S;AG	N,(G)(S*1);B	·_consts+2240(SB),N;T	E,N;B(N)(G*1),N;D(E)(J*1),S;D	12516(S),S;A	S,S;B	N,(G)(S*1);B	·_consts+2248(SB),N;T	E,N;B(N)(G*1),N;A	F,F;B	N,(G)(F*1);T$18,E;a6:I	E,$54;U	a5;T$15014,J
B	m+0(FP),E
A$25065424,H;A$96,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+2256(SB),F;B	96a,G;q(F)(G*1),F;B	·_consts+2264(SB),N;A	64a,J;T	J,N;AG	F,(G)(N*1);B	·_consts+2272(SB),N;B(N)(G*1),N;B	·_consts+2280(SB),S;T	J,S;B	N,(G)(S*1);B	·_consts+2288(SB),S;T	J,S;B	N,(G)(S*1);B	·_consts+2296(SB),N;T	J,N;AG	F,(G)(N*1);T$15120,J
B	m+0(FP),E
A$25065536,H;A$40,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+2304(SB),F;B	96a,G;q(F)(G*1),F;B	·_consts+2312(SB),N;A	64a,J;T	J,N;AG	F,(G)(N*1);B	·_consts+2320(SB),F;B(F)(G*1),F;B	·_consts+2328(SB),N;T	J,N;B	F,(G)(N*1);B	·_consts+2336(SB),F;B(F)(G*1),F;B	·_consts+2344(SB),N;T	J,N;B	F,(G)(N*1);T$21036,J
B	m+0(FP),E
A$25065616,H;A$204,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+2352(SB),F;B	96a,G;q(F)(G*1),F;B	·_consts+2360(SB),N;A	64a,S;T	S,N;AG	F,(G)(N*1);B	·_consts+2368(SB),F;A(F)(G*1),F;B	·_consts+2376(SB),N;T	S,N;A	F,(G)(N*1);B	·_consts+1640(SB),F
A	l0+8(FP),N
T	N,F;A(G)(F*1),J;T$11912,J
B	m+0(FP),E
A$25060224,H;A$286,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	96a,G;A(G)(F*1),J;T$12198,J
B	m+0(FP),E
A$25060224,H;A$286,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+1640(SB),F
A	l0+8(FP),G
T	G,F;B	·_consts+2384(SB),N;B	96a,S;T(S)(F*1),N;A	N,F;A$1,(S)(F*1);B	·_consts+2392(SB),F;T	G,F;A(F)(S*1),J;B	·_consts+1640(SB),F;T	G,F;A(S)(F*1),H
B	m+0(FP),E
A$21244,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	·_consts+2400(SB),F
A	l0+8(FP),G
T	G,F;B	96a,N;A(N)(F*1),F;K	F,F;Z	a7;W	E,E;Q	a9;a7:
c
a8:T$4,E;a9:I	E,$28;Z	aa;D(E)(G*1),F;D	220(F),F;A	F,F;A(F)(N*1),F;I	F,$-1;Z	a8;D(G)(F*4),F;D	396(F),F;A	F,F;A(F)(N*1),J;K	J,J;Z	a8;A	E,56a;B	·_consts+1640(SB),F;T	G,F;A(N)(F*1),H;T$1416,J
B	m+0(FP),E
A$21244,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	56a,E
A	l0+8(FP),G
B	96a,N;Q	a8;aa:W	E,E;A$1416,H;Q	ac;ab:A	H,48a;A	E,52a;T$12,F;A(F)(N*1),F;B	·_consts+1640(SB),S;T	S,G;A(N)(G*1),G;D(H)(F*1),J
B	m+0(FP),E
A	G,H;A$21244,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	52a,E;u	E;A	48a,H;T$22668,H
A	l0+8(FP),G
B	96a,N;ac:B	·_consts+2408(SB),F;T	G,F;A(F)(N*1),F;D	16(F),S;R(N)(S*1),S;I	E,S;AI	ab;Q	a7

TEXT ·Fn27039(SB),$56-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	20(J),G;q(G)(F*1),N;D	16(J),S;A	S,44a;A	N,M;AD$8,N;A(F)(S*1),V;A	V,36a;A	O,X;AC$2,O;A$-1,d;Q	a1;a0:A	X,S;t	d,S;D(f)(S*4),M;D-8(M),M;T$-4,O;T$2,H;A	44a,S;A	36a,V;A	E,d;a1:A	H,f;q(f)(F*1),f;AD$6,f;Ak	N,f;AD$1,f;D	1(d),E;AD$16,V;D(O)(f*1),S;D-4(S),S;I	S,V;AJ	a0;t	f,M;t	O,M;D	4(M),O;D	22(J),N;AC$16,S;A	36a,M;t	S,M;D	1(M),S;A	O,M;AT(M)(M*1),M;AT	1(M),M;BSRQ	M,M;n$-32,M;NEGQ	M;W$31,M;D-15(M),V;Ag	V;C	V,H;AC	H,O;AG	O,(F)(G*1);q(N)(F*1),G;D(M)(G*1),G;D-15(G),G;AG	G,(F)(N*1);AC	H,S;D-1(S),O;A	44a,N;A	O,(F)(N*1);AO	G,F;K	F,F;AK	a2;A	E,40a
B	m+0(FP),E
B E,(g);A J,8a;P ·gcasmFwdFn27036(SB);A	40a,E;a2:
A E,r0+24(FP)
c

TEXT ·Fn27172(SB),$104-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	4048(H),G;A(F)(G*1),G;A(G)(F*1),G;D	2(G),N;R(N)(F*1),N;K	N,N;U	a0;D	130(G),N;R(N)(F*1),N;K	N,N;U	a0;A	G,N;R(N)(F*1),N;I	N,$255;Z	a0;B	·_consts+2432(SB),S;T	J,S;A(S)(F*1),S;T$60,S;R(S)(F*1),S;K	S,S;Z	a0;C	N,S;A	H,J;B	S,H;A$1,M;AC	H,M;K$2033663,M;Z	a0;K$3083263,M;Z	a0
B	E,m+0(FP)
A	J,92a
A	O,l2+16(FP)
A	G,80a;B	·_consts+2440(SB),G;T	J,G;T	N,N;D(N)(N*2),H;T(F)(G*1),H;A	H,76a;T$12562,H;A	H,64a;D	8(O),J;A	J,88a;A$2,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·Fn27039(SB);C 24a,E
B	m+0(FP),F
B	32(F),G
A	l2+16(FP),N
T$32,N;R(N)(G*1),S;K	S,S;Z	a2;B	·_consts+2448(SB),S;A	76a,M;T	M,S;q(G)(S*1),S;A	S,V;AD$4,S;T$4,S;A	64a,H;W	J,J;Q	a9;a0:D	79(G),E;AB$0,(F)(E*1);a1:
c
a2:A	80a,S;D	79(S),M;AB	AL,(G)(M*1);R	AL,M;K	M,M;Z	a1;A	N,84a;B	·_consts+2440(SB),N;A	92a,S;T	S,N;A(G)(N*1),H;A	H,68a;T$12694,H;A	H,60a;B	F,E;A	88a,J;A$5,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·Fn27039(SB);C 24a,E
B	m+0(FP),F
B	32(F),F;A	84a,G;R(G)(F*1),G;K	G,G;Z	a3;B	·_consts+2456(SB),J;A	68a,G;T	G,J;q(F)(J*1),J;A	J,O;AD$4,J;T$5,J;A	60a,H;W	N,N;Q	a5;a3:A	80a,H;T$78,H;AB	AL,(F)(H*1)
c
a4:u	N;D	2(d),H;a5:A	H,S;w	AL,M;q(S)(F*1),V;I	N,M;AK	a6;D-32768(V),M;Ag	M;C	J,X;A	H,d;B	X,H;AY	H,M;T	V,M;Q	a7;a6:C	J,X;A	H,M;B	X,H;A	V,d;AD	H,V;t	V,d;A	d,H;A	M,d;A	H,M;a7:AG	M,(F)(S*1);I	N,$3;U	a4;B	·_consts+2456(SB),H;T	G,H;q(F)(H*1),J;I	O,$32;SETCS	SIB;R	SIB,G;T	G,J;AG	J,(F)(H*1);Q	a3;a8:u	J;D	2(d),H;a9:A	H,X;w	AL,d;q(X)(G*1),f;I	J,d;AK	aa;A	H,72a;D-32768(f),d;Ag	d;C	S,O;B	O,H;AY	H,d;T	f,d;A	d,O;A	72a,d;Q	ab;aa:C	S,O;A	H,d;B	O,H;A	f,O;AD	H,f;t	f,O;ab:AG	O,(G)(X*1);K	J,J;U	a8;B	·_consts+2448(SB),S;T	M,S;q(G)(S*1),M;I	V,$32;SETCS	R11B;R	R11B,V;T	V,M;AG	M,(G)(S*1);Q	a2

TEXT ·Fn27182(SB),$0-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
AH	AL,(E);K	G,G;Z	a0;B	32(E),E;A	O,F;A	G,N;A	J,S;W	M,M;Q	a2;a0:
c
a1:A	J,X;AG	V,(E)(X*1);AM	O;T$2,J;a2:K	O,O;Z	a0;I	N,M;AQ	a3;D(S)(G*2),V;A	V,V;q(E)(V*1),V;Q	a4;a3:D(H)(M*2),V;A	V,V;q(V)(E*1),V;I	F,G;AV	a5;D(S)(G*2),X;A	X,X;q(E)(X*1),X;q	V,d;I	X,d;y	a5;A	X,V;a4:u	G;Q	a1;a5:u	M;Q	a1

TEXT ·Fn27204(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	28(J),G;q(G)(F*1),G;D	24(J),N;A	G,S;AD$8,G;A(F)(N*1),N;A	N,52a;A	O,M;AC$2,O;A	H,V;A$-1,X;Q	a1;a0:A	M,N;t	X,N;D(d)(N*4),S;D-8(S),S;T$-4,O;T$2,H;A	52a,N
A	l1+12(FP),V
A	f,X;a1:A	H,d;q(d)(F*1),d;AD$6,d;Ak	G,d;AD$1,d;D	1(X),f;AD$16,N;D(O)(d*1),V;D-4(V),V;I	V,N;AJ	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	M,60a;A	f,56a;T$8,J;AC$16,V;A	52a,H;t	V,H;t	d,S;t	O,S;D	4(S),O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn27038(SB)
B	m+0(FP),F
B	32(F),F
A	l0+8(FP),G
T$32,G;R(F)(G*1),G;K	G,G;Z	a2;A	60a,J
A	l1+12(FP),H
D(H)(J*2),G;A	G,G;q(G)(F*1),O;A	O,N;AD$4,O;I	J,$3;BD	R9B;R	R9B,S;D(S)(O*1),O;D	4(O),O;A	56a,E;W	S,S;Q	a4;a2:A	56a,E
A E,r0+24(FP)
c
a3:D	2(f),H;a4:A	H,M;w	AL,V;q(M)(F*1),X;I	S,V;AK	a5;D-32768(X),V;Ag	V;C	O,d;A	H,f;B	d,H;AY	H,V;T	X,V;Q	a6;a5:C	O,d;A	H,V;B	d,H;A	X,f;AD	H,X;t	X,f;A	f,H;A	V,f;A	H,V;a6:AG	V,(F)(M*1);u	S;D-1(J),M;I	M,S;U	a3;q(G)(F*1),H;I	N,$32;SETCS	BL;R	BL,J;T	J,H;AG	H,(F)(G*1);Q	a2

TEXT ·Fn27271(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;B	F,56a;A	80(E),F;A	F,48a;D-592(F),G;A	G,80(E);T$-588,F;A	F,52a;D	1076(J),H;A	F,J;A$588,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB)
A	l1+12(FP),F
A	F,F;B	56a,G;A(G)(F*1),F;A	48a,N;D-508(N),S;A	F,(G)(S*1);A	F,S;s$-2,F;I	F,$10;U	a0;D-428(N),F;B$42949672962,O;B	O,(G)(F*1);D-444(N),F;A$1,(G)(F*1);D-12(N),F;A$2,(G)(F*1);D-395(N),F;AB$6,(G)(F*1);D-400(N),F;A$1,(G)(F*1);D-464(N),F;A$3,(G)(F*1);D-488(N),F;A$1,(G)(F*1);D-572(N),F;A$7,(G)(F*1);I	S,$10;U	a0;D-568(N),F;A$1,(G)(F*1);a0:
B	m+0(FP),E
A	l0+8(FP),J
A	52a,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn27249(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a1;W	E,E
A E,r0+16(FP)
c
a1:A	48a,H;A	H,80(F)
A E,r0+16(FP)
c

TEXT ·Fn2778(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),H;A	H,56a;D-32(H),F;A	F,60a;A	F,80(E);T$-4,H;A$1,O;A	O,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn2785(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ba;K	E,E;U	ak;B	32(F),G;B	·_consts+192(SB),O;A(G)(O*1),O;K	O,O;U	aj
A	l0+8(FP),O
D	8(O),N;R(N)(G*1),N;I	N,$10;U	a0;A	O,O;A(O)(G*1),J;D	16(J),O;R(O)(G*1),N;T$8,J;Q	a1;a0:A	O,J;a1:R	R8B,O;T$-2,O;C	O,O;k	O,$17;AJ	ah;AT ·Fn2778_jt170(SB),E;Q(E)(O*8);Y$0x0F;Y$0x1F;Y$0x80;j$0xB3DF6107;Y$0x0F;Y$0x1F;Y$0x80;j$0x4C209EF8;Q a2;Y$0x0F;Y$0x1F;Y$0x80;j$0xB3DF5BEE;Y$0x0F;Y$0x1F;Y$0x80;j$0x4C20A411;Q a3;Y$0x0F;Y$0x1F;Y$0x80;j$0xB3DC4E4A;Y$0x0F;Y$0x1F;Y$0x80;j$0x4C23B1B5;Q a4;Y$0x0F;Y$0x1F;Y$0x80;j$0xB90CE39D;Y$0x0F;Y$0x1F;Y$0x80;j$0x46F31C62;Q a5;Y$0x0F;Y$0x1F;Y$0x80;j$0xB90CD452;Y$0x0F;Y$0x1F;Y$0x80;j$0x46F32BAD;Q a6;Y$0x0F;Y$0x1F;Y$0x80;j$0xB90FCA2C;Y$0x0F;Y$0x1F;Y$0x80;j$0x46F035D3;Q a7;Y$0x0F;Y$0x1F;Y$0x80;j$0xB906B23E;Y$0x0F;Y$0x1F;Y$0x80;j$0x46F94DC1;Q a8;Y$0x0F;Y$0x1F;Y$0x80;j$0xB9183B94;Y$0x0F;Y$0x1F;Y$0x80;j$0x46E7C46B;Q a9;Y$0x0F;Y$0x1F;Y$0x80;j$0xB8F600B5;Y$0x0F;Y$0x1F;Y$0x80;j$0x4709FF4A;Q ae;Y$0x0F;Y$0x1F;Y$0x80;j$0xB91B536A;Y$0x0F;Y$0x1F;Y$0x80;j$0x46E4AC95;Q aa;Y$0x0F;Y$0x1F;Y$0x80;j$0xB912DE9C;Y$0x0F;Y$0x1F;Y$0x80;j$0x46ED2163;Q ab;Y$0x0F;Y$0x1F;Y$0x80;j$0xB912DCE9;Y$0x0F;Y$0x1F;Y$0x80;j$0x46ED2316;Q ac;Y$0x0F;Y$0x1F;Y$0x80;j$0xB91517D9;Y$0x0F;Y$0x1F;Y$0x80;j$0x46EAE826;Q ad;Y$0x0F;Y$0x1F;Y$0x80;j$0xB8F840BE;Y$0x0F;Y$0x1F;Y$0x80;j$0x4707BF41;Q af;Y$0x0F;Y$0x1F;Y$0x80;j$0xBE510F55;Y$0x0F;Y$0x1F;Y$0x80;j$0x41AEF0AA;Q ag;a2:A$8905609,E;Q	ai;a3:A$8879606,E;Q	ai;a4:A$8482294,E;Q	ai;a5:A$8524692,E;Q	ai;a6:A$8850815,E;Q	ai;a7:A$8423666,E;Q	ai;a8:A	J,O;A(O)(G*1),O;T$16,O;A(O)(G*1),O;T$4,O;A(O)(G*1),O;T$20,O;A	O,E;Q	ai;a9:A$8987399,E;Q	ai;aa:A$8952984,E;Q	ai;ab:A$8952703,E;Q	ai;ac:A$9017202,E;Q	ai;ad:A$9023364,E;Q	ai;ae:P Hp4(SB);Q	bc;af:A$8787396,E;Q	ai;ag:A$8524527,E;Q	ai;ah:A$8793884,E;ai:A	56a,H;D-16(H),O;A	E,(G)(O*1);T$-16,H;B	F,E;A$8752148,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13878(SB)
B	m+0(FP),F
I	40(F),$0;U	ba;A	56a,O;A$1,H;Q	b9;aj:A	56a,O;A$1,H;Q	b9;ak:A	56a,H;T$-8,H;B	F,E
A	l1+12(FP),J
A$2,O;A$1,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn2785(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ba;B	32(F),G;K	E,E;U	b5;B	·_consts+192(SB),O;A(G)(O*1),O;K	O,O;U	b4
A	l1+12(FP),O
D	8(O),N;R(N)(G*1),N;I	N,$10;U	al;A	O,O;A(O)(G*1),H;D	16(H),O;R(O)(G*1),N;T$8,H;Q	am;al:A	O,H;am:R	R8B,O;T$-2,O;C	O,O;k	O,$17;AJ	b2;AT ·Fn2778_jt533(SB),E;Q(E)(O*8);Y$0x0F;Y$0x1F;Y$0x80;j$0x99D78553;Y$0x0F;Y$0x1F;Y$0x80;j$0x66287AAC;Q an;Y$0x0F;Y$0x1F;Y$0x80;j$0x99DAA08F;Y$0x0F;Y$0x1F;Y$0x80;j$0x66255F70;Q ao;Y$0x0F;Y$0x1F;Y$0x80;j$0x99DA9B76;Y$0x0F;Y$0x1F;Y$0x80;j$0x66256489;Q ap;Y$0x0F;Y$0x1F;Y$0x80;j$0x99D18388;Y$0x0F;Y$0x1F;Y$0x80;j$0x662E7C77;Q aq;Y$0x0F;Y$0x1F;Y$0x80;j$0x99D4A22A;Y$0x0F;Y$0x1F;Y$0x80;j$0x662B5DD5;Q ar;Y$0x0F;Y$0x1F;Y$0x80;j$0x99D49645;Y$0x0F;Y$0x1F;Y$0x80;j$0x662B69BA;Q as;Y$0x0F;Y$0x1F;Y$0x80;j$0x99E30E91;Y$0x0F;Y$0x1F;Y$0x80;j$0x661CF16E;Q at;Y$0x0F;Y$0x1F;Y$0x80;j$0x94E0E22E;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B1F1DD1;Q au;Y$0x0F;Y$0x1F;Y$0x80;j$0x94D8742C;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B278BD3;Q az;Y$0x0F;Y$0x1F;Y$0x80;j$0x94E0E747;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B1F18B8;Q av;Y$0x0F;Y$0x1F;Y$0x80;j$0x94DDC1D9;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B223E26;Q aw;Y$0x0F;Y$0x1F;Y$0x80;j$0x94DB8A4F;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B2475B0;Q ax;Y$0x0F;Y$0x1F;Y$0x80;j$0x94DB9634;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B2469CB;Q ay;Y$0x0F;Y$0x1F;Y$0x80;j$0x94D586D1;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B2A792E;Q b0;Y$0x0F;Y$0x1F;Y$0x80;j$0x94D26EFB;Y$0x0F;Y$0x1F;Y$0x80;j$0x6B2D9104;Q b1;an:A$8905609,E;Q	b3;ao:A$8879606,E;Q	b3;ap:A$8482294,E;Q	b3;aq:A$8524692,E;Q	b3;ar:A$8850815,E;Q	b3;as:A$8423666,E;Q	b3;at:A	H,O;A(O)(G*1),O;T$16,O;A(O)(G*1),O;T$4,O;A(O)(G*1),O;T$20,O;A	O,E;Q	b3;au:A$8987399,E;Q	b3;av:A$8952984,E;Q	b3;aw:A$8952703,E;Q	b3;ax:A$9017202,E;Q	b3;ay:A$9023364,E;Q	b3;az:P Hp4(SB);Q	bb;b0:A$8787396,E;Q	b3;b1:A$8524527,E;Q	b3;b2:A$8793884,E;b3:A	60a,H;A	H,O;A	E,(G)(O*1);B	F,E;A$8752148,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13878(SB)
B	m+0(FP),F
I	40(F),$0;U	ba;A	56a,O;A$1,H;Q	b9;b4:A	56a,O;A$1,H;Q	b9;b5:A	56a,O;D-4(O),N;A(N)(G*1),J;D-8(O),N;A(N)(G*1),H;D	8(J),N;A(G)(N*1),N;D	8(H),S;A(G)(S*1),G;I	G,N;Z	b6;I	N,$1;A$1,H;A$-1,J;AW	J,H;Q	b8;b6:I	N,$1;U	b7;B	F,E;A	J,F;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn31599(SB);C 16a,E
B	m+0(FP),F
A	56a,O;A	E,H;Q	b8;b7:B	F,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn31599(SB);C 16a,E
B	m+0(FP),F
A	56a,O;A	E,H;b8:K	H,H;BC	CL;Ay	BL;R	BL,J;R	CL,H;t	J,H;b9:A	O,80(F);A	H,E
A E,r0+16(FP)
c
ba:W	E,E
A E,r0+16(FP)
c
bb:Q	bb;bc:Q	bc

TEXT ·Fn28498(SB),$16-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(E),F;A	N,M;AC$2,N;T	J,J;W	E,E;W	V,V;Q	a1;a0:D(O)(M*4),O;D(G)(M*4),G;D(X)(H*2),J;u	E;a1:I	S,E;Z	a4;A	E,4a;A	J,X;W	d,d;Q	a3;a2:D(d)(O*1),f;A	f,f;A(f)(F*1),f;D(d)(G*1),S;A	S,S;A(S)(F*1),S;A	J,E;q(F)(E*1),E;Ak	E,S;t	S,f;A	f,E;AY$31,f;W	f,E;t	f,E;D	2048(E),f;AD$12,f;T	f,V;T$4,d;T$2,J;A	4a,E
A	l5+28(FP),S
a3:I	d,N;U	a2;Q	a0;a4:A	V,E
A E,r0+32(FP)
c

TEXT ·Fn28575(SB),$0-40
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(E),F;T	O,O;T	J,J;K	S,S;A$0,M;Ac	S,M;K	N,N;A$0,S;Ac	N,S;W	E,E;W	N,N;Q	a1;a0:D(O)(G*2),O;D(J)(H*2),J;u	E;A	V,S;a1:I	E,M;Z	a4;A	S,V;W	X,X;Q	a3;a2:D(J)(X*1),d;A	d,d;q(d)(F*1),d;D(X)(O*1),f;A	f,f;q(f)(F*1),f;t	f,d;Ak	d,d;A	d,d;n	d,N;AM	S;T$2,X;a3:K	S,S;U	a2;Q	a0;a4:B	N,E
B E,r0+32(FP)
c

TEXT ·Fn29202(SB),$16-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(E),F;K	S,S;A$0,M;Ac	S,M;K	N,N;A$0,S;Ac	N,S;A	S,4a;W	E,E;W	N,N;Q	a1;a0:D(X)(H*2),J;D(d)(G*2),O;u	E;A	V,S;a1:I	E,M;Z	a4;A	S,V;A	J,X;A	O,d;Q	a3;a2:A	O,f;q(f)(F*1),f;A	J,V;q(V)(F*1),V;t	V,f;A	f,V;AY$31,f;W	f,V;t	f,V;T	V,N;T$2,O;T$2,J;AM	S;A	4a,V;a3:K	S,S;U	a2;Q	a0;a4:A	N,E
A E,r0+32(FP)
c

TEXT ·Fn29524(SB),$48-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AF l2+16(FP),X0
B	32(E),F;I	J,$8;U	a0;A$25073424,E;Q	a2;a0:I	J,$10;U	a1;A$25073936,E;Q	a2;a1:I	J,$12;U	a6;A$25074448,E;a2:K	H,H;AV	a3;A	H,G;Q	a4;a3:A	H,G;W	H,H;a4:I	H,$255;Aa	a5;A$255,H;a5:D(E)(H*2),H;A	H,H;q(F)(H*1),H;Q	a7;a6:A	H,G;A$65535,H;a7:AO	H,H;BE	X1,X1;CVTSL2SD	H,X1;SQRTSD	X0,X2;DIVSD	X2,X1;R	Sse41(SB),O;K	O,O;Z	a8;ROUNDSD$0,X1,X0;Q	a9;a8:
A	J,l0+8(FP)
A	G,28a;B	F,32a;A	H,24a;Ar	X1,X0;AF X0,(g);P ·gcasmMathRoundToEven(SB);AF 8a,X0;A	24a,H;B	32a,F
A	l0+8(FP),J
A	28a,G;a9:Al	X0,X0;U	aa;JPC	ab;aa:W	O,O;Q	ae;ab:AF	·gcf64_c1e0000000000000(SB),X1;Al	X0,X1;AI	ac;A$-2147483648,O;Q	ae;ac:AF	·gcf64_41e0000000000000(SB),X1;Al	X1,X0;AI	ad;A$2147483647,O;Q	ae;ad:CVTTSD2SL	X0,O;ae:I	O,H;Z	ai;AK	ag;K	G,G;AV	af;A	G,E;Q	ax;af:A	G,E;Q	ak;ag:I	G,$254;AQ	ah;A	G,E;Q	am;ah:A	G,E;Q	ak;ai:W	E,E;aj:
A E,r0+24(FP)
c
ak:t	E,G;A	G,E;Q	aj;al:A	S,G;am:D	1(G),H;I	J,$8;U	an;A$25073424,N;Q	ap;an:I	J,$10;U	ao;A$25073936,N;Q	ap;ao:I	J,$12;U	at;A$25074448,N;ap:K	H,H;AV	aq;A	H,S;Q	ar;aq:A	H,S;W	H,H;ar:I	H,$255;Aa	as;A$255,H;as:D(N)(H*2),H;A	H,H;q(H)(F*1),H;Q	au;at:A	H,S;A$65535,H;au:I	G,$253;AQ	av;AO	H,H;I	O,H;AQ	al;A	S,G;Q	ak;av:A	S,G;Q	ak;aw:A	S,G;ax:D-1(G),H;I	J,$8;U	ay;A$25073424,N;Q	b0;ay:I	J,$10;U	az;A$25073936,N;Q	b0;az:I	J,$12;U	b4;A$25074448,N;b0:K	H,H;AV	b1;A	H,S;Q	b2;b1:A	H,S;W	H,H;b2:I	H,$255;Aa	b3;A$255,H;b3:D(N)(H*2),H;A	H,H;q(H)(F*1),H;Q	b5;b4:A	H,S;A$65535,H;b5:I	G,$2;AI	b6;AO	H,H;I	O,H;Aa	aw;A	S,G;Q	ak;b6:A	S,G;Q	ak

TEXT ·Fn29535(SB),$56-36
L
B m+0(FP),E
C l0+8(FP),J
AF l1+16(FP),X0
AF l2+24(FP),X1
C l3+32(FP),H
B	32(E),E;B	·_consts+2464(SB),F;T	J,F;R(E)(F*1),F;AF	·gcf64_c02dffffde7210bf(SB),X2;Al	X2,X1;AJ	a0;AF	·gcf64_c02dffffde7210bf(SB),X1;a0:AF	·gcf64_402fffffde7210bf(SB),X2;Al	X1,X2;AJ	a1;AF	·gcf64_402fffffde7210bf(SB),X1;a1:AF	·gcf64_402f000000000000(SB),X2;Ah	X1,X2;Ah	X2,X2;R	Sse41(SB),J;K	J,J;Z	a2;ROUNDSD$1,X2,X1;Q	a3;a2:
AF	X0,l1+16(FP)
A	H,l3+32(FP)
B	E,40a;AF	X2,32a;A	F,28a;Ar	X2,X0;AF X0,(g);P ·gcasmMathFloor(SB);AF 8a,X0;B	40a,E
A	l3+32(FP),H
A	28a,F;AF	32a,X2;Ar	X0,X1
AF	l1+16(FP),X0
a3:Al	X1,X1;U	a4;JPC	a5;a4:W	J,J;Q	a8;a5:AF	·gcf64_c1e0000000000000(SB),X3;Al	X1,X3;AI	a6;A$-2147483648,J;Q	a8;a6:AF	·gcf64_41e0000000000000(SB),X3;Al	X3,X1;AI	a7;A$2147483647,J;Q	a8;a7:CVTTSD2SL	X1,J;a8:A	F,G;AC$9,F;D(F)(G*8),F;D(F)(J*8),F;B	·_consts+2472(SB),G;D(F)(G*1),G;D-8(G),G;A	G,G;AF(E)(G*1),X1;B	·_consts+2480(SB),G;D(F)(G*1),G;D-8(G),G;A	G,G;AF(E)(G*1),X3;B	·_consts+2488(SB),G;D(F)(G*1),G;D-8(G),G;A	G,G;AF(E)(G*1),X4;B	·_consts+2496(SB),G;D(F)(G*1),F;D-8(F),F;A	F,F;AF(E)(F*1),X5;A	H,F;T$8,H;BE	X6,X6;CVTSL2SD	J,X6;Av	X6,X2;AF	·gcf64_3fe0000000000000(SB),X6;Ad	X2,X6;Ar	X1,X7;Av	X3,X1;AF	·gcf64_4008000000000000(SB),X8;Ad	X8,X1;Ah	X4,X1;Av	X5,X1;Ad	X2,X1;AF	·gcf64_4010000000000000(SB),X9;Ad	X3,X9;Ar	X5,X10;Ah	X5,X5;AF	·gcf64_c014000000000000(SB),X11;Ad	X7,X11;Ah	X11,X5;Ah	X9,X5;Av	X4,X5;Ah	X1,X5;Ad	X2,X5;Av	X10,X3;Ah	X3,X5;Ad	X6,X5;Ah	X5,X7;AF	X7,(E)(F*1);B	·_consts+2504(SB),F;B	·_consts+2512(SB),G;B	·_consts+2520(SB),O;B	·_consts+2528(SB),N;AF	·gcf64_4030000000000000(SB),X1;Al	X1,X0;A$0,S;A$520,M;BF	M,S;D(S)(J*8),J;D(J)(F*1),F;D-8(F),F;A	F,F;AF(E)(F*1),X0;D(J)(G*1),F;D-8(F),F;A	F,F;AF(E)(F*1),X1;D(J)(O*1),F;D-8(F),F;A	F,F;AF(E)(F*1),X3;D(J)(N*1),F;D-8(F),F;A	F,F;AF(E)(F*1),X4;Ar	X0,X5;Av	X1,X0;Ad	X0,X8;Ah	X3,X8;Av	X4,X8;Ad	X2,X8;AF	·gcf64_4010000000000000(SB),X0;Ad	X1,X0;Ar	X4,X7;Ah	X4,X4;AF	·gcf64_c014000000000000(SB),X9;Ad	X5,X9;Ah	X9,X4;Ah	X0,X4;Av	X3,X4;Ah	X8,X4;Ad	X2,X4;Av	X7,X1;Ah	X1,X4;Ad	X6,X4;Ah	X4,X5;AF	X5,(E)(H*1)
c

TEXT ·Fn29597(SB),$104-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;A	80(E),N;D-16(N),S;A	S,80(E);B	·_consts+2536(SB),M;T	J,M;A(M)(F*1),M;I	M,$10;Z	a0;K	G,G;Z	a1;I	M,$11;Z	a5;Q	a1;a0:K	G,G;U	a5;a1:B	·_consts+2544(SB),M;T	J,M;A(F)(M*1),M;I	M,$3;U	a6;B	·_consts+2552(SB),M;T	J,M;R(M)(F*1),M;A	J,V;B	·_consts+2560(SB),X;T	J,X;R(X)(F*1),X;T(F)(V*1),X;D	256(X),V;R(V)(F*1),V;s$254,V;K$253,M;AR	R10B;R	R10B,M;I	V,$2;AR	R11B;R	R11B,V;AA	V,M;K	M,M;U	a6
B	E,m+0(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	N,56a;A	S,68a;B	·_consts+2568(SB),M;T	H,M;A(M)(F*1),M;A(F)(M*1),M;R(M)(F*1),M;B	·_consts+2576(SB),V;T	M,V;B	·_consts+2584(SB),X;T	X,M;B	·_consts+2592(SB),X;T	H,X;A(X)(F*1),X;T$140,X;R(X)(F*1),X;D-8(N),d;A	d,64a;R(V)(F*1),G;A	G,84a;R(M)(F*1),M;A	M,80a;AE$3,X;y	a2;B	·_consts+2600(SB),N;T	H,N;A(N)(F*1),N;A	N,72a;D	252(H),N;A(F)(N*1),N;D	268(H),S;A(F)(S*1),H;D(N)(N*1),J;A	M,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn28199(SB);B 24a,E
B	m+0(FP),F
B	32(F),N
A	l1+12(FP),S
D	24(S),M;T$40,S;A	72a,V;D(V)(V*1),V;D-16(V),V;A	V,60a;C	V,H;A$1,V;AC	H,V;AD$1,V;A	V,76a;A	68a,V;A	V,V;B	V,88a;B	E,(N)(V*1);A(M)(N*1),M;A(S)(N*1),H;D(M)(M*1),J;B	F,E;A	80a,O;A	84a,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn28199(SB);B 24a,E
B	m+0(FP),F
B	32(F),N;A	64a,S;A	S,M;B	E,(N)(M*1);B	88a,V;B(V)(N*1),X;A	76a,d;n	d,X;A	60a,f;A	f,H;Aw	H,X;B	X,(N)(V*1);B(M)(N*1),M;n	d,M;Aw	H,M;Q	a3;a2:D	252(H),N;A(F)(N*1),J;D	268(H),N;A(F)(N*1),H;A	M,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn28198(SB);B 24a,E
B	m+0(FP),F
B	32(F),N;A	68a,S;A	S,S;B	E,(N)(S*1)
A	l1+12(FP),S
D	24(S),M;A(M)(N*1),J;T$40,S;A(S)(N*1),H;B	F,E;A	80a,O;A	84a,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn28198(SB);B 24a,E
B	m+0(FP),F
B	32(F),N;A	64a,S;B	E,M;a3:A	S,E;B	M,(N)(E*1);A	56a,E;D-8(E),H;B(H)(N*1),H;A	68a,J;A	J,J;B(N)(J*1),J;k	J,H;Aa	a4;A	E,N;B	F,E;Q	a6;a4:
A	l2+16(FP),G
A	G,G;Au	J,H;v$7,H;n	H,(N)(G*1);A	E,N;B	F,E;Q	a6;a5:A	O,H;B(H)(F*1),J;B	J,G;Aw$3,J;n	G,J;B	J,(F)(H*1);a6:A	N,80(E)
c

TEXT ·Fn29606(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
D-17(H),F;R	DL,F;B	32(E),G;I	F,$7;z	a2;A	O,F;s$7,O;I	H,$16;Z	a1;D(J)(O*8),O;B	·_consts+2624(SB),N;T	N,O;A(O)(G*1),O;I	H,$15;U	a0;s$8,F;D(J)(F*1),H;B	·_consts+2632(SB),F;T	F,H;A(H)(G*1),H;D(H)(O*1),E
A E,r0+24(FP)
c
a0:A	F,N;AD$1,F;s$120,F;T	J,F;B	·_consts+2640(SB),S;s$8,N;T	N,J;B	·_consts+2648(SB),N;T	N,J;A(J)(G*1),J;D(J)(O*1),E;I	H,$13;AP	CL;R	CL,H;D(F)(H*4),H;T	S,H;T(G)(H*1),E
A E,r0+24(FP)
c
a1:D(J)(O*8),H;B	·_consts+2616(SB),F;T	F,H;A(H)(G*1),E
A E,r0+24(FP)
c
a2:AC$5,O;D(O)(J*1),H;D(H)(F*4),H;B	·_consts+2608(SB),F;T	F,H;A(H)(G*1),E
A E,r0+24(FP)
c

TEXT ·Fn29707(SB),$72-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;D	4(J),G;AG$4098,(F)(G*1);A	J,G;A$0,(F)(G*1);A$8,H;Q	a1;a0:D(H)(J*1),G;A	G,G;AB$0,(F)(G*1);T$80,H;a1:I	H,$8408;U	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	F,56a;D	8408(J),G;W	H,H;Q	a3;a2:T$80,H;T$4,G;a3:I	H,$3840;Z	a4;A	G,N;A(N)(F*1),N;K	N,N;Z	a2;D(J)(H*1),S;D	64(S),S;A	S,S;A(S)(F*1),S;D(J)(H*1),M;D	60(M),M;A	M,M;A(M)(F*1),M;Ak	M,S;Am$200,S,O;K	O,O;Z	a2;A	G,48a;A	H,52a;A	N,J;W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB)
B	m+0(FP),E
A	52a,H;B	56a,F
A	l0+8(FP),J
A	48a,G;Q	a2;a4:
c

TEXT ·Fn29828(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;A	96(E),N;A	F,S;t	N,F;I	F,$65536;AK	a0;P Hp4(SB);Q	a7;a0:B	32(E),F;D-32(S),N;A	N,80(E);D	104(J),N;A(F)(N*1),S;K	S,S;Z	a3;K	O,O;AV	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	N,68a;D	16(H),S;D	36(H),M;A(S)(F*1),S;A	S,56a;A(M)(F*1),M;A	M,60a;Q	a2;a1:B	32(G),S;B	G,E
A	l0+8(FP),J
A	68a,N;A	60a,M;A	F,O;B	S,F;a2:A	O,64a;D	16(J),S;D	8(J),V;A(V)(F*1),H;D	60(M),V;A(V)(F*1),O;A	J,V;A(V)(F*1),G;A	H,V;t	O,V;T(F)(S*1),V;t	H,O;Ak	G,O;T(F)(N*1),O;A	M,J;A	V,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn30187(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),G
A	l1+12(FP),J
D	52(J),N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	a6;B	56(E),N;v$4,G;B(N)(G*1),S;B	8(N)(G*1),F;B	Ty5(SB),G;k	S,G;U	a5;B(F),G;A	56a,N
A	l2+16(FP),S
D(S)(N*1),H;A	64a,O;t	O,H;r$-32;P	G;r$32
B	m+0(FP),G
I	40(G),$0;U	a4;A	64a,F;t	E,F;K	F,F;AQ	a1;B	G,E;a3:T$32,80(E);W	E,E
A E,r0+24(FP)
c
a4:W	E,E
A E,r0+24(FP)
c
a5:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:Q	a7

TEXT ·Fn29912(SB),$0-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;D-25(J),H;A	H,H;R(H)(E*1),H;D-26(J),F;A	F,F;R(F)(E*1),F;D-27(J),G;A	G,G;R(G)(E*1),G;D-28(J),O;A	O,O;R(O)(E*1),O;D-29(J),N;A	N,N;R(N)(E*1),N;D-30(J),S;A	S,S;R(S)(E*1),S;D-32(J),M;A	M,M;R(M)(E*1),M;D-31(J),V;A	V,V;R(V)(E*1),V;T	V,M;T	M,S;T	S,N;T	N,O;T	O,G;T	G,F;D(H)(F*1),H;D	4(H),H;s$65528,H;AD$3,H;B$72340172838076673,F;An	F,H;D	224(J),F;B	H,(E)(F*1);D	192(J),F;B	H,(E)(F*1);D	160(J),F;B	H,(E)(F*1);D	128(J),F;B	H,(E)(F*1);D	96(J),F;B	H,(E)(F*1);D	64(J),F;B	H,(E)(F*1);D	32(J),F;B	H,(E)(F*1);A	J,F;B	H,(E)(F*1)
c

TEXT ·Fn30008(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;D	12(J),F;D	8(J),G;A(G)(H*1),G;A(F)(H*1),F;K	G,G;AQ	a0;A$5,E;Q	a9;a0:K	F,F;AQ	a1;A$5,E;Q	a9;a1:A	F,40a;A	G,44a;D	4(J),O;A(O)(H*1),O;K	O,O;Z	a2;I	O,$4;U	a8;a2:
B	E,m+0(FP)
A	J,l0+8(FP)
D	52(J),F;A	F,52a;D	160(J),F;A	F,48a;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),F;A	52a,G;B$0,(F)(G*1);A	48a,O;A$0,(F)(O*1);A	40a,N;C	N,J;A	44a,N;C	N,S;An	S,J;n$31,J;B	J,S;v$2,S;A$2147418112,E;B	F,M;W	F,F;DIVQ	J;A$4294967295,F;k	F,S;y	a3;W	E,E;Q	a5;a3:k	E,$4;y	a4;W	E,E;Q	a5;a4:AC$2,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn38022(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	52a,G;A	48a,O;A	44a,N;B	F,M;a5:K	E,E;U	a7
A	l0+8(FP),H
T$92,H;A(M)(H*1),F;K	F,F;U	a6;A$1,(M)(H*1);a6:W	E,E
A E,r0+16(FP)
c
a7:
A	l0+8(FP),H
T$56,H;A	N,(M)(H*1);A	E,(M)(O*1);D	31(E),H;s$-32,H;A	H,(M)(G*1);A$1,E
A E,r0+16(FP)
c
a8:A$4,E;a9:D	92(J),F;A(F)(H*1),J;K	J,J;U	aa;A	E,(H)(F*1);aa:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn30185(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;A	G,G;A	O,O;A(G)(F*1),N;A(O)(F*1),S;K	H,H;AV	a0;K	S,S;U	a0;A	H,M;C	N,V;C	J,X;An	V,X;AT(M)(X*1),E;AT-1(E),E;B	F,S;W	F,F;DIVQ	M;B	S,F;B	E,S;a0:K	J,J;AV	a1;K	N,N;U	a1;A	J,J;C	S,M;C	H,H;An	M,H;AT(J)(H*1),E;AT-1(E),E;B	F,H;W	F,F;DIVQ	J;B	H,F;B	E,N;a1:D-1073741824(S),H;I	H,$-1073741823;y	a2;W	H,H;Q	a4;a2:D-1073741824(N),H;I	H,$-1073741823;AI	a3;A	S,(F)(O*1);A	N,(F)(G*1);a3:SETCC	CL;R	CL,H;a4:A	H,E
A E,r0+24(FP)
c

TEXT ·Fn30346(SB),$40-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	a8;a0:B	32(E),G;D-32(N),O;A	O,80(E);D	332(J),O;D	364(J),N;A(N)(G*1),N;T$16,N;n	G,N;C(N),N;B	64(E),S;A(O)(G*1),G;k	S,N;z	a7;B	56(E),O;v$4,N;B(O)(N*1),S;B	8(O)(N*1),F;B	Ty7(SB),O;k	S,O;U	a6
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,28a;B(F),H;P	H
B	m+0(FP),H
I	40(H),$0;U	a5;B	32(H),E;A	28a,F;D	32(F),J;A(J)(E*1),G;K	G,G;U	a1;A$2,(E)(J*1)
A	l0+8(FP),J
T$184,J;A(J)(E*1),J;K	J,J;U	a4;D	44(F),J;u(E)(J*1);Q	a4;a1:I	G,$1;U	a2;A$2,(E)(J*1);Q	a4;a2:I	G,$2;U	a4
A	l0+8(FP),G
T$184,G;A(G)(E*1),G;K	G,G;Z	a3;A$1,(E)(J*1);a3:D	44(F),J;u(E)(J*1);a4:T$36,F;u(E)(F*1);T$32,80(H)
c
a5:
c
a6:B	S,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:AN	E,E;Q	a8

TEXT ·Fn3035(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),F;A	F,48a;T$-48,F;A	F,52a;A	F,80(E);A$9257369,J;A$10,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11941(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a0;A	E,44a;B	F,E;A$9247308,J;A$13,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11941(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a0;A	E,40a;B	F,E;B E,(g);P ·gcasmFwdFn9005(SB)
B	m+0(FP),E
I	40(E),$0;U	a0;B	32(E),F;A	48a,H;D-12(H),G;A$9066992,(F)(G*1);D-16(H),G;A$8466208,(F)(G*1);T$-16,H;A$2,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),E
I	40(E),$0;U	a0;B	32(E),F;A	44a,G;A	G,G;A(G)(F*1),G;A	48a,H;D-32(H),O;A$8727565,(F)(O*1);D-28(H),O;T$20,G;A	G,(F)(O*1);T$-32,H;A$2,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),E
I	40(E),$0;U	a0;B	32(E),F;A	40a,G;A	G,G;A(G)(F*1),G;A	52a,H;A	H,O;A$8740890,(F)(O*1);A	48a,O;T$-44,O;T$20,G;A	G,(F)(O*1);A$2,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9007(SB)
B	m+0(FP),E
I	40(E),$0;U	a0;B E,(g);P ·gcasmFwdFn9008(SB)
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn11006(SB)
B	m+0(FP),H
I	40(H),$0;Z	a1;a0:
c
a1:A	48a,E;A	E,80(H)
c

TEXT ·Fn30377(SB),$56-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
A	80(E),S;A	96(E),M;A	S,V;t	M,S;I	S,$65536;AK	a0;P Hp4(SB);Q	a7;a0:B	32(E),S;D-32(V),M;A	M,80(E);D	60(J),M;A(M)(S*1),V;K	V,V;AV	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	O,l2+16(FP)
A	N,l4+24(FP)
A	M,44a;D	356(J),V;A(V)(S*1),V;D	68(J),X;A(X)(S*1),X;T$28,V;W	F,F;Q	a3;a1:T$32,80(E)
c
a2:A	36a,H;T$4,H;A	32a,G;T$4,G;A	40a,X;T$84,X;A	28a,V;T$4,V
A	l0+8(FP),J
A	l2+16(FP),O
A	S,F;B	N,S
A	l4+24(FP),N
a3:A	H,36a;A	G,32a;A	V,28a;A	H,d;A	G,f;D	12(X),G;A	G,G;A	V,V;n	S,V;C(V),V;B	64(E),H;A(d)(S*1),d;A(f)(S*1),f;A(G)(S*1),S;k	H,V;z	a6;B	56(E),H;v$4,V;B(H)(V*1),G;B	8(H)(V*1),V;B	Ty11(SB),M;k	G,M;U	a5;A	X,40a;A	F,24a;B(V),M;D(d)(O*4),O;Ak	N,S;D(f)(S*4),G;A	X,H;B	V,F;P	M
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),N;A	24a,S;u	S;A	44a,M;A(M)(N*1),V;I	V,S;AQ	a2;Q	a1;a4:
c
a5:B	G,E;B	M,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:Q	a7

TEXT ·Fn30711(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	364(J),G;D	200(J),N;A(N)(F*1),S;A(G)(F*1),G;A	G,56a;K	S,S;Z	a1;D	76(G),S;A(S)(F*1),M;K	M,M;U	a0
A	H,l1+12(FP)
A	N,68a;A	S,64a;T$80,G;A	G,60a;A(G)(F*1),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30714(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),F;A	60a,G;A(G)(F*1),N;u	N;s$7,N;A	N,(F)(G*1);A	68a,G;A(G)(F*1),M
A	l1+12(FP),H
A	l0+8(FP),J
A	56a,G;A	64a,S;a0:D-1(M),N;A	N,(F)(S*1);a1:D	272(J),N;A(N)(F*1),S;K	S,S;AV	a2;A	N,68a;D	328(J),S;n	F,S;C(S),S;B	S,72a;W	O,O;Q	a4;a2:A$1,E
A E,r0+16(FP)
c
a3:A	52a,H;T$4,H
A	l0+8(FP),J
B	72a,S;A	G,O;A	56a,G;a4:A	H,52a;A	O,48a;A	H,N;A(F)(N*1),N;n	N,F;AO(F),O;D	212(G),F;B	S,H;AD	H,O;s$1,O;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn30715(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),F;A	48a,G;u	G;A	68a,N;A(N)(F*1),S;I	S,G;AQ	a3;Q	a2;a5:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn30744(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	ae;a0:B	32(E),G;D-16(N),O;A	O,80(E);D-8(N),O;A	J,(G)(O*1);D	20(H),O;D	12(H),S;n	G,S;C(S),S;B	64(E),M;A(O)(G*1),G;k	M,S;z	ad;B	56(E),O;v$4,S;B(S)(O*1),M;B	8(S)(O*1),F;B	Ty6(SB),J;k	M,J;U	ac
B	E,m+0(FP)
A	H,l1+12(FP)
A	N,52a;A	G,40a;B(F),H;D-8(N),J;A	J,48a;P	H
B	m+0(FP),H
I	40(H),$0;U	a8;B	32(H),G
A	l1+12(FP),O
D	4(O),N;A	N,44a;A(N)(G*1),S;K	S,S;U	a1;A	E,32a;B	G,56a;A	S,28a;P ·gcasmH259(SB);A	28a,E;K	E,E
B	m+0(FP),H
B	56a,G
A	l1+12(FP),O
A	44a,N;A	E,S;A	32a,E;a1:Z	ab;W	F,F;DIVL	S;A	40a,S;D(S)(F*4),M;A	M,V;A(V)(G*1),V;K	V,V;Z	a7;Q	a3;a2:B	G,H;B	O,G;A	N,M
A	l1+12(FP),O
A	44a,N;a3:D	16(O),X;n	X,G;C(G),G;B	64(H),X;k	X,G;z	aa;B	56(H),X;v$4,G;B(G)(X*1),E;B	8(G)(X*1),F;B	Ty10(SB),J;k	E,J;U	a9;A	M,36a;B(F),G;B	H,E;A	V,J;A	48a,H;P	G
B	m+0(FP),G
I	40(G),$0;U	a8;B	32(G),O;K	E,E;U	a6;A	36a,N;T$-4,N;A	40a,S;I	S,N;z	a4;A	44a,M;A(M)(O*1),V;D(S)(V*4),N;D-4(N),N;Q	a5;a4:A	44a,M;a5:A	N,V;A(V)(O*1),V;K	V,V;U	a2;B	G,H;B	O,G;A	N,M;Q	a7;a6:B	G,H;B	O,G;A	36a,M;a7:A	M,F;A(G)(F*1),F;A	52a,J;A	J,80(H);D	4(F),H;K	F,F;A$0,E;l	H,E
A E,r0+16(FP)
c
a8:W	E,E
A E,r0+16(FP)
c
a9:B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:P	Tdiv(SB);ac:B	M,E;B	Ty1(SB),H;P	Tsig(SB);ad:P	Tbnd(SB);ae:AN	E,E;Q	ae

TEXT ·Fn30801(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),N;A	96(E),S;A	N,M;t	S,N;I	N,$65536;AK	a0;P Hp4(SB);Q	a8;a0:B	32(E),N;D-32(M),S;A	S,80(E);D	4(J),S;A(S)(N*1),S;D	8(J),M;A(M)(N*1),V;I	V,S;y	a4
B	E,m+0(FP)
A	O,l2+16(FP)
A	M,60a;A	V,52a;D	20(J),X;A(X)(N*1),X;K	X,X;Z	a2;B	64(E),N;C	X,S;k	N,S;z	a7;B	56(E),N;v$4,S;B(N)(S*1),X;B	8(N)(S*1),F;B	Ty0(SB),N;k	X,N;U	a6;B(F),N;A	O,G;A	H,O;A	V,H;r$-24;P	N;r$24
B	m+0(FP),N
I	40(N),$0;U	a1;B	32(N),H
A	l2+16(FP),O
A	60a,M;A	52a,V;A	E,F;B	N,E;B	H,N;Q	a3;a1:W	E,E
A E,r0+24(FP)
c
a2:t	V,S;I	O,S;A	O,F;BF	S,F;K	O,O;Z	a3;K	F,F;Z	a3;B	N,64a;A	F,56a;A	J,G;A(G)(N*1),G;T	V,G;A	H,J;A	G,H;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB)
B	m+0(FP),E
A	l2+16(FP),O
A	60a,M;A	52a,V;A	56a,F;B	64a,N;a3:D(F)(V*1),H;A	H,(N)(M*1);I	O,F;A$0,H;A$85,F;BF	F,H;Q	a5;a4:A$85,H;a5:T$32,80(E);A	H,E
A E,r0+24(FP)
c
a6:B	X,E;B	N,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:Q	a8

TEXT ·Fn30827(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),O;A	96(E),N;A	O,S;t	N,S;I	S,$65536;AK	a0;P Hp4(SB);Q	a9;a0:B	32(E),N;D-16(O),S;A	S,80(E);D-1(O),S;AB$0,(N)(S*1);D	8(J),M;A(M)(N*1),V;D	4(J),X;A(N)(X*1),X;I	X,V;AJ	a1;A$85,F;Q	a6;a1:D	20(J),X;A(X)(N*1),X;K	X,X;Z	a4;B	64(E),N;C	X,X;k	N,X;z	a8;B	56(E),N;v$4,X;B(N)(X*1),d;B	8(N)(X*1),F;B	Ty0(SB),N;k	d,N;U	a7
B	E,m+0(FP)
A	H,l1+12(FP)
A	O,28a;A	S,36a;A	M,32a;B(F),N;AM	O;A	V,H;A$1,G;P	N
B	m+0(FP),N
I	40(N),$0;U	a3;B	32(N),H;I	E,$1;Z	a2;B	N,E;A	28a,O;A	36a,S;B	H,N;A$85,F
A	l1+12(FP),H
Q	a6;a2:A	32a,F;A(F)(H*1),V;B	N,E;A	28a,O;A	36a,S;A	F,M;B	H,N
A	l1+12(FP),H
Q	a5;a3:W	E,E
A E,r0+16(FP)
c
a4:A	J,F;A(F)(N*1),F;T	V,F;A	F,F;R(N)(F*1),F;AB	DL,(N)(S*1);a5:D	1(V),F;A	F,(N)(M*1);W	F,F;a6:A	H,H;A	F,(N)(H*1);R(N)(S*1),H;A	O,80(E);A	H,E
A E,r0+16(FP)
c
a7:B	d,E;B	N,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:AN	E,E;Q	a9

TEXT ·Fn30874(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;D	176(J),F;A(H)(F*1),G;D	10(G),O;D	180(J),N;A(H)(N*1),N;I	N,O;AI	a0;A	G,N;q(N)(H*1),N;A	N,S;AC$8,N;AD$8,S;AA	N,S;D	32(J),N;AG	S,(H)(N*1);D	2(G),N;q(N)(H*1),N;D	36(J),S;A	N,M;AC$8,N;AD$8,M;AA	N,M;D	4(G),N;D	40(J),V;D	6(G),X;D	44(J),d;T$8,G;T$48,J;AO	M,M;A	M,(H)(S*1);q(N)(H*1),N;A	N,S;AC$8,N;AD$8,S;AA	N,S;AO	S,N;A	N,(H)(V*1);q(X)(H*1),N;A	N,S;AC$8,N;AD$8,S;AA	N,S;AO	S,N;A	N,(H)(d*1);q(G)(H*1),G;A	O,(H)(F*1);A	G,F;AC$8,G;AD$8,F;AA	G,F;AO	F,F;A	F,(H)(J*1);W	E,E;Q	a1;a0:A$20,E;a1:
A E,r0+16(FP)
c

TEXT ·Fn30950(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;D	228(J),F;D	220(J),G;A(G)(H*1),O;q(H)(F*1),F;K	O,O;U	a3;D	250(J),O;n	H,O;AO(O),O;AZ	O,O;U	a0;T$212,J;A(J)(H*1),J;Q	a2;a0:D	248(J),N;n	H,N;AO(N),N;AZ	N,N;U	a1;T$216,J;A(J)(H*1),J;Q	a2;a1:
B	E,m+0(FP)
A	G,44a;B	F,48a;D	212(J),F;n	H,F;C(F),F;An	F,N;D	216(J),F;n	H,F;C(F),F;An	F,O;A	80(E),J;A	J,40a;D-16(J),F;A	F,80(E);D-4(J),F;B	O,G;Aw$63,O;AT(O)(G*1),G;AT	8192(G),G;Af$14,G;A	G,(H)(F*1);D-8(J),F;B	N,G;Aw$63,N;AT(N)(G*1),G;AT	8192(G),G;Af$14,G;A	G,(H)(F*1);T$-8,J;B E,(g);A J,8a;P ·gcasmFwdFn30833(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	40a,G;A	G,80(H);A	44a,G;A	E,J;B	F,H;B	48a,F;a2:A	J,(H)(G*1);Q	a4;a3:A	O,J;a4:C	J,H;An	F,H;B	H,F;Aw$63,H;AT(H)(F*1),E;AT	32768(E),E;Af$16,E
A E,r0+16(FP)
c

TEXT ·Fn31100(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aj;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	N,68a;B	32(E),G;D-16(N),O;A	O,80(E);A	J,O;B	O,72a;A(O)(G*1),S;D	320(S),M;T$96,S;A(S)(G*1),S;T$4,S;A(S)(G*1),S;A(M)(G*1),M;K	S,S;U	a1;W	H,H;Q	a6;a1:D	16(S),V;A(V)(G*1),V;K	V,V;U	a2;W	H,H;Q	a6;a2:A	M,56a;A	S,64a;A	V,52a;D	20(S),F;Q	a4;a3:B	F,E;A	O,F;a4:A	F,60a;A	F,F;A(F)(G*1),F;A	F,48a;A	F,F;A(F)(G*1),F;T$8,F;A(F)(G*1),J;A$8657792,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;K	E,E;Z	a5;A	60a,O;T$4,O;A	52a,N;A	64a,S;D(S)(N*4),M;D	20(M),M;I	M,O;AJ	a3;B	F,E
A	l0+8(FP),J
B	72a,O;A	68a,N;A	56a,M;W	H,H;Q	a6;a5:B	F,E
A	l0+8(FP),J
B	72a,O;A	68a,N;A	56a,M;A	48a,H;a6:K	H,H;U	a7;W	H,H;Q	ae;a7:K	M,M;U	a8;W	H,H;Q	ae;a8:A	M,S;A(G)(S*1),G;K	G,G;U	a9;W	H,H;Q	ae;a9:B	64(E),S;C	G,G;k	S,G;z	ai;B	56(E),S;v$4,G;B(G)(S*1),M;B	8(G)(S*1),F;B	Ty6(SB),G;k	M,G;U	ah;B(F),G;A	H,J;r$-24;P	G;r$24
B	m+0(FP),H
I	40(H),$0;U	ab;K	E,E;U	aa;B	H,E;A	68a,N;W	H,H;Q	ae;aa:B	32(H),G;B	72a,N;A(N)(G*1),N;D	100(N),S;D	304(N),M;T$4,N;A	E,V;n	G,V;C(V),V;B	64(H),X;A(S)(G*1),J;A(M)(G*1),S;A(N)(G*1),G;k	X,V;z	ag;B	56(H),N;v$4,V;B(V)(N*1),E;B	8(V)(N*1),F;B	Ty5(SB),N;k	E,N;U	af;B(F),N;Am$252,G,G;T	S,G;A	68a,O;T$-4,O;B	H,E;A	G,H;r$-24;P	N;r$24
B	m+0(FP),G
I	40(G),$0;Z	ac;ab:W	E,E
A E,r0+16(FP)
c
ac:K	E,E;Z	ad;A	68a,N;A	E,H;B	G,E;Q	ae;ad:B	32(G),H
A	l0+8(FP),F
T$40,F;A(H)(F*1),F;A	68a,J;D-4(J),O;A(O)(H*1),O;A	O,(H)(F*1);A	J,N;A	E,H;B	G,E;ae:A	N,80(E);A	H,E
A E,r0+16(FP)
c
af:B	N,J;B	Ty1(SB),H;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ai:P	Tbnd(SB);aj:Q	aj

TEXT ·Fn31172(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	280(J),G;A(G)(F*1),G;K	G,G;AQ	a0;A$6,E;Q	a7;a0:
B	E,m+0(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,40a;D	284(J),N;A(N)(F*1),N;T$-8,N;A$1,J;Q	a2;a1:D	1(O),J;B	F,E
A	l1+12(FP),H
A	52a,N;B	G,F;a2:A	N,48a;A	J,44a;D	12(N),G;A	G,52a;D	8(N),G;A	G,G;A(G)(F*1),J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	44a,O;A	40a,N;I	O,N;AK	a3;K	E,E;U	a1;a3:K	E,E;Z	a4;A$6,E;Q	a7;a4:A	52a,H;A	H,H;R(G)(H*1),H;K	H,H;Z	a5
A	l2+16(FP),H
A	H,F;A$1,(G)(F*1);A	48a,F;T$16,F;A	F,F;A(G)(F*1),F;T$4,H;A	F,(G)(H*1);Q	a6;a5:
A	l2+16(FP),H
A	H,F;A$2,(G)(F*1);A	48a,F;T$16,F;A	F,F;A(G)(F*1),F;T$4,H;A	F,(G)(H*1);a6:W	E,E;a7:
A E,r0+24(FP)
c

TEXT ·Fn31177(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;A	F,60a;D-16(F),G;A	G,80(E);I	H,$255;AJ	a0;K$4,H;A$25737792,H;A$25737760,F;l	F,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn30831(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;A	60a,G;Q	a4;a0:
A	O,l2+16(FP)
D-5(F),O;A$25737824,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn30831(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:K	E,E;Z	a3;A	60a,G;Q	a4;a3:B	32(F),H
A	l2+16(FP),J
D	10(J),G;AG$0,(H)(G*1);A	60a,G;D-5(G),O;R(O)(H*1),O;T$-128,O;A	J,N;AG	O,(H)(N*1);D-4(G),O;R(O)(H*1),O;T$-128,O;D	2(J),N;AG	O,(H)(N*1);D-3(G),O;R(O)(H*1),O;T$-128,O;D	4(J),N;AG	O,(H)(N*1);D-2(G),O;R(O)(H*1),O;T$-128,O;D	6(J),N;AG	O,(H)(N*1);D-1(G),O;R(O)(H*1),O;T$-128,O;T$8,J;AG	O,(H)(J*1);a4:A	G,80(F)
A E,r0+24(FP)
c

TEXT ·Fn31185(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;D	100(J),F;D	140(J),G;A	G,44a;A(G)(H*1),J;A(F)(H*1),H;A	H,36a;B E,(g);A J,8a;P ·gcasmFwdFn31184(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F
A	l0+8(FP),G
T$144,G;A	G,40a;A(G)(F*1),H;A	36a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F;A	40a,G;A$0,(F)(G*1)
A	l0+8(FP),G
T$132,G;A	G,40a;A(G)(F*1),H;A	36a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F;A	40a,G;A$0,(F)(G*1)
A	l0+8(FP),G
T$136,G;A	G,40a;A(G)(F*1),H;A	36a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F;A	40a,G;A$0,(F)(G*1)
A	l0+8(FP),G
T$20,G;A	G,40a;A(G)(F*1),H;A	36a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F;A	40a,G;A$0,(F)(G*1)
A	l0+8(FP),G
T$24,G;A	G,40a;A(G)(F*1),H;A	36a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F;A	40a,G;A$0,(F)(G*1)
A	l0+8(FP),G
T$32,G;A	G,40a;A(G)(F*1),H;A	36a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F;A	40a,G;A$0,(F)(G*1);A	44a,G;A(G)(F*1),H;A	36a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),E;A	44a,H;A$0,(E)(H*1);a0:
c
a1:
c

TEXT ·Fn31196(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,F;R(H)(F*1),F;B	·_consts+2656(SB),G;I	F,$45;AR	DIB;R	DIB,O;D(O)(J*1),N;A	N,N;n	H,N;w(N),N;A	N,S;s$248,N;AD$3,N;T	G,N;R(N)(H*1),N;A	S,M;s$7,S;AE	S,N;y	a0;D(O)(J*1),J;D	1(J),J;W	E,E;Q	a3;a0:W	E,E;a1:A	E,H;Ag	E;I	F,$45;AW	E,H;AO	H,E
A E,r0+16(FP)
c
a2:u	J;A	O,E;A	V,M;a3:AO	E,O;I	O,$3274;AQ	a4;B	·_consts+2664(SB),O;T	M,O;R(O)(H*1),O;D(E)(E*1),N;D(N)(N*4),N;A	J,S;n	H,S;w(S),S;A	S,M;s$248,S;AD$3,S;T	G,S;R(S)(H*1),S;A	M,V;s$7,M;T	N,O;AE	M,S;AI	a2;A	O,E;Q	a1;a4:A$32767,E;Q	a1

TEXT ·Fn31264(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:B	32(E),G;D-16(N),O;A	O,80(E);A	H,O;A(O)(G*1),S;D-4(N),M;A	S,(G)(M*1);D-8(N),V;A	S,(G)(V*1);D	28(J),S;A(S)(G*1),S;D	12(S),X;A(X)(G*1),X;T$16,X;n	X,G;C(G),G;B	64(E),X;k	X,G;z	a9;B	56(E),X;v$4,G;B(G)(X*1),d;B	8(G)(X*1),F;B	Ty10(SB),G;k	d,G;U	a8
B	E,m+0(FP)
A	J,l0+8(FP)
A	N,44a;B	O,48a;A	M,40a;A	V,36a;B(F),G;D-4(N),H;A	H,32a;A	S,J;P	G
B	m+0(FP),G
I	40(G),$0;U	a1;B	32(G),O
A	l0+8(FP),J
D	24(J),N;A(N)(O*1),N;T$16,N;n	N,O;C(O),O;B	64(G),N;k	N,O;z	a7;B	56(G),N;v$4,O;B(O)(N*1),S;B	8(O)(N*1),F;B	Ty10(SB),O;k	S,O;U	a6;A	E,24a;B(F),O;A	44a,H;T$-8,H;A	H,28a;B	G,E;P	O
B	m+0(FP),G
I	40(G),$0;Z	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:B	32(G),H;A	24a,F;K	F,F;Z	a4;K	E,E;U	a3;A	32a,E;Q	a5;a3:A	40a,J;A(J)(H*1),J;A	36a,O;A(H)(O*1),O;I	O,J;AI	a4;A	32a,E;Q	a5;a4:A	E,F;A	28a,E;a5:A	E,J;A(J)(H*1),J;B	48a,O;A	J,(H)(O*1);A	44a,H;A	H,80(G);A	F,E
A E,r0+16(FP)
c
a6:B	S,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	d,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:AN	E,E;Q	aa

TEXT ·Fn31302(SB),$48-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),G;A	96(E),N;A	G,S;t	N,S;I	S,$65536;AK	a0;P Hp4(SB);Q	a8;a0:D-16(G),N;B	32(E),S;A	N,80(E);K	O,O;Z	a1;D	356(J),N;R(N)(S*1),N;K	N,N;A$1986884728,N;A$1447908440,M;l	M,N;A$812,F;A$912,O;Q	a2;a1:D	264(J),M;R(M)(S*1),M;K	M,M;A$1752003704,N;A$1213027416,M;l	M,N;A$808,F;A$908,O;a2:D	556(J),M;n	M,S;C(S),S;B	64(E),M;k	M,S;z	a7;B	56(E),M;v$4,S;B(M)(S*1),V;B	8(M)(S*1),S;B	Ty0(SB),M;k	V,M;U	a6
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,28a;A	O,32a;A	F,36a;B(S),M;T$-4,G;A	H,O;B	S,F;A	N,H;P	M
B	m+0(FP),N
I	40(N),$0;U	a5;K	E,E;U	a3;B	32(N),H;A	28a,F;D-4(F),J;A(J)(H*1),J
A	l0+8(FP),G
A	36a,O;T	G,O;A	O,O;A	J,(H)(O*1)
A	l1+12(FP),J
T$8,J;A(J)(H*1),J;A	32a,O;T	O,G;A	G,G;A	J,(H)(G*1);Q	a4;a3:A	28a,F;a4:A	F,80(N)
A E,r0+24(FP)
c
a5:W	E,E
A E,r0+24(FP)
c
a6:B	V,E;B	M,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:AN	E,E;Q	a8

TEXT ·Fn31382(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	2756(J),G;A	H,(F)(G*1);D	48(H),G;B(G)(F*1),G;D	4(J),O;B	G,(F)(O*1);D	564(H),G;B(G)(F*1),G;D	12(J),O;B	G,(F)(O*1);D	28(H),G;D	24(H),O;A(O)(F*1),O;A	O,N;s$-3,O;A(G)(F*1),G;I	O,$1;Z	a0;T$4,H;A(H)(F*1),H;T$12,H;R(F)(H*1),H;AE$0,H;y	a1;a0:AA$1,G;a1:D	2748(J),H;A	G,(F)(H*1);A	N,H;s$-2,N;T$2752,J;I	N,$2;AR	SIB;R	SIB,G;A	G,N;AA$2,G;I	H,$4;AW	G,N;I	H,$2;AW	G,N;A	N,G;AA$4,N;I	O,$1;AW	G,N;A	N,G;AA$8,N;I	H,$2;AW	N,G;A	G,(F)(J*1);W	E,E
A E,r0+16(FP)
c

TEXT ·Fn31389(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;B	32(E),O;I	G,$65536;Aa	a0;D-32(N),G;A	G,80(E);K	J,J;Z	a2
B	E,m+0(FP)
A	J,l0+8(FP)
A	J,G;A(G)(O*1),G;T$100,G;A(G)(O*1),G;A	G,40a;A$16,H;Q	a4;a0:P Hp4(SB);a1:AN	E,E;Q	a1;a2:T$32,80(E)
c
a3:T$4,H;a4:D(H)(J*1),N;A	N,N;A(N)(O*1),S;K	S,S;Z	a6;A	H,44a;B	N,48a;B	·_consts+2672(SB),M;T	H,M;A(M)(O*1),M;T$4,M;A(M)(O*1),M;B	·_consts+2680(SB),V;D(V)(M*4),M;A	M,M;A(M)(O*1),M;T$16,M;A(M)(O*1),O;K	O,O;Z	a5;B	64(E),M;C	O,O;k	M,O;z	a9;B	56(E),M;v$4,O;B(M)(O*1),V;B	8(M)(O*1),F;B	Ty7(SB),O;k	V,O;U	a8;B(F),H;A	S,J;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F;B	48a,G;A(G)(F*1),S;A	40a,G;a5:A	G,J;A	S,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),O;B	48a,G;A$0,(O)(G*1);A	44a,H
A	l0+8(FP),J
A	40a,G;a6:I	H,$360;U	a3;A	J,H;A	G,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn30730(SB)
B	m+0(FP),F
I	40(F),$0;U	a7;B	F,E;Q	a2;a7:
c
a8:B	V,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);AN	E,E

TEXT ·Fn31500(SB),$0-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),E;A	J,F;A(E)(F*1),J;I	H,J;AJ	a1;a0:A	J,(E)(F*1)
c
a1:A	J,G;R(G)(E*1),G;I	G,$10;AQ	a2;K	G,G;Z	a6;I	G,$9;AK	a6;Q	a0;a2:D-12(G),O;I	O,$1;z	a6;I	G,$32;Z	a6;I	G,$37;U	a0;u	J;A$37,G;Q	a4;a3:A	J,O;R(O)(E*1),G;u	J;a4:I	G,$10;Z	a5;I	G,$13;Z	a5;I	H,J;U	a3;A	H,J;Q	a6;a5:AM	J;a6:u	J;I	H,J;AJ	a1;Q	a0

TEXT ·Fn31505(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	80(E),F;D-16(F),G;A	G,80(E);D	8(J),G;A(G)(H*1),O;A	J,J;A(J)(H*1),N;I	N,O;y	a6;a0:A	N,S;R(S)(H*1),S;I	S,$10;AQ	a1;K	S,S;Z	a5;I	S,$9;AK	a5;Q	a6;a1:D-12(S),M;I	M,$1;z	a5;I	S,$32;Z	a5;I	S,$37;U	a6;u	N;A$37,S;Q	a3;a2:A	N,M;R(M)(H*1),S;u	N;a3:I	S,$10;Z	a4;I	S,$13;Z	a4;I	N,O;U	a2;A	O,N;Q	a5;a4:AM	N;a5:u	N;I	O,N;AJ	a0;a6:B	J,40a;A	N,(H)(J*1);A(G)(H*1),G;D-4(F),O;A	N,(H)(O*1);D-4(F),S;A	S,S;A(S)(H*1),M;I	M,G;AI	a7;W	X,X;Q	as;a7:A	M,V;R(H)(V*1),V;I	V,$43;Z	a8;I	V,$45;U	ac;a8:u	M;I	G,M;U	a9;W	X,X;Q	as;a9:A	M,X;R(H)(X*1),X;I	X,$43;Z	aa;I	X,$45;U	ab;aa:W	X,X;Q	as;ab:I	V,$45;AP	R11B;R	R11B,V;Q	ad;ac:A$1,V;ad:I	M,G;AI	ae;W	X,X;Q	ar;ae:W	X,X;W	d,d;Q	ag;af:A	J,M;B	40a,J;ag:A	M,f;R(f)(H*1),f;I	f,$10;AQ	ah;K	f,f;Z	aq;I	f,$9;Aa	ai;Q	aq;ah:D-12(f),J;I	J,$1;z	ap;I	f,$32;Z	ao;B	40a,J;ai:w	R15B,J;K	J,J;Aa	an;B	·_consts+2688(SB),J;T	f,J;n	H,J;w(J),J;I	J,$10;y	am;I	X,$214748364;AV	aj;A$1,d;Q	al;aj:U	ak;I	J,$7;AV	ak;A$214748364,X;A$1,d;Q	al;ak:D(X)(X*1),f;D(f)(f*4),f;D(f)(J*1),X;al:D	1(M),J;I	G,J;U	af;B	40a,J;A	G,M;Q	aq;am:B	40a,J;Q	aq;an:B	40a,J;Q	aq;ao:B	40a,J;Q	aq;ap:B	40a,J;aq:R	R13B,d;K	d,d;A$2147483647,d;l	d,X;ar:A	M,(H)(S*1);A	X,M;Ag	X;K	V,V;l	M,X;as:A(O)(H*1),M;I	N,M;Z	b2;I	M,G;y	b4;A	M,N;R(H)(N*1),N;I	N,$35;U	b4;D	1(M),N;A	N,(H)(O*1);D-37(X),M;I	M,$-35;AI	b1;A(S)(H*1),M;I	M,G;y	b0;A	M,V;R(H)(V*1),V;I	V,$43;Z	at;I	V,$45;U	aw;at:u	M;I	G,M;Z	av;A	M,d;R(H)(d*1),d;I	d,$43;Z	au;I	d,$45;Z	au;I	V,$45;AP	R11B;R	R11B,V;Q	ax;au:W	G,G;Q	b5;av:W	G,G;Q	b5;aw:A$1,V;ax:
B	E,m+0(FP)
K	X,X;U	ay;B	H,48a;A	F,12a;A	G,8a;A	O,28a;B	S,32a;A	N,20a;A	V,16a;A	M,24a;A	X,4a;P ·gcasmH259(SB);A	4a,E;K	E,E;B	48a,H;A	12a,F;B	40a,J;A	8a,G;A	28a,O;A	20a,N;B	32a,S;A	24a,M;A	16a,V;A	E,X
B	m+0(FP),E
ay:Z	bm;B	E,d;A$2147483647,E;A	F,f;W	F,F;DIVL	X;I	M,G;y	az;W	F,F;W	F,F;A	F,0a;W	F,F;Q	b9;az:W	E,E;Q	b7;b0:W	G,G;Q	b5;b1:W	G,G;Q	b5;b2:W	H,H;b3:A	F,80(E);A	H,E
A E,r0+16(FP)
c
b4:A	M,(H)(J*1);A	X,H;Q	b3;b5:A(O)(H*1),O;I	O,N;U	b6;W	H,H;Q	b3;b6:A	O,M;A	G,X;Q	b4;b7:A	M,(H)(S*1);A	E,G;Ag	G;K	V,V;l	E,G;B	d,E;A	f,F;Q	b5;b8:
B	m+0(FP),d
A	J,0a;B	40a,J;b9:A	M,J;R(J)(H*1),J;I	J,$10;AQ	ba;K	J,J;Z	bk;I	J,$9;Aa	bb;Q	bk;ba:D-12(J),d;I	d,$1;z	bj;I	J,$32;Z	bi
B	m+0(FP),d
bb:w	BL,d;K	d,d;Aa	bh;B	·_consts+2688(SB),d;T	d,J;n	H,J;w(J),J;I	X,J;z	bg;I	E,F;AK	bc;A$1,J;Q	bf;bc:U	bd;A	X,d;Ak	E,X;W$2147483647,X;I	J,X;AV	be;A	d,X;A	E,F;A$1,J;Q	bf;bd:A	X,d;be:Ak	d,F;T	J,F;A	d,X;A	0a,J;bf:u	M;I	G,M;U	b8;Q	bl;bg:A	0a,J;A	M,G;Q	bl;bh:A	0a,J;A	M,G;Q	bl;bi:
B	m+0(FP),d
Q	bk;bj:
B	m+0(FP),d
bk:A	0a,J;A	M,G;bl:R	BL,X;K	X,X;A$2147483647,X;l	X,F;B	40a,J
B	m+0(FP),d
A	G,M;A	F,E;Q	b7;bm:P	Tdiv(SB);AN	E,E

TEXT ·Fn31539(SB),$0-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),E;D	12(J),H;A(E)(H*1),F;K	F,F;AQ	a0;A	J,F;A(E)(F*1),G;T$8,J;A(J)(E*1),J;I	J,G;AJ	a3;A$3,F;Q	a1;a0:
c
a1:A	F,(E)(H*1);Q	a0;a2:A	O,G;a3:D	1(G),O;A	O,(E)(F*1);A	G,G;R(E)(G*1),G;D-9(G),N;I	N,$4;AQ	a4;I	G,$9;Z	a5;Q	a6;a4:I	G,$26;Z	aa;I	G,$32;U	a9;a5:I	J,O;U	a2;Q	a8;a6:I	G,$10;Z	a7;I	G,$13;U	a0;a7:A$2,F;Q	a1;a8:A$3,F;Q	a1;a9:I	G,$59;U	a0;A$1,F;Q	a1;aa:A$3,F;Q	a1

TEXT ·Fn31582(SB),$40-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),G;A	80(E),N;D-16(N),S;A	S,80(E);D	4(J),S;A(S)(G*1),S;D	128(S),M;A(M)(G*1),M;T$52,M;A(M)(G*1),M;K	M,M;U	a0;D	428(S),F;A(F)(G*1),F;D	432(S),J;A(J)(G*1),J;D(J)(H*4),J;A	J,J;A(J)(G*1),J;D(F)(H*4),H;Q	a2;a0:D	4(M),S;A	M,M;A(G)(M*1),M;n	G,M;C(M),M;B	64(E),V;A(S)(G*1),J;k	V,M;z	a6;B	56(E),G;v$4,M;B(G)(M*1),S;B	8(G)(M*1),F;B	Ty5(SB),G;k	S,G;U	a5
B	E,m+0(FP)
A	O,l2+16(FP)
A	N,24a;B(F),G;D-8(N),O;A	O,28a;P	G
B	m+0(FP),G
I	40(G),$0;U	a4;K	E,E;Z	a1;A	24a,N;A	E,H;B	G,E;Q	a3;a1:B	32(G),H;A	24a,F;D-4(F),N;A(N)(H*1),J;B	G,E
A	l2+16(FP),O
A	F,N;B	H,G;A	28a,H;a2:A	H,H;A(G)(H*1),H;D	12(O),F;A	H,(G)(F*1);A	O,F;A$0,(G)(F*1);D	4(O),F;A	H,(G)(F*1);D	8(O),F;T	J,H;A	H,(G)(F*1);W	H,H;a3:A	N,80(E);A	H,E
A E,r0+24(FP)
c
a4:W	E,E
A E,r0+24(FP)
c
a5:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);AN	E,E

TEXT ·Fn3160(SB),$56-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D-8(J),G;A	G,G;A(G)(F*1),N;K	N,N;Z	a1;B	·_consts+104(SB),N;A(F)(N*1),N;B	·_consts+112(SB),S;A	N,(F)(S*1);B	·_consts+112(SB),N;A(F)(N*1),N;B	·_consts+120(SB),S;A(S)(F*1),S;A(G)(F*1),G;I	S,N;U	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,44a;A$28090392,J;B E,(g);A J,8a;P ·gcasmFwdFn13218(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),F;B	·_consts+112(SB),H;A(F)(H*1),N
A	l1+12(FP),H
A	l0+8(FP),J
A	44a,G
A	l2+16(FP),O
a0:D	8(N),S;A$776,(F)(S*1);A	N,N;A	G,(F)(N*1);B	·_consts+112(SB),G;T$16,(F)(G*1);B	·_consts+104(SB),G;A(F)(G*1),G;A	H,H;A	G,(F)(H*1);B	·_consts+112(SB),H;A(F)(H*1),H;t	G,H;AY$4,H;Q	a2;a1:A	H,G;A$0,(F)(G*1);W	H,H;a2:A	O,G;A	H,(F)(G*1);D	24(J),H;A(H)(F*1),H;K	H,H;U	a3;D	16(J),H;A(H)(F*1),H;T$24,H;A(H)(F*1),H;K	H,H;Z	a6;a3:B E,(g);A J,8a;P ·gcasmFwdFn13540(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:
A E,r0+24(FP)
c
a6:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn3185(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,52a;D-16(G),O;A	O,80(E);D	28(J),N;A(F)(N*1),N;K	N,N;Z	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	ak;Q	ah;a0:
A	H,l1+12(FP)
A	O,68a;D	16(J),H;A(H)(F*1),J;A	J,64a;D-56(J),H;A	H,56a;A	H,H;T$-8,J;A(H)(F*1),H;A	H,60a;B E,(g);A J,8a;P ·gcasmFwdFn3105(SB)
B	m+0(FP),E
I	40(E),$0;U	ah;B	32(E),F;A	60a,N;K	N,N;U	a1
A	l1+12(FP),H
T$8,H;A$1,(F)(H*1);B	E,H;Q	ak;a1:T$24,N;A(N)(F*1),N;D	12(N),S;A(S)(F*1),S;D	69(S),M;n	F,M;w(M),M;I	M,$2;U	a6;D	28(N),M;R(M)(F*1),M;I	M,$1;U	a2;W	H,H;Q	a7;a2:T$200,N;R(N)(F*1),N;I	N,$12;U	a3;A$9,H;Q	a7;a3:D	70(S),N;R(N)(F*1),N;I	N,$2;Z	a4;A$2,H;Q	a7;a4:D	71(S),N;R(N)(F*1),N;I	N,$2;Z	a5;A$2,H;Q	a7;a5:A$1,H;Q	a7;a6:A	M,H;a7:A	64a,N;T$-4,N;A	N,N;A(N)(F*1),N;K	N,N;AV	aj;I	N,$31;AJ	a8;B	·_consts+200(SB),S;D(S)(N*4),S;A	S,S;A(S)(F*1),S;Q	ag;a8:D-65536(N),S;I	S,$34;AJ	a9;B	·_consts+216(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;a9:D-65792(N),S;I	S,$32;AJ	aa;B	·_consts+224(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;aa:D-66048(N),S;I	S,$13;AJ	ab;B	·_consts+232(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;ab:D-66304(N),S;I	S,$21;AJ	ac;B	·_consts+240(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;ac:D-66560(N),S;I	S,$8;AJ	ad;B	·_consts+248(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;ad:A	N,H;s$-2,N;I	N,$66816;U	ae;B	·_consts+256(SB),N;D(N)(H*4),N;A	N,N;A(N)(F*1),N;Q	af;ae:A$9160398,N;af:A	N,S;A	H,N;ag:A	52a,M;T$-8,M;A	S,(F)(M*1);A	68a,G;A	G,S;A	N,M;B	M,(F)(S*1);A	56a,J;A	N,H;A$8628445,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn3176(SB)
B	m+0(FP),F
I	40(F),$0;Z	ai;ah:
c
ai:B	32(F),E
A	l1+12(FP),H
T$8,H;A$2,(E)(H*1);B	F,H;Q	ak;aj:
A	l1+12(FP),J
D	8(J),G;A$4,(F)(G*1);A	J,J;C	H,H;B	H,(F)(J*1);B	E,H;ak:A	52a,E;A	E,80(H)
c

TEXT ·Fn3186(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,48a;D-16(G),O;A	O,80(E);D	28(J),N;A(F)(N*1),N;K	N,N;Z	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	ak;Q	ah;a0:
A	H,l1+12(FP)
A	O,60a;D	16(J),H;A(H)(F*1),J;A	J,56a;D-52(J),H;A	H,H;T$-8,J;A(H)(F*1),H;A	H,52a;B E,(g);A J,8a;P ·gcasmFwdFn3105(SB)
B	m+0(FP),E
I	40(E),$0;U	ah;B	32(E),F;A	52a,N;K	N,N;U	a1
A	l1+12(FP),H
T$8,H;A$1,(F)(H*1);B	E,H;Q	ak;a1:T$24,N;A(N)(F*1),N;D	12(N),S;A(S)(F*1),S;D	69(S),M;n	F,M;w(M),M;I	M,$2;U	a6;D	28(N),M;R(M)(F*1),M;I	M,$1;U	a2;W	H,H;Q	a7;a2:T$200,N;R(N)(F*1),N;I	N,$12;U	a3;A$9,H;Q	a7;a3:D	70(S),N;R(N)(F*1),N;I	N,$2;Z	a4;A$2,H;Q	a7;a4:D	71(S),N;R(N)(F*1),N;I	N,$2;Z	a5;A$2,H;Q	a7;a5:A$1,H;Q	a7;a6:A	M,H;a7:A	56a,J;D-4(J),N;A	N,N;A(N)(F*1),N;K	N,N;AV	aj;I	N,$31;AJ	a8;B	·_consts+200(SB),S;D(S)(N*4),S;A	S,S;A(S)(F*1),S;Q	ag;a8:D-65536(N),S;I	S,$34;AJ	a9;B	·_consts+216(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;a9:D-65792(N),S;I	S,$32;AJ	aa;B	·_consts+224(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;aa:D-66048(N),S;I	S,$13;AJ	ab;B	·_consts+232(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;ab:D-66304(N),S;I	S,$21;AJ	ac;B	·_consts+240(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;ac:D-66560(N),S;I	S,$8;AJ	ad;B	·_consts+248(SB),M;D(M)(N*4),M;A	M,M;A(M)(F*1),S;Q	ag;ad:A	N,H;s$-2,N;I	N,$66816;U	ae;B	·_consts+256(SB),N;D(N)(H*4),N;A	N,N;A(N)(F*1),N;Q	af;ae:A$9160398,N;af:A	N,S;A	H,N;ag:A	48a,M;T$-8,M;A	S,(F)(M*1);A	60a,G;A	G,S;T$-56,J;A	N,M;B	M,(F)(S*1);A	N,H;A$8628445,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn3176(SB)
B	m+0(FP),F
I	40(F),$0;Z	ai;ah:
c
ai:B	32(F),E
A	l1+12(FP),H
T$8,H;A$2,(E)(H*1);B	F,H;Q	ak;aj:
A	l1+12(FP),J
D	8(J),G;A$4,(F)(G*1);A	J,J;C	H,H;B	H,(F)(J*1);B	E,H;ak:A	48a,E;A	E,80(H)
c

TEXT ·Fn31921(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
B	32(E),G;D-32(N),O;A	O,80(E);A	J,O;A$25838692,(G)(O*1);D	112(J),O;A(O)(G*1),N;K	N,N;Z	a3
A	J,l0+8(FP)
A	O,52a;T$992,N;A(N)(G*1),S;A$0,(G)(N*1);K	S,S;Z	a1;A	S,N;A(N)(G*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	a9;B	56(E),N;v$4,G;B(G)(N*1),M;B	8(G)(N*1),F;B	Ty7(SB),G;k	M,G;U	a8;B(F),H;A	S,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),G
A	l0+8(FP),J
A	52a,O;a1:A(G)(O*1),N;T$996,N;A(N)(G*1),S;A$0,(G)(N*1);K	S,S;Z	a2;A	S,N;A(G)(N*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	a7;B	56(E),N;v$4,G;B(G)(N*1),M;B	8(G)(N*1),F;B	Ty7(SB),G;k	M,G;U	a6;B(F),H;A	S,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),G
A	l0+8(FP),J
A	52a,O;a2:A(G)(O*1),H;K	H,H;Z	a3;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn31909(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
a3:B E,(g);A J,8a;P ·gcasmFwdFn32061(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:T$32,80(H)
A E,r0+16(FP)
c
a6:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn32292(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);I	H,J;Z	a0;B	32(E),F;D	4(J),G;A(G)(F*1),O;K	O,O;Z	a4
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,52a;A	O,44a;D	52(O),H;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;A	44a,J;D	4(J),F;A(F)(H*1),G;K	G,G;AV	a2;A	F,48a;W	O,O;W	N,N;Q	a6;a0:
c
a1:
c
a2:D	16(J),F;R(H)(F*1),F;K	F,F;Z	a3;D	8(J),F;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;A	44a,J;a3:B E,(g);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),H
I	40(H),$0;U	a1;B	32(H),F
A	l1+12(FP),H
A	l0+8(FP),J
A	52a,G;a4:D	10(H),E;D	10(J),O;D	8(H),N;T$8,J;T$4,H;A(H)(F*1),S;A	S,(F)(G*1);R(F)(E*1),E;AB	AL,(F)(O*1);q(F)(N*1),E;AG	E,(F)(J*1);A$0,(F)(H*1);Q	a0;a5:T$4,O;a6:D	8(J),S;A(H)(S*1),S;T	O,S;A	S,S;A(S)(H*1),S;K	S,S;Z	a7;A	O,40a;A	N,36a;A	S,J;B E,(g);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),H;A	48a,F;A(F)(H*1),G;A	44a,J;A	40a,O;A	36a,N;a7:u	N;I	G,N;AQ	a5;Q	a2

TEXT ·Fn32693(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),E;A	H,F;A(E)(F*1),G;I	G,$9;Z	a1;D-1(O),F;I	F,$998;AJ	a0;D	24(J),F;A$0,(E)(F*1);D	20(J),F;AB$1,(E)(F*1);D	16(J),F;A$0,(E)(F*1);D	14(J),F;AG	O,(E)(F*1);D	12(J),F;AG$1,(E)(F*1);A	J,F;A$4,(E)(F*1);D	21(H),F;q(E)(F*1),F;D	21(J),G;AG	F,(E)(G*1);D	23(H),F;R(E)(F*1),F;D	23(J),G;AB	DL,(E)(G*1);T$8,H;A(E)(H*1),H;D	8(J),F;A	H,(E)(F*1)
c
a0:D	24(J),H;A$0,(E)(H*1);A	J,H;A$9,(E)(H*1);D	8(J),H;A$65810,(E)(H*1)
c
a1:D	24(H),G;B(E)(G*1),G;D	24(J),O;B	G,(E)(O*1);D	16(H),G;B(E)(G*1),G;D	16(J),O;B	G,(E)(O*1);T$8,H;B(E)(H*1),H;D	8(J),G;B	H,(E)(G*1);B(E)(F*1),H;A	J,F;B	H,(E)(F*1)
c

TEXT ·Fn3277(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),J
T$484,J;B E,(g);A J,8a;P ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$424,J;B E,(g);A J,8a;P ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$400,J;B E,(g);A J,8a;P ·gcasmFwdFn32724(SB)
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$388,J;B E,(g);A J,8a;P ·gcasmFwdFn32724(SB)
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$376,J;B E,(g);A J,8a;P ·gcasmFwdFn32607(SB)
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$352,J;B E,(g);A J,8a;P ·gcasmFwdFn32717(SB)
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$268,J;B E,(g);A J,8a;P ·gcasmFwdFn32298(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$256,J;B E,(g);A J,8a;P ·gcasmFwdFn32298(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$192,J;B E,(g);A J,8a;P ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$168,J;B E,(g);A J,8a;P ·gcasmFwdFn32724(SB)
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$156,J;B E,(g);A J,8a;P ·gcasmFwdFn32724(SB)
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$144,J;B E,(g);A J,8a;P ·gcasmFwdFn32607(SB)
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$120,J;B E,(g);A J,8a;P ·gcasmFwdFn32717(SB)
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$36,J;B E,(g);A J,8a;P ·gcasmFwdFn32298(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a0
A	l0+8(FP),J
T$24,J;B E,(g);A J,8a;P ·gcasmFwdFn32298(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	a1;a0:W	E,E
A E,r0+16(FP)
c
a1:
A	l0+8(FP),E
A E,r0+16(FP)
c

TEXT ·Fn32845(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;A	J,F;A$25862760,(H)(F*1);D	792(J),F;R(H)(F*1),F;K	F,F;Z	a0;D	784(J),F;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
a0:T$720,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$656,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$592,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$528,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$464,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$400,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$336,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$272,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$208,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$144,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$76,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a1
A	l0+8(FP),J
T$12,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a1
A	l0+8(FP),E
A E,r0+16(FP)
c
a1:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn32857(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	68(J),G;A(F)(G*1),G;AE$6,G;AI	a4;AE$7,G;y	a1;AE$0,G;y	a0;A	H,J;AF	·gcf64_fff0000000000000(SB),X0;B E,(g);A J,8a;AF X0,16a;P ·gcasmFwdFn32050(SB)
B	m+0(FP),H
I	40(H),$0;U	a5
c
a0:A	H,J;AF	·gcf64_7ff0000000000000(SB),X0;B E,(g);A J,8a;AF X0,16a;P ·gcasmFwdFn32050(SB)
B	m+0(FP),H
I	40(H),$0;U	a5
c
a1:
A	J,l0+8(FP)
A	H,l1+12(FP)
D	12(J),G;A(F)(G*1),G;K	G,G;U	a2;D	16(J),G;R(F)(G*1),F;AE$4,O;AI	a2;AE$0,F;y	a2;A	H,J;AF	·gcf64_8000000000000000(SB),X0;B E,(g);A J,8a;AF X0,16a;P ·gcasmFwdFn32050(SB)
B	m+0(FP),H
I	40(H),$0;U	a5
c
a2:A$64,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a5;K	E,E;Z	a3;A	E,52a;A	E,J;B	H,E
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn32395(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a5;A	52a,E
B	m+0(FP),H
a3:
A	l1+12(FP),J
A	E,F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn32058(SB)
B	m+0(FP),F
I	40(F),$0;U	a5
c
a4:B$9221120237041090560,F;B	F,X0;A	H,J;B E,(g);A J,8a;AF X0,16a;P ·gcasmFwdFn32050(SB)
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:
c
a6:
c

TEXT ·Fn329(SB),$0-40
L
B m+0(FP),E
B l0+8(FP),J
B l1+16(FP),H
B l2+24(FP),O
AH	AL,(E);B	J,F;Aw$63,J;B	E,G;B$-6640827866535438581,E;B	F,N;An	F;n	N,F;B	F,S;Aw$6,F;Au	J,F;At$100,F,F;Aw$8,S;Au	J,S;At$400,S,J;B	N,S;Au	F,N;B	S,F;Au	J,S;AZ$3,F;U	a1;AZ	N,N;Z	a0;A$9854368,E;Q	a2;a0:AZ	S,S;U	a1;A$9854368,E;Q	a2;a1:A$9854432,E;a2:B	32(G),F;D	4(E),J;n	J,F;C(F),F;B	N,J;Aw$63,N;s$100,N;n	N,J;B	S,G;Aw$63,S;s$400,S;n	S,G;B	J,N;Af$2,J;n	N,J;AT(H)(H*2),N;AT(H)(N*2),H;n	O,H;q	G,G;Af$1,G;A$2748779070,O;An	O,G;Af$37,G;T	G,G;A	G,G;Au	G,J;AT(F)(J*1),G;AT(J)(F*1),F;AT	7(F),F;B$5270498306774157605,E;B	F,J;An	F;Aw$1,F;Aw$63,J;Au	J,F;AT(F)(F*2),J;AT(F)(J*2),F;Au	F,G;AT	7(G),F;Aw$63,F;s$7,F;AT(F)(G*1),J;AT	7(J),J;n	G,F;k	J,$4;CMOVQGT	F,J;Au	J,H;AT-7(H),E
B E,r0+32(FP)
c

TEXT ·Fn32987(SB),$32-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	ab;a0:B	32(E),G;D-32(N),O;A	O,80(E);A	J,O;A(O)(G*1),O;T$-4,O;A	O,O;A(O)(G*1),O;T$4,O;A(G)(O*1),O;A	H,N;A(N)(G*1),N;T$-4,N;A	N,N;A(N)(G*1),N;T$4,N;A(G)(N*1),N;I	N,O;Z	a1;B	E,G;W	H,H;Q	a8;a1:D	4(J),O;A(O)(G*1),O;D	4(H),N;A(N)(G*1),N;I	N,O;Z	a2;B	E,G;W	H,H;Q	a8;a2:D	8(J),O;A(O)(G*1),O;D	8(H),N;A(N)(G*1),N;K	O,O;AR	DIB;R	DIB,O;K	N,N;AP	R8B;R	R8B,N;I	O,N;U	a3;B	E,G;W	H,H;Q	a8;a3:D	12(H),O;D	12(J),N;A(N)(G*1),N;A(O)(G*1),O;K	N,N;Z	a6;A	N,S;A(S)(G*1),S;T$12,S;n	S,G;C(G),G;B	64(E),S;k	S,G;z	aa;B	56(E),S;v$4,G;B(S)(G*1),M;B	8(S)(G*1),F;B	Ty10(SB),G;k	M,G;U	a9
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B(F),G;A	N,J;A	O,H;P	G
B	m+0(FP),G
I	40(G),$0;U	a5;K	E,E;Z	a4;B	32(G),H;B	G,E
A	l0+8(FP),J
B	H,G
A	l1+12(FP),H
Q	a7;a4:W	H,H;Q	a8;a5:W	E,E
A E,r0+16(FP)
c
a6:K	O,O;Z	a7;B	E,G;W	H,H;Q	a8;a7:D	16(J),F;B(G)(F*1),F;T$16,H;B(G)(H*1),H;k	H,F;AR	CL;R	CL,H;B	E,G;a8:T$32,80(G);A	H,E
A E,r0+16(FP)
c
a9:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:AN	E,E;Q	ab

TEXT ·Fn32997(SB),$32-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	ab;a0:B	32(E),G;D-32(N),O;A	O,80(E);A	J,O;A(O)(G*1),O;T$-4,O;A	O,O;A(O)(G*1),O;T$4,O;A(G)(O*1),O;A	H,N;A(N)(G*1),N;T$-4,N;A	N,N;A(N)(G*1),N;T$4,N;A(G)(N*1),N;I	N,O;Z	a1;B	E,G;W	H,H;Q	a8;a1:D	4(J),O;A(O)(G*1),O;D	4(H),N;A(N)(G*1),N;I	N,O;Z	a2;B	E,G;W	H,H;Q	a8;a2:D	8(J),O;A(O)(G*1),O;D	8(H),N;A(N)(G*1),N;K	O,O;AR	DIB;R	DIB,O;K	N,N;AP	R8B;R	R8B,N;I	O,N;U	a3;B	E,G;W	H,H;Q	a8;a3:D	12(H),O;D	12(J),N;A(N)(G*1),N;A(O)(G*1),O;K	N,N;Z	a6;A	N,S;A(S)(G*1),S;T$12,S;n	S,G;C(G),G;B	64(E),S;k	S,G;z	aa;B	56(E),S;v$4,G;B(S)(G*1),M;B	8(S)(G*1),F;B	Ty10(SB),G;k	M,G;U	a9
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B(F),G;A	N,J;A	O,H;P	G
B	m+0(FP),G
I	40(G),$0;U	a5;K	E,E;Z	a4;B	32(G),H;B	G,E
A	l0+8(FP),J
B	H,G
A	l1+12(FP),H
Q	a7;a4:W	H,H;Q	a8;a5:W	E,E
A E,r0+16(FP)
c
a6:K	O,O;Z	a7;B	E,G;W	H,H;Q	a8;a7:T$16,H;R(H)(G*1),H;D	16(J),F;R(F)(G*1),F;I	F,H;AR	CL;R	CL,H;B	E,G;a8:T$32,80(G);A	H,E
A E,r0+16(FP)
c
a9:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:AN	E,E;Q	ab

TEXT ·Fn33002(SB),$32-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	ab;a0:B	32(E),G;D-32(N),O;A	O,80(E);A	J,O;A(O)(G*1),O;T$-4,O;A	O,O;A(O)(G*1),O;T$4,O;A(G)(O*1),O;A	H,N;A(N)(G*1),N;T$-4,N;A	N,N;A(N)(G*1),N;T$4,N;A(G)(N*1),N;I	N,O;Z	a1;B	E,G;W	H,H;Q	a8;a1:D	4(J),O;A(O)(G*1),O;D	4(H),N;A(N)(G*1),N;I	N,O;Z	a2;B	E,G;W	H,H;Q	a8;a2:D	8(J),O;A(O)(G*1),O;D	8(H),N;A(N)(G*1),N;K	O,O;AR	DIB;R	DIB,O;K	N,N;AP	R8B;R	R8B,N;I	O,N;U	a3;B	E,G;W	H,H;Q	a8;a3:D	12(H),O;D	12(J),N;A(N)(G*1),N;A(O)(G*1),O;K	N,N;Z	a6;A	N,S;A(S)(G*1),S;T$12,S;n	S,G;C(G),G;B	64(E),S;k	S,G;z	aa;B	56(E),S;v$4,G;B(S)(G*1),M;B	8(S)(G*1),F;B	Ty10(SB),G;k	M,G;U	a9
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B(F),G;A	N,J;A	O,H;P	G
B	m+0(FP),G
I	40(G),$0;U	a5;K	E,E;Z	a4;B	32(G),H;B	G,E
A	l0+8(FP),J
B	H,G
A	l1+12(FP),H
Q	a7;a4:W	H,H;Q	a8;a5:W	E,E
A E,r0+16(FP)
c
a6:K	O,O;Z	a7;B	E,G;W	H,H;Q	a8;a7:D	16(J),F;AF(G)(F*1),X0;T$16,H;AF(G)(H*1),X1;Al	X1,X0;AR	DL;SETPC	CL;s	H,F;R	DL,H;B	E,G;a8:T$32,80(G);A	H,E
A E,r0+16(FP)
c
a9:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:AN	E,E;Q	ab

TEXT ·Fn33190(SB),$64-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
A	80(E),M;A	96(E),V;A	M,X;t	V,M;I	M,$65536;AK	a0;P Hp4(SB);Q	ab;a0:B	32(E),M;D-16(X),V;A	V,80(E);A	S,d;A(M)(d*1),f;K	f,f;AV	a1;W	H,H;Q	a8;a1:K	O,O;A$1,f;l	H,f;K	f,f;Z	a7;K	G,G;Z	a2;K	O,O;Q	a3;a2:K	N,N;U	a7;K	O,O;a3:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l3+20(FP)
A	S,l5+28(FP)
A	X,52a;A	V,48a;AK	a4
A	H,l1+12(FP)
A	N,l4+24(FP)
A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),M
A	l1+12(FP),H
A	l0+8(FP),J
A	l3+20(FP),G
A	l4+24(FP),N
A	l5+28(FP),S
A	48a,V;A	52a,X;A	E,O
B	m+0(FP),E
a4:D-4(X),d;A	O,(M)(d*1);D-8(X),d;A	H,(M)(d*1);K	N,N;AK	a5;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),M
A	l0+8(FP),J
A	l3+20(FP),G
A	l5+28(FP),S
A	48a,V;A	52a,X;A	E,N;B	H,E;a5:D-12(X),d;A	N,(M)(d*1);A	V,N;A	G,(M)(N*1);A	J,N;A(M)(N*1),N;T$52,N;n	M,N;C(N),N;B	64(E),M;k	M,N;z	aa;B	56(E),M;v$4,N;B(M)(N*1),d;B	8(M)(N*1),F;B	Ty0(SB),N;k	d,N;U	a9;B(F),N;D-8(X),H;A	V,O;A	S,G;r$-24;P	N;r$24
B	m+0(FP),N
I	40(N),$0;U	a6;A	52a,X;A	E,H;B	N,E;Q	a8;a6:W	E,E
A E,r0+32(FP)
c
a7:A$1,(M)(d*1);W	H,H;a8:A	X,80(E);A	H,E
A E,r0+32(FP)
c
a9:B	d,E;B	N,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:Q	ab

TEXT ·Fn33342(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),G;D-32(N),O;A	O,80(E);A	J,O;A$25880400,(G)(O*1);D	92(J),O;A(O)(G*1),O;K	O,O;Z	a1;A	O,N;A(G)(N*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	a9;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	a8;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),G
A	l0+8(FP),J
a1:D	224(J),H;A(H)(G*1),H;K	H,H;Z	a2;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn34827(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),G
A	l0+8(FP),J
a2:D	272(J),H;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),G
A	l0+8(FP),J
D	280(J),O;A(O)(G*1),O;K	O,O;Z	a3;A	O,N;A(G)(N*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	a7;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	a6;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
a3:T$232,J;B E,(g);A J,8a;P ·gcasmFwdFn34397(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
T$160,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
T$96,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a4
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn31848(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:T$32,80(H)
A E,r0+16(FP)
c
a6:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn33386(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;A	G,M;A(F)(M*1),M;K	M,M;AQ	a6;D	4(H),M;q(M)(F*1),M;AO	M,V;K$17,M;Z	a0;W	M,M;Q	a2;a0:AE$1,V;y	a1;D	6(H),M;Q	a2;a1:D	16(H),X;A(X)(F*1),M;a2:D	8(H),X;A(X)(F*1),X;A	V,d;AD$5,V;D	4(O),f;q(f)(F*1),f;AO	f,N;K	d,d;Aj	X,V;K$17,f;Z	a3;W	X,X;Q	a5;a3:AE$1,N;y	a4;D	6(O),X;Q	a5;a4:D	16(O),d;A(d)(F*1),X;a5:
B	E,m+0(FP)
D	8(O),d;A(d)(F*1),F;A	N,d;AD$5,d;K	N,N;Aj	F,d;A	M,H;A	V,O;A	d,N;A	G,S;A	X,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn33387(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;Z	a7;W	E,E
A E,r0+24(FP)
c
a6:W	E,E;a7:
A E,r0+24(FP)
c

TEXT ·Fn33512(SB),$168-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	80(E),X;A	X,120a;D-64(X),d;A	d,80(E);D-60(X),f;AG$2,(F)(f*1);A	d,f;A$26254004,(F)(f*1);K	G,G;AV	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
A	d,108a;W	S,S;W	M,M;A$-1,V;Q	a4;a0:Ag	H;a1:A	H,124a;A	d,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;A	120a,F;A	F,80(H);A	124a,E
A E,r0+32(FP)
c
a2:W	E,E
A E,r0+32(FP)
c
a3:D	64(d),O;A	f,G
A	l4+24(FP),N
A	108a,d;A	H,S;A	F,M;A	X,V
A	l1+12(FP),H
A	120a,X;B	J,F
A	l0+8(FP),J
a4:A	80(E),f;D-16(f),X;A	X,80(E);D-4(f),X;A$0,(F)(X*1);D-8(f),X;A$0,(F)(X*1);D-12(f),N;A$0,(F)(N*1);D	4(J),d;n	F,d;AO(d),d;K$17,d;Z	a5;B	E,152a;W	E,E;A	E,96a;B	152a,E;Q	a7;a5:AE$1,d;y	a6;D	6(J),G;A	G,96a
A	l3+20(FP),G
Q	a7;a6:D	16(J),G;A(G)(F*1),G;A	G,96a
A	l3+20(FP),G
a7:A	X,148a;A	N,144a;A	d,140a;A	S,100a;A	V,92a;A	M,104a;T$8,J;A(J)(F*1),J;AD$5,d;D	4(O),G;A	G,136a;q(F)(G*1),V;AO	V,M;A	140a,X;K	X,X;Aj	J,d;K$17,V;Z	a8;W	X,X;Q	aa;a8:AE$1,M;y	a9;D	6(O),X;Q	aa;a9:D	16(O),J;A(F)(J*1),X;aa:A	f,116a;A	O,112a;D	8(O),J;A	J,132a;A(J)(F*1),F;A	M,G;AD$5,G;A	X,J;A	96a,X;D(X)(H*2),X;t	H,d;D-8(f),S;D-12(f),H;D-4(f),V;K	M,M;Aj	F,G;A	J,O;W	N,N;A	H,M;A	X,J;A	d,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;P ·gcasmFwdFn35747(SB);C 40a,E
B	m+0(FP),E
B	32(E),F;A	136a,X;n	F,X;AO(X),X;A	144a,d;A(d)(F*1),d;A	132a,f;A(f)(F*1),f;K	X,X;Aa	ab;A	X,f;AD$5,f;ab:I	f,d;Z	af;K	f,f;U	ac;A	112a,d;W	X,X;Q	ah;ac:D-1(f),H;I	d,H;Z	ad;A	112a,d;W	X,X;Q	ah;ad:A	112a,d;D	16(d),H;A(H)(F*1),H;AE$1,X;y	ae;D	6(d),H;ae:D(H)(f*2),X;D-2(X),X;A	X,X;q(F)(X*1),X;I	X,$46;Z	ag;W	X,X;Q	ah;af:A	112a,d;ag:A	148a,X;A(X)(F*1),X;ah:A	116a,f;A	f,80(E);A	100a,f;D	1(f),H;B	F,J;A	104a,F;I	X,F;Ac	X,F;A	92a,X;Ac	f,X
A	l3+20(FP),f
I	f,H;U	a3;K	X,X;AK	ai
A	l1+12(FP),H
A	120a,X;A	108a,d;Q	a0;ai:A	F,128a;D(X)(X*2),O
A	l4+24(FP),J
A$2,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn31688(SB)
B	m+0(FP),E
I	40(E),$0;U	a2
A	l1+12(FP),F
A	128a,G;D(G)(F*1),H;A	108a,d;Q	a1

TEXT ·Fn33566(SB),$64-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	J,G;A(G)(F*1),G;T$-4,G;A	G,G;A(G)(F*1),G;T$4,G;A(F)(G*1),G;A	H,N;A(N)(F*1),N;T$-4,N;A	N,N;A(N)(F*1),N;T$4,N;A(F)(N*1),N;I	N,G;Z	a0;W	F,F;Q	a4;a0:D	8(J),G;q(F)(G*1),N;AE$0,N;y	a1;T$8,H;q(F)(H*1),H;A	H,F;Q	a4;a1:D	8(H),S;q(F)(S*1),S;AE$0,S;y	a2;W	F,F;Q	a4;a2:D	12(J),M;A(M)(F*1),M;D	12(H),V;A(V)(F*1),V;AO	N,N;A	N,X;AD$5,N;AO	S,S;A	S,d;AD$5,S;K	X,X;Aj	M,N;K	d,d;Aj	V,S;I	S,N;Z	a3;W	F,F;Q	a4;a3:D	20(H),S;A(S)(F*1),S;D	10(H),M;D	20(J),V;A(V)(F*1),V;q(F)(G*1),F;D	10(J),G;D(N)(N*1),O;K$2,d;l	M,S;K$2,F;l	G,V;A	V,J;A	S,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn37983(SB);C 24a,E;K	E,E;AR	DL;R	DL,F;a4:s$1,F;A	F,E
A E,r0+16(FP)
c

TEXT ·Fn33736(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),H;A	H,48a;T$-16,H;A	H,80(E);A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn35503(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),F
A	l1+12(FP),J
D	4(J),G;q(F)(G*1),G;I	G,$32;y	a0;B	E,F;A	48a,G;Q	a9;a0:A	48a,H;D-4(H),G;A	G,52a;A$0,(F)(G*1);T$-4,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn33737(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;U	a1;A	48a,G;Q	a9;a1:B	32(F),N;A	52a,S;A(N)(S*1),S;K	S,S;AV	a2;A	48a,G;Q	a9;a2:D	4(E),S;A(S)(N*1),S;K	S,S;U	a3;A	48a,G;Q	a9;a3:
A	l2+16(FP),M
I	M,$16;Z	a4;I	M,$32;U	a8;T$4,S;a4:A	S,S;A(S)(N*1),S;K	S,S;U	a5;A	48a,G;Q	a9;a5:A	48a,O;D-8(O),M;A	M,52a;A	S,(N)(M*1);T$-8,O;B	F,E
A	l3+20(FP),J
A$1,H;A$-1,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn35513(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:W	E,E
A E,r0+24(FP)
c
a7:B	32(F),H;A	52a,J;A(J)(H*1),J;A	48a,G;D-12(G),O;A	J,(H)(O*1);Q	a9;a8:A	48a,G;a9:A	G,80(F)
A	l3+20(FP),E
A E,r0+24(FP)
c

TEXT ·Fn33819(SB),$88-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),F;A	96(E),N;A	F,S;t	N,F;I	F,$65536;AK	a0;P Hp4(SB);Q	ai;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	S,76a;B	32(E),F;D-80(S),N;A	N,80(E);D-68(S),N;A	O,(F)(N*1);D-64(S),M;A	M,64a;D-60(S),V;AG$8,(F)(V*1);A	M,X;A$26254004,(F)(X*1);D-68(S),X;A	X,X;A(X)(F*1),X;K	X,X;U	a1;AG$2,(F)(V*1);Q	a8;a1:I	G,$-1;Aa	a2;AR	R13B;AP	R15B;R	R15B,f;R	R13B,d;K	f,d;Z	a3;a2:AG$1,(F)(V*1);D-52(S),V;B$0,(F)(V*1);Q	a8;a3:I	G,$-1;Z	a4;A$8,O;Q	a5;a4:A	N,72a;A	V,68a;A	X,60a;A	d,56a;A	X,J;B E,(g);A J,8a;P ·gcasmFwdFn35766(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	68a,G;q(F)(G*1),O
A	l1+12(FP),H
A	l0+8(FP),J
A	72a,N;A	76a,S;A	64a,M;A	G,V;A	60a,X;A	56a,d;A	E,G
B	m+0(FP),E
a5:I	G,$1023;AQ	a6;s$31,O;A	G,f;AC$5,G;AA	G,O;Q	a7;a6:D-56(S),f;A	G,(F)(f*1);AA$-32,O;A	G,f;a7:D-48(S),G;A	X,(F)(G*1);AG	O,(F)(V*1);D-52(S),V;D(d)(f*1),X;A	X,(F)(V*1);a8:A(F)(N*1),N;D-76(S),V;A	N,(F)(V*1);D-72(S),N;A$0,(F)(N*1);K	J,J;Z	ab;A$25837900,H;A$25884568,O;W	G,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn15043(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ac;K	E,E;U	a9;B	F,E;A	64a,M;Q	ab;a9:B	32(F),G
A	l0+8(FP),J
A	J,N;A(N)(G*1),N
A	l1+12(FP),S
K	S,S;Z	aa;T$132,N;n	N,G;C(G),G;B	64(F),N;k	N,G;z	ah;B	56(F),N;v$4,G;B(G)(N*1),E;B	8(G)(N*1),G;B	Ty2(SB),N;k	E,N;U	ag;B(G),N;A	76a,O;T$-72,O;B	F,E;A	64a,H;B	G,F;r$-32;P	N;r$32
B	m+0(FP),E
I	40(E),$0;U	ac;A	64a,M;Q	ab;aa:D	128(N),O;n	O,G;C(G),G;B	64(F),O;k	O,G;z	af;B	56(F),O;v$4,G;B(G)(O*1),E;B	8(G)(O*1),G;B	Ty9(SB),O;k	E,O;U	ae;B(G),O;B	F,E;A	64a,H;B	G,F;r$-32;P	O;r$32
B	m+0(FP),E
I	40(E),$0;U	ac;A	64a,M;ab:A	M,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	ad;ac:
c
ad:A	76a,E;A	E,80(H)
c
ae:B	O,J;B	Ty1(SB),H;P	Tsig(SB);af:P	Tbnd(SB);ag:B	N,J;B	Ty1(SB),H;P	Tsig(SB);ah:P	Tbnd(SB);ai:Q	ai

TEXT ·Fn33927(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	H,H;AV	a0;B	32(E),E;D	380(J),F;T$384,J;A(F)(E*1),G;A(J)(E*1),O;u	H;Q	a2;a0:
c
a1:A	S,G;a2:I	G,O;Z	a0;A	G,N;q(E)(N*1),N;K	O,O;U	a3;K	N,N;Z	a5;a3:D	2(G),S;A	S,(E)(F*1);s$64512,N;I	N,$55296;U	a4;I	O,S;Z	a4;A	S,N;q(E)(N*1),N;s$64512,N;I	N,$56320;U	a4;D	4(G),S;A	S,(E)(F*1);a4:AM	H;I	H,$1;AJ	a1;Q	a0;a5:A	G,(E)(J*1)
c

TEXT ·Fn33974(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;Aa	a0
B	E,m+0(FP)
B	32(E),G;D-32(N),O;A	O,80(E);A	J,O;A$25890032,(G)(O*1);D	76(J),O;A(O)(G*1),N;K	N,N;Z	a2
A	J,l0+8(FP)
A	O,60a;D	80(J),S;A(S)(G*1),M;K	M,M;AV	a4;A	S,56a;W	H,H;W	F,F;Q	a6;a0:P Hp4(SB);a1:AN	E,E;Q	a1;a2:B$0,(G)(O*1);B E,(g);A J,8a;P ·gcasmFwdFn34167(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a3;T$32,80(H)
A E,r0+16(FP)
c
a3:W	E,E
A E,r0+16(FP)
c
a4:A	N,J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),G
A	l0+8(FP),J
A	60a,O;Q	a2;a5:T$4,H;A	N,F;a6:A(G)(O*1),N;T	H,N;A	N,N;A(N)(G*1),N;K	N,N;Z	a7;A	N,M;A(M)(G*1),M;T$4,M;n	M,G;C(G),G;B	64(E),M;k	M,G;z	a9;B	56(E),M;v$4,G;B(M)(G*1),V;B	8(M)(G*1),G;B	Ty7(SB),M;k	V,M;U	a8;A	H,52a;A	F,48a;B(G),H;A	N,J;B	G,F;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),G;A	56a,O;A(O)(G*1),M;A	52a,H;A	48a,F
A	l0+8(FP),J
A	60a,O;A	56a,S;a7:D	1(F),N;I	M,N;AQ	a5;A(G)(O*1),N;Q	a4;a8:B	V,E;B	M,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);AN	E,E

TEXT ·Fn33982(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),F;A	H,G;t	F,H;I	H,$65536;AK	a0;P Hp4(SB);Q	af;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;D-32(G),F;A	F,80(E);A	J,F;A$25890188,(H)(F*1);D	84(J),F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
D	4(J),O;A(O)(G*1),O;K	O,O;Z	a1;A	O,N;A(N)(G*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	ae;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	ad;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
a1:D	8(J),O;A(O)(G*1),O;K	O,O;Z	a2;A	O,N;A(G)(N*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	ac;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	ab;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
a2:D	12(J),O;A(O)(G*1),O;K	O,O;Z	a3;A	O,N;A(G)(N*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	aa;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	a9;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
a3:D	16(J),O;A(O)(G*1),O;K	O,O;Z	a4;A	O,N;A(G)(N*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	a8;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	a7;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5
A	l0+8(FP),J
a4:T$20,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:W	E,E
A E,r0+16(FP)
c
a6:T$32,80(H)
A	l0+8(FP),E
A E,r0+16(FP)
c
a7:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ae:P	Tbnd(SB);af:Q	af

TEXT ·Fn33983(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),F;A	H,G;t	F,H;I	H,$65536;AK	a0;P Hp4(SB);Q	af;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),H;D-32(G),F;A	F,80(E);A	J,F;A$25890188,(H)(F*1);D	84(J),F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
D	4(J),O;A(O)(G*1),O;K	O,O;Z	a1;A	O,N;A(N)(G*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	ae;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	ad;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
a1:D	8(J),O;A(O)(G*1),O;K	O,O;Z	a2;A	O,N;A(G)(N*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	ac;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	ab;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
a2:D	12(J),O;A(O)(G*1),O;K	O,O;Z	a3;A	O,N;A(G)(N*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	aa;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	a9;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G
A	l0+8(FP),J
a3:D	16(J),O;A(O)(G*1),O;K	O,O;Z	a4;A	O,N;A(G)(N*1),N;T$4,N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	a8;B	56(E),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty7(SB),G;k	S,G;U	a7;B(F),H;A	O,J;r$-24;P	H;r$24
B	m+0(FP),E
I	40(E),$0;U	a5
A	l0+8(FP),J
a4:T$20,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a5
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:
c
a6:T$32,80(H)
c
a7:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ae:P	Tbnd(SB);af:Q	af

TEXT ·Fn34085(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;D	72(J),G;q(G)(F*1),N;AE$0,N;y	a0;D	8(J),G;q(G)(F*1),F;AE$0,F;y	a1;Q	a3;a0:D	8(J),S;q(S)(F*1),S;AE$0,S;AI	a1;D	76(J),M;A(M)(F*1),M;D	12(J),V;A(V)(F*1),V;AO	N,N;A	N,X;AD$5,N;AO	S,S;A	S,d;AD$5,S;K	X,X;Aj	M,N;K	d,d;Aj	V,S;I	S,N;U	a1;D	20(J),S;A(S)(F*1),H;D	84(J),S;A(S)(F*1),S;q(G)(F*1),F;D(N)(N*1),O;D	10(J),G;D	74(J),N;K$2,d;l	G,H;K$2,F;l	N,S;A	S,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn37983(SB);C 24a,E;K	E,E;Z	a3
B	m+0(FP),E
A	l0+8(FP),J
a1:D	68(J),F;D	4(J),H;A	F,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35527(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),H
A	l0+8(FP),J
D	264(J),F;A(H)(F*1),F;D	260(J),G;n	G,H;K	F,F;AP(H);B E,(g);A J,8a;P ·gcasmFwdFn34086(SB)
B	m+0(FP),H
I	40(H),$0;Z	a3;a2:
c
a3:
c

TEXT ·Fn34131(SB),$96-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),H;A	96(E),F;A	H,G;t	F,H;I	H,$65536;AK	a0;P Hp4(SB);Q	ab;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,84a;D-80(G),H;A	H,80(E);A$76,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a6;K	E,E;Z	a8;A	E,68a;B	32(H),F;A	84a,G;D-68(G),N;A	N,80a;A$25892832,(F)(N*1);D-64(G),S;A	S,72a;D-60(G),M;AG$8,(F)(M*1);A	S,V;A$26254004,(F)(V*1);D-68(G),V;A	V,V;A(V)(F*1),J;K	J,J;U	a1;AG$2,(F)(M*1);Q	a4;a1:A	M,76a;A	J,64a;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn35766(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	76a,G;q(F)(G*1),O;I	E,$1023;AQ	a2;s$31,O;A	E,N;AC$5,E;AA	O,E;A	E,O;A	N,E;A	84a,N;Q	a3;a2:A	84a,N;D-56(N),S;A	E,(F)(S*1);AA$-32,O;a3:D-48(N),S;A	64a,M;A	M,(F)(S*1);AG	O,(F)(G*1);D-52(N),G;D	1(E),S;A	S,(F)(G*1);A	68a,E;A	72a,S;a4:A	E,J;W	O,O;B	H,E;A	S,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn34166(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	E,60a;B	F,E;A	72a,J;B E,(g);A J,8a;P ·gcasmFwdFn35521(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),G;A	80a,O;A(O)(G*1),O;A	84a,N;D-72(N),S;A	O,(G)(S*1);A	60a,O;A	O,S;A$25892888,(G)(S*1)
A	l0+8(FP),S
T$68,S;A(S)(G*1),J;K	J,J;U	a5;B	E,H;A	68a,E;Q	a8;a5:A	J,S;A(S)(G*1),S;T$12,S;n	S,G;C(G),G;B	64(E),S;k	S,G;z	aa;B	56(E),S;v$4,G;B(S)(G*1),M;B	8(S)(G*1),F;B	Ty6(SB),G;k	M,G;U	a9;B(F),H;r$-32;P	H;r$32
B	m+0(FP),H
I	40(H),$0;U	a6;A	60a,J;A	E,F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn34169(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:W	E,E
A E,r0+16(FP)
c
a7:A	68a,E;B	F,H;a8:A	84a,F;A	F,80(H)
A E,r0+16(FP)
c
a9:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:Q	ab

TEXT ·Fn34140(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),F;A	96(E),G;A	F,O;t	G,F;I	F,$65536;AK	a0;P Hp4(SB);Q	a6;a0:
B	E,m+0(FP)
A	H,l1+12(FP)
D-32(O),F;A	F,80(E);B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn34168(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a3;A	E,40a;B	32(F),G;A	E,O;A$25893180,(G)(O*1);D	76(E),J
A	l1+12(FP),H
T$76,H;B	F,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a3;A	40a,J;T$140,J
A	l1+12(FP),H
T$140,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn35514(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),H
A	l1+12(FP),F
D	204(F),G;B(H)(G*1),G;A	40a,O;D	204(O),N;B	G,(H)(N*1);D	212(F),G;R(H)(G*1),G;D	212(O),N;AB	SIB,(H)(N*1);T$216,F;A(H)(F*1),G;K	G,G;U	a1;W	F,F;Q	a5;a1:A	F,44a;A$220,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a3;B	32(H),F;K	E,E;U	a2;B	H,E;A	40a,O;B	F,H;W	F,F;Q	a5;a2:A	44a,G;A(F)(G*1),F;A	E,J;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;P ·Fn34140(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:B	32(F),H;A	40a,O;A	E,J;B	F,E;A	J,F;a5:D	216(O),J;A	F,(H)(J*1);T$32,80(E);A	O,E
A E,r0+16(FP)
c
a6:Q	a6

TEXT ·Fn3424(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	a9;a0:
B	E,m+0(FP)
B	32(E),G;D-32(N),O;A	O,80(E);D	8(J),O;R(O)(G*1),O;I	O,$8;U	a3;D	8(H),O;R(O)(G*1),O;I	O,$8;U	a3;A	J,O;A(O)(G*1),O;D	20(O),N;A(N)(G*1),N;T$96,N;A(G)(N*1),N;A	H,S;A(S)(G*1),S;D	20(S),M;A(M)(G*1),M;T$96,M;A(G)(M*1),M;I	M,N;U	a3;D-32(S),N;A	N,N;T$-32,O;A	O,O;A(O)(G*1),J;A(N)(G*1),H;K	J,J;U	a1;K	H,H;AP	CL;R	CL,H;Q	a6;a1:K	H,H;U	a2;A$1,H;Q	a6;a2:A	J,O;A(O)(G*1),O;T$12,O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a8;B	56(E),O;v$4,G;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty10(SB),G;k	N,G;U	a7;B(F),G;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;U	a4;W$1,E;A	E,H;B	G,E;Q	a6;a3:B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13586(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:W	E,E
A E,r0+16(FP)
c
a5:A	E,H;B	F,E;a6:T$32,80(E);A	H,E
A E,r0+16(FP)
c
a7:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:Q	a9

TEXT ·Fn34245(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;D	12(J),N;A(N)(F*1),N;D(N)(H*8),S;A	S,S;T$8,J;A(F)(J*1),J;A(S)(F*1),S;A(J)(F*1),J;Q	a1;a0:AM	G;A	H,S;A	E,H;a1:A	S,M;AY$31,S;W	S,M;t	S,M;D(M)(J*1),S;D(S)(O*1),S;D	1(S),S;A	S,S;R(S)(F*1),S;D(N)(H*8),M;D	8(M),M;Q	a3;a2:T$8,M;A	E,H;a3:A	M,V;A(V)(F*1),V;D	1(H),E;A	V,H;AY$31,V;A	V,X;W	H,V;t	X,V;T	J,V;D(V)(O*1),V;D	1(V),V;A	V,V;R(V)(F*1),V;I	V,S;Z	a2;I	G,$1;AQ	a0
A E,r0+24(FP)
c

TEXT ·Fn34286(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),F;D-32(F),G;B	32(E),O;A	G,80(E);K	H,H;AK	a0;A	J,G;AB$45,(O)(G*1);A	H,G;Ag	G;K	H,H;A	G,H;a0:Ay	SIB;D-3(F),N;AB$0,(O)(N*1);R	SIB,G;D-3(F),N;A	G,S;Q	a2;a1:B	V,H;a2:AM	N;A	N,M;u	G;A	H,V;A$3435973837,X;An	X,V;Af$35,V;D(V)(V*1),X;D(X)(X*4),X;A	H,d;t	X,H;AA$48,H;AB	CL,(O)(M*1);I	d,$10;y	a1
B	E,m+0(FP)
A	F,40a;A	G,44a;T	S,J;A	N,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37985(SB);C 16a,E;A	40a,F
B	m+0(FP),G
A	F,80(G);A	44a,E
A E,r0+16(FP)
c

TEXT ·Fn34288(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	J,J;Z	a1;K	H,H;Z	a0;K	O,O;Z	a2;B	32(E),F;Q	a5;a0:A$1,E
A E,r0+24(FP)
c
a1:K	H,H;A$0,E;A$-1,H;l	H,E
A E,r0+24(FP)
c
a2:W	E,E;a3:
A E,r0+24(FP)
c
a4:AM	O;u	J;u	H;a5:A	H,G;A	J,N;R(N)(F*1),N;R(G)(F*1),G;K	N,N;Z	a8;R	SIB,S;K	S,S;Z	a7;D-65(N),S;R	R9B,S;D-65(G),M;R	R10B,M;A	N,V;AA$32,N;A	G,X;AA$32,G;I	S,$26;Aq	N,V;I	M,$26;Aq	G,X;R	R12B,G;t	G,V;K	V,V;U	a6;I	O,$1;U	a4;Q	a2;a6:A	V,E;Q	a3;a7:A$1,E
A E,r0+24(FP)
c
a8:R	SIB,H;K	H,H;A$0,E;A$-1,H;l	H,E
A E,r0+24(FP)
c

TEXT ·Fn3429(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);W	J,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),H
A	l0+8(FP),F
D	28(F),G;A(H)(G*1),G;K	G,G;Z	a0;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a6
c
a0:T$16,F;A(F)(H*1),J;A	J,52a;T$-16,J;B E,(g);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),F;A	52a,G;T$-8,G;A	G,G;A(G)(F*1),G;K	G,G;Z	a5;D	56(G),E;A(E)(F*1),E;D	48(G),H;K$65280,E;U	a1;A	H,E;Q	a4;a1:R	AL,E;I	E,$10;U	a2;A	H,E;A(E)(F*1),E;D	17(E),H;R(F)(H*1),H;T$8,E;K	H,H;Z	a4;Q	a3;a2:A	H,E;a3:A	E,J;A(F)(J*1),J;u(F)(J*1);a4:A	E,H;B(F)(H*1),H;T$8,E;A(E)(F*1),E
A	l1+12(FP),J
D	8(J),G;A	E,(F)(G*1);A	J,E;B	H,(F)(E*1)
c
a5:W	J,J;A$8641336,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	a7;a6:
c
a7:
c

TEXT ·Fn34457(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;B	·_consts+2696(SB),N;R(N)(F*1),N;K	N,N;Z	a0
A	J,l0+8(FP)
A$9844352,H;Q	ar;a0:A$42,H;a1:D	8(J),N;A(F)(N*1),S;K	S,S;Z	a5;A	H,M;AD$23,H;s$256,H;A	S,V;D	12(J),X;A(F)(X*1),d;D	1(S),f;D(M)(H*1),G;R(V)(F*1),M;K	d,d;AK	a2;A	N,68a;I	M,$16;y	aj;Q	ah;a2:I	M,G;U	ag;A	f,(F)(N*1);D-1(d),H;A	H,(F)(X*1);K	d,d;Z	a3;A$1,E;Q	af;a3:A	f,H;R(F)(H*1),H;I	H,$32;y	a4;A$1,E;Q	af;a4:s$1,H;W$3,H;Q	a6;a5:W	H,H;a6:I	H,$1;U	a7;W	H,H;Q	ac;a7:I	H,$2;U	ad;A(F)(N*1),H;A	H,J;R(F)(J*1),J;AD$1,J;I	J,$80;AQ	a8;D-16(J),H;Q	ac;a8:D	1(H),G;I	J,$107;AJ	a9;A	G,G;R(F)(G*1),H;AC$8,J;AA	J,H;T$-20736,H;Q	ac;a9:I	J,$125;AJ	aa;D	2(H),O;R(F)(O*1),H;A	G,G;R(F)(G*1),F;AC$16,J;AC$8,F;AA	J,F;AA	F,H;T$-7077888,H;Q	ac;aa:D	3(H),O;D	2(H),N;A	G,G;R(F)(O*1),O;R(F)(N*1),N;R(F)(G*1),G;I	J,$126;U	ab;AC$8,N;AC$16,G;AA	N,G;AA	G,O;A	O,H;Q	ac;ab:D	4(H),J;R(F)(J*1),H;AC$16,N;AC$24,G;AA	N,G;AC$8,O;AA	O,G;AA	G,H;ac:A	H,E
A E,r0+16(FP)
c
ad:I	H,$3;U	ae;A$1,E
A E,r0+16(FP)
c
ae:A$-1,E
A E,r0+16(FP)
c
af:A	E,H;Q	a6;ag:A$0,(F)(N*1);W	E,E;Q	af;ah:A	f,H;A	M,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn34231(SB);C 24a,E
B	m+0(FP),F
B	32(F),F;A	68a,N;A	E,H;Q	a6;ai:A	M,H;A	S,M;A	f,S;A	H,f;aj:R	R10B,V;I	V,$31;z	an;AE$0,M;AI	ag;I	V,$162;AI	am;I	V,$215;AJ	ak;D	2(S),f;Q	am;ak:I	V,$251;AJ	al;D	3(S),f;Q	am;al:AD$1,M;s$1,M;D(f)(M*1),f;D	3(f),f;am:A	f,S;R(S)(F*1),S;D	1(f),M;I	S,$16;y	ai;A	M,f;A	S,M;Q	ah;an:A	f,H;R(H)(F*1),H;I	H,G;U	ag;D	2(S),H;A	H,(F)(N*1);D-17(M),J;A	J,(F)(X*1);I	V,$16;Z	ao;A$1,E;Q	af;ao:A	H,H;R(F)(H*1),H;I	H,$32;y	ap;A$1,E;Q	af;ap:s$1,H;W$3,H;Q	a6;aq:u	H;A	S,N;ar:A	H,S;R(S)(F*1),S;K	S,S;Z	ay;D	8(J),M;A(F)(M*1),V;K	V,V;U	as;W	N,N;Q	ax;as:A	V,X;D	12(J),d;A(F)(d*1),f;R	R8B,G;D	1(V),N;R(X)(F*1),X;K	f,f;Aa	av;I	X,G;U	b5;A	N,(F)(M*1);D-1(f),M;A	M,(F)(d*1);K	f,f;Z	at;A$1,G;Q	b8;at:A	N,N;R(F)(N*1),N;I	N,$32;y	au;A$1,G;Q	b8;au:s$1,N;W$3,N;Q	ax;av:A	H,60a;A	S,64a;I	X,$16;y	b0;aw:A	N,H;A	X,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn34231(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;A	60a,H
A	l0+8(FP),J
A	64a,S;B	N,F;A	E,N
B	m+0(FP),E
ax:AE$0,N;AI	aq;Q	ae;ay:AA$128,N;R	R8B,H;Q	a1;az:A	X,O;A	V,X;A	N,V;A	O,N;b0:R	R12B,f;I	f,$31;z	b4;AE$0,X;AI	b5;I	f,$162;AI	b3;I	f,$215;AJ	b1;D	2(V),N;Q	b3;b1:I	f,$251;AJ	b2;D	3(V),N;Q	b3;b2:AD$1,X;s$1,X;D(N)(X*1),N;D	3(N),N;b3:A	N,V;R(V)(F*1),V;D	1(N),X;I	V,$16;y	az;A	X,N;A	V,X;Q	aw;b4:A	N,N;R(N)(F*1),N;I	N,G;Z	b6;b5:A$0,(F)(M*1);W	G,G;Q	b8;b6:D	2(V),N;A	N,(F)(M*1);D-17(X),M;A	M,(F)(d*1);I	f,$16;Z	b7;A$1,G;Q	b8;b7:A	N,N;R(F)(N*1),N;I	N,$32;y	b9;A$1,G;b8:A	G,N;Q	ax;b9:s$1,N;W$3,N;Q	ax

TEXT ·Fn34472(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	72(J),G;B$0,(F)(G*1);D	12(J),O;AG$2,(F)(O*1);D	80(J),O;B$0,(F)(O*1);D	88(J),O;B$0,(F)(O*1);D	95(J),O;A$0,(F)(O*1);D	4(J),O;A$0,(F)(O*1);D	8(J),O;A$26254004,(F)(O*1);A	J,O;A$25898480,(F)(O*1);A	H,H;A(F)(H*1),F;K	F,F;AQ	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,52a;B	H,56a;A$524,J;B E,(g);A J,8a;P ·gcasmFwdFn34278(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),F;K	E,E;Z	a1;A	E,48a;B	F,64a;D	8(E),J;B	H,E;W	H,H;A$516,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB);A	48a,F;D	4(F),G;B	64a,N;A$32,(N)(G*1);D	12(F),G;A	F,S;A	G,(N)(S*1)
A	l0+8(FP),E
D	76(E),S;A	G,(N)(S*1);A	52a,G;A	F,(N)(G*1);A	E,J;a0:A	J,E
A E,r0+16(FP)
c
a1:B	56a,H;A$7,(F)(H*1)
A	l0+8(FP),E
D	72(E),H;A	H,H;A$0,(F)(H*1)
A E,r0+16(FP)
c
a2:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn34507(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),O;A	O,76a;D-32(O),F;D	4(J),N;n	32(E),N;A	F,80(E);A(N),J;D-8(O),F;A	F,84a;D-12(O),G;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn34566(SB);C 24a,E;K	E,E;Z	a5
B	m+0(FP),F
B	32(F),M;A	84a,G;I	E,G;U	a1;A	76a,V;D-12(V),X
A	l2+16(FP),J
D	4(J),d;R(M)(d*1),f;A(X)(M*1),S;AT(M)(d*1),X;AE$0,f;y	a0;AG$2,(M)(d*1);a0:D	8(J),V;A(V)(M*1),M;AO(X),O;A	O,V;AD$5,V;K	O,O;Aj	M,V;B	F,E;W	H,H;A	V,O;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn35518(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a2;A	76a,G;Q	a4;a1:A	76a,O;D-16(O),N;A	N,80a;A	E,(M)(N*1);D-12(O),N;A(N)(M*1),G;T$-16,O;B	F,E
A	l2+16(FP),J
W	H,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn35513(SB)
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:W	E,E
A E,r0+24(FP)
c
a3:B	32(F),H;A	80a,J;A(J)(H*1),J;A	76a,G;D-20(G),O;A	J,(H)(O*1);a4:A$1,E;Q	a6;a5:
B	m+0(FP),F
A	76a,G;W	E,E;a6:A	G,80(F)
A E,r0+24(FP)
c

TEXT ·Fn34525(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	80(E),N;D-16(N),S;A	S,80(E);A	O,S;A(F)(S*1),M;K	M,M;AV	a0;A$2,S;Q	a4;a0:D	4(H),M;q(F)(M*1),M;K$17,M;U	a3;AO	M,M;AE$1,M;y	a1;D	6(H),S;Q	a2;a1:D	16(H),V;A(V)(F*1),V;K	V,V;Z	a3;A	V,S;a2:
B	E,m+0(FP)
A	N,72a;D	8(H),V;A(V)(F*1),V;D-4(N),X;A	X,76a;A$1,(F)(X*1);D	4(J),X;A(X)(F*1),X;A	M,d;AD$5,M;D	8(J),f;n	f,F;w(F),G;T$-4,N;K	d,d;Aj	V,M;D(S)(M*2),O;A	X,J;A	S,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn34571(SB);C 32a,E
B	m+0(FP),F
B	32(F),S;A	76a,M;A(M)(S*1),S;B	F,E;A	72a,N;Q	a4;a3:A$1,(F)(S*1);A$2,S;a4:A	N,80(E);A	S,E
A E,r0+24(FP)
c

TEXT ·Fn34561(SB),$104-32
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(E),F;A	80(E),M;A	M,72a;D-48(M),V;A	V,80(E);D	4(G),V;q(V)(F*1),X;A	X,d;s$30,X;D-28(M),f;A	f,92a;D-32(M),E;A	E,88a;D-36(M),S;D-20(M),H;A	H,84a;T$-12,M;K$1,d;A$2,d;l	d,X;AG	X,(F)(V*1);B$0,(F)(f*1);A	G,(F)(E*1);A	J,(F)(S*1);B$0,(F)(H*1);AB$0,(F)(M*1);K	N,N;AK	a0
A	l1+12(FP),F
A	O,G;t	F,O;AY$1,O;Q	a1;a0:A	O,G;A	N,O;a1:A	G,80a;A	72a,J;T$-36,J;A	J,76a;K	G,G;l	O,N
B	m+0(FP),E
A	N,H
A	l5+28(FP),O
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn34544(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a7;K	E,E;U	a2;B	32(F),E;Q	a3;a2:B	F,E
A	l0+8(FP),J
A	l1+12(FP),H
A	80a,O;A	76a,G
A	l5+28(FP),N
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn34560(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a7;B	32(F),E;a3:A	92a,H;A(E)(H*1),H;K	H,H;Z	a8;A	84a,J;A(E)(J*1),J;t	H,J;AY$1,J;A	88a,H;A(E)(H*1),H;I	J,$-1;Aa	a8;D	4(H),G;q(G)(E*1),O;AE$4,O;y	a8;D	12(H),N;A(N)(E*1),N;K$2,O;A$29,S;l	S,N;I	J,$-1;U	a6;D	16(H),J;A(J)(E*1),J;AE$1,O;y	a4;D	6(H),J;a4:K	N,N;AV	a5;A	J,S;Q	ad;a5:A	J,N;Q	ac;a6:I	N,J;Ac	J,N;Q	a9;a7:
c
a8:A	72a,E;A	E,80(F)
c
a9:I	N,$1023;AQ	aa;s$31,O;AC$5,N;AA	N,O;Q	ab;aa:T$8,H;A	N,(E)(H*1);AA$-32,O;ab:s$65519,O;AG	O,(E)(G*1);Q	a8;ac:t	N,J;AY$1,J;A	J,N;Q	a9;ad:A	J,M;q(M)(E*1),M;K	M,M;Z	ae;T$2,J;D(S)(N*2),M;I	M,J;AJ	ad;A	S,N;Q	ac;ae:A	S,N;Q	ac

TEXT ·Fn34582(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;D	8(J),F;A(F)(H*1),F;D	4(J),G;n	H,G;AO(G),G;A	G,O;AD$5,G;K	O,O;Aj	F,G;K	G,G;SETLE	DL;AR	R8B;R	DL,F;R	R8B,N;AA	N,F;K	F,F;U	a1;D	16(J),F;A(F)(H*1),F;AE$1,O;y	a0;D	6(J),F;a0:W	E,E;Q	a4;a1:W	E,E;a2:
A E,r0+16(FP)
c
a3:T$2,F;A	J,E;a4:A	F,J;q(H)(J*1),J;I	J,$256;AI	a5;D-8234(J),O;q	O,O;I	O,$65508;AI	a2;T$-8208,J;q	J,J;I	J,$24;y	a6;Q	a2;a5:B	·_consts+2704(SB),O;T	O,J;R(H)(J*1),J;AE$2,J;y	a2;a6:D	1(E),J;I	G,J;BC	DIB;BD	R8B;R	DIB,O;R	R8B,N;K	O,N;U	a3;A	G,E;Q	a2

TEXT ·Fn34671(SB),$40-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	ae;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
D-32(N),G;B	32(E),O;A	G,80(E);K	H,H;AQ	ab;AK	a1;D	1(H),G;Q	a7;a1:A	J,G;A(G)(O*1),G;T$56,G;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a5;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty6(SB),G;k	N,G;U	a4;B(F),H;P	H
B	m+0(FP),H
I	40(H),$0;U	a3;a2:T$32,80(H)
A E,r0+16(FP)
c
a3:W	E,E
A E,r0+16(FP)
c
a4:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	32(H),O;u	G;B	H,E
A	l0+8(FP),J
a7:A	J,N;A(O)(N*1),N;T$48,N;n	N,O;C(O),O;B	64(E),N;k	N,O;z	a9;B	56(E),N;v$4,O;B(O)(N*1),S;B	8(O)(N*1),F;B	Ty6(SB),O;k	S,O;U	a8;A	G,24a;B(F),H;P	H
B	m+0(FP),H
I	40(H),$0;U	a3;A	24a,G;K	G,G;Z	a2;I	E,$-1;U	a6;Q	a2;a8:B	S,E;B	O,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	32(H),O;AM	G;B	H,E
A	l0+8(FP),J
A	G,H;ab:A	J,G;A(O)(G*1),G;T$52,G;n	O,G;C(G),G;B	64(E),O;k	O,G;z	ad;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty6(SB),G;k	N,G;U	ac;A	H,28a;B(F),H;P	H
B	m+0(FP),H
I	40(H),$0;U	a3;A	28a,G;I	G,$2;AI	a2;I	E,$-1;U	aa;Q	a2;ac:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ad:P	Tbnd(SB);ae:Q	ae

TEXT ·Fn34844(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	4(H),G;D	4(J),O;A(O)(F*1),O;A(G)(F*1),G;K	O,O;AV	a0;A	H,H;A	J,J;A(H)(F*1),H;A(J)(F*1),J;A	G,E;A	O,N;W	S,S;Q	a4;a0:W	E,E;a1:I	E,G;A$0,H;A$-1,F;Aj	F,H;a2:A	H,E
A E,r0+16(FP)
c
a3:AM	O;AM	G;u	H;u	J;a4:K	G,G;Z	a6;A	J,M;R(M)(F*1),M;A	H,V;R(V)(F*1),V;w	R10B,X;w	R11B,d;I	d,X;A$1,X;Aj	X,S;A$-1,d;Ac	d,S;I	V,M;U	a5;I	O,$1;U	a3;A	E,G;A	N,E;Q	a1;a5:A	S,H;Q	a2;a6:A$1,E
A E,r0+16(FP)
c

TEXT ·Fn35313(SB),$128-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),F;A	F,84a;D-48(F),N;B	32(E),S;A	N,80(E);K	J,J;U	a0;B E,(g);P ·gcasmFwdFn34392(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a8;B	32(H),S
A	l1+12(FP),H
A	84a,F
A	l3+20(FP),G
A	l2+16(FP),O
A	E,J
B	m+0(FP),E
a0:A	G,N;A(S)(N*1),M;K	M,M;AV	a1;W	O,O;Q	a7;a1:B	N,112a;D-32(F),G;A	G,88a;D-20(F),N;B$0,(S)(N*1);D-28(F),N;A	H,(S)(N*1);D-12(F),H;A	H,108a;AB$0,(S)(H*1);A	G,H;A$25895356,(S)(H*1);D-24(F),H;D-8(F),G;A	G,104a;D-4(F),N;A	N,100a;D-40(F),N;A	N,96a;T$-40,F;A	F,92a;K	O,O;A$0,F;Ac	O,F;A	F,(S)(H*1);A	J,(S)(G*1);B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	100a,G;A	E,(F)(G*1);A	104a,G;B(F)(G*1),G;A	96a,O;B	G,(F)(O*1);B	H,E;A	92a,J;W	H,H;A	H,O;A	88a,G;A	H,N;A	H,S
A	l3+20(FP),M
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;P ·gcasmFwdFn35303(SB)
B	m+0(FP),H
I	40(H),$0;U	a8;B	32(H),F;B	112a,J;A(J)(F*1),G;K	G,G;AV	a2;A	84a,G;W	O,O;Q	a6;a2:A	84a,G;D-16(G),O;A	108a,N;R(F)(N*1),N;A(F)(O*1),O;K	N,N;Z	a3;A$15,(F)(J*1);Q	a6;a3:
A	l3+20(FP),N
K	N,N;Z	a6;K	O,O;Aa	a6
A	l2+16(FP),N
I	N,O;AV	a4
A	l1+12(FP),N
T	O,N;A	N,N;AB$0,(F)(N*1);A(J)(F*1),N;I	N,$-124;U	a6;W	N,N;Q	a5;a4:A$15,N;A$-124,S;AW	S,N;a5:A	N,(F)(J*1);a6:B	H,E;A	G,F;a7:A	F,80(E);A	O,E
A E,r0+24(FP)
c
a8:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn35318(SB),$96-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),F;A	F,48a;D-48(F),N;B	32(E),S;A	N,80(E);K	J,J;U	a0;B E,(g);P ·gcasmFwdFn34392(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a8;B	32(H),S
A	l1+12(FP),H
A	48a,F
A	l3+20(FP),G
A	l2+16(FP),O
A	E,J
B	m+0(FP),E
a0:A	G,N;A(S)(N*1),M;K	M,M;AV	a1;W	O,O;Q	a7;a1:B	N,80a;A	J,52a;D-32(F),G;A	G,56a;D-20(F),N;B$0,(S)(N*1);D-28(F),N;A	H,(S)(N*1);D-12(F),H;A	H,76a;AB$0,(S)(H*1);A	G,H;A$25895356,(S)(H*1);D-24(F),H;D-4(F),G;A	G,72a;D-8(F),G;A	G,68a;D-40(F),G;A	G,64a;T$-40,F;A	F,60a;K	O,O;A$0,F;Ac	O,F;A	F,(S)(H*1);B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;A	72a,G;A	E,(F)(G*1);A	68a,G;A	52a,O;A	O,(F)(G*1);B(F)(G*1),G;A	64a,O;B	G,(F)(O*1);B	H,E;A	60a,J;A	56a,H;A$1,O
A	l3+20(FP),G
B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn35314(SB)
B	m+0(FP),H
I	40(H),$0;U	a8;B	32(H),F;B	80a,J;A(J)(F*1),G;K	G,G;AV	a2;A	48a,G;W	O,O;Q	a6;a2:A	48a,G;D-16(G),O;A	76a,N;R(F)(N*1),N;A(F)(O*1),O;K	N,N;Z	a3;A$15,(F)(J*1);Q	a6;a3:
A	l3+20(FP),N
K	N,N;Z	a6;K	O,O;Aa	a6
A	l2+16(FP),N
I	N,O;AV	a4
A	l1+12(FP),N
T	O,N;A	N,N;AB$0,(F)(N*1);A(J)(F*1),N;I	N,$-124;U	a6;W	N,N;Q	a5;a4:A$15,N;A$-124,S;AW	S,N;a5:A	N,(F)(J*1);a6:B	H,E;A	G,F;a7:A	F,80(E);A	O,E
A E,r0+24(FP)
c
a8:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn35428(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	8(J),G;A(G)(F*1),G;A	G,N;A(N)(F*1),N;I	H,N;Aa	a2;T$16,J;A(J)(F*1),J;D-1(J),N;I	J,$2;Aa	a1;D(G)(J*4),J;D-8(J),J;A	J,J;A(J)(F*1),J;I	J,H;AV	a0;A	N,J;AD$1,N;K	N,N;Z	a4;W	E,E;Q	a7;a0:A	N,J;Q	a4;a1:A	N,J;Q	a4;a2:I	O,N;Ay	CL;R	CL,H;a3:A	H,E
A E,r0+24(FP)
c
a4:AE$0,J;y	a5;W	H,H;Q	a3;a5:D(G)(J*4),H;A	H,H;A(F)(H*1),N;Q	a2;a6:A	N,S;A	J,N;A	S,J;a7:D(G)(N*4),S;A	S,S;A(F)(S*1),S;I	S,H;AQ	a8;A	N,E;a8:AQ	a9;A	J,N;a9:D(E)(N*1),J;AD$1,J;I	E,J;U	a6;A	N,J;Q	a4

TEXT ·Fn3550(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	O,O;Z	a0;W	J,J;A$8989971,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a1;W	E,E
A E,r0+24(FP)
c
a0:B	32(E),F;A	H,H;B	H,56a;A(H)(F*1),H;A	H,48a;B E,(g);P ·gcasmFwdFn11445(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a1;A	E,52a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn13459(SB)
B	m+0(FP),H
I	40(H),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:B	32(H),H;B	56a,F;A(H)(F*1),J;u(H)(J*1);A	52a,E;D	56(E),J;A$776,(H)(J*1);A(F)(H*1),F;D	48(E),J;A	F,(H)(J*1);D	80(E),F;A	48a,J;D-16(J),G;A	G,(H)(F*1);D	64(E),F;A$21355392,(H)(F*1);D-8(J),F;A	F,F;A(F)(H*1),J;K	J,J;U	a3;A$-1,J;Q	a4;a3:T$88,J;A(J)(H*1),J;AD$28,J;B	·_consts+264(SB),G;T	G,J;n	H,J;w(J),J;a4:D	84(E),G;n	H,G;I	J,$2;AR(G);A(F)(H*1),F;K	F,F;U	a5;W	F,F;Q	a6;a5:T$108,F;A(F)(H*1),F;a6:D	120(E),J;B$0,(H)(J*1);D	112(E),J;A$0,(H)(J*1);D	104(E),J;A$0,(H)(J*1);D	88(E),J;C	F,F;B	F,(H)(J*1)
A E,r0+24(FP)
c

TEXT ·Fn35715(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	O,O;AK	a0;A$-1,H;Q	a7;a0:A	H,F;AD$28,H;B	32(E),G;s$268435455,F;I	H,$8;U	a3;K	F,F;U	a1;A$-1,H;Q	a7;a1:D	4(J),H;A(H)(G*1),H;D(H)(F*4),H;A	H,F;A(G)(F*1),F;I	F,O;AQ	a2;A$-1,H;Q	a7;a2:D(H)(O*4),H;D	4(H),H;A	H,H;A(G)(H*1),E
A E,r0+24(FP)
c
a3:I	H,$9;U	a6;D	8(J),H;T	F,F;T(G)(H*1),F;A	F,H;q(H)(G*1),H;I	O,H;AI	a4;A$-1,H;Q	a7;a4:D(F)(O*2),H;D	2(H),H;A	H,H;q(H)(G*1),H;D	32(J),F;A(F)(G*1),F;I	F,H;AQ	a5;T$28,J;t	F,H;T(G)(J*1),H;a5:AA$1610612736,H;Q	a7;a6:A$-1,H;a7:A	H,E
A E,r0+24(FP)
c

TEXT ·Fn35798(SB),$48-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	J,J;U	a0;W	H,H;Q	ac;a0:K	H,H;U	a1;W	H,H;Q	ac;a1:B	32(E),G;A	J,O;A(O)(G*1),O;I	O,$878368812;Z	a2;W	H,H;Q	ac;a2:A	H,O;A(O)(G*1),O;I	O,$878368812;Z	a3;W	H,H;Q	ac;a3:D	52(J),O;A(O)(G*1),O;D	52(H),N;A(N)(G*1),S;I	S,O;Z	a4;W	H,H;Q	ac;a4:D	60(J),S;A(S)(G*1),S;D	60(H),M;A(M)(G*1),M;I	M,S;Z	a5;W	H,H;Q	ac;a5:
B	E,m+0(FP)
D	40(J),S;A(S)(G*1),S;D	28(J),M;A(M)(G*1),M;I	M,S;Aa	a6;D	32(J),O;C	S,S;n(G)(O*1),S;Q	a7;a6:T$40,O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	ag;B	56(E),O;v$4,G;B(G)(O*1),S;B	8(G)(O*1),F;B	Ty14(SB),G;k	S,G;U	af
A	H,l1+12(FP)
A	N,28a;B(F),H;P	H
B	m+0(FP),H
I	40(H),$0;U	a9;B	32(H),G
A	l1+12(FP),H
A	28a,N;B	E,S
B	m+0(FP),E
a7:D	40(H),O;A(G)(O*1),O;D	28(H),M;A(G)(M*1),M;I	M,O;Aa	a8;T$32,H;C	O,F;n(G)(H*1),F;Q	ab;a8:A(G)(N*1),O;T$40,O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	ae;B	56(E),O;v$4,G;B(G)(O*1),N;B	8(G)(O*1),F;B	Ty14(SB),J;k	N,J;U	ad;B	S,32a;B(F),G;A	H,J;P	G
B	m+0(FP),H
I	40(H),$0;Z	aa;a9:W	E,E
A E,r0+16(FP)
c
aa:B	32a,S;B	E,F;ab:k	F,S;AR	CL;R	CL,H;ac:A	H,E
A E,r0+16(FP)
c
ad:B	N,E;B	Ty1(SB),H;P	Tsig(SB);ae:P	Tbnd(SB);af:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ag:P	Tbnd(SB);AN	E,E

TEXT ·Fn35801(SB),$72-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a7;B	32(E),G;A	J,O;A(G)(O*1),N;I	N,$878368812;U	a6;D	4(J),N;A(N)(G*1),S;AE$2,S;y	a5
B	E,m+0(FP)
A	J,l0+8(FP)
B	O,56a;A	N,52a;D	52(J),M;A	M,48a;A(M)(G*1),V;T$48,V;A(V)(G*1),V;K	V,V;Z	a0;B	64(E),G;C	V,S;k	G,S;z	a9;B	56(E),G;v$4,S;B(G)(S*1),V;B	8(G)(S*1),F;B	Ty7(SB),G;k	V,G;U	a8;B(F),H;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),G;A	52a,H;A(H)(G*1),S
A	l0+8(FP),J
B	56a,O;A	H,N;A	48a,M;a0:A	S,H;s$-5,S;A	S,(G)(N*1);AE$1,H;y	a1;D	56(J),H;A	H,44a;A(H)(G*1),J;B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),G;A	44a,H;A$0,(G)(H*1)
A	l0+8(FP),J
D	24(J),H;A$0,(G)(H*1);A	52a,H;A(H)(G*1),S;s$-3,S;A	S,(G)(H*1);B	56a,O;A	48a,M;a1:A$0,(G)(M*1);AE$0,S;y	a4;A$0,(G)(O*1);B E,(g);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),H
I	40(H),$0;Z	a3;a2:
c
a3:
c
a4:
c
a5:
c
a6:
c
a7:
c
a8:B	V,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);AN	E,E

TEXT ·Fn35805(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	O,G;A(G)(F*1),N;K	N,N;AV	a0;W	E,E;Q	a1;a0:D	12(H),N;A(N)(F*1),N;K	N,N;AQ	a3
B	E,m+0(FP)
A	H,l1+12(FP)
B	G,56a;A$64,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn35800(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),H;B	56a,F;A(F)(H*1),F;K	F,F;AQ	a1;D	60(E),F
A	l1+12(FP),J
A	J,(H)(F*1);D	52(E),F;A$26275256,(H)(F*1);D	8(E),F;A$0,(H)(F*1);D	88(E),F;B$-1,(H)(F*1);D	32(E),F;B$-1,(H)(F*1);D	40(E),F;B$1,(H)(F*1);D	16(E),F;B$0,(H)(F*1);D	28(E),F;A$1,(H)(F*1);D	16(J),F;n	H,F;C(F),F;D	80(E),J;B	F,(H)(J*1);D	56(E),F;A(H)(F*1),F;D	64(E),J;A	F,(H)(J*1);D	48(E),J;A	F,(H)(J*1);D	68(E),J;T$32,F;A	F,(H)(J*1);a1:
A E,r0+24(FP)
c
a2:W	E,E
A E,r0+24(FP)
c
a3:A$16,(F)(G*1);W	E,E
A E,r0+24(FP)
c

TEXT ·Fn36062(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;D-16(F),N;B	32(E),S;A	N,80(E);K	J,J;Z	a4;K	O,O;Z	a3;A	J,N;q(S)(N*1),N;I	N,$2;U	a2;D	24(J),G;A(S)(G*1),G;I	G,O;AI	a0;A$-1,H;Q	a1;a0:
A	H,l1+12(FP)
A	F,52a;D-8(F),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn36056(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a5;B	32(F),H;A	52a,J;D-8(J),G;A(H)(G*1),G
A	l1+12(FP),O
A	O,O;A	G,(H)(O*1);A	E,H;B	F,E;A	J,F;a1:A	F,80(E);A	H,E
A E,r0+24(FP)
c
a2:A$9560245,J;A$9132116,H;A$721,O;A$8491772,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;P Hp4(SB);Q	a8;a3:A$9260364,J;A$9132116,H;A$720,O;A$8491772,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;P Hp4(SB);Q	a7;a4:A$9260470,J;A$9132116,H;A$719,O;A$8491772,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;P Hp4(SB);Q	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:Q	a6;a7:Q	a7;a8:Q	a8

TEXT ·Fn36151(SB),$64-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),S;A	J,M;A(S)(M*1),V;I	H,V;AJ	a0;W	E,E;Q	a8;a0:
B	E,m+0(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
B	M,48a;W	F,F;W	J,J;Q	a2;a1:B	G,E
A	l3+20(FP),G
A	S,V;A	N,F;A	M,J
A	l4+24(FP),N
B	48a,M;B	O,S
A	l2+16(FP),O
a2:D	20(G),X;n	X,S;C(S),S;B	64(E),X;k	X,S;z	af;B	56(E),X;v$4,S;B(S)(X*1),d;B	8(S)(X*1),S;B	Ty10(SB),X;k	d,X;U	ae;A	J,32a;A	F,40a;A	V,44a;B(S),G;A	V,J;B	S,F;P	G
B	m+0(FP),G
I	40(G),$0;U	a9;B	32(G),O
A	l3+20(FP),N
A	N,S;n	S,O;C(O),O;B	64(G),S;k	S,O;z	ad;B	56(G),S;v$4,O;B(O)(S*1),M;B	8(O)(S*1),F;B	Ty6(SB),J;k	M,J;U	ac;A	E,36a;B(F),H;B	G,E;A	44a,J;P	H
B	m+0(FP),H
I	40(H),$0;U	a9;B	32(H),G;A	36a,J;I	J,$127;AJ	a7
A	l3+20(FP),O
D	48(O),N;n	N,G;C(G),G;B	64(H),N;k	N,G;z	ab;B	56(H),N;v$4,G;B(G)(N*1),S;B	8(G)(N*1),F;B	Ty10(SB),G;k	S,G;U	aa;A	E,28a;B(F),G;B	H,E;A$4,H;P	G
B	m+0(FP),G
I	40(G),$0;U	a9;B	32(G),O;K	E,E;Z	a6;A	36a,N;I	N,$55;AJ	a5;D-47(N),S;Ag	S;AD$3,S;A	40a,M;I	M,S;AJ	a4;A	28a,S;A	44a,V;T	V,S;D(N)(M*8),N;D-48(N),N
A	l1+12(FP),H
I	H,S;z	a3;A	32a,M;u	M
A	l2+16(FP),V
I	V,M;AJ	a1;B	48a,M;A	S,V;A	N,E
A	l4+24(FP),N
B	O,S;Q	a8;a3:B	48a,M;A	S,V;A	N,E
A	l4+24(FP),N
B	O,S;Q	a8;a4:A$-200,E
A E,r0+32(FP)
c
a5:
A	l4+24(FP),N
B	48a,M;B	O,S;A	44a,V;A	40a,E;Q	a8;a6:
A	l4+24(FP),N
B	48a,M;B	O,S;A	44a,V;A	40a,E;Q	a8;a7:
A	l4+24(FP),N
B	48a,M;B	G,S;A	44a,V;A	40a,E;a8:A	V,(S)(M*1);A	N,H;A	E,(S)(H*1);W	E,E
A E,r0+32(FP)
c
a9:W	E,E
A E,r0+32(FP)
c
aa:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	M,E;B	Ty1(SB),H;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	d,E;B	X,J;B	Ty1(SB),H;P	Tsig(SB);af:P	Tbnd(SB);AN	E,E

TEXT ·Fn36157(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;A	80(E),N;D-16(N),S;A	S,80(E);D	44(J),S;A(S)(F*1),S;D-12(N),M;A$0,(F)(M*1);T$84,S;A(S)(F*1),S;K	S,S;Z	a3
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,l3+20(FP)
A	N,56a;A	M,60a;D-4(N),G;A	O,(F)(G*1);D-8(N),G;A	H,(F)(G*1);D-8(N),H;D-12(N),O;A	S,J;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn36271(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a5;B	32(F),H;A	60a,J;A(H)(J*1),J;K	J,J;Z	a2;D	8(J),G;A(H)(G*1),G;K	G,G;U	a0;B	F,E;A	56a,N;Q	a4;a0:I	G,$1;U	a1
A	l3+20(FP),O
A	O,O;T$16,J;A	J,(H)(O*1);B	F,E;A	56a,N;A$1,G;Q	a4;a1:T$20,J;A(H)(J*1),J
A	l3+20(FP),O
A	O,O;A	J,(H)(O*1);B	F,E;A	56a,N;Q	a4;a2:B	F,E
A	l0+8(FP),J
A	l2+16(FP),O
A	56a,N;B	H,F
A	l1+12(FP),H
a3:D	40(J),S;A	O,(F)(S*1);T$36,J;A	H,(F)(J*1);A$-217,G;a4:A	N,80(E);A	G,E
A E,r0+24(FP)
c
a5:W	E,E
A E,r0+24(FP)
c

TEXT ·Fn36164(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	160(H),G;A(G)(F*1),O;AE$1,O;AI	a5;AA$2,O;A	O,(F)(G*1);AE$7,J;AI	a0;A	J,G;Q	a1;a0:D	44(H),G;A(F)(G*1),G;T$72,G;AA$128,(F)(G*1);A	J,G;s$384,J;I	J,$384;Z	a4;a1:AE$15,G;y	a2;D	44(H),J;A(F)(J*1),J;D	72(J),O;AA$32768,(F)(O*1);T$80,J;A(J)(F*1),O;s$-1074790402,O;AA$1,O;A	O,(F)(J*1);a2:AE$4,G;y	a3;T$44,H;A(F)(H*1),H;T$72,H;AA$16,(F)(H*1);a3:W	E,E
A E,r0+16(FP)
c
a4:A$-403,E
A E,r0+16(FP)
c
a5:A$-120,E
A E,r0+16(FP)
c

TEXT ·Fn36283(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),H;B	H,40a;A	80(E),F;A	F,24a;D-16(F),G;A	G,80(E);T$-4,F;A	F,36a;A	J,(H)(F*1);A$2,E;A$3,J;A E,(g);A J,4a;P Hp49(SB);C 8a,E;A	24a,H;D(H)(E*4),H;D-4(H),H;A	H,H;B	40a,F;A(F)(H*1),H;D(E)(E*2),G;D-2(G),G;Ag	G;AC$3,G;T$-16,G;Ag	G;C	G,G;A	H,E;B	G,H;AD	H,E;R	AL,H;B	·_consts+2712(SB),G;D(G)(H*2),H;A	H,H;q(F)(H*1),H;A	H,32a;A$1,E;A$3,J;A E,(g);A J,4a;P Hp49(SB);C 8a,E;A	24a,H;D(H)(E*4),H;D-4(H),H;A	H,H;B	40a,F;A(F)(H*1),H;D(E)(E*2),G;D-1(G),G;Ag	G;AC$3,G;T$-16,G;Ag	G;C	G,G;A	H,E;B	G,H;AD	H,E;R	AL,H;B	·_consts+2720(SB),G;D(G)(H*2),H;A	H,H;q(F)(H*1),H;A	H,28a;W	E,E;A$3,J;A E,(g);A J,4a;P Hp49(SB);C 8a,E;A	24a,H;D(H)(E*4),F;D-4(F),F;A	F,F;B	40a,G;A(G)(F*1),F;D(E)(E*2),O;Ag	O;AC$3,O;T$-16,O;Ag	O;C	O,O;A	H,E;B	O,H;AD	H,F;R	DL,H;B	·_consts+2728(SB),F;D(F)(H*2),H;A	H,H;q(G)(H*1),H;A	28a,F;A	32a,O;T	O,F;T	F,H;I	H,$2248;z	a0;W	H,H;Q	a2;a0:A	36a,F;A(F)(G*1),F;B	·_consts+2736(SB),J;D(J)(H*8),J;A	J,J;A(G)(J*1),J;I	J,F;U	a1;B	·_consts+2744(SB),F;D(F)(H*8),F;A	F,F;n	G,F;AO(F),F;K	F,F;Aa	a1;AC$3,H;T$26554112,H;Q	a2;a1:W	H,H;a2:
B	m+0(FP),F
A	E,80(F);A	H,E
A E,r0+16(FP)
c

TEXT ·Fn36548(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a0
B	E,m+0(FP)
B	32(E),G;D	4(J),N;A(N)(G*1),S;K	S,S;Z	a1
A	J,l0+8(FP)
A	N,52a;W	H,H;Q	a7;a0:
c
a1:D	104(J),N;A(G)(N*1),N;K	N,N;Z	a2;D	508(N),S;D	496(N),M;n	G,M;C(M),M;B	64(E),V;A(G)(S*1),O;k	V,M;z	a5;B	56(E),G;v$4,M;B(M)(G*1),S;B	8(M)(G*1),F;B	Ty2(SB),G;k	S,G;U	a4;B(F),G;A	J,H;A	N,J;r$-16;P	G;r$16
B	m+0(FP),G
I	40(G),$0;U	a3
c
a2:B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);Q	a0;a3:
c
a4:B	S,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a5:P	Tbnd(SB);a6:D	384(H),J;A	N,H;a7:A	J,48a;A	H,44a;B E,(g);A J,8a;P ·gcasmFwdFn36468(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),G;A	48a,H;A	H,N;R(G)(N*1),S;AE$0,S;AI	a8;s$252,S;AB	R9B,(G)(N*1);Q	aa;a8:D	104(H),N;A(N)(G*1),J;K	J,J;U	a9;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	48a,H;Q	aa;a9:D	508(J),N;D	496(J),S;n	G,S;C(S),S;B	64(E),M;A(N)(G*1),O;k	M,S;z	ac;B	56(E),G;v$4,S;B(S)(G*1),N;B	8(S)(G*1),F;B	Ty2(SB),G;k	N,G;U	ab;B(F),G;r$-16;P	G;r$16
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),G;A	48a,H;aa:A	44a,N;u	N;A	52a,S;A(G)(S*1),M;I	M,N;AJ	a6
A	l0+8(FP),J
Q	a1;ab:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);AN	E,E

TEXT ·Fn36690(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),H;A	H,88a;T$-48,H;A	H,80(E);B E,(g);A J,8a;P ·gcasmFwdFn36688(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;K	E,E;AK	a0;A	88a,J;A$-1,F;Q	a6;a0:
A	l3+20(FP),G
K	G,G;AK	a1;B	H,E
A	l0+8(FP),J
A$8960644,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn36713(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;B	F,H;A	88a,J;A$-1,F;Q	a6;a1:B	32(H),F;A	88a,N;D-24(N),X
A	l1+12(FP),d
A	d,(F)(X*1);D-32(N),X;B$4294967300,d;B	d,(F)(X*1);D-12(N),X;A	G,(F)(X*1);D-20(N),X;B	d,(F)(X*1)
A	l0+8(FP),J
D	768(J),X;A(X)(F*1),X;T$44,X;A(X)(F*1),F;D-36(N),X;D-32(N),M;B	H,E;A	F,H
A	l2+16(FP),O
A	X,N;W	S,S;A$2,V;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;P ·gcasmFwdFn36662(SB);C 40a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;U	a2;A$7,H;Q	a3;a2:B	32(F),H;D	28(E),G;A(G)(H*1),H;a3:A	H,92a;A	E,J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn36628(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:B	32(H),F;A	88a,J;D-36(J),G;A(G)(F*1),F;A	92a,G;I	G,$1;A$-1,G;l	G,F;a6:A	J,80(H);A	F,E
A E,r0+24(FP)
c

TEXT ·Fn36753(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),N;A	96(E),S;A	N,M;t	S,N;I	N,$65536;AK	a0;P Hp4(SB);Q	au;a0:
B	E,m+0(FP)
B	32(E),N;D-32(M),S;A	S,80(E);B	·_consts+2752(SB),S;A(S)(N*1),S;K	S,S;Z	a1;B	64(E),N;C	S,S;k	N,S;z	at;B	56(E),N;v$4,S;B(N)(S*1),M;B	8(N)(S*1),F;B	Ty5(SB),N;k	M,N;U	as;B(F),N;A	G,O;r$-32;P	N;r$32
B	m+0(FP),G
I	40(G),$0;U	ah;A	E,H;B	G,E;Q	ak;a1:K	G,G;Z	a2;D	100(G),F;A(F)(N*1),G;K	G,G;U	a3;a2:A	J,H;AB$0,(N)(H*1);W	H,H;Q	ak;a3:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	F,60a;A	G,56a;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;D	1(E),H
B	m+0(FP),E
B	32(E),F
A	l1+12(FP),G
I	G,H;AI	a4;A	56a,H;Q	a5;a4:B	·_consts+1008(SB),G;A(G)(F*1),J;A$9765956,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn36870(SB);C 24a,E
B	m+0(FP),E
I	40(E),$0;U	ah;B	32(E),F;A	60a,N;A(N)(F*1),G;A	G,H
A	l1+12(FP),G
a5:
A	l0+8(FP),J
A	J,N;W	H,N;K$3,N;Z	a6;A	G,O;A	J,N;Q	an;a6:K	G,G;AP	R8B;R	R8B,N;K$3,H;U	a7;A	N,V;A	J,S;A	G,M;A	H,N;Q	af;a7:K	G,G;U	a8;A	N,V;A	J,S;A	G,M;A	H,N;Q	af;a8:A	H,N;R(F)(N*1),N;A	J,S;AB	R8B,(F)(S*1);K	N,N;Z	ag;D	1(H),N;D	1(J),S;D-1(G),M;K$3,N;Z	a9;I	G,$1;U	aa;a9:I	G,$1;AP	R11B;R	R11B,V;Q	af;aa:A	N,N;R(F)(N*1),N;A	S,V;AB	R8B,(F)(V*1);K	N,N;Z	ai;D	2(H),N;D	2(J),S;D-2(G),M;K$3,N;Z	ab;I	G,$2;U	ac;ab:I	G,$2;AP	R11B;R	R11B,V;Q	af;ac:A	N,N;R(F)(N*1),N;A	S,V;AB	R8B,(F)(V*1);K	N,N;Z	ai;D	3(H),N;D	3(J),S;D-3(G),M;K$3,N;Z	ad;I	G,$3;U	ae;ad:I	G,$3;AP	R11B;R	R11B,V;Q	af;ae:A	N,N;R(F)(N*1),N;A	S,V;AB	R8B,(F)(V*1);K	N,N;Z	ai;D-4(G),S;D	4(J),M;T$4,H;I	G,$4;AP	R11B;R	R11B,N;A	N,V;A	H,N;A	S,O;A	M,S;A	O,M;af:K	V,V;Z	al;A	N,V;R(F)(V*1),V;K	V,V;Z	ai;I	M,$4;y	am;A	G,O;A	M,G;A	S,J;A	N,H
A	l0+8(FP),N
Q	an;ag:A	G,M;A	J,S;Q	ai;ah:W	E,E
A E,r0+24(FP)
c
ai:K	M,M;Z	aj;B	F,64a;A	S,J;W	H,H;A	M,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB)
B	m+0(FP),E
B	64a,F
A	l0+8(FP),J
A	l1+12(FP),G
aj:D(G)(J*1),H;D-1(H),H;A	H,H;AB$0,(F)(H*1);B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;A	E,H
B	m+0(FP),E
ak:T$32,80(E);A	H,E
A E,r0+24(FP)
c
al:W	M,M;Q	ai;am:A	N,V;A(F)(V*1),V;D-16843008(V),X;Ag	X;AA	V,X;s$-2139062144,X;I	X,$-2139062144;U	ao;A	S,X;A	V,(F)(X*1);T$-4,M;T$4,S;T$4,N;I	M,$3;AJ	am;A	G,O;A	M,G;A	S,J;A	N,H
A	l0+8(FP),N
an:K	G,G;U	aq;A	O,G;A	J,S;A	N,J;Q	al;ao:A	G,O;A	S,J;A	N,H;A	M,G
A	l0+8(FP),N
Q	aq;ap:AM	G;u	H;A	S,J;aq:A	H,S;R(F)(S*1),S;A	J,M;AB	R9B,(F)(M*1);K	S,S;Z	ar;D	1(J),S;I	G,$1;U	ap;A	N,J;A	O,G;Q	al;ar:A	G,M;A	J,S;A	N,J;A	O,G;Q	ai;as:B	M,E;B	N,J;B	Ty1(SB),H;P	Tsig(SB);at:P	Tbnd(SB);au:Q	au

TEXT ·Fn36817(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	J,G;R(F)(G*1),G;I	G,$142;U	a4;I	H,$4;AK	a0;A$-1,E;Q	a9;a0:D	1(J),H;R(F)(H*1),H;T$88,H;R	CL,H;I	H,$249;y	a1;A$-1,E;Q	a9;a1:D	2(J),H;R(H)(F*1),H;T$95,H;R	CL,H;I	H,$93;z	a2;A$-1,E;Q	a9;a2:D	3(J),H;R(H)(F*1),H;T$95,H;R	CL,H;I	H,$94;AI	a3;A$-1,E;Q	a9;a3:A$4,E;Q	a9;a4:I	G,$143;U	a5;A$-1,E;Q	a9;a5:w	SIB,G;K	G,G;Aa	a6;A$1,E;Q	a9;a6:I	H,$2;AK	a7;A$-1,E;Q	a9;a7:D	1(J),H;R(F)(H*1),H;T$95,H;R	CL,H;I	H,$93;z	a8;A$-1,E;Q	a9;a8:A$2,E;a9:
A E,r0+16(FP)
c

TEXT ·Fn36912(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),J;A	J,68a;D-208(J),G;A	G,60a;A	G,80(E);D-136(J),N;B$0,(F)(N*1);D-144(J),N;B$0,(F)(N*1);B	·_consts+2760(SB),N;B(N)(F*1),N;A	G,S;B	N,(F)(S*1);B	·_consts+2768(SB),N;B(N)(F*1),N;D-200(J),S;B	N,(F)(S*1);B	·_consts+2776(SB),N;B(N)(F*1),N;D-192(J),S;B	N,(F)(S*1);B	·_consts+2784(SB),N;B(N)(F*1),N;D-184(J),S;B	N,(F)(S*1);B	·_consts+2792(SB),N;B(N)(F*1),N;D-176(J),S;B	N,(F)(S*1);B	·_consts+2800(SB),N;B(N)(F*1),N;D-168(J),S;B	N,(F)(S*1);B	·_consts+2808(SB),N;B(N)(F*1),N;D-160(J),S;B	N,(F)(S*1);B	·_consts+2816(SB),N;B(N)(F*1),N;D-152(J),S;B	N,(F)(S*1);A	G,J;A$32,O;B E,(g);A J,8a;A H,12a;B O,16a;P ·gcasmFwdFn36909(SB)
B	m+0(FP),E
B	32(E),F;A	80(E),G;A	G,64a;D-704(G),N;A	N,56a;A	N,80(E);A	68a,S;D-136(S),M;A	M,M;B	M,72a;A(F)(M*1),O;AD$3,O;s$127,O;D-128(S),V;A	V,52a;D(O)(S*1),J;D-128(J),J;I	O,$112;AI	a0;T$-128,O;Ag	O;A$26718608,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,G;T$-64,G
B	m+0(FP),E
A	60a,J;A	52a,H;A	56a,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn36910(SB)
B	m+0(FP),E
B	32(E),F;B	F,80a;A	52a,J;W	H,H;A$112,O;B E,(g);A J,8a;A H,12a;A O,16a;P Hp75(SB);B	80a,E;Q	a1;a0:B	F,80a;T$-112,O;Ag	O;A$26718608,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	80a,E;a1:A	68a,F;D-144(F),N;A	N,N;B(E)(N*1),N;D-16(F),S;A	S,S;B	N,M;v$56,N;B	M,V;s$65280,M;v$40,M;As	M,N;B	V,M;s$16711680,V;v$24,V;A$4278190080,X;Az	M,X;v$8,X;As	V,X;As	N,X;B	M,N;Af$8,M;A$4278190080,V;Az	V,M;B	N,d;Af$24,N;s$16711680,N;As	N,M;B	d,N;Af$40,d;s$65280,d;Af$56,N;As	d,N;As	M,N;As	X,N;B	N,(E)(S*1);B	72a,N;B(E)(N*1),N;T$-8,F;A	F,F;B	N,S;v$56,N;B	S,M;s$65280,S;v$40,S;As	S,N;B	M,S;s$16711680,M;v$24,M;Az	S,V;v$8,V;As	M,V;As	N,V;B	S,N;Af$8,S;A$4278190080,M;Az	M,S;B	N,M;Af$24,N;s$16711680,N;As	N,S;B	M,N;Af$40,M;s$65280,M;Af$56,N;As	M,N;As	S,N;As	V,N;B	N,(E)(F*1);A	64a,G;T$-64,G
B	m+0(FP),E
A	60a,J;A	52a,H;A	56a,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn36910(SB)
B	m+0(FP),E
B	32(E),F;A	68a,N
A	l0+8(FP),S
W	H,H;Q	a3;a2:T$8,H;a3:D(H)(N*1),G;D-208(G),G;A	G,G;B(G)(F*1),G;D(H)(S*1),O;A	O,O;B	G,M;v$56,G;B	M,V;s$65280,M;v$40,M;As	M,G;B	V,M;s$16711680,V;v$24,V;A$4278190080,X;Az	M,X;v$8,X;As	V,X;As	G,X;B	M,G;Af$8,M;A$4278190080,V;Az	V,M;B	G,d;Af$24,G;s$16711680,G;As	G,M;B	d,G;Af$40,d;s$65280,d;Af$56,G;As	d,G;As	M,G;As	X,G;B	G,(F)(O*1);I	H,$56;U	a2;A	56a,J;A$704,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37037(SB)
B	m+0(FP),E
A	60a,J;A$208,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37037(SB);A	68a,F
B	m+0(FP),G
A	F,80(G)
c

TEXT ·Fn37011(SB),$440-52
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B l2+16(FP),O
C l3+24(FP),G
B l4+32(FP),N
C l5+40(FP),S
A	80(E),F;D-64(F),M;B	32(E),V;A	M,80(E);AZ	O,O;Z	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
B	O,l2+16(FP)
B	V,424a;A	F,48a;A	M,40a;D-56(F),X;B$7719281312240119090,d;B	d,(V)(X*1);A	M,X;B	X,416a;B$3684054920433006693,d;B	d,(V)(X*1);D-16(F),d;B	N,(V)(d*1);A	S,N;A(N)(V*1),N;D-48(F),d;A	N,(V)(d*1);A	G,G;B(G)(V*1),G;D-8(F),N;B	G,(V)(N*1);D	4(S),G;A	G,G;B(G)(V*1),G;D-44(F),N;B	G,(V)(N*1);D	12(S),G;A	G,G;B(G)(V*1),G;D-36(F),N;B	G,(V)(N*1);D	20(S),G;A	G,G;B(G)(V*1),G;D-28(F),N;B	G,(V)(N*1);D	28(S),G;A	G,G;A(G)(V*1),G;D-20(F),N;A	G,(V)(N*1);A	80(E),G;A	G,52a;D-4(F),N;A	N,N;D-8(F),S;A	S,S;D-12(F),d;A	d,d;B	d,408a;D-16(F),f;A	f,f;B	f,400a;D-20(F),M;A	M,M;D-24(F),E;A	E,E;D-28(F),H;A	H,H;D-32(F),J;A	J,J;D-36(F),O;A	O,O;D-40(F),X;A	X,X;B	X,392a;D-44(F),X;A	X,X;B	X,384a;D-48(F),X;A	X,X;B	X,376a;D-52(F),X;A	X,X;B	X,368a;D-56(F),X;A	X,X;T$-60,F;A	F,F;T$-64,G;A	G,36a;A(N)(V*1),N;A	N,168a;A(S)(V*1),S;A	S,164a;A(d)(V*1),d;A(f)(V*1),f;A(M)(V*1),M;A	M,160a;A(E)(V*1),E;A	E,156a;A(H)(V*1),H;A	H,152a;A(J)(V*1),J;A	J,148a;A(O)(V*1),O;A	O,144a;B	392a,N;A(N)(V*1),N;A	N,140a;B	384a,N;A(N)(V*1),N;A	N,136a;B	376a,N;A(N)(V*1),N;A	N,132a;B	368a,N;A(N)(V*1),N;A	N,128a;A(X)(V*1),X;A	X,112a;A(F)(V*1),F;A	F,108a;B	416a,F;A(V)(F*1),F;A	F,104a;A	E,212a
B	l2+16(FP),E
B	E,280a;A	H,208a
A	l0+8(FP),H
A	H,16a;A	F,204a
A	l1+12(FP),F
A	F,20a;A	J,200a;W	J,J;A	J,100a;A	212a,E;A	208a,H;A	204a,F;A	200a,J;Q	a2;a0:A	F,80(E);W	E,E
A E,r0+48(FP)
c
a1:A	44a,E;T$64,E;A	56a,O;T$64,O;n$-64,G;A	148a,J;A	128a,N;A	164a,S;A	160a,M;B	424a,V;A	112a,X;B	G,280a;A	F,f;A	H,d;A	O,16a;A	E,20a;A	156a,E;A	152a,H;A	104a,F;A	36a,G;A	144a,O;a2:B	280a,H;k	H,$63;z	a3;A	E,192a;A	16a,E;A	E,56a;B	H,296a;A	20a,H;A	H,44a;A	192a,E;B	296a,H;Q	a6;a3:A	52a,F;D-8(F),E;B$0,(V)(E*1);D-16(F),E;B$0,(V)(E*1);D-24(F),E;B$0,(V)(E*1);D-32(F),E;B$0,(V)(E*1);D-40(F),E;B$0,(V)(E*1);D-48(F),E;B$0,(V)(E*1);D-56(F),E;B$0,(V)(E*1);A	G,E;B$0,(V)(E*1);A	20a,E;A	E,196a;W	E,E;A	E,24a;A	196a,E;Q	a5;a4:A	144a,O;A	128a,N;A	J,24a;A	148a,J;a5:A	24a,J;D(J)(E*1),O;A	O,O;R(O)(V*1),O;D(J)(F*1),N;D-64(N),N;A	N,N;AB	DIB,(V)(N*1);u	J;A	J,O;k	H,O;AJ	a4;A	156a,E;A	104a,F;A	148a,J;A	144a,O;A	128a,N;A	G,56a;A	16a,E;A	E,100a;A	G,44a;A	156a,E;a6:A	f,28a;A	d,32a;A	E,188a;A$-20,E;A	E,68a;A	136a,E;A	E,12a;B	H,288a;A	140a,H;A	H,4a;A	F,184a;A	132a,F;A	F,8a;A	J,180a;A	152a,J;A	J,72a;A	G,176a;A	108a,G;A	G,96a;A	188a,E;A	E,172a;A	168a,E;A	E,80a;A	180a,J;A	184a,F;B	288a,H;A	176a,G;A	188a,E;Q	a8;a7:T$2,H;A	H,68a;A	N,12a;A	f,4a;A	G,8a;A	X,96a;A	V,X;A	276a,V;A	V,80a;A	76a,N;A	E,f;B	280a,H;A	36a,G;B	424a,V;A	J,E;A	88a,J;a8:A	8a,G;T	G,F;W	F,f;T	O,N;A	80a,H;W	N,H;A	4a,V;T	V,X;A	X,120a;W	X,S;A	96a,X;A	12a,V;T	V,X;W	X,d;AS$16,f;T	f,J;W	J,G;AS$12,G;T	G,F;A	F,64a;W	F,f;AS$8,f;T	f,J;A	J,60a;W	J,G;AS$7,G;AS$16,H;T	H,M;W	M,O;AS$12,O;T	O,N;D(N)(G*1),F;W	N,H;AS$16,S;D(E)(S*1),N;A	f,E;A	4a,f;W	N,f;AS$12,f;A	120a,J;T	f,J;A	J,116a;W	J,S;AS$8,S;A	S,276a;W	F,S;A	276a,J;T	N,J;A	J,124a;W	J,f;AS$16,S;AS$16,d;A	72a,N;T	d,N;W	N,V;AS$12,V;T	V,X;W	X,d;AS$8,d;T	d,N;D(N)(S*1),J;W	J,G;W	V,N;AS$12,G;T	G,F;A	F,76a;W	F,S;AS$8,S;T	S,J;A	J,72a;W	J,G;AS$7,G;AS$8,H;T	H,M;W	M,O;AS$7,O;A	116a,V;T	O,V;W	V,d;AS$16,d;A	60a,F;T	d,F;W	F,O;AS$12,O;T	O,V;W	V,d;AS$8,d;T	d,F;A	F,88a;W	F,O;AS$7,O;AS$7,f;T	f,X;W	X,E;AS$16,E;T	E,M;W	M,f;AS$12,f;T	f,X;W	X,E;AS$8,E;T	E,M;W	M,f;AS$7,f;AS$7,N;A	64a,F;T	N,F;W	F,H;AS$16,H;A	124a,J;T	H,J;W	J,N;AS$12,N;T	N,F;W	F,H;AS$8,H;A	H,276a;T	H,J;W	J,N;AS$7,N;A	68a,H;I	H,$-2;U	a7;A	G,272a;A	V,92a;A	O,268a;A	X,264a;A	f,260a;A	J,84a;A	N,256a;A	44a,H;D	4(H),X;A	X,X;B	X,416a;D	8(H),X;A	X,X;B	X,392a;D	12(H),X;A	X,X;B	X,384a;D	16(H),V;A	V,V;B	V,376a;D	20(H),X;A	X,X;B	X,368a;D	24(H),V;A	V,V;B	V,360a;D	28(H),G;A	G,G;B	G,352a;D	32(H),X;A	X,X;B	X,344a;D	36(H),N;A	N,N;B	N,336a;D	40(H),V;A	V,V;B	V,328a;D	44(H),f;A	f,f;D	48(H),G;A	G,G;D	52(H),O;A	O,O;D	56(H),X;A	X,X;D	60(H),N;A	N,N;A	H,H;A	56a,V;A	V,J;B	J,320a;A	104a,J;T	J,F;B	424a,J;W(J)(H*1),F;A	F,252a;D	60(V),H;A	H,H;B	H,312a;A	276a,H;A	168a,F;T	F,H;W(J)(N*1),H;D	56(V),N;A	N,N;A	164a,F;T	F,S;W(J)(X*1),S;D	52(V),X;A	X,X;A	32a,F;T	F,d;W(J)(O*1),d;D	48(V),O;A	O,O;A	28a,F;T	F,E;W(J)(G*1),E;D	44(V),G;A	G,G;A	160a,F;T	F,M;W(J)(f*1),M;D	40(V),f;A	f,f;B	f,304a;A	84a,F;A	156a,f;T	f,F;B	328a,f;W(J)(f*1),F;A	F,248a;D	36(V),f;A	f,f;B	f,328a;A	72a,f;A	152a,F;T	F,f;B	336a,F;W(J)(F*1),f;A	f,244a;D	32(V),F;A	F,F;B	F,336a;A	88a,F;A	148a,f;T	f,F;B	344a,f;W(J)(f*1),F;A	F,240a;D	28(V),f;A	f,f;B	f,344a;A	268a,f;A	144a,F;T	F,f;B	352a,F;W(J)(F*1),f;A	f,236a;D	24(V),F;A	F,F;B	F,352a;A	260a,F;A	140a,f;T	f,F;B	360a,f;W(J)(f*1),F;A	F,232a;D	20(V),f;A	f,f;B	f,360a;A	256a,f;A	136a,F;T	F,f;B	368a,F;W(J)(F*1),f;A	f,228a;D	16(V),F;A	F,F;B	F,368a;A	272a,F;A	132a,f;T	f,F;B	376a,f;W(J)(f*1),F;A	F,224a;D	12(V),f;A	f,f;B	f,376a;A	76a,f;A	128a,F;T	F,f;B	384a,F;W(J)(F*1),f;A	f,220a;D	8(V),F;A	F,F;B	F,384a;A	92a,F;A	112a,f;T	f,F;B	392a,f;W(J)(f*1),F;D	4(V),f;A	f,f;B	f,392a;A	264a,V;A	108a,f;T	f,V;B	416a,f;W(J)(f*1),V;A	V,216a;B	320a,f;A	252a,V;A	V,(J)(f*1);B	312a,V;A	H,(J)(V*1);A	S,(J)(N*1);A	d,(J)(X*1);A	E,(J)(O*1);A	M,(J)(G*1);B	304a,H;A	248a,G;A	G,(J)(H*1);B	328a,H;A	244a,G;A	G,(J)(H*1);B	336a,H;A	240a,G;A	G,(J)(H*1);B	344a,H;A	236a,G;A	G,(J)(H*1);B	352a,H;A	232a,G;A	G,(J)(H*1);B	360a,H;A	228a,G;A	G,(J)(H*1);B	368a,H;A	224a,G;A	G,(J)(H*1);B	376a,H;A	220a,G;A	G,(J)(H*1);B	384a,H;A	F,(J)(H*1);B	392a,H;A	216a,F;A	F,(J)(H*1);A	28a,H;D	1(H),F;I	H,$-1;AR	CL;R	CL,H;A	32a,G;T	G,H;B	280a,G;k	G,$64;AJ	a1;k	G,$63;AJ	a9;A	56a,O;A	100a,N;W	E,E;Q	ad;a9:B	408a,G;A	H,(J)(G*1);B	400a,H;A	F,(J)(H*1)
B	m+0(FP),H
A	80(H),F;T$-4,F;A	40a,G;A	G,(J)(F*1);W	E,E;Q	ab;aa:T$4,E;ab:A(F)(J*1),G;T	E,G;A	G,G;AB$0,(J)(G*1);A(F)(J*1),G;D(E)(G*1),G;D	1(G),G;A	G,G;AB$0,(J)(G*1);A(F)(J*1),G;D(E)(G*1),G;D	2(G),G;A	G,G;AB$0,(J)(G*1);A(F)(J*1),G;D(E)(G*1),G;D	3(G),G;A	G,G;AB$0,(J)(G*1);I	E,$60;U	aa;B	H,E;A	48a,F;Q	a0;ac:A	S,E;ad:D(O)(E*1),S;A	S,S;R(J)(S*1),S;D(E)(N*1),M;A	M,M;AB	R9B,(J)(M*1);D	1(E),S;I	G,S;AJ	ac;Q	a9

TEXT ·Fn37041(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
AH	AL,(E);K	O,O;Z	a1;B	32(E),E;I	O,$1;Z	a0;W	F,F;W	G,G;Q	a4;a0:W	F,F;W	G,G;Q	a2;a1:
c
a2:T	F,J;T	F,H;A	H,H;R(H)(E*1),H;A	J,F;R(F)(E*1),J;T	G,J;T	J,H;AB	CL,(E)(F*1);Q	a1;a3:A	N,O;a4:D(J)(F*1),N;A	N,N;R(N)(E*1),S;D(H)(F*1),M;A	M,M;R(M)(E*1),M;T	S,G;T	M,G;AB	SIB,(E)(N*1);D(F)(J*1),N;D	1(N),N;D(F)(H*1),S;D	1(S),S;A	S,S;R(S)(E*1),S;A	N,N;R(N)(E*1),M;AD$8,G;T	M,G;T	S,G;AB	SIB,(E)(N*1);AD$8,G;T$2,F;A	O,N;s$-2,O;I	O,F;U	a3;AE$0,N;y	a1;Q	a2

TEXT ·Fn3708(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,56a;D-16(O),G;A	G,80(E);D	28(J),N;A(N)(F*1),J;A	G,N;D-8(O),S;A	S,(F)(N*1);A$8805266,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a0;K	E,E;U	a3;B	32(F),H;A	56a,G;T$-8,G;A(G)(H*1),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn35913(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a0;A	E,60a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;A	E,68a;D	28(E),J;s$-8,J
B	m+0(FP),E
B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	a1;a0:
c
a1:B	32(H),F;D	16(E),G;A	68a,O;A	O,(F)(G*1);D	8(E),G;B$0,(F)(G*1);A	E,G;B$94489280513,N;B	N,(F)(G*1);K	O,O;Z	a2;A	E,64a;B	F,72a;D	20(E),J;B	H,E;A	60a,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	64a,E
B	m+0(FP),H
B	72a,F;A	68a,O;a2:
A	l1+12(FP),J
D	8(J),G;A$262,(F)(G*1);A	J,J;A	E,(F)(J*1);D(E)(O*1),E;D	20(E),E;A	E,E;AB$0,(F)(E*1);B	H,F;a3:A	56a,E;A	E,80(F)
c

TEXT ·Fn37228(SB),$80-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),F;A	96(E),G;A	F,N;t	G,F;I	F,$65536;AK	a0;P Hp4(SB);Q	ar;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	O,l2+16(FP)
D-32(N),F;A	F,80(E);B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn37137(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ab;A	E,68a;K	E,E;U	a1;B	32(F),S;W	H,H;Q	a3;a1:A	E,J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;K	E,E;AQ	a2;W	E,E;a2:
B	m+0(FP),F
B	32(F),S;A	E,H;A	68a,E;a3:K	H,H;AV	a7;D(H)(E*1),M;D-1(M),M;A	M,M;R(S)(M*1),S;I	S,$45;Z	a6;K	E,E;Z	ah;B	F,E;A$9510588,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;K	E,E;AV	a5
B	m+0(FP),F
B	32(F),S;A	68a,J;A	J,M;R(M)(S*1),M;K	M,M;Z	a4;B	·_consts+2824(SB),V;R(V)(S*1),X;A	J,H;Q	aj;a4:A	J,E;Q	ah;a5:A	68a,E;Q	af;a6:B	F,E
A	l0+8(FP),J
W	H,H
A	l2+16(FP),O
A$9726474,G;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn37099(SB)
B	m+0(FP),E
I	40(E),$0;U	ab;A	68a,E
B	m+0(FP),F
a7:A	E,J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn15387(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	ab;B	32(H),G;K	E,E;U	a8;A	68a,J;K	J,J;Q	aa;a8:
A	l0+8(FP),F
T$84,F;A(G)(F*1),J;K	J,J;U	a9;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn15359(SB)
B	m+0(FP),E
I	40(E),$0;U	ab;B	32(E),G;A	68a,J;K	J,J;B	E,H;Q	aa;a9:A	E,F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15399(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	ab;B	32(E),G;A	68a,J;K	J,J;B	E,H;aa:Z	ac;n	·_consts+1064(SB),G;C(G),G;B	64(H),O;k	O,G;z	ae;B	56(H),O;v$4,G;B(O)(G*1),E;B	8(O)(G*1),F;B	Ty7(SB),G;k	E,G;U	ad;B(F),G;B	H,E;r$-32;P	G;r$32
B	m+0(FP),H
I	40(H),$0;Z	ac;ab:
c
ac:T$32,80(H)
c
ad:B	G,J;B	Ty1(SB),H;P	Tsig(SB);ae:P	Tbnd(SB);af:K	E,E;U	ag;A	68a,E
B	m+0(FP),F
Q	a7;ag:
B	m+0(FP),F
Q	a6;ah:W	E,E;Q	af;ai:u	J;aj:R	R10B,M;I	X,M;U	am;I	J,$9510588;Z	an;W	G,G;Q	al;ak:u	G;al:D(G)(J*1),M;A	M,M;R(M)(S*1),M;D(V)(G*1),d;R(d)(S*1),d;I	d,M;U	am;D-1(E),d;I	G,d;Z	ap;K	M,M;U	ak;Q	ao;am:D	1(J),M;R(M)(S*1),M;K	M,M;U	ai;Q	aq;an:A	J,E;Q	af;ao:A	J,E;Q	af;ap:A	J,E;Q	af;aq:A	H,E;Q	ah;ar:Q	ar

TEXT ·Fn37408(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a0
B	E,m+0(FP)
B	32(E),H;W	F,F;A	J,G;Q	a2;a0:W	E,E
A E,r0+16(FP)
c
a1:A	J,F;A	N,J;a2:A	G,36a;A	F,32a;A	J,O;A(H)(O*1),N;A	N,40a;D	8(J),S;q(H)(S*1),S;I	S,$28788;AJ	a3;I	S,$1;Z	a4;I	S,$25461;U	a6;Q	a4;a3:I	S,$39169;Z	a4;I	S,$28789;U	a6;a4:A	J,44a;A$0,(H)(O*1);D	12(J),F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	44a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;A	36a,F;A	44a,G;I	F,G;A	40a,G;AW	G,F;A	32a,O;K	O,O;U	a5;A	G,N;A	F,G;W	J,J;Q	a6;a5:A	O,N;A	G,(H)(N*1);A	G,N;A	F,G;A	O,J;a6:K	N,N;U	a1;A	G,E
A E,r0+16(FP)
c

TEXT ·Fn37454(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a3;B	32(E),H;D	40(J),F;A(F)(H*1),G;K	G,G;U	a0;D	24(J),F;B(F)(H*1),F;B	F,G;Q	a2;a0:T$40,G;A$0,(H)(G*1);A(F)(H*1),F;T$32,F;B$0,(H)(F*1);D	24(J),F;B(F)(H*1),G;D	32(J),O;B(O)(H*1),O;k	O,G;AI	a1;B	O,G;a1:B	G,(H)(F*1);a2:
B	E,m+0(FP)
A	J,l0+8(FP)
D	8(J),F;B(F)(H*1),O;k	O,G;z	a4;A	F,36a;B	G,O;AC$4,O;Q	a6;a3:
c
a4:A	J,F;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
A	l0+8(FP),H
T$4,H
B	m+0(FP),E
n	32(E),H;A(H),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn38023(SB);Q	a3;a5:A	32a,O;T$16,O
A	l0+8(FP),J
B	F,G;a6:B	G,40a;A	O,32a;A	J,F;A(H)(F*1),F;T	O,F;A	F,F;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;B	40a,F;INCQ	F;A	36a,G;B(G)(H*1),O;k	O,F;AJ	a5
A	l0+8(FP),J
Q	a4

TEXT ·Fn37464(SB),$72-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	32(J),G;A	H,(F)(G*1);A	O,G;B	G,56a;B(F)(G*1),O;D	36(J),N;A	N,44a;D	4(J),S;D	20(J),M;A$4294967295,V;k	O,V;CMOVQCC	V,O;B	O,48a;A	O,(F)(N*1);R(S)(F*1),S;I	S,$1;U	a0;D	16(J),G;R(G)(F*1),H;AC$2,H;s$4,H;A	M,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14998(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),H;Q	a3;a0:A	M,J;A$2,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn15008(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:B	32(F),H;a3:A	44a,F;A(H)(F*1),F;B	48a,J;t	F,J;A	J,F;B	56a,J;B	F,(H)(J*1);I	E,$-5;U	a4
A	l0+8(FP),F
D	24(F),J;A(H)(J*1),J;K	J,J;U	a5;A$3,E
A E,r0+24(FP)
c
a4:I	E,$1;z	a7
A	l0+8(FP),F
a5:A	F,F;A(H)(F*1),F;K	F,F;Z	a6;D	4(F),J;A	E,(H)(J*1);A	F,F;A$13,(H)(F*1);a6:A$2,E;a7:
A E,r0+24(FP)
c

TEXT ·Fn37502(SB),$96-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),F;A	96(E),N;A	F,S;t	N,F;I	F,$65536;AK	a0;P Hp4(SB);Q	ad;a0:B	32(E),F;D-32(S),N;A	N,80(E);D	40(J),N;R(F)(N*1),N;K	N,N;Z	a1;A$-1,H;Q	ac;a1:K	H,H;U	a3;I	J,$-12;Z	a2;D	12(J),H;T$16,J;A$0,(F)(J*1);A	H,H;A$18,(F)(H*1);a2:A$-1,H;Q	ac;a3:D	36(J),N;A(F)(N*1),N;I	N,$3;U	a4;I	J,$-12;Z	a4;D	12(J),N;D	16(J),S;A$44,(F)(S*1);A	N,N;A$5,(F)(N*1);a4:
B	E,m+0(FP)
D	16(H),N;B$-1,(F)(N*1);D	8(H),N;A$0,(F)(N*1);A	H,N;B$0,(F)(N*1);D	48(H),N;B$0,(F)(N*1);D	40(H),N;B$-1,(F)(N*1);D	24(H),N;B$0,(F)(N*1);D	32(H),N;B$0,(F)(N*1);A	J,N;A(N)(F*1),F;K	F,F;Z	a5
A	J,l0+8(FP)
A	H,l1+12(FP)
B	N,80a;A	F,J;B E,(g);A J,8a;A H,12a;P ·Fn37502(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;Aa	a7;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
a5:A$64,O;A$3,G;B E,(g);A J,8a;A H,12a;B O,16a;A G,24a;P ·gcasmFwdFn37455(SB);B 32a,E
B	m+0(FP),F
I	40(F),$0;U	a6;Aw$63,E;B	E,H;B	F,E;Q	ac;a6:W	E,E
A E,r0+16(FP)
c
a7:B	32(F),H;B	80a,G;A(G)(H*1),J
A	l0+8(FP),G
D	12(G),O;K	J,J;U	a8;I	G,$-12;Z	ab;A	O,J;A$18,(H)(J*1);W	E,E;Q	aa;a8:A	O,76a;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn37471(SB);C 16a,E
A	l0+8(FP),H
I	H,$-12;U	a9
B	m+0(FP),F
Q	ab;a9:
B	m+0(FP),F
B	32(F),J;A	E,G;A(G)(J*1),G;A	76a,O;A	O,O;A	G,(J)(O*1);D	4(E),G;A(G)(J*1),G;A	G,E;A	H,G;B	J,H;aa:D	16(G),J;A	E,(H)(J*1);ab:B	F,E;A$-1,H;ac:T$32,80(E);A	H,E
A E,r0+16(FP)
c
ad:Q	ad

TEXT ·Fn37600(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;T$8,H;A(H)(F*1),H;K	H,H;U	a0;A$11,E;Q	a7;a0:A	J,G;A(G)(F*1),G;K	G,G;Z	a1;A$11,E;Q	a7;a1:D	12(H),G;A(G)(F*1),G;D	20(J),O;A(O)(F*1),N;I	N,G;U	a2;D	24(J),N;A(F)(N*1),N;D	16(H),S;A(F)(S*1),S;I	S,N;U	a2;D	28(J),N;A(F)(N*1),N;D	20(H),S;A(F)(S*1),S;I	S,N;U	a2;W	E,E;Q	a7;a2:I	G,$4;z	a3;A$8,E;Q	a7;a3:D	16(H),N;A(F)(N*1),N;I	N,$4;z	a4;A$8,E;Q	a7;a4:D(G)(N*1),S;I	S,$4;z	a5;A$8,E;Q	a7;a5:T$20,H;A(F)(H*1),H;I	H,$4;z	a6;A$8,E;Q	a7;a6:D	104(J),S;AG$257,(F)(S*1);D	28(J),S;A	H,(F)(S*1);D	24(J),H;A	N,(F)(H*1);A	G,(F)(O*1);W	E,E;a7:
A E,r0+16(FP)
c

TEXT ·Fn37604(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	J,J;Z	a6;B	32(E),F;A	J,J;A(F)(J*1),J;I	J,$4096;AJ	a0;A$4096,J;a0:AM	J;A	J,G;AD$2,J;AA	G,J;A	J,G;AD$3,J;AA	G,J;A	J,G;AD$4,J;AA	G,J;A	J,G;AD$8,J;AA	G,J;A	J,G;AD$16,J;AA	G,J;I	J,$-1;U	a1;A$40,J;Q	a5;a1:I	J,$8190;AJ	a2;B	·_consts+2832(SB),G;T	G,J;R(J)(F*1),J;Q	a4;a2:D	1(J),G;I	J,$33554430;AJ	a3;AD$12,G;B	·_consts+2840(SB),J;T	G,J;R(J)(F*1),J;T$24,J;Q	a4;a3:AD$24,G;B	·_consts+2840(SB),O;T	O,G;R(G)(F*1),J;T$48,J;a4:T$-24,J;a5:A	H,H;AB	BL,(F)(H*1);W	E,E
A E,r0+16(FP)
c
a6:A$11,E
A E,r0+16(FP)
c

TEXT ·Fn37801(SB),$8-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),F;D-16(F),G;B	32(E),O;A	G,80(E);A$-100,G;Q	a1;a0:T$2,G;a1:A	J,N;A(N)(O*1),S;I	S,H;U	a2;D-4(F),S;A$0,(O)(S*1);A(N)(O*1),M;I	M,H;U	a2;A$0,(O)(S*1);I	G,$-2;U	a0;A(N)(O*1),G;I	G,H;Z	a3;a2:A	F,80(E)
c
a3:A	80(E),G;D-16(G),S;A	S,80(E);K$3,J;U	a4;A(N)(O*1),S;I	S,H;Z	a5;a4:A	G,80(E);A(N)(O*1),G;I	G,H;Z	a3;Q	a2;a5:P Hp4(SB);a6:AN	E,E;Q	a6

TEXT ·Fn37810(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
A	80(E),F;A	F,64a;T$-32,F;A	F,68a;D	24(J),G;n	32(E),G;A	F,80(E);A(G),J;T$131072,J;A$26797160,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14218(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;A	E,60a;B	32(F),G
A	l0+8(FP),O
T$16,O;A(O)(G*1),J;T$131086,J;B	F,E;A$26797160,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn14218(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),N
A	l0+8(FP),S
D	8(S),M;B(M)(N*1),M;A	S,V;B(V)(N*1),V;T$20,S;A(S)(N*1),S;A	64a,X;D-8(X),d;A	d,d;T$1900,S;A	S,(N)(d*1);D-16(X),S;A	S,S;D-28(X),d;A	68a,G;A	G,f;T$-24,X;ROLQ$32,V;ROLQ$32,M;B	V,(N)(S*1);A	E,(N)(d*1);A	60a,S;A	S,(N)(f*1);B	M,(N)(X*1);B	F,E
A	l1+12(FP),J
A$26,H;A$9772524,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn37958(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;I	E,$26;Aa	a0;P Hp4(SB);Q	a2;a0:A	64a,H;A	H,80(F)
A	l1+12(FP),E
A E,r0+16(FP)
c
a1:W	E,E
A E,r0+16(FP)
c
a2:Q	a2

TEXT ·Fn37865(SB),$0-40
L
B m+0(FP),E
AF l0+8(FP),X0
AF l1+16(FP),X1
C l2+24(FP),J
Ar	X0,X2;Ad	X0,X2;Ar	X2,X3;Ad	X2,X2;Ad	X3,X2;AF	·gcf64_3de5d93a5acfd57c(SB),X4;Ad	X3,X4;AF	·gcf64_be5ae5e68a2b9ceb(SB),X5;Ah	X4,X5;Ad	X2,X5;AF	·gcf64_3ec71de357b1fe7d(SB),X2;Ad	X3,X2;AF	·gcf64_bf2a01a019c161d5(SB),X4;Ah	X2,X4;Ad	X3,X4;AF	·gcf64_3f8111111110f8a6(SB),X2;Ah	X4,X2;Ah	X5,X2;Ar	X0,X4;Ad	X3,X4;K	J,J;U	a0;Ad	X3,X2;AF	·gcf64_bfc5555555555549(SB),X1;Ah	X2,X1;Ad	X4,X1;Ah	X1,X0
AF X0,r0+32(FP)
c
a0:AF	·gcf64_3fe0000000000000(SB),X5;Ad	X1,X5;Ad	X4,X2;Av	X2,X5;Ad	X3,X5;Av	X1,X5;AF	·gcf64_3fc5555555555549(SB),X1;Ad	X4,X1;Ah	X1,X5;Av	X5,X0
AF X0,r0+32(FP)
c

TEXT ·Fn37928(SB),$40-20
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	a7;a0:B	32(E),G;D-32(S),N;A	N,80(E);D	64(J),N;A(N)(G*1),S;D-1(S),M;AA	S,M;A	M,(G)(N*1);D	20(J),N;A(N)(G*1),N;D	24(J),S;A(G)(S*1),M;I	M,N;Z	a2;D	32(J),N;n	N,G;C(G),G;B	64(E),N;k	N,G;z	a6;B	56(E),N;v$4,G;B(N)(G*1),M;B	8(N)(G*1),F;B	Ty5(SB),G;k	M,G;U	a5
B	E,m+0(FP)
A	J,l0+8(FP)
A	S,28a;B(F),G;W	H,H;A	H,O;P	G
B	m+0(FP),G
I	40(G),$0;U	a1;B	32(G),H;B	G,E
A	l0+8(FP),J
A	28a,S;B	H,G;Q	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:A$0,(G)(S*1);D	16(J),H;B$0,(G)(H*1);A	J,H;A(H)(G*1),F;AE$2,F;y	a3;AA$32,F;A	F,(G)(H*1);A$-1,F;Q	a4;a3:D	40(J),H;A(H)(G*1),H;D	44(J),O;T(G)(O*1),H;D	8(J),O;A	H,(G)(O*1);T$4,J;A	H,(G)(J*1);AC$27,F;AY$31,F;a4:T$32,80(E);A	F,E
A E,r0+16(FP)
c
a5:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:AN	E,E;Q	a7

TEXT ·Fn3868(SB),$56-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;D	16(J),S;D	20(J),M;A(M)(F*1),V;A(F)(S*1),S;D	52(V),X;I	S,X;AJ	a1
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
A	M,44a;B E,(g);A J,8a;P ·gcasmFwdFn3906(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a3;B	32(H),H
A	l0+8(FP),F
T$164,F;A	E,(H)(F*1);K	E,E;Z	a0;W	J,J;Q	a2;a0:A	44a,J;A(J)(H*1),V
A	l3+20(FP),G
A	l2+16(FP),O
A	l4+24(FP),N
A	J,M;B	H,F
A	l1+12(FP),H
a1:D	52(V),J;A	J,(F)(M*1);D	12(V),S;A	O,(F)(S*1);D	96(V),O;A	N,(F)(O*1);D	92(V),O;A$0,(F)(O*1);D	84(V),O;B$0,(F)(O*1);D	8(H),O;A(O)(F*1),O;D	72(V),N;B$0,(F)(N*1);D	100(V),N;A$0,(F)(N*1);D	80(V),N;A	H,(F)(N*1);D	68(V),H;A	G,(F)(H*1);D	64(V),H;A$0,(F)(H*1);D	60(V),H;A$2719,(F)(H*1);D	56(V),H;A	O,(F)(H*1);D	52(V),H;A$2720,(F)(H*1);a2:A	J,E
A E,r0+32(FP)
c
a3:W	E,E
A E,r0+32(FP)
c

TEXT ·Fn413(SB),$40-12
L
B m+0(FP),E
B	32(E),H;B	·_consts(SB),F;R(F)(H*1),F;K	F,F;U	a0;B	·_consts+8(SB),F;A$0,(H)(F*1);B	·_consts+16(SB),F;A$10313,(H)(F*1);B	·_consts+24(SB),F;A$0,(H)(F*1);B	·_consts+32(SB),F;A$0,(H)(F*1);a0:
B	E,m+0(FP)
B	·_consts+40(SB),F;A$0,(H)(F*1);B	·_consts+48(SB),F;A$0,(H)(F*1);B	·_consts+56(SB),F;A$0,(H)(F*1);B	·_consts+64(SB),F;A(H)(F*1),J;K	J,J;Z	a2;D	4(J),F;R(F)(H*1),F;AE$6,F;AI	a1;A	J,F;A(F)(H*1),G;D-1(G),O;A	O,(H)(F*1);I	G,$1;U	a1;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H;a1:B	·_consts+64(SB),F;A$0,(H)(F*1);a2:B	·_consts+72(SB),F;A$0,(H)(F*1);B	·_consts+80(SB),F;A(F)(H*1),J;K	J,J;Z	a3;B E,(g);A J,8a;P ·gcasmFwdFn13518(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H;n	·_consts+80(SB),H;A(H),J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H;n	·_consts+80(SB),H;A$0,(H);a3:B E,(g);P ·gcasmFwdFn15148(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:W	E,E
A E,r0+8(FP)
c
a5:W	E,E
A E,r0+8(FP)
c

TEXT ·Fn4244(SB),$80-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	H,G;R(F)(G*1),G;I	G,$45;Z	a4
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
D	72(J),G;A(G)(F*1),N;D	68(J),S;A(S)(F*1),M;D	1(M),V;I	N,V;y	a0
A	O,l2+16(FP)
A	G,68a;A	S,64a;A	M,52a;D	64(J),G;A	G,60a;A(G)(F*1),J;A	J,48a;t	J,N;A	N,56a;D	4097(N),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn4328(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),G;A	60a,N;A	E,(G)(N*1);K	E,E;Z	a3;A	56a,N;D(E)(N*1),N;D	4097(N),N;A	68a,S;A	N,(G)(S*1);A	52a,N;A	48a,S;t	S,N;D(N)(E*1),M;B	F,E
A	l1+12(FP),H
A	l0+8(FP),J
A	64a,S;B	G,F;a0:A	M,G;AB$45,(F)(G*1);D	1(M),G;A	G,(F)(S*1);D	44(J),G;A(G)(F*1),J;A$18,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn3912(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:B	32(F),H
A	l0+8(FP),F
A	F,F;A$3153,(H)(F*1)
A	l1+12(FP),E
A E,r0+24(FP)
c
a3:
A	l0+8(FP),H
T$124,H;A$2,(G)(H*1)
A	l2+16(FP),E
A E,r0+24(FP)
c
a4:A	J,J;A$3171,(F)(J*1);D	1(H),E
A E,r0+24(FP)
c

TEXT ·Fn4285(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	16(H),G;A(G)(F*1),G;T$96,G;D	4(H),N;A(N)(F*1),N;A(G)(F*1),J;I	N,$37;Z	a0;A	N,G;Q	a1;a0:A	N,G;W	N,N;a1:I	G,$36;AJ	a2;D(G)(G*4),N;AC$3,N;T$21376448,N;a2:
B	E,m+0(FP)
A$-696,G;Q	a4;a3:T$12,G;a4:D	20(N),S;A(S)(F*1),O;B	·_consts+272(SB),S;T	G,S;A(F)(S*1),S;I	S,O;U	aa;I	O,$17;AI	a5;A	N,S;A(S)(F*1),S;Q	a6;a5:A	N,S;a6:B	·_consts+280(SB),M;T	G,M;A(M)(F*1),M;A	S,V;R(V)(F*1),V;A	M,X;R(X)(F*1),X;I	X,V;AR	R13B;R	R13B,d;K	V,V;Z	a9;I	X,V;U	a9;u	M;u	S;Q	a8;a7:u	M;u	S;a8:A	S,V;R(V)(F*1),V;A	M,X;R(X)(F*1),X;I	X,V;AR	R13B;R	R13B,d;K	V,V;Z	a9;I	X,V;Z	a7;a9:K	d,d;U	ab;aa:I	G,$-12;U	a3;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn4271(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	ac
A E,r0+24(FP)
c
ab:
A	H,l1+12(FP)
B	·_consts+288(SB),N;T	N,G;A(G)(F*1),H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn3919(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	ac;K	E,E;Z	ae;B	32(F),H;D	28(E),G;A(G)(H*1),G
A	l1+12(FP),J
D	56(J),O;A	G,(H)(O*1);B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn4271(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;Z	ad;ac:W	E,E
A E,r0+24(FP)
c
ad:
A E,r0+24(FP)
c
ae:A$1,E
A E,r0+24(FP)
c

TEXT ·Fn4356(SB),$40-12
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;Z	a6
B	E,m+0(FP)
A	J,l0+8(FP)
B	32(E),F;A	J,G;A(G)(F*1),G;K	G,G;Z	a0;D	84(J),G;A(G)(F*1),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F
A	l0+8(FP),J
a0:D	12(J),G;A(G)(F*1),G;AM	G;I	G,$1;AJ	a1;D	84(J),G;A(F)(G*1),H;T$16,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F
A	l0+8(FP),J
a1:D	32(J),G;A(G)(F*1),G;K	G,G;Z	a2;D	84(J),G;A(F)(G*1),H;T$32,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F
A	l0+8(FP),J
a2:D	40(J),G;A(G)(F*1),G;K	G,G;Z	a3;D	84(J),G;A(F)(G*1),H;T$40,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F
A	l0+8(FP),J
a3:D	52(J),G;A(G)(F*1),G;K	G,G;Z	a4;D	84(J),G;A(F)(G*1),H;T$52,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F
A	l0+8(FP),J
a4:D	68(J),G;A(G)(F*1),G;K	G,G;Z	a5;D	84(J),G;A(F)(G*1),H;T$68,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),E
I	40(E),$0;U	a7;B	32(E),F
A	l0+8(FP),J
a5:D	76(J),G;A(G)(F*1),G;K	G,G;Z	a6;D	84(J),G;A(F)(G*1),H;T$76,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),F
I	40(F),$0;U	a7;a6:
c
a7:
c

TEXT ·Fn4646(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+296(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4648(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+304(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4650(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+312(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4652(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+320(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4654(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+328(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4656(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+336(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4658(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+344(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4660(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+352(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4662(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+360(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4664(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+368(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4666(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+376(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4668(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+384(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4670(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+392(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4686(SB),$0-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),F;A	J,J;A(J)(F*1),N;A	H,H;A(H)(F*1),S;D(N)(S*1),M;K	S,S;Z	a1;K	G,G;Z	a0;A	O,E;Q	a3;a0:A	O,E;Q	a2;a1:A	O,E;a2:A	N,(F)(J*1);t	N,M;A	M,(F)(H*1);t	E,O;AY$2,O;A	O,E
A E,r0+32(FP)
c
a3:A	N,S;R(F)(S*1),S;I	S,$160;AI	a4;B	·_consts+400(SB),V;D(V)(S*2),V;A	V,V;q(F)(V*1),V;K	V,V;A$-1,S;l	V,S;a4:A	O,V;A	S,(F)(V*1);u	N;T$4,O;I	N,M;y	a2;D(E)(G*4),S;I	S,O;AJ	a3;Q	a2

TEXT ·Fn4714(SB),$0-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	O,G;q(F)(G*1),O;A	J,N;s$64512,J;K	O,O;Z	a0;D	4(H),E;I	J,$56320;Z	a3;AG$0,(F)(G*1);A	H,H;A$-1,(F)(H*1);A	E,H;a0:I	J,$56320;Z	a2;I	J,$55296;Z	a1;A	H,J;A	N,(F)(J*1);D	4(H),E
A E,r0+24(FP)
c
a1:AG	N,(F)(G*1);A	H,E
A E,r0+24(FP)
c
a2:A	H,J;A$-1,(F)(J*1);D	4(H),E
A E,r0+24(FP)
c
a3:AG$0,(F)(G*1);A	H,H;s$1023,N;s$1023,O;AC$10,O;AA	O,N;D	65536(N),J;A	J,(F)(H*1)
A E,r0+24(FP)
c

TEXT ·Fn4715(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
D-65(J),F;R	DL,G;I	G,$26;AI	a9;D-97(J),F;R	DL,F;I	F,$25;z	ad;D-48(J),F;R	DL,F;I	F,$9;z	ac;I	J,$43;U	a0;A$62,F;Q	a9;a0:I	J,$45;Z	ab;I	J,$47;Z	aa;A	J,H;B$-8935049847187167744,F;Af	H,F;I	J,$64;SETCS	SIB;R	SIB,G;K	G,F;Z	a1;A$253,F;Q	a9;a1:D-33(J),H;I	H,$29;AQ	a2;I	H,$5;z	a4;I	J,$42;Z	a4;I	H,$26;AK	a4;Q	a5;a2:I	H,$58;AQ	a3;I	J,$64;Z	a4;I	J,$91;Z	a4;Q	a5;a3:D-93(J),H;I	H,$3;z	a4;D-123(J),H;I	H,$2;AJ	a5;a4:A$1,E;Q	a6;a5:W	E,E;a6:K	J,J;U	a7;A$253,F;Q	a9;a7:K	E,E;Z	a8;A$253,F;Q	a9;a8:w	BL,H;K	H,H;A$-1,F;A$-2,H;CMOVLGE	H,F;a9:R	DL,E
A E,r0+16(FP)
c
aa:A$63,E
A E,r0+16(FP)
c
ab:A$252,E
A E,r0+16(FP)
c
ac:D	4(J),H;R	CL,E
A E,r0+16(FP)
c
ad:D-71(J),H;R	CL,E
A E,r0+16(FP)
c

TEXT ·Fn4828(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(G)(F*1),G;K	G,G;U	a5;D	16(J),G;A(G)(F*1),G;T$-16,G;A	G,G;A(G)(F*1),G;K	G,G;Z	a4
A	H,l1+12(FP)
T$540,G;A(G)(F*1),G;K	G,G;Z	a1;D	28(G),O;A(O)(F*1),O;K	O,O;Z	a0;D	32(G),O;R(F)(O*1),O;K	O,O;Z	a0;D	32(G),F;Q	a2;a0:D	20(G),H;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn36554(SB);C 16a,E;A	E,F
B	m+0(FP),E
Q	a2;a1:W	J,J;B E,(g);A J,8a;P ·gcasmFwdFn36554(SB);C 16a,E;A	E,F
B	m+0(FP),E
a2:A	F,60a;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;A	E,56a;D	28(E),J;s$-8,J
B	m+0(FP),E
B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a6;B	32(H),F;D	16(E),G;A	56a,O;A	O,(F)(G*1);D	8(E),G;B$0,(F)(G*1);A	E,G;B$94489280513,N;B	N,(F)(G*1);K	O,O;Z	a3;A	E,52a;B	F,64a;D	20(E),J;B	H,E;A	60a,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	52a,E;B	64a,F;A	56a,O;a3:
A	l1+12(FP),H
D	8(H),J;A$262,(F)(J*1);A	H,H;A	E,(F)(H*1);D(E)(O*1),E;D	20(E),E;A	E,E;AB$0,(F)(E*1)
c
a4:W	J,J;A$9058008,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a6
c
a5:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a7;a6:
c
a7:
c

TEXT ·Fn4859(SB),$64-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
A	80(E),F;D-16(F),N;B	32(E),S;A	N,80(E);K	H,H;Z	a1;D	16(H),M;A(S)(M*1),M;K	M,M;Z	a1
B	E,m+0(FP)
A	F,52a;I	M,$252;y	a0;D	20(H),N;Q	a5;a0:A	N,F;A$250,(S)(F*1);W	J,J;A$2,H;A$9538333,O;A	N,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;U	a3;B	F,E;A	52a,F;A$-1,H;Q	a2;a1:D(G)(O*1),J;A	J,J;D	20(H),G;K	H,H;A$0,H;l	G,H;A	H,(S)(J*1);W	H,H;a2:A	F,80(E);A	H,E
A E,r0+32(FP)
c
a3:W	E,E
A E,r0+32(FP)
c
a4:AM	M;u	N;a5:A	N,V;n	S,V;w(V),V;T$-33,V;I	V,$94;y	a6;I	M,$1;U	a4;Q	a1;a6:W	J,J;A$2,H;A$8553363,O;A	J,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;U	a3;B	F,E;A	52a,F;A$-1,H;Q	a2

TEXT ·Fn4925(SB),$96-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;A	80(E),F;A	F,76a;D-48(F),G;A	G,80a;A	G,80(E);T$16,J;A(J)(H*1),J;T$-16,J;A	J,J;B(H)(J*1),J;T$-8,F;AZ	J,J;A$3,J;A$2,G;AW	G,J;A	J,(H)(F*1);B E,(g);P ·gcasmFwdFn11437(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a0;B	32(H),F;D	16(E),G;A$11,(F)(G*1);D	8(E),G;B$0,(F)(G*1);A	E,G;B$94489280513,O;B	O,(F)(G*1);D	31(E),G;AB$0,(F)(G*1);B	·_consts+408(SB),G;B(F)(G*1),G;D	20(E),O;B	G,(F)(O*1);B	·_consts+416(SB),G;A(G)(F*1),G;D	27(E),O;A	G,(F)(O*1);A	76a,G;D-24(G),O;A$262,(F)(O*1);T$-32,G;A	E,(F)(G*1);B	·_consts+424(SB),G;A(G)(F*1),F;B	H,E
A	l1+12(FP),J
A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11547(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a0;A	76a,H;D-32(H),F;A	F,84a;D-16(H),N
A	l1+12(FP),J
A	F,H;A	80a,O;A$1,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn12020(SB);C 32a,E
B	m+0(FP),E
I	40(E),$0;U	a0;A	84a,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
I	40(H),$0;Z	a1;a0:
c
a1:A	76a,E;A	E,80(H)
c

TEXT ·Fn5081(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
A	S,52a;B	32(E),G;D-16(S),N;A	N,80(E);A	J,M;A(M)(G*1),M;K	M,M;U	a2;K	O,O;Z	a1;A$-1,H;Q	a7;a1:D	24(J),F;A(F)(G*1),F;T$4,F;A(F)(G*1),F;A	N,S;A	F,(G)(S*1);W	J,J;A$9048228,H;A	N,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,S;A$-1,H;Q	a7;a2:D	8(M),N;A(G)(N*1),N;I	N,$1;AJ	a4;K	O,O;Z	a3;A$-1,H;Q	a7;a3:W	J,J;A$8505515,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,S;A$-1,H;Q	a7;a4:A	M,O;A(G)(O*1),O;A(O)(G*1),J;D	4(J),O;A(O)(G*1),O;T$96,O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a9;B	56(E),O;v$4,G;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty6(SB),G;k	N,G;U	a8
A	H,l1+12(FP)
B(F),H;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:B	32(H),F
A	l1+12(FP),J
D	8(J),G;A$4,(F)(G*1);A	J,J;A	E,G;B	G,(F)(J*1);B	H,E;A	52a,S;W	H,H;a7:A	S,80(E);A	H,E
A E,r0+24(FP)
c
a8:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn5082(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
A	S,52a;B	32(E),G;D-16(S),N;A	N,80(E);A	J,M;A(M)(G*1),M;K	M,M;U	a2;K	O,O;Z	a1;A$-1,H;Q	a7;a1:D	24(J),F;A(F)(G*1),F;T$4,F;A(F)(G*1),F;A	N,S;A	F,(G)(S*1);W	J,J;A$9048228,H;A	N,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,S;A$-1,H;Q	a7;a2:D	8(M),N;A(G)(N*1),N;I	N,$1;AJ	a4;K	O,O;Z	a3;A$-1,H;Q	a7;a3:W	J,J;A$8505515,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,S;A$-1,H;Q	a7;a4:A	M,O;A(G)(O*1),O;A(O)(G*1),J;D	4(J),O;A(O)(G*1),O;T$100,O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a9;B	56(E),O;v$4,G;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty6(SB),G;k	N,G;U	a8
A	H,l1+12(FP)
B(F),H;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:B	32(H),F
A	l1+12(FP),J
D	8(J),G;A$4,(F)(G*1);A	J,J;A	E,G;B	G,(F)(J*1);B	H,E;A	52a,S;W	H,H;a7:A	S,80(E);A	H,E
A E,r0+24(FP)
c
a8:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn5083(SB),$64-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
A	S,52a;B	32(E),G;D-16(S),N;A	N,80(E);A	J,M;A(M)(G*1),M;K	M,M;U	a2;K	O,O;Z	a1;A$-1,H;Q	a7;a1:D	24(J),F;A(F)(G*1),F;T$4,F;A(F)(G*1),F;A	N,S;A	F,(G)(S*1);W	J,J;A$9048228,H;A	N,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,S;A$-1,H;Q	a7;a2:D	8(M),N;A(G)(N*1),N;K	N,N;U	a4;K	O,O;Z	a3;A$-1,H;Q	a7;a3:W	J,J;A$8505515,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,S;A$-1,H;Q	a7;a4:A	M,O;A(G)(O*1),O;A(O)(G*1),J;D	4(J),O;A(O)(G*1),O;T$108,O;n	O,G;C(G),G;B	64(E),O;k	O,G;z	a9;B	56(E),O;v$4,G;B(O)(G*1),N;B	8(O)(G*1),F;B	Ty6(SB),G;k	N,G;U	a8
A	H,l1+12(FP)
B(F),H;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:W	E,E
A E,r0+24(FP)
c
a6:B	32(H),F
A	l1+12(FP),J
D	8(J),G;A$4,(F)(G*1);A	J,J;A	E,G;B	G,(F)(J*1);B	H,E;A	52a,S;W	H,H;a7:A	S,80(E);A	H,E
A E,r0+24(FP)
c
a8:B	N,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn5109(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
B	32(E),S;A	80(E),M;D-16(M),V;A	V,80(E);n	·_consts+432(SB),S;C(S),S;B	64(E),X;k	X,S;z	a8;B	56(E),X;v$4,S;B(X)(S*1),d;B	8(X)(S*1),F;B	Ty5(SB),S;k	d,S;U	a7
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,l3+20(FP)
A	N,l4+24(FP)
A	M,60a;A	V,76a;B(F),G;A	H,J;A	O,H;A$1,O;r$-32;P	G;r$32
B	m+0(FP),G
I	40(G),$0;U	a1;A	E,72a;B	32(G),F;A	60a,N;T$-8,N;A$13,(F)(N*1);A	76a,O;A	O,N;A$0,(F)(N*1)
A	l0+8(FP),J
A	E,H;B	G,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13284(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;B	32(F),H;K	E,E;Z	a4;A	E,68a
A	l0+8(FP),G
T$4,G;R(G)(H*1),H
A	l3+20(FP),G
K	G,G;A$3721,O;l	G,O;A	O,64a;AE$7,H;y	a0;B	F,E;A$8,J;B E,(g);A J,8a;P ·gcasmFwdFn11413(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a1;B	32(H),F;Q	a3;a0:B	F,E;B E,(g);P ·gcasmFwdFn11434(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;Z	a2;a1:
c
a2:B	32(H),F;a3:A	68a,G;A	G,G;A	E,(F)(G*1);D	4(E),G
A	l4+24(FP),O
A	O,(F)(G*1);A	E,G;A	64a,O;A	O,(F)(G*1);Q	a5;a4:B	H,F
B	m+0(FP),H
a5:A	72a,J;D	4(J),G;R(G)(F*1),G;AE$6,G;AI	a6;A	J,G;A(F)(G*1),O;D-1(O),N;A	N,(F)(G*1);I	O,$1;U	a6;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
a6:A	60a,E;A	E,80(H)
c
a7:B	d,E;B	S,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);AN	E,E

TEXT ·Fn5139(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	8(H),G;B(F)(G*1),O;AZ	O,O;U	a0
B	E,m+0(FP)
A	J,l0+8(FP)
A	G,44a;D	16(H),G;A(G)(F*1),F;D	20(H),J;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13773(SB);B 16a,E
B	m+0(FP),F
B	32(F),F;A	44a,G;B	E,(F)(G*1)
A	l1+12(FP),H
A	l0+8(FP),J
B	E,O;a0:A	J,G;B	·_consts+440(SB),N;T$12,J;A(F)(J*1),J;A(F)(G*1),G;XORQ(F)(N*1),O;AZ	J,J;U	a1;B	F,64a;A	G,40a;B	O,48a;B	J,56a;P ·gcasmH259(SB);B	56a,E;AZ	E,E
A	l1+12(FP),H
B	64a,F;B	E,J;A	40a,G;B	48a,O;a1:Z	ac;B	O,E;B	F,N;W	F,F;DIVQ	J;D(G)(F*4),F;A	F,F;A(N)(F*1),F;K	F,F;U	a3;a2:W	E,E
A E,r0+16(FP)
c
a3:A	F,J;B(N)(J*1),J;k	J,O;U	a9;D	8(F),J;A(J)(N*1),J;I	H,J;Z	aa;D	16(J),G;A(G)(N*1),G;D	16(H),S;A(N)(S*1),S;I	S,G;U	a9;K	G,G;U	a4;W	M,M;Q	a8;a4:T$20,J;D	20(H),S;Q	a6;a5:AM	G;u	J;u	S;a6:A	J,M;R(M)(N*1),M;A	S,V;R(V)(N*1),V;I	V,M;U	a7;I	G,$1;U	a5;W	M,M;Q	a8;a7:t	V,M;a8:K	M,M;Z	aa;a9:T$12,F;A(N)(F*1),F;K	F,F;U	a3;Q	a2;aa:D	20(F),H;R(H)(N*1),H;I	H,$1;Z	ab;A	F,E
A E,r0+16(FP)
c
ab:D	16(F),H;A(H)(N*1),E
A E,r0+16(FP)
c
ac:P	Tdiv(SB);AN	E,E

TEXT ·Fn5156(SB),$80-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
AH	AL,(E);I	S,$8;z	a0;A	H,J;Q	a1;a0:C	S,F;A	H,J;B	F,H;A$1,N;AC	H,N;K$262,N;U	ag;a1:B	32(E),F;D(G)(O*1),N;K	J,J;U	a2;W	G,G;Q	a9;a2:A	J,68a
A	S,l5+28(FP)
A	N,60a;D	16(J),M;A	M,64a;A(M)(F*1),F;I	F,$4;U	a3;T$20,J;A$4,H;A$8879606,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;Z	a8;A	64a,S;A(S)(N*1),N;B	F,E;A	68a,J
A	l5+28(FP),S
A	64a,M;A	N,F;A	60a,N;a3:I	F,$3;U	a4;T$20,J;A$3,H;A$8578816,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;Z	a7;A	64a,S;A(S)(N*1),N;B	F,E;A	68a,J
A	l5+28(FP),S
A	N,F;A	60a,N;a4:I	F,$2;U	a5;T$20,J;A$2,H;A$8746113,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E;K	E,E;Z	a6
B	m+0(FP),E
A	68a,J;a5:T$20,J;B E,(g);A J,8a;P ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;K	E,E;AP	SIB;R	SIB,G;B	H,E;A	60a,N
A	l5+28(FP),S
Q	a9;a6:
B	m+0(FP),E
B	32(E),F;A	60a,N
A	l5+28(FP),S
A$1,G;Q	a9;a7:B	F,E
A	l5+28(FP),S
A$1,G;B	N,F;A	60a,N;Q	a9;a8:B	F,E
A	l5+28(FP),S
A$1,G;B	N,F;A	60a,N;a9:K	G,G;Z	ae;A	N,G;R(F)(G*1),G;K	G,G;U	af;I	S,$4;U	ab;B	·_consts+456(SB),G;A(F)(G*1),J;A$8817738,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37990(SB);C 16a,E;K	E,E;U	aa
B	m+0(FP),E
A$2,J;A$9333522,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn5134(SB)
B	m+0(FP),F
I	40(F),$0;U	ac;A$-1,E
A E,r0+32(FP)
c
aa:
B	m+0(FP),E
A$2,J;A$9515049,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn5134(SB)
B	m+0(FP),F
I	40(F),$0;U	ac;A$-1,E
A E,r0+32(FP)
c
ab:A$2,J;A$9515049,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Z	ad;ac:W	E,E
A E,r0+32(FP)
c
ad:A$-1,E
A E,r0+32(FP)
c
ae:A	N,H;AB$0,(F)(H*1);B	·_consts+448(SB),H;AB$0,(F)(H*1);af:W	E,E
A E,r0+32(FP)
c
ag:
A	O,l2+16(FP)
A	G,l3+20(FP)
B E,(g);A J,8a;P ·gcasmFwdFn13417(SB);C 16a,E
A	l2+16(FP),H
A	l3+20(FP),F
T	F,H;A	H,H
B	m+0(FP),F
n	32(F),H;AB	AL,(H);W	E,E
A E,r0+32(FP)
c

TEXT ·Fn5296(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,68a;D-16(G),N;A	N,80(E);D	28(J),N;A(F)(N*1),N;I	N,$1;U	a3;D	56(J),N;R(F)(N*1),N;T$48,J;I	N,$4;Z	a0
A	H,l1+12(FP)
A	J,76a;D-8(G),H;A	H,72a;A$1,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11526(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;Z	a2;B	32(F),E
A	l1+12(FP),H
A	68a,G;A	72a,J;B	E,O;B	F,E;B	O,F;a0:A	J,J;q(F)(J*1),J;Am$16777472,J,J;I	J,$2130771968;Aa	a1;T$8,H;A$3,(F)(H*1);Q	a5;a1:T$8,H;A$2,(F)(H*1);Q	a5;a2:B	F,E;A$9,H;A$1,F;A	76a,J;Q	a4;a3:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A$1,H;W	F,F;W	J,J;a4:W	O,O;A	O,G;A	J,N;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;U	a6;B	F,E;A	68a,G;a5:A	G,80(E)
c
a6:
c

TEXT ·Fn5297(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,68a;D-16(G),N;A	N,80(E);D	28(J),N;A(F)(N*1),N;I	N,$1;U	a3;D	56(J),N;R(F)(N*1),N;T$48,J;I	N,$4;Z	a0
A	H,l1+12(FP)
A	J,76a;D-8(G),H;A	H,72a;A$1,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11526(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;Z	a2;B	32(F),E
A	l1+12(FP),H
A	68a,G;A	72a,J;B	E,O;B	F,E;B	O,F;a0:A	J,J;q(F)(J*1),J;AM	J;I	J,$254;AJ	a1;T$8,H;A$3,(F)(H*1);Q	a5;a1:T$8,H;A$2,(F)(H*1);Q	a5;a2:B	F,E;A$9,H;A$1,F;A	76a,J;Q	a4;a3:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A$1,H;W	F,F;W	J,J;a4:W	O,O;A	O,G;A	J,N;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;U	a6;B	F,E;A	68a,G;a5:A	G,80(E)
c
a6:
c

TEXT ·Fn5319(SB),$192-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);B E,(g);P ·gcasmFwdFn37763(SB)
B	m+0(FP),E
A$9317794,J;A$61,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;I	E,$9317794;Z	a3;B	·_consts+464(SB),G;D(G)(E*1),G;D-9317794(G),G;A	G,G;R(G)(F*1),G;K	G,G;U	a2;B	·_consts+472(SB),G;A(G)(F*1),G;K	G,G;Z	a1;A	G,N;A(N)(F*1),N;K	N,N;Z	a0;A	E,148a;D-9317794(E),O;A	O,76a;D	4(G),F;Q	bg;a0:W	E,E;Q	a4;a1:W	E,E;Q	a4;a2:W	E,E;Q	a4;a3:W	E,E;a4:K	E,E;Z	a9;A	E,120a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;I	E,$1;Z	a8;I	E,$2;U	a6;A	120a,G;A	G,O;R(F)(O*1),O;K	O,O;Z	a5;u	G;A$8746113,E;A$1,J;Q	ba;a5:A$8746113,E;Q	b6;a6:I	E,$3;U	ak;A	120a,G;A	G,O;B	O,176a;R(F)(O*1),N;K	N,N;Z	a7;D	1(G),S;A$8866974,E;A$2,J;Q	b1;a7:A$8866974,E;Q	an;a8:A	120a,G;A	G,G;R(F)(G*1),G;I	G,$49;Z	am;I	G,$121;Z	am;Q	ak;a9:n	·_consts+480(SB),F;A(F),J;B	H,E;A$9066081,H;A$12,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13251(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	aa;W	N,N;Q	ab;aa:A	E,N;A(N)(G*1),N;T$20,N;A	N,N;A(N)(G*1),N;B	·_consts+488(SB),S;A(S)(G*1),S;K	N,N;U	ab;A	S,N;ab:K	N,N;U	ac;B	F,H;W	F,F;Q	aj;ac:A	N,116a;D	16(N),S;A	S,172a;A(S)(G*1),M;I	M,$4;U	ad;D	20(N),J;B	F,E;A$4,H;A$8879606,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;Z	ai;A	172a,S;A(S)(N*1),M;A	116a,N;ad:I	M,$3;U	ae;D	20(N),J;B	F,E;A$3,H;A$8578816,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;Z	ah;A	172a,S;A(S)(N*1),M;A	116a,N;ae:I	M,$2;U	af;D	20(N),J;B	F,E;A$2,H;A$8746113,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E;K	E,E;Z	ag
B	m+0(FP),F
A	116a,N;af:D	20(N),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;K	E,E;AP	DL;R	DL,F;Q	aj;ag:
B	m+0(FP),E
B	32(E),G;B	E,H;A$1,F;Q	aj;ah:B	F,H;A$1,F;B	N,G;Q	aj;ai:B	F,H;A$1,F;B	N,G;aj:K	F,F;Z	ak;B	G,F;Q	am;ak:B	H,E
A	l1+12(FP),J
A	l0+8(FP),H
B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13408(SB)
B	m+0(FP),F
I	40(F),$0;Z	al;W	E,E
A E,r0+16(FP)
c
al:W	E,E
A E,r0+16(FP)
c
am:B	·_consts+496(SB),G;A(G)(F*1),G;B	·_consts+504(SB),O;A	G,(F)(O*1);Q	ak;an:W	F,F;ao:A	E,88a;B	H,E;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,128a;A	88a,H;A	H,H
B	m+0(FP),E
n	32(E),H;R(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	128a,H;I	E,H;Z	aq
B	m+0(FP),E
B	32(E),H;B	176a,F;R(F)(H*1),F;K	F,F;Z	ap;A	120a,G;u	G;A$8578816,J;A$2,O;Q	av;ap:A$8578816,H;Q	ar;aq:
B	m+0(FP),H
Q	ak;ar:W	F,F;as:A	H,84a;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,144a;A	84a,H;A	H,H
B	m+0(FP),E
n	32(E),H;R(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	144a,H;I	E,H;U	at
B	m+0(FP),H
B	32(H),F;Q	am;at:
B	m+0(FP),H
Q	ak;au:u	G;AM	O;A	N,J;av:A	J,N;R(H)(N*1),N;K	N,N;Z	az;K	O,O;Z	ay;I	F,N;Z	aw;A	J,104a;A	N,168a;A	G,164a;A	F,100a;A	O,160a;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,124a
B	m+0(FP),E
A	168a,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	124a,H;I	E,H;U	ax
B	m+0(FP),E
B	32(E),H;A	104a,J;A	164a,G;A	160a,O;aw:A	G,F;R(H)(F*1),F;D	1(J),N;K	F,F;U	au;A	N,H;Q	ar;ax:
B	m+0(FP),E
A	100a,F;A	104a,H;Q	as;ay:A	J,H;Q	as;az:A	J,H;Q	as;b0:u	S;AM	J;A	M,E;b1:A	E,M;R(F)(M*1),M;K	M,M;Z	b5;K	J,J;Z	b4;I	N,M;Z	b2;A	E,112a;A	M,168a;A	S,64a;A	N,108a;A	J,60a;B	H,E;A	N,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,132a
B	m+0(FP),E
A	168a,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	132a,H;I	E,H;U	b3
B	m+0(FP),E
B	32(E),F;A	112a,E
B	m+0(FP),H
A	60a,J;A	120a,G;B	176a,O;A	64a,S;b2:A	S,N;R(F)(N*1),N;D	1(E),M;K	N,N;U	b0;A	M,E;Q	an;b3:
B	m+0(FP),H
A	108a,F;A	112a,E;Q	ao;b4:A	N,F;Q	ao;b5:A	N,F;Q	ao;b6:W	F,F;b7:A	E,80a;B	H,E;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,136a;A	80a,H;A	H,H
B	m+0(FP),E
n	32(E),H;R(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	136a,H;I	E,H;Z	b8
B	m+0(FP),H
Q	ak;b8:
B	m+0(FP),H
B	32(H),F;Q	am;b9:u	G;AM	J;A	N,E;ba:A	E,N;R(F)(N*1),N;K	N,N;Z	be;K	J,J;Z	bd;I	O,N;Z	bb;A	N,168a;A	E,96a;A	G,156a;A	O,92a;A	J,152a;B	H,E;A	O,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,140a
B	m+0(FP),E
A	168a,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	140a,H;I	E,H;U	bc
B	m+0(FP),E
B	32(E),F;A	96a,E
B	m+0(FP),H
A	152a,J;A	156a,G;bb:A	G,O;R(F)(O*1),O;D	1(E),N;K	O,O;U	b9;A	N,E;Q	b6;bc:
B	m+0(FP),H
A	92a,F;A	96a,E;Q	b7;bd:A	O,F;Q	b7;be:A	O,F;Q	b7;bf:D	4(S),G;B	F,H;A	76a,O;A	M,N;A	G,F;bg:A	N,72a;A	F,68a;B	H,E;A$9317794,J;A	N,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn38000(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	bh;A	148a,N;A	72a,S;D(S)(N*1),M;D-9317794(M),M;A	M,M;R(M)(G*1),M;I	M,$61;U	bi;Q	bj;bh:A	148a,N;bi:A	68a,S;A	S,M;A(M)(G*1),M;K	M,M;U	bf;Q	bk;bj:D(S)(N*1),E;D-9317793(E),E;B	F,H;B	G,F;Q	a4;bk:B	F,H;B	G,F;W	E,E;Q	a4

TEXT ·Fn5326(SB),$192-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
D	28(J),H;n	32(E),H;I(H),$0;Z	a1;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a0
c
a0:
c
a1:B E,(g);P ·gcasmFwdFn37763(SB)
B	m+0(FP),E
A$9317794,J;A$61,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;I	E,$9317794;Z	a5;B	·_consts+464(SB),G;D(G)(E*1),G;D-9317794(G),G;A	G,G;R(G)(F*1),G;K	G,G;U	a4;B	·_consts+472(SB),G;A(G)(F*1),G;K	G,G;Z	a3;A	G,N;A(N)(F*1),N;K	N,N;Z	a2;A	E,148a;D-9317794(E),O;A	O,76a;D	4(G),F;Q	be;a2:W	E,E;Q	a6;a3:W	E,E;Q	a6;a4:W	E,E;Q	a6;a5:W	E,E;a6:K	E,E;Z	ab;A	E,120a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;I	E,$1;Z	aa;I	E,$2;U	a8;A	120a,G;A	G,O;R(F)(O*1),O;K	O,O;Z	a7;u	G;A$8746113,E;A$1,J;Q	b8;a7:A$8746113,E;Q	b5;a8:I	E,$3;U	am;A	120a,G;A	G,O;B	O,176a;R(F)(O*1),N;K	N,N;Z	a9;D	1(G),S;A$8866974,E;A$2,J;Q	b0;a9:A$8866974,E;Q	ao;aa:A	120a,E;A	E,E;R(F)(E*1),E;I	E,$49;Z	an;I	E,$121;Z	an;Q	am;ab:n	·_consts+480(SB),F;A(F),J;B	H,E;A$9066081,H;A$12,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13251(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	ac;W	N,N;Q	ad;ac:A	E,N;A(N)(G*1),N;T$20,N;A	N,N;A(N)(G*1),N;B	·_consts+488(SB),S;A(S)(G*1),S;K	N,N;U	ad;A	S,N;ad:K	N,N;U	ae;W	H,H;Q	al;ae:A	N,116a;D	16(N),S;A	S,172a;A(S)(G*1),M;I	M,$4;U	af;D	20(N),J;B	F,E;A$4,H;A$8879606,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;Z	ak;A	172a,S;A(S)(N*1),M;A	116a,N;af:I	M,$3;U	ag;D	20(N),J;B	F,E;A$3,H;A$8578816,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;Z	aj;A	172a,S;A(S)(N*1),M;A	116a,N;ag:I	M,$2;U	ah;D	20(N),J;B	F,E;A$2,H;A$8746113,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E;K	E,E;Z	ai
B	m+0(FP),F
A	116a,N;ah:D	20(N),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;K	E,E;AP	CL;R	CL,H;Q	al;ai:
B	m+0(FP),E
B	32(E),G;A$1,H;Q	al;aj:A$1,H;B	N,G;Q	al;ak:A$1,H;B	N,G;al:K	H,H;Z	am;B	G,F;Q	an;am:
c
an:n	·_consts+512(SB),F;AB$1,(F);Q	am;ao:W	F,F;ap:A	E,88a;B	H,E;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,124a;A	88a,H;A	H,H
B	m+0(FP),E
n	32(E),H;R(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	124a,H;I	E,H;Z	am
B	m+0(FP),E
B	32(E),H;B	176a,F;R(F)(H*1),F;K	F,F;Z	aq;A	120a,G;u	G;A$8578816,J;A$2,O;Q	au;aq:A$8578816,H;ar:W	F,F;as:A	H,84a;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,140a;A	84a,H;A	H,H
B	m+0(FP),E
n	32(E),H;R(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	140a,H;I	E,H;U	am
B	m+0(FP),E
B	32(E),F;Q	an;at:u	G;AM	O;A	N,J;au:A	J,N;R(H)(N*1),N;K	N,N;Z	ay;K	O,O;Z	ax;I	F,N;Z	av;A	J,104a;A	N,168a;A	G,164a;A	F,100a;A	O,160a;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,144a
B	m+0(FP),E
A	168a,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	144a,H;I	E,H;U	aw
B	m+0(FP),E
B	32(E),H;A	104a,J;A	164a,G;A	160a,O;av:A	G,F;R(H)(F*1),F;D	1(J),N;K	F,F;U	at;A	N,H;Q	ar;aw:
B	m+0(FP),E
A	100a,F;A	104a,H;Q	as;ax:A	J,H;Q	as;ay:A	J,H;Q	as;az:u	S;AM	J;A	M,E;b0:A	E,M;R(F)(M*1),M;K	M,M;Z	b4;K	J,J;Z	b3;I	N,M;Z	b1;A	E,112a;A	M,168a;A	S,64a;A	N,108a;A	J,60a;B	H,E;A	N,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,128a
B	m+0(FP),E
A	168a,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	128a,H;I	E,H;U	b2
B	m+0(FP),E
B	32(E),F;A	112a,E
B	m+0(FP),H
A	60a,J;A	120a,G;B	176a,O;A	64a,S;b1:A	S,N;R(F)(N*1),N;D	1(E),M;K	N,N;U	az;A	M,E;Q	ao;b2:
B	m+0(FP),H
A	108a,F;A	112a,E;Q	ap;b3:A	N,F;Q	ap;b4:A	N,F;Q	ap;b5:W	F,F;b6:A	E,80a;B	H,E;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,132a;A	80a,H;A	H,H
B	m+0(FP),E
n	32(E),H;R(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	132a,H;I	E,H;U	am
B	m+0(FP),E
B	32(E),F;Q	an;b7:u	G;AM	J;A	N,E;b8:A	E,N;R(F)(N*1),N;K	N,N;Z	bc;K	J,J;Z	bb;I	O,N;Z	b9;A	N,168a;A	E,96a;A	G,156a;A	O,92a;A	J,152a;B	H,E;A	O,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,136a
B	m+0(FP),E
A	168a,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	136a,H;I	E,H;U	ba
B	m+0(FP),E
B	32(E),F;A	96a,E
B	m+0(FP),H
A	152a,J;A	156a,G;b9:A	G,O;R(F)(O*1),O;D	1(E),N;K	O,O;U	b7;A	N,E;Q	b5;ba:
B	m+0(FP),H
A	92a,F;A	96a,E;Q	b6;bb:A	O,F;Q	b6;bc:A	O,F;Q	b6;bd:D	4(S),G;B	F,H;A	76a,O;A	M,N;A	G,F;be:A	N,72a;A	F,68a;B	H,E;A$9317794,J;A	N,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn38000(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	bf;A	148a,N;A	72a,S;D(S)(N*1),M;D-9317794(M),M;A	M,M;R(M)(G*1),M;I	M,$61;U	bg;Q	bh;bf:A	148a,N;bg:A	68a,S;A	S,M;A(M)(G*1),M;K	M,M;U	bd;Q	bi;bh:D(S)(N*1),E;D-9317793(E),E;B	F,H;B	G,F;Q	a6;bi:B	F,H;B	G,F;W	E,E;Q	a6

TEXT ·Fn5327(SB),$192-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
D	28(J),H;n	32(E),H;I(H),$0;Z	a1;B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a0
c
a0:
c
a1:B E,(g);P ·gcasmFwdFn37763(SB)
B	m+0(FP),E
A$9317794,J;A$61,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn37989(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;I	E,$9317794;Z	a5;B	·_consts+464(SB),G;D(G)(E*1),G;D-9317794(G),G;A	G,G;R(G)(F*1),G;K	G,G;U	a4;B	·_consts+472(SB),G;A(G)(F*1),G;K	G,G;Z	a3;A	G,N;A(N)(F*1),N;K	N,N;Z	a2;A	E,148a;D-9317794(E),O;A	O,76a;D	4(G),F;Q	be;a2:W	E,E;Q	a6;a3:W	E,E;Q	a6;a4:W	E,E;Q	a6;a5:W	E,E;a6:K	E,E;Z	ab;A	E,120a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E
B	m+0(FP),H
B	32(H),F;I	E,$1;Z	aa;I	E,$2;U	a8;A	120a,G;A	G,O;R(F)(O*1),O;K	O,O;Z	a7;u	G;A$8746113,E;A$1,J;Q	b8;a7:A$8746113,E;Q	b5;a8:I	E,$3;U	am;A	120a,G;A	G,O;B	O,176a;R(F)(O*1),N;K	N,N;Z	a9;D	1(G),S;A$8866974,E;A$2,J;Q	b0;a9:A$8866974,E;Q	ao;aa:A	120a,E;A	E,E;R(F)(E*1),E;I	E,$49;Z	an;I	E,$121;Z	an;Q	am;ab:n	·_consts+480(SB),F;A(F),J;B	H,E;A$9066081,H;A$12,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13251(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	ac;W	N,N;Q	ad;ac:A	E,N;A(N)(G*1),N;T$20,N;A	N,N;A(N)(G*1),N;B	·_consts+488(SB),S;A(S)(G*1),S;K	N,N;U	ad;A	S,N;ad:K	N,N;U	ae;W	H,H;Q	al;ae:A	N,116a;D	16(N),S;A	S,172a;A(S)(G*1),M;I	M,$4;U	af;D	20(N),J;B	F,E;A$4,H;A$8879606,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;Z	ak;A	172a,S;A(S)(N*1),M;A	116a,N;af:I	M,$3;U	ag;D	20(N),J;B	F,E;A$3,H;A$8578816,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E
B	m+0(FP),F
B	32(F),N;K	E,E;Z	aj;A	172a,S;A(S)(N*1),M;A	116a,N;ag:I	M,$2;U	ah;D	20(N),J;B	F,E;A$2,H;A$8746113,O;A	H,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn13678(SB);C 24a,E;K	E,E;Z	ai
B	m+0(FP),F
A	116a,N;ah:D	20(N),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn37968(SB);C 16a,E
B	m+0(FP),H
B	32(H),G;K	E,E;AP	CL;R	CL,H;Q	al;ai:
B	m+0(FP),E
B	32(E),G;A$1,H;Q	al;aj:A$1,H;B	N,G;Q	al;ak:A$1,H;B	N,G;al:K	H,H;Z	am;B	G,F;Q	an;am:
c
an:n	·_consts+512(SB),F;AB$0,(F);Q	am;ao:W	F,F;ap:A	E,88a;B	H,E;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,124a;A	88a,H;A	H,H
B	m+0(FP),E
n	32(E),H;R(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	124a,H;I	E,H;Z	am
B	m+0(FP),E
B	32(E),H;B	176a,F;R(F)(H*1),F;K	F,F;Z	aq;A	120a,G;u	G;A$8578816,J;A$2,O;Q	au;aq:A$8578816,H;ar:W	F,F;as:A	H,84a;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,140a;A	84a,H;A	H,H
B	m+0(FP),E
n	32(E),H;R(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	140a,H;I	E,H;U	am
B	m+0(FP),E
B	32(E),F;Q	an;at:u	G;AM	O;A	N,J;au:A	J,N;R(H)(N*1),N;K	N,N;Z	ay;K	O,O;Z	ax;I	F,N;Z	av;A	J,104a;A	N,168a;A	G,164a;A	F,100a;A	O,160a;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,144a
B	m+0(FP),E
A	168a,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	144a,H;I	E,H;U	aw
B	m+0(FP),E
B	32(E),H;A	104a,J;A	164a,G;A	160a,O;av:A	G,F;R(H)(F*1),F;D	1(J),N;K	F,F;U	at;A	N,H;Q	ar;aw:
B	m+0(FP),E
A	100a,F;A	104a,H;Q	as;ax:A	J,H;Q	as;ay:A	J,H;Q	as;az:u	S;AM	J;A	M,E;b0:A	E,M;R(F)(M*1),M;K	M,M;Z	b4;K	J,J;Z	b3;I	N,M;Z	b1;A	E,112a;A	M,168a;A	S,64a;A	N,108a;A	J,60a;B	H,E;A	N,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,128a
B	m+0(FP),E
A	168a,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	128a,H;I	E,H;U	b2
B	m+0(FP),E
B	32(E),F;A	112a,E
B	m+0(FP),H
A	60a,J;A	120a,G;B	176a,O;A	64a,S;b1:A	S,N;R(F)(N*1),N;D	1(E),M;K	N,N;U	az;A	M,E;Q	ao;b2:
B	m+0(FP),H
A	108a,F;A	112a,E;Q	ap;b3:A	N,F;Q	ap;b4:A	N,F;Q	ap;b5:W	F,F;b6:A	E,80a;B	H,E;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,132a;A	80a,H;A	H,H
B	m+0(FP),E
n	32(E),H;R(H),J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	132a,H;I	E,H;U	am
B	m+0(FP),E
B	32(E),F;Q	an;b7:u	G;AM	J;A	N,E;b8:A	E,N;R(F)(N*1),N;K	N,N;Z	bc;K	J,J;Z	bb;I	O,N;Z	b9;A	N,168a;A	E,96a;A	G,156a;A	O,92a;A	J,152a;B	H,E;A	O,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	E,136a
B	m+0(FP),E
A	168a,J;B E,(g);A J,8a;P ·gcasmFwdFn37838(SB);C 16a,E;A	136a,H;I	E,H;U	ba
B	m+0(FP),E
B	32(E),F;A	96a,E
B	m+0(FP),H
A	152a,J;A	156a,G;b9:A	G,O;R(F)(O*1),O;D	1(E),N;K	O,O;U	b7;A	N,E;Q	b5;ba:
B	m+0(FP),H
A	92a,F;A	96a,E;Q	b6;bb:A	O,F;Q	b6;bc:A	O,F;Q	b6;bd:D	4(S),G;B	F,H;A	76a,O;A	M,N;A	G,F;be:A	N,72a;A	F,68a;B	H,E;A$9317794,J;A	N,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn38000(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;U	bf;A	148a,N;A	72a,S;D(S)(N*1),M;D-9317794(M),M;A	M,M;R(M)(G*1),M;I	M,$61;U	bg;Q	bh;bf:A	148a,N;bg:A	68a,S;A	S,M;A(M)(G*1),M;K	M,M;U	bd;Q	bi;bh:D(S)(N*1),E;D-9317793(E),E;B	F,H;B	G,F;Q	a6;bi:B	F,H;B	G,F;W	E,E;Q	a6

TEXT ·Fn5365(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;A	J,G;A(G)(F*1),J;A	J,36a;D	8(J),G;A(G)(F*1),G;K	G,G;Z	a0;D	4(G),O;R(O)(F*1),O;AE$6,O;AI	a0;A	G,O;A(O)(F*1),N;D-1(N),S;A	S,(F)(O*1);I	N,$1;U	a0;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,J;a0:D	36(J),G;A(G)(F*1),G;K	G,G;Z	a1;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),F;A	36a,J;a1:D	32(J),G;A(G)(F*1),G;K	G,G;Z	a3;D	4(G),O;R(F)(O*1),N;AE$6,N;AI	a3;A	G,N;A(F)(N*1),S;D-1(S),M;A	M,(F)(N*1);I	S,$1;U	a3;A	G,40a;A	O,44a;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H;A	44a,F;R(F)(H*1),H;AE$7,H;y	a2;A	40a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,J;Q	a3;a2:A	40a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A	36a,J;a3:A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13620(SB)
B	m+0(FP),E
I	40(E),$0;Z	a5;a4:
c
a5:A	36a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
c

TEXT ·Fn5366(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;A	J,G;A(G)(F*1),J;A	J,36a;D	8(J),G;A(G)(F*1),G;K	G,G;Z	a0;D	4(G),O;R(O)(F*1),O;AE$6,O;AI	a0;A	G,O;A(O)(F*1),N;D-1(N),S;A	S,(F)(O*1);I	N,$1;U	a0;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),F;A	36a,J;a0:D	36(J),G;A(G)(F*1),G;K	G,G;Z	a1;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),F;A	36a,J;a1:D	32(J),G;A(G)(F*1),G;K	G,G;Z	a3;D	4(G),O;R(F)(O*1),N;AE$6,N;AI	a3;A	G,N;A(F)(N*1),S;D-1(S),M;A	M,(F)(N*1);I	S,$1;U	a3;A	G,40a;A	O,44a;A	G,J;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),H;A	44a,F;R(F)(H*1),H;AE$7,H;y	a2;A	40a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
A	36a,J;Q	a3;a2:A	40a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A	36a,J;a3:W	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13620(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A	36a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:
c
a5:
c

TEXT ·Fn5378(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),N;A	G,S;t	N,G;I	G,$65536;AK	a0;P Hp4(SB);Q	a9;a0:
B	E,m+0(FP)
B	32(E),G;D-32(S),N;A	N,80(E);A	J,N;A(N)(G*1),J;A	J,40a;D	60(J),N;A(N)(G*1),N;A	N,S;A(S)(G*1),S;T$20,S;A(S)(G*1),S;K	S,S;Z	a1;B	64(E),G;C	S,S;k	G,S;z	a8;B	56(E),G;v$4,S;B(G)(S*1),M;B	8(G)(S*1),F;B	Ty5(SB),G;k	M,G;U	a7;B(F),G;A	J,H;A$1,O;A	N,J;r$-16;P	G;r$16
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;A	40a,J;a1:D	40(J),H;A(H)(G*1),H;K	H,H;Z	a2;D	4(H),F;R(F)(G*1),F;AE$6,F;AI	a2;A	H,F;A(G)(F*1),O;D-1(O),N;A	N,(G)(F*1);I	O,$1;U	a2;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;A	40a,J;a2:D	8(J),H;R(H)(G*1),F;K	F,F;Z	a3;A	H,44a;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),G;A	44a,H;A$0,(G)(H*1);A	40a,J;a3:D	24(J),H;R(H)(G*1),H;K	H,H;Z	a4;T$16,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A	40a,J;a4:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:
c
a6:T$32,80(H)
c
a7:B	M,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a8:P	Tbnd(SB);a9:Q	a9

TEXT ·Fn5442(SB),$72-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	ad;a0:B	32(E),G;D-32(N),O;A	O,80(E);D	4(J),O;A(O)(G*1),N;K	N,N;Z	a9
B	E,m+0(FP)
A	J,l0+8(FP)
A	O,52a;A	N,44a;A	N,S;A(S)(G*1),M;K	M,M;Z	a1;D	8(M),V;A(V)(G*1),V;T$12,V;n	V,G;C(G),G;B	64(E),V;k	V,G;z	ac;B	56(E),V;v$4,G;B(V)(G*1),X;B	8(V)(G*1),F;B	Ty10(SB),G;k	X,G;U	ab;B	S,56a;B(F),G;A	M,J;W	H,H;r$-16;P	G;r$16
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),G;B	56a,H;A$0,(G)(H*1)
A	l0+8(FP),J
A	52a,O;A	44a,N;a1:D	20(N),H;A(H)(G*1),F;K	F,F;Z	a4;A	H,48a;D	16(J),S;R(G)(S*1),G;AE$0,G;y	a2;A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),H;Q	a3;a2:A	F,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),H;a3:A	48a,F;A$0,(H)(F*1)
A	l0+8(FP),J
A	52a,O;A	44a,N;B	H,G;a4:D	16(J),H;R(G)(H*1),H;AE$0,H;y	a5;A	N,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
B	32(H),F;Q	a8;a5:A	N,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a7;a6:
c
a7:B	32(H),F;a8:A	52a,E;A$0,(F)(E*1);Q	aa;a9:B	E,H;aa:T$32,80(H)
c
ab:B	X,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);ac:P	Tbnd(SB);ad:Q	ad

TEXT ·Fn557(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,60a;D-16(O),G;A	G,80(E);D	28(J),N;A(N)(F*1),J;A	G,N;D-4(O),S;A	S,(F)(N*1);A$9223099,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;I	E,$-1;Z	a6;B	32(F),H;A	60a,G;D-4(G),O;A(O)(H*1),J;D	16(J),O;A(H)(O*1),H;K	H,H;U	a0;B	F,E;A$1,J;B E,(g);A J,8a;P ·gcasmFwdFn11516(SB)
B	m+0(FP),H
I	40(H),$0;U	a2;B	H,F;Q	a6;a0:T$20,J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn593(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;K	E,E;U	a1;B	H,E;W	J,J;A$2,H;A$8776033,O;A	J,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),E;B$-1,H;Q	a4;a1:B	32(H),F;D	8(E),G;n	G,F;C(F),F;B	F,64a;A	E,J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn595(SB)
B	m+0(FP),H
I	40(H),$0;Z	a3;a2:
c
a3:B	32(H),E;B	H,F;B	64a,H;a4:k	H,$-1;U	a5
A	l1+12(FP),H
T$8,H;A$2,(E)(H*1);Q	a6;a5:
A	l1+12(FP),J
D	8(J),G;A$4,(E)(G*1);A	J,J;B	H,(E)(J*1);a6:A	60a,E;A	E,80(F)
c

TEXT ·Fn5739(SB),$128-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;A	F,104a;D-16(F),N;B	32(E),S;A	N,80(E);K	J,J;Z	a0;K	O,O;Z	a0;D	16(O),M;A(M)(S*1),V;K	V,V;Z	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
A	N,112a;A	M,116a;D	20(O),H;A	H,108a;A	V,O;A$1,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn5898(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),X;K	E,E;U	a1;B	F,E;A	104a,F;A	112a,N;B	X,S;a0:D-12(F),G;A$22,(S)(G*1);T$-8,F;B$404,(S)(F*1);A	N,F;A$9005746,(S)(F*1);W	J,J;A	N,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11073(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a2;B E,(g);P ·gcasmFwdFn11074(SB);C 8a,E
B	m+0(FP),E
I	40(E),$0;U	a2;A$9606521,J;A$81,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),E
I	40(E),$0;U	a2;A$9338806,J;A$31,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn10962(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;Z	a3;Q	a2;a1:A	116a,d;A(d)(X*1),S;A$0,56a
A	l0+8(FP),J
A	E,H;A$8792238,O;W	G,G;A	108a,N
A	l1+12(FP),M
A	G,V;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;A 56a,X;A X,40a;P ·gcasmFwdFn5740(SB);C 48a,E
B	m+0(FP),F
I	40(F),$0;Z	a3;a2:
c
a3:A	104a,E;A	E,80(F)
c

TEXT ·Fn5769(SB),$104-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),N;A(F)(N*1),N;K	N,N;U	a2;D	16(J),N;A(N)(F*1),N;D	20(N),S;A(F)(S*1),S;A(S)(F*1),S;t	S,N;A	N,N;A(N)(F*1),J;K	J,J;U	a0;B	·_consts+520(SB),N;A(N)(F*1),J;W	H,H;A$8520894,O;W	G,G;B E,(g);A J,8a;B H,16a;A O,24a;A G,28a;P ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a3
c
a0:
A	H,l1+12(FP)
T$20,J;A	J,76a;B E,(g);A J,8a;P ·gcasmFwdFn37997(SB);C 16a,E;A	E,84a;D	28(E),J;s$-8,J
B	m+0(FP),E
B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a3;B	32(H),F;D	16(E),G;A	84a,O;A	O,(F)(G*1);D	8(E),G;B$0,(F)(G*1);A	E,G;B$94489280513,N;B	N,(F)(G*1);K	O,O;Z	a1;A	E,80a;B	F,88a;D	20(E),J;B	H,E;A	76a,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	80a,E;B	88a,F;A	84a,O;a1:
A	l1+12(FP),H
D	8(H),J;A$262,(F)(J*1);A	H,H;A	E,(F)(H*1);D(E)(O*1),E;D	20(E),E;A	E,E;AB$0,(F)(E*1)
c
a2:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a4;a3:
c
a4:
c

TEXT ·Fn5804(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),H;D	28(J),F;A(H)(F*1),F;K	F,F;U	a4;D	16(J),F;A(F)(H*1),F;D	20(F),G;A(H)(G*1),G;A(G)(H*1),G;t	G,F;A	F,F;A(F)(H*1),J;K	J,J;Z	a3;D	122(J),G;q(H)(G*1),G;AE$5,G;y	a2;B	F,40a;D	48(J),G;A(G)(H*1),O;K	O,O;Z	a1;D	4(O),N;R(H)(N*1),N;AE$6,N;AI	a0;A	O,N;A(N)(H*1),S;D-1(S),M;A	M,(H)(N*1);I	S,$1;U	a0;A	J,32a;A	G,36a;A	O,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;B	32(E),H;B	40a,F;A	32a,J;A	36a,G;a0:A$0,(H)(G*1);a1:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;U	a5;B	32(H),E;B	40a,H;A$0,(E)(H*1)
c
a2:AE$8,G;AI	a3;D	96(J),G;AM(H)(G*1);A$0,(H)(F*1);D	104(J),F;A(F)(H*1),J;B E,(g);A J,8a;P ·gcasmFwdFn5828(SB)
B	m+0(FP),H
I	40(H),$0;U	a5;a3:
c
a4:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:
c
a6:
c

TEXT ·Fn5967(SB),$16-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;D-16(G),O;A	O,80(E);D	24(H),N;A(F)(N*1),N;I	N,$2;U	a2;D	8(H),N;R(N)(F*1),S;AE$2,S;y	a1;D	20(H),S;A(F)(S*1),S;AZ	S,S;z	a0;D	16(H),S;A(F)(S*1),S;D	8(S),M;R(M)(F*1),M;K	M,M;U	a6;a0:W	X,X;Q	a7;a1:D	16(H),S;A(F)(S*1),S;D	12(H),M;A(F)(M*1),M;D(S)(M*4),M;A	M,M;A(M)(F*1),M;I	M,$-1;U	a4;W	S,S;Q	a6;a2:W	H,H;a3:A	G,80(E);A	H,E
A E,r0+16(FP)
c
a4:D(M)(S*1),V;D	16(V),V;A	V,V;B(F)(V*1),V;D(M)(S*1),X;AZ	V,V;U	a5;D(M)(S*1),V;D	24(V),V;A	V,V;A(F)(V*1),V;K	V,V;Z	a7;a5:D(M)(S*1),M;D	12(M),M;A	M,M;A(M)(F*1),M;I	M,$-1;U	a4;W	S,S;a6:A	S,X;a7:K	X,X;Z	aa;D	8(X),S;R(S)(F*1),S;I	S,$6;U	a9;A	X,S;A(S)(F*1),S;D	16(S),M;A(F)(M*1),M;I	M,$16;U	a8
B	E,m+0(FP)
A	J,l0+8(FP)
T$21,S;A	O,M;A$8,V;Q	ac;a8:W	H,H;Q	a3;a9:W	H,H;Q	a3;aa:W	H,H;Q	a3;ab:AM	V;T$2,S;u	O
B	m+0(FP),E
A	l0+8(FP),J
ac:D-1(S),X;A	X,X;R(X)(F*1),X;A	X,4a;A	X,d;s$223,X;D-65(X),f;T$-71,X;W	f,X;A	X,f;AD$31,X;W$48,d;T$-10,d;AY$31,d;AA	X,d;K	d,d;Z	ae;A	S,X;R(X)(F*1),X;A	X,d;s$223,X;D-65(X),J;D-71(X),E;W	J,E;A	E,J;AD$31,E;W$48,d;T$-10,d;AY$31,d;AA	E,d;K	d,d;Z	ad;AY$31,J;s$217,J;D(J)(X*1),J;D-16(J),J;AY$31,f;s$9,f;A	4a,X;T	f,X;AC$4,X;AA	J,X;A	O,J;AB	R12B,(F)(J*1);I	V,$1;U	ab
B	m+0(FP),E
A	l0+8(FP),J
A$1,O;Q	af;ad:
B	m+0(FP),E
A	l0+8(FP),J
W	O,O;Q	af;ae:W	O,O;af:K	O,O;Z	ai;R(N)(F*1),O;AE$2,O;y	ah;D	20(H),O;A(F)(O*1),O;k	O,$1;z	ag;T$16,H;A(F)(H*1),H;D	24(H),O;R(F)(O*1),O;K	O,O;Z	ag;T$16,H;Q	al;ag:W	S,S;Q	am;ah:D	16(H),O;A(F)(O*1),O;T$12,H;A(F)(H*1),H;AA$1,H;D(O)(H*4),H;A	H,H;A(H)(F*1),H;I	H,$-1;U	aj;W	H,H;Q	al;ai:W	H,H;Q	a3;aj:D(H)(O*1),N;D	16(N),N;A	N,N;B(F)(N*1),N;D(H)(O*1),S;k	N,$1;U	ak;D(H)(O*1),N;D	24(N),N;A	N,N;A(F)(N*1),N;K	N,N;Z	am;ak:D(H)(O*1),H;D	12(H),H;A	H,H;A(H)(F*1),H;I	H,$-1;U	aj;W	H,H;al:A	H,S;am:K	S,S;Z	ap;D	8(S),H;R(H)(F*1),H;I	H,$6;U	ao;A	S,H;A(H)(F*1),H;D	16(H),O;A(F)(O*1),O;I	O,$16;U	an;T$21,H;A	M,O;AA$8,M;A$8,N;Q	ar;an:W	H,H;Q	a3;ao:W	H,H;Q	a3;ap:W	H,H;Q	a3;aq:AM	N;T$2,H;u	M
B	m+0(FP),E
ar:D-1(H),S;A	S,S;R(S)(F*1),S;A	S,V;s$223,S;D-65(S),X;T$-71,S;W	X,S;A	S,X;AD$31,S;A	V,d;W$48,V;T$-10,V;AY$31,V;AA	S,V;K	V,V;Z	at;A	H,S;R(S)(F*1),S;A	S,V;s$223,S;D-65(S),f;D-71(S),E;W	f,E;A	E,f;AD$31,E;W$48,V;T$-10,V;AY$31,V;AA	E,V;K	V,V;Z	as;AY$31,f;s$217,f;D(f)(S*1),S;D-16(S),S;AY$31,X;s$9,X;D(X)(d*1),V;AC$4,V;AA	S,V;A	M,S;AB	R11B,(F)(S*1);I	N,$1;U	aq
B	m+0(FP),E
A$1,H;Q	au;as:
B	m+0(FP),E
W	H,H;Q	au;at:W	H,H;au:K	H,H;U	av;W	H,H;Q	a3;av:A	O,O;B(F)(O*1),O;D	8(J),N;B	O,(F)(N*1);D-8(G),O;B(O)(F*1),O;A	J,J;B	O,(F)(J*1);A$1,H;Q	a3

TEXT ·Fn6015(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),S;A	S,68a;D-16(S),M;A	M,80(E);D	28(J),M;A(F)(M*1),M;I	M,$1;U	a1;D	56(J),M;R(F)(M*1),M;D	48(J),V;I	M,$7;Z	a0;A$9,H;A$1,F;A$6,J;Q	a2;a0:
A	H,l1+12(FP)
D	16(J),H;A	V,G;A(G)(F*1),J;A(H)(F*1),H;A	H,64a;B E,(g);A J,8a;P ·gcasmFwdFn13279(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;B	32(H),F
A	l1+12(FP),G
D	8(G),O;A$775,(F)(O*1);A	G,O;A	E,(F)(O*1);A	64a,O;T$-16,O;A	O,O;B(F)(O*1),O;A	68a,J;D-8(J),N;B	O,(F)(N*1);T$-8,J;B	H,E;A	G,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn8595(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;Q	a3;a1:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;A$1,H;W	F,F;W	J,J;W	V,V;a2:W	O,O;A	J,G;A	V,N;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;a3:A	68a,E;A	E,80(F)
c
a4:
c

TEXT ·Fn6035(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,60a;D-80(O),G;A	G,80(E);D	28(J),N;A(N)(F*1),J;D-76(O),N;D-68(O),S;A	S,(F)(N*1);A	G,N;D-48(O),S;A	S,(F)(N*1);A$8869253,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;I	E,$-1;U	a0;B	F,H;A	60a,F;Q	a4;a0:B	F,E;A$27996056,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
I	40(H),$0;Z	a2;a1:
c
a2:B	32(H),E;A	60a,F;D-32(F),J;A(J)(E*1),J;B	·_consts+528(SB),G;A	J,(E)(G*1);D-36(F),G;A(G)(E*1),G;B	·_consts+536(SB),O;A	G,(E)(O*1);D-40(F),G;A(G)(E*1),G;B	·_consts+544(SB),O;A	G,(E)(O*1);K$65280,J;Z	a3;A	G,J;u(E)(J*1);a3:
A	l1+12(FP),J
T$8,J;A$3,(E)(J*1);B	·_consts+552(SB),J;A$4547,(E)(J*1);a4:A	F,80(H)
c

TEXT ·Fn6355(SB),$88-36
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
C l4+24(FP),N
C l5+28(FP),S
B	32(E),F;A	80(E),O;A	O,72a;D-48(O),G;A	G,76a;A	G,80(E);D	28(J),G;A(G)(F*1),J;D-20(O),G;D-16(O),N;A	N,(F)(G*1);D-24(O),G;D-8(O),N;A	N,(F)(G*1);D-28(O),G;D-12(O),N;A	N,(F)(G*1);D-32(O),G;D-4(O),N;A	N,(F)(G*1);T$-32,O;A$8549570,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;I	E,$-1;U	a0;A$-1,E;Q	a3;a0:B	32(F),M;A	72a,V;D-4(V),X;A(X)(M*1),X;A	76a,S;A	S,d;A	X,(M)(d*1);D-12(V),X;A(X)(M*1),X;D-44(V),d;A	X,(M)(d*1);D-8(V),X;A(X)(M*1),X;D-40(V),d;A	X,(M)(d*1);D-16(V),X;A(X)(M*1),X;T$-36,V;A	X,(M)(V*1);B	F,E
A	l1+12(FP),J
A	l5+28(FP),H
A	l3+20(FP),O
A	l2+16(FP),G
A$8573340,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn6514(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+32(FP)
c
a2:B	32(F),H
A	l4+24(FP),J
A	J,J;A	E,(H)(J*1);W	E,E;a3:A	72a,H;A	H,80(F)
A E,r0+32(FP)
c

TEXT ·Fn6523(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),G;A	G,60a;D-16(G),F;B	32(E),N;A	F,80(E);K	O,O;U	a3;D	8(H),F;R(F)(N*1),F;I	F,$6;U	a0;A	H,F;A(F)(N*1),H;D	16(H),F;A(F)(N*1),O;T$20,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn6484(SB)
B	m+0(FP),F
I	40(F),$0;U	a6;Q	a5;a0:A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn13655(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a6;A	E,68a;B	32(H),F;D	16(E),G;A(G)(F*1),O;D	20(E),F;B	H,E
A	l0+8(FP),J
A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn6484(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),H;A	68a,J;D	4(J),F;R(F)(H*1),F;AE$6,F;y	a1;B	E,F;Q	a5;a1:A	J,F;A(F)(H*1),G;D-1(G),O;A	O,(H)(F*1);I	G,$1;Z	a2;B	E,F;Q	a5;a2:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;U	a6;B	H,F;Q	a5;a3:D-8(G),F;T$-4,G;A	O,J;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn6515(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	E,56a;B	32(F),G;A	60a,N;D-8(N),S;A(S)(G*1),H;A	H,64a;T$-4,N;A(N)(G*1),O;B	F,E
A	l0+8(FP),J
B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn6484(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A	56a,H;K	H,H;U	a4;B	E,F;Q	a5;a4:A	64a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;U	a6;B	H,F;a5:A	60a,E;A	E,80(F)
c
a6:
c

TEXT ·Fn6609(SB),$64-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
AH	AL,(E);B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13251(SB);C 24a,E;K	E,E;Z	a1
B	m+0(FP),H
B	32(H),H;D	8(E),F;R(H)(F*1),J;I	J,$10;Z	a0;A	E,J;A(H)(J*1),J;T$4,E;A(E)(H*1),E;A(F)(H*1),F
A	l3+20(FP),G
D	8(G),O;A	F,(H)(O*1);D	4(G),O;A	E,(H)(O*1);A	G,E;A	J,(H)(E*1);K$65280,F;Z	a1;A	J,E;u(H)(E*1)
c
a0:A	E,E;A(H)(E*1),E;D	8(E),F;A(F)(H*1),F;D	12(E),J;A(J)(H*1),J;T$16,E;A(E)(H*1),E
A	l3+20(FP),G
D	8(G),O;A	E,(H)(O*1);D	4(G),O;A	J,(H)(O*1);A	G,J;A	F,(H)(J*1);K$65280,E;Z	a1;A	F,E;u(H)(E*1);a1:
c

TEXT ·Fn7142(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,52a;D-16(G),N;A	N,80(E);D	28(J),N;A(F)(N*1),N;K	N,N;U	a3;D	16(J),N;A(N)(F*1),N;T$-16,N;A	N,N;A(F)(N*1),N;K	N,N;U	a1;B	·_consts+192(SB),N;A(N)(F*1),N;K	N,N;Z	a0;T$16,N;A(N)(F*1),N;B	·_consts+560(SB),S;A(S)(F*1),F;I	F,N;Z	a4;a0:W	J,J;A$8521472,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,G;Q	a4;a1:D	5(N),S;R(S)(F*1),S;AE$5,S;y	a2;T$28,N;A(F)(N*1),N;D-9(N),S;A	S,S;R(F)(S*1),S;AE$5,S;AI	a2;T$-16,N;A	N,N;B(F)(N*1),N;D-8(G),S;B	N,(F)(S*1);D-8(G),J;A$1,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn7101(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,G;Q	a4;a2:T$8,H;A$1,(F)(H*1);Q	a4;a3:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a5;B	H,E;A	52a,G;a4:A	G,80(E)
c
a5:
c

TEXT ·Fn7144(SB),$64-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,52a;D-16(G),N;A	N,80(E);D	28(J),N;A(F)(N*1),N;K	N,N;U	a3;D	16(J),N;A(N)(F*1),N;T$-16,N;A	N,N;A(F)(N*1),N;K	N,N;U	a1;B	·_consts+192(SB),N;A(N)(F*1),N;K	N,N;Z	a0;T$16,N;A(N)(F*1),N;B	·_consts+560(SB),S;A(S)(F*1),F;I	F,N;Z	a4;a0:W	J,J;A$8521472,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,G;Q	a4;a1:D	5(N),S;R(S)(F*1),S;AE$5,S;y	a2;T$28,N;A(F)(N*1),N;D-9(N),S;A	S,S;R(F)(S*1),S;AE$5,S;y	a2;T$-16,N;A	N,N;B(F)(N*1),N;D-8(G),S;B	N,(F)(S*1);D-8(G),J;A$1,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn7101(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	F,E;A	52a,G;Q	a4;a2:T$8,H;A$1,(F)(H*1);Q	a4;a3:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a5;B	H,E;A	52a,G;a4:A	G,80(E)
c
a5:
c

TEXT ·Fn7322(SB),$56-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(G)(F*1),G;K	G,G;U	a2;D	16(J),G;A(G)(F*1),G;T$-32,G;A	G,G;A(G)(F*1),G;K	G,G;Z	a1;D	72(G),N;A(N)(F*1),N;K	N,N;Z	a1;I	N,$3;Z	a1;B	·_consts+568(SB),E;A(E)(F*1),E;I	E,G;Z	a0;D	188(G),E;A(E)(F*1),J;a0:D	32(J),E;A(E)(F*1),E;K	E,E;U	a6;Q	a5;a1:W	J,J;A$9039604,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a3
c
a2:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a4;a3:
c
a4:
c
a5:D	8(H),E;A$1,(F)(E*1)
c
a6:D	12(E),J;A(J)(F*1),J;K	J,J;Z	a7;A	J,J;R(F)(J*1),J;I	J,$1;U	a8;a7:T$32,E;A(E)(F*1),E;K	E,E;U	a6;Q	a5;a8:A	E,E;A(E)(F*1),E;T$20,E;A(F)(E*1),E;D	8(H),J;A$4,(F)(J*1);A	H,H;B	E,(F)(H*1)
c

TEXT ·Fn7361(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),E;A$-384,F;Q	a1;a0:T$48,F;a1:B	·_consts+576(SB),G;T	F,G;A(G)(E*1),G;K	G,G;Z	a5;B	·_consts+584(SB),G;T	F,G;A(G)(E*1),G;K	G,G;Z	a4;B	·_consts+592(SB),G;T	F,G;A(G)(E*1),G;K	G,G;Z	a3;B	·_consts+600(SB),G;T	F,G;A(G)(E*1),G;K	G,G;Z	a2;I	F,$-48;U	a0
c
a2:T$27822996,F;Q	a6;a3:T$27822984,F;Q	a6;a4:T$27822972,F;Q	a6;a5:T$27822960,F;a6:D	12(F),G;A$0,(E)(G*1);D	8(F),G;A	O,(E)(G*1);D	4(F),G;A	H,(E)(G*1);A	F,H;A	J,(E)(H*1)
c

TEXT ·Fn7388(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(G)(F*1),G;K	G,G;U	a4;B	·_consts+608(SB),G;A(G)(F*1),G;I	G,$2;U	a3;B	·_consts+616(SB),G;R(G)(F*1),G;I	G,$10;U	a2;B	·_consts+624(SB),G;A(G)(F*1),G;D	16(G),O;R(O)(F*1),N;I	N,$7;U	a2
A	H,l1+12(FP)
T$8,G;A(G)(F*1),J;A	J,N;A(N)(F*1),F;I	F,$2;AI	a1;A	O,52a;A	G,48a;A	J,44a;B	N,56a;B E,(g);A J,8a;P ·gcasmFwdFn13279(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a5;B	32(H),F;A	52a,G;A$775,(F)(G*1);A	48a,G;A	E,(F)(G*1);A	44a,O;T$4,O;R(O)(F*1),O;AE$6,O;y	a0;A	E,J;B	H,E;Q	a1;a0:B	56a,O;AM(F)(O*1);A(G)(F*1),E;A	E,J;B	H,E;a1:B E,(g);A J,8a;P ·gcasmFwdFn13316(SB)
B	m+0(FP),H
I	40(H),$0;U	a5;B	32(H),F
A	l1+12(FP),H
a2:D	8(H),E;A$3,(F)(E*1)
c
a3:D	8(H),E;A$2,(F)(E*1)
c
a4:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a6;a5:
c
a6:
c

TEXT ·Fn7480(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(F)(G*1),G;K	G,G;U	a3
A	H,l1+12(FP)
D	16(J),G;A(G)(F*1),J;D-72(J),G;A	G,N;A(N)(F*1),N;K	N,N;Z	a2;A	N,N;A(N)(F*1),N;K	N,N;Z	a2;D-44(J),S;A	S,S;A(S)(F*1),S;I	S,$3;AJ	a0;B	·_consts+632(SB),M;T	M,S;R(F)(S*1),S;T	N,S;A	S,S;A(S)(F*1),N;a0:A	G,60a;A	G,J;A	N,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn7461(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;B	32(F),G;K	E,E;U	a1;W	E,E;Q	a5;a1:W	H,H;Q	a7;a2:W	J,J;A$9022258,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a4;B	32(F),G;W	E,E;Q	a5;a3:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a4
c
a4:
c
a5:
A	l1+12(FP),H
D	8(H),F;A$4,(G)(F*1);A	H,H;B	E,(G)(H*1)
c
a6:B	G,H;B	N,G;a7:B	H,64a;D	24(E),N;A(N)(G*1),H;B	F,E;A	60a,J;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn7461(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;B	64a,G;INCQ	G;B	32(F),N;K	E,E;U	a6;B	G,E;B	N,G;Q	a5

TEXT ·Fn7830(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;A	F,52a;T$-16,F;A	F,56a;A	F,80(E);A	O,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn7817(SB);B 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),G
A	l2+16(FP),J
D	56(J),N;A(N)(G*1),S;K	S,S;U	a4;B$4294967296,S;k	E,S;y	a0;AZ	E,E;Z	a1;B	E,64a;B	E,J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a2;B	32(H),F;A	52a,G;D-4(G),O;A	O,60a;A	E,(F)(O*1)
A	l2+16(FP),J
T$100,J;D-4(G),F;B	H,E;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13516(SB)
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),E;A	60a,H;A(E)(H*1),H
A	l1+12(FP),J
D	20(J),G;B	64a,O;A	O,(E)(G*1);T$16,J;A	H,(E)(J*1);Q	a4;a0:A	N,60a;A	56a,O;A	O,N;A$8668155,(G)(N*1);B	F,E;A$8635152,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn7818(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;A	60a,G;A(G)(F*1),F;K	F,F;U	a3;B	E,F
A	l2+16(FP),J
a1:B	F,E;A$9435658,H;W	O,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn7818(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a2:
c
a3:B	E,F;a4:A	52a,E;A	E,80(F)
c

TEXT ·Fn7849(SB),$80-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	80(E),G;A	G,56a;D-32(G),N;A	N,68a;A	N,80(E);D-8(G),S;B$0,(F)(S*1);D-16(G),S;B$0,(F)(S*1);D	8(J),S;R(S)(F*1),S;I	S,$6;U	a0;A	J,S;A(S)(F*1),S;W	J,J;Q	a1;a0:B E,(g);A J,8a;P ·gcasmFwdFn13655(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a4;B	32(H),F;A	56a,G
A	l2+16(FP),O
A	E,S;A	S,J;B	H,E;a1:A	S,60a;A	J,64a;D	128(O),N;A(N)(F*1),O;D-16(G),J;A	S,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn7864(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;B	32(F),G;K	E,E;Z	a2;A	56a,H;D-12(H),O;A(O)(G*1),O
A	l1+12(FP),N
A	N,N;A	O,(G)(N*1);Q	a3;a2:A	68a,O;A	O,N;A	60a,S;T$20,S;A	S,(G)(N*1);B	F,E
A	l2+16(FP),J
A$8545405,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn7818(SB)
B	m+0(FP),E
I	40(E),$0;U	a4;B	32(E),G;A	56a,H;B	E,F;a3:A	64a,J;K	J,J;Z	a6;D	4(J),O;R(G)(O*1),O;AE$6,O;AI	a6;A	J,O;A(G)(O*1),N;D-1(N),S;A	S,(G)(O*1);I	N,$1;U	a6;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a5;a4:
c
a5:B	H,F;A	56a,H;a6:A	H,80(F)
c

TEXT ·Fn7964(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,60a;D-16(O),G;A	G,80(E);D	28(J),N;A(N)(F*1),J;D-12(O),N;D-8(O),S;A	S,(F)(N*1);A	G,N;D-4(O),S;A	S,(F)(N*1);A$8635180,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a2;B	32(F),N;I	E,$-1;Z	a1;A	60a,S;D-8(S),M;A(N)(M*1),M;I	M,$32;Z	a0;B	·_consts+640(SB),S;A(S)(N*1),J;B	F,E;A$1,H;A$8837679,O;W	G,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;U	a2;Q	a4;a0:D-4(S),G;A(G)(N*1),H;A	80(F),J;A	J,56a;T$-160,J;A	J,80(F);B	F,E;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn36989(SB);C 16a,E
A	l1+12(FP),F
T$8,F
B	m+0(FP),G
n	32(G),F;A	56a,O;A	O,80(G);K	E,E;A$3,O;A$2,N;l	N,O;A	O,(F);B	G,F;Q	a4;a1:B	·_consts+192(SB),H;A(H)(N*1),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn7880(SB)
B	m+0(FP),H
I	40(H),$0;Z	a3;a2:
c
a3:B	H,F;a4:A	60a,E;A	E,80(F)
c

TEXT ·Fn8079(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	20(J),G;A(G)(F*1),O;I	O,$-1;U	a0
A	J,l0+8(FP)
A	H,l1+12(FP)
A	G,44a;A	J,F;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn8050(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F;A	44a,G;A(G)(F*1),O
A	l1+12(FP),H
A	l0+8(FP),J
a0:B	·_consts+648(SB),G;D(O)(O*2),O;AC$2,O;T(F)(G*1),O;D	4(O),G;D	20(H),O;A	G,G;D	8(H),N;A(N)(F*1),S;A(F)(O*1),M;A(F)(G*1),V;AE$2,S;y	a1;I	V,M;y	ab;D	16(H),X;A	V,d;AC$4,d;T(F)(X*1),d;D	8(d),X;Q	av;a1:I	V,M;y	ab;D	16(H),X;A	V,d;AC$5,d;T(F)(X*1),d;D	8(d),X;Q	a4;a2:W	E,E
A E,r0+16(FP)
c
a3:T$32,X;a4:A	X,d;R(d)(F*1),d;K	d,d;U	a5;u	V;I	M,V;U	a3;Q	ab;a5:I	V,M;y	ab;D-1(M),X;AE$2,S;y	a6;I	V,X;Z	aa;A	V,S;AC$4,V;D	16(H),X;T(F)(X*1),V;T$24,V;u	S;Q	as;a6:I	V,X;Z	aa;D	16(H),S;A	V,X;AC$5,V;T(F)(S*1),V;D	40(V),S;D	1(X),V;Q	a8;a7:T$32,S;a8:A	S,X;R(X)(F*1),X;K	X,X;U	a9;u	V;I	M,V;U	a7;Q	aa;a9:A	V,M;aa:A	M,(F)(G*1);ab:D	24(J),S;A(F)(S*1),S;AE$25,S;y	ac;A	J,S;Q	aq;ac:A	J,M;ad:AE$24,S;AI	ag;D	8(J),S;R(S)(F*1),S;I	S,$8;Z	ag;A(N)(F*1),J;s$4,J;A(F)(O*1),O;A(G)(F*1),G;K	J,J;U	ae;I	G,O;y	ak;D	16(H),N;A	G,S;AC$5,S;T(F)(N*1),S;D	8(S),N;Q	ao;ae:I	G,O;y	af;D	16(H),N;A	G,S;AC$4,S;T(F)(N*1),S;D	8(S),N;Q	aj;af:A$3,E;Q	ah;ag:A	M,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn8051(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a2
A E,r0+16(FP)
c
ah:I	E,$3;A$0,E;A$-1,H;AW	H,E
A E,r0+16(FP)
c
ai:T$16,N;aj:A	N,S;R(S)(F*1),S;K	S,S;U	ak;u	G;I	O,G;U	ai;A$3,E;Q	ah;ak:I	G,O;A$2,N;A$3,S;BA	S,N;K	J,J;Z	al;A	N,E;Q	ah;al:I	G,O;AI	am;A	N,E;Q	ah;am:T$16,H;AC$5,G;T(F)(H*1),G;D	24(G),H;A(F)(H*1),H;K	H,H;A$2,E;A$1,H;l	H,E;Q	ah;an:T$32,N;ao:A	N,S;R(S)(F*1),S;K	S,S;U	ak;u	G;I	O,G;U	an;A$3,E;Q	ah;ap:A	V,J;aq:A	J,M;A(M)(F*1),M;D-56(M),V;T$-32,M;A	M,M;A(M)(F*1),M;AE$25,M;AI	ap;A	V,J;A	M,X;A	S,M;A	X,S;Q	ad;ar:T$16,V;as:A	V,X;R(X)(F*1),X;K	X,X;U	at;u	S;I	M,S;U	ar;Q	aa;at:A	S,M;Q	aa;au:T$16,X;av:A	X,d;R(d)(F*1),d;K	d,d;U	a5;u	V;I	M,V;U	au;Q	ab

TEXT ·Fn8226(SB),$112-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),G;A	G,80a;D-16(G),X;A	X,80(E);D	28(J),d;A(F)(d*1),d;K	d,d;U	a4;D	16(J),d;A(d)(F*1),d;D-8(d),f;A	f,f;A(f)(F*1),J;K	J,J;U	a0;D-24(d),J;A	J,J;A(J)(F*1),J;T$8,J;n	F,J;C(J),J;Q	a3;a0:
A	H,l1+12(FP)
A	X,84a;D	16(d),f;A(f)(F*1),O;A	d,H;A	X,G;W	N,N;A	N,S;A	N,M;A	N,V;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;P ·gcasmFwdFn12023(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),F;A	80a,G;D-8(G),O;R(F)(O*1),O;K	O,O;U	a1
A	l1+12(FP),H
W	J,J;Q	a3;a1:I	O,$4;U	a2;A	84a,J;A	J,H;B(F)(H*1),H;B	H,96a;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
I	40(H),$0;U	a6;B	32(H),F;B	H,E
A	l1+12(FP),H
A	80a,G;B	96a,J;Q	a3;a2:A	84a,J;W	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;B	E,88a;B	F,E;A	84a,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
I	40(H),$0;U	a6;B	32(H),F;B	H,E
A	l1+12(FP),H
A	80a,G;B	88a,J;a3:T$8,H;AZ	J,J;A$2,J;A$3,O;AW	O,J;A	J,(F)(H*1);Q	a5;a4:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a6;B	H,E;A	80a,G;a5:A	G,80(E)
c
a6:
c

TEXT ·Fn8228(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,60a;D-16(O),G;A	G,80(E);D	28(J),N;A(N)(F*1),J;A	G,N;D-8(O),S;A	S,(F)(N*1);A$8805266,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;I	E,$-1;U	a0;A	60a,N;Q	a6;a0:B	32(F),G;A	60a,N;D-8(N),S
A	l0+8(FP),M
T$16,M;A(M)(G*1),M;T$-12,M;A	M,M;A(M)(G*1),V;A	V,X;s$4,V;B(G)(S*1),S;K	V,V;U	a1;B	S,d;Q	a2;a1:B	S,d;s$2,S;s$2,X;k	X,S;U	a3;a2:s$3,d;AA	V,d;A	d,(G)(M*1)
A	l1+12(FP),E
D	8(E),H;A$4,(G)(H*1);A	E,E;A	d,H;B	H,(G)(E*1);Q	a6;a3:B	·_consts+656(SB),N;A(N)(G*1),J;B	F,E;A$8751030,H;W	O,O;B E,(g);A J,8a;A H,12a;B O,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;Z	a5;a4:
c
a5:A	60a,N;a6:A	N,80(F)
c

TEXT ·Fn8294(SB),$72-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(F)(G*1),G;I	G,$1;U	a4;D	16(J),G;A(G)(F*1),G;T$-16,G;A	G,G;A(G)(F*1),G;D	20(G),N;A(N)(F*1),N;AE$0,N;y	a0;A$9477748,H;Q	a3;a0:AE$1,N;AI	a2
A	H,l1+12(FP)
D	57(J),N;R(F)(N*1),N;D	48(J),S;K	N,N;Z	a1;A	S,N;A(F)(N*1),N;u(F)(N*1);a1:D	16(J),O;A	G,J;A	S,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn8295(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	32(F),E
A	l1+12(FP),H
T$8,H;A$3,(E)(H*1)
c
a2:A$9478948,H;a3:B	·_consts+656(SB),G;A(G)(F*1),J;W	O,O;B E,(g);A J,8a;A H,12a;B O,16a;P ·gcasmFwdFn11970(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a5
c
a4:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$1,J;W	H,H;A	H,O;A	H,G;A	H,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Z	a6;a5:
c
a6:
c

TEXT ·Fn8310(SB),$128-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	80(E),S;D-16(S),X;A	X,80(E);B	·_consts+192(SB),d;A(F)(d*1),d;K	d,d;Z	a0;W	H,H;Q	a8;a0:
B	E,m+0(FP)
A	S,104a;K	O,O;Z	a1;A	O,d;A(d)(F*1),O;D-8(O),d;A	d,f;A(f)(F*1),f;K	f,f;U	a2;a1:B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13685(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	104a,S;A	E,H;B	F,E;Q	a8;a2:A	X,108a;D	16(O),f;A(f)(F*1),F;A	H,56a;A	F,H;A$8914091,G;A$7,N;A	X,S;A$2,M;A	J,V;A	O,J;A	d,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;A 56a,X;A X,40a;P ·gcasmFwdFn13433(SB);C 48a,E
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),F;B	·_consts+192(SB),G;A(F)(G*1),G;K	G,G;Z	a3;A	104a,S;W	H,H;Q	a8;a3:A	104a,G;D-8(G),O;R(F)(O*1),O;I	O,$4;U	a4;A	108a,J;A	J,H;B(F)(H*1),H;Q	a5;a4:A	108a,J;W	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	108a,J;B	E,H;B	F,E;a5:B	H,112a;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
I	40(H),$0;Z	a7;a6:W	E,E
A E,r0+24(FP)
c
a7:B	112a,F;AZ	F,F;BC	DL;Ay	BL;R	BL,J;R	DL,E;t	J,E;A	104a,S;A	E,F;B	H,E;A	F,H;a8:A	S,80(E);A	H,E
A E,r0+24(FP)
c

TEXT ·Fn8313(SB),$128-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	80(E),S;D-16(S),X;A	X,80(E);B	·_consts+192(SB),d;A(F)(d*1),d;K	d,d;Z	a0;W	H,H;Q	a8;a0:
B	E,m+0(FP)
A	S,104a;K	O,O;Z	a1;A	O,d;A(d)(F*1),O;D-8(O),d;A	d,f;A(f)(F*1),f;K	f,f;U	a2;a1:A	J,F;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13685(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	104a,S;A	E,H;B	F,E;Q	a8;a2:A	X,108a;D	16(O),f;A(f)(F*1),F;A	H,56a;A	F,H;A$8914091,G;A$7,N;A	X,S;A$2,M;A	J,V;A	O,J;A	d,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;A 56a,X;A X,40a;P ·gcasmFwdFn13433(SB);C 48a,E
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),F;B	·_consts+192(SB),G;A(F)(G*1),G;K	G,G;Z	a3;A	104a,S;W	H,H;Q	a8;a3:A	104a,G;D-8(G),O;R(F)(O*1),O;I	O,$4;U	a4;A	108a,J;A	J,H;B(F)(H*1),H;Q	a5;a4:A	108a,J;W	H,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn13641(SB);B 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;A	108a,J;B	E,H;B	F,E;a5:B	H,112a;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
I	40(H),$0;Z	a7;a6:W	E,E
A E,r0+24(FP)
c
a7:B	112a,F;AZ	F,F;BC	DL;Ay	BL;R	BL,J;R	DL,E;t	J,E;A	104a,S;A	E,F;B	H,E;A	F,H;a8:A	S,80(E);A	H,E
A E,r0+24(FP)
c

TEXT ·Fn8347(SB),$120-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;A	F,104a;T$-16,F;A	F,108a;D	284(H),X;n	32(E),X;A	F,80(E);A(X),F;A$0,56a;A$8640295,G;A$11,N;A	J,S;W	M,M;A	M,V;A	O,J;A	F,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;A 56a,X;A X,40a;P ·gcasmFwdFn13433(SB);C 48a,E
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),F;B	·_consts+192(SB),N;A(N)(F*1),N;K	N,N;U	a2
A	l0+8(FP),N
D	8(N),S;R(F)(S*1),S;I	S,$8;U	a5;A	N,S;A(F)(S*1),S;T$16,S;A(F)(S*1),S;B	·_consts+672(SB),M;A(M)(F*1),M;I	M,S;Z	a1;D	16(M),V;R(F)(V*1),V;AE$0,V;y	a6;D	312(S),V;A(V)(F*1),V;K	V,V;Z	a0;T$328,S;A(S)(F*1),S;AM	V;Q	a9;a0:W	V,V;Q	a7;a1:W	H,H;Q	a4;a2:A$-1,H;Q	a4;a3:W	E,E
A E,r0+24(FP)
c
a4:A	104a,F;A	F,80(E);A	H,E
A E,r0+24(FP)
c
a5:
A	l1+12(FP),N
T$4,N;A(N)(F*1),N;A	108a,G;A	G,S;A	N,(F)(S*1);B	·_consts+664(SB),N;A(N)(F*1),J;W	H,H;A$8952412,O;B E,(g);A J,8a;B H,16a;A O,24a;A G,28a;P ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),E
I	40(E),$0;U	a3
A	l0+8(FP),J
B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
I	40(H),$0;U	a3;B	H,E;A$-1,H;Q	a4;a6:T$8,S;A(F)(S*1),S;I	S,M;AR	R11B;R	R11B,V;Z	a7;K	S,S;U	a6;a7:K	V,V;Z	a5;W	H,H;Q	a4;a8:T$4,S;AM	V;a9:A	S,X;A(F)(X*1),X;I	X,M;AR	R12B;R	R12B,X;Z	aa;K	V,V;U	a8;A	X,V;Q	a7;aa:A	X,V;Q	a7

TEXT ·Fn8388(SB),$136-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),S;A	S,108a;D-32(S),X;A	X,80(E);D	28(J),d;A(d)(F*1),d;K	d,d;U	a1;D	16(J),d;A(d)(F*1),f;D-56(f),J;A	J,J;A(J)(F*1),J;I	J,$-1;U	a0;W	J,J;A$9057933,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;U	a3;B	F,E;A	108a,H;Q	a2;a0:
A	H,l1+12(FP)
A	X,120a;A	d,124a;A	f,116a;D-128(f),d;A	d,d;A(d)(F*1),J;D-112(f),d;A	d,d;A(d)(F*1),H;A$0,56a;W	O,O;A$8761118,G;A$11,N;A	X,S;A	O,M;A	O,V;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;A M,32a;A V,36a;A 56a,X;A X,40a;P ·gcasmFwdFn13433(SB);C 48a,E
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),F;A	108a,H;D-24(H),G;R(F)(G*1),F;K	F,F;Z	a2;T$-16,H;A	H,112a;A	116a,J;T$-48,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11609(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;B	32(E),F;A	124a,S;A(S)(F*1),S;T$16,S;A(S)(F*1),H
A	l1+12(FP),J
A$2,O;A	120a,G;W	N,N;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11548(SB);C 32a,E
B	m+0(FP),E
I	40(E),$0;U	a3;A	120a,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),E
I	40(E),$0;U	a3;A	112a,J;B E,(g);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),H
I	40(H),$0;U	a3;B	H,E;A	108a,H;Q	a2;a1:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a3;B	H,E;A	108a,H;a2:A	H,80(E)
c
a3:
c

TEXT ·Fn8457(SB),$104-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
A	80(E),F;A	96(E),G;A	F,N;t	G,F;I	F,$65536;AK	a0;P Hp4(SB);Q	ag;a0:
B	E,m+0(FP)
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
B	32(E),F;D-32(N),G;A	G,80(E);A	J,G;B	G,88a;A(G)(F*1),F;A	F,64a;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13579(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a4;K	E,E;U	a5;B	32(F),G;A	64a,N;D-112(N),S;A	S,S;A(S)(G*1),S;K	S,S;Z	a3
A	l1+12(FP),H
D	8(H),M;B(M)(G*1),V;AZ	V,V;U	a1;A	S,60a;A	M,76a;B	F,E;A	H,J;B E,(g);A J,8a;P ·gcasmFwdFn13772(SB);B 16a,E
B	m+0(FP),E
B	32(E),G;A	76a,H;B(H)(G*1),V
A	l1+12(FP),H
B	E,F;A	64a,N;A	60a,S;a1:D	64(S),M;A(M)(G*1),M;T$60,S;A(G)(S*1),S;AA	V,S;D(M)(S*4),S;A	S,S;A(S)(G*1),S;I	S,$-1;Z	a2;D(M)(S*1),X;D	24(X),X;A	X,X;A(X)(G*1),X;T	M,S;I	H,X;Z	ab;A	M,68a;B	V,80a;Q	ac;a2:W	E,E;Q	a6;a3:W	E,E;Q	a5;a4:W	E,E
A E,r0+24(FP)
c
a5:T$32,80(F)
A E,r0+24(FP)
c
a6:T$-128,N;K	E,E;U	a8;A	N,N;A(G)(N*1),N;D	20(N),S;A(G)(S*1),S;T$60,S;A(G)(S*1),S;K	S,S;U	a7;W	E,E;Q	a5;a7:B	88a,M;A	N,(G)(M*1);B	64(F),G;C	S,N;k	G,N;z	aa;B	56(F),G;v$4,N;B(G)(N*1),E;B	8(G)(N*1),G;B	Ty5(SB),J;k	E,J;U	a9;B(G),N;B	F,E
A	l0+8(FP),J
A	l2+16(FP),O
B	G,F;r$-32;P	N;r$32
B	m+0(FP),G
I	40(G),$0;U	a4;B	G,F;Q	a5;a8:A	E,H;A	N,J;A(G)(J*1),J;A(G)(H*1),E;B	88a,H;A	J,(G)(H*1);Q	a5;a9:B	Ty1(SB),H;P	Tsig(SB);aa:P	Tbnd(SB);ab:A	S,E;Q	a6;ac:D	16(S),d;B(G)(d*1),d;k	d,V;U	ad;K	X,X;Z	ad;D	16(X),d;A(G)(d*1),O;D	16(H),d;A(G)(d*1),d;I	d,O;U	ad;A	S,72a;D	20(X),J;T$20,H;B	F,E;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn37983(SB);C 24a,E
B	m+0(FP),F
B	32(F),G;K	E,E;Z	af
A	l1+12(FP),H
A	64a,N;A	72a,S;A	68a,M;B	80a,V;ad:T$12,S;A(S)(G*1),S;I	S,$-1;Z	ae;D(S)(M*1),X;D	24(X),X;A	X,X;A(G)(X*1),X;T	M,S;I	H,X;U	ac;Q	ab;ae:W	E,E;Q	a6;af:
A	l1+12(FP),H
A	64a,N;A	72a,S;Q	ab;ag:Q	ag

TEXT ·Fn8894(SB),$64-12
L
B m+0(FP),E
C l0+8(FP),J
A	80(E),G;A	96(E),O;A	G,N;t	O,G;I	G,$65536;AK	a0;P Hp4(SB);Q	aa;a0:
B	E,m+0(FP)
B	32(E),G;D-32(N),O;A	O,80(E);D	8(J),O;A	O,44a;A(O)(G*1),N;A	N,S;A(S)(G*1),J;K	J,J;Z	a2;D	4(J),M;n	M,G;C(G),G;B	64(E),M;k	M,G;z	a9;B	56(E),M;v$4,G;B(M)(G*1),V;B	8(M)(G*1),F;B	Ty7(SB),G;k	V,G;U	a8;A	N,40a;B	S,48a;B(F),H;r$-16;P	H;r$16
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),H;A	40a,F;D	4(F),G;R(G)(H*1),G;B	48a,O;A(O)(H*1),J;I	G,$1;U	a1;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	44a,O;A	40a,N;Q	a2;a1:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),G;A	44a,O;A	40a,N;a2:D	8(N),H;A(H)(G*1),J;K	J,J;Z	a4;D	4(N),H;R(G)(H*1),H;I	H,$1;U	a3;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),E
B	32(E),G;A	44a,O;Q	a4;a3:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;B	32(E),G;A	44a,O;a4:A(G)(O*1),J;D	4(J),H;R(G)(H*1),H;I	H,$1;U	a5;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),H
Q	a7;a5:B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;Z	a7;a6:
c
a7:T$32,80(H)
c
a8:B	V,E;B	G,J;B	Ty1(SB),H;P	Tsig(SB);a9:P	Tbnd(SB);aa:Q	aa

TEXT ·Fn9027(SB),$56-12
L
B m+0(FP),E
C l0+8(FP),J
B	32(E),F;D	164(J),G;A(G)(F*1),O;A	O,44a;A$0,(F)(G*1);D	20(O),G;A(G)(F*1),G;K	G,G;Z	a0;D	8(O),N;D	16(O),S;A(N)(F*1),N;A	N,32a;A(S)(F*1),S;Q	a4;a0:A	O,J;B E,(g);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),H
A	l0+8(FP),F
T$80,F;R(F)(H*1),H;AE$0,H;AI	a1;A	44a,J;B E,(g);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),H
I	40(H),$0;U	a2
c
a1:A	44a,J;B E,(g);A J,8a;P ·gcasmFwdFn38023(SB)
c
a2:
c
a3:A	N,M;AC$2,M;s$16,M;t	M,S;T$32,S;AM	G;a4:D	8(S),M;A	M,M;R(F)(M*1),M;K	M,M;Z	a5;A	S,M;A(F)(M*1),H;D	33(H),M;AB$1,(F)(M*1);D	48(H),M;A$0,(F)(M*1);D	40(H),M;A(M)(F*1),M;K	M,M;Z	a5;A	S,40a;A	G,36a;A	M,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn9028(SB)
B	m+0(FP),E
I	40(E),$0;U	a2;B	32(E),F
A	l0+8(FP),J
A	36a,G;A	44a,O;A	32a,N;A	40a,S;a5:I	G,$1;U	a3;Q	a0

TEXT ·Fn903(SB),$88-28
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
B	32(E),F;A	80(E),J;A	J,64a;D-16(J),G;A	G,68a;A	G,80(E);B	·_consts+88(SB),G;u(F)(G*1);T$-4,J;A	J,76a;A	H,(F)(J*1);B E,(g);P ·gcasmFwdFn9432(SB);C 8a,E
B	m+0(FP),H
I	40(H),$0;U	a1;B	32(H),F;A	64a,G;D-8(G),N;A	N,72a;A	E,(F)(N*1);D-4(G),F
A	l1+12(FP),N
A	l2+16(FP),S
D(S)(N*1),O;T$-8,G;B	H,E
A	l0+8(FP),J
A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn9440(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a1;A	E,60a;B	32(F),H;A	72a,G;A(G)(H*1),J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn9433(SB)
B	m+0(FP),E
I	40(E),$0;U	a1;B	32(E),F;B	·_consts+88(SB),N;AM(F)(N*1);A	60a,N;K	N,N;Z	a0;A$1,H;Q	a3;a0:A	64a,N;T$-12,N
A	l2+16(FP),S
A	S,(F)(N*1);A	76a,N;A(N)(F*1),N;A	68a,G;A	G,S
A	l1+12(FP),M
t	M,N;A	N,(F)(S*1);W	J,J;A$8,H;A$8581494,O;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Z	a2;a1:W	E,E
A E,r0+24(FP)
c
a2:B	32(F),H
A	l0+8(FP),J
T$8,J;A$1,(H)(J*1);B	F,E;W	H,H;a3:A	64a,F;A	F,80(E);A	H,E
A E,r0+24(FP)
c

TEXT ·Fn9229(SB),$88-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),S;A(F)(S*1),S;I	S,$1;U	a3;D	56(J),S;R(F)(S*1),S;D	48(J),M;I	S,$9;Z	a0;A$9,H;A$1,F;A$14,J;Q	a4;a0:
A	H,l1+12(FP)
A	M,G;B	G,72a;A(G)(F*1),J;B	·_consts+680(SB),G;A(G)(F*1),O;A$8658096,H;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13504(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a5;K	E,E;Z	a2;A	E,68a;A	E,J;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn11133(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a5;I	E,$-1;U	a1;B	H,E;W	J,J;A$2,H;A$8842732,O;A	J,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;U	a5;B	32(F),E
A	l1+12(FP),H
T$8,H;A$2,(E)(H*1)
c
a1:B	32(H),F;B	72a,G;A(G)(F*1),J;B	H,E;B E,(g);A J,8a;P ·gcasmFwdFn13501(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A	68a,J;B E,(g);A J,8a;P ·gcasmFwdFn11134(SB)
B	m+0(FP),H
I	40(H),$0;U	a5;B	32(H),E
A	l1+12(FP),H
T$8,H;A$3,(E)(H*1);a2:
c
a3:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a5;A$1,H;W	F,F;W	J,J;W	M,M;a4:W	O,O;A	J,G;A	M,N;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;U	a5
c
a5:
c

TEXT ·Fn9439(SB),$56-20
L
B m+0(FP),E
C l0+8(FP),J
AH	AL,(E);K	J,J;U	a0;W	H,H;Q	a6;a0:B	32(E),H;A	J,F;A(F)(H*1),G;K	G,G;U	a1;W	H,H;Q	a6;a1:B	F,40a;T$8,G;A(H)(G*1),G;K	G,G;Z	a2;A	G,O;B(H)(O*1),O;k	O,$255;Aa	a5;a2:
B	E,m+0(FP)
A$4096,J;B E,(g);A J,8a;P ·gcasmFwdFn11454(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a7;B	32(H),H;D	8(E),F;A$0,(H)(F*1);A	E,F;B$0,(H)(F*1);B	40a,F;A(F)(H*1),F;D	4(F),J;A(H)(J*1),G;K	G,G;U	a3;A	E,(H)(J*1);Q	a4;a3:D	8(F),J;A(H)(J*1),J;T$8,J;A	E,(H)(J*1);a4:T$8,F;A	E,(H)(F*1);A	E,G;W	O,O;a5:A	G,F;AT	1(O),J;B	J,(H)(F*1);AC$4,O;D(O)(G*1),F;D	24(F),F;A	F,F;B$0,(H)(F*1);D(O)(G*1),H;D	16(H),H;a6:A	H,E
A E,r0+16(FP)
c
a7:W	E,E
A E,r0+16(FP)
c

TEXT ·Fn9463(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(G)(F*1),G;I	G,$2;y	a7;K	G,G;U	a0;W	E,E;Q	a3;a0:D	56(J),G;R(F)(G*1),G;I	G,$3;U	a1;A$1,E;Q	a3;a1:I	G,$2;U	a2;W	E,E;Q	a3;a2:
A	H,l1+12(FP)
T$48,J;A	J,68a;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11523(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a9;I	E,$2;Z	a6;B	32(F),F;K	E,E;AP	AL;R	AL,E
A	l1+12(FP),H
a3:B	·_consts+688(SB),J;A(J)(F*1),J;K	E,E;Z	a4;A$140,E;Q	a5;a4:A$8,E;a5:T	J,E;A	E,E;A(F)(E*1),E;D	8(H),J;A$4,(F)(J*1);A	H,H;B	E,(F)(H*1)
c
a6:B	F,E;A$9,H;A$1,F;A$2,J;A	68a,G;Q	a8;a7:W	J,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a9;A$1,H;W	F,F;W	J,J;W	G,G;a8:W	O,O;A	G,N;A	J,G;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;U	a9
c
a9:
c

TEXT ·Fn9464(SB),$80-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(G)(F*1),G;I	G,$2;y	a7;K	G,G;U	a0;W	E,E;Q	a3;a0:D	56(J),G;R(F)(G*1),G;I	G,$3;U	a1;A$1,E;Q	a3;a1:I	G,$2;U	a2;W	E,E;Q	a3;a2:
A	H,l1+12(FP)
T$48,J;A	J,68a;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11523(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a9;I	E,$2;Z	a6;B	32(F),F;K	E,E;AP	AL;R	AL,E
A	l1+12(FP),H
a3:B	·_consts+688(SB),J;A(J)(F*1),J;K	E,E;Z	a4;A$144,E;Q	a5;a4:A$12,E;a5:T	J,E;A	E,E;A(F)(E*1),E;D	8(H),J;A$4,(F)(J*1);A	H,H;B	E,(F)(H*1)
c
a6:B	F,E;A$9,H;A$1,F;A$2,J;A	68a,G;Q	a8;a7:W	J,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a9;A$1,H;W	F,F;W	J,J;W	G,G;a8:W	O,O;A	G,N;A	J,G;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;U	a9
c
a9:
c

TEXT ·Fn9510(SB),$120-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,56a;D-32(O),G;A	G,80(E);D	28(J),N;A(N)(F*1),J;B	·_consts+696(SB),N;A(N)(F*1),N;D-28(O),S;A	N,(F)(S*1);A	G,N;D-4(O),S;A	S,(F)(N*1);D-24(O),N;D-16(O),S;A	S,(F)(N*1);A$8805101,H;A	G,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn11538(SB);C 24a,E
B	m+0(FP),F
I	40(F),$0;U	a0;K	E,E;U	ad;B	32(F),G;A	56a,N;D-4(N),S;A(G)(S*1),S;A(S)(G*1),S;T$-8,S;A	S,S;A(S)(G*1),J;K	J,J;U	a1;B	F,E;W	J,J;A$9023170,H;A	J,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;Z	ad;a0:
c
a1:B	S,104a;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn14141(SB)
B	m+0(FP),E
B	32(E),H;B	104a,F;A(F)(H*1),J;A	J,60a;A	56a,F;T$-16,F;D	8(J),G;A	G,68a;B(F)(H*1),H;B	H,96a;W	H,H;A$40,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn14139(SB)
B	m+0(FP),E
B	32(E),H;A	68a,F;B(F)(H*1),G;k	G,$40;y	a2;B$-1,G;Q	ac;a2:A	60a,J;D	16(J),F;A	F,64a;B(F)(H*1),H;B	H,88a;B E,(g);A J,8a;P ·gcasmFwdFn14138(SB);B 16a,E
B	m+0(FP),H
B	32(H),F;B	88a,G;k	E,G;y	a3;B	H,E;B	F,H;B$-1,G;Q	ac;a3:A	64a,G;B(G)(F*1),N;A	68a,S;B(S)(F*1),S;k	S,N;AI	a4;B	H,E;B	F,H;B$-1,G;Q	ac;a4:Au	S,N;k	N,$32;y	a6;B	H,E;B	F,H;B$-1,G;Q	ac;a5:B	E,H;B	G,S;a6:B	S,72a;B	H,E;A	60a,J;B	S,H;A$24,O;B E,(g);A J,8a;A H,12a;A O,16a;P ·gcasmFwdFn14139(SB)
B	m+0(FP),E
B	32(E),F;A	60a,J;B	72a,G;D(G)(J*1),N;D	16(N),N;A	N,N;B(N)(F*1),N;D(G)(J*1),S;k	N,$32;AI	ab;A	64a,M;B(M)(F*1),V;B	V,X;Au	G,V;k	N,V;AJ	aa;D(G)(J*1),V;D	8(V),V;A	V,V;AT-24(N),d;B(V)(F*1),V;k	V,d;AJ	a9;A	S,S;B(S)(F*1),S;B	96a,V;k	S,V;Z	a8;n	N,G;k	X,G;z	a7;Au	G,X;k	X,$32;y	a5;B	F,H;B$-1,G;Q	ac;a7:B	F,H;B$-1,G;Q	ac;a8:B	F,H;Q	ac;a9:B	F,H;B$-1,G;Q	ac;aa:B	F,H;B$-1,G;Q	ac;ab:B	F,H;B$-1,G;ac:B	G,80a;B	104a,F;A(H)(F*1),J;B E,(g);A J,8a;P ·gcasmFwdFn14142(SB)
A	l1+12(FP),H
T$8,H
B	m+0(FP),F
n	32(F),H;B	80a,G;AZ	G,G;A$2,G;A$3,O;CMOVLGE	O,G;A	G,(H);ad:A	56a,E;A	E,80(F)
c

TEXT ·Fn9600(SB),$48-16
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;D	28(J),G;A(G)(F*1),G;K	G,G;U	a6
A	H,l1+12(FP)
D	16(J),G;A(G)(F*1),G;T$-4,G;A	G,G;A(G)(F*1),G;A	G,O;A(O)(F*1),O;K	O,O;Z	a0;D	4(G),O;A(O)(F*1),O;K	O,O;U	a4;a0:D	16(G),O;A(O)(F*1),O;K	O,O;Z	a1;D	20(G),O;A(O)(F*1),O;K	O,O;U	a3;a1:B	·_consts+704(SB),O;T$72,G;A(G)(F*1),G;A(F)(O*1),J;K	G,G;Z	a2;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11960(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a7;B	32(F),H;Q	a5;a2:A$2,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11960(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a7;B	32(F),H;Q	a5;a3:B	·_consts+704(SB),G;A(F)(G*1),J;A$3,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11960(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a7;B	32(F),H;Q	a5;a4:B	·_consts+704(SB),G;A(F)(G*1),J;A$4,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11960(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a7;B	32(F),H;a5:A	E,F;u(H)(F*1)
A	l1+12(FP),F
D	8(F),J;A$776,(H)(J*1);A	F,F;A	E,(H)(F*1)
c
a6:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;Z	a8;a7:
c
a8:
c

TEXT ·Fn9673(SB),$88-24
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
C l3+20(FP),G
A	80(E),N;A	96(E),S;A	N,M;t	S,N;I	N,$65536;AK	a0;P Hp4(SB);Q	a7;a0:
B	E,m+0(FP)
A	M,76a;B	32(E),N;D-16(M),S;A	S,80(E);D	28(J),V;A(V)(N*1),V;K	V,V;U	a2;D	16(J),V;A(V)(N*1),V;D-4(V),X;A	X,X;T$-8,V;A	V,V;A(V)(N*1),V;D(V)(O*8),V;D	20(V),V;A	V,V;n	N,V;C(V),V;B	64(E),d;A(X)(N*1),J;k	d,V;z	a6;B	56(E),N;v$4,V;B(N)(V*1),X;B	8(N)(V*1),F;B	Ty5(SB),N;k	X,N;U	a5
A	O,l2+16(FP)
A	S,72a;B(F),N;A	H,O;A	G,H;r$-40;P	N;r$40
B	m+0(FP),G
I	40(G),$0;U	a4;I	E,$-1;U	a3;B	32(G),F;B	·_consts+712(SB),N;A(N)(F*1),N;K	N,N;Z	a1;B	G,E;B E,(g);P ·gcasmFwdFn11491(SB)
B	m+0(FP),H
I	40(H),$0;U	a4;B	H,G;Q	a3;a1:B	·_consts+720(SB),N;B	·_consts+728(SB),S
A	l2+16(FP),M
T	M,S;R(F)(S*1),S;T(F)(N*1),S;A	S,N;A(N)(F*1),N;A	72a,S;A	S,M;A	N,(F)(M*1);B	·_consts+736(SB),N;A(N)(F*1),J;B	G,E;W	H,H;A$9027084,O;A	S,G;B E,(g);A J,8a;B H,16a;A O,24a;A G,28a;P ·gcasmFwdFn11991(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a4;B	F,G;Q	a3;a2:B E,(g);P ·gcasmFwdFn11501(SB)
B	m+0(FP),H
I	40(H),$0;U	a4;B	H,G;a3:A	76a,E;A	E,80(G)
c
a4:
c
a5:B	X,E;B	N,J;B	Ty1(SB),H;P	Tsig(SB);a6:P	Tbnd(SB);a7:Q	a7

TEXT ·Fn9674(SB),$88-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;A	80(E),G;A	G,68a;D-16(G),N;A	N,80(E);D	28(J),S;A(F)(S*1),S;I	S,$1;U	a3;D	56(J),S;R(F)(S*1),S;D	48(J),M;I	S,$6;U	a0;A	M,S;A(S)(F*1),S;Q	a1;a0:
A	J,l0+8(FP)
A	H,l1+12(FP)
A	O,l2+16(FP)
A	N,76a;A	M,72a;A	M,J;A$1,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11520(SB);C 16a,E
B	m+0(FP),F
I	40(F),$0;U	a6;K	E,E;Z	a2;B	32(F),N
A	l1+12(FP),H
A	l0+8(FP),J
A	68a,G
A	l2+16(FP),O
B	N,F;A	E,S
B	m+0(FP),E
A	76a,N;a1:A	N,M;A	S,(F)(M*1);T$4,S;A(S)(F*1),S;D-8(G),M;K$64,S;A$262,S;A$6,V;l	V,S;A	S,(F)(M*1);A	N,G;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;P ·gcasmFwdFn9675(SB)
B	m+0(FP),F
I	40(F),$0;U	a6;Q	a5;a2:B	F,E;A$9,H;A$1,F;A$4,J;A	72a,G;Q	a4;a3:A$1,J;A	J,H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),E
I	40(E),$0;U	a6;A$1,H;W	F,F;W	J,J;W	G,G;a4:W	O,O;A	G,N;A	J,G;A	H,J;A	F,H;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;U	a6;a5:A	68a,E;A	E,80(F)
c
a6:
c

TEXT ·Fn9702(SB),$120-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
B	32(E),F;A	80(E),O;A	O,80a;D-16(O),M;A	M,80(E);D-8(O),M;A	M,100a;B$0,(F)(M*1);B	·_consts+744(SB),M;A(M)(F*1),G;T$-8,O;A	O,96a;A$1,N;W	S,S;B E,(g);A J,8a;A H,12a;A O,16a;A G,20a;A N,24a;A S,28a;P ·gcasmFwdFn4369(SB);C 32a,E
B	m+0(FP),F
I	40(F),$0;U	a3;B	32(F),G;K	E,E;Z	a0;W	E,E;Q	a2;a0:A	80a,H;T$-4,H;A(H)(G*1),J;A	J,92a;T$28,J;s$-8,J;A	100a,H;A(H)(G*1),H;A	H,76a;B	F,E;B E,(g);A J,8a;P ·gcasmFwdFn11462(SB);C 16a,E
B	m+0(FP),H
I	40(H),$0;U	a3;B	32(H),F;D	16(E),G;A	92a,O;A	O,(F)(G*1);D	8(E),G;B$0,(F)(G*1);A	E,G;B$94489280513,N;B	N,(F)(G*1);K	O,O;Z	a1;A	E,88a;B	F,104a;D	20(E),J;B	H,E;A	76a,H;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);A	88a,E
B	m+0(FP),H
B	104a,F;A	92a,O;a1:D(O)(E*1),O;D	20(O),O;A	O,O;AB$0,(F)(O*1);B	F,G;B	H,F;a2:A	E,84a;n	·_consts+744(SB),G;A(G),H;B	F,E;A	96a,J;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn3790(SB)
B	m+0(FP),F
I	40(F),$0;Z	a4;a3:W	E,E
A E,r0+16(FP)
c
a4:A	80a,H;A	H,80(F);A	84a,E
A E,r0+16(FP)
c

TEXT ·Fn9877(SB),$0-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
AH	AL,(E);K	H,H;Z	a1;B	32(E),F;I	H,$1;Z	a0;A	H,G;s$-2,H;A$-1,E;Q	a5;a0:A$-1,E;Q	a2;a1:W	E,E
A E,r0+16(FP)
c
a2:A	J,H;R(H)(F*1),H;W	E,H;R	CL,H;B	·_consts+752(SB),J;D(J)(H*4),H;A	H,H;AD$8,E;W(F)(H*1),E;a3:AU	E
A E,r0+16(FP)
c
a4:T$-2,H;a5:A	J,O;R(O)(F*1),O;W	E,O;R	DIB,O;B	·_consts+752(SB),N;D(N)(O*4),O;A	O,O;AD$8,E;W(F)(O*1),E;D	1(J),O;A	O,O;R(O)(F*1),O;W	E,O;R	DIB,O;D(N)(O*4),O;A	O,O;AD$8,E;W(F)(O*1),E;T$2,J;I	H,$2;U	a4;AE$0,G;y	a3;Q	a2

TEXT ·Fn9942(SB),$72-20
L
B m+0(FP),E
C l0+8(FP),J
C l1+12(FP),H
C l2+16(FP),O
B	32(E),F;D	4(J),G;A	G,52a;A(G)(F*1),N;K	N,N;Z	a0;A	J,S;A(S)(F*1),S;K	S,S;Z	a0;D-1(N),M;D(O)(S*1),V;I	M,V;y	a2;a0:
B	E,m+0(FP)
D	8(J),G;A	G,48a;A(F)(G*1),J;D(N)(O*1),H;D	1024(H),H;B E,(g);A J,8a;A H,12a;P ·gcasmFwdFn38025(SB);C 16a,E
B	m+0(FP),F
B	32(F),G;A	48a,O;A	E,(G)(O*1);A	52a,O;A(O)(G*1),N
A	l2+16(FP),S
D(N)(S*1),N;D	1024(N),N;A	N,(G)(O*1)
A	l0+8(FP),O
A	O,N;A(N)(G*1),N;K	N,N;Z	a1
A	l1+12(FP),H
A	O,J;A	S,O;A	N,S;A	E,M;B	F,E;B	G,F;A	M,G;Q	a3;a1:A	E,N;AB$0,(G)(N*1)
A	l1+12(FP),H
A	O,J;A	S,O;W	S,S;A	E,N;B	F,E;B	G,F;A	N,G;Q	a3;a2:D	8(J),G;A(F)(G*1),G;a3:K	O,O;Z	a4;B	F,56a;D(G)(S*1),J;B E,(g);A J,8a;A H,12a;A O,16a;P Hp9(SB);B	56a,F
A	l0+8(FP),J
A	l2+16(FP),O
a4:D	8(J),E;A(F)(E*1),E;A	J,H;T(F)(H*1),E;T	O,E;A	E,E;AB$0,(F)(E*1);T	O,(F)(H*1)
c

DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c02dffffde7210bf+0(SB)/8,$0xc02dffffde7210bf
GLOBL ·gcf64_c02dffffde7210bf(SB),RODATA|NOPTR,$8
DATA ·gcf64_402fffffde7210bf+0(SB)/8,$0x402fffffde7210bf
GLOBL ·gcf64_402fffffde7210bf(SB),RODATA|NOPTR,$8
DATA ·gcf64_402f000000000000+0(SB)/8,$0x402f000000000000
GLOBL ·gcf64_402f000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4008000000000000+0(SB)/8,$0x4008000000000000
GLOBL ·gcf64_4008000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4010000000000000+0(SB)/8,$0x4010000000000000
GLOBL ·gcf64_4010000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c014000000000000+0(SB)/8,$0xc014000000000000
GLOBL ·gcf64_c014000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4030000000000000+0(SB)/8,$0x4030000000000000
GLOBL ·gcf64_4030000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_fff0000000000000+0(SB)/8,$0xfff0000000000000
GLOBL ·gcf64_fff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_7ff0000000000000+0(SB)/8,$0x7ff0000000000000
GLOBL ·gcf64_7ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_8000000000000000+0(SB)/8,$0x8000000000000000
GLOBL ·gcf64_8000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3de5d93a5acfd57c+0(SB)/8,$0x3de5d93a5acfd57c
GLOBL ·gcf64_3de5d93a5acfd57c(SB),RODATA|NOPTR,$8
DATA ·gcf64_be5ae5e68a2b9ceb+0(SB)/8,$0xbe5ae5e68a2b9ceb
GLOBL ·gcf64_be5ae5e68a2b9ceb(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ec71de357b1fe7d+0(SB)/8,$0x3ec71de357b1fe7d
GLOBL ·gcf64_3ec71de357b1fe7d(SB),RODATA|NOPTR,$8
DATA ·gcf64_bf2a01a019c161d5+0(SB)/8,$0xbf2a01a019c161d5
GLOBL ·gcf64_bf2a01a019c161d5(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f8111111110f8a6+0(SB)/8,$0x3f8111111110f8a6
GLOBL ·gcf64_3f8111111110f8a6(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfc5555555555549+0(SB)/8,$0xbfc5555555555549
GLOBL ·gcf64_bfc5555555555549(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc5555555555549+0(SB)/8,$0x3fc5555555555549
GLOBL ·gcf64_3fc5555555555549(SB),RODATA|NOPTR,$8
TEXT ·Fn12996_jtpc(SB),NOSPLIT,$0-8
AT ·Fn12996(SB),E
B E,ret+0(FP)
c
TEXT ·Fn15278_jtpc(SB),NOSPLIT,$0-8
AT ·Fn15278(SB),E
B E,ret+0(FP)
c
TEXT ·Fn2778_jtpc(SB),NOSPLIT,$0-8
AT ·Fn2778(SB),E
B E,ret+0(FP)
c
