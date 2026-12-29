//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp17 ·gcasmH17
#define Hp6 ·gcasmH6
#define Hp71 ·gcasmH71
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
#define C LEAL
#define D AX
#define E MOVLQSX
#define F DX
#define G CX
#define H SI
#define I TESTL
#define J CMPL
#define K R10
#define L BX
#define M DI
#define N R8
#define O R11
#define P CALL
#define Q R9
#define R MOVBLZX
#define S R12
#define T JNE
#define U JMP
#define V NO_LOCAL_POINTERS
#define W ADDL
#define X XORL
#define Y R13
#define Z JEQ
#define c R15
#define d RET
#define f SP
#define g CMPQ
#define j MOVWLZX
#define k ADJSP
#define l ANDL
#define n INCL
#define q ADDQ
#define r MOVB
#define s BYTE
#define t SUBL
#define u SHLL
#define v SHRL
#define w SHLQ
#define y DECL
#define z JLS
#define AA MOVSD
#define AB JCC
#define AC MOVBQSX
#define AD ORL
#define AE CMOVLNE
#define AF BTL
#define AG JGT
#define AH JCS
#define AI CMOVLGT
#define AJ JLE
#define AK JGE
#define AM JHI
#define AN LONG
#define AO MOVWQSX
#define AP SETEQ
#define AQ LEAQ
#define AR XCHGL
#define AS TESTB
#define AT CMOVLLT
#define AU MOVW
#define AV JLT
#define AW SHRQ
#define AY UCOMISD
#define AZ TESTQ
#define Aa IMULQ
#define Ac MULSD
#define Ad CMOVLEQ
#define Af NEGL
#define Ag ADDSD
#define Ah CMOVLCS
#define Aj SARL
#define Ak SETCS
#define Al IMUL3L
#define Am ORQ
#define An SUBQ
#define Aq SETNE
#define Ar SARQ
#define As CMOVQNE
#define At XORPS
#define Au SETCC
#define Av MOVUPS
#define Aw CMOVQEQ
#define Ay IMULL
TEXT ·Fn10501(SB),$96-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,56a;C-80(M),H;A	H,64a;A	H,80(D);C-24(M),H;A	H,68a;B$0,(F)(H*1);C	28(L),H;A(H)(F*1),L;C-48(M),H;C-8(M),N;A	N,(F)(H*1);C-44(M),H;C-16(M),N;A	N,(F)(H*1);C-40(M),H;C-24(M),N;A	N,(F)(H*1);W$-48,M;A$8784345,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	an;J	D,$-1;T	a0;A	56a,M;U	ap;a0:B	32(F),H;A	56a,M;C-8(M),N;B(N)(H*1),N;AZ	N,N;AK	a1
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);U	ap;a1:C-16(M),Q;B(Q)(H*1),Q;AQ-2147483648(Q),K;B$-2147483650,O;g	O,K;AB	am;A	68a,K;B(K)(H*1),K;g	K,$65536;AB	al
A	l0+8(FP),O
W$16,O;A(O)(H*1),O;W$-32,O;A	O,O;A(O)(H*1),O;I	O,O;Z	ak;A	O,S;A(S)(H*1),L;I	L,L;Z	ak;W$14,O;R(H)(O*1),O;J	O,$1;Z	aj;C	48(L),O;B(H)(O*1),O;g	O,N;z	ah;C	24(L),O;A(O)(H*1),O;AF$1,O;AH	ag;AF$3,O;AH	af;I	Q,Q;T	a2;A$1,O;U	ab;a2:J	Q,$-3;z	a3;A$26754544,D;U	a9;a3:j	Q,O;J	O,$8;T	a4;A$26754544,D;U	a9;a4:J	O,$12;T	a5;A$26754556,D;U	a9;a5:J	O,$13;T	a6;X	O,O;U	ab;a6:J	O,$14;T	a7;A$26754568,D;U	a9;a7:J	O,$93;T	a8;A$26754592,D;U	a9;a8:J	O,$95;T	aa;A$26754580,D;a9:C	4(D),O;A	O,O;A(H)(O*1),O;I	O,O;Aq	R11B;R	R11B,O;U	ab;aa:X	O,O;ab:I	O,O;Z	ae;C	64(L),G;u$4,N;W(H)(G*1),N;C	4(N),G;A(G)(H*1),O;I	O,O;T	ac;B	Q,80a;B	K,72a;A	G,68a;A	L,60a;A	N,G;A(G)(H*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn37381(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	68a,H;A	D,(F)(H*1);I	D,D;Z	ad;A	56a,M;B	80a,Q;B	72a,K;B	F,H;A	D,O;B	G,F;ac:C	16(O),D;A	Q,(H)(D*1);C	80(O),D;j	K,G;A	G,(H)(D*1);A	O,D;AD$1,(H)(D*1);X	D,D;U	ai;ad:A	60a,L;W$8,L;B	G,D;A$14,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	56a,M;A$-1,D;U	ai;ae:W$8,L;B	F,D;A$16,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	56a,M;A$-1,D;U	ai;af:W$8,L;B	F,D;A$34,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	56a,M;A$-1,D;U	ai;ag:W$8,L;B	F,D;A$25,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	56a,M;A$-1,D;U	ai;ah:W$8,L;B	F,D;A$18,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	56a,M;A$-1,D;ai:
A	l1+12(FP),G
W$8,G;I	D,D;A$3,D;A$2,L;AE	L,D;A	D,(H)(G*1);U	ap;aj:B	F,D;X	L,L;A$9049254,G;A	L,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;T	an;A	56a,M;U	ap;ak:B	F,D;A$8521288,L;X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13880(SB)
B	m+0(FP),F
J	40(F),$0;T	an;A	56a,M;U	ap;al:C-64(M),N;A$65535,(H)(N*1);W$-64,M;B	F,D;A$3,L;A$8446915,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;T	an;A	56a,M;U	ap;am:A	64a,M;A	M,N;A$2147483647,(H)(N*1);B	F,D;A$2,L;A$9101560,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;Z	ao;an:
d
ao:A	56a,M;ap:A	M,80(F)
d

TEXT ·Fn10590(SB),$40-20
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),N;A	96(D),Q;A	N,K;t	Q,N;J	N,$65536;AK	a0;P Hp6(SB);U	am;a0:B	32(D),N;C-32(K),Q;A	Q,80(D);C	712(L),Q;A(Q)(N*1),K;I	K,K;Z	a9
B	D,m+0(FP)
C	708(L),K;A(K)(N*1),K;J	K,$1;T	a6;C	704(L),H;A(N)(H*1),H;q	N,H;E(H),H;B	64(D),M;g	M,H;z	al;B	56(D),M;w$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty0(SB),H;g	N,H;T	ak
A	L,l0+8(FP)
A	Q,28a;B(F),G;W$700,L;P	G
B	m+0(FP),G
J	40(G),$0;T	a7;B	32(G),N;J	D,$4;T	a5;B	·_consts+552(SB),H;R(N)(H*1),H;J	H,$1;T	a1;B	·_consts+560(SB),M;A(M)(N*1),M;I	M,M;Z	a1;A	M,Q;A(Q)(N*1),Q;J	Q,$27;Z	a1;W$224,M;INCQ(N)(M*1);a1:I	H,H;T	a2
A	l0+8(FP),L
U	a3;a2:
A	l0+8(FP),L
C	788(L),H;A(H)(N*1),H;I	H,H;Z	a3;A	H,M;A(M)(N*1),M;J	M,$27;Z	a3;W$224,H;INCQ(N)(H*1);a3:C	864(L),H;A(H)(N*1),H;W$164,H;q	N,H;E(H),H;B	64(G),M;g	M,H;z	aj;B	56(G),M;w$4,H;B(H)(M*1),D;B	8(H)(M*1),F;B	Ty0(SB),H;g	D,H;T	ai;B(F),H;B	G,D;P	H
B	m+0(FP),G
J	40(G),$0;T	a7;B	32(G),H;A	28a,M;A(M)(H*1),L;A	L,N;A	D,(H)(N*1);C	40(L),N;q	N,H;E(H),H;B	64(G),N;g	N,H;z	ah;B	56(G),N;w$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty1(SB),H;g	D,H;T	ag;B(F),H;B	G,D;X	G,G;P	H
B	m+0(FP),H
J	40(H),$0;T	a7;B	32(H),M;I	D,D;T	a4;A	28a,N;A(N)(M*1),L;C	108(L),Q;q	Q,M;E(M),M;B	64(H),Q;g	Q,M;z	af;B	56(H),Q;w$4,M;B(M)(Q*1),K;B	8(M)(Q*1),F;B	Ty1(SB),M;g	K,M;T	ae;A	D,24a;B(F),M;B	H,D;A$1,G;P	M
B	m+0(FP),H
J	40(H),$0;T	a7;B	32(H),M;A	24a,D;a4:A	28a,G;A$0,(M)(G*1);U	aa;a5:B	G,D
A	l0+8(FP),L
a6:C	136(L),Q;A(Q)(N*1),L;C	556(L),Q;A(Q)(N*1),Q;W$4,Q;q	Q,N;E(N),N;B	64(D),Q;g	Q,N;z	ad;B	56(D),Q;w$4,N;B(N)(Q*1),K;B	8(N)(Q*1),F;B	Ty2(SB),N;g	K,N;T	ac;B(F),N;A$2014,G;A$9431854,M;A$8434805,H;P	N
B	m+0(FP),N
J	40(N),$0;Z	a8;a7:X	D,D
A D,r0+16(FP)
d
a8:X	D,D;U	ab;a9:B	D,H;X	D,D;aa:B	H,N;ab:W$32,80(N)
A D,r0+16(FP)
d
ac:B	K,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	K,D;B	M,L;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:B	H,L;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	H,L;B	Ty3(SB),G;P	Tsig(SB);aj:P	Tbnd(SB);ak:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);al:P	Tbnd(SB);am:U	am

TEXT ·Fn10618(SB),$40-12
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),H;A	96(D),M;A	H,N;t	M,H;J	H,$65536;AK	a0;P Hp6(SB);U	ar;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	868(L),M;C	712(L),N;A(N)(H*1),Q;R(H)(M*1),G;A	G,28a;I	Q,Q;Z	a1;C	108(Q),M;q	M,H;E(H),H;B	64(D),M;g	M,H;z	aq;B	56(D),M;w$4,H;B(H)(M*1),K;B	8(H)(M*1),F;B	Ty1(SB),H;g	K,H;T	ap;A	N,24a;B(F),H;A	Q,L;A$1,G;P	H
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;A	24a,M;A$0,(H)(M*1);A	28a,G
A	l0+8(FP),L
a1:A	L,M;A(H)(M*1),M;I	M,M;Z	a2;C	8(M),N;A(N)(H*1),N;W$64,N;q	N,H;E(H),H;B	64(D),N;g	N,H;z	ao;B	56(D),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty4(SB),H;g	Q,H;T	an;B(F),G;A	M,L;P	G
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;A	28a,G
A	l0+8(FP),L
a2:C	4(L),M;A(M)(H*1),M;I	M,M;Z	a3;A	M,N;A(H)(N*1),N;W$124,N;q	N,H;E(H),H;B	64(D),N;g	N,H;z	am;B	56(D),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty4(SB),H;g	Q,H;T	al;B(F),G;A	M,L;P	G
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;A	28a,G
A	l0+8(FP),L
a3:C	12(L),M;A(M)(H*1),N;I	N,N;Z	a4;B	·_consts+568(SB),Q;q	Q,H;E(H),H;B	64(D),Q;g	Q,H;z	ak;B	56(D),Q;w$4,H;B(H)(Q*1),K;B	8(H)(Q*1),F;B	Ty5(SB),H;g	K,H;T	aj;A	M,24a;B(F),H;A	G,M;l$1,M;A	N,L;A	M,G;P	H
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;A	24a,M;B$0,(H)(M*1);A	28a,G
A	l0+8(FP),L
a4:C	32(L),M;A(M)(H*1),N;I	N,N;Z	a5;B	·_consts+568(SB),Q;q	Q,H;E(H),H;B	64(D),Q;g	Q,H;z	ai;B	56(D),Q;w$4,H;B(H)(Q*1),K;B	8(H)(Q*1),F;B	Ty5(SB),H;g	K,H;T	ah;A	M,24a;B(F),H;A	G,M;l$1,M;A	N,L;A	M,G;P	H
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;A	24a,M;A$0,(H)(M*1);A	28a,G
A	l0+8(FP),L
a5:C	36(L),M;A(M)(H*1),N;I	N,N;Z	a6;B	·_consts+568(SB),Q;q	Q,H;E(H),H;B	64(D),Q;g	Q,H;z	ag;B	56(D),Q;w$4,H;B(H)(Q*1),K;B	8(H)(Q*1),F;B	Ty5(SB),H;g	K,H;T	af;A	M,24a;B(F),H;A	G,M;l$1,M;A	N,L;A	M,G;P	H
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;A	24a,M;A$0,(H)(M*1);A	28a,G
A	l0+8(FP),L
a6:C	40(L),M;A(M)(H*1),N;I	N,N;Z	a7;B	·_consts+568(SB),Q;q	Q,H;E(H),H;B	64(D),Q;g	Q,H;z	ae;B	56(D),Q;w$4,H;B(H)(Q*1),K;B	8(H)(Q*1),F;B	Ty5(SB),H;g	K,H;T	ad;A	M,24a;B(F),H;l$1,G;A	N,L;P	H
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;A	24a,M;B$0,(H)(M*1)
A	l0+8(FP),L
a7:C	128(L),M;A(M)(H*1),N;I	N,N;Z	aa;B	·_consts+576(SB),Q;q	Q,H;E(H),H;B	64(D),Q;g	Q,H;z	ac;B	56(D),Q;w$4,H;B(H)(Q*1),K;B	8(H)(Q*1),F;B	Ty4(SB),H;g	K,H;T	ab;A	M,24a;B(F),G;A	N,L;P	G
B	m+0(FP),G
J	40(G),$0;Z	a9;a8:
d
a9:B	32(G),H;A	24a,D;B$0,(H)(D*1);B	G,D
A	l0+8(FP),L
aa:C	48(L),G;B$0,(H)(G*1);W$32,80(D)
d
ab:B	K,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	K,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:B	K,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	K,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	K,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ak:P	Tbnd(SB);al:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);am:P	Tbnd(SB);an:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ao:P	Tbnd(SB);ap:B	K,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);aq:P	Tbnd(SB);ar:U	ar

TEXT ·Fn10740(SB),$64-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),N;A	96(D),Q;A	N,K;t	Q,N;B	32(D),Q;J	N,$65536;AK	a0;P Hp6(SB);U	ao;a0:C-32(K),N;A	N,80(D);I	L,L;T	a1;B	D,H;A$1,D;U	ac;a1:A	L,N;A(N)(Q*1),N;I	N,N;T	a2;B	D,H;A$1,D;U	ac;a2:A	N,K;A(Q)(K*1),K;I	K,K;T	a3;B	D,H;A$1,D;U	ac;a3:
B	D,m+0(FP)
C	24(N),O;A(O)(Q*1),O;I	O,O;T	a4;W$88,N;A(Q)(N*1),L;C	556(L),N;A(Q)(N*1),N;W$4,N;q	Q,N;E(N),N;B	64(D),Q;g	Q,N;z	an;B	56(D),Q;w$4,N;B(Q)(N*1),K;B	8(Q)(N*1),F;B	Ty2(SB),N;g	K,N;T	am;B(F),N;A$2030,G;A$9431854,M;A$9052991,H;k$-16;P	N;k$16
B	m+0(FP),N
J	40(N),$0;T	a9;A$1,D;U	ad;a4:C	88(N),O;A(Q)(O*1),L;C	556(L),O;C	32(N),S;A(S)(Q*1),Y;A(Q)(O*1),O;J	Y,G;AM	a5;C	4(O),N;q	Q,N;E(N),N;B	64(D),Q;g	Q,N;z	al;B	56(D),Q;w$4,N;B(Q)(N*1),K;B	8(Q)(N*1),F;B	Ty2(SB),N;g	K,N;T	ak;B(F),N;A$2034,G;A$9431854,M;A$8679360,H;k$-16;P	N;k$16
B	m+0(FP),N
J	40(N),$0;T	a9;A$1,D;U	ad;a5:A	O,H;q	Q,H;E(H),H;B	64(D),M;g	M,H;z	aj;B	56(D),M;w$4,H;B(H)(M*1),Q;B	8(H)(M*1),F;B	Ty4(SB),H;g	Q,H;T	ai
A	G,l1+12(FP)
A	N,44a;A	K,40a;A	S,52a;B(F),G;k$-16;P	G;k$16
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H;A	40a,M;W$136,M;A(M)(H*1),L;C	556(L),M;A(H)(M*1),M;q	M,H;E(H),H;B	64(D),M;g	M,H;z	ah;B	56(D),M;w$4,H;B(M)(H*1),N;B	8(H)(M*1),F;B	Ty4(SB),H;g	N,H;T	ag;B(F),G;k$-16;P	G;k$16
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H;A	52a,M;A(H)(M*1),L;I	L,L;T	a6;B	D,H;X	D,D;U	ac;a6:A	44a,M;W$48,M;A	M,52a;A(M)(H*1),N;I	N,N;T	a7;B	·_consts+584(SB),N;q	N,H;E(H),H;B	64(D),N;g	N,H;z	af;B	56(D),N;w$4,H;B(N)(H*1),Q;B	8(H)(N*1),F;B	Ty1(SB),H;g	Q,H;T	ae;B(F),H;A$24,G;k$-16;P	H;k$16
B	m+0(FP),H
J	40(H),$0;T	a9;B	32(H),G;A	52a,F;A	D,(G)(F*1);U	a8;a7:A	M,F;A	N,D;B	H,G
B	m+0(FP),H
a8:
A	l1+12(FP),M
C(M)(M*2),M;C(D)(M*8),N;C	16(N),N;A	N,N;R(G)(N*1),N;C(D)(M*8),L;J	N,$1;T	ab;A	M,48a;B	H,D;B D,(f);A L,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;Z	aa;a9:X	D,D
A D,r0+16(FP)
d
aa:B	32(G),F;A	52a,L;A(F)(L*1),D;B	G,H;A	48a,M;B	F,G;A	L,F;ab:C(D)(M*8),L;C	8(L),L;A	L,L;A$1,(G)(L*1);A(G)(F*1),F;C(F)(M*8),F;C	16(F),F;A	F,F;r$1,(G)(F*1);X	D,D;ac:B	H,N;ad:W$32,80(N)
A D,r0+16(FP)
d
ae:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);aj:P	Tbnd(SB);ak:B	K,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);al:P	Tbnd(SB);am:B	K,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);an:P	Tbnd(SB);ao:U	ao

TEXT ·Fn10808(SB),$104-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),F;A	96(D),Q;A	F,K;t	Q,F;J	F,$65536;AK	a0;P Hp6(SB);U	ab;a0:
B	D,m+0(FP)
A	M,l2+16(FP)
A	N,l4+24(FP)
B	32(D),F;C-32(K),Q;A	Q,80(D);A	G,Q;A(Q)(F*1),L;W$7,L;I	M,M;A$2,M;A$2050,F;AE	F,M;A$9510924,G;X	H,H;A	H,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11241(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	a2;A	D,88a;B	32(F),N;I	D,D;Z	a1
A	l2+16(FP),H
I	H,H;Z	a6;B	·_consts+592(SB),H;A(H)(N*1),H;I	H,H;Z	a6;B	·_consts+600(SB),M;A	H,Q;u$5,Q;W(N)(M*1),Q;C-32(Q),M;U	a8;a1:
A	l4+24(FP),L
C	556(L),Q;A(Q)(N*1),Q;W$4,Q;q	Q,N;E(N),N;B	64(F),Q;g	Q,N;z	a5;B	56(F),Q;w$4,N;B(Q)(N*1),K;B	8(Q)(N*1),N;B	Ty2(SB),Q;g	K,Q;T	a4;B(N),Q;B	F,D;A$2002,G;A$9431854,M;A$8844275,H;B	N,F;k$-40;P	Q;k$40
B	m+0(FP),N
J	40(N),$0;Z	a3;a2:X	D,D
A D,r0+32(FP)
d
a3:W$32,80(N);A	88a,D
A D,r0+32(FP)
d
a4:B	K,D;B	Q,L;B	Ty3(SB),G;P	Tsig(SB);a5:P	Tbnd(SB);a6:B	·_consts+616(SB),H;C	104(D),M;A	M,92a;A(N)(H*1),Q;A	Q,76a;A$0,(N)(H*1);A(M)(N*1),H;W$8,H;B(N)(H*1),G;B	F,D;A$28089512,L;B D,(f);A L,8a;B G,16a;P ·gcasmFwdFn13312(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),G;B	·_consts+616(SB),F;A	76a,H;A	H,(G)(F*1);A	92a,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;T	a2;B	32(G),F;A	92a,L;A$0,(F)(L*1);B	G,N;U	a3;a7:y	H;W$-32,M;a8:C	8(M),Q;A	Q,Q;R(N)(Q*1),Q;I	Q,Q;Z	a9;A	M,Q;A(Q)(N*1),Q;C	20(Q),K;A(N)(K*1),K;J	K,D;Z	aa;a9:J	H,$1;T	a7;U	a6;aa:A	Q,84a;B	·_consts+608(SB),H;A(H)(N*1),Q;A	Q,80a;A$0,(N)(H*1);B	F,D;A$28089568,L;A	M,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13308(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),G;q	·_consts+608(SB),G;A	80a,F;A	F,(G);A	84a,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),F
B	32(F),N;A	88a,D;U	a6;ab:U	ab

TEXT ·Fn11058(SB),$72-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	G,H;A(H)(F*1),L;A	L,N;R(N)(F*1),N;I	N,N;AP	R9B;R	R9B,Q;Z	a1;R	DIB,K;J	N,K;Z	a0;A	L,G;U	a7;a0:A	L,G;U	a2;a1:A	L,G;a2:
B	D,m+0(FP)
B	H,56a;I	Q,Q;Z	a3;A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn11471(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;A	D,48a;B	32(G),F;B	56a,H;A(H)(F*1),L;A	L,52a;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),G;A	52a,F;W	D,F;B	56a,H;A	F,(G)(H*1);A	48a,D
A D,r0+24(FP)
d
a3:
A	M,l2+16(FP)
A	L,44a;t	G,L;A	L,F;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11472(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),G;A	44a,F;y	F
A	l2+16(FP),L
U	a5;a4:X	D,D
A D,r0+24(FP)
d
a5:n	F;A	F,H;R(H)(G*1),H;R	BL,M;J	H,M;Z	a5;B	56a,L;A	F,(G)(L*1)
A D,r0+24(FP)
d
a6:A	Q,L;a7:R	R8B,N;C	1(L),Q;J	N,$34;Z	a8;J	N,$39;T	a9;a8:A	Q,O;R(O)(F*1),O;I	O,O;AP	R12B;R	R12B,S;Z	ae;J	O,N;Z	ae;U	ab;a9:A	Q,N;R(N)(F*1),N;I	N,N;AP	R11B;R	R11B,O;Z	aa;J	N,K;T	a6;A	Q,L;A	O,Q;U	a2;aa:A	Q,L;A	O,Q;U	a2;ab:R	R11B,O;J	O,$92;T	ac;C	1(Q),O;R(O)(F*1),O;J	O,N;T	ac;A$2,L;U	ad;ac:A$1,L;ad:W	L,Q;A	Q,O;R(O)(F*1),O;I	O,O;AP	R12B;R	R12B,S;Z	ae;J	O,N;T	ab;ae:I	S,S;AP	R8B;R	R8B,N;W	N,Q;U	a9

TEXT ·Fn11093(SB),$128-20
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),F;C	16(L),H;A	H,84a;R(H)(F*1),F;AF$1,F;AB	a0;A$12,L;B D,(f);A L,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;Z	a1;C-4(D),H;A	H,H;R(H)(F*1),H;I$3,H;Z	a1;A	D,60a;B	F,96a;A	D,L;A$12,M;B	G,D;X	G,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);A	60a,D
B	m+0(FP),G
B	96a,F;U	a1;a0:A$1,L;A$12,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11470(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),H;B	F,G;B	H,F;a1:I	D,D;Z	ah;A	D,76a
A	l0+8(FP),H
C	12(H),M;A(F)(M*1),M;A	84a,N;R(F)(N*1),F;l$2,F;v$1,F;A	F,80a;I	M,M;A$64,L;CMOVLLE	L,M;A	M,72a;I	F,F;Z	a2;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;Z	a3;C-4(D),N;A	N,N;R(N)(F*1),N;I$3,N;Z	a3;A	D,56a;B	F,112a;A	D,L;A$64,M;B	G,D;X	G,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);A	56a,D
B	m+0(FP),G
B	112a,F;U	a3;a2:B	G,D;A	L,G;A$1,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11470(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),N;B	F,G;B	N,F;a3:I	D,D;Z	a4;A	D,68a;A	72a,F;I	F,F;A$64,N;CMOVLLE	N,F;A	D,L;X	M,M;A	80a,H;B	G,D;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13253(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;B	32(D),F;A	68a,H;C	56(H),M;A	80a,N;r	R8B,(F)(M*1);A	H,D
B	m+0(FP),G
a4:A	76a,L;A	L,H;A	D,(F)(H*1);A	84a,M;R(F)(M*1),F;l$2,F;I	D,D;T	a7;I	F,F;Z	a5;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;U	a6;a5:B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;T	ad;B	32(G),G;a6:
A	l0+8(FP),F
W$8,F;A$2,(G)(F*1);A$-1,D
A D,r0+16(FP)
d
a7:B	H,88a;I	F,F;Z	aa;A	72a,F;I	F,F;T	a8;X	Q,Q;U	a9;a8:A	F,N;AD$8,F;A	N,Q;w$3,Q;J	F,$65536;AH	a9;B	Q,F;AW$32,F;I	F,F;A$-1,F;AE	F,Q;a9:A	Q,64a;B	G,D;A	Q,L;B D,(f);A L,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;Z	ab;C-4(D),H;A	H,H;R(H)(F*1),H;I$3,H;Z	ab;A	64a,M;I	M,M;Z	ab;A	D,52a;B	F,104a;A	D,L;B	G,D;X	G,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);A	52a,D
B	m+0(FP),G
B	104a,F;U	ab;aa:B	G,D;A	72a,L;A$8,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11470(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),G;B	G,F
B	m+0(FP),G
ab:A	76a,H;C	4(H),M;A	D,(F)(M*1);I	D,D;T	ag;B	88a,H;A(F)(H*1),L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn11108(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;B	32(D),G;A	84a,F;R(F)(G*1),G;AF$1,G;AB	ac;A	76a,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;U	af;ac:A	76a,L;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;Z	ae;ad:X	D,D
A D,r0+16(FP)
d
ae:B	32(G),G;af:
A	l0+8(FP),F
W$8,F;A$2,(G)(F*1);A$-1,D
A D,r0+16(FP)
d
ag:
A	l0+8(FP),G
W$20,G;A	H,(F)(G*1);C	8(H),G;A	72a,L;A	L,(F)(G*1);X	D,D
A D,r0+16(FP)
d
ah:
A	l0+8(FP),G
W$8,G;A$2,(F)(G*1);A$-1,D
A D,r0+16(FP)
d

TEXT ·Fn11245(SB),$120-24
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;A	N,60a;C-16(N),Q;A	Q,80a;A	Q,80(D);C	8(L),K;A	K,92a;A(K)(F*1),O;A	O,S;A(S)(F*1),F;J	F,$2;AH	a1
A	L,l0+8(FP)
A	O,88a;B	S,104a;A	O,L;B D,(f);A L,8a;P ·gcasmFwdFn13279(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a8;B	32(G),F
A	l0+8(FP),H
W$16,H;A$775,(F)(H*1);A	92a,H;A	D,(F)(H*1);A	88a,M;W$4,M;R(M)(F*1),M;AF$6,M;AB	a0
A	l1+12(FP),G
A	D,O
B	m+0(FP),D
U	a1;a0:B	104a,M;y(F)(M*1);A(H)(F*1),D
A	l1+12(FP),G
A	D,O
B	m+0(FP),D
a1:A	O,68a;A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	68a,L
A	l1+12(FP),G
A	D,M
B	m+0(FP),D
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);E 24a,D;I	D,D;Z	a2
B	m+0(FP),G
B	32(G),F;U	a3;a2:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a8;B	32(G),F;A	60a,H;W$-8,H;A$775,(F)(H*1);A	80a,H;A	H,H;A	D,(F)(H*1);A	92a,H;A(H)(F*1),F;A	F,56a;B	G,D
A	l1+12(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	56a,L
A	l1+12(FP),G
A	D,M;A	80a,H
B	m+0(FP),D
B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),G
J	40(G),$0;T	a8;B	32(G),F;a3:
A	l3+20(FP),H
C	8(H),M;R(M)(F*1),M;J	M,$10;T	a4;A	H,M;A(F)(M*1),H;W$8,H;a4:C	9(H),M;R(M)(F*1),M;I	M,M;Z	a5;A	H,M;A(F)(M*1),M;n(F)(M*1);a5:A	H,72a;A	D,M;A(F)(M*1),L;A	L,N;A(F)(N*1),F;J	F,$2;AH	a7;B	M,104a;A	L,84a;B	N,96a;A	D,76a;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn13279(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a8;B	32(G),F;A	76a,H;W$8,H;A$775,(F)(H*1);B	104a,H;A	D,(F)(H*1);A	84a,M;W$4,M;R(M)(F*1),M;AF$6,M;AB	a6;A	D,L;U	a7;a6:B	96a,M;y(F)(M*1);A(H)(F*1),D;A	D,L;a7:A	L,64a;B	G,D
A	l2+16(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	64a,L
A	l2+16(FP),G
A	D,M;A	72a,H
B	m+0(FP),D
B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),G
J	40(G),$0;Z	a9;a8:
d
a9:A	60a,D;A	D,80(G)
d

TEXT ·Fn11297(SB),$64-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AS	AL,(D);I	M,M;AV	a0;X	D,D;U	aa;a0:B	32(D),F;A	L,M;A(F)(M*1),M;C	40(M),N;A	G,Q;u$5,G;W(F)(N*1),G;C	8(G),N;A(N)(F*1),K;I	K,K;AK	a1;X	D,D;U	aa;a1:W$36,M;C(K)(K*8),O;u$2,O;W(F)(M*1),O;C	20(O),M;A(M)(F*1),O;J	O,Q;Z	a2;X	D,D;U	aa;a2:C	20(G),Q;A(Q)(F*1),Q;I	Q,Q;Z	a3;X	D,D;U	aa;a3:B	F,48a;A	N,44a;A	K,36a;A	M,40a;W$12,G;A(G)(F*1),G;A	G,28a;C	4(L),G;A(G)(F*1),G;W$68,G;A(G)(F*1),G;A	G,32a;t	G,H;A	H,D;A$28,L;A D,(f);A L,4a;P ·gcasmH25(SB);E 8a,D;A	28a,G;J	D,G;Z	a4;X	D,D;U	aa;a4:A	36a,G;Al$28,G,G;A	32a,F;C(G)(F*1),L;C	24(L),L;A	L,L;B	48a,H;R(H)(L*1),L;C-22(L),M;J	M,$51;AG	a6;J	M,$13;AG	a5;J	M,$8;z	a8;J	M,$10;AK	a8;U	a9;a5:J	L,$60;Z	a8;J	L,$73;Z	a8;U	a9;a6:J	M,$129;AG	a7;C-129(L),M;J	M,$4;z	a8;J	L,$151;Z	a8;U	a9;a7:J	L,$160;Z	a8;J	L,$166;T	a9;a8:C(G)(F*1),L;C	12(L),L;A	L,L;A$0,(H)(L*1);C(G)(F*1),G;C	27(G),G;A	G,G;r$0,(H)(G*1);A	40a,G;A$-1,(H)(G*1);A	44a,G;A$-1,(H)(G*1);A$1,D;U	aa;a9:X	D,D;aa:
A D,r0+24(FP)
d

TEXT ·Fn11530(SB),$96-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);B	·_consts+472(SB),Q;A(Q)(F*1),Q;W$32,Q;A(Q)(F*1),Q;I	Q,Q;Z	a0;W$12,Q;A(Q)(F*1),Q;I	Q,Q;Z	a0;W$4,Q;A(F)(Q*1),Q;I	Q,Q;AK	a0;X	G,G;U	af;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	H,60a;C	8(L),Q;A	Q,76a;R(F)(Q*1),K;J	K,$6;Z	a5;J	K,$2;AM	a3;J	K,$1;T	a2;A$8524527,L;A	M,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11522(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ab;I	D,D;T	a1;B	F,D;A	60a,H;X	G,G;U	af;a1:B	32(F),G;B	F,D
A	l0+8(FP),L
A	60a,H;A	76a,Q;B	G,F
A	l1+12(FP),G
a2:A$4,(F)(Q*1);A	L,M;B$0,(F)(M*1);U	ad;a3:J	K,$3;Z	a4;X	G,G;U	af;a4:A$4,(F)(Q*1);A	L,M;B$1,(F)(M*1);U	ad;a5:A	N,68a;C-8(H),G;A	G,64a;A	L,H;B	H,80a;A(H)(F*1),L;A	L,72a;A	N,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13703(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ab;J	D,$4;T	a6;A	64a,G;U	a7;a6:J	D,$5;T	ae;A$5,D;A	68a,G;a7:B	32(F),H;A	76a,M;A	D,(H)(M*1);A	G,G;AA(H)(G*1),X0;B	80a,G;AA	X0,(H)(G*1);A	72a,L;C	4(L),G;A(G)(H*1),G;AF$6,G;AB	a8;B	F,D
A	l1+12(FP),G
A	l0+8(FP),L
B	H,F;A	60a,H;U	ad;a8:A	L,M;A(M)(H*1),N;C-1(N),Q;A	Q,(H)(M*1);J	N,$1;Z	a9;B	F,D
A	l1+12(FP),G
A	l0+8(FP),L
B	H,F;A	60a,H;U	ad;a9:AF$7,G;AB	aa;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;B	G,D
A	l1+12(FP),G
A	l0+8(FP),L
A	60a,H;U	ad;aa:B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;Z	ac;ab:X	D,D
A D,r0+24(FP)
d
ac:B	32(G),F;B	G,D
A	l1+12(FP),G
A	l0+8(FP),L
A	60a,H;ad:A	G,G;A	L,(F)(G*1);A$1,G;U	af;ae:B	F,D;A	60a,H;X	G,G;af:A	H,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn11672(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,Q;t	N,H;J	H,$65536;AK	a0;P Hp6(SB);U	ar;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	32(D),H;C-32(Q),N;A	N,80(D);A	L,N;j(H)(N*1),N;AF$7,N;AB	a1;C	8(L),N;A(N)(H*1),H;I	H,H;Z	a8;A	N,52a;C	12(L),H;X	F,F;U	ao;a1:j	N,H;J	H,$3;T	a2;B	64(D),H;E	G,N;g	H,N;z	am;B	56(D),H;w$4,N;B(N)(H*1),Q;B	8(N)(H*1),F;B	Ty5(SB),H;g	Q,H;T	al;B(F),H;W$16,L;A	M,G;P	H
B	m+0(FP),H
J	40(H),$0;T	a7;B	H,D;U	a8;a2:v$8,N;R	R8B,Q;I	Q,Q;Z	a8;A	N,Q;l$3,N;J	H,$1024;AH	a3
A	L,l0+8(FP)
A	Q,52a;A	N,32a;C	20(L),H;X	F,F;U	ac;a3:X	F,F;a4:C(L)(F*4),H;C	8(H),H;U	a6;a5:C-1(H),N;A	40a,H;W$4,H
A	l1+12(FP),G
A	l2+16(FP),M
a6:B	64(D),Q;E	G,K;g	Q,K;z	aa;B	56(D),Q;w$4,K;B(K)(Q*1),O;B	8(K)(Q*1),F;B	Ty5(SB),L;g	O,L;T	a9;A	N,24a;A	H,40a;B(F),N;A	H,L;A	M,G;P	N
B	m+0(FP),D
J	40(D),$0;T	a7;A	24a,H;J	H,$1;T	a5;U	a8;a7:
d
a8:W$32,80(D)
d
a9:B	O,D;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:A	48a,K;W$16,K
A	l1+12(FP),G
A	l0+8(FP),L
A	l2+16(FP),M
A	32a,N;A	52a,Q;A	H,F;A	K,H;ac:B	64(D),K;E	G,O;g	K,O;z	ak;B	56(D),K;B	O,S;w$4,O;B(O)(K*1),Y;B	8(O)(K*1),K;B	Ty5(SB),c;g	Y,c;T	aj;B	S,64a;B	O,56a;A	F,28a;A	H,48a;B(K),N;C-12(H),L;A	M,G;B	K,F;P	N
B	m+0(FP),D
J	40(D),$0;T	a7;B	64(D),H;B	64a,M;g	H,M;z	ai;B	56(D),H;B	56a,N;B(N)(H*1),Q;B	8(N)(H*1),F;B	Ty5(SB),L;g	Q,L;T	ah;B(F),H;A	48a,L;W$-8,L
A	l2+16(FP),G
P	H
B	m+0(FP),D
J	40(D),$0;T	a7;B	64(D),H;B	64a,M;g	H,M;z	ag;B	56(D),H;B	56a,N;B(N)(H*1),Q;B	8(N)(H*1),F;B	Ty5(SB),L;g	Q,L;T	af;B(F),H;A	48a,L;W$-4,L
A	l2+16(FP),G
P	H
B	m+0(FP),D
J	40(D),$0;T	a7;B	64(D),H;B	64a,M;g	H,M;z	ae;B	56(D),H;B	56a,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty5(SB),L;g	N,L;T	ad;B(F),H;A	48a,L
A	l2+16(FP),G
P	H
B	m+0(FP),D
J	40(D),$0;T	a7;A	28a,H;W$4,H;A	52a,M;l$252,M;J	M,H;T	ab;A	32a,M;I	M,M;Z	a8
A	l1+12(FP),G
A	l0+8(FP),L
A	l2+16(FP),M
A	32a,N;A	H,F;U	a4;ad:B	N,D;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:B	Q,D;B	Ty3(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	Q,D;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	Y,D;B	c,L;B	Ty3(SB),G;P	Tsig(SB);ak:P	Tbnd(SB);al:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);am:P	Tbnd(SB);an:A	44a,H;W$4,H
A	l1+12(FP),G
A	M,F
A	l2+16(FP),M
ao:B	64(D),Q;E	G,K;g	Q,K;z	aq;B	56(D),Q;w$4,K;B(K)(Q*1),O;B	8(K)(Q*1),Q;B	Ty5(SB),L;g	O,L;T	ap;A	F,36a;A	H,44a;B(Q),N;A	H,L;A	M,G;B	Q,F;P	N
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;A	36a,M;n	M;A	52a,N;A(N)(H*1),H;J	H,M;AM	an;U	a8;ap:B	O,D;B	Ty3(SB),G;P	Tsig(SB);aq:P	Tbnd(SB);ar:U	ar

TEXT ·Fn11720(SB),$96-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),M;A	96(D),N;A	M,G;t	N,M;J	M,$65536;AK	a0;P Hp6(SB);U	ae;a0:
B	D,m+0(FP)
A	G,76a;B	32(D),N;C-16(G),M;A	M,80(D);C-4(G),Q;A$0,(N)(Q*1);A	M,K;B$0,(N)(K*1);C	28(L),O;A(O)(N*1),O;J	O,$2;AB	a8;I	O,O;Z	a4;C	56(L),O;R(N)(O*1),O;W$48,L;J	O,$6;T	a1;A	L,H;A(H)(N*1),H;A	H,(N)(Q*1);U	a3;a1:J	O,$4;T	a2;A$0,(N)(Q*1);A	L,F;B(F)(N*1),F;B	F,(N)(K*1);U	a5;a2:A	Q,72a;B	K,80a;A	L,68a;W$-4,G;A$1,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11533(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ab;I	D,D;Z	a7;B	32(F),N;A	72a,M;A(M)(N*1),H;B	F,D;A	76a,G;B	80a,K;a3:I	H,H;Z	a4;C	16(H),M;A(N)(M*1),M;I	M,M;Z	a6;B	·_consts+632(SB),Q;q	Q,N;E(N),N;B	64(D),Q;g	Q,N;z	ad;B	56(D),Q;w$4,N;B(Q)(N*1),K;B	8(Q)(N*1),F;B	Ty1(SB),L;g	K,L;T	ac;B(F),N;C	20(H),L;A	M,G;k$-32;P	N;k$32
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),G;q	·_consts+16(SB),G;J(G),$0;T	aa;U	a6;a4:B(N)(K*1),F;a5:q	·_consts+624(SB),N;A	F,(N);a6:B D,(f);P ·gcasmFwdFn11995(SB)
B	m+0(FP),G
J	40(G),$0;T	ab;B	G,D;U	aa;a7:B	F,D;A$9,G;A$1,F;A$28,L;A	68a,H;U	a9;a8:X	L,L;A$1,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	ab;A$1,G;X	F,F;X	L,L;X	H,H;a9:X	M,M;A	H,N;A	L,H;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	ab;B	F,D;aa:A	76a,G;A	G,80(D)
d
ab:
d
ac:B	K,D;B	Ty3(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:U	ae

TEXT ·Fn11758(SB),$72-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;C-16(H),M;A	M,60a;A	M,80(D);A	G,N;C	8(G),Q;R(Q)(F*1),K;A(N)(F*1),N;J	K,$6;T	a0;A	G,M;A	60a,G;U	a3;a0:A	M,K;A	N,(F)(K*1);A(Q)(F*1),Q;C-8(H),O;A	Q,(F)(O*1);C	4(G),S;A(S)(F*1),S;C-12(H),Y;A	S,(F)(Y*1);I$65280,Q;Z	a1;A	N,N;n(F)(N*1);R(O)(F*1),Q;a1:R	R9B,N;J	N,$6;T	a2;A(K)(F*1),N;A	M,G;U	a3;a2:A	M,L;A$1,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11532(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ab;I	D,D;Z	a9;B	32(F),H;A	60a,G
A	l0+8(FP),L
B	H,F;A	D,N;A	G,M
B	m+0(FP),D
A	52a,H;a3:A	M,56a;C	4(N),Q;R(Q)(F*1),Q;AF$5,Q;AB	a4;B	·_consts+640(SB),Q;A	N,K;A(K)(F*1),K;A(F)(Q*1),Q;C-1(K),O;v$2,O;J	Q,O;z	a4;B	·_consts+208(SB),Q;A(Q)(F*1),Q;W	K,Q;A	Q,Q;A(Q)(F*1),Q;I	Q,Q;T	a7;a4:A	N,L;B D,(f);A L,8a;P ·gcasmFwdFn12028(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ab;B	32(G),F;I	D,D;T	a5;B	G,D;A	60a,G
A	l0+8(FP),L
A	52a,H;A	56a,M;A$2,N;U	a8;a5:C	16(D),H;A(H)(F*1),H;AF$3,H;AH	a6;B	G,D;A	60a,G
A	l0+8(FP),L
A	52a,H;A	56a,M;A$2,N;U	a8;a6:I$3,H;A$3,H;A$2,M;AE	M,H;B	G,D;A	60a,G
A	l0+8(FP),L
A	56a,M;A	H,N;A	52a,H;U	a8;a7:C	16(Q),N;A(F)(N*1),N;l$11,N;J	N,$8;A$2,N;A$3,Q;Ad	Q,N;a8:C	8(L),Q;A	N,(F)(Q*1);J	M,G;T	ad;U	aa;a9:B	F,D;A$1,L;A$4,G;A	60a,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11508(SB)
B	m+0(FP),D
J	40(D),$0;T	ab;A	60a,M;aa:A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;Z	ac;ab:
d
ac:B	G,D;A	52a,H;ad:A	H,80(D)
d

TEXT ·Fn11826(SB),$112-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),M;A	M,80(D);C	8(G),N;A(N)(F*1),Q;I	Q,Q;T	a0;X	O,O;U	ae;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	H,76a;A	M,92a;A	N,100a;C	12(G),Q;X	G,G;X	K,K;U	a2;a1:A	88a,Q;W$4,Q;B	F,D;B	K,F;A	O,G;A	H,K;a2:A	Q,88a;A	K,84a;A	G,96a;A	Q,H;A(F)(H*1),H;W$8,H;A(H)(F*1),G;A	G,80a;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11825(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	af;I	D,D;Z	ad;A	96a,N;A	N,Q;l$7,N;B	32(F),K;I$7,D;A$0,O;AE	N,O;I	O,O;T	ab;A	Q,N;AD	D,Q;A	Q,O;l$96,Q;J	Q,$96;T	a3
A	l0+8(FP),L
I	L,L;Z	a7;J	L,$1;Z	a6;J	L,$3;Z	a4;U	a5;a3:
A	l0+8(FP),L
I	L,L;Z	a4;J	L,$3;T	a5;a4:I$7168,N;Z	a5;J	D,$1024;AB	a8;a5:I	N,D;T	aa;A	84a,H;n	H;A	100a,M;A(M)(K*1),N;J	N,H;AM	a1;U	a9;a6:A$9000927,D;U	ac;a7:A$8392823,D;U	ac;a8:A$9024745,D;U	ac;a9:B	F,D;A	76a,H;U	ae;aa:B	·_consts+648(SB),N;A	80a,Q;C(N)(Q*4),N;A	N,N;A(N)(K*1),N;A	92a,H;A	H,Q;A	N,(K)(Q*1);B	·_consts+656(SB),N;A(K)(N*1),L;B	F,D;X	G,G;A$9024666,M;B D,(f);A L,8a;B G,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	af;B	F,D;A	76a,H;X	O,O;U	ae;ab:A$9024745,D;ac:B	·_consts+656(SB),H;A(K)(H*1),L;A	D,G;X	M,M;B	F,D;B D,(f);A L,8a;A G,12a;B M,16a;P ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	af;B	F,D;A	76a,H;X	O,O;U	ae;ad:B	F,D;A	76a,H;X	O,O;ae:A	H,80(D);A	O,D
A D,r0+16(FP)
d
af:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn1200(SB),$72-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	28(L),Q;A(Q)(F*1),Q;J	Q,$1;T	a1;B	·_consts+72(SB),Q;C	56(L),K;R(K)(F*1),K;C	48(L),N;A(Q)(F*1),Q;J	K,$8;T	a3;A	N,K;A(K)(F*1),K;I	Q,Q;Z	a5;C	16(K),O;A(O)(F*1),O;J	O,Q;Z	a5;C	16(Q),S;R(F)(S*1),S;AF$0,S;AB	a9;C	312(O),S;A(S)(F*1),S;I	S,S;Z	a0;W$328,O;A(O)(F*1),O;y	S;U	ac;a0:X	S,S;U	aa;a1:A$1,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;A$1,L;X	G,G;A	G,M;A	G,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a2
d
a2:
d
a3:I	Q,Q;T	a4;A$9,L;A$1,G;X	M,M;A$18,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a2
d
a4:W$4,Q;A(F)(Q*1),M;W$20,M;A$3,L;A$1,G;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a2
d
a5:C-496(K),D;A	D,D;A(D)(F*1),L;C	32(L),H;A(H)(F*1),H;J	H,$4;T	a8;W$24,L;A(F)(L*1),L;I	L,L;Z	a7;C	16(L),H;A(H)(F*1),H;C(L)(H*1),L;C	20(L),L;A	L,L;r$0,(F)(L*1);A(F)(D*1),D;W$24,D;A(F)(D*1),D;A	G,L;A	D,(F)(L*1);C	4(D),L;R(F)(L*1),L;AF$6,L;AB	a6;C	8(G),D;A$6,(F)(D*1)
d
a6:A	D,D;n(F)(D*1);C	8(G),D;A$262,(F)(D*1)
d
a7:C	8(G),D;A$6,(F)(D*1);B	·_consts+80(SB),D;A(D)(F*1),D;A	G,G;A	D,(F)(G*1)
d
a8:C	8(G),D;A$1,(F)(D*1)
d
a9:W$8,O;A(F)(O*1),O;J	O,Q;AP	R12B;R	R12B,S;Z	aa;I	O,O;T	a9;aa:I	S,S;Z	a3;U	a5;ab:W$4,O;y	S;ac:A	O,Y;A(F)(Y*1),Y;J	Y,Q;AP	R13B;R	R13B,Y;Z	ad;I	S,S;T	ab;A	Y,S;U	aa;ad:A	Y,S;U	aa

TEXT ·Fn1209(SB),$72-12
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),F;A	96(D),H;A	F,M;t	H,F;J	F,$65536;AV	a2
B	D,m+0(FP)
A	M,52a;B	32(D),F;C-16(M),H;A	H,80(D);C-56(L),H;A	H,H;A(H)(F*1),N;I	N,N;Z	a4;C-52(L),N;C-4(M),Q;C-28(L),K;A	N,O;A(O)(F*1),O;J	M,$4;A	K,S;AE	Q,K;A	K,K;A	O,(F)(K*1);I	O,O;Z	a0;C	8(O),K;U	a1;a0:X	K,K;a1:
A	L,l0+8(FP)
A	N,40a;I	K,K;Z	a6;B	H,56a;A	Q,36a;A	S,48a;U	ac;a2:P Hp6(SB);a3:AR	D,D;U	a3;a4:B D,(f);A L,8a;P ·gcasmFwdFn13600(SB)
B	m+0(FP),G
J	40(G),$0;T	a5;A	52a,D;A	D,80(G)
d
a5:
d
a6:A(F)(H*1),L;B D,(f);A L,8a;P ·gcasmFwdFn24741(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;A	40a,L;B D,(f);A L,8a;P ·gcasmFwdFn13518(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),G
A	l0+8(FP),L
C-24(L),F;A	F,H;A(H)(G*1),M;I	M,M;Z	a4;B	H,56a;C-12(L),M;A	M,M;A(M)(G*1),M;I	M,M;Z	a8;A	F,44a;A	M,N;A(N)(G*1),Q;C-1(Q),K;A	K,(G)(N*1);J	Q,$1;Z	a7;C	4(M),N;A(N)(G*1),G;I$-1008,G;T	a8;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;A	44a,F;U	a8;a7:A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;A	44a,F;a8:A	F,L;B D,(f);A L,8a;P ·gcasmFwdFn11603(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),G
A	l0+8(FP),L
C-8(L),F;A	F,F;A(F)(G*1),F;I	F,F;Z	aa;A	F,H;A(H)(G*1),M;C-1(M),N;A	N,(G)(H*1);J	M,$1;Z	a9;C	4(F),H;A(H)(G*1),H;I$-1008,H;T	aa;A	F,L;B D,(f);A L,8a;P ·gcasmFwdFn13207(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),G
A	l0+8(FP),L
U	aa;a9:A	F,L;B D,(f);A L,8a;P ·gcasmFwdFn13596(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),G
A	l0+8(FP),L
aa:C-8(L),F;A$0,(G)(F*1);C-16(L),F;B$0,(G)(F*1);B	56a,F;B$0,(G)(F*1);U	a4;ab:A	Q,K;A	G,Q;ac:A	K,K;A(F)(K*1),K;C	5(K),O;R(F)(O*1),O;AF$1,O;AB	ad;J	M,$4;U	ae;ad:C-504(K),L;X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn1136(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),F;A	52a,H;J	H,$4
A	l0+8(FP),L
B	56a,H;A	52a,M;A	40a,N;A	36a,Q;A	48a,S;ae:Z	af;A	Q,G;U	ag;af:A	Q,G;A	S,Q;ag:A	Q,Q;A(F)(Q*1),K;I	K,K;T	ah;X	Q,Q;U	aj;ah:A	K,K;A(F)(K*1),K;A	K,(F)(Q*1);I	K,K;Z	ai;C	8(K),Q;U	aj;ai:X	Q,Q;aj:I	Q,Q;T	ab;U	a6

TEXT ·Fn12284(SB),$72-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,60a;C-16(F),N;B	32(D),Q;A	N,80(D);U	a1;a0:A	G,K;A(Q)(K*1),G;W$8,G;a1:C	8(G),K;R(K)(Q*1),K;J	K,$4;Z	a8;J	K,$6;Z	a4;J	K,$10;Z	a0
A	L,l0+8(FP)
A	N,56a;A	M,H;A	N,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn12083(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),H;J	D,$4;T	a2;A	56a,M;A	M,M;B(M)(H*1),M;B	F,D;A	60a,F
A	l0+8(FP),L
B	H,Q;U	a9;a2:J	D,$6;T	a3;A	56a,M;A	M,M;A(M)(H*1),H;B	F,D
A	l0+8(FP),L
U	ae;a3:B	F,D;A	60a,F;X	M,M;U	ac;a4:A	G,H;A(Q)(H*1),H;C	20(H),M;q	Q,M;AC(M),M;J	M,$57;AG	ae;C	16(H),N;A(N)(Q*1),N;J	M,$47;AG	a5;J	M,$45;T	ae;C	21(H),M;R(M)(Q*1),M;W$-58,M;R	DIB,M;J	M,$246;AH	ae;a5:C	20(H),M;A	M,M;R(M)(Q*1),K;J	K,$45;AP	R11B;R	R11B,O;C(O)(H*1),S;C	20(S),S;A	S,S;q	Q,S;AC(S),S;J	N,$1;SETHI	R13B;R	R13B,Y;g	S,$48;AP	R15B;R	R15B,c;I	Y,c;T	a7;A	N,Y;t	O,N;J	N,$19;AG	a6;J	K,$45;A$1,N;A$2,K;Ad	K,N;C-8(F),K;q$-48,S;A	K,K;B	S,(Q)(K*1);J	Y,N;Z	ag;A	O,N;NOTL	O;W	Y,O;C(N)(H*1),N;C	21(N),N;U	al;a6:X	G,G;U	af;a7:X	G,G;U	af;a8:A	G,H;B(H)(Q*1),M;a9:C-8(F),H;B	M,(Q)(H*1);aa:C	8(L),H;R(H)(Q*1),H;AF$2,H;AB	ab;C	20(L),H;A(Q)(H*1),H;g	M,H;AB	ab;C	16(L),H;B	M,G;u$4,M;W(Q)(H*1),M;C	8(M),H;R(H)(Q*1),H;I	H,H;T	ac;B	G,M;ab:B	M,G;B D,(f);A L,8a;B G,16a;P ·gcasmFwdFn13305(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ad;A	D,M;B	F,D;A	60a,F;ac:A	F,80(D);A	M,D
A D,r0+24(FP)
d
ad:X	D,D
A D,r0+24(FP)
d
ae:A	H,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13290(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;A	D,M;B	F,D;A	60a,F;U	ac;af:I	G,G;Z	ae;C-8(F),H;B(H)(Q*1),M;U	aa;ag:R(M)(Q*1),M;J	M,$45;T	ai;AQ-1(S),M;AZ	M,M;AK	ah;X	G,G;U	af;ah:NEGQ	S;B	S,(Q)(K*1);U	aj;ai:AZ	S,S;AK	aj;X	G,G;U	af;aj:A$1,G;U	af;ak:y	O;n	N;al:A	N,Y;R(Y)(Q*1),Y;W$-48,Y;R	R13B,c;J	c,$9;AM	am;q	S,S;AQ(S)(S*4),S;A	Y,Y;R	R13B,Y;q	Y,S;B	S,(Q)(K*1);J	O,$1;T	ak;U	ag;am:X	G,G;U	af

TEXT ·Fn1237(SB),$120-20
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);A	L,Q;A(Q)(F*1),Q;B	·_consts+88(SB),K;W	Q,K;A(K)(F*1),K;I	K,K;Z	a0;X	G,G;U	aa;a0:B	·_consts+96(SB),K;W	Q,K;A(F)(K*1),K;B	·_consts+104(SB),O;W	Q,O;A(O)(F*1),O;J	O,K;AM	a1;X	G,G;U	aa;a1:
B	D,m+0(FP)
A	H,76a;A	N,96a;A	Q,92a;B	·_consts+112(SB),H;W	Q,H;A(F)(H*1),L;A	L,84a;A	K,G;X	M,M;B D,(f);A L,8a;B G,16a;A M,24a;P ·gcasmFwdFn11225(SB);E 32a,D
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),F;A	84a,H;W$120,H;B	·_consts+96(SB),N;A	92a,Q;W	Q,N;A(F)(N*1),N;B(F)(H*1),H;g	H,N;Z	a2;A	76a,H;X	G,G;U	aa;a2:B	·_consts+112(SB),H;W	Q,H;A(F)(H*1),L;A	96a,G;A$8,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11211(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;J	D,$8;AK	a3;B	F,D;A	76a,H;X	G,G;U	aa;a3:B	32(F),G;A	96a,H;A	H,H;A(H)(G*1),H;A	76a,M;C-4(M),N;A	N,N;A	H,(G)(N*1);C-12(M),H;A	H,H;A(H)(G*1),H;C-8(M),N;A	N,N;A	H,(G)(N*1);C-4(M),H;A	H,100a;A(H)(G*1),L;A	L,80a;W$28,L;l$-8,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a6;A	D,88a;B	32(G),F;A	D,H;B	H,104a;B$94489280513,N;B	N,(F)(H*1);C	16(D),H;A	80a,N;A	N,(F)(H*1);C	8(D),H;B$0,(F)(H*1);B	·_consts+112(SB),H;A	92a,N;W	N,H;A(F)(H*1),L;C	20(D),H;A	100a,N;A(N)(F*1),M;B	G,D;A	H,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11211(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),G;A	100a,H;A(H)(G*1),M;J	D,M;AB	a8;A	88a,L;C	4(L),N;R(G)(N*1),N;AF$6,N;AB	a4;X	D,D;U	a9;a4:B	104a,N;A(N)(G*1),Q;C-1(Q),K;A	K,(G)(N*1);J	Q,$1;Z	a5;X	D,D;U	a9;a5:B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;Z	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:B	32(G),F;A	100a,L;A(L)(F*1),M;X	D,D;B	F,L;B	G,F;B	L,G;U	a9;a8:A	88a,D;C(M)(D*1),L;C	20(L),L;A	L,L;r$0,(G)(L*1);a9:B	·_consts+96(SB),L;A	92a,H;W	H,L;A	76a,H;C-8(H),N;W(G)(N*1),M;W(G)(L*1),M;W$8,M;A	M,(G)(L*1);A	D,G;B	F,D;aa:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn12415(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	4(G),N;A(N)(F*1),N;C(N)(L*1),Q;C	8(Q),Q;A	Q,Q;R(Q)(F*1),K;W	L,N;J	K,$4;T	a1;C	12(G),H;A(H)(F*1),H;C(H)(L*1),M;C(H)(L*1),L;C	8(L),L;A	L,L;A	M,H;A	N,M;B(M)(F*1),N;A$4,(F)(L*1);B	N,(F)(H*1);B(M)(F*1),L;AQ	1(L),H;g	L,H;AJ	a0;A$5,(F)(Q*1);B$4890909195324358656,H;a0:B	H,(F)(M*1);C	28(G),D
A D,r0+16(FP)
d
a1:
B	D,m+0(FP)
A	L,K;B	K,64a;A	G,(F)(K*1);R(Q)(F*1),O;I	O,O;Z	a3;J	O,$10;T	a4;A	N,N;A(N)(F*1),N;C	24(N),Q;A(F)(Q*1),Q;I	Q,Q;T	a2;W$8,N;U	a4;a2:C	12(G),Q;A(Q)(F*1),F;W	L,F;A	G,M;A	L,H;A	N,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13169(SB)
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),G;U	a8;a3:
A	L,l0+8(FP)
A	G,l1+12(FP)
A	N,52a;B	Q,56a;B D,(f);A L,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),F;B	56a,G;A$1,(F)(G*1)
A	l1+12(FP),G
A	l0+8(FP),L
B	64a,K;A	52a,N;a4:A	N,H;A(F)(H*1),H;C	4(N),M;A(M)(F*1),M;W$12,G;A(F)(G*1),G;C(G)(L*1),Q;C	8(N),O;A(O)(F*1),O;C(G)(L*1),S;C	8(S),S;A	S,S;A	O,(F)(S*1);C(L)(G*1),G;C	4(G),G;A	G,G;A	M,(F)(G*1);A	Q,G;A	H,(F)(G*1);I$65280,O;Z	a5;A	H,G;n(F)(G*1);a5:A	N,L;B D,(f);A L,8a;P ·gcasmFwdFn13702(SB)
B	m+0(FP),G
J	40(G),$0;Z	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:B	32(G),G;a8:B	64a,F;A(G)(F*1),D;W$28,D
A D,r0+16(FP)
d

TEXT ·Fn12417(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	4(G),N;A(N)(F*1),N;C(N)(L*1),Q;C	8(Q),Q;A	Q,Q;R(Q)(F*1),K;W	L,N;J	K,$4;T	a1;C	12(G),H;A(H)(F*1),H;C(H)(L*1),M;C(H)(L*1),L;C	8(L),L;A	L,L;A	M,H;A	N,M;B(M)(F*1),N;A$4,(F)(L*1);B	N,(F)(H*1);B(M)(F*1),L;AQ-1(L),H;g	L,H;AG	a0;A$5,(F)(Q*1);B$-4332462841530417152,H;a0:B	H,(F)(M*1);C	28(G),D
A D,r0+16(FP)
d
a1:
B	D,m+0(FP)
A	L,K;B	K,64a;A	G,(F)(K*1);R(Q)(F*1),O;I	O,O;Z	a3;J	O,$10;T	a4;A	N,N;A(N)(F*1),N;C	24(N),Q;A(F)(Q*1),Q;I	Q,Q;T	a2;W$8,N;U	a4;a2:C	12(G),Q;A(Q)(F*1),F;W	L,F;A	G,M;A	L,H;A	N,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13169(SB)
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),G;U	a8;a3:
A	L,l0+8(FP)
A	G,l1+12(FP)
A	N,52a;B	Q,56a;B D,(f);A L,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),F;B	56a,G;A$1,(F)(G*1)
A	l1+12(FP),G
A	l0+8(FP),L
B	64a,K;A	52a,N;a4:A	N,H;A(F)(H*1),H;C	4(N),M;A(M)(F*1),M;W$12,G;A(F)(G*1),G;C(G)(L*1),Q;C	8(N),O;A(O)(F*1),O;C(G)(L*1),S;C	8(S),S;A	S,S;A	O,(F)(S*1);C(L)(G*1),G;C	4(G),G;A	G,G;A	M,(F)(G*1);A	Q,G;A	H,(F)(G*1);I$65280,O;Z	a5;A	H,G;n(F)(G*1);a5:A	N,L;B D,(f);A L,8a;P ·gcasmFwdFn13704(SB)
B	m+0(FP),G
J	40(G),$0;Z	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:B	32(G),G;a8:B	64a,F;A(G)(F*1),D;W$28,D
A D,r0+16(FP)
d

TEXT ·Fn12851(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),N;A	96(D),Q;A	N,K;t	Q,N;J	N,$65536;AK	a0;P Hp6(SB);U	ad;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
B	32(D),N;C-32(K),Q;A	Q,80(D);A	L,Q;B	Q,88a;A	G,(N)(Q*1);C	8(G),K;C	4(G),O;A(O)(N*1),O;C(O)(L*1),S;C	8(S),S;A	S,S;R(S)(N*1),S;A(K)(N*1),K;W	L,O;J	S,$8;Z	a3;I	S,S;Z	a1;J	S,$10;T	a2;A	O,S;A(S)(N*1),S;C	16(S),Y;R(Y)(N*1),Y;J	Y,$8;T	a2;C	8(S),O;U	a3;a1:A	K,72a;A	O,84a;B D,(f);A L,8a;P ·gcasmFwdFn12084(SB)
B	m+0(FP),D
J	40(D),$0;T	a8
A	l1+12(FP),G
A	l0+8(FP),L
A	72a,K;A	84a,O;a2:A	G,M;A	L,H;A	O,L;A	K,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn12307(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),G;U	aa;a3:A	O,O;A(O)(N*1),O;A	K,K;C	40(L),S;A(S)(N*1),H;C	16(G),S;C	20(O),Y;A(Y)(N*1),Y;W$36,Y;q	N,Y;E(Y),Y;B	64(D),c;A(K)(N*1),K;W(N)(S*1),H;g	c,Y;z	ac;B	56(D),N;w$4,Y;B(N)(Y*1),S;B	8(N)(Y*1),F;B	Ty6(SB),N;g	S,N;T	ab;A	O,80a;A	K,68a;A	H,76a;B(F),N;A	O,L;A	K,G;A$2,M;k$-32;P	N;k$32
B	m+0(FP),N
J	40(N),$0;T	a8;I	D,D;Z	a7;B	32(N),F;C	8(D),Q;R(Q)(F*1),Q;J	Q,$15;Z	a5;A	76a,Q;W$8,Q;A(Q)(F*1),Q;I	Q,Q;T	a4;A	D,L;X	G,G
A	l1+12(FP),M
A	l0+8(FP),H
B	N,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn12419(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),G;U	aa;a4:C	28(Q),K;A(K)(F*1),F;I$33554431,F;A$0,G;AE	Q,G;A	D,L
A	l1+12(FP),M
A	l0+8(FP),H
B	N,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn12419(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),G;U	aa;a5:
A	l1+12(FP),G
C	27(G),L;R(L)(F*1),L;I	L,L;T	a6;B	F,G;B	N,F;U	aa;a6:W$12,G;A(G)(F*1),G
A	l0+8(FP),L
C(G)(L*1),G;C	8(G),G;A	G,G;A$1,(F)(G*1);B	F,G;B	N,F;U	aa;a7:B	N,D;A	80a,L;A	68a,G;A	76a,M
A	l1+12(FP),H
A	l0+8(FP),N
B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn12845(SB)
B	m+0(FP),F
J	40(F),$0;Z	a9;a8:X	D,D
A D,r0+16(FP)
d
a9:B	32(F),G;aa:B	88a,L;A(G)(L*1),D;W$32,80(F);W$28,D
A D,r0+16(FP)
d
ab:B	S,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:U	ad

TEXT ·Fn12919(SB),$72-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	L,H;A	G,(F)(H*1);C	8(L),M;A(M)(F*1),M;C	204(M),N;R(N)(F*1),F;AF$1,F;AB	a0;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn12917(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a2
A D,r0+16(FP)
d
a0:
A	L,l0+8(FP)
A	G,l1+12(FP)
B	H,56a;A	M,52a;C	56(M),L;B D,(f);A L,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;A	52a,L;W$72,L;B D,(f);A L,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F
A	l0+8(FP),H
C	12(H),N;A(N)(F*1),N;W$5,N;R(N)(F*1),N;AF$4,N;AH	a1
A	l1+12(FP),G
C	4(G),L;A(F)(L*1),L;A	L,M;A(M)(F*1),M;C	4(L),N;A(F)(N*1),N;W$8,L;A(L)(F*1),L;A	52a,Q;C	64(Q),K;A	L,(F)(K*1);C	60(Q),K;A	N,(F)(K*1);C	56(Q),N;A	M,(F)(N*1);I$65280,L;Z	a6;U	a4;a1:A$8,L;A$8990232,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),F
J	40(F),$0;Z	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:B	32(F),G
A	l1+12(FP),F
C	4(F),L;A(G)(L*1),L;A	L,H;A(H)(G*1),H;C	4(L),M;A(G)(M*1),M;W$8,L;A(L)(G*1),L;A	52a,N;C	64(N),Q;A	L,(G)(Q*1);C	60(N),Q;A	M,(G)(Q*1);C	56(N),M;A	H,(G)(M*1);I$65280,L;Z	a5;A	N,Q;A	H,M
A	l0+8(FP),H
B	G,D;A	F,G;B	D,F;a4:A	M,L;n(F)(L*1);U	a6;a5:
A	l0+8(FP),H
A	N,Q;B	G,D;A	F,G;B	D,F;a6:C	80(Q),L;A$4,(F)(L*1);C	112(Q),L;B(F)(L*1),M;INCQ	M;C	72(Q),N;B	M,(F)(N*1);B	M,(F)(L*1);C	27(G),L;R(L)(F*1),L;I	L,L;Z	a7;C	12(G),L;A(F)(L*1),L;C(H)(L*1),M;C	104(Q),N;A	M,(F)(N*1);C(H)(L*1),L;C	8(L),L;A	L,L;A$1,(F)(L*1);U	a8;a7:C	104(Q),L;A$0,(F)(L*1);a8:B	56a,L;A	G,(F)(L*1);A$1,D
A D,r0+16(FP)
d

TEXT ·Fn12980(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	4(G),H;C	8(G),N;A(N)(F*1),N;C(N)(L*1),Q;C	8(Q),Q;A	Q,Q;C	16(G),K;A	K,60a;A(K)(F*1),O;A(H)(F*1),H;A	H,52a;W	L,N;R(Q)(F*1),S;AF$0,O;AB	a2;A	N,56a;B	Q,64a;I	S,S;T	a0;A$1,(F)(Q*1);U	a1;a0:J	S,$10;T	a1;A	N,Q;A(Q)(F*1),Q;n(F)(Q*1);U	a5;a1:B D,(f);P ·gcasmFwdFn11437(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a6;B	32(G),F;A	D,H;B$111669149698,Q;B	Q,(F)(H*1);C	24(D),H;A$0,(F)(H*1);B	64a,H;A(H)(F*1),Q;A$778,(F)(H*1);A	56a,N;A	N,H;B(F)(H*1),K;A	D,(F)(H*1);C	16(D),H;A	Q,(F)(H*1);C	8(D),H;B	K,(F)(H*1);B	G,D
A	l0+8(FP),L
A	52a,H;A	60a,K;U	a5;a2:I	S,S;T	a3;AF$1,O;AH	a4;A	L,H;B	H,64a;A	G,(F)(H*1);B D,(f);A L,8a;P ·gcasmFwdFn12086(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),F;B	·_consts+16(SB),H;A(F)(H*1),H;I	H,H;T	a8;B	·_consts+664(SB),H;R(H)(F*1),S
A	l1+12(FP),G
A	l0+8(FP),L
A	52a,H;A	60a,K;A$28089048,N;a3:R	R12B,Q;J	Q,$10;T	a4;A	N,Q;A(F)(Q*1),N;W$8,N;a4:C	9(N),Q;R(Q)(F*1),Q;I	Q,Q;Z	a5;A	N,Q;A(F)(Q*1),Q;n(F)(Q*1);a5:A(F)(K*1),G;W	H,L;l$-4,G;A	N,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11815(SB)
B	m+0(FP),F
J	40(F),$0;Z	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:
A	l1+12(FP),D
W$28,D
A D,r0+16(FP)
d
a8:B	64a,G;A(G)(F*1),D
A D,r0+16(FP)
d

TEXT ·Fn13012(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	L,H;B	H,64a;A	G,(F)(H*1);C	4(G),N;A(N)(F*1),N;C	8(G),Q;A(Q)(F*1),Q;C	8(Q),K;R(K)(F*1),K;W	L,N;J	K,$7;T	a0;A	Q,H;A(H)(F*1),F;A	N,G;A	L,M;A	F,L;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13005(SB);E 24a,D
B	m+0(FP),L
J	40(L),$0;T	a8;B	32(L),F;U	a1;a0:A	N,G;A	L,M;A	Q,L;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13006(SB)
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F;B	D,L;X	D,D;a1:B	·_consts+16(SB),H;A(F)(H*1),H;I	H,H;T	ac
A	l1+12(FP),H
C	27(H),M;R(M)(F*1),M;J	M,$18;Z	a5;J	M,$34;T	a4;I	D,D;Z	a3;B	·_consts+672(SB),M;A(F)(M*1),N;C-1(N),Q;A	Q,(F)(M*1);W$36,H;A(F)(H*1),H;J	N,$1;T	a2;A	H,56a;B	·_consts+672(SB),G;A$65536,(F)(G*1);B	120(L),G;B	128(L),D;B	712(G),G;k$-32;P	G;k$32
B	m+0(FP),D
B	32(D),F;B	D,L;A	56a,H;a2:q	·_consts+680(SB),F;R(F),F;J	F,$1;T	aa;U	a7;a3:C	56(H),D
A D,r0+16(FP)
d
a4:C	12(H),G;A(G)(F*1),G
A	l0+8(FP),L
C(L)(G*1),G;C	8(G),G;A	G,G;C	28(H),L;I	D,D;A$2,H;A$3,M;AE	M,H;A	H,(F)(G*1);A	L,D
A D,r0+16(FP)
d
a5:I	D,D;T	ab;B	·_consts+672(SB),M;A(F)(M*1),N;C-1(N),Q;A	Q,(F)(M*1);W$36,H;A(F)(H*1),H;J	N,$1;T	a6;A	H,60a;B	·_consts+672(SB),G;A$65536,(F)(G*1);B	120(L),G;B	128(L),D;B	712(G),G;k$-32;P	G;k$32
B	m+0(FP),D
B	32(D),F;B	D,L;A	60a,H;a6:q	·_consts+680(SB),F;R(F),F;J	F,$1;T	aa;a7:B	L,D
A	l0+8(FP),L
A	H,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn12112(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;Z	a9;a8:X	D,D
A D,r0+16(FP)
d
a9:A	D,H;aa:A	H,D
A D,r0+16(FP)
d
ab:C	56(H),D
A D,r0+16(FP)
d
ac:B	64a,G;A(F)(G*1),D
A D,r0+16(FP)
d

TEXT ·Fn13089(SB),$64-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	4(G),H;C	25(G),M;R(M)(F*1),N;A(H)(F*1),Q;I$6,N;Z	a2;J	N,$2;T	a0;C(Q)(L*1),N;U	a5;a0:C(Q)(L*1),N;C	8(N),N;A	N,N;R(F)(N*1),N;W	L,Q;J	N,$10;Z	a1;A	Q,N;U	a5;a1:A	Q,N;A(F)(N*1),Q;W$8,Q;A	Q,N;U	a5;a2:C(Q)(L*1),N;C	8(N),N;A	N,N;R(F)(N*1),N;C(Q)(L*1),K;I	N,N;Z	a4;J	N,$10;T	a3;A	K,N;A(F)(N*1),K;W$8,K;A	K,N;U	a5;a3:A	K,N;U	a5;a4:A	H,52a;A	M,48a;A	L,G;A	Q,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn12090(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),L
A	52a,H;A	48a,M;A$28089048,N;a5:C	8(N),Q;R(Q)(F*1),Q;J	Q,$7;T	a6;A	N,N;A(F)(N*1),N;W$24,N;A(F)(N*1),N;I	N,N;AP	R8B;R	R8B,N;U	a7;a6:X	N,N;a7:R(F)(M*1),M;I$6,M;Z	a8;A(F)(H*1),H;C(L)(H*1),M;C	9(M),M;A	M,M;R(F)(M*1),M;W	L,H;I	M,M;Z	a8;A	H,H;A(F)(H*1),M;A(M)(F*1),Q;C-1(Q),K;A	K,(F)(M*1);J	Q,$1;T	a8;A	N,44a;A(F)(H*1),L;B D,(f);A L,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),L
A	44a,N;a8:I	N,N;T	ab;B	·_consts+672(SB),H;A(F)(H*1),M;C-1(M),N;A	N,(F)(H*1);C	36(G),H;A(F)(H*1),G;J	M,$1;T	a9;A	G,40a;B	·_consts+672(SB),G;A$65536,(F)(G*1);B	120(D),G;B	128(D),F;B	712(G),G;B	D,L;B	F,D;k$-24;P	G;k$24
B	m+0(FP),D
B	32(D),F;A	40a,G
A	l0+8(FP),L
a9:q	·_consts+680(SB),F;R(F),F;J	F,$1;T	aa;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn12112(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ac;A	D,G;aa:A	G,D
A D,r0+16(FP)
d
ab:C	56(G),D
A D,r0+16(FP)
d
ac:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn13090(SB),$64-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	4(G),H;C	25(G),M;R(M)(F*1),N;A(H)(F*1),Q;I$6,N;Z	a2;J	N,$2;T	a0;C(Q)(L*1),N;U	a5;a0:C(Q)(L*1),N;C	8(N),N;A	N,N;R(F)(N*1),N;W	L,Q;J	N,$10;Z	a1;A	Q,N;U	a5;a1:A	Q,N;A(F)(N*1),Q;W$8,Q;A	Q,N;U	a5;a2:C(Q)(L*1),N;C	8(N),N;A	N,N;R(F)(N*1),N;C(Q)(L*1),K;I	N,N;Z	a4;J	N,$10;T	a3;A	K,N;A(F)(N*1),K;W$8,K;A	K,N;U	a5;a3:A	K,N;U	a5;a4:A	H,52a;A	M,48a;A	L,G;A	Q,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn12090(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),L
A	52a,H;A	48a,M;A$28089048,N;a5:C	8(N),Q;R(Q)(F*1),Q;J	Q,$7;T	a6;A	N,N;A(F)(N*1),N;W$24,N;A(F)(N*1),N;I	N,N;AP	R8B;R	R8B,N;U	a7;a6:X	N,N;a7:R(F)(M*1),M;I$6,M;Z	a8;A(F)(H*1),H;C(L)(H*1),M;C	9(M),M;A	M,M;R(F)(M*1),M;W	L,H;I	M,M;Z	a8;A	H,H;A(F)(H*1),M;A(M)(F*1),Q;C-1(Q),K;A	K,(F)(M*1);J	Q,$1;T	a8;A	N,44a;A(F)(H*1),L;B D,(f);A L,8a;P ·gcasmFwdFn13802(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),L
A	44a,N;a8:I	N,N;Z	ab;B	·_consts+672(SB),H;A(F)(H*1),M;C-1(M),N;A	N,(F)(H*1);C	36(G),H;A(F)(H*1),G;J	M,$1;T	a9;A	G,40a;B	·_consts+672(SB),G;A$65536,(F)(G*1);B	120(D),G;B	128(D),F;B	712(G),G;B	D,L;B	F,D;k$-24;P	G;k$24
B	m+0(FP),D
B	32(D),F;A	40a,G
A	l0+8(FP),L
a9:q	·_consts+680(SB),F;R(F),F;J	F,$1;T	aa;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn12112(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ac;A	D,G;aa:A	G,D
A D,r0+16(FP)
d
ab:C	56(G),D
A D,r0+16(FP)
d
ac:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn13356(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;t	H,F;B	32(D),H;J	F,$65536;AV	a8;C-32(N),F;A	F,80(D);J	G,L;Z	a7;C	16(L),F;A(F)(H*1),F;AF$3,F;AB	a1;C	16(G),F;R(F)(H*1),F;AF$0,F;AB	al;C	312(L),F;A(F)(H*1),F;I	F,F;Z	a0;W$328,L;A(L)(H*1),L;y	F;U	ao;a0:X	L,L;U	am;a1:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
C	8(L),N;A(N)(H*1),N;I	N,N;Z	a5;AF$17,F;AH	a3;A	N,L;X	G,G;A$1152,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn12027(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	a2;B	32(F),H;B	F,D
A	l1+12(FP),G
A	l0+8(FP),L
U	a5;a2:
A	l1+12(FP),G
A	D,N;B	F,D;a3:A	N,L;B D,(f);A L,8a;A G,12a;P ·Fn13356(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;Z	a4;A$1,D;U	aa;a4:B	32(F),H;B	F,D
A	l1+12(FP),G
A	l0+8(FP),L
a5:C	312(L),F;A(H)(F*1),N;I	N,N;Z	ab;A	F,76a;C	18(L),N;R(N)(H*1),N;AF$2,N;AB	a6;X	M,M;X	N,N;U	aj;a6:A$4,M;X	N,N;U	ad;a7:B	D,F;A$1,D;U	aa;a8:P Hp6(SB);a9:AR	D,D;U	a9;aa:W$32,80(F)
A D,r0+16(FP)
d
ab:B	D,F;X	D,D;U	aa;ac:A	64a,M;W$8,M;B	F,D;A	N,L;A	Q,N;ad:A	M,64a;A	N,72a;C	328(L),F;A(H)(F*1),F;C(F)(M*1),N;C(M)(F*1),F;C-4(F),F;A	F,F;A(F)(H*1),L;A	N,F;A(F)(H*1),G;A$1152,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn12027(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ah;B	32(F),H;I	D,D;T	ae
A	l0+8(FP),N
U	af;ae:
A	l0+8(FP),N
J	D,N;Z	af;A	D,L
A	l1+12(FP),G
B	F,D;B D,(f);A L,8a;A G,12a;P ·Fn13356(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	ag;B	32(F),H
A	l0+8(FP),N
af:A	72a,Q;n	Q;A	76a,K;A(H)(K*1),O;J	O,Q;AM	ac;B	F,D;U	ab;ag:A$1,D;U	aa;ah:X	D,D
A D,r0+16(FP)
d
ai:A	68a,Q;W$4,Q;B	F,D
A	l1+12(FP),G
A	l0+8(FP),L
A	M,N;A	Q,M;aj:A	M,68a;A	N,60a;C	328(L),F;A(H)(F*1),F;W	M,F;A	F,F;A(H)(F*1),L;B D,(f);A L,8a;A G,12a;P ·Fn13356(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	aa;B	32(F),H;A	60a,M;n	M;A	76a,N;A(N)(H*1),Q;J	Q,M;AM	ai;U	aa;ak:A	F,L;al:C	8(L),F;A(F)(H*1),F;J	G,F;AP	BL;R	BL,L;Z	am;I	F,F;T	ak;am:B	D,F;A	L,D;U	aa;an:W$4,L;y	F;ao:A	L,M;A(M)(H*1),M;J	M,G;AP	DIB;R	DIB,M;Z	ap;I	F,F;T	an;A	M,L;U	am;ap:A	M,L;U	am

TEXT ·Fn13388(SB),$104-24
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;C-16(N),Q;A	Q,80(D);C	8(M),Q;A(Q)(F*1),Q;I$33554431,Q;Z	ac
B	D,m+0(FP)
A	L,l0+8(FP)
A	H,l3+20(FP)
A	N,56a;C	4(M),H;B(F)(H*1),H;C-8(N),M;B	H,(F)(M*1);C-8(N),L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11832(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a9;A	D,76a;B	32(F),H;C	16(D),N
A	l0+8(FP),L
A	L,Q;B	Q,80a;A(Q)(H*1),K;A(N)(H*1),M;A	M,72a;I	K,K;Z	a0;C	16(K),N;A(H)(N*1),N;C(N)(M*1),O;C	4(L),S;A(H)(S*1),S;J	S,O;AM	a2;U	a1;a0:A	M,O;a1:A	O,68a;B	F,D;A	O,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13743(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H;B	80a,F;A(F)(H*1),K;C	16(K),Q;A(H)(Q*1),N;A	76a,D
B	m+0(FP),F
A	l0+8(FP),L
A	72a,M;B	80a,Q;A	68a,O;a2:I	M,M;Z	a3;A	O,60a;B	H,88a;C(K)(N*1),L;C	20(L),L;C	20(D),G;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	76a,D
B	m+0(FP),F
A	l0+8(FP),L
B	88a,H;B	80a,Q;A	60a,O;a3:A(H)(Q*1),N;W$16,N;A	O,(H)(N*1);C	4(D),N;A(H)(N*1),N;AF$6,N;AH	a5;A	D,K;A(H)(K*1),O;C-1(O),S;A	S,(H)(K*1);J	O,$1;T	a5;AF$7,N;AB	a4;A	D,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;B	D,F
A	l0+8(FP),L
B	80a,Q;U	a5;a4:A	D,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H;B	D,F
A	l0+8(FP),L
B	80a,Q;a5:
A	l3+20(FP),N
I	N,N;Z	a6;B	F,D;A	56a,N;U	ac;a6:A(H)(Q*1),N;I	N,N;T	a7;A$1,K;U	a8;a7:C	16(N),K;A(H)(K*1),K;n	K;C	4(L),O;A(H)(O*1),O;J	O,K;AM	ab;a8:A	K,64a;B	F,D;A	K,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13743(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;Z	aa;a9:
d
aa:B	32(F),H;B	80a,D;A(D)(H*1),N;B	D,Q;A	64a,K;ab:C(N)(K*1),D;C	19(D),D;A	D,D;r$32,(H)(D*1);A(H)(Q*1),D;W$16,D;A	K,(H)(D*1);B	F,D;A	56a,N;ac:A	N,80(D)
d

TEXT ·Fn13390(SB),$80-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),Q;A	Q,68a;C-16(Q),K;A	K,80(D);C-4(Q),K;A	N,(F)(K*1);C-8(Q),N;A	H,(F)(N*1);B	·_consts+688(SB),H;C-8(Q),N;A	N,(F)(H*1);A	80(D),G;A	G,64a;C-16(G),F;A	F,80(D);C-4(G),F;C-8(G),M;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13764(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),H;J	D,$-1;T	a0;A	64a,G;A$-1,D;U	a4;a0:
A	l2+16(FP),N
J	N,$3;AB	a3;B	·_consts+704(SB),G;A	N,(H)(G*1);B	·_consts+712(SB),G;A$1,(H)(G*1);B	·_consts+720(SB),G
A	l0+8(FP),L
A	L,(H)(G*1);I	L,L;T	a1;X	G,G;U	a2;a1:C	20(L),G;A(G)(H*1),G;C	4(G),L;R(H)(L*1),L;AF$6,L;AH	a2;A	G,L;n(H)(L*1);a2:B	·_consts+728(SB),L;A	G,(H)(L*1);B	·_consts+736(SB),G;A$0,(H)(G*1);B	·_consts+744(SB),G;B$0,(H)(G*1);B	·_consts+752(SB),G;A$4,(H)(G*1);B	·_consts+760(SB),G;A$0,(H)(G*1);A	64a,G;C-4(G),L;A(L)(H*1),L;B	·_consts+768(SB),M;A	L,(H)(M*1);B	·_consts+776(SB),M;A	L,(H)(M*1);C-8(G),M;A(M)(H*1),M;B	·_consts+784(SB),N;W	M,L;A	L,(H)(N*1);X	D,D;U	a4;a3:B	F,D;A$2,L;A$8970961,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13870(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),H;A	64a,G;B	D,F;A$-1,D;a4:A	G,80(F);J	D,$-1;T	a5;A$-1,D;U	a8;a5:q	·_consts+696(SB),H
A	l1+12(FP),G
r	CL,(H);B	F,D;B D,(f);P ·gcasmFwdFn13391(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a6;A	D,60a;B	G,D;B D,(f);P ·gcasmFwdFn13399(SB);A	60a,G;I	G,G;A$0,D;A$-1,G;AE	G,D
B	m+0(FP),G
J	40(G),$0;Z	a7;a6:X	D,D
A D,r0+32(FP)
d
a7:B	G,F;a8:A	68a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn14099(SB),$96-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;C-8208(H),M;A	M,80(D);A	L,N;R(F)(N*1),N;J	N,$47;Z	a8;I	N,N;T	a0;B	·_consts+280(SB),G;A$44,(F)(G*1);A$-1,G;U	aa;a0:
A	L,l0+8(FP)
A	M,80a;B	·_consts+792(SB),N;C-4096(H),Q;A	Q,68a;A(N)(F*1),F;J	H,$4096;T	a1;A	F,L;B D,(f);A L,8a;P ·gcasmFwdFn37993(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;T	a3;B	·_consts+280(SB),N;A$48,(F)(N*1);B	G,D;X	G,G;U	a4;a1:A	F,76a;A	F,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;C	1(D),G;J	G,$4096;z	a2
B	m+0(FP),D
B	32(D),F;B	·_consts+280(SB),N;A$68,(F)(N*1);X	G,G;U	a4;a2:
B	m+0(FP),D
A	68a,L;A	76a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37991(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;B	F,G;B	H,F;a3:A	D,G
B	m+0(FP),D
a4:I	G,G;Z	a6;A	64a,L;C-8204(L),N
A	l0+8(FP),Q
A	Q,(F)(N*1);A	80a,H;A	H,N;A	68a,Q;A	Q,(F)(N*1);W$-8192,L;A	L,84a;A$4096,G;A$8609615,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37958(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a7;J	D,$4096;AB	a5;B	F,D;A	84a,L;U	a8;a5:B	32(F),G;q	·_consts+280(SB),G;A$37,(G);B	F,D;a6:A	64a,H;A$-1,G;U	aa;a7:X	D,D
A D,r0+16(FP)
d
a8:A	L,72a;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),L
B	120(L),G;B	128(L),F;B	312(G),G;A	64a,H;W$-4096,H;A	D,M;B	F,D;B	G,F;A	72a,G;k$-32;P	F;k$32
B	m+0(FP),G
B	32(G),F;I	D,D;Z	a9;B	·_consts+280(SB),L;A	D,(F)(L*1);B	G,D;A	64a,H;A$-1,G;U	aa;a9:
A	l1+12(FP),L
C	64(L),H;B$0,(F)(H*1);C	88(L),H;B$0,(F)(H*1);C	80(L),H;B$0,(F)(H*1);C	72(L),H;B$0,(F)(H*1);C	56(L),H;B$0,(F)(H*1);C	48(L),H;B$0,(F)(H*1);C	40(L),H;B$0,(F)(H*1);C	32(L),H;B$0,(F)(H*1);B	·_consts+800(SB),H;A	64a,M;C(H)(M*1),H;C-8208(H),H;A	H,H;A(H)(F*1),H;C	4(L),N;A	H,(F)(N*1);A	L,N;A	H,(F)(N*1);B	·_consts+808(SB),H;C(H)(M*1),H;C-8208(H),H;A	H,H;B(H)(F*1),H;C	8(L),N;B	H,(F)(N*1);B	·_consts+816(SB),H;C(H)(M*1),H;C-8208(H),H;A	H,H;B(H)(F*1),H;C	16(L),N;B	H,(F)(N*1);B	·_consts+824(SB),H;C(H)(M*1),H;C-8208(H),H;A	H,H;B(H)(F*1),H;C	24(L),N;B	H,(F)(N*1);W$68,L;A$255,(F)(L*1);B	G,D;A	M,H;X	G,G;aa:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn14137(SB),$64-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	H,48a;C-112(H),F;B	32(D),O;A	F,80(D);I	G,G;Z	a4;J	G,$1;Z	a2;J	G,$2;Z	a0;B	·_consts+280(SB),G;A$28,(O)(G*1);U	a6;a0:
A	M,l2+16(FP)
A	F,52a;B	120(D),N;B	128(D),Q;B	224(N),N;A$1,G;A	L,M;A	F,H;B	D,L;B	Q,D;P	N
B	m+0(FP),F
B	32(F),N;I	D,D;T	a1
A	l2+16(FP),G
C	68(G),L;A$0,(N)(L*1);A	48a,L;C-16(L),H;B(H)(N*1),H;C	64(G),M;A	H,(N)(M*1);C-24(L),H;B(H)(N*1),H;C	60(G),M;A	H,(N)(M*1);C-32(L),H;B(H)(N*1),H;C	56(G),M;A	H,(N)(M*1);C-40(L),H;B(H)(N*1),H;C	48(G),M;B	H,(N)(M*1);C-48(L),H;B(H)(N*1),H;C	40(G),M;B	H,(N)(M*1);C-56(L),H;B(H)(N*1),H;C	32(G),M;B	H,(N)(M*1);C-64(L),H;B(H)(N*1),H;C	24(G),M;B	H,(N)(M*1);C-72(L),H;B(H)(N*1),H;C	20(G),M;A	H,(N)(M*1);C-80(L),H;B(H)(N*1),H;C	16(G),M;A	H,(N)(M*1);C-88(L),H;B(H)(N*1),H;C	12(G),M;A	H,(N)(M*1);C-96(L),H;B(H)(N*1),H;C	8(G),M;A	H,(N)(M*1);C-104(L),H;B(H)(N*1),H;C	4(G),M;A	H,(N)(M*1);A	52a,H;A	H,H;B(H)(N*1),H;A	G,G;A	H,(N)(G*1);X	D,D;U	a7;a1:B	·_consts+280(SB),G;A	D,(N)(G*1);B	F,D;A	48a,H;U	a6;a2:C	4(M),F;A(F)(O*1),H;C	8(M),F;A(F)(O*1),N;C	20(M),F;A(F)(O*1),Q;B	120(D),F;B	128(D),O;B	216(F),F;A$1,G;A	L,M;X	K,K;B	D,L;B	O,D;P	F;I	D,D;T	a3
B	m+0(FP),F
A	48a,L;X	D,D;U	a7;a3:
B	m+0(FP),G
B	32(G),F;q	·_consts+280(SB),F;A	D,(F);B	G,D;A	48a,H;U	a6;a4:B	120(D),F;B	128(D),H;B	208(F),F;A$1,G;A	L,M;B	D,L;B	H,D;P	F;I	D,D;T	a5
B	m+0(FP),F
A	48a,L;X	D,D;U	a7;a5:
B	m+0(FP),G
B	32(G),F;q	·_consts+280(SB),F;A	D,(F);B	G,D;A	48a,H;a6:B	D,F;A	H,L;A$-1,D;a7:A	L,80(F)
A D,r0+24(FP)
d

TEXT ·Fn1425(SB),$88-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	48(L),H;A(H)(F*1),H;W$-16,H;A	H,H;A(H)(F*1),H;W$52,H;A(H)(F*1),H;W$21,H;R(H)(F*1),H;J	H,$1;Z	ab;C	80(L),H;A(H)(F*1),H;C-16(H),N;A	N,N;A(N)(F*1),N;I	N,N;Z	a9
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,N;A(N)(F*1),L;C	4(L),N;A(F)(N*1),N;J	N,$2;T	a0;W$-12,H;A	H,H;A(H)(F*1),H;I	H,H;Z	a0;W$24,H;R(H)(F*1),H;J	H,$2;Z	a6;a0:C	8(L),H;A(H)(F*1),L;A	L,60a;I	L,L;T	a1;X	H,H;U	a2;a1:B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;A$0,H;AI	D,H;B	G,D
A	l1+12(FP),G
A	60a,L;a2:J	H,$2;AB	a4;I	H,H;T	a3;B	·_consts+80(SB),D;A(F)(D*1),D;U	a5;a3:A	L,L;R(F)(L*1),L;B	·_consts+120(SB),H;C(H)(L*4),L;A	L,L;A(F)(L*1),D;U	a5;a4:A	H,68a;A	H,L;A$1,G;A$24,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11465(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a7;A	D,64a;B	32(F),H;B	H,72a;C	16(D),N;A	68a,M;A	M,(H)(N*1);C	8(D),N;B$0,(H)(N*1);A	D,N;B$94489280513,Q;B	Q,(H)(N*1);C	20(D),L;B	F,D;A	60a,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	64a,D;A	68a,F;C(F)(D*1),F;C	20(F),F;A	F,F;B	72a,H;r$0,(H)(F*1)
A	l1+12(FP),G
B	H,F;a5:A	G,L;A	D,(F)(L*1);W$4,D;R(D)(F*1),D;I$64,D;A$262,D;A$6,L;AE	L,D;U	aa;a6:X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn1589(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;Z	a8;a7:
d
a8:B	32(F),G
A	l1+12(FP),F
A	F,L;A	D,(G)(L*1);W$4,D;R(D)(G*1),D;W$8,F;I$64,D;A$262,D;A$6,L;AE	L,D;A	D,(G)(F*1)
d
a9:A$1,D;aa:W$8,G;A	D,(F)(G*1)
d
ab:C	96(L),D;B(F)(D*1),D;A	G,L;B	D,(F)(L*1);C	8(G),D;A$4,(F)(D*1)
d

TEXT ·Fn14256(SB),$96-8
V
B m+0(FP),D
B	32(D),F;B	·_consts+832(SB),H;B	·_consts+840(SB),M;A(F)(M*1),M;A(F)(H*1),H;J	M,$500;T	a0;A	H,G;A(G)(F*1),L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	G,80a;B	·_consts+832(SB),F;A(G)(F*1),G;A	G,68a;C	16(G),F;A	G,L;A	F,G;A$7984,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);B	·_consts+840(SB),G;B	80a,F;A(F)(G*1),M;y	M;A	M,(F)(G*1)
B	m+0(FP),D
A	68a,H;a0:u$4,M;C	16(M),G;J	G,$1;A$1,F;CMOVLLS	F,G;A	H,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn38025(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;I	D,D;Z	a3;A	D,64a;B	·_consts+832(SB),G;A	D,(H)(G*1);B	·_consts+840(SB),G;A(H)(G*1),M;A	M,60a;n	M;A	M,(H)(G*1);B	·_consts+848(SB),G;B	·_consts+856(SB),M;A(M)(H*1),L;A	L,76a;n	L;A(G)(H*1),G;A	G,56a;J	L,$1;A$1,G;CMOVLLS	G,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;Z	a2;A	76a,M;I	M,M;Z	a1;A	D,72a;B	F,80a;A	D,L;B	G,D;A	56a,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	72a,D;B	80a,F;A	76a,M;a1:C(M)(D*1),G;A	G,G;r$0,(F)(G*1);A	60a,G;u$4,G;A	64a,L;C(G)(L*1),H;C(G)(L*1),M;C	8(M),M;A	M,M;B$0,(F)(M*1);B	·_consts+872(SB),M;A(M)(F*1),M;C(G)(L*1),G;C	4(G),G;A	G,G;A	M,(F)(G*1);A	H,G;A	D,(F)(G*1)
d
a2:B	·_consts+864(SB),N;A(F)(N*1),H;B	G,D;A$9722571,L;A$24,G;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;P Hp6(SB);U	a6;a3:B	·_consts+864(SB),N;A(H)(N*1),H;B	F,D;A$9722571,L;A$24,G;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37951(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;P Hp6(SB);U	a5;a4:
d
a5:U	a5;a6:U	a6

TEXT ·Fn14287(SB),$88-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;A	H,64a;C-64(H),N;A	N,80(D);C-4(H),Q;C	4(M),K;A	K,(F)(Q*1);A	M,Q;A(Q)(F*1),Q;J	G,$8;T	a0;B	·_consts+880(SB),K;A(K)(F*1),K;I	K,K;T	a3;a0:A	N,H;A	Q,(F)(H*1);A	N,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn14043(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;a1:A	64a,G;A	G,80(F)
A D,r0+24(FP)
d
a2:X	D,D
A D,r0+24(FP)
d
a3:C	4(K),O;A(F)(O*1),O;J	O,L;Z	a4;A	K,K;A(K)(F*1),K;I	K,K;T	a3;U	a0;a4:C	8(Q),N;B(N)(F*1),N;g	N,$120;AG	a5;C	16(Q),K;B(K)(F*1),K;q	K,N;g	N,$120;SETGT	R8B;R	R8B,N;U	a6;a5:X	N,N;a6:
A	L,l0+8(FP)
A	Q,68a;A	Q,K;j(F)(K*1),O;J	O,$1;Z	a8;I	O,O;AP	DL;R	DL,G;AD	N,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn14285(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;I	D,D;T	a7;B	·_consts+280(SB),G;A$29,(H)(G*1);U	ac;a7:A	64a,M;C-16(M),N;A	68a,Q;A	Q,(H)(N*1);W$-16,M;B	F,D
A	l0+8(FP),L
A$8,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn14043(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;U	a1;a8:B	K,72a;A	N,60a;C-32(H),N;A	Q,(F)(N*1);C-32(H),M;A$8,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn14043(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;I	D,D;T	a1;B	F,D
A	l0+8(FP),L
X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn14285(SB);E 16a,D;I	D,D;T	a9
B	m+0(FP),D
B	32(D),F;U	ab;a9:
B	m+0(FP),D
A	l0+8(FP),L
A	60a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn14286(SB);E 16a,D;I	D,D;Z	aa
B	m+0(FP),F
X	D,D;U	a1;aa:
B	m+0(FP),D
B	32(D),F;ab:B	72a,H;AU$2,(F)(H*1);A	64a,M;C-48(M),H;A	68a,N;A	N,(F)(H*1);W$-48,M
A	l0+8(FP),L
A$8,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn14043(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),G;q	·_consts+280(SB),G;A$29,(G);ac:A$-1,D;U	a1

TEXT ·Fn14380(SB),$64-12
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),G;A	L,F;B	F,48a;A(F)(G*1),H;C-3(H),M;J	M,$2;AG	a2;J	H,$3;T	a1;C	4(L),H;A(G)(H*1),H;I	H,H;Z	a0;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	48a,F
A	l0+8(FP),L
a0:C	8(L),H;A(G)(H*1),M;C	12(L),N;A(G)(N*1),Q;J	Q,M;Z	aa;A	H,44a;A	N,40a;U	ab;a1:J	H,$5;T	a8;C	4(L),H;A(G)(H*1),H;I	H,H;T	a9;U	a8;a2:J	H,$6;T	a5;C	4(L),H;A(G)(H*1),H;I	H,H;Z	a3;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	48a,F
A	l0+8(FP),L
a3:C	8(L),H;A(G)(H*1),H;I	H,H;Z	a4;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	48a,F
A	l0+8(FP),L
a4:C	12(L),H;A(G)(H*1),H;I	H,H;T	a9;U	a8;a5:J	H,$7;T	a6;C	4(L),H;A(G)(H*1),H;I	H,H;Z	a7;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	48a,F
A	l0+8(FP),L
U	a7;a6:J	H,$9;T	a8;C	4(L),H;A(G)(H*1),H;I	H,H;Z	a7;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	48a,F
A	l0+8(FP),L
a7:C	8(L),H;A(G)(H*1),H;I	H,H;T	a9;a8:C	48(L),D;B$0,(G)(D*1);C	40(L),D;B$0,(G)(D*1);C	32(L),D;B$0,(G)(D*1);C	24(L),D;B$0,(G)(D*1);C	16(L),D;B$0,(G)(D*1);C	8(L),D;B$0,(G)(D*1);B$0,(G)(F*1)
d
a9:A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;B	48a,F
A	l0+8(FP),L
U	a8;aa:I	M,M;Z	a8;A	M,H;U	a9;ab:A	M,36a;A	M,Q;A(G)(Q*1),Q;I	Q,Q;Z	ac;A	Q,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	48a,F
A	l0+8(FP),L
A	44a,H;A	36a,M;A	40a,N;ac:C	4(M),Q;A	Q,Q;A(G)(Q*1),Q;I	Q,Q;Z	ad;A	Q,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	48a,F
A	l0+8(FP),L
A	44a,H;A	36a,M;A	40a,N;ad:W$8,M;A(G)(N*1),Q;J	Q,M;T	ab;A(G)(H*1),M;U	aa

TEXT ·Fn14538(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	8(M),Q;C	4(M),K;A(K)(F*1),O;A(Q)(F*1),S;I	O,O;Z	a0;C	8(O),Y;A	S,(F)(Y*1);a0:I	S,S;Z	a1;C	4(S),Y;A	O,(F)(Y*1);a1:A	M,O;A(O)(F*1),Y;I	Y,Y;Z	a3;C	12(Y),c;A(c)(F*1),H;J	H,M;T	a2;A	S,(F)(c*1);a2:C	16(Y),S;A(S)(F*1),Y;J	Y,M;T	a3;A(K)(F*1),Y;A	Y,(F)(S*1);a3:A$0,(F)(Q*1);B$0,(F)(O*1);I	M,M;T	a4;X	F,F;U	a6;a4:C	44(M),Q;A(Q)(F*1),F;J	F,$5;T	a5;A$1,F;U	a6;a5:J	F,$7;AP	DL;R	DL,F;a6:
B	D,m+0(FP)
A	L,l0+8(FP)
A	M,l2+16(FP)
I	F,F;Z	a7;A	K,68a;B	O,72a;A$638,H;X	N,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H
A	l0+8(FP),L
I	L,L;Z	aa;C	12(L),N;A(N)(H*1),N;I	N,N;T	aj;U	aa;a7:A$565,H;X	N,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn14607(SB)
B	m+0(FP),D
J	40(D),$0;T	a9
A	l0+8(FP),L
A	l2+16(FP),G
B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn14716(SB)
B	m+0(FP),F
J	40(F),$0;T	a9;a8:
d
a9:
d
aa:X	G,G;ab:B	72a,N;A	G,(H)(N*1);C	16(G),N;A(N)(H*1),Q;A	68a,K;A	Q,(H)(K*1);I	Q,Q;Z	ac;W$8,Q
A	l2+16(FP),G
A	G,(H)(Q*1);U	ad;ac:C	12(G),Q
A	l2+16(FP),G
A	G,(H)(Q*1);ad:A	G,(H)(N*1);C	28(G),N;A(N)(H*1),N;C	20(N),Q;A(Q)(H*1),Q;I	Q,Q;Z	a8;C	68(L),K;W$16,N;A(N)(H*1),N;A(K)(H*1),K;AF$0,N;AH	ae;AF$4,N;AH	ag;A$16,F;U	af;ae:A$8,F;af:C(F)(K*1),N;A	N,N;A$0,(H)(N*1);ag:C	44(G),N;A(N)(H*1),N;J	N,$7;Z	a8;C	72(K),N;A	G,(H)(N*1);B	64(D),H;E	Q,N;g	H,N;z	ai;B	56(D),H;w$4,N;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty7(SB),H;g	Q,H;T	ah;B(F),H;X	M,M;k$-32;P	H;k$32
B	m+0(FP),H
J	40(H),$0;T	a9
d
ah:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:C	28(N),Q;A(Q)(H*1),Q;I	Q,Q;Z	ak;A	Q,Q;A(Q)(H*1),Q;J	Q,$48;Z	al;ak:W$8,N;A(N)(H*1),N;I	N,N;T	aj;U	aa;al:W$12,N;A(N)(H*1),N;I	N,N;Z	aa;am:C	28(N),Q;A(Q)(H*1),Q;I	Q,Q;Z	an;A	Q,Q;A(Q)(H*1),Q;J	Q,$46;Z	ao;an:W$8,N;A(N)(H*1),N;I	N,N;T	am;U	aa;ao:A	N,G;U	ab

TEXT ·Fn14543(SB),$64-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	68(L),H;A(H)(F*1),H;I	M,M;T	a0;X	N,N;U	a1;a0:C	44(M),N;A(N)(F*1),N;J	N,$4;AP	R8B;R	R8B,N;a1:I	N,N;Z	aa;C	36(M),N;A(N)(F*1),Q;C	84(H),K;A(K)(F*1),O;C(O)(Q*1),S;A	S,S;R(F)(S*1),S;J	S,$32;T	aa;W$40,M;A(M)(F*1),M;J	M,Q;z	aa;C	28(G),M;A(M)(F*1),M;W$16,M;A(M)(F*1),M;l$1040,M;J	M,$16;T	a9;C	4(G),M;A(M)(F*1),Q;I	Q,Q;T	a2;X	S,S;U	a3;a2:C	44(Q),S;A(S)(F*1),S;J	S,$4;AP	R12B;R	R12B,S;a3:I	S,S;Z	a6;C	40(Q),D;A(D)(F*1),L;I	L,L;Z	a4;C(L)(O*1),H;C-1(H),H;A	H,H;R(H)(F*1),H;J	H,$32;Z	a5;a4:C	1(L),H;A	H,(F)(D*1);C(L)(O*1),D;A	D,D;r$32,(F)(D*1);a5:C	36(G),D;n(F)(D*1);U	a9;a6:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,52a;A	K,48a;A	M,44a;C	124(H),M;A(M)(F*1),L;A	H,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn14718(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ab;B	32(F),G;C	36(D),F
A	l1+12(FP),L
C	36(L),H;A(H)(G*1),M;C	1(M),N;A	N,(G)(H*1);A	M,(G)(F*1);A(H)(G*1),F;C	40(D),H;A	F,(G)(H*1);A	48a,F;A(F)(G*1),F;W	M,F;A	F,F;r$32,(G)(F*1);A	44a,F;A(F)(G*1),H;C	4(D),M;A	H,(G)(M*1);A	D,(G)(F*1);C	8(D),F;A	L,(G)(F*1);A	L,F;A(F)(G*1),F;A	D,H;A	F,(G)(H*1);A(M)(G*1),H;I	H,H;Z	a7;W$8,H;A	D,(G)(H*1);a7:W$12,F;A(F)(G*1),H;J	H,L;Z	a8;A	52a,N;B	G,F;U	a9;a8:A	D,(G)(F*1);A	52a,N;B	G,F;a9:n(F)(N*1);aa:
d
ab:
d

TEXT ·Fn14605(SB),$72-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),H;A	96(D),M;A	H,N;t	M,H;J	H,$65536;AV	a2;B	32(D),H;C-32(N),M;A	M,80(D);C	916(L),M;A(M)(H*1),N;J	N,$127;AM	a0;B	·_consts+888(SB),Q;C(Q)(N*4),N;A	N,N;A(N)(H*1),N;v$3,N;l$1,N;U	a1;a0:X	N,N;a1:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,60a;I	N,N;Z	ab;U	a4;a2:P Hp6(SB);a3:AR	D,D;U	a3;a4:A(H)(M*1),N;J	N,$127;AM	a5;B	·_consts+888(SB),Q;C(Q)(N*4),N;A	N,N;A(H)(N*1),N;v$4,N;l$1,N;U	a6;a5:X	N,N;a6:I	N,N;T	ab;C	920(L),N;A(H)(N*1),N;I	N,N;T	a7;A$-1,F;U	a8;a7:A	N,L;B D,(f);A L,8a;P ·gcasmFwdFn14467(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ag;B	32(G),H
A	l1+12(FP),G
A	l0+8(FP),L
A	60a,M;A	D,F
B	m+0(FP),D
a8:A	F,(H)(M*1);J	F,$127;AM	a9;B	·_consts+888(SB),N;C(N)(F*4),N;A	N,N;A(H)(N*1),N;v$3,N;l$1,N;U	aa;a9:X	N,N;aa:I	N,N;T	a4;ab:A(H)(M*1),N;J	N,$127;AM	ac;B	·_consts+888(SB),Q;C(Q)(N*4),Q;A	Q,Q;A(H)(Q*1),Q;l$1,Q;U	ad;ac:X	Q,Q;ad:I	Q,Q;Z	ae;X	F,F;U	ai;ae:C	8(G),F;A(F)(H*1),G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn14612(SB)
B	m+0(FP),F
J	40(F),$0;T	ag;X	D,D;af:W$32,80(F)
A D,r0+16(FP)
d
ag:X	D,D
A D,r0+16(FP)
d
ah:A	N,F;A	Q,N;ai:A(H)(M*1),Q;J	Q,$-1;Z	al;C	920(L),Q;A(H)(Q*1),Q;I	Q,Q;T	aj;A$-1,Q;U	ak;aj:A	F,52a;A	N,56a;A	Q,L;B D,(f);A L,8a;P ·gcasmFwdFn14467(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ag;B	32(G),H
A	l1+12(FP),G
A	52a,F
A	l0+8(FP),L
A	60a,M;A	56a,N;A	D,Q
B	m+0(FP),D
ak:A	Q,(H)(M*1);U	am;al:A$-1,Q;am:C(F)(F*1),K;C(K)(K*4),K;C(K)(N*1),N;C-48(N),N;J	Q,$127;AM	an;B	·_consts+888(SB),K;C(K)(Q*4),K;A	K,K;A(H)(K*1),K;l$1,K;U	ao;an:X	K,K;ao:I	K,K;T	ah;A	G,M;A(H)(M*1),G;J	G,$103;AM	aq;B	·_consts+896(SB),M;W	L,M;A(H)(M*1),M;C(L)(G*4),Q;C	72(Q),Q;I	M,M;Z	ap;A	Q,Q;A(H)(Q*1),K;A	N,(H)(Q*1);J	K,N;Z	aq;B	64(D),H;E	M,M;g	H,M;z	as;B	56(D),H;w$4,M;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty5(SB),H;g	N,H;T	ar;B(F),H;u$5,G;W$24002304,G;k$-24;P	H;k$24
B	m+0(FP),H
J	40(H),$0;T	ag;B	H,F;A$1,D;U	af;ap:A	Q,G;A	N,(H)(G*1);aq:B	D,F;A$1,D;U	af;ar:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);as:P	Tbnd(SB);AR	D,D

TEXT ·Fn14715(SB),$72-12
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),H;C	68(L),M;A(M)(H*1),N;I	N,N;Z	a0
B	D,m+0(FP)
A	L,l0+8(FP)
A	M,60a;A	N,48a;C	120(N),Q;A(Q)(H*1),Q;I	Q,Q;Z	a3;U	a2;a0:
d
a1:
A	l0+8(FP),L
A	60a,M;A	48a,N;A	56a,Q;a2:C	12(Q),K;A(K)(H*1),K;B	·_consts+904(SB),O;W	L,O;A(H)(O*1),O;A	Q,S;A	O,Y;A(Y)(H*1),Y;W$8,Y;q	H,Y;E(Y),Y;B	64(D),c;A(S)(H*1),G;g	c,Y;z	ao;B	56(D),H;w$4,Y;B(Y)(H*1),S;B	8(Y)(H*1),F;B	Ty5(SB),H;g	S,H;T	an;A	Q,44a;A	K,56a;B(F),H;A	O,L;k$-16;P	H;k$16
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;B	·_consts+904(SB),M
A	l0+8(FP),N
W	N,M;A(M)(H*1),L;A	44a,M;C	4(M),Q;A	L,K;A(K)(H*1),K;W$8,K;q	H,K;E(K),K;B	64(D),O;A(Q)(H*1),G;g	O,K;z	am;B	56(D),H;w$4,K;B(K)(H*1),Q;B	8(K)(H*1),F;B	Ty5(SB),H;g	Q,H;T	al;B(F),H;k$-16;P	H;k$16
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;B	·_consts+904(SB),M
A	l0+8(FP),N
W	N,M;A(M)(H*1),L;A	44a,M;C	8(M),Q;A	L,K;A(K)(H*1),K;W$8,K;q	H,K;E(K),K;B	64(D),O;A(Q)(H*1),G;g	O,K;z	ak;B	56(D),H;w$4,K;B(K)(H*1),Q;B	8(K)(H*1),F;B	Ty5(SB),H;g	Q,H;T	aj;B(F),H;k$-16;P	H;k$16
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;B	·_consts+904(SB),M
A	l0+8(FP),N
W	N,M;A(M)(H*1),L;A	L,M;A(M)(H*1),M;W$8,M;q	M,H;E(H),H;B	64(D),M;g	M,H;z	ai;B	56(D),M;w$4,H;B(H)(M*1),Q;B	8(H)(M*1),F;B	Ty5(SB),H;g	Q,H;T	ah;B(F),H;A	44a,G;k$-16;P	H;k$16
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;A	56a,M;I	M,M;T	a1
A	l0+8(FP),L
A	60a,M;A	48a,N;a3:C	64(N),Q;C	12(N),K;A(K)(H*1),K;A(Q)(H*1),G;I	K,K;T	a4;I	G,G;T	a5;U	a6;a4:B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn14716(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H
A	l0+8(FP),L
A	48a,N;a5:C	60(N),F;A(F)(H*1),G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn14716(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H
A	l0+8(FP),L
A	60a,M;A	48a,N;a6:C	112(N),Q;A(Q)(H*1),K;I	K,K;Z	a8;A	Q,52a;U	ag;a7:
d
a8:B	·_consts+904(SB),Q;W	L,Q;A(H)(Q*1),Q;C	104(N),K;A	Q,O;A(H)(O*1),O;W$8,O;q	H,O;E(O),O;B	64(D),S;A(K)(H*1),G;g	S,O;z	ae;B	56(D),H;w$4,O;B(O)(H*1),K;B	8(O)(H*1),F;B	Ty5(SB),H;g	K,H;T	ad;B(F),H;A	Q,L;k$-16;P	H;k$16
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;B	·_consts+904(SB),M
A	l0+8(FP),N
W	N,M;A(M)(H*1),L;A	48a,M;C	84(M),Q;A	L,K;A(K)(H*1),K;W$8,K;q	H,K;E(K),K;B	64(D),O;A(Q)(H*1),G;g	O,K;z	ac;B	56(D),H;w$4,K;B(K)(H*1),Q;B	8(K)(H*1),F;B	Ty5(SB),H;g	Q,H;T	ab;B(F),H;k$-16;P	H;k$16
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;B	·_consts+904(SB),M
A	l0+8(FP),N
W	N,M;A(M)(H*1),L;A	L,M;A(M)(H*1),M;W$8,M;q	M,H;E(H),H;B	64(D),M;g	M,H;z	aa;B	56(D),M;w$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty5(SB),H;g	N,H;T	a9;B(F),H;A	48a,G;k$-16;P	H;k$16
B	m+0(FP),H
J	40(H),$0;T	a7;B	32(H),D;A	60a,G;A$0,(D)(G*1);U	a0;a9:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	K,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:
A	l0+8(FP),L
ag:X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn14476(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;A	52a,M;A(M)(H*1),N;I	N,N;T	af
A	l0+8(FP),L
A	60a,M;A	48a,N;U	a8;ah:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ak:P	Tbnd(SB);al:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);am:P	Tbnd(SB);an:B	S,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ao:P	Tbnd(SB);AR	D,D

TEXT ·Fn14812(SB),$72-12
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),H;A	96(D),M;A	H,N;t	M,H;J	H,$65536;AK	a0;P Hp6(SB);U	ak;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);C	2460(L),M;A(M)(H*1),G;I	G,G;Z	a2;C	724(L),M;A(M)(H*1),M;I	M,M;Z	a1;C	728(L),N;B	64(D),Q;E	M,M;A(N)(H*1),H;g	Q,M;z	aj;B	56(D),N;w$4,M;B(M)(N*1),Q;B	8(M)(N*1),F;B	Ty5(SB),M;g	Q,M;T	ai;B(F),M;A	H,L;k$-16;P	M;k$16
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),H
A	l0+8(FP),L
U	a2;a1:A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),L
a2:C	2476(L),M;A(H)(M*1),G;I	G,G;Z	ad;C	16(G),N;A(N)(H*1),N;J	N,G;AM	a3;C	20(G),Q;A(H)(Q*1),Q;J	Q,G;SETLS	R9B;R	R9B,Q;U	a4;a3:A$1,Q;a4:A	M,60a;A	G,56a;C	16(G),K;B	·_consts+912(SB),O;W	G,O;B	·_consts+920(SB),S;W	G,S;C	56(G),Y;C	48(G),c;C	40(G),F;C	32(G),M;W$24,G;A	K,K;A(O)(H*1),O;A(S)(H*1),S;A$0,(H)(Y*1);B$0,(H)(c*1);B$0,(H)(F*1);B$0,(H)(M*1);B$0,(H)(G*1);B$0,(H)(K*1);I	N,N;Z	a7;A	Q,48a;I	S,S;Z	a5;B	64(D),H;E	S,M;g	H,M;z	ah;B	56(D),H;w$4,M;B(M)(H*1),K;B	8(M)(H*1),F;B	Ty5(SB),H;g	K,H;T	ag;A	O,44a;A	S,52a;B(F),H;A	O,L;A	N,G;k$-16;P	H;k$16
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),H
A	l0+8(FP),L
A	48a,Q;A	44a,O;A	52a,S;U	a7;a5:A	N,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB);A	48a,G;I	G,G;T	a6
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),L
A	60a,M;U	ad;a6:
B	m+0(FP),D
U	a9;a7:I	Q,Q;T	a8;A	60a,M;U	ad;a8:I	S,S;T	aa;a9:A	56a,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),H;B	G,D
A	l0+8(FP),L
A	60a,M;U	ad;aa:B	64(D),H;E	S,M;g	H,M;z	af;B	56(D),H;w$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty5(SB),H;g	N,H;T	ae;B(F),H;A	O,L;A	56a,G;k$-16;P	H;k$16
B	m+0(FP),H
J	40(H),$0;Z	ac;ab:
d
ac:B	32(H),D
A	l0+8(FP),L
A	60a,M;B	D,G;B	H,D;B	G,H;ad:C	2460(L),G;C	2492(L),F;A$0,(H)(F*1);C	2484(L),F;B$0,(H)(F*1);B$0,(H)(M*1);C	2468(L),F;B$0,(H)(F*1);A	G,G;B$0,(H)(G*1);W$32,80(D)
d
ae:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:B	K,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	Q,D;B	M,L;B	Ty3(SB),G;P	Tsig(SB);aj:P	Tbnd(SB);ak:U	ak

TEXT ·Fn15140(SB),$0-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
B	32(D),F;A	N,N;A(N)(F*1),Q;I	Q,Q;AJ	a0;A	M,K;A(F)(K*1),K;W	G,K;A	H,D;A	G,O;U	a3;a0:A	G,D;A	H,L;a1:t	D,G;A	G,D;a2:A	M,M;A	G,(F)(M*1);t	L,H;A	H,(F)(N*1)
A D,r0+32(FP)
d
a3:A	H,S;R(F)(S*1),S;AC	R12B,Y;I	Y,Y;AV	a4;J	G,K;AB	a7;A	G,Y;r	R12B,(F)(Y*1);n	G;U	a6;a4:C(L)(S*2),S;C-256(S),S;A	S,S;j(F)(S*1),S;I	S,S;Z	a8;A	K,Y;t	G,K;J	S,$2047;AM	a5;J	K,$2;AV	a7;A	S,K;l$63,S;AD$128,S;C	1(G),c;r	R12B,(F)(c*1);v$6,K;AD$192,K;A	G,S;r	R10B,(F)(S*1);W$2,G;A	Y,K;U	a6;a5:J	K,$3;AV	a7;A	S,K;l$63,S;AD$128,S;C	2(G),c;r	R12B,(F)(c*1);A	K,S;v$12,K;AD$224,K;A	G,c;r	R10B,(F)(c*1);v$6,S;l$63,S;AD$128,S;C	1(G),K;r	R12B,(F)(K*1);W$3,G;A	Y,K;a6:n	H;C(D)(Q*1),S;J	H,S;AH	a3;A	D,L;A	O,D;U	a1;a7:t	O,G;A	D,L;A$-3,D;U	a2;a8:t	O,G;A	D,L;A$-2,D;U	a2

TEXT ·Fn15287(SB),$96-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),F;A	F,68a;C-16(F),H;B	32(D),M;A	H,80(D);I	L,L;Z	a2;A	L,H;A(H)(M*1),H;I	H,H;Z	a2
A	L,l0+8(FP)
A	H,64a;C	52(L),N;A	N,84a;AD$1,(M)(N*1);I	G,G;Z	a1;A	G,Q;A(Q)(M*1),Q;J	Q,$9370927;Z	af;I	Q,Q;Z	a0;A$9370927,K;U	ai;a0:A$-1,Q;U	ag;a1:X	G,G;U	a5;a2:A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn15129(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;A$115,D;a3:A	68a,F;A	F,80(G)
A D,r0+16(FP)
d
a4:X	D,D
A D,r0+16(FP)
d
a5:C	12(H),Q;A(M)(Q*1),M;J	G,M;T	a6;B	D,G;X	D,D;U	a3;a6:A	Q,80a;A	G,60a;I	M,M;Z	a7;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn15129(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;B	32(G),F;A	80a,L;A	60a,H;A	H,(F)(L*1);X	D,D;U	a3;a7:A$6000,L;B D,(f);A L,8a;P ·gcasmFwdFn15070(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;I	D,D;Z	ae;B	32(G),F;A	80a,H;A	60a,N;A	N,(F)(H*1);A	64a,L;C	16(L),H;A(H)(F*1),N;A	D,(F)(H*1);C	20(L),Q;A	N,(F)(Q*1)
A	l0+8(FP),Q
C	12(Q),K;A(K)(F*1),O;C	20(Q),S;A(F)(S*1),Y;J	Y,O;z	ab;A	H,80a;A	K,76a;A	S,72a;C	16(Q),Y;A(Y)(F*1),Y;t	O,Y;I	N,N;Z	a8;I	Y,Y;Z	a8;C	20(N),O;A(O)(F*1),O;I$3,O;T	a8;C	8(N),O;A(O)(F*1),c;J	c,Y;AH	a8;t	Y,c;A	c,(F)(O*1);A	N,O;W	Y,(F)(O*1);W$12,N;t	Y,(F)(N*1);a8:C	32(L),H;A	Y,(F)(H*1);C	36(Q),H;W	Y,(F)(H*1);A	84a,H;A(H)(F*1),H;A	68a,N;C-4(N),Q;W$-4,N;I$64,H;A$4000,H;A$-1,K;AE	K,H;A	H,(F)(Q*1);B	G,D;A	N,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15126(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),G;I	D,D;Z	a9;A	64a,L;W$28,L;A(L)(G*1),L;U	aa;a9:X	L,L;aa:A	80a,H;A(H)(G*1),D
A	l0+8(FP),Q
A	76a,K;A	72a,S;B	G,H;B	F,G;B	H,F;U	ac;ab:X	L,L;ac:I	D,D;Z	ad;A	D,H;A(F)(H*1),H;C	16(Q),M;A	H,(F)(M*1);A	H,(F)(K*1);C	8(D),M;A(F)(M*1),M;W	M,H;A	H,(F)(S*1);ad:A	L,D;U	a3;ae:B	G,D;A	60a,L;B D,(f);A L,8a;P ·gcasmFwdFn15129(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;A$2,D;U	a3;af:X	Q,Q;ag:I	Q,Q;T	a5;A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn15129(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),M;A	68a,F
A	l0+8(FP),L
A	64a,H;A	84a,N;X	G,G;U	a5;ah:n	Q;n	K;ai:A	Q,O;R(O)(M*1),O;B	·_consts+928(SB),S;W	S,O;R(O)(M*1),O;A	K,Y;R(Y)(M*1),Y;W	Y,S;R(S)(M*1),S;t	S,O;I	O,O;T	aj;I	Y,Y;T	ah;U	af;aj:A	O,Q;U	ag

TEXT ·Fn15320(SB),$128-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	96(D),N;A	F,Q;t	N,F;J	F,$65536;AK	a0;P Hp6(SB);U	aj;a0:B	32(D),F;C-16(Q),N;A	N,80(D);C-4(Q),K;A$0,(F)(K*1);I	L,L;T	a1;X	G,G;U	ae;a1:
B	D,m+0(FP)
A	Q,116a;A	K,112a;I	M,M;Z	aa
A	L,l0+8(FP)
A	G,l1+12(FP)
A	N,104a;C	36(L),H;A(H)(F*1),H;I	H,H;Z	a2;W$4,H;A(H)(F*1),H;I	H,H;T	a3;a2:C	180(L),O;A(O)(F*1),H;a3:
A	M,l2+16(FP)
A	H,100a;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;I	D,D;A$0,G;AI	D,G;J	G,$2000;AG	a9;A	100a,L;I	L,L;T	a4;X	G,G;U	a5;a4:
B	m+0(FP),D
B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;I	D,D;A$0,G;AI	D,G;A	100a,L;a5:J	G,$2001;AK	a9;A	116a,M;W$-4,M
B	m+0(FP),D
A	L,G
A	l2+16(FP),L
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15467(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ac;B	32(F),S;A	112a,Y;A(Y)(S*1),L;I	L,L;T	a7;I	D,D;AK	a6;B	F,D
A	l0+8(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn15273(SB)
B	m+0(FP),G
J	40(G),$0;T	ac;B	G,D;A	116a,Q;X	G,G;U	ae;a6:A	104a,Y;A	Y,c
A	l2+16(FP),N
A	N,(S)(c*1);A$9741202,48a;A	Y,52a;B	F,D
A	l0+8(FP),L
A$1,G;A$91,M;A	G,H;X	Q,Q;A	Q,K;A	Q,O;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;A O,36a;A 48a,S;A S,40a;A 52a,S;A S,44a;P ·gcasmFwdFn15275(SB)
B	m+0(FP),F
J	40(F),$0;T	ac;B	F,D;A	116a,Q;X	G,G;U	ae;a7:B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;I	D,D;A$0,G;AI	D,G;J	G,$2000;AG	a8
B	m+0(FP),D
B	32(D),F;A	112a,N;A(N)(F*1),F
A	l1+12(FP),G
A	l0+8(FP),L
U	ab;a8:
B	m+0(FP),D
A	l0+8(FP),L
A$114,G;A$8842399,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15278(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),H;B	·_consts+144(SB),M;q	H,M;E(M),M;B	64(D),N;A	112a,Q;A(Q)(H*1),L;g	N,M;z	ai;B	56(D),H;w$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty4(SB),H;g	N,H;T	ah;B(F),G;k$-48;P	G;k$48
B	m+0(FP),G
J	40(G),$0;T	ac;B	G,D;A	116a,Q;X	G,G;U	ae;a9:
B	m+0(FP),D
A	l0+8(FP),L
A$114,G;A$8842399,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15278(SB)
B	m+0(FP),F
J	40(F),$0;T	ac;B	F,D;A	116a,Q;X	G,G;U	ae;aa:X	F,F;ab:A	G,M;A$2,H;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn15294(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ac;B	32(F),H;B	·_consts+144(SB),M;q	H,M;E(M),M;B	64(F),N;A	112a,Q;A(Q)(H*1),L;g	N,M;z	ag;B	56(F),H;w$4,M;B(M)(H*1),N;B	8(M)(H*1),H;B	Ty4(SB),M;g	N,M;T	af;A	D,108a;B(H),G;B	F,D;B	H,F;k$-48;P	G;k$48
B	m+0(FP),G
J	40(G),$0;Z	ad;ac:X	D,D
A D,r0+24(FP)
d
ad:B	G,D;A	116a,Q;A	108a,G;ae:A	Q,80(D);A	G,D
A D,r0+24(FP)
d
af:B	N,D;B	M,L;B	Ty3(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:U	aj

TEXT ·Fn15591(SB),$104-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);I	M,M;AK	a1;I	G,G;T	a0;I	L,L;T	a3;X	D,D
A D,r0+24(FP)
d
a0:A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;A$0,M;AI	D,M;B	G,D
A	l1+12(FP),G
A	l0+8(FP),L
U	a2;a1:B	32(D),F;a2:A	M,76a;I	L,L;Z	ab;I	G,G;Z	a3;I	M,M;T	a7;a3:B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;I	D,D;AK	a4;X	D,D;U	ae;a4:
B	m+0(FP),H
B	32(H),M;q	·_consts+936(SB),M;E(M),M;B	64(H),N;g	N,M;z	an;B	56(H),N;w$4,M;B(M)(N*1),Q;B	8(M)(N*1),F;B	Ty0(SB),L;g	Q,L;T	am;A	D,72a;B(F),G;C	1(D),L;B	H,D;k$-24;P	G;k$24
B	m+0(FP),G
B	32(G),H;J	40(G),$0;T	ac;I	D,D;T	a5;X	D,D;U	ae;a5:A	72a,M;I	M,M;Z	a6;A	D,56a;B	H,88a;A	D,L;B	G,D
A	l0+8(FP),G
B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	56a,D;B	88a,H;A	72a,M;a6:C(D)(M*1),G;A	G,G;r$0,(H)(G*1)
A D,r0+24(FP)
d
a7:B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	76a,G;A	G,F;X$2147483647,G;J	D,G;AJ	a8;X	D,D;U	ae;a8:
B	m+0(FP),H
B	32(H),M;q	·_consts+936(SB),M;E(M),M;B	64(H),N;I	D,D;A$0,Q;AI	D,Q;C(F)(Q*1),K;g	N,M;z	al;B	56(H),N;w$4,M;B(M)(N*1),D;B	8(M)(N*1),M;B	Ty0(SB),L;g	D,L;T	ak;A	Q,68a;A	K,52a;B(M),G;C(F)(Q*1),L;C	1(L),L;B	H,D;B	M,F;k$-24;P	G;k$24
B	m+0(FP),G
B	32(G),H;J	40(G),$0;T	ac;I	D,D;T	a9;X	D,D;U	ae;a9:A	D,64a;B	H,88a;A	68a,M;I	M,M;Z	aa;A	D,L;B	G,D
A	l0+8(FP),G
B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	64a,D
B	m+0(FP),G
A	68a,M;aa:A	52a,F;W	D,F;A	F,F;B	F,80a;C(M)(D*1),L;B	G,D
A	l1+12(FP),G
A	76a,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);B	80a,F;B	88a,H;r$0,(H)(F*1);A	64a,D;U	ae;ab:I	G,G;Z	ah;q	·_consts+936(SB),F;E(F),H;B	64(D),N;g	N,H;z	aj;B	56(D),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty0(SB),L;g	Q,L;T	ai;B(F),G;C	1(M),L;k$-24;P	G;k$24
B	m+0(FP),G
B	32(G),H;J	40(G),$0;Z	ad;ac:X	D,D
A D,r0+24(FP)
d
ad:I	D,D;T	af;X	D,D;ae:
A D,r0+24(FP)
d
af:A	76a,M;I	M,M;Z	ag;A	D,60a;B	H,88a;A	D,L;B	G,D
A	l1+12(FP),G
B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	60a,D;B	88a,H;A	76a,M;ag:C(M)(D*1),G;A	G,G;r$0,(H)(G*1)
A D,r0+24(FP)
d
ah:X	D,D
A D,r0+24(FP)
d
ai:B	Q,D;B	Ty3(SB),G;P	Tsig(SB);aj:P	Tbnd(SB);ak:B	Ty3(SB),G;P	Tsig(SB);al:P	Tbnd(SB);am:B	Q,D;B	Ty3(SB),G;P	Tsig(SB);an:P	Tbnd(SB);AR	D,D

TEXT ·Fn15614(SB),$96-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),Q;A	96(D),F;A	Q,K;t	F,K;J	K,$65536;AK	a0;P Hp6(SB);U	af;a0:
B	D,m+0(FP)
A	Q,68a;C-16(Q),F;B	32(D),K;A	F,80(D);I	G,G;A$0,H;AE	L,H;I	H,H;T	a1;A	F,O;A$0,(K)(O*1);A	G,L;X	G,G;A$115,M;A	G,H;A$9726295,N;A	F,Q;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn15604(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;X	D,D;U	aa;a1:
A	L,l0+8(FP)
A	G,l1+12(FP)
C	16(G),F;A	F,84a;A(F)(K*1),L;A$9718121,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15573(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F
A	l0+8(FP),H
C	36(H),M;A(M)(F*1),N;I	N,N;Z	a4;W$12,N;A(F)(N*1),L;I	L,L;T	a2;X	G,G;U	a3;a2:A	M,80a;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;A$0,H;AI	D,H;B	G,D;A	80a,M;A	H,G
A	l0+8(FP),H
a3:I	G,G;AJ	a4;A	84a,H;A(F)(H*1),L;A(F)(M*1),H;W$12,H;A(F)(H*1),G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15573(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F;A	84a,H;A(H)(F*1),L;A$9362624,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15573(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F
A	l0+8(FP),H
a4:A	84a,M;A(F)(M*1),L;W$8,H;A(H)(F*1),G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15573(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F;A	84a,H;A(H)(F*1),L;A$9597001,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15573(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F
A	l1+12(FP),H
A	H,H;A(H)(F*1),L
A	l0+8(FP),H
W$12,H;A(H)(F*1),G;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15371(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a8;I	D,D;T	a5;B	32(F),H;U	a7;a5:A	D,76a;A	D,L;X	G,G;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15611(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),H;q	·_consts+144(SB),H;E(H),H;B	64(F),M;g	M,H;z	ae;B	56(F),M;w$4,H;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty4(SB),L;g	N,L;T	ad;A	D,72a;B(H),G;B	F,D;A	76a,L;B	H,F;k$-32;P	G;k$32
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F;A	72a,G;I	G,G;T	a6
A	l1+12(FP),Q
W$40,Q;A$2,(F)(Q*1);X	L,L;A	L,G;A	G,M;A$21,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn15147(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;X	D,D;U	aa;a6:A	84a,H;A(H)(F*1),L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15573(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;q	·_consts+144(SB),H;E(H),H;B	64(D),M;g	M,H;z	ac;B	56(D),M;w$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty4(SB),L;g	N,L;T	ab;B(F),G;A	72a,L;k$-32;P	G;k$32
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;B	D,F;a7:A	84a,M;A(H)(M*1),L;B	F,D;A$9599225,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15573(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;Z	a9;a8:X	D,D
A D,r0+16(FP)
d
a9:A$1,D;aa:A	68a,G;A	G,80(F)
A D,r0+16(FP)
d
ab:B	N,D;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	N,D;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:U	af

TEXT ·Fn15650(SB),$112-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),S;C-16(S),Y;A	Y,80(D);A	G,c;R(c)(F*1),c;J	c,$194;AH	a2;J	c,$223;AM	a0;J	M,$2;AH	a2;C	1(G),c;q	F,c;AC(c),c;J	c,$-64;AK	a2;A$2,G;U	a4;a0:J	c,$239;AM	a1;J	M,$3;AH	a2;C	1(G),H;R(F)(H*1),H;u$8,H;W$2,G;R(F)(G*1),G;AD	H,G;l$49344,G;J	G,$32896;T	a2;u$16,c;AD	c,H;l$991232,H;I	H,H;Z	a2;J	H,$860160;Z	a2;A$3,G;U	a4;a1:J	M,$4;AH	a2;C	1(G),H;R(F)(H*1),H;u$16,H;u$24,c;AD	H,c;W$191889408,c;J	c,$-67108864;AH	a2;C	3(G),c;R(c)(F*1),c;W$2,G;R(F)(G*1),G;u$8,G;AD	G,c;AD	H,c;l$12632256,c;J	c,$8421504;T	a2;A$4,G;U	a4;a2:C	36(L),c;A(c)(F*1),G;W$52,G;R(G)(F*1),G;AF$5,G;AB	a3;A$-1,G;U	a4;a3:
B	D,m+0(FP)
A	S,96a;A	c,100a;A	Y,S;B$0,(F)(S*1);A$9756732,48a;A	Y,52a;A$5,G;A$81,M;A$2,H;X	N,N;A	N,Q;A	N,K;A	N,O;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;A O,36a;A 48a,S;A S,40a;A 52a,S;A S,44a;P ·gcasmFwdFn15275(SB)
B	m+0(FP),F
J	40(F),$0;T	a5;B	32(F),G;A	100a,L;A(L)(G*1),L;W$52,L;AD$32,(G)(L*1);B	F,D;A	96a,S;A$-1,G;a4:A	S,80(D);A	G,D
A D,r0+24(FP)
d
a5:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn15790(SB),$80-12
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),H;A	96(D),M;A	H,N;t	M,H;B	32(D),M;J	H,$65536;AK	a0;P Hp6(SB);U	aq;a0:C-32(N),H;A	H,80(D);I	L,L;Z	a3
B	D,m+0(FP)
A	L,l0+8(FP)
C	4(L),H;A(H)(M*1),H;I	H,H;Z	a1;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn15791(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),M
A	l0+8(FP),L
a1:C	8(L),H;A(M)(H*1),H;I	H,H;Z	a2;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn15366(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),M
A	l0+8(FP),L
a2:C	24(L),H;A(H)(M*1),H;I	H,H;T	ap;U	a5;a3:W$32,80(D)
d
a4:
d
a5:C	28(L),H;A(H)(M*1),H;I	H,H;T	ag;a6:C	36(L),H;A(H)(M*1),N;I	N,N;Z	a7;C	32(L),Q;A(Q)(M*1),K;I	K,K;AJ	aa;A	H,68a;A	Q,64a;X	G,G;X	F,F;U	ae;a7:q	·_consts+144(SB),M;E(M),H;B	64(D),M;g	M,H;z	a9;B	56(D),M;w$4,H;B(H)(M*1),N;B	8(H)(M*1),F;B	Ty4(SB),H;g	N,H;T	a8;B(F),G;k$-16;P	G;k$16
B	m+0(FP),G
J	40(G),$0;T	a4;B	G,D;U	a3;a8:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);a9:P	Tbnd(SB);aa:q	·_consts+144(SB),M;E(M),H;B	64(D),M;g	M,H;z	ac;B	56(D),M;w$4,H;B(H)(M*1),Q;B	8(H)(M*1),F;B	Ty4(SB),H;g	Q,H;T	ab;B(F),G;A	N,L;k$-16;P	G;k$16
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),M
A	l0+8(FP),L
U	a7;ab:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:A	48a,G;W$4,G;A	M,F;B	H,M;A	68a,H;ae:A	G,48a;A	F,44a;A(M)(H*1),F;W	F,G;A	G,G;A(M)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn15793(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),H;A	44a,M;n	M;A	64a,N;A(N)(H*1),Q;J	Q,M;AG	ad;A	68a,Q;A(Q)(H*1),N
A	l0+8(FP),L
B	H,M;U	aa;af:
A	l0+8(FP),L
B	H,M;A	60a,H;ag:A	H,56a;A	H,N;A(M)(N*1),N;A	N,60a;C	4(H),Q;A(Q)(M*1),Q;I	Q,Q;Z	ah;B	·_consts+144(SB),K;q	K,M;E(M),M;B	64(D),K;g	K,M;z	an;B	56(D),K;w$4,M;B(M)(K*1),O;B	8(M)(K*1),F;B	Ty4(SB),M;g	O,M;T	am;B(F),G;A	Q,L;k$-16;P	G;k$16
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),M
A	l0+8(FP),L
A	56a,H;A	60a,N;ah:C	8(H),Q;A(M)(Q*1),Q;I	Q,Q;Z	ai;A	Q,L;B D,(f);A L,8a;P ·gcasmFwdFn15366(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),M
A	l0+8(FP),L
A	56a,H;A	60a,N;ai:C	16(H),Q;A(Q)(M*1),Q;I	Q,Q;Z	aj;A	Q,L;B D,(f);A L,8a;P ·Fn15790(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),M
A	l0+8(FP),L
A	56a,H;A	60a,N;aj:q	·_consts+144(SB),M;E(M),M;B	64(D),Q;g	Q,M;z	al;B	56(D),Q;w$4,M;B(M)(Q*1),K;B	8(M)(Q*1),F;B	Ty4(SB),M;g	K,M;T	ak;B(F),G;A	H,L;k$-16;P	G;k$16
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),H;A	60a,M;I	M,M;T	af
A	l0+8(FP),L
B	H,M;U	a6;ak:B	K,D;B	M,L;B	Ty3(SB),G;P	Tsig(SB);al:P	Tbnd(SB);am:B	O,D;B	M,L;B	Ty3(SB),G;P	Tsig(SB);an:P	Tbnd(SB);ao:B	H,M;A	52a,H;ap:A	H,G;A(M)(G*1),G;A	G,52a;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn15792(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),H;A	52a,M;I	M,M;T	ao
A	l0+8(FP),L
B	H,M;U	a5;aq:U	aq

TEXT ·Fn15937(SB),$120-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),F;A	96(D),S;A	F,Y;t	S,F;B	32(D),S;J	F,$65536;AK	a0;P Hp6(SB);U	ag;a0:C-32(Y),F;A	F,80(D);I	L,L;Z	af;C	48(L),F;A(F)(S*1),Y;AF$8,Y;AH	af
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
AD$256,Y;A	Y,(S)(F*1);C	28(L),F;A	F,108a;A(F)(S*1),Y;I	Y,Y;T	a2;C	56(L),Y;A(Y)(S*1),c;I	c,c;Z	a2;A	Y,104a;C	36(G),F;A(F)(S*1),F;C	60(L),H;A	H,100a;A(H)(S*1),M;A	F,L;A	c,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15938(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ac;B	32(F),S;I	D,D;Z	a1;A	108a,Y;A	D,(S)(Y*1);B	F,D
A	l1+12(FP),G
A	Y,F
A	l0+8(FP),L
U	a2;a1:
A	l0+8(FP),G
C	36(G),Y;A(Y)(S*1),M;A	104a,Y;A(Y)(S*1),N;A	100a,Y;A(Y)(S*1),Q;B	F,D
A	l1+12(FP),L
A$8922776,H;A$1,K;A$8719248,O;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;A O,36a;P ·gcasmFwdFn15939(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),S
A	l1+12(FP),G
A	108a,F
A	l0+8(FP),L
a2:C	64(L),Y;A(Y)(S*1),c;I	c,c;Z	aa;A	Y,104a;C	36(G),H;A(S)(H*1),H;C	68(L),M;A(M)(S*1),N;I	H,H;T	a3;X	H,H;U	a8;a3:A	c,84a;A	H,88a;A	M,100a;A	N,80a;C	4(H),F;A(F)(S*1),G;A	N,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15581(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;I	D,D;Z	a4;A	88a,M;W$40,M;A(M)(H*1),L;B	F,D;A	84a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15177(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;I	D,D;T	a7;a4:A	88a,G;W$48,G;A	G,96a;A(H)(G*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn15184(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;J	D,$2;AK	a5;B	G,D
A	l1+12(FP),G
A	l0+8(FP),L
A	100a,M;A	104a,Y;X	H,H;B	F,S;A	108a,F;U	a8;a5:A	96a,H;A(H)(F*1),L;A	80a,F;I	F,F;A$9582942,H;AE	F,H;B	G,D;A	H,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15177(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;I	D,D;T	a6;X	D,D;U	a7;a6:C	52(D),M;A(M)(H*1),M;W$40,M;A(M)(H*1),L;B	F,D;A	84a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15177(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;a7:
A	l1+12(FP),G
A	108a,F
A	l0+8(FP),L
A	100a,M;A	104a,Y;B	H,S;A	D,H
B	m+0(FP),D
a8:I	H,H;Z	a9;A	H,92a;A	H,L;B D,(f);A L,8a;A G,12a;P ·Fn15937(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),G
A	l0+8(FP),F
C	80(F),H;A	92a,M;A	M,(G)(H*1);A	108a,H;A(H)(G*1),N;I	N,N;T	af;W$28,M;A(M)(G*1),M;I	M,M;T	ae;A$45,L;B D,(f);A L,8a;P ·gcasmFwdFn16054(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ac;B	32(G),F;A	108a,H;A	D,(F)(H*1)
A	l0+8(FP),L
A	104a,Y;A	D,G;B	F,S
B	m+0(FP),D
A	H,F;U	ab;a9:A(S)(Y*1),N;A(S)(M*1),Q;X	M,M;A$8687714,H;A$14,K;A	M,O;A	L,F;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;A O,36a;P ·gcasmFwdFn15939(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),S;A	108a,F
A	l0+8(FP),L
A	104a,Y;aa:A(S)(F*1),G;ab:I	G,G;T	af;C	56(L),G;A(S)(G*1),G;I	G,G;T	af;A(S)(Y*1),G;I	G,G;T	af;A$45,L;B D,(f);A L,8a;P ·gcasmFwdFn16054(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;Z	ad;ac:
d
ad:B	32(G),F;A	108a,H;A	D,M;B	G,D;B	F,G;ae:A	M,(G)(H*1);af:W$32,80(D)
d
ag:U	ag

TEXT ·Fn16130(SB),$80-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;C-80(M),H;A	H,80(D);C	124(L),N;A(N)(F*1),N;I	N,N;Z	a5
B	D,m+0(FP)
A	M,60a;I	G,G;Z	a4
A	L,l0+8(FP)
A	G,l1+12(FP)
A	G,L;A$-1,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15204(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;I	D,D;T	a0
A	l1+12(FP),N
A$1,Q;U	a2;a0:
A	l1+12(FP),N
J	D,N;T	a1;A$1,Q;U	a2;a1:A	D,Q;R(Q)(H*1),Q;I	Q,Q;Aq	R9B;R	R9B,Q;a2:I	Q,Q;Z	a3
A	l0+8(FP),N
C	128(N),Q;n(H)(Q*1);A	N,N;B	N,64a;A(N)(H*1),L;A	60a,M;C-16(M),N;A$5034,(H)(N*1);W$-16,M;B	F,D;A$9614525,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),F;B	64a,H;A(H)(F*1),L;A	60a,M;C-32(M),H
A	l1+12(FP),N
A	N,(F)(H*1);W$-32,M;A$9569117,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),H;B	D,F
A	l1+12(FP),N
a3:
A	l0+8(FP),Q
C	120(Q),K;A(K)(H*1),K;I	K,K;T	a7;B	F,D;A	60a,M;U	a5;a4:C	128(L),N;n(F)(N*1);A	L,N;A(N)(F*1),L;C-76(M),N;A$9259887,(F)(N*1);A	H,N;A$5015,(F)(N*1);A$8631356,G;A	H,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	F,D;A	60a,M;a5:A	M,80(D)
d
a6:
d
a7:I	K,K;Z	a9;C	16(K),O;A(O)(H*1),O;I	O,O;T	ae;a8:W$20,K;A(K)(H*1),K;I	K,K;T	a7;U	ad;a9:A$-1,D;aa:I	D,D;Z	ab;B	F,D;A	60a,M;U	a5;ab:C	112(Q),K;A(K)(H*1),K;I	K,K;Z	ac;W$89,K;R(K)(H*1),K;I$18,K;Z	ac;B	F,D;A	60a,M;U	a5;ac:C	128(Q),N;n(H)(N*1);A	Q,N;B	N,64a;A(H)(N*1),L;A	60a,M;C-48(M),N;A$5035,(H)(N*1);W$-48,M;B	F,D;A$9614525,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),F;B	64a,H;A(H)(F*1),L;A	60a,M;C-64(M),H
A	l1+12(FP),N
A	N,(F)(H*1);W$-64,M;A$9563418,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37939(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	F,D;A	60a,M;U	a5;ad:X	D,D;U	aa;ae:C	20(O),S;J	N,S;AH	af;C	4(O),S;A(S)(H*1),S;J	S,N;AB	ag;af:A	O,O;A(H)(O*1),O;I	O,O;T	ae;U	a8;ag:A$1,D;U	aa

TEXT ·Fn16187(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),H;C	12(L),M;A	M,76a;A(M)(H*1),N;I	N,N;Z	a0;W$200,N;A(N)(H*1),N;I	N,N;Z	a0;C	4(N),Q;A(H)(Q*1),K;I	K,K;T	a4;a0:B	·_consts+936(SB),N;q	N,H;E(H),H;B	64(D),N;g	N,H;z	ac;B	56(D),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty0(SB),H;g	Q,H;T	ab
A	G,l1+12(FP)
B(F),G;A$48,L;k$-32;P	G;k$32
B	m+0(FP),G
J	40(G),$0;T	a5;B	32(G),F;I	D,D;Z	a1;A	D,68a;C	40(D),H;C	32(D),M;C	24(D),N;A	N,72a;C	16(D),Q;C	8(D),K;A	D,O;B$0,(F)(O*1);B$0,(F)(H*1);B$0,(F)(M*1);B$0,(F)(N*1);B$0,(F)(Q*1);B$0,(F)(K*1);A$4,(F)(O*1)
A	l1+12(FP),F
I	F,F;A$9844351,L;AE	F,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a5;B	32(G),H;A	72a,M;A	D,(H)(M*1);I	D,D;T	a3;B	·_consts+144(SB),M;q	M,H;E(H),H;B	64(G),M;g	M,H;z	aa;B	56(G),M;w$4,H;B(H)(M*1),D;B	8(H)(M*1),F;B	Ty4(SB),L;g	D,L;T	a9;B(F),H;B	G,D;A	68a,L;k$-32;P	H;k$32
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),F;B	D,G;a1:
A	l0+8(FP),Q
W$8,Q;A$15,(F)(Q*1);A	76a,Q;A(F)(Q*1),N;I	N,N;Z	a2;C	132(N),Q;A(F)(Q*1),L;C	128(N),Q;A(F)(Q*1),M;W$136,N;B	G,D;X	G,G;A$12,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn15147(SB)
B	m+0(FP),F
J	40(F),$0;T	a5;a2:X	D,D
A D,r0+16(FP)
d
a3:A	68a,D
A D,r0+16(FP)
d
a4:A	N,64a;A	Q,72a;I	G,G;A$9844351,L;AE	G,L;B D,(f);A L,8a;P ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a5;B	32(G),F;I	D,D;T	a8
A	l0+8(FP),Q
W$8,Q;A$15,(F)(Q*1);A	76a,Q;A(Q)(F*1),N;I	N,N;Z	a7;C	132(N),Q;A(Q)(F*1),L;C	128(N),Q;A(Q)(F*1),M;W$136,N;B	G,D;X	G,G;A$12,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn15147(SB)
B	m+0(FP),F
J	40(F),$0;Z	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d
a7:X	D,D
A D,r0+16(FP)
d
a8:A	72a,G;A(G)(F*1),L;A	L,H;A$4,(F)(H*1);C	24(L),H;A(H)(F*1),M;A	M,(F)(G*1);A	64a,G;W$16,G;y(F)(G*1);A	D,(F)(H*1);A	L,D
A D,r0+16(FP)
d
a9:B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);AR	D,D

TEXT ·Fn1633(SB),$80-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,68a;C-32(M),Q;A	Q,80(D);C	28(L),K;A(K)(F*1),K;J	K,$1;T	a1;B	·_consts+128(SB),K;C	56(L),O;R(O)(F*1),O;C	48(L),N;A(K)(F*1),K;J	O,$8;T	a4;I	K,K;Z	a6;A	N,O;A(F)(O*1),O;W$16,O;A(F)(O*1),O;J	O,K;Z	a6;C	16(K),S;R(S)(F*1),S;AF$0,S;AB	aa;C	312(O),S;A(S)(F*1),S;I	S,S;Z	a0;W$328,O;A(O)(F*1),O;y	S;U	ad;a0:X	S,S;U	ab;a1:A$1,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;A$1,L;X	G,G;A	G,M;A	G,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;Z	a3;a2:
d
a3:A	68a,D;A	D,80(F)
d
a4:I	K,K;T	a5;A$9,L;A$1,G;X	M,M;A$18,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;U	a3;a5:C	4(K),Q;A(Q)(F*1),M;W$20,M;A$3,L;A$1,G;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;U	a3;a6:C	16(L),H;A(H)(F*1),H;C-16(H),K;A	K,K;A(K)(F*1),K;I	K,K;Z	a9;A	N,H;A(F)(H*1),H;C-16(H),N;A	N,N;A(N)(F*1),N;I	N,N;Z	a8;A	K,L;A(F)(L*1),L;A	N,H;A(F)(H*1),H;J	H,L;T	a7;W$8,G;A$3,(F)(G*1);B	D,F;U	a3;a7:W$8,G;A$2,(F)(G*1);B	D,F;U	a3;a8:W$16,H;A(F)(H*1),H;W$4,H;A(H)(F*1),H;C-16(M),N;A	H,(F)(N*1);W$-16,M;X	L,L;A$9202913,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;U	a3;a9:W$16,H;A(H)(F*1),H;W$4,H;A(H)(F*1),H;A	Q,N;A	H,(F)(N*1);X	L,L;A$9202913,G;A	Q,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;U	a3;aa:W$8,O;A(F)(O*1),O;J	O,K;AP	R12B;R	R12B,S;Z	ab;I	O,O;T	aa;ab:I	S,S;T	a6;U	a4;ac:W$4,O;y	S;ad:A	O,Y;A(Y)(F*1),Y;J	Y,K;AP	R13B;R	R13B,Y;Z	ae;I	S,S;T	ac;A	Y,S;U	ab;ae:A	Y,S;U	ab

TEXT ·Fn16751(SB),$104-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
B	32(D),O;Al$28,G,S;C(H)(S*1),Y;C	12(Y),Y;A	Y,Y;A(Y)(O*1),Y;C(H)(S*1),c;I	Y,Y;T	a0;A$1,D;U	ac;a0:C(H)(S*1),Y;C	16(Y),Y;A	Y,Y;A(Y)(O*1),F;I	F,F;Z	a1;A$1,D;U	ac;a1:
B	D,m+0(FP)
A$1,(O)(Y*1);J	G,$30;AM	ab;A	M,Y;l$2048,Y;C	12(L),F;A(F)(O*1),F;C	116(F),K;A(K)(O*1),K;W$40,K;A(K)(O*1),K;l$8,K;A	K,88a;AD	Y,K;I	K,K;T	a2;A	F,Y;A(Y)(O*1),Y;J	Y,$771;SETGT	DL;R	DL,F;J	Y,$65536;Aq	R13B;R	R13B,Y;l	Y,F;U	a4;a2:A	Y,F;v$11,Y;A	c,K;A	88a,c;I	c,c;AP	R15B;R	R15B,c;I	F,F;Aq	DL;R	DL,F;I	F,c;Z	a3;A	K,c;A	Y,F;U	a4;a3:E	G,c;A	S,F;A$1049100287,S;AF	c,S;AB	ah;A	F,S;A	K,c;A	Y,F;a4:I	F,F;T	a5;A	c,K;U	a6;a5:E	G,Y;A	c,K;A$8399193,c;AF	Y,c;AH	ag;a6:A	S,92a;E	G,Y;A	G,c;B	Y,G;A$546275327,S;v	G,S;A	M,G;v$7,M;AD	S,M;AD	F,M;AF$0,M;AH	a7;A$1,D;U	ac;a7:C	60(L),Y;A(Y)(O*1),Y;l$1,S;I	Y,Y;AP	DIB;R	DIB,M;AD	M,F;AD	F,S;I	S,S;T	a8;A$1,D;U	ac;a8:I	Y,Y;Z	a9;A$16,F;U	aa;a9:A$20,F;aa:C(c)(c*8),S;C(F)(S*4),S;C	24122912(S),S;A	S,S;A(S)(O*1),S;I	S,S;T	ad;A	G,M;A	92a,S;A	K,c;ab:C(H)(S*1),F;C	20(F),F;A	F,F;A(F)(O*1),F;A	c,Y;A(Y)(O*1),Y;C(H)(S*1),S;C	8(S),S;A	S,S;A(S)(O*1),O;A	M,G;A	F,M;A	Y,H;A	Q,K;A	N,Q;A	O,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;P ·gcasmFwdFn16841(SB);E 40a,D
B	m+0(FP),F
J	40(F),$0;T	ae;ac:
A D,r0+32(FP)
d
ad:B	64(D),O;E	S,S;g	O,S;z	aj;B	56(D),O;w$4,S;B(O)(S*1),Y;B	8(O)(S*1),F;B	Ty8(SB),O;g	Y,O;T	ai;B(F),O;A	G,M;A	N,H;A	Q,N;A	K,G;k$-48;P	O;k$48
B	m+0(FP),Q
J	40(Q),$0;Z	af;ae:X	D,D
A D,r0+32(FP)
d
af:
A D,r0+32(FP)
d
ag:A$1,D
A D,r0+32(FP)
d
ah:A$1,D
A D,r0+32(FP)
d
ai:B	Y,D;B	O,L;B	Ty3(SB),G;P	Tsig(SB);aj:P	Tbnd(SB);AR	D,D

TEXT ·Fn16969(SB),$104-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	F,68a;W$-16,F;A	F,80(D);A	M,L;A$2,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn18859(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a2;I	D,D;Z	a0
A	l1+12(FP),H
I	H,H;Z	a8;B	32(F),M
A	l0+8(FP),N
C	2009(N),Q;R(M)(Q*1),Q;AF$1,Q;AH	a8;A	H,Q;A(Q)(M*1),K;I	K,K;AJ	a8;B	Q,88a;X	D,D;U	a4;a0:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;A$9133899,L;A$2759,G;A$8590866,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	a2
A	l0+8(FP),L
A$80,G;A$786691,M;X	H,H;A	H,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;X	D,D;a1:A	68a,G;A	G,80(F)
A D,r0+24(FP)
d
a2:X	D,D
A D,r0+24(FP)
d
a3:
A	l0+8(FP),N
B	88a,Q;A	M,D;B	H,M
A	l1+12(FP),H
a4:I	D,D;AK	a5;X	M,M;U	a7;a5:A(M)(Q*1),K;J	K,D;AG	a6;X	M,M;U	a7;a6:C	4(H),K;A(M)(K*1),K;C(K)(D*4),K;A	K,K;A(M)(K*1),M;a7:I	M,M;Z	aa;A	M,80a;A	D,76a;B	F,D;A	M,L;X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19981(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a2;I	D,D;AV	aa;A	D,72a;A	68a,M;W$-4,M;A	M,84a
A	l2+16(FP),L
A	D,G;A$2,H;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18857(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;I	D,D;Z	aa;B	F,D;A	80a,L;A	84a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19981(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a2;A	72a,H;J	D,H;T	aa;B	32(F),H;A	76a,M;n	M;B	88a,N;A(N)(H*1),Q;J	Q,M;AG	a3;a8:B	F,D
A	l2+16(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn18860(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a2;I	D,D;Z	a9;B	G,F;A$1,D;U	a1;a9:B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;A$9133899,L;A$2783,G;A$8590866,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	a2
A	l0+8(FP),L
A$80,G;A$786691,M;X	H,H;A	H,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;X	D,D;U	a1;aa:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;A$9133899,L;A$2776,G;A$8590866,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	a2
A	l0+8(FP),L
A$80,G;A$786691,M;X	H,H;A	H,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn16899(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;X	D,D;U	a1

TEXT ·Fn17019(SB),$48-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),Q;A	96(D),K;A	Q,O;t	K,Q;B	32(D),K;J	Q,$65536;AV	a0;C-16(O),Q;A	Q,80(D);I	G,G;Z	a2
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	O,36a;U	a5;a0:P Hp6(SB);a1:AR	D,D;U	a1;a2:A$1,G;a3:A	O,80(D);A	G,D
A D,r0+32(FP)
d
a4:A	S,L;A	Q,G;a5:J	M,$4097;T	a6;A	L,Q;R(K)(Q*1),Q;C-4(O),S;A	Q,(K)(S*1);C-1(G),Q;C	1(L),S;U	at;a6:J	M,$4098;T	a7;A	L,Y;R(K)(Y*1),Y;u$8,Y;C	1(L),c;C-4(O),F;A	Y,(K)(F*1);R(K)(c*1),c;AD	Y,c;A	c,(K)(F*1);C-2(G),Q;C	2(L),S;U	at;a7:J	M,$4100;T	a8;A	L,Y;R(K)(Y*1),Y;u$24,Y;C	1(L),c;C	2(L),F;C	3(L),Q;C-4(O),S;A	Y,(K)(S*1);R(K)(c*1),c;u$16,c;AD	Y,c;A	c,(K)(S*1);R(K)(F*1),Y;u$8,Y;AD	Y,c;A	c,(K)(S*1);R(K)(Q*1),Y;AD	c,Y;A	Y,(K)(S*1);C-4(G),Q;C	4(L),S;U	at;a8:I	G,G;AG	a9;X	F,F;U	as;a9:A	L,Q;q	K,Q;AC(Q),Q;R	R9B,S;I	Q,Q;AV	aa;A$1,F;U	ar;aa:A	Q,Y;l$224,Q;J	Q,$192;T	ae;J	G,$1;T	ab;A$-1,F;U	as;ab:C	1(L),Q;R(K)(Q*1),Q;A	Q,Y;l$192,Q;J	Q,$128;Z	ac;A$-3,F;U	as;ac:u$6,S;l$1984,S;J	S,$128;AB	ad;A$-4,F;U	as;ad:l$63,Y;AD	Y,S;A$2,F;U	ar;ae:A	Y,Q;l$240,Y;J	Y,$224;T	ak;J	G,$3;AB	af;A$-1,F;U	as;af:C	1(L),Q;R(K)(Q*1),Q;A	Q,Y;l$192,Q;J	Q,$128;Z	ag;A$-3,F;U	as;ag:C	2(L),Q;q	K,Q;AC(Q),Q;J	Q,$-65;AJ	ah;A$-3,F;U	as;ah:u$6,Y;l$4032,Y;u$12,S;l$61440,S;AD	Y,S;J	S,$2048;AB	ai;A$-4,F;U	as;ai:A	S,Y;l$63488,S;J	S,$55296;Z	aj;l$63,Q;AD	Q,Y;A	Y,S;A$3,F;U	ar;aj:A$-2,F;U	as;ak:l$248,Q;J	Q,$240;Z	al;A$-2,F;U	as;al:J	G,$4;AB	am;A$-1,F;U	as;am:C	1(L),Q;R(K)(Q*1),Q;A	Q,Y;l$192,Q;J	Q,$128;Z	an;A$-3,F;U	as;an:C	2(L),Q;q	K,Q;AC(Q),Q;J	Q,$-65;AJ	ao;A$-3,F;U	as;ao:C	3(L),c;q	K,c;AC(c),c;J	c,$-65;AJ	ap;A$-3,F;U	as;ap:u$12,Y;l$258048,Y;u$18,S;l$1835008,S;AD	Y,S;C-1114112(S),Y;J	Y,$-1048576;AB	aq;A$-4,F;U	as;aq:l$63,c;l$63,Q;u$6,Q;AD	Q,c;AD	c,S;A$4,F;ar:C-4(O),Q;A	Q,Q;A	S,(K)(Q*1);as:I	F,F;AV	ax;t	F,G;C(F)(L*1),S;A	G,Q;at:I	H,H;Z	au;C-4(O),Y;B	64(D),c;E	H,G;A(K)(Y*1),L;g	c,G;z	az;B	56(D),K;w$4,G;B(K)(G*1),Y;B	8(K)(G*1),F;B	Ty1(SB),K;g	Y,K;T	ay;A	S,32a;A	Q,28a;B(F),H;A	N,G;P	H
B	m+0(FP),H
J	40(H),$0;T	aw;I	D,D;AJ	av;B	32(H),K;B	H,D
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	28a,Q;A	36a,O;A	32a,S;au:I	Q,Q;T	a4;U	a2;av:A	36a,O;A	D,G;B	H,D;U	a3;aw:X	D,D
A D,r0+32(FP)
d
ax:A$-1,G;U	a3;ay:B	Y,D;B	K,L;B	Ty3(SB),G;P	Tsig(SB);az:P	Tbnd(SB);AR	D,D

TEXT ·Fn17103(SB),$72-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);I	G,G;T	a0;X	G,G;U	ad;a0:
B	D,m+0(FP)
B	32(D),H;C	16(G),N;A(N)(H*1),N;I	N,N;Z	a2;I	M,M;Z	a1;W$16,N;A(N)(H*1),N;I	N,N;Z	a2;B	64(D),H;E	N,M;g	H,M;z	am;B	56(D),H;w$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty5(SB),H;g	N,H;T	al;B(F),H;k$-32;P	H;k$32
B	m+0(FP),H
J	40(H),$0;T	ah;A$1,D
A D,r0+24(FP)
d
a1:W$8,N;A(N)(H*1),N;I	N,N;T	ag;a2:
A	L,l0+8(FP)
A	G,F;R(F)(H*1),N;J	N,$5;T	a3;A$-1,N;U	a7;a3:C	4(G),N;A(N)(H*1),N;C	4(N),Q;J	Q,$5;AG	a6;J	N,$-4;Z	a4;J	N,$1;T	a7;W$20,G;A(G)(H*1),G;A	L,F;A	G,(H)(F*1);A$1,D
A D,r0+24(FP)
d
a4:A$8,L;A$9119649,G;A$299,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18826(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	a5;X	G,G;U	ad;a5:B	32(F),G;A	D,F;A$4294967295,L;B	L,(G)(F*1)
A	l0+8(FP),F
A	F,L;A	D,(G)(L*1);U	ac;a6:J	N,$5;Z	af;J	N,$6;Z	ae;a7:I	M,M;Z	a8;A	L,G;A(G)(H*1),G;A	G,M;B$0,(H)(M*1);C	8(G),M;B$549755813888,Q;B	Q,(H)(M*1);C	4(G),M;A	N,(H)(M*1);U	a9;a8:B	F,56a;A	N,L;B D,(f);A L,8a;P ·gcasmFwdFn17054(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ah;B	32(G),H
A	l0+8(FP),G
A	G,F;A	D,(H)(F*1);B	56a,F;A	G,L;A	D,G;a9:R(H)(F*1),F;J	F,$5;Z	aa;A	L,F;B	H,G;U	ac;aa:I	G,G;T	ab;A	L,F;B	H,G;U	ac;ab:W$12,G;AD$64,(H)(G*1);A	L,F;B	H,G;ac:A	F,F;A(G)(F*1),G;I	G,G;Aq	CL;R	CL,G;ad:A	G,D
A D,r0+24(FP)
d
ae:X	L,L;B D,(f);A L,8a;P ·gcasmFwdFn19055(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ah;B	32(G),G
A	l0+8(FP),F
A	F,F;A	D,(G)(F*1);A$1,D
A D,r0+24(FP)
d
af:A	L,G;A$1,(H)(G*1);A$1,D
A D,r0+24(FP)
d
ag:B	64(D),H;E	N,M;g	H,M;z	ak;B	56(D),H;w$4,M;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty1(SB),H;g	N,H;T	aj;B(F),H;k$-32;P	H;k$32
B	m+0(FP),H
J	40(H),$0;Z	ai;ah:X	D,D
A D,r0+24(FP)
d
ai:
A D,r0+24(FP)
d
aj:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ak:P	Tbnd(SB);al:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);am:P	Tbnd(SB);AR	D,D

TEXT ·Fn17135(SB),$72-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),H;A	80(D),N;C-16(N),Q;A	Q,80(D);C	1(G),Q;R(Q)(H*1),K;I$3,K;Z	a7;C	16(G),K;q	K,H;E(H),H;B	64(D),K;g	K,H;z	ah;B	56(D),K;w$4,H;B(H)(K*1),O;B	8(H)(K*1),F;B	Ty9(SB),H;g	O,H;T	ag
B	D,m+0(FP)
A	L,l0+8(FP)
A	M,l2+16(FP)
A	N,52a;A	Q,60a;B(F),G;k$-24;P	G;k$24
B	m+0(FP),G
J	40(G),$0;T	a6;B	32(G),F;C	4(D),H
A	l0+8(FP),M
W(F)(H*1),M;A	M,H;A(H)(F*1),L;I	L,L;T	a1;C	24(D),L;A(L)(F*1),F;I	F,F;T	a0;A	52a,L;U	a9;a0:B	G,D;A	52a,N;A	F,G;U	a7;a1:A	D,56a;A	60a,H;R(H)(F*1),F;AF$0,F;AB	a2;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn19065(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a6;B	32(G),H;U	a3;a2:B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn17001(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a6;B	32(G),H;a3:A	52a,L;C-4(L),M;A	D,(H)(M*1);A	56a,N;C	8(N),Q;A(Q)(H*1),Q;I	Q,Q;Z	a4;B	64(G),H;E	Q,Q;g	H,Q;z	af;B	56(G),H;w$4,Q;B(Q)(H*1),D;B	8(Q)(H*1),F;B	Ty0(SB),H;g	D,H;T	ae;A	M,60a;B(F),H;W$-4,L;B	G,D;k$-24;P	H;k$24
B	m+0(FP),G
J	40(G),$0;T	a6;I	D,D;Z	a5;B	32(G),H;A	52a,L;A	60a,M;A	56a,N;a4:C	16(N),F;A(F)(H*1),F;I	F,F;AJ	a8;C	12(N),Q;A(Q)(H*1),Q;A(H)(M*1),M;U	ac;a5:B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;A$9127103,L;A$263,G;A$9139584,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;A$13,L;A$164,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;T	a6;B	F,D;A	52a,N;X	G,G;U	a7;a6:X	D,D
A D,r0+24(FP)
d
a7:A	N,80(D);A	G,D
A D,r0+24(FP)
d
a8:C	20(N),F;A(F)(H*1),F;I	F,F;Z	a9;B	G,D;A	L,N;A	F,G;U	a7;a9:
A	l2+16(FP),F
I	F,F;T	aa;B	G,D;A	L,N;X	G,G;U	a7;aa:B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;A$9127103,L;A$288,G;A$9139584,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;A$13,L;A$164,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;T	a6;B	F,D;A	52a,N;X	G,G;U	a7;ab:y	F;W$24,Q;ac:A	Q,K;A(H)(K*1),K;J	K,M;Z	ad;J	F,$1;T	ab;U	a8;ad:C	4(Q),F;B	G,D;A	L,N;A	F,G;U	a7;ae:B	H,L;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:B	O,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);AR	D,D

TEXT ·Fn17332(SB),$0-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;I	H,H;AK	a2;A	M,N;u$2,M;A	H,Q;u$2,Q;t	Q,M;C(M)(G*1),M;C-4(M),M;A	H,D;U	a1;a0:n	H;W$-4,M;a1:A	M,Q;A(Q)(F*1),Q;I	Q,Q;T	a3;J	H,$-1;T	a0;I	D,D;A	D,H;A	N,M;a2:AJ	a6;A	H,N;u$2,H;C(H)(M*4),H;C(H)(L*1),H;C-4(H),H;n	N;U	a5;a3:A$-1,D
A D,r0+24(FP)
d
a4:W$-4,H;a5:A	H,Q;A(Q)(F*1),Q;I	Q,Q;T	aa;y	N;J	N,$2;AK	a4;a6:I	M,M;Z	a9;C(L)(M*4),H;C-4(H),H;A	H,H;A(H)(F*1),H;C(G)(M*4),N;C-4(N),N;A	N,N;A(N)(F*1),N;J	N,H;T	a8;J	M,$2;AV	a7;C-1(M),H;C(L)(M*4),L;C-8(L),L;C(G)(M*4),G;C-8(G),G;U	ad;a7:X	D,D;U	ab;a8:A$-1,D;A$1,G;Ah	G,D
A D,r0+24(FP)
d
a9:X	D,D;U	ab;aa:A$1,D
A D,r0+24(FP)
d
ab:
A D,r0+24(FP)
d
ac:W$-4,L;W$-4,G;ad:A	L,M;A(M)(F*1),M;A	G,N;A(N)(F*1),N;J	N,M;T	ae;y	H;I	H,H;AG	ac;X	D,D;U	ab;ae:A$-1,D;A$1,G;Ah	G,D;U	ab

TEXT ·Fn1744(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),G;C	16(L),F;A	F,84a;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn1764(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a2;B	32(G),F;A	84a,N;A(N)(F*1),N;B	·_consts+128(SB),Q;A(Q)(F*1),Q;J	Q,N;Z	a3;C	16(Q),K;R(K)(F*1),K;AF$0,K;AB	a1;C	312(N),K;A(F)(K*1),K;I	K,K;T	a0;X	K,K;U	ai;a0:C	328(N),O;A(F)(O*1),O;y	K;U	aq;a1:A	N,L;U	ag;a2:X	D,D
A D,r0+16(FP)
d
a3:
A	l0+8(FP),N
C-16(N),Q;A	Q,K;A(K)(F*1),K;I	K,K;Z	af;A	K,K;A(K)(F*1),K;I	K,K;Z	af;A	D,72a;A	Q,80a;C-12(N),O;A	O,O;B	O,88a;A(O)(F*1),S;I	S,S;T	a4;X	S,S;U	a8;a4:C	24(S),Y;R(Y)(F*1),Y;J	Y,$2;Z	a5;X	S,S;U	a8;a5:A	K,64a;C	4(K),Y;A(Y)(F*1),Y;J	Y,$9;Z	a6;J	Y,$13;T	a7;a6:B	G,D;B D,(f);P ·gcasmFwdFn1795(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a2;B	32(G),F;A	64a,K;A	D,S;U	a8;a7:W$12,S;A(S)(F*1),S;a8:A	S,68a;C	32(K),N;A	N,84a;A(F)(N*1),M;C	8(S),F;I	S,S;A$0,L;AE	F,L;B	G,D;A	K,G;A$1,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn1765(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),H;I	D,D;T	a9;A	68a,M;I	M,M;B	F,D;A	72a,G;B	H,F;U	ad;a9:A	D,60a;C	32(D),M;A(M)(H*1),G;A	84a,M;A(M)(H*1),M;J	M,G;T	aa;B	88a,M;A(M)(H*1),N;A	72a,L;C	4(L),Q;A	N,(H)(Q*1);U	ab;aa:A	72a,L;ab:B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn445(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;A	72a,L;A	60a,G;A	L,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn443(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;B	88a,H;A(H)(F*1),H;A	72a,G;C	4(G),M;A(M)(F*1),M;J	M,H;T	ac;A	68a,M;I	M,M;U	ad;ac:A	80a,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn1737(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),H;A	68a,F;I	F,F;A	72a,G;A	F,M;B	H,F;ad:T	ae;A	G,D
B	m+0(FP),G
A	l0+8(FP),N
U	af;ae:C	4(G),H;A(F)(H*1),H;W$12,H;A	M,(F)(H*1);A	G,D
B	m+0(FP),G
A	l0+8(FP),N
af:C	16(D),L;A	L,76a;B	G,D;A	N,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13604(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;A	76a,D
A D,r0+16(FP)
d
ag:W$8,N;A(N)(F*1),N;J	N,Q;AP	R10B;R	R10B,K;Z	ah;I	N,N;T	ag;ah:A	L,N;ai:I	K,K;T	a3;B	·_consts+136(SB),Q;A(Q)(F*1),Q;J	Q,N;Z	a3;C	16(Q),K;R(K)(F*1),K;AF$0,K;AB	ak;C	312(N),K;A(F)(K*1),K;I	K,K;Z	aj;W$328,N;A(F)(N*1),N;y	K;U	an;aj:X	K,K;U	al;ak:W$8,N;A(N)(F*1),N;J	N,Q;AP	R10B;R	R10B,K;Z	al;I	N,N;T	ak;al:I	K,K;T	a3
A	l0+8(FP),N
U	af;am:W$4,N;y	K;an:A	N,O;A(O)(F*1),O;J	O,Q;AP	R11B;R	R11B,O;Z	ao;I	K,K;T	am;A	O,K;U	al;ao:A	O,K;U	al;ap:W$4,O;y	K;aq:A	O,S;A(S)(F*1),S;J	S,Q;AP	R12B;R	R12B,S;Z	ar;I	K,K;T	ap;A	N,L;A	S,K;U	ah;ar:A	N,L;A	S,K;U	ah

TEXT ·Fn17546(SB),$104-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	12(L),H;A(H)(F*1),L;I	L,L;Z	a0;A	L,H;A(H)(F*1),N;I	N,N;AJ	a0
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	L,72a;B	H,88a;A	N,80a;X	Q,Q;U	a2;a0:X	D,D;a1:
A D,r0+24(FP)
d
a2:I	Q,Q;AK	a3;X	K,K;U	a5;a3:A(F)(H*1),K;J	K,Q;AG	a4;X	K,K;U	a5;a4:C	4(L),K;A(F)(K*1),K;C(K)(Q*4),K;A	K,K;A(F)(K*1),K;a5:A	Q,68a;A	K,K;A(F)(K*1),K;C	12(K),O;A(F)(O*1),O;C	12(G),S;A	S,84a;A(F)(S*1),Y;A	O,c;t	Y,O;I	O,O;T	a7;I	c,c;T	a6;X	O,O;U	a7;a6:C	16(K),H;A(F)(H*1),L;C	16(G),H;A(F)(H*1),G;A	c,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H
A	l1+12(FP),G
A	72a,L
A	l2+16(FP),M
A	80a,N;A	68a,Q;A	84a,S;B	H,F;A	D,O
B	m+0(FP),D
B	88a,H;a7:I	O,O;Z	a8;n	Q;J	N,Q;AG	a2;U	a0;a8:A	Q,N;Aj$31,Q;AD	N,Q;n	Q;A(F)(H*1),K;J	K,Q;AJ	a9;A	K,76a;U	al;a9:A	N,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19808(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ai;I	D,D;Z	a0;B	32(F),G;C	4(D),L;A(L)(G*1),L;I	L,L;T	aa;A$-1,H;U	ab;aa:A	L,H;A(G)(H*1),H;ab:J	H,$1;T	a0;I	L,L;T	ac;X	L,L;U	ae;ac:A	L,H;A(H)(G*1),H;I	H,H;AG	ad;X	L,L;U	ae;ad:W$4,L;A(G)(L*1),L;A(L)(G*1),L;ae:I	L,L;T	af;X	G,G;U	ak;af:
A	l2+16(FP),H
A	H,M;l$-5,H;J	H,$1;Z	ah;A	L,H;A(H)(G*1),H;J	H,$1;Z	ag;J	H,$5;Z	ag;C	4(L),N;A(N)(G*1),N;I	N,N;T	ag;X	H,H;ag:J	M,H;T	ah;C	4(L),F;A(G)(F*1),G;U	ak;ah:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ai;A$9120913,L;A$433,G;A$9143906,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ai;A$11,L;A$122,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;Z	aj;ai:X	D,D
A D,r0+24(FP)
d
aj:X	G,G;ak:A	G,D;U	a1;al:I	Q,Q;AK	am;X	O,O;U	ao;am:A(F)(H*1),O;J	O,Q;AG	an;X	O,O;U	ao;an:C	4(L),O;A(F)(O*1),O;C(O)(Q*4),O;A	O,O;A(F)(O*1),O;ao:A	O,O;A(F)(O*1),O;C	12(O),Y;A(F)(Y*1),Y;A	Y,60a;A(F)(S*1),c;t	c,Y;I	Y,Y;T	aq;A	60a,Y;I	Y,Y;T	ap;X	Y,Y;U	aq;ap:A	Q,64a;C	16(O),H;A(F)(H*1),L;C	16(G),H;A(F)(H*1),G;A	Y,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37983(SB);E 24a,D
B	m+0(FP),F
B	32(F),H
A	l1+12(FP),G
A	72a,L
A	l2+16(FP),M
A	68a,N;A	64a,Q;A	76a,K;A	84a,S;B	H,F;A	D,Y
B	m+0(FP),D
B	88a,H;aq:I	Y,Y;Z	a0;n	Q;J	K,Q;AG	al;U	a9

TEXT ·Fn17630(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);I	L,L;Z	a0;B	32(D),F;A	L,H;U	a1;a0:
A	G,l1+12(FP)
B D,(f);P ·gcasmFwdFn17628(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	ac;I	D,D;Z	ab;B	32(G),F;C	12(D),H;A$0,(F)(H*1)
A	l1+12(FP),G
A	l0+8(FP),H
A	D,L
B	m+0(FP),D
a1:A	L,72a;C	32(L),N;A(N)(F*1),Q;I	Q,Q;Z	a2;A$110,G;A$125,F;U	a8;a2:I	G,G;T	a3;A$111,G;A$139,F;U	a8;a3:C	36(L),Q;A(Q)(F*1),F;I	F,F;Z	a4;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$9133838,L;A$234,G;A$8934477,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$37,L;A$110,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;U	a5;a4:A	N,76a;A	G,L;A$9133838,G;A$238,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ac;I	D,D;T	a6;B	F,D;a5:A$112,G;A$134,F;U	a8;a6:A	D,60a;B	32(F),H;A	76a,N;A(N)(H*1),L;B	F,D;A$9133838,G;A$241,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),H;A	76a,M;A	60a,N;A	N,(H)(M*1);A	72a,L;A	L,M;A(M)(H*1),M;W$4,M;A(M)(H*1),H;I	H,H;T	a7;A$108,G;A$143,F;U	a8;a7:B	64(D),M;E	H,H;g	M,H;z	af;B	56(D),M;w$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty0(SB),H;g	N,H;T	ae;B(F),G;k$-32;P	G;k$32
B	m+0(FP),G
J	40(G),$0;T	ac;I	D,D;T	aa;B	G,D;A$103,G;A$147,F;a8:A	G,64a;A	F,68a;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$9133838,L;A	68a,G;A$9077782,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$37,L;A	64a,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;T	ac
A	l0+8(FP),G
I	G,G;T	a9;A	72a,L;B D,(f);A L,8a;P ·gcasmFwdFn17629(SB)
B	m+0(FP),G
J	40(G),$0;T	ac;a9:X	D,D
A D,r0+16(FP)
d
aa:A	72a,D
A D,r0+16(FP)
d
ab:B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$9133838,L;A$112,G;A$9077782,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$37,L;A$524325,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;Z	ad;ac:X	D,D
A D,r0+16(FP)
d
ad:X	D,D
A D,r0+16(FP)
d
ae:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);AR	D,D

TEXT ·Fn17847(SB),$152-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);I	G,G;T	a0;X	D,D;U	ad;a0:I	M,M;T	a1;X	D,D;U	ad;a1:B	32(D),F;C	40(L),H;A(H)(F*1),H;I	H,H;T	a2;X	D,D;U	ad;a2:C	44(L),N;A(N)(F*1),Q;I	Q,Q;T	a3;X	D,D;U	ad;a3:
B	D,m+0(FP)
A	L,l0+8(FP)
A	H,92a;A	N,124a;C	28(L),Q;A	Q,120a;l$-16,(F)(Q*1);C	12(H),K;A	K,116a;A(K)(F*1),O;X	S,S;U	a5;a4:A	116a,K;A	D,(H)(K*1)
A	l0+8(FP),L
A	124a,N;A	120a,Q;B	H,F;A	D,O;A	108a,M;A	104a,S;A	100a,G
B	m+0(FP),D
A	92a,H;a5:B	F,136a;C	16(H),Y;A	Y,112a;A(Y)(F*1),c;I	O,O;Z	a7;A	M,84a;J	M,O;AI	O,M;I	M,M;Z	a6;A	O,80a;A	M,88a;A	G,76a;A	S,72a;W$8,H;A(F)(H*1),F;W	c,F;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB)
B	m+0(FP),D
A	76a,G;B	136a,F
A	l0+8(FP),L
A	92a,H;A	88a,M;A	124a,N;A	120a,Q;A	116a,K;A	80a,O;A	72a,S;A	112a,Y;a6:A(Y)(F*1),c;W	M,c;A	c,(F)(Y*1);t	M,(F)(K*1);W	M,S;A	84a,Q;J	Q,O;AJ	aa;W	M,G;t	M,Q;A	Q,M;a7:A	M,108a;A	c,68a;A	S,104a;A	G,100a;C	8(H),G;A	G,96a;C(M)(c*1),D;C	4095(D),D;A	H,H;B	H,128a;A(F)(G*1),G;A	G,60a;A$4096,L;A D,(f);A L,4a;P ·gcasmH25(SB);E 8a,D;u$12,D;B	136a,G;B	128a,F;A(F)(G*1),H;J	H,D;AV	a8
B	m+0(FP),F
A	60a,D;A	68a,c;B	G,H;U	a9;a8:A	D,64a;A	60a,L;A	D,G;A$9130532,M;A$97,H
B	m+0(FP),D
B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18828(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	af;I	D,D;Z	ae;B	32(F),H;B	128a,N;A	64a,Q;A	Q,(H)(N*1);A	96a,N;A	D,(H)(N*1);A	112a,N;A(N)(H*1),c;a9:A	124a,N;A(H)(N*1),L;C(D)(c*1),G;B	F,D;A	108a,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17207(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	af;B	32(F),H;I	D,D;AG	a4;U	ab;aa:A	S,D;U	ad;ab:A	124a,G;A(G)(H*1),G;C	32(G),F;A(F)(H*1),F
A	l0+8(FP),L
W$32,L;A	F,(H)(L*1);W$28,G;A(G)(H*1),G;l$15,G;A	120a,F;AD	G,(H)(F*1);I	D,D;AV	ac;A	104a,D;U	ad;ac:A	104a,G;I	G,G;AI	G,D;ad:
A D,r0+24(FP)
d
ae:X	D,D
A D,r0+24(FP)
d
af:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn1813(SB),$88-12
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),F;A	96(D),H;A	F,N;t	H,F;J	F,$65536;AK	a0;P Hp6(SB);U	an;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	N,76a;B	32(D),F;C-16(N),H;A	H,80(D);C	64(L),H;A	H,72a;A(H)(F*1),H;A(H)(F*1),L;A$8549002,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15437(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a7;B	32(F),H;I	D,D;Z	a1;C	12(D),M;A(M)(H*1),M;I	M,M;T	a2;a1:A	76a,M;C-2(M),N;r$0,(H)(N*1);X	D,D;U	a3;a2:A	76a,G;W$-2,G;A	D,L;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn449(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a7;B	32(F),H;A	76a,M;a3:
A	l0+8(FP),N
C	56(N),Q;A(Q)(H*1),K;J	D,K;Z	a6;I	D,D;Z	a5;I	K,K;Z	a4;A	D,G;U	al;a4:X	G,G;U	a8;a5:X	G,G;U	a8;a6:A$1,G;U	a8;a7:
d
a8:I	G,G;T	ae;A	D,64a;C	60(N),G;A(G)(H*1),K;J	K,$-1;Z	a9;n	K;A	K,(H)(G*1);a9:A	Q,68a;A(Q)(H*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
J	40(D),$0;T	a7
A	l0+8(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn13313(SB)
B	m+0(FP),D
J	40(D),$0;T	a7
A	l0+8(FP),L
X	G,G;A	G,M;A	G,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13253(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),F;A	72a,H;A(H)(F*1),H;A(H)(F*1),L;A$8549002,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15437(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a7;B	32(F),H;I	D,D;Z	ab;C	12(D),M;A(M)(H*1),M;I	M,M;Z	ab;A	76a,G;y	G;A	D,L;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn449(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a7;I	D,D;T	aa;B	32(F),H;A	76a,M;X	D,D;X	G,G;U	ac;aa:A	D,60a
A	l0+8(FP),L
A	D,G;X	M,M;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn1807(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;A	60a,L;B D,(f);A L,8a;P ·gcasmFwdFn11471(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a7;B	32(G),H;B	G,F;A	76a,M;A	60a,G;U	ac;ab:A	76a,M;C-1(M),N;r$0,(H)(N*1);X	D,D;X	G,G;ac:A	68a,N;A	D,(H)(N*1);C-1(M),N;R(H)(N*1),N;J	N,$1;Z	ad;A	64a,D;U	ae;ad:B	·_consts+144(SB),N;q	N,H;E(H),H;B	64(F),N;g	N,H;z	aj;B	56(F),N;w$4,H;B(H)(N*1),D;B	8(H)(N*1),H;B	Ty4(SB),L;g	D,L;T	ai;B(H),M;B	F,D;A	G,L;B	H,F;k$-32;P	M;k$32
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;A	64a,D
B	m+0(FP),F
A	76a,M;ae:C-2(M),N;R(H)(N*1),N;J	N,$1;T	af;B	·_consts+144(SB),N;q	N,H;E(H),H;B	64(F),N;g	N,H;z	ah;B	56(F),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),H;B	Ty4(SB),L;g	Q,L;T	ag;B(H),G;A	D,L;B	F,D;B	H,F;k$-32;P	G;k$32
B	m+0(FP),G
J	40(G),$0;T	a7;B	G,F;A	76a,M;af:A	M,80(F)
d
ag:B	Q,D;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:B	Ty3(SB),G;P	Tsig(SB);aj:P	Tbnd(SB);ak:n	D;n	K;al:A	D,O;R(O)(H*1),O;A	K,S;R(S)(H*1),S;J	S,O;T	am;I	O,O;T	ak;A	G,D;A$1,G;U	a8;am:A	G,D;X	G,G;U	a8;an:U	an

TEXT ·Fn18580(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),F;A	80(D),H;C-16(H),M;A	M,80(D);C-4(H),M;A$0,(F)(M*1);I	L,L;T	a0;X	F,F;U	af;a0:C	12(L),N;A(N)(F*1),N;I	N,N;T	a1;C	52(L),Q;A(Q)(F*1),Q;I	Q,Q;Z	ae;a1:C	48(L),Q;A(Q)(F*1),Q;I	Q,Q;T	a2;A	N,F;U	af;a2:C	24(L),N;A(N)(F*1),Q;A(Q)(F*1),Q;J	Q,$1;T	ad;C	16(L),K;A(K)(F*1),F;J	Q,$1;T	ac;I	F,F;T	af
B	D,m+0(FP)
A	H,48a;A	M,68a;A	N,64a;A	K,60a;C-4(H),F;A	L,G;A	F,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn18560(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	aa;B	32(F),G;I	D,D;T	a3;A	68a,Q;X	H,H;U	a7;a3:A	64a,H;A(H)(G*1),M;A(M)(G*1),M;J	M,$1;T	a6;A	60a,M;A(M)(G*1),N;I	N,N;T	a4;A	68a,Q;A(Q)(G*1),K;W$12,K;A(K)(G*1),N;A	N,(G)(M*1);A$0,(G)(K*1);U	a5;a4:A	68a,Q;a5:A(H)(G*1),H;A(H)(G*1),H;J	H,$1;A$0,H;Ad	N,H;U	a7;a6:A	68a,Q;X	H,H;a7:A(Q)(G*1),L;I	L,L;T	a8;B	F,D;A	H,F;A	48a,H;U	af;a8:C	20(L),M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);J	N,$1;AJ	a9;B	F,D;A	H,F;A	48a,H;U	af;a9:A	L,56a;A	H,52a;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn18565(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;A	56a,M;C	40(M),F;A$17,L;A	M,G;A	F,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18789(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;B	32(D),G;A	56a,F;W$24,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn19031(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;B	32(D),F;A	56a,H;W$28,H;A(H)(F*1),L;A$11585,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19451(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;A	56a,L;A$9133819,G;A$1769,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
J	40(F),$0;Z	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:B	F,D;A	48a,H;A	52a,F;U	af;ac:X	F,F;U	af;ad:X	F,F;U	af;ae:X	F,F;af:A	H,80(D);A	F,D
A D,r0+16(FP)
d

TEXT ·Fn18595(SB),$64-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),N;A	96(D),Q;A	N,K;t	Q,N;B	32(D),Q;J	N,$65536;AK	a0;P Hp6(SB);U	ah;a0:C-32(K),N;A	N,80(D);I	L,L;T	a1;X	G,G;U	ac;a1:
B	D,m+0(FP)
C	48(L),O;A(Q)(O*1),S;I	S,S;Z	a5;A	N,52a;C-112(K),H;A	H,80(D);C-80(K),H;C-64(K),S;A$-1,(Q)(S*1);C-68(K),S;A	M,(Q)(S*1);C-72(K),M;A	G,(Q)(M*1);C-76(K),M;A$5,(Q)(M*1);A	H,M;A$8414207,(Q)(M*1);C-100(K),M;C-84(K),S;A$0,(Q)(S*1);C-92(K),Y;B$0,(Q)(Y*1);A	M,M;B$0,(Q)(M*1);A(Q)(S*1),M;C-44(K),S;A	M,(Q)(S*1);B(Q)(Y*1),M;C-52(K),S;B	M,(Q)(S*1);C-100(K),M;B(M)(Q*1),M;W$-60,K;B	M,(Q)(K*1);A(O)(Q*1),M;I	M,M;Z	a3;C	56(L),K;n(Q)(K*1);C	52(L),K;W$48,M;A(M)(Q*1),M;A(K)(Q*1),L;I	M,M;T	a2;A$1,G;U	a4;a2:B	64(D),Q;E	M,M;g	Q,M;z	ag;B	56(D),Q;w$4,M;B(M)(Q*1),K;B	8(M)(Q*1),F;B	Ty1(SB),M;g	K,M;T	af;B(F),M;A	H,G;k$-24;P	M;k$24
B	m+0(FP),H
J	40(H),$0;T	a9;A	52a,N;A	D,G;B	H,D;U	a4;a3:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;A$9133819,L;A$2368,G;A$8569366,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;A$6,L;A$163,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;T	a9;B	F,D;A	52a,N;X	G,G;a4:A	N,80(D);U	ac;a5:I	M,M;AK	a6;X	G,G;U	ac;a6:C	8(L),N;A(N)(Q*1),N;I	N,N;T	a7;X	G,G;U	ac;a7:W$92,N;A(N)(Q*1),N;I	N,N;T	a8;X	G,G;U	ac;a8:B	64(D),Q;E	N,N;g	Q,N;z	ae;B	56(D),Q;w$4,N;B(N)(Q*1),K;B	8(N)(Q*1),F;B	Ty6(SB),N;g	K,N;T	ad;B(F),N;A	G,H;A$9,G;k$-24;P	N;k$24
B	m+0(FP),N
J	40(N),$0;Z	aa;a9:X	D,D
A D,r0+24(FP)
d
aa:I	D,D;AG	ab;B	N,D;X	G,G;U	ac;ab:B	N,D;A$1,G;ac:W$32,80(D);A	G,D
A D,r0+24(FP)
d
ad:B	K,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:B	K,D;B	M,L;B	Ty3(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:U	ah

TEXT ·Fn18617(SB),$88-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AS	AL,(D);I	L,L;Z	ac;B	32(D),F;A	L,N;R(F)(N*1),N;AF$3,N;AB	ac;I	G,G;T	a0;A$-1,D;U	a9;a0:
A	M,l2+16(FP)
A	H,l3+20(FP)
A	G,N;B	N,72a;A(N)(F*1),Q;I	Q,Q;Z	a1;X	G,G;U	a2;a1:
A	L,l0+8(FP)
B D,(f);P ·gcasmFwdFn18566(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	ad;B	32(G),F;B	72a,H;A	D,(F)(H*1);I	D,D;Z	ab
A	l0+8(FP),L
A	D,Q;A	Q,G
B	m+0(FP),D
a2:A	G,56a;A	Q,68a;C	16(L),H;A(H)(F*1),L;A	L,64a;X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn18438(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;I	D,D;Z	a5;A	D,60a;A	64a,L;A	D,G
A	l2+16(FP),M
A	l3+20(FP),H
B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18444(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ad;I	D,D;T	a3;A	60a,D;U	a5;a3:A	68a,L;I	L,L;Z	a4;A	64a,G;I	G,G;Z	a4;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn18562(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;I	D,D;T	a6;a4:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A$9133552,L;A$65,G;A$8412346,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A$6,L;A$786691,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A	60a,D
B	m+0(FP),F
a5:A	64a,L;A	D,G;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn18439(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;B	32(D),G;X	F,F;U	a7;a6:B	32(F),G;A	68a,L;C	52(L),H;A	60a,M;A	M,(G)(H*1);B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn18418(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;B	32(D),G;A	60a,F;a7:I	F,F;T	aa;A	56a,L;I	L,L;T	a8;X	D,D;U	a9;a8:B	72a,F;A$0,(G)(F*1);B D,(f);A L,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),G
J	40(G),$0;T	ad;X	D,D;a9:
A D,r0+24(FP)
d
aa:A$1,D
A D,r0+24(FP)
d
ab:B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A$9126013,L;A$325,G;A$9141852,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A$6,L;A$524294,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;T	ad;A$-1,D
A D,r0+24(FP)
d
ac:B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A$9126013,L;A$314,G;A$9141852,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A$6,L;A$150,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;Z	ae;ad:X	D,D
A D,r0+24(FP)
d
ae:A$-2,D
A D,r0+24(FP)
d

TEXT ·Fn19124(SB),$80-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;I	H,H;Z	a0;J	G,$4;AH	a0;A	L,H;j(F)(H*1),H;C	2(L),N;A	N,N;R(F)(N*1),N;X$48111,H;X$191,N;AD	N,H;I	H,H;T	a0
A	L,l0+8(FP)
A	M,l2+16(FP)
B	F,64a;C-3(G),M;A	M,52a;C(G)(L*1),F;C-3(F),F;A	F,F;B	F,56a;C	3(L),G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);B	56a,F;B	64a,H;r$0,(H)(F*1);B	H,F
A	l0+8(FP),L
A	l2+16(FP),M
A	52a,G;a0:AF$1,M;AH	ae;AF$2,M;AB	a1;X	D,D;U	aa;a1:X	D,D;U	a3;a2:A	H,D;a3:C(D)(L*1),H;A	H,H;R(F)(H*1),M;J	M,$10;Z	a7;J	M,$13;Z	a7;AC	DIB,M;J	M,$127;AM	a4;B	·_consts+944(SB),N;C(N)(M*2),M;A	M,M;j(F)(M*1),M;AF$6,M;Ak	DIB;R	DIB,M;U	a5;a4:X	M,M;a5:I	M,M;Z	a6;r$32,(F)(H*1);a6:C	1(D),H;J	G,H;T	a2;U	a8;a7:C(D)(L*1),G;A	G,G;AU$10,(F)(G*1);n	D
A D,r0+24(FP)
d
a8:A	G,D;U	a7;a9:A	H,D;aa:C(D)(L*1),H;A	H,H;AQ(H)(F*1),M;AC(M),M;J	M,$127;AM	ab;B	·_consts+944(SB),N;C(N)(M*2),M;A	M,M;j(F)(M*1),M;AF$10,M;Ak	DIB;R	DIB,M;U	ac;ab:X	M,M;ac:I	M,M;Z	a7;R(F)(H*1),H;J	H,$10;Z	a7;J	H,$13;Z	a7;C	1(D),H;J	G,H;T	a9;U	a8;ad:y	G;ae:C(G)(L*1),H;A	H,H;q	F,H;AC(H),H;J	H,$32;AG	af;I	G,G;AG	ad;A$-1,G;af:C	1(G),D;U	a7

TEXT ·Fn19197(SB),$104-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	12(L),N;A	N,N;B	N,88a;A(N)(F*1),Q;I	Q,Q;T	a1;B D,(f);P ·gcasmFwdFn19435(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	am;B	32(G),F;I	D,D;Z	a0;C	24(D),H;A$11812,(F)(H*1);I	D,D;a0:B	88a,H;A	D,(F)(H*1);Z	a5
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),M
B	88a,N;A	D,Q
B	m+0(FP),D
a1:I	Q,Q;T	a2;A$-1,Q;U	a3;a2:A	Q,Q;A(F)(Q*1),Q;a3:A	Q,76a;I	Q,Q;AJ	a4;X	L,L;U	ao;a4:X	L,L;U	a7;a5:X	D,D;a6:
A D,r0+24(FP)
d
a7:A	L,60a;A(F)(N*1),L;X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19448(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	am;I	D,D;T	a8;X	D,D;U	a6;a8:A	60a,D;a9:A	D,80a;B	F,D
A	l1+12(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn19055(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	am;I	D,D;T	aa;B	32(G),F;U	ac;aa:A	D,56a;B	G,D;A$24362176,L;B D,(f);A L,8a;P ·gcasmFwdFn17099(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	am;B	32(G),F;I	D,D;Z	ac;A	D,72a;A	D,H;A	56a,M;A	M,(F)(H*1);B	G,D;A$24126376,L;B D,(f);A L,8a;P ·gcasmFwdFn17099(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	am;A	D,68a;I	D,D;Z	ab;B	32(G),F;A	72a,H;W$4,H;A(H)(F*1),L;A	D,F;B	G,D;A	F,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19448(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	am;I	D,D;T	ad;B	F,G;ab:B	G,D;A	72a,L;A$24362176,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17094(SB)
B	m+0(FP),D
J	40(D),$0;T	am;A	68a,L;B D,(f);A L,8a;P ·gcasmFwdFn17124(SB)
B	m+0(FP),D
J	40(D),$0;T	am;B	32(D),F;B	D,G;ac:X	D,D;U	ae;ad:B	F,D;A	68a,L
A	l2+16(FP),G
A	l3+20(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17036(SB)
B	m+0(FP),D
J	40(D),$0;T	am;B	32(D),F;B	D,G;A	72a,D;ae:I	D,D;T	ah;A	80a,G;A	76a,L;J	G,L;Z	af;X	D,D;U	a6;af:B	88a,G;A(F)(G*1),G;I	G,G;Z	ag;A	G,L;A(F)(L*1),H;I	H,H;Z	ag;C-1(H),M;A	M,(F)(L*1);W$8,G;A(F)(G*1),L;I	L,L;Aq	BL;R	BL,L;J	H,$3;SETLT	SIB;R	SIB,H;AD	H,L;A	L,(F)(G*1);ag:X	D,D;U	a6;ah:A	D,64a;B	88a,H;A(F)(H*1),M;I	M,M;T	ai;X	F,F;U	al;ai:A	80a,N;I	N,N;AK	aj;X	F,F;U	al;aj:A	M,Q;A(F)(Q*1),Q;J	Q,N;AG	ak;X	F,F;U	al;ak:W$4,M;A(F)(M*1),M;C(M)(N*4),M;A	M,M;A(F)(M*1),F;al:B	G,D;A	F,L;B D,(f);A L,8a;P ·gcasmFwdFn19961(SB)
B	m+0(FP),D
J	40(D),$0;T	am;B	32(D),F;B	88a,H;A(H)(F*1),L;A	80a,G;A	64a,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19454(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	am;A$1,D;U	a6;am:X	D,D
A D,r0+24(FP)
d
an:B	G,D;A	L,G
A	l2+16(FP),M
B	88a,N;A	76a,Q;A	F,L;B	H,F
A	l3+20(FP),H
ao:A	L,84a;A(F)(N*1),K;I	K,K;T	ap;X	F,F;U	as;ap:I	L,L;AK	aq;X	F,F;U	as;aq:A	K,O;A(F)(O*1),O;J	O,L;AG	ar;X	F,F;U	as;ar:W$4,K;A(F)(K*1),K;C(K)(L*4),K;A	K,K;A(K)(F*1),F;as:A	F,L;B D,(f);A L,8a;P ·gcasmFwdFn19815(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	am;A	D,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn19065(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	am
A	l1+12(FP),L
J	D,L;Z	at;A	84a,F;n	F;B	32(G),H;A	76a,M;J	M,F;T	an;B	G,D;B	88a,N;B	H,F;A	M,L;U	a7;at:B	G,F;A	84a,D;U	a9

TEXT ·Fn19224(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;C-16(M),H;A	H,80(D);C	4(L),H;A(H)(F*1),N;I	N,N;T	a0;X	G,G;U	aa;a0:C	4(N),Q;A(Q)(F*1),Q;A(Q)(F*1),Q;J	Q,$1;Z	a1;X	G,G;U	aa;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,52a;A	H,68a;C-4(M),H;A	H,64a;A	G,(F)(H*1);C-8(M),H;A	H,60a;A	N,(F)(H*1);A	N,H;A(H)(F*1),L;W$-8,M;A	M,56a;A$11832,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19016(SB)
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F;A	68a,H;A(H)(F*1),N;I	N,N;T	a2;A	52a,M;X	G,G;U	aa;a2:C	20(N),Q;A(Q)(F*1),Q;A(Q)(F*1),Q;J	Q,$1;Z	a3;A	52a,M;X	G,G;U	aa;a3:C	16(N),H;A	60a,Q;A	H,(F)(Q*1);A	64a,H
A	l1+12(FP),Q
A	Q,(F)(H*1);C	16(N),H;A(H)(F*1),L;A$11832,G;A	56a,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19016(SB)
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F;A	68a,H;A(H)(F*1),N;I	N,N;T	a4;A	52a,M;X	G,G;U	aa;a4:C	36(N),Q;A(Q)(F*1),Q;A(Q)(F*1),Q;J	Q,$1;Z	a5;A	52a,M;X	G,G;U	aa;a5:C	32(N),H;A	60a,Q;A	H,(F)(Q*1);A	64a,H
A	l1+12(FP),Q
A	Q,(F)(H*1);C	32(N),H;A(H)(F*1),L;A$11832,G;A	56a,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19016(SB)
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F;A	68a,H;A(H)(F*1),H;I	H,H;T	a6;A	52a,M;X	G,G;U	aa;a6:C	52(H),N;A(N)(F*1),N;A(N)(F*1),N;J	N,$1;Z	a7;A	52a,M;X	G,G;U	aa;a7:C	48(H),N;A	60a,Q;A	N,(F)(Q*1);A	64a,N
A	l1+12(FP),Q
A	Q,(F)(N*1);W$48,H;A(H)(F*1),L;A$11832,G;A	56a,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19016(SB)
B	m+0(FP),F
J	40(F),$0;Z	a9;a8:X	D,D
A D,r0+16(FP)
d
a9:B	F,D;A	52a,M;A$1,G;aa:A	M,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn19348(SB),$96-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),G;A	80(D),F;A	F,56a;C-16(F),L;A	L,80(D);C-4(F),L;A	L,84a;A$0,(G)(L*1);C-8(F),L;A	L,80a;A$0,(G)(L*1);W$-12,F;A	F,76a;A$0,(G)(F*1);B D,(f);P ·gcasmFwdFn19435(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	ah;A	D,68a;I	D,D;Z	a0;B	32(G),F;C	24(D),L;A$11896,(F)(L*1);a0:B	G,D;B D,(f);P ·gcasmFwdFn19435(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	ah;A	D,64a;I	D,D;Z	a1;B	32(G),F;C	24(D),L;A$11896,(F)(L*1);a1:B	G,D;B D,(f);P ·gcasmFwdFn19435(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	ah;B	32(G),F;I	D,D;Z	a2;C	24(D),N;A$11896,(F)(N*1);a2:A	D,60a
A	l0+8(FP),L
I	L,L;T	a3;A	68a,N;X	F,F;U	ag;a3:A	68a,N;I	N,N;T	a4;X	F,F;U	ag;a4:A	64a,M;I	M,M;T	a5;X	F,F;U	ag;a5:I	D,D;T	a6;X	F,F;U	ag;a6:A	56a,Q;J	Q,$8;Z	a7;C-8(Q),K;C	16(L),O;A(O)(F*1),O;A	K,K;A	O,(F)(K*1);a7:J	Q,$12;Z	a8;C-12(Q),K;C	20(L),O;A(O)(F*1),O;A	K,K;A	O,(F)(K*1);a8:J	Q,$4;Z	a9;C-4(Q),K;C	24(L),O;A(O)(F*1),O;A	K,K;A	O,(F)(K*1);a9:A	D,H;B	G,D;A	N,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn19384(SB)
B	m+0(FP),D
J	40(D),$0;T	ah;B	32(D),F;A	80a,N;A(N)(F*1),H
A	l1+12(FP),L
A	l2+16(FP),G
A$8768921,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18891(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	aa;B	F,G;A	68a,N;X	F,F;U	ag;aa:B	32(F),N;A	76a,Q;A(Q)(N*1),H;B	F,D
A	l1+12(FP),L
A	l2+16(FP),G
A$8996497,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18891(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	ab;B	F,G;A	68a,N;X	F,F;U	ag;ab:
A	l3+20(FP),N
I	N,N;Z	af;B	32(F),N;A	84a,Q;A(Q)(N*1),H;I	H,H;Z	af;B	F,D
A	l1+12(FP),L
A	l2+16(FP),G
A$9106488,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18891(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	ac;B	F,G;A	68a,N;X	F,F;U	ag;ac:B	F,D
A	l1+12(FP),L
A	l2+16(FP),G
A$27910832,M;A	68a,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18892(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	ad;B	F,G;A	68a,N;X	F,F;U	ag;ad:B	F,D
A	l1+12(FP),L
A	l2+16(FP),G
A$27910880,M;A	64a,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18892(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	ae;B	F,G;A	68a,N;X	F,F;U	ag;ae:B	F,D
A	l1+12(FP),L
A	l2+16(FP),G
A$27910928,M;A	60a,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18892(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ah;I	D,D;T	af;B	F,G;A	68a,N;X	F,F;U	ag;af:B	F,G;A	68a,N;A$1,F;ag:A	F,72a;B	G,D;A	N,L;B D,(f);A L,8a;P ·gcasmFwdFn19439(SB)
B	m+0(FP),D
J	40(D),$0;T	ah;A	64a,L;B D,(f);A L,8a;P ·gcasmFwdFn19439(SB)
B	m+0(FP),D
J	40(D),$0;T	ah;A	60a,L;B D,(f);A L,8a;P ·gcasmFwdFn19439(SB)
B	m+0(FP),G
J	40(G),$0;Z	ai;ah:X	D,D
A D,r0+24(FP)
d
ai:A	56a,F;A	F,80(G);A	72a,D
A D,r0+24(FP)
d

TEXT ·Fn1954(SB),$120-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn1942(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a5;A	D,64a
A	l0+8(FP),L
A	D,M;B	G,D
A	l1+12(FP),G
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn1943(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a5;B	32(F),H
A	l2+16(FP),N
A	N,N;A	D,(H)(N*1);I	D,D;T	a6
A	l0+8(FP),Q
C	8(Q),K;A(K)(H*1),G;C	16(Q),O;A(O)(H*1),S;J	S,G;T	a7;A	D,60a;B	N,96a;A	K,84a;A	O,80a;C	12(Q),S;A	S,76a;A(S)(H*1),Y;A	Y,c;v$5,Y;W	c,Y;J	G,Y;AM	a0;A	G,68a;A	Q,M;B	M,88a;A(M)(H*1),L;A	G,H;u$6,H;B	F,D;A	H,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a5;B	32(F),H;B	88a,M;A	D,(H)(M*1)
A	l0+8(FP),M
W$4,M;A	M,72a;A(M)(H*1),L;A	68a,G;A	G,H;u$3,H;B	F,D;A	H,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a5;B	32(F),H;A	68a,N;W	N,N;A	80a,Q;A	N,(H)(Q*1);A	72a,N;A	D,(H)(N*1);A	60a,D;B	96a,N
A	l0+8(FP),Q
A	84a,K;A	80a,O;A	76a,S;a0:A(H)(O*1),M;A	M,Y;u$2,Y;I	Y,Y;Z	a1;B	H,104a;A	M,56a;C	4(Q),N;A(H)(N*1),L;B	F,D;A$255,G;A	Y,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);A	60a,D;B	104a,H;A	56a,M;B	96a,N
A	l0+8(FP),Q
A	84a,K;A	80a,O;A	76a,S;a1:A(H)(O*1),G;C	20(Q),F;A	G,(H)(F*1);A(H)(S*1),G;I	G,G;Z	a4;A	Q,F;A(H)(K*1),L;y	M;A(H)(F*1),F;J	L,G;T	a2;C	28(F),G;X	F,F;U	ah;a2:C	8(F),G;R(H)(G*1),G;I	G,G;T	a3;X	G,G;U	ab;a3:X	G,G;U	aa;a4:A$0,(H)(K*1);U	a9;a5:X	D,D
A D,r0+24(FP)
d
a6:Aq	CL;R	CL,D
A D,r0+24(FP)
d
a7:A	Q,F;u$5,G;W(H)(F*1),G;C	12(G),F;A	64a,L;A	L,(H)(F*1);C	4(Q),F;A(H)(F*1),F;A(H)(O*1),M;y	M;l	L,M;C(F)(M*4),F;A	F,F;A(H)(F*1),L;C	28(G),M;A	L,(H)(M*1);A(H)(K*1),L;A	L,(H)(F*1)
A	l1+12(FP),F
A	F,L;A(H)(L*1),L;C	4(F),M;A(H)(M*1),M;W$8,F;A(H)(F*1),F;C	8(G),O;A	F,(H)(O*1);C	4(G),O;A	M,(H)(O*1);A	G,M;A	L,(H)(M*1);I$65280,F;Z	a8;A	L,F;n(H)(F*1);a8:C	24(G),F;A$1,(H)(F*1);A	G,(H)(N*1);n(H)(K*1);C	12(Q),G;n(H)(G*1);I	D,D;U	a6;a9:A(H)(K*1),G;U	a7;aa:C	4(Q),L;A(H)(L*1),L;C	12(F),S;A	S,S;A(S)(H*1),S;l	M,S;C(L)(S*4),L;A	L,L;A(L)(H*1),S;C	28(F),Y;A	Y,Y;A	S,(H)(Y*1);A	G,(H)(L*1);n	G;A(H)(K*1),L;J	L,G;z	a9;C	40(F),S;A	S,S;R(H)(S*1),S;W$32,F;I	S,S;T	aa;ab:C	1(G),S;J	L,S;z	ac;C	32(F),Y;U	ae;ac:A	G,(H)(K*1);U	a9;ad:W$32,Y;ae:C	8(Y),c;A	c,c;R(H)(c*1),c;I	c,c;Z	af;C	8(Y),c;B(H)(c*1),c;C	8(F),L;B	c,(H)(L*1);C	24(Y),c;B(H)(c*1),c;C	24(F),L;B	c,(H)(L*1);C	16(Y),c;B(H)(c*1),c;C	16(F),L;B	c,(H)(L*1);A	Y,c;B(H)(c*1),c;A	F,L;B	c,(H)(L*1);C	4(Q),c;A(H)(c*1),c;C	12(F),L;A(H)(L*1),L;l	M,L;C(c)(L*4),c;C	28(F),L;A	c,c;A(H)(c*1),D;A	D,(H)(L*1);A	G,(H)(c*1);A(H)(K*1),L;W$32,F;n	G;A	60a,D;af:n	S;J	L,S;AM	ad;U	ac;ag:W$32,G;ah:C	4(Q),L;A(H)(L*1),L;C-16(G),S;A	S,S;A(S)(H*1),S;l	M,S;C(L)(S*4),L;A	L,L;A(L)(H*1),S;A	G,Y;A	S,(H)(Y*1);A	F,(H)(L*1);n	F;A(H)(K*1),L;J	L,F;AM	ag;U	a9

TEXT ·Fn19575(SB),$88-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;C-32(F),N;B	32(D),Q;A	N,80(D);I	G,G;T	a0;A$-1,K;U	a1;a0:A	G,K;A(Q)(K*1),K;a1:I	K,K;AJ	ao;I	G,G;T	a2;X	K,K;U	a4;a2:A	G,K;A(K)(Q*1),K;I	K,K;AG	a3;X	K,K;U	a4;a3:C	4(G),K;A(Q)(K*1),K;A(K)(Q*1),K;a4:
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	F,56a;A	N,72a;A	K,64a;A	K,O;A(O)(Q*1),O;I	O,O;Z	a5;A	M,L;A	O,G;A	H,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19576(SB)
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),Q
A	l1+12(FP),G
A	56a,F
A	l3+20(FP),H
A	l2+16(FP),M
A	72a,N;A	64a,K;a5:C	4(K),O;A(O)(Q*1),O;I	O,O;Z	a6;A	M,L;A$8561035,G;A	O,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn19577(SB)
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),Q
A	l1+12(FP),G
A	56a,F
A	l3+20(FP),H
A	l2+16(FP),M
A	72a,N;A	64a,K;a6:W$8,K;A(Q)(K*1),O;I	O,O;T	a7;I	G,G;U	a8;a7:A	K,76a;C-12(F),N;A$9844351,(Q)(N*1);C-16(F),N;A	H,(Q)(N*1);W$-16,F;A	M,L;A$9792269,G;A	F,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17237(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),F;A	76a,H;A(H)(F*1),G
A	l2+16(FP),L
A	l3+20(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19803(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),Q
A	l1+12(FP),F
I	F,F;A	F,G;A	56a,F
A	l3+20(FP),H
A	l2+16(FP),M
A	72a,N;a8:T	a9;A$-1,Q;U	aa;a9:A	G,K;A(Q)(K*1),Q;aa:J	Q,$2;AV	ao;A$1,L;U	ad;ab:X	D,D
A D,r0+24(FP)
d
ac:
A	l2+16(FP),M
A	H,L;ad:A	L,60a;A	M,L;A$9843598,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17213(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),F
A	l1+12(FP),N
I	N,N;T	ae;A	60a,Q;X	K,K;U	ah;ae:A	60a,Q;I	Q,Q;AK	af;X	K,K;U	ah;af:A	N,K;A(K)(F*1),K;J	K,Q;AG	ag;X	K,K;U	ah;ag:C	4(N),K;A(F)(K*1),K;C(K)(Q*4),K;A	K,K;A(K)(F*1),K;ah:A	K,68a;A	K,O;A(O)(F*1),G;I	G,G;Z	ai
A	l2+16(FP),L
A	l3+20(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19576(SB)
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),F
A	l1+12(FP),N
A	60a,Q;A	68a,K;ai:C	4(K),O;A(O)(F*1),M;I	M,M;Z	aj
A	l2+16(FP),L
A$8561035,G
A	l3+20(FP),H
B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn19577(SB)
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),F
A	l1+12(FP),N
A	60a,Q;A	68a,K;aj:C	8(K),H;A(F)(H*1),K;I	K,K;T	ak;I	N,N;U	al;ak:A	H,76a;A	56a,H;W$-28,H;A$9844351,(F)(H*1);A	72a,M;A	M,H
A	l3+20(FP),N
A	N,(F)(H*1)
A	l2+16(FP),L
A$9792269,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17237(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),F;A	76a,H;A(H)(F*1),G
A	l2+16(FP),L
A	l3+20(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19803(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),F
A	l1+12(FP),H
I	H,H;A	H,N;A	60a,Q;al:T	am;A$-1,F;U	an;am:A	N,H;A(F)(H*1),F;an:C	1(Q),H;J	F,H;AG	ac;A	56a,F;ao:A	F,80(D);A$1,D
A D,r0+24(FP)
d

TEXT ·Fn19660(SB),$88-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),G;A	G,52a;W$-16,G;A	G,68a;A	G,80(D);A$24354640,L;B D,(f);A L,8a;P ·gcasmFwdFn17099(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;I	D,D;Z	a2;B	32(G),F
A	l2+16(FP),H
I	H,H;T	a0;A$-1,M;U	a1;a0:A	H,M;A(M)(F*1),M;a1:I	M,M;AJ	a3;A	D,64a;I	H,H;A$0,L;U	a6;a2:B	G,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;A$9123054,L;A$67,G;A$9206531,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;A$34,L;A$524301,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;T	a4;B	F,G;X	D,D;a3:A	52a,F;A	F,80(G)
A D,r0+24(FP)
d
a4:X	D,D
A D,r0+24(FP)
d
a5:I	M,M;A	64a,D;B	F,G;A	Q,L;B	H,F;A	M,H;a6:A	L,60a;T	a7;X	M,M;U	aa;a7:I	L,L;AK	a8;X	M,M;U	aa;a8:A	H,M;A(F)(M*1),M;J	M,L;AG	a9;X	M,M;U	aa;a9:C	4(H),M;A(F)(M*1),M;C(M)(L*4),M;A	M,M;A(F)(M*1),M;aa:A	M,72a;C	4(M),H;A	H,76a;A(F)(H*1),L;A	L,56a;B	G,D;A$8396815,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;I	D,D;T	ab
B	m+0(FP),D
A	72a,L;A	64a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19788(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;Z	ag;B	32(F),H
A	l2+16(FP),M
I	M,M;U	ac;ab:
B	m+0(FP),D
A	56a,L;A$8762867,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;I	D,D;T	af;A	64a,G;W$4,G
B	m+0(FP),D
A	72a,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19789(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;Z	ag;B	32(F),H
A	l2+16(FP),M
I	M,M;ac:T	ad;A$-1,N;U	ae;ad:A	M,N;A(H)(N*1),N;ae:A	60a,Q;n	Q;J	N,Q;AG	a5;B	F,G;A	64a,D;U	a3;af:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;A$9123054,L;A$79,G;A$9206531,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;A$34,L;A$106,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),F;A	76a,H;A(H)(F*1),H;A	72a,M;W$8,M;A(M)(F*1),M;A	52a,N;C-4(N),Q;A	M,(F)(Q*1);C-8(N),M;A$9358681,(F)(M*1);C-12(N),M;A	H,(F)(M*1);A	68a,G;A	G,H;A$9358730,(F)(H*1);A$4,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17926(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	D,F;ag:B	F,D;A	64a,L;A$24354640,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17094(SB)
B	m+0(FP),F
J	40(F),$0;T	a4;B	F,G;X	D,D;U	a3

TEXT ·Fn19801(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),H;A	H,60a;C-96(H),F;B	32(D),N;A	F,80(D);J	G,$4;Z	a1;J	G,$16;T	a0;C-48(H),F;A$8,G;A$40,M;U	a5;a0:A	F,Q;A	G,(N)(Q*1);C-48(H),L;A$40,G;A$9342821,M;A	F,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17239(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a2;U	a3;a1:A	L,F;R(F)(N*1),F;C	1(L),Q;R(Q)(N*1),Q;C	2(L),K;R(K)(N*1),K;C	3(L),O;R(O)(N*1),O;C-68(H),S;A	O,(N)(S*1);C-72(H),O;A	K,(N)(O*1);C-76(H),K;A	Q,(N)(K*1);C-80(H),Q;A	F,(N)(Q*1);C-48(H),L;W$-80,H;A$40,G;A$9095146,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17239(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;Z	a3;a2:X	D,D
A D,r0+16(FP)
d
a3:A	60a,L;W$-48,L;A$9127126,G;A$1111,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;A	60a,G;A	G,80(F)
A D,r0+16(FP)
d
a4:B	32(F),Q;A	68a,K;W	D,K;A	64a,M;t	D,M;A	76a,L;W$2,L;C-1(N),G;B	F,D;A	60a,H;A	K,F;B	Q,N;a5:A	L,76a;A	G,72a;A	M,64a;A	F,68a;C	1(L),Q;A	Q,Q;R(Q)(N*1),Q;A	L,K;R(K)(N*1),K;C-64(H),O;u$8,K;AD	K,Q;A	Q,(N)(O*1);W$-64,H;J	G,$1;A$9176604,N;A$9362127,Q;CMOVLHI	Q,N;A	F,L;A	M,G;A	N,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17239(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;A	72a,N;J	N,$2;AH	a6;I	D,D;AK	a4;B	F,D;U	a3;a6:B	F,D;U	a3

TEXT ·Fn19908(SB),$128-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),N;I	M,M;T	a0;A$-1,Q;U	a1;a0:A	M,Q;A(Q)(N*1),Q;a1:I	Q,Q;AJ	a2
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
I	M,M;A$0,F;A$0,Q;U	a5;a2:X	D,D;a3:
A D,r0+24(FP)
d
a4:I	K,K
A	l1+12(FP),G
A	l0+8(FP),L
A	l3+20(FP),H
A	K,M;A	O,F;A	D,Q
B	m+0(FP),D
a5:T	a6;X	K,K;U	a9;a6:I	F,F;AK	a7;X	K,K;U	a9;a7:A	M,K;A(N)(K*1),K;J	K,F;AG	a8;X	K,K;U	a9;a8:C	4(M),K;A(N)(K*1),K;C(K)(F*4),K;A	K,K;A(N)(K*1),K;a9:A	Q,76a;A	K,80a;A	F,68a;I	G,G;Z	al;C	132(H),O;R(N)(O*1),O;AF$5,O;AB	ac;C	84(L),O;A(N)(O*1),O;I	O,O;T	aa;A$-1,O;U	ab;aa:A	O,O;A(N)(O*1),O;ab:J	O,$1;Z	al;ac:C	84(L),O;A(N)(O*1),O;I	O,O;T	ad;A$-1,S;U	ae;ad:A	O,S;A(N)(S*1),S;ae:I	S,S;AJ	al;A	O,64a;A	S,56a;I	O,O;A$0,Y;U	ag;af:A	64a,O;I	O,O;B	F,D
A	l1+12(FP),G
A	68a,F
A	l0+8(FP),L
A	l2+16(FP),M
A	76a,Q;A	80a,K;A	56a,S;A	N,Y;B	H,N
A	l3+20(FP),H
ag:A	Y,60a;T	ah;X	N,N;U	ak;ah:I	Y,Y;AK	ai;X	N,N;U	ak;ai:A	O,c;A(N)(c*1),c;J	c,Y;AG	aj;X	N,N;U	ak;aj:C	4(O),c;A(N)(c*1),c;C(c)(Y*4),c;A	c,c;A(N)(c*1),N;ak:A	N,L;A	K,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19822(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ba;B	32(F),H;I	D,D;Z	b5;A	60a,N;n	N;A	56a,Q;J	Q,N;T	af;B	F,D
A	l1+12(FP),G
A	68a,F
A	l0+8(FP),L
A	l2+16(FP),M
A	76a,Q;A	80a,K;B	H,N
A	l3+20(FP),H
al:C	40(L),O;q	O,N;E(N),N;B	64(D),O;g	O,N;z	bc;B	56(D),O;w$4,N;B(O)(N*1),S;B	8(O)(N*1),N;B	Ty10(SB),O;g	S,O;T	bb;B(N),Q;A	H,G;A	K,M;B	N,F;k$-32;P	Q;k$32
B	m+0(FP),H
J	40(H),$0;T	ba;I	D,D;T	am;B	32(H),N
A	l2+16(FP),K
I	K,K;A	76a,D;U	b6;am:B	H,D
A	l0+8(FP),L
A	80a,G;A$-1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn19907(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ba;I	D,D;T	b9;B	32(F),H;A	76a,N;I	N,N;T	an
A	l2+16(FP),N
I	N,N;U	b4;an:A	80a,M;C	36(M),Q;C	36(N),K;A(K)(H*1),G;A	80(F),L;A	L,88a;C-128(L),K;A(Q)(H*1),H;A	H,100a;A	K,80(F);I	G,G;T	ao;W$-120,L;A	L,96a;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn37737(SB);B 16a,D
B	m+0(FP),D
B	32(D),G;A	88a,F;C-32(F),H;B$0,(G)(H*1);C-40(F),H;B$0,(G)(H*1);C-48(F),H;B$0,(G)(H*1);C-56(F),H;B$0,(G)(H*1);C-64(F),H;B$0,(G)(H*1);C-72(F),H;B$0,(G)(H*1);C-72(F),G;A	96a,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17483(SB);E 16a,D;I	D,D;T	ap
B	m+0(FP),D
B	32(D),H;X	G,G;U	ay;ao:W$-72,L;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17490(SB);E 16a,D;I	D,D;T	ap
B	m+0(FP),D
B	32(D),H;X	G,G;U	ay;ap:A	100a,G;I	G,G;T	aq;A	88a,L;W$-24,L;A	L,92a
B	m+0(FP),D
B D,(f);A L,8a;P ·gcasmFwdFn37737(SB);B 16a,D
B	m+0(FP),D
B	32(D),G;A	88a,F;C-80(F),H;B$0,(G)(H*1);C-88(F),H;B$0,(G)(H*1);C-96(F),H;B$0,(G)(H*1);C-104(F),H;B$0,(G)(H*1);C-112(F),H;B$0,(G)(H*1);C-120(F),H;B$0,(G)(H*1);C-120(F),G;A	92a,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17483(SB);E 16a,D;I	D,D;T	ar
B	m+0(FP),D
B	32(D),H;X	G,G;U	ay;aq:A	88a,L;W$-120,L
B	m+0(FP),D
B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17490(SB);E 16a,D;I	D,D;T	ar
B	m+0(FP),D
B	32(D),H;X	G,G;U	ay;ar:
B	m+0(FP),D
A	80(D),G;A	G,84a;C-16(G),F;A	F,72a;A	F,80(D);A	88a,L;W$-120,L;W$-8,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17481(SB);E 16a,D;I	D,D;T	as
B	m+0(FP),D
B	32(D),H;X	G,G;U	ax;as:A	88a,L;W$-72,L
B	m+0(FP),D
A	72a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn17481(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;I	D,D;T	at;B	F,D;X	G,G;U	ax;at:B	H,112a;A	84a,G;W$-8,G;B(H)(G*1),D;A	72a,G;A	G,G;An(H)(G*1),D;B	D,104a;A$86400,L;B D,(f);B L,8a;P ·gcasmH195(SB);B 16a,D;A	88a,G;J	G,$8;Z	au;C-8(G),H;IMUL3Q	$86400,D,N;B	104a,Q;An	N,Q;A	H,H;B	112a,N;A	Q,(N)(H*1);U	av;au:B	112a,N;av:J	G,$4;T	aw
B	m+0(FP),D
A$1,G;B	N,H;U	ax;aw:C-4(G),Q;A	Q,Q;A	D,(N)(Q*1)
B	m+0(FP),D
A$1,G;B	N,H;ax:A	84a,N;A	N,80(D);ay:A	88a,N;C-16(N),Q;A	Q,80(D);I	G,G;T	az;A$-2,Q;U	b2;az:C-4(N),Q;A(H)(Q*1),Q;I	Q,Q;AJ	b0;A$1,Q;U	b2;b0:C-8(N),K;A(H)(K*1),K;I	K,K;AJ	b1;A$1,Q;U	b2;b1:AD	K,Q;Aj$31,Q;b2:A	N,80(D);I	Q,Q;AG	b3
A	l2+16(FP),N
I	N,N;A	N,K;B	H,N;A	76a,D
B	m+0(FP),H
U	b6;b3:
A	l2+16(FP),N
I	N,N;B	D,F;b4:A	N,K;B	H,N;A	80a,D;B	F,H;U	b6;b5:
A	l2+16(FP),N
I	N,N;A	N,K;B	H,N;A	76a,D;B	F,H;b6:T	b7;A$-1,Q;U	b8;b7:A	K,Q;A(N)(Q*1),Q;b8:A	68a,O;n	O;J	Q,O;AG	a4;U	a3;b9:A	80a,D
A D,r0+24(FP)
d
ba:X	D,D
A D,r0+24(FP)
d
bb:B	S,D;B	O,L;B	Ty3(SB),G;P	Tsig(SB);bc:P	Tbnd(SB);AR	D,D

TEXT ·Fn20083(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
AS	AL,(D);A$44,L;A$9133150,G;A$349,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a7;I	D,D;Z	a8;B	32(F),N
A	l0+8(FP),Q
A	Q,K;B(K)(N*1),K;A	D,O;B	K,(N)(O*1);C	40(Q),K;A(K)(N*1),K;C	40(D),O;A	K,(N)(O*1);C	32(Q),K;B(K)(N*1),K;C	32(D),O;B	K,(N)(O*1);C	24(Q),K;B(K)(N*1),K;C	24(D),O;B	K,(N)(O*1);C	16(Q),K;B(K)(N*1),K;C	16(D),S;B	K,(N)(S*1);W$8,Q;B(Q)(N*1),Q;C	8(D),K;B	Q,(N)(K*1);C	4(D),Q;A(Q)(N*1),K;I	K,K;Z	a0;W$84,K;A(K)(N*1),Y;C	1(Y),c;A	c,(N)(K*1);I	Y,Y;AJ	a5;a0:A(S)(N*1),K;I	K,K;Z	a1;C	16(K),Y;A(Y)(N*1),Y;I	Y,Y;T	a1;W$40,K;n(N)(K*1);a1:C	20(D),K;A(K)(N*1),Y;I	Y,Y;Z	a2;C	16(Y),c;A(c)(N*1),c;I	c,c;T	a2;W$40,Y;n(N)(Y*1);a2:A(O)(N*1),L;I	L,L;Z	a4;A	D,60a;A	O,76a;A	S,72a;A	Q,68a;A	K,64a;C	28(D),Q;A(Q)(N*1),G;B	F,D;A$9133150,M;A$373,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18843(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a7;B	32(F),G;A	76a,H;A	D,(G)(H*1);I	D,D;T	a3;A	68a,H;A(H)(G*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn19369(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),G;A	72a,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),G;A	64a,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),F;A	76a,H;A(H)(F*1),L;A$9133150,G;A$336,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;A	60a,D
B	m+0(FP),F
A$338,G;U	a6;a3:A	60a,D
A D,r0+16(FP)
d
a4:
A D,r0+16(FP)
d
a5:A$355,G;a6:A	D,L;A	G,M;B	F,D;A$9133150,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
J	40(F),$0;Z	a8;a7:X	D,D
A D,r0+16(FP)
d
a8:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn20584(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);I	L,L;Z	a2;I	G,G;Z	a1;A	G,N;A(N)(M*1),M;I	M,M;Z	a0
B	D,m+0(FP)
A	L,l0+8(FP)
A	F,52a;A	H,68a;X	N,N;U	a5;a0:A$1,G;U	a3;a1:A$1,G;U	a3;a2:X	G,G;a3:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a4:A	D,N;A	M,G;B	F,D;A	H,M;a5:A	M,60a;A	G,64a;A	N,56a;A$8872313,L;A	M,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;I	D,D;Z	a6;A	56a,D;U	a7;a6:A	56a,F;I	F,F;T	ab;A	64a,D;a7:
B	m+0(FP),F
B	32(F),H;A	64a,M;W$20,M;A	M,N;A(N)(H*1),H;I	H,H;T	a4;I	D,D;T	a8;B	F,D;A	52a,F;A$1,G;U	a3;a8:A	52a,G;W$-4,G;A	D,L;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn18900(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ac;I	D,D;Z	aa;B	32(F),G;A	52a,L;C-4(L),H;A(H)(G*1),H;C-65(H),M;J	M,$-65;z	a9
A	l0+8(FP),M
W$232,M;A	M,M;r	SIB,(G)(M*1);B	F,D;A	L,F;A$1,G;U	a3;a9:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$9120355,L;A$193,G;A$8568363,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$57,L;A$218,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;T	ac;B	F,D;A	52a,F;X	G,G;U	a3;aa:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$9120355,L;A$193,G;A$8568363,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$57,L;A$103,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;T	ac;B	F,D;A	52a,F;X	G,G;U	a3;ab:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;A$9109330,L;A$75,G;A$8673582,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),F;A	68a,H;A	H,N;A	60a,Q;A	Q,(F)(N*1);A$57,L;A$252,G;A$9040380,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;Z	ad;ac:X	D,D
A D,r0+16(FP)
d
ad:B	F,D;A	52a,F;X	G,G;U	a3

TEXT ·Fn20908(SB),$16-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	32(M),H;A(H)(F*1),H;I	H,H;Z	a1;A	M,N;A(F)(N*1),N;C	12(N),Q;A(F)(Q*1),Q;J	Q,G;T	a0;W$24,M;C	40(N),Q;A(Q)(F*1),Q;A(F)(M*1),M;I	Q,Q;AJ	a3;A	M,4a;A	L,D;U	a5;a0:X	D,D;U	a2;a1:X	D,D;a2:
A D,r0+24(FP)
d
a3:C	24(N),G;A(F)(G*1),G;C(L)(G*1),H;C	24(M),N;B(F)(N*1),N;C(L)(G*1),Q;C	24(Q),Q;A	Q,Q;B	N,(F)(Q*1);C	16(M),N;B(N)(F*1),N;C(L)(G*1),Q;C	16(Q),Q;A	Q,Q;B	N,(F)(Q*1);C	8(M),N;B(N)(F*1),N;C(L)(G*1),G;C	8(G),G;A	G,G;B	N,(F)(G*1);A	M,G;B(F)(G*1),G;A	H,L;B	G,(F)(L*1);A$1,D;U	a2;a4:W$512,H;y	Q;A	0a,L;W$384,L;a5:A	L,0a;A	L,G;X	K,K;X	O,O;X	S,S;U	a7;a6:W$2,O;A	0a,G;a7:C(H)(O*1),Y;A	Y,Y;j(F)(Y*1),Y;J	K,$51;AG	a8;A	K,c;B	c,G;w	G,Y;W$12,K;Am	Y,S;U	ab;a8:A	L,c;A	K,M;B	M,G;B	Y,M;w	G,Y;Am	Y,S;B	S,(F)(c*1);J	K,$52;T	a9;X	K,K;X	M,M;U	aa;a9:C-64(K),S;Af	S;A	S,G;AW	G,M;W$-52,K;aa:W$8,L;B	M,S;A	4a,M;ab:J	O,$510;AH	a6;J	Q,$1;AG	a4;A	D,L;U	a3

TEXT ·Fn2129(SB),$104-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),G;C	28(L),F;A(F)(G*1),F;I	F,F;Z	a0;B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
J	40(G),$0;T	a2
d
a0:C	16(L),F;A	F,68a;A(F)(G*1),F;W$-8,F;A	F,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn1973(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;A	68a,H;A(H)(F*1),H;W$-8,H;A	H,H;A(F)(H*1),H;A(H)(F*1),H;A	H,64a;C	12(H),N;A(N)(F*1),N;I	N,N;Z	a1;C	8(H),N;A(N)(F*1),Q;I	Q,Q;Z	a7;A	N,68a;A	Q,56a;A	H,K;A(K)(F*1),K;A	K,52a;A	K,G;U	a9;a1:C	16(H),N;A(F)(N*1),N;U	a3;a2:
d
a3:J	N,$8;AM	a4;C	4(H),Q;A(F)(Q*1),Q;u$2,N;U	a5;a4:A	H,H;B	H,80a;A(F)(H*1),L;A$256,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),H;B	80a,M;A	D,(H)(M*1);A	64a,M;W$4,M;A	M,68a;A(M)(H*1),L;B	F,D;A$32,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11463(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),H;A	64a,Q;C	16(Q),K;A$8,(H)(K*1);A	68a,K;A	D,(H)(K*1);A$32,N;A	D,Q;B	F,D;B	H,F;A	64a,H;a5:I	N,N;Z	a6;B	F,88a;A	Q,L;A$255,G;A	N,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);B	88a,F;A	64a,H;a6:C	16(H),D;A(F)(D*1),D;C	20(H),G;A	D,(F)(G*1)
d
a7:B$0,(F)(N*1);C	16(H),Q;A(F)(Q*1),N;C	20(H),Q;A	N,(F)(Q*1);U	a3;a8:A	O,Q;a9:C	8(K),O;A	O,O;R(O)(F*1),S;I	S,S;Z	ac;A	K,60a;B	O,80a;C	24(K),M;A	M,M;R(M)(F*1),F;I	F,F;Z	aa;B	M,72a;C	16(K),L;B D,(f);A L,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;B	72a,H;A$0,(F)(H*1);B	80a,H;R(H)(F*1),N;I	N,N;Z	ab;A	60a,K;aa:A	K,L;B D,(f);A L,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;B	80a,H;A$0,(F)(H*1);ab:A	60a,H;C	28(H),N;A	N,N;A$-1,(F)(N*1);A	52a,G;A	68a,N;A	56a,Q;A	H,K;A	64a,H;ac:W$32,K;A	Q,O;u$5,Q;W	G,Q;J	K,Q;AH	a8;U	a7

TEXT ·Fn21711(SB),$96-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),F;C-16(F),H;B	32(D),M;A	H,80(D);I	L,L;Z	a2;I	G,G;Z	a1;A	G,N;A(N)(M*1),M;I	M,M;Z	a0
B	D,m+0(FP)
A	L,l0+8(FP)
A	F,56a;A	H,80a;X	N,N;U	a5;a0:A$1,G;U	a3;a1:A$1,G;U	a3;a2:X	G,G;a3:A	F,80(D);A	G,D
A D,r0+16(FP)
d
a4:A	K,M;A	D,N;A	Q,G;B	F,D;a5:A	M,72a;A	G,76a;A	N,68a;A$8929411,L;A	M,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;I	D,D;Z	a6;A	68a,D;U	a7;a6:A	68a,F;I	F,F;T	ac;A	76a,D;a7:
B	m+0(FP),F
B	32(F),N;A	76a,Q;W$20,Q;A	Q,K;A(K)(N*1),K;I	K,K;T	a4
A	l0+8(FP),G
C	40(G),Q;A(Q)(N*1),Q;J	Q,$4096;Z	a8;B	F,D;A	56a,F;A$1,G;U	a3;a8:I	D,D;T	a9;B	F,D;A	56a,F;A$1,G;U	a3;a9:C	4(G),Q;A	Q,64a;C	36(G),K;A	Q,(N)(K*1);A	56a,H;C-4(H),Q;A	Q,84a;A$32,(N)(Q*1);W$36,G;A	G,60a;W$-4,H;A	D,L;A$32,M;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18914(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ad;I	D,D;Z	aa;B	32(F),G;A	84a,L;A(L)(G*1),L;J	L,$32;Z	ab;aa:B	F,D;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A$9126436,L;A$160,G;A$8567948,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A$57,L;A$154,G;X	M,M;A	M,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A	64a,L;A$32,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),L;A	60a,H;A	H,H;A$0,(L)(H*1);B	F,D;A	56a,F;X	G,G;U	a3;ab:
A	l0+8(FP),L
W$44,L;A$1,(G)(L*1);B	F,D;A	56a,F;A$1,G;U	a3;ac:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;A$9110661,L;A$38,G;A$8672836,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;B	32(D),F;A	80a,H;A	H,N;A	72a,Q;A	Q,(F)(N*1);A$57,L;A$252,G;A$9040380,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;Z	ae;ad:X	D,D
A D,r0+16(FP)
d
ae:B	F,D;A	56a,F;X	G,G;U	a3

TEXT ·Fn21958(SB),$72-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),M;A	M,80(D);A	G,N;B$0,(F)(N*1);I	L,L;Z	a1;A	L,Q;A(Q)(F*1),Q;I	Q,Q;Z	a0;A	H,48a;A	M,56a;X	K,K;X	O,O;U	a4;a0:A$1,G;U	a2;a1:A$1,G;a2:A	H,80(D);A	G,D
A D,r0+16(FP)
d
a3:A	Q,S;A	K,Q;A	L,K;A	S,L;a4:A	Q,S;R(S)(F*1),S;J	S,$112;Z	a5;A	L,Q;A	K,L;U	af;a5:A	Q,60a;C	1(Q),S;R(S)(F*1),S;J	S,$114;T	aa;C	2(Q),S;R(F)(S*1),S;J	S,$105;Z	a6;W$-105,S;Af	S;U	a8;a6:C	3(Q),S;R(F)(S*1),S;J	S,$118;Z	a7;W$-118,S;Af	S;U	a8;a7:C	4(Q),Y;R(Y)(F*1),S;a8:I	S,S;Z	a9;A	L,Q;A	K,L;U	af;a9:I	K,K;T	ag;A	L,(F)(N*1);A	L,Q;U	af;aa:J	S,$117;T	ae;C	2(Q),S;R(F)(S*1),S;J	S,$98;Z	ab;W$-98,S;Af	S;U	ac;ab:C	3(Q),Y;R(F)(Y*1),S;ac:I	S,S;Z	ad;A	L,Q;A	K,L;U	af;ad:I	O,O;T	ah;C	4(G),Q;A	L,(F)(Q*1);A	L,Q;A	K,L;A	Q,O;U	af;ae:A	L,Q;A	K,L;af:W$20,Q;A	Q,K;A(K)(F*1),K;I	K,K;T	a3;U	al;ag:A$48,G;U	ai;ah:A$59,G;ai:
B	D,m+0(FP)
A	G,52a;B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	aj;A$9109683,L;A	52a,G;A$8672093,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	aj;B	32(D),F;A	56a,H;A	H,N;A	60a,Q;A	Q,(F)(N*1);A$57,L;A$252,G;A$9040380,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;Z	ak;aj:X	D,D
A D,r0+16(FP)
d
ak:B	F,D;A	48a,H;X	G,G;U	a2;al:A$1,G;U	a2

TEXT ·Fn22000(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);I	L,L;Z	a7
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A$168,L;A$9118904,G;A$148,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;I	D,D;Z	a7;A	D,60a;B	32(F),H;B	H,72a;A	D,L
A	l0+8(FP),G
A$168,M;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	60a,F;C	128(F),H;B	72a,N;A$0,(N)(H*1);C	136(F),Q;B$0,(N)(Q*1)
A	l0+8(FP),K
C	160(K),O;A(O)(N*1),O;I	O,O;Z	a0;C	16(O),S;A(S)(N*1),S;I	S,S;T	a0;W$40,O;n(N)(O*1);a0:C	156(K),O;A(O)(N*1),O;I	O,O;Z	a1;C	16(O),S;A(S)(N*1),S;I	S,S;T	a1;W$40,O;n(N)(O*1);a1:C	164(K),O;A(O)(N*1),O;I	O,O;Z	a2;W$16,O;n(N)(O*1);a2:C	136(K),O;A(O)(N*1),L;I	L,L;Z	a3;A	H,68a;A	Q,64a
B	m+0(FP),D
A$9118904,G;A$156,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18840(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),H;A	64a,N;A	D,(H)(N*1);I	D,D;Z	a5;A	60a,F
A	l0+8(FP),K
B	H,N;A	68a,H;a3:
A	l1+12(FP),G
I$3,G;Z	a8;C	128(K),L;A(N)(L*1),L;I	L,L;Z	a4;C	144(F),L;A(N)(L*1),L;W$12,L;A(N)(L*1),L;C(F)(L*2),L;A	L,(N)(H*1);a4:AF$0,G;AB	a8;C	140(K),G;A(N)(G*1),G;C	140(F),L;A	G,(N)(L*1);U	a8;a5:B	F,D;X	L,L;A$9118904,G;A$25,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G;A	60a,F;W$160,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G;A	60a,F;W$156,F;A	F,68a;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn17981(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G;A	60a,F;W$164,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn18470(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),F;A	68a,H;B$0,(F)(H*1);A	60a,L;A$64,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn18832(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;A	60a,L;A$9118904,G;A$130,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
J	40(F),$0;Z	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:X	F,F;a8:A	F,D
A D,r0+16(FP)
d

TEXT ·Fn22062(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
A	L,F;q	32(D),F;A(F),F;A	F,56a;A$16,L;A$9120084,G;A$65,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	af;I	D,D;T	a0;A$67,G;U	ae;a0:A	D,72a;B	F,D;B D,(f);P ·gcasmFwdFn22057(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	af;B	32(G),F;A	72a,L;C	4(L),H;A	D,(F)(H*1);I	D,D;T	a1;A	L,D;B	G,F;A$67,G;U	ae;a1:A	H,84a;A	L,M;A	56a,N;A	N,(F)(M*1)
A	l0+8(FP),M
C	4(M),N;A(N)(F*1),N;C	132(N),Q;A(F)(Q*1),K;J	K,$-1;T	a2;X	D,D;U	a8;a2:A	N,K;A(K)(F*1),K;I	K,K;T	a3;X	O,O;U	a5;a3:A	K,O;A(O)(F*1),O;I	O,O;T	a4;X	O,O;U	a5;a4:W$4,O;A(O)(F*1),O;a5:I	O,O;T	a6;X	D,D;U	a8;a6:A	D,68a;A	N,64a;A	Q,80a;A	O,60a;A	D,H;A(H)(F*1),L;B	G,D;A	K,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn18048(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	af;B	32(F),H;I	D,D;T	a7;B	F,G;A	72a,L
A	l0+8(FP),M
X	D,D;B	H,F;A	84a,H;U	a8;a7:B	H,88a;A	68a,L;C	132(L),H;A	H,76a;W$4,L;A	64a,G;W$4,G;B	F,D;A	60a,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	68a,L;W$36,L;A	64a,G;W$36,G
B	m+0(FP),D
A	60a,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	68a,L;W$68,L;A	64a,G;W$68,G
B	m+0(FP),D
A	60a,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	68a,L;W$100,L;A	64a,G;W$100,G
B	m+0(FP),D
A	60a,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);B	88a,F;A	80a,H;A(H)(F*1),H;A	76a,N;A	H,(F)(N*1)
B	m+0(FP),G
A	72a,L;A	84a,H
A	l0+8(FP),M
A$1,D;a8:I	D,D;Z	ad;C	12(M),N;A(F)(N*1),Q;I	Q,Q;T	a9;X	D,D;U	aa;a9:A	N,80a;B	G,D;A	Q,L;B D,(f);A L,8a;P ·gcasmFwdFn18033(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;Z	ab;A	80a,H;A(H)(F*1),H;A	72a,L
A	l0+8(FP),M
A	H,D;A	84a,H;aa:C	8(L),N;W$8,M;C	12(L),Q;A	D,(F)(Q*1);A	M,M;A(F)(M*1),M;A	N,N;A	M,(F)(N*1);A$1,D;U	ac;ab:A	72a,L;A	84a,H;X	D,D;ac:I	D,D;T	ah;ad:A(F)(H*1),L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn22058(SB)
B	m+0(FP),D
J	40(D),$0;T	af;A	72a,L;W$8,L;B D,(f);A L,8a;P ·gcasmFwdFn20064(SB)
B	m+0(FP),D
J	40(D),$0;T	af;A	72a,D
B	m+0(FP),F
A$84,G;ae:A	D,L;A	G,M;B	F,D;A$9120084,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
J	40(F),$0;Z	ag;af:X	D,D
A D,r0+16(FP)
d
ag:X	D,D
A D,r0+16(FP)
d
ah:A	L,D
A D,r0+16(FP)
d

TEXT ·Fn22588(SB),$104-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-16(F),H;B	32(D),N;A	H,80(D);I	L,L;T	a0;X	Q,Q;U	a1;a0:C	4(L),Q;A(Q)(N*1),Q;a1:I	M,M;Z	a4;AF$1,G;AB	a3;A	M,K;A(K)(N*1),N;I	N,N;Z	a2
B	D,m+0(FP)
A	F,60a;A	H,80a;A	Q,68a;X	G,G;U	a7;a2:X	G,G;U	a5;a3:X	G,G;U	a5;a4:X	G,G;a5:A	F,80(D);A	G,D
A D,r0+24(FP)
d
a6:A	D,G;A	N,M;B	F,D;A	Q,N;a7:A	N,72a;A	M,76a;A	G,64a;A$8581150,L;A	N,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;I	D,D;Z	a8;A	64a,D;U	a9;a8:A	64a,F;I	F,F;T	ae;A	76a,D;a9:
B	m+0(FP),F
B	32(F),H;A	76a,N;W$20,N;A	N,Q;A(Q)(H*1),Q;I	Q,Q;T	a6;I	D,D;T	aa;B	F,D;A	60a,F;X	G,G;U	a5;aa:C	4(D),N;A(H)(N*1),H;J	H,$5;Z	ab;B	F,D;A	60a,F;X	G,G;U	a5;ab:A	D,92a;B	F,D;A$16,L;A$9133288,G;A$55,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18827(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	af;I	D,D;T	ac;B	F,D;A	60a,F;X	G,G;U	a5;ac:A	D,84a;B	32(F),N;C	4(D),Q;A$1,(N)(Q*1);A	D,Q;A	68a,K;A	K,(N)(Q*1);A	92a,Q;C	8(Q),K;A(K)(N*1),L;W$12,Q;A	Q,88a;A(Q)(N*1),G;B	F,D;A$9133288,M;A$64,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18843(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	af;B	32(F),N;A	84a,Q;C	8(Q),K;A	D,(N)(K*1);I	D,D;Z	ad;A	88a,L;A(N)(L*1),L;C	12(Q),H;A	L,(N)(H*1);B	F,D;A	60a,F;A	Q,G;U	a5;ad:W$12,Q;A(N)(Q*1),G;B	F,D;X	L,L;A$9133288,M;A$31,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn18831(SB)
B	m+0(FP),D
J	40(D),$0;T	af;A	84a,L;A$9133288,G;A$32,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn18829(SB)
B	m+0(FP),F
J	40(F),$0;T	af;B	F,D;A	60a,F;X	G,G;U	a5;ae:
B	m+0(FP),D
B D,(f);P ·gcasmFwdFn17928(SB)
B	m+0(FP),D
J	40(D),$0;T	af;A$9112421,L;A$37,G;A$8672122,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn17929(SB)
B	m+0(FP),D
J	40(D),$0;T	af;B	32(D),F;A	80a,H;A	H,N;A	72a,Q;A	Q,(F)(N*1);A$57,L;A$252,G;A$9040380,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn17930(SB)
B	m+0(FP),F
J	40(F),$0;Z	ag;af:X	D,D
A D,r0+24(FP)
d
ag:B	F,D;A	60a,F;X	G,G;U	a5

TEXT ·Fn22883(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),H;A	80(D),M;A	M,60a;C-176(M),N;A	N,80a;A	N,80(D);A	G,Q;r$0,(H)(Q*1);A$28167072,F;X	Q,Q;U	a1;a0:C	27913264(Q),F;W$4,Q;a1:A	F,K;A(H)(K*1),K;I	K,K;Z	a4;B	·_consts+952(SB),O;q	O,H;E(H),H;B	64(D),O;g	O,H;z	ah;B	56(D),O;w$4,H;B(H)(O*1),S;B	8(H)(O*1),F;B	Ty1(SB),H;g	S,H;T	ag;A	K,72a;A	Q,76a;B(F),H;C-144(M),G;A	G,84a;A	K,L;k$-32;P	H;k$32
B	m+0(FP),H
J	40(H),$0;T	a6;B	32(H),M;I	D,D;Z	a2;B	H,D
A	l1+12(FP),G
A	l0+8(FP),L
A	80a,N;A	76a,Q;B	M,H;A	60a,M;U	a4;a2:A	60a,G;C-120(G),N;A(N)(M*1),N;l$61440,N;J	N,$16384;Z	a3;B	H,D
A	l1+12(FP),G
A	l0+8(FP),L
A	80a,N;A	76a,Q;B	M,H;A	60a,M;U	a4;a3:B	·_consts+960(SB),N;q	N,M;E(M),M;B	64(H),N;g	N,M;z	af;B	56(H),N;w$4,M;B(M)(N*1),D;B	8(M)(N*1),F;B	Ty1(SB),L;g	D,L;T	ae;B(F),M;B	H,D;A	72a,L;A$3,G;k$-32;P	M;k$32
B	m+0(FP),H
J	40(H),$0;T	a6;I	D,D;Z	a5;B	32(H),M;B	H,D
A	l1+12(FP),G
A	l0+8(FP),L
A	80a,N;A	76a,Q;B	M,H;A	60a,M;a4:J	Q,$24;T	a0;A$6410,G;U	ab;a5:
A	l0+8(FP),F
A	l1+12(FP),M
C(M)(F*1),N;C-2(N),N;A	N,64a;X	D,D;U	a8;a6:X	D,D
A D,r0+16(FP)
d
a7:A	68a,D;n	D;a8:A	D,68a;B	H,D;A$8,L;A	84a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn22879(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),F;A	64a,N;A	N,N;B	N,88a;r$0,(F)(N*1);A	60a,N;C-160(N),Q;A	Q,Q;A$0,(F)(Q*1);A	80a,H;A	H,Q;A	72a,K;A	K,(F)(Q*1);C-144(N),Q;B(F)(Q*1),Q;W$-168,N;B	Q,(F)(N*1)
A	l0+8(FP),L
A	l1+12(FP),G
A$9135784,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn22878(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),H;B	88a,M;R(H)(M*1),M;I	M,M;T	aa;A	68a,M;J	M,$10;AM	a9;B	·_consts+960(SB),N;q	N,H;E(H),H;B	64(F),N;g	N,H;z	ad;B	56(F),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),H;B	Ty1(SB),L;g	Q,L;T	ac;B(H),M;A	D,L;X	G,G;B	F,D;B	H,F;k$-32;P	M;k$32
B	m+0(FP),H
J	40(H),$0;T	a6;I	D,D;Z	a7;B	H,D;A	60a,M;X	G,G;U	ab;a9:B	F,D;A	60a,M;A$1,G;U	ab;aa:B	F,D;A	60a,M;A$1,G;ab:A	M,80(D);A	G,D
A D,r0+16(FP)
d
ac:B	Q,D;B	Ty3(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:B	S,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);AR	D,D

TEXT ·Fn22936(SB),$96-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	104(L),H;A	H,76a;C	100(L),M;A	M,72a;A(M)(F*1),L;C(G)(G*2),M;u$4,M;A	M,G;A(H)(F*1),F;A	F,64a;B D,(f);A L,8a;B G,16a;P ·gcasmFwdFn22861(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;J	40(F),$0;T	aa;I	D,D;T	a0;A$7,D;U	a3;a0:
A	l1+12(FP),N
A	64a,Q;A	N,K;t	Q,N;C(N)(N*2),M;u$4,M;I	M,M;Z	a1;A	D,60a;B	H,80a;C(Q)(Q*2),H;u$4,H;C(D)(H*1),L;B	F,D;X	G,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);A	60a,D
B	m+0(FP),F
B	80a,H;A	64a,Q
A	l1+12(FP),K
a1:A	72a,G;A	D,(H)(G*1);J	K,Q;AJ	a2;C(Q)(Q*2),G;u$4,G;W	D,G;U	a5;a2:X	D,D;a3:
A D,r0+16(FP)
d
a4:C	48(H),O;A	O,G;B	F,H;A	N,Q
B	m+0(FP),F
a5:A	Q,56a
A	l0+8(FP),M
C	28(M),N;A(N)(H*1),L;C	20(G),N;A	N,N;A	L,(H)(N*1);C	68(M),N;A(H)(N*1),N;A(H)(N*1),N;I	N,N;Z	a6;C	80(M),N;B(H)(N*1),N;AZ	N,N;AG	a7;a6:C	156(M),O;A(H)(O*1),N;a7:A	G,68a;A	G,Q;B	N,(H)(Q*1);W$56,M;A(M)(H*1),M;W$24,G;A	G,G;A	M,(H)(G*1);B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn23114(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	aa;B	32(G),F;A	68a,H;C	28(H),M;A	M,M;A$1,(F)(M*1);C	16(H),M;A	M,M;A	D,(F)(M*1);I	D,D;Z	a9
A	l0+8(FP),M
C	232(M),N;A(N)(F*1),N;I	N,N;Z	a8;C	68(N),Q;A(Q)(F*1),Q;C	32(H),K;A	K,K;A	Q,(F)(K*1);C	76(N),Q;A(Q)(F*1),Q;C	36(H),K;A	K,K;A	Q,(F)(K*1);C	80(N),Q;A(Q)(F*1),Q;C	40(H),K;A	K,K;A	Q,(F)(K*1);W$112,N;A(N)(F*1),N;C	44(H),Q;A	Q,Q;A	N,(F)(Q*1);a8:A	56a,N;n	N;A	76a,Q;A	N,(F)(Q*1)
A	l1+12(FP),K
J	K,N;T	a4;U	a2;a9:A$7,D;U	a3;aa:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn23035(SB),$72-20
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),F;A	80(D),G;C-16(G),H;A	H,80(D);C	16(L),H;j(F)(H*1),M;B$1125899907104772,N;BTQ	M,N;AH	a0;l$63,M;U	af;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,44a;A	H,52a;W$-8,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn23036(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),G;I	D,D;AJ	ac;A	44a,L;C-8(L),H;AA(G)(H*1),X0;AF$1,D;AH	ag;AA	·gcf64_c3dfffffffffffff(SB),X1;AY	X0,X1;z	a1;B$-9223372036854775808,H;U	a7;a1:AA	·gcf64_43dfffffffffffff(SB),X1;AY	X1,X0;z	a2;B$9223372036854775807,H;U	a7;a2:AY	X0,X0;T	a3;JPC	a4;a3:X	H,H;U	a7;a4:AA	·gcf64_c3e0000000000000(SB),X1;AY	X0,X1;AH	a5;B$-9223372036854775808,H;U	a7;a5:AA	·gcf64_43e0000000000000(SB),X1;AY	X1,X0;AH	a6;B$9223372036854775807,H;U	a7;a6:CVTTSD2SQ	X0,H;a7:At	X1,X1;AY	X1,X0;T	a8;JPC	ab;a8:B$-2251799813685248,M;q	H,M;B$-4503599627370496,N;g	N,M;AM	a9;At	X1,X1;CVTSQ2SD	H,X1;B	X0,M;B	X1,N;g	N,M;Z	ab;a9:
A	l0+8(FP),H
C	8(H),M;C	12(H),N;C	18(H),Q;R(Q)(G*1),Q;A(M)(G*1),M;A(N)(G*1),N;J	Q,$1;T	aa;A	M,D;X	O,O;A$1,Q;U	ak;aa:C-3(Q),K;Af	K;l$-2,N;J	K,N;AV	ai;X	O,O;U	aj;ab:
A	l0+8(FP),M
A	M,M;B	H,(G)(M*1);A$4,D;U	ah;ac:A	52a,L;j(L)(G*1),L;U	ae;ad:X	D,D
A D,r0+16(FP)
d
ae:l$63,L;B	F,D;A	L,M;B	G,F;A	44a,G;af:B	·_consts+968(SB),L;W	M,L;R(L)(F*1),F;A	G,80(D);A	F,D
A D,r0+16(FP)
d
ag:
A	l0+8(FP),H
A	H,H;AA	X0,(G)(H*1);A$8,D;ah:A	52a,H;j(H)(G*1),M;l$-3,M;AD	M,D;AU	D,(G)(H*1);A	D,L;U	ae;ai:C(K)(M*1),O;A	O,O;R(O)(G*1),O;I	O,O;Aq	R11B;R	R11B,O;T	aj;W$2,K;J	N,K;AG	ai;aj:l$1,Q;X$1,K;W	M,Q;A	M,D;A	Q,M;A	K,N;A$2,Q;ak:W	D,N;J	M,N;AH	al;A$1,D;U	ap;al:A	M,K;R(K)(G*1),K;B	·_consts+976(SB),S;W	K,S;R(G)(S*1),S;AF$0,S;AB	am;W	Q,M;J	M,N;AH	al;U	ao;am:J	K,$43;T	an;W	Q,M;U	ao;an:J	K,$45;T	ao;W	Q,M;X	D,D;U	ap;ao:A$1,D;ap:J	M,N;AH	aq;A	M,K;U	as;aq:A	M,K;ar:A	M,S;R(S)(G*1),S;J	S,$48;T	as;W	Q,M;J	M,N;AH	ar;as:J	M,N;AH	at;X	Y,Y;X	S,S;A$1,c;U	ay;at:X	S,S;X	Y,Y;U	av;au:
B	m+0(FP),F
av:C(S)(M*1),c;A	c,c;q	G,c;AC(c),c;W$-48,c;J	c,$9;AM	aw;q	Y,Y;AQ(Y)(Y*4),Y;W	Q,S;C(M)(S*1),F;A	c,c;q	c,Y;J	F,N;AH	au
B	m+0(FP),F
A	O,c;A$1,O;U	ax;aw:A	O,c;ax:AZ	Y,Y;AV	az;A	D,48a;A	O,D;A	c,O;A	D,c;A	48a,D;ay:B	Y,56a;NEGQ	Y;I	D,D;B	56a,F;As	F,Y;U	b0;az:I	D,D;B$-9223372036854775808,Y;B$9223372036854775807,F;As	F,Y;A	O,F;A	c,O;A	F,c;b0:A	H,F;B	Y,(G)(F*1);I	S,S;T	b1;J	M,K;Z	b2;b1:I	c,c;T	b3;C(M)(S*1),K;U	bc;b2:A$-1,O;b3:C(Q)(Q*8),N;C(Q)(N*2),N;J	S,N;AH	b5;AM	b4;A	M,N;X	K,K;U	b8;b4:I	D,D;B$-9223372036854775808,M;B$9223372036854775807,N;As	N,M;B	M,(G)(F*1);A$2,O;b5:I	O,O;Z	b6
B	m+0(FP),F
U	ag;b6:
B	m+0(FP),F
A$4,D;U	ah;b7:W	Q,M;n	K;b8:A	M,S;R(S)(G*1),S;B	·_consts+984(SB),Y;W	K,Y;R(Y)(G*1),Y;J	Y,S;T	b9;J	K,$17;AH	b7;J	Y,S;b9:Z	ba;AC	R12B,M;AC	R13B,N;t	N,M;W	M,M;C(M)(M*4),M;U	bb;ba:W	Q,Q;C(Q)(Q*8),Q;W	Q,N;A	N,N;q	G,N;AC(N),M;W$-56,M;bb:I	M,M;AV	b5;I	D,D;B$-9223372036854775808,N;B$9223372036854775807,Q;As	Q,N;B	N,(G)(F*1);A$3,F;AE	F,O;I	M,M;A$2,F;AE	F,O;U	b5;bc:A	K,O;R(O)(G*1),O;B	·_consts+976(SB),Y;W	Y,O;R(G)(O*1),O;AF$0,O;AB	bd;W	Q,K;J	K,N;AH	bc;X	O,O;U	b3;bd:A$1,O;U	b3

TEXT ·Fn23285(SB),$64-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),Q;A	Q,52a;C-16(Q),K;A	K,80(D);C	4(L),O;A(O)(F*1),O;J	G,$1;AM	a1;I	G,G;Z	a0;C	48(O),K;A(K)(F*1),K;I	K,K;Aq	R10B;R	R10B,G;U	a1;a0:C-8(Q),H;A$9116851,(F)(H*1);C-12(Q),H;A$77946,(F)(H*1);A	K,H;A$8713303,(F)(H*1);A$11,L;A$9158234,G;A	K,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn22847(SB)
B	m+0(FP),F
J	40(F),$0;T	a5;B	F,D;A	52a,Q;A$11,G;U	a8;a1:C	112(N),K;A	H,(F)(K*1);C	68(N),H;r$-1,(F)(H*1);C	64(N),H;A	G,(F)(H*1);C	20(N),H;A	O,(F)(H*1);C	8(N),H;A	L,(F)(H*1);C	1(N),H;r$0,(F)(H*1);C	8(O),K;A(F)(K*1),S;I	S,S;Z	a2;X	L,L;U	a9;a2:X	G,G;A$1,L;a3:C	24(N),S;A	G,(F)(S*1);A	N,G;r$1,(F)(G*1);A	N,(F)(K*1);I	M,M;Z	a7;C	2(N),G;r$0,(F)(G*1);r	BL,(F)(H*1);C	84(O),G;A(G)(F*1),G;I	G,G;Z	a4;X	G,G;U	a8;a4:A	O,L;B D,(f);A L,8a;P ·gcasmFwdFn23286(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;Z	a6;a5:X	D,D
A D,r0+32(FP)
d
a6:A	52a,Q;A	D,F;B	G,D;A	F,G;U	a8;a7:C	2(N),G;r$2,(F)(G*1);X	G,G;a8:A	Q,80(D);A	G,D
A D,r0+32(FP)
d
a9:C	64(S),Y;A(F)(Y*1),Y;J	Y,G;T	aa;C	1(S),Y;R(F)(Y*1),c;AD$32,c;r	R15B,(F)(Y*1);r$32,(F)(H*1);A$32,L;aa:W$24,S;A(F)(S*1),S;I	S,S;T	a9;A(F)(K*1),G;AD$1,L;U	a3

TEXT ·Fn23309(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);I	M,M;T	a0;B	32(D),H;X	F,F;U	a5;a0:
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,60a;C	1(D),G;A	G,64a;A	G,L
A	l1+12(FP),F
I	F,F;Z	a1
B	m+0(FP),D
B	L,G;A	F,L;B D,(f);A L,8a;B G,16a;P ·gcasmFwdFn22872(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	aa;B	32(F),H;U	a2;a1:
B	m+0(FP),D
B D,(f);B L,8a;P ·gcasmFwdFn22859(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	aa;B	32(G),H;B	G,F;a2:I	D,D;T	a3;B	F,D
A	l1+12(FP),G
A	l0+8(FP),L
X	F,F;U	a5;a3:A	60a,N;J	N,$-1;Z	a4;A	D,68a;B	H,88a;A	D,L
A	l2+16(FP),G
A	64a,M;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	68a,D
B	m+0(FP),F
B	88a,H;a4:
A	l1+12(FP),G
A	l0+8(FP),L
A	D,F
B	m+0(FP),D
a5:A	L,M;A(H)(M*1),L;I	L,L;Z	ae;B	M,80a;A	F,72a;I	G,G;Z	a7;C	356(G),N;A(N)(H*1),N;J	N,L;z	a6;C	348(G),N;A(N)(H*1),N;J	N,L;z	ad;C	352(G),N;A(N)(H*1),N;J	N,L;z	ac;a6:C	528(G),N;A(N)(H*1),N;I	N,N;T	a9;a7:B	·_consts+992(SB),N;A(N)(H*1),N;I	N,N;Z	a8;B	·_consts+1000(SB),N;q	N,H;E(H),H;B	64(D),N;g	N,H;z	ai;B	56(D),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),H;B	Ty0(SB),N;g	Q,N;T	ah;A	L,76a;B(H),G;B	H,F;k$-32;P	G;k$32
B	m+0(FP),G
J	40(G),$0;T	aa;B	32(G),H;B	·_consts+1008(SB),M;t	D,(H)(M*1);B	·_consts+1016(SB),M;y(H)(M*1);B	G,D;A	72a,F;A	76a,L;B	80a,M;a8:q	·_consts+1024(SB),H;E(H),H;B	64(D),N;g	N,H;z	ag;B	56(D),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),H;B	Ty4(SB),N;g	Q,N;T	af;B(H),G;B	H,F;k$-32;P	G;k$32
B	m+0(FP),G
J	40(G),$0;T	aa;B	32(G),H;A	72a,F;B	80a,M;U	ae;a9:A	L,F;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn22852(SB)
B	m+0(FP),F
J	40(F),$0;Z	ab;aa:
d
ab:B	32(F),D;B	80a,G;A	72a,F;A	F,(D)(G*1)
d
ac:C	336(G),D;A(D)(H*1),G;A	L,N;A	G,(H)(N*1);A	L,(H)(D*1);A	F,(H)(M*1)
d
ad:C	344(G),D;A(D)(H*1),G;A	L,N;A	G,(H)(N*1);A	L,(H)(D*1);A	F,(H)(M*1)
d
ae:A	F,(H)(M*1)
d
af:B	Q,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	Q,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);AR	D,D

TEXT ·Fn23374(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-16(H),M;A	M,80(D);C	16(L),M;j(F)(M*1),F;B$281474976776193,N;BTQ	F,N;AH	a0;X	G,G;U	az;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	H,64a;A	M,68a;B D,(f);A L,8a;P ·gcasmFwdFn22979(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a5;B	32(G),F
A	l1+12(FP),L
A	L,N;B	N,72a;A	D,(F)(N*1);A	68a,Q;j(F)(Q*1),Q;AF$1,Q;AH	a1
A	l0+8(FP),K
U	a2;a1:
A	l0+8(FP),K
C	18(K),O;R(O)(F*1),O;J	O,$1;Z	a7;a2:AF$4,Q;AB	a3;C	12(K),O;A(F)(O*1),O;AF$10,Q;AB	a8;A	K,Q;A(Q)(F*1),Q;W	Q,O;U	a8;a3:AF$0,Q;AB	a4;A	64a,Y;U	ay;a4:B	G,D;A	K,L;A$1,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn22983(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;Z	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:B	32(F),N;B	F,G
A	l1+12(FP),L
B	N,F;A	D,O;B	72a,N;U	a8;a7:C	12(K),Q;A(F)(Q*1),D;A	D,O;a8:C	4(L),Q;A	O,(F)(Q*1);I	O,O;T	a9;A	64a,Y;U	ay;a9:A(F)(N*1),Q;I	Q,Q;T	aa;A	64a,Y;U	ay;aa:A	Q,K;R(K)(F*1),K;A	K,S;l$15,K;J	K,$12;z	ab;A	64a,Y;U	ay;ab:A	64a,Y;C-4(Y),c;I	O,O;T	ac;A	c,Q;A$0,(F)(Q*1);X	H,H;U	as;ac:A	S,D;v$4,S;J	D,$191;AM	ad;A$1,H;U	ap;ad:J	S,$12;T	af;J	O,$1;AM	ae;A	c,Q;A$0,(F)(Q*1);A	D,S;X	H,H;U	as;ae:n	Q;A	Q,Q;R(F)(Q*1),S;A$2,H;U	ap;af:J	S,$13;T	ah;J	O,$2;AM	ag;A	c,Q;A$0,(F)(Q*1);A	D,S;X	H,H;U	as;ag:C	2(Q),H;A	H,H;R(F)(H*1),S;n	Q;A	Q,Q;R(F)(Q*1),Q;u$8,Q;AD	Q,S;A$3,H;U	ap;ah:J	S,$14;T	aj;J	O,$4;AM	ai;A	c,Q;A$0,(F)(Q*1);A	D,S;X	H,H;U	as;ai:C	4(Q),H;A	H,H;R(F)(H*1),S;C	2(Q),H;A	H,H;R(F)(H*1),H;C	1(Q),M;A	M,M;R(F)(M*1),M;W$3,Q;A	Q,Q;R(F)(Q*1),Q;u$16,H;u$24,M;AD	H,M;u$8,Q;AD	M,Q;AD	Q,S;A$5,H;U	ap;aj:J	O,$8;AM	ak;A	c,Q;A$0,(F)(Q*1);A	D,S;X	H,H;U	as;ak:C	1(Q),S;A	S,S;R(F)(S*1),S;I	S,S;Z	al;A	c,Q;A$0,(F)(Q*1);A	D,S;X	H,H;U	as;al:C	2(Q),S;A	S,S;R(F)(S*1),S;I	S,S;Z	am;A	c,Q;A$0,(F)(Q*1);A	D,S;X	H,H;U	as;am:C	3(Q),S;A	S,S;R(F)(S*1),S;I	S,S;Z	an;A	c,Q;A$0,(F)(Q*1);A	D,S;X	H,H;U	as;an:C	4(Q),S;A	S,S;R(F)(S*1),S;I	S,S;Z	ao;A	c,Q;A$0,(F)(Q*1);A	D,S;X	H,H;U	as;ao:C	8(Q),H;A	H,H;R(H)(F*1),S;C	6(Q),H;A	H,H;R(H)(F*1),H;C	5(Q),M;A	M,M;R(M)(F*1),M;W$7,Q;A	Q,Q;R(Q)(F*1),Q;u$16,H;u$24,M;AD	H,M;u$8,Q;AD	M,Q;AD	Q,S;A$9,H;ap:A	H,Q;A	S,M;q	M,Q;A	O,M;g	M,Q;AB	ar;A	O,60a;C	40(L),M;A(M)(F*1),M;t	M,O;A	O,O;g	O,Q;AB	aq;A	60a,O;X	S,S;X	H,H;U	ar;aq:A	60a,O;ar:A	c,Q;A	S,(F)(Q*1);A	D,S;as:I	H,H;Z	ay;C-4(Y),Q;A(Q)(F*1),Q;C(H)(Q*1),c;J	O,c;T	ay;I	Q,Q;Z	at;J	K,$2;SETLS	R10B;R	R10B,K;U	au;at:X	K,K;au:I	K,K;T	ay;J	Q,$7;z	av;B	G,D;A	Y,H;A$1,G;U	az;av:A	S,F;l$223,S;J	S,$91;Z	aw;W$-58,F;R	DL,F;J	F,$246;AB	aw;B	G,D;A	Y,H;A$1,G;U	az;aw:B	G,D;X	G,G;A	O,M;A$1,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn23386(SB);E 24a,D;I	D,D;T	ax
B	m+0(FP),D
A	64a,H;A$1,G;U	az;ax:
B	m+0(FP),G
B	32(G),F;B	72a,N;A	64a,Y;ay:B$0,(F)(N*1);B	G,D;A	Y,H;X	G,G;az:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn23446(SB),$88-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);I	M,M;Z	aa
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	32(D),F;A	M,N;B	N,64a;A(N)(F*1),M;A	G,N;A(N)(F*1),H;A	H,56a;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn23563(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),H;I	D,D;Z	a7;A	D,60a;B	64a,N;A(H)(N*1),Q;C(Q)(Q*2),M;u$4,M;I	M,M;Z	a0;B	H,72a;A	56a,H;C(H)(H*2),H;u$4,H;C(H)(D*1),L;C	8(L),L
A	l2+16(FP),G
W$8,G;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	60a,D
B	m+0(FP),F
B	72a,H;B	64a,N;a0:C	20(D),M;R(M)(H*1),Q
A	l2+16(FP),G
C	20(G),K;R(K)(H*1),K;l$64,K;AD	K,Q;r	R9B,(H)(M*1)
A	l0+8(FP),M
A	M,M;A(M)(H*1),L;I	L,L;Z	a2;C	356(L),M;A(M)(H*1),M;J	M,G;z	a1;C	348(L),M;A(M)(H*1),M;J	M,G;z	a6;C	352(L),M;A(M)(H*1),M;J	M,G;z	a5;a1:C	528(L),M;A(M)(H*1),M;I	M,M;T	a4;a2:B	·_consts+992(SB),M;A(M)(H*1),M;I	M,M;Z	a3;B	·_consts+1000(SB),M;q	M,H;E(H),H;B	64(F),M;g	M,H;z	ae;B	56(F),M;w$4,H;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty0(SB),L;g	N,L;T	ad;B(H),M;B	F,D;A	G,L;B	H,F;k$-32;P	M;k$32
B	m+0(FP),G
J	40(G),$0;T	a8;B	32(G),H;B	·_consts+1008(SB),M;t	D,(H)(M*1);B	·_consts+1016(SB),M;y(H)(M*1);A	60a,D
A	l2+16(FP),G
B	m+0(FP),F
a3:q	·_consts+1024(SB),H;E(H),H;B	64(F),M;g	M,H;z	ac;B	56(F),M;w$4,H;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty4(SB),L;g	N,L;T	ab;B(H),M;B	F,D;A	G,L;B	H,F;k$-32;P	M;k$32
B	m+0(FP),G
J	40(G),$0;T	a8;A	60a,D
A D,r0+24(FP)
d
a4:B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn22852(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;A	60a,D
A D,r0+24(FP)
d
a5:C	336(L),F;A(F)(H*1),L;A	L,(H)(N*1);A	G,(H)(F*1)
A D,r0+24(FP)
d
a6:C	344(L),F;A(F)(H*1),L;A	L,(H)(N*1);A	G,(H)(F*1)
A D,r0+24(FP)
d
a7:
A	l0+8(FP),M
A	M,M;A(H)(M*1),L;B	F,D
A	l2+16(FP),G
B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn23321(SB)
B	m+0(FP),F
J	40(F),$0;Z	a9;a8:X	D,D
A D,r0+24(FP)
d
a9:
A	l1+12(FP),D
A D,r0+24(FP)
d
aa:A	G,D
A D,r0+24(FP)
d
ab:B	N,D;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:B	N,D;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);AR	D,D

TEXT ·Fn23488(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;C	1(D),M
B	m+0(FP),D
A	l1+12(FP),L
A$95,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37984(SB);E 24a,D;I	D,D;T	a0;X	D,D;U	ae;a0:
A	l1+12(FP),F
t	F,D;A	D,64a;E	D,G;INCQ	G
B	m+0(FP),D
A	l0+8(FP),L
B D,(f);A L,8a;B G,16a;P ·gcasmFwdFn22872(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;J	40(F),$0;T	ad;I	D,D;T	a1;X	D,D;U	ae;a1:A	D,68a;A	64a,M;I	M,M;Z	a2;B	H,72a;A	D,L
A	l1+12(FP),G
B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	68a,D
B	m+0(FP),F
B	72a,H;A	64a,M;a2:C(M)(D*1),N;A	N,N;r$0,(H)(N*1)
A	l0+8(FP),L
A	D,G;X	M,M;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn23050(SB);E 24a,D;A	D,60a
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),L
I	L,L;T	a3;A	68a,G;U	a6;a3:C	356(L),N;A(N)(H*1),N;A	68a,G;J	N,G;z	a5;C	348(L),N;A(N)(H*1),N;J	N,G;AM	a4;C	344(L),N;A(N)(H*1),Q;A	G,K;A	Q,(H)(K*1);A	G,(H)(N*1);U	aa;a4:C	352(L),N;A(N)(H*1),N;J	N,G;z	a9;a5:C	528(L),M;A(M)(H*1),M;I	M,M;T	a8;a6:B	·_consts+992(SB),M;A(M)(H*1),M;I	M,M;Z	a7;B	·_consts+1000(SB),M;q	M,H;E(H),H;B	64(F),M;g	M,H;z	ai;B	56(F),M;w$4,H;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty0(SB),M;g	N,M;T	ah;B(H),M;B	F,D;A	G,L;B	H,F;k$-32;P	M;k$32
B	m+0(FP),G
J	40(G),$0;T	ad;B	32(G),H;B	·_consts+1008(SB),M;t	D,(H)(M*1);B	·_consts+1016(SB),M;y(H)(M*1);A	60a,D;A	68a,G
B	m+0(FP),F
A	l0+8(FP),L
a7:q	·_consts+1024(SB),H;E(H),H;B	64(F),M;g	M,H;z	ag;B	56(F),M;w$4,H;B(H)(M*1),N;B	8(H)(M*1),H;B	Ty4(SB),M;g	N,M;T	af;B(H),M;B	F,D;A	G,L;B	H,F;k$-32;P	M;k$32
B	m+0(FP),D
J	40(D),$0;T	ad;B	32(D),H;A	60a,D
B	m+0(FP),F
A	l0+8(FP),L
U	aa;a8:B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn22852(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;B	32(D),H;A	60a,D
B	m+0(FP),F
A	l0+8(FP),L
U	aa;a9:C	336(L),N;A(N)(H*1),Q;A	G,K;A	Q,(H)(K*1);A	G,(H)(N*1);aa:I	D,D;T	ab;X	D,D;U	ae;ab:C	43(D),N;R(H)(N*1),H;J	H,$1;Z	ac;X	D,D;U	ae;ac:A	D,G
A	l1+12(FP),M
B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn23628(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;Z	ae;ad:X	D,D
A D,r0+16(FP)
d
ae:
A D,r0+16(FP)
d
af:B	N,D;B	M,L;B	Ty3(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:B	N,D;B	M,L;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);AR	D,D

TEXT ·Fn237(SB),$136-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;C-64(H),N;A	N,80(D);C-32(H),Q;A	Q,68a;B$1,(F)(Q*1);C	28(L),Q;A(Q)(F*1),Q;C	24(L),K;R(F)(K*1),K;B	·_consts(SB),O;A(O)(F*1),O;C-60(H),S;A	O,(F)(S*1);C-48(H),O;A	O,O;C-32(H),S;A	S,(F)(O*1);A	N,O;C-4(H),S;A	S,(F)(O*1);C-56(H),O;C-16(H),S;A	S,(F)(O*1);C-52(H),O;C-24(H),S;A	S,(F)(O*1);C	16(L),F;J	K,$8;A$0,G;Ad	F,G;A	Q,L;A$8784344,M;A	N,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;J	D,$-1;Z	a7;B	32(F),H;A	60a,N;C-4(N),Q;A	Q,64a;A(Q)(H*1),K;A(K)(H*1),K;C-8(K),O;A	O,O;A(O)(H*1),L;I	L,L;T	a0;C	16(K),G;A(G)(H*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn195(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;B	32(G),D;U	a6;a0:B	H,120a;B	O,112a;C	16(L),Q;B$1,(H)(Q*1);C	8(L),Q;B$1,(H)(Q*1);C-24(N),Q;W$-16,N;B(N)(H*1),N;B	N,72a;A	L,K;W$72,L;B	N,O;Ar$63,N;B$-6640827866535438581,D;B	F,G;Aa	O;q	O,F;B	F,S;Ar$6,F;An	N,F;IMUL3Q	$100,F,F;B	F,104a;Ar$8,S;An	N,S;IMUL3Q	$400,S,F;B	F,96a;B(Q)(H*1),F;B	F,88a;A	68a,F;B(F)(H*1),F;B	F,80a;B	O,(H)(K*1);B	G,D;X	G,G;A$104,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);AR	D,D;B	72a,F;B	104a,H;B	F,N;An	H,F;B	96a,H;B	N,Q;An	H,N;AZ$3,Q;T	a2;AZ	F,F;Z	a1;A$9854368,D;U	a3;a1:AZ	N,N;T	a2;A$9854368,D;U	a3;a2:A$9854432,D;a3:C	4(D),H;B	120a,M;q	M,H;E(H),H;B	F,Q;Ar$63,F;l$100,F;q	Q,F;B	N,Q;Ar$63,N;l$400,N;q	Q,N;B	F,Q;AW$2,F;q	Q,F;B	112a,Q;A(Q)(M*1),L;C	196(L),Q;C	88(L),K;B	88a,O;AQ(O)(O*2),S;AQ(O)(S*2),O;B	80a,S;q	S,O;j	N,N;AW$1,N;A$2748779070,S;Aa	S,N;AW$37,N;W	N,N;A	N,N;An	N,F;AQ(H)(F*1),N;AQ(H)(F*1),F;AQ	7(F),F;B$5270498306774157605,D;B	F,G;Aa	F;Ar$1,F;Ar$63,G;An	G,F;AQ(F)(F*2),H;AQ(F)(H*2),F;An	F,N;AQ	7(N),F;Ar$63,F;l$7,F;AQ(F)(N*1),H;AQ	7(H),H;q	N,F;A$1,(M)(Q*1);g	H,$4;CMOVQGT	F,H;An	H,O;AQ-7(O),F;B	F,(M)(K*1)
B	m+0(FP),D
X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn387(SB)
B	m+0(FP),F
J	40(F),$0;Z	a5;a4:
d
a5:B	32(F),D;B	F,G;a6:A	64a,F;A(D)(F*1),F;A(D)(F*1),F;A	F,L;n(D)(L*1)
A	l1+12(FP),L
C	8(L),H;A$776,(D)(H*1);A	L,L;A	F,(D)(L*1);U	a8;a7:B	F,G;a8:A	60a,D;A	D,80(G)
d

TEXT ·Fn23741(SB),$96-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	48(G),H;j(H)(F*1),F;J	M,F;AG	a0;X	D,D;U	ac;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	H,76a;C	7(M),F;l$-8,F;A	F,60a;u$2,F;A	F,G;B D,(f);A L,8a;B G,16a;P ·gcasmFwdFn22872(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a8;I	D,D;T	a1;A$7,D;U	ac;a1:A	D,64a;B	32(F),H;A	76a,N;j(N)(H*1),M;u$2,M;I	M,M;Z	a2;B	H,80a
A	l1+12(FP),N
W$52,N;A(N)(H*1),G;A	D,L;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	64a,D
B	m+0(FP),F
B	80a,H;A	76a,N;a2:
A	l1+12(FP),M
C	52(M),Q;A(Q)(H*1),G;W$60,M;J	G,M;Z	ab;A	Q,72a
A	l0+8(FP),L
I	L,L;Z	a5;C	356(L),M;A(M)(H*1),M;J	M,G;z	a4;C	348(L),M;A(M)(H*1),M;J	M,G;AM	a3;A	G,F;W$344,L;A(L)(H*1),M;A	M,(H)(F*1);A	G,(H)(L*1);U	ab;a3:C	352(L),M;A(M)(H*1),M;J	M,G;z	aa;a4:C	528(L),M;A(M)(H*1),M;I	M,M;T	a7;a5:I	G,G;Z	ab;B	·_consts+992(SB),M;A(M)(H*1),M;I	M,M;Z	a6;B	·_consts+1000(SB),M;q	M,H;E(H),H;B	64(F),M;g	M,H;z	ag;B	56(F),M;w$4,H;B(H)(M*1),K;B	8(H)(M*1),H;B	Ty0(SB),L;g	K,L;T	af;A	G,68a;B(H),M;B	F,D;A	G,L;B	H,F;k$-32;P	M;k$32
B	m+0(FP),G
J	40(G),$0;T	a8;B	32(G),H;B	·_consts+1008(SB),M;t	D,(H)(M*1);B	·_consts+1016(SB),M;y(H)(M*1);A	64a,D;A	68a,G
B	m+0(FP),F
A	76a,N;A	72a,Q;a6:q	·_consts+1024(SB),H;E(H),H;B	64(F),M;g	M,H;z	ae;B	56(F),M;w$4,H;B(H)(M*1),K;B	8(H)(M*1),H;B	Ty4(SB),L;g	K,L;T	ad;B(H),M;B	F,D;A	G,L;B	H,F;k$-32;P	M;k$32
B	m+0(FP),G
J	40(G),$0;T	a8;B	32(G),H;A	64a,D;A	76a,N;A	72a,Q;U	ab;a7:B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn22852(SB)
B	m+0(FP),F
J	40(F),$0;Z	a9;a8:X	D,D
A D,r0+24(FP)
d
a9:B	32(F),H;A	64a,D;A	76a,N;A	72a,Q;U	ab;aa:A	G,F;W$336,L;A(L)(H*1),M;A	M,(H)(F*1);A	G,(H)(L*1);ab:A	60a,G;AU	G,(H)(N*1);A	D,(H)(Q*1);X	D,D;ac:
A D,r0+24(FP)
d
ad:B	K,D;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:B	K,D;B	Ty3(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);AR	D,D

TEXT ·Fn23762(SB),$0-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	20(L),H;q	F,H;AO(H),H;C	20(G),M;q	F,M;AO(M),M;J	M,H;AK	a0;C	22(L),H;q	F,H;AO(H),H;C	22(G),M;q	F,M;AO(M),M;J	M,H;AV	a4;a0:C	24(L),H;j(H)(F*1),H;C	24(G),M;j(M)(F*1),M;J	M,H;z	a1;C	32(L),H;A(F)(H*1),H;C	32(G),M;A(F)(M*1),M;J	M,H;T	a1;C	46(L),H;j(F)(H*1),H;I	H,H;T	a1;C	46(G),H;j(F)(H*1),H;I	H,H;Z	a5;a1:C	46(G),H;j(F)(H*1),H;C	46(L),M;j(F)(M*1),M;J	M,H;AH	a3;C	44(L),N;j(N)(F*1),N;C	44(G),Q;j(Q)(F*1),Q;A	Q,K;t	H,Q;A	N,H;t	M,N;J	N,Q;AK	a2;I	H,H;Z	a7;C	52(L),M;A(M)(F*1),M;U	a9;a2:X	D,D;U	a6;a3:X	D,D;U	a6;a4:X	D,D
A D,r0+16(FP)
d
a5:A$1,D;a6:
A D,r0+16(FP)
d
a7:W$40,L;R(L)(F*1),L;AF$6,L;AB	a5;W$40,G;R(G)(F*1),G;AF$6,G;AH	a5;X	D,D;U	a6;a8:y	H;a9:C(M)(H*4),N;C-4(N),N;A	N,N;A(F)(N*1),N;I	N,N;Z	ac;I	K,K;Z	ad;C	52(G),Q;A(Q)(F*1),Q;C(Q)(K*4),Q;C-4(Q),Q;C	1(K),O;U	ab;aa:W$-4,Q;ab:A	Q,S;A(F)(S*1),S;J	S,N;Z	ac;y	O;J	O,$2;AK	aa;U	ae;ac:J	H,$1;AG	a8;U	a7;ad:X	D,D;U	a6;ae:X	D,D;U	a6

TEXT ·Fn23911(SB),$16-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;W$-4,H;A	M,(F)(H*1);X	D,D;U	a1;a0:A(H)(F*1),M;C	4(M),N;A	N,(F)(H*1);A	M,M;A(F)(M*1),M;A	K,(F)(M*1);n	L;W$4,G;n	D;a1:C	1(G),M;C	2(G),N;q	F,N;AC(N),N;B	·_consts+1032(SB),Q;C(Q)(N*2),N;A	N,N;C	3(G),Q;A	G,K;R(K)(F*1),K;R(M)(F*1),M;j(F)(N*1),N;R(Q)(F*1),Q;J	K,$48;T	a2;X	K,K;U	a5;a2:A	G,4a;W$-49,K;A	L,O;A	K,S;X	Y,Y;U	a4;a3:n	L;y	K;A	G,Y;A	4a,G;a4:A	L,c;R(c)(F*1),c;C-58(c),G;R	CL,G;J	G,$246;AH	a7;C(Y)(Y*1),G;C(G)(G*4),G;R	R10B,Y;C(G)(c*1),G;C-48(G),G;I	Y,Y;T	a3;R	R12B,K;C(K)(O*1),L;C	1(L),L;A	G,K;A	4a,G;a5:W$-48,M;AC	DIB,M;J	K,M;AV	a7;J	K,N;AG	a7;I	Q,Q;Z	a6;A	L,M;R(M)(F*1),M;J	M,Q;Z	a0;U	a7;a6:A(H)(F*1),G;C	4(G),L;A	L,(F)(H*1);A	G,G;A(F)(G*1),G;A	K,(F)(G*1);n	D;a7:
A D,r0+24(FP)
d

TEXT ·Fn24032(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	96(D),H;A	F,N;t	H,F;J	F,$65536;AK	a0;P Hp6(SB);U	ah;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,68a;B	32(D),G;C-112(N),F;A	F,80(D);C-108(N),F;A	M,(G)(F*1);B D,(f);P ·gcasmFwdFn22857(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	aa;B	32(G),F;I	D,D;Z	a2
A	l0+8(FP),D
W$160,D;A(D)(F*1),D;I	D,D;T	a1;B	G,D;A	68a,N;U	ac;a1:A	68a,N;A	D,Q;X	M,M;B	F,H;B	G,D;U	a7;a2:A	68a,L;C-84(L),H;AU$0,(F)(H*1);C-88(L),H;A	H,64a;A$0,(F)(H*1);C-96(L),H;B$4294967296000000070,N;B	N,(F)(H*1);C-104(L),H;A$0,(F)(H*1);C-100(L),H;A	H,60a;C-80(L),N;A	N,(F)(H*1);W$-104,L;A	L,56a;B	G,D
A	l1+12(FP),G
A	l2+16(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn22862(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;B	32(D),H;A	60a,M;A(M)(H*1),N;I	N,N;T	a3;A	68a,N;U	a4;a3:A	64a,Q;A(Q)(H*1),Q;W	Q,N;A	N,N;r$0,(H)(N*1);A	68a,N;C-92(N),Q;A(Q)(H*1),Q;I	Q,Q;Z	a4;C-83(N),Q;R(H)(Q*1),Q;AF$2,Q;AB	a5;a4:A(M)(H*1),M;U	a6;a5:A	56a,L;B D,(f);A L,8a;P ·gcasmFwdFn22875(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	aa;B	32(G),H;A	68a,N;A	D,M;B	G,D;a6:
A	l0+8(FP),Q
W$160,Q;A(H)(Q*1),Q;I	Q,Q;Z	a8;a7:A	Q,G;A	M,(H)(G*1);U	ac;a8:I	M,M;Z	ac;B	·_consts+992(SB),Q;A(Q)(H*1),Q;I	Q,Q;Z	a9;B	·_consts+1000(SB),Q;q	Q,H;E(H),H;B	64(D),Q;g	Q,H;z	ag;B	56(D),Q;w$4,H;B(H)(Q*1),K;B	8(H)(Q*1),F;B	Ty0(SB),L;g	K,L;T	af;A	M,52a;B(F),G;A	M,L;k$-24;P	G;k$24
B	m+0(FP),G
J	40(G),$0;T	aa;B	32(G),H;B	·_consts+1008(SB),M;t	D,(H)(M*1);B	·_consts+1016(SB),M;y(H)(M*1);B	G,D;A	52a,M;A	68a,N;a9:q	·_consts+1024(SB),H;E(H),H;B	64(D),Q;g	Q,H;z	ae;B	56(D),Q;w$4,H;B(H)(Q*1),K;B	8(H)(Q*1),F;B	Ty4(SB),L;g	K,L;T	ad;B(F),G;A	M,L;k$-24;P	G;k$24
B	m+0(FP),G
J	40(G),$0;Z	ab;aa:
d
ab:B	G,D;A	68a,N;ac:A	N,80(D)
d
ad:B	K,D;B	Ty3(SB),G;P	Tsig(SB);ae:P	Tbnd(SB);af:B	K,D;B	Ty3(SB),G;P	Tsig(SB);ag:P	Tbnd(SB);ah:U	ah

TEXT ·Fn24356(SB),$104-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),Q;A	Q,56a;W$-288,Q;A	Q,80a;A	Q,80(D);A	N,N;B	N,88a;A$0,(F)(N*1);C	8(L),N;A(N)(F*1),N;A	N,76a;W$160,N;A(N)(F*1),L;A	M,G;A	H,M;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14031(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),N;I	D,D;A$0,Q;CMOVLGE	D,Q;B	88a,K;A	Q,(N)(K*1);AV	a0;X	D,D;U	a2;a0:B	·_consts+280(SB),Q;A(Q)(N*1),L;J	L,$6;T	a1;A$81,D;U	a2;a1:J	L,$27;T	a3;A$81,D;a2:
A	l1+12(FP),L
I	L,L;Z	a8;U	a4;a3:A	L,64a;A	56a,G;W$-256,G;B	F,D;A$256,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn25408(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),H;A	56a,M;C-272(M),N;A	D,(H)(N*1);W$-272,M;B	F,D
A	l1+12(FP),L
A$8626955,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),N
A	l1+12(FP),L
C	1620(L),F;A	64a,Q;A	Q,(N)(F*1);B	D,F;B	88a,K;A$56,D;a4:C	1075(L),Q;R(Q)(N*1),Q;AF$6,Q;AB	a8;C	2064(L),Q;A(Q)(N*1),Q;I	Q,Q;Z	a5;W$4,Q;A(Q)(N*1),Q;I	Q,Q;AJ	a8;a5:
A	l0+8(FP),G
A	G,Q;A(Q)(N*1),Q;W$8,Q;A(Q)(N*1),Q;I	Q,Q;AJ	a8;A	D,72a;A(N)(K*1),Q;A	56a,K;C-280(K),O;A	Q,(N)(O*1);C-284(K),Q;A	D,(N)(Q*1);A	80a,H;A	H,Q
A	l3+20(FP),K
A	K,(N)(Q*1);B	F,D;A$8441184,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn24491(SB)
B	m+0(FP),D
J	40(D),$0;Z	a7;a6:X	D,D
A D,r0+32(FP)
d
a7:B	32(D),N;B	D,F
A	l1+12(FP),L
A	72a,D;a8:I	D,D;T	a9;A	76a,G;C	317(G),H;R(N)(H*1),M;AF$0,M;AH	a9;A	D,68a;A	H,84a;W$1096,L;A	L,60a;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn25425(SB)
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),H
W$1104,H;B(H)(F*1),H;A	76a,M;C	304(M),N;B	H,(F)(N*1);A	60a,H;A	H,H;B(H)(F*1),H;W$296,M;B	H,(F)(M*1);A	84a,H;R(H)(F*1),M;AD$1,M;r	DIB,(F)(H*1);A	68a,D;B	G,F;a9:A	56a,G;A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn24369(SB),$88-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,Q;t	N,Q;J	Q,$65536;AV	a1;B	32(D),N;C-16(H),Q;A	Q,80(D);C	17(L),K;R(K)(N*1),K;AF$0,K;AH	a0
B	D,m+0(FP)
A	H,52a;A	M,K;r$1,(N)(K*1);C	8(L),O;A(O)(N*1),O;W$8,O;A(N)(O*1),O;I	O,O;Z	a4
A	L,l0+8(FP)
A	G,l1+12(FP)
A	Q,60a;B	K,72a;U	a8;a0:A	M,G;r$1,(N)(G*1);U	a3;a1:P Hp6(SB);a2:AR	D,D;U	a2;a3:A	H,80(D);X	D,D
A D,r0+24(FP)
d
a4:I	G,G;Z	a3;C	1075(G),F;R(N)(F*1),F;AF$6,F;AB	a3;C	2064(G),F;A(N)(F*1),F;I	F,F;Z	a5;I	L,L;Z	a3;W$4,F;A(N)(F*1),F;I	F,F;AG	a6;U	a3;a5:I	L,L;Z	a3;a6:A	L,F;A(N)(F*1),F;W$8,F;A(N)(F*1),F;I	F,F;AJ	a3;R(N)(K*1),F;C-12(H),K;A	F,(N)(K*1);A	Q,F;A$0,(N)(F*1);A$9093434,M;A	Q,H;A	L,F;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn24491(SB)
B	m+0(FP),F
J	40(F),$0;T	a7;B	F,D;A	52a,H;U	a3;a7:X	D,D
A D,r0+24(FP)
d
a8:C-1(H),S;r$0,(N)(S*1);C	184(O),Y;R(Y)(N*1),c;AF$1,c;AH	aa;C	160(O),c;A(c)(N*1),c;I	c,c;Z	aa;A	c,F;A(N)(F*1),F;W$20,F;q	F,N;E(N),N;B	64(D),F;g	F,N;z	ac;B	56(D),F;w$4,N;B(F)(N*1),M;B	8(F)(N*1),F;B	Ty10(SB),N;g	M,N;T	ab;A	S,68a;A	O,56a;A	Y,64a;B(F),N;C-1(H),M;A	c,L;k$-24;P	N;k$24
B	m+0(FP),H
J	40(H),$0;T	a7;B	32(H),N;A	56a,Q;C	168(Q),K;A	D,(N)(K*1);I	D,D;T	a9;A	68a,K;R(K)(N*1),K;AF$0,K;AH	a9;B	72a,K;r$0,(N)(K*1);B	H,D
A	l1+12(FP),G
A	l0+8(FP),L
A	52a,H;A	Q,O;A	60a,Q;U	aa;a9:A	64a,K;R(K)(N*1),O;AD$2,O;r	R11B,(N)(K*1);B	H,D
A	l1+12(FP),G
A	l0+8(FP),L
A	52a,H;B	72a,K;A	Q,O;A	60a,Q;aa:A	O,O;A(N)(O*1),O;I	O,O;T	a8;U	a4;ab:B	M,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);AR	D,D

TEXT ·Fn2443(SB),$96-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,68a;C-16(H),N;A	N,80(D);C	28(L),Q;A(F)(Q*1),Q;J	Q,$2;T	aa
A	G,l1+12(FP)
A	N,84a;C	56(L),Q;R(Q)(F*1),Q;C	48(L),K;J	Q,$4;T	a0;A	K,Q;B(Q)(F*1),Q;C-8(H),K;B	Q,(F)(K*1);U	a2;a0:
A	L,l0+8(FP)
A	K,80a;C-8(H),G;A	K,L;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ad;I	D,D;T	a1;A$1,D;A	80a,G;U	a9;a1:B	32(F),H;B	F,D
A	l1+12(FP),G
A	l0+8(FP),L
A	84a,N;B	H,F;A	68a,H;a2:C	72(L),Q;R(Q)(F*1),Q;W$64,L;J	Q,$4;T	a3;A	L,Q;B(F)(Q*1),Q;A	N,K;B	Q,(F)(K*1);U	a4;a3:A	L,76a;A	N,G;A$2,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ad;I	D,D;Z	a8;B	32(F),H;B	F,D
A	l1+12(FP),G
A	84a,N;B	H,F;A	68a,H;a4:C-8(H),Q;B(F)(Q*1),L;AQ-2147483647(L),Q;g	Q,$-2147483647;z	a7;A	N,N;B(F)(N*1),F;AQ-2147483647(F),N;g	N,$-2147483647;AM	a5;A$2,L;A$9435437,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;T	ad;U	ac;a5:B	F,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn2712(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),H;I	D,D;T	a6
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);U	ac;a6:A	D,72a;B	·_consts+152(SB),M;A(M)(H*1),G;B	F,D
A	l1+12(FP),L
B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),D
A	l1+12(FP),G
A	G,G;A(G)(D*1),G;W$-8,G;A	G,G;A	72a,L;A	L,(D)(G*1);U	ac;a7:A$1,L;A$9435437,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;T	ad;U	ac;a8:A$2,D;A	76a,G;a9:A$9,L;U	ab;aa:A$2,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;B	D,F;A$1,L;X	D,D;X	G,G;ab:X	M,M;A	M,H;A	G,N;A	D,G;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	ad;ac:A	68a,D;A	D,80(F)
d
ad:
d

TEXT ·Fn2462(SB),$96-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,68a;C-16(H),N;A	N,80(D);C	28(L),Q;A(F)(Q*1),Q;J	Q,$2;T	aa
A	G,l1+12(FP)
A	N,84a;C	56(L),Q;R(Q)(F*1),Q;C	48(L),K;J	Q,$4;T	a0;A	K,Q;B(Q)(F*1),Q;C-8(H),K;B	Q,(F)(K*1);U	a2;a0:
A	L,l0+8(FP)
A	K,80a;C-8(H),G;A	K,L;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ad;I	D,D;T	a1;A$1,D;A	80a,G;U	a9;a1:B	32(F),H;B	F,D
A	l1+12(FP),G
A	l0+8(FP),L
A	84a,N;B	H,F;A	68a,H;a2:C	72(L),Q;R(Q)(F*1),Q;W$64,L;J	Q,$4;T	a3;A	L,Q;B(F)(Q*1),Q;A	N,K;B	Q,(F)(K*1);U	a4;a3:A	L,76a;A	N,G;A$2,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ad;I	D,D;Z	a8;B	32(F),H;B	F,D
A	l1+12(FP),G
A	84a,N;B	H,F;A	68a,H;a4:C-8(H),Q;B(F)(Q*1),L;AQ-2147483647(L),Q;g	Q,$-2147483647;z	a7;A	N,N;B(F)(N*1),F;AQ-2147483647(F),N;g	N,$-2147483647;AM	a5;A$2,L;A$9435437,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;T	ad;U	ac;a5:B	F,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn2711(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),H;I	D,D;T	a6
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1);U	ac;a6:A	D,72a;B	·_consts+152(SB),M;A(M)(H*1),G;B	F,D
A	l1+12(FP),L
B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11547(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ad;B	32(F),D
A	l1+12(FP),G
A	G,G;A(G)(D*1),G;W$-8,G;A	G,G;A	72a,L;A	L,(D)(G*1);U	ac;a7:A$1,L;A$9435437,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;T	ad;U	ac;a8:A$2,D;A	76a,G;a9:A$9,L;U	ab;aa:A$2,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	ad;B	D,F;A$1,L;X	D,D;X	G,G;ab:X	M,M;A	M,H;A	G,N;A	D,G;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	ad;ac:A	68a,D;A	D,80(F)
d
ad:
d

TEXT ·Fn24760(SB),$160-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;A	N,60a;C-64(N),Q;A	Q,72a;A	Q,80(D);C	16(L),K;A	K,92a;A(K)(F*1),O;I	O,O;Z	a0;C	224(O),S;B(S)(F*1),S;AZ	S,S;AG	a9;C	232(O),Y;A(Y)(F*1),Y;I	Y,Y;AG	a8;a0:C	8(L),O;A(O)(F*1),O;J	O,$7;AH	a3;C	952(L),O;B(O)(F*1),O;AZ	O,O;T	a1;X	G,G;U	ac;a1:C	1072(L),S;R(F)(S*1),S;AF$0,S;AH	a2;X	F,F;U	a5;a2:X	G,G;U	ac;a3:
A	G,l1+12(FP)
C	960(L),H;B(H)(F*1),F;B	F,104a;A$2,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24820(SB);B 24a,D
B	m+0(FP),F
B	32(F),H
A	l0+8(FP),L
C	952(L),N;B(N)(H*1),N;B	104a,Q;AZ	Q,Q;A$300000,K;CMOVQLE	K,Q;B	Q,K;An	D,Q;g	D,K;B$-1,K;Aw	K,Q;AZ	N,N;T	a4;X	D,D;U	a6;a4:B	F,D
A	l1+12(FP),G
B	N,O;B	Q,F;a5:B	O,112a;B	F,96a;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24820(SB);B 24a,D;B	112a,F;B	F,H;An	D,F
B	m+0(FP),N
B	32(N),Q;g	D,H;B$-1,H;Aw	H,F
A	l0+8(FP),L
B	F,D;B	Q,H;B	N,F;B	96a,Q;a6:AZ	Q,Q;T	a7
A	l2+16(FP),M
A	60a,N;A	72a,Q;A	92a,K;B	D,G;B	H,F
B	m+0(FP),D
A	l3+20(FP),H
U	ac;a7:g	D,Q;B	D,G;CMOVQGT	Q,D;AZ	G,G;Aw	Q,D
A	l2+16(FP),M
A	60a,N;A	72a,Q;A	92a,K;B	H,F;B	D,G
B	m+0(FP),D
A	l3+20(FP),H
U	ac;a8:AZ	S,S;Z	ab;a9:C	256(O),G;B(G)(F*1),G;AZ	G,G;AG	aa;X	G,G;U	ac;aa:A	O,64a;B	G,120a;B D,(f);A L,8a;P ·gcasmFwdFn24802(SB);E 16a,D;A	64a,G;W$224,G;A	D,L
B	m+0(FP),D
B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn25426(SB);B 16a,D;B	120a,G;B	G,F;An	D,F
B	m+0(FP),H
B	32(H),M;g	D,G;B$-1,G;Aw	G,F;B	H,D
A	l0+8(FP),L
A	l3+20(FP),H
A	60a,N;A	72a,Q;A	92a,K;B	F,G;B	M,F
A	l2+16(FP),M
U	ac;ab:X	G,G;ac:AZ	G,G;AK	ao;B	G,128a;C	8(L),G;A	G,88a;A(F)(G*1),G;A	G,84a;W$1096,L;A	L,80a;B D,(f);A L,8a;P ·gcasmFwdFn25425(SB);A	84a,G;J	G,$7;A$1,G;A$2,F;Ah	F,G;J	G,$1;T	ad;A$1360,D;U	ae;ad:A$1368,D;ae:A	D,76a
A	l0+8(FP),G
W$1112,G
B	m+0(FP),D
A	80a,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn25427(SB);B 16a,D
B	m+0(FP),F
B	32(F),F;B	F,144a
A	l0+8(FP),H
A	76a,M;W	M,H;A	H,H;An(F)(H*1),D;A$1000,L;B D,(f);B L,8a;P ·gcasmH195(SB);B 16a,D;B	144a,F;A	88a,H;A(H)(F*1),M;J	M,$4;Z	ag
A	l0+8(FP),L
C	136(L),N;C	120(L),Q;B(Q)(F*1),Q;B(N)(F*1),N;g	Q,$-1;Z	af;A	60a,M;C-16(M),H;A	H,H;B	Q,(F)(H*1);C-24(M),H;B	N,(F)(H*1);C-32(M),H;B	D,(F)(H*1);W$-32,M
B	m+0(FP),D
A$9026633,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),D
J	40(D),$0;T	am;B	32(D),F;U	ah;af:A	60a,M;C-40(M),H;B	N,(F)(H*1);C-48(M),H;B	D,(F)(H*1);W$-48,M
B	m+0(FP),D
A$9026564,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),D
J	40(D),$0;T	am;B	32(D),F;U	ah;ag:A	92a,H;A(H)(F*1),H;W$440,H;A(H)(F*1),H;A	60a,N;W$-56,N;B	D,(F)(N*1);A	72a,M;A	M,N;I$16777216,H;A$8842769,H;A$8724337,Q;AE	Q,H;A	H,(F)(N*1)
B	m+0(FP),D
A	l0+8(FP),L
A$8599684,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),D
J	40(D),$0;T	am;B	32(D),F;ah:
A	l3+20(FP),H
A	H,H;A$28,(F)(H*1);A	92a,N;A(F)(N*1),L;I	L,L;T	ai;B	128a,G;A	60a,N;U	ao;ai:A	88a,N;A(F)(N*1),F;J	F,$8;AB	aj;A$28,F;U	al;aj:B	H,136a;A	L,68a;B D,(f);A L,8a;P ·gcasmFwdFn24323(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;T	ak;A	68a,H;W$440,H;AD$4,(F)(H*1);ak:
A	l2+16(FP),H
A	H,H;r$1,(F)(H*1);B	136a,H;A(H)(F*1),F;B	G,D;al:
A	l0+8(FP),L
A	F,G;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24743(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;Z	an;am:X	D,D
A D,r0+24(FP)
d
an:B	F,D;B	128a,G;A	60a,N;ao:A	N,80(D);AW$63,G;B	G,D
A D,r0+24(FP)
d

TEXT ·Fn24794(SB),$152-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;C-80(H),N;A	N,80(D);C	4(G),Q;A(Q)(F*1),K;I	K,K;Z	a4;C	8(G),O;A(O)(F*1),S;I	S,S;Z	a3
B	D,m+0(FP)
A	H,88a;A	K,Y;R(F)(Y*1),Y;J	Y,$91;T	a0
A	L,l0+8(FP)
C-4(H),O;n	K;A	K,(F)(O*1);C-4(H),K;C-64(H),O;A	K,K;A	O,O;A(F)(K*1),Y;B$0,(F)(O*1);X	M,M;U	b5;a0:I	M,M;Z	a6;C	12(G),N;J	G,$-12;Z	a1;A	N,Y;B$0,(F)(Y*1);a1:C	20(G),Y;J	G,$-20;Z	a2;A	Y,c;B$0,(F)(c*1);a2:X	L,L;U	a9;a3:A$2,G;U	a5;a4:A$2,G;a5:A	H,80(D);A	G,D
A D,r0+24(FP)
d
a6:B(Q)(F*1),L;W$12,G;B	L,(F)(G*1);a7:X	G,G;U	a5;a8:A	c,L;a9:C(L)(K*1),c;A	c,c;R(c)(F*1),c;I	c,c;Z	ak;C-48(c),M;R	DIB,M;J	M,$10;AH	ab;C-37(c),M;J	M,$9;AG	aa;J	c,$37;Z	ac;J	c,$46;Z	ab;U	aj;aa:J	c,$58;Z	ab;C-65(c),M;J	M,$5;z	ab;W$-97,c;J	c,$5;AM	aj;ab:C	1(L),c;J	S,c;T	a8;U	ai;ac:C(L)(K*1),c;C	1(c),c;A	c,c;R(c)(F*1),c;J	c,$50;Z	ad;W$-50,c;Af	c;U	ae;ad:C(L)(K*1),M;C	2(M),M;A	M,M;R(M)(F*1),c;W$-53,c;Af	c;ae:I	c,c;Z	af;C	1(L),c;U	ag;af:C	3(L),c;ag:C(c)(K*1),M;J	c,S;AB	ah;A	S,80a;A	Y,64a;t	c,S;B	D,128a;X	D,D;A	D,60a;U	ax;ah:B	D,136a;X	D,D;A	D,100a;B	136a,D;U	al;ai:J	G,$-12;A$0,L;A$0,M;U	an;aj:A	L,c;X	M,M;X	L,L;A	L,100a;A	c,L;U	al;ak:A	L,c;X	M,M;X	L,L;A	L,100a;A	c,L;al:J	c,S;Z	am;X	L,L;U	at;am:J	G,$-12;A	L,S;A	100a,L;an:T	ao;J	G,$-20;U	aq;ao:I	S,S;T	ap;J	G,$-20;U	aq;ap:C	16(G),c;A	S,(F)(c*1);A	N,N;A	K,(F)(N*1);J	G,$-20;aq:T	ar;A$1,L;U	at;ar:I	L,L;T	as;A$1,L;U	at;as:C	24(G),N;A	L,(F)(N*1);A	Y,N;A	M,(F)(N*1);A$1,L;at:I	L,L;Z	a6;A(O)(F*1),M;J	M,$45;AM	av
A	G,l1+12(FP)
I	M,M;Z	au;B	F,112a;A	M,96a;A(Q)(F*1),G;C-64(H),L;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB)
B	m+0(FP),D
B	112a,F;A	88a,H;A	96a,M;au:C-64(H),G;C(H)(M*1),H;C-64(H),H;A	H,H;r$0,(F)(H*1);A	80(D),M;A	M,92a;C-16(M),F;A	F,80(D);W$-4,M;A$1,L;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn25401(SB);E 24a,D
A	l1+12(FP),F
W$46,F
B	m+0(FP),H
q	32(H),F;A	92a,N;A	N,80(H);I	D,D;SETGT	R8B;R	R8B,N;X$1,N;r	R8B,(F);B	H,D;A	88a,H;X	G,G;U	a5;av:W$46,G;r$1,(F)(G*1);U	a7;aw:A	Y,60a;A	64a,Y;ax:A	60a,Y;C(Y)(M*1),D;A	D,D;R(D)(F*1),D;I	D,D;Z	b3;A	D,108a;l$223,D;W$-65,D;R	AL,D;J	D,$26;AH	b1;A	108a,H;C-48(H),D;R	AL,D;J	D,$10;AB	ay;A	88a,H;U	b1;ay:C-45(H),D;J	D,$2;AB	az;A	88a,H;U	b1;az:J	H,$126;T	b0;A	88a,H;U	b1;b0:J	H,$95;T	b2;A	88a,H;b1:n	Y;J	S,Y;T	aw;J	G,$-12
B	m+0(FP),D
A	64a,Y;A	L,c;A	S,L;A	c,S;U	an;b2:A	88a,H;b3:W	Y,c
B	m+0(FP),D
A	80a,S;A	64a,Y;A	60a,D;A	D,100a
B	m+0(FP),D
U	al;b4:
A	l0+8(FP),L
A	c,M;b5:C(M)(Y*1),c;A	c,L;R(F)(L*1),L;I	L,L;Z	b6;J	L,$93;Z	b6;C	1(M),c;C-1(S),L;J	L,c;AB	b4;A$1,L;U	b8;b6:I	M,M;T	b7;A$2,L;U	b8;b7:A(F)(K*1),S;A	S,(F)(O*1);C-60(H),O;A	M,(F)(O*1);A	c,(F)(K*1);X	L,L;b8:I	L,L;T	bc;C-64(H),K;C-60(H),O;A(K)(F*1),K;A(F)(O*1),O;C	12(G),S;J	G,$-12;Z	b9;A	S,Y;B$0,(F)(Y*1);b9:C	20(G),Y;J	G,$-20;Z	ba;A	Y,c;B$0,(F)(c*1);ba:I	O,O;Z	bb;X	L,L;U	bp;bb:X	L,L;X	M,M;X	c,c;X	L,L;A	L,68a;X	L,L;U	bd;bc:A$3,G;U	a5;bd:J	L,O;Z	be;X	L,L;U	bl;be:J	G,$-12;A	68a,L;bf:T	bg;J	G,$-20;U	bi;bg:I	L,L;T	bh;J	G,$-20;U	bi;bh:C	16(G),O;A	L,(F)(O*1);A	S,O;A	K,(F)(O*1);J	G,$-20;bi:T	bj;A$1,L;U	bl;bj:I	c,c;T	bk;A$1,L;U	bl;bk:C	24(G),K;A	c,(F)(K*1);A	Y,K;A	M,(F)(K*1);A$1,L;bl:I	L,L;Z	bm;W$46,G;r$1,(F)(G*1);U	a7;bm:B(Q)(F*1),H;A	N,Q;ROLQ$32,H;B	H,(F)(Q*1)
A	l0+8(FP),L
A$9561724,G;A	N,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),F
J	40(F),$0;T	bn;B	F,D;A	88a,H;U	bc;bn:X	D,D
A D,r0+24(FP)
d
bo:A	c,L;bp:C(L)(K*1),c;A	c,c;R(c)(F*1),c;I	c,c;Z	c0;C-48(c),M;R	DIB,M;J	M,$10;AH	br;C-37(c),M;J	M,$9;AG	bq;J	c,$37;Z	bs;J	c,$46;Z	br;U	bz;bq:J	c,$58;Z	br;C-65(c),M;J	M,$5;z	br;W$-97,c;J	c,$5;AM	bz;br:C	1(L),c;J	O,c;T	bo;U	by;bs:C(L)(K*1),c;C	1(c),c;A	c,c;R(c)(F*1),c;J	c,$50;Z	bt;W$-50,c;Af	c;U	bu;bt:C(L)(K*1),M;C	2(M),M;A	M,M;R(M)(F*1),c;W$-53,c;Af	c;bu:I	c,c;Z	bv;C	1(L),c;U	bw;bv:C	3(L),c;bw:C(c)(K*1),M;J	c,O;AB	bx;A	N,84a;A	Q,104a;A	O,76a;t	c,O;B	D,120a;X	D,D;A	D,72a;B	120a,D;U	c2;bx:A	L,68a;A	c,L;X	c,c;U	bd;by:J	G,$-12;A$0,c;A$0,M;A	O,L;U	bf;bz:X	M,M;X	c,c;A	L,68a;U	bd;c0:X	M,M;X	c,c;A	L,68a;U	bd;c1:A	104a,Q;A	N,72a;A	84a,N;c2:A	72a,N;C(N)(M*1),Q;A	Q,Q;R(Q)(F*1),Q;I	Q,Q;Z	c8;A	Q,108a;l$223,Q;W$-65,Q;R	R9B,Q;J	Q,$26;AH	c6;A	108a,Q;C-48(Q),D;R	AL,D;J	D,$10;AB	c3
B	m+0(FP),D
U	c6;c3:C-45(Q),D;J	D,$2;AB	c4
B	m+0(FP),D
U	c6;c4:J	Q,$126;T	c5
B	m+0(FP),D
U	c6;c5:J	Q,$95;T	c7
B	m+0(FP),D
c6:n	N;J	O,N;T	c1;J	G,$-12;A	84a,N;A	104a,Q;A	O,c;U	bf;c7:
B	m+0(FP),D
c8:C(N)(c*1),Q;A	84a,N;A	76a,O;A	72a,c;A	L,68a;A	Q,L;A	104a,Q;U	bd

TEXT ·Fn25007(SB),$128-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),Q;A	96(D),F;A	Q,K;t	F,K;J	K,$65536;AV	a2;B	32(D),F;C-16(Q),K;A	K,80(D);A	M,K;A(K)(F*1),O;I	O,O;Z	a1;C	204(G),S;R(F)(S*1),S;AF$0,S;AH	a0
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	Q,88a;B	K,104a;A	O,76a;U	a6;a0:X	G,G;U	a4;a1:X	G,G;U	a4;a2:P Hp6(SB);a3:AR	D,D;U	a3;a4:A	Q,80(D);A	G,D
A D,r0+24(FP)
d
a5:B	F,D
A	l1+12(FP),G
A	l0+8(FP),L
A	88a,Q;A	76a,O;B	K,F;B	104a,K;a6:A	O,S;A(S)(F*1),S;I	S,S;Z	a9;A	O,H;U	a8;a7:A	S,O;A	N,S;a8:A	S,N;A(N)(F*1),N;I	N,N;T	a7;A	O,72a;A	O,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·Fn25007(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	an;I	D,D;T	ar;B	32(F),K;A	72a,O;A	O,O;A(O)(K*1),O;I	O,O;Z	a5;U	aq;a9:C	20(O),S;C	8(O),Y;A	Y,92a;A(Y)(F*1),N;A(S)(F*1),S;C	4(O),c;I	N,N;T	aa;J	S,$2;T	al;A$2,S;aa:A	c,84a;A	c,K;B	K,96a;A(K)(F*1),H;W$-4,Q;A	S,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn25009(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	an;I	D,D;Z	ab;J	D,$81;Aq	SIB;R	SIB,H;U	ac;ab:X	H,H;ac:I	H,H;Z	ad;A	88a,Q;A	D,G;B	F,D;U	a4;ad:B	32(F),H;A	88a,N;C-4(N),Q;A(Q)(H*1),Q;I	Q,Q;T	ae;B	F,D;A	N,Q;B	104a,K;A	76a,O;A	92a,Y;A	84a,c;B	H,F;U	al;ae:A	92a,K;A(K)(H*1),M;J	M,Q;Z	ak;A	M,O;t	Q,O;J	M,O;AB	af;A$43,D;U	ai;af:T	ag;X	D,D;U	ai;ag:I	O,O;T	ah;B	96a,G;A(H)(G*1),G;r$0,(H)(G*1);A$0,(H)(K*1);X	D,D;U	ai;ah:B	H,112a;A	O,80a;B	96a,N;A(N)(H*1),L;t	O,M;C(M)(L*1),G;B	F,D;A	O,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	92a,F;A	80a,H;B	112a,N;A	H,(N)(F*1);B	96a,Q;A(Q)(N*1),Q;W	Q,H;A	H,H;r$0,(N)(H*1);B	N,H;A	88a,N;A	F,K;X	D,D
B	m+0(FP),F
ai:I	D,D;Z	aj;A	N,Q;A	D,G;B	F,D;U	a4;aj:B	F,D;A	N,Q;A	76a,O;A	K,Y;A	84a,c;B	H,F;B	104a,K;U	al;ak:B	F,D;A	84a,L;B D,(f);A L,8a;P ·gcasmFwdFn25153(SB)
B	m+0(FP),D
J	40(D),$0;T	an;B	32(D),F;A	88a,Q;B	104a,K;A	76a,O;A	92a,Y;A	84a,c;al:A(F)(Y*1),G;I	G,G;Z	am;X	G,G;U	a4;am:A	c,L;B D,(f);A L,8a;P ·gcasmFwdFn25153(SB)
B	m+0(FP),D
J	40(D),$0;T	an;B	32(D),H;q	·_consts+1040(SB),H;E(H),H;B	64(D),M;g	M,H;z	ap;B	56(D),M;w$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty4(SB),L;g	N,L;T	ao;B(F),G;A	76a,L;k$-40;P	G;k$40
B	m+0(FP),G
J	40(G),$0;T	an;B	32(G),F;B	104a,L;A$0,(F)(L*1);B	G,D;A	88a,Q;X	G,G;U	a4;an:X	D,D
A D,r0+24(FP)
d
ao:B	N,D;B	Ty3(SB),G;P	Tsig(SB);ap:P	Tbnd(SB);aq:B	F,D;A	88a,Q;X	G,G;U	a4;ar:A	88a,Q;A	D,G;B	F,D;U	a4

TEXT ·Fn251(SB),$104-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,56a;C-16(H),M;A	M,80(D);C	28(L),N;A(F)(N*1),N;I	N,N;T	a1;C	16(L),N;A(N)(F*1),N;C-24(N),Q;A	Q,K;R(K)(F*1),K;I	K,K;T	a0;C	16(N),G;A(G)(F*1),L;B D,(f);A L,8a;P ·gcasmFwdFn195(SB)
B	m+0(FP),G
J	40(G),$0;T	a2;U	a3;a0:
A	G,l1+12(FP)
A	M,88a;A	N,80a;A	Q,68a;B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a2;A	D,76a;B	32(G),F
A	l1+12(FP),N
C	8(N),Q;A$775,(F)(Q*1);A	N,N;A	D,(F)(N*1);A	80a,N;W$-20,N;A	N,N;q	F,N;E(N),N;A	56a,Q;W$-8,Q;A$4,(F)(Q*1);A	88a,H;A	H,Q;B	N,(F)(Q*1);A	D,L;A$13,M;B	G,D;A$8916319,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a2;A	68a,L;A	88a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn252(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;A	76a,L;A$8926112,G;A$8,M;A	88a,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a2;A	80a,L;B D,(f);A L,8a;P ·gcasmFwdFn13540(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a2;B	32(G),F;C	20(D),H;A(H)(F*1),H;I	H,H;Z	a3;A	D,72a;C	16(D),N;A(N)(F*1),N;X	L,L;U	a5;a1:B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
J	40(G),$0;Z	a3;a2:
d
a3:A	56a,D;A	D,80(G)
d
a4:y	H;A	Q,N;a5:C	8(D),Q;R(Q)(F*1),Q;AF$2,Q;AB	a6;C	16(N),Q;U	a8;a6:C	24(N),Q;C	8(N),K;R(K)(F*1),K;C	32(N),O;A(Q)(F*1),Q;J	K,$12;Z	a7;A	Q,L;A	O,Q;U	a8;a7:A	N,K;A(F)(K*1),N;A	Q,L;A	O,Q;a8:C	8(N),K;R(K)(F*1),K;I	K,K;Z	ab;A	N,84a;A	L,60a;A	Q,92a;A	H,64a;B	G,D;A	L,G;A	N,M;A	76a,L;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13284(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),H;I	D,D;T	a9;A	72a,D;B	F,G;A	60a,L;A	92a,Q;B	H,F;A	64a,H;U	ab;a9:A	84a,N;C	9(N),Q;R(Q)(H*1),Q;I	Q,Q;T	aa;A	72a,D;B	F,G;A	60a,L;A	92a,Q;B	H,F;A	64a,H;U	ab;aa:A	N,N;A(H)(N*1),N;n(H)(N*1);A	72a,D;B	F,G;A	60a,L;A	92a,Q;B	H,F;A	64a,H;ab:J	H,$1;T	a4;U	a3

TEXT ·Fn25116(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;C-32(F),N;B	32(D),Q;A	N,80(D);J	M,$31;T	a4
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	F,60a;A	N,72a;C	16(L),F;B	·_consts+1048(SB),N;W	G,N;C	7212(G),K;A	K,64a;C	7221(G),O;C	7214(G),M;A(F)(Q*1),F;A	F,68a;r$31,(Q)(N*1);B	·_consts+1056(SB),F;W	G,F;AU$-1281,(Q)(F*1);B	·_consts+1064(SB),F;W	G,F;j(F)(Q*1),F;A	F,N;u$8,F;v$8,N;AD	F,N;j	N,F;B	·_consts+1072(SB),S;W	G,S;j(S)(Q*1),S;B	·_consts+1080(SB),Y;W	G,Y;A	K,(Q)(Y*1);A	S,K;u$8,S;v$8,K;AD	S,K;j	K,S;B	·_consts+1088(SB),Y;W	G,Y;r	R10B,(Q)(Y*1);v$8,F;B	·_consts+1096(SB),K;W	G,K;r	DL,(Q)(K*1);B	·_consts+1104(SB),F;W	G,F;r	R8B,(Q)(F*1);B	·_consts+1112(SB),F;W	G,F;A	O,(Q)(F*1);B	·_consts+1120(SB),F;W	G,F;AU$-3841,(Q)(F*1);v$8,S;B	·_consts+1128(SB),F;W	G,F;r	R12B,(Q)(F*1);A$62,G;A$7,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn25117(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;A	68a,N;W$216,N;A	N,76a;A(N)(F*1),L;A	64a,G;A$3,M;A$16384,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14035(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;I	D,D;AK	a0;B	32(F),H;B	·_consts+280(SB),N;A(H)(N*1),N;A	60a,M;C-16(M),Q;A	N,(H)(Q*1);W$-16,M;B	F,D
A	l0+8(FP),L
A$9537630,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	D,F;a0:
A	l1+12(FP),M
C	7215(M),N;B	F,D
A	l0+8(FP),L
A	M,G;A	N,M;A$4,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn25118(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;A	76a,N;A(N)(F*1),L
A	l1+12(FP),G
W$7219,G;A$2,M;A$16384,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn14035(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;I	D,D;AV	a1;B	F,D;A	60a,F;U	a4;a1:B	32(F),H;B	·_consts+280(SB),N;A(H)(N*1),N;A	72a,M;A	M,Q;A	N,(H)(Q*1);B	F,D
A	l0+8(FP),L
A$9537630,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),F
J	40(F),$0;Z	a3;a2:
d
a3:B	F,D;A	60a,F;a4:A	F,80(D)
d

TEXT ·Fn25128(SB),$128-20
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),G;A	80(D),F;A	F,76a;W$-32,F;A	F,92a;A	F,80(D);C	280(L),F;A	F,100a;A(F)(G*1),L;A	L,80a;B D,(f);A L,8a;P ·gcasmFwdFn24802(SB);E 16a,D;A	80a,L;A	D,G
B	m+0(FP),D
B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn24396(SB);B 16a,D
B	m+0(FP),G
B	32(G),F;AZ	D,D;AV	a6;AQ-1(D),H;g	H,$3599998;z	a0;A$3,Q;A$15,H;U	a2;a0:C	500(D),H;A	H,H;A$2199023256,N;Aa	N,H;AW$41,H;g	D,$14500;AB	a1;A$3,Q;U	a2;a1:j	H,N;A$3435973837,Q;Aa	N,Q;AW$34,Q;g	D,$254499;A$50,N;CMOVLHI	N,Q;a2:
A	l0+8(FP),N
C	296(N),K;A	Q,(F)(K*1);I	Q,Q;T	a3;B	D,104a;B	F,112a;A	Q,88a;A	H,84a;P ·gcasmH261(SB);A	88a,D;I	D,D
B	m+0(FP),G
B	112a,F;A	84a,H
A	l0+8(FP),N
A	D,Q;B	104a,D;a3:Z	a9;j	H,K;C	292(N),O;B	D,L;A	K,D;B	F,M;X	F,F;DIVL	Q;J	H,Q;A$1,F;Ah	F,D;A	D,(M)(O*1);A	100a,F;A(F)(M*1),F;I	F,F;Z	a5;C	1075(F),H;R(M)(H*1),H;AF$6,H;AB	a5;C	2064(F),H;A(H)(M*1),H;I	H,H;Z	a4;W$4,H;A(M)(H*1),H;I	H,H;AJ	a5;a4:C	264(N),H;A(H)(M*1),H;A	76a,N;C-12(N),K;A	K,K;A	Q,(M)(K*1);C-16(N),Q;A	Q,Q;A	D,(M)(Q*1);W$-24,N;B	L,(M)(N*1);A	92a,N;A	N,Q;A	H,(M)(Q*1);B	G,D;A	F,L;A$9095962,G;A	N,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24489(SB)
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),F;B	D,G;B	F,M;a5:A	80(G),F;A	F,96a;C-16(F),H;A	H,80(G);C-8(F),H;W$-8,F;A	F,100a;B$0,(M)(F*1);B	G,D;X	L,L;A$1000000000,G;A	H,M;B D,(f);A L,8a;B G,16a;A M,24a;P ·gcasmFwdFn37745(SB);E 32a,D
B	m+0(FP),F
B	32(F),H;A	100a,N;B(H)(N*1),N
A	l0+8(FP),Q
W$304,Q;AW$1,N;B$-8543223759426509416,D;B	F,G;MULQ	N;AW$28,F;A	96a,N;A	N,80(G);B	F,(H)(Q*1);X	D,D;U	a7;a6:A	100a,H;A(H)(F*1),L;B	G,D;A$8453795,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn24486(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;B	F,G;A$28,D;a7:A	76a,F;A	F,80(G)
A D,r0+16(FP)
d
a8:X	D,D
A D,r0+16(FP)
d
a9:P	Tdiv(SB);AR	D,D

TEXT ·Fn25166(SB),$16-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),D;A	L,F;A(F)(D*1),H;C	62(L),N;R(N)(D*1),Q;B	·_consts+1136(SB),K;W	Q,K;R(K)(D*1),K;l	G,K;C(H)(K*4),O;A	O,S;A(S)(D*1),S;I	S,S;Z	a0;A	N,4a;X	Y,Y;U	a3;a0:X	H,H;a1:C	4(L),N;A(D)(N*1),N;W	K,N;A	N,N;r	CL,(D)(N*1);A(D)(F*1),G;C(G)(K*4),G;A	G,G;A	M,(D)(G*1);C	8(L),G;A(D)(G*1),G;W	K,G;A	G,G;r	SIB,(D)(G*1);C	60(L),G;j(D)(G*1),F;n	F;AU	F,(D)(G*1)
d
a2:A	N,M;A	4a,N;a3:A	S,0a;C	8(L),c;A(D)(c*1),S;W	K,S;A	S,S;R(D)(S*1),S;R	R13B,N;J	S,N;AB	a4;A	O,N;A	M,(D)(N*1);A(D)(c*1),M;W	K,M;A	M,M;R(D)(M*1),N;X	Y,N;r	R8B,(D)(M*1);A(D)(c*1),M;W	K,M;A	M,M;R(D)(M*1),N;r	R13B,(D)(M*1);C	4(L),M;A(D)(M*1),O;W	K,O;A	O,O;R(D)(O*1),c;X	G,c;r	R15B,(D)(O*1);A(D)(M*1),M;W	K,M;A	M,M;R(D)(M*1),O;r	CL,(D)(M*1);A(D)(F*1),H;A	4a,M;R(M)(D*1),Q;X	O,G;X	N,Y;A	0a,N;U	a5;a4:A	M,N;A	4a,M;a5:B	·_consts+1136(SB),O;W	Q,O;R(O)(D*1),O;n	K;l	O,K;C(H)(K*4),O;A	O,S;A(D)(S*1),S;n	Y;I	S,S;T	a2;A	N,M;A	Y,H;U	a1

TEXT ·Fn2540(SB),$88-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),Q;A	Q,68a;C-16(Q),K;A	K,80(D);C	28(L),O;A(O)(F*1),O;J	O,$1;T	a1;B	·_consts+152(SB),O;C	56(L),S;R(S)(F*1),S;C	48(L),Y;A(O)(F*1),O;J	S,$8;T	a5
A	G,l1+12(FP)
A	Y,S;A(S)(F*1),S;I	O,O;Z	a7;C	16(S),c;A(c)(F*1),c;J	c,O;Z	a7;C	16(O),L;R(L)(F*1),L;AF$0,L;AB	a8;C	312(c),L;A(L)(F*1),L;I	L,L;Z	a0;W$328,c;A(c)(F*1),c;y	L;U	ab;a0:X	L,L;U	a9;a1:A$1,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;A$1,G;X	F,F;X	L,L;X	H,H;X	M,M;U	a3;a2:
d
a3:A	M,N;A	L,M;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;a4:A	68a,D;A	D,80(F)
d
a5:I	O,O;T	a6;A$9,G;A$1,F;X	L,L;A$18,H;A	Y,M;U	a3;a6:C	4(O),K;A(K)(F*1),L;W$20,L;A$3,G;A$1,F;X	H,H;A	Y,M;U	a3;a7:C-8(S),G;A	G,G;A(G)(F*1),G;B	·_consts+160(SB),L;W	G,L;A(L)(F*1),L;C-4(Q),H;A	H,H;A	L,(F)(H*1);B	·_consts+168(SB),L;W	G,L;A(L)(F*1),L;C-8(Q),H;A	H,H;A	L,(F)(H*1);B	·_consts+176(SB),L;W	G,L;A(L)(F*1),L;C-12(Q),H;A	H,H;A	L,(F)(H*1);B	·_consts+184(SB),L;W	L,G;A(G)(F*1),G;A	K,L;B	L,72a;A	G,(F)(L*1);B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a2;B	32(G),F
A	l1+12(FP),H
C	8(H),M;A$775,(F)(M*1);A	H,H;A	D,(F)(H*1);A	D,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn13263(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;A	68a,H;W$-4,H;q	H,F;E(F),M
A	l1+12(FP),L
X	G,G;B D,(f);A L,8a;B G,16a;B M,24a;P ·gcasmFwdFn11558(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;A	68a,H;W$-8,H;q	H,F;E(F),M
A	l1+12(FP),L
A$1,G;B D,(f);A L,8a;B G,16a;B M,24a;P ·gcasmFwdFn11558(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;A	68a,H;W$-12,H;q	H,F;E(F),M
A	l1+12(FP),L
A$2,G;B D,(f);A L,8a;B G,16a;B M,24a;P ·gcasmFwdFn11558(SB)
B	m+0(FP),D
J	40(D),$0;T	a2;B	32(D),F;B	72a,H;q	H,F;E(F),M
A	l1+12(FP),L
A$3,G;B D,(f);A L,8a;B G,16a;B M,24a;P ·gcasmFwdFn11558(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;U	a4;a8:W$8,c;A(c)(F*1),c;J	c,O;AP	BL;R	BL,L;Z	a9;I	c,c;T	a8;a9:I	L,L;Z	a5;U	a7;aa:W$4,c;y	L;ab:A	c,H;A(H)(F*1),H;J	H,O;AP	SIB;R	SIB,H;Z	ac;I	L,L;T	aa;A	H,L;U	a9;ac:A	H,L;U	a9

TEXT ·Fn25499(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),G;A	96(D),F;A	G,H;t	F,H;J	H,$65536;AK	a0;P Hp6(SB);U	aj;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,60a;B	32(D),F;C-16(G),H;A	H,80(D);C-4(G),H;A	H,68a;A$0,(F)(H*1);W$-4,G;A	G,64a;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn25490(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	aa;I	D,D;AJ	ab;B	32(F),Q;U	a2;a1:B	32(F),Q;a2:
A	l0+8(FP),L
C	1352(L),K;C	1220(L),O;A(O)(Q*1),O;A	68a,S;A(Q)(S*1),G;A(K)(Q*1),N;I	O,O;T	a3;C	1216(L),K;A(K)(Q*1),O;a3:B	64(F),Q;E	O,K;g	Q,K;z	ai;B	56(F),Q;w$4,K;B(Q)(K*1),O;B	8(Q)(K*1),Q;B	Ty8(SB),K;g	O,K;T	ah;A	D,56a;B(Q),K;A	D,M;X	H,H;B	F,D;B	Q,F;k$-24;P	K;k$24
B	m+0(FP),Q
J	40(Q),$0;T	aa;B	32(Q),F;I	D,D;AV	a8;Z	a6
A	l0+8(FP),L
C	328(L),H;A(H)(F*1),H;I	H,H;Z	a5;C	8(H),M;R(M)(F*1),M;I	M,M;T	a4;A	H,M;A(M)(F*1),M;C	9(M),N;A	56a,K;J	K,N;T	a7;W$4,H;q	F,H;C	1516(L),N;C	24(L),O;E(H),H;t	M,(F)(N*1);A(O)(F*1),N;I	N,N;Z	ac;C	4(L),N;A(N)(F*1),N;C	16(L),O;B(F)(O*1),O;XORQ	H,O;B	O,S;AW$33,O;XORQ	S,O;B$-49064778989728563,S;Aa	O,S;B	S,O;AW$33,S;XORQ	S,O;B$-4265267296055464877,S;Aa	O,S;C	28(L),O;A(O)(F*1),O;B	S,Y;AW$33,S;XORQ	S,Y;C-64(O),S;Af	S;A	S,G;AW	G,Y;C(N)(Y*4),S;A	S,S;A(S)(F*1),S;I	S,S;Z	ac;A	L,S;A(S)(F*1),S;A$1,G;U	af;a4:A	56a,K;U	a7;a5:A	56a,K;U	a7;a6:
A	l0+8(FP),L
A	56a,K;a7:C	336(L),H;A(H)(F*1),H;W$12,H;t	K,D;W	D,(F)(H*1);B	Q,D;A	64a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn25490(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	aa;I	D,D;AG	a1;U	ab;a8:J	D,$-504;Z	a9;B	Q,F;A$-902,D;U	ab;a9:
A	l0+8(FP),G
W$336,G;A(G)(F*1),G;W$12,G;A	56a,L;t	L,(F)(G*1);B	Q,F;X	D,D;U	ab;aa:X	D,D
A D,r0+16(FP)
d
ab:A	60a,G;A	G,80(F)
A D,r0+16(FP)
d
ac:X	G,G;ad:I	G,G;Z	a7;C	92(G),H;R(H)(F*1),H;AF$1,H;AH	a7;C	60(G),H;t	M,(F)(H*1);U	a7;ae:A	Q,Y;A	c,G
B	m+0(FP),Q
af:C(S)(Y*8),c;A	c,c;B(F)(c*1),c;g	c,H;Z	ag;C	1(G),c;n	Y;E	O,G;A$-1,Q;u	G,Q;E	Q,Q;NOTQ	Q;l	Y,Q;C(N)(Q*4),Y;A	Y,Y;A(Y)(F*1),Y;J	Y,c;AB	ae
B	m+0(FP),Q
U	ac;ag:C	8(L),H;A(H)(F*1),H;C(H)(Y*4),H;A	H,H;A(H)(F*1),G;U	ad;ah:B	O,D;B	K,L;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:U	aj

TEXT ·Fn25749(SB),$72-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
B	32(D),K;A	L,O;A(O)(K*1),S;W$76,S;C	20(L),Y;A(Y)(K*1),c;A(S)(K*1),S;I	c,c;T	aj;a0:C	356(S),F;A(F)(K*1),K;I	K,K;T	a1
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
B	O,56a;A	Y,52a;A	F,48a;U	a3;a1:A$-13,D
A D,r0+32(FP)
d
a2:B	G,D
A	l0+8(FP),L
a3:B D,(f);A L,8a;P ·gcasmFwdFn25762(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a5;I	D,D;AV	a6;B	32(G),H;B	56a,M;A(H)(M*1),N;W$76,N;A	52a,Q;A(Q)(H*1),K;A(N)(H*1),N;I	K,K;Z	a4
A	l2+16(FP),O
A	l1+12(FP),S
U	a8;a4:A	48a,F;A(F)(H*1),H;I	H,H;Z	a2;U	a7;a5:X	D,D
A D,r0+32(FP)
d
a6:
A D,r0+32(FP)
d
a7:A$-13,D
A D,r0+32(FP)
d
a8:C	16(K),Y;A(Y)(H*1),Y;A	Y,c;R(c)(H*1),c;J	S,c;T	a9;J	S,$2;Z	aa;C	12(K),c;A(c)(H*1),c;J	c,O;Z	aa;a9:A	K,K;A(H)(K*1),K;I	K,K;T	a8;U	a4;aa:
A	l3+20(FP),M
A	M,M;A	Y,(H)(M*1);C	20(K),M;A(M)(H*1),M
A	l4+24(FP),Q
A	Q,O;A	M,(H)(O*1);A	K,M;C	4(K),O;A(O)(H*1),O;A(M)(H*1),M;I	O,O;Z	ab;A	O,S;A	M,(H)(S*1);U	ac;ab:C	8(K),S;A(H)(S*1),S;W$4,S;A	M,(H)(S*1);ac:I	M,M;Z	ad;W$4,M;A	O,(H)(M*1);U	ae;ad:C	8(K),M;A(H)(M*1),M;A	O,(H)(M*1);ae:C	12(N),M;q	M,H;E(H),H;B	64(G),M;g	M,H;z	ah;B	56(G),M;w$4,H;B(H)(M*1),D;B	8(H)(M*1),F;B	Ty5(SB),L;g	D,L;T	ag;B(F),H;B	G,D;A	K,L;A	N,G;k$-24;P	H;k$24
B	m+0(FP),H
J	40(H),$0;T	a5;B	32(H),G;af:
A	l4+24(FP),F
A	F,F;A(G)(F*1),G
A	l5+28(FP),F
J	G,F;A$0,D;A$-38,G;Ah	G,D;U	a6;ag:B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:A	Q,c
A	l5+28(FP),Q
aj:C	16(c),F;A(F)(K*1),F;A	F,Q;R(Q)(K*1),Q;J	G,Q;T	ak;J	G,$2;Z	al;C	12(c),Q;A(Q)(K*1),Q;J	Q,M;Z	al;ak:A	c,Q;A(K)(Q*1),Q;I	Q,Q;T	ai;U	aq;al:A	H,H;A	F,(K)(H*1);C	20(c),H;A(H)(K*1),H;A	N,M;A	H,(K)(M*1);A	c,H;C	4(c),M;A(M)(K*1),M;A(H)(K*1),H;I	M,M;Z	am;A	M,Q;A	H,(K)(Q*1);U	an;am:C	8(c),Q;A(K)(Q*1),Q;W$4,Q;A	H,(K)(Q*1);an:I	H,H;Z	ao;W$4,H;A	M,(K)(H*1);U	ap;ao:C	8(c),H;A(K)(H*1),H;A	M,(K)(H*1);ap:C	12(S),H;q	K,H;E(H),H;B	64(D),M;g	M,H;z	as;B	56(D),M;w$4,H;B(H)(M*1),Q;B	8(H)(M*1),F;B	Ty5(SB),L;g	Q,L;T	ar;B(F),H;A	c,L;A	S,G;k$-24;P	H;k$24
B	m+0(FP),H
J	40(H),$0;T	a5;B	32(H),G;U	af;aq:
A	l5+28(FP),Q
U	a0;ar:B	Q,D;B	Ty3(SB),G;P	Tsig(SB);as:P	Tbnd(SB);AR	D,D

TEXT ·Fn25765(SB),$0-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;I	G,G;T	a0;X	H,H;U	a5;a0:B	·_consts+1144(SB),H;R(H)(F*1),H;I	H,H;T	a1;A	L,D;X	H,H;U	a4;a1:C-1(G),M;A	L,D;A$8774369,N;U	a3;a2:n	N;y	M;a3:A	L,Q;R(Q)(F*1),Q;J	H,Q;T	a4;I	Q,Q;Z	a4;I	M,M;Z	a4;A	N,H;R(H)(F*1),H;n	L;I	H,H;T	a2;X	H,H;a4:A	L,L;R(L)(F*1),L;t	L,H;A	D,L;a5:I	H,H;Z	a8;I	G,G;T	a6;X	H,H;U	ac;a6:B	·_consts+1152(SB),H;R(H)(F*1),H;I	H,H;T	a7;A	L,D;X	H,H;U	ab;a7:C-1(G),M;A	L,D;A$8774478,N;U	aa;a8:A$7,D
A D,r0+16(FP)
d
a9:n	N;y	M;aa:A	L,Q;R(Q)(F*1),Q;J	H,Q;T	ab;I	Q,Q;Z	ab;I	M,M;Z	ab;A	N,H;R(H)(F*1),H;n	L;I	H,H;T	a9;X	H,H;ab:A	L,L;R(L)(F*1),L;t	L,H;A	D,L;ac:I	H,H;Z	af;I	G,G;T	ad;X	H,H;U	ak;ad:B	·_consts+1160(SB),H;R(H)(F*1),H;I	H,H;T	ae;A	L,D;X	H,H;U	aj;ae:C-1(G),M;A	L,D;A$8774553,N;U	ai;af:A$12,D;ag:
A D,r0+16(FP)
d
ah:n	N;y	M;ai:A	L,Q;R(Q)(F*1),Q;J	H,Q;T	aj;I	Q,Q;Z	aj;I	M,M;Z	aj;A	N,H;R(H)(F*1),H;n	L;I	H,H;T	ah;X	H,H;aj:A	L,L;R(L)(F*1),L;t	L,H;A	D,L;ak:I	H,H;Z	an;I	G,G;T	al;X	H,H;U	ar;al:B	·_consts+1168(SB),H;R(H)(F*1),H;I	H,H;T	am;A	L,D;X	H,H;U	aq;am:C-1(G),M;A	L,D;A$8774437,N;U	ap;an:A$12,D;U	ag;ao:n	N;y	M;ap:A	L,Q;R(Q)(F*1),Q;J	H,Q;T	aq;I	Q,Q;Z	aq;I	M,M;Z	aq;A	N,H;R(H)(F*1),H;n	L;I	H,H;T	ao;X	H,H;aq:A	L,L;R(L)(F*1),L;t	L,H;A	D,L;ar:I	H,H;Z	au;I	G,G;T	as;X	H,H;U	ay;as:B	·_consts+1176(SB),H;R(H)(F*1),H;I	H,H;T	at;A	L,D;X	H,H;U	ax;at:C-1(G),M;A	L,D;A$8774512,N;U	aw;au:A$19,D;U	ag;av:n	N;y	M;aw:A	L,Q;R(Q)(F*1),Q;J	H,Q;T	ax;I	Q,Q;Z	ax;I	M,M;Z	ax;A	N,H;R(H)(F*1),H;n	L;I	H,H;T	av;X	H,H;ax:A	L,L;R(L)(F*1),L;t	L,H;A	D,L;ay:I	H,H;Z	b1;I	G,G;T	az;X	H,H;U	b5;az:B	·_consts+1184(SB),H;R(H)(F*1),H;I	H,H;T	b0;A	L,D;X	H,H;U	b4;b0:C-1(G),M;A	L,D;A$8774587,N;U	b3;b1:A$19,D;U	ag;b2:n	N;y	M;b3:A	L,Q;R(Q)(F*1),Q;J	H,Q;T	b4;I	Q,Q;Z	b4;I	M,M;Z	b4;A	N,H;R(H)(F*1),H;n	L;I	H,H;T	b2;X	H,H;b4:A	L,L;R(L)(F*1),L;t	L,H;A	D,L;b5:I	H,H;Z	b8;I	G,G;T	b6;X	H,H;U	bc;b6:B	·_consts+1192(SB),H;R(H)(F*1),H;I	H,H;T	b7;A	L,D;X	H,H;U	bb;b7:C-1(G),M;A	L,D;A$8774401,N;U	ba;b8:A$19,D;U	ag;b9:n	N;y	M;ba:A	L,Q;R(Q)(F*1),Q;J	H,Q;T	bb;I	Q,Q;Z	bb;I	M,M;Z	bb;A	N,H;R(H)(F*1),H;n	L;I	H,H;T	b9;X	H,H;bb:A	L,L;R(L)(F*1),L;t	L,H;A	D,L;bc:I	H,H;Z	bf;I	G,G;T	bd;X	H,H;U	bj;bd:B	·_consts+1200(SB),H;R(H)(F*1),H;I	H,H;T	be;A	L,D;X	H,H;U	bi;be:C-1(G),M;A	L,D;A$8774434,N;U	bh;bf:A$11,D
A D,r0+16(FP)
d
bg:n	N;y	M;bh:A	L,Q;R(Q)(F*1),Q;J	H,Q;T	bi;I	Q,Q;Z	bi;I	M,M;Z	bi;A	N,H;R(H)(F*1),H;n	L;I	H,H;T	bg;X	H,H;bi:A	L,L;R(L)(F*1),L;t	L,H;A	D,L;bj:I	H,H;Z	bm;I	G,G;Z	bl;B	·_consts+1208(SB),H;R(H)(F*1),H;I	H,H;Z	bk;C-1(G),M;A	L,D;A$8774398,N;U	br;bk:A	L,D;X	H,H;U	bp;bl:X	D,D;U	bn;bm:B	·_consts+1248(SB),G;j(G)(F*1),G;C	32(L),H;AU	G,(F)(H*1);B	·_consts+1256(SB),G;B(G)(F*1),G;C	24(L),H;B	G,(F)(H*1);B	·_consts+1264(SB),G;B(G)(F*1),G;C	16(L),H;B	G,(F)(H*1);B	·_consts+1272(SB),G;B(G)(F*1),G;C	8(L),H;B	G,(F)(H*1);B	·_consts+1280(SB),G;B(G)(F*1),G;A	L,L;B	G,(F)(L*1);A$34,D
A D,r0+16(FP)
d
bn:I	D,D;Z	bo;A	G,D;U	ag;bo:B	·_consts+1216(SB),G;j(G)(F*1),G;C	24(L),H;AU	G,(F)(H*1);B	·_consts+1224(SB),G;B(G)(F*1),G;C	16(L),H;B	G,(F)(H*1);B	·_consts+1232(SB),G;B(G)(F*1),G;C	8(L),H;B	G,(F)(H*1);B	·_consts+1240(SB),G;B(G)(F*1),G;A	L,L;B	G,(F)(L*1);A$26,D;U	ag;bp:A	L,M;R(M)(F*1),M;t	M,H;A	D,L;A	H,D;U	bn;bq:n	N;y	M;br:A	L,Q;R(Q)(F*1),Q;J	H,Q;T	bp;I	Q,Q;Z	bp;I	M,M;Z	bp;A	N,H;R(H)(F*1),H;n	L;I	H,H;T	bq;X	H,H;U	bp

TEXT ·Fn25906(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	208(G),N;A(N)(F*1),N;I	N,N;Z	a0;AJ	a0
B	D,m+0(FP)
A	L,l0+8(FP)
A	M,l2+16(FP)
A	N,56a;C	204(G),Q;A(Q)(F*1),Q;A	Q,52a;A	Q,G;U	a1;a0:
d
a1:C	16(Q),K;A	K,K;R(K)(F*1),K;I	M,K;Z	a9;I	L,L;Z	a4;I	Q,Q;Z	a4;C	724(L),K;A(K)(F*1),K;I	K,K;Z	a4;C	728(L),O;A(O)(F*1),O;C(K)(K*4),K;C(K)(O*1),K;C-5(K),K;U	a3;a2:W$-5,K;a3:A	Q,S;A(F)(S*1),S;A	K,Y;A(F)(Y*1),Y;J	Y,S;Z	a5;J	K,O;AM	a2;a4:X	K,K;U	a6;a5:W$4,K;A	K,K;R(K)(F*1),K;a6:J	K,$1;Z	a9;J	K,$3;Z	a7;C	3(Q),O;A	O,O;R(O)(F*1),O;AF$5,O;AH	a7;I	K,K;T	a9;C	720(L),K;A(K)(F*1),K;J	K,$3;T	a9;a7:A	Q,60a;C	12(Q),K;A	K,K;A(K)(F*1),O;I	O,O;T	a8;B	K,64a;A$8807314,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn25808(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;B	32(D),F;B	64a,N;A(N)(F*1),O
A	l0+8(FP),L
A	60a,Q;a8:A	Q,N;A(F)(N*1),G;C	8(Q),N;A	N,N;A(N)(F*1),M;A	G,F;ROLL$16,F;X	G,F;l$-16711936,F;v$8,F;ROLL$24,G;X	F,G;A	O,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn25910(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;B	32(D),F;A	52a,G
A	l0+8(FP),L
A	l2+16(FP),M
A	56a,N;A	60a,Q;a9:W$20,Q;C(N)(N*4),K;C(G)(K*4),K;J	K,Q;AM	a1;U	a0;aa:
d

TEXT ·Fn26026(SB),$120-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);J	M,$31;z	a0;A	G,N;U	a1;a0:E	M,F;A	G,H;B	F,G;A	H,N;v	G,H;I	H,H;T	a2;a1:I	M,M;Z	a3
B	D,m+0(FP)
A	L,l0+8(FP)
A	N,84a;B	32(D),F;C	8(L),H;A	H,80a;A(H)(F*1),Q;U	a6;a2:A$24,D
A D,r0+24(FP)
d
a3:X	D,D;a4:
A D,r0+24(FP)
d
a5:A	N,Q;A	c,N;a6:C	4(L),K;A(K)(F*1),O;I	Q,Q;T	af;J	O,$-1;Z	aj;A	L,Q;A(F)(Q*1),S;C	4(S),Y;A(Y)(F*1),c;J	c,O;AM	ae;A	Y,76a;C	1(O),G;l$1048575,G;C-1048576(G),Y;Af	Y;I	G,G;A	S,G;A$0,S;AE	Y,S;A	S,Y;NOTL	S;J	O,S;AB	ai;C(Y)(O*1),S;C	1(S),S;W	Y,O;J	c,S;Z	ac;A	K,72a;B	Q,96a;A	M,56a;J	O,$-1;T	a7;X	O,O;X	S,S;U	ab;a7:A	G,68a;A	S,64a;A	S,L;B D,(f);A L,8a;P ·gcasmFwdFn25953(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;T	a8;B	G,D
A	l0+8(FP),L
A	80a,H;A	56a,M;A	84a,N;B	96a,Q;A	72a,K;A$26,G;U	ad;a8:A	76a,H;A(H)(F*1),N;I	N,N;T	a9;A	68a,G;A	64a,O;A	D,S
B	m+0(FP),D
U	ab;a9:A	64a,M;J	N,M;A	M,Q;Ah	N,Q;I	Q,Q;T	aa;A	68a,G;A	M,O;A	D,S
B	m+0(FP),D
U	ab;aa:A	D,60a;B	F,104a;A	68a,H;A	H,H;A(H)(F*1),F;A	D,L;A	Q,M;B	G,D;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB)
B	m+0(FP),D
A	68a,G;B	104a,F;A	64a,O;A	60a,S;ab:A	O,52a;A	S,48a;A	G,G;B	G,88a;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	76a,G;A	52a,H;A	H,(F)(G*1);B	88a,G;A	48a,H;A	H,(F)(G*1)
A	l0+8(FP),L
A	80a,H;A	56a,M;A	84a,N;B	96a,Q;A	72a,K;ac:X	G,G;ad:I	G,G;T	ah;A(F)(K*1),O;A(F)(Q*1),S;ae:A	S,S;W(F)(S*1),O;A	O,S;r$0,(F)(S*1);A(F)(K*1),O;n	O;A	O,(F)(K*1);A(F)(H*1),Q;af:C-8(Q),K;Af	K;A	L,S;J	M,K;Ah	M,K;C(K)(Q*1),Y;A	Y,(F)(H*1);A(F)(S*1),S;W(F)(S*1),O;y	O;A	O,O;R(F)(O*1),S;t	K,M;E	S,S;E	K,G;A$-1,Y;u	G,Y;E	Y,Y;NOTQ	Y;E	M,G;A	N,c;v	G,N;l	Y,N;C(K)(Q*1),Q;C-8(Q),Q;Af	Q;E	Q,G;u	G,N;E	N,N;Am	N,S;r	R12B,(F)(O*1);A(F)(H*1),N;J	N,$8;T	ag;A$0,(F)(H*1);X	N,N;ag:I	M,M;T	a5;U	a3;ah:A	G,D;U	a4;ai:A$26,D;U	a4;aj:A$26,D;U	a4

TEXT ·Fn26479(SB),$24-32
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
B	32(D),F;C(N)(M*1),K;C-1(K),K;A	K,K;C(Q)(H*1),O;C-1(O),O;A	O,O;A	80(D),D;R(K)(F*1),K;R(O)(F*1),O;X	S,S;U	a1;a0:W	G,L;n	S
A	l3+20(FP),H
a1:J	H,S;Z	a6;C(S)(H*1),Y;C	24792236(Y),Y;A	Y,Y;R(F)(Y*1),Y;r	R13B,3a;A	Y,c;Af	Y;A	Y,4a;A	D,12a;X	D,D;A	D,8a;A	12a,D;U	a3;a2:C	256(Q),G;v$9,G;C(H)(L*1),Q;A	Q,Q;r	CL,(F)(Q*1);C	1(H),G
A	l3+20(FP),H
A	l5+28(FP),Q
A	G,8a
A	l1+12(FP),G
a3:A	8a,H;J	M,H;Z	a0;C-3(D),G;r	R11B,(F)(G*1);C-1(D),G;r	R10B,(F)(G*1);C(Q)(S*1),G;A	G,G;R(F)(G*1),G;C-2(D),Q;r	CL,(F)(Q*1);C(H)(N*1),G;A	G,G;R(F)(G*1),G;C-4(D),Q;r	CL,(F)(Q*1);C-7(D),G;r	R13B,(F)(G*1);C-8(D),G;r	R15B,(F)(G*1);C(H)(M*1),G;C	24792236(G),G;A	G,G;R(F)(G*1),G;C-6(D),Q;r	CL,(F)(Q*1);Af	G;C-5(D),Q;r	CL,(F)(Q*1);X	G,G;X	Q,Q;U	a5;a4:C(G)(D*1),c;C-4(c),c;A	c,c;R(c)(F*1),c;C(G)(D*1),Y;C-8(Y),Y;A	Y,Y;R(Y)(F*1),Y;Ay	Y,c;W	c,Q;n	G;A	4a,Y;R	3a,c;a5:J	G,$4;T	a4;U	a2;a6:
d

TEXT ·Fn2666(SB),$104-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;t	H,F;B	32(D),H;J	F,$65536;AV	a0;C-32(N),F;A	F,80(D);I	G,G;AJ	a2;C	24(L),F;A(F)(H*1),N;C	4(N),Q;A(Q)(H*1),K;J	G,K;AJ	a3
B	D,m+0(FP)
A	L,l0+8(FP)
A	F,84a;A	N,64a;A	Q,80a;U	a5;a0:P Hp6(SB);a1:AR	D,D;U	a1;a2:W$32,80(D)
d
a3:t	G,K;A	K,(H)(Q*1);A	N,F;W	G,(H)(F*1);U	a2;a4:A	84a,F;A	H,K;B	G,H;A	N,G;a5:B	H,88a;A	G,60a;A	K,56a;A(H)(F*1),F;A	F,72a;W$32,F;A	F,76a;A(F)(H*1),L;X	G,G;A$4096,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);A	60a,F;A	56a,H;t	H,F;A	F,60a;X	D,D;B	88a,G;U	a7;a6:A	68a,H;W	H,D;A	60a,F;B	N,G;a7:J	D,$4095;AG	aa;A	D,68a;A	76a,F;A(G)(F*1),F;A	72a,H;W$28,H;A(G)(H*1),M;C(F)(D*1),L;C-4096(D),G;Af	G
B	m+0(FP),D
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn2655(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ac;C	1(D),H;B	32(F),N;J	H,$1;AM	a6;A	68a,H;I	H,H;AJ	a8;B	F,D;A	76a,F;B	N,G;U	ab;a8:A	72a,H;C	36(H),M;A(N)(M*1),M;I	M,M;Z	a9
A	l0+8(FP),L
A	L,M;A(M)(N*1),M;C	20(M),Q;A$42,(N)(Q*1);A	M,M;q	N,M;E(M),M;B	64(F),N;g	N,M;z	ah;B	56(F),N;w$4,M;B(M)(N*1),D;B	8(M)(N*1),M;B	Ty4(SB),N;g	D,N;T	ag;B(M),G;B	F,D;B	M,F;k$-32;P	G;k$32
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),N;B	D,F;A	72a,H;a9:
A	l0+8(FP),L
A	L,M;A(N)(M*1),M;C	20(M),Q;A$120,(N)(Q*1);W$4,M;q	N,M;E(M),M;B	64(F),N;g	N,M;z	af;B	56(F),N;w$4,M;B(M)(N*1),D;B	8(M)(N*1),M;B	Ty5(SB),N;g	D,N;T	ae;B(M),H;B	F,D;A$-1,G;B	M,F;k$-32;P	H;k$32
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),G;A	76a,F;A(G)(F*1),H;r$-1,(G)(H*1);A(F)(G*1),H;n	H;r$-39,(G)(H*1);A$2,H;U	ab;aa:A	76a,F;A	D,H
B	m+0(FP),D
ab:A	72a,N;C	4(N),Q;A	H,(G)(Q*1);C	36(N),H;A$0,(G)(H*1);A(G)(F*1),F;A	N,H;A	F,(G)(H*1);A	80a,F;A(G)(F*1),H;A	60a,N;J	H,N;AV	a4;U	ad;ac:
d
ad:A	64a,N;A	F,Q;A	H,K;B	G,H;A	60a,G;U	a3;ae:B	N,L;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:B	N,L;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);AR	D,D

TEXT ·Fn26833(SB),$312-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;C-7(L),S;A$4,L;U	a1;a0:A	S,192a;A	L,188a;A	H,Y;R(F)(Y*1),Y;A	Y,244a;A	M,c;R(F)(c*1),c;A	c,300a;C	3(S),O;A	O,184a;A	O,H;R(F)(H*1),H;A	H,296a;C	4(S),M;A	M,Q;R(F)(Q*1),Q;A	Q,292a;C	5(S),K;A	K,D;R(F)(D*1),D;A	D,288a;C	6(S),O;A	O,180a;A	O,Y;R(F)(Y*1),Y;A	Y,284a;C	7(S),c;A	c,176a;A	c,L;R(F)(L*1),L;A	L,280a;C	8(S),G;A	G,172a;A	G,G;R(F)(G*1),G;A	G,276a;C	9(S),c;A	c,168a;A	c,c;R(F)(c*1),c;A	c,272a;C	10(S),O;A	O,164a;A	O,O;R(F)(O*1),O;A	O,268a;t	G,D;A	D,240a;Aj$31,D;t	L,Y;A	Y,236a;Aj$31,Y;A	Y,232a;t	Q,H;A	H,228a;Aj$31,H;A	288a,Y;t	Y,Q;A	Q,224a;Aj$31,Q;A	284a,S;t	S,Y;A	Y,220a;Aj$31,Y;t	L,G;A	G,216a;Aj$31,G;A	276a,S;t	S,c;A	c,212a;Aj$31,c;A	272a,S;t	S,O;A	O,208a;Aj$31,O;A	O,204a;A	N,N;R(F)(N*1),N;A	N,288a;A	192a,S;A	S,N;R(F)(N*1),N;A	N,276a;C	1(S),N;A	N,200a;A	N,N;R(F)(N*1),N;A	N,264a;C	2(S),N;A	N,196a;A	N,N;R(F)(N*1),N;A	N,260a;C	11(S),N;A	N,L;R(F)(L*1),L;A	L,256a;C	12(S),L;A	L,O;R(F)(O*1),O;A	O,252a;W$13,S;A	S,O;R(F)(O*1),F;A	M,80a;A	K,84a;A	F,M;A	180a,F;A	F,88a;A	176a,F;A	F,92a;A	172a,F;A	F,96a;A	168a,F;A	F,100a;A	164a,F;A	F,104a;A	N,108a;A	L,112a;A	S,116a;A	240a,F;X	D,F;t	D,F;v$1,F;A	236a,S;A	c,D;A	232a,c;X	c,S;t	c,S;C(F)(S*2),F;A	F,248a;A	228a,S;X	H,S;t	H,S;A	224a,c;X	Q,c;t	Q,c;A	c,L;A	220a,c;A	c,H;X	Y,c;t	Y,c;A	216a,Y;A	Y,N;X	G,Y;t	G,Y;A	Y,G;A	212a,Y;X	D,Y;t	D,Y;A	Y,D;A	208a,Y;A	c,Q;A	204a,c;X	c,Y;t	c,Y;A	292a,c;A	Y,K;A	284a,Y;t	Y,c;A	S,O;A	272a,S;A	280a,F;t	F,S;A	S,292a;A	296a,S;t	Y,S;A	S,296a;A	268a,S;t	F,S;A	S,284a;A	260a,S;t	Y,S;A	S,280a;A	256a,S;t	F,S;A	S,272a;A	264a,S;t	Y,S;A	S,268a;A	252a,S;t	F,S;A	S,264a;A	276a,S;t	Y,S;t	F,M;C	1(H),F;C	1(N),Y;n	c;A	c,276a;A	F,H;A	292a,F;n	F;A	F,292a;A	Y,N;A	296a,Y;n	Y;A	Y,296a;A	284a,c;n	c;A	c,284a;A	280a,F;n	F;A	F,280a;A	272a,Y;n	Y;A	Y,272a;A	268a,c;n	c;A	c,268a;A	264a,F;n	F;n	S;n	M;A	192a,Y
A	l1+12(FP),c
W	Y,c;A	c,264a;A	188a,c;y	c;A	c,188a;A	300a,c;A	248a,Y;J	c,Y;Au	R13B;R	R13B,Y;A	244a,c;J	c,O;Au	R11B;R	R11B,O;J	c,L;Au	BL;R	BL,L;l	O,L;J	c,Q;Au	R9B;R	R9B,Q;l	Q,L;J	c,G;Au	CL;R	CL,G;l	G,L;J	c,K;Au	CL;R	CL,G;J	c,D;Au	R15B;R	R15B,c;l	c,L;l	G,L;l	Y,L;Af	L;J	M,$3;Ak	R13B;R	R13B,Y;J	S,$3;Ak	R12B;R	R12B,S;J	F,$3;Ak	DL;R	DL,F;A	268a,c;J	c,$3;Ak	R15B;R	R15B,c;A	Y,D;A	272a,Y;J	Y,$3;Ak	R13B;R	R13B,Y;A	S,G;A	280a,S;J	S,$3;Ak	R12B;R	R12B,S;l	Y,S;l	S,c;l	c,F;l	F,G;l	G,D;Af	D;A	284a,F;J	F,$3;Ak	DL;R	DL,M;A	296a,F;J	F,$3;Ak	DL;R	DL,F;A	292a,S;J	S,$3;Ak	R12B;R	R12B,S;A	276a,Y;J	Y,$3;Ak	R13B;R	R13B,Y;J	N,$3;Ak	R15B;R	R15B,c;J	H,$3;Ak	CL;R	CL,G;l	c,G;l	G,Y;l	Y,S;l	S,F;l	F,M;Af	M;A	288a,G;A	D,H;A	192a,N;A	200a,Q;A	196a,K;A	184a,O
B	m+0(FP),D
B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;A O,36a;A 80a,S;A S,40a;A 84a,S;A S,44a;A 88a,S;A S,48a;A 92a,S;A S,52a;A 96a,S;A S,56a;A 100a,S;A S,60a;A 104a,S;A S,64a;A 108a,S;A S,68a;A 112a,S;A S,72a;A 116a,S;A S,76a;P ·gcasmFwdFn26832(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),M
A	l4+24(FP),N
A	188a,L;A	264a,S;a1:I	L,L;T	a0
d

TEXT ·Fn26883(SB),$32-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	N,Q;l$253,N;C	12(L),K;A(K)(F*1),K;t	G,K;l$254,Q;C	16(L),O;A(O)(F*1),O;t	M,O;C	36(L),S;A(S)(F*1),S;A	S,16a;u$2,G;J	N,$13;A$16,N;A$32,Y;Ad	Y,N;J	N,K;AT	N,K;A	K,8a;J	Q,$14;A$16,N;Ad	Y,N;J	N,O;AT	N,O;X	D,D;X	N,N;U	a1;a0:C	2(Q),D;W$8,G;a1:J	D,K;AK	a7;A	D,Q;v$1,D;C(S)(M*4),Y;X	c,c;U	a3;a2:W$8,Y;W$2,c
A	l2+16(FP),M
A	16a,S;a3:J	c,O;AK	a0;C	44(L),M;A(M)(F*1),M;A	M,4a;Ay	G,M;A	D,20a;A$2,D;A	D,12a;A	20a,D;U	a5;a4:A	4a,K;C(M)(K*4),M;y	S;A	8a,K;A	S,12a;A	16a,S;a5:A	12a,S;I	S,S;Z	a2;C(Y)(M*1),K;A	K,K;A(K)(F*1),K;W$132,K;R(K)(F*1),K;I	K,K;Z	a6;C(Y)(M*1),K;C	4(K),K;A	K,K;A(K)(F*1),K;W$132,K;R(K)(F*1),K;I	K,K;T	a4;a6:C(H)(N*2),M;A	c,K;v$1,c;C(H)(N*2),S;C	1(S),S;A	S,S;r	R15B,(F)(S*1);A	M,M;r	AL,(F)(M*1);n	N;A	K,c;A	8a,K;U	a2;a7:A	N,D
A D,r0+32(FP)
d

TEXT ·Fn26918(SB),$128-20
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),H;A	96(D),M;A	H,N;t	M,H;J	H,$65536;AK	a0;P Hp6(SB);U	aw;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
B	32(D),H;C-32(N),M;A	M,80(D);B	·_consts+1288(SB),M;W	L,M;A(M)(H*1),M;I	M,M;Z	a3;B	·_consts+1312(SB),N;q	N,H;E(H),H;B	64(D),N;g	N,H;z	av;B	56(D),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty4(SB),H;g	Q,H;T	au;A	M,64a;B(F),G;A	M,L;k$-16;P	G;k$16
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;A	64a,M;W$16,M;A(M)(H*1),M;I	M,M;Z	as;A	M,N;A(N)(H*1),L;I	L,L;T	a1;I	M,M;U	as;a1:A	M,88a;A	L,96a;B	·_consts+1320(SB),G;W	L,G;A(G)(H*1),G;I	G,G;Z	a2;W$-4,G;A	G,G;A(G)(H*1),L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;A	96a,L;a2:B	·_consts+1320(SB),G;W	L,G;A$0,(H)(G*1);W$11232,L;B D,(f);A L,8a;P ·gcasmFwdFn26221(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),F;X	G,G;U	ak;a3:B	·_consts+1296(SB),M;W	L,M;A(H)(M*1),M;I	M,M;Z	aa;C	19504(L),M;X	G,G;U	a5;a4:B	32(D),H;A	52a,G;n	G;A	48a,M;W$12,M
A	l0+8(FP),L
a5:B	·_consts+1296(SB),N;W	L,N;B	·_consts+1304(SB),Q;W	L,Q;A(H)(Q*1),Q;A(H)(N*1),N;J	Q,G;z	a6;A	N,Q;W$8,N;q	H,N;E(N),N;B	64(D),K;A(H)(Q*1),H;g	K,N;z	ai;B	56(D),Q;w$4,N;B(N)(Q*1),K;B	8(N)(Q*1),F;B	Ty1(SB),N;g	K,N;T	ah;A	G,52a;A	M,48a;B(F),N;A	H,L;A	M,G;k$-16;P	N;k$16
B	m+0(FP),D
J	40(D),$0;Z	a4;U	a7;a6:A	N,L;B D,(f);A L,8a;P ·gcasmFwdFn26208(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),G;B	·_consts+1296(SB),F
A	l0+8(FP),H
W	H,F;A(F)(G*1),F;A	F,100a;C	20(F),M;A	M,72a;X	L,L;X	N,N;U	a9;a7:X	D,D
A D,r0+16(FP)
d
a8:A	Q,108a;A	L,44a;A	N,68a;C(N)(S*1),F;A	F,F;A(G)(F*1),L;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G;A	108a,F;A(F)(G*1),F;A	68a,N;W	N,F;A	F,F;A$0,(G)(F*1);W$12,N;A	44a,L;n	L;A	100a,F
A	l0+8(FP),H
A	72a,M;a9:C	24(F),Q;A	M,K;A(G)(K*1),O;A(Q)(G*1),S;J	O,L;AG	a8;B	K,112a;A	S,L;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),H;B	112a,G;B$0,(H)(G*1)
A	l0+8(FP),L
aa:B	·_consts+1288(SB),G;W	L,G;A(H)(G*1),G;I	G,G;Z	ab;W$-4,G;A	G,G;A(H)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),L
ab:B	·_consts+1296(SB),G;W	L,G;A(H)(G*1),G;I	G,G;Z	ac;W$-4,G;A	G,G;A(H)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),L
ac:J	L,$-232;Z	af;W$232,L;A	L,92a;B D,(f);A L,8a;P ·gcasmFwdFn26106(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),F
C	340(F),H;A(H)(G*1),L;I	L,L;Z	ad;C	344(F),H;A(H)(G*1),H;I	H,H;Z	ad;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),F
ad:C	348(F),H;A(H)(G*1),H;I	H,H;T	ae;A	F,L;B	G,H;U	af;ae:A	92a,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H
A	l0+8(FP),L
af:I	L,L;Z	ag;C-4(L),G;A	G,G;A(H)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
ag:W$32,80(D);X	D,D
A D,r0+16(FP)
d
ah:B	K,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:A	G,84a;A	96a,H;C(G)(H*1),G;C	25388(G),G;A	G,G;B	G,112a;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),F;B	112a,G;A$0,(F)(G*1);A	84a,G;W$4,G;ak:J	G,$12;T	aj;A	96a,L;C	25376(L),F;C	25400(L),G;A	F,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn26210(SB);A	96a,L;W$27528,L
B	m+0(FP),D
B D,(f);A L,8a;P ·gcasmFwdFn26211(SB)
B	m+0(FP),D
B	32(D),F;B	·_consts+1344(SB),H;A	96a,M;W	M,H;A(H)(F*1),H;J	H,$2;AV	an;B	·_consts+1352(SB),N;W	M,N;A(N)(F*1),N;I	N,N;Z	an;Al$420,H,N;W$-412,N;U	am;al:A	H,60a;A	N,56a;B	·_consts+1352(SB),H;W	M,H;A(F)(H*1),F;C(N)(F*1),L;C(N)(F*1),G;C	12(G),G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn26210(SB)
B	m+0(FP),D
B	32(D),F;A	60a,H;y	H;A	56a,N;W$-420,N;A	96a,M;am:J	H,$1;AG	al;B	·_consts+1352(SB),G;W	M,G;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),F;B	·_consts+1352(SB),G;A	96a,H;W	H,G;A$0,(F)(G*1);A	H,M;an:X	G,G;U	ap;ao:A	G,80a;C(G)(M*1),G;C	25108(G),G;A	G,G;B	G,112a;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),F;B	112a,G;A$0,(F)(G*1);A	80a,G;W$44,G;A	96a,M;ap:J	G,$132;T	ao;B	·_consts+1328(SB),G;W	M,G;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G;B	·_consts+1328(SB),F;A	96a,H;W	H,F;A$0,(G)(F*1);B	·_consts+1336(SB),F;W	H,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G;B	·_consts+1336(SB),F;A	96a,L;W	L,F;A$0,(G)(F*1);X	F,F;U	ar;aq:A	F,76a;W	L,F;A	F,104a;B	·_consts+1360(SB),H;C(F)(H*1),F;C	11232(F),F;A	F,F;A(G)(F*1),L;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB);B	·_consts+1368(SB),G;A	104a,F;C(F)(G*1),G;C	11232(G),G;A	G,G
B	m+0(FP),D
q	32(D),G;A(G),L;B D,(f);A L,8a;P ·gcasmFwdFn26114(SB)
B	m+0(FP),D
B	32(D),G;B	·_consts+1360(SB),F;A	104a,H;C(H)(F*1),F;C	11232(F),F;A	F,F;B$0,(G)(F*1);A	76a,F;W$44,F;A	96a,L;ar:J	F,$132;T	aq;W$25228,L;B D,(f);A L,8a;P ·gcasmFwdFn26181(SB)
B	m+0(FP),D
A	96a,L;B D,(f);A L,8a;P ·gcasmFwdFn27190(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),H;A	88a,M;I	M,M;as:Z	at;C-4(M),G;A	G,G;A(H)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;at:
A	l0+8(FP),L
U	a3;au:B	Q,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);av:P	Tbnd(SB);aw:U	aw

TEXT ·Fn27062(SB),$80-24
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),N;A	N,48a;C-8192(N),Q;l$-32,Q;A	Q,80(D);C	1(H),K;R(F)(K*1),K;B	·_consts+1376(SB),O;C(O)(K*4),O;A	O,O;A(O)(F*1),O;B	·_consts+1384(SB),S;C(S)(K*4),K;A	K,K;A(K)(F*1),K;I	O,O;A$0,S;AI	O,S;I	K,K;A$0,O;AI	K,O;A	O,60a;A	G,K;A	Q,Y;X	c,c;U	a1;a0:A	52a,G;W	M,G;n	c;A	56a,Q;t$-128,Q;A	60a,O;a1:J	c,S;Z	a4;A	G,52a;A	Q,56a;U	a3;a2:A	G,N;R(F)(N*1),N;A	Q,K;AU	N,(F)(K*1);y	O;W$2,Q;n	G;A	48a,N
A	l1+12(FP),K
a3:I	O,O;T	a2;U	a0;a4:
B	D,m+0(FP)
A	M,l2+16(FP)
A	Y,68a;A	S,64a;A	Y,G;v$1,G;A$64,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn27061(SB)
B	m+0(FP),F
J	40(F),$0;T	a5;B	32(F),D;A	64a,L;A	60a,H;A	68a,Q
A	l1+12(FP),G
X	M,M;U	a7;a5:
d
a6:
A	l2+16(FP),S
C(S)(K*1),G;n	M;C	128(O),Q;A	N,H;a7:J	M,L;Z	aa;A	H,N;A	G,K;A	Q,O;U	a9;a8:A	Q,S;R(D)(S*1),S;A	G,Y;r	R12B,(D)(Y*1);y	H;n	G;W$2,Q;a9:I	H,H;T	a8;U	a6;aa:A	48a,D;A	D,80(F)
d

TEXT ·Fn2729(SB),$88-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;B	·_consts+192(SB),Q;W	L,Q;A(Q)(F*1),Q;J	Q,$2;AV	a2;A	Q,K;v$1,Q;W	G,K;A	Q,O;NOTL	Q;W	K,Q;t	O,G;J	H,M;T	a0;J	G,Q;Z	a1;J	H,M;a0:A	H,K;AI	M,H;AT	M,K;C	8(L),O;A(O)(F*1),O;y	O;I	H,H;A$0,S;AI	H,S;J	K,O;AT	K,O;J	S,O;AG	a5;C	4(L),K;A(K)(F*1),F;y	F;J	G,Q;A	Q,K;AT	G,Q;AI	G,K;I	Q,Q;A$0,Y;AI	Q,Y;J	K,F;AT	K,F;J	Y,F;AG	a5;A	O,72a;A	F,64a;A	Y,68a;U	a7;a1:A	H,M;A	N,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn2721(SB)
d
a2:
A	G,l1+12(FP)
J	H,M;A	M,F;AT	H,M;AI	H,F;A	F,52a;U	a4;a3:
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),L
A	l4+24(FP),N
A	F,M;a4:A	M,56a;A	N,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn2721(SB);A	56a,F;n	F;A	52a,N;C	1(N),Q;J	Q,F;T	a3;a5:
d
a6:C	1(F),S
B	m+0(FP),D
A	N,F
A	l0+8(FP),L
A	l4+24(FP),N
A	Q,O;A	68a,Y;a7:A	S,76a;U	a9;a8:
B	m+0(FP),D
A	l0+8(FP),L
A	l4+24(FP),N
A	76a,S;A	F,Y;a9:A	Y,60a;A	Y,G;A	S,M;A	N,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn2721(SB);A	60a,F;n	F;A	64a,N;C	1(N),Q;J	Q,F;T	a8;A	76a,F;A	72a,Q;J	F,Q;AV	a6;U	a5

TEXT ·Fn2730(SB),$88-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;B	·_consts+192(SB),Q;W	L,Q;A(Q)(F*1),Q;J	Q,$2;AV	a2;A	Q,K;v$1,Q;W	G,K;A	Q,O;NOTL	Q;W	K,Q;t	O,G;J	H,M;T	a0;J	G,Q;Z	a1;J	H,M;a0:A	H,K;AI	M,H;AT	M,K;C	4(L),O;A(O)(F*1),O;y	O;I	H,H;A$0,S;AI	H,S;J	K,O;AT	K,O;J	S,O;AG	a5;C	8(L),K;A(K)(F*1),F;y	F;J	G,Q;A	Q,K;AT	G,Q;AI	G,K;I	Q,Q;A$0,Y;AI	Q,Y;J	K,F;AT	K,F;J	Y,F;AG	a5;A	O,72a;A	F,64a;A	Y,68a;U	a7;a1:A	G,M;A	H,G;A	N,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn2721(SB)
d
a2:
A	G,l1+12(FP)
J	H,M;A	M,F;AT	H,M;AI	H,F;A	F,52a;U	a4;a3:
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),L
A	l4+24(FP),N
A	F,M;a4:A	M,56a;A	N,H;A	G,F;A	M,G;A	F,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn2721(SB);A	56a,F;n	F;A	52a,N;C	1(N),Q;J	Q,F;T	a3;a5:
d
a6:C	1(F),S
B	m+0(FP),D
A	N,F
A	l0+8(FP),L
A	l4+24(FP),N
A	Q,O;A	68a,Y;a7:A	S,76a;U	a9;a8:
B	m+0(FP),D
A	l0+8(FP),L
A	l4+24(FP),N
A	76a,S;A	F,Y;a9:A	Y,60a;A	S,G;A	Y,M;A	N,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn2721(SB);A	60a,F;n	F;A	64a,N;C	1(N),Q;J	Q,F;T	a8;A	76a,F;A	72a,Q;J	F,Q;AV	a6;U	a5

TEXT ·Fn2831(SB),$96-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-48(M),H;A	H,72a;A	H,80(D);C	28(L),H;A(H)(F*1),L;C-32(M),H;C-16(M),N;A	N,(F)(H*1);W$-32,M;A$8805266,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;J	D,$-1;Z	a9;B	32(F),H;A	76a,N;C-16(N),Q;B(Q)(H*1),K;q$-67108864,K;g	K,$-67108864;AM	a0;A	72a,M;A	M,N;B$67108863,(H)(N*1);B	F,D;A$1,L;A$9012454,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;T	a4;U	a9;a0:A	Q,84a;B	·_consts+200(SB),G;A(G)(H*1),G;A	G,68a;C	24(G),M;A	M,80a;A(M)(H*1),L;W$16,G;A(G)(H*1),G;NOTL	G;v$30,G;l$1,G;t	G,L;u$4,L;W$64,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;A	D,64a;B	32(G),F;C	8(D),H;B$0,(F)(H*1);A	D,H;B$0,(F)(H*1);C	16(D),L;A	L,60a;B	G,D;A	68a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),G;A	64a,L;C	40(L),F;A$0,(G)(F*1);A	80a,F;A(F)(G*1),F;I	F,F;Z	a5;A	68a,H;C	19(H),M;R(M)(G*1),M;AF$1,M;AB	a1;C	216(H),M;A(M)(G*1),M;I	M,M;T	a2;a1:C	32(H),M;U	a3;a2:B	·_consts+208(SB),N;A(N)(G*1),N;W	M,N;A	N,N;A(N)(G*1),M;a3:A	M,M;A(M)(G*1),M;A	F,N;u$4,F;A	H,H;R(H)(G*1),H;C	48(L),Q;W	M,F;J	H,$1;T	ag;A	N,H;l$3,N;I	N,N;T	ae;U	aa;a4:
d
a5:B D,(f);A L,8a;P ·gcasmFwdFn14160(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),F
A	l1+12(FP),H
A	H,N;A	60a,Q;A	Q,(F)(N*1);W$8,H;A$776,(F)(H*1);B	·_consts+216(SB),H;R(F)(H*1),H;I	H,H;T	a8;B D,(f);P ·gcasmFwdFn14203(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),F;A	76a,L;C-8(L),H;A	H,80a;B$0,(F)(H*1);W$-8,L;A$8,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn5951(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;J	D,$-1;Z	a6;B	32(F),H;A	80a,M;B(M)(H*1),H;U	a7;a6:B	F,D;A$27992962,L;B D,(f);A L,8a;P ·gcasmFwdFn5991(SB);B 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;B	32(G),F;A	80a,H;B	D,(F)(H*1);B	G,F;B	D,H;a7:B	F,D;A$27978404,L;B	H,G;B D,(f);A L,8a;B G,16a;P ·gcasmFwdFn14198(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),F;B	·_consts+216(SB),H;r$1,(F)(H*1);a8:A	84a,H;B(F)(H*1),M;A	64a,L;A$27978404,G;B D,(f);A L,8a;A G,12a;B M,16a;P ·gcasmFwdFn14204(SB)
B	m+0(FP),F
J	40(F),$0;T	a4;a9:A	76a,D;A	D,80(F)
d
aa:y	H;l$268435455,H;J	H,$3;AB	ac;U	a5;ab:W$64,Q;A	H,M;ac:C	8(M),H;B(H)(G*1),H;C	8(Q),N;B	H,(G)(N*1);A	M,H;B(H)(G*1),H;A	Q,N;B	H,(G)(N*1);C	24(M),H;A	H,H;B(H)(G*1),H;C	24(Q),N;A	N,N;B	H,(G)(N*1);C	16(M),H;A	H,H;B(H)(G*1),H;C	16(Q),N;A	N,N;B	H,(G)(N*1);C	40(M),H;A	H,H;B(H)(G*1),H;C	40(Q),N;A	N,N;B	H,(G)(N*1);C	32(M),H;A	H,H;B(H)(G*1),H;C	32(Q),N;A	N,N;B	H,(G)(N*1);C	48(M),H;A	H,H;B(H)(G*1),H;C	48(Q),N;A	N,N;B	H,(G)(N*1);C	56(M),H;A	H,H;B(H)(G*1),H;C	56(Q),N;A	N,N;B	H,(G)(N*1);C	64(M),H;J	H,F;T	ab;U	a5;ad:y	N;ae:C	8(M),K;B(K)(G*1),K;C	8(Q),O;B	K,(G)(O*1);A	M,K;B(K)(G*1),K;A	Q,O;B	K,(G)(O*1);W$16,Q;W$16,M;J	N,$1;T	ad;U	aa;af:W$16,Q;A	H,M;ag:C	4(M),H;A	H,H;A(H)(G*1),H;A	M,N;A(N)(G*1),N;C	8(M),K;A	K,K;A(K)(G*1),K;C	8(Q),O;A	O,O;A	K,(G)(O*1);C	4(Q),O;A	O,O;A	H,(G)(O*1);A	Q,H;A	N,(G)(H*1);I$65280,K;Z	ah;A	N,H;n(G)(H*1);ah:C	12(M),H;A	H,H;A(H)(G*1),H;C	12(Q),N;A	N,N;A	H,(G)(N*1);C	16(M),H;J	H,F;T	af;U	a5

TEXT ·Fn29187(SB),$112-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;B	F,96a;A	80(D),L;A	L,64a;C-192(L),F;A	F,60a;A	F,80(D);W$-128,L;A	L,84a;X	G,G;A$128,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);A	64a,F;C-136(F),H;B	96a,N;B$0,(N)(H*1);C-144(F),H;B$0,(N)(H*1);C-152(F),H;B$0,(N)(H*1);C-160(F),H;B$0,(N)(H*1)
A	l2+16(FP),H
I	H,H;A$0,Q;AI	H,Q;A	84a,H
A	l0+8(FP),K
A	60a,O
A	l1+12(FP),S
U	a1;a0:W$4,S;A	48a,Q;y	Q;A	D,H
A	l0+8(FP),K
A	L,O;a1:I	Q,Q;Z	ag;A	Q,48a;A	S,52a;C-184(F),G;B$0,(N)(G*1);A	O,M;B	M,88a;B$4607182418800017408,Y;B	Y,(N)(M*1);A	S,c;A(N)(c*1),c;u$5,c;C(K)(c*1),D;C(K)(c*1),L;C	8(L),L;A	L,L;AA(N)(L*1),X0;C-168(F),L;AA	X0,(N)(L*1);A	D,D;AA(N)(D*1),X1;C-176(F),D;AA	X1,(N)(D*1);C(K)(c*1),Q;C	24(Q),Q;A	Q,Q;C(K)(c*1),c;C	16(c),c;A	c,c;AA(N)(Q*1),X2;AA(N)(c*1),X3;A	H,Q;X	c,c;U	a3;a2:A	76a,H;W$32,H;n	c
A	l0+8(FP),K
A	60a,O;a3:J	c,$4;Z	a6;A	H,76a;A$4,Y;A	Y,72a;B$4607182418800017408,Y;U	a5;a4:C(F)(c*8),S;C-192(S),S;A	S,S;AA(N)(S*1),X4;A	O,S;q	N,S;A	H,Q;AQ(Q)(N*1),M;Ac(S),X4;Ag(M),X4;AA	X4,(N)(Q*1);W$8,H;C-1(K),M;W$8,O;A	84a,Q
A	l0+8(FP),K
A	52a,S;A	M,72a;B	88a,M;a5:A	72a,K;I	K,K;T	a4;U	a2;a6:C-160(F),H;A	H,56a;A	H,c;A$4,H;A	H,68a;A	c,H;U	a8;a7:A	O,S;AA(N)(S*1),X4;A	H,S;AQ(S)(N*1),c;Ac	X3,X4;Ag(c),X4;AA	X4,(N)(S*1);W$8,H;W$8,O;y	K;A	52a,S;A	56a,c;A	K,68a
A	l0+8(FP),K
a8:A	68a,K;I	K,K;T	a7;B	X1,H;BTCQ$63,H;B	H,(N)(L*1);AA	X0,(N)(D*1);B	Y,(N)(G*1);B$0,(N)(M*1);A	60a,G;A	Q,D;X	L,L;U	aa;a9:C	32(H),Q;n	L;A	M,G;aa:J	L,$4;Z	ad;A	Q,H;A	G,M;A$4,K;U	ac;ab:C(F)(L*8),O;C-192(O),O;A	O,O;AA(N)(O*1),X0;A	G,O;q	N,O;A	Q,D;AQ(D)(N*1),Y;Ac(O),X0;Ag(Y),X0;AA	X0,(N)(D*1);W$8,Q;y	K;W$8,G;A	84a,D;B$4607182418800017408,Y;ac:I	K,K;T	ab;U	a9;ad:A	G,L;A$4,H;U	af;ae:A	G,M;AA(N)(M*1),X0;A	c,M;AQ(N)(M*1),Q;Ac	X2,X0;Ag(Q),X0;AA	X0,(N)(M*1);W$8,c;W$8,G;y	H;af:I	H,H;T	ae;U	a0;ag:C-96(F),G;X	D,D;U	ai;ah:C	1(L),D;C	32(M),G;W$32,H;ai:J	D,$3;Z	aq;A	H,80a;C-64(F),L;C-32(F),M;A$3,Q;U	ak;aj:W$-32,L;W$-32,M;A	O,Q;ak:J	Q,D;AJ	al;C-1(Q),K;A	K,O;u$5,K;W	F,K;C(K)(D*8),K;C-128(K),K;A	K,K;AA(N)(K*1),X0;A	Q,K;u$5,Q;W	F,Q;C(Q)(D*8),Q;C-128(Q),Q;A	Q,Q;AA(N)(Q*1),X1;B	X0,Q;BTRQ$63,Q;B	Q,X0;B	X1,Q;BTRQ$63,Q;B	Q,X1;AY	X0,X1;z	aj;A	L,Q;A	M,S;A$4,Y;U	b1;al:A	D,L;A	G,M;U	an;am:C(F)(D*8),S;C-152(S),S;C(F)(Q*8),Y;C-160(Y),Y;A	Y,Y;AA(N)(Y*1),X0;A	S,S;AQ(S)(N*1),Y;Ac	X0,X1;Ag(Y),X1;AA	X1,(N)(S*1);C	32(L),G;A	Q,L;A	O,H;A	K,D;an:J	D,$3;Z	ah;A	L,Q;u$5,L;W	F,L;C(L)(Q*8),L;C-128(L),L;A	L,L;AA(N)(L*1),X0;B	X0,L;BTRQ$63,L;B	L,X1;AA	·gcf64_3c9cd2b297d889bc(SB),X2;AY	X1,X2;AM	az;C	1(D),L;A	L,K;u$5,L;W	F,L;C(L)(Q*8),L;C-128(L),L;A	L,L;AA(N)(L*1),X1;B	X1,L;BTCQ$63,L;B	L,X1;DIVSD	X0,X1;A	G,L;A	H,O;A$4,S;U	ap;ao:A	H,Y;AA(N)(Y*1),X0;A	G,Y;AQ(N)(Y*1),c;Ac	X1,X0;Ag(c),X0;AA	X0,(N)(Y*1);W$8,G;y	S;W$8,H;ap:I	S,S;T	ao;U	am;aq:
A	l3+20(FP),G
A	F,D;A$3,L;X	H,H;U	as;ar:C(D)(M*8),K;C-160(K),K;A	K,K;AA(N)(K*1),X3;C(G)(M*8),K;A	K,K;SUBSD	X1,X3;DIVSD	X0,X3;AA	X3,(N)(K*1);C-40(Q),F;C-8(L),H;C-1(M),L;as:I	L,L;AV	av;A	L,M;u$5,L;W	D,L;C(L)(M*8),L;C-128(L),L;A	L,L;AA(N)(L*1),X0;B	X0,L;BTRQ$63,L;B	L,X1;AA	·gcf64_3c9cd2b297d889bc(SB),X2;AY	X1,X2;AM	ay;A	H,L;A	F,Q;At	X1,X1;U	au;at:A	F,K;AA(N)(K*1),X3;C(G)(H*1),K;C	32(K),K;A	K,K;q	N,K;Ac(K),X3;Ag	X3,X1;W$8,H;W$8,F;au:I	H,H;T	at;U	ar;av:A$1,F;aw:I	F,F;Z	ax;C	16(G),L;AA(N)(L*1),X0;C	40(G),L;AA	X0,(N)(L*1);C	24(G),L;AA(N)(L*1),X0;W$32,G;B	X0,L;BTCQ$63,L;B	L,(N)(G*1);ax:
B	m+0(FP),G
A	D,80(G);A	F,D
A D,r0+24(FP)
d
ay:X	F,F;U	aw;az:A	F,D
A	l3+20(FP),G
U	ay;b0:A	M,c;AA(N)(c*1),X0;A	L,H;AA(N)(H*1),X1;AA	X1,(N)(c*1);AA	X0,(N)(H*1);W$8,L;W$8,M;y	Y;A	80a,H;b1:I	Y,Y;T	b0;C(F)(K*8),Y;C-160(Y),Y;C(F)(K*8),K;C-168(K),K;A	Y,Y;AA(N)(Y*1),X0;A	K,K;AA(N)(K*1),X1;AA	X1,(N)(Y*1);AA	X0,(N)(K*1);A	Q,L;A	S,M;U	aj

TEXT ·Fn29424(SB),$72-48
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AA l3+24(FP),X0
E l4+32(FP),H
B	32(D),F;B	·_consts+1392(SB),N;W	L,N;C	28(G),Q;A(Q)(F*1),Q;A(N)(F*1),L;J	Q,$8;T	a0;AA	·gcf64_3fd0000000000000(SB),X1;U	a2;a0:J	Q,$10;T	a1;AA	·gcf64_3fb0000000000000(SB),X1;U	a2;a1:J	Q,$12;T	a3;AA	·gcf64_3f90000000000000(SB),X1;a2:
B	D,m+0(FP)
AA	X1,56a;X	G,G;A	Q,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn27029(SB);E 24a,D;At	X0,X0;CVTSL2SD	D,X0;AA	56a,X1;Ac	X0,X1
B	m+0(FP),F
B	32(F),F
A	l1+12(FP),G
A	l4+32(FP),H
A	l2+16(FP),M
AA	l3+24(FP),X0
U	a4;a3:AA	·gcf64_bff0000000000000(SB),X1;a4:AA	·gcf64_3f8eb851eb851eb8(SB),X2;Ac	X1,X2;AA	·gcf64_3fe0000000000000(SB),X1;Ag	X1,X2;AA	·gcf64_3ff8000000000000(SB),X3;AY	X2,X3;AM	a5;AA	·gcf64_3ff8000000000000(SB),X2;a5:C	88(M),D;AA(F)(D*1),X3;C	96(M),D;AA(F)(D*1),X4;C	16(G),D;A(F)(D*1),D;Ac	X1,X3;Ag	X4,X4;At	X5,X5;CVTSL2SD	D,X5;DIVSD	X5,X4;Ag	X3,X4;AA	·gcf64_3ff0000000000000(SB),X3;SUBSD	X4,X3;AA	·gcf64_3ff0000000000000(SB),X4;AY	X4,X3;z	a6;AA	·gcf64_3ff0000000000000(SB),X4;U	a7;a6:Av	X3,X4;a7:AY	X3,X1;z	a8;AA	·gcf64_3fe0000000000000(SB),X4;a8:A	G,D;A(F)(D*1),D;W$4,G;A(F)(G*1),G;Ay	G,D;J	D,$230401;AB	a9;AA	·gcf64_407f400000000000(SB),X3;U	aa;a9:AA	·gcf64_408f400000000000(SB),X3;aa:C	16(M),D;AA(F)(D*1),X5;Ac	X4,X3;Ac	X5,X4;AY	X4,X3;AM	ab;Av	X4,X3;ab:C	32(M),D;AA(F)(D*1),X4;At	X5,X5;AY	X4,X5;z	ac;AA	·gcf64_beb0c6f7a0b5ed8d(SB),X6;U	ad;ac:AA	·gcf64_3eb0c6f7a0b5ed8d(SB),X6;ad:Ag	X4,X6;DIVSD	X6,X3;AA	·gcf64_4029000000000000(SB),X4;Ac	X3,X4;Ac	X2,X4;AY	X5,X0;z	ag;Ag	X0,X0;I	H,H;Z	ae;AA	·gcf64_4056800000000000(SB),X1;Ac	X0,X1;AA	·gcf64_4056800000000000(SB),X3;Ag	X1,X3;U	af;ae:AA	·gcf64_4056800000000000(SB),X3;af:Ac	X4,X0;Ag	X4,X0;U	ah;ag:Ac	X1,X0;Ac	X4,X0;Ag	X4,X0;AA	·gcf64_4056800000000000(SB),X3;ah:Ac	X3,X2;AY	X0,X2;AM	ai;Av	X2,X0;ai:
AA X0,r0+40(FP)
d

TEXT ·Fn29698(SB),$32-24
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),D;C	24(H),F;B$0,(D)(F*1);C	16(H),N;B$0,(D)(N*1);C	8(H),N;A	N,12a;B$0,(D)(N*1);A	H,Q;B	Q,16a;B$0,(D)(Q*1);C	28(H),K;Al$1336,G,O;C(O)(L*1),S;C	352(S),S;A	S,S;C	20(H),Y;C(O)(L*1),c;C	248(c),c;A	c,c;q	D,c;C(O)(L*1),O;C	244(O),O;A	O,O;q	D,O;C	12(H),N;A	N,8a;W$4,H;A	H,4a;I	G,G;A$25872,H;A$26992,Q;AE	Q,H;A$9944,Q;A$10574,N;AE	N,Q;W	L,H;A	H,(D)(K*1);B	·_consts+1400(SB),H;W	L,H;W(D)(H*1),Q;A	Q,(D)(F*1);A(D)(S*1),F;A	F,(D)(Y*1);B	·_consts+1408(SB),F;W	L,F;A(D)(F*1),F;A(F)(D*1),F;C(G)(F*1),F;C	130(F),F;A	F,F;R(D)(F*1),F;E(c),H;B	·_consts+1416(SB),N;W	L,N;A(N)(D*1),N;B	·_consts+1424(SB),Q;W	Q,L;A(L)(D*1),L;B	·_consts+1432(SB),Q;W	M,Q;R(Q)(D*1),Q;E(O),K;A	G,S;B	K,G;A	Q,Y;v	G,Q;A	L,K;Aj$31,L;l	L,K;Aj$3,K;A	N,L;Aj$31,N;l	N,L;Aj$3,L;W	Y,L;J	Q,$4;A$0,N;A$2,Y;Ah	Y,N;I	S,S;A	L,G;A$0,L;AI	N,L;C(Q)(L*1),N;A	8a,Q;A	N,(D)(Q*1);B	·_consts+1440(SB),N;W	N,M;R(M)(D*1),M;A	G,N;B	H,G;A	M,Q;v	G,M;E(c),G;C(K)(Q*1),H;Aj	G,H;J	M,$4;A$0,M;Ah	Y,M;I	S,S;A$0,Q;AI	M,Q;W	Q,H;B	16a,M;A	H,(D)(M*1);A	12a,H;A	F,(D)(H*1);E(O),G;Aj	G,N;C(N)(L*1),F;A	4a,L;A	F,(D)(L*1)
d

TEXT ·Fn29726(SB),$24-40
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
E l6+32(FP),K
E l7+36(FP),O
A	80(D),F;C-16(F),S;B	32(D),Y;A	S,80(D);J	H,$12;AM	a0;E	H,S;A	G,c;B	S,G;A$1,D;u	G,D;I$6160,D;T	a2
B	m+0(FP),D
A	c,G;a0:C-17(H),S;R	R12B,S;J	S,$2;AB	a1;A$512,S;U	a3;a1:B	·_consts+1448(SB),S;C(S)(H*4),S;A	S,S;A(S)(Y*1),S;U	a3;a2:A	c,G;A$1024,S;a3:
A	K,l6+32(FP)
A	O,l7+36(FP)
u$6,M;C(G)(G*8),c;C(L)(c*8),G;C	4(G),G;A	G,G;A(G)(Y*1),G;A	G,4a;C(L)(c*8),c;C	12(c),c;A	c,c;A(c)(Y*1),c;E	H,H;B	H,G;A$400920,D;v	G,D;l$1,D;A$6160,O;v	G,O;l$1,O;B	·_consts+1456(SB),H;W	L,H;A(H)(Y*1),H;W$140,H;R(Y)(H*1),H;A	K,G;A	4a,K;W	M,K;W	c,M;W	O,D;AF$3,H;AB	a5;I	N,N;Z	a4;B	·_consts+1472(SB),H;W	L,H;A(Y)(H*1),H;I	H,H;Z	a4;A	D,12a;B	·_consts+1464(SB),H;W	H,L;A(Y)(L*1),L;I	S,S;A$0,H;AI	S,H;X	O,O;X	S,S;U	ah;a4:B	·_consts+1464(SB),H;W	H,L;A(Y)(L*1),L;I	S,S;A$0,H;AI	S,H;X	N,N;X	Q,Q;U	af;a5:I	N,N;Z	a6;B	·_consts+1472(SB),H;W	H,L;A(Y)(L*1),L;I	L,L;Z	a6;I	S,S;A$0,L;AI	S,L;X	H,H;X	O,O;U	ad;a6:I	S,S;A$0,L;AI	S,L;X	H,H;X	N,N;U	a8;a7:A	M,Q;A(Q)(Y*1),Q;A	K,O;A(O)(Y*1),O;A	Q,S;t	O,Q;Ay	Q,Q;Ay	S,S;A	Q,Q;A	S,O;q	Q,N;q	O,H;W$4,M;W$4,K;y	L;a8:I	L,L;T	a7;C-8(F),L;A	L,L;B	H,(Y)(L*1);a9:C(D)(D*1),D;C-2(D),D;A	D,L;Af	D;C-8(F),H;B(Y)(H*1),H;I	D,D;AK	aa;A	L,D;A	G,L;B	D,G;w	G,H;w	G,N;U	ab;aa:A	D,D;A	G,L;B	D,G;Ar	G,H;Ar	G,N;ab:A	L,D;B	N,(Y)(D*1)
A	l7+36(FP),D
A	D,D;B	H,(Y)(D*1)
B	m+0(FP),D
A	F,80(D)
d
ac:A	Q,S;q	Y,S;AO(S),S;W	N,S;A	S,S;R(S)(Y*1),S;A	M,c;A(c)(Y*1),c;A	c,0a;A	K,G;A(G)(Y*1),G;t	G,c;E	c,c;Aa	S,c;Aa	c,c;q$512,c;AW$10,c;B	c,G;A	0a,c;E	c,c;Aa	S,c;Aa	c,c;AQ	512(c),S;AW$10,S;q	S,O;q	G,H;W$4,M;W$4,K;y	L;W$2,Q
A	l6+32(FP),G
ad:I	L,L;T	ac;C-8(F),L;A	L,L;B	O,(Y)(L*1);B	H,N;U	a9;ae:A	M,O;A(O)(Y*1),O;A	K,S;A(S)(Y*1),S;A	O,c;t	S,O;E	c,S;Aa	S,S;E	O,O;Aa	O,O;q	S,Q;q	O,N;W$4,M;W$4,K;y	H;af:I	H,H;T	ae;C(L)(L*1),L;C-16(L),L;E	L,H;A	G,M;B	H,G;A$1,K;u	G,K;v$1,K;C-8(F),H;A	H,H;q	K,Q;q	K,N;A	L,G;AW	G,Q;B	Q,(Y)(H*1);AW	G,N;A	M,G;U	a9;ag:A	Q,c;q	Y,c;AO(c),c;W	N,c;A	c,c;R(c)(Y*1),c;A	M,G;A(G)(Y*1),G;A	G,8a;A	K,D;A(D)(Y*1),D;t	D,G;E	G,D;Aa	c,D;Aa	D,D;q$512,D;AW$10,D;B	c,G;A	8a,c;E	c,c;Aa	G,c;Aa	c,c;q$512,c;AW$10,c;q	c,S;q	D,O;W$4,M;W$4,K;y	H;W$2,Q;A	12a,D
A	l6+32(FP),G
ah:I	H,H;T	ag;C(L)(L*1),L;C-16(L),L;E	L,H;A	G,M;B	H,G;A$1,Q;u	G,Q;v$1,Q;C-8(F),H;A	H,H;AQ(S)(Q*1),K;AQ(O)(Q*1),N;A	L,G;AW	G,K;B	K,(Y)(H*1);AW	G,N;A	M,G;U	a9

TEXT ·Fn29766(SB),$0-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
AS	AL,(D);I	M,M;AJ	a0;X	G,G;U	ah;a0:B	32(D),F;C	4048(G),M;A(F)(M*1),M;A(M)(F*1),M;C	155(M),K;j(F)(K*1),K;AF$7,K;AH	a1;C	16(M),O;q	F,O;AC(O),O;I	O,O;SETGT	R11B;R	R11B,O;U	a2;a1:A$1,O;a2:E	H,S;A	G,D;B	S,G;A$1,Y;u	G,Y;I$399376,Y;Z	a3;X	G,G;U	ah;a3:B	·_consts+1480(SB),c;W	c,H;R(H)(F*1),H;I$99848,Y;Z	a4;A	O,G;U	a7;a4:I	Q,Q;Z	a6;I	O,O;Z	a5;A$1,G;U	a9;a5:A$2,G;U	a9;a6:A$394756,Q;v	G,Q;l$1,Q;C(O)(O*1),S;AD	S,Q;B	·_consts+1504(SB),S;W	S,Q;R(Q)(F*1),Q;A	O,G;A	Q,O;a7:R	R11B,Q;I	Q,Q;T	a8;X	G,G;U	ah;a8:A	G,O;A	Q,G;a9:l$7,K;C(D)(K*4),Q;B	·_consts+1488(SB),K;W	K,Q;A(F)(Q*1),Q;I	Q,Q;Z	aa;X	G,G;U	ah;aa:C(O)(O*2),Q;u$3,Q;C(Q)(G*4),G;B	·_consts+1496(SB),Q;W	Q,G;A(F)(G*1),G;I	O,O;Z	ac;I	G,G;AG	ab;X	G,G;U	ah;ab:u$8,G;C(L)(G*1),G;C	32232(G),G;U	ag;ac:I	G,G;AG	ad;X	G,G;U	ah;ad:C	79(M),Q;R(Q)(F*1),Q;I	Q,Q;Z	ae;W$78,M;R(M)(F*1),M;W$25619648,M;U	af;ae:W$2,M;af:A	M,M;Al$3328,G,Q;W	Q,L;Al$832,H,Q;R(F)(M*1),H;C(L)(Q*1),G;C	33256(G),G;ag:u$6,H;W	H,G;C(G)(N*4),G;A	G,G;A(F)(G*1),G;ah:A	G,D
A D,r0+32(FP)
d

TEXT ·Fn29890(SB),$0-12
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),D;C-29(L),G;A	G,G;R(G)(D*1),G;C-31(L),F;A	F,F;R(F)(D*1),F;C-30(L),H;A	H,H;R(H)(D*1),H;C(F)(G*1),M;C(M)(H*2),M;C	2(M),M;v$2,M;C	32(L),N;r	DIB,(D)(N*1);C-32(L),N;A	N,N;R(D)(N*1),N;W	H,N;C(N)(F*2),F;C	2(F),F;v$2,F;A	L,N;r	DL,(D)(N*1);C-28(L),F;A	F,F;R(D)(F*1),F;C(H)(G*2),H;C(F)(H*1),H;C	2(H),H;v$2,H;C	64(L),N;r	SIB,(D)(N*1);C	1(L),N;r	DIB,(D)(N*1);C	33(L),M;r	SIB,(D)(M*1);C-27(L),M;A	M,M;R(D)(M*1),M;C(G)(F*2),G;C(M)(G*1),G;C	2(G),G;v$2,G;C	96(L),N;r	CL,(D)(N*1);C	2(L),N;r	SIB,(D)(N*1);C	65(L),H;r	CL,(D)(H*1);C	34(L),H;r	CL,(D)(H*1);C	3(L),H;r	CL,(D)(H*1);C-26(L),G;A	G,G;R(D)(G*1),G;C(F)(M*2),F;C(G)(F*1),F;C	2(F),F;v$2,F;C	97(L),H;r	DL,(D)(H*1);C-25(L),H;A	H,H;R(D)(H*1),H;C(M)(G*2),M;C(H)(M*1),M;C	2(M),M;v$2,M;C	98(L),N;r	DIB,(D)(N*1);C	35(L),N;r	DL,(D)(N*1);C	66(L),N;r	DL,(D)(N*1);W	H,G;C(G)(H*2),G;C	2(G),G;v$2,G;C	99(L),F;r	CL,(D)(F*1);C	67(L),G;r	DIB,(D)(G*1)
d

TEXT ·Fn29891(SB),$0-12
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),D;C	95(L),G;R(G)(D*1),G;C	31(L),F;R(F)(D*1),F;C	63(L),H;R(H)(D*1),H;C(F)(H*2),M;C(G)(M*1),G;C	2(G),G;v$2,G;C	96(L),M;r	CL,(D)(M*1);C-1(L),G;A	G,G;R(D)(G*1),G;C(G)(F*2),M;C(H)(M*1),H;C	2(H),H;v$2,H;C	97(L),M;r	SIB,(D)(M*1);C	64(L),M;r	SIB,(D)(M*1);C-33(L),H;A	H,H;R(D)(H*1),H;C(F)(G*2),F;C(H)(F*1),F;C	2(F),F;v$2,F;C	98(L),M;r	DL,(D)(M*1);C	65(L),M;r	DL,(D)(M*1);C	32(L),M;r	DL,(D)(M*1);C-32(L),F;A	F,F;R(D)(F*1),F;W	F,G;C(G)(H*2),G;C	2(G),G;v$2,G;C	99(L),M;r	CL,(D)(M*1);C	66(L),M;r	CL,(D)(M*1);C	33(L),M;r	CL,(D)(M*1);A	L,M;r	CL,(D)(M*1);C-29(L),G;A	G,G;R(G)(D*1),G;C-30(L),M;A	M,M;R(M)(D*1),M;C-31(L),N;A	N,N;R(N)(D*1),N;W	N,H;C(H)(F*2),H;C	2(H),H;v$2,H;C	67(L),Q;r	SIB,(D)(Q*1);C	34(L),Q;r	SIB,(D)(Q*1);C	1(L),Q;r	SIB,(D)(Q*1);W	M,F;C(F)(N*2),F;C	2(F),F;v$2,F;C	35(L),H;r	DL,(D)(H*1);C	2(L),H;r	DL,(D)(H*1);W	N,G;C(G)(M*2),G;C	2(G),G;v$2,G;C	3(L),F;r	CL,(D)(F*1)
d

TEXT ·Fn30003(SB),$160-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);I	L,L;T	a0;X	D,D;U	ac;a0:I	G,G;T	a1;X	D,D;U	ac;a1:B	32(D),F;A	M,N;Aj$31,M;C	8(L),O;A(O)(F*1),O;A	N,S;X	M,S;t	M,S;A	O,Y;u$2,O;J	O,S;AJ	a2;X	D,D;U	ac;a2:
B	D,m+0(FP)
A	L,O;A(O)(F*1),S;I	S,S;T	a3;C	1(G),F;C	2(G),M;C	3(G),H;At	X0,X0;X	Q,Q;A	L,K;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;MOVSS X0,28a;A Q,32a;A K,36a;P ·gcasmFwdFn30002(SB);E 40a,D
B	m+0(FP),F
J	40(F),$0;Z	ac;U	ad;a3:
A	L,l0+8(FP)
A	G,l1+12(FP)
A	N,140a;A	Y,136a;B	O,144a;C	12(L),G;C	160(L),H;A	H,132a;C	52(L),H;A	H,128a;C	156(L),H;A	H,124a;A(H)(F*1),H;C	16(L),M;A	M,120a;C	24(L),M;A	M,116a;C	32(L),M;A	M,112a;C	40(L),M;A	M,108a;A(G)(F*1),G;A	G,96a;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB);A	132a,G
B	m+0(FP),D
q	32(D),G;A(G),L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	128a,F;B$0,(G)(F*1);A	124a,H;B$0,(G)(H*1);A	120a,H;B$0,(G)(H*1);A	116a,H;B$0,(G)(H*1);A	112a,H;B$0,(G)(H*1);A	108a,H;A$0,(G)(H*1);B	144a,H;A(H)(G*1),G;I	G,G;T	a4
A	l0+8(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn30009(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;U	a5;a4:
A	l0+8(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn30008(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;a5:I	D,D;T	a6;X	D,D;U	ac;a6:B	·_consts+1512(SB),H;A(F)(H*1),H;B	·_consts+1520(SB),N;A(F)(N*1),N;J	N,H;Z	a7;B	·_consts+1544(SB),N;A$18890,(F)(N*1);B	·_consts+1552(SB),N;A$18890,(F)(N*1);B	·_consts+1560(SB),N;A$18891,(F)(N*1);B	·_consts+1568(SB),N;A$18892,(F)(N*1);B	·_consts+1576(SB),N;A$18893,(F)(N*1);B	·_consts+1584(SB),N;A$18894,(F)(N*1);B	·_consts+1592(SB),N;A$18895,(F)(N*1);B	·_consts+1600(SB),N;A$18896,(F)(N*1);B	·_consts+1608(SB),N;A$18897,(F)(N*1);B	·_consts+1616(SB),N;A$18898,(F)(N*1);B	·_consts+1624(SB),N;A$18899,(F)(N*1);B	·_consts+1632(SB),N;A$18900,(F)(N*1);B	·_consts+1640(SB),N;A$18901,(F)(N*1);B	·_consts+1648(SB),N;A$18902,(F)(N*1);B	·_consts+1656(SB),N;A$18903,(F)(N*1);B	·_consts+1664(SB),N;A$18890,(F)(N*1);B	·_consts+1672(SB),N;A$18904,(F)(N*1);B	·_consts+1680(SB),N;A$18904,(F)(N*1);B	·_consts+1688(SB),N;A$18905,(F)(N*1);B	·_consts+1696(SB),N;A$18906,(F)(N*1);B	·_consts+1704(SB),N;A$18907,(F)(N*1);B	·_consts+1712(SB),N;A$18908,(F)(N*1);B	·_consts+1720(SB),N;A$18909,(F)(N*1);B	·_consts+1728(SB),N;A$18910,(F)(N*1);B	·_consts+1736(SB),N;A$18911,(F)(N*1);B	·_consts+1744(SB),N;A$18912,(F)(N*1);B	·_consts+1752(SB),N;A$18913,(F)(N*1);B	·_consts+1760(SB),N;A$18914,(F)(N*1);B	·_consts+1768(SB),N;A$18915,(F)(N*1);B	·_consts+1776(SB),N;A$18916,(F)(N*1);B	·_consts+1784(SB),N;A$18917,(F)(N*1);B	·_consts+1792(SB),N;A$18904,(F)(N*1);B	·_consts+1800(SB),N;A$18904,(F)(N*1);B	·_consts+1808(SB),N;A$18904,(F)(N*1);B	·_consts+1816(SB),N;A$18905,(F)(N*1);B	·_consts+1824(SB),N;A$18906,(F)(N*1);B	·_consts+1832(SB),N;A$18907,(F)(N*1);B	·_consts+1840(SB),N;A$18908,(F)(N*1);B	·_consts+1848(SB),N;A$18909,(F)(N*1);B	·_consts+1856(SB),N;A$18910,(F)(N*1);B	·_consts+1864(SB),N;A$18911,(F)(N*1);B	·_consts+1872(SB),N;A$18912,(F)(N*1);B	·_consts+1880(SB),N;A$18913,(F)(N*1);B	·_consts+1888(SB),N;A$18914,(F)(N*1);B	·_consts+1896(SB),N;A$18915,(F)(N*1);B	·_consts+1904(SB),N;A$18916,(F)(N*1);B	·_consts+1912(SB),N;A$18917,(F)(N*1);B	·_consts+1920(SB),N;A$18904,(F)(N*1);B	·_consts+1928(SB),N;A$18918,(F)(N*1);B	·_consts+1936(SB),N;A$18919,(F)(N*1);B	·_consts+1536(SB),N;A$18920,(F)(N*1);B	·_consts+1944(SB),N;A$18921,(F)(N*1);B	·_consts+1952(SB),N;A$18922,(F)(N*1);B	·_consts+1960(SB),N;A$18923,(F)(N*1);B	·_consts+1968(SB),N;A$18924,(F)(N*1);B	·_consts+1976(SB),N;A$18925,(F)(N*1);B	·_consts+1984(SB),N;A$18926,(F)(N*1);B	·_consts+1520(SB),N;A	H,(F)(N*1);a7:B	·_consts+1512(SB),H;A(F)(H*1),H;B	·_consts+1528(SB),N;A(F)(N*1),N;J	N,H;Z	a8;B	·_consts+1992(SB),N;A$18828,(F)(N*1);B	·_consts+2000(SB),N;A$18829,(F)(N*1);B	·_consts+2008(SB),N;A$18830,(F)(N*1);B	·_consts+2016(SB),N;A$18831,(F)(N*1);B	·_consts+2024(SB),N;A$18832,(F)(N*1);B	·_consts+2032(SB),N;A$18833,(F)(N*1);B	·_consts+2040(SB),N;A$18834,(F)(N*1);B	·_consts+2048(SB),N;A$18835,(F)(N*1);B	·_consts+2056(SB),N;A$18836,(F)(N*1);B	·_consts+2064(SB),N;A$18837,(F)(N*1);B	·_consts+2072(SB),N;A$18838,(F)(N*1);B	·_consts+2080(SB),N;A$18839,(F)(N*1);B	·_consts+1528(SB),N;A	H,(F)(N*1);a8:A	128a,H;A(F)(H*1),H;A	96a,N;I	N,N;AG	a9;A$1,D;U	ac;a9:J	N,$1;Z	aa;A	N,Q;l$2147483646,N
A	l1+12(FP),D
U	ah;aa:
A	l1+12(FP),D
ab:q	·_consts+1536(SB),F;E(F),N;B	64(G),Q;g	Q,N;z	af;B	56(G),Q;w$4,N;B(N)(Q*1),K;B	8(N)(Q*1),F;B	Ty7(SB),L;g	K,L;T	ae;B(F),N;A	D,L;A	H,M;B	G,D;A	136a,G;k$-48;P	N;k$48
B	m+0(FP),H
J	40(H),$0;T	ad;A$1,D;ac:
A D,r0+24(FP)
d
ad:X	D,D
A D,r0+24(FP)
d
ae:B	K,D;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:W$-2,O;B	D,G;A	96a,Q;B	H,F;A	K,D;A	N,H;A	O,N;ah:q	·_consts+1536(SB),F;E(F),K;B	64(G),O;g	O,K;z	am;B	56(G),O;w$4,K;B(K)(O*1),S;B	8(K)(O*1),F;B	Ty7(SB),L;g	S,L;T	al;A	N,104a;A	H,88a;A	D,92a;B(F),N;A	D,L;A	H,M;B	G,D;A	136a,G;k$-48;P	N;k$48
B	m+0(FP),D
J	40(D),$0;T	ad;B	32(D),H
A	l0+8(FP),N
C	56(N),Q;A(Q)(H*1),K;B	·_consts+1536(SB),O;q	O,H;E(H),H;B	64(D),O;A	92a,S;A	140a,Y;C(Y)(S*1),L;A	88a,c;C(c)(K*4),M;g	O,H;z	ak;B	56(D),K;w$4,H;B(H)(K*1),O;B	8(H)(K*1),F;B	Ty7(SB),H;g	O,H;T	aj;A	Q,132a;A	M,100a;B(F),H;A	136a,G;k$-48;P	H;k$48
B	m+0(FP),D
J	40(D),$0;T	ad;B	32(D),H;A	132a,N;A(N)(H*1),N;A	100a,Q;C(Q)(N*4),N;A	140a,Q;A	92a,K;C(K)(Q*2),K;A	104a,O;J	O,$2;T	ag;A	96a,Q;AF$0,Q;AH	ai;A$1,D;U	ac;ai:B	D,G;B	H,F;A	K,D;A	N,H;U	ab;aj:B	O,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ak:P	Tbnd(SB);al:B	S,D;B	Ty3(SB),G;P	Tsig(SB);am:P	Tbnd(SB);AR	D,D

TEXT ·Fn30230(SB),$32-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AS	AL,(D);I	N,N;AJ	a0;B	32(D),D;C	28(L),F;A(F)(D*1),F;I	F,F;Z	a0
A	M,l2+16(FP)
A	F,4a;W$352,L;A(L)(D*1),L;W$20,L;A(L)(D*1),L;U	a2;a0:
d
a1:A	16a,Q;W$4,Q;A	12a,H;n	H;C-1(G),N;A	4a,F
A	l2+16(FP),M
A	Q,G;a2:A	N,8a;A	G,16a;A	H,12a;C	8(M),Q;A(Q)(D*1),Q;C(Q)(H*4),Q;A	Q,Q;C	4(M),K;A(K)(D*1),K;C(K)(H*4),K;A	K,K;A	M,O;A(O)(D*1),O;C(O)(H*4),O;A	O,O;A	G,S;A(Q)(D*1),Q;A(K)(D*1),K;A(O)(D*1),O;A(S)(D*1),S;A	F,Y;U	a4;a3:y	F;n	Q;A	20a,S;W$3,S;n	K;n	O;A	16a,G;A	12a,H
A	l2+16(FP),M
A	8a,N;A	4a,Y;a4:A	S,20a;C	2(S),c;A	c,c;R(c)(D*1),c;C(L)(c*4),Y;C(L)(c*4),c;C	2048(c),c;A	c,c;C	1(S),M;A	M,M;R(M)(D*1),M;C(L)(M*4),H;C(L)(M*4),M;C	1024(M),M;A	M,M;A(D)(M*1),M;A	S,G;R(G)(D*1),G;C(L)(G*4),N;A	N,S;W(D)(S*1),M;W(D)(c*1),M;v$16,M;A	O,S;r	DIB,(D)(S*1);B	·_consts+2088(SB),M;W	Y,M;B	·_consts+2096(SB),S;W	H,S;A(S)(D*1),S;C(L)(G*4),G;C	3072(G),G;A	G,G;W(D)(G*1),S;W(D)(M*1),S;v$16,S;A	K,G;r	R12B,(D)(G*1);B	·_consts+2104(SB),G;W	Y,G;B	·_consts+2112(SB),M;W	M,H;A(H)(D*1),H;B	·_consts+2088(SB),M;W	N,M;W(D)(M*1),H;W(D)(G*1),H;v$16,H;A	Q,G;r	SIB,(D)(G*1);J	F,$1;T	a3;A	8a,G;J	G,$2;AK	a1;U	a0

TEXT ·Fn30231(SB),$32-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AS	AL,(D);I	N,N;AJ	a0;B	32(D),D;C	28(L),F;A(F)(D*1),F;I	F,F;Z	a0
A	M,l2+16(FP)
A	F,4a;W$352,L;A(L)(D*1),L;W$20,L;A(L)(D*1),L;U	a2;a0:
d
a1:A	16a,Q;W$4,Q;A	12a,H;n	H;C-1(G),N;A	4a,F
A	l2+16(FP),M
A	Q,G;a2:A	N,8a;A	G,16a;A	H,12a;C	8(M),Q;A(Q)(D*1),Q;C(Q)(H*4),Q;A	Q,Q;C	4(M),K;A(K)(D*1),K;C(K)(H*4),K;A	K,K;A	M,O;A(O)(D*1),O;C(O)(H*4),O;A	O,O;A	G,S;A(Q)(D*1),Q;A(K)(D*1),K;A(O)(D*1),O;A(S)(D*1),S;A	F,Y;U	a4;a3:y	F;n	Q;A	20a,S;W$4,S;n	K;n	O;A	16a,G;A	12a,H
A	l2+16(FP),M
A	8a,N;A	4a,Y;a4:A	S,20a;C	2(S),c;A	c,c;R(c)(D*1),c;C(L)(c*4),Y;C(L)(c*4),c;C	2048(c),c;A	c,c;C	1(S),M;A	M,M;R(M)(D*1),M;C(L)(M*4),H;C(L)(M*4),M;C	1024(M),M;A	M,M;A(D)(M*1),M;A	S,G;R(G)(D*1),G;C(L)(G*4),N;A	N,S;W(D)(S*1),M;W(D)(c*1),M;v$16,M;A	O,S;r	DIB,(D)(S*1);B	·_consts+2088(SB),M;W	Y,M;B	·_consts+2096(SB),S;W	H,S;A(S)(D*1),S;C(L)(G*4),G;C	3072(G),G;A	G,G;W(D)(G*1),S;W(D)(M*1),S;v$16,S;A	K,G;r	R12B,(D)(G*1);B	·_consts+2104(SB),G;W	Y,G;B	·_consts+2112(SB),M;W	M,H;A(H)(D*1),H;B	·_consts+2088(SB),M;W	N,M;W(D)(M*1),H;W(D)(G*1),H;v$16,H;A	Q,G;r	SIB,(D)(G*1);J	F,$1;T	a3;A	8a,G;J	G,$2;AK	a1;U	a0

TEXT ·Fn30232(SB),$32-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AS	AL,(D);I	N,N;AJ	a0;B	32(D),D;C	28(L),F;A(F)(D*1),F;I	F,F;Z	a0
A	M,l2+16(FP)
A	F,4a;W$352,L;A(L)(D*1),L;W$20,L;A(L)(D*1),L;U	a2;a0:
d
a1:A	16a,Q;W$4,Q;A	12a,H;n	H;C-1(G),N;A	4a,F
A	l2+16(FP),M
A	Q,G;a2:A	N,8a;A	G,16a;A	H,12a;C	8(M),Q;A(Q)(D*1),Q;C(Q)(H*4),Q;A	Q,Q;C	4(M),K;A(K)(D*1),K;C(K)(H*4),K;A	K,K;A	M,O;A(O)(D*1),O;C(O)(H*4),O;A	O,O;A	G,S;A(Q)(D*1),Q;A(K)(D*1),K;A(O)(D*1),O;A(S)(D*1),S;A	F,Y;U	a4;a3:y	F;n	Q;A	20a,S;W$3,S;n	K;n	O;A	16a,G;A	12a,H
A	l2+16(FP),M
A	8a,N;A	4a,Y;a4:A	S,20a;A	S,c;R(c)(D*1),c;C(L)(c*4),Y;C(L)(c*4),c;C	2048(c),c;A	c,c;C	1(S),M;A	M,M;R(M)(D*1),M;C(L)(M*4),H;C(L)(M*4),M;C	1024(M),M;A	M,M;A(D)(M*1),M;C	2(S),G;A	G,G;R(G)(D*1),G;C(L)(G*4),N;A	N,S;W(D)(S*1),M;W(D)(c*1),M;v$16,M;A	O,S;r	DIB,(D)(S*1);B	·_consts+2088(SB),M;W	Y,M;B	·_consts+2096(SB),S;W	H,S;A(S)(D*1),S;C(L)(G*4),G;C	3072(G),G;A	G,G;W(D)(G*1),S;W(D)(M*1),S;v$16,S;A	K,G;r	R12B,(D)(G*1);B	·_consts+2104(SB),G;W	Y,G;B	·_consts+2112(SB),M;W	M,H;A(H)(D*1),H;B	·_consts+2088(SB),M;W	N,M;W(D)(M*1),H;W(D)(G*1),H;v$16,H;A	Q,G;r	SIB,(D)(G*1);J	F,$1;T	a3;A	8a,G;J	G,$2;AK	a1;U	a0

TEXT ·Fn30233(SB),$32-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AS	AL,(D);I	N,N;AJ	a0;B	32(D),D;C	28(L),F;A(F)(D*1),F;I	F,F;Z	a0
A	M,l2+16(FP)
A	F,4a;W$352,L;A(L)(D*1),L;W$20,L;A(L)(D*1),L;U	a2;a0:
d
a1:A	16a,Q;W$4,Q;A	12a,H;n	H;C-1(G),N;A	4a,F
A	l2+16(FP),M
A	Q,G;a2:A	N,8a;A	G,16a;A	H,12a;C	8(M),Q;A(Q)(D*1),Q;C(Q)(H*4),Q;A	Q,Q;C	4(M),K;A(K)(D*1),K;C(K)(H*4),K;A	K,K;A	M,O;A(O)(D*1),O;C(O)(H*4),O;A	O,O;A	G,S;A(Q)(D*1),Q;A(K)(D*1),K;A(O)(D*1),O;A(S)(D*1),S;A	F,Y;U	a4;a3:y	F;n	Q;A	20a,S;W$4,S;n	K;n	O;A	16a,G;A	12a,H
A	l2+16(FP),M
A	8a,N;A	4a,Y;a4:A	S,20a;A	S,c;R(c)(D*1),c;C(L)(c*4),Y;C(L)(c*4),c;C	2048(c),c;A	c,c;C	1(S),M;A	M,M;R(M)(D*1),M;C(L)(M*4),H;C(L)(M*4),M;C	1024(M),M;A	M,M;A(D)(M*1),M;C	2(S),G;A	G,G;R(G)(D*1),G;C(L)(G*4),N;A	N,S;W(D)(S*1),M;W(D)(c*1),M;v$16,M;A	O,S;r	DIB,(D)(S*1);B	·_consts+2088(SB),M;W	Y,M;B	·_consts+2096(SB),S;W	H,S;A(S)(D*1),S;C(L)(G*4),G;C	3072(G),G;A	G,G;W(D)(G*1),S;W(D)(M*1),S;v$16,S;A	K,G;r	R12B,(D)(G*1);B	·_consts+2104(SB),G;W	Y,G;B	·_consts+2112(SB),M;W	M,H;A(H)(D*1),H;B	·_consts+2088(SB),M;W	N,M;W(D)(M*1),H;W(D)(G*1),H;v$16,H;A	Q,G;r	SIB,(D)(G*1);J	F,$1;T	a3;A	8a,G;J	G,$2;AK	a1;U	a0

TEXT ·Fn30313(SB),$40-32
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
B	32(D),F;A	M,K;q	F,K;AO(K),K;A	H,H;q	F,H;AO(H),H;A	N,O;A	K,S;t	H,K;A	K,(F)(O*1);C	360(L),H;A(H)(F*1),H;J	Q,$1;Z	a0;C-1(Q),K;A	K,O;l$3,K;I	K,K;T	a8;U	a4;a0:C	200(L),M;A(F)(M*1),N;I	N,N;Z	a2;C(H)(G*4),N;C	52(N),N;A	N,N;A(F)(N*1),Q;C-1(Q),K;A	K,(F)(N*1);J	Q,$1;T	a2;W$264,L;A(L)(F*1),L;A(M)(F*1),D;I	L,L;T	a1
A	G,l1+12(FP)
B	F,24a;A	H,12a;B	N,16a;A	D,8a;A	L,4a;P ·gcasmH261(SB);A	4a,D;I	D,D
A	l1+12(FP),G
B	24a,F;A	D,L;A	12a,H;B	16a,N;A	8a,D;a1:Z	a3;C(H)(G*4),G;C	12(G),G;A	G,G;B	F,H;X	F,F;DIVL	L;A	D,(H)(N*1);A$19174,(H)(G*1);a2:
d
a3:P	Tdiv(SB);a4:W$-2,Q;J	Q,$3;AH	a0;W$16,N;U	a6;a5:W$-4,O;W$16,N;a6:C	2(M),Q;A	Q,Q;q	F,Q;AO(Q),Q;C-12(N),K;A	K,K;A	Q,Y;t	S,Q;A	Q,(F)(K*1);C	4(M),Q;A	Q,Q;q	F,Q;AO(Q),Q;C-8(N),K;A	K,K;A	Q,S;t	Y,Q;A	Q,(F)(K*1);C	6(M),Q;A	Q,Q;q	F,Q;AO(Q),Q;C-4(N),K;A	K,K;A	Q,Y;t	S,Q;A	Q,(F)(K*1);W$8,M;A	M,Q;q	F,Q;AO(Q),Q;A	N,K;A	Q,S;t	Y,Q;A	Q,(F)(K*1);J	O,$4;T	a5;U	a0;a7:y	K;A	D,S;a8:W$4,N;W$2,M;A	M,Y;q	F,Y;AO(Y),Y;A	N,c;A	Y,D;t	S,Y;A	Y,(F)(c*1);y	O;J	K,$1;T	a7;A	D,S;U	a4

TEXT ·Fn30323(SB),$40-32
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
B	32(D),F;A	M,K;j(K)(F*1),K;A	H,H;j(H)(F*1),H;A	N,O;A	K,S;t	H,K;A	K,(F)(O*1);C	360(L),H;A(H)(F*1),H;J	Q,$1;Z	a0;C-1(Q),K;A	K,O;l$3,K;I	K,K;T	a8;U	a4;a0:C	200(L),M;A(F)(M*1),N;I	N,N;Z	a2;C(H)(G*4),N;C	52(N),N;A	N,N;A(F)(N*1),Q;C-1(Q),K;A	K,(F)(N*1);J	Q,$1;T	a2;W$264,L;A(L)(F*1),L;A(M)(F*1),D;I	L,L;T	a1
A	G,l1+12(FP)
B	F,24a;A	H,12a;B	N,16a;A	D,8a;A	L,4a;P ·gcasmH261(SB);A	4a,D;I	D,D
A	l1+12(FP),G
B	24a,F;A	D,L;A	12a,H;B	16a,N;A	8a,D;a1:Z	a3;C(H)(G*4),G;C	12(G),G;A	G,G;B	F,H;X	F,F;DIVL	L;A	D,(H)(N*1);A$19185,(H)(G*1);a2:
d
a3:P	Tdiv(SB);a4:W$-2,Q;J	Q,$3;AH	a0;W$16,N;U	a6;a5:W$-4,O;W$16,N;a6:C	2(M),Q;A	Q,Q;j(F)(Q*1),Q;C-12(N),K;A	K,K;A	Q,Y;t	S,Q;A	Q,(F)(K*1);C	4(M),Q;A	Q,Q;j(F)(Q*1),Q;C-8(N),K;A	K,K;A	Q,S;t	Y,Q;A	Q,(F)(K*1);C	6(M),Q;A	Q,Q;j(F)(Q*1),Q;C-4(N),K;A	K,K;A	Q,Y;t	S,Q;A	Q,(F)(K*1);W$8,M;A	M,Q;j(F)(Q*1),Q;A	N,K;A	Q,S;t	Y,Q;A	Q,(F)(K*1);J	O,$4;T	a5;U	a0;a7:y	K;A	D,S;a8:W$4,N;W$2,M;A	M,Y;j(F)(Y*1),Y;A	N,c;A	Y,D;t	S,Y;A	Y,(F)(c*1);y	O;J	K,$1;T	a7;A	D,S;U	a4

TEXT ·Fn30369(SB),$80-12
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),H;A	96(D),N;A	H,Q;t	N,H;J	H,$65536;AK	a0;P Hp6(SB);U	ac;a0:B	32(D),H;C-32(Q),N;A	N,80(D);C	72(L),N;A(N)(H*1),Q;I	Q,Q;Z	a5
B	D,m+0(FP)
A	L,l0+8(FP)
A	N,68a;B	·_consts+2120(SB),K;W	K,Q;R(H)(Q*1),M;A	M,64a;J	M,$16;AH	a1;C	48(L),Q;A(Q)(H*1),Q;A	Q,K;A(K)(H*1),K;C	20(K),O;A$40,(H)(O*1);A	K,K;q	K,H;E(H),H;B	64(D),K;g	K,H;z	ab;B	56(D),K;w$4,H;B(K)(H*1),O;B	8(K)(H*1),F;B	Ty4(SB),H;g	O,H;T	aa;B(F),G;A	Q,L;k$-24;P	G;k$24
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H
A	l0+8(FP),L
A	64a,M;A	68a,N;a1:C	68(L),F;C	28(L),Q;A	Q,60a;A(Q)(H*1),K;C-1(M),O;A(F)(H*1),F;I	K,K;Z	a2;C(L)(F*4),F;C	108(F),F;A	F,F;A	O,K;u$6,O;W(H)(F*1),O;A	O,F;n(H)(F*1);U	a3;a2:A	O,56a;A	O,N;u$4,O;C(L)(F*4),F;C	92(F),F;A	F,F;A(F)(H*1),F;u$6,N;W	F,N;A	N,N;A(N)(H*1),G;C(O)(F*1),F;C	1024(F),F;A	F,F;q	H,F;AC(F),M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn30368(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H
A	l0+8(FP),L
A	64a,M;A	68a,N;A	60a,Q;A	56a,K;a3:J	M,$1;Z	a4;A(H)(N*1),G;A	K,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn30368(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H
A	l0+8(FP),L
A	68a,N;A	60a,Q;a4:A$0,(H)(N*1);C	76(L),F;A(F)(H*1),N;I	N,N;Z	a8;A(H)(Q*1),Q;I	Q,Q;T	a8;A	F,68a;C	80(L),Q;A(Q)(H*1),Q;U	a7;a5:W$32,80(D)
d
a6:C-1(H),N;A	52a,Q;n	Q
A	l0+8(FP),L
B	F,H;a7:A	Q,52a;A	N,48a;A	Q,F;q	H,F;AC(F),G;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn30368(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),F;A	48a,H;J	H,$1;T	a6;B	F,H;A	68a,F;a8:A$0,(H)(F*1);U	a5;a9:
d
aa:B	O,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ab:P	Tbnd(SB);ac:U	ac

TEXT ·Fn30420(SB),$16-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AS	AL,(D);I	N,N;AJ	a0;B	32(D),D;A	G,G;C	112(L),F;A(D)(G*1),G;A(F)(D*1),F;U	a2;a0:
d
a1:n	M;W$4,H;y	N;A	K,F;a2:C(G)(M*4),L;A	L,L;A	H,Q;A(Q)(D*1),Q;A(L)(D*1),L;I$3,Q;Z	a3;A	L,K;R(D)(K*1),K;A	K,O;u$3,K;l$2016,K;A	O,S;v$3,O;AD	K,O;u$8,S;l$63488,S;AD	S,O;A	Q,K;AU	O,(D)(K*1);W$2,Q;n	L;y	F;a3:A	F,K;v$1,F;I	F,F;T	a7;a4:AF$0,K;AB	a5;A	L,F;R(D)(F*1),F;A	F,L;u$3,F;l$2016,F;A	L,O;v$3,L;AD	F,L;u$8,O;l$63488,O;AD	O,L;A	Q,F;AU	L,(D)(F*1);a5:J	N,$1;AM	a1;U	a0;a6:y	F;a7:A	L,O;R(O)(D*1),O;A	O,4a;C	1(L),S;A	S,S;R(S)(D*1),S;A	S,0a;A	Q,Y;A	O,c;u$3,O;l$2016,O;v$3,c;AD	c,O;A	4a,c;u$8,c;l$63488,c;AD	c,O;A	S,c;u$8,S;l$63488,S;u$3,c;l$2016,c;AD	S,c;A	0a,S;v$3,S;AD	S,c;u$16,c;AD	O,c;A	c,(D)(Y*1);W$2,L;W$4,Q;J	F,$1;T	a6;U	a4

TEXT ·Fn30449(SB),$16-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AS	AL,(D);I	N,N;AJ	a0;B	32(D),D;A	G,G;C	112(L),F;A(D)(G*1),G;A(F)(D*1),F;U	a2;a0:
d
a1:n	M;W$4,H;y	N;A	K,F;a2:C(G)(M*4),L;A	L,L;A	H,Q;A(Q)(D*1),Q;A(L)(D*1),L;I$3,Q;Z	a3;A	L,K;q	D,K;AO(K),K;A	K,O;u$3,K;l$2016,K;A	O,S;v$3,O;AD	K,O;u$8,S;l$63488,S;AD	S,O;A	Q,K;AU	O,(D)(K*1);W$4,Q;W$2,L;y	F;a3:A	F,K;v$1,F;I	F,F;T	a7;a4:AF$0,K;AB	a5;A	L,F;q	D,F;AO(F),F;A	F,L;u$3,F;l$2016,F;A	L,O;v$3,L;AD	F,L;u$8,O;l$63488,O;AD	O,L;A	Q,F;AU	L,(D)(F*1);a5:J	N,$1;AM	a1;U	a0;a6:y	F;a7:A	L,O;q	D,O;AO(O),O;A	O,4a;C	2(L),S;A	S,S;q	D,S;AO(S),S;A	S,0a;A	Q,Y;A	O,c;u$3,O;l$2016,O;v$3,c;AD	O,c;A	4a,O;u$8,O;l$63488,O;AD	c,O;A	S,c;u$3,S;l$2016,S;v$3,c;AD	S,c;A	0a,S;u$8,S;l$63488,S;AD	c,S;u$16,S;AD	O,S;A	S,(D)(Y*1);W$4,L;W$8,Q;J	F,$1;T	a6;U	a4

TEXT ·Fn30472(SB),$16-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
AS	AL,(D);I	N,N;AJ	a0;B	32(D),D;A	G,G;C	112(L),F;A(D)(G*1),G;A(F)(D*1),F;U	a2;a0:
d
a1:n	M;W$4,H;y	N;A	K,F;a2:C(G)(M*4),L;A	L,L;A	H,Q;A(Q)(D*1),Q;A(L)(D*1),L;I$3,Q;Z	a3;A	L,K;j(D)(K*1),K;A	K,O;u$3,K;l$2016,K;A	O,S;v$3,O;AD	K,O;u$8,S;l$63488,S;AD	S,O;A	Q,K;AU	O,(D)(K*1);W$4,Q;W$2,L;y	F;a3:A	F,K;v$1,F;I	F,F;T	a7;a4:AF$0,K;AB	a5;A	L,F;j(D)(F*1),F;A	F,L;u$3,F;l$2016,F;A	L,O;v$3,L;AD	F,L;u$8,O;l$63488,O;AD	O,L;A	Q,F;AU	L,(D)(F*1);a5:J	N,$1;AM	a1;U	a0;a6:y	F;a7:C	2(L),O;A	O,O;j(O)(D*1),O;A	O,4a;A	L,S;j(S)(D*1),S;A	S,0a;A	Q,Y;A	O,c;u$3,O;l$2016,O;v$3,c;AD	c,O;A	4a,c;u$8,c;l$63488,c;AD	O,c;u$16,c;A	S,O;u$3,S;l$2016,S;v$3,O;AD	O,S;A	0a,O;u$8,O;l$63488,O;AD	S,O;AD	O,c;A	c,(D)(Y*1);W$4,L;W$8,Q;J	F,$1;T	a6;U	a4

TEXT ·Fn30595(SB),$16-24
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),D;C	312(L),F;A(F)(D*1),L;I	L,L;AJ	a0;W$40,G;A(G)(D*1),N;I	N,N;Z	a0;A	F,4a;A	H,H;A(D)(H*1),H;A$1,Q;X	K,K;X	O,O;U	a2;a0:
d
a1:n	K;a2:I	Q,Q;Z	a3;C(M)(K*4),L;A	L,L;A(L)(D*1),Q;I	N,N;Z	a5;C(M)(K*4),N;C-4(N),N;A	N,N;C(H)(O*4),S;A	S,S;A(N)(D*1),N;A(S)(D*1),S;X	Y,Y;U	aa;a3:X	Q,Q;a4:W$2,O;J	L,O;AG	a1;U	a0;a5:I	N,N;T	a6;X	Y,Y;U	a8;a6:C(M)(K*4),L;C	4(L),L;A	L,L;C(H)(O*4),N;C	4(N),N;A	N,N;A(L)(D*1),L;A(N)(D*1),N;X	S,S;a7:C(S)(L*1),Y;A	Y,Y;R(D)(Y*1),Y;C(S)(Q*1),c;A	c,c;R(c)(D*1),c;C(c)(c*2),c;C(c)(Y*1),Y;C	2(Y),Y;v$2,Y;C(S)(N*1),c;A	c,c;r	R13B,(D)(c*1);n	S;A(G)(D*1),Y;J	Y,S;AM	a7;a8:A(F)(D*1),L;A	Y,N;A	N,Q;U	a4;a9:A	F,Y;A	4a,F;aa:C(Y)(N*1),c;A	c,c;R(c)(D*1),c;C(Y)(Q*1),F;A	F,F;R(D)(F*1),F;C(F)(F*2),F;C(F)(c*1),F;C	1(F),F;v$2,F;C(Y)(S*1),c;A	c,c;r	DL,(D)(c*1);C	1(Y),F;A(G)(D*1),Y;J	Y,F;AM	a9;A(D)(L*1),Q;A	4a,F;A	Y,N;U	a5

TEXT ·Fn30612(SB),$72-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-48(H),N;A	N,80(D);A	L,Q;A(Q)(F*1),Q;C	20(Q),K;A(K)(F*1),K;I	K,K;AJ	a0;C	116(Q),O;A(O)(F*1),O;J	O,K;AK	a1;a0:C	120(Q),O;A(O)(F*1),O;I	O,O;Z	a3;C	124(Q),S;A(S)(F*1),S;J	S,K;AG	a3;C	128(Q),Y;A(Y)(F*1),Y;J	Y,K;AV	a3;A	K,Y;t	S,K;C(O)(K*4),K;U	a2;a1:C	112(Q),O;A(F)(O*1),O;C(O)(K*4),O;A	K,Y;A	O,K;a2:A	K,K;A(K)(F*1),K;I	K,K;T	a4;A	Y,K;a3:C	24(Q),O;A	K,(F)(O*1);C	112(Q),O;A(F)(O*1),O;A(O)(F*1),K;a4:
B	D,m+0(FP)
A	H,60a;A	K,L;a5:A	K,O;R(O)(F*1),O;I	O,O;Z	a6;n	K;J	O,$37;T	a5;A	K,K;R(K)(F*1),K;J	K,$115;T	a6;C-16(H),N;W$24,Q;A	Q,(F)(N*1);W$-16,H;A	L,M;A	G,L;A$200,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37958(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a8;U	a7;a6:C	24(Q),K;B(F)(K*1),K;C	32(Q),O;B(O)(F*1),O;C	40(Q),S;B(S)(F*1),S;W$48,Q;B(Q)(F*1),Q;C-24(H),Y;A	Y,Y;B	Q,(F)(Y*1);C-32(H),Q;A	Q,Q;B	S,(F)(Q*1);C-40(H),Q;B	O,(F)(Q*1);A	N,Q;B	K,(F)(Q*1);A	L,M;A	N,H;A	G,L;A$200,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37958(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a8;a7:A	60a,D;A	D,80(F)
d
a8:
d

TEXT ·Fn31511(SB),$104-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;C-16(H),N;A	N,80(D);C	8(L),N;A(N)(F*1),Q;A	L,K;A(K)(F*1),O;J	O,Q;AB	a6;a0:A	O,S;R(S)(F*1),S;J	S,$10;AG	a1;I	S,S;Z	a5;J	S,$9;AK	a5;U	a6;a1:C-12(S),Y;J	Y,$1;z	a5;J	S,$32;Z	a5;J	S,$37;T	a6;n	O;A$37,L;U	a3;a2:A	O,S;R(S)(F*1),L;n	O;a3:J	L,$10;Z	a4;J	L,$13;Z	a4;J	O,Q;T	a2;A	Q,O;U	a5;a4:y	O;a5:n	O;J	Q,O;AM	a0;a6:A	O,(F)(K*1);A(N)(F*1),N;C-4(H),Q;A	O,(F)(Q*1);J	O,N;AB	ab;A	O,S;R(S)(F*1),S;J	S,$91;T	a7;A$93,L;U	a9;a7:J	S,$123;Z	a8;A$1,L;X	S,S;U	aa;a8:A$125,L;a9:n	O;A	O,(F)(Q*1);A	L,S;X	L,L;aa:
B	D,m+0(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,72a;B	K,88a;A	N,68a;A	Q,84a;A	L,76a;A	S,80a;A	M,Y;X	c,c;U	ae;ab:X	G,G;ac:A	O,(F)(K*1);A	H,80(D);A	G,D
A D,r0+24(FP)
d
ad:C	2(Q),M;B	F,D
A	l1+12(FP),G
A	Y,L;A	68a,N;A	K,Q;B	88a,K
A	l2+16(FP),Y
B	H,F;A	S,c;A	72a,H;A	80a,S;ae:J	O,N;AB	aj;A	M,56a;C-4(H),O;A	O,L;A(F)(L*1),M;J	M,N;AH	aq;af:A	M,(F)(L*1);A(F)(Q*1),L;J	L,N;AB	ao;A	L,M;R(F)(M*1),M;J	S,M;Z	an;A	L,60a;A	c,64a;I	Y,Y;Z	ag;J	G,c;AJ	am;ag:A	O,L;A	N,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn31508(SB);E 24a,D
B	m+0(FP),F
B	32(F),H
A	l2+16(FP),N
I	N,N;Z	ah;v$16,D;A	56a,Q;A	Q,K;AU	D,(H)(K*1);U	ai;ah:A	56a,Q;ai:A	84a,K;A(K)(H*1),O;A	60a,S;J	O,S;Z	al;A	64a,S;n	S;A	76a,Y;I	Y,Y;Z	ad;U	ak;aj:A	c,G;U	ac;ak:B	F,D;B	88a,K;B	H,F;A	S,G;A	72a,H;U	ac;al:B	F,D;B	88a,K;B	H,F;A$-1,G;A	72a,H;U	ac;am:A	L,O;A	c,G;U	ac;an:C	1(L),O;A	c,G;U	ac;ao:A	L,O;A	c,G;U	ac;ap:A	H,M;A	72a,H;aq:A	M,H;R(F)(H*1),H;J	H,$10;AG	ar;I	H,H;Z	ax;J	H,$9;AK	ax;U	az;ar:C-12(H),K;J	K,$1;AM	as;B	88a,K;U	ax;as:J	H,$32;T	at;B	88a,K;U	ax;at:J	H,$37;T	ay;C	1(M),H;A$37,M;U	av;au:A	H,K;R(F)(K*1),M;n	H;av:J	M,$10;Z	aw;J	M,$13;Z	aw;J	H,N;T	au;B	88a,K;A	N,M;U	ax;aw:C-1(H),M;B	88a,K;ax:C	1(M),H;J	N,H;AM	ap;U	b0;ay:B	88a,K;az:A	72a,H;U	af;b0:A	H,M;A	72a,H;U	af

TEXT ·Fn31517(SB),$40-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),D;C	56(L),F;A$0,(D)(F*1);C	48(L),F;A	F,28a;B$0,(D)(F*1);C	8(L),H;A	G,N;A	L,Q;C	4(G),K;C	4(L),O;C	8(G),S;C	16(G),Y;C	16(L),c;C	12(G),F;C	12(L),M;A	M,24a;C	40(L),M;A	M,20a;B$0,(D)(M*1);C	48(G),M;A	M,16a;C	36(L),M;A	M,12a;C	40(G),M;A	M,8a;C	32(L),M;A	M,4a;B$0,(D)(M*1);C	32(G),M;A	M,0a;C	28(L),M;W$28,G;W$24,L;B$0,(D)(L*1);B$0,(D)(c*1);B$0,(D)(H*1);B$0,(D)(Q*1);A(D)(N*1),N;A	N,(D)(Q*1);A(K)(D*1),N;A	N,(D)(O*1);A(D)(S*1),N;A(D)(Y*1),Q;A	Q,(D)(c*1);A	N,(D)(H*1);A(D)(F*1),F;A	24a,H;A	F,(D)(H*1);A	20a,F;A	16a,H;A	H,(D)(F*1);A	12a,F;A	8a,H;A	H,(D)(F*1);A	4a,F;A	0a,H;A	H,(D)(F*1);A	G,(D)(M*1)
A	l1+12(FP),G
C	24(G),F;A	F,(D)(L*1);C	20(G),F;A(D)(F*1),F
A	l0+8(FP),L
C	20(L),H;A	F,(D)(H*1)
A	l2+16(FP),F
I	F,F;Z	a0;A$68,H;A$69,M;A$70,N;X	Q,Q;U	a1;a0:C	64(G),H;R(D)(H*1),H;A$66,M;A$67,N;A	H,Q;A$65,H;a1:W	G,H;A	H,H;R(H)(D*1),H;W	G,M;A	M,M;R(M)(D*1),M;W	N,G;A	G,G;R(G)(D*1),G;B	·_consts+2128(SB),N;B(D)(N*1),N;C	52(L),K;B	N,(D)(K*1);A	28a,N;r	DL,(D)(N*1);C	47(L),F;r	CL,(D)(F*1);C	46(L),G;r	DIB,(D)(G*1);C	45(L),G;r	SIB,(D)(G*1);C	44(L),G;r	R9B,(D)(G*1)
d

TEXT ·Fn31603(SB),$96-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AS	AL,(D);A	M,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn31601(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),H
A	l1+12(FP),G
I	G,G;AJ	a2;I	D,D;T	a5
A	l3+20(FP),M
I	M,M;Z	a0;B	F,D
A	l0+8(FP),L
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn31617(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;T	a5;B	32(F),H
A	l1+12(FP),G
a0:J	G,$28;AH	a6
A	l2+16(FP),L
A	L,N;A(H)(N*1),Q;A	G,K;AW$1,K;A$2454267027,O;Aa	O,K;AW$35,K;J	Q,K;AJ	a1;C	12(L),Q;A(H)(Q*1),Q;X	D,D;U	ak;a1:B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn31624(SB)
B	m+0(FP),G
B	32(G),H;U	ai;a2:
A	l3+20(FP),N
I	N,N;Z	a5;A	N,Q;A$0,(H)(Q*1);C	8(N),Q;A$0,(H)(Q*1);C	4(N),Q;A(Q)(H*1),M;I	M,M;AJ	a3;u$2,M;I	M,M;Z	a3;A	D,60a;W$12,N;A(N)(H*1),L;B	F,D;X	G,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);A	60a,D;a3:
A D,r0+24(FP)
d
a4:X	D,D
A D,r0+24(FP)
d
a5:
A D,r0+24(FP)
d
a6:A	G,F;AW$1,F;A$2454267027,L;Aa	L,F;AW$35,F;Al$28,F,F;t	F,G;I	G,G;T	a7
A	l2+16(FP),F
U	ac;a7:
A	l2+16(FP),F
A	F,L;A(H)(L*1),L;I	L,L;AJ	ac;C-28(G),M;C	12(F),N;A(H)(N*1),N;Af	M;C(N)(L*4),N;C-4(N),N;J	L,$1;T	a8;X	S,S;U	ab;a8:A	L,Q;l$2147483646,L;X	D,D;U	aa;a9:W$-2,L;A	Y,G;A	S,D;aa:A	N,K;A(H)(K*1),O;E	M,S;A	G,Y;B	S,G;u	G,D;E	D,c;C-4(N),D;A	D,D;A	O,S;u	G,O;l$268435455,O;W$-8,N;E	Y,G;v	G,S;E	S,S;Am	c,S;A	S,(H)(K*1);A(H)(D*1),K;A	K,S;v	G,K;AD	K,O;A	O,(H)(D*1);A$-1,K;u	G,K;E	K,K;NOTQ	K;l	K,S;J	L,$2;T	a9;AF$0,Q;AB	ac;A	Y,G;ab:A	N,L;A(H)(L*1),N;E	M,M;A	G,D;B	M,G;u	G,S;E	S,M;E	D,G;v	G,N;E	N,N;Am	M,N;A	N,(H)(L*1);ac:A	F,G;A(H)(G*1),L;I	L,L;AJ	ad;C	12(F),M;A(H)(M*1),M;C(M)(L*4),M;C-4(M),M;n	L;U	ah;ad:T	af;ae:C	8(F),G;A$0,(H)(G*1);af:X	D,D;U	a5;ag:W$-4,M;ah:A	M,N;A(H)(N*1),N;I	N,N;T	af;C-2(L),N;A	N,(H)(G*1);y	L;J	L,$1;AG	ag;U	ae;ai:
A	l1+12(FP),G
U	a6;aj:A	O,D;ak:C(Q)(K*4),O;A	O,O;A(H)(O*1),O;A	Q,S;A	O,(H)(S*1);W$4,Q;C	1(D),O;A(H)(N*1),M;A	M,S;t	K,S;J	S,O;AG	aj;A	M,O;t	D,O;y	O;I	O,O;AJ	am;u$2,O;I	O,O;Z	al;B	N,72a;B	K,64a;B	H,80a;B	F,D;A	Q,L;X	G,G;A	O,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB)
A	l1+12(FP),G
A	l2+16(FP),L
B	80a,H;B	72a,N;B	64a,K;al:A(H)(N*1),M;am:t	K,M;A	M,(H)(N*1);U	ai

TEXT ·Fn32595(SB),$136-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),Q;C-368(Q),K;A	K,76a;A	K,80(D);C	124(L),O;C	84(L),S;A	L,Y;R(Y)(F*1),c;A(O)(F*1),K;A(S)(F*1),S;I	c,c;T	a0;C	84(L),S;a0:
A	L,l0+8(FP)
A	G,l1+12(FP)
A	O,116a;B	Y,120a;W	K,S;C(G)(S*1),O;I	M,M;T	a8;C(G)(S*1),O;C-1(O),O;A	O,O;R(O)(F*1),O;J	O,$39;T	a7;C	4(L),O;A(F)(O*1),O;I	c,c;T	a1;C	4(L),O;a1:C(O)(K*2),K;C(K)(G*2),O;C-2(O),O;A	O,O;C-1(G),S;j(O)(F*1),O;J	G,$2;AV	a4;A	O,c;l$64512,O;J	O,$56320;Z	a2;A	c,O;U	a4;a2:C(K)(G*2),O;C-4(O),O;A	O,O;j(F)(O*1),O;l$64512,O;J	O,$55296;T	a3;C-2(G),S;a3:C(K)(S*2),c;A	c,c;j(c)(F*1),O;a4:A	O,c;l$63488,O;j	c,G;J	O,$55296;T	a6;AF$10,c;AH	a5;C	1(S),O;C	128(L),c;A(F)(c*1),c;J	c,O;Z	a6;C(K)(S*2),K;C	2(K),K;A	K,K;j(K)(F*1),F;A	F,K;l$64512,F;J	F,$56320;T	a6;u$10,G;C(G)(K*1),F;C-56613888(F),F;U	ac;a5:I	S,S;AJ	a6;C(K)(S*2),K;C-2(K),K;A	K,K;j(K)(F*1),F;A	F,K;l$64512,F;J	F,$55296;T	a6;u$10,K;C(G)(K*1),G;C-56613888(G),G;a6:A	G,F;U	ac;a7:X	G,G;U	ay;a8:A	O,O;R(O)(F*1),O;J	O,$39;T	ax;C	4(L),O;A(F)(O*1),O;I	c,c;T	a9;C	4(L),O;a9:C(O)(K*2),K;C(K)(G*2),O;A	O,O;j(O)(F*1),O;A	O,S;l$63488,O;J	O,$55296;T	ab;AF$10,S;AH	aa;C	1(G),O;C	128(L),c;A(F)(c*1),c;J	c,O;Z	ab;C(K)(G*2),K;C	2(K),K;A	K,K;j(K)(F*1),F;A	F,K;l$64512,F;J	F,$56320;T	ab;u$10,S;C(S)(K*1),F;C-56613888(F),F;U	ac;aa:I	G,G;AJ	ab;C(K)(G*2),K;C-2(K),K;A	K,K;j(K)(F*1),F;A	F,K;l$64512,F;J	F,$55296;T	ab;u$10,K;C(K)(S*1),O;C-56613888(O),O;A	O,S;ab:A	S,F;ac:
B	D,m+0(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	Q,80a;A	F,104a;C-152(Q),L;A	L,112a;A	H,G;A	M,H;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn32592(SB)
B	m+0(FP),D
J	40(D),$0;T	av;A	112a,L;A	104a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn35425(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	av;I	D,D;Z	at;B	32(F),Q
A	l2+16(FP),H
I	H,H;T	ag
A	l0+8(FP),K
C	4(K),O;B	120a,S;R(Q)(S*1),S;A	116a,Y;A(Q)(Y*1),Y;A(Q)(O*1),O;I	S,S;T	ad;C	4(K),O;ad:C(O)(Y*2),O
A	l1+12(FP),S
C(O)(S*2),Y;A	Y,Y;j(Y)(Q*1),Y;A	Y,c;l$63488,Y;J	Y,$55296;T	af;AF$10,c;AH	ae;C	1(S),Y;C	128(K),D;A(Q)(D*1),D;J	D,Y;Z	af;C(O)(S*2),O;C	2(O),O;A	O,O;j(O)(Q*1),Q;A	Q,O;l$64512,Q;J	Q,$56320;T	af;u$10,c;C(c)(O*1),Q;C-56613888(Q),Q;U	an;ae:I	S,S;AJ	af;C(O)(S*2),O;C-2(O),O;A	O,O;j(O)(Q*1),Q;A	Q,O;l$64512,Q;J	Q,$55296;T	af;u$10,O;C(O)(c*1),Y;C-56613888(Y),Y;A	Y,c;af:A	c,Q;U	an;ag:
A	l0+8(FP),K
C	4(K),O;B	120a,S;R(Q)(S*1),S;A	116a,Y;A(Q)(Y*1),Y;A(Q)(O*1),O;I	S,S;T	ah;C	4(K),O;ah:C(O)(Y*2),O
A	l1+12(FP),S
C(O)(S*2),Y;C-2(Y),Y;A	Y,Y;C-1(S),c;j(Y)(Q*1),Y;J	S,$2;AV	ak;A	Y,D;l$64512,Y;J	Y,$56320;Z	ai;A	D,Y;U	ak;ai:C(O)(S*2),Y;C-4(Y),Y;A	Y,Y;j(Q)(Y*1),Y;l$64512,Y;J	Y,$55296;T	aj;C-2(S),c;aj:C(O)(c*2),D;A	D,D;j(D)(Q*1),Y;ak:A	Y,D;l$63488,Y;j	D,G;J	Y,$55296;T	am;AF$10,D;AH	al;C	1(c),Y;C	128(K),D;A(Q)(D*1),D;J	D,Y;Z	am;C(O)(c*2),O;C	2(O),O;A	O,O;j(O)(Q*1),Q;A	Q,O;l$64512,Q;J	Q,$56320;T	am;u$10,G;C(G)(O*1),Q;C-56613888(Q),Q;U	an;al:I	c,c;AJ	am;C(O)(c*2),O;C-2(O),O;A	O,O;j(O)(Q*1),Q;A	Q,O;l$64512,Q;J	Q,$55296;T	am;u$10,O;C(G)(O*1),G;C-56613888(G),G;am:A	G,Q;an:A	Q,96a;A	80a,L;W$-304,L;A	L,108a;B	F,D
A	l3+20(FP),G
A$1,M
A	l4+24(FP),N
B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn32592(SB)
B	m+0(FP),D
J	40(D),$0;T	av;A	108a,L;A	96a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn35425(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	av;I	D,D;T	ao;X	D,D;U	as;ao:B	32(F),H
A	l4+24(FP),M
A	M,N;A(N)(H*1),H;I	H,H;AJ	ap
A	l3+20(FP),H
W$1860,H;U	ar;ap:
A	l2+16(FP),H
J	H,$1;T	aq
A	l3+20(FP),H
W$2168,H;U	ar;aq:
A	l3+20(FP),H
W$2360,H;ar:B	F,D;A	76a,L;A	H,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn35514(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	av;A	D,92a
A	l0+8(FP),L
A	l1+12(FP),G
A	D,M;X	H,H
A	l4+24(FP),N
B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn32077(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	av;A	D,100a;B	F,D;A	92a,L;B D,(f);A L,8a;P ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	av;B	D,F;A	100a,D;as:A	D,88a;B	F,D;A	108a,L;B D,(f);A L,8a;P ·gcasmFwdFn35414(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	av;B	D,F;A	88a,D;U	au;at:X	D,D;au:A	D,84a;B	F,D;A	112a,L;B D,(f);A L,8a;P ·gcasmFwdFn35414(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;Z	aw;av:X	D,D
A D,r0+32(FP)
d
aw:B	G,D;A	80a,Q;A	84a,G;U	ay;ax:X	G,G;ay:A	Q,80(D);A	G,D
A D,r0+32(FP)
d

TEXT ·Fn32766(SB),$104-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),F;A	96(D),Q;A	F,K;t	Q,F;J	F,$65536;AK	a0;P Hp6(SB);U	aj;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	K,84a;C-112(K),G;A	G,64a;A	G,80(D);C-96(K),L;B D,(f);A L,8a;P ·gcasmFwdFn32037(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;A	D,72a;B	32(G),Q
A	l1+12(FP),K
A	K,K;B(K)(Q*1),K;A	84a,O;C-104(O),S;B	K,(Q)(S*1);A	64a,S;A	S,S;B	K,(Q)(S*1);A	80(G),K;C-16(K),Y;A	Y,80(G)
A	l4+24(FP),N
A	N,c;A(Q)(c*1),c;I	c,c;AG	a5;B	S,88a;A	K,76a;A	Y,60a;A	D,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn32040(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;A$64,L;B D,(f);A L,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;A	D,68a;B	32(G),F;C	8(D),H;B$0,(F)(H*1);C	4(D),H;r$0,(F)(H*1);C	16(D),H;AU$0,(F)(H*1);C	24(D),H;B$0,(F)(H*1);C	32(D),H;B$0,(F)(H*1);C	40(D),H;B$0,(F)(H*1);C	48(D),H;B$0,(F)(H*1);C	56(D),H;AU$0,(F)(H*1);A	D,H;A$25855028,(F)(H*1);B	88a,H;B(H)(F*1),H;A	76a,N;W$-8,N;B	H,(F)(N*1);A	60a,N;A	N,Q;B	H,(F)(Q*1);A	D,L
A	l4+24(FP),M
B	G,D;A	N,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn32431(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),H;A	72a,M;C	20(M),N;A	N,80a;A(N)(H*1),L;I	L,L;Z	a1;A	L,Q;A(Q)(H*1),Q;W$4,Q;q	Q,H;E(H),H;B	64(D),Q;g	Q,H;z	ai;B	56(D),Q;w$4,H;B(H)(Q*1),K;B	8(H)(Q*1),F;B	Ty4(SB),H;g	K,H;T	ah;B(F),G;k$-24;P	G;k$24
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),H;A	80a,N;a1:A	68a,L;A	L,(H)(N*1);X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn32432(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),Q;I	D,D;Z	a3;A	80a,K;A(K)(Q*1),K;C	12(K),O;A(O)(Q*1),O;C	8(K),S;A(S)(Q*1),S;C	44(K),Y;W(Q)(Y*1),S;C(S)(O*1),Y;C-1(Y),Y;I	Y,Y;AV	a2;C	48(K),c;C	56(K),D;A	Y,G;u$2,Y;u$2,S;A	G,G;B(c)(Q*1),c;R(D)(Q*1),D;C-1(O),L;t	S,Y;AQ	1(G),S;X	G,G;U	ab;a2:X	D,D;U	a8;a3:A	72a,G;W$24,G;A$1,(Q)(G*1);A	80a,G;A(G)(Q*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn32416(SB);AA 16a,X0
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),Q;A	72a,G;C	8(G),K;AA	X0,(Q)(K*1);A	G,D
B	m+0(FP),G
A	l4+24(FP),N
A	76a,K;A	84a,O;U	a5;a4:X	D,D
A D,r0+32(FP)
d
a5:A	K,80(G)
A	l0+8(FP),L
A	L,K;A(Q)(K*1),K;W$24,K;q	K,Q;E(Q),Q;B	64(G),K;g	K,Q;z	a7;B	56(G),K;w$4,Q;B(Q)(K*1),S;B	8(Q)(K*1),F;B	Ty8(SB),Q;g	S,Q;T	a6;B(F),Q
A	l2+16(FP),M
A	l3+20(FP),H
A	D,K;B	G,D;A	K,G;k$-24;P	Q;k$24
B	m+0(FP),D
J	40(D),$0;T	a4;A	72a,L;B D,(f);A L,8a;P ·gcasmFwdFn32044(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;A	84a,F;A	F,80(G)
A	l2+16(FP),D
A D,r0+32(FP)
d
a6:B	S,D;B	Q,L;B	Ty3(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:W$16,K;R(K)(Q*1),K;A	72a,G;C	8(G),O;B	D,S;NEGQ	D;I$1,K;As	D,S;B	S,(Q)(O*1);A$2147483648,K;q	S,K;A$4294967295,O;g	O,K;AH	a9;C	24(G),S;A$2,(Q)(S*1);A	G,D;B	F,G
A	l4+24(FP),N
A	76a,K;A	84a,O;U	a5;a9:C	24(G),S;A$5,(Q)(S*1);A	G,D;B	F,G
A	l4+24(FP),N
A	76a,K;A	84a,O;U	a5;aa:y	L;W$-4,Y;ab:AF$0,D;AB	ae;I	L,L;AK	ac;X	H,H;U	ag;ac:J	L,O;AV	ad;X	H,H;U	ag;ad:C(L)(c*1),H;A	H,H;R(H)(Q*1),H;U	ag;ae:J	L,$15;z	af;X	H,H;U	ag;af:A	Y,H;B	G,M;B	H,G;B	c,N;AW	G,c;l$15,c;B	M,G;A	c,H;B	N,c;ag:q	G,G;AQ(G)(G*4),G;DECQ	S;A	H,H;AC	SIB,H;q	H,G;AZ	S,S;AG	aa;B	G,D;U	a8;ah:B	K,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ai:P	Tbnd(SB);aj:U	aj

TEXT ·Fn33514(SB),$120-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),Q;C-16(Q),S;A	S,80(D);C-4(Q),S;A$0,(F)(S*1);C-8(Q),S;A$0,(F)(S*1);C-12(Q),Y;A$0,(F)(Y*1);C	4(L),c;q	F,c;AO(c),c;I$17,c;Z	a0;X	H,H;U	a2;a0:AF$1,c;AB	a1;C	6(L),H;U	a2;a1:C	16(L),H;A(H)(F*1),H;a2:A	S,108a;A	Y,104a;W$8,L;A(L)(F*1),L;A	c,N;v$5,c;C	4(M),K;A	K,100a;j(F)(K*1),O;AO	O,S;I	N,N;AT	L,c;I$17,O;Z	a3;X	L,L;U	a5;a3:AF$1,S;AB	a4;C	6(M),L;U	a5;a4:C	16(M),L;A(F)(L*1),L;a5:
B	D,m+0(FP)
A	M,l2+16(FP)
A	Q,92a;C	8(M),Y;A	Y,96a;A(Y)(F*1),F;A	S,Y;v$5,S;C(H)(G*2),H;t	G,c;C-8(Q),G;C-12(Q),K;C-4(Q),O;I	Y,Y;AT	F,S;A	L,M;X	N,N;A	G,Q;A	H,L;A	c,G;A	S,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;A O,36a;P ·gcasmFwdFn35747(SB);E 40a,D
B	m+0(FP),F
B	32(F),S;A	100a,Y;q	S,Y;AO(Y),Y;A	104a,c;A(c)(S*1),c;B	F,D;A	96a,F;A(F)(S*1),F;I	Y,Y;AV	a6;A	Y,F;v$5,F;a6:J	F,c;Z	aa;I	F,F;T	a7;X	G,G;U	ab;a7:C-1(F),G;J	c,G;Z	a8;X	G,G;U	ab;a8:
A	l2+16(FP),G
C	16(G),L;A(L)(S*1),L;AF$1,Y;AB	a9;C	6(G),L;a9:C(L)(F*2),G;C-2(G),G;A	G,G;j(S)(G*1),G;J	G,$46;Z	aa;X	G,G;U	ab;aa:A	108a,G;A(G)(S*1),G;ab:A	92a,F;A	F,80(D);A	G,D
A D,r0+24(FP)
d

TEXT ·Fn33592(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	G,H;A(H)(F*1),N;I	N,N;AJ	a0;X	G,G;U	ag;a0:C	108(L),N;A(N)(F*1),N;I	N,N;T	a1;X	G,G;U	ag;a1:C	120(L),Q;A(Q)(F*1),K;C	116(L),O;A(O)(F*1),O;J	O,K;AG	a2;X	G,G;U	ag;a2:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
B	H,88a;A	Q,84a;C(N)(K*4),H;A	H,H;A	80(D),N;A	N,56a;C-80(N),Q;W$-4,N;A	N,80a;A(H)(F*1),H;A	H,60a;A	Q,80(D);A$0,(F)(N*1);X	L,L;A	G,M;A$9393026,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn35679(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ae;A	D,L;A$8591141,G;A	L,M
A	l1+12(FP),H
B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35666(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ae;A	D,64a;A	56a,M;W$-4,M;A	D,L;A	60a,G
A	l1+12(FP),H
B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35656(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ae;B	32(F),H;B	88a,M;A(M)(H*1),M;I	M,M;AJ	a4
A	l0+8(FP),G
C	8(G),M;j(H)(M*1),N;AF$0,N;AB	a3;R(H)(M*1),N;AF$0,N;AB	ad;AU$2,(H)(M*1);U	ad;a3:C	12(G),Q;A(Q)(H*1),Q;AO	N,N;A	N,K;v$5,N;I	K,K;AT	Q,N;I	N,N;Z	ad;l$30,K;AU	K,(H)(M*1);U	ad;a4:A	56a,G;C-72(G),M;A	M,76a;A	D,(H)(M*1);C-68(G),N;A	N,72a;C-64(G),Q;A	N,K;C-72(G),O;A	O,O;A	80a,S;A(S)(H*1),S;AU$8,(H)(Q*1);A$26254004,(H)(K*1);A(O)(H*1),L;I	L,L;T	a5;AU$2,(H)(Q*1);U	ac;a5:J	S,$-1;AV	a6;Z	a8;C(L)(S*2),K;A	K,K;j(K)(H*1),K;I	K,K;Z	a7;a6:AU$1,(H)(Q*1);C-56(G),Q;B$0,(H)(Q*1);U	ac;a7:A$8,D;U	a9;a8:A	Q,80a;A	L,68a;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn35766(SB);E 16a,D
B	m+0(FP),G
B	32(G),H;A	80a,F;j(F)(H*1),M;A	56a,G;A	68a,L;A	72a,N;A	F,Q;A	D,S;A	M,D
B	m+0(FP),F
A	76a,M;a9:J	S,$1023;AG	aa;l$31,D;A	S,K;u$5,S;AD	S,D;U	ab;aa:C-60(G),K;A	S,(H)(K*1);AD$-32,D;A	S,K;ab:C-52(G),O;A	L,(H)(O*1);AU	D,(H)(Q*1);C-56(G),Q;n	K;A	K,(H)(Q*1);ac:
A	l0+8(FP),L
W$4,L;B	F,D;A	N,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn35528(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	ae;A	72a,L;B D,(f);A L,8a;P ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	ae;B	32(D),G;A	76a,F;A(F)(G*1),F;A	56a,H;C-76(H),M;A	F,(G)(M*1);B	D,F;ad:B	F,D;A	64a,L;B D,(f);A L,8a;P ·gcasmFwdFn35641(SB)
B	m+0(FP),G
J	40(G),$0;Z	af;ae:X	D,D
A D,r0+16(FP)
d
af:B	32(G),F;A	56a,L;A	L,80(G);A	84a,G;n(F)(G*1)
A	l0+8(FP),G
W$4,G;ag:A	G,D
A D,r0+16(FP)
d

TEXT ·Fn33600(SB),$64-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);W$188,L;A	G,M;A$1,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn33602(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),H
A	l0+8(FP),L
C	808(L),N;A	D,(H)(N*1);W$252,L;B	F,D;A$2,G
A	l1+12(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn33602(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),H
A	l0+8(FP),L
C	812(L),N;A	D,(H)(N*1);W$316,L;B	F,D;A$1,G
A	l1+12(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn33602(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),H
A	l0+8(FP),L
C	816(L),N;A	D,(H)(N*1);W$380,L;B	F,D;A$2,G
A	l1+12(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn33602(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),H
A	l0+8(FP),L
C	820(L),N;A	D,(H)(N*1);W$444,L;B	F,D;X	G,G
A	l1+12(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn33602(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),H
A	l0+8(FP),L
C	824(L),N;A	D,(H)(N*1);W$508,L;B	F,D;X	G,G
A	l1+12(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn33602(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a0;B	32(F),G
A	l0+8(FP),F
C	828(F),L;A	D,(G)(L*1)
A	l1+12(FP),D
A	D,D;A(G)(D*1),D;I	D,D;AG	a1;C	832(F),D;r$0,(G)(D*1);X	L,L;U	a3;a0:
d
a1:
d
a2:n	L;a3:C(F)(L*4),H;C	808(H),H;A	H,H;A(H)(G*1),H;C	4(H),M;A(M)(G*1),M;I	M,M;AG	a4;J	L,$5;T	a2;U	a1;a4:X	N,N;X	Q,Q;a5:I	N,N;AK	a6;X	K,K;U	a8;a6:J	N,M;AV	a7;X	K,K;U	a8;a7:C	12(H),K;A(K)(G*1),K;C(K)(N*4),K;A	K,K;A(K)(G*1),K;a8:W$8,K;A(K)(G*1),K;I	K,K;Z	a9;I	Q,Q;T	ab;J	K,$1;AP	R9B;R	R9B,Q;U	aa;a9:I	Q,Q;T	ac;X	Q,Q;aa:n	N;J	M,N;AG	a5;U	ac;ab:r$1,(G)(D*1)
d
ac:J	L,$5;Z	a1;n	L;U	a3

TEXT ·Fn33615(SB),$152-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
B	32(D),F;A	80(D),Q;C-336(Q),K;A	K,80(D);A	N,O;A(O)(F*1),F;I	F,F;AG	ab
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	Q,84a;A	K,96a;B	O,128a;C-352(Q),L;A	L,88a;A	L,80(D);B D,(f);A L,8a;P ·gcasmFwdFn37732(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;B	F,136a;A	88a,H;A	H,H;A	84a,M;W$-344,M;B(M)(F*1),D
A	l1+12(FP),M
W$24,M;A	M,108a;B(H)(F*1),F;B	F,120a;A	96a,F;A	F,80(G);A$1000,L;B D,(f);B L,8a;P ·gcasmH195(SB);B 16a,D;B	136a,G;A	108a,F;A(F)(G*1),F;J	F,$6;Z	a0
B	m+0(FP),D
A	l2+16(FP),M
A	84a,Q;U	ab;a0:
A	l1+12(FP),F
W$8,F;A(F)(G*1),L;I	L,L;T	a1
B	m+0(FP),D
A	l2+16(FP),M
A	84a,Q;U	ab;a1:B	D,112a;A	L,80a
B	m+0(FP),D
A$26254212,G;A$25885348,M;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a9;I	D,D;Z	a2;B	120a,Q;IMUL3Q	$1000,Q,Q;B	112a,K;q	K,Q;B	32(F),K;At	X1,X1;CVTSQ2SD	Q,X1;U	a4;a2:B	F,D;A	80a,L;A$26254212,G;A$25829636,M;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn15043(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a9;I	D,D;T	a3;B	F,D
A	l2+16(FP),M
A	84a,Q;U	ab;a3:B	32(F),H;C	136(D),M;A(M)(H*1),H;A	H,100a;A	D,L
A	l4+24(FP),G
B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn31681(SB);AA 16a,X0
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),K;B	D,F;A	100a,D;Av	X0,X1;a4:A	D,Q;A(K)(Q*1),Q;W$24,Q;q	K,Q;E(Q),Q;B	64(F),K;g	K,Q;z	ad;B	56(F),K;w$4,Q;B(K)(Q*1),O;B	8(K)(Q*1),Q;B	Ty11(SB),L;g	O,L;T	ac;B(Q),K;A	84a,M;C-4(M),O;C-8(M),H;A	D,L;Av	X1,X0;X	G,G;A	O,M
A	l4+24(FP),N
B	F,D;B	Q,F;k$-40;P	K;k$40
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),F;A	84a,Q;C-332(Q),K;AU$0,(F)(K*1);A	96a,H;A	H,O;A$26254004,(F)(O*1);J	Q,$272;T	a5;AU$2,(F)(K*1);U	a6;a5:C-272(Q),O;C-320(Q),S;A	O,(F)(S*1);AU$0,(F)(K*1);C-324(Q),K;A$128,(F)(K*1);a6:C-8(Q),K;A(K)(F*1),G;W$-4,Q;W(F)(Q*1),G
A	l0+8(FP),L
X	M,M
A	l4+24(FP),N
B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn33611(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	a9;B	32(F),N;B	128a,Q;A(Q)(N*1),Q;I	Q,Q;AG	a8;A	D,92a;C	8(D),Q;A	Q,108a;A(Q)(N*1),Q;C	4(D),K;A	K,104a;q	K,N;AO(N),H;A	H,N;v$5,N;I	H,H;AT	Q,N
A	l2+16(FP),L
A	D,G;X	M,M;A	N,H;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35560(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),G
A	l3+20(FP),F
C	4(F),H;A(H)(G*1),H;J	H,$17;Z	a7;A	92a,D
B	m+0(FP),F
U	a8;a7:C	8(F),H;A$0,(G)(H*1);A	108a,H;A(H)(G*1),H;A	104a,M;q	G,M;AO(M),M;A	M,N;v$5,M;W$12,F;I	N,N;AT	H,M;A	M,(G)(F*1);A	92a,D
B	m+0(FP),F
a8:A	D,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;Z	aa;a9:X	D,D
A D,r0+32(FP)
d
aa:B	G,D
A	l2+16(FP),M
A	84a,Q;ab:A	Q,80(D);A	M,D
A D,r0+32(FP)
d
ac:B	O,D;B	Ty3(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);AR	D,D

TEXT ·Fn3380(SB),$88-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),G;A	80(D),F;A	F,60a;C-48(F),H;A	H,68a;A	H,80(D);W$-12,F;A	F,76a;A$0,(G)(F*1);X	L,L;B D,(f);A L,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),F
A	l0+8(FP),N
C	28(N),Q;A(Q)(F*1),L;C	24(N),Q;A	Q,72a;R(Q)(F*1),Q;B	·_consts+224(SB),K;A(K)(F*1),K;A	60a,H;C-28(H),O;A	K,(F)(O*1);C-32(H),K;C-12(H),O;A	O,(F)(K*1);C-24(H),K;C-8(H),O;A	O,(F)(K*1);W$-32,H;C	16(N),F;J	Q,$8;A$0,G;Ad	F,G;A$8805101,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;J	D,$-1;Z	a5;B	32(F),H;A	60a,N;C-8(N),Q;B(H)(Q*1),K;q$-2147483648,K;B$-4294967297,O;g	O,K;AH	a0;A	72a,N;R(N)(H*1),N;A	68a,M;A	M,Q;B$9223372034707292160,K;B	K,(H)(Q*1);J	N,$8;A$2,L;A$1,H;Ad	H,L;B	F,D;A$9101494,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;T	a4;U	a5;a0:A	Q,72a;A	76a,G;A(H)(G*1),G;A(G)(H*1),L;A	L,64a;W$-16,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),F;A	64a,H;W$-8,H;A	H,H;A(H)(F*1),H;I	H,H;Z	a3;A	72a,G;A(G)(F*1),G;C	244(H),L;A(F)(L*1),L;A	G,H;l$3,G;I	G,G;AP	DIB;R	DIB,M;J	L,H;SETGT	R8B;R	R8B,N;l	N,M;J	L,H;AG	a2;I	G,G;T	a2;E	H,G;B	G,L;Ar$63,G;A$2748779070,M;Aa	M,L;B	L,M;Ar$38,L;t	G,L;Al$100,L,L;J	H,L;Z	a1;A$1,M;U	a2;a1:Ar$40,M;t	G,M;Al$400,M,G;J	H,G;AP	CL;R	CL,M;a2:
A	l1+12(FP),G
W$8,G;I	M,M;A$2,L;A$3,H;AE	H,L;A	L,(F)(G*1);B	D,F;U	a5;a3:X	L,L;A$8684739,G;A	L,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;Z	a5;a4:
d
a5:A	60a,D;A	D,80(F)
d

TEXT ·Fn3425(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),F;A	F,56a;W$-16,F;A	F,80a;A	G,G;q	32(D),G;A	F,80(D);A$1,(G);B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a5;A	D,76a;B	32(G),F
A	l0+8(FP),N
C-32(N),Q;A	Q,Q;A(Q)(F*1),Q;I	Q,Q;T	a0;A	56a,N;W$-8,N;A$2,(F)(N*1);A	D,L;A$5,M;A	80a,H;B	G,D;A$9019611,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a5;U	a6;a0:A	Q,64a;A	56a,N;W$-8,N;A	N,84a;A$3,(F)(N*1);A	D,L;A$5,M;A	80a,H;B	G,D;A$9019611,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),F
A	l0+8(FP),N
C-16(N),Q;A	Q,Q;R(Q)(F*1),Q;I	Q,Q;T	a1;A	84a,N;A$1,(F)(N*1);A	80a,G;U	a3;a1:C-15(N),Q;A	Q,Q;R(Q)(F*1),Q;W$-24,N;I	Q,Q;T	a2;A	N,G;U	a3;a2:A	N,Q;A(F)(Q*1),Q;n(F)(Q*1);A	N,G;a3:A	76a,L;A$4,M;A	G,H;A$8451051,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),G;A	64a,F;A	F,F;A(F)(G*1),F;W$-4,F;A	F,F;A(F)(G*1),F;W$4,F;A(F)(G*1),L;A	L,60a;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,72a;C	28(D),L;l$-8,L
B	m+0(FP),D
B D,(f);A L,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a5;B	32(G),F;C	16(D),N;A	72a,M;A	M,(F)(N*1);C	8(D),N;B$0,(F)(N*1);A	D,N;B$94489280513,Q;B	Q,(F)(N*1);I	M,M;Z	a4;A	D,68a;B	F,88a;C	20(D),L;B	G,D;A	60a,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	68a,D
B	m+0(FP),G
B	88a,F;A	72a,M;a4:C(D)(M*1),N;C	20(N),N;A	N,N;r$0,(F)(N*1);A	84a,N;A$262,(F)(N*1);A	80a,H;A	H,N;A	D,(F)(N*1);B	G,D;A	76a,L;A$8922776,G;A$4,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13293(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;Z	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:A	56a,G;A	G,80(F);A	76a,D
A D,r0+16(FP)
d

TEXT ·Fn34451(SB),$176-44
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
E l6+32(FP),K
A	80(D),O;A	96(D),S;A	O,Y;t	S,O;J	O,$65536;AV	a4;B	32(D),O;C-32(Y),S;A	S,80(D);A	K,S;A(S)(O*1),c;I	c,c;AG	a3
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
A	N,l4+24(FP)
A	Q,l5+28(FP)
A	K,l6+32(FP)
A	Y,116a;B	S,144a;A	G,c;A(c)(O*1),c;I	c,c;Z	a1;C	16(G),F;A(O)(F*1),F;I	F,F;AJ	a0;A	c,100a;C	4(H),L;A(O)(L*1),L;A	L,80a;C	20(L),N;A(N)(O*1),N;A	N,96a;B	D,152a;X	D,D;A	D,72a;B	152a,D;U	b5;a0:X	G,G;U	a7;a1:C	16(G),c;A(O)(c*1),c;I	c,c;AJ	a2;C	4(G),F;C	4(H),L;A(F)(O*1),F;A	F,88a;A(O)(L*1),L;A	L,68a;B	D,160a;X	D,D;A	D,60a;B	160a,D;U	au;a2:X	G,G;U	a7;a3:X	G,G;U	a6;a4:P Hp6(SB);a5:AR	D,D;U	a5;a6:A	Y,80(D);A	G,D
A D,r0+40(FP)
d
a7:I	G,G;T	a8;A$1,G;U	a6;a8:A	H,c;A(O)(c*1),G;W$40,G;q	G,O;E(O),O;B	64(D),G;g	G,O;z	as;B	56(D),G;w$4,O;B(O)(G*1),F;B	8(O)(G*1),O;B	c,G;B	Ty7(SB),c;g	F,c;T	ar;B	G,136a;B(O),N;C-16(Y),L;A	L,112a;A	H,G;A	K,M;B	O,F;k$-32;P	N;k$32
B	m+0(FP),D
J	40(D),$0;T	ae;B	32(D),G;B	144a,F;A(F)(G*1),H;I	H,H;AJ	a9;A	116a,Y;X	G,G;U	a6;a9:A	116a,H;C-8(H),M;A(M)(G*1),L
A	l5+28(FP),N
A	N,N;A	L,(G)(N*1);I	L,L;T	aa;A	H,Y;A$1,G;U	a6;aa:AJ	ab;A	M,108a;B	N,128a;u$2,L;B D,(f);A L,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ae;B	32(G),F;I	D,D;T	ac;B	G,D;A	116a,H;B	F,G;B	144a,F;ab:A$7,(G)(F*1);A	H,Y;X	G,G;U	a6;ac:A	D,56a
A	l4+24(FP),H
A	H,H;B	H,120a;A(H)(F*1),L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),D
J	40(D),$0;T	ae;B	32(D),H;B	120a,N;A	56a,Q;A	Q,(H)(N*1);B	128a,N;A(N)(H*1),K;I	K,K;AJ	ad;A	116a,G;A	108a,K
A	l3+20(FP),L
A	112a,O;X	F,F;U	ag;ad:A	116a,Y;A$1,G;U	a6;ae:X	D,D
A D,r0+40(FP)
d
af:W$4,Q;A	S,F;ag:I	F,F;AK	ah;X	M,M;U	am;ah:A(H)(K*1),S;J	S,F;AG	ai;X	M,M;U	am;ai:A	O,S;A(H)(S*1),S;I	S,S;Z	ak;C(S)(F*2),S;A	S,S;j(H)(S*1),S;C	4(L),Y;A(H)(Y*1),Y;C	32(Y),c;A(H)(c*1),c;J	c,S;AG	aj;W$28,Y;t	c,S;W(H)(Y*1),S;aj:AD$1610612736,S;U	al;ak:C-12(G),Y;A(H)(Y*1),Y;C(Y)(F*4),Y;A	Y,Y;A(H)(Y*1),S;al:C	12(L),Y;A	S,(H)(Y*1);A$1,M;am:I	M,M;Z	an;C-20(G),S;A$0,(H)(S*1);B	136a,S;A(H)(S*1),Y;W$16,Y;q	Y,H;E(H),H;B	64(D),Y;g	Y,H;z	aq;B	56(D),Y;w$4,H;B(H)(Y*1),c;B	8(H)(Y*1),H;B	Ty10(SB),Y;g	c,Y;T	ap;A	F,84a;A	Q,104a;B(H),N;W$-20,G
A	l6+32(FP),M
B	H,F;k$-32;P	N;k$32
B	m+0(FP),H
J	40(H),$0;T	ae
A	l0+8(FP),L
W$4,L;A	D,G
A	l6+32(FP),M
B	H,D;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn34435(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ae;B	32(F),H;A	104a,N;A	N,Q;A	D,(H)(Q*1);B	144a,Q;A(Q)(H*1),K;I	K,K;AG	ao;B	F,D;A	116a,G;A	84a,F
A	l3+20(FP),L
A	N,Q;A	108a,K;A	112a,O;B	128a,N;an:C	1(F),S;A(H)(N*1),Y;J	Y,S;AG	af;A	G,Y;A$1,G;U	a6;ao:B	F,D;A	116a,Y;X	G,G;U	a6;ap:B	c,D;B	Y,L;B	Ty3(SB),G;P	Tsig(SB);aq:P	Tbnd(SB);ar:B	F,D;B	c,L;B	Ty3(SB),G;P	Tsig(SB);as:P	Tbnd(SB);at:
A	l1+12(FP),G
A	88a,F;A	68a,L
A	l2+16(FP),M
A	l5+28(FP),Q
A	l6+32(FP),K
B	144a,S;A	116a,Y;A	D,c;A	N,60a;B	H,O
B	m+0(FP),D
A	l3+20(FP),H
A	l4+24(FP),N
au:A	c,64a;A	60a,N;C(N)(c*1),Q;v$1,Q;A	Q,108a;C(F)(Q*4),S;A	S,S;A(O)(S*1),S;I	S,S;AV	av;C	4(L),K;A(O)(K*1),K;W	S,K;U	aw;av:C	12(L),K;l$2147483647,S;W(O)(K*1),S;A	S,K;aw:A	M,L;A	K,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;I	D,D;AK	ax;A	60a,N;A	108a,D;U	ay;ax:Z	az;A	108a,N;n	N;A	64a,D;ay:J	D,N;AG	at;B	F,D
A	l0+8(FP),L
A	l4+24(FP),N
A	l5+28(FP),Q
A	l6+32(FP),K
B	144a,S;A	116a,Y;X	G,G;B	H,O
A	l3+20(FP),H
U	a7;az:A	68a,D;A	108a,G;b0:
A	l1+12(FP),N
C	8(N),Q;A(Q)(H*1),Q;I	Q,Q;Z	b2;C(Q)(G*2),N;A	N,N;j(H)(N*1),N;C	32(D),Q;A(H)(Q*1),Q;J	Q,N;AG	b1;C	28(D),K;t	Q,N;W(H)(K*1),N;b1:AD$1610612736,N;U	b3;b2:C	12(N),Q;A(H)(Q*1),Q;C(Q)(G*4),Q;A	Q,Q;A(H)(Q*1),N;b3:
A	l3+20(FP),G
C	12(G),c;A	N,(H)(c*1);B	F,D
A	l0+8(FP),L
A	l4+24(FP),N
A	l5+28(FP),Q
A	l6+32(FP),K
B	144a,S;A	116a,Y;A$1,G;B	H,O
A	l3+20(FP),H
U	a7;b4:B	H,D
A	l1+12(FP),G
A	80a,L
A	l3+20(FP),H
A	l5+28(FP),Q
A	l6+32(FP),K
B	144a,S;A	116a,Y;A	100a,c;A	N,72a;B	M,O
A	l2+16(FP),M
A	96a,N;b5:A	F,76a;A	72a,Q;C(Q)(F*1),S;A	S,92a;l$-2,S;W	c,S;A	S,S;j(O)(S*1),S;J	N,S;AJ	b6;C	4(L),K;A(O)(K*1),K;W	S,K;U	b7;b6:C	12(L),K;A(O)(K*1),O;C(S)(O*1),K;t	N,K;b7:A	M,L;A	K,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;A	92a,F;v$1,F
B	m+0(FP),H
B	32(H),M;I	D,D;AK	b8;A	72a,N;U	b9;b8:Z	ba;C	1(F),N;A	76a,F;b9:J	F,N;AG	b4;B	H,D
A	l0+8(FP),L
A	l3+20(FP),H
A	l4+24(FP),N
A	l5+28(FP),Q
A	l6+32(FP),K
B	144a,S;A	116a,Y;X	G,G;B	M,O;U	a7;ba:B	M,H;A	80a,D;A	F,G
B	m+0(FP),F
U	b0

TEXT ·Fn3449(SB),$96-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),G;A	80(D),F;A	F,64a;W$-16,F;A	F,84a;A	F,80(D);C	4(L),F;A	L,H;A(F)(G*1),F;A	F,76a;A(H)(G*1),G;A	G,72a;X	L,L;B D,(f);A L,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),F
A	l1+12(FP),L
C	28(L),H;A(F)(H*1),H;J	H,$1;T	a7;C	56(L),H;R(F)(H*1),H;C	48(L),N;J	H,$4;T	a0;A	N,G;B(G)(F*1),G;A	64a,H;C-8(H),M;B	G,(F)(M*1);U	a1;a0:A	N,80a;A	64a,G;W$-8,G;A	N,L;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a9;I	D,D;Z	a6;B	32(F),G;B	F,D
A	l1+12(FP),L
B	G,F;a1:C	16(L),G;A(G)(F*1),L;A	L,68a;W$-40,L;B D,(f);A L,8a;P ·gcasmFwdFn3096(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H;A	68a,N;W$-32,N;A	N,N;A(N)(H*1),N;I	N,N;Z	a5;A	64a,Q;C-8(Q),K;B(K)(H*1),G;AQ-2147483648(G),K;B$-4294967297,O;g	O,K;AB	a4;A	76a,M;A	M,K;Aj$1,M;C(M)(N*1),L;AF$0,K;AB	a2;A	L,M;A(M)(H*1),M;A	72a,N;W	N,M;A	M,M;A(M)(H*1),H;U	a3;a2:A	72a,H;a3:B	64(D),M;E	H,H;g	M,H;z	ad;B	56(D),M;w$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty1(SB),H;g	N,H;T	ac;B(F),H;k$-32;P	H;k$32
B	m+0(FP),H
J	40(H),$0;T	a9;B	32(H),G
A	l2+16(FP),F
C	8(F),L;A$4,(G)(L*1);A	F,F;E	D,D;B	D,(G)(F*1);U	ab;a4:A	84a,M;A	M,F;B$9223372034707292160,N;B	N,(H)(F*1);A$1,L;A$9101494,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;T	a9;B	F,H;U	ab;a5:X	L,L;A$8641601,G;A	L,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;T	a9;B	F,H;U	ab;a6:B	F,D;A$9,G;A$1,F;A	80a,L;U	a8;a7:A$1,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;A$1,G;X	F,F;X	L,L;a8:X	M,M;A	M,H;A	L,N;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;Z	aa;a9:
d
aa:B	F,H;ab:A	64a,D;A	D,80(H)
d
ac:B	N,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);AR	D,D

TEXT ·Fn34704(SB),$96-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),F;A	96(D),H;A	F,N;t	H,F;J	F,$65536;AV	a0;B	32(D),F;C-32(N),H;A	H,80(D);A	G,H;A(H)(F*1),N;I	N,N;AG	a2;J	M,$3500;AG	a3
B	D,m+0(FP)
A	G,l1+12(FP)
B	H,80a;U	a5;a0:P Hp6(SB);a1:AR	D,D;U	a1;a2:W$32,80(D)
d
a3:A$31,(F)(H*1);U	a2;a4:A	Q,L;A	N,M;a5:A	L,68a;C	8(L),N;A(N)(F*1),Q;I	Q,Q;Z	a7;A	M,60a;A	Q,K;A(F)(K*1),K;I	K,K;T	a6;A	N,76a;A	Q,64a;C	8(Q),H;A(H)(F*1),H;W$8,H;A(H)(F*1),L;n	M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn34702(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ab;B	32(F),G;A	76a,H;A	D,(G)(H*1);B	80a,H;A(H)(G*1),M;I	M,M;AG	a8;C	4(D),H;A	68a,M;A	M,(G)(H*1);B	F,D;A	64a,L;B D,(f);A L,8a;P ·gcasmFwdFn34700(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ab;A	D,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),F
A	l1+12(FP),G
A	68a,L;B	80a,H;A	60a,M;U	a7;a6:n	M;A	Q,L;B D,(f);A L,8a;A G,12a;A M,16a;P ·Fn34704(SB)
B	m+0(FP),D
J	40(D),$0;T	ab;B	32(D),F
A	l1+12(FP),G
A	68a,L;B	80a,H;A	60a,M;a7:C	12(L),N;A(N)(F*1),Q;I	Q,Q;Z	a2;A	Q,K;A(K)(F*1),K;I	K,K;Z	a9;A(F)(H*1),N;I	N,N;AG	a2;C	1(M),N;J	N,$3501;T	a4;U	a3;a8:B	F,D;A	64a,L;B D,(f);A L,8a;P ·gcasmFwdFn34700(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ab;A	D,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),G
J	40(G),$0;T	ab;B	G,D;U	a2;a9:A	N,76a;A	Q,72a;C	8(Q),H;A(H)(F*1),H;W$8,H;A(H)(F*1),L;n	M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn34702(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ab;B	32(F),G;A	76a,H;A	D,(G)(H*1);B	80a,H;A(H)(G*1),H;I	H,H;AJ	aa;B	F,D;A	72a,L;B D,(f);A L,8a;P ·gcasmFwdFn34700(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ab;A	D,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),G
J	40(G),$0;T	ab;B	G,D;U	a2;aa:C	4(D),H;A	68a,M;A	M,(G)(H*1);B	F,D;A	72a,L;B D,(f);A L,8a;P ·gcasmFwdFn34700(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ab;A	D,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn33742(SB)
B	m+0(FP),G
J	40(G),$0;T	ab;B	G,D;U	a2;ab:
d

TEXT ·Fn34805(SB),$120-20
V
B m+0(FP),D
E l0+8(FP),L
A	80(D),G;A	96(D),F;A	G,H;t	F,G;J	G,$65536;AK	a0;P Hp6(SB);U	ai;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	H,92a;B	32(D),G;C-16(H),F;A	F,80(D);C-4(H),F;A	F,88a;A$0,(G)(F*1);A$144,L;B D,(f);A L,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a6;I	D,D;T	a1;X	L,L;U	a5;a1:A	D,76a;B	32(G),F;A	92a,H;W$-4,H;A	H,72a;C	104(D),N;A$32,(F)(N*1);C	8(D),N;AU$2,(F)(N*1);C	100(D),N;C	68(D),Q;A	Q,(F)(N*1);C	4(D),N;A$26254004,(F)(N*1);A	D,N;B	N,104a;A$25988120,(F)(N*1)
A	l0+8(FP),N
W$108,N;B(F)(N*1),N;C	108(D),Q;B	N,(F)(Q*1);C	116(D),L;B	G,D;A$20621,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35873(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),H;A	76a,L;C	140(L),M;A$0,(H)(M*1);A	72a,N;A	N,Q;A(Q)(H*1),K;I	K,K;AG	a3
A	l0+8(FP),K
C	120(K),O;A(O)(H*1),S;I	S,S;AJ	a2;A	D,60a;A	M,84a;B	Q,96a;A	O,80a;A	S,64a;X	G,G;U	aa;a2:C	140(K),N;A(H)(N*1),N;A	N,(H)(M*1);a3:A	88a,M;A(H)(M*1),M;I	M,M;AG	a4;B	F,G;U	a5;a4:B	104a,M;A(H)(M*1),M;W$4,M;q	M,H;E(H),H;B	64(F),M;g	M,H;z	a8;B	56(F),M;w$4,H;B(H)(M*1),D;B	8(H)(M*1),H;B	Ty4(SB),M;g	D,M;T	a7;B(H),G;B	F,D;B	H,F;k$-32;P	G;k$32
B	m+0(FP),G
J	40(G),$0;T	a6;X	L,L;a5:A	92a,F;A	F,80(G);A	L,D
A D,r0+16(FP)
d
a6:X	D,D
A D,r0+16(FP)
d
a7:B	M,L;B	Ty3(SB),G;P	Tsig(SB);a8:P	Tbnd(SB);a9:A	60a,D
B	m+0(FP),F
A	76a,L;A	72a,N;B	96a,Q
A	l0+8(FP),K
A	80a,O;A	64a,S;A	H,G;B	M,H;A	84a,M;aa:I	G,G;AK	ab;X	Y,Y;U	ad;ab:A(H)(O*1),Y;J	Y,G;AG	ac;X	Y,Y;U	ad;ac:C	128(K),Y;A(H)(Y*1),Y;C(Y)(G*4),Y;A	Y,Y;A(H)(Y*1),Y;ad:A	Y,c;A(H)(c*1),c;W$28,c;q	c,H;E(H),H;B	64(F),c;g	c,H;z	ah;B	56(F),c;w$4,H;B(H)(c*1),L;B	8(H)(c*1),H;B	Ty0(SB),c;g	L,c;T	ag;A	G,68a;B(H),G;B	F,D;A	Y,L;B	H,F;k$-32;P	G;k$32
B	m+0(FP),G
J	40(G),$0;T	a6;I	D,D;T	ae;B	32(G),F;B	96a,H;A(H)(F*1),N;I	N,N;AG	ae;A$7,(F)(H*1);ae:A	60a,L;A	72a,M;A	D,F;B	G,D;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn35879(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;A	68a,H;n	H;B	32(D),M;A	64a,N;J	N,H;T	a9;B	96a,H;A(H)(M*1),H;I	H,H;AJ	af;B	D,F;A	76a,L;B	M,H;U	a3;af:B	D,F;A	76a,L
A	l0+8(FP),K
B	M,H;A	84a,M;U	a2;ag:B	L,D;B	c,L;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:U	ai

TEXT ·Fn34929(SB),$0-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);C-2(G),F;R	DL,F;J	F,$34;z	a0;A$-1,F;U	ac;a0:B	32(D),F;J	L,$55295;AM	a1;A	L,H;v$4,L;l$268435454,L;B	·_consts+2136(SB),M;W	M,L;j(L)(F*1),L;A	H,M;l$31,H;C(H)(L*4),L;A	M,N;U	a6;a1:J	L,$65535;AM	a4;J	L,$56320;AB	a2;A$640,D;U	a3;a2:X	D,D;a3:A	L,H;v$4,L;l$268435454,L;C(D)(L*1),M;B	·_consts+2136(SB),N;W	N,M;j(M)(F*1),M;A	H,N;l$31,H;C(H)(M*4),L;U	a6;a4:J	L,$1114111;z	a5;A	L,N;A$4756,L;U	a6;a5:A	L,H;v$10,L;l$4194302,L;B	·_consts+2144(SB),M;W	L,M;j(M)(F*1),M;A	H,N;v$4,H;l$126,H;C(H)(M*2),H;B	·_consts+2136(SB),M;W	M,H;j(H)(F*1),H;A	N,M;l$31,N;C(N)(H*4),L;A	M,N;a6:B	·_consts+2136(SB),H;C(H)(L*2),L;A	L,L;j(L)(F*1),F;J	F,$703;AM	a7;v$6,F;I	F,F;T	ab;a7:C-97(N),F;J	F,$25;AM	a8;C-87(N),F;U	ac;a8:C-65(N),F;J	F,$25;AM	a9;C-55(N),F;U	ac;a9:C-65345(N),F;J	F,$25;AM	aa;C-55(N),F;U	ac;aa:C-65313(N),L;C-23(N),F;J	L,$26;A$-1,L;CMOVLCC	L,F;U	ac;ab:y	F;ac:AC	DL,D;J	G,D;A$-1,G;CMOVLLE	G,D
A D,r0+16(FP)
d

TEXT ·Fn34939(SB),$0-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	8(L),H;A(H)(F*1),M;I	M,M;Z	ae;A	M,N;W$12,L;A(L)(F*1),Q;C	2(M),K;j(F)(N*1),N;I	Q,Q;AK	a8;J	N,$48;AB	a1;I	N,N;T	a0;A	K,L;j(F)(L*1),N;C	4(M),K;a0:C	1(N),L;J	N,$5;AK	bn;U	b5;a1:J	N,$64;AH	a5;AO	N,Q;I	Q,Q;AV	a9;J	N,$16448;AH	a3;J	N,$32704;AH	a2;C	6(M),K;U	a3;a2:C	4(M),K;a3:l$63,N;J	N,$47;AM	a5;I	N,N;T	a4;A	K,L;j(L)(F*1),N;W$2,K;a4:C	1(N),L;J	N,$5;AK	ax;U	af;a5:A	K,M;j(M)(F*1),M;J	G,M;T	a9;C	2(K),G;A	G,(F)(H*1);C-49(N),H;A	H,(F)(L*1);J	N,$48;Z	a6;A$1,D;U	ac;a6:A	G,G;j(F)(G*1),D;J	D,$64;AB	a7;A$1,D;U	ac;a7:v$15,D;X$3,D
A D,r0+16(FP)
d
a8:J	G,N;Z	aa;a9:A$0,(F)(H*1);X	D,D;U	ac;aa:A	K,(F)(H*1);C-1(Q),G;A	G,(F)(L*1);I	Q,Q;Z	ab;A$1,D;U	ac;ab:A	K,G;j(F)(G*1),D;J	D,$64;AB	ad;A$1,D;ac:
A D,r0+16(FP)
d
ad:v$15,D;X$3,D
A D,r0+16(FP)
d
ae:X	D,D
A D,r0+16(FP)
d
af:n	L;U	ah;ag:A	M,K;ah:A	K,M;j(M)(F*1),M;J	G,M;Z	ao;C	2(K),M;j(M)(F*1),M;l$32767,M;J	M,$16384;AB	ai;C	4(K),M;U	ak;ai:J	M,$32767;Z	aj;C	6(K),M;U	ak;aj:C	8(K),M;ak:y	L;J	L,$2;AG	ag;A	M,L;j(L)(F*1),L;J	G,L;T	am;C	2(M),G;A	G,(F)(H*1);C	2(M),G;j(F)(G*1),G;J	G,$64;AB	al;A$1,D;U	an;al:v$15,G;X$3,G;U	av;am:A$0,(F)(H*1);X	D,D;an:A	D,G;U	av;ao:C	2(K),G;A	G,L;q	F,L;AO(L),L;I	L,L;AK	ap;A	G,(F)(H*1);A$2,G;U	av;ap:j	L,G;J	L,$16384;AB	aq;C	4(K),L;U	as;aq:J	L,$32767;Z	ar;C	4(K),M;j(F)(M*1),M;u$16,G;AD	M,G;W$-1073741824,G;C	6(K),L;U	as;ar:C	6(K),M;j(M)(F*1),G;C	4(K),M;j(F)(M*1),M;u$16,M;AD	M,G;C	8(K),L;as:C(L)(G*2),G;A	G,L;j(L)(F*1),L;J	L,$64;AH	at;v$15,L;X$3,L;U	au;at:A$1,L;au:A	G,(F)(H*1);A	L,G;av:A	G,D
A D,r0+16(FP)
d
aw:A	M,K;ax:A	K,M;j(M)(F*1),M;A	L,N;v$1,L;J	G,M;AK	b1;C	2(K),M;j(F)(M*1),M;J	M,$64512;AB	ay;C	4(K),N;U	b0;ay:J	M,$65535;T	az;C	6(K),Q;j(Q)(F*1),M;C	4(K),Q;j(F)(Q*1),Q;u$16,Q;AD	Q,M;C	8(K),N;U	b0;az:C	4(K),Q;j(F)(Q*1),Q;u$16,M;AD	Q,M;W$67108864,M;C	6(K),N;b0:C(N)(M*2),M;U	b4;b1:C	2(K),M;j(F)(M*1),M;t	L,N;J	M,$64512;AB	b2;C	4(K),M;A	N,L;U	b4;b2:J	M,$65535;T	b3;C	8(K),M;A	N,L;U	b4;b3:C	6(K),M;A	N,L;b4:J	L,$5;AG	aw;A	M,K;U	af;b5:n	L;U	b7;b6:A	M,K;b7:A	K,M;j(M)(F*1),M;J	G,M;Z	be;C	2(K),M;j(M)(F*1),M;l$32767,M;J	M,$16384;AB	b8;C	4(K),M;U	ba;b8:J	M,$32767;Z	b9;C	6(K),M;U	ba;b9:C	8(K),M;ba:y	L;J	L,$2;AG	b6;A	M,L;j(L)(F*1),L;J	G,L;T	bc;C	2(M),G;A	G,(F)(H*1);C	2(M),G;j(F)(G*1),G;J	G,$64;AB	bb;A$1,D;U	bd;bb:v$15,G;X$3,G;U	bl;bc:A$0,(F)(H*1);X	D,D;bd:A	D,G;U	bl;be:C	2(K),G;A	G,L;q	F,L;AO(L),L;I	L,L;AK	bf;A	G,(F)(H*1);A$2,G;U	bl;bf:j	L,G;J	L,$16384;AB	bg;C	4(K),L;U	bi;bg:J	L,$32767;Z	bh;C	4(K),M;j(F)(M*1),M;u$16,G;AD	M,G;W$-1073741824,G;C	6(K),L;U	bi;bh:C	6(K),M;j(M)(F*1),G;C	4(K),M;j(F)(M*1),M;u$16,M;AD	M,G;C	8(K),L;bi:C(L)(G*2),G;A	G,L;j(L)(F*1),L;J	L,$64;AH	bj;v$15,L;X$3,L;U	bk;bj:A$1,L;bk:A	G,(F)(H*1);A	L,G;bl:A	G,D
A D,r0+16(FP)
d
bm:A	M,K;bn:A	K,M;j(M)(F*1),M;A	L,N;v$1,L;J	G,M;AK	br;C	2(K),M;j(F)(M*1),M;J	M,$64512;AB	bo;C	4(K),N;U	bq;bo:J	M,$65535;T	bp;C	6(K),Q;j(Q)(F*1),M;C	4(K),Q;j(F)(Q*1),Q;u$16,Q;AD	Q,M;C	8(K),N;U	bq;bp:C	4(K),Q;j(F)(Q*1),Q;u$16,M;AD	Q,M;W$67108864,M;C	6(K),N;bq:C(N)(M*2),M;U	bu;br:C	2(K),M;j(F)(M*1),M;t	L,N;J	M,$64512;AB	bs;C	4(K),M;A	N,L;U	bu;bs:J	M,$65535;T	bt;C	8(K),M;A	N,L;U	bu;bt:C	6(K),M;A	N,L;bu:J	L,$5;AG	bm;A	M,K;U	b5

TEXT ·Fn34952(SB),$0-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;C	12(L),N;j(F)(N*1),N;C	72(L),Q;A(Q)(F*1),Q;C(Q)(G*8),G;A	G,G;A(G)(F*1),G;C	16(L),K;A(K)(F*1),K;AO	N,O;A	O,S;v$5,O;l$2,N;I	S,S;AT	K,O;J	G,O;AB	a1;C	24(L),K;A(F)(K*1),K;I	N,N;Z	a0;C	14(L),K;a0:C(K)(G*2),K;A	K,K;j(K)(F*1),K;U	a2;a1:A$65535,K;a2:C	1(H),S;J	K,S;AI	K,S;AJ	a4;C	24(L),Y;A(F)(Y*1),Y;I	N,N;Z	a3;C	14(L),Y;a3:C(Q)(M*8),L;A	L,L;A(L)(F*1),L;C(L)(H*1),M;C(G)(H*1),N;W$2,H;C(Y)(M*2),M;C	4(M),M;C(Y)(N*2),N;C	4(N),N;U	a6;a4:A	S,D
A D,r0+24(FP)
d
a5:n	H;W$2,M;W$2,N;a6:C(H)(G*1),Q;J	O,Q;z	a7;A	N,Q;j(Q)(F*1),Q;U	a8;a7:A$65535,Q;a8:C(H)(L*1),Y;J	O,Y;z	a9;A	M,Y;j(Y)(F*1),Y;U	aa;a9:A$65535,Y;aa:j	Q,Q;j	Y,Y;J	Y,Q;T	ab;J	H,K;AV	a5;U	a4;ab:C-1(H),S;U	a4

TEXT ·Fn34959(SB),$104-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
A	80(D),G;A	G,60a;W$-64,G;A	G,68a;A	G,80(D);A$32,L;B D,(f);A L,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	af;I	D,D;Z	ad;B	32(G),F
A	l0+8(FP),N
C	72(N),Q;A(Q)(F*1),Q
A	l1+12(FP),K
C(Q)(K*8),Q;A	Q,Q;A(Q)(F*1),Q;C	16(N),K;A(K)(F*1),O;C	12(N),S;AQ(F)(S*1),Y;AO(Y),Y;A	Y,c;v$5,Y;I	c,c;AT	O,Y;J	Q,Y;AB	a1;C	24(N),O;A(O)(F*1),O;AF$1,c;AB	a0;C	14(N),O;a0:C(O)(Q*2),O;A	O,O;j(O)(F*1),O;U	a2;a1:A$65535,O;a2:A	D,72a;n	Q;A	80(G),M;C-16(M),Y;A	Y,80(G);A(K)(F*1),K;j(F)(S*1),S;AO	S,Y;A	Y,c;v$5,Y;I	c,c;AT	K,Y;J	Y,Q;A	Y,K;AI	Q,Y;I	Q,Q;A$0,Q;CMOVLGE	Y,Q;I$17,S;T	a4;t	Q,K;J	O,K;AT	O,K;AF$1,c;AB	a3;W$14,N;U	a5;a3:C	24(N),O;A(O)(F*1),O;I	O,O;Z	a4;A	O,N;U	a5;a4:C	14(N),O;A	O,N;A$-2,K;a5:A	M,76a;C(N)(Q*2),N;C-4(M),Q;C-4(M),O;A	O,84a;A	N,(F)(O*1);B	G,D;A	68a,L;X	G,G;A	Q,M;A	K,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn35510(SB);E 24a,D
B	m+0(FP),D
B	32(D),F;A	84a,N;A(N)(F*1),N;A	76a,Q;C-8(Q),K;A	N,(F)(K*1);A	Q,80(D);A	60a,N;C-60(N),Q;j(Q)(F*1),Q;I$17,Q;Z	a6;X	G,G;U	a8;a6:AF$1,Q;AB	a7;C-58(N),G;U	a8;a7:C-48(N),H;A(H)(F*1),G;a8:
A	l2+16(FP),H
C(G)(H*2),G
A	l4+24(FP),H
I	H,H;Z	a9;C	4(H),M;A(M)(F*1),M;U	aa;a9:X	M,M;aa:A	72a,Q;C	24(Q),K;A	H,(F)(K*1);C	20(Q),H
A	l3+20(FP),K
A	K,(F)(H*1);C	16(Q),H;A$0,(F)(H*1);C	12(Q),H;r$0,(F)(H*1);C	8(Q),H;A$0,(F)(H*1);C	28(Q),H;A	G,(F)(H*1);A	Q,H;A$26224200,(F)(H*1);C(K)(K*8),H;C(K)(H*4),H;C(M)(H*1),O;C	298634171(O),O;C	4(Q),S;A	O,(F)(S*1);W	M,H;I	G,G;T	ab;X	G,G;U	ae;ab:B	F,88a;A	G,64a;A	H,80a;A	S,84a;C-32(K),D;A$32,L;A D,(f);A L,4a;P ·gcasmH25(SB);E 8a,D
A	l3+20(FP),G
I	G,G;AJ	ac;B	88a,F;A	64a,H;A	H,L;X	M,M;U	ah;ac:
B	m+0(FP),D
B	88a,F;A	80a,H;A	84a,S;X	G,G;U	ae;ad:A	60a,F;A	F,80(G)
A D,r0+32(FP)
d
ae:C(H)(H*8),M;C(H)(M*4),H;C(G)(H*1),G;C-1835437561(G),G;A	G,(F)(S*1);A	68a,L;B D,(f);A L,8a;P ·gcasmFwdFn35521(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;Z	ag;af:X	D,D
A D,r0+32(FP)
d
ag:A	72a,D;U	ad;ah:A	H,N;j(N)(F*1),N;C(M)(M*8),Q;C(M)(Q*4),M;W	N,M;C(H)(D*2),H;C	2(H),H;C(L)(G*2),N;J	N,H;AM	ah
B	m+0(FP),D
A	80a,H;A	84a,S;A	M,G;U	ae

TEXT ·Fn35028(SB),$128-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	G,K;A(K)(F*1),O;I	O,O;AJ	a0;X	L,L;U	ai;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
B	K,104a;C	16(L),K;A(K)(F*1),K;C	20(L),O;A(O)(F*1),M;A	K,L;A$22708,H;X	N,N;A	G,Q;A$26227656,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn35224(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	ag;B	32(F),H;B	104a,M;A(M)(H*1),N;I	N,N;AJ	a1;X	L,L;U	ai;a1:A	D,84a;I	D,D;T	a2;X	G,G;U	a4;a2:C	4(D),N;A(N)(H*1),L;I	L,L;T	a3;X	G,G;U	a4;a3:A	L,80a;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn35210(SB);E 16a,D
B	m+0(FP),G
B	32(G),H;A	80a,F;W	D,F;A	84a,D;B	104a,M;A	F,G
B	m+0(FP),F
a4:A(H)(M*1),N;I	N,N;AG	af;C	69(G),N;q	H,N;AC(N),N;A	N,Q;l$65534,N;J	N,$33;z	a5;A$13,G;U	aa;a5:A	Q,N;A	G,L;B	N,G;A$1,K;w	G,K;AZ$515,K;Z	a6;A$13,G;U	aa;a6:B	·_consts+2152(SB),G;C(G)(Q*4),G;A	G,G;A(H)(G*1),G;C	17(G),N;R(H)(N*1),N;I	N,N;T	a7;A$13,G;U	aa;a7:C	4(G),N;A(H)(N*1),N;J	N,$1;Z	a8;A$13,G;U	aa;a8:A	L,N;A(N)(H*1),Q;J	Q,$100;Z	a9;A$13,G;U	aa;a9:A	G,76a;B	N,96a;A	L,92a;B	F,D;A$228,L;B D,(f);A L,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ag;B	32(G),F;I	D,D;T	ab;A	84a,D;B	104a,M;A$7,G;B	F,H
B	m+0(FP),F
aa:A	G,(H)(M*1);U	af;ab:A	D,88a;B	F,112a;A	D,L;A$228,M;B	G,D;A	76a,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	88a,L;C	16(L),F;B	112a,H;r$0,(H)(F*1);C	12(L),F;A	92a,N;A	N,(H)(F*1);C	8(L),F;A	84a,Q;A	Q,(H)(F*1);C	20(L),F;A(F)(H*1),F;W$4,F;A(F)(H*1),F;I	F,F;Z	ad
B	m+0(FP),D
B	64(D),K;E	F,O;B	96a,S;A(S)(H*1),S;g	K,O;z	ak;B	56(D),K;w$4,O;B(K)(O*1),Y;B	8(K)(O*1),F;B	Ty2(SB),K;g	Y,K;T	aj;B(F),Q;C(N)(S*1),M
A	l0+8(FP),G
A	l1+12(FP),H
k$-40;P	Q;k$40
B	m+0(FP),D
J	40(D),$0;T	ag;B	32(D),G;B	104a,F;A(F)(G*1),G;I	G,G;AG	ac;A	88a,L;U	ai;ac:A	88a,L;B D,(f);A L,8a;P ·gcasmFwdFn34280(SB)
B	m+0(FP),D
J	40(D),$0;T	ag;B	32(D),F;X	L,L;U	ae;ad:
B	m+0(FP),D
B	H,F;ae:B	104a,G;A(F)(G*1),G;I	G,G;AJ	ai;A	84a,D
B	m+0(FP),F
af:A	D,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn35230(SB)
B	m+0(FP),G
J	40(G),$0;Z	ah;ag:X	D,D
A D,r0+16(FP)
d
ah:X	L,L;ai:A	L,D
A D,r0+16(FP)
d
aj:B	Y,D;B	K,L;B	Ty3(SB),G;P	Tsig(SB);ak:P	Tbnd(SB);AR	D,D

TEXT ·Fn35178(SB),$56-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	8(G),H;R(H)(F*1),H;I	H,H;T	a5
B	D,m+0(FP)
A	L,l0+8(FP)
A	M,l2+16(FP)
W$24,G;A(F)(G*1),G;A	G,44a;A$84,L;B D,(f);A L,8a;P ·gcasmFwdFn34278(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a6;B	32(G),G
A	l0+8(FP),F
C	8(F),L;A	D,(G)(L*1);I	D,D;Z	a3;A	44a,L;I	L,L;Z	a1;A	L,H;R(H)(G*1),H;J	H,$106;T	a1;C	1(L),H;R(H)(G*1),H;J	H,$97;T	a1;W$2,L;R(L)(G*1),L;I	L,L;T	a0;A$1,L;B$433760635709555203,H;U	a2;a0:J	L,$95;T	a1;A$1,L;B$433760635709555203,H;U	a2;a1:X	L,L;B$73751958669950983,H;a2:C	74(D),M;r	BL,(G)(M*1);C	65(D),L;A$0,(G)(L*1);C	64(D),L;r$1,(G)(L*1);C	36(F),L;r$0,(G)(L*1);C	72(D),L;AU$1,(G)(L*1);C	76(D),L;B	H,(G)(L*1);C	75(D),L;r$0,(G)(L*1);B	·_consts+2160(SB),L;B(L)(G*1),L;A	D,H;B	L,(G)(H*1);B	·_consts+2168(SB),H;B(H)(G*1),H;C	8(D),M;B	H,(G)(M*1);B	·_consts+2176(SB),M;B(M)(G*1),M;C	16(D),N;B	M,(G)(N*1);B	·_consts+2184(SB),N;B(N)(G*1),N;C	24(D),Q;B	N,(G)(Q*1);C	32(D),Q;B	L,(G)(Q*1);C	40(D),L;B	H,(G)(L*1);C	48(D),L;B	M,(G)(L*1);W$56,D;B	N,(G)(D*1);C	56(F),D;A$0,(G)(D*1);U	a4;a3:
A	l2+16(FP),D
A	D,D;A$7,(G)(D*1);a4:C	61(F),D;r$-1,(G)(D*1);C	108(F),D;AU$-3,(G)(D*1);a5:
d
a6:
d

TEXT ·Fn35338(SB),$64-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);I	G,G;AV	a0;B	32(D),F;U	a1;a0:B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),L
A	D,G
B	m+0(FP),D
a1:I	G,G;AJ	a2;A	G,40a;A	L,H;X	M,M;U	a5;a2:X	D,D;a3:
A D,r0+16(FP)
d
a4:C	1(M),L;X	M,M;a5:A	L,N;R(F)(N*1),N;J	N,$45;T	a7;I	M,M;Z	ad;A	L,N;t	M,L;I	L,L;AK	a6;A	N,52a;A	M,44a;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	40a,G
A	l0+8(FP),H
A	44a,M;A	52a,N;A	D,L
B	m+0(FP),D
a6:C-2(L),Q;J	Q,$6;z	aa;U	ac;a7:I	M,M;T	a8;A	L,M;a8:A	L,N;t	H,L;C	1(L),Q;J	G,Q;AJ	ae;C	1(N),L;U	a5;a9:y	L;n	M;aa:A	M,Q;AQ(F)(Q*1),K;AC(K),K;l$223,K;W$-65,K;R	R10B,K;J	K,$26;AH	ab;R(F)(Q*1),Q;W$-48,Q;R	R9B,Q;J	Q,$9;AM	al;ab:J	L,$1;T	a9;A	N,M;t	H,N;n	N;J	G,N;AG	a4;U	ak;ac:X	D,D
A D,r0+16(FP)
d
ad:X	D,D
A D,r0+16(FP)
d
ae:t	M,N;C	1(N),G;I	G,G;AK	af;A	M,48a;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	48a,M;A	D,G;af:C-2(G),L;J	L,$6;z	ah;X	D,D
A D,r0+16(FP)
d
ag:y	G;n	M;ah:A	M,L;AQ(F)(L*1),H;AC(H),H;l$223,H;W$-65,H;R	SIB,H;J	H,$26;AH	ai;R(F)(L*1),L;W$-48,L;R	BL,L;J	L,$9;AM	aj;ai:J	G,$1;T	ag;A$1,D;U	a3;aj:X	D,D
A D,r0+16(FP)
d
ak:X	D,D;U	a3;al:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn35339(SB),$64-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);I	G,G;AV	a0;B	32(D),F;U	a1;a0:B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),L
A	D,G
B	m+0(FP),D
a1:I	G,G;AJ	a2;A	G,40a;A	L,H;X	M,M;U	a5;a2:X	D,D;a3:
A D,r0+16(FP)
d
a4:C	1(M),L;X	M,M;a5:A	L,N;R(F)(N*1),N;J	N,$45;T	a7;I	M,M;Z	ad;A	L,N;t	M,L;I	L,L;AK	a6;A	N,52a;A	M,44a;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	40a,G
A	l0+8(FP),H
A	44a,M;A	52a,N;A	D,L
B	m+0(FP),D
a6:C-1(L),Q;J	Q,$7;z	aa;U	ac;a7:I	M,M;T	a8;A	L,M;a8:A	L,N;t	H,L;C	1(L),Q;J	G,Q;AJ	ae;C	1(N),L;U	a5;a9:y	L;n	M;aa:A	M,Q;AQ(F)(Q*1),K;AC(K),K;l$223,K;W$-65,K;R	R10B,K;J	K,$26;AH	ab;R(F)(Q*1),Q;W$-48,Q;R	R9B,Q;J	Q,$9;AM	al;ab:J	L,$1;T	a9;A	N,M;t	H,N;n	N;J	G,N;AG	a4;U	ak;ac:X	D,D
A D,r0+16(FP)
d
ad:X	D,D
A D,r0+16(FP)
d
ae:t	M,N;C	1(N),G;I	G,G;AK	af;A	M,48a;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	48a,M;A	D,G;af:C-1(G),L;J	L,$7;z	ah;X	D,D
A D,r0+16(FP)
d
ag:y	G;n	M;ah:A	M,L;AQ(F)(L*1),H;AC(H),H;l$223,H;W$-65,H;R	SIB,H;J	H,$26;AH	ai;R(F)(L*1),L;W$-48,L;R	BL,L;J	L,$9;AM	aj;ai:J	G,$1;T	ag;A$1,D;U	a3;aj:X	D,D
A D,r0+16(FP)
d
ak:X	D,D;U	a3;al:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn35340(SB),$64-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);I	G,G;AV	a0;B	32(D),F;U	a1;a0:B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),L
A	D,G
B	m+0(FP),D
a1:I	G,G;AJ	a2;A	G,40a;A	L,H;X	M,M;U	a5;a2:X	D,D;a3:
A D,r0+16(FP)
d
a4:C	1(M),L;X	M,M;a5:A	L,N;R(F)(N*1),N;J	N,$45;T	a7;I	M,M;Z	ad;A	L,N;t	M,L;I	L,L;AK	a6;A	N,52a;A	M,44a;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	40a,G
A	l0+8(FP),H
A	44a,M;A	52a,N;A	D,L
B	m+0(FP),D
a6:C-3(L),Q;J	Q,$5;z	aa;U	ac;a7:I	M,M;T	a8;A	L,M;a8:A	L,N;t	H,L;C	1(L),Q;J	G,Q;AJ	ae;C	1(N),L;U	a5;a9:y	L;n	M;aa:A	M,Q;AQ(F)(Q*1),K;AC(K),K;l$223,K;W$-65,K;R	R10B,K;J	K,$26;AH	ab;R(F)(Q*1),Q;W$-48,Q;R	R9B,Q;J	Q,$9;AM	al;ab:J	L,$1;T	a9;A	N,M;t	H,N;n	N;J	G,N;AG	a4;U	ak;ac:X	D,D
A D,r0+16(FP)
d
ad:X	D,D
A D,r0+16(FP)
d
ae:t	M,N;C	1(N),G;I	G,G;AK	af;A	M,48a;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	48a,M;A	D,G;af:C-3(G),L;J	L,$5;z	ah;X	D,D
A D,r0+16(FP)
d
ag:y	G;n	M;ah:A	M,L;AQ(F)(L*1),H;AC(H),H;l$223,H;W$-65,H;R	SIB,H;J	H,$26;AH	ai;R(F)(L*1),L;W$-48,L;R	BL,L;J	L,$9;AM	aj;ai:J	G,$1;T	ag;A$1,D;U	a3;aj:X	D,D
A D,r0+16(FP)
d
ak:X	D,D;U	a3;al:X	D,D
A D,r0+16(FP)
d

TEXT ·Fn35670(SB),$0-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);I	M,M;Z	a4;B	32(D),F;A	M,H;A(F)(H*1),M;I	M,M;AG	a3;I	L,L;Z	a2;I	G,G;Z	a1;J	G,$1;Z	a0;A$1,(F)(H*1);U	a3;a0:C	12(L),G;A(G)(F*1),G;A(G)(F*1),D
A D,r0+24(FP)
d
a1:C	4(L),G;A(G)(F*1),G;A(G)(F*1),D
A D,r0+24(FP)
d
a2:A$1,(F)(H*1);X	D,D
A D,r0+24(FP)
d
a3:X	D,D
A D,r0+24(FP)
d
a4:X	D,D
A D,r0+24(FP)
d

TEXT ·Fn35825(SB),$80-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),N;A	96(D),Q;A	N,K;t	Q,N;J	N,$65536;AK	a0;P Hp6(SB);U	ag;a0:B	32(D),N;C-32(K),Q;A	Q,80(D);A	H,Q;A(Q)(N*1),K;I	K,K;AJ	a1;X	G,G;U	aa;a1:I	M,M;Z	a2;A$16,(N)(Q*1);B	D,G;X	D,D;U	ab;a2:C	60(G),M;A(M)(N*1),M;A	M,K;A(K)(N*1),K;W$32,K;q	K,N;E(N),N;B	64(D),K;g	K,N;z	af;B	56(D),K;w$4,N;B(N)(K*1),O;B	8(N)(K*1),F;B	Ty0(SB),N;g	O,N;T	ae
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	H,l3+20(FP)
B	Q,64a;B(F),G;A	M,L;k$-32;P	G;k$32
B	m+0(FP),G
J	40(G),$0;T	a8;B	32(G),F;B	64a,H;A(H)(F*1),N;I	N,N;AJ	a3;B	G,D;X	G,G;U	aa;a3:C	12(D),N;A(N)(F*1),N;I	N,N;AJ	a4;A$16,(F)(H*1);X	D,D;U	ab;a4:A	D,56a;B	G,D
A	l0+8(FP),L
A$64,G
A	l3+20(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn35800(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),H;B	64a,M;A(M)(H*1),M;I	M,M;AJ	a5;A	D,G;B	F,D;U	aa;a5:A	D,60a;C	28(D),M;A$1,(H)(M*1);C	40(D),M;B$1,(H)(M*1);C	60(D),M;A	56a,N;A	N,(H)(M*1);C	52(D),M;A$26275256,(H)(M*1);C	8(D),M;A$0,(H)(M*1);C	88(D),M;B$-1,(H)(M*1);C	32(D),M;B$-1,(H)(M*1);C	16(D),M;B$0,(H)(M*1);C	16(N),M;q	H,M;E(M),M;C	80(D),Q;B	M,(H)(Q*1);C	56(D),M;A(M)(H*1),M;C	64(D),Q;A	M,(H)(Q*1);C	48(D),Q;A	M,(H)(Q*1);C	68(D),Q;W$32,M;A	M,(H)(Q*1)
A	l1+12(FP),L
C	40(L),M;A(M)(H*1),M;C	28(L),Q;A(Q)(H*1),Q;J	Q,M;AV	a6;C	32(L),Q;E	M,M;q(H)(Q*1),M;U	a7;a6:C	52(L),M;A(M)(H*1),M;W$40,M;q	M,H;E(H),H;B	64(F),M;g	M,H;z	ad;B	56(F),M;w$4,H;B(H)(M*1),Q;B	8(H)(M*1),H;B	Ty12(SB),M;g	Q,M;T	ac;B(H),G;B	F,D;B	H,F;k$-32;P	G;k$32
B	m+0(FP),G
J	40(G),$0;T	a8;B	G,F;B	D,M;A	60a,D;a7:A	D,L;B	M,G;B	F,D;B D,(f);A L,8a;B G,16a;P ·gcasmFwdFn35793(SB)
B	m+0(FP),F
J	40(F),$0;Z	a9;a8:X	D,D
A D,r0+24(FP)
d
a9:B	32(F),G;A	60a,D;C	72(D),L;A	56a,H;A	H,(G)(L*1);B	F,D;A	60a,G;aa:A	G,F;B	D,G;A	F,D;ab:W$32,80(G)
A D,r0+24(FP)
d
ac:B	Q,D;B	M,L;B	Ty3(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	O,D;B	N,L;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:AR	D,D;U	ag

TEXT ·Fn35900(SB),$72-24
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
AS	AL,(D);I	M,M;AV	a7;B	32(D),F;C	4(L),N;A(N)(F*1),Q;J	M,Q;AG	a7;C	8(L),K;A(K)(F*1),O;J	O,Q;AG	a1;A	H,H;A(F)(H*1),S;I	S,S;AG	a7;C	12(L),S;A(S)(F*1),S;I	S,S;AJ	a0;J	S,Q;AJ	a6;a0:J	O,$1073741824;AK	a5;W	O,O;n	Q;J	Q,O;AT	O,Q;J	S,Q;A	S,O;AI	Q,S;I	O,O;AI	S,Q;J	Q,$536870912;AK	a4
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	N,52a;A	K,48a;B	H,56a;A	Q,40a;C	16(L),H;A	H,44a;A(H)(F*1),L;A	Q,G;u$2,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn34279(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a3;B	32(F),G;I	D,D;Z	a2;A	48a,L;A	40a,H;A	H,(G)(L*1);A	44a,L;A	D,(G)(L*1);A	52a,D;A(D)(G*1),Q
A	l0+8(FP),L
A	l2+16(FP),M
A	D,N;B	G,F
A	l1+12(FP),G
a1:C	16(L),D;A(F)(D*1),D;J	M,Q;AK	a8;C(D)(Q*4),L;C-4(L),L;U	aa;a2:B	56a,D;A$7,(G)(D*1)
d
a3:
d
a4:A$1,(F)(H*1)
d
a5:A$1,(F)(H*1)
d
a6:A$15,(F)(H*1)
d
a7:
d
a8:C(D)(M*4),D;A	D,D;A	G,(F)(D*1);n(F)(N*1);U	a7;a9:W$-4,L;A	H,Q;aa:A	L,H;A(F)(H*1),H;C	4(L),K;A	K,K;A	H,(F)(K*1);C-1(Q),H;J	M,H;AH	a9;U	a8

TEXT ·Fn35908(SB),$72-32
V
B m+0(FP),D
E l0+8(FP),L
B l1+16(FP),G
E l2+24(FP),M
E l3+28(FP),H
AS	AL,(D);I	M,M;AV	a7;B	32(D),F;C	4(L),N;A(N)(F*1),Q;J	M,Q;AG	a7;C	8(L),K;A(K)(F*1),O;J	O,Q;AG	a1;A	H,H;A(F)(H*1),S;I	S,S;AG	a7;C	12(L),S;A(S)(F*1),S;I	S,S;AJ	a0;J	S,Q;AJ	a6;a0:J	O,$1073741824;AK	a5;W	O,O;n	Q;J	Q,O;AT	O,Q;J	S,Q;A	S,O;AI	Q,S;I	O,O;AI	S,Q;J	Q,$268435456;AK	a4
B	D,m+0(FP)
A	L,l0+8(FP)
B	G,l1+16(FP)
A	M,l2+24(FP)
A	N,52a;A	K,48a;B	H,56a;A	Q,40a;C	16(L),H;A	H,44a;A(H)(F*1),L;A	Q,G;u$3,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn34279(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a3;B	32(F),G;I	D,D;Z	a2;A	48a,L;A	40a,H;A	H,(G)(L*1);A	44a,L;A	D,(G)(L*1);A	52a,D;A(D)(G*1),Q
A	l0+8(FP),L
A	l2+24(FP),M
A	D,N;B	G,F
B	l1+16(FP),G
a1:C	16(L),D;A(F)(D*1),D;J	M,Q;AK	a8;C(D)(Q*8),L;C-8(L),L;A	Q,H;U	aa;a2:B	56a,D;A$7,(G)(D*1)
d
a3:
d
a4:A$1,(F)(H*1)
d
a5:A$1,(F)(H*1)
d
a6:A$15,(F)(H*1)
d
a7:
d
a8:C	1(Q),L;A	L,(F)(N*1);C(D)(M*8),D;A	D,D;B	G,(F)(D*1);U	a7;a9:W$-8,L;aa:A	L,K;B(F)(K*1),K;C	8(L),O;A	O,O;B	K,(F)(O*1);y	Q;J	M,Q;AH	a9;A	H,Q;U	a8

TEXT ·Fn35989(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
AS	AL,(D);I	L,L;Z	aa
B	D,m+0(FP)
A	L,l0+8(FP)
A$40,L;X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn36085(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a9;I	D,D;Z	aa;A	D,44a;B	32(F),G
A	l0+8(FP),H
A	H,M;B(M)(G*1),M;A	D,N;B	M,(G)(N*1);C	24(H),M;B(M)(G*1),M;C	24(D),Q;B	M,(G)(Q*1);C	8(H),M;B(M)(G*1),Q;C	8(D),K;A	K,68a;B	Q,(G)(K*1);C	32(H),Q;A	Q,64a;B(Q)(G*1),O;C	16(D),S;A	S,60a;C	28(D),Y;A	Y,56a;C	32(D),c;A	c,52a;B	O,(G)(c*1);B$0,(G)(N*1);A$0,(G)(Y*1);A$0,(G)(K*1);A$0,(G)(c*1);B$0,(G)(S*1);C	4(H),N;A(N)(G*1),L;I	L,L;Z	a0;A	M,48a;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn36095(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a9;B	32(G),F;A	44a,L;C	4(L),H;A	D,(F)(H*1);I	D,D;Z	a8;A	L,D
A	l0+8(FP),H
A	48a,M;A	64a,Q;A	68a,K;A	60a,S;A	56a,Y;A	52a,c;B	F,G
B	m+0(FP),F
a0:A(G)(M*1),L;I	L,L;Z	a2;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn36095(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a9;B	32(G),F;A	68a,H;A	D,(F)(H*1);I	D,D;T	a1;A	44a,L;U	a8;a1:A	44a,D
A	l0+8(FP),H
A	64a,Q;A	60a,S;A	56a,Y;A	52a,c;B	F,G
B	m+0(FP),F
a2:C	16(H),M;A(G)(M*1),L;I	L,L;Z	a4;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn36095(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a9;B	32(G),F;A	60a,H;A	D,(F)(H*1);I	D,D;T	a3;A	44a,L;U	a8;a3:A	44a,D
A	l0+8(FP),H
A	64a,Q;A	56a,Y;A	52a,c;B	F,G
B	m+0(FP),F
a4:C	28(H),M;A(G)(M*1),L;I	L,L;Z	a6;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn36095(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a9;B	32(G),F;A	56a,H;A	D,(F)(H*1);I	D,D;T	a5;A	44a,L;U	a8;a5:A	44a,D
A	l0+8(FP),H
A	64a,Q;A	52a,c;B	F,G
B	m+0(FP),F
a6:W$20,H;A(G)(H*1),L;I	L,L;Z	a7;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn36003(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a9;B	32(G),F;A	44a,L;C	20(L),H;A	D,(F)(H*1);I	D,D;Z	a8;A	L,D;A	64a,Q;A	52a,c;B	F,G
B	m+0(FP),F
a7:A(G)(Q*1),L;I	L,L;Z	ac;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn36003(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a9;B	32(G),F;A	52a,H;A	D,(F)(H*1);I	D,D;T	ab;A	44a,L;a8:B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn35987(SB)
B	m+0(FP),G
J	40(G),$0;Z	aa;a9:X	D,D
A D,r0+16(FP)
d
aa:X	D,D
A D,r0+16(FP)
d
ab:A	44a,D
A D,r0+16(FP)
d
ac:
A D,r0+16(FP)
d

TEXT ·Fn36440(SB),$104-52
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B l4+24(FP),N
B l5+32(FP),Q
E l6+40(FP),K
E l7+44(FP),O
B	32(D),G;A	80(D),F;A	F,72a;C-80(F),H;A	H,68a;A	H,80(D);C-8(F),H;A	H,80a;B$0,(G)(H*1);C-16(F),H;A	H,76a;B$0,(G)(H*1);C-24(F),H;A	H,92a;B$0,(G)(H*1);C-32(F),H;B$0,(G)(H*1);C-40(F),H;A	H,88a;B$0,(G)(H*1);C-48(F),H;B$0,(G)(H*1);W$-48,F;A	F,60a;C	28(L),H;n(G)(H*1);A	F,F;r$-128,(G)(F*1);j(G)(H*1),L;B D,(f);A L,8a;P ·gcasmFwdFn2321(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	72a,H;C-36(H),M;A	D,(F)(M*1);C-47(H),M
A	l0+8(FP),L
C	128(L),N
A	l1+12(FP),Q
J	Q,$6;A$22,K;A	Q,O;Ad	K,Q;J	Q,$5;A$21,K;Ad	K,Q
A	l7+44(FP),K
I	K,K;AE	O,Q;r	R9B,(F)(M*1);A(N)(F*1),M;W$544,M;A(M)(F*1),M;I	M,M;T	a0;X	Q,Q;U	a1;a0:C	4(M),Q;A(Q)(F*1),Q;a1:C-44(H),K;AU$20,(F)(K*1)
A	l3+20(FP),O
W	O,Q;j	Q,Q;A	Q,S;u$8,Q;v$8,S;AD	S,Q;C-46(H),S;AU	Q,(F)(S*1);A(N)(F*1),Q;W$544,Q;A(Q)(F*1),Q;I	Q,Q;T	a2;X	Q,Q;U	a3;a2:W$4,Q;A(Q)(F*1),Q;a3:A	N,84a;R(F)(K*1),K;W	O,Q;W	K,Q;A	Q,64a
B	l4+24(FP),K
B	K,S;w$56,K;B	S,Y;l$65280,S;w$40,S;Am	S,K;B	Y,S;l$16711680,Y;w$24,Y;A$4278190080,c;ANDQ	S,c;w$8,c;Am	Y,c;Am	K,c;B	S,K;AW$8,S;A$4278190080,Y;ANDQ	Y,S;B	K,D;AW$24,K;l$16711680,K;Am	K,S;B	D,K;AW$40,D;l$65280,D;AW$56,K;Am	D,K;Am	S,K;Am	c,K
B	l5+32(FP),S
B	S,c;w$56,S;B	c,D;l$65280,c;w$40,c;Am	c,S;B	D,c;l$16711680,D;w$24,D;ANDQ	c,Y;w$8,Y;Am	D,Y;Am	S,Y;B	c,S;AW$8,c;A	O,D;A$4278190080,O;ANDQ	O,c;B	S,O;AW$24,S;l$16711680,S;Am	S,c;B	O,S;AW$40,O;l$65280,O;AW$56,S;Am	O,S;Am	c,S;Am	Y,S;C-68(H),O;A	68a,Y;A	Y,c;C-72(H),M;C-64(H),G;ROLL$16,Q;A	64a,Y;X	Y,Q;l$-16711936,Q;v$8,Q;ROLL$24,Y;X	Q,Y
A	l6+40(FP),Q
ROLL$16,Q
A	l6+40(FP),N
X	N,Q;l$-16711936,Q;v$8,Q;ROLL$24,N;X	Q,N;A	88a,Q;A	Y,(F)(Q*1);A	92a,Q;B	K,(F)(Q*1);A	76a,Q;B	S,(F)(Q*1);A	80a,Q;A	N,(F)(Q*1);A$44,(F)(O*1);B$0,(F)(c*1);A	60a,N;A	N,(F)(M*1);A	84a,N;A(N)(F*1),Q;W$544,Q;A(Q)(F*1),Q;C	8(Q),K;I	Q,Q;A$0,Q;AE	K,Q;A	Q,(F)(G*1);A(N)(F*1),N;W$544,N;A(N)(F*1),N;I	N,N;T	a4;X	N,N;U	a5;a4:W$4,N;A(N)(F*1),N;a5:C-52(H),Q;A	D,(F)(Q*1);C-56(H),Q
A	l2+16(FP),K
A	K,(F)(Q*1);C-60(H),Q;A	N,(F)(Q*1)
B	m+0(FP),D
A	68a,G;A$4,M;A$1,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn36455(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;Z	a6;X	D,D
A D,r0+48(FP)
d
a6:A	72a,G;A	G,80(F)
A D,r0+48(FP)
d

TEXT ·Fn36762(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),M;A	96(D),H;A	M,N;t	H,N;J	N,$65536;AK	a0;P Hp6(SB);U	ai;a0:B	32(D),H;C-32(M),N;A	N,80(D);C-16(M),N;B$0,(H)(N*1);C-8(M),Q;B$0,(H)(Q*1);C	196(L),K;A(K)(H*1),K;C-24(M),O;A	K,(H)(O*1);C	208(L),K;A(K)(H*1),K;C-20(M),S;A	K,(H)(S*1);B	·_consts+2192(SB),K;q	K,H;E(H),H;B	64(D),K;g	K,H;z	ah;B	56(D),K;w$4,H;B(H)(K*1),S;B	8(H)(K*1),F;B	Ty10(SB),H;g	S,H;T	ag
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,56a;A	N,84a;A	Q,80a;A	O,76a;B(F),H;W$-24,M;A	M,72a;A	L,G;A$1,L;k$-24;P	H;k$24
B	m+0(FP),H
J	40(H),$0;T	a9;I	D,D;AJ	a6;B	32(H),G;A	80a,F;A(F)(G*1),L;I	L,L;Z	a4;A	L,64a;B	H,D;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	D,52a;C	1(D),L;A	L,60a
B	m+0(FP),D
B D,(f);A L,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;Z	a1;A	52a,H;J	H,$-1;Z	a1;A	D,68a;B	F,88a;A	D,L;A	60a,M;B	G,D;A	64a,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	68a,D
B	m+0(FP),G
B	88a,F;a1:
A	l0+8(FP),L
C	212(L),H;A	D,(F)(H*1);I	D,D;T	a2;A$8402340,F;U	a7;a2:A	56a,H;C-12(H),M;A(M)(F*1),M;I	M,M;T	a3;A$1,D;U	ab;a3:B	64(G),N;E	M,M;g	N,M;z	af;B	56(G),N;w$4,M;B(M)(N*1),D;B	8(M)(N*1),F;B	Ty5(SB),M;g	D,M;T	ae;B(F),H;B	G,D;A	72a,G;k$-24;P	H;k$24
B	m+0(FP),H
J	40(H),$0;T	a9;B	H,G;A	56a,H;A$1,D;U	ab;a4:B	H,D;A$24,L;B D,(f);A L,8a;P ·gcasmFwdFn38022(SB);E 16a,D;I	D,D;T	a5
B	m+0(FP),G
A	l0+8(FP),L
A$8402340,F;U	a7;a5:
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),L
C	668(L),H;A$23382,(F)(H*1);W$664,L;A$23383,(F)(L*1);A	80a,L;B(L)(F*1),L;C	16(D),H;B	L,(F)(H*1);A	84a,L;B(L)(F*1),L;C	8(D),H;B	L,(F)(H*1);A	76a,L;B(L)(F*1),L;A	D,H;B	L,(F)(H*1)
A	l1+12(FP),L
W$8,L;A	D,(F)(L*1);A	56a,H;A$1,D;U	ab;a6:A$9530121,F;A$9058341,N;AE	N,F;B	H,G
A	l0+8(FP),L
a7:B	G,D;A	F,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn36713(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;B	32(D),H;A	56a,M;C-12(M),N;A(N)(H*1),H;I	H,H;T	a8;B	D,G;A	M,H;X	D,D;U	ab;a8:B	64(D),N;E	H,H;g	N,H;z	ad;B	56(D),N;w$4,H;B(H)(N*1),Q;B	8(H)(N*1),F;B	Ty5(SB),L;g	Q,L;T	ac;B(F),H
A	l0+8(FP),L
A	72a,G;k$-24;P	H;k$24
B	m+0(FP),H
J	40(H),$0;Z	aa;a9:X	D,D
A D,r0+16(FP)
d
aa:B	H,G;A	56a,H;X	D,D;ab:A	H,80(G)
A D,r0+16(FP)
d
ac:B	Q,D;B	Ty3(SB),G;P	Tsig(SB);ad:P	Tbnd(SB);ae:B	M,L;B	Ty3(SB),G;P	Tsig(SB);af:P	Tbnd(SB);ag:B	S,D;B	H,L;B	Ty3(SB),G;P	Tsig(SB);ah:P	Tbnd(SB);ai:AR	D,D;U	ai

TEXT ·Fn36819(SB),$0-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;I	M,M;AJ	a0;X	D,D;U	a2;a0:A	G,G;A$0,(F)(G*1);X	D,D
A D,r0+24(FP)
d
a1:A	M,D;A	H,M;a2:A	L,H;R(F)(H*1),H;I	H,H;Z	a8;AC	SIB,N;I	N,N;AK	a5;A	H,N;l$224,H;J	H,$192;T	a3;J	M,$1;Z	a8;C	1(L),Q;R(F)(Q*1),H;u$6,N;l$1984,N;l$63,H;AD	N,H;W$2,L;A$-2,N;U	a7;a3:A	N,H;l$240,N;J	N,$224;T	a4;J	M,$3;AH	a8;C	2(L),N;R(F)(N*1),N;C	1(L),Q;R(F)(Q*1),Q;l$63,N;u$12,H;l$61440,H;l$63,Q;u$6,Q;AD	Q,H;AD	N,H;W$3,L;A$-3,N;U	a7;a4:A	H,N;l$248,H;J	H,$240;Z	a6;A	N,H;a5:n	L;A$-1,N;U	a7;a6:J	M,$4;AH	a8;C	3(L),Q;R(Q)(F*1),H;C	1(L),Q;R(F)(Q*1),Q;C	2(L),K;R(F)(K*1),K;l$63,H;u$18,N;l$1835008,N;l$63,Q;u$12,Q;AD	Q,N;l$63,K;u$6,K;AD	K,N;AD	N,H;W$4,L;A$-4,N;a7:A	G,Q;A	H,(F)(Q*1);C(M)(N*1),H;C	1(D),M;W$4,G;I	H,H;AG	a1;A	M,D;a8:A	G,G;A$0,(F)(G*1)
A D,r0+24(FP)
d

TEXT ·Fn36937(SB),$0-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),D;A	G,F;X	H,H;U	a1;a0:W$4,H;W$3,G;a1:C(L)(H*1),M;A	G,N;R(N)(D*1),N;C	1(G),Q;A	M,M;C	2(G),K;A	K,K;A	Q,Q;R(Q)(D*1),O;u$8,O;l$3840,O;AD	O,N;AU	N,(D)(M*1);R(K)(D*1),M;R(Q)(D*1),N;u$4,M;v$4,N;AD	M,N;C(L)(H*1),M;C	2(M),M;A	M,M;AU	N,(D)(M*1);J	H,$508;T	a0;C	514(L),G;X	H,H;U	a3;a2:W$3,H;W$4,G;a3:C(F)(H*1),M;C	385(M),M;C(F)(H*1),N;C	384(N),N;A	N,N;R(N)(D*1),N;C-2(G),Q;A	Q,Q;C(F)(H*1),K;C	386(K),K;A	K,K;A	M,M;R(M)(D*1),O;u$8,O;l$3840,O;AD	O,N;AU	N,(D)(Q*1);R(K)(D*1),N;R(M)(D*1),M;u$4,N;v$4,M;AD	N,M;A	G,N;AU	M,(D)(N*1);J	H,$381;T	a2;C	1026(L),G;X	L,L;U	a5;a4:W$3,L;W$4,G;a5:C(F)(L*1),H;C	769(H),H;C(F)(L*1),M;C	768(M),M;A	M,M;R(M)(D*1),M;C-2(G),N;A	N,N;C(F)(L*1),Q;C	770(Q),Q;A	Q,Q;A	H,H;R(H)(D*1),K;u$8,K;l$3840,K;AD	K,M;AU	M,(D)(N*1);R(Q)(D*1),M;R(H)(D*1),H;u$4,M;v$4,H;AD	M,H;A	G,M;AU	H,(D)(M*1);J	L,$381;T	a4
d

TEXT ·Fn37095(SB),$80-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
AS	AL,(D);I	L,L;Z	a2
B	D,m+0(FP)
I	M,M;Z	a1;B	32(D),F;C	4(L),H;A(H)(F*1),H;J	H,$1;T	a0;C	44(L),H;A(H)(F*1),H;I	H,H;T	aj;U	a5;a0:J	H,$18;T	a5;X	D,D;U	a3;a1:B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15438(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4
A D,r0+24(FP)
d
a2:X	D,D;a3:
A D,r0+24(FP)
d
a4:X	D,D
A D,r0+24(FP)
d
a5:C	32(L),H;A(F)(H*1),H;I	H,H;T	a6;X	D,D;U	a3;a6:C	44(H),N;A(N)(F*1),N;I	N,N;T	a7;X	D,D;U	a3;a7:
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	H,64a;C	8(L),H;A	H,68a;A(H)(F*1),F;A	N,L;A	G,M;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15517(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),H;I	D,D;T	aa;A	64a,N;W$48,N;A(N)(H*1),L;I	L,L;T	a8;X	D,D;U	a3;a8:A	68a,N;A(H)(N*1),G;B	F,D
A	l1+12(FP),M
B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15517(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;T	a9;X	D,D;U	a3;a9:B	32(F),H;aa:C	56(D),M;A(M)(H*1),G;I	G,G;T	ab;X	D,D;U	a3;ab:A	D,60a;B	F,D
A	l0+8(FP),L
B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn15433(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;Z	ad;B	32(F),G;C	8(D),H;A(H)(G*1),H
A	l2+16(FP),M
J	M,H;Z	ac;I	H,H;T	ah;X	D,D;U	ae;ac:A$1,D;U	ae;ad:X	D,D;U	a3;ae:I	D,D;T	af;X	D,D;U	a3;af:A	60a,H;W$48,H;A(H)(G*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;U	a3;ag:n	H;n	M;ah:A	H,N;R(N)(G*1),N;A	M,Q;R(Q)(G*1),Q;J	Q,N;T	ai;I	N,N;T	ag;A$1,D;U	ae;ai:X	D,D;U	ae;aj:C	8(H),N;A(N)(F*1),N;J	G,N;T	ak;A$1,N;U	aq;ak:I	N,N;T	al;X	N,N;U	aq;al:I	G,G;T	am;X	N,N;U	aq;am:A	G,Q;U	ao;an:n	N;n	G;ao:A	N,K;R(K)(F*1),K;A	G,O;R(O)(F*1),O;J	O,K;T	ap;I	K,K;T	an;A	Q,G;A$1,N;U	aq;ap:A	Q,G;X	N,N;aq:I	N,N;Z	b0;C	36(H),N;A(N)(F*1),N;I	N,N;T	at;C	36(L),N;A(N)(F*1),N;I	N,N;Z	b0;W$8,N;A(N)(F*1),N;J	M,N;T	ar;A$1,N;U	b5;ar:I	N,N;T	as;X	N,N;U	b5;as:A	M,Q;U	b3;at:W$8,N;A(N)(F*1),N;J	M,N;T	au;A$1,N;U	az;au:I	N,N;T	av;X	N,N;U	az;av:A	M,Q;U	ax;aw:n	N;n	M;ax:A	N,K;R(K)(F*1),K;A	M,O;R(O)(F*1),O;J	O,K;T	ay;I	K,K;T	aw;A	Q,M;A$1,N;U	az;ay:A	Q,M;X	N,N;az:I	N,N;T	b1;b0:W$24,H;A(H)(F*1),H;I	H,H;T	aj;U	a5;b1:C	32(L),N;A(F)(N*1),L;W$12,H;A(H)(F*1),G;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn15371(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;T	a3;B	F,D;A$9844351,L;B D,(f);A L,8a;P ·gcasmFwdFn15578(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4
A D,r0+24(FP)
d
b2:n	N;n	M;b3:A	N,K;R(K)(F*1),K;A	M,O;R(O)(F*1),O;J	O,K;T	b4;I	K,K;T	b2;A	Q,M;A$1,N;U	b5;b4:A	Q,M;X	N,N;b5:I	N,N;Z	b0;U	b1

TEXT ·Fn37230(SB),$112-24
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
A	80(D),F;A	96(D),Q;A	F,K;t	Q,F;B	32(D),Q;J	F,$65536;AK	a0;P Hp6(SB);U	ab;a0:C-32(K),F;A	F,80(D);I	L,L;Z	a7;I	G,G;Z	a7;I	M,M;Z	a7
B	D,m+0(FP)
I	H,H;Z	a1;C	100(H),F;A(Q)(F*1),F;I	F,F;Z	a1;C	168(H),F;A(F)(Q*1),F;I	F,F;T	a2;a1:X	G,G;A$9815154,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn37099(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;B	F,D;U	a7;a2:
A	L,l0+8(FP)
A	M,l2+16(FP)
A	H,l3+20(FP)
C	88(L),M;A(M)(Q*1),M;C	4(M),N;A	N,84a;C	56(M),K;A	K,80a;W$172,H;C	68(M),O;A	O,76a;A(N)(Q*1),S;A	S,64a;A	G,(Q)(N*1);B(H)(Q*1),H;B(K)(Q*1),N;B	N,96a;B	H,(Q)(K*1);B(O)(Q*1),H;B	H,88a;A	F,L;A	M,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn16244(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),Q;A	84a,K;A	64a,O;A	O,(Q)(K*1);A	76a,K;B	88a,O;B	O,(Q)(K*1);A	80a,K;B	96a,O;B	O,(Q)(K*1);I	D,D;T	a3;B	F,D
A	l0+8(FP),L
X	G,G
A	l2+16(FP),M
A$9796111,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn37099(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),D
A	l0+8(FP),G
W$92,G;A$2,(D)(G*1);B	F,D;U	a7;a3:A	D,68a;A	D,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn16151(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a8;I	D,D;Z	a5;B	32(G),N;A	D,Q;R(N)(Q*1),Q;I	Q,Q;Z	a4;A	D,72a
A	l0+8(FP),L
C	84(L),F;A(F)(N*1),F
A	l3+20(FP),Q
W$64,Q;A(Q)(N*1),H;A	D,M;B	G,D;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn37238(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),N;A	72a,D
B	m+0(FP),G
a4:q	·_consts+144(SB),N;E(N),H;B	64(G),M;g	M,H;z	aa;B	56(G),M;w$4,H;B(M)(H*1),N;B	8(M)(H*1),F;B	Ty4(SB),L;g	N,L;T	a9;B(F),H;A	D,L;B	G,D;k$-32;P	H;k$32
B	m+0(FP),D
J	40(D),$0;T	a8;U	a6;a5:B	G,D
A	l0+8(FP),L
X	G,G
A	l2+16(FP),M
A$9808626,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn37099(SB)
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),G
A	l0+8(FP),F
W$92,F;A$2,(G)(F*1);a6:A	68a,L;B D,(f);A L,8a;P ·gcasmFwdFn16142(SB)
B	m+0(FP),G
J	40(G),$0;T	a8;B	G,D;a7:W$32,80(D)
d
a8:
d
a9:B	N,D;B	Ty3(SB),G;P	Tsig(SB);aa:P	Tbnd(SB);ab:U	ab

TEXT ·Fn37420(SB),$80-36
V
B m+0(FP),D
E l0+8(FP),L
B l1+16(FP),G
E l2+24(FP),M
E l3+28(FP),H
B	32(D),F;C	48(L),N;B(F)(N*1),N;g	N,G;AM	a0;A$18,F;U	a2;a0:C	64(L),N;B	G,Q;u$4,G;W(F)(N*1),G;C	4(G),N;A(F)(N*1),N;I	N,N;T	a3;A	G,N;A(N)(F*1),N;I	N,N;T	a1;A$18,F;U	a2;a1:C	12(G),K;R(K)(F*1),K;AF$0,K;AB	a3;A$23,F;a2:W$8,L;A	F,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37398(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),L
A	l3+28(FP),H
A	l2+24(FP),M
B	l1+16(FP),Q
X	N,N;a3:I	N,N;T	a4;A$-1,D;U	aj;a4:C	24(L),G;A(F)(G*1),G;AF$1,G;AB	a6;J	L,$-8;Z	a5;C	8(L),G;W$12,L;A$0,(F)(L*1);A	G,G;A$25,(F)(G*1);a5:A$-1,D
A D,r0+32(FP)
d
a6:AF$3,G;AB	a8;J	L,$-8;Z	a7;C	8(L),G;W$12,L;A$0,(F)(L*1);A	G,G;A$34,(F)(G*1);a7:A$-1,D
A D,r0+32(FP)
d
a8:C	64(L),G;u$4,Q;W(F)(G*1),Q;A	Q,G;A(F)(G*1),G;I	G,G;T	a9;A$-2118778880,N;A$3,K;U	aa;a9:C	68(G),N;C	9(G),K;A(F)(N*1),N;R(F)(K*1),K;aa:W$4,Q;A	Q,60a;A(F)(Q*1),O;J	M,K;AP	R12B;R	R12B,S;J	H,N;AP	R8B;R	R8B,N;I	S,N;T	ah;I	O,O;T	ae;A	G,48a;A$104,L;B D,(f);A L,8a;P ·gcasmFwdFn38022(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;I	D,D;Z	ad;A	48a,H;I	H,H;T	ab;C	32(D),G;B$0,(F)(G*1);C	20(D),G;B$0,(F)(G*1);C	16(D),G;A$-1,(F)(G*1);C	12(D),G;AU$0,(F)(G*1);C	8(D),G;A$656191,(F)(G*1);C	6(D),G;AU$1,(F)(G*1);C	4(D),G;r$0,(F)(G*1);C	40(D),G;B$0,(F)(G*1);C	48(D),G;B$0,(F)(G*1);C	56(D),G;B$0,(F)(G*1);C	64(D),G;AU$0,(F)(G*1);C	88(D),G;A$0,(F)(G*1);C	84(D),G;AU$0,(F)(G*1);C	80(D),G;A$0,(F)(G*1);C	72(D),G;B$0,(F)(G*1);C	68(D),G;A$-2118778880,(F)(G*1);U	ac;ab:A	D,56a;B	F,64a;A	D,L;A$104,M;B	G,D;A	H,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	56a,D;B	64a,F;ac:C	5(D),G;r$1,(F)(G*1);A	D,G;A$0,(F)(G*1);I	D,D;ad:A	60a,G;A	D,(F)(G*1);Z	af
A	l3+28(FP),H
A	l2+24(FP),M
A	D,O;ae:C	68(O),G;A	H,(F)(G*1);C	9(O),G;A	G,G;r	DIB,(F)(G*1);A	O,G;AD$16,(F)(G*1);X	D,D
A D,r0+32(FP)
d
af:
A	l0+8(FP),G
J	G,$-8;Z	ag;C	8(G),L;W$12,G;A$0,(F)(G*1);A	L,G;A$14,(F)(G*1);ag:A$-1,D
A D,r0+32(FP)
d
ah:I	O,O;T	ai;X	D,D;U	aj;ai:A	O,G;A(F)(G*1),M;l$-17,M;A	M,(F)(G*1);I	M,M;Z	ak;C	68(O),G;A	H,(F)(G*1);C	9(O),G;A	G,G;r	R10B,(F)(G*1);X	D,D;aj:
A D,r0+32(FP)
d
ak:A	O,52a;A	O,L;B D,(f);A L,8a;P ·gcasmFwdFn37382(SB)
B	m+0(FP),D
A	52a,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;A	60a,F;A$0,(G)(F*1);X	D,D
A D,r0+32(FP)
d

TEXT ·Fn3858(SB),$72-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);B D,(f);A L,8a;P ·gcasmFwdFn3864(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a5;B	32(G),F;I	D,D;Z	aa;C	56(D),H;A(H)(F*1),H;J	H,$1;T	a4
A	l0+8(FP),H
C	4(H),N;A(N)(F*1),N;C	4(N),Q;A(F)(Q*1),Q;W$24,Q;C	8(N),K;A(K)(F*1),K;A(Q)(F*1),O;I	K,K;T	a0;A	O,N;l$511,O;C	1(O),K;l$-512,N;AD	N,K;U	a2;a0:J	O,$512;AB	a1;A$1,K;U	a2;a1:W$12,N;A(N)(F*1),N;J	N,$1;T	a3;l$-512,O;AD$1,O;A	O,K;a2:A	K,(F)(Q*1);a3:
A	l1+12(FP),N
A	N,Q;A$2,(F)(Q*1);C	8(N),Q;B(F)(Q*1),Q;C	16(N),K;B	Q,(F)(K*1);W$8,N;A	N,Q;B$0,(F)(Q*1);W$8,H;A(F)(H*1),H;W$4,H;A(F)(H*1),M;A	D,L;B	G,D;A	N,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn3909(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a5;A	D,56a;B	F,D
A	l0+8(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn3865(SB)
B	m+0(FP),G
J	40(G),$0;T	a5;A	56a,D
A D,r0+16(FP)
d
a4:J	H,$12;T	a8;C	12(D),H;A(H)(F*1),H;J	H,$42;T	a8;B	G,D
A	l0+8(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn3865(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),F
A	l1+12(FP),H
C	8(H),M;A	M,60a;B(F)(M*1),M;C	16(H),N;B	M,(F)(N*1);A	H,H;A$1,(F)(H*1)
A	l0+8(FP),H
W$8,H;A(F)(H*1),H;W$4,H;A(F)(H*1),L;A$2,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn3779(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;Z	a6;a5:X	D,D
A D,r0+16(FP)
d
a6:B	32(F),G;A	60a,F;A	D,(G)(F*1);I	D,D;T	a7;A$2,D;U	a9;a7:A	D,L;r$42,(G)(L*1);A(G)(F*1),F;n	F;r$0,(G)(F*1)
A	l1+12(FP),F
W$12,F;A$1,(G)(F*1);X	D,D
A D,r0+16(FP)
d
a8:
A	l0+8(FP),G
C	164(G),L;A$12,(F)(L*1);W$20,G;A(G)(F*1),G;W$51,G;r$1,(F)(G*1);A$12,D;a9:
A D,r0+16(FP)
d
aa:
A	l0+8(FP),G
A	G,G;A(G)(F*1),G;W$52,G;A(G)(F*1),D
A D,r0+16(FP)
d

TEXT ·Fn4014(SB),$0-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	40(L),H;A(H)(F*1),N;I	N,N;T	a0;A	G,N;A(F)(N*1),N;A$0,Q;A$0,K;U	a1;a0:A$0,(F)(H*1);A	G,Q;A(F)(Q*1),Q;C-1(N),K;I	N,N;A$0,N;a1:Aq	R11B;R	R11B,O;U	a3;a2:A	O,K;X	O,O;a3:I	O,O;T	a4;C	1(N),Q;A	G,K;A	Q,(F)(K*1);A	N,K;R(F)(K*1),K;J	M,Q;z	a5;A$1,O;U	a3;a4:C	1(Q),N;A	G,O;A	N,(F)(O*1);A	Q,S;R(F)(S*1),S;A	K,Y;u$8,K;C	28(L),c;A(c)(F*1),D;AD	K,S;I	D,D;T	a9;A	Y,K;l$16777208,Y;J	Y,$216;T	a8;A	K,O;l$220,K;J	K,$220;Z	a7;A	S,(F)(c*1);J	M,N;AM	a2;U	a6;a5:C	1(K),G;A	G,(F)(H*1);a6:A$3145727,S;U	a8;a7:A$2097151,D
A D,r0+24(FP)
d
a8:A	S,D
A D,r0+24(FP)
d
a9:C-56320(S),G;J	G,$1023;AM	aa;A$0,(F)(c*1);u$10,D;C(S)(D*1),D;C-56613888(D),D;C	24(L),G;A	D,(F)(G*1)
A D,r0+24(FP)
d
aa:A	Q,(F)(O*1);A$0,(F)(c*1);C	1(Y),G;A	G,(F)(H*1);A$2097151,D
A D,r0+24(FP)
d

TEXT ·Fn4139(SB),$64-20
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),G;C	144(L),F;A(F)(G*1),H;J	H,$2;AH	a1;C	132(L),H;A$0,(G)(H*1);A$0,(G)(F*1);C	124(L),F;B$0,(G)(F*1);C	16(L),F;A(F)(G*1),F;J	F,L;T	a0;C	84(L),F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn3777(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G
A	l0+8(FP),F
W$88,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn3777(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G
A	l0+8(FP),F
W$92,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn3769(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G
A	l0+8(FP),F
W$104,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn3769(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G
A	l0+8(FP),F
W$96,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn3769(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G
A	l0+8(FP),F
W$100,F;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn3769(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G
A	l0+8(FP),L
a0:C	32(L),F;B$0,(G)(F*1);C	60(L),F;B$0,(G)(F*1);a1:C	108(L),F;A	F,52a;A(F)(G*1),H;I	H,H;Z	a2;C	20(H),M;A(G)(M*1),M;I	M,M;Z	a3;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn4146(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;B	32(D),G;A	52a,F
A	l0+8(FP),L
U	a3;a2:B D,(f);P ·gcasmFwdFn4144(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a6;B	32(G),F;A	52a,H;A	D,(F)(H*1);A	D,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn4145(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a6;B	32(G),F;A	52a,H;A(H)(F*1),L;I	D,D;T	a5;A	L,M;A(M)(F*1),M;W$120,M;AD$16,(F)(M*1);B	G,D
A	l0+8(FP),L
B	F,G;A	H,F;a3:A(G)(F*1),F;A	F,48a;C	20(F),H;A	H,52a;A$1,(G)(H*1);A	F,H;A(G)(H*1),H;C	92(L),M;B(G)(M*1),M;C	16(H),N;B	M,(G)(N*1);C	88(L),M;A(G)(M*1),M;C	24(H),N;A	M,(G)(N*1);C	4(F),M;A(G)(M*1),M;C	4(M),N;A	L,(G)(N*1);W$48,H;A(H)(G*1),N;A	M,(G)(H*1);W$8,F;A	N,(G)(F*1);A	M,F;A(G)(F*1),L;B D,(f);A L,8a;P ·gcasmFwdFn4159(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a6;B	32(G),G;A	48a,F;W$24,F;A	D,(G)(F*1);I	D,D;Z	a4;A	52a,F;A$4,(G)(F*1);a4:
A D,r0+16(FP)
d
a5:A	D,44a;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn4147(SB)
B	m+0(FP),G
J	40(G),$0;Z	a7;a6:X	D,D
A D,r0+16(FP)
d
a7:A	44a,D
A D,r0+16(FP)
d

TEXT ·Fn4169(SB),$88-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	G,H;B	H,72a;R(H)(F*1),N;J	N,$60;Z	a4;J	N,$33;T	a3;C	72(L),N;A(F)(N*1),Q;C	68(L),K;A(F)(K*1),O;C	1(O),S;J	Q,S;AH	a0;A$33,H;U	a1;a0:A	N,68a;A	K,64a;A	O,52a;C	64(L),H;A	H,60a;A(F)(H*1),L;A	L,48a;t	L,Q;A	Q,56a;C	4097(Q),G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn4328(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a6;B	32(F),G;A	60a,F;A	D,(G)(F*1);I	D,D;Z	a2;A	56a,L;C(D)(L*1),L;C	4097(L),L;A	68a,H;A	L,(G)(H*1);A	52a,L;A	48a,H;t	H,L;C(D)(L*1),O;A	64a,L;A	O,(G)(L*1);B	72a,H;R(H)(G*1),H;A	L,K;B	G,F
A	l1+12(FP),G
A	l0+8(FP),L
a1:A	O,M;r	SIB,(F)(M*1);A	L,L;A$3099,(F)(L*1);C	1(O),L;A	L,(F)(K*1);C	1(G),D
A D,r0+24(FP)
d
a2:
A	l0+8(FP),F
W$124,F;A$2,(G)(F*1)
A	l2+16(FP),D
A D,r0+24(FP)
d
a3:A	L,L;A$3093,(F)(L*1);A	G,D
A D,r0+24(FP)
d
a4:C	72(L),N;A(F)(N*1),Q;C	68(L),K;A(F)(K*1),O;C	1(O),S;J	Q,S;AH	a5;A$60,H;U	a8;a5:A	N,68a;A	K,64a;A	O,44a;C	64(L),H;A	H,60a;A(F)(H*1),L;A	L,40a;t	L,Q;A	Q,56a;C	4097(Q),G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn4328(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;Z	a7;a6:X	D,D
A D,r0+24(FP)
d
a7:B	32(F),G;A	60a,F;A	D,(G)(F*1);I	D,D;Z	a9;A	56a,L;C(D)(L*1),L;C	4097(L),L;A	68a,H;A	L,(G)(H*1);A	44a,L;A	40a,H;t	H,L;C(D)(L*1),O;A	64a,L;A	O,(G)(L*1);B	72a,H;R(H)(G*1),H;A	L,K;B	G,F
A	l1+12(FP),G
a8:A	O,L;r	SIB,(F)(L*1);C	1(O),L;A	L,(F)(K*1);C	1(G),D
A D,r0+24(FP)
d
a9:
A	l0+8(FP),F
W$124,F;A$2,(G)(F*1)
A	l2+16(FP),D
A D,r0+24(FP)
d

TEXT ·Fn4234(SB),$64-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
A	80(D),H;A	96(D),N;A	H,Q;t	N,H;J	H,$65536;AK	a0;P Hp6(SB);U	ad;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	32(D),H;C-32(Q),N;A	N,80(D);A	G,N;R(N)(H*1),N;I	N,N;Z	a5;J	N,$62;T	a6;C	32(L),N;A	N,52a;A(H)(N*1),Q;C	44(Q),K;A(K)(H*1),O;AD$2,O;A	O,(H)(K*1);A	L,K;A$3087,(H)(K*1);C	120(L),K;R(K)(H*1),K;AF$4,K;AH	a1;B D,(f);A L,8a;P ·gcasmFwdFn4163(SB)
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;A	52a,N;A(N)(H*1),Q;C	44(Q),K;A(K)(H*1),O
A	l1+12(FP),G
A	l0+8(FP),L
A	l2+16(FP),M
a1:AF$0,O;AB	a2;B D,(f);A L,8a;P ·gcasmFwdFn4164(SB)
B	m+0(FP),D
J	40(D),$0;T	a8;B	32(D),H;A	52a,N;A(N)(H*1),Q
A	l1+12(FP),G
A	l0+8(FP),L
A	l2+16(FP),M
a2:C	12(L),K;C	8(L),O;q	H,O;E(O),O;B	64(D),S;A(K)(H*1),H;g	S,O;z	ac;B	56(D),K;w$4,O;B(K)(O*1),S;B	8(K)(O*1),F;B	Ty10(SB),K;g	S,K;T	ab;B(F),N;A	Q,G;A	H,M;k$-24;P	N;k$24
B	m+0(FP),H
J	40(H),$0;T	a8;B	32(H),G;A	52a,F;A	D,(G)(F*1);I	D,D;T	a4
A	l0+8(FP),F
W$124,F;A(G)(F*1),L;I	L,L;T	a3;A$1,(G)(F*1)
A	l2+16(FP),M
U	aa;a3:
A	l2+16(FP),M
U	aa;a4:C	40(D),F;B$0,(G)(F*1);C	32(D),F;B$0,(G)(F*1);C	24(D),F;B$0,(G)(F*1);C	16(D),F;B$0,(G)(F*1);C	8(D),F;B$0,(G)(F*1);A	D,F;B$0,(G)(F*1)
A	l0+8(FP),F
C	64(F),L;A(L)(G*1),L;W$68,F;A	L,(G)(F*1)
A	l1+12(FP),M
n	M;U	aa;a5:C	128(L),F;R(F)(H*1),F;J	F,$1;Z	a7;a6:C	44(L),F;A(H)(F*1),L;A$47,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn3912(SB)
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),G
A	l0+8(FP),L
A	L,L;A$3123,(G)(L*1);B	F,H
A	l1+12(FP),M
U	aa;a7:C	44(L),F;A(H)(F*1),F;C	32(L),N;A(H)(N*1),N;W$4,N;A(N)(H*1),G;A	F,L;A$16,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn3912(SB)
B	m+0(FP),F
J	40(F),$0;Z	a9;a8:X	D,D
A D,r0+24(FP)
d
a9:B	F,H
A	l2+16(FP),M
aa:W$32,80(H);A	M,D
A D,r0+24(FP)
d
ab:B	S,D;B	K,L;B	Ty3(SB),G;P	Tsig(SB);ac:P	Tbnd(SB);ad:U	ad

TEXT ·Fn4289(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),F;A	80(D),G;C-48(G),H;A	H,80(D);C	20(L),N;A(N)(F*1),N;C	8(N),Q;A(Q)(F*1),K;I	K,K;Z	a1;A	N,N;A(N)(F*1),N;C(N)(K*4),O;C-4(O),O;A	O,O;A(O)(F*1),O;J	O,$27983344;Z	a0
A	L,l0+8(FP)
C	16(L),S;A(S)(F*1),S;C	8(S),Y;A(Y)(F*1),Y;I	Y,Y;Z	a5;A	S,c;A(F)(c*1),c;C-1(Y),M;C(c)(Y*4),c;C-4(c),c;Af	M;U	a4;a0:X	F,F;U	a2;a1:X	F,F;a2:A	G,80(D);A	F,D
A D,r0+16(FP)
d
a3:n	M;W$-4,c
A	l0+8(FP),L
a4:A	c,L;A(L)(F*1),L;J	L,O;Z	a6;I	M,M;T	a3
A	l0+8(FP),L
a5:X	M,M;U	a7;a6:
A	l0+8(FP),L
A$1,M;a7:I	M,M;T	a8
B	D,m+0(FP)
C-1(K),O;J	K,$1;Z	a9;C(N)(K*4),K;C-8(K),K;U	ag;a8:X	F,F;U	a2;a9:C-8(G),K;B$0,(F)(K*1);C-16(G),S;B$0,(F)(S*1);C-24(G),Y;B$0,(F)(Y*1);C-32(G),Y;B$0,(F)(Y*1);C-40(G),Y;B$0,(F)(Y*1);A	H,Y;B$0,(F)(Y*1);A(Q)(F*1),Y;J	Y,O;z	aa;A	G,68a;A	H,64a;A	Q,84a;A	K,80a;A	S,76a;C(N)(O*4),N;U	ac;aa:X	F,F;U	a2;ab:A	60a,Y;W$4,Y;B	F,D
A	l0+8(FP),L
A	80a,K;A	76a,S;B	H,F;A	N,O;A	64a,H;A	Y,N;ac:A	N,60a;A	O,72a;A	N,N;B	N,88a;A(F)(N*1),N;A	N,(F)(S*1);W$4,N;A(N)(F*1),N;A	N,(F)(K*1);A	H,G;A$2,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn4268(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ae;I	D,D;Z	ad;B	32(F),H;B	88a,N;A	D,(H)(N*1);A	72a,N;n	N;A	84a,Q;A(Q)(H*1),K;J	K,N;AM	ab;B	F,D;A	68a,G;U	aa;ad:B	F,D;A	68a,G;A$2,F;U	a2;ae:X	D,D
A D,r0+16(FP)
d
af:W$-4,K;A	c,O;ag:A	K,c;A(c)(F*1),c;J	c,$27983344;Z	a9;I	Y,Y;Z	aj;A	S,M;A(F)(M*1),M;C-1(Y),D;C(M)(Y*4),M;C-4(M),M;Af	D;U	ai;ah:n	D;W$-4,M
A	l0+8(FP),L
ai:A	M,L;A(L)(F*1),L;J	L,c;Z	ak;I	D,D;T	ah
B	m+0(FP),D
A	l0+8(FP),L
aj:X	M,M;U	al;ak:
B	m+0(FP),D
A	l0+8(FP),L
A$1,M;al:I	M,M;T	a9;C-1(O),c;J	O,$1;T	af;A	c,O;U	a9

TEXT ·Fn4295(SB),$88-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,56a;C-16(H),N;A	N,80(D);C	40(G),N;A(N)(F*1),N;C-1(N),Q;J	Q,$1;AG	a2;J	N,$1;T	a0;C	4(L),G;A(F)(G*1),G;W$144,G;A$3,(F)(G*1);C	60(L),G;A$0,(F)(G*1);U	ab;a0:J	N,$2;T	a3
A	G,l1+12(FP)
C	4(L),N;A	N,76a;A(F)(N*1),N;W$88,N;A(N)(F*1),M;C-8(H),F;A	F,72a;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn4152(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ac;B	32(F),H
A	l0+8(FP),L
C	60(L),N;A	D,(H)(N*1);I	D,D;T	ae;A	N,68a;A	56a,Q;C-4(Q),K;A(H)(K*1),O;I	O,O;Z	a1;A	72a,G;A	G,S;A(S)(H*1),S;A	O,D;X	M,M;X	Y,Y;U	am;a1:A$0,(H)(K*1);U	ag;a2:J	N,$3;Z	ad;J	N,$4;Z	a7;J	N,$5;Z	a6;a3:J	N,$101;T	a5;C	44(G),M;R(F)(M*1),M;AF$0,M;AB	a4;C	48(L),G;A$3196,(F)(G*1);A$1,G;U	aa;a4:B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn4303(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ac;A	56a,H;A	D,G;B	F,D;U	aa;a5:J	N,$138;T	ad;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn4311(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ac;A	56a,H;A	D,G;B	F,D;U	aa;a6:A$34,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn4265(SB)
B	m+0(FP),F
J	40(F),$0;T	ac;B	F,D;A	56a,H;U	ab;a7:X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn4274(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ac;I	D,D;Z	a8;B	F,D;A	56a,H;U	ab;a8:B	32(F),G
A	l0+8(FP),L
C	60(L),H;A(H)(G*1),M;I	M,M;T	a9;A$16,(G)(H*1);a9:C	16(L),H;A(H)(G*1),H;W$8,H;A$0,(G)(H*1);W$4,L;A(L)(G*1),L;W$144,L;A$3,(G)(L*1);B	F,D;A	56a,H;A$1,G;aa:A	H,80(D);A	G,D
A D,r0+16(FP)
d
ab:A$1,G;U	aa;ac:X	D,D
A D,r0+16(FP)
d
ad:X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn4265(SB)
B	m+0(FP),F
J	40(F),$0;T	ac;B	F,D;A	56a,H;U	ab;ae:A(H)(N*1),G;I	G,G;T	af;A$16,(H)(N*1);af:W$16,L;A(H)(L*1),L;W$8,L;A$0,(H)(L*1);A	76a,L;A(H)(L*1),L;W$144,L;A$3,(H)(L*1);B	F,D;A	56a,H;A$1,G;U	aa;ag:A(K)(H*1),H;I	H,H;T	ah;X	H,H;U	aj;ah:A	K,64a;A	O,60a;B	F,D;A	72a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn4273(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ac;B	32(F),H;A	68a,N;A	D,(H)(N*1);I	D,D;Z	ai
A	l0+8(FP),L
U	ae;ai:A	64a,N;A(N)(H*1),H
A	l0+8(FP),L
A	56a,Q;A	60a,O;aj:J	H,O;T	ak;B	F,D;A	Q,H;U	ab;ak:B	F,D
A	l1+12(FP),G
U	ad;al:A	N,M;A	68a,N;am:C(M)(S*1),c;A	c,c;R(H)(c*1),c;C-9(c),N;J	N,$23;AM	ao;E	N,N;B	N,G;A$1,Q;u	G,Q;I$8388635,Q;T	an;A	72a,G;A	56a,Q;U	ao;an:C(Y)(S*1),N;A	N,N;r	R15B,(H)(N*1);A(K)(H*1),O;n	Y;A	72a,G;A	56a,Q;ao:C	1(M),N;J	O,N;AM	al;A	Y,(H)(K*1);A	68a,N;A	D,O;U	ag

TEXT ·Fn4538(SB),$0-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
AS	AL,(D);I	G,G;Z	a0;B	32(D),F;W	L,G;X	D,D;U	a2;a0:A$1,D
A D,r0+16(FP)
d
a1:A	G,L;A	H,G;a2:A	L,H;R(F)(H*1),H;J	H,$27;T	a5;A	G,H;t	L,G;y	G;J	G,$2;AV	ac;C	1(L),G;R(F)(G*1),G;J	G,$36;T	a3;C	2(L),G;R(F)(G*1),G;l$253,G;J	G,$64;T	a9;C	3(L),G;A$3,D;U	a8;a3:J	G,$40;T	ab;C	2(L),G;R(F)(G*1),G;W$3,L;J	G,$66;T	a4;A	L,G;X	D,D;U	a8;a4:J	G,$74;T	aa;A	L,G;A$1,D;U	a8;a5:AC	SIB,M;A	M,N;l$-2,M;J	M,$14;Z	aj;C	1(L),M;J	D,$3;T	a6;C-33(N),Q;R	R9B,Q;J	Q,$93;z	a7;a6:I	N,N;AV	ad;A	G,H;A	M,G;U	a8;a7:J	M,G;Z	ai;C	1(L),M;R(F)(M*1),M;C-33(M),N;R	R8B,N;J	N,$93;AM	ah;Al$94,H,H;C(H)(M*1),H;C-3102(H),H;J	H,$7840;AM	ag;B	·_consts+232(SB),M;C(M)(H*2),H;A	H,H;j(F)(H*1),H;I	H,H;Z	af;W$2,L;A	G,H;A	L,G;A$3,D;a8:J	G,H;AH	a1;U	ae;a9:X	G,G;U	ak;aa:X	G,G;U	ak;ab:X	G,G;U	ak;ac:X	G,G;U	ak;ad:X	G,G;U	ak;ae:I	D,D;AP	CL;R	CL,G;U	ak;af:X	G,G;U	ak;ag:X	G,G;U	ak;ah:X	G,G;U	ak;ai:X	G,G;U	ak;aj:X	G,G;ak:A	G,D
A D,r0+16(FP)
d

TEXT ·Fn4758(SB),$0-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	L,F;v$28,L;B	32(D),H;I	L,L;Z	a0;B	·_consts+240(SB),M;W	L,M;q	H,M;AC(M),M;A	G,N;A	M,(H)(N*1);W$4,G;a0:A	F,M;v$24,F;l$15,F;AD	F,L;I	L,L;Z	a1;B	·_consts+240(SB),N;W	N,F;q	H,F;AC(F),F;A	G,N;A	F,(H)(N*1);W$4,G;a1:A	M,F;v$20,M;l$15,M;AD	M,L;I	L,L;Z	a2;B	·_consts+240(SB),N;W	N,M;q	H,M;AC(M),M;A	G,N;A	M,(H)(N*1);W$4,G;a2:A	F,M;v$16,F;l$15,F;AD	F,L;I	L,L;Z	a3;B	·_consts+240(SB),N;W	N,F;q	H,F;AC(F),F;A	G,N;A	F,(H)(N*1);W$4,G;a3:A	M,F;v$12,M;l$15,M;AD	M,L;I	L,L;Z	a4;B	·_consts+240(SB),N;W	N,M;q	H,M;AC(M),M;A	G,N;A	M,(H)(N*1);W$4,G;a4:A	F,M;v$8,F;l$15,F;AD	F,L;I	L,L;Z	a5;B	·_consts+240(SB),N;W	N,F;q	H,F;AC(F),F;A	G,N;A	F,(H)(N*1);W$4,G;a5:A	M,F;v$4,M;l$15,M;AD	M,L;I	L,L;Z	a6;B	·_consts+240(SB),N;W	N,M;q	H,M;AC(M),M;A	G,N;A	M,(H)(N*1);W$4,G;a6:l$15,F;AD	F,L;I	L,L;Z	a7;B	·_consts+240(SB),L;W	L,F;q	H,F;AC(F),F;U	a8;a7:A$48,F;a8:A	G,L;A	F,(H)(L*1);C	4(G),D
A D,r0+16(FP)
d

TEXT ·Fn4854(SB),$104-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	28(L),Q;A(Q)(F*1),Q;J	Q,$1;T	a3;C	56(L),Q;R(Q)(F*1),Q;C	48(L),K;J	Q,$7;T	a2;C	16(L),N;A(N)(F*1),L;W$-16,L;A	L,N;A(N)(F*1),N;I	N,N;Z	a1;A	K,N;A(N)(F*1),N;C	20(N),Q;A(Q)(F*1),Q;I	Q,Q;Z	a0
A	G,l1+12(FP)
A	L,76a;A	N,84a;C	16(N),K;A(K)(F*1),K;X	H,H;A$1,M;X	O,O;U	a7;a0:C	8(G),D;A$3,(F)(D*1)
d
a1:X	L,L;A$9058008,G;A	L,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;T	a5
d
a2:A$9,G;A$1,F;A$6,L;U	a4;a3:A$1,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;A$1,G;X	F,F;X	L,L;X	K,K;a4:X	M,M;A	L,H;A	K,N;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a5
d
a5:
d
a6:y	Q;A	Y,K;A	S,H;a7:C	8(N),S;R(S)(F*1),S;AF$2,S;AB	a8;C	1(H),S;C	16(K),Y;U	a9;a8:C	16(K),S;C	24(K),c;A(S)(F*1),S;A(c)(F*1),O;C	32(K),Y;A	S,c;A	H,S;A	c,H;a9:C	8(K),c;R(c)(F*1),c;I	c,c;Z	ab;A	O,68a;A	S,88a;A	Y,92a;A	Q,72a;I	O,O;Z	aa;X	L,L;A$2,G;A$8714015,M;A	L,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),F
A	l1+12(FP),G
A	76a,L;A	84a,N;A	72a,Q;A	68a,O;A	88a,S;A	92a,Y;X	M,M;U	ab;aa:A	M,80a;A	H,G;A	K,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn4853(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a5;B	32(F),N;A	80a,M;l	D,M;B	F,D
A	l1+12(FP),G
A	76a,L;A	72a,Q;A	68a,O;A	88a,S;A	92a,Y;B	N,F;A	84a,N;ab:J	Q,$1;T	a6;C	8(G),D;I$1,M;A$2,G;A$3,L;AE	L,G;A	G,(F)(D*1)
d

TEXT ·Fn5004(SB),$80-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),H;A	96(D),F;A	H,N;t	F,N;J	N,$65536;AK	a0;P Hp6(SB);U	a8;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	H,60a;B	32(D),F;C-80(H),N;A	N,64a;A	N,80(D);C-4(H),N;A	N,68a;A$0,(F)(N*1);C	28(L),N;A(N)(F*1),N;C	24(L),Q;R(Q)(F*1),Q;B	·_consts+248(SB),K;A(K)(F*1),K;C-28(H),O;A	K,(F)(O*1);C-32(H),K;C-4(H),O;A	O,(F)(K*1);C-24(H),K;C-16(H),O;A	O,(F)(K*1);W$-32,H;C	16(L),F;J	Q,$8;A$0,G;Ad	F,G;A	N,L;A$8805101,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11539(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;J	D,$-1;Z	a5;B	32(F),H;A	68a,N;A(N)(H*1),N;A(N)(H*1),N;C-8(N),Q;A	Q,Q;A(Q)(H*1),Q;I	Q,Q;Z	a3;C	8(Q),K;A(H)(K*1),K;I	K,K;Z	a2;A	Q,Q;A(Q)(H*1),Q;A(Q)(H*1),Q;I	Q,Q;Z	a1;A	Q,M;A(M)(H*1),L;A	60a,M;C-16(M),N;C	864(L),Q;A(Q)(H*1),Q;W$44,Q;q	H,Q;E(Q),Q;B	64(F),K;R(N)(H*1),G;g	K,Q;z	a7;B	56(F),H;w$4,Q;B(H)(Q*1),D;B	8(H)(Q*1),H;B	Ty1(SB),N;g	D,N;T	a6;B(H),M;B	F,D;B	H,F;k$-32;P	M;k$32
B	m+0(FP),H
J	40(H),$0;T	a4;B	32(H),G
A	l1+12(FP),F
W$8,F;I	D,D;A$3,D;A$2,L;AE	L,D;A	D,(G)(F*1);B	H,F;U	a5;a1:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;A	60a,M;C-48(M),Q;A	N,(H)(Q*1);W$-48,M;B	F,D;X	L,L;A$9022407,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;T	a4;U	a5;a2:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;A	60a,M;C-64(M),Q;A	N,(H)(Q*1);W$-64,M;B	F,D;X	L,L;A$9022407,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;T	a4;U	a5;a3:W$16,N;A(H)(N*1),N;W$4,N;A(H)(N*1),N;A	64a,M;A	M,Q;A	N,(H)(Q*1);B	F,D;X	L,L;A$9048228,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;Z	a5;a4:
d
a5:A	60a,D;A	D,80(F)
d
a6:B	N,L;B	Ty3(SB),G;P	Tsig(SB);a7:P	Tbnd(SB);a8:U	a8

TEXT ·Fn503(SB),$104-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	28(L),H;A(H)(F*1),H;J	H,$2;T	a3
A	L,l0+8(FP)
A	G,l1+12(FP)
C	56(L),H;R(H)(F*1),H;C	48(L),N;J	H,$8;T	a5;A	N,Q;B	·_consts+8(SB),K;A(K)(F*1),K;A(F)(Q*1),Q;I	K,K;Z	a2;C	16(Q),O;A(O)(F*1),O;J	O,K;Z	a1;C	16(K),S;R(S)(F*1),S;AF$0,S;AB	ae;C	312(O),S;A(S)(F*1),S;I	S,S;Z	a0;W$328,O;A(O)(F*1),O;y	S;U	ah;a0:X	S,S;U	af;a1:X	F,F;U	aa;a2:X	F,F;U	aa;a3:A$2,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;A$1,L;X	G,G;A	G,M;A	G,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a4
d
a4:
d
a5:R	SIB,H;J	H,$6;T	a6;A	N,H;A(F)(H*1),F;U	a7;a6:A	N,88a;A	N,L;A$1,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;Z	a8
A	l1+12(FP),G
A	l0+8(FP),L
A	D,F
B	m+0(FP),D
a7:X	Q,Q;U	aa;a8:B	32(F),Q;B	·_consts+8(SB),K;A(K)(Q*1),K;I	K,K;T	a9;B	F,D;A$9,L;A$1,G;X	M,M;A$34,H;A	88a,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a4
d
a9:W$4,K;A(K)(Q*1),M;W$20,M;B	F,D;A$5,L;A$1,G;X	H,H;A	88a,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a4
d
aa:A	F,84a;A	Q,L;A	F,G;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn567(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),Q;I	D,D;Z	ad;A	D,80a
A	l1+12(FP),K
W$8,K;A	K,92a;A$2,(Q)(K*1)
A	l0+8(FP),L
W$64,L;B	F,D;X	G,G;A$9844351,M;A	G,H;A$2,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn577(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;Z	ab;A	D,76a;A	80a,L;A	D,G;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn19830(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),G;I	D,D;A$2,H;A$3,M;AE	M,H;A	92a,M;A	H,(G)(M*1);B	F,D;A	76a,L;B D,(f);A L,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	D,F;ab:A	84a,G;I	G,G;Z	ac;B	F,D;A	80a,L;B D,(f);A L,8a;P ·gcasmFwdFn20024(SB)
B	m+0(FP),G
J	40(G),$0;T	a4;ac:
d
ad:
A	l1+12(FP),D
W$8,D;A$2,(Q)(D*1)
d
ae:W$8,O;A(O)(F*1),O;J	O,K;AP	R12B;R	R12B,S;Z	af;I	O,O;T	ae;af:I	S,S;Z	a5;X	F,F;U	aa;ag:W$4,O;y	S;ah:A	O,Y;A(Y)(F*1),Y;J	Y,K;AP	R13B;R	R13B,Y;Z	ai;I	S,S;T	ag;A	Y,S;U	af;ai:A	Y,S;U	af

TEXT ·Fn5085(SB),$104-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;A	80(D),H;A	H,64a;C-32(H),N;A	N,80(D);A	L,N;A(N)(F*1),N;I	N,N;Z	a7;C	8(N),Q;A(Q)(F*1),Q;I	Q,Q;Z	a7;A	N,L;A(F)(L*1),L;I	L,L;Z	a0;A	L,L;A(L)(F*1),M;I	M,M;T	a1;a0:C	8(G),L;A$7,(F)(L*1);A	G,G;A$23707240,(F)(G*1);X	G,G;U	a9;a1:
A	G,l1+12(FP)
B	L,88a;B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	aa;B	32(G),F
A	l1+12(FP),L
C	8(L),H;A$775,(F)(H*1);A	L,L;A	D,(F)(L*1);B	88a,H;A(H)(F*1),M;A(M)(F*1),M;I	M,M;T	a2;B	G,D;A	64a,H;X	G,G;U	a9;a2:W$88,M;A(M)(F*1),M;I	M,M;T	a3;B	G,D;A	64a,H;X	G,G;U	a9;a3:A	64a,N;C-4(N),Q;C	548(M),K;W$524,M;A	M,M;A(M)(F*1),M;J	N,$4;AE	Q,K;A	K,K;A	M,(F)(K*1);I	M,M;Z	a4;C	8(M),F;U	a5;a4:X	F,F;a5:I	F,F;T	a6;B	G,D;A	N,H;X	G,G;U	a9;a6:B	L,80a;A	Q,68a;U	ac;a7:I	M,M;Z	a8;A$-1,G;U	a9;a8:X	L,L;A$8505515,G;A	L,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;T	aa;B	F,D;A	64a,H;A$-1,G;a9:A	H,80(D);A	G,D
A D,r0+24(FP)
d
aa:X	D,D
A D,r0+24(FP)
d
ab:A	G,F;B	D,G;ac:A	F,72a;B	G,D;B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	aa;B	32(G),F;A	64a,L;C-16(L),N;A$775,(F)(N*1);C-24(L),N;A	D,(F)(N*1);A	72a,N;W$12,N;A(F)(N*1),H;W$-24,L;A	L,76a;B	G,D;A$8699358,G;A$5,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;A	72a,H;W$4,H;A	76a,L;A$8891539,G;A$8,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;B	32(D),F;A	72a,N;A	N,N;A(N)(F*1),H;A	76a,L;A$8649546,G;A$5,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11555(SB)
B	m+0(FP),D
J	40(D),$0;T	aa;B	32(D),F;B	80a,H;A(H)(F*1),L;A	76a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13301(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	aa;B	32(D),G;B	88a,F;A(F)(G*1),L;A(L)(G*1),L;W$88,L;A(L)(G*1),L;A	64a,H;J	H,$4;Z	ad;A	68a,Q;U	ae;ad:C	548(L),Q;ae:A	Q,L;A(L)(G*1),M;I	M,M;T	af;X	G,G;U	ah;af:A	M,M;A(M)(G*1),M;A	M,(G)(L*1);I	M,M;Z	ag;C	8(M),G;U	ah;ag:X	G,G;ah:I	G,G;T	ab;X	G,G;U	a9

TEXT ·Fn5165(SB),$56-12
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),G;C	10(L),F;R(F)(G*1),F;AF$0,F;AB	a0;C	72(L),F;A	F,44a;A(F)(G*1),H;C	68(L),M;A(M)(G*1),M;Al$28,M,N;W	H,N;A	N,40a;I	M,M;T	a8;U	a1;a0:
d
a1:
B	D,m+0(FP)
A	L,l0+8(FP)
C	304(L),F;A(F)(G*1),L;u$4,L;B D,(f);A L,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a2;B	32(G),G
A	l0+8(FP),F
W$312,F;A	D,(G)(F*1);A	44a,F;A(F)(G*1),F;A	40a,L;J	F,L;AH	a3;U	a0;a2:
d
a3:C	24(F),H;A	H,H;R(H)(G*1),H;J	H,$145;T	a7;C	4(F),H;A	H,H;A(H)(G*1),H;A	H,M;A(G)(M*1),M;C	4(M),N;R(G)(N*1),N;AF$6,N;AH	a4;A	M,N;n(G)(N*1);a4:A	D,N;A	M,(G)(N*1);W$16,H;A(H)(G*1),H;C	4(H),M;R(G)(M*1),M;AF$6,M;AH	a5;A	H,M;n(G)(M*1);a5:C	4(D),M;A	H,(G)(M*1);C	8(F),H;A	H,H;A(G)(H*1),H;A(H)(G*1),H;C	4(H),M;R(G)(M*1),M;AF$6,M;AH	a6;A	H,M;n(G)(M*1);a6:C	12(D),M;A$-1,(G)(M*1);C	8(D),M;A	H,(G)(M*1);W$16,D;a7:W$28,F;J	F,L;AH	a3;U	a0;a8:C	24(H),M;A	M,M;R(M)(G*1),M;J	M,$145;T	a9;C	304(L),M;n(G)(M*1);a9:W$28,H;J	H,N;AH	a8;U	a1

TEXT ·Fn526(SB),$104-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,72a;C-32(M),H;A	H,80(D);C-16(M),N;A	N,92a;B$0,(F)(N*1);C	28(L),N;A	N,88a;A(N)(F*1),L;A	H,N;C-8(M),Q;A	Q,(F)(N*1);C-28(M),N;C-4(M),Q;A	Q,(F)(N*1);C-24(M),N;C-16(M),Q;A	Q,(F)(N*1);A$8784289,G;A	H,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a5;J	D,$-1;Z	a8;B	32(F),Q;A	88a,K;A(K)(Q*1),K;J	K,$3;T	a1;B	F,D;X	L,L;A$8192,G;A$8416037,M;A	L,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;B	32(D),F;B	·_consts+16(SB),Q;A(Q)(F*1),Q;I	Q,Q;Z	a0;B	D,F;U	a8;a0:B	F,Q;B	D,F;a1:A	92a,K;B(Q)(K*1),O;AZ	O,O;AK	a2;B	F,D;A$3,L;A$9434711,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11511(SB)
B	m+0(FP),F
J	40(F),$0;T	a5;U	a8;a2:A	72a,K;W$-4,K;A(K)(Q*1),L;B	F,D;X	G,G;A$9844351,M;A	G,H;A$2,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn577(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	a5;B	32(F),Q;I	D,D;T	a3
A	l1+12(FP),D
W$8,D;A$2,(Q)(D*1);U	a8;a3:A	D,84a;A	72a,K;W$-8,K;A(K)(Q*1),L;B	F,D;A$1,G;X	M,M;A	M,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn577(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	a5;I	D,D;T	a4;B	F,D;A	84a,L;B D,(f);A L,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),G
J	40(G),$0;T	a5;B	32(G),D
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;U	a8;a4:A	D,80a;B	32(F),H;A	92a,N;B(H)(N*1),M;A$4026531840,H;g	M,H;CMOVQGE	H,M;A	84a,L;A	D,G;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn579(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a5;A	D,76a;B	F,D;A	84a,L;B D,(f);A L,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),D
J	40(D),$0;T	a5;A	80a,L;B D,(f);A L,8a;P ·gcasmFwdFn18570(SB)
B	m+0(FP),G
J	40(G),$0;Z	a6;a5:
d
a6:B	32(G),D;A	76a,F;I	F,F;Z	a7
A	l1+12(FP),L
C	8(L),H;A$262,(D)(H*1);A	L,L;A	F,(D)(L*1);B	G,F;U	a8;a7:
A	l1+12(FP),F
W$8,F;A$2,(D)(F*1);B	G,F;a8:A	72a,D;A	D,80(F)
d

TEXT ·Fn5494(SB),$128-24
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	4(L),H;A	H,108a;A(H)(F*1),M;A	M,84a;A	M,N;A(N)(F*1),N;I	N,N;T	a0;A$4,F;U	a3;a0:C	256(N),Q;A(Q)(F*1),Q;I	Q,Q;Z	a1;A$4,F;U	a3;a1:C	260(N),Q;A(Q)(F*1),Q;I	Q,Q;Z	a2;A$1,F;U	a3;a2:C	264(N),Q;A(Q)(F*1),F;a3:
B	D,m+0(FP)
A	F,92a;W$20,G;A	N,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn36649(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a7;I	D,D;Z	a6;A	D,96a;B	32(F),O;C	28(D),S;A(S)(O*1),M;C-3(M),S;J	S,$-3;AM	a4;C	132(D),S;U	as;a4:A	M,100a;A	D,L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn36671(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a7;B	32(G),F;A	84a,H;W$24,H;A	D,(F)(H*1);A	100a,F;J	F,$1;Z	a5;X	H,H;U	ah;a5:B	G,D;A	96a,L;B D,(f);A L,8a;P ·gcasmFwdFn36672(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a7;B	32(G),F;U	a9;a6:B	F,D
A	l0+8(FP),L
X	G,G;A$7,M;A	G,H;A	G,N;A$9124182,Q;A$406,K;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;P ·gcasmFwdFn5482(SB)
B	m+0(FP),F
J	40(F),$0;T	a7;B$-1,D
B D,r0+16(FP)
d
a7:X	D,D
B D,r0+16(FP)
d
a8:A	H,D;a9:C	1(D),H;A	D,M;q	F,M;AC(M),M;R	DIB,N;J	N,$32;T	aa;A	H,D;U	a9;aa:C-14(M),Q;J	Q,$-6;AM	a8;J	N,$43;T	ab;A$1,D;U	ac;ab:J	N,$45;T	ad;X	D,D;ac:A	H,N;q	F,N;AC(N),M;U	ae;ad:A	D,H;A$1,D;ae:W$-48,M;J	M,$9;AM	af;n	H;X	L,L;U	ar;af:X	F,F;ag:B	F,H;NEGQ	F;I	D,D;As	F,H;ah:B	H,112a;B	G,D;A	96a,L;B D,(f);A L,8a;P ·gcasmFwdFn36628(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;A	92a,G;I	G,G;Z	am;B	32(D),G;A	108a,F;A(F)(G*1),F;A	F,H;A(H)(G*1),H;I	H,H;T	ai;A$4,H;U	al;ai:C	256(H),M;A(M)(G*1),M;I	M,M;Z	aj;A$4,H;U	al;aj:C	260(H),M;A(M)(G*1),M;I	M,M;Z	ak;A$1,H;U	al;ak:W$264,H;A(H)(G*1),H;al:I	H,H;T	am;W$36,F;A(F)(G*1),F;I	F,F;Z	am;C	20(F),H;A(H)(G*1),H;I	H,H;Z	am;C	8(F),M;A(M)(G*1),M;u$2,M;l$16,M;A	M,80a;W$16,F;C-32(M),N;Af	N;Ay	H,N;W	M,N;W(G)(F*1),N;C-32(N),F;U	ao;am:B	112a,D
B D,r0+16(FP)
d
an:A	M,N;AD$-32,N;W	N,F;y	H;ao:C	8(F),N;A	N,N;R(G)(N*1),N;I	N,N;Z	ap;A	F,N;A(G)(N*1),L;C	16(L),N;A(G)(N*1),N;I	N,N;AV	ap;A	F,88a;A	H,104a;B D,(f);A L,8a;P ·gcasmFwdFn13501(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;B	32(D),G;A	88a,F;A	104a,H;A	80a,M;ap:J	H,$1;T	an;U	am;aq:n	H;B	N,L;A	Q,M;ar:AQ(L)(L*1),N;AQ(N)(N*4),N;A	H,Q;q	F,Q;AC(Q),Q;W$-48,Q;A	M,M;An	M,N;J	Q,$10;AH	aq;B	N,F;U	ag;as:A	S,S;A(S)(O*1),S;I	S,S;Z	at;C	4(S),Y;q	O,Y;AC(Y),Y;J	Y,$67;T	as;C	5(S),O;U	au;at:X	O,O;au:B	F,D
A	l0+8(FP),L
X	G,G;A	O,H;A	G,N;A$9124182,Q;A$411,K;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;P ·gcasmFwdFn5482(SB)
B	m+0(FP),D
J	40(D),$0;T	a7;A	96a,L;B D,(f);A L,8a;P ·gcasmFwdFn36628(SB)
B	m+0(FP),G
J	40(G),$0;T	a7;B$-1,D
B D,r0+16(FP)
d

TEXT ·Fn5825(SB),$112-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
A	80(D),F;A	F,88a;C-16(F),K;A	K,96a;B	32(D),O;A	K,80(D);I	Q,Q;Z	a0;A	Q,S;A$0,(O)(S*1);a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A$8683154,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn38006(SB);E 16a,D;I	D,D;AP	DL;R	DL,H
B	m+0(FP),D
A	l0+8(FP),L
A	l1+12(FP),G
A	l2+16(FP),M
A	l3+20(FP),N
A	l4+24(FP),Q
A	l5+28(FP),K
B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;P ·gcasmFwdFn5842(SB);E 40a,D
B	m+0(FP),F
J	40(F),$0;T	ae;I	D,D;T	a1;A	88a,G;X	D,D;U	ah;a1:
A	l5+28(FP),G
I	G,G;Z	a2;B	32(F),H;A	G,M;A(H)(M*1),H;I	H,H;T	ag;a2:B	F,D
A	l0+8(FP),L
B D,(f);A L,8a;P ·gcasmFwdFn10881(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	ae;I	D,D;Z	a3;B	G,F;A$-1,D;A	88a,G;U	ah;a3:A	88a,H;W$-4,H;B	G,D
A	l0+8(FP),L
A$9137603,G;A$18,M;X	N,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11241(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	ae;B	32(F),K;I	D,D;T	a8
A	l3+20(FP),N
AF$3,N;AB	a4
A	l5+28(FP),L
I	L,L;Z	a4;A	96a,H;A	H,N
A	l0+8(FP),Q
A	Q,(K)(N*1);B	F,D;X	G,G;A$9591069,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13850(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	ae;B	32(D),K;B	D,F;a4:A	88a,G;C-4(G),H;A(K)(H*1),H;I	H,H;T	a5;A$-1,D;U	ah;a5:C	4(H),M;R(K)(M*1),M;AF$6,M;AB	a6;A$-1,D;U	ah;a6:A	H,M;A(K)(M*1),N;C-1(N),Q;A	Q,(K)(M*1);J	N,$1;T	a7;A$-1,D;U	ad;a7:A$-1,D;U	ah;a8:A	88a,O;C-4(O),S;A	S,100a;A(S)(K*1),Y;I	Y,Y;Z	a9;C	16(Y),c;A(c)(K*1),G;C	20(Y),L;U	aa;a9:
A	l0+8(FP),L
A	l1+12(FP),G
aa:A	G,M
A	l2+16(FP),H
A	l4+24(FP),N
A	l5+28(FP),Q
A	L,G;A	D,L;B	F,D;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn5846(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	ae;B	32(F),G;A	100a,H;A(H)(G*1),H;I	H,H;T	ab;A	88a,G;U	ah;ab:C	4(H),M;R(M)(G*1),M;AF$6,M;AB	ac;A	88a,G;U	ah;ac:A	H,M;A(M)(G*1),N;C-1(N),Q;A	Q,(G)(M*1);J	N,$1;Z	ad;A	88a,G;U	ah;ad:A	D,92a;B	F,D;A	H,L;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;Z	af;ae:X	D,D
A D,r0+32(FP)
d
af:B	G,F;A	92a,D;A	88a,G;U	ah;ag:A	88a,G;A$-1,D;ah:A	G,80(F)
A D,r0+32(FP)
d

TEXT ·Fn5850(SB),$168-36
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
E l4+24(FP),N
E l5+28(FP),Q
A	80(D),F;A	F,140a;C-16(F),K;B	32(D),O;A	K,80(D);I	Q,Q;Z	a0;A	Q,K;A$0,(O)(K*1);a0:
B	D,m+0(FP)
A	L,l0+8(FP)
B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D
A	l1+12(FP),G
J	D,G;T	a2
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),H
A	H,M;R(M)(F*1),M;I	M,M;Z	a1;C	1(H),N;A$9439202,L;A$6,Q;U	af;a1:A$9439202,F;U	a4;a2:X	D,D;a3:A	140a,G
B	m+0(FP),F
A	G,80(F)
A D,r0+32(FP)
d
a4:X	L,L;a5:A	F,112a;B D,(f);A L,8a;P ·gcasmFwdFn37838(SB);E 16a,D;A	D,132a;A	112a,G;A	G,G
B	m+0(FP),D
q	32(D),G;R(G),L;B D,(f);A L,8a;P ·gcasmFwdFn37838(SB);E 16a,D
A	l1+12(FP),G
C-7(G),F;A	140a,M;C-4(M),H;W$-8,M;A	132a,N;J	D,N;A$7,N;A$0,K;AE	K,N;AE	G,F;A	F,96a
A	l0+8(FP),G
C(G)(N*1),L;A	L,108a
B	m+0(FP),D
A	F,G
A	l3+20(FP),N
A	l4+24(FP),Q
A	M,F;A	H,M;A	F,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;P ·gcasmFwdFn5841(SB);E 40a,D
B	m+0(FP),G
J	40(G),$0;T	a9;B	32(G),F;A	140a,H;C-8(H),M;A(M)(F*1),M;J	D,$-1;T	a6;J	M,$-1;T	ab;X	M,M;a6:A	M,92a;W$-4,H;A(H)(F*1),F;A	F,144a;A	108a,H;t	H,F;A	F,148a;C(M)(F*1),L;C	28(L),L;l$-8,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn11462(SB);E 16a,D;A	148a,G;A	92a,F;C(F)(G*1),M
B	m+0(FP),G
J	40(G),$0;T	a9;A	D,128a;B	32(G),H;C	16(D),N;A	M,(H)(N*1);C	8(D),N;B$0,(H)(N*1);A	D,N;B$94489280513,Q;B	Q,(H)(N*1);I	M,M;Z	a7;A	M,116a;B	H,152a;C	20(D),L;B	G,D;A	108a,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	128a,D
B	m+0(FP),G
A	92a,F;B	152a,H;A	116a,M;a7:C(M)(D*1),N;C	20(N),N;A	N,N;r$0,(H)(N*1)
A	l2+16(FP),N
I	N,N;Z	a3;A	144a,Q;C(F)(Q*1),L;A	L,F;R(F)(H*1),F;I	F,F;T	a8;B	·_consts+256(SB),F;A(F)(H*1),F;A	N,L;A	F,(H)(L*1);U	a3;a8:A	96a,F;t	M,F;B	G,D;A	F,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn5849(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;Z	aa;a9:X	D,D
A D,r0+32(FP)
d
aa:B	32(F),G
A	l2+16(FP),L
A	L,L;A	D,(G)(L*1);A	128a,D;U	a3;ab:
A	l5+28(FP),L
I	L,L;T	ac;X	D,D;U	a3;ac:C-4(H),M;A(F)(M*1),M;I	M,M;Z	ad;X	D,D;U	a3;ad:A	L,L;A	108a,M;A	M,(F)(L*1);X	D,D;U	a3;ae:n	N;y	Q;A	K,L;af:A	L,K;R(F)(K*1),K;I	K,K;Z	aj;I	Q,Q;Z	ai;J	M,K;Z	ag;A	L,124a;A	K,148a;A	N,104a;A	M,120a;A	Q,100a;A	M,L;B D,(f);A L,8a;P ·gcasmFwdFn37838(SB);E 16a,D;A	D,136a
B	m+0(FP),D
A	148a,L;B D,(f);A L,8a;P ·gcasmFwdFn37838(SB);E 16a,D;A	136a,G;J	D,G;T	ah
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	124a,L
A	l0+8(FP),H
A	104a,N;A	100a,Q;ag:A	N,M;R(F)(M*1),M;C	1(L),K;I	M,M;T	ae;A	K,F;U	a4;ah:
B	m+0(FP),D
A	120a,L;A	124a,F;U	a5;ai:A	L,F;A	M,L;U	a5;aj:A	L,F;A	M,L;U	a5

TEXT ·Fn5932(SB),$96-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,68a;C-32(H),N;A	N,80(D);C-8(H),Q;B$0,(F)(Q*1);C	28(L),K;A(K)(F*1),K;J	K,$1;T	at
A	G,l1+12(FP)
C	56(L),K;R(K)(F*1),O;W$48,L;J	O,$4;T	a0;A	L,K;B(K)(F*1),K;B	K,(F)(Q*1);U	am;a0:A	N,76a;A	Q,84a;J	O,$9;T	a1;C-8(H),G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn5931(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	av;B	32(F),N;J	D,$-1;T	al
A	l1+12(FP),D
W$8,D;A$2,(N)(D*1);B	F,D;A	68a,H;U	au;a1:A	L,72a;A	K,80a;C-8(H),G;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11526(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	av;B	32(F),N;I	D,D;T	al;A	80a,Q;R(Q)(N*1),Q;J	Q,$10;T	a2;A	72a,K;A	K,K;A(N)(K*1),L;C	16(L),K;R(K)(N*1),Q;W$8,L;U	a3;a2:A	72a,L;a3:R	R9B,Q;W$-2,Q;E	Q,Q;g	Q,$17;AM	aj;AQ ·Fn5932_jt315(SB),D;U(D)(Q*8);s$0x0F;s$0x1F;s$0x80;AN$0x872BED95;s$0x0F;s$0x1F;s$0x80;AN$0x78D4126A;U a4;s$0x0F;s$0x1F;s$0x80;AN$0x8728F608;s$0x0F;s$0x1F;s$0x80;AN$0x78D709F7;U a5;s$0x0F;s$0x1F;s$0x80;AN$0x87320C43;s$0x0F;s$0x1F;s$0x80;AN$0x78CDF3BC;U a6;s$0x0F;s$0x1F;s$0x80;AN$0x872EF620;s$0x0F;s$0x1F;s$0x80;AN$0x78D109DF;U a7;s$0x0F;s$0x1F;s$0x80;AN$0x87376E54;s$0x0F;s$0x1F;s$0x80;AN$0x78C891AB;U a8;s$0x0F;s$0x1F;s$0x80;AN$0x8737626F;s$0x0F;s$0x1F;s$0x80;AN$0x78C89D90;U a9;s$0x0F;s$0x1F;s$0x80;AN$0x87345EFD;s$0x0F;s$0x1F;s$0x80;AN$0x78CBA102;U aa;s$0x0F;s$0x1F;s$0x80;AN$0x8C6AEBE9;s$0x0F;s$0x1F;s$0x80;AN$0x73951416;U ab;s$0x0F;s$0x1F;s$0x80;AN$0x8C5EC13E;s$0x0F;s$0x1F;s$0x80;AN$0x73A13EC1;U ag;s$0x0F;s$0x1F;s$0x80;AN$0x8C6D26D9;s$0x0F;s$0x1F;s$0x80;AN$0x7392D926;U ac;s$0x0F;s$0x1F;s$0x80;AN$0x8C7048E1;s$0x0F;s$0x1F;s$0x80;AN$0x738FB71E;U ad;s$0x0F;s$0x1F;s$0x80;AN$0x8C703996;s$0x0F;s$0x1F;s$0x80;AN$0x738FC669;U ae;s$0x0F;s$0x1F;s$0x80;AN$0x8C735838;s$0x0F;s$0x1F;s$0x80;AN$0x738CA7C7;U af;s$0x0F;s$0x1F;s$0x80;AN$0x8C61D248;s$0x0F;s$0x1F;s$0x80;AN$0x739E2DB7;U ah;s$0x0F;s$0x1F;s$0x80;AN$0x8C64F0EA;s$0x0F;s$0x1F;s$0x80;AN$0x739B0F15;U ai;a4:A$8905609,D;U	ak;a5:A$8879606,D;U	ak;a6:A$8482294,D;U	ak;a7:A$8524692,D;U	ak;a8:A$8850815,D;U	ak;a9:A$8423666,D;U	ak;aa:A	L,Q;A(Q)(N*1),Q;W$16,Q;A(Q)(N*1),Q;W$4,Q;A(Q)(N*1),Q;W$20,Q;A	Q,D;U	ak;ab:A$8987399,D;U	ak;ac:A$8952984,D;U	ak;ad:A$8952703,D;U	ak;ae:A$9017202,D;U	ak;af:A$9023364,D;U	ak;ag:P Hp6(SB);U	aw;ah:A$8787396,D;U	ak;ai:A$8524527,D;U	ak;aj:A$8793884,D;ak:A	68a,H;C-16(H),Q;A	D,(N)(Q*1);W$-16,H;B	F,D;X	L,L;A$2,G;A$8757006,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
J	40(F),$0;T	av;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);B	F,D;A	68a,H;U	au;al:A	84a,Q;B(N)(Q*1),K;B	F,D
A	l1+12(FP),G
A	68a,H;B	N,F;A	76a,N;am:A$2147483648,Q;g	K,Q;AB	as;B	·_consts+264(SB),M;A(F)(M*1),M;J	M,K;AJ	ao;B	·_consts+272(SB),M;A(F)(M*1),M;I	M,M;Z	ao;C(K)(K*4),N;C(M)(N*4),Q;A	Q,Q;A(F)(Q*1),Q;I	Q,Q;AV	an;A	Q,K;U	ao;an:C(M)(N*4),M;C	8(M),M;A	M,M;R(F)(M*1),M;J	M,$1;Z	ap;ao:A	K,L;B D,(f);A L,8a;P ·gcasmFwdFn37767(SB);E 16a,D
B	m+0(FP),G
B	32(G),F;A	68a,H;A	D,L;B	G,D
A	l1+12(FP),G
U	aq;ap:B	·_consts+280(SB),L;A$8,(F)(L*1);X	L,L;aq:I	L,L;Z	ar;W$8,G;A$3,(F)(G*1);U	au;ar:W$8,G;A$2,(F)(G*1);B	·_consts+280(SB),G;A(F)(G*1),G;B	·_consts+288(SB),L;A	G,(F)(L*1);U	au;as:A	N,Q;A$2147483647,(F)(Q*1);X	L,L;A$2,G;A$9102127,M;A	N,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn10898(SB)
B	m+0(FP),F
J	40(F),$0;T	av;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);B	·_consts+288(SB),G;A$8,(D)(G*1);B	F,D;A	68a,H;U	au;at:A$1,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	av;A$1,L;X	G,G;A	G,M;A	G,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	av;B	F,D;A	68a,H;au:A	H,80(D)
d
av:
d
aw:U	aw

TEXT ·Fn613(SB),$56-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	4(L),H;A(H)(F*1),H;J	G,$2;AG	a5;I	G,G;T	a2;C	64(H),N;A(F)(N*1),N;I	N,N;Z	a0;A$-1,D;U	ah;a0:I	M,M;Z	a1;A	H,H;A(F)(H*1),F;C	82(L),G;A	F,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37915(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a8;B	32(F),G
A	l2+16(FP),F
A	F,F;A	D,(G)(F*1);I	D,D;A$-1,D;A$0,G;AE	G,D
A D,r0+24(FP)
d
a1:X	D,D
A D,r0+24(FP)
d
a2:AJ	ag;C	64(H),G;A(F)(G*1),G;I	G,G;Z	a3;A$-1,D;U	ah;a3:I	M,M;T	a4;X	D,D;U	ah;a4:A	H,G;A(F)(G*1),G;A	M,L;A	G,(F)(L*1);X	D,D
A D,r0+24(FP)
d
a5:J	G,$3;T	ab;I	M,M;T	a6;X	D,D;U	ah;a6:C	144(L),G;B(G)(F*1),G;C	136(L),N;B(F)(N*1),N;g	N,G;T	aa;C	64(H),G;A(F)(G*1),G;I	G,G;Z	aa
A	L,l0+8(FP)
A	H,44a;C	32(H),G;A(G)(F*1),L;B D,(f);A L,8a;P ·gcasmFwdFn16442(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a8;B	32(G),F;I	D,D;T	a7;A	44a,H
A	l2+16(FP),M
U	aa;a7:
A	l0+8(FP),L
C	152(L),H;A(H)(F*1),F;J	D,F;Ah	D,F;B	G,D;A	F,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11209(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;Z	a9;a8:X	D,D
A D,r0+24(FP)
d
a9:B	32(F),F;A	44a,H
A	l2+16(FP),M
aa:A	H,G;A(F)(G*1),G;A	M,L;A	G,(F)(L*1);X	D,D
A D,r0+24(FP)
d
ab:J	G,$4;T	ae;C	64(H),G;A(F)(G*1),G;I	G,G;Z	ac;A$-1,D;U	ah;ac:I	M,M;T	ad;X	D,D;U	ah;ad:C	4(M),G;A$2,(F)(G*1);A	H,G;A(G)(F*1),G;A	M,L;A	G,(F)(L*1);C	8(H),G;B(G)(F*1),G;C	8(M),L;B	G,(F)(L*1);C	16(H),G;B(G)(F*1),G;C	16(M),L;B	G,(F)(L*1);C	4(H),G;R(G)(F*1),G;C	24(M),L;R(L)(F*1),H;l$254,H;AD	H,G;r	CL,(F)(L*1);X	D,D;U	ah;ae:J	G,$5;T	ag;I	M,M;T	af;X	D,D;U	ah;af:A	H,G;A(F)(G*1),G;A	M,L;A	G,(F)(L*1);X	D,D
A D,r0+24(FP)
d
ag:A$-1,D;ah:
A D,r0+24(FP)
d

TEXT ·Fn6476(SB),$112-24
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
E l3+20(FP),H
B	32(D),F;A	80(D),M;A	M,80a;C-16(M),H;A	H,80(D);C	28(L),N;A(N)(F*1),L;A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$9223099,G;A	H,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a3;B	32(F),Q;J	D,$-1;T	a0
A	l1+12(FP),D
W$8,D;A$2,(Q)(D*1);A	80a,G;U	a7;a0:A	80a,G;C-4(G),K;A(K)(Q*1),H;C	16(H),K;A(K)(Q*1),N;I	N,N;Z	a5
A	l2+16(FP),L
C	120(L),K;A(Q)(K*1),K;I	K,K;Z	a5;C-12(G),Q;C-8(G),M;W$20,H;B	F,D;A	Q,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn6597(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	a3;I	D,D;T	a1;B	F,D
A	l3+20(FP),L
A$8646698,G;X	M,M;B D,(f);A L,8a;A G,12a;B M,16a;P ·gcasmFwdFn11970(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a3;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);A	80a,G;U	a7;a1:B	32(F),G;A	80a,H;C-12(H),M;A	M,92a;W$-8,H;A(H)(G*1),L;A	L,88a;W$28,L;l$-8,L;A(M)(G*1),G;A	G,76a;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a3;B	32(G),F;C	16(D),H;A	88a,M;A	M,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);I	M,M;Z	a2;A	D,84a;B	F,96a;C	20(D),L;B	G,D;A	76a,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);A	84a,D
B	m+0(FP),G
B	96a,F;A	88a,M;a2:
A	l1+12(FP),H
C	8(H),N;A$262,(F)(N*1);A	H,H;A	D,(F)(H*1);C(M)(D*1),H;C	20(H),H;A	H,H;r$0,(F)(H*1);A	92a,H;A(H)(F*1),L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),G
J	40(G),$0;Z	a4;a3:
d
a4:B	G,F;A	80a,G;U	a7;a5:
A	l1+12(FP),D
A	D,L;A	H,(Q)(L*1);C	4(H),L;R(Q)(L*1),L;AF$6,L;AB	a6;W$8,D;A$6,(Q)(D*1);U	a7;a6:A	H,L;n(Q)(L*1);W$8,D;A$262,(Q)(D*1);a7:A	G,80(F)
d

TEXT ·Fn663(SB),$48-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;I	G,G;Z	ag;E	L,L;g	L,$15;AM	af;AQ ·Fn663_jt43(SB),D;U(D)(L*8);s$0x0F;s$0x1F;s$0x80;AN$0x85BEF6C0;s$0x0F;s$0x1F;s$0x80;AN$0x7A41093F;U a0;s$0x0F;s$0x1F;s$0x80;AN$0x5C13FC28;s$0x0F;s$0x1F;s$0x80;AN$0xA3EC03D7;U ac;s$0x0F;s$0x1F;s$0x80;AN$0x614F150B;s$0x0F;s$0x1F;s$0x80;AN$0x9EB0EAF4;U af;s$0x0F;s$0x1F;s$0x80;AN$0x85C52EEB;s$0x0F;s$0x1F;s$0x80;AN$0x7A3AD114;U a1;s$0x0F;s$0x1F;s$0x80;AN$0x85DEF349;s$0x0F;s$0x1F;s$0x80;AN$0x7A210CB6;U a2;s$0x0F;s$0x1F;s$0x80;AN$0x5725940B;s$0x0F;s$0x1F;s$0x80;AN$0xA8DA6BF4;U a3;s$0x0F;s$0x1F;s$0x80;AN$0x57203F92;s$0x0F;s$0x1F;s$0x80;AN$0xA8DFC06D;U a4;s$0x0F;s$0x1F;s$0x80;AN$0x571D3554;s$0x0F;s$0x1F;s$0x80;AN$0xA8E2CAAB;U a5;s$0x0F;s$0x1F;s$0x80;AN$0x571725F1;s$0x0F;s$0x1F;s$0x80;AN$0xA8E8DA0E;U a6;s$0x0F;s$0x1F;s$0x80;AN$0x5711D4DE;s$0x0F;s$0x1F;s$0x80;AN$0xA8EE2B21;U a7;s$0x0F;s$0x1F;s$0x80;AN$0x5C10ECD1;s$0x0F;s$0x1F;s$0x80;AN$0xA3EF132E;U a9;s$0x0F;s$0x1F;s$0x80;AN$0x5C192B3F;s$0x0F;s$0x1F;s$0x80;AN$0xA3E6D4C0;U ab;s$0x0F;s$0x1F;s$0x80;AN$0x5C24B47D;s$0x0F;s$0x1F;s$0x80;AN$0xA3DB4B82;U ad;s$0x0F;s$0x1F;s$0x80;AN$0x5C27A38B;s$0x0F;s$0x1F;s$0x80;AN$0xA3D85C74;U ae;a0:A	G,G;A$1,(F)(G*1);X	D,D
A D,r0+16(FP)
d
a1:A	G,G;A$2,(F)(G*1);X	D,D
A D,r0+16(FP)
d
a2:A	G,G;A$10000000,(F)(G*1);X	D,D
A D,r0+16(FP)
d
a3:A	G,G;A$2,(F)(G*1);X	D,D
A D,r0+16(FP)
d
a4:A	G,G;A$250,(F)(G*1);X	D,D
A D,r0+16(FP)
d
a5:A	G,G;A$10000000,(F)(G*1);X	D,D
A D,r0+16(FP)
d
a6:A	G,G;A$1,(F)(G*1);X	D,D
A D,r0+16(FP)
d
a7:B	·_consts+24(SB),L;A(F)(L*1),L;A	L,H;R(H)(F*1),H;I	H,H;Z	a8;n	L;A	G,D;U	as;a8:A	G,D;U	aq;a9:B	·_consts+32(SB),L;R(L)(F*1),L;I	L,L;Z	aa;A	G,D;A$9373675,H;U	ap;aa:A	G,D;U	an;ab:A	G,G;A$20000000,(F)(G*1);X	D,D
A D,r0+16(FP)
d
ac:A	G,G;A$0,(F)(G*1);X	D,D
A D,r0+16(FP)
d
ad:A	G,G;A$1,(F)(G*1);X	D,D
A D,r0+16(FP)
d
ae:A	G,G;A$1088,(F)(G*1);X	D,D
A D,r0+16(FP)
d
af:A$-34,D;U	am;ag:J	L,$15;z	ah;A$-34,D;U	am;ah:E	L,G;A$1,H;u	G,H;I$62459,H;T	ak;J	L,$10;Z	aj;J	L,$11;Z	ai;A$-34,D;U	am;ai:A$17,D
A D,r0+16(FP)
d
aj:B	·_consts+24(SB),G;A(F)(G*1),L;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;U	al;ak:A$4,D
A D,r0+16(FP)
d
al:n	D
A D,r0+16(FP)
d
am:
A D,r0+16(FP)
d
an:A	G,L;r$0,(F)(L*1);t	D,G;C	1(G),D;U	am;ao:n	H;ap:A	G,M;r	BL,(F)(M*1);n	G;A	H,L;R(F)(L*1),L;I	L,L;T	ao;U	an;aq:A	G,L;r$0,(F)(L*1);t	D,G;A	G,D;U	al;ar:n	L;as:A	G,M;r	SIB,(F)(M*1);n	G;A	L,H;R(F)(H*1),H;I	H,H;T	ar;U	aq

TEXT ·Fn785(SB),$120-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-48(M),H;A	H,100a;A	H,80(D);C	28(L),H;A(H)(F*1),H;C	16(L),N;A(N)(F*1),N;A	N,96a;B	·_consts+40(SB),Q;A(Q)(F*1),Q;C-28(M),K;A	Q,(F)(K*1);W$-16,N;A	N,84a;C-4(M),Q;A	N,(F)(Q*1);C-24(M),N;C-12(M),Q;A	Q,(F)(N*1);C-32(M),N;C-8(M),Q;A	Q,(F)(N*1);W$-32,M;A	H,L;A$9211129,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;J	D,$-1;T	a0;A	76a,K;U	a6;a0:B	32(F),Q;A	76a,K;C-8(K),O;A(O)(Q*1),O;A(O)(Q*1),S;C-72(S),Y;A	Y,c;R(Q)(c*1),c;I	c,c;Z	a3;C-12(K),c;A(c)(Q*1),G;C	16(G),c;A(c)(Q*1),M;I	M,M;T	a1
A	l1+12(FP),D
W$8,D;A$2,(Q)(D*1);U	a6;a1:A	S,92a;A	Y,88a;A	96a,K;W$-12,K;A	K,K;A	Y,(Q)(K*1);A(Q)(O*1),K;n(Q)(K*1);C-68(S),K;A	K,K;B	K,104a;A(K)(Q*1),L;W$20,G;B	F,D;A	84a,H;X	N,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn22908(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),H;I	D,D;Z	a2;A	D,80a;B	104a,G;A(G)(H*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn22924(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;B	32(G),F;A	100a,H;A	H,N;A	D,(F)(N*1);B	G,D;A	88a,L;A	80a,G;A$8621706,M;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn743(SB)
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);A	76a,K;U	a6;a2:A	96a,M;W$-8,M;A	M,M;r$1,(H)(M*1);A	92a,L;W$-32,L;A	76a,G;W$-4,G;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13516(SB)
B	m+0(FP),F
J	40(F),$0;T	a4;A	76a,K;U	a6;a3:B	F,D;X	L,L;A$9048417,G;A	L,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13876(SB)
B	m+0(FP),F
J	40(F),$0;Z	a5;a4:
d
a5:A	76a,K;a6:A	K,80(F)
d

TEXT ·Fn7902(SB),$112-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
C	28(L),F;q	32(D),F;J(F),$0;Z	a0;B D,(f);P ·gcasmFwdFn11501(SB)
B	m+0(FP),G
J	40(G),$0;T	a1
d
a0:
A	G,l1+12(FP)
B D,(f);P ·gcasmFwdFn11445(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a1;A	D,84a;B	32(G),F;C	16(D),H;A$96,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,M;B	M,(F)(H*1);A	80(G),L;A	L,52a;W$-192,L;A	L,80a;A	L,80(G);B	G,D;A$32,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37028(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;A	84a,F;C	84(F),H;A	H,68a;W$20,F;A	F,76a;B	32(D),F;A	80(D),L;A	L,48a;C-208(L),H;A	H,88a;A	H,80(D);C-136(L),N;B$0,(F)(N*1);C-144(L),N;B$0,(F)(N*1);B	·_consts+296(SB),N;B(N)(F*1),N;A	H,Q;B	N,(F)(Q*1);B	·_consts+304(SB),N;B(N)(F*1),N;C-200(L),Q;B	N,(F)(Q*1);B	·_consts+312(SB),N;B(N)(F*1),N;C-192(L),Q;B	N,(F)(Q*1);B	·_consts+320(SB),N;B(N)(F*1),N;C-184(L),Q;B	N,(F)(Q*1);B	·_consts+328(SB),N;B(N)(F*1),N;C-176(L),Q;B	N,(F)(Q*1);B	·_consts+336(SB),N;B(N)(F*1),N;C-168(L),Q;B	N,(F)(Q*1);B	·_consts+344(SB),N;B(N)(F*1),N;C-160(L),Q;B	N,(F)(Q*1);B	·_consts+352(SB),N;B(N)(F*1),N;C-152(L),Q;B	N,(F)(Q*1);A	H,L;A	80a,G;A$32,M;B D,(f);A L,8a;A G,12a;B M,16a;P ·gcasmFwdFn36909(SB)
B	m+0(FP),D
A	88a,L;A	76a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn36911(SB)
B	m+0(FP),D
B	32(D),F;A	48a,H;A	H,80(D);A	76a,G;A	G,H;B	H,96a;R(H)(F*1),N;l$248,N;r	R8B,(F)(H*1);A	84a,H;W$51,H;A	H,H;R(H)(F*1),N;l$63,N;AD$64,N;r	R8B,(F)(H*1);A	52a,L;W$-160,L;A	L,60a;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn36982(SB)
B	m+0(FP),D
A	80(D),L;A	L,92a;C-176(L),F;A	F,72a;A	F,80(D);W$-80,L;A	L,64a;A	52a,G;W$-80,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn36968(SB);A	92a,L;W$-128,L;A	L,56a
B	m+0(FP),D
A	60a,G;A	64a,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn36970(SB);A	52a,G;W$-120,G
B	m+0(FP),D
A	72a,L;A	64a,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn36970(SB)
B	m+0(FP),D
A	68a,L;A	72a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn36967(SB);A	92a,L;W$-32,L
B	m+0(FP),D
A	56a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn36967(SB)
B	m+0(FP),F
B	32(F),H;A	84a,N;C	115(N),Q;A	Q,Q;R(Q)(H*1),K;A	92a,O;C-32(O),S;R(S)(H*1),S;u$7,S;X	S,K;r	R10B,(H)(Q*1);A	O,80(F);A	52a,Q;C-168(Q),K;B(K)(H*1),K;C	44(N),O;B	K,(H)(O*1);C-176(Q),K;B(K)(H*1),K;C	36(N),O;B	K,(H)(O*1);C-184(Q),K;B(K)(H*1),K;C	28(N),O;B	K,(H)(O*1);A	80a,K;A	K,O;B(O)(H*1),O;B	96a,S;B	O,(H)(S*1);C	92(N),O;B(O)(H*1),O;C	100(N),S;B(S)(H*1),S;C	108(N),Y;B(Y)(H*1),Y;A	68a,c;A	c,c;B(c)(H*1),c;C	52(N),D;A	D,D;B	c,(H)(D*1);C	76(N),c;A	c,c;B	Y,(H)(c*1);C	68(N),Y;A	Y,Y;B	S,(H)(Y*1);C	60(N),S;A	S,S;B	O,(H)(S*1);A	80(F),O;W$-4,O;A	K,(H)(O*1);X	D,D;U	a3;a1:
d
a2:W$4,D;a3:A(O)(H*1),G;W	D,G;A	G,G;r$0,(H)(G*1);A(O)(H*1),G;C(G)(D*1),G;C	1(G),G;A	G,G;r$0,(H)(G*1);A(O)(H*1),G;C(G)(D*1),G;C	2(G),G;A	G,G;r$0,(H)(G*1);A(O)(H*1),G;C(G)(D*1),G;C	3(G),G;A	G,G;r$0,(H)(G*1);J	D,$28;T	a2;A	Q,80(F)
A	l1+12(FP),D
C	8(D),G;A$262,(H)(G*1);A	D,D;A	N,(H)(D*1);C	116(N),D;r$0,(H)(D*1)
d

TEXT ·Fn7906(SB),$72-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(L),N;A(N)(F*1),L;C-12(M),N;C-8(M),Q;A	Q,(F)(N*1);A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$8635180,G;A	H,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),N;J	D,$-1;Z	a1;A	60a,Q;C-8(Q),K;A(N)(K*1),K;J	K,$96;Z	a0;B	·_consts+360(SB),Q;A(Q)(N*1),L;B	F,D;A$1,G;A$8839513,M;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11514(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;U	a4;a0:B	F,D;B D,(f);P ·gcasmFwdFn11443(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a2;B	32(G),F;C	16(D),L;A$64,(F)(L*1);C	8(D),L;B$0,(F)(L*1);A	D,L;B$94489280513,H;B	H,(F)(L*1);A	60a,L;C-4(L),H;A(H)(F*1),H;C	56(H),M;B(M)(F*1),M;C	48(H),N;B(N)(F*1),N;C	40(H),Q;B(Q)(F*1),Q;C	32(H),K;B(K)(F*1),K;C	24(H),O;B(O)(F*1),O;C	16(H),S;B(S)(F*1),S;C	8(H),Y;B(Y)(F*1),Y;A	H,H;B(H)(F*1),H;C	84(D),c;r$0,(F)(c*1)
A	l1+12(FP),c
C	8(c),G;A$262,(F)(G*1);A	c,G;A	D,(F)(G*1);C	20(D),G;B	H,(F)(G*1);C	28(D),G;B	Y,(F)(G*1);C	36(D),G;B	S,(F)(G*1);C	44(D),G;B	O,(F)(G*1);C	52(D),G;B	K,(F)(G*1);C	60(D),G;B	Q,(F)(G*1);C	68(D),G;B	N,(F)(G*1);W$76,D;B	M,(F)(D*1)
B	m+0(FP),F
U	a4;a1:B	·_consts+16(SB),G;A(G)(N*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn7880(SB)
B	m+0(FP),G
J	40(G),$0;Z	a3;a2:
d
a3:B	G,F;a4:A	60a,D;A	D,80(F)
d

TEXT ·Fn7949(SB),$88-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,60a;C-16(M),H;A	H,80(D);C	28(L),N;A(N)(F*1),L;C-12(M),N;C-8(M),Q;A	Q,(F)(N*1);A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$8635180,G;A	H,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a2;B	32(F),N;J	D,$-1;Z	a1;A	60a,Q;C-8(Q),K;A(N)(K*1),K;J	K,$64;Z	a0;B	·_consts+360(SB),Q;A(Q)(N*1),L;B	F,D;A$1,G;A$8838693,M;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11514(SB)
B	m+0(FP),F
J	40(F),$0;T	a2;U	a4;a0:B	F,D;B D,(f);P ·gcasmFwdFn11440(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a2;A	D,68a;B	32(G),F;C	16(D),H;A$32,(F)(H*1);C	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,N;B	N,(F)(H*1);C	20(D),H;A	H,64a;A	60a,H;W$-4,H;A(H)(F*1),H;A	80(G),L;A	L,56a;C-64(L),N;A	N,72a;C-272(L),N;A	N,76a;A	N,80(G);C-200(L),Q;B$0,(F)(Q*1);C-208(L),Q;B$0,(F)(Q*1);B	·_consts+296(SB),Q;B(Q)(F*1),Q;A	N,K;B	Q,(F)(K*1);B	·_consts+304(SB),Q;B(Q)(F*1),Q;C-264(L),K;B	Q,(F)(K*1);B	·_consts+312(SB),Q;B(Q)(F*1),Q;C-256(L),K;B	Q,(F)(K*1);B	·_consts+320(SB),Q;B(Q)(F*1),Q;C-248(L),K;B	Q,(F)(K*1);B	·_consts+328(SB),Q;B(Q)(F*1),Q;C-240(L),K;B	Q,(F)(K*1);B	·_consts+336(SB),Q;B(Q)(F*1),Q;C-232(L),K;B	Q,(F)(K*1);B	·_consts+344(SB),Q;B(Q)(F*1),Q;C-224(L),K;B	Q,(F)(K*1);B	·_consts+352(SB),Q;B(Q)(F*1),Q;C-216(L),K;B	Q,(F)(K*1);B	G,D;A	N,L;A	H,G;A$32,M;B D,(f);A L,8a;A G,12a;B M,16a;P ·gcasmFwdFn36909(SB)
B	m+0(FP),D
A	76a,L;A	72a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn36911(SB)
B	m+0(FP),F
B	32(F),H;A	72a,N;A	N,80(F);A	56a,Q;C-56(Q),K;B(K)(H*1),K;A	68a,O;C	28(O),S;B	K,(H)(S*1);C-48(Q),K;B(K)(H*1),K;C	36(O),S;B	K,(H)(S*1);A	N,K;R(K)(H*1),S;l$248,S;r	R12B,(H)(K*1);B(K)(H*1),K;A	64a,S;A	S,S;B	K,(H)(S*1);C-33(Q),K;R(K)(H*1),S;l$63,S;AD$64,S;r	R12B,(H)(K*1);C-40(Q),K;B(K)(H*1),K;C	44(O),S;B	K,(H)(S*1);A	80(F),K;W$-4,K;A	N,(H)(K*1);X	D,D;U	a6;a1:B	·_consts+16(SB),G;A(G)(N*1),L;B	F,D;B D,(f);A L,8a;P ·gcasmFwdFn7880(SB)
B	m+0(FP),G
J	40(G),$0;Z	a3;a2:
d
a3:B	G,F;a4:A	60a,D;A	D,80(F)
d
a5:W$4,D;a6:A(K)(H*1),G;W	D,G;A	G,G;r$0,(H)(G*1);A(K)(H*1),G;C(G)(D*1),G;C	1(G),G;A	G,G;r$0,(H)(G*1);A(K)(H*1),G;C(G)(D*1),G;C	2(G),G;A	G,G;r$0,(H)(G*1);A(K)(H*1),G;C(G)(D*1),G;C	3(G),G;A	G,G;r$0,(H)(G*1);J	D,$60;T	a5;A	Q,80(F)
A	l1+12(FP),D
A	D,G;A	O,(H)(G*1);C	52(O),G;r$0,(H)(G*1);C	4(O),G;A(G)(H*1),G;W$8,D;I$64,G;A$262,G;A$6,L;AE	L,G;A	G,(H)(D*1);U	a4

TEXT ·Fn8078(SB),$120-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),G;A	G,88a;W$-32,G;A	G,84a;C	16(L),F;q	32(D),F;A	G,80(D);A(F),L;A	L,72a;W$-56,L;A	L,80a;B D,(f);A L,8a;P ·gcasmFwdFn8039(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;B	32(G),F;A	D,H
A	l0+8(FP),N
W$28,N;A(N)(F*1),L;A	88a,M;C-16(M),N;C-8(M),Q;W$-16,M;A(H)(F*1),H;A	H,76a;A	Q,(F)(N*1);B	G,D;A$8805266,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;J	D,$-1;Z	ae;B	32(F),N;A	88a,Q;C-8(Q),K;B(K)(N*1),O;AZ	O,O;AV	ad;A	K,92a;B	O,96a;B	F,D;A	80a,L;B D,(f);A L,8a;P ·gcasmFwdFn8039(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;B	32(G),F;A	D,H;A	72a,M;W$-36,M;A	M,M;B	M,104a;A(M)(F*1),N;A(H)(F*1),L;J	N,$-1;Z	a3;B	·_consts+368(SB),H;C(N)(N*2),N;u$2,N;W(F)(H*1),N;C	20(L),H;C	8(L),Q;R(Q)(F*1),Q;W$4,N;A(H)(F*1),H;AF$2,Q;AB	a1;I	H,H;Z	a0;C	16(L),Q;A(F)(Q*1),Q;W$8,Q;X	D,D;U	as;a0:A	N,H;A$0,(F)(H*1);U	am;a1:I	H,H;Z	a2;C	16(L),Q;A(F)(Q*1),Q;W$8,Q;X	D,D;U	ao;a2:A	N,H;A$0,(F)(H*1);U	am;a3:B	G,D;A	80a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn8050(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),F;U	a6;a4:
d
a5:B	F,D;B	N,F;a6:A	92a,N;B(F)(N*1),Q;AQ-1(Q),K;B	K,(F)(N*1);AZ	Q,Q;AJ	a7;A	80a,L;B D,(f);A L,8a;P ·gcasmFwdFn8039(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a4;B	32(G),F;A	D,H;A(H)(F*1),F;B	G,D;A	80a,L;A	F,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn8079(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;B	32(F),N;I	D,D;Z	a5;B	96a,O;U	ad;a7:B	104a,N;A(F)(N*1),Q;J	Q,$-1;T	a8;A	76a,L;A	80a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn8050(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),F;B	104a,N;A(N)(F*1),Q;a8:B	·_consts+368(SB),N;A	76a,K;C	20(K),O;C(Q)(Q*2),Q;u$2,Q;W(F)(N*1),Q;C	4(Q),N;A	N,N;C	8(K),Q;A(F)(Q*1),Q;l$4,Q;A(F)(O*1),O;A(F)(N*1),N;I	Q,Q;T	a9;J	N,O;AB	ah;C	16(K),S;A	N,Y;u$5,Y;W(F)(S*1),Y;C	8(Y),S;U	al;a9:J	N,O;AB	aa;C	16(K),S;A	N,Y;u$4,Y;W(F)(S*1),Y;C	8(Y),S;U	ag;aa:A$3,G;ab:J	G,$3;Z	ac;B	D,F;U	ae;ac:B	96a,O;B	F,N;B	D,F;ad:A	84a,H;A	H,Q;B	O,(N)(Q*1);B	·_consts+376(SB),Q;A(Q)(N*1),L;B	F,D;X	G,G;A$8961224,M;B D,(f);A L,8a;B G,16a;A M,24a;A H,28a;P ·gcasmFwdFn11991(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	a4;ae:A	88a,D;A	D,80(F)
d
af:W$16,S;ag:A	S,Y;R(Y)(F*1),Y;I	Y,Y;T	ah;n	N;J	O,N;T	af;A$3,G;U	ab;ah:J	N,O;A$2,S;A$3,Y;CMOVLCC	Y,S;I	Q,Q;Z	ai;A	S,G;U	ab;ai:J	N,O;AH	aj;A	S,G;U	ab;aj:C	16(K),Q;u$5,N;W(F)(Q*1),N;W$24,N;A(F)(N*1),N;I	N,N;A$2,G;A$1,N;AE	N,G;U	ab;ak:W$32,S;al:A	S,Y;R(Y)(F*1),Y;I	Y,Y;T	ah;n	N;J	O,N;T	ak;A$3,G;U	ab;am:B	G,D;A	L,G;A	80a,L;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn8051(SB);E 16a,D
B	m+0(FP),D
J	40(D),$0;T	a4;B	32(D),F;U	a6;an:W$32,Q;A	K,D;ao:A	Q,K;R(K)(F*1),K;I	K,K;T	ap;C	1(D),K;J	H,K;T	an;U	aq;ap:A	N,H;A	D,(F)(H*1);U	am;aq:A	H,D;U	ap;ar:W$16,Q;A	K,D;as:A	Q,K;R(K)(F*1),K;I	K,K;T	ap;C	1(D),K;J	H,K;T	ar;U	aq

TEXT ·Fn817(SB),$112-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,76a;C-8224(M),H;A	H,80(D);C-8209(M),N;A	N,92a;r$0,(F)(N*1);C	28(L),N;A(N)(F*1),L;A	H,N;C-4(M),Q;A	Q,(F)(N*1);C-8220(M),N;C-8(M),Q;A	Q,(F)(N*1);C-8216(M),N;C-8209(M),Q;A	Q,(F)(N*1);A$9136247,G;A	H,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;T	a3;B	32(F),K;A	92a,O;R(K)(O*1),O;B	·_consts+48(SB),S;A	76a,Y;C(S)(Y*1),S;C-8224(S),S;A	S,S;B	·_consts+56(SB),c;A(c)(K*1),c;A(S)(K*1),G;I	O,O;A$8,H;A$9,K;AE	K,H;I	c,c;T	a0;A	G,72a;A	H,84a;B	F,D;B D,(f);P ·gcasmFwdFn11243(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a4;B	32(G),F;q	·_consts+56(SB),F;A	D,(F);A	72a,G
B	m+0(FP),F
A	84a,H;A	D,c;a0:B	F,D;X	L,L;A$9137603,M;A	L,N;A	c,Q;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;P ·gcasmFwdFn863(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;T	a1;B	32(F),D
A	l1+12(FP),G
W$8,G;A$2,(D)(G*1);U	a3;a1:A	D,88a;B	F,D;B D,(f);P ·gcasmFwdFn13254(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a4;B	32(G),F
A	l1+12(FP),H
C	8(H),M;A$775,(F)(M*1);A	H,H;A	D,(F)(H*1);A	D,L;B	G,D;B D,(f);A L,8a;P ·gcasmFwdFn13263(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;A	76a,L;W$-8208,L;A	L,80a;X	G,G;A$8192,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB)
B	m+0(FP),D
A	88a,L;A	80a,G;A$8191,M;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11221(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;Z	a2;B	32(F),H;X	D,D;U	a6;a2:B	F,D;A	88a,L;A$3,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11207(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;a3:A	76a,D;A	D,80(F)
d
a4:
d
a5:B	32(F),H;B	96a,D;INCQ	D;a6:q	·_consts+64(SB),H;J(H),$0;T	a7;B	D,96a
A	l1+12(FP),L
B	D,G;A	80a,M;B	F,D;B D,(f);A L,8a;B G,16a;A M,24a;P ·gcasmFwdFn11563(SB)
B	m+0(FP),D
J	40(D),$0;T	a4;A	88a,L;A	80a,G;A$8191,M;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11221(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a4;I	D,D;T	a5;U	a2;a7:B	F,D;A	88a,L;A$3,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11207(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a4;U	a3

TEXT ·Fn8217(SB),$72-12
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),F;C	96(L),H;A(H)(F*1),G;A	G,48a;C	48(G),H;INCQ(F)(H*1);C	24(G),H;C	68(G),M;A	M,44a;B(F)(H*1),H;B	H,56a;a0:C	16(G),N;A	N,52a;A(N)(F*1),Q;I	Q,Q;Z	a3;C	4(Q),K;A(F)(K*1),K;AF$6,K;AH	a2;A	Q,O;A(F)(O*1),S;C-1(S),Y;A	Y,(F)(O*1);J	S,$1;T	a2;AF$7,K;AB	a1;A	Q,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	48a,G
A	l0+8(FP),L
B	56a,H;A	44a,M;A	52a,N;U	a2;a1:A	Q,L;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),F;A	48a,G
A	l0+8(FP),L
B	56a,H;A	44a,M;A	52a,N;a2:A$0,(F)(N*1);a3:C	40(G),Q;A(Q)(F*1),Q;I	Q,Q;Z	a5;A	Q,L;A	M,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11240(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	ac;B	32(F),H;I	D,D;Z	a4;B	F,D;A	48a,G
A	l0+8(FP),L
A	44a,M;A	52a,N;B	H,F;B	56a,H;U	a6;a4:B	F,D;A	48a,G
A	l0+8(FP),L
A	44a,M;A	52a,N;B	H,F;B	56a,H;a5:A	M,Q;r$0,(F)(Q*1);a6:AF$12,H;AB	a7;A	M,Q;R(F)(Q*1),Q;J	Q,$46;T	a7;C	69(G),Q;R(F)(Q*1),Q;I	Q,Q;Z	a0;J	Q,$46;T	a7;C	70(G),Q;R(F)(Q*1),Q;I	Q,Q;Z	a0;a7:A(F)(N*1),G;I	G,G;Z	aa;C	4(G),H;A(F)(H*1),H;AF$6,H;AH	a9;A	G,M;A(F)(M*1),Q;C-1(Q),K;A	K,(F)(M*1);J	Q,$1;T	a9;AF$7,H;AB	a8;A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),L
A	52a,N;U	a9;a8:A	G,L;B D,(f);A L,8a;P ·gcasmFwdFn11415(SB)
B	m+0(FP),D
J	40(D),$0;T	ac;B	32(D),F
A	l0+8(FP),L
A	52a,N;a9:A$0,(F)(N*1);aa:C	88(L),G;R(G)(F*1),F;I	F,F;Z	ab;A	G,52a;W$80,L;B D,(f);A L,8a;P ·gcasmFwdFn13803(SB)
B	m+0(FP),G
J	40(G),$0;T	ac;B	32(G),D;A	52a,G;A$0,(D)(G*1);ab:
d
ac:
d

TEXT ·Fn8455(SB),$80-28
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;B	·_consts+384(SB),H;A(F)(H*1),H;B	·_consts+392(SB),N;A	H,(F)(N*1);C-88(L),H;A	H,H;A(H)(F*1),N;I	N,N;Z	a0;C-84(L),N;A	N,N;A(N)(F*1),Q;I	Q,Q;AV	a0
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
B	H,64a;B	N,56a;B	·_consts+392(SB),Q;A(F)(Q*1),Q;X	K,K;A$-1,O;U	a3;a0:B	·_consts+384(SB),H;A(F)(H*1),H;A	G,G;A	H,(F)(G*1);B	·_consts+392(SB),G;A(F)(G*1),G;A	M,M;t	H,G;Aj$4,G;A	G,(F)(M*1);B D,(f);A L,8a;P ·gcasmFwdFn13540(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a1
A D,r0+24(FP)
d
a1:X	D,D
A D,r0+24(FP)
d
a2:W$40,K;A	Q,O;A	S,Q;a3:A	K,48a;A	O,44a;A(F)(H*1),S;C(K)(S*1),Y;C	17(Y),Y;A	Y,Y;R(F)(Y*1),Y;I	Y,Y;Z	a5;B	·_consts+400(SB),Y;A(F)(Y*1),Y;J	Y,Q;T	a4;A	S,40a;A$28090392,L;B D,(f);A L,8a;P ·gcasmFwdFn13218(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;B	·_consts+392(SB),G;A(F)(G*1),Q
A	l1+12(FP),G
A	l0+8(FP),L
B	64a,H
A	l2+16(FP),M
B	56a,N;A	48a,K;A	44a,O;A	40a,S;a4:C(K)(S*1),Y;C	8(Y),Y;A	Y,Y;A(Y)(F*1),Y;C(K)(S*1),c;C	12(c),c;A	c,c;A(c)(F*1),c;C(K)(S*1),S;C	16(S),S;A	S,S;A(S)(F*1),S;C	8(Q),L;A	S,(F)(L*1);C	4(Q),L;A	c,(F)(L*1);A	Q,c;A	Y,(F)(c*1);B	·_consts+392(SB),Y;A(F)(Y*1),Q;W$16,Q;A	Q,(F)(Y*1);A(F)(H*1),S
A	l0+8(FP),L
a5:W	K,S;A	S,S;B	·_consts+400(SB),Y;A(F)(Y*1),Y;A(F)(S*1),S;J	Y,Q;T	a6;A	S,52a;A$28090392,L;B D,(f);A L,8a;P ·gcasmFwdFn13218(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;B	·_consts+392(SB),G;A(F)(G*1),Q
A	l1+12(FP),G
A	l0+8(FP),L
B	64a,H
A	l2+16(FP),M
B	56a,N;A	48a,K;A	44a,O;A	52a,S;a6:C	8(Q),Y;A$776,(F)(Y*1);A	Q,Q;A	S,(F)(Q*1);B	·_consts+392(SB),Q;A(F)(Q*1),S;W$16,S;A	S,(F)(Q*1);C	1(O),Q;A(F)(N*1),O;J	O,Q;AG	a2;U	a0

TEXT ·Fn8518(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),G;C	24(L),F;A	F,68a;A(F)(G*1),F;C	16(L),H;A(H)(G*1),G;NOTL	G;v$30,G;l$1,G;t	G,F;u$4,F;C	136(F),L;B D,(f);A L,8a;P ·gcasmFwdFn11462(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a3;A	D,64a;A	D,L;A$88,M;B	G,D;X	G,G;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);A	64a,L;W$88,L;A	L,60a
B	m+0(FP),D
A	l0+8(FP),G
B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13598(SB)
B	m+0(FP),D
J	40(D),$0;T	a3;B	32(D),F;A	64a,L;C	112(L),N;A$0,(F)(N*1);A	68a,N;A(N)(F*1),N;I	N,N;Z	a4
A	l0+8(FP),Q
C	19(Q),K;R(K)(F*1),K;AF$1,K;AB	a0;C	216(Q),K;A(K)(F*1),K;I	K,K;T	a1;a0:C	32(Q),K;U	a2;a1:B	·_consts+208(SB),O;A(O)(F*1),O;W	K,O;A	O,O;A(O)(F*1),K;a2:A	K,K;A(K)(F*1),K;A	N,O;u$4,N;A	Q,S;R(S)(F*1),S;C	120(L),Y;W	K,N;J	S,$1;T	ao;A	O,S;l$3,O;I	O,O;T	am;U	ai;a3:X	D,D
A D,r0+16(FP)
d
a4:X	G,G;A$6554,M;A	G,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn13253(SB)
B	m+0(FP),D
J	40(D),$0;T	a3;B	32(D),F;B	·_consts+408(SB),H;A(F)(H*1),H
A	l0+8(FP),L
A	L,G;U	a6;a5:A	N,L;a6:J	L,H;Z	a7;C	8(L),N;A(N)(F*1),N;I	N,N;T	a5;B	D,F;A	64a,L;U	ag;a7:J	G,H;T	a8;B	D,F;A	64a,L;U	ag;a8:C	48(G),L;A$8829535,G;A$7,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;A	D,N;A(N)(H*1),N;C	12(N),Q;A(Q)(H*1),Q;B	·_consts+408(SB),K;A(H)(K*1),K;J	K,Q;Z	a9;A	64a,L;C	80(L),M;A	N,(H)(M*1);U	aa;a9:A	64a,L;C	80(L),M;A(M)(H*1),M;I	M,M;Z	ab;aa:C	72(L),M;B(M)(H*1),M;Am$3,M;U	af;ab:
A	l0+8(FP),M
W$288,M;A(M)(H*1),M;I	M,M;Z	ag;A	M,N;A(N)(H*1),N;I	N,N;T	ac;C	4(M),N;A(N)(H*1),N;I	N,N;Z	ad;ac:C	72(L),N;Am$1,(H)(N*1);ad:C	8(M),N;A(N)(H*1),N;I	N,N;Z	ae;C	72(L),N;Am$2,(H)(N*1);ae:W$12,M;A(M)(H*1),M;I	M,M;Z	ag;C	72(L),N;B(N)(H*1),M;af:C	72(L),N;Am$4,M;B	M,(H)(N*1);ag:
A	l1+12(FP),G
I	G,G;Z	ah;W$-88,G;B	F,D;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn8478(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a3;ah:A	60a,D
A D,r0+16(FP)
d
ai:C-1(S),O;l$268435455,O;J	O,$3;AB	ak;U	a4;aj:W$64,Y;ak:C	8(K),O;B(O)(F*1),O;C	8(Y),S;B	O,(F)(S*1);A	K,O;B(O)(F*1),O;A	Y,S;B	O,(F)(S*1);C	24(K),O;A	O,O;B(O)(F*1),O;C	24(Y),S;A	S,S;B	O,(F)(S*1);C	16(K),O;A	O,O;B(O)(F*1),O;C	16(Y),S;A	S,S;B	O,(F)(S*1);C	40(K),O;A	O,O;B(O)(F*1),O;C	40(Y),S;A	S,S;B	O,(F)(S*1);C	32(K),O;A	O,O;B(O)(F*1),O;C	32(Y),S;A	S,S;B	O,(F)(S*1);C	48(K),O;A	O,O;B(O)(F*1),O;C	48(Y),S;A	S,S;B	O,(F)(S*1);C	56(K),O;A	O,O;B(O)(F*1),O;C	56(Y),S;A	S,S;B	O,(F)(S*1);W$64,K;J	K,N;T	aj;U	a4;al:y	O;am:C	8(K),c;B(c)(F*1),c;C	8(Y),G;B	c,(F)(G*1);A	K,c;B(c)(F*1),c;A	Y,G;B	c,(F)(G*1);W$16,Y;W$16,K;J	O,$1;T	al;U	ai;an:W$16,Y;ao:C	4(K),O;A	O,O;A(O)(F*1),O;A	K,S;A(S)(F*1),S;C	8(K),c;A	c,c;A(c)(F*1),c;C	8(Y),G;A	G,G;A	c,(F)(G*1);C	4(Y),G;A	G,G;A	O,(F)(G*1);A	Y,O;A	S,(F)(O*1);I$65280,c;Z	ap;A	S,O;n(F)(O*1);ap:C	12(K),O;A	O,O;A(O)(F*1),O;C	12(Y),S;A	S,S;A	O,(F)(S*1);W$16,K;J	K,N;T	an;U	a4

TEXT ·Fn8742(SB),$96-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	28(L),H;A(F)(H*1),H;J	H,$1;T	a4
A	G,l1+12(FP)
C	56(L),H;R(F)(H*1),H;W$48,L;A	L,80a;J	H,$6;T	a0;A	L,H;A(H)(F*1),H;U	a1;a0:A$1,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a6;I	D,D;Z	a3;B	32(F),G;A	D,H;B	G,F
B	m+0(FP),D
a1:C	16(H),G;A(G)(F*1),G;A	G,64a;C	20(H),L;A	L,76a;B D,(f);A L,8a;P ·gcasmFwdFn37997(SB);E 16a,D;A	64a,G;J	D,G;T	a2
B	m+0(FP),D
B	32(D),F;A$-264,G;U	a8;a2:
B	m+0(FP),F
a3:B	F,D;A$9,G;A$1,F;A$16,L;A	80a,H;U	a5;a4:A$1,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;A$1,G;X	F,F;X	L,L;X	H,H;a5:X	M,M;A	H,N;A	L,H;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a6
d
a6:
d
a7:C	12(M),G;B	F,D;B	H,F;a8:A	G,84a;B	·_consts+416(SB),H;W	G,H;B	·_consts+424(SB),M;W	G,M;A(M)(F*1),L;A	L,68a;A(H)(F*1),F;A	F,72a;A	76a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D;I	D,D;Z	a9
B	m+0(FP),D
A	72a,L;A	76a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37990(SB);E 16a,D
B	m+0(FP),F
B	32(F),H;I	D,D;Z	aa;A	84a,M;J	M,$-12;T	a7;X	D,D;U	ab;a9:
B	m+0(FP),D
B	32(D),H;aa:B	·_consts+432(SB),D;A	72a,G;A	G,(H)(D*1);B	·_consts+440(SB),D;A	68a,G;A	G,(H)(D*1);B	·_consts+448(SB),D;A$28119968,(H)(D*1);B	·_consts+456(SB),D;A	84a,G;W	G,D;A(D)(H*1),D;B	·_consts+464(SB),G;A	D,(H)(G*1);A$28119956,D;ab:I	D,D;T	ac
A	l1+12(FP),D
W$8,D;A$2,(H)(D*1)
d
ac:W$8,D;q	H,D;E(D),D
A	l1+12(FP),G
C	8(G),F;A$4,(H)(F*1);A	G,G;B	D,(H)(G*1)
d

TEXT ·Fn8930(SB),$120-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),H;C-528(H),M;A	M,80(D);C	60(G),N;A(N)(F*1),F;I	F,F;T	a0;X	G,G;U	ad;a0:
B	D,m+0(FP)
A	L,l0+8(FP)
A	G,l1+12(FP)
A	H,84a;A	M,96a;A	N,108a;A	F,92a;C	82(G),L;A$9510940,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn37992(SB);E 16a,D
B	m+0(FP),F
B	32(F),H
A	l1+12(FP),M
C(M)(D*1),N;C	82(N),N;A	N,Q;R(Q)(H*1),Q;I	Q,Q;A$0,Q;AE	N,Q;I	Q,Q;T	a1;X	D,D;U	aa;a1:A	84a,G;C-512(G),N;A	N,104a;r$0,(H)(N*1);W$-512,G;A	G,100a;B	F,D;A	92a,L;A$511,M;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11221(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ab;B	32(F),S;I	D,D;T	a2;X	D,D;U	a7;a2:A	104a,N;R(S)(N*1),Q;W$-48,Q;R	R9B,Q;J	Q,$9;AM	a3;A	84a,Q;C-511(Q),K;R(K)(S*1),K;W$-48,K;R	R10B,K;J	K,$9;AM	a3;C-510(Q),K;R(K)(S*1),K;W$-48,K;R	R10B,K;J	K,$9;AM	a3;C-509(Q),K;R(K)(S*1),K;J	K,$32;Z	a4;a3:B	F,D;A	92a,L;A	100a,G;A$511,M;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;P ·gcasmFwdFn11221(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ab;B	32(F),S;I	D,D;T	a2;X	D,D;U	a7;a4:B	F,D;A	100a,L;X	G,G;A$10,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn37981(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	ab;J	D,$226;T	a5;X	D,D;U	aa;a5:J	D,$250;T	a6;X	D,D;U	aa;a6:B	32(F),S;a7:
A	l1+12(FP),Y
W$116,Y;A(Y)(S*1),Y;I	Y,Y;Z	a8;W$20,Y;A(Y)(S*1),Y;U	a9;a8:X	Y,Y;a9:A	96a,O;A	O,c;A	D,(S)(c*1);A	84a,c;W$-524,c;B	F,D;A	100a,F;A	F,(S)(c*1)
A	l0+8(FP),L
A	Y,G;A$8,M;A$2,H;A$1,N;A$60,Q;A$8609382,K;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;A O,36a;P ·gcasmFwdFn11192(SB)
B	m+0(FP),D
J	40(D),$0;T	ab;B	D,F;A$-1,D;aa:A	D,88a;B	F,D;A	92a,L;A$9835661,G;A$6,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11217(SB);E 24a,D
B	m+0(FP),D
J	40(D),$0;T	ab;A	92a,L;A$3,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11207(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;Z	ac;ab:X	D,D
A D,r0+16(FP)
d
ac:B	32(F),G;A	108a,L;A$0,(G)(L*1);B	F,D;A	84a,H;A	88a,G;ad:A	H,80(D);A	G,D
A D,r0+16(FP)
d

TEXT ·Fn9071(SB),$80-20
V
B m+0(FP),D
E l0+8(FP),L
B	32(D),F;A	L,H;R(H)(F*1),H;I	H,H;Z	a2;C	166(L),H;R(H)(F*1),N;I	N,N;Z	a1;C	264(L),N;R(N)(F*1),Q;I	Q,Q;Z	a0;C	49(L),Q;R(Q)(F*1),Q;I	Q,Q;Z	a8;C	52(L),K;R(K)(F*1),K;I	K,K;Z	a8;C	53(L),O;U	a5;a0:A$1,D;U	a3;a1:A$1,D;U	a3;a2:A$1,D;a3:
A D,r0+16(FP)
d
a4:y	K;W$3,O;a5:C	1(O),S;A	S,S;R(S)(F*1),S;J	S,Q;T	a6;C	2(O),S;A	S,S;R(S)(F*1),S;J	S,$1;Z	a7;a6:J	K,$1;T	a4;U	a8;a7:C	24(L),K;r$1,(F)(K*1);A	O,K;R(K)(F*1),K;C	25(L),O;r	R10B,(F)(O*1);a8:C	24(L),K;R(K)(F*1),O;I	O,O;T	ae;C	2(L),O;R(O)(F*1),O;I	O,O;Z	ab;C	101(L),S;R(S)(F*1),S;I	S,S;Z	ab;C	103(L),Y;U	aa;a9:y	S;W$2,Y;aa:C-1(Y),c;A	c,c;R(c)(F*1),c;J	c,O;Z	ad;J	S,$1;T	a9;ab:C	50(L),K;R(K)(F*1),K;I	K,K;Z	ac;I	Q,Q;Z	ae;C	51(L),Q;R(Q)(F*1),Q;I	Q,Q;T	ae;A$1,D;U	a3;ac:A$1,D;U	a3;ad:r$1,(F)(K*1);A	Y,Q;R(Q)(F*1),Q;C	25(L),K;r	R9B,(F)(K*1);ae:C	3(L),Q;A	80(D),K;A	96(D),O;A	K,S;t	O,K;R(Q)(F*1),O;J	K,$65536;AV	af
B	D,m+0(FP)
C-32(S),K;A	K,80(D);C	101(L),K;R(K)(F*1),K;I	K,K;Z	ah;X	G,G;U	ar;af:P Hp6(SB);ag:AR	D,D;U	ag;ah:C	52(L),H;R(H)(F*1),N;I	N,N;Z	ai
A	L,l0+8(FP)
A	H,68a;A	O,64a;C	54(L),Q;X	G,G;U	an;ai:A$1,G;aj:W$32,80(D);I	G,G;Z	ak;A$1,D;U	a3;ak:C	1(L),G;R(F)(G*1),G;I	G,G;Z	al;C	20(L),G;n(F)(G*1);al:X	D,D;U	a3;am:W$3,Q;A	K,G;an:A	Q,K;R(K)(F*1),K;J	K,O;T	ao;A	Q,56a;A	G,60a;C-1(Q),H;A	H,H;R(H)(F*1),G;A$1,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn9072(SB);E 24a,D
B	m+0(FP),F
B	32(F),H;I	D,D;Z	ap;A	68a,Q;R(Q)(H*1),N;B	F,D;A	60a,G
A	l0+8(FP),L
A	56a,Q;A	64a,O;B	H,F;A	68a,H;ao:C	1(G),K;J	N,K;AM	am;U	ai;ap:B	F,D
A	l0+8(FP),L
X	G,G;B	H,F;U	aj;aq:A	S,G;ar:C(L)(G*2),S;C	103(S),S;A	S,S;R(S)(F*1),S;C(L)(G*2),Y;C	102(Y),Y;J	S,O;T	b2;A	Y,S;R(Q)(F*1),Y;R(S)(F*1),S;J	Y,O;T	av;C	8(L),Y;A(Y)(F*1),c;I	c,c;Z	as;C	12(L),c;A(c)(F*1),c;I	c,c;T	av;as:R(H)(F*1),c;I	c,c;Z	av;C	176(L),M;U	au;at:y	c;W$12,M;au:C-8(M),D;A	D,D;R(D)(F*1),D;J	D,S;Z	aw;J	c,$1;T	at
B	m+0(FP),D
av:C	16(L),Y;A(Y)(F*1),Y;I	Y,Y;Z	ay;C	20(L),Y;A(Y)(F*1),Y;I	Y,Y;T	b2;U	ay;aw:C-4(M),c;A	c,c;B(F)(c*1),c;B	c,(F)(Y*1);C	16(L),Y;A(Y)(F*1),Y;I	Y,Y;T	ax
B	m+0(FP),D
U	ay;ax:C	20(L),Y;A(Y)(F*1),Y;I	Y,Y;T	b3
B	m+0(FP),D
ay:R(N)(F*1),Y;I	Y,Y;Z	b2;C	267(L),c;U	b0;az:y	Y;W$3,c;b0:C-2(c),M;A	M,M;R(M)(F*1),M;J	M,S;Z	b1;J	Y,$1;T	az;U	b2;b1:A	c,S;R(S)(F*1),S;C	20(L),Y;A	S,(F)(Y*1);C-1(c),S;A	S,S;R(S)(F*1),S;C	16(L),Y;A	S,(F)(Y*1);C	8(L),S;A(S)(F*1),S;I	S,S;Z	b2;C	12(L),S;A(S)(F*1),S;I	S,S;T	b4;b2:C	1(G),S;J	K,S;T	aq;U	ah;b3:
B	m+0(FP),D
X	G,G;U	aj;b4:X	G,G;U	aj

TEXT ·Fn9224(SB),$88-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;C	28(L),Q;A(F)(Q*1),Q;J	Q,$1;T	a7;C	56(L),Q;R(Q)(F*1),Q;C	48(L),K;J	Q,$7;T	a6
A	G,l1+12(FP)
A	K,H;B	·_consts+56(SB),N;A(N)(F*1),N;A(H)(F*1),L;A	L,64a;I	N,N;T	a0;B D,(f);P ·gcasmFwdFn11243(SB);E 8a,D
B	m+0(FP),G
J	40(G),$0;T	a9;B	32(G),F;q	·_consts+56(SB),F;A	D,(F);A	64a,L;A	D,N;B	G,D;a0:A	N,68a;A$8783558,G;A$6,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);E 24a,D;I	D,D;T	a1
B	m+0(FP),F
U	a3;a1:
B	m+0(FP),F
B	32(F),H;C	8(D),N;R(N)(H*1),N;J	N,$10;T	a2;A	D,Q;A(Q)(H*1),D;C	16(D),Q;R(Q)(H*1),N;W$8,D;a2:R	R8B,N;J	N,$7;T	a3;A	D,N;B	N,72a;A(N)(H*1),L;B	F,D;A$8969280,G;A$10,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);E 24a,D;I	D,D;T	a5
B	m+0(FP),D
B	32(D),F;B	72a,H;A(H)(F*1),L;A$8912406,G;A$11,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);E 24a,D;I	D,D;T	a5
B	m+0(FP),D
B	32(D),F;B	72a,H;A(H)(F*1),L;A$8663540,G;A$13,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn13251(SB);E 24a,D;I	D,D;T	a5
B	m+0(FP),F
a3:B	F,D;A	68a,L;A	64a,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn9216(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a9;J	D,$-1;Z	a4;B	32(F),D;A	68a,G;W$24,G;A(G)(D*1),F
A	l1+12(FP),L
C	8(L),H;A$265,(D)(H*1);A	L,L;A	F,(D)(L*1);A(D)(G*1),G;n(D)(G*1);a4:
d
a5:
B	m+0(FP),D
A$8448485,L;X	G,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13880(SB)
B	m+0(FP),F
J	40(F),$0;T	a9
d
a6:A$9,G;A$1,F;A$6,L;U	a8;a7:A$1,L;A	L,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	a9;A$1,G;X	F,F;X	L,L;X	K,K;a8:X	M,M;A	L,H;A	K,N;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a9
d
a9:
d

TEXT ·Fn9264(SB),$88-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),Q;A	Q,76a;C-16(Q),K;A	K,80(D);C	28(L),O;A(O)(F*1),O;C-3(O),S;J	S,$-3;z	ag;C	56(L),S;R(S)(F*1),S;C	48(L),Y;J	S,$6;Z	a2;J	S,$7;T	a0;A	Y,S;A(F)(S*1),S;X	H,H;U	a4;a0:
A	L,l0+8(FP)
A	G,l1+12(FP)
A	K,72a;A	O,64a;A	Y,68a;A	Y,L;A$1,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	aj;I	D,D;Z	a1;B	32(F),Q
A	l1+12(FP),G
A	l0+8(FP),L
A	72a,K;A	64a,O;B	Q,F;A	D,S
B	m+0(FP),D
A	76a,Q;U	a3;a1:B	F,D;A$9,G;A$1,F;A$26,L;A	68a,Y;U	ah;a2:A	Y,S;A(F)(S*1),S;a3:A	S,H;X	S,S;a4:J	O,$1;Z	a6;C	72(L),O;R(F)(O*1),O;C	64(L),Y;J	O,$7;T	a5;A	Y,N;A(F)(N*1),N;I	N,N;Z	a6;I	H,H;T	a7;A$1,L;A$8751173,G;X	M,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11510(SB)
B	m+0(FP),F
J	40(F),$0;T	aj;U	ai;a5:J	O,$1;T	af;a6:I	S,S;Z	a8;B	·_consts+80(SB),N;A(F)(N*1),H;A	S,N;a7:A	H,L;A	G,M;A	N,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn9263(SB)
B	m+0(FP),F
J	40(F),$0;T	aj;U	ai;a8:B	·_consts+472(SB),H;A(F)(H*1),H;I	H,H;T	a9;X	H,H;U	ae;a9:C	12(H),M;A(F)(M*1),M;A	M,N;R(F)(N*1),N;J	N,$1;Z	ab;A	H,H;A(F)(H*1),H;C	24(H),O;R(F)(O*1),O;l$252,O;J	O,$204;T	aa;B	·_consts+480(SB),O;A(F)(O*1),O;W$16,H;A(F)(H*1),H;C(O)(H*4),H;A	H,H;A(F)(H*1),M;A	M,H;R(F)(H*1),N;aa:J	N,$1;T	ac;ab:C	8(M),H;A(F)(H*1),H;W$20,H;U	ae;ac:J	N,$2;T	ad;C	8(M),H;A(F)(H*1),H;C	20(H),M;I	H,H;A$8749315,H;AE	M,H;U	ae;ad:X	H,H;ae:A	K,M;A	H,(F)(M*1);A$8757823,L;A	K,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn13878(SB)
B	m+0(FP),F
J	40(F),$0;T	aj;U	ai;af:A$9,G;A$2,F;A$7,L;U	ah;ag:A$1,L;A$2,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	aj;A$1,G;X	F,F;X	L,L;X	Y,Y;ah:X	M,M;A	L,H;A	Y,N;A	G,L;A	F,G;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	aj;ai:A	76a,D;A	D,80(F)
d
aj:
d

TEXT ·Fn9481(SB),$96-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
A	80(D),L;A	96(D),F;A	L,H;t	F,H;J	H,$65536;AK	a0;P Hp6(SB);U	a5;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	L,72a;B	32(D),F;B	F,80a;C-384(L),F;A	F,80(D);W$-376,L;A	L,76a;X	G,G;A$376,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp17(SB);B	80a,F;q	·_consts+488(SB),F;E(F),F
B	m+0(FP),D
B	64(D),H;g	H,F;z	a4;B	56(D),H;w$4,F;B(H)(F*1),N;B	8(H)(F*1),F;B	Ty10(SB),L;g	N,L;T	a3;B(F),H;A$8885954,L;A$16,G;A$1,M;k$-40;P	H;k$40
B	m+0(FP),H
J	40(H),$0;T	a1;B	32(H),F;A	72a,N;C-16(N),Q;A$0,(F)(Q*1);C-96(N),Q;A$23768808,(F)(Q*1);W$-372,N;A	D,(F)(N*1);B	H,D;A	76a,L;X	G,G;A$536879136,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11597(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a1;B	32(F),H;B	H,80a;B	·_consts+496(SB),N;A	D,(H)(N*1);C	292(D),N;A$7345,(H)(N*1);C	280(D),N;A$28080528,(H)(N*1);B	F,D;A$28080528,L;A$23768808,G;A$104,M;B D,(f);A L,8a;A G,12a;A M,16a;P Hp71(SB);B	·_consts+504(SB),F;B	80a,H;A$7346,(H)(F*1);B	·_consts+512(SB),F;A$7347,(H)(F*1);B	·_consts+520(SB),F;A$16,(H)(F*1);B	·_consts+528(SB),F;A$207,(H)(F*1);B	·_consts+536(SB),F;A$0,(H)(F*1)
B	m+0(FP),D
A$9193567,L;A$14,G;A$1,M;A$1,H
A	l1+12(FP),N
B D,(f);A L,8a;A G,12a;B M,16a;A H,24a;A N,28a;P ·gcasmFwdFn11936(SB);E 32a,D
B	m+0(FP),D
J	40(D),$0;T	a1;A$9249777,L;A$10,G;A$6,M;A$1,H
A	l1+12(FP),N
B D,(f);A L,8a;A G,12a;B M,16a;A H,24a;A N,28a;P ·gcasmFwdFn11936(SB);E 32a,D
B	m+0(FP),D
J	40(D),$0;T	a1;A$9277641,L;A$10,G;A$49,M;A$1,H
A	l1+12(FP),N
B D,(f);A L,8a;A G,12a;B M,16a;A H,24a;A N,28a;P ·gcasmFwdFn11936(SB);E 32a,D
B	m+0(FP),D
J	40(D),$0;T	a1;A$9228570,L;A$11,G;A$2,M;A$1,H
A	l1+12(FP),N
B D,(f);A L,8a;A G,12a;B M,16a;A H,24a;A N,28a;P ·gcasmFwdFn11936(SB);E 32a,D
B	m+0(FP),D
J	40(D),$0;T	a1;A$9186689,L;A$10,G;A$4,M;A$1,H
A	l1+12(FP),N
B D,(f);A L,8a;A G,12a;B M,16a;A H,24a;A N,28a;P ·gcasmFwdFn11936(SB);E 32a,D
B	m+0(FP),F
J	40(F),$0;Z	a2;a1:X	D,D
A D,r0+16(FP)
d
a2:A	72a,G;A	G,80(F);X	D,D
A D,r0+16(FP)
d
a3:B	N,D;B	Ty3(SB),G;P	Tsig(SB);a4:P	Tbnd(SB);a5:U	a5

TEXT ·Fn9485(SB),$80-16
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
B	32(D),F;A	80(D),M;A	M,68a;C-96(M),H;A	H,80(D);C	28(L),N;A(N)(F*1),L;B	·_consts+496(SB),N;A(N)(F*1),N;C-92(M),Q;A	N,(F)(Q*1);A	H,N;C-4(M),Q;A	Q,(F)(N*1);A$9242667,G;A	H,M;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn11538(SB);E 24a,D
B	m+0(FP),F
J	40(F),$0;T	a1;J	D,$-1;Z	a2;B	32(F),H;A	68a,M;C-4(M),N;A(H)(N*1),N;A(N)(H*1),N;W$-8,N;A	N,N;A(N)(H*1),L;W$-88,M;B	F,D;A$2,G;B D,(f);A L,8a;A G,12a;A M,16a;P ·gcasmFwdFn14146(SB);E 24a,D;I	D,D;Z	a0
B	m+0(FP),D
B	32(D),G
A	l1+12(FP),F
W$8,F;A$2,(G)(F*1);B	D,F;U	a2;a0:
B	m+0(FP),D
A$10,L;B D,(f);A L,8a;P ·gcasmFwdFn13257(SB);E 16a,D
B	m+0(FP),G
J	40(G),$0;T	a1;B	32(G),F
A	l1+12(FP),L
C	8(L),N;A$775,(F)(N*1);A	L,N;A	D,(F)(N*1);A	68a,N;W$-84,N;A(N)(F*1),H;B	G,D;A$9016762,G;A$12,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;A	68a,N;W$-80,N;A(N)(F*1),H
A	l1+12(FP),L
A$9019844,G;A$12,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;A	68a,N;W$-68,N;A(N)(F*1),H
A	l1+12(FP),L
A$8969540,G;A$13,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;A	68a,N;W$-64,N;B(N)(F*1),H
A	l1+12(FP),L
A$8929475,G;A$9,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;A	68a,N;W$-56,N;B(N)(F*1),H
A	l1+12(FP),L
A$8929492,G;A$9,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;A	68a,N;W$-48,N;B(N)(F*1),H
A	l1+12(FP),L
A$8929879,G;A$9,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;A	68a,N;W$-32,N;B(N)(F*1),H
A	l1+12(FP),L
A$8769172,G;A$8,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;A	68a,N;W$-24,N;B(N)(F*1),H
A	l1+12(FP),L
A$8580910,G;A$10,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;A	68a,N;W$-16,N;q	N,F;E(F),H
A	l1+12(FP),L
A$9017121,G;A$9,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),D
J	40(D),$0;T	a1;B	32(D),F;A	68a,N;W$-12,N;q	N,F;E(F),H
A	l1+12(FP),L
A$9017131,G;A$9,M;B D,(f);A L,8a;A G,12a;A M,16a;B H,24a;P ·gcasmFwdFn11550(SB)
B	m+0(FP),F
J	40(F),$0;Z	a2;a1:
d
a2:A	68a,D;A	D,80(F)
d

TEXT ·Fn9598(SB),$104-20
V
B m+0(FP),D
E l0+8(FP),L
E l1+12(FP),G
E l2+16(FP),M
B	32(D),F;C	28(L),O;A(O)(F*1),O;C-4(O),S;J	S,$-4;z	a5;C	56(L),S;R(S)(F*1),S;C	48(L),Y;J	S,$6;T	a0;A	Y,S;A(S)(F*1),S;U	a1;a0:
A	L,l0+8(FP)
A	G,l1+12(FP)
A	M,l2+16(FP)
A	O,88a;A	Y,84a;A	Y,L;A$1,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11520(SB);E 16a,D
B	m+0(FP),F
J	40(F),$0;T	a6;I	D,D;Z	a4;B	32(F),O
A	l1+12(FP),G
A	l0+8(FP),L
A	l2+16(FP),M
B	O,F;A	D,S
B	m+0(FP),D
A	88a,O;a1:J	O,$1;Z	a3;C	72(L),Y;R(F)(Y*1),Y;C	64(L),N;J	Y,$8;T	a8;A	N,c;B	·_consts+544(SB),H;A(F)(H*1),H;A(F)(c*1),c;I	H,H;Z	ab;C	16(c),Q;A(F)(Q*1),Q;J	Q,H;Z	ab;C	16(H),K;R(F)(K*1),K;AF$0,K;AB	ac;C	312(Q),K;A(F)(K*1),K;I	K,K;Z	a2;A	N,92a;W$328,Q;A(F)(Q*1),Q;y	K;U	af;a2:X	K,K;U	ad;a3:X	F,F;X	H,H;U	a7;a4:B	F,D;A$9,L;A$1,G;X	M,M;A$4,H;A	84a,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a6
d
a5:A$1,L;A$3,G;B D,(f);A L,8a;A G,12a;P ·gcasmFwdFn11502(SB)
B	m+0(FP),D
J	40(D),$0;T	a6;A$1,L;X	G,G;A	G,M;A	G,H;A	G,N;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a6
d
a6:
d
a7:C-8(F),O;I	F,F;A$0,F;AE	O,F;A	M,N;A	N,Q;A	H,K;A	S,M;A	F,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;A Q,28a;A K,32a;P ·gcasmFwdFn9590(SB)
B	m+0(FP),F
J	40(F),$0;T	a6
d
a8:R	R13B,Y;J	Y,$1;T	a9;X	c,c;U	ab;a9:B	·_consts+544(SB),Q;A(F)(Q*1),Q;I	Q,Q;T	aa;A$9,L;A$2,G;X	M,M;A$19,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a6
d
aa:W$4,Q;A(F)(Q*1),M;W$20,M;A$4,L;A$2,G;X	H,H;B D,(f);A L,8a;A G,12a;A M,16a;A H,20a;A N,24a;P ·gcasmFwdFn11503(SB)
B	m+0(FP),F
J	40(F),$0;T	a6
d
ab:C	80(L),Y;J	O,$3;A$0,H;Ad	Y,H;A	c,F;U	a7;ac:W$8,Q;A(F)(Q*1),Q;J	Q,H;AP	R10B;R	R10B,K;Z	ad;I	Q,Q;T	ac;ad:I	K,K;T	ab;U	a8;ae:W$4,Q;y	K;A	92a,N;af:A	Q,N;A(F)(N*1),N;J	N,H;AP	R8B;R	R8B,N;Z	ag;I	K,K;T	ae;A	N,K;A	92a,N;U	ad;ag:A	N,K;A	92a,N;U	ad

DATA ·gcf64_c3dfffffffffffff+0(SB)/8,$0xc3dfffffffffffff
GLOBL ·gcf64_c3dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_43dfffffffffffff+0(SB)/8,$0x43dfffffffffffff
GLOBL ·gcf64_43dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3c9cd2b297d889bc+0(SB)/8,$0x3c9cd2b297d889bc
GLOBL ·gcf64_3c9cd2b297d889bc(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fd0000000000000+0(SB)/8,$0x3fd0000000000000
GLOBL ·gcf64_3fd0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb0000000000000+0(SB)/8,$0x3fb0000000000000
GLOBL ·gcf64_3fb0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f90000000000000+0(SB)/8,$0x3f90000000000000
GLOBL ·gcf64_3f90000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f8eb851eb851eb8+0(SB)/8,$0x3f8eb851eb851eb8
GLOBL ·gcf64_3f8eb851eb851eb8(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff8000000000000+0(SB)/8,$0x3ff8000000000000
GLOBL ·gcf64_3ff8000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_407f400000000000+0(SB)/8,$0x407f400000000000
GLOBL ·gcf64_407f400000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_408f400000000000+0(SB)/8,$0x408f400000000000
GLOBL ·gcf64_408f400000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_beb0c6f7a0b5ed8d+0(SB)/8,$0xbeb0c6f7a0b5ed8d
GLOBL ·gcf64_beb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_3eb0c6f7a0b5ed8d+0(SB)/8,$0x3eb0c6f7a0b5ed8d
GLOBL ·gcf64_3eb0c6f7a0b5ed8d(SB),RODATA|NOPTR,$8
DATA ·gcf64_4029000000000000+0(SB)/8,$0x4029000000000000
GLOBL ·gcf64_4029000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4056800000000000+0(SB)/8,$0x4056800000000000
GLOBL ·gcf64_4056800000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn5932_jtpc(SB),NOSPLIT,$0-8
AQ ·Fn5932(SB),D
B D,ret+0(FP)
d
TEXT ·Fn663_jtpc(SB),NOSPLIT,$0-8
AQ ·Fn663(SB),D
B D,ret+0(FP)
d
