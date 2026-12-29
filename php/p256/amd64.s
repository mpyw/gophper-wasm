//go:build amd64

#include "textflag.h"
#include "funcdata.h"

#define Hp139 ·gcasmH139
#define Hp24 ·gcasmH24
#define Hp26 ·gcasmH26
#define Hp354 ·gcasmH354
#define Hp5 ·gcasmH5
#define Hp9 ·gcasmH9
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
#define G CX
#define H SI
#define I CMPL
#define J TESTL
#define K BX
#define L NO_LOCAL_POINTERS
#define M CALL
#define N DI
#define O R10
#define P R8
#define Q R9
#define R JNE
#define S XORL
#define T JMP
#define U MOVBLZX
#define V ADDL
#define W R11
#define X JEQ
#define Y R12
#define Z R15
#define c RET
#define d R13
#define f BYTE
#define g SP
#define j CMPQ
#define k ADJSP
#define l ADDQ
#define n MOVWLZX
#define q INCL
#define r LONG
#define s ANDL
#define t SUBL
#define u CMOVLNE
#define v JLS
#define w MOVSD
#define y SHLQ
#define z MOVB
#define AA TESTQ
#define AB JCC
#define AC SHLL
#define AD BTL
#define AE TESTB
#define AF MOVBQSX
#define AG ORL
#define AH XORQ
#define AI JGE
#define AJ MULSD
#define AK SHRL
#define AM JCS
#define AN MOVWQSX
#define AO XCHGL
#define AP DECL
#define AQ CMOVLGT
#define AR LEAQ
#define AS SETNE
#define AT ADDSD
#define AU JHI
#define AV JLE
#define AW SETEQ
#define AY MOVW
#define AZ JGT
#define Aa IMUL3L
#define Ac SUBSD
#define Ad IMULL
#define Af CMOVLEQ
#define Ag CMOVLHI
#define Ah CMOVLLT
#define Aj JLT
#define Ak ORQ
#define Al MOVUPS
#define Am UCOMISD
#define An IMULQ
#define Aq ROLL
#define Ar SARL
#define As NEGL
#define At SHRQ
#define Au SETCS
#define Av NOTL
#define Aw SARQ
#define Ay SUBQ
#define Az XORPS
#define BA CMOVLCS
#define BB CVTSL2SD
#define BC NEGQ
#define BD IMUL3Q
#define BE CMOVQLT
#define BF MOVSS
TEXT ·Fn10020(SB),$72-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	4(K),F;A(F)(G*1),F;J	F,F;X	a0;A	F,52a;E	24(F),H;A(H)(G*1),N;J	N,N;X	a1;A	H,60a;S	N,N;S	P,P;T	a4;a0:A	K,F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
c
a1:V$32,F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB);A	52a,G;V$36,G
B	m+0(FP),D
l	32(D),G;A(G),K;B D,(g);A K,8a;M ·gcasmFwdFn9893(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),G;A	52a,F;V$16,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,F;V$4,F;A(F)(G*1),F;A	F,40a;V$4,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	40a,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,F;V$8,F;A(F)(G*1),F;A	F,36a;V$4,F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	36a,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,F;V$12,F;A(F)(G*1),F;A	F,32a;V$4,F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	32a,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	52a,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),K
T	a0;a2:
c
a3:A	48a,N;V$4,N;A	F,P;A	52a,F;a4:A	N,48a;A	P,44a;V$32,F;A	F,56a;A(G)(F*1),F;V	N,F;A	F,F;A(G)(F*1),F;V$8,F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	56a,F;A(F)(G*1),F;A	48a,H;V	H,F;A	F,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	44a,F;q	F;A	60a,H;A(H)(G*1),N;I	N,F;AU	a3;A	52a,F;T	a1

TEXT ·Fn10096(SB),$120-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),G;A	G,68a;V$-16,G;A	G,88a;A	G,80(D);A$12,K;B D,(g);A K,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,92a
B	m+0(FP),D
B	32(D),G;l	·_consts+568(SB),G;q(G);B D,(g);M ·gcasmFwdFn14000(SB);C 8a,D
B	m+0(FP),G
B	32(G),F;A	92a,H;E	4(H),N
A	l1+12(FP),P
A	P,(F)(N*1);B	·_consts+568(SB),N;s$131071,D;Aa$10000,D,P;V(F)(N*1),P;A	P,72a;A	H,H;B	H,96a;A	P,(F)(H*1);B	G,D
A	l2+16(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,64a;E	1(D),K;A	K,84a
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;X	a0;A	64a,H;I	H,$-1;X	a0;A	D,80a;B	F,104a;A	D,K;A	84a,N;B	G,D
A	l2+16(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	80a,D
B	m+0(FP),G
B	104a,F;a0:A	92a,H;V$8,H;A	D,(F)(H*1);A	88a,H;A	H,N;A	72a,P;A	P,(F)(N*1);B	G,D;A$8442666,K;A	H,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn9949(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a1;A	D,76a;B	32(F),G
A	l0+8(FP),H
V$24,H;A(H)(G*1),G;A	G,60a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	60a,K;A	76a,G;A	D,N;A	92a,H
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn9887(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;X	a2;a1:S	D,D
A D,r0+24(FP)
c
a2:A	76a,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;B	96a,H;A(H)(F*1),D;A	68a,F;A	F,80(G)
A D,r0+24(FP)
c

TEXT ·Fn10179(SB),$40-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	12(G),H;A(H)(F*1),K;J	K,K;X	a1;E	4(K),H;A(H)(F*1),H;AD$6,H;AM	a1;A	K,N;A(N)(F*1),P;E-1(P),Q;A	Q,(F)(N*1);I	P,$1;R	a1;AD$7,H;AB	a0;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
T	a1;a0:B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),F
A	l1+12(FP),G
a1:E	8(G),H;A(H)(F*1),K;J	K,K;X	a4;E	4(K),H;A(F)(H*1),H;AD$6,H;AM	a4;A	K,N;A(F)(N*1),P;E-1(P),Q;A	Q,(F)(N*1);I	P,$1;R	a4;AD$7,H;AM	a5;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;X	a3;a2:
c
a3:
A	l1+12(FP),G
a4:A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
c
a5:B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l1+12(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
c

TEXT ·Fn10180(SB),$176-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,120a;V$-16,H;A	H,96a;A	H,80(D);l	·_consts+576(SB),F;A(F),F;A	F,80a;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;B	F,152a
A	l1+12(FP),H
J	H,H;X	a1;J	D,D;R	a0;A$5381,P;T	au;a0:A	H,K;A$5381,N;T	at;a1:A	80a,P;A	P,Q;V$12,P;A(F)(P*1),P;A(F)(Q*1),Q;J	P,P;R	a2;A	Q,108a;A	P,104a;M Hp9(SB);A	104a,D;J	D,D
B	m+0(FP),G
B	152a,F
A	l1+12(FP),H
A	D,P;A	108a,Q;a2:X	ar;A$-1237862857,D;B	F,K;S	F,F;DIVL	P;E(Q)(F*4),F;S	D,D;S	N,N;a3:A	F,F;A(K)(F*1),F;A(F)(K*1),F;J	F,F;X	a4;A	N,76a;A	D,68a;T	am;a4:S	D,D;a5:J	D,D;X	a6;A	120a,F;E-4(F),H;A(K)(H*1),H;T	ah;a6:B	·_consts+584(SB),F;A(K)(F*1),H;q	H;A	H,(K)(F*1);A	96a,F;A	F,N;A	H,(K)(N*1);B	G,D;A$9537749,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn9949(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;A	D,128a;B	32(F),G;A	120a,H;V$-4,H;A	H,140a;A	D,(G)(H*1);B	·_consts+576(SB),H;A(H)(G*1),G;A	G,100a;B	F,D
A	l1+12(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	100a,K
A	l1+12(FP),G
A	D,N;A	128a,H
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn9887(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;X	a8;a7:
c
a8:B	32(D),G;A	140a,F;A(F)(G*1),K;A	K,124a;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,92a
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),H
E	4(H),N;A	N,140a;A(F)(N*1),P;J	P,P;X	a9;A	H,Q;A(Q)(F*1),Q;J	Q,Q;X	a9;E-1(P),O;E(Q)(D*1),W;I	O,W;AB	aa;a9:V$8,H;A	H,136a;A(F)(H*1),K;E(P)(D*1),F;E	1024(F),F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	136a,N;A	D,(H)(N*1);A	140a,N;A(H)(N*1),P;A	92a,Q;E(P)(Q*1),P;E	1024(P),P;A	P,(H)(N*1)
A	l0+8(FP),P
A	P,O;A(O)(H*1),O;J	O,O;R	ab;A	D,O;z$0,(H)(O*1);S	O,O;T	ab;aa:E	8(H),P;A(F)(P*1),P;B	F,H;A	Q,O;A	P,D;B	G,F
A	l0+8(FP),P
A	92a,Q;ab:J	Q,Q;X	ac;B	H,160a;E(D)(O*1),K;B	F,D;A	124a,G;A	Q,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),F
B	160a,H;A	140a,N
A	l0+8(FP),P
A	92a,Q;ac:E	8(P),O;A(H)(O*1),W;A	P,Y;B	Y,144a;V(H)(Y*1),W;V	Q,W;A	W,W;z$0,(H)(W*1);A(H)(Y*1),W;E(W)(Q*1),d;A	d,(H)(Y*1);A(H)(N*1),G;J	G,G;X	ad;J	d,d;X	ad;E-1(G),Z;E(W)(Q*1),Q;E	1(Q),Q;I	Q,Z;v	af;ad:A	O,136a;A(H)(O*1),K;V$1025,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	136a,N;A	D,(H)(N*1);A	140a,P;V$1025,(H)(P*1);B	144a,P;A(P)(H*1),Q;J	Q,Q;X	ae;A	N,O;B	P,Y;A	Q,d
A	l0+8(FP),P
T	ag;ae:A	D,G;z$0,(H)(G*1);A	N,O;B	P,Y;S	d,d
A	l0+8(FP),P
T	ag;af:A(H)(O*1),D;ag:E(D)(d*1),N;A	N,N;z$32,(H)(N*1);A(H)(O*1),N;V(H)(Y*1),N;q	N;A	N,N;z$0,(H)(N*1);q(H)(Y*1);B	F,G
A	l1+12(FP),H
ah:A	H,60a;B	G,D;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,88a
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),H
E	4(H),N;A	N,140a;A(F)(N*1),P;J	P,P;X	ai;A	H,Q;A(Q)(F*1),Q;J	Q,Q;X	ai;E-1(P),O;E(D)(Q*1),W;I	O,W;AB	aj;ai:E(P)(D*1),N;E	1024(N),N;V$8,H;A	H,136a;A(F)(H*1),K;B	G,D;A	N,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	136a,N;A	D,(H)(N*1);A	140a,N;A(H)(N*1),P;A	88a,Q;E(P)(Q*1),P;E	1024(P),P;A	P,(H)(N*1)
A	l0+8(FP),N
A	N,P;A(P)(H*1),P;J	P,P;R	ak;A	D,P;z$0,(H)(P*1);S	P,P;T	ak;aj:E	8(H),P;A(F)(P*1),P;A	H,N;B	F,H;A	P,D;B	G,F;A	Q,P;A	88a,Q;ak:J	Q,Q;X	al;B	H,152a;E(D)(P*1),K;B	F,D;A	60a,G;A	Q,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),F
B	152a,H
A	l0+8(FP),N
A	88a,Q;al:E	8(N),D;A(H)(D*1),D;A	N,G;V(H)(G*1),D;V	Q,D;A	D,D;z$0,(H)(D*1);V	Q,(H)(G*1);A	120a,D;A	D,80(F)
c
am:A	F,P;A(K)(P*1),P;E	12(P),Q;A(Q)(K*1),Q;J	H,H;R	an;J	Q,Q;X	ao;E	4(P),Q;A(K)(Q*1),Q;I	Q,N;R	ao;T	aq;an:I	Q,$1;X	ao;E	8(P),Q;A(Q)(K*1),Q;I	Q,D;R	ao;A	N,Q;U(Q)(K*1),Q;E	4(P),O;A(K)(O*1),O;A	O,W;U(W)(K*1),W;I	W,Q;R	ao;A	F,64a;A	P,84a;A	N,K;A	D,N;B	G,D;A	O,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	ap;A	68a,D;B	F,G;A	64a,F;A	76a,N;B	H,K
A	l1+12(FP),H
ao:V$8,F;A(F)(K*1),F;J	F,F;R	am;S	D,D;T	a5;ap:B	F,G;A	84a,P;B	H,K
A	l1+12(FP),H
aq:A	P,F;A(K)(F*1),F;A	120a,N;E-4(N),P;A	P,P;A	F,(K)(P*1);A$1,D;T	a5;ar:M	Tdiv(SB);as:A	P,N;at:A	H,P;l	F,P;AF(P),P;A	N,Q;AC$2,N;E(Q)(N*8),Q;S	Q,P;q	H;E(K)(D*1),Q;I	H,Q;AM	as;A	K,H;au:A	80a,Q;A	Q,O;V$12,Q;A(F)(Q*1),Q;A(F)(O*1),O;J	Q,Q;R	av;A	D,72a;A	O,116a;A	Q,112a;A	P,132a;M Hp9(SB);A	112a,D;J	D,D
B	m+0(FP),G
B	152a,F
A	l1+12(FP),H
A	132a,P;A	D,Q;A	116a,O;A	72a,D;av:X	aw;A	D,K;A	P,D;S	F,F;DIVL	Q;E(O)(F*4),F;A	K,D;A	H,N;B	152a,K;T	a3;aw:M	Tdiv(SB);AO	D,D

TEXT ·Fn10181(SB),$176-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,120a;V$-16,H;A	H,96a;A	H,80(D);l	·_consts+592(SB),F;A(F),F;A	F,80a;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;B	F,152a
A	l1+12(FP),H
J	H,H;X	a1;J	D,D;R	a0;A$5381,P;T	au;a0:A	H,K;A$5381,N;T	at;a1:A	80a,P;A	P,Q;V$12,P;A(F)(P*1),P;A(F)(Q*1),Q;J	P,P;R	a2;A	Q,108a;A	P,104a;M Hp9(SB);A	104a,D;J	D,D
B	m+0(FP),G
B	152a,F
A	l1+12(FP),H
A	D,P;A	108a,Q;a2:X	ar;A$-1237862857,D;B	F,K;S	F,F;DIVL	P;E(Q)(F*4),F;S	D,D;S	N,N;a3:A	F,F;A(K)(F*1),F;A(F)(K*1),F;J	F,F;X	a4;A	N,76a;A	D,68a;T	am;a4:S	D,D;a5:J	D,D;X	a6;A	120a,F;E-4(F),H;A(K)(H*1),H;T	ah;a6:B	·_consts+600(SB),F;A(K)(F*1),H;q	H;A	H,(K)(F*1);A	96a,F;A	F,N;A	H,(K)(N*1);B	G,D;A$9537749,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn9949(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;A	D,128a;B	32(F),G;A	120a,H;V$-4,H;A	H,140a;A	D,(G)(H*1);B	·_consts+592(SB),H;A(H)(G*1),G;A	G,100a;B	F,D
A	l1+12(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	100a,K
A	l1+12(FP),G
A	D,N;A	128a,H
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn9887(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;X	a8;a7:
c
a8:B	32(D),G;A	140a,F;A(F)(G*1),K;A	K,124a;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,92a
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),H
E	4(H),N;A	N,140a;A(F)(N*1),P;J	P,P;X	a9;A	H,Q;A(Q)(F*1),Q;J	Q,Q;X	a9;E-1(P),O;E(Q)(D*1),W;I	O,W;AB	aa;a9:V$8,H;A	H,136a;A(F)(H*1),K;E(P)(D*1),F;E	1024(F),F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	136a,N;A	D,(H)(N*1);A	140a,N;A(H)(N*1),P;A	92a,Q;E(P)(Q*1),P;E	1024(P),P;A	P,(H)(N*1)
A	l0+8(FP),P
A	P,O;A(O)(H*1),O;J	O,O;R	ab;A	D,O;z$0,(H)(O*1);S	O,O;T	ab;aa:E	8(H),P;A(F)(P*1),P;B	F,H;A	Q,O;A	P,D;B	G,F
A	l0+8(FP),P
A	92a,Q;ab:J	Q,Q;X	ac;B	H,160a;E(D)(O*1),K;B	F,D;A	124a,G;A	Q,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),F
B	160a,H;A	140a,N
A	l0+8(FP),P
A	92a,Q;ac:E	8(P),O;A(H)(O*1),W;A	P,Y;B	Y,144a;V(H)(Y*1),W;V	Q,W;A	W,W;z$0,(H)(W*1);A(H)(Y*1),W;E(W)(Q*1),d;A	d,(H)(Y*1);A(H)(N*1),G;J	G,G;X	ad;J	d,d;X	ad;E-1(G),Z;E(W)(Q*1),Q;E	1(Q),Q;I	Q,Z;v	af;ad:A	O,136a;A(H)(O*1),K;V$1025,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	136a,N;A	D,(H)(N*1);A	140a,P;V$1025,(H)(P*1);B	144a,P;A(P)(H*1),Q;J	Q,Q;X	ae;A	N,O;B	P,Y;A	Q,d
A	l0+8(FP),P
T	ag;ae:A	D,G;z$0,(H)(G*1);A	N,O;B	P,Y;S	d,d
A	l0+8(FP),P
T	ag;af:A(H)(O*1),D;ag:E(D)(d*1),N;A	N,N;z$32,(H)(N*1);A(H)(O*1),N;V(H)(Y*1),N;q	N;A	N,N;z$0,(H)(N*1);q(H)(Y*1);B	F,G
A	l1+12(FP),H
ah:A	H,60a;B	G,D;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,88a
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),H
E	4(H),N;A	N,140a;A(F)(N*1),P;J	P,P;X	ai;A	H,Q;A(Q)(F*1),Q;J	Q,Q;X	ai;E-1(P),O;E(D)(Q*1),W;I	O,W;AB	aj;ai:E(P)(D*1),N;E	1024(N),N;V$8,H;A	H,136a;A(F)(H*1),K;B	G,D;A	N,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	136a,N;A	D,(H)(N*1);A	140a,N;A(H)(N*1),P;A	88a,Q;E(P)(Q*1),P;E	1024(P),P;A	P,(H)(N*1)
A	l0+8(FP),N
A	N,P;A(P)(H*1),P;J	P,P;R	ak;A	D,P;z$0,(H)(P*1);S	P,P;T	ak;aj:E	8(H),P;A(F)(P*1),P;A	H,N;B	F,H;A	P,D;B	G,F;A	Q,P;A	88a,Q;ak:J	Q,Q;X	al;B	H,152a;E(D)(P*1),K;B	F,D;A	60a,G;A	Q,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),F
B	152a,H
A	l0+8(FP),N
A	88a,Q;al:E	8(N),D;A(H)(D*1),D;A	N,G;V(H)(G*1),D;V	Q,D;A	D,D;z$0,(H)(D*1);V	Q,(H)(G*1);A	120a,D;A	D,80(F)
c
am:A	F,P;A(K)(P*1),P;E	12(P),Q;A(Q)(K*1),Q;J	H,H;R	an;J	Q,Q;X	ao;E	4(P),Q;A(K)(Q*1),Q;I	Q,N;R	ao;T	aq;an:I	Q,$1;X	ao;E	8(P),Q;A(Q)(K*1),Q;I	Q,D;R	ao;A	N,Q;U(Q)(K*1),Q;E	4(P),O;A(K)(O*1),O;A	O,W;U(W)(K*1),W;I	W,Q;R	ao;A	F,64a;A	P,84a;A	N,K;A	D,N;B	G,D;A	O,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	ap;A	68a,D;B	F,G;A	64a,F;A	76a,N;B	H,K
A	l1+12(FP),H
ao:V$8,F;A(F)(K*1),F;J	F,F;R	am;S	D,D;T	a5;ap:B	F,G;A	84a,P;B	H,K
A	l1+12(FP),H
aq:A	P,F;A(K)(F*1),F;A	120a,N;E-4(N),P;A	P,P;A	F,(K)(P*1);A$1,D;T	a5;ar:M	Tdiv(SB);as:A	P,N;at:A	H,P;l	F,P;AF(P),P;A	N,Q;AC$2,N;E(Q)(N*8),Q;S	Q,P;q	H;E(K)(D*1),Q;I	H,Q;AM	as;A	K,H;au:A	80a,Q;A	Q,O;V$12,Q;A(F)(Q*1),Q;A(F)(O*1),O;J	Q,Q;R	av;A	D,72a;A	O,116a;A	Q,112a;A	P,132a;M Hp9(SB);A	112a,D;J	D,D
B	m+0(FP),G
B	152a,F
A	l1+12(FP),H
A	132a,P;A	D,Q;A	116a,O;A	72a,D;av:X	aw;A	D,K;A	P,D;S	F,F;DIVL	Q;E(O)(F*4),F;A	K,D;A	H,N;B	152a,K;T	a3;aw:M	Tdiv(SB);AO	D,D

TEXT ·Fn10205(SB),$120-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	80(D),K;A	K,76a;E-32(K),H;A	H,68a;A	H,80(D);B	·_consts+608(SB),H;A(H)(F*1),H;E-8(K),N;A	H,(F)(N*1);B	·_consts+616(SB),H;B(H)(F*1),H;E-16(K),N;A	N,92a;B	H,(F)(N*1);B	·_consts+624(SB),H;B(H)(F*1),H;E-24(K),N;B	H,(F)(N*1);V$-24,K;A	K,88a;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn10206(SB)
B	m+0(FP),D
I	40(D),$0;R	ac
A	l2+16(FP),K
S	G,G;A	G,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn9978(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),H;J	D,D;X	a6;A	D,64a;A	D,P;E	8(D),Q;A	Q,84a;A	76a,O;E-20(O),W;A	W,80a;A(W)(H*1),Y;A(P)(H*1),N;A	N,60a;A(Q)(H*1),G;A	G,72a;J	Y,Y;X	a0;A	88a,P;A	P,d;A(H)(d*1),d;J	d,d;X	a0;E-1(Y),Z;E(d)(N*1),K;I	Z,K;AB	a2;a0:A	92a,P;A(H)(P*1),K;E(Y)(N*1),G;E	1024(G),G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	92a,N;A	D,(H)(N*1);A	80a,P;A(P)(H*1),Q;A	60a,O;E(Q)(O*1),Q;E	1024(Q),Q;A	Q,(H)(P*1);A	88a,P;A	P,Q;A(Q)(H*1),Q;J	Q,Q;X	a1;A	72a,G;A	O,N;A	76a,O;A	92a,W;A	D,Y;A	Q,d;A	64a,D;A	84a,Q;T	a3;a1:A	D,Q;z$0,(H)(Q*1);A	72a,G;A	O,N;A	84a,Q;A	76a,O;A	92a,W;A	D,Y;S	d,d;A	64a,D;T	a3;a2:A	92a,W;A(H)(W*1),Y;a3:J	N,N;X	a4;B	H,104a;E(d)(Y*1),K;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	64a,D
B	m+0(FP),F
B	104a,H;A	60a,N;A	88a,P;A	84a,Q;A	76a,O;A	92a,W;a4:A(H)(W*1),Y;A	P,d;V(H)(d*1),Y;V	N,Y;A	Y,Y;z$0,(H)(Y*1);V	N,(H)(d*1);E	12(D),Y;A(H)(Y*1),d;E-1(d),Z;A	Z,(H)(Y*1);I	d,$1;R	a7;A(H)(Q*1),K;J	K,K;X	a5;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB);A	64a,D
B	m+0(FP),F
a5:A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),H;B	D,F;A	88a,P;A	76a,O;A	92a,W;T	a7;a6:A	88a,P;A	76a,O;A	92a,W;a7:E-20(O),Q;A	Q,84a;A(H)(Q*1),G;J	G,G;X	a8;A	P,Y;A(H)(Y*1),Y;J	Y,Y;X	a8;E-1(G),d;E	1(Y),Z;I	Z,d;v	aa;a8:A(H)(W*1),K;V$1025,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	92a,N;A	D,(H)(N*1);A	84a,P;V$1025,(H)(P*1);A	88a,P;A	P,Q;A(Q)(H*1),Q;J	Q,Q;X	a9;A	N,W;A	Q,Y;T	ab;a9:A	D,Q;z$0,(H)(Q*1);A	N,W;S	Y,Y;T	ab;aa:A(H)(W*1),D;ab:E(D)(Y*1),Q;A	Q,Q;z$10,(H)(Q*1);A(H)(W*1),Q;A	P,P;V(H)(P*1),Q;q	Q;A	Q,Q;z$0,(H)(Q*1);q(H)(P*1)
A	l0+8(FP),P
A	P,P;B	P,96a;A(H)(P*1),K;A(H)(W*1),P;A	68a,N;A	N,Q;A	P,(H)(Q*1);B	F,D;A$8635152,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn9881(SB)
B	m+0(FP),D
I	40(D),$0;R	ac;B	32(D),G;B	96a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn9882(SB)
B	m+0(FP),D
I	40(D),$0;X	ad;ac:
c
ad:B	32(D),G;A	92a,F;A(F)(G*1),K;J	K,K;X	ae;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
ae:A	76a,G;A	G,80(D)
c

TEXT ·Fn10280(SB),$120-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),F;A	F,80a;E-16(F),H;A	H,76a;B	32(D),P;A	H,80(D);J	N,N;X	a3;A	N,Q;A(Q)(P*1),O;I	O,$28085400;X	a2;B	Q,104a;E	8(G),O;B(P)(O*1),W;AA	W,W;R	a0;A	O,84a;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),P;A	84a,G;B(G)(P*1),W
A	l1+12(FP),G
A	80a,F
A	l0+8(FP),K
A	76a,H
A	l2+16(FP),N
B	104a,Q;a0:B	·_consts+632(SB),O;A(P)(O*1),O;B	·_consts+640(SB),Y;A(P)(Y*1),Y;AG	W,Y;E(O)(Y*4),Y;A	Y,Y;A(Y)(P*1),Y;I	Y,$-1;X	a1;E(O)(Y*1),d;E	24(d),d;A	d,d;A(d)(P*1),d;V	O,Y;I	G,d;X	ah;A	O,64a;B	W,96a;T	ai;a1:S	O,O;T	ag;a2:E	4(N),Q;A(P)(Q*1),Q;J	Q,Q;X	a7;T	aa;a3:E	8(G),Q;B(P)(Q*1),O;AA	O,O;R	a4;A	Q,84a;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),D
B	32(D),P;A	84a,G;B(G)(P*1),O
A	l1+12(FP),G
A	80a,F
A	l0+8(FP),K
A	76a,H
A	l2+16(FP),N
a4:B	·_consts+632(SB),Q;A(P)(Q*1),Q;B	·_consts+640(SB),W;A(P)(W*1),W;AG	O,W;E(Q)(W*4),W;A	W,W;A(W)(P*1),W;I	W,$-1;X	a5;E(Q)(W*1),Y;E	24(Y),Y;A	Y,Y;A(Y)(P*1),Y;V	Q,W;I	G,Y;X	ab;A	Q,60a;B	O,88a;T	ac;a5:S	Q,Q;a6:J	Q,Q;R	aa;a7:B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13569(SB)
B	m+0(FP),F
I	40(F),$0;R	a9;a8:A	80a,D;A	D,80(F)
c
a9:
c
aa:E	16(K),Q;A(Q)(P*1),Q;V$4,Q;A(Q)(P*1),Q;V$-12,F;A	G,(P)(F*1);A	H,F;A	Q,(P)(F*1);S	K,K;A$9200381,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a9;T	a8;ab:A	W,Q;T	a6;ac:E	16(W),d;B(P)(d*1),d;j	d,O;R	ad;J	Y,Y;X	ad;E	16(Y),d;A(d)(P*1),d;E	16(G),Z;A(P)(Z*1),Z;I	Z,d;R	ad;A	W,68a;E	20(Y),K;V$20,G;A	d,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	af;B	F,D
A	l1+12(FP),G
A	80a,F
A	l0+8(FP),K
A	l2+16(FP),N
A	60a,Q;B	88a,O;A	68a,W;B	H,P;A	76a,H;ad:V$12,W;A(W)(P*1),W;I	W,$-1;X	ae;E(W)(Q*1),Y;E	24(Y),Y;A	Y,Y;A(P)(Y*1),Y;V	Q,W;I	G,Y;R	ac;T	ab;ae:S	Q,Q;T	a6;af:B	F,D
A	l1+12(FP),G
A	80a,F
A	l0+8(FP),K
A	l2+16(FP),N
B	H,P;A	68a,W;A	76a,H;T	ab;ag:J	O,O;X	a7;A	O,O;A(P)(O*1),O;E	4(N),W;A	O,(P)(W*1);A$28085400,(P)(Q*1);T	aa;ah:A	Y,O;T	ag;ai:E	16(Y),Z;B(P)(Z*1),Z;j	Z,W;R	ak;J	d,d;X	ak;E	16(d),Z;A(Z)(P*1),Z;E	16(G),H;A(P)(H*1),H;I	H,Z;X	aj;A	76a,H;T	ak;aj:A	Y,72a;E	20(d),K;V$20,G;A	Z,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	am;B	F,D
A	l1+12(FP),G
A	80a,F
A	l0+8(FP),K
A	l2+16(FP),N
B	104a,Q;A	64a,O;B	96a,W;A	72a,Y;B	H,P;A	76a,H;ak:V$12,Y;A(Y)(P*1),Y;I	Y,$-1;X	al;E(Y)(O*1),d;E	24(d),d;A	d,d;A(P)(d*1),d;V	O,Y;I	G,d;R	ai;T	ah;al:S	O,O;T	ag;am:B	F,D
A	l1+12(FP),G
A	80a,F
A	l0+8(FP),K
A	l2+16(FP),N
B	104a,Q;B	H,P;A	72a,Y;A	76a,H;T	ah

TEXT ·Fn10527(SB),$112-36
L
B m+0(FP),D
C l0+8(FP),K
B l1+16(FP),G
C l2+24(FP),N
C l3+28(FP),H
B	32(D),F;E	4(K),P;A(P)(F*1),P;V$4,P;A(F)(P*1),Q;J	Q,Q;X	ad
B	D,m+0(FP)
A	H,l3+28(FP)
A	Q,O;A(O)(F*1),W;J	W,W;X	a0;A$255,G;T	a4;a0:A	P,92a;A	Q,84a;B	O,96a;E	12(Q),H;A	H,88a;A(H)(F*1),K;B D,(g);A K,8a;B G,16a;A N,24a;M ·gcasmFwdFn37499(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a7;B	32(F),G;J	D,D;Aj	a1;B	F,D
A	l3+28(FP),H
A	92a,P;B	G,F;S	G,G;T	a4;a1:A	88a,H;A(H)(G*1),K;J	K,K;R	a2;B	96a,H;A$18,(G)(H*1);S	H,H;T	a3;a2:B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn37471(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;A	D,H;A(H)(F*1),H;B	96a,N;A	H,(F)(N*1);E	4(D),H;A(H)(F*1),H;B	F,G
B	m+0(FP),F
a3:A	84a,N;V$4,N;A	H,(G)(N*1);B	F,D
A	l3+28(FP),H
A	92a,P;B	G,F;A$255,G;a4:A(F)(P*1),N;J	N,N;R	a5;B$-1,D;T	ac;a5:A	N,P;A(F)(P*1),Q;J	Q,Q;X	a6;B$-1,D;T	ac;a6:A	N,80a;B	P,96a;A	G,76a;E	12(N),G;A	G,92a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn37504(SB);B 16a,D
B	m+0(FP),G
I	40(G),$0;X	a8;a7:S	D,D
A D,r0+32(FP)
c
a8:B	32(G),F;AA	D,D;Aj	a9;A	76a,G
A	l3+28(FP),H
T	ac;a9:A	92a,H;A(H)(F*1),K;J	K,K;R	aa;B	96a,G;A$18,(F)(G*1);S	G,G;T	ab;aa:B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn37471(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;A	D,G;A(G)(F*1),G;B	96a,H;A	G,(F)(H*1);E	4(D),G;A(G)(F*1),G;ab:A	80a,K;V$4,K;A	G,(F)(K*1);A	76a,G
A	l3+28(FP),H
B$-1,D;ac:A	H,K;B	D,(F)(K*1);AF	CL,D
A D,r0+32(FP)
c
ad:A$-1,D
A D,r0+32(FP)
c

TEXT ·Fn10532(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;l	·_consts+648(SB),F;U(F),F;A	F,44a;E	8(G),H;J	F,F;A	G,F;u	H,F;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;A	44a,G;J	G,G;X	a1;B	32(F),F;A	D,K
A	l1+12(FP),H
A	H,(F)(K*1);B	·_consts+656(SB),K;U(F)(K*1),K;I	K,$1;R	a1;B	·_consts+664(SB),K;A(K)(F*1),K;J	K,K;X	a1;A	K,N;A(N)(F*1),N;I	N,$67;X	a0;E	544(K),P;INCQ(F)(P*1);I	N,$68;X	a1;a0:V$552,K;A	H,H;l	H,(F)(K*1);a1:J	D,D;A$0,F;A$8,K;u	K,F;J	G,G;A$0,G;u	F,G;V	G,D
A D,r0+16(FP)
c
a2:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn10534(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;l	·_consts+648(SB),F;U(F),F;A	F,44a;E	8(G),H;J	F,F;A$0,F;A$-8,N;u	N,F;A	G,N;u	H,N;J	K,K;A$0,H;u	F,H;V	H,K;A	N,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11463(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4;A	44a,G;J	G,G;X	a3;B	32(F),F;A	D,K
A	l1+12(FP),H
A	H,(F)(K*1);B	·_consts+656(SB),K;U(F)(K*1),K;I	K,$1;X	a0;J	G,G;T	a3;a0:B	·_consts+664(SB),K;A(K)(F*1),K;J	K,K;R	a1;J	G,G;T	a3;a1:A	K,N;A(N)(F*1),N;I	N,$69;X	a2;E	560(K),P;INCQ(F)(P*1);I	N,$70;R	a2;J	G,G;T	a3;a2:V$568,K;A	H,H;l	H,(F)(K*1);J	G,G;a3:A$0,G;A$8,F;u	F,G;J	D,D;A$0,F;u	G,F;V	F,D
A D,r0+16(FP)
c
a4:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn10536(SB),$56-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;B	·_consts+648(SB),F;U(F)(G*1),F;J	K,K;R	a0;S	D,D;T	a3;a0:A	F,36a;AD$0,F;AM	a1;S	G,G;S	H,H;T	a2;a1:E-4(K),H;A	H,H;A(G)(H*1),G;B	G,H;A$-8,G;a2:
B	D,m+0(FP)
B	H,40a;V	G,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),G;A	36a,F;B	40a,D;a3:AD$0,F;AB	a5;B	·_consts+656(SB),F;U(G)(F*1),F;I	F,$1;R	a5;B	·_consts+664(SB),F;A(G)(F*1),F;J	F,F;X	a5;A	F,K;A(G)(K*1),K;I	K,$71;X	a4;E	576(F),H;INCQ(G)(H*1);I	K,$72;X	a5;a4:V$584,F;l	D,(G)(F*1);a5:
c
a6:
c

TEXT ·Fn10626(SB),$48-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
A	80(D),O;A	96(D),W;A	O,Y;t	W,O;I	O,$65536;AI	a0;M Hp24(SB);T	ai;a0:B	32(D),O;E-32(Y),W;A	W,80(D);E	4(K),W;A(W)(O*1),K;A	K,W;A(W)(O*1),Y;V$96,Y;l	Y,O;C(O),O;B	64(D),Y;j	Y,O;v	ah;B	56(D),Y;y$4,O;B(O)(Y*1),d;B	8(O)(Y*1),F;B	Ty0(SB),O;j	d,O;R	ag
B	D,m+0(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
A	Q,l5+28(FP)
A	K,28a;B	W,32a;B(F),H;A	G,N;A$204,G;M	H
B	m+0(FP),H
I	40(H),$0;R	a5;J	D,D;X	a1;A$1,G;T	a7;a1:B	32(H),P;B	32a,Q;A(Q)(P*1),O;V$96,O;l	O,P;C(P),P;B	64(H),O;j	O,P;v	af;B	56(H),O;y$4,P;B(P)(O*1),D;B	8(P)(O*1),F;B	Ty0(SB),K;j	D,K;R	ae;B(F),P;B	H,D;A	28a,K;A$205,G
A	l2+16(FP),N
M	P
B	m+0(FP),H
I	40(H),$0;R	a5;J	D,D;X	a2;A$1,G;T	a7;a2:B	32(H),P;B	32a,Q;A(Q)(P*1),O;V$96,O;l	O,P;C(P),P;B	64(H),O;j	O,P;v	ad;B	56(H),O;y$4,P;B(P)(O*1),D;B	8(P)(O*1),F;B	Ty0(SB),K;j	D,K;R	ac;B(F),P;B	H,D;A	28a,K;A$206,G
A	l3+20(FP),N
M	P
B	m+0(FP),H
I	40(H),$0;R	a5;J	D,D;X	a3;A$1,G;T	a7;a3:B	32(H),P;B	32a,Q;A(Q)(P*1),O;V$96,O;l	O,P;C(P),P;B	64(H),O;j	O,P;v	ab;B	56(H),O;y$4,P;B(P)(O*1),D;B	8(P)(O*1),F;B	Ty0(SB),K;j	D,K;R	aa;B(F),P;B	H,D;A	28a,K;A$207,G
A	l4+24(FP),N
M	P
B	m+0(FP),H
I	40(H),$0;R	a5;J	D,D;X	a4;A$1,G;T	a7;a4:B	32(H),P;B	32a,Q;A(Q)(P*1),Q;V$96,Q;l	Q,P;C(P),P;B	64(H),Q;j	Q,P;v	a9;B	56(H),Q;y$4,P;B(P)(Q*1),D;B	8(P)(Q*1),F;B	Ty0(SB),K;j	D,K;R	a8;B(F),P;B	H,D;A	28a,K;A$208,G
A	l5+28(FP),N
M	P
B	m+0(FP),H
I	40(H),$0;X	a6;a5:S	D,D
A D,r0+32(FP)
c
a6:J	D,D;AS	CL;U	CL,G;a7:V$32,80(H);A	G,D
A D,r0+32(FP)
c
a8:B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:B	Ty1(SB),G;M	Tsig(SB);ad:M	Tbnd(SB);ae:B	Ty1(SB),G;M	Tsig(SB);af:M	Tbnd(SB);ag:B	d,D;B	O,K;B	Ty1(SB),G;M	Tsig(SB);ah:M	Tbnd(SB);ai:AO	D,D;T	ai

TEXT ·Fn10707(SB),$80-24
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;A	80(D),N;E-16(N),P;A	P,80(D);A	H,H;A(F)(H*1),Q;E	84(G),O;A(F)(O*1),O;U(F)(Q*1),Q;AD$5,O;AB	a2;AD$6,O;AM	a0;A	K,G;B	Q,(F)(G*1);T	a3;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	N,60a;B	H,64a;E	48(G),H;B(F)(H*1),H;E-8(N),O;B	Q,(F)(O*1);A	P,Q;A	H,(F)(Q*1);S	K,K;A$8442088,G;A	P,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13852(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;B	32(F),G
A	l0+8(FP),K
A	K,H;A	D,(G)(H*1);V$4,D;U(G)(D*1),D;J$64,D;A$262,D;A$6,H;u	H,D;B	64a,H;A	60a,N;A	D,P;B	F,D;B	G,F;A	P,G;T	a4;a1:
c
a2:A	K,G;AF	R9B,P;B	P,(F)(G*1);a3:A$4,G;a4:V$8,K;A	G,(F)(K*1);q(F)(H*1);A	N,80(D)
c

TEXT ·Fn10765(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	a9;a0:B	32(D),H;E-32(P),N;A	N,80(D);E	32(K),N;A(N)(H*1),K;B	·_consts+672(SB),P;E	8(K),Q;l	H,Q;C(Q),Q;B	64(D),O;A(P)(H*1),H;j	O,Q;v	a8;B	56(D),P;y$4,Q;B(Q)(P*1),O;B	8(Q)(P*1),F;B	Ty2(SB),P;j	O,P;R	a7
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,68a;AC$2,H;A	H,64a;E	16(H),G;A	G,56a;B(F),H;k$-24;M	H;k$24
B	m+0(FP),H
B	32(H),N;I	40(H),$0;R	a2;A	D,60a;A	64a,P;I	P,$-16;X	a1;B	N,72a;A	D,K;S	G,G;A	56a,N;B	H,D;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB);A	60a,D
B	m+0(FP),H
B	72a,N;a1:E	12(D),P
A	l1+12(FP),Q
A	Q,(N)(P*1);E	4(D),P;A$27829984,(N)(P*1);A	68a,P;A(P)(N*1),K;E	8(K),P;l	P,N;C(N),N;B	64(H),P;j	P,N;v	a6;B	56(H),P;y$4,N;B(N)(P*1),O;B	8(N)(P*1),F;B	Ty2(SB),N;j	O,N;R	a5;Aa$112,Q,G;A	G,64a;V$112,G;A	G,52a;B(F),N;B	H,D;k$-24;M	N;k$24
B	m+0(FP),H
I	40(H),$0;X	a3;a2:S	D,D
A D,r0+16(FP)
c
a3:B	32(H),F;A	60a,P;A	P,Q;A	D,(F)(Q*1);A	64a,F;I	F,$-112;X	a4;A	D,K;S	G,G;A	52a,N;B	H,D;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
B	m+0(FP),H
A	60a,P;a4:V$32,80(H);A	P,D
A D,r0+16(FP)
c
a5:B	O,D;B	N,K;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:B	O,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:AO	D,D;T	a9

TEXT ·Fn10885(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn10878(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;X	a0;S	D,D;T	a5;a0:B	F,D
A	l0+8(FP),K
A$8685424,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37934(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3
A	l1+12(FP),Q
J	Q,Q;X	a5;J	D,D;X	a5;A	D,84a;B	F,D
A	l0+8(FP),K
S	G,G;A	G,N;A	G,H;A	G,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn10877(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;R	a1;A	84a,D;T	a5;a1:A	D,72a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,80a;E	28(D),K;s$-8,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;E	16(D),H;A	80a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a2;A	D,76a;B	F,88a;E	20(D),K;B	G,D;A	72a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	76a,D
B	m+0(FP),G
B	88a,F;A	80a,N;a2:
A	l1+12(FP),H
A	H,H;A	D,(F)(H*1);E(D)(N*1),H;E	20(H),H;A	H,H;z$0,(F)(H*1);B	G,D;A	72a,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;X	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:A	84a,D;a5:
A D,r0+16(FP)
c

TEXT ·Fn10899(SB),$80-12
L
B m+0(FP),D
B	32(D),G;l	·_consts+680(SB),G;A(G),G;J	G,G;R	a3
B	D,m+0(FP)
B D,(g);M ·gcasmFwdFn11079(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a0;B	32(G),F;J	D,D;X	a5;E	28(D),H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn14091(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a0;B	32(G),F;J	D,D;X	a4;A	D,H;A(H)(F*1),K;A	K,52a;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,56a;E	28(D),K;s$-8,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a1;a0:S	D,D
A D,r0+8(FP)
c
a1:B	32(G),F;E	16(D),H;A	56a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a2;A	D,60a;B	F,64a;E	20(D),K;B	G,D;A	52a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	60a,D;B	64a,F;A	56a,N;a2:B	·_consts+680(SB),K;A	D,(F)(K*1);E(D)(N*1),K;E	20(K),K;A	K,K;z$0,(F)(K*1);A	D,G;a3:A	G,D
A D,r0+8(FP)
c
a4:B	·_consts+120(SB),G;A(F)(G*1),D
A D,r0+8(FP)
c
a5:B	·_consts+120(SB),G;A(F)(G*1),D
A D,r0+8(FP)
c

TEXT ·Fn10931(SB),$48-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),F;J	G,G;X	a0;I	Q,$16;AW	R8B;U	R8B,P;I	Q,$32;AW	R9B;U	R9B,Q;AG	Q,P;J	P,P;R	a1;a0:E(H)(N*1),K;J	G,G;R	a5;S	H,H;T	a6;a1:E	16(G),P;A(P)(F*1),P;I	P,$6;R	a2;E	20(G),Q;A(Q)(F*1),Q;E	24(G),O;A	O,O;n(F)(O*1),O;S$1819507059,Q;S$26479,O;AG	Q,O;J	O,O;X	a4;a2:J	P,P;X	a4;B	·_consts+472(SB),P;A(P)(F*1),P;J	P,P;X	a4
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
E	20(G),K;B D,(g);A K,8a;M ·gcasmFwdFn10881(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a8;J	D,D;X	a3;A$-1,D;T	a7;a3:B	32(G),F
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),N
a4:E(H)(N*1),K;a5:E	16(G),H;A(F)(H*1),H;J	H,H;A$0,H;u	G,H;a6:A	K,G;A	H,(F)(G*1);S	D,D;a7:
A D,r0+32(FP)
c
a8:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn10971(SB),$80-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;B	·_consts+688(SB),F;A(F)(G*1),F;J	F,F;X	a3;E	24(F),H;A(H)(G*1),H;J	H,H;R	a0;B	·_consts+120(SB),D;A(D)(G*1),D;A$6,F;T	a1;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,60a;V$16,F;E	28(H),K;s$-8,K;A(F)(G*1),G;A	G,52a;B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;A	D,56a;B	32(G),F;B	F,64a;E	16(D),H;A	60a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);E	20(D),K;B	G,D;A	52a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	60a,F;A	56a,D;E(D)(F*1),F;E	20(F),F;A	F,F;B	64a,G;z$0,(G)(F*1)
A	l0+8(FP),K
A$262,F;a1:A	K,H;A	D,(G)(H*1);E	8(K),D;A	F,(G)(D*1)
c
a2:
c
a3:E	8(K),D;A$1,(G)(D*1)
c

TEXT ·Fn10998(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,56a;E-16(N),H;A	H,80(D);E-1(N),P;A	P,60a;z$0,(F)(P*1);E	28(K),P;A(P)(F*1),K;A	H,P;E-1(N),Q;A	Q,(F)(P*1);A$9136266,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;I	D,$-1;X	a4;B	32(F),H;B	·_consts+688(SB),N;A(N)(H*1),K;J	K,K;X	a1;A	60a,N;U(H)(N*1),H;I	H,$1;R	a0;B	F,D;B D,(g);M ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F
A	l1+12(FP),N
E	8(N),H;A$775,(F)(H*1);A	N,H;A	D,(F)(H*1);B	G,D;A$1,K;A$8499,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13758(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;T	a4;a0:B	F,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11000(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;T	a4;a1:B	F,D;B D,(g);M ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;X	a3;a2:
c
a3:B	32(G),F
A	l1+12(FP),K
E	8(K),H;A$775,(F)(H*1);A	K,K;A	D,(F)(K*1);B	G,F;a4:A	56a,D;A	D,80(F)
c

TEXT ·Fn11023(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;J	N,N;X	a0;A	N,P;A$0,(F)(P*1);a0:
B	D,m+0(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
J	G,G;A$9455793,P;u	G,P;A	P,56a;J	K,K;X	a4;A	K,Q;U(Q)(F*1),F;J	F,F;X	a4;AD$2,H;AB	a2
A	K,l0+8(FP)
B D,(g);A K,8a;M ·gcasmFwdFn10881(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a9;J	D,D;X	a1;A$-1,D;T	aa;a1:B	G,D
A	l0+8(FP),K
A	l2+16(FP),N
A	56a,P;a2:A	P,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11024(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a9;I	D,$-1;R	aa
A	l3+20(FP),P
AD$1,P;AB	a3;B	F,D;T	a4;a3:B	F,D;S	K,K;A$8,G;A$8400457,N;A	K,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;R	a9;a4:B D,(g);M ·gcasmFwdFn11022(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a9;J	D,D;R	a5;A$-1,D;T	aa;a5:B	32(G),F;A	D,H;U(H)(F*1),F;J	F,F;R	a6;A$-1,D;T	aa;a6:
A	l3+20(FP),F
AD$0,F;AB	a8;A	D,60a;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn10881(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a9;J	D,D;X	a7;A$-1,D;T	aa;a7:A	60a,D;a8:A	D,K
A	l2+16(FP),N
B	G,D;A	56a,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11024(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	aa;a9:S	D,D
A D,r0+24(FP)
c
aa:
A D,r0+24(FP)
c

TEXT ·Fn11156(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);A$1,K;A$40,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a1;A	D,60a;B	32(F),P;E	24(D),Q;A$0,(P)(Q*1);E	8(D),Q;A$0,(P)(Q*1);E	4(D),Q;A$16384,(P)(Q*1)
A	l0+8(FP),K
J	K,K;X	a0;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F;A	60a,P;E	32(P),Q;A	D,(F)(Q*1);A	P,D;B	G,F;a0:A$23672896,K;A	D,G;S	N,N;A$9140521,H;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11205(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;A	D,56a;B	32(F),G;E	100(D),K;AG$2,(G)(K*1);B	F,D;B D,(g);M ·gcasmFwdFn11435(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F;E	8(D),P;A$0,(F)(P*1);E	4(D),P;A$0,(F)(P*1);B	·_consts+120(SB),P;A(P)(F*1),P;A	D,Q;A	P,(F)(Q*1);A$23672860,K;S	N,N;A$9140521,H;A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11205(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a2;a1:S	D,D
A D,r0+16(FP)
c
a2:B	32(F),G;A	60a,F;A	F,F;A	D,(G)(F*1);E	100(D),F;A(F)(G*1),K;A	K,H;AG$2,K;A	K,(G)(F*1);E	156(D),K;A	56a,N;A	N,(G)(K*1);E	80(D),K;n(G)(K*1),P;AG$16,P;AY	P,(G)(K*1);AG$130,H;A	H,(G)(F*1);A	N,D
A D,r0+16(FP)
c

TEXT ·Fn1117(SB),$0-40
L
B m+0(FP),D
B l0+8(FP),K
B l1+16(FP),G
B l2+24(FP),N
AA	K,K;R	a0;S	G,G;T	a8;a0:AR-2147478848(K),F;j	F,$-2147483561;AB	a1;S	G,G;T	a8;a1:AR-13(G),F;j	F,$-12;AB	a2;S	G,G;T	a8;a2:AR-32(N),F;j	F,$-31;AB	a3;S	G,G;T	a8;a3:j	K,$-4713;X	a4;AA	K,K;T	a7;a4:j	G,$1;X	a5;AA	K,K;T	a7;a5:j	N,$1;R	a6;S	G,G;T	a8;a6:AA	K,K;a7:A$4800,F;A$4801,H;BE	H,F;l	K,F;j	G,$3;Au	BL;A$65533,H;A$9,P;CMOVQCS	P,H;l	H,G;Aa$153,G,G;V$2,G;U	BL,K;Ay	K,F;BD$1461,F,F;At$2,F;l	N,F;n	G,G;A$3435973837,K;An	K,G;At$34,G;AR(F)(G*1),G;AR-32083(G),G;a8:B	G,D
B D,r0+32(FP)
c

TEXT ·Fn11224(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),K;A	K,80a;E-16(K),F;E-8(K),H;l	32(D),H;A	F,80(D);A	N,(H);V$-4,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13849(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),W;A	80a,Y;E-4(Y),d;A(d)(W*1),G;J	G,G;X	a7;J	D,D;X	a4;A	d,84a
A	l0+8(FP),K
A	K,Z;A(W)(Z*1),Z;A(Z)(W*1),Z;J	Z,Z;X	a3;E	32(K),P;A(P)(W*1),P;J	P,P;X	a0;A	D,N;S	H,H;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11208(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),G;T	a1;a0:A	D,N;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11216(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),G;a1:J	D,D;R	a2;A	84a,d;B	G,W;T	a4;a2:
A	l0+8(FP),H
V$100,H;AG$-2147483648,(G)(H*1);A	84a,d;B	G,W;T	a4;a3:B	F,D;S	G,G;A$8,N;A	G,H;A$13,P;A$8950865,Q;A	G,O;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;M ·gcasmFwdFn11193(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),W;B	D,F;A	84a,d;a4:A(W)(d*1),K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;X	a6;a5:
c
a6:B	G,F;A	80a,Y;a7:A	Y,80(F)
c

TEXT ·Fn1124(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),Q;A(F)(Q*1),Q;I	Q,$1;R	a2;E	56(K),Q;U(Q)(F*1),Q;I	Q,$6;R	a1;E	48(K),D;A(D)(F*1),D;E	16(D),K;A(K)(F*1),K;J	K,K;X	a0;E	20(D),H;T	a5;a0:E	8(G),D;A$2,(F)(D*1)
c
a1:V$48,K;A$661,N;A$1,H;S	P,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;R	a3
c
a2:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$1,K;S	G,G;A	G,N;A	G,H;A	G,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:
c
a4:
c
a5:A	H,N;U(N)(F*1),N;E-48(N),P;AG$32,N;V$-97,N;I	P,$10;Au	R8B;U	R8B,P;I	N,$26;Au	DIB;U	DIB,N;AG	N,P;J	P,P;X	a6;q	H;E(D)(K*1),N;E	20(N),N;I	N,H;AU	a5;E	8(G),D;A$3,(F)(D*1)
c
a6:E	8(G),D;A$2,(F)(D*1)
c

TEXT ·Fn1127(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),Q;A(F)(Q*1),Q;I	Q,$1;R	a2;E	56(K),Q;U(Q)(F*1),Q;I	Q,$6;R	a1;E	48(K),D;A(D)(F*1),D;E	16(D),K;A(K)(F*1),K;J	K,K;X	a0;E	20(D),H;T	a5;a0:E	8(G),D;A$2,(F)(D*1)
c
a1:V$48,K;A$663,N;S	H,H;A	H,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;R	a3
c
a2:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$1,K;S	G,G;A	G,N;A	G,H;A	G,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:
c
a4:
c
a5:A	H,N;U(N)(F*1),N;I	N,$127;AW	R8B;U	R8B,P;I	N,$32;Au	DIB;U	DIB,N;AG	N,P;J	P,P;X	a6;q	H;E(D)(K*1),N;E	20(N),N;I	N,H;AU	a5;E	8(G),D;A$3,(F)(D*1)
c
a6:E	8(G),D;A$2,(F)(D*1)
c

TEXT ·Fn1132(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),Q;A(F)(Q*1),Q;I	Q,$1;R	a2;E	56(K),Q;U(Q)(F*1),Q;I	Q,$6;R	a1;E	48(K),H;A(H)(F*1),H;E	16(H),N;A(N)(F*1),N;J	N,N;X	a0
A	G,l1+12(FP)
A	H,72a;A	N,68a;E	20(H),P;T	a5;a0:E	8(G),D;A$2,(F)(D*1)
c
a1:V$48,K;A$668,N;S	H,H;A	H,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;R	a3
c
a2:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$1,K;S	G,G;A	G,N;A	G,H;A	G,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:
c
a4:
c
a5:A	P,Q;U(Q)(F*1),K;E-33(K),Q;I	Q,$93;v	a6;S	K,K;T	a7;a6:A	P,76a;B D,(g);A K,8a;M ·gcasmFwdFn37826(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AW	SIB;U	SIB,H;B	G,D
A	l1+12(FP),G
A	68a,N;A	76a,P;A	H,K;A	72a,H;a7:J	K,K;X	a8;q	P;E(H)(N*1),Q;E	20(Q),Q;I	Q,P;AU	a5;E	8(G),D;A$3,(F)(D*1)
c
a8:E	8(G),D;A$2,(F)(D*1)
c

TEXT ·Fn11322(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;E-16(H),N;A	N,80(D);E	8(G),N;U(N)(F*1),N;I	N,$6;R	a3
B	D,m+0(FP)
A	H,60a;A	K,N;A	G,P;A(P)(F*1),G;E	20(G),P;l	F,P;AF(P),P;A(N)(F*1),K;I	P,$57;AZ	a5;E	16(G),N;A(N)(F*1),N;I	P,$47;AZ	a0;I	P,$45;R	a5;E	21(G),P;U(P)(F*1),P;V$-58,P;U	R8B,P;I	P,$246;AM	a5;a0:E	20(G),P;A	P,P;U(F)(P*1),Q;I	Q,$45;AW	R10B;U	R10B,O;E(O)(G*1),W;E	20(W),W;A	W,W;l	F,W;AF(W),W;I	N,$1;SETHI	R12B;U	R12B,Y;j	W,$48;AW	R13B;U	R13B,d;J	Y,d;R	a2;A	N,Y;t	O,N;I	N,$19;AZ	a1;I	Q,$45;A$1,N;A$2,Q;Af	Q,N;E-8(H),Q;l$-48,W;A	Q,Q;B	W,(F)(Q*1);I	Y,N;X	a9;A	O,N;Av	O;V	Y,O;E(N)(G*1),N;E	21(N),N;T	ae;a1:S	N,N;T	a8;a2:S	N,N;T	a8;a3:A$-1,G;a4:A	H,80(D);A	G,D
A D,r0+16(FP)
c
a5:B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13309(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;a6:B	F,D;A	60a,H;S	G,G;T	a4;a7:S	D,D
A D,r0+16(FP)
c
a8:J	N,N;X	a5;V$-8,H;B(F)(H*1),G;B D,(g);A K,8a;B G,16a;M ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a7;T	a6;a9:U(F)(P*1),N;I	N,$45;R	ab;AR-1(W),N;AA	N,N;AI	aa;S	N,N;T	a8;aa:BC	W;B	W,(F)(Q*1);T	ac;ab:AA	W,W;AI	ac;S	N,N;T	a8;ac:A$1,N;T	a8;ad:AP	O;q	N;ae:A	N,Y;U(F)(Y*1),Y;V$-48,Y;U	R12B,d;I	d,$9;AU	af;l	W,W;AR(W)(W*4),W;A	Y,Y;U	R12B,Y;l	Y,W;B	W,(F)(Q*1);I	O,$1;R	ad;T	a9;af:S	N,N;T	a8

TEXT ·Fn1135(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),Q;A(F)(Q*1),Q;I	Q,$1;R	a2;E	56(K),Q;U(Q)(F*1),Q;I	Q,$6;R	a1;E	48(K),D;A(D)(F*1),D;E	16(D),K;A(K)(F*1),K;J	K,K;X	a0;E	20(D),H;T	a5;a0:E	8(G),D;A$2,(F)(D*1)
c
a1:V$48,K;A$671,N;A$1,H;S	P,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn1125(SB)
B	m+0(FP),F
I	40(F),$0;R	a3
c
a2:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$1,K;S	G,G;A	G,N;A	G,H;A	G,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:
c
a4:
c
a5:A	H,N;U(N)(F*1),N;E-48(N),P;AG$32,N;V$-97,N;I	P,$10;Au	R8B;U	R8B,P;I	N,$6;Au	DIB;U	DIB,N;AG	N,P;J	P,P;X	a6;q	H;E(D)(K*1),N;E	20(N),N;I	N,H;AU	a5;E	8(G),D;A$3,(F)(D*1)
c
a6:E	8(G),D;A$2,(F)(D*1)
c

TEXT ·Fn11414(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	8(K),F;A(F)(G*1),H;J	H,H;X	a2;E	4(H),N;A(N)(G*1),N;AD$6,N;AM	a1;A	H,P;A(P)(G*1),Q;E-1(Q),O;A	O,(G)(P*1);I	Q,$1;R	a1
A	K,l0+8(FP)
A	F,36a;AD$7,N;AB	a0;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,F
A	l0+8(FP),K
T	a1;a0:A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;A	36a,F
A	l0+8(FP),K
a1:A$0,(G)(F*1);a2:E	12(K),F;A(F)(G*1),K;J	K,K;X	a7;E	4(K),H;A(G)(H*1),H;AD$6,H;AM	a6;A	K,N;A(G)(N*1),P;E-1(P),Q;A	Q,(G)(N*1);I	P,$1;R	a6;A	F,36a;AD$7,H;AB	a3;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;A	36a,F;T	a6;a3:B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:
c
a5:B	32(G),G;A	36a,F;a6:A$0,(G)(F*1);a7:
c

TEXT ·Fn11554(SB),$88-24
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;A	80(D),P;A	P,76a;E-32(P),Q;A	Q,80(D);E-24(P),Q;A	H,(F)(Q*1);E	4(H),Q;A(Q)(F*1),Q;E-16(P),O;A	K,W;A	G,Y;AR(Y)(F*1),d;J$64,Q;A$262,Q;A$6,Z;u	Z,Q;A	Q,(F)(O*1);AF(d),Q;A(F)(W*1),K;I	Q,$57;AZ	a3;I	Q,$47;AZ	a0;I	Q,$45;R	a3;E	1(G),Q;U(Q)(F*1),Q;V$-58,Q;U	R9B,Q;I	Q,$246;AM	a3;a0:U(F)(Y*1),Q;I	Q,$45;AW	R10B;U	R10B,O;E(O)(G*1),W;A	W,W;l	F,W;AF(W),W;I	N,$1;SETHI	R13B;U	R13B,d;j	W,$48;AW	R15B;U	R15B,Z;J	d,Z;R	a2;A	N,d;t	O,d;I	d,$19;AZ	a1;I	Q,$45;A$1,Q;A$2,d;Af	d,Q;E-8(P),d;l$-48,W;A	d,d;B	W,(F)(d*1);I	N,Q;X	a7;A	O,Q;Av	O;V	N,O;E(Q)(G*1),Q;E	1(Q),Q;T	ac;a1:S	H,H;T	a6;a2:S	H,H;T	a6;a3:E-24(P),H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn13293(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;a4:A	76a,D;A	D,80(F)
c
a5:
c
a6:J	H,H;X	a3;E-8(P),H;B(F)(H*1),G;E-24(P),N;B D,(g);A K,8a;B G,16a;A N,24a;M ·gcasmFwdFn13303(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a5;T	a4;a7:U(F)(Y*1),Q;I	Q,$45;R	a9;AR-1(W),Q;AA	Q,Q;AI	a8;S	H,H;T	a6;a8:BC	W;B	W,(F)(d*1);T	aa;a9:AA	W,W;AI	aa;S	H,H;T	a6;aa:A$1,H;T	a6;ab:AP	O;q	Q;ac:A	Q,Z;U(F)(Z*1),Z;V$-48,Z;U	R15B,H;I	H,$9;AU	ad;l	W,W;AR(W)(W*4),W;A	Z,Z;U	R15B,Z;l	Z,W;B	W,(F)(d*1);I	O,$1;R	ab;T	a7;ad:S	H,H;T	a6

TEXT ·Fn11584(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	K,H;A(H)(F*1),H;J	H,H;X	a3
B	D,m+0(FP)
A	G,l1+12(FP)
B	·_consts+696(SB),P;A(P)(F*1),F;J	N,N;u	N,F;A	F,44a;S	N,N;T	a1;a0:A	48a,N;q	N;A	F,K;A	G,H
A	l1+12(FP),G
A	44a,F;a1:I	G,$-1;AS	R8B;U	R8B,P;I	G,N;SETLE	R9B;U	R9B,Q;J	P,Q;R	a3;A	K,52a;A	N,48a;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,56a;E	28(D),K;s$-8,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),F;E	16(D),H;A	56a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);A	52a,H;A	H,P;A(P)(F*1),P;J	N,N;X	a2;E	20(D),Q;A	P,K;T	a6;a2:A	D,60a;E(D)(N*1),H;E	20(H),H;A	H,H;z$0,(F)(H*1);A	44a,K;A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13309(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a4;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;A	52a,F;V$32,F;A	F,H;A(H)(G*1),G;J	G,G;R	a0;a3:
c
a4:
c
a5:q	Q;a6:A	P,O;U(F)(O*1),O;B	·_consts+704(SB),W;V	W,O;U(F)(O*1),O;A	Q,W;z	R10B,(F)(W*1);q	P;E(K)(N*1),O;I	P,O;AM	a5;T	a2

TEXT ·Fn11602(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),N;A	N,60a;E-16(N),F;B	32(D),H;A	F,80(D);I	G,$3;R	a0;A	K,P;n(H)(P*1),P;E	2(K),Q;A	Q,Q;U(Q)(H*1),Q;S$26980,P;S$101,Q;AG	Q,P;J	P,P;X	a2;T	a3;a0:I	G,$4;R	a1;A	K,P;A(H)(P*1),P;I	P,$1953069157;X	a2;T	a3;a1:I	G,$5;R	a3;A	K,P;A(H)(P*1),P;E	4(K),Q;A	Q,Q;U(Q)(H*1),Q;S$1852796003,P;S$101,Q;AG	Q,P;J	P,P;R	a3;a2:A	F,P;A	K,(H)(P*1);A$2,K;A$9553145,G;A	F,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;T	a5;a3:B	·_consts+696(SB),F;A(F)(H*1),F;A	G,N;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13311(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a5;a4:
c
a5:A	60a,D;A	D,80(F)
c

TEXT ·Fn11608(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;B	·_consts+712(SB),O;A(O)(F*1),O;J	O,O;R	a4;S	F,F;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	N,l2+16(FP)
S	G,G;A	N,P;A	H,Q;A	F,N;A	G,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn11537(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;X	a1;B	32(F),G
A	l1+12(FP),F
A	F,K;A$48,(G)(K*1)
A	l2+16(FP),K
V$12,K;A(K)(G*1),K;E	32(F),H;A	K,(G)(H*1)
A	l0+8(FP),K
A	K,H;B(G)(H*1),H;V$8,K;A(K)(G*1),K;E	36(F),N;A$0,(G)(N*1);E	16(F),N;A	K,(G)(N*1);E	8(F),K;B	H,(G)(K*1);E	24(F),K;B$0,(G)(K*1);V$40,F;B$0,(G)(F*1);S	D,D;T	a2;a1:A$-1,D;a2:
A D,r0+24(FP)
c
a3:S	D,D
A D,r0+24(FP)
c
a4:E	12(O),W;A(W)(F*1),W;J	W,W;X	a5;A	W,W;U(F)(W*1),W;I	W,$1;R	a6;a5:V$32,O;A(O)(F*1),O;J	O,O;R	a4;S	F,F;T	a0;a6:A	O,F;T	a0

TEXT ·Fn11660(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;B	·_consts+720(SB),F;A(G)(F*1),F;E	4(F),H;A(H)(G*1),H;A	F,N;A(N)(G*1),P;A	H,Q;t	P,H;I	H,$32;AM	a0;E	32(P),F;A	F,(G)(N*1);T	a1;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,44a;t	F,Q;I	Q,$48;A$48,G;CMOVLLS	G,Q;A	Q,40a;A	Q,K;B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),G;E	8(D),F;A	44a,K;A	K,(G)(F*1);B	·_consts+720(SB),F;A	D,(G)(F*1);E	4(D),F;A	40a,K;V	D,K;A	K,(G)(F*1);A	D,F;E	48(D),K;A	K,(G)(F*1);E	16(D),P
A	l0+8(FP),K
a1:E	2(P),F;AY$0,(G)(F*1);A	P,F;AY	K,(G)(F*1);E	8(P),F;A$0,(G)(F*1);B	·_consts+728(SB),F;A(F)(G*1),F;E	4(P),K;A	F,(G)(K*1);A	P,D
A D,r0+16(FP)
c
a2:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn11681(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
AE	AL,(D);J	P,P;X	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
B	32(D),F;E	12(G),Q;S	G,G;T	a2;a0:
c
a1:B	32(D),O;A	68a,Q;V$4,Q
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),N
A	F,G;B	O,F;a2:A	G,64a;A	Q,68a;J	G,G;X	a6;A	K,O;B	O,72a;A(F)(O*1),W;J	W,W;R	a3;A$2,d;T	a4;a3:E	16(W),Y;A(F)(Y*1),Y;E	2(Y),d;E	4(K),Z;A(F)(Z*1),Z;I	Z,d;AU	a5;a4:A	d,60a;A	d,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13743(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a7;B	32(D),F;B	72a,P;A(P)(F*1),W;E	16(W),Q;A(Q)(F*1),Y;A	64a,G
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),N
A	68a,Q;B	P,O;A	60a,d
A	l4+24(FP),P
a5:E(W)(Y*1),W;E	20(W),W;A	W,W;AY$8236,(F)(W*1);A(F)(O*1),O;V$16,O;A	d,(F)(O*1);a6:A	Q,P;A(F)(P*1),G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11674(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A	64a,F;q	F
A	l4+24(FP),P
I	P,F;R	a1;T	a0;a7:
c

TEXT ·Fn11923(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	80(D),H;E-32(H),P;A	P,80(D);E	8(G),Q;A(Q)(F*1),Q;I	Q,$1;X	a0;A$-1,G;T	a5;a0:
B	D,m+0(FP)
B	·_consts+736(SB),Q;A(Q)(F*1),Q;I	Q,P;AM	a1;B D,(g);M ·gcasmFwdFn11863(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;M Hp24(SB);T	a6;a1:
A	K,l0+8(FP)
A	N,l2+16(FP)
A	H,60a;B	·_consts+744(SB),N;E	12(G),P;A(P)(F*1),G;A	G,64a;E-24(H),K;A	K,68a;A(N)(F*1),F;A	F,56a;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11891(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A	56a,K;A	68a,G;A	64a,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11892(SB)
B	m+0(FP),D
I	40(D),$0;R	a3
A	l2+16(FP),F
I	F,$18;R	a2
A	l0+8(FP),K
A$52,G;A	68a,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11887(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;B	F,D;A	60a,H;S	G,G;T	a5;a2:
A	l0+8(FP),K
A$51,G;A	68a,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11887(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+24(FP)
c
a4:B	32(F),G;E	16(D),K
A	l2+16(FP),H
A	H,(G)(K*1);B	F,D;A	60a,H;S	G,G;a5:A	H,80(D);A	G,D
A D,r0+24(FP)
c
a6:T	a6

TEXT ·Fn12057(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	80(D),P;E-16(P),Q;A	Q,80(D);E	28(K),Q;A(Q)(F*1),O;E	8(G),W;U(F)(W*1),W;C	W,Y;AD	Y,O;AB	a0;A$1,G;T	a6;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	P,56a;J$29360128,O;X	a2;I	W,$8;R	a2
A	N,l2+16(FP)
A	Q,60a;E	20(K),H;A(H)(F*1),H;A	G,Q;A(Q)(F*1),Q;V$16,Q;A(Q)(F*1),N;E	24(K),Q;A	Q,Q;B(F)(Q*1),Q;E-8(P),O;B	Q,(F)(O*1);E-8(P),G;A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn12058(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a1;B	F,D;A	56a,P;A$1,G;T	a6;a1:B	32(F),P;A	60a,Q;A(Q)(P*1),O;B	F,D
A	l1+12(FP),G
A	l2+16(FP),N
a2:A	O,K;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn12049(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a3;B	F,D;A	56a,P;A$1,G;T	a6;a3:B	F,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn12059(SB)
B	m+0(FP),F
I	40(F),$0;X	a5;a4:S	D,D
A D,r0+24(FP)
c
a5:B	F,D;A	56a,P;S	G,G;a6:A	P,80(D);A	G,D
A D,r0+24(FP)
c

TEXT ·Fn12066(SB),$64-8
L
B m+0(FP),D
B	32(D),F;A	80(D),N;E-16(N),H;A	H,80(D);B	·_consts+176(SB),P;A(F)(P*1),P;J	P,P;R	a6;A	N,52a;B	·_consts+712(SB),P;A(F)(P*1),P;A(P)(F*1),P;E	24(P),Q;U(F)(Q*1),Q;I	Q,$92;AU	a0;I	Q,$84;X	a3;E-85(Q),O;I	O,$1;v	a1;I	Q,$87;X	a3;A$8541905,P;T	a4;a0:I	Q,$93;X	a3;E-94(Q),O;I	O,$1;AU	a2;a1:M Hp24(SB);T	a7;a2:I	Q,$96;X	a3;A$8541857,P;T	a4;a3:V$16,P;A(P)(F*1),P;B	·_consts+752(SB),Q;E(Q)(P*4),P;A	P,P;A(F)(P*1),P;a4:
B	D,m+0(FP)
A	H,Q;A	P,(F)(Q*1);S	K,K;A$8635152,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,D;A	52a,N;T	a6;a5:
c
a6:A	N,80(D)
c
a7:T	a7

TEXT ·Fn1212(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),Q;A(Q)(F*1),Q;I	Q,$1;R	a1;B	·_consts+96(SB),Q;E	56(K),O;U(O)(F*1),O;E	48(K),W;A(Q)(F*1),Q;I	O,$8;R	a5;J	Q,Q;X	a4;A	W,O;A(F)(O*1),O;V$16,O;A(F)(O*1),O;I	O,Q;X	a4;E	16(Q),Y;U(F)(Y*1),Y;AD$0,Y;AB	a7;E	312(O),Y;A(Y)(F*1),Y;J	Y,Y;X	a0;V$328,O;A(O)(F*1),O;AP	Y;T	aa;a0:S	Y,Y;T	a8;a1:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$1,G;S	F,F;S	K,K;S	H,H;S	N,N;T	a3;a2:
c
a3:A	N,P;A	K,N;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;a4:
c
a5:J	Q,Q;R	a6;A$9,G;A$1,F;S	K,K;A$18,H;A	W,N;T	a3;a6:V$4,Q;A(Q)(F*1),K;V$20,K;A$3,G;A$1,F;S	H,H;A	W,N;T	a3;a7:V$8,O;A(O)(F*1),O;I	O,Q;AW	R12B;U	R12B,Y;X	a8;J	O,O;R	a7;a8:J	Y,Y;R	a4;T	a5;a9:V$4,O;AP	Y;aa:A	O,d;A(F)(d*1),d;I	d,Q;AW	R13B;U	R13B,d;X	ab;J	Y,Y;R	a9;A	d,Y;T	a8;ab:A	d,Y;T	a8

TEXT ·Fn12134(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;B	H,64a;A	G,(F)(H*1);E	12(G),H;A(H)(F*1),H;E	4(G),P;A	P,60a;A(P)(F*1),P;E	8(G),Q;A	Q,56a;A(Q)(F*1),F;V	K,H;E(P)(K*1),G;E(F)(K*1),N;A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13664(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),G;A	60a,F;A(F)(G*1),F
A	l0+8(FP),H
E(F)(H*1),N;E	9(N),N;A	N,N;U(N)(G*1),N;V	H,F;J	N,N;X	a0;A	F,F;A(F)(G*1),N;A(N)(G*1),P;E-1(P),Q;A	Q,(G)(N*1);I	P,$1;R	a0;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),G
A	l0+8(FP),H
a0:A	56a,F;A(G)(F*1),F;E(F)(H*1),N;E	9(N),N;A	N,N;U(G)(N*1),N;V	H,F;J	N,N;X	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),N;E-1(N),P;A	P,(G)(H*1);I	N,$1;R	a3;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;X	a2;a1:S	D,D
A D,r0+16(FP)
c
a2:B	32(G),G;a3:B	64a,F;A(G)(F*1),D;V$28,D
A D,r0+16(FP)
c

TEXT ·Fn12179(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;B	H,64a;A	G,(F)(H*1);E	12(G),H;A(H)(F*1),H;E	4(G),P;A	P,60a;A(P)(F*1),P;E	8(G),Q;A	Q,56a;A(Q)(F*1),F;V	K,H;E(P)(K*1),G;E(F)(K*1),N;A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13662(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),G;A	60a,F;A(F)(G*1),F
A	l0+8(FP),H
E(F)(H*1),N;E	9(N),N;A	N,N;U(N)(G*1),N;V	H,F;J	N,N;X	a0;A	F,F;A(F)(G*1),N;A(N)(G*1),P;E-1(P),Q;A	Q,(G)(N*1);I	P,$1;R	a0;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),G
A	l0+8(FP),H
a0:A	56a,F;A(G)(F*1),F;E(F)(H*1),N;E	9(N),N;A	N,N;U(G)(N*1),N;V	H,F;J	N,N;X	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),N;E-1(N),P;A	P,(G)(H*1);I	N,$1;R	a3;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;X	a2;a1:S	D,D
A D,r0+16(FP)
c
a2:B	32(G),G;a3:B	64a,F;A(G)(F*1),D;V$28,D
A D,r0+16(FP)
c

TEXT ·Fn12192(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;B	H,64a;A	G,(F)(H*1);E	12(G),H;A(H)(F*1),H;E	4(G),P;A	P,60a;A(P)(F*1),P;E	8(G),Q;A	Q,56a;A(Q)(F*1),F;V	K,H;E(P)(K*1),G;E(F)(K*1),N;A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13667(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),G;A	60a,F;A(F)(G*1),F
A	l0+8(FP),H
E(F)(H*1),N;E	9(N),N;A	N,N;U(N)(G*1),N;V	H,F;J	N,N;X	a0;A	F,F;A(F)(G*1),N;A(N)(G*1),P;E-1(P),Q;A	Q,(G)(N*1);I	P,$1;R	a0;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),G
A	l0+8(FP),H
a0:A	56a,F;A(G)(F*1),F;E(F)(H*1),N;E	9(N),N;A	N,N;U(G)(N*1),N;V	H,F;J	N,N;X	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),N;E-1(N),P;A	P,(G)(H*1);I	N,$1;R	a3;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;X	a2;a1:S	D,D
A D,r0+16(FP)
c
a2:B	32(G),G;a3:B	64a,F;A(G)(F*1),D;V$28,D
A D,r0+16(FP)
c

TEXT ·Fn12376(SB),$40-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	12(G),H;A(H)(F*1),H;E	4(G),N;A(N)(F*1),N;E(N)(K*1),P;A	P,P;E(N)(K*1),Q;E	8(Q),Q;A	Q,Q;U(F)(Q*1),Q;E(H)(K*1),O;A(F)(P*1),W;I	Q,$10;R	a2;E	8(W),N;B(N)(F*1),N;E	16(W),Q;A(Q)(F*1),Q;E(H)(K*1),W;E	8(W),W;A	W,W;A	Q,(F)(W*1);A	O,Q;B	N,(F)(Q*1);A(F)(P*1),N;A(F)(N*1),O;E-1(O),W;A	W,(F)(N*1);I	O,$1;X	a0;E(H)(K*1),K;E	9(K),K;A	K,K;U(K)(F*1),K;J	K,K;X	a3;A(F)(Q*1),K;q(F)(K*1);T	a3;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A(F)(P*1),K;B D,(g);A K,8a;M ·gcasmFwdFn11458(SB)
B	m+0(FP),G
I	40(G),$0;R	a1
A	l1+12(FP),G
T	a3;a1:S	D,D
A D,r0+16(FP)
c
a2:E(N)(K*1),N;E	4(N),N;A	N,N;B(F)(N*1),N;E(H)(K*1),K;E	4(K),K;A	K,K;B	N,(F)(K*1);A	O,K;A	W,(F)(K*1);a3:E	28(G),D
A D,r0+16(FP)
c

TEXT ·Fn12398(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,Q;B	Q,72a;A	G,(F)(Q*1);E	4(G),O;E	8(G),W;A(W)(F*1),W;E(W)(K*1),Y;E	8(Y),Y;A	Y,Y;U(Y)(F*1),Y;A(O)(F*1),O;E(W)(K*1),d;J	Y,Y;R	a0
A	G,l1+12(FP)
A	O,64a;A	K,G;A	W,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn12090(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),K
B	72a,Q;A	64a,O;A$28089048,d;a0:E	32(G),W;A	W,68a;A(W)(F*1),Y;E(Y)(K*1),Z;E	8(Z),Z;A	Z,Z;U(F)(Z*1),Z;V	K,Y;I	Z,$12;R	a1;A	Y,Z;A(F)(Z*1),Y;a1:E(O)(K*1),F;A	Y,N;A	G,H;A	K,P;A	F,K;A	d,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn12382(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G;A	68a,F;A(F)(G*1),F
A	l0+8(FP),H
E(H)(F*1),N;E	9(N),N;A	N,N;U(N)(G*1),N;V	H,F;J	N,N;X	a2;A	F,F;A(G)(F*1),H;A(H)(G*1),N;E-1(N),P;A	P,(G)(H*1);I	N,$1;R	a2;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),G;a2:B	72a,F;A(G)(F*1),D;V$56,D
A D,r0+16(FP)
c
a3:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn12410(SB),$48-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(G),H;A(H)(F*1),H;E(H)(K*1),N;E	8(N),N;A	N,N;U(F)(N*1),N;V	K,H;I	N,$12;R	a0;A	H,P;A(F)(P*1),H;E	8(H),P;U(P)(F*1),N;a0:U	DIB,N;I	N,$4;R	a3;A	H,N;B(F)(N*1),P;AR-1(P),Q;j	P,Q;AZ	a1;V$8,H;A$5,(F)(H*1);B$-4332462841530417152,Q;A$5,H;T	a2;a1:V$8,H;A(F)(H*1),H;a2:B	Q,(F)(N*1);E	12(G),N;A(N)(F*1),N;E(N)(K*1),P;E(N)(K*1),O;E	8(O),O;A	O,O;A	H,(F)(O*1);B	Q,H;At$32,Q;E(N)(K*1),K;E	4(K),K;A	K,K;A	Q,(F)(K*1);A	P,K;A	H,(F)(K*1);E	28(G),D
A D,r0+16(FP)
c
a3:
B	D,m+0(FP)
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn12409(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	a4;S	D,D
A D,r0+16(FP)
c
a4:
A D,r0+16(FP)
c

TEXT ·Fn12462(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(G),H;A(H)(F*1),H;E	8(G),N;A(N)(F*1),P;E(P)(K*1),Q;E	8(Q),Q;A	Q,Q;U(Q)(F*1),Q;V	K,H;V	K,P;I	Q,$6;R	a0;E	16(G),K;A(K)(F*1),K;A	P,N;A(N)(F*1),N;E(H)(K*4),K;A	K,K;A	N,(F)(K*1);T	a4;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,40a;A	N,44a;A	K,H;B	H,48a;A	G,(F)(H*1);A	P,K;B D,(g);A K,8a;M ·gcasmFwdFn13655(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F
A	l1+12(FP),H
V$16,H;A(H)(F*1),H;A	40a,N;E(N)(H*4),H;A	H,H;A	D,(F)(H*1);A	44a,H;A(H)(F*1),H
A	l0+8(FP),N
E(N)(H*1),P;E	9(P),P;A	P,P;U(P)(F*1),P;V	N,H;J	P,P;X	a3;A	H,H;A(F)(H*1),N;A(N)(F*1),P;E-1(P),Q;A	Q,(F)(N*1);I	P,$1;R	a3;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;X	a2;a1:S	D,D
A D,r0+16(FP)
c
a2:B	32(G),F;a3:B	48a,K;A(F)(K*1),G;a4:E	28(G),D
A D,r0+16(FP)
c

TEXT ·Fn12513(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;B	H,64a;A	G,(F)(H*1);E	12(G),H;A	H,60a;V$16,G;A	G,56a;A(G)(F*1),K;AK$2,K;A(H)(F*1),G;A	G,48a;B D,(g);A K,8a;M ·gcasmFwdFn13257(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F
A	l0+8(FP),H
A	48a,N;E(N)(H*1),P;E(H)(N*1),N;E	8(N),N;A	N,N;A$775,(F)(N*1);A	P,N;A	D,(F)(N*1);A	56a,N;U(N)(F*1),N;AD$1,N;AB	a0;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn13265(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),F;B	D,G
A	l0+8(FP),H
a0:B	64a,N
A	l1+12(FP),P
A	P,(F)(N*1);A	60a,N;A(F)(N*1),N;V	H,N;A	N,N;A(F)(N*1),K;E	4(P),N;A(N)(F*1),F;A	F,44a;V	H,F;A	F,52a;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;X	a1;B	32(F),G;T	a4;a1:B	F,D;B D,(g);M ·gcasmFwdFn12079(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),G
A	l0+8(FP),F
A	44a,H;E(H)(F*1),F;E	9(F),F;A	F,F;U(F)(G*1),F;J	F,F;X	a4;A	52a,F;A	F,F;A(G)(F*1),H;A(H)(G*1),N;E-1(N),P;A	P,(G)(H*1);I	N,$1;R	a4;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;X	a3;a2:S	D,D
A D,r0+16(FP)
c
a3:B	32(G),G;a4:B	64a,F;A(G)(F*1),D;V$28,D
A D,r0+16(FP)
c

TEXT ·Fn12734(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(G),H;A(H)(F*1),H;E(K)(H*1),N;A	N,N;B(N)(F*1),N;E	4(K),P;A(P)(F*1),P;E	12(G),Q;V(F)(Q*1),P;E(K)(H*1),H;E	8(H),H;E	8(P),Q;A	P,P;A	H,H;A(H)(F*1),O;A	O,(F)(Q*1);B	N,(F)(P*1);U(F)(H*1),H;I	H,$10;X	a0
B	D,m+0(FP)
A	Q,52a;B	P,64a;A	K,K;B	K,56a;A	G,(F)(K*1);B D,(g);M ·gcasmFwdFn11437(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F;A	D,H;B$111669149697,P;B	P,(F)(H*1);B	64a,H;B(H)(F*1),P;A	52a,Q;A(Q)(F*1),O;E	24(D),W;A$0,(F)(W*1);E	16(D),W;A	O,(F)(W*1);E	8(D),O;B	P,(F)(O*1);A$778,(F)(Q*1);A	D,(F)(H*1);B	G,D;A$8,K;A$8990083,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;R	a1;B	32(F),F;B	56a,K;A(K)(F*1),G;a0:E	28(G),D
A D,r0+16(FP)
c
a1:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn12755(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;B	H,56a;A	G,(F)(H*1);E	8(G),P;A	P,52a;A(P)(F*1),Q;E(K)(Q*1),O;E	8(O),O;A	O,O;U(O)(F*1),O;V	K,Q;I	O,$6;X	a0;S	K,K;A$8850268,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),G;A	52a,F;A(F)(G*1),F
A	l0+8(FP),H
E(F)(H*1),N;E	9(N),N;A	N,N;U(N)(G*1),N;V	H,F;J	N,N;X	a4;A	F,H;A(H)(G*1),H;A(H)(G*1),N;E-1(N),P;A	P,(G)(H*1);I	N,$1;X	a1;T	a4;a0:E	4(G),H;A(H)(F*1),K;A	Q,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn12754(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),G;A	52a,F;A(F)(G*1),F
A	l0+8(FP),H
E(F)(H*1),N;E	9(N),N;A	N,N;U(N)(G*1),N;V	H,F;J	N,N;X	a4;A	F,H;A(H)(G*1),H;A(H)(G*1),N;E-1(N),P;A	P,(G)(H*1);I	N,$1;R	a4;a1:A	F,F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;X	a3;a2:S	D,D
A D,r0+16(FP)
c
a3:B	32(G),G;a4:B	56a,F;A(G)(F*1),D
A D,r0+16(FP)
c

TEXT ·Fn12801(SB),$40-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(K),H;A(H)(F*1),H;E	12(G),N;E	4(G),P;A(P)(F*1),P;E(K)(P*1),Q;A	Q,Q;E(K)(P*1),O;E	8(O),O;A	O,O;U(F)(O*1),O;V(F)(N*1),H;A(F)(Q*1),N;I	O,$10;R	a2;E	8(N),P;B(F)(P*1),P;E	16(N),Q;A(Q)(F*1),Q;E	8(H),O;A	Q,(F)(O*1);A	H,Q;B	P,(F)(Q*1);A	N,P;A(F)(P*1),O;E-1(O),W;A	W,(F)(P*1);I	O,$1;X	a0;E	9(H),K;U(K)(F*1),K;J	K,K;X	a3;A(F)(Q*1),K;q(F)(K*1);T	a3;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn11458(SB)
B	m+0(FP),G
I	40(G),$0;R	a1
A	l1+12(FP),G
T	a3;a1:S	D,D
A D,r0+16(FP)
c
a2:E(K)(P*1),K;E	4(K),K;A	K,K;B(F)(K*1),K;E	4(H),P;B	K,(F)(P*1);A	H,K;A	N,(F)(K*1);a3:E	28(G),D
A D,r0+16(FP)
c

TEXT ·Fn1282(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),N;A	96(D),F;A	N,H;t	F,H;I	H,$65536;AI	a0;M Hp24(SB);T	a7;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,60a;B	32(D),F;E-16(N),H;A	H,80(D);E	28(K),P;A(P)(F*1),K;B	·_consts+104(SB),P;A(P)(F*1),P;E-12(N),Q;A	P,(F)(Q*1);A	H,P;E-4(N),Q;A	Q,(F)(P*1);A$9242667,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;I	D,$-1;X	a4;B	32(F),H;A	60a,P;E-4(P),Q;A(H)(Q*1),Q;A(Q)(H*1),Q;V$-8,Q;A	Q,Q;A(Q)(H*1),K;J	K,K;X	a2;E	44(K),N;A(N)(H*1),N;V$44,N;l	N,H;C(H),H;B	64(F),N;j	N,H;v	a6;B	56(F),N;y$4,H;B(N)(H*1),D;B	8(N)(H*1),H;B	Ty3(SB),N;j	D,N;R	a5;B(H),G;B	F,D;B	H,F;k$-32;M	G;k$32
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;J	D,D;R	a1
A	l1+12(FP),D
V$8,D;A$3,(F)(D*1);B	G,F;T	a4;a1:
A	l1+12(FP),D
V$8,D;A$2,(F)(D*1);B	G,F;T	a4;a2:B	F,D;S	K,K;A$9049024,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:
c
a4:A	60a,D;A	D,80(F)
c
a5:B	N,K;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn12828(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(G),H;A(H)(F*1),H;E(K)(H*1),N;E	8(N),N;A	N,N;U(N)(F*1),N;E(K)(H*1),P;I	N,$7;X	a3;A	K,N;A	G,(F)(N*1);E(K)(H*1),G;E	12(G),G;A	G,G;A(G)(F*1),G;I	G,$-1;X	a8;B	·_consts+760(SB),N;A(F)(N*1),N;E(G)(G*2),Q;E(N)(Q*4),O;A	O,O;A(O)(F*1),W;E-1(W),Y;I	Y,$-3;AU	a0;V$10,W;U(W)(F*1),Y;I	Y,$255;X	a0;AP	Y;z	R12B,(F)(W*1);a0:A$0,(F)(O*1);E(N)(Q*4),N;E	8(N),N;A	N,N;A(N)(F*1),N;I	N,G;X	a1;A	H,32a;A	P,36a;A	G,40a;A	Q,44a;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn13277(SB)
B	m+0(FP),D
B	32(D),F;A	40a,G
A	l0+8(FP),K
A	32a,H;A	36a,P;A	44a,Q;a1:B	·_consts+768(SB),N;A(N)(F*1),O;AP	O;I	G,O;R	a8;J	G,G;X	a2;B	·_consts+760(SB),O;A(F)(O*1),O;E(O)(Q*4),Q;E-12(Q),Q;T	ac;a2:S	G,G;T	aa;a3:E(H)(K*1),H;E	9(H),H;A	H,H;U(F)(H*1),H;J	H,H;X	a7;A	P,H;A(H)(F*1),H;A(H)(F*1),N;E-1(N),Q;A	Q,(F)(H*1);I	N,$1;R	a7;A	K,H;A	G,(F)(H*1);a4:A	P,G;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),G;T	a6;a5:S	D,D
A D,r0+16(FP)
c
a6:
A	l0+8(FP),F
A	F,F;A(G)(F*1),G;a7:E	28(G),D
A D,r0+16(FP)
c
a8:E(H)(K*1),G;E	9(G),G;A	G,G;U(F)(G*1),G;J	G,G;R	a9;B	F,G;T	a6;a9:A	P,G;A(F)(G*1),G;A(G)(F*1),H;E-1(H),N;A	N,(F)(G*1);I	H,$1;X	a4;B	F,G;T	a6;aa:A	G,(F)(N*1);T	a8;ab:AP	G;V$-12,Q;ac:A	Q,O;A(F)(O*1),O;J	O,O;R	aa;I	G,$1;R	ab;S	G,G;T	aa

TEXT ·Fn12881(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	40(K),H;E	16(G),P;A(P)(F*1),Q;V(F)(H*1),Q;A	Q,Q;A(Q)(F*1),Q;J	Q,Q;R	a1
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,76a;A	P,72a;B	·_consts+776(SB),Q;A(Q)(F*1),Q;E	4(G),O;A(O)(F*1),O;A(O)(F*1),N;E	16(Q),O;A(O)(F*1),O;V$12,Q;A(Q)(F*1),Q;E	8(N),W;B(F)(W*1),W;AG	W,Q;E(O)(Q*4),Q;A	Q,Q;A(Q)(F*1),Q;I	Q,$-1;X	a0;E(O)(Q*1),Y;E	24(Y),Y;A	Y,Y;A(Y)(F*1),Y;V	O,Q;I	Y,N;X	a2;A	N,68a;A	O,60a;B	W,80a;T	a8;a0:S	Q,Q;T	a2;a1:E	12(G),H;A(F)(H*1),H;V	H,K;A	K,K;A	Q,(F)(K*1);E	28(G),D
A D,r0+16(FP)
c
a2:A	Q,Q;A(F)(Q*1),Q;E	16(Q),O;U(F)(O*1),O;AD$3,O;AM	a7;A	K,O;B	O,88a;A	G,(F)(O*1);E	26(G),W;U(W)(F*1),W;I	W,$1;R	a3;E	8(G),W;A(W)(F*1),W;A(W)(F*1),F;T	a4;a3:S	F,F;a4:A	Q,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13379(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),G;B	·_consts+176(SB),F;A(F)(G*1),F;J	F,F;R	a5
A	l0+8(FP),K
A	76a,H;A	72a,P;B	G,F;A	D,Q
A	l1+12(FP),G
T	a7;a5:B	88a,F;A(F)(G*1),D
A D,r0+16(FP)
c
a6:S	D,D
A D,r0+16(FP)
c
a7:A(F)(H*1),H;V(F)(P*1),H;A	H,H;A	Q,(F)(H*1);T	a1;a8:E	16(Q),d;B(F)(d*1),d;j	d,W;R	a9;J	Y,Y;X	a9;E	16(Y),d;A(F)(d*1),d;E	16(N),Z;A(F)(Z*1),Z;I	Z,d;R	a9;A	Q,64a;E	20(Y),K;E	20(N),G;A	d,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	ab;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	68a,N;A	72a,P;A	64a,Q;A	60a,O;B	80a,W;B	H,F;A	76a,H;a9:V$12,Q;A(F)(Q*1),Q;I	Q,$-1;X	aa;E(Q)(O*1),Y;E	24(Y),Y;A	Y,Y;A(F)(Y*1),Y;V	O,Q;I	Y,N;R	a8;T	a2;aa:S	Q,Q;T	a2;ab:B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	68a,N;A	72a,P;B	H,F;A	64a,Q;A	76a,H;T	a2

TEXT ·Fn12903(SB),$48-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(G),H;A(H)(F*1),H;E(K)(H*1),N;E	9(N),N;A	N,N;U(N)(F*1),N;E(K)(H*1),P;J	N,N;X	a4
B	D,m+0(FP)
E(H)(K*1),H;E	8(H),H;A	H,H;A$0,(F)(H*1);A	P,H;A(H)(F*1),H;A	K,N;B	N,32a;A	G,(F)(N*1);A	H,G;A(G)(F*1),P;E-1(P),Q;A	Q,(F)(G*1);I	P,$1;X	a2;E	4(H),G;A(G)(F*1),G;I	G,$26;R	a0;E	17(H),G;U(G)(F*1),G;AD$1,G;AB	a1;E	8(H),P;A(P)(F*1),H;E	4(H),P;A(P)(F*1),G;a0:J$-1008,G;R	a1;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;B	32a,N;a1:A(F)(N*1),G;T	a5;a2:A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;B	32a,K;A(K)(F*1),G;T	a5;a3:S	D,D
A D,r0+16(FP)
c
a4:E(H)(K*1),K;E	8(K),K;A	K,K;A$0,(F)(K*1);a5:E	28(G),D
A D,r0+16(FP)
c

TEXT ·Fn12915(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(G),H;A(H)(F*1),H;A	K,N;B	N,48a;A	G,(F)(N*1);E(H)(K*1),G;E	12(G),G;A	G,G;A(G)(F*1),G;V	K,H;I	G,$-1;X	a0;E	12(K),P;A(P)(F*1),P;V$68,P;Aa$28,G,G;V(F)(P*1),G;E	26(G),P;U(F)(P*1),P;J$6,P;X	a0
A	K,l0+8(FP)
A	H,36a;V$8,G;A(G)(F*1),G;A	G,32a;V	G,K;B D,(g);A K,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),F;A	32a,G
A	l0+8(FP),H
E(H)(G*1),G;E	8(G),G;A	G,G;A$1,(F)(G*1);A	36a,H;B	48a,N;a0:A	H,G;A(G)(F*1),K;J	K,K;X	a5;B	G,40a;A	K,H;A(H)(F*1),P;E-1(P),Q;A	Q,(F)(H*1);I	P,$1;X	a1;E	4(K),H;A(H)(F*1),H;J$-1008,H;R	a4;B D,(g);A K,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F;B	40a,G;B	48a,N;T	a4;a1:B D,(g);A K,8a;M ·gcasmFwdFn13596(SB)
B	m+0(FP),G
I	40(G),$0;X	a3;a2:S	D,D
A D,r0+16(FP)
c
a3:B	32(G),F;B	40a,G;B	48a,N;a4:A$0,(F)(G*1);a5:A(F)(N*1),D;V$28,D
A D,r0+16(FP)
c

TEXT ·Fn12958(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;B	H,64a;A	G,(F)(H*1);E	12(G),H;A(H)(F*1),H;E	4(G),P;A	P,60a;A(P)(F*1),P;E	8(G),Q;A	Q,56a;A(Q)(F*1),F;V	K,H;E(P)(K*1),G;E(F)(K*1),N;A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13684(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),G;A	60a,F;A(F)(G*1),F
A	l0+8(FP),H
E(F)(H*1),N;E	9(N),N;A	N,N;U(N)(G*1),N;V	H,F;J	N,N;X	a0;A	F,F;A(F)(G*1),N;A(N)(G*1),P;E-1(P),Q;A	Q,(G)(N*1);I	P,$1;R	a0;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),G
A	l0+8(FP),H
a0:A	56a,F;A(G)(F*1),F;E(F)(H*1),N;E	9(N),N;A	N,N;U(G)(N*1),N;V	H,F;J	N,N;X	a3;A	F,F;A(G)(F*1),H;A(G)(H*1),N;E-1(N),P;A	P,(G)(H*1);I	N,$1;R	a3;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13802(SB)
B	m+0(FP),G
I	40(G),$0;X	a2;a1:S	D,D
A D,r0+16(FP)
c
a2:B	32(G),G;a3:B	64a,F;A(G)(F*1),D;V$28,D
A D,r0+16(FP)
c

TEXT ·Fn130(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	F,44a;E-16(F),H;E-1(G),N;B	32(D),P;A	H,80(D);I	N,$4;AM	a0;J	G,G;R	a5;E	16(K),H;A(P)(H*1),H;V$268,H;A(H)(P*1),H;J	H,H;R	a1;a0:
A	K,l0+8(FP)
B D,(g);A K,8a;M ·gcasmFwdFn13540(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a6;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn13279(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),F
A	l0+8(FP),K
V$-8,K;A	K,H;A(H)(F*1),F;J	F,F;X	a8;A	D,48a;A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn205(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,G;A	48a,D;T	a8;a1:E-4(F),H;A	H,52a;A$0,(P)(H*1);E-4(F),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13543(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;R	a2;B	F,G;T	a8;a2:B	32(F),G;A	52a,K;A(K)(G*1),K;J	K,K;X	a3;B	F,G;T	a8;a3:E	4(D),K;U(G)(K*1),K;AD$6,K;AB	a4;B	F,G;T	a8;a4:A	D,K;q(G)(K*1);B	F,G;T	a8;a5:B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13591(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	a7;a6:S	D,D
A D,r0+16(FP)
c
a7:B	F,G;a8:A	44a,F;A	F,80(G)
A D,r0+16(FP)
c

TEXT ·Fn13208(SB),$64-8
L
B m+0(FP),D
B	32(D),F;B	·_consts+784(SB),H;A(F)(H*1),G;I	G,$1073741824;AM	a0;B	·_consts+800(SB),H;U(F)(H*1),H;AD$0,H;AB	a1;a0:B	·_consts+792(SB),H;A(F)(H*1),K;E	131072(G),F;E(G)(G*1),H;I	G,$131072;BA	H,F;I	F,$1073741824;A$1073741824,H;CMOVLCC	H,F;A	F,52a;A	F,G;AC$2,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11469(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),G;B	·_consts+784(SB),F;A	52a,K;A	K,(G)(F*1);B	·_consts+792(SB),F;A	D,(G)(F*1)
c
a1:A$2,K;A$9825061,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13870(SB)
B	m+0(FP),F
I	40(F),$0;X	a3;a2:
c
a3:B	32(F),D;B	·_consts+800(SB),G;z$1,(D)(G*1);B	·_consts+808(SB),G;AY$257,(D)(G*1)
c

TEXT ·Fn13400(SB),$72-24
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
E-270(G),F;B	32(D),P;I	F,$3;AM	a5
B	D,m+0(FP)
A	K,l0+8(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
E	28(H),G;B	·_consts+816(SB),F;U(P)(F*1),F;s$-8,G;I	F,$1;R	a0;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn11413(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F;A$150,K;T	a3;a0:A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a2;a1:
c
a2:B	32(G),F;A$22,K;a3:E	16(D),H
A	l3+20(FP),N
A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);E	4(D),H;A	K,(F)(H*1);A	D,H;A$1,(F)(H*1);J	N,N;X	a4;B	F,56a;A	D,52a;E	20(D),K;B	G,D
A	l2+16(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	52a,D;B	56a,F
A	l3+20(FP),N
a4:
A	l0+8(FP),G
A	G,K;A	D,(F)(K*1);E(N)(D*1),D;E	20(D),D;A	D,D;z$0,(F)(D*1);E	8(G),D;A$262,(F)(D*1)
c
a5:E	8(K),D;V$-273,G;As	G;A	G,(P)(D*1)
c

TEXT ·Fn13501(SB),$72-12
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;Aj	a3
B	D,m+0(FP)
A	P,60a;B	32(D),H;E-32(P),N;A	N,80(D);A	K,N;A(H)(N*1),Q;J	Q,Q;X	a2;E	16(K),Q;A(Q)(H*1),O;J	O,O;Aj	a6;B(Q)(H*1),O;A$4294967295,W;B	W,(H)(Q*1);E-8(P),Q;B	O,(H)(Q*1);E	8(K),Q;B(H)(Q*1),Q;E-16(P),W;B	Q,(H)(W*1);B(H)(N*1),N;E-24(P),Q;B	N,(H)(Q*1);B	·_consts+824(SB),N;U(N)(H*1),N;C	O,Q;AD$2,N;AM	a0;B	·_consts+832(SB),N;A(H)(N*1),N;B	·_consts+840(SB),W;A(W)(H*1),W;AG	O,W;E(N)(W*4),O;A	O,O;A(O)(H*1),O;I	O,$-1;R	ab;S	O,O;T	aa;a0:B	·_consts+848(SB),N;A(H)(N*1),N;j	N,Q;v	a1;B	·_consts+832(SB),N;AC$4,O;V(H)(N*1),O;E	8(O),N;U(N)(H*1),N;J	N,N;R	aa;a1:S	G,G;T	a7;a2:E	8(K),F;B(H)(F*1),G;A$28089512,K;B D,(g);A K,8a;B G,16a;M ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,D;A	60a,P;T	a6;a3:M Hp24(SB);a4:AO	D,D;T	a4;a5:
c
a6:A	P,80(D)
c
a7:A	G,N;A(H)(N*1),N;A(N)(H*1),H;J	H,H;X	a6;B	64(D),N;C	H,H;j	N,H;v	a9;B	56(D),N;y$4,H;B(N)(H*1),Q;B	8(N)(H*1),F;B	Ty4(SB),K;j	Q,K;R	a8;B(F),G;E-24(P),K;k$-32;M	G;k$32
B	m+0(FP),G
I	40(G),$0;R	a5;B	G,D;A	60a,P;T	a6;a8:B	Q,D;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:A	O,G;T	a7;ab:E(O)(N*1),W;E	16(W),W;A	W,W;B(H)(W*1),W;E(O)(N*1),Y;j	W,Q;R	ac;E(O)(N*1),W;E	24(W),W;A	W,W;A(H)(W*1),W;J	W,W;X	ad;ac:E(O)(N*1),O;E	12(O),O;A	O,O;A(O)(H*1),O;I	O,$-1;R	ab;S	O,O;T	aa;ad:A	Y,G;T	a7

TEXT ·Fn13502(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,72a;E-16(H),P;A	P,76a;A	P,80(D);l	·_consts+856(SB),F;B(F),F;AA	F,F;X	a0;B$9223372036854775807,Q;j	F,Q;R	a1;A$1,K;A$8435400,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13872(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;M Hp24(SB);T	a4;a0:A$1,F;a1:B	F,80a;B D,(g);M ·gcasmFwdFn11436(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F;E	20(D),H
A	l0+8(FP),P
A	P,(F)(H*1);E	16(D),H
A	l1+12(FP),P
A	P,(F)(H*1);E	8(D),H;B	80a,P;B	P,(F)(H*1);A	D,H;B$107374182401,Q;B	Q,(F)(H*1);A	72a,H;V$-8,H;A$265,(F)(H*1);A	76a,N;A	N,H;A	D,(F)(H*1);B	G,D;A$28089512,K;B	P,G;B D,(g);A K,8a;B G,16a;A N,24a;M ·gcasmFwdFn13300(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;X	a3;a2:S	D,D
A D,r0+16(FP)
c
a3:B	32(F),G;A	D,K;A(G)(K*1),D;A	72a,G;A	G,80(F)
A D,r0+16(FP)
c
a4:T	a4

TEXT ·Fn13804(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	aa;a0:B	32(D),H;E-32(P),N;A	N,80(D);E	9(K),N;U(N)(H*1),N;J	N,N;R	a1;B	D,G;T	a7;a1:
B	D,m+0(FP)
A	K,N;A(N)(H*1),N;A	N,P;A(P)(H*1),Q;E-1(Q),O;A	O,(H)(P*1);I	Q,$1;R	a2;E	8(K),P;A$1,(H)(P*1);E	4(N),P;A(H)(P*1),P;s$15,P;B	·_consts+864(SB),Q;E(Q)(P*4),P;A	P,P;l	P,H;C(H),H;B	64(D),P;j	P,H;v	a9;B	56(D),P;y$4,H;B(P)(H*1),Q;B	8(P)(H*1),F;B	Ty4(SB),K;j	Q,K;R	a8;B(F),G;A	N,K;k$-16;M	G;k$16
B	m+0(FP),G
I	40(G),$0;X	a7;T	a6;a2:E	4(N),G;A(H)(G*1),G;I	G,$26;R	a4;E	17(N),G;U(G)(H*1),G;AD$1,G;AM	a3;B	D,G;T	a7;a3:E	8(N),F;A(F)(H*1),N;E	4(N),F;A(F)(H*1),G;a4:J$-1008,G;X	a5;B	D,G;T	a7;a5:A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),G
I	40(G),$0;X	a7;a6:
c
a7:V$32,80(G)
c
a8:B	Q,D;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn13808(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	a8;a0:
B	D,m+0(FP)
B	32(D),H;E-32(P),N;A	N,80(D);E	17(K),N;U(N)(H*1),N;J	N,N;X	a3
A	K,l0+8(FP)
E	8(K),N;A(N)(H*1),N;A	N,P;A(H)(P*1),Q;E-1(Q),O;A	O,(H)(P*1);E	4(N),P;A(P)(H*1),P;I	Q,$1;R	a1;s$15,P;B	·_consts+864(SB),Q;E(Q)(P*4),P;A	P,P;l	P,H;C(H),H;B	64(D),P;j	P,H;v	a7;B	56(D),P;y$4,H;B(P)(H*1),Q;B	8(P)(H*1),F;B	Ty4(SB),H;j	Q,H;R	a6;B(F),G;A	N,K;k$-16;M	G;k$16
B	m+0(FP),D
I	40(D),$0;R	a4
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn11458(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;T	a4;a1:I	P,$26;R	a2;E	17(N),G;U(G)(H*1),G;AD$1,G;AB	a3;E	8(N),G;A(G)(H*1),N;E	4(N),G;A(G)(H*1),P;a2:J$-1008,P;R	a3;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;R	a4
A	l0+8(FP),K
a3:B D,(g);A K,8a;M ·gcasmFwdFn11458(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:
c
a5:V$32,80(G)
c
a6:B	Q,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn1381(SB),$144-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);B D,(g);M ·gcasmFwdFn15451(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a3;J	D,D;X	a2;A	D,84a;B	G,D
A	l0+8(FP),K
A$9362624,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15466(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3;A	D,52a;A	84a,K;A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15462(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;l	·_consts+112(SB),H;C(H),H;B	64(D),N;j	N,H;v	ar;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty4(SB),K;j	P,K;R	aq;B(F),G;A	52a,K;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F;A	84a,H;A	H,N;A(F)(N*1),N;J	N,N;X	a1
A	l0+8(FP),G
A	G,N;B	N,128a;U(N)(F*1),P;J	P,P;X	a0;E	1(G),Q;A$9440385,K;A$7,O;T	al;a0:A$9440385,F;T	a7;a1:
A	l0+8(FP),G
T	a4;a2:S	D,D
A D,r0+16(FP)
c
a3:S	D,D
A D,r0+16(FP)
c
a4:A	G,72a;A	G,K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13814(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;X	a5;B	F,D;A	84a,K;B D,(g);A K,8a;M ·gcasmFwdFn15450(SB)
B	m+0(FP),G
I	40(G),$0;R	a3
A	l1+12(FP),D
A D,r0+16(FP)
c
a5:B	F,D;A	72a,K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn10879(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;A$0,G
A	l1+12(FP),H
u	H,G;a6:A	G,120a;B	F,D;A	84a,K;B D,(g);A K,8a;M ·gcasmFwdFn15450(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;A	120a,D
A D,r0+16(FP)
c
a7:S	K,K;a8:A	F,80a;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,112a;A	80a,G;A	G,G
B	m+0(FP),D
l	32(D),G;U(G),K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	112a,G;I	D,G;X	aa
B	m+0(FP),D
B	32(D),G;B	128a,F;U(F)(G*1),F;J	F,F;X	a9
A	l0+8(FP),H
E	1(H),N;A$9436976,K;A$16,P;T	af;a9:A$9436976,G;T	ab;aa:
A	l0+8(FP),G
V$7,G
B	m+0(FP),D
T	a4;ab:S	F,F;ac:A	G,76a;A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,104a;A	76a,G;A	G,G
B	m+0(FP),D
l	32(D),G;U(G),K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	104a,G;I	D,G;A$16,F;A$0,H;u	H,F
A	l0+8(FP),H
V	H,F;I	D,G;X	ad;A	F,G
B	m+0(FP),F
T	a6;ad:
B	m+0(FP),D
A	F,G;T	a4;ae:q	N;AP	P;A	Q,K;af:A	K,Q;U(G)(Q*1),Q;J	Q,Q;X	aj;J	P,P;X	ai;I	F,Q;X	ag;A	K,92a;A	Q,124a;A	N,60a;A	F,88a;A	P,56a;A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,108a
B	m+0(FP),D
A	124a,K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	108a,G;I	D,G;R	ah
B	m+0(FP),D
B	32(D),G;A	92a,K
A	l0+8(FP),H
A	60a,N;A	56a,P;ag:A	N,F;U(G)(F*1),F;E	1(K),Q;J	F,F;R	ae;A	Q,G;T	ab;ah:
B	m+0(FP),D
A	88a,F;A	92a,G;T	ac;ai:A	K,G;T	ac;aj:A	K,G;T	ac;ak:q	Q;AP	O;A	W,K;al:A	K,W;U(F)(W*1),W;J	W,W;X	ap;J	O,O;X	ao;I	P,W;X	am;A	K,100a;A	W,124a;A	Q,68a;A	P,96a;A	O,64a;A	P,K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,116a
B	m+0(FP),D
A	124a,K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	116a,G;I	D,G;R	an
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),G
A	100a,K;A	84a,H;B	128a,N;A	68a,Q;A	64a,O;am:A	Q,P;U(F)(P*1),P;E	1(K),W;J	P,P;R	ak;A	W,F;T	a7;an:
B	m+0(FP),D
A	96a,K;A	100a,F;T	a8;ao:A	K,F;A	P,K;T	a8;ap:A	K,F;A	P,K;T	a8;aq:B	P,D;B	Ty1(SB),G;M	Tsig(SB);ar:M	Tbnd(SB);AO	D,D

TEXT ·Fn14070(SB),$32-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;Aj	a0;B	32(D),F;B	·_consts+872(SB),H;A(F)(H*1),H;I	H,K;AZ	a1;J	K,K;a0:AI	a3;A$-1,D
A D,r0+16(FP)
c
a1:B	·_consts+880(SB),H;A(H)(F*1),H;J	H,H;X	a3;E(K)(K*4),N;E(H)(N*4),P;A	P,P;A(P)(F*1),P;J	P,P;Aj	a2;A	P,K;T	a3;a2:E(H)(N*4),H;E	8(H),H;A	H,H;U(F)(H*1),H;I	H,$1;X	a6;a3:
B	D,m+0(FP)
B	104(D),F;B	112(D),H;B	72(F),F;A	K,G;B	D,K;B	H,D;M	F;n	D,F;J	F,F;X	a4
B	m+0(FP),G
B	32(G),G;l	·_consts+280(SB),G;I	F,$76;A$8,K;Af	K,F;A	F,(G);A$-1,D;T	a5;a4:S	D,D;a5:
A D,r0+16(FP)
c
a6:B	·_consts+280(SB),G;A$8,(F)(G*1);A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn1412(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;J	K,K;R	a0;S	H,H;T	a2;a0:A	K,H;A(H)(F*1),H;J	H,H;R	a1;S	H,H;T	a2;a1:A	H,H;A(H)(F*1),H;a2:
B	D,m+0(FP)
J	H,H;X	a5;V$8,H;A(H)(F*1),K;J	K,K;X	a4
A	G,l1+12(FP)
A	K,52a;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a;E	28(D),K;s$-8,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),F;E	16(D),H;A	60a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a3;A	D,56a;B	F,64a;E	20(D),K;B	G,D;A	52a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	56a,D;B	64a,F;A	60a,N;a3:
A	l1+12(FP),G
E	8(G),K;A$262,(F)(K*1);A	G,G;A	D,(F)(G*1);E(D)(N*1),G;E	20(G),G;A	G,G;z$0,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a4:E	8(G),K;A$6,(F)(K*1);B	·_consts+120(SB),K;A(K)(F*1),K;A	G,G;A	K,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a5:A$11,K;A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;X	a7;a6:S	D,D
A D,r0+16(FP)
c
a7:A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn1415(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;J	K,K;R	a0;S	H,H;T	a2;a0:A	K,H;A(H)(F*1),H;J	H,H;R	a1;S	H,H;T	a2;a1:A	H,H;A(H)(F*1),H;a2:
B	D,m+0(FP)
J	H,H;X	a5;V$52,H;A(H)(F*1),K;J	K,K;X	a4
A	G,l1+12(FP)
A	K,52a;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a;E	28(D),K;s$-8,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),F;E	16(D),H;A	60a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a3;A	D,56a;B	F,64a;E	20(D),K;B	G,D;A	52a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	56a,D;B	64a,F;A	60a,N;a3:
A	l1+12(FP),G
E	8(G),K;A$262,(F)(K*1);A	G,G;A	D,(F)(G*1);E(D)(N*1),G;E	20(G),G;A	G,G;z$0,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a4:E	8(G),K;A$6,(F)(K*1);B	·_consts+120(SB),K;A(K)(F*1),K;A	G,G;A	K,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a5:A$11,K;A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;X	a7;a6:S	D,D
A D,r0+16(FP)
c
a7:A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn1416(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;J	K,K;R	a0;S	H,H;T	a2;a0:A	K,H;A(H)(F*1),H;J	H,H;R	a1;S	H,H;T	a2;a1:A	H,H;A(H)(F*1),H;a2:
B	D,m+0(FP)
J	H,H;X	a5;V$56,H;A(H)(F*1),K;J	K,K;X	a4
A	G,l1+12(FP)
A	K,52a;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a;E	28(D),K;s$-8,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),F;E	16(D),H;A	60a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a3;A	D,56a;B	F,64a;E	20(D),K;B	G,D;A	52a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	56a,D;B	64a,F;A	60a,N;a3:
A	l1+12(FP),G
E	8(G),K;A$262,(F)(K*1);A	G,G;A	D,(F)(G*1);E(D)(N*1),G;E	20(G),G;A	G,G;z$0,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a4:E	8(G),K;A$6,(F)(K*1);B	·_consts+120(SB),K;A(K)(F*1),K;A	G,G;A	K,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a5:A$11,K;A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;X	a7;a6:S	D,D
A D,r0+16(FP)
c
a7:A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn14229(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	144(K),F;A(F)(G*1),H;J	H,H;X	a0;A	F,52a;E	100(K),N;E	76(K),P;A(P)(G*1),Q;A(N)(G*1),O;As	Q;I	O,Q;X	a6;A	N,48a;A	P,44a;S	H,H;S	Q,Q;T	a8;a0:E	140(K),F;A(F)(G*1),H;I	H,$-1;X	a5;A	F,52a;A	H,40a;A	H,N;A(G)(N*1),N;I	N,$-1;X	a1;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn37849(SB)
B	m+0(FP),D
B	32(D),G;A	52a,F
A	l0+8(FP),K
A	40a,H;a1:E	4(H),N;A(N)(G*1),N;I	N,$-1;X	a2;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn37849(SB)
B	m+0(FP),D
B	32(D),G;A	52a,F
A	l0+8(FP),K
A	40a,H;a2:E	8(H),N;A(N)(G*1),N;I	N,$-1;X	a3;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn37849(SB)
B	m+0(FP),D
B	32(D),G;A	40a,H;a3:E	24(H),F;A	F,48a;E	20(H),F;A	F,44a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	48a,F;A(F)(G*1),K;A	44a,F;A(F)(G*1),G;I	G,K;X	a4;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
a4:A	40a,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,F;A$-1,(G)(F*1)
A	l0+8(FP),K
a5:E	136(K),F;A	F,52a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;A	52a,F;A$0,(G)(F*1)
c
a6:A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,F;A$0,(G)(F*1)
A	l0+8(FP),K
T	a0;a7:A	36a,N;V$12,N;A	N,H;A	F,Q;A	52a,F;a8:A	Q,32a;A	H,36a;A(G)(F*1),F;V	H,F;A	F,F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	32a,F;q	F;A	48a,H;A(H)(G*1),N;A	44a,P;V(G)(P*1),N;I	N,F;AU	a7;A	52a,F;A(F)(G*1),H;T	a6

TEXT ·Fn14297(SB),$32-12
L
B m+0(FP),D
B	32(D),F;B	·_consts+888(SB),H;A$0,(F)(H*1);B	·_consts+896(SB),H;A$0,(F)(H*1);B	·_consts+904(SB),H;A$0,(F)(H*1);B	·_consts+912(SB),H;A$0,(F)(H*1);B	·_consts+920(SB),H;A$0,(F)(H*1);B	·_consts+928(SB),H;q(F)(H*1);B	·_consts+936(SB),H;A$0,(F)(H*1);B	·_consts+944(SB),H;A$0,(F)(H*1);B	·_consts+952(SB),H;A$0,(F)(H*1);B	·_consts+960(SB),H;A$0,(F)(H*1);B	·_consts+968(SB),H;A$0,(F)(H*1);B	·_consts+976(SB),H;A$0,(F)(H*1);B	·_consts+984(SB),H;A$0,(F)(H*1);B	·_consts+992(SB),H;A$0,(F)(H*1);B	120(D),F;B	128(D),H;B	160(F),F;B	D,K;S	G,G;B	H,D;M	F;S	D,D
A D,r0+8(FP)
c

TEXT ·Fn14338(SB),$56-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;A	80(D),H;A	H,40a;E-32(H),N;A	N,80(D);E-48(K),P;A	P,P;B(P)(F*1),G;B$0,(F)(P*1);AA	G,G;X	a0;A	N,44a;B	120(D),F;B	128(D),H;B	272(F),F;B	D,K;B	H,D;k$-16;M	F;k$16
B	m+0(FP),D
B	32(D),F
A	l0+8(FP),K
A	40a,H;A	44a,N;a0:E-24(K),G;A	G,G;A(F)(G*1),P;A$0,(F)(G*1);E-8(K),G;A	G,G;A(F)(G*1),Q;A$0,(F)(G*1);E-24(H),G;A	P,(F)(G*1);E-32(K),G;A	G,G;B(F)(G*1),G;A	N,P;B	G,(F)(P*1);E-8(H),G;A	Q,(F)(G*1);E-16(K),G;A	G,G;B(F)(G*1),G;V$-16,H;B	G,(F)(H*1);A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;A	40a,K;V$-16,K;B D,(g);A K,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;R	a1
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),G
I	40(G),$0;X	a2;a1:
c
a2:A	40a,D;A	D,80(G)
c

TEXT ·Fn14402(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;E	196(K),Q;A(Q)(F*1),G;J	G,G;R	a2;E	204(K),Q;A(F)(Q*1),F;J	F,F;X	a5;A	Q,76a;A$9359026,G;A$1,N;S	H,H;A	H,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn14393(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;R	a0;S	D,D;T	a6;a0:B	32(F),P;A	76a,Q;A(Q)(P*1),G
A	l0+8(FP),K
E	208(K),Q;A(Q)(P*1),N;B	F,D;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn14400(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;R	a1;S	D,D;T	a6;a1:B	F,D
A	l0+8(FP),K
A$9358281,G;S	N,N;A	N,H;A	H,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn14393(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;R	a5;S	D,D;T	a6;a2:E	200(K),H;A(H)(F*1),N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn14399(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;X	a7;B	32(F),P
A	l0+8(FP),K
E	204(K),Q;A(Q)(P*1),G;J	G,G;X	a5;E	208(K),Q;A(Q)(P*1),N;B	F,D;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn14400(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:J	D,D;R	a5;S	D,D;T	a6;a5:A$1,D;a6:
A D,r0+16(FP)
c
a7:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn1444(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;J	K,K;R	a0;S	P,P;T	a2;a0:A	K,P;A(P)(F*1),P;J	P,P;R	a1;S	P,P;T	a2;a1:A	P,P;A(P)(F*1),P;a2:
B	D,m+0(FP)
J	P,P;X	a7;E	4(K),Q;A	Q,60a;A(Q)(F*1),O;J	O,O;X	a3;V$8,O;A(O)(F*1),W;I	W,$-1;X	a3;q	W;A	W,(F)(O*1);a3:A	G,Q;A(Q)(F*1),H;V$20,H;A	P,K;S	G,G;A$9021539,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn1785(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a8;J	D,D;X	a6;B	32(F),G;E	40(D),F;A(G)(F*1),K;A	60a,H;A(H)(G*1),H;I	K,$2;X	a4;A$2,(G)(F*1);a4:J	H,H;X	a5;E	8(H),F;A(F)(G*1),K;V$24,H;U(G)(H*1),H;I	H,$2;A$3,H;A$2,N;Af	N,H;I	K,H;Ag	K,H;A	H,(G)(F*1);a5:S	D,D
A D,r0+16(FP)
c
a6:A$-1,D
A D,r0+16(FP)
c
a7:A$11,K;A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;X	a9;a8:S	D,D
A D,r0+16(FP)
c
a9:A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn14445(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);J	K,K;X	a1;J	G,G;X	a0;B	32(D),F;A	K,H;U(H)(F*1),H;A	G,P;U(P)(F*1),P;I	P,H;R	a2;q	K;q	G;T	a6;a0:J	K,K;a1:A$-1,F;A$1,H;u	H,F;I	G,K;A$0,D;u	F,D
A D,r0+24(FP)
c
a2:J	N,N;X	a3;AF	R8B,G;AF	SIB,F;I	F,G;A$-1,G;A$1,F;AQ	F,G;T	a4;a3:S	D,D
A D,r0+24(FP)
c
a4:A	G,D
A D,r0+24(FP)
c
a5:q	K;q	G;A	P,H;a6:J	H,H;X	a8;J	N,N;X	a7;A	G,H;U(H)(F*1),H;A	K,P;U(P)(F*1),P;AP	N;I	P,H;X	a5;A	H,D;A	P,H;A	D,P;T	a2;a7:S	G,G;T	a4;a8:S	G,G;T	a4

TEXT ·Fn1471(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,56a;E-32(N),H;A	H,60a;A	H,80(D);E	28(K),H;A(H)(F*1),K;E-12(N),H;E-8(N),P;A	P,(F)(H*1);E-16(N),H;E-4(N),P;A	P,(F)(H*1);V$-16,N;A$8635180,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;I	D,$-1;X	a3;B	32(F),P
A	l0+8(FP),Q
V$16,Q;A(Q)(P*1),K;E-16(K),Q;A	Q,O;A(O)(P*1),O;J	O,O;R	a0;E	16(K),H;A(H)(P*1),H;V$4,H;A(H)(P*1),H;A	60a,N;A	N,Q;A	H,(P)(Q*1);B	F,D;S	K,K;A$9202913,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a1;T	a3;a0:A	O,O;A(O)(P*1),G;A	56a,O;E-4(O),W;A(W)(P*1),N;V$-8,O;A(O)(P*1),H;B	F,D;A	Q,K;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn1446(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a2;a1:
c
a2:B	32(F),G
A	l1+12(FP),K
V$8,K;J	D,D;A$2,D;A$3,H;u	H,D;A	D,(G)(K*1);a3:A	56a,D;A	D,80(F)
c

TEXT ·Fn14999(SB),$96-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;E	28(K),H;A(H)(F*1),H;B	·_consts+1000(SB),P;V	H,P;A(F)(P*1),P;I	P,$16;R	a0;E	20(H),P;A(F)(P*1),Q;E	1(Q),O;A	O,(F)(P*1);E	8(H),O;A(F)(O*1),W;B	·_consts+1008(SB),Y;V	H,Y;U(F)(Y*1),Y;V	W,Q;A	Q,Q;z	R12B,(F)(Q*1);A(F)(P*1),Q;E	1(Q),W;A	W,(F)(P*1);A(F)(O*1),P;B	·_consts+1016(SB),O;V	H,O;U(F)(O*1),O;V	Q,P;A	P,P;z	R10B,(F)(P*1);B	·_consts+1008(SB),P;V	H,P;AY$0,(F)(P*1);S	P,P;T	a1;a0:I	P,$8;Aj	a2;E	20(H),P;A(F)(P*1),Q;E	1(Q),O;A	O,(F)(P*1);E	8(H),P;A(F)(P*1),P;B	·_consts+1008(SB),O;V	H,O;U(F)(O*1),O;V	Q,P;A	P,P;z	R10B,(F)(P*1);B	·_consts+1016(SB),P;V	H,P;U(F)(P*1),P;B	·_consts+1008(SB),Q;V	H,Q;AY	P,(F)(Q*1);B	·_consts+1000(SB),P;V	H,P;A(F)(P*1),P;V$-8,P;a1:B	·_consts+1000(SB),Q;V	H,Q;A	P,(F)(Q*1);a2:E	20(H),P;A(F)(P*1),Q;E	16(K),O;A(O)(F*1),N;I	N,Q;Ag	Q,N;J	N,N;X	a3;B	F,80a;A	H,56a;A	P,76a;A	O,72a;A	N,52a;E	12(K),P;A	P,68a;V$16,H;A	H,64a;E	20(K),Q;A	Q,60a;A(F)(P*1),K;A(F)(H*1),G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	68a,F;A	52a,H;B	80a,P;V	H,(P)(F*1);A	64a,F;V	H,(P)(F*1);A	60a,Q;V	H,(P)(Q*1);A	72a,Q;t	H,(P)(Q*1);A	76a,Q;A(P)(Q*1),O;A	O,W;t	H,O;A	O,(P)(Q*1);I	W,H;R	a3;A	56a,D;V$8,D;A(P)(D*1),D;A	D,(P)(F*1);a3:
c

TEXT ·Fn1506(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;J	K,K;R	a0;S	H,H;T	a2;a0:A	K,H;A(H)(F*1),H;J	H,H;R	a1;S	H,H;T	a2;a1:A	H,H;A(H)(F*1),H;a2:
B	D,m+0(FP)
J	H,H;X	a5;E	48(H),N;A(F)(N*1),N;I	N,$3;R	a4;V$52,H;A(H)(F*1),K;J	K,K;X	a4
A	G,l1+12(FP)
A	K,52a;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a;E	28(D),K;s$-8,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),F;E	16(D),H;A	60a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a3;A	D,56a;B	F,64a;E	20(D),K;B	G,D;A	52a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	56a,D;B	64a,F;A	60a,N;a3:
A	l1+12(FP),G
E	8(G),K;A$262,(F)(K*1);A	G,G;A	D,(F)(G*1);E(D)(N*1),G;E	20(G),G;A	G,G;z$0,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a4:V$8,G;A$1,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a5:A$11,K;A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;X	a7;a6:S	D,D
A D,r0+16(FP)
c
a7:A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn15070(SB),$40-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;B	32(D),N;I	H,$65536;AI	a0;M Hp24(SB);T	ae;a0:E-32(P),H;A	H,80(D);I	K,$-1;R	a1;S	K,K;T	a6;a1:l	·_consts+1024(SB),N;C(N),H;B	64(D),N;j	N,H;v	ad;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty3(SB),H;j	P,H;R	ac
B	D,m+0(FP)
A	K,l0+8(FP)
B(F),G;A$24,K;M	G
B	m+0(FP),G
I	40(G),$0;R	a3;J	D,D;R	a2;B	G,D;S	K,K;T	a6;a2:B	32(G),H;E	8(D),N;A$0,(H)(N*1);E	16(D),N;A$4294967294,P;B	P,(H)(N*1);E	12(D),N
A	l0+8(FP),K
A	K,(H)(N*1);B	·_consts+1024(SB),N;l	N,H;C(H),H;B	64(G),N;j	N,H;v	ab;B	56(G),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty3(SB),H;j	P,H;R	aa;A	D,28a;B(F),H;q	K;B	G,D;M	H
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),H;A	28a,K;E	4(K),N;A	D,(H)(N*1);J	D,D;R	a5;B	·_consts+112(SB),N;l	N,H;C(H),H;B	64(G),N;j	N,H;v	a9;B	56(G),N;y$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty4(SB),H;j	D,H;R	a8;B(F),H;B	G,D;M	H
B	m+0(FP),G
I	40(G),$0;X	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:S	K,K;T	a7;a5:A	K,F;A	D,(H)(F*1);A	D,F;z$0,(H)(F*1);B	G,D;a6:B	D,G;a7:V$32,80(G);A	K,D
A D,r0+16(FP)
c
a8:B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ad:M	Tbnd(SB);ae:AO	D,D;T	ae

TEXT ·Fn15111(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;X	a8;B	32(D),G;A	K,F;U(F)(G*1),F;E-97(F),H;I	H,$6;AZ	a3;I	F,$97;R	a1;I	K,$8691746;R	a0;A$1,D;T	as;a0:A	K,D;A$8691746,F;T	aq;a1:I	F,$103;R	a7;I	K,$8504964;X	a2;A$8504964,D;T	an;a2:A$1,D;T	ak;a3:I	F,$108;R	a5;I	K,$8498095;X	a4;A$8498095,D;T	ai;a4:A$1,D;T	af;a5:I	F,$113;R	a7;I	K,$8475647;X	a6;A$8475647,D;T	ad;a6:A$1,D;T	aa;a7:S	D,D;T	a9;a8:S	D,D;a9:
A D,r0+16(FP)
c
aa:J	D,D;R	ab;S	D,D;T	a9;ab:A$27898944,D;T	a9;ac:q	K;q	D;ad:A	K,F;U(F)(G*1),F;A	D,H;U(H)(G*1),H;I	H,F;R	ae;J	F,F;R	ac;A$1,D;T	aa;ae:S	D,D;T	aa;af:J	D,D;R	ag;S	D,D;T	a9;ag:A$27898624,D
A D,r0+16(FP)
c
ah:q	K;q	D;ai:A	K,F;U(F)(G*1),F;A	D,H;U(H)(G*1),H;I	H,F;R	aj;J	F,F;R	ah;A$1,D;T	af;aj:S	D,D;T	af;ak:J	D,D;R	al;S	D,D;T	a9;al:A$27898704,D
A D,r0+16(FP)
c
am:q	K;q	D;an:A	K,F;U(F)(G*1),F;A	D,H;U(H)(G*1),H;I	H,F;R	ao;J	F,F;R	am;A$1,D;T	ak;ao:S	D,D;T	ak;ap:q	K;q	F;aq:A	K,H;U(H)(G*1),H;A	F,N;U(N)(G*1),N;I	N,H;R	ar;J	H,H;R	ap;A	D,K;A$1,D;T	as;ar:A	D,K;S	D,D;as:J	D,D;R	au;I	K,$8560205;X	at;A$8560205,D;T	ay;at:A$1,D;T	av;au:A$27898784,D
A D,r0+16(FP)
c
av:J	D,D;R	aw;S	D,D;T	a9;aw:A$27898864,D
A D,r0+16(FP)
c
ax:q	K;q	D;ay:A	K,F;U(F)(G*1),F;A	D,H;U(H)(G*1),H;I	H,F;R	az;J	F,F;R	ax;A$1,D;T	av;az:S	D,D;T	av

TEXT ·Fn15125(SB),$56-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),O;E	4(K),W;E	24(K),Y;U(O)(Y*1),Y;A(W)(O*1),W;AD$1,Y;AB	a1;J	W,W;X	a0;B	64(D),Q;C	W,O;j	Q,O;v	a9;B	56(D),Q;y$4,O;B(O)(Q*1),W;B	8(O)(Q*1),F;B	Ty5(SB),K;j	W,K;R	a8;B(F),Q;A	G,K;A	N,G;A	H,N;A	P,H;M	Q
B	m+0(FP),P
I	40(P),$0;R	a2;T	a4;a0:A	N,G;A$0,(O)(G*1);A	P,G;A$0,(O)(G*1);A$-1,D
A D,r0+32(FP)
c
a1:J	W,W;X	a5;A	P,Y;E	12(K),d;B	64(D),Z;C	W,W;A(O)(Y*1),F;A(d)(O*1),K;j	Z,W;v	a7;B	56(D),O;y$4,W;B(W)(O*1),d;B	8(W)(O*1),O;B	Ty6(SB),W;j	d,W;R	a6
A	Q,l5+28(FP)
B	Y,40a;A	F,36a;B(O),W;B	O,F;M	W
B	m+0(FP),O
I	40(O),$0;X	a3;a2:S	D,D
A D,r0+32(FP)
c
a3:
A	l5+28(FP),G
J	G,G;X	a4;J	D,D;R	a4;B	32(O),G;B	40a,F;A(G)(F*1),G;A	36a,F;I	G,F;A$0,D;A$-2,G;u	G,D;a4:A	D,G;Ar$31,G;s	G,D
A D,r0+32(FP)
c
a5:A	N,G;A$0,(O)(G*1);A	P,G;A$0,(O)(G*1);A$-1,D
A D,r0+32(FP)
c
a6:B	d,D;B	W,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:B	W,D;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);AO	D,D

TEXT ·Fn15137(SB),$0-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),F;J	H,H;X	a0;A	N,K;A(F)(K*1),N;A	P,P;A(F)(P*1),D;I	D,N;A	D,Q;AQ	N,Q;A	Q,(F)(K*1);A	Q,(F)(P*1);A$-3,N;AQ	N,D;J	Q,Q;AV	a1;S	N,N;T	a3;a0:A	P,G;A$0,(F)(G*1);A	N,G;A$0,(F)(G*1);S	D,D
A D,r0+32(FP)
c
a1:
A D,r0+32(FP)
c
a2:q	N;a3:E(N)(H*1),O;A	O,O;U(F)(O*1),O;AF	R10B,W;J	W,W;Aj	a4;E(N)(G*1),W;A	W,W;z	R10B,(F)(W*1);E(N)(H*1),O;E	1(O),O;E(H)(Q*1),W;I	O,W;AM	a2;T	a1;a4:A	N,(F)(K*1);A	N,(F)(P*1);A$-2,D
A D,r0+32(FP)
c

TEXT ·Fn15263(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);B D,(g);M ·gcasmFwdFn15305(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a3;J	D,D;X	a6;B	32(G),F;E	32(D),P;A(F)(P*1),P;J	P,P;X	a0;E	288(D),P;A$1,(F)(P*1);E	208(D),P;A$1,(F)(P*1);E	360(D),P;s$6889572,(F)(P*1);E	364(D),P;A$0,(F)(P*1);T	a1;a0:E	288(D),P;A$0,(F)(P*1);E	16(D),P;A$0,(F)(P*1);E	268(D),P;A$0,(F)(P*1);E	104(D),P;A$0,(F)(P*1);E	360(D),P;s$8087648,(F)(P*1);E	276(D),P;A$0,(F)(P*1);E	364(D),P;A$1,(F)(P*1);E	208(D),P;A$1,(F)(P*1);a1:A	D,60a;A	D,K;S	N,N;A$1,H;B	G,D
A	l0+8(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn15294(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;X	a2;A	D,56a;A	60a,K;A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15192(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;AI	a5;B	F,D;A	56a,K;B D,(g);A K,8a;M ·gcasmFwdFn15292(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	D,F;a2:B	F,D;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn15304(SB)
B	m+0(FP),G
I	40(G),$0;X	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:S	D,D
A D,r0+16(FP)
c
a5:A	60a,D
A D,r0+16(FP)
c
a6:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn15421(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);I	G,K;X	a0;B	32(D),F;T	a1;a0:A$1,D
A D,r0+24(FP)
c
a1:E	4(K),H;A(H)(F*1),H;I	H,$1;R	a2;E	48(K),H;A(H)(F*1),H;J	H,H;X	a3;T	a8;a2:I	H,$5;X	a4;I	H,$17;X	a4;a3:V$20,K;A(K)(F*1),K;I	G,K;A$0,H;u	K,H;J	H,H;R	a1;T	a6;a4:A$-1,D;a5:
A D,r0+24(FP)
c
a6:I	G,K;A$1,D;A$-1,G;u	G,D
A D,r0+24(FP)
c
a7:A	Q,N;a8:E	12(H),P;A(P)(F*1),P;A	N,Q;AG	P,N;J	N,N;X	af;J	Q,Q;X	ae;J	P,P;X	ae;I	Q,P;R	a9;A$1,D;T	ad;a9:A	Q,D;T	ab;aa:q	P;q	Q;ab:A	P,N;U(N)(F*1),N;A	Q,O;U(O)(F*1),O;I	O,N;R	ac;J	N,N;R	aa;A	D,Q;A$1,D;T	ad;ac:A	D,Q;S	D,D;ad:J	D,D;R	ah;ae:A	H,H;A(F)(H*1),H;J	H,H;R	a7;T	ag;af:S	D,D;T	a5;ag:A	Q,N;T	a3;ah:S	D,D;T	a5

TEXT ·Fn15579(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),G;A	96(D),F;A	G,H;t	F,G;I	G,$65536;AI	a0;M Hp24(SB);T	ab;a0:E-32(H),G;A	G,80(D);J	K,K;R	a1;S	G,G;T	a6;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;J	D,D;AI	a2
B	m+0(FP),G
S	D,D;T	a5;a2:
B	m+0(FP),H
B	32(H),N;l	·_consts+1024(SB),N;C(N),N;B	64(H),P;j	P,N;v	aa;B	56(H),P;y$4,N;B(P)(N*1),Q;B	8(P)(N*1),F;B	Ty3(SB),K;j	Q,K;R	a9;A	D,52a;B(F),G;E	1(D),K;B	H,D;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	a4;J	D,D;X	a3;B	32(G),F;A	52a,K;J	K,K;X	a7
A	l0+8(FP),H
S	N,N;T	a8;a3:S	D,D;T	a5;a4:S	D,D
A D,r0+16(FP)
c
a5:A	D,F;B	G,D;A	F,G;a6:V$32,80(D);A	G,D
A D,r0+16(FP)
c
a7:V	D,K;A	K,K;z$0,(F)(K*1);T	a5;a8:E(N)(H*1),P;A	P,P;U(F)(P*1),P;E(N)(D*1),Q;A	Q,Q;z	R8B,(F)(Q*1);J	P,P;X	a5;q	N;I	K,N;R	a8;T	a7;a9:B	Q,D;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:T	ab

TEXT ·Fn15693(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;A	K,H;A(H)(F*1),P;T	a1;a0:q	P;A	P,(F)(H*1);a1:A	P,Q;U(F)(Q*1),O;V$-9,O;l	F,Q;I	O,$23;AU	a2;C	O,G;A$1,O;AC	G,O;J$8388627,O;R	a0;a2:
B	D,m+0(FP)
A	K,l0+8(FP)
B	H,80a;A	P,68a;A	80(D),G;A	G,72a;E-16(G),O;A	O,80(D);AF(Q),Q;J	Q,Q;Aj	a4;U	R9B,Q;J	Q,Q;R	a3;A	P,N;T	a8;a3:E-4(G),N;A$1,(F)(N*1);T	a5;a4:E-4(G),H;A$4,(F)(H*1);V$-4,G;A	P,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15595(SB);C 16a,D;J	D,D;Aj	a7;A	D,Q
B	m+0(FP),D
a5:A	Q,K;S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15206(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;R	a6;B	F,D;A	72a,G
A	l0+8(FP),K
A	68a,N;A	N,P;B	H,F;B	80a,H;T	a8;a6:A	72a,G;E-4(G),P;A(P)(H*1),Q;I	Q,$50000;AU	am;A	P,76a;E-50000(Q),O;A	68a,K;V	K,Q;As	O;T	ah;a7:
B	m+0(FP),D
B	32(D),F;A	72a,G
A	l0+8(FP),K
B	80a,H;A	68a,N;A	N,P;a8:A	G,80(D);J	P,P;R	a9;S	D,D;T	af;a9:I	P,N;R	aa;S	D,D;T	af;aa:A	P,64a;E	12(K),Q;A(F)(Q*1),K;A	P,G;t	N,G;J	K,K;X	ab;A	G,F;A	N,G;A	F,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn15102(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),G;T	ae;ab:A	N,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15577(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	ad;ac:S	D,D
A D,r0+16(FP)
c
ad:B	32(F),G;ae:B	80a,F;A	64a,K;A	K,(G)(F*1);af:
A D,r0+16(FP)
c
ag:A	60a,W;V	Q,W;t	Q,O;A	72a,G;A	68a,K;A	W,Q;ah:A	Q,60a;A	O,56a;A	Q,W;l	H,W;AF(W),W;J	W,W;Aj	ai;U	R11B,W;J	W,W;X	ak;A$1,(H)(P*1);T	aj;ai:A$4,(H)(P*1);V$-4,G;B	F,D;A	Q,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15595(SB);C 16a,D;J	D,D;Aj	ao
B	m+0(FP),F
A	D,W;aj:B	F,D;A	W,K;S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15205(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	an;A	76a,P;A(P)(H*1),Q;A	56a,O;I	O,Q;AB	ag;T	al;ak:B	F,D;A	K,N;A	Q,P;B	H,F
A	l0+8(FP),K
B	80a,H;T	a8;al:A	72a,G;am:B	F,D
A	l0+8(FP),K
A	68a,N;S	P,P;B	H,F;B	80a,H;T	a8;an:B	F,D;A	72a,G
A	l0+8(FP),K
A	68a,N;A	60a,P;B	H,F;B	80a,H;T	a8;ao:
B	m+0(FP),D
B	32(D),F;A	72a,G
A	l0+8(FP),K
B	80a,H;A	68a,N;A	60a,P;T	a8

TEXT ·Fn15707(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;E	4(N),Q;A(Q)(F*1),Q;I	Q,$9;X	a0;I	Q,$13;R	a1;a0:E	32(N),Q;A(F)(Q*1),F;A	G,K;A	F,G;S	H,H;A	H,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn15683(SB)
B	m+0(FP),F
I	40(F),$0;R	a6
c
a1:E-15(Q),H;I	H,$2;v	a7
A	K,l0+8(FP)
A	G,l1+12(FP)
E	32(N),H;A(F)(H*1),G;A	N,K;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn15415(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),Q;J	D,D;R	a5
A	l0+8(FP),O
J	O,O;X	a4;E	20(O),W;A(W)(Q*1),K;J	K,K;X	a2;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn15273(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),D;T	a3;a2:B	F,D;S	K,K;A	K,G;A	G,N;A$1,H;A	G,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	32(F),D;a3:
A	l0+8(FP),G
E	16(G),F;A$6,(D)(F*1);A	G,G;A$2,(D)(G*1)
c
a4:B	F,D;S	K,K;A	K,G;A	G,N;A$1,H;A	G,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn15147(SB)
B	m+0(FP),F
I	40(F),$0;R	a6
c
a5:A	D,68a;E	32(D),O;A(O)(Q*1),G
A	l1+12(FP),K
A	D,N;S	H,H;A	H,P;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn15683(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A	68a,K;B D,(g);A K,8a;M ·gcasmFwdFn15359(SB)
B	m+0(FP),G
I	40(G),$0;X	a7;a6:
c
a7:
c

TEXT ·Fn15721(SB),$48-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;X	a9;B	32(D),G;E	64(K),F;A(F)(G*1),F;J	F,F;X	a8;E	68(K),H;A(H)(G*1),H;J	H,H;R	a0;A	F,H;a0:V$4,H;A(H)(G*1),H;E-1(H),N;C	N,N;j	N,$19;AU	a9;AR ·Fn15721_jt80(SB),P;T(P)(N*8);f$0x0F;f$0x1F;f$0x80;r$0x216DB07E;f$0x0F;f$0x1F;f$0x80;r$0xDE924F81;T a1;f$0x0F;f$0x1F;f$0x80;r$0xA6965247;f$0x0F;f$0x1F;f$0x80;r$0x5969ADB8;T a6;f$0x0F;f$0x1F;f$0x80;r$0xA67C5CA2;f$0x0F;f$0x1F;f$0x80;r$0x5983A35D;T a2;f$0x0F;f$0x1F;f$0x80;r$0xA687E0C7;f$0x0F;f$0x1F;f$0x80;r$0x59781F38;T a3;f$0x0F;f$0x1F;f$0x80;r$0xA684CAA4;f$0x0F;f$0x1F;f$0x80;r$0x597B355B;T a4;f$0x0F;f$0x1F;f$0x80;r$0xA6993570;f$0x0F;f$0x1F;f$0x80;r$0x5966CA8F;T a5;f$0x0F;f$0x1F;f$0x80;r$0xABC6B806;f$0x0F;f$0x1F;f$0x80;r$0x543947F9;T a7;a1:E	16(K),F;A(F)(G*1),G;V$-2,G;J$-3,G;A$15,D;A$1,G;u	G,D
A D,r0+16(FP)
c
a2:E	4(F),H;A(H)(G*1),H;V$-3,H;I	H,$1;AU	ab;E	40(F),H;A(H)(G*1),H;J	H,H;R	ag;A$1,G;T	ac;a3:A	H,D
A D,r0+16(FP)
c
a4:A$9,D
A D,r0+16(FP)
c
a5:A$10,D
A D,r0+16(FP)
c
a6:A$2,D;T	aa;a7:S	D,D
A D,r0+16(FP)
c
a8:S	D,D;T	aa;a9:A$-1,D;aa:
A D,r0+16(FP)
c
ab:S	G,G;ac:J	G,G;X	ae
B	D,m+0(FP)
A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn15423(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	ad;S	D,D
A D,r0+16(FP)
c
ad:J	D,D;A$13,D;A$14,G;u	G,D
A D,r0+16(FP)
c
ae:A$3,D
A D,r0+16(FP)
c
af:q	H;ag:A	H,N;U(G)(N*1),N;I	N,$10;AZ	ah;J	N,N;X	ai;I	N,$9;AI	af;T	ab;ah:I	N,$13;X	af;I	N,$32;X	af;T	ab;ai:A$1,G;T	ac

TEXT ·Fn15764(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;t	H,F;B	32(D),H;I	F,$65536;Aj	a0;E-32(N),F;A	F,80(D);J	G,G;X	a2;E	8(G),F;A(F)(H*1),N;I	N,$2;R	a2;A$0,(H)(F*1);E	24(G),F;A(F)(H*1),F;J	F,F;AV	a2
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A$4,N;T	a4;a0:M Hp24(SB);a1:AO	D,D;T	a1;a2:V$32,80(D)
c
a3:AP	F;V$20,N;a4:E	28(G),P;A(H)(P*1),P;E(N)(P*1),Q;E-4(Q),Q;A	Q,Q;A(H)(Q*1),Q;V	N,P;J	Q,Q;R	a9;A	P,P;A(P)(H*1),P;J	P,P;Aj	a9;E	56(K),Q;A(Q)(H*1),O;E(O)(P*4),P;A	P,P;A	80(D),O;A	96(D),W;A	O,Y;t	W,O;A(P)(H*1),P;I	O,$65536;Aj	aa;E-32(Y),O;A	O,80(D);J	P,P;X	a8;E	8(P),O;A(H)(O*1),W;I	W,$2;R	a8;A$0,(H)(O*1);E	24(P),O;A(H)(O*1),O;J	O,O;AV	a8;A	N,44a;A	Q,52a;A	P,48a;A	F,36a;A$4,W;T	a6;a5:AP	O;V$20,W;a6:E	28(P),Y;A(H)(Y*1),Y;E(W)(Y*1),d;E-4(d),d;A	d,d;A(H)(d*1),d;V	W,Y;J	d,d;R	a7;A	Y,Y;A(Y)(H*1),Y;J	Y,Y;Aj	a7;A	W,40a;A	O,32a;A(H)(Q*1),F;E(F)(Y*4),F;A	F,F;A(F)(H*1),G;B D,(g);A K,8a;A G,12a;M ·Fn15764(SB)
B	m+0(FP),D
B	32(D),H
A	l1+12(FP),G
A	36a,F
A	l0+8(FP),K
A	44a,N;A	48a,P;A	52a,Q;A	32a,O;A	40a,W;a7:I	O,$1;R	a5;a8:V$32,80(D);a9:I	F,$1;R	a3;T	a2;aa:M Hp24(SB);ab:AO	D,D;T	ab

TEXT ·Fn15877(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;X	a0
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;E	8(K),N;A(N)(H*1),N;J	N,N;X	a2;A	N,P;B	·_consts+112(SB),Q;l	H,Q;C(Q),Q;B	64(D),O;A(P)(H*1),H;j	O,Q;v	ah;B	56(D),P;y$4,Q;B(Q)(P*1),O;B	8(Q)(P*1),F;B	Ty4(SB),P;j	O,P;R	ag;A	H,28a;B(F),G;A	N,K;M	G
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;A	28a,N;J	N,N;R	a1
A	l0+8(FP),K
T	a2;a0:
c
a1:A	N,P;A(H)(P*1),P;B	·_consts+112(SB),Q;l	Q,H;C(H),H;B	64(D),Q;j	Q,H;v	af;B	56(D),Q;y$4,H;B(H)(Q*1),O;B	8(H)(Q*1),F;B	Ty4(SB),K;j	O,K;R	ae;A	P,36a;B(F),G;A	N,K;M	G
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;A	36a,N;J	N,N;R	a1
A	l0+8(FP),K
a2:E	32(K),N;A(N)(H*1),N;J	N,N;R	ab;T	a4;a3:
c
a4:E	36(K),N;A(N)(H*1),N;J	N,N;X	a5;B	·_consts+112(SB),P;l	P,H;C(H),H;B	64(D),P;j	P,H;v	a9;B	56(D),P;y$4,H;B(H)(P*1),Q;B	8(H)(P*1),F;B	Ty4(SB),H;j	Q,H;R	a8;B(F),G;A	N,K;M	G
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H
A	l0+8(FP),K
a5:l	·_consts+112(SB),H;C(H),H;B	64(D),N;j	N,H;v	a7;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty4(SB),H;j	P,H;R	a6;B(F),G;M	G
B	m+0(FP),G
I	40(G),$0;X	a0;T	a3;a6:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:B	Q,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:
A	l0+8(FP),K
ab:A	N,P;A(H)(P*1),P;B	·_consts+112(SB),Q;l	Q,H;C(H),H;B	64(D),Q;j	Q,H;v	ad;B	56(D),Q;y$4,H;B(H)(Q*1),O;B	8(H)(Q*1),F;B	Ty4(SB),H;j	O,H;R	ac;A	P,32a;B(F),G;A	N,K;M	G
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;A	32a,N;J	N,N;R	aa
A	l0+8(FP),K
T	a4;ac:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ad:M	Tbnd(SB);ae:B	O,D;B	Ty1(SB),G;M	Tsig(SB);af:M	Tbnd(SB);ag:B	O,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);ah:M	Tbnd(SB);AO	D,D

TEXT ·Fn15938(SB),$128-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);J	G,G;X	a1
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	32(D),F;J	N,N;X	a6;I	N,$9151943;R	a0;A$1,H;T	a5;a0:A	N,H;A$9151943,P;T	a3;a1:S	D,D
A D,r0+24(FP)
c
a2:q	N;q	P;a3:A	N,Q;U(Q)(F*1),Q;A	P,O;U(O)(F*1),O;I	O,Q;R	a4;J	Q,Q;R	a2;A	H,N;A$1,H;T	a5;a4:A	H,N;S	H,H;a5:J	H,H;R	a7;a6:J	K,K;R	a8;S	D,D
A D,r0+24(FP)
c
a7:A	G,K;A	N,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn16059(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ac
A	l0+8(FP),H
J	H,H;X	ad;J	D,D;R	ad;B	32(F),N;B	F,D
A	l1+12(FP),G
A	H,K;B	N,F
A	l2+16(FP),N
a8:E	4(K),H;A(H)(F*1),H;I	N,H;R	a9;A$1,H;T	ah;a9:J	N,N;R	aa;S	H,H;T	ah;aa:J	H,H;R	ab;S	H,H;T	ah;ab:A	N,P;T	af;ac:S	D,D
A D,r0+24(FP)
c
ad:
A D,r0+24(FP)
c
ae:q	N;q	H;af:A	N,Q;U(Q)(F*1),Q;A	H,O;U(O)(F*1),O;I	O,Q;R	ag;J	Q,Q;R	ae;A	P,N;A$1,H;T	ah;ag:A	P,N;S	H,H;ah:J	H,H;X	ak;E	28(K),H;A(H)(F*1),H;J	H,H;R	ai;S	H,H;T	c4;ai:E	4(H),P;A(F)(P*1),P;J	P,P;R	aj;S	H,H;T	c4;aj:E	16(H),Q;A(F)(Q*1),Q;A	G,O;U(F)(O*1),O;A	Q,W;S$15104,Q;Aq$15,W;J	O,O;X	br;E	1(G),Y;T	c6;ak:E	48(K),H;A(H)(F*1),H;J	H,H;R	al;A$-1,P;T	am;al:E	8(H),P;A(P)(F*1),P;am:I	P,$2;Aj	as;J	N,N;X	an;J	H,H;T	ao;an:J	H,H;A$9582942,N;ao:R	ap;S	H,H;T	b6;ap:J	N,N;R	aq;S	H,H;T	b6;aq:E	4(H),P;A(F)(P*1),P;J	P,P;R	ar;S	H,H;T	b6;ar:E	16(H),Q;A(F)(Q*1),Q;A	N,O;U(O)(F*1),O;A	Q,W;S$15104,Q;Aq$15,W;J	O,O;X	at;E	1(N),Y;T	bq;as:S	D,D
A D,r0+24(FP)
c
at:A	H,O;A(F)(O*1),O;E(Q)(Q*8),Q;E(Q)(Q*8),Y;V	W,Q;AP	P;Aq$7,Q;E(Q)(Q*4),Q;V	Y,Q;Aq$7,Q;E(Q)(Q*4),Q;S	Q,Y;A	Q,W;Aq$14,Q;V	Y,Q;S	Q,W;A	Q,Y;Aq$26,Q;V	W,Q;S	Q,Y;A	Q,W;Aq$5,Q;V	Y,Q;S	Q,W;Aq$24,Q;V	W,Q;A	P,W;s	Q,P;E(P)(P*4),Y;E(O)(Y*4),Y;A	Y,d;A(F)(d*1),d;J	d,d;R	au;S	H,H;T	b6;au:A	H,92a;A	O,88a;A	Q,84a;A	W,116a;A	P,104a;A	N,48a;S	K,K;T	aw;av:A	Y,d;A	Q,Y;A	Z,Q;aw:A	Q,Z;AG$-2147483648,Q;I	d,Q;R	b0;A	Y,56a;A	K,108a;E	4(Y),Q;E	12(H),d;A(F)(d*1),d;A(F)(Q*1),Q;J	d,d;X	ax;I	N,Q;R	ax;E	8(Y),d;A(F)(d*1),d;J	d,d;R	ax;E	12(Y),d;A(F)(d*1),d;J	d,d;X	b5;ax:A	Q,K;A	N,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	ay;B	F,D
A	l1+12(FP),G
A	108a,K;A	48a,N;A	104a,P;A	88a,O;A	116a,W;A	56a,Y;A	84a,Z;B	H,F;A	92a,H;T	b0;ay:A	56a,N;E	8(N),P;A(H)(P*1),P;J	P,P;X	az;B	F,D
A	l1+12(FP),G
A	108a,K;A	104a,P;A	88a,O;A	116a,W;A	N,Y;A	84a,Z;B	H,F;A	92a,H;A	48a,N;T	b0;az:E	12(N),P;A(H)(P*1),P;J	P,P;X	b4;B	F,D
A	l1+12(FP),G
A	108a,K;A	104a,P;A	88a,O;A	116a,W;A	N,Y;A	84a,Z;B	H,F;A	92a,H;A	48a,N;b0:E(K)(P*1),Q;E	1(Q),Q;E(P)(K*1),d;J	Q,W;X	b1;E	20(Y),Q;T	b2;b1:A	O,Q;b2:A	Q,Y;A(F)(Y*1),Y;J	Y,Y;X	b3;q	K;t	Y,d;q	d;s	W,d;I	d,K;AB	av;S	H,H;T	b6;b3:S	H,H;T	b6;b4:B	F,D
A	l1+12(FP),G
A	N,Y;B	H,F;b5:E	16(Y),H;A(F)(H*1),H;b6:J	H,H;X	b9;V$52,H;A(F)(H*1),H;V$28,H;A(F)(H*1),H;J	H,H;X	b8;E	4(H),N;A(F)(N*1),N;J	N,N;X	b7;E	16(H),P;A(F)(P*1),P;A	G,Q;U(F)(Q*1),Q;A	P,O;S$15104,P;Aq$15,O;J	Q,Q;X	ba;E	1(G),W;T	bo;b7:S	D,D;T	ad;b8:S	D,D;T	ad;b9:S	D,D;T	ad;ba:A	H,Q;A(F)(Q*1),Q;E(P)(P*8),P;E(P)(P*8),W;V	O,P;AP	N;Aq$7,P;E(P)(P*4),P;V	W,P;Aq$7,P;E(P)(P*4),P;S	P,W;A	P,O;Aq$14,P;V	W,P;S	P,O;A	P,W;Aq$26,P;V	O,P;S	P,W;A	P,O;Aq$5,P;V	W,P;S	P,O;Aq$24,P;V	O,P;A	N,O;s	P,N;E(N)(N*4),W;E(Q)(W*4),W;A	W,Y;A(F)(Y*1),Y;J	Y,Y;X	bb;A	H,40a;A	Q,68a;A	P,64a;A	O,116a;A	N,60a;S	K,K;T	bd;bb:S	D,D;T	ad;bc:A	W,Y;A	P,W;A	Z,K;A	d,P;bd:A	P,d;AG$-2147483648,P;I	Y,P;R	bh;A	W,52a;A	K,80a;E	4(W),P;E	12(H),Y;A(F)(Y*1),Y;A(F)(P*1),P;J	Y,Y;X	be;I	G,P;R	be;E	8(W),Y;A(F)(Y*1),Y;J	Y,Y;R	be;E	12(W),Y;A(F)(Y*1),Y;J	Y,Y;X	bl;be:A	P,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	bf;B	F,D
A	l1+12(FP),G
A	80a,K;A	60a,N;A	68a,Q;A	116a,O;A	52a,W;A	64a,d;B	H,F;A	40a,H;T	bh;bf:A	52a,N;E	8(N),P;A(H)(P*1),P;J	P,P;X	bg;B	F,D
A	l1+12(FP),G
A	80a,K;A	68a,Q;A	116a,O;A	N,W;A	64a,d;B	H,F;A	40a,H;A	60a,N;T	bh;bg:E	12(N),P;A(H)(P*1),P;J	P,P;X	bm;B	F,D
A	l1+12(FP),G
A	80a,K;A	68a,Q;A	116a,O;A	N,W;A	64a,d;B	H,F;A	40a,H;A	60a,N;bh:E(K)(N*1),P;E	1(P),P;E(N)(K*1),Y;J	P,O;X	bi;E	20(W),P;T	bj;bi:A	Q,P;bj:A	P,W;A(F)(W*1),W;J	W,W;X	bk;E	1(K),Z;t	W,Y;q	Y;s	O,Y;I	Y,Z;AB	bc;S	D,D;T	ad;bk:S	D,D;T	ad;bl:A	W,N;B	F,H;bm:E	16(N),G;A(H)(G*1),D;T	ad;bn:q	W;A	Q,K;A	O,Q;A	K,O;bo:U	R9B,Q;V	Q,P;E(P)(P*8),P;E(P)(O*1),Q;A	W,O;U(F)(O*1),O;Aq$7,Q;E(Q)(Q*4),Q;J	O,O;R	bn;A	Q,O;T	ba;bp:q	Y;A	O,K;A	W,O;A	K,W;bq:U	R10B,O;V	O,Q;E(Q)(Q*8),Q;E(Q)(W*1),O;A	Y,W;U(W)(F*1),W;Aq$7,O;E(O)(O*4),O;J	W,W;R	bp;A	O,W;T	at;br:A	H,O;A(F)(O*1),O;E(Q)(Q*8),Q;E(Q)(Q*8),Y;V	W,Q;AP	P;Aq$7,Q;E(Q)(Q*4),Q;V	Y,Q;Aq$7,Q;E(Q)(Q*4),Q;S	Q,Y;A	Q,W;Aq$14,Q;V	Y,Q;S	Q,W;A	Q,Y;Aq$26,Q;V	W,Q;S	Q,Y;A	Q,W;Aq$5,Q;V	Y,Q;S	Q,W;Aq$24,Q;V	W,Q;A	P,W;s	Q,P;E(P)(P*4),Y;E(O)(Y*4),Y;A	Y,d;A(F)(d*1),d;J	d,d;R	bs;S	H,H;T	c4;bs:A	H,44a;A	O,76a;A	Q,100a;A	W,116a;A	P,96a;S	Z,Z;T	bu;bt:A	Y,d;A	Q,Y;A	100a,Q;bu:AG$-2147483648,Q;I	d,Q;R	by;A	Y,72a;A	Z,112a;E	4(Y),Q;E	12(H),d;A(F)(d*1),d;A(F)(Q*1),Q;J	d,d;X	bv;I	G,Q;R	bv;E	8(Y),d;A(F)(d*1),d;J	d,d;R	bv;E	12(Y),d;A(F)(d*1),d;J	d,d;X	c3;bv:A	Q,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	bw;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),N
A	96a,P;A	76a,O;A	116a,W;A	72a,Y;A	112a,Z;B	H,F;A	44a,H;T	by;bw:A	72a,N;E	8(N),P;A(H)(P*1),P;J	P,P;X	bx;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	96a,P;A	76a,O;A	116a,W;A	N,Y;A	112a,Z;B	H,F;A	44a,H
A	l2+16(FP),N
T	by;bx:E	12(N),P;A(H)(P*1),P;J	P,P;X	c2;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	96a,P;A	76a,O;A	116a,W;A	N,Y;A	112a,Z;B	H,F;A	44a,H
A	l2+16(FP),N
by:E(Z)(P*1),Q;E	1(Q),Q;E(P)(Z*1),d;J	Q,W;X	bz;E	20(Y),Q;T	c0;bz:A	O,Q;c0:A	Q,Y;A(F)(Y*1),Y;J	Y,Y;X	c1;q	Z;t	Y,d;q	d;s	W,d;I	d,Z;AB	bt;S	H,H;T	c4;c1:S	H,H;T	c4;c2:B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	N,Y;B	H,F
A	l2+16(FP),N
c3:E	16(Y),H;A(F)(H*1),H;c4:J	H,H;X	ak;A	H,D;T	ad;c5:q	Y;A	O,d;A	W,O;A	d,W;c6:U	R10B,O;V	O,Q;E(Q)(Q*8),Q;E(Q)(W*1),O;A	Y,W;U(W)(F*1),W;Aq$7,O;E(O)(O*4),O;J	W,W;R	c5;A	O,W;T	br

TEXT ·Fn15942(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),F;A	96(D),Y;A	F,d;t	Y,F;B	32(D),Y;I	F,$65536;Aj	aj;E-32(d),F;A	F,80(D);J	N,N;X	ag;A	N,F;A(Y)(F*1),F;I	F,$1;X	af
B	D,m+0(FP)
I	N,G;R	ab;A	G,F;A(F)(Y*1),F;E-2(F),d;C	d,d;j	d,$24;AU	a7;AR ·Fn15942_jt109(SB),F;T(F)(d*8);f$0x0F;f$0x1F;f$0x80;r$0x01986AB9;f$0x0F;f$0x1F;f$0x80;r$0xFE679546;T a5;f$0x0F;f$0x1F;f$0x80;r$0x01957692;f$0x0F;f$0x1F;f$0x80;r$0xFE6A896D;T a4;f$0x0F;f$0x1F;f$0x80;r$0x019B7F29;f$0x0F;f$0x1F;f$0x80;r$0xFE6480D6;T a1;f$0x0F;f$0x1F;f$0x80;r$0x019B80DC;f$0x0F;f$0x1F;f$0x80;r$0xFE647F23;T a0;f$0x0F;f$0x1F;f$0x80;r$0x019DBA19;f$0x0F;f$0x1F;f$0x80;r$0xFE6245E6;T a2;f$0x0F;f$0x1F;f$0x80;r$0x019585DD;f$0x0F;f$0x1F;f$0x80;r$0xFE6A7A22;T a3;f$0x0F;f$0x1F;f$0x80;r$0x01987338;f$0x0F;f$0x1F;f$0x80;r$0xFE678CC7;T a6;f$0x0F;f$0x1F;f$0x80;r$0x01925D09;f$0x0F;f$0x1F;f$0x80;r$0xFE6DA2F6;T a8;a0:A$16,F;T	a9;a1:A$36,F;T	a9;a2:A$52,F;T	a9;a3:A$32,F;T	a9;a4:S	F,F;T	aa;a5:A$12,F;T	a9;a6:A$24,F;T	a9;a7:I	F,$2000;X	a8;S	F,F;T	aa;a8:A$20,F;a9:V	G,F;A	F,F;A(F)(Y*1),F;aa:A	G,N;A	F,H;A$8682777,P;S	Q,Q;A	Q,O;A	Q,W;A$3009,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;M ·gcasmFwdFn15919(SB)
B	m+0(FP),F
I	40(F),$0;R	ad;A$3009,G;T	ai;ab:E	48(N),F;A(F)(Y*1),H;AD$16,H;AB	ac;S	G,G;T	ah;ac:A	F,84a;AG$65536,H;A	H,(Y)(F*1);E	64(N),F;A(F)(Y*1),N;B D,(g);A K,8a;A G,12a;A N,16a;M ·Fn15942(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	ae;ad:S	D,D
A D,r0+24(FP)
c
ae:B	32(F),G;A	84a,K;S$65536,(G)(K*1);A	D,G;B	F,D;T	ah;af:S	G,G;T	ah;ag:S	G,G;ah:B	D,F;ai:V$32,80(F);A	G,D
A D,r0+24(FP)
c
aj:M Hp24(SB);ak:AO	D,D;T	ak

TEXT ·Fn1609(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;J	K,K;R	a0;S	H,H;T	a2;a0:A	K,H;A(H)(F*1),H;J	H,H;R	a1;S	H,H;T	a2;a1:A	H,H;A(H)(F*1),H;a2:
B	D,m+0(FP)
J	H,H;X	a6;V$36,H;A(H)(F*1),H;J	H,H;X	a3;V$12,H;A(H)(F*1),K;J	K,K;R	a4;a3:V$8,G;A$1,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a4:
A	G,l1+12(FP)
A	K,52a;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a;E	28(D),K;s$-8,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	16(D),H;A	60a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a5;A	D,56a;B	F,64a;E	20(D),K;B	G,D;A	52a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	56a,D;B	64a,F;A	60a,N;a5:
A	l1+12(FP),G
E	8(G),K;A$262,(F)(K*1);A	G,G;A	D,(F)(G*1);E(D)(N*1),G;E	20(G),G;A	G,G;z$0,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a6:A$11,K;A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn1428(SB)
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+16(FP)
c
a8:A$-1,D
A D,r0+16(FP)
c

TEXT ·Fn16164(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	aa;a0:B	32(D),H;E-32(P),N;A	N,80(D);l	·_consts+1024(SB),H;C(H),H;B	64(D),N;j	N,H;v	a9;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty3(SB),H;j	P,H;R	a8
B	D,m+0(FP)
A	K,l0+8(FP)
B(F),G;A$48,K;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	a3;J	D,D;R	a1;S	K,K;T	a5;a1:A	D,52a;B	32(G),F;A	D,H;B	H,56a;B$0,(F)(H*1);E	40(D),N;B$0,(F)(N*1);E	32(D),N;B$0,(F)(N*1);E	24(D),N;B$0,(F)(N*1);E	16(D),N;B$0,(F)(N*1);E	8(D),N;B$0,(F)(N*1);A$1,(F)(H*1);B	G,D
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn16156(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),H;A	52a,K;E	4(K),N;A	D,(H)(N*1);J	D,D;X	a2;B	56a,F;A$9,(H)(F*1);T	a5;a2:B	·_consts+112(SB),N;l	N,H;C(H),H;B	64(G),N;j	N,H;v	a7;B	56(G),N;y$4,H;B(H)(N*1),D;B	8(H)(N*1),F;B	Ty4(SB),H;j	D,H;R	a6;B(F),H;B	G,D;k$-24;M	H;k$24
B	m+0(FP),G
I	40(G),$0;X	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:S	K,K;a5:V$32,80(G);A	K,D
A D,r0+16(FP)
c
a6:B	H,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:AO	D,D;T	aa

TEXT ·Fn16359(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);J	K,K;X	a0;E	1784(K),F;T	a1;a0:E	216(G),F;a1:B	32(D),P;A	F,F;A(P)(F*1),F;A(F)(P*1),F;J	F,F;X	a4;J	N,N;R	a2;A$-1,Q;T	a3;a2:A	N,Q;A(Q)(P*1),Q;a3:
B	D,m+0(FP)
A	N,l2+16(FP)
J	Q,Q;AV	ad
A	K,l0+8(FP)
A	G,l1+12(FP)
A	F,60a;J	N,N;A$0,H;T	a6;a4:S	D,D
A D,r0+24(FP)
c
a5:J	Q,Q;B	F,D
A	l1+12(FP),G
A	60a,F
A	l0+8(FP),K
A	Q,N;A	W,H;a6:A	H,64a;R	a7;S	P,P;T	aa;a7:J	H,H;AI	a8;S	P,P;T	aa;a8:A	N,Q;A(P)(Q*1),Q;I	Q,H;AZ	a9;S	P,P;T	aa;a9:E	4(N),Q;A(P)(Q*1),Q;E(Q)(H*4),Q;A	Q,Q;A(P)(Q*1),P;aa:A	P,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn16638(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	af;I	D,$1;R	ae;B	32(F),P
A	l2+16(FP),Q
J	Q,Q;R	ab;A$-1,O;T	ac;ab:A	Q,O;A(O)(P*1),O;ac:A	64a,W;q	W;I	O,W;AZ	a5;B	F,D;A	60a,F;ad:E	8(F),G;A	G,68a;A(G)(P*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19522(SB)
B	m+0(FP),G
I	40(G),$0;R	af;B	32(G),G;A	68a,F
A	l2+16(FP),K
A	K,(G)(F*1);A$1,D
A D,r0+24(FP)
c
ae:A	D,56a;B	F,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	af;A$9121103,K;A$311,G;A$8749502,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	af;A$20,K;A	56a,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	af;S	D,D
A D,r0+24(FP)
c
af:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn16364(SB),$40-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);J	K,K;X	a2;B	32(D),F;I	G,$1;R	a0;E	24(K),G;A(F)(G*1),G;S	D,D;T	a1;a0:I	G,$2;R	a2
A	K,l0+8(FP)
B	F,24a;A	K,G;A(F)(G*1),D;E	20(K),G;t(F)(G*1),D;A$20,K;A D,(g);A K,4a;M Hp139(SB);C 8a,D;E	1(D),G
A	l0+8(FP),F
E	24(F),H;B	24a,N;A(N)(H*1),H;I	H,G;v	a2;A	F,K;A	G,D;A	H,G;B	N,F;a1:I	D,G;AB	a2;E	20(K),H;E(D)(D*4),N;AC$2,N;V(F)(H*1),N;t	D,G;T	a4;a2:S	D,D
A D,r0+16(FP)
c
a3:AP	G;V$20,N;a4:A	N,H;A(H)(F*1),H;J	H,H;X	a5;E	4(N),H;A	H,H;A(H)(F*1),H;J	H,H;R	a6;a5:I	G,$1;R	a3;T	a2;a6:A	K,G;A	N,(F)(G*1);A$1,D
A D,r0+16(FP)
c

TEXT ·Fn16370(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),G;A	G,52a;E-16(G),H;A	H,80(D);E-4(G),H;A	H,68a;A$0,(F)(H*1);E-8(G),H;A	H,64a;A$0,(F)(H*1);V$-4,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19981(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3;A	D,60a;A	52a,G;V$-8,G;B	F,D
A	l1+12(FP),K
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19981(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),H;A	60a,P;J	P,P;Aj	a2;J	D,D;Aj	a1;I	D,P;R	a0;A	68a,Q;A(H)(Q*1),O;A	64a,W;A(W)(H*1),Y;J	P,P;R	a7;S	D,D;T	a5;a0:t	D,P;T	a4;a1:A$-2,P;T	a4;a2:A$-2,P;T	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:A	P,56a;A	68a,P;A(H)(P*1),K;B	F,D;A$9121103,G;A$754,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F;A	64a,H;A(H)(F*1),K;A$9121103,G;A$755,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;A	52a,G;A	G,80(F);A	56a,D
A D,r0+16(FP)
c
a5:A	D,P;T	a4;a6:AP	P;q	O;q	Y;a7:A	O,d;U(d)(H*1),d;A	Y,Z;U(Z)(H*1),Z;I	Z,d;R	a8;I	P,$1;R	a6;S	D,D;T	a5;a8:t	Z,d;A	d,D;T	a5

TEXT ·Fn16433(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),F;E-816(F),H;B	32(D),P;A	H,80(D);J	K,K;R	a0;S	G,G;T	a7;a0:I	N,$32;v	a1;S	G,G;T	a7;a1:A	K,H;A(H)(P*1),H;J	H,H;X	a2;S	H,H;T	a3;a2:A	K,H;a3:J	H,H;R	a4;S	G,G;T	a7;a4:
B	D,m+0(FP)
A	F,48a;E-224(F),Q;A	N,(P)(Q*1);E	36(K),Q;A(Q)(P*1),Q;E-808(F),O;A	Q,(P)(O*1);J	N,N;X	a5;B	P,56a;A	H,52a;E-220(F),K;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A	48a,F;A	52a,H;B	56a,P;a5:V$2596,H;A(H)(P*1),H;E	604(H),N;A(P)(N*1),N;A(N)(P*1),N;I	N,$1;X	a6;S	G,G;T	a7;a6:V$24,H;A(H)(P*1),K;E-808(F),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18716(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a8;J	D,D;AS	CL;U	CL,G;B	F,D;A	48a,F;a7:A	F,80(D);A	G,D
A D,r0+24(FP)
c
a8:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn16454(SB),$32-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),P;A	96(D),Q;A	P,O;t	Q,P;I	P,$65536;AI	a0;M Hp24(SB);T	ag;a0:B	32(D),P;E-32(O),Q;A	Q,80(D);A	K,Q;A(Q)(P*1),H;J	H,H;R	a1;A$-1,G;T	a8;a1:A	H,Q;A(P)(Q*1),Q;J	Q,Q;X	a2;A$-1,G;T	a8;a2:
B	D,m+0(FP)
E	8(K),Q;E	4(K),O;E	12(K),W;A(W)(P*1),W;A(Q)(P*1),N;A(O)(P*1),G;J	W,W;R	a3;E	16(K),Q;l	Q,P;C(P),P;B	64(D),Q;j	Q,P;v	af;B	56(D),Q;y$4,P;B(P)(Q*1),O;B	8(P)(Q*1),F;B	Ty5(SB),K;j	O,K;R	ae;B(F),P;E	4100(H),Q;A	H,K;A	Q,H;M	P
B	m+0(FP),P
I	40(P),$0;X	a9;T	a5;a3:I	W,$1;R	a4;E	16(K),Q;l	Q,P;C(P),P;B	64(D),Q;j	Q,P;v	ad;B	56(D),Q;y$4,P;B(P)(Q*1),O;B	8(P)(Q*1),F;B	Ty5(SB),K;j	O,K;R	ac;B(F),P;E	4100(H),Q;A	H,K;A	Q,H;M	P
B	m+0(FP),P
I	40(P),$0;R	a5;T	a9;a4:I	W,$2;R	a7;E	16(K),N;l	P,N;C(N),N;B	64(D),P;j	P,N;v	ab;B	56(D),P;y$4,N;B(N)(P*1),Q;B	8(N)(P*1),F;B	Ty3(SB),K;j	Q,K;R	aa;B(F),G;A	H,K;M	G
B	m+0(FP),G
I	40(G),$0;X	a6;a5:S	D,D
A D,r0+16(FP)
c
a6:A	D,F;B	G,D;A	F,G;T	a8;a7:A$-1,G;a8:B	D,P;A	G,D;a9:V$32,80(P)
A D,r0+16(FP)
c
aa:B	Q,D;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:B	O,D;B	Ty1(SB),G;M	Tsig(SB);ad:M	Tbnd(SB);ae:B	O,D;B	Ty1(SB),G;M	Tsig(SB);af:M	Tbnd(SB);ag:T	ag

TEXT ·Fn16503(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	K,H;B	H,56a;A(H)(F*1),P;J	P,P;R	a1;B D,(g);M ·gcasmFwdFn19435(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;J	D,D;X	a0;E	24(D),H;A$10608,(F)(H*1);J	D,D;a0:B	56a,H;A	D,(F)(H*1);X	a6;B	G,D
A	l1+12(FP),G
A	l2+16(FP),N
a1:J	G,G;R	a2;S	P,P;T	a4;a2:A	G,P;A(F)(P*1),Q;J	Q,Q;R	a3;S	P,P;T	a4;a3:E-1(Q),O;A	O,(F)(P*1);E	8(G),P;A(F)(P*1),O;E	4(G),W;J	O,O;AS	R10B;U	R10B,O;I	Q,$3;SETLT	R12B;U	R12B,Y;AG	Y,O;A	O,(F)(P*1);A(F)(W*1),P;E(P)(Q*4),P;E-4(P),P;A	P,P;A(F)(P*1),P;a4:J	P,P;X	a5;S	K,K;T	aa;a5:S	D,D
A D,r0+24(FP)
c
a6:B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a8;A$9133944,K;A$6627,G;A$8542427,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a8;A$20,K;A$524303,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;R	a8;S	G,G;a7:A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn17622(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;A$-1,D
A D,r0+24(FP)
c
a8:S	D,D
A D,r0+24(FP)
c
a9:A	N,G
A	l2+16(FP),N
B	H,F;A	D,K
B	m+0(FP),D
B	56a,H;aa:A	K,48a;E	60(P),Q;A$0,(F)(Q*1);E	56(P),Q;A	N,(F)(Q*1);E-1(N),Q;I	Q,$2;AU	ab;B	·_consts+1032(SB),Q;E(Q)(N*1),Q;E-1(Q),Q;A	Q,Q;U(F)(Q*1),Q;E	52(P),O;A	Q,(F)(O*1);ab:A	P,52a;A(F)(H*1),K;A	P,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19448(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a8;J	D,D;X	af;B	32(F),H
A	l1+12(FP),N
J	N,N;R	ac;S	P,P;T	ae;ac:A	N,P;A(P)(H*1),Q;J	Q,Q;R	ad;S	P,P;T	ae;ad:E-1(Q),O;A	O,(H)(P*1);E	8(N),P;A(P)(H*1),O;E	4(N),W;J	O,O;AS	R10B;U	R10B,O;I	Q,$3;SETLT	R12B;U	R12B,Y;AG	Y,O;A	O,(H)(P*1);A(W)(H*1),P;E(P)(Q*4),P;E-4(P),P;A	P,P;A(P)(H*1),P;ae:A	48a,D;q	D;J	P,P;R	a9
A D,r0+24(FP)
c
af:B	F,D;A	52a,G;T	a7

TEXT ·Fn16621(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);A$8,K;A$9134275,G;A$5000,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;X	a8;A	D,68a;B	32(F),H
A	l0+8(FP),P
E	368(P),Q;A(Q)(H*1),Q;J	Q,Q;R	a0;E	364(P),Q;A(Q)(H*1),Q;J	Q,Q;R	a3;a0:A	P,Q;A(Q)(H*1),K;V$672,P;A(P)(H*1),N;B	F,D;A$9324027,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18468(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;R	a1;B	32(F),G;A	68a,H;B	G,F
B	m+0(FP),G
T	a4;a1:A	D,64a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn18458(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),F;A	68a,H;A	H,N;A	D,(F)(N*1);J	D,D;R	a2;A	64a,D;T	a5;a2:B	G,D;A	64a,K;B D,(g);A K,8a;M ·gcasmFwdFn18470(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;A	68a,D
A D,r0+16(FP)
c
a3:B	F,D;B D,(g);M ·gcasmFwdFn18693(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),F;A	68a,H;E	4(H),N;A	D,(F)(N*1);J	D,D;R	a7;a4:S	D,D;a5:A	D,60a;A	H,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18459(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn18470(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A	68a,K;A$9134275,G;A$5021,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;X	a8;a6:S	D,D
A D,r0+16(FP)
c
a7:A	H,D
A D,r0+16(FP)
c
a8:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn16622(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;E-80(H),N;A	N,80(D);A	K,N;A(F)(N*1),P;J	P,P;X	a0
A	K,l0+8(FP)
B	N,64a;A$9380371,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	60a,H;E-48(H),G
B	m+0(FP),F
B	32(F),N;E-32(H),P;A$-1,(N)(P*1);E-36(H),P;A	D,(N)(P*1);E-40(H),P;A$9380371,(N)(P*1);E-44(H),P;A$4,(N)(P*1);A	G,P;A$8464842,(N)(P*1);E-68(H),P;E-52(H),Q;A$0,(N)(Q*1);E-60(H),O;B$0,(N)(O*1);A	P,P;B$0,(N)(P*1);A(Q)(N*1),P;E-12(H),Q;A	P,(N)(Q*1);B(O)(N*1),P;E-20(H),Q;B	P,(N)(Q*1);E-68(H),P;B(P)(N*1),P;V$-28,H;B	P,(N)(H*1);B	64a,H;A(H)(N*1),K;B	F,D;A$32,N;A	G,H
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18462(SB);C 24a,D
B	m+0(FP),G
I	40(G),$0;R	a2;J	D,D;R	a3;B	32(G),F;B	G,D
A	l1+12(FP),G
A	l0+8(FP),K
A	60a,H;a0:E	4(K),N;A(N)(F*1),F;J	F,F;R	a1;S	G,G;T	a4;a1:A	F,56a;A$9380371,K;B D,(g);A K,8a;M ·gcasmFwdFn18477(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;A	56a,K;A$32,N;A	D,H;B	G,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18689(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;A	60a,H;A	D,G;B	F,D;T	a4;a2:S	D,D
A D,r0+16(FP)
c
a3:B	G,D;A	60a,H;A$1,G;a4:A	H,80(D);A	G,D
A D,r0+16(FP)
c

TEXT ·Fn16879(SB),$88-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
B	32(D),F;E	12(K),H;A(H)(F*1),H;E	116(H),P;A(P)(F*1),P;V$40,P;U(F)(P*1),P;AD$3,P;AB	a0;A$1926,G;T	a7;a0:A	H,H;A(H)(F*1),F;I	F,$772;AI	a1;A$1926,G;T	a7;a1:I	F,$65536;R	a2;A$1926,G;T	a7;a2:
A	G,l1+12(FP)
A	G,K;A$43,G;A$2,N;B D,(g);A K,8a;B G,16a;A N,24a;M ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a8;J	D,D;R	a3;B	F,D;A$1934,G;T	a7;a3:B	F,D
A	l1+12(FP),K
A$2,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18859(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a8;J	D,D;R	a4;B	F,D;A$1934,G;T	a7;a4:B	32(F),H
A	l0+8(FP),P
V$36,P;l	P,H;C(H),G;B	F,D
A	l1+12(FP),K
A$2,N;B D,(g);A K,8a;B G,16a;A N,24a;M ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a8;J	D,D;R	a5;B	F,D;A$1934,G;T	a7;a5:B	F,D
A	l1+12(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn18860(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a8;J	D,D;X	a6;A$1,D;T	aa;a6:B	G,D;A$1934,G;a7:A	G,76a;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a8;A$9123752,K;A	76a,G;A$8564312,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a8
A	l0+8(FP),K
A$80,G;A$786691,N;S	H,H;A	H,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·Fn16899(SB)
B	m+0(FP),F
I	40(F),$0;X	a9;a8:S	D,D
A D,r0+32(FP)
c
a9:S	D,D;aa:
A D,r0+32(FP)
c

TEXT ·Fn16899(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
A	80(D),F;A	96(D),Q;A	F,O;t	Q,F;I	F,$65536;AI	a0;M Hp24(SB);T	a8;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	O,52a;B	32(D),F;E-16(O),Q;A	Q,80(D);E-4(O),Q;A	P,(F)(Q*1);A$20,K;A	N,G;A	H,N;A	P,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17931(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H
A	l0+8(FP),K
E	128(K),P;A(P)(H*1),Q;J	Q,Q;X	a1;E	96(K),Q;A(Q)(H*1),Q;I	Q,$1;X	a5;a1:A$1,(H)(P*1);E	2720(K),P;A(P)(H*1),P;J	P,P;X	a2;V$64,P;A(P)(H*1),P;J	P,P;X	a2;E	2728(K),N;B	64(D),Q;C	P,P;A(N)(H*1),H;j	Q,P;v	a7;B	56(D),N;y$4,P;B(N)(P*1),Q;B	8(N)(P*1),F;B	Ty7(SB),N;j	Q,N;R	a6;B(F),N;A	H,K;A$1,G;k$-24;M	N;k$24
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H
A	l0+8(FP),K
a2:E	96(K),F;A$1,(H)(F*1)
A	l1+12(FP),N
I	N,$-1;X	a5;E	2724(K),F;A(F)(H*1),F;J	F,F;X	a5;A$2,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn16348(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:
c
a4:B	F,D;a5:A	52a,G;A	G,80(D)
c
a6:B	Q,D;B	N,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn16918(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),P;A	P,64a;E-16(P),Q;A	Q,80(D);V$-4,P;A	P,76a;A$0,(F)(P*1);E	2216(K),P;A(P)(F*1),P;E	2220(K),Q;A(Q)(F*1),N;A	N,68a;A	G,K;A	P,G;A$1,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18873(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;J	D,D;X	a0;A	68a,G;V$2,G;s$31,G;V$-32,G;As	G;A	G,72a;A	64a,N;V$-4,N;B	F,D
A	l1+12(FP),K
A$1,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18857(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;J	D,D;R	a3;a0:B	F,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;A$9121391,K;A$4450,G;A$8697273,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a1
A	l0+8(FP),K
A$80,G;A$786691,N;S	H,H;A	H,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·Fn16899(SB)
B	m+0(FP),F
I	40(F),$0;X	a2;a1:S	D,D
A D,r0+16(FP)
c
a2:S	D,D;T	a4;a3:B	32(F),H;A	76a,P;A(P)(H*1),K;B	F,D;S	G,G;A	72a,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
B	m+0(FP),F
A$1,D;a4:A	64a,G;A	G,80(F)
A D,r0+16(FP)
c

TEXT ·Fn16927(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,56a;V$-16,H;A	H,80(D);E	4(K),H;A(H)(F*1),H;A	H,P;A(P)(F*1),K;V$672,H;A(H)(F*1),N;A$9376541,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18003(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;R	a0;S	D,D;T	a8;a0:A	D,60a;B	F,D;B D,(g);M ·gcasmFwdFn17984(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a6;J	D,D;R	a1;S	F,F;T	a5;a1:A	D,68a;A	D,K;B	G,D;A	60a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17990(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;AZ	a2;A	68a,D;B	F,G;S	F,F;T	a5;a2:
A	l0+8(FP),G
V$260,G;B	F,D;A	68a,K;A$32,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17992(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;AZ	a3;A	68a,D;B	F,G;S	F,F;T	a5;a3:
A	l0+8(FP),G
V$228,G;B	F,D;A	68a,K;A$32,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17992(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;AZ	a4;A	68a,D;B	F,G;S	F,F;T	a5;a4:A	56a,N;V$-4,N;B	F,D;A	68a,K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17994(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;SETGT	CL;U	CL,G;A	68a,D;A	G,F
B	m+0(FP),G
a5:A	F,64a;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn17985(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn16473(SB)
B	m+0(FP),G
I	40(G),$0;X	a7;a6:S	D,D
A D,r0+16(FP)
c
a7:B	G,F;A	64a,D;a8:A	56a,G;A	G,80(F)
A D,r0+16(FP)
c

TEXT ·Fn17000(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;E-16(F),H;B	32(D),P;A	H,80(D);C	G,H;J	G,G;Aj	a0;A$8,G;T	a6;a0:BC	H;A$8,G;T	a2;a1:A	Q,G;a2:E-1(G),Q;E(G)(F*1),O;E-9(O),O;A	O,O;z	SIB,(P)(O*1);At$8,H;AA	H,H;R	a1;A$258,G;a3:
B	D,m+0(FP)
A	F,60a;E	4(K),H;A	G,(P)(H*1);E(Q)(F*1),G;E-8(G),G;E-8(Q),N;As	N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17049(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a4;S	D,D
A D,r0+16(FP)
c
a4:A	60a,G;A	G,80(F)
A D,r0+16(FP)
c
a5:A	Q,G;a6:E-1(G),Q;E(G)(F*1),O;E-9(O),O;A	O,O;z	SIB,(P)(O*1);At$8,H;AA	H,H;R	a5;A$2,G;T	a3

TEXT ·Fn17029(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),Q;E-32(Q),O;A	O,80(D);E-20(Q),O;E-16(Q),W;A	W,(F)(O*1);J	G,G;R	a0;A$-1,G;T	a4;a0:E	4(G),O;A(O)(F*1),O;I	O,$30;v	a1;A$-1,G;T	a4;a1:C	O,W;A	G,H;B	W,G;A$1,Y;AC	G,Y;J$706998271,Y;X	a2;A$-1,G;T	a4;a2:
B	D,m+0(FP)
A	K,l0+8(FP)
A	Q,76a;E-8(Q),W;A	W,84a;B$0,(F)(W*1);B	·_consts+1040(SB),W;V	W,O;l	F,O;AF(O),O;E-16(Q),W;A	W,80a;A$0,(F)(W*1);E	8(H),W;A(W)(F*1),G;A	H,W;A(W)(F*1),N;E-20(Q),K;AG$4096,O;A	O,H;A$8192,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn17016(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a5;J	D,D;AI	a3;A	76a,Q;A	D,G;B	F,D;T	a4;a3:B	32(F),G;A	84a,K;A(K)(G*1),K
A	l0+8(FP),H
A	H,H;A	K,(G)(H*1);A	80a,K;A(K)(G*1),D;A	76a,Q;A	D,G;B	F,D;a4:A	Q,80(D);A	G,D
A D,r0+16(FP)
c
a5:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn17079(SB),$136-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),F;A	80(D),W;A	W,120a;E-32(W),Y;A	Y,80(D);E-24(W),Y;z$0,(F)(Y*1);E-28(W),Y;A$0,(F)(Y*1);J	H,H;X	a2;J	K,K;R	a0;E-28(W),K;a0:
A	H,l3+20(FP)
A	K,124a;A$0,64a;A	P,68a;A	Q,72a;V$-24,W;A$-1,P;S	Q,Q;A	Q,O;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;A 64a,Y;A Y,40a;A 68a,Y;A Y,44a;A 72a,Y;A Y,48a;M ·gcasmFwdFn17078(SB);C 56a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;AV	a1;B	32(F),G;A	124a,K;A	K,K;A(G)(K*1),G;T	a3;a1:B	F,D;A	124a,K
A	l3+20(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17098(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;S	G,G;T	a3;a2:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9133343,K;A$140,G;A$8709878,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$13,K;A$786690,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;S	G,G;a3:A	120a,K;A	K,80(F);A	G,D
A D,r0+32(FP)
c
a4:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn17327(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);J	G,G;AI	a0;S	D,D;T	a6;a0:B	32(D),F;E	4(K),H;A(H)(F*1),P;A	G,N;AK$5,N;I	P,N;AZ	a5
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,60a;A	N,56a;E	8(K),Q;A(F)(Q*1),Q;E	1(N),O;A	O,52a;I	Q,N;AZ	a2
B	D,m+0(FP)
A	O,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17310(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;R	a1;S	D,D;T	a6;a1:B	32(F),H;A	60a,Q;A(Q)(H*1),P;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
A	56a,N;A	52a,O;B	H,F;A	Q,H;a2:I	P,N;AZ	a3;A	N,Q;t	P,Q;q	Q;AC$2,Q;J	Q,Q;X	a3;B	F,64a;A	K,H;A(F)(H*1),F;E(F)(P*4),K;S	G,G;A	Q,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
A	l1+12(FP),G
B	64a,F
A	l0+8(FP),K
A	60a,H;A	56a,N;A	52a,O;a3:A	O,(F)(H*1);T	a5;a4:S	D,D
A D,r0+16(FP)
c
a5:A	K,K;A(F)(K*1),K;E(K)(N*4),K;A	K,K;AR(F)(K*1),H;C(H),H;C	G,G;A$1,N;AC	G,N;C	N,N;Ak	N,H;A	H,(F)(K*1);A$1,D;a6:
A D,r0+16(FP)
c

TEXT ·Fn17364(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
A	80(D),P;A	P,80a;E-16(P),F;A	F,80(D);J	H,H;X	a0;S	F,F;T	a1;a0:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
S	K,K;B D,(g);A K,8a;M ·gcasmFwdFn17281(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a4;J	D,D;X	a3
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),N
A	80a,P;A	D,H;A	H,F
B	m+0(FP),D
a1:A	F,84a;V$-4,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn17363(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a4;A	D,76a;B	32(F),G;A	80a,H;E-4(H),N;A(G)(N*1),G;J	G,G;X	a2;B	F,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9132896,K;A$532,G;A$8902000,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$3,K;A$108,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	D,F;a2:B	F,D;A	84a,K;B D,(g);A K,8a;M ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;B	G,F;A	76a,D;T	a6;a3:B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9132896,K;A$525,G;A$8902000,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$3,K;A$524291,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;X	a5;a4:S	D,D
A D,r0+24(FP)
c
a5:S	D,D;a6:A	80a,G;A	G,80(F)
A D,r0+24(FP)
c

TEXT ·Fn17460(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
A	80(D),F;E-16(F),P;B	32(D),Q;A	P,80(D);J	H,H;R	a0;S	G,G;T	a6;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	F,60a;A	H,F;A(F)(Q*1),F;A	F,64a;A	F,H;B	H,80a;A(H)(Q*1),K;V$4,F;A	F,68a;A(F)(Q*1),N;S	G,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17086(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;AI	a1;B	F,D;A	60a,F;S	G,G;T	a6;a1:A	D,K;A$9130604,G;A$143,N;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),H;A	60a,G;E-4(G),P;A	D,(H)(P*1);J	D,D;R	a2;B	F,D;A	G,F;S	G,G;T	a6;a2:A	64a,P;V$20,P;A	D,(H)(P*1)
A	l1+12(FP),P
A	P,P;B	P,72a;A	D,(H)(P*1);B	80a,P;A(P)(H*1),K;A	68a,P;A(P)(H*1),N;V$-4,G;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17086(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+24(FP)
c
a4:B	32(F),G;A	64a,K;V$16,K;A(G)(K*1),K;A(K)(G*1),K;J	K,K;R	a5;B	F,D;A	60a,F;S	G,G;T	a6;a5:B	72a,H;A(H)(G*1),H
A	l2+16(FP),N
A	N,N;t	H,K;A	K,(G)(N*1);B	F,D;A	60a,F;A$1,G;a6:A	F,80(D);A	G,D
A D,r0+24(FP)
c

TEXT ·Fn17538(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);A$24142300,K;B D,(g);A K,8a;M ·gcasmFwdFn17099(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a4;A	D,60a;J	D,D;R	a0;A$524301,F;A$752,K;T	a2;a0:B	32(G),F
A	l1+12(FP),H
V$28,H;A(H)(F*1),F;A	D,K;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19984(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;R	a1;B	F,G;A$524299,F;A$756,K;T	a2;a1:B	32(F),H;A	60a,N;V$4,N;A(N)(H*1),K
A	l1+12(FP),G
V$4,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17048(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;R	a3;B	F,G;A$524301,F;A$760,K;a2:A	F,56a;A	K,52a;B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9133598,K;A	52a,G;A$8603158,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$46,K;A	56a,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A	60a,K;A$24142300,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17094(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;S	D,D
A D,r0+16(FP)
c
a3:B	32(F),H
A	l0+8(FP),N
A	N,N;B	N,64a;A(N)(H*1),K;B	F,D;A$24142300,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17094(SB)
B	m+0(FP),F
I	40(F),$0;X	a5;a4:S	D,D
A D,r0+16(FP)
c
a5:B	32(F),G;B	64a,F;A	60a,K;A	K,(G)(F*1);A$1,D
A D,r0+16(FP)
c

TEXT ·Fn17548(SB),$72-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
AE	AL,(D);A	K,G;A$-1,N;A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn19807(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;Aj	a0;A	D,60a
A	l3+20(FP),K
A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19808(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;R	a1;a0:
A	l2+16(FP),G
A	l1+12(FP),F
J	G,F;X	a7;AD$4,F;AB	a7
A	l4+24(FP),G
J	G,G;X	a7;S	D,D;T	a9;a1:B	32(F),G;E	4(D),H;A(G)(H*1),K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
A	l2+16(FP),G
A	l1+12(FP),F
J	G,F;X	ab;AD$5,F;AB	a6;A	D,56a
B	m+0(FP),D
A	l3+20(FP),K
A	l0+8(FP),G
A	60a,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn19807(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;AI	a2;A	56a,D
A	l1+12(FP),F
T	a6;a2:
A	l3+20(FP),K
A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19808(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+32(FP)
c
a4:J	D,D;X	a5;S	D,D;T	a9;a5:A	56a,D
A	l1+12(FP),F
a6:AK$6,F;I	D,$1;AS	CL;U	CL,G;J	G,F;R	aa;J	D,D;X	a8;a7:A$1,D;T	a9;a8:S	D,D;a9:
A D,r0+32(FP)
c
aa:S	D,D
A D,r0+32(FP)
c
ab:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn17566(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17527(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;R	a0;B	F,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9131675,K;A$947,G;A$8803288,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$46,K;A$104,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;S	D,D
A D,r0+24(FP)
c
a0:A	D,60a
A	l1+12(FP),K
A	D,G
A	l2+16(FP),N
B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17464(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;R	a1;S	D,D;T	a3;a1:B	F,D;A	60a,K;A$11,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17205(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a4
A	l0+8(FP),K
A	60a,G
A	l1+12(FP),N
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17528(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a2;A$1,D;T	a3;a2:B	F,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9131675,K;A$958,G;A$8803288,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$46,K;A$103,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	D,F;S	D,D;a3:A	D,56a;B	F,D;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn17223(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:S	D,D
A D,r0+24(FP)
c
a5:A	56a,D
A D,r0+24(FP)
c

TEXT ·Fn17574(SB),$72-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;E	4(K),H;A(H)(F*1),H;J	H,H;R	a2;E	8(K),H;A(H)(F*1),H;J	H,H;R	a0;A$-1,P;T	a1;a0:A	H,P;A(P)(F*1),P;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
J	P,P;AV	a3;A	H,60a;q	P;J	H,H;T	a6;a2:
c
a3:A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn19439(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),F
A	l0+8(FP),H
A	H,H;A(H)(F*1),K;A$9128498,G;A$181,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a4
A	l0+8(FP),K
A$9128498,G;A$182,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;X	a2;a4:
c
a5:B	32(D),Q;A	60a,H;J	H,H
A	l0+8(FP),K
A	F,P;B	Q,F;a6:A	P,52a;R	a7;S	Q,Q;T	aa;a7:E-2(P),Q;J	Q,Q;AI	a8;S	Q,Q;T	aa;a8:A	H,O;A(F)(O*1),O;I	O,Q;AZ	a9;S	Q,Q;T	aa;a9:E	4(H),Q;A(F)(Q*1),Q;E(Q)(P*4),Q;E-8(Q),Q;A	Q,Q;A(F)(Q*1),Q;aa:A	Q,56a;E	8(Q),H;A(F)(H*1),K;A$9128498,G;A$176,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),F;A	56a,H;V$4,H;A(H)(F*1),K;A$9128498,G;A$177,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A	56a,K;A$9128498,G;A$178,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A	52a,F;AP	F;I	F,$1;AU	a5;A	60a,H;T	a3

TEXT ·Fn17583(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	G,H;l	F,H;AF(H),H;J	H,H;Aj	a0;E	4(K),N;A(F)(N*1),N;T	a1;a0:A	G,D
A D,r0+16(FP)
c
a1:U	SIB,H;E(N)(H*2),H;A	H,H;n(H)(F*1),H;AD$5,H;AB	a4;E	1(G),H;l	F,H;AF(H),H;J	H,H;AI	a2;V$2,G;T	a6;a2:E(N)(H*2),H;A	H,H;n(H)(F*1),H;AD$3,H;AB	a3;q	G;T	a6;a3:V$2,G;T	a6;a4:J$775,H;R	a5;E	12(K),P;A(F)(P*1),P;J	P,P;X	a0;AD$12,H;AB	a0;a5:q	G;a6:A	G,H;l	F,H;AF(H),H;J	H,H;AI	a1;T	a0

TEXT ·Fn17628(SB),$72-12
L
B m+0(FP),D
AE	AL,(D);A$40,K;A$9133838,G;A$17,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;J	D,D;X	a1;A	D,60a;B	F,D;B D,(g);M ·gcasmFwdFn19435(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),H;J	D,D;X	a0;E	24(D),N;A$11134,(H)(N*1);a0:A	60a,K;E	4(K),N;A	D,(H)(N*1);J	D,D;X	a4;E	8(K),N;A$1,(H)(N*1);A	K,N;A$27910612,(H)(N*1);B	·_consts+1048(SB),N;A(H)(N*1),H;J	H,H;X	a3;B	64(G),N;C	H,H;j	N,H;v	a8;B	56(G),N;y$4,H;B(N)(H*1),D;B	8(N)(H*1),F;B	Ty3(SB),H;j	D,H;R	a7;B(F),H;B	G,D;k$-32;M	H;k$32
B	m+0(FP),G
I	40(G),$0;R	a5;J	D,D;R	a2;B	G,D;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn17629(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;a1:S	D,D
A D,r0+8(FP)
c
a2:A	60a,D
A D,r0+8(FP)
c
a3:A	K,D
A D,r0+8(FP)
c
a4:B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$9133838,K;A$23,G;A$9000734,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$37,K;A$524303,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A	60a,K;A$9133838,G;A$24,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;X	a6;a5:S	D,D
A D,r0+8(FP)
c
a6:S	D,D
A D,r0+8(FP)
c
a7:B	H,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);AO	D,D

TEXT ·Fn17632(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);J	K,K;X	ap
A	G,l1+12(FP)
J	N,N;X	a0;S	F,F;T	a1;a0:
A	K,l0+8(FP)
S	K,K;B D,(g);A K,8a;M ·gcasmFwdFn17281(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	aq;J	D,D;X	ao
A	l0+8(FP),K
A	D,N;A	N,F;B	G,D;a1:A	F,48a;A	N,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17637(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	aq
A	l1+12(FP),G
J	G,G;X	am;J	D,D;AV	al;E-713(D),G;C	G,G;j	G,$21;AU	ag;AR ·Fn17632_jt159(SB),K;T(K)(G*8);f$0x0F;f$0x1F;f$0x80;r$0x226B70B6;f$0x0F;f$0x1F;f$0x80;r$0xDD948F49;T a2;f$0x0F;f$0x1F;f$0x80;r$0x276770D3;f$0x0F;f$0x1F;f$0x80;r$0xD8988F2C;T a9;f$0x0F;f$0x1F;f$0x80;r$0x226870AA;f$0x0F;f$0x1F;f$0x80;r$0xDD978F55;T a3;f$0x0F;f$0x1F;f$0x80;r$0x22654EA2;f$0x0F;f$0x1F;f$0x80;r$0xDD9AB15D;T a4;f$0x0F;f$0x1F;f$0x80;r$0x22623366;f$0x0F;f$0x1F;f$0x80;r$0xDD9DCC99;T a5;f$0x0F;f$0x1F;f$0x80;r$0x2262387F;f$0x0F;f$0x1F;f$0x80;r$0xDD9DC780;T a6;f$0x0F;f$0x1F;f$0x80;r$0x27645E16;f$0x0F;f$0x1F;f$0x80;r$0xD89BA1E9;T a7;f$0x0F;f$0x1F;f$0x80;r$0x27677CB8;f$0x0F;f$0x1F;f$0x80;r$0xD8988347;T a8;f$0x0F;f$0x1F;f$0x80;r$0x275F0EB6;f$0x0F;f$0x1F;f$0x80;r$0xD8A0F149;T aa;f$0x0F;f$0x1F;f$0x80;r$0x275F1A9B;f$0x0F;f$0x1F;f$0x80;r$0xD8A0E564;T ab;f$0x0F;f$0x1F;f$0x80;r$0x27614EBF;f$0x0F;f$0x1F;f$0x80;r$0xD89EB140;T ac;f$0x0F;f$0x1F;f$0x80;r$0x276FB973;f$0x0F;f$0x1F;f$0x80;r$0xD890468C;T ad;f$0x0F;f$0x1F;f$0x80;r$0x2772D4AF;f$0x0F;f$0x1F;f$0x80;r$0xD88D2B50;T ae;f$0x0F;f$0x1F;f$0x80;r$0x2772E247;f$0x0F;f$0x1F;f$0x80;r$0xD88D1DB8;T af;a2:A$24172312,G;T	ai;a3:A$24172328,G;T	ai;a4:A$24172336,G;T	ai;a5:A$24172264,G;T	ai;a6:A$24172224,G;T	ai;a7:A$24172272,G;T	ai;a8:A$24172232,G;T	ai;a9:S	G,G;T	ak;aa:A$24172280,G;T	ai;ab:A$24172240,G;T	ai;ac:A$24172288,G;T	ai;ad:A$24172248,G;T	ai;ae:A$24172296,G;T	ai;af:A$24172256,G;T	ai;ag:I	D,$409;R	ah;A$24172304,G;T	ai;ah:I	D,$415;R	aj;A$24172320,G;ai:B	32(F),H;A	G,G;A(H)(G*1),G;T	ak;aj:S	G,G;ak:J	G,G;A$0,G;u	D,G;T	an;al:A	D,G;T	an;am:A	D,G;an:A	G,52a;B	F,D;A	48a,K;B D,(g);A K,8a;M ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;R	aq;A	52a,D
A D,r0+24(FP)
c
ao:B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	aq;A$9128174,K;A$33,G;A$8873731,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	aq;A$16,K;A$524291,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	aq;S	D,D
A D,r0+24(FP)
c
ap:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	aq;A$9128174,K;A$26,G;A$8873731,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	aq;A$16,K;A$786690,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;X	ar;aq:S	D,D
A D,r0+24(FP)
c
ar:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn17672(SB),$64-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
AE	AL,(D);J	H,H;A$0,F;u	N,F;J	F,F;R	a0;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$9127586,K;A$294,G;A$8585994,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$16,K;A$786690,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;S	D,D
A D,r0+32(FP)
c
a0:
A	G,l1+12(FP)
A	H,l3+20(FP)
B	32(D),F;E	8(G),H;A	H,52a;A(H)(F*1),K;A	N,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17312(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;X	a6;B	32(F),H;A	52a,N;A(N)(H*1),N;V$12,N;A$0,(H)(N*1)
A	l1+12(FP),N
V$12,N;A	N,52a;A(N)(H*1),K;B	F,D
A	l3+20(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17312(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;R	a1;S	D,D;T	a5;a1:B	32(F),H;A	52a,N;A(N)(H*1),N;V$12,N;A$0,(H)(N*1)
A	l1+12(FP),N
V$16,N;A	N,52a;A(N)(H*1),K;B	F,D;A$24142280,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17312(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	a3;a2:S	D,D
A D,r0+32(FP)
c
a3:J	D,D;R	a4;S	D,D;T	a5;a4:B	32(F),G;A	52a,F;A(F)(G*1),F;V$12,F;A$0,(G)(F*1)
A	l1+12(FP),F
V$20,F;A$1,(G)(F*1);A$1,D;a5:
A D,r0+32(FP)
c
a6:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn17739(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),G;A	96(D),F;A	G,H;t	F,G;B	32(D),F;I	G,$65536;AI	a0;M Hp24(SB);T	aa;a0:
B	D,m+0(FP)
E-32(H),G;A	G,80(D);J	K,K;R	a1;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A$9118823,K;A$596,G;A$8413442,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A$16,K;A$786690,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a7;B	F,G;S	D,D;T	a9;a1:
A	K,l0+8(FP)
E	44(K),G;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn17281(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;J	D,D;R	a2;S	D,D;T	a9;a2:A	D,52a
A	l0+8(FP),K
A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17736(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a3;B	F,G;S	D,D;T	a6;a3:B	32(F),G
A	l0+8(FP),K
E	16(K),H;A(G)(H*1),G;J	G,G;X	a5;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn17737(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;J	D,D;R	a4;S	D,D;T	a6;a4:B	G,D
A	l0+8(FP),K
A	52a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17738(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a5;B	F,G;S	D,D;T	a6;a5:B	F,G;A$1,D;a6:A	D,48a;B	G,D;A	52a,K;B D,(g);A K,8a;M ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;X	a8;a7:S	D,D
A D,r0+16(FP)
c
a8:A	48a,D;a9:V$32,80(G)
A D,r0+16(FP)
c
aa:T	aa

TEXT ·Fn17742(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	ab;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
B	32(D),H;E-32(P),N;A	N,80(D);A	K,N;A(N)(H*1),N;V$20,N;A(N)(H*1),N;J	N,N;X	a1;B	64(D),H;C	N,N;j	H,N;v	aa;B	56(D),H;y$4,N;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty2(SB),H;j	P,H;R	a9;B(F),H;k$-24;M	H;k$24
B	m+0(FP),H
I	40(H),$0;R	a2;J	D,D;X	a7;B	32(H),G;B	H,D
A	l0+8(FP),K
B	G,H;a1:E	8(K),G;A	G,52a;A(G)(H*1),K;B D,(g);A K,8a;M ·gcasmFwdFn17755(SB)
B	m+0(FP),D
I	40(D),$0;R	a2
A	l1+12(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn17761(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a3;a2:S	D,D
A D,r0+16(FP)
c
a3:B	32(G),F;A	52a,K;A	D,(F)(K*1);J	D,D;R	a4
A	l0+8(FP),H
T	a6;a4:E	16(D),H;A(H)(F*1),H;I	H,$1172;X	a5
A	l0+8(FP),H
T	a6;a5:
A	l0+8(FP),H
E	32(H),N;AG$4,(F)(N*1);E	52(H),N;q(F)(N*1);a6:V$52,H;q(F)(H*1);A(K)(F*1),F;J	F,F;AS	DL;U	DL,F;T	a8;a7:B	H,G;S	F,F;a8:V$32,80(G);A	F,D
A D,r0+16(FP)
c
a9:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:T	ab

TEXT ·Fn17773(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	a7;a0:
B	D,m+0(FP)
B	32(D),H;E-32(P),N;A	N,80(D);A	K,N;A(H)(N*1),N;E	60(N),P;A(P)(H*1),P;J	P,P;X	a2;A	G,Q;A(H)(Q*1),H;I	H,N;R	a1;B	64(D),H;C	P,N;j	H,N;v	a6;B	56(D),H;y$4,N;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty2(SB),H;j	P,H;R	a5;B(F),H;k$-24;M	H;k$24
B	m+0(FP),H
I	40(H),$0;R	a4;T	a3;a1:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9134136,K;A$847,G;A$8397038,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$16,K;A$101,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;B	F,H;S	D,D;T	a3;a2:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9134136,K;A$843,G;A$8397038,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$16,K;A$786689,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;B	F,H;S	D,D;a3:V$32,80(H)
A D,r0+16(FP)
c
a4:S	D,D
A D,r0+16(FP)
c
a5:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn17780(SB),$56-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),H;A	K,P;A(H)(P*1),P;E	92(P),Q;A(Q)(H*1),Q;J	Q,Q;X	a2;A	G,O;A(H)(O*1),O;I	O,P;R	a1;E	16(K),P;A(P)(H*1),P;J	P,P;X	a0;E	4(G),O;A(O)(H*1),H;J	H,H;X	a0;I	H,P;R	a1;a0:B	64(D),H;C	Q,P;j	H,P;v	a6;B	56(D),H;y$4,P;B(H)(P*1),Q;B	8(H)(P*1),F;B	Ty0(SB),H;j	Q,H;R	a5;B(F),H;k$-24;M	H;k$24
B	m+0(FP),H
I	40(H),$0;R	a3
A D,r0+24(FP)
c
a1:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$9134136,K;A$1002,G;A$8469859,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$16,K;A$101,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;S	D,D
A D,r0+24(FP)
c
a2:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$9134136,K;A$998,G;A$8469859,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$16,K;A$786689,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+24(FP)
c
a4:S	D,D
A D,r0+24(FP)
c
a5:B	Q,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AO	D,D

TEXT ·Fn17786(SB),$56-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);J	K,K;X	a6;B	32(D),F;A	K,P;A(F)(P*1),P;V$4,P;A(P)(F*1),P;I	P,$407;R	a3;E	44(K),P;A(P)(F*1),P;J	P,P;X	a3;E	48(K),P;A(P)(F*1),Q;J	Q,Q;X	a3;E	52(K),Q;A(Q)(F*1),O;J	O,O;X	a3;E	56(K),O;A(O)(F*1),O;J	O,O;X	a3;V$60,K;A(K)(F*1),K;J	K,K;R	a3;J	G,G;X	a0;A	G,G;A	O,(F)(G*1);a0:J	N,N;X	a1;A(Q)(F*1),G;A	N,K;A	G,(F)(K*1);a1:J	H,H;X	a2;A(P)(F*1),G;A	H,K;A	G,(F)(K*1);a2:A$1,D
A D,r0+24(FP)
c
a3:
B	D,m+0(FP)
B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9134136,K;A$1403,G;A$8573608,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$16,K;A$786689,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;X	a5;a4:S	D,D
A D,r0+24(FP)
c
a5:S	D,D
A D,r0+24(FP)
c
a6:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn1780(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;E-80(F),P;E	32(K),Q;l	32(D),Q;A	P,80(D);I(Q),$0;R	a0;S	G,G;T	a4;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	F,56a;A	P,64a;E-64(F),K;A	K,68a;A$50,G;A$8497425,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11088(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a5
A	l0+8(FP),K
A	68a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15433(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a5;J	D,D;X	a3;B	32(F),P;A$1,D;T	a2;a1:B	32(F),Q;E	1(P),D;B	Q,P;a2:A	D,60a;A	64a,H;A	H,Q;A	D,(P)(Q*1);B	F,D;A	68a,K;A$50,G;A$9091689,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11088(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a5
A	l0+8(FP),K
A	68a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn15433(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a5;J	D,D;X	a3;A	60a,P;I	P,$1000;R	a1;B	F,D;A	56a,F;S	G,G;T	a4;a3:B	F,D
A	l0+8(FP),K
A	l1+12(FP),G
A	68a,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn15353(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;A	D,G;B	F,D;A	56a,F;a4:A	F,80(D);A	G,D
A D,r0+16(FP)
c
a5:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn18044(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;A	80(D),N;E-64(N),H;A	H,80(D);E-16(N),H;B$0,(F)(H*1);E-24(N),H;B$0,(F)(H*1);E-32(N),H;B$0,(F)(H*1);E-40(N),H;B$0,(F)(H*1);E-48(N),P;B$0,(F)(P*1);E-52(N),P;A$0,(F)(P*1);E	92(K),P;AG$256,(F)(P*1);A	K,P;A(F)(P*1),Q;J	Q,Q;X	a0;V$36,Q;A(F)(Q*1),Q;J	Q,Q;X	a2;a0:
B	D,m+0(FP)
A	N,60a;E-48(N),Q;E-36(N),O;B$-4294967292,W;B	W,(F)(O*1);E-52(N),O;A	O,(F)(H*1);E-44(N),H;A$2,(F)(H*1);A	Q,H;A$8859218,(F)(H*1);A(F)(P*1),H;E	144(K),P;A(P)(F*1),G;A	H,K;A	Q,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18394(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;J	D,D;AS	CL;U	CL,G;B	F,D;A	60a,N;T	a3;a1:S	D,D
A D,r0+16(FP)
c
a2:A$1,G;a3:A	N,80(D);A	G,D
A D,r0+16(FP)
c

TEXT ·Fn1818(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,64a;E-16(H),P;A	P,80(D);E	28(K),P;A(F)(P*1),P;I	P,$1;R	a3;E	56(K),P;U(F)(P*1),P;E	48(K),Q;I	P,$4;R	a0;A	Q,P;B(P)(F*1),P;E-8(H),Q;B	P,(F)(Q*1);T	a1;a0:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	Q,68a;E-8(H),G;A	Q,K;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11526(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;X	a2;B	32(F),H;A	64a,Q;E-8(Q),O;B(O)(H*1),P;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
B	H,F;a1:E	16(K),H;A(F)(H*1),K;V$-80,K;B	P,N;B D,(g);A K,8a;A G,12a;B N,16a;M ·gcasmFwdFn1812(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;T	a5;a2:B	F,D;A$9,G;A$1,F;A	68a,K;T	a4;a3:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A$1,G;S	F,F;S	K,K;a4:S	N,N;A	N,H;A	K,P;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;a5:A	64a,D;A	D,80(F)
c
a6:
c

TEXT ·Fn1826(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(F)(H*1),H;I	H,$1;R	a5;E	56(K),H;U(F)(H*1),H;V$48,K;A	K,68a;I	H,$6;R	a0;A	K,H;A(H)(F*1),H;J	H,H;X	a2;T	a1;a0:A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11520(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a4;B	32(F),G;A	D,H;B	G,F
B	m+0(FP),D
a1:E	16(H),G;A(G)(F*1),G;A	G,64a;E	20(H),K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	64a,G;I	D,G;R	a3
B	m+0(FP),D
B	32(D),F;a2:l	·_consts+128(SB),F;A(F),K;A$8565793,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a7
c
a3:
B	m+0(FP),F
a4:B	F,D;A$9,G;A$1,F;A$16,K;A	68a,H;T	a6;a5:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A$1,G;S	F,F;S	K,K;S	H,H;a6:S	N,N;A	H,P;A	K,H;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a7
c
a7:
c

TEXT ·Fn18342(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);A$84,K;A$9118763,G;A$23,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;J	D,D;X	a5;B	32(F),H;A	D,P
A	l0+8(FP),Q
A	Q,(H)(P*1);E	8(D),P;U(P)(H*1),Q;s$254,Q
A	l2+16(FP),O
s$1,O;AG	O,Q;z	R9B,(H)(P*1)
A	l1+12(FP),P
I	P,$3;AU	a0;B	·_consts+1056(SB),Q;V	P,Q;U(Q)(H*1),Q;E	72(D),O;A	Q,(H)(O*1);a0:E	80(D),Q;A$1,(H)(Q*1);E	76(D),Q;A	P,(H)(Q*1)
A	l3+20(FP),K
J	K,K;X	a4;A	D,60a;B	F,D;A$9118763,G;A$50,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18840(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;B	32(F),H;A	60a,P;E	4(P),Q;A	D,(H)(Q*1);J	D,D;R	a3;B	F,D;S	K,K;A$9118763,G;A$57,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;A	60a,K;A$9118763,G;A$60,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;X	a2;a1:S	D,D
A D,r0+24(FP)
c
a2:S	D,D
A D,r0+24(FP)
c
a3:A	P,D
A D,r0+24(FP)
c
a4:
A D,r0+24(FP)
c
a5:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn18417(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(G),P;A	P,60a;A(P)(F*1),Q;A	Q,56a;J	Q,Q;X	a0;A	Q,H;T	a1;a0:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	G,H;A(H)(F*1),K;S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18438(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),P;A	60a,Q;A	D,(P)(Q*1);J	D,D;X	a4
A	l1+12(FP),G
A	l0+8(FP),K
A	56a,H;B	P,F;A	D,Q
B	m+0(FP),D
A	60a,P;a1:A	K,O;A(F)(O*1),O;J	O,O;X	a3;A	G,P;B	P,64a;A(F)(P*1),P;E	8(G),O;A(O)(F*1),N;A	Q,G;A	K,H;A	P,K;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18444(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;J	D,D;AS	SIB;U	SIB,H;A	56a,N;J	N,N;R	a2;J	D,D;R	a2;B	32(F),H;B	64a,N;A(N)(H*1),K;A	60a,N;A(N)(H*1),G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18439(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),G;A	60a,F;A$0,(G)(F*1);S	H,H;a2:A	H,D
A D,r0+16(FP)
c
a3:A$1,D
A D,r0+16(FP)
c
a4:B	F,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$9133552,K;A$37,G;A$8467962,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$6,K;A$524294,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;X	a6;a5:S	D,D
A D,r0+16(FP)
c
a6:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn18475(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),G;A	G,60a;V$-16,G;A	G,80(D);A$4,K;B D,(g);B K,8a;M ·gcasmFwdFn18804(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;J	D,D;R	a0;B	G,F;A	60a,H;S	D,D;T	a4;a0:B	G,D
A	l1+12(FP),K
A$2,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19043(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),G;A	60a,H;E-4(H),N;A	D,(G)(N*1);J	D,D;R	a4;A	N,68a;B	F,D
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn18764(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;A	D,64a;A	D,K;B	G,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18763(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;R	a1;B	F,D;B D,(g);M ·gcasmFwdFn17932(SB);C 8a,D
B	m+0(FP),D
I	40(D),$0;R	a2
A	l0+8(FP),K
A	l1+12(FP),G
S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18049(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn18028(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B D,(g);M ·gcasmFwdFn17933(SB);C 8a,D
B	m+0(FP),D
I	40(D),$0;R	a2;A	64a,K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18763(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;R	a1;A	60a,H;S	D,D;T	a4;a1:A	60a,H;V$-4,H;A	64a,K;A	D,G;A$11525,N;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18762(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a3;a2:S	D,D
A D,r0+16(FP)
c
a3:B	32(F),G;A	68a,K;A(G)(K*1),G;J	D,D;A$0,D;u	G,D;A	60a,H;a4:A	H,80(F)
A D,r0+16(FP)
c

TEXT ·Fn18478(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),G;A	G,60a;V$-16,G;A	G,80(D);A$8,K;B D,(g);B K,8a;M ·gcasmFwdFn18804(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;J	D,D;R	a0;B	G,F;A	60a,H;S	D,D;T	a4;a0:B	G,D
A	l1+12(FP),K
A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19043(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),G;A	60a,H;E-4(H),N;A	D,(G)(N*1);J	D,D;R	a4;A	N,68a;B	F,D
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn18764(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;A	D,64a;A	D,K;B	G,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18763(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;R	a1;B	F,D;B D,(g);M ·gcasmFwdFn17932(SB);C 8a,D
B	m+0(FP),D
I	40(D),$0;R	a2
A	l0+8(FP),K
A	l1+12(FP),G
S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18003(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn17981(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B D,(g);M ·gcasmFwdFn17933(SB);C 8a,D
B	m+0(FP),D
I	40(D),$0;R	a2;A	64a,K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18763(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;R	a1;A	60a,H;S	D,D;T	a4;a1:A	60a,H;V$-4,H;A	64a,K;A	D,G;A$11526,N;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18762(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a3;a2:S	D,D
A D,r0+16(FP)
c
a3:B	32(F),G;A	68a,K;A(G)(K*1),G;J	D,D;A$0,D;u	G,D;A	60a,H;a4:A	H,80(F)
A D,r0+16(FP)
c

TEXT ·Fn18504(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18496(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a1;J	D,D;AV	a2;B	32(F),H
A	l2+16(FP),N
E	4(N),P;A(H)(P*1),P;I	P,$2;R	a0
A	l0+8(FP),K
I	K,$4;R	a3;E	24(N),G;A(G)(H*1),P;T	a5;a0:S	D,D;T	a2;a1:S	D,D
A D,r0+24(FP)
c
a2:
A D,r0+24(FP)
c
a3:B	F,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;T	a2;a4:A	Q,P;a5:E	1(P),Q;A	P,O;l	H,O;AF(O),O;U	R10B,W;I	W,$32;R	a6;A	Q,P;T	a5;a6:E-14(O),Y;I	Y,$-6;AU	a4;I	W,$43;R	a7;A$1,D;T	a8;a7:I	W,$45;R	a9;S	D,D;a8:A	Q,W;l	H,W;AF(W),O;T	aa;a9:A	P,Q;A$1,D;aa:E-48(O),P;I	P,$9;AU	ab;q	Q;S	O,O;T	ai;ab:S	P,P;ac:J	D,D;X	ad;As	P;ad:I	P,$3;AU	ae;B	·_consts+1064(SB),Q;E(Q)(P*4),P;A	P,P;A(H)(P*1),P;A(P)(H*1),P;T	af;ae:S	P,P;af:A	P,(H)(G*1);J	P,P;R	ag;B	F,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;A$9131175,K;A$1081,G;A$8916045,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;A$6,K;A$222,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a1;S	D,D
A D,r0+24(FP)
c
ag:B	F,D;A	P,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
A	l2+16(FP),N
E	20(N),G
B	m+0(FP),F
l	32(F),G;A	D,(G)
A	l0+8(FP),K
T	a3;ah:q	Q;ai:V	O,O;E(O)(O*4),O;t	P,O;A	Q,P;l	H,P;AF(P),P;V$-48,P;I	P,$10;AM	ah;A	O,P;T	ac

TEXT ·Fn18539(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$2;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-44(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn1854(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;A	K,F;A(F)(G*1),K;A	K,32a;E	12(K),F;A(F)(G*1),F;J	F,F;X	a1;A	F,H;A(H)(G*1),N;E-1(N),P;A	P,(G)(H*1);I	N,$1;X	a0;E	4(F),H;A(H)(G*1),G;J$-1008,G;R	a1;A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A	32a,K;T	a1;a0:A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A	32a,K;a1:B D,(g);A K,8a;M ·gcasmFwdFn11603(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;A	32a,K;E	16(K),F;A(F)(G*1),H;J	H,H;X	a3;A	F,36a;A	H,N;A(N)(G*1),P;E-1(P),Q;A	Q,(G)(N*1);I	P,$1;X	a2;E	4(H),N;A(N)(G*1),N;J$-1008,N;R	a3;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;A	36a,F;A	32a,K;T	a3;a2:A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;A	36a,F;A	32a,K;a3:A$0,(G)(F*1);E	8(K),F;B$0,(G)(F*1);A	K,F;B$0,(G)(F*1);B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a4
c
a4:
c

TEXT ·Fn18540(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$3;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-40(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18541(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$4;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-36(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18542(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$5;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-32(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18543(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$6;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-28(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18544(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$7;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-24(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18545(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$8;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-20(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18548(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$2;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-92(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18549(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$3;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-88(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18550(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$4;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-84(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18551(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$5;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-80(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18552(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$6;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-76(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18553(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$7;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-72(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18554(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),G;A	80(D),F;A	F,56a;V$-96,F;A	F,76a;A	F,80(D);E	24(N),F;A	F,84a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;I	D,$6;X	a1;A	84a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18585(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;I	D,$912;X	a0;A	56a,H;S	D,D;T	aa;a0:B	32(G),F;a1:A	84a,H;A(F)(H*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn18491(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	72(D),H;A	H,80a;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G;I	G,$8;AB	a2
B	m+0(FP),G
T	a9;a2:
B	m+0(FP),D
B	32(D),G;A	80a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19452(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;AV	a3;A	56a,H;E-48(H),P;A	76a,Q;A	P,O;AG	Q,P;J	P,P;X	ab;A	D,60a;S	K,K;T	ad;a3:S	D,D;a4:J	D,D;X	a9;A	56a,H;E-68(H),P;A(F)(P*1),P;J	P,P;R	a5;S	D,D;T	aa;a5:
A	l2+16(FP),N
E	32(N),Q;A(F)(Q*1),Q;V$4,Q;A(F)(Q*1),Q;I	Q,$2;X	a6;S	D,D;T	aa;a6:A	84a,H;A	P,(F)(H*1);B	G,D
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18495(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	F,G;A	56a,H;T	aa;a9:A	56a,H;S	D,D;aa:A	H,80(G)
A D,r0+24(FP)
c
ab:A$1,D;T	a4;ac:E	4(Q),Y;E	4(O),Q;B	F,G;A	P,K;B	H,F;A	Y,O;ad:A	K,72a;A	Q,64a;A	O,68a;A	80a,H;A(F)(H*1),F;B	G,D;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19453(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	56a,N;I	N,$48;X	ae;E	4(D),P;A(P)(H*1),P;A	68a,Q;A	Q,O;A	P,(H)(O*1);T	af;ae:A	68a,Q;af:I	N,$96;X	ag;E	8(D),P;A(P)(H*1),P;A	64a,O;A	O,W;A	P,(H)(W*1);T	ah;ag:A	64a,O;ah:A	72a,P;q	P;A	60a,W;I	W,P;R	ac;B	F,G;B	H,F;A	N,H;T	ab

TEXT ·Fn18566(SB),$80-12
L
B m+0(FP),D
AE	AL,(D);A$84,K;A$9133819,G;A$1437,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18827(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;X	a5;A	D,64a;B	32(F),G;E	20(D),K;A$1,(G)(K*1);A	D,K;B$0,(G)(K*1);B	F,D;B D,(g);M ·gcasmFwdFn19029(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F;A	64a,N;E	24(N),H;A	H,68a;A	D,(F)(H*1);J	D,D;R	a0;A$1450,D;T	a1;a0:E	32(N),H;A$1,(F)(H*1);E	40(N),F;B	G,D;A$17,K;A	N,G;A	F,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18786(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;R	a4;B	F,G;A$1457,D;a1:A	D,60a;B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$9133819,K;A	60a,G;A$8436509,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$6,K;A$524303,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),G;A	68a,F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19031(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A	64a,K;A$9133819,G;A$1466,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;X	a3;a2:S	D,D
A D,r0+8(FP)
c
a3:S	D,D
A D,r0+8(FP)
c
a4:A	64a,D
A D,r0+8(FP)
c
a5:S	D,D
A D,r0+8(FP)
c

TEXT ·Fn18619(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),Q;A	Q,68a;E-16(Q),O;B	32(D),W;A	O,80(D);J	K,K;X	a2;A	K,O;A(O)(W*1),O;J	O,O;X	a0;E	48(K),O;A(O)(W*1),O;J	O,O;X	a1;a0:A	N,H;A$14762,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18420(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;T	a3;a1:E-4(Q),O;A	N,(W)(O*1);E-8(Q),O;A$14762,(W)(O*1);E	8(K),O;A(W)(O*1),O;V$148,O;l	W,O;C(O),O;B	64(D),W;j	W,O;v	a6;B	56(D),W;y$4,O;B(W)(O*1),Y;B	8(W)(O*1),F;B	Ty8(SB),O;j	Y,O;R	a5;B(F),O;E-8(Q),G;A$11590,N;S	H,H;A	H,P;k$-32;M	O;k$32
B	m+0(FP),Q
I	40(Q),$0;R	a4;B	Q,F;T	a3;a2:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$9126013,K;A$386,G;A$8466025,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$6,K;A$786690,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;S	D,D;a3:A	68a,G;A	G,80(F)
A D,r0+24(FP)
c
a4:S	D,D
A D,r0+24(FP)
c
a5:B	Y,D;B	O,K;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AO	D,D

TEXT ·Fn18912(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	80(D),Q;A	Q,72a;E-16(Q),O;A	O,80(D);E-4(Q),O;A	O,76a;A	N,(F)(O*1);E-4(Q),N;S	H,H;A$4,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn18913(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;X	a1;B	32(F),G
A	l0+8(FP),K
E	12(K),H;A(H)(G*1),H;A	76a,N;A(N)(G*1),N;I	N,H;AU	a4;V$8,K;A(K)(G*1),K;J	H,H;X	a0;A	K,D;A	H,P;T	a8;a0:A	K,D;T	a6;a1:S	D,D;T	a3;a2:S	D,D
A D,r0+24(FP)
c
a3:A	72a,G;A	G,80(F)
A D,r0+24(FP)
c
a4:I	H,N;AB	a5
A	l1+12(FP),K
A	K,K;A(K)(G*1),K;V	H,K;A	K,K;z$0,(G)(K*1);A$1,D;T	a3;a5:B	F,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$9123201,K;A$1403,G;A$8847527,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$15,K;A$128,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;S	D,D;T	a3;a6:t	D,K;A	K,H;T	a4;a7:AP	H;q	K;a8:A	K,Q;U(G)(Q*1),Q;J	Q,Q;X	a6;I	H,$1;R	a7;E(D)(P*1),K;T	a6

TEXT ·Fn18951(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
A	80(D),P;A	96(D),Q;A	P,O;t	Q,P;I	P,$65536;Aj	a0;E-32(O),P;B	32(D),Q;A	P,80(D);S	F,F;T	a3;a0:M Hp24(SB);a1:AO	D,D;T	a1;a2:V$8,G;a3:A	G,P;A(P)(Q*1),P;J	P,P;X	a4;I	P,$4;R	a2;E	4(G),P;A	P,P;A(P)(Q*1),F;T	a2;a4:J	F,F;R	a5;S	G,G;T	a9;a5:B	64(D),P;C	F,Q;j	P,Q;v	af;B	56(D),P;y$4,Q;B(Q)(P*1),O;B	8(Q)(P*1),F;B	Ty3(SB),P;j	O,P;R	ae
B	D,m+0(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
B(F),G;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	a7;A	D,K;B	G,D;A$18,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18739(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a6;B	F,D;S	G,G;T	a9;a6:B	32(F),H;E	4(D),N;E	28(D),P;l	H,P;C(P),P;B	64(F),Q;A(N)(H*1),K;j	Q,P;v	ad;B	56(F),H;y$4,P;B(P)(H*1),Q;B	8(P)(H*1),H;B	Ty3(SB),P;j	Q,P;R	ac;A	D,48a;A	N,52a;B(H),G;B	F,D;B	H,F;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),H
A	l3+20(FP),N
A	N,N;A	D,(H)(N*1);A	48a,N;V$32,N;l	H,N;C(N),N;B	64(G),P;A	52a,Q;A(Q)(H*1),K;j	P,N;v	ab;B	56(G),H;y$4,N;B(N)(H*1),D;B	8(N)(H*1),F;B	Ty3(SB),H;j	D,H;R	aa;B(F),H;B	G,D;k$-24;M	H;k$24
B	m+0(FP),G
I	40(G),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:B	32(G),F
A	l2+16(FP),K
A	K,K;A	D,(F)(K*1);B	G,D;A$1,G;a9:V$32,80(D);A	G,D
A D,r0+24(FP)
c
aa:B	H,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:B	Q,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);ad:M	Tbnd(SB);ae:B	O,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);af:M	Tbnd(SB);AO	D,D

TEXT ·Fn19127(SB),$112-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
A	80(D),F;A	96(D),W;A	F,Y;t	W,F;I	F,$65536;AI	a0;M Hp24(SB);T	a9;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,l3+20(FP)
A	Y,100a;B	32(D),F;E-16(Y),W;A	W,80(D);E-8(Y),W;A	W,96a;A$0,(F)(W*1);E-8(Y),K;E-12(Y),F;A	G,H;A	Q,O;A	F,G;A	P,Q;A	N,P;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;M ·gcasmFwdFn19115(SB);C 40a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;X	a5;B	32(F),H;A	96a,P;A(P)(H*1),Q;A	100a,G;E-4(G),O;A	Q,(H)(O*1);E-12(G),Q;B	64(F),O
A	l0+8(FP),W
C	W,W;A(Q)(H*1),N;j	O,W;v	a8;B	56(F),H;y$4,W;B(H)(W*1),D;B	8(H)(W*1),H;B	Ty0(SB),K;j	D,K;R	a7;B(H),P;V$-4,G;B	F,D
A	l3+20(FP),K
B	H,F;k$-48;M	P;k$48
B	m+0(FP),H
I	40(H),$0;R	a3;A	D,92a;J	D,D;X	a1;B	32(H),F;T	a2;a1:B	H,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$9128695,K;A$33,G;A$8700899,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$9,K;A$524301,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F;B	D,H;a2:A	96a,P;A(F)(P*1),K;B	H,D;A$9128695,G;A$34,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+32(FP)
c
a4:A	92a,D;T	a6;a5:S	D,D;a6:A	100a,G;A	G,80(F)
A D,r0+32(FP)
c
a7:B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn19274(SB),$48-12
L
B m+0(FP),D
AE	AL,(D);A$28164220,K;A$11857,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19032(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a0;S	D,D;T	a6;a0:B	32(F),G;B	·_consts+1072(SB),F;A(F)(G*1),F;J	F,F;R	a1;S	D,D;T	a6;a1:B	·_consts+1080(SB),F;A(F)(G*1),F;J	F,F;R	a2;S	D,D;T	a6;a2:A	F,F;A(F)(G*1),F;I	F,$1;R	a5;B	·_consts+1088(SB),K;A(K)(G*1),H;J	H,H;X	a3;A	H,D;T	a6;a3:I	F,$1;R	a4;A$27910808,(G)(K*1);A$27910808,D;T	a6;a4:S	D,D;T	a6;a5:S	D,D;a6:
A D,r0+8(FP)
c
a7:S	D,D
A D,r0+8(FP)
c

TEXT ·Fn19421(SB),$48-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;R	a0;S	G,G;T	ab;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A$9420218,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a1;B	32(F),G;A$24343680,D;T	aa;a1:B	F,D
A	l0+8(FP),K
A$9394632,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a2;B	32(F),G;A$24343688,D;T	aa;a2:B	F,D
A	l0+8(FP),K
A$9380767,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a3;B	32(F),G;A$24343696,D;T	aa;a3:B	F,D
A	l0+8(FP),K
A$9392597,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a4;B	32(F),G;A$24343704,D;T	aa;a4:B	F,D
A	l0+8(FP),K
A$9409957,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a5;B	32(F),G;A$24343712,D;T	aa;a5:B	F,D
A	l0+8(FP),K
A$9394448,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a6;B	32(F),G;A$24343720,D;T	aa;a6:B	F,D
A	l0+8(FP),K
A$9380461,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18072(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+16(FP)
c
a8:J	D,D;R	a9;S	G,G;T	ab;a9:B	32(F),G;A$24343728,D;aa:A	D,F;A(G)(F*1),G;ab:A	G,D
A D,r0+16(FP)
c

TEXT ·Fn19602(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn19601(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;R	a0;S	D,D;T	ac;a0:B	32(F),G;E	4(D),K;A(K)(G*1),H;J	H,H;R	a1;S	D,D;T	ac;a1:A	K,60a;A	H,N;A(N)(G*1),N;J	N,N;R	a2;V$4,H;A(G)(H*1),G;J	G,G;X	a3;S	D,D;T	ac;a2:I	N,$1;R	a3;V$4,H;A(G)(H*1),G;J	G,G;X	a3;A	G,D;T	ac;a3:B	F,D;B D,(g);M ·gcasmFwdFn19435(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;X	a5;a4:S	D,D
A D,r0+24(FP)
c
a5:B	32(G),G;J	D,D;X	a6;E	24(D),F;A$12035,(G)(F*1);J	D,D;a6:R	a7;S	D,D;T	ac;a7:
A	l1+12(FP),F
I	F,$1;R	a8;A$12036,F;T	a9;a8:I	F,$2;R	ab;A$12037,F;a9:E	16(D),K;A(K)(G*1),H;I	H,F;X	aa;A	D,H;A(H)(G*1),H;I	H,$2;Aj	aa;E	8(D),H;A$0,(G)(H*1);aa:A	F,(G)(K*1);ab:A	60a,F;A(F)(G*1),F;E	4(F),K;A	D,(G)(K*1);A	F,F;A$1,(G)(F*1);ac:
A D,r0+24(FP)
c

TEXT ·Fn19779(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
J	N,N;R	a0;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$9134697,K;A$51,G;A$9280771,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$34,K;A$107,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;S	D,D
A D,r0+24(FP)
c
a0:
A	N,l2+16(FP)
A$12,K;B D,(g);A K,8a;M ·gcasmFwdFn17054(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;J	D,D;R	a1;B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$9134697,K;A$55,G;A$9280771,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$34,K;A$524301,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;S	D,D
A D,r0+24(FP)
c
a1:A	D,60a;B	G,D
A	l2+16(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	60a,K
A	l2+16(FP),G
A	D,N
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17049(SB);C 24a,D
B	m+0(FP),G
I	40(G),$0;R	a2;J	D,D;R	a4;B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$9134697,K;A$59,G;A$9280771,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$34,K;A$524301,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn17052(SB)
B	m+0(FP),G
I	40(G),$0;X	a3;a2:S	D,D
A D,r0+24(FP)
c
a3:S	D,D
A D,r0+24(FP)
c
a4:A	60a,D
A D,r0+24(FP)
c

TEXT ·Fn19796(SB),$0-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
B	32(D),F;AD$15,P;AB	a6;I	H,G;AM	a0;A	G,D;A	K,P;T	a5;a0:A	K,D;A	G,Q;T	a2;a1:q	K;a2:A	K,O;U(O)(F*1),O;J	O,O;X	a4;AD$4,P;Au	R11B;U	R11B,W;I	O,$46;AW	R10B;U	R10B,O;J	W,O;R	a3;AP	G;I	H,G;AM	a1;t	H,Q;E(D)(Q*1),K;A	H,G;T	a8;a3:A	D,P;A	Q,D;T	a5;a4:A	D,P;A	Q,D;a5:I	H,G;X	a7;A	D,G;A	P,K;a6:I	H,G;X	a8;S	G,G;T	aa;a7:A	H,G;a8:J	G,G;R	ac;S	D,D;a9:J	D,D;AW	CL;U	CL,G;aa:A	G,D
A D,r0+32(FP)
c
ab:AP	G;q	K;q	N;ac:A	K,H;U(H)(F*1),H;A	N,P;U(P)(F*1),P;I	P,H;R	ad;I	G,$1;R	ab;S	D,D;T	a9;ad:t	P,H;A	H,D;T	a9

TEXT ·Fn19827(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),F;E-224(F),H;B	32(D),P;A	H,80(D);J	K,K;X	a1;E-196(F),H;A	G,(P)(H*1);E	8(N),Q;B(Q)(P*1),Q;E-212(F),O;B	Q,(P)(O*1);A	N,N;B(N)(P*1),N;E-220(F),Q;B	N,(P)(Q*1);A	K,N;A(N)(P*1),Q;J	Q,Q;AV	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,40a;A	H,60a;B	N,64a;E-220(F),G;A	G,44a;S	Q,Q;T	a3;a0:S	G,G;T	a2;a1:S	G,G;a2:A	F,80(D);A	G,D
A D,r0+24(FP)
c
a3:J	Q,Q;AI	a4;S	O,O;T	a6;a4:A(P)(N*1),O;I	O,Q;AZ	a5;S	O,O;T	a6;a5:E	4(K),O;A(P)(O*1),O;E(O)(Q*4),O;A	O,O;A(P)(O*1),O;a6:J	O,O;R	a7;A$-1,Y;T	aa;a7:A	O,56a;A	Q,52a;E	8(O),W;A(P)(W*1),W;s$256,W;E-216(F),Y;A(P)(Y*1),Y;s$256,Y;I	Y,W;X	a8;J	W,W;A$1,W;A$-1,Y;u	Y,W;T	a9;a8:A	W,48a;E	4(O),K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17056(SB);C 16a,D;A	D,W;As	D
B	m+0(FP),F
B	32(F),P;A	48a,H;J	H,H;u	D,W;B	F,D;A	44a,G;A	40a,F
A	l0+8(FP),K
A	60a,H;B	64a,N;A	52a,Q;A	56a,O;A$-1,Y;a9:J	W,W;R	aa;E	28(O),F;A(P)(F*1),K;A(P)(H*1),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19817(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ac;J	D,D;X	ab;B	32(F),P;B	F,D;A	44a,G;A	40a,F
A	l0+8(FP),K
A	60a,H;B	64a,N;A	52a,Q;A$-1,Y;aa:q	Q;A(P)(N*1),O;I	O,Q;AZ	a3;S	G,G;T	a2;ab:B	F,D;A	40a,F;A	56a,G;T	a2;ac:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn19856(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,40a;E-32(H),N;A	N,80(D);E	12(G),N;A	N,44a;A(N)(F*1),P;J	P,P;X	a0;E	4(G),Q;A(F)(Q*1),Q;J	Q,Q;X	a2;a0:
A	G,l1+12(FP)
A	G,K;S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19981(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;AI	a1;A	40a,K;S	G,G;T	a6;a1:B	32(F),H;A	44a,N;A(N)(H*1),P;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
B	H,F;A	40a,H;a2:E-12(H),N;A	P,(F)(N*1);E-24(H),N;B$34359738376,P;B	P,(F)(N*1);E-16(H),N;E-12(H),P;A	P,(F)(N*1);E	16(G),N;A(N)(F*1),N;E-8(H),P;A	N,(F)(P*1);E	4(K),N;A(N)(F*1),K;E-24(H),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18760(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:B	32(F),G;A	40a,K;E-4(K),H;A	D,(G)(H*1);J	D,D;R	a5;S	G,G;T	a6;a5:E-4(K),H;A	H,H;A(G)(H*1),H;A(H)(G*1),G;a6:A	K,80(F);A	G,D
A D,r0+16(FP)
c

TEXT ·Fn19920(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;X	a4
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;E	72(K),N;A(N)(H*1),P;J	P,P;X	a0;B	64(D),H;C	P,P;j	H,P;v	a6;B	56(D),H;y$4,P;B(H)(P*1),Q;B	8(H)(P*1),F;B	Ty3(SB),H;j	Q,H;R	a5;A	N,52a;B(F),G;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;A	52a,G;A$0,(H)(G*1)
A	l0+8(FP),K
a0:E	20(K),G;A(G)(H*1),F;J	F,F;X	a2;E	124(K),N;A(H)(N*1),N;J	N,N;R	a1;A	G,52a;A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn19936(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;A	52a,G
A	l0+8(FP),K
a1:A$0,(H)(G*1);a2:E	88(K),G;A	G,52a;A(G)(H*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19894(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G;A	52a,F;A$0,(G)(F*1)
A	l0+8(FP),F
V$84,F;A	F,52a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19522(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F;A	52a,H;A$0,(F)(H*1)
A	l0+8(FP),N
E	128(N),F;A$5,K;A	N,G;A	F,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18789(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F
A	l0+8(FP),H
E	128(H),P;B$0,(F)(P*1);V$152,H;A(H)(F*1),K;A$9118514,G;A$2944,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a3
A	l0+8(FP),K
A$9118514,G;A$2945,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:
c
a4:
c
a5:B	Q,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);AO	D,D

TEXT ·Fn20412(SB),$0-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),D;E	16(G),F;A(D)(F*1),F;E	192(K),H;A	F,(D)(H*1);E	20(G),F;A(D)(F*1),F;E	196(K),H;A	F,(D)(H*1);E	24(G),F;A(D)(F*1),F;E	200(K),H;A	F,(D)(H*1);E	28(G),F;A(D)(F*1),F;A	K,H;B$0,(D)(H*1);E	204(K),H;A	F,(D)(H*1);E	8(K),F;B$0,(D)(F*1);E	16(K),F;A$0,(D)(F*1);A	G,F;A(D)(F*1),F;E	20(K),H;s$268435455,F;A	F,(D)(H*1);E	4(G),F;A(F)(D*1),F;E	24(K),H;s$268435452,F;A	F,(D)(H*1);E	8(G),F;A(F)(D*1),F;E	28(K),H;s$268435452,F;A	F,(D)(H*1);V$12,G;A(G)(D*1),G;E	224(K),F;A$0,(D)(F*1);E	32(K),F;s$268435452,G;A	G,(D)(F*1)
c

TEXT ·Fn2062(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	G,G;A$1,(F)(G*1);E-8(K),G;A	G,G;A	80(D),K;A	K,48a;V$-16,K;A	K,68a;A(F)(G*1),G;B	G,72a;A	K,80(D);B D,(g);M ·gcasmFwdFn11440(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a0;A	D,60a;B	32(G),F;B	72a,P;A(P)(F*1),P;V$12,P;A(P)(F*1),F;A	D,K;A$501,N;S	H,H;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn13253(SB)
B	m+0(FP),D
I	40(D),$0;R	a0;B	32(D),F;B	72a,H;A(H)(F*1),H;E	8(H),N;A(N)(F*1),N;J	N,N;X	a1;A	N,56a;A	H,H;A(H)(F*1),H;A	H,52a;A	H,G;T	a3;a0:S	D,D
A D,r0+16(FP)
c
a1:A	48a,G;A	G,80(D);A	60a,D
A D,r0+16(FP)
c
a2:A	P,N;a3:E	8(H),P;A	P,P;U(F)(P*1),P;J	P,P;X	a4;A	H,64a;E	16(H),G;A	H,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn2003(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a0;B	32(F),H;A	48a,N;V$-8,N;A$776,(H)(N*1);A	68a,G;A	G,N;A	D,(H)(N*1);B	F,D;A	60a,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13301(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a0;B	32(D),F;A	52a,G;A	64a,H;A	56a,N;a4:V$32,H;A	N,P;AC$5,N;V	G,N;I	H,N;AM	a2;T	a1

TEXT ·Fn20713(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	56(K),F;B$5167115440072839076,H;B	H,(G)(F*1);E	48(K),F;B$-2662702644619276377,H;B	H,(G)(F*1);E	40(K),F;B$-8163818279084223215,H;B	H,(G)(F*1);E	32(K),F;B$7436329637833083697,H;B	H,(G)(F*1);E	24(K),F;B$1526699215303891257,H;B	H,(G)(F*1);E	16(K),F;B$-7973340178411365097,H;B	H,(G)(F*1);E	8(K),F;B$7105036623409894663,H;B	H,(G)(F*1);A	K,F;B$-3766243637369397544,H;B	H,(G)(F*1);E	64(K),F;B$0,(G)(F*1);E	72(K),F;B$0,(G)(F*1);E	208(K),F;B$206158430208,K;B	K,(G)(F*1);A$1,D
A D,r0+16(FP)
c

TEXT ·Fn20714(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	56(K),F;B$6620516959819538809,H;B	H,(G)(F*1);E	48(K),F;B$2270897969802886507,H;B	H,(G)(F*1);E	40(K),F;B$-7276294671716946913,H;B	H,(G)(F*1);E	32(K),F;B$5840696475078001361,H;B	H,(G)(F*1);E	24(K),F;B$-6534734903238641935,H;B	H,(G)(F*1);E	16(K),F;B$4354685564936845355,H;B	H,(G)(F*1);E	8(K),F;B$-4942790177534073029,H;B	H,(G)(F*1);A	K,F;B$7640891576956012808,H;B	H,(G)(F*1);E	64(K),F;B$0,(G)(F*1);E	72(K),F;B$0,(G)(F*1);E	208(K),F;B$274877906944,K;B	K,(G)(F*1);A$1,D
A D,r0+16(FP)
c

TEXT ·Fn20769(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),G;E	56(K),F;B$1230299281376055969,H;B	H,(G)(F*1);E	48(K),F;B$4583966954114332360,H;B	H,(G)(F*1);E	40(K),F;B$8638871050018654530,H;B	H,(G)(F*1);E	32(K),F;B$1111592415079452072,H;B	H,(G)(F*1);E	24(K),F;B$7466358040605728719,H;B	H,(G)(F*1);E	16(K),F;B$2160240930085379202,H;B	H,(G)(F*1);E	8(K),F;B$8350123849800275158,H;B	H,(G)(F*1);A	K,F;B$-8341449602262348382,H;B	H,(G)(F*1);E	64(K),F;B$0,(G)(F*1);E	72(K),F;B$0,(G)(F*1);E	208(K),F;B$120259084288,K;B	K,(G)(F*1);A$1,D
A D,r0+16(FP)
c

TEXT ·Fn20775(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),G;E	56(K),F;B$1060366662362279074,H;B	H,(G)(F*1);E	48(K),F;B$3098927326965381290,H;B	H,(G)(F*1);E	40(K),F;B$-4729309413028513390,H;B	H,(G)(F*1);E	32(K),F;B$-7626776825740460061,H;B	H,(G)(F*1);E	24(K),F;B$-7622211418569250115,H;B	H,(G)(F*1);E	16(K),F;B$2563595384472711505,H;B	H,(G)(F*1);E	8(K),F;B$-6965556091613846334,H;B	H,(G)(F*1);A	K,F;B$2463787394917988140,H;B	H,(G)(F*1);E	64(K),F;B$0,(G)(F*1);E	72(K),F;B$0,(G)(F*1);E	208(K),F;B$137438953472,K;B	K,(G)(F*1);A$1,D
A D,r0+16(FP)
c

TEXT ·Fn20790(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
A	80(D),H;A	96(D),P;A	H,Q;t	P,H;I	H,$65536;AI	a0;M Hp24(SB);T	a9;a0:
B	D,m+0(FP)
B	32(D),H;E-32(Q),P;A	P,80(D);E	372(K),P;A(P)(H*1),Q;I	Q,$-1;X	a4;E	396(K),O;A(O)(H*1),W;s$-2,W;I	W,$2;R	a1;S	G,G;T	a3;a1:J	Q,Q;R	a2;A$1,G;T	a3;a2:E	388(K),W;l	W,H;C(H),H;B	64(D),W;j	W,H;v	a8;B	56(D),W;y$4,H;B(W)(H*1),Y;B	8(W)(H*1),F;B	Ty0(SB),H;j	Y,H;R	a7
A	N,l2+16(FP)
A	P,52a;A	O,48a;B(F),H;A	Q,N;k$-24;M	H;k$24
B	m+0(FP),H
I	40(H),$0;R	a6;B	32(H),G;A	48a,F;A$2,(G)(F*1)
A	l2+16(FP),N
A	52a,P;A	D,F;B	H,D;B	G,H;A	F,G;a3:A(H)(P*1),F;A	N,K;A	F,(H)(K*1);T	a5;a4:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A$9120309,K;A$128,G;A$8803061,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A$57,K;A$166,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,D;S	G,G;a5:V$32,80(D);A	G,D
A D,r0+24(FP)
c
a6:S	D,D
A D,r0+24(FP)
c
a7:B	Y,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn2099(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,56a;E-16(N),H;A	H,80(D);E-8(N),P;A	P,60a;B$0,(F)(P*1);E	28(K),P;A(P)(F*1),K;A	H,P;E-8(N),Q;A	Q,(F)(P*1);A$8805266,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a0;I	D,$-1;X	a2;B	32(F),H
A	l0+8(FP),N
V$16,N;A(N)(H*1),N;V$-8,N;A	N,N;A(N)(H*1),K;A	60a,N;B(H)(N*1),G;B	F,D;B D,(g);A K,8a;B G,16a;M ·gcasmFwdFn1926(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a1;a0:
c
a1:J	D,D;X	a2;B	32(F),G;A	D,K;A(K)(G*1),K;E	4(D),H;A(H)(G*1),H;V$8,D;A(D)(G*1),D
A	l1+12(FP),N
E	8(N),P;A	D,(G)(P*1);E	4(N),P;A	H,(G)(P*1);A	N,H;A	K,(G)(H*1);J$65280,D;X	a2;A	K,D;q(G)(D*1);a2:A	56a,D;A	D,80(F)
c

TEXT ·Fn21017(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	80(D),H;A	H,60a;E-16(H),N;A	N,80(D);V$-4,H;A	H,76a;A$0,(F)(H*1);B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17069(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a8;J	D,D;R	a0;S	G,G;T	a7;a0:A	D,68a;B	32(F),G;A	60a,H;I	H,$4;X	a1;E-4(H),N;E	4(D),P;A(P)(G*1),P;A	N,N;A	P,(G)(N*1);a1:A	76a,H;A(H)(G*1),H;A(H)(G*1),K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn19065(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F
A	l2+16(FP),N
E	260(N),H;A(H)(F*1),P;V$12,P;A(P)(F*1),P;I	P,D;X	a4;A	H,72a;A	76a,H;A(H)(F*1),H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19065(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a8;I	D,$408;X	a2;A	68a,D;B	G,F;S	G,G;T	a7;a2:B	32(G),F;A	72a,H;A(H)(F*1),H;V$12,H;A(H)(F*1),H;I	H,$1172;X	a3;A	68a,D;B	G,F;S	G,G;T	a7;a3:
A	l2+16(FP),N
a4:A	N,H;A(F)(H*1),H;J	H,H;R	a5;S	F,F;T	a6;a5:V$4,H;A(H)(F*1),F;a6:V$4,N;B	G,D;A	68a,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17724(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a8;A	D,G;A	68a,D;a7:A	G,64a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn17071(SB)
B	m+0(FP),G
I	40(G),$0;X	a9;a8:S	D,D
A D,r0+24(FP)
c
a9:A	60a,F;A	F,80(G);A	64a,D
A D,r0+24(FP)
c

TEXT ·Fn21021(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	80(D),H;A	H,60a;E-16(H),N;A	N,80(D);V$-4,H;A	H,76a;A$0,(F)(H*1);B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17069(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a8;J	D,D;R	a0;S	G,G;T	a7;a0:A	D,68a;B	32(F),G;A	60a,H;I	H,$4;X	a1;E-4(H),N;E	4(D),P;A(P)(G*1),P;A	N,N;A	P,(G)(N*1);a1:A	76a,H;A(H)(G*1),H;A(H)(G*1),K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn19065(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F
A	l2+16(FP),N
E	260(N),H;A(H)(F*1),P;V$12,P;A(P)(F*1),P;I	P,D;X	a4;A	H,72a;A	76a,H;A(H)(F*1),H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn19065(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a8;I	D,$408;X	a2;A	68a,D;B	G,F;S	G,G;T	a7;a2:B	32(G),F;A	72a,H;A(H)(F*1),H;V$12,H;A(H)(F*1),H;I	H,$1172;X	a3;A	68a,D;B	G,F;S	G,G;T	a7;a3:
A	l2+16(FP),N
a4:A	N,H;A(F)(H*1),H;J	H,H;R	a5;S	F,F;T	a6;a5:V$4,H;A(H)(F*1),F;a6:V$4,N;B	G,D;A	68a,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18350(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a8;A	D,G;A	68a,D;a7:A	G,64a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn17071(SB)
B	m+0(FP),G
I	40(G),$0;X	a9;a8:S	D,D
A D,r0+24(FP)
c
a9:A	60a,F;A	F,80(G);A	64a,D
A D,r0+24(FP)
c

TEXT ·Fn21125(SB),$104-44
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
C l6+32(FP),O
A	80(D),H;A	96(D),W;A	H,Y;t	W,Y;I	Y,$65536;AI	a0;M Hp24(SB);T	ac;a0:B	32(D),W;E-16(H),Y;A	Y,80(D);E-4(H),Y;A$0,(W)(Y*1);E-8(H),d;A$-1,(W)(d*1);E	8(O),Z;A(W)(Z*1),Z;J	Z,Z;R	a1;S	G,G;T	a9;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,72a;J	P,P;X	a3;E	4(O),Z;B	64(D),F;C	P,P;A(Z)(W*1),W;j	F,P;v	ab;B	56(D),Z;y$4,P;B(Z)(P*1),F;B	8(Z)(P*1),Z;A	Q,P;B	Ty8(SB),Q;j	F,Q;R	aa
A	G,l1+12(FP)
A	N,l2+16(FP)
A	P,92a
A	O,l6+32(FP)
A	Y,88a;A	d,84a;B(Z),Q;E-4(H),O;E-8(H),P;A	G,K;A	N,G;A	W,N;A	O,H;B	Z,F;k$-40;M	Q;k$40
B	m+0(FP),Q
I	40(Q),$0;R	a7;J	D,D;R	a2;B	Q,D;A	72a,H;S	G,G;T	a9;a2:B	32(Q),F;A	88a,O;A(O)(F*1),O;A	84a,W;A(W)(F*1),F;B	Q,D
A	l1+12(FP),G
A	l2+16(FP),N
A	92a,Q;A	F,P;A	O,F
A	l6+32(FP),O
T	a4;a3:S	F,F;A$-1,P;a4:A	G,K;A	N,G;A	F,N;A	P,H;A	Q,P;A	O,Q;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn21386(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a5;S	G,G;T	a6;a5:A	D,80a
A	l0+8(FP),K
A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19958(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;A	D,G;A	80a,D;a6:A	G,76a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn19131(SB)
B	m+0(FP),G
I	40(G),$0;X	a8;a7:S	D,D
A D,r0+40(FP)
c
a8:B	G,D;A	72a,H;A	76a,G;a9:A	H,80(D);A	G,D
A D,r0+40(FP)
c
aa:B	F,D;B	Q,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:T	ac

TEXT ·Fn21127(SB),$104-44
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
C l6+32(FP),O
A	80(D),H;A	96(D),W;A	H,Y;t	W,Y;I	Y,$65536;AI	a0;M Hp24(SB);T	ac;a0:B	32(D),W;E-16(H),Y;A	Y,80(D);E-4(H),Y;A$0,(W)(Y*1);E-8(H),d;A$-1,(W)(d*1);E	8(O),Z;A(W)(Z*1),Z;J	Z,Z;R	a1;S	G,G;T	a9;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,72a;J	P,P;X	a3;E	4(O),Z;B	64(D),F;C	P,P;A(Z)(W*1),W;j	F,P;v	ab;B	56(D),Z;y$4,P;B(Z)(P*1),F;B	8(Z)(P*1),Z;A	Q,P;B	Ty8(SB),Q;j	F,Q;R	aa
A	G,l1+12(FP)
A	N,l2+16(FP)
A	P,92a
A	O,l6+32(FP)
A	Y,88a;A	d,84a;B(Z),Q;E-4(H),O;E-8(H),P;A	G,K;A	N,G;A	W,N;A	O,H;B	Z,F;k$-40;M	Q;k$40
B	m+0(FP),Q
I	40(Q),$0;R	a7;J	D,D;R	a2;B	Q,D;A	72a,H;S	G,G;T	a9;a2:B	32(Q),F;A	88a,O;A(O)(F*1),O;A	84a,W;A(W)(F*1),F;B	Q,D
A	l1+12(FP),G
A	l2+16(FP),N
A	92a,Q;A	F,P;A	O,F
A	l6+32(FP),O
T	a4;a3:S	F,F;A$-1,P;a4:A	G,K;A	N,G;A	F,N;A	P,H;A	Q,P;A	O,Q;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn21386(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a5;S	G,G;T	a6;a5:A	D,80a
A	l0+8(FP),K
A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn19132(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;A	D,G;A	80a,D;a6:A	G,76a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn19131(SB)
B	m+0(FP),G
I	40(G),$0;X	a8;a7:S	D,D
A D,r0+40(FP)
c
a8:B	G,D;A	72a,H;A	76a,G;a9:A	H,80(D);A	G,D
A D,r0+40(FP)
c
aa:B	F,D;B	Q,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:T	ac

TEXT ·Fn2119(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,56a;E-16(N),H;A	H,80(D);E-8(N),P;A	P,60a;B$0,(F)(P*1);E	28(K),P;A(P)(F*1),K;A	H,P;E-8(N),Q;A	Q,(F)(P*1);A$8805266,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a0;I	D,$-1;X	a2;B	32(F),H
A	l0+8(FP),N
V$16,N;A(N)(H*1),N;V$-8,N;A	N,N;A(N)(H*1),K;A	60a,N;B(H)(N*1),G;B	F,D;B D,(g);A K,8a;B G,16a;M ·gcasmFwdFn1965(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a1;a0:
c
a1:J	D,D;X	a2;B	32(F),G;A	D,K;A(K)(G*1),K;E	4(D),H;A(H)(G*1),H;V$8,D;A(D)(G*1),D
A	l1+12(FP),N
E	8(N),P;A	D,(G)(P*1);E	4(N),P;A	H,(G)(P*1);A	N,H;A	K,(G)(H*1);J$65280,D;X	a2;A	K,D;q(G)(D*1);a2:A	56a,D;A	D,80(F)
c

TEXT ·Fn2143(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,68a;E-16(N),H;A	H,80(D);E-4(N),P;A	P,76a;A$0,(F)(P*1);E-8(N),P;A	P,72a;A$0,(F)(P*1);E	28(K),P;A(P)(F*1),K;A	H,P;E-4(N),Q;A	Q,(F)(P*1);E-12(N),P;E-8(N),Q;A	Q,(F)(P*1);A$8391203,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;I	D,$-1;X	a2;B	32(F),H;A	76a,P;A(P)(H*1),P;V$8,P;U(H)(P*1),P;I	P,$1;R	a0
A	l0+8(FP),G
V$16,G;A	G,76a;A(G)(H*1),G;V$-8,G;A	G,G;A(G)(H*1),K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn1973(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),F;A	76a,H;A(H)(F*1),H;V$-8,H;A	H,H;A(H)(F*1),K;A	72a,H;A(H)(F*1),N;A$1,G;B D,(g);A K,8a;B G,16a;A N,24a;M ·gcasmFwdFn1962(SB)
B	m+0(FP),F
I	40(F),$0;R	a1;T	a2;a0:B	·_consts+136(SB),P;A(P)(H*1),K;B	F,D;A$9029339,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn1920(SB)
B	m+0(FP),F
I	40(F),$0;X	a2;a1:
c
a2:A	68a,D;A	D,80(F)
c

TEXT ·Fn2158(SB),$56-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(H)(F*1),H;J	H,H;R	a1;E	16(K),H;A(H)(F*1),H;V$-8,H;A	H,H;A(F)(H*1),H;A(H)(F*1),H;E	12(H),P;A(P)(F*1),P;J	P,P;X	a0;A	H,P;V$8,H;A(H)(F*1),H;AC$5,H;V(F)(P*1),H;T	a8;a0:S	K,K;T	a3;a1:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a2
c
a2:
c
a3:
A	G,l1+12(FP)
J	K,K;R	a4;B	·_consts+144(SB),H;A(H)(F*1),K;A$8891695,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn1920(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),D;S	G,G;T	a5;a4:E	16(K),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn2003(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),G;B	G,F;A	D,G;B	F,D;a5:J	G,G;X	a6
A	l1+12(FP),F
E	8(F),K;A$776,(D)(K*1);A	F,F;A	G,(D)(F*1)
c
a6:
A	l1+12(FP),G
V$8,G;A$1,(D)(G*1)
c
a7:A	P,H;a8:E-32(H),P;V$-24,H;A	H,H;U(F)(H*1),H;J	H,H;X	a7;A	P,K;T	a3

TEXT ·Fn21621(SB),$80-12
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;X	a0
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),G;A	K,F;B	F,64a;V$4,K;A(F)(G*1),G;A	G,48a;B D,(g);A K,8a;M ·gcasmFwdFn20064(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),F
A	l0+8(FP),P
E	12(P),Q;A	Q,60a;A(Q)(F*1),K;V$16,P;A(P)(F*1),G;A$9130689,N;A$134,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),F
A	l0+8(FP),P
E	28(P),Q;A	Q,56a;A(Q)(F*1),K;V$32,P;A(P)(F*1),G;A$9130689,N;A$135,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),F
A	l0+8(FP),P
E	20(P),Q;A	Q,52a;A(Q)(F*1),K;V$24,P;A(P)(F*1),G;A$9130689,N;A$136,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),F
A	l0+8(FP),K
E	44(K),H;A$0,(F)(H*1);E	36(K),H;B$0,(F)(H*1);A	56a,H;B$0,(F)(H*1);A	52a,H;B$0,(F)(H*1);A	60a,H;B$0,(F)(H*1);E	4(K),H;B$0,(F)(H*1);B	64a,H;A	48a,P;A	P,(F)(H*1);A$9130689,G;A$124,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;R	a1;a0:
c
a1:
c

TEXT ·Fn21663(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
A	80(D),F;A	F,76a;E-16(F),P;A	P,80(D);J	G,G;Aj	ab;I	G,$30;v	a0;S	G,G;T	af;a0:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
B D,(g);A K,8a;M ·gcasmFwdFn18869(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	ac;J	D,D;R	a1;B	G,D;A	76a,F;S	G,G;T	af;a1:B	G,D
A	l0+8(FP),K
A	l2+16(FP),G
A	l3+20(FP),N
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18872(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	ac;J	D,D;R	a2;B	F,D;A	76a,F;S	G,G;T	af;a2:A	76a,G;I	G,$4;R	a3
A	l0+8(FP),K
T	a4;a3:B	32(F),H;E-4(G),N
A	l0+8(FP),K
E	12(K),P;A(P)(H*1),P;A	N,N;A	P,(H)(N*1);I	G,$4;a4:R	a5;B	F,D;A	G,F;S	G,G;T	af;a5:B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn18860(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	ac;J	D,D;R	a6;B	G,D;A	76a,F;S	G,G;T	af;a6:B	32(G),F;A	76a,H;I	H,$8;R	a7
A	l0+8(FP),K
T	a8;a7:E-8(H),P
A	l0+8(FP),K
E	12(K),Q;A(Q)(F*1),Q;A	P,P;A	Q,(F)(P*1);I	H,$8;a8:X	aa;E-4(H),P;A(P)(F*1),P;E-8(H),Q;A(F)(Q*1),F;I	F,P;R	a9;B	G,D;A	H,F;A$1,G;T	af;a9:
A	l1+12(FP),F
AG$160,F;A	F,F;B	G,D;B	F,G;A$1,N;B D,(g);A K,8a;B G,16a;A N,24a;M ·gcasmFwdFn18870(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	ac;J	D,D;AS	CL;U	CL,G;B	F,D;A	76a,F;T	af;aa:B	G,D;A	H,F;S	G,G;T	af;ab:A	N,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18872(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	ad;ac:S	D,D
A D,r0+24(FP)
c
ad:J	D,D;R	ae;B	F,D;A	76a,F;S	G,G;T	af;ae:B	F,D;A	76a,F;A$1,G;af:A	F,80(D);A	G,D
A D,r0+24(FP)
c

TEXT ·Fn21682(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	16(K),H;E	12(K),N;A(N)(F*1),N;A(H)(F*1),H;J	N,N;X	a6;J	H,H;X	a5;A	H,80a;E	8(K),G;A(G)(F*1),G;V$8,G;E	44(K),H;A(H)(F*1),K;A(G)(F*1),G;A	G,76a;B D,(g);A K,8a;M ·gcasmFwdFn17281(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;A	D,84a;B	G,D;B D,(g);M ·gcasmFwdFn17308(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a7;A	76a,H;J	H,H;R	a0;S	F,F;T	a4;a0:J	D,D;R	a1;S	F,F;T	a4;a1:A	84a,P;J	P,P;R	a2;S	F,F;T	a4;a2:A	D,88a;S	K,K;A	80a,N;A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn17297(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a3;A	88a,D;B	F,G;S	F,F;T	a4;a3:B	32(F),G;A	88a,K;E	4(K),H;A(H)(G*1),G;J	G,G;AS	CL;U	CL,G;A	K,D;A	G,F
B	m+0(FP),G
a4:A	F,92a;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn17307(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A	84a,K;B D,(g);A K,8a;M ·gcasmFwdFn17285(SB)
B	m+0(FP),G
I	40(G),$0;R	a7;A	92a,D
A D,r0+16(FP)
c
a5:S$1,G;A	G,D
A D,r0+16(FP)
c
a6:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A$9126502,K;A$78,G;A$8810120,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A$57,K;A$220,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+16(FP)
c
a8:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn21714(SB),$64-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
B	32(D),F;A	K,Q;A(F)(Q*1),Q;E	40(Q),O;A(O)(F*1),O;J	O,O;X	a4;J	G,G;R	a1;J	N,N;X	a0;A	N,G;A$32,(F)(G*1);A$1,D
A D,r0+32(FP)
c
a0:S	D,D
A D,r0+32(FP)
c
a1:J	N,N;X	a3;A	N,O;A(F)(O*1),W;I	W,$31;v	a2;A$32,(F)(O*1);T	a3;a2:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$9126436,K;A$276,G;A$8893341,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$57,K;A$106,G;A$8795320,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;S	D,D
A D,r0+32(FP)
c
a3:A	G,K;A	H,G;A	P,N;A	Q,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn20925(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5
A D,r0+32(FP)
c
a4:B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$9126436,K;A$261,G;A$8893341,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$57,K;A$128,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;X	a6;a5:S	D,D
A D,r0+32(FP)
c
a6:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn22084(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);A	H,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn22085(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a5;J	D,D;R	a0;S	D,D;T	a6;a0:B	32(F),P
A	l1+12(FP),Q
J	Q,Q;X	a4
A	l0+8(FP),O
E	16(O),W;A	W,60a;A(W)(P*1),K;J	K,K;X	a1;E	20(O),Q;A(Q)(P*1),G;B	F,D;A$9119998,N;A$183,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18831(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;B	D,F;a1:
A	l2+16(FP),K
I	K,$1;A$1,H;A	K,P;CMOVLLS	H,P;B	F,D;A	P,K;A$9119998,G;A$185,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18826(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),P;A	60a,Q;A	D,(P)(Q*1);J	D,D;R	a2;S	D,D;T	a6;a2:
A	l2+16(FP),N
J	N,N;X	a3;B	P,64a;A	D,K
A	l1+12(FP),G
B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),F
A	l2+16(FP),N
B	64a,P;a3:
A	l0+8(FP),Q
E	20(Q),O;A	N,(P)(O*1);E	4(Q),O;A(O)(P*1),K;V$8,Q;A	Q,Q;A(Q)(P*1),H;B	F,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18689(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5
A D,r0+24(FP)
c
a4:
A	l0+8(FP),Q
V$4,Q;A(Q)(P*1),K;B	F,D;S	G,G;A	G,N;A	G,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18689(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a6;a5:S	D,D
A D,r0+24(FP)
c
a6:
A D,r0+24(FP)
c

TEXT ·Fn22137(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;B	32(D),N;I	H,$65536;AI	a0;M Hp24(SB);T	ac;a0:E-32(P),H;A	H,80(D);J	K,K;R	a1;A$1,G;T	a9;a1:A	K,H;A(N)(H*1),P;J	P,P;X	a2;A$1,G;T	a9;a2:
B	D,m+0(FP)
B	H,56a;E	28(K),P;A(P)(N*1),P;J	P,P;X	a3;E	24(K),Q;B	64(D),O;C	P,P;A(Q)(N*1),K;j	O,P;v	ab;B	56(D),N;y$4,P;B(N)(P*1),Q;B	8(N)(P*1),F;B	Ty3(SB),N;j	Q,N;R	aa;B(F),G;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	a7;J	D,D;X	a5;B	G,D;a3:B D,(g);M ·gcasmFwdFn19029(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;B	56a,K;A	D,(F)(K*1);J	D,D;X	a4;B	G,D;A$1,G;T	a9;a4:A$770,D;A$180,F;T	a6;a5:A$765,D;A$182,F;a6:A	F,48a;A	D,52a;B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A$9130260,K;A	52a,G;A$8854548,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A$57,K;A	48a,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+16(FP)
c
a8:B	F,D;S	G,G;a9:V$32,80(D);A	G,D
A D,r0+16(FP)
c
aa:B	Q,D;B	N,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:T	ac

TEXT ·Fn22209(SB),$72-44
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
C l6+32(FP),O
C l7+36(FP),W
AE	AL,(D);A	N,K;A$1,G;A	H,N;A	P,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn19292(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;R	a0;B	F,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$9132964,K;A$187,G;A$9072169,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$57,K;A$524324,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;S	D,D
A D,r0+40(FP)
c
a0:A	D,60a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn22225(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;J	D,D;X	a1;B	G,D;A	60a,K
A	l6+32(FP),G
A	l7+36(FP),N
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn19301(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;R	a2;B	F,G;a1:B	G,D;B D,(g);M ·gcasmFwdFn17928(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$9132964,K;A$199,G;A$9072169,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn17929(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$57,K;A$186,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn17930(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn19293(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;S	D,D
A D,r0+40(FP)
c
a2:B	32(F),G;A	60a,K;E	4(K),H;E	28(K),N;A	K,P
A	l1+12(FP),Q
A	Q,Q;A(H)(G*1),H;A	H,56a;A$0,(G)(N*1);A(G)(P*1),H;A$0,(G)(P*1);A	H,(G)(Q*1);B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn19293(SB)
B	m+0(FP),G
I	40(G),$0;X	a4;a3:S	D,D
A D,r0+40(FP)
c
a4:A	56a,D
A D,r0+40(FP)
c

TEXT ·Fn2237(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;E-32(H),P;A	P,80(D);E	28(K),Q;A(Q)(F*1),Q;E	24(K),O;U(F)(O*1),O;B	·_consts+152(SB),W;A(W)(F*1),W;E-28(H),Y;A	W,(F)(Y*1);A	P,W;E-12(H),Y;A	Y,(F)(W*1);E-24(H),W;E-8(H),Y;A	Y,(F)(W*1);E	16(K),F;I	O,$8;A$0,G;Af	F,G;A	Q,K;A$8805101,N;A	P,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;I	D,$-1;R	a0;A	60a,P;T	a4;a0:B	32(F),H;A	60a,P;E-12(P),Q;A(H)(Q*1),Q;A(Q)(H*1),Q;V$-8,Q;A	Q,Q;A(Q)(H*1),Q;J	Q,Q;X	a1;E-8(P),D;A(D)(H*1),D;E	40(Q),G;A	D,(H)(G*1)
A	l1+12(FP),D
V$8,D;A$3,(H)(D*1);T	a4;a1:B	F,D;S	K,K;A$8521324,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;X	a3;a2:
c
a3:A	60a,P;a4:A	P,80(F)
c

TEXT ·Fn22452(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;X	a2
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),G;E	24(K),F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn17985(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G
A	l0+8(FP),F
V$20,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn17981(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G
A	l0+8(FP),F
V$88,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn17981(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F
A	l0+8(FP),H
V$156,H;A(H)(F*1),K;A$9129927,G;A$1355,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F
A	l0+8(FP),H
V$4,H;A(H)(F*1),K;A$9129927,G;A$1356,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F
A	l0+8(FP),H
E	164(H),P;A	P,52a;A(P)(F*1),Q;J	Q,Q;R	a0;S	F,F;T	a1;a0:A	Q,48a;E	8(H),G;A(G)(F*1),G;V$16,G;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn17304(SB);C 16a,D;V$7,D;A$8,K;A D,(g);A K,4a;M Hp139(SB);C 8a,D;A	48a,K;A	D,G
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn18832(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F;A	52a,H;A(H)(F*1),F;a1:A	F,K;A$9129927,G;A$639,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G;A	52a,F;A$0,(G)(F*1)
A	l0+8(FP),F
V$8,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn19369(SB)
B	m+0(FP),D
I	40(D),$0;R	a3
A	l0+8(FP),K
A$168,G;A$9129927,N;A$1360,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn18831(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;a2:
c
a3:
c

TEXT ·Fn22593(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;E	8(K),H;A(H)(F*1),P;J	P,P;X	a5;I	P,$1;R	a7;A	H,52a;E	12(K),P;A(P)(F*1),P;J	P,P;X	a3;I	K,$-12;X	a2;E	12(K),P;A	P,P;A(P)(F*1),Q;J	Q,Q;X	a2;B	P,56a;A	Q,G;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn37725(SB);C 16a,D;A	D,48a
B	m+0(FP),D
B	32(D),G;B	56a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	48a,F;I	F,$-1;R	a0
A	l0+8(FP),K
A	52a,H;B	G,F;T	a3;a0:J	F,F;R	a1
A	l0+8(FP),K
A	52a,H;B	G,F;T	a3;a1:
A	l0+8(FP),K
A	52a,H;B	G,F;a2:B	·_consts+280(SB),P;A$28,(F)(P*1);a3:E	4(K),H;A(H)(F*1),K;A$9131400,G;A$118,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;B	32(D),F;A	52a,H;A(H)(F*1),H;I	H,$1;X	a4
A	l0+8(FP),G
V$16,G;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn17890(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;B	32(D),F
A	l0+8(FP),H
V$24,H;A(H)(F*1),K;A$9131400,G;A$121,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;B	32(D),F
A	l0+8(FP),H
V$20,H;A(H)(F*1),K;A$9131400,G;A$122,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;a4:
A	l0+8(FP),K
A$9131400,G;A$124,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn18829(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;A$1,D
A D,r0+16(FP)
c
a5:E	12(K),G;A	G,52a;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn17198(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a6;B	32(D),G;A	52a,F;A$0,(G)(F*1)
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn22592(SB)
B	m+0(FP),G
I	40(G),$0;X	a7;a6:S	D,D
A D,r0+16(FP)
c
a7:A$1,D
A D,r0+16(FP)
c

TEXT ·Fn22673(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;E	128(K),P;I	H,$1073741824;AM	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	P,80a;T	a3;a0:J	H,H;X	a1;E	80(K),W;U(F)(W*1),O;E	32(K),Q;AK$1,O;s$1,O;A	N,K;A$8,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;M ·gcasmFwdFn22665(SB);a1:A$1,D
A D,r0+24(FP)
c
a2:
A	l0+8(FP),K
A	80a,P;A	Z,H;A	W,G;A	Y,N;a3:A	H,84a;A	G,92a;A	N,88a;E	80(K),W;U(F)(W*1),O;E	32(K),Q;AK$1,O;s$1,O;A	N,K;A$8,N;A$1073741824,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;M ·gcasmFwdFn22665(SB)
B	m+0(FP),D
B	32(D),F;A	92a,W;V$1073741824,W;A	88a,Y;V$1073741824,Y;A	84a,d;E-1073741824(d),Z;I	d,$1073741824;Aj	a2
A	l0+8(FP),K
A	80a,P;A	Z,H;A	W,G;A	Y,N;T	a0

TEXT ·Fn22719(SB),$144-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;E	68(K),P;A(P)(F*1),P;I	H,P;AM	a0
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	P,80a;E	128(K),Q;A	Q,20a;S	O,O;T	a2;a0:A$1,D
A D,r0+24(FP)
c
a1:B	P,D;A	H,G;A	O,H;A	80a,P;A	20a,Q;A	N,O
A	l2+16(FP),N
a2:A	O,0a;E	80(K),W;U(F)(W*1),W;A	80(D),Y;A	Y,52a;E-16(Y),d;A	d,80(D);E(O)(N*1),d;A	d,d;B(d)(F*1),d;E-8(Y),Z;A	Z,92a;B	d,(F)(Z*1);AD$1,W;AB	a3;E-8(Y),W;E-4(Y),d;A(F)(d*1),N;A	N,64a;A	W,W;A(F)(W*1),H;A	H,60a;AK$16,N;AK$16,H;B	D,104a;A	64a,D;A	D,4a;A	G,84a;A$5,G;A	G,72a;A	60a,G;A	G,76a;B	F,96a;A$3,F;A	F,56a;A	84a,G;B	96a,F;T	aa;a3:E-8(Y),W;E-4(Y),d;A(F)(d*1),Q;A	Q,48a;A	W,W;A(F)(W*1),N;A	N,44a;AK$16,N;E	380(K),H;AK$16,Q;B	D,128a;A	48a,D;A	D,36a;A	G,88a;A	44a,G;A	G,40a;B	F,120a;A$3,F;A	F,32a;A$5,F;A	F,28a;B	128a,D;A	88a,G;B	120a,F;T	a5;a4:A	G,N;s$63,G;E(K)(G*4),G;E	128(G),G;A	G,G;A(G)(F*1),G;A	Z,Q;s$63,Z;E(K)(Z*4),O;E	128(O),O;A	O,O;A(O)(F*1),O;A	P,Y;s$63,P;E(K)(P*4),P;E	128(P),P;A	P,P;A(P)(F*1),P;A	8a,Z;t	P,Z;A	Z,P;s$63,Z;E(K)(Z*4),Z;E	128(Z),Z;A	Z,Z;A(Z)(F*1),Z;t	O,N;t	Z,Q;t	G,Y;n	N,N;n	P,G;E-1(W),P;I	W,$3;A$5,O;A$6,W;Af	W,O;B	D,W;A	92a,Z;A	Y,36a;A	Q,40a;A	P,32a;A	O,28a;A	G,Q
B	m+0(FP),D
A	l1+12(FP),G
A	80a,P;A	0a,O;A	52a,Y;a5:A	40a,P;n	P,P;A	36a,Y;n	Y,Y;B	D,112a;A	28a,D;A	D,24a;T	a7;a6:E-1(W),G;B	D,W;A	92a,Z;A	N,P;A	Q,N;A	G,24a;A	Y,Q
A	l1+12(FP),G
A	O,Y;A	0a,O;a7:A	P,12a;A	Q,68a;E-8(H),D;A	D,D;A	H,G;AC$11,Q;A	68a,O;AK$5,O;AG	Q,O;A	P,Q;S	N,P;s	Y,P;S	Q,P;V(F)(G*1),P;t	P,O;A	O,8a;E-4(H),G;A	G,G;A	Y,P;AC$13,Y;AK$3,P;AG	Y,P;A	Q,Y;S	O,Q;s	N,Q;S	O,Q;V(F)(G*1),Q;t	Q,P;A	N,G;AC$14,N;AK$2,G;AG	N,G;A	O,N;S	P,O;s	Y,O;S	P,O;V(F)(D*1),O;t	O,G;n	G,Q;E-12(H),O;A	O,O;n	N,D;AC$15,Y;A	12a,Z;AK$1,Z;AG	Y,Z;A	D,Y;Av	D;s	G,D;s	P,N;AG	D,N;V(F)(O*1),N;t	N,Z;n	Z,N;n	P,O;V$-16,H;B	W,D;A	24a,W;I	W,$1;R	a6;A	32a,W;I	W,$1;R	a4;AC$16,Y;AG	O,Y;A	Y,(F)(d*1);AC$16,Q;AG	N,Q;A	Q,(F)(D*1);a8:A	92a,G;B(G)(F*1),G
A	l1+12(FP),H
A	0a,N;E(N)(H*1),P;A	P,P;B	G,(F)(P*1);A	52a,G
B	m+0(FP),P
A	G,80(P);A	80a,G;V	G,N
A	l3+20(FP),Q
A	Q,O;t	G,Q;I	Q,N;AB	a1;T	a0;a9:V$16,Q;A	52a,Y;A	H,4a;A	G,72a;A	D,H;A	N,76a;A	O,56a
A	l1+12(FP),G
A	0a,O;A	P,N;A	80a,P;aa:A	N,16a;E	12(Q),P;A	P,P;A(P)(F*1),P;A	Q,D;Av	N;s	H,N;A	76a,Y;V	Y,N;A	16a,Y;A	4a,G;s	G,Y;V	Y,N;V(F)(D*1),N;n	N,N;E(N)(N*1),Y;AK$15,N;AG	Y,N;A	N,76a;E	8(Q),Y;A	Y,Y;A(Y)(F*1),Y;E	4(Q),D;A	D,D;A(D)(F*1),D;V	D,H;A	N,D;Av	N;s	G,N;V	N,H;A	16a,N;s	N,D;V	D,H;n	H,H;A	H,D;AC$2,H;AK$14,D;AG	H,D;V	Y,G;A	D,H;Av	D;s	N,D;V	D,G;A	76a,Y;A	H,D;s	Y,H;V	H,G;n	G,G;A	G,H;AC$3,G;AK$13,H;AG	G,H;E(N)(P*1),G;A	H,N;Av	H;s	Y,H;V	H,G;A	N,H;s	D,N;V	N,G;n	G,G;A	G,N;AC$5,G;AK$11,N;AG	G,N;A	72a,G;I	G,$1;X	ab;AP	G;A$6,Y;A	56a,O;A	N,P;A	76a,N;T	a9;ab:A	56a,G;I	G,$1;X	ac;A	N,P;s$63,N;E(K)(N*4),N;E	128(N),N;A	N,N;A(N)(F*1),N;V	Y,N;A	N,Y;s$63,Y;E(K)(Y*4),Y;E	128(Y),Y;A	Y,Y;A(Y)(F*1),Y;V	Y,D;A	D,Y;s$63,Y;E(K)(Y*4),Y;E	128(Y),Y;A	Y,Y;A(Y)(F*1),Y;V	Y,H;A	H,Y;s$63,Y;E(K)(Y*4),Y;E	128(Y),Y;A	Y,Y;A(Y)(F*1),Y;E-1(G),O;V	Y,P;I	G,$3;A$5,G;A$6,Y;Af	Y,G;T	a9;ac:n	H,G;AC$16,N;AG	G,N;A	N,(F)(d*1);n	Y,G;AC$16,D;AG	G,D;A	D,(F)(W*1);T	a8

TEXT ·Fn2272(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	80(D),H;E-16(H),P;A	P,80(D);E-4(H),Q;A	N,(F)(Q*1);E	44(K),Q;U(Q)(F*1),O;AD$0,O;AM	a3
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,60a;A	Q,76a;E	52(K),O;A(O)(F*1),O;J	O,O;X	a0;A	P,68a;A	O,64a;E	16(K),G;A	G,72a;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),F;A	72a,H;B$0,(F)(H*1);A	68a,N;A	N,H;A	64a,P;A	P,(F)(H*1)
A	l0+8(FP),K
A$9360585,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn2271(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),K
A	60a,H
A	l2+16(FP),N
A	76a,Q;a0:E	16(K),P;A(F)(P*1),P;J	P,P;X	a1;A	P,P;U(F)(P*1),F;J	F,F;X	a1;A$9718121,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn2271(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a2
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),N
a1:B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn2269(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),D
A	l0+8(FP),G
V$36,G;A$0,(D)(G*1);A	76a,G;AG$1,(D)(G*1);B	F,D;A	60a,H;T	a3;a2:
c
a3:A	H,80(D)
c

TEXT ·Fn22843(SB),$120-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
A	80(D),F;E-16(F),W;B	32(D),Y;A	W,80(D);J	H,H;X	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,84a;E	108(K),W;A	W,108a;A(W)(Y*1),d;I	H,$1073741824;A$1073741824,Z;A	H,P;CMOVLCC	Z,P;T	a2;a0:A	F,80(D);A$1,D
A D,r0+24(FP)
c
a1:A	W,K;A	96a,W;V	G,W;A	W,H;A	92a,W;E(G)(W*1),N;B	F,Y;A	H,G;A	d,H;A	K,d;A	Z,P;A	84a,F
A	l0+8(FP),K
a2:A	N,92a;A	G,96a;A	H,88a;A	P,100a;V$-4,F;A	F,104a;A	d,(Y)(F*1);E	116(K),F;A(F)(Y*1),F;E	80(K),W;U(Y)(W*1),Q;E	48(K),W;A(W)(Y*1),O;E	32(K),P;AK$1,Q;s$1,Q;A	N,K;A	H,N;A	F,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;M ·gcasmFwdFn22761(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F;A	104a,W;A(W)(F*1),W;A	108a,Y;A	W,(F)(Y*1);A	88a,d;A	100a,Z;t	Z,d;I	Z,d;A	Z,G;Ag	d,Z;J	d,d;R	a1;A	84a,F;T	a0;a3:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn22899(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;J	G,G;R	a0;A$-1,D;T	a4;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A$27912912,K;S	H,H;T	a2;a1:q	N;A	40a,K;V$12,K;B	F,D
A	l1+12(FP),G
B	H,F;A	N,H;a2:A	K,40a;A	H,44a;A	K,H;A(F)(H*1),F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	a3;A	44a,N;I	N,$27;R	a1;A$28,D;B	H,F;T	a4;a3:A	44a,D;B	H,F;a4:I	D,$28;X	a5;E(D)(D*2),G;AC$2,G;E-28(D),K;V$27912924,G;T	a8;a5:S	D,D;a6:
A D,r0+16(FP)
c
a7:q	K;V$12,G;a8:E	4(G),H;A	H,H;A(F)(H*1),H;J	H,H;R	a9;I	K,$-1;R	a7;S	D,D;T	a6;a9:A	G,G;A(F)(G*1),D;T	a6

TEXT ·Fn23003(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;E	87(K),H;U(H)(F*1),P;J	P,P;R	a2;E	88(K),P;U(P)(F*1),P;J	P,P;R	a2;z$1,(F)(H*1);E	200(K),H;A(F)(H*1),H;J	H,H;AV	a0;E	296(K),H;A$1,(F)(H*1);a0:E	308(K),H;AY$0,(F)(H*1);E	304(K),H;q(F)(H*1);E	268(K),H;A(H)(F*1),K;J	K,K;X	a2
B	D,m+0(FP)
A	H,52a;A$8402340,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn22913(SB)
B	m+0(FP),F
I	40(F),$0;R	a1;B	32(F),D;A	52a,G;A(G)(D*1),G;E	12(G),F;A$7,(D)(F*1);V$168,G;A(G)(D*1),G;J	G,G;R	a3;T	a2;a1:
c
a2:
c
a3:E	12(G),F;A$7,(D)(F*1);E	40(G),F;q(D)(F*1);V$168,G;A(G)(D*1),G;J	G,G;R	a3;T	a2

TEXT ·Fn23012(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	8(K),H;A(H)(F*1),H;A	H,60a;J	G,G;AZ	a2;E	17(H),G;U(F)(G*1),G;J$144,G;R	a0;E	16(H),G;AY$1,(F)(G*1);T	a1;a0:A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn22918(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),F;A	60a,H;a1:E	8(H),G;A$0,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a2:E	24(H),P;A(F)(P*1),P;I	P,G;Aj	a3;E	32(H),P;A(P)(F*1),P;E	8(H),Q;A	P,(F)(Q*1);T	a6;a3:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,K;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn22914(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;X	a5;a4:S	D,D
A D,r0+16(FP)
c
a5:B	32(D),F;A	60a,H;E	8(H),Q;A(F)(Q*1),P
A	l1+12(FP),G
A	l0+8(FP),K
a6:E	16(H),Q;AY$-32768,(F)(Q*1);E	4(K),Q;A(Q)(F*1),Q;A	H,O;A	Q,(F)(O*1);J	P,P;R	a7;S	D,D
A D,r0+16(FP)
c
a7:B	F,64a;A	P,K;A	G,N;S	G,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB);A	60a,F;V$8,F;B	64a,H;A(H)(F*1),D
A D,r0+16(FP)
c

TEXT ·Fn23044(SB),$80-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),F;E	108(K),O;A(O)(F*1),W;E	112(K),Y;A(F)(Y*1),Y;I	Y,W;AV	a0;E	1(W),Y;A	Y,(F)(O*1);E	104(K),O;E(W)(W*4),Y;AC$2,Y;V(F)(O*1),Y;E	16(Y),O;A$0,(F)(O*1);E	12(Y),O;A	P,(F)(O*1);E	8(Y),P;A	H,(F)(P*1);E	4(Y),H;A	N,(F)(H*1);E	2(Y),H;AY$0,(F)(H*1);A	Y,H;z	CL,(F)(H*1);E	1(Y),G;z$0,(F)(G*1);T	a1;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	Q,l5+28(FP)
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn23055(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),F
A	l0+8(FP),K
A	l5+28(FP),Q
A	D,W;a1:A	K,G;A(F)(G*1),G;V$87,G;U(F)(G*1),G;J	G,G;R	a2;E	104(K),G;E(W)(W*4),K;AC$2,K;V(F)(G*1),K;E	16(K),G;A	Q,(F)(G*1);E	1(K),G;z$-3,(F)(G*1);a2:A	W,D
A D,r0+32(FP)
c
a3:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn23058(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	K,P;A(P)(F*1),P;E	87(P),Q;U(Q)(F*1),Q;J	Q,Q;X	a0;I	N,$-12;X	a1;A	P,K;A	G,F;A	N,G;A	F,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn23059(SB)
B	m+0(FP),F
I	40(F),$0;R	a4
c
a0:E	104(K),P;E	108(K),Q;A(Q)(F*1),Q;E(Q)(Q*4),Q;AC$2,Q;V(F)(P*1),Q;J	N,N;AI	a3;E-19(Q),P;U(P)(F*1),O;J	O,O;R	a3;I	N,$-3;X	a2;J	G,G;X	a1;z	DIB,(F)(P*1);E-4(Q),D;A	G,(F)(D*1);I	N,$-12;R	a1;E	12(G),D;q(F)(D*1);a1:
c
a2:z$-3,(F)(P*1);E-4(Q),D;A	G,(F)(D*1)
c
a3:E-20(Q),F;A	N,H;A	G,N;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn23046(SB)
B	m+0(FP),F
I	40(F),$0;X	a5;a4:
c
a5:
c

TEXT ·Fn23089(SB),$32-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	a9;a0:B	32(D),H;E-32(P),N;A	N,80(D);E	500(K),N;A(N)(H*1),N;I	G,$11;AZ	a1;B	·_consts+1096(SB),P;V	G,P;B	·_consts+1104(SB),Q;V	G,Q;U(P)(H*1),P;U(Q)(H*1),Q;T	a2;a1:Aa$100,G,P;V$-872,P;A$100,Q;a2:E(P)(Q*1),O;I	N,O;AI	a3;t	P,N;J	N,N;AV	a5;A	N,Q;a3:A	K,N;A(N)(H*1),K;E	60(K),N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	a8;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty2(SB),H;j	P,H;R	a7
B	D,m+0(FP)
B(F),H;Aa$1000,Q,G;M	H
B	m+0(FP),H
I	40(H),$0;R	a4;A$1,D;T	a6;a4:S	D,D
A D,r0+16(FP)
c
a5:B	D,H;S	D,D;a6:V$32,80(H)
A D,r0+16(FP)
c
a7:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:AO	D,D;T	a9

TEXT ·Fn23209(SB),$72-24
L
B m+0(FP),D
C l0+8(FP),K
B l1+16(FP),G
B	32(D),H;A	80(D),N;A	N,48a;E-16(N),P;A	P,56a;A	P,80(D);B	·_consts+1112(SB),Q;A(Q)(H*1),Q;J	Q,Q;X	a0;B	64(D),H;C	Q,Q;j	H,Q;v	af;B	56(D),H;y$4,Q;B(Q)(H*1),O;B	8(Q)(H*1),F;B	Ty9(SB),H;j	O,H;R	ae;B(F),G;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),H
B	l1+16(FP),G
A	l0+8(FP),K
A	48a,N;A	56a,P;a0:E	8(K),Q;A(Q)(H*1),O;A	O,W;A(H)(W*1),W;V$24,W;l	W,H;C(H),H;B	64(D),W;j	W,H;v	ad;B	56(D),W;y$4,H;B(H)(W*1),Y;B	8(H)(W*1),F;B	Ty2(SB),H;j	Y,H;R	ac;A	Q,60a;B(F),H;E-8(N),G;A	O,K;k$-24;M	H;k$24
B	m+0(FP),H
I	40(H),$0;R	a5;B	32(H),P;J	D,D;X	a1;A	48a,Q;T	a3;a1:A	48a,Q;E-8(Q),O;B(P)(O*1),O
B	l1+16(FP),G
j	O,G;AZ	a2;S	D,D;T	a3;a2:A	60a,N;A(N)(P*1),K;A	K,N;A(N)(P*1),N;V$16,N;l	P,N;C(N),N;B	64(H),P;j	P,N;v	ab;B	56(H),P;y$4,N;B(N)(P*1),D;B	8(N)(P*1),F;B	Ty10(SB),N;j	D,N;R	aa;B(F),N;B	H,D;k$-24;M	N;k$24
B	m+0(FP),H
I	40(H),$0;R	a5;B	32(H),P;A	48a,Q;a3:B	·_consts+1120(SB),O;A(O)(P*1),O;J	O,O;X	a4;B	64(H),N;C	O,P;j	N,P;v	a9;B	56(H),N;y$4,P;B(P)(N*1),O;B	8(P)(N*1),F;B	Ty9(SB),K;j	O,K;R	a8;A	D,52a;B(F),G;B	H,D;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),P;A	52a,D
B	m+0(FP),H
A	48a,Q;a4:J	D,D;X	a7
A	l0+8(FP),F
V$108,F;A(P)(F*1),F;A	56a,N;A	N,Q;A	F,(P)(Q*1);A	D,K;A$8626339,G;B	H,D;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn22847(SB)
B	m+0(FP),F
I	40(F),$0;X	a6;a5:
c
a6:B	F,H;A	48a,Q;a7:A	Q,80(H)
c
a8:B	O,D;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:B	N,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:B	Y,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ad:M	Tbnd(SB);ae:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);af:M	Tbnd(SB);AO	D,D

TEXT ·Fn23243(SB),$88-24
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;A	80(D),P;A	P,64a;E-144(P),Q;A	Q,68a;A	Q,80(D);E	200(K),O;E	208(K),W;A(F)(W*1),W;A(O)(F*1),O;J	W,W;R	a0;A$9844351,W;T	a2;a0:E	16(H),W;A(W)(F*1),W;J	W,W;R	a1;A$9615004,W;T	a2;a1:
A	K,l0+8(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	O,60a;E-128(P),Q;E	3(W),O;A	O,(F)(Q*1);E-112(P),G;E-128(P),H;A$100,K;A$9614994,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn22878(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),G
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),N
A	64a,P;A	60a,O;B	G,F;A	D,W;a2:B	F,72a;E	124(K),G;A(G)(F*1),G;E-132(P),Q;A	O,(F)(Q*1);E-136(P),Q;A	W,(F)(Q*1);V$-140,P;A	G,(F)(P*1);t	H,N;A	N,D;A$20,K;A D,(g);A K,4a;M Hp139(SB);C 8a,D;A	68a,N;A	N,G;B	72a,F;A	D,(F)(G*1)
B	m+0(FP),D
A	l1+12(FP),K
A$9158501,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn22847(SB)
B	m+0(FP),G
I	40(G),$0;X	a4;a3:
c
a4:A	64a,D;A	D,80(G)
c

TEXT ·Fn23545(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;E-32(F),H;B	32(D),N;A	H,80(D);J	G,G;X	a0;A	G,H;A(H)(N*1),P;J	P,P;AV	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,44a;B	H,56a;E	8(G),Q;S	G,G;T	a2;a0:A	F,80(D)
c
a1:V$16,Q;A	O,G;a2:A	Q,O;A(O)(N*1),O;E-4(F),W;A	K,(N)(W*1);E-12(F),W;A$0,(N)(W*1);E-16(F),W;A$15633,(N)(W*1);E-20(F),W;A$15632,(N)(W*1);E-24(F),W;A$15637,(N)(W*1);E-28(F),W;A$0,(N)(W*1);J	O,O;X	a3;A	Q,52a;A	G,48a;E-28(F),K;A	O,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn23462(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),N;B	56a,F;A(F)(N*1),P;A	48a,G;A	44a,F
A	l0+8(FP),K
B	56a,H;A	52a,Q;a3:E	1(G),O;I	P,O;AZ	a1;T	a0;a4:
c

TEXT ·Fn23694(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(G),P;A(P)(F*1),Q;AD$7,Q;AM	a0;AG$128,Q;A	Q,(F)(P*1);E	24(G),P;A(P)(F*1),P;A	P,Q;A(Q)(F*1),O;J	O,O;AV	a0
B	D,m+0(FP)
B	Q,64a;A	K,W;A(W)(F*1),K;A	K,52a;V$52,P;S	G,G;T	a2;a0:
c
a1:V$48,P;A	W,G;a2:E-36(P),W;A	W,W;A(W)(F*1),W;E	29(W),Y;U(Y)(F*1),Y;AD$6,Y;AB	a3;E-31(P),Y;A	Y,Y;U(Y)(F*1),Y;AD$2,Y;AB	a3;A	P,60a;A	G,56a;A	P,P;A(F)(P*1),P;A(F)(P*1),N;A	W,G;A$64,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn23678(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),F;B	64a,P;A(P)(F*1),O;A	56a,G;A	52a,K;A	60a,P;B	64a,Q;a3:E	1(G),W;I	O,W;AZ	a1;T	a0;a4:
c

TEXT ·Fn23794(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	N,Q;A(Q)(F*1),Q;E	16(Q),O;n(F)(O*1),O;J$36,O;X	a0;A	Q,Q;B(Q)(F*1),Q;T	aa;a0:AD$3,O;AB	a7;A	Q,Q;w(F)(Q*1),X0;w	·gcf64_c3dfffffffffffff(SB),X1;Am	X0,X1;v	a1;S	Q,Q;T	ab;a1:w	·gcf64_43dfffffffffffff(SB),X1;Am	X1,X0;v	a2;S	F,F;T	ad;a2:Am	X0,X0;R	a3;JPC	a4;a3:S	Q,Q;T	aa;a4:w	·gcf64_c3e0000000000000(SB),X1;Am	X0,X1;AM	a5;B$-9223372036854775808,Q;T	aa;a5:w	·gcf64_43e0000000000000(SB),X1;Am	X1,X0;AM	a6;B$9223372036854775807,Q;T	aa;a6:CVTTSD2SQ	X0,Q;T	aa;a7:J$18,O;R	a8;S	Q,Q;T	ab;a8:E	8(Q),O;A(F)(O*1),W;J	W,W;R	a9;S	Q,Q;T	ab;a9:
A	K,l0+8(FP)
A	80(D),G;A	G,64a;E-16(G),P;A	P,80(D);E-8(G),P;A	P,68a;B$0,(F)(P*1);A(O)(F*1),K;E	12(Q),P;A(P)(F*1),N;E	18(Q),P;U(F)(P*1),H;V$-8,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn23037(SB);C 24a,D
B	m+0(FP),D
B	32(D),F;A	68a,P;B(P)(F*1),Q;A	64a,P;A	P,80(D)
A	l0+8(FP),K
aa:I	Q,$43;AU	ac;ab:B	·_consts+1128(SB),O;E(O)(Q*4),Q;A	Q,Q;A(F)(Q*1),F;T	ad;ac:S	F,F;ad:A	F,G;A$-1,N;A$1,H;S	P,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn22991(SB)
B	m+0(FP),F
I	40(F),$0;X	ae
c
ae:
c

TEXT ·Fn23868(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	G,H;U(F)(H*1),H;I	H,$118;R	a0;E	4(G),H;U(H)(F*1),H;AD$7,H;AB	a0;A	K,H;A(F)(H*1),H;E	280(H),N;A(N)(F*1),N;J	N,N;X	a0;V$24,K;A	N,P;A(P)(F*1),P;A(K)(F*1),K;I	P,G;R	a3;E	280(H),G;T	a1;a0:S	D,D
A D,r0+16(FP)
c
a1:J	K,K;X	a0;E	12(N),H;A(H)(F*1),P;A	G,G;A	P,(F)(G*1);E	4(K),G;q(F)(G*1);A	K,G;A(F)(G*1),K;A	K,(F)(H*1);A	N,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a2:A	H,N;a3:E	12(N),H;A(H)(F*1),H;J	H,H;X	a0;A	H,P;A(P)(F*1),P;I	P,G;R	a2;E	12(N),G;A	H,N;T	a1

TEXT ·Fn24215(SB),$80-24
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B l2+16(FP),N
B	32(D),F;A	80(D),H;E-48(H),P;A	P,80(D);E	40(K),Q;A(F)(Q*1),O;J	O,O;R	a5
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
B	N,l2+16(FP)
A	H,56a;A	P,64a;A	Q,68a;E	4(K),P;B(F)(P*1),P;E-8(H),Q;A	G,(F)(Q*1);E-16(H),Q;B	P,(F)(Q*1);E-16(H),N;A$9561762,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn24212(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3;J	D,D;R	a0;B	F,D;A	56a,H;T	a5;a0:A	D,60a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn22901(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;I	D,$100;R	a2;B	G,D;A	60a,K;S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn22902(SB);B 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3
B	l2+16(FP),H
j	D,H;R	a1;B	F,G;T	a2;a1:B	32(F),P;A	56a,Q;E-32(Q),O;A	O,O;B	D,(P)(O*1);V$-40,Q;B	H,(P)(Q*1);A	64a,N;A	N,H
A	l1+12(FP),Q
A	Q,(P)(H*1);B	F,D
A	l0+8(FP),K
A$9012158,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn24213(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	D,G;a2:B	G,D;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn22907(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a4;a3:
c
a4:B	32(G),F;A	68a,K;A	D,(F)(K*1);B	G,D;A	56a,H;a5:A	H,80(D)
c

TEXT ·Fn24331(SB),$40-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	96(D),P;A	H,Q;t	P,H;B	32(D),P;I	H,$65536;Aj	a1;E-32(Q),H;A	H,80(D);J	K,K;X	a0
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
T	a5;a0:S	G,G;T	a3;a1:M Hp24(SB);a2:AO	D,D;T	a2;a3:V$32,80(D);A	G,D
A D,r0+24(FP)
c
a4:A	O,K;a5:E	17(K),H;U(H)(P*1),H;AD$1,H;AB	a6;S	F,F;T	a8;a6:A	K,Q;A(Q)(P*1),Q;AD$0,H;AM	a7;E	4(Q),H;U(H)(P*1),H;AD$6,H;AM	a7;E	4(K),H;A(P)(H*1),H;J	H,H;X	a7;V$17,H;U(H)(P*1),H;AD$0,H;AM	a7;S	F,F;T	a8;a7:E	24(Q),H;l	P,H;C(H),H;B	64(D),P;j	P,H;v	ab;B	56(D),P;y$4,H;B(P)(H*1),Q;B	8(P)(H*1),F;B	Ty0(SB),H;j	Q,H;R	aa;A	K,28a;B(F),H;M	H
B	m+0(FP),H
I	40(H),$0;R	a9;B	32(H),P
A	l1+12(FP),G
A	28a,K
A	l2+16(FP),N
A	D,F;B	H,D;a8:E	4(K),H;A(P)(H*1),H;J	F,F;A$0,Q;A	H,O;u	Q,H;J	H,H;R	a4;A	F,G;T	a3;a9:S	D,D
A D,r0+24(FP)
c
aa:B	Q,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);AO	D,D

TEXT ·Fn24379(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),P;A	F,Q;t	P,F;I	F,$65536;AI	a0;M Hp24(SB);T	a9;a0:
B	D,m+0(FP)
E-32(Q),F;B	32(D),P;A	F,80(D);J	G,G;X	a3;E	1075(G),F;U(P)(F*1),F;AD$6,F;AB	a3;E	2064(G),F;A(F)(P*1),F;J	F,F;X	a1;J	K,K;X	a3;V$4,F;A(F)(P*1),F;J	F,F;AZ	a2;T	a3;a1:J	K,K;X	a3;a2:A	K,F;A(F)(P*1),F;V$8,F;A(F)(P*1),F;J	F,F;AV	a3
A	K,l0+8(FP)
A$8406178,N;S	H,H;A	K,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn24491(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),P
A	l0+8(FP),K
a3:E	8(K),G;A(G)(P*1),K;J	K,K;X	a6;A	K,52a;V$4,K;B D,(g);A K,8a;M ·gcasmFwdFn25153(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),H;l	·_consts+1136(SB),H;C(H),H;B	64(D),N;j	N,H;v	a8;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty4(SB),K;j	P,K;R	a7;B(F),G;A	52a,K;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;X	a5;a4:
c
a5:B	G,D;a6:V$32,80(D)
c
a7:B	P,D;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn24434(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;X	a4
B	D,m+0(FP)
A	K,l0+8(FP)
A	80(D),N;A	N,60a;E-32(N),F;A	F,80(D);V$-4,N;A	K,G;A$1,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn25401(SB);C 24a,D;J	D,D;AV	a0;A$1,F;T	a1;a0:A	60a,N;V$-20,N
B	m+0(FP),D
A$2,K
A	l0+8(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn25401(SB);C 24a,D;J	D,D;SETGT	DL;U	DL,F;a1:A	60a,G
B	m+0(FP),D
A	G,80(D);J	F,F;R	a3
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;J	D,D;R	a2
A	l0+8(FP),F
S	K,K;T	a9;a2:
A	l0+8(FP),F
E(D)(F*1),K;E-1(K),K;T	a7;a3:S	D,D;T	a5;a4:S	D,D;a5:
A D,r0+16(FP)
c
a6:AP	K;a7:I	F,K;AU	a8;A	K,H;U(H)(G*1),H;I	H,$46;R	a6;T	a9;a8:S	K,K;a9:J	K,K;R	aa;S	K,K;T	ah;aa:I	F,K;R	ab;S	K,K;T	af;ab:AP	K;T	ad;ac:AP	K;ad:I	F,K;AU	ae;A	K,H;U(H)(G*1),H;I	H,$46;R	ac;T	af;ae:S	K,K;af:J	K,K;R	ag;S	K,K;T	ah;ag:V	F,D;t	K,D;q	K;AP	D;ah:J	D,D;X	aj;J	K,K;R	ai;A	F,K;ai:A	K,F;A$5381,H;T	al;aj:A$26,D
A D,r0+16(FP)
c
ak:A	N,H;al:A	K,N;U(N)(G*1),N;B	·_consts+1144(SB),P;V	P,N;l	G,N;AF(N),N;A	H,P;AC$2,H;E(P)(H*8),H;S	H,N;q	K;E(F)(D*1),H;I	K,H;AM	ak;A	N,G;B	G,F;y$32,G;BD$68174085,F,F;l	F,G;RCRQ$1,G;At$37,G;B	G,F;AC$6,G;t	F,G;t	G,N;A	N,D;T	a5

TEXT ·Fn24455(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),P;A	F,Q;t	P,F;B	32(D),P;I	F,$65536;AI	a0;M Hp24(SB);T	a8;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
E-32(Q),F;A	F,80(D);J	G,G;X	a3;E	1075(G),F;U(P)(F*1),F;AD$6,F;AB	a3;E	2064(G),F;A(F)(P*1),F;J	F,F;X	a1;J	K,K;X	a3;V$4,F;A(F)(P*1),F;J	F,F;AZ	a2;T	a3;a1:J	K,K;X	a3;a2:A	K,F;A(F)(P*1),F;V$8,F;A(F)(P*1),F;J	F,F;AV	a3
A	G,l1+12(FP)
A$8406178,N;S	H,H;A	K,F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn24491(SB)
B	m+0(FP),D
I	40(D),$0;R	a4
A	l1+12(FP),G
A	l0+8(FP),K
a3:B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn24456(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),H
A	l0+8(FP),N
V$8,N;B	·_consts+1136(SB),P;l	H,P;C(P),P;B	64(D),Q;A(N)(H*1),K;j	Q,P;v	a7;B	56(D),H;y$4,P;B(H)(P*1),Q;B	8(H)(P*1),F;B	Ty4(SB),H;j	Q,H;R	a6;A	N,52a;B(F),G;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;X	a5;a4:
c
a5:B	32(G),D;A	52a,F;A$0,(D)(F*1);V$32,80(G)
c
a6:B	Q,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn24586(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;E-16(H),N;A	N,80(D);E-4(H),P;A	K,(F)(P*1);A	N,N;B	N,64a;B$0,(F)(N*1);V$-4,H;A	H,H;B	H,56a;A(H)(F*1),K;A	K,48a;A$9362314,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37992(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	a0;B	64a,N;A	48a,P;A	P,(H)(N*1);V	D,P;B	56a,Q;A	P,(H)(Q*1);A	52a,P;E-12(P),O;A	D,(H)(O*1);S	D,D;T	a1;a0:B	64a,N;A$0,(H)(N*1);A	52a,P;E-12(P),Q;A$0,(H)(Q*1);B	56a,Q;A$2,D;a1:J	D,D;R	a9;A(Q)(H*1),O;A	O,W;U(W)(H*1),W;I	W,$58;R	a2;q	O;A	O,(H)(Q*1);S	D,D;T	a3;a2:A$5,D;a3:J	D,D;X	a6;A(Q)(H*1),O;A	O,W;U(W)(H*1),W;I	W,$59;R	a4;q	O;A	O,(H)(Q*1);S	D,D;T	a5;a4:A$5,D;a5:J	D,D;R	a9;a6:A(Q)(H*1),K;A	K,44a;B	F,D;A$9836296,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37992(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	a7;B	64a,N;A	44a,P;A	P,(H)(N*1);V	D,P;B	56a,Q;A	P,(H)(Q*1);A	52a,P;E-12(P),Q;A	D,(H)(Q*1);T	a8;a7:B	64a,N;A$0,(H)(N*1);A	52a,P;E-12(P),Q;A$0,(H)(Q*1);a8:E-12(P),Q;A(Q)(H*1),O;J	O,O;X	ab;A(N)(H*1),W;AP	O;T	ae;a9:
A	l1+12(FP),G
A	G,G;A$0,(H)(G*1);A$43,D;aa:A	P,80(F)
A D,r0+16(FP)
c
ab:A(N)(H*1),K;A(Q)(H*1),G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25405(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),G
A	l1+12(FP),K
A	K,K;A	D,(G)(K*1);J	D,D;A$27,D;A$0,G;u	G,D;A	52a,P;T	aa;ac:S	D,D
A D,r0+16(FP)
c
ad:AP	O;ae:A	W,Y;U(Y)(H*1),Y;I	Y,$32;AS	R13B;U	R13B,d;I	Y,$9;AS	R12B;U	R12B,Y;J	Y,d;R	af;A	O,(H)(Q*1);q	W;A	W,(H)(N*1);J	O,O;R	ad;T	ab;af:A(N)(H*1),W;T	ah;ag:AP	O;ah:E(O)(W*1),Y;A	Y,Y;U(Y)(H*1),Y;I	Y,$32;AS	R13B;U	R13B,d;I	Y,$9;AS	R12B;U	R12B,Y;J	Y,d;R	ab;A	O,(H)(Q*1);J	O,O;R	ag;T	ab

TEXT ·Fn24638(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;t	H,F;I	F,$65536;AI	a0;M Hp24(SB);T	ab;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
E-32(N),F;A	F,80(D);A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn24276(SB)
B	m+0(FP),D
I	40(D),$0;R	a2
A	l1+12(FP),K
V$32,K;B D,(g);A K,8a;M ·gcasmFwdFn24602(SB)
B	m+0(FP),D
I	40(D),$0;R	a2
A	l1+12(FP),K
V$72,K;B D,(g);A K,8a;M ·gcasmFwdFn24504(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),H
A	l1+12(FP),N
E	116(N),P;A(P)(H*1),Q;J	Q,Q;X	a1;A	P,52a;S	G,G;S	F,F;T	a8;a1:E	112(N),P;B	·_consts+1136(SB),Q;l	H,Q;C(Q),Q;B	64(D),O;A(H)(P*1),K;j	O,Q;v	a6;B	56(D),H;y$4,Q;B(Q)(H*1),O;B	8(Q)(H*1),F;B	Ty4(SB),H;j	O,H;R	a5;A	P,52a;B(F),G;k$-16;M	G;k$16
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),H;A	52a,N;B$0,(H)(N*1);B	·_consts+1136(SB),N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	a4;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty4(SB),K;j	P,K;R	a3;B(F),G
A	l1+12(FP),K
k$-16;M	G;k$16
B	m+0(FP),G
I	40(G),$0;R	a2;V$32,80(G)
c
a2:
c
a3:B	P,D;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	48a,G;V$4,G;A	N,F
A	l1+12(FP),N
a8:E	112(N),Q;A(H)(Q*1),Q;V	G,Q;A	Q,Q;B	·_consts+1136(SB),O;l	H,O;C(O),O;B	64(D),W;A(Q)(H*1),K;j	W,O;v	aa;B	56(D),H;y$4,O;B(O)(H*1),Q;B	8(O)(H*1),H;B	Ty4(SB),O;j	Q,O;R	a9;A	G,48a;A	F,44a;B(H),G;B	H,F;k$-16;M	G;k$16
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),H;A	44a,N;q	N;A	52a,P;A(P)(H*1),Q;I	Q,N;AU	a7
A	l1+12(FP),N
T	a1;a9:B	Q,D;B	O,K;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:T	ab

TEXT ·Fn24912(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	ab;a0:B	32(D),H;E-32(P),N;A	N,80(D);l	·_consts+1152(SB),H;C(H),H;B	64(D),N;j	N,H;v	aa;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty2(SB),H;j	P,H;R	a9
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
B(F),H;A$1,K;A$12,G;k$-32;M	H;k$32
B	m+0(FP),H
I	40(H),$0;R	a4;J	D,D;R	a1;A$27,G;T	a6;a1:
A	l1+12(FP),K
A$8746116,G;A	D,N;B	H,D;A$16340,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn25190(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a2;B	F,H;A$27,G;T	a6;a2:B	32(F),H;l	·_consts+1152(SB),H;C(H),H;B	64(F),N;j	N,H;v	a8;B	56(F),N;y$4,H;B(H)(N*1),D;B	8(H)(N*1),H;B	Ty2(SB),K;j	D,K;R	a7;B(H),N;B	F,D;A$1,K;A$72,G;B	H,F;k$-32;M	N;k$32
B	m+0(FP),H
I	40(H),$0;R	a4;J	D,D;R	a3;A$27,G;T	a6;a3:B	32(H),F;E	16(D),P;E	28(D),Q;A$65536,(F)(Q*1);E	24(D),Q;A$0,(F)(Q*1);A	P,P;B$0,(F)(P*1);E	12(D),P;A$268435455,(F)(P*1);E	8(D),P;A$0,(F)(P*1);A	D,P;B$0,(F)(P*1)
A	l0+8(FP),K
A$8398516,G;A	D,N;B	H,D;A$16341,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn24522(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a5;a4:S	D,D
A D,r0+16(FP)
c
a5:J	D,D;A$0,G;A$27,K;u	K,G;B	F,H;a6:V$32,80(H);A	G,D
A D,r0+16(FP)
c
a7:B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:AO	D,D;T	ab

TEXT ·Fn2497(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),Q;A(Q)(F*1),Q;I	Q,$1;R	a1;B	·_consts+160(SB),Q;E	56(K),O;U(O)(F*1),O;E	48(K),P;A(Q)(F*1),Q;I	O,$8;R	a3;J	Q,Q;X	a5;A	P,O;A(F)(O*1),O;V$16,O;A(F)(O*1),O;I	O,Q;X	a5;E	16(Q),W;U(F)(W*1),W;AD$0,W;AB	a6;E	312(O),W;A(W)(F*1),W;J	W,W;X	a0;V$328,O;A(O)(F*1),O;AP	W;T	a9;a0:S	W,W;T	a7;a1:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$1,K;S	G,G;A	G,N;A	G,H;A	G,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a2:
c
a3:J	Q,Q;R	a4;A$9,K;A$1,G;S	N,N;A$18,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a4:V$4,Q;A(Q)(F*1),N;V$20,N;A$3,K;A$1,G;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2
c
a5:E	8(G),D;A$3,(F)(D*1)
c
a6:V$8,O;A(F)(O*1),O;I	O,Q;AW	R11B;U	R11B,W;X	a7;J	O,O;R	a6;a7:J	W,W;R	a5;T	a3;a8:V$4,O;AP	W;a9:A	O,Y;A(F)(Y*1),Y;I	Y,Q;AW	R12B;U	R12B,Y;X	aa;J	W,W;R	a8;A	Y,W;T	a7;aa:A	Y,W;T	a7

TEXT ·Fn25309(SB),$88-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
B	32(D),F;A	80(D),K;A	K,56a;E-16(K),H;A	H,64a;A	H,80(D);E-4(K),P;A$100000,(F)(P*1);E-8(K),P;A$0,(F)(P*1);A	H,P;B	P,72a;B$0,(F)(P*1);A	H,K;A	N,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25395(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a0;A$27,K;T	a7;a0:B	F,D;A	64a,K;A$9362624,G;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn25394(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a1;A$27,K;T	a7;a1:B	F,D;A	64a,K
A	l3+20(FP),G
A	l4+24(FP),N
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn25394(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a2;A$27,K;T	a7;a2:B	32(F),H
A	l0+8(FP),N
V$2280,N;A	N,68a;A(N)(H*1),N
A	l1+12(FP),P
E(N)(P*4),N;A	N,N;A(N)(H*1),K;B	72a,N;A(H)(N*1),G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25067(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a3;B	32(F),G;S	K,K;T	a6;a3:A	D,60a;B	F,D;A	64a,K;B D,(g);A K,8a;M ·gcasmFwdFn25153(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;A	68a,F;A(F)(G*1),F
A	l1+12(FP),H
E(F)(H*4),F;A	F,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn25070(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:S	D,D
A D,r0+32(FP)
c
a5:B	32(G),F;A	60a,D;A$27,K;B	F,H;B	G,F;B	H,G;a6:A	68a,H;A(G)(H*1),H
A	l1+12(FP),N
E(H)(N*4),H;A	H,H;A	D,(G)(H*1);a7:A	56a,G;A	G,80(F);A	K,D
A D,r0+32(FP)
c

TEXT ·Fn25355(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;A	80(D),N;E-16(N),H;A	H,80(D);E	40(K),P;A(P)(F*1),P;J	P,P;X	a0;V$160,P;A(P)(F*1),P;J	P,P;R	a2;a0:E	20(K),P;A(P)(F*1),P;J	P,P;R	a1;S	K,K;T	ag;a1:V$188,P;A(P)(F*1),P;J	P,P;R	a2;S	K,K;T	ag;a2:
B	D,m+0(FP)
A	N,68a;A	P,Q;A(Q)(F*1),Q;I	Q,$922961;X	a4;A	H,Q;A	P,(F)(Q*1);A$9067878,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn24486(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;B	F,D;A	68a,N;S	K,K;T	ag;a3:S	D,D
A D,r0+16(FP)
c
a4:A	P,64a;E	20(P),K;A	K,60a;B D,(g);A K,8a;M ·gcasmFwdFn37806(SB);C 16a,D
B	m+0(FP),D
B	32(D),G;A	64a,F;E	48(F),H;U(G)(H*1),H;AD$0,H;AB	a6;E	44(F),K;B	·_consts+1160(SB),H;A(G)(H*1),H;A(K)(G*1),K;I	H,$28255056;X	a5;A	K,76a;B D,(g);M ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),G;A	64a,F;A	76a,K;a5:I	K,$28255056;AW	BL;U	BL,K;T	a7;a6:S	K,K;a7:A	60a,H;A	H,H;A(G)(H*1),H;A	H,N;s$128,H;J$15,N;R	a8;S	P,P;S	Q,Q;T	ad;a8:B	·_consts+1160(SB),P;A(G)(P*1),P;I	P,$28255056;X	a9;A	N,72a;A	H,52a;A	K,56a;B D,(g);M ·gcasmFwdFn37797(SB)
B	m+0(FP),G
B	32(G),F;B	G,D;A	56a,K;A	52a,H;A	72a,N;B	F,G;A	64a,F;a9:B	·_consts+1168(SB),P;E	24(F),Q;A(Q)(G*1),Q;A(P)(G*1),P;A	Q,O;s$1073741823,Q;I	P,Q;R	af;A	N,P;s$3,N;I	N,$1;R	aa;E	40(F),N;A(N)(G*1),Q;J	Q,Q;R	ae;aa:J	H,H;X	ab;B	·_consts+1176(SB),N;E	36(F),Q;A	Q,(G)(N*1);ab:E(O)(O*1),N;A	P,Q;AC$29,P;s	P,N;Ar$31,N;E	32(F),P;A(P)(G*1),P;E	36(F),O;A(O)(G*1),O;A	P,W;A	O,(G)(W*1);s$2147483647,N;I	O,$28255128;R	ac;A	N,P;A	Q,N;A$28255056,Q;T	ad;ac:V$-4,O;A	O,O;A	P,(G)(O*1);A	N,P;A	Q,N;A$28255056,Q;ad:V$24,F;A	F,F;A	P,(G)(F*1);J$15,N;X	af;J	H,H;X	af;E	80(Q),F;A$0,(G)(F*1);T	af;ae:E-1(Q),F;A	F,(G)(N*1);af:A	68a,N;ag:A	N,80(D);A	K,D
A D,r0+16(FP)
c

TEXT ·Fn25458(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);J	G,G;X	a0;B	32(D),F;T	a3;a0:A$1,D;a1:
A D,r0+16(FP)
c
a2:AP	G;V$8,K;a3:A	K,H;A(H)(F*1),H;E-2(H),N;I	N,$2;AZ	a5;I	H,$2;R	a4;E	4(K),H;A	H,H;A(F)(H*1),H;I	H,$2;AM	a8;T	a9;a4:I	H,$4;R	a8;E	4(K),H;A	H,H;A(F)(H*1),H;J	H,H;AI	a8;T	aa;a5:I	H,$5;R	a6;E	4(K),H;A	H,H;A(F)(H*1),H;V$-16777216,H;I	H,$-16760832;AB	a8;T	ab;a6:I	H,$8;R	a7;E	4(K),H;A	H,H;A(F)(H*1),H;I	H,$2;AM	a8;T	ac;a7:I	H,$9;R	a8;E	4(K),H;A	H,H;A(F)(H*1),H;I	H,$1;AU	ad;a8:I	G,$1;R	a2;T	a0;a9:S	D,D
A D,r0+16(FP)
c
aa:S	D,D;T	a1;ab:S	D,D
A D,r0+16(FP)
c
ac:S	D,D
A D,r0+16(FP)
c
ad:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn25488(SB),$48-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	1623(K),F;U(F)(G*1),F;J	F,F;X	a0;S	G,G;T	ap;a0:E	1488(K),F;A(F)(G*1),F;J	F,F;AI	a1;S	G,G;T	ap;a1:E	1624(K),F;U(F)(G*1),F;J$9,F;X	a2;S	G,G;T	ap;a2:E	492(K),H;A(H)(G*1),H;I	H,$15;R	a3;S	G,G;T	ap;a3:AD$1,F;AM	a9;E	24(K),H;A(H)(G*1),H;E	1452(K),N;A(N)(G*1),N;I	N,H;X	a4;A$1,G;T	ap;a4:AD$3,F;AM	a5;E	56(K),H;A(G)(H*1),H;J	H,H;R	a7;a5:J$12,F;R	a6;A$1,G;T	ap;a6:AD$1,F;T	a9;a7:E	1548(K),H;A(G)(H*1),H;E	1432(K),N;A(G)(N*1),N;I	N,H;AB	a8;A$1,G;T	ap;a8:AD$2,F;AB	ao;AD$1,F;a9:AB	aa;S	G,G;T	ap;aa:E	328(K),F;A(F)(G*1),F;J	F,F;X	ab;A$1,G;T	ap;ab:E	32(K),F;A(F)(G*1),F;J	F,F;X	ac;A$1,G;T	ap;ac:E	44(K),F;A(F)(G*1),G;J	G,G;X	ad;A$1,G;T	ap;ad:
B	D,m+0(FP)
A	K,l0+8(FP)
V$72,K;B D,(g);A K,8a;M ·gcasmFwdFn25468(SB);C 16a,D;J	D,D;R	ae
B	m+0(FP),G
B	32(G),G;T	al;ae:
A	l0+8(FP),K
V$104,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn25468(SB);C 16a,D;J	D,D;R	af
B	m+0(FP),F
B	32(F),G;T	al;af:
A	l0+8(FP),K
V$136,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn25468(SB);C 16a,D;J	D,D;R	ag
B	m+0(FP),F
B	32(F),G;T	al;ag:
A	l0+8(FP),K
V$168,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn25468(SB);C 16a,D;J	D,D;R	ah
B	m+0(FP),F
B	32(F),G;T	al;ah:
A	l0+8(FP),K
V$200,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn25468(SB);C 16a,D;J	D,D;R	ai
B	m+0(FP),F
B	32(F),G;T	al;ai:
A	l0+8(FP),K
V$232,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn25468(SB);C 16a,D;J	D,D;R	aj
B	m+0(FP),F
B	32(F),G;T	al;aj:
A	l0+8(FP),K
V$264,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn25468(SB);C 16a,D;J	D,D;R	ak
B	m+0(FP),F
B	32(F),G;T	al;ak:
A	l0+8(FP),K
V$296,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn25468(SB);C 16a,D
B	m+0(FP),G
B	32(G),G;J	D,D;X	al
A	l0+8(FP),F
T	am;al:
A	l0+8(FP),F
E	1516(F),K;A(K)(G*1),K;J	K,K;AV	am;A$1,G;T	ap;am:E	56(F),K;A(G)(K*1),K;J	K,K;R	an;S	G,G;T	ap;an:E	1548(F),K;A(G)(K*1),K;V$1432,F;A(G)(F*1),G;I	G,K;Au	CL;U	CL,G;T	ap;ao:A$1,G;ap:A	G,D
A D,r0+16(FP)
c

TEXT ·Fn25511(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;E	96(G),P;U(P)(F*1),Q;I	N,Q;X	a4;E	94(G),O;U(O)(F*1),W;J	W,W;R	a0;z	DIB,(F)(P*1);T	a4;a0:
B	D,m+0(FP)
I	W,$1;R	a2;s$127,Q;I	Q,$8;AM	a1;A$9214071,K;A$9125777,G;A$915,N;A$8874198,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;M Hp24(SB);T	a6;a1:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	P,52a;A	O,48a;AC$5,Q;E(Q)(K*1),K;E	72(K),K;V$4,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25467(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F;A	52a,H
A	l2+16(FP),N
z	DIB,(F)(H*1);A	48a,H;z$0,(F)(H*1)
A	l0+8(FP),K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25483(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a3
A D,r0+24(FP)
c
a2:A$9426600,K;A$9125777,G;A$911,N;A$8874198,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;M Hp24(SB);T	a5;a3:S	D,D
A D,r0+24(FP)
c
a4:S	D,D
A D,r0+24(FP)
c
a5:T	a5;a6:T	a6

TEXT ·Fn25554(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),P;E-16(P),Q;A	Q,68a;A	Q,80(D);E	80(K),O;A	O,76a;A(O)(F*1),W;A	W,64a;A	Q,Y;A	W,(F)(Y*1);E	84(K),d;A(d)(F*1),d;E-12(P),Z;A	d,(F)(Z*1);E	126(K),Z;U(Z)(F*1),Z;E-4(P),H;l	F,H;E	8(W),N;E	12(W),Q;J	Z,Z;AS(H);A(F)(Q*1),Q;V$-2,Q;C	Q,Q;A(F)(N*1),Z;j	Q,$25;AU	ce;AR ·Fn25554_jt138(SB),H;T(H)(Q*8);f$0x0F;f$0x1F;f$0x80;r$0x6BEDEB23;f$0x0F;f$0x1F;f$0x80;r$0x941214DC;T a0;f$0x0F;f$0x1F;f$0x80;r$0x6BE5ACB5;f$0x0F;f$0x1F;f$0x80;r$0x941A534A;T a1;f$0x0F;f$0x1F;f$0x80;r$0x7A0D2039;f$0x0F;f$0x1F;f$0x80;r$0x85F2DFC6;T a3;f$0x0F;f$0x1F;f$0x80;r$0x6170BA63;f$0x0F;f$0x1F;f$0x80;r$0x9E8F459C;T a9;f$0x0F;f$0x1F;f$0x80;r$0x97B94F8B;f$0x0F;f$0x1F;f$0x80;r$0x6846B074;T ac;f$0x0F;f$0x1F;f$0x80;r$0x789B96F7;f$0x0F;f$0x1F;f$0x80;r$0x87646908;T ag;f$0x0F;f$0x1F;f$0x80;r$0x654357C0;f$0x0F;f$0x1F;f$0x80;r$0x9ABCA83F;T an;f$0x0F;f$0x1F;f$0x80;r$0x74DC81C0;f$0x0F;f$0x1F;f$0x80;r$0x8B237E3F;T ar;f$0x0F;f$0x1F;f$0x80;r$0x521CD82E;f$0x0F;f$0x1F;f$0x80;r$0xADE327D1;T as;f$0x0F;f$0x1F;f$0x80;r$0x3C4115E8;f$0x0F;f$0x1F;f$0x80;r$0xC3BEEA17;T b1;f$0x0F;f$0x1F;f$0x80;r$0x4BC05475;f$0x0F;f$0x1F;f$0x80;r$0xB43FAB8A;T b3;f$0x0F;f$0x1F;f$0x80;r$0x2E04DBD6;f$0x0F;f$0x1F;f$0x80;r$0xD1FB2429;T b7;f$0x0F;f$0x1F;f$0x80;r$0x6459ACA7;f$0x0F;f$0x1F;f$0x80;r$0x9BA65358;T bj;f$0x0F;f$0x1F;f$0x80;r$0x53AAEF96;f$0x0F;f$0x1F;f$0x80;r$0xAC551069;T bn;f$0x0F;f$0x1F;f$0x80;r$0x45668661;f$0x0F;f$0x1F;f$0x80;r$0xBA99799E;T br;f$0x0F;f$0x1F;f$0x80;r$0x58ECEFA9;f$0x0F;f$0x1F;f$0x80;r$0xA7131056;T bz;f$0x0F;f$0x1F;f$0x80;r$0x753E6331;f$0x0F;f$0x1F;f$0x80;r$0x8AC19CCE;T c3;f$0x0F;f$0x1F;f$0x80;r$0x7A3B3B1B;f$0x0F;f$0x1F;f$0x80;r$0x85C4C4E4;T c5;f$0x0F;f$0x1F;f$0x80;r$0xB31167DC;f$0x0F;f$0x1F;f$0x80;r$0x4CEE9823;T ce;f$0x0F;f$0x1F;f$0x80;r$0x953914BC;f$0x0F;f$0x1F;f$0x80;r$0x6AC6EB43;T ca;f$0x0F;f$0x1F;f$0x80;r$0x916987C2;f$0x0F;f$0x1F;f$0x80;r$0x6E96783D;T cc;a0:E	1(Z),Q;U(Q)(F*1),Q;I	Q,$101;R	ce;A	Z,Q;U(F)(Q*1),Q;I	Q,$116;R	ce;A$61,H;T	cf;a1:E	2(Z),Q;U(Q)(F*1),Q;I	Q,$97;R	a2;A	Z,Q;n(F)(Q*1),Q;I	Q,$26998;R	ce;A$59,H;T	cf;a2:I	Q,$101;R	ce;A	Z,Q;n(F)(Q*1),Q;I	Q,$26465;R	ce;A$20,H;T	cf;a3:E	3(Z),Q;U(Q)(F*1),Q;E-101(Q),H;I	H,$6;AZ	a6;I	Q,$101;R	a4;A	Z,Q;n(F)(Q*1),Q;V$2,Z;A	Z,Z;U(F)(Z*1),Z;S$24932,Q;S$116,Z;AG	Q,Z;J	Z,Z;R	ce;A$32,H;T	cf;a4:I	Q,$103;R	a5;A	Z,Q;n(F)(Q*1),Q;V$2,Z;A	Z,Z;U(F)(Z*1),Z;S$29797,Q;S$97,Z;AG	Q,Z;J	Z,Z;R	ce;A$33,H;T	cf;a5:I	Q,$107;R	ce;A	Z,Q;n(F)(Q*1),Q;V$2,Z;A	Z,Z;U(F)(Z*1),Z;S$26988,Q;S$110,Z;AG	Q,Z;J	Z,Z;R	ce;A$44,H;T	cf;a6:I	Q,$109;R	a7;A	Z,Q;n(F)(Q*1),Q;V$2,Z;A	Z,Z;U(F)(Z*1),Z;S$29286,Q;S$111,Z;AG	Q,Z;J	Z,Z;R	ce;A$36,H;T	cf;a7:I	Q,$116;R	a8;A	Z,Q;n(F)(Q*1),Q;V$2,Z;A	Z,Z;U(F)(Z*1),Z;S$28520,Q;S$115,Z;AG	Q,Z;J	Z,Z;R	ce;A$37,H;T	cf;a8:I	Q,$121;R	ce;A	Z,Q;n(F)(Q*1),Q;V$2,Z;A	Z,Z;U(F)(Z*1),Z;S$24950,Q;S$114,Z;AG	Q,Z;J	Z,Z;R	ce;A$58,H;T	cf;a9:E	4(Z),Q;U(Q)(F*1),Q;I	Q,$101;R	aa;A	Z,Q;A(F)(Q*1),Q;I	Q,$1735287154;R	ce;A$49,H;T	cf;aa:I	Q,$104;R	ab;A	Z,Q;A(F)(Q*1),Q;I	Q,$1952542778;R	ce;A$3,H;T	cf;ab:I	Q,$119;R	ce;A	Z,Q;A(F)(Q*1),Q;I	Q,$1869376609;R	ce;A$21,H;T	cf;ac:E	5(Z),Q;U(Q)(F*1),Q;I	Q,$101;R	ad;A	Z,Q;A(F)(Q*1),Q;V$4,Z;A	Z,Z;U(F)(Z*1),Z;S$1802465123,Q;S$105,Z;AG	Q,Z;J	Z,Z;R	ce;A$31,H;T	cf;ad:I	Q,$114;R	ae;A	Z,Q;A(F)(Q*1),Q;V$4,Z;A	Z,Z;U(F)(Z*1),Z;S$1987208563,Q;S$101,Z;AG	Q,Z;J	Z,Z;R	ce;A$53,H;T	cf;ae:I	Q,$116;R	ce;A	Z,Q;A(F)(Q*1),Q;V$4,Z;A	Z,Z;U(F)(Z*1),Z;A	Q,H;S$1701012321,Q;A	Z,N;S$112,Z;AG	Q,Z;J	Z,Z;R	af;A$18,H;T	cf;af:S$1701869669,H;S$99,N;AG	H,N;J	N,N;R	ce;A$34,H;T	cf;ag:E	6(Z),Q;U(Q)(F*1),Q;E-100(Q),H;I	H,$1;AZ	aj;I	Q,$100;R	ah;A	Z,Q;A(F)(Q*1),Q;V$4,Z;A	Z,Z;n(F)(Z*1),Z;S$1952804154,Q;S$28520,Z;AG	Z,Q;J	Q,Q;R	ce;A$1,H;T	cf;ah:I	Q,$101;R	ce;A	Z,Q;A(F)(Q*1),Q;V$4,Z;A	Z,Z;n(F)(Z*1),Z;A	Q,H;S$1751348026,Q;A	Z,N;S$28005,Z;AG	Q,Z;J	Z,Z;R	ai;A$5,H;T	cf;ai:S$1919381621,H;S$25697,N;AG	H,N;J	N,N;R	ce;A$65,H;T	cf;aj:I	Q,$104;R	ak;A	Z,Q;A(F)(Q*1),Q;V$4,Z;A	Z,Z;n(F)(Z*1),Z;S$1919313266,Q;S$29541,Z;AG	Q,Z;J	Z,Z;R	ce;A$51,H;T	cf;ak:I	Q,$114;R	al;A	Z,Q;A(F)(Q*1),Q;V$4,Z;A	Z,Z;n(F)(Z*1),Z;S$1701209458,Q;S$25970,Z;AG	Z,Q;J	Q,Q;R	ce;A$50,H;T	cf;al:I	Q,$115;R	ce;A	Z,Q;A(F)(Q*1),Q;V$4,Z;A	Z,Z;n(F)(Z*1),Z;A	Q,H;S$1635021626,Q;A	Z,N;S$30068,Z;AG	Q,Z;J	Z,Z;R	am;A$7,H;T	cf;am:S$1768978533,H;S$25970,N;AG	N,H;J	H,H;R	ce;A$35,H;T	cf;an:E	7(Z),Q;U(Q)(F*1),Q;E-101(Q),H;I	H,$3;AZ	ap;I	Q,$101;R	ao;A	Z,Q;A(F)(Q*1),Q;V$3,Z;A	Z,Z;A(F)(Z*1),Z;S$1915577961,Q;S$1735287154,Z;AG	Q,Z;J	Z,Z;R	ce;A$41,H;T	cf;ao:I	Q,$104;R	ce;A	Z,Q;A(F)(Q*1),Q;V$3,Z;A	Z,Z;A(F)(Z*1),Z;S$1831691881,Q;S$1668571501,Z;AG	Q,Z;J	Z,Z;R	ce;A$38,H;T	cf;ap:I	Q,$110;R	aq;A	Z,Q;A(F)(Q*1),Q;V$3,Z;A	Z,Z;A(F)(Z*1),Z;S$1633906540,Q;S$1869182049,Z;AG	Q,Z;J	Z,Z;R	ce;A$45,H;T	cf;aq:I	Q,$121;R	ce;A	Z,Q;A(F)(Q*1),Q;V$3,Z;A	Z,Z;A(F)(Z*1),Z;S$1869181552,Q;S$1953067631,Z;AG	Q,Z;J	Z,Z;R	ce;A$67,H;T	cf;ar:E	8(Z),Q;U(F)(Q*1),Q;I	Q,$108;R	ce;A	Z,Q;B(F)(Q*1),Q;B$8026381506781016122,Z;j	Q,Z;R	ce;A$66,H;T	cf;as:E	9(Z),Q;U(Q)(F*1),Q;E-101(Q),H;I	H,$9;AZ	ax;I	Q,$101;R	av;A	Z,Q;B(F)(Q*1),Q;V$8,Z;A	Z,Z;U(F)(Z*1),Z;A	O,H;B$7596553519254300011,O;AH	Q,O;B	Z,N;AH$118,Z;Ak	O,Z;AA	Z,Z;R	at;A	H,O;A$63,H;T	cf;at:B$7741528756228220275,O;AH	Q,O;AH$105,N;Ak	O,N;AA	N,N;X	au;A	H,O;T	ce;au:A	H,O;A$54,H;T	cf;av:I	Q,$110;R	ce;A	Z,Q;V$8,Z;A	Z,Z;U(F)(Z*1),Z;A	O,H;B$7598807758576447331,O;AH(F)(Q*1),O;AH$111,Z;Ak	O,Z;AA	Z,Z;X	aw;A	H,O;T	ce;aw:A	H,O;A$62,H;T	cf;ax:I	Q,$116;R	az;A	Z,Q;V$8,Z;A	Z,Z;U(F)(Z*1),Z;A	O,H;B$7306915768252593013,O;AH(F)(Q*1),O;AH$110,Z;Ak	O,Z;AA	Z,Z;X	ay;A	H,O;T	ce;ay:A	H,O;A$57,H;T	cf;az:I	Q,$121;R	ce;A	Z,Q;V$8,Z;A	Z,Z;U(F)(Z*1),Z;A	O,H;B$7598258015748579642,O;AH(F)(Q*1),O;AH$116,Z;Ak	O,Z;AA	Z,Z;X	b0;A	H,O;T	ce;b0:A	H,O;S	H,H;T	cf;b1:E	10(Z),Q;U(Q)(F*1),Q;I	Q,$114;R	ce;A	Z,Q;V$8,Z;A	Z,Z;n(F)(Z*1),Z;A	O,H;B$7377227664244106610,O;AH(F)(Q*1),O;AH$25972,Z;Ak	O,Z;AA	Z,Z;X	b2;A	H,O;T	ce;b2:A	H,O;A$52,H;T	cf;b3:E	11(Z),Q;U(Q)(F*1),Q;I	Q,$101;R	b5;A	Z,Q;B(F)(Q*1),Q;V$3,Z;A	Z,Z;A	O,H;B$3275364211029340003,O;AH	Q,O;B$8104636743005660532,Q;AH(F)(Z*1),Q;Ak	O,Q;AA	Q,Q;X	b4;A	H,O;T	ce;b4:A	H,O;A$30,H;T	cf;b5:I	Q,$115;R	ce;A	Z,Q;V$3,Z;A	Z,Z;A	O,H;B$8607064322498650477,O;AH(F)(Q*1),O;B$7237954716786714157,Q;AH(F)(Z*1),Q;Ak	O,Q;AA	Q,Q;X	b6;A	H,O;T	ce;b6:A	H,O;A$46,H;T	cf;b7:E	12(Z),Q;U(F)(Q*1),Q;E-100(Q),H;I	H,$4;AZ	bd;I	Q,$100;R	b9;A	Z,Q;V$8,Z;A	Z,Z;A(F)(Z*1),Z;A	O,H;B$7237123168202350956,O;AH(F)(Q*1),O;AH$1701406313,Z;Ak	O,Z;AA	Z,Z;X	b8;A	H,O;T	ce;b8:A	H,O;A$43,H;T	cf;b9:I	Q,$101;R	bb;A	Z,Q;B(F)(Q*1),Q;V$8,Z;A	Z,Z;A(F)(Z*1),Z;A	O,H;B$3275364211029340003,O;AH	Q,O;AH$1735287154,Z;Ak	O,Z;AA	Z,Z;X	ba;A	H,O;T	ce;ba:A	H,O;A$29,H;T	cf;bb:I	Q,$104;R	ce;A	Z,Q;V$8,Z;A	Z,Z;A(F)(Z*1),Z;A	O,H;B$3271142129223427689,O;AH(F)(Q*1),O;AH$1668571501,Z;Ak	O,Z;AA	Z,Z;X	bc;A	H,O;T	ce;bc:A	H,O;A$40,H;T	cf;bd:I	Q,$108;R	bf;A	Z,Q;V$8,Z;A	Z,Z;A(F)(Z*1),Z;A	O,H;B$8026308874470646115,O;AH(F)(Q*1),O;AH$1869771886,Z;Ak	O,Z;AA	Z,Z;X	be;A	H,O;T	ce;be:A	H,O;A$23,H;T	cf;bf:I	Q,$110;R	bh;A	Z,Q;V$8,Z;A	Z,Z;A(F)(Z*1),Z;A	O,H;B$8820707168001226081,O;AH(F)(Q*1),O;AH$1869182049,Z;Ak	O,Z;AA	Z,Z;X	bg;A	H,O;T	ce;bg:A	H,O;A$22,H;T	cf;bh:I	Q,$115;R	ce;A	Z,Q;V$8,Z;A	Z,Z;A(F)(Z*1),Z;A	O,H;B$8227360120361935713,O;AH(F)(Q*1),O;AH$1701277281,Z;Ak	O,Z;AA	Z,Z;X	bi;A	H,O;T	ce;bi:A	H,O;A$17,H;T	cf;bj:E	13(Z),Q;U(Q)(F*1),Q;I	Q,$104;R	bl;A	Z,Q;B(F)(Q*1),Q;V$5,Z;A	Z,Z;A	O,H;B$3275364211029340003,O;AH	Q,O;B$8387794212886508654,Q;AH(F)(Z*1),Q;Ak	O,Q;AA	Q,Q;X	bk;A	H,O;T	ce;bk:A	H,O;A$27,H;T	cf;bl:I	Q,$116;R	ce;A	Z,Q;V$5,Z;A	Z,Z;A	O,H;B$7146496209793016673,O;AH(F)(Q*1),O;B$7310312382841171316,Q;AH(F)(Z*1),Q;Ak	O,Q;AA	Q,Q;X	bm;A	H,O;T	ce;bm:A	H,O;A$14,H;T	cf;bn:E	14(Z),Q;U(Q)(F*1),Q;I	Q,$101;R	bp;A	Z,Q;V$6,Z;A	Z,Z;B(F)(Z*1),Z;A	O,H;B$7795014556134368097,O;AH(F)(Q*1),O;B$7449364345741470765,Q;AH	Z,Q;Ak	Q,O;AA	O,O;X	bo;A	H,O;T	ce;bo:A	H,O;A$16,H;T	cf;bp:I	Q,$103;R	ce;A	Z,Q;V$6,Z;A	Z,Z;B(F)(Z*1),Z;A	O,H;B$7290611397868872545,O;AH(F)(Q*1),O;B$7956000646299018541,Q;AH	Z,Q;Ak	Q,O;AA	O,O;X	bq;A	H,O;T	ce;bq:A	H,O;A$15,H;T	cf;br:E	15(Z),Q;U(Q)(F*1),Q;I	Q,$101;R	bu;A	Z,Q;B(F)(Q*1),Q;V$7,Z;A	Z,Z;B(F)(Z*1),Z;A	O,H;B$3275364211029340003,O;AH	Q,O;A	W,N;B$7449364345741470765,W;AH	Z,W;Ak	O,W;AA	W,W;R	bs;A	H,O;A	N,W;A$26,H;T	cf;bs:B$7526769937478023031,O;AH	Q,O;B$8386093285716682088,Q;AH	Z,Q;Ak	O,Q;AA	Q,Q;X	bt;A	H,O;A	N,W;T	ce;bt:A	H,O;A	N,W;A$60,H;T	cf;bu:I	Q,$103;R	bw;A	Z,Q;B(F)(Q*1),Q;V$7,Z;A	Z,Z;B(F)(Z*1),Z;A	O,H;B$3275364211029340003,O;AH	Q,O;B$7956000646299018541,Q;AH	Z,Q;Ak	O,Q;AA	Q,Q;X	bv;A	H,O;T	ce;bv:A	H,O;A$25,H;T	cf;bw:I	Q,$110;R	ce;A	Z,Q;B(F)(Q*1),Q;V$7,Z;A	Z,Z;B(F)(Z*1),Z;A	O,H;B$3275364211029340003,O;AH	Q,O;A	W,N;B$8028075772393516077,W;AH	Z,W;Ak	O,W;AA	W,W;R	bx;A	H,O;A	N,W;A$28,H;T	cf;bx:B$8026308960639218288,O;AH	Q,O;B$8028075781016940143,Q;AH	Z,Q;Ak	O,Q;AA	Q,Q;X	by;A	H,O;A	N,W;T	ce;by:A	H,O;A	N,W;A$64,H;T	cf;bz:E	16(Z),Q;U(Q)(F*1),Q;I	Q,$101;R	c1;A	Z,Q;V$8,Z;A	Z,Z;A	O,H;B$7379539894159107689,O;AH(F)(Q*1),O;B$7164780000596747625,Q;AH(F)(Z*1),Q;Ak	O,Q;AA	Q,Q;X	c0;A	H,O;T	ce;c0:A	H,O;A$39,H;T	cf;c1:I	Q,$103;R	ce;A	Z,Q;V$8,Z;A	Z,Z;B(F)(Z*1),Z;A	O,H;B$8243107338930713204,O;AH(F)(Q*1),O;B$7956000646299018541,Q;AH	Z,Q;Ak	Q,O;AA	O,O;X	c2;A	H,O;T	ce;c2:A	H,O;A$56,H;T	cf;c3:E	17(Z),Q;U(Q)(F*1),Q;I	Q,$101;R	ce;A	Z,Q;B(F)(Q*1),Q;E	8(Z),H;A	H,H;V$16,Z;A	Z,Z;U(F)(Z*1),Z;A	O,N;B$8458091574913364592,O;AH	Q,O;B$7017568593162627188,Q;AH(F)(H*1),Q;Ak	O,Q;AH$116,Z;Ak	Z,Q;AA	Q,Q;X	c4;A	N,O;T	ce;c4:A	N,O;A$47,H;T	cf;c5:E	18(Z),Q;U(Q)(F*1),Q;I	Q,$101;R	c7;A	Z,Q;E	8(Z),H;A	H,H;V$16,Z;A	Z,Z;n(F)(Z*1),Z;A	O,N;B$7237123447387416169,O;AH(F)(Q*1),O;B$7598466905525544553,Q;AH(F)(H*1),Q;Ak	O,Q;AH$25454,Z;Ak	Q,Z;AA	Z,Z;X	c6;A	N,O;T	ce;c6:A	N,O;A$42,H;T	cf;c7:I	Q,$110;R	ce;A	Z,Q;B(F)(Q*1),Q;E	8(Z),H;A	H,H;B(F)(H*1),H;V$16,Z;A	Z,Z;n(F)(Z*1),Z;A	O,N;B$3275364211029340003,O;AH	Q,O;B$8388362703419435364,W;AH	H,W;Ak	O,W;AH$28521,Z;Ak	Z,W;AA	W,W;R	c8;A	N,O;A	64a,W;A$24,H;T	cf;c8:B$8458091574913364592,O;AH	Q,O;B$8386118574450632820,Q;AH	H,Q;Ak	O,Q;Ak	Z,Q;AA	Q,Q;X	c9;A	N,O;A	64a,W;T	ce;c9:A	N,O;A	64a,W;A$48,H;T	cf;ca:E	24(Z),Q;U(Q)(F*1),Q;I	Q,$121;R	ce;A	Z,Q;E	8(Z),H;A	H,H;V$16,Z;A	Z,Z;A	O,N;B$8371475252671313011,O;AH(F)(Q*1),O;B$8390891584508289394,Q;AH(F)(H*1),Q;Ak	O,Q;B$8388361629458592557,O;AH(F)(Z*1),O;Ak	O,Q;AA	Q,Q;X	cb;A	N,O;T	ce;cb:A	N,O;A$55,H;T	cf;cc:E	26(Z),Q;U(Q)(F*1),Q;I	Q,$110;R	ce;A	Z,Q;E	8(Z),H;A	H,H;E	16(Z),N;A	N,N;V$24,Z;A	Z,Z;n(Z)(F*1),Z;B$7146495123166290785,O;AH(F)(Q*1),O;B$7002372221548392047,Q;AH(F)(H*1),Q;Ak	O,Q;B$7598257762395450476,O;AH(F)(N*1),O;AH$26983,Z;Ak	O,Z;Ak	Z,Q;AA	Q,Q;X	cd;A	76a,O;T	ce;cd:A	76a,O;A$19,H;T	cf;ce:A$-1,H;cf:E-8(P),Q;A	H,(F)(Q*1);E	125(K),Z;U(Z)(F*1),Z;J	Z,Z;X	ch
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	P,56a;B	Y,80a;A	d,60a;A	Q,72a;A	68a,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn25551(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	cj;J	D,D;X	cg;A	56a,P;A	D,G;B	F,D;T	ci;cg:B	32(F),G;B	F,D
A	l0+8(FP),K
A	56a,P;A	72a,Q;A	76a,O;A	64a,W;B	80a,Y;A	60a,d;B	G,F
A	l1+12(FP),G
ch:B(F)(Q*1),H;E	8(G),N;B	H,(F)(N*1);B(F)(Y*1),H;A	G,G;B	H,(F)(G*1);E	92(K),G;A	d,(F)(G*1);E	88(K),G;A	W,(F)(G*1);B$0,(F)(O*1);S	G,G;ci:A	P,80(D);A	G,D
A D,r0+16(FP)
c
cj:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn25652(SB),$104-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
A	80(D),K;A	K,76a;E-80(K),G;A	Q,F;l	32(D),F;A	G,80(D);V$-68,K;A	K,92a;A(F),G;A	G,72a;B D,(g);A K,8a;M ·gcasmFwdFn25628(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;J	D,D;R	a0;B	G,F;A$-1,G;T	a6;a0:
A	l3+20(FP),F
J	F,F;AV	a3;B	32(G),Q
A	l4+24(FP),D
T	a2;a1:B	32(F),Q;AP	H;A	84a,D;V$8,D;B	F,G;A	H,F;a2:A	D,84a;A	F,80a;A	D,F;A(F)(Q*1),F;E	4(D),H;A	H,H;A(H)(Q*1),N;B	G,D;A	92a,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn25624(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a5;A	80a,H;I	H,$1;R	a1;B	F,G;a3:A	76a,F;V$-64,F;A	F,88a;B	G,D;A	92a,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25625(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a4;A$-1,G;T	a6;a4:B	F,D
A	l0+8(FP),K
A	72a,G;A	88a,N;A$64,H
A	l1+12(FP),P
A	l2+16(FP),Q
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn25621(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;A$0,G;A$-1,K;u	K,G;T	a6;a5:A$-1,G;a6:A	76a,K;A	K,80(F);A	G,D
A D,r0+32(FP)
c
a7:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn25655(SB),$104-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
A	80(D),K;A	K,76a;E-48(K),G;A	Q,F;l	32(D),F;A	G,80(D);V$-36,K;A	K,92a;A(F),G;A	G,72a;B D,(g);A K,8a;M ·gcasmFwdFn25626(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;J	D,D;R	a0;B	G,F;A$-1,G;T	a6;a0:
A	l3+20(FP),F
J	F,F;AV	a3;B	32(G),Q
A	l4+24(FP),D
T	a2;a1:B	32(F),Q;AP	H;A	84a,D;V$8,D;B	F,G;A	H,F;a2:A	D,84a;A	F,80a;A	D,F;A(F)(Q*1),F;E	4(D),H;A	H,H;A(H)(Q*1),N;B	G,D;A	92a,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn25624(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a5;A	80a,H;I	H,$1;R	a1;B	F,G;a3:A	76a,F;V$-32,F;A	F,88a;B	G,D;A	92a,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25625(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a4;A$-1,G;T	a6;a4:B	F,D
A	l0+8(FP),K
A	72a,G;A	88a,N;A$32,H
A	l1+12(FP),P
A	l2+16(FP),Q
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn25621(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;A$0,G;A$-1,K;u	K,G;T	a6;a5:A$-1,G;a6:A	76a,K;A	K,80(F);A	G,D
A D,r0+32(FP)
c
a7:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn25657(SB),$104-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
A	80(D),K;A	K,76a;E-48(K),G;A	Q,F;l	32(D),F;A	G,80(D);V$-36,K;A	K,92a;A(F),G;A	G,72a;B D,(g);A K,8a;M ·gcasmFwdFn25623(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;J	D,D;R	a0;B	G,F;A$-1,G;T	a6;a0:
A	l3+20(FP),F
J	F,F;AV	a3;B	32(G),Q
A	l4+24(FP),D
T	a2;a1:B	32(F),Q;AP	H;A	84a,D;V$8,D;B	F,G;A	H,F;a2:A	D,84a;A	F,80a;A	D,F;A(F)(Q*1),F;E	4(D),H;A	H,H;A(H)(Q*1),N;B	G,D;A	92a,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn25624(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a5;A	80a,H;I	H,$1;R	a1;B	F,G;a3:A	76a,F;V$-32,F;A	F,88a;B	G,D;A	92a,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25625(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a4;A$-1,G;T	a6;a4:B	F,D
A	l0+8(FP),K
A	72a,G;A	88a,N;A$20,H
A	l1+12(FP),P
A	l2+16(FP),Q
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn25621(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;A$0,G;A$-1,K;u	K,G;T	a6;a5:A$-1,G;a6:A	76a,K;A	K,80(F);A	G,D
A D,r0+32(FP)
c
a7:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn25956(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;J	N,N;X	a4;E	4(K),H;A(F)(H*1),P;I	P,N;R	a0;A	K,H;A(F)(H*1),F;T	a2;a0:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,52a;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn38022(SB);C 16a,D;J	D,D;X	a3;A	D,48a
B	m+0(FP),F
B	32(F),H;A	52a,P;A(P)(H*1),Q;J	Q,Q;X	a1;B	H,64a
A	l0+8(FP),P
A	P,P;A(P)(H*1),G
A	l2+16(FP),N
I	N,Q;A	N,H;Ag	Q,H;A	D,K;A	H,N;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),F
B	64a,H;a1:
A	l0+8(FP),G
A	G,G;B	G,56a;A(G)(H*1),K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	52a,F
A	l2+16(FP),N
A	N,(G)(F*1);B	56a,F;A	48a,H;A	H,(G)(F*1)
A	l1+12(FP),G
A	H,F;a2:A	F,K;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);S	D,D
A D,r0+24(FP)
c
a3:A$26,D
A D,r0+24(FP)
c
a4:A	K,G;B	G,56a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;B	56a,F;B$0,(G)(F*1);S	D,D
A D,r0+24(FP)
c

TEXT ·Fn25961(SB),$200-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;A	K,F;A(F)(G*1),F;J	F,F;X	a0;A	F,100a;E	8(F),H;A(H)(G*1),N;J	N,N;X	aw;A	H,172a;S	N,N;T	b5;a0:E	12(K),F;A	F,172a;A(G)(F*1),H;E	4(K),N;J	H,H;X	a1;A	N,80a;A$68,H;S	P,P;T	a7;a1:A	N,H;A(G)(H*1),N;J	N,N;X	a2;B	H,176a;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	172a,F
A	l0+8(FP),K
B	176a,H;a2:B$0,(G)(F*1);B$0,(G)(H*1);B D,(g);A K,8a;M ·gcasmFwdFn25962(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),G
A	l0+8(FP),K
E	20(K),F;A	F,F;A(F)(G*1),H;J	H,H;X	a3;B	F,176a;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	176a,F
A	l0+8(FP),K
a3:E	28(K),H;B$0,(G)(H*1);B$0,(G)(F*1);E	276(K),F;A	F,F;A(G)(F*1),H;J	H,H;X	a4;B	F,176a;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;B	176a,F
A	l0+8(FP),K
a4:E	284(K),H;B$0,(G)(H*1);B$0,(G)(F*1);B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
c
a5:
c
a6:V$72,H;a7:A	P,140a;A	H,60a;A	N,Q;A(G)(Q*1),Q;E(H)(Q*1),O;E-4(O),O;A	O,O;A(G)(O*1),O;V	H,Q;J	O,O;X	a9;A	Q,136a;A	O,92a;A	O,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
B	32(D),G;A	92a,K;E	24(K),F;A(F)(G*1),H;E	16(K),N;J	H,H;X	a8;A	N,132a;A	F,168a;S	H,H;T	ar;a8:A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	92a,K;V$32,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	92a,K;V$48,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	92a,K;V$64,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	92a,K;V$80,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
A	92a,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	172a,F
A	l0+8(FP),K
A	60a,H;A	80a,N;A	140a,P;A	136a,Q;a9:A	Q,Q;A(G)(Q*1),Q;J	Q,Q;X	aa;A	Q,96a;E	8(Q),O;A(G)(O*1),W;J	W,W;X	ab;A	O,168a;S	W,W;T	ak;aa:q	P;A(G)(F*1),Q;I	Q,P;AU	a6;T	a1;ab:A	Q,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
B	32(D),G;A	96a,K;E	24(K),F;A(F)(G*1),H;E	16(K),N;J	H,H;X	ac;A	N,112a;A	F,168a;A$24,P;S	Q,Q;T	ah;ac:A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	96a,K;V$32,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn25955(SB);A	96a,K;V$64,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
B	32(D),G;A	96a,K;E	56(K),F;A(F)(G*1),H;J	H,H;X	ad;A	F,168a;A$8,H;S	N,N;T	af;ad:V$48,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
A	96a,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	172a,F
A	l0+8(FP),K
A	60a,H;A	80a,N;A	140a,P;T	aa;ae:A	36a,P;V$24,P;A	96a,K;A	P,H;A	F,N;af:A	N,104a;A	H,36a;E	48(K),F;A(G)(F*1),G;E(G)(H*1),K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
B	32(D),G;A	104a,F;q	F;A	168a,H;A(H)(G*1),N;I	N,F;AU	ae;A	96a,K;T	ad;ag:V$72,P;ah:A	N,O;A(G)(O*1),O;E(P)(O*1),W;E-20(W),W;A	W,W;A(G)(W*1),W;V	P,O;J	W,W;X	ai;A	Q,108a;A	P,40a;A	O,K;B D,(g);A K,8a;M ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	168a,F;A(F)(G*1),H;A	96a,K;A	112a,N;A	40a,P;A	108a,Q;ai:q	Q;I	H,Q;AU	ag;T	ac;aj:
A	l0+8(FP),K
A	60a,H;A	80a,N;A	140a,P;A	96a,Q;A	168a,O;A	F,W;A	172a,F;ak:A	W,48a;A	Q,Y;A(G)(Y*1),Y;E(Y)(W*4),Y;A	Y,Y;A(G)(Y*1),Y;A	Y,84a;E	100(Y),d;A(G)(d*1),Z;E	92(Y),K;J	Z,Z;X	al;A	K,120a;A	d,164a;B	D,184a;A$24,D;A	D,44a;S	D,D;A	D,116a;B	184a,D;T	ao;al:B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	84a,K;V$108,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	84a,K;E	132(K),G
B	m+0(FP),D
l	32(D),G;I(G),$0;X	am;V$124,K;B D,(g);A K,8a;M ·gcasmFwdFn25955(SB)
B	m+0(FP),D
A	84a,K;am:B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	48a,F;q	F;A	168a,H;A(H)(G*1),N;I	N,F;AU	aj;A	96a,Q;T	ab;an:V$72,H;A	80a,N;A	H,44a;A	F,116a;A	172a,F;A	60a,H;ao:A	K,N;A(G)(N*1),N;A	44a,H;E(H)(N*1),F;E-20(F),F;A	F,F;A(G)(F*1),F;V	H,N;J	F,F;X	ap;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	164a,F;A(F)(G*1),Z;A	120a,K;A	44a,H;A	140a,P;A	96a,Q;A	168a,O;A	48a,W;A	84a,Y;A	F,d;ap:A	116a,F;q	F;I	Z,F;AU	an;T	al;aq:A	92a,K;A	132a,N;A	F,H;A	168a,F;ar:A	H,56a;A	N,P;E(H)(H*4),Q;AC$2,Q;V(G)(P*1),Q;E	12(Q),P;A(G)(P*1),O;V$4,Q;J	O,O;X	as;A	Q,128a;A	P,164a;A$24,W;S	Y,Y;T	au;as:A	Q,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
B	32(D),G;A	56a,F;q	F;A	168a,H;A(H)(G*1),N;I	N,F;AU	aq;A	132a,N;T	a8;at:V$72,W;au:A	Q,d;A(G)(d*1),d;E(W)(d*1),Z;E-20(Z),Z;A	Z,Z;A(G)(Z*1),Z;V	W,d;J	Z,Z;X	av;A	Y,124a;A	W,52a;A	d,K;B D,(g);A K,8a;M ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	164a,F;A(F)(G*1),O;A	168a,F;A	92a,K;A	56a,H;A	132a,N;A	164a,P;A	128a,Q;A	52a,W;A	124a,Y;av:q	Y;I	O,Y;AU	at;T	as;aw:A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
B	32(D),G;A	100a,K;E	24(K),F;A(F)(G*1),H;E	16(K),N;J	H,H;X	ax;A	N,152a;A	F,172a;A$24,P;S	Q,Q;T	b2;ax:A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	100a,K;V$32,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn25955(SB);A	100a,K;V$64,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
B	32(D),G;A	100a,K;E	56(K),F;A(F)(G*1),H;J	H,H;X	ay;A	F,172a;A$8,H;S	N,N;T	b0;ay:V$48,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
A	100a,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),K
T	a0;az:A	64a,P;V$24,P;A	100a,K;A	P,H;A	F,N;b0:A	N,144a;A	H,64a;E	48(K),F;A(G)(F*1),G;E(G)(H*1),K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB)
B	m+0(FP),D
B	32(D),G;A	144a,F;q	F;A	172a,H;A(H)(G*1),N;I	N,F;AU	az;A	100a,K;T	ay;b1:V$72,P;b2:A	N,O;A(G)(O*1),O;E(P)(O*1),W;E-20(W),W;A	W,W;A(G)(W*1),W;V	P,O;J	W,W;X	b3;A	Q,148a;A	P,68a;A	O,K;B D,(g);A K,8a;M ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	172a,F;A(F)(G*1),H;A	100a,K;A	152a,N;A	68a,P;A	148a,Q;b3:q	Q;I	H,Q;AU	b1;T	ax;b4:
A	l0+8(FP),K
A	F,N;A	100a,F;b5:A	N,76a;A	F,P;A(G)(P*1),P;E(P)(N*4),P;A	P,P;A(G)(P*1),P;A	P,88a;E	100(P),Q;A(G)(Q*1),O;E	92(P),W;J	O,O;X	b6;A	W,160a;A	Q,168a;A$24,Y;S	d,d;T	b9;b6:A	W,K;B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	88a,K;V$108,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn26031(SB);A	88a,K;E	132(K),G
B	m+0(FP),D
l	32(D),G;I(G),$0;X	b7;V$124,K;B D,(g);A K,8a;M ·gcasmFwdFn25955(SB)
B	m+0(FP),D
A	88a,K;b7:B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	76a,F;q	F;A	172a,H;A(H)(G*1),N;I	N,F;AU	b4;A	100a,F;T	aw;b8:V$72,Y
A	l0+8(FP),K
b9:A	W,Z;A(G)(Z*1),Z;E(Y)(Z*1),K;E-20(K),K;A	K,K;A(G)(K*1),K;V	Y,Z;J	K,K;X	ba;A	d,156a;A	Y,72a;A	Z,K;B D,(g);A K,8a;M ·gcasmFwdFn25955(SB)
B	m+0(FP),D
B	32(D),G;A	168a,F;A(F)(G*1),O;A	100a,F;A	172a,H;A	76a,N;A	88a,P;A	168a,Q;A	160a,W;A	72a,Y;A	156a,d;ba:q	d;I	O,d;AU	b8;T	b6

TEXT ·Fn26025(SB),$112-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(K),H;A(H)(F*1),P;A	P,Q;Av	P;I	G,P;v	a0;A$26,K;T	ab;a0:
A	G,l1+12(FP)
A	H,76a;E(G)(Q*1),P;A	K,O;A(O)(F*1),W;E	4(W),Y;A(Y)(F*1),d;I	d,P;AB	a8;A	P,Q;s$1048575,P;E-1048576(P),Z;As	Z;J	P,P;A$0,P;u	Z,P;A	P,Z;Av	P;I	P,Q;AB	a1;A$26,K;T	ab;a1:E(Z)(Q*1),K;I	d,K;X	a6
B	D,m+0(FP)
B	O,88a;A	Y,72a;J	K,K;R	a2;S	K,K;S	N,N;T	a5;a2:A	W,68a;A	K,64a;B D,(g);A K,8a;M ·gcasmFwdFn25953(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;R	a3;B	G,D
A	l1+12(FP),G
A	76a,H;B	88a,O;A$26,K;T	a7;a3:A	72a,H;A(H)(F*1),P;J	P,P;R	a4;A	68a,W;A	64a,K;A	D,N;B	G,D;T	a5;a4:A	D,60a;B	F,96a;A	68a,H;A	H,H;A(H)(F*1),F;A	64a,N;I	P,N;A	N,H;BA	P,H;A	D,K;A	H,N;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A	68a,W;B	96a,F;A	64a,K;A	60a,N;a5:A	K,56a;A	N,52a;A	W,G;B	G,80a;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F;A	72a,G;A	56a,H;A	H,(F)(G*1);B	80a,G;A	52a,H;A	H,(F)(G*1)
A	l1+12(FP),G
A	76a,H;B	88a,O;a6:S	K,K;a7:J	K,K;R	ab;A(F)(O*1),W;A(F)(H*1),P;T	a9;a8:A	Q,P;a9:J	G,G;X	aa;B	F,96a;A	W,H;V(F)(H*1),P;A	P,K;A	G,N;S	G,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
A	l1+12(FP),G
B	96a,F;A	76a,H;aa:V	G,(F)(H*1);S	K,K;ab:A	K,D
A D,r0+16(FP)
c

TEXT ·Fn26051(SB),$128-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
B	32(D),F;A	80(D),Q;E-16(Q),O;A	O,80(D);E	88(N),O;U(O)(F*1),O;AD$0,O;AB	ag
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
J	P,P;X	a0;E	16(P),O;E	20(P),W;B$0,(F)(W*1);A	O,O;E	28(P),W;A	W,(F)(O*1);a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	Q,92a;V$-4,Q;A$8689029,G;S	N,N;A$-1,H;A	N,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn26018(SB);C 32a,D;J	D,D;R	af
B	m+0(FP),D
B	32(D),F
A	l2+16(FP),H
E	92(H),P
A	l0+8(FP),Q
E	4(Q),O;A	O,108a;A(O)(F*1),W;A(P)(F*1),K;I	W,$-5;v	a1;A$26,G;T	a5;a1:E	4(W),P;A	Q,Y;B	Y,112a;A(Y)(F*1),d;E	4(d),Z;A(F)(Z*1),Z;I	Z,P;AB	a4;A	P,Z;s$1048575,P;E-1048576(P),G;As	G;J	P,P;A$0,P;u	G,P;A	P,G;Av	P;I	P,Z;AB	a2;A$26,G;T	a5;a2:A	K,88a;E(W)(G*1),G;E	4(G),G;A	d,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25954(SB);C 16a,D;J	D,D;X	a3
B	m+0(FP),H
B	32(H),F
A	l2+16(FP),H
A	l0+8(FP),Q
A	108a,O;A	D,G
B	m+0(FP),D
T	a5;a3:
B	m+0(FP),D
A	88a,K;a4:B D,(g);A K,8a;M ·gcasmFwdFn2322(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;B	112a,H;A(H)(F*1),H;A(H)(F*1),H;A	108a,N;V(F)(N*1),H;A	H,H;A	D,(F)(H*1);V$4,(F)(N*1);B	G,D
A	l2+16(FP),H
A	l0+8(FP),Q
A	N,O;S	G,G;a5:J	G,G;R	ae;V$96,H;A(F)(O*1),P;A(F)(H*1),K;I	P,$-5;v	a6;A$26,G;T	aa;a6:E	4(P),H;A	Q,W;B	W,112a;A(F)(W*1),Y;E	4(Y),d;A(F)(d*1),d;I	d,H;AB	a9;A	H,d;s$1048575,H;E-1048576(H),Z;As	Z;J	H,H;A$0,H;u	Z,H;A	H,Z;Av	H;I	H,d;AB	a7;A$26,G;T	aa;a7:A	K,84a;E(P)(Z*1),G;E	4(G),G;A	Y,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn25954(SB);C 16a,D;J	D,D;X	a8
B	m+0(FP),H
B	32(H),F
A	l0+8(FP),Q
A	108a,O;A	D,G;B	H,D;T	aa;a8:
B	m+0(FP),D
A	84a,K;a9:B D,(g);A K,8a;M ·gcasmFwdFn2322(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;B	112a,H;A(H)(F*1),H;A(H)(F*1),H;A	108a,N;V(F)(N*1),H;A	H,H;A	D,(F)(H*1);V$4,(F)(N*1);B	G,D
A	l0+8(FP),Q
A	N,O;S	G,G;aa:J	G,G;R	ad;A	92a,H;E-4(H),P;A(F)(P*1),P;A(F)(O*1),K;t	P,K;I	K,$8;AB	ab
A	l4+24(FP),K
J	K,K;A$29,G;T	ac;ab:A	P,104a;B D,(g);A K,8a;M ·gcasmFwdFn2322(SB);C 16a,D
B	m+0(FP),G
B	32(G),F
A	l0+8(FP),H
A	H,H;A(H)(F*1),H;A(H)(F*1),H;A	104a,N;V	N,H;A	H,H;A	D,(F)(H*1)
A	l4+24(FP),K
J	K,K;B	G,D;A	92a,H;A$0,G;ac:X	ai;J	G,G;R	ai;E	20(K),P;E	8(K),Q;A(F)(Q*1),Q;A(F)(P*1),N;A	N,76a;J	Q,Q;X	ak;A	K,P;A(F)(P*1),P;T	at;ad:A	92a,Q;T	ah;ae:A	92a,Q;T	ah;af:A	92a,Q;A	D,G
B	m+0(FP),D
T	ah;ag:S	G,G;ah:A	Q,80(D);A	G,D
A D,r0+32(FP)
c
ai:J	G,G;X	aj;A	H,Q;T	ah;aj:A	H,Q;T	ag;ak:B D,(g);A K,8a;M ·gcasmFwdFn26029(SB);C 16a,D;J	D,D;R	al
B	m+0(FP),F
A$26,D;T	ar;al:
B	m+0(FP),F
B	32(F),H
A	l4+24(FP),P
E	36(P),Q;U(Q)(H*1),O;I	O,$126;v	am;A$24,D;T	ar;am:E	8(D),W;A	76a,N;A	N,(H)(W*1);q	O;A	D,W;B	W,112a;z	R10B,(H)(W*1);z	R10B,(H)(Q*1)
A	l1+12(FP),K
E	4(K),Q;A(Q)(H*1),Q;E	4(D),O;A	Q,(H)(O*1);V$28,P;A(P)(H*1),G;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn26017(SB);C 24a,D;J	D,D;X	an
B	m+0(FP),G
T	aq;an:
B	m+0(FP),D
B	32(D),G;B	112a,F;U(F)(G*1),G;ao:A	G,96a
A	l3+20(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn26029(SB);C 16a,D;J	D,D;R	ap
B	m+0(FP),F
A$26,D;T	ar;ap:
B	m+0(FP),G
B	32(G),F;E	4(D),K;A$0,(F)(K*1);A	D,K;A	96a,H;z	SIB,(F)(K*1);S	D,D;aq:B	G,F;ar:A	92a,H;A	D,G;B	F,D;T	ai;as:AP	Q;V$12,P;at:E	8(P),O;A	O,O;A(F)(O*1),O;I	O,N;R	au;A	P,80a;A	Q,100a
A	l1+12(FP),H
A	H,H;A(F)(H*1),H;A(F)(H*1),H;V$4,P;A	P,P;E	28(K),Q;A(F)(Q*1),G;V(F)(P*1),H;A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	av;B	F,D
A	l4+24(FP),K
A	76a,N;A	80a,P;A	100a,Q;B	H,F;A	92a,H;au:I	Q,$1;R	as;T	ak;av:A	80a,G;A	G,G;U(G)(H*1),G;J	G,G;X	aw;B	F,D;T	ao;aw:A$29,D;T	ar

TEXT ·Fn26073(SB),$0-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
A	G,F;Ar$31,G;S	G,F;A	K,Q;Ar$31,K;S	K,Q;t	G,F;t	K,Q;I	P,$2;X	a0;I	P,$3;R	a3;E(N)(N*1),G;I	Q,G;AV	a0;E(H)(H*1),G;I	F,G;AZ	a2;a0:I	Q,$1;X	a1;E(H)(H*2),G;I	G,F;A$2,P;A$1,G;Af	G,P;I	H,F;Af	G,P;I	F,$1;Af	G,P;T	a3;a1:S	D,D
A D,r0+32(FP)
c
a2:A$3,D
A D,r0+32(FP)
c
a3:I	P,$1;R	a4;E(N)(N*2),G;I	N,Q;AS	DL;U	DL,P;I	G,Q;AS	CL;U	CL,G;s	G,P;I	Q,$1;AS	CL;U	CL,G;s	G,P;a4:A	P,D
A D,r0+32(FP)
c

TEXT ·Fn26525(SB),$0-32
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),D;E(Q)(H*2),F;E-2(F),F;A	F,F;n(D)(F*1),F;S	Q,Q;T	a1;a0:E(K)(G*2),K;q	Q;a1:I	H,Q;X	a4;E(H)(Q*1),O;E	24792236(O),O;A	O,O;U(D)(O*1),O;S	W,W;T	a3;a2:E(W)(P*1),Y;A	Y,Y;n(D)(Y*1),Y;Ad	O,Y;A	O,d;As	d;U	R13B,d;Ad	F,d;E(d)(Y*1),Y;E	128(Y),Y;AK$8,Y;E(W)(K*1),d;A	d,d;AY	Y,(D)(d*1);V$2,W;a3:E(N)(N*1),Y;I	W,Y;R	a2;T	a0;a4:
c

TEXT ·Fn26781(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
B	32(D),F;E	96(K),Q;A(Q)(F*1),Q;I	Q,$8;Aj	a7;E	92(K),Q;A(Q)(F*1),Q;I	Q,$8;Aj	a7;B	·_consts+1184(SB),Q;V	H,Q;A(Q)(F*1),Q;J	Q,Q;R	a7;E(P)(N*1),Q;E	16(Q),Q;A	Q,Q;l	F,Q;B	·_consts+1192(SB),O;V	O,H;E	136(K),O;A(O)(F*1),O;A	O,W;A(F)(W*1),W;AF(Q),Q;A(H)(F*1),H;I	W,$-1;R	a0;S	O,O;T	a3;a0:V$4,O;A(F)(O*1),O;I	O,$-1;R	a1;S	O,O;T	a3;a1:I	W,$16384;X	a2;A$1,O;T	a3;a2:I	O,$16384;AS	R10B;U	R10B,O;a3:J	O,O;R	a7
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	P,l4+24(FP)
B	F,64a;A	H,52a;A	Q,60a;V$8,K;A	K,56a;A$24797592,G;A$36,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
A	l1+12(FP),F
E	4(F),H;B	64a,P;A(P)(H*1),H;J	H,H;X	a4
A	l4+24(FP),H
E	61(H),Q;U(Q)(P*1),Q;J	Q,Q;X	a5;a4:A	F,F;A(P)(F*1),F;J	F,F;X	a7;A	60a,F;E(F)(F*8),F;A	52a,H;E(H)(F*4),Q;E	33(Q),Q;A	Q,Q;U(P)(Q*1),Q;E(H)(F*4),F;J	Q,Q;R	a7;T	a6;a5:E	28(H),F;a6:
B	m+0(FP),D
A	56a,K;A	F,G;A$36,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
A	l0+8(FP),F
A	F,F;B	64a,H;A$1,(H)(F*1);a7:
c

TEXT ·Fn26917(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	24(K),F;A(G)(F*1),G;J	G,G;R	a4
B	D,m+0(FP)
A	K,l0+8(FP)
A	F,52a;A$19576,K;B D,(g);A K,8a;M ·gcasmFwdFn26112(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;R	a0;S	D,D;T	a1;a0:A	D,48a;B	F,56a;A	D,K;A$19576,N;B	G,D;S	G,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB);B	56a,F;A	48a,D;a1:J	D,D;X	a3;E	364(D),G;A$0,(F)(G*1);E	204(D),G;A$1,(F)(G*1)
A	l0+8(FP),G
E	16(G),K;A(K)(F*1),K;E	4(D),H;A	K,(F)(H*1);A	52a,K;A	D,(F)(K*1);V$20,G;A(G)(F*1),K;J	K,K;X	a2;E	8(K),H;B(H)(F*1),H;E	200(D),N;B	H,(F)(N*1);A	K,K;B(K)(F*1),K;E	192(D),H;B	K,(F)(H*1);E	192(D),K;A	K,(F)(G*1);a2:E	404(D),G;A$1,(F)(G*1);B	·_consts+1200(SB),G;V	D,G;A$0,(F)(G*1);E	396(D),G;A$0,(F)(G*1);B	·_consts+1208(SB),G;V	D,G;A$0,(F)(G*1);E	388(D),G;B$-1,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a3:A$2,D
A D,r0+16(FP)
c
a4:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn26971(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	8(G),H;A(H)(F*1),H;J	H,H;X	a2;B	·_consts+1216(SB),P;V	K,P;A(P)(F*1),P;J	P,P;R	a0;A$1,D;T	a5;a0:V$16,P;A(P)(F*1),P;J	P,P;R	a1;A$1,D;T	a5;a1:A	G,Q;A(Q)(F*1),Q;J	Q,Q;Aj	a2;A	P,P;A(P)(F*1),P;B	·_consts+1224(SB),O;V	P,O;A(O)(F*1),O;I	O,Q;AV	a2;E	4(G),O;A(O)(F*1),O;J	O,O;AI	a3;a2:A$8,D
A D,r0+16(FP)
c
a3:B	·_consts+1232(SB),W;V	P,W;A(W)(F*1),W;I	W,O;AZ	a4;A$8,D;T	a5;a4:B	·_consts+1240(SB),W;V	P,W;A(W)(F*1),W;B	·_consts+1248(SB),Y;V	Y,P;A(P)(F*1),P;Ad	Q,P;E(W)(P*4),P;E(P)(O*4),P;A	P,P;A(P)(F*1),G;A	H,K;A$160,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);S	D,D;a5:
A D,r0+16(FP)
c

TEXT ·Fn26992(SB),$0-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),D;E	216(K),G;A(G)(D*1),G;E	4(K),F;A(F)(D*1),F;E	4(G),H;A	F,(D)(H*1);E	532(K),F;A(F)(D*1),F;E	12(K),H;A(H)(D*1),H;E	8(K),N;A(N)(D*1),N;B	·_consts+1256(SB),P;V	G,P;B$-1,(D)(P*1);E	36(G),P;A	N,(D)(P*1);E	68(G),N;A	H,(D)(N*1);E	72(G),H;A	F,(D)(H*1);V$40,G;A$1,F;T	a1;a0:q	F;V$4,G;a1:I	F,$8;X	a5;E-1(F),H;U	SIB,H;I	H,$7;v	a2;S	H,H;T	a4;a2:E(K)(F*4),H;E	216(H),H;A	H,H;A(H)(D*1),H;I	H,$-1;R	a3;S	H,H;T	a4;a3:E(K)(H*4),H;E	396(H),H;A	H,H;A(H)(D*1),H;a4:J	H,H;X	a0;E	4(H),N;A(N)(D*1),N;E-32(G),P;A	P,P;A	N,(D)(P*1);V$36,H;A(D)(H*1),H;A	G,N;A	H,(D)(N*1);T	a0;a5:
c

TEXT ·Fn27008(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;B	F,64a;E	12(K),H;U(H)(F*1),H;E-1(N),P;Ad	P,H;A	H,P;Ar$31,H;AG	H,P;E	92(K),H;q	P;T	a1;a0:V$1336,H;AP	P;a1:J	P,P;X	a3;A	H,56a;A	P,52a;E-68(H),Q;A	Q,Q;A(Q)(F*1),Q;E-72(H),O;A	O,O;A(O)(F*1),O;V	O,O;E(O)(G*4),O;E(O)(Q*1),Q;E	24791040(Q),Q;A	Q,Q;U(F)(Q*1),Q;B	·_consts+1264(SB),O;V	Q,O;U(O)(F*1),N;J	N,N;X	a2;A	Q,60a;V$-4,H;A	H,H;A(H)(F*1),K;S	G,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	64a,F;A	56a,H;A	52a,P;A	60a,Q;a2:B	·_consts+1272(SB),O;V	O,Q;U(Q)(F*1),N;J	N,N;X	a0;A	H,H;A(F)(H*1),K;S	G,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
B	m+0(FP),D
A	l1+12(FP),G
B	64a,F;A	56a,H;A	52a,P;T	a0;a3:
c

TEXT ·Fn27036(SB),$0-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),D;E	22(K),F;AR(D)(F*1),H;AN(H),H;E	8(K),N;E	12(K),P;E	16(K),Q;E-8(H),O;A(N)(D*1),N;A(P)(D*1),W;A(Q)(D*1),Y;As	O;T	a1;a0:A	W,d;U(D)(d*1),d;C	O,G;AC	G,d;C	d,d;C	Y,Y;AH	d,Y;q	W;V$8,H;V$-8,O;a1:J	O,O;Aj	a2;I	W,N;AM	a0;a2:I	W,N;AM	a3;E	4(K),G;A(G)(D*1),K;AN	H,N;t	N,K;V$16384,K;A	K,(D)(G*1);A$16384,H;a3:AY	H,(D)(F*1);A	Y,(D)(Q*1);A	W,(D)(P*1)
c

TEXT ·Fn27096(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;B	·_consts+1280(SB),P;V	K,P;A(F)(P*1),P;J	P,P;X	a0;E-4(P),G;A	G,G;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),K
a0:B	·_consts+1288(SB),P;V	K,P;A$0,(F)(P*1);Aa$21344,G,P;A	P,Q;j	Q,$2147418077;v	a1;S	P,P;T	a3;a1:E	35(P),K;B D,(g);A K,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;R	a2;B	G,D
A	l1+12(FP),G
A	l0+8(FP),K
S	P,P;T	a3;a2:E	35(D),P;s$-32,P;E-4(P),Q;A	Q,Q;A	D,(F)(Q*1);B	G,D
A	l1+12(FP),G
A	l0+8(FP),K
a3:B	·_consts+1280(SB),Q;V	K,Q;A	P,(F)(Q*1);J	P,P;R	a4;B	·_consts+1296(SB),P;V	K,P;A(P)(F*1),K;A$2,G;A$9143650,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn26098(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),K
a4:B	F,56a;B	·_consts+1288(SB),H;V	K,H;A	G,(F)(H*1);J	G,G;A$0,H;AQ	G,H;A$21308,G;T	a7;a5:
c
a6:A	H,52a;A	G,48a;B	·_consts+1280(SB),H;V	K,H;A(F)(H*1),F;E(G)(F*1),K;S	G,G;A$36,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB);A	52a,H;AP	H;A	48a,G;V$21344,G
B	m+0(FP),D
B	56a,F
A	l0+8(FP),K
a7:J	H,H;R	a6;B	·_consts+1304(SB),D;V	K,D;A$0,(F)(D*1)
c

TEXT ·Fn2710(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;l	·_consts+168(SB),F;E-3(K),P;A(F),H;A	H,60a;I	P,$1;AZ	a1;I	K,$3;X	a0;I	K,$4;R	a4;A$9613694,K;A$12,G;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a5
A	l1+12(FP),G
A	60a,H
A	l2+16(FP),N
T	a4;a0:A$9612778,K;A$10,G;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a5
A	l1+12(FP),G
A	60a,H
A	l2+16(FP),N
T	a4;a1:I	K,$5;X	a3;I	K,$6;X	a2;I	K,$7;R	a4;A$9613661,K;A$10,G;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a5
A	l1+12(FP),G
A	60a,H
A	l2+16(FP),N
T	a4;a2:A$9613131,K;A$9,G;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a5
A	l1+12(FP),G
A	60a,H
A	l2+16(FP),N
T	a4;a3:A$9614059,K;A$11,G;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37951(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a5
A	l1+12(FP),G
A	60a,H
A	l2+16(FP),N
a4:A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn38011(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a5;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn37926(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a6;a5:
c
a6:
c

TEXT ·Fn27185(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;B	·_consts+1312(SB),P;V	K,P;A(P)(F*1),P;J	P,P;X	a0;J	H,H;A$0,Q;AQ	H,Q;J	N,N;A$0,H;AQ	N,H;S	D,D;A$2147483647,N;T	a3;a0:S	D,D;a1:
A D,r0+24(FP)
c
a2:q	D;A	W,H;a3:I	D,Q;X	a6;E(G)(P*1),O;A	H,W;T	a5;a4:E	484(K),Y;A(Y)(F*1),Y;Ad	D,Y;V	O,Y;A	Y,Y;U(F)(Y*1),Y;q	O;AP	H;I	N,Y;BA	N,Y;A	Y,N;a5:J	H,H;R	a4;T	a2;a6:A	N,D;T	a1

TEXT ·Fn27248(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);J	K,K;X	a7
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,l3+20(FP)
B	32(D),F;A	N,N;B	N,64a;A(N)(F*1),P;J	P,P;X	a0;A	P,60a;A	P,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a6
B	m+0(FP),D
B	32(D),F
A	l1+12(FP),G
A	l0+8(FP),K
A	l3+20(FP),H
B	64a,N;A	60a,P;a0:I	G,P;X	a1;J	P,P;X	a1;E-4(P),G;A	G,G;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),K
A	l3+20(FP),H
B	64a,N;a1:J	G,G;X	a2;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a5
B	m+0(FP),D
A	l0+8(FP),K
a2:B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,48a;E	1(D),G;A	G,56a
B	m+0(FP),D
A$8,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn26111(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;X	a4;A	48a,H;I	H,$-1;X	a3;A	D,52a;B	F,72a;A	D,K;A	56a,N;B	G,D
A	l0+8(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	52a,D;B	72a,F;a3:B	64a,G;A	D,(F)(G*1);T	a6;a4:B	G,D
A	l3+20(FP),K
A$9449089,G;A$50,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A$2,D
A D,r0+24(FP)
c
a5:
B	m+0(FP),G
B	32(G),G;B	64a,F
A	l1+12(FP),K
A	K,(G)(F*1);a6:S	D,D
A D,r0+24(FP)
c
a7:A	H,K;A$9454732,G;A$42,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A$8,D
A D,r0+24(FP)
c

TEXT ·Fn273(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(H)(F*1),H;J	H,H;R	a4;E	16(K),H;A(H)(F*1),H;E-32(H),N;A	N,N;A(N)(F*1),P;J	P,P;R	a0;E	16(H),G;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn195(SB)
B	m+0(FP),G
I	40(G),$0;R	a5
c
a0:
A	G,l1+12(FP)
B	N,64a;V$-28,H;A	H,H;A(H)(F*1),F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11547(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),G
A	l1+12(FP),F
A	F,F;A(F)(G*1),G;A	G,52a;B D,(g);M ·gcasmFwdFn368(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a5;A	52a,F;V$-8,F;B	32(G),H;B	H,72a;A	F,F;B	F,56a;A	D,(H)(F*1);B	64a,F;A(F)(H*1),F;A	D,K;A$224,N;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);B	72a,F;B	64a,H;A(H)(F*1),P;E	60(P),Q;A(Q)(F*1),K;J	K,K;R	a1;B	56a,G;B	F,H;T	a2;a1:
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11471(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),H;B	56a,G;A(G)(H*1),F;V$60,F;A	D,(H)(F*1);B	64a,D;A(D)(H*1),P;a2:E	64(P),D;A(H)(D*1),D;J	D,D;X	a3;A(H)(G*1),G;V$64,G;A	D,(H)(G*1);a3:
c
a4:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;X	a6;a5:
c
a6:
c

TEXT ·Fn27372(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;B	F,80a;A	80(D),F;A	F,60a;E-592(F),H;A	H,72a;A	H,80(D);V$-588,F;A	F,76a;E	1076(K),G;A	F,K;A$588,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
A	l1+12(FP),F
A	F,F;B	80a,H;A(F)(H*1),D;A	D,68a;A$100,K;A D,(g);A K,4a;M Hp139(SB);C 8a,D;A	68a,F;E-3200(F),H;I	H,$-3300;AU	a0
A	l0+8(FP),F
V$2824,F;B	80a,P;A(F)(P*1),K;A	72a,H;A	H,F;A	D,(P)(F*1);V$51776,K;A	K,64a
B	m+0(FP),D
A$200,G;A$9104551,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37958(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;B	32(F),G
A	l0+8(FP),K
A	K,K;A	64a,H;A	H,(G)(K*1);A$8,D;T	a2;a0:A	60a,H;E(H)(D*1),H;E-120(H),H;A	H,H;AN	F,N;AN	F,F;B	F,P;Aw$63,F;A$2748779070,Q;An	Q,P;Aw$38,P;t	F,P;Aa$100,P,F;t	F,N;B	80a,F;z	DIB,(F)(H*1)
B	m+0(FP),D
A	l0+8(FP),K
A	76a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn27249(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	a2;a1:S	D,D
A D,r0+16(FP)
c
a2:A	60a,G;A	G,80(F)
A D,r0+16(FP)
c

TEXT ·Fn27377(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),G;B	G,56a;E	144(K),F;B(F)(G*1),D;B	D,48a;E	120(K),F;B(F)(G*1),G;An	G,D;A$1000,K;B D,(g);B K,8a;M Hp354(SB);B 16a,D;B	·_consts+1320(SB),G
A	l1+12(FP),F
V	F,G;B	56a,H;B	D,(H)(G*1)
A	l0+8(FP),G
E	136(G),N;t$-128,G;B(G)(H*1),D;B(N)(H*1),G;B	G,40a;AA	D,D;R	a0;B	48a,D;A$8,K;B D,(g);B K,8a;M Hp354(SB);B 16a,D;T	a1;a0:B	48a,G;An	G,D;A$1000,K;B D,(g);B K,8a;M Hp354(SB);B 16a,D;a1:B	·_consts+1328(SB),G
A	l1+12(FP),F
V	F,G;B	56a,H;B	D,(H)(G*1);B	40a,D;AA	D,D;R	a2;B	48a,D;A$8,K;B D,(g);B K,8a;M Hp354(SB);B 16a,D;T	a3;a2:B	48a,G;An	G,D;A$1000,K;B D,(g);B K,8a;M Hp354(SB);B 16a,D;a3:B	·_consts+1336(SB),G
A	l1+12(FP),F
V	F,G;B	56a,K;B	D,(K)(G*1);B	·_consts+1344(SB),G;V	F,G;B(G)(K*1),H;j	D,H;B	D,N;CMOVQGT	H,D;B	D,(K)(G*1);B	·_consts+1352(SB),D;V	F,D;B(D)(K*1),G;j	N,G;CMOVQGT	G,N;B	N,(K)(D*1)
c

TEXT ·Fn27419(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	G,G;A(G)(F*1),G;J	G,G;X	a0;V$2824,K;A(K)(F*1),K;B	·_consts+1360(SB),H;V	K,H;A(F)(H*1),H;A	G,N;A	H,(F)(N*1);V$2004,G;E	7524(K),N;S	D,D;T	a3;a0:A$8,D;a1:
A D,r0+16(FP)
c
a2:E-2000(G),P;A	P,P;A	D,(F)(P*1);A	N,P;A(P)(F*1),P;E-1000(G),Q;A	Q,Q;A	P,(F)(Q*1);E-6516(N),P;A	P,P;A(P)(F*1),P;A	G,Q;A	P,(F)(Q*1);B	·_consts+1360(SB),P;V	K,P;A(F)(P*1),H;q	D;V$4,G;V$4,N;a3:I	H,D;AZ	a2;S	D,D;T	a1

TEXT ·Fn27511(SB),$0-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),D;B	·_consts+1368(SB),F;V	K,F;A(F)(D*1),H;B	·_consts+1376(SB),N;V	G,N;V(D)(N*1),H;A	H,(D)(F*1);B	·_consts+1384(SB),F;V	K,F;A(D)(F*1),F;J	F,F;X	a0;B	·_consts+1392(SB),F;V	K,F;U(D)(F*1),F;AD$0,F;AB	a0;B	·_consts+1400(SB),F;V	K,F;A(F)(D*1),H;B	·_consts+1408(SB),N;V	G,N;A(N)(D*1),N;I	N,H;Ah	H,N;A	N,(D)(F*1);a0:B	·_consts+1416(SB),F;V	K,F;A(F)(D*1),F;S	K,K;T	a2;a1:E(K)(F*1),H;E	1388(H),H;A	H,H;A(D)(H*1),N;E(K)(G*1),P;E	153168(P),P;A	P,P;V(D)(P*1),N;A	N,(D)(H*1);V$4,K;a2:I	K,$16;R	a1
c

TEXT ·Fn27710(SB),$16-32
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),D;E(P)(P*1),F;V	K,K;S	O,O;T	a1;a0:E(N)(N*1),d;t	F,d;V	K,d;E(d)(Y*1),K;E(G)(W*2),G;q	O;A	W,P;a1:I	H,O;X	a4;A	O,4a;A	P,W;S	Y,Y;T	a3;a2:A	Q,d;U(d)(D*1),d;E(K)(Y*1),Z;A	Z,Z;n(D)(Z*1),Z;E	1(Q),H;U(H)(D*1),H;E(K)(Y*1),O;E	2(O),O;A	O,O;n(O)(D*1),O;Ad	d,Z;Ad	H,O;E(Z)(O*1),d;E	64(d),d;AK$7,d;E(Y)(G*1),Z;A	Z,Z;AY	d,(D)(Z*1);V$2,Y;AP	P
A	l3+20(FP),H
A	4a,O;a3:J	P,P;R	a2;T	a0;a4:
c

TEXT ·Fn27711(SB),$16-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
C l6+32(FP),O
B	32(D),D;E(Q)(Q*1),F;S	W,W;T	a1;a0:E(N)(N*1),Z;t	F,Z;V	K,Z;E(Z)(d*1),K;E(G)(Y*2),G;q	W;A	Y,Q;a1:I	P,W;X	a4;A	W,4a;A	Q,Y;S	d,d;T	a3;a2:A	O,Z;U(Z)(D*1),Z;E(K)(d*1),P;A	P,P;n(D)(P*1),P;E	1(O),W;U(W)(D*1),W;E(K)(H*2),Y;V	d,Y;A	Y,Y;n(Y)(D*1),Y;Ad	P,Z;Ad	Y,W;E(Z)(W*1),Z;E	64(Z),Z;AK$7,Z;E(d)(G*1),P;A	P,P;AY	Z,(D)(P*1);V$2,d;AP	Q
A	l4+24(FP),P
A	4a,W
A	l5+28(FP),Y
a3:J	Q,Q;R	a2;T	a0;a4:
c

TEXT ·Fn2793(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	F,68a;E-16(F),P;E	28(K),Q;l	32(D),Q;A	P,80(D);I(Q),$1;X	a0;A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	at;S	G,G;S	F,F;T	al;a0:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	P,76a;V$48,K;A	K,72a;E-4(F),G;A$1,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn2785(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	at;B	32(F),Q;J	D,D;R	am;B	·_consts+176(SB),O;A(O)(Q*1),O;J	O,O;R	ak
A	l0+8(FP),H
V$56,H;U(H)(Q*1),H;I	H,$10;R	a1;A	72a,P;A	P,O;A(O)(Q*1),K;E	16(K),O;U(Q)(O*1),H;V$8,K;T	a2;a1:A	72a,P;A	P,K;a2:U	SIB,H;V$-2,H;C	H,H;j	H,$17;AU	ai;AR ·Fn2793_jt266(SB),D;T(D)(H*8);f$0x0F;f$0x1F;f$0x80;r$0xAA92D652;f$0x0F;f$0x1F;f$0x80;r$0x556D29AD;T a3;f$0x0F;f$0x1F;f$0x80;r$0xAABE4E81;f$0x0F;f$0x1F;f$0x80;r$0x5541B17E;T a4;f$0x0F;f$0x1F;f$0x80;r$0xAABB36AB;f$0x0F;f$0x1F;f$0x80;r$0x5544C954;T a5;f$0x0F;f$0x1F;f$0x80;r$0xA5626814;f$0x0F;f$0x1F;f$0x80;r$0x5A9D97EB;T a6;f$0x0F;f$0x1F;f$0x80;r$0xA5626661;f$0x0F;f$0x1F;f$0x80;r$0x5A9D999E;T a7;f$0x0F;f$0x1F;f$0x80;r$0xA5657AD1;f$0x0F;f$0x1F;f$0x80;r$0x5A9A852E;T a8;f$0x0F;f$0x1F;f$0x80;r$0xA5686160;f$0x0F;f$0x1F;f$0x80;r$0x5A979E9F;T a9;f$0x0F;f$0x1F;f$0x80;r$0xA556EABB;f$0x0F;f$0x1F;f$0x80;r$0x5AA91544;T aa;f$0x0F;f$0x1F;f$0x80;r$0xA579EAB6;f$0x0F;f$0x1F;f$0x80;r$0x5A861549;T af;f$0x0F;f$0x1F;f$0x80;r$0xA559F85F;f$0x0F;f$0x1F;f$0x80;r$0x5AA607A0;T ab;f$0x0F;f$0x1F;f$0x80;r$0xA55D0CCF;f$0x0F;f$0x1F;f$0x80;r$0x5AA2F330;T ac;f$0x0F;f$0x1F;f$0x80;r$0xA55F4E8B;f$0x0F;f$0x1F;f$0x80;r$0x5AA0B174;T ad;f$0x0F;f$0x1F;f$0x80;r$0xA55F570A;f$0x0F;f$0x1F;f$0x80;r$0x5AA0A8F5;T ae;f$0x0F;f$0x1F;f$0x80;r$0xA57C23F3;f$0x0F;f$0x1F;f$0x80;r$0x5A83DC0C;T ag;f$0x0F;f$0x1F;f$0x80;r$0xA01DFF30;f$0x0F;f$0x1F;f$0x80;r$0x5FE200CF;T ah;a3:A$8905609,D;T	aj;a4:A$8879606,D;T	aj;a5:A$8482294,D;T	aj;a6:A$8524692,D;T	aj;a7:A$8850815,D;T	aj;a8:A$8423666,D;T	aj;a9:A	K,H;A(H)(Q*1),H;V$16,H;A(Q)(H*1),H;V$4,H;A(Q)(H*1),H;V$20,H;A	H,D;T	aj;aa:A$8987399,D;T	aj;ab:A$8952984,D;T	aj;ac:A$8952703,D;T	aj;ad:A$9017202,D;T	aj;ae:A$9023364,D;T	aj;af:M Hp24(SB);T	au;ag:A$8787396,D;T	aj;ah:A$8524527,D;T	aj;ai:A$8793884,D;aj:A	76a,N;A	N,H;A	D,(Q)(H*1);B	F,D;A$1,K;A$8752155,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11510(SB)
B	m+0(FP),D
I	40(D),$0;R	at;A$1,G;A	72a,F;T	al;ak:B	F,D;A$1,G;A	72a,F;al:A$1,K;S	N,N;A	N,H;A	F,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	at;A	68a,D;T	as;am:A	68a,D;E-4(D),G;A(G)(Q*1),G;A	G,K;A(K)(Q*1),K;J	K,K;AZ	an;S	N,N;T	ap;an:E	12(G),H;A(H)(Q*1),H;A	H,N;A(Q)(N*1),N;I	K,$1;X	ap;E	4(H),P;A(Q)(P*1),P;y$28,P;Ak	N,P;I	K,$2;R	ao;B	P,N;T	ap;ao:E	8(H),K;A(Q)(K*1),N;y$56,N;Ak	P,N;ap:V$8,G;A(Q)(G*1),G;I	G,$1;R	aq;BC	N;BTSQ$63,N;T	ar;aq:BTRQ$63,N;ar:
A	l1+12(FP),G
E	8(G),K;A$4,(Q)(K*1);A	G,G;B	N,(Q)(G*1);as:A	D,80(F)
c
at:
c
au:T	au

TEXT ·Fn2829(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	F,68a;E-16(F),P;E	28(K),Q;l	32(D),Q;A	P,80(D);I(Q),$1;X	a0;A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	aq;S	G,G;S	F,F;T	al;a0:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	P,76a;V$48,K;A	K,72a;E-4(F),G;A$1,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn2785(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	aq;B	32(F),Q;J	D,D;R	am;B	·_consts+176(SB),O;A(O)(Q*1),O;J	O,O;R	ak
A	l0+8(FP),H
V$56,H;U(H)(Q*1),H;I	H,$10;R	a1;A	72a,P;A	P,O;A(O)(Q*1),K;E	16(K),O;U(Q)(O*1),H;V$8,K;T	a2;a1:A	72a,P;A	P,K;a2:U	SIB,H;V$-2,H;C	H,H;j	H,$17;AU	ai;AR ·Fn2829_jt266(SB),D;T(D)(H*8);f$0x0F;f$0x1F;f$0x80;r$0xB550B94A;f$0x0F;f$0x1F;f$0x80;r$0x4AAF46B5;T a3;f$0x0F;f$0x1F;f$0x80;r$0xB54E6BA9;f$0x0F;f$0x1F;f$0x80;r$0x4AB19456;T a4;f$0x0F;f$0x1F;f$0x80;r$0xB54B53D3;f$0x0F;f$0x1F;f$0x80;r$0x4AB4AC2C;T a5;f$0x0F;f$0x1F;f$0x80;r$0xB020EE2C;f$0x0F;f$0x1F;f$0x80;r$0x4FDF11D3;T a6;f$0x0F;f$0x1F;f$0x80;r$0xB020EC79;f$0x0F;f$0x1F;f$0x80;r$0x4FDF1386;T a7;f$0x0F;f$0x1F;f$0x80;r$0xB02400E9;f$0x0F;f$0x1F;f$0x80;r$0x4FDBFF16;T a8;f$0x0F;f$0x1F;f$0x80;r$0xB0264458;f$0x0F;f$0x1F;f$0x80;r$0x4FD9BBA7;T a9;f$0x0F;f$0x1F;f$0x80;r$0xB0158C03;f$0x0F;f$0x1F;f$0x80;r$0x4FEA73FC;T aa;f$0x0F;f$0x1F;f$0x80;r$0xB00964BE;f$0x0F;f$0x1F;f$0x80;r$0x4FF69B41;T af;f$0x0F;f$0x1F;f$0x80;r$0xB017DB57;f$0x0F;f$0x1F;f$0x80;r$0x4FE824A8;T ab;f$0x0F;f$0x1F;f$0x80;r$0xB01AEFC7;f$0x0F;f$0x1F;f$0x80;r$0x4FE51038;T ac;f$0x0F;f$0x1F;f$0x80;r$0xB01DD4A3;f$0x0F;f$0x1F;f$0x80;r$0x4FE22B5C;T ad;f$0x0F;f$0x1F;f$0x80;r$0xB01DDD22;f$0x0F;f$0x1F;f$0x80;r$0x4FE222DD;T ae;f$0x0F;f$0x1F;f$0x80;r$0xB00C777B;f$0x0F;f$0x1F;f$0x80;r$0x4FF38884;T ag;f$0x0F;f$0x1F;f$0x80;r$0xAADCBBA8;f$0x0F;f$0x1F;f$0x80;r$0x55234457;T ah;a3:A$8905609,D;T	aj;a4:A$8879606,D;T	aj;a5:A$8482294,D;T	aj;a6:A$8524692,D;T	aj;a7:A$8850815,D;T	aj;a8:A$8423666,D;T	aj;a9:A	K,H;A(H)(Q*1),H;V$16,H;A(Q)(H*1),H;V$4,H;A(H)(Q*1),H;V$20,H;A	H,D;T	aj;aa:A$8987399,D;T	aj;ab:A$8952984,D;T	aj;ac:A$8952703,D;T	aj;ad:A$9017202,D;T	aj;ae:A$9023364,D;T	aj;af:M Hp24(SB);T	ar;ag:A$8787396,D;T	aj;ah:A$8524527,D;T	aj;ai:A$8793884,D;aj:A	76a,N;A	N,H;A	D,(Q)(H*1);B	F,D;A$1,K;A$8752155,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11510(SB)
B	m+0(FP),D
I	40(D),$0;R	aq;A$1,G;A	72a,F;T	al;ak:B	F,D;A$1,G;A	72a,F;al:A$1,K;S	N,N;A	N,H;A	F,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	aq;A	68a,D;T	ap;am:A	68a,D;E-4(D),G;A(G)(Q*1),G;A	G,K;A(Q)(K*1),K;J	K,K;R	an;S	G,G;T	ao;an:V$8,G;A(G)(Q*1),G;I	G,$1;A$1,G;A$-1,K;Af	K,G;ao:
A	l1+12(FP),K
E	8(K),H;A$4,(Q)(H*1);A	K,K;C	G,G;B	G,(Q)(K*1);ap:A	D,80(F)
c
aq:
c
ar:T	ar

TEXT ·Fn28573(SB),$56-32
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;V	K,K;J	H,H;A$0,P;AQ	H,P;J	N,N;A$0,Q;AQ	N,Q;S	D,D;S	O,O;S	W,W;T	a1;a0:E(d)(G*2),K;q	D;A	Y,Q;a1:I	D,P;X	a4;A	Q,Y;A	K,d;T	a3;a2:A	K,Z;n(F)(Z*1),Z;A	Z,4a;Ad	Z,Z;A	Z,0a;A	4a,Z;A	Z,Z;B	Z,24a;A	0a,Z;A	Z,Z;B	Z,16a;B	24a,Z;l	Z,O;B	16a,Z;l	Z,W;V$2,K;AP	Q;a3:J	Q,Q;R	a2;T	a0;a4:Ad	N,H;C	H,G;AA	G,G;R	a5;B	G,8a;B	W,32a;B	O,40a;M Hp9(SB);B	8a,D;AA	D,D;B	D,G;B	40a,O;B	32a,W;a5:X	a6;An	O,O;B	O,D;S	F,F;DIVQ	G;Ay	D,W;B	W,D
B D,r0+24(FP)
c
a6:M	Tdiv(SB);AO	D,D

TEXT ·Fn29091(SB),$88-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
B	32(D),F;B	·_consts+1440(SB),P;V	K,P;A(F)(P*1),N;B	·_consts+1448(SB),P;V	K,P;A(F)(P*1),H;A$1,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn29490(SB)
B	m+0(FP),D
B	32(D),F;B	·_consts+1456(SB),P
A	l0+8(FP),K
V	K,P;A(F)(P*1),G;B	·_consts+1440(SB),P;V	K,P;A(F)(P*1),P;B	·_consts+1448(SB),Q;V	K,Q;A(F)(Q*1),Q
A	l3+20(FP),H
A	l2+16(FP),F
I	H,F;Ah	F,H;A	H,76a
A	l4+24(FP),N
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn29492(SB);C 32a,D
B	m+0(FP),F
B	32(F),P;S	G,G;T	a1;a0:A	G,72a;B	·_consts+1440(SB),Q
A	l0+8(FP),K
V	K,Q;A(P)(Q*1),N;B	·_consts+1448(SB),Q;V	K,Q;A(P)(Q*1),H;B	F,D;A$1,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn29490(SB)
B	m+0(FP),D
B	32(D),F;B	·_consts+1456(SB),P
A	l0+8(FP),K
V	K,P;A(F)(P*1),G;B	·_consts+1440(SB),P;V	K,P;A(F)(P*1),P;B	·_consts+1448(SB),Q;V	K,Q;A(F)(Q*1),Q
A	l4+24(FP),N
A	76a,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn29492(SB);C 32a,D
B	m+0(FP),F
B	32(F),P;A	72a,G;q	G;a1:
A	l1+12(FP),Q
I	Q,D;AV	a2;I	G,$9;v	a0;a2:
A D,r0+32(FP)
c

TEXT ·Fn29197(SB),$0-20
L
B m+0(FP),D
w l0+8(FP),X0
C l1+16(FP),K
B	32(D),D;E	24(K),G;E	16(K),F;E	8(K),H;A	K,K;Al	X0,X1;AJ	X0,X0;Al	X1,X2;AJ	X0,X1;w	·gcf64_bfe0000000000000(SB),X3;AJ	X0,X3;w	·gcf64_3fe0000000000000(SB),X4;AJ	X1,X4;AT	X3,X4;w	·gcf64_bff8000000000000(SB),X3;AJ	X1,X3;w	·gcf64_3fe0000000000000(SB),X5;AJ	X2,X5;Al	X0,X6;AT	X0,X0;AT	X0,X5;AT	X5,X3;w	·gcf64_3ff8000000000000(SB),X0;AJ	X1,X0;w	·gcf64_c004000000000000(SB),X5;AJ	X6,X5;w	·gcf64_3ff0000000000000(SB),X7;AT	X5,X7;AT	X0,X7;w	·gcf64_bfe0000000000000(SB),X0;AJ	X0,X1;AJ	X2,X0;AT	X6,X0;AT	X0,X1;w	X4,(D)(G*1);w	X3,(D)(F*1);w	X7,(D)(H*1);w	X1,(D)(K*1)
c

TEXT ·Fn29278(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),Q;A	80(D),O;E-16(O),W;A	W,80(D);E	4(K),W;A(W)(Q*1),W;A	G,Y;l	Q,Y;AN(Y),Y;A	Y,d;AC$3,Y;E-4(O),Z;AY	Y,(Q)(Z*1);E	2(G),Y;l	Q,Y;AN(Y),Y;A	Y,Z;AC$3,Y;E-2(O),G;A	G,84a;AY	Y,(Q)(G*1);E	12(K),Y;A(Y)(Q*1),Y;A	Y,F;V$16,Y;E	8(K),H;A(H)(Q*1),H;A	H,P;V$16,H;V$12,W;l	Q,W;C(W),W;B	64(D),G;A(F)(Q*1),F;A(Y)(Q*1),Y;A(P)(Q*1),P;A(H)(Q*1),H;j	G,W;v	a7;B	56(D),Q;y$4,W;B(Q)(W*1),G;B	8(Q)(W*1),Q;B	Ty8(SB),W;j	G,W;R	a6
B	D,m+0(FP)
A	K,l0+8(FP)
A	N,l2+16(FP)
A	O,68a;B(Q),O;Ad	H,d;E(d)(P*1),W;V	Z,W;E	8(N),P;A	F,K;A	Y,G;A	W,N;B	Q,F;k$-32;M	O;k$32
B	m+0(FP),Q
I	40(Q),$0;R	a5;A	D,72a;B	32(Q),F
A	l2+16(FP),H
E	4(H),P;A	D,(F)(P*1);A	80(Q),K;E-16(K),P;A	P,80(Q)
A	l0+8(FP),N
E	108(N),P;U(F)(P*1),P;I	P,$4;R	a0;B	Q,G;A	68a,O;S	K,K;T	a4;a0:A	K,80a;A	68a,O;E-4(O),W;E	100(N),Y;E	124(N),d;l	F,d;E	112(N),Z;B	Q,G;A	84a,Q;n(Q)(F*1),Q;A	Y,Y;A(Y)(F*1),Y;E	2(Y),N;n(N)(F*1),N;t	N,Q;A	Q,76a;E-2(K),N;A	W,W;A	Y,Y;V$-4,K;AN	Q,D;Ar$15,D;S	D,Q;C(d),d;B	d,88a;A(Z)(F*1),Z;A	76a,d;AY	d,(F)(N*1);n(W)(F*1),W;n(Y)(F*1),Y;t	Y,W;AN	W,Y;Ar$15,Y;A	W,d;S	Y,W;AY	d,(F)(K*1);t	D,Q;t	Y,W;J	P,P;X	a3;I	P,$1;R	a1;AN	Q,K;AN	W,N;V	N,K;Ar$2,K;T	a4;a1:I	P,$3;R	a2;AN	Q,N;AN	W,P;E(P)(N*1),K;Ar$3,K;T	a4;a2:S	K,K;T	a4;a3:A	80a,K;V$-4,K
A	l0+8(FP),N
V$116,N;B	G,D;A	Z,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn29264(SB);C 24a,D;C	D,K;B	88a,F;An	F,K;l$8192,K
B	m+0(FP),F
B	32(F),H;At$14,K;B	F,G;A	68a,O;B	H,F
A	l2+16(FP),H
a4:A	H,H;A	K,(F)(H*1);A	O,80(G);A	72a,G;E(K)(G*1),D
A D,r0+24(FP)
c
a5:S	D,D
A D,r0+24(FP)
c
a6:B	G,D;B	W,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);AO	D,D

TEXT ·Fn29416(SB),$40-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
E(H)(H*1),F;E-510(F),F;As	F;B	32(D),H;I	F,$254;AV	a0;A$3,D;T	a1;a0:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	P,l4+24(FP)
A	Q,l5+28(FP)
B	H,24a;A	F,D;A$255,K;A D,(g);A K,4a;M Hp139(SB);C 8a,D;E(D)(D*2),G
A	l0+8(FP),K
B	24a,H
A	l2+16(FP),N
A	l4+24(FP),P
A	l5+28(FP),Q
A	G,D
A	l1+12(FP),G
a1:J	N,N;R	a2;A	K,F;U(F)(H*1),F;I	G,F;AW	CL;U	CL,G;T	a4;a2:I	G,$1;R	a3;A	N,G;A(G)(H*1),G;T	a4;a3:E	4(N),F;A(F)(H*1),G;a4:E(K)(P*4),F;E	104(F),F;A	F,F;A(F)(H*1),F;J	F,F;X	a5;A	F,F;U(F)(H*1),F;J	F,F;AW	DL;U	DL,F;J	G,G;AS	CL;U	CL,G;V	F,G;T	a6;a5:J	G,G;A$1,G;A$2,F;u	F,G;a6:E(K)(Q*4),F;E	104(F),F;A	F,F;A(F)(H*1),F;J	F,F;X	a7;A	F,F;U(F)(H*1),F;J	F,F;AW	DL;U	DL,F;T	a8;a7:A$1,F;a8:V	F,G;I	D,G;SETLE	CL;U	CL,D
A D,r0+32(FP)
c

TEXT ·Fn29451(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;B	F,72a;A	80(D),H;A	H,52a;E-16(H),P;A	P,80(D);E-4(H),P;A	P,60a;A$0,(F)(P*1);S	N,N;T	a1;a0:A(P)(F*1),N;a1:A	G,Q;A(Q)(F*1),O;I	N,O;AI	a9;J	N,N;AV	a2;Aa$56,N,W;E(K)(W*1),Y;E-8(Y),Y;A	Y,Y;A(Y)(F*1),Y;E(K)(W*1),W;E	48(W),W;A	W,W;A(W)(F*1),W;I	Y,W;R	a2;I	W,$2;R	a3;a2:Aa$56,N,W;E(K)(W*1),Y;E(K)(W*1),W;E	4(W),W;A	W,W;A(W)(F*1),W;A	Y,Y;A(Y)(F*1),Y;I	Y,W;AZ	a3;q	N;A	N,(F)(P*1);T	a1;a3:I	O,$1;R	a4;A$0,(F)(Q*1);T	a0;a4:E-4(H),O;A	O,O;A(O)(F*1),W;Aa$56,W,Y;E(Y)(K*1),d;J	W,W;R	a5;A	d,d;A(d)(F*1),d;E(K)(Y*1),Y;E	56(Y),Y;A	Y,Y;A	d,(F)(Y*1);E	1(W),Y;J	W,W;T	a6;a5:E(Y)(K*1),d;E	4(d),d;A	d,d;A(d)(F*1),d;E(K)(Y*1),Y;E-52(Y),Y;A	Y,Y;A	d,(F)(Y*1);A	W,Y;a6:B	Q,64a;A	Y,(F)(O*1);AW	R11B;A(F)(Q*1),Y;AP	Y;A	Y,(F)(Q*1);A(F)(O*1),O;U	R11B,W;t	W,O;Aa$56,O,W;V	K,W;T	a8;a7:A	O,48a;E	56(W),G;A	G,56a;A	W,K;A$56,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);B	64a,Q;B	72a,F;A(F)(Q*1),Y;A	48a,O;q	O
B	m+0(FP),D
A	l1+12(FP),G
A	l0+8(FP),K
A	52a,H;A	60a,P;A	56a,W;a8:I	O,Y;Aj	a7;T	a0;a9:A	H,80(D)
c

TEXT ·Fn29654(SB),$200-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;E	44(K),Y;E	28(K),d;E	52(K),Z;E	20(N),H;A(H)(F*1),H;E	16(N),P;A(P)(F*1),P;E	4048(K),Q;A(F)(Q*1),Q;A(Q)(F*1),Q;E	64(K),O;A(O)(F*1),O;E	124(G),W;A	W,188a;E	56(K),D;A	D,184a;E	116(G),N;A	N,180a;E	48(K),N;A	N,176a;E	108(G),N;A	N,172a;E	84(G),N;A	N,148a;E	20(Q),D;E	132(K),W;V$133,K;A	D,D;V$22,Q;A	Q,168a;E	88(G),Q;A	N,N;Ar$10,H;Ad	O,H;V(F)(Z*1),H;Ar$10,P;A	G,Z;A(Y)(F*1),Y;A	Y,156a;A(d)(F*1),d;A	d,152a;A	188a,Y;A	O,(F)(Y*1);A	184a,d;B(d)(F*1),d;A	180a,Y;B	d,(F)(Y*1);A	176a,d;B(d)(F*1),d;A	172a,Y;B	d,(F)(Y*1);U(W)(F*1),Y;U(K)(F*1),d;U(D)(F*1),D;B	Z,K;A	168a,Z;U(Z)(F*1),Z;V	P,H;I	D,$4;A	Y,P;A$25579136,Y;A	Z,W;A$25577728,Z;u	Z,Y;I	d,$5;A$25579136,d;CMOVLGE	d,Y;E(Y)(D*8),Y;A	Y,(F)(Q*1);I	W,$4;u	Z,d;I	P,$5;A$25579136,Y;CMOVLGE	Y,d;E(d)(W*8),Y;A	Y,(F)(N*1);A(K)(F*1),Y;J	Y,Y;R	a3;E	96(G),Y;E	92(G),d;E	144(G),Z;A(F)(Z*1),Z;E	44(G),D;A(F)(Y*1),Q;A(F)(d*1),P;J	Z,Z;X	a1
A	l2+16(FP),Y
E	12(Y),d;E	8(Y),Z;E	4(Y),K;A(F)(K*1),K;V$140,G;A	Y,Y;A(F)(Y*1),Y;A(F)(d*1),d;A(F)(Z*1),W;A(F)(G*1),F;I	Y,$1024;AW	R15B;U	R15B,Z;I	K,$1024;AW	CL;U	CL,G;J	G,Z;X	a0;A$16,72a;Ar$6,W;Ar$6,d;A	d,76a;B$16,80a;A	D,88a;A	F,92a
B	m+0(FP),D
A	H,K;A	O,G;A	152a,N;A	156a,H;A	148a,O;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;A 72a,Y;A Y,40a;A 76a,Y;A Y,44a;A 80a,Y;A Y,48a;A 84a,Y;A Y,52a;A 88a,Y;A Y,56a;A 92a,Y;A Y,60a;M ·gcasmFwdFn26154(SB);T	a5;a0:A	Y,72a;A	d,76a;A	K,80a;A$1,84a;A	D,88a;A	F,92a
B	m+0(FP),D
A	H,K;A	O,G;A	152a,N;A	156a,H;A	148a,O;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;A 72a,Y;A Y,40a;A 76a,Y;A Y,44a;A 80a,Y;A Y,48a;A 84a,Y;A Y,52a;A 88a,Y;A Y,56a;A 92a,Y;A Y,60a;M ·gcasmFwdFn26154(SB);T	a5;a1:
A	l2+16(FP),Y
E	12(Y),d;E	8(Y),Z;E	4(Y),G;A(F)(G*1),G;A	Y,Y;A(F)(Y*1),Y;A(F)(d*1),d;A(F)(Z*1),W;I	Y,$1024;AW	DL;U	DL,F;I	G,$1024;AW	R15B;U	R15B,Z;J	Z,F;R	a2;A	Y,72a;A	d,76a;A	G,80a;A$1,84a;A	D,88a
B	m+0(FP),D
A	H,K;A	O,G;A	152a,N;A	156a,H;A	148a,O;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;A 72a,Y;A Y,40a;A 76a,Y;A Y,44a;A 80a,Y;A Y,48a;A 84a,Y;A Y,52a;A 88a,Y;A Y,56a;M ·gcasmFwdFn26153(SB);T	a5;a2:A$16,72a;Ar$6,W;Ar$6,d;A	d,76a;B$16,80a;A	D,88a
B	m+0(FP),D
A	H,K;A	O,G;A	152a,N;A	156a,H;A	148a,O;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;A 72a,Y;A Y,40a;A 76a,Y;A Y,44a;A 80a,Y;A Y,48a;A 84a,Y;A Y,52a;A 88a,Y;A Y,56a;M ·gcasmFwdFn26153(SB);T	a5;a3:I	Y,$1;R	a5;E	140(G),Y;E	112(G),d;E	120(G),Z;E	104(G),D;E	100(G),K;E	92(G),H;E	96(G),N;E	128(G),P;E	132(G),Q;E	144(G),O;A(F)(O*1),O;E	8(G),W;A(F)(Y*1),Y;A(d)(F*1),d;A	d,164a;A	180a,d;A(d)(F*1),d;A	d,160a;A(Z)(F*1),Z;A	188a,d;A(d)(F*1),d;A(D)(F*1),D;A(K)(F*1),K;A(F)(H*1),H;A(F)(N*1),N;A(P)(F*1),P;A(Q)(F*1),F;V$44,G;J	O,O;X	a4;A	H,72a;A	N,76a;A	d,H;A	156a,d;A	d,80a;A	P,84a;A	F,88a;A	Y,92a;A	G,96a;A	164a,F;E(F)(F*1),G;A	152a,F;E(F)(F*1),Q;A	160a,N;A	H,P;A	D,O
B	m+0(FP),D
A	Z,H;A	K,F;A	W,K;A	F,W;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;A 72a,Y;A Y,40a;A 76a,Y;A Y,44a;A 80a,Y;A Y,48a;A 84a,Y;A Y,52a;A 88a,Y;A Y,56a;A 92a,Y;A Y,60a;A 96a,Y;A Y,64a;M ·gcasmFwdFn26223(SB);T	a5;a4:A	H,72a;A	N,76a;A	156a,Y;A	Y,80a;A	P,84a;A	F,88a;A	G,92a;A	164a,G;A	160a,N;A	Z,H;A	d,P;A	152a,Q;A	D,O
B	m+0(FP),D
A	K,F;A	W,K;A	F,W;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;A 72a,Y;A Y,40a;A 76a,Y;A Y,44a;A 80a,Y;A Y,48a;A 84a,Y;A Y,52a;A 88a,Y;A Y,56a;A 92a,Y;A Y,60a;M ·gcasmFwdFn26224(SB);a5:
c

TEXT ·Fn29718(SB),$0-32
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),D;A	Q,F;B$0,(D)(F*1);A	P,P;A$0,(D)(P*1);J	H,H;A$0,Q;AQ	H,Q;J	N,N;A$0,H;AQ	N,H;S	N,N;S	O,O;S	W,W;T	a1;a0:E(d)(G*2),K;q	N;A	Y,H;a1:I	N,Q;X	a4;A	H,Y;A	K,d;T	a3;a2:A	K,Z;l	D,Z;AN(Z),Z;V	Z,O;A	O,(D)(P*1);Ad	Z,Z;A	Z,Z;l	Z,W;B	W,(D)(F*1);V$2,K;AP	H;a3:J	H,H;R	a2;T	a0;a4:
c

TEXT ·Fn29899(SB),$0-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),D;E	63(K),G;U(G)(D*1),G;E	95(K),F;U(F)(D*1),F;E	96(K),H;E(F)(G*1),N;E(N)(F*2),N;E	2(N),N;AK$2,N;Aa$16843009,N,N;A	N,(D)(H*1);E	31(K),H;U(H)(D*1),H;E	64(K),N;E(H)(G*2),P;E(P)(F*1),F;E	2(F),F;AK$2,F;Aa$16843009,F,F;A	F,(D)(N*1);E-1(K),F;A	F,F;U(D)(F*1),F;E	32(K),N;V	F,G;E(G)(H*2),G;E	2(G),G;AK$2,G;Aa$16843009,G,G;A	G,(D)(N*1);E-33(K),G;A	G,G;U(D)(G*1),G;A	K,K;V	H,G;E(G)(F*2),G;E	2(G),G;AK$2,G;Aa$16843009,G,G;A	G,(D)(K*1)
c

TEXT ·Fn29950(SB),$0-24
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);J	N,N;AV	a1;B	32(D),D;I	N,$1;X	a0;A	K,G;A	H,F;S	P,P;T	a4;a0:S	G,G;T	a2;a1:
c
a2:E(K)(G*4),F;A	F,F;A(D)(F*1),F;E(H)(G*4),G;A	G,G;V$-16777216,F;A	F,(D)(G*1);T	a1;a3:V$8,K;V$8,H;A	Q,N;a4:A	K,Q;A(Q)(D*1),Q;A	H,O;V$-16777216,Q;A	Q,(D)(O*1);E	4(K),Q;A	Q,Q;A(D)(Q*1),Q;E	4(H),O;A	O,O;V$-16777216,Q;A	Q,(D)(O*1);V$2,P;A	N,Q;s$2147483646,N;I	N,P;R	a3;AD$0,Q;AB	a1;A	G,K;A	F,H;A	P,G;T	a2

TEXT ·Fn29999(SB),$32-20
L
B m+0(FP),D
C l0+8(FP),K
BF l1+12(FP),X0
AE	AL,(D);J	K,K;X	at;B	32(D),G;E	16(K),F;B$0,(G)(F*1);E	4(K),H;BF	X0,(G)(H*1);E	32(K),N;B$60,(G)(N*1);E	8(K),P;B$4,(G)(P*1);E	108(K),Q;B$429496729600,O;B	O,(G)(Q*1);E	24(K),W;B$214748364804,Y;B	Y,(G)(W*1);E	64(K),Y;A	Y,12a;B$0,(G)(Y*1);E	72(K),d;A	d,8a;B$0,(G)(d*1);E	40(K),Z;B$1,(G)(Z*1);E	56(K),D;B$4294967396,d;B	d,(G)(D*1);E	48(K),d;B$4294967297,Y;B	Y,(G)(d*1);A	K,Y;B	Y,16a;A$0,(G)(Y*1);E	96(K),Y;A	Y,4a;A$0,(G)(Y*1);E	88(K),Y;A	Y,0a;B	O,(G)(Y*1);E	80(K),O;B$0,(G)(O*1);E	104(K),Y;A$0,(G)(Y*1);BF(G)(H*1),X0;Az	X1,X1;UCOMISS	X0,X1;v	a0;S	D,D;T	au;a0:BF	·gcf32_42c80000(SB),X2;UCOMISS	X2,X0;v	a1;S	D,D;T	au;a1:A(F)(G*1),F;J	F,F;AI	a2;S	D,D;T	au;a2:E	20(K),F;BF(G)(F*1),X0;UCOMISS	X0,X1;v	a3;S	D,D;T	au;a3:A(P)(G*1),F;I	F,$6;v	a4;S	D,D;T	au;a4:A(W)(G*1),F;V$-5,F;I	F,$-4;AB	a5;S	D,D;T	au;a5:E	28(K),F;A(F)(G*1),F;I	F,$100;v	a6;S	D,D;T	au;a6:A(N)(G*1),F;I	F,$100;v	a7;S	D,D;T	au;a7:E	36(K),F;A(F)(G*1),F;I	F,$7;v	a8;S	D,D;T	au;a8:A(Z)(G*1),F;I	F,$1;v	a9;S	D,D;T	au;a9:E	44(K),F;A(F)(G*1),F;I	F,$1;v	aa;S	D,D;T	au;aa:E	60(K),F;A(F)(G*1),F;V$-11,F;I	F,$-10;AB	ab;S	D,D;T	au;ab:A(Q)(G*1),F;J	F,F;AI	ac;S	D,D;T	au;ac:E	112(K),H;A(H)(G*1),H;I	H,$100;AV	ad;S	D,D;T	au;ad:I	H,F;AI	ae;S	D,D;T	au;ae:A	12a,F;A(F)(G*1),F;I	F,$1;v	af;S	D,D;T	au;af:E	68(K),F;A(F)(G*1),F;I	F,$7;v	ag;S	D,D;T	au;ag:A	8a,F;A(F)(G*1),F;I	F,$3;v	ah;S	D,D;T	au;ah:E	76(K),F;A(F)(G*1),F;I	F,$100;v	ai;S	D,D;T	au;ai:A(d)(G*1),F;J	F,F;AI	aj;S	D,D;T	au;aj:E	52(K),F;A(F)(G*1),F;J	F,F;AI	ak;S	D,D;T	au;ak:A(D)(G*1),F;I	F,$100;v	al;S	D,D;T	au;al:B	16a,F;A(F)(G*1),F;I	F,$1;v	am;S	D,D;T	au;am:E	92(K),F;A(F)(G*1),F;I	F,$100;v	an;S	D,D;T	au;an:E	12(K),F;A(F)(G*1),F;I	F,$3;v	ao;S	D,D;T	au;ao:A(O)(G*1),F;I	F,$1;v	ap;S	D,D;T	au;ap:E	84(K),F;A(F)(G*1),F;I	F,$1;v	aq;S	D,D;T	au;aq:A	0a,F;A(F)(G*1),F;I	F,$1;v	ar;S	D,D;T	au;ar:A	4a,F;A(F)(G*1),G;I	G,$1;v	as;S	D,D;T	au;as:A$1,D;T	au;at:S	D,D;au:
A D,r0+16(FP)
c

TEXT ·Fn30014(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);J	N,N;AV	a1;B	32(D),F;I	N,$1;X	a0;S	D,D;S	H,H;T	a5;a0:S	D,D;S	H,H;T	a2;a1:S	D,D
A D,r0+24(FP)
c
a2:V	D,K;A	K,K;U(K)(F*1),K;V	D,G;A	G,G;U(G)(F*1),G;t	G,K;Ad	K,K;E(K)(H*1),G;a3:A	G,D
A D,r0+24(FP)
c
a4:A	Q,N;A	P,D;a5:E(K)(D*1),P;E(D)(K*1),Q;E	1(Q),Q;A	Q,Q;U(Q)(F*1),Q;E(G)(D*1),O;E(D)(G*1),W;E	1(W),W;A	W,W;U(W)(F*1),W;t	W,Q;A	P,P;U(P)(F*1),P;A	O,O;U(O)(F*1),O;t	O,P;Ad	Q,Q;Ad	P,P;V	P,H;V	Q,H;E	2(D),P;A	N,Q;s$2147483646,N;I	N,P;R	a4;AD$0,Q;AM	a6;A	H,G;T	a3;a6:A	P,D;T	a2

TEXT ·Fn3007(SB),$96-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;E-48(N),H;A	H,80(D);E-21(N),P;A	P,84a;z$0,(F)(P*1);E	28(K),P;A(P)(F*1),K;E-32(N),P;A	P,P;E-20(N),Q;A	Q,(F)(P*1);E-28(N),P;A	P,P;E-21(N),Q;A	Q,(F)(P*1);A	H,P;E-4(N),Q;A	Q,(F)(P*1);E-44(N),P;E-8(N),Q;A	Q,(F)(P*1);E-40(N),P;E-16(N),Q;A	Q,(F)(P*1);E-36(N),P;E-12(N),Q;A	Q,(F)(P*1);A$9136231,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a0;I	D,$-1;X	a1;B	32(F),Y;A	80a,d;E-4(d),Z;A(Z)(Y*1),G;E-8(d),Z;A(Z)(Y*1),N;E-16(d),Z;A(Z)(Y*1),H;E-12(d),Z;A(Z)(Y*1),P;V$-20,d;A(d)(Y*1),Q;A	84a,d;U(Y)(d*1),O;B	F,D
A	l1+12(FP),K
S	W,W;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;M ·gcasmFwdFn3008(SB)
B	m+0(FP),F
I	40(F),$0;X	a1;a0:
c
a1:A	80a,D;A	D,80(F)
c

TEXT ·Fn30070(SB),$0-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
C l6+32(FP),O
AE	AL,(D);J	H,H;AV	a0;J	N,N;AV	a0
A	N,l2+16(FP)
B	32(D),D;T	a2;a0:
c
a1:E(W)(G*4),K;AP	H
A	l2+16(FP),N
a2:A	N,F;A	K,W;T	a4;a3:AP	N;V$4,K
A	l2+16(FP),F
a4:A	K,Y;A(D)(Y*1),Y;A	Y,d;AC$16,Y;Ar$24,Y;A	d,Z;AC$8,d;Ar$24,d;AF	R8B,F;Ad	F,Y;AK$5,Y;AF	R9B,F;Ad	F,d;AK$5,d;E(Y)(d*1),F;t	F,Z;U	R15B,F;E(O)(F*4),F;A	F,F;q(D)(F*1);I	N,$1;R	a3;I	H,$1;AZ	a1;T	a0

TEXT ·Fn30083(SB),$0-24
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);J	N,N;AV	a1;B	32(D),D;I	N,$1;X	a0;A	K,G;A	H,F;S	P,P;T	a4;a0:S	G,G;T	a2;a1:
c
a2:E(K)(G*4),F;A	F,F;A(D)(F*1),F;E(H)(G*4),G;A	G,G;V$16777216,F;A	F,(D)(G*1);T	a1;a3:V$8,K;V$8,H;A	Q,N;a4:A	K,Q;A(Q)(D*1),Q;A	H,O;V$16777216,Q;A	Q,(D)(O*1);E	4(K),Q;A	Q,Q;A(D)(Q*1),Q;E	4(H),O;A	O,O;V$16777216,Q;A	Q,(D)(O*1);V$2,P;A	N,Q;s$2147483646,N;I	N,P;R	a3;AD$0,Q;AB	a1;A	G,K;A	F,H;A	P,G;T	a2

TEXT ·Fn3009(SB),$96-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,80a;E-48(N),H;A	H,80(D);E-21(N),P;A	P,84a;z$0,(F)(P*1);E	28(K),P;A(P)(F*1),K;E-32(N),P;A	P,P;E-20(N),Q;A	Q,(F)(P*1);E-28(N),P;A	P,P;E-21(N),Q;A	Q,(F)(P*1);A	H,P;E-4(N),Q;A	Q,(F)(P*1);E-44(N),P;E-8(N),Q;A	Q,(F)(P*1);E-40(N),P;E-16(N),Q;A	Q,(F)(P*1);E-36(N),P;E-12(N),Q;A	Q,(F)(P*1);A$9136231,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a0;I	D,$-1;X	a1;B	32(F),Y;A	80a,d;E-4(d),Z;A(Z)(Y*1),G;E-8(d),Z;A(Z)(Y*1),N;E-16(d),Z;A(Z)(Y*1),H;E-12(d),Z;A(Z)(Y*1),P;V$-20,d;A(d)(Y*1),Q;A	84a,d;U(Y)(d*1),O;B	F,D
A	l1+12(FP),K
A$1,W;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;M ·gcasmFwdFn3008(SB)
B	m+0(FP),F
I	40(F),$0;X	a1;a0:
c
a1:A	80a,D;A	D,80(F)
c

TEXT ·Fn30113(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	3236(K),H;A	G,(F)(H*1);A	K,P;A(F)(P*1),Q;J	G,G;AZ	a0;A$4432,O;T	a1;a0:C	G,O;A	G,N;B	O,G;A$4,W;AC	G,W;C	W,O;l$4432,O;A	N,G;a1:J	O,O;X	a2
A	K,l0+8(FP)
A	G,l1+12(FP)
B	F,64a;A	H,52a;B	P,56a;A	Q,48a;S	G,G;A	O,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
A	l1+12(FP),G
B	64a,F
A	l0+8(FP),K
A	52a,H;B	56a,P;A	48a,Q;a2:A	Q,(F)(P*1);A	G,(F)(H*1);E	3248(K),D;AY$-1,(F)(D*1);E	3240(K),D;B$-1,(F)(D*1);E	3304(K),D;A$16843009,(F)(D*1);E	3308(K),D;z$1,(F)(D*1);E	3256(K),D;B$0,(F)(D*1);E	3264(K),D;B$0,(F)(D*1);E	3272(K),D;B$0,(F)(D*1);E	3280(K),D;B$0,(F)(D*1);E	3288(K),D;B$0,(F)(D*1);E	3296(K),D;B$0,(F)(D*1)
c

TEXT ·Fn30117(SB),$120-24
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;A	K,P;B	P,104a;E	3236(K),Q;A(Q)(F*1),Q;A(P)(F*1),F;J	Q,Q;AZ	a0;A$280,Q;T	a1;a0:C	Q,G;A$1,Q;AC	G,Q;C	Q,Q;l$280,Q;a1:
B	D,m+0(FP)
A	F,K;A	Q,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn30118(SB);B 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	D,72a
A	l0+8(FP),K
V$4,K;B	F,D;A$256,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn30118(SB);B 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	D,64a
A	l0+8(FP),K
V$1028,K;B	F,D;A$256,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn30118(SB);B 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	D,96a
A	l0+8(FP),K
V$2052,K;B	F,D;A$256,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn30118(SB);B 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	D,88a
A	l0+8(FP),K
V$3076,K;A	K,60a;B	F,D;A$40,G;S	N,N;A	N,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn30118(SB);B 24a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),H;B	·_consts+1464(SB),N;l	H,N;C(N),N;B	64(F),P;B	104a,Q;A(Q)(H*1),K;j	P,N;v	a7;B	56(F),H;y$4,N;B(N)(H*1),P;B	8(N)(H*1),H;B	Ty2(SB),N;j	P,N;R	a6;B	D,80a;B(H),N;V$1024,K;B	F,D;A$24,G;B	H,F;k$-32;M	N;k$32
B	m+0(FP),H
I	40(H),$0;R	a2;B	32(H),N;l	·_consts+1464(SB),N;C(N),N;B	64(H),P;j	P,N;v	a5;B	56(H),P;y$4,N;B(N)(P*1),Q;B	8(N)(P*1),F;B	Ty2(SB),K;j	Q,K;R	a4;A	D,56a;B(F),N;B	H,D;A	60a,K;A$40,G;k$-32;M	N;k$32
B	m+0(FP),H
I	40(H),$0;X	a3;a2:S	D,D
B D,r0+16(FP)
c
a3:B	72a,G;B	64a,F;l	F,G;B	96a,F;l	F,G;B	88a,F;l	F,G;B	80a,F;l	F,G;A	56a,F;V	D,F;A	F,F;y$23,F;AR(F)(G*1),D
B D,r0+16(FP)
c
a4:B	Q,D;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:B	P,D;B	N,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);AO	D,D

TEXT ·Fn3017(SB),$48-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
E	28(K),F;l	32(D),F;I(F),$0;X	a0;B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a1
c
a0:
A	G,l1+12(FP)
B D,(g);M ·gcasmFwdFn13254(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F
A	l1+12(FP),K
E	8(K),H;A$775,(F)(H*1);A	K,H;A	D,(F)(H*1);B	·_consts+184(SB),H;A(H)(F*1),H;J	H,H;X	a2;B	·_consts+192(SB),N;A(N)(F*1),N;AC$5,H;T	a4;a1:
c
a2:
c
a3:V$-32,H;V$32,N;a4:E	8(N),P;A	P,P;U(F)(P*1),P;J	P,P;X	a6;A	N,P;A(P)(F*1),P;V$44,P;U(P)(F*1),P;AD$0,P;AB	a6;A	N,36a;A	H,32a;E	24(N),P;A	P,P;A(P)(F*1),P;E	4(P),Q;U(Q)(F*1),Q;AD$6,Q;AM	a5;A	P,Q;q(F)(Q*1);a5:B	G,D;A	P,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11570(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),F;B	D,G
A	l1+12(FP),K
A	32a,H;A	36a,N;a6:I	H,$32;R	a3;T	a2

TEXT ·Fn30581(SB),$72-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
C l6+32(FP),O
A	80(D),W;A	96(D),Y;A	W,d;t	Y,W;I	W,$65536;AI	a0;M Hp24(SB);T	a7;a0:
A	P,l4+24(FP)
B	32(D),W;E-16(d),Y;A	Y,80(D);E	432(K),Y;A(Y)(W*1),Y;E-4(d),Z;A	Z,52a;A$0,(W)(Z*1);E	20(Y),F;A	Q,Q;t(W)(Q*1),O;V$24,Y;A(Y)(W*1),Y;E	452(K),P;A(P)(W*1),P;V$4,P;l	W,P;C(P),P;B	64(D),Z;A(F)(W*1),W;I	Y,O;Ag	O,Y;j	Z,P;v	a6;B	56(D),Z;y$4,P;B(P)(Z*1),O;B	8(P)(Z*1),Z;A	W,P;B	Ty11(SB),W;j	O,W;R	a5
B	D,m+0(FP)
A	K,l0+8(FP)
A	d,48a;A	F,44a;B	Q,56a;B(Z),W;E-4(d),Q;A	Y,O;B	Z,F;M	W
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),P
A	l0+8(FP),K
E	460(K),Q;A(Q)(P*1),Q;V$4,Q;l	P,Q;C(Q),Q;B	64(D),O;A	44a,W;A(W)(P*1),G;B	56a,W;A(W)(P*1),Y;A	52a,d;A(d)(P*1),H;j	O,Q;v	a4;B	56(D),P;y$4,Q;B(Q)(P*1),O;B	8(Q)(P*1),F;B	Ty12(SB),P;j	O,P;R	a3;B(F),P
A	l4+24(FP),Q
E(Q)(Y*4),N;M	P
B	m+0(FP),P
I	40(P),$0;X	a2;a1:
c
a2:B	32(P),D;B	56a,G;A(G)(D*1),F;A	52a,K;V(D)(K*1),F;A	F,(D)(G*1);A	48a,D;A	D,80(P)
c
a3:B	O,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	O,D;B	W,K;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn30585(SB),$72-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
C l6+32(FP),O
A	80(D),W;A	96(D),Y;A	W,d;t	Y,W;I	W,$65536;AI	a0;M Hp24(SB);T	a7;a0:
A	P,l4+24(FP)
B	32(D),W;E-16(d),Y;A	Y,80(D);E	432(K),Y;A(Y)(W*1),Y;E-4(d),Z;A	Z,52a;A$0,(W)(Z*1);E	20(Y),F;A	Q,Q;t(W)(Q*1),O;V$24,Y;A(Y)(W*1),Y;E	452(K),P;A(P)(W*1),P;V$8,P;l	W,P;C(P),P;B	64(D),Z;A(F)(W*1),W;I	Y,O;Ag	O,Y;j	Z,P;v	a6;B	56(D),Z;y$4,P;B(P)(Z*1),O;B	8(P)(Z*1),Z;A	W,P;B	Ty11(SB),W;j	O,W;R	a5
B	D,m+0(FP)
A	K,l0+8(FP)
A	d,48a;A	F,44a;B	Q,56a;B(Z),W;E-4(d),Q;A	Y,O;B	Z,F;M	W
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),P
A	l0+8(FP),K
E	460(K),Q;A(Q)(P*1),Q;V$8,Q;l	P,Q;C(Q),Q;B	64(D),O;A	44a,W;A(W)(P*1),G;B	56a,W;A(W)(P*1),Y;A	52a,d;A(d)(P*1),H;j	O,Q;v	a4;B	56(D),P;y$4,Q;B(Q)(P*1),O;B	8(Q)(P*1),F;B	Ty12(SB),P;j	O,P;R	a3;B(F),P
A	l4+24(FP),Q
E(Q)(Y*4),N;M	P
B	m+0(FP),P
I	40(P),$0;X	a2;a1:
c
a2:B	32(P),D;B	56a,G;A(G)(D*1),F;A	52a,K;V(D)(K*1),F;A	F,(D)(G*1);A	48a,D;A	D,80(P)
c
a3:B	O,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);a4:M	Tbnd(SB);a5:B	O,D;B	W,K;B	Ty1(SB),G;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn307(SB),$88-12
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	H,76a;E-16(H),F;B	32(D),P;A	F,80(D);I	K,$10;X	a6;I	K,$12;X	a5;E-14(K),Q;I	Q,$3;AU	a2;B	·_consts(SB),F;A(P)(F*1),F;I	K,$17;AU	a0;B	·_consts+8(SB),Q;E(Q)(K*4),Q;A	Q,Q;A(P)(Q*1),P;T	a1;a0:A$8984268,P;a1:A	F,K;A	P,G;S	N,N;B D,(g);A K,8a;A G,12a;B N,16a;M ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a8;T	a7;a2:B	·_consts(SB),Q;A(P)(Q*1),Q;I	K,$17;AU	a3;B	·_consts+8(SB),O;E(O)(K*4),O;A	O,O;A(P)(O*1),O;T	a4;a3:A$8984268,O;a4:A	F,W;A	O,(P)(W*1);A	Q,K;S	G,G;A$8625046,N;A	F,H;B D,(g);A K,8a;B G,16a;A N,24a;A H,28a;M ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a8;T	a7;a5:B	·_consts+16(SB),F;A(F)(P*1),K;S	G,G;A$8698491,N;S	H,H;B D,(g);A K,8a;B G,16a;A N,24a;A H,28a;M ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a8;T	a7;a6:B	·_consts(SB),F;A(P)(F*1),K;A$9517320,G;S	N,N;B D,(g);A K,8a;A G,12a;B N,16a;M ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a8;a7:A	76a,D;A	D,80(F)
c
a8:
c

TEXT ·Fn30840(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),F;A	96(D),H;A	F,P;t	H,F;B	32(D),H;I	F,$65536;AI	a0;M Hp24(SB);T	a9;a0:E-32(P),F;A	F,80(D);J	G,G;R	a1;S	G,G;T	a4;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;I	D,$2147483647;AM	a2
A	l2+16(FP),K
A	K,K;I	D,$-1;A$0,H;A$6,N;u	N,H;A	H,(F)(K*1);B	G,H;S	D,D;T	a5;a2:
A	l0+8(FP),K
E	4(K),H;l	F,H;C(H),H;B	64(G),N;j	N,H;v	a8;B	56(G),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty2(SB),H;j	P,H;R	a7;E	1(D),H;A	H,48a;B(F),N;B	G,D;A	H,G;k$-24;M	N;k$24
B	m+0(FP),H
I	40(H),$0;R	a6;B	32(H),F;J	D,D;R	a3
A	l2+16(FP),G
A	G,G;A$64,(F)(G*1);T	a5;a3:A	D,52a;B	F,56a;A	D,K
A	l1+12(FP),G
A	48a,N;B	H,D;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A	l2+16(FP),N
B	56a,H;A	52a,G;a4:A	N,F;A$0,(H)(F*1);B	D,H;A	G,D;a5:V$32,80(H)
A D,r0+24(FP)
c
a6:S	D,D
A D,r0+24(FP)
c
a7:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn30966(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	60(K),F;B$2333,(G)(F*1);E	52(K),F;B$1181116008067,H;B	H,(G)(F*1);E	44(K),F;B$1181116007400,H;B	H,(G)(F*1);E	36(K),F;B$1717986918900,H;B	H,(G)(F*1);E	32(K),F;z$1,(G)(F*1);E	28(K),F;A$1,(G)(F*1);E	8(K),F;A	80(D),H;E-8(H),N;V$-4,H;S	N,H;S(G)(F*1),H;A	H,F;AK$10,H;A	F,N;AK$20,F;S	H,F;A	N,H;S	F,N;V$68,K;A	N,(G)(K*1);J	H,H;AI	a0;As	N;T	a1;a0:I	H,F;R	a2;A$123456789,N;a1:A	N,(G)(K*1);a2:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn30975(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	aj;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	P,68a;B	32(D),H;E-16(P),N;A	N,80(D);A	K,N;B	N,72a;A(N)(H*1),Q;E	552(Q),O;V$96,Q;A(Q)(H*1),Q;V$4,Q;A(Q)(H*1),Q;A(O)(H*1),O;J	Q,Q;R	a1;S	G,G;T	a6;a1:E	16(Q),W;A(W)(H*1),W;J	W,W;R	a2;S	G,G;T	a6;a2:A	O,56a;A	Q,64a;A	W,52a;E	20(Q),F;T	a4;a3:B	F,D;A	N,F;a4:A	F,60a;A	F,F;A(F)(H*1),F;A	F,48a;A	F,F;A(F)(H*1),F;V$8,F;A(F)(H*1),K;A$8657792,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	a5;A	60a,N;V$4,N;A	52a,P;A	64a,Q;E(Q)(P*4),O;E	20(O),O;I	O,N;AU	a3;B	F,D
A	l0+8(FP),K
B	72a,N;A	68a,P;A	56a,O;S	G,G;T	a6;a5:B	F,D
A	l0+8(FP),K
B	72a,N;A	68a,P;A	56a,O;A	48a,G;a6:J	G,G;R	a7;S	G,G;T	ae;a7:J	O,O;R	a8;S	G,G;T	ae;a8:A	O,Q;A(H)(Q*1),H;J	H,H;R	a9;S	G,G;T	ae;a9:B	64(D),Q;C	H,H;j	Q,H;v	ai;B	56(D),Q;y$4,H;B(H)(Q*1),O;B	8(H)(Q*1),F;B	Ty3(SB),H;j	O,H;R	ah;B(F),H;A	G,K;k$-24;M	H;k$24
B	m+0(FP),G
I	40(G),$0;R	ab;J	D,D;R	aa;B	G,D;A	68a,P;S	G,G;T	ae;aa:B	32(G),H;B	72a,P;A(P)(H*1),P;E	100(P),Q;A	D,O;l	H,O;C(O),O;B	64(G),W;A(Q)(H*1),K;j	W,O;v	ag;B	56(G),H;y$4,O;B(O)(H*1),D;B	8(O)(H*1),F;B	Ty0(SB),H;j	D,H;R	af;B(F),H;V$168,P;A	68a,N;V$-4,N;B	G,D;A	P,G;k$-24;M	H;k$24
B	m+0(FP),H
I	40(H),$0;X	ac;ab:S	D,D
A D,r0+16(FP)
c
ac:J	D,D;X	ad;A	68a,P;A	D,G;B	H,D;T	ae;ad:B	32(H),G
A	l0+8(FP),F
V$40,F;A(G)(F*1),F;A	68a,K;E-4(K),N;A(N)(G*1),N;A	N,(G)(F*1);A	K,P;A	D,G;B	H,D;ae:A	P,80(D);A	G,D
A D,r0+16(FP)
c
af:B	H,K;B	Ty1(SB),G;M	Tsig(SB);ag:M	Tbnd(SB);ah:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ai:M	Tbnd(SB);aj:T	aj

TEXT ·Fn30984(SB),$184-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),Q;A	96(D),O;A	Q,W;t	O,Q;I	Q,$65536;AI	a0;M Hp24(SB);T	be;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
B	32(D),Q;E-32(W),O;A	O,80(D);A	K,O;B	O,160a;A(O)(Q*1),W;E	552(W),Y;V$96,W;A(W)(Q*1),W;V$4,W;A(W)(Q*1),W;A(Y)(Q*1),Y;J	W,W;R	a1;S	F,F;T	a6;a1:E	16(W),d;A(Q)(d*1),d;J	d,d;R	a2;S	F,F;T	a6;a2:A	Y,104a;A	W,112a;A	d,100a;E	20(W),F;T	a4;a3:B	F,D;A	Q,F;B	H,Q;a4:A	F,108a;A	F,F;A(F)(Q*1),F;A	F,96a;A	F,F;A(Q)(F*1),F;V$8,F;A(Q)(F*1),K;A$8657792,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	a5;A	108a,Q;V$4,Q;A	100a,O;A	112a,W;E(W)(O*4),Y;E	20(Y),Y;I	Y,Q;AU	a3;B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
B	160a,O;A	104a,Y;S	F,F;B	H,Q;T	a6;a5:B	F,D
A	l1+12(FP),G
A	l0+8(FP),K
B	160a,O;A	104a,Y;A	96a,F;B	H,Q;a6:J	F,F;R	a7;S	F,F;T	aa;a7:J	Y,Y;R	a8;S	F,F;T	aa;a8:A	Y,W;A(Q)(W*1),W;J	W,W;R	a9;S	F,F;T	aa;a9:B	64(D),H;C	W,N;j	H,N;v	bd;B	56(D),H;y$4,N;B(N)(H*1),P;B	8(N)(H*1),H;B	Ty3(SB),N;j	P,N;R	bc;B(H),G;A	F,K;B	H,F;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	b7;B	32(G),Q
A	l1+12(FP),G
A	l0+8(FP),K
B	160a,O;A	D,F
B	m+0(FP),D
aa:A(Q)(O*1),O;E	88(O),W;E	8(O),Y;U(Q)(Y*1),Y;A(W)(Q*1),W;AD$0,Y;AB	b4;A	G,Y;A(Y)(Q*1),Y;I	Y,$1;AZ	ac;J	Y,Y;R	ab;E	68(O),d;n(Q)(d*1),d;A	d,H;T	ah;ab:I	Y,$1;R	ag;E	70(O),d;l	Q,d;AN(d),d;E	72(O),Z;l	Q,Z;AN(Z),Z;t	Z,d;A	d,Z;T	ae;ac:I	Y,$2;R	ad;E	60(O),Z;A(Z)(Q*1),d;E	52(O),Z;E	64(O),H;A(H)(Q*1),H;E	56(O),N;t(Q)(Z*1),d;t(Q)(N*1),H;A	d,Z;A	H,d;T	ae;ad:I	Y,$3;R	af;E	76(O),Z;l	Q,Z;E	70(O),H;l	Q,H;AN(H),d;E	72(O),H;l	Q,H;AN(H),H;AN(Z),Z;t	H,d;ae:A	d,H;Ar$31,H;A	Z,N;Ar$31,Z;S	Z,N;S	H,d;t	Z,N;t	H,d;A	d,H;A	N,d;T	ah;af:I	Y,$4;R	ag;E	4(G),Y;A(Q)(Y*1),Y;E	16(W),d;A	Y,(Q)(d*1);E	8(G),d;A(Q)(d*1),d;E	20(W),Z;A	d,(Q)(Z*1);J	Y,Y;X	ay;J	d,d;R	b0;T	aw;ag:S	d,d;S	H,H;ah:B	Q,168a;A	O,84a;A	W,88a;A	Y,92a;A	H,68a;A	d,80a;A	F,72a;E	4(G),Z;E	12(G),N;A(N)(Q*1),N;A(Q)(Z*1),Z;A	Z,64a;J	N,N;R	ai;A	Z,N;T	aj;ai:Ad	Z,N;E	36(N),D;A$72,K;A D,(g);A K,4a;M Hp139(SB);C 8a,D
A	l1+12(FP),G
A	72a,F
A	l0+8(FP),K
A	68a,H;A	64a,N;B	168a,Q;A	84a,O;A	88a,W;A	92a,Y;A	80a,d;A	D,Z
B	m+0(FP),D
aj:A	Z,76a;E	8(G),P;V$16,G;A(G)(Q*1),G;A(Q)(P*1),P;J	G,G;R	ak;A	P,G;T	al;ak:A	P,60a;Ad	P,G;E	36(G),D;A$72,K;A D,(g);A K,4a;M Hp139(SB);C 8a,D;A	60a,G;A	72a,F
A	l0+8(FP),K
A	68a,H;A	64a,N;B	168a,Q;A	84a,O;A	88a,W;A	92a,Y;A	80a,d;A	76a,Z;A	D,P
B	m+0(FP),D
al:J	N,N;A$1,O;u	G,O;J	O,O;X	ao;J	H,H;R	am;A$133,G;T	b6;am:E	20(W),O;C	P,D;B	D,136a;BC	D;A	H,K;B	K,144a;At$1,K;J	P,P;B	136a,Y;BE	D,Y;B	Y,152a;y$16,Y;l	K,Y;B	Y,D;B	144a,Z;A	F,Y;S	F,F;DIVQ	Z;B	D,F;As	D;J	P,P;Ah	D,F;A	F,(Q)(O*1);J	N,N;R	an;J	P,P;SETLT	R10B;E	16(W),D;A	F,(Q)(D*1);A	d,D;A	Y,N;B	152a,Y;An	D,Y;AR(Y)(K*1),D;A	F,K;S	F,F;DIVQ	Z;B	D,Z;As	D;AE	R10B,R10B;u	D,Z;A	K,F
A	l0+8(FP),K
T	aq;an:
B	m+0(FP),D
A	Y,F
A	l0+8(FP),K
A	92a,Y;A	76a,Z;ao:J	d,d;R	ap;A$133,G;T	b6;ap:E	16(W),O;C	Z,N;B	N,128a;BC	N;A	d,D;B	D,120a;At$1,D;J	Z,Z;B	128a,Y;BE	N,Y;y$16,Y;l	Y,D;B	120a,Y;A	F,N;S	F,F;DIVQ	Y;B	D,F;As	D;J	Z,Z;Ah	D,F;A	F,(Q)(O*1);aq:J	G,G;R	at;E	20(W),O;A	F,(Q)(O*1);J	d,d;X	ar;C	Z,O;B	O,Y;BC	O;A	d,d;B	d,D;At$1,d;A	H,G;J	Z,Z;BE	O,Y;An	G,Y;AR(Y)(d*1),O;B	D,G;B	O,D;A	F,H;S	F,F;DIVQ	G;T	as;ar:A	F,H;A$2147483647,D;as:A	D,P;As	D;J	Z,Z;Ah	D,P;T	au;at:A	F,H;au:A	92a,O;J	O,O;R	av
B	m+0(FP),D
A	N,F;A	84a,O;A	H,Y;T	b1;av:I	O,$3;R	az;E	20(W),O;A(Q)(O*1),O;I	H,O;AI	ax
B	m+0(FP),D
A	N,F;A	84a,O;A	H,Y;aw:E	20(W),d;A	Y,(Q)(d*1);A	Y,d;T	b0;ax:
B	m+0(FP),D
A	N,F;A	O,d;A	84a,O;ay:E	16(W),Z;A	d,(Q)(Z*1);A	d,Y;T	b0;az:E	20(W),O;A(Q)(O*1),Y
B	m+0(FP),D
A	N,F;A	84a,O;A	Y,d;A	H,Y;b0:E	68(O),G;n(Q)(G*1),G;C	d,d;An	G,d;B	d,H;Aw$63,d;AR(H)(d*1),P;AR	32768(P),P;C	Y,d;An	d,G;B	G,d;Aw$63,G;AR(d)(G*1),Z;AR	32768(Z),Z;At$16,Z;At$16,P;b1:E	32(Z),d;Ar$6,d;I	d,$65535;AV	b2;A$23,G;T	b6;b2:E	32(P),Z;Ar$6,Z;I	Z,$65535;AV	b3;A$23,G;T	b6;b3:E	14(W),G;AY	Z,(Q)(G*1);E	12(W),Z;AY	d,(Q)(Z*1);E	20(W),d;l	Q,d;C(d),d;E	72(O),Z;l	Q,Z;AN(Z),Z;An	d,Z;E	28(W),G;B	Z,H;Aw$63,Z;AR(Z)(H*1),Z;AR	32768(Z),Z;At$16,Z;s$-64,Z;A	Z,(Q)(G*1);E	70(O),Z;l	Q,Z;AN(Z),Z;An	d,Z;E	24(W),G;B	Z,H;Aw$63,Z;AR(Z)(H*1),Z;AR	32768(Z),Z;At$16,Z;V$63,Z;s$-64,Z;A	Z,(Q)(G*1);E	74(O),Z;l	Q,Z;AN(Z),Z;An	d,Z;E	32(W),d;B	Z,G;Aw$63,Z;AR(Z)(G*1),Z;AR	32768(Z),Z;At$16,Z;V$32,Z;s$-64,Z;A	Z,(Q)(d*1);V$76,O;l	Q,O;AN(O),O;C	Y,Y;An	O,Y;B	Y,O;Aw$63,Y;AR(Y)(O*1),O;AR	32768(O),O;At$16,O;V$32,O;s$-64,O;A$36,G;T	b5;b4:E	12(W),Y;E	36(W),d;A$0,(Q)(d*1);E	28(W),d;B$0,(Q)(d*1);E	20(W),d;B$0,(Q)(d*1);A	Y,Y;B$0,(Q)(Y*1);E	16(W),Y;A$65536,(Q)(Y*1);A$20,G;A$65536,O;b5:V	G,W;A	W,W;A	O,(Q)(W*1);S	G,G;b6:J	G,G;R	b9;J	F,F;X	b9;E	40(K),O;A(Q)(O*1),O;E	16(K),W;E	20(K),Y;E	4(F),d;l	Q,d;C(d),d;B	64(D),Z;A(Q)(O*1),K;A(W)(Q*1),O;A(Y)(Q*1),N;j	Z,d;v	bb;B	56(D),Q;y$4,d;B(d)(Q*1),W;B	8(d)(Q*1),F;B	Ty13(SB),Q;j	W,Q;R	ba;A	G,116a;B(F),Q;A	O,G;S	H,H;A	H,P;k$-24;M	Q;k$24
B	m+0(FP),Q
I	40(Q),$0;X	b8;b7:S	D,D
A D,r0+16(FP)
c
b8:B	Q,D;A	116a,G;b9:V$32,80(D);A	G,D
A D,r0+16(FP)
c
ba:B	W,D;B	Q,K;B	Ty1(SB),G;M	Tsig(SB);bb:M	Tbnd(SB);bc:B	P,D;B	N,K;B	Ty1(SB),G;M	Tsig(SB);bd:M	Tbnd(SB);be:T	be

TEXT ·Fn31155(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;B	H,64a;A(H)(F*1),F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn30803(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;X	a0;A$2,D;T	a7;a0:
A	l0+8(FP),N
V$4,N;A	N,56a;B	F,D
A	l1+12(FP),K
A$25737168,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn30831(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;X	a1;A$2,D;T	a7;a1:B	32(F),H;A	56a,N;A	N,N;n(H)(N*1),N;A	N,P;AG$256,N;I	N,$768;X	a2;A$2,D;T	a7;a2:
A	l0+8(FP),N
E	8(N),Q;A(H)(Q*1),O;I	P,$768;A$118,W;A$148,Y;Af	Y,W;I	O,W;AB	a3;A$2,D;T	a7;a3:I	P,$512;R	a4;E	140(N),P;A$0,(H)(P*1);E	132(N),P;B$0,(H)(P*1);a4:E	72(N),P;U(H)(P*1),P;AD$0,P;AB	a5;A$2,D;T	a7;a5:A	Q,60a;B	64a,N;A(N)(H*1),G;B	F,D
A	l1+12(FP),K
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn30803(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;R	a7;B	32(F),H;A	60a,P;A(P)(H*1),G
A	l0+8(FP),N
V$160,N;B	F,D
A	l1+12(FP),K
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn30818(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a7;a6:S	D,D
A D,r0+16(FP)
c
a7:
A D,r0+16(FP)
c

TEXT ·Fn31195(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;A	K,F;l	G,F;AF(F),F;A	F,H;s$248,F;AK$3,F;B	·_consts+1472(SB),N;V	N,F;U(F)(G*1),F;A	H,P;s$7,H;AD	H,F;AB	a0;q	K;S	D,D;T	a3;a0:S	D,D;a1:n	D,D
A D,r0+16(FP)
c
a2:q	K;A	H,D;A	O,P;a3:n	D,F;I	F,$6551;AU	a4;A	K,F;l	G,F;AF(F),F;B	·_consts+1480(SB),H;V	P,H;U(H)(G*1),H;E(D)(D*1),P;E(P)(P*4),P;A	F,Q;s$248,F;AK$3,F;V	N,F;U(F)(G*1),F;A	Q,O;s$7,Q;V	P,H;AD	Q,F;AM	a2;A	H,D;T	a1;a4:A$65535,D;T	a1

TEXT ·Fn31332(SB),$0-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	G,G;A(F)(G*1),H;E	5(H),P;I	N,P;AB	a0;A$6,D;T	a2;a0:E	12(K),P;A(F)(P*1),P;A	H,Q;U(F)(Q*1),Q;A	P,O;AY	Q,(F)(O*1);E	1(H),Q;U(Q)(F*1),Q;E	2(P),O;AY	Q,(F)(O*1);E	2(H),Q;l	F,Q;AF(Q),Q;E	4(P),O;AY	Q,(F)(O*1);E	3(H),Q;l	F,Q;AF(Q),Q;E	6(P),O;AY	Q,(F)(O*1);E	4(H),Q;U(F)(Q*1),Q;E	8(P),O;AY	Q,(F)(O*1);E	8(H),Q;I	N,Q;AB	a1;A$6,D;T	a2;a1:E	5(H),N;l	F,N;AF(N),N;E	10(P),O;AY	N,(F)(O*1);E	6(H),N;l	F,N;AF(N),N;E	12(P),O;AY	N,(F)(O*1);V$7,H;U(H)(F*1),H;V$16,K;z$1,(F)(K*1);E	14(P),K;AY	H,(F)(K*1);A	Q,(F)(G*1);S	D,D;a2:
A D,r0+24(FP)
c

TEXT ·Fn31551(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,P;t	N,H;B	32(D),N;I	H,$65536;AI	a0;M Hp24(SB);T	ab;a0:E-32(P),H;A	H,80(D);I	G,$255;v	a1;S	G,G;T	a4;a1:E	16(K),H;E(G)(G*1),P;V(N)(H*1),P;A	P,H;E	20(K),P;l	N,P;C(P),P;B	64(D),Q;n(N)(H*1),H;j	Q,P;v	aa;B	56(D),N;y$4,P;B(N)(P*1),Q;B	8(N)(P*1),F;B	Ty3(SB),N;j	Q,N;R	a9
B	D,m+0(FP)
A	K,l0+8(FP)
B(F),G;A	H,K;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F
A	l0+8(FP),H
E	24(H),N;A(N)(F*1),N;J	N,N;X	a2;A	D,52a;A	N,48a;V$28,H;A(H)(F*1),H;S	K,K;T	a6;a2:B	G,D;S	G,G;T	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:V$32,80(D);A	G,D
A D,r0+16(FP)
c
a5:V$4,H;A	P,K;a6:A	H,P;A(F)(P*1),P;J	P,P;X	a7;A	P,Q;U(Q)(F*1),Q;A	D,O;U(O)(F*1),O;I	O,Q;R	a7;A	H,60a;A	K,56a;A	P,K;A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a8
B	m+0(FP),D
B	32(D),F;A	52a,D
B	m+0(FP),G
A	56a,K;A	60a,H;A	48a,N;a7:E	1(K),P;I	N,P;R	a5;B	G,D;S	G,G;T	a4;a8:
B	m+0(FP),D
A	56a,G;T	a4;a9:B	Q,D;B	N,K;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:AO	D,D;T	ab

TEXT ·Fn31634(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),K;A	K,68a;V$-16,K;A	K,64a;A	K,80(D);B D,(g);A K,8a;M ·gcasmFwdFn31608(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a9;J	D,D;R	a2;B	32(G),F
A	l1+12(FP),P
A	P,Q;B	Q,72a;A(Q)(F*1),O;J	O,O;R	a0;S	F,F;T	a4;a0:E	12(P),W;A(F)(W*1),W;E(W)(O*4),W;E-4(W),W;A	W,W;A(W)(F*1),F;Aa$28,O,O;J	F,F;X	a1;A	F,F;AR(F)(F*1),F;AR	1(F),F;BSRQ	F,F;l$-32,F;BC	F;t	F,O;E	4(O),F;T	a4;a1:E-28(O),F;T	a4;a2:A	68a,F;A	F,80(G)
A D,r0+24(FP)
c
a3:B	F,G;A	56a,F;a4:A	F,56a;B	G,D
A	l0+8(FP),K
A	F,G;A	64a,N;A	K,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn31603(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a9;J	D,D;R	aa
A	l2+16(FP),G
I	G,$1;X	a5;B	F,D;A	64a,K;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn31620(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a9;J	D,D;R	aa;a5:B	F,D
A	l0+8(FP),K
A	64a,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn31625(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a9;J	D,D;R	aa;B	32(F),H
A	l0+8(FP),N
A	N,P;A(P)(H*1),P;B	72a,Q;A(H)(Q*1),O;I	O,P;Aj	a7;AZ	a6;J	P,P;AV	ac;E	12(N),O;A(O)(H*1),O
A	l1+12(FP),G
E	12(G),W;A(H)(W*1),W;E(O)(P*4),O;E-4(O),O;E(W)(P*4),W;E-4(W),W;T	ae;a6:A$-1,D;T	a8;a7:A$1,D;a8:I	D,$-1;X	ab;B	F,D;A	N,K
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn31639(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a9;J	D,D;X	a3;T	aa;a9:S	D,D
A D,r0+24(FP)
c
aa:A	D,60a;B	F,D;A	64a,K;B D,(g);A K,8a;M ·gcasmFwdFn31597(SB)
B	m+0(FP),G
I	40(G),$0;R	a9;A	60a,D;T	a2;ab:S	D,D;T	aa;ac:S	D,D;T	a8;ad:AP	P;V$-4,O;V$-4,W;ae:A	O,Y;A(Y)(H*1),Y;A	W,d;A(d)(H*1),d;I	d,Y;AM	ag;AU	af;I	P,$1;R	ad;T	ac;af:A$-1,D;T	a8;ag:A$1,D;T	a8

TEXT ·Fn31694(SB),$40-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),H;E-16(H),N;B	32(D),P;A	N,80(D);I	G,$23;AU	a5;E	140(K),N;U(N)(P*1),Q;AD$3,Q;AB	a1;E-4(H),Q;A$0,(P)(Q*1);A	K,Q;A(P)(Q*1),Q;t$-128,Q;l	Q,P;C(P),P;B	64(D),Q;j	Q,P;v	a7;B	56(D),Q;y$4,P;B(Q)(P*1),O;B	8(Q)(P*1),F;B	Ty7(SB),P;j	O,P;R	a6
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,24a;A	N,28a;B(F),N;E-4(H),G;M	N
B	m+0(FP),H
I	40(H),$0;R	a0;B	32(H),P
A	l1+12(FP),D
I	D,$23;A	D,G
A	l0+8(FP),K
A	28a,N;B	H,D;A	24a,H;T	a2;a0:
c
a1:I	G,$23;a2:E(K)(G*4),F;E	4(F),F;A	F,F;A$0,(P)(F*1);E(G)(K*1),F;E	100(F),F;A	F,F;z$0,(P)(F*1);X	a3;I	G,$2;R	a4;E	123(K),G;z$0,(P)(G*1);E	96(K),G;A$0,(P)(G*1);T	a4;a3:E	102(K),G;z$0,(P)(G*1);E	12(K),G;A$0,(P)(G*1);a4:U(P)(N*1),G;s$240,G;z	CL,(P)(N*1);a5:A	H,80(D)
c
a6:B	O,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);AO	D,D

TEXT ·Fn31769(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
A	80(D),P;A	96(D),Q;A	P,O;t	Q,P;I	P,$65536;AI	a0;M Hp24(SB);T	a8;a0:B	32(D),P;E-16(O),Q;A	Q,80(D);E	92(K),Q;A	K,W;A(W)(P*1),W;V$232,W;l	P,W;C(W),W;B	64(D),Y;A(Q)(P*1),P;j	Y,W;v	a7;B	56(D),Q;y$4,W;B(Q)(W*1),Y;B	8(Q)(W*1),F;B	Ty14(SB),Q;j	Y,Q;R	a6
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	O,76a;A	P,72a;B(F),P;E-12(O),Q;A	K,G;A	H,N;A	Q,K;k$-40;M	P;k$40
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F
A	l3+20(FP),P
A	P,Q;A(Q)(F*1),F;J	F,F;AV	a1;S	G,G;T	a5;a1:B	Q,88a;A	72a,F;I	F,$1;AW	DL;U	DL,H
A	l0+8(FP),K
A	l1+12(FP),G
A	l2+16(FP),N
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn31770(SB);B 32a,D
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),H;B	88a,P;A(P)(H*1),P;J	P,P;AV	a2;B	F,D;S	G,G;T	a5;a2:B	D,80a;A	76a,P;V$-12,P;A(P)(H*1),K;E-2440562(D),H;Az	X0,X0;BB	H,X0;B	F,D;A$1,G
A	l3+20(FP),N
B D,(g);A K,8a;w X0,16a;A G,24a;A N,28a;M ·gcasmFwdFn31771(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+24(FP)
c
a4:B	80a,G;t	G,D;E	2440587(D),G;B	F,D;a5:A	76a,F;A	F,80(D);A	G,D
A D,r0+24(FP)
c
a6:B	Y,D;B	Q,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:AO	D,D;T	a8

TEXT ·Fn31794(SB),$32-12
L
B m+0(FP),D
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	ad;a0:
B	D,m+0(FP)
B	32(D),H;E-32(P),N;A	N,80(D);B	·_consts+1488(SB),N;A(H)(N*1),K;J	K,K;X	a1;A	K,N;A(N)(H*1),N;V$4,N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	ac;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty4(SB),H;j	P,H;R	ab;B(F),G;M	G
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;B	·_consts+1488(SB),N;A$0,(H)(N*1);a1:B	·_consts+1496(SB),N;A(H)(N*1),K;J	K,K;X	a2;A	K,N;A(H)(N*1),N;V$4,N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	aa;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty4(SB),H;j	P,H;R	a9;B(F),G;M	G
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;B	·_consts+1496(SB),N;A$0,(H)(N*1);a2:B	·_consts+1504(SB),N;A(H)(N*1),K;J	K,K;X	a5;A	K,N;A(H)(N*1),N;V$4,N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	a8;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty4(SB),H;j	P,H;R	a7;B(F),G;M	G
B	m+0(FP),G
I	40(G),$0;X	a4;a3:S	D,D
A D,r0+8(FP)
c
a4:B	32(G),H;B	·_consts+1504(SB),F;A$0,(H)(F*1);T	a6;a5:B	D,G;a6:l	·_consts+1512(SB),H;A$0,(H);V$32,80(G);A$1,D
A D,r0+8(FP)
c
a7:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ac:M	Tbnd(SB);ad:T	ad

TEXT ·Fn31838(SB),$32-12
L
B m+0(FP),D
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	ad;a0:
B	D,m+0(FP)
B	32(D),H;E-32(P),N;A	N,80(D);B	·_consts+1520(SB),N;A(H)(N*1),K;J	K,K;X	a1;A	K,N;A(N)(H*1),N;V$4,N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	ac;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty4(SB),H;j	P,H;R	ab;B(F),G;M	G
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;B	·_consts+1520(SB),N;A$0,(H)(N*1);a1:B	·_consts+1528(SB),N;A(H)(N*1),K;J	K,K;X	a2;A	K,N;A(H)(N*1),N;V$4,N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	aa;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty4(SB),H;j	P,H;R	a9;B(F),G;M	G
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;B	·_consts+1528(SB),N;A$0,(H)(N*1);a2:B	·_consts+1536(SB),N;A(H)(N*1),K;J	K,K;X	a5;A	K,N;A(H)(N*1),N;V$4,N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	a8;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty4(SB),H;j	P,H;R	a7;B(F),G;M	G
B	m+0(FP),G
I	40(G),$0;X	a4;a3:S	D,D
A D,r0+8(FP)
c
a4:B	32(G),H;B	·_consts+1536(SB),F;A$0,(H)(F*1);T	a6;a5:B	D,G;a6:l	·_consts+1544(SB),H;A$0,(H);V$32,80(G);A$1,D
A D,r0+8(FP)
c
a7:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ac:M	Tbnd(SB);ad:T	ad

TEXT ·Fn31941(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;t	H,F;I	F,$65536;AI	a0;M Hp24(SB);T	a9;a0:B	32(D),F;E-16(N),H;A	H,80(D);E	112(K),H;A(F)(H*1),F;J	F,F;X	a6
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,60a;A	H,56a;A$2436,K;B D,(g);A K,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a4;J	D,D;R	a2;B	32(G),F;A	56a,H;A(H)(F*1),K;J	K,K;X	a1;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn31909(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a4;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),F;A	56a,H;a1:A$0,(F)(H*1);B	G,D;A	60a,N;T	a6;a2:A	D,K;B	G,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn31892(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),H;A	56a,N;A(N)(H*1),N;V$744,N;A(N)(H*1),K;J	K,K;X	a3;A	K,P;A(P)(H*1),P;V$4,P;l	P,H;C(H),H;B	64(F),P;j	P,H;v	a8;B	56(F),P;y$4,H;B(P)(H*1),Q;B	8(P)(H*1),H;B	Ty4(SB),P;j	Q,P;R	a7;A	D,52a;A	N,56a;B(H),G;B	F,D;B	H,F;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),H;A	52a,D
B	m+0(FP),F
A	56a,N;a3:A	D,(H)(N*1);A	60a,G;E-4(G),N;A$0,(H)(N*1);V$-4,G;B	F,D
A	l0+8(FP),K
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn31908(SB)
B	m+0(FP),F
I	40(F),$0;X	a5;a4:
c
a5:B	F,D;A	60a,N;a6:A	N,80(D)
c
a7:B	Q,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn31973(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	a8;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	P,68a;B	32(D),H;E-80(P),N;A	N,80(D);E	112(K),N;A(H)(N*1),N;J	N,N;X	a1;E-4(P),N;A$0,(H)(N*1);E-8(P),N;A$25895776,(H)(N*1);A	K,N;A(N)(H*1),Q;V$272,Q;l	Q,H;C(H),H;B	64(D),Q;j	Q,H;v	a7;B	56(D),Q;y$4,H;B(H)(Q*1),O;B	8(H)(Q*1),F;B	Ty2(SB),H;j	O,H;R	a6
A	K,l0+8(FP)
B	N,72a;B(F),H;k$-32;M	H;k$32
B	m+0(FP),H
I	40(H),$0;R	a3
A	l1+12(FP),K
A	D,G;B	H,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35527(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;B	72a,N;A(N)(H*1),N;V$156,N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	a5;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty3(SB),K;j	P,K;R	a4;B(F),G
A	l0+8(FP),K
k$-32;M	G;k$32
B	m+0(FP),G
I	40(G),$0;R	a3;A	68a,K;E-72(K),F;A	F,64a;E-4(K),P;A	F,K;A	D,N;A$1,H;B	G,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn32682(SB)
B	m+0(FP),D
I	40(D),$0;R	a3
A	l1+12(FP),K
A	64a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35529(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a3;A	64a,K;B D,(g);A K,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;T	a2;a1:A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn35503(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;a2:A	68a,F;A	F,80(G)
A	l1+12(FP),D
A D,r0+16(FP)
c
a3:S	D,D
A D,r0+16(FP)
c
a4:B	P,D;B	Ty1(SB),G;M	Tsig(SB);a5:M	Tbnd(SB);a6:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn32311(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);B D,(g);A K,8a;M ·gcasmFwdFn32060(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a9;A	D,52a;B	32(G),F;A	D,H;B	H,56a;A$25852304,(F)(H*1);E	76(D),K;B	G,D
A	l2+16(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn34402(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a9;A	D,48a;A	52a,K;V$112,K;B	F,D
A	l3+20(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn34472(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a9;B	32(D),F;A	52a,K;E	225(K),H;B$0,(F)(H*1);E	220(K),H;B$0,(F)(H*1);E	212(K),H;B$0,(F)(H*1);E	236(K),H;B$0,(F)(H*1);E	244(K),H;B$0,(F)(H*1);E	252(K),H;E	264(K),P;A$0,(F)(P*1);E	260(K),P;A$0,(F)(P*1);E	256(K),P;A	K,(F)(P*1);A	H,H;A$25852656,(F)(H*1);E	268(K),H;E	280(K),P;A$1,(F)(P*1);E	276(K),P;A$0,(F)(P*1);E	272(K),P;A	K,(F)(P*1);A	H,H;A$25852656,(F)(H*1);A	48a,H;E	4(H),P;U(F)(P*1),P;J	P,P;R	a0;A$9844351,Q;T	a2;a0:I	P,$1;R	a1;E	19(H),Q;J	P,P;T	a2;a1:I	P,$2;R	a8;E	28(H),O;A(F)(O*1),O;V$4,O;A(F)(O*1),O;J	O,O;A$9844351,Q;u	O,Q;J	P,P;a2:X	a5;I	P,$1;X	a4;I	P,$2;X	a3;M Hp24(SB);T	ad;a3:V$28,H;A(F)(H*1),H;V$4,H;A(F)(H*1),F;J	F,F;A$9844351,H;u	F,H;T	a7;a4:E	19(H),F;T	a6;a5:A$9844351,F;a6:A	F,H;a7:A	Q,G;A	H,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn32067(SB)
B	m+0(FP),D
I	40(D),$0;R	a9;B	32(D),H;B	56a,P;A(P)(H*1),P;V$40,P;l	P,H;C(H),H;B	64(D),P;j	P,H;v	ac;B	56(D),P;y$4,H;B(P)(H*1),Q;B	8(P)(H*1),F;B	Ty14(SB),K;j	Q,K;R	ab;B(F),H;A	52a,K
A	l1+12(FP),G
A	l3+20(FP),N
k$-24;M	H;k$24
B	m+0(FP),H
I	40(H),$0;R	a9;A	52a,D
A D,r0+24(FP)
c
a8:M Hp24(SB);T	aa;a9:S	D,D
A D,r0+24(FP)
c
aa:T	aa;ab:B	Q,D;B	Ty1(SB),G;M	Tsig(SB);ac:M	Tbnd(SB);ad:AO	D,D;T	ad

TEXT ·Fn32411(SB),$40-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	N,H;A(F)(H*1),H;J	H,H;AZ	a5;A	G,H;A(F)(H*1),N;V$8,N;U(F)(N*1),N;AK$7,N;J	N,N;X	a0;E	16(K),N;U(F)(N*1),P;AG$1,P;z	R8B,(F)(N*1);a0:A(F)(H*1),H;E	8(H),N;U(F)(N*1),N;J$48,N;R	a7;A	N,P;s$64,N;AK$6,N;J	N,N;R	a6;E	9(H),N;U(N)(F*1),N;J	N,N;X	a1;S	F,F;T	a3;a1:A	H,H;A(F)(H*1),F;I	F,$1;X	a2;S	F,F;T	a3;a2:J$112,P;AW	DL;U	DL,F;a3:J	F,F;R	a5
B	D,m+0(FP)
A	K,l0+8(FP)
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn32428(SB)
B	m+0(FP),D
I	40(D),$0;R	a4
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn32402(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:
c
a5:
c
a6:E	16(K),D;U(F)(D*1),G;AG$2,G;z	CL,(F)(D*1)
c
a7:E	16(K),D;U(F)(D*1),G;AG$4,G;z	CL,(F)(D*1)
c

TEXT ·Fn325(SB),$0-40
L
B m+0(FP),D
B l0+8(FP),K
B l1+16(FP),G
B l2+24(FP),N
AE	AL,(D);B	K,F;Aw$63,K;B	D,H;B$-6640827866535438581,D;B	F,P;An	F;l	P,F;B	F,Q;Aw$6,F;Ay	K,F;BD$100,F,F;Aw$8,Q;Ay	K,Q;BD$400,Q,K;B	P,Q;Ay	F,P;B	Q,F;Ay	K,Q;AA$3,F;R	a1;AA	P,P;X	a0;A$9854368,D;T	a2;a0:AA	Q,Q;R	a1;A$9854368,D;T	a2;a1:A$9854432,D;a2:B	32(H),F;E(D)(G*4),G;A	G,G;l	F,G;C(G),G;B	P,F;Aw$63,P;s$100,P;l	P,F;B	Q,K;Aw$63,Q;s$400,Q;l	Q,K;AR(N)(F*1),H;At$2,F;l	H,F;n	K,K;At$1,K;A$2748779070,H;An	H,K;At$37,K;V	K,K;A	K,K;Ay	K,F;AR(G)(F*1),K;AR(F)(G*1),G;AR	6(G),G;B$5270498306774157605,D;An	G;Aw$1,F;Aw$63,G;Ay	G,F;AR(F)(F*2),G;AR(F)(G*2),G;Ay	G,K;AR	6(K),G;Aw$63,G;s$7,G;AR(G)(K*1),F;AR(G)(K*1),D;AR	6(D),D;j	F,$-6;A$7,G;CMOVQEQ	G,D
B D,r0+32(FP)
c

TEXT ·Fn32760(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);I	G,K;X	a7;B	32(D),F;A	K,H;A(H)(F*1),H;V$-4,H;A	H,H;A(H)(F*1),H;V$4,H;A(F)(H*1),H;A	G,N;A(N)(F*1),N;V$-4,N;A	N,N;A(N)(F*1),N;V$4,N;A(F)(N*1),N;I	N,H;R	a6;E	80(K),H;A(H)(F*1),H;E	80(G),N;A(N)(F*1),N;I	N,H;R	a5;E	84(K),H;A(F)(H*1),H;E	84(G),N;A(F)(N*1),N;I	N,H;R	a4;E	88(K),H;A(F)(H*1),H;E	88(G),N;A(F)(N*1),N;I	N,H;R	a3;E	92(K),H;A(F)(H*1),H;E	92(G),N;A(F)(N*1),N;I	N,H;R	a2;E	76(K),H;U(H)(F*1),H;E	76(G),N;U(N)(F*1),N;I	N,H;R	a1;E	96(K),H;U(H)(F*1),H;E	96(G),N;U(N)(F*1),N;I	N,H;R	a0;E	98(K),H;E	98(G),N;T	aa;a0:S	D,D;T	a8;a1:S	D,D;T	a8;a2:S	D,D;T	a8;a3:S	D,D;T	a8;a4:S	D,D;T	a8;a5:S	D,D;T	a8;a6:S	D,D;T	a8;a7:A$1,D
A D,r0+16(FP)
c
a8:
A D,r0+16(FP)
c
a9:V$2,H;V$2,N;aa:A	N,P;A	H,Q;n(Q)(F*1),Q;n(P)(F*1),P;J	Q,Q;X	ab;I	Q,P;X	a9;ab:I	Q,P;X	ac;S	D,D;T	a8;ac:E	97(K),H;U(H)(F*1),H;E	97(G),N;U(N)(F*1),N;I	N,H;X	ad;S	D,D;T	a8;ad:V$108,K;A(F)(K*1),K;V$108,G;A(F)(G*1),G;I	G,K;AW	CL;U	CL,D;T	a8

TEXT ·Fn3288(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	aa;a0:B	32(D),H;E-32(P),N;A	N,80(D);E	16(K),N;B	·_consts+200(SB),P;A(P)(H*1),P;V$292,P;l	H,P;C(P),P;B	64(D),Q;A(N)(H*1),H;j	Q,P;v	a9;B	56(D),N;y$4,P;B(P)(N*1),Q;B	8(P)(N*1),F;B	Ty3(SB),N;j	Q,N;R	a8
B	D,m+0(FP)
A	K,l0+8(FP)
B(F),G;A	H,K;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	a3;A	D,52a;A	D,K;B	G,D
A	l0+8(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13604(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H
A	l0+8(FP),P
V$-8,P;A	P,P;A(P)(H*1),K;J	K,K;X	a2;A	K,N;A(N)(H*1),N;V$48,N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	a7;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty3(SB),H;j	P,H;R	a6;B(F),G;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;A	52a,H;E-4(H),P;A	P,P;z$1,(F)(P*1);J	D,D;X	a1;E-8(H),K;A	K,K;A	D,(F)(K*1);T	a5;a1:B	G,D;S	K,K;A$8927104,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;B	F,G;A	52a,H;T	a5;a2:S	K,K;A$8927133,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:B	F,G;A	52a,H;a5:V$32,80(G);A	H,D
A D,r0+16(FP)
c
a6:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:B	Q,D;B	N,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:AO	D,D;T	aa

TEXT ·Fn32904(SB),$88-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;A	80(D),G;A	G,60a;E-80(G),H;A	H,80(D);E	72(K),H;z$0,(F)(H*1);E	68(K),H;A$10,(F)(H*1);E	8(K),H;AY$2,(F)(H*1);E	4(K),H;A$26254004,(F)(H*1);A	K,H;A$25866104,(F)(H*1);E-68(G),H;A$25866120,(F)(H*1);E-64(G),P;A	P,68a;E-60(G),Q;AY$8,(F)(Q*1);A	P,O;A$26254004,(F)(O*1);E-68(G),O;A	O,O;A(O)(F*1),O;J	O,O;R	a0;AY$2,(F)(Q*1);T	a3;a0:A	H,76a;A	Q,72a;A	O,64a;A	O,K;B D,(g);A K,8a;M ·gcasmFwdFn35766(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;A	72a,H;n(F)(H*1),N;I	D,$1023;AZ	a1;s$31,N;A	D,P;AC$5,D;AG	N,D;A	D,N;A	P,D;A	60a,P;T	a2;a1:A	60a,P;E-56(P),Q;A	D,(F)(Q*1);AG$-32,N;a2:E-48(P),Q;A	64a,O;A	O,(F)(Q*1);AY	N,(F)(H*1);E-52(P),H;E	1(D),Q;A	Q,(F)(H*1);B	G,D;A	P,G
A	l0+8(FP),K
A	76a,H;A	68a,P;a3:A(F)(H*1),H;E-72(G),Q;A	H,(F)(Q*1);V$4,K;A	P,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn35515(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;B	·_consts+1552(SB),F;U(G)(F*1),F
A	l0+8(FP),H
E	77(H),N;z	DL,(G)(N*1);B	·_consts+1560(SB),F;A(F)(G*1),F;V$73,H;A	F,(G)(H*1);A	68a,K;B D,(g);A K,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a5;a4:
c
a5:A	60a,D;A	D,80(G)
c

TEXT ·Fn33115(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);J	G,G;X	a0;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn33112(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a7
A D,r0+24(FP)
c
a0:
A	N,l2+16(FP)
A	N,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn33113(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;B	32(F),G
A	l2+16(FP),H
A	H,H;A(H)(G*1),N;J	N,N;AV	a1;S	D,D;T	a9;a1:A	D,60a;B	H,72a;E	16(D),H;A(H)(G*1),G;A	G,56a;B	F,D;A$16,K;B D,(g);A K,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;J	D,D;R	a3;B	32(G),F;B	72a,H;A(H)(F*1),N;J	N,N;AV	a2;S	K,K;T	a6;a2:A$7,(F)(H*1);S	K,K;T	a6;a3:A	D,68a;A	D,K;B	G,D;A	56a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn33103(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a7;B	32(D),H;B	72a,N;A(N)(H*1),P;J	P,P;AV	a4;B	D,G;A	68a,K;T	a6;a4:A	68a,K;E	12(K),P;A(P)(H*1),P;J	P,P;AZ	a5;B	D,G;T	a6;a5:A	P,(H)(N*1);A	K,N;A(N)(H*1),N;V$4,N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	ab;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty4(SB),H;j	P,H;R	aa;B(F),G;k$-32;M	G;k$32
B	m+0(FP),D
I	40(D),$0;R	a7;B	D,G;S	K,K;a6:A	K,64a;B	G,D;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn34825(SB)
B	m+0(FP),G
I	40(G),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:A	64a,D;a9:
A D,r0+24(FP)
c
aa:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);AO	D,D

TEXT ·Fn33200(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;V$8,K;A(K)(F*1),K;E	8(K),H;A(H)(F*1),H;E	4(K),N;l	F,N;AN(N),N;A	N,P;AK$5,N;J	P,P;Ah	H,N;I	G,N;AI	a0;E(G)(G*1),H;T	a2;a0:A	G,D
A D,r0+16(FP)
c
a1:V$2,H;a2:I	N,G;v	a4;E	16(K),Q;A(Q)(F*1),Q;AD$1,P;AB	a3;E	6(K),Q;a3:V	H,Q;A	Q,Q;n(F)(Q*1),Q;T	a5;a4:A$65535,Q;a5:I	Q,$255;AU	a6;B	·_consts+1568(SB),O;V	O,Q;U(F)(Q*1),Q;AK$2,Q;s$1,Q;T	a8;a6:E-8206(Q),O;I	O,$27;v	a7;S	Q,Q;T	a8;a7:V$-8232,Q;I	Q,$-24;Au	R9B;U	R9B,Q;a8:J	Q,Q;X	a0;q	G;I	N,G;AZ	a1;T	a0

TEXT ·Fn33404(SB),$88-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
A	80(D),F;E-32(F),Q;B	32(D),O;A	Q,80(D);J	G,G;AW	R9B;U	R9B,Q;J	N,N;AS	R11B;U	R11B,W;J	Q,W;X	a0;S	G,G;T	a3;a0:J	P,P;AI	a1;S	G,G;T	a3;a1:A$1,Q;u	H,Q;J	Q,Q;R	a2;S	G,G;T	a3;a2:
B	D,m+0(FP)
A	F,64a;E-1(F),Q;z$0,(O)(Q*1);E-12(F),Q;A	Q,76a;B$0,(O)(Q*1);E-16(F),Q;E-1(F),W;E-20(F),Y;E-24(F),d;E-28(F),Z;A	Z,72a;E-24(F),D;V$-28,F;A	F,68a;J	H,H;A$0,F;u	P,F;A	F,(O)(Q*1);u	H,W;A	W,(O)(Y*1);A$25881720,(O)(d*1);A$0,(O)(Z*1);A	D,H;A	68a,P
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn33401(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),G;A	76a,K;A(G)(K*1),K;A	72a,H;A(G)(H*1),G;J	G,G;A$0,G;CMOVLLE	K,G;B	F,D;A	64a,F;a3:A	F,80(D);A	G,D
A D,r0+32(FP)
c
a4:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn33439(SB),$48-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
B	32(D),F;A	P,Q;A(Q)(F*1),F;J	F,F;AZ	a7
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	P,l4+24(FP)
B	Q,32a;A$28248324,K;B D,(g);A K,8a;M ·gcasmFwdFn35368(SB)
B	m+0(FP),D
I	40(D),$0;R	a0;B	32(D),F
A	l0+8(FP),K
E	116(K),H;U(F)(H*1),H;J	H,H;R	a2
A	l4+24(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn33436(SB)
B	m+0(FP),D
I	40(D),$0;X	a1;a0:
c
a1:B	32(D),F;a2:l	·_consts+1576(SB),F;A(F),K;B D,(g);A K,8a;M ·gcasmFwdFn37808(SB)
B	m+0(FP),G
B	32(G),G;B	32a,F;A(F)(G*1),F;J	F,F;AZ	a7
A	l0+8(FP),D
E	120(D),F;A(F)(G*1),F
A	l1+12(FP),K
A	K,K;A	F,(G)(K*1);E	128(D),F;A(F)(G*1),F;J	F,F;R	a3
A	l3+20(FP),K
S	F,F;T	a6;a3:
A	l3+20(FP),K
A	K,H;A(H)(G*1),H;J	H,H;AZ	a4
A	l2+16(FP),N
T	a5;a4:
A	l2+16(FP),N
A	N,P;A	F,(G)(P*1);a5:SETGT	DL;U	DL,F;I	H,F;AV	a6;V$132,D;A(D)(G*1),D;E(N)(F*4),H;A	H,H;A	D,(G)(H*1);q	F;a6:A	K,D;A	F,(G)(D*1);a7:
c

TEXT ·Fn33502(SB),$80-32
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
A	80(D),F;E-80(F),O;B	32(D),W;A	O,80(D);J	G,G;Aj	a3;I	H,G;AV	a3
B	D,m+0(FP)
A	F,64a;J	P,P;R	a0;AC$6,G;E(N)(G*1),F;E(N)(G*1),P;E	8(P),P;A	P,P;A(W)(P*1),P;E(N)(G*1),Q;E	4(Q),Q;A	Q,Q;l	W,Q;AN(Q),H;A	H,Q;AK$5,Q;J	H,H;Ah	P,Q;A	F,G;S	N,N;A	Q,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn35560(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;B	F,D;A	64a,F;T	a3;a0:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	Q,l5+28(FP)
E-60(F),O;AY$2,(W)(O*1);E-64(F),O;A$26254004,(W)(O*1);E-68(F),K;A	K,68a;A	P,G;A$1,N;A	N,H;A	Q,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn34828(SB)
B	m+0(FP),D
I	40(D),$0;R	a1
A	l1+12(FP),F
AC$6,F
A	l2+16(FP),P
E(P)(F*1),G;A	68a,K
A	l0+8(FP),N
A	l5+28(FP),H
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn34829(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;A	68a,K;B D,(g);A K,8a;M ·gcasmFwdFn34827(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a2;a1:
c
a2:B	G,D;A	64a,F;a3:A	F,80(D)
c

TEXT ·Fn33548(SB),$48-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(K),H;A(H)(F*1),H;A	K,N;A(F)(N*1),N;E	8(N),P;A(F)(P*1),P;E	4(N),Q;l	F,Q;AN(Q),Q;A	Q,O;AK$5,Q;J	O,O;Ah	P,Q;I	H,Q;AM	a0;A$65535,F;T	a9;a0:E	16(N),P;A(P)(F*1),P;AD$1,O;AB	a1;E	6(N),W;T	a2;a1:A	P,W;a2:E(W)(H*2),W;A	W,W;n(W)(F*1),W;A	W,Y;s$64512,W;I	W,$55296;R	a8;E	8(K),W;E	1(H),d;A(F)(W*1),W;I	W,d;AV	a8;I	H,Q;AM	a3;A$65535,O;T	a6;a3:AD$1,O;AB	a4;E	6(N),P;a4:E(P)(H*2),N;A	N,N;n(N)(F*1),N;A	N,O;s$63488,N;I	N,$55296;R	a6;AD$10,O;AM	a5;I	Q,d;X	a6;E(P)(H*2),H;E	2(H),H;A	H,H;n(H)(F*1),F;A	F,H;s$64512,F;I	F,$56320;R	a6;AC$10,O;E(H)(O*1),F;E-56613888(F),F;T	a7;a5:J	H,H;AV	a6;E(P)(H*2),H;E-2(H),H;A	H,H;n(H)(F*1),F;A	F,H;s$64512,F;I	F,$55296;R	a6;AC$10,H;E(O)(H*1),N;E-56613888(N),N;A	N,O;a6:A	O,F;a7:I	F,$-1;R	a9;S	D,D
A D,r0+16(FP)
c
a8:A	Y,F;s$63488,Y;I	Y,$55296;X	ab;a9:
B	D,m+0(FP)
A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35425(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	aa;S	D,D
A D,r0+16(FP)
c
aa:J	D,D;AS	CL;U	CL,D
A D,r0+16(FP)
c
ab:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn33761(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);A$88,K;B D,(g);A K,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a0;J	D,D;X	a4;A	D,44a;B	32(G),F;A	D,H;B	H,48a;A$25887556,(F)(H*1);E	4(D),K
A	l0+8(FP),F
V$4,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a0;B	32(D),G;B	48a,F;A$25887664,(G)(F*1)
A	l0+8(FP),F
V$68,F;B(F)(G*1),F;A	44a,H;V$68,H;B	F,(G)(H*1);A$32,K;B D,(g);A K,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a1;a0:S	D,D
A D,r0+16(FP)
c
a1:B	32(G),G;J	D,D;X	a2
A	l0+8(FP),F
E	76(F),K;A(K)(G*1),K;A	D,H;A$25866260,(G)(H*1);E	4(K),H;A(H)(G*1),H;E	4(D),N;A	H,(G)(N*1);E	8(K),H;B(H)(G*1),H;E	8(D),N;B	H,(G)(N*1);E	16(K),H;B(H)(G*1),H;E	16(D),N;B	H,(G)(N*1);V$24,K;B(K)(G*1),K;E	24(D),H;B	K,(G)(H*1);T	a3;a2:
A	l0+8(FP),F
a3:A	44a,K;E	76(K),H;A	D,(G)(H*1);V$80,F;B(F)(G*1),F;E	80(K),H;B	F,(G)(H*1);A	K,D;a4:
A D,r0+16(FP)
c

TEXT ·Fn33781(SB),$0-44
L
B m+0(FP),D
C l0+8(FP),K
w l1+16(FP),X0
C l2+24(FP),G
C l3+28(FP),N
C l4+32(FP),H
C l5+36(FP),P
B	32(D),F;E	80(K),Q;A(Q)(F*1),Q;J	Q,Q;AV	a0;E	84(K),O;A(O)(F*1),O;V$76,K;A(K)(F*1),K;E	1(Q),W;E(O)(Q*8),Q;E-8(Q),Q;T	a2;a0:S	D,D
A D,r0+40(FP)
c
a1:V$-8,Q;A	O,W;a2:A	Q,O;w(F)(O*1),X1;I	K,$2;X	a3;Az	X2,X2;BB	G,X2;Ac	X2,X1;a3:J	K,K;R	a4;Az	X2,X2;BB	N,X2;Ac	X2,X1;a4:Am	X1,X0;AU	a5;AW	R12B;SETPC	R10B;s	O,Y;U	R12B,O;J	H,H;AS	R12B;U	R12B,Y;J	Y,O;R	a5;E-1(W),O;I	O,$2;AI	a1;S	D,D
A D,r0+40(FP)
c
a5:A	P,G;w	X1,(F)(G*1);A$1,D
A D,r0+40(FP)
c

TEXT ·Fn33787(SB),$48-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),H;A	96(D),N;A	H,P;t	N,H;B	32(D),N;I	H,$65536;AI	a0;M Hp24(SB);T	af;a0:E-32(P),H;A	H,80(D);I	G,K;X	a5
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
E	8(G),H;w(N)(H*1),X0;E	8(K),H;w	X0,(N)(H*1);E	16(G),H;E	16(K),P;A	P,36a;A(P)(N*1),Q;A(H)(N*1),H;J	Q,Q;X	a1;A	Q,O;A(O)(N*1),O;V$4,O;l	O,N;C(N),N;B	64(D),O;j	O,N;v	ae;B	56(D),O;y$4,N;B(N)(O*1),W;B	8(N)(O*1),F;B	Ty4(SB),N;j	W,N;R	ad;A	H,32a;B(F),G;A	Q,K;M	G
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),N
A	l1+12(FP),G
A	l0+8(FP),K
A	32a,H;A	36a,P;a1:A	H,Q;A(N)(Q*1),Q;V$12,Q;l	Q,N;C(N),N;B	64(D),Q;j	Q,N;v	ac;B	56(D),Q;y$4,N;B(N)(Q*1),O;B	8(N)(Q*1),F;B	Ty3(SB),N;j	O,N;R	ab;B(F),G;A	H,K;M	G
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),H;A	36a,N;A	D,(H)(N*1)
A	l1+12(FP),N
V$20,N
A	l0+8(FP),P
V$20,P;A	P,36a;A(P)(H*1),K;A(N)(H*1),N;J	K,K;X	a2;A	K,Q;A(Q)(H*1),Q;V$4,Q;l	Q,H;C(H),H;B	64(G),Q;j	Q,H;v	aa;B	56(G),Q;y$4,H;B(H)(Q*1),D;B	8(H)(Q*1),F;B	Ty4(SB),H;j	D,H;R	a9;A	N,28a;B(F),H;B	G,D;M	H
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;B	D,G;A	28a,N;A	36a,P;a2:A	N,Q;A(H)(Q*1),Q;V$12,Q;l	Q,H;C(H),H;B	64(G),Q;j	Q,H;v	a8;B	56(G),Q;y$4,H;B(H)(Q*1),D;B	8(H)(Q*1),F;B	Ty3(SB),K;j	D,K;R	a7;B(F),H;B	G,D;A	N,K;M	H
B	m+0(FP),G
I	40(G),$0;X	a4;a3:
c
a4:B	32(G),F;A	36a,K;A	D,(F)(K*1);T	a6;a5:B	D,G;a6:V$32,80(G)
c
a7:B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:B	H,K;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:B	O,D;B	N,K;B	Ty1(SB),G;M	Tsig(SB);ac:M	Tbnd(SB);ad:B	W,D;B	N,K;B	Ty1(SB),G;M	Tsig(SB);ae:M	Tbnd(SB);af:T	af

TEXT ·Fn33794(SB),$40-12
L
B m+0(FP),D
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;Aj	a0
B	D,m+0(FP)
E-32(P),H;B	32(D),N;A	H,80(D);A$-156,G;T	a3;a0:M Hp24(SB);a1:AO	D,D;T	a1;a2:V$12,G;a3:A	G,28a;B	·_consts+1584(SB),H;V	G,H;A(N)(H*1),H;J	H,H;X	a4;B	64(D),N;C	H,H;j	N,H;v	ad;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(H)(N*1),F;B	Ty15(SB),K;j	P,K;R	ac;B(F),G;M	G
B	m+0(FP),D
I	40(D),$0;R	a7;B	32(D),N;B	·_consts+1584(SB),H;A	28a,P;V	P,H;A$0,(N)(H*1);A	P,G;a4:B	·_consts+1592(SB),H;V	G,H;A(N)(H*1),H;J	H,H;X	a5;B	64(D),N;C	H,H;j	N,H;v	ab;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(H)(N*1),F;B	Ty15(SB),K;j	P,K;R	aa;B(F),G;M	G
B	m+0(FP),D
I	40(D),$0;R	a7;B	32(D),N;B	·_consts+1592(SB),H;A	28a,P;V	P,H;A$0,(N)(H*1);A	P,G;a5:B	·_consts+1600(SB),H;V	G,H;A(N)(H*1),H;J	H,H;X	a6;B	64(D),N;C	H,H;j	N,H;v	a9;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(H)(N*1),F;B	Ty15(SB),K;j	P,K;R	a8;B(F),G;M	G
B	m+0(FP),D
I	40(D),$0;R	a7;B	32(D),N;B	·_consts+1600(SB),H;A	28a,P;V	P,H;A$0,(N)(H*1);A	P,G;a6:I	G,$-12;R	a2;V$32,80(D);A$1,D
A D,r0+8(FP)
c
a7:S	D,D
A D,r0+8(FP)
c
a8:B	P,D;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:B	P,D;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:B	P,D;B	Ty1(SB),G;M	Tsig(SB);ad:M	Tbnd(SB);AO	D,D

TEXT ·Fn33800(SB),$8-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	N,H;A(H)(F*1),N;J	N,N;AZ	a9;A	K,N;A(N)(F*1),N;I	N,$25880872;R	a8;J	G,G;R	a1;E	60(K),G;U(G)(F*1),G;J	G,G;R	a0;E	12(K),G;A(G)(F*1),G;V$88,G;T	a2;a0:E	20(K),G;T	a2;a1:I	G,$1;R	a7;E	20(K),G;a2:E	4(G),K;U(K)(F*1),K;J	K,K;X	a6;I	K,$1;X	a4;I	K,$2;X	a3;M Hp24(SB);T	ab;a3:V$28,G;A(G)(F*1),G;V$4,G;A(G)(F*1),G;J	G,G;R	a5;A$9844351,G;T	a5;a4:V$19,G;a5:A	G,K;U(F)(K*1),F;J	F,F;A$8476035,F;u	G,F;T	aa;a6:S	F,F;T	aa;a7:A$1,(F)(H*1);S	F,F;T	aa;a8:A$16,(F)(H*1);S	D,D
A D,r0+24(FP)
c
a9:S	F,F;aa:A	F,D
A D,r0+24(FP)
c
ab:T	ab

TEXT ·Fn33873(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;A	80(D),P;E-80(P),Q;A	Q,80(D);A	H,H;A(H)(F*1),Q;J	Q,Q;AV	a0;S	G,G;T	ai;a0:J	K,K;X	ah;J	G,G;R	a1;J	N,N;R	ah;a1:A	K,Q;A(Q)(F*1),Q;I	Q,$25880872;X	a2;A$16,(F)(H*1);S	G,G;T	ai;a2:
B	D,m+0(FP)
A	P,40a;B	H,64a;E-68(P),Q;A	G,(F)(Q*1);E-64(P),G;A	G,52a;E-60(P),O;AY$8,(F)(O*1);A	G,W;A$26254004,(F)(W*1);E-68(P),W;A	W,W;A(W)(F*1),W;J	W,W;R	a3;AY$2,(F)(O*1);T	ad;a3:I	N,$-1;Aj	a8;AW	R12B;U	R12B,Y;AD$31,N;SETCC	R13B;U	R13B,d;J	d,Y;R	a8;AD$31,N;AM	a4;I	N,$-1;T	a5;a4:I	N,$-1;R	a7;a5:X	a6;A	N,Y;A$8,d;T	aa;a6:
A	K,l0+8(FP)
A	N,l2+16(FP)
A	Q,60a;A	O,56a;A	W,48a;A	W,K;B D,(g);A K,8a;M ·gcasmFwdFn35766(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;A	56a,H;n(H)(F*1),N;A	52a,G
A	l0+8(FP),K
A	40a,P;A	60a,Q;A	H,O;A	48a,W
A	l2+16(FP),Y
A	N,d;B	64a,H;A	D,N
B	m+0(FP),D
T	aa;a7:E(W)(N*2),Y;A	Y,Y;n(Y)(F*1),Y;J	Y,Y;X	a9;a8:AY$1,(F)(O*1);E-52(P),N;B$0,(F)(N*1);T	ad;a9:A	N,Y;A$8,d;aa:I	N,$1023;AZ	ab;s$31,d;A	N,Z;AC$5,N;AG	N,d;AD$31,Y;T	ac;ab:E-56(P),Z;A	N,(F)(Z*1);AG$-32,d;AD$31,Y;A	N,Z;ac:Au	DIB;E-48(P),Y;A	W,(F)(Y*1);AY	d,(F)(O*1);E-52(P),O;U	DIB,N;V	Z,N;A	N,(F)(O*1);ad:A(F)(Q*1),H;E-72(P),N;A	H,(F)(N*1);B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn33408(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	af;A	D,44a;J	D,D;R	ae;B	32(F),G;B	64a,H;A$7,(G)(H*1);ae:B	F,D;A	52a,K;B D,(g);A K,8a;M ·gcasmFwdFn35521(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	ag;af:S	D,D
A D,r0+24(FP)
c
ag:B	G,D;A	40a,P;A	44a,G;T	ai;ah:A$1,(F)(H*1);S	G,G;ai:A	P,80(D);A	G,D
A D,r0+24(FP)
c

TEXT ·Fn34228(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
AE	AL,(D);J	N,N;AV	a5;B	32(D),F;E	16(K),H;A(H)(F*1),P;A	P,Q;S$2147483647,P;I	N,P;AU	a4;E(N)(Q*1),P;A	P,(F)(H*1);E	8(K),H;A(H)(F*1),H;E	12(K),P;A(P)(F*1),Q;t	Q,H;I	N,H;AV	a0;E	20(K),O;z$1,(F)(O*1);J	H,H;AV	a2;A	H,N;a0:E	4(K),H;A(H)(F*1),H;E(H)(Q*1),K;I	G,K;X	a3;J	N,N;X	a1;B	F,56a;A	P,52a;A	N,48a;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);B	56a,F;A	48a,N;A	52a,P;a1:A(P)(F*1),Q;T	a3;a2:A	H,N;a3:E(N)(Q*1),D;A	D,(F)(P*1);T	a5;a4:E	20(K),D;z$1,(F)(D*1);A$2147483647,(F)(H*1)
c
a5:
c

TEXT ·Fn34230(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);I	G,$80;AV	a3;B	32(D),F;I	G,$107;v	a2;I	G,$125;v	a1;E	2(K),H;E	1(K),N;A	K,P;U(H)(F*1),D;U(F)(N*1),H;U(F)(P*1),N;I	G,$126;R	a0;AC$8,H;AC$16,N;AG	H,N;AG	N,D
A D,r0+16(FP)
c
a0:E	3(K),G;U(G)(F*1),G;AC$16,H;AC$24,N;AG	H,N;AC$8,D;AG	N,D;AG	G,D
A D,r0+16(FP)
c
a1:E	1(K),H;U(F)(H*1),D;A	K,K;U(F)(K*1),F;AC$16,G;AC$8,F;AG	G,F;AG	F,D;V$-7077888,D
A D,r0+16(FP)
c
a2:A	K,K;U(F)(K*1),D;AC$8,G;AG	G,D;V$-20736,D
A D,r0+16(FP)
c
a3:E-16(G),D
A D,r0+16(FP)
c

TEXT ·Fn34315(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),F;A	96(D),H;A	F,P;t	H,F;I	F,$65536;AI	a0;M Hp24(SB);T	ab;a0:B	32(D),F;E-32(P),H;A	H,80(D);A	N,H;A(H)(F*1),F;J	F,F;AV	a1;S	G,G;T	a7;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
B	H,56a;A$64,K;B D,(g);A K,8a;M ·gcasmFwdFn34278(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a5;J	D,D;R	a2;B	32(G),F;B	56a,K;A$7,(F)(K*1);S	D,D;T	a8;a2:A	D,K;B	G,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35514(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),H;B	56a,N;A(N)(H*1),P;J	P,P;AZ	a3;A	D,52a
A	l0+8(FP),K
V$4,K;A	K,48a;A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35887(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a5;J	D,D;Aj	a4;B	32(F),H;A	52a,D;a3:A	D,N;A(H)(N*1),N;V$4,N;l	N,H;C(H),H;B	64(F),N;j	N,H;v	aa;B	56(F),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),H;B	Ty4(SB),K;j	P,K;R	a9;B(H),G;A	D,K;B	F,D;B	H,F;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	a5;S	D,D;T	a8;a4:B	F,D;A	48a,K;A	52a,G;A$22272,N
A	l2+16(FP),H
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn35890(SB)
B	m+0(FP),F
I	40(F),$0;X	a6;a5:S	D,D
A D,r0+24(FP)
c
a6:B	32(F),G;B	56a,K;A(K)(G*1),G;J	G,G;SETLE	CL;U	CL,G;B	F,D;a7:A	G,F;B	D,G;A	F,D;a8:V$32,80(G)
A D,r0+24(FP)
c
a9:B	P,D;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:T	ab

TEXT ·Fn34334(SB),$48-12
L
B m+0(FP),D
B	32(D),G;B	·_consts+1608(SB),F;A(G)(F*1),K;J	K,K;X	a0;B D,(g);A K,8a;M ·gcasmFwdFn34493(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G;a0:B	·_consts+1616(SB),F;A$0,(G)(F*1);B	·_consts+1608(SB),F;A$0,(G)(F*1);B	·_consts+1624(SB),F;A(G)(F*1),K;J	K,K;X	a1;B D,(g);A K,8a;M ·gcasmFwdFn34493(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G;a1:B	·_consts+1632(SB),F;A$0,(G)(F*1);B	·_consts+1624(SB),F;A$0,(G)(F*1);B	·_consts+1640(SB),F;A(G)(F*1),K;J	K,K;X	a2;B D,(g);A K,8a;M ·gcasmFwdFn34493(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G;a2:B	·_consts+1648(SB),F;A$0,(G)(F*1);B	·_consts+1640(SB),F;A$0,(G)(F*1);B	·_consts+1656(SB),F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn35245(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),G;l	·_consts+1656(SB),G;A$0,(G);A$1,D
A D,r0+8(FP)
c
a3:S	D,D
A D,r0+8(FP)
c

TEXT ·Fn3443(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);S	K,K;B D,(g);A K,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G
A	l0+8(FP),F
E	28(F),H;A(H)(G*1),H;J	H,H;X	a0;B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a4
c
a0:V$16,F;A(F)(G*1),K;A	K,52a;V$-40,K;B D,(g);A K,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),F;A	52a,H;E-32(H),P;A	P,P;A(P)(F*1),P;J	P,P;X	a3;E-16(H),D;A	D,D;U(F)(D*1),G;J	G,G;X	a2;E-24(H),G;A	G,G;A(G)(F*1),G;E-20(H),K;A	K,K;A(K)(F*1),K;A(D)(F*1),D
A	l1+12(FP),H
E	8(H),N;A	D,(F)(N*1);E	4(H),N;A	K,(F)(N*1);A	H,K;A	G,(F)(K*1);J$65280,D;X	a1;A	G,D;q(F)(D*1);a1:
c
a2:
A	l1+12(FP),D
V$8,D;A$1,(F)(D*1)
c
a3:S	K,K;A$8641601,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;X	a5;a4:
c
a5:
c

TEXT ·Fn34466(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;A	K,F;l	G,F;AF(F),F;E-48(F),H;U	SIB,H;I	H,$9;AU	a3;E	1(K),H;l	G,H;AF(H),H;E-58(H),N;U	DIB,N;I	N,$246;AB	a0;S	G,G;T	a7;a0:E	2(K),N;l	G,N;AF(N),N;E-58(N),P;U	R8B,P;I	P,$246;AB	a1;S	G,G;T	a7;a1:V$3,K;U(K)(G*1),G;J	G,G;X	a2;S	G,G;T	a7;a2:E(F)(F*1),G;E(G)(G*4),G;V	H,G;V	G,G;E(G)(G*4),G;E(G)(N*1),D;E-5327(D),D
A D,r0+16(FP)
c
a3:E-65(F),H;I	H,$25;v	a4;S	G,G;T	a7;a4:E	1(K),H;l	G,H;AF(H),H;E-65(H),N;I	N,$25;v	a5;S	G,G;T	a7;a5:V$2,K;U(G)(K*1),G;J	G,G;X	a6;S	G,G;T	a7;a6:Aa$26,F,G;E(G)(H*1),G;E-754(G),G;a7:A	G,D
A D,r0+16(FP)
c

TEXT ·Fn34580(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;AI	a0;S	G,G;T	a2;a0:I	K,$255;v	a3;E-8206(K),G;I	G,$27;v	a1;S	G,G;T	a2;a1:E-8232(K),G;I	G,$-24;Au	CL;U	CL,G;a2:A	G,D
A D,r0+16(FP)
c
a3:B	32(D),G;B	·_consts+1568(SB),F;V	K,F;U(G)(F*1),D;AK$2,D;s$1,D
A D,r0+16(FP)
c

TEXT ·Fn34753(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;E	72(K),P;U(F)(P*1),P;J	P,P;X	a3;E	12(K),P;n(F)(P*1),Q;AD$0,Q;AB	a0;E	4(G),N;n(F)(N*1),F;AD$0,F;AM	a1;T	a3;a0:E	4(G),O;n(F)(O*1),O;AD$0,O;AM	a3;E	16(K),W;A(W)(F*1),W;E	8(G),Y;A(Y)(F*1),Y;AN	Q,Q;A	Q,d;AK$5,Q;AN	O,O;A	O,Z;AK$5,O;J	d,d;Ah	W,Q;J	Z,Z;Ah	Y,O;I	O,Q;R	a3
A	K,l0+8(FP)
E	16(G),H;A(H)(F*1),H;E	24(K),O;A(O)(F*1),O;n(F)(P*1),F;E(Q)(Q*1),N;E	6(G),P;E	14(K),Q;J$2,Z;u	P,H;J$2,F;u	Q,O;A	O,K;A	H,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37983(SB);C 24a,D;J	D,D;R	a2
B	m+0(FP),D
A	l0+8(FP),K
A	l3+20(FP),H
a1:E	8(K),G;A	H,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35527(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4
A	l3+20(FP),D
A D,r0+24(FP)
c
a2:
B	m+0(FP),D
A	l3+20(FP),H
a3:A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn35503(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:S	D,D
A D,r0+24(FP)
c
a5:
A	l3+20(FP),D
A D,r0+24(FP)
c

TEXT ·Fn34889(SB),$40-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);J	K,K;R	a0;S	Q,Q;T	aa;a0:
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
B	32(D),F;A	K,P;A(P)(F*1),P;I	K,P;X	a2;J	P,P;R	a1;S	Q,Q;T	aa;a1:A	P,Q;A(Q)(F*1),F;I	F,P;X	a2;S	Q,Q;T	aa;a2:
B	D,m+0(FP)
A	K,l0+8(FP)
B D,(g);A K,8a;M ·gcasmFwdFn34888(SB)
B	m+0(FP),G
I	40(G),$0;R	ab
A	l1+12(FP),F
J	F,F;AI	a3;S	Q,Q;T	aa;a3:B	32(G),G
A	l0+8(FP),K
E	220(K),H;A(H)(G*1),H;I	H,F;AZ	a4;S	Q,Q;T	aa;a4:V$224,K;A(K)(G*1),K;E(F)(F*2),H;E(K)(H*4),N;A	N,N;A(N)(G*1),N
A	l2+16(FP),P
J	P,P;X	a5;A	P,P;A	N,Q;s$2147483647,N;A	N,(G)(P*1);T	a6;a5:A	N,Q;a6:
A	l3+20(FP),N
J	N,N;X	a9;J	F,F;X	a7;E(K)(H*4),F;E	4(F),F;A	F,F;A(F)(G*1),F;E(K)(H*4),K;E-8(K),K;A	K,K;t(G)(K*1),F;T	a8;a7:V$4,K;A(K)(G*1),F;a8:A	N,K;A	F,(G)(K*1);a9:AK$31,Q;aa:A	Q,D
A D,r0+24(FP)
c
ab:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn34989(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	16(K),F;A(F)(G*1),F;E	8(K),H;A	F,(G)(H*1);E	12(K),N;A(N)(G*1),N;I	N,F;Aj	a0;A$65535,N;T	a2;a0:E-1(F),P;A	P,(G)(H*1);V$20,K;A(K)(G*1),K;E(K)(F*2),Q;E-2(Q),Q;A	Q,Q;n(Q)(G*1),Q;I	N,P;Aj	a1;A	Q,N;T	a2;a1:A	Q,N;s$64512,Q;I	Q,$56320;R	a2;E(K)(F*2),K;E-4(K),K;A	K,K;n(K)(G*1),K;A	K,P;s$64512,K;I	K,$55296;R	a2;V$-2,F;A	F,(G)(H*1);AC$10,P;E(P)(N*1),Q;E-56613888(Q),Q;A	Q,N;a2:A	N,D
A D,r0+16(FP)
c

TEXT ·Fn35342(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);A$45,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37989(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	D,N;U(N)(H*1),N;I	N,$45;X	a0;S	D,D;a0:J	D,D;X	a1
A	l0+8(FP),G
T	a7;a1:
A	l0+8(FP),D
a2:A	D,44a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;I	D,$2;X	a3;S	G,G;T	a5;a3:
B	m+0(FP),G
B	32(G),G;A	44a,F;A	F,K;l	G,K;AF(K),K;s$223,K;V$-65,K;U	BL,K;I	K,$26;AB	a4;E	1(F),K;U(K)(G*1),G;V$-48,G;U	CL,G;I	G,$10;A$0,G;BA	F,G;T	a5;a4:S	G,G;a5:A	G,D
A D,r0+16(FP)
c
a6:A	52a,G;a7:A	D,K;t	G,D;J	D,D;AI	a8;A	K,52a;A	G,48a;B	F,D;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),H;A	48a,G
B	m+0(FP),F
A	52a,K;a8:I	D,$2;R	a9;A	G,N;l	H,N;AF(N),N;s$223,N;V$-65,N;U	DIB,N;I	N,$26;AB	a9;E	1(G),N;U(H)(N*1),H;V$-48,H;U	SIB,H;I	H,$10;AM	a5;a9:q	K;A	K,52a;B	F,D;A$45,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37989(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	D,N;U(N)(H*1),N;I	N,$45;X	aa;S	D,D;aa:J	D,D;R	a6;A	52a,D;T	a2

TEXT ·Fn35395(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),G;A	96(D),F;A	G,H;t	F,G;I	G,$65536;AI	a0;M Hp24(SB);T	an;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),G;E-32(H),F;A	F,80(D);A	K,F;A$26253436,(G)(F*1);B	·_consts+1664(SB),F;A(F)(G*1),K;A	K,56a;B D,(g);A K,8a;M ·gcasmFwdFn35364(SB)
B	m+0(FP),D
I	40(D),$0;R	ak;T	a2;a1:B	F,D;a2:
A	l0+8(FP),K
S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35392(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ak;J	D,D;R	a1;B	32(F),G;A	56a,H;A	H,N;A(N)(G*1),N;A	N,P;s$128,N;J$15,P;R	a3;S	Q,Q;S	D,D;T	a8;a3:B	·_consts+1160(SB),Q;A(G)(Q*1),Q;I	Q,$28255056;X	a4;A	P,68a;A	N,48a;B	F,D;B D,(g);M ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),G;B	D,F;A	56a,H;A	48a,N;A	68a,P;a4:B	·_consts+1168(SB),Q;E	4(H),O;A(G)(O*1),O;A(G)(Q*1),Q;A	O,W;s$1073741823,O;I	Q,O;R	aa;A	P,Q;s$3,P;I	P,$1;R	a5;E	20(H),P;A(G)(P*1),O;J	O,O;R	a9;a5:J	N,N;X	a6;B	·_consts+1176(SB),P;E	16(H),O;A	O,(G)(P*1);a6:E(W)(W*1),P;A	Q,O;AC$29,Q;s	P,Q;Ar$31,Q;E	12(H),P;A(G)(P*1),P;E	16(H),W;A(G)(W*1),W;A	P,Y;A	W,(G)(Y*1);s$2147483647,Q;I	W,$28255128;R	a7;A	O,P;A$28255056,D;T	a8;a7:V$-4,W;A	W,W;A	P,(G)(W*1);A	O,P;A$28255056,D;a8:V$4,H;A	H,H;A	Q,(G)(H*1);J$15,P;X	aa;J	N,N;X	aa;E	80(D),H;A$0,(G)(H*1);T	aa;a9:E-1(O),H;A	H,(G)(P*1);aa:l	·_consts+1664(SB),G;A(G),K;A	K,52a;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn35364(SB)
B	m+0(FP),D
I	40(D),$0;R	ak
A	l0+8(FP),K
A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35392(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	ak;B	32(D),G;A	52a,F;A	F,H;A(H)(G*1),H;A	H,N;s$128,H;J$15,N;R	ab;S	P,P;S	K,K;T	ag;ab:B	·_consts+1160(SB),P;A(G)(P*1),P;I	P,$28255056;X	ac;A	N,68a;A	H,60a;B D,(g);M ·gcasmFwdFn37797(SB)
B	m+0(FP),D
B	32(D),G;A	52a,F;A	60a,H;A	68a,N;ac:B	·_consts+1168(SB),P;E	4(F),Q;A(G)(Q*1),Q;A(G)(P*1),P;A	Q,O;s$1073741823,Q;I	P,Q;R	ai;A	N,P;s$3,N;I	N,$1;R	ad;E	20(F),N;A(G)(N*1),Q;J	Q,Q;R	ah;ad:J	H,H;X	ae;B	·_consts+1176(SB),N;E	16(F),Q;A	Q,(G)(N*1);ae:E(O)(O*1),N;A	P,Q;AC$29,P;s	N,P;Ar$31,P;E	12(F),N;A(G)(N*1),N;E	16(F),O;A(G)(O*1),O;A	N,W;A	O,(G)(W*1);s$2147483647,P;I	O,$28255128;R	af;A	Q,N;A$28255056,K;T	ag;af:V$-4,O;A	O,O;A	N,(G)(O*1);A	Q,N;A$28255056,K;ag:V$4,F;A	F,F;A	P,(G)(F*1);J$15,N;X	ai;J	H,H;X	ai;E	80(K),F;A$0,(G)(F*1);T	ai;ah:E-1(Q),F;A	F,(G)(N*1);ai:
A	l0+8(FP),F
V$4,F;A	F,64a;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn35245(SB)
B	m+0(FP),D
I	40(D),$0;R	ak;B	32(D),H;A	64a,N;A$0,(H)(N*1)
A	l0+8(FP),N
E	40(N),P;A(P)(H*1),K;J	K,K;X	aj;A	K,Q;A(Q)(H*1),Q;V$4,Q;l	Q,H;C(H),H;B	64(D),Q;j	Q,H;v	am;B	56(D),Q;y$4,H;B(Q)(H*1),O;B	8(Q)(H*1),F;B	Ty4(SB),H;j	O,H;R	al;A	P,64a;B(F),G;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;R	ak;B	32(G),H;B	G,D
A	l0+8(FP),N
A	64a,P;aj:A$0,(H)(P*1);V$32,80(D);A	N,D
A D,r0+16(FP)
c
ak:S	D,D
A D,r0+16(FP)
c
al:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);am:M	Tbnd(SB);an:T	an

TEXT ·Fn35470(SB),$64-12
L
B m+0(FP),D
B	32(D),G;A$-564,F;T	a1;a0:V$12,F;a1:B	·_consts+1672(SB),H;V	F,H;A(G)(H*1),K;J	K,K;X	a2;A	F,52a;B D,(g);A K,8a;M ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G;A	52a,F;a2:B	·_consts+1672(SB),H;V	F,H;B$0,(G)(H*1);I	F,$-12;R	a0;A$-304,F;T	a5;a3:S	D,D
A D,r0+8(FP)
c
a4:V$4,F;a5:B	·_consts+1680(SB),H;V	F,H;A(G)(H*1),K;J	K,K;X	a6;A	F,48a;B D,(g);A K,8a;M ·gcasmFwdFn35414(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn33742(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G;A	48a,F;a6:B	·_consts+1680(SB),H;V	F,H;A$0,(G)(H*1);I	F,$-4;R	a4;A$-108,F;T	a8;a7:E	4(H),F;a8:A	F,44a;B	·_consts+1688(SB),H;V	H,F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),G;B	·_consts+1688(SB),F;A	44a,H;V	H,F;A$0,(G)(F*1);I	H,$-4;R	a7;A$1,D
A D,r0+8(FP)
c

TEXT ·Fn35577(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,Y;A(Y)(F*1),Y;A	G,d;A(d)(F*1),d;I	d,Y;X	ac;J	Y,Y;R	a0;S	G,G;T	ab;a0:J	d,d;R	a1;S	G,G;T	ab;a1:E	4(Y),Z;AR(F)(Z*1),G;E	4(d),K;n(F)(K*1),K;AN(G),G;AD$0,K;AB	a2;Av	G;s$1,G;T	aa;a2:E	8(Y),H;A(H)(F*1),N;A	G,P;AK$5,G;E	16(d),Q;A(F)(Q*1),Q;E	8(d),O;A(O)(F*1),O;A	80(D),W;A	W,92a;V$-16,W;V$6,d;AN	K,K;A	K,88a;AK$5,K;A	W,80(D);n(F)(Z*1),Z;J	P,P;Ah	N,G;A	Y,N;A	88a,Y;J$2,Y;u	d,Q;J	Y,Y;Ah	O,K;J	K,K;A$0,O;AQ	K,O;AD$0,Z;AB	a3;A$255,Y;T	a9;a3:A(F)(H*1),Y;E	16(N),d;A(F)(d*1),d;E	6(N),H;AN	Z,Z;A	Z,N;AK$5,Z;J	N,N;Ah	Y,Z;J	Z,Z;A$0,Y;A	Z,P;AQ	Y,Z;t	Z,P;I	G,P;Ah	G,P;J	G,G;CMOVLGE	P,Y;J$2,N;u	H,d;E(d)(Z*2),d;J	Q,Q;A$0,H;u	O,H;X	a4;A	K,Z;Ar$31,K;s	K,Z;T	a5;a4:S	Z,Z;a5:E(Q)(Z*2),N;I	N,d;R	a6;I	Y,H;X	a7;t	H,Y;AK$24,Y;AG$1,Y;T	a9;a6:
B	D,m+0(FP)
A	92a,W;E-4(W),Z;A$0,(F)(Z*1);V$-4,W;A	d,K;A	Y,G;A$65536,P;S	Q,Q;A	Q,O;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;M ·gcasmFwdFn35747(SB);C 40a,D;J	D,D;R	a8
B	m+0(FP),D
a7:S	Y,Y;T	a9;a8:AK$24,D;AG$1,D;A	D,Y
B	m+0(FP),D
a9:A	92a,F;A	F,80(D);AF	R12B,G;aa:J	G,G;AW	CL;U	CL,G;ab:A	G,D
A D,r0+16(FP)
c
ac:A$1,D
A D,r0+16(FP)
c

TEXT ·Fn35641(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);J	K,K;X	a5
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),G;E	4(K),F;A(F)(G*1),F;J	F,F;X	a2;A	F,32a;A$28252868,K;B D,(g);A K,8a;M ·gcasmFwdFn35368(SB)
B	m+0(FP),D
I	40(D),$0;R	a0;B	32(D),G;A	32a,F;T	a1;a0:
c
a1:E	64(F),H;AP(G)(H*1);V$8,F;A(F)(G*1),F;J	F,F;R	a1;B	·_consts+1696(SB),F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn37808(SB)
B	m+0(FP),D
B	32(D),G
A	l0+8(FP),K
a2:E	8(K),F;A(F)(G*1),F;J	F,F;X	a3;A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;R	a0;B	32(D),G
A	l0+8(FP),K
a3:E	16(K),F;A(F)(G*1),H;J	H,H;X	a4;E	20(K),N;I	H,N;X	a4;A	F,36a;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),D
I	40(D),$0;R	a0;B	32(D),G;A	36a,F
A	l0+8(FP),K
a4:E	84(K),H;A$0,(G)(H*1);A$0,(G)(F*1);E	96(K),F;A(F)(G*1),F;I	F,$19700503;R	a5;E	100(K),F;A(F)(G*1),G;I	G,$19641227;R	a5;B D,(g);A K,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;R	a0;a5:
c

TEXT ·Fn35672(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;E-32(H),N;A	N,80(D);A	K,K;A(K)(F*1),K;A	K,P;A(F)(P*1),P;E-4(H),Q;A	P,(F)(Q*1);A	G,G;A(G)(F*1),G;A	G,Q;A(F)(Q*1),Q;E-8(H),O;A	Q,(F)(O*1);V$4,G;V$4,K;E-20(H),O;E-24(H),W;E-20(H),Y;A	Y,Y;E-24(H),d;A	d,d;A(G)(F*1),G;A(K)(F*1),K;A	P,(F)(O*1);A	Q,(F)(W*1);A(Y)(F*1),P;A(d)(F*1),Q;I	Q,P;R	a0;A$1,P;T	a7;a0:J	P,P;R	a1;S	P,P;T	a7;a1:J	Q,Q;R	a2;S	P,P;T	a7;a2:A	P,O;U(F)(O*1),O;J	O,O;R	a3;S	O,O;T	a6;a3:q	P;T	a5;a4:q	P;a5:A	Q,W;U(W)(F*1),W;U	R10B,Y;I	W,Y;R	a6;A	P,O;U(O)(F*1),O;q	Q;J	O,O;R	a4;S	O,O;a6:A	Q,P;U(P)(F*1),P;U	R10B,Q;I	P,Q;AW	R8B;U	R8B,P;a7:J	P,P;X	ac;E-16(H),P;A	G,(F)(P*1);E-12(H),P;A	K,(F)(P*1);E-28(H),P;A	K,(F)(P*1);A	N,K;A	G,(F)(K*1);E-28(H),K;A	K,K;A(K)(F*1),K;I	K,G;X	ab;J	K,K;X	aa;J	G,G;X	a9;A	K,N;U(F)(N*1),N;J	N,N;X	a8;q	K;T	ah;a8:S	K,K;T	af;a9:S	G,G;T	ae;aa:S	G,G;T	ae;ab:A$1,G;T	ae;ac:S	G,G;ad:A	H,80(D);A	G,D
A D,r0+16(FP)
c
ae:J	G,G;AS	DL;U	DL,G;T	ad;af:A	G,N;U(N)(F*1),F;U	BL,K;I	F,K;AW	DL;U	DL,G;T	ae;ag:q	K;ah:A	G,P;U(P)(F*1),P;U	DIB,Q;I	P,Q;R	ai;A	K,N;U(N)(F*1),N;q	G;J	N,N;R	ag;S	K,K;T	af;ai:A	N,K;T	af

TEXT ·Fn3577(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),G;A	G,64a;V$-16,G;A	G,80(D);S	K,K;B D,(g);A K,8a;M ·gcasmFwdFn3096(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),F
A	l0+8(FP),K
E	28(K),H;A(F)(H*1),H;I	H,$1;R	a3;E	56(K),H;U(F)(H*1),H;V$48,K;I	H,$4;R	a0;A	K,G;B(F)(G*1),G;A	64a,K;E-8(K),H;B	G,(F)(H*1);T	a1;a0:A	K,68a;A	64a,G;V$-8,G;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11526(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;J	D,D;X	a2;B	32(F),D;A	64a,K;B	D,G;B	F,D;B	G,F;a1:
A	l1+12(FP),G
E	8(G),H;A$4,(F)(H*1);A	G,G;B$0,(F)(G*1);T	a7;a2:B	F,D;A$9,G;A$1,F;A	68a,K;T	a4;a3:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$1,G;S	F,F;S	K,K;a4:S	N,N;A	N,H;A	K,P;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;X	a6;a5:
c
a6:B	F,D;A	64a,K;a7:A	K,80(D)
c

TEXT ·Fn35796(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
B l1+16(FP),G
B	32(D),F;E	32(K),H;A	H,52a;B(F)(H*1),N;j	G,N;AI	a0;A$-1,N;T	a2;a0:E	28(K),P;l	F,P;C(P),P;l	N,P;j	G,P;Aj	a1;A$-1,N;T	a2;a1:B	G,P;Ay	N,P;E	40(K),N;A	P,(F)(N*1);E	48(K),N;V	P,P;V(F)(N*1),P;A	P,N;n(N)(F*1),F;A	F,N;s$63488,F;I	F,$55296;X	a2;A	N,F;T	a7;a2:
B	D,m+0(FP)
A	K,l0+8(FP)
B	G,l1+16(FP)
A	N,48a;B D,(g);A K,8a;B G,16a;M ·gcasmFwdFn35793(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),G;A	52a,F;B(G)(F*1),F
B	l1+16(FP),H
j	F,H;AV	a3;A	48a,F;T	a7;a3:
A	l0+8(FP),K
E	40(K),F;A(G)(F*1),F;E	44(K),H;A(G)(H*1),H;I	H,F;AZ	a4;A	48a,F;T	a7;a4:E	48(K),H;V	F,F;V(G)(H*1),F;A	F,F;n(F)(G*1),G;A	G,F;s$63488,G;I	G,$55296;R	a7;B D,(g);A K,8a;M ·gcasmFwdFn35795(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a6;a5:S	D,D
A D,r0+24(FP)
c
a6:A	D,F;a7:A	F,D
A D,r0+24(FP)
c

TEXT ·Fn35874(SB),$64-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;Aj	a0
B	D,m+0(FP)
A	K,l0+8(FP)
B	32(D),H;E-32(P),N;A	N,80(D);A	K,N;A$26276404,(H)(N*1);E	16(K),N;A(H)(N*1),P;J	P,P;X	a2;E	4(K),P;A(P)(H*1),Q;J	Q,Q;AV	a2;A	N,52a;A	P,48a;S	G,G;S	F,F;T	a5;a0:M Hp24(SB);a1:AO	D,D;T	a1;a2:E	4(K),G;A$0,(H)(G*1);E	12(K),G;A	G,52a;A(H)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn34280(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;A	52a,K;A$0,(F)(K*1);V$32,80(G)
A	l0+8(FP),D
A D,r0+16(FP)
c
a3:S	D,D
A D,r0+16(FP)
c
a4:V$4,G;A	O,F;a5:E	12(K),O;A(H)(O*1),O;V	G,O;A	O,O;A(H)(O*1),O;J	O,O;X	a6;l	N,H;C(H),H;B	64(D),Q;j	Q,H;v	a8;B	56(D),Q;y$4,H;B(Q)(H*1),W;B	8(Q)(H*1),H;B	Ty4(SB),Q;j	W,Q;R	a7;A	G,44a;A	F,40a;B(H),G;A	O,K;B	H,F;k$-16;M	G;k$16
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),H;A	48a,N;A(N)(H*1),Q;A	44a,G;A	40a,F
A	l0+8(FP),K
A	52a,N;A	48a,P;a6:E	1(F),O;I	Q,O;AZ	a4;T	a2;a7:B	W,D;B	Q,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);AO	D,D

TEXT ·Fn35967(SB),$104-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;A(H)(F*1),H;V$36,H;A(H)(F*1),H;J	H,H;X	a0
B	D,m+0(FP)
A	G,l1+12(FP)
T	a2;a0:S	D,D
A D,r0+16(FP)
c
a1:B	F,D;B	H,F;A	P,H;a2:A	H,60a;V$36,H;A(F)(H*1),H;A	H,56a;E	4(H),N;A	N,92a;A(N)(F*1),K;V$12,H;A(F)(H*1),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35981(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),H
A	l1+12(FP),N
J	N,N;X	ab;A	D,44a;T	a4;a3:A	P,N;a4:A	N,72a;E	4(N),P;A	P,88a;A(P)(H*1),K;V$12,N;A(H)(N*1),G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn35981(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),H;A	44a,N;I	D,N;X	a5;A	56a,N;A	72a,Q;T	aa;a5:A	92a,N;A(N)(H*1),K;A	88a,N;A(N)(H*1),G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	a6;A	56a,N;A	72a,Q;T	aa;a6:A	56a,N;E	8(N),P;A(P)(H*1),P;J	P,P;R	a7;A	72a,Q;T	aa;a7:A	72a,Q;E	8(Q),O;A(O)(H*1),O;J	O,O;X	aa;A	O,G;U(G)(H*1),G;J	G,G;X	a8;q	O;T	af;a8:S	D,D;a9:A	P,52a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,76a;A	52a,G;A	G,G
B	m+0(FP),D
l	32(D),G;U(G),K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	76a,G;I	D,G;X	ad
B	m+0(FP),D
B	32(D),H;B	D,F;A	56a,N;A	72a,Q;aa:A	Q,P;A(H)(P*1),P;J	P,P;R	a3
A	l1+12(FP),N
ab:A	60a,P;V$44,P;A(P)(H*1),P;J	P,P;R	a1;T	a0;ac:S	D,D
A D,r0+16(FP)
c
ad:A	60a,D
A D,r0+16(FP)
c
ae:q	O;af:A	P,W;U(H)(W*1),W;J	W,W;X	ai;I	G,W;X	ag;A	P,68a;A	W,84a;A	O,48a;A	G,64a;B	F,D;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	D,80a
B	m+0(FP),D
A	84a,K;B D,(g);A K,8a;M ·gcasmFwdFn37838(SB);C 16a,D;A	80a,G;I	D,G;R	ah
B	m+0(FP),D
B	32(D),H;B	D,F;A	56a,N;A	68a,P;A	72a,Q;A	48a,O;ag:A	O,G;U(H)(G*1),G;q	P;J	G,G;R	ae;S	D,D;T	a9;ah:
B	m+0(FP),F
A	64a,D;A	68a,P;T	a9;ai:A	G,D;T	a9

TEXT ·Fn35974(SB),$56-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);J	G,G;X	a4;B	32(D),F;A	G,P;A(P)(F*1),P;J	P,P;X	a3;J	N,N;X	a2;A	N,G;A(G)(F*1),K;I	K,$-1;Aj	a0;E	1(K),H;E(P)(K*4),K;E	4(K),K;A	K,K;A(F)(K*1),K;J	K,K;A$-1,K;u	H,K;S	D,D;T	a1;a0:A$-1,K;A$-1,D;a1:A	K,(F)(G*1)
A D,r0+24(FP)
c
a2:A$9260493,K;A$9121030,G;A$1083,N;A$8867640,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;M Hp24(SB);T	a8;a3:A$9260506,K;A$9121030,G;A$1082,N;A$8867640,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;M Hp24(SB);T	a7;a4:A$9260507,K;A$9121030,G;A$1081,N;A$8867640,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn37790(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;M Hp24(SB);T	a6;a5:S	D,D
A D,r0+24(FP)
c
a6:T	a6;a7:T	a7;a8:T	a8

TEXT ·Fn35976(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	G,G;B	G,72a;A(G)(F*1),F;J	F,F;R	a0;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;E	11(D),K
B	m+0(FP),D
S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn36085(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F;B	72a,H;A	D,(F)(H*1);J	D,D;X	a3;B	·_consts+1704(SB),N;A(N)(F*1),N;E	7(D),P;A	N,(F)(P*1);B	·_consts+1712(SB),N;B(F)(N*1),N;A	D,P;B	N,(F)(P*1);T	a5;a0:A	F,64a;A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,56a
B	m+0(FP),D
A	l2+16(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	56a,G;E(D)(G*1),G;E	2(G),G
B	m+0(FP),D
A	64a,K;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn36089(SB);C 24a,D
B	m+0(FP),G
I	40(G),$0;X	a2;a1:S	D,D
A D,r0+24(FP)
c
a2:B	32(G),F;B	72a,H;A	D,(F)(H*1);J	D,D;R	a4;a3:
A	l0+8(FP),G
V$4,G;A$-10,(F)(G*1);A$-1,D
A D,r0+24(FP)
c
a4:A	D,68a;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;A	68a,H;V	D,H;A	H,H;AY$10,(F)(H*1);B	72a,H;a5:A(F)(H*1),K;A	K,60a;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	60a,G;E(G)(D*1),K
B	m+0(FP),D
A	l2+16(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37991(SB);C 16a,D;S	D,D
A D,r0+24(FP)
c

TEXT ·Fn36346(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;I	G,$14;v	a2;E-15(G),H;I	H,$1;AU	a1;B	·_consts+1728(SB),H;E(H)(G*4),G;E-60(G),G;A	G,G;A(G)(F*1),G;A	G,H;A(H)(F*1),H;J	H,H;X	a0;A	H,D;S	N,N;T	ac;a0:S	D,D;T	a9;a1:A$-6,D
A D,r0+16(FP)
c
a2:I	K,$127;v	a7;A	G,H;s$13,G;I	H,$12;AS	SIB;U	SIB,H;I	G,$5;AS	CL;U	CL,G;J	H,G;X	a3;S	D,D;T	a8;a3:I	K,$255;v	a6;I	K,$65535;v	a4;S	D,D;T	a8;a4:AK$6,K;s$67108860,K;B	·_consts+1736(SB),G;V	K,G;A(G)(F*1),G;I	G,$2;X	a5;S	D,D;T	a8;a5:A$1,D
A D,r0+16(FP)
c
a6:S	D,D
A D,r0+16(FP)
c
a7:B	·_consts+1720(SB),H;E(H)(K*2),K;A	K,K;n(F)(K*1),D;C	G,G;AK	G,D;s$1,D
A D,r0+16(FP)
c
a8:
A D,r0+16(FP)
c
a9:I	D,H;AB	aa;E(G)(D*8),G;E	4(G),G;A	G,G;A(G)(F*1),G;I	G,K;SETLS	CL;U	CL,G;T	ab;aa:S	G,G;ab:A	G,D;T	a8;ac:E(H)(N*1),P;A	P,Q;AC$2,P;AG$4,P;E(P)(G*1),P;E	4(P),P;A	P,P;A(P)(F*1),P;AK$1,Q;I	P,K;AB	ad;E	1(Q),N;I	P,K;ad:AM	ae;A	Q,H;ae:I	H,N;AU	ac;A	D,H;A	N,D;T	a9

TEXT ·Fn36479(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),F;E-256(F),H;B	32(D),P;A	H,80(D);J	K,K;R	a0;S	Q,Q;T	a1;a0:E	36(K),Q;A(Q)(P*1),Q;a1:I	Q,$1;X	ap
B	D,m+0(FP)
A	F,56a;E	1(K),Q;U(Q)(P*1),Q;AD$3,Q;AB	ao;E	544(K),Q;A(Q)(P*1),O;J	O,O;R	a2;S	W,W;T	a3;a2:E	4(O),W;A(P)(W*1),W;a3:V	N,W;I	W,$250;AU	an;J	O,O;X	a4;E	8(O),Y;J	O,O;T	a5;a4:A$0,Y;a5:R	a6;S	O,O;T	a7;a6:V$4,O;A(P)(O*1),O;a7:A	H,60a;A	W,64a;A	Y,d;S	H,Y;J$3,Y;X	a8;A	H,Y;T	au;a8:J	O,O;AS	R12B;U	R12B,Y;J$3,d;R	a9;A	H,Z;T	al;a9:J	O,O;R	aa;A	H,Z;T	al;aa:A	d,Y;U(P)(Y*1),Y;A	H,Z;z	R12B,(P)(Z*1);J	Y,Y;R	ab;A	H,Y;T	b0;ab:E	1(d),Y;E-255(F),Z;E-1(O),H;J$3,Y;X	ac;I	O,$1;R	ad;ac:I	O,$1;AS	R13B;U	R13B,d;A	H,O;A	Z,H;A	60a,Z;A	Y,Z;A	d,Y;A	Z,d;A	60a,Z;T	al;ad:A	Y,Y;U(P)(Y*1),Y;A	Z,W;z	R12B,(P)(W*1);J	Y,Y;R	ae;A	64a,W;A	60a,Y;A	H,O;A	Z,H;T	b0;ae:E	2(d),H;E-254(F),W;E-2(O),Y;J$3,H;X	af;I	O,$2;R	ag;af:I	O,$2;AS	R13B;U	R13B,d;A	60a,Z;A	Y,O;A	d,Y;A	H,d;A	W,H;A	64a,W;T	al;ag:A	H,H;U(P)(H*1),H;A	W,Z;z	SIB,(P)(Z*1);J	H,H;R	ah;A	Y,O;A	W,H;A	64a,W;A	60a,Y;T	b0;ah:E	3(d),H;E-253(F),W;E-3(O),Y;J$3,H;X	ai;I	O,$3;R	aj;ai:I	O,$3;AS	R13B;U	R13B,d;A	60a,Z;A	Y,O;A	d,Y;A	H,d;A	W,H;A	64a,W;T	al;aj:A	H,H;U(P)(H*1),H;A	W,Z;z	SIB,(P)(Z*1);J	H,H;R	ak;A	Y,O;A	W,H;A	64a,W;A	60a,Y;T	b0;ak:E-4(O),W;E-252(F),H;E	4(d),Y;I	O,$4;AS	R13B;U	R13B,d;A	60a,Z;A	W,O;A	64a,W;A	Y,W;A	d,Y;A	W,d;A	64a,W;al:J	Y,Y;X	ay;A	d,Y;U(P)(Y*1),Y;J	Y,Y;R	am;A	Z,Y;T	b0;am:I	O,$4;AB	at;A	Z,Y;T	au;an:S	G,G;T	aq;ao:V$8,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn36567(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	ar;A	D,G;B	F,D;A	56a,F;T	aq;ap:S	G,G;aq:A	F,80(D);A	G,D
A D,r0+24(FP)
c
ar:S	D,D
A D,r0+24(FP)
c
as:A	W,d;A	64a,W;at:A	d,Y;A(P)(Y*1),Y;E-16843008(Y),W;As	W;AG	Y,W;s$-2139062144,W;I	W,$-2139062144;R	av;A	H,W;A	Y,(P)(W*1);V$-4,O;V$4,H;E	4(d),W;I	O,$3;AU	as;A	Z,Y;A	W,d;A	64a,W;au:J	O,O;R	ax;A	Y,Z;T	ay;av:A	64a,W;A	Z,Y;T	ax;aw:AP	O;q	d;A	64a,W;ax:A	d,Z;U(P)(Z*1),Z;A	H,W;z	R15B,(P)(W*1);J	Z,Z;X	az;q	H;I	O,$1;R	aw;A	64a,W;A	Y,Z;ay:A	Z,Y;S	O,O;T	b0;az:A	64a,W;b0:
A	K,l0+8(FP)
J	O,O;X	b1
A	G,l1+12(FP)
A	N,l2+16(FP)
B	P,72a;A	Q,68a;A	H,K;S	G,G;A	O,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
B	m+0(FP),D
A	l1+12(FP),G
A	56a,F
A	l0+8(FP),K
A	l2+16(FP),N
B	72a,P;A	68a,Q;A	64a,W;A	60a,Y;b1:A(Q)(P*1),H;J	H,H;R	b2;S	H,H;T	b3;b2:V$4,H;A(P)(H*1),H;b3:E(H)(F*1),Q;E-256(Q),Q;A	Q,O;S	G,Q;J$3,Q;R	bj;J	N,N;AS	R9B;U	R9B,Q;J$3,G;R	b4;A	Q,H;A	N,d;A	G,Q;T	bc;b4:J	N,N;R	b5;A	Q,H;A	N,d;A	G,Q;T	bc;b5:A	G,Q;U(P)(Q*1),Q;A	O,d;z	R9B,(P)(d*1);J	Q,Q;X	bd;E	1(G),Q;E(H)(F*1),O;E-255(O),O;E-1(N),d;J$3,Q;X	b6;I	N,$1;R	b7;b6:I	N,$1;AS	SIB;U	SIB,H;T	bc;b7:A	Q,Q;U(P)(Q*1),Q;A	O,Z;z	R9B,(P)(Z*1);J	Q,Q;X	be;E	2(G),Q;E(H)(F*1),O;E-254(O),O;E-2(N),d;J$3,Q;X	b8;I	N,$2;R	b9;b8:I	N,$2;AS	SIB;U	SIB,H;T	bc;b9:A	Q,Q;U(P)(Q*1),Q;A	O,Z;z	R9B,(P)(Z*1);J	Q,Q;X	be;E	3(G),Q;E(H)(F*1),O;E-253(O),O;E-3(N),d;J$3,Q;X	ba;I	N,$3;R	bb;ba:I	N,$3;AS	SIB;U	SIB,H;T	bc;bb:A	Q,Q;U(P)(Q*1),Q;A	O,Z;z	R9B,(P)(Z*1);J	Q,Q;X	be;E-4(N),O;E(H)(F*1),Q;E-252(Q),Q;V$4,G;I	N,$4;AS	SIB;U	SIB,H;A	O,d;A	Q,O;A	G,Q;bc:J	H,H;X	bg;A	Q,H;U(P)(H*1),H;J	H,H;X	be;I	d,$4;AB	bi;A	d,N;A	Q,G;T	bj;bd:A	N,d;be:J	d,d;X	bf;A	O,K;S	G,G;A	d,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
B	m+0(FP),D
A	l0+8(FP),K
A	64a,W;A	60a,Y;bf:V$8,K;A	Y,G;A	W,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn36567(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	ar;A	D,G;B	F,D;A	56a,F;T	aq;bg:S	d,d;T	be;bh:A	H,d;bi:A	Q,H;A(P)(H*1),H;E-16843008(H),Z;As	Z;AG	H,Z;s$-2139062144,Z;I	Z,$-2139062144;R	bk;A	O,Z;A	H,(P)(Z*1);E-4(d),H;V$4,O;V$4,Q;I	H,$3;AU	bh;A	H,N;A	Q,G;bj:J	N,N;R	bm;T	bg;bk:A	Q,G;A	d,N;T	bm;bl:AP	N;q	G;A	H,O;bm:A	G,H;U(P)(H*1),H;A	O,Q;z	SIB,(P)(Q*1);J	H,H;X	bn;E	1(O),H;I	N,$1;R	bl;A	H,O;T	bg;bn:A	N,d;T	be

TEXT ·Fn36486(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
A	80(D),F;E-16(F),Q;B	32(D),O;A	Q,80(D);J	K,K;R	a0;A$38,G;T	a7;a0:
B	D,m+0(FP)
A	F,76a;J	G,G;R	a1;S	P,P;T	a2;a1:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
B	m+0(FP),G
B	32(G),O
A	l1+12(FP),G
A	76a,F
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),N
A	D,P
B	m+0(FP),D
a2:E-4(F),Q;J	P,P;A$9,W;u	P,W;A	W,(O)(Q*1);R	a3;A$8454998,G;a3:E-8(F),Q;A	G,(O)(Q*1);I	W,$255;A$0,P;BA	G,P;J	P,P;R	a4;A$38,G;A$9406060,N;A$9074054,H;A$25,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn36456(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a5;A	D,G;B	F,D;A	76a,F;T	a7;a4:A	G,Q;U(O)(Q*1),Q;E-8(F),G;J	N,N;A$11211,F;u	N,F;I	Q,$47;A$0,P;A$2,Q;Af	Q,P;A	F,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn36485(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;X	a6;a5:S	D,D
A D,r0+24(FP)
c
a6:A	D,G;B	F,D;A	76a,F;a7:A	F,80(D);A	G,D
A D,r0+24(FP)
c

TEXT ·Fn36519(SB),$80-24
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;E	292(K),H;A	H,56a;E	296(K),P;A	P,60a;A(P)(F*1),P;A	H,Q;B	Q,64a;A	P,(F)(Q*1);A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn36557(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;J	D,D;X	a0;I	D,$15;R	a6;a0:B	F,D;A	56a,K;A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn36556(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;X	a2;a1:
c
a2:B	32(F),G;I	D,$15;AZ	a3;J	D,D;X	a4;I	D,$15;X	a4;T	a5;a3:E-21(D),F;I	F,$4;v	a4;I	D,$32;X	a4;I	D,$42;R	a5;a4:B	64a,D;A(G)(D*1),F;z$0,(G)(F*1);A$1,F;T	a7;a5:B	64a,D;A$1,F;T	a7;a6:B	32(F),G;B	64a,D;S	F,F;a7:J	F,F;X	a8;A	60a,F;A(G)(F*1),K
A	l3+20(FP),H
A	H,N;A	K,(G)(N*1);A(G)(D*1),D;E	4(H),K;t(G)(F*1),D;A	D,(G)(K*1);a8:
c

TEXT ·Fn36560(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),P;A	H,Q;t	P,H;B	32(D),P;I	H,$65536;AI	a0;M Hp24(SB);T	ac;a0:E-32(Q),H;A	H,80(D);J	K,K;X	a6
B	D,m+0(FP)
E	4(K),H;A(H)(P*1),G;J	G,G;X	a2
A	K,l0+8(FP)
E	12(K),H;A(H)(P*1),H;J	H,H;X	a1;E	508(H),Q;E	496(H),O;l	P,O;C(O),O;B	64(D),W;A(Q)(P*1),N;j	W,O;v	ab;B	56(D),P;y$4,O;B(O)(P*1),Q;B	8(O)(P*1),F;B	Ty14(SB),P;j	Q,P;R	aa;B(F),P;A	H,K;k$-16;M	P;k$16
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),P
A	l0+8(FP),K
T	a2;a1:A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),P
A	l0+8(FP),K
a2:E	16(K),H;U(P)(H*1),Q;AD$0,Q;AB	a5;E	12(K),H;A(P)(H*1),H;J	H,H;X	a4;E	508(H),Q;E	496(H),O;l	P,O;C(O),O;B	64(D),W;A(P)(Q*1),N;j	W,O;v	a9;B	56(D),P;y$4,O;B(O)(P*1),Q;B	8(O)(P*1),F;B	Ty14(SB),P;j	Q,P;R	a8;B(F),P;A	K,G;A	H,K;k$-16;M	P;k$16
B	m+0(FP),H
I	40(H),$0;X	a7;a3:
c
a4:B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),H
T	a7;a5:s$252,Q;z	R9B,(P)(H*1);B	D,H;T	a7;a6:B	D,H;a7:V$32,80(H)
c
a8:B	Q,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:B	Q,D;B	P,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);ac:T	ac

TEXT ·Fn36694(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),G;A	G,76a;V$-32,G;A	G,84a;A	G,80(D);B D,(g);A K,8a;M ·gcasmFwdFn36688(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a4;J	D,D;AI	a0;A	76a,K;S	H,H;T	a6;a0:B	32(G),F
A	l0+8(FP),K
E	768(K),O;A(O)(F*1),O;V$12,O;A(O)(F*1),O;J	O,O;R	a1;A	84a,N;A	N,H;A$8895262,(F)(H*1);B	G,D;A$8615297,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn36713(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;B	F,G;A	76a,K;S	H,H;T	a6;a1:A	76a,N;E-4(N),W
A	l1+12(FP),Y
A	Y,(F)(W*1);E-12(N),W;B$4294967300,Y;B	Y,(F)(W*1);E-16(N),F;E-20(N),H;E-12(N),P;B	G,D;A	O,G;A	F,N;A$1,Q;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn36661(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;R	a2;A$7,G;T	a3;a2:B	32(F),G;E	28(D),H;A(H)(G*1),G;a3:A	G,80a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn36628(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:S	D,D
A D,r0+16(FP)
c
a5:B	32(G),F;A	76a,K;E-16(K),H;A(H)(F*1),F;A	80a,H;I	H,$1;A$0,H;Af	F,H;a6:A	K,80(G);A	H,D
A D,r0+16(FP)
c

TEXT ·Fn36958(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;U(H)(F*1),H;E-58(H),N;U	DIB,N;I	N,$246;AM	a0;A	H,D;S	N,N;S	P,P;T	a3;a0:S	D,D;a1:
A D,r0+16(FP)
c
a2:q	P;A	H,N;A	Q,H;a3:I	N,$429496729;AU	a7;U	SIB,H;E-48(H),Q;V	N,N;E(N)(N*4),N;A	N,O;Av	N;I	N,Q;AM	a6;E(P)(K*1),N;E	1(N),N;A	N,Q;U(Q)(F*1),Q;E-58(Q),W;U	R11B,W;E(O)(H*1),H;E-48(H),H;I	W,$245;AU	a2;I	P,$-1;R	a4;S	D,D;T	a1;a4:I	D,$48;AW	BL;U	BL,K;J	P,P;AS	R8B;U	R8B,P;J	K,P;X	a5;S	D,D;T	a1;a5:A	G,G;A	H,(F)(G*1);A	N,D;T	a1;a6:S	D,D;T	a1;a7:S	D,D;T	a1

TEXT ·Fn36962(SB),$152-44
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B l2+16(FP),N
B l3+24(FP),H
C l4+32(FP),P
A	80(D),F;A	F,120a;V$-16,F;A	F,124a;Ak	H,N;B	N,128a;B	32(D),H;B	H,136a;A	F,80(D);S	G,G;A$128,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
A	l4+32(FP),F
I	F,$-2147483647;Au	SIB;U	SIB,H;A$4294967295,P;B	128a,Q;j	P,Q;SETCC	R8B;U	R8B,P;J	H,P;R	a0;B	·_consts+280(SB),G;B	136a,F;A$22,(F)(G*1)
B	m+0(FP),F
A$-1,G;T	a4;a0:I	F,$8191;SETHI	SIB;U	SIB,H
B	l3+24(FP),N
AA	N,N;AS	R8B;U	R8B,P;J	H,P;R	a1;B	·_consts+280(SB),G;B	136a,F;A$28,(F)(G*1)
B	m+0(FP),F
A$-1,G;T	a4;a1:
B	m+0(FP),D
A	124a,K;A$16,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37028(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$32,64a
A	l0+8(FP),F
A	F,68a;B$8589934720,F;B	F,72a
A	l4+32(FP),G
AK$10,G
B	l3+24(FP),K
A$1,N
A	l1+12(FP),H
B	l2+16(FP),P
A	124a,Q;A$16,O;S	W,W;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;A 64a,Y;A Y,40a;A 68a,Y;A Y,44a;A 72a,Y;A Y,48a;A 76a,Y;A Y,52a;M ·gcasmFwdFn36959(SB);C 56a,D
B	m+0(FP),F
I	40(F),$0;X	a3;a2:S	D,D
A D,r0+40(FP)
c
a3:J	D,D;A$0,G;A$-1,K;u	K,G;a4:A	120a,K;A	K,80(F);A	G,D
A D,r0+40(FP)
c

TEXT ·Fn37309(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;t	H,F;I	F,$65536;AI	a0;M Hp24(SB);T	aa;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
E-32(N),F;A	F,80(D);I	G,$2;AB	a4;I	G,$1;X	a1;S	K,K;B D,(g);A K,8a;M ·gcasmFwdFn37336(SB);w 16a,X0
B	m+0(FP),D
I	40(D),$0;R	a5;T	a3;a1:B D,(g);A K,8a;M ·gcasmFwdFn16150(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),F
A	l0+8(FP),K
E	8(K),H;A(F)(H*1),F;J	F,F;X	a2;A	H,52a;B	G,D;A$11,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn16139(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),D;A	52a,G;A$11,(D)(G*1);T	a7;a2:A	D,48a;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn37336(SB);w 16a,X0
B	m+0(FP),D
I	40(D),$0;R	a5;A	48a,K;J	K,K;X	a3;B	32(D),H;l	·_consts+112(SB),H;C(H),H;B	64(D),N;j	N,H;v	a9;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty4(SB),H;j	P,H;R	a8;w	X0,56a;B(F),G;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a5;w	56a,X0;a3:B D,(g);w X0,8a;M ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a5
A	l0+8(FP),K
A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn16145(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;T	a7;a4:A$12,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn16139(SB)
B	m+0(FP),F
I	40(F),$0;X	a6;a5:
c
a6:
A	l0+8(FP),D
J	D,D;X	a7;B	32(F),G;V$8,D;A$12,(G)(D*1);a7:V$32,80(F)
c
a8:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn37322(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,N;t	H,F;I	F,$65536;AI	a0;M Hp24(SB);T	aa;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
E-32(N),F;A	F,80(D);I	G,$2;AI	a4;I	G,$1;X	a1;S	K,K;B D,(g);A K,8a;M ·gcasmFwdFn37338(SB);w 16a,X0
B	m+0(FP),D
I	40(D),$0;R	a5;T	a3;a1:B D,(g);A K,8a;M ·gcasmFwdFn16150(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),F
A	l0+8(FP),K
E	8(K),H;A(F)(H*1),F;J	F,F;X	a2;A	H,52a;B	G,D;A$11,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn16139(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	32(F),D;A	52a,G;A$11,(D)(G*1);T	a7;a2:A	D,48a;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn37338(SB);w 16a,X0
B	m+0(FP),D
I	40(D),$0;R	a5;A	48a,K;J	K,K;X	a3;B	32(D),H;l	·_consts+112(SB),H;C(H),H;B	64(D),N;j	N,H;v	a9;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty4(SB),H;j	P,H;R	a8;w	X0,56a;B(F),G;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a5;w	56a,X0;a3:B D,(g);w X0,8a;M ·gcasmFwdFn16173(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a5
A	l0+8(FP),K
A	D,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn16145(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;T	a7;a4:A$12,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn16139(SB)
B	m+0(FP),F
I	40(F),$0;X	a6;a5:
c
a6:
A	l0+8(FP),D
J	D,D;X	a7;B	32(F),G;V$8,D;A$12,(G)(D*1);a7:V$32,80(F)
c
a8:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn37487(SB),$104-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),Q;A	80(D),O;E-16(O),W;A	W,80(D);E	24(K),W;B(Q)(W*1),W;E-8(O),Y;B	W,(Q)(Y*1);B	64(D),Q;C	G,W;j	Q,W;v	ab;B	56(D),Q;B	W,Y;y$4,W;B(W)(Q*1),d;B	8(W)(Q*1),F;B	Ty16(SB),Q;j	d,Q;R	aa
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
A	O,64a;B	Y,88a;B	W,80a;B(F),Q;V$-8,O;A	N,G;A	O,N;A$8,H;A$14,P;k$-24;M	Q;k$24
B	m+0(FP),Q
I	40(Q),$0;R	a1;AA	D,D;AI	a3
A	l3+20(FP),N
J	N,N;X	a0;B	32(Q),O;E	4(N),W;A$0,(O)(W*1);A	N,W;A$18,(O)(W*1);a0:B	64(Q),O;B	88a,W;j	O,W;v	a9;B	56(Q),O;B	80a,W;B(W)(O*1),D;B	8(W)(O*1),F;B	Ty16(SB),K;j	D,K;R	a8;B(F),O;B	Q,D
A	l0+8(FP),K
A	l2+16(FP),G
A$12,H;A$4,P;k$-24;M	O;k$24
B	m+0(FP),Q
I	40(Q),$0;X	a2;a1:S	D,D
A D,r0+24(FP)
c
a2:S	P,P;T	a7;a3:B	D,72a;B	Q,D;A$64,K;B D,(g);A K,8a;M ·gcasmFwdFn38022(SB);C 16a,D;A	D,68a;J	D,D;R	a4
B	m+0(FP),D
A	l3+20(FP),K
A$14,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37398(SB)
B	m+0(FP),F
B	32(F),H;A	68a,P;J	P,P;T	a5;a4:
B	m+0(FP),G
B	32(G),F;E	8(D),H;A$0,(F)(H*1);A	D,H;B$0,(F)(H*1);E	32(D),H;B$0,(F)(H*1);E	40(D),H;z$0,(F)(H*1);E	44(D),H;B$4294967296,N;B	N,(F)(H*1);E	12(D),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn1855(SB)
B	m+0(FP),G
B	32(G),H;A	68a,F;E	56(F),N;B$0,(H)(N*1);E	52(F),N;AY$0,(H)(N*1);J	F,F;B	G,F;A	68a,P;a5:R	a6;B	F,Q;S	P,P;T	a7;a6:E	8(P),G
A	l2+16(FP),K
A	K,(H)(G*1);E	4(P),G
A	l1+12(FP),K
A	K,(H)(G*1);A	P,G
A	l0+8(FP),K
A	K,(H)(G*1);E	24(P),G;B	72a,K;B$9223372036854726911,N;ANDQ	N,K;B	K,(H)(G*1);B	F,Q;a7:A	64a,G;A	G,80(Q);A	P,D
A D,r0+24(FP)
c
a8:B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:B	d,D;B	Q,K;B	Ty1(SB),G;M	Tsig(SB);ab:M	Tbnd(SB);AO	D,D

TEXT ·Fn37673(SB),$48-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);I	H,$5;R	a3
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A$96,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37541(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;J	D,D;R	a0;A$5,D;T	a4;a0:B	32(F),H
A	l2+16(FP),N
A	N,P;U(H)(P*1),P;I	P,$224;AU	a1;E	20(D),Q;E	16(D),O;E	12(D),W;A	P,Y;B	Y,d;y$32,Y;BD$1813430637,d,d;l	d,Y;RCRQ$1,Y;At$37,Y;Aa$-45,Y,d;V	d,P;U	R8B,d;U	R8B,P;A$3817748708,Z;An	Z,P;At$35,P;B	P,Z;As	P;E(P)(P*8),P;V	d,P;E(Z)(P*1),d;A	Y,(H)(Q*1);A	Z,(H)(O*1);A	P,(H)(W*1);I	d,$4;v	a5;a1:A	D,K
A	l1+12(FP),G
B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37542(SB)
B	m+0(FP),F
I	40(F),$0;X	a3;a2:S	D,D
A D,r0+24(FP)
c
a3:A$8,D;a4:
A D,r0+24(FP)
c
a5:E	1(N),G;A(H)(G*1),G;E	4(D),F;B$0,(H)(F*1);A	D,F;A	G,(H)(F*1)
A	l0+8(FP),G
A	G,G;A	D,(H)(G*1);S	D,D
A D,r0+24(FP)
c

TEXT ·Fn37739(SB),$88-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B l3+24(FP),H
A	80(D),Q;E-48(Q),F;B	32(D),O;A	F,80(D);AA	H,H;AI	a0;B	·_consts+280(SB),G;A$28,(O)(G*1);A$-1,G;T	a6;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	Q,76a;E-4(Q),F;A	N,(O)(F*1);E-8(Q),F;A	G,(O)(F*1);B	104(D),F;B	112(D),O;B	112(F),F;E-8(Q),N;V$-12,Q;A	K,G;B	H,P;B	D,K;A$1,H;B	O,D;k$-24;M	F;k$24;n	D,F
B	m+0(FP),D
B	32(D),O;J	F,F;X	a4;I	F,$76;X	a1;A	76a,G;A	F,K;B	O,H;B	D,F;T	a3;a1:A	76a,G;V$-40,G
A	l0+8(FP),K
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37746(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	a2;A	76a,G;A$76,K;T	a3;a2:A	76a,G;E-32(G),K;U(H)(K*1),K;J$2,K;A$8,K;A$70,N;u	N,K;a3:l	·_consts+280(SB),H;A	K,(H);A$-1,D;T	a5;a4:A	76a,G;E-12(G),F;A(O)(F*1),F;A	F,K;B	D,F;A	K,D;a5:A	G,Q;A	D,G;B	F,D;a6:A	Q,80(D);A	G,D
A D,r0+32(FP)
c

TEXT ·Fn37740(SB),$88-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B l3+24(FP),H
A	80(D),Q;E-48(Q),F;B	32(D),O;A	F,80(D);AA	H,H;AI	a0;B	·_consts+280(SB),G;A$28,(O)(G*1);A$-1,G;T	a6;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	Q,76a;E-4(Q),F;A	N,(O)(F*1);E-8(Q),F;A	G,(O)(F*1);B	104(D),F;B	112(D),O;B	136(F),F;E-8(Q),N;V$-12,Q;A	K,G;B	H,P;B	D,K;A$1,H;B	O,D;k$-24;M	F;k$24;n	D,F
B	m+0(FP),D
B	32(D),O;J	F,F;X	a4;I	F,$76;X	a1;A	76a,G;A	F,K;B	O,H;B	D,F;T	a3;a1:A	76a,G;V$-40,G
A	l0+8(FP),K
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37746(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	a2;A	76a,G;A$76,K;T	a3;a2:A	76a,G;E-32(G),K;U(H)(K*1),K;J$64,K;A$8,K;A$70,N;u	N,K;a3:l	·_consts+280(SB),H;A	K,(H);A$-1,D;T	a5;a4:A	76a,G;E-12(G),F;A(O)(F*1),F;A	F,K;B	D,F;A	K,D;a5:A	G,Q;A	D,G;B	F,D;a6:A	Q,80(D);A	G,D
A D,r0+32(FP)
c

TEXT ·Fn37848(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
AE	AL,(D);I	K,$28711;X	a0;B	32(D),G;A$6879,D;A$3439,F;S	H,H;A$3439,N;A$28711,P;T	a3;a0:A$17005,D;a1:
A D,r0+16(FP)
c
a2:A	N,D;A	P,N;A	Q,P;a3:I	D,$1;X	a6;I	K,P;AM	a4;A	N,H;a4:AM	a5;t	F,D;A	D,F;a5:A	F,N;AK$1,F;E(H)(F*1),P;B	·_consts+1744(SB),Q;E(Q)(P*2),Q;A	Q,Q;n(Q)(G*1),Q;A	Q,O;AK$8,Q;Aa$188,Q,Q;U	R10B,W;E(Q)(W*2),Q;B	·_consts+1752(SB),W;V	W,Q;n(Q)(G*1),Q;I	K,Q;R	a2;E	8481(O),D;T	a1;a6:S	D,D;T	a1

TEXT ·Fn37863(SB),$0-32
L
B m+0(FP),D
w l0+8(FP),X0
w l1+16(FP),X1
Al	X0,X2;AJ	X0,X2;w	·gcf64_3fe0000000000000(SB),X3;AJ	X2,X3;w	·gcf64_3ff0000000000000(SB),X4;Ac	X3,X4;Al	X2,X5;AJ	X2,X2;w	·gcf64_3ff0000000000000(SB),X6;Ac	X4,X6;Ac	X3,X6;w	·gcf64_3efa01a019cb1590(SB),X3;AJ	X5,X3;w	·gcf64_bf56c16c16c15177(SB),X7;AT	X3,X7;AJ	X5,X7;w	·gcf64_3fa555555555554c(SB),X3;AT	X7,X3;AJ	X5,X3;AJ	X2,X2;w	·gcf64_bda8fae9be8838d4(SB),X7;AJ	X5,X7;w	·gcf64_3e21ee9ebdb4b1c4(SB),X8;AT	X7,X8;AJ	X5,X8;w	·gcf64_be927e4f809c52ad(SB),X7;AT	X8,X7;AJ	X2,X7;AT	X7,X3;AJ	X5,X3;AJ	X0,X1;Ac	X1,X3;AT	X3,X6;AT	X6,X4;Al	X4,X0
w X0,r0+24(FP)
c

TEXT ·Fn37893(SB),$56-24
L
B m+0(FP),D
w l0+8(FP),X0
B	X0,G;B	G,F;BTRQ$63,G;B$-9223372036854775808,K;ANDQ	K,F;B$4602678819172646912,H;Ak	H,F;B	G,X1;B	F,X2;B$4649454526309335039,F;j	F,G;AM	ap;B	G,D;At$32,G;s$2147483647,G;I	G,$1078159482;AM	a1;Am	X1,X1;R	am;JPS	am;AA	D,D;AI	a0;w	·gcf64_3ff0000000000000(SB),X7;w	·gcf64_bff0000000000000(SB),X3;T	an;a0:w	·gcf64_40862e42fefa39ef(SB),X3;Am	X3,X1;v	a3;w	·gcf64_7fe0000000000000(SB),X3;AJ	X1,X3;w	·gcf64_3ff0000000000000(SB),X7;T	an;a1:I	G,$1071001155;AB	a2;I	G,$1016070144;AM	am;S	G,G;Az	X5,X5;T	ac;a2:I	G,$1072734897;v	a9;a3:w	·gcf64_3ff71547652b82fe(SB),X3;AJ	X1,X3;ANDQ	D,K;Ak	H,K;B	K,X4;AT	X3,X4;Am	X4,X4;R	a4;JPC	a5;a4:S	G,G;T	a8;a5:w	·gcf64_c1e0000000000000(SB),X3;Am	X4,X3;AM	a6;A$-2147483648,G;T	a8;a6:w	·gcf64_41e0000000000000(SB),X3;Am	X3,X4;AM	a7;A$2147483647,G;T	a8;a7:CVTTSD2SL	X4,G;a8:Az	X3,X3;BB	G,X3;w	·gcf64_3dea39ef35793c76(SB),X4;AJ	X3,X4;w	·gcf64_bfe62e42fee00000(SB),X5;AJ	X3,X5;AT	X1,X5;T	ab;a9:AA	D,D;Aj	aa;w	·gcf64_bfe62e42fee00000(SB),X5;AT	X1,X5;w	·gcf64_3dea39ef35793c76(SB),X4;A$1,G;T	ab;aa:w	·gcf64_3fe62e42fee00000(SB),X5;AT	X1,X5;w	·gcf64_bdea39ef35793c76(SB),X4;A$-1,G;ab:Al	X5,X1;Ac	X4,X1;Ac	X1,X5;Ac	X4,X5;ac:w	·gcf64_3fe0000000000000(SB),X3;AJ	X1,X3;Al	X3,X4;AJ	X1,X3;w	·gcf64_be8afdb76e09c32d(SB),X6;AJ	X3,X6;w	·gcf64_3ed0cfca86e65239(SB),X7;AT	X6,X7;AJ	X3,X7;w	·gcf64_bf14ce199eaadbb7(SB),X6;AT	X7,X6;AJ	X3,X6;w	·gcf64_3f5a01a019fe5585(SB),X7;AT	X6,X7;AJ	X3,X7;w	·gcf64_bfa11111111110f4(SB),X6;AT	X7,X6;AJ	X3,X6;w	·gcf64_3ff0000000000000(SB),X7;AT	X7,X6;AJ	X6,X4;w	·gcf64_4008000000000000(SB),X8;Ac	X4,X8;Ac	X8,X6;AJ	X1,X8;w	·gcf64_4018000000000000(SB),X4;Ac	X8,X4;DIVSD	X4,X6;AJ	X3,X6;J	G,G;R	ad;AJ	X1,X6;Ac	X3,X6;Ac	X6,X1;Al	X1,X3;T	an;ad:Ac	X5,X6;AJ	X1,X6;Ac	X5,X6;Ac	X3,X6;I	G,$-1;R	ae;Ac	X6,X1;w	·gcf64_3fe0000000000000(SB),X3;AJ	X1,X3;w	·gcf64_bfe0000000000000(SB),X1;AT	X1,X3;T	an;ae:I	G,$1;R	ag;w	·gcf64_bfd0000000000000(SB),X3;Am	X1,X3;v	af;w	·gcf64_3fe0000000000000(SB),X4;AT	X1,X4;Ac	X4,X6;w	·gcf64_c000000000000000(SB),X3;AJ	X6,X3;T	an;af:Ac	X6,X1;AT	X1,X1;AT	X7,X1;Al	X1,X3;T	an;ag:E	1023(G),F;A	F,F;y$52,F;B	F,X3;I	G,$57;AM	aj;Ac	X6,X1;AT	X7,X1;I	G,$1024;R	ah;AT	X1,X1;w	·gcf64_7fe0000000000000(SB),X3;AJ	X1,X3;T	ai;ah:AJ	X1,X3;ai:w	·gcf64_bff0000000000000(SB),X1;AT	X1,X3;T	an;aj:A	G,F;S$1023,G;A	G,G;y$52,G;B	G,X4;I	F,$19;AU	ak;Ac	X4,X7;Ac	X6,X1;AT	X1,X7;T	al;ak:AT	X4,X6;Ac	X6,X1;AT	X7,X1;Al	X1,X7;al:AJ	X3,X7;Al	X7,X1;am:w	·gcf64_3ff0000000000000(SB),X7;Al	X1,X3;an:B$4607182418800017407,G;j	G,D;AM	ao;B$4490088828488384512,G;j	G,D;AU	aq;Al	X3,X0;AT	X3,X0;Al	X3,X1;AJ	X3,X3;AT	X7,X1;DIVSD	X1,X3;Ac	X3,X0;AJ	X2,X0
w X0,r0+16(FP)
c
ao:AT	X3,X7;Al	X3,X0;DIVSD	X7,X0;AT	X3,X0;AJ	X2,X0
w X0,r0+16(FP)
c
ap:w	·gcf64_c0962066151add8b(SB),X0;AT	X1,X0;AT	X2,X2;w	X2,40a;B D,(g);w X0,8a;M ·gcasmFwdFn37872(SB);w 16a,X0;w	·gcf64_7fc0000000000000(SB),X1;AJ	X1,X0;AJ	X1,X0;w	40a,X1;AJ	X1,X0;aq:
w X0,r0+16(FP)
c

TEXT ·Fn383(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,44a
B	m+0(FP),D
A	l1+12(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
A	l1+12(FP),G
A	l0+8(FP),F
I	G,F;X	a0;A	44a,K;I	D,K;A	D,H;Ag	K,D;I	D,$2;A$2,N;Ag	N,D;J	D,D;X	a1
B	m+0(FP),P
B	32(P),P;T	a3;a0:S	D,D
A D,r0+16(FP)
c
a1:I	K,$2;Ag	N,K;I	H,$2;Ag	N,H;t	H,K;A	K,D
A D,r0+16(FP)
c
a2:AP	D;q	F;q	G;a3:A	F,Q;U(Q)(P*1),Q;B	·_consts+24(SB),O;V	O,Q;U(Q)(P*1),Q;A	G,W;U(W)(P*1),W;V	W,O;U(O)(P*1),O;I	O,Q;R	a4;I	D,$1;R	a2;T	a1;a4:t	O,Q;A	Q,D
A D,r0+16(FP)
c

TEXT ·Fn3922(SB),$40-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),H;E	64(K),N;E	16(K),P;A(P)(H*1),P;V$80,P;A(P)(H*1),P;V$4,P;A(P)(H*1),P;A(N)(H*1),Q;J	P,P;X	a1;B	64(D),H;C	P,P;j	H,P;v	a9;B	56(D),H;y$4,P;B(H)(P*1),O;B	8(H)(P*1),F;B	Ty3(SB),H;j	O,H;R	a8
B	D,m+0(FP)
A	K,l0+8(FP)
A	N,28a;A	Q,24a;B(F),G;M	G
B	m+0(FP),G
I	40(G),$0;R	a0;B	32(G),H
A	l0+8(FP),K
A	28a,N;A	24a,Q;T	a1;a0:
c
a1:E	72(Q),D;A(H)(D*1),G;I	G,K;R	a2;A$0,(H)(D*1);T	a3;a2:E	76(Q),D;A(D)(H*1),G;I	G,K;R	a3;A$0,(H)(D*1);a3:E	68(K),D;E	72(K),G;A(H)(G*1),F;A(H)(D*1),D;J	F,F;X	a4;E	68(F),K;A	D,(H)(K*1);T	a5;a4:E	64(Q),K;A	D,(H)(K*1);a5:J	D,D;X	a6;V$72,D;A	F,(H)(D*1);T	a7;a6:E	68(Q),D;A	F,(H)(D*1);a7:A$0,(H)(G*1);B$0,(H)(N*1)
c
a8:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);AO	D,D

TEXT ·Fn3937(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;E	64(K),P;E	16(K),Q;A(Q)(F*1),Q;V$96,Q;A(P)(F*1),P;A(Q)(F*1),K;J	G,G;R	a0;S	D,D;T	ab;a0:J	N,N;R	a1;S	D,D;T	ab;a1:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	P,72a;A	K,68a;E(N)(G*1),Q;E-1(Q),Q;A	Q,Q;U(Q)(F*1),Q;B	·_consts+208(SB),O;V	O,Q;U(Q)(F*1),Q;A	G,W;U(W)(F*1),W;V	W,O;U(O)(F*1),O;B	·_consts+216(SB),W;A(W)(F*1),W;Ad	O,O;Ad	Q,O;E(N)(O*1),Q;J	W,W;R	a2;B	F,80a;A	W,60a;A	Q,64a;M Hp9(SB);A	60a,D;J	D,D
A	l1+12(FP),G
B	80a,F;A	68a,K
A	l2+16(FP),N
A	72a,P;A	64a,Q;A	D,W
B	m+0(FP),D
a2:X	aj;B	·_consts+224(SB),O;B	D,H;A	Q,D;B	F,Q;S	F,F;DIVL	W;AC$4,F;V	F,O;A(O)(Q*1),O;J	O,O;X	a7;E	21375824(F),W;T	a4;a3:E	21375808(F),W;a4:E	8(W),F;A(F)(Q*1),F;I	N,F;X	a5;AB	a6;T	a7;a5:A	W,76a;B	H,D;A	O,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn3799(SB);C 24a,D
B	m+0(FP),F
B	32(F),H;J	D,D;R	a8
A	l1+12(FP),G
A	68a,K
A	l2+16(FP),N
A	72a,P;A	76a,W;B	H,Q;B	F,H;a6:E	12(W),F;A(F)(Q*1),F;AC$4,F;B	·_consts+232(SB),O;V	F,O;A(O)(Q*1),O;J	O,O;R	a3;a7:S	D,D;T	a9;a8:
A	l1+12(FP),G
A	68a,K
A	l2+16(FP),N
A	72a,P;A	76a,D;B	H,Q;B	F,H;a9:J	D,D;X	aa;E	4(D),G;A(Q)(G*1),G;T	ac;aa:B	·_consts+240(SB),F;A(Q)(F*1),F;B	H,D;A	N,H;A	G,N;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn3772(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	ad;B	32(F),F;A	72a,P;ab:A	D,G;B	F,Q;ac:J	G,G;X	ae;J	P,P;X	ae;V$28,G;A(Q)(G*1),G;T	ag;ad:S	D,D
A D,r0+24(FP)
c
ae:S	D,D
A D,r0+24(FP)
c
af:A	F,P;ag:E	4(P),F;A(Q)(F*1),F;I	F,G;X	ai;E	56(P),F;A(Q)(F*1),F;I	F,G;X	ah;E	68(P),F;A(Q)(F*1),F;J	F,F;R	af;T	ae;ah:A	P,D
A D,r0+24(FP)
c
ai:A	P,D
A D,r0+24(FP)
c
aj:M	Tdiv(SB);AO	D,D

TEXT ·Fn420(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;A	80(D),H;A	H,48a;E-64(H),P;A	P,80(D);B	·_consts+32(SB),Q;A(F)(Q*1),Q;J	Q,Q;X	a0;E-16(H),G;B$0,(F)(G*1);E-48(H),N;A	N,52a;B$0,(F)(N*1);E-56(H),N;B$0,(F)(N*1);E-8(H),N;A$0,(F)(N*1);E-24(H),N;B$0,(F)(N*1);E-32(H),N;B$0,(F)(N*1);E-40(H),N;B$0,(F)(N*1);A$0,(F)(G*1);E-44(H),G;A$2,(F)(G*1);E-52(H),G;A$1,(F)(G*1);B D,(g);A K,8a;M ·gcasmFwdFn15578(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a1;B	32(G),F;A	52a,H;A	D,(F)(H*1);B	·_consts+32(SB),H;A(F)(H*1),K;A	48a,F;V$-56,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13516(SB)
B	m+0(FP),F
I	40(F),$0;X	a2;T	a1;a0:A	P,Q;A	K,(F)(Q*1);S	K,K;A$2,G;A$8635152,N;A	P,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;X	a2;a1:
c
a2:A	48a,D;A	D,80(F)
c

TEXT ·Fn4237(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	G,H;U(F)(H*1),H;I	H,$93;X	a3;E	72(K),H;A(H)(F*1),P;E	68(K),Q;A(Q)(F*1),O;E	1(O),W;I	P,W;AB	a0
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,60a;A	Q,56a;A	O,44a;E	64(K),H;A	H,52a;A(H)(F*1),K;A	K,40a;t	K,P;A	P,48a;E	4097(P),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn4328(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a2;B	32(F),G;A	52a,F;A	D,(G)(F*1);J	D,D;X	a1;A	48a,K;E(D)(K*1),K;E	4097(K),K;A	60a,H;A	K,(G)(H*1);A	44a,K;A	40a,H;t	H,K;E(K)(D*1),O
A	l0+8(FP),K
A	56a,Q;B	G,F
A	l1+12(FP),G
a0:A	O,H;z$93,(F)(H*1);A	K,K;A$3164,(F)(K*1);E	1(O),K;A	K,(F)(Q*1);A	G,D
A D,r0+24(FP)
c
a1:
A	l0+8(FP),F
V$124,F;A$2,(G)(F*1)
A	l2+16(FP),D
A D,r0+24(FP)
c
a2:S	D,D
A D,r0+24(FP)
c
a3:A	K,K;A$3166,(F)(K*1);E	1(G),D
A D,r0+24(FP)
c

TEXT ·Fn4274(SB),$96-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),F;A	F,72a;E-16(F),H;B	32(D),P;A	H,80(D);J	N,N;R	ag;E-4(F),Q;E-32(F),O;A	O,80(D);A	Q,Q;A$0,(P)(Q*1);E	16(K),O;A(O)(P*1),W;E	8(W),Y;A(Y)(P*1),Y;J	Y,Y;R	a0;S	W,W;T	a1;a0:A	W,W;A(W)(P*1),W;E(W)(Y*4),W;E-4(W),W;A	W,W;A(W)(P*1),W;a1:E	40(K),Y;U(P)(Y*1),Y;I	Y,$1;R	ac;E	12(W),Y;A(Y)(P*1),Y;I	Y,$2;X	a2;A	G,N;T	ad;a2:E	4(W),Y;A(Y)(P*1),Y;V$-178,Y;I	Y,$11;v	a3;A	G,N;T	ad;a3:C	Y,Y;A	G,N;B	Y,G;A$1,d;AC	G,d;J$2371,d;X	ad;A	H,60a;B	Q,80a;A	O,76a;E-20(F),N;A$181,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn4325(SB);C 24a,D;A	D,56a;A	72a,N;V$-24,N
B	m+0(FP),D
A	l0+8(FP),K
A$178,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn4325(SB);C 24a,D
B	m+0(FP),F
B	32(F),H;A	56a,P;J	P,P;X	a6;J	D,D;X	a4;A	72a,Q;E-20(Q),O;A(O)(H*1),O;E-24(Q),W;A(W)(H*1),W;I	W,O;AB	a7;T	a5;a4:A	72a,Q;a5:V$92,P;A(P)(H*1),P;B	F,D;A	Q,F
A	l0+8(FP),K
A	l1+12(FP),N
A	P,W;B	H,P;A	60a,H;T	af;a6:J	D,D;X	aa;A	72a,Q;a7:E	28(D),P;A(P)(H*1),P;J	P,P;X	a8;B	80a,O;A$1,(H)(O*1)
A	l1+12(FP),G
A	Q,F
A	l0+8(FP),K
A	D,W;B	H,P
B	m+0(FP),D
A	60a,H;T	ac;a8:E-24(Q),P;A(P)(H*1),P;E-1(P),O;A	76a,W;A(H)(W*1),W;E	8(W),Y;A(H)(Y*1),Y;I	Y,O;AU	a9;B	F,D
A	l1+12(FP),G
A	Q,F
A	l0+8(FP),K
S	W,W;B	H,P;A	60a,H;T	ac;a9:A	W,O;A(H)(O*1),O;E(O)(P*4),O;E-4(O),O;A	O,O;A(O)(H*1),W;B	F,D
A	l1+12(FP),G
A	Q,F
A	l0+8(FP),K
B	H,P;A	60a,H;T	ac;aa:A	76a,P;A(H)(P*1),P;E	8(P),Q;A(H)(Q*1),Q;J	Q,Q;R	ab;B	F,D
A	l1+12(FP),G
A	72a,F
A	l0+8(FP),K
S	W,W;B	H,P;A	60a,H;T	ac;ab:A	P,Q;A(H)(Q*1),Q;A(Q)(H*1),W;B	F,D
A	l1+12(FP),G
A	72a,F
A	l0+8(FP),K
B	H,P;A	60a,H;ac:J	W,W;X	ae;A	G,N;ad:E	4(W),Q;A(Q)(P*1),Q;I	Q,$181;R	af;E	12(W),Q;A(P)(Q*1),Q;I	Q,$2;R	af;E	92(W),Q;A(P)(Q*1),W;T	af;ae:A	G,N;S	W,W;af:A	H,80(D);T	ah;ag:E-4(F),H;A$0,(P)(H*1);A	N,W;A	G,N;ah:A	W,64a;E	4(K),F;A	F,76a;A(F)(P*1),K;E	40(N),F;A(P)(F*1),G;E	12(W),F;A(P)(F*1),N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn4115(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	aj;J	D,D;R	ai;A	72a,K;S	O,O;T	as;ai:A	D,68a;B	32(F),H
A	l1+12(FP),K
E	8(K),P;A(P)(H*1),P;E	48(D),Q;A	P,(H)(Q*1);A	76a,P;A(P)(H*1),P;V$88,P;A(P)(H*1),N;E	52(D),G;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn4152(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	ak;aj:S	D,D
A D,r0+24(FP)
c
ak:B	32(F),G
A	l0+8(FP),K
V$60,K;A	D,(G)(K*1);J	D,D;X	al;A	72a,K;S	O,O;T	as;al:A	72a,K;E-4(K),H;A(H)(G*1),H;I	H,$1;R	ap;A	64a,H;E	24(H),N;A(N)(G*1),P;J	P,P;X	am;E	20(P),Q;A	68a,O;A	O,(G)(Q*1);E	28(H),Q;A(Q)(G*1),Q;T	ao;am:E	28(H),Q;A(Q)(G*1),Q;J	Q,Q;R	an;A	68a,O;S	Q,Q;T	ao;an:E	32(Q),O;A	68a,W;A	W,(G)(O*1);A	W,O;ao:E	24(O),W;A	P,(G)(W*1);E	20(O),P;A	H,(G)(P*1);E	28(O),H;A	Q,(G)(H*1);A	O,(G)(N*1);T	as;ap:A	64a,H;E	36(H),N;A(N)(G*1),P;J	P,P;X	aq;E	20(P),Q;A	68a,O;A	O,(G)(Q*1);T	ar;aq:E	32(H),Q;A	68a,O;A	O,(G)(Q*1);ar:E	24(O),Q;A	P,(G)(Q*1);E	20(O),P;A$0,(G)(P*1);E	28(O),P;A	H,(G)(P*1);A	O,(G)(N*1);as:A	K,80(F);A	O,D
A D,r0+24(FP)
c

TEXT ·Fn4486(SB),$120-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),F;A	80(D),O;A	O,92a;E-16(O),W;A	W,80(D);E-4(O),W;A$0,(F)(W*1);B	·_consts+248(SB),W;A(W)(F*1),W;B	·_consts+256(SB),Y;A(Y)(F*1),F;V$-4,O;A	N,K;A	H,G;A	Q,N;A	P,H;A	W,P;A	F,Q;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;M ·gcasmFwdFn4756(SB);C 40a,D
B	m+0(FP),F
I	40(F),$0;R	a2;A	D,96a;B	32(F),G;E	16(D),H;A	H,100a;A(H)(G*1),K
A	l1+12(FP),H
A	H,H;A	K,(G)(H*1);q	K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;B	32(G),F
A	l0+8(FP),H
A	H,H;A	D,(F)(H*1);A	100a,H;A(H)(F*1),N;I	N,$-1;X	a0;B	F,104a;q	N;A	96a,F;V$20,F;A	D,K;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),G
B	104a,F;a0:A	96a,K;E	4(K),H;A(H)(F*1),F;AD$6,F;AM	a3;AD$7,F;AB	a1;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
T	a3;a1:B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;X	a3;a2:S	D,D
A D,r0+32(FP)
c
a3:A	92a,F;A	F,80(G)
A	l3+20(FP),D
A D,r0+32(FP)
c

TEXT ·Fn4552(SB),$0-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
AE	AL,(D);E-10434(K),F;I	F,$281;AU	a1;E-10598(K),F;B	32(D),H;I	K,$10596;AS	DIB;U	DIB,N;I	F,$9;SETHI	DL;U	DL,F;J	N,F;X	a0;A	G,G;A$0,(H)(G*1);B	·_consts+264(SB),G;E(G)(K*2),G;A	G,G;n(H)(G*1),G;A	G,F;AG$983040,G;A	F,K;AG$65536,F;I	K,$57344;A	K,H;Ag	G,K;I	H,$61440;Ag	F,K;T	a2;a0:B	·_consts+264(SB),F;E(F)(K*2),F;A	F,F;n(H)(F*1),F;A	G,G;A	F,K;AG$983040,F;A	K,N;AG$65536,K;I	N,$57344;A	N,P;Ag	F,N;I	P,$61440;Ag	K,N;A	N,(H)(G*1);A$8419,D
A D,r0+16(FP)
c
a1:S	K,K;a2:A	K,D
A D,r0+16(FP)
c

TEXT ·Fn4786(SB),$72-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
B	32(D),F;E	9(G),Q;U(Q)(F*1),Q;J	Q,Q;X	a0;A	G,Q;A(Q)(F*1),Q;q(F)(Q*1);a0:E	9(N),Q;U(Q)(F*1),Q;J	Q,Q;X	a1;A	N,Q;A(Q)(F*1),Q;q(F)(Q*1);a1:
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
E	4(K),Q;U(Q)(F*1),Q;AD$6,Q;AM	a2;A	K,Q;q(F)(Q*1);a2:
B	D,m+0(FP)
A	P,l4+24(FP)
A$8418371,G;A$3,N;A	K,H;A	P,K;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·Fn11554(SB)
B	m+0(FP),D
I	40(D),$0;R	a3
A	l4+24(FP),K
A$8884994,G;A$5,N
A	l1+12(FP),H
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11557(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F
A	l2+16(FP),H
A	H,P;B(F)(P*1),F;AA	F,F;X	a4
A	l4+24(FP),K
A$8603347,G;A$3,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11557(SB)
B	m+0(FP),D
I	40(D),$0;R	a3
A	l3+20(FP),H
AK$16,H
A	l4+24(FP),K
A$8577833,G;A$5,N;B D,(g);A K,8a;A G,12a;A N,16a;B H,24a;M ·gcasmFwdFn11550(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:
c
a4:
c

TEXT ·Fn4862(SB),$56-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
AE	AL,(D);J	G,G;R	a0;B	32(D),F;A$2,D;T	a6;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
E	20(G),K;A	K,44a;A$8693501,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;R	a1
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),N
A$1,D;T	a6;a1:
B	m+0(FP),D
A	44a,K;A$8405343,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;R	a2
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),N
A$2,D;T	a6;a2:
B	m+0(FP),D
A	44a,K;A$8711136,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;R	a3
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),N
A$3,D;T	a6;a3:
B	m+0(FP),D
A	44a,K;A$8421897,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;R	a4
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),N
A$4,D;T	a6;a4:
B	m+0(FP),D
A	44a,K;A$8811225,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a5;A$-1,D;T	a7;a5:
B	m+0(FP),G
B	32(G),F
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),N
A$5,D;a6:B	·_consts+272(SB),K;A	D,(F)(K*1);E(H)(N*1),K;A	K,K;E	20(G),H;J	G,G;A$0,G;u	H,G;A	G,(F)(K*1);S	D,D;a7:
A D,r0+32(FP)
c

TEXT ·Fn5073(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	96(D),P;A	H,Q;t	P,H;I	H,$65536;AI	a0;M Hp24(SB);T	aa;a0:
B	D,m+0(FP)
A	Q,52a;B	32(D),H;E-16(Q),P;A	P,80(D);A	K,O;A(O)(H*1),O;J	O,O;R	a2;J	N,N;X	a1;A$-1,G;T	a7;a1:E	24(K),F;A(F)(H*1),F;V$4,F;A(F)(H*1),F;A	P,Q;A	F,(H)(Q*1);S	K,K;A$9048228,G;A	P,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,D;A	52a,Q;A$-1,G;T	a7;a2:E	8(O),P;A(H)(P*1),P;I	P,$1;AU	a4;J	N,N;X	a3;A$-1,G;T	a7;a3:S	K,K;A$8505515,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,D;A	52a,Q;A$-1,G;T	a7;a4:A	O,N;A(N)(H*1),K;E	76(K),N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	a9;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty3(SB),H;j	P,H;R	a8
A	G,l1+12(FP)
B(F),G;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;X	a6;a5:S	D,D
A D,r0+24(FP)
c
a6:B	32(G),F
A	l1+12(FP),K
E	8(K),H;A$4,(F)(H*1);A	K,K;A	D,H;B	H,(F)(K*1);B	G,D;A	52a,Q;S	G,G;a7:A	Q,80(D);A	G,D
A D,r0+24(FP)
c
a8:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn5074(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	96(D),P;A	H,Q;t	P,H;I	H,$65536;AI	a0;M Hp24(SB);T	aa;a0:
B	D,m+0(FP)
A	Q,52a;B	32(D),H;E-16(Q),P;A	P,80(D);A	K,O;A(O)(H*1),O;J	O,O;R	a2;J	N,N;X	a1;A$-1,G;T	a7;a1:E	24(K),F;A(F)(H*1),F;V$4,F;A(F)(H*1),F;A	P,Q;A	F,(H)(Q*1);S	K,K;A$9048228,G;A	P,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,D;A	52a,Q;A$-1,G;T	a7;a2:E	8(O),P;A(H)(P*1),P;I	P,$1;AU	a4;J	N,N;X	a3;A$-1,G;T	a7;a3:S	K,K;A$8505515,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,D;A	52a,Q;A$-1,G;T	a7;a4:A	O,N;A(N)(H*1),K;E	60(K),N;l	N,H;C(H),H;B	64(D),N;j	N,H;v	a9;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty3(SB),H;j	P,H;R	a8
A	G,l1+12(FP)
B(F),G;k$-24;M	G;k$24
B	m+0(FP),G
I	40(G),$0;X	a6;a5:S	D,D
A D,r0+24(FP)
c
a6:B	32(G),F
A	l1+12(FP),K
E	8(K),H;A$4,(F)(H*1);A	K,K;A	D,H;B	H,(F)(K*1);B	G,D;A	52a,Q;S	G,G;a7:A	Q,80(D);A	G,D
A D,r0+24(FP)
c
a8:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn508(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),Q;A(Q)(F*1),Q;I	Q,$1;R	a1;B	·_consts+40(SB),Q;E	56(K),O;U(O)(F*1),O;E	48(K),W;A(Q)(F*1),Q;I	O,$8;R	a5;J	Q,Q;X	a4;A	W,O;A(F)(O*1),O;V$16,O;A(F)(O*1),O;I	O,Q;X	a4;E	16(Q),Y;U(F)(Y*1),Y;AD$0,Y;AB	a7;E	312(O),Y;A(Y)(F*1),Y;J	Y,Y;X	a0;V$328,O;A(O)(F*1),O;AP	Y;T	aa;a0:S	Y,Y;T	a8;a1:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A$1,G;S	F,F;S	K,K;S	H,H;S	N,N;T	a3;a2:
c
a3:A	N,P;A	K,N;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a2;a4:
c
a5:J	Q,Q;R	a6;A$9,G;A$1,F;S	K,K;A$18,H;A	W,N;T	a3;a6:V$4,Q;A(Q)(F*1),K;V$20,K;A$3,G;A$1,F;S	H,H;A	W,N;T	a3;a7:V$8,O;A(O)(F*1),O;I	O,Q;AW	R12B;U	R12B,Y;X	a8;J	O,O;R	a7;a8:J	Y,Y;R	a4;T	a5;a9:V$4,O;AP	Y;aa:A	O,d;A(F)(d*1),d;I	d,Q;AW	R13B;U	R13B,d;X	ab;J	Y,Y;R	a9;A	d,Y;T	a8;ab:A	d,Y;T	a8

TEXT ·Fn5101(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	80(D),H;E-16(H),P;A	P,80(D);A	K,Q;A(Q)(F*1),Q;J	Q,Q;X	a1;A	Q,Q;A(Q)(F*1),Q;J	Q,Q;X	a1;A	Q,K;A(F)(K*1),K;E	4(Q),N;A(N)(F*1),N;E	8(Q),P;A(F)(P*1),P;E	8(G),Q;A	P,(F)(Q*1);E	4(G),Q;A	N,(F)(Q*1);A	G,G;A	K,(F)(G*1);J$65280,P;R	a0;S	G,G;T	a3;a0:A	K,G;q(F)(G*1);S	G,G;T	a3;a1:J	N,N;X	a2;A$-1,G;T	a3;a2:
B	D,m+0(FP)
A	H,52a;E	24(K),H;A(H)(F*1),H;V$4,H;A(H)(F*1),H;A	P,Q;A	H,(F)(Q*1);S	K,K;A$9048228,G;A	P,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;B	F,D;A	52a,H;A$-1,G;a3:A	H,80(D);A	G,D
A D,r0+24(FP)
c
a4:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn5102(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;A	80(D),H;E-16(H),P;A	P,80(D);A	K,Q;A(Q)(F*1),Q;J	Q,Q;X	a1;A	Q,Q;A(Q)(F*1),Q;J	Q,Q;X	a1;E	16(Q),K;A(K)(F*1),K;E	20(Q),N;A(N)(F*1),N;E	24(Q),P;A(P)(F*1),P;E	8(G),Q;A	P,(F)(Q*1);E	4(G),Q;A	N,(F)(Q*1);A	G,G;A	K,(F)(G*1);J$65280,P;R	a0;S	G,G;T	a3;a0:A	K,G;q(F)(G*1);S	G,G;T	a3;a1:J	N,N;X	a2;A$-1,G;T	a3;a2:
B	D,m+0(FP)
A	H,52a;E	24(K),H;A(H)(F*1),H;V$4,H;A(H)(F*1),H;A	P,Q;A	H,(F)(Q*1);S	K,K;A$9048228,G;A	P,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;B	F,D;A	52a,H;A$-1,G;a3:A	H,80(D);A	G,D
A D,r0+24(FP)
c
a4:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn5118(SB),$72-12
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	ab;a0:
B	D,m+0(FP)
B	32(D),H;E-32(P),N;A	N,80(D);E-8(K),N;A	N,N;A(N)(H*1),P;J	P,P;X	a6
A	K,l0+8(FP)
A	P,Q;A(Q)(H*1),Q;J	Q,Q;X	a5;B	N,56a;A	Q,52a;A	Q,P;A(P)(H*1),P;J	P,P;X	a2;E	4(P),O;A(O)(H*1),O;V$48,O;l	O,H;C(H),H;B	64(D),O;j	O,H;v	aa;B	56(D),O;y$4,H;B(O)(H*1),W;B	8(O)(H*1),F;B	Ty2(SB),H;j	W,H;R	a9;B(F),H;A	P,K;A$1,G;k$-24;M	H;k$24
B	m+0(FP),H
I	40(H),$0;R	a7;J	D,D;R	a1;B	32(H),G;B	H,D
A	l0+8(FP),K
B	56a,N;A	52a,Q;B	G,H;T	a2;a1:B	H,D;S	K,K;A$2,G;A$8490892,N;A	K,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn10898(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;B	32(D),H
A	l0+8(FP),K
B	56a,N;A	52a,Q;a2:E	4(Q),G;A(H)(G*1),G;J	G,G;X	a3;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A	52a,Q;a3:A	Q,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;B	32(D),G;B	56a,F;A(F)(G*1),G;J	G,G;R	a4
A	l0+8(FP),K
T	a6;a4:A	G,P;a5:A	P,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a7
A	l0+8(FP),K
a6:B D,(g);A K,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),G
I	40(G),$0;X	a8;a7:
c
a8:V$32,80(G)
c
a9:B	W,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:T	ab

TEXT ·Fn5131(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;I	K,$2097152;AM	a0;J$2097151,K;R	a0;B	·_consts+280(SB),P;A$28,(F)(P*1);a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	H,l3+20(FP)
J	K,K;R	a1;B	·_consts+280(SB),P;A$28,(F)(P*1);A$-1,P;T	a5;a1:E	24(K),P;I	K,P;v	a2;B	·_consts+280(SB),P;A$48,(F)(P*1);A$-1,P;T	a5;a2:
A	N,l2+16(FP)
A	P,K;B D,(g);A K,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;R	a3;B	·_consts+280(SB),H;A$48,(F)(H*1);A$-1,D;T	a4;a3:B	F,64a;E	16(D),H
A	l0+8(FP),N
A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);E	4(D),H;A$34,(F)(H*1);A	D,H;A$3,(F)(H*1);E	24(D),K;A	K,52a;B	G,D;S	G,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB)
B	m+0(FP),G
B	64a,F;A	52a,D;a4:
A	l1+12(FP),G
A	l0+8(FP),K
A	l3+20(FP),H
A	l2+16(FP),N
A	D,P
B	m+0(FP),D
a5:I	P,$-1;X	ab;A	P,56a;A	N,G;A$1,(F)(G*1);A$20,K;B D,(g);A K,8a;M ·gcasmFwdFn38022(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;X	a7;E-4(D),H;A	H,H;U(F)(H*1),H;J$3,H;R	a6;J	D,D;T	a7;a6:A	D,60a;B	F,72a;A	D,K;A$20,N;B	G,D;S	G,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB);A	60a,F;J	F,F;A	F,D
B	m+0(FP),G
B	72a,F;a7:
A	l1+12(FP),H
A	H,H;A	D,(F)(H*1);R	aa;A	56a,K;E-8(K),H;A	H,H;A(F)(H*1),H
A	l0+8(FP),N
I	H,N;X	a8;B	·_consts+280(SB),G;A$28,(F)(G*1);T	a9;a8:V$-24,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),F;a9:
A	l3+20(FP),G
A	G,G;A$9107813,(F)(G*1);S	D,D
A D,r0+24(FP)
c
aa:E	16(D),G;A	56a,K;A	K,(F)(G*1);E	4(D),G
A	l0+8(FP),K
A	K,(F)(G*1);A	D,G;E	4(D),K;A	K,(F)(G*1);A$1,D
A D,r0+24(FP)
c
ab:A	H,G;A$8694960,(F)(G*1);S	D,D
A D,r0+24(FP)
c

TEXT ·Fn5143(SB),$120-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;A	80(D),F;E-48(F),H;A	H,80(D);E	28(K),H;A(H)(G*1),H;I	H,$1;X	a0;S	G,G;T	a7;a0:E	56(K),H;U(H)(G*1),H;I	H,$6;X	a1;S	G,G;T	a7;a1:E	48(K),H;A(H)(G*1),K;E	16(K),H;A(H)(G*1),G;J	G,G;R	a2;S	G,G;T	a7;a2:
B	D,m+0(FP)
A	F,56a;A	K,72a;B D,(g);A K,8a;M ·gcasmFwdFn5238(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a6;J	D,D;X	a5;A	D,68a;B	32(G),F;B	·_consts+288(SB),H;E	8(D),P;B(F)(P*1),P;A(H)(F*1),H;AA	P,P;R	a3;A	H,84a;A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn13772(SB);B 16a,D
B	m+0(FP),G
B	32(G),F;A	84a,H;B	D,P;A	68a,D;a3:E	48(H),Q;A	Q,Q;B	·_consts+296(SB),O;V$60,H;A(F)(H*1),H;A(F)(Q*1),Q;AH(F)(O*1),P;B	P,88a;AA	H,H;R	a4;B	F,104a;A	Q,80a;B	H,96a;M Hp9(SB);B	96a,D;AA	D,D
B	m+0(FP),G
B	104a,F;B	D,H;B	88a,P;A	80a,Q;A	68a,D;a4:X	ai;A	D,K;B	P,D;B	F,N;S	F,F;DIVQ	H;E(Q)(F*4),F;A	F,F;A(N)(F*1),F;J	F,F;R	ad;S	D,D;T	a8;a5:B	G,D;A	56a,F;S	G,G;T	a7;a6:S	D,D
A D,r0+16(FP)
c
a7:A	F,80(D);A	G,D
A D,r0+16(FP)
c
a8:J	D,D;R	a9;B	G,D;A	56a,F;S	G,G;T	a7;a9:E	296(D),F;U(N)(F*1),F;J	F,F;X	aa;B	G,D;A	56a,F;S	G,G;T	a7;aa:B	·_consts+304(SB),F;U(N)(F*1),F;I	F,$1;X	ab;B	G,D;A	56a,F;A$1,G;T	a7;ab:A	56a,F;E-40(F),H;E-8(F),P;B$0,(N)(P*1);E-16(F),P;B$0,(N)(P*1);E-24(F),P;B$0,(N)(P*1);E-32(F),P;B$0,(N)(P*1);A	H,P;B$0,(N)(P*1);A	72a,P;E	4(P),Q;U(N)(Q*1),Q;AD$6,Q;AM	ac;A	P,Q;q(N)(Q*1);ac:A	H,60a;V$-20,F;A	P,(N)(F*1);A	D,K;B	G,D;A	H,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn5237(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a6;A	D,76a;B	F,D;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn13768(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;A	76a,K;J	K,K;AW	BL;U	BL,K;B	G,D;A	56a,F;A	K,G;T	a7;ad:A	F,H;B(N)(H*1),H;j	H,P;R	ae;E	8(F),H;A(H)(N*1),H;I	K,H;X	ag;E	16(H),Q;A(N)(Q*1),Q;E	16(K),O;A(N)(O*1),O;I	O,Q;R	ae;A	F,64a;E	20(H),F;E	20(K),H;B	G,D;A	F,K;A	H,G;A	Q,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37983(SB);C 24a,D
B	m+0(FP),F
B	32(F),H;J	D,D;X	af;B	F,G;A	64a,F;A	68a,K;B	88a,P;B	H,N;ae:V$12,F;A(F)(N*1),F;J	F,F;R	ad;S	D,D;T	a8;af:B	F,G;A	64a,F;B	H,N;ag:E	16(F),H;V$20,F;U(F)(N*1),F;A(H)(N*1),H;I	F,$1;X	ah;A	H,D;T	a8;ah:E	16(H),F;A(F)(N*1),D;T	a8;ai:M	Tdiv(SB);AO	D,D

TEXT ·Fn5295(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,68a;E-16(H),P;A	P,80(D);E	28(K),P;A(F)(P*1),P;I	P,$1;R	a3;E	56(K),P;U(P)(F*1),P;V$48,K;I	P,$4;X	a0
A	G,l1+12(FP)
A	K,76a;E-8(H),G;A	G,72a;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11526(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;X	a2;B	32(F),D
A	l1+12(FP),G
A	68a,H;A	72a,K;B	D,N;B	F,D;B	N,F;a0:A	K,K;U(K)(F*1),K;J$127,K;R	a1;V$8,G;A$3,(F)(G*1);T	a5;a1:V$8,G;A$2,(F)(G*1);T	a5;a2:B	F,D;A$9,G;A$1,F;A	76a,K;T	a4;a3:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A$1,G;S	F,F;S	K,K;a4:S	N,N;A	N,H;A	K,P;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,D;A	68a,H;a5:A	H,80(D)
c
a6:
c

TEXT ·Fn5298(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,68a;E-16(H),P;A	P,80(D);E	28(K),P;A(P)(F*1),P;I	P,$1;R	a3;E	56(K),P;U(F)(P*1),P;V$48,K;I	P,$4;X	a0
A	G,l1+12(FP)
A	K,76a;E-8(H),G;A	G,72a;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11526(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;X	a2;B	32(F),D
A	l1+12(FP),G
A	68a,H;A	72a,K;B	D,N;B	F,D;B	N,F;a0:A	K,K;A(K)(F*1),K;I	K,$65535;R	a1;V$8,G;A$3,(F)(G*1);T	a5;a1:V$8,G;A$2,(F)(G*1);T	a5;a2:B	F,D;A$9,G;A$1,F;A	76a,K;T	a4;a3:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A$1,G;S	F,F;S	K,K;a4:S	N,N;A	N,H;A	K,P;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;B	F,D;A	68a,H;a5:A	H,80(D)
c
a6:
c

TEXT ·Fn5300(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,68a;E-16(H),P;A	P,80(D);E	28(K),P;A(F)(P*1),P;I	P,$1;R	a2;E	56(K),P;U(F)(P*1),P;V$48,K;I	P,$4;X	a0
A	G,l1+12(FP)
A	K,76a;E-8(H),G;A	G,72a;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11526(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a5;J	D,D;X	a1;B	32(F),D
A	l1+12(FP),G
A	68a,H;A	72a,K;B	D,N;B	F,D;B	N,F;a0:A	K,K;B(F)(K*1),K;E	8(G),N;A$4,(F)(N*1);A	G,G;s$127,K;B	K,(F)(G*1);T	a4;a1:B	F,D;A$9,G;A$1,F;A	76a,K;T	a3;a2:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A$1,G;S	F,F;S	K,K;a3:S	N,N;A	N,H;A	K,P;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,D;A	68a,H;a4:A	H,80(D)
c
a5:
c

TEXT ·Fn5557(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B l2+16(FP),N
B	32(D),G;E	4(K),F;A(F)(G*1),F;E	4(F),H;A(H)(G*1),N;J	N,N;X	a3;V$8,F;U(F)(G*1),P;AD$0,P;AM	a6;AD$1,P;AM	a3
B	D,m+0(FP)
A	K,l0+8(FP)
A	H,52a;A	F,48a;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn22901(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a5;I	D,$100;R	a0;A$1,D;T	a4;a0:B	32(G),F;I	D,$101;X	a2;I	D,$1;R	a1;A	52a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn22903(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),F;B	D,G;a1:
A	l0+8(FP),P
E	64(P),Q;A(Q)(F*1),K;B	G,D;A	P,G;A$9121568,N;A$233,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn5529(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;T	a3;a2:A	48a,H;U(H)(F*1),N;AG$2,N;z	DIB,(F)(H*1);A	52a,H;A(H)(F*1),K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn22903(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a5;a3:S	D,D;a4:
A D,r0+24(FP)
c
a5:S	D,D
A D,r0+24(FP)
c
a6:s$254,P;z	R8B,(G)(F*1);A$1,D
A D,r0+24(FP)
c

TEXT ·Fn5709(SB),$88-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),F;E-16(F),H;B	32(D),P;A	H,80(D);I	N,$4097;R	a3
A	G,l1+12(FP)
E	4(K),Q;A(Q)(P*1),Q;E	32(Q),O;E	20(Q),W;A	O,O;E	8(Q),Y;A(Y)(P*1),d;A(W)(P*1),Z;A(P)(O*1),K;A	K,56a;AD$2,d;AB	a1;I	K,Z;AM	a0;A$3,K;T	ac;a0:E	16(Q),N;AC$4,K;V(P)(N*1),K;V$8,K;A	56a,N;T	aw;a1:I	K,Z;AM	a2;A$3,K;T	ac;a2:E	16(Q),N;AC$5,K;V(P)(N*1),K;V$8,K;A	56a,N;T	a6;a3:A$-1,G;a4:A	F,80(D);A	G,D
A D,r0+24(FP)
c
a5:V$32,K;A	G,N
A	l1+12(FP),G
a6:A	K,G;U(G)(P*1),G;J	G,G;R	a7;E	1(N),G;I	Z,G;R	a5
A	l1+12(FP),G
A$3,K;T	ac;a7:I	N,Z;AM	a8
A	l1+12(FP),G
A$3,K;T	ac;a8:AD$2,d;AB	a9;A	H,H;A	N,d;B	d,(P)(H*1);T	ab;a9:E	16(Q),d;AC$5,N;V(P)(d*1),N;E	24(N),d;A(d)(P*1),d;J	d,d;X	aa;E-4(F),H;A	H,H;A	d,(P)(H*1)
A	l1+12(FP),G
A$1,K;T	ac;aa:E	16(N),d;B(P)(d*1),d;A	H,H;B	d,(P)(H*1);ab:
A	l1+12(FP),G
A$2,K;ac:I	K,$3;X	ae;A(Y)(P*1),H;A(W)(P*1),W;A(P)(O*1),Y;AD$2,H;AB	ad;I	Y,W;AB	af;E	16(Q),d;A	Y,Z;AC$4,Z;V(P)(d*1),Z;E	8(Z),d;T	au;ad:I	Y,W;AB	af;E	16(Q),d;A	Y,Z;AC$5,Z;V(P)(d*1),Z;E	8(Z),d;T	aj;ae:S	G,G;T	a4;af:E-4(F),H;A(H)(P*1),H;E	16(H),Q;A(P)(Q*1),O;I	O,$4095;v	ag;S	G,G;T	a4;ag:
B	D,m+0(FP)
B	P,72a;A	F,60a;A	H,64a;A	Q,68a;A	G,K;S	G,G;A$4097,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp26(SB);A	68a,F;B	72a,H;A(H)(F*1),N;I	N,$4095;A$4095,F;CMOVLCC	F,N;J	N,N;X	ah;A	N,52a;A	64a,G;V$20,G
B	m+0(FP),D
A	l1+12(FP),K
B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);B	72a,H;A	52a,N;ah:
A	l1+12(FP),K
V	N,K;A	K,K;z$0,(H)(K*1)
B	m+0(FP),D
A	60a,F;A$4097,G;T	a4;ai:V$32,d;aj:A	d,Z;U(Z)(P*1),Z;J	Z,Z;R	ak;q	Y;I	W,Y;R	ai;T	af;ak:I	Y,W;AB	af;E-1(W),d;AD$2,H;AB	al;I	Y,d;X	am;A	Y,H;AC$4,Y;V$16,Q;V(P)(Q*1),Y;E	24(Y),Q;q	H;T	ar;al:I	Y,d;X	am;E	16(Q),H;A	Y,Q;AC$5,Y;V(P)(H*1),Y;E	40(Y),H;q	Q;T	ao;am:A	W,(P)(O*1);T	af;an:V$32,H;ao:A	H,Y;U(Y)(P*1),Y;J	Y,Y;R	ap;q	Q;I	W,Q;R	an;T	am;ap:A	Q,W;T	am;aq:V$16,Q;ar:A	Q,Y;U(Y)(P*1),Y;J	Y,Y;R	as;q	H;I	W,H;R	aq;T	am;as:A	H,W;T	am;at:V$16,d;au:A	d,Z;U(Z)(P*1),Z;J	Z,Z;R	ak;q	Y;I	W,Y;R	at;T	af;av:V$16,K;A	G,N
A	l1+12(FP),G
aw:A	K,G;U(G)(P*1),G;J	G,G;R	a7;E	1(N),G;I	Z,G;R	av
A	l1+12(FP),G
A$3,K;T	ac

TEXT ·Fn5744(SB),$96-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),N;A	N,76a;E-48(N),H;A	H,80a;A	H,80(D);E-4(N),H;A	H,84a;A$0,(F)(H*1);E-16(N),H;B$0,(F)(H*1);E	28(K),H;A(H)(F*1),K;E-32(N),H;E-4(N),P;A	P,(F)(H*1);E-28(N),H;E-16(N),P;A	P,(F)(H*1);V$-32,N;A$8805251,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn11538(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a1;I	D,$-1;R	a0;A	76a,O;T	a3;a0:B	F,D;B D,(g);M ·gcasmFwdFn5844(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),F;A	84a,H;A(H)(F*1),K;A	76a,G;V$-8,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn5852(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a1;B	32(F),P
A	l1+12(FP),Q
V$8,Q;A	76a,O;E-8(O),W;J	D,D;A$3,Y;A$2,d;u	d,Y;A	Y,(P)(Q*1);A(W)(P*1),Q;J	Q,Q;X	a3;A	W,84a;A	80a,H;A	H,O;A	Q,(P)(O*1);B	·_consts+312(SB),Q;A(Q)(P*1),K;B	F,D;S	G,G;A$8635152,N;B D,(g);A K,8a;B G,16a;A N,24a;A H,28a;M ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),G;A	84a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;X	a2;a1:
c
a2:B	G,F;A	76a,O;a3:A	O,80(F)
c

TEXT ·Fn5807(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),P;A(F)(P*1),P;J	P,P;R	a3;E	16(K),P;A(P)(F*1),P;E	20(P),Q;A(F)(Q*1),Q;A(Q)(F*1),Q;t	Q,P;A	P,P;A(F)(P*1),P;J	P,P;X	a2;E	122(P),Q;n(F)(Q*1),Q;AD$3,Q;AM	a1;AD$0,Q;AM	a0;B	·_consts+320(SB),P;A(F)(P*1),K;S	G,G;A$9067617,N;S	H,H;B D,(g);A K,8a;B G,16a;A N,24a;A H,28a;M ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a4
c
a0:E	12(P),D;A(F)(D*1),D;E	8(G),K;A$4,(F)(K*1);A	G,G;B	D,(F)(G*1)
c
a1:B	·_consts+320(SB),P;A(F)(P*1),K;S	G,G;A$9320978,N;S	H,H;B D,(g);A K,8a;B G,16a;A N,24a;A H,28a;M ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a4
c
a2:B	·_consts+320(SB),P;A(F)(P*1),K;S	G,G;A$8521345,N;S	H,H;B D,(g);A K,8a;B G,16a;A N,24a;A H,28a;M ·gcasmFwdFn11991(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	a4
c
a3:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:
c
a5:
c

TEXT ·Fn5831(SB),$56-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;E	24(K),H;A(H)(F*1),N;J	N,N;X	a1;E	123(N),P;U(P)(F*1),P;AD$0,P;AM	a1;A	H,44a;E	92(N),P;A(P)(F*1),Q;E	4(K),O;I	Q,$1;A$1,W;CMOVLLE	W,Q;AP	Q;A	Q,(F)(P*1);A(O)(F*1),P;J	P,P;X	a0;A	K,Q;A(Q)(F*1),Q;E	220(Q),O;A(O)(F*1),O;I	O,P;X	a0;V$224,Q;A(Q)(F*1),Q;I	Q,P;X	a0;V$80,N;A(N)(F*1),N;I	N,P;X	a0;A	P,K;A$3,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11207(SB);C 16a,D
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),F
A	l0+8(FP),K
A	44a,H;a0:A(F)(H*1),G;E	122(G),N;U(N)(F*1),N;AD$5,N;AB	a1;A	G,K;B D,(g);A K,8a;M ·gcasmFwdFn5829(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),G;A	44a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;B	32(D),F
A	l0+8(FP),K
a1:A	K,G;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn5828(SB)
B	m+0(FP),D
I	40(D),$0;R	a2
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;X	a3;a2:
c
a3:
c

TEXT ·Fn5835(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;E	8(K),Q;U(F)(Q*1),O;J	N,N;X	a0;E	24(N),W;A(W)(F*1),W;T	a1;a0:S	W,W;a1:J	W,W;A$0,W;u	W,O;J	O,O;X	a3;A	K,H;A(H)(F*1),H;V$4,K;A(K)(F*1),K;A(Q)(F*1),N;E	8(G),P;A	N,(F)(P*1);E	4(G),P;A	K,(F)(P*1);A	G,G;A	H,(F)(G*1);J$65280,N;X	a2;A	H,G;q(F)(G*1);a2:A	W,D
A D,r0+24(FP)
c
a3:
B	D,m+0(FP)
A	G,l1+12(FP)
E	8(G),Q;A	Q,68a;A$1,(F)(Q*1);E	16(K),Q;A(Q)(F*1),Q;E	16(Q),O;A(O)(F*1),F;V$20,Q;A	G,K;A	Q,G;A	H,P;A	N,H;A	F,N;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn9461(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;l	·_consts+176(SB),G;I(G),$0;X	a6
A	l1+12(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:S	D,D
A D,r0+24(FP)
c
a5:B	32(G),G;A	68a,F;A$0,(G)(F*1);A$-1,D
A D,r0+24(FP)
c
a6:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn5838(SB),$80-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	9(K),F;U(F)(G*1),F;J	F,F;X	a0;A	K,F;A(G)(F*1),F;q(G)(F*1);a0:E	16(K),F;A(F)(G*1),H;J	H,H;X	a4;E	4(H),N;U(N)(G*1),N;AD$6,N;AM	a2
B	D,m+0(FP)
A	F,60a;A	H,56a;E	16(H),F;A(F)(G*1),K;A	K,52a;V$28,K;s$-8,K;B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),F;E	16(D),H;A	52a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a1;A	D,48a;B	F,64a;E	20(D),K;A	56a,F;V$20,F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	48a,D;B	64a,F;A	52a,N;a1:E(D)(N*1),G;E	20(G),G;A	G,G;z$0,(F)(G*1);A	D,H;B	F,G;A	60a,F;a2:A	H,(G)(F*1);T	a4;a3:
c
a4:
c

TEXT ·Fn6022(SB),$80-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),Q;A	F,O;t	Q,F;I	F,$65536;AI	a0;M Hp24(SB);T	a9;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
B	32(D),F;E-32(O),Q;A	Q,80(D);B	·_consts+328(SB),Q;A$0,(F)(Q*1);B	·_consts+336(SB),Q;A$0,(F)(Q*1);A$9325814,K;A$8927992,N;A$1,H;A	G,P;A$12,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11939(SB);C 32a,D
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),F;B	·_consts+344(SB),H;B$0,(F)(H*1);B	·_consts+352(SB),H;A$0,(F)(H*1);A$23316272,K
A	l1+12(FP),G
A	l0+8(FP),N
B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13406(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$8573104,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37990(SB);C 16a,D;J	D,D;X	a1;S	D,D;T	a2;a1:A$10087,D;a2:J	D,D;R	a3
B	m+0(FP),G
T	a6;a3:
B	m+0(FP),H
B	64(H),N;C	D,P;j	N,P;v	a8;B	56(H),N;y$4,P;B(N)(P*1),D;B	8(N)(P*1),F;B	Ty15(SB),K;j	D,K;R	a7;B(F),G;B	H,D;k$-40;M	G;k$40
B	m+0(FP),G
I	40(G),$0;X	a5;a4:S	D,D
A D,r0+16(FP)
c
a5:J	D,D;X	a6;B	32(G),F;E	8(D),K;A$4566,(F)(K*1);E	4(D),K;A$4567,(F)(K*1);A	D,K;A$4568,(F)(K*1);a6:V$32,80(G);S	D,D
A D,r0+16(FP)
c
a7:B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn6038(SB),$56-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),G;A	96(D),F;A	G,H;t	F,G;I	G,$65536;AI	a0;M Hp24(SB);T	ab;a0:
B	D,m+0(FP)
B	32(D),G;E-32(H),F;A	F,80(D);E	28(K),F;A(F)(G*1),F;J	F,F;R	a6;B	·_consts+328(SB),F;U(F)(G*1),F;J	F,F;X	a5;B	·_consts+360(SB),F;A(G)(F*1),F;J	F,F;R	a1;B	D,G;T	a7;a1:B	·_consts+368(SB),F;U(G)(F*1),F;J	F,F;R	a2;B	·_consts+376(SB),F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn14247(SB)
B	m+0(FP),D
I	40(D),$0;R	a8;a2:B D,(g);M ·gcasmFwdFn14248(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a8;J	D,D;X	a7;B	32(G),F;l	·_consts+360(SB),F;C(F),F;B	F,40a;B	G,D;B D,(g);M ·gcasmFwdFn14249(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a8;B	64(G),H;B	40a,N;j	H,N;v	aa;B	56(G),H;y$4,N;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty4(SB),K;j	P,K;R	a9;B(F),H;A	D,K;B	G,D;k$-16;M	H;k$16
B	m+0(FP),D
I	40(D),$0;R	a8;B	32(D),G;B	·_consts+360(SB),F;A(G)(F*1),F;J	F,F;R	a3;B	D,G;T	a7;a3:B	·_consts+368(SB),F;U(G)(F*1),F;AD$0,F;AB	a4;B	D,G;T	a7;a4:B	·_consts+376(SB),F;A(G)(F*1),K;B D,(g);A K,8a;M ·gcasmFwdFn14247(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;T	a7;a5:B	D,G;T	a7;a6:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;a7:V$32,80(G)
c
a8:
c
a9:B	P,D;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:T	ab

TEXT ·Fn605(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;A	80(D),H;A	H,76a;V$-16,H;A	H,80(D);B	·_consts+48(SB),H;A(H)(F*1),K;B	·_consts+56(SB),H;A(H)(F*1),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17524(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),Q;A	76a,N;E-4(N),O;A	D,(Q)(O*1);J	D,D;R	a0;S	K,K;T	ae;a0:E-4(N),W;I	N,$4;X	a1;A	W,Y;A(Y)(Q*1),Y;T	a2;a1:S	Y,Y;a2:J	Y,Y;X	a3;V$8,Y;T	a4;a3:S	Y,Y;a4:J	Y,Y;R	a5;A$0,d;T	a6;a5:A	Y,d;A(d)(Q*1),d;a6:A	O,84a;R	a7;S	Q,Q;T	a8;a7:V$4,Y;A(Y)(Q*1),Q;a8:B	F,D;A$24145020,K
A	l0+8(FP),G
A	W,N;A	d,H;A	Q,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn17447(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	ac;J	D,D;R	a9;B	32(F),G;T	aa;a9:A	D,80a;B	F,D;B D,(g);M ·gcasmFwdFn17932(SB);C 8a,D
B	m+0(FP),D
I	40(D),$0;R	ac;A	80a,K;B D,(g);A K,8a;M ·gcasmFwdFn17522(SB)
B	m+0(FP),D
I	40(D),$0;R	ac;B D,(g);M ·gcasmFwdFn17933(SB);C 8a,D
B	m+0(FP),D
I	40(D),$0;R	ac;B	32(D),G;A	80a,F;J	F,F;B	D,F;aa:A	84a,H;A(G)(H*1),K;X	ab;A	76a,N;T	ae;ab:B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn17520(SB)
B	m+0(FP),G
I	40(G),$0;X	ad;ac:S	D,D
A D,r0+16(FP)
c
ad:B	G,F;A	76a,N;S	K,K;ae:A	N,80(F);A	K,D
A D,r0+16(FP)
c

TEXT ·Fn6057(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,56a;E-16(H),P;A	P,80(D);E	28(K),P;A(P)(F*1),P;J	P,P;R	a4;E	24(K),P;U(F)(P*1),P;I	P,$8;R	a3;E	16(K),P;A(P)(F*1),P;V$-8,P;A	P,P;A(P)(F*1),K;J	K,K;X	a3;E	148(K),P;n(F)(P*1),P;AD$0,P;AB	a5;AD$1,P;AM	a2;A	K,P;A(P)(F*1),F;J	F,F;X	a2;A	K,60a;A$9835890,G;A$17,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn6489(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;AI	a0;B	F,D;A	60a,K;T	a2;a0:A	56a,G;V$-4,G;B	F,D;A	60a,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn6501(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a6;J	D,D;R	a1;B	F,D;A	60a,K;T	a2;a1:A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;A	60a,K;a2:B D,(g);A K,8a;M ·gcasmFwdFn6591(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;B	G,D;A	56a,H;T	a5;a3:V$8,G;A$2,(F)(G*1);T	a5;a4:
A	G,l1+12(FP)
B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;B	32(G),D
A	l1+12(FP),F
V$8,F;A$2,(D)(F*1);B	G,D;A	56a,H;a5:A	H,80(D)
c
a6:
c

TEXT ·Fn606(SB),$96-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,76a;V$-16,H;A	H,80(D);B	·_consts+48(SB),H;A(H)(F*1),K;B	·_consts+56(SB),H;A(H)(F*1),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn17524(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ac;B	32(F),O;A	76a,H;E-4(H),W;A	D,(O)(W*1);J	D,D;R	a0;S	K,K;T	ae;a0:E-4(H),Y;I	H,$4;X	a1;A	Y,d;A(d)(O*1),d;T	a2;a1:S	d,d;a2:J	d,d;X	a3;V$8,d;T	a4;a3:S	d,d;a4:J	d,d;R	a5;A$0,Z;T	a6;a5:A	d,Z;A(Z)(O*1),Z;a6:A	W,84a;R	a7;S	O,O;T	a8;a7:V$4,d;A(d)(O*1),O;a8:B	F,D
A	l0+8(FP),K
A	l1+12(FP),G
A$24145020,N;A	Y,H;A	Z,P;A	O,Q;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;M ·gcasmFwdFn17467(SB);C 32a,D
B	m+0(FP),F
I	40(F),$0;R	ac;J	D,D;R	a9;B	32(F),G;T	aa;a9:A	D,80a;B	F,D;B D,(g);M ·gcasmFwdFn17932(SB);C 8a,D
B	m+0(FP),D
I	40(D),$0;R	ac;A	80a,K;B D,(g);A K,8a;M ·gcasmFwdFn17522(SB)
B	m+0(FP),D
I	40(D),$0;R	ac;B D,(g);M ·gcasmFwdFn17933(SB);C 8a,D
B	m+0(FP),D
I	40(D),$0;R	ac;B	32(D),G;A	80a,F;J	F,F;B	D,F;aa:A	84a,H;A(G)(H*1),K;X	ab;A	76a,H;T	ae;ab:B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn17520(SB)
B	m+0(FP),G
I	40(G),$0;X	ad;ac:S	D,D
A D,r0+16(FP)
c
ad:B	G,F;A	76a,H;S	K,K;ae:A	H,80(F);A	K,D
A D,r0+16(FP)
c

TEXT ·Fn6288(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,60a;E-16(H),P;A	P,80(D);E	28(K),Q;A(Q)(F*1),Q;E	24(K),O;U(O)(F*1),O;B	·_consts+384(SB),W;A(W)(F*1),W;E-12(H),Y;A	W,(F)(Y*1);A	P,W;E-4(H),Y;A	Y,(F)(W*1);E	16(K),F;I	O,$8;A$0,G;Af	F,G;A	Q,K;A$9242667,N;A	P,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11539(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;B	32(F),G;I	D,$-1;R	a0;A	60a,D;A$2,K;T	a3;a0:A	60a,D;E-4(D),K;A(K)(G*1),K;E	8(K),H;U(H)(G*1),H;I	H,$8;X	a1;A$2,K;T	a3;a1:A	K,K;A(K)(G*1),K;V$-8,K;A	K,K;A(K)(G*1),K;J	K,K;R	a2;A$2,K;T	a3;a2:V$88,K;A(G)(K*1),K;J	K,K;A$2,K;A$3,H;AQ	H,K;a3:
A	l1+12(FP),H
V$8,H;A	K,(G)(H*1);A	D,80(F)
c
a4:
c

TEXT ·Fn637(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
AE	AL,(D);A$10245172,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn16405(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ae;J	D,D;R	a0;S	D,D;T	ac;a0:
A	l3+20(FP),G
J	G,G;X	a4;A	D,56a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn16406(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	ae
A	l3+20(FP),F
I	D,F;R	a1;B	G,F;A	56a,D;T	a4;a1:B	G,D
A	l0+8(FP),K
A$10245174,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn16405(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	ae;J	D,D;R	a2;S	D,D;T	ac;a2:A	D,52a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn16406(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	ae
A	l3+20(FP),F
I	D,F;X	a3;S	D,D;T	ac;a3:B	G,F;A	52a,D;a4:A	D,48a;B	F,D;B D,(g);M ·gcasmFwdFn16555(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	ae;J	D,D;R	a5;S	D,D;T	ac;a5:B	32(G),F
A	l2+16(FP),N
I	N,$512;AU	a7;J	N,N;X	a6;A	D,60a;B	F,64a;E	72(D),K;B	G,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	60a,D
B	m+0(FP),G
B	64a,F
A	l2+16(FP),N
a6:E	4(D),H;A	N,(F)(H*1);A$1,K;T	a8;a7:S	K,K;a8:J	K,K;X	ad;E	716(D),G;A	48a,K;A	K,(F)(G*1);A	D,G;A$772,(F)(G*1)
A	l0+8(FP),G
J	G,G;R	a9;S	G,G;T	ab;a9:A	G,K;A(F)(K*1),K;J	K,K;X	aa;S	G,G;T	ab;aa:B	·_consts+64(SB),K;V	K,G;A(F)(G*1),G;ab:J	G,G;X	ac;E	756(D),K;A	G,(F)(K*1);ac:
A D,r0+24(FP)
c
ad:A	D,K;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn16556(SB)
B	m+0(FP),G
I	40(G),$0;X	af;ae:S	D,D
A D,r0+24(FP)
c
af:S	D,D
A D,r0+24(FP)
c

TEXT ·Fn6431(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	8(K),P;U(P)(F*1),P;I	P,$4;X	a2;I	P,$7;R	a3;A	K,P;A(F)(P*1),Q;E	8(Q),O;U(O)(F*1),O;AD$2,O;AB	a1;E	20(Q),O;A(O)(F*1),O;AA	O,O;v	a0;V$16,Q;A(F)(Q*1),Q;E	8(Q),O;U(O)(F*1),O;J	O,O;R	a8;a0:S	Y,Y;T	a9;a1:E	16(Q),O;A(F)(O*1),O;V$12,Q;A(Q)(F*1),Q;E(O)(Q*4),Q;A	Q,Q;A(Q)(F*1),Q;I	Q,$-1;R	a6;S	Q,Q;T	a8;a2:A	K,P;B(F)(P*1),P;AA	P,P;AV	a3;V$16,G;B	P,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a3:S	K,K;A$2,G;A$8884884,N;A	K,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;A$-1,D;a4:
A D,r0+16(FP)
c
a5:S	D,D
A D,r0+16(FP)
c
a6:E(Q)(O*1),W;E	16(W),W;A	W,W;B(W)(F*1),W;E(Q)(O*1),Y;AA	W,W;R	a7;E(Q)(O*1),W;E	24(W),W;A	W,W;A(W)(F*1),W;J	W,W;X	a9;a7:E(Q)(O*1),Q;E	12(Q),Q;A	Q,Q;A(Q)(F*1),Q;I	Q,$-1;R	a6;S	Q,Q;a8:A	Q,Y;a9:J	Y,Y;X	aa;E	8(Y),Q;U(Q)(F*1),Q;I	Q,$4;R	a3;A	Y,Q;B(Q)(F*1),Q;AA	Q,Q;AV	a3;E	16(G),H;B	Q,(F)(H*1);aa:A(F)(P*1),H;E	8(H),N;U(F)(N*1),N;AD$2,N;AM	ab;E	16(H),N;A(F)(N*1),N;V$12,H;A(H)(F*1),H;AG$1,H;E(N)(H*4),H;A	H,H;A(F)(H*1),H;I	H,$-1;R	af;S	F,F;T	ad;ab:E	20(H),N;A(N)(F*1),N;j	N,$1;v	ac;V$16,H;A(F)(H*1),H;E	24(H),N;U(N)(F*1),F;J	F,F;X	ac;E	16(H),F;T	ad;ac:S	F,F;ad:J	F,F;R	ae;S	D,D;T	a4;ae:
A	G,l1+12(FP)
A	F,K;B D,(g);A K,8a;M ·gcasmFwdFn13668(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a5;B	32(G),G
A	l1+12(FP),F
V$24,F;z	AL,(G)(F*1);S	D,D
A D,r0+16(FP)
c
af:E(H)(N*1),P;E	16(P),P;A	P,P;B(P)(F*1),P;E(H)(N*1),Q;j	P,$1;R	ag;E(H)(N*1),P;E	24(P),P;A	P,P;A(P)(F*1),P;J	P,P;X	ah;ag:E(H)(N*1),H;E	12(H),H;A	H,H;A(F)(H*1),H;I	H,$-1;R	af;S	F,F;T	ad;ah:A	Q,F;T	ad

TEXT ·Fn6464(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
E	24(G),F;l	32(D),F;A(F),G;AC$2,G;A$1,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11470(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a1;A	D,60a;B	32(F),H
A	l1+12(FP),P
E	20(P),Q;A(Q)(H*1),Q;J	Q,Q;X	a0;E	8(P),O;V$16,P;A(O)(H*1),O;A	O,52a;A(P)(H*1),P;S	G,G;T	a4;a0:S	G,G;T	a2;a1:
c
a2:
A	l0+8(FP),K
A	G,N;A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn6484(SB)
B	m+0(FP),D
I	40(D),$0;R	a1;A	60a,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a1
c
a3:A	O,W;AC$2,W;s$16,W;t	W,P;V$32,P;AP	Q;a4:E	8(P),W;A	W,W;U(H)(W*1),W;J	W,W;X	a7;I	W,$5;R	a5;A	P,W;w(H)(W*1),X0;T	a6;a5:A	P,68a;A	G,64a;A	Q,56a;B	F,D;A	P,K;B D,(g);A K,8a;M ·gcasmFwdFn13654(SB);w 16a,X0
B	m+0(FP),D
I	40(D),$0;R	a1;B	32(D),H;A	60a,D;A	64a,G
B	m+0(FP),F
A	68a,P;A	56a,Q;A	52a,O;a6:E(D)(G*4),W;A	W,W;CVTSD2SS	X0,X0;BF	X0,(H)(W*1);q	G;a7:I	Q,$1;R	a3;AC$2,G;T	a2

TEXT ·Fn6480(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	16(K),F;A(F)(G*1),H;J	H,H;X	a2;E	4(H),N;A(N)(G*1),N;AD$6,N;AM	a1;A	H,P;A(P)(G*1),Q;E-1(Q),O;A	O,(G)(P*1);I	Q,$1;R	a1
A	K,l0+8(FP)
A	F,36a;AD$7,N;AB	a0;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;A	36a,F
A	l0+8(FP),K
T	a1;a0:A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;A	36a,F
A	l0+8(FP),K
a1:A$0,(G)(F*1);a2:E	20(K),F;A(F)(G*1),K;J	K,K;X	a7;E	4(K),H;A(G)(H*1),H;AD$6,H;AM	a6;A	K,N;A(G)(N*1),P;E-1(P),Q;A	Q,(G)(N*1);I	P,$1;R	a6;A	F,36a;AD$7,H;AB	a3;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),G
B	32(G),G;A	36a,F;T	a6;a3:B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:
c
a5:B	32(G),G;A	36a,F;a6:A$0,(G)(F*1);a7:
c

TEXT ·Fn6507(SB),$72-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
A	80(D),G;A	G,52a;E-16(G),F;A	F,80(D);V$-4,G;A	N,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn6501(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a4;A	D,60a;B	32(F),H;J	D,D;X	a0;A	D,N;U(H)(N*1),N;I	N,$58;R	a0;E	1(D),N;T	a8;a0:
A	l2+16(FP),N
V$148,N;n(H)(N*1),N;J	N,N;R	a1
A	l1+12(FP),G
V$8,G;A$2,(H)(G*1);J	D,D;T	a2;a1:B	F,D
A	l3+20(FP),K
S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11567(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A	60a,K;J	K,K;A	K,D
B	m+0(FP),F
a2:X	a3;A$-1,G;T	a6;a3:A$-1,D;T	a5;a4:S	D,D
A D,r0+32(FP)
c
a5:A	52a,G;A	G,80(F)
A D,r0+32(FP)
c
a6:A	G,56a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;B	G,F;A	56a,D;T	a5;a7:A	P,N;a8:E	1(N),P;A	N,Q;l	H,Q;AF(Q),Q;U	R9B,O;I	O,$32;R	a9;A	P,N;T	a8;a9:E-14(Q),W;I	W,$-6;AU	a7;I	O,$43;R	aa;A$1,G;T	ab;aa:I	O,$45;R	ac;S	G,G;ab:A	P,O;l	H,O;AF(O),Q;T	ad;ac:A	N,P;A$1,G;ad:E-48(Q),N;I	N,$9;AU	ae;q	P;S	K,K;T	aj;ae:S	K,K;af:
A	l2+16(FP),N
V$148,N;n(H)(N*1),N;B	K,P;BC	K;J	G,G;CMOVQNE	K,P;J	N,N;R	ag
A	l1+12(FP),G
E	8(G),N;A$4,(H)(N*1);A	G,G;B	P,(H)(G*1);T	ah;ag:B	F,D
A	l3+20(FP),K
B	P,G;B D,(g);A K,8a;B G,16a;M ·gcasmFwdFn11565(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A	60a,D
B	m+0(FP),F
ah:S	G,G;T	a6;ai:q	P;B	Q,K;A	O,N;aj:AR(K)(K*1),Q;AR(Q)(Q*4),Q;A	P,O;l	H,O;AF(O),O;V$-48,O;A	N,N;Ay	N,Q;I	O,$10;AM	ai;B	Q,K;T	af

TEXT ·Fn6526(SB),$104-24
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;E	16(G),P;E	136(N),Q;A(Q)(F*1),O;A	O,60a;E	20(G),W;A(P)(F*1),P;J	O,O;X	a2
A	K,l0+8(FP)
A	H,l3+20(FP)
A	W,80a;A	P,68a;A	Q,84a;E	16(O),H;A(H)(F*1),F;A	F,76a;E(F)(P*1),K;E	1(K),K;A$1,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11470(SB);C 16a,D;A	68a,N;A	76a,F;V	N,F
B	m+0(FP),H
I	40(H),$0;R	a4;A	F,56a;A	D,64a;B	32(H),P;B	P,88a;A	84a,Q;A(Q)(P*1),G;E	16(G),Q;A(Q)(P*1),Q;J	Q,Q;X	a0;A	Q,52a;V$20,G;A	D,K;A	Q,N;B	H,D;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	64a,D;A	56a,F
B	m+0(FP),H
A	68a,N;B	88a,P;A	52a,Q;a0:J	N,N;R	a1;B	H,D
A	l0+8(FP),K
A	l3+20(FP),H
A	60a,O;B	P,F;A	56a,P;A	64a,W;T	a2;a1:E(D)(Q*1),K;B	H,D;A	80a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),D
A	l0+8(FP),K
A	l3+20(FP),H
A	60a,O;B	88a,F;A	56a,P;A	64a,W;a2:J	H,H;X	a5;J	P,P;AZ	a3;S	G,G;T	a9;a3:S	G,G;T	a8;a4:
c
a5:A	W,72a;A	W,G;A	P,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn6484(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A	60a,G;J	G,G;X	a6;A	72a,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;a6:
c
a7:A	Q,G;a8:E(G)(W*1),Q;A	Q,Q;U(F)(Q*1),Q;I	Q,$123;X	a9;E	1(G),Q;I	P,Q;R	a7;J	P,P;T	aa;a9:I	G,P;R	ad;J	P,P;aa:AV	ac;I	P,$1;X	ab;A	P,N;s$2147483646,P;A	W,G;S	Q,Q;T	b0;ab:A	W,G;S	N,N;T	ay;ac:S	G,G;T	ap;ad:E	1(G),Q;I	P,Q;AZ	ae;J	P,P;T	am;ae:S	N,N;T	ag;af:A	Y,G;A	Q,N;ag:E(G)(W*1),Q;E(Q)(N*1),Y;E	1(Y),Y;A	Y,Y;U(F)(Y*1),Y;I	Y,$125;X	ah;E	1(N),Q;A	G,Y;Av	G;E(P)(G*1),d;I	Q,d;R	af;J	P,P;T	am;ah:Av	G;E(P)(G*1),Y;I	N,Y;R	ai;J	P,P;T	am;ai:J	N,N;X	al;J	N,N;AV	ak;I	N,$1;X	aj;A	N,Y;s$2147483646,N;S	G,G;T	aw;aj:S	G,G;T	au;ak:S	G,G;T	ap;al:J	P,P;am:AV	ao;I	P,$1;X	an;A	P,N;s$2147483646,P;A	W,G;S	Q,Q;T	as;an:A	W,G;S	N,N;T	aq;ao:S	G,G;ap:s$16383,G;A	H,H;AY	G,(F)(H*1);T	a5;aq:A	W,Q;U(F)(Q*1),Q;A	N,Y;s$65280,N;AK$8,N;S	N,Q;B	·_consts+392(SB),d;E(d)(Q*2),Q;A	Q,Q;n(F)(Q*1),Q;AC$8,Y;S	Q,Y;A	G,W;A	Y,G;T	ap;ar:V$-2,P;A	Q,W;A	Y,Q;as:E	1(W),Y;A	Y,Y;U(F)(Y*1),Y;A	W,d;U(F)(d*1),d;A	Q,Z;s$65280,Q;AK$8,Q;S	d,Q;B	·_consts+392(SB),d;E(d)(Q*2),Q;A	Q,Q;n(F)(Q*1),Q;AC$8,Z;S	Q,Z;s$65280,Z;AK$8,Z;S	Z,Y;E(d)(Y*2),Y;A	Y,Y;n(F)(Y*1),Y;AC$8,Q;S	Q,Y;E	2(W),Q;I	P,$2;R	ar;AD$0,N;AM	at;A	N,P;A	G,W;A	Y,G;T	ap;at:A	N,P;A	Y,N;A	Q,W;T	aq;au:q	Q;U(F)(Q*1),Q;A	G,Y;s$65280,Y;AK$8,Y;S	Y,Q;B	·_consts+392(SB),Y;E(Y)(Q*2),Q;A	Q,Q;n(F)(Q*1),Q;AC$8,G;S	Q,G;T	ap;av:V$-2,N;A	O,G;A	60a,O;aw:E	1(Q),d;A	d,d;U(F)(d*1),d;A	G,Z;s$65280,G;AK$8,G;S	d,G;B	·_consts+392(SB),d;E(d)(G*2),G;A	G,G;n(F)(G*1),G;V$2,Q;A	Q,O;U(F)(O*1),O;AC$8,Z;S	G,Z;s$65280,Z;AK$8,Z;S	Z,O;E(d)(O*2),O;A	O,O;n(F)(O*1),O;AC$8,G;S	G,O;I	N,$2;R	av;AD$0,Y;AM	ax;A	O,G;A	60a,O;T	ap;ax:A	O,G;A	60a,O;T	au;ay:A	W,Q;U(F)(Q*1),Q;A	N,Y;s$65280,N;AK$8,N;S	N,Q;B	·_consts+392(SB),d;E(d)(Q*2),Q;A	Q,Q;n(F)(Q*1),Q;AC$8,Y;S	Q,Y;A	G,W;A	Y,G;T	ap;az:V$-2,P;b0:E	1(W),Y;A	Y,Y;U(F)(Y*1),Y;A	W,d;U(F)(d*1),d;A	Q,Z;s$65280,Q;AK$8,Q;S	Q,d;B	·_consts+392(SB),Q;E(Q)(d*2),d;A	d,d;n(F)(d*1),d;AC$8,Z;S	d,Z;s$65280,Z;AK$8,Z;S	Z,Y;E(Q)(Y*2),Q;A	Q,Q;n(F)(Q*1),Q;AC$8,d;S	d,Q;V$2,W;I	P,$2;R	az;AD$0,N;AM	b1;A	N,P;A	G,W;A	Q,G;T	ap;b1:A	N,P;A	Q,N;T	ay

TEXT ·Fn6972(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;B	·_consts+400(SB),H;V	K,H;A(H)(F*1),H;J	H,H;X	a0
B	D,m+0(FP)
A	K,l0+8(FP)
T	a1;a0:A	K,G;A(F)(G*1),G;V$148,G;AY$0,(F)(G*1);S	D,D
A D,r0+16(FP)
c
a1:E	4(H),P;n(F)(P*1),Q;E(K)(Q*4),O;E	24(O),O;A	O,O;A(O)(F*1),O;A(O)(F*1),O;V$148,O;n(F)(O*1),O;I	O,$1;R	a2;A	H,56a;A	P,60a;AN	Q,H;E(K)(H*4),H;E	24(H),H;A	H,H;A(H)(F*1),H;A(H)(F*1),K;A$9835890,G;A$17,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn6957(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a3;B	32(F),H;A	60a,P;n(P)(H*1),P
A	l0+8(FP),Q
E(Q)(P*4),P;E	24(P),P;A	P,P;A(P)(H*1),P;A(P)(H*1),P;E	148(P),O;AY$0,(H)(O*1);V$93,P;z$0,(H)(P*1);B	F,D;A	Q,K;B	H,F;A	56a,H;a2:V$12,H;A(H)(F*1),H;J	H,H;R	a1;T	a0;a3:B	F,D
A	l0+8(FP),K
S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn6968(SB)
B	m+0(FP),F
I	40(F),$0;R	a4;A$-1,D
A D,r0+16(FP)
c
a4:S	D,D
A D,r0+16(FP)
c

TEXT ·Fn7005(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
B	32(D),F;B	·_consts+408(SB),P;V	G,P;A(F)(P*1),P;I	P,$42;X	a0;A$-1,D;T	a9;a0:B	·_consts+416(SB),P;V	G,P;B(F)(P*1),F;j	F,$2;X	a1;A$-1,D;T	a9;a1:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A	H,l3+20(FP)
E	83032(G),F;A	F,64a;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn6959(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a2;A$-1,D;T	a9;a2:B	32(F),H;B	·_consts+408(SB),N
A	l1+12(FP),P
V	P,N;A(H)(N*1),N;I	N,$36;X	a3;A$-1,D;T	a9;a3:B	·_consts+424(SB),N;V	P,N;A(N)(H*1),K;B	·_consts+416(SB),N;V	P,N;A(H)(N*1),G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn6495(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;R	a4;A$-1,D;T	a9;a4:A	D,68a;A	D,K;S	G,G;A$10,N;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn37978(SB);B 24a,D
B	m+0(FP),F
I	40(F),$0;R	a7;B	32(F),G
A	l3+20(FP),H
A	H,H;B	D,(G)(H*1);B	F,D;A	68a,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a7
A	l1+12(FP),K
A	64a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn6959(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;AI	a5;A$-1,D;T	a9;a5:
A	l2+16(FP),Q
I	Q,$3;v	a6;A$-1,D;T	a9;a6:B	32(F),O;B	·_consts+432(SB),W;E(W)(Q*4),Q;A	Q,Q;A(Q)(O*1),H;B	F,D
A	l0+8(FP),K
A	l1+12(FP),G
A$1,N;S	P,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn6982(SB)
B	m+0(FP),F
I	40(F),$0;X	a8;a7:S	D,D
A D,r0+24(FP)
c
a8:S	D,D;a9:
A D,r0+24(FP)
c

TEXT ·Fn7007(SB),$80-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B l2+16(FP),N
C l3+24(FP),H
A	80(D),F;E-32(F),H;A	H,80(D);AD$0,N;AB	a0;A$-1,G;T	a2;a0:AA	N,N;X	a1
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
B	N,l2+16(FP)
A	F,48a;S	H,H;S	P,P;T	a4;a1:S	G,G;a2:A	F,80(D);A	G,D
A D,r0+32(FP)
c
a3:A	48a,F
A	l0+8(FP),K
B	H,P;A	D,H
B	m+0(FP),D
a4:A	H,56a;B	P,64a;E-4(F),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn6501(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a7;J	D,D;X	a6;B	64a,P;AD$0,P;AB	a5;A	D,52a;B	32(F),P;A	48a,H;E-4(H),Q;A(P)(Q*1),N;V$-24,H;A	H,60a
A	l0+8(FP),K
A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn6502(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A	56a,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D
A	l1+12(FP),K
A	56a,G;A	D,N;A	60a,H
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn11557(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A	52a,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;A	56a,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a7;B	D,F;B	64a,P;A	56a,D;a5:AR	1(P),H
B	l2+16(FP),N
j	N,H;R	a3;B	F,D;A	48a,F;T	a1;a6:B	F,D;A	48a,F;A$-1,G;T	a2;a7:S	D,D
A D,r0+32(FP)
c

TEXT ·Fn7262(SB),$56-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(H)(F*1),H;J	H,H;R	a6;E	16(K),H;A(H)(F*1),H;V$-16,H;A	H,H;A(H)(F*1),H;J	H,H;R	a1;B	·_consts+176(SB),H;A(H)(F*1),H;J	H,H;X	a0;V$16,H;A(H)(F*1),H;B	·_consts+440(SB),P;A(P)(F*1),F;I	F,H;X	a3;a0:S	K,K;A$8521472,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a7
c
a1:A	H,D;A(D)(F*1),D;J	D,D;X	a2;V$12,D;A(D)(F*1),D;J	D,D;R	a4;a2:E	8(G),D;A$2,(F)(D*1);a3:
c
a4:A	G,K;A	D,(F)(K*1);E	4(D),K;U(F)(K*1),K;AD$6,K;AB	a5;E	8(G),D;A$6,(F)(D*1)
c
a5:A	D,D;q(F)(D*1);E	8(G),D;A$262,(F)(D*1)
c
a6:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;X	a8;a7:
c
a8:
c

TEXT ·Fn7264(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;E-16(H),P;A	P,80(D);E	28(K),P;A(F)(P*1),P;J	P,P;R	a3;E	16(K),P;A(P)(F*1),P;V$-16,P;A	P,P;A(P)(F*1),P;J	P,P;R	a1;B	·_consts+176(SB),P;A(P)(F*1),P;J	P,P;X	a0;V$16,P;A(P)(F*1),P;B	·_consts+440(SB),Q;A(Q)(F*1),F;I	F,P;X	a4;a0:S	K,K;A$8521472,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,D;A	52a,H;T	a4;a1:A	P,P;A(P)(F*1),P;J	P,P;X	a2;E	28(P),Q;A(F)(Q*1),Q;J$33554431,Q;X	a2;V$24,P;B(F)(P*1),P;E-8(H),Q;B	P,(F)(Q*1);E-8(H),K;A$1,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn7101(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;B	F,D;A	52a,H;T	a4;a2:V$8,G;A$1,(F)(G*1);T	a4;a3:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	G,D;A	52a,H;a4:A	H,80(D)
c
a5:
c

TEXT ·Fn7413(SB),$56-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),F;I	Q,$16;R	a0;B	·_consts+456(SB),P;U(P)(F*1),P;AD$0,P;AM	a5;a0:B	·_consts+448(SB),P;A(F)(P*1),P;I	P,$2;X	a4
A	N,l2+16(FP)
A	H,l3+20(FP)
I	Q,$8;X	a1;B	·_consts+464(SB),P;U(P)(F*1),P;AD$0,P;AM	a3;a1:A	K,H;A(F)(H*1),F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13420(SB);B 16a,D
B	m+0(FP),F
I	40(F),$0;R	a6;AA	D,D;AI	a2;B	F,D;A$8398105,K;A$2,G;A$9434378,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;A$-1,D
A D,r0+32(FP)
c
a2:B	32(F),G
A	l3+20(FP),F
A	l2+16(FP),K
V	K,F;A	F,F;B	D,(G)(F*1);S	D,D
A D,r0+32(FP)
c
a3:A$8485191,K;B D,(g);A K,8a;M ·gcasmFwdFn7365(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;A$-1,D
A D,r0+32(FP)
c
a4:A$2,K;A$8875545,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn7367(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;A$-1,D
A D,r0+32(FP)
c
a5:S	K,K;A$8767830,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;X	a7;a6:S	D,D
A D,r0+32(FP)
c
a7:A$-1,D
A D,r0+32(FP)
c

TEXT ·Fn7414(SB),$56-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),F;I	Q,$16;R	a0;B	·_consts+456(SB),P;U(P)(F*1),P;AD$0,P;AM	a5;a0:B	·_consts+448(SB),P;A(F)(P*1),P;I	P,$2;X	a4
A	N,l2+16(FP)
A	H,l3+20(FP)
I	Q,$8;X	a1;B	·_consts+464(SB),P;U(P)(F*1),P;AD$0,P;AM	a3;a1:A	K,H;A(F)(H*1),F;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13420(SB);B 16a,D
B	m+0(FP),F
I	40(F),$0;R	a6;AA	D,D;AZ	a2;B	F,D;A$8643908,K;A$2,G;A$9435304,N;S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn10898(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;A$-1,D
A D,r0+32(FP)
c
a2:B	32(F),G
A	l3+20(FP),F
A	l2+16(FP),K
V	K,F;A	F,F;B	D,(G)(F*1);S	D,D
A D,r0+32(FP)
c
a3:A$8485191,K;B D,(g);A K,8a;M ·gcasmFwdFn7365(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;A$-1,D
A D,r0+32(FP)
c
a4:A$2,K;A$8875545,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn7367(SB)
B	m+0(FP),F
I	40(F),$0;R	a6;A$-1,D
A D,r0+32(FP)
c
a5:S	K,K;A$8767830,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;X	a7;a6:S	D,D
A D,r0+32(FP)
c
a7:A$-1,D
A D,r0+32(FP)
c

TEXT ·Fn7428(SB),$72-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;A	K,F;B	F,56a;A(F)(G*1),K;A	K,40a;E	20(K),H;A(H)(G*1),N;I	N,$-1;X	a0;A	H,44a;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn14042(SB);C 16a,D
B	m+0(FP),D
B	32(D),G;A	44a,F;A$-1,(G)(F*1);B	56a,F;A	40a,K;a0:A	K,H;A(H)(G*1),N;J	N,N;X	a2;E	4(N),P;U(G)(P*1),P;AD$6,P;AM	a1;A	N,P;A(P)(G*1),Q;E-1(Q),O;A	O,(G)(P*1);I	Q,$1;R	a1;B	H,48a;A	N,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;B	56a,F;A	40a,K;B	48a,H;a1:A$0,(G)(H*1);a2:E	4(K),H;A(G)(H*1),H;E	4(H),N;U(G)(N*1),N;AD$6,N;AM	a3;A	H,N;A(G)(N*1),P;E-1(P),Q;A	Q,(G)(N*1);I	P,$1;R	a3;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A	40a,K;a3:B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;X	a5;a4:S	D,D
A D,r0+16(FP)
c
a5:B	32(G),G;B	56a,F;A$0,(G)(F*1);S	D,D
A D,r0+16(FP)
c

TEXT ·Fn7486(SB),$56-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(H)(F*1),H;J	H,H;R	a2;E	16(K),H;A(H)(F*1),H;E-32(H),P;A	P,P;U(F)(P*1),P;J	P,P;X	a1;E-44(H),P;A	P,P;A(P)(F*1),P;I	P,$3;X	a1
A	G,l1+12(FP)
V$-40,H;A	H,H;A(H)(F*1),H;V$-72,H;A	H,H;A(H)(F*1),H;J	H,H;X	a0;A	H,H;A(H)(F*1),H;J	H,H;X	a0;E	12(H),D;A(D)(F*1),D;J	D,D;R	a6;T	a5;a0:S	K,K;A$9022258,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),D
A	l1+12(FP),G
V$8,G;A$2,(D)(G*1)
c
a1:E	8(G),D;A$2,(F)(D*1)
c
a2:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;X	a4;a3:
c
a4:
c
a5:E	8(G),D;A$2,(F)(D*1)
c
a6:E	4(D),K;A(K)(F*1),K;I	K,$1;X	a7;V$24,D;A(D)(F*1),D;J	D,D;R	a6;T	a5;a7:E	8(G),D;A$3,(F)(D*1)
c

TEXT ·Fn7487(SB),$24-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(H)(F*1),H;J	H,H;R	a3;E	16(K),D;A(D)(F*1),D;E-32(D),K;A	K,K;U(F)(K*1),H;J	H,H;X	a2;E-44(D),H;A	H,H;A(F)(H*1),H;I	H,$3;X	a2;A(K)(F*1),K;V$-40,D;J$65280,K;X	a1;U	BL,K;I	K,$10;R	a0;A	D,D;A(D)(F*1),D;E	17(D),K;U(K)(F*1),K;V$8,D;J	K,K;X	a1;a0:A	D,K;A(F)(K*1),K;q(F)(K*1);a1:A	D,K;B(F)(K*1),K;V$8,D;A(D)(F*1),D;E	8(G),H;A	D,(F)(H*1);A	G,D;B	K,(F)(D*1);a2:
c
a3:
B	D,m+0(FP)
B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a4
c
a4:
c

TEXT ·Fn7522(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	80(K),H;A(H)(F*1),H;E	40(H),N;U(F)(N*1),N;J	N,N;R	a0;A$1,D;T	a6;a0:V$32,H;A(H)(F*1),H;V$-72,H;A	H,H;A(H)(F*1),H;J	H,H;R	a1;A$1,D;T	a6;a1:A	H,H;A(H)(F*1),H;J	H,H;R	a2;A$1,D;T	a6;a2:
B	D,m+0(FP)
A	G,l1+12(FP)
V$8,H;A(H)(F*1),K;A	K,52a;J	K,K;R	a3;S	F,F;T	a4;a3:B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;J	D,D;A$0,G;AQ	D,G
B	m+0(FP),D
A	G,F;a4:A	F,60a;E	28(F),K;s$-8,K;B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a7;B	32(G),F;E	16(D),H;A	60a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a5;A	D,56a;B	F,64a;E	20(D),K;B	G,D;A	52a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	56a,D;B	64a,F;A	60a,N;a5:
A	l1+12(FP),G
A	G,K;A	D,(F)(K*1);E(N)(D*1),D;E	20(D),D;A	D,D;z$0,(F)(D*1);A$262,D;a6:V$8,G;A	D,(F)(G*1)
c
a7:
c

TEXT ·Fn7583(SB),$64-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
B	32(D),F;E	16(G),P;A(P)(F*1),P;J	P,P;X	a4;A	P,Q;A(Q)(F*1),Q;J	Q,Q;R	a0;E	28(P),H;A(F)(H*1),F;J	F,F;X	a4;I	G,F;X	a4;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn7529(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6
A D,r0+24(FP)
c
a0:E-1(Q),O;I	O,$1;v	a5;V$-3,Q;I	Q,$2;AU	a3;V$28,P;A(F)(P*1),P;J	P,P;X	a1;A	P,P;A(P)(F*1),F;I	F,$300;AS	R8B;U	R8B,P;I	F,$7;AS	DL;U	DL,F;J	P,F;X	a2;a1:S	H,H;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;M ·gcasmFwdFn7550(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6
A D,r0+24(FP)
c
a2:B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn7544(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6
A D,r0+24(FP)
c
a3:
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,l2+16(FP)
A$1,K;A$8650160,G;S	N,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13870(SB)
B	m+0(FP),D
I	40(D),$0;R	a6
A	l1+12(FP),G
A	l0+8(FP),K
A	l2+16(FP),N
a4:B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn7526(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a6
A D,r0+24(FP)
c
a5:B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn7555(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a7;a6:S	D,D
A D,r0+24(FP)
c
a7:
A D,r0+24(FP)
c

TEXT ·Fn7756(SB),$64-36
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
C l3+20(FP),H
C l4+24(FP),P
C l5+28(FP),Q
B	32(D),F;I	Q,$16;X	a0;I	Q,$32;R	ab;a0:
B	D,m+0(FP)
A	G,l1+12(FP)
E	16(G),H;A(F)(H*1),F;A	F,44a;E	20(G),K;A	K,52a;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	44a,G;I	D,G;X	a1;A$-1,D;T	ac;a1:
B	m+0(FP),D
A	52a,K;A$59,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37989(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	D,N;U(N)(H*1),N;I	N,$59;X	a2;S	D,D;a2:J	D,D;R	a3;A	52a,K;T	a6;a3:E	1(D),K;A	K,48a;B	F,D;A$59,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37989(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	D,N;U(N)(H*1),N;I	N,$59;X	a4;S	D,D;a4:J	D,D;X	a5;E	1(D),K;T	a6;a5:A	48a,K;a6:B	·_consts+472(SB),G;A(H)(G*1),G;J	G,G;R	a7
A	l1+12(FP),G
A	l2+16(FP),N
B	H,F
A	l3+20(FP),H
T	ab;a7:A	K,G;U(H)(G*1),G;J	G,G;R	a8
A	l1+12(FP),G
A	l2+16(FP),N
B	H,F
A	l3+20(FP),H
T	ab;a8:B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn10881(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	aa;J	D,D;X	a9;A$-1,D;T	ac;a9:B	32(G),F
A	l1+12(FP),G
A	l3+20(FP),H
A	l2+16(FP),N
T	ab;aa:S	D,D
A D,r0+32(FP)
c
ab:E(H)(N*1),K;A	K,K;E	20(G),H;J	G,G;A$0,G;u	H,G;A	G,(F)(K*1);S	D,D;ac:
A D,r0+32(FP)
c

TEXT ·Fn798(SB),$64-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),F;E-4(K),H;A	H,H;A(H)(F*1),P;J	P,P;X	a0;B	H,48a;A	P,K;B D,(g);A K,8a;M ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;B	48a,F;A(F)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn11459(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),F;B	48a,H;A$0,(F)(H*1)
A	l0+8(FP),K
a0:E-8(K),H;A	H,H;U(F)(H*1),H;I	H,$1;R	a1;E-12(K),H;A	H,H;A(F)(H*1),F;V$40,F;E-16(K),G;A	F,K;A$368,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13517(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),F
A	l0+8(FP),K
a1:E-12(K),G;A	G,G;A(F)(G*1),G;J	G,G;X	a2;E	72(G),H;A(H)(F*1),N;E-1(N),P;A	P,(F)(H*1);E	72(G),H;I	N,$1;X	a3;V$76,G;A(G)(F*1),G;J$-1008,G;R	a2;A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;R	a4
A	l0+8(FP),K
a2:B D,(g);A K,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),G
I	40(G),$0;R	a4
c
a3:A	H,K;B D,(g);A K,8a;M ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;R	a4
A	l0+8(FP),K
B D,(g);A K,8a;M ·gcasmFwdFn13600(SB)
B	m+0(FP),G
I	40(G),$0;R	a4
c
a4:
c

TEXT ·Fn8240(SB),$24-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(F)(H*1),H;J	H,H;R	a3;E	16(K),D;A(D)(F*1),D;V$-20,D;A	D,D;A(D)(F*1),D;J	D,D;X	a2;E	16(D),K;U(K)(F*1),H;J	H,H;X	a2;A(K)(F*1),K;V$8,D;J$65280,K;X	a1;U	BL,K;I	K,$10;R	a0;A	D,D;A(D)(F*1),D;E	17(D),K;U(K)(F*1),K;V$8,D;J	K,K;X	a1;a0:A	D,K;A(F)(K*1),K;q(F)(K*1);a1:A	D,K;B(F)(K*1),K;V$8,D;A(D)(F*1),D;E	8(G),H;A	D,(F)(H*1);A	G,D;B	K,(F)(D*1)
c
a2:E	8(G),D;A$1,(F)(D*1)
c
a3:
B	D,m+0(FP)
B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a4
c
a4:
c

TEXT ·Fn8381(SB),$72-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,P;t	H,F;I	F,$65536;AI	a0;M Hp24(SB);T	a8;a0:
B	D,m+0(FP)
B	32(D),F;E-32(P),H;A	H,80(D);E	28(K),H;A(H)(F*1),H;J	H,H;R	a3;E	16(K),H;A	H,P;A(P)(F*1),K;E-56(K),P;A	P,P;A(P)(F*1),F;I	F,$-1;R	a1;S	K,K;A$9057933,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;T	a4;a1:A	H,56a;A	K,60a;V$-128,K;A	K,52a;B D,(g);A K,8a;M ·gcasmFwdFn8376(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),H;A	60a,N;E-64(N),P;A	P,P;B$0,(H)(P*1);V$-104,N;A	N,N;A(N)(H*1),K;J	K,K;X	a2;E	64(K),N;A(N)(H*1),N;V$20,N;A(N)(H*1),H;J	H,H;X	a2;B	64(D),N;C	H,H;j	N,H;v	a7;B	56(D),N;y$4,H;B(N)(H*1),P;B	8(N)(H*1),F;B	Ty4(SB),H;j	P,H;R	a6;B(F),G;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a5;a2:A	56a,K;A	52a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn8382(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;T	a4;a3:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	G,F;a4:V$32,80(F)
c
a5:
c
a6:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn8404(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,P;t	H,F;I	F,$65536;AI	a0;M Hp24(SB);T	a8;a0:
B	D,m+0(FP)
B	32(D),F;E-32(P),H;A	H,80(D);E	28(K),H;A(H)(F*1),H;J	H,H;R	a3;E	16(K),H;A(H)(F*1),K;E-56(K),H;A	H,H;A(H)(F*1),F;I	F,$-1;R	a1;S	K,K;A$9057933,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;T	a4;a1:A	K,52a;V$-128,K;A	K,48a;B D,(g);A K,8a;M ·gcasmFwdFn8376(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),H;A	52a,N;E-64(N),P;A	P,P;B$0,(H)(P*1);E-104(N),P;A	P,P;A(P)(H*1),K;J	K,K;X	a2;E	64(K),P;A(P)(H*1),P;V$20,P;A(P)(H*1),P;J	P,P;X	a2;B	64(D),H;C	P,P;j	H,P;v	a7;B	56(D),H;y$4,P;B(H)(P*1),Q;B	8(H)(P*1),F;B	Ty4(SB),H;j	Q,H;R	a6;B(F),G;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),H;A	52a,N;a2:E-48(N),F;A	F,F;B(H)(F*1),G;A	48a,K;B D,(g);A K,8a;B G,16a;M ·gcasmFwdFn8405(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;T	a4;a3:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	G,F;a4:V$32,80(F)
c
a5:
c
a6:B	Q,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn8411(SB),$64-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),F;A	96(D),H;A	F,P;t	H,F;I	F,$65536;AI	a0;M Hp24(SB);T	a8;a0:
B	D,m+0(FP)
B	32(D),F;E-32(P),H;A	H,80(D);E	28(K),H;A(H)(F*1),H;J	H,H;R	a3;E	16(K),H;A(H)(F*1),K;E-56(K),H;A	H,H;A(H)(F*1),F;I	F,$-1;R	a1;S	K,K;A$9057933,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a5;T	a4;a1:A	K,52a;V$-128,K;A	K,48a;B D,(g);A K,8a;M ·gcasmFwdFn8376(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),H;A	52a,N;E-64(N),P;A	P,P;B$0,(H)(P*1);E-104(N),P;A	P,P;A(P)(H*1),K;J	K,K;X	a2;E	64(K),P;A(P)(H*1),P;V$20,P;A(P)(H*1),P;J	P,P;X	a2;B	64(D),H;C	P,P;j	H,P;v	a7;B	56(D),H;y$4,P;B(H)(P*1),Q;B	8(H)(P*1),F;B	Ty4(SB),H;j	Q,H;R	a6;B(F),G;k$-24;M	G;k$24
B	m+0(FP),D
I	40(D),$0;R	a5;B	32(D),H;A	52a,N;a2:E-16(N),G;A	G,G;A(H)(G*1),K;B D,(g);A K,8a;M ·gcasmFwdFn13316(SB)
B	m+0(FP),D
I	40(D),$0;R	a5;A	48a,K;B D,(g);A K,8a;M ·gcasmFwdFn8412(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	G,F;T	a4;a3:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a5;B	G,F;a4:V$32,80(F)
c
a5:
c
a6:B	Q,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn8445(SB),$56-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(H)(F*1),H;J	H,H;R	a5;E	16(K),H;A(H)(F*1),H;E-56(H),P;A	P,P;A(F)(P*1),P;I	P,$-1;X	a4;E-40(H),D;A	D,D;A(D)(F*1),D;E-48(H),K;J$65280,D;R	a0;A	K,D;T	a3;a0:U	AL,D;I	D,$10;R	a1;A	K,D;A(D)(F*1),D;E	17(D),K;U(F)(K*1),K;V$8,D;J	K,K;X	a3;T	a2;a1:A	K,D;a2:A	D,H;A(F)(H*1),H;q(F)(H*1);a3:A	D,K;B(F)(K*1),K;V$8,D;A(D)(F*1),D;E	8(G),H;A	D,(F)(H*1);A	G,D;B	K,(F)(D*1)
c
a4:S	K,K;A$9057933,G;A	K,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13876(SB)
B	m+0(FP),F
I	40(F),$0;R	a6
c
a5:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;X	a7;a6:
c
a7:
c

TEXT ·Fn8452(SB),$120-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,88a;E-16(H),Y;A	Y,96a;A	Y,80(D);A	G,d;INCQ(F)(d*1);E	8(G),d;E	12(G),Z;A(Z)(F*1),K;E	6(K),N;U(N)(F*1),N;A(d)(F*1),O;AD$2,N;AB	a1
A	G,l1+12(FP)
A	O,84a;A	Z,100a;B D,(g);M ·gcasmFwdFn11446(SB);C 8a,D
B	m+0(FP),G
I	40(G),$0;R	a2;A	D,92a;B	32(G),F;B	F,104a;A	100a,H;A(H)(F*1),F;A	D,K;A$156,N;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	92a,F;E	8(F),H;B	104a,P;A(H)(P*1),H;E	4(H),Q;U(Q)(P*1),Q;AD$6,Q;AB	a0
B	m+0(FP),D
A	l1+12(FP),G
A	84a,O;A	96a,Y;B	P,F;A	92a,K;T	a1;a0:A	H,Y;q(P)(Y*1)
B	m+0(FP),D
A	l1+12(FP),G
A	84a,O;A	96a,Y;B	P,F;A	92a,K;a1:E	24(G),d;A(d)(F*1),d;E	20(G),Z;A(Z)(F*1),N;A	d,G;A	Y,H;S	P,P;A	P,Q;A	P,W;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;A Q,28a;A O,32a;A W,36a;M ·gcasmFwdFn12023(SB)
B	m+0(FP),D
I	40(D),$0;R	a2;A	96a,K;B D,(g);A K,8a;M ·gcasmFwdFn13668(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a2;A	D,80a;B	G,D;A	96a,K;B D,(g);A K,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;X	a3;a2:S	D,D
A D,r0+16(FP)
c
a3:A	88a,F;A	F,80(G);A	80a,G;J	G,G;A$2,D;A$0,G;u	G,D
A D,r0+16(FP)
c

TEXT ·Fn8547(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	24(K),H;A(H)(F*1),H;J	H,H;R	a1;E	16(K),H;E	24(G),N;A(F)(N*1),N;B(H)(F*1),H;J	N,N;X	a0;Az	X0,X0;CVTSQ2SD	H,X0;T	a2;a0:E	16(G),N;B(F)(N*1),N;j	N,H;A$-1,H;A$1,N;Ah	N,H;T	a6;a1:E	20(H),K;S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13787(SB);w 16a,X0
B	m+0(FP),D
I	40(D),$0;R	a3;B	32(D),F
A	l1+12(FP),H
E	24(H),N;A(N)(F*1),N;J	N,N;R	a2;E	16(H),G;B(G)(F*1),G;Az	X1,X1;CVTSQ2SD	G,X1;T	a5;a2:w	X0,40a;E	20(N),K;S	G,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13787(SB);w 16a,X0
B	m+0(FP),F
I	40(F),$0;X	a4;a3:S	D,D
A D,r0+16(FP)
c
a4:B	32(F),F
A	l1+12(FP),H
Al	X0,X1;w	40a,X0;a5:Am	X0,X1;A$1,G;A$-1,K;Ag	K,G;Am	X1,X0;A$0,K;u	G,K;CMOVLPS	G,K;A	H,G;A	K,H
A	l0+8(FP),K
a6:As	H;J	H,H;R	a7;V$12,K;A(F)(K*1),K;V$12,G;A(F)(G*1),G;I	G,K;Au	CL;SETHI	DL;U	DL,F;U	CL,H;t	F,H;a7:A	H,D
A D,r0+16(FP)
c

TEXT ·Fn8781(SB),$88-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	80(D),H;A	H,52a;E-4096(H),N;A	N,80(D);E	28(K),P;A(F)(P*1),P;J	P,P;R	a6
A	G,l1+12(FP)
A	N,68a;B	·_consts+480(SB),P;A(F)(P*1),K;I	H,$4096;R	a0;B D,(g);A K,8a;M ·gcasmFwdFn37993(SB);C 16a,D
B	m+0(FP),G
B	32(G),F;J	D,D;R	a2;B	·_consts+280(SB),H;A$48,(F)(H*1);B	G,D;S	G,G;T	a3;a0:A	K,56a;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;E	1(D),G;I	G,$4096;v	a1
B	m+0(FP),D
B	32(D),F;B	·_consts+280(SB),G;A$68,(F)(G*1);S	G,G;T	a3;a1:
B	m+0(FP),D
A	68a,K;A	56a,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn37991(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;B	F,G;B	H,F;a2:A	D,G
B	m+0(FP),D
a3:J	G,G;R	a4
A	l1+12(FP),G
V$8,G;A$2,(F)(G*1);T	a7;a4:A	68a,K;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,64a;E	28(D),K;s$-8,K
B	m+0(FP),D
B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a8;B	32(G),F;E	16(D),H;A	64a,N;A	N,(F)(H*1);E	8(D),H;B$0,(F)(H*1);A	D,H;B$94489280513,P;B	P,(F)(H*1);J	N,N;X	a5;A	D,60a;B	F,72a;E	20(D),K;B	G,D;A	68a,G;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	60a,D
B	m+0(FP),G
B	72a,F;A	64a,N;a5:
A	l1+12(FP),K
E	8(K),H;A$262,(F)(H*1);A	K,K;A	D,(F)(K*1);E(D)(N*1),D;E	20(D),D;A	D,D;z$0,(F)(D*1);B	G,D;T	a7;a6:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;R	a8;B	G,D;a7:A	52a,G;A	G,80(D)
c
a8:
c

TEXT ·Fn8805(SB),$72-12
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	a9;a0:B	32(D),H;E-32(P),N;A	N,80(D);E	20(K),N;A(N)(H*1),K;B	·_consts+488(SB),N;A(H)(N*1),P;I	P,K;R	a1;A$0,(H)(N*1);a1:
B	D,m+0(FP)
A	K,48a;E	16(K),N;A	N,52a;U(N)(H*1),P;J	P,P;X	a2;V$8,K;B D,(g);A K,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;B	32(D),H;A	52a,N;A$0,(H)(N*1);A	48a,K;a2:U(H)(N*1),P;J	P,P;X	a3;V$8,K;B D,(g);A K,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;B	32(D),H;A	52a,N;A$0,(H)(N*1);A	48a,K;a3:A	K,N;A(N)(H*1),P;J	P,P;X	a5;B	N,56a;E	4(P),Q;A(Q)(H*1),H;J	H,H;X	a4;B	64(D),Q;C	H,H;j	Q,H;v	a8;B	56(D),Q;y$4,H;B(Q)(H*1),O;B	8(Q)(H*1),F;B	Ty4(SB),H;j	O,H;R	a7;A	P,44a;B(F),G;A	P,K;k$-16;M	G;k$16
B	m+0(FP),D
I	40(D),$0;R	a6;A	44a,P;a4:A	P,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a6;B	32(D),G;B	56a,F;A$0,(G)(F*1);A	48a,K;a5:B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),G
I	40(G),$0;R	a6;V$32,80(G)
c
a6:
c
a7:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn9028(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;A	K,H;A(H)(F*1),K;E	44(G),H;A(H)(F*1),G;A	G,60a;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11106(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),F
A	l1+12(FP),H
E	48(H),N;A(N)(F*1),P;J	P,P;X	a3;A	P,64a;A$0,(F)(N*1);E	164(P),N;A	N,68a;A(N)(F*1),K;A	H,G;ROLQ$61,G;B D,(g);A K,8a;B G,16a;M ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),F;A	68a,H;A(H)(F*1),K;E	24(K),N;A(F)(N*1),N;J	N,N;X	a0
A	l1+12(FP),H
T	a3;a0:B D,(g);A K,8a;M ·gcasmFwdFn13313(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;A	64a,F;V$80,F;U(G)(F*1),F;A	68a,H;A(H)(G*1),K;AD$0,F;AB	a1;B D,(g);A K,8a;M ·gcasmFwdFn38023(SB)
B	m+0(FP),D
B	32(D),G;T	a2;a1:B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	32(D),G;a2:A	68a,H;A$0,(G)(H*1)
A	l1+12(FP),H
B	G,F;a3:E	40(H),N;B$-4294967296,P;B	P,(F)(N*1);V$32,H;z$0,(F)(H*1)
A	l0+8(FP),H
V$4,H;A(H)(F*1),K;A	60a,F;C	F,G;B D,(g);A K,8a;B G,16a;M ·gcasmFwdFn13312(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;X	a5;a4:
c
a5:
c

TEXT ·Fn9046(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(F)(H*1),H;I	H,$1;R	a2;E	16(K),H;A(H)(F*1),H;E-24(H),P;A	P,P;U(F)(P*1),P;J	P,P;R	a0;B	·_consts+496(SB),H;A(H)(F*1),K;A$8667581,G;S	N,N;B D,(g);A K,8a;A G,12a;B N,16a;M ·gcasmFwdFn11970(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a3
c
a0:
A	K,l0+8(FP)
A	H,68a;E-40(H),K;A	K,64a;B D,(g);A K,8a;M ·gcasmFwdFn13803(SB)
B	m+0(FP),G
I	40(G),$0;R	a3;B	32(G),D
A	l0+8(FP),G
E	48(G),F;A(F)(D*1),F;E	52(G),K;A(K)(D*1),K;V$56,G;A(G)(D*1),G;A	68a,H;E-32(H),N;A	N,N;A	G,(D)(N*1);V$-36,H;A	H,H;A	K,(D)(H*1);A	64a,K;A	K,K;A	F,(D)(K*1);J$65280,G;X	a1;A	F,G;q(D)(G*1);a1:
c
a2:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a3;A$1,K;S	G,G;A	G,N;A	G,H;A	G,P;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;X	a4;a3:
c
a4:
c

TEXT ·Fn9054(SB),$88-20
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	24(K),F;A	F,68a;A(F)(G*1),F;E	16(K),H;A(H)(G*1),G;Av	G;AK$30,G;s$1,G;t	G,F;AC$4,F;E	104(F),K;B D,(g);A K,8a;M ·gcasmFwdFn11462(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a3;A	D,48a;B	32(G),F;E	48(D),H;B$0,(F)(H*1);E	40(D),H;A	H,64a;B$0,(F)(H*1);E	32(D),H;A	H,60a;B$0,(F)(H*1);E	24(D),H;A	H,56a;B$0,(F)(H*1);E	16(D),H;B$0,(F)(H*1);E	8(D),H;A	H,52a;B$0,(F)(H*1);A	D,H;B	H,72a;B$0,(F)(H*1);E	56(D),K;A	K,44a;B	G,D
A	l0+8(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13598(SB)
B	m+0(FP),F
I	40(F),$0;R	a3;B	32(F),G;A	48a,F;E	80(F),K;A$0,(G)(K*1);A	68a,K;A(K)(G*1),K;J	K,K;X	a4
A	l0+8(FP),H
E	19(H),N;U(N)(G*1),N;AD$1,N;AB	a0;E	216(H),N;A(N)(G*1),N;J	N,N;R	a1;a0:E	32(H),N;T	a2;a1:B	·_consts+504(SB),P;A(P)(G*1),P;V	N,P;A	P,P;A(P)(G*1),N;a2:A	N,N;A(N)(G*1),N;A	K,P;AC$4,K;A	H,H;U(H)(G*1),H;E	88(F),Q;V	N,K;I	H,$1;R	ab;A	P,H;s$3,P;J	P,P;R	a9;T	a5;a3:S	D,D
A D,r0+16(FP)
c
a4:A	60a,K;B$0,(G)(K*1);A	52a,K;A$0,(G)(K*1);B	72a,K;B$0,(G)(K*1);A	64a,K;A$0,(G)(K*1);V$44,F;A$4294967295,K;B	K,(G)(F*1);A	56a,F;A$1,(G)(F*1);A	44a,D
A D,r0+16(FP)
c
a5:AP	H;s$268435455,H;I	H,$3;AB	a7;T	a4;a6:V$64,Q;A	H,N;a7:E	8(N),H;B(H)(G*1),H;E	8(Q),P;B	H,(G)(P*1);A	N,H;B(H)(G*1),H;A	Q,P;B	H,(G)(P*1);E	24(N),H;A	H,H;B(H)(G*1),H;E	24(Q),P;A	P,P;B	H,(G)(P*1);E	16(N),H;A	H,H;B(H)(G*1),H;E	16(Q),P;A	P,P;B	H,(G)(P*1);E	40(N),H;A	H,H;B(H)(G*1),H;E	40(Q),P;A	P,P;B	H,(G)(P*1);E	32(N),H;A	H,H;B(H)(G*1),H;E	32(Q),P;A	P,P;B	H,(G)(P*1);E	48(N),H;A	H,H;B(H)(G*1),H;E	48(Q),P;A	P,P;B	H,(G)(P*1);E	56(N),H;A	H,H;B(H)(G*1),H;E	56(Q),P;A	P,P;B	H,(G)(P*1);E	64(N),H;I	H,K;R	a6;T	a4;a8:AP	P;a9:E	8(N),O;B(O)(G*1),O;E	8(Q),W;B	O,(G)(W*1);A	N,O;B(O)(G*1),O;A	Q,W;B	O,(G)(W*1);V$16,Q;V$16,N;I	P,$1;R	a8;T	a5;aa:V$16,Q;A	H,N;ab:E	4(N),H;A	H,H;A(H)(G*1),H;A	N,P;A(P)(G*1),P;E	8(N),O;A	O,O;A(O)(G*1),O;E	8(Q),W;A	W,W;A	O,(G)(W*1);E	4(Q),W;A	W,W;A	H,(G)(W*1);A	Q,H;A	P,(G)(H*1);J$65280,O;X	ac;A	P,H;q(G)(H*1);ac:E	12(N),H;A	H,H;A(H)(G*1),H;E	12(Q),P;A	P,P;A	H,(G)(P*1);E	16(N),H;I	H,K;R	aa;T	a4

TEXT ·Fn9184(SB),$80-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),Q;A(F)(Q*1),Q;I	Q,$1;R	a2;E	56(K),Q;U(F)(Q*1),Q;E	48(K),O;I	Q,$9;X	a0;A$9,G;A$1,F;A$14,K;T	a3;a0:
A	G,l1+12(FP)
A	O,H;B	H,64a;A(H)(F*1),K;B	·_consts+512(SB),H;A(H)(F*1),N;A$8546585,G;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn13504(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	a4;J	D,D;X	a1;B	32(F),G;B	·_consts+520(SB),H;A$1,(G)(H*1);B	64a,H;A(H)(G*1),K;B	F,D;B D,(g);A K,8a;M ·Fn13501(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),D;B	·_consts+520(SB),G;A$0,(D)(G*1)
A	l1+12(FP),G
E	8(G),F;A$4,(D)(F*1);B	·_consts+528(SB),F;l	D,F;C(F),F;A	G,G;B	F,(D)(G*1);a1:
c
a2:A$1,K;A	K,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11502(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;A$1,G;S	F,F;S	K,K;S	O,O;a3:S	N,N;A	K,H;A	O,P;A	G,K;A	F,G;B D,(g);A K,8a;A G,12a;A N,16a;A H,20a;A P,24a;M ·gcasmFwdFn11503(SB)
B	m+0(FP),F
I	40(F),$0;R	a4
c
a4:
c

TEXT ·Fn9639(SB),$48-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	28(K),H;A(F)(H*1),H;J	H,H;R	a7
A	G,l1+12(FP)
E	16(K),H;A(H)(F*1),H;V$-4,H;A	H,H;A(H)(F*1),H;V$12,H;A(H)(F*1),H;E-1(H),N;I	N,$1;AZ	a1;I	H,$1;R	a0;A$8749116,K;T	a4;a0:I	H,$2;R	a5;A$8879729,K;T	a4;a1:I	H,$3;R	a2;A$9389509,K;T	a4;a2:I	H,$4;R	a3;A$9374426,K;T	a4;a3:I	H,$5;R	a5;A$8395819,K;a4:B	·_consts+536(SB),H;A(H)(F*1),F;A	K,G;A	F,K;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn11959(SB);C 16a,D
B	m+0(FP),F
I	40(F),$0;R	a8;B	32(F),F;A	D,G;q(F)(G*1)
A	l1+12(FP),G
A	G,K;A	D,(F)(K*1);A$776,D;T	a6;a5:A$1,D;a6:V$8,G;A	D,(F)(G*1)
c
a7:B D,(g);M ·gcasmFwdFn11501(SB)
B	m+0(FP),G
I	40(G),$0;X	a9;a8:
c
a9:
c

TEXT ·Fn9664(SB),$56-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	ab;a0:B	32(D),H;E-32(P),N;A	N,80(D);E	16(K),N;A(N)(H*1),N;E	292(N),P;l	P,H;C(H),H;B	64(D),P;j	P,H;v	aa;B	56(D),P;y$4,H;B(H)(P*1),Q;B	8(H)(P*1),F;B	Ty3(SB),H;j	Q,H;R	a9
B	D,m+0(FP)
A	K,l0+8(FP)
B(F),G;A	N,K;k$-16;M	G;k$16
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),H
A	l0+8(FP),N
E-4(N),P;A	P,P;E-8(N),Q;A	Q,Q;A(Q)(H*1),Q;V$8,Q;l	H,Q;C(Q),Q;B	64(G),O;A(P)(H*1),K;j	O,Q;v	a8;B	56(G),H;y$4,Q;B(Q)(H*1),P;B	8(Q)(H*1),F;B	Ty3(SB),H;j	P,H;R	a7;A	D,44a;B(F),H;B	G,D;k$-16;M	H;k$16
B	m+0(FP),G
I	40(G),$0;R	a4;B	32(G),F;J	D,D;R	a3;A	44a,K;A	K,H;A(H)(F*1),N;E-1(N),P;A	P,(F)(H*1);I	N,$1;X	a1;E	4(K),H;A(H)(F*1),F;J$-1008,F;R	a2;B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn13207(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	D,G;T	a2;a1:B	G,D;B D,(g);A K,8a;M ·gcasmFwdFn13596(SB)
B	m+0(FP),D
I	40(D),$0;R	a4;B	D,G;a2:B	G,D;B D,(g);M ·gcasmFwdFn11491(SB)
B	m+0(FP),G
I	40(G),$0;R	a4;S	D,D;T	a6;a3:A	44a,K;E-4(K),H;A	H,H;A	D,(F)(H*1);B	G,D
A	l0+8(FP),G
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn13604(SB)
B	m+0(FP),F
I	40(F),$0;X	a5;a4:S	D,D
A D,r0+16(FP)
c
a5:B	F,G;A	44a,D;a6:V$32,80(G)
A D,r0+16(FP)
c
a7:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a8:M	Tbnd(SB);a9:B	Q,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);aa:M	Tbnd(SB);ab:AO	D,D;T	ab

TEXT ·Fn9741(SB),$80-28
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
C l2+16(FP),N
A	80(D),H;A	96(D),P;A	H,Q;t	P,H;I	H,$65536;AI	a0;M Hp24(SB);T	aa;a0:B	32(D),H;E-32(Q),P;A	P,80(D);A	G,P;A(P)(H*1),Q;J	Q,Q;R	a1;A	K,G;A$0,(H)(G*1);S	G,G;T	a5;a1:E	4(G),O;A(O)(H*1),G;I	G,Q;R	a2;A	K,G;A$9176619,(H)(G*1);A$9176619,G;T	a5;a2:A	N,O;l	O,H;C(H),H;B	64(D),O;t	Q,G;j	O,H;v	a9;B	56(D),Q;y$4,H;B(Q)(H*1),O;B	8(Q)(H*1),F;B	Ty2(SB),H;j	O,H;R	a8
B	D,m+0(FP)
A	K,l0+8(FP)
B	P,56a;A	G,52a;B(F),H;A	N,K;k$-24;M	H;k$24
B	m+0(FP),H
I	40(H),$0;R	a7;J	D,D;R	a3;S	D,D;T	a6;a3:B	32(H),F;A	52a,N;J	N,N;X	a4;A	D,48a;B	F,64a;B	56a,P;A(P)(F*1),G;A	D,K;B	H,D;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	48a,D;B	64a,F
B	m+0(FP),H
A	52a,N;a4:
A	l0+8(FP),G
A	G,K;A	D,(F)(K*1);E(D)(N*1),K;B	H,D;B	F,H;A	K,N;A	G,K;A	N,G;a5:E	4(K),F;A	G,(H)(F*1);B	D,H;A$1,D;a6:V$32,80(H)
A D,r0+24(FP)
c
a7:S	D,D
A D,r0+24(FP)
c
a8:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:AO	D,D;T	aa

TEXT ·Fn9896(SB),$40-20
L
B m+0(FP),D
C l0+8(FP),K
A	80(D),H;A	96(D),N;A	H,P;t	N,H;I	H,$65536;AI	a0;M Hp24(SB);T	ae;a0:
B	D,m+0(FP)
B	32(D),H;E-32(P),N;A	N,80(D);A	K,N;A(N)(H*1),N;V$24,N;U(N)(H*1),P;B	·_consts+544(SB),Q;E(Q)(P*4),Q;A	Q,Q;A(Q)(H*1),Q;J	Q,Q;X	a1
A	K,l0+8(FP)
A	N,28a;T	ab;a1:B	·_consts+552(SB),N;A(N)(H*1),N;A	N,Q;A(H)(Q*1),Q;I	Q,P;v	a2;V$4,N;A	P,G;AK$3,P;V(H)(N*1),P;A	P,N;U(H)(N*1),N;A	G,P;s$7,P;A	G,F;B	P,G;A$1,Q;AC	G,Q;s	N,Q;T	a3;a2:A	P,F;S	Q,Q;a3:J	Q,Q;R	a4;A$2,G;T	a6;a4:B	·_consts+560(SB),N;E(N)(F*4),N;A	N,N;A(H)(N*1),H;J	H,H;R	a5;A$2,G;T	a6;a5:B	64(D),N;C	H,H;j	N,H;v	a9;B	56(D),N;y$4,H;B(H)(N*1),P;B	8(H)(N*1),F;B	Ty3(SB),H;j	P,H;R	a8;B(F),G;M	G
B	m+0(FP),G
I	40(G),$0;R	a7;A	D,F;B	G,D;A	F,G;a6:V$32,80(D);A	G,D
A D,r0+16(FP)
c
a7:S	D,D
A D,r0+16(FP)
c
a8:B	P,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);a9:M	Tbnd(SB);aa:
A	l0+8(FP),K
A	N,Q;A	28a,N;ab:A	Q,P;l	P,H;C(H),H;B	64(D),P;j	P,H;v	ad;B	56(D),P;y$4,H;B(H)(P*1),O;B	8(H)(P*1),F;B	Ty3(SB),H;j	O,H;R	ac;A	Q,24a;B(F),G;M	G
B	m+0(FP),D
I	40(D),$0;R	a7;B	32(D),H;A	24a,N;V$4,N;A(N)(H*1),N;J	N,N;R	aa;A	28a,N;U(N)(H*1),P
A	l0+8(FP),K
T	a1;ac:B	O,D;B	H,K;B	Ty1(SB),G;M	Tsig(SB);ad:M	Tbnd(SB);ae:T	ae

TEXT ·Fn991(SB),$48-12
L
B m+0(FP),D
C l0+8(FP),K
B	32(D),G;E	20(K),F;A$0,(G)(F*1);E	12(K),F;B$0,(G)(F*1);A$24,K;B D,(g);A K,8a;M ·gcasmFwdFn11413(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a0;B	32(G),F;E	20(D),H;z$0,(F)(H*1);A	D,H;B$1,(F)(H*1);E	12(D),H;B$1,(F)(H*1);B	·_consts+72(SB),H;A	D,(F)(H*1);E	8(D),H;E	20(D),N;A	N,(F)(H*1);B	G,D;A$24,K;B D,(g);A K,8a;M ·gcasmFwdFn11413(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;R	a0;B	32(G),F;A	D,H;B$1,(F)(H*1);E	12(D),H;B$1,(F)(H*1);B	·_consts+80(SB),H;A	D,(F)(H*1);E	20(D),H;z$1,(F)(H*1);E	8(D),H;E	20(D),N;A	N,(F)(H*1);B	G,D;A$24,K;B D,(g);A K,8a;M ·gcasmFwdFn11413(SB);C 16a,D
B	m+0(FP),G
I	40(G),$0;X	a1;a0:
c
a1:B	32(G),G;A	D,F;B$1,(G)(F*1);E	12(D),F;B$1,(G)(F*1);B	·_consts+88(SB),F;A	D,(G)(F*1);E	20(D),F;z$2,(G)(F*1);E	8(D),F;V$20,D;A	D,(G)(F*1)
c

TEXT ·Fn9945(SB),$56-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
B	32(D),F;E	4(K),H;A	H,44a;A(H)(F*1),N;J	N,N;X	a0;A	K,P;A(P)(F*1),P;J	P,P;X	a0;E-1(N),Q;E	1(P),O;I	O,Q;v	a2;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
E	8(K),H;A	H,40a;A(F)(H*1),K;E	1025(N),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),F;A	40a,H;A	D,(F)(H*1);A	44a,H;V$1025,(F)(H*1)
A	l0+8(FP),H
A	H,N;A(N)(F*1),N;J	N,N;X	a1
A	l1+12(FP),G
A	H,K;A	N,P;T	a3;a1:A	D,G;z$0,(F)(G*1)
A	l1+12(FP),G
A	H,K;S	P,P;T	a3;a2:E	8(K),H;A(F)(H*1),D;a3:V	P,D;A	D,D;z	CL,(F)(D*1);E	8(K),D;A(F)(D*1),D;A	K,G;V(F)(G*1),D;q	D;A	D,D;z$0,(F)(D*1);q(F)(G*1)
c

TEXT ·Fn9990(SB),$112-16
L
B m+0(FP),D
C l0+8(FP),K
C l1+12(FP),G
A	80(D),N;A	96(D),F;A	N,H;t	F,H;I	H,$65536;AI	a0;M Hp24(SB);T	an;a0:
B	D,m+0(FP)
A	K,l0+8(FP)
A	G,l1+12(FP)
A	N,68a;B	32(D),F;E-16(N),H;A	H,80(D);E	4(G),H;A	H,84a;A(H)(F*1),P;J	P,P;X	a1;A	G,Q;A(Q)(F*1),Q;J	Q,Q;X	a1;E-1(P),O;E	1(Q),W;I	W,O;v	a3;a1:E	8(G),H;A	H,80a;A(F)(H*1),K;E	1025(P),G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	80a,N;A	D,(H)(N*1);A	84a,N;V$1025,(H)(N*1)
A	l1+12(FP),P
A	P,Q;A(Q)(H*1),Q;J	Q,Q;X	a2;A	P,G
A	l0+8(FP),K
A	68a,N;B	H,F;A	D,P
B	m+0(FP),D
T	a4;a2:A	D,O;z$0,(H)(O*1);A	P,G
A	l0+8(FP),K
A	68a,N;B	H,F;A	D,P;S	Q,Q
B	m+0(FP),D
T	a4;a3:E	8(G),P;A(F)(P*1),P;a4:E(P)(Q*1),H;A	H,H;z$32,(F)(H*1);E	8(G),H;A	H,80a;A(F)(H*1),H;A	G,P;B	P,88a;V(F)(P*1),H;q	H;A	H,H;z$0,(F)(H*1);q(F)(P*1);A	K,H;A(F)(H*1),H;E	4(K),P;A(F)(P*1),G;V$-4,N;A	N,76a;A	H,K;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn9972(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	al;A	D,72a;B	32(F),H;A	68a,P;E-4(P),Q;A	84a,O;A(O)(H*1),W;A(Q)(H*1),N;A	N,64a;J	W,W;X	a5;B	88a,Q;A(Q)(H*1),Y;J	Y,Y;X	a5;E-1(W),d;E(Y)(N*1),Z;I	d,Z;AB	a7;a5:A	80a,P;A(H)(P*1),K;E(W)(N*1),G;E	1024(G),G;B	F,D;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	80a,N;A	D,(H)(N*1);A	84a,P;A(P)(H*1),Q;A	64a,O;E(Q)(O*1),Q;E	1024(Q),Q;A	Q,(H)(P*1);B	88a,Q;A(Q)(H*1),W;J	W,W;X	a6;A	O,N;A	68a,P;A	84a,O;A	W,Y;A	D,d;A	72a,D;A	80a,W;T	a8;a6:A	D,W;z$0,(H)(W*1);A	O,N;A	68a,P;A	84a,O;A	80a,W;S	Y,Y;A	D,d;A	72a,D;T	a8;a7:A	80a,W;A(H)(W*1),d;a8:J	N,N;X	a9;B	H,96a;E(d)(Y*1),K;A	D,G;B	F,D;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	72a,D
B	m+0(FP),F
B	96a,H;A	64a,N;B	88a,Q;A	80a,W;a9:A(H)(W*1),G;V(H)(Q*1),G;V	N,G;A	G,G;z$0,(H)(G*1);V	N,(H)(Q*1);A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	al;B	32(D),F;A	84a,H;A(H)(F*1),G;J	G,G;X	aa;B	88a,P;A(P)(F*1),Q;J	Q,Q;X	aa;E-1(G),O;E	2(Q),W;I	W,O;v	ab;aa:A	80a,H;A(F)(H*1),K;V$1026,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	80a,N;A	D,(H)(N*1);A	84a,P;V$1026,(H)(P*1);B	88a,Q;A(Q)(H*1),O;J	O,O;R	ac;A	D,O;z$0,(H)(O*1);S	O,O;T	ac;ab:A	80a,O;A(F)(O*1),W;B	F,H;A	W,D;A	Q,O
B	m+0(FP),F
ac:B	H,96a;E(D)(O*1),K;B	F,D;A$9597001,G;A$2,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB);A	80a,F;B	96a,H;A(H)(F*1),P;B	88a,Q;V(H)(Q*1),P;V$2,P;A	P,P;z$0,(H)(P*1);V$2,(H)(Q*1)
A	l0+8(FP),P
E	8(P),O;A(O)(H*1),O;J	O,O;X	ah;E	8(O),F;A(F)(H*1),K;A	O,F;A(H)(F*1),G
B	m+0(FP),D
A	76a,N;B D,(g);A K,8a;A G,12a;A N,16a;M ·gcasmFwdFn9972(SB);C 24a,D
B	m+0(FP),F
I	40(F),$0;R	al;A	D,56a;A	D,K;B	F,D;B D,(g);A K,8a;M ·gcasmFwdFn37997(SB);C 16a,D;A	D,60a
B	m+0(FP),G
B	32(G),F;A	84a,H;A(H)(F*1),N;J	N,N;X	ad;B	88a,P;A(P)(F*1),Q;J	Q,Q;X	ad;E-1(N),O;E(Q)(D*1),W;I	O,W;AB	ae;ad:A	80a,H;A(F)(H*1),K;E(N)(D*1),F;E	1024(F),F;B	G,D;A	F,G;B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	80a,N;A	D,(H)(N*1);A	84a,P;A(P)(H*1),Q;A	60a,O;E(Q)(O*1),Q;E	1024(Q),Q;A	Q,(H)(P*1);B	88a,Q;A(Q)(H*1),W;J	W,W;R	af;A	D,W;z$0,(H)(W*1);S	W,W;T	af;ae:A	80a,O;A(F)(O*1),W;A	O,N;A	H,P;A	D,O;B	F,H;A	W,D;B	G,F;A	Q,W;B	88a,Q;af:J	O,O;X	ag;B	H,96a;E(D)(W*1),K;B	F,D;A	56a,G;A	O,N;B D,(g);A K,8a;A G,12a;A N,16a;M Hp5(SB)
B	m+0(FP),F
B	96a,H;A	80a,N;B	88a,Q;A	60a,O;ag:A(H)(N*1),G;V(H)(Q*1),G;V	O,G;A	G,G;z$0,(H)(G*1);V	O,(H)(Q*1);B	F,D;A	56a,K;B D,(g);A K,8a;M ·gcasmFwdFn11415(SB)
B	m+0(FP),D
I	40(D),$0;R	al;B	32(D),H;A	80a,F
A	l0+8(FP),P
B	88a,Q;ah:A	84a,N;A(H)(N*1),G;J	G,G;X	ai;A(H)(Q*1),O;J	O,O;X	ai;E-1(G),W;E	1(O),Y;I	Y,W;v	aj;ai:A(H)(F*1),K;V$1025,G
B	m+0(FP),D
B D,(g);A K,8a;A G,12a;M ·gcasmFwdFn38025(SB);C 16a,D
B	m+0(FP),F
B	32(F),H;A	80a,N;A	D,(H)(N*1);A	84a,P;V$1025,(H)(P*1);B	88a,P;A(P)(H*1),Q;J	Q,Q;R	ak;A	D,Q;z$0,(H)(Q*1);S	Q,Q;T	ak;aj:A(H)(F*1),D;A	F,N;B	Q,P;A	O,Q
B	m+0(FP),F
ak:V	D,Q;A	Q,Q;z$34,(H)(Q*1);A(H)(N*1),N;V(H)(P*1),N;q	N;A	N,N;z$0,(H)(N*1);q(H)(P*1)
A	l0+8(FP),N
V$12,N;A(N)(H*1),K;J	K,K;X	am;B	F,D
A	l1+12(FP),G
B D,(g);A K,8a;A G,12a;M ·Fn9990(SB)
B	m+0(FP),F
I	40(F),$0;X	am;al:
c
am:A	68a,D;A	D,80(F)
c
an:T	an

DATA ·gcf64_c3dfffffffffffff+0(SB)/8,$0xc3dfffffffffffff
GLOBL ·gcf64_c3dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_43dfffffffffffff+0(SB)/8,$0x43dfffffffffffff
GLOBL ·gcf64_43dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfe0000000000000+0(SB)/8,$0xbfe0000000000000
GLOBL ·gcf64_bfe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe0000000000000+0(SB)/8,$0x3fe0000000000000
GLOBL ·gcf64_3fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff8000000000000+0(SB)/8,$0xbff8000000000000
GLOBL ·gcf64_bff8000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff8000000000000+0(SB)/8,$0x3ff8000000000000
GLOBL ·gcf64_3ff8000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c004000000000000+0(SB)/8,$0xc004000000000000
GLOBL ·gcf64_c004000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff0000000000000+0(SB)/8,$0x3ff0000000000000
GLOBL ·gcf64_3ff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_42c80000+0(SB)/4,$0x42c80000
GLOBL ·gcf32_42c80000(SB),RODATA|NOPTR,$4
DATA ·gcf64_3efa01a019cb1590+0(SB)/8,$0x3efa01a019cb1590
GLOBL ·gcf64_3efa01a019cb1590(SB),RODATA|NOPTR,$8
DATA ·gcf64_bf56c16c16c15177+0(SB)/8,$0xbf56c16c16c15177
GLOBL ·gcf64_bf56c16c16c15177(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fa555555555554c+0(SB)/8,$0x3fa555555555554c
GLOBL ·gcf64_3fa555555555554c(SB),RODATA|NOPTR,$8
DATA ·gcf64_bda8fae9be8838d4+0(SB)/8,$0xbda8fae9be8838d4
GLOBL ·gcf64_bda8fae9be8838d4(SB),RODATA|NOPTR,$8
DATA ·gcf64_3e21ee9ebdb4b1c4+0(SB)/8,$0x3e21ee9ebdb4b1c4
GLOBL ·gcf64_3e21ee9ebdb4b1c4(SB),RODATA|NOPTR,$8
DATA ·gcf64_be927e4f809c52ad+0(SB)/8,$0xbe927e4f809c52ad
GLOBL ·gcf64_be927e4f809c52ad(SB),RODATA|NOPTR,$8
DATA ·gcf64_bff0000000000000+0(SB)/8,$0xbff0000000000000
GLOBL ·gcf64_bff0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_40862e42fefa39ef+0(SB)/8,$0x40862e42fefa39ef
GLOBL ·gcf64_40862e42fefa39ef(SB),RODATA|NOPTR,$8
DATA ·gcf64_7fe0000000000000+0(SB)/8,$0x7fe0000000000000
GLOBL ·gcf64_7fe0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff71547652b82fe+0(SB)/8,$0x3ff71547652b82fe
GLOBL ·gcf64_3ff71547652b82fe(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3dea39ef35793c76+0(SB)/8,$0x3dea39ef35793c76
GLOBL ·gcf64_3dea39ef35793c76(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfe62e42fee00000+0(SB)/8,$0xbfe62e42fee00000
GLOBL ·gcf64_bfe62e42fee00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe62e42fee00000+0(SB)/8,$0x3fe62e42fee00000
GLOBL ·gcf64_3fe62e42fee00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bdea39ef35793c76+0(SB)/8,$0xbdea39ef35793c76
GLOBL ·gcf64_bdea39ef35793c76(SB),RODATA|NOPTR,$8
DATA ·gcf64_be8afdb76e09c32d+0(SB)/8,$0xbe8afdb76e09c32d
GLOBL ·gcf64_be8afdb76e09c32d(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ed0cfca86e65239+0(SB)/8,$0x3ed0cfca86e65239
GLOBL ·gcf64_3ed0cfca86e65239(SB),RODATA|NOPTR,$8
DATA ·gcf64_bf14ce199eaadbb7+0(SB)/8,$0xbf14ce199eaadbb7
GLOBL ·gcf64_bf14ce199eaadbb7(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f5a01a019fe5585+0(SB)/8,$0x3f5a01a019fe5585
GLOBL ·gcf64_3f5a01a019fe5585(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfa11111111110f4+0(SB)/8,$0xbfa11111111110f4
GLOBL ·gcf64_bfa11111111110f4(SB),RODATA|NOPTR,$8
DATA ·gcf64_4008000000000000+0(SB)/8,$0x4008000000000000
GLOBL ·gcf64_4008000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4018000000000000+0(SB)/8,$0x4018000000000000
GLOBL ·gcf64_4018000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfd0000000000000+0(SB)/8,$0xbfd0000000000000
GLOBL ·gcf64_bfd0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c000000000000000+0(SB)/8,$0xc000000000000000
GLOBL ·gcf64_c000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c0962066151add8b+0(SB)/8,$0xc0962066151add8b
GLOBL ·gcf64_c0962066151add8b(SB),RODATA|NOPTR,$8
DATA ·gcf64_7fc0000000000000+0(SB)/8,$0x7fc0000000000000
GLOBL ·gcf64_7fc0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn15721_jtpc(SB),NOSPLIT,$0-8
AR ·Fn15721(SB),D
B D,ret+0(FP)
c
TEXT ·Fn15942_jtpc(SB),NOSPLIT,$0-8
AR ·Fn15942(SB),D
B D,ret+0(FP)
c
TEXT ·Fn17632_jtpc(SB),NOSPLIT,$0-8
AR ·Fn17632(SB),D
B D,ret+0(FP)
c
TEXT ·Fn25554_jtpc(SB),NOSPLIT,$0-8
AR ·Fn25554(SB),D
B D,ret+0(FP)
c
TEXT ·Fn2793_jtpc(SB),NOSPLIT,$0-8
AR ·Fn2793(SB),D
B D,ret+0(FP)
c
TEXT ·Fn2829_jtpc(SB),NOSPLIT,$0-8
AR ·Fn2829(SB),D
B D,ret+0(FP)
c
