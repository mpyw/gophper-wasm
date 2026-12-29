//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp16 ·gcasmH16
#define Hp19 ·gcasmH19
#define Hp338 ·gcasmH338
#define Hp48 ·gcasmH48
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
#define J BX
#define K TESTL
#define L R10
#define M DI
#define N R8
#define O NO_LOCAL_POINTERS
#define P CALL
#define Q JNE
#define R JMP
#define S R9
#define T ADDL
#define U R11
#define V MOVBLZX
#define W R12
#define X XORL
#define Y JEQ
#define Z R13
#define c R15
#define d RET
#define f SP
#define g BYTE
#define j ANDL
#define k CMPQ
#define l ADDQ
#define n MOVWLZX
#define q SHRL
#define r ADJSP
#define s CMOVLNE
#define t SUBL
#define u SHLL
#define v MOVSD
#define w INCL
#define y MOVB
#define z JCC
#define AA BTL
#define AB JLS
#define AC JGT
#define AD ORL
#define AE SHLQ
#define AF JCS
#define AG LONG
#define AH DECL
#define AI JGE
#define AJ CMOVLGT
#define AK MOVBQSX
#define AM IMULQ
#define AN LEAQ
#define AO JHI
#define AP JLE
#define AQ TESTB
#define AR SETNE
#define AS NEGL
#define AT XCHGL
#define AU CMOVLLT
#define AV IMULL
#define AW SHRQ
#define AY SETEQ
#define AZ ADDSD
#define Aa JLT
#define Ac MOVW
#define Ad UCOMISD
#define Af MOVWQSX
#define Ag ROLL
#define Ah CMOVLHI
#define Aj SARL
#define Ak IMUL3L
#define Al TESTQ
#define Am CMOVLEQ
#define An NOTL
#define Aq IMUL3Q
#define Ar SETHI
#define As CMOVLGE
#define At SETLS
#define Au SUBQ
#define Av SETCS
#define Aw CMOVLCC
#define Ay XORPS
#define Az CMOVLCS
TEXT ·Fn10151(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-32(M),H;A	H,80(D);C-1(M),N;y$0,(F)(N*1);B	·_consts+448(SB),S;V(S)(F*1),S;AA$0,S;AF	a0;A	H,N;A$8690115,(F)(N*1);A$2,J;A$9565637,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;R	a4;a0:
A	G,l1+12(FP)
A	N,68a;C	28(J),H;A(H)(F*1),J;C-16(M),H;C-1(M),N;A	N,(F)(H*1);T$-16,M;A$9136266,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;I	D,$-1;Y	a3;B	F,D;B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a4;B	32(G),F
A	l1+12(FP),J
C	8(J),H;A$775,(F)(H*1);A	J,H;A	D,(F)(H*1);B	·_consts+456(SB),H;A(F)(H*1),H;A(H)(F*1),H;K	H,H;Q	a6;a1:A	68a,H;V(F)(H*1),H;I	H,$1;Y	a2;B	G,F;R	a3;a2:B	·_consts+456(SB),H;A(F)(H*1),J;B	G,D;X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn9926(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;A$16,J;B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;C	8(D),H;A$7669,(F)(H*1);C	12(D),H;A$0,(F)(H*1);A	D,H;B$0,(F)(H*1);B	·_consts+456(SB),H;A	D,(F)(H*1);B	G,F;a3:A	60a,D;A	D,80(F)
d
a4:
d
a5:B	D,G
A	l1+12(FP),J
a6:A	H,64a;A	H,H;A(F)(H*1),F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11571(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;A	64a,H;T$8,H;A(H)(F*1),H;K	H,H;Q	a5;B	D,G;R	a1

TEXT ·Fn10304(SB),$24-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;K	H,H;Q	ac;C	16(J),D;A(D)(F*1),D;T$-16,D;A	D,D;A(D)(F*1),D;K	D,D;Y	aa;C	64(D),J;A(J)(F*1),J;K	J,J;Q	a0;A$-1,D;R	a9;a0:C	4(J),H;A(F)(H*1),H;I	H,$1;Y	a1;X	D,D;R	a9;a1:T$68,D;A(D)(F*1),H;K	H,H;Q	a2;C	48(J),H;A(H)(F*1),H;K	H,H;Q	a7;R	a5;a2:C	4(H),M;A(F)(M*1),M;I	M,$2;Q	a4;C	24(H),J;A(J)(F*1),J;K	J,J;Q	a3;X	D,D;R	a9;a3:A	J,H;R	a7;a4:I	M,$18;Q	a8;A	H,H;A(H)(F*1),H;K	H,H;Q	a7;a5:T$44,J;A(J)(F*1),J;K	J,J;Q	a6;X	D,D;R	a9;a6:A	J,H;a7:A	H,(F)(D*1);A$1,D;R	a9;a8:X	D,D;a9:I	D,$1;Y	ab;aa:C	8(G),D;A$2,(F)(D*1)
d
ab:C	8(G),D;A$3,(F)(D*1)
d
ac:
B	D,m+0(FP)
B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Q	ad
d
ad:
d

TEXT ·Fn10400(SB),$104-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;C-12(M),N;C-8(M),S;A	S,(F)(N*1);A	H,N;C-4(M),S;A	S,(F)(N*1);A$9237720,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a2;I	D,$-1;Y	a3;B	32(F),H;A	60a,M;C-4(M),N;A(N)(H*1),J;T$-8,M;A(M)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn10399(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a2;K	D,D;Y	a3;A	D,80a;B	32(F),H
A	l0+8(FP),N
T$16,N;A(N)(H*1),N;T$-52,N;A	N,N;C	8(D),S;B(S)(H*1),L;A(N)(H*1),N;Al	L,L;Q	a0;A	N,64a;A	S,84a;A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),H;A	84a,G;B(G)(H*1),L;A	80a,D
B	m+0(FP),F
A	64a,N;a0:C	16(N),S;A(H)(S*1),S;T$12,N;A(H)(N*1),N;AD	L,N;C(S)(N*4),N;A	N,N;A(N)(H*1),N;I	N,$-1;Y	a1;C(S)(N*1),U;C	24(U),U;A	U,U;A(U)(H*1),U;T	S,N;I	D,U;Y	a9;A	S,68a;B	L,88a;R	aa;a1:X	G,G;R	a4;a2:
d
a3:A	60a,D;A	D,80(F)
d
a4:C	4(D),M;V(M)(H*1),M;AA$6,M;AF	a5;A	D,M;A(H)(M*1),N;C-1(N),S;A	S,(H)(M*1);I	N,$1;Q	a5;A	G,72a;A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Q	a2;B	32(G),H;B	G,F;A	72a,G;a5:K	G,G;Q	a6
A	l1+12(FP),G
A$2,D;R	a8;a6:A	G,D;A(H)(D*1),D
A	l1+12(FP),G
A	G,J;A	D,(H)(J*1);C	4(D),J;V(H)(J*1),J;AA$6,J;z	a7;A$6,D;R	a8;a7:A	D,D;w(H)(D*1);A$262,D;a8:T$8,G;A	D,(H)(G*1);R	a3;a9:A	N,G;R	a4;aa:C	16(N),W;B(H)(W*1),W;k	W,L;Q	ab;K	U,U;Y	ab;C	16(U),W;A(H)(W*1),M;C	16(D),W;A(H)(W*1),W;I	W,M;Q	ab;A	N,76a;C	20(U),J;C	20(D),G;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ad;A	80a,D;A	76a,N;A	68a,S;B	88a,L;ab:T$12,N;A(H)(N*1),N;I	N,$-1;Y	ac;C(N)(S*1),U;C	24(U),U;A	U,U;A(H)(U*1),U;T	S,N;I	D,U;Q	aa;R	a9;ac:X	G,G;R	a4;ad:A	80a,D;A	76a,N;R	a9

TEXT ·Fn10503(SB),$112-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-48(M),H;A	H,80(D);C-24(M),N;B$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;A	H,N;C-8(M),S;A	S,(F)(N*1);C-44(M),N;C-16(M),S;A	S,(F)(N*1);C-40(M),N;C-24(M),S;A	S,(F)(N*1);A$8784345,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ad;I	D,$-1;Y	ae;B	32(F),H
A	l0+8(FP),N
T$16,N;A(N)(H*1),N;T$-32,N;A	N,N;A(N)(H*1),N;K	N,N;Y	ac;A	N,S;A(S)(H*1),M;K	M,M;Y	ac;T$14,N;V(N)(H*1),N;I	N,$1;Q	a0;B	F,D;X	J,J;A$9049254,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	ad;R	ae;a0:A	M,80a;A	76a,N;C-8(N),S;T$-16,N;B(N)(H*1),J;A	80(F),G;A	G,84a;C-16(G),N;C-8(G),L;T$-12,G;T$8,M;A	M,92a;B(S)(H*1),S;B	S,96a;A	N,80(F);B	J,(H)(L*1);B	F,D;B D,(f);B J,8a;A G,16a;A M,20a;P ·gcasmFwdFn37388(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;AI	a1;A	84a,D;B	H,N;A$-1,G;R	ab;a1:A	84a,N;C-12(N),S;T$-10,N;n(S)(H*1),S;Ac	S,74a;n(N)(H*1),N;Ac	N,72a;B	F,D;A	80a,J;B	96a,G;X	M,M;A	M,H;B D,(f);A J,8a;B G,16a;A M,24a;A H,28a;P ·gcasmFwdFn37387(SB);E 32a,D
B	m+0(FP),F
B	32(F),N;K	D,D;Y	aa;A	80a,H;C	24(H),S;A(S)(N*1),S;AA$1,S;AF	a9;AA$3,S;AF	a8;T$64,H;B	96a,S;u$4,S;T(N)(H*1),S;A	S,H;A(H)(N*1),J;K	J,J;Y	a3;C	84(J),H;n(N)(H*1),H;I	H,$1;Q	a3;C	4(S),H;A(N)(H*1),H;K	H,H;Y	a2;A	H,H;V(H)(N*1),H;AA$6,H;AF	a3;a2:C	8(S),H;A(N)(H*1),H;K	H,H;Y	a7;a3:C	4(S),G;A(N)(G*1),H;K	H,H;Q	a4;A	G,88a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn37381(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	88a,H;A	D,(F)(H*1);K	D,D;Y	a6;B	F,N;A	D,H;B	G,F;a4:C	22(H),D;n	72a,G;Ac	G,(N)(D*1);C	20(H),D;n	74a,G;Ac	G,(N)(D*1);A	84a,D;I	D,$8;Y	a5;C-8(D),G;A	G,G;B(N)(G*1),G;C	96(H),J;B	G,(N)(J*1);a5:C	7(H),G;l	N,G;I	D,$8;AR(G);A	H,G;AD$32,(N)(G*1);X	G,G;R	ab;a6:B	G,D;A	92a,J;A$14,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	84a,D;B	H,N;A$-1,G;R	ab;a7:B	F,D;A	92a,J;A$28,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	84a,D;B	H,N;A$-1,G;R	ab;a8:B	F,D;A	92a,J;A$34,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	84a,D;B	H,N;A$-1,G;R	ab;a9:B	F,D;A	92a,J;A$25,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	84a,D;B	H,N;A$-1,G;R	ab;aa:A	84a,D;A$-1,G;ab:A	D,80(F)
A	l1+12(FP),D
T$8,D;K	G,G;A$3,G;A$2,J;s	J,G;A	G,(N)(D*1);R	ae;ac:B	F,D;A$8521288,J;X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13880(SB)
B	m+0(FP),F
I	40(F),$0;Y	ae;ad:
d
ae:A	76a,D;A	D,80(F)
d

TEXT ·Fn10661(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	ad;a0:B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+464(SB),M;B	·_consts+472(SB),N;l	H,N;E(N),N;B	64(D),S;A(M)(H*1),G;k	S,N;AB	ac;B	56(D),H;AE$4,N;B(N)(H*1),M;B	8(N)(H*1),F;B	Ty0(SB),H;k	M,H;Q	ab
B	D,m+0(FP)
A	J,l0+8(FP)
B(F),H;u$2,G;T$8,G;A$1,J;r$-16;P	H;r$16
B	m+0(FP),H
I	40(H),$0;Q	a1;B	32(H),M;l	·_consts+480(SB),M;E(M),M;B	64(H),N;k	N,M;AB	aa;B	56(H),N;AE$4,M;B(M)(N*1),S;B	8(M)(N*1),F;B	Ty1(SB),J;k	S,J;Q	a9;A	D,48a;B(F),G;B	H,D;r$-16;P	G;r$16
B	m+0(FP),G
I	40(G),$0;Q	a1;B	32(G),H;A	48a,M;C	4(M),N;A	D,(H)(N*1);B	·_consts+472(SB),N;l	N,H;E(H),H;B	64(G),N;k	N,H;AB	a8;B	56(G),N;AE$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty0(SB),J;k	D,J;Q	a7;B(F),H;B	G,D;A$1,J;A$712,G;r$-16;P	H;r$16
B	m+0(FP),H
I	40(H),$0;Q	a1;A	D,52a;B	32(H),F;A	48a,M;A	M,M;A	D,(F)(M*1);C	92(D),J;A	J,44a;B	H,D;X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn10579(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),G;A	52a,J;C	88(J),F;A	44a,H;A	H,(G)(F*1);T$56,J;A	J,40a;B D,(f);A J,8a;P ·gcasmFwdFn10576(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),H;A	52a,M;C	704(M),N;A$4096,(H)(N*1);C	24(M),N;A$0,(H)(N*1);C	52(M),N;A	40a,S;A	S,(H)(N*1);B	·_consts+488(SB),N;l	N,H;E(H),H;B	64(D),N;k	N,H;AB	a6;B	56(D),N;AE$4,H;B(H)(N*1),S;B	8(H)(N*1),F;B	Ty2(SB),J;k	S,J;Q	a5;B(F),G;A$4096,J;r$-16;P	G;r$16
B	m+0(FP),G
I	40(G),$0;Q	a1;B	32(G),H;A	52a,M;C	700(M),N;A	D,(H)(N*1)
A	l0+8(FP),J
C	864(J),N;A(N)(H*1),N;T$164,N;l	N,H;E(H),H;B	64(G),N;k	N,H;AB	a4;B	56(G),N;AE$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty2(SB),H;k	D,H;Q	a3;B(F),H;B	G,D;r$-16;P	H;r$16
B	m+0(FP),G
I	40(G),$0;Y	a2;a1:X	D,D
A D,r0+16(FP)
d
a2:B	32(G),F;A	52a,J;A	J,J;A	D,(F)(J*1);T$32,80(G);A	48a,D
A D,r0+16(FP)
d
a3:B	H,J;B	Ty3(SB),G;P	Tsig(SB);a4:P	Tbnd(SB);a5:B	S,D;B	Ty3(SB),G;P	Tsig(SB);a6:P	Tbnd(SB);a7:B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	S,D;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	M,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:AT	D,D;R	ad

TEXT ·Fn10662(SB),$48-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,S;t	N,H;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:B	32(D),H;C-32(S),N;A	N,80(D);B	·_consts+464(SB),N;B	·_consts+496(SB),S;l	H,S;E(S),S;B	64(D),L;A(N)(H*1),H;k	L,S;AB	a9;B	56(D),N;AE$4,S;B(S)(N*1),L;B	8(S)(N*1),F;B	Ty4(SB),N;k	L,N;Q	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,N;u$2,H;T$20,H;j$-8,H;A	H,28a;B(F),S;C(H)(N*4),G;C	72(G),G;A	J,M;A$1,J;P	S
B	m+0(FP),H
I	40(H),$0;Q	a1;K	D,D;Y	a3;B	32(H),M;C	12(D),N
A	l0+8(FP),S
y	R9B,(M)(N*1);A	28a,N;C(N)(D*1),L;C(N)(D*1),U;C	26(U),U;A	U,U;y	R9B,(M)(U*1);C	8(D),S;A	L,(M)(S*1);B	·_consts+504(SB),L;l	L,M;E(M),M;B	64(H),L;k	L,M;AB	a7;B	56(H),L;AE$4,M;B(M)(L*1),U;B	8(M)(L*1),F;B	Ty1(SB),J;k	U,J;Q	a6;A	D,32a;A	S,36a;B(F),G;B	H,D;P	G
B	m+0(FP),G
I	40(G),$0;Q	a1;B	32(G),H;C	32(D),N;B(N)(H*1),N;A	32a,J;A	28a,S;C(S)(J*1),L;C	60(L),L;A	L,L;B	N,(H)(L*1);C	24(D),N;B(N)(H*1),N;C(S)(J*1),L;C	52(L),L;A	L,L;B	N,(H)(L*1);C	16(D),N;B(N)(H*1),N;C(S)(J*1),L;C	44(L),L;A	L,L;B	N,(H)(L*1);C	8(D),N;B(N)(H*1),N;C(S)(J*1),L;C	36(L),L;A	L,L;B	N,(H)(L*1);A	D,N;B(N)(H*1),N;C(S)(J*1),S;C	28(S),S;A	S,S;B	N,(H)(S*1);A	36a,N;A(N)(H*1),N;T$28,N;l	N,H;E(H),H;B	64(G),N;k	N,H;AB	a5;B	56(G),N;AE$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty5(SB),H;k	D,H;Q	a4;B(F),H;B	G,D
A	l1+12(FP),G
A	l2+16(FP),M
P	H
B	m+0(FP),H
I	40(H),$0;Y	a2;a1:X	D,D
A D,r0+24(FP)
d
a2:A	32a,D;a3:T$32,80(H)
A D,r0+24(FP)
d
a4:B	H,J;B	Ty3(SB),G;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	U,D;B	Ty3(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	L,D;B	N,J;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:AT	D,D;R	aa

TEXT ·Fn11011(SB),$104-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;B	F,88a;A	80(D),J;A	J,72a;C-4304(J),F;A	F,76a;A	F,80(D);T$-144,J;A	J,84a;X	G,G;A$144,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB);A	76a,H;A	H,F
A	l0+8(FP),N
B	88a,S;A	N,(S)(F*1);A	72a,J;C-4300(J),F;A$47,(S)(F*1);C-4296(J),F
A	l1+12(FP),N
A	N,(S)(F*1);T$-4240,J;A	J,80a
B	m+0(FP),D
A$4096,G;A$8607028,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11088(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a2;A	80a,J;A	84a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14104(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a2;K	D,D;Y	a0;A	72a,N;R	a4;a0:B	32(F),H;B	·_consts+512(SB),M;A	72a,N;C(M)(N*1),M;C-4304(M),M;A	M,M;A(H)(M*1),H;j$61440,H;I	H,$32768;Q	a4;B	F,D;A	80a,J;A$8685424,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37934(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a2;A	72a,J;T$-4280,J;A	J,84a;A	D,G;A	80a,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13760(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),F;A	72a,S;C-4280(S),L;A(F)(L*1),L;K	L,L;Y	a1;B	·_consts+520(SB),S;y$0,(F)(S*1);B	·_consts+528(SB),S;A$0,(F)(S*1);A	84a,J;A$1,G;X	M,M;A$8505,H
A	l2+16(FP),N
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn13390(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;Q	a2;a1:A	84a,J;B D,(f);A J,8a;P ·gcasmFwdFn13768(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
d
a3:B	G,F;A	72a,N;a4:A	N,80(F)
d

TEXT ·Fn11022(SB),$88-12
O
B m+0(FP),D
B	32(D),F;B	·_consts+536(SB),H;A(H)(F*1),H;K	H,H;Q	a7
B	D,m+0(FP)
B	·_consts+544(SB),H;A(H)(F*1),J;K	J,J;Y	a1;C	16(J),H;A(H)(F*1),G;I	G,$2;AF	a0;C(G)(J*1),H;C	19(H),H;A	H,H;V(H)(F*1),F;I	F,$47;Q	a6;T$20,J;AH	G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11472(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;B	32(F),G;R	a8;a0:K	G,G;Y	a1;C	20(J),H;A	H,H;V(H)(F*1),F;I	F,$47;Q	a6;a1:B D,(f);P ·gcasmFwdFn37763(SB)
B	m+0(FP),D
A$9229386,J;A$61,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,$9229386;Y	a5;B	·_consts+552(SB),H;C(H)(D*1),H;C-9229386(H),H;A	H,H;V(H)(F*1),H;K	H,H;Q	a4;B	·_consts+560(SB),H;A(H)(F*1),H;K	H,H;Y	a3;A	H,N;A(N)(F*1),N;K	N,N;Y	a2;A	D,60a;C-9229386(D),M;A	M,72a;C	4(H),F;R	ae;a2:X	D,D;R	aa;a3:X	D,D;R	aa;a4:X	D,D;R	aa;a5:X	D,D;R	aa;a6:T$20,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11472(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;B	32(F),G;R	a8;a7:A	H,D
A D,r0+8(FP)
d
a8:l	·_consts+536(SB),G;A	D,(G);A	D,H;R	a7;a9:X	D,D
A D,r0+8(FP)
d
aa:K	D,D;Y	ab;A	D,H;V(F)(H*1),F;K	F,F;Q	ac;ab:B	G,D;A$8690538,J;B D,(f);A J,8a;P ·gcasmFwdFn11471(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a9;B	32(G),G;R	a8;ac:A	D,76a;A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	76a,J;C(J)(D*1),G;C-1(G),G;A	G,G
B	m+0(FP),F
l	32(F),G;V(G),G;I	G,$47;AY	CL;V	CL,G;t	G,D;A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11472(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a9;B	32(G),G;R	a8;ad:C	4(S),H;B	F,G;A	72a,M;A	L,N;A	H,F;ae:A	N,68a;A	F,64a;B	G,D;A$9229386,J;A	N,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn38000(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Q	af;A	60a,N;A	68a,S;C(S)(N*1),L;C-9229386(L),L;A	L,L;V(L)(H*1),L;I	L,$61;Q	ag;R	ah;af:A	60a,N;ag:A	64a,S;A	S,L;A(L)(H*1),L;K	L,L;Q	ad;R	ai;ah:C(S)(N*1),D;C-9229385(D),D;B	F,G;B	H,F;R	aa;ai:B	F,G;B	H,F;X	D,D;R	aa

TEXT ·Fn11163(SB),$112-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),N;A	N,84a;C-272(N),S;A	S,80(D);C	4(J),L;A(L)(F*1),L;C	4(L),U;A(U)(F*1),U;K	U,U;Aa	a1
A	J,l0+8(FP)
A	M,l2+16(FP)
A	S,100a;A	U,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14037(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),H;K	D,D;AI	a2;B	·_consts+304(SB),N;A(N)(H*1),J;I	J,$6;Q	a0;X	D,D;R	a5;a0:I	J,$27;Y	a5
A	l0+8(FP),N
C	101(N),S;V(H)(S*1),S;AA$0,S;AF	a2;A	D,96a;A	J,88a;A	84a,G;T$-256,G;B	F,D;A$256,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn10949(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),U;A	84a,W;C-264(W),Z;A	D,(U)(Z*1);T$-268,W;A	88a,Z;A	Z,(U)(W*1);A	100a,L;A	L,W
A	l2+16(FP),Z
A	Z,(U)(W*1);B	F,D
A	l0+8(FP),J
X	G,G;A$8,M;A	G,H;A$4,N;A$8619279,S;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;P ·gcasmFwdFn11193(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),H;B	D,F;A	96a,D;R	a2;a1:A	L,N;A(N)(F*1),H;A	G,J;A$1,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),H;a2:l	·_consts+568(SB),H;V(H),H;I	H,$1;Q	a5;A	D,92a;B	F,D;X	J,J;A	J,G;A	G,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn8856(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:X	D,D
A D,r0+24(FP)
d
a4:A	92a,D;a5:A	84a,G;A	G,80(F)
A D,r0+24(FP)
d

TEXT ·Fn11220(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;K	G,G;Q	a0;C	128(J),H;A(H)(F*1),H;C	136(J),N;B(N)(F*1),N;C	144(J),S;B(S)(F*1),S;T	N,H;Au	N,S;R	a1;a0:C	16(G),N;A(N)(F*1),S;C	20(G),H;a1:C	100(J),N;A(N)(F*1),F;AA$2,F;AF	a3;AA$3,F;z	a2;A	H,J;A$13,G;A	S,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D
A D,r0+16(FP)
d
a2:A	H,J;A$10,G;A	S,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D
A D,r0+16(FP)
d
a3:
B	D,m+0(FP)
A	N,76a;A	F,64a;A	S,68a;A	H,72a;A	H,J;A$13,G;A	S,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D;A	D,60a
B	m+0(FP),D
A	72a,J;A$10,G;A	68a,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D
B	m+0(FP),F
B	32(F),F;A	60a,H;K	H,H;Y	a4;C	1(H),G;I	D,G;Q	a5;a4:K	D,D;Q	a6;X	D,D
A D,r0+16(FP)
d
a5:I	D,H;A$0,G;Az	D,G;K	G,G;Y	a7;a6:A	64a,G;j$-5,G;A	76a,J;A	G,(F)(J*1)
A D,r0+16(FP)
d
a7:A	64a,G;j$-13,G;AD$8,G;A	76a,J;A	G,(F)(J*1);A	H,D
A D,r0+16(FP)
d

TEXT ·Fn11232(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,56a;T$-16,G;A	G,68a;A	G,80(D);B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	a0
A	l0+8(FP),J
A	J,H;A	D,M;R	a7;a0:B	·_consts+576(SB),H;l	F,H;E(H),H;B	64(G),N;k	N,H;AB	a5;B	56(G),N;AE$4,H;B(N)(H*1),S;B	8(N)(H*1),F;B	Ty4(SB),J;k	S,J;Q	a4;B(F),H
A	l0+8(FP),J
A$1,M;A	D,N;B	G,D;A	N,G;r$-32;P	H;r$32
B	m+0(FP),H
I	40(H),$0;Q	a1;A	D,64a;B	32(H),F;A	56a,N;T$-8,N;A$13,(F)(N*1);A	68a,M;A	M,N
A	l1+12(FP),S
A	S,(F)(N*1);A$28087856,J;A	D,G;B	H,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13284(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:X	D,D
A D,r0+16(FP)
d
a2:B	32(F),G;A	64a,J;C	4(J),H;V(H)(G*1),H;K	D,D;A$-1,M;A$0,N;s	N,M;AA$6,H;AF	a3;A	J,H;A(G)(H*1),N;C-1(N),S;A	S,(G)(H*1);I	N,$1;Q	a3;A	M,60a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),F
A	60a,M;a3:A	56a,G;A	G,80(F);A	M,D
A D,r0+16(FP)
d
a4:B	S,D;B	Ty3(SB),G;P	Tsig(SB);a5:P	Tbnd(SB);a6:AH	D;w	J;a7:A	J,N;V(N)(F*1),N;C-48(N),S;A	N,L;AD$32,N;T$-97,N;I	S,$10;Av	R9B;V	R9B,S;I	N,$26;Av	R8B;V	R8B,N;AD	N,S;K	S,S;Q	a8;C-43(L),N;I	N,$3;AO	a9;I	L,$44;Y	a9;a8:I	D,$1;Q	a6;R	aa;a9:B	G,F;A$-1,M;R	a3;aa:A	M,D;R	a0

TEXT ·Fn11349(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),M;A	M,60a;T$-16,M;A	M,80(D);A	M,H;A	G,(F)(H*1);B	·_consts+584(SB),H;A(H)(F*1),J;A	J,64a;A$8391047,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a0;B	32(D),F
A	l0+8(FP),J
C	44(J),N;A(N)(F*1),S;C	60(J),L;A(L)(F*1),U;A	U,W;AS	U;I	S,U;Y	a1;A	N,76a;A	L,72a
A	l2+16(FP),Z
X	G,G;A$1,H;R	a3;a0:
d
a1:A$9720376,J;A$2,G;A$1,M;A	64a,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a0;A	60a,D;A	D,80(F)
d
a2:A	U,G;a3:A	G,M;q$3,G;j$536870904,G;C(G)(Z*1),U;A	U,U;B(F)(U*1),U;A	M,c;BTQ	c,U;z	a5;A	M,68a;K	H,H;Q	a4;A$9716809,J;A$2,G;A$1,M;A	64a,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a0
A	l0+8(FP),J
A	68a,M;a4:A$8,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11341(SB)
B	m+0(FP),D
I	40(D),$0;Q	a0;B	32(D),F;A	72a,N;A(N)(F*1),W;A	76a,L;A(L)(F*1),S
A	l0+8(FP),J
A	68a,M;A	L,N;A	72a,L
A	l2+16(FP),Z
X	H,H;a5:C	1(M),U;C(S)(W*1),c;I	U,c;AF	a2;R	a1

TEXT ·Fn11377(SB),$48-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	25(G),H;V(H)(F*1),H;I	H,$8;Q	a0;C	24(G),D;y$49,(F)(D*1);C	26(G),D;Ac$0,(F)(D*1);C	8(G),D;B$-1,(F)(D*1);A$16,D;X	J,J;R	a3;a0:K$6,H;Y	a1;C	24(G),D;y$70,(F)(D*1);C	26(G),D;Ac$0,(F)(D*1);C	8(G),D;B$-1,(F)(D*1);A$16,D;X	J,J;R	a3;a1:C	124(J),H;A(H)(F*1),M;C	4(G),N;A(N)(F*1),S;u$4,S;C(S)(M*1),L;C	9(L),L;A	L,L;V(L)(F*1),L;T	M,S;K	L,L;Y	a2;A	S,S;A(F)(S*1),L;A(L)(F*1),U;C-1(U),W;A	W,(F)(L*1);I	U,$1;Q	a2
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,36a;A	N,32a;A(S)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;B	32(G),F;A	36a,D;A(D)(F*1),M
A	l1+12(FP),G
A	32a,N;a2:A(F)(N*1),D;u$4,D;C(M)(D*1),D;C	8(D),D;A	D,D;A$1,(F)(D*1);C	24(G),D;A$0,(F)(D*1);B$-1,(F)(N*1);A$12,D;A$-1,J;a3:T	G,D;A	D,D;A	J,(F)(D*1)
d
a4:
d

TEXT ·Fn11434(SB),$56-12
O
B m+0(FP),D
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+592(SB),M;A(M)(H*1),J;A	J,M;A(H)(M*1),M;K	M,M;Y	a1;C	216(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),J;k	N,J;Q	a8;B(F),G;A$8,J;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Q	a4;A	D,F;B	G,D;R	a6;a1:C	8(J),F;A(F)(H*1),M;T$8,M;A	M,(H)(F*1);C	12(J),F;A(F)(H*1),N;C	20(J),S;I	N,M;Ah	N,M;A	M,(H)(F*1);A(S)(H*1),F;K	F,F;Y	a3;A	F,G;A(H)(G*1),G;K	G,G;Y	a2;C	16(J),M;C	4(F),N;C	4(F),L;X(H)(N*1),L;X(H)(M*1),L;A	L,M;Ag$16,L;X	M,L;j$-16711936,L;q$8,L;Ag$24,M;X	M,L;I	G,L;Y	a2;A$9034478,J;B D,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;P Hp16(SB);R	a7;a2:A	G,(H)(S*1);R	a6;a3:X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11424(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+8(FP)
d
a5:A	D,G;B	F,D;A	G,F;a6:T$32,80(D);A	F,D
A D,r0+8(FP)
d
a7:R	a7;a8:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn11435(SB),$56-12
O
B m+0(FP),D
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+592(SB),M;A(M)(H*1),J;A	J,M;A(H)(M*1),M;K	M,M;Y	a1;C	216(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),J;k	N,J;Q	a8;B(F),G;A$16,J;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Q	a4;A	D,F;B	G,D;R	a6;a1:C	8(J),F;A(F)(H*1),M;T$16,M;A	M,(H)(F*1);C	12(J),F;A(H)(F*1),N;C	24(J),S;I	N,M;Ah	N,M;A	M,(H)(F*1);A(S)(H*1),F;K	F,F;Y	a3;A	F,G;A(H)(G*1),G;K	G,G;Y	a2;C	16(J),M;C	12(F),N;C	12(F),L;X(H)(N*1),L;X(H)(M*1),L;A	L,M;Ag$16,L;X	M,L;j$-16711936,L;q$8,L;Ag$24,M;X	M,L;I	G,L;Y	a2;A$9034478,J;B D,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;P Hp16(SB);R	a7;a2:A	G,(H)(S*1);R	a6;a3:A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11424(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+8(FP)
d
a5:A	D,G;B	F,D;A	G,F;a6:T$32,80(D);A	F,D
A D,r0+8(FP)
d
a7:R	a7;a8:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn11436(SB),$56-12
O
B m+0(FP),D
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+592(SB),M;A(M)(H*1),J;A	J,M;A(H)(M*1),M;K	M,M;Y	a1;C	216(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),J;k	N,J;Q	a8;B(F),G;A$24,J;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Q	a4;A	D,F;B	G,D;R	a6;a1:C	8(J),F;A(F)(H*1),M;T$24,M;A	M,(H)(F*1);C	12(J),F;A(F)(H*1),N;C	28(J),S;I	N,M;Ah	N,M;A	M,(H)(F*1);A(S)(H*1),F;K	F,F;Y	a3;A	F,G;A(H)(G*1),G;K	G,G;Y	a2;C	16(J),M;C	20(F),N;C	20(F),L;X(H)(N*1),L;X(H)(M*1),L;A	L,M;Ag$16,L;X	M,L;j$-16711936,L;q$8,L;Ag$24,M;X	M,L;I	G,L;Y	a2;A$9034478,J;B D,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;P Hp16(SB);R	a7;a2:A	G,(H)(S*1);R	a6;a3:A$2,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11424(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+8(FP)
d
a5:A	D,G;B	F,D;A	G,F;a6:T$32,80(D);A	F,D
A D,r0+8(FP)
d
a7:R	a7;a8:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn11437(SB),$56-12
O
B m+0(FP),D
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+592(SB),M;A(M)(H*1),J;A	J,M;A(H)(M*1),M;K	M,M;Y	a1;C	216(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),J;k	N,J;Q	a8;B(F),G;A$32,J;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Q	a4;A	D,F;B	G,D;R	a6;a1:C	8(J),F;A(F)(H*1),M;T$32,M;A	M,(H)(F*1);C	12(J),F;A(F)(H*1),N;C	32(J),S;I	N,M;Ah	N,M;A	M,(H)(F*1);A(S)(H*1),F;K	F,F;Y	a3;A	F,G;A(H)(G*1),G;K	G,G;Y	a2;C	16(J),M;C	28(F),N;C	28(F),L;X(H)(N*1),L;X(H)(M*1),L;A	L,M;Ag$16,L;X	M,L;j$-16711936,L;q$8,L;Ag$24,M;X	M,L;I	G,L;Y	a2;A$9034478,J;B D,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;P Hp16(SB);R	a7;a2:A	G,(H)(S*1);R	a6;a3:A$3,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11424(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+8(FP)
d
a5:A	D,G;B	F,D;A	G,F;a6:T$32,80(D);A	F,D
A D,r0+8(FP)
d
a7:R	a7;a8:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn11438(SB),$56-12
O
B m+0(FP),D
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+592(SB),M;A(M)(H*1),J;A	J,M;A(H)(M*1),M;K	M,M;Y	a1;C	216(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),J;k	N,J;Q	a8;B(F),G;A$40,J;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Q	a4;A	D,F;B	G,D;R	a6;a1:C	8(J),F;A(F)(H*1),M;T$40,M;A	M,(H)(F*1);C	12(J),F;A(F)(H*1),N;C	36(J),S;I	N,M;Ah	N,M;A	M,(H)(F*1);A(H)(S*1),F;K	F,F;Y	a3;A	F,G;A(H)(G*1),G;K	G,G;Y	a2;C	16(J),M;C	36(F),N;C	36(F),L;X(H)(N*1),L;X(H)(M*1),L;A	L,M;Ag$16,L;X	M,L;j$-16711936,L;q$8,L;Ag$24,M;X	M,L;I	G,L;Y	a2;A$9034478,J;B D,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;P Hp16(SB);R	a7;a2:A	G,(H)(S*1);R	a6;a3:A$4,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11424(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+8(FP)
d
a5:A	D,G;B	F,D;A	G,F;a6:T$32,80(D);A	F,D
A D,r0+8(FP)
d
a7:R	a7;a8:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn11439(SB),$56-12
O
B m+0(FP),D
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+592(SB),M;A(M)(H*1),J;A	J,M;A(H)(M*1),M;K	M,M;Y	a1;C	216(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),J;k	N,J;Q	a8;B(F),G;A$48,J;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Q	a4;A	D,F;B	G,D;R	a6;a1:C	8(J),F;A(F)(H*1),M;T$48,M;A	M,(H)(F*1);C	12(J),F;A(F)(H*1),N;C	40(J),S;I	N,M;Ah	N,M;A	M,(H)(F*1);A(S)(H*1),F;K	F,F;Y	a3;A	F,G;A(H)(G*1),G;K	G,G;Y	a2;C	16(J),M;C	44(F),N;C	44(F),L;X(H)(N*1),L;X(H)(M*1),L;A	L,M;Ag$16,L;X	M,L;j$-16711936,L;q$8,L;Ag$24,M;X	M,L;I	G,L;Y	a2;A$9034478,J;B D,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;P Hp16(SB);R	a7;a2:A	G,(H)(S*1);R	a6;a3:A$5,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11424(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+8(FP)
d
a5:A	D,G;B	F,D;A	G,F;a6:T$32,80(D);A	F,D
A D,r0+8(FP)
d
a7:R	a7;a8:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn11440(SB),$56-12
O
B m+0(FP),D
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+592(SB),M;A(M)(H*1),J;A	J,M;A(H)(M*1),M;K	M,M;Y	a1;C	216(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),J;k	N,J;Q	a8;B(F),G;A$56,J;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Q	a4;A	D,F;B	G,D;R	a6;a1:C	8(J),F;A(F)(H*1),M;T$56,M;A	M,(H)(F*1);C	12(J),F;A(F)(H*1),N;C	44(J),S;I	N,M;Ah	N,M;A	M,(H)(F*1);A(S)(H*1),F;K	F,F;Y	a3;A	F,G;A(H)(G*1),G;K	G,G;Y	a2;C	16(J),M;C	52(F),N;C	52(F),L;X(H)(N*1),L;X(H)(M*1),L;A	L,M;Ag$16,L;X	M,L;j$-16711936,L;q$8,L;Ag$24,M;X	M,L;I	G,L;Y	a2;A$9034478,J;B D,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;P Hp16(SB);R	a7;a2:A	G,(H)(S*1);R	a6;a3:A$6,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11424(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+8(FP)
d
a5:A	D,G;B	F,D;A	G,F;a6:T$32,80(D);A	F,D
A D,r0+8(FP)
d
a7:R	a7;a8:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn11441(SB),$56-12
O
B m+0(FP),D
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:
B	D,m+0(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+592(SB),M;A(M)(H*1),J;A	J,M;A(H)(M*1),M;K	M,M;Y	a1;C	216(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),J;k	N,J;Q	a8;B(F),G;A$64,J;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Q	a4;A	D,F;B	G,D;R	a6;a1:C	8(J),F;A(F)(H*1),M;T$64,M;A	M,(H)(F*1);C	12(J),F;A(F)(H*1),N;C	48(J),S;I	N,M;Ah	N,M;A	M,(H)(F*1);A(S)(H*1),F;K	F,F;Y	a3;A	F,G;A(H)(G*1),G;K	G,G;Y	a2;C	16(J),M;C	60(F),N;C	60(F),L;X(H)(N*1),L;X(H)(M*1),L;A	L,M;Ag$16,L;X	M,L;j$-16711936,L;q$8,L;Ag$24,M;X	M,L;I	G,L;Y	a2;A$9034478,J;B D,(f);A J,8a;P ·gcasmFwdFn11412(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;P Hp16(SB);R	a7;a2:A	G,(H)(S*1);R	a6;a3:A$7,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11424(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+8(FP)
d
a5:A	D,G;B	F,D;A	G,F;a6:T$32,80(D);A	F,D
A D,r0+8(FP)
d
a7:R	a7;a8:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn11528(SB),$72-24
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;C-16(M),H;A	H,80(D);C	8(J),N;V(F)(N*1),N;I	N,$4;Y	a9
B	D,m+0(FP)
A	M,56a;I	N,$6;Y	a4;I	N,$2;AO	a2;I	N,$1;Q	a1;A$8524692,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11522(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;K	D,D;Q	a0;B$9221120237041090560,D;B	D,X1;B	F,D;A	56a,M;R	aa;a0:B	F,D;A	56a,M;a1:Ay	X1,X1;R	aa;a2:I	N,$3;Q	a3;v	·gcf64_3ff0000000000000(SB),X1;R	aa;a3:B$9221120237041090560,G;B	G,X1;R	aa;a4:A	H,60a;A	J,N;A(F)(N*1),J;C-8(M),G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13703(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:Ay	X0,X0
v X0,r0+16(FP)
d
a6:B	32(F),G;I	D,$5;Y	a8;K	D,D;Y	a7;A	56a,D;C-8(D),J;B(J)(G*1),G;Ay	X1,X1;CVTSQ2SD	G,X1;A	D,M;B	F,D;R	aa;a7:B$9221120237041090560,D;B	D,X1;B	F,D;A	56a,M;R	aa;a8:A	60a,D;A	D,D;v(G)(D*1),X1;B	F,D;A	56a,M;R	aa;a9:A	J,G;B(G)(F*1),G;Ay	X1,X1;CVTSQ2SD	G,X1;aa:A	M,80(D);MOVUPS	X1,X0
v X0,r0+16(FP)
d

TEXT ·Fn11632(SB),$88-24
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	96(D),N;A	F,S;t	N,F;I	F,$65536;AI	a0;P Hp16(SB);R	a7;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	S,60a;B	32(D),G;C-16(S),F;A	F,52a;A	F,80(D);B	·_consts+600(SB),F;C-8(S),M;T$28,H;j$-8,H;A(F)(G*1),N;A	N,48a;A	J,(G)(F*1);A$1,(G)(M*1);A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a2;A	D,56a;B	32(G),N;C	16(D),S
A	l3+20(FP),M
A	M,(N)(S*1);C	8(D),S;B$0,(N)(S*1);A	D,S;B	S,64a;B$94489280513,L;B	L,(N)(S*1);K	M,M;Y	a1;B	N,72a;C	20(D),J;B	G,D
A	l2+16(FP),G
B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	56a,D
B	m+0(FP),G
A	l3+20(FP),M
B	72a,N;B	64a,S;a1:C(D)(M*1),L;C	20(L),L;A	L,L;y$0,(N)(L*1)
A	l1+12(FP),J
C	20(J),L;A(L)(N*1),L;T$24,L;l	L,N;E(N),N;B	64(G),L;k	L,N;AB	a6;B	56(G),L;AE$4,N;B(L)(N*1),U;B	8(L)(N*1),F;B	Ty6(SB),N;k	U,N;Q	a5;B(F),N;A	52a,M;X	H,H;A	D,S;B	G,D;A	S,G;r$-24;P	N;r$24
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),G;A	56a,J;C	4(J),F;V(G)(F*1),F;AA$6,F;AF	a4;B	64a,F;A(F)(G*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;Q	a4;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
d
a3:B	32(G),D;B	D,F;B	G,D;B	F,G;a4:l	·_consts+600(SB),G;A	48a,F;A	F,(G);A	60a,G;A	G,80(D)
d
a5:B	U,D;B	N,J;B	Ty3(SB),G;P	Tsig(SB);a6:P	Tbnd(SB);a7:R	a7

TEXT ·Fn11652(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;B	·_consts+608(SB),H;A(F)(H*1),H;C	4(H),M;A(M)(F*1),M;A	H,N;A(N)(F*1),S;A	M,L;t	S,M;I	M,$16;AF	a0;C	16(S),H;A	H,(F)(N*1);R	a1;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,44a;t	H,L;I	L,$32;A$32,G;CMOVLLS	G,L;A	L,40a;A	L,J;B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F;C	8(D),G;A	44a,J;A	J,(F)(G*1);B	·_consts+608(SB),G;A	D,(F)(G*1);C	4(D),G;A	40a,J;T	D,J;A	J,(F)(G*1);A	D,G;C	32(D),J;A	J,(F)(G*1);C	16(D),S
A	l1+12(FP),G
A	l0+8(FP),J
a1:C	8(S),H;A	G,(F)(H*1);C	2(S),H;Ac$0,(F)(H*1);A	S,H;Ac	J,(F)(H*1);K	G,G;Q	a2;A$28088592,G;R	a5;a2:A	G,J;n(F)(J*1),J;I	J,$64;Q	a3;T$20,G;R	a5;a3:I	J,$65;Q	a4;T$20,G;R	a5;a4:T$4,G;a5:A	G,G;A(F)(G*1),G;C	4(S),J;A	G,(F)(J*1);A	S,D
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn11766(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-32(M),H;A	H,80(D);C-8(M),N;A	N,60a;B$1024,(F)(N*1);C	28(J),N;A(N)(F*1),J;C-28(M),N;C-8(M),S;A	S,(F)(N*1);A	H,N;C-12(M),S;A	S,(F)(N*1);A$8784381,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;I	D,$-1;Y	a4;B	32(F),N;A	60a,S;B(S)(N*1),D;V	Popcnt(SB),L;K	L,L;Y	a0;X	L,L;POPCNTQ	D,L;R	a1;a0:B	N,72a;B	D,64a;B D,(f);P ·gcasmBitsOnesCount64(SB);B 8a,D
B	m+0(FP),F
B	72a,N;A	60a,S;B	D,L;B	64a,D;a1:k	L,$1;Q	a3;BSFQ	D,L;A$64,U;CMOVQEQ	U,L;l$-8,L;k	L,$6;AO	a3;C-1(L),U;I	U,$1;AB	a2;C-3(L),U;I	U,$2;AB	a3;I	L,$6;Y	a2;B	F,D;A$8192,J;A$9081688,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),F;B	·_consts+320(SB),N;A(F)(N*1),N;K	N,N;Q	a6;A	60a,S;B(S)(F*1),S;B	F,N;B	S,D
B	m+0(FP),F
a2:B	·_consts+616(SB),S;A(S)(N*1),S;K	S,S;Q	ab;B	·_consts+624(SB),S;A(N)(S*1),S;K	S,S;Q	a7;X	S,S;R	ab;a3:B	F,D;A$2,J;A$9315983,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;B	F,D;R	a6;a4:B	F,D;R	a6;a5:
d
a6:A	56a,G;A	G,80(D)
d
a7:C	12(S),L;A(L)(N*1),L;K	L,L;Y	a8;A	L,U;V(U)(N*1),U;I	U,$1;Q	a9;a8:T$32,S;A(S)(N*1),S;K	S,S;Q	a7;R	aa;a9:T$104,L;A(L)(N*1),S;R	ab;aa:X	S,S;ab:B	·_consts+632(SB),L;B(L)(N*1),L;k	L,$-1;Q	ac;B	·_consts+624(SB),L;A(N)(L*1),L;K	L,L;Q	ae;X	G,G;R	ad;ac:A	56a,U;T$-12,U;A(U)(N*1),H;B	D,J;A	S,G;A	L,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13865(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),G
A	l1+12(FP),J
T$8,J;A$3,(G)(J*1);B	F,D;R	a6;ad:A	G,L;R	ac;ae:C	12(L),U;A(U)(N*1),U;K	U,U;Y	af;A	U,W;V(W)(N*1),W;I	W,$1;Q	ag;af:T$32,L;A(L)(N*1),L;K	L,L;Q	ae;R	ak;ag:A	L,L;A(N)(L*1),L;K	L,L;Q	ah;T$68,U;A(U)(N*1),U;T$20,U;A(U)(N*1),L;R	ac;ah:B	·_consts+320(SB),U;A(N)(U*1),U;K	U,U;Y	ai;C	24(L),U;V(U)(N*1),U;I	U,$149;Q	ai;C	20(L),U;A(N)(U*1),U;K	U,U;Q	ai;B	·_consts+640(SB),U;A(U)(N*1),U;K	U,U;Q	aj;ai:T$20,L;A(N)(L*1),G;R	ad;aj:T$20,U;A(U)(N*1),L;R	ac;ak:X	G,G;R	ad

TEXT ·Fn11778(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;C-16(H),M;A	M,80(D);T$28,J;A(F)(J*1),J;K	J,J;Q	a5;B	·_consts+624(SB),J;A(J)(F*1),J;T$27,J;V(F)(J*1),F;AA$1,F;z	a3;A	M,56a;B D,(f);P ·gcasmFwdFn12010(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;A	D,60a;B	32(G),F;C	16(D),H;A(H)(F*1),H;A	52a,N;T$-12,N;C	20(D),S;A	S,(F)(N*1);A	56a,M;A	M,N;A	H,(F)(N*1);B	G,D;X	J,J;A$8409371,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;B	32(D),G;A	60a,J;C	4(J),F;A(F)(G*1),F;AA$6,F;z	a0;B	D,G;R	a6;a0:A	J,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Y	a1;B	D,G;R	a6;a1:AA$7,F;z	a2;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
R	a6;a2:B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Q	a7;R	a6;a3:
A	G,l1+12(FP)
B D,(f);P ·gcasmFwdFn12041(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;K	D,D;Q	a4;B	32(G),D
A	l1+12(FP),F
C	8(F),J;A$7,(D)(J*1);A	F,F;A$23707240,(D)(F*1);R	a6;a4:A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn13279(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;B	32(G),F
A	l1+12(FP),J
C	8(J),H;A$775,(F)(H*1);A	J,J;A	D,(F)(J*1);R	a6;a5:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Q	a7;a6:A	52a,D;A	D,80(G)
d
a7:
d

TEXT ·Fn11802(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
AQ	AL,(D);B D,(f);P ·gcasmFwdFn11446(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a1;A	D,24a;B	32(G),G;A	D,F
A	l0+8(FP),J
C	96(J),H;C	48(D),M;C	88(J),N;C	40(D),S;C	80(J),L;C	32(D),U;C	72(J),W;C	24(D),Z;C	64(J),c;A	c,44a;C	16(D),c;A	c,40a;C	56(J),c;A	c,36a;C	8(D),c;A	c,32a;C	52(J),c;T$4,D;T$48,J;A	J,28a;B(J)(G*1),J;B	J,(G)(F*1);B(H)(G*1),J;B	J,(G)(M*1);B(N)(G*1),J;B	J,(G)(S*1);B(L)(G*1),J;B	J,(G)(U*1);B(W)(G*1),J;B	J,(G)(Z*1);A	44a,J;B(J)(G*1),J;A	40a,H;B	J,(G)(H*1);A	36a,J;B(G)(J*1),J;A	32a,H;B	J,(G)(H*1);y$1,(G)(F*1);A(c)(G*1),F;A	F,J;j$30720,F;A	F,M;AD$786433,F;A	F,(G)(D*1);A	28a,F;V(G)(F*1),F;AA$26,J;SETCC	BL;V	BL,J;I	F,$1;AY	DL;V	DL,F;K	J,F;Q	a0;AD$67895297,M;A	M,(G)(D*1);a0:A	24a,D;C	60(D),F;A$0,(G)(F*1);A$0,(G)(S*1);C	56(D),F;A$8739,(G)(F*1);B	·_consts+648(SB),F;A(F)(G*1),F;C	12(D),J;A	F,(G)(J*1);B	·_consts+656(SB),F;A(F)(G*1),F;T$100,F;A(F)(G*1),F;A	F,(G)(H*1)
A D,r0+16(FP)
d
a1:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn11845(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
C	24(J),F;l	32(D),F;V(F),F;C-16(F),J;I	J,$105;AC	a1;I	J,$32;AC	a0;I	J,$5;AB	a4;C-22(F),J;I	J,$25;AB	a6;I	F,$48;Y	a4;R	a5;a0:I	J,$97;AP	a6;C-114(F),H;I	H,$1;AB	a4;I	J,$100;AI	a6;R	a5;a1:I	J,$122;AC	a2;I	J,$107;AP	a4;C-124(F),J;I	J,$13;AB	a6;I	F,$138;Y	a4;R	a5;a2:I	J,$132;AC	a3;I	J,$131;AP	a6;I	F,$148;Y	a4;R	a5;a3:I	J,$137;AP	a6;I	F,$154;Q	a5;a4:A$1,D;R	a7;a5:T$-180,F;I	F,$16;AO	a6;E	F,G;A$1,F;u	G,F;K$82433,F;Y	a6;A$1,D;R	a7;a6:X	D,D;a7:
A D,r0+16(FP)
d

TEXT ·Fn11977(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,76a;C-16(N),S;A	S,80(D);C	28(J),L;A(L)(F*1),L;K	L,L;Q	a1
A	G,l1+12(FP)
C	16(J),L;A(L)(F*1),L;C	16(L),U;A(U)(F*1),U;B	·_consts+664(SB),W;A(W)(F*1),W;I	W,U;Y	a4;C	16(W),Z;V(Z)(F*1),Z;AA$0,Z;z	a7;C	312(U),Z;A(Z)(F*1),Z;K	Z,Z;Y	a0;T$328,U;A(U)(F*1),U;AH	Z;R	ac;a0:X	Z,Z;R	a8;a1:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
d
a3:A	76a,D;A	D,80(G)
d
a4:B	·_consts+656(SB),U;A(F)(U*1),U;A(U)(F*1),M;A	W,J;A	L,G;X	H,H;A	S,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11639(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a2;B	32(F),G;C	8(D),H;V(H)(G*1),H;I	H,$6;Q	a5;A	D,D;A(D)(G*1),D;C	4(D),J;V(J)(G*1),J;AA$6,J;AF	a6;A	D,J;w(G)(J*1);R	a6;a5:A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn13655(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a2;B	32(G),F;B	F,J;B	G,F;B	J,G;a6:
A	l1+12(FP),J
A	J,H;A	D,(G)(H*1);T$4,D;A(G)(D*1),D;T$8,J;K$64,D;A$262,D;A$6,H;s	H,D;A	D,(G)(J*1);B	F,G;R	a3;a7:T$8,U;A(U)(F*1),U;I	U,W;AY	R13B;V	R13B,Z;Y	a8;K	U,U;Q	a7;a8:AA$0,Z;z	a9;A$28091028,J;R	aa;a9:A$28091152,J;aa:A	J,U;A(U)(F*1),W;R	a4;ab:T$4,U;AH	Z;ac:A	U,c;A(c)(F*1),c;I	c,W;AY	R15B;V	R15B,c;Y	ad;K	Z,Z;Q	ab;A	c,Z;R	a8;ad:A	c,Z;R	a8

TEXT ·Fn11979(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,76a;C-16(N),S;A	S,80(D);C	28(J),L;A(L)(F*1),L;K	L,L;Q	a1
A	G,l1+12(FP)
C	16(J),L;A(L)(F*1),L;C	16(L),U;A(U)(F*1),U;B	·_consts+664(SB),W;A(W)(F*1),W;I	W,U;Y	a4;C	16(W),Z;V(Z)(F*1),Z;AA$0,Z;z	a7;C	312(U),Z;A(Z)(F*1),Z;K	Z,Z;Y	a0;T$328,U;A(U)(F*1),U;AH	Z;R	ac;a0:X	Z,Z;R	a8;a1:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:
d
a3:A	76a,D;A	D,80(G)
d
a4:B	·_consts+656(SB),U;A(U)(F*1),U;T$112,U;A(U)(F*1),M;A	W,J;A	L,G;X	H,H;A	S,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11639(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a2;B	32(F),G;C	8(D),H;V(H)(G*1),H;I	H,$6;Q	a5;A	D,D;A(D)(G*1),D;C	4(D),J;V(J)(G*1),J;AA$6,J;AF	a6;A	D,J;w(G)(J*1);R	a6;a5:A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn13655(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a2;B	32(G),F;B	F,J;B	G,F;B	J,G;a6:
A	l1+12(FP),J
A	J,H;A	D,(G)(H*1);T$4,D;A(G)(D*1),D;T$8,J;K$64,D;A$262,D;A$6,H;s	H,D;A	D,(G)(J*1);B	F,G;R	a3;a7:T$8,U;A(U)(F*1),U;I	U,W;AY	R13B;V	R13B,Z;Y	a8;K	U,U;Q	a7;a8:AA$0,Z;z	a9;A$28091028,J;R	aa;a9:A$28091152,J;aa:A	J,U;A(U)(F*1),W;R	a4;ab:T$4,U;AH	Z;ac:A	U,c;A(c)(F*1),c;I	c,W;AY	R15B;V	R15B,c;Y	ad;K	Z,Z;Q	ab;A	c,Z;R	a8;ad:A	c,Z;R	a8

TEXT ·Fn12070(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-32(M),H;A	H,64a;A	H,80(D);C	20(J),H;A(H)(F*1),H;C	24(J),N;A	N,68a;A(N)(F*1),G;T$-4,M;A	H,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn12068(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;I	D,$-1;Y	a5;B	32(F),H;A	68a,N;A(N)(H*1),N;A	N,S;V(H)(S*1),S
A	l0+8(FP),L
T$12,L;A(L)(H*1),L;T$4,N;A(N)(H*1),N;A	56a,U;C-28(U),W;A	N,(H)(W*1);C-24(U),N
A	l1+12(FP),W
A	W,(H)(N*1);C-4(U),N;A(N)(H*1),N;A	N,60a;T$-20,U;A	N,(H)(U*1);A	64a,M;A	M,N;K$64,L;A$8494914,L;A$8907121,U;s	U,L;A	L,(H)(N*1);I	S,$1;A$16384,J;A$8192,H;Am	H,J;B	F,D;A$9198544,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	60a,J;C	4(J),F;A(F)(G*1),F;AA$6,F;z	a0;B	D,F;R	a5;a0:A	J,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Y	a1;B	D,F;R	a5;a1:AA$7,F;z	a2;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),F
R	a5;a2:B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
d
a4:B	G,F;a5:A	56a,D;A	D,80(F)
d

TEXT ·Fn12097(SB),$56-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;A(H)(F*1),J;AA$0,J;z	a1
B	D,m+0(FP)
B	H,40a;A	J,M;j$-2,M;A(M)(F*1),N;j$-2,J;I	N,$1;Y	a0;C	8(J),S;K	N,N;Q	a5;R	a3;a0:B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Q	a2;B	32(G),D;B	40a,G;A$0,(D)(G*1)
d
a1:A$0,(F)(H*1)
d
a2:
d
a3:C-1(N),G;A	G,(F)(M*1);C(J)(N*4),M;C	4(M),M;A	M,M;A(M)(F*1),M;A	S,S;A	M,(F)(S*1);I	G,$4;AF	a4;A	G,M;u$2,M;C	4(J),S;A(S)(F*1),L;I	L,M;Q	a4;C(N)(N*1),H;C-2(H),H;A	H,(F)(S*1);u$3,G;T$8,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a2;B	32(F),G;AD$1,D;B	40a,F;A	D,(G)(F*1);a4:
d
a5:A	S,L;A(L)(F*1),L;I	L,G;Y	a3;T$4,S;C(J)(N*4),L;C	8(L),L;I	L,S;AO	a5;R	a3

TEXT ·Fn12383(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,S;A	G,(F)(S*1);C	4(G),L;A(L)(F*1),U;C(U)(J*1),W;C	8(W),W;A	W,W;V(W)(F*1),W;T	J,U;I	W,$12;Q	a0;A	U,W;A(W)(F*1),U;a0:B	S,72a;A	L,68a;C	8(G),W;A	W,64a;C	32(G),Z;A(Z)(F*1),Z;C(Z)(J*1),c;C	8(c),c;A	c,c;V(c)(F*1),H;A(W)(F*1),M;T	J,Z;K	H,H;Q	a1;A$1,(F)(c*1);a1:
B	D,m+0(FP)
A	J,l0+8(FP)
C(M)(J*1),F;A	Z,M;A	G,H;A	J,N;A	U,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12382(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	68a,F;A(F)(G*1),F
A	l0+8(FP),H
C(F)(H*1),M;C	9(M),M;A	M,M;V(M)(G*1),M;T	H,F;K	M,M;Y	a2;A	F,F;A(F)(G*1),M;A(M)(G*1),N;C-1(N),S;A	S,(G)(M*1);I	N,$1;Q	a2;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G
A	l0+8(FP),H
a2:A	64a,F;A(G)(F*1),F;C(F)(H*1),M;C	9(M),M;A	M,M;V(G)(M*1),M;T	H,F;K	M,M;Y	a5;A	F,F;A(G)(F*1),H;A(G)(H*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Q	a5;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:X	D,D
A D,r0+16(FP)
d
a4:B	32(G),G;a5:B	72a,F;A(G)(F*1),D;T$56,D
A D,r0+16(FP)
d

TEXT ·Fn12406(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	4(G),N;A(N)(F*1),N;A	J,S;B	S,72a;A	G,(F)(S*1);C(N)(J*1),L;C	8(L),L;A	L,L;V(L)(F*1),U;T	J,N;K	U,U;Y	a1;I	U,$10;Q	a0;A	N,N;A(N)(F*1),N;C	24(N),L;A(F)(L*1),F;C	8(N),L;K	F,F;Y	a2;A	L,52a;A	G,M;A	J,H;A	N,J;X	G,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13169(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G;A	52a,D;R	a5;a0:A	N,L;R	a2;a1:A	N,60a;B	L,64a;B D,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;B	64a,F;A$1,(G)(F*1);A	60a,L;a2:A	L,56a;A	L,J;B D,(f);A J,8a;P ·gcasmFwdFn13702(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:X	D,D
A D,r0+16(FP)
d
a4:B	32(G),G;A	56a,D;a5:
A	l1+12(FP),F
C	27(F),J;V(J)(G*1),J;K	J,J;Y	a6;A	D,J;A(G)(J*1),J;C	4(D),H;A(H)(G*1),H;T$12,F;A(F)(G*1),F
A	l0+8(FP),M
C(F)(M*1),N;C	8(D),S;A(S)(G*1),S;C(F)(M*1),L;C	8(L),L;A	L,L;A	S,(G)(L*1);C(M)(F*1),F;C	4(F),F;A	F,F;A	H,(G)(F*1);A	N,F;A	J,(G)(F*1);K$65280,S;Y	a6;A	J,F;w(G)(F*1);a6:B	72a,F;A(G)(F*1),D;T$28,D
A D,r0+16(FP)
d

TEXT ·Fn12412(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	4(G),N;A(N)(F*1),N;A	J,S;B	S,72a;A	G,(F)(S*1);C(N)(J*1),L;C	8(L),L;A	L,L;V(L)(F*1),U;T	J,N;K	U,U;Y	a1;I	U,$10;Q	a0;A	N,N;A(N)(F*1),N;C	24(N),L;A(F)(L*1),F;C	8(N),L;K	F,F;Y	a2;A	L,52a;A	G,M;A	J,H;A	N,J;X	G,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13169(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G;A	52a,D;R	a5;a0:A	N,L;R	a2;a1:A	N,60a;B	L,64a;B D,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;B	64a,F;A$1,(G)(F*1);A	60a,L;a2:A	L,56a;A	L,J;B D,(f);A J,8a;P ·gcasmFwdFn13704(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:X	D,D
A D,r0+16(FP)
d
a4:B	32(G),G;A	56a,D;a5:
A	l1+12(FP),F
C	27(F),J;V(J)(G*1),J;K	J,J;Y	a6;A	D,J;A(G)(J*1),J;C	4(D),H;A(H)(G*1),H;T$12,F;A(F)(G*1),F
A	l0+8(FP),M
C(F)(M*1),N;C	8(D),S;A(S)(G*1),S;C(F)(M*1),L;C	8(L),L;A	L,L;A	S,(G)(L*1);C(M)(F*1),F;C	4(F),F;A	F,F;A	H,(G)(F*1);A	N,F;A	J,(G)(F*1);K$65280,S;Y	a6;A	J,F;w(G)(F*1);a6:B	72a,F;A(G)(F*1),D;T$28,D
A D,r0+16(FP)
d

TEXT ·Fn1250(SB),$112-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,64a;C-16(F),N;B	32(D),S;A	N,80(D);K	G,G;Q	a0;X	J,J;A$2,G;A$9068725,M;A	J,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;B	F,D;X	G,G;R	a5;a0:
A	M,l2+16(FP)
A	N,80a;A	J,F;T$20,G;A(S)(F*1),F;A	F,60a;A	N,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn1296(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),F;A	80a,H;A	H,H;B	H,88a;B(F)(H*1),H;A	64a,G;C-8(G),N;B	H,(F)(N*1);T$-8,G;A	G,84a;A	60a,J
A	l2+16(FP),M
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn1298(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;A	D,68a;B	32(F),G;B	88a,H;A	D,(G)(H*1);B	F,D;A	84a,J;B D,(f);A J,8a;P ·gcasmFwdFn1293(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A	68a,J;K	J,J;Q	a1;X	G,G;R	a5;a1:B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,76a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;A	D,72a;B	32(G),F;C	16(D),H;A	76a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a2;B	F,96a;C	20(D),J;B	G,D;A	68a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	72a,D
B	m+0(FP),G
B	96a,F;A	76a,M;a2:C(D)(M*1),H;C	20(H),H;A	H,H;y$0,(F)(H*1);B	G,D;A	80a,J;B D,(f);A J,8a;P ·gcasmFwdFn1294(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:X	D,D
A D,r0+24(FP)
d
a4:B	G,D;A	72a,G;a5:A	64a,F;A	F,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn12556(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,S;t	N,H;I	H,$65536;AI	a0;P Hp16(SB);R	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;C-32(S),N;A	N,80(D);A	J,N;B	N,56a;A	G,(H)(N*1);C	8(G),S;A(S)(H*1),S;C(J)(S*1),L;C	8(L),L;A	L,L;V(L)(H*1),L;C(J)(S*1),U;K	L,L;Q	a1;A	J,G;A	S,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn12090(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),H;B	·_consts+672(SB),N;V(N)(H*1),L
A	l0+8(FP),J
B	56a,N;A$28089048,U;a1:V	R10B,S;I	S,$6;Q	a2;A	U,S;A(H)(S*1),S;X	G,G;R	a4;a2:A	U,J;B D,(f);A J,8a;P ·gcasmFwdFn13649(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),H;K	D,D;Q	a3;B	G,D;B	H,G;R	a5;a3:
A	l0+8(FP),J
B	56a,N;A	D,S;A	S,G
B	m+0(FP),D
a4:C	16(J),L;A(L)(H*1),J;C	20(J),L;A(L)(H*1),L;T$44,L;l	L,H;E(H),H;B	64(D),L;k	L,H;AB	a8;B	56(D),L;AE$4,H;B(L)(H*1),U;B	8(L)(H*1),F;B	Ty5(SB),H;k	U,H;Q	a7;A	G,52a;B(F),H;A	S,G;X	M,M;r$-24;P	H;r$24
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),G;A	52a,J;K	J,J;Y	a5;C	4(J),F;V(F)(G*1),F;AA$6,F;AF	a5;A	J,F;A(F)(G*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;Q	a5;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),H;B	G,D;B	H,G;a5:B	56a,F;A(G)(F*1),G;T$32,80(D);C	28(G),D
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d
a7:B	U,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:R	a9

TEXT ·Fn12597(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,S;B	S,72a;A	G,(F)(S*1);C	4(G),L;A	L,68a;A(L)(F*1),U;C(U)(J*1),W;C	8(W),W;A	W,W;V(W)(F*1),W;T	J,U;I	W,$12;Q	a0;A	U,W;A(W)(F*1),U;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C	8(G),S;A(S)(F*1),F;A$1,M;A	G,H;A	J,N;A	U,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12598(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),G;A	68a,F;A(F)(G*1),F
A	l0+8(FP),H
C(H)(F*1),M;C	9(M),M;A	M,M;V(M)(G*1),M;T	H,F;K	M,M;Y	a4;A	F,F;A(F)(G*1),J;A	J,F;A(F)(G*1),M;C-1(M),N;A	N,(G)(F*1);I	M,$1;Q	a4
A	l1+12(FP),F
T$12,F;A(F)(G*1),F;C(F)(H*1),M;C	8(M),M;A	M,M;V(M)(G*1),N;C(F)(H*1),S;I	N,$12;Q	a1;C(H)(F*1),F;C	4(F),F;A	F,F;A	S,H;A(H)(G*1),N;A	N,S;A(G)(S*1),S;C	4(N),L;A(L)(G*1),L;T$8,N;A(N)(G*1),N;A	N,(G)(M*1);A	L,(G)(F*1);A	S,(G)(H*1);K$65280,N;Y	a1;A	S,F;w(G)(F*1);a1:B D,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:B	32(G),G;a4:B	72a,F;A(G)(F*1),D;T$28,D
A D,r0+16(FP)
d

TEXT ·Fn12600(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,S;B	S,72a;A	G,(F)(S*1);C	4(G),L;A	L,68a;A(L)(F*1),U;C(U)(J*1),W;C	8(W),W;A	W,W;V(W)(F*1),W;T	J,U;I	W,$12;Q	a0;A	U,W;A(W)(F*1),U;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
X	M,M;A	G,H;A	J,N;A	U,J;A	M,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12598(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),G;A	68a,F;A(F)(G*1),F
A	l0+8(FP),H
C(H)(F*1),M;C	9(M),M;A	M,M;V(M)(G*1),M;T	H,F;K	M,M;Y	a4;A	F,F;A(G)(F*1),J;A	J,F;A(F)(G*1),M;C-1(M),N;A	N,(G)(F*1);I	M,$1;Q	a4
A	l1+12(FP),F
T$12,F;A(F)(G*1),F;C(F)(H*1),M;C	8(M),M;A	M,M;V(M)(G*1),N;C(F)(H*1),S;I	N,$12;Q	a1;C(H)(F*1),F;C	4(F),F;A	F,F;A	S,H;A(H)(G*1),N;A	N,S;A(G)(S*1),S;C	4(N),L;A(L)(G*1),L;T$8,N;A(N)(G*1),N;A	N,(G)(M*1);A	L,(G)(F*1);A	S,(G)(H*1);K$65280,N;Y	a1;A	S,F;w(G)(F*1);a1:B D,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:B	32(G),G;a4:B	72a,F;A(G)(F*1),D;T$28,D
A D,r0+16(FP)
d

TEXT ·Fn12618(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,S;B	S,72a;A	G,(F)(S*1);C	4(G),L;A	L,68a;A(L)(F*1),U;C(U)(J*1),W;C	8(W),W;A	W,W;V(W)(F*1),W;T	J,U;I	W,$12;Q	a0;A	U,W;A(W)(F*1),U;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C	8(G),S;A(S)(F*1),F;A$1,M;A	G,H;A	J,N;A	U,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12619(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),G;A	68a,F;A(F)(G*1),F
A	l0+8(FP),H
C(H)(F*1),M;C	9(M),M;A	M,M;V(M)(G*1),M;T	H,F;K	M,M;Y	a4;A	F,F;A(F)(G*1),J;A	J,F;A(F)(G*1),M;C-1(M),N;A	N,(G)(F*1);I	M,$1;Q	a4
A	l1+12(FP),F
T$12,F;A(F)(G*1),F;C(F)(H*1),M;C	8(M),M;A	M,M;V(M)(G*1),N;C(F)(H*1),S;I	N,$12;Q	a1;C(H)(F*1),F;C	4(F),F;A	F,F;A	S,H;A(H)(G*1),N;A	N,S;A(G)(S*1),S;C	4(N),L;A(L)(G*1),L;T$8,N;A(N)(G*1),N;A	N,(G)(M*1);A	L,(G)(F*1);A	S,(G)(H*1);K$65280,N;Y	a1;A	S,F;w(G)(F*1);a1:B D,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:B	32(G),G;a4:B	72a,F;A(G)(F*1),D;T$28,D
A D,r0+16(FP)
d

TEXT ·Fn12621(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,S;B	S,72a;A	G,(F)(S*1);C	4(G),L;A	L,68a;A(L)(F*1),U;C(U)(J*1),W;C	8(W),W;A	W,W;V(W)(F*1),W;T	J,U;I	W,$12;Q	a0;A	U,W;A(W)(F*1),U;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
X	M,M;A	G,H;A	J,N;A	U,J;A	M,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12619(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),G;A	68a,F;A(F)(G*1),F
A	l0+8(FP),H
C(H)(F*1),M;C	9(M),M;A	M,M;V(M)(G*1),M;T	H,F;K	M,M;Y	a4;A	F,F;A(G)(F*1),J;A	J,F;A(F)(G*1),M;C-1(M),N;A	N,(G)(F*1);I	M,$1;Q	a4
A	l1+12(FP),F
T$12,F;A(F)(G*1),F;C(F)(H*1),M;C	8(M),M;A	M,M;V(M)(G*1),N;C(F)(H*1),S;I	N,$12;Q	a1;C(H)(F*1),F;C	4(F),F;A	F,F;A	S,H;A(H)(G*1),N;A	N,S;A(G)(S*1),S;C	4(N),L;A(L)(G*1),L;T$8,N;A(N)(G*1),N;A	N,(G)(M*1);A	L,(G)(F*1);A	S,(G)(H*1);K$65280,N;Y	a1;A	S,F;w(G)(F*1);a1:B D,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:B	32(G),G;a4:B	72a,F;A(G)(F*1),D;T$28,D
A D,r0+16(FP)
d

TEXT ·Fn12699(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,S;B	S,72a;A	G,(F)(S*1);C	4(G),L;A	L,68a;A(L)(F*1),U;C(U)(J*1),W;C	8(W),W;A	W,W;V(W)(F*1),W;T	J,U;I	W,$12;Q	a0;A	U,W;A(W)(F*1),U;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C	8(G),S;A(S)(F*1),F;A$1,M;A	G,H;A	J,N;A	U,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12700(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),G;A	68a,F;A(F)(G*1),F
A	l0+8(FP),H
C(H)(F*1),M;C	9(M),M;A	M,M;V(M)(G*1),M;T	H,F;K	M,M;Y	a4;A	F,F;A(F)(G*1),J;A	J,F;A(F)(G*1),M;C-1(M),N;A	N,(G)(F*1);I	M,$1;Q	a4
A	l1+12(FP),F
T$12,F;A(F)(G*1),F;C(F)(H*1),M;C	8(M),M;A	M,M;V(M)(G*1),N;C(F)(H*1),S;I	N,$12;Q	a1;C(H)(F*1),F;C	4(F),F;A	F,F;A	S,H;A(H)(G*1),N;A	N,S;A(G)(S*1),S;C	4(N),L;A(L)(G*1),L;T$8,N;A(N)(G*1),N;A	N,(G)(M*1);A	L,(G)(F*1);A	S,(G)(H*1);K$65280,N;Y	a1;A	S,F;w(G)(F*1);a1:B D,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;Y	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:B	32(G),G;a4:B	72a,F;A(G)(F*1),D;T$28,D
A D,r0+16(FP)
d

TEXT ·Fn12752(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;A	G,(F)(H*1);C	8(J),H;C	4(G),M;A(M)(F*1),M;C(J)(M*1),N;C	8(N),N;A	N,N;B	N,48a;V(F)(N*1),S;A(H)(F*1),H;A	H,40a;T	J,M;A	M,44a;K	S,S;Y	a0;K	H,H;Y	a3;I	S,$10;Q	a1;A	M,M;A(F)(M*1),N;w(F)(N*1);A(M)(F*1),M;R	a2;a0:A$1,(F)(N*1);K	H,H;Y	a3;a1:B D,(f);P ·Fn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a4;B	32(G),F;A	D,H;B$111669149698,M;B	M,(F)(H*1);C	24(D),H;A$0,(F)(H*1);B	48a,H;A(H)(F*1),M;A$778,(F)(H*1);A	44a,H;A	H,H;B(F)(H*1),N;A	D,(F)(H*1);C	16(D),H;A	M,(F)(H*1);C	8(D),H;B	N,(F)(H*1)
A	l1+12(FP),G
A	l0+8(FP),J
A	40a,H;A	D,M
B	m+0(FP),D
a2:C	8(H),N;A$778,(F)(N*1);A	H,N;A	M,(F)(N*1);a3:A	H,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn12748(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4
A	l0+8(FP),J
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn12476(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+16(FP)
d
a5:
A D,r0+16(FP)
d

TEXT ·Fn12923(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;A	G,(F)(H*1);C	8(J),M;A(M)(F*1),M;C	204(M),N;V(N)(F*1),F;AA$1,F;z	a0;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn12917(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a1
A D,r0+16(FP)
d
a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
B	H,56a;A	M,52a;C	56(M),J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;A	52a,J;T$72,J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),H
C	12(H),N;A(N)(F*1),N;T$5,N;V(N)(F*1),N;AA$4,N;z	a3;A$8,J;A$8990232,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:X	D,D
A D,r0+16(FP)
d
a2:B	32(F),F
A	l0+8(FP),H
a3:
A	l1+12(FP),G
C	4(G),J;A(J)(F*1),J;C(J)(H*1),M;A	M,M;B(F)(M*1),M;C(J)(H*1),J;C	8(J),J;A	J,J;A(F)(J*1),J;A	52a,N;C	80(N),S;A$4,(F)(S*1);C	112(N),S;B(S)(F*1),L;INCQ	L;C	72(N),U;B	L,(F)(U*1);C	64(N),U;A	J,(F)(U*1);C	56(N),J;B	M,(F)(J*1);B	L,(F)(S*1);C	27(G),J;V(J)(F*1),J;K	J,J;Y	a4;C	12(G),J;A(J)(F*1),J;C(J)(H*1),M;T$104,N;A	M,(F)(N*1);C(J)(H*1),J;C	8(J),J;A	J,J;A$1,(F)(J*1);R	a5;a4:C	104(N),J;A$0,(F)(J*1);a5:B	56a,J;A	G,(F)(J*1);A$1,D
A D,r0+16(FP)
d

TEXT ·Fn12999(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,32a;C-16(H),M;A	M,80(D);A	J,N;B	N,48a;A	G,(F)(N*1);C	4(G),S;A(S)(F*1),S;T	J,S;R	a1;a0:A	S,L;A(F)(L*1),S;T$8,S;a1:C	8(S),L;V(L)(F*1),U;K	U,U;Y	a4;I	U,$8;Y	a2;I	U,$10;Y	a0;R	a5;a2:T$12,G;A(G)(F*1),G;T	J,G;A	S,J;A(F)(J*1),J;T$16,J;A(J)(F*1),J;T$4,J;A(F)(J*1),J;A	G,M;A	J,(F)(M*1);C	4(J),M;V(F)(M*1),M;AA$6,M;z	a3;A$6,J;R	ao;a3:A	J,J;w(F)(J*1);A$262,J;R	ao;a4:A	M,36a;A	S,40a;A	L,44a;B D,(f);A J,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),D
I	40(D),$0;Q	ap;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	32a,H;A	36a,M;B	48a,N;A	40a,S;A	44a,L;a5:V(F)(L*1),L;I	L,$10;Q	a6;A	S,U;A(F)(U*1),S;C	16(S),U;V(F)(U*1),L;T$8,S;a6:V	R10B,L;T$-2,L;E	L,L;k	L,$17;AO	am;AN ·Fn12999_jt308(SB),U;R(U)(L*8);g$0x0F;g$0x1F;g$0x80;AG$0x1E623960;g$0x0F;g$0x1F;g$0x80;AG$0xE19DC69F;R a7;g$0x0F;g$0x1F;g$0x80;AG$0x1E5C1599;g$0x0F;g$0x1F;g$0x80;AG$0xE1A3EA66;R a8;g$0x0F;g$0x1F;g$0x80;AG$0x1E6A8719;g$0x0F;g$0x1F;g$0x80;AG$0xE19578E6;R a9;g$0x0F;g$0x1F;g$0x80;AG$0x1E6A94B1;g$0x0F;g$0x1F;g$0x80;AG$0xE1956B4E;R aa;g$0x0F;g$0x1F;g$0x80;AG$0x1E6D99D6;g$0x0F;g$0x1F;g$0x80;AG$0xE1926629;R ab;g$0x0F;g$0x1F;g$0x80;AG$0x1E655D1B;g$0x0F;g$0x1F;g$0x80;AG$0xE19AA2E4;R ac;g$0x0F;g$0x1F;g$0x80;AG$0x1E679D24;g$0x0F;g$0x1F;g$0x80;AG$0xE19862DB;R ad;g$0x0F;g$0x1F;g$0x80;AG$0x05D76F91;g$0x0F;g$0x1F;g$0x80;AG$0xFA28906E;R ae;g$0x0F;g$0x1F;g$0x80;AG$0x05E2C5D5;g$0x0F;g$0x1F;g$0x80;AG$0xFA1D3A2A;R aj;g$0x0F;g$0x1F;g$0x80;AG$0x05D452A2;g$0x0F;g$0x1F;g$0x80;AG$0xFA2BAD5D;R af;g$0x0F;g$0x1F;g$0x80;AG$0x05D4603A;g$0x0F;g$0x1F;g$0x80;AG$0xFA2B9FC5;R ag;g$0x0F;g$0x1F;g$0x80;AG$0x05D13C7F;g$0x0F;g$0x1F;g$0x80;AG$0xFA2EC380;R ah;g$0x0F;g$0x1F;g$0x80;AG$0x05CEFFDC;g$0x0F;g$0x1F;g$0x80;AG$0xFA310023;R ai;g$0x0F;g$0x1F;g$0x80;AG$0x05DFA8E6;g$0x0F;g$0x1F;g$0x80;AG$0xFA205719;R ak;g$0x0F;g$0x1F;g$0x80;AG$0x05DFB67E;g$0x0F;g$0x1F;g$0x80;AG$0xFA204981;R al;a7:A$8905609,S;R	an;a8:A$8879606,S;R	an;a9:A$8482294,S;R	an;aa:A$8524692,S;R	an;ab:A$8850815,S;R	an;ac:A$8423666,S;R	an;ad:A	S,S;A(S)(F*1),S;T$16,S;A(F)(S*1),S;T$4,S;A(F)(S*1),S;T$20,S;R	an;ae:A$8987399,S;R	an;af:A$8952984,S;R	an;ag:A$8952703,S;R	an;ah:A$9017202,S;R	an;ai:A$9023364,S;R	an;aj:P Hp16(SB);R	aq;ak:A$8787396,S;R	an;al:A$8524527,S;R	an;am:A$8793884,S;an:A	M,H;A	S,(F)(H*1);A$8753820,J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13878(SB)
B	m+0(FP),F
I	40(F),$0;Q	ap;B	32(F),J
A	l1+12(FP),H
T$12,H;A(H)(J*1),H
A	l0+8(FP),M
C(H)(M*1),G;B	F,D;A	32a,H;B	48a,N;B	J,F;X	J,J;ao:T$8,G;A	J,(F)(G*1);A(F)(N*1),G;A	H,80(D);C	28(G),D
A D,r0+16(FP)
d
ap:X	D,D
A D,r0+16(FP)
d
aq:R	aq

TEXT ·Fn13172(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	12(G),H;A(H)(F*1),H;C-1(J),N;C(M)(H*1),S;I	N,$2;AP	a1;I	J,$4;Q	a0;P Hp16(SB);R	a8;a0:I	J,$5;Q	a3;C(H)(M*1),H;C	8(H),H;A	H,H;A$0,(F)(H*1);X	J,J;A$8573994,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6
d
a1:I	N,$1;AB	a5;I	J,$3;Q	a3;C	24(M),D;V(F)(D*1),D;I	D,$8;Y	a2;C(H)(M*1),D;C	8(D),D;A	D,D;A$1,(F)(D*1)
d
a2:C	16(M),D;A(F)(D*1),D;C(H)(M*1),G;C	8(G),G;A	G,G;A$776,(F)(G*1);A	S,G;A	D,(F)(G*1);A	D,D;w(F)(D*1)
d
a3:C	24(M),N;V(F)(N*1),N;I	N,$8;Y	a4;C(H)(M*1),H;C	8(H),H;A	H,H;A$1,(F)(H*1);A$2,J;A$8574036,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6
d
a4:C	16(M),D;A(F)(D*1),D;C(H)(M*1),G;C	8(G),G;A	G,G;A$776,(F)(G*1);A	S,G;A	D,(F)(G*1);A	D,D;w(F)(D*1)
d
a5:C(H)(M*1),H;C	8(H),H;A	H,H;A$0,(F)(H*1);X	J,J;A$8574013,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
d
a7:
d
a8:R	a8

TEXT ·Fn13237(SB),$104-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,80a;C-16(H),M;A	M,80(D);C	28(J),N;A(F)(N*1),N;K	N,N;Y	a0;B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;R	a5;a0:
A	G,l1+12(FP)
A	M,84a;C	16(J),G;A(G)(F*1),G;A	G,76a;B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),F
A	l1+12(FP),L
C	8(L),U;A$775,(F)(U*1);A	L,L;A	D,(F)(L*1);A	76a,U;T$200,U;A(U)(F*1),U;C	12(U),W;A(W)(F*1),W;K	W,W;Q	a2;C	8(U),H;A(F)(H*1),H;A	84a,M;A	M,N;A	H,(F)(N*1);C	4(H),N;V(F)(N*1),N;AA$6,N;z	a1;A$6,D;R	a4;a1:A	H,H;w(F)(H*1);R	a3;a2:B	L,88a;C	4(W),L;A(L)(F*1),J;C	16(J),L;A(L)(F*1),L;T$8,U;A(F)(U*1),N;C	16(N),U;A(U)(F*1),S;T$20,J;T$20,N;B	G,D;A	L,G;A$9362338,M;A$2,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;P ·gcasmFwdFn13786(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),H;A	84a,M;A	M,N;A	D,(H)(N*1);B	F,G;B	88a,L;B	H,F;a3:A$262,D;a4:A	80a,H;T$-8,H;A	D,(F)(H*1);A(F)(L*1),J;B	·_consts+656(SB),H;A(H)(F*1),H;T$8,H;A(F)(H*1),F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13286(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
d
a6:B	F,G;a7:A	80a,D;A	D,80(G)
d

TEXT ·Fn13283(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),D;B	·_consts+680(SB),F;A(F)(D*1),F;K	F,F;Y	a3;B	·_consts+688(SB),H;C(F)(F*2),F;A	F,N;u$2,F;T$-12,F;A	F,S;A$2863311531,L;AM	L,S;A(H)(D*1),H;BTQ$35,S;AF	a1;A	H,S;A(D)(S*1),S;I	S,J;Q	a0;C	4(H),S;A(S)(D*1),L;I	L,G;Q	a0;A	M,(D)(S*1);a0:C	12(H),S;R	a2;a1:A	H,S;a2:I	F,$12;z	a5;a3:
d
a4:A	F,S;a5:A	S,F;A(F)(D*1),F;I	F,J;Q	a6;C	4(S),F;A	F,F;A(F)(D*1),L;I	L,G;Q	a6;A	M,(D)(F*1);a6:C	12(S),F;A	F,F;A(F)(D*1),F;I	F,J;Q	a7;C	16(S),F;A	F,F;A(F)(D*1),L;I	L,G;Q	a7;A	M,(D)(F*1);a7:C	24(S),F;C(H)(N*4),S;I	S,F;Q	a4;R	a3

TEXT ·Fn13332(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	G,G;A(F)(G*1),H;C	20(J),M;A(M)(F*1),M;I	M,H;AB	a1;C	8(J),N;V(N)(F*1),N;AA$2,N;z	a0;K	H,H;Y	a3;A	H,N;u$4,H;AH	N;T$16,J;T(F)(J*1),H;C-8(H),J;AS	N;R	a8;a0:K	H,H;Y	a3;T$16,J;A	H,N;u$5,H;T(F)(J*1),H;C-1(N),J;T$-24,H;AS	J;R	a5;a1:A$-1,D;a2:
A D,r0+16(FP)
d
a3:A	M,(F)(G*1);X	D,D;R	a2;a4:w	J;T$-32,H;a5:A	H,N;V(N)(F*1),N;K	N,N;Q	a6;K	J,J;Q	a4;R	a3;a6:AS	J;A	J,M;R	a3;a7:w	N;T$-16,J;a8:A	J,H;V(H)(F*1),H;K	H,H;Q	a9;K	N,N;Q	a7;R	a3;a9:AS	N;A	N,M;R	a3

TEXT ·Fn13335(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	20(J),H;A	G,G;C	8(J),M;A(M)(F*1),M;j$4,M;A(H)(F*1),H;A(F)(G*1),G;K	M,M;Q	a0;I	G,H;z	a5;C	16(J),N;A	G,S;u$5,S;T(F)(N*1),S;C	8(S),N;R	a9;a0:I	G,H;z	a1;C	16(J),N;A	G,S;u$4,S;T(F)(N*1),S;C	8(S),N;R	a4;a1:A$3,D;a2:
A D,r0+16(FP)
d
a3:T$16,N;a4:A	N,S;V(S)(F*1),S;K	S,S;Q	a5;w	G;I	H,G;Q	a3;A$3,D;R	a2;a5:I	G,H;A$2,N;A$3,S;Aw	S,N;K	M,M;Y	a6;A	N,D;R	a2;a6:I	G,H;AF	a7;A	N,D;R	a2;a7:T$16,J;u$5,G;T(F)(J*1),G;T$24,G;A(F)(G*1),G;K	G,G;A$2,D;A$1,G;s	G,D;R	a2;a8:T$32,N;a9:A	N,S;V(S)(F*1),S;K	S,S;Q	a5;w	G;I	H,G;Q	a8;A$3,D
A D,r0+16(FP)
d

TEXT ·Fn13396(SB),$88-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	80(D),F;A	F,60a;C-48(F),H;A	H,76a;A	H,80(D);l	·_consts+696(SB),G;A(G),G;C	20(G),M;K	G,G;A$8707961,G;s	M,G;K	G,G;Y	a0
A	J,l0+8(FP)
A	G,72a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,56a
B	m+0(FP),D
A	72a,J;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	56a,G;C(G)(D*1),J;C	128(J),J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a4;A	D,64a;B	32(G),F;B	·_consts+704(SB),H;A(H)(F*1),H;A	60a,M;C-8(M),N;A	H,(F)(N*1);C-12(M),H;A	72a,N;A	N,(F)(H*1);C-16(M),H
A	l0+8(FP),N
A	N,(F)(H*1);T$-16,M;A	D,J;B	G,D;A$9724400,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37959(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;B	D,G;A	64a,D;R	a1;a0:A$9757268,J;B D,(f);A J,8a;P ·gcasmFwdFn11471(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a4;B	32(G),F;a1:A	D,68a;B	·_consts+712(SB),H;V(F)(H*1),H;I	H,$1;Q	a2;A	76a,M;A	M,H;A	D,(F)(H*1);B	·_consts+584(SB),H;A(H)(F*1),J;B	G,D;A$8634870,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a4;R	a3;a2:A	60a,M;C-32(M),H;A	D,(F)(H*1);T$-32,M;B	G,D;A$2,J;A$8635152,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;a3:A	68a,J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
d
a5:A	60a,D;A	D,80(G)
d

TEXT ·Fn136(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	F,56a;C-16(F),H;A	H,68a;C-1(G),M;B	32(D),N;A	H,80(D);I	M,$4;AF	a0;K	G,G;Q	a5;C	16(J),M;A(N)(M*1),M;T$268,M;A(M)(N*1),M;K	M,M;Q	a1;a0:
A	J,l0+8(FP)
B D,(f);A J,8a;P ·gcasmFwdFn13540(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn13279(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F
A	l0+8(FP),N
C-24(N),S;A	S,L;V(L)(F*1),L;I	L,$1;Q	a8;A	D,64a;A	S,60a;A	56a,S;T$-8,S;A$4,(F)(S*1);T$-20,N;A	N,N;l	F,N;E(N),N;A	68a,H;A	H,S;B	N,(F)(S*1);A	D,J;A$13,M;B	G,D;A$8916319,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a6;A	60a,J;A	68a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn252(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;A	64a,J;A$8926112,G;A$8,M;A	68a,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;B	F,G;A	64a,D;R	a8;a1:A	H,F;B	F,72a;A$0,(N)(F*1);A	H,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13543(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;K	D,D;Q	a2;B	F,G;R	a8;a2:B	32(F),G;B	72a,J;A(J)(G*1),J;K	J,J;Y	a3;B	F,G;R	a8;a3:C	4(D),J;V(J)(G*1),J;AA$6,J;z	a4;B	F,G;R	a8;a4:A	D,J;w(G)(J*1);B	F,G;R	a8;a5:B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13591(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:B	F,G;a8:A	56a,F;A	F,80(G)
A D,r0+16(FP)
d

TEXT ·Fn1365(SB),$96-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,64a;C-32(M),H;A	H,80a;A	H,80(D);C	28(J),H;A(H)(F*1),J;C-12(M),H;C-4(M),N;A	N,(F)(H*1);C-16(M),H;C-8(M),N;A	N,(F)(H*1);T$-16,M;A$8635180,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	aa;I	D,$-1;Y	ab;B	32(F),H
A	l0+8(FP),N
T$16,N;A(N)(H*1),N;C-16(N),S;A	S,L;A(L)(H*1),L;K	L,L;Y	a9;A	S,68a;A	L,L;A	64a,U;C-8(U),W;A(W)(H*1),J;A(L)(H*1),L;K	J,J;Q	a0;A$-1,M;R	a4;a0:A	N,76a;A	L,60a;A	W,84a;A	J,72a;B	F,D;A$-1,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Q	a1;A$1,M;R	a3;a1:A	72a,M;I	D,M;Q	a2;A$1,M;R	a3;a2:A	D,M;V(M)(H*1),M;K	M,M;AR	DIB;V	DIB,M;a3:A	76a,N;A	68a,S;A	60a,L;A	64a,U;A	84a,W;a4:K	M,M;Y	a7;C-12(N),M;A	M,M;A(H)(M*1),M;K	M,M;Y	a5;T$4,M;A(H)(M*1),M;K	M,M;Q	a6;a5:A$10401464,M;a6:T$9,M;V(H)(M*1),G;B	F,D;A$5,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;Q	aa;B	32(F),D
A	l1+12(FP),G
T$8,G;A$2,(D)(G*1);R	ab;a7:A(H)(W*1),G;B	F,D;A	L,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15384(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	aa;K	D,D;Q	a8;B	F,D;A$11,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;Q	aa;R	ab;a8:A	D,J
A	l1+12(FP),G
A	68a,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn1735(SB)
B	m+0(FP),F
I	40(F),$0;Q	aa;R	ab;a9:T$16,N;A(N)(H*1),N;T$4,N;A(N)(H*1),N;A	80a,M;A	M,S;A	N,(H)(S*1);B	F,D;X	J,J;A$9202913,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:
d
ab:A	64a,D;A	D,80(F)
d

TEXT ·Fn13718(SB),$96-20
O
B m+0(FP),D
B l0+8(FP),J
A	80(D),G;C-32(G),F;B	32(D),H;A	F,80(D);k	J,$9;AB	a0;C-12(G),F;y$0,(H)(F*1);C-12(G),F;X	M,M;R	a3;a0:B	·_consts+720(SB),F;C(F)(J*4),F;A	F,F;A(H)(F*1),F;a1:A	G,80(D);A	F,D
A D,r0+16(FP)
d
a2:B	L,D;A	S,M;B	F,J;A	U,F;a3:AH	F;A	F,N;C	1(M),S;B	D,L;B$-3689348814741910323,D;A	F,U;MULQ	J;AW$3,F;AN(F)(F*1),W;AN(W)(W*4),W;B	J,Z;Au	W,J;AD$48,J;y	BL,(H)(N*1);k	Z,$9;AO	a2;B	L,80a;A	G,52a;A	U,68a;A	S,56a;A	M,64a;C	29(M),J;j$-8,J;B	L,D;B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D;B	80a,G;I	40(G),$0;Q	a5;B	32(G),F;C	16(D),H;A	56a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;A$1,(F)(H*1);A	64a,H;I	H,$-1;Y	a4;A	D,60a;B	F,72a;C	20(D),J;B	G,D;A	68a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	60a,D;B	80a,G;B	72a,F;A	64a,H;a4:C(D)(H*1),J;C	21(J),J;A	J,J;y$0,(F)(J*1);C	4(D),J;A$534,(F)(J*1);A	D,F;B	G,D;A	52a,G;R	a1;a5:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn13743(SB),$80-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	4116(G),H;j$-4096,H;A	J,N;B	N,64a;A(N)(F*1),S;C-21(H),L;K	S,S;Q	a3;I	G,$235;A$235,G;CMOVLLS	G,L;A	L,60a;C	28(L),G;j$-256,G;K	M,M;Y	a0;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn11474(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),G;R	a1;a0:A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),G;a1:K	D,D;Q	a2;B	64a,F;A$0,(G)(F*1);R	a8;a2:C	16(D),F;A$0,(G)(F*1);C	8(D),F;B$0,(G)(F*1);A	D,F;B$94489280513,J;B	J,(G)(F*1)
A	l0+8(FP),F
T$4,F;A	60a,J;A	J,(G)(F*1);B	64a,F;A	D,(G)(F*1);A$1,D
A D,r0+24(FP)
d
a3:A	L,56a;C	16(S),U;A(U)(F*1),F;T$20,F;K	M,M;Y	a4;A	S,J;A	H,G;A	F,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11478(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),G;R	a7;a4:A	S,J;A	H,G;A	F,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11464(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+24(FP)
d
a6:B	32(F),G;a7:K	D,D;Q	a9;a8:X	D,D
A D,r0+24(FP)
d
a9:B	64a,F;A	D,(G)(F*1)
A	l0+8(FP),F
T$4,F;A	56a,J;A	J,(G)(F*1);A$1,D
A D,r0+24(FP)
d

TEXT ·Fn13750(SB),$64-32
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
B	64(D),L;E	N,N;k	L,N;AB	b0;B	56(D),L;B	N,U;AE$4,N;B(L)(N*1),W;B	8(N)(L*1),F;B	Ty0(SB),L;k	W,L;Q	az
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	S,l5+28(FP)
B	U,48a;B	N,40a;B(F),H;P	H
B	m+0(FP),H
I	40(H),$0;Q	a3;K	D,D;AC	a0;B	64(H),M;B	48a,N;k	M,N;AB	ay;B	56(H),M;B	40a,S;B(S)(M*1),D;B	8(S)(M*1),F;B	Ty0(SB),J;k	D,J;Q	ax;B(F),M;B	H,D
A	l1+12(FP),J
A	l2+16(FP),G
P	M
B	m+0(FP),H
I	40(H),$0;Q	a3;K	D,D;AP	a2;B	64(H),M
A	l5+28(FP),N
E	N,S;k	M,S;AB	aw;B	56(H),M;B	S,L;AE$4,S;B(M)(S*1),D;B	8(S)(M*1),F;B	Ty7(SB),J;k	D,J;Q	av;B	L,32a;B	S,24a;B(F),M;B	H,D
A	l1+12(FP),J
A	l2+16(FP),G
P	M
B	m+0(FP),D
I	40(D),$0;Q	a3;B	64(D),H;B	48a,M;k	H,M;AB	au;B	56(D),H;B	40a,N;B(H)(N*1),S;B	8(N)(H*1),F;B	Ty0(SB),J;k	S,J;Q	at;B(F),H
A	l0+8(FP),J
A	l1+12(FP),G
P	H
B	m+0(FP),H
I	40(H),$0;Q	a3;K	D,D;AP	a2;B	64(H),M;B	32a,N;k	M,N;AB	as;B	56(H),M;B	24a,N;B(M)(N*1),D;B	8(N)(M*1),F;B	Ty7(SB),J;k	D,J;Q	ar;B(F),M;B	H,D
A	l0+8(FP),J
A	l1+12(FP),G
P	M
B	m+0(FP),D
I	40(D),$0;Q	a3;B	D,H;R	a2;a0:B	64(H),M;B	48a,N;k	M,N;AB	aq;B	56(H),M;B	40a,S;B(S)(M*1),D;B	8(S)(M*1),F;B	Ty0(SB),J;k	D,J;Q	ap;B(F),M;B	H,D
A	l2+16(FP),J
A	l1+12(FP),G
P	M
B	m+0(FP),H
I	40(H),$0;Q	a3;K	D,D;AC	a1;B	64(H),M
A	l5+28(FP),N
E	N,S;k	M,S;AB	ao;B	56(H),M;AE$4,S;B(M)(S*1),D;B	8(M)(S*1),F;B	Ty7(SB),J;k	D,J;Q	an;B(F),M;B	H,D
A	l0+8(FP),J
A	l2+16(FP),G
P	M
B	m+0(FP),D
I	40(D),$0;Q	a3;B	D,H;R	a2;a1:B	64(H),M
A	l5+28(FP),N
E	N,S;k	M,S;AB	am;B	56(H),M;B	S,L;AE$4,S;B(M)(S*1),D;B	8(M)(S*1),F;B	Ty7(SB),J;k	D,J;Q	al;B	L,32a;B	S,24a;B(F),M;B	H,D
A	l0+8(FP),J
A	l1+12(FP),G
P	M
B	m+0(FP),D
I	40(D),$0;Q	a3;B	64(D),H;B	48a,M;k	H,M;AB	ak;B	56(D),H;B	40a,N;B(H)(N*1),S;B	8(N)(H*1),F;B	Ty0(SB),J;k	S,J;Q	aj;B(F),H
A	l1+12(FP),J
A	l2+16(FP),G
P	H
B	m+0(FP),H
I	40(H),$0;Q	a3;K	D,D;AP	a2;B	64(H),M;B	32a,N;k	M,N;AB	ai;B	56(H),M;B	24a,N;B(M)(N*1),D;B	8(N)(M*1),F;B	Ty7(SB),J;k	D,J;Q	ah;B(F),M;B	H,D
A	l1+12(FP),J
A	l2+16(FP),G
P	M
B	m+0(FP),D
I	40(D),$0;Q	a3;B	D,H;a2:B	64(H),M;B	48a,N;k	M,N;AB	ag;B	56(H),M;B	40a,S;B(M)(S*1),D;B	8(S)(M*1),F;B	Ty0(SB),J;k	D,J;Q	af;B(F),M;B	H,D
A	l2+16(FP),J
A	l3+20(FP),G
P	M
B	m+0(FP),H
I	40(H),$0;Q	a3;K	D,D;AP	a4;B	64(H),M
A	l5+28(FP),N
E	N,N;k	M,N;AB	ae;B	56(H),M;B	N,S;AE$4,N;B(M)(N*1),D;B	8(N)(M*1),F;B	Ty7(SB),J;k	D,J;Q	ad;B	S,32a;B	N,24a;B(F),M;B	H,D
A	l2+16(FP),J
A	l3+20(FP),G
P	M
B	m+0(FP),D
I	40(D),$0;Q	a3;B	64(D),H;B	48a,M;k	H,M;AB	ac;B	56(D),H;B	40a,N;B(H)(N*1),S;B	8(N)(H*1),F;B	Ty0(SB),J;k	S,J;Q	ab;B(F),H
A	l1+12(FP),J
A	l2+16(FP),G
P	H
B	m+0(FP),H
I	40(H),$0;Q	a3;K	D,D;AP	a4;B	64(H),M;B	32a,N;k	M,N;AB	aa;B	56(H),M;B	24a,S;B(M)(S*1),D;B	8(S)(M*1),F;B	Ty7(SB),J;k	D,J;Q	a9;B(F),M;B	H,D
A	l1+12(FP),J
A	l2+16(FP),G
P	M
B	m+0(FP),D
I	40(D),$0;Q	a3;B	64(D),H;B	48a,M;k	H,M;AB	a8;B	56(D),H;B	40a,M;B(H)(M*1),N;B	8(M)(H*1),F;B	Ty0(SB),J;k	N,J;Q	a7;B(F),H
A	l0+8(FP),J
A	l1+12(FP),G
P	H
B	m+0(FP),H
I	40(H),$0;Q	a3;K	D,D;AP	a4;B	64(H),M;B	32a,N;k	M,N;AB	a6;B	56(H),M;B	24a,N;B(M)(N*1),D;B	8(N)(M*1),F;B	Ty7(SB),J;k	D,J;Q	a5;B(F),M;B	H,D
A	l0+8(FP),J
A	l1+12(FP),G
P	M
B	m+0(FP),H
I	40(H),$0;Y	a4;a3:
d
a4:
d
a5:B	Ty3(SB),G;P	Tsig(SB);a6:P	Tbnd(SB);a7:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	S,D;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:B	Ty3(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	S,D;B	Ty3(SB),G;P	Tsig(SB);ak:P	Tbnd(SB);al:B	Ty3(SB),G;P	Tsig(SB);am:P	Tbnd(SB);an:B	Ty3(SB),G;P	Tsig(SB);ao:P	Tbnd(SB);ap:B	Ty3(SB),G;P	Tsig(SB);aq:P	Tbnd(SB);ar:B	Ty3(SB),G;P	Tsig(SB);as:P	Tbnd(SB);at:B	S,D;B	Ty3(SB),G;P	Tsig(SB);au:P	Tbnd(SB);av:B	Ty3(SB),G;P	Tsig(SB);aw:P	Tbnd(SB);ax:B	Ty3(SB),G;P	Tsig(SB);ay:P	Tbnd(SB);az:B	W,D;B	L,J;B	Ty3(SB),G;P	Tsig(SB);b0:P	Tbnd(SB);AT	D,D

TEXT ·Fn13817(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;B	·_consts+728(SB),H;V(H)(F*1),H;A	J,N;q$3,J;AA$2,H;AF	a0;B	·_consts+736(SB),H;A(F)(H*1),H;B	·_consts+744(SB),S;A(S)(F*1),S;AD	J,S;C(H)(S*4),S;A	S,S;A(S)(F*1),S;I	S,$-1;Q	ad;X	H,H;R	ac;a0:B	·_consts+752(SB),H;A(F)(H*1),H;k	H,J;AB	a1;B	·_consts+736(SB),H;A	J,S;u$4,J;T(F)(H*1),J;C	8(J),H;V(H)(F*1),H;K	H,H;Y	a2;A	J,H;A	S,J;R	ac;a1:A	J,S;a2:X	J,J;a3:K	J,J;Y	a4;A	J,H;A(H)(F*1),F;R	a5;a4:X	F,F;a5:
B	D,m+0(FP)
A	N,76a
A	M,l2+16(FP)
A	S,72a;A	F,J;j$3,F;A	J,H;j$-4,H;A	H,64a;I	F,$2;Y	a7;A	J,68a;A	F,60a;A$28090328,J;A	S,G;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn13312(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a9;B	32(D),F;A	76a,H;T$4,H;j$-129,(F)(H*1)
A	l2+16(FP),H
K	H,H;Y	aa;A	60a,H;K	H,H;Y	a6;A	64a,J;A	72a,G;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn13312(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a9
d
a6:A	68a,D;j$-4,D;A$0,(F)(D*1)
d
a7:
A	G,l1+12(FP)
A	G,G;A	H,J;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn13312(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a9;B	32(D),F;A	64a,J;C	24(J),H;A(H)(F*1),H;K	H,H;Q	a8;A	76a,G;T$4,G;j$-129,(F)(G*1);B D,(f);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A	64a,J;B D,(f);A J,8a;P ·gcasmFwdFn11459(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A$28090328,J;A	72a,G;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn13312(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a9;B	32(D),F;a8:
A	l2+16(FP),H
K	H,H;Y	aa
A	l1+12(FP),J
K$3,J;Y	ab;j$-4,J;A	72a,G;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn13312(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:
d
aa:
d
ab:j$-4,J;A$0,(F)(J*1)
d
ac:A	J,S;A	H,J;R	a3;ad:C(S)(H*1),L;C	16(L),L;A	L,L;B(F)(L*1),L;C(S)(H*1),U;k	L,J;Q	ae;C(S)(H*1),L;C	24(L),L;A	L,L;A(L)(F*1),L;K	L,L;Y	af;ae:C(S)(H*1),S;C	12(S),S;A	S,S;A(S)(F*1),S;I	S,$-1;Q	ad;X	H,H;R	ac;af:A	J,S;A	U,J;R	a3

TEXT ·Fn1385(SB),$104-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;K	M,M;Y	a9;A	J,H;A(H)(F*1),J;C-16(J),H;I	J,$16;Q	a0;X	N,N;R	a2;a0:A	H,N;A(N)(F*1),N;K	N,N;Q	a1;X	N,N;R	a2;a1:A	N,N;A(N)(F*1),N;a2:
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,80a;K	N,N;Q	a3;X	N,N;A$1,S;X	L,L;R	a5;a3:A	J,68a;A	N,72a;C-12(J),G;A	G,G;B	G,88a;A(F)(G*1),G;C	8(G),M;T$24,G;A(F)(M*1),M;A	M,56a;V(F)(G*1),G;A	G,84a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn444(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),G;B	88a,F;A(G)(F*1),F;T$4,F;A(F)(G*1),H;A	H,52a;A$0,(G)(F*1);A	80a,J;B D,(f);A J,8a;P ·gcasmFwdFn446(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F;K	D,D;Q	a4;B	G,D;A	68a,J;A	80a,H
A	l2+16(FP),M
A	52a,N;A	84a,S;A	56a,L;R	a5;a4:A	72a,N;A	N,N;A$0,(F)(N*1);B	G,D;A	68a,J;A	80a,H
A	l2+16(FP),M
A	52a,N;A	84a,S;A	56a,L;a5:A	L,76a;A	N,60a;A	S,64a;C-12(J),N;A	N,N;B	N,88a;A$0,(F)(N*1);A	H,J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn445(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),F;B	88a,H;A(F)(H*1),H;C	24(H),N;A	64a,S;y	R9B,(F)(N*1);T$4,H;A	60a,N;A	N,(F)(H*1);A	80a,J
A	l2+16(FP),G
A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn443(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
d
a7:B	32(F),D;A	76a,G;K	G,G;Y	a8;B	88a,F;A(D)(F*1),F;T$8,F;I	G,$-1;AR	BL;V	BL,J;T	J,G;A	G,(D)(F*1);a8:
A	l1+12(FP),G
T$8,G;A$3,(D)(G*1)
d
a9:C	8(G),D;A$2,(F)(D*1)
d

TEXT ·Fn13876(SB),$96-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;C-32(H),N;A	N,80(D);B	·_consts+320(SB),S;A(S)(F*1),S;I	S,$-1;Y	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,76a;A	N,84a;B	·_consts+760(SB),N;T$-4,H;A(N)(F*1),N;A	N,72a;A	M,(F)(H*1);X	J,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13851(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;B	32(F),N;B	·_consts+624(SB),S;A(S)(N*1),S;K	S,S;Y	a0;B	·_consts+768(SB),S;V(N)(S*1),S;AA$0,S;z	a1;a0:A	84a,M;A	M,H;A	D,(N)(H*1);B	F,D;A$1,J;A$9204975,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;Q	a4;P Hp16(SB);R	a8;a1:A	D,80a;A	76a,H;C-16(H),S;A	D,(N)(S*1);T$-16,H
A	l0+8(FP),N
K	N,N;A	72a,J;s	N,J;B	F,D;X	G,G;A$9204975,M;B D,(f);A J,8a;B G,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),G;A	80a,J;C	4(J),F;A(F)(G*1),F;AA$6,F;z	a2;A	76a,H;R	a7;a2:A	J,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Y	a3;A	76a,H;R	a7;a3:AA$7,F;AF	a6;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
d
a5:B	G,D;A	76a,H;R	a7;a6:B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	76a,H;a7:A	H,80(D)
d
a8:R	a8

TEXT ·Fn1393(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-32(M),H;A	H,64a;A	H,80(D);C-8(M),H;A	H,68a;B$0,(F)(H*1);C	28(J),H;A(H)(F*1),J;C-16(M),H;C-8(M),N;A	N,(F)(H*1);T$-16,M;A$8784403,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;I	D,$-1;Y	a4;B	32(F),H;A	68a,N;B(H)(N*1),M;AN-2147483648(M),N;B$-4294967297,S;k	S,N;z	a2
A	l0+8(FP),N
T$16,N;A(N)(H*1),G;C-16(G),N;A	N,S;A(S)(H*1),S;K	S,S;Q	a0;C	16(G),N;A(N)(H*1),N;T$4,N;A(N)(H*1),N;A	64a,M;A	M,S;A	N,(H)(S*1);B	F,D;X	J,J;A$9202913,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;R	a4;a0:A	S,S;A(S)(H*1),J;B	F,D;A	N,G;B D,(f);A J,8a;A G,12a;B M,16a;P ·gcasmFwdFn1392(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Aa	a1;B	32(F),G
A	l1+12(FP),J
C	8(J),H;A$4,(G)(H*1);A	J,J;A	D,D;B	D,(G)(J*1);R	a4;a1:B	F,D;A$13,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;R	a4;a2:B	F,D;A$1,J;A$8959646,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
d
a4:A	60a,D;A	D,80(F)
d

TEXT ·Fn13994(SB),$96-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,60a;T$-32,G;A	G,76a;A	G,80(D);B D,(f);P ·gcasmFwdFn13957(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),F;K	D,D;Y	a0;B	·_consts+776(SB),H;V(F)(H*1),H;AA$0,H;AF	a1;a0:A	60a,M;C-16(M),H
A	l0+8(FP),N
A	N,(F)(H*1);B	·_consts+584(SB),H;A(F)(H*1),J;T$-16,M;B	G,D;A$9742251,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;R	a5;a1:B	·_consts+784(SB),H;A(H)(F*1),H;K	H,H;Y	a4;A	H,64a;B	G,D
A	l0+8(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,72a;C	2(D),J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D;A	D,68a
B	m+0(FP),G
B	32(G),F;A	72a,H;K	H,H;Y	a2;B	F,80a;A	D,J;A	H,M;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	68a,D
B	m+0(FP),G
B	80a,F;A	72a,H;a2:C(H)(D*1),N;A	N,N;Ac$10,(F)(N*1);w	H;A	64a,J;A	D,M;B	G,D;A$7,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13964(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;A	D,56a;B	F,D;A	68a,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB);A	56a,G;K	G,G;Aa	a3
B	m+0(FP),F
R	a6;a3:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn10920(SB)
B	m+0(FP),G
I	40(G),$0;Q	a5;B	G,F;R	a6;a4:A	76a,M;A	M,H
A	l0+8(FP),N
A	N,(F)(H*1);B	·_consts+584(SB),H;A(F)(H*1),J;B	G,D;A$9742251,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
d
a6:A	60a,D;A	D,80(F)
d

TEXT ·Fn14015(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;B	·_consts+792(SB),H;A(F)(H*1),H;I	J,H;Aa	a0;K	H,H;A$64,M;s	H,M;R	a4;a0:B	·_consts+800(SB),G;A(F)(G*1),G;a1:C(J)(J*2),J;C(G)(J*4),H;A	H,H;B$12884901888,M;B	M,(F)(H*1);C(G)(J*4),M;C	8(M),M;A	M,M;A$6,(F)(M*1);C(G)(J*4),G;C	2(G),G;A	G,G;y$1,(F)(G*1);y$1,(F)(H*1);A$1,D;a2:
A D,r0+16(FP)
d
a3:T	M,M;a4:I	J,M;AI	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,52a;B	·_consts+800(SB),H;A(F)(H*1),J;C(M)(M*2),G;u$2,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn38025(SB);E 16a,D;K	D,D;Q	a5;X	D,D;R	a2;a5:
B	m+0(FP),F
B	32(F),H;B	·_consts+792(SB),N;A(H)(N*1),N;A	52a,S;A	S,L;t	N,S;C(S)(S*2),M;u$2,M;K	M,M;Y	a6;A	D,48a;B	H,56a;C(N)(N*2),H;C(D)(H*4),J;B	F,D;X	G,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB);A	48a,D;B	56a,H;A	52a,L;a6:B	·_consts+792(SB),M;A	L,(H)(M*1);B	·_consts+800(SB),M;A	D,(H)(M*1)
A	l0+8(FP),J
B	H,F;A	D,G;R	a1

TEXT ·Fn14084(SB),$96-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,76a;C-48(F),L;A	L,80(D);T$-36,F;X	H,H;A	G,N;A	M,S;A	J,G;A	H,M;A	F,J;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;P ·gcasmFwdFn14076(SB);E 32a,D
B	m+0(FP),J
I	40(J),$0;Q	a7;B	32(J),F;K	D,D;Q	a0;A	76a,H;C-36(H),S;A(S)(F*1),G;A	G,72a;R	a2;a0:B	·_consts+304(SB),G;A	D,(F)(G*1);A	76a,D;A	D,80(J)
d
a1:A	72a,G;A	76a,H;a2:C-4(H),S;A	S,84a;A$0,(F)(S*1);C-16(H),L;B$0,(F)(L*1);C-24(H),L;B$0,(F)(L*1);C-32(H),L;B$0,(F)(L*1);R	a4;a3:A	72a,G;A	76a,H;a4:B	120(J),F;B	128(J),D;B	368(F),F;C-4(H),S;C-32(H),N;X	M,M;A	S,H;r$-40;P	F;r$40;I	D,$-27;Q	a5;A	D,80a
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn14117(SB);E 8a,D
B	m+0(FP),J
I	40(J),$0;Q	a7;K	D,D;Q	a3;B	32(J),F;A	80a,D;R	a6;a5:
B	m+0(FP),J
B	32(J),F;K	D,D;AI	a9;a6:B	·_consts+304(SB),S;A	D,L;AS	D;A	D,(F)(S*1);I	L,$-27;Y	a1;R	a8;a7:
d
a8:B	J,D;A$127,J;B D,(f);A J,8a;P ·gcasmFwdFn37753(SB);P Hp16(SB);R	ad;a9:A	84a,G;A(G)(F*1),G;A	G,F;j$127,G;K	G,G;Y	aa;AD$128,G;R	ab;aa:q$8,F;V	DL,G;ab:B	J,D;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn37753(SB);P Hp16(SB);ac:AT	D,D;R	ac;ad:R	ad

TEXT ·Fn14198(SB),$56-24
O
B m+0(FP),D
E l0+8(FP),J
B l1+16(FP),G
A	80(D),J;A	J,40a;T$-48,J;A	J,44a;A	J,80(D);A$8,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn31610(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;K	D,D;Y	a0;I	D,$-2;Q	a3;B	F,D;A$9722699,J;B D,(f);A J,8a;P ·gcasmFwdFn14149(SB)
B	m+0(FP),G
I	40(G),$0;Q	a6;P Hp16(SB);R	aa;a0:B	32(F),H;A	40a,J;C-24(J),M;B$3,(H)(M*1)
B	l1+16(FP),M
B	M,N;j$268435455,M;C-12(J),S;A	M,(H)(S*1);B	N,S;AW$28,N;j$268435455,N;C-8(J),L;A	N,(H)(L*1);AW$56,S;C-4(J),L;A	S,(H)(L*1);K	N,N;Y	a1;A$2,M;R	a2;a1:K	M,M;AR	DIB;V	DIB,M;a2:C-28(J),N;C-16(J),L;C-12(J),U;T$-28,J;Al	S,S;A$3,S;Am	M,S;A	S,(H)(N*1);A	U,(H)(L*1);B	F,D;A	44a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn31601(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;K	D,D;Y	a5;I	D,$-2;Y	a4;a3:B	F,D;B D,(f);P ·gcasmFwdFn14151(SB)
B	m+0(FP),G
I	40(G),$0;Q	a6;P Hp16(SB);R	a9;a4:B	F,D;A$9722699,J;B D,(f);A J,8a;P ·gcasmFwdFn14149(SB)
B	m+0(FP),G
I	40(G),$0;Q	a6;P Hp16(SB);R	a8;a5:B	F,D
A	l0+8(FP),J
A	44a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14199(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;A	44a,J;B D,(f);A J,8a;P ·gcasmFwdFn31597(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
d
a7:A	40a,D;A	D,80(G)
d
a8:R	a8;a9:R	a9;aa:R	aa

TEXT ·Fn14202(SB),$72-24
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B l2+16(FP),M
B	32(D),F;A	80(D),H;C-32(H),N;A	N,80(D);C-24(H),N;B$3,(F)(N*1);B	M,N;j$268435455,M;C-12(H),S;A	M,(F)(S*1);B	N,S;AW$28,N;j$268435455,N;C-8(H),L;A	N,(F)(L*1);AW$56,S;C-4(H),L;A	S,(F)(L*1);K	N,N;Y	a0;A$2,N;R	a1;a0:K	M,M;AR	R8B;V	R8B,N;a1:
B	D,m+0(FP)
C-28(H),L;A	G,U;l	F,U;C-16(H),W;C-12(H),Z;Al	S,S;A$3,S;Am	N,S;A	S,(F)(L*1);E(U),N;A	Z,(F)(W*1);A	S,F;l	N,F;k	F,$76695843;Aa	a2;B	D,F;R	a5;a2:A	H,60a;C-28(H),F;I	G,F;Q	a3;A	J,F;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn31622(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a4;R	a7;a3:A	J,M;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn31618(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;a4:K	D,D;Y	a8;I	D,$-2;Y	a6;a5:B	F,D;B D,(f);P ·gcasmFwdFn14151(SB)
B	m+0(FP),G
I	40(G),$0;Q	a7;P Hp16(SB);R	aa;a6:B	F,D;A$9722699,J;B D,(f);A J,8a;P ·gcasmFwdFn14149(SB)
B	m+0(FP),G
I	40(G),$0;Q	a7;P Hp16(SB);R	a9;a7:
d
a8:A	60a,D;A	D,80(F)
d
a9:R	a9;aa:R	aa

TEXT ·Fn14527(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),G;A	96(D),F;A	G,H;t	F,G;I	G,$65536;Aa	a9;B	32(D),G;C-32(H),F;A	F,80(D);C	4(J),F;A(F)(G*1),F;K	F,F;Y	a0;C	8(F),H;A(H)(G*1),H;I	H,J;Q	a8;a0:C	8(J),H;A(H)(G*1),H;K	H,H;Y	a1;I	J,H;Y	ao;C	4(H),M;A(G)(M*1),M;I	M,J;Q	ao;a1:A	J,M;A(M)(G*1),M;K	M,M;Y	a4;K	F,F;Y	a2;K	H,H;R	a3;a2:C	12(M),F;A(F)(G*1),F;I	F,J;Q	a7;K	H,H;a3:Q	a4;C	16(M),F;A(F)(G*1),F;I	F,J;Q	a6;a4:C	12(J),F;A(F)(G*1),F;K	F,F;Y	a5
B	D,m+0(FP)
A	J,l0+8(FP)
R	ac;a5:A$1,G;R	ab;a6:X	G,G;R	ab;a7:X	G,G;R	ab;a8:X	G,G;R	ab;a9:P Hp16(SB);aa:AT	D,D;R	aa;ab:T$32,80(D);A	G,D
A D,r0+16(FP)
d
ac:A	F,H;A(G)(H*1),M;I	M,J;Q	ao;A	80(D),M;A	96(D),N;A	M,S;t	N,M;I	M,$65536;Aa	an;C-32(S),M;A	M,80(D);C	4(F),M;A(M)(G*1),M;K	M,M;Y	ad;C	8(M),N;A(G)(N*1),N;I	N,F;Q	al;ad:C	8(F),N;A(G)(N*1),N;K	N,N;Y	ae;I	F,N;Y	au;C	4(N),S;A(G)(S*1),S;I	S,F;Q	au;ae:A(G)(H*1),H;K	H,H;Y	ah;K	M,M;Y	af;K	N,N;R	ag;af:C	12(H),M;A(G)(M*1),M;I	M,F;Q	ak;K	N,N;ag:Q	ah;T$16,H;A(G)(H*1),H;I	H,F;Q	aj;ah:C	12(F),H;A(G)(H*1),H;K	H,H;Q	ai;A$1,H;R	am;ai:A	F,44a;R	as;aj:X	H,H;R	am;ak:X	H,H;R	am;al:X	H,H;am:T$32,80(D);K	H,H;Y	ao;T$8,F;A(G)(F*1),F;K	F,F;Q	ac;R	aq;an:P Hp16(SB);R	ap;ao:X	G,G;R	ab;ap:R	ap;aq:A$1,G;R	ab;ar:B	G,D
A	l0+8(FP),J
B	F,G;A	44a,F;as:A	H,M;A(G)(M*1),M;I	M,F;Q	au;A	H,40a;A	H,J;B D,(f);A J,8a;P ·Fn14527(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	at;A	40a,H;T$8,H;A(H)(F*1),H;K	H,H;Q	ar;B	G,D
A	l0+8(FP),J
A$1,H;B	F,G;A	44a,F;R	am;at:B	G,D
A	l0+8(FP),J
B	F,G;A	44a,F;au:X	H,H;R	am

TEXT ·Fn14557(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	68(J),H;A	H,68a;A(H)(F*1),H;T$72,H;A	G,(F)(H*1);A$5,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14735(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;B	32(F),S;A	68a,L;A(L)(S*1),U;T$72,U;A$0,(S)(U*1);K	D,D;Y	a7;A	D,H
A	l1+12(FP),M
A	M,(S)(H*1);C	16(M),H;A(H)(S*1),N;C	4(D),U;A	N,(S)(U*1);K	N,N;Y	a0;T$8,N;A	D,(S)(N*1);R	a1;a0:C	12(M),N;A	D,(S)(N*1);a1:A	D,(S)(H*1);B	F,D
A	l0+8(FP),J
X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14735(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;Y	a6;B	32(F),S;C	44(D),L;A(L)(S*1),L;I	L,$6;Y	a2
A	l1+12(FP),G
R	a4;a2:C	28(D),L;A(L)(S*1),L;K	L,L;Q	a3
A	l1+12(FP),G
R	a4;a3:A	L,L;A(L)(S*1),L
A	l1+12(FP),G
C	28(G),U;A(S)(U*1),U;A(U)(S*1),S;I	S,L;Y	a5;a4:
A	l0+8(FP),J
A	D,M;A$602,H;X	N,N;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8;B	32(F),D;A	68a,G;A(G)(D*1),G;T$12,G;A$1,(D)(G*1)
d
a5:
A	l0+8(FP),J
A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14716(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8
d
a6:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
X	M,M;A$602,H;A	M,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8
d
a7:B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
X	M,M;A$602,H;A	M,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:
d
a9:
d

TEXT ·Fn14631(SB),$72-24
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),N;C	20(G),S;A	S,60a;A(S)(N*1),L;K	L,L;Q	a7;a0:B D,(f);A J,8a;P ·gcasmFwdFn14741(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;A	D,56a;B	32(G),F;C	16(D),H;A$34,(F)(H*1);B	·_consts+808(SB),H
A	l0+8(FP),M
T	M,H;A(H)(F*1),J;B	G,D
A	l2+16(FP),G
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14437(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),H;A	56a,N;C	20(N),S;A	D,(H)(S*1)
A	l3+20(FP),G
K	G,G;Q	a1;X	D,D;R	a2;a1:B	·_consts+808(SB),M
A	l0+8(FP),N
T	N,M;A(M)(H*1),J;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14437(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),H;A	56a,N;a2:T$24,N;A	D,(H)(N*1)
A	l0+8(FP),G
C	1644(G),H;B	F,D;A	G,J;A	H,G
A	l2+16(FP),M
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14628(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G;A	56a,F;C	4(F),J;A	D,(G)(J*1);A	60a,D;A(D)(G*1),D;K	D,D;Q	a6
A	l1+12(FP),D
T$20,D;A	D,D;A	F,(G)(D*1);R	a4;a3:
d
a4:
d
a5:A	J,D;a6:A	D,D;A(D)(G*1),J;K	J,J;Q	a5;A	F,(G)(D*1);R	a4;a7:C	20(L),U;A(U)(N*1),U;K	U,U;Y	a8;A	U,W;V(W)(N*1),W;A	M,Z;V(Z)(N*1),Z;I	Z,W;Q	a9;w	U;C	1(M),Z;R	ag;a8:A	L,L;A(L)(N*1),L;K	L,L;Q	a7;R	a0;a9:AK	R13B,U;AK	R12B,W;I	W,U;A$-1,U;A$1,W;AJ	W,U;aa:K	U,U;Q	a8;C	24(L),M;A	M,60a;A(M)(N*1),G;K	G,G;Y	ab;B	·_consts+808(SB),S;T	J,S;A(S)(N*1),S;A	S,L;A(L)(N*1),L;T$8,L;l	L,N;E(N),N;B	64(D),L;k	L,N;AB	ae;B	56(D),L;AE$4,N;B(L)(N*1),U;B	8(L)(N*1),F;B	Ty7(SB),N;k	U,N;Q	ad;B(F),H;A	S,J;r$-32;P	H;r$32
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),N
A	l0+8(FP),J
A	l3+20(FP),H
A	60a,M;ab:K	H,H;Y	ac;B	·_consts+808(SB),F;T	J,F;A(N)(F*1),J;A	H,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14437(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G;A	60a,F;A	D,(G)(F*1)
d
ac:A$0,(N)(M*1)
d
ad:B	U,D;B	N,J;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:w	U;w	Z;A	c,W;ag:K	W,W;Y	ah;A	Z,W;V(W)(N*1),W;A	U,c;V(c)(N*1),c;I	c,W;Y	af;A	W,Z;A	c,W;R	a9;ah:A$1,W;X	U,U;R	aa

TEXT ·Fn14651(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AQ	AL,(D);K	M,M;Y	a5;B	32(D),F;C	24(M),N;A(N)(F*1),N;K	N,N;Y	a4;C	4(M),S;A(S)(F*1),S;K	S,S;Y	a0;K	G,G;Y	a0;A	S,S;A(F)(S*1),S;I	S,$161;Q	a0;C	28(G),S;A(S)(F*1),S;K	S,S;Y	a0;A	S,S;A(S)(F*1),S;T$-23,S;I	S,$2;AF	a7;a0:A	N,S;l	F,S;AK(S),S;I	S,$127;AO	a1;B	·_consts+816(SB),L;C(L)(S*4),S;A	S,S;A(S)(F*1),S;j$1,S;R	a2;a1:X	S,S;a2:K	S,S;Y	a3;C	1(N),S;V(S)(F*1),S;K	S,S;Y	a7;T$2,N;X	H,H;R	a9;a3:A$555,F;R	a6;a4:A$598,F;R	a6;a5:A$598,F;a6:
B	D,m+0(FP)
A	F,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14611(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7
d
a7:
d
a8:w	N;a9:K	H,H;Q	ab;V	R9B,L;I	L,$37;Q	aa;A$1,H;R	ae;aa:K	H,H;ab:Q	ag;AK	R9B,S;I	S,$127;AO	ac;B	·_consts+816(SB),L;C(L)(S*4),S;A	S,S;A(S)(F*1),S;j$1,S;R	ad;ac:X	S,S;ad:K	S,S;Y	af;X	H,H;ae:A	N,S;V(F)(S*1),S;K	S,S;Q	a8;R	a7;af:A$555,F;R	a6;ag:A$555,F;R	a6

TEXT ·Fn14733(SB),$104-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),N;C	68(J),S;C	12(J),L;A(L)(N*1),U;A(S)(N*1),S;K	U,U;Y	a0;C	44(U),W;A(W)(N*1),W;I	W,$13;Y	a4;a0:C	124(S),H;A(H)(N*1),H;A	H,M;A(N)(M*1),M;l	N,M;E(M),M;B	64(D),N;k	N,M;AB	am;B	56(D),N;AE$4,M;B(N)(M*1),U;B	8(N)(M*1),F;B	Ty0(SB),M;k	U,M;Q	al;A	S,64a;A	L,84a;B(F),M;A	H,J;A$68,G;r$-32;P	M;r$32
B	m+0(FP),H
I	40(H),$0;Q	a5;A	D,80a;B	32(H),F;B	F,88a;A	D,J;X	G,G;A$68,M;B	H,D;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB);A	80a,F;C	44(F),H;B	88a,N;A$13,(N)(H*1);A	64a,H;A	H,H;B(N)(H*1),H;C	48(F),S;B	H,(N)(S*1);A	84a,H;A(H)(N*1),S;K	S,S;Y	a3;C	4(S),L;A(N)(L*1),U;C	8(F),W;A	S,Z;A	F,c;C	4(F),D;A	U,(N)(D*1);A	F,(N)(L*1);A	S,(N)(W*1);A(Z)(N*1),L;A	L,(N)(c*1);A(D)(N*1),U;K	U,U;Y	a1;T$8,U;A	F,(N)(U*1);a1:T$12,L;A(L)(N*1),U;I	U,S;Q	a2;A	F,(N)(L*1);a2:
B	m+0(FP),D
A	l0+8(FP),J
A	F,U;R	a4;a3:A	F,(N)(H*1)
B	m+0(FP),D
A	l0+8(FP),J
A	F,U;a4:A	U,76a;C	20(U),F;A(N)(F*1),S;K	S,S;Y	a6;A	F,84a;R	ai;a5:
d
a6:X	G,G;a7:A	G,60a;A(N)(F*1),F;K	F,F;Q	af;a8:X	F,F;a9:K	F,F;Q	ad;C	312(J),F;A(N)(F*1),F;I	F,$4;Y	ad;C-1(F),S;I	S,$12;AB	aa;X	F,F;R	ac;aa:E	S,S;A$8175,L;AA	S,L;AF	ab;X	F,F;R	ac;ab:B	·_consts+824(SB),S;C(S)(F*4),F;C-4(F),F;A	F,F;A(N)(F*1),F;T$4,F;A(N)(F*1),F;ac:K	F,F;Y	ad;A	U,G;A$8857443,M;A	F,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14630(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a5;A	60a,G
A	l0+8(FP),J
A	76a,U;ad:K	G,G;Q	ae;A	U,G;A$8742621,M;A$9433393,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14630(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;ae:
d
af:C	20(F),S;A(N)(S*1),S;K	S,S;Y	ag;A	F,68a;A	S,J;A$8857443,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14443(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ah;B	F,D;A	60a,G;A	68a,F
A	l0+8(FP),J
A	76a,U;B	H,N;ag:A	F,F;A(N)(F*1),F;K	F,F;Q	af;R	a8;ah:B	F,D;A	60a,G
A	l0+8(FP),J
A	76a,U;A	68a,F;B	H,N;R	a9;ai:C	20(S),L;A(N)(L*1),L;K	L,L;Y	aj;A	S,72a;A	L,J;A$8742621,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14443(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ak;B	F,D;A	84a,F
A	l0+8(FP),J
A	72a,S;A	76a,U;B	H,N;aj:A	S,S;A(N)(S*1),S;K	S,S;Q	ai;R	a6;ak:B	F,D;A	84a,F
A	l0+8(FP),J
A	76a,U;B	H,N;A	72a,G;R	a7;al:B	U,D;B	M,J;B	Ty3(SB),G;P	Tsig(SB);am:P	Tbnd(SB);AT	D,D

TEXT ·Fn1478(SB),$64-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,52a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),N;K	N,N;Q	af;C	16(J),N;A(N)(F*1),N;C-16(N),S;A	S,S;A(S)(F*1),S;K	S,S;Y	ae;I	N,$16;Q	a0;X	H,H;R	a1;a0:A	S,H;A(H)(F*1),H;a1:C	4(H),S;A(S)(F*1),S;T$-5,S;I	S,$13;AO	a2;E	S,S;A$16035,L;AA	S,L;z	a3;A$1,S;R	a4;a2:A$16035,L;a3:C	32(H),S;A(S)(F*1),S;K	S,S;AY	R9B;V	R9B,S;a4:K	S,S;Y	a5;A$7,G;R	a9;a5:C	20(H),S;A(S)(F*1),S;K	S,S;Q	a6;A$8,G;R	a9;a6:C	4(S),U;A(U)(F*1),U;T$-5,U;I	U,$13;AO	a7;E	U,U;AA	U,L;z	a7;A$1,S;R	a8;a7:T$32,S;A(S)(F*1),S;K	S,S;AY	R9B;V	R9B,S;a8:K	S,S;Y	ac;A$7,G;a9:C-12(N),H;A(F)(H*1),H;K	H,H;Y	aa;T$4,H;A(H)(F*1),H;K	H,H;Q	ab;aa:A$10401464,H;ab:T$9,H;V(F)(H*1),F;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;Q	ah;R	ag;ac:C-12(N),G;A(F)(G*1),G;K	G,G;Y	ad;T$8,G;A(G)(F*1),N;I	N,$-1;Y	ad;w	N;A	N,(F)(G*1);ad:A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn15401(SB)
B	m+0(FP),G
I	40(G),$0;Q	ah;B	G,F;R	ag;ae:T$16,N;A(N)(F*1),N;T$4,N;A(N)(F*1),N;A	H,S;A	N,(F)(S*1);X	J,J;A$9202913,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	ah;R	ag;af:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Q	ah;B	G,F;ag:A	52a,D;A	D,80(F)
d
ah:
d

TEXT ·Fn15351(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);K	J,J;Y	a0;B	32(D),F;K	G,G;Y	a3;R	a2;a0:A$-1,D
A D,r0+16(FP)
d
a1:w	J;A	M,G;a2:A	J,H;V(H)(F*1),H;T$-9,H;I	H,$23;AO	a3;E	H,H;A	G,M;B	H,G;A$1,N;u	G,N;K$8388627,N;Q	a1;A	M,G;a3:
B	D,m+0(FP)
A	G,l1+12(FP)
A	J,60a;A	80(D),H;A	H,72a;C-16(H),M;A	M,64a;A	M,80(D);A	J,N;l	F,N;AK(N),N;K	N,N;Aa	a5;V	R8B,N;I	N,$58;Q	a4;A	J,N;R	ah;a4:C-4(H),S;A$1,(F)(S*1);R	a7;a5:C-4(H),M;A$4,(F)(M*1);C-4(H),G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15595(SB);E 16a,D;K	D,D;AI	a6
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	72a,H;A	64a,M;A	60a,N;A	N,J;R	ah;a6:A	D,N
B	m+0(FP),D
a7:A	N,J;X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15206(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Q	a8;B	F,D
A	l1+12(FP),G
A	64a,M;A	60a,N;A	N,J;B	H,F;A	72a,H;R	ah;a8:A	72a,G;C-4(G),M;A	M,76a;A(M)(H*1),N;C	1(N),S;A	60a,L;T	L,N;AS	S;R	aa;a9:A	56a,U;T	N,U;t	N,S;A	72a,G;A	60a,L;A	U,N;aa:A	N,56a;A	S,44a;A	N,U;l	H,U;AK(U),U;K	U,U;Aa	ab;V	R11B,U;I	U,$58;Y	ad;A$1,(H)(M*1);R	ac;ab:A$4,(H)(M*1);T$-4,G;B	F,D;A	N,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15595(SB);E 16a,D;K	D,D;Aa	ag
B	m+0(FP),F
A	D,U;ac:B	F,D;A	U,J;X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15205(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	af;A	76a,M;A(M)(H*1),N;A	44a,S;I	S,N;z	a9;R	ae;ad:B	F,D
A	l1+12(FP),G
A	64a,M;A	L,N;A	56a,J;B	H,F;A	72a,H;R	ah;ae:B	F,D
A	l1+12(FP),G
A	64a,M;A	60a,N;X	J,J;B	H,F;A	72a,H;R	ah;af:B	F,D
A	l1+12(FP),G
A	64a,M;A	60a,N;A	56a,J;B	H,F;A	72a,H;R	ah;ag:
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	72a,H;A	64a,M;A	60a,N;A	56a,J;ah:A	H,80(D);K	J,J;Y	ap;I	J,N;Y	ao;A	J,N;V(F)(N*1),N;I	N,$58;Q	an;A	J,68a;A	M,80(D);C	1(J),M;A	M,52a;A	M,N;l	F,N;AK(N),N;K	N,N;Aa	aj;V	R8B,N;I	N,$58;Q	ai;A	M,J;R	b4;ai:C-4(H),S;A$1,(F)(S*1);R	al;aj:C-4(H),N;A$4,(F)(N*1);C-4(H),G;A	M,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15595(SB);E 16a,D;K	D,D;AI	ak
B	m+0(FP),J
B	32(J),F;B	J,D
A	l1+12(FP),G
A	52a,J;A	72a,H;A	J,M;R	b4;ak:A	D,N
B	m+0(FP),D
al:A	N,J;X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15206(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Q	am;B	F,D
A	l1+12(FP),G
A	52a,J;A	J,M;B	H,F;A	72a,H;R	b4;am:A	72a,G;C-4(G),M;A	M,76a;A(M)(H*1),N;C	1(N),S;A	68a,L;C(L)(N*1),N;C	1(N),N;AS	S;R	ax;an:K	G,G;R	ar;ao:A$1,D;R	aq;ap:A$1,D;aq:
A D,r0+16(FP)
d
ar:Q	au;A	J,G;V(F)(G*1),G;as:V	CL,G;K	G,G;AR	CL;V	CL,D;R	aq;at:w	J;au:A	J,H;V(F)(H*1),H;C-9(H),M;I	M,$23;AO	av;E	M,G;A$1,M;u	G,M;K$8388627,M;Q	at;A	H,G;R	as;av:A	H,G;R	as;aw:A	48a,L;T	N,L;t	N,S;A	72a,G;A	L,N;ax:A	N,48a;A	S,40a;A	N,L;l	H,L;AK(L),L;K	L,L;Aa	ay;V	R10B,L;I	L,$58;Y	b0;A$1,(H)(M*1);R	az;ay:A$4,(H)(M*1);T$-4,G;B	F,D;A	N,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15595(SB);E 16a,D;K	D,D;Aa	b3
B	m+0(FP),F
A	D,L;az:B	F,D;A	L,J;X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15205(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	b2;A	76a,M;A(M)(H*1),N;A	40a,S;I	S,N;z	aw;R	b1;b0:B	F,D;A	52a,J;A	N,M;B	H,F;A	G,H
A	l1+12(FP),G
R	b4;b1:B	F,D
A	l1+12(FP),G
A	52a,J;X	M,M;B	H,F;A	72a,H;R	b4;b2:B	F,D
A	l1+12(FP),G
A	52a,J;A	48a,M;B	H,F;A	72a,H;R	b4;b3:
B	m+0(FP),J
B	32(J),F;B	J,D
A	l1+12(FP),G
A	52a,J;A	72a,H;A	48a,M;b4:A	H,80(D);K	M,M;Y	b6;I	M,J;Y	b5;K	G,G;A	M,J;R	ar;b5:A$1,D;R	aq;b6:A$1,D;R	aq

TEXT ·Fn15369(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);K	J,J;Y	ad;K	G,G;Y	ad;B	32(D),F;C	4(G),H;A(H)(F*1),H;AH	H;E	H,H;k	H,$17;AO	ad
B	D,m+0(FP)
AN ·Fn15369_jt79(SB),M;R(M)(H*8);g$0x0F;g$0x1F;g$0x80;AG$0x9BBC114B;g$0x0F;g$0x1F;g$0x80;AG$0x6443EEB4;R aa;g$0x0F;g$0x1F;g$0x80;AG$0x2C8A4E33;g$0x0F;g$0x1F;g$0x80;AG$0xD375B1CC;R a0;g$0x0F;g$0x1F;g$0x80;AG$0x9BCA87E4;g$0x0F;g$0x1F;g$0x80;AG$0x6435781B;R a9;g$0x0F;g$0x1F;g$0x80;AG$0x8D723BD3;g$0x0F;g$0x1F;g$0x80;AG$0x728DC42C;R a1;g$0x0F;g$0x1F;g$0x80;AG$0xA10F8B69;g$0x0F;g$0x1F;g$0x80;AG$0x5EF07496;R ad;g$0x0F;g$0x1F;g$0x80;AG$0xA117F0EC;g$0x0F;g$0x1F;g$0x80;AG$0x5EE80F13;R ab;a0:A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn15370(SB)
B	m+0(FP),F
I	40(F),$0;Q	ac
d
a1:C	12(G),H;A(H)(F*1),H;K	H,H;Q	a7
A	J,l0+8(FP)
C	32(G),H;A(H)(F*1),H;C	8(G),M;A(F)(M*1),G;K	H,H;Y	a5;A	G,52a;C	44(H),M;A(M)(F*1),M;K	M,M;Y	a3;T$48,M;A(M)(F*1),M;K	M,M;Y	a3;A	H,56a;A	M,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15177(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a2;B	F,G;R	a6;a2:B	F,D;A	52a,G
A	l0+8(FP),J
B	H,F;A	56a,H;a3:C	40(H),M;A(M)(F*1),M;I	M,$1;Y	a5;T$48,H;A(H)(F*1),H;K	H,H;Y	a5;T$48,H;A(H)(F*1),F;K	F,F;Y	a5;A	F,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15177(SB);E 16a,D;K	D,D;Y	a4
B	m+0(FP),F
B	32(F),H;B	F,G;R	a6;a4:
B	m+0(FP),D
A	52a,G;a5:A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn15111(SB);E 16a,D
B	m+0(FP),G
B	32(G),H;a6:K	D,D;Y	ad
A	l0+8(FP),J
B	H,F;A	D,H;B	G,D;a7:C	48(H),N;A(F)(N*1),N;I	N,$6;Y	a8;C	72(H),N;A(N)(F*1),S;AA$3,S;AF	ad;A	N,60a;AD$8,S;A	S,(F)(N*1);A	H,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn15370(SB)
B	m+0(FP),F
I	40(F),$0;Q	ac;B	32(F),D;A	60a,G;j$-9,(D)(G*1)
d
a8:T$40,H;A(H)(F*1),G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15084(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	ac
d
a9:C	40(G),H;A(H)(F*1),G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15084(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	ac
d
aa:X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn15370(SB)
B	m+0(FP),F
I	40(F),$0;Q	ac
d
ab:C	8(G),H;A(F)(H*1),G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15084(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	ad;ac:
d
ad:
d

TEXT ·Fn15589(SB),$48-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);K	J,J;Y	a1;K	G,G;Y	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;K	D,D;AP	a0
B	m+0(FP),G
B	32(G),G
A	l0+8(FP),F
A	F,J;V(J)(G*1),J;K	J,J;Y	a1
A	l1+12(FP),H
A	H,M;V(M)(G*1),M;B	·_consts+832(SB),N;T	N,M;V(M)(G*1),M;R	a3;a0:
A	l0+8(FP),D
A D,r0+16(FP)
d
a1:X	D,D
A D,r0+16(FP)
d
a2:w	F;a3:V	BL,J;T	N,J;V(J)(G*1),J;I	J,M;Q	a6;I	H,F;Y	a7;X	J,J;R	a5;a4:w	J;a5:C(J)(F*1),S;A	S,S;V(S)(G*1),S;T	N,S;V(S)(G*1),S;C(J)(H*1),L;A	L,L;V(L)(G*1),L;C(L)(N*1),U;V(U)(G*1),U;I	U,S;Q	a6;C-1(D),S;I	J,S;Y	a9;K	L,L;Q	a4;R	a8;a6:C	1(F),J;V(J)(G*1),J;K	J,J;Q	a2;R	a1;a7:A	F,D
A D,r0+16(FP)
d
a8:A	F,D
A D,r0+16(FP)
d
a9:A	F,D
A D,r0+16(FP)
d

TEXT ·Fn15596(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
AQ	AL,(D);K	J,J;Y	a0;B	32(D),G;A	J,F;V(F)(G*1),F;K	F,F;Q	a2;A$1,D
A D,r0+16(FP)
d
a0:X	D,D
A D,r0+16(FP)
d
a1:A	F,D;A	J,F;A	D,J;a2:AK	DL,H;K	H,H;Aa	a3;A$1,D;R	a6;a3:A	F,H;j$224,F;I	F,$192;Q	a4;C	1(J),F;l	G,F;AK(F),F;I	F,$-64;AI	a7;A$2,D;R	a6;a4:A	H,F;j$240,H;I	H,$224;Q	a5;C	1(J),F;l	G,F;AK(F),F;I	F,$-65;AC	a9;C	2(J),F;l	G,F;AK(F),F;I	F,$-64;AI	a8;A$3,D;R	a6;a5:j$248,F;I	F,$240;Q	ae;C	1(J),F;l	G,F;AK(F),F;I	F,$-65;AC	ad;C	2(J),F;l	G,F;AK(F),F;I	F,$-65;AC	ac;C	3(J),F;l	G,F;AK(F),F;I	F,$-65;AC	ab;A$4,D;a6:C(D)(J*1),F;A	F,J;V(J)(G*1),J;K	J,J;Q	a1;R	aa;a7:X	D,D
A D,r0+16(FP)
d
a8:X	D,D
A D,r0+16(FP)
d
a9:X	D,D
A D,r0+16(FP)
d
aa:A$1,D
A D,r0+16(FP)
d
ab:X	D,D
A D,r0+16(FP)
d
ac:X	D,D
A D,r0+16(FP)
d
ad:X	D,D
A D,r0+16(FP)
d
ae:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn15598(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);K	J,J;Y	a2;K	G,G;Aa	a1;B	32(D),H;Y	a0;A	J,F;R	ab;a0:X	G,G;R	a4;a1:X	D,D;R	a3;a2:X	D,D;a3:
A D,r0+16(FP)
d
a4:B	·_consts+840(SB),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;k	N,H;Q	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,52a;B(F),H;C	1(G),J;r$-24;P	H;r$24
B	m+0(FP),G
B	32(G),H;I	40(G),$0;Q	a7;K	D,D;Q	a5;X	D,D;R	a3;a5:A	52a,M;K	M,M;Y	a6;A	D,48a;B	H,56a;A	D,J;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	48a,D;B	56a,H;A	52a,M;a6:C(M)(D*1),G;A	G,G;y$0,(H)(G*1);R	a3;a7:X	D,D
A D,r0+16(FP)
d
a8:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:AH	G;A	S,J;ab:A	J,M;V(H)(M*1),M;K	M,M;Y	af;AK	DIB,N;C	1(J),S;K	N,N;AI	ae;AA$6,M;z	ae;R	ad;ac:T	M,M;A	N,S;ad:A	S,N;V(H)(N*1),N;K	N,N;Y	ae;C	1(S),N;AA$5,M;AF	ac;A	N,S;ae:I	G,$1;AC	aa;R	ag;af:t	F,J;K	J,J;A$0,G;AJ	J,G;A	F,J;R	a4;ag:A	S,J;R	af

TEXT ·Fn15657(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;A(H)(F*1),H;I	H,$9141379;Y	a1;K	H,H;Q	a0;A$-1,D;R	a2;a0:A$9141379,D;R	b8;a1:X	D,D;a2:K	D,D;Q	a4;T$44,J;A(J)(F*1),J;K	J,J;Y	a3;X	D,D;X	H,H;R	a7;a3:X	D,D;R	a5;a4:X	D,D;a5:
A D,r0+16(FP)
d
a6:A	M,D;A	J,N;A	H,J;A	N,H;a7:C	36(J),M;A(M)(F*1),M;K	M,M;Y	a8;A	J,N;A	H,J;A	D,M;R	ap;a8:C	8(J),M;A(M)(F*1),M;I	M,$8506380;Y	aa;K	M,M;Q	a9;A$-1,N;R	ab;a9:A	M,N;A$8506380,S;R	b5;aa:X	N,N;ab:K	N,N;Y	aq;I	M,$8483064;Y	ad;K	M,M;Q	ac;A$-1,N;R	ae;ac:A	M,N;A$8483064,S;R	b2;ad:X	N,N;ae:K	N,N;A	J,N;s	H,J;I	M,$8438028;Y	ag;K	M,M;Q	af;A$-1,H;R	ah;af:A$8438028,H;R	az;ag:X	H,H;ah:K	H,H;Y	ai;A	D,M;R	ap;ai:C	12(N),H;A(H)(F*1),H;K	H,H;Q	aj;A	D,M;R	ap;aj:C	4(H),M;A(M)(F*1),M;I	M,$3;Y	ak;A	D,M;R	ap;ak:C	24(H),M;A(M)(F*1),M;K	M,M;Y	al;A	D,M;R	ap;al:T$40,H;A(H)(F*1),H;I	H,$8924402;Y	an;K	H,H;Q	am;A$-1,H;R	ao;am:A$8924402,M;R	aw;an:X	H,H;ao:K	H,H;A$1,M;s	D,M;ap:C	24(N),H;A(H)(F*1),H;K	H,H;Q	a6;R	as;aq:X	D,D;ar:A	G,G;A	D,(F)(G*1);A	J,D;R	a5;as:K	M,M;Q	at;X	D,D;R	a5;at:K	J,J;Q	au;X	D,D;R	a5;au:A$1,D;R	ar;av:w	H;w	M;aw:A	H,S;V(S)(F*1),S;B	·_consts+832(SB),L;T	L,S;V(S)(F*1),S;A	M,U;V(U)(F*1),U;T	U,L;V(L)(F*1),L;t	L,S;K	S,S;Q	ax;K	U,U;Q	av;R	an;ax:A	S,H;R	ao;ay:w	M;w	H;az:A	M,S;V(S)(F*1),S;B	·_consts+832(SB),L;T	L,S;V(S)(F*1),S;A	H,U;V(U)(F*1),U;T	U,L;V(L)(F*1),L;t	L,S;K	S,S;Q	b0;K	U,U;Q	ay;R	ag;b0:A	S,H;R	ah;b1:w	M;w	S;b2:A	M,L;V(L)(F*1),L;B	·_consts+832(SB),U;T	U,L;V(L)(F*1),L;A	S,W;V(W)(F*1),W;T	W,U;V(U)(F*1),U;t	U,L;K	L,L;Q	b3;K	W,W;Q	b1;A	N,M;R	ad;b3:A	N,M;A	L,N;R	ae;b4:w	M;w	S;b5:A	M,L;V(L)(F*1),L;B	·_consts+832(SB),U;T	U,L;V(L)(F*1),L;A	S,W;V(W)(F*1),W;T	W,U;V(U)(F*1),U;t	U,L;K	L,L;Q	b6;K	W,W;Q	b4;A	N,M;R	aa;b6:A	N,M;A	L,N;R	ab;b7:w	H;w	D;b8:A	H,M;V(M)(F*1),M;B	·_consts+832(SB),N;T	N,M;V(M)(F*1),M;A	D,S;V(S)(F*1),S;T	S,N;V(N)(F*1),N;t	N,M;K	M,M;Q	b9;K	S,S;Q	b7;R	a1;b9:A	M,D;R	a2

TEXT ·Fn15838(SB),$48-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	64(J),H;A(H)(F*1),H;K	H,H;Y	a0;A	H,M;A(M)(F*1),M;K	M,M;AP	a0;T$8,H;A(H)(F*1),H;A	H,G;A$1000000,N;A$-1,S;X	L,L;R	a2;a0:
d
a1:T$4,H;A	S,W;A	L,S;A	W,L;a2:A	H,U;A(U)(F*1),U;K	U,U;Q	a3;A$100000,U;A	S,W;A	L,S;A	W,L;R	a8;a3:C	4(U),W;A(F)(W*1),W;K	W,W;Y	a5;I	S,$-1;AY	R11B;V	R11B,U;I	N,$100000;SETGT	R12B;V	R12B,W;AD	U,W;K	W,W;A$100000,U;s	U,N;Y	a4;A	L,S;R	a8;a4:A	S,W;A	L,S;A	W,L;R	a8;a5:T$16,U;A(U)(F*1),U;I	S,$-1;AY	R12B;V	R12B,W;I	N,U;SETGT	R13B;V	R13B,Z;AD	W,Z;K	Z,Z;s	U,N;Y	a6;A	L,S;R	a7;a6:A	S,U;A	L,S;A	U,L;a7:A$100000,U;a8:w	S;I	M,S;Q	a1;I	L,M;z	a0
B	D,m+0(FP)
C(G)(L*4),H;A	H,H;A(H)(F*1),H;C	60(J),M;A	H,(F)(M*1);A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15836(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a0
d

TEXT ·Fn1592(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;K	J,J;Q	a0;X	H,H;R	a2;a0:A	J,H;A(H)(F*1),H;K	H,H;Q	a1;X	H,H;R	a2;a1:A	H,H;A(H)(F*1),H;a2:
B	D,m+0(FP)
K	H,H;Y	aa;C	4(H),N;A(N)(F*1),N;I	N,$8;AO	a8;C	8(G),S;V(S)(F*1),S;I	S,$1;Q	a3;A$28094516,G;a3:
A	J,l0+8(FP)
A	G,S;E	N,G;A$1,L;u	G,L;A(S)(F*1),G;K$408,L;Q	a7;A	H,52a;A	G,48a;I	N,$1;Y	a5;I	N,$2;Q	a8;A	H,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn1305(SB)
B	m+0(FP),D
I	40(D),$0;Q	ab;B	32(D),G
A	l0+8(FP),F
C	4(F),H;A(G)(H*1),H;K	H,H;Q	a4;A	52a,H;R	a5;a4:T$24,H;V(H)(G*1),G;I	G,$2;Y	a6;A	52a,H;a5:A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn1784(SB)
B	m+0(FP),D
I	40(D),$0;Q	ab;B	32(D),F;A	48a,G;A	52a,H;R	a7;a6:A	52a,J;B D,(f);A J,8a;P ·gcasmFwdFn1784(SB)
B	m+0(FP),D
I	40(D),$0;Q	ab;B	32(D),F;A	48a,J;C	16(J),H;A(H)(F*1),G;T$20,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15385(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	ab;A	52a,J;A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15399(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	ab;B	32(F),F
A	l0+8(FP),J
R	a8;a7:C	16(G),N;A(F)(N*1),M;T$20,G;A	H,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn15428(SB)
B	m+0(FP),F
I	40(F),$0;Q	ab;B	32(F),F
A	l0+8(FP),J
a8:C	4(J),G;A(F)(G*1),G;K	G,G;Y	a9;T$8,G;A(F)(G*1),J;I	J,$-1;Y	a9;w	J;A	J,(F)(G*1);a9:X	D,D
A D,r0+16(FP)
d
aa:A$11,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;Y	ac;ab:X	D,D
A D,r0+16(FP)
d
ac:A$-1,D
A D,r0+16(FP)
d

TEXT ·Fn15943(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;t	H,F;B	32(D),H;I	F,$65536;Aa	a0;C-32(M),F;A	F,80(D);K	G,G;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
R	a5;a0:P Hp16(SB);a1:AT	D,D;R	a1;a2:X	G,G;a3:T$32,80(D);A	G,D
A D,r0+16(FP)
d
a4:A	F,G;a5:C	12(G),F;A(F)(H*1),F;K	F,F;Y	a7;A	G,52a;A	F,M;A(H)(M*1),M;C-6(M),N;I	N,$2;AO	a6;T$12,F;A	80(D),M;A	96(D),N;A	M,S;t	N,M;A(H)(F*1),F;I	M,$65536;Aa	a8;C-32(S),M;A	M,80(D);K	F,F;Q	al;R	aj;a6:I	M,$17;Q	a7;I	J,F;Y	a3;C	28(F),M;A(H)(M*1),N;AA$0,N;AF	a7;T$12,F;A(H)(F*1),F;K	F,F;Y	a7;AD$1,N;A	N,(H)(M*1);T$12,F;A	80(D),N;A	96(D),S;A	N,L;t	S,N;A(H)(F*1),F;I	N,$65536;Aa	a9;C-32(L),N;A	N,80(D);K	F,F;Y	ab;A	M,60a;R	ad;a7:C	8(G),F;A(F)(H*1),F;K	F,F;Q	a4;R	a2;a8:P Hp16(SB);R	ai;a9:P Hp16(SB);aa:AT	D,D;R	aa;ab:X	F,F;ac:T$32,80(D);X$1,(H)(M*1);K	F,F;Y	a7;A	F,G;R	a3;ad:C	12(F),N;A(N)(H*1),N;K	N,N;Y	af;A	F,48a;A	N,S;A(H)(S*1),S;C-6(S),L;I	L,$2;AB	ae;I	S,$17;Q	af;I	J,N;Y	ac;C	28(N),S;A(H)(S*1),L;AA$0,L;AF	af;T$12,N;A(H)(N*1),N;K	N,N;Y	af;A	S,56a;AD$1,L;A	L,(H)(S*1);C	12(N),F;A(H)(F*1),G;B D,(f);A J,8a;A G,12a;P ·Fn15943(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,M;X$1,(H)(M*1);K	D,D;Q	ag;B	F,D;A	52a,G;A	48a,F
A	l0+8(FP),J
A	60a,M;R	af;ae:C	12(N),F;A(H)(F*1),G;B D,(f);A J,8a;A G,12a;P ·Fn15943(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Q	ah;B	F,D;A	52a,G;A	48a,F
A	l0+8(FP),J
A	60a,M;af:T$8,F;A(F)(H*1),F;K	F,F;Q	ad;R	ab;ag:A	52a,G
A	l0+8(FP),J
A	60a,M;A	D,F
B	m+0(FP),D
R	ac;ah:A	52a,G
A	l0+8(FP),J
A	60a,M;A	D,F
B	m+0(FP),D
R	ac;ai:R	ai;aj:X	F,F;ak:T$32,80(D);K	F,F;Y	a7;A	F,G;R	a3;al:C	12(F),M;A(M)(H*1),M;K	M,M;Y	an;A	F,44a;A	M,N;A(H)(N*1),N;C-6(N),S;I	S,$2;AB	am;I	N,$17;Q	an;I	J,M;Y	ak;C	28(M),N;A(H)(N*1),S;AA$0,S;AF	an;T$12,M;A(H)(M*1),M;K	M,M;Y	an;A	N,60a;AD$1,S;A	S,(H)(N*1);C	12(M),F;A(H)(F*1),G;B D,(f);A J,8a;A G,12a;P ·Fn15943(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	60a,M;X$1,(H)(M*1);K	D,D;Q	ao;B	F,D;A	52a,G;A	44a,F
A	l0+8(FP),J
R	an;am:C	12(M),F;A(H)(F*1),G;B D,(f);A J,8a;A G,12a;P ·Fn15943(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Q	ap;B	F,D;A	52a,G;A	44a,F
A	l0+8(FP),J
an:T$8,F;A(F)(H*1),F;K	F,F;Q	al;R	aj;ao:A	52a,G
A	l0+8(FP),J
A	D,F
B	m+0(FP),D
R	ak;ap:A	52a,G
A	l0+8(FP),J
A	D,F
B	m+0(FP),D
R	ak

TEXT ·Fn16289(SB),$80-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),S;A	96(D),L;A	S,U;t	L,S;B	32(D),L;I	S,$65536;AI	a0;P Hp16(SB);R	ac;a0:C-32(U),S;A	S,80(D);K	J,J;Q	a1;A$-1,G;R	a5;a1:A	J,S;A(S)(L*1),S;K	S,S;Y	a2;A$-1,G;R	a5;a2:
B	D,m+0(FP)
C	128(J),S;A(S)(L*1),S;K	S,S;Y	a3;C	136(J),S;A(S)(L*1),S;K	S,S;Q	a3;C	56(J),S;l	L,S;E(S),S;B	64(D),L;k	L,S;AB	ab;B	56(D),L;AE$4,S;B(L)(S*1),U;B	8(L)(S*1),F;B	Ty2(SB),S;k	U,S;Q	aa
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
B(F),G;r$-40;P	G;r$40
B	m+0(FP),G
I	40(G),$0;Q	a7;K	D,D;Aa	a9;Y	a6;B	G,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
a3:I	H,$16385;AF	a4;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$9129733,J;A$33,G;A$8581123,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$20,J;A$334,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Q	a7;B	F,G;A$-1,D;R	a9;a4:B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16661(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;A	D,G;B	F,D;a5:A	G,F;B	D,G;A	F,D;R	a9;a6:B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$9129733,J;A$27,G;A$8581123,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$20,J;A$229,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:X	D,D
A D,r0+32(FP)
d
a8:B	F,G;A$-1,D;a9:T$32,80(G)
A D,r0+32(FP)
d
aa:B	U,D;B	S,J;B	Ty3(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:R	ac

TEXT ·Fn16345(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);C	4(J),N;A(N)(F*1),N;C-4(H),S;A$0,(F)(S*1);C	980(N),L;A(L)(F*1),L;K	L,L;Y	a0;C	976(N),U;A(U)(F*1),U;R	ac;a0:X	G,G;a1:
B	D,m+0(FP)
A	H,64a;A	S,76a;K	G,G;Q	a2;X	G,G;R	a8;a2:
A	J,l0+8(FP)
A	G,72a;A	N,H;A(H)(F*1),J;C	8(G),H;A(H)(F*1),G;C	672(N),H;A(H)(F*1),M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18620(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;K	D,D;Q	a3;B	F,D;X	G,G;R	a8;a3:A	D,68a;A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn18609(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a9;K	D,D;AC	a4;B	G,D;A	76a,F;R	a7;a4:B	32(G),F;A	72a,H;T$4,H;A(H)(F*1),F;B	G,D;A	68a,J;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18089(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;K	D,D;AC	a5;B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A$9134262,J;A$5449,G;A$8687417,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9
A	l0+8(FP),J
A$80,G;A$524294,M;X	H,H;A	H,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A	76a,F;R	a7;a5:A	64a,G;T$-4,G;B	F,D;A	68a,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18614(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;K	D,D;AP	a6;B	F,D;A	76a,F;R	a7;a6:B	32(F),G;A	76a,H;A(H)(G*1),J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;B	32(D),G;A	76a,F;A$0,(G)(F*1);a7:A	68a,G;a8:A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn18622(SB)
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:X	D,D
A D,r0+16(FP)
d
aa:B	32(G),F;A	76a,J;A(J)(F*1),D;A	64a,F;A	F,80(G)
A D,r0+16(FP)
d
ab:AH	L;T$40,U;ac:C	16(U),W;A	W,W;n(F)(W*1),W;I	G,W;Y	ad;I	L,$1;Q	ab;X	G,G;R	a1;ad:A	U,G;R	a1

TEXT ·Fn16582(SB),$160-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),W;A	W,140a;C-144(W),Z;A	Z,80(D);C	1896(J),Z;A(Z)(F*1),Z;T$784,Z;V(F)(Z*1),F;AA$0,F;z	a2
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn16317(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Y	a0;A	140a,G;C-128(G),N;A	N,148a;C-132(G),H;B	F,D
A	l0+8(FP),J
A	N,G;A$128,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn16497(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Y	a0;B	32(F),W;A	140a,Z;T$-132,Z;A	Z,144a;A(Z)(W*1),N;A$0,72a
A	l2+16(FP),W
A	W,76a
A	l3+20(FP),W
A	W,80a
A	l1+12(FP),W
A	W,84a;B$4294967344,W;B	W,88a;B	F,D
A	l0+8(FP),J
A$8510597,G;A$22,M;A	148a,H;X	S,S;A	S,L;A	S,U;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;A U,36a;A 72a,W;A W,40a;A 76a,W;A W,44a;A 80a,W;A W,48a;A 84a,W;A W,52a;A 88a,W;A W,56a;A 92a,W;A W,60a;P ·gcasmFwdFn16580(SB);E 64a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Q	a1;a0:X	D,D;R	a7;a1:B	32(F),H;A	144a,M;A(M)(H*1),G;B	F,D;A	148a,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G;R	a6;a2:A$32,72a;A	M,76a;A	H,80a;A	G,84a;B$4294967344,F;B	F,88a;C	260(J),H;C	228(J),U;A$8510606,G;A$13,M;A$32,N;X	S,S;A	S,L;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;A U,36a;A 72a,W;A W,40a;A 76a,W;A W,44a;A 80a,W;A W,48a;A 84a,W;A W,52a;A 88a,W;A W,56a;A 92a,W;A W,60a;P ·gcasmFwdFn16580(SB);E 64a,D
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:X	D,D
A D,r0+32(FP)
d
a4:K	D,D;Q	a5;X	D,D;R	a7;a5:B	32(F),G;a6:
A	l4+24(FP),J
A	J,J;A$48,(G)(J*1);A$1,D;a7:A	140a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn16682(SB),$88-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	N,N;A$0,(F)(N*1);C	12(M),N;C	2492(J),S;A	H,H;A(N)(F*1),N;A	N,72a;A(F)(S*1),F;A	F,76a;A	G,J;B	H,G;A$1,M;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Y	a2;B	32(F),H
A	l2+16(FP),N
T$4,N;A(H)(N*1),G;B	F,D
A	l1+12(FP),J
A$2,M;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Y	a2;B	32(F),H
A	l0+8(FP),N
T$32,N;n(H)(N*1),G;B	F,D
A	l1+12(FP),J
A$2,M;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Y	a2
A	l0+8(FP),G
T$2454,G;B	F,D
A	l1+12(FP),J
A$6,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18872(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Y	a2;B	F,D
A	l1+12(FP),J
A$2,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18859(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Y	a2;B	32(F),H
A	l0+8(FP),N
C	2484(N),S;A(S)(H*1),G;K	G,G;Y	a0;B	F,D
A	l1+12(FP),J
X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18855(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Y	a2
A	l0+8(FP),N
a0:A	72a,G;C	1024(G),H;A	76a,S;K	S,S;s	H,G;K	G,G;Q	a1;A$1,D;R	a5;a1:B	F,D
A	l1+12(FP),J
A	l4+24(FP),M
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18856(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;K	D,D;Y	a2;A$1,D;R	a5;a2:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A$9128932,J;A$663,G;A$8677778,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3
A	l0+8(FP),J
A$80,G;A$786691,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16699(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:X	D,D
A D,r0+32(FP)
d
a4:X	D,D;a5:
A D,r0+32(FP)
d

TEXT ·Fn16811(SB),$88-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;C	2244(J),H;A(H)(F*1),N;K	N,N;Y	a7
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,76a;I	M,$128;Q	a0;C	60(J),N;A(N)(F*1),N;K	N,N;Q	a0;C	2284(J),N;A(N)(F*1),N;K	N,N;Y	a0;C	2436(J),N;A(N)(F*1),F;K	F,F;Q	a0;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn16749(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;I	D,$2;AF	a6;B	F,D
A	l1+12(FP),G
a0:A	G,J;A$44,G;A$2,M;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Y	a2;B	F,D
A	l1+12(FP),J
A$2,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18859(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Y	a2;B	32(F),N
A	l0+8(FP),S
T$2240,S;A(S)(N*1),G;A	76a,S;A(S)(N*1),M;B	F,D
A	l1+12(FP),J
A$2,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18873(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Y	a2;B	F,D
A	l1+12(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn18860(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a4;K	D,D;Y	a1;B	32(G),F;A$1,D;R	a3;a1:B	G,F;a2:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;A$9121362,J;A$969,G;A$8957447,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4
A	l0+8(FP),J
A$80,G;A$786691,M;X	H,H;A	H,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;B	D,G;X	D,D;a3:A	D,72a
A	l0+8(FP),H
T$2240,H;A	H,76a;A(F)(H*1),J;B	G,D;A$9121362,G;A$975,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+32(FP)
d
a5:B	32(F),G;A	76a,F;B$0,(G)(F*1);A	72a,D;a6:
A D,r0+32(FP)
d
a7:A$2,D
A D,r0+32(FP)
d

TEXT ·Fn16817(SB),$72-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;C	8(G),H;A(F)(H*1),M;I	M,$1;Q	a2;A	G,G;A(F)(G*1),M;A	M,N;V(F)(N*1),N;A$0,(F)(H*1);C	1(M),H;A	H,(F)(G*1);C-1(N),G;V	CL,G;I	G,$4;z	a1;C	2252(J),G;V(F)(G*1),G;I	G,N;Y	a0;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A$9121362,J;A$1667,G;A$8762574,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3
A	l0+8(FP),J
A$47,G;A$232,M;X	H,H;A	H,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;X	D,D
A D,r0+32(FP)
d
a0:C	1896(J),G;A(G)(F*1),G;T$768,G;y	R8B,(F)(G*1);A$1,D
A D,r0+32(FP)
d
a1:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A$9121362,J;A$1655,G;A$8762574,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3
A	l0+8(FP),J
A$47,G;A$232,M;X	H,H;A	H,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;X	D,D
A D,r0+32(FP)
d
a2:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A$9121362,J;A$1648,G;A$8762574,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3
A	l0+8(FP),J
A$50,G;A$110,M;X	H,H;A	H,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:X	D,D
A D,r0+32(FP)
d
a4:X	D,D
A D,r0+32(FP)
d

TEXT ·Fn16821(SB),$72-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AQ	AL,(D);I	M,$16384;Y	a7
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;C	2096(J),H;A(H)(F*1),H;I	H,$1;Q	a4;C	12(J),H;A(H)(F*1),H;C	116(H),S;A(S)(F*1),S;T$40,S;V(F)(S*1),S;AA$3,S;AF	a1;A	H,H;A(H)(F*1),H;I	H,$772;SETGE	R9B;V	R9B,S;I	H,$65536;AR	SIB;V	SIB,H;K	S,H;Q	a0;T$8,G;A(F)(G*1),G;K	G,G;Q	a3;R	a2;a0:A	G,M;A	N,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16922(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;R	a8;a1:T$8,G;A(F)(G*1),G;K	G,G;Q	a3;a2:C	2108(J),G;A$1,(F)(G*1);A$1,D
A D,r0+32(FP)
d
a3:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A$9121362,J;A$1797,G;A$8461612,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5
A	l0+8(FP),J
A$50,G;A$110,M;X	H,H;A	H,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;X	D,D
A D,r0+32(FP)
d
a4:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A$9121362,J;A$1793,G;A$8461612,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5
A	l0+8(FP),J
A$110,G;A	G,M;X	H,H;A	H,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+32(FP)
d
a6:X	D,D
A D,r0+32(FP)
d
a7:A$1,D;a8:
A D,r0+32(FP)
d

TEXT ·Fn16874(SB),$88-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),M;A	96(D),N;A	M,S;t	N,S;I	S,$65536;AI	a0;P Hp16(SB);R	aa;a0:B	32(D),N;C-16(M),S;A	S,80(D);C	904(J),S;A(N)(S*1),L;A$0,(N)(S*1);K	L,L;Q	a1;A$2,G;R	a7;a1:C	4(J),L;A(L)(N*1),L;C	436(L),U;A(U)(N*1),U;K	U,U;Q	a2;A$2,G;R	a7;a2:C	32(J),W;T$440,L;B	64(D),Z;E	U,U;A(W)(N*1),W;A(L)(N*1),H;k	Z,U;AB	a9;B	56(D),N;AE$4,U;B(N)(U*1),L;B	8(N)(U*1),F;B	Ty6(SB),N;k	L,N;Q	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,72a;A	S,76a;B(F),N;C-4(M),G;T$-8,M;A	W,J;r$-40;P	N;r$40
B	m+0(FP),N
I	40(N),$0;Q	a5;K	D,D;Y	a3;B	N,D;A	72a,M;A$2,G;R	a7;a3:B	N,D
A	l1+12(FP),J
A$13172,G;A$2,M;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn18870(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;K	D,D;Y	a4;B	32(F),N;A	72a,S;C-4(S),L;A(L)(N*1),G;T$-8,S;A(S)(N*1),M;B	F,D
A	l1+12(FP),J
A$2,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18873(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;K	D,D;Y	a4;B	32(F),G;A	76a,J;A$1,(G)(J*1);B	F,D;A	72a,M;A$1,G;R	a7;a4:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A$9123752,J;A$1821,G;A$8861570,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5
A	l0+8(FP),J
A$80,G;A$786691,M;X	H,H;A	H,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+32(FP)
d
a6:B	F,D;A	72a,M;X	G,G;a7:A	M,80(D);A	G,D
A D,r0+32(FP)
d
a8:B	L,D;B	N,J;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:AT	D,D;R	aa

TEXT ·Fn16965(SB),$80-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),S;A	S,56a;C-96(S),L;A	L,80(D);C-4(S),L;A	L,68a;A	M,(F)(L*1);C-84(S),M;A$254,(F)(M*1);K	G,G;Q	a2;A$0,(F)(L*1);X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn16317(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a0;X	D,D;R	aa;a0:A	56a,G;C-80(G),N;A	N,64a;C-4(G),H;B	F,D
A	l0+8(FP),J
A	N,G;A$64,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn16497(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a1;X	D,D;R	aa;a1:B	F,D
A	l0+8(FP),J
A	64a,G;a2:A	G,60a;B D,(f);A J,8a;P ·gcasmFwdFn16314(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;K	D,D;Q	a3;B	G,F;X	D,D;R	aa;a3:B	32(G),F;A	68a,H;A(H)(F*1),H;A	56a,N;C-81(N),S;y	SIB,(F)(S*1);C-84(N),F;B	G,D
A	l0+8(FP),J
A	F,G;A$4,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16316(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a4;X	D,D;R	aa;a4:B	32(F),H;A	68a,N;A(N)(H*1),M;B	F,D
A	l0+8(FP),J
A	60a,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16316(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a5;X	D,D;R	aa;a5:
A	l3+20(FP),G
K	G,G;Y	a9;B	F,D
A	l0+8(FP),J
A	l4+24(FP),M
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16316(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a6;X	D,D;R	aa;a6:B	32(F),H
A	l0+8(FP),J
C	172(J),N;A(N)(H*1),N;T$4,N;A(N)(H*1),G;C	600(J),N;A(N)(H*1),M;T$4,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn16316(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:X	D,D
A D,r0+32(FP)
d
a8:K	D,D;Q	a9;X	D,D;R	aa;a9:A$1,D;aa:A	56a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn17150(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),M;A	M,80(D);C-4(H),M;A$0,(F)(M*1);A	J,N;A$0,(F)(N*1);C-8(H),S;A$0,(F)(S*1);K	G,G;Q	a0;A$1,G;R	a7;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,56a;A	M,68a;B	N,72a;A	S,64a;A	G,J;A$9420218,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;K	D,D;Y	a1;B	F,D;A	56a,H;A$1,G;R	a7;a1:A	56a,J;T$-4,J;B	F,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn17147(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),H;A	68a,N;A(N)(H*1),J;A	J,60a;K	D,D;Q	a2;X	M,M;R	a4;a2:A	56a,M;T$-8,M;B	F,D;A$24126696,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17060(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),H;A	64a,N;A(N)(H*1),M;K	D,D;Y	a4;B	F,D;A$911,J;A$16,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17142(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),G;B	72a,H;A	D,(G)(H*1);K	D,D;Q	a3;A	64a,N;A(N)(G*1),M;R	a4;a3:A	64a,N;A$0,(G)(N*1);X	M,M;a4:B	F,D;A	M,J;B D,(f);A J,8a;P ·gcasmFwdFn17052(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A	60a,J;A$24126696,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn17094(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:B	32(F),G;B	72a,J;A(G)(J*1),G;K	G,G;AR	CL;V	CL,G;B	F,D;A	56a,H;a7:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn17265(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);A$8,J;A$9126314,G;A$111,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;K	D,D;Q	a0;X	D,D;R	a3;a0:A	D,60a;B	F,D;A$16,J;A$9124351,G;A$35,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),H;K	D,D;Y	a1;C	12(D),N
A	l1+12(FP),S
A	S,(H)(N*1);K	D,D;a1:A	60a,J;A	J,N;A	D,(H)(N*1);Q	a2;B	F,D;A$9126314,G;A$116,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;X	D,D
A D,r0+16(FP)
d
a2:B	N,64a;B	F,D;A$16,J;A$9126314,G;A$119,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),G;A	60a,H;C	4(H),M;A	D,(G)(M*1);B	64a,M;A(G)(M*1),J;K	D,D;Y	a4;C	8(J),F;B(F)(G*1),F;C	8(D),M;B	F,(G)(M*1);A	J,F;B(F)(G*1),F;A	D,J;B	F,(G)(J*1)
A	l0+8(FP),F
C	36(F),J;A$-1,(G)(J*1);C	20(F),J;B$4294967297,M;B	M,(G)(J*1);C	40(F),J;A	H,(G)(J*1);T$28,F;AD$4096,(G)(F*1);A$1,D;a3:
A D,r0+16(FP)
d
a4:B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn17401(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A	60a,J;A$9126314,G;A$121,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn17272(SB),$72-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AQ	AL,(D);K	G,G;Q	a0;X	D,D;R	a6;a0:K	M,M;AC	a1;X	D,D;R	a6;a1:
B	D,m+0(FP)
B	32(D),F;C	28(J),H;A	H,60a;j$-2049,(F)(H*1);B	·_consts+304(SB),H;A$0,(F)(H*1);C	36(J),H;A(H)(F*1),J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14034(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;B	32(F),G;A	60a,F;A(F)(G*1),J;j$-16,J;A	J,(G)(F*1);C	1(D),H;I	H,$1;AO	a7;B	·_consts+304(SB),H;A(G)(H*1),H;C-6(H),M;I	M,$21;AC	a2;I	M,$1;AB	a3;I	M,$20;AI	a3;R	a4;a2:I	H,$53;Y	a3;I	H,$65;Q	a4;a3:AD$9,J;A	J,(G)(F*1)
A D,r0+24(FP)
d
a4:K	D,D;Y	a5;A$-1,D;R	a6;a5:AD$2048,J;A	J,(G)(F*1);X	D,D;a6:
A D,r0+24(FP)
d
a7:
A D,r0+24(FP)
d
a8:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn17359(SB),$88-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AQ	AL,(D);A	N,J;B D,(f);A J,8a;P ·gcasmFwdFn17286(SB)
B	m+0(FP),D
I	40(D),$0;Q	ad
A	l4+24(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn17288(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	ad;K	D,D;Q	a0;B	32(G),G;X	D,D;R	a9;a0:A	D,76a
A	l2+16(FP),M
A	l1+12(FP),F
I	M,F;Q	a1;A	D,J
A	l4+24(FP),M
B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17391(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ad;K	D,D;Q	a2;B	32(F),G;X	D,D;R	a9;a1:A	D,J
A	l4+24(FP),H
B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17381(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ad;K	D,D;Q	a2;B	32(F),G;X	D,D;R	a9;a2:
A	l3+20(FP),H
A	l0+8(FP),G
I	H,G;Q	a3;B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	ad;A$9132309,J;A$22,G;A$9000425,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	ad;A$3,J;A$524550,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Q	ad;B	32(F),G;R	a8;a3:B	F,D;X	J,J;A	76a,M
A	l4+24(FP),N
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn17297(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	ad;B	32(F),H;K	D,D;Q	a4;B	H,G;R	a8;a4:
A	l0+8(FP),G
C	12(G),N;A(N)(H*1),N;K	N,N;Q	a5;B	H,G;A$1,D;R	a9;a5:
A	l3+20(FP),M
C	12(M),N;A(N)(H*1),H;K	H,H;Y	a6;B	F,D;A	G,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17351(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ad;B	32(F),G;R	a7;a6:B	F,D;A	G,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17348(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ad;B	32(F),G;a7:K	D,D;Y	a8;A$1,D;R	a9;a8:X	D,D;a9:
A	l4+24(FP),F
K	F,F;Y	ae;C	36(F),J;A(G)(J*1),H;K	H,H;Q	ac;C	24(F),J;A(G)(J*1),H;C-1(H),M;A	M,(G)(J*1);C	32(F),J;A(G)(J*1),M;C	20(F),N;A(G)(N*1),N;C(N)(H*4),H;C-4(H),H;A	H,H;A(G)(H*1),H;I	H,M;z	af;A	M,N;t	H,M;C	12(F),S;A(G)(S*1),L;A	L,U;t	M,L;A	L,(G)(S*1);C-1(U),S;j$15,S;AA$0,M;z	ab;AH	M;K	S,S;Y	aa;AH	S;R	ab;aa:C	4(F),L;A(G)(L*1),U;T$320,U;A(G)(U*1),U;A	U,(G)(L*1);A$15,S;ab:C	1(H),L;I	N,L;Q	ah;R	af;ac:C-1(H),F;A	F,(G)(J*1);R	ae;ad:X	D,D
A D,r0+32(FP)
d
ae:
A D,r0+32(FP)
d
af:T$40,F;A$0,(G)(F*1);A	H,(G)(J*1);R	ae;ag:T$-2,M;A	N,S;ah:K	S,S;Q	ai;C	4(F),N;A(G)(N*1),S;T$320,S;A(G)(S*1),S;A	S,(G)(N*1);A$15,N;R	aj;ai:C-1(S),N;aj:K	N,N;Y	ak;AH	N;R	al;ak:C	4(F),S;A(G)(S*1),L;T$320,L;A(G)(L*1),L;A	L,(G)(S*1);A$15,N;al:I	M,$2;Q	ag;R	af

TEXT ·Fn17385(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;I	G,J;Y	a1;C	12(G),H;A(H)(F*1),H;C	12(J),M;A	H,(F)(M*1);C	4(G),H;A	H,44a;A(F)(H*1),G;w	G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn17313(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;K	D,D;Y	a0;B	32(F),G;A	44a,F;A(G)(F*1),F
A	l0+8(FP),J
C	4(J),H;A	F,(G)(H*1);R	a2;a0:X	D,D
A D,r0+16(FP)
d
a1:C	4(G),H;A	H,44a;A(F)(H*1),G;w	G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn17313(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;K	D,D;Y	a4;B	32(F),G;A	44a,J;A(G)(J*1),F
A	l0+8(FP),J
a2:A	J,H;A(H)(G*1),H;K	F,F;AP	a3
A	l1+12(FP),F
A	F,M;A(M)(G*1),M;X	D,D;X	N,N;R	a8;a3:X	D,D;R	a6;a4:X	D,D
A D,r0+16(FP)
d
a5:X	D,D
A D,r0+16(FP)
d
a6:A	H,F;A	D,(G)(F*1);C	4(J),F;T	D,(G)(F*1);A$1,D
A D,r0+16(FP)
d
a7:T$4,M;A	S,D;a8:A	M,S;A(G)(S*1),S;A	H,L;C(S)(S*1),U;AD	U,D;A	D,(G)(L*1);T$4,H;q$31,S;w	N;C	4(F),L;A(G)(L*1),L;I	L,N;AC	a7;A	S,D;R	a6

TEXT ·Fn17575(SB),$104-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);B D,(f);P ·gcasmFwdFn19435(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a8;K	D,D;Y	a0;B	32(G),F;C	24(D),H;A$11099,(F)(H*1);K	D,D;a0:Y	a1;A	D,68a;B	G,D;A$12,J;A$9128498,G;A$193,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;Q	a2;A	68a,D;B	F,G;a1:A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn19439(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;X	G,G;R	a7;a2:A	D,72a;B	F,D
A	l1+12(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	1(D),J;A	J,64a
B	m+0(FP),D
A$9128498,G;A$196,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),G
I	40(G),$0;Q	a8;B	32(G),F;A	72a,H;A	H,N;B	N,80a;A	D,(F)(N*1);K	D,D;Y	a6;A	60a,S;I	S,$-1;Y	a3;B	F,88a;A	D,J;A	64a,M;B	G,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),G
B	88a,F;A	72a,H;a3:C	8(H),M;A	68a,N;A	N,(F)(M*1);C	4(H),M;A$0,(F)(M*1)
A	l0+8(FP),M
T$8,M;A	M,76a;A(M)(F*1),J;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18714(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;Y	a4;B	F,G;R	a6;a4:B	32(F),G;A	76a,H;A(H)(G*1),H;T$56,H;A(G)(H*1),G;K	G,G;AC	a5;A	72a,D;R	aa;a5:B	F,G;a6:B	G,D;A	68a,J;B D,(f);A J,8a;P ·gcasmFwdFn19439(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;B	32(D),F;B	80a,H;A(H)(F*1),J;A$9128498,G;A$211,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;A	72a,G;a7:A	G,J;A$9128498,G;A$212,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:X	D,D
A D,r0+16(FP)
d
a9:X	D,D;aa:
A D,r0+16(FP)
d

TEXT ·Fn17726(SB),$64-12
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),N;A	H,S;t	N,H;B	32(D),N;I	H,$65536;AI	a0;P Hp16(SB);R	aa;a0:C-32(S),H;A	H,80(D);K	J,J;Y	a5;C	28(J),H;A(H)(N*1),S;C-1(S),L;A	L,(N)(H*1);I	S,$1;AC	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	J,H;A(H)(N*1),H;K	H,H;Y	a1;T$12,H;A(H)(N*1),H;K	H,H;Y	a1;B	64(D),M;E	H,H;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty8(SB),H;k	N,H;Q	a8;B(F),G;r$-24;P	G;r$24
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),N
A	l0+8(FP),J
a1:C	8(J),H;A	H,52a;A(H)(N*1),S;K	S,S;Y	a2;A	S,S;A(N)(S*1),S;T$184,S;A(S)(N*1),N;K	N,N;Y	a2;B	64(D),M;E	N,N;k	M,N;AB	a7;B	56(D),M;AE$4,N;B(N)(M*1),S;B	8(N)(M*1),F;B	Ty8(SB),M;k	S,M;Q	a6;B(F),G;r$-24;P	G;r$24
B	m+0(FP),D
I	40(D),$0;Q	a3
A	l0+8(FP),J
a2:C	36(J),M;A	J,G;A$8,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18789(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	52a,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn17755(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G
A	l0+8(FP),F
T$12,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn17756(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G
A	l0+8(FP),F
T$16,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn17305(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),F
A	l0+8(FP),H
T$48,H;A(H)(F*1),J;A$9118823,G;A$94,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3
A	l0+8(FP),J
A$56,G;A$9118823,M;A$96,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
d
a4:B	F,D;a5:T$32,80(D)
d
a6:B	S,D;B	M,J;B	Ty3(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn17923(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;A	F,40a;T$-16,F;A	F,80(D);A$28160892,J;A$11285,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn19032(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5
A	l0+8(FP),H
K	H,H;AI	a0;A	40a,G;X	D,D;R	a9;a0:K	D,D;Q	a1;A	40a,G;X	D,D;R	a9;a1:B	32(F),M;B	·_consts+848(SB),N;A(N)(M*1),N;K	N,N;Q	a2;A	40a,G;X	D,D;R	a9;a2:A	40a,G;C-8(G),N;A	H,(M)(N*1);B	·_consts+856(SB),S;A(M)(S*1),S;A(S)(M*1),S;I	S,$1;Q	a3;A	N,44a;B	·_consts+864(SB),H;A(M)(H*1),J;T$-8,G;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18716(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),H;K	D,D;Q	a8;A	40a,G;A	44a,N;B	H,M
A	l0+8(FP),H
a3:j$8388607,H;A	H,(M)(N*1);B	·_consts+856(SB),H;A(M)(H*1),H;A(H)(M*1),H;I	H,$1;Y	a4;X	D,D;R	a9;a4:B	·_consts+864(SB),H;A(M)(H*1),J;T$-8,G;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18716(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:K	D,D;Q	a7;A	40a,G;X	D,D;R	a9;a7:B	32(F),H;a8:C	4(D),G;A(G)(H*1),G;A	G,D;A	40a,G;a9:A	G,80(F)
A D,r0+16(FP)
d

TEXT ·Fn17980(SB),$64-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,S;t	N,H;I	H,$65536;AI	a0;P Hp16(SB);R	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;C-32(S),N;A	N,80(D);C	16(J),N;A(N)(H*1),S;K	S,S;Y	a2;C	4(J),L;A(L)(H*1),L;K	L,L;Y	a1;T$68,L;A(L)(H*1),L;K	L,L;Y	a1;B	64(D),H;E	L,M;k	H,M;AB	a8;B	56(D),H;AE$4,M;B(H)(M*1),L;B	8(H)(M*1),F;B	Ty8(SB),H;k	L,H;Q	a7
A	G,l1+12(FP)
A	N,52a;B(F),G;A	S,J;r$-24;P	G;r$24
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),H
A	l1+12(FP),G
A	l0+8(FP),J
A	52a,N;a1:A$0,(H)(N*1);C	8(J),F;AD$2,(H)(F*1);a2:K	G,G;Y	a3;C	4(J),F;A$0,(H)(F*1);a3:C	20(J),F;A(H)(F*1),N;K	N,N;Y	a6;C	16(N),S;A(H)(S*1),S;K	S,S;Q	a6;C	40(N),S;A(H)(S*1),L;C-1(L),U;A	U,(H)(S*1);I	L,$1;AC	a6;A	F,52a;A	N,48a;C	28(N),F;A(H)(F*1),J;A$9121063,G;A$1011,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),G;A	48a,F;T$36,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn18963(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;A	48a,J;A$9121063,G;A$1014,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
d
a5:B	32(F),H;B	F,D;A	52a,F
A	l0+8(FP),J
a6:A	J,G;A$0,(H)(G*1);A$0,(H)(F*1);T$32,80(D)
d
a7:B	L,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:R	a9

TEXT ·Fn1799(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;t	H,F;I	F,$65536;Aa	a0;B	32(D),F;C-32(N),H;A	H,80(D);C	72(J),H;A(H)(F*1),N;K	N,N;Y	a2;T$24,N;A(N)(F*1),N;K	N,N;Y	a2;C	12(G),N;A(N)(F*1),N;K	N,N;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,60a;R	a4;a0:P Hp16(SB);a1:AT	D,D;R	a1;a2:T$32,80(D)
d
a3:A	S,N;a4:C	4(N),S;A(S)(F*1),L;I	L,$1;Q	a8;A(F)(H*1),L;K	L,L;Y	a7;C	8(L),U;V(U)(F*1),U;A	N,W;ROLQ$60,W;AA$2,U;z	a6;C	20(L),U;A(F)(U*1),U;k	U,W;AB	a5;C	16(L),U;u$4,W;T(F)(U*1),W;C	8(W),U;V(U)(F*1),U;K	U,U;Q	ac;a5:X	M,M;R	ad;a6:C	16(L),U;A(F)(U*1),U;C	12(L),Z;A(F)(Z*1),Z;AD	W,Z;C(U)(Z*4),Z;A	Z,Z;A(Z)(F*1),Z;I	Z,$-1;Q	aa;X	W,W;R	ac;a7:C	12(N),S;A(F)(S*1),S;K	S,S;Y	a8;A	S,N;R	a4;a8:C	24(N),S;A(F)(S*1),S;K	S,S;Q	a3;T$20,N;A(F)(N*1),N;I	G,N;Y	a2;K	N,N;Q	a8;X	J,J;A$9479599,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a9;B	F,D;R	a2;a9:
d
aa:C(Z)(U*1),c;C	16(c),c;A	c,c;B(F)(c*1),c;C(Z)(U*1),M;k	c,W;Q	ab;C(Z)(U*1),c;C	24(c),c;A	c,c;A(F)(c*1),c;K	c,c;Y	ad;ab:C(Z)(U*1),Z;C	12(Z),Z;A	Z,Z;A(Z)(F*1),Z;I	Z,$-1;Q	aa;X	W,W;ac:A	W,M;ad:K	M,M;Y	ae;A	N,52a;A	S,56a;A	M,H;A(H)(F*1),F;A	F,48a;A	L,J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13308(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9
A	l0+8(FP),J
A	48a,G;B D,(f);A J,8a;A G,12a;P ·Fn1799(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A	48a,J;B D,(f);A J,8a;P ·gcasmFwdFn15359(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	60a,H;A	52a,N;A	56a,S;ae:A(F)(S*1),S;I	S,$1;Q	a8;R	a7

TEXT ·Fn18027(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),N;A	H,S;t	N,H;B	32(D),N;I	H,$65536;AI	a0;P Hp16(SB);R	a9;a0:C-32(S),H;A	H,80(D);K	J,J;Y	a6;A	J,H;A(H)(N*1),H;K	H,H;Y	a6;C	36(H),S;A(S)(N*1),S;K	S,S;Y	a6
B	D,m+0(FP)
A	J,l0+8(FP)
C	144(J),S;A(S)(N*1),L;K	L,L;Y	a2;T$84,H;A(H)(N*1),H;K	H,H;Y	a1;B	64(D),M;E	H,H;k	M,H;AB	a8;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty8(SB),H;k	N,H;Q	a7;A	S,52a;B(F),G;A	L,J;r$-24;P	G;r$24
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),N
A	l0+8(FP),J
A	52a,S;a1:A$0,(N)(S*1);a2:C	148(J),F;A(F)(N*1),F;K	F,F;Y	a5;C	20(F),H;A(H)(N*1),H;K	H,H;Q	a5;C	40(F),H;A(H)(N*1),S;C-1(S),L;A	L,(N)(H*1);I	S,$1;AC	a5;A	F,48a;T$28,F;A(F)(N*1),J;A$9133085,G;A$1569,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	48a,F;T$36,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn18963(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A	48a,J;A$9133085,G;A$1572,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Y	a4;a3:X	D,D
A D,r0+16(FP)
d
a4:B	32(D),N
A	l0+8(FP),J
a5:B	N,56a;X	G,G;A$152,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB)
A	l0+8(FP),F
T$88,F;B	56a,H;A$-1,(H)(F*1)
B	m+0(FP),D
a6:T$32,80(D);A$1,D
A D,r0+16(FP)
d
a7:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:R	a9

TEXT ·Fn18117(SB),$80-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AQ	AL,(D);C	28(J),F;K	G,G;A$0,N;s	F,N;K	N,N;Y	a4
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	32(D),N;A	F,F;B	F,64a;A(N)(F*1),S;I	S,$1;Q	a0;C	32(J),F;A(F)(N*1),F;C	36(J),S;A(S)(N*1),G;A	F,J;A$9131314,M;A$21,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),N
A	l0+8(FP),J
a0:C	44(J),F;A(F)(N*1),F;C	48(J),S;A	S,60a;A(S)(N*1),G;A	F,J;A$9131314,M;A$29,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),F;A	60a,N;A$0,(F)(N*1)
A	l0+8(FP),N
C	40(N),S;B$0,(F)(S*1);C	32(N),S;A	S,60a;B$0,(F)(S*1);B	64a,L;A$1,(F)(L*1)
A	l2+16(FP),G
K	G,G;Y	a1
A	l1+12(FP),J
A$9131314,M;A$43,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18843(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;B	32(F),G;R	a2;a1:A$1,J;A$9131314,G;A$44,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;B	32(F),G;a2:A	60a,F;A	D,(G)(F*1);K	D,D;Q	a3;X	D,D;R	a5;a3:
A	l0+8(FP),F
T$36,F
A	l2+16(FP),J
A	J,(G)(F*1);A$1,D;R	a5;a4:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;A$9131314,J;A$38,G;A$8906030,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;A$15,J;A$786690,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6;X	D,D;a5:
A D,r0+24(FP)
d
a6:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn18239(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	92(J),H;A(F)(H*1),H;I	H,$24179808;Q	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
C	100(J),G;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn18225(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;K	D,D;Y	a8;A	D,60a
A	l1+12(FP),F
AA$2,F;AF	a0;B	32(G),H
A	l0+8(FP),M
C	72(M),N;A(N)(H*1),N;C	72(D),S;A	N,(H)(S*1);K$3,F;Q	a6;A	D,G
B	m+0(FP),F
R	a5;a0:C	8(D),J
A	l0+8(FP),F
T$8,F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18677(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a1;A	60a,D;B	F,G;R	a6;a1:B	32(F),H
A	l0+8(FP),M
C	72(M),N;A(N)(H*1),N;A	60a,G;C	72(G),S;A	N,(H)(S*1)
A	l1+12(FP),N
AA$1,N;z	a3;C	64(M),S;A(S)(H*1),J;K	J,J;Y	a3;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn17311(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;B	32(G),F;A	60a,J;C	64(J),H;A	D,(F)(H*1);K	D,D;Q	a2;A	J,D;R	a6;a2:A	J,G
A	l0+8(FP),M
A	l1+12(FP),N
B	F,H
B	m+0(FP),F
a3:AA$0,N;z	a5;C	68(M),N;A(H)(N*1),J;K	J,J;Y	a5;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn17311(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;B	32(G),F;A	60a,J;C	68(J),H;A	D,(F)(H*1);K	D,D;Q	a4;A	J,D;R	a6;a4:A	J,G
B	m+0(FP),F
A	l0+8(FP),M
a5:T$84,G;T$84,M;B	F,D;A$7,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18787(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a9;A	60a,D;B	F,G;a6:A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn18226(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:X	D,D
A D,r0+16(FP)
d
a8:X	D,D
A D,r0+16(FP)
d
a9:A	60a,D
A D,r0+16(FP)
d

TEXT ·Fn18257(SB),$80-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),G;A	G,60a;C-16(G),F;B	32(D),N;A	F,80(D);K	M,M;Q	a0;A$9843598,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn17213(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;SETGT	CL;V	CL,G;A	G,D;R	a9;a0:
A	J,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
C	8(M),F;A(F)(N*1),F;C-4(G),H;A	F,(N)(H*1);A	M,F;A(F)(N*1),M;T$-4,G;X	J,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18215(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;Y	a6;B	32(F),H;A	60a,N;I	N,$8;Y	a1;C-8(N),S;A	D,L;A(L)(H*1),L;A	S,S;A	L,(H)(S*1);a1:A	D,68a;I	N,$12;Y	a2;C-12(N),S;C	4(D),L;A(L)(H*1),L;A	S,S;A	L,(H)(S*1);a2:B	F,D
A	l0+8(FP),J
A$9843598,G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17210(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;I	D,$1;Y	a3;X	G,G;R	a5;a3:B	32(F),N;A	60a,S;T$-8,S;A(S)(N*1),M;B	F,D
A	l0+8(FP),J
A$9717936,G
A	l3+20(FP),H
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18163(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;Q	a4;X	G,G;R	a5;a4:B	32(F),N;A	60a,S;T$-12,S;A(S)(N*1),M;B	F,D
A	l0+8(FP),J
A$9717930,G
A	l3+20(FP),H
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18163(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;AR	CL;V	CL,G;a5:A	G,64a;B	F,D;A	68a,J;B D,(f);A J,8a;P ·gcasmFwdFn18214(SB)
B	m+0(FP),G
I	40(G),$0;Q	a8;B	G,F;A	64a,D;R	a9;a6:B	F,D
A	l0+8(FP),J
A$9843598,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn17213(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;AC	a7;X	D,D;R	a9;a7:B	F,D
A	l0+8(FP),J
A	l2+16(FP),G
A	l3+20(FP),M
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn19526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:X	D,D
A D,r0+32(FP)
d
a9:A	60a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn18341(SB),$160-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),G;A	G,92a;C-384(G),F;A	F,88a;A	F,80(D);T$-64,G;A	G,148a;A	H,N;A	M,H;A$57,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn18339(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a1;K	D,D;Q	a0;X	D,D;R	a6;a0:B	32(F),H;A	92a,J;C-64(J),N;V(N)(H*1),S;j$252,S;y	R9B,(H)(N*1);C-9(J),N;V(N)(H*1),S;AD$128,S;y	R9B,(H)(N*1);C-8(J),N;y$0,(H)(N*1);T$-128,J;A	J,144a;B	F,D;A	148a,G;A$57,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18328(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F;A	80(D),H;A	144a,M;A	M,N;A(N)(F*1),S;j$1,S;AS	S;T$-4,H;A	S,(F)(H*1);A	92a,H;X	G,G;X	J,J;R	a3;a1:X	D,D
A D,r0+24(FP)
d
a2:T$8,G;B	L,J;a3:C(G)(H*1),L;C-128(L),L;B	·_consts+872(SB),U;T	G,U;A(U)(F*1),U;A	L,L;A(L)(F*1),W;j	S,U;l	J,W;C(G)(H*1),Z;C-124(Z),Z;A	Z,Z;A	U,U;l	W,U;B	U,W;AW$32,U;A	W,(F)(L*1);B	·_consts+880(SB),L;T	G,L;A(L)(F*1),L;A(Z)(F*1),W;j	S,L;l	W,U;A	L,L;l	U,L;B	L,U;AW$32,L;A	U,(F)(Z*1);I	G,$48;Q	a2;C-124(H),S;A(S)(F*1),U;A(N)(F*1),W;A	U,Z;u$31,U;q$1,W;AD	U,W;A	W,(F)(N*1);C-120(H),U;A	U,140a;A(U)(F*1),W;A	W,c;q$1,W;u$31,c;q$1,Z;AD	c,Z;C-116(H),c;A(c)(F*1),G;A	G,J;u$31,G;AD	G,W;A	W,(F)(U*1);A	Z,(F)(S*1);q$1,J;C-112(H),W;A	W,136a;A(W)(F*1),Z;A	Z,G;u$31,Z;AD	Z,J;A	J,(F)(c*1);q$1,G;C-108(H),Z;A	Z,132a;A(Z)(F*1),J;A	J,84a;u$31,J;AD	J,G;A	G,(F)(W*1);A	84a,W;q$1,W;C-104(H),J;A	J,128a;A(J)(F*1),M;A	M,80a;u$31,M;AD	M,W;A	W,(F)(Z*1);A	80a,W;q$1,W;C-100(H),M;A(M)(F*1),Z;A	Z,76a;u$31,Z;AD	Z,W;A	W,(F)(J*1);A	76a,W;q$1,W;C-92(H),Z;A	Z,124a;C-96(H),J;A	J,120a;A(J)(F*1),G;A	G,72a;u$31,G;AD	G,W;A	W,(F)(M*1);A(Z)(F*1),W;A	W,G;u$31,W;A	72a,U;q$1,U;AD	W,U;A	U,(F)(J*1);q$1,G;C-88(H),U;A	U,116a;A(U)(F*1),W;A	W,104a;u$31,W;AD	W,G;A	G,(F)(Z*1);A	104a,W;q$1,W;C-84(H),G;A(G)(F*1),Z;A	Z,100a;u$31,Z;AD	Z,W;A	W,(F)(U*1);A	100a,W;q$1,W;C-76(H),Z;A	Z,112a;u$31,L;C-80(H),U;A	U,108a;A(U)(F*1),J;A	J,96a;u$31,J;AD	J,W;A	W,(F)(G*1);A(Z)(F*1),W;A	W,J;q$1,W;AD	L,W;A	W,(F)(Z*1);u$31,J;A	96a,L;q$1,L;AD	J,L;A	L,(F)(U*1);A	80(D),L;A(N)(F*1),W;j$1,W;AS	W;T$-4,L;A	W,(F)(L*1);X	J,J;X	L,L;R	a5;a4:T$8,J;A	108a,U;A	112a,Z;a5:C(J)(H*1),D;C-128(D),D;B	·_consts+872(SB),Z;T	J,Z;A(Z)(F*1),Z;j	W,Z;A	D,D;A(D)(F*1),U;l	U,L;C(J)(H*1),U;C-124(U),U;A	U,U;A	Z,Z;l	Z,L;B	L,Z;AW$32,L;A	Z,(F)(D*1);B	·_consts+880(SB),Z;T	J,Z;A(Z)(F*1),Z;A(U)(F*1),D;j	W,Z;l	D,L;A	Z,Z;l	Z,L;B	L,Z;AW$32,L;A	Z,(F)(U*1);I	J,$48;Q	a4;A(S)(F*1),H;A(N)(F*1),U;A	H,W;u$31,H;q$1,U;AD	H,U;A	U,(F)(N*1);A(c)(F*1),H;A	140a,N;A(N)(F*1),U;A	H,Z;u$31,H;A	U,D;q$1,U;AD	H,U;A	U,(F)(N*1);u$31,D;q$1,W;AD	D,W;A	W,(F)(S*1);A	136a,H;A(H)(F*1),N;A	N,S;u$31,N;q$1,Z;AD	N,Z;A	Z,(F)(c*1);A	132a,N;A(N)(F*1),U;A	U,W;u$31,U;q$1,S;AD	U,S;A	S,(F)(H*1);A	128a,H;A(H)(F*1),S;A	S,U;u$31,S;q$1,W;AD	S,W;A	W,(F)(N*1);A(M)(F*1),N;A	N,S;u$31,N;q$1,U;AD	N,U;A	U,(F)(H*1);A	120a,H;A(H)(F*1),N;A	N,U;u$31,N;q$1,S;AD	N,S;A	S,(F)(M*1);A	124a,N;A(N)(F*1),S;A	S,W;u$31,S;q$1,U;AD	S,U;A	U,(F)(H*1);A	116a,H;A(H)(F*1),S;A	S,U;u$31,S;q$1,W;AD	S,W;A	W,(F)(N*1);A(G)(F*1),N;A	N,S;u$31,N;q$1,U;AD	N,U;A	U,(F)(H*1);A	108a,H;A(H)(F*1),N;A	N,U;u$31,N;q$1,S;AD	N,S;A	S,(F)(G*1);A	112a,N;A(N)(F*1),S;u$31,L;A	S,W;q$1,S;AD	L,S;A	S,(F)(N*1);u$31,W;q$1,U;AD	W,U;A	U,(F)(H*1);B	·_consts+888(SB),H;A(H)(F*1),G
B	m+0(FP),D
A	88a,J;A	144a,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18331(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1
A	l1+12(FP),J
A	88a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18333(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;A	144a,J;B D,(f);A J,8a;P ·gcasmFwdFn18327(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;A	88a,J;B D,(f);A J,8a;P ·gcasmFwdFn18334(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;A	148a,J;A$57,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),F
I	40(F),$0;Q	a1;A$-1,D;a6:A	92a,G;A	G,80(F);I	D,$-1;AY	CL;V	CL,D
A D,r0+24(FP)
d

TEXT ·Fn18663(SB),$120-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;C	4(G),S;A	S,100a;A(S)(F*1),L;C	4(L),U;A(F)(U*1),U;C	16(L),W;V(F)(W*1),W;C-1(U),Z;AA$2,W;z	a1;C	8(L),W;A(W)(F*1),W;K	W,W;AP	a0
A	M,l2+16(FP)
A	H,l3+20(FP)
A	U,64a;A	L,L;A(F)(L*1),L;X	c,c;X	c,c;A	c,84a;X	c,c;R	b3;a0:X	L,L;R	b1;a1:K	U,U;Q	a2;X	L,L;R	a3;a2:B	F,104a;A	L,L;A(F)(L*1),L;C(L)(U*4),L;C-4(L),L;A	L,L;A(L)(F*1),L;A	L,U;q$16,L;u$5,Z;K	L,L;A$0,W;A$16,c;s	c,W;A	U,c;s	L,U;A	U,L;q$8,U;K	U,U;A$0,N;A$8,S;s	S,N;s	U,L;A	L,S;q$4,L;K	L,L;A$0,U;A$4,F;s	F,U;s	L,S;A	S,F;q$2,S;K	S,S;A$0,L;A$2,G;s	G,L;s	S,F;K	c,c;AR	CL;V	CL,G;AD	G,Z;AD	W,Z;AD	N,Z;AD	U,Z;AD	Z,L;I	F,$1;Ar	CL;V	CL,G;T	L,G;B	104a,F
A	l4+24(FP),N
A	100a,S;A	G,L
A	l1+12(FP),G
a3:
B	D,m+0(FP)
K	H,H;Q	a4;B	D,G;R	a9;a4:K	M,M;Y	a5;C(H)(H*1),G;R	a6;a5:C	52(G),U;A(U)(F*1),F;C(H)(H*1),M;K	F,F;A	M,G;s	F,M;a6:I	G,M;AP	a7;X	D,D;R	ag;a7:I	M,L;AP	a8;X	D,D;R	ag;a8:A	M,68a;B D,(f);P ·gcasmFwdFn17308(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	ae;K	D,D;Q	aa;a9:X	D,D;X	F,F;R	af;aa:A	D,80a;A	D,J;A	68a,M;B	G,D;A$24142280,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17387(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ae;K	D,D;Y	ad;B	32(F),H;A	100a,N;A(H)(N*1),N;K	N,N;A$0,S;A	80a,G;s	G,S;K	S,S;Y	ac;C	12(G),S;A(S)(H*1),S;C	12(N),L;A(L)(H*1),L;K	S,S;A$1,U;A$-1,W;s	W,U;I	L,S;Q	ax;C	4(G),L;A(L)(H*1),L;C	4(N),Z;A(H)(Z*1),Z;I	Z,L;Aa	ax;K	S,S;A$1,S;s	S,W;I	Z,L;AC	ay;K	L,L;AP	ab;A	G,S;A(S)(H*1),S;A	N,Z;A(H)(Z*1),Z;C(S)(L*4),S;C-4(S),S;C(Z)(L*4),Z;C-4(Z),Z;w	L;R	b0;ab:X	D,D;R	ah;ac:A$-1,D;R	ah;ad:B	F,G;A	80a,D;X	F,F;R	af;ae:X	D,D
A D,r0+32(FP)
d
af:A	F,72a;A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),G
I	40(G),$0;Q	ae;A	72a,D;ag:
A D,r0+32(FP)
d
ah:K	D,D;AC	aj;A	G,N;R	aj;ai:A	80a,G;A	H,N;aj:A	N,76a;B	F,D
A	l4+24(FP),J
A	l0+8(FP),M
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17649(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ae;K	D,D;Y	av;B	F,D
A	l4+24(FP),J
A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn17397(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	ae;K	D,D;Y	au;A	76a,H;K	H,H;A$0,N
A	l4+24(FP),J
s	J,N;K	N,N;Q	al;K	J,J;Y	ak;A$-1,N;R	at;ak:K	H,H;AR	R8B;V	R8B,N;R	at;al:B	32(F),N;C	12(J),S;A(S)(N*1),S;C	12(H),L;A(L)(N*1),L;K	S,S;A$1,U;A$-1,W;s	W,U;I	L,S;Y	am;A	U,W;R	as;am:C	4(J),L;A(L)(N*1),L;C	4(H),Z;A(Z)(N*1),Z;I	Z,L;AI	an;A	U,W;R	as;an:K	S,S;A$1,S;s	S,W;I	Z,L;AC	as;K	L,L;AC	ao;X	N,N;R	at;ao:A	J,S;A(S)(N*1),S;A	H,Z;A(Z)(N*1),Z;C(S)(L*4),S;C-4(S),S;C(Z)(L*4),Z;C-4(Z),Z;w	L;R	aq;ap:T$-4,S;T$-4,Z;aq:A	S,c;A(c)(N*1),c;A	Z,D;A(D)(N*1),D;I	D,c;AF	ar;AO	as;AH	L;I	L,$2;AI	ap;X	N,N;R	at;ar:A	U,W;as:A	W,N;at:K	N,N;AI	ai;R	aw;au:B	F,G;A	80a,D;X	F,F;R	af;av:B	F,G;A	80a,D;X	F,F;R	af;aw:B	F,G;A	80a,D;A$1,F;R	af;ax:A	U,D;R	ah;ay:A	W,U;R	ax;az:T$-4,S;T$-4,Z;b0:A	S,c;A(c)(H*1),c;A	Z,D;A(D)(H*1),D;I	D,c;AF	ax;AO	ay;AH	L;I	L,$2;AI	az;X	D,D;R	ah;b1:K	U,U;A$0,U;s	L,U;A	U,L;R	a3;b2:AH	W;T$4,L;AH	Z
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
A	100a,S;A	64a,U;A	H,c;A	G,84a
A	l1+12(FP),G
A	l3+20(FP),H
b3:A	L,J;A(J)(F*1),J;A	J,60a;q$16,J;K	J,J;A	60a,N;s	J,N;A	N,96a;A	S,J;A$0,S;A$16,G;s	G,S;q$8,N;K	N,N;A	96a,M;s	N,M;A	M,92a;A$0,N;A$8,H;s	H,N;q$4,M;K	M,M;A	92a,U;s	M,U;A	U,88a;A$0,M;A$4,H;s	H,M;q$2,U;K	U,U;A$0,H;A$2,G;s	G,H;A	88a,G;s	U,G;K	Z,Z;A$-1,U;s	c,U;Y	b4;X	G,G;R	b5;b4:A	60a,c;K	c,c;AR	R15B;V	R15B,c;AD	c,S;AD	N,S;AD	M,S;AD	H,S;I	G,$1;Ar	CL;V	CL,G;T	S,G;b5:A	U,H;An	U;j$32,U;A	84a,M;T	U,M;T	M,G;I	W,$1;Q	b2
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	100a,S;A	64a,U;A	G,L
A	l1+12(FP),G
R	b1

TEXT ·Fn18837(SB),$112-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;K	G,G;A$0,H;s	J,H;K	H,H;Y	ac
B	D,m+0(FP)
B	·_consts+304(SB),H;A$0,(F)(H*1);A	J,H;B	H,88a;A(H)(F*1),M;K	M,M;Y	a0;A	M,G;A(G)(F*1),G;R	a8;a0:
A	G,l1+12(FP)
A$4104,J;B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	a2;C-4(D),S;A	S,S;V(F)(S*1),S;K$3,S;Q	a1;K	D,D;R	a2;a1:A	D,76a;B	F,96a;A	D,J;A$4104,M;B	G,D;X	G,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB);A	76a,F;K	F,F;A	F,D
B	m+0(FP),G
B	96a,F;a2:B	88a,S;A	D,(F)(S*1);Y	ab;A	80(G),F;A	F,84a;C-16(F),S;A	S,80(G);T$-4,F;B	G,D
A	l1+12(FP),J
A	F,G;A$28254700,M;A$28254704,H;A$1,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn14097(SB);E 32a,D
B	m+0(FP),F
B	32(F),S;I	D,$-1;Q	a3;B	·_consts+304(SB),G;A$44,(S)(G*1);X	D,D;R	a7;a3:B	·_consts+896(SB),H;A(H)(S*1),G;A	D,J;A$67117060,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37757(SB);E 24a,D;I	D,$-1;Q	a4
B	m+0(FP),D
B	32(D),G;X	F,F;R	a6;a4:A	D,72a;A	D,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn14072(SB);E 16a,D;K	D,D;Y	a5
B	m+0(FP),F
B	32(F),G;A	D,F
B	m+0(FP),D
R	a6;a5:
B	m+0(FP),D
A	72a,J;B D,(f);A J,8a;P ·gcasmFwdFn14042(SB);E 16a,D
B	m+0(FP),D
B	32(D),G;X	F,F;a6:B	G,S;A	F,D
B	m+0(FP),F
a7:A	84a,G;A	G,80(F);B	88a,G;A(S)(G*1),J;A	J,H;A	D,(S)(H*1);K	D,D;Y	aa;A	D,G;B	F,D;a8:A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn37726(SB);E 16a,D;K	D,D;Y	a9
B	m+0(FP),G
B	32(G),F;B	88a,H;A(H)(F*1),M;X	J,J;R	ae;a9:X	D,D
A D,r0+16(FP)
d
aa:B	·_consts+304(SB),G;A(S)(G*1),G;A	G,80a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;B	·_consts+304(SB),F;A	80a,H;A	H,(G)(F*1);B	88a,F;A$0,(G)(F*1);X	D,D
A D,r0+16(FP)
d
ab:B	·_consts+304(SB),G;A$48,(F)(G*1);X	D,D
A D,r0+16(FP)
d
ac:B	·_consts+304(SB),G;A$28,(F)(G*1);X	D,D
A D,r0+16(FP)
d
ad:w	J;ae:C(J)(D*1),N;C	9(N),N;A	N,S;V(F)(S*1),S;C(J)(M*1),L;C	4(L),L;K	S,S;Y	af;A	L,N;y	R9B,(F)(N*1);I	J,$4095;Q	ad;C(J)(M*1),L;C	5(L),L;C(J)(D*1),N;C	10(N),N;af:A	L,H;y$0,(F)(H*1);B	G,D;A	N,J;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),G;B	88a,F;A(F)(G*1),D;T$4,D
A D,r0+16(FP)
d

TEXT ·Fn18849(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	G,56a;T$-16,G;A	G,80(D);B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;I	D,$1;AO	a0
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;A$9123885,J;A$270,G;A$8693634,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;A$15,J;A$121,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Q	a4;X	D,D;R	a7;a0:q$1,D;A	D,68a;A	D,J;A$9123885,G;A$274,M
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Q	a1;X	D,D;R	a7;a1:A	D,60a
A	l1+12(FP),N
K	N,N;Q	a2;A	56a,M;T$-4,M;A	D,J;A	68a,G
A	l0+8(FP),H
B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18848(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Y	a3;A	60a,D;R	a7;a2:B	32(F),S;A	N,N;B	N,72a;A$0,(S)(N*1);A	56a,M;C-4(M),N;A	N,64a;A$0,(S)(N*1);T$-4,M;A	D,J;A	68a,G
A	l0+8(FP),H
B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18848(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Q	a6;a3:B	F,D;A	60a,J;A$9123885,G;A$285,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+16(FP)
d
a5:X	D,D;R	a7;a6:B	32(F),G;A	64a,J;A(G)(J*1),J;B	72a,H;A	J,(G)(H*1);A	60a,D;a7:A	56a,G;A	G,80(F)
A D,r0+16(FP)
d

TEXT ·Fn19003(SB),$80-12
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;A	96(D),H;A	F,M;t	H,F;I	F,$65536;AI	a0;P Hp16(SB);R	ah;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;C-32(M),H;A	H,80(D);C	40(J),H;A(H)(F*1),J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18739(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Y	a3;B	32(F),H;C	16(D),N;A(H)(N*1),N;A(N)(H*1),N;I	N,$1;Q	a5;C	8(D),N;A(N)(H*1),N;K	N,N;Q	a1;A$-1,S;R	a2;a1:A	N,S;A(H)(S*1),S;a2:K	S,S;AP	a5;K	N,N
A	l0+8(FP),L
A$0,D;R	a7;a3:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;A$9131519,J;A$335,G;A$8912418,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;A$15,J;A$786691,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
d
a5:T$32,80(F)
d
a6:K	N,N;A	U,D;a7:Q	a8;X	U,U;R	ab;a8:K	D,D;AI	a9;X	U,U;R	ab;a9:A	N,U;A(H)(U*1),U;I	U,D;AC	aa;X	U,U;R	ab;aa:C	4(N),U;A(H)(U*1),U;C(U)(D*4),U;A	U,U;A(U)(H*1),U;ab:A	U,W;A(W)(H*1),W;I	W,L;Y	ac;C	1(D),U;I	S,U;Q	a6;R	a5;ac:K	N,N;Y	ag;K	D,D;Aa	ag;A	N,S;A(H)(S*1),L;I	D,L;AI	ag;C	4(N),W;A(H)(W*1),W;C-1(L),Z;C(W)(D*4),J;I	D,Z;Y	ae;A	D,Z;An	D;C(D)(L*1),M;u$2,M;K	M,M;Y	ad;B	H,64a;A	N,48a;A	U,52a;B	S,56a;C(W)(Z*4),G;C	4(G),G;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),F
B	64a,H;A	48a,N;B	56a,S;A	52a,U;ad:A(S)(H*1),D;C-1(D),W;R	af;ae:A	D,W;A	L,D;af:A	W,(H)(S*1);T$8,N;A(N)(H*1),S;K	S,S;AR	R9B;V	R9B,S;I	D,$3;SETLT	R10B;V	R10B,L;AD	L,S;A	S,(H)(N*1);ag:B	F,D;A	U,J;A$9131519,G;A$2230,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Q	a4;R	a5;ah:R	ah

TEXT ·Fn19264(SB),$80-12
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),M;A	H,N;t	M,H;B	32(D),M;I	H,$65536;AI	a0;P Hp16(SB);R	a8;a0:C-32(N),H;A	H,80(D);K	J,J;Y	a5
B	D,m+0(FP)
R	a2;a1:B	32(D),M;A	H,J;a2:C	12(J),H;A(H)(M*1),N;C-1(N),S;A	S,(M)(H*1);I	N,$1;AC	a5;C	8(J),H;C	4(J),N;A	J,S;A(M)(S*1),L;T$28,L;l	M,L;E(L),L;B	64(D),U;A(H)(M*1),H;A(N)(M*1),M;k	U,L;AB	a7;B	56(D),U;AE$4,L;B(U)(L*1),W;B	8(U)(L*1),F;B	Ty8(SB),L;k	W,L;Q	a6;A	J,52a;A	H,60a;A	N,56a;B	S,64a;B(F),G;A	M,J;r$-24;P	G;r$24
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;A	56a,H;A$0,(F)(H*1);B	64a,H;A(H)(F*1),H;K	H,H;Y	a3;C	16(H),N;A(N)(F*1),S;C-1(S),L;A	L,(F)(N*1);I	S,$1;AC	a3;A	H,48a;T$8,H;A(H)(F*1),J;A$9132492,G;A$73,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),G;A	48a,F;A	F,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn18963(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;A	48a,J;A$9132492,G;A$76,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;a3:A	52a,J;A$9132492,G;A$399,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;A	60a,H;K	H,H;Q	a1;R	a5;a4:
d
a5:T$32,80(D)
d
a6:B	W,D;B	L,J;B	Ty3(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:R	a8

TEXT ·Fn19727(SB),$0-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	132(G),J;A(J)(F*1),D;AA$2,D;z	a0;C	140(G),J;V(J)(F*1),J;AA$1,J;z	ae;a0:A	D,J;j$2,J;K	M,M;Y	a8;K	J,J;Y	a1;C	136(G),H;V(F)(H*1),H;AA$2,H;z	a7;a1:AA$0,D;AF	a6;A	D,H;j$8256,D;I	D,$8256;Q	a2;A$1,D;R	ab;a2:K	J,J;Y	a3;A$1,D;R	ab;a3:AA$3,H;AF	a4;X	D,D;R	ab;a4:T$144,G;A(F)(G*1),D;K$7,D;Q	a5;X	D,D;R	ab;a5:q$2,D;j$1,D
A D,r0+24(FP)
d
a6:q$4,D;j$1,D
A D,r0+24(FP)
d
a7:X	D,D
A D,r0+24(FP)
d
a8:K	J,J;Y	a9;C	136(G),J;V(F)(J*1),J;K$136,J;Y	ad;a9:AA$3,D;z	aa;T$144,G;V(F)(G*1),G;AA$7,G;z	ac;aa:A$1,D;ab:
A D,r0+24(FP)
d
ac:X	D,D
A D,r0+24(FP)
d
ad:X	D,D
A D,r0+24(FP)
d
ae:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn19728(SB),$0-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	132(G),J;A(J)(F*1),D;AA$2,D;z	a0;C	140(G),J;V(J)(F*1),J;K$17,J;Y	ae;a0:K	M,M;Y	a8;A	D,J;j$2,J;K	J,J;Y	a1;C	136(G),H;V(F)(H*1),H;AA$2,H;z	a7;a1:AA$0,D;AF	a6;A	D,H;j$8256,D;I	D,$8256;Q	a2;A$1,D;R	ab;a2:K	J,J;Y	a3;A$1,D;R	ab;a3:AA$3,H;AF	a4;X	D,D;R	ab;a4:T$144,G;A(F)(G*1),D;K$7,D;Q	a5;X	D,D;R	ab;a5:q$2,D;j$1,D
A D,r0+24(FP)
d
a6:q$4,D;j$1,D
A D,r0+24(FP)
d
a7:X	D,D
A D,r0+24(FP)
d
a8:AA$3,D;z	a9;C	144(G),J;V(F)(J*1),J;AA$6,J;z	ad;a9:AA$1,D;z	aa;T$136,G;V(F)(G*1),G;K$168,G;Y	ac;aa:A$1,D;ab:
A D,r0+24(FP)
d
ac:X	D,D
A D,r0+24(FP)
d
ad:X	D,D
A D,r0+24(FP)
d
ae:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn20075(SB),$72-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,48a;C-32(F),H;A	H,52a;B	32(D),N;A	H,80(D);V	Popcnt(SB),S;K	S,S;Y	a0;X	S,S;POPCNTL	G,S;R	a1;a0:
A	J,l0+8(FP)
A	M,l2+16(FP)
B	N,56a;A	G,D;A D,(f);P ·gcasmBitsOnesCount32(SB);B 8a,D
A	l1+12(FP),G
A	48a,F
A	l0+8(FP),J
A	52a,H
A	l2+16(FP),M
B	56a,N;B	D,S
B	m+0(FP),D
a1:I	S,$1;Q	a8;A	G,S;BTSQ$32,G;BSFQ	G,G;T$-4,G;E	G,G;k	G,$11;AO	a8;AN ·Fn20075_jt170(SB),L;R(L)(G*8);g$0x0F;g$0x1F;g$0x80;AG$0x5CD2FFE8;g$0x0F;g$0x1F;g$0x80;AG$0xA32D0017;R a5;g$0x0F;g$0x1F;g$0x80;AG$0x5CCFEB78;g$0x0F;g$0x1F;g$0x80;AG$0xA3301487;R a6;g$0x0F;g$0x1F;g$0x80;AG$0x53DE33DF;g$0x0F;g$0x1F;g$0x80;AG$0xAC21CC20;R a3;g$0x0F;g$0x1F;g$0x80;AG$0x5CD82D4C;g$0x0F;g$0x1F;g$0x80;AG$0xA327D2B3;R a8;g$0x0F;g$0x1F;g$0x80;AG$0x53DE3FC4;g$0x0F;g$0x1F;g$0x80;AG$0xAC21C03B;R a2;a2:A$1,G;R	a4;a3:X	G,G;a4:T$88,J;A(N)(J*1),J;j$61440,J;I	J,$4096;Q	a7;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A$9128095,J;A$47,G;A$8518219,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;B	32(D),F;A	48a,H;C-16(H),N
A	l1+12(FP),S
A	S,(F)(N*1);T$-16,H;A$57,J;A$178,G;A$9104956,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Q	a9;B	F,D;A	48a,F;X	G,G;R	ab;a5:A$1,G;R	a7;a6:X	G,G;a7:A	M,J;A	G,(N)(J*1);A$1,G;R	ab;a8:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A$9128095,J;A$54,G;A$8518219,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;B	32(D),F;A	52a,H;A	H,N
A	l1+12(FP),S
A	S,(F)(N*1);A$57,J;A$786691,G;A$9104948,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:X	D,D
A D,r0+24(FP)
d
aa:B	F,D;A	48a,F;X	G,G;ab:A	F,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn20183(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;A	96(D),N;A	F,S;t	N,F;I	F,$65536;AI	a0;P Hp16(SB);R	ac;a0:B	32(D),F;C-32(S),N;A	N,80(D);C	4(J),N;A(F)(N*1),F;K	F,F;Y	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	N,68a;A$416,G;A$9120663,M;A$68,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18843(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;K	D,D;Q	a1;B	F,D;R	a8;a1:A	D,60a;B	32(F),N;C	8(D),S;A	S,64a;A$0,(N)(S*1);A	D,L;A$0,(N)(L*1)
A	l0+8(FP),G
C	8(G),L;A(L)(N*1),J;K	J,J;Y	a3;C	20(D),S;A(S)(N*1),G;T$15,G;j$-16,G;B	F,D;A$9120663,M;A$76,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18843(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;B	32(F),N;A	64a,S;A	D,(N)(S*1);K	D,D;Q	a2;X	D,D;R	a5;a2:A	60a,D
A	l0+8(FP),G
a3:A	68a,H;A(N)(H*1),H;T$8,H;l	N,H;E(H),H;B	64(F),M;k	M,H;AB	ab;B	56(F),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty0(SB),J;k	N,J;Q	aa;B(H),M;A	D,J;B	F,D;B	H,F;r$-32;P	M;r$32
B	m+0(FP),H
I	40(H),$0;Q	a6;K	D,D;Y	a4;B	H,D;A	60a,G;R	a9;a4:B	32(H),N;A	64a,F;A(F)(N*1),F;A	F,D;B	H,F;a5:A	60a,S;T$20,S;A(N)(S*1),G;A	D,J;A$9120663,M;A$86,H;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;A	60a,J;A$9120663,G;A$87,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:B	F,D;a8:X	G,G;a9:T$32,80(D);A	G,D
A D,r0+16(FP)
d
aa:B	N,D;B	Ty3(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:R	ac

TEXT ·Fn20226(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
AQ	AL,(D);A$848,J;A$9134324,G;A$339,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Y	a8;A	D,64a;C	624(D),H;A	H,56a
A	l0+8(FP),G
C	624(G),H;A	H,60a;B	32(F),H;B	H,72a;A	D,J;A$848,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
A	56a,J;A	60a,G;A$152,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	64a,J;I	J,$-128;Y	a0;C	128(J),F;C	632(J),N;B	72a,S;A	F,(S)(N*1);R	a1;a0:B	72a,S;a1:I	J,$-376;Y	a2;C	376(J),F;C	636(J),N;A	F,(S)(N*1);a2:
A	l0+8(FP),F
C	688(F),N;A(S)(N*1),L;K	L,L;Q	a3
B	m+0(FP),F
R	a5;a3:A	N,68a;T$648,F;A(F)(S*1),J
B	m+0(FP),D
A$16,G;A$9134719,M;A$203,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18720(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;B	32(F),H;A	64a,J;C	688(J),N;A	D,(H)(N*1);K	D,D;Q	a4;X	D,D;R	a6;a4:
A	l0+8(FP),N
T$644,N;A(N)(H*1),M;u$4,M;I	M,$-16;Y	a5;T$16,M;A	68a,N;A(N)(H*1),G;A	D,J;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),F
A	64a,J;a5:A$1,D;a6:K	D,D;Q	a9;B	F,D;A$9134324,G;A$344,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:X	D,D
A D,r0+16(FP)
d
a8:X	D,D
A D,r0+16(FP)
d
a9:A	J,D
A D,r0+16(FP)
d

TEXT ·Fn20303(SB),$80-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
B	32(D),L;C	624(J),U;A(U)(L*1),H;K	H,H;Q	a0;X	D,D;R	a9;a0:C	628(J),U;A(U)(L*1),U;K	U,U;Q	a1;X	D,D;R	a9;a1:I	S,$16;z	a2;X	D,D;R	a9;a2:K	N,N;Q	a3;X	D,D;R	a9;a3:K	G,G;Q	a4;X	D,D;R	a9;a4:C	80(J),W;V(L)(W*1),W;AA$2,W;AF	a5;X	D,D;R	a9;a5:
B	D,m+0(FP)
I	S,$16777217;z	aa
A	M,l2+16(FP)
A	S,l5+28(FP)
C	640(J),Z;A(Z)(L*1),L;C	32(J),Z;K	L,L;Y	a6;B	64(D),W;E	L,L;k	W,L;AB	ae;B	56(D),W;AE$4,L;B(W)(L*1),c;B	8(W)(L*1),F;B	Ty9(SB),J;k	c,J;Q	ad;B(F),L;A	N,J;A	S,M;A	U,N;A	Z,S;r$-40;P	L;r$40
B	m+0(FP),L
I	40(L),$0;Q	ab;B	32(L),G;R	a8;a6:T$624,J;q$1,W;j$1,W;A	N,M;A	G,H;A	S,N;A	W,S;A	Z,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;P ·gcasmFwdFn20297(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	ab;K	D,D;Y	a7;X	D,D;R	a9;a7:B	32(F),G;a8:
A	l2+16(FP),F
A	F,F
A	l5+28(FP),J
A	J,(G)(F*1);A$1,D;a9:
A D,r0+32(FP)
d
aa:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	ab;A$9122595,J;A$201,G;A$8666991,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	ab;A$57,J;A$148,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ac;ab:X	D,D
A D,r0+32(FP)
d
ac:X	D,D
A D,r0+32(FP)
d
ad:B	c,D;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);AT	D,D

TEXT ·Fn20413(SB),$312-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;B	F,296a;C	224(J),H;A	H,164a;A(H)(F*1),N;K	N,N;Y	a3
A	M,l2+16(FP)
A	N,72a;C-16(N),S;AS	S;C(J)(N*1),L;C	208(L),L;I	M,S;AF	a1;K	S,S;Y	a0
A	G,l1+12(FP)
A	L,J;A	S,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
A	l1+12(FP),G
B	296a,F
A	l0+8(FP),J
A	164a,H
A	l2+16(FP),M
A	72a,N;a0:C	208(J),S;C	24(J),L;A(F)(L*1),L;A	L,140a;A	L,U;q$2,L;T	U,L;A	L,104a;C	28(J),W;A(F)(W*1),W;A	W,136a;A	W,Z;q$2,W;T	Z,W;A	W,100a;C	32(J),c;A(F)(c*1),c;A	c,132a;q$2,c;A	132a,H;T	H,c;A	c,96a;C	16(J),D;A	D,160a;C	12(J),D;A	D,156a;A(F)(D*1),D;C	8(J),M;A	M,152a;A(F)(M*1),M;C	4(J),H;A	H,148a;A(F)(H*1),H;A	J,L;B	L,288a;A(F)(L*1),L;C	20(J),U;A(F)(U*1),U;A	U,92a;C	220(J),U;A	U,U;A(U)(F*1),U;C	216(J),Z;A	Z,Z;A(Z)(F*1),Z;A	S,S;A(S)(F*1),S;T	S,L;T$212,J;A	J,J;A(J)(F*1),J;l	J,H;l	M,Z;l	D,U;t	N,G;A	W,D;A	c,J;A	136a,c;A	c,c;B	c,224a;A	140a,W;A	W,W;B	W,264a;A	92a,F;A	F,F;B	F,208a;A	L,M;B	M,192a;AM	F,M;B	192a,F;AM	W,F;B	F,280a;B	192a,W;AM	c,W;B	W,272a;A	104a,c;A	c,W;A	132a,F;A	F,F;B	192a,c;AM	c,F;T$16,G
A	l2+16(FP),c
C(N)(c*1),N;C-16(N),N;A	N,64a;I	S,L;Ar	R9B;V	R9B,S;l	S,H;B	H,S;AW$32,H;l	Z,H;B	H,L;AW$32,H;l	U,H;B	H,U;AW$32,H;A	160a,Z;B	296a,c;T(c)(Z*1),H;w	H;A$4294967295,N;ANDQ	N,S;B	S,200a;ANDQ	N,L;B	L,184a;ANDQ	N,U;AM	J,S;l	M,S;B	L,M;AM	D,L;l	L,S;AM	U,W;l	W,S;A	104a,L;AV	H,L;B	208a,W;B	200a,N;AM	N,W;B	280a,Z;l	Z,W;B	M,Z;AM	J,M;l	M,W;AM	U,D;l	D,W;B	S,D;AW$32,S;l	W,S;A	100a,W;AV	H,W;A	W,52a;B	c,M;B	264a,c;AM	N,c;B	272a,W;l	c,W;B	208a,c;AM	c,Z;l	Z,W;AM	U,J;l	J,W;A	96a,Z;AV	H,Z;A	Z,J;B	224a,Z;AM	N,Z;l	Z,F;B	184a,N;B	264a,Z;AM	Z,N;l	N,F;AM	c,U;l	U,F;A	92a,N;AV	N,H;A	L,N;l	S,N;B	N,S;AW$32,N;A	52a,L;A	L,L;l	W,L;l	L,N;B	N,L;AW$32,N;A	J,U;l	U,F;l	N,F;B	F,N;AW$32,F;T	H,F;A	F,H;q$2,F;A	H,U;j$-4,H;T	H,F;C(F)(D*1),H;A	H,W;X	F,H;X	D,F;AD	H,F;X	W,F;q$31,F;T	S,F;A	F,H;An	F;j	F,S;q$31,S;C(L)(S*1),F;A	F,S;An	F;j	F,L;q$31,L;C(L)(N*1),F;A	F,L;An	F;j	F,N;q$31,N;j$3,U;C(N)(U*1),F;A	160a,N;A	F,(M)(N*1);A	156a,F;A	L,(M)(F*1);A	152a,F;A	S,(M)(F*1);A	148a,F;A	H,(M)(F*1);B	288a,F;A	W,(M)(F*1)
B	m+0(FP),D
B	M,F
A	l0+8(FP),J
A	164a,H;A	64a,M;R	a3;a1:K	M,M;Y	a2;A	L,J;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);B	296a,F;A	164a,H
A	l2+16(FP),M
A	72a,N;a2:C(M)(N*1),D;A	D,(F)(H*1)
d
a3:I	M,$16;AF	a4;A	M,64a;A	G,68a;C	24(J),N;A(F)(N*1),N;A	N,S;q$2,N;C	28(J),L;A(F)(L*1),L;A	L,U;q$2,L;T	U,L;A	L,80a;C	32(J),W;A(F)(W*1),W;A	W,128a;A	W,Z;q$2,W;T	Z,W;A	W,124a;C	16(J),c;A	c,160a;C	12(J),D;A	D,156a;C	8(J),H;A	H,152a;C	4(J),Z;A	Z,148a;A	J,G;B	G,288a;T$20,J;A(F)(J*1),J;A	J,120a;j$-16,M;A	M,88a;T	S,N;A	N,84a;A(F)(c*1),c;A(F)(D*1),D;A(F)(H*1),H;A(F)(Z*1),Z;A(F)(G*1),G;A	L,L;B	L,248a;A	W,W;B	W,256a;A	U,U;B	U,240a;A	S,S;B	S,216a;A	J,J;A	D,144a;A	68a,D;A	D,76a;A	144a,D;R	a7;a4:j$15,M;K	M,M;Q	a5;A$0,(F)(H*1)
d
a5:A	M,60a;T$208,J;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	164a,F;A	60a,H;B	296a,N;A	H,(N)(F*1)
d
a6:A	76a,W;T$16,W;B	M,J;B	L,S;B	D,L;B	G,U;A	W,76a;A	116a,M;A	N,D;A	c,Z;A	108a,G;A	84a,N;B	256a,W;A	F,c;B	296a,F;a7:A	c,112a;A	76a,L;C	12(L),W;A	W,W;A(W)(F*1),W;C	8(L),c;A	c,c;A(c)(F*1),c;A	L,N;A(N)(F*1),N;T	N,G;T$4,L;A	L,L;A(L)(F*1),L;T$-16,M;A	M,116a;A	Z,Z;l	Z,L;A	H,H;l	c,H;A	D,Z;l	Z,W;A	G,Z;B	Z,176a;B	Z,c;AM	J,Z;B	c,D;AM	S,c;AM	U,D;A	84a,F;A	F,M;A	128a,U;A	U,U;B	176a,S;AM	S,U;I	N,G;Ar	R8B;V	R8B,N;l	L,N;B	N,S;AW$32,N;l	N,H;B	H,N;AW$32,H;l	W,H;B	H,L;AW$32,H;A	112a,W;C(W)(H*1),H;C	1(H),H;A	H,56a;A$4294967295,W;ANDQ	W,S;ANDQ	W,N;B	N,168a;ANDQ	W,L;B	256a,W;B	S,G;AM	W,S;l	Z,S;B	248a,Z;AM	Z,N;l	S,N;AM	L,M;l	M,N;B	N,232a;A	H,S;AV	F,H;B	J,M;AM	G,J;l	J,c;B	168a,F;AM	W,F;l	c,F;B	L,c;AM	Z,L;l	L,F;AW$32,N;l	N,F;A	80a,N;AV	N,S;B	216a,N;AM	G,N;l	D,N;B	Z,D;B	168a,Z;AM	M,Z;l	Z,N;B	c,Z;AM	W,c;l	c,N;A	56a,c;A	124a,W;AV	W,c;B	240a,W;AM	W,G;l	G,U;B	W,G;B	168a,W;B	216a,L;AM	L,W;l	W,U;AM	M,Z;l	Z,U;A	56a,W;A	120a,Z;AV	Z,W;A	H,H;l	H,F;B	F,H;AW$32,F;A	S,S;l	S,N;l	N,F;B	F,N;AW$32,F;A	c,S;l	U,S;l	S,F;B	F,S;AW$32,F;T	W,F;A	F,U;q$2,F;A	U,W;j$-4,U;T	U,F;B	232a,U;C(F)(U*1),c;A	c,108a;X	F,c;X	U,F;AD	c,F;A	108a,U;X	U,F;q$31,F;T	H,F;A	F,c;An	F;j	F,H;q$31,H;C(N)(H*1),F;A	F,H;An	F;j	F,N;q$31,N;C(N)(S*1),F;A	F,N;An	F;j	F,S;q$31,S;j$3,W;C(S)(W*1),F;A	116a,S;I	S,$15;AO	a6;A	160a,S;B	296a,L;A	F,(L)(S*1);A	156a,S;A	N,(L)(S*1);A	152a,N;A	H,(L)(N*1);A	148a,N;A	c,(L)(N*1);B	288a,N;A	U,(L)(N*1);A	68a,N;A	88a,S;C(S)(N*1),G
B	m+0(FP),D
B	L,F
A	l0+8(FP),J
A	164a,H;A	64a,M;R	a4

TEXT ·Fn20544(SB),$56-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
A	80(D),L;A	96(D),U;A	L,W;t	U,L;I	L,$65536;AI	a0;P Hp16(SB);R	a8;a0:
B	D,m+0(FP)
B	32(D),L;C-32(W),U;A	U,80(D);C	80(J),U;V(L)(U*1),U;AA$3,U;z	a3;I	S,H;AO	a2;C	112(J),U;A(L)(U*1),U;T$4,U;l	U,L;E(L),L;B	64(D),U;k	U,L;AB	a7;B	56(D),U;AE$4,L;B(U)(L*1),W;B	8(U)(L*1),F;B	Ty6(SB),L;k	W,L;Q	a6
A	M,l2+16(FP)
A	S,l5+28(FP)
B(F),L;A	N,M;A	S,H;r$-24;P	L;r$24
B	m+0(FP),N
I	40(N),$0;Q	a5;K	D,D;Y	a1;B	32(N),G
A	l2+16(FP),F
A	F,F
A	l5+28(FP),J
A	J,(G)(F*1);A$1,D;R	a4;a1:B	N,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A$9125473,J;A$550,G;A$8667116,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A$57,J;A$102,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;B	F,N;X	D,D;R	a4;a2:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A$9125473,J;A$545,G;A$8667116,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A$57,J;A$106,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;B	F,N;X	D,D;R	a4;a3:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A$9125473,J;A$540,G;A$8667116,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A$57,J;A$114,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;B	F,N;X	D,D;a4:T$32,80(N)
A D,r0+32(FP)
d
a5:X	D,D
A D,r0+32(FP)
d
a6:B	W,D;B	L,J;B	Ty3(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:R	a8

TEXT ·Fn20594(SB),$88-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	224(J),H;A	H,68a;A(H)(F*1),N;C-128(N),S;AS	S;I	M,S;AB	a3
B	D,m+0(FP)
A	J,l0+8(FP)
K	N,N;Y	a1
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,60a;K	S,S;Y	a0;C(N)(J*1),J;C	96(J),J;A	S,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
A	l0+8(FP),J
a0:C	96(J),G;A$128,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20595(SB)
B	m+0(FP),D
B	32(D),F;A	68a,H;A$0,(F)(H*1)
A	l1+12(FP),G
A	60a,N;t	N,G;t$-128,G
A	l2+16(FP),S
C(S)(N*1),M;C-128(M),M
A	l0+8(FP),J
a1:I	M,$129;z	a2;X	N,N;R	a3;a2:A	G,56a;A	M,F;j$127,F;K	F,F;A$128,H;s	F,H;A	H,52a;t	H,M;A	M,48a;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20595(SB)
B	m+0(FP),D
B	32(D),F;A	68a,H;A(H)(F*1),N;A	56a,S;A	48a,L;C(L)(S*1),G
A	l0+8(FP),J
A	52a,M;a3:K	M,M;Y	a4;A	M,64a;B	F,72a;C(N)(J*1),J;C	96(J),J;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);B	72a,F;A	68a,H;A	64a,M;a4:T	M,(F)(H*1);A$1,D
A D,r0+24(FP)
d

TEXT ·Fn20618(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-80(H),N;A	N,80(D);C	544(J),N;A(F)(N*1),N;C	12(J),S;A	S,68a;A(S)(F*1),L;I	N,$128;A$9376737,N;A$9369073,U;Am	U,N;A$9380536,U;A$9369171,W;Am	W,U;K	G,G;s	N,U;K	L,L;Y	a1;A	U,64a;A	L,J;A	U,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18072(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),H;K	D,D;Y	a0;A	68a,N;R	a2;a0:B	F,D
A	l0+8(FP),J
A	64a,U;B	H,F;a1:A	J,H;A(F)(H*1),H;C	4(J),N;A(N)(F*1),M;A	H,J;A	U,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18003(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),H;A	68a,N;A	D,(H)(N*1);K	D,D;Y	a4;a2:A	60a,M;C-48(M),S;C-36(M),L;B$-4294967292,U;B	U,(H)(L*1);C-40(M),L
A	l0+8(FP),U
C	548(U),W;A	W,(H)(L*1);C-44(M),L;A$2,(H)(L*1);A	S,L;A$8762882,(H)(L*1);C-68(M),L;C-52(M),W;A$0,(H)(W*1);C-60(M),Z;B$0,(H)(Z*1);A	L,L;B$0,(H)(L*1);A(H)(W*1),L;C-12(M),W;A	L,(H)(W*1);B(H)(Z*1),L;C-20(M),W;B	L,(H)(W*1);C-68(M),L;B(L)(H*1),L;C-28(M),W;B	L,(H)(W*1);C	8(U),L;A(L)(H*1),J;A(H)(N*1),G;B	F,D;A	S,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17987(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a3:X	D,D
A D,r0+16(FP)
d
a4:X	D,D;a5:A	60a,G;A	G,80(F)
A D,r0+16(FP)
d

TEXT ·Fn20757(SB),$64-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AQ	AL,(D);K	J,J;Q	a0;X	G,G;R	a6;a0:K	G,G;Q	a1;X	G,G;R	a6;a1:I	M,$224;Y	a2;X	G,G;R	a6;a2:B	32(D),F;A	G,H;B(F)(H*1),H;B$3564091342038583379,N;k	H,N;Y	a3;X	G,G;R	a6;a3:C	8(G),H;A(H)(F*1),H;C	212(J),N;A(F)(N*1),N;I	N,H;Y	a4;X	G,G;R	a6;a4:C	12(G),H;A(H)(F*1),H;I	H,$127;AO	a5;A	H,52a;C	208(J),N;A	H,(F)(N*1);C	16(G),H;B(F)(H*1),H;A	J,N;B	H,(F)(N*1);C	24(G),H;B(F)(H*1),H;C	8(J),N;B	H,(F)(N*1);C	32(G),H;B(F)(H*1),H;C	16(J),N;B	H,(F)(N*1);C	40(G),H;B(F)(H*1),H;C	24(J),N;B	H,(F)(N*1);C	48(G),H;B(F)(H*1),H;C	32(J),N;B	H,(F)(N*1);C	56(G),H;B(F)(H*1),H;C	40(J),N;B	H,(F)(N*1);C	64(G),H;B(F)(H*1),H;C	48(J),N;B	H,(F)(N*1);C	72(G),H;B(F)(H*1),H;C	56(J),N;B	H,(F)(N*1);C	80(G),H;B(H)(F*1),H;C	64(J),N;B	H,(F)(N*1);C	88(G),H;B(H)(F*1),H;C	72(J),N;B	H,(F)(N*1);T$80,J;T$96,G;A$128,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	52a,F;I	F,$127;a5:At	CL;V	CL,G;a6:A	G,D
A D,r0+24(FP)
d

TEXT ·Fn20872(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	4(G),N;A(N)(F*1),N;K	N,N;Y	a0;A	N,J;A$400,G;A$9129270,M;A$456,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18843(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),N
A	l0+8(FP),S
C	4(S),L;A	D,(N)(L*1);K	D,D;Y	a7;B	F,D
A	l1+12(FP),G
A	S,J;B	N,F;a0:C	8(G),N;A(N)(F*1),N;K	N,N;Q	a1;C	12(G),H;A(F)(H*1),H;C	12(J),N;A	H,(F)(N*1);C	8(J),H;A(F)(H*1),H;K	H,H;Q	a2;C	16(J),G;B$0,(F)(G*1);A$1,D
A D,r0+16(FP)
d
a1:A	N,J;A$400,G;A$9129270,M;A$461,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18843(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),H
A	l0+8(FP),N
C	8(N),S;A	D,(H)(S*1);K	D,D;Y	a4
A	l1+12(FP),S
T$12,S;A(S)(H*1),S;C	12(N),L;A	S,(H)(L*1);B	F,D;a2:A$400,J;A$9129270,G;A$471,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),G
A	l0+8(FP),F
C	16(F),J;A	D,(G)(J*1);K	D,D;Q	a3;X	D,D
A D,r0+16(FP)
d
a3:T$20,F;A$400,(G)(F*1);A$1,D
A D,r0+16(FP)
d
a4:T$4,N;A	N,60a;A(H)(N*1),J;B	F,D;A$9129270,G;A$463,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:B	32(F),G;A	60a,F;A$0,(G)(F*1);X	D,D
A D,r0+16(FP)
d
a7:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn20881(SB),$120-44
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
E l6+32(FP),L
E l7+36(FP),U
B	32(D),F;B	F,104a;A	80(D),U;A	U,76a;C-96(U),W;A	W,84a;A	W,80(D);A	J,Z;B	Z,96a;A(Z)(F*1),c;T$144,c;A(c)(F*1),c;C	36(c),L;T$16,J;T$12,c;A(c)(F*1),c;A	c,88a;A(L)(F*1),L;A	L,72a;A(J)(F*1),J;A	J,92a;K	c,c;Y	a0;A	W,J;A	c,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	88a,M;K	M,M
B	m+0(FP),D
A	l1+12(FP),G
B	104a,F;A	92a,J
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	l5+28(FP),S
A	72a,L;A	76a,U;A	84a,W;B	96a,Z;A	88a,c;a0:Y	a1;C(U)(c*1),J;C-96(J),J;A	M,G;A	c,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
A	92a,J;a1:T$32,J;X	G,G;A$76,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB);A	92a,J;C	108(J),F;B	104a,H;A$32,(H)(F*1);C	24(J),F;B$6620516960021240235,N;B	N,(H)(F*1);C	16(J),F;B$-7276294671082564993,N;B	N,(H)(F*1);C	8(J),F;B$-6534734903820487822,N;B	N,(H)(F*1);A	J,F;B$-4942790177982912921,N;B	N,(H)(F*1)
B	m+0(FP),D
A	l1+12(FP),G
A	88a,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20708(SB);E 24a,D
B	m+0(FP),D
A	92a,J
A	l2+16(FP),G
A	88a,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20708(SB);E 24a,D
B	m+0(FP),D
A	92a,J
A	l3+20(FP),G
A	88a,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20708(SB);E 24a,D
B	m+0(FP),D
A	92a,J
A	l4+24(FP),G
A	l5+28(FP),M
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20708(SB);E 24a,D;A	88a,F;A	76a,H;C(H)(F*2),J;C-96(J),J
B	m+0(FP),D
A	92a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn20710(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Q	a2;X	H,H;R	a3;a2:B	32(F),S;B	96a,L;A(L)(S*1),L;T$156,L;A(L)(S*1),N;A	88a,S;C(S)(S*1),H;C	32(H),H;B	F,D
A	l6+32(FP),J
A	72a,G;A	84a,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn19397(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;AY	SIB;V	SIB,H;a3:A	H,80a;B	F,D;A	84a,J;A$96,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+40(FP)
d
a5:A	76a,G;A	G,80(F);A	80a,D
A D,r0+40(FP)
d

TEXT ·Fn20887(SB),$120-44
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
E l6+32(FP),L
E l7+36(FP),U
B	32(D),F;B	F,104a;A	80(D),U;A	U,76a;C-128(U),W;A	W,84a;A	W,80(D);A	J,Z;B	Z,96a;A(Z)(F*1),c;T$144,c;A(c)(F*1),c;C	36(c),L;T$16,J;T$12,c;A(c)(F*1),c;A	c,88a;A(L)(F*1),L;A	L,72a;A(J)(F*1),J;A	J,92a;K	c,c;Y	a0;A	W,J;A	c,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	88a,M;K	M,M
B	m+0(FP),D
A	l1+12(FP),G
B	104a,F;A	92a,J
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	l5+28(FP),S
A	72a,L;A	76a,U;A	84a,W;B	96a,Z;A	88a,c;a0:Y	a1;C(U)(c*1),J;C-128(J),J;A	M,G;A	c,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	104a,F;A	92a,J;A	88a,c;a1:C	56(J),H;B$6620516959819538809,N;B	N,(F)(H*1);C	48(J),H;B$2270897969802886507,N;B	N,(F)(H*1);C	40(J),H;B$-7276294671716946913,N;B	N,(F)(H*1);C	32(J),H;B$5840696475078001361,N;B	N,(F)(H*1);C	24(J),H;B$-6534734903238641935,N;B	N,(F)(H*1);C	16(J),H;B$4354685564936845355,N;B	N,(F)(H*1);C	8(J),H;B$-4942790177534073029,N;B	N,(F)(H*1);A	J,H;B$7640891576956012808,N;B	N,(F)(H*1);C	64(J),H;B$0,(F)(H*1);C	72(J),H;B$0,(F)(H*1);C	208(J),H;B$274877906944,N;B	N,(F)(H*1);A	c,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20717(SB);E 24a,D
B	m+0(FP),D
A	92a,J
A	l2+16(FP),G
A	88a,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20717(SB);E 24a,D
B	m+0(FP),D
A	92a,J
A	l3+20(FP),G
A	88a,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20717(SB);E 24a,D
B	m+0(FP),D
A	92a,J
A	l4+24(FP),G
A	l5+28(FP),M
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn20717(SB);E 24a,D;A	88a,F;A	76a,H;C(H)(F*2),J;C-128(J),J
B	m+0(FP),D
A	92a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn20715(SB);E 16a,D;K	D,D;Q	a2
B	m+0(FP),F
X	H,H;R	a3;a2:
B	m+0(FP),D
B	32(D),F;B	96a,S;A(S)(F*1),S;T$160,S;A(S)(F*1),N;A	88a,F;C(F)(F*1),H;C	64(H),H
A	l6+32(FP),J
A	72a,G;A	84a,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn19397(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;AY	SIB;V	SIB,H;a3:A	H,80a;B	F,D;A	84a,J;A$128,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),F
I	40(F),$0;Q	a4;A	76a,G;A	G,80(F);A	80a,D
A D,r0+40(FP)
d
a4:X	D,D
A D,r0+40(FP)
d

TEXT ·Fn20919(SB),$96-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),J;A	J,76a;T$-128,J;A	J,84a;A	J,80(D);A	H,N;A	M,H;A	G,M;A$128,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn20929(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a1;K	D,D;Y	a0;B	32(F),H;A	76a,M
A	l0+8(FP),J
X	D,D;R	a4;a0:X	D,D;R	a2;a1:X	D,D
A D,r0+24(FP)
d
a2:A	D,80a;B	F,D;A	84a,J;A$128,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),F
I	40(F),$0;Q	a1;A	76a,G;A	G,80(F);A	80a,D
A D,r0+24(FP)
d
a3:w	D;T$4,J;a4:C(D)(M*1),N;C-128(N),N;A	N,N;V(H)(N*1),N;A	N,S;q$5,N;j$1,N;A	S,L;q$7,S;t	S,N;A	L,S;q$4,L;j$1,L;T	L,N;A	S,L;u$25,S;Aj$31,S;T	S,N;A	N,S;Aj$31,N;j$3329,N;T	S,N;C	2(J),S;A	S,S;Ac	N,(H)(S*1);A	L,N;j$1,L;A	N,S;u$28,N;Aj$31,N;T	L,N;A	S,L;u$29,S;Aj$31,S;T	S,N;q$1,L;j$1,L;T	L,N;A	N,S;Aj$31,N;j$3329,N;T	S,N;A	J,S;Ac	N,(H)(S*1);I	D,$127;Q	a3;A$1,D;R	a2

TEXT ·Fn20936(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,76a;X	N,N;R	a4;a0:X	G,G;a1:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a2:A$1,G;R	a1;a3:A	S,M;A	N,G;A	D,N;B	F,D;a4:A	M,68a;A	G,72a;A	N,64a;A$8594220,J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;K	D,D;Y	a5;A	64a,D;R	a6;a5:A	64a,F;K	F,F;Q	a9;A	72a,D;a6:
B	m+0(FP),F
B	32(F),H;A	72a,N;T$20,N;A	N,S;A(S)(H*1),S;K	S,S;Q	a3;A	60a,G;C-4(G),N
A	l0+8(FP),S
T$4,S;A	S,(H)(N*1);K	D,D;Q	a7;B	F,D;A	G,F;R	a2;a7:T$-4,G;A	D,J;A$256,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18912(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	aa;K	D,D;Y	a8;B	F,D;A	60a,F;R	a2;a8:B	F,D;A	60a,F;X	G,G;R	a1;a9:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;A$9108784,J;A$38,G;A$8672261,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;B	32(D),F;A	76a,H;A	H,N;A	68a,S;A	S,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:B	F,D;A	60a,F;X	G,G;R	a1

TEXT ·Fn21020(SB),$104-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),S;A	S,72a;C-16(S),L;A	L,80(D);A	J,L;B	L,88a;A(L)(F*1),L;C-4(S),U;A	U,84a;A	L,(F)(U*1);C-4(S),J;X	M,M;A	M,H;A$1,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn20003(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a0;X	D,D;R	a9;a0:B	32(F),G;A	D,H;A(H)(G*1),G;I	G,$408;Y	a1;I	G,$1172;Q	a6;a1:A	D,80a;A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn18585(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;I	D,$408;Y	a2;B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$9119184,J;A$79,G;A$8481629,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$6,J;A$142,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;X	F,F;R	a4;a2:B	G,D;A	80a,J;B D,(f);A J,8a;P ·gcasmFwdFn18580(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;K	D,D;Q	a3;B	G,D;X	F,F;R	a4;a3:B	32(G),F;C	28(D),H;A(H)(F*1),M;C	1(M),N;A	N,(F)(H*1);K	M,M;A$0,F;AJ	D,F;B	G,D;a4:A	F,76a;A	80a,J;B D,(f);A J,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),G
I	40(G),$0;Q	a7;A	76a,F;K	F,F;Q	a5;B	G,F;X	D,D;R	a9;a5:B	32(G),J;A	84a,H;A(H)(J*1),H;B	88a,M;A	H,(J)(M*1);B	G,F;A	76a,D;R	a9;a6:A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),G
I	40(G),$0;Y	a8;a7:X	D,D
A D,r0+24(FP)
d
a8:B	G,F;X	D,D;a9:A	72a,G;A	G,80(F)
A D,r0+24(FP)
d

TEXT ·Fn21043(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,76a;X	N,N;R	a4;a0:X	G,G;a1:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a2:A$1,G;R	a1;a3:A	S,M;A	N,G;A	D,N;B	F,D;a4:A	M,68a;A	G,72a;A	N,64a;A$8594220,J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;K	D,D;Y	a5;A	64a,D;R	a6;a5:A	64a,F;K	F,F;Q	a9;A	72a,D;a6:
B	m+0(FP),F
B	32(F),H;A	72a,N;T$20,N;A	N,S;A(S)(H*1),S;K	S,S;Q	a3;A	60a,G;C-4(G),N
A	l0+8(FP),S
T$4,S;A	S,(H)(N*1);K	D,D;Q	a7;B	F,D;A	G,F;R	a2;a7:T$-4,G;A	D,J;A$256,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18912(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	aa;K	D,D;Y	a8;B	F,D;A	60a,F;R	a2;a8:B	F,D;A	60a,F;X	G,G;R	a1;a9:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;A$9111073,J;A$38,G;A$8673071,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;B	32(D),F;A	76a,H;A	H,N;A	68a,S;A	S,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:B	F,D;A	60a,F;X	G,G;R	a1

TEXT ·Fn21074(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,76a;X	N,N;R	a4;a0:X	G,G;a1:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a2:A$1,G;R	a1;a3:A	S,M;A	N,G;A	D,N;B	F,D;a4:A	M,68a;A	G,72a;A	N,64a;A$8594220,J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;K	D,D;Y	a5;A	64a,D;R	a6;a5:A	64a,F;K	F,F;Q	a9;A	72a,D;a6:
B	m+0(FP),F
B	32(F),H;A	72a,N;T$20,N;A	N,S;A(S)(H*1),S;K	S,S;Q	a3;A	60a,G;C-4(G),N
A	l0+8(FP),S
T$4,S;A	S,(H)(N*1);K	D,D;Q	a7;B	F,D;A	G,F;R	a2;a7:T$-4,G;A	D,J;A$256,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18912(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	aa;K	D,D;Y	a8;B	F,D;A	60a,F;R	a2;a8:B	F,D;A	60a,F;X	G,G;R	a1;a9:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;A$9108843,J;A$38,G;A$8672292,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;B	32(D),F;A	76a,H;A	H,N;A	68a,S;A	S,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:B	F,D;A	60a,F;X	G,G;R	a1

TEXT ·Fn21081(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,76a;X	N,N;R	a4;a0:X	G,G;a1:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a2:A$1,G;R	a1;a3:A	S,M;A	N,G;A	D,N;B	F,D;a4:A	M,68a;A	G,72a;A	N,64a;A$8594220,J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;K	D,D;Y	a5;A	64a,D;R	a6;a5:A	64a,F;K	F,F;Q	a9;A	72a,D;a6:
B	m+0(FP),F
B	32(F),H;A	72a,N;T$20,N;A	N,S;A(S)(H*1),S;K	S,S;Q	a3;A	60a,G;C-4(G),N
A	l0+8(FP),S
T$4,S;A	S,(H)(N*1);K	D,D;Q	a7;B	F,D;A	G,F;R	a2;a7:T$-4,G;A	D,J;A$256,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18912(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	aa;K	D,D;Y	a8;B	F,D;A	60a,F;R	a2;a8:B	F,D;A	60a,F;X	G,G;R	a1;a9:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;A$9111008,J;A$38,G;A$8673034,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;B	32(D),F;A	76a,H;A	H,N;A	68a,S;A	S,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:B	F,D;A	60a,F;X	G,G;R	a1

TEXT ·Fn21104(SB),$64-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),G;C	8(J),F;C	12(J),S;C	16(J),L;A(F)(G*1),F;A(S)(G*1),S;A(L)(G*1),L;K	M,M;Y	a0;K	F,F;Y	a0;K	S,S;Y	a0;K	L,L;Q	a1;a0:A	N,F;A$-1,(G)(F*1);A	H,F;A$0,(G)(F*1);A$1,D
A D,r0+32(FP)
d
a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
B D,(f);P ·gcasmFwdFn17051(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;K	D,D;Q	a2;B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A$9118415,J;A$572,G;A$8569863,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A$57,J;A$524301,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;X	D,D
A D,r0+32(FP)
d
a2:A	D,52a;C	8(D),F;B	G,D
A	l0+8(FP),J
A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18235(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G;A	52a,J;A	J,H;A	D,(G)(H*1);K	D,D;AC	a5;B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A$9118415,J;A$579,G;A$8569863,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A$57,J;A$524301,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A	52a,J;B D,(f);A J,8a;P ·gcasmFwdFn17052(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:X	D,D
A D,r0+32(FP)
d
a4:X	D,D
A D,r0+32(FP)
d
a5:
A	l3+20(FP),F
A	F,F;A	J,(G)(F*1)
A	l4+24(FP),F
A	F,F;A$16,(G)(F*1);A$1,D
A D,r0+32(FP)
d

TEXT ·Fn21488(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);K	G,G;Q	a0;X	D,D;R	a5;a0:K	J,J;Q	a1;X	D,D;R	a5;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	32(D),F;C	4(J),H;A(H)(F*1),H;C	8(H),M;T$8,G;T$44,H;A(H)(F*1),J;A(M)(F*1),H;A	H,60a;A(G)(F*1),G;A	G,56a;B D,(f);A J,8a;P ·gcasmFwdFn17281(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;K	D,D;Y	a6;A	D,64a;A	60a,J;K	J,J;Y	a2;A	56a,F;K	F,F;Y	a2;A	D,M;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17771(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Y	a3;B	F,G;a2:B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$9129421,J;A$155,G;A$8569735,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$57,J;A$203,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A	64a,J;B D,(f);A J,8a;P ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;Q	a7;X	D,D
A D,r0+16(FP)
d
a3:B	F,D;A	64a,J;B D,(f);A J,8a;P ·gcasmFwdFn17285(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;B	32(D),G
A	l1+12(FP),F
C	28(F),H;A(H)(G*1),M;C	1(M),N;A	N,(G)(H*1);K	M,M;AC	a4;X	D,D;R	a5;a4:
A	l0+8(FP),F
T$8,F;A	F,68a;A(F)(G*1),J;B D,(f);A J,8a;P ·Fn17726(SB)
B	m+0(FP),G
I	40(G),$0;Q	a7;B	32(G),G;A	68a,F
A	l1+12(FP),J
A	J,(G)(F*1);A$1,D;a5:
A D,r0+16(FP)
d
a6:B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$9129421,J;A$148,G;A$8569735,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$57,J;A$524291,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:X	D,D
A D,r0+16(FP)
d
a8:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn21566(SB),$88-12
O
B m+0(FP),D
E l0+8(FP),J
AQ	AL,(D);K	J,J;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),G;A	J,F;B	F,72a;C	8(J),H;A(H)(G*1),J;A(F)(G*1),G;A	G,52a;B D,(f);A J,8a;P ·gcasmFwdFn18459(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),N
C	32(N),S;A(S)(F*1),J;T$36,N;A	N,68a;A(N)(F*1),G;A$9130889,M;A$158,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),N
C	24(N),S;A(S)(F*1),J;T$28,N;A	N,64a;A(N)(F*1),G;A$9130889,M;A$159,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),N
C	16(N),S;A(S)(F*1),J;T$20,N;A	N,60a;A(N)(F*1),G;A$9130889,M;A$160,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),N
C	40(N),S;A(S)(F*1),J;T$44,N;A	N,56a;A(N)(F*1),G;A$9130889,M;A$161,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),J
C	4(J),H;C	52(J),N;C	12(J),S;B$0,(F)(S*1);A	68a,L;B$0,(F)(L*1);A	64a,L;B$0,(F)(L*1);A	60a,L;B$0,(F)(L*1);B$0,(F)(H*1);A	56a,H;B$4294967296,L;B	L,(F)(H*1);B	72a,H;A	52a,U;A	U,(F)(H*1);B	L,(F)(N*1);A$32,(F)(S*1);A$9130889,G;A$148,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Q	a1;a0:
d
a1:
d

TEXT ·Fn21585(SB),$104-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	80(D),F;A	F,60a;T$-32,F;A	F,80(D);A	J,F;B	F,88a;T$32,J;A	J,68a;A(F)(G*1),G;A	G,72a;B D,(f);A J,8a;P ·gcasmFwdFn20067(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),F
A	l0+8(FP),H
T$12,H;A(H)(F*1),J;A$9135365,G;A$131,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),F
A	l0+8(FP),N
C	4(N),S;A(S)(F*1),J;T$8,N;A	N,84a;A(N)(F*1),G;A$9135365,M;A$133,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;B	88a,F;B$0,(G)(F*1)
A	l0+8(FP),H
C	40(H),M;A	M,80a;B$0,(G)(M*1);C	32(H),N;B$0,(G)(N*1);C	24(H),N;A	N,76a;B$0,(G)(N*1);T$16,H;B$0,(G)(H*1);A	84a,H;B$0,(G)(H*1);A	72a,H;A	H,(G)(F*1);K	H,H;Q	a0;X	G,G;R	a1;a0:C	4(H),F;A(F)(G*1),G;a1:A	G,64a;A$9420218,J;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	60a,G;C-20(G),F
B	m+0(FP),H
B	32(H),M;C-4(G),N;A$-1,(M)(N*1);C-8(G),N;A	D,(M)(N*1);C-12(G),N;A$9420218,(M)(N*1);T$-16,G;A$4,(M)(G*1);A	F,G;A$8464842,(M)(G*1);B	H,D;A	68a,J;A	F,G;X	M,M;A	64a,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn20070(SB);E 24a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;K	D,D;Y	a2;B	32(G),D;R	a5;a2:B	G,D;A	68a,J;B D,(f);A J,8a;P ·gcasmFwdFn20067(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
d
a4:B	32(G),D;a5:A	80a,F;A$0,(D)(F*1);A	76a,F;B$2048,(D)(F*1);A	60a,D;A	D,80(G)
d

TEXT ·Fn2160(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,48a;C-16(H),M;A	M,80(D);C	28(J),N;A(F)(N*1),N;K	N,N;Y	a0;B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;R	a1;a0:
A	G,l1+12(FP)
A	M,68a;C	16(J),G;A(G)(F*1),G;T$-8,G;A	G,G;A(F)(G*1),G;B	G,72a;B D,(f);P ·gcasmFwdFn1921(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a1;A	D,60a;B	32(G),F;B	72a,H;A(H)(F*1),H;T$12,H;A(F)(H*1),F;A	D,J;B	G,D;B	F,G;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn1924(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F;B	72a,H;A(H)(F*1),H;C	8(H),M;A(M)(F*1),M;K	M,M;Y	a2;A	M,56a;A	H,H;A(H)(F*1),H;A	H,52a;A	H,G;R	a6;a1:
d
a2:A	60a,J;K	J,J;Q	a3
A	l1+12(FP),G
T$8,G;A$1,(F)(G*1);B	D,G;R	a4;a3:B D,(f);A J,8a;P ·gcasmFwdFn1992(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a1;B	32(G),F
A	l1+12(FP),J
C	8(J),H;A$776,(F)(H*1);A	J,J;A	D,(F)(J*1);a4:A	48a,D;A	D,80(G)
d
a5:A	N,M;a6:C	8(H),N;A	N,N;V(F)(N*1),N;K	N,N;Y	a7;A	H,64a;C	16(H),G;A	H,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn2003(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a1;B	32(F),H;A	48a,M;T$-8,M;A$776,(H)(M*1);A	68a,G;A	G,M;A	D,(H)(M*1);B	F,D;A	60a,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn1929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;A	68a,J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F;A	52a,G;A	64a,H;A	56a,M;a7:T$32,H;A	M,N;u$5,M;T	G,M;I	H,M;AF	a5;R	a2

TEXT ·Fn21627(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),N;K	N,N;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,52a;A	H,68a;X	S,S;R	a4;a0:X	G,G;a1:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a2:A$1,G;R	a1;a3:A	N,G;A	L,N;a4:A	N,L;V(M)(L*1),L;I	L,$115;Q	a6;A	N,64a;A	G,56a;A	S,60a;C	1(N),G;A$8873217,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a5;B	F,D;A	56a,G;A	52a,F
A	l0+8(FP),J
B	H,M;A	60a,S;A	68a,H;R	a6;a5:A	60a,M;K	M,M;Q	a8;B	F,D;A	56a,G;A	52a,F
A	l0+8(FP),J
B	H,M;A	G,S;A	68a,H;a6:C	20(G),N;A	N,L;A(L)(M*1),L;K	L,L;Q	a3;K	S,S;Y	a2;C	4(J),F;A	F,F;A(F)(M*1),F;T$8,F;A(F)(M*1),G;A	S,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn18902(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;K	D,D;Y	a7;B	F,D;A	52a,F;R	a2;a7:B	F,D;A	52a,F;X	G,G;R	a1;a8:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A$9111752,J;A$179,G;A$8674455,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;B	32(D),F;A	68a,H;A	H,N;A	64a,S;A	S,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:X	D,D
A D,r0+16(FP)
d
aa:B	F,D;A	52a,F;X	G,G;R	a1

TEXT ·Fn217(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-32(H),N;A	N,80(D);C	28(J),S;A(S)(F*1),S;C	24(J),L;V(F)(L*1),L;B	·_consts(SB),U;A(U)(F*1),U;C-28(H),W;A	U,(F)(W*1);A	N,U;C-4(H),W;A	W,(F)(U*1);C-24(H),U;C-8(H),W;A	W,(F)(U*1);C-20(H),U;C-12(H),W;A	W,(F)(U*1);C	16(J),F;I	L,$8;A$0,G;Am	F,G;A	S,J;A$8603560,M;A	N,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a1;I	D,$-1;Y	a3;B	32(F),N;A	60a,S;C-4(S),L;A(N)(L*1),L;A(L)(N*1),L;C-8(L),U;A	U,U;A(U)(N*1),M;K	M,M;Q	a0;C	16(L),G;A(G)(N*1),J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn195(SB)
B	m+0(FP),G
I	40(G),$0;Q	a1;B	G,F;R	a3;a0:C-8(S),L;A(L)(N*1),J;T$-12,S;A(S)(N*1),G;C	212(M),S;A(N)(S*1),N;K	N,N;AR	R8B;V	R8B,H;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn169(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a2;a1:
d
a2:B	32(F),G
A	l1+12(FP),J
A	J,H;A	D,(G)(H*1);T$4,D;A(D)(G*1),D;T$8,J;K$64,D;A$262,D;A$6,H;s	H,D;A	D,(G)(J*1);a3:A	60a,D;A	D,80(F)
d

TEXT ·Fn21706(SB),$64-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;I	G,$8192;Q	a0;C	68(M),S;A(S)(F*1),S;K	S,S;Q	a0;X	D,D;R	a8;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	J,G;B	G,48a;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn18343(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),G;B	48a,F;A$0,(G)(F*1)
A	l2+16(FP),F
T$76,F;A	F,44a;A(F)(G*1),G;K	G,G;A$9364157,J;A$9368451,G;s	G,J;B D,(f);A J,8a;P ·gcasmFwdFn18701(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F
A	l0+8(FP),J
C	36(J),H;A	D,(F)(H*1);K	D,D;Y	a9;C	32(J),H;A$9286569,(F)(H*1)
A	l2+16(FP),H
C	80(H),M;A(M)(F*1),N;C	1(N),S;A	S,(F)(M*1);K	N,N;AP	a7;B	48a,M;A	H,(F)(M*1)
A	l3+20(FP),M
K	M,M;Y	a5;C	76(M),N;A(N)(F*1),N;A	44a,S;A(S)(F*1),S;I	S,N;Y	a1;X	D,D;R	a8;a1:C	72(M),N;A(N)(F*1),N;T$72,H;A(H)(F*1),H;I	H,N;Y	a2;X	D,D;R	a8;a2:
A	l1+12(FP),H
I	H,$4096;Q	a3;C	68(M),N;A(N)(F*1),N;K	N,N;Q	a3;X	D,D;R	a8;a3:C	4(J),H;A	H,44a;A(H)(F*1),J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn18343(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),F;A	44a,H;A$0,(F)(H*1)
A	l3+20(FP),M
C	80(M),N;A(N)(F*1),S;C	1(S),L;A	L,(F)(N*1);K	S,S;AP	a4;A	M,(F)(H*1);B	D,G
A	l0+8(FP),J
R	a5;a4:X	D,D;R	a8;a5:C	20(J),H
A	l1+12(FP),M
A	M,(F)(H*1);B	G,D
A	l4+24(FP),G
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn21698(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a8;a6:X	D,D
A D,r0+32(FP)
d
a7:X	D,D;a8:
A D,r0+32(FP)
d
a9:A$-2,D
A D,r0+32(FP)
d

TEXT ·Fn21791(SB),$56-12
O
B m+0(FP),D
E l0+8(FP),J
AQ	AL,(D);K	J,J;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;C	72(J),N;A(N)(F*1),N;C	76(J),S;A(S)(F*1),G;A	N,J;A$9121902,M;A$1387,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),G
A	l0+8(FP),F
T$68,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn17755(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),G
A	l0+8(FP),F
T$24,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),G
A	l0+8(FP),F
T$28,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),G
A	l0+8(FP),F
T$32,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),G
A	l0+8(FP),F
T$36,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),G
A	l0+8(FP),F
T$40,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn17307(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),H
T$4,H;A(H)(F*1),J;A$9121902,G;A$1394,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),H
T$20,H;A(H)(F*1),J;A$9121902,G;A$1395,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),H
T$12,H;A(H)(F*1),J;A$9121902,G;A$1396,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),H
T$8,H;A(H)(F*1),J;A$9121902,G;A$1397,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),H
T$48,H;A(H)(F*1),J;A$9121902,G;A$1398,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),F
A	l0+8(FP),H
T$44,H;A(H)(F*1),J;A$9121902,G;A$1399,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1
A	l0+8(FP),J
A$9121902,G;A$1400,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;Q	a1;a0:
d
a1:
d

TEXT ·Fn21870(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);K	J,J;Y	a2;C-8(F),N;B$0,(M)(N*1);K	G,G;Y	a1;A	G,N;A(N)(M*1),M;K	M,M;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,52a;A	H,68a;X	N,N;R	a5;a0:A$1,G;R	a3;a1:A$1,G;R	a3;a2:X	G,G;a3:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a4:A	M,G;A	N,M;A	D,N;B	F,D;a5:A	M,60a;A	G,64a;A	N,56a;A$8438167,J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;K	D,D;Y	a6;A	56a,D;R	a7;a6:A	56a,F;K	F,F;Q	a9;A	64a,D;a7:
B	m+0(FP),F
B	32(F),H;A	64a,M;T$20,M;A	M,N;A(N)(H*1),N;K	N,N;Q	a4;A	52a,G;C-12(G),M;A	D,(H)(M*1);K	D,D;Q	a8;B	F,D;A	G,F;A$1,G;R	a3;a8:T$-12,G;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn21871(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	aa;A	D,G;B	F,D;A	52a,F;R	a3;a9:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;A$9109628,J;A$273,G;A$8676014,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;B	32(D),F;A	68a,H;A	H,N;A	60a,S;A	S,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:B	F,D;A	52a,F;X	G,G;R	a3

TEXT ·Fn221(SB),$96-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,68a;C-16(H),M;A	M,80(D);C	28(J),N;A(F)(N*1),N;I	N,$1;Q	a4
A	G,l1+12(FP)
A	M,84a;C	56(J),N;V(F)(N*1),N;C	48(J),S;I	N,$6;Q	a0;A	S,N;A(N)(F*1),N;R	a1;a0:
A	J,l0+8(FP)
A	S,80a;A	S,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Y	a3;B	32(F),G
A	l0+8(FP),J
A	D,N;B	G,F
B	m+0(FP),D
a1:A	N,76a;C	16(N),G;C	16(J),H;A(H)(F*1),J;A(G)(F*1),G;A	G,64a;B D,(f);A J,8a;P ·gcasmFwdFn132(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;A	D,72a;B	32(G),F;A	68a,N;T$-8,N;A$776,(F)(N*1);A	84a,J;A	J,N;A	D,(F)(N*1);A	76a,F;T$20,F;B	G,D;A	F,G;A	64a,M;A$1,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn219(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Y	a2;B	32(F),D
A	l1+12(FP),G
C	8(G),J;A$776,(D)(J*1);A	G,G;A	72a,J;A	J,(D)(G*1);R	a6;a2:B	F,D;A	84a,J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Q	a7;B	G,F;R	a6;a3:B	F,D;A$9,G;A$1,F;A$4,J;A	80a,H;R	a5;a4:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$1,G;X	F,F;X	J,J;X	H,H;a5:X	M,M;A	H,N;A	J,H;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a7;a6:A	68a,D;A	D,80(F)
d
a7:
d

TEXT ·Fn22200(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	140(J),F;A	J,J;A(G)(J*1),J;A(F)(G*1),F;K	J,J;Y	a0;A	J,J;A(G)(J*1),J;I	J,$1;Q	a1;a0:X	D,D;R	a3;a1:X	D,D
A D,r0+16(FP)
d
a2:T$4,D;a3:C(D)(F*1),J;C	16(J),J;A	J,J;V(J)(G*1),J;K	J,J;Q	a7;C(D)(F*1),J;C	17(J),J;A	J,J;V(J)(G*1),J;K	J,J;Q	a6;C(D)(F*1),J;C	18(J),J;A	J,J;V(J)(G*1),J;K	J,J;Q	a5;C(D)(F*1),J;C	19(J),J;A	J,J;V(J)(G*1),J;K	J,J;Q	a4;I	D,$60;Q	a2;X	D,D;R	aa;a4:X	D,D;R	a8;a5:X	D,D;R	a8;a6:X	D,D;R	a8;a7:X	D,D;a8:
A D,r0+16(FP)
d
a9:T$4,D;aa:C(D)(F*1),J;C	80(J),J;A	J,J;V(J)(G*1),J;K	J,J;Q	ae;C(D)(F*1),J;C	81(J),J;A	J,J;V(J)(G*1),J;K	J,J;Q	ad;C(D)(F*1),J;C	82(J),J;A	J,J;V(J)(G*1),J;K	J,J;Q	ac;C(D)(F*1),J;C	83(J),J;A	J,J;V(J)(G*1),J;K	J,J;Q	ab;I	D,$60;Q	a9;A$1,D;R	a8;ab:X	D,D;R	a8;ac:X	D,D;R	a8;ad:X	D,D;R	a8;ae:X	D,D;R	a8

TEXT ·Fn22231(SB),$96-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
B	32(D),F;A	80(D),L;A	L,76a;C-80(L),U;A	U,80(D);C	12(J),U;A(U)(F*1),U;I	U,$16384;Q	a6
A	J,l0+8(FP)
A	M,l2+16(FP)
K	G,G;Q	a2;C	340(J),G;A(G)(F*1),G;K	G,G;Q	a0;X	G,G;R	a9;a0:C	8(J),G;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn18216(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;B	32(G),F
A	l0+8(FP),H
T$336,H;A(H)(F*1),J;K	J,J;Y	a1;A	D,72a;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn18082(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;B	32(G),F;A	72a,D;a1:
A	l2+16(FP),J
A	J,J;A	D,(F)(J*1);B	G,D;A	76a,L;A$1,G;R	a9;a2:
A	G,l1+12(FP)
A	H,l3+20(FP)
C	340(J),H;A	H,84a;A(H)(F*1),J;A	N,G;A	S,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17992(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;AC	a3;B	F,D;A	76a,L;X	G,G;R	a9;a3:B	32(F),H;A	76a,G;C-68(G),N;A$0,(H)(N*1);A	84a,S;A(S)(H*1),J;K	J,J;Q	a4;B	F,D;A	G,L;X	G,G;R	a9;a4:A	N,84a;C-64(G),H;A	H,80a;C-68(G),M;B	F,D;A	H,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17994(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a5;B	F,D;A	76a,L;X	G,G;R	a9;a5:B	32(F),L;A	84a,U;A(U)(L*1),S;B	F,D
A	l0+8(FP),J
A	l1+12(FP),G
A	l2+16(FP),M
A	l3+20(FP),H
A	80a,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;P ·gcasmFwdFn22232(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;A	76a,L;A	D,G;B	F,D;R	a9;a6:B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;P ·gcasmFwdFn22232(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:X	D,D
A D,r0+32(FP)
d
a8:A	76a,L;A	D,G;B	F,D;a9:A	L,80(D);A	G,D
A D,r0+32(FP)
d

TEXT ·Fn22605(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);K	J,J;Y	a0;K	G,G;Y	a2;A	G,N;A(N)(M*1),M;K	M,M;Y	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	H,76a;X	N,N;R	a4;a0:X	G,G;a1:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a2:A$1,G;R	a1;a3:A	S,M;A	N,G;A	D,N;B	F,D;a4:A	M,68a;A	G,72a;A	N,64a;A$8908572,J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;K	D,D;Y	a5;A	64a,D;R	a6;a5:A	64a,F;K	F,F;Q	a9;A	72a,D;a6:
B	m+0(FP),F
B	32(F),H;A	72a,N;T$20,N;A	N,S;A(S)(H*1),S;K	S,S;Q	a3;A	60a,G;C-4(G),N
A	l0+8(FP),S
T$4,S;A	S,(H)(N*1);K	D,D;Q	a7;B	F,D;A	G,F;R	a2;a7:T$-4,G;A	D,J;A$32,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18912(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	aa;K	D,D;Y	a8;B	F,D;A	60a,F;R	a2;a8:B	F,D;A	60a,F;X	G,G;R	a1;a9:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;A$9110949,J;A$38,G;A$8673003,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;Q	aa;B	32(D),F;A	76a,H;A	H,N;A	68a,S;A	S,(F)(N*1);A$57,J;A$252,G;A$9040380,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;Y	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:B	F,D;A	60a,F;X	G,G;R	a1

TEXT ·Fn22909(SB),$104-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),S;C	36(J),L;A	J,U;C	124(J),W;A(S)(W*1),Z;A(L)(S*1),L;A	L,76a;A(U)(S*1),J;A	J,80a;K	Z,Z;Y	a4;A	W,92a;C	88(J),U;A	U,88a;V(U)(S*1),Z;w	Z;y	R13B,(S)(U*1);B	·_consts+904(SB),Z;A(Z)(S*1),Z;K	Z,Z;Y	a0;B	64(D),H;E	Z,M;k	H,M;AB	ac;B	56(D),H;AE$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty10(SB),H;k	N,H;Q	ab;B(F),G;r$-40;P	G;r$40
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),S;A	80a,J;A	76a,L;A	88a,U;A	92a,W;a0:C	292(J),F;A(S)(F*1),Z;K	Z,Z;Q	a1;A	F,84a;B D,(f);A J,8a;P ·gcasmFwdFn22928(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),S;A	84a,L;A	D,(S)(L*1);K	D,D;Y	a2;A	92a,W;A	D,Z;B	G,D;a1:A(S)(W*1),G;A	Z,J;B$-1,M;A$1,H;A$-1,N;B D,(f);A J,8a;A G,12a;B M,16a;A H,24a;A N,28a;P ·gcasmFwdFn22917(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),S;B	D,G;a2:B	·_consts+912(SB),H;A(H)(S*1),H;K	H,H;Y	a3;B	64(G),M;E	H,H;k	M,H;AB	aa;B	56(G),M;AE$4,H;B(H)(M*1),D;B	8(H)(M*1),F;B	Ty10(SB),J;k	D,J;Q	a9;B(F),J;B	G,D;r$-40;P	J;r$40
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),S;a3:A	88a,G;V(S)(G*1),F;AH	F;y	DL,(S)(G*1);A	80a,J;A	76a,L;R	a8;a4:C	292(J),G;A(G)(S*1),G;K	G,G;Y	a8;C	17(G),F;V(F)(S*1),F;K$144,F;Q	a5;T$16,G;Ac$1,(S)(G*1);R	a8;a5:A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn22918(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:B	32(G),S;A	80a,J;A	76a,L;a8:C	68(J),G;A$-1,(S)(G*1);C	64(J),G;A	L,(S)(G*1);A	L,D
A D,r0+16(FP)
d
a9:B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);AT	D,D

TEXT ·Fn22939(SB),$56-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	4(J),H;A(H)(F*1),H;A	H,44a;A	J,N;A(N)(F*1),N;C	4(H),S;A	N,(F)(S*1);C	12(H),N;A(N)(F*1),N;C	56(N),S;T$72,N;A(N)(F*1),J;C	20(J),N;C	28(J),L;V(F)(L*1),L;A(S)(F*1),S;A	S,40a;A(N)(F*1),N;AA$2,L;z	a0;C	28(N),L;A(L)(F*1),L;C	24(J),U;A(U)(F*1),U;I	U,L;AB	a2;a0:C	44(N),L;A(L)(F*1),L;K	L,L;Q	a9;C	156(N),L;A(L)(F*1),L;T$168,N;A(N)(F*1),F;I	F,L;z	a1;B D,(f);A J,8a;P ·gcasmFwdFn22943(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),G;R	a5;a1:B D,(f);A J,8a;P ·gcasmFwdFn22944(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),G;R	a5;a2:T$104,N;A(N)(F*1),N;K	N,N;Y	a7;B D,(f);A J,8a;P ·gcasmFwdFn22942(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:X	D,D
A D,r0+24(FP)
d
a4:B	32(G),G;a5:K	D,D;Y	a6;A	D,L;R	a9;a6:A	44a,H
A	l2+16(FP),M
A	40a,S;B	G,F
A	l1+12(FP),G
a7:C(S)(G*4),J;C	36(J),J;A	J,J;A	M,N;Ag$16,M;X	N,M;j$-16711936,M;q$8,M;A	N,S;Ag$24,N;X	N,M;A	M,(F)(J*1);I	G,$7;Y	a8;X	L,L;R	a9;a8:C	18(H),G;y	R9B,(F)(G*1);X	L,L;a9:A	L,D
A D,r0+24(FP)
d

TEXT ·Fn22955(SB),$40-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),H;A	J,N;A(N)(H*1),S;K	S,S;Y	a0
B	D,m+0(FP)
B	N,24a;R	a1;a0:
d
a1:C	44(S),L;C	12(S),U;A(U)(H*1),U;C	8(U),W;A(H)(W*1),Z;A(H)(L*1),L;I	Z,S;Q	a2;A	L,(H)(W*1);a2:C	40(S),W;A(W)(H*1),W;K	W,W;Q	a3;C	4(U),Z;A	L,(H)(Z*1);K	L,L;Q	a4;C	41(U),L;y$2,(H)(L*1);A	U,L;A$0,(H)(L*1);R	a6;a3:C	44(W),Z;A	L,(H)(Z*1);K	L,L;Y	a5;a4:T$40,L;A	W,(H)(L*1);R	a6;a5:A	U,L;A	W,(H)(L*1);a6:C	28(S),L;n(H)(L*1),W;j$65520,W;AD$1,W;Ac	W,(H)(L*1);C	32(S),L;B(H)(L*1),L;Al	L,L;Q	a7;C	40(U),L;V(H)(L*1),L;K	L,L;Y	a7;C	52(U),L;A	S,S;B	·_consts+920(SB),U;l	H,U;E(U),U;B	64(D),W;A(L)(H*1),J;A(H)(S*1),G;k	W,U;AB	aa;B	56(D),H;AE$4,U;B(H)(U*1),S;B	8(H)(U*1),F;B	Ty5(SB),H;k	S,H;Q	a9;B(F),H;X	M,M;P	H
B	m+0(FP),D
I	40(D),$0;Q	a8;B	32(D),H;B	24a,N;a7:A(H)(N*1),S;K	S,S;Q	a1;R	a0;a8:
d
a9:B	S,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);AT	D,D

TEXT ·Fn22989(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C	16(J),H;n(H)(F*1),N;K$18,N;Y	a7
B	D,m+0(FP)
A	H,60a;AA$10,N;z	a3;A	J,S;B	S,64a;A(S)(F*1),L;C	12(J),U;A	U,56a;T(F)(U*1),L;K	L,L;AC	a0;AA$4,N;z	a3;A$1,L;a0:
A	J,l0+8(FP)
A	L,G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn22914(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;K	D,D;Y	a1;A$7,D;R	a8;a1:B	32(F),H;B	64a,N;A(N)(H*1),M;K	M,M;Y	a2;B	H,72a
A	l0+8(FP),N
T$8,N;A(N)(H*1),J;A	56a,N;T(H)(N*1),J;B	F,D;X	G,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB)
B	m+0(FP),F
B	72a,H;B	64a,N;a2:A	56a,G;A(G)(H*1),M;T(H)(N*1),M;A	M,(H)(G*1);A	60a,G;n(G)(H*1),N;j$-1537,N;Ac	N,(H)(G*1);B	F,D
A	l0+8(FP),J
B	H,F;A	G,H;a3:C	24(J),G;A(G)(F*1),G;K	G,G;Y	a4;C	8(J),G;A(F)(G*1),G;C	32(J),M;A(M)(F*1),M;I	M,G;Y	a7;a4:B D,(f);A J,8a;P ·gcasmFwdFn22990(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:K	D,D;Q	a8;B	32(G),F;A	60a,G;n(G)(F*1),N;A	G,H;a7:j$49151,N;Ac	N,(F)(H*1);X	D,D;a8:
A D,r0+16(FP)
d

TEXT ·Fn2300(SB),$184-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),W;C-16(W),Z;A	Z,80(D);C-4(W),c;A$0,(F)(c*1);C-8(W),c;A$0,(F)(c*1);C-12(W),c;A$1,(F)(c*1);C-14(W),c;Ac$0,(F)(c*1);A	Z,c;Ac$0,(F)(c*1);A	J,c;A(c)(F*1),N;C	12(N),S;A(S)(F*1),S;I	S,N;Q	a0;X	G,G;R	a7;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	W,152a;A	Z,164a;B	c,168a;X	N,N;R	a2;a1:
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),M
A	Z,S;B	W,F;A	D,N
B	m+0(FP),D
A	152a,W;A	164a,Z;a2:A	S,160a;A	N,156a;A	S,c;A(F)(c*1),c;C	4(S),N;A(N)(F*1),F;A	Z,80a;C-14(W),Z;A	Z,84a;C-4(W),Z;A	Z,88a;C-8(W),Z;A	Z,92a;T$-12,W;A	W,96a;B$0,100a;X	N,N;A	M,S;A	H,L;A	N,U;A	F,M;A	G,H;A	c,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;A U,36a;A 80a,W;A W,40a;A 84a,W;A W,44a;A 88a,W;A W,48a;A 92a,W;A W,52a;A 96a,W;A W,56a;A 100a,W;A W,60a;A 104a,W;A W,64a;P ·gcasmFwdFn2301(SB);E 72a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;I	D,$-1;Y	a6;B	32(F),W;K	D,D;Q	a3
A	l0+8(FP),J
A	156a,D;R	a4;a3:
A	l0+8(FP),J
C	40(J),Z;V(W)(Z*1),Z;AA$5,Z;z	a5;a4:A	160a,Z;T$12,Z;A(Z)(W*1),Z;B	168a,c;A(W)(c*1),G;I	G,Z;Q	a1;A	152a,W;A	D,G;B	F,D;R	a7;a5:A	152a,W;A	D,G;B	F,D;R	a7;a6:A	152a,W;A	D,G;B	F,D;a7:A	W,80(D);A	G,D
A D,r0+24(FP)
d
a8:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn23149(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	ag;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	24(J),M;C	16(J),N;V(H)(N*1),S;A(M)(H*1),L;K	S,S;Y	a4;B	·_consts+928(SB),S;l	S,H;E(H),H;B	64(D),S;k	S,H;AB	af;B	56(D),S;AE$4,H;B(H)(S*1),U;B	8(H)(S*1),F;B	Ty2(SB),H;k	U,H;Q	ae;A	M,52a;A	N,48a;B(F),G;A	L,J;r$-16;P	G;r$16
B	m+0(FP),G
I	40(G),$0;Q	a8;B	32(G),H;K	D,D;AI	a2;B	·_consts+304(SB),M;A(M)(H*1),M;I	M,$44;Q	a1
A	l0+8(FP),J
R	a3;a1:
A	l0+8(FP),J
C	20(J),N;A	M,(H)(N*1);R	a3;a2:A	48a,M;y$0,(H)(M*1)
A	l0+8(FP),J
a3:A	52a,M;A(M)(H*1),L;R	a5;a4:B	D,G;a5:K	L,L;Y	a7;B	·_consts+936(SB),M;A(H)(M*1),M;K	M,M;Y	a6;B	·_consts+944(SB),M;l	M,H;E(H),H;B	64(G),M;k	M,H;AB	ad;B	56(G),M;AE$4,H;B(H)(M*1),D;B	8(H)(M*1),F;B	Ty2(SB),H;k	D,H;Q	ac;A	L,44a;B(F),H;B	G,D;A	L,J;r$-16;P	H;r$16
B	m+0(FP),G
I	40(G),$0;Q	a8;B	32(G),H;B	·_consts+960(SB),M;t	D,(H)(M*1);B	·_consts+968(SB),M;AH(H)(M*1)
A	l0+8(FP),J
A	44a,L;a6:l	·_consts+952(SB),H;E(H),H;B	64(G),M;k	M,H;AB	ab;B	56(G),M;AE$4,H;B(H)(M*1),D;B	8(H)(M*1),F;B	Ty8(SB),H;k	D,H;Q	aa;B(F),H;B	G,D;A	L,J;r$-16;P	H;r$16
B	m+0(FP),D
I	40(D),$0;Q	a8;B	D,G
A	l0+8(FP),J
a7:B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn23124(SB)
B	m+0(FP),G
I	40(G),$0;Y	a9;a8:X	D,D
A D,r0+16(FP)
d
a9:T$32,80(G);X	D,D
A D,r0+16(FP)
d
aa:B	H,J;B	Ty3(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:B	H,J;B	Ty3(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	U,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:R	ag

TEXT ·Fn23764(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	G,H;V(H)(F*1),H;I	H,$118;Q	a1;T$8,G;A(F)(G*1),G;A	G,H;V(H)(F*1),H;K	H,H;Y	a0;C	20(J),M;n(F)(M*1),M;K	M,M;A$63,N;A$95,S;s	S,N;A$42,S;A$37,L;s	L,S;X	D,D;R	a4;a0:X	D,D;R	a2;a1:X	D,D
A D,r0+16(FP)
d
a2:C	24(J),G;A(F)(G*1),J;I	J,D;AI	a1;A	D,(F)(G*1);R	a1;a3:A	G,H;A	L,G;a4:C	1(G),L;K	M,M;Q	a5;I	H,$91;Y	a6;a5:A	L,G;V(G)(F*1),G;I	H,S;AR	R11B;V	R11B,U;I	H,N;AR	SIB;V	SIB,H;j	H,U;T	U,D;R	a9;a6:C	1(G),H;V(H)(F*1),H;K	H,H;Y	a8;C	2(G),L;R	a8;a7:w	L;a8:A	L,G;V(G)(F*1),G;K	G,G;Y	a9;I	G,$93;Q	a7;a9:K	G,G;Q	a3;R	a2

TEXT ·Fn23963(SB),$88-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AQ	AL,(D);A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,52a
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn22857(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a1;K	D,D;Y	a0;A$7,D;R	a7;a0:A	52a,F;w	F;A	F,56a;A	F,J;l$48,J;B	J,64a;B	G,D;B D,(f);B J,8a;P ·gcasmFwdFn22859(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	40(G),$0;Y	a2;a1:X	D,D
A D,r0+32(FP)
d
a2:K	D,D;Q	a3;A$7,D;R	a7;a3:A	D,60a;B	F,72a;B	64a,M;K	M,M;Y	a4;A	D,J;B	G,D;X	G,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB);A	60a,D
B	m+0(FP),G
B	72a,F;a4:C	48(D),J;A	D,H;A	J,(F)(H*1);A	52a,H;I	H,$-1;Y	a5;B	G,D
A	l1+12(FP),G
A	56a,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	60a,D;B	72a,F;a5:C	40(D),G
A	l4+24(FP),J
A	J,(F)(G*1);C	4(D),G
A	l2+16(FP),J
A	J,(F)(G*1)
A	l0+8(FP),G
C	44(G),J;A(J)(F*1),H;A	D,(F)(J*1);C	44(D),J;A	H,(F)(J*1);K	H,H;Q	a6;T$48,G;A	D,(F)(G*1);a6:
A	l3+20(FP),G
C	8(G),J;A(J)(F*1),J;C	20(D),H;A	J,(F)(H*1);A	G,G;B(F)(G*1),G;C	12(D),J;B	G,(F)(J*1);C	36(D),G;A$15689,(F)(G*1);C	28(D),G;A$15687,(F)(G*1);C	32(D),G;A$15688,(F)(G*1);X	D,D;a7:
A D,r0+32(FP)
d

TEXT ·Fn24012(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	24(J),F;A(F)(G*1),F;T$52,F;A(F)(G*1),F;K	F,F;Q	a7;a0:
B	D,m+0(FP)
C	20(J),F;A(F)(G*1),J;A	J,F;B	F,64a;A(F)(G*1),H;A(H)(G*1),H;T$40,H;C	8(J),M;A(M)(G*1),N;B(G)(H*1),H;B	H,56a;K	N,N;Y	a1;A	J,48a;A	M,52a;B D,(f);A J,8a;P ·gcasmFwdFn24026(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),F;K	D,D;Q	a6;A	52a,H;A$0,(F)(H*1);B	G,D;A	48a,J;B	F,G;a1:C	4(J),F;A(F)(G*1),J;A	J,44a;B D,(f);A J,8a;P ·gcasmFwdFn24014(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	44a,F;C	52(F),H;A(H)(G*1),J;K	J,J;Q	a2;C	44(F),J;A(J)(G*1),J;R	a5;a2:A$0,(G)(H*1);B D,(f);A J,8a;P ·gcasmFwdFn23062(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:X	D,D
A D,r0+16(FP)
d
a4:B	32(G),G;A	44a,F;C	44(F),H;A(H)(G*1),H;K	H,H;s	H,D;A	D,J;a5:T$44,F;A$0,(G)(F*1);B	G,F;A	J,D;a6:B	64a,G;A(F)(G*1),G;A(F)(G*1),G;T$40,G;B	56a,J;B	J,(F)(G*1)
A D,r0+16(FP)
d
a7:C	24(F),H;A(H)(G*1),H;I	H,$1;Q	a8;A	F,H;A(H)(G*1),H;I	H,J;Q	a8;C	60(F),H;AD$32,(G)(H*1);a8:T$4,F;A(F)(G*1),F;K	F,F;Q	a7;R	a0

TEXT ·Fn2415(SB),$80-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),F;A	F,60a;T$-4128,F;A	F,68a;A	F,80(D);A	G,J;A$9836296,G;B D,(f);A J,8a;A G,12a;P ·Fn37992(SB);E 16a,D
B	m+0(FP),F
B	32(F),H
A	l1+12(FP),M
C(M)(D*1),N;A	N,S;V(S)(H*1),S;K	S,S;A$0,S;s	N,S;K	S,S;Y	a0;X	G,G;R	a9;a0:
A	l3+20(FP),J
K	J,J;Y	a1;A	J,N;V(N)(H*1),N;K	N,N;Q	a3;a1:
A	l2+16(FP),N
T$-4094,N;I	N,$-4097;z	a2;X	G,G;R	a9;a2:A	68a,N;A	N,S;A	M,(H)(S*1);A	60a,J;T$-4096,J;B	F,D;A$4096,G;A$9834883,M;A	N,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11086(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;B	32(F),N;R	a6;a3:
A	l2+16(FP),H
A	l4+24(FP),N
C(N)(H*1),H;C-4093(H),H;I	H,$-4097;z	a4;X	G,G;R	a9;a4:B	F,D;A$9836296,G;B D,(f);A J,8a;A G,12a;P ·Fn37992(SB);E 16a,D
B	m+0(FP),F
B	32(F),H
A	l3+20(FP),M
C(M)(D*1),N;A	N,S;V(S)(H*1),S;K	S,S;A$0,S;s	N,S;K	S,S;Y	a5;X	G,G;R	a9;a5:A	60a,J;C-4108(J),N;A	M,(H)(N*1);C-4112(J),N
A	l1+12(FP),S
A	S,(H)(N*1);C-4096(J),N;C-4112(J),H;B	F,D;A	N,J;A$4096,G;A$9834667,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11086(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;B	32(F),N;a6:A	D,64a;B	·_consts+48(SB),S
A	l0+8(FP),J
T	J,S;A$0,(N)(S*1);C	148(J),S;y$0,(N)(S*1);A	J,S;A(N)(S*1),G;A	60a,M;T$-4096,M;A	D,H;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn2414(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:X	D,D
A D,r0+32(FP)
d
a8:A	64a,G;I	D,G;AY	CL;V	CL,G;a9:A	60a,J;A	J,80(F);A	G,D
A D,r0+32(FP)
d

TEXT ·Fn24430(SB),$96-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;C-128(H),N;A	N,80(D);C	4(J),S;A(S)(F*1),L;K	L,L;Y	a0;A	J,L;A(F)(L*1),L;y$0,(F)(L*1);a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,56a;A	N,76a;A	S,84a;A$0,(F)(S*1);R	a2;a1:B	F,D;A	J,G;A	76a,N;a2:A	N,J;A	G,M;A$128,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37931(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ak;B	32(F),H;K	D,D;Q	a9
A	l1+12(FP),J
C	68(J),N;A(H)(N*1),S;K	S,S;AI	a3;A	J,S;A(H)(S*1),S;R	a5;a3:A	N,80a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn37920(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),J
A	J,H;A(H)(F*1),H;K	D,D;Q	a4;A	80a,N;A	H,S;B	F,H;B	G,F;R	a5;a4:A	H,68a;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn37921(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),J
A	80a,N;A	68a,S;B	F,H;B	D,F;a5:AA$5,S;AF	ag;A(H)(N*1),N;K	N,N;AI	a6;A	J,N;A(H)(N*1),N;R	a8;a6:B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn37920(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),J
A	J,H;A(H)(F*1),H;K	D,D;Q	a7;A	H,N;B	F,H;B	G,F;R	a8;a7:A	H,64a;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn37921(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),J
B	F,H;A	64a,N;B	D,F;a8:
A	l2+16(FP),S
A	S,L;l	H,L;AA$4,N;Av(L);R	ae;a9:A	D,72a
A	l1+12(FP),J
C	68(J),G;A(H)(G*1),G;K	G,G;AI	aa;A	J,G;A(H)(G*1),G;R	ac;aa:B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn37920(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),J
A	J,H;A(H)(F*1),H;K	D,D;Q	ab;A	72a,D;A	H,G;B	F,H
B	m+0(FP),F
R	ac;ab:A	H,60a;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn37921(SB)
B	m+0(FP),D
B	32(D),F;A	72a,D;B	F,H;A	60a,G
B	m+0(FP),F
ac:
A	l2+16(FP),M
A	M,M;l	M,H;AA$4,G;Av(H);A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;K	D,D;Q	ad
B	m+0(FP),D
B	32(D),H;B	D,F
A	l1+12(FP),J
A	l2+16(FP),S
R	ae;ad:
A	l0+8(FP),J
A	72a,G;A	D,M
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25394(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ak;K	D,D;Q	aj;B	32(F),H
A	l1+12(FP),J
A	l2+16(FP),S
ae:
A	l0+8(FP),N
A	N,L;A	84a,U;A(H)(U*1),W;A(H)(L*1),L;K	W,W;Y	af;C(W)(L*1),L;C-1(L),L;A	L,L;V(L)(H*1),L;I	L,$10;Y	ai;af:A	S,L;V(H)(L*1),H;I	H,$1;Q	a1;R	ah;ag:A$26,D;R	aj;ah:B	F,D;A	N,J;A$9843598,G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25394(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	aj;R	ak;ai:X	D,D;aj:A	56a,G;A	G,80(F)
A D,r0+24(FP)
d
ak:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn24468(SB),$88-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-272(F),H;B	32(D),N;A	H,80(D);K	M,M;Y	a6;C	8(M),S;A(S)(N*1),S;T$4,S;A(N)(S*1),S;K	S,S;Y	a6;C	1075(S),L;V(L)(N*1),U;AA$6,U;z	a6;C	2064(S),U;A(U)(N*1),W;K	W,W;Y	a0;T$4,W;A(N)(W*1),W;K	W,W;AP	a6;a0:A	M,W;A(W)(N*1),Z;T$8,Z;A(Z)(N*1),N;K	N,N;AP	a6
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	F,48a;A	H,56a;A	S,52a;A	L,68a;A	U,64a;B	W,72a;T$-256,F;A	F,60a;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn24604(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;B	32(F),N;A	48a,S;C(D)(S*1),L;C-256(L),L;A	L,L;y$0,(N)(L*1);A	68a,L;V(L)(N*1),L;AA$6,L;AF	a1;B	F,D;A	S,F;R	a6;a1:A	64a,L;A(L)(N*1),L;K	L,L;Y	a2;T$4,L;A(N)(L*1),L;K	L,L;AC	a2;B	F,D;A	S,F;R	a6;a2:B	72a,L;A(L)(N*1),L;T$8,L;A(L)(N*1),L;K	L,L;AC	a3;B	F,D;A	S,F;R	a6;a3:
A	l1+12(FP),L
T$4,L;A(L)(N*1),L;A	56a,H;A	H,U;A	L,(N)(U*1);T$-268,S;A	60a,L;A	L,(N)(S*1);B	F,D;A	52a,J
A	l2+16(FP),G
A$8620646,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn24491(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:B	F,D;A	48a,F;a6:A	F,80(D);X	D,D
A D,r0+24(FP)
d

TEXT ·Fn24643(SB),$104-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),S;C-16(S),L;A	L,80(D);C	8(J),U;A(U)(F*1),M;C	40(M),U;A	U,W;A(W)(F*1),Z;K	Z,Z;Q	a0;A$1,Z;R	a1;a0:C	8(Z),c;A(c)(F*1),c;T$12,Z;A(Z)(F*1),Z;I	Z,c;At	R13B;V	R13B,Z;a1:K	Z,Z;Y	a2;X	G,G;R	aa;a2:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	S,76a;A	L,84a;A	M,80a;B	W,88a;C	4(J),L;A(L)(F*1),J;T$-4,S;A	U,M;X	H,H;A	H,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;P ·gcasmFwdFn24306(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;B	32(F),N;K	D,D;Y	a6;I	D,$81;Q	a5
A	l1+12(FP),J
K	J,J;Y	ab;C	1075(J),S;V(S)(N*1),S;AA$6,S;z	ab;C	2064(J),S;A(S)(N*1),S;K	S,S;Y	a3;T$4,S;A(S)(N*1),S;K	S,S;AP	ab;a3:
A	l0+8(FP),G
A	G,S;A(S)(N*1),S;T$8,S;A(S)(N*1),S;K	S,S;AP	ab;B	88a,S;A(N)(S*1),S;K	S,S;Y	a4;X	D,D;R	ad;a4:X	D,D;R	ac;a5:A	76a,S;A	D,G;B	F,D;R	aa;a6:B	88a,G;A(N)(G*1),G;K	G,G;Q	a7;A$1,G;R	a8;a7:C	8(G),J;A(J)(N*1),J;T$12,G;A(G)(N*1),G;I	G,J;At	CL;V	CL,G;a8:K	G,G;A$81,D;A$0,G;s	G,D;A	76a,S;A	D,G;B	F,D;R	aa;a9:X	D,D
A D,r0+16(FP)
d
aa:A	S,80(D);A	G,D
A D,r0+16(FP)
d
ab:A	80a,J;T$144,J;V(J)(N*1),H;AD$64,H;y	SIB,(N)(J*1);B	F,D;A	76a,S;A$81,G;R	aa;ac:A	84a,H;A	H,S;A	D,(N)(S*1);B	F,D;A$9249792,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn24491(SB)
B	m+0(FP),F
I	40(F),$0;Q	a9;B	32(F),N;R	ab;ad:C	12(S),L;C	8(S),U;T(N)(L*1),D;t(N)(U*1),D;A	S,S;A(S)(N*1),S;K	S,S;Q	ad;R	ac

TEXT ·Fn24751(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;C-16(M),H;A	H,80(D);C	4(G),N;A(N)(F*1),S;A	S,L;q$6,S;C	64(J),U;A(U)(F*1),U;I	U,S;AB	a0;C	60(J),U;A	U,U;A(U)(F*1),U;C(U)(S*8),S;A	S,S;A	L,L;A	G,U;B	L,G;B$-2,W;ROLQ	G,W;ANDQ	W,(F)(S*1);R	a1;a0:A	G,U;a1:A(N)(F*1),S;A	S,L;q$6,S;C	40(J),W;A(W)(F*1),W;I	W,S;AB	a2;C	36(J),W;A	W,W;A(W)(F*1),W;C(W)(S*8),W;A	W,W;B(W)(F*1),Z;C	44(J),c;A	L,L;BTSQ	L,Z;B	Z,(F)(W*1);A(c)(F*1),L;I	L,S;AB	a2;A	S,(F)(c*1);a2:C	8(U),S;A(S)(F*1),L;I	L,$3;Y	a7;C	1075(U),L;V(L)(F*1),L;AA$6,L;z	a5;A	M,48a;A	N,60a;A	S,56a;C	2064(U),L;A(L)(F*1),L;K	L,L;Y	a3;T$4,L;A(L)(F*1),L;K	L,L;AP	a5;B	·_consts+976(SB),L;A(F)(L*1),L;K	L,L;AC	a4;R	a5;a3:B	·_consts+976(SB),L;A(F)(L*1),L;K	L,L;AP	a5;a4:
B	D,m+0(FP)
A	U,52a;B	·_consts+984(SB),N;A(N)(F*1),N;A	H,S;A	N,(F)(S*1);A	U,J;A$9158803,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn24494(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6;B	32(F),D;A	48a,M;A	60a,N;A	56a,S;A	52a,U;B	D,G;B	F,D;B	G,F;a5:A$3,(F)(S*1);C	348(U),G;A(G)(F*1),G;C	1936(U),J;A	G,(F)(J*1);C	296(U),G;A(G)(F*1),G;C	1940(U),J;A	G,(F)(J*1);C	2164(U),G;A(G)(F*1),J;C	2163(U),H;V(H)(F*1),H;j$-65537,J;I	H,$4;A$0,H;A$65536,S;Am	S,H;AD	H,J;A	J,(F)(G*1);R	a7;a6:
d
a7:C	20(U),G;A(G)(F*1),G;K	G,G;Y	a8;A(F)(N*1),J;I	J,$-1;Y	a8;A	J,H;q$6,J;C	52(G),N;A(N)(F*1),N;I	N,J;AB	a8;C	48(G),N;A	N,N;A(F)(N*1),N;C(N)(J*8),N;A	N,N;B(F)(N*1),S;T$56,G;A	H,H;BTSQ	H,S;B	S,(F)(N*1);A(G)(F*1),H;I	H,J;AB	a8;A	J,(F)(G*1);a8:A	M,80(D)
d

TEXT ·Fn24890(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	ac;a0:B	32(D),H;C-32(N),M;A	M,80(D);l	·_consts+992(SB),H;E(H),H;B	64(D),M;k	M,H;AB	ab;B	56(D),M;AE$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;k	N,H;Q	aa
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B(F),H;A$1,J;A$144,G;r$-32;P	H;r$32
B	m+0(FP),H
I	40(H),$0;Q	a5;K	D,D;Q	a1;A$27,G;R	a7;a1:B	32(H),G;C	141(D),F;y$3,(G)(F*1);C	76(D),F;A$16324,(G)(F*1);C	72(D),F;A$16325,(G)(F*1);C	88(D),F;C	100(D),M;Ac$0,(G)(M*1);C	92(D),M;B$0,(G)(M*1);A	F,F;A$24603156,(G)(F*1);C	104(D),F;Ac$0,(G)(F*1);B	·_consts+1000(SB),F;n(G)(F*1),F;C	102(D),M;Ac	F,(G)(M*1)
A	l0+8(FP),J
C	304(J),F;A(G)(F*1),F;C	106(D),N;V(N)(G*1),S;j$248,S;AD$1,S;y	R9B,(G)(N*1);I	F,$1;Y	a2;A	F,N;u$2,F;A	N,S;u$3,N;j$64,N;A	S,L;j$1,S;AS	S;j$3,S;A	F,U;j$8,F;AD	S,F;AD	F,N;j$16,U;A	N,F;AD$384,N;K$64,L;s	N,F;AD	F,U;K	U,U;Y	a2;Ac	U,(G)(M*1);a2:A	D,60a;C	108(D),F;C	120(D),M;A$65536,(G)(M*1);C	116(D),M;A$0,(G)(M*1);A	F,F;B$0,(G)(F*1);T$1096,J;A	J,56a;B	H,D;B D,(f);A J,8a;P ·gcasmFwdFn25425(SB)
B	m+0(FP),D
B	32(D),G;A	60a,J;A	J,F;A$0,(G)(F*1);A	56a,F;A	F,F;B(F)(G*1),F;C	16(J),H;B	F,(G)(H*1)
A	l0+8(FP),F
T$1104,F;B(F)(G*1),F;C	24(J),H;B	F,(G)(H*1);C	32(J),F;C	48(J),H;A	H,68a;C	80(J),H;A	H,64a;V(H)(G*1),M;AD$2,M;y	DIB,(G)(H*1);A	F,J;A$65536,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25391(SB)
B	m+0(FP),D
A	68a,J;A$65536,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25391(SB)
B	m+0(FP),D
B	32(D),G;A	64a,F;V(F)(G*1),H;AD$1,H;y	SIB,(G)(F*1)
A	l1+12(FP),J
A$8746239,G;A	60a,M;A$16326,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn25190(SB);E 24a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;K	D,D;Y	a3;B	G,H;A$27,G;R	a7;a3:B	32(G),H;l	·_consts+992(SB),H;E(H),H;B	64(G),M;k	M,H;AB	a9;B	56(G),M;AE$4,H;B(H)(M*1),D;B	8(H)(M*1),F;B	Ty0(SB),J;k	D,J;Q	a8;B(F),H;B	G,D;A$1,J;A$44,G;r$-32;P	H;r$32
B	m+0(FP),H
I	40(H),$0;Q	a5;K	D,D;Q	a4;A$27,G;R	a7;a4:
A	l0+8(FP),J
A$8398622,G;A	D,M;B	H,D;A$16327,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn24522(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:K	D,D;A$0,G;A$27,J;s	J,G;B	F,H;a7:T$32,80(H);A	G,D
A D,r0+16(FP)
d
a8:B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:AT	D,D;R	ac

TEXT ·Fn24896(SB),$96-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;C-16(F),H;A	H,80(D);K	J,J;Y	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	F,68a;A	H,76a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,64a
B	m+0(FP),G
B	32(G),F;A	80(G),H;A	H,60a;C-32(H),M;A	M,80(G);B	·_consts+1008(SB),N;V(F)(N*1),N;K	N,N;Y	a0;B	·_consts+1016(SB),S;V(S)(F*1),S;K	S,S;Y	a0;C-8(H),S;B$0,(F)(S*1);C-16(H),S;B$0,(F)(S*1);C-24(H),S;B$0,(F)(S*1);A	M,S;B$0,(F)(S*1);A$9595541,J;R	al;a0:AK	R8B,F;B	G,D
A	l0+8(FP),J
A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37989(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;R	a3;a1:X	G,G;a2:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a3:A	60a,N;A	N,80(F)
A	l0+8(FP),J
t	J,D;A	64a,N;I	N,D;Q	a4;B	·_consts+1024(SB),M;l	M,H;E(H),H;B	64(F),M;k	M,H;AB	aj;B	56(F),M;AE$4,H;B(M)(H*1),D;B	8(M)(H*1),H;B	Ty2(SB),M;k	D,M;Q	ai;B(H),G;B	F,D;B	H,F;r$-32;P	G;r$32
B	m+0(FP),G
I	40(G),$0;Q	ae;A	68a,F;A	D,J;B	G,D;A	J,G;R	a2;a4:A	68a,N;C-4(N),S;A$2000,(H)(S*1);C-8(N),S;A$0,(H)(S*1);A	76a,S;A	S,L;B	L,80a;B$0,(H)(L*1)
A	l1+12(FP),U
K	U,U;Q	a7;B	F,D;A	S,J;A$9599225,G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25394(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ae;K	D,D;Y	a5;B	F,D;A	68a,F;X	G,G;R	a2;a5:B	32(F),H
A	l0+8(FP),J
A	68a,N;A	76a,S;B	80a,L
A	l1+12(FP),U
R	a7;a6:B	32(F),H;A	72a,J;w	J;A	68a,N;A	76a,S;B	80a,L
A	l1+12(FP),U
a7:A	J,72a;A	J,W;V(H)(W*1),W;I	W,$34;Y	a8;I	W,$92;Q	a9;a8:B	F,D;A	S,J;A$9165863,G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25394(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ae;K	D,D;Q	ab;A	72a,J;A	76a,S;R	aa;a9:K	W,W;Y	ad;aa:B	F,D;A	J,G;A$1,M;A	S,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25394(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ae;K	D,D;Y	a6;R	ac;ab:B	F,D;A	68a,F;X	G,G;R	a2;ac:B	F,D;A	68a,F;X	G,G;R	a2;ad:K	U,U;Q	ah;B	F,D;A	S,J;A$9599225,G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25394(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	af;ae:X	D,D
A D,r0+16(FP)
d
af:K	D,D;Y	ag;B	F,D;A	68a,F;X	G,G;R	a2;ag:B	32(F),H;A	68a,N;B	80a,L;ah:A(H)(L*1),G;B	F,D;A	N,F;R	a2;ai:B	M,J;B	Ty3(SB),G;P	Tsig(SB);aj:P	Tbnd(SB);ak:w	J;B	M,G;al:A	N,S;q$3,N;j$28,N;C(N)(H*1),N;C-32(N),N;A	N,N;AN(N)(F*1),L;E(L),L;E	S,S;B	G,M;B	S,G;A$1,U;u	G,U;E	U,S;ORQ	S,L;A	L,(F)(N*1);A	J,N;V(N)(F*1),N;K	N,N;Q	ak
A	l0+8(FP),J
A	J,N;V(N)(F*1),N;K	N,N;Y	am;A	J,G;R	ao;am:A	J,D;B	F,H;B	M,F;R	a3;an:A	N,J;A	S,N;ao:A	N,S;q$3,N;j$28,N;C(N)(H*1),N;C-32(N),N;A	N,N;A(N)(F*1),N;E	S,S;AA	S,N;AF	ap;C	1(J),N;A	N,S;V(S)(F*1),S;K	S,S;Q	an;A	N,D;B	F,H;B	M,F;R	a3;ap:A	J,D;B	F,H;B	M,F;R	a3

TEXT ·Fn25019(SB),$80-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),S;A	96(D),L;A	S,U;t	L,S;I	S,$65536;AI	a0;P Hp16(SB);R	ad;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,l3+20(FP)
A	U,68a;B	32(D),S;C-16(U),L;A	L,56a;A	L,80(D);C	200(J),W;A(W)(S*1),Z;K	Z,Z;Q	a1
A	M,l2+16(FP)
A	W,64a;B D,(f);A J,8a;P ·gcasmFwdFn25020(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a8;K	D,D;Q	aa;B	32(G),S;A	64a,L;A(L)(S*1),L;K	L,L;Y	a2;B	G,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	68a,U;A	L,Z;A	56a,L;a1:A	Z,W;A(S)(W*1),W;T$16,W;l	W,S;E(S),S;B	64(D),W;k	W,S;AB	ac;B	56(D),W;AE$4,S;B(W)(S*1),c;B	8(W)(S*1),F;B	Ty11(SB),S;k	c,S;Q	ab;B(F),S;A	H,N;A	M,H;A	G,M;A	Z,G;r$-24;P	S;r$24
B	m+0(FP),S
I	40(S),$0;Q	a8;B	32(S),F;R	a3;a2:B	S,F;A$23,D;B	G,S;a3:
A	l0+8(FP),J
C	1075(J),H;V(F)(H*1),H;AA$6,H;AF	a4;B	S,G;R	aa;a4:C	2064(J),H;A(H)(F*1),H;K	H,H;Y	a6;T$4,H;A(H)(F*1),H;K	H,H;AC	a5;B	S,G;R	aa;a5:B	·_consts+1032(SB),H;A(F)(H*1),H;K	H,H;AC	a7;B	S,G;R	aa;a6:B	·_consts+1032(SB),H;A(F)(H*1),H;K	H,H;AC	a7;B	S,G;R	aa;a7:A	D,60a;A	68a,H;C-8(H),N;A	D,(F)(N*1);T$-12,H
A	l3+20(FP),N
A	N,(F)(H*1);A	56a,M;A	M,H
A	l1+12(FP),N
A	N,(F)(H*1);B	S,D;A$9103986,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn24496(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:X	D,D
A D,r0+24(FP)
d
a9:B	F,G;A	60a,D;aa:A	68a,F;A	F,80(G)
A D,r0+24(FP)
d
ab:B	c,D;B	S,J;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:R	ad

TEXT ·Fn25120(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
C	1952(J),G;l	32(D),G;A(G),J;A	J,44a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),G
A	l1+12(FP),F
T$458,F;y$4,(G)(F*1);I	D,$14;AF	a0;A	44a,F;C(D)(F*1),J;C-14(J),J;A	J,J;C(D)(F*1),H;C-8(H),H;A	H,H;B$7308846750954908987,M;XORQ(G)(J*1),M;B$7595711593744459118,N;XORQ(G)(H*1),N;ORQ	M,N;Al	N,N;Q	a1
A	l0+8(FP),F
T$2164,F;AD$8192,(G)(F*1);y$0,(G)(J*1);X	D,D
A D,r0+16(FP)
d
a0:I	D,$11;AF	a2;A	44a,F;a1:C(D)(F*1),J;C-11(J),J;A	J,J;C(D)(F*1),F;C-8(F),F;A	F,F;B$7165013037855763771,H;XORQ(G)(J*1),H;B$8387237851464295780,M;XORQ(G)(F*1),M;ORQ	H,M;Al	M,M;Q	a2
A	l0+8(FP),F
T$2164,F;j$-8193,(G)(F*1);y$0,(G)(J*1);a2:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn25182(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),H;l	·_consts+992(SB),H;E(H),H;B	64(D),M;k	M,H;AB	a4;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;k	N,H;Q	a3
B	D,m+0(FP)
A	J,l0+8(FP)
B(F),H;A$1,J;A$2384,G;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;Q	a0;K	D,D;Y	a2;A	D,52a;B	32(H),F;C	1568(D),N;B$-1,(F)(N*1);A	D,N;B$-1059136595,(F)(N*1);C	80(D),N;B$-1,(F)(N*1);C	88(D),N;A$-1,(F)(N*1);C	1564(D),N;V(N)(F*1),S;AD$1,S;y	R9B,(F)(N*1);C	96(D),N;C	116(D),S;A$0,(F)(S*1);C	108(D),S;A$16452,(F)(S*1);C	104(D),S;A$16149,(F)(S*1);C	100(D),S;A$16148,(F)(S*1);A	N,N;A$0,(F)(N*1);C	112(D),N;A$23,(F)(N*1);C	804(D),N;A	N,48a;C	864(D),S;A$0,(F)(S*1);C	856(D),S;B$0,(F)(S*1);C	848(D),S;B$0,(F)(S*1);C	840(D),S;B$0,(F)(S*1);C	832(D),S;B$0,(F)(S*1);C	824(D),S;B$0,(F)(S*1);C	816(D),S;B$0,(F)(S*1);C	866(D),S;y$3,(F)(S*1);C	812(D),S;C	856(D),L;A	L,(F)(S*1);C	808(D),S;C	848(D),L;A	L,(F)(S*1);A	N,N;C	816(D),S;A	S,(F)(N*1);C	1600(D),N;C	1612(D),S;A$102400,(F)(S*1);C	1608(D),S;A$0,(F)(S*1);A	N,N;B$0,(F)(N*1);C	1960(D),N;C	1968(D),S;A$0,(F)(S*1);A	N,N;B$0,(F)(N*1);C	1972(D),N;C	1980(D),S;A$0,(F)(S*1);A	N,N;B$0,(F)(N*1);C	120(D),J;B	H,D;X	G,G;A$160,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB)
B	m+0(FP),D
A	52a,J;B D,(f);A J,8a;P ·gcasmFwdFn24530(SB)
B	m+0(FP),D
I	40(D),$0;Y	a1;a0:X	D,D
A D,r0+16(FP)
d
a1:B	32(D),F;A	52a,J;C	1996(J),H;C	2004(J),M;A$0,(F)(M*1);C	2008(J),M;A$0,(F)(M*1);A	H,H;B$0,(F)(H*1);T$2068,J;A$131072,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25391(SB)
B	m+0(FP),D
B	32(D),F;A	52a,H;C	2084(H),M;A$0,(F)(M*1);C	2088(H),M;V(M)(F*1),N;j$254,N;y	R8B,(F)(M*1);B	·_consts+1040(SB),M;A(M)(F*1),M;C	296(H),N;A	M,(F)(N*1);B	·_consts+1048(SB),M;A(M)(F*1),M;C	292(H),N;A	M,(F)(N*1);B	·_consts+584(SB),M;A(M)(F*1),M;T$280,H;A	M,(F)(H*1);A	48a,J;B D,(f);A J,8a;P ·gcasmFwdFn25162(SB)
B	m+0(FP),D
B	32(D),F;A	52a,J;C	348(J),H;A$16193,(F)(H*1);C	336(J),H;A$16413,(F)(H*1);C	448(J),H;B$-1,(F)(H*1);C	400(J),H;A$0,(F)(H*1);C	1067(J),H;y$0,(F)(H*1);C	1044(J),H;Ac$30,(F)(H*1);C	328(J),H;B$-1,(F)(H*1);C	1061(J),H;y$1,(F)(H*1);C	1058(J),H;y$1,(F)(H*1);C	728(J),H;B$60000,(F)(H*1);C	720(J),H;A$86400,(F)(H*1);C	304(J),H;A$1,(F)(H*1);C	1072(J),H;A	H,60a;A(H)(F*1),M;j$-1966097,M;AD$1441792,M;A	M,(F)(H*1);T$520,J;B D,(f);A J,8a;P ·gcasmFwdFn25340(SB);A	52a,J;T$616,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn25340(SB)
B	m+0(FP),D
B	32(D),F;A	52a,J;C	308(J),H;A$1,(F)(H*1);C	716(J),H;A$83886080,(F)(H*1);C	920(J),H;B$15,(F)(H*1);C	912(J),H;B$-1,(F)(H*1);C	900(J),H;A$420,(F)(H*1);C	796(J),H;B$2121713844223,M;B	M,(F)(H*1);C	1076(J),H;A	H,56a;AD$1572864,(F)(H*1);A$32,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25060(SB)
B	m+0(FP),D
A	52a,J;A$250,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25060(SB)
B	m+0(FP),F
B	32(F),F;A	52a,H;C	940(H),M;A$0,(F)(M*1);C	932(H),M;B$0,(F)(M*1);C	1046(H),M;Ac$1000,(F)(M*1);C	1032(H),M;A$9,(F)(M*1);C	1024(H),M;B$257698037820,N;B	N,(F)(M*1);C	1070(H),M;y$16,(F)(M*1);C	736(H),M;B$281474976727040,N;B	N,(F)(M*1);C	1000(H),M;B$60000,(F)(M*1);C	968(H),M;B$200,(F)(M*1);C	1068(H),M;y$0,(F)(M*1);C	440(H),M;B$86400000,(F)(M*1);C	432(H),M;B$118000,(F)(M*1);C	1036(H),M;B$5,(F)(M*1);A	56a,M;A(M)(F*1),N;j$-29361925,N;AD$1028,N;A	N,(F)(M*1);A	60a,M;A(M)(F*1),N;j$-2098241,N;AD$64,N;A	N,(F)(M*1)
A	l0+8(FP),M
A	M,M;A	H,(F)(M*1);X	D,D
A D,r0+16(FP)
d
a2:A$27,D
A D,r0+16(FP)
d
a3:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a4:P	Tbnd(SB);AT	D,D

TEXT ·Fn25350(SB),$48-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),H;A	G,M;A$0,(H)(M*1);B	·_consts+992(SB),N;l	N,H;E(H),H;B	64(D),N;k	N,H;AB	ac;B	56(D),N;AE$4,H;B(H)(N*1),S;B	8(H)(N*1),F;B	Ty0(SB),H;k	S,H;Q	ab
B	D,m+0(FP)
A	J,l0+8(FP)
B	M,32a;B(F),H;A$112,G;P	H
B	m+0(FP),H
I	40(H),$0;Q	a1;K	D,D;Y	a2;B	32(H),M;l	·_consts+992(SB),M;E(M),M;B	64(H),N;k	N,M;AB	aa;B	56(H),N;AE$4,M;B(M)(N*1),S;B	8(M)(N*1),F;B	Ty0(SB),J;k	S,J;Q	a9;A	D,28a;B(F),M;B	H,D;A$1,J;A$52,G;P	M
B	m+0(FP),H
I	40(H),$0;Q	a1;B	32(H),M;K	D,D;Y	a0;A	D,G;A$922961,(M)(G*1);C	8(D),G
A	l0+8(FP),F
A	F,(M)(G*1);C	12(D),J;B$4295053696,N;B	N,(M)(J*1);C	4(D),J;A	28a,N;A	N,(M)(J*1);K	F,F;Y	a6;A$100,F;X	N,N;R	a8;a0:B	·_consts+1056(SB),N;l	N,M;E(M),M;B	64(H),N;k	N,M;AB	a5;B	56(H),N;AE$4,M;B(M)(N*1),D;B	8(M)(N*1),F;B	Ty8(SB),J;k	D,J;Q	a4;B(F),G;B	H,D;A	28a,J;P	G
B	m+0(FP),G
I	40(G),$0;Q	a1;A$27,D
A D,r0+16(FP)
d
a1:X	D,D
A D,r0+16(FP)
d
a2:A$27,D;a3:
A D,r0+16(FP)
d
a4:B	Ty3(SB),G;P	Tsig(SB);a5:P	Tbnd(SB);a6:C	20(D),G;A	80(H),F;C-24(F),J;B$0,(M)(J*1);A	G,G;B$0,(M)(G*1);C-16(F),G;B$0,(M)(G*1);C	28(D),G;B$0,(M)(G*1);C-8(F),G;B$0,(M)(G*1);C	36(D),G;B$0,(M)(G*1);B	32a,G;A	D,(M)(G*1);X	D,D;R	a3;a7:T$112,F;a8:A(M)(J*1),S;C(F)(S*1),L;A	L,L;A$2,(M)(L*1);C(F)(S*1),L;C-88(L),L;C(F)(S*1),U;C-80(U),U;A	U,U;A$16532,(M)(U*1);C(F)(S*1),S;C-76(S),S;A	S,S;A$0,(M)(S*1);A	L,S;B$0,(M)(S*1);w	N;A(M)(G*1),S;I	S,N;AO	a7;R	a6;a9:B	S,D;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	S,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);AT	D,D

TEXT ·Fn25384(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);K	J,J;Y	a6;C	16(G),S;A(S)(N*1),S;I	M,S;Y	a6;C	1075(J),L;V(N)(L*1),L;AA$6,L;z	a6;C	2064(J),L;A(L)(N*1),L;K	L,L;Y	a0;T$4,L;A(L)(N*1),L;K	L,L;AP	a6;B	·_consts+1064(SB),L;A(N)(L*1),L;K	L,L;AC	a1;R	a6;a0:B	·_consts+1064(SB),L;A(N)(L*1),L;K	L,L;AP	a6;a1:I	S,$59;AO	a2;B	·_consts+1072(SB),L;C(L)(S*4),S;A	S,S;A(S)(N*1),S;R	a3;a2:A$9844351,S;a3:
A	G,l1+12(FP)
A	M,l2+16(FP)
I	M,$59;AO	a4;B	·_consts+1072(SB),L;C(L)(M*4),L;A	L,L;A(L)(N*1),L;R	a5;a4:A$9844351,L;a5:
B	D,m+0(FP)
A	F,52a;T$-12,F;A	L,(N)(F*1);A	H,F;A	S,(N)(F*1);A$9158798,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn24501(SB)
B	m+0(FP),F
I	40(F),$0;Q	a7;B	32(F),N;B	F,D
A	l1+12(FP),G
A	52a,F
A	l2+16(FP),M
a6:T$16,G;A	M,(N)(G*1);A	F,80(D)
d
a7:
d

TEXT ·Fn25408(SB),$96-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);K	M,M;Q	a0;X	J,J;R	ab;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	F,56a;A	H,68a;B	·_consts+304(SB),F;A	G,G;B	G,72a;A(N)(F*1),F;A	F,60a;y$0,(N)(G*1);B D,(f);A J,8a;P ·gcasmFwdFn37789(SB);E 16a,D;A	D,64a;A	D,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;B	F,80a
A	l2+16(FP),M
I	D,M;AF	a2;I	M,$1;Y	a1;AH	M;B	G,D
A	l1+12(FP),J
A	64a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),G
B	80a,F
A	l2+16(FP),M
a1:
A	l1+12(FP),J
C(M)(J*1),N;C-1(N),N;A	N,N;y$0,(F)(N*1);A$68,D;R	a3;a2:C	1(D),M;B	G,D
A	l1+12(FP),J
A	64a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),G
B	80a,F
A	l1+12(FP),J
A	l2+16(FP),M
X	D,D;a3:I	M,$36;AF	a4;K	D,D;Y	a4;B	72a,N;V(F)(N*1),N;K	N,N;Q	a4;A	68a,H;A	H,N
A	l0+8(FP),S
A	S,(F)(N*1);B	G,D;A	M,G;A$9097492,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn24725(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	ac;B	D,G
A	l1+12(FP),J
a4:B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;C	1(D),M
B	m+0(FP),D
A	l1+12(FP),J
A$10,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37984(SB);E 24a,D;K	D,D;Q	a5
B	m+0(FP),D
A	l1+12(FP),J
R	a7;a5:
A	l1+12(FP),J
A	D,G;t	J,D;I	D,$2;AI	a6
B	m+0(FP),D
R	a7;a6:
B	m+0(FP),D
B	32(D),F;A	G,G;y$0,(F)(G*1);a7:B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;C	1(D),M
B	m+0(FP),D
A	l1+12(FP),J
A$13,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37984(SB);E 24a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Q	a8
A	l1+12(FP),J
R	a9;a8:
A	l1+12(FP),J
A	D,H;t	J,D;K	D,D;AP	a9;A	H,H;y$0,(F)(H*1);a9:B	·_consts+304(SB),H;A(F)(H*1),M;A	60a,N;I	M,N;Q	aa;B	G,D;A	56a,F;R	ab;aa:A	N,(F)(H*1);B	G,D;A	56a,F;ab:A	F,80(D);A	J,D
A D,r0+24(FP)
d
ac:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn25435(SB),$0-28
O
B m+0(FP),D
E l0+8(FP),J
B l1+16(FP),G
B	32(D),F;C	24(J),H;A(H)(F*1),H;K	H,H;Y	a0;C	4(J),H;A(H)(F*1),H;C	16(J),M;B(F)(M*1),M;XORQ	G,M;B	M,N;AW$33,M;XORQ	M,N;B$-49064778989728563,M;AM	N,M;B	M,N;AW$33,M;XORQ	M,N;B$-4265267296055464877,M;AM	N,M;C	28(J),N;A(N)(F*1),N;B	M,S;AW$33,M;XORQ	M,S;C-64(N),M;AS	M;A	M,M;B	G,D;B	M,G;AW	G,S;C(H)(S*4),M;A	M,M;A(M)(F*1),M;K	M,M;Y	a0;A	J,M;A(M)(F*1),M;A$1,G;R	a2;a0:X	D,D
A D,r0+24(FP)
d
a1:A	L,G;a2:C(M)(S*8),L;A	L,L;B(F)(L*1),L;k	L,D;Y	a3;C	1(G),L;w	S;E	N,G;A$-1,U;u	G,U;E	U,U;NOTQ	U;j	U,S;C(H)(S*4),U;A	U,U;A(U)(F*1),U;I	U,L;z	a1;R	a0;a3:C	8(J),G;A(G)(F*1),G;C(G)(S*4),G;A	G,G;A(G)(F*1),D
A D,r0+24(FP)
d

TEXT ·Fn25605(SB),$88-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	F,60a;T$-96,F;A	F,80(D);X	J,J;A$9324027,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18468(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Q	a0;X	D,D;R	a5;a0:A	D,64a;A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn18458(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a4;B	32(G),F
A	l0+8(FP),H
A	H,H;B	H,72a;A	D,(F)(H*1);B	G,D;A	64a,J;B D,(f);A J,8a;P ·gcasmFwdFn18470(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;B	72a,N;A(F)(N*1),S;K	S,S;Q	a1;B	D,F;X	D,D;R	a5;a1:A	60a,H;C-64(H),S;C-48(H),L;A$-1,(F)(L*1);C-52(H),L
A	l2+16(FP),U
A	U,(F)(L*1);C-56(H),L
A	l1+12(FP),U
A	U,(F)(L*1);C-60(H),L;A$5,(F)(L*1);A	S,L;A$8418371,(F)(L*1)
A	l3+20(FP),J
K	J,J;Q	a2;X	G,G;R	a3;a2:A	S,68a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l3+20(FP),J
A	60a,H;B	72a,N;A	68a,S;A	D,G
B	m+0(FP),D
a3:C-84(H),L;C-72(H),U;C-80(H),W;C-68(H),Z;A$-1,(F)(Z*1);A	G,(F)(U*1);C-28(H),U;C-76(H),c;A	J,(F)(c*1);A$4,(F)(W*1);C-36(H),W;C-84(H),G;C-44(H),J;A	L,L;A$8464842,(F)(L*1);A(F)(Z*1),M;A	M,(F)(U*1);B(F)(c*1),U;B	U,(F)(W*1);B(G)(F*1),U;B	U,(F)(J*1);A$0,(F)(Z*1);B$0,(F)(c*1);B$0,(F)(L*1);A(F)(Z*1),L;C-8(H),U;A	L,(F)(U*1);B(F)(c*1),L;C-16(H),U;B	L,(F)(U*1);B(G)(F*1),L;C-24(H),U;B	L,(F)(U*1);A(F)(N*1),J;X	G,G;A	G,M;A	S,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18462(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:A	60a,G;A	G,80(F)
A D,r0+24(FP)
d

TEXT ·Fn25679(SB),$72-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AQ	AL,(D);K	J,J;Y	a2;K	M,M;Y	a2;C-1(H),F;I	G,F;AB	a2;B	32(D),N;K	H,H;Y	a1;A	J,S;V(S)(N*1),S;K	S,S;Y	a0;C	1(J),L;A	M,U;A	F,W;R	al;a0:A	M,S;X	L,L;R	aj;a1:X	S,S;R	a3;a2:X	D,D
A D,r0+24(FP)
d
a3:
A	M,l2+16(FP)
A	H,l3+20(FP)
A	F,60a;K	S,S;Q	a4;I	H,G;Y	a6;C(H)(J*1),S;A	S,S;V(S)(N*1),N;I	N,$44;Y	a5;a4:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	G,M;A$44,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D;K	D,D;Y	a2
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),N
A	l1+12(FP),S
C(S)(N*1),M;A	M,56a;R	a8;a5:A	J,D
A D,r0+24(FP)
d
a6:A	J,D
A D,r0+24(FP)
d
a7:
B	m+0(FP),F
B	32(F),H;A	56a,M
A	l0+8(FP),N
A	l1+12(FP),S
a8:I	D,M;Y	a2;A	M,L;t	D,L;I	S,L;AF	a2
A	l3+20(FP),U
I	U,L;z	a2;C	1(D),J;K	U,U;Y	aa;A	J,W;V(H)(W*1),W;K	W,W;Y	a9;C	2(D),Z
A	l2+16(FP),c
A	60a,G;R	ah;a9:X	G,G
A	l2+16(FP),W
R	af;aa:X	G,G;ab:K	G,G;Q	ac;A	U,W;t	N,U;C(D)(U*1),U;C	1(U),U;I	S,U;Y	ae;C(D)(W*1),U;C	1(U),U;A	U,U;V(H)(U*1),H;I	H,$44;Y	ad;ac:C-1(L),M;B	F,D;A$44,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D;K	D,D;Q	a7;R	a2;ad:A	J,D
A D,r0+24(FP)
d
ae:A	J,D
A D,r0+24(FP)
d
af:A	W,W;V(H)(W*1),W;t	W,G;R	ab;ag:w	Z;AH	G;A	56a,M;ah:A	c,M;V(H)(M*1),M;I	W,M;Q	ai;K	M,M;Y	ai;K	G,G;Y	ai;A	Z,W;V(H)(W*1),W;w	c;K	W,W;Q	ag;X	W,W;ai:A	56a,M;A	W,G;A	c,W;R	af;aj:A	M,U;V(U)(N*1),U;t	U,L;A	S,M;A	L,S;R	a3;ak:w	L;AH	F;A	Z,M;al:A	M,Z;V(Z)(N*1),Z;I	S,Z;Q	ao;K	Z,Z;Y	an;K	F,F;Y	am;A	L,S;V(S)(N*1),S;C	1(M),Z;K	S,S;Q	ak;X	S,S;R	ap;am:A	M,Z;R	ap;an:A	M,Z;R	ap;ao:A	M,Z;ap:A	W,F;A	S,L;A	Z,M;A	U,S;R	aj

TEXT ·Fn25852(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),D;C	4(J),F;A(D)(F*1),F;K	F,F;Y	a0;A	F,J;j$3,F;I	J,$4;AF	a2;j$-4,J;R	a4;a0:
d
a1:AH	F;w	G;w	M;a2:A	M,J;V(J)(D*1),J;A	G,H;V(H)(D*1),N;T	N,J;y	BL,(D)(H*1);I	F,$1;Q	a1;R	a0;a3:T$-4,J;A	H,M;a4:A	M,H;V(H)(D*1),H;A	G,N;V(N)(D*1),S;T	S,H;y	SIB,(D)(N*1);C	1(G),H;C	1(M),N;A	N,N;V(N)(D*1),N;A	H,H;V(H)(D*1),S;T	S,N;y	R8B,(D)(H*1);C	2(G),H;C	2(M),N;A	N,N;V(N)(D*1),N;A	H,H;V(H)(D*1),S;T	S,N;y	R8B,(D)(H*1);C	3(G),H;C	3(M),N;A	N,N;V(N)(D*1),N;A	H,H;V(H)(D*1),S;T	S,N;y	R8B,(D)(H*1);C	4(M),H;T$4,G;I	J,$4;Q	a3;K	F,F;Y	a0;A	H,M;R	a2

TEXT ·Fn25866(SB),$80-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,60a;C-16(F),H;A	H,80(D);K	J,J;Y	a2;C-8(F),G;A	G,68a;A$8,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25836(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F
A	l0+8(FP),J
C	220(J),H;C	391(J),N;V(F)(N*1),N;A(H)(F*1),H;AA$5,N;z	a0;j$768,H;I	H,$768;AR	SIB;V	SIB,H;R	a1;a0:AA$11,H;SETCC	R8B;V	R8B,H;a1:K	H,H;Y	a2;C	416(J),H;A	H,64a;A(H)(F*1),J;A	68a,G;A$8,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn14991(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;A	64a,N;A	D,(H)(N*1);B	F,D
A	l0+8(FP),J
a2:X	G,G;A	G,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25846(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Q	a7;B	32(F),H;A	60a,M;C-8(M),N;A(N)(H*1),N;C-4(M),S;A(S)(H*1),S;A	N,L;Ag$16,N;X	L,N;j$-16711936,N;q$8,N;Ag$24,L;A	S,U;Ag$16,S;X	U,S;j$-16711936,S;q$8,S;Ag$24,U;X	N,L;X	S,U
A	l0+8(FP),J
K	J,J;Y	a6
A	l1+12(FP),N
K	N,N;Y	a6;A	U,S;AD	L,U;K	U,U;Aa	a3;C	60(N),G;A	S,(H)(G*1);C	56(N),G;A	L,(H)(G*1);C	8(N),G;AD$262144,(H)(G*1);R	a6;a3:B	F,D;A$8501072,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25817(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:A	60a,M;a6:A$3,D;R	a8;a7:A	60a,M;X	D,D;a8:A	M,80(F)
A D,r0+24(FP)
d

TEXT ·Fn25938(SB),$112-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;C	156(J),S;A(S)(F*1),F;I	F,$153391688;AO	a8
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	S,76a;A	F,56a;Ak$28,F,J;A	J,72a;T$28,J;B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D;K	D,D;Y	a7;A	D,48a
B	m+0(FP),F
B	32(F),H;A	76a,N;A(N)(H*1),S;K	S,S;Y	a0;Ak$28,S,M;K	M,M;Y	a0;B	H,96a
A	l0+8(FP),N
T$152,N;A(N)(H*1),G;A	D,J;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),F
B	96a,H;a0:A	56a,G;w	G;A	G,52a
A	l0+8(FP),G
T$152,G;A	G,68a;A(G)(H*1),J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	76a,F;A	52a,H;A	H,(G)(F*1);A	68a,F;A	48a,H;A	H,(G)(F*1);A	72a,F;C(H)(F*1),M;C(F)(H*1),N;C	24(N),N;A	N,N;A$0,(G)(N*1);C(H)(F*1),S;C	16(S),S;A	S,S;B$0,(G)(S*1);C(H)(F*1),S;C	8(S),S;A	S,S;B$0,(G)(S*1)
A	l1+12(FP),S
A	S,S;A	M,M;B$0,(G)(M*1);A(S)(G*1),S;A	S,(G)(M*1)
A	l2+16(FP),M
A	M,S;B(S)(G*1),S;C(H)(F*1),L;C	4(L),L;A	L,L;B	S,(G)(L*1);T$8,M;B(M)(G*1),M;C(H)(F*1),S;C	12(S),S;A	S,S;B	M,(G)(S*1);C(H)(F*1),F;C	20(F),F
A	l4+24(FP),J
K	J,J;Y	a5;A(G)(N*1),H;I	H,J;Q	a1;A	F,F;A(G)(F*1),F;R	a4;a1:B	N,88a;A	F,64a;B D,(f);A J,8a;P ·gcasmFwdFn25953(SB);E 16a,D;K	D,D;Q	a2;A$26,D;R	a6;a2:A	D,60a
B	m+0(FP),F
B	32(F),H;B	88a,N;A(H)(N*1),S;K	S,S;Y	a3;B	H,96a;A	64a,N;A	N,N;A(H)(N*1),G
A	l4+24(FP),M
I	M,S;A	M,H;Ah	S,H;A	D,J;A	H,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),F
B	96a,H;a3:A	64a,G;A	G,G;B	G,80a;A(G)(H*1),J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	88a,F
A	l4+24(FP),M
A	M,(G)(F*1);B	80a,F;A	60a,H;A	H,(G)(F*1);A	M,J;A	H,F;a4:
A	l3+20(FP),G
A	J,M;A	F,J;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);X	D,D;R	a6;a5:A	F,F;B	F,88a;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;B	88a,F;B$0,(G)(F*1);X	D,D;a6:
A D,r0+32(FP)
d
a7:A$26,D
A D,r0+32(FP)
d
a8:A$24,D
A D,r0+32(FP)
d

TEXT ·Fn25977(SB),$80-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	J,F;A(F)(G*1),H;K	H,H;Y	a0;B	F,64a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	64a,F
A	l0+8(FP),J
a0:C	8(J),H;B$0,(G)(H*1);B$0,(G)(F*1);C	24(J),F;A	F,60a;A(G)(F*1),H;C	16(J),M;K	H,H;Y	a1;A	M,52a;X	H,H;R	a7;a1:A	M,H;A(G)(H*1),M;K	M,M;Y	a2;B	H,64a;A	M,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	60a,F
A	l0+8(FP),J
B	64a,H;a2:B$0,(G)(F*1);B$0,(G)(H*1);C	32(J),F;A	F,F;A(G)(F*1),H;K	H,H;Y	a3;B	F,64a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	64a,F
A	l0+8(FP),J
a3:C	40(J),H;B$0,(G)(H*1);B$0,(G)(F*1);C	48(J),F;A	F,F;A(G)(F*1),H;K	H,H;Y	a4;B	F,64a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	64a,F
A	l0+8(FP),J
a4:C	56(J),H;B$0,(G)(H*1);B$0,(G)(F*1);C	64(J),F;A	F,F;A(G)(F*1),H;K	H,H;Y	a5;B	F,64a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	64a,F
A	l0+8(FP),J
a5:C	72(J),H;B$0,(G)(H*1);B$0,(G)(F*1);C	80(J),F;A	F,F;A(G)(F*1),H;K	H,H;Y	a6;B	F,64a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	64a,F
A	l0+8(FP),J
a6:C	88(J),H;B$0,(G)(H*1);B$0,(G)(F*1);B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
d
a7:A	H,44a;A	M,N;C(H)(H*4),S;u$2,S;T(G)(N*1),S;C	12(S),N;A	N,56a;A(G)(N*1),L;T$4,S;K	L,L;Y	a8;A	S,48a;A$24,U;X	W,W;R	ab;a8:A	S,S;A(G)(S*1),L;K	L,L;Y	a9;B	S,64a;A	L,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	60a,F
A	l0+8(FP),J
A	44a,H;A	52a,M;A	56a,N;B	64a,S;a9:B$0,(G)(N*1);B$0,(G)(S*1);w	H;A(G)(F*1),N;I	N,H;AO	a7;R	a1;aa:T$72,U;ab:A	S,Z;A(G)(Z*1),Z;C(U)(Z*1),c;C-20(c),c;A	c,c;A(G)(c*1),c;T	U,Z;K	c,c;Y	ac;A	W,36a;A	U,40a;A	Z,F;B	F,64a;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	64a,F;B$0,(G)(F*1);A	56a,F;A(F)(G*1),L;A	60a,F
A	l0+8(FP),J
A	44a,H;A	52a,M;A	56a,N;A	48a,S;A	40a,U;A	36a,W;ac:w	W;I	L,W;AO	aa;R	a8

TEXT ·Fn25980(SB),$80-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),M;A	M,60a;C-48(M),N;A	N,80(D);C-24(M),N;A	G,(F)(N*1);C-28(M),N;A	J,(F)(N*1);C-4(M),N;A$9159039,(F)(N*1);C-8(M),N;A	H,(F)(N*1);C-16(M),H;B$0,(F)(H*1);C-28(M),H;C-20(M),J;A	J,68a;A	J,M;A	H,(F)(M*1);X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn26013(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a0;X	G,G;R	a9;a0:A	60a,G;T$-32,G;B	F,D;A	68a,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn26004(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a1;X	G,G;R	a9;a1:B	32(F),H;A	60a,N;C-32(N),S;A(H)(S*1),H;K	H,H;Y	a2;B	F,D
A	l3+20(FP),J
A$8698207,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn25952(SB)
B	m+0(FP),F
I	40(F),$0;Q	a7;X	G,G;R	a9;a2:B	F,D;A	68a,J
A	l2+16(FP),G
A$4,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn26001(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a3;X	G,G;R	a9;a3:A	60a,G;T$-36,G;A	G,64a;B	F,D;A	68a,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn26004(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a4;X	G,G;R	a9;a4:B	F,D;A	68a,J;A	64a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn26004(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a5;X	G,G;R	a9;a5:B	F,D;A	68a,J;A	64a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn26004(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a6;X	G,G;R	a9;a6:B	F,D;A	68a,J;X	G,G;A	G,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn26009(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a8;a7:X	D,D
A D,r0+24(FP)
d
a8:K	D,D;AR	CL;V	CL,G;a9:A	60a,J;A	J,80(F);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn26050(SB),$144-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),S;C-16(S),F;B	32(D),L;A	F,80(D);K	N,N;Y	a0;C	16(N),F;C	20(N),U;B$0,(L)(U*1);A	F,F;C	28(N),U;A	U,(L)(F*1);a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	S,96a;T$-4,S;A$8651376,G;X	M,M;A$-1,H;A	M,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;P ·gcasmFwdFn26018(SB);E 32a,D;K	D,D;Q	al
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),H
C	4(H),N;A	N,116a;A(N)(F*1),S;A	S,L;An	S;I	S,$4;z	a1;A$26,G;R	a5;a1:C	4(L),S;A	H,U;A(U)(F*1),J;C	4(J),W;A(W)(F*1),W;I	W,S;z	a4;A	S,W;j$1048575,S;C-1048576(S),Z;AS	Z;K	S,S;A$0,S;s	Z,S;A	S,Z;An	S;I	S,W;z	a2;A$26,G;R	a5;a2:B	U,120a;C(Z)(L*1),G;C	4(G),G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25954(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a3;A	116a,N;A	D,G;B	H,F
B	m+0(FP),D
A	l0+8(FP),H
R	a5;a3:B	120a,N;A(N)(H*1),J;A	116a,N;A(N)(H*1),S;B	F,D;B	H,F;A	S,L;a4:B	F,128a;A	J,H;T(F)(H*1),L;A	L,J;A$8426646,G;A$4,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	116a,F;B	128a,H;T$4,(H)(F*1)
B	m+0(FP),D
A	l0+8(FP),H
A	F,N;X	G,G;B	128a,F;a5:K	G,G;Q	am
A	l2+16(FP),S
C	76(S),L;A(F)(N*1),U;n(F)(L*1),J;I	U,$-3;AB	a6;A$26,G;R	aa;a6:C	2(U),L;A	H,W;B	W,120a;A(F)(W*1),Z;C	4(Z),c;A(F)(c*1),c;I	c,L;z	a9;A	L,c;j$1048575,L;C-1048576(L),G;AS	G;K	L,L;A$0,L;s	G,L;A	L,G;An	L;I	L,c;z	a7;A$26,G;R	aa;a7:A	J,112a;C(U)(G*1),G;C	2(G),G;A	Z,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25954(SB);E 16a,D;K	D,D;Y	a8
B	m+0(FP),H
B	32(H),F
A	l0+8(FP),H
A	116a,N
A	l2+16(FP),S
A	D,G
B	m+0(FP),D
R	aa;a8:
B	m+0(FP),D
A	112a,J;a9:B D,(f);A J,8a;P ·gcasmFwdFn2321(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;B	120a,H;A(H)(F*1),H;A(H)(F*1),H;A	116a,M;T(F)(M*1),H;A	H,H;Ac	D,(F)(H*1);T$2,(F)(M*1);B	G,D
A	l0+8(FP),H
A	M,N
A	l2+16(FP),S
X	G,G;aa:K	G,G;Q	am;C	78(S),L;A(F)(N*1),U;n(F)(L*1),J;I	U,$-3;AB	ab;A$26,G;R	af;ab:C	2(U),L;A	H,W;B	W,120a;A(F)(W*1),Z;C	4(Z),c;A(F)(c*1),c;I	c,L;z	ae;A	L,c;j$1048575,L;C-1048576(L),G;AS	G;K	L,L;A$0,L;s	G,L;A	L,G;An	L;I	L,c;z	ac;A$26,G;R	af;ac:A	J,112a;C(U)(G*1),G;C	2(G),G;A	Z,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25954(SB);E 16a,D;K	D,D;Y	ad
B	m+0(FP),H
B	32(H),F
A	l0+8(FP),H
A	116a,N
A	l2+16(FP),S
A	D,G
B	m+0(FP),D
R	af;ad:
B	m+0(FP),D
A	112a,J;ae:B D,(f);A J,8a;P ·gcasmFwdFn2321(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;B	120a,H;A(H)(F*1),H;A(H)(F*1),H;A	116a,M;T(F)(M*1),H;A	H,H;Ac	D,(F)(H*1);T$2,(F)(M*1);B	G,D
A	l0+8(FP),H
A	M,N
A	l2+16(FP),S
X	G,G;af:K	G,G;Q	am;C	80(S),L;A(F)(N*1),U;n(F)(L*1),J;I	U,$-3;AB	ag;A$26,G;R	ak;ag:C	2(U),L;A	H,W;B	W,120a;A(F)(W*1),Z;C	4(Z),c;A(F)(c*1),c;I	c,L;z	aj;A	L,c;j$1048575,L;C-1048576(L),G;AS	G;K	L,L;A$0,L;s	G,L;A	L,G;An	L;I	L,c;z	ah;A$26,G;R	ak;ah:A	J,112a;C(U)(G*1),G;C	2(G),G;A	Z,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25954(SB);E 16a,D;K	D,D;Y	ai
B	m+0(FP),H
B	32(H),F
A	l0+8(FP),H
A	116a,N
A	l2+16(FP),S
A	D,G
B	m+0(FP),D
R	ak;ai:
B	m+0(FP),D
A	112a,J;aj:B D,(f);A J,8a;P ·gcasmFwdFn2321(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;B	120a,H;A(H)(F*1),H;A(H)(F*1),H;A	116a,M;T(F)(M*1),H;A	H,H;Ac	D,(F)(H*1);T$2,(F)(M*1);B	G,D
A	l0+8(FP),H
A	M,N
A	l2+16(FP),S
X	G,G;ak:K	G,G;Q	am;T$16,S;A(F)(S*1),S;C	8(H),L;A	L,108a;A(F)(L*1),U;I	S,$1;AY	R9B;V	R9B,S;A	S,88a;A$1,G;R	ao;al:A	D,G
B	m+0(FP),D
am:A	96a,F;A	F,80(D);A	G,D
A D,r0+32(FP)
d
an:A	c,S;A	H,U;A	J,G;A	M,H;ao:A(F)(N*1),W;K	U,U;Q	aq;I	W,$-1;Y	au;A	H,U;A(F)(U*1),J;C	4(J),Z;A(F)(Z*1),Z;I	Z,W;AO	ap;C	1(W),Z;j$1048575,Z;C-1048576(Z),c;AS	c;K	Z,Z;A$0,Z;s	c,Z;A	Z,c;An	Z;I	W,Z;z	at;B	U,120a;A	G,80a;C(W)(c*1),G;C	1(G),G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25954(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Q	as;A	116a,N;A(N)(H*1),W;B	120a,S;A(S)(H*1),J;B	F,D;A	80a,G;A	88a,S;A	108a,L;B	H,F
A	l0+8(FP),H
ap:A	J,Z;T(F)(Z*1),W;A	W,Z;y$0,(F)(Z*1);A(F)(N*1),W;w	W;A	W,(F)(N*1);A(F)(L*1),U;aq:C-8(U),Z;AS	Z;A	H,c;I	G,Z;Az	G,Z;C(Z)(U*1),J;A	J,(F)(L*1);A(F)(c*1),c;T(F)(c*1),W;AH	W;t	Z,G;E	Z,c;A	G,J;B	c,G;A	H,M;A$-1,H;u	G,H;E	H,H;NOTQ	H;E	J,G;A	S,c;q	G,S;j	H,S;C(Z)(U*1),H;C-8(H),H;AS	H;E	H,G;u	G,S;E	S,H;A	W,S;V(F)(S*1),U;E	U,U;ORQ	H,U;y	R11B,(F)(S*1);A(F)(L*1),H;I	H,$8;Q	ar;A$0,(F)(L*1);X	H,H;ar:K	J,J;Q	an;R	av;as:A	116a,N;A	108a,L;A	D,G;B	H,F
B	m+0(FP),D
A	l0+8(FP),H
R	aw;at:A$26,G;R	aw;au:A$26,G;R	aw;av:A	M,H;X	G,G;aw:K	G,G;Q	am;A(F)(L*1),S;A$7,G;ax:A(F)(N*1),U;K	S,S;Q	az;I	U,$-1;Y	b3;A	H,S;A(F)(S*1),J;C	4(J),W;A(F)(W*1),W;I	W,U;AO	ay;C	1(U),W;j$1048575,W;C-1048576(W),Z;AS	Z;K	W,W;A$0,W;s	Z,W;A	W,Z;An	W;I	U,W;z	b2;B	S,120a;A	G,76a;C(U)(Z*1),G;C	1(G),G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn25954(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Q	b1;A	116a,N;A(N)(H*1),U;B	120a,S;A(S)(H*1),J;B	F,D;A	76a,G;A	108a,L;B	H,F
A	l0+8(FP),H
ay:A	J,W;T(F)(W*1),U;A	U,U;y$0,(F)(U*1);w(F)(N*1);A(F)(L*1),S;az:C-8(S),U;AS	U;I	G,U;Az	G,U;T	U,S;A	S,(F)(L*1);t	U,G;I	S,$8;Q	b0;A$0,(F)(L*1);X	S,S;b0:K	G,G;Q	ax;R	b4;b1:A	116a,N;A	D,G;B	H,F
B	m+0(FP),D
A	l0+8(FP),H
R	b5;b2:A$26,G;R	b5;b3:A$26,G;R	b5;b4:X	G,G;b5:K	G,G;Q	am;A	96a,S;C-4(S),L;A(F)(L*1),L;A(F)(N*1),J;t	L,J;I	J,$8;z	b6;A$29,G;R	b7;b6:A	L,92a;B D,(f);A J,8a;P ·gcasmFwdFn2322(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),H
A	H,H;A(H)(F*1),H;A(H)(F*1),H;A	92a,M;T	M,H;A	H,H;A	D,(F)(H*1);B	G,D;A	96a,S;X	G,G;b7:K	G,G;Q	am
A	l4+24(FP),J
K	J,J;Y	b8;C	20(J),H;C	8(J),N;A(F)(N*1),N;A(F)(H*1),M;A	M,72a;K	N,N;Y	b9;A	J,H;A(F)(H*1),H;R	bj;b8:X	G,G;R	am;b9:B D,(f);A J,8a;P ·gcasmFwdFn26029(SB);E 16a,D;K	D,D;Q	ba
B	m+0(FP),F
A$26,D;R	bg;ba:
B	m+0(FP),F
B	32(F),H
A	l4+24(FP),N
C	36(N),S;V(S)(H*1),L;I	L,$126;AB	bb;A$24,D;R	bg;bb:C	8(D),U;A	72a,M;A	M,(H)(U*1);w	L;A	D,U;B	U,120a;y	R10B,(H)(U*1);y	R10B,(H)(S*1)
A	l1+12(FP),J
C	4(J),S;A(S)(H*1),S;C	4(D),L;A	S,(H)(L*1);T$28,N;A(N)(H*1),G;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn26017(SB);E 24a,D;K	D,D;Y	bc
B	m+0(FP),G
R	bf;bc:
B	m+0(FP),D
B	32(D),G;B	120a,F;V(F)(G*1),G;bd:A	G,100a
A	l3+20(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn26029(SB);E 16a,D;K	D,D;Q	be
B	m+0(FP),F
A$26,D;R	bg;be:
B	m+0(FP),G
B	32(G),F;C	4(D),J;A$0,(F)(J*1);A	D,J;A	100a,H;y	SIB,(F)(J*1);X	D,D;bf:B	G,F;bg:K	D,D;Y	bh;A	D,G;B	F,D;R	am;bh:B	F,D;A	96a,S;R	b8;bi:AH	N;T$12,H;bj:C	8(H),L;A	L,L;A(F)(L*1),L;I	L,M;Q	bk;A	H,84a;A	N,104a
A	l1+12(FP),N
A	N,N;A(F)(N*1),N;A(F)(N*1),N;T$4,H;A	H,H;C	28(J),S;A(F)(S*1),G;T(F)(H*1),N;A	N,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	bl;B	F,D
A	l4+24(FP),J
A	72a,M;A	104a,N;A	96a,S;B	H,F;A	84a,H;bk:I	N,$1;Q	bi;R	b9;bl:A	84a,G;A	G,G;V(G)(H*1),G;K	G,G;Y	bm;B	F,D;R	bd;bm:A$29,D;R	bg

TEXT ·Fn26079(SB),$64-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;B	F,48a;T	J,G;A	G,36a;A	G,S;V(S)(F*1),L;A	J,U;V(U)(F*1),W;C(W)(W*2),W;C(L)(W*1),L;C	2(L),L;q$2,L;A	M,W;y	R10B,(F)(W*1);C(H)(M*1),L;A	L,32a;V(U)(F*1),U;V(S)(F*1),S;C(S)(S*2),S;C(U)(S*1),S;C	2(S),S;q$2,S;A	L,U;y	R9B,(F)(U*1);C-1(N),D;I	N,$3;Aa	a0;A	D,S;j$-2,S;q$1,S;K	S,S;Y	a0;A	D,44a;A	S,28a;C	1(M),U;X	W,W;R	a2;a0:A$2,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D;A	36a,G;T	D,G;A	G,G;B	48a,F;V(G)(F*1),H
A	l0+8(FP),M
T	D,M
A	l2+16(FP),N
A	l4+24(FP),S
C(S)(N*1),N;C-1(N),N;A	N,N;A	M,M;V(M)(F*1),L;C(L)(L*2),L;C(H)(L*1),H;C	2(H),H;q$2,H;y	SIB,(F)(N*1);V(M)(F*1),H;V(G)(F*1),G;C(G)(G*2),G;C(H)(G*1),G;C	2(G),G;q$2,G;A	32a,H;C(H)(S*1),H;C-1(H),H;A	H,H;y	CL,(F)(H*1)
d
a1:T$2,U
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
A	28a,S;A	32a,L;A	G,W;A	36a,G;a2:A	W,40a;C(G)(W*1),Z;C(W)(G*1),c;C	1(c),c;C(J)(W*1),L;C(W)(J*1),M;C	1(M),M;A	U,N;A	L,L;V(L)(F*1),D;C(D)(D*8),D;C	1(U),J;A	J,J;C(H)(U*1),G;A	M,M;V(M)(F*1),S;A	c,c;V(c)(F*1),W;T	D,W;A	G,G;A	Z,Z;V(Z)(F*1),D;T	D,S;C(S)(S*2),S;C(S)(W*1),S;C	8(S),S;q$4,S;y	R9B,(F)(N*1);V(Z)(F*1),N;V(M)(F*1),S;V(c)(F*1),W;V(L)(F*1),D;C(S)(S*8),S;T	S,N;C(D)(W*1),S;C(S)(S*2),S;C(S)(N*1),N;C	8(N),N;q$4,N;y	R8B,(F)(J*1);V(M)(F*1),N;V(Z)(F*1),S;V(c)(F*1),W;V(L)(F*1),D;C(S)(S*8),S;T	S,N;C(D)(W*1),S;C(S)(S*2),S;C(N)(S*1),N;C	8(N),N;q$4,N;y	R8B,(F)(G*1);V(L)(F*1),G;V(c)(F*1),N;V(Z)(F*1),S;V(M)(F*1),M;C(N)(N*8),N;T	N,G;T	S,M;C(M)(M*2),M;C(G)(M*1),G;C	8(G),G;q$4,G;C(U)(H*1),M;C	1(M),M;A	M,M;y	CL,(F)(M*1);A	40a,G;w	G;A	28a,M;I	M,G;Q	a1;A	44a,D;A	36a,G
A	l0+8(FP),J
A	l2+16(FP),M
A	l4+24(FP),N
A	32a,L;R	a0

TEXT ·Fn26185(SB),$128-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);K	J,J;Y	a8;K	G,G;Y	a7;B	32(D),F;C	4(G),H;A(H)(F*1),M;K	M,M;Y	a6;C	144(J),M;A(M)(F*1),J;I	G,J;Y	aa
B	D,m+0(FP)
A	H,100a;A	M,96a;K	J,J;Y	a0
A	G,l1+12(FP)
B D,(f);A J,8a;P ·gcasmFwdFn26107(SB)
B	m+0(FP),D
B	32(D),F;A	96a,G;A$0,(F)(G*1)
A	l1+12(FP),G
a0:A	G,H;B	H,104a;A(F)(H*1),F;A	F,68a;A$1,J;A$8,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn38024(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a2;A	68a,J;K	J,J;Y	a3;A	D,80a;B	F,D;A$4,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn38024(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	80a,J;C	4(J),M;A	D,(H)(M*1);K	D,D;Y	a1;A	J,G;A	68a,M;A	M,(H)(G*1);A	J,D;R	a3;a1:B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn26107(SB)
B	m+0(FP),D
B	32(D),G;X	F,F;R	a4;a2:X	D,D;a3:A	D,F;B	H,G
B	m+0(FP),D
a4:A	96a,H;A	F,(G)(H*1);K	F,F;Y	a5;A	100a,M;A$-1,J;X	N,N;R	ac;a5:A$-1,D;R	a9;a6:A$-1,D;R	a9;a7:A$-1,D;R	a9;a8:A$-1,D;a9:
A D,r0+16(FP)
d
aa:X	D,D;R	a9;ab:T$4,N;A	J,F;A	S,J;ac:C	1(J),S;A	F,F;A(G)(F*1),L;I	L,S;AB	ah;A(G)(M*1),F;T	N,F;A	F,F;A(F)(G*1),F;A	F,L;C	4(F),U;A(U)(G*1),U;C	8(F),W;T$12,F;A(L)(G*1),L;A(G)(W*1),W;A(G)(F*1),F;K	U,U;Y	ae;K	W,W;Y	ae;A	S,52a;A	L,92a;A	U,48a;A	W,76a;A	F,88a;A	N,72a;A$16,J;B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Q	ad;B	G,D;A	96a,H;A	100a,M;A	72a,N;A	52a,S;B	F,G;R	ae;ad:A	D,84a;A	D,H;A	92a,M;A	M,(F)(H*1);B	G,D;A	76a,J;B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	84a,J;C	4(J),H;A	D,(F)(H*1);K	D,D;Q	af;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	96a,H;A	100a,M;A	72a,N;A	52a,S;ae:X	F,F;R	ag;af:B	F,112a;A	D,J;A	76a,M;B	G,D;A	48a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	84a,D;C	12(D),F;A	88a,H;B	112a,N;A	H,(N)(F*1);C	8(D),F;A	76a,H;A	H,(N)(F*1)
B	m+0(FP),D
A	96a,H;A	100a,M;A	72a,N;A	52a,S;B	112a,G;A	84a,F;ag:A(G)(H*1),J;C	4(J),L;A(G)(L*1),U;T	N,U;A	U,U;A	F,(G)(U*1);K	F,F;Q	ab;K	J,J;Y	ai;A(G)(L*1),F;K	F,F;Y	aj;A	J,64a;A	L,100a;X	F,F;X	M,M;R	al;ah:B	104a,J;A(G)(J*1),J;A	J,(G)(F*1);R	aa;ai:A$0,(G)(H*1);A$-1,D
A D,r0+16(FP)
d
aj:B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;A	96a,H;R	ai;ak:A	F,60a;A	M,56a;C(S)(M*1),F;A	F,F;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn26109(SB)
B	m+0(FP),D
B	32(D),G;A	60a,F;w	F;A	56a,M;T$4,M;A	64a,J;A	96a,H;A	100a,L;al:A	J,N;A(G)(N*1),N;A(G)(L*1),S;I	N,F;AO	ak;A	S,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	64a,J;R	aj

TEXT ·Fn26786(SB),$32-40
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
E l6+32(FP),L
E l7+36(FP),U
AQ	AL,(D);K	G,G;Y	a0;I	G,$1;Q	a1;A$1,G;a0:B	32(D),D;K	L,L;A$0,F;AJ	L,F;A	F,8a;K	U,U;A$0,L;AJ	U,L;A	L,4a;X	W,W;R	a3;a1:
d
a2:C(U)(c*1),J;A	20a,c;C(H)(c*1),M;A	16a,c;C(S)(c*1),N;w	W;A	Z,L;a3:I	W,F;Y	a1;A	W,12a;A	M,20a;A	N,16a;A	L,Z;A	J,c;R	a5;a4:A	M,Z;V(Z)(D*1),Z;A	N,F;V(F)(D*1),F;t	F,Z;A	Z,F;Aj$31,Z;X	Z,F;t	Z,F;q$4,F;C	38(F),Z;A	J,W;T$-26,F;AS	F;AH	L;w	J;w	N;w	M;K	G,G;s	F,Z;y	R13B,(D)(W*1);A	8a,F;A	12a,W;A	4a,Z;a5:K	L,L;Q	a4;R	a2

TEXT ·Fn26794(SB),$96-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
E l6+32(FP),L
AQ	AL,(D);K	M,M;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
B	32(D),F;C	24(J),U;K	L,L;A$0,W;AJ	L,W;I	W,$3;A$3,L;As	L,W;A	W,52a;X	L,L;R	a2;a0:
d
a1:C(U)(W*4),G;C	40(G),G;A	G,G;A	L,(F)(G*1);C(U)(W*4),G;C	36(G),G;A	G,G;A	D,(F)(G*1);C(U)(W*4),D;C	32(D),D;A	D,D;A	Z,(F)(D*1);C(U)(W*4),Z;C	28(Z),Z;A	Z,Z;A	48a,c;A	c,(F)(Z*1);A	64a,Z;A	Z,Z;AV	L,H;T	H,c;T	N,c;A	c,(F)(Z*1);A	72a,L;T$4,L;T$1336,U
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),N
A	52a,W;a2:u$2,W;I	L,W;Y	a0;A	L,72a;C(G)(G*4),W;C	4048(J),c;A(F)(c*1),c;A(F)(c*1),c;C(M)(L*1),D;C	40(D),D;A	D,D;C-4(U),J;A	J,J;A	U,G;C(U)(W*4),Z;C	24(Z),Z;A	Z,64a;V(F)(c*1),c;A(F)(D*1),D;A	D,48a;A(F)(J*1),J;A(F)(G*1),G;A	G,40a;K	L,L;AR	R10B;V	R10B,L;C(M)(L*4),Z;C	16(Z),Z;A	Z,Z;C(M)(L*4),D;C	24(D),D;A	D,D;C(M)(L*4),L;C	32(L),L;A	L,L;A(F)(Z*1),Z;A	Z,80a;A(F)(D*1),D;A(F)(L*1),L;AA$0,H;z	a3;K	G,G;Y	a3;E	c,M;B	M,G;A$1,Z;u	G,Z;K$131077,Z;AR	DIB;V	DIB,M;A	H,Z;t	M,Z;A	40a,G
A	l2+16(FP),M
A	Z,H;A	80a,Z;a3:AA$0,N;AF	a4;A	N,c;R	a6;a4:K	J,J;Q	a5;A	N,c;R	a6;a5:E	c,c;B	c,G;A$1,M;u	G,M;K$65539,M;AR	DIB;V	DIB,M;A	N,c;t	M,c;A	40a,G
A	l2+16(FP),M
A	c,N
A	l4+24(FP),c
a6:u$2,H;E	G,G;u$2,N;E	J,J;Aj	G,H;B	J,G;Aj	G,N;K	S,S;Y	a1;A	D,76a;A	L,44a;A	H,60a;A	N,56a;A	W,84a;A	U,68a
B	m+0(FP),D
A	S,J;B D,(f);A J,8a;P ·gcasmFwdFn26782(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Q	a7
A	l5+28(FP),J
A	56a,H;A	60a,M;R	ac;a7:
A	l5+28(FP),J
A	J,H;A(H)(F*1),H;A	H,M;u$3,H;T$-131072,H;E	M,M;A	56a,N;E	N,N;AM	M,N;E	H,H;AN(N)(H*1),M;Al	M,M;AI	a8;AN(N)(H*1),H;AN-128(H),H;NEGQ	H;AW$8,H;NEGQ	H;R	a9;a8:AN(N)(H*1),H;AN	128(H),H;AW$8,H;a9:C	4(J),M;A(M)(F*1),M;A	M,N;u$3,M;T$-131072,M;E	N,N;A	60a,S;E	S,S;AM	N,S;E	M,M;AN(S)(M*1),N;Al	N,N;AI	aa;AN(S)(M*1),M;AN-128(M),M;NEGQ	M;AW$8,M;NEGQ	M;R	ab;aa:AN(S)(M*1),M;AN	128(M),M;AW$8,M;ab:Aj$6,M;Aj$6,H;ac:A	76a,D;A	J,S;A	44a,L;A	68a,U;A	84a,W;A	80a,Z
A	l4+24(FP),c
A	H,N;A	M,H
A	l2+16(FP),M
R	a1

TEXT ·Fn26804(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),D;B	·_consts+1080(SB),F;T	J,F;B	·_consts+1088(SB),H;T	J,H;A(H)(D*1),H;T$140,H;V(D)(H*1),H;A(D)(F*1),F;AA$3,H;z	a0;A	G,H;q$1,F;A	F,(D)(H*1);B	·_consts+1080(SB),F;T	J,F;A(D)(F*1),F;C	4(G),H;q$1,F;T$16384,F;A	F,(D)(H*1);B	·_consts+1080(SB),F;T	J,F;A(D)(F*1),F;T$8,G;q$1,F;T$32768,F;A	F,(D)(G*1);B	·_consts+1096(SB),G;T	J,G;A(D)(G*1),G;A	M,F;q$1,G;A	G,(D)(F*1);B	·_consts+1096(SB),G;T	J,G;A(D)(G*1),G;C	4(M),F;q$1,G;T$16384,G;A	G,(D)(F*1);B	·_consts+1096(SB),G;T	J,G;A(D)(G*1),G;q$1,G;T$32768,G;R	a1;a0:A	G,H;A	F,(D)(H*1);C	4(G),H;T$16384,F;A	F,(D)(H*1);B	·_consts+1080(SB),F;T	J,F;A(D)(F*1),F;C	8(G),H;T$32768,F;A	F,(D)(H*1);B	·_consts+1096(SB),F;T	J,F;A(D)(F*1),F;A	M,H;A	F,(D)(H*1);C	4(M),H;T$16384,F;A	F,(D)(H*1);B	·_consts+1096(SB),F;T	J,F;A(D)(F*1),G;T$32768,G;a1:C	8(M),F;A	G,(D)(F*1)
d

TEXT ·Fn27026(SB),$80-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;B	F,64a;B	·_consts+1104(SB),H;T	J,H;A(H)(F*1),H;B	·_consts+1112(SB),N;T	J,N;A(F)(N*1),G;A	H,J;A$21244,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);B	·_consts+1120(SB),F
A	l0+8(FP),H
T	H,F;B	64a,N;A(N)(F*1),F;K	F,F;Y	a0;X	D,D;R	a2;a0:
d
a1:T$4,D;a2:I	D,$28;Y	a3;C(D)(H*1),F;C	220(F),F;A	F,F;A(F)(N*1),F;I	F,$-1;Y	a1;C(H)(F*4),F;C	396(F),F;A	F,F;A(F)(N*1),J;K	J,J;Y	a1;A	D,60a;B	·_consts+1112(SB),F;T	H,F;A(N)(F*1),G;T$1416,J
B	m+0(FP),D
A$21244,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	60a,D
A	l0+8(FP),H
B	64a,N;R	a1;a3:X	D,D;A$1416,G;R	a5;a4:A	G,52a;A	D,56a;T$12,F;A(F)(N*1),F;B	·_consts+1112(SB),S;T	S,H;A(N)(H*1),H;C(G)(F*1),J
B	m+0(FP),D
A	H,G;A$21244,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	56a,D;w	D;A	52a,G;T$22668,G
A	l0+8(FP),H
B	64a,N;a5:B	·_consts+1128(SB),F;T	H,F;A(F)(N*1),F;C	16(F),S;V(N)(S*1),S;I	D,S;AF	a4;R	a0

TEXT ·Fn2713(SB),$72-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	J,F;A(F)(G*1),H;K	H,H;Y	a0;C	8(J),M;A(M)(G*1),N;K	N,N;AP	a8;B	F,56a;A	M,52a;X	H,H;X	N,N;R	aa;a0:B	·_consts+56(SB),F;T	J,F;A(G)(F*1),F;K	F,F;Y	a1;C	8(J),H;A(G)(H*1),M;K	M,M;AP	a5;A	H,52a;X	F,F;X	M,M;R	a7;a1:B	·_consts+64(SB),F;T	J,F;A(G)(F*1),F;K	F,F;Y	a2;A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),G
A	l0+8(FP),J
a2:B	·_consts+72(SB),F;T	J,F;A(G)(F*1),G;K	G,G;Y	a3;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4
A	l0+8(FP),J
a3:B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4
d
a4:
d
a5:A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),G
A	l0+8(FP),J
R	a1;a6:A	44a,N;T$4,N
A	l0+8(FP),J
A	F,M;A	N,F;a7:A	F,44a;A	M,36a;B	·_consts+56(SB),H;T	J,H;A(G)(H*1),H;T	H,F;A	F,F;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),G;A	36a,F;w	F;A	52a,H;A(H)(G*1),M;I	M,F;AC	a6;B	·_consts+56(SB),H
A	l0+8(FP),M
T	M,H;A(H)(G*1),F;R	a5;a8:A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),G
A	l0+8(FP),J
R	a0;a9:A	48a,M;T$4,M;A	M,H;A	F,N;B	56a,F;aa:A	H,48a;A	N,40a;A(G)(F*1),F;T	H,F;A	F,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),G;A	40a,F;w	F;A	52a,H;A(H)(G*1),M;I	M,F;AC	a9;B	56a,F;A(F)(G*1),H;R	a8

TEXT ·Fn2723(SB),$48-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	G,F;q$24,G;j$127,G;K	G,G;Q	a0;A	F,G;R	a3;a0:I	G,$127;Y	a4;A	J,H;q$24,J;j$127,J;I	J,$127;Q	a1;A	F,G;R	a3;a1:A	J,M;X$127,J;AV	G,J;A	G,N;X$127,G;A	H,S;q$16,H;V	SIB,H;A	F,L;q$16,F;V	DL,F;AV	G,F;A	J,J;B	J,U;AE$32,J;Aq$33818641,U,U;l	J,U;RCRQ$1,U;AW$38,U;C(G)(U*1),J;AV	U,H;T	H,F;K	J,J;Q	a2;A	S,28a;A	L,24a;A	N,20a;A	M,16a;A	G,8a;A	J,4a;A	F,12a;B	U,32a;P ·gcasmH343(SB);A	4a,D;K	D,D;A	8a,G;A	12a,F;A	D,J;A	16a,M;A	20a,N;A	28a,S;A	24a,L;B	32a,U;a2:Y	a5;n	F,D;AV	M,N;A	S,F;q$8,S;V	R9B,H;AV	U,H;A	L,M;q$8,L;V	R10B,S;AV	G,S;T	S,H;n	H,H;V	DL,F;AV	F,U;V	DIB,F;AV	G,F;T	U,F;n	F,F;A	F,G;X	F,F;DIVL	J;u$16,D;A	N,F;B	F,M;AE$32,F;Aq$33818641,M,M;l	F,M;RCRQ$1,M;AW$38,M;u$24,M;C(M)(D*1),F;A	H,D;A	F,H;X	F,F;DIVL	J;u$8,D;C(D)(H*1),F;A	G,D;A	F,G;X	F,F;DIVL	J;T	D,G;a3:A	G,D
A D,r0+16(FP)
d
a4:A	J,D
A D,r0+16(FP)
d
a5:P	Tdiv(SB);AT	D,D

TEXT ·Fn27245(SB),$104-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	80(D),H;C-160(H),N;A	N,80(D);C	2824(J),N;A(N)(F*1),N;T$228,N;A(N)(F*1),N;B	·_consts+1136(SB),S;T	N,S;A(F)(S*1),S;C-148(H),L;K	S,S;Q	a0;A$-1,G;R	a3;a0:B	·_consts+1144(SB),S;T	N,S;A(F)(S*1),G;K	G,G;Q	a1;A$-1,G;R	a3;a1:B	·_consts+1152(SB),S;T	N,S;V(F)(S*1),S;K	S,S;Y	a2;A$-1,G;R	a3;a2:
A	J,l0+8(FP)
B	F,88a;A	H,52a;A	L,56a;A	N,60a;T$1228,G;A	L,J;A$148,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);B	·_consts+1160(SB),F;A	60a,H;T	H,F;B	88a,N;A(N)(F*1),F;A	56a,S;A	S,L;A	F,(N)(L*1);B	·_consts+1168(SB),F;T	H,F;A(N)(F*1),F;A	52a,L;C-140(L),U;A	F,(N)(U*1);B	·_consts+1160(SB),F;T	H,F;A(N)(F*1),F;B	·_consts+1176(SB),U;T	H,U;A(U)(N*1),U;T$96,U;l	N,U;E(U),G;C-144(L),U;Aj	G,F;A	F,(N)(U*1);B	·_consts+1168(SB),F;T	H,F;A(N)(F*1),F;B	·_consts+1176(SB),U;T	U,H;A(H)(N*1),H;T$100,H;l	N,H;E(H),G;C-136(L),H;Aj	G,F;A	F,(N)(H*1)
B	m+0(FP),D
B	N,F
A	l0+8(FP),J
A	L,H;A	S,L;X	G,G;a3:K	G,G;Q	a8;C-52(H),G;A(G)(F*1),G;C	2840(J),M;K	G,G;Q	a5;C-56(H),N;A(F)(N*1),N;K	N,N;Q	a4;A	M,S;A$262,(F)(S*1);A$24,N;A$2310,S;X	U,U;R	a6;a4:A	M,S;A$261,(F)(S*1);A$2309,S;A	N,U;A$16,N;R	a6;a5:A	M,W;A$258,(F)(W*1);C-56(H),W;A(F)(W*1),U;A$2306,S;A$12,N;a6:C	2876(J),W;A$8,(F)(W*1);C-44(H),Z;A(Z)(F*1),Z;C	2844(J),c;A	Z,(F)(c*1);C-40(H),Z;B(Z)(F*1),Z;C	2848(J),c;B	Z,(F)(c*1);C-32(H),Z;V(Z)(F*1),Z;C	2856(J),c;A	Z,(F)(c*1);C-28(H),Z;B(Z)(F*1),Z;C	2860(J),c;B	Z,(F)(c*1);A	L,L;A(F)(L*1),L;C	2868(J),Z;A	L,(F)(Z*1);C-140(H),L;A(F)(L*1),L;C	2872(J),Z;A	L,(F)(Z*1);C-132(H),L;A(L)(F*1),L;C	2880(J),Z;A	L,(F)(Z*1);C-124(H),L;A(L)(F*1),L;C	2884(J),Z;A	L,(F)(Z*1);C-20(H),L;A(L)(F*1),L;C	2888(J),Z;A	L,(F)(Z*1);C	2900(J),L;A	G,(F)(L*1);C	2896(J),G;A	U,(F)(G*1);C-16(H),G;A(G)(F*1),G;C	2892(J),L;A	G,(F)(L*1);C-108(H),G;A(G)(F*1),L;C	2904(J),U;A	L,(F)(U*1);C-104(H),L;A(L)(F*1),Z;C	2908(J),c;A	Z,(F)(c*1);C-100(H),Z;A	Z,84a;A(Z)(F*1),D;C	2912(J),Z;A	Z,80a;A	D,(F)(Z*1);C-116(H),D;A	D,76a;A(D)(F*1),D;C	2916(J),Z;A	Z,72a;A	D,(F)(Z*1);C-112(H),D;A	D,68a;A(D)(F*1),D;C	2924(J),Z;A	Z,64a;A	D,(F)(Z*1);C	2920(J),Z;A	D,(F)(Z*1);C-8(H),D;V(D)(F*1),D;AA$3,D;z	a7;A	M,D;A	S,(F)(D*1);C-48(H),S;A(S)(F*1),S;A	S,(F)(W*1);A(G)(F*1),G;T	G,G;A	G,(F)(U*1);A(L)(F*1),G;T	G,G;A	G,(F)(c*1);A	84a,G;A(G)(F*1),G;T	G,G;A	80a,S;A	G,(F)(S*1);A	76a,G;A(G)(F*1),G;T	G,G;A	72a,S;A	G,(F)(S*1);A	68a,G;A(G)(F*1),S;T	S,S;A	S,(F)(Z*1);A(G)(F*1),G;T	G,G;A	64a,S;A	G,(F)(S*1);T	N,N;a7:C	2944(J),G;A$0,(F)(G*1);C	2932(J),G;A	N,(F)(G*1);C	2952(J),G;B$0,(F)(G*1);C	2960(J),G;A$0,(F)(G*1);C-72(H),G;A(G)(F*1),G;C	2948(J),N;A	G,(F)(N*1);C-60(H),G;A(G)(F*1),G;T$2928,J;A	G,(F)(J*1)
B	m+0(FP),D
R	a9;a8:X	M,M;a9:A	H,80(D);A	M,D
A D,r0+16(FP)
d

TEXT ·Fn27501(SB),$120-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;B	·_consts+1184(SB),N;T	J,N;C	68(J),S;A	S,100a;C	64(J),L;A	L,96a;A(N)(F*1),N;A(S)(F*1),U;A(L)(F*1),W;K	G,G;Y	a0;A	U,56a;A	W,52a;C	4(N),H;A	N,N;A(H)(F*1),H;A	H,48a;A(N)(F*1),N;R	ag;a0:C	8(N),Z;A(Z)(F*1),Z;I	Z,W;Q	a1;T$12,N;A(N)(F*1),N;I	N,U;Y	a3;a1:C	44(J),N;A(N)(F*1),J;A$5,G;A$9434078,M;X	H,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn26098(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),F
A	l0+8(FP),J
A	l2+16(FP),M
A	100a,S;A	96a,L;R	a3;a2:
d
a3:B	·_consts+1184(SB),H;T	J,H;A(F)(H*1),H;T$66,H;V(H)(F*1),H;K	H,H;Y	a5;C	72(J),H;V(H)(F*1),F;I	F,$8;Y	a4;A	H,92a;A	M,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn27475(SB)
B	m+0(FP),D
B	32(D),F;A	92a,H;V(H)(F*1),G;T$-9,G
A	l2+16(FP),J
A$3,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn27476(SB)
B	m+0(FP),F
B	32(F),H;B	F,D
A	l0+8(FP),J
A	l2+16(FP),M
A	100a,S;A	96a,L;B	H,F;R	a5;a4:A	M,J;X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn27475(SB)
B	m+0(FP),F
B	32(F),H;B	F,D
A	l0+8(FP),J
A	l2+16(FP),M
A	100a,S;A	96a,L;B	H,F;a5:A(F)(L*1),G;C	56(J),H;A	H,100a;A(H)(F*1),N;I	N,G;Q	a6;A(F)(S*1),G;C	60(J),N;A(F)(N*1),N;I	N,G;AR	CL;V	CL,G;R	a7;a6:A$1,G;a7:B	F,104a;A	G,80a;C	4(M),G;A	G,96a;A(G)(F*1),D;A	D,68a;A$8,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D
A	l2+16(FP),J
A	J,G;B	104a,F;A(F)(G*1),H;A	D,M;u$3,D;A	68a,N;A	N,S;t	D,N;T	M,H;K	N,N;Q	a8;A	80a,M;A	M,N;u$7,M;A	H,H;y	DIB,(F)(H*1);R	a9;a8:T$-7,N;AS	N;A	H,H;V(F)(H*1),L;E	N,U;B	G,D;B	U,G;A	80a,W;A	W,Z;u	G,W;E	W,U;j$31,N;B	N,G;A$-2,N;Ag	G,N;j	L,N;y	R8B,(F)(H*1);A(F)(D*1),H;T	M,H;A	H,H;V(F)(H*1),M;E	M,M;ORQ	U,M;y	DIB,(F)(H*1);A	Z,N;a9:C	1(S),H;A	96a,M;A	H,(F)(M*1);K	N,N;Y	aa;A	100a,H;A(H)(F*1),G;A	G,88a;A$16,D;R	ac;aa:
d
ab:AH	G;C-1(D),F;A	F,64a;E	F,F;A	G,D;B	F,G;q	G,D;j$1,D;A	D,G
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn27475(SB)
B	m+0(FP),D
B	32(D),F;A	88a,G
A	l2+16(FP),J
A	64a,D;ac:K	D,D;AC	ab
A	l0+8(FP),H
T$60,H;A(F)(H*1),G;A	G,84a;A$16,D;R	ae;ad:AH	G;C-1(D),F;A	F,60a;E	F,F;A	G,D;B	F,G;q	G,D;j$1,D;A	D,G
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn27475(SB);A	84a,G
A	l2+16(FP),J
A	60a,D;ae:K	D,D;AC	ad;R	aa;af:C-1(W),G;C-1(N),F;A	F,76a;E	F,F;A	G,J;B	F,G;q	G,J;j$1,J;A	J,G;A	M,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn27475(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),J
A	48a,H
A	l2+16(FP),M
A	100a,S;A	96a,L;A	56a,U;A	52a,W;A	76a,N;ag:K	N,N;AC	af;R	ai;ah:C-1(U),G;C-1(H),F;A	F,72a;E	F,F;A	G,J;B	F,G;q	G,J;j$1,J;A	J,G;A	M,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn27475(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),J
A	l2+16(FP),M
A	100a,S;A	96a,L;A	56a,U;A	72a,H;ai:K	H,H;AC	ah;R	a3

TEXT ·Fn27546(SB),$64-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);K	J,J;Y	a1
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),F;C	312(J),H;A(H)(F*1),H;K	H,H;Y	a0
A	G,l1+12(FP)
C-4(H),G;A	G,G;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
a0:C	252(J),H;K	G,G;A$0,M;AJ	G,M;R	a3;a1:
d
a2:A$0,(F)(G*1);T$4,H;AH	M;a3:K	M,M;Y	a5;A	H,44a;A	M,36a;A	H,G;A$0,(F)(G*1);C	24(H),G;A	G,G;A$0,(F)(G*1);C	12(H),G;A	G,G;A$0,(F)(G*1);C	36(H),G;A	G,G;A(F)(G*1),N;K	N,N;Y	a4;B	G,48a;C-4(N),G;A	G,G;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;B	48a,G
A	l0+8(FP),J
A	44a,H;A	36a,M;a4:A$0,(F)(G*1);C	48(H),G;A	G,G;A(G)(F*1),N;K	N,N;Y	a2;B	G,48a;C-4(N),G;A	G,G;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;B	48a,G
A	l0+8(FP),J
A	44a,H;A	36a,M;R	a2;a5:A$244,G;R	a7;a6:T$4,G;a7:I	G,$252;Y	a8;C(G)(J*1),H;A	H,H;A(F)(H*1),M;K	M,M;Y	a6;B	H,48a;A	G,40a;C-4(M),G;A	G,G;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;B	48a,G;A$0,(F)(G*1);A	40a,G
A	l0+8(FP),J
R	a6;a8:C-4(J),G;A	G,G;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB);R	a1

TEXT ·Fn27592(SB),$112-32
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
B	32(D),F;B	F,96a;B	·_consts+1176(SB),L;T	G,L;A(L)(F*1),L;C	28(L),U;V(U)(F*1),U;T$77,L;V(L)(F*1),L;B	·_consts+1192(SB),W;T	U,W;B	·_consts+1200(SB),Z;T	Z,U;j$31,N;A	N,48a;V(W)(F*1),W;A	W,92a;V(F)(U*1),U;A	U,88a;C	248(M),c;C	96(J),Z;C	4344(M),H;C	4332(M),G;K	L,L;A$3,L;A$1,N;s	N,L;A	J,N;R	a1;a0:A	88a,U;T	U,J;T	W,Z;T$1336,c;AH	L;T$32,H;A	52a,G;T$4,G
A	l2+16(FP),M
a1:K	L,L;Y	a3;A	Z,60a;A	H,56a;A	G,52a;A	J,68a;A	c,72a;A	L,64a;C-4(c),M;A	M,M;l	F,M;E(M),M;B	M,G;q	G,U;K	U,U;Y	a2;A	52a,H;A	H,H;Aj	G,S;T(F)(H*1),S;A	J,G;A	U,M;A	S,J;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
B	96a,F;A	68a,J;A	56a,H
A	l0+8(FP),N
A	l5+28(FP),S
A	64a,L;A	92a,W;A	60a,Z;A	72a,c;a2:A	c,U;l	F,U;E(U),G;A	W,M;q	G,M;K	M,M;Y	a0;A	48a,F;q	G,F;C(F)(H*1),J;A	Z,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
B	96a,F;A	68a,J;A	56a,H
A	l0+8(FP),N
A	l5+28(FP),S
A	64a,L;A	92a,W;A	60a,Z;A	72a,c;R	a0;a3:K	U,U;Y	a4;B	·_consts+1208(SB),H;T	M,H;A(H)(F*1),F;C(S)(F*1),J;C	192(N),G;A	U,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
B	96a,F
A	l2+16(FP),M
A	l0+8(FP),N
A	l5+28(FP),S
A	88a,U;A	92a,W;a4:K	W,W;Y	a5;A	48a,F;C(F)(M*1),J;C	4444(J),J;C	224(N),G;A	W,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
B	96a,F
A	l2+16(FP),M
A	l0+8(FP),N
A	l5+28(FP),S
A	88a,U;A	92a,W;a5:C	256(N),H;A(H)(F*1),J;B	·_consts+1216(SB),H;T	M,H;A	J,(F)(H*1);C	260(N),H;A(H)(F*1),H;B	·_consts+1224(SB),L;T	M,L;A	H,(F)(L*1);K	U,U;Q	a6;K	W,W;R	a7;a6:C	264(N),G;A	U,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	92a,M;K	M,M
B	m+0(FP),D
B	96a,F
A	l0+8(FP),N
A	l5+28(FP),S
A	M,W
A	l2+16(FP),M
a7:Y	a8;B	·_consts+1224(SB),H;T	M,H;A(F)(H*1),J;C	296(N),G;A	W,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
A	l2+16(FP),M
A	l0+8(FP),N
a8:C	151592(M),J;C	328(N),G;A$1432,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
A	l0+8(FP),G
C	1760(G),F;B	96a,H;A(F)(H*1),F;B	·_consts+1232(SB),N
A	l2+16(FP),S
T	S,N;A	F,(H)(N*1);B	·_consts+1240(SB),F;T	S,F;A(F)(H*1),J;T$1764,G
B	m+0(FP),D
A$192,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);B	·_consts+1248(SB),F
A	l1+12(FP),H
T	H,F;B	96a,N;A(N)(F*1),F;I	F,$1;Q	a9
A	l3+20(FP),J
T$21296,J
A	l0+8(FP),G
T$1960,G
B	m+0(FP),D
A$2464,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);a9:
A	l2+16(FP),J
T$97212,J
A	l0+8(FP),G
T$4424,G
B	m+0(FP),D
A$14872,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);B	·_consts+1256(SB),F
A	l1+12(FP),H
T	H,F;B	96a,N;A(F)(N*1),F;A	F,84a;B	·_consts+1264(SB),F;T	H,F;A(F)(N*1),F;A	F,80a;B	·_consts+1272(SB),F;T	H,F;V(F)(N*1),F;B	·_consts+1200(SB),H;T	H,F;V(N)(F*1),J;A	J,92a
A	l4+24(FP),D
A D,(f);A J,4a;P Hp338(SB);E 8a,D;A	D,76a
A	l5+28(FP),D
A	92a,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D;B	·_consts+1280(SB),F
A	l0+8(FP),H
T	H,F;B	96a,H;A(F)(H*1),F;A	76a,N;A	80a,S;AV	S,N;C(N)(N*4),N;u$5,N;A	84a,S;T	S,N;C(D)(D*4),S;u$5,S;C(N)(S*1),N;C	4(N),N;A	N,N;A	F,(H)(N*1)
d

TEXT ·Fn27709(SB),$24-40
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
E l6+32(FP),L
E l7+36(FP),U
B	32(D),D;C(J)(J*1),F;C(M)(M*1),J;K	S,S;A$0,M;AJ	S,M;A	M,4a;K	N,N;A$0,S;AJ	N,S;A	S,0a;X	N,N;X	W,W;X	Z,Z;R	a1;a0:A	c,S;A	8a,c;E	c,c;C(F)(G*2),F;C(J)(H*2),J;l	c,W;w	N;a1:I	N,M;Y	a4;A	S,c;X	S,S;A	S,12a;X	c,c;A	c,8a;A	0a,S;A	S,c;R	a3;a2:A	12a,L;C(F)(L*1),U;A	U,U;n(U)(D*1),U;C(L)(J*1),c;A	c,c;n(c)(D*1),c;t	c,U;A	U,c;AV	U,U;A	U,U;A	8a,M;T	c,M;l	U,Z;AH	S;T$2,L
A	l7+36(FP),U
A	0a,c;A	L,12a;A	M,8a;A	4a,M
A	l6+32(FP),L
a3:K	S,S;Q	a2;R	a0;a4:A	U,G;B	W,(D)(G*1);A	L,G;B	Z,(D)(G*1)
d

TEXT ·Fn29074(SB),$96-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;B	F,80a;C	257552(J),F;C	381960(J),G;A	F,J;A$48,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);B	·_consts+1288(SB),F
A	l0+8(FP),J
T	J,F;B	80a,H;A(F)(H*1),F;B	·_consts+1296(SB),N;T	J,N;A	F,(H)(N*1);B	·_consts+1304(SB),F;T	J,F;A(F)(H*1),F;B	·_consts+1312(SB),N;T	J,N;A	F,(H)(N*1);C	257952(J),F;C	382072(J),G
B	m+0(FP),D
A	F,J;A$64,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
A	l0+8(FP),J
C	258016(J),F;C	382136(J),G
B	m+0(FP),D
A	F,J;A$64,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);B	·_consts+1320(SB),F
A	l0+8(FP),J
T	J,F;B	80a,H;A(F)(H*1),F;B	·_consts+1328(SB),N;T	J,N;A	F,(H)(N*1);C	383424(J),F;C	382360(J),G
B	m+0(FP),D
A	F,J;A$712,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
A	l0+8(FP),G
A	G,F;B	F,72a;B	80a,H;A(F)(H*1),J;T$69512,J;T$383072,G
B	m+0(FP),D
A$76,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);B	·_consts+1336(SB),F
A	l0+8(FP),J
T	J,F;B	80a,H;A(F)(H*1),F;B	·_consts+1344(SB),N;T	J,N;A	F,(H)(N*1);B	·_consts+1352(SB),F;T	J,F;A(F)(H*1),F;B	·_consts+1360(SB),N;T	J,N;A	F,(H)(N*1);B	·_consts+1368(SB),F;T	J,F;V(F)(H*1),F;K$253,F;Y	a0;B	·_consts+1376(SB),G;T	J,G;V(G)(H*1),G;A	G,60a;A$261936,D;A$1,F;R	a2;a0:
d
a1:T$4,D;a2:I	D,$261964;Y	a0;C(J)(D*1),M;A	M,M;A(H)(M*1),N;I	D,$261948;Y	a3;A$1,S;R	aa;a3:A	D,48a;B	M,64a;A	N,52a;A	F,56a
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn28601(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Q	a4;B	72a,M;R	a5;a4:B	·_consts+1384(SB),H;B	72a,M;T(F)(M*1),H;A	H,H;A(H)(F*1),H;K	H,H;Y	a6;a5:A	48a,D;A	60a,G
A	l0+8(FP),J
B	64a,M;A	52a,N;B	F,H;A	56a,F;A	F,S;R	aa;a6:A	52a,H;K	H,H;Q	a7;A	48a,D;A	60a,G
A	l0+8(FP),J
B	64a,M;A	H,N;B	F,H;A	56a,F;A	F,S;R	aa;a7:C	1244(H),N;A(N)(F*1),N;B	·_consts+1392(SB),S
A	l0+8(FP),J
T	J,S;A(S)(F*1),S;C(J)(S*4),S;C	244140(S),S;A	S,S;A(S)(F*1),S;C	1244(S),L;A(L)(F*1),L;I	L,N;Q	a8;C	1252(H),N;A(N)(F*1),N;T$1252,S;A(S)(F*1),S;I	S,N;AY	R8B;V	R8B,N;R	a9;a8:X	N,N;a9:A	60a,S;AD	S,N;A	48a,D;A	S,G;B	64a,M;A	N,S;A	H,N;B	F,H;A	S,F;aa:K	N,N;Y	a1;AA$0,S;z	a1;A$0,(H)(M*1);A	N,M;AH(H)(M*1);R	a1

TEXT ·Fn29180(SB),$248-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;B	F,232a;K	G,G;Y	a0
B	D,m+0(FP)
A	M,l2+16(FP)
B	·_consts+1424(SB),H;T	J,H;A$0,(F)(H*1);B	·_consts+1432(SB),H;T	J,H;A$0,(F)(H*1);B	·_consts+1400(SB),H;T	J,H;A	M,(F)(H*1);B	·_consts+1408(SB),H;T	J,H;A	G,(F)(H*1);B	·_consts+1416(SB),H;T	J,H;A$0,(F)(H*1);B	·_consts+1440(SB),H;T	J,H;A	M,(F)(H*1);B	·_consts+1448(SB),H;T	J,H;A	M,(F)(H*1);T$11792,J;X	G,G;A$240,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB);X	D,D
A	l2+16(FP),G
X	F,F;B	232a,J;R	a3;a0:B	·_consts+1400(SB),H;T	J,H;A$49,(F)(H*1);B	·_consts+1408(SB),H;T	J,H;A	J,(F)(H*1);T$11792,J;X	G,G;A$240,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB);B	·_consts+1416(SB),F
A	l0+8(FP),H
T	H,F;B	232a,N;A$0,(N)(F*1);B	·_consts+1424(SB),F;T	H,F;B$0,(N)(F*1);B	·_consts+1432(SB),F;T	H,F;B$0,(N)(F*1);a1:
d
a2:A	F,48a;A	D,52a;B	·_consts+1408(SB),G
A	l0+8(FP),H
T	H,G;A(J)(G*1),G;C(F)(G*1),M;C(F)(G*1),N;C	16(N),N;A	N,N;v(J)(N*1),X1;B	·_consts+1456(SB),S;T	H,S;AN(J)(S*1),L;A	M,M;C(F)(G*1),U;C	8(U),U;A	U,U;C(F)(G*1),W;C	32(W),W;A	W,W;B	W,224a;C(F)(G*1),W;C	24(W),W;A	W,W;B	W,216a;C(F)(G*1),W;C	40(W),W;A	W,W;B	W,208a;C(F)(G*1),W;C	48(W),W;A	W,W;B	W,200a;C(F)(G*1),W;C	56(W),W;A	W,W;B	W,192a;C(F)(G*1),W;C	64(W),W;A	W,W;B	W,184a;C(F)(G*1),W;C	72(W),W;A	W,W;B	W,176a;C(F)(G*1),W;C	80(W),W;A	W,W;B	W,168a;C(F)(G*1),W;C	88(W),W;A	W,W;B	W,160a;C(F)(G*1),W;C	96(W),W;A	W,W;B	W,152a;C(F)(G*1),W;C	104(W),W;A	W,W;B	W,144a;C(F)(G*1),W;C	112(W),W;A	W,W;B	W,136a;C(F)(G*1),W;C	120(W),W;A	W,W;B	W,128a;C(F)(G*1),W;C	128(W),W;A	W,W;B	W,120a;C(F)(G*1),W;C	136(W),W;A	W,W;B	W,112a;C(F)(G*1),W;C	144(W),W;A	W,W;B	W,104a;C(F)(G*1),W;C	152(W),W;A	W,W;B	W,96a;C(F)(G*1),W;C	160(W),W;A	W,W;B	W,88a;C(F)(G*1),W;C	168(W),W;A	W,W;B	W,80a;C(F)(G*1),W;C	184(W),W;A	W,W;B	W,72a;C(F)(G*1),G;C	176(G),G;A	G,G;B	G,64a;AZ(L),X1;v	X1,(J)(S*1);v(J)(M*1),X1;B	·_consts+1464(SB),G;T	H,G;AN(J)(G*1),F;AZ(F),X1;v	X1,(J)(G*1);v(J)(U*1),X1;B	·_consts+1472(SB),G;T	H,G;AN(J)(G*1),F;AZ(F),X1;v	X1,(J)(G*1);v(J)(N*1),X0
B	m+0(FP),D
B D,(f);v X0,8a;P ·gcasmFwdFn37882(SB);v 16a,X0
B	m+0(FP),D
B	32(D),G;B	·_consts+1480(SB),F
A	l0+8(FP),J
T	J,F;AN(F)(G*1),J;AZ(J),X0;v	X0,(G)(F*1);B	224a,F;v(G)(F*1),X0;v	X0,56a;B D,(f);v X0,8a;P ·gcasmFwdFn37882(SB);v 16a,X0
B	m+0(FP),D
B	32(D),J;B	·_consts+1488(SB),G
A	l0+8(FP),F
T	F,G;AN(G)(J*1),H;AZ(H),X0;v	X0,(J)(G*1);B	216a,G;v(J)(G*1),X1;B	·_consts+1496(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	·_consts+1504(SB),G;T	F,G;v(J)(G*1),X1;v	56a,X2;AZ	X2,X1;v	X1,(J)(G*1);B	208a,G;v(J)(G*1),X1;B	·_consts+1512(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	200a,G;v(J)(G*1),X1;B	·_consts+1520(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	192a,G;v(J)(G*1),X1;B	·_consts+1528(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	184a,G;v(J)(G*1),X1;B	·_consts+1536(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	176a,G;v(J)(G*1),X1;B	·_consts+1544(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	168a,G;v(J)(G*1),X1;B	·_consts+1552(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	160a,G;v(J)(G*1),X1;B	·_consts+1560(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	152a,G;v(J)(G*1),X1;B	·_consts+1568(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	144a,G;v(J)(G*1),X1;B	·_consts+1576(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	136a,G;v(J)(G*1),X1;B	·_consts+1584(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	128a,G;v(J)(G*1),X1;B	·_consts+1592(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	120a,G;v(J)(G*1),X1;B	·_consts+1600(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	112a,G;v(J)(G*1),X1;B	·_consts+1608(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	104a,G;v(J)(G*1),X1;B	·_consts+1616(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	96a,G;v(J)(G*1),X1;B	·_consts+1624(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	88a,G;v(J)(G*1),X1;B	·_consts+1632(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	80a,G;v(J)(G*1),X1;B	·_consts+1640(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	72a,G;v(J)(G*1),X1;B	·_consts+1648(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	64a,G;v(J)(G*1),X1;B	·_consts+1656(SB),G;T	F,G;AN(G)(J*1),H;AZ(H),X1;v	X1,(J)(G*1);B	·_consts+1448(SB),G;T	F,G;A(G)(J*1),G;A	52a,H;w	H;A	48a,M;T$240,M;A	H,D;A	M,F;a3:I	G,D;AC	a2;R	a1

TEXT ·Fn29425(SB),$0-24
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),D;C	40(J),G;v(D)(G*1),X1;C	32(J),G;v(D)(G*1),X2;C	56(J),G;v(D)(G*1),X3;SUBSD	X2,X1;v	·gcf64_3f847ae147ae147b(SB),X4;Ad	X4,X2;AB	a0;C	16(J),G;v(D)(G*1),X5;v	·gcf64_3eb0c6f7a0b5ed8d(SB),X6;AZ	X2,X6;DIVSD	X6,X5;v	·gcf64_4014000000000000(SB),X2;Ad	X5,X2;AB	a0;C	80(J),G;v(D)(G*1),X2;SUBSD	X2,X3;a0:Ad	X4,X1;AB	a1;C	16(J),G;l	G,D;v	·gcf64_3ff0000000000000(SB),X2;SUBSD	X3,X2;v	·gcf64_4059000000000000(SB),X3;MULSD	X2,X3;v	·gcf64_bf747ae147ae147b(SB),X2;MULSD	X3,X2;v	·gcf64_bfd0000000000000(SB),X3;MULSD	X1,X3;DIVSD(D),X3;v	·gcf64_3ff0000000000000(SB),X1;AZ	X3,X1;AZ	X1,X2;R	a2;a1:v	·gcf64_3ff0000000000000(SB),X2;a2:v	·gcf64_3fe8000000000000(SB),X1;Ad	X1,X2;AO	a3;v	·gcf64_3fe8000000000000(SB),X2;a3:MOVUPS	X2,X0
v X0,r0+16(FP)
d

TEXT ·Fn2944(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	64(J),H;B(F)(H*1),N;A	M,S;AN(N)(S*8),S;B	S,(F)(H*1);k	N,S;AB	a0;C	72(J),H;INCQ(F)(H*1);a0:q$3,N;j$127,N;C-128(N),F;AS	F;I	M,F;AF	a2
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,56a;A	F,60a;C	80(J),H;A	H,48a;C(N)(J*1),J;C	80(J),J;A	F,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
A	l0+8(FP),J
A	48a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn2945(SB);A	56a,F;X$255,F
A	l2+16(FP),M
I	M,F;AB	a1;A	60a,D;R	a7;a1:A	60a,D;R	a5;a2:X	F,F;a3:t	F,M;K	M,M;Y	a4;C(N)(J*1),J;C	80(J),J;T	F,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);a4:
d
a5:
A	l1+12(FP),G
A	l0+8(FP),J
A	D,F;X	N,N
B	m+0(FP),D
R	a3;a6:A	H,D;a7:A	D,52a
A	l1+12(FP),F
C(D)(F*1),G
B	m+0(FP),D
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn2945(SB);A	52a,F;C	128(F),H;T$255,F
A	l2+16(FP),M
I	M,F;AO	a6;A	H,D;R	a5

TEXT ·Fn29553(SB),$0-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
E l6+32(FP),L
B	32(D),D;B	·_consts+1664(SB),F;T	J,F;A(F)(D*1),F;K	F,F;Aa	a0;B	·_consts+1672(SB),F;T	J,F;A(D)(F*1),F;K	F,F;Aa	a2;A	L,G;A	N,(D)(G*1);A	S,G;A	H,(D)(G*1)
d
a0:B	·_consts+1688(SB),U;T	M,U;V(U)(D*1),U;Ak$1336,G,W;C(J)(W*1),W;C	248(W),W;A	W,W;l	D,W;E(W),W;A	G,Z;B	W,G;A$1,c;u	G,c;Aj$1,c;t	F,c;Aj	G,c;t	c,U;B	·_consts+1672(SB),F;T	J,F;A(D)(F*1),F;I	N,U;Ah	U,N;K	U,U;A$0,U;As	N,U;K	F,F;Aa	a1;A	H,F;A	U,N;R	a3;a1:A	Z,G;A	U,N;a2:B	·_consts+1680(SB),W;T	W,M;V(M)(D*1),M;Ak$1336,G,W;C(J)(W*1),J;C	244(J),J;A	J,J;l	D,J;E(J),G;A$1,J;u	G,J;Aj$1,J;t	F,J;Aj	G,J;t	J,M;I	H,M;Ah	M,H;K	M,M;A$0,F;As	H,F;a3:A	S,G;A	F,(D)(G*1);A	L,G;A	N,(D)(G*1)
d

TEXT ·Fn29762(SB),$0-44
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
E l6+32(FP),L
E l7+36(FP),U
AQ	AL,(D);I	G,$3;AF	a0;A$3,F;R	a1;a0:A	G,F;a1:B	32(D),W;C(H)(H*2),H;C(S)(H*4),H;C(H)(F*4),F;C	100(F),F;A	F,F;A(F)(W*1),F;K	G,G;Y	ah;K	J,J;Y	a2;A$512,H;R	a3;a2:C(S)(N*8),H;C(H)(M*4),H;C	1568(H),H;A	H,H;A(H)(W*1),H;a3:T	H,F;I	G,$3;AF	ah;K	J,J;Q	a4;X	D,D;R	ac;a4:E	L,H;A	G,D;B	H,G;A	J,M;Aj	G,J;A	J,N;u	G,J;K	U,U;Q	a7;A	M,G;t	J,M;I	M,$1;AP	a5;A	G,M;R	a7;a5:I	N,$2;AI	a6;A	D,G;A$7,D;R	ac;a6:A	G,M;a7:K	N,N;AY	CL;V	CL,G;I	U,$1;AY	SIB;V	SIB,H;K	G,H;Y	a8;A	D,G;A$7,D;R	ac;a8:I	M,J;Q	a9;A$7,G;R	aa;a9:A$14,G;aa:I	U,$2;Y	ab;A$14,G;ab:A	G,J;A	D,G;A	J,D;ac:I	G,$15;AF	ad;A$15,J;R	ae;ad:A	G,J;ae:Ak$104,D,H;T	S,H;C(H)(J*4),J;C	1580(J),J;A	J,J;A(J)(W*1),J;I	G,$14;AB	af;T$-14,G;A	G,G;AN(G)(G*1),G;AN	1(G),G;BSRQ	G,G;l$-32,G;NEGQ	G;u$10,G;X$32256,G;R	ag;af:X	G,G;ag:T	J,G;T	G,F;ah:A	F,D
A D,r0+40(FP)
d

TEXT ·Fn29863(SB),$0-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AQ	AL,(D);K	H,H;AP	a2;K	M,M;AP	a2;K	G,G;Y	a0;A$0,G;R	a1;a0:A$3,G;a1:AR	DL;V	DL,F;B	32(D),D;T	J,F;T	J,G;R	a4;a2:
d
a3:C(S)(N*1),F;C(J)(N*1),G;AH	H;A	L,M;a4:A	G,J;A	F,S;A	M,L;R	a6;a5:AH	M;T$4,G;T$4,F;a6:A	G,U;V(U)(D*1),U;I	U,$255;Y	a7;A	F,W;V(W)(D*1),Z;AV	U,Z;Ak$32897,Z,Z;q$23,Z;y	R13B,(D)(W*1);C	1(F),W;A	W,W;V(D)(W*1),Z;AV	U,Z;Ak$32897,Z,Z;q$23,Z;y	R13B,(D)(W*1);C	2(F),W;A	W,W;V(D)(W*1),Z;AV	U,Z;Ak$32897,Z,U;q$23,U;y	R11B,(D)(W*1);a7:I	M,$1;Q	a5;I	H,$1;AC	a3;R	a2

TEXT ·Fn29935(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	G,H;A(H)(F*1),H;A	J,J;A(J)(F*1),J;T$-4,G;A	G,G;A(G)(F*1),G;A	H,F;q$24,H;A	J,M;q$24,J;T	H,J;A	G,H;q$24,G;t	G,J;I	J,$256;AF	a0;An	J;q$24,J;a0:V	DL,G;V	DIB,N;T	N,G;V	SIB,N;t	N,G;I	G,$256;AF	a1;An	G;q$24,G;a1:A	F,N;q$16,F;V	DL,F;A	M,S;q$16,M;V	DIB,M;T	M,F;A	H,M;q$16,H;V	SIB,H;t	H,F;I	F,$256;AF	a2;An	F;q$24,F;a2:q$8,N;V	R8B,H;q$8,S;V	R9B,N;T	N,H;q$8,M;V	DIB,M;t	M,H;I	H,$256;AF	a3;An	H;q$24,H;a3:u$24,J;T	J,G;u$16,F;T	F,G;u$8,H;C(H)(G*1),D
A D,r0+16(FP)
d

TEXT ·Fn30065(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	84(J),H;A(H)(F*1),M;B	·_consts+1696(SB),N;C-4(M),S;A	S,S;C-3(M),L;A	L,L;C-2(M),U;A	U,U;C-1(M),W;A	W,W;C	88(J),Z;A(Z)(F*1),c;C(N)(c*2),N;A	N,N;n(F)(N*1),N;C(N)(G*1),c;C	96(c),c;A	c,c;V(c)(F*1),c;y	R15B,(F)(S*1);C(N)(G*1),S;C	97(S),S;A	S,S;V(S)(F*1),S;y	R9B,(F)(L*1);C(N)(G*1),S;C	98(S),S;A	S,S;V(S)(F*1),S;y	R9B,(F)(U*1);C(N)(G*1),S;C	99(S),S;A	S,S;V(S)(F*1),S;y	R9B,(F)(W*1);A(Z)(F*1),S;j$3,S;I	S,$3;Y	a0;C(N)(G*1),S;C	67(S),S;A	S,S;V(S)(F*1),S;A	M,L;y	R9B,(F)(L*1);C(N)(G*1),S;C	35(S),S;A	S,S;V(S)(F*1),S;C	1(M),L;A	L,L;y	R9B,(F)(L*1);C(N)(G*1),G;C	3(G),G;A	G,G;V(G)(F*1),G;T$2,M;A	M,M;y	CL,(F)(M*1);R	a1;a0:C	4(M),G;A	G,G;A(G)(F*1),G;A	M,M;A	G,(F)(M*1);a1:A(Z)(F*1),G;C	1(G),M;A	M,(F)(Z*1);I	G,$15;Y	a2;B	·_consts+1704(SB),M;T	G,M;V(F)(M*1),M;C(M)(J*1),J;C	44(J),J;A	J,(F)(H*1);I	G,$15;a2:AR	CL;V	CL,D
A D,r0+16(FP)
d

TEXT ·Fn30199(SB),$16-32
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
AQ	AL,(D);K	M,M;AP	a0;E	S,F;A	G,S;B	F,G;A$-1,L;u	G,L;E	L,F;B	32(D),D;NOTQ	F;R	a2;a0:
d
a1:AH	M;T$4,H;T$4,N;A	4a,J;A	L,S;a2:A	H,G;n(D)(G*1),G;C	2(S),L;A	L,U;l	D,U;Af(U),U;A	J,W;l	D,W;Af(W),W;A	S,S;l	D,S;Af(S),S;T$2,J;A	J,4a;A	J,Z;l	D,Z;Af(Z),Z;C(W)(W*8),c;T	U,c;C(Z)(S*1),J;C(J)(J*2),J;C(J)(c*1),J;C	8(J),J;Aj$4,J;T	J,G;A	N,J;C	2(H),c;A	c,c;C(Z)(Z*8),Z;T	Z,S;T	W,U;C(U)(U*2),U;C(U)(S*1),S;C	8(S),S;Aj$4,S;C	2(N),U;A	U,U;I	F,G;B	F,W;AJ	G,F;K	G,G;A$0,G;As	F,G;Ac	G,(D)(J*1);n(D)(c*1),G;T	S,G;I	W,G;B	W,F;AJ	G,W;K	G,G;A$0,G;As	W,G;Ac	G,(D)(U*1);I	M,$1;Q	a1;R	a0

TEXT ·Fn30296(SB),$96-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);C	364(J),S;C-8(H),L;A	N,N;C	244(J),U;A(S)(F*1),S;B$0,(F)(L*1);B$0,(F)(N*1);A(U)(F*1),N;K	N,N;AP	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,56a;A	S,52a;A	U,68a;C	248(J),L;X	G,G;R	a2;a0:A	H,80(D)
d
a1:T$4,L;A	W,G;a2:A	L,W;A(W)(F*1),W;T$20,W;A(W)(F*1),W;C(H)(W*4),Z;C-16(Z),Z;A	Z,Z;A(F)(Z*1),c;K	c,c;Q	a4;A	L,64a;B	Z,80a;A	G,60a;C(J)(W*4),N;C	88(N),N;A	N,N;A(N)(F*1),c;K	c,c;Q	a3;A	W,48a;B	N,72a;B D,(f);A J,8a;P ·gcasmFwdFn30354(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),F;B	72a,H;A	D,(F)(H*1)
A	l0+8(FP),J
A	52a,S;A	48a,W;A	D,c;B	G,D;a3:C(S)(W*4),H;C	92(H),H;A	H,H;A(F)(H*1),M;A	c,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn30280(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),F;B	80a,H;A$1,(F)(H*1);A	68a,H;A(H)(F*1),N;A	60a,G
A	l0+8(FP),J
A	56a,H;A	52a,S;A	64a,L;A	68a,U;a4:C	1(G),W;I	N,W;AC	a1;R	a0;a5:
d

TEXT ·Fn310(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;C-16(H),N;A	N,80(D);C	28(J),N;A(F)(N*1),N;I	N,$1;Q	a5;C	56(J),N;V(F)(N*1),N;T$48,J;A	J,68a;I	N,$4;Q	a0;A	J,N;B(N)(F*1),N;C-8(H),S;B	N,(F)(S*1);R	a2;a0:
A	G,l1+12(FP)
C-8(H),G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;Q	a1;A$9,D;R	a4;a1:B	32(F),H;A	64a,S;C-8(S),L;B(L)(H*1),N;B	F,D
A	l1+12(FP),G
A	68a,J;A	S,H;a2:Al	N,N;Aa	a3;B	N,M;AW$1,N;B	D,F;B$-8543223759426509416,D;B	F,J;MULQ	N;AW$28,F;Aq$1000000000,F,H;Au	H,M;B	J,D;A	G,J;B	F,G;B D,(f);A J,8a;B G,16a;B M,24a;P ·gcasmFwdFn309(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8;R	a7;a3:A$1,J;A$9434711,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;B	D,F;A$1,D;a4:A	D,G;A$1,F;A	68a,J
B	m+0(FP),D
R	a6;a5:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;A$1,G;X	F,F;X	J,J;a6:X	M,M;A	M,H;A	J,N;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8;a7:A	64a,D;A	D,80(F)
d
a8:
d

TEXT ·Fn31080(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;A(H)(F*1),H;K	H,H;Y	a3;A	J,M;V(M)(F*1),M;K	M,M;Y	a2;I	M,$3;Q	a1;C	20(J),M;C	16(J),N;A(N)(F*1),S;A	G,L;t	S,G;A(F)(M*1),S;I	S,G;AO	a0;C	12(J),G;C	1(H),S;V(S)(F*1),S;A	H,U;V(U)(F*1),U;u$8,U;A(G)(F*1),G;AD	U,S;C	2(H),U;R	a6;a0:C	24(J),G;V(F)(G*1),G;R	a4;a1:X	G,G;R	a4;a2:C(G)(H*1),J;A	J,J;V(J)(F*1),G;R	a4;a3:X	G,G;a4:A	G,D
A D,r0+16(FP)
d
a5:A	S,U;A	W,S;a6:I	L,S;AF	a8;C	2(U),W;A	W,W;V(W)(F*1),W;C	1(U),Z;A	Z,Z;V(Z)(F*1),Z;u$8,Z;AD	Z,W;I	L,W;AF	a7;C	3(U),S;C(H)(G*1),U;I	S,U;AF	a5;X	G,G;R	a4;a7:A	U,H;V(F)(H*1),G;T$24,J;y	CL,(F)(J*1);t	S,W;A	W,(F)(M*1);A	S,(F)(N*1);R	a4;a8:X	G,G;R	a4

TEXT ·Fn311(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;C-16(H),N;A	N,80(D);C	28(J),N;A(F)(N*1),N;I	N,$1;Q	a5;C	56(J),N;V(F)(N*1),N;T$48,J;A	J,68a;I	N,$4;Q	a0;A	J,N;B(N)(F*1),N;C-8(H),S;B	N,(F)(S*1);R	a2;a0:
A	G,l1+12(FP)
C-8(H),G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;Q	a1;A$9,D;R	a4;a1:B	32(F),H;A	64a,S;C-8(S),L;B(L)(H*1),N;B	F,D
A	l1+12(FP),G
A	68a,J;A	S,H;a2:Al	N,N;Aa	a3;B	D,F;B$-8775337516792518218,D;B	F,J;MULQ	N;AW$19,F;Aq$1000000,F,H;Au	H,N;Aq$1000,N,M;B	J,D;A	G,J;B	F,G;B D,(f);A J,8a;B G,16a;B M,24a;P ·gcasmFwdFn309(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8;R	a7;a3:A$1,J;A$9434711,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;B	D,F;A$1,D;a4:A	D,G;A$1,F;A	68a,J
B	m+0(FP),D
R	a6;a5:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;A$1,G;X	F,F;X	J,J;a6:X	M,M;A	M,H;A	J,N;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8;a7:A	64a,D;A	D,80(F)
d
a8:
d

TEXT ·Fn3125(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);C-8(H),S;B$0,(F)(S*1);A	N,L;B$0,(F)(L*1);C	8(J),U;V(U)(F*1),U;I	U,$6;Y	a0;C	9(J),G;V(G)(F*1),G;K	G,G;Y	a5;A	J,G;A(G)(F*1),G;w(F)(G*1);R	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,56a;A	S,60a;B	L,72a;A	J,S;B	S,64a;A(S)(F*1),J;C	16(J),S;A(S)(F*1),G;T$20,J;q$1,G;C-8(H),M;A	N,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn3134(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;B	32(F),G;K	D,D;Q	a2
A	l0+8(FP),J
C	9(J),H;V(H)(G*1),H;K	H,H;Q	a1;B	F,D;A	56a,H;R	a5;a1:B	64a,H;A(H)(G*1),H;w(G)(H*1);B	F,D;A	56a,H;R	a5;a2:I	D,$4;Q	a3
A	l1+12(FP),J
C	8(J),H;A$4,(G)(H*1);A	60a,H;B(G)(H*1),H;A	J,M;B	H,(G)(M*1);B	F,D;A	56a,H;R	a5;a3:I	D,$5;Q	a4
A	l1+12(FP),J
C	8(J),H;A$5,(G)(H*1);B	72a,H;v(G)(H*1),X0;A	J,H;v	X0,(G)(H*1);B	F,D;A	56a,H;R	a5;a4:B	F,D;A	56a,H
A	l1+12(FP),J
a5:A	H,80(D);A	J,D
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn31340(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),D;T$4,G;A(D)(G*1),G;K	G,G;Y	a0;X	F,F;R	a1;a0:
d
a1:C(F)(M*1),J;C	3(J),J;A	J,J;V(J)(D*1),J;C(F)(M*1),H;K	J,J;Q	a2;A	H,J;A$0,(D)(J*1);R	a4;a2:C(F)(M*1),N;C	2(N),N;A	N,N;C(F)(M*1),S;C	1(S),S;A	S,S;A	H,H;V(N)(D*1),L;V(S)(D*1),U;V(D)(H*1),W;I	J,$255;Y	a3;AV	J,W;C	128(W),Z;AV	J,U;C	128(U),c;AV	J,L;C	128(L),J;q$8,c;C(U)(c*1),U;C	128(U),U;q$8,Z;C(W)(Z*1),W;C	128(W),W;q$8,J;C(L)(J*1),L;C	128(L),L;q$8,U;q$8,W;q$8,L;a3:y	R10B,(D)(H*1);y	R12B,(D)(N*1);y	R11B,(D)(S*1);a4:T$4,F;I	G,F;AO	a1;R	a0

TEXT ·Fn31451(SB),$192-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	48(J),H;A(H)(F*1),N;I	M,N;Y	a9
A	G,l1+12(FP)
A	M,l2+16(FP)
A$2,S;A$1,D;AJ	D,S;C	80(J),L;A(L)(F*1),L;I	L,S;Y	al;K	L,L;Y	ac;C	32(J),L;A(F)(L*1),L;C	68(J),U;A(F)(U*1),U;A	L,W;t	U,L;T$-28,L;Aj$2,L;K	L,L;AI	a0;C	36(J),L;A$99,(F)(L*1);A$1,L;R	ab;a0:C	28(U),Z;I	W,Z;Y	aa;A	N,92a;C	12(U),c;A	L,(F)(c*1);C	4(J),c;C	20(U),G;n(G)(F*1),D;A(F)(c*1),c;A(H)(F*1),M;AA$3,D;z	a2;C	8(J),N;A(F)(N*1),N;AH	c;j	M,c;I	N,c;AC	a1;AD$16,D;Ac	D,(F)(G*1);a1:C	8(U),M;A$0,(F)(M*1);C	16(U),M;A(F)(M*1),M;C(L)(M*1),N;R	a4;a2:C	8(J),Z;A(F)(Z*1),Z;C(M)(c*1),N;C-1(N),N;AS	c;j	N,c;t	M,c;I	Z,c;AC	a3;AD$32,D;Ac	D,(F)(G*1);a3:C-1(L),c;C	8(U),D;A	c,(F)(D*1);C	16(U),c;A(F)(c*1),M;A	M,N;t	L,M;w	M;A	M,(F)(c*1);w	N;C(U)(L*4),Z;C	24(Z),Z;a4:A	Z,L;A(F)(L*1),L;C	24(U),Z;A	L,(F)(Z*1);C	28(J),L;C	64(J),Z;A(Z)(F*1),c;A(F)(L*1),D;K	c,c;Y	a6;C(D)(c*4),G;A	G,G;A(F)(G*1),G;I	G,N;Aa	a5;K	c,c;R	a7;a5:K	c,c;a6:C(D)(c*4),G;A	G,G;A	N,(F)(G*1);a7:Q	a8;A$-1,N;R	bu;a8:A	Z,124a;C(D)(c*4),N;C-4(N),N;A	c,G;R	br;a9:A	M,(F)(H*1);T$44,J;A	G,(F)(J*1);X	D,D
A D,r0+24(FP)
d
aa:X	L,L;ab:K	L,L;Q	b4;ac:C	68(J),L;A(F)(L*1),U;K	U,U;Y	ad;C	12(U),W;A(F)(W*1),W;K	W,W;Y	af;ad:C	32(J),U;A(F)(U*1),W;A	W,(F)(L*1);C	28(W),L;A	L,(F)(U*1);C	28(J),U;A(F)(U*1),U;I	U,L;AO	ae;A$36,S;A$98,L;A$1,U;R	ak;ae:C	12(W),L;A$0,(F)(L*1);A	W,U;af:C	40(J),L;V(F)(L*1),L;C	20(U),W;Ac	L,(F)(W*1);I	S,$1;Q	ag;A	L,Z;AD$8,L;Ac	L,(F)(W*1);C	8(J),L;A(F)(L*1),L;A(H)(F*1),c;C	4(J),G;A(F)(G*1),G;C(G)(c*1),D;C-1(D),D;AS	G;j	D,G;A	G,D;t	c,G;I	L,G;AC	ai;AD$40,Z;Ac	Z,(F)(W*1);R	ai;ag:C	8(J),Z;A(H)(F*1),c;C	4(J),G;A(F)(G*1),G;A(F)(Z*1),Z;C-1(G),D;j	c,D;I	Z,D;AC	ah;AD$16,L;Ac	L,(F)(W*1);ah:AS	G;j	c,G;A	G,D;ai:C	56(J),L;A(F)(L*1),L;C	52(J),W;A(F)(W*1),W;A	J,Z;l	F,Z;E(Z),G;T$16,U;I	D,L;AU	D,L;I	W,L;AU	L,W;A	W,L;Aj	G,W;A	W,(F)(U*1);I	c,L;Y	aj;A$1,D
A	l1+12(FP),G
A	S,L;X	U,U;A$80,S;R	ak;aj:C	44(J),L;A(F)(L*1),L;C	32(J),U;A(F)(U*1),W;A	W,Z;A	L,(F)(Z*1);C	4(W),L;A	L,(F)(U*1);A$1,D
A	l1+12(FP),G
A	S,L;X	U,U;A$80,S;ak:T	J,S;A	S,S;A	L,(F)(S*1);K	U,U;Q	b3;al:
A	J,l0+8(FP)
B	F,176a;A	H,124a;C	56(J),S;C	52(J),L;C	44(J),U;A(F)(S*1),S;A(F)(L*1),L;A(H)(F*1),W;A(F)(U*1),U;A	U,40a;I	M,N;AP	au;I	M,L;Aa	bg;I	W,S;AC	bg;I	M,S;AC	am;C	4(J),N;A(F)(N*1),S;AS	S;j	M,S;am:I	W,L;Aa	an;C	4(J),N;A(F)(N*1),L;C(W)(L*1),N;C-1(N),N;AS	L;j	N,L;an:I	L,W;Q	ao;C	4(J),N;A(F)(N*1),N;C(W)(N*1),L;ao:I	L,S;AC	bg;C	28(J),N;A(F)(N*1),N;C	32(J),Z;A(F)(Z*1),c;A	J,D;l	F,D;E(D),D;t	L,S;A	S,120a;B	D,G;q	G,S;C(c)(S*4),D;C	4(D),D;I	N,D;AB	at;A	Z,116a
A	l1+12(FP),N
I	N,U;Q	ap;C	1(S),G;A	G,L;j$7,G;K	G,G;Y	bl;A	G,D;R	bp;ap:B	G,168a;A	c,56a;A	S,112a;t	U,N;A	N,88a;t	W,L;A	L,72a;t	W,M;A	M,60a;A	c,G;B	G,160a;E	N,D;B	D,152a;E	M,J;B	J,144a;E	L,G;AM	G,D;B D,(f);B J,8a;P ·gcasmH355(SB);B 16a,D;A	40a,G;T	D,G;B	160a,F;B	176a,H;A	G,(H)(F*1);A	56a,F;C	4(F),M;A	112a,N;K	N,N;Y	as;A	G,52a;A	M,68a;A	72a,G;A	88a,F;AV	F,G;A	60a,M;AV	M,D;t	D,G;A	G,64a
A	l0+8(FP),M
T$4,M;A(H)(M*1),H;AV	H,F;A	F,108a;AS	G;A	G,84a;E	H,D;B	152a,G;AM	G,D;B	144a,J;B D,(f);B J,8a;P ·gcasmH355(SB);B 16a,D;A	60a,G;B	D,F;AV	G,D;A	108a,H;t	D,H;A	H,M;AS	H
A	l1+12(FP),N
A	52a,S;I	N,S;A	64a,L;A	84a,U;AU	U,L;AU	H,M;A$1,D;A$-1,H;AU	H,D;B	168a,H;A	120a,U;AA	H,U;AF	aq;A	112a,S;X	Z,Z;A	D,c;A	68a,H;A	S,W;A	52a,J;A	N,D;B	176a,N;R	ar;aq:T	M,L;C(F)(S*1),J;A	56a,H;C	4(H),U;A	112a,S;C-1(S),W;T$8,H;I	G,L;A$0,Z;A	D,c;AJ	Z,D;AJ	Z,G;T	D,J;A	N,D;B	176a,N;A	J,(N)(U*1);t	G,L;ar:I	S,$1;Y	bi;A	c,120a;A	60a,G;R	bk;as:
A	l1+12(FP),D
B	H,N;X	Z,Z;A	M,H;R	bi;at:C	36(J),G;A$98,(F)(G*1);A$1,D
A	l1+12(FP),G
A$1,N;R	bh;au:A	M,N;AS	M;AS	S;I	S,M;AC	b5;A	W,Z;AS	W;AS	L;I	L,W;Aa	b5;I	L,M;Aa	av;C	4(J),c;A(F)(c*1),L;AS	L;j	M,L;av:I	S,W;AC	aw;C	4(J),M;A(F)(M*1),S;A	S,M;t	Z,M;AH	M;AS	S;j	M,S;aw:I	S,W;Q	ax;C	4(J),M;A(F)(M*1),S;t	Z,S;ax:I	S,L;AC	b5;C	28(J),M;A(F)(M*1),M;C	32(J),W;A(F)(W*1),c;A	J,D;l	F,D;E(D),D;t	S,L;A	L,120a;B	D,G;q	G,L;C(c)(L*4),D;C	4(D),D;I	M,D;AB	b2;A	W,116a
A	l1+12(FP),M
I	M,U;Q	ay;C	1(L),G;A	G,S;j$7,G;K	G,G;Y	bb;A	G,D;R	bf;ay:A	c,48a;A	L,112a;B	G,168a;t	U,M;A	M,100a;C(S)(Z*1),G;A	G,108a;t	N,Z;A	Z,104a;A	c,F;B	F,160a;E	M,D;B	D,136a;E	Z,J;B	J,128a;E	G,G;AM	G,D;B D,(f);B J,8a;P ·gcasmH355(SB);B 16a,D;A	40a,G;T	D,G;B	160a,F;B	176a,H;A	G,(H)(F*1);A	48a,F;C	4(F),M;A	112a,N;K	N,N;Y	b1;A	G,44a;A	M,80a;A	108a,G;A	100a,F;AV	F,G;A	104a,M;AV	M,D;t	D,G;A	G,76a
A	l0+8(FP),M
T$4,M;A(H)(M*1),H;AV	H,F;A	F,108a;AS	G;A	G,96a;E	H,D;B	136a,G;AM	G,D;B	128a,J;B D,(f);B J,8a;P ·gcasmH355(SB);B 16a,D;A	104a,G;A	G,F;AV	D,G;A	108a,H;t	G,H;A	H,G;AS	H
A	l1+12(FP),M
A	44a,N;I	M,N;A	76a,S;A	96a,L;AU	L,S;AU	H,G;A$1,H;A$-1,L;AU	L,H;B	168a,L;A	120a,U;AA	L,U;AF	az;A	112a,L;X	Z,Z;A	H,c;A	80a,N;A	L,W;A	44a,J;B	176a,H;R	b0;az:T	G,S;C(D)(N*1),J;A	48a,N;C	4(N),U;A	112a,L;C-1(L),W;T$8,N;I	F,S;A$0,Z;A	H,c;AJ	Z,H;AJ	Z,F;T	H,J;B	176a,H;A	J,(H)(U*1);t	F,S;b0:I	L,$1;Y	b8;A	c,120a;A	104a,F;R	ba;b1:X	Z,Z;A	M,N
A	l1+12(FP),M
R	b8;b2:C	36(J),G;A$98,(F)(G*1);A$1,D
A	l1+12(FP),G
A$1,M;R	b6;b3:
A D,r0+24(FP)
d
b4:
A D,r0+24(FP)
d
b5:X	M,M;b6:K	M,M;Q	b7;A	N,M;R	a9;b7:
A D,r0+24(FP)
d
b8:A	116a,S;A	N,(H)(S*1);A$1,D;A	M,G;B	H,F
A	l0+8(FP),J
A	124a,H
A	l2+16(FP),N
R	b5;b9:t	S,F;T$-2,W;A	F,S;A	104a,F;ba:T	G,S;T	D,J;A	N,L;C	4(N),U;A	U,U;T$8,N;I	F,S;AJ	Z,c;AJ	Z,F;T	c,J;A	J,(H)(L*1);t	F,S;C(S)(G*1),F;T	D,J;A	104a,S;I	S,F;A	120a,L;A	L,c;AJ	Z,L;AJ	Z,S;T	L,J;A	J,(H)(U*1);I	W,$2;Q	b9;R	b8;bb:I	L,$7;z	bd;B	F,H;X	Z,Z;A	c,N;R	b8;bc:T$-8,S;A	G,c;bd:A	c,G;A	M,(F)(G*1);C	28(c),G;A	G,G;A	M,(F)(G*1);C	24(c),G;A	G,G;A	M,(F)(G*1);C	20(c),G;A	G,G;A	M,(F)(G*1);C	16(c),G;A	G,G;A	M,(F)(G*1);C	12(c),G;A	G,G;A	M,(F)(G*1);C	8(c),G;A	G,G;A	M,(F)(G*1);C	4(c),G;A	G,G;A	M,(F)(G*1);C	32(c),G;I	S,$8;Q	bc;B	F,H;X	Z,Z;A	G,N;R	b8;be:AH	G;A	S,c;bf:A	c,S;A	M,(F)(S*1);C	4(c),S;I	G,$1;Q	be;A	L,G;t	D,G;w	G;A	S,c;A	G,S;R	bb;bg:X	N,N;bh:K	N,N;Y	a9
A D,r0+24(FP)
d
bi:A	116a,S;A	H,(N)(S*1);A	D,G;B	N,F
A	l0+8(FP),J
A	124a,H
A	l2+16(FP),M
A$1,D;R	bg;bj:t	S,G;T$-2,W;A	G,L;A	60a,G;bk:C(M)(L*1),S;T	F,J;A	H,L;C	4(H),U;A	U,U;T$8,H;I	G,S;AJ	Z,c;AJ	Z,G;T	c,J;A	J,(N)(L*1);t	G,S;C(S)(M*1),G;T	F,J;A	60a,S;I	S,G;A	120a,L;A	L,c;AJ	Z,L;AJ	Z,S;T	L,J;A	J,(N)(U*1);I	W,$2;Q	bj;R	bi;bl:I	S,$7;z	bn;A	N,D;B	F,N;X	Z,Z;A	c,H;R	bi;bm:T$-8,L;A	G,c;bn:A	c,G;A	N,(F)(G*1);C	28(c),G;A	G,G;A	N,(F)(G*1);C	24(c),G;A	G,G;A	N,(F)(G*1);C	20(c),G;A	G,G;A	N,(F)(G*1);C	16(c),G;A	G,G;A	N,(F)(G*1);C	12(c),G;A	G,G;A	N,(F)(G*1);C	8(c),G;A	G,G;A	N,(F)(G*1);C	4(c),G;A	G,G;A	N,(F)(G*1);C	32(c),G;I	L,$8;Q	bm;A	N,D;B	F,N;X	Z,Z;A	G,H;R	bi;bo:AH	G;A	L,c;bp:A	c,L;A	N,(F)(L*1);C	4(c),L;I	G,$1;Q	bo;A	S,G;t	D,G;w	G;A	L,c;A	G,L;R	bl;bq:AH	c;T$-4,N;A	124a,Z;br:A	N,Z;A(F)(Z*1),Z;I	M,Z;AI	bs;I	c,$1;Q	bq;A	124a,Z;A	G,c;A$-1,N;R	bu;bs:C-1(c),N;K	c,c;AC	bt;A	124a,Z;A	G,c;R	bu;bt:I	M,Z;AP	by;A	124a,Z;A	G,c;bu:C-4(D),G;A	G,(F)(L*1);I	W,G;AF	bv;C	36(J),U;A$98,(F)(U*1);A$1,D
A	l1+12(FP),G
A	l2+16(FP),M
A	92a,N;A$1,L;R	ab;bv:C(D)(N*4),L;w	N;R	bx;bw:T$-4,L;A	M,N;A	G,M;bx:A	L,D;A(F)(D*1),G;A	M,(F)(D*1);C-1(N),M;K	M,M;AI	bw;C	1(c),M;A	M,(F)(Z*1);by:C	76(J),M;A(M)(F*1),N;K	N,N;Q	bz;A	U,(F)(M*1);A	U,D;R	c0;bz:A	U,D;A	N,U;c0:A	D,L;A	W,(F)(L*1);C	4(D),L;A	U,(F)(L*1);C	60(J),L;n(L)(F*1),U;w	U;Ac	U,(F)(L*1);A$1,D
A	l1+12(FP),G
A	l2+16(FP),M
A	92a,N;R	aa

TEXT ·Fn31481(SB),$80-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;C-16(N),S;A	S,80(D);A	H,S;A(S)(F*1),S;T$4,H;C-4(N),L;A(H)(F*1),H;A$0,(F)(L*1);K	S,S;Q	a0;A$6,J;R	a2;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,60a;A	H,64a;A	L,68a;C-4(N),M;A	S,J;A$40,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn30775(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G;A	68a,J;A(J)(G*1),J;K	J,J;Y	a1;B	F,D;A	60a,N;R	a2;a1:C	32(D),H;B$0,(G)(H*1);A	64a,M;A	M,N;A	D,S
A	l0+8(FP),L
A	L,L;C	16(D),U
A	l1+12(FP),W
A	W,W;C	24(D),Z;B$0,(G)(Z*1);B$0,(G)(U*1);C	8(D),c;B$0,(G)(c*1);B$0,(G)(S*1);A$3,(G)(H*1);B(N)(G*1),H;B	H,(G)(S*1);B(L)(G*1),H;B	H,(G)(U*1);B(W)(G*1),H;B	H,(G)(Z*1);C	36(D),H;T$8,M
A	l2+16(FP),S
A	S,S;B(S)(G*1),L;B	L,(G)(c*1);A(M)(G*1),L;A	L,(G)(H*1);A	D,(G)(M*1);B(S)(G*1),H;B	H,(G)(N*1);B	F,D;A	60a,N;X	J,J;a2:A	N,80(D);A	J,D
A D,r0+24(FP)
d
a3:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn31489(SB),$72-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),F;C-64(F),S;B	32(D),L;A	S,80(D);K	G,G;Q	a0;A$6,G;R	aa;a0:K	J,J;Q	a1;A$6,G;R	aa;a1:K	M,M;Q	a2;A$6,G;R	aa;a2:
B	D,m+0(FP)
A	F,48a;C-44(F),S;A	G,(L)(S*1);C-52(F),S;A	N,(L)(S*1);C-56(F),N;A	H,(L)(N*1);C-16(F),H;A	J,(L)(H*1);C-20(F),H;A$20209,(L)(H*1);C-24(F),H;A$20210,(L)(H*1);A	M,H;B	H,56a;A(H)(L*1),H;C-40(F),M;A	H,(L)(M*1);C-56(F),J;A	J,52a;A$47,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15006(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;K	D,D;Y	a3;B	F,D;A	48a,F;A$6,G;R	aa;a3:B	F,D;A	52a,J;A$4,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn15008(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;I	D,$1;Y	a5;A	D,44a;B	F,D;A	52a,J;B D,(f);A J,8a;P ·gcasmFwdFn15010(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;A	44a,F;K	F,F;Y	a4;B	32(G),J;R	a8;a4:B	G,D;A	48a,F;A$10,G;R	aa;a5:B	32(F),G;A	48a,H;T$-36,H;A(H)(G*1),H;B	56a,M;A	H,(G)(M*1);B	F,D;A	52a,J;B D,(f);A J,8a;P ·gcasmFwdFn15010(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:X	D,D
A D,r0+32(FP)
d
a7:B	32(G),J;A	D,F;a8:C	5(F),H;I	H,$7;AB	a9;B	G,D;A	48a,F;X	G,G;R	aa;a9:B	·_consts+1712(SB),H;T	H,F;V(J)(F*1),F;B	G,D;A	F,G;A	48a,F;aa:A	F,80(D);A	G,D
A D,r0+32(FP)
d

TEXT ·Fn31519(SB),$16-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),D;C	68(J),F;y$1,(D)(F*1);C	64(J),F;A$0,(D)(F*1);C	8(J),F;A	H,(D)(F*1);C	4(J),F;A	G,(D)(F*1);T$100,G;A(G)(D*1),G;A	J,F;A	G,(D)(F*1);K	H,H;Y	a0;C	156(H),G;A	G,4a;A(G)(D*1),F;A(F)(D*1),F;C	12(J),H;A	F,(D)(H*1);C	20(J),H;C	56(F),S;A	S,(D)(H*1);C	16(J),H;C	20(F),S;A	S,(D)(H*1);C	48(F),H;C	28(F),S;C	64(F),L;C	52(F),U;C	88(F),W;C	20(F),Z;A$0,(D)(Z*1);C	56(F),c;C	36(F),G;A$0,(D)(G*1);A$0,(D)(H*1);B(S)(D*1),H;B	H,(D)(L*1);A(U)(D*1),H;A	H,(D)(W*1);B(Z)(D*1),H;B	H,(D)(c*1);B(D)(G*1),G;C	72(F),H;B	G,(D)(H*1);C	44(F),G;B(G)(D*1),G;T$80,F;B	G,(D)(F*1);C	72(J),G;A$0,(D)(G*1);C	40(M),F;A(D)(F*1),F;A(F)(D*1),F;C	76(J),H;A	F,(D)(H*1);K	N,N;Y	a0;A	4a,F;A(F)(D*1),F;T$36,F;A(D)(F*1),F;A	F,(D)(G*1);a0:C	40(J),G;B$0,(D)(G*1);C	32(J),G;B$0,(D)(G*1);C	24(J),G;B$0,(D)(G*1);B	·_consts+1720(SB),G;B(G)(D*1),G;C	80(J),F;B	G,(D)(F*1);B	·_consts+1728(SB),G;B(G)(D*1),G;C	88(J),F;B	G,(D)(F*1);B	·_consts+1736(SB),G;B(G)(D*1),G;C	96(J),F;B	G,(D)(F*1);B	·_consts+1744(SB),G;B(G)(D*1),G;C	104(J),F;B	G,(D)(F*1)
d

TEXT ·Fn31682(SB),$32-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	ad;a0:B	32(D),H;C-32(N),M;A	M,80(D);A	J,M;A(M)(H*1),M;T$-4,M;A	M,M;A(M)(H*1),M;T$4,M;A(H)(M*1),M;A	G,N;A(N)(H*1),N;T$-4,N;A	N,N;A(N)(H*1),N;T$4,N;A(H)(N*1),N;I	N,M;Y	a1;B	D,H;X	D,D;R	a9;a1:C	140(G),M;V(M)(H*1),M;C	140(J),N;V(N)(H*1),N;X	N,M;I	M,$15;AB	a2;B	D,H;X	D,D;R	a9;a2:C	141(G),M;n(M)(H*1),M;C	141(J),N;n(N)(H*1),N;X	N,M;K$127,M;Y	a3;B	D,H;X	D,D;R	a9;a3:K$1920,M;Y	a4;B	D,H;X	D,D;R	a9;a4:C	143(J),N;V(N)(H*1),N;C	143(G),S;V(S)(H*1),S;I	S,N;Y	a5;B	D,H;X	D,D;R	a9;a5:K$30720,M;Y	a6;B	D,H;X	D,D;R	a9;a6:C	144(J),M;A(H)(M*1),M;C	144(G),N;A(H)(N*1),N;I	N,M;Y	a7;B	D,H;X	D,D;R	a9;a7:C	148(J),M;A(H)(M*1),M;C	148(G),N;A(H)(N*1),N;I	N,M;Y	a8;B	D,H;X	D,D;R	a9;a8:C	136(J),M;A(M)(H*1),J;C	136(G),M;A	J,N;A(N)(H*1),N;T$12,N;l	H,N;E(N),N;B	64(D),S;A(M)(H*1),G;k	S,N;AB	ac;B	56(D),H;AE$4,N;B(H)(N*1),M;B	8(H)(N*1),F;B	Ty0(SB),H;k	M,H;Q	ab
B	D,m+0(FP)
B(F),H;P	H
B	m+0(FP),H
I	40(H),$0;Q	aa;a9:T$32,80(H)
A D,r0+16(FP)
d
aa:X	D,D
A D,r0+16(FP)
d
ab:B	M,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:AT	D,D;R	ad

TEXT ·Fn31738(SB),$120-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	96(D),N;A	F,S;t	N,F;I	F,$65536;AI	a0;P Hp16(SB);R	bb;a0:B	32(D),F;C-240(S),N;A	N,80(D);A	H,L;A(L)(F*1),F;K	F,F;AP	a1;X	G,G;R	b5;a1:
B	D,m+0(FP)
A	H,l3+20(FP)
A	S,92a;A	N,88a;B	L,104a;A	G,J;A$25987672,G;A$25987892,M;X	H,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	b6;A	D,84a;A	92a,J;T$-36,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn34399(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	b6;A	D,80a;A	92a,J;T$-72,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn34399(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	b6;B	32(G),H;A	84a,J;A	J,M;A(M)(H*1),N;T$48,N;l	N,H;E(H),H;B	64(G),N;k	N,H;AB	ba;B	56(G),N;AE$4,H;B(H)(N*1),S;B	8(H)(N*1),F;B	Ty0(SB),H;k	S,H;Q	b9;A	D,76a;B	M,96a;B(F),H;B	G,D;A	80a,G;r$-40;P	H;r$40
B	m+0(FP),D
I	40(D),$0;Q	b6;B	32(D),H;B	96a,M;A(M)(H*1),M;T$44,M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	b8;B	56(D),M;AE$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),J;k	N,J;Q	b7;B(F),H;A	84a,J;A	76a,G;r$-40;P	H;r$40
B	m+0(FP),D
I	40(D),$0;Q	b6;A	80a,J;A$25829667,G;A	88a,M;A$157,H
A	l3+20(FP),N
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn34420(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;Q	b6;B	32(D),F;B	104a,H;A(H)(F*1),F;K	F,F;AP	a2;X	G,G;R	b4;a2:A	88a,J;A$25833292,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	a3;X	F,F;R	ak;a3:
B	m+0(FP),D
A	88a,J;A$8905990,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	a4;A$1,F;R	ak;a4:
B	m+0(FP),D
A	88a,J;A$8460865,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	a5;A$2,F;R	ak;a5:
B	m+0(FP),D
A	88a,J;A$9107744,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	a6;A$3,F;R	ak;a6:
B	m+0(FP),D
A	88a,J;A$8766385,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	a7;A$4,F;R	ak;a7:
B	m+0(FP),D
A	88a,J;A$8796923,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	a8;A$5,F;R	ak;a8:
B	m+0(FP),D
A	88a,J;A$9114130,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	a9;A$6,F;R	ak;a9:
B	m+0(FP),D
A	88a,J;A$8436115,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	aa;A$7,F;R	ak;aa:
B	m+0(FP),D
A	88a,J;A$8905932,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ab;A$8,F;R	ak;ab:
B	m+0(FP),D
A	88a,J;A$8766600,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ac;A$9,F;R	ak;ac:
B	m+0(FP),D
A	88a,J;A$9113292,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ad;A$10,F;R	ak;ad:
B	m+0(FP),D
A	88a,J;A$9113940,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ae;A$11,F;R	ak;ae:
B	m+0(FP),D
A	88a,J;A$8779679,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	af;A$12,F;R	ak;af:
B	m+0(FP),D
A	88a,J;A$9423714,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ag;A$13,F;R	ak;ag:
B	m+0(FP),D
A	88a,J;A$8817723,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ah;A$14,F;R	ak;ah:
B	m+0(FP),D
A	88a,J;A$9150156,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ai;A$15,F;R	ak;ai:
B	m+0(FP),D
A	88a,J;A$9152365,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	aj;A$16,F;R	ak;aj:
B	m+0(FP),D
A	88a,J;A$9149731,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;A$17,F;A$-1,H;s	H,F;ak:I	F,$-1;Q	al
B	m+0(FP),D
X	G,G;R	b4;al:
B	m+0(FP),D
A	88a,J;A$25833292,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	am;X	F,F;R	b3;am:
B	m+0(FP),D
A	88a,J;A$8905990,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	an;A$1,F;R	b3;an:
B	m+0(FP),D
A	88a,J;A$8460865,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ao;A$2,F;R	b3;ao:
B	m+0(FP),D
A	88a,J;A$9107744,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ap;A$3,F;R	b3;ap:
B	m+0(FP),D
A	88a,J;A$8766385,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	aq;A$4,F;R	b3;aq:
B	m+0(FP),D
A	88a,J;A$8796923,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ar;A$5,F;R	b3;ar:
B	m+0(FP),D
A	88a,J;A$9114130,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	as;A$6,F;R	b3;as:
B	m+0(FP),D
A	88a,J;A$8436115,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	at;A$7,F;R	b3;at:
B	m+0(FP),D
A	88a,J;A$8905932,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	au;A$8,F;R	b3;au:
B	m+0(FP),D
A	88a,J;A$8766600,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	av;A$9,F;R	b3;av:
B	m+0(FP),D
A	88a,J;A$9113292,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	aw;A$10,F;R	b3;aw:
B	m+0(FP),D
A	88a,J;A$9113940,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ax;A$11,F;R	b3;ax:
B	m+0(FP),D
A	88a,J;A$8779679,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	ay;A$12,F;R	b3;ay:
B	m+0(FP),D
A	88a,J;A$9423714,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	az;A$13,F;R	b3;az:
B	m+0(FP),D
A	88a,J;A$8817723,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	b0;A$14,F;R	b3;b0:
B	m+0(FP),D
A	88a,J;A$9150156,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	b1;A$15,F;R	b3;b1:
B	m+0(FP),D
A	88a,J;A$9152365,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;Q	b2;A$16,F;R	b3;b2:
B	m+0(FP),D
A	88a,J;A$9149731,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34287(SB);E 16a,D;K	D,D;A$17,F;A$-1,H;s	H,F;b3:
B	m+0(FP),D
A	F,J;A	76a,G
A	l3+20(FP),M
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn31656(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	b6;A	D,G;B	F,D;b4:A	G,72a;A	76a,J;B D,(f);A J,8a;P ·gcasmFwdFn34397(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	b6;A	80a,J;B D,(f);A J,8a;P ·gcasmFwdFn34397(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	b6;B	G,D;A	92a,S;A	72a,G;b5:A	S,80(D);A	G,D
A D,r0+24(FP)
d
b6:X	D,D
A D,r0+24(FP)
d
b7:B	N,D;B	Ty3(SB),G;P	Tsig(SB);b8:P	Tbnd(SB);b9:B	S,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ba:P	Tbnd(SB);bb:R	bb

TEXT ·Fn3215(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),G;A	96(D),F;A	G,H;t	F,G;I	G,$65536;AI	a0;P Hp16(SB);R	a6;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,76a;B	32(D),G;C-32(H),F;A	F,64a;A	F,80(D);C-1(H),F;A	F,72a;y$0,(G)(F*1);C-8(H),F;A	F,68a;A$0,(G)(F*1);X	J,J;B D,(f);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),F
A	l0+8(FP),N
C	28(N),S;A(S)(F*1),J;C	24(N),S;V(F)(S*1),S;B	·_consts+80(SB),L;A(L)(F*1),L;A	76a,U;C-28(U),W;A	L,(F)(W*1);A	64a,H;A	H,L;C-8(U),W;A	W,(F)(L*1);C-24(U),L;AH	U;A	U,(F)(L*1);C	16(N),F;I	S,$8;A$0,G;Am	F,G;A$9140414,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a2;I	D,$-1;Y	a3;B	32(F),G;A	68a,H;A(G)(H*1),H;A(H)(G*1),J;A	J,60a;T$-32,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),H;A	60a,N;T$-24,N;A	N,N;A(N)(H*1),J;K	J,J;Y	a1;A	J,M;A(M)(H*1),M;T$52,M;l	H,M;E(M),M;B	64(D),N;A	72a,S;l	S,H;k	N,M;AB	a5;B	56(D),N;AE$4,M;B(N)(M*1),S;B	8(N)(M*1),F;B	Ty7(SB),M;k	S,M;Q	a4;AK(H),G;B(F),H;r$-32;P	H;r$32
B	m+0(FP),H
I	40(H),$0;Q	a2;B	H,F;R	a3;a1:X	J,J;A$8656298,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
d
a3:A	76a,D;A	D,80(F)
d
a4:B	S,D;B	M,J;B	Ty3(SB),G;P	Tsig(SB);a5:P	Tbnd(SB);a6:R	a6

TEXT ·Fn32339(SB),$72-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;A	96(D),S;A	N,L;t	S,N;I	N,$65536;AI	a0;P Hp16(SB);R	ab;a0:B	32(D),N;C-16(L),S;A	S,80(D);C	208(J),S;V(N)(S*1),S;K	S,S;Y	a1;A	H,G;A$65804,(N)(G*1);X	G,G;R	a5;a1:C-8(L),S;B$-4294967296,U;B	U,(N)(S*1);C-12(L),U;A$25935596,(N)(U*1);A	J,U;A(U)(N*1),U;T$92,U;l	U,N;E(N),N;B	64(D),U;k	U,N;AB	aa;B	56(D),U;AE$4,N;B(U)(N*1),W;B	8(U)(N*1),F;B	Ty6(SB),N;k	W,N;Q	a9
B	D,m+0(FP)
A	H,l3+20(FP)
A	L,60a;A	S,56a;B(F),N;C-12(L),S;A	M,H;A	S,M;r$-24;P	N;r$24
B	m+0(FP),N
I	40(N),$0;Q	a6;B	32(N),G;A	56a,F;A(G)(F*1),F;K	F,F;Q	a4
A	l3+20(FP),F
A	F,F;A$6,(G)(F*1);K	D,D;Q	a2;X	D,D;R	a4;a2:C-4(D),F;A	F,F;A(F)(G*1),G;K	G,G;Y	a3;A	D,52a;C(G)(G*2),G;u$5,G;C(G)(D*1),G;C-96(G),G;R	a8;a3:C-8(D),J;B	N,D;B D,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),G
I	40(G),$0;Q	a6;B	G,N;X	D,D;a4:A	60a,L;A	D,G;B	N,D;a5:A	L,80(D);A	G,D
A D,r0+24(FP)
d
a6:X	D,D
A D,r0+24(FP)
d
a7:A	48a,F;T$-96,F;B	G,N;A	F,G;a8:A	G,48a;B	N,D;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn32044(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;A	52a,J;I	D,J;Q	a7;A	J,D;B	G,N;R	a3;a9:B	W,D;B	N,J;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:AT	D,D;R	ab

TEXT ·Fn32522(SB),$88-24
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;A	96(D),S;A	N,L;t	S,N;I	N,$65536;AI	a0;P Hp16(SB);R	a9;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	L,76a;B	32(D),N;C-128(L),S;A	S,80(D);C	780(J),U;A(U)(N*1),U;K	U,U;Y	a1;A	U,W;A(W)(N*1),W;T$8,W;l	W,N;E(N),N;B	64(D),W;k	W,N;AB	a8;B	56(D),W;AE$4,N;B(W)(N*1),Z;B	8(W)(N*1),F;B	Ty12(SB),N;k	Z,N;Q	a7
A	G,l1+12(FP)
A	S,68a;B(F),N;A	U,J;r$-24;P	N;r$24
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),N
A	l1+12(FP),G
A	l0+8(FP),J
A	68a,S;a1:C	776(J),F;A(F)(N*1),F;A	F,56a;A	S,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn32395(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;A	D,64a
A	l2+16(FP),J
T$96,J;A	D,G
A	l3+20(FP),M
B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn32696(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A	56a,G;K	G,G;Q	a2;A$5,G;R	a4;a2:B	32(D),F
A	l3+20(FP),H
A	H,H;A(F)(H*1),F;K	F,F;AP	a3;A$5,G;R	a4;a3:A	76a,J;T$-64,J;A	J,72a;A	64a,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn33117(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A	72a,J;B D,(f);A J,8a;P ·gcasmFwdFn33534(SB);E 16a,D;A	D,52a
B	m+0(FP),D
A	72a,J;B D,(f);A J,8a;P ·gcasmFwdFn35521(SB);E 16a,D;A	52a,G;K	G,G;A$5,F;AU	F,G
B	m+0(FP),D
I	40(D),$0;Q	a5;a4:A	G,60a;A	64a,J;B D,(f);A J,8a;P ·gcasmFwdFn32393(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:
d
a6:B	32(G),D
A	l2+16(FP),F
C	180(F),J;A	60a,H;C(H)(H*2),H;u$5,H
A	l0+8(FP),M
C(H)(M*1),H;C	8(H),H;A	H,(D)(J*1);C	784(M),J;A(J)(D*1),J;T$176,F;A	J,(D)(F*1);A	76a,D;A	D,80(G)
d
a7:B	Z,D;B	N,J;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:R	a9

TEXT ·Fn32528(SB),$48-24
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;A	96(D),S;A	N,L;t	S,N;I	N,$65536;AI	a0;P Hp16(SB);R	ad;a0:B	32(D),N;C-32(L),S;A	S,80(D);C	148(J),S;A(S)(N*1),S;A	S,L;A(L)(N*1),L;T$8,L;l	L,N;E(N),N;B	64(D),L;k	L,N;AB	ac;B	56(D),L;AE$4,N;B(N)(L*1),U;B	8(N)(L*1),F;B	Ty12(SB),N;k	U,N;Q	ab
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B(F),N;A	S,J;P	N
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),H
A	l0+8(FP),M
C	104(M),N;A(N)(H*1),S;K	S,S;AP	a1;A	N,36a;X	G,G;X	F,F;X	J,J;R	a4;a1:
A	l3+20(FP),G
A	G,G;A(H)(G*1),F;K	F,F;AC	a2;A$5,(H)(G*1);a2:T$32,80(D)
d
a3:A	32a,G;T$12,G;A	28a,J;T$4,J;B	H,D;B	N,H;A	M,F
A	l0+8(FP),M
A	S,N;a4:C	144(M),S;A(S)(H*1),S;T	G,S;A	S,L;A(H)(L*1),L;T$16,L;l	L,H;E(H),H;B	64(D),L;k	L,H;AB	aa;B	56(D),L;AE$4,H;B(H)(L*1),U;B	8(H)(L*1),H;B	Ty0(SB),L;k	U,L;Q	a9;A	G,32a;A	J,28a;A	F,24a;B(H),M
A	l2+16(FP),G
T$336,G;A	S,J;B	H,F;P	M
B	m+0(FP),H
I	40(H),$0;Q	a6;B	32(H),N;K	D,D;Q	a5;A	24a,M;w	M;A	36a,S;A(S)(N*1),L;I	L,M;AC	a3;B	H,D;B	N,H;R	a1;a5:
A	l0+8(FP),S
T$100,S;A(S)(N*1),S;A	28a,L;T	L,S;A	S,S;A(N)(S*1),J;A	J,S;A(N)(S*1),S;T$8,S;l	S,N;E(N),N;B	64(H),S;k	S,N;AB	a8;B	56(H),S;AE$4,N;B(N)(S*1),D;B	8(N)(S*1),F;B	Ty12(SB),N;k	D,N;Q	a7;B(F),N;B	H,D
A	l1+12(FP),G
A	l2+16(FP),M
A	l3+20(FP),H
P	N
B	m+0(FP),N
I	40(N),$0;Q	a6;B	N,D;R	a2;a6:
d
a7:B	N,J;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	U,D;B	L,J;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	U,D;B	N,J;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:AT	D,D;R	ad

TEXT ·Fn33035(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;A(H)(F*1),H;T$-4,H;A	H,H;A(H)(F*1),H;T$4,H;A(F)(H*1),H;A	G,M;A(M)(F*1),M;T$-4,M;A	M,M;A(M)(F*1),M;T$4,M;A(F)(M*1),M;I	M,H;Q	a5;C	16(J),H;A(H)(F*1),H;C	16(G),M;A(M)(F*1),M;I	M,H;Q	a4;C	360(J),M;A(F)(M*1),M;C	360(G),N;A(F)(N*1),N;I	N,M;Q	a3;C	368(J),M;A(F)(M*1),M;C	368(G),N;A(F)(N*1),N;I	N,M;Q	a2;C	372(J),M;V(M)(F*1),M;C	372(G),N;V(N)(F*1),N;I	N,M;Q	a1;K	H,H;AP	a0;T$24,G;T$24,J;A(G)(F*1),G;A(J)(F*1),J;AH	H;R	a8;a0:A$1,D;R	a6;a1:X	D,D;R	a6;a2:X	D,D;R	a6;a3:X	D,D;R	a6;a4:X	D,D;R	a6;a5:X	D,D;a6:
A D,r0+16(FP)
d
a7:T$8,J;T$8,G;AH	H;a8:A	J,M;B(M)(F*1),M;A	G,N;B(N)(F*1),N;k	N,M;AY	DIB;V	DIB,M;Q	a9;K	H,H;Q	a7;A	M,D;R	a6;a9:A	M,D;R	a6

TEXT ·Fn33054(SB),$88-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	17(J),N;l	F,N;AK(N),N;K	N,N;Y	a6
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
Aa	a4;C	20(J),N;I	M,G;Y	a2;C	28(J),S;A(S)(F*1),S;A	S,L;A(L)(F*1),L;I	G,L;Aa	a9;C	36(J),L;A(L)(F*1),L;C-1(L),U;I	L,$2;Aa	a1;C(S)(L*4),L;C-8(L),L;A	L,L;A(L)(F*1),L;I	L,G;AP	a0;A	U,L;q$1,U;K	U,U;Y	ae;X	W,W;R	ah;a0:A	U,L;R	ae;a1:A	U,L;R	ae;a2:A	N,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35425(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;Q	a3;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
R	a6;a3:A$1,D
A D,r0+24(FP)
d
a4:I	H,$192;Y	a5;T$20,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn35404(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a8
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
R	a6;a5:A$1,D
A D,r0+24(FP)
d
a6:B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn33055(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8;B	32(F),G;a7:
A	l0+8(FP),F
T$640,F;A(F)(G*1),G;K	G,G;SETLE	CL;V	CL,D
A D,r0+24(FP)
d
a8:X	D,D
A D,r0+24(FP)
d
a9:I	M,L;SETLT	DL;V	DL,F;aa:K	F,F;Q	a6;A	N,68a;T$172,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn35437(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;A	D,J;A	68a,G;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35444(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8;B	32(F),G;B	G,72a
A	l0+8(FP),F
T$188,F;A(F)(G*1),D;A$2,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D;K	D,D;AC	ab;B	72a,G;R	a7;ab:A	D,60a;X	G,G;B	72a,F;R	ad;ac:A	F,G;B	N,F;ad:A	G,64a
A	l0+8(FP),J
C	180(J),N;A(N)(F*1),N;C(N)(G*8),S;A	S,S;A(S)(F*1),S;C(N)(G*8),N;C	4(N),N;A	N,N;A(N)(F*1),M;AH	M
B	m+0(FP),D
A	S,G
A	l3+20(FP),H
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn33055(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;A	64a,F;w	F;B	32(D),N;A	60a,S;I	S,F;Q	ac;B	N,G;R	a7;ae:AA$0,L;z	af;X	F,F;R	aa;af:C(S)(L*4),S;A	S,S;A(S)(F*1),L;R	a9;ag:A	U,Z;A	L,U;A	Z,L;ah:C(S)(U*4),Z;A	Z,Z;A(Z)(F*1),Z;I	Z,G;AC	ai;A	U,W;ai:AC	aj;A	L,U;aj:C(W)(U*1),L;q$1,L;I	W,L;Q	ag;A	U,L;R	ae

TEXT ·Fn33095(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;t	H,F;B	32(D),H;I	F,$65536;Aa	ak;C-32(M),F;A	F,80(D);I	G,J;Y	aj;A	J,F;A(F)(H*1),F;T$-4,F;A	F,F;A(F)(H*1),F;T$4,F;A(H)(F*1),F;A	G,M;A(M)(H*1),M;T$-4,M;A	M,M;A(M)(H*1),M;T$4,M;A(M)(H*1),M;I	M,F;Q	ai;C	80(G),F;V(F)(H*1),F;K	F,F;Q	a0;A$9844351,F;R	a2;a0:I	F,$1;Q	a1;C	95(G),F;R	a2;a1:I	F,$2;Q	ah;C	104(G),M;A(M)(H*1),M;T$4,M;A(M)(H*1),M;K	M,M;A$9844351,F;s	M,F;a2:
A	J,l0+8(FP)
A	G,l1+12(FP)
C	80(J),M;V(M)(H*1),M;K	M,M;Q	a3;A$9844351,H;R	a5;a3:I	M,$1;Q	a4;C	95(J),H;R	a5;a4:I	M,$2;Q	ah;C	104(J),M;A(M)(H*1),M;T$4,M;A(M)(H*1),M;K	M,M;A$9844351,H;s	M,H;a5:
B	D,m+0(FP)
A	F,J;A	H,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;K	D,D;Q	ag
A	l0+8(FP),J
C	112(J),H
A	l1+12(FP),N
C	112(N),S
B	m+0(FP),D
B	32(D),L;I	S,H;Y	af;C	116(J),H;A(H)(L*1),H;C	116(N),S;A(S)(L*1),S;I	S,H;Q	ae;C	124(J),H;n(H)(L*1),H;AA$0,H;z	a6;C	124(N),H;n(L)(H*1),H;AA$0,H;AF	a9;X	G,G;R	ao;a6:C	124(N),S;n(L)(S*1),S;AA$0,S;z	a7;X	G,G;R	ao;a7:C	128(J),U;A(L)(U*1),U;C	128(N),W;A(L)(W*1),W;Af	H,M;A	M,H;q$5,H;Af	S,S;A	S,Z;q$5,S;K	M,M;AU	U,H;K	Z,Z;AU	W,S;I	S,H;Y	a8;X	G,G;R	ao;a8:C	136(N),F;A(F)(L*1),G;T$120,J;C	126(N),F;K$2,Z;s	F,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn35533(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ad;B	F,D
A	l0+8(FP),J
A	l1+12(FP),N
B	H,L;a9:C	192(J),H;A(L)(H*1),H;C	192(N),M;A(L)(M*1),M;I	M,H;Q	ac;K	H,H;AP	ab;C	184(J),M;A(M)(L*1),M;A(M)(L*1),M;C	184(N),S;A(S)(L*1),S;A(S)(L*1),S;I	S,M;Y	aa;X	G,G;R	b2;aa:A$1,G;R	ao;ab:A$1,G;R	ao;ac:X	G,G;R	ao;ad:B	F,D
A	l0+8(FP),J
A	l1+12(FP),N
B	H,L;X	G,G;R	ao;ae:X	G,G;R	ao;af:A$1,G;R	ao;ag:
B	m+0(FP),D
X	G,G;R	am;ah:P Hp16(SB);R	an;ai:X	G,G;R	am;aj:A$1,G;R	am;ak:P Hp16(SB);al:AT	D,D;R	al;am:T$32,80(D);A	G,D
A D,r0+16(FP)
d
an:R	an;ao:K	G,G;Q	ap;X	G,G;R	am;ap:C	212(J),H;A(L)(H*1),H;C	212(N),M;A(L)(M*1),G;K	H,H;AY	DIB;V	DIB,M;K	G,G;AR	R9B;V	R9B,S;I	M,S;Q	aq;X	G,G;R	am;aq:K	H,H;Y	as;A	H,M;A(L)(M*1),M;T$12,M;l	L,M;E(M),M;B	64(D),S;k	S,M;AB	b0;B	56(D),S;AE$4,M;B(M)(S*1),L;B	8(M)(S*1),F;B	Ty0(SB),M;k	L,M;Q	az;B(F),M;A	H,J;r$-32;P	M;r$32
B	m+0(FP),H
I	40(H),$0;Q	av;K	D,D;Q	ar;B	H,D;X	G,G;R	am;ar:B	32(H),L;B	H,D
A	l0+8(FP),J
A	l1+12(FP),N
as:C	228(J),H;A(H)(L*1),J;C	228(N),H;A(H)(L*1),G;K	G,G;AY	SIB;V	SIB,H;K	J,J;AY	DIB;V	DIB,M;X	H,M;K	M,M;AY	SIB;V	SIB,H;K	J,J;Q	at;A	H,G;R	am;at:K	G,G;Q	au;A	H,G;R	am;au:A	J,H;A(L)(H*1),H;T$12,H;l	L,H;E(H),H;B	64(D),M;k	M,H;AB	ay;B	56(D),M;AE$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;k	N,H;Q	ax;B(F),H;r$-32;P	H;r$32
B	m+0(FP),H
I	40(H),$0;Y	aw;av:X	D,D
A D,r0+16(FP)
d
aw:A	D,G;B	H,D;R	am;ax:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ay:P	Tbnd(SB);az:B	L,D;B	M,J;B	Ty3(SB),G;P	Tsig(SB);b0:P	Tbnd(SB);b1:AH	H;T$16,G;b2:C(G)(M*1),U;A	U,U;A(L)(U*1),U;C(G)(S*1),W;A	W,W;A(L)(W*1),W;I	W,U;Q	b7;C(G)(M*1),U;C	4(U),U;A	U,U;A(L)(U*1),U;C(G)(S*1),W;C	4(W),W;A	W,W;A(L)(W*1),W;I	W,U;Q	b6;C(G)(M*1),U;C	8(U),U;A	U,U;n(U)(L*1),U;C(G)(S*1),W;C	8(W),W;A	W,W;n(W)(L*1),W;I	W,U;Q	b5;C(G)(M*1),U;C	10(U),U;A	U,U;n(U)(L*1),U;C(G)(S*1),W;C	10(W),W;A	W,W;n(W)(L*1),W;I	W,U;Q	b4;C(G)(M*1),U;C	12(U),U;A	U,U;A(L)(U*1),U;C(G)(S*1),W;C	12(W),W;A	W,W;A(L)(W*1),W;I	W,U;Q	b3;I	H,$1;Q	b1;A$1,G;R	ao;b3:X	G,G;R	ao;b4:X	G,G;R	ao;b5:X	G,G;R	ao;b6:X	G,G;R	ao;b7:X	G,G;R	ao

TEXT ·Fn33156(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),H;A	96(D),M;A	H,N;t	M,H;I	H,$65536;AI	a0;P Hp16(SB);R	a8;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);A	J,M;A$25875180,(H)(M*1);C	20(J),M;A(M)(H*1),N;K	N,N;Y	a1;A	M,52a;A	N,J;B D,(f);A J,8a;P ·gcasmFwdFn34825(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),H;A	52a,M;A$0,(H)(M*1)
A	l0+8(FP),J
a1:C	128(J),M;A(M)(H*1),M;K	M,M;Y	a2;A	M,J;B D,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),H
A	l0+8(FP),J
a2:C	132(J),M;A(M)(H*1),M;K	M,M;Y	a3;A	M,N;A(H)(N*1),N;T$4,N;l	N,H;E(H),H;B	64(D),N;k	N,H;AB	a7;B	56(D),N;AE$4,H;B(N)(H*1),S;B	8(N)(H*1),F;B	Ty8(SB),H;k	S,H;Q	a6;B(F),G;A	M,J;r$-24;P	G;r$24
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),H
A	l0+8(FP),J
a3:C	136(J),G;A(G)(H*1),J;B D,(f);A J,8a;P ·gcasmFwdFn35230(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G
A	l0+8(FP),F
T$140,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn35641(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G
A	l0+8(FP),F
T$144,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn35846(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G
A	l0+8(FP),F
C	148(F),H;A(H)(G*1),J;K	J,J;Y	a4;B D,(f);A J,8a;P ·gcasmFwdFn35414(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G
A	l0+8(FP),F
a4:T$152,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn35245(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G
A	l0+8(FP),J
C	156(J),F;A$0,(G)(F*1);T$88,J;B D,(f);A J,8a;P ·gcasmFwdFn34397(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a5
A	l0+8(FP),J
T$24,J;B D,(f);A J,8a;P ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;T$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
d
a5:X	D,D
A D,r0+16(FP)
d
a6:B	S,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:R	a8

TEXT ·Fn33364(SB),$96-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	4(J),H;A(F)(H*1),N;K	N,N;Y	a6
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,76a;C	20(J),H;C	8(J),N;A	N,72a;A(N)(F*1),N;T	N,N;C(M)(G*2),J;A(H)(F*1),G;A	G,64a;I	J,N;AU	N,J;I	J,$200;A$200,G;CMOVLLE	G,J;A	J,56a;B D,(f);A J,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a1;B	32(G),F;K	D,D;Y	a4;A	D,60a;A	64a,H;C	4(H),N;A	N,68a;A(N)(F*1),S
A	l2+16(FP),M
K	M,M;AP	a0;B	F,80a;A	S,52a;C	12(H),N;A(N)(F*1),F;T$12,H;K	S,S;AU	F,H;A	D,J;B	G,D;A	H,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	60a,D
B	m+0(FP),G
B	80a,F;A	64a,H;A	68a,N;A	52a,S;a0:K	S,S;AI	a3;T$12,H;A(H)(F*1),J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Y	a2;a1:X	D,D
A D,r0+24(FP)
d
a2:B	32(G),F;A	68a,G;A(G)(F*1),S;A	60a,D;A	64a,H;A	G,N;a3:C	16(H),G;A	56a,J;A	J,(F)(G*1);C	12(H),G;A	D,(F)(G*1);AD$-2147483648,S;A	S,(F)(N*1);K	D,D;R	a5;a4:A	56a,J;a5:A	76a,G;A	D,(F)(G*1);AR	CL;A$0,H;s	J,H;A	72a,J;A	H,(F)(J*1);V	CL,D
A D,r0+24(FP)
d
a6:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn33445(SB),$104-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,76a;C-64(H),M;A	M,80(D);T$-52,H;A	H,84a;A$0,(F)(H*1);A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn35390(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),F
A	l1+12(FP),H
A	H,M;A(M)(F*1),N;K	N,N;AP	a0;X	D,D;R	a5;a0:A	D,68a;B	M,88a;A	76a,J;C-40(J),H;y$0,(F)(H*1);C-44(J),H;A$0,(F)(H*1);C-48(J),H;A	H,80a;A$25883376,(F)(H*1);T$-36,J;B	G,D
A	l0+8(FP),G
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34402(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;A	D,64a;A	76a,G;C-48(G),S;C-52(G),H;B	F,D;A	68a,J;A	S,G;X	M,M
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn31671(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	80a,F;A$25883376,(G)(F*1);A	64a,J;B D,(f);A J,8a;P ·gcasmFwdFn34397(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;B	88a,F;A(F)(G*1),G;K	G,G;AP	a1;B	D,G;X	D,D;R	a5;a1:A$564,J;B D,(f);A J,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),F;A	84a,H;A(H)(F*1),J;K	D,D;Y	a2;A	D,72a;C	16(J),F;A	D,J;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn33453(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	84a,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn34825(SB)
B	m+0(FP),G
I	40(G),$0;Q	a3;A	72a,D;R	a5;a2:B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn34825(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:X	D,D
A D,r0+16(FP)
d
a4:B	32(G),F;B	88a,J;A$7,(F)(J*1);X	D,D;a5:A	76a,F;A	F,80(G)
A D,r0+16(FP)
d

TEXT ·Fn33511(SB),$192-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
AQ	AL,(D);K	N,N;AP	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
B	32(D),F;X	L,L;X	U,U;A$-1,W;R	a2;a0:AS	G;A	G,D
A D,r0+32(FP)
d
a1:C	64(Z),M
A	l3+20(FP),H
A	c,N
A	l5+28(FP),S
A	G,L;A	F,U
A	l1+12(FP),G
B	J,F
A	l0+8(FP),J
a2:A	80(D),Z;C-16(Z),c;A	c,80(D);C-4(Z),c;A$0,(F)(c*1);C-8(Z),c;A$0,(F)(c*1);C-12(Z),S;A$0,(F)(S*1);C	4(J),H;A	H,164a;l	F,H;Af(H),H;K$17,H;Y	a3;B	D,176a;X	D,D;A	D,92a;B	176a,D;R	a5;a3:AA$1,H;z	a4;C	6(J),N;A	N,92a
A	l4+24(FP),N
R	a5;a4:C	16(J),N;A(F)(N*1),N;A	N,92a
A	l4+24(FP),N
a5:A	c,160a;A	S,156a;A	H,152a;A	L,96a;A	W,128a;A	U,104a;T$8,J;A	J,148a;A(J)(F*1),J;q$5,H;C	4(M),N;A	N,144a;n(N)(F*1),W;Af	W,U;A	152a,c;K	c,c;AU	J,H;K$17,W;Y	a6;X	W,W;R	a8;a6:AA$1,U;z	a7;C	6(M),W;R	a8;a7:C	16(M),c;A(F)(c*1),W;a8:A	Z,120a;A	M,112a;C	8(M),c;A	c,140a;A(c)(F*1),F;A	U,c;q$5,U;A	W,J;A	92a,W;C(W)(G*2),W;t	G,H;C-8(Z),S;C-12(Z),L;T$-4,Z;K	c,c;AU	F,U;A	H,G;A	J,M;A	U,H;X	N,N;A	Z,U;A	W,J;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;A U,36a;P ·gcasmFwdFn35747(SB);E 40a,D
B	m+0(FP),D
B	32(D),F;A	144a,W;l	F,W;Af(W),W;A	156a,Z;A(Z)(F*1),Z;A	140a,c;A(c)(F*1),c;K	W,W;Aa	a9;A	W,c;q$5,c;a9:I	c,Z;Y	ad;K	c,c;Q	aa;A	112a,Z;X	W,W;R	af;aa:C-1(c),G;I	Z,G;Y	ab;A	112a,Z;X	W,W;R	af;ab:A	112a,Z;C	16(Z),G;A(G)(F*1),G;AA$1,W;z	ac;C	6(Z),G;ac:C(G)(c*2),W;C-2(W),W;A	W,W;n(W)(F*1),W;I	W,$46;Y	ae;X	W,W;R	af;ad:A	112a,Z;ae:A	160a,W;A(W)(F*1),W;af:A	120a,c;A	c,80(D);A	96a,c;C	1(c),G;B	F,J;A	104a,F;I	W,F;AJ	W,F;A	128a,W;AJ	c,W
A	l4+24(FP),c
I	c,G;Q	a1
A	l3+20(FP),G
X	H,H;R	ah;ag:T$64,Z;A	W,c;A	G,H;A	M,W;A	Z,G;ah:A	80(D),S;C-16(S),Z;A	Z,80(D);C-4(S),Z;A$0,(J)(Z*1);C-8(S),Z;A$0,(J)(Z*1);C-12(S),M;A$0,(J)(M*1);A	c,N;A	164a,c;AN(J)(c*1),L;Af(L),L;K$17,L;Y	ai;X	U,U;R	ak;ai:AA$1,L;z	aj
A	l0+8(FP),c
T$6,c;A	c,U;A	164a,c;R	ak;aj:A	W,U
A	l0+8(FP),W
T$16,W;A(J)(W*1),W;B	D,168a;A	W,D;A	U,W;A	D,U;B	168a,D;ak:A	L,152a;A	Z,160a;A	M,156a;A	H,132a;A	W,124a;A	F,100a;A	148a,c;A(J)(c*1),c;q$5,L;C	4(G),N;A	N,144a;n(N)(J*1),W;Af	W,F;A	152a,Z;K	Z,Z;AU	c,L;K$17,W;Y	al;X	W,W;R	an;al:AA$1,F;z	am;C	6(G),W;R	an;am:C	16(G),Z;A(J)(Z*1),W;an:A	S,116a;A	G,108a;C	8(G),Z;A	Z,140a;A(Z)(J*1),Z;A	F,H;q$5,H
A	l1+12(FP),c
C(U)(c*2),J;t	c,L;C-8(S),c;C-12(S),G;C-4(S),U;K	F,F;AU	Z,H;A	W,M;X	N,N;A	c,S;A	G,F;A	L,G;A	F,L;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;A U,36a;P ·gcasmFwdFn35747(SB);E 40a,D
B	m+0(FP),D
B	32(D),F;A	144a,W;l	F,W;Af(W),W;A	156a,Z;A(Z)(F*1),Z;A	140a,c;A(c)(F*1),c;K	W,W;Aa	ao;A	W,c;q$5,c;ao:I	c,Z;Y	as;K	c,c;Q	ap;A	108a,Z;X	W,W;R	au;ap:C-1(c),G;I	Z,G;Y	aq;A	108a,Z;X	W,W;R	au;aq:A	108a,Z;C	16(Z),G;A(G)(F*1),G;AA$1,W;z	ar;C	6(Z),G;ar:C(G)(c*2),W;C-2(W),W;A	W,W;n(W)(F*1),W;I	W,$46;Y	at;X	W,W;R	au;as:A	108a,Z;at:A	160a,W;A(W)(F*1),W;au:A	116a,c;A	c,80(D);A	132a,c;C	1(c),G;B	F,J;A	100a,F;I	W,F;AJ	W,F;A	124a,M;AJ	c,M
A	l4+24(FP),W
I	W,G;Q	ag;K	M,M;AI	av
A	l1+12(FP),G
R	a0;av:A	F,136a
A	l5+28(FP),F
A	F,H;A(H)(J*1),H;T$-4,H;A	H,H;A(H)(J*1),H;T$4,H;A(H)(J*1),H;B	·_consts+1752(SB),N;A(J)(N*1),N;I	M,$13;A$6,S;A	M,L;Am	S,L;I	N,H;Am	L,M;A	F,J;A$2,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn31688(SB)
B	m+0(FP),F
I	40(F),$0;Y	aw;X	D,D
A D,r0+32(FP)
d
aw:
A	l1+12(FP),G
A	136a,F;C(F)(G*1),D
A D,r0+32(FP)
d

TEXT ·Fn33771(SB),$120-24
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	84(J),U;A	U,100a;A(U)(F*1),W;C	88(J),Z;A	Z,92a;K	W,W;Y	a0;I	W,Z;Y	a0;A	W,J;B D,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	100a,U;A	92a,Z;a0:I	M,$33;AI	a1;A	Z,(F)(U*1);A	M,W;u$3,M;A	Z,N;R	a2;a1:A	M,J;u$3,J;A	J,84a;B D,(f);A J,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a4;B	32(G),F;A	100a,U;A	D,(F)(U*1);K	D,D;Y	a8
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	92a,N
A	l2+16(FP),W
A	84a,M;A	D,Z
B	m+0(FP),D
a2:K	M,M;Y	a3;A	Z,88a;B	F,104a;A	Z,J;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
B	104a,F
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),W
A	88a,Z;a3:C	80(J),U;A	U,96a;A	W,(F)(U*1);A	Z,J;A	W,G;A$8,M;X	N,N;A$1,S;A	H,L;A$21870,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;P ·gcasmFwdFn34868(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),G
A	l3+20(FP),F
A	F,F;A(G)(F*1),F;K	F,F;AP	a7;A	100a,F;A(F)(G*1),J;K	J,J;Y	a6;A	92a,F;I	J,F;Y	a6;B D,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
d
a5:B	32(G),G;a6:A	96a,D;A$0,(G)(D*1);a7:
d
a8:
A	l0+8(FP),D
T$80,D;A$0,(F)(D*1)
A	l3+20(FP),D
A	D,D;A$7,(F)(D*1)
d

TEXT ·Fn34068(SB),$64-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),H;C	144(J),N;A(N)(H*1),S;K	S,S;AP	a0;X	F,F;R	ad;a0:
B	D,m+0(FP)
A	M,l2+16(FP)
C	308(J),N;n(N)(H*1),S;C	310(J),L;n(L)(H*1),L;I	L,S;AO	a2;K	G,G;Y	a1;A	G,N;A(H)(N*1),N;T$4,N;l	N,H;E(H),H;B	64(D),N;k	N,H;AB	ab;B	56(D),N;AE$4,H;B(H)(N*1),S;B	8(H)(N*1),F;B	Ty8(SB),J;k	S,J;Q	aa;B(F),H;A	G,J;r$-24;P	H;r$24
B	m+0(FP),G
I	40(G),$0;Q	a4;B	32(G),H
A	l2+16(FP),M
a1:A	M,G;A$65565,(H)(G*1);X	F,F;R	a7;a2:
A	G,l1+12(FP)
A	N,52a;T$140,J;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn35878(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),H
A	l2+16(FP),M
A	M,M;A(M)(H*1),M;K	M,M;AP	a6
A	l1+12(FP),J
K	J,J;Q	a3;X	F,F;R	a7;a3:A	J,M;A(M)(H*1),M;T$4,M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty8(SB),H;k	N,H;Q	a8;B(F),G;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:X	F,F;R	a7;a6:A	52a,G;n(G)(H*1),F;C	1(F),J;Ac	J,(H)(G*1);a7:n	F,D
A D,r0+24(FP)
d
a8:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	S,D;B	Ty3(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:A	L,F;ad:K	F,F;AI	ae;X	L,L;R	ag;ae:A(N)(H*1),L;I	L,F;AC	af;X	L,L;R	ag;af:C	152(J),L;A(L)(H*1),L;C(L)(F*4),L;A	L,L;A(L)(H*1),L;ag:I	G,L;Y	ah;C	1(F),L;I	S,L;AC	ac;R	a0;ah:C	56(J),G;A(G)(H*1),G;T$1110,G;n(G)(H*1),G;T	G,F;R	a7

TEXT ·Fn34205(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),M;C-160(M),F;B	32(D),H;A	F,80(D);X	G,G;R	a1;a0:T$2,G;a1:C(G)(J*1),F;A	F,F;n(F)(H*1),F;K	F,F;Q	a0;Aj$1,G;C-144(M),F;K	G,G;AP	ac;AA$0,G;z	a4;A	J,N;n(N)(H*1),N;I	N,$127;AO	a2;A	N,S;q$3,N;j$8188,N;B	·_consts+1760(SB),L;T	L,N;A(H)(N*1),N;E	S,L;AA	L,N;AF	a3;a2:X	S,S;a3:A	F,N;y	R9B,(H)(N*1);T$2,J;C-143(M),N;C-1(G),S;R	a5;a4:A	G,S;A	F,N;a5:I	G,$1;Y	ac;T$2,S;R	a7;a6:T$4,J;T$2,N;a7:A	J,L;n(H)(L*1),L;I	L,$127;AO	a8;A	L,U;q$3,L;j$8188,L;B	·_consts+1760(SB),W;T	W,L;A(H)(L*1),L;E	U,W;AA	W,L;AF	a9;a8:X	U,U;a9:A	N,L;y	R11B,(H)(L*1);C	2(J),L;A	L,L;n(H)(L*1),L;I	L,$127;AO	aa;A	L,U;q$3,L;j$8188,L;B	·_consts+1760(SB),W;T	W,L;A(H)(L*1),L;E	U,W;AA	W,L;AF	ab;aa:X	U,U;ab:C	1(N),L;A	L,L;y	R11B,(H)(L*1);T$-2,S;I	S,$2;AC	a6;ac:A	F,60a;C(G)(M*1),N;C-144(N),N;A	N,N;y$0,(H)(N*1);C-144(M),N;V(N)(H*1),N;K	N,N;Y	ad;A	F,N;AD$1,F;R	ah;ad:
B	D,m+0(FP)
A	M,72a;C-148(M),F;A$0,(H)(F*1);T$-148,M;A	M,76a;X	J,J;A$25894656,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn35679(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ae;A	D,64a;A	D,J;A$25894668,G;A	J,M;A	76a,H;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35666(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	ae;A	64a,J;A$25894676,G;A	J,M;A	76a,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35666(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	ae;A	64a,J;A	60a,G;X	M,M;A	76a,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35668(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	ae;A	D,68a;B	F,D;A	64a,J;B D,(f);A J,8a;P ·gcasmFwdFn35641(SB)
B	m+0(FP),G
I	40(G),$0;Y	af;ae:X	D,D
A D,r0+16(FP)
d
af:A	72a,F;A	F,80(G);A	68a,D
A D,r0+16(FP)
d
ag:w	F;ah:A	F,S;V(H)(S*1),L;I	L,$47;Q	ai;y$58,(H)(S*1);A$58,L;ai:K	L,L;Q	ag;R	ad

TEXT ·Fn34259(SB),$72-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	72(J),F;A(F)(G*1),H;K	H,H;Y	a0;A	F,60a;C	76(J),M;A(M)(G*1),N;K	N,N;AP	a4;A	M,56a;X	H,H;R	a5;a0:C	80(J),F;A(F)(G*1),H;K	H,H;Y	a1;A	F,60a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	60a,F;A$0,(G)(F*1)
A	l0+8(FP),J
a1:C	84(J),F;A(F)(G*1),J;K	J,J;Y	a2;A	F,60a;B D,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),D;A	60a,G;B$0,(D)(G*1);a2:
d
a3:
d
a4:A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	60a,F;B$0,(G)(F*1)
A	l0+8(FP),J
R	a0;a5:A(G)(F*1),S;C(S)(H*4),S;A	S,S;A(S)(G*1),S;K	S,S;Y	a7;A	H,48a;C-4(S),N;A	N,L;A(L)(G*1),G;K	G,G;Y	a6;A	S,52a;A	N,40a;u$6,G;C(G)(S*1),G;C-64(G),G;R	a9;a6:A	N,J;B D,(f);A J,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;A	56a,F;A(F)(G*1),N;A	60a,F
A	l0+8(FP),J
A	48a,H;A	56a,M;a7:w	H;I	N,H;AC	a5;A(G)(F*1),H;R	a4;a8:A	44a,H;T$-64,H;B	G,D;A	H,G;a9:A	G,44a;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;A	52a,F;I	D,F;Q	a8;B	G,D;A	40a,N;R	a6

TEXT ·Fn34526(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;T$4,J;A(J)(F*1),J;C	6(J),H;n(H)(F*1),H;I	G,H;AI	a0;A$1,J;R	ac;a0:A	G,H;j$-1024,G;I	G,$55296;Y	a9;C	32(J),M;A(M)(F*1),M;C	4(M),N;A(N)(F*1),N;I	H,$65535;AO	a1;A	M,G;A	H,M;q$5,H;j$134217726,H;T(F)(G*1),H;A	H,G;n(G)(F*1),G;j$63,M;T	M,G;R	a8;a1:I	H,$1114111;AO	a7;C	16(M),S;A(F)(S*1),S;I	S,H;AC	a2;C	12(M),G;A(F)(G*1),G;T$-2,G;R	a8;a2:A	M,S;T$22,M;V(F)(M*1),M;A(F)(S*1),S;K	M,M;Y	a3;A$128,D;R	a4;a3:A$2040,D;a4:A	H,M;q$14,H;C(S)(H*2),H;T	D,H;A	H,H;n(H)(F*1),H;A	M,L;q$8,M;j$62,M;T	S,M;C(M)(H*2),H;A	H,H;l	F,H;Af(H),H;K	H,H;Aa	a5;n	H,G;A	L,H;q$3,L;j$62,L;C(L)(S*1),M;C(M)(G*2),G;A	G,G;n(G)(F*1),G;R	a6;a5:A	L,M;q$4,L;j$31,L;j$32767,H;C(S)(H*2),H;q$2,L;j$6,L;A	M,S;q$3,M;A	M,U;j$48,M;T	M,H;T	L,H;A	H,M;n(M)(F*1),G;j$14,U;C(U)(H*1),H;C	2(H),H;A	H,H;n(H)(F*1),H;C	2(U),M;E	M,M;A	G,D;B	M,G;u	G,D;j$196608,D;AD	H,D;A	S,H;A	D,G;a6:j$15,H;T	H,G;R	a8;a7:C	12(M),H;A(F)(H*1),G;AH	G;a8:C(N)(G*2),G;A	G,G;n(G)(F*1),G;R	aa;a9:A$1,G;aa:n	G,G;C	18(J),H;n(H)(F*1),H;I	H,G;AB	ab;A$1,J;R	ac;ab:C	26(J),H;n(H)(F*1),H;T$22,J;n(J)(F*1),F;I	H,G;Ar	BL;V	BL,J;I	F,G;At	CL;V	CL,G;j	G,J;ac:A	J,D
A D,r0+16(FP)
d

TEXT ·Fn34544(SB),$80-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	4(J),H;A	H,68a;A(H)(F*1),J;C	8(J),H;C	4(J),M;l	F,M;A(H)(F*1),F;A	F,48a;Af(M),F;A	F,64a;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35525(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	ad;B	32(F),H
A	l0+8(FP),M
C	8(M),N;A	D,(H)(N*1);K	D,D;Y	ac;A	64a,S;K	S,S;AI	a0;A	48a,S;R	a1;a0:q$5,S;a1:C(D)(S*2),L;C	16(M),U;A	L,(H)(U*1);A	68a,U;A(U)(H*1),U;C	12(U),W;A(W)(H*1),W;T$4,U;n(H)(U*1),U;C	12(M),Z;A	D,(H)(Z*1);C	20(M),c;K$2,U;A$29,U;s	U,W;t	S,W;A	W,(H)(c*1);K	S,S;Y	ab;A	N,68a;A	Z,60a;C	28(M),U;A	U,56a;A	L,(H)(U*1);C	32(M),W;A	W,52a;A	L,(H)(W*1);A(Z)(H*1),c;I	c,L;AF	a2;X	L,L;R	aa;a2:C(D)(S*2),L;C-2(L),L;A	L,(H)(U*1);A	L,c;n(c)(H*1),c;A	c,G;j$64512,c;I	c,$56320;Q	a3;A(N)(H*1),c;I	c,L;z	a3;C(D)(S*2),S;C-4(S),S;A	S,L;n(L)(H*1),L;A	L,c;j$64512,L;I	L,$55296;Q	a3;A	S,(H)(U*1);u$10,c;C(c)(G*1),c;C-56613888(c),c;A	c,G;a3:A	G,S;j$-1024,S;I	S,$55296;Q	a4;X	L,L;R	aa;a4:A	M,S;A(S)(H*1),S;C	6(S),L;n(L)(H*1),L;I	G,L;z	a5;X	L,L;R	aa;a5:T$32,S;A(S)(H*1),J;C	4(J),S;A(H)(S*1),S;I	G,$65535;AO	a6;A	J,L;A	G,c;q$5,G;j$134217726,G;T(H)(L*1),G;A	G,L;n(L)(H*1),L;j$63,c;T	c,L;R	a9;a6:I	G,$1114111;AO	a8;C	16(J),L;A(L)(H*1),L;I	L,G;AC	a7;C	12(J),L;A(H)(L*1),L;T$-2,L;R	a9;a7:A	S,44a;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35190(SB);E 16a,D
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),M
A	68a,N;A	44a,S;A	56a,U;A	52a,W;A	60a,Z;A	D,L;R	a9;a8:C	12(J),c;A(H)(c*1),L;AH	L;a9:C(S)(L*2),S;A	S,S;n(H)(S*1),S;A	S,L;q$1,S;I	L,$64511;A$0,L;Ah	S,L;aa:V	R10B,S;C	24(M),c;y	R10B,(H)(c*1);I	S,$2;z	af;R	ae;ab:C	24(M),G;y$0,(H)(G*1);A$1,D
A D,r0+24(FP)
d
ac:
A	l2+16(FP),G
A	G,G;A$7,(H)(G*1);X	D,D
A D,r0+24(FP)
d
ad:X	D,D
A D,r0+24(FP)
d
ae:A(H)(W*1),G;A	G,(H)(Z*1);A$1,D
A D,r0+24(FP)
d
af:A(H)(U*1),S;A	S,(H)(W*1);A(H)(Z*1),L;I	L,S;AF	ag;X	L,L;R	ao;ag:C-2(S),L;A	L,(H)(U*1);A	L,c;n(H)(c*1),c;A	c,D;j$64512,c;I	c,$56320;Q	ah;A(H)(N*1),c;I	c,L;z	ah;T$-4,S;A	S,L;n(H)(L*1),L;A	L,c;j$64512,L;I	L,$55296;Q	ah;A	S,(H)(U*1);u$10,c;C(c)(D*1),c;C-56613888(c),c;A	c,D;ah:A	D,G;j$-1024,D;I	D,$55296;Q	ai;X	L,L;R	ao;ai:A	M,S;A(H)(S*1),S;C	6(S),L;n(H)(L*1),L;I	G,L;z	aj;X	L,L;R	ao;aj:T$32,S;A(H)(S*1),J;C	4(J),S;A(H)(S*1),S;I	G,$65535;AO	ak;A	J,L;A	G,c;q$5,G;j$134217726,G;T(H)(L*1),G;A	G,L;n(H)(L*1),L;j$63,c;T	c,L;R	an;ak:I	G,$1114111;AO	am;C	16(J),L;A(H)(L*1),L;I	L,G;AC	al;C	12(J),L;A(H)(L*1),L;T$-2,L;R	an;al:A	S,40a;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35190(SB);E 16a,D
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),M
A	68a,N;A	40a,S;A	56a,U;A	52a,W;A	60a,Z;A	D,L;R	an;am:C	12(J),c;A(H)(c*1),L;AH	L;an:C(S)(L*2),S;A	S,S;n(H)(S*1),S;A	S,L;q$1,S;I	L,$64511;A$0,L;Ah	S,L;ao:V	R10B,S;I	S,$1;AO	af;R	ae

TEXT ·Fn34603(SB),$120-44
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
E l6+32(FP),L
A	80(D),F;A	96(D),U;A	F,W;t	U,F;I	F,$65536;AI	a0;P Hp16(SB);R	aa;a0:B	32(D),F;C-32(W),U;A	U,80(D);A	L,U;A(F)(U*1),F;K	F,F;AP	a1;X	G,G;R	a6;a1:
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	S,l5+28(FP)
A	L,l6+32(FP)
E	M,F;A	G,J;B	F,G;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn35793(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7
A	l1+12(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn35792(SB);B 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;B	D,104a;B	G,D
A	l1+12(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn35795(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;A	D,68a;B	G,D
A	l1+12(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn35792(SB);B 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7
A	l3+20(FP),U
I	D,U;Aa	a2;B	32(G),U;B	D,F;R	a5;a2:B	D,88a
A	l0+8(FP),J
T$4,J;A	J,72a;B	G,D;A	68a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35425(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a3;B	32(F),U;B	F,G;B	88a,D;B	D,F;R	a5;a3:B	F,D
A	l1+12(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn35789(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a7
A	l1+12(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn35795(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7;A	D,64a;B	G,D
A	l1+12(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn35792(SB);B 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a7
A	l3+20(FP),U
I	D,U;AI	a4;B	D,80a;B	G,D;A	72a,J;A	64a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35425(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	a3;B	32(F),U;B	F,G;B	80a,D;B	D,F;R	a5;a4:B	32(G),U;B	D,F;a5:
A	l0+8(FP),J
A	J,W;A(U)(W*1),W;T$24,W;l	W,U;E(U),U;B	64(G),W;k	W,U;AB	a9;B	56(G),W;AE$4,U;B(W)(U*1),Z;B	8(W)(U*1),U;B	Ty13(SB),W;k	Z,W;Q	a8;B	F,96a;B(U),W;B	104a,M;A	D,H
A	l4+24(FP),N
A	l5+28(FP),S
A	l6+32(FP),L
B	U,F;B	G,D
A	l1+12(FP),G
r$-24;P	W;r$24
B	m+0(FP),U
I	40(U),$0;Q	a7;A	D,76a;B	96a,F;E	F,G;B	U,D
A	l1+12(FP),J
B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn35793(SB)
B	m+0(FP),F
I	40(F),$0;Q	a7;B	F,D;A	76a,G;a6:T$32,80(D);A	G,D
A D,r0+40(FP)
d
a7:X	D,D
A D,r0+40(FP)
d
a8:B	Z,D;B	W,J;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn34725(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;t	H,F;B	32(D),H;I	F,$65536;Aa	at;C-32(M),F;A	F,80(D);K	G,G;Y	as;A	G,F;A(F)(H*1),N;E	N,S;A	G,L;B	S,G;A$113,U;q	G,U;I	N,$6;At	R8B;V	R8B,N;j	U,N;AA$0,N;AF	aq;C	8(L),N;A	96(D),S;A	M,U;t	S,M;T$-32,M;A(N)(H*1),S;I	M,$65536;Aa	ap
B	D,m+0(FP)
A	J,l0+8(FP)
A	L,48a;B	F,64a;A	N,44a;C-64(U),M;A	M,80(D);K	S,S;Y	a8;A	S,M;A(M)(H*1),U;E	U,G;A$113,W;q	G,W;I	U,$6;At	R11B;V	R11B,U;j	W,U;AA$0,U;z	a0;A$48,M;q	G,M;R	a7;a0:A	S,40a;B	M,72a;C	8(S),F;A	F,60a;A(F)(H*1),G;B D,(f);A J,8a;A G,12a;P ·Fn34725(SB)
B	m+0(FP),D
B	32(D),F;A	40a,H;T$12,H;A	H,56a;A(H)(F*1),G
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;P ·Fn34725(SB)
B	m+0(FP),D
B	32(D),F;B	72a,H;A(H)(F*1),H;C-8(H),M;I	M,$1;AC	a4;I	H,$8;Q	a2;A	60a,H;A(F)(H*1),H;T$96,H;V(F)(H*1),H;K	H,H;Q	a1
A	l0+8(FP),J
A	44a,N;A	40a,S;A	48a,L;X	M,M;B	F,H;B	64a,F;R	a7;a1:A	56a,N;A(F)(N*1),N;T$96,N;V(F)(N*1),N;K	N,N;AR	R8B;V	R8B,M
A	l0+8(FP),J
A	44a,N;A	40a,S;A	48a,L;B	F,H;B	64a,F;R	a7;a2:I	H,$9;Q	a6;A	60a,H;A(F)(H*1),H;T$96,H;V(F)(H*1),H;K	H,H;Y	a3
A	l0+8(FP),J
A	44a,N;A	40a,S;A	48a,L;A$1,M;B	F,H;B	64a,F;R	a7;a3:A	56a,N;A(F)(N*1),N;T$96,N;V(F)(N*1),N;K	N,N;AR	R8B;V	R8B,M
A	l0+8(FP),J
A	44a,N;A	40a,S;A	48a,L;B	F,H;B	64a,F;R	a7;a4:I	H,$10;Y	a5;I	H,$12;Q	a6;a5:
A	l0+8(FP),J
A	44a,N;A	40a,S;A	48a,L;A$1,M;B	F,H;B	64a,F;R	a7;a6:
A	l0+8(FP),J
A	44a,N;A	40a,S;A	48a,L;X	M,M;B	F,H;B	64a,F;a7:j$1,M;T$96,S;y	DIB,(H)(S*1);a8:A	80(D),M;C	32(M),S;A	S,80(D);C	12(L),S;A	96(D),U;A	M,W;t	U,M;T$32,M;A(H)(S*1),U;I	M,$65536;AI	a9;P Hp16(SB);R	aw;a9:A	W,80(D);K	U,U;Y	ai;A	U,M;A(H)(M*1),W;E	W,G;A$113,Z;q	G,Z;I	W,$6;At	R12B;V	R12B,W;j	Z,W;AA$0,W;z	aa;A$48,J;q	G,J;R	ah;aa:A	S,60a;A	U,36a;B	M,72a;C	8(U),F;A	F,56a;A(H)(F*1),G;B D,(f);A J,8a;A G,12a;P ·Fn34725(SB)
B	m+0(FP),D
B	32(D),F;A	36a,H;T$12,H;A	H,52a;A(H)(F*1),G
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;P ·Fn34725(SB)
B	m+0(FP),F
B	32(F),H;B	72a,M;A(M)(H*1),M;C-8(M),N;I	N,$1;AC	ae;I	M,$8;Q	ac;A	56a,D;A(H)(D*1),D;T$96,D;V(H)(D*1),D;K	D,D;Q	ab;B	F,D;B	64a,F;A	44a,N;A	60a,S;A	48a,L;A	36a,U;X	J,J;R	ah;ab:A	52a,D;A(H)(D*1),D;T$96,D;V(H)(D*1),D;K	D,D;AR	AL;V	AL,J;B	F,D;B	64a,F;A	44a,N;A	60a,S;A	48a,L;A	36a,U;R	ah;ac:I	M,$9;Q	ag;A	56a,D;A(H)(D*1),D;T$96,D;V(H)(D*1),D;K	D,D;Y	ad;B	F,D;B	64a,F;A	44a,N;A	60a,S;A	48a,L;A	36a,U;A$1,J;R	ah;ad:A	52a,D;A(H)(D*1),D;T$96,D;V(H)(D*1),D;K	D,D;AR	AL;V	AL,J;B	F,D;B	64a,F;A	44a,N;A	60a,S;A	48a,L;A	36a,U;R	ah;ae:I	M,$10;Y	af;I	M,$12;Q	ag;af:B	F,D;B	64a,F;A	44a,N;A	60a,S;A	48a,L;A	36a,U;A$1,J;R	ah;ag:B	F,D;B	64a,F;A	44a,N;A	60a,S;A	48a,L;A	36a,U;X	J,J;ah:j$1,J;C	96(U),G;y	BL,(H)(G*1);ai:T$32,80(D);A(H)(F*1),G;C-8(G),F;I	F,$1;AC	am;I	G,$8;Q	ak;A(H)(N*1),G;T$96,G;V(H)(G*1),G;K	G,G;Q	aj;X	F,F;R	ar;aj:A(H)(S*1),G;T$96,G;V(H)(G*1),G;K	G,G;AR	CL;V	CL,G;A	G,F;R	ar;ak:I	G,$9;Q	ao;A(H)(N*1),G;T$96,G;V(H)(G*1),G;K	G,G;Y	al;A$1,F;R	ar;al:A(H)(S*1),F;T$96,F;V(H)(F*1),F;K	F,F;AR	DL;V	DL,G;A	G,F;R	ar;am:I	G,$10;Y	an;I	G,$12;Q	ao;an:A$1,F;R	ar;ao:X	F,F;R	ar;ap:P Hp16(SB);R	av;aq:A$48,F;q	G,F;ar:j$1,F;C	96(L),G;y	DL,(H)(G*1);as:T$32,80(D)
d
at:P Hp16(SB);au:AT	D,D;R	au;av:R	av;aw:R	aw

TEXT ·Fn34788(SB),$96-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,S;t	N,H;I	H,$65536;AI	a0;P Hp16(SB);R	am;a0:B	32(D),H;C-16(S),N;A	N,80(D);A	J,N;A(N)(H*1),N;T$32,N;l	N,H;E(H),H;B	64(D),N;k	N,H;AB	al;B	56(D),N;AE$4,H;B(N)(H*1),L;B	8(N)(H*1),F;B	Ty0(SB),H;k	L,H;Q	ak
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	S,68a;B(F),H;A	M,G;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;Q	a2;K	D,D;Y	a3;B	32(H),F
A	l0+8(FP),M
C	68(M),N;A	68a,S;C-4(S),L;A	D,U;C-4(S),W;A	W,W;A(N)(F*1),N;A$-1,(F)(L*1);A(U)(F*1),L;A(W)(F*1),Z;C	1(Z),c;C	28(L),D;A(D)(F*1),D;I	D,c;AP	a1;A	L,L;C(Z)(Z*2),Z;u$2,Z;T(F)(L*1),Z;C	12(Z),L;R	ai;a1:X	D,D;R	a4;a2:
d
a3:A	68a,D;A	D,80(H)
d
a4:K	D,D;Y	a3;A	N,64a;B	U,80a;B	W,72a;R	a6;a5:B	D,H
A	l0+8(FP),M
A	68a,S;B	80a,U;B	72a,W;A	N,D;A	64a,N;a6:
A	l1+12(FP),L
A	L,Z;C	8(D),c;A(F)(Z*1),J;A(c)(F*1),G;AA$0,N;z	a7;B	H,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35259(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),F
A	l2+16(FP),H
R	a9;a7:A	J,56a;A	G,52a;B	H,D;A$64,J;B D,(f);A J,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a2;K	D,D;Y	a8;A	D,60a;A	D,J;B	G,D;A	52a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35514(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a2;A	60a,D
B	m+0(FP),G
a8:A	56a,J
A	l0+8(FP),M
A	l2+16(FP),H
A	D,F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35252(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;B	32(D),F
A	l2+16(FP),H
A	H,M;A(M)(F*1),M;K	M,M;AC	af;a9:B	80a,M;A(F)(M*1),N;B	72a,S;A(F)(S*1),L;C	1(L),U;C	28(N),W;A(F)(W*1),W;I	W,U;AC	aa;X	N,N;R	ae;aa:A	N,N;C(L)(L*2),L;u$2,L;T(F)(N*1),L;C	12(L),N;R	ac;ab:T$12,N;A	L,U;ac:A	N,L;A(F)(L*1),L;K	L,L;AI	ad;C	1(U),L;I	W,L;AC	ab;X	N,N;R	ae;ad:A	U,(F)(S*1);ae:K	N,N;Q	a5;R	ag;af:B	D,H;R	a3;ag:B	D,H;R	a3;ah:T$12,L;A	Z,c;ai:A	L,Z;A(Z)(F*1),Z;K	Z,Z;AI	aj;C	1(c),Z;I	D,Z;AC	ah;X	D,D;R	a4;aj:A	c,(F)(W*1);A	L,D;R	a4;ak:B	L,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);al:P	Tbnd(SB);am:AT	D,D;R	am

TEXT ·Fn34831(SB),$96-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),U;C-16(U),W;A	W,80(D);C-4(U),W;A	M,(F)(W*1);C-8(U),W;A	G,(F)(W*1);A	N,W;A(F)(W*1),Z;K	Z,Z;AC	aa;C	8(J),Z;n(F)(Z*1),Z;Af	Z,G;K$17,Z;Y	a0;X	c,c;R	a2;a0:AA$1,G;z	a1;C	10(J),c;R	a2;a1:C	20(J),M;A(F)(M*1),c;a2:C	12(J),M;A(M)(F*1),M;A	G,S;q$5,S;K	G,G;AU	M,S;K	S,S;Q	a3;K$17,Z;R	a4;a3:A	c,c;n(F)(c*1),c;I	c,$3;z	a9;K$17,Z;a4:Y	a5;X	F,F;R	a7;a5:AA$1,G;z	a6;C	10(J),F;R	a7;a6:C	20(J),W;A(F)(W*1),F;a7:
B	D,m+0(FP)
A	U,84a;C-8(U),M;A	F,J;A	S,G;A$1,S;A	N,L;X	N,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;P ·gcasmFwdFn34830(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8;B	F,D;A	84a,U;R	aa;a8:
d
a9:A$1,(F)(W*1);aa:A	U,80(D)
d

TEXT ·Fn351(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	J,H;A(H)(F*1),M;A	M,56a;X	G,G;R	a1;a0:C(G)(M*1),N;C	1(N),N;A	N,(F)(H*1);w	G;a1:C(G)(M*1),N;A	N,N;V(N)(F*1),N;I	N,$32;AC	a2;K	N,N;Y	a3;I	N,$9;Y	a3;I	N,$32;Q	a0;R	a3;a2:C-40(N),S;I	S,$1;AB	a3;C-44(N),S;I	S,$3;AB	a3;T$-58,N;I	N,$1;AO	a0;a3:
B	D,m+0(FP)
A	G,76a;w	G;A$1,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11470(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;A	D,72a;A	76a,M;K	M,M;Y	a4;A	D,J;A	56a,G;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	72a,D
B	m+0(FP),F
a4:A$8570462,G;A$9873408,J;R	a7;a5:X	D,D
A D,r0+16(FP)
d
a6:A	J,D;A	F,G;A	H,J
B	m+0(FP),F
a7:A	G,68a;A	J,64a;A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a
B	m+0(FP),D
A	68a,J;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	72a,J;A	68a,H;I	J,H;Q	a8;X	M,M;R	ad;a8:A	60a,M;I	D,M;A	D,N;Ah	M,D;K	D,D;Y	ab;A	J,S;R	aa;a9:AH	D;w	J;w	H;aa:A	J,L;V(L)(F*1),L;B	·_consts+8(SB),U;T	U,L;V(L)(F*1),L;A	H,W;V(W)(F*1),W;T	W,U;V(U)(F*1),U;I	U,L;Q	ac;I	D,$1;Q	a9;A	S,J;ab:t	N,M;R	ad;ac:t	U,L;A	S,J;A	L,M;ad:K	M,M;Y	ae;A	64a,H;T$12,H;A	H,M;A(M)(F*1),F;K	F,F;Q	a6;X	D,D;R	af;ae:A	64a,D;af:A	D,52a;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Q	a5;A	52a,D
A D,r0+16(FP)
d

TEXT ·Fn35111(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;A(H)(F*1),N;C	12(J),S;A(S)(F*1),M;I	M,N;AO	a0;A$8,D;R	a4;a0:A	M,S;t	N,S;I	S,$3;AC	a2;K	S,S;Y	a1
A	J,l0+8(FP)
A	G,l1+12(FP)
B	F,64a;A	H,60a;A	M,52a;A	S,56a;C	4(J),H;A(F)(H*1),J;T$37,J;A	N,G;A	S,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
A	l1+12(FP),G
B	64a,F
A	l0+8(FP),J
A	60a,H;A	52a,M;A	56a,S;a1:A	M,(F)(H*1);T$4,J;A(F)(J*1),J;T$36,J;y	R9B,(F)(J*1);A$11,D;R	a4;a2:A	N,M;C	2(N),S;V(S)(F*1),S;C	3(N),L;V(L)(F*1),L;T$4,N;u$16,S;u$24,L;AD	S,L;n(F)(M*1),S;A	N,(F)(H*1);I	L,$1114111;AO	a3;AD	L,S;A	S,H;j$2095104,S;I	S,$55296;Q	a5;a3:A(F)(M*1),H;T$4,J;A(F)(J*1),M;T$37,M;A	H,(F)(M*1);A(F)(J*1),J;T$36,J;y$4,(F)(J*1);A$12,D;a4:A	G,G;A	D,(F)(G*1);A$65535,H;a5:A	H,D
A D,r0+16(FP)
d

TEXT ·Fn35475(SB),$112-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
B	32(D),F;A	80(D),W;C-112(W),Z;A	Z,80(D);A	S,Z;A(Z)(F*1),c;K	c,c;AC	a5;C	24(J),c;A(F)(c*1),c;C	48(J),L;AD(F)(L*1),c;K	c,c;Y	a0;A$30,(F)(Z*1);R	a5;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
A	W,84a;B	Z,96a;C-60(W),Z;Ac$2,(F)(Z*1);C-64(W),Z;A$26254004,(F)(Z*1);C-84(W),Z;C-72(W),c;A	c,92a;B$0,(F)(c*1);C-76(W),c;A	N,(F)(c*1);C-80(W),c;A	M,(F)(c*1);A	Z,c;A	G,(F)(c*1);C-88(W),c;A$0,(F)(c*1);C-92(W),c;A$22906,(F)(c*1);B(F)(c*1),c;C-104(W),G;B	c,(F)(G*1);C-64(W),F;A	F,88a;T$-104,W;A	Z,G;A	N,M;A	H,N;X	L,L;A	S,U;A	F,H;A	W,S;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;A U,36a;P ·gcasmFwdFn35484(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),F;B	96a,H;A(H)(F*1),M;K	M,M;AC	a2;A	92a,M;A(M)(F*1),M;K	M,M;Y	a1;A$65538,(F)(H*1);R	a2;a1:
A	l0+8(FP),J
A	88a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn35478(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;a2:A	88a,J;B D,(f);A J,8a;P ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:X	D,D
A D,r0+32(FP)
d
a4:B	G,D
A	l0+8(FP),J
A	84a,W;a5:A	W,80(D);A	J,D
A D,r0+32(FP)
d

TEXT ·Fn35534(SB),$0-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
B	32(D),F;C	4(J),L;n(F)(L*1),L;AA$0,L;AF	a5;C	8(J),U;Af	L,L;A(U)(F*1),U;K	L,L;Aa	a0;A	L,U;q$5,U;a0:I	G,U;AI	a1;A	G,D;R	a2;a1:A	G,D;A	U,G;a2:K	D,D;AI	a3;X	G,G;a3:t	G,U;I	M,U;AU	M,U;K	M,M;A$0,D;As	U,D;K	H,H;Y	a4;C	16(J),M;A(M)(F*1),M;C(H)(N*2),U;K	S,S;AI	a6;X	S,S;R	ai;a4:K	D,D;AY	CL;V	CL,D
A D,r0+32(FP)
d
a5:X	D,D
A D,r0+32(FP)
d
a6:I	S,D;Q	aa;K	D,D;Y	a9;AA$1,L;z	a7;C	6(J),M;a7:C(M)(G*2),G;I	G,U;Y	a8;K	D,D;AP	ac;A	G,J;R	af;a8:A$1,D;R	ab;a9:A$1,D;R	ab;aa:X	D,D
A D,r0+32(FP)
d
ab:
A D,r0+32(FP)
d
ac:X	D,D;ad:K	D,D;AY	CL;V	CL,D;R	ab;ae:T$2,U;af:A	G,H;n(H)(F*1),H;A	U,M;n(M)(F*1),M;t	M,H;K	H,H;Q	ag;T$2,G;C(J)(D*2),H;I	H,G;AO	ae;R	ac;ag:A	H,D;R	ad;ah:T$2,S;ai:C(H)(N*4),W;T	S,W;A	W,W;n(W)(F*1),W;K	W,W;Q	ah;Aj$1,S;R	a6

TEXT ·Fn35538(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	8(J),H;A(H)(F*1),H;C	4(J),M;l	F,M;Af(M),M;A	M,N;q$5,M;K	N,N;AU	H,M;I	G,M;AF	a0;A$65535,N;R	a3;a0:C	16(J),H;A(H)(F*1),H;AA$1,N;z	a1;C	6(J),H;a1:C(H)(G*2),J;A	J,J;n(J)(F*1),J;A	J,N;j$63488,J;I	J,$55296;Q	a3;AA$10,N;AF	a2;C	1(G),J;I	M,J;Y	a3;C(H)(G*2),G;C	2(G),G;A	G,G;n(G)(F*1),G;A	G,F;j$64512,G;I	G,$56320;Q	a3;u$10,N;C(N)(F*1),D;C-56613888(D),D
A D,r0+16(FP)
d
a2:K	G,G;AP	a3;C(H)(G*2),G;C-2(G),G;A	G,G;n(G)(F*1),G;A	G,F;j$64512,G;I	G,$55296;Q	a3;u$10,F;C(F)(N*1),J;C-56613888(J),J;A	J,N;a3:A	N,D
A D,r0+16(FP)
d

TEXT ·Fn35612(SB),$0-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
I	G,$8706;AI	a0;X	D,D;R	ac;a0:I	G,$120596;AC	a4;I	G,$120512;AC	a1;C-8706(G),F;I	F,$28;AO	ab;E	F,G;A$1,F;u	G,F;K$268435489,F;Y	ab;A$1,D;R	ac;a1:I	G,$120513;Q	a2;A$1,D;R	ac;a2:I	G,$120539;Q	a3;A$1,D;R	ac;a3:I	G,$120571;Q	ab;A$1,D;R	ac;a4:I	G,$120686;AC	a7;I	G,$120597;Q	a5;A$1,D;R	ac;a5:I	G,$120629;Q	a6;A$1,D;R	ac;a6:I	G,$120655;Q	ab;A$1,D;R	ac;a7:I	G,$120744;AC	a9;I	G,$120687;Q	a8;A$1,D;R	ac;a8:I	G,$120713;Q	ab;A$1,D;R	ac;a9:I	G,$120745;Q	aa;A$1,D;R	ac;aa:I	G,$120771;Q	ab;A$1,D;R	ac;ab:X	D,D;ac:
A D,r0+24(FP)
d

TEXT ·Fn35626(SB),$0-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;I	G,$55295;AO	a0;A	G,J;q$4,G;j$268435454,G;B	·_consts+1768(SB),H;T	H,G;n(G)(F*1),G;j$31,J;C(J)(G*4),G;R	a5;a0:I	G,$65535;AO	a3;I	G,$56320;z	a1;A$640,D;R	a2;a1:X	D,D;a2:A	G,J;q$4,G;j$268435454,G;T	D,G;B	·_consts+1768(SB),H;T	H,G;n(G)(F*1),G;j$31,J;C(J)(G*4),G;R	a5;a3:I	G,$1114111;AB	a4;A$4756,G;R	a5;a4:A	G,J;q$10,G;j$4194302,G;B	·_consts+1776(SB),H;T	H,G;n(G)(F*1),G;A	J,H;q$4,J;j$126,J;C(J)(G*2),G;B	·_consts+1768(SB),J;T	J,G;n(G)(F*1),G;j$31,H;C(H)(G*4),G;a5:B	·_consts+1768(SB),J;C(J)(G*2),G;A	G,G;n(G)(F*1),G;I	G,$64;AF	a7;I	G,$704;z	a6;A$1,D
A D,r0+24(FP)
d
a6:I	G,$1344;A$3,D;A$2,G;Az	G,D
A D,r0+24(FP)
d
a7:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn35726(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	32(J),F;A(F)(G*1),H;C	28(J),M;A(M)(G*1),N;I	N,H;Aa	a0;C	8(J),M;A	H,(G)(M*1);C	4(J),M;A	H,(G)(M*1);w	H;A	H,(G)(F*1);X	F,F;R	a5;a0:C	24(J),H;A(H)(G*1),N;C	20(J),S;A(S)(G*1),S;I	S,N;AP	a1;C	1(N),S;A	S,(G)(H*1);C	16(J),H;A(G)(H*1),S;T$8,S;A(G)(S*1),S;C(S)(N*8),S;C	8(S),S;A	S,S;A(G)(S*1),S;A	S,(G)(F*1);A(G)(H*1),H;T$8,H;A(G)(H*1),H;C(H)(N*8),H;C	12(H),H;A	H,H;A(G)(H*1),H;AH	H;A	H,(G)(M*1);A(F)(G*1),H;C	8(J),M;A	H,(G)(M*1);C	4(J),M;A	H,(G)(M*1);w	H;A	H,(G)(F*1);X	F,F;R	a5;a1:C	36(J),F;A(F)(G*1),H;C	40(J),M;A(M)(G*1),M;I	M,H;AC	a2;X	D,D;R	a6;a2:C	4(J),M;A$-1,(G)(M*1);C	1(H),M;A	M,(G)(F*1);C	16(J),F;A(G)(F*1),F;T$44,F;A(F)(G*1),F;K	H,H;AI	a3;X	F,F;R	a5;a3:C	4(F),M;A(M)(G*1),M;I	M,H;AC	a4;X	F,F;R	a5;a4:T$12,F;A(G)(F*1),F;C(F)(H*4),F;A	F,F;A(G)(F*1),F;a5:T$12,J;A	F,(G)(J*1);A$1,D;a6:
A D,r0+16(FP)
d

TEXT ·Fn35790(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),H;C	40(J),N;A	N,44a;A(N)(H*1),S;K	S,S;AC	a1;C	32(J),S;C	52(J),L;A(L)(H*1),L;T$24,L;l	H,L;E(L),L;B	64(D),U;B(S)(H*1),G;k	U,L;AB	aa;B	56(D),H;AE$4,L;B(L)(H*1),S;B	8(L)(H*1),F;B	Ty14(SB),H;k	S,H;Q	a9
A	J,l0+8(FP)
B(F),H;X	M,M;P	H
B	m+0(FP),H
I	40(H),$0;Q	a2;K	D,D;Y	a0;B	32(H),N;A	44a,L;A(L)(N*1),S;B	H,D
A	l0+8(FP),J
B	N,H;A	L,N;R	a1;a0:A$-1,D
A D,r0+16(FP)
d
a1:C-1(S),L;A	L,(H)(N*1);C	48(J),U;A(U)(H*1),W;C(W)(S*2),Z;C-2(Z),Z;A	Z,Z;n(H)(Z*1),Z;A	Z,c;j$64512,Z;I	Z,$56320;Q	a6;I	S,$1;AC	a5;C	32(J),S;C	52(J),L;A(H)(L*1),L;T$24,L;l	H,L;E(L),L;B	64(D),W;B(H)(S*1),G;k	W,L;AB	a8;B	56(D),H;AE$4,L;B(L)(H*1),S;B	8(L)(H*1),F;B	Ty14(SB),H;k	S,H;Q	a7;A	U,40a;A	c,36a;B(F),H;X	M,M;P	H
B	m+0(FP),H
I	40(H),$0;Y	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:K	D,D;Q	a4;A	36a,c;R	a6;a4:B	32(H),H;A	40a,G;A(G)(H*1),W;A	44a,G;A(G)(H*1),L;A	G,N;A	36a,c;a5:C(W)(L*2),G;C-2(G),G;A	G,G;n(H)(G*1),G;A	G,F;j$64512,G;I	G,$55296;Q	a6;C-1(L),G;A	G,(H)(N*1);u$10,F;C(F)(c*1),Z;C-56613888(Z),Z;A	Z,c;a6:A	c,D
A D,r0+16(FP)
d
a7:B	S,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:B	S,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);AT	D,D

TEXT ·Fn35878(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	M,H;A(F)(H*1),M;K	M,M;AC	a7;C	4(J),M;A(M)(F*1),N;I	N,$-2;AP	a6;C	8(J),S;A(S)(F*1),L;C	1(N),U;I	L,N;AP	a0;C	12(J),D;A(F)(D*1),D;R	a1;a0:I	L,$1073741824;AI	a5;C(L)(L*1),N;I	U,N;AU	N,U;I	U,$536870912;z	a4
B	D,m+0(FP)
A	G,l1+12(FP)
B	H,56a;A	M,52a;A	S,48a;A	U,40a;C	12(J),H;A	H,44a;A(F)(H*1),J;A	U,G;u$2,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34279(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G;K	D,D;Y	a2;A	48a,F;A	40a,J;A	J,(G)(F*1);A	44a,F;A	D,(G)(F*1);A	52a,F;A(F)(G*1),U;C	1(U),J;A	F,M;B	G,F;A	U,N
A	l1+12(FP),G
A	J,U;a1:A	U,(F)(M*1);C(D)(N*4),D;A	D,D;A	G,(F)(D*1);R	a7;a2:B	56a,D;A$7,(G)(D*1)
d
a3:
d
a4:A$1,(F)(H*1)
d
a5:A$1,(F)(H*1)
d
a6:A$1,(F)(H*1)
d
a7:
d

TEXT ·Fn35883(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);K	G,G;AI	a0;X	G,G;R	a2;a0:B	32(D),F;C	4(J),H;A(F)(H*1),H;I	H,G;AC	a1;X	G,G;R	a2;a1:T$12,J;A(J)(F*1),J;C(J)(G*4),G;A	G,G;A(G)(F*1),G;a2:A	G,D
A D,r0+16(FP)
d

TEXT ·Fn35898(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);K	G,G;Aa	a3;B	32(D),F;C	4(J),H;A(H)(F*1),N;I	G,N;AP	a2
A	G,l1+12(FP)
A	H,60a;C	8(J),S;A(S)(F*1),L;I	G,L;AP	a1;I	L,$1073741823;AC	a3;C	12(J),M;A(M)(F*1),M;K	M,M;SETGT	R8B;V	R8B,N;I	G,M;SETGT	R11B;V	R11B,U;K	N,U;Q	a3;C(L)(L*1),N;I	G,N;A	G,L;AU	N,L;I	M,L;A	M,N;AJ	L,M;K	N,N;AJ	M,L;I	L,$536870911;AC	a3
B	D,m+0(FP)
A	J,l0+8(FP)
A	S,56a;A	L,48a;C	16(J),H;A	H,52a;A(H)(F*1),J;A	L,G;u$2,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn34279(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a0;K	D,D;Y	a3;B	32(F),H;A	56a,S;A	48a,L;A	L,(H)(S*1);A	52a,S;A	D,(H)(S*1);A	60a,S;A(S)(H*1),N;B	F,D
A	l1+12(FP),G
A	l0+8(FP),J
B	H,F;A	S,H;R	a1;a0:
d
a1:I	G,N;AP	a2;A	G,M;t	N,M;u$2,M;K	M,M;Y	a2;B	F,64a;C	16(J),H;A(F)(H*1),F;C(F)(N*4),J;X	G,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp19(SB)
A	l1+12(FP),G
A	60a,H;B	64a,F;a2:A	G,(F)(H*1);a3:
d

TEXT ·Fn36001(SB),$88-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	96(D),N;A	F,S;t	N,F;I	F,$65536;AI	a0;P Hp16(SB);R	aa;a0:B	32(D),F;C-1072(S),N;A	N,80(D);B	·_consts+1784(SB),L;A(L)(F*1),L;K	L,J;Y	a7
B	D,m+0(FP)
A	S,76a;B	·_consts+1792(SB),L;A(F)(L*1),L;I	L,$23099;Y	a1;C-1024(S),N;A$1023,J;R	a4;a1:
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,72a;C-1088(S),H;A	H,80(D);B	·_consts+1800(SB),H;A(H)(F*1),J;C-1080(S),M;A$1,G;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn37745(SB);E 32a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a2;B	·_consts+304(SB),N;A	D,(H)(N*1);B	F,G;A	76a,J;R	a3;a2:A	76a,J;C-1048(J),N;C-1036(J),S;A$0,(H)(S*1);C-1080(J),S;B(S)(H*1),S;A	N,N;C-1040(J),L;B	S,U;AW$1,S;B$-8543223759426509416,D;B	F,G;MULQ	S;AW$28,F;Aq$1000000000,F,S;Au	S,U;B	F,(H)(N*1);A	U,(H)(L*1);a3:A	72a,M;A	M,80(G);C-1048(J),F;B(F)(H*1),F;A	M,N;B	F,(H)(N*1);C-1040(J),F;A(F)(H*1),F;C-1064(J),N;A	F,(H)(N*1);T$-1024,J;B	G,D;A$9603795,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37959(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;C-1023(D),S;B	32(F),L;AS	S;A	76a,U;C(U)(D*1),N;C-1024(N),N;B	F,D
A	l1+12(FP),G
A	l2+16(FP),M
B	L,F;A	S,J;A	U,S;a4:C-1028(S),L;A	M,(F)(L*1);AH	S;y$0,(F)(S*1);A	M,H;A	G,M;A	J,G;A	N,J;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37964(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),H;l	·_consts+1792(SB),H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty8(SB),J;k	N,J;Q	a8;B(F),G;A	76a,J;T$-1024,J;r$-40;P	G;r$40
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:
d
a6:B	G,D;A	76a,S;a7:A	S,80(D)
d
a8:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:R	aa

TEXT ·Fn36350(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
AQ	AL,(D);I	G,J;AB	a0;B	32(D),F;R	a2;a0:A$1,D;a1:
A D,r0+16(FP)
d
a2:A	J,H;l	F,H;AK(H),H;K	H,H;Aa	a3;A$1,D;R	a7;a3:I	H,$-96;AO	a4;V	SIB,H;AD$32,H;I	H,$160;Y	ac;C	1(J),H;I	G,H;AB	ab;A	H,H;V(F)(H*1),H;I	H,$64;AF	aa;V	SIB,H;C-253(H),M;I	M,$3;AF	a9;I	H,$127;Q	a6;R	a8;a4:I	H,$-32;z	a5;A$1,D;R	a7;a5:I	H,$-4;AO	ah;C	1(J),H;I	G,H;AB	ag;A	H,H;V(F)(H*1),H;I	H,$64;AF	af;V	SIB,H;C-253(H),M;I	M,$3;AF	ae;I	H,$127;Y	ad;a6:A$2,D;a7:T	D,J;I	G,J;AO	a2;R	a0;a8:X	D,D;R	a1;a9:X	D,D;R	a1;aa:X	D,D;R	a1;ab:X	D,D;R	a1;ac:X	D,D;R	a1;ad:X	D,D;R	a1;ae:X	D,D;R	a1;af:X	D,D;R	a1;ag:X	D,D;R	a1;ah:X	D,D;R	a1

TEXT ·Fn36536(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,S;t	N,H;I	H,$65536;AI	a0;P Hp16(SB);R	ab;a0:
B	D,m+0(FP)
C-32(S),H;B	32(D),N;A	H,80(D);K	G,G;Y	a1;C	323(G),F;V(F)(N*1),F;j$-2,F;R	a5;a1:
A	J,l0+8(FP)
K	J,J;Y	a2;C	508(J),H;C	500(J),S;l	N,S;E(S),S;B	64(D),L;A(N)(H*1),M;k	L,S;AB	aa;B	56(D),H;AE$4,S;B(H)(S*1),N;B	8(H)(S*1),F;B	Ty4(SB),H;k	N,H;Q	a9;B(F),H;A$328,G;r$-24;P	H;r$24
B	m+0(FP),H
I	40(H),$0;Q	a6;B	32(H),F;R	a3;a2:A$328,J;B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;B	G,H;a3:K	D,D;Q	a4;X	D,D;R	a8;a4:C	323(D),N;V(F)(N*1),N;AD$1,N
A	l0+8(FP),J
A	D,G;B	H,D;A	N,M;B	F,N;A	M,F;a5:A	G,52a;C	72(G),H;y$0,(N)(H*1);C	64(G),H;B$0,(N)(H*1);C	56(G),H;B$-1,(N)(H*1);C	32(G),H;A	J,(N)(H*1);C	24(G),H;B$0,(N)(H*1);C	16(G),H;A$0,(N)(H*1);C	8(G),H;B$0,(N)(H*1);A	G,H;A$0,(N)(H*1);AD$2,F;C	323(G),H;y	DL,(N)(H*1);T$36,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn36555(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:B	F,H;A	52a,D;a8:T$32,80(H)
A D,r0+16(FP)
d
a9:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:R	ab

TEXT ·Fn36568(SB),$0-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
AQ	AL,(D);K	G,G;Y	a1;B	32(D),F;A	G,H;j$3,G;I	H,$4;z	a0;X	M,M;A$-2128831035,U;R	a4;a0:X	D,D;A$-2128831035,M;R	a3;a1:A$-2128831035,D
A D,r0+24(FP)
d
a2:A	N,H;A	M,D;A	U,M;a3:C(J)(D*1),N;A	N,N;l	F,N;AK(N),N;C(J)(D*1),S;C	1(S),S;A	S,S;l	F,S;AK(S),S;C(J)(D*1),L;C	2(L),L;A	L,L;l	F,L;AK(L),L;C(J)(D*1),U;C	3(U),U;A	U,U;l	F,U;AK(U),U;Ak$16777619,M,M;X	N,M;Ak$16777619,M,M;X	M,S;Ak$16777619,S,M;X	M,L;Ak$16777619,L,M;X	M,U;C	4(D),M;A	H,N;j$-4,H;I	H,M;Q	a2;K	G,G;Y	a5;a4:T	M,J;R	a7;a5:A	U,D
A D,r0+24(FP)
d
a6:AH	G;w	J;A	M,U;a7:A	J,H;l	F,H;AK(H),H;Ak$16777619,U,M;X	H,M;I	G,$1;Q	a6;A	M,U;R	a5

TEXT ·Fn36652(SB),$112-44
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
E l6+32(FP),L
A	80(D),G;A	G,88a;T$-16,G;A	G,96a;A	G,80(D);B D,(f);A J,8a;P ·gcasmFwdFn36650(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;K	D,D;Q	a0;X	D,D;R	a5;a0:B	G,D
A	l0+8(FP),J
A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn36637(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;K	D,D;Q	a1;B	F,G;X	D,D;R	a5;a1:
A	l1+12(FP),G
K	G,G;Y	a4
A	l2+16(FP),H
I	H,$65536;AF	a2;B	32(F),H;A	96a,M;A	M,N;A$65535,(H)(N*1);B	F,D
A	l0+8(FP),J
A$9101901,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn36713(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6;B	F,G;X	D,D;R	a5;a2:B	F,D
A	l0+8(FP),J
A$9844351,M
A	l3+20(FP),N
A	l4+24(FP),S
A	l5+28(FP),L
A	l6+32(FP),U
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;A U,36a;P ·gcasmFwdFn36641(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;K	D,D;Q	a3;B	F,G;X	D,D;R	a5;a3:X	D,D;R	a8;a4:B	F,D
A	l0+8(FP),J
A$8657358,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn36713(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6;B	F,G;X	D,D;a5:A	88a,F;A	F,80(G)
A D,r0+40(FP)
d
a6:X	D,D
A D,r0+40(FP)
d
a7:B	D,F;A	H,D;a8:A	D,92a;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn36648(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;K	D,D;Y	ac;A	D,100a;B	G,D;A	92a,J;B D,(f);A J,8a;P ·gcasmFwdFn36628(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),F;A	100a,H;C	28(H),M;A(F)(M*1),M;E	M,G;A$1,N;u	G,N;K$280,N;Y	a9;I	M,$8;At	CL;V	CL,G;R	aa;a9:X	G,G;aa:K	G,G;Q	ab
A	l0+8(FP),J
C	256(J),G;A(F)(G*1),G;I	G,$1;Q	a7;B	D,G;A	H,D;R	a5;ab:B	D,G;A	H,D;R	a5;ac:A	92a,D;R	a5

TEXT ·Fn3669(SB),$56-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	J,F;B	F,40a;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn35935(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G;B	40a,F;A$0,(G)(F*1)
A	l0+8(FP),J
C	4(J),F;A(G)(F*1),F;K	F,F;Y	a6;C	16(J),F;A(F)(G*1),F;K	F,F;Y	a1;A	F,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Y	a0;C	4(F),H;A(G)(H*1),G;K$-1008,G;Q	a1;A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3
A	l0+8(FP),J
R	a1;a0:A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3
A	l0+8(FP),J
a1:T$4,J;A	J,32a;B D,(f);A J,8a;P ·gcasmFwdFn11603(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),G
A	l0+8(FP),F
C	20(F),H;A(H)(G*1),J;K	J,J;Y	a5;A	H,36a;A	J,M;A(M)(G*1),N;C-1(N),S;A	S,(G)(M*1);I	N,$1;Y	a2;C	4(J),M;A(G)(M*1),M;K$-1008,M;Q	a5;B D,(f);A J,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),G
A	l0+8(FP),F
A	36a,H;R	a5;a2:B D,(f);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
d
a4:B	32(G),G
A	l0+8(FP),F
A	36a,H;a5:A$0,(G)(H*1);C	12(F),D;B$0,(G)(D*1);A	32a,D;A	D,D;B$0,(G)(D*1);a6:l	·_consts+88(SB),G;DECQ(G)
d

TEXT ·Fn36808(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;V(F)(H*1),H;I	H,$142;Q	a2;I	G,$2;AI	a0;A$-1,D;R	ab;a0:C	1(J),G;V(F)(G*1),G;T$32,G;V	CL,G;I	G,$193;AF	a1;A$2,D;R	ab;a1:A$-1,D;R	ab;a2:I	H,$143;Q	a6;I	G,$3;AI	a3;A$-1,D;R	ab;a3:C	1(J),G;V(F)(G*1),G;T$95,G;V	CL,G;I	G,$93;AB	a4;A$-1,D;R	ab;a4:C	2(J),G;V(G)(F*1),G;T$95,G;V	CL,G;I	G,$94;AF	a5;A$-1,D;R	ab;a5:A$3,D;R	ab;a6:AK	SIB,H;K	H,H;Aa	a7;A$1,D;R	ab;a7:I	G,$2;AI	a8;A$-1,D;R	ab;a8:C	95(H),G;V	CL,G;I	G,$93;AB	a9;A$-1,D;R	ab;a9:C	1(J),G;V(F)(G*1),G;T$95,G;V	CL,G;I	G,$93;AB	aa;A$-1,D;R	ab;aa:A$2,D;ab:
A D,r0+16(FP)
d

TEXT ·Fn36854(SB),$72-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);K	J,J;Q	a0;A$-1,G;R	ad;a0:C	4(J),H;A(H)(N*1),H;I	H,$2;AC	a3;K	H,H;Q	a1;I	M,$16;z	a6;A$1,G;R	ac;a1:I	H,$1;Q	a2;I	M,$20;z	a6;A$1,G;R	ac;a2:I	H,$2;Q	a6;I	M,$28;z	a6;A$1,G;R	ac;a3:I	H,$3;Q	a4;I	M,$32;z	a6;A$1,G;R	ac;a4:I	H,$4;Q	a5;I	M,$48;z	a6;A$1,G;R	ac;a5:I	H,$5;Q	a6;I	M,$64;z	a6;A$1,G;R	ac;a6:
B	D,m+0(FP)
A	J,l0+8(FP)
A	F,60a;A	J,H;A(H)(N*1),J;C-4(F),M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn18691(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;K	D,D;AP	a7;B	F,D;A	60a,F;X	G,G;R	ad;a7:B	F,D;B D,(f);P ·gcasmFwdFn17917(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a9;K	D,D;Q	a8;B	32(G),F;X	D,D;R	ab;a8:A	D,J;B	G,D;B D,(f);A J,8a;P ·Fn17923(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	aa;a9:X	D,D
A D,r0+24(FP)
d
aa:B	32(G),F;ab:
A	l0+8(FP),J
C	12(J),H;A	D,(F)(H*1);B	G,D;A$2,G;B	F,N;A	60a,F;ac:T$8,J;A	G,(N)(J*1);A$-1,G;ad:A	F,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn37039(SB),$0-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;AH	H;y$0,(F)(H*1);K	G,G;Y	a1;A	G,M;j$3,G;I	M,$4;AF	a0;X	D,D;R	a6;a0:X	D,D;R	a2;a1:V(H)(F*1),D;AH	D;q$31,D
A D,r0+16(FP)
d
a2:T	D,J;R	a4;a3:AH	G;w	J;a4:A	J,M;V(F)(M*1),M;V(H)(F*1),N;AD	M,N;y	R8B,(F)(H*1);I	G,$1;Q	a3;R	a1;a5:A	S,M;A	N,D;a6:C(D)(J*1),N;A	N,N;V(F)(N*1),N;V(H)(F*1),S;AD	N,S;y	R9B,(F)(H*1);C(D)(J*1),N;C	1(N),N;A	N,N;V(F)(N*1),N;V	R9B,S;AD	S,N;y	R8B,(F)(H*1);C(D)(J*1),S;C	2(S),S;A	S,S;V(F)(S*1),S;V	R8B,N;AD	N,S;y	R9B,(F)(H*1);C(D)(J*1),N;C	3(N),N;A	N,N;V(F)(N*1),N;V	R9B,S;AD	S,N;y	R8B,(F)(H*1);C	4(D),N;A	M,S;j$-4,M;I	M,N;Q	a5;K	G,G;Y	a1;A	N,D;R	a2

TEXT ·Fn37048(SB),$80-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	G,F;l	32(D),F;V(F),G;A$8391206,J;A$65,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a0;A	D,68a
A	l1+12(FP),N
w	N;A	N,N;V(N)(H*1),G;B	F,D;A$8391206,J;A$65,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a0;A	D,64a
A	l1+12(FP),N
T$2,N;A	N,N;V(N)(H*1),G;B	F,D;A$8391206,J;A$65,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a0;A	D,60a
A	l1+12(FP),N
T$3,N;A	N,N;V(N)(H*1),G;B	F,D;A$8391206,J;A$65,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a0;A	D,56a
A	l1+12(FP),N
T$4,N;A	N,N;V(N)(H*1),G;B	F,D;A$8391206,J;A$65,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37982(SB);E 24a,D
B	m+0(FP),F
B	32(F),F;K	D,D;Q	a1;B	F,H;a0:
A	l0+8(FP),G
A	G,G;A$0,(H)(G*1);X	D,D
A D,r0+16(FP)
d
a1:
A	l0+8(FP),G
A	G,G;C-8391206(D),J;u$24,J;A	68a,H;T$-8391206,H;A	64a,M;T$-8391206,M;u$6,M;AD	H,M;A	60a,H;T$-8391206,H;u$12,H;AD	M,H;A	56a,M;T$-8391206,M;u$18,M;AD	H,M;AD	M,J;A	J,(F)(G*1)
A	l1+12(FP),D
T$5,D
A D,r0+16(FP)
d

TEXT ·Fn37115(SB),$128-12
O
B m+0(FP),D
A	80(D),M;A	96(D),F;A	M,H;t	F,H;I	H,$65536;Aa	a5
B	D,m+0(FP)
A	M,100a;B	32(D),F;C-16(M),H;A	H,92a;A	H,80(D);B	·_consts+1808(SB),N;A(F)(N*1),N;K	N,N;AI	a2;C-32(M),H;A	H,80(D);B	·_consts+1816(SB),H;A(F)(H*1),J;T$-24,M;A$1,G;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn37745(SB);E 32a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a0;B	·_consts+304(SB),M;A	D,(H)(M*1);B	F,G;A	100a,M;R	a1;a0:B	·_consts+1824(SB),M;A$0,(H)(M*1);A	100a,M;C-24(M),N;B(N)(H*1),N;B	·_consts+1832(SB),S;B	N,L;AW$1,N;B$-8543223759426509416,D;B	F,G;MULQ	N;AW$28,F;Aq$1000000000,F,N;Au	N,L;B	F,(H)(S*1);B	·_consts+1840(SB),F;A	L,(H)(F*1);a1:A	92a,F;A	F,80(G);B	·_consts+1808(SB),F;A$0,(H)(F*1);A$999,D;R	a9;a2:C-32(M),H;A	H,80(D);B	·_consts+1816(SB),H;A(F)(H*1),J;T$-24,M;A$1,G;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn37745(SB);E 32a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	a3;B	·_consts+304(SB),G;A	D,(H)(G*1);A	100a,G;B	F,J;A	92a,N;R	a4;a3:A	100a,G;C-4(G),M;A$0,(H)(M*1);C-24(G),M;B(M)(H*1),M;A	92a,N;A	N,S;C-8(G),L;B	M,U;AW$1,M;B$-8543223759426509416,D;B	F,J;MULQ	M;AW$28,F;Aq$1000000000,F,M;Au	M,U;B	F,(H)(S*1);A	U,(H)(L*1);a4:A	N,80(J);A	N,F;B(F)(H*1),F;B	·_consts+1832(SB),M;B	·_consts+1808(SB),N;T$-8,G;A(G)(H*1),D;B	·_consts+1840(SB),G;t(H)(G*1),D;Au(H)(M*1),F;Ak$100000,F,G;t(H)(N*1),G;A	G,108a;A$10000,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D;A	108a,G;T	D,G;R	a7;a5:P Hp16(SB);a6:AT	D,D;R	a6;a7:A	100a,F
B	m+0(FP),J
A	F,80(J);A	G,D
A D,r0+8(FP)
d
a8:C-1(M),F;B	H,G;A	100a,M;B	D,H;A	F,D;a9:A	80(G),F;A	96(G),N;A	F,S;t	N,F;I	F,$65536;Aa	ac;A	S,108a;A	D,84a;C-16(S),F;A	F,88a;A	F,80(G);l	·_consts+1808(SB),H;I(H),$0;AI	aa;B	G,D;A$26781864,J;A$28253600,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37733(SB);E 16a,D
B	m+0(FP),D
B	32(D),F;l	·_consts+1808(SB),F;A$0,(F);A$999,G;R	ao;aa:B	G,D;A$26781864,J;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37733(SB);E 16a,D
B	m+0(FP),F
B	32(F),F;B	F,112a;A	108a,H;T$-8,H;A(H)(F*1),D;B	·_consts+1840(SB),H;t(F)(H*1),D;A$10000,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D;B	112a,D;ab:A	108a,F
B	m+0(FP),H
A	F,80(H);A	84a,M;I	M,$1;Q	a8;R	ae;ac:P Hp16(SB);ad:AT	D,D;R	ad;ae:A	96(H),M;t	M,F;I	F,$65536;Aa	ag;A	88a,G;A	G,80(H);B	·_consts+1808(SB),F;A(D)(F*1),F;K	F,F;AI	af;B	H,D;A$26781864,J;A$28253600,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37733(SB);E 16a,D
B	m+0(FP),D
B	32(D),F;l	·_consts+1808(SB),F;A$0,(F);A$999,G;R	am;af:B	H,D;A$26781864,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37733(SB);E 16a,D
B	m+0(FP),F
B	32(F),F;B	F,112a;A	88a,H;A	H,H;B(H)(F*1),H;B	·_consts+1832(SB),M;B	·_consts+1808(SB),N;A	108a,S;T$-8,S;A(S)(F*1),D;B	·_consts+1840(SB),S;t(F)(S*1),D;Au(F)(M*1),H;Ak$100000,H,H;t(F)(N*1),H;A	H,104a;A$10000,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D;A	104a,F;T	D,F;B	112a,D;R	ai;ag:P Hp16(SB);ah:AT	D,D;R	ah;ai:B	D,112a;A	108a,G
B	m+0(FP),H
A	G,80(H);A	F,D;A$1000,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D;B	·_consts+1808(SB),G;B	112a,F;A	D,(F)(G*1)
B	m+0(FP),D
A	80(D),M;A	M,96a;C-16(M),G;A	G,80(D);B	·_consts+1816(SB),G;A(F)(G*1),J;T$-8,M;A$1,G;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn37745(SB);E 32a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Y	aj;B	·_consts+304(SB),J;A	D,(F)(J*1);A	96a,J;R	ak;aj:B	·_consts+1824(SB),J;A$0,(F)(J*1);A	96a,J;C-8(J),H;B(H)(F*1),H;B	·_consts+1832(SB),M;B	H,N;AW$1,H;B$-8543223759426509416,D;B	F,S;MULQ	H;AW$28,F;Aq$1000000000,F,H;Au	H,N;B	F,(S)(M*1);B	·_consts+1840(SB),F;A	N,(S)(F*1);ak:A	J,80(G);X	G,G;R	a7;al:AH	G
B	m+0(FP),D
am:A	G,76a;B D,(f);P ·Fn37115(SB);E 8a,D;A	76a,G;I	G,$1;Q	al
B	m+0(FP),D
B D,(f);P ·Fn37115(SB);E 8a,D
B	m+0(FP),G
B	32(G),G;B	G,112a;A$1000,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D;B	112a,G;l	·_consts+1808(SB),G;A	D,(G)
B	m+0(FP),D
A$26781864,J;A$28253600,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37733(SB);E 16a,D
B	m+0(FP),G
B	32(G),D;X	F,F;R	ai;an:AH	G
B	m+0(FP),D
ao:A	G,80a;B D,(f);P ·Fn37115(SB);E 8a,D;A	80a,G;I	G,$1;Q	an
B	m+0(FP),D
B D,(f);P ·Fn37115(SB);E 8a,D
B	m+0(FP),G
B	32(G),G;B	G,112a;A$1000,J;A D,(f);A J,4a;P Hp338(SB);E 8a,D;B	112a,G;l	·_consts+1808(SB),G;A	D,(G)
B	m+0(FP),D
A$26781864,J;A$28253600,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37733(SB);E 16a,D
B	m+0(FP),D
B	32(D),G;B	G,D;R	ab

TEXT ·Fn37155(SB),$88-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AQ	AL,(D);K	J,J;Y	a1;K	G,G;Y	a1;K	H,H;Y	a1;B	32(D),F;C	68(J),N;A(N)(F*1),S;K	S,S;Y	a1
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,76a;T$24,S;A(S)(F*1),S;C	216(J),L;A(L)(F*1),L;I	L,S;AP	a0;C	252(J),S;A(S)(F*1),S;K	S,S;Q	a0;B D,(f);A J,8a;P ·gcasmFwdFn37156(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a2;K	D,D;Q	a1;B	32(G),F;B	G,D
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	76a,N;a0:A$1,S;R	a4;a1:X	D,D
A D,r0+24(FP)
d
a2:X	D,D
A D,r0+24(FP)
d
a3:B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),J
A	l3+20(FP),H
A	l2+16(FP),M
A	76a,N;X	S,S;a4:A(F)(N*1),L;T$12,L;A(L)(F*1),L;K	L,L;Q	a6;a5:C	252(J),L;A(F)(L*1),F;An	S;K	F,F;AY	DL;V	DL,F;AD	F,S;AA$0,S;AF	a1;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37157(SB)
B	m+0(FP),D
I	40(D),$0;Y	a3;R	a2;a6:C	8(L),U;A(F)(U*1),U;K	M,M;AR	R12B;V	R12B,W;K	U,U;AY	R13B;V	R13B,Z;I	W,Z;Y	ak;C	4(L),W;A(W)(F*1),W;I	G,W;Q	a7;A$1,W;R	ac;a7:K	W,W;Q	a8;X	W,W;R	ac;a8:A	G,Z;R	aa;a9:w	W;w	G;A	76a,N;aa:A	W,c;V(c)(F*1),c;A	G,N;V(N)(F*1),N;I	N,c;Q	ab;K	c,c;Q	a9;A	Z,G;A	76a,N;A$1,W;R	ac;ab:A	Z,G;A	76a,N;X	W,W;ac:K	W,W;Y	ak;I	M,U;Q	ad;A$1,U;R	aj;ad:K	U,U;Q	ae;X	U,U;R	aj;ae:K	M,M;Q	af;X	U,U;R	aj;af:A	M,W;R	ah;ag:w	U;w	M;ah:A	U,Z;V(Z)(F*1),Z;A	M,c;V(c)(F*1),c;I	c,Z;Q	ai;K	Z,Z;Q	ag;A	W,M;A$1,U;R	aj;ai:A	W,M;X	U,U;aj:K	U,U;Q	al;ak:A	L,L;A(L)(F*1),L;K	L,L;Q	a6;R	a5;al:C	12(L),M;A(M)(F*1),M;K	M,M;Y	an;C	4(M),N;A(N)(F*1),N;K	N,N;Y	am;C	16(M),S;A(F)(S*1),S;A	H,L;V(L)(F*1),L;A	S,U;X$15104,S;Ag$15,U;K	L,L;Y	ap;C	1(H),W;R	b3;am:X	D,D;R	ao;an:X	D,D;ao:
A D,r0+24(FP)
d
ap:A	M,L;A(L)(F*1),L;C(S)(S*8),S;C(S)(S*8),W;T	U,S;AH	N;Ag$7,S;C(S)(S*4),S;T	W,S;Ag$7,S;C(S)(S*4),S;X	S,W;A	S,U;Ag$14,S;T	W,S;X	S,U;A	S,W;Ag$26,S;T	U,S;X	S,W;A	S,U;Ag$5,S;T	W,S;X	S,U;Ag$24,S;T	U,S;A	N,U;j	S,N;C(N)(N*4),W;C(L)(W*4),W;A	W,Z;A(Z)(F*1),Z;K	Z,Z;Y	aq;A	M,52a;A	L,68a;A	S,64a;A	U,72a;A	N,60a;X	G,G;R	as;aq:X	D,D;R	ao;ar:A	W,Z;A	S,W;A	c,S;as:A	S,c;AD$-2147483648,S;I	Z,S;Q	aw;A	W,56a;A	G,48a;C	4(W),S;C	12(M),Z;A(F)(Z*1),Z;A(F)(S*1),J;K	Z,Z;Y	at;I	H,J;Q	at;C	8(W),S;A(F)(S*1),S;K	S,S;Q	at;C	12(W),S;A(F)(S*1),S;K	S,S;Y	b0;at:A	H,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	au;B	F,D;A	48a,G;A	52a,M;A	60a,N;A	68a,L;A	72a,U;A	56a,W;A	64a,c;B	H,F
A	l3+20(FP),H
R	aw;au:A	56a,M;C	8(M),N;A(N)(H*1),N;K	N,N;Y	av;B	F,D;A	48a,G;A	60a,N;A	68a,L;A	72a,U;A	M,W;A	64a,c;B	H,F
A	l3+20(FP),H
A	52a,M;R	aw;av:C	12(M),N;A(N)(H*1),N;K	N,N;Y	b1;B	F,D;A	48a,G;A	60a,N;A	68a,L;A	72a,U;A	M,W;A	64a,c;B	H,F
A	l3+20(FP),H
A	52a,M;aw:C(N)(G*1),S;C	1(S),S;C(N)(G*1),Z;K	S,U;Y	ax;C	20(W),S;R	ay;ax:A	L,S;ay:A	S,W;A(F)(W*1),W;K	W,W;Y	az;w	G;t	W,Z;w	Z;j	U,Z;I	Z,G;z	ar;X	D,D;R	ao;az:X	D,D;R	ao;b0:A	W,M;B	F,H;b1:C	16(M),G;A(H)(G*1),D;R	ao;b2:w	W;A	L,G;A	U,L;A	G,U;b3:V	R10B,L;T	L,S;C(S)(S*8),S;C(S)(U*1),L;A	W,U;V(U)(F*1),U;Ag$7,L;C(L)(L*4),L;K	U,U;Q	b2;A	L,U;R	ap

TEXT ·Fn37307(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;t	H,F;I	F,$65536;AI	a0;P Hp16(SB);R	ai;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
C-32(M),F;A	F,80(D);I	G,$2;z	ac;I	G,$1;Y	a1;X	G,G;R	a2;a1:B D,(f);A J,8a;P ·gcasmFwdFn16150(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	ad;B	32(G),F
A	l0+8(FP),J
C	8(J),H;A(F)(H*1),F;K	F,F;Q	ab;A	D,G
B	m+0(FP),D
a2:A	G,56a;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn37336(SB);v 16a,X0
B	m+0(FP),D
I	40(D),$0;Q	ad;Ad	X0,X0;Q	a3;JPC	a4;a3:X	H,H;R	a9;a4:Q	a5;JPC	a6;a5:X	H,H;R	a9;a6:v	·gcf64_c1e0000000000000(SB),X1;Ad	X0,X1;AF	a7;A$-2147483648,H;R	a9;a7:v	·gcf64_41e0000000000000(SB),X1;Ad	X1,X0;AF	a8;A$2147483647,H;R	a9;a8:CVTTSD2SL	X0,H;a9:v	·gcf64_3ff0000000000000(SB),X1;Ad	X1,X0;A$0,J;Aw	H,J;v	·gcf64_401c000000000000(SB),X1;Ad	X0,X1;A$0,H;Aw	J,H;A	56a,J;K	J,J;Y	aa;B	32(D),M;l	·_consts+1848(SB),M;E(M),M;B	64(D),N;k	N,M;AB	ah;B	56(D),N;AE$4,M;B(N)(M*1),S;B	8(N)(M*1),F;B	Ty8(SB),M;k	S,M;Q	ag;A	H,52a;B(F),G;r$-24;P	G;r$24
B	m+0(FP),D
I	40(D),$0;Q	ad;A	52a,H;aa:u$2,H;C	26754128(H),J;B D,(f);A J,8a;P ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	ad;A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn16176(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	ad
A	l0+8(FP),J
A	D,F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn16145(SB)
B	m+0(FP),F
I	40(F),$0;Q	ad;R	af;ab:A	H,60a;B	G,D;A$11,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn16139(SB)
B	m+0(FP),F
I	40(F),$0;Q	ad;B	32(F),D;A	60a,G;A$11,(D)(G*1);R	af;ac:A$12,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn16139(SB)
B	m+0(FP),F
I	40(F),$0;Y	ae;ad:
d
ae:
A	l0+8(FP),D
K	D,D;Y	af;B	32(F),G;T$8,D;A$12,(G)(D*1);af:T$32,80(F)
d
ag:B	S,D;B	M,J;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:R	ai

TEXT ·Fn37311(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,M;t	H,F;I	F,$65536;AI	a0;P Hp16(SB);R	ai;a0:
B	D,m+0(FP)
A	J,l0+8(FP)
C-32(M),F;A	F,80(D);I	G,$2;z	ac;I	G,$1;Y	a1;X	G,G;R	a2;a1:B D,(f);A J,8a;P ·gcasmFwdFn16150(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	ad;B	32(G),F
A	l0+8(FP),J
C	8(J),H;A(F)(H*1),F;K	F,F;Q	ab;A	D,G
B	m+0(FP),D
a2:A	G,56a;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn37336(SB);v 16a,X0
B	m+0(FP),D
I	40(D),$0;Q	ad;Ad	X0,X0;Q	a3;JPC	a4;a3:X	H,H;R	a9;a4:Q	a5;JPC	a6;a5:X	H,H;R	a9;a6:v	·gcf64_c1e0000000000000(SB),X1;Ad	X0,X1;AF	a7;A$-2147483648,H;R	a9;a7:v	·gcf64_41e0000000000000(SB),X1;Ad	X1,X0;AF	a8;A$2147483647,H;R	a9;a8:CVTTSD2SL	X0,H;a9:v	·gcf64_3ff0000000000000(SB),X1;Ad	X1,X0;A$0,M;Aw	H,M;v	·gcf64_401c000000000000(SB),X1;Ad	X0,X1;A$0,H;Aw	M,H;A	56a,J;K	J,J;Y	aa;B	32(D),M;l	·_consts+1848(SB),M;E(M),M;B	64(D),N;k	N,M;AB	ah;B	56(D),N;AE$4,M;B(N)(M*1),S;B	8(N)(M*1),F;B	Ty8(SB),M;k	S,M;Q	ag;A	H,52a;B(F),G;r$-24;P	G;r$24
B	m+0(FP),D
I	40(D),$0;Q	ad;A	52a,H;aa:C(H)(H*1),G;C(G)(G*4),J;C	26754256(J),J;B D,(f);A J,8a;P ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	ad;A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn16176(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	ad
A	l0+8(FP),J
A	D,F;B	G,D;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn16145(SB)
B	m+0(FP),F
I	40(F),$0;Q	ad;R	af;ab:A	H,60a;B	G,D;A$11,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn16139(SB)
B	m+0(FP),F
I	40(F),$0;Q	ad;B	32(F),D;A	60a,G;A$11,(D)(G*1);R	af;ac:A$12,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn16139(SB)
B	m+0(FP),F
I	40(F),$0;Y	ae;ad:
d
ae:
A	l0+8(FP),D
K	D,D;Y	af;B	32(F),G;T$8,D;A$12,(G)(D*1);af:T$32,80(F)
d
ag:B	S,D;B	M,J;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:R	ai

TEXT ·Fn37361(SB),$104-32
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B l2+16(FP),M
B	32(D),F;A	J,H;V(H)(F*1),N;I	N,$1;Q	a1;C	8(J),N;B(N)(F*1),S;C	16(J),L;Au(F)(L*1),S;k	M,S;CMOVQHI	S,M;Al	M,M;Y	a0
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
B	F,88a;B	H,80a;A	N,52a;A	L,48a;B	M,72a;X	S,S;R	a3;a0:X	D,D;R	a2;a1:X	D,D;a2:
B D,r0+24(FP)
d
a3:B	M,U;Au	S,U;V(H)(F*1),W;A$4294967295,Z;k	Z,U;CMOVQLS	Z,U;I	W,$1;Q	a6;B(L)(F*1),W;AN(U)(W*1),c;k	W,c;AO	a6;B(F)(N*1),D;k	D,c;AF	a5;C	4(J),D;A(F)(D*1),D;K	D,D;Q	a4
B	m+0(FP),D
X	W,W;R	a7;a4:B	c,(F)(L*1);T	D,W
B	m+0(FP),D
R	a7;a5:
B	m+0(FP),D
a6:y$0,(F)(H*1);X	W,W;a7:K	U,U;Y	a8;B	S,64a;B	U,56a;C(S)(G*1),J;A	W,G;B	U,M;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	88a,F
A	l0+8(FP),J
B	80a,H;B	72a,M;A	52a,N;B	64a,S;A	48a,L;B	56a,U;A$4294967295,Z;a8:l	U,S;k	M,S;AO	a3;B	S,D;R	a2

TEXT ·Fn37441(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
AQ	AL,(D);A$112,J;B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D;K	D,D;Q	a1
A	l0+8(FP),G
K	G,G;Y	a0
B	m+0(FP),F
B	32(F),F;C	4(G),J;A$0,(F)(J*1);A	G,G;A$14,(F)(G*1);a0:X	D,D
A D,r0+16(FP)
d
a1:A	D,44a
B	m+0(FP),D
A$24,J;B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;K	D,D;Q	a2
A	l0+8(FP),H
K	H,H;Y	a3;C	4(H),M;A$0,(F)(M*1);A	H,H;A$14,(F)(H*1);R	a3;a2:C	16(D),H;A$0,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;A$0,(F)(H*1);a3:A	44a,J;C	92(J),H;A	D,(F)(H*1);K	D,D;Q	a4;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB);X	D,D
A D,r0+16(FP)
d
a4:A	J,G;B$0,(F)(G*1);C	8(J),G;C	16(J),H;A$0,(F)(H*1);A	G,G;B$0,(F)(G*1);C	104(J),G;B$0,(F)(G*1);C	96(J),G;A$0,(F)(G*1);C	20(J),G;B$0,(F)(G*1);C	28(J),G;B$0,(F)(G*1);C	33(J),G;B$0,(F)(G*1);C	48(J),G;B$0,(F)(G*1);C	56(J),G;B$0,(F)(G*1);C	64(J),G;A$0,(F)(G*1);C	72(J),G;B$0,(F)(G*1);C	80(J),G;B$0,(F)(G*1);C	88(J),G;A$0,(F)(G*1);A	J,D
A D,r0+16(FP)
d

TEXT ·Fn37446(SB),$56-28
O
B m+0(FP),D
E l0+8(FP),J
v l1+16(FP),X0
AQ	AL,(D);K	J,J;Q	a0;X	D,D;R	a8;a0:
B	D,m+0(FP)
B	32(D),H;C	4(J),M;A(M)(H*1),M;K	M,M;Y	a4;C	32(J),N;v(H)(N*1),X1;Ay	X2,X2;Ad	X2,X0;AO	a1;Ay	X0,X0;a1:v	·gcf64_3ff0000000000000(SB),X2;Ad	X0,X2;AO	a2;v	·gcf64_3ff0000000000000(SB),X0;a2:C	56(J),N;v(H)(N*1),X3;C	48(J),N;v(H)(N*1),X4;C	40(J),N;v(H)(N*1),X5;SUBSD	X4,X3;MULSD	X3,X0;AZ	X4,X0;MOVUPS	X0,X3;SUBSD	X5,X3;Ad	X1,X3;AO	a3;Ad	X5,X2;AB	a4;Ad	X2,X0;Q	a4;JPS	a4;a3:A	J,S;C	12(J),L;B	64(D),U;E	M,M;A(S)(H*1),S;A(L)(H*1),G;k	U,M;AB	ac;B	56(D),H;AE$4,M;B(M)(H*1),L;B	8(M)(H*1),F;B	Ty15(SB),H;k	L,H;Q	ab
A	J,l0+8(FP)
v	X0,40a;A	N,36a;B(F),H;A	S,J;P	H
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),H;A	36a,M;v	40a,X0;v	X0,(H)(M*1)
A	l0+8(FP),J
a4:C	16(J),M;A(M)(H*1),M;K	M,M;Y	a7;A	J,N;C	24(J),S;B	64(D),L;E	M,M;A(H)(N*1),J;A(S)(H*1),G;k	L,M;AB	aa;B	56(D),H;AE$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;k	N,H;Q	a9;B(F),H;P	H
B	m+0(FP),H
I	40(H),$0;Y	a6;a5:X	D,D
A D,r0+24(FP)
d
a6:K	D,D;Y	a7;A$-1,D;R	a8;a7:X	D,D;a8:
A D,r0+24(FP)
d
a9:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	L,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);AT	D,D

TEXT ·Fn3753(SB),$48-24
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	J,G;l	32(D),G;A(G),J;B D,(f);A J,8a;P ·gcasmFwdFn3761(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a2;K	D,D;Y	a1;B	32(G),G;A	D,F
A	l3+20(FP),J
A	J,(G)(F*1);C	20(D),F
A	l2+16(FP),J
A	J,(G)(F*1)
A	l0+8(FP),F
T$8,F;w(G)(F*1)
A	l1+12(FP),F
A	F,F;A(G)(F*1),H;K	H,H;Y	a0;C	20(H),F;A(F)(G*1),F;I	J,F;Q	a6;R	a3;a0:A	D,(G)(F*1);a1:
d
a2:
d
a3:C	12(H),F;A(G)(F*1),J;K	J,J;Y	a4;C	12(D),M;A	J,(G)(M*1);a4:A	D,(G)(F*1);C	16(H),F;A(G)(F*1),F;T$16,D;A	F,(G)(D*1)
d
a5:A	M,H;a6:I	J,F;AB	a7;C	4(H),F;A(F)(G*1),M;K	M,M;Q	a8;R	a9;a7:C	8(H),F;A(F)(G*1),M;K	M,M;Y	ab;a8:C	20(M),F;A(F)(G*1),F;I	J,F;Q	a5;R	aa;a9:C	16(D),J;A	H,(G)(J*1);A	D,(G)(F*1)
d
aa:A	M,H;R	a3;ab:C	16(D),J;A	H,(G)(J*1);A	D,(G)(F*1)
d

TEXT ·Fn37551(SB),$32-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
C	40(J),H;l	32(D),H;E(H),H;B	64(D),N;k	N,H;AB	a6;B	56(D),N;AE$4,H;B(N)(H*1),S;B	8(N)(H*1),F;B	Ty0(SB),H;k	S,H;Q	a5
B	D,m+0(FP)
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B(F),H;A	M,G;P	H
B	m+0(FP),H
I	40(H),$0;Q	a1;B	32(H),G;K	D,D;Y	a0
A	l2+16(FP),F
C(F)(D*8),J;C-8(J),J;A	J,J;A(J)(G*1),J
A	l0+8(FP),H
C	72(H),M;A(G)(M*1),M;I	M,J;Q	a2;C	32(H),M;A(M)(G*1),M;C	20(H),N;A(N)(G*1),N;t	N,M;w	M;C	76(H),S;A(S)(G*1),S;I	S,M;Ah	M,S;I	J,S;z	a2;A	H,M;C(F)(D*8),F;C-4(F),F;A	F,F;A(M)(G*1),M;A(F)(G*1),F;R	a4;a0:
A	l0+8(FP),H
X	J,J;R	a2;a1:X	D,D
A D,r0+24(FP)
d
a2:
A	l1+12(FP),F
A	F,F;A	D,(G)(F*1);C	24(H),F;w(G)(F*1);A	J,D
A D,r0+24(FP)
d
a3:A	U,N;a4:C(M)(N*1),L;C(L)(J*1),L;C-1(L),L;A	L,L;V(L)(G*1),L;A	N,U;t	F,N;T	M,N;C(N)(J*1),N;C-2(N),N;A	N,N;V(N)(G*1),N;I	N,L;Q	a2;w	J;I	S,J;Q	a3;A	S,J;R	a2;a5:B	S,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a6:P	Tbnd(SB);AT	D,D

TEXT ·Fn37775(SB),$96-20
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),G;A	G,76a;C-16(G),F;A	F,80(D);T$-4,G;A$28254700,M;A$28254704,H;A$1,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn14097(SB);E 32a,D
B	m+0(FP),F
B	32(F),S;I	D,$-1;Q	a0;A$-1,D;R	a3;a0:A	D,84a;B	·_consts+896(SB),H;A(S)(H*1),G;A	G,80a;A	D,J;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37760(SB);E 16a,D;K	D,D;Q	a1
B	m+0(FP),F
X	D,D;R	a4;a1:
B	m+0(FP),F
B	32(F),H;l	·_consts+304(SB),H;A(H),H;I	H,$44;Y	a2;C-45(H),M;I	M,$17;AB	a4;I	H,$63;Y	a2;I	H,$31;Y	a2;I	H,$2;Q	a4;a2:B	F,D;A	84a,J;A	80a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37761(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;B	·_consts+304(SB),M;A(H)(M*1),M;I	M,$54;Q	a4;B	H,S;a3:A$44,28254668(S);a4:A	76a,G;A	G,80(F)
A D,r0+16(FP)
d

TEXT ·Fn37953(SB),$96-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;B	·_consts+304(SB),H;B	·_consts+408(SB),M;A(M)(F*1),N;A(H)(F*1),H;K	N,N;Q	a0;A$28255024,(F)(M*1);A$28255024,N;a0:
A	J,l0+8(FP)
I	H,$76;AB	a1;X	H,H;a1:
B	D,m+0(FP)
B	·_consts+416(SB),M;C(M)(H*2),H;A	H,H;n(F)(H*1),J;C	20(N),H;A(H)(F*1),G;T$26781896,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37851(SB);E 16a,D;A	D,56a
B	m+0(FP),F
B	32(F),H;B	·_consts+1856(SB),M;A(H)(M*1),M;K	M,M;Aa	a6;B	·_consts+1864(SB),N;A(N)(H*1),N;I	N,$28255056;Y	a2;A	M,76a;B	F,D;B D,(f);P ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),H;A	56a,D
B	m+0(FP),F
A	76a,M;a2:B	·_consts+1872(SB),N;A(N)(H*1),N;j$-1073741825,M;I	N,M;Y	a5;B	·_consts+1856(SB),S;A(H)(S*1),L;K	L,L;A	N,U;s	L,N;A	N,(H)(S*1);Y	a4;B	·_consts+1856(SB),N;A(H)(N*1),S;AD$1073741824,U;K	S,S;A	U,L;s	S,U;A	U,(H)(N*1);Y	a3;A	L,84a;R	ae;a3:A$1,G;R	ac;a4:A$1,G;R	ac;a5:X	G,G;R	ac;a6:A$1,G;a7:A	G,80a;B	·_consts+1880(SB),M;B	·_consts+1888(SB),N;A(H)(M*1),M;A	M,68a;A(H)(N*1),N;A	N,64a
A	l0+8(FP),J
K	J,J;Y	a8;A	J,S;V(H)(S*1),H;K	H,H;Y	a8;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D
A	l0+8(FP),J
A	D,G;A$1,M;A$27963088,H
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a9;A$58,J;A$27963088,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37942(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a9;A$32,J;A$27963088,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37942(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a9;A	56a,D
B	m+0(FP),F
a8:A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	56a,J;A	D,G;A$1,M;A$27963088,H
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a9;A$10,J;A$27963088,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37942(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	aa;a9:
d
aa:B	32(F),D;B	·_consts+1888(SB),G;A	64a,F;A	F,(D)(G*1);B	·_consts+1880(SB),G;A	68a,F;A	F,(D)(G*1);A	80a,G;K	G,G;Q	ab;B	·_consts+1856(SB),G;A$0,(D)(G*1);ab:
d
ac:K	G,G;AY	DIB;V	DIB,G;R	a7;ad:A	U,L;ae:AA$30,S;AF	af;A	S,N;AD$1073741824,S;B	·_consts+1856(SB),U;A(H)(U*1),W;I	N,W;Am	S,W;A	W,(H)(U*1);Q	aj;af:A	80(F),N;C-16(N),U;A	U,80(F);A$-100,G;R	ah;ag:T$4,G;ah:B	·_consts+1856(SB),U;A(H)(U*1),U;I	U,S;Q	ai;C-4(N),U;A$0,(H)(U*1);B	·_consts+1856(SB),W;A(H)(W*1),W;I	W,S;Q	ai;A$0,(H)(U*1);B	·_consts+1856(SB),W;A(H)(W*1),W;I	W,S;Q	ai;A$0,(H)(U*1);B	·_consts+1856(SB),W;A(H)(W*1),W;I	W,S;Q	ai;A$0,(H)(U*1);I	G,$-4;Q	ag;B	·_consts+1856(SB),U;A(H)(U*1),U;I	U,S;Q	ai;A	N,72a;A	S,60a;R	al;ai:A	N,80(F);aj:B	·_consts+1856(SB),N;A(H)(N*1),S;K	S,S;A	L,U;s	S,L;A	L,(H)(N*1);Q	ad;A$1,G;R	ac;ak:B	D,F;A	G,S;al:B	F,D;A$27963156,J;A	S,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn38010(SB);E 24a,D
B	m+0(FP),D
B	32(D),F;B	·_consts+1856(SB),H;A(F)(H*1),H;A	60a,G;I	H,G;Y	ak;A	56a,D;A	72a,N;A	84a,L;B	F,H
B	m+0(FP),F
R	ai

TEXT ·Fn37992(SB),$56-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-32(H),M;A	M,80(D);A	G,N;V(F)(N*1),N;K	N,N;Y	a0;C	1(G),S;V(S)(F*1),S;K	S,S;Y	a0;C-8(H),S;B$0,(F)(S*1);C-16(H),S;B$0,(F)(S*1);C-24(H),S;B$0,(F)(S*1);A	M,M;B$0,(F)(M*1);C	1(G),M;R	ag;a0:AK	R8B,G;V	CL,G;K	G,G;Y	a8;K$3,J;Q	a1;A	J,M;R	a5;a1:A	J,M;V(F)(M*1),M;K	M,M;Y	a7;I	M,G;Y	a6;C	1(J),M;K$3,M;Q	a2;A	M,N;A	J,M;A	N,J;R	a5;a2:A	M,N;V(N)(F*1),N;K	N,N;Y	aa;I	N,G;Y	aa;C	2(J),M;K$3,M;Q	a3;A	M,N;A	J,M;A	N,J;R	a5;a3:A	M,N;V(N)(F*1),N;K	N,N;Y	aa;I	N,G;Y	aa;C	3(J),M;K$3,M;Q	a4;A	M,N;A	J,M;A	N,J;R	a5;a4:A	M,N;V(N)(F*1),N;K	N,N;Y	aa;I	N,G;Y	aa;C	4(J),M;A	M,N;A	J,M;A	N,J;a5:A	J,N;A(N)(F*1),N;C-16843008(N),S;AS	S;AD	N,S;j$-2139062144,S;I	S,$-2139062144;Q	ac;R	ab;a6:A	J,G;R	a9;a7:A	J,G;R	a9;a8:
B	D,m+0(FP)
A	J,l0+8(FP)
A	H,44a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D
A	l0+8(FP),G
C(D)(G*1),J
B	m+0(FP),D
A	44a,H;a9:A	H,80(D);t	G,J;A	J,D
A D,r0+16(FP)
d
aa:A	J,G;A	M,J;R	a9;ab:Ak$16843009,G,S;X	S,N;C-16843008(N),S;AS	S;AD	S,N;j$-2139062144,N;I	N,$-2139062144;Q	ac;T$4,J;A	J,N;A(N)(F*1),N;C-16843008(N),S;AS	S;AD	N,S;j$-2139062144,S;I	S,$-2139062144;Y	ab;ac:AH	J;ad:w	J;A	J,N;V(N)(F*1),N;K	N,N;Y	ae;I	N,G;Q	ad;A	J,G;A	M,J;A	G,M;R	aa;ae:A	J,G;A	M,J;A	G,M;R	aa;af:w	M;ag:A	N,S;q$3,N;j$28,N;C(N)(H*1),N;C-32(N),N;A	N,N;AN(F)(N*1),L;E(L),L;E	S,G;A$1,S;u	G,S;E	S,S;ORQ	S,L;A	L,(F)(N*1);A	M,N;V(N)(F*1),N;K	N,N;Q	af;A	J,G;V(F)(G*1),G;K	G,G;Y	ah;A	J,M;R	aj;ah:A	J,G;R	a9;ai:A	G,N;A	J,G;A	N,J;aj:A	G,N;q$3,G;j$28,G;C(G)(H*1),G;C-32(G),G;A	G,G;A(F)(G*1),G;E	N,N;AA	N,G;AF	ak;C	1(J),G;A	G,J;V(J)(F*1),J;K	J,J;Q	ai;A	G,J;A	M,G;R	a9;ak:A	M,G;R	a9

TEXT ·Fn4095(SB),$0-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	G,G;A(F)(G*1),J;C	2(J),N;I	M,N;z	a0;A$254,D;R	a4;a0:I	H,$65535;AO	a1;C	1(J),M;A	M,(F)(G*1);A	J,J;y	SIB,(F)(J*1);q$8,H;A$2,D;R	a3;a1:C	4(J),N;I	M,N;z	a2;A$254,D;R	a4;a2:C	1(J),M;A	M,(F)(G*1);C-65536(H),M;A	M,N;q$10,M;A	J,J;y	DIB,(F)(J*1);A(F)(G*1),J;C	1(J),M;A	M,(F)(G*1);q$18,N;AD$216,N;A	J,J;y	R8B,(F)(J*1);A(F)(G*1),J;C	1(J),M;A	M,(F)(G*1);A	J,J;y	SIB,(F)(J*1);q$8,H;j$3,H;AD$220,H;A$4,D;a3:A(F)(G*1),J;C	1(J),M;A	M,(F)(G*1);A	J,G;y	SIB,(F)(G*1);a4:AK	AL,D
A D,r0+24(FP)
d

TEXT ·Fn4395(SB),$96-8
O
B m+0(FP),D
B	32(D),F;B	·_consts+96(SB),H;A(F)(H*1),H;K	H,H;Y	a0;B	·_consts+104(SB),H;A(H)(F*1),J;K	J,J;Q	a2;a0:B	·_consts+128(SB),H;B	·_consts+136(SB),N;A(N)(F*1),J;A	J,72a;A(H)(F*1),F;A	F,56a;A$4,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11465(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),G;A	72a,H;K	H,H;Y	a1;A	56a,M;A	H,J;X	N,N;R	a9;a1:X	M,M;R	a4;a2:A	J,76a;A$4,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11465(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;A	76a,M;A	M,H;u$2,H;B	32(F),N;K	H,H;Q	a3;B	N,G;R	a4;a3:A	D,60a;B	N,80a;B	·_consts+96(SB),S;A(N)(S*1),G;A	D,J;A	H,M;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),F
B	80a,G;A	76a,M;A	60a,D;a4:B	·_consts+112(SB),H;A(G)(H*1),J;K	J,J;Y	a7;A	D,64a;A	M,68a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a6;a5:
d
a6:B	32(G),G;A	64a,D;A	68a,M;a7:B	·_consts+120(SB),F;A	M,(G)(F*1);B	·_consts+112(SB),F;A	D,(G)(F*1)
d
a8:AH	H;T$4,N;a9:C(M)(N*1),S;A	S,S;B	·_consts+144(SB),L;A(L)(G*1),L;A(S)(G*1),S;K	L,L;Q	aa;X	L,L;R	ad;aa:A$27819700,U;R	ac;ab:T$4,U;ac:A	L,W;A(W)(G*1),W;I	W,S;Y	ad;A	U,L;A(L)(G*1),L;K	L,L;Q	ab;X	L,L;ad:C(N)(D*1),S;A	S,S;A	L,(G)(S*1);I	H,$1;Q	a8;A	J,M;R	a4

TEXT ·Fn4494(SB),$96-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,76a;C-32(H),N;A	N,80(D);B	·_consts+152(SB),N;A$0,(F)(N*1);C-8(H),N;A$0,(F)(N*1);C-4(H),N;y$0,(F)(N*1);C-24(H),N;A$9582293,(F)(N*1);B	·_consts+160(SB),N;A(N)(F*1),N;C-20(H),S;A	N,(F)(S*1);B	·_consts+168(SB),N;B(F)(N*1),N;T$-16,H;B	N,(F)(H*1);B	·_consts+176(SB),H;A(H)(F*1),J;X	G,G;X	M,M;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn11225(SB);E 32a,D
B	m+0(FP),D
I	40(D),$0;Q	a0;B	32(D),F;l	·_consts+176(SB),F;A(F),J;A$-1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11229(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a0;A	D,84a;A	76a,J;T$-24,J;C	20(D),H;K	D,D;A$0,M;s	H,M;B	F,D
A	l1+12(FP),G
B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn4493(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a0;B	32(F),G;A	84a,J;K	J,J;Y	a2;C	4(J),H;V(G)(H*1),H;AA$6,H;AF	a2;A	J,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Q	a2;A	D,80a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a1;a0:
d
a1:B	32(G),D;B	G,F;B	D,G;A	80a,D;a2:B	·_consts+184(SB),J;A	D,(G)(J*1);K	D,D;Y	a3;B	·_consts+152(SB),J;A	D,(G)(J*1);a3:A	76a,D;A	D,80(F)
d

TEXT ·Fn4519(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;A	H,N;C-8(M),S;A	S,(F)(N*1);A$8805266,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;I	D,$-1;Q	a0;A	60a,L;R	a8;a0:B	32(F),H;B	·_consts+192(SB),N;A(N)(H*1),N;C	80(N),S;A	60a,L;C-8(L),U;B(H)(U*1),W;V(H)(S*1),S;Al	W,W;AI	a1;V	R9B,S;I	S,$6;Q	a3;C	72(N),S;A(S)(H*1),S;T$16,S;A(H)(S*1),S;l	W,S;B	S,(H)(U*1);Al	S,S;Aa	a3;R	a2;a1:V	R9B,S;I	S,$6;Q	a6;B	W,S;a2:C	72(N),U;A(U)(H*1),U;T$16,U;A(H)(U*1),U;I	U,S;z	a7;a3:B	F,D;A$1,J;A$8961243,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:
d
a5:A	60a,L;R	a8;a6:B	W,S;a7:C	92(N),D;A	S,(H)(D*1)
A	l1+12(FP),D
T$8,D;A$3,(H)(D*1);a8:A	L,80(F)
d

TEXT ·Fn4691(SB),$0-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	J,J;A(J)(F*1),N;A	G,G;A(G)(F*1),S;A	S,L;j$-2,S;C(S)(N*1),U;K	H,H;AR	R12B;V	R12B,W;K	S,S;Y	a1;K	H,H;Y	a0;C(M)(H*4),H;A	N,D;A	M,W;R	a4;a0:A	N,D;A	M,H;R	a2;a1:A	N,D;A	M,H;a2:I	N,U;Q	a3;AA$0,L;z	a3;K	W,W;Y	a3;A	M,U;A$-1,(F)(U*1);T$4,M;C(S)(D*1),N;C	1(N),N;a3:A	N,(F)(J*1);C(D)(L*1),J;t	N,J;A	J,(F)(G*1);t	H,M;Aj$2,M;A	M,D
A D,r0+32(FP)
d
a4:A	N,Z;n(F)(Z*1),Z;A	M,c;A	Z,(F)(c*1);T$4,M;T$2,N;I	H,M;Ar	R13B;V	R13B,Z;I	N,U;z	a5;I	H,M;AO	a4;A	W,H;A	Z,W;R	a2;a5:A	W,H;A	Z,W;R	a2

TEXT ·Fn4698(SB),$40-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	N,N;A(N)(F*1),S;I	S,$1;Q	a2;A	J,J;A(F)(J*1),N;A	G,G;A(F)(G*1),S;A	S,L;j$-2,S;C(S)(N*1),U;I	H,$1;Ar	R12B;V	R12B,W;K	S,S;Y	a1;I	H,$2;AF	a0;B	G,24a;A	S,4a;C(M)(H*4),H;C-4(H),H;A	N,D;A	M,W;R	bf;a0:A	N,D;A	M,H;R	bc;a1:A	N,D;A	M,H;R	bc;a2:I	S,$2;Q	a5;A	J,J;A(F)(J*1),N;A	G,G;A(F)(G*1),S;A	S,L;j$-2,S;C(S)(N*1),U;I	H,$1;Ar	R12B;V	R12B,W;K	S,S;Y	a4;I	H,$2;AF	a3;B	G,24a;A	S,0a;C(M)(H*4),H;C-4(H),H;A	N,D;A	M,W;R	b3;a3:A	N,D;A	M,H;R	b0;a4:A	N,D;A	M,H;R	b0;a5:A	G,G;B	G,24a;A(F)(G*1),S;I	S,$2;AF	a9;A	J,L;A(F)(L*1),U;A	U,W;n(F)(W*1),W;A	W,Z;u$8,W;q$8,Z;AD	W,Z;n	Z,W;T$2,U;I	W,$65534;Q	a8;A	U,(F)(L*1);A$2,(F)(N*1);C-2(S),J;A	J,(F)(G*1);A(F)(L*1),N;A	J,U;j$-2,J;C(J)(N*1),W;I	H,$1;Ar	R13B;V	R13B,Z;K	J,J;Y	a7;I	H,$2;AF	a6;A	S,16a;A	J,8a;C(M)(H*4),H;C-4(H),H;A	N,D;A	M,Z;R	ar;a6:A	N,D;A	M,H;R	ao;a7:A	N,D;A	M,H;R	ao;a8:I	W,$65279;Q	a9;A	U,(F)(L*1);T$-2,S;A	S,(F)(G*1);a9:A$1,(F)(N*1);A	J,J;A(F)(J*1),N;A(F)(G*1),S;A	S,L;j$-2,S;C(S)(N*1),U;I	H,$1;Ar	R12B;V	R12B,W;K	S,S;Y	ab;I	H,$2;AF	aa;A	S,12a;C(M)(H*4),H;C-4(H),H;A	N,D;A	M,W;R	af;aa:A	N,D;A	M,H;R	ac;ab:A	N,D;A	M,H;ac:I	N,U;Q	ad;AA$0,L;z	ad;K	W,W;Y	ad;A	M,U;A$-1,(F)(U*1);C(S)(D*1),N;C	1(N),N;T$4,M;ad:A	N,(F)(J*1);C(D)(L*1),J;t	N,J;A	J,(F)(G*1);t	H,M;Aj$2,M;A	M,D
A D,r0+32(FP)
d
ae:A	12a,S;A	W,N
A	l2+16(FP),W
af:C	1(N),Z;V(Z)(F*1),Z;A	N,c;V(F)(c*1),c;A	c,20a;u$8,c;A	20a,S;j$252,S;C	2(N),W;AD	c,Z;I	S,$216;Q	ai;I	W,U;z	aj;C	3(N),S;V(F)(S*1),S;C	2(N),c;V(F)(c*1),c;A	c,20a;u$8,c;A	20a,G;j$252,G;AD	c,S;I	G,$216;Q	ag;B	24a,G;R	aj;ag:T$4,N;I	G,$220;Q	ah;A	M,G;u$10,Z;j$1047552,Z;j$1023,S;AD	Z,S;T$65536,S;A	S,(F)(G*1);C	4(M),G;A	G,M;A	N,W;B	24a,G;R	am;ah:C	4(M),Z;A	S,(F)(Z*1);A	M,S;A$-1,(F)(S*1);C	8(M),G;A	G,M;A	N,W;B	24a,G;R	am;ai:I	S,$220;Q	ak;aj:A	M,N;A$-1,(F)(N*1);R	al;ak:A	M,N;A	Z,(F)(N*1);al:T$4,M;am:I	M,H;Av	R8B;V	R8B,N;I	W,U;z	an;I	M,H;AF	ae
A	l2+16(FP),H
A	12a,S;A	N,Z;A	W,N;A	Z,W;R	ac;an:
A	l2+16(FP),H
A	12a,S;A	N,Z;A	W,N;A	Z,W;R	ac;ao:I	N,W;Q	ap;AA$0,U;z	ap;K	Z,Z;Y	ap;A	M,U;A$-1,(F)(U*1);C(D)(J*1),N;C	1(N),N;T$4,M;ap:A	N,(F)(L*1);C(D)(S*1),J;t	N,J;T$-2,J;A	J,(F)(G*1);t	H,M;Aj$2,M;A	M,D
A D,r0+32(FP)
d
aq:
A	l2+16(FP),Z
A	G,N;A	J,M;B	24a,G;A	8a,J;ar:A	N,c;V(F)(c*1),c;C	1(N),J;V(J)(F*1),J;A	J,20a;u$8,J;A	20a,Z;j$252,Z;C	2(N),G;AD	J,c;I	Z,$216;Q	au;I	G,W;z	av;C	2(N),J;V(F)(J*1),J;C	3(N),Z;V(F)(Z*1),Z;A	Z,20a;u$8,Z;A	20a,S;j$252,S;AD	Z,J;I	S,$216;Q	as;A	16a,S;R	av;as:C	4(N),G;I	S,$220;Q	at;A	M,N;u$10,c;j$1047552,c;j$1023,J;AD	c,J;T$65536,J;A	J,(F)(N*1);C	4(M),J;A	16a,S;R	ay;at:C	4(M),N;A	J,(F)(N*1);A	M,N;A$-1,(F)(N*1);C	8(M),J;A	16a,S;R	ay;au:I	Z,$220;Q	aw;av:A	M,J;A$-1,(F)(J*1);R	ax;aw:A	M,J;A	c,(F)(J*1);ax:C	4(M),J;ay:I	J,H;Av	DIB;V	DIB,M;I	G,W;z	az;I	J,H;AF	aq
A	l2+16(FP),H
A	G,N;A	M,Z;B	24a,G;A	J,M;A	8a,J;R	ao;az:
A	l2+16(FP),H
A	G,N;A	M,Z;B	24a,G;A	J,M;A	8a,J;R	ao;b0:I	N,U;Q	b1;AA$0,L;z	b1;K	W,W;Y	b1;A	M,U;A$-1,(F)(U*1);C(S)(D*1),N;C	1(N),N;T$4,M;b1:A	N,(F)(J*1);C(L)(D*1),J;t	N,J;A	J,(F)(G*1);t	H,M;Aj$2,M;A	M,D
A D,r0+32(FP)
d
b2:A	0a,S;A	W,N
A	l2+16(FP),W
b3:A	N,Z;V(F)(Z*1),Z;C	1(N),c;V(c)(F*1),c;A	c,20a;u$8,c;A	20a,S;j$252,S;C	2(N),W;AD	c,Z;I	S,$216;Q	b6;I	W,U;z	b7;C	2(N),S;V(F)(S*1),S;C	3(N),c;V(F)(c*1),c;A	c,20a;u$8,c;A	20a,G;j$252,G;AD	c,S;I	G,$216;Q	b4;B	24a,G;R	b7;b4:T$4,N;I	G,$220;Q	b5;A	M,G;u$10,Z;j$1047552,Z;j$1023,S;AD	Z,S;T$65536,S;A	S,(F)(G*1);C	4(M),G;A	G,M;A	N,W;B	24a,G;R	ba;b5:C	4(M),Z;A	S,(F)(Z*1);A	M,S;A$-1,(F)(S*1);C	8(M),G;A	G,M;A	N,W;B	24a,G;R	ba;b6:I	S,$220;Q	b8;b7:A	M,N;A$-1,(F)(N*1);R	b9;b8:A	M,N;A	Z,(F)(N*1);b9:T$4,M;ba:I	M,H;Av	R8B;V	R8B,N;I	W,U;z	bb;I	M,H;AF	b2
A	l2+16(FP),H
A	0a,S;A	N,Z;A	W,N;A	Z,W;R	b0;bb:
A	l2+16(FP),H
A	0a,S;A	N,Z;A	W,N;A	Z,W;R	b0;bc:I	N,U;Q	bd;AA$0,L;z	bd;K	W,W;Y	bd;A	M,U;A$-1,(F)(U*1);C(S)(D*1),N;C	1(N),N;T$4,M;bd:A	N,(F)(J*1);C(L)(D*1),J;t	N,J;A	J,(F)(G*1);t	H,M;Aj$2,M;A	M,D
A D,r0+32(FP)
d
be:A	4a,S;A	W,N
A	l2+16(FP),W
bf:C	1(N),Z;V(Z)(F*1),Z;A	N,c;V(F)(c*1),c;A	c,20a;u$8,c;A	20a,S;j$252,S;C	2(N),W;AD	c,Z;I	S,$216;Q	bi;I	W,U;z	bj;C	3(N),S;V(F)(S*1),S;C	2(N),c;V(F)(c*1),c;A	c,20a;u$8,c;A	20a,G;j$252,G;AD	c,S;I	G,$216;Q	bg;B	24a,G;R	bj;bg:T$4,N;I	G,$220;Q	bh;A	M,G;u$10,Z;j$1047552,Z;j$1023,S;AD	Z,S;T$65536,S;A	S,(F)(G*1);C	4(M),G;A	G,M;A	N,W;B	24a,G;R	bm;bh:C	4(M),Z;A	S,(F)(Z*1);A	M,S;A$-1,(F)(S*1);C	8(M),G;A	G,M;A	N,W;B	24a,G;R	bm;bi:I	S,$220;Q	bk;bj:A	M,N;A$-1,(F)(N*1);R	bl;bk:A	M,N;A	Z,(F)(N*1);bl:T$4,M;bm:I	M,H;Av	R8B;V	R8B,N;I	W,U;z	bn;I	M,H;AF	be
A	l2+16(FP),H
A	4a,S;A	N,Z;A	W,N;A	Z,W;R	bc;bn:
A	l2+16(FP),H
A	4a,S;A	N,Z;A	W,N;A	Z,W;R	bc

TEXT ·Fn4899(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	J,H;A(H)(F*1),H;K	H,H;Y	a0
A	J,l0+8(FP)
A	G,l1+12(FP)
R	a9;a0:C	8(J),G;A(F)(G*1),G;K	G,G;Q	a3;a1:
d
a2:B	32(D),F;a3:A	G,H;B(F)(H*1),H;Al	H,H;AP	a4;A	G,40a;B	H,F;u$4,H;T	G,H;INCQ	F;R	a7;a4:C	8(G),H;A(F)(H*1),F;A	F,40a;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;A	40a,G;K	G,G;Q	a2;R	a1;a5:
d
a6:A	32a,H;T$-16,H;B	G,F;a7:A	H,32a;B	F,48a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	48a,G;DECQ	G;k	G,$1;AO	a6;B	32(D),F;A	40a,G;R	a4;a8:
A	l0+8(FP),J
A	F,H;B	G,F
A	l1+12(FP),G
a9:K	G,G;Y	ac;A	H,M;B(F)(M*1),M;Al	M,M;AP	ac;A	H,44a;B	M,F;u$4,M;T	H,M;INCQ	F;R	ab;aa:A	36a,M;T$-16,M;B	G,F;ab:A	M,36a;B	F,56a;A	M,J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	56a,G;DECQ	G;k	G,$1;AO	aa;B	32(D),F;A	44a,H;ac:C	8(H),G;A(F)(G*1),G;A	G,44a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G;A	44a,F;K	F,F;Q	a8
A	l0+8(FP),J
B	G,F;R	a0

TEXT ·Fn4929(SB),$104-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-16(M),H;A	H,80(D);C	16(J),N;C	28(J),S;A(S)(F*1),J;A	H,S;C-4(M),L;A(N)(F*1),N;A	N,64a;A	L,(F)(S*1);A$9223099,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a2;I	D,$-1;Y	a8;B	32(F),H;A	56a,N;C-4(N),S;A(S)(H*1),G;K	G,G;Y	a6;A	G,72a;C	16(G),S;A	64a,J;C-24688(J),L;A	L,U;B	U,80a;A(U)(H*1),W;A(S)(H*1),M;A	M,76a;K	W,W;Y	a0;C	16(W),S;A(S)(H*1),S;C(S)(M*1),Z;C-24684(J),c;A	c,c;A(H)(c*1),c;I	c,Z;AO	a4;R	a1;a0:A	M,Z;a1:A	Z,68a;B	F,D;A	L,J;A	Z,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13743(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Y	a3;a2:
d
a3:B	32(D),H;B	80a,F;A(F)(H*1),W;C	16(W),N;A(H)(N*1),S;A	72a,G;B	D,F;A	76a,M;A	56a,N;B	80a,U;A	68a,Z;a4:K	M,M;Y	a5;A	Z,60a;B	H,88a;C(W)(S*1),J;C	20(J),J;T$20,G;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB)
B	m+0(FP),F
B	88a,H;A	56a,N;B	80a,U;A	60a,Z;a5:A(H)(U*1),D;T$16,D;A	Z,(H)(D*1);A$3,D;R	a7;a6:A$2,D;a7:
A	l1+12(FP),G
T$8,G;A	D,(H)(G*1);R	a9;a8:A	56a,N;a9:A	N,80(F)
d

TEXT ·Fn5036(SB),$96-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;K	H,H;Q	a2
A	G,l1+12(FP)
B	·_consts+200(SB),H;A(H)(F*1),H;A	80(D),M;A	M,56a;C-48(M),N;A	N,72a;A	N,80(D);K	H,H;Q	a0;C-40(M),S;B$0,(F)(S*1);C-40(M),H;X	F,F;R	a1;a0:A	H,S;A(S)(F*1),F;a1:A	H,64a;A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn13257(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),F
A	l1+12(FP),N
C	8(N),S;A$775,(F)(S*1);A	N,S;A	D,(F)(S*1);A	64a,S;A	S,L;A(L)(F*1),U;K	U,U;Y	a4;B	L,80a;X	D,D;X	J,J;R	a6;a2:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Q	a3
d
a3:
d
a4:A	56a,D;A	D,80(G)
d
a5:A	68a,L;T$8,L;B	D,G;A	64a,S;A	L,D;A	N,J;a6:A	D,68a;A	J,60a;C(S)(D*1),N;C	8(N),N;A	N,N;B(F)(N*1),N;A	72a,H;A	H,S;B	N,(F)(S*1);A	56a,J;T$-32,J;A	J,76a;B	G,D;A$25,G;A$8442292,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11088(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),F;B	·_consts+208(SB),N;A	68a,S;T	S,N;A(N)(F*1),G;B	·_consts+216(SB),N;T	S,N;A(N)(F*1),M
A	l1+12(FP),J
A	76a,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),F;A	60a,N;w	N;B	80a,S;A(S)(F*1),L;I	L,N;AO	a5;B	D,G;R	a4

TEXT ·Fn5056(SB),$72-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),H;A	80(D),N;A	N,56a;C-16(N),S;A	S,80(D);A	J,L;A(L)(H*1),L;K	L,L;Y	a2;C	8(L),U;A(H)(U*1),U;I	U,$1;AB	a2;A	L,M;A(M)(H*1),M;A(H)(M*1),M;A(M)(H*1),J;C	864(J),M;A(M)(H*1),M;T$124,M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a8;B	56(D),M;AE$4,H;B(M)(H*1),L;B	8(M)(H*1),F;B	Ty16(SB),H;k	L,H;Q	a7
A	G,l1+12(FP)
A	S,60a;B(F),G;r$-32;P	G;r$32
B	m+0(FP),G
I	40(G),$0;Q	a4;B	32(G),F;k	D,$-1;Q	a0
A	l1+12(FP),J
C	8(J),H;A$4,(F)(H*1);A	J,J;B$-1,(F)(J*1);B	G,D;A	56a,N;X	G,G;R	a6;a0:B$9223372036854775806,H;k	D,H;AO	a1
A	l1+12(FP),J
C	8(J),H;A$4,(F)(H*1);A	J,J;B	D,(F)(J*1);B	G,D;A	56a,N;X	G,G;R	a6;a1:A	60a,M;A	M,H;B	D,(F)(H*1);B	G,D;X	J,J;A$8442292,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13852(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;B	32(F),G
A	l1+12(FP),J
C	8(J),H;A$262,(G)(H*1);A	J,J;A	D,(G)(J*1);B	F,D;A	56a,N;X	G,G;R	a6;a2:K	M,M;Y	a3;A$-1,G;R	a6;a3:X	J,J;A$8505515,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:B	F,D;A	56a,N;A$-1,G;a6:A	N,80(D);A	G,D
A D,r0+24(FP)
d
a7:B	L,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);AT	D,D

TEXT ·Fn5075(SB),$96-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,S;t	N,H;I	H,$65536;AI	a0;P Hp16(SB);R	af;a0:
B	D,m+0(FP)
B	32(D),H;C-32(S),N;A	N,80(D);A	J,N;A(N)(H*1),N;K	N,N;Y	a3;C	8(N),S;A(H)(S*1),S;I	S,$1;AB	a3;A	N,M;A(M)(H*1),J;C	60(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	ae;B	56(D),M;AE$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),H;k	N,H;Q	ad
A	G,l1+12(FP)
A	J,76a;B(F),G;r$-32;P	G;r$32
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),H;K	D,D;Y	a2;A	76a,J;C	96(J),M;l	M,H;E(H),H;B	64(G),M;k	M,H;AB	ac;B	56(G),M;AE$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty2(SB),H;k	N,H;Q	ab;A	D,68a;B(F),H;B	G,D;r$-32;P	H;r$32
B	m+0(FP),G
I	40(G),$0;Q	a6;K	D,D;Q	a1;B	32(G),H;R	a2;a1:A	D,64a;B	G,D;B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F
A	l1+12(FP),J
C	8(J),H;A$775,(F)(H*1);A	J,H;A	D,(F)(H*1);X	D,D;A	64a,H;R	aa;a2:
A	l1+12(FP),F
T$8,F;A$1,(H)(F*1);R	a8;a3:K	M,M;Y	a4;A$-1,G;R	a7;a4:X	J,J;A$8505515,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6;A$-1,D;a5:T$32,80(F)
A D,r0+24(FP)
d
a6:X	D,D
A D,r0+24(FP)
d
a7:B	D,F;A	G,D;R	a5;a8:B	G,D;X	G,G;R	a7;a9:B	32(D),N;A	72a,S;T$4,S;B	D,G
A	l1+12(FP),J
B	F,D;B	N,F;A	S,H;aa:A	H,72a;B	D,80a;A	H,H;A(F)(H*1),M;B	D,F;B	G,D;B	F,G;B D,(f);A J,8a;B G,16a;B M,24a;P ·gcasmFwdFn11558(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	80a,F;INCQ	F;A	68a,H;A	H,N;k	N,F;Q	a9;B	D,G;R	a8;ab:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:R	af

TEXT ·Fn5076(SB),$72-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),H;A	80(D),N;A	N,60a;C-32(N),S;A	S,80(D);A	J,L;A(L)(H*1),L;K	L,L;Q	a1;K	M,M;Y	a0;A$-1,G;R	a7;a0:C	24(J),F;A(F)(H*1),F;T$4,F;A(F)(H*1),F;A	S,N;A	F,(H)(N*1);X	J,J;A$9048228,G;A	S,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;B	F,D;A	60a,N;A$-1,G;R	a7;a1:C	8(L),S;A(H)(S*1),S;I	S,$1;AO	a3;K	M,M;Y	a2;A$-1,G;R	a7;a2:X	J,J;A$8505515,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;B	F,D;A	60a,N;A$-1,G;R	a7;a3:A	L,M;A(M)(H*1),J;C	56(J),M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a9;B	56(D),M;AE$4,H;B(M)(H*1),S;B	8(M)(H*1),F;B	Ty16(SB),H;k	S,H;Q	a8
A	G,l1+12(FP)
B(F),G;r$-32;P	G;r$32
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),F;B$9223372036854775806,H;k	D,H;AO	a4
A	l1+12(FP),J
C	8(J),H;A$4,(F)(H*1);A	J,J;B	D,(F)(J*1);B	G,D;A	60a,N;X	G,G;R	a7;a4:A	60a,M;C-16(M),H;B	D,(F)(H*1);T$-16,M;B	G,D;X	J,J;A$8442292,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13852(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+24(FP)
d
a6:B	32(F),G
A	l1+12(FP),J
C	8(J),H;A$262,(G)(H*1);A	J,J;A	D,(G)(J*1);B	F,D;A	60a,N;X	G,G;a7:A	N,80(D);A	G,D
A D,r0+24(FP)
d
a8:B	S,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);AT	D,D

TEXT ·Fn5078(SB),$72-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),H;A	80(D),N;A	N,56a;C-16(N),S;A	S,80(D);A	J,L;A(L)(H*1),L;K	L,L;Y	a2;C	8(L),U;A(H)(U*1),U;I	U,$1;AB	a2;A	L,M;A(H)(M*1),M;A(M)(H*1),J;C	4(J),M;A(M)(H*1),M;T$88,M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a8;B	56(D),M;AE$4,H;B(M)(H*1),L;B	8(M)(H*1),F;B	Ty16(SB),H;k	L,H;Q	a7
A	G,l1+12(FP)
A	S,60a;B(F),G;r$-32;P	G;r$32
B	m+0(FP),G
I	40(G),$0;Q	a4;B	32(G),F;k	D,$-1;Q	a0
A	l1+12(FP),J
C	8(J),H;A$4,(F)(H*1);A	J,J;B$-1,(F)(J*1);B	G,D;A	56a,N;X	G,G;R	a6;a0:B$9223372036854775806,H;k	D,H;AO	a1
A	l1+12(FP),J
C	8(J),H;A$4,(F)(H*1);A	J,J;B	D,(F)(J*1);B	G,D;A	56a,N;X	G,G;R	a6;a1:A	60a,M;A	M,H;B	D,(F)(H*1);B	G,D;X	J,J;A$8442292,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13852(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;B	32(F),G
A	l1+12(FP),J
C	8(J),H;A$262,(G)(H*1);A	J,J;A	D,(G)(J*1);B	F,D;A	56a,N;X	G,G;R	a6;a2:K	M,M;Y	a3;A$-1,G;R	a6;a3:X	J,J;A$8505515,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:B	F,D;A	56a,N;A$-1,G;a6:A	N,80(D);A	G,D
A D,r0+24(FP)
d
a7:B	L,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);AT	D,D

TEXT ·Fn5158(SB),$64-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
A	80(D),F;A	F,48a;C-32(F),N;A	N,52a;B	32(D),L;A	N,80(D);I	S,$1;Y	a0;B	·_consts+224(SB),S;V(L)(S*1),S;AA$0,S;AF	a3;a0:A	J,F;A(F)(L*1),F;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13420(SB);B 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),H;Al	D,D;Aa	a2;k	D,$4096;z	a1
A	l2+16(FP),G
A	l3+20(FP),J
T	J,G;A	G,G;B	D,(H)(G*1);X	D,D;R	a7;a1:A	48a,M;C-8(M),N;B	D,(H)(N*1);C-16(M),N;B$4095,(H)(N*1);T$-16,M;B	F,D;A$2,J;A$9806107,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn5134(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;A$-1,D;R	a7;a2:A	52a,M;A	M,N;B	D,(H)(N*1);B	F,D;A$2,J;A$9806188,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn5134(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;A$-1,D;R	a7;a3:B	·_consts+232(SB),F;A(F)(L*1),J;A$8817738,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;K	D,D;Q	a4
B	m+0(FP),D
A$2,J;A$9777297,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn5134(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;A$-1,D;R	a7;a4:
B	m+0(FP),D
A$2,J;A$9802469,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn5134(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+32(FP)
d
a6:A$-1,D;a7:A	48a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn5303(SB),$24-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),D;B	·_consts+240(SB),F;A(F)(D*1),H;K	H,H;Y	a3;A	H,0a;A	H,M;A(D)(M*1),N;A	N,(D)(F*1);C	8(H),F;C	40(G),N;C	56(H),S;C	32(G),L;C	48(H),U;C	24(G),W;C	40(H),Z;C	16(G),c;A	c,12a;C	32(H),c;A	c,8a;C	8(G),c;A	c,4a;C	24(H),c;A	G,G;T$16,H;E	J,J;B	J,(D)(F*1);A$0,(D)(M*1);B(D)(N*1),F;B	F,(D)(S*1);B(D)(L*1),F;B	F,(D)(U*1);B(D)(W*1),F;B	F,(D)(Z*1);A	12a,F;B(D)(F*1),F;A	8a,J;B	F,(D)(J*1);A	4a,F;B(F)(D*1),F;B	F,(D)(c*1);B(D)(G*1),G;B	G,(D)(H*1);B	·_consts+248(SB),G;A(D)(G*1),F;K	F,F;Y	a0;B	·_consts+256(SB),F;A(D)(F*1),F;K	F,F;Q	a1;a0:A	0a,F;A	F,(D)(G*1);R	a2;a1:A	F,G;A	0a,F;A	F,(D)(G*1);a2:B	·_consts+264(SB),G;y$1,(D)(G*1);B	·_consts+256(SB),G;A	F,(D)(G*1);B	·_consts+272(SB),G;V(D)(G*1),G;I	G,$1;Q	a3;B	·_consts+280(SB),G;y$1,(D)(G*1);a3:
d

TEXT ·Fn5394(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,48a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),N;K	N,N;Q	a3;C	16(J),N;A(N)(F*1),J;C-32(J),N;A	N,N;A(N)(F*1),N;K	N,N;Y	a2;T$-88,J;A	J,H;V(F)(H*1),H;K	H,H;Q	a0;T$8,G;A$1,(F)(G*1);R	a4;a0:
A	G,l1+12(FP)
A	J,52a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),F;C	16(D),H;A	60a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a1;A	D,56a;B	F,64a;C	20(D),J;B	G,D;A	52a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	56a,D
B	m+0(FP),G
B	64a,F;A	60a,M;a1:
A	l1+12(FP),J
C	8(J),H;A$262,(F)(H*1);A	J,J;A	D,(F)(J*1);C(D)(M*1),D;C	20(D),D;A	D,D;y$0,(F)(D*1);B	G,D;A	48a,M;R	a4;a2:C	16(J),N;A(N)(F*1),N;T$4,N;A(N)(F*1),N;A	H,S;T$20,N;A	N,(F)(S*1);X	J,J;A$9022203,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a5;B	F,D;A	48a,M;R	a4;a3:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Q	a5;B	G,D;A	48a,M;a4:A	M,80(D)
d
a5:
d

TEXT ·Fn5506(SB),$80-12
O
B m+0(FP),D
E l0+8(FP),J
A	80(D),F;A	96(D),H;A	F,M;t	H,F;I	F,$65536;Aa	a0
B	D,m+0(FP)
B	32(D),F;C-32(M),H;A	H,80(D);C	4(J),H;A(H)(F*1),J;A	J,H;A(F)(H*1),M;K	M,M;Y	a2;A	J,56a;B	H,64a;C	40(J),M;A(M)(F*1),N;C	20(N),S;A(S)(F*1),S;K	S,S;Y	a4;A	M,60a;T$16,N;A(N)(F*1),N;T$24,N;u$5,S;R	ab;a0:P Hp16(SB);a1:AT	D,D;R	a1;a2:B D,(f);A J,8a;P ·gcasmFwdFn5483(SB)
B	m+0(FP),G
I	40(G),$0;Q	a3;T$32,80(G)
d
a3:
d
a4:A	N,J;B D,(f);A J,8a;P ·gcasmFwdFn13316(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),F;B	64a,H;A(H)(F*1),J;A$9221278,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn36649(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G;K	D,D;Q	a5;A$7,H;R	a6;a5:C	28(D),H;A(H)(G*1),H;a6:I	H,$1;Y	a9;B	64a,H;A(H)(G*1),J;K	J,J;Q	a7;A$1,G;R	a8;a7:C	256(J),H;A(H)(G*1),G;a8:K	G,G;Q	a9;A	D,48a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn36614(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A	48a,D
B	m+0(FP),F
a9:A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn36628(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;A	56a,J;R	a2;aa:T$-32,S;T$32,N;ab:C-16(N),L;A	L,L;V(F)(L*1),L;K	L,L;Y	ac;A	N,52a;A	S,44a;A(F)(H*1),J;A	N,H;A(H)(F*1),G;T$20,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn36656(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn36628(SB)
B	m+0(FP),D
I	40(D),$0;Q	a3;B	32(D),F;A	56a,J;B	64a,H;A	60a,M;A	52a,N;A	44a,S;ac:I	S,$32;Q	aa;A(F)(M*1),N;R	a4

TEXT ·Fn5556(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	4(J),F;C	14(J),H;V(H)(G*1),H;A(F)(G*1),F;A	F,52a;AA$0,H;z	a0;C	8(F),H;V(H)(G*1),H;AA$1,H;AF	a0;T$4,F;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn22903(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a8;B	32(D),G;A	52a,F;a0:C	8(F),H;A	H,60a;V(G)(H*1),M;j$253,M;y	DIB,(G)(H*1);T$4,F;A	F,56a;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn22901(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a8;B	32(G),F;I	D,$100;Q	a4;A	60a,H;V(H)(F*1),M;AD$1,M;y	DIB,(F)(H*1);A	56a,H;A(F)(H*1),H;K	H,H;Q	a1;X	F,F;R	a3;a1:C	120(H),M;A(F)(M*1),M;K	M,M;Q	a2;X	F,F;R	a3;a2:T$144,H;n(H)(F*1),F;a3:B	G,D
A	l0+8(FP),J
A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn5374(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8;A$1,D
A D,r0+16(FP)
d
a4:I	D,$101;Q	a7;A	56a,H;A(F)(H*1),M;K	M,M;Q	a5;X	F,F;R	a6;a5:T$144,M;n(M)(F*1),F;a6:B	G,D
A	l0+8(FP),J
A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn5374(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;B	32(D),G;A	52a,F;A	F,F;A(G)(F*1),F;A(F)(G*1),F;T$104,F;l	G,F;E(F),F
A	l0+8(FP),H
T$72,H;B	F,(G)(H*1);A	56a,F;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn22903(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a8;B	32(G),G;A	60a,F;V(F)(G*1),J;AD$2,J;y	BL,(G)(F*1);A$1,D
A D,r0+16(FP)
d
a7:A	56a,H;A(F)(H*1),J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn22903(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a8;B	32(D),F
A	l0+8(FP),G
C	64(G),N;A(N)(F*1),J;A$9121568,M;A$72,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn5529(SB)
B	m+0(FP),F
I	40(F),$0;Y	a9;a8:X	D,D
A D,r0+16(FP)
d
a9:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn5579(SB),$64-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	J,F;B	F,48a;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn36648(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;K	D,D;Q	a6;B	32(G),F;a0:
A	l0+8(FP),H
C	12(H),M;V(F)(M*1),M;K	M,M;Q	a1;B	48a,H;A(F)(H*1),J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn36733(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G;B	48a,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn36601(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),F;B	D,G
A	l0+8(FP),H
a1:B	·_consts+288(SB),M;DECQ(F)(M*1);T$4,H;A	H,44a;A(H)(F*1),F;B	G,D;A$27991944,J;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13309(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G;B	48a,F;A$0,(G)(F*1);A	44a,F;A(F)(G*1),J;C	4(J),F;A(F)(G*1),F;AA$6,F;AF	a3;A	J,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Q	a3;AA$7,F;z	a2;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;R	a3;a2:B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G;a3:
A	l0+8(FP),F
T$8,F;A(F)(G*1),J;K	J,J;Y	a4;A	F,44a;B D,(f);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G;A	44a,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn11459(SB)
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),D;A	44a,G;A$0,(D)(G*1);a4:
d
a5:
d
a6:A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn36628(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G;B	48a,F;A(F)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn36648(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;K	D,D;Q	a6;B	32(G),F;R	a0

TEXT ·Fn5684(SB),$120-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	16(J),H;A	H,108a;A(H)(F*1),M;K	M,M;Y	a0;C	20(J),N;R	aa;a0:
B	D,m+0(FP)
A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn693(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;K	D,D;Q	a1;A$-1,D;R	a8;a1:A	D,100a;B	32(G),F;A	D,H;A(H)(F*1),F;A	F,92a;B	G,D;X	J,J;A	F,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn695(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;K	D,D;Q	a2;A$9146125,D;R	a5;a2:A	D,96a;B	32(F),U;A	100a,W;T$24,W;A	W,104a;w(U)(W*1);A	108a,W;A(W)(U*1),M;B	·_consts+296(SB),W;A(W)(U*1),L
A	l0+8(FP),G
T$20,G;A	92a,J;X	H,H;A	H,N;A	D,S;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;P ·gcasmFwdFn675(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;A	D,88a;B	F,D;A	96a,J;B D,(f);A J,8a;P ·gcasmFwdFn696(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),F;A	104a,N;AH(F)(N*1);A	88a,F;I	F,$-1;Q	a3;A$-1,D;R	a8;a3:K	F,F;Aa	a4;X	D,D;R	a8;a4:B	D,F;A$8428294,D;a5:X	J,J;A$2,G;A	D,M;A	J,H;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:A$-1,D;a8:
A D,r0+16(FP)
d
a9:AH	M;w	N;A	U,G;aa:A	N,S;V(F)(S*1),S;E	S,L;A	G,U;B	L,G;A$1,W;u	G,W;K$9217,W;Y	ab;I	S,$13;At	R9B;V	R9B,S;R	ac;ab:X	S,S;ac:K	S,S;Q	a7;I	M,$1;Q	a9;A	U,G;R	a0

TEXT ·Fn5927(SB),$64-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	F,48a;C-1536(F),H;C	28(J),M;l	32(D),M;A	H,80(D);I(M),$0;Y	a0;B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Q	a2;B	G,D;R	a4;a0:
A	G,l1+12(FP)
A	H,52a;A	H,J;B D,(f);A J,8a;P ·gcasmFwdFn14096(SB);E 16a,D;K	D,D;AI	a1
B	m+0(FP),D
B	32(D),G
A	l1+12(FP),F
T$8,F;A$2,(G)(F*1);B	·_consts+304(SB),F;A(G)(F*1),F;B	·_consts+312(SB),J;A	F,(G)(J*1);R	a4;a1:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a2;B	32(G),F
A	l1+12(FP),J
C	8(J),N;A$775,(F)(N*1);A	J,N;A	D,(F)(N*1);B	G,D;A$8933780,G;A$7,M;A	52a,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;A	48a,H;T$-1280,H
A	l1+12(FP),J
A$8935071,G;A$8,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;A	48a,H;T$-1024,H
A	l1+12(FP),J
A$8906407,G;A$7,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;A	48a,H;T$-768,H
A	l1+12(FP),J
A$8742621,G;A$7,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;A	48a,H;T$-512,H
A	l1+12(FP),J
A$8928543,G;A$7,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;A	48a,H;T$-256,H
A	l1+12(FP),J
A$8934133,G;A$10,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),F
I	40(F),$0;Y	a3;a2:
d
a3:B	F,D;a4:A	48a,G;A	G,80(D)
d

TEXT ·Fn5976(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	F,44a;T$-16,F;A	F,48a;A	F,80(D);A$8,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn5988(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a0;B	32(F),H;A	48a,G;A	G,M;B	M,56a;A	D,(H)(M*1);C	4(D),M;A(M)(H*1),M;A	44a,N;T$-8,N;A	N,52a;K$64,M;A$262,M;A$6,S;s	S,M;A	M,(H)(N*1);B	F,D
A	l1+12(FP),J
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13301(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a0
A	l0+8(FP),J
T$8,J;A$8,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn5988(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a0;B	32(F),H;B	56a,M;A	D,(H)(M*1);C	4(D),M;A(M)(H*1),M;K$64,M;A$262,M;A$6,N;s	N,M;A	52a,N;A	M,(H)(N*1);B	F,D
A	l1+12(FP),J
A	48a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13301(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a0
A	l0+8(FP),J
T$16,J;A$8,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn5988(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a0;B	32(F),H;B	56a,M;A	D,(H)(M*1);C	4(D),M;A(M)(H*1),M;K$64,M;A$262,M;A$6,N;s	N,M;A	52a,N;A	M,(H)(N*1);B	F,D
A	l1+12(FP),J
A	48a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13301(SB);E 16a,D
B	m+0(FP),D
I	40(D),$0;Q	a0
A	l0+8(FP),J
T$24,J;A$8,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn5988(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a0;B	32(F),H;B	56a,M;A	D,(H)(M*1);C	4(D),M;A(M)(H*1),M;K$64,M;A$262,M;A$6,N;s	N,M;A	52a,N;A	M,(H)(N*1);B	F,D
A	l1+12(FP),J
A	48a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13301(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Y	a1;a0:X	D,D
A D,r0+16(FP)
d
a1:A	44a,G;A	G,80(F);A$1,D
A D,r0+16(FP)
d

TEXT ·Fn6026(SB),$96-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C-4(M),N;A	N,76a;A$0,(F)(N*1);C	28(J),N;A(N)(F*1),J;C-12(M),N;C-8(M),S;A	S,(F)(N*1);A	H,N;C-4(M),S;A	S,(F)(N*1);A$9599903,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a1;I	D,$-1;Y	a4;B	32(F),G;A	76a,H;A(H)(G*1),J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn14246(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a1;K	D,D;Q	a0;B	32(G),D
A	l1+12(FP),F
T$8,F;A$2,(D)(F*1);B	G,F;R	a4;a0:A	D,64a;A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,72a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a2;a1:
d
a2:B	32(G),F;C	16(D),H;A	72a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a3;A	D,68a;B	F,80a;C	20(D),J;B	G,D;A	64a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	68a,D
B	m+0(FP),G
B	80a,F;A	72a,M;a3:
A	l1+12(FP),H
C	8(H),N;A$262,(F)(N*1);A	H,H;A	D,(F)(H*1);C(D)(M*1),H;C	20(H),H;A	H,H;y$0,(F)(H*1);B	G,D;A	64a,J;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),F
a4:A	60a,D;A	D,80(F)
d

TEXT ·Fn6473(SB),$96-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),M;A	M,64a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;A	H,N;C-4(M),S;A	S,(F)(N*1);A$8391991,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),N;I	D,$-1;Q	a0
A	l1+12(FP),D
T$8,D;A$2,(N)(D*1);R	a5;a0:A	64a,M;C-4(M),S;A(S)(N*1),G;C-8(M),N;C-12(M),H;B	F,D
A	l2+16(FP),J
A	N,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn6517(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;A	D,60a;B	32(F),G;A	64a,H;C-8(H),M;A	M,76a;T$-12,H;A(H)(G*1),J;A	J,72a;T$28,J;j$-8,J;A(M)(G*1),G;A	G,56a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),F;C	16(D),H;A	72a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a1;A	D,68a;B	F,80a;C	20(D),J;B	G,D;A	56a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	68a,D
B	m+0(FP),G
B	80a,F;A	72a,M;a1:
A	l1+12(FP),H
C	8(H),N;A$262,(F)(N*1);A	H,H;A	D,(F)(H*1);C(M)(D*1),H;C	20(H),H;A	H,H;y$0,(F)(H*1);A	60a,H;K	H,H;Q	a2;B	G,F;R	a5;a2:A	76a,H;A(H)(F*1),J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
d
a4:B	G,F;a5:A	64a,D;A	D,80(F)
d

TEXT ·Fn6477(SB),$96-20
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),M;A	M,64a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;A	H,N;C-12(M),S;A	S,(F)(N*1);A$8391991,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),N;I	D,$-1;Q	a0
A	l1+12(FP),D
T$8,D;A$2,(N)(D*1);R	a5;a0:A	64a,M;C-12(M),S;A(S)(N*1),G;C-8(M),N;C-4(M),H;B	F,D
A	l2+16(FP),J
A	N,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn6515(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;A	D,60a;B	32(F),G;A	64a,H;C-8(H),M;A	M,76a;T$-4,H;A(H)(G*1),J;A	J,72a;T$28,J;j$-8,J;A(M)(G*1),G;A	G,56a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),F;C	16(D),H;A	72a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a1;A	D,68a;B	F,80a;C	20(D),J;B	G,D;A	56a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	68a,D
B	m+0(FP),G
B	80a,F;A	72a,M;a1:
A	l1+12(FP),H
C	8(H),N;A$262,(F)(N*1);A	H,H;A	D,(F)(H*1);C(M)(D*1),H;C	20(H),H;A	H,H;y$0,(F)(H*1);A	60a,H;K	H,H;Q	a2;B	G,F;R	a5;a2:A	76a,H;A(H)(F*1),J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
d
a4:B	G,F;a5:A	64a,D;A	D,80(F)
d

TEXT ·Fn6579(SB),$80-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),G;A	G,56a;C-32(G),F;A	F,80(D);T$-20,G;A	M,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn6499(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;K	D,D;Y	a0;B	32(F),H;A	56a,M;R	a3;a0:B	F,D;B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),F;A	56a,H;C-8(H),N;A	N,68a;A$775,(F)(N*1);C-16(H),N;A	N,64a;A	D,(F)(N*1);C-20(H),N;A(N)(F*1),M;C-16(H),F;A	F,60a;B	G,D
A	l2+16(FP),J
A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn6571(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),H;K	D,D;Q	a2
A	l2+16(FP),M
T$148,M;n(M)(H*1),M;K	M,M;Q	a1;A	68a,G;A(G)(H*1),G
A	l1+12(FP),J
C	8(J),M;A	G,(H)(M*1);A	64a,G;B(H)(G*1),G;A	J,J;B	G,(H)(J*1);A	56a,M;X	D,D;R	a8;a1:
A	l3+20(FP),M
A	M,M;A(M)(H*1),J;B	F,D;A	60a,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13302(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;A	56a,M;X	D,D;R	a8;a2:A	56a,M;C-7(M),N;V(H)(N*1),N;K	N,N;Y	a3;A	64a,N;A(H)(N*1),S;A(S)(H*1),L;C-1(L),U;A	U,(H)(S*1);I	L,$1;Q	a3;A(N)(H*1),J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),H;B	D,F;A	56a,M;a3:
A	l2+16(FP),N
T$148,N;n(H)(N*1),N;K	N,N;Q	a4
A	l1+12(FP),G
T$8,G;A$2,(H)(G*1);R	a7;a4:B	F,D
A	l3+20(FP),J
X	G,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11567(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:X	D,D
A D,r0+32(FP)
d
a6:A	56a,M;a7:A$-1,D;a8:A	M,80(F)
A D,r0+32(FP)
d

TEXT ·Fn7036(SB),$144-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),L;A(L)(F*1),L;I	L,$2;z	a6;K	L,L;Q	a0;X	L,L;R	a2;a0:C	56(J),L;V(F)(L*1),L;C	48(J),U;I	L,$7;Q	a1;A	U,L;A(L)(F*1),L;R	a2;a1:I	L,$1;Q	a5;X	L,L;a2:A	L,124a;C	16(J),L;A(L)(F*1),F;A	F,120a;A$9425603,J;A$9,G;A$26379,M;Ay	X0,X0;MOVUPS	X0,X1;X	H,H;A	H,N;X	S,S;B D,(f);A J,8a;A G,12a;A M,16a;v X0,24a;v X1,32a;A H,40a;A N,44a;B S,48a;P ·gcasmFwdFn6589(SB);E 56a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;A	120a,H;T$-8,H;B	32(F),M;A	H,H;A	D,(M)(H*1);A	124a,G;K	G,G;Y	a3;B	H,128a;A	D,J;B	F,D;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn6587(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a8;K	D,D;Q	a4;B	32(F),M;B	128a,G;A(G)(M*1),D;a3:T$188,D;y$1,(M)(D*1);a4:
d
a5:A$9,G;A$1,F;A$7,J;R	a7;a6:X	J,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	a8;A$1,G;X	F,F;X	J,J;X	U,U;a7:X	M,M;A	J,H;A	U,N;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a8
d
a8:
d

TEXT ·Fn7293(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;K	H,H;Q	a5;C	16(J),H;A(H)(F*1),H;T$-16,H;A	H,H;A(H)(F*1),H;K	H,H;Q	a1;B	·_consts+320(SB),H;A(H)(F*1),H;K	H,H;Y	a0;T$16,H;A(H)(F*1),H;B	·_consts+328(SB),N;A(N)(F*1),F;I	F,H;Y	a2;a0:X	J,J;A$8521472,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6
d
a1:T$4,H;A(H)(F*1),J;K	J,J;Q	a3;C	8(G),D;A$6,(F)(D*1);B	·_consts+336(SB),D;A(D)(F*1),D;A	G,G;A	D,(F)(G*1);a2:
d
a3:
A	G,l1+12(FP)
A	J,52a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F;C	16(D),H;A	60a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a4;A	D,56a;B	F,64a;C	20(D),J;B	G,D;A	52a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	56a,D;B	64a,F;A	60a,M;a4:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	D,(F)(G*1);C(D)(M*1),D;C	20(D),D;A	D,D;y$0,(F)(D*1)
d
a5:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
d
a7:
d

TEXT ·Fn7294(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;K	H,H;Q	a5;C	16(J),H;A(H)(F*1),H;T$-16,H;A	H,H;A(H)(F*1),H;K	H,H;Q	a1;B	·_consts+320(SB),H;A(H)(F*1),H;K	H,H;Y	a0;T$16,H;A(H)(F*1),H;B	·_consts+328(SB),N;A(N)(F*1),F;I	F,H;Y	a2;a0:X	J,J;A$8521472,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6
d
a1:T$8,H;A(H)(F*1),J;K	J,J;Q	a3;C	8(G),D;A$6,(F)(D*1);B	·_consts+336(SB),D;A(D)(F*1),D;A	G,G;A	D,(F)(G*1);a2:
d
a3:
A	G,l1+12(FP)
A	J,52a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F;C	16(D),H;A	60a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a4;A	D,56a;B	F,64a;C	20(D),J;B	G,D;A	52a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	56a,D;B	64a,F;A	60a,M;a4:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	D,(F)(G*1);C(D)(M*1),D;C	20(D),D;A	D,D;y$0,(F)(D*1)
d
a5:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
d
a7:
d

TEXT ·Fn7295(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;K	H,H;Q	a5;C	16(J),H;A(H)(F*1),H;T$-16,H;A	H,H;A(H)(F*1),H;K	H,H;Q	a1;B	·_consts+320(SB),H;A(H)(F*1),H;K	H,H;Y	a0;T$16,H;A(H)(F*1),H;B	·_consts+328(SB),N;A(N)(F*1),F;I	F,H;Y	a2;a0:X	J,J;A$8521472,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6
d
a1:T$12,H;A(H)(F*1),J;K	J,J;Q	a3;C	8(G),D;A$6,(F)(D*1);B	·_consts+336(SB),D;A(D)(F*1),D;A	G,G;A	D,(F)(G*1);a2:
d
a3:
A	G,l1+12(FP)
A	J,52a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F;C	16(D),H;A	60a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a4;A	D,56a;B	F,64a;C	20(D),J;B	G,D;A	52a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	56a,D;B	64a,F;A	60a,M;a4:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	D,(F)(G*1);C(D)(M*1),D;C	20(D),D;A	D,D;y$0,(F)(D*1)
d
a5:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
d
a7:
d

TEXT ·Fn7296(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(H)(F*1),H;K	H,H;Q	a5;C	16(J),H;A(H)(F*1),H;T$-16,H;A	H,H;A(H)(F*1),H;K	H,H;Q	a1;B	·_consts+320(SB),H;A(H)(F*1),H;K	H,H;Y	a0;T$16,H;A(H)(F*1),H;B	·_consts+328(SB),N;A(N)(F*1),F;I	F,H;Y	a2;a0:X	J,J;A$8521472,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6
d
a1:T$16,H;A(H)(F*1),J;K	J,J;Q	a3;C	8(G),D;A$6,(F)(D*1);B	·_consts+336(SB),D;A(D)(F*1),D;A	G,G;A	D,(F)(G*1);a2:
d
a3:
A	G,l1+12(FP)
A	J,52a;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F;C	16(D),H;A	60a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a4;A	D,56a;B	F,64a;C	20(D),J;B	G,D;A	52a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	56a,D;B	64a,F;A	60a,M;a4:
A	l1+12(FP),G
C	8(G),J;A$262,(F)(J*1);A	G,G;A	D,(F)(G*1);C(D)(M*1),D;C	20(D),D;A	D,D;y$0,(F)(D*1)
d
a5:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
d
a7:
d

TEXT ·Fn7345(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,68a;C-16(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;C-12(M),N;C-8(M),S;A	S,(F)(N*1);A	H,N;C-4(M),S;A	S,(F)(N*1);A$9208792,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;I	D,$-1;Y	a4;B	32(F),N;B	·_consts+344(SB),S;A(N)(S*1),S;I	S,$2;Q	a2;B	·_consts+352(SB),S;A(S)(N*1),S;K	S,S;Y	a1;B	·_consts+360(SB),L;V(N)(L*1),L;K	L,L;Y	a0;A	68a,L;C-4(L),U;C-8(L),W;B	·_consts+368(SB),Z;T$16,S;l	N,S;E(S),S;B	64(F),c;A(U)(N*1),G;A(W)(N*1),M;B(N)(Z*1),H;k	c,S;AB	a6;B	56(F),N;AE$4,S;B(N)(S*1),D;B	8(N)(S*1),N;B	Ty17(SB),J;k	D,J;Q	a5;B(N),S;B	F,D;A$27996956,J;B	N,F;r$-32;P	S;r$32
B	m+0(FP),N
I	40(N),$0;Q	a3;B	32(N),G
A	l1+12(FP),F
T$8,F;K	D,D;A$3,D;A$2,J;s	J,D;A	D,(G)(F*1);B	N,F;R	a4;a0:B	F,D;X	J,J;A$2,G;A$8761821,M;A	J,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),D
A	l1+12(FP),G
T$8,G;A$2,(D)(G*1);R	a4;a1:B	F,D;X	J,J;A$8664051,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;R	a4;a2:B	F,D;X	J,J;A$8875370,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
d
a4:A	68a,D;A	D,80(F)
d
a5:B	Ty3(SB),G;P	Tsig(SB);a6:P	Tbnd(SB);AT	D,D

TEXT ·Fn7369(SB),$80-8
O
B m+0(FP),D
AQ	AL,(D);B D,(f);P ·Fn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a1;A	D,60a;B	32(G),F;C	28(D),H;y$0,(F)(H*1);C	20(D),H;B$5642809480346686303,M;B	M,(F)(H*1);C	16(D),H;A$8,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B	H,64a;B$94489280513,M;B	M,(F)(H*1);A	D,J;B	G,D;B D,(f);A J,8a;P ·gcasmFwdFn12040(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),G;l	·_consts+376(SB),G;V(G),G;K	G,G;Y	a0;A$27997200,J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Q	a1;a0:B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a1;A	D,56a;B	G,D;B D,(f);P ·Fn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a1;B	32(G),F;C	24(D),H;A$0,(F)(H*1);C	16(D),H;A$775,(F)(H*1);C	8(D),H;A	56a,N;A	N,(F)(H*1);B	·_consts+376(SB),H;A$778,(F)(H*1);B	·_consts+384(SB),H;A	D,(F)(H*1);A	D,H;B$111669149698,N;B	N,(F)(H*1);B	G,D;A$28089216,J;A	60a,G;A$27997200,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13287(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a1;B	32(D),G;A	60a,J;C	4(J),F;V(G)(F*1),F;AA$6,F;AF	a2;B	64a,F;A(G)(F*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;Q	a2;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a2;a1:
d
a2:
d

TEXT ·Fn7403(SB),$0-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),D;C	52(J),G;A$0,(D)(G*1);C	8(J),G;A$0,(D)(G*1);A	J,G;B$0,(D)(G*1);C	375(J),G;y$0,(D)(G*1);C	368(J),G;y$0,(D)(G*1);C	64(J),G;A$1,(D)(G*1);C	372(J),G;y$0,(D)(G*1);C	370(J),G;Ac$0,(D)(G*1);C	56(J),G;B$0,(D)(G*1);C	296(J),G;B$0,(D)(G*1);C	312(J),G;A$0,(D)(G*1);C	288(J),G;A$0,(D)(G*1);C	272(J),G;A$0,(D)(G*1);C	256(J),G;A$0,(D)(G*1);C	240(J),G;A$0,(D)(G*1);C	224(J),G;A$0,(D)(G*1);C	208(J),G;A$0,(D)(G*1);C	192(J),G;A$0,(D)(G*1);C	176(J),G;A$0,(D)(G*1);C	160(J),G;A$0,(D)(G*1);C	79(J),G;y$0,(D)(G*1);C	71(J),G;B$0,(D)(G*1);C	112(J),G;A$23313140,(D)(G*1);C	116(J),G;C	96(J),F;A	F,(D)(G*1);C	374(J),G;y$0,(D)(G*1)
d

TEXT ·Fn7440(SB),$64-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	80(D),G;A	G,52a;C-48(G),N;A	N,80(D);C	8(J),S;V(S)(F*1),S;I	S,$2;AC	a1;K	S,S;Y	a0;I	S,$2;Q	a5;a0:A$-1,F;R	as;a1:I	S,$3;Y	ar;I	S,$4;Q	a5;A	J,L;B(F)(L*1),L;INCQ	L;k	L,$1;AO	a5;I	L,$1;Y	a3;B	·_consts+320(SB),N;A(F)(N*1),N;K	N,N;Y	a2;A$-1,F;R	as;a2:C-32(G),N;A$8482294,(F)(N*1);C-32(G),H;X	J,J;A$8192,G;A$9054645,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Q	ao;B	F,D;A	52a,G;A$-1,F;R	as;a3:B	·_consts+320(SB),N;A(F)(N*1),N;K	N,N;Y	a4;X	F,F;R	as;a4:C-16(G),N;A$8482294,(F)(N*1);C-16(G),H;X	J,J;A$8192,G;A$9054645,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Q	ao;B	F,D;A	52a,G;X	F,F;R	as;a5:B	·_consts+320(SB),H;A(F)(H*1),H;K	H,H;Q	aq;I	S,$10;Q	a6;A	J,H;A(F)(H*1),J;C	16(J),H;V(F)(H*1),S;T$8,J;a6:V	R9B,H;T$-2,H;E	H,H;k	H,$17;AO	am;AN ·Fn7440_jt373(SB),M;R(M)(H*8);g$0x0F;g$0x1F;g$0x80;AG$0x296833F4;g$0x0F;g$0x1F;g$0x80;AG$0xD697CC0B;R a7;g$0x0F;g$0x1F;g$0x80;AG$0x29651F84;g$0x0F;g$0x1F;g$0x80;AG$0xD69AE07B;R a8;g$0x0F;g$0x1F;g$0x80;AG$0x29651DD1;g$0x0F;g$0x1F;g$0x80;AG$0xD69AE22E;R a9;g$0x0F;g$0x1F;g$0x80;AG$0x066E9834;g$0x0F;g$0x1F;g$0x80;AG$0xF99167CB;R aa;g$0x0F;g$0x1F;g$0x80;AG$0x0670CFBE;g$0x0F;g$0x1F;g$0x80;AG$0xF98F3041;R ab;g$0x0F;g$0x1F;g$0x80;AG$0x0670C3D9;g$0x0F;g$0x1F;g$0x80;AG$0xF98F3C26;R ac;g$0x0F;g$0x1F;g$0x80;AG$0x0673E5E1;g$0x0F;g$0x1F;g$0x80;AG$0xF98C1A1E;R ad;g$0x0F;g$0x1F;g$0x80;AG$0x067D0135;g$0x0F;g$0x1F;g$0x80;AG$0xF982FECA;R ae;g$0x0F;g$0x1F;g$0x80;AG$0x0656DD7F;g$0x0F;g$0x1F;g$0x80;AG$0xF9A92280;R aj;g$0x0F;g$0x1F;g$0x80;AG$0x067CF550;g$0x0F;g$0x1F;g$0x80;AG$0xF9830AAF;R af;g$0x0F;g$0x1F;g$0x80;AG$0x067F480A;g$0x0F;g$0x1F;g$0x80;AG$0xF980B7F5;R ag;g$0x0F;g$0x1F;g$0x80;AG$0x06825914;g$0x0F;g$0x1F;g$0x80;AG$0xF97DA6EB;R ah;g$0x0F;g$0x1F;g$0x80;AG$0x06824D2F;g$0x0F;g$0x1F;g$0x80;AG$0xF97DB2D0;R ai;g$0x0F;g$0x1F;g$0x80;AG$0x0659EB23;g$0x0F;g$0x1F;g$0x80;AG$0xF9A614DC;R ak;g$0x0F;g$0x1F;g$0x80;AG$0x0659FA6E;g$0x0F;g$0x1F;g$0x80;AG$0xF9A60591;R al;a7:A$8905609,J;R	an;a8:A$8879606,J;R	an;a9:A$8482294,J;R	an;aa:A$8524692,J;R	an;ab:A$8850815,J;R	an;ac:A$8423666,J;R	an;ad:A	J,H;A(H)(F*1),H;T$16,H;A(F)(H*1),H;T$4,H;A(H)(F*1),H;T$20,H;A	H,J;R	an;ae:A$8987399,J;R	an;af:A$8952984,J;R	an;ag:A$8952703,J;R	an;ah:A$9017202,J;R	an;ai:A$9023364,J;R	an;aj:P Hp16(SB);R	at;ak:A$8787396,J;R	an;al:A$8524527,J;R	an;am:A$8793884,J;an:A	N,H;A	J,(F)(H*1);A$9054645,J;A	N,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn13878(SB)
B	m+0(FP),F
I	40(F),$0;Y	ap;ao:X	D,D
A D,r0+16(FP)
d
ap:B	F,D;A	52a,G;A$-1,F;R	as;aq:A$-1,F;R	as;ar:X	F,F;as:A	G,80(D);A	F,D
A D,r0+16(FP)
d
at:R	at

TEXT ·Fn7545(SB),$72-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	J,H;V(H)(F*1),H;K	H,H;Q	a9;X	G,G;a0:C(J)(G*1),H;A	H,H;V(H)(F*1),H;K	H,H;Y	a1
B	D,m+0(FP)
C(J)(G*1),N;C	1(N),N;X	J,J;R	a3;a1:A$1,D
A D,r0+16(FP)
d
a2:w	N;a3:C-48(H),S;V	R9B,S;I	S,$9;AO	a4;K	J,J;AY	SIB;V	SIB,H;T	H,G;A$1,J;R	a6;a4:V	SIB,H;I	H,$42;Y	a5;X	J,J;R	a6;a5:A	G,60a;A	N,52a;A	J,56a;A$1,J;A$8460232,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;B	32(D),F;A	52a,N;A	60a,G;A	56a,J;a6:A	N,H;V(F)(H*1),H;K	H,H;Q	a2;I	G,$1;A$1,F;CMOVLLS	F,G;A	G,D
A D,r0+16(FP)
d
a7:X	D,D
A D,r0+16(FP)
d
a8:A	H,J;A	N,H;a9:V	SIB,N;I	N,$42;Y	ab;C-48(H),N;V	R8B,N;I	N,$10;AF	aa;C	1(J),H;A	H,N;V(N)(F*1),N;K	N,N;Q	a8;X	G,G;R	ac;aa:A	H,G;A	J,H;R	ac;ab:A	H,G;A	J,H;ac:V	CL,N;I	N,$42;AY	R8B;V	R8B,G;A	H,J;R	a0

TEXT ·Fn7920(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-32(M),H;A	H,80(D);C	28(J),N;A(N)(F*1),J;C-20(M),N;C-16(M),S;A	S,(F)(N*1);C-24(M),N;C-8(M),S;A	S,(F)(N*1);C-28(M),N;C-12(M),S;A	S,(F)(N*1);A	H,N;C-4(M),S;A	S,(F)(N*1);A$8549570,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;B	32(F),N;I	D,$-1;Y	a3;A	56a,S;C-16(S),L;A(L)(N*1),U;I	U,$-1;Y	a2;K	U,U;Q	a0;A	L,60a;B	F,D;A$2,J;A$8998563,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),N;A	60a,F;A(F)(N*1),U;B	D,F;A	56a,S;a0:C-4(S),H;A(H)(N*1),J;C-8(S),H;A(H)(N*1),G;A	U,M;B	F,D;B D,(f);A J,8a;A G,12a;B M,16a;P ·gcasmFwdFn36964(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;B	32(F),G;K	D,D;Q	a1
A	l1+12(FP),D
T$8,D;A$3,(G)(D*1);R	a6;a1:
A	l1+12(FP),D
T$8,D;A$2,(G)(D*1);R	a6;a2:B	·_consts+392(SB),S;A(S)(N*1),J;B	F,D;A$2,G;A$8841766,M;X	H,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11514(SB)
B	m+0(FP),F
I	40(F),$0;Q	a4;R	a6;a3:B	·_consts+320(SB),G;A(G)(N*1),J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn7880(SB)
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
d
a5:B	G,F;a6:A	56a,D;A	D,80(F)
d

TEXT ·Fn816(SB),$32-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;T$28,J;A(F)(J*1),J;K	J,J;Q	a2
A	G,l1+12(FP)
B	·_consts+16(SB),J;A(J)(F*1),J;I	J,$15;Y	a1;I	J,$31;Q	a0;B D,(f);P ·Fn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),G;C	24(D),F;y$0,(G)(F*1);C	16(D),F;B$8100139987602767876,J;B	J,(G)(F*1);C	8(D),F;B$0,(G)(F*1);A	D,F;B$94489280513,J;B	J,(G)(F*1)
A	l1+12(FP),F
C	8(F),J;A$262,(G)(J*1);A	F,F;A	D,(G)(F*1)
d
a0:C	8(G),D;A$2,(F)(D*1)
d
a1:B D,(f);P ·Fn11437(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a3;B	32(G),G;C	16(D),F;A$7,(G)(F*1);C	8(D),F;B$0,(G)(F*1);A	D,F;B$94489280513,J;B	J,(G)(F*1);C	27(D),F;y$0,(G)(F*1)
A	l1+12(FP),F
C	8(F),J;A$262,(G)(J*1);A	F,F;A	D,(G)(F*1);B	·_consts+24(SB),F;A(F)(G*1),F;C	20(D),J;A	F,(G)(J*1);B	·_consts+32(SB),F;A(F)(G*1),F;T$23,D;A	F,(G)(D*1)
d
a2:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a4;a3:
d
a4:
d

TEXT ·Fn8171(SB),$96-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	F,76a;C-16(F),H;C	40(G),N;l	32(D),N;A	H,80(D);A(N),N;K	N,N;Q	a0;X	J,J;A$9022530,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a6;R	a5;a0:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	H,80a;A	N,J;X	G,G;X	M,M;B D,(f);A J,8a;B G,16a;A M,24a;P ·gcasmFwdFn11225(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;B	32(F),N;I	D,$-1;Y	a4
A	l1+12(FP),G
C	72(G),H;A(H)(N*1),J;K	J,J;Y	a2;C	4(J),M;V(M)(N*1),M;AA$6,M;AF	a1;A	J,M;A(M)(N*1),S;C-1(S),L;A	L,(N)(M*1);I	S,$1;Q	a1;A	H,84a;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),N
A	l1+12(FP),G
B	D,F;A	84a,H;a1:A$0,(N)(H*1);a2:C	64(G),H;V(H)(N*1),M;K	M,M;Y	a3;A	H,84a;C	56(G),J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),N;A	84a,F;A$0,(N)(F*1)
A	l1+12(FP),G
B	D,F;a3:C	80(G),H;B$0,(N)(H*1);C	24(G),H;V(H)(N*1),H;AA$1,H;z	a6;B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn8172(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a5;R	a6;a4:
A	l1+12(FP),S
T$16,S;A(S)(N*1),S;A	80a,H;A	H,L;A	S,(N)(L*1);B	·_consts+400(SB),S;A(S)(N*1),J;B	F,D;X	G,G;A$9204256,M;B D,(f);A J,8a;B G,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Y	a6;a5:
d
a6:A	76a,D;A	D,80(F)
d

TEXT ·Fn8197(SB),$104-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,72a;C-32(M),H;A	H,80(D);C-4(M),N;A	N,84a;A$0,(F)(N*1);C-12(M),N;A	N,80a;A$0,(F)(N*1);C	16(J),N;C	28(J),S;A(S)(F*1),J;C-24(M),S;C-4(M),L;C-28(M),U;C-12(M),W;A	H,Z;C-8(M),c;A(N)(F*1),N;A	N,76a;A	L,(F)(S*1);A	W,(F)(U*1);A	c,(F)(Z*1);A$9511117,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a1;I	D,$-1;Y	a3;B	32(F),N;A	76a,J;C-4128(J),S;A	S,S;A(S)(N*1),S;K	S,S;Q	a0;B	F,D;X	J,J;A$9022530,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a1;R	a3;a0:C-4096(J),S;A	S,S;B	S,88a;A(S)(N*1),N;T$-4168,J;K	N,N;AR	R8B;V	R8B,M;B	F,D;X	G,G;A	G,H;B D,(f);A J,8a;A G,12a;B M,16a;A H,24a;P ·gcasmFwdFn8176(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a1;I	D,$-1;Y	a3;B	32(F),S;B	88a,L;A(L)(S*1),J;A	72a,L;T$-8,L;A(L)(S*1),G;A	84a,L;A(L)(S*1),M;A	80a,L;A(L)(S*1),H;T$20,J;T$20,G;B	F,D
A	l1+12(FP),N
B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn9189(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a1;I	D,$-3;Q	a3;B	F,D;B D,(f);P ·gcasmFwdFn11495(SB)
B	m+0(FP),G
I	40(G),$0;Y	a2;a1:
d
a2:B	G,F;a3:A	72a,D;A	D,80(F)
d

TEXT ·Fn8201(SB),$104-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,72a;C-32(M),H;A	H,80a;A	H,80(D);C	16(J),H;C	28(J),N;A(N)(F*1),J;C-16(M),N;C-8(M),S;T$-16,M;A(H)(F*1),H;A	H,76a;A	S,(F)(N*1);A$8805266,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;I	D,$-1;Y	a4;B	32(F),N;A	76a,S;C-4128(S),L;A	L,L;A(L)(N*1),J;K	J,J;Y	a2;A	72a,U;C-8(U),W;B(N)(W*1),N;Al	N,N;AI	a0;B	F,D;A$1,J;A$9434711,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Q	a3;R	a4;a0:B	L,88a;A	W,84a;B	F,D;A$10,G;X	M,M;A	M,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11214(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),N;K	D,D;Y	a1;A	76a,S;T$-4152,S;A	S,S;A(S)(N*1),S;A	80a,H;A	H,L;A	S,(N)(L*1);B	·_consts+40(SB),S;A(S)(N*1),J;B	F,D;X	G,G;A$9204232,M;B D,(f);A J,8a;B G,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;R	a4;a1:B	88a,H;A(N)(H*1),J;A	84a,H;B(N)(H*1),G;B	F,D;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn11227(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a3;B	32(F),G
A	l1+12(FP),J
T$8,J;K	D,D;A$3,D;A$2,H;s	H,D;A	D,(G)(J*1);R	a4;a2:B	F,D;X	J,J;A$9022530,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Y	a4;a3:
d
a4:A	72a,D;A	D,80(F)
d

TEXT ·Fn8431(SB),$56-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,S;t	N,H;I	H,$65536;AI	a0;P Hp16(SB);R	a9;a0:
B	D,m+0(FP)
B	32(D),H;C-32(S),N;A	N,80(D);C	28(J),N;A(N)(H*1),N;K	N,N;Q	a4;C	16(J),N;A(N)(H*1),N;C-56(N),S;A	S,S;A(S)(H*1),S;I	S,$-1;Y	a3;C-104(N),M;A	M,M;A(M)(H*1),J;C	64(J),M;A(M)(H*1),M;T$8,M;l	M,H;E(H),H;B	64(D),M;k	M,H;AB	a8;B	56(D),M;AE$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty2(SB),H;k	N,H;Q	a7
A	G,l1+12(FP)
B(F),G;r$-24;P	G;r$24
B	m+0(FP),G
I	40(G),$0;Q	a6;K	D,D;Y	a5;B	32(G),F;C	8(D),J;A(J)(F*1),J;K$65280,J;Y	a2;V	BL,J;I	J,$10;Q	a1;A	D,D;A(D)(F*1),D;C	17(D),J;V(F)(J*1),J;T$8,D;K	J,J;Y	a2;a1:A	D,J;A(F)(J*1),J;w(F)(J*1);a2:A	D,J;B(F)(J*1),J;T$8,D;A(D)(F*1),D
A	l1+12(FP),H
C	8(H),M;A	D,(F)(M*1);A	H,D;B	J,(F)(D*1);R	a5;a3:X	J,J;A$9057933,G;A	J,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6;B	F,G;R	a5;a4:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Q	a6;a5:T$32,80(G)
d
a6:
d
a7:B	N,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:R	a9

TEXT ·Fn8454(SB),$120-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	96(D),H;A	F,N;t	H,F;I	F,$65536;AI	a0;P Hp16(SB);R	af;a0:
B	D,m+0(FP)
A	N,84a;B	32(D),F;C-16(N),H;A	H,80(D);A	J,S;A(S)(F*1),L;C-88(L),U;A	U,U;A(U)(F*1),U;K	U,U;Q	a1;C	16(L),N;A(F)(N*1),N;T$4,N;A(N)(F*1),N;A	H,S;A	N,(F)(S*1);X	J,J;A$8406734,G;A	H,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·Fn13876(SB)
B	m+0(FP),F
I	40(F),$0;Q	a4;X	D,D;R	a5;a1:
A	J,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	S,104a;A	U,60a;C-84(L),H;A	H,H;A(H)(F*1),F;A	F,76a;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13579(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;Q	a5;B	32(F),H;A	76a,N;C(N)(N*4),N;A	60a,S;C(S)(N*8),N;C	8(N),N;A	N,N;B	N,96a;A(N)(H*1),S;T$16,S
A	l1+12(FP),G
C	8(G),L;B(L)(H*1),U;A(H)(S*1),S;Al	U,U;Q	a2;A	S,72a;A	L,80a;B	F,D;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),H;A	80a,G;B(G)(H*1),U
A	l1+12(FP),G
B	D,F;B	96a,N;A	72a,S;a2:C	64(S),L;A(L)(H*1),L;T$60,S;A(H)(S*1),S;AD	U,S;C(L)(S*4),S;A	S,S;A(S)(H*1),S;I	S,$-1;Y	a3;C(L)(S*1),W;C	24(W),W;A	W,W;A(W)(H*1),W;T	L,S;I	G,W;Y	aa;A	L,64a;B	U,88a;R	ab;a3:X	D,D;R	a6;a4:X	D,D
A D,r0+24(FP)
d
a5:A	84a,G;A	G,80(F)
A D,r0+24(FP)
d
a6:K	D,D;Q	a7;A(H)(N*1),N;B	104a,S;A	N,(H)(S*1);T$20,N;A(H)(N*1),N;T$60,N;l	N,H;E(H),H;B	64(F),N;k	N,H;AB	a9;B	56(F),N;AE$4,H;B(N)(H*1),D;B	8(N)(H*1),H;B	Ty4(SB),J;k	D,J;Q	a8;B(H),N;B	F,D
A	l0+8(FP),J
A	l2+16(FP),M
B	H,F;r$-32;P	N;r$32
B	m+0(FP),H
I	40(H),$0;Q	a4;B	H,F;R	a5;a7:A	D,G;A(H)(N*1),J;A(H)(G*1),D;B	104a,G;A	J,(H)(G*1);R	a5;a8:B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:A	S,D;R	a6;ab:C	16(S),Z;B(H)(Z*1),Z;k	Z,U;Q	ac;K	W,W;Y	ac;C	16(W),Z;A(H)(Z*1),M;C	16(G),Z;A(H)(Z*1),Z;I	Z,M;Q	ac;A	S,68a;C	20(W),J;T$20,G;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Y	ae
A	l1+12(FP),G
B	96a,N;A	68a,S;A	64a,L;B	88a,U;ac:T$12,S;A(S)(H*1),S;I	S,$-1;Y	ad;C(S)(L*1),W;C	24(W),W;A	W,W;A(H)(W*1),W;T	L,S;I	G,W;Q	ab;R	aa;ad:X	D,D;R	a6;ae:
A	l1+12(FP),G
B	96a,N;A	68a,S;R	aa;af:R	af

TEXT ·Fn8502(SB),$120-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),W;A(W)(F*1),W;K	W,W;Q	a3;C	16(J),W;A(W)(F*1),W;C-68(W),Z;C-80(W),c;V(c)(F*1),G;C-24(W),J;A(Z)(F*1),H;AA$2,G;z	a1;K	H,H;Y	a0;C-72(W),G;A(F)(G*1),G;T$8,G;X	M,M;R	bj;a0:A	J,G;A$0,(F)(G*1);R	a5;a1:K	H,H;Y	a2;C-72(W),G;A(F)(G*1),G;T$8,G;X	M,M;R	bf;a2:A	J,G;A$0,(F)(G*1);R	a5;a3:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4
d
a4:
d
a5:A	J,G;A(c)(F*1),J;A(Z)(F*1),H;A(G)(F*1),M;AA$2,J;z	a7;I	M,H;z	a6;C-72(W),N;A	M,S;u$4,S;T(F)(N*1),S;C	8(S),N;R	bd;a6:X	J,J;R	a9;a7:I	M,H;z	a8;C-72(W),N;A	M,S;u$5,S;T(F)(N*1),S;C	8(S),N;R	b8;a8:X	J,J;a9:K	J,J;Y	az;B	·_consts+320(SB),H;A(F)(H*1),H;K	H,H;Q	az;A	W,84a;A	Z,92a;A	c,88a;B	G,104a;R	ab;aa:A	G,J;ab:A	J,W;A(F)(W*1),W;A(W)(F*1),G;A	G,80a;A	G,W;B	W,96a;w(F)(W*1);C	16(G),W;A(W)(F*1),M;C	284(M),W;A(W)(F*1),W;T$20,W;A(W)(F*1),J;X	H,H;A	H,N;A	H,S;A	H,L;A	H,U;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;A U,36a;P ·gcasmFwdFn12023(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;B	96a,W;A(W)(F*1),Z;C-1(Z),c;A	c,(F)(W*1);I	Z,$1;Y	ac;A	80a,J;C	4(J),W;A(W)(F*1),W;K$-1008,W;Q	ad;B D,(f);A J,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;R	ad;ac:A	80a,J;B D,(f);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;ad:A	88a,W;A(F)(W*1),Z;A	92a,c;A(F)(c*1),G;A	c,J;B	104a,c;A(F)(c*1),H;AA$2,Z;z	af;I	H,G;AF	ae;A	84a,Z;R	ap;ae:A	Z,M;A	84a,Z;C-72(Z),N;A	H,S;u$4,S;T(F)(N*1),S;C	8(S),N;R	b6;af:I	H,G;AF	ag;A	84a,Z;R	ap;ag:A	Z,M;A	84a,Z;C-72(Z),N;A	H,S;u$5,S;T(F)(N*1),S;C	8(S),N;R	ai;ah:T$32,N;ai:A	N,S;V(S)(F*1),S;K	S,S;Q	aj;w	H;I	G,H;Q	ah;R	ap;aj:I	H,G;z	ap;C-1(G),N;AA$2,M;z	ak;I	H,N;Y	ao;A	H,M;u$4,H;C-72(Z),N;T(F)(N*1),H;T$24,H;w	M;R	b3;ak:I	H,N;Y	ao;C-72(Z),M;A	H,N;u$5,H;T(F)(M*1),H;T$40,H;C	1(N),M;R	am;al:T$32,H;am:A	H,N;V(N)(F*1),N;K	N,N;Q	an;w	M;I	G,M;Q	al;R	ao;an:A	M,G;ao:A	G,(F)(c*1);ap:A(F)(W*1),G;A(F)(J*1),H;A(F)(c*1),M;AA$2,G;z	ar;I	M,H;AF	aq;X	G,G;R	ay;aq:C-72(Z),N;A	M,S;u$4,S;T(F)(N*1),S;C	8(S),N;R	b1;ar:I	M,H;AF	as;X	G,G;R	ay;as:C-72(Z),N;A	M,S;u$5,S;T(F)(N*1),S;C	8(S),N;R	au;at:T$32,N;au:A	N,S;V(S)(F*1),S;K	S,S;Q	av;w	M;I	H,M;Q	at;X	G,G;R	ay;av:I	M,H;AF	aw;X	G,G;R	ay;aw:C-72(Z),H;A(F)(H*1),H;AA$2,G;z	ax;u$4,M;C(M)(H*1),G;R	ay;ax:u$5,M;C(M)(H*1),G;ay:K	G,G;Y	az;B	·_consts+320(SB),H;A(F)(H*1),H;K	H,H;Y	aa;az:
d
b0:T$16,N;b1:A	N,S;V(S)(F*1),S;K	S,S;Q	av;w	M;I	H,M;Q	b0;X	G,G;R	ay;b2:T$16,H;b3:A	H,N;V(N)(F*1),N;K	N,N;Q	b4;w	M;I	G,M;Q	b2;R	ao;b4:A	M,G;R	ao;b5:T$16,N;b6:A	N,S;V(S)(F*1),S;K	S,S;Q	aj;w	H;I	G,H;Q	b5;R	ap;b7:T$32,N;b8:A	N,S;V(S)(F*1),S;K	S,S;Q	b9;w	M;I	H,M;Q	b7;X	J,J;R	a9;b9:I	M,H;AF	ba;X	J,J;R	a9;ba:C-72(W),H;A(H)(F*1),H;AA$2,J;z	bb;u$4,M;C(M)(H*1),J;R	a9;bb:u$5,M;C(M)(H*1),J;R	a9;bc:T$16,N;bd:A	N,S;V(S)(F*1),S;K	S,S;Q	b9;w	M;I	H,M;Q	bc;X	J,J;R	a9;be:T$32,G;bf:A	G,N;V(N)(F*1),N;K	N,N;Q	bg;w	M;I	H,M;Q	be;R	bh;bg:A	J,G;A	M,(F)(G*1);R	a5;bh:A	H,M;R	bg;bi:T$16,G;bj:A	G,N;V(N)(F*1),N;K	N,N;Q	bg;w	M;I	H,M;Q	bi;R	bh

TEXT ·Fn8503(SB),$120-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),W;A(W)(F*1),W;K	W,W;Q	a3;C	16(J),W;A(W)(F*1),W;C-68(W),Z;C-80(W),c;V(c)(F*1),G;C-24(W),J;A(Z)(F*1),H;AA$2,G;z	a1;K	H,H;Y	a0;C-72(W),G;A(F)(G*1),G;T$8,G;X	M,M;R	bj;a0:A	J,G;A$0,(F)(G*1);R	a5;a1:K	H,H;Y	a2;C-72(W),G;A(F)(G*1),G;T$8,G;X	M,M;R	bf;a2:A	J,G;A$0,(F)(G*1);R	a5;a3:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4
d
a4:
d
a5:A	J,G;A(c)(F*1),J;A(Z)(F*1),H;A(F)(G*1),M;AA$2,J;z	a7;I	M,H;z	a6;C-72(W),N;A	M,S;u$4,S;T(F)(N*1),S;C	8(S),N;R	bd;a6:X	J,J;R	a9;a7:I	M,H;z	a8;C-72(W),N;A	M,S;u$5,S;T(F)(N*1),S;C	8(S),N;R	b8;a8:X	J,J;a9:K	J,J;Y	az;B	·_consts+320(SB),H;A(H)(F*1),H;K	H,H;Q	az;A	W,84a;A	Z,92a;A	c,88a;B	G,104a;R	ab;aa:A	G,J;ab:A	J,W;A(F)(W*1),W;A(W)(F*1),G;A	G,80a;A	G,W;B	W,96a;w(F)(W*1);C	16(G),W;A(W)(F*1),M;C	284(M),W;A(W)(F*1),W;T$16,W;A(W)(F*1),J;X	H,H;A	H,N;A	H,S;A	H,L;A	H,U;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;A U,36a;P ·gcasmFwdFn12023(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;B	96a,W;A(F)(W*1),Z;C-1(Z),c;A	c,(F)(W*1);I	Z,$1;Y	ac;A	80a,J;C	4(J),W;A(W)(F*1),W;K$-1008,W;Q	ad;B D,(f);A J,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;R	ad;ac:A	80a,J;B D,(f);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;Q	a4;B	32(D),F;ad:A	88a,W;A(F)(W*1),Z;A	92a,c;A(F)(c*1),G;A	c,J;B	104a,c;A(F)(c*1),H;AA$2,Z;z	af;I	H,G;AF	ae;A	84a,Z;R	ap;ae:A	Z,M;A	84a,Z;C-72(Z),N;A	H,S;u$4,S;T(F)(N*1),S;C	8(S),N;R	b6;af:I	H,G;AF	ag;A	84a,Z;R	ap;ag:A	Z,M;A	84a,Z;C-72(Z),N;A	H,S;u$5,S;T(F)(N*1),S;C	8(S),N;R	ai;ah:T$32,N;ai:A	N,S;V(S)(F*1),S;K	S,S;Q	aj;w	H;I	G,H;Q	ah;R	ap;aj:I	H,G;z	ap;C-1(G),N;AA$2,M;z	ak;I	H,N;Y	ao;A	H,M;u$4,H;C-72(Z),N;T(F)(N*1),H;T$24,H;w	M;R	b3;ak:I	H,N;Y	ao;C-72(Z),M;A	H,N;u$5,H;T(F)(M*1),H;T$40,H;C	1(N),M;R	am;al:T$32,H;am:A	H,N;V(N)(F*1),N;K	N,N;Q	an;w	M;I	G,M;Q	al;R	ao;an:A	M,G;ao:A	G,(F)(c*1);ap:A(F)(W*1),G;A(F)(J*1),H;A(F)(c*1),M;AA$2,G;z	ar;I	M,H;AF	aq;X	G,G;R	ay;aq:C-72(Z),N;A	M,S;u$4,S;T(F)(N*1),S;C	8(S),N;R	b1;ar:I	M,H;AF	as;X	G,G;R	ay;as:C-72(Z),N;A	M,S;u$5,S;T(F)(N*1),S;C	8(S),N;R	au;at:T$32,N;au:A	N,S;V(S)(F*1),S;K	S,S;Q	av;w	M;I	H,M;Q	at;X	G,G;R	ay;av:I	M,H;AF	aw;X	G,G;R	ay;aw:C-72(Z),H;A(F)(H*1),H;AA$2,G;z	ax;u$4,M;C(M)(H*1),G;R	ay;ax:u$5,M;C(M)(H*1),G;ay:K	G,G;Y	az;B	·_consts+320(SB),H;A(H)(F*1),H;K	H,H;Y	aa;az:
d
b0:T$16,N;b1:A	N,S;V(S)(F*1),S;K	S,S;Q	av;w	M;I	H,M;Q	b0;X	G,G;R	ay;b2:T$16,H;b3:A	H,N;V(N)(F*1),N;K	N,N;Q	b4;w	M;I	G,M;Q	b2;R	ao;b4:A	M,G;R	ao;b5:T$16,N;b6:A	N,S;V(S)(F*1),S;K	S,S;Q	aj;w	H;I	G,H;Q	b5;R	ap;b7:T$32,N;b8:A	N,S;V(S)(F*1),S;K	S,S;Q	b9;w	M;I	H,M;Q	b7;X	J,J;R	a9;b9:I	M,H;AF	ba;X	J,J;R	a9;ba:C-72(W),H;A(F)(H*1),H;AA$2,J;z	bb;u$4,M;C(M)(H*1),J;R	a9;bb:u$5,M;C(M)(H*1),J;R	a9;bc:T$16,N;bd:A	N,S;V(S)(F*1),S;K	S,S;Q	b9;w	M;I	H,M;Q	bc;X	J,J;R	a9;be:T$32,G;bf:A	G,N;V(N)(F*1),N;K	N,N;Q	bg;w	M;I	H,M;Q	be;R	bh;bg:A	J,G;A	M,(F)(G*1);R	a5;bh:A	H,M;R	bg;bi:T$16,G;bj:A	G,N;V(N)(F*1),N;K	N,N;Q	bg;w	M;I	H,M;Q	bi;R	bh

TEXT ·Fn8745(SB),$56-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;C	24(J),F;A(F)(G*1),H;K	H,H;Y	a0;A	F,44a;X	H,H;X	M,M;R	a7;a0:C	20(J),F;A(G)(F*1),J;B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G
A	l0+8(FP),J
C	12(J),F;A(F)(G*1),F;K	F,F;Y	a2;A	F,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);I	M,$1;Y	a1;C	4(F),H;A(H)(G*1),G;K$-1008,G;Q	a2;A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5
A	l0+8(FP),J
R	a2;a1:A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5
A	l0+8(FP),J
a2:B D,(f);A J,8a;P ·gcasmFwdFn11603(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G
A	l0+8(FP),F
C	16(F),H;A(H)(G*1),J;K	J,J;Y	a4;A	H,44a;A	J,M;A(M)(G*1),N;C-1(N),S;A	S,(G)(M*1);I	N,$1;Y	a3;C	4(J),M;A(M)(G*1),M;K$-1008,M;Q	a4;B D,(f);A J,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),G
A	l0+8(FP),F
A	44a,H;R	a4;a3:B D,(f);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),G
I	40(G),$0;Q	a5;B	32(G),G
A	l0+8(FP),F
A	44a,H;a4:A$0,(G)(H*1);C	8(F),D;B$0,(G)(D*1);A	F,D;B$0,(G)(D*1)
d
a5:
d
a6:A	40a,N;T$16,N
A	l0+8(FP),J
A	N,H;A	F,M;a7:A	H,40a;A	M,36a;C	20(J),F;A(G)(F*1),G;C(H)(G*1),J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Q	a5;B	32(D),G;A	36a,F;w	F;A	44a,H;A(H)(G*1),M;I	M,F;AO	a6
A	l0+8(FP),J
R	a0

TEXT ·Fn8787(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
A	80(D),F;A	F,48a;C-272(F),H;C	28(J),M;l	32(D),M;A	H,80(D);I(M),$0;Y	a0;B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;R	a4;a0:
A	G,l1+12(FP)
A	H,64a;C-256(F),J;A	J,68a;A$256,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14095(SB);E 16a,D;K	D,D;Y	a3
B	m+0(FP),D
B	32(D),F;B	·_consts+304(SB),H;B	·_consts+408(SB),M;A(M)(F*1),N;A(H)(F*1),H;K	N,N;Q	a1;A$28255024,(F)(M*1);A$28255024,N;a1:A	H,52a;I	H,$76;AB	a2;X	H,H;a2:B	·_consts+416(SB),M;C(M)(H*2),H;A	H,H;n(F)(H*1),J;C	20(N),H;A(H)(F*1),G;T$26781896,J;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn37851(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;A	48a,M;T$-268,M;A	D,(H)(M*1);A	64a,M;A	M,N;A	52a,S;A	S,(H)(N*1);B	F,D;X	J,J;A$2,G;A	M,H;A$8631530,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Q	a4;B	32(F),D
A	l1+12(FP),G
T$8,G;A$2,(D)(G*1);B	F,G;R	a7;a3:
B	m+0(FP),D
A	68a,J;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	a5;a4:
d
a5:B	32(G),F;C	16(D),H;A	60a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	a6;A	D,56a;B	F,72a;C	20(D),J;B	G,D;A	68a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	56a,D
B	m+0(FP),G
B	72a,F;A	60a,M;a6:
A	l1+12(FP),J
C	8(J),H;A$262,(F)(H*1);A	J,J;A	D,(F)(J*1);C(D)(M*1),D;C	20(D),D;A	D,D;y$0,(F)(D*1);a7:A	48a,D;A	D,80(G)
d

TEXT ·Fn8806(SB),$88-36
O
B m+0(FP),D
E l0+8(FP),J
B l1+16(FP),G
E l2+24(FP),M
E l3+28(FP),H
E l4+32(FP),N
AQ	AL,(D);B	G,F;j$3,G;K	G,G;Y	a5;B	F,72a
A	H,l3+28(FP)
A	N,l4+32(FP)
B	32(D),S;K	H,H;Y	a1
A	J,l0+8(FP)
A	G,60a;A	H,M;A(M)(S*1),M;C	24(M),L;A(L)(S*1),S;K	S,S;Y	a0;A	M,J;X	G,G;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn11616(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),S;A	60a,G;B	72a,F
A	l0+8(FP),J
R	a1;a0:A	M,68a;C	8(M),J;B D,(f);A J,8a;P ·gcasmFwdFn13804(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),S;A	68a,F;C	16(F),N;A$4,(S)(N*1);T$8,F;B$0,(S)(F*1);A	60a,G;B	72a,F
A	l0+8(FP),J
a1:B	·_consts+424(SB),N;C(N)(G*4),N;A	N,N;B	F,M;j$4,M;AD(S)(N*1),M;A$6,G;X	H,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11214(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;B	32(F),H;K	D,D;Y	a4
A	l3+28(FP),M
K	M,M;Y	a3;B	72a,N;Al	N,N;Y	a3;B	·_consts+304(SB),N;A(N)(H*1),N;I	N,$6;Q	a3;A	M,M;A(M)(H*1),J;C	24(J),M;A(M)(H*1),H;K	H,H;Y	a2;B	F,D;A$1,G;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn11616(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6;B	32(F),H;R	a3;a2:A	J,64a;T$8,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn13804(SB)
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),H;A	64a,D;C	16(D),G;A$4,(H)(G*1);T$8,D;B$1,(H)(D*1);a3:
A	l4+32(FP),D
T$8,D;A$2,(H)(D*1)
d
a4:
A	l4+32(FP),D
T$8,D;A$3,(H)(D*1)
d
a5:A	M,J;A$9243089,G;X	M,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
I	40(F),$0;Y	a7;a6:
d
a7:
d

TEXT ·Fn8891(SB),$128-36
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),S
B	32(D),F;A	80(D),U;A	U,92a;C-16(U),W;A	W,80(D);C-4(U),W;A	W,108a;A$0,(F)(W*1);C	8(G),Z;A	M,c;A(c)(F*1),G;A(Z)(F*1),Z;K	G,G;Y	a0
A	J,l0+8(FP)
A	H,l3+20(FP)
A	S,l5+28(FP)
A	Z,96a;B	c,112a;R	a9;a0:X	G,G;a1:AA$1,S;z	a3;A	G,100a;C	80(J),W;n(F)(W*1),L;C-4(U),S;j$1,L;A	J,G;A	H,M;X	H,H;A	H,N;A	Z,J;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;P ·gcasmFwdFn8892(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Y	a2;A	100a,G;K	G,G;Q	a6;B	F,D;A	92a,U;X	G,G;R	a5;a2:B	32(F),G;B	F,D
A	l4+24(FP),N
A	92a,U;A	108a,W;B	G,F;a3:K	N,N;Q	a4;A$2,G;R	a5;a4:A(F)(W*1),G;A	N,J;A	G,(F)(J*1);A$2,G;a5:A	U,80(D);A	G,D
A D,r0+32(FP)
d
a6:B	F,D;A	G,J;B D,(f);A J,8a;P ·gcasmFwdFn11124(SB)
B	m+0(FP),G
I	40(G),$0;Q	a7;B	G,D;A	92a,U;X	G,G;R	a5;a7:X	D,D
A D,r0+32(FP)
d
a8:
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),N
A	l5+28(FP),S
A	92a,U;A	96a,Z;B	112a,c;A	W,G;A	108a,W;a9:C	4(G),M;A(M)(F*1),M;K	M,M;Y	aa;A	G,L;A(F)(L*1),L;A	M,W;A	L,(F)(W*1);R	ab;aa:A	G,L;C	8(G),W;A(F)(W*1),W;A(F)(L*1),L;K	W,W;Y	ab;A	W,W;A	L,(F)(W*1);ab:K	L,L;Q	ac;C	8(G),W;A(F)(W*1),W;K	W,W;Y	ae;R	ad;ac:A	L,W;ad:T$4,W;A	M,(F)(W*1);ae:A	G,104a;C	8(G),W;A$0,(F)(W*1);A	G,W;B$0,(F)(W*1);C	12(G),W;A(W)(F*1),W;C	16(G),c;A(c)(F*1),N;C	80(J),c;n(F)(c*1),L;C-4(U),S;j$1,L;A	J,G;A	H,M;A	W,H;A	Z,J;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;A S,28a;A L,32a;P ·gcasmFwdFn8892(SB);E 40a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Q	af;B	F,D;A	104a,J;B D,(f);A J,8a;P ·gcasmFwdFn11124(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;B	32(D),F;B	112a,U;A(U)(F*1),W;K	W,W;Q	a8
A	l0+8(FP),J
A	l3+20(FP),H
A	l4+24(FP),N
A	l5+28(FP),S
A	92a,U;A	108a,W;A	96a,Z;A	104a,G;R	a1;af:A	104a,G;R	a6

TEXT ·Fn8914(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),S;A(S)(F*1),H;K	H,H;Y	a5
A	G,l1+12(FP)
C	56(J),S;V(S)(F*1),S;C	48(J),L;I	S,$6;Q	a0;A	L,S;A(S)(F*1),S;R	a1;a0:
A	J,l0+8(FP)
A	H,72a;A	L,76a;A	L,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Y	a4;B	32(F),S
A	l1+12(FP),G
A	l0+8(FP),J
A	72a,H;A	76a,L;B	S,F;A	D,S
B	m+0(FP),D
a1:C	27(J),U;V(U)(F*1),U;AA$3,U;z	a2;I	H,$1;A$1,F;s	H,F;A$10,G;X	J,J;R	a6;a2:C	16(S),L;A(F)(L*1),G;C	20(S),F;C-1(H),S;C	64(J),L;I	H,$1;A$0,M;s	L,M;A	F,J;A	S,H;A$1,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn8915(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	a7;K	D,D;Y	a3;B	32(F),G
A	l1+12(FP),F
A	F,J;A	D,(G)(J*1);T$4,D;A(D)(G*1),D;T$8,F;K$64,D;A$262,D;A$6,J;s	J,D;A	D,(G)(F*1);a3:
d
a4:B	F,D;A$9,G;A$1,F;A$4,J;A	76a,L;R	a6;a5:A$1,J;A$-1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	a7;A$1,G;X	F,F;X	J,J;X	L,L;a6:X	M,M;A	J,H;A	L,N;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a7
d
a7:
d

TEXT ·Fn8999(SB),$80-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;A	80(D),H;A	H,56a;C-32(H),N;A	N,80(D);C	24(J),S;A(S)(F*1),J;K	J,J;Y	a1;A	N,64a;A$8940735,G;A$27,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;K	D,D;Q	a0;B	F,D;A	64a,N;B	H,F;A	56a,H;R	a1;a0:C	8(D),N;V(N)(H*1),N;I	N,$6;Y	a2;B	F,D;A	64a,N;B	H,F;A	56a,H;a1:C-28(H),S;A$8707918,(F)(S*1);A	N,S;A$8393774,(F)(S*1);X	J,J;A$2,G;A$8718192,M;A	N,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Q	a6;R	a8;a2:A	D,N;A(N)(H*1),N;C	4(N),S;A	S,68a;V(S)(H*1),L;AA$6,L;AF	a3;A	N,L;w(H)(L*1);a3:A	N,60a;A	56a,S;C-16(S),L;A$8393774,(H)(L*1);C-12(S),L;T$20,N;A	N,(H)(L*1);C-16(S),H;B	F,D;X	J,J;A$2,G;A$8718192,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),G;A	68a,F;V(F)(G*1),F;AA$6,F;z	a4;B	D,F;R	a8;a4:A	60a,J;A	J,F;A(F)(G*1),H;C-1(H),M;A	M,(G)(F*1);I	H,$1;Y	a5;B	D,F;R	a8;a5:B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
d
a7:B	G,F;a8:A	56a,D;A	D,80(F)
d

TEXT ·Fn9041(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),S;A(S)(F*1),S;I	S,$1;Q	a1;B	·_consts+432(SB),S;C	56(J),L;V(L)(F*1),L;C	48(J),N;A(S)(F*1),S;I	L,$8;Q	a3;A	N,L;A(L)(F*1),L;K	S,S;Y	a5;C	16(L),U;A(U)(F*1),U;I	U,S;Y	a5;C	16(S),W;V(F)(W*1),W;AA$0,W;z	a6;C	312(U),W;A(W)(F*1),W;K	W,W;Y	a0;T$328,U;A(U)(F*1),U;AH	W;R	a9;a0:X	W,W;R	a7;a1:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	a2;A$1,J;X	G,G;A	G,M;A	G,H;A	G,N;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a2
d
a2:
d
a3:K	S,S;Q	a4;A$9,J;A$1,G;X	M,M;A$18,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a2
d
a4:T$4,S;A(S)(F*1),M;T$20,M;A$3,J;A$1,G;X	H,H;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a2
d
a5:C	16(J),D;A(D)(F*1),D;T$-48,D;A	D,D;A(D)(F*1),D;C-8(L),J;A	J,J;A(J)(F*1),J;AH	J;E	J,J;A	G,H;B	J,G;q	G,D;C	8(H),J;K$1,D;A$2,D;A$3,H;s	H,D;A	D,(F)(J*1)
d
a6:T$8,U;A(U)(F*1),U;I	U,S;AY	R12B;V	R12B,W;Y	a7;K	U,U;Q	a6;a7:K	W,W;Y	a3;R	a5;a8:T$4,U;AH	W;a9:A	U,Z;A(F)(Z*1),Z;I	Z,S;AY	R13B;V	R13B,Z;Y	aa;K	W,W;Q	a8;A	Z,W;R	a7;aa:A	Z,W;R	a7

TEXT ·Fn9056(SB),$80-12
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),F;C-8(J),H;A	H,H;A(H)(F*1),M;C-56(J),N;A	N,60a;K	M,M;Y	a3;A	M,64a;A$0,(F)(H*1);C	164(M),H;A	H,68a;A(H)(F*1),J;A	N,G;ROLQ$61,G;B D,(f);A J,8a;B G,16a;P ·gcasmFwdFn13312(SB);E 24a,D
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),G;A	68a,F;A(F)(G*1),J;C	24(J),H;A(G)(H*1),G;K	G,G;Y	a0
A	l0+8(FP),J
R	a3;a0:B D,(f);A J,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),G;A	64a,F;T$80,F;V(G)(F*1),F;A	68a,H;A(H)(G*1),J;AA$0,F;z	a1;B D,(f);A J,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;R	a2;a1:B D,(f);A J,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),G;a2:A	68a,F;A$0,(G)(F*1)
A	l0+8(FP),J
a3:T$-40,J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	32(D),G;A	60a,F;A	F,F;A(F)(G*1),J;K	J,J;Y	a4;C	8(J),F;A(F)(G*1),H;C-1(H),M;A	M,(G)(F*1);C	8(J),F;I	H,$1;Y	a5;C	12(J),H;A(H)(G*1),G;K$-1008,G;Q	a4;A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;a4:
A	l0+8(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn13600(SB)
B	m+0(FP),G
I	40(G),$0;Q	a6
d
a5:A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6
A	l0+8(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn13600(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
d
a7:
d

TEXT ·Fn9084(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;C-16(H),N;A	N,80(D);C	28(J),N;A(F)(N*1),N;I	N,$1;Q	a6
A	G,l1+12(FP)
C	56(J),N;V(N)(F*1),N;j$254,N;T$48,J;I	N,$4;Q	a0;C-4(H),M;A	J,(F)(M*1);R	a1;a0:A	J,68a;C-4(H),G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11530(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;K	D,D;Y	a5;B	32(F),G;A	64a,H;C-4(H),M;A(G)(M*1),J;B	F,D;B	G,F
A	l1+12(FP),G
a1:C	8(J),M;V(M)(F*1),M;I	M,$4;Y	a4;A	J,J;C	8(G),M;v(F)(J*1),X0;A$5,(F)(M*1);V	Sse41(SB),J;K	J,J;Y	a2;ROUNDSD$2,X0,X0;R	a3;a2:B	F,72a;v X0,(f);P ·gcasmMathCeil(SB);v 8a,X0
B	m+0(FP),D
A	l1+12(FP),G
B	72a,F;A	64a,H;a3:A	G,G;v	X0,(F)(G*1);R	a8;a4:B D,(f);A J,8a;P ·gcasmFwdFn13654(SB);v 16a,X0
B	m+0(FP),G
I	40(G),$0;Q	a9;B	32(G),D
A	l1+12(FP),F
C	8(F),J;A$5,(D)(J*1);A	F,F;v	X0,(D)(F*1);B	G,D;A	64a,H;R	a8;a5:B	F,D;A$9,G;A$1,F;A$22,J;A	68a,H;R	a7;a6:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A$1,G;X	F,F;X	J,J;X	H,H;a7:X	M,M;A	H,N;A	J,H;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a9;B	F,D;A	64a,H;a8:A	H,80(D)
d
a9:
d

TEXT ·Fn9085(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;C-16(H),N;A	N,80(D);C	28(J),N;A(F)(N*1),N;I	N,$1;Q	a6
A	G,l1+12(FP)
C	56(J),N;V(N)(F*1),N;j$254,N;T$48,J;I	N,$4;Q	a0;C-4(H),M;A	J,(F)(M*1);R	a1;a0:A	J,68a;C-4(H),G;A$1,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11530(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;K	D,D;Y	a5;B	32(F),G;A	64a,H;C-4(H),M;A(G)(M*1),J;B	F,D;B	G,F
A	l1+12(FP),G
a1:C	8(J),M;V(M)(F*1),M;I	M,$4;Y	a4;A	J,J;C	8(G),M;v(F)(J*1),X0;A$5,(F)(M*1);V	Sse41(SB),J;K	J,J;Y	a2;ROUNDSD$1,X0,X0;R	a3;a2:B	F,72a;v X0,(f);P ·gcasmMathFloor(SB);v 8a,X0
B	m+0(FP),D
A	l1+12(FP),G
B	72a,F;A	64a,H;a3:A	G,G;v	X0,(F)(G*1);R	a8;a4:B D,(f);A J,8a;P ·gcasmFwdFn13654(SB);v 16a,X0
B	m+0(FP),G
I	40(G),$0;Q	a9;B	32(G),D
A	l1+12(FP),F
C	8(F),J;A$5,(D)(J*1);A	F,F;v	X0,(D)(F*1);B	G,D;A	64a,H;R	a8;a5:B	F,D;A$9,G;A$1,F;A$22,J;A	68a,H;R	a7;a6:A$1,J;A	J,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A$1,G;X	F,F;X	J,J;X	H,H;a7:X	M,M;A	H,N;A	J,H;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a9;B	F,D;A	64a,H;a8:A	H,80(D)
d
a9:
d

TEXT ·Fn9223(SB),$80-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),S;A(S)(F*1),S;I	S,$2;z	a7;K	S,S;Q	a0;X	H,H;R	a2;a0:C	56(J),S;V(F)(S*1),S;C	48(J),L;I	S,$7;Q	a1;A	L,H;A(H)(F*1),H;R	a2;a1:I	S,$1;Q	a6;X	H,H;a2:
A	G,l1+12(FP)
B	·_consts+440(SB),M;A(F)(M*1),M;K	M,M;Q	a3;A	H,68a;B D,(f);P ·gcasmFwdFn11243(SB);E 8a,D
B	m+0(FP),G
I	40(G),$0;Q	a9;B	32(G),F;B	·_consts+440(SB),H;A	D,(F)(H*1)
A	l1+12(FP),G
A	68a,H;A	D,M
B	m+0(FP),D
a3:K	H,H;Y	a4;A	M,64a;A	M,J;A	H,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn9216(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a9;I	D,$-1;Y	a5;B	32(F),F
A	l1+12(FP),G
A	64a,M;a4:C	24(M),D;A(D)(F*1),J;C	8(G),H;A$265,(F)(H*1);A	G,G;A	J,(F)(G*1);A(F)(D*1),D;w(F)(D*1);a5:
d
a6:A$9,G;A$1,F;A$7,J;R	a8;a7:X	J,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	a9;A$1,G;X	F,F;X	J,J;X	L,L;a8:X	M,M;A	J,H;A	L,N;A	G,J;A	F,G;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	a9
d
a9:
d

TEXT ·Fn9269(SB),$72-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;C-16(H),M;A	M,60a;A	M,80(D);A	G,N;C	8(G),S;V(S)(F*1),L;A(N)(F*1),N;I	L,$6;Q	a0;A	G,M;R	a3;a0:A	M,L;A	N,(F)(L*1);A(S)(F*1),S;C-8(H),U;A	S,(F)(U*1);C	4(G),W;A(W)(F*1),W;C-12(H),Z;A	W,(F)(Z*1);K$65280,S;Y	a1;A	N,N;w(F)(N*1);V(U)(F*1),S;a1:V	R9B,N;I	N,$6;Q	a2;A(L)(F*1),N;R	a3;a2:A	M,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11532(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a6;K	D,D;Y	a4;A	D,N;A	60a,M;B	F,D;a3:A	M,56a;A	N,J;B D,(f);A J,8a;P ·gcasmFwdFn13713(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Q	a6;B	32(G),F
A	l0+8(FP),H
A	H,M;A	D,(F)(M*1);C	4(D),M;A(M)(F*1),M;T$8,H;K$64,M;A$262,M;A$6,N;s	N,M;A	M,(F)(H*1);A	56a,F;A	60a,H;I	F,H;Q	a7;R	a5;a4:B	F,D;A$1,J;A$4,G;A	60a,M;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11508(SB)
B	m+0(FP),D
I	40(D),$0;Q	a6;B	D,G;A	60a,F;a5:B	G,D;A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;Y	a7;a6:
d
a7:A	52a,D;A	D,80(G)
d

TEXT ·Fn9289(SB),$88-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;C	28(J),H;A(F)(H*1),H;I	H,$2;Q	a9
A	G,l1+12(FP)
C	56(J),H;V(H)(F*1),H;C	48(J),M;I	H,$6;Q	a0;A	M,H;A(H)(F*1),H;R	a1;a0:
A	J,l0+8(FP)
A	M,76a;A	M,J;A$1,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	ab;K	D,D;Y	a7;B	32(F),H
A	l1+12(FP),G
A	l0+8(FP),J
B	H,F;A	D,H
B	m+0(FP),D
a1:C	72(J),M;V(M)(F*1),M;T$64,J;I	M,$6;Q	a2;A	J,D;A(F)(D*1),D;R	a3;a2:A	J,68a;A	H,72a;A$2,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	ab;K	D,D;Y	a6;B	32(F),F
A	l1+12(FP),G
A	72a,H;a3:C	16(H),J;A(J)(F*1),J;C	16(D),M;A(M)(F*1),M;I	M,J;AO	a5;K	M,M;Y	a4;T	H,J;t	M,J;T$20,J;T$20,D;R	af;a4:X	D,D;R	ad;a5:A$2,D;R	ac;a6:A$2,D;A	68a,G;R	a8;a7:A$1,D;A	76a,G;a8:A$9,J;A$4,H;R	aa;a9:A$2,J;A	J,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;Q	ab;B	D,F;A$1,J;X	D,D;X	H,H;X	G,G;aa:X	M,M;A	G,N;A	D,G;B	F,D;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;Q	ab
d
ab:
d
ac:T$8,G;A	D,(F)(G*1)
d
ad:K	D,D;A$3,D;A$2,J;s	J,D;R	ac;ae:AH	M;w	J;w	D;af:A	J,H;V(H)(F*1),H;A	D,N;V(N)(F*1),N;I	N,H;Q	ag;I	M,$1;Q	ae;X	D,D;R	ad;ag:t	N,H;A	H,D;R	ad

TEXT ·Fn9528(SB),$72-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,52a;C-48(F),H;A	H,56a;B	32(D),N;A	H,80(D);K	M,M;Y	a0
A	G,l1+12(FP)
A	M,l2+16(FP)
C	12(J),F;A(N)(F*1),F;A(F)(N*1),J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14748(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;B	32(F),N;K	D,D;Aa	a3;B	F,D
A	l1+12(FP),G
A	52a,F
A	l0+8(FP),J
A	56a,H;a0:C-20(F),M;C	12(J),S;A(N)(S*1),L;T$16,L;y$1,(N)(L*1);C	16(G),L;C-8(F),U;B$0,(N)(U*1);C-16(F),W;B$0,(N)(W*1);C	20(G),Z;C-4(F),c;C-12(F),G;A	M,F;A$27832196,(N)(F*1);A(N)(S*1),H;T$12,H;w(N)(H*1);A(L)(N*1),H;A	H,(N)(U*1);A	Z,(N)(W*1);A$0,(N)(c*1);A	H,(N)(G*1);A(N)(F*1),H;K	H,H;Q	a1;A$27832196,(N)(F*1);a1:A	S,60a;A(N)(S*1),F;A(F)(N*1),J;A	M,G;B D,(f);A J,8a;A G,12a;P ·gcasmFwdFn14756(SB);E 16a,D
B	m+0(FP),F
I	40(F),$0;Q	a4;K	D,D;AI	a2;B	32(F),N;A	60a,S;A(N)(S*1),S;T$4,S;A(S)(N*1),S;T$4,S;A(S)(N*1),S;A	56a,H;A	H,L;A	S,(N)(L*1);B	F,D;X	J,J;A$2,G;A$8635152,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Q	a4;A$-1,D;R	a6;a2:B	F,D
A	l0+8(FP),J
B D,(f);A J,8a;P ·gcasmFwdFn9529(SB)
B	m+0(FP),G
I	40(G),$0;Q	a4;B	G,F;X	D,D;R	a6;a3:A	52a,H;C-32(H),S
A	l2+16(FP),L
A	L,(N)(S*1);T$-32,H;B	F,D;X	J,J;A$2,G;A$9591010,M;B D,(f);A J,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;Y	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:A$-1,D;a6:A	52a,G;A	G,80(F)
A D,r0+24(FP)
d

TEXT ·Fn965(SB),$112-16
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-32(M),H;A	H,88a;A	H,80(D);C	28(J),H;A(H)(F*1),J;C-16(M),H;C-8(M),N;A	N,(F)(H*1);T$-16,M;A$8805266,G;B D,(f);A J,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
I	40(F),$0;Q	d4;I	D,$-1;Y	d7;B	32(F),N;A	76a,S;C-8(S),L;n(N)(L*1),U;I	U,$280;AC	bf;I	U,$144;AC	ap;I	U,$129;AC	aa;I	U,$69;AC	a4;I	U,$2;AC	a1;K	U,U;Q	a0;A$9182629,D;R	d2;a0:I	U,$1;Q	d1;A$9296010,D;R	d2;a1:I	U,$67;AC	a2;I	U,$3;Q	d1;A$9185020,D;R	d2;a2:I	U,$68;Q	a3;A$9263543,D;R	d2;a3:A$9294574,D;R	d2;a4:I	U,$72;AC	a7;I	U,$70;Q	a5;A$9311007,D;R	d2;a5:I	U,$71;Q	a6;A$9208313,D;R	d2;a6:A$9321493,D;R	d2;a7:I	U,$127;AC	a8;I	U,$73;Q	d1;A$9267141,D;R	d2;a8:I	U,$128;Q	a9;A$9183039,D;R	d2;a9:A$9172968,D;R	d2;aa:I	U,$136;AC	ah;I	U,$132;AC	ad;I	U,$130;Q	ab;A$9182841,D;R	d2;ab:I	U,$131;Q	ac;A$9182872,D;R	d2;ac:A$9182797,D;R	d2;ad:I	U,$134;AC	af;I	U,$133;Q	ae;A$9285487,D;R	d2;ae:A$9183000,D;R	d2;af:I	U,$135;Q	ag;A$9183020,D;R	d2;ag:A$9182981,D;R	d2;ah:I	U,$140;AC	al;I	U,$138;AC	aj;I	U,$137;Q	ai;A$9219906,D;R	d2;ai:A$9263506,D;R	d2;aj:I	U,$139;Q	ak;A$9263462,D;R	d2;ak:A$9263481,D;R	d2;al:I	U,$142;AC	an;I	U,$141;Q	am;A$9183079,D;R	d2;am:A$9211761,D;R	d2;an:I	U,$143;Q	ao;A$9293031,D;R	d2;ao:A$9248567,D;R	d2;ap:I	U,$265;AC	b0;I	U,$256;AC	av;I	U,$147;AC	as;I	U,$145;Q	aq;A$9245712,D;R	d2;aq:I	U,$146;Q	ar;A$9183056,D;R	d2;ar:A$9237032,D;R	d2;as:I	U,$254;AC	at;I	U,$148;Q	d1;A$9182958,D;R	d2;at:I	U,$255;Q	au;A$9182764,D;R	d2;au:A$9235195,D;R	d2;av:I	U,$261;AC	ay;I	U,$258;AC	ax;I	U,$257;Q	aw;A$9182526,D;R	d2;aw:A$9269002,D;R	d2;ax:I	U,$260;AP	d1;I	U,$261;Q	cx;A$9184177,D;R	d2;ay:I	U,$263;AC	az;I	U,$262;Y	d1;A$9166831,D;R	d2;az:I	U,$264;Q	d1;A$9194441,D;R	d2;b0:I	U,$272;AC	b7;I	U,$268;AC	b3;I	U,$266;Q	b1;A$9322934,D;R	d2;b1:I	U,$267;Q	b2;A$9187905,D;R	d2;b2:A$9263789,D;R	d2;b3:I	U,$270;AC	b5;I	U,$269;Q	b4;A$9237727,D;R	d2;b4:A$9321574,D;R	d2;b5:I	U,$271;Q	b6;A$9323105,D;R	d2;b6:A$9321523,D;R	d2;b7:I	U,$276;AC	bb;I	U,$274;AC	b9;I	U,$273;Q	b8;A$9323074,D;R	d2;b8:A$9253826,D;R	d2;b9:I	U,$275;Q	ba;A$9300355,D;R	d2;ba:A$9265990,D;R	d2;bb:I	U,$278;AC	bd;I	U,$277;Q	bc;A$9194508,D;R	d2;bc:A$9243301,D;R	d2;bd:I	U,$279;Q	be;A$9263340,D;R	d2;be:A$9286083,D;R	d2;bf:I	U,$534;AC	c5;I	U,$515;AC	bs;I	U,$287;AC	bm;I	U,$283;AC	bi;I	U,$281;Q	bg;A$9232382,D;R	d2;bg:I	U,$282;Q	bh;A$9241570,D;R	d2;bh:A$9177127,D;R	d2;bi:I	U,$285;AC	bk;I	U,$284;Q	bj;A$9240799,D;R	d2;bj:A$9269342,D;R	d2;bk:I	U,$286;Q	bl;A$9289935,D;R	d2;bl:A$9172501,D;R	d2;bm:I	U,$511;AC	bo;I	U,$508;AC	bn;I	U,$507;AP	d1;I	U,$508;Q	cx;A$9298189,D;R	d2;bn:I	U,$509;Q	d1;A$9191881,D;R	d2;bo:I	U,$513;AC	bq;I	U,$512;Q	bp;A$9254140,D;R	d2;bp:A$9237916,D;R	d2;bq:I	U,$514;Q	br;A$9237929,D;R	d2;br:A$9237982,D;R	d2;bs:I	U,$525;AC	by;I	U,$518;AC	bv;I	U,$516;Q	bt;A$9262289,D;R	d2;bt:I	U,$517;Q	bu;A$9182540,D;R	d2;bu:A$9249956,D;R	d2;bv:I	U,$520;AC	bx;I	U,$519;Q	bw;A$9286216,D;R	d2;bw:A$9237789,D;R	d2;bx:I	U,$521;Q	d1;A$9237744,D;R	d2;by:I	U,$529;AC	c2;I	U,$527;AC	c0;I	U,$526;Q	bz;A$9254623,D;R	d2;bz:A$9177478,D;R	d2;c0:I	U,$528;Q	c1;A$9284909,D;R	d2;c1:A$9312517,D;R	d2;c2:I	U,$532;AC	c3;I	U,$531;AP	d1;I	U,$532;Q	cx;A$9321877,D;R	d2;c3:I	U,$533;Q	c4;A$9301979,D;R	d2;c4:A$9301993,D;R	d2;c5:I	U,$549;AC	ck;I	U,$541;AC	cc;I	U,$537;AC	c8;I	U,$535;Q	c6;A$9254679,D;R	d2;c6:I	U,$536;Q	c7;A$9276537,D;R	d2;c7:A$9294284,D;R	d2;c8:I	U,$539;AC	ca;I	U,$538;Q	c9;A$9295852,D;R	d2;c9:A$9193666,D;R	d2;ca:I	U,$540;Q	cb;A$9308219,D;R	d2;cb:A$9308134,D;R	d2;cc:I	U,$545;AC	cg;I	U,$543;AC	ce;I	U,$542;Q	cd;A$9308671,D;R	d2;cd:A$9254695,D;R	d2;ce:I	U,$544;Q	cf;A$9222586,D;R	d2;cf:A$9293043,D;R	d2;cg:I	U,$547;AC	ci;I	U,$546;Q	ch;A$9290908,D;R	d2;ch:A$9276642,D;R	d2;ci:I	U,$548;Q	cj;A$9253598,D;R	d2;cj:A$9277696,D;R	d2;ck:I	U,$773;AC	cq;I	U,$769;AC	cm;I	U,$767;AP	d1;I	U,$768;Q	cl;A$9262358,D;R	d2;cl:I	U,$769;Q	cx;A$9262400,D;R	d2;cm:I	U,$771;AC	co;I	U,$770;Q	cn;A$9262476,D;R	d2;cn:A$9264808,D;R	d2;co:I	U,$772;Q	cp;A$9167278,D;R	d2;cp:A$9277095,D;R	d2;cq:I	U,$1023;AC	ct;I	U,$775;AC	cs;I	U,$774;Q	cr;A$9236923,D;R	d2;cr:A$9254642,D;R	d2;cs:I	U,$776;Q	d1;A$9236857,D;R	d2;ct:I	U,$1025;AC	cv;I	U,$1024;Q	cu;A$9228810,D;R	d2;cu:A$9277224,D;R	d2;cv:I	U,$1026;Q	cw;A$9294266,D;R	d2;cw:I	U,$1027;Q	cx;A$9254661,D;R	d2;cx:I	U,$2048;Q	cy;A$9299651,D;R	d2;cy:I	U,$2049;Q	cz;A$9235292,D;R	d2;cz:I	U,$2050;Q	d0;A$9296595,D;R	d2;d0:I	U,$1536;Q	d1;A$9255561,D;R	d2;d1:X	D,D;d2:K	D,D;Q	d3;B(N)(L*1),S;A	88a,H;A	H,L;B	S,(N)(L*1);B	·_consts+40(SB),S;A(S)(N*1),J;B	F,D;X	G,G;A$9012368,M;B D,(f);A J,8a;B G,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
I	40(F),$0;Q	d4;R	d7;d3:A	D,92a;A	D,J;B	F,D;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,84a;C	28(D),J;j$-8,J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
I	40(G),$0;Y	d5;d4:
d
d5:B	32(G),F;C	16(D),H;A	84a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);K	M,M;Y	d6;A	D,80a;B	F,96a;C	20(D),J;B	G,D;A	92a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	80a,D
B	m+0(FP),G
B	96a,F;A	84a,M;d6:
A	l1+12(FP),J
C	8(J),H;A$262,(F)(H*1);A	J,J;A	D,(F)(J*1);C(D)(M*1),D;C	20(D),D;A	D,D;y$0,(F)(D*1);B	G,F;d7:A	76a,D;A	D,80(F)
d

TEXT ·Fn9748(SB),$40-28
O
B m+0(FP),D
E l0+8(FP),J
E l1+12(FP),G
E l2+16(FP),M
B	32(D),H;C	8(G),N;B(N)(H*1),N;C	8(J),S;B	N,(H)(S*1);C	16(G),N;B(N)(H*1),N;C	16(J),S;B	N,(H)(S*1);C	24(G),N;A(N)(H*1),S;K	S,S;Y	a1;A	M,S;l	S,H;E(H),H;B	64(D),S;k	S,H;AB	ab;B	56(D),S;AE$4,H;B(H)(S*1),L;B	8(H)(S*1),F;B	Ty0(SB),H;k	L,H;Q	aa;A	N,28a;B(F),H;A	M,J;A$4,G;P	H
B	m+0(FP),H
I	40(H),$0;Q	a2;B	32(H),G
A	l0+8(FP),F
C	24(F),J;A	D,(G)(J*1);K	D,D;Y	a0;A	28a,J;A(G)(J*1),J;A(J)(G*1),J;A	D,M;A	J,(G)(M*1);C	36(F),J;A$0,(G)(J*1);C	28(F),J;B$0,(G)(J*1);A	F,J;B	G,H
A	l1+12(FP),G
R	a6;a0:X	D,D
A D,r0+24(FP)
d
a1:C	24(J),N;A$0,(H)(N*1);C	28(G),N;A(N)(H*1),S;K	S,S;Y	a5;A	M,S;l	S,H;E(H),H;B	64(D),S;k	S,H;AB	a9;B	56(D),S;AE$4,H;B(H)(S*1),L;B	8(H)(S*1),F;B	Ty0(SB),H;k	L,H;Q	a8;A	N,28a;B(F),H;A	M,J;A$16,G;P	H
B	m+0(FP),H
I	40(H),$0;Y	a3;a2:X	D,D
A D,r0+24(FP)
d
a3:B	32(H),G
A	l0+8(FP),F
C	28(F),J;A	D,(G)(J*1);K	D,D;Q	a4;X	D,D;R	a7;a4:A	28a,J;A(J)(G*1),J;C	8(J),M;B(M)(G*1),M;C	8(D),N;B	M,(G)(N*1);A	J,J;B(J)(G*1),J;A	D,M;B	J,(G)(M*1);C	32(F),J;B$0,(G)(J*1);A	F,J;B	G,H
A	l1+12(FP),G
R	a6;a5:C	28(J),F;A$0,(H)(F*1);C	32(G),F;B(F)(H*1),F;C	32(J),M;B	F,(H)(M*1);a6:T$40,G;B(H)(G*1),G;C	40(J),F;B	G,(H)(F*1);A$1,D;a7:
A D,r0+24(FP)
d
a8:B	L,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:B	L,D;B	H,J;B	Ty3(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);AT	D,D

TEXT ·Fn9961(SB),$96-20
O
B m+0(FP),D
E l0+8(FP),J
B	32(D),G;A	J,F;AS	J;R	a1;a0:w	F;AH	J;a1:A	F,H;V(H)(G*1),H;C-9(H),M;I	M,$5;AF	a0;I	H,$32;Y	a0
B	D,m+0(FP)
K	H,H;Q	a3;A$9844351,J;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,52a;C	1(D),J;A	J,64a
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D;K	D,D;Y	a2;A	52a,F;I	F,$-1;Y	a2;A	D,60a;A	D,J;A$9844351,G;A	64a,M
B	m+0(FP),D
B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	60a,D;a2:
A D,r0+16(FP)
d
a3:A	F,76a;A	J,68a;A	F,J;B D,(f);A J,8a;P ·gcasmFwdFn37997(SB);E 16a,D;I	D,$2;Aa	a4
B	m+0(FP),G
B	32(G),F;A	76a,H;C(D)(H*1),M;C-1(M),M;R	a8;a4:A	76a,G;C(G)(D*1),F;a5:A	68a,G;C(F)(G*1),H;A	H,72a;C(F)(G*1),J;C	1(J),J
B	m+0(FP),D
B D,(f);A J,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	72a,M;K	M,M;Y	a6;A	D,56a;B	F,80a;A	D,J;B	G,D;A	76a,G;B D,(f);A J,8a;A G,12a;A M,16a;P Hp48(SB);A	56a,D;B	80a,F;A	72a,M;a6:C(M)(D*1),G;A	G,G;y$0,(F)(G*1)
A D,r0+16(FP)
d
a7:A	N,M;a8:A	M,N;V(N)(F*1),N;C-9(N),S;I	S,$5;SETCC	R9B;V	R9B,S;I	N,$32;AR	R8B;V	R8B,N;K	S,N;Q	a9;C-1(M),N;I	H,N;AF	a7;A	M,F;R	a5;a9:C	1(M),F;R	a5

DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f847ae147ae147b+0(SB)/8,$0x3f847ae147ae147b
GLOBL ·gcf64_3f847ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_4014000000000000+0(SB)/8,$0x4014000000000000
GLOBL ·gcf64_4014000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4059000000000000+0(SB)/8,$0x4059000000000000
GLOBL ·gcf64_4059000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bf747ae147ae147b+0(SB)/8,$0xbf747ae147ae147b
GLOBL ·gcf64_bf747ae147ae147b(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfd0000000000000+0(SB)/8,$0xbfd0000000000000
GLOBL ·gcf64_bfd0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe8000000000000+0(SB)/8,$0x3fe8000000000000
GLOBL ·gcf64_3fe8000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_401c000000000000+0(SB)/8,$0x401c000000000000
GLOBL ·gcf64_401c000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn12999_jtpc(SB),NOSPLIT,$0-8
AN ·Fn12999(SB),D
B D,ret+0(FP)
d
TEXT ·Fn15369_jtpc(SB),NOSPLIT,$0-8
AN ·Fn15369(SB),D
B D,ret+0(FP)
d
TEXT ·Fn20075_jtpc(SB),NOSPLIT,$0-8
AN ·Fn20075(SB),D
B D,ret+0(FP)
d
TEXT ·Fn7440_jtpc(SB),NOSPLIT,$0-8
AN ·Fn7440(SB),D
B D,ret+0(FP)
d
