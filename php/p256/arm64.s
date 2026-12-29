//go:build arm64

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

#define A MOVD
#define C MOVW
#define a (RSP)
#define D MOVWU
#define E R0
#define F R3
#define G R4
#define H R1
#define I R2
#define J ADD
#define K R5
#define L NO_LOCAL_POINTERS
#define M CBNZW
#define N R6
#define O CALL
#define P R7
#define Q CMPW
#define R JMP
#define S STPW
#define T CBZW
#define U R8
#define V R10
#define W SUB
#define X R12
#define Y RET
#define Z R30
#define c ZR
#define d MOVBU
#define f R11
#define g R13
#define j R9
#define k BNE
#define l R14
#define n BEQ
#define q WORD
#define r MOVB
#define s CMP
#define t R26
#define u LDP
#define v CSEL
#define w AND
#define y R15
#define z FMOVD
#define AA BHS
#define AB EOR
#define AC CSET
#define AD MOVHU
#define AE ORR
#define AF CMNW
#define AG R16
#define AH TSTW
#define AI TBZ
#define AJ MOVH
#define AK R21
#define AL TBNZ
#define AM FMULD
#define AN R17
#define AO R27
#define AP BHI
#define AQ UBFX
#define AR FADDD
#define AS R23
#define AT BLE
#define AU HINT
#define AV BGE
#define AW CBNZ
#define AY R19
#define AZ BGT
#define Aa BLS
#define Ac R22
#define Ad FSUBD
#define Af R20
#define Ag R25
#define Ah LSL
#define Aj BLO
#define Ak MULW
#define Al RORW
#define Am FCMPD
#define An MADDW
#define Aq R24
#define Ar BLT
#define As SBFX
#define At LSR
#define Au MUL
#define Av UBFIZ
#define Aw SDIVW
#define Ay FMOVS
#define Az SCVTFWD
TEXT ·Fn10020(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$4,H,F;D	F,F;C(I)(F),F;T	F,a0;C	F,68a;J$24,F,G;D	G,G;C(I)(G),K;T	K,a1;A	G,80a;A	c,K;A	c,N;R	a4;a0:D	H,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
Y(Z)
a1:J$32,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	68a,F;J$36,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn9893(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;A	32(E),I;C	68a,F;J$16,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	68a,F;J$4,F,F;D	F,F;C(I)(F),F;C	F,56a;J$4,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	56a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	68a,F;J$8,F,F;D	F,F;C(I)(F),F;C	F,52a;J$4,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	52a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	68a,F;J$12,F,F;D	F,F;C(I)(F),F;C	F,48a;J$4,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	48a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
R	a0;a2:
Y(Z)
a3:C	64a,P;J$4,P,K;A	F,N;C	68a,F;a4:C	K,64a;C	N,60a;J$32,F,F;D	F,F;A	F,72a;C(I)(F),F;J	F,K,F;D	F,F;C(I)(F),F;J$8,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	72a,F;C(I)(F),F;C	64a,G;J	G,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	60a,F;J$1,F,F;A	80a,G;C(I)(G),K;Q	F,K;AP	a3;C	68a,F;R	a1

TEXT ·Fn10096(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),I;C	I,76a;W$16,I,I;C	I,96a;C	I,80(E);A$12,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,100a
A	m+0(FP),E
A	32(E),I;A	·_consts+568(SB),F;C(I)(F),G;J$1,G,G;C	G,(I)(F);A E,8a;O ·gcasmFwdFn14000(SB);C 16a,E
A	m+0(FP),I
A	32(I),F;C	100a,G;J$4,G,K;D	K,K
C	l1+12(FP),N
C	N,(F)(K);A	·_consts+568(SB),K;C(F)(K),K;w$131071,E,N;A$10000,P;An	N,K,P,K;C	K,80a;D	G,G;A	G,104a;C	K,(F)(G);A	I,E
C	l2+16(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,72a;J$1,E,H;C	H,92a
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;T	E,a0;C	72a,G;AF$1,G;n	a0;C	E,88a;A	F,112a;A	E,H;C	92a,F;A	I,E
C	l2+16(FP),I
A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	88a,E
A	m+0(FP),I
A	112a,F;a0:C	100a,G;J$8,G,G;D	G,G;C	E,(F)(G);C	96a,G;D	G,K;C	80a,N;C	N,(F)(K);A	I,E;A$8442666,H;A	G,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn9949(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a1;C	E,84a;A	32(F),I
C	l0+8(FP),G
J$24,G,G;D	G,G;C(I)(G),I;C	I,68a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	68a,H;C	84a,I;A	E,F;C	100a,G
A	m+0(FP),E
A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn9887(SB);C 32a,E
A	m+0(FP),E
C	40(E),I;T	I,a2;a1:A	c,E
C E,r0+24(FP)
Y(Z)
a2:C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),F;A	104a,G;C(F)(G),E;C	76a,F;C	F,80(I)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn10179(SB),$48-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$12,I,G;D	G,G;C(F)(G),H;T	H,a1;J$4,H,G;D	G,G;C(F)(G),G;AL$6,G,a1;D	H,K;C(F)(K),N;W$1,N,P;C	P,(F)(K);Q$1,N;k	a1;AI$7,G,a0;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),F
C	l1+12(FP),I
R	a1;a0:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;A	32(E),F
C	l1+12(FP),I
a1:J$8,I,G;D	G,G;C(F)(G),H;T	H,a4;J$4,H,G;D	G,G;C(F)(G),G;AL$6,G,a4;D	H,K;C(F)(K),N;W$1,N,P;C	P,(F)(K);Q$1,N;k	a4;AL$7,G,a5;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;T	I,a3;a2:
Y(Z)
a3:
C	l1+12(FP),I
a4:A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
Y(Z)
a5:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
Y(Z)

TEXT ·Fn10180(SB),$192-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;C	G,128a;W$16,G,G;C	G,104a;C	G,80(E);A	·_consts+576(SB),G;C(F)(G),F;C	F,88a;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;A	F,168a
C	l1+12(FP),H
T	H,a1;M	E,a0;A$5381,K;R	au;a0:A	H,G;A$5381,K;R	at;a1:C	88a,G;D	G,K;J$12,G,G;D	G,G;C(F)(K),K;C(F)(G),G;M	G,a2;C	K,116a;C	G,112a;O Hp9(SB)
C	l1+12(FP),H
A	m+0(FP),I
A	168a,F;C	112a,G;C	116a,K;a2:T	G,ar;A$-1237862857,N;UDIVW	G,N,N;MNEGW	N,G,G;A$1237862857,N;W	N,G,G;J	G<<2,K,G;A	c,E;A	c,K;a3:D	G,G;C(F)(G),G;D	G,G;C(F)(G),G;T	G,a4;C	K,84a;C	E,76a;R	am;a4:A	c,E;a5:T	E,a6;C	128a,G;W$4,G,K;D	K,K;C(F)(K),F;R	ah;a6:A	·_consts+584(SB),G;C(F)(G),K;J$1,K,K;C	K,(F)(G);C	104a,G;D	G,N;C	K,(F)(N);A	I,E;A$9537749,H;A	G,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn9949(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;C	E,136a;A	32(F),I;C	128a,G;W$4,G,G;D	G,G;A	G,160a;C	E,(I)(G);A	·_consts+576(SB),G;C(I)(G),I;C	I,108a;A	F,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	108a,H
C	l1+12(FP),I
A	E,F;C	136a,G
A	m+0(FP),E
A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn9887(SB);C 32a,E
A	m+0(FP),E
C	40(E),I;T	I,a8;a7:
Y(Z)
a8:A	32(E),I;A	160a,F;C(I)(F),H;C	H,132a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,100a
A	m+0(FP),I
A	32(I),F
C	l0+8(FP),G
J$4,G,K;D	K,K;A	K,160a;C(F)(K),N;T	N,a9;D	G,P;C(F)(P),P;T	P,a9;W$1,N,U;J	E,P,j;Q	j,U;AA	aa;a9:J$8,G,G;D	G,G;A	G,152a;C(F)(G),H;J	E,N,F;J$1024,F,F;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	152a,K;C	E,(G)(K);A	160a,K;C(G)(K),N;C	100a,P;J	P,N,N;J$1024,N,N;C	N,(G)(K)
C	l0+8(FP),N
D	N,U;C(G)(U),U;M	U,ab;D	E,U;r	c,(G)(U);A	c,U;R	ab;aa:J$8,G,N;D	N,N;C(F)(N),N;A	F,G;A	P,U;A	N,E;A	I,F
C	l0+8(FP),N
C	100a,P;ab:T	P,ac;A	G,176a;J	U,E,H;A	F,E;C	132a,I;A	P,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),F
A	176a,G;A	160a,K
C	l0+8(FP),N
C	100a,P;ac:J$8,N,U;D	U,U;C(G)(U),j;D	N,V;A	V,152a;C(G)(V),f;J	j,f,j;J	j,P,j;D	j,j;r	c,(G)(j);C(G)(V),j;J	P,j,P;C	P,(G)(V);C(G)(K),j;T	j,ad;T	P,ad;W$1,j,f;J$1,P,X;Q	X,f;AA	af;ad:A	U,144a;C(G)(U),H;J$1025,j,I;A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	144a,K;C	E,(G)(K);A	160a,N;C(G)(N),P;J$1025,P,P;C	P,(G)(N);A	152a,N;C(G)(N),P;T	P,ae;A	K,U;A	N,V
C	l0+8(FP),N
R	ag;ae:D	E,I;r	c,(G)(I);A	K,U;A	N,V;A	c,P
C	l0+8(FP),N
R	ag;af:C(G)(U),E;ag:J	P,E,K;D	K,K;A$32,P;r	P,(G)(K);C(G)(U),K;C(G)(V),P;J	K,P,K;J$1,K,K;D	K,K;r	c,(G)(K);C(G)(V),K;J$1,K,K;C	K,(G)(V);A	F,I
C	l1+12(FP),F
ah:C	F,68a;A	I,E;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,96a
A	m+0(FP),I
A	32(I),F
C	l0+8(FP),G
J$4,G,K;D	K,K;A	K,160a;C(F)(K),N;T	N,ai;D	G,P;C(F)(P),P;T	P,ai;W$1,N,U;J	E,P,j;Q	j,U;AA	aj;ai:J	E,N,K;J$1024,K,K;J$8,G,G;D	G,G;A	G,152a;C(F)(G),H;A	I,E;A	K,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	152a,K;C	E,(G)(K);A	160a,K;C(G)(K),N;C	96a,P;J	P,N,N;J$1024,N,N;C	N,(G)(K)
C	l0+8(FP),K
D	K,N;C(G)(N),N;M	N,ak;D	E,N;r	c,(G)(N);A	c,N;R	ak;aj:J$8,G,K;D	K,K;C(F)(K),K;A	F,G;A	P,N;A	K,E;A	I,F
C	l0+8(FP),K
C	96a,P;ak:T	P,al;A	G,168a;J	N,E,H;A	F,E;C	68a,I;A	P,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),F
A	168a,G
C	l0+8(FP),K
C	96a,P;al:J$8,K,E;D	E,E;C(G)(E),E;D	K,H;C(G)(H),I;J	E,I,E;J	E,P,E;D	E,E;r	c,(G)(E);C(G)(H),E;J	P,E,E;C	E,(G)(H);C	128a,E;C	E,80(F)
Y(Z)
am:D	G,N;C(F)(N),N;J$12,N,P;D	P,P;C(F)(P),P;M	H,an;T	P,ao;J$4,N,P;D	P,P;C(F)(P),P;Q	P,K;k	ao;R	aq;an:Q$1,P;n	ao;J$8,N,P;D	P,P;C(F)(P),P;Q	P,E;k	ao;D	K,P;d(F)(P),P;J$4,N,U;D	U,U;C(F)(U),U;D	U,j;d(F)(j),j;Q	P,j;k	ao;C	G,72a;C	N,92a;A	K,H;A	E,F;A	I,E;A	U,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),K;T	E,ap;C	76a,E
C	l1+12(FP),H
A	G,I;C	72a,G;A	K,F;C	84a,K;ao:J$8,G,G;D	G,G;C(F)(G),G;M	G,am;A	c,E;R	a5;ap:
C	l1+12(FP),H
A	G,I;C	92a,N;A	K,F;aq:D	N,G;C(F)(G),G;C	128a,K;W$4,K,N;D	N,N;C	G,(F)(N);A$1,E;R	a5;ar:O	Tdiv(SB);as:A	N,H;at:D	H,N;r(F)(N),N;J	K<<5,K,K;AB	K,N,K;J$1,H,N;J	E,G,P;Q	P,N;Aj	as;A	G,H;au:C	88a,G;D	G,N;J$12,G,G;D	G,G;C(F)(N),N;C(F)(G),G;M	G,av;C	E,80a;C	N,124a;C	G,120a;C	K,140a;O Hp9(SB);C	80a,E
C	l1+12(FP),H
A	m+0(FP),I
A	168a,F;C	120a,G;C	140a,K;C	124a,N;av:T	G,aw;UDIVW	G,K,P;MSUBW	G,K,P,P;J	P<<2,N,G;A	H,K;R	a3;aw:O	Tdiv(SB);AU$0

TEXT ·Fn10181(SB),$192-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;C	G,128a;W$16,G,G;C	G,104a;C	G,80(E);A	·_consts+592(SB),G;C(F)(G),F;C	F,88a;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;A	F,168a
C	l1+12(FP),H
T	H,a1;M	E,a0;A$5381,K;R	au;a0:A	H,G;A$5381,K;R	at;a1:C	88a,G;D	G,K;J$12,G,G;D	G,G;C(F)(K),K;C(F)(G),G;M	G,a2;C	K,116a;C	G,112a;O Hp9(SB)
C	l1+12(FP),H
A	m+0(FP),I
A	168a,F;C	112a,G;C	116a,K;a2:T	G,ar;A$-1237862857,N;UDIVW	G,N,N;MNEGW	N,G,G;A$1237862857,N;W	N,G,G;J	G<<2,K,G;A	c,E;A	c,K;a3:D	G,G;C(F)(G),G;D	G,G;C(F)(G),G;T	G,a4;C	K,84a;C	E,76a;R	am;a4:A	c,E;a5:T	E,a6;C	128a,G;W$4,G,K;D	K,K;C(F)(K),F;R	ah;a6:A	·_consts+600(SB),G;C(F)(G),K;J$1,K,K;C	K,(F)(G);C	104a,G;D	G,N;C	K,(F)(N);A	I,E;A$9537749,H;A	G,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn9949(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;C	E,136a;A	32(F),I;C	128a,G;W$4,G,G;D	G,G;A	G,160a;C	E,(I)(G);A	·_consts+592(SB),G;C(I)(G),I;C	I,108a;A	F,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	108a,H
C	l1+12(FP),I
A	E,F;C	136a,G
A	m+0(FP),E
A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn9887(SB);C 32a,E
A	m+0(FP),E
C	40(E),I;T	I,a8;a7:
Y(Z)
a8:A	32(E),I;A	160a,F;C(I)(F),H;C	H,132a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,100a
A	m+0(FP),I
A	32(I),F
C	l0+8(FP),G
J$4,G,K;D	K,K;A	K,160a;C(F)(K),N;T	N,a9;D	G,P;C(F)(P),P;T	P,a9;W$1,N,U;J	E,P,j;Q	j,U;AA	aa;a9:J$8,G,G;D	G,G;A	G,152a;C(F)(G),H;J	E,N,F;J$1024,F,F;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	152a,K;C	E,(G)(K);A	160a,K;C(G)(K),N;C	100a,P;J	P,N,N;J$1024,N,N;C	N,(G)(K)
C	l0+8(FP),N
D	N,U;C(G)(U),U;M	U,ab;D	E,U;r	c,(G)(U);A	c,U;R	ab;aa:J$8,G,N;D	N,N;C(F)(N),N;A	F,G;A	P,U;A	N,E;A	I,F
C	l0+8(FP),N
C	100a,P;ab:T	P,ac;A	G,176a;J	U,E,H;A	F,E;C	132a,I;A	P,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),F
A	176a,G;A	160a,K
C	l0+8(FP),N
C	100a,P;ac:J$8,N,U;D	U,U;C(G)(U),j;D	N,V;A	V,152a;C(G)(V),f;J	j,f,j;J	j,P,j;D	j,j;r	c,(G)(j);C(G)(V),j;J	P,j,P;C	P,(G)(V);C(G)(K),j;T	j,ad;T	P,ad;W$1,j,f;J$1,P,X;Q	X,f;AA	af;ad:A	U,144a;C(G)(U),H;J$1025,j,I;A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	144a,K;C	E,(G)(K);A	160a,N;C(G)(N),P;J$1025,P,P;C	P,(G)(N);A	152a,N;C(G)(N),P;T	P,ae;A	K,U;A	N,V
C	l0+8(FP),N
R	ag;ae:D	E,I;r	c,(G)(I);A	K,U;A	N,V;A	c,P
C	l0+8(FP),N
R	ag;af:C(G)(U),E;ag:J	P,E,K;D	K,K;A$32,P;r	P,(G)(K);C(G)(U),K;C(G)(V),P;J	K,P,K;J$1,K,K;D	K,K;r	c,(G)(K);C(G)(V),K;J$1,K,K;C	K,(G)(V);A	F,I
C	l1+12(FP),F
ah:C	F,68a;A	I,E;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,96a
A	m+0(FP),I
A	32(I),F
C	l0+8(FP),G
J$4,G,K;D	K,K;A	K,160a;C(F)(K),N;T	N,ai;D	G,P;C(F)(P),P;T	P,ai;W$1,N,U;J	E,P,j;Q	j,U;AA	aj;ai:J	E,N,K;J$1024,K,K;J$8,G,G;D	G,G;A	G,152a;C(F)(G),H;A	I,E;A	K,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	152a,K;C	E,(G)(K);A	160a,K;C(G)(K),N;C	96a,P;J	P,N,N;J$1024,N,N;C	N,(G)(K)
C	l0+8(FP),K
D	K,N;C(G)(N),N;M	N,ak;D	E,N;r	c,(G)(N);A	c,N;R	ak;aj:J$8,G,K;D	K,K;C(F)(K),K;A	F,G;A	P,N;A	K,E;A	I,F
C	l0+8(FP),K
C	96a,P;ak:T	P,al;A	G,168a;J	N,E,H;A	F,E;C	68a,I;A	P,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),F
A	168a,G
C	l0+8(FP),K
C	96a,P;al:J$8,K,E;D	E,E;C(G)(E),E;D	K,H;C(G)(H),I;J	E,I,E;J	E,P,E;D	E,E;r	c,(G)(E);C(G)(H),E;J	P,E,E;C	E,(G)(H);C	128a,E;C	E,80(F)
Y(Z)
am:D	G,N;C(F)(N),N;J$12,N,P;D	P,P;C(F)(P),P;M	H,an;T	P,ao;J$4,N,P;D	P,P;C(F)(P),P;Q	P,K;k	ao;R	aq;an:Q$1,P;n	ao;J$8,N,P;D	P,P;C(F)(P),P;Q	P,E;k	ao;D	K,P;d(F)(P),P;J$4,N,U;D	U,U;C(F)(U),U;D	U,j;d(F)(j),j;Q	P,j;k	ao;C	G,72a;C	N,92a;A	K,H;A	E,F;A	I,E;A	U,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),K;T	E,ap;C	76a,E
C	l1+12(FP),H
A	G,I;C	72a,G;A	K,F;C	84a,K;ao:J$8,G,G;D	G,G;C(F)(G),G;M	G,am;A	c,E;R	a5;ap:
C	l1+12(FP),H
A	G,I;C	92a,N;A	K,F;aq:D	N,G;C(F)(G),G;C	128a,K;W$4,K,N;D	N,N;C	G,(F)(N);A$1,E;R	a5;ar:O	Tdiv(SB);as:A	N,H;at:D	H,N;r(F)(N),N;J	K<<5,K,K;AB	K,N,K;J$1,H,N;J	E,G,P;Q	P,N;Aj	as;A	G,H;au:C	88a,G;D	G,N;J$12,G,G;D	G,G;C(F)(N),N;C(F)(G),G;M	G,av;C	E,80a;C	N,124a;C	G,120a;C	K,140a;O Hp9(SB);C	80a,E
C	l1+12(FP),H
A	m+0(FP),I
A	168a,F;C	120a,G;C	140a,K;C	124a,N;av:T	G,aw;UDIVW	G,K,P;MSUBW	G,K,P,P;J	P<<2,N,G;A	H,K;R	a3;aw:O	Tdiv(SB);AU$0

TEXT ·Fn10205(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),F;C	80(E),G;C	G,80a;W$32,G,K;C	K,72a;C	K,80(E);A	·_consts+608(SB),K;C(F)(K),K;W$8,G,N;D	N,N;C	K,(F)(N);A	·_consts+616(SB),K;A(F)(K),K;W$16,G,N;D	N,N;A	N,104a;A	K,(F)(N);A	·_consts+624(SB),K;A(F)(K),K;W$24,G,N;D	N,N;A	K,(F)(N);W$24,G,H;C	H,84a;A E,8a;S(H,I),16a;O ·gcasmFwdFn10206(SB)
A	m+0(FP),E
C	40(E),F;M	F,ac
C	l2+16(FP),H
A	c,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn9978(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,ac;A	32(G),K;T	E,a6;C	E,68a;D	E,N;J$8,E,P;D	P,P;A	P,96a;C	80a,U;W$20,U,j;D	j,j;A	j,88a;C(K)(N),F;C	F,64a;C(K)(P),I;C	I,76a;C(K)(j),N;T	N,a0;C	84a,V;D	V,f;C(K)(f),f;T	f,a0;W$1,N,X;J	F,f,g;Q	g,X;AA	a2;a0:A	104a,P;C(K)(P),H;J	F,N,F;J$1024,F,I;A	G,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	104a,K;C	E,(G)(K);A	88a,N;C(G)(N),P;C	64a,U;J	U,P,P;J$1024,P,P;C	P,(G)(N);C	84a,N;D	N,P;C(G)(P),P;T	P,a1;C	76a,I;A	U,F;A	K,N;C	80a,U;C	84a,V;A	G,K;A	E,j;A	P,f;C	68a,E
A	m+0(FP),G
A	96a,P;R	a3;a1:D	E,P;r	c,(G)(P);C	76a,I;A	U,F;A	K,N;A	96a,P;C	80a,U;C	84a,V;A	G,K;A	E,j;A	c,f;C	68a,E
A	m+0(FP),G
R	a3;a2:A	104a,N;C(K)(N),j;a3:T	F,a4;A	K,112a;J	j,f,H;A	G,E;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	68a,E;C	64a,F
A	m+0(FP),G
A	112a,K;A	104a,N;A	96a,P;C	80a,U;C	84a,V;a4:C(K)(N),j;D	V,f;C(K)(f),X;J	j,X,j;J	F,j,j;D	j,j;r	c,(K)(j);C(K)(f),j;J	F,j,j;C	j,(K)(f);J$12,E,j;D	j,j;C(K)(j),f;W$1,f,X;C	X,(K)(j);Q$1,f;k	a7;C(K)(P),H;T	H,a5;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB);C	68a,E
A	m+0(FP),G
a5:A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K;A	E,G;A	104a,N;C	80a,U;C	84a,V;R	a7;a6:A	104a,N;C	80a,U;C	84a,V;a7:W$20,U,P;D	P,P;A	P,96a;C(K)(P),j;T	j,a8;D	V,f;C(K)(f),f;T	f,a8;W$1,j,X;J$1,f,g;Q	g,X;AA	aa;a8:C(K)(N),H;J$1025,j,I;A	G,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	104a,K;C	E,(G)(K);A	96a,N;C(G)(N),P;J$1025,P,P;C	P,(G)(N);C	84a,N;D	N,P;C(G)(P),P;T	P,a9;A	N,V;A	G,K;A	P,f;A	F,G;A	104a,N;R	ab;a9:D	E,P;r	c,(G)(P);A	N,V;A	G,K;A	c,f;A	F,G;A	104a,N;R	ab;aa:C(K)(N),E;ab:J	f,E,P;D	P,P;A$10,U;r	U,(K)(P);C(K)(N),P;D	V,U;C(K)(U),j;J	P,j,P;J$1,P,P;D	P,P;r	c,(K)(P);C(K)(U),P;J$1,P,P;C	P,(K)(U)
C	l0+8(FP),P
D	P,P;A	P,96a;C(K)(P),H;C(K)(N),N;C	72a,F;D	F,P;C	N,(K)(P);A	G,E;A$8635152,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn9881(SB)
A	m+0(FP),E
C	40(E),G;M	G,ac;A	32(E),I;A	96a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn9882(SB)
A	m+0(FP),E
C	40(E),I;T	I,ad;ac:
Y(Z)
ad:A	32(E),I;A	104a,F;C(I)(F),H;T	H,ae;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
ae:C	80a,H;C	H,80(E)
Y(Z)

TEXT ·Fn10280(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;C	G,84a;W$16,G,K;C	K,80a;A	32(E),N;C	K,80(E);T	F,a3;D	F,P;C(N)(P),U;A$28085400,j;Q	j,U;n	a2;A	P,112a;J$8,I,U;D	U,U;A(N)(U),j;AW	j,a0;A	U,104a;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),N;A	104a,I;A(N)(I),j
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	84a,G;C	80a,K;A	112a,P;a0:u	·_consts+632(SB),(U,V);C(N)(U),U;C(N)(V),V;AE	V,j,V;J	V<<2,U,V;D	V,V;C(N)(V),V;AF$1,V;n	a1;J	U,V,V;J$24,V,f;D	f,f;C(N)(f),f;Q	f,I;n	ah;C	U,68a;A	j,96a;R	ai;a1:A	c,U;R	ag;a2:J$4,F,P;D	P,P;C(N)(P),P;T	P,a7;R	aa;a3:J$8,I,P;D	P,P;A(N)(P),U;AW	U,a4;A	P,112a;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),E
A	32(E),N;A	112a,I;A(N)(I),U
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	84a,G;C	80a,K;a4:u	·_consts+632(SB),(P,j);C(N)(P),P;C(N)(j),j;AE	j,U,j;J	j<<2,P,j;D	j,j;C(N)(j),j;AF$1,j;n	a5;J	P,j,j;J$24,j,V;D	V,V;C(N)(V),V;Q	V,I;n	ab;C	P,64a;A	U,88a;R	ac;a5:A	c,P;a6:M	P,aa;a7:A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13569(SB)
A	m+0(FP),G
C	40(G),K;M	K,a9;a8:C	84a,E;C	E,80(G)
Y(Z)
a9:
Y(Z)
aa:J$16,H,P;D	P,P;C(N)(P),P;J$4,P,P;D	P,P;C(N)(P),P;W$12,G,G;D	G,G;C	I,(N)(G);D	K,G;C	P,(N)(G);A	c,H;A$9200381,I;A	K,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a9;R	a8;ab:A	j,P;R	a6;ac:J$16,j,f;D	f,f;A(N)(f),f;s	f,U;k	ad;T	V,ad;J$16,V,f;D	f,f;C(N)(f),f;J$16,I,X;D	X,X;C(N)(X),X;Q	f,X;k	ad;C	j,72a;J$20,V,H;J$20,I,I;A	f,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),K;T	E,af;A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	84a,G;C	64a,P;A	88a,U;C	72a,j;A	K,N;C	80a,K;ad:J$12,j,j;D	j,j;C(N)(j),j;AF$1,j;n	ae;J	P,j,j;J$24,j,V;D	V,V;C(N)(V),V;Q	V,I;k	ac;R	ab;ae:A	c,P;R	a6;af:A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	84a,G;A	K,N;C	72a,j;C	80a,K;R	ab;ag:T	U,a7;D	U,U;C(N)(U),U;J$4,F,j;D	j,j;C	U,(N)(j);A$28085400,U;C	U,(N)(P);R	aa;ah:A	V,U;R	ag;ai:J$16,V,X;D	X,X;A(N)(X),X;s	X,j;k	aj;T	f,aj;J$16,f,X;D	X,X;C(N)(X),X;J$16,I,g;D	g,g;C(N)(g),g;Q	X,g;k	aj;C	V,76a;J$20,f,H;J$20,I,I;A	X,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),K;T	E,al;A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	84a,G;A	112a,P;C	68a,U;A	96a,j;C	76a,V;A	K,N;C	80a,K;aj:J$12,V,V;D	V,V;C(N)(V),V;AF$1,V;n	ak;J	U,V,V;J$24,V,f;D	f,f;C(N)(f),f;Q	f,I;k	ai;R	ah;ak:A	c,U;R	ag;al:A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	84a,G;A	112a,P;A	K,N;C	76a,V;C	80a,K;R	ah

TEXT ·Fn10527(SB),$144-36
L
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),I
C l2+24(FP),F
C l3+28(FP),G
A	32(E),K;J$4,H,N;D	N,N;C(K)(N),N;J$4,N,N;D	N,N;C(K)(N),P;T	P,ad
A	E,m+0(FP)
C	G,l3+28(FP)
D	P,U;C(K)(U),j;T	j,a0;A$255,H;R	a4;a0:A	N,128a;C	P,108a;A	U,120a;J$12,P,G;D	G,G;A	G,112a;C(K)(G),H;A E,8a;C H,16a;A I,24a;C F,32a;O ·gcasmFwdFn37499(SB);C 40a,E
A	m+0(FP),G
C	40(G),K;M	K,a7;A	32(G),I;AL$31,E,a1;A	G,E
C	l3+28(FP),G
A	128a,N;A	I,K;A	c,H;R	a4;a1:A	112a,F;C(I)(F),H;M	H,a2;A	120a,F;A$18,K;C	K,(I)(F);A	c,E;R	a3;a2:A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn37471(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;D	E,G;C(F)(G),G;A	120a,K;C	G,(F)(K);J$4,E,G;D	G,G;C(F)(G),G;A	F,I;A	G,E
A	m+0(FP),G
a3:C	108a,F;J$4,F,F;D	F,F;C	E,(I)(F);A	G,E
C	l3+28(FP),G
A	128a,N;A	I,K;A$255,H;a4:C(K)(N),I;M	I,a5;A$-1,E;R	ac;a5:D	I,F;C(K)(F),N;T	N,a6;A$-1,E;R	ac;a6:C	I,104a;A	F,128a;C	H,100a;J$12,I,I;D	I,I;A	I,120a;C(K)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn37504(SB);A 24a,E
A	m+0(FP),I
C	40(I),F;T	F,a8;a7:A	c,E
C E,r0+32(FP)
Y(Z)
a8:A	32(I),F;AL$63,E,a9;C	100a,H
C	l3+28(FP),G
A	F,K;R	ac;a9:A	120a,G;C(F)(G),H;M	H,aa;A	128a,H;A$18,I;C	I,(F)(H);A	c,I;R	ab;aa:A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn37471(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;D	E,I;C(F)(I),I;A	128a,G;C	I,(F)(G);J$4,E,I;D	I,I;C(F)(I),I;ab:C	104a,H;J$4,H,H;D	H,H;C	I,(F)(H);C	100a,H
C	l3+28(FP),G
A$-1,E;A	F,K;ac:D	G,I;A	E,(K)(I);r	H,E
C E,r0+32(FP)
Y(Z)
ad:A$-1,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn10532(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;A	·_consts+648(SB),G;d(F)(G),F;C	F,68a;J$8,I,G;Q$0,F;v	NE,G,I,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11470(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;C	68a,H;T	H,a1;A	32(F),I;D	E,F
C	l1+12(FP),G
C	G,(I)(F);A	·_consts+656(SB),F;d(I)(F),F;Q$1,F;k	a1;A	·_consts+664(SB),F;C(I)(F),F;T	F,a1;D	F,K;C(I)(K),K;Q$67,K;n	a0;J$544,F,N;D	N,N;A(I)(N),P;J$1,P,P;A	P,(I)(N);Q$68,K;n	a1;a0:J$552,F,F;D	F,F;A(I)(F),K;D	G,G;J	K,G,G;A	G,(I)(F);a1:Q$0,E;A$8,I;v	NE,I,c,I;Q$0,H;v	NE,I,c,H;J	E,H,E
C E,r0+16(FP)
Y(Z)
a2:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn10534(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;A	·_consts+648(SB),G;d(F)(G),F;C	F,68a;J$8,I,G;Q$0,F;A$-8,F;v	NE,F,c,F;v	NE,G,I,I;Q$0,H;v	NE,F,c,F;J	F,H,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn11463(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;C	68a,K;Q$0,K;M	G,a5;T	K,a4;A	32(F),H;D	E,I
C	l1+12(FP),F
C	F,(H)(I);A	·_consts+656(SB),I;d(H)(I),I;Q$1,I;n	a0;Q$0,K;R	a4;a0:A	·_consts+664(SB),I;C(H)(I),I;Q$0,K;T	I,a4;D	I,G;C(H)(G),G;Q$69,G;n	a2;J$560,I,N;D	N,N;A(H)(N),P;J$1,P,P;A	P,(H)(N);Q$70,G;k	a1;Q$0,K;R	a4;a1:Q$0,K;R	a3;a2:Q$0,K;a3:J$568,I,I;D	I,I;A(H)(I),G;D	F,F;J	G,F,F;A	F,(H)(I);a4:A$8,H;v	NE,H,c,H;Q$0,E;v	NE,H,c,H;J	H,E,E
C E,r0+16(FP)
Y(Z)
a5:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn10536(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;A	·_consts+648(SB),F;d(I)(F),F;M	H,a0;A	c,E;R	a3;a0:r	F,47a;AL$0,F,a1;A	c,I;A	c,G;R	a2;a1:W$4,H,G;D	G,G;D(I)(G),I;A	I,G;A$-8,I;a2:
A	E,m+0(FP)
A	G,48a;J	H,I,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),F;M	F,a6;A	32(I),I;d	47a,F;A	48a,E;a3:AI$0,F,a5;A	·_consts+656(SB),H;d(I)(H),H;Q$1,H;k	a5;A	·_consts+664(SB),H;C(I)(H),H;T	H,a5;D	H,F;C(I)(F),F;Q$71,F;n	a4;J$576,H,G;D	G,G;A(I)(G),K;J$1,K,K;A	K,(I)(G);Q$72,F;n	a5;a4:J$584,H,H;D	H,H;A(I)(H),F;J	F,E,E;A	E,(I)(H);a5:
Y(Z)
a6:
Y(Z)

TEXT ·Fn10626(SB),$64-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C	80(E),P;C	96(E),U;W	U,P,U;Q$65536,U;AV	a0;O Hp24(SB);R	ai;a0:A	32(E),U;W$32,P,P;C	P,80(E);J$4,H,P;D	P,P;C(U)(P),H;D	H,P;C(U)(P),j;J$96,j,j;D	j,j;C(U)(j),U;u	56(E),(j,V);s	V,U;AA	ah;J	U<<4,j,U;u(U),(U,t);A	Ty0(SB),j;s	j,U;k	ag
A	E,m+0(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	K,l4+24(FP)
C	N,l5+28(FP)
C	H,44a;A	P,48a;A(t),G;A	I,F;A$204,I;O(G)
A	m+0(FP),G
C	40(G),K;M	K,a5;T	E,a1;A$1,H;R	a7;a1:A	32(G),K;A	48a,N;C(K)(N),P;J$96,P,P;D	P,P;C(K)(P),K;u	56(G),(P,U);s	U,K;AA	af;J	K<<4,P,K;u(K),(E,t);A	Ty0(SB),H;s	H,E;k	ae;A(t),K;A	G,E;C	44a,H;A$205,I
C	l2+16(FP),F
O(K)
A	m+0(FP),G
C	40(G),K;M	K,a5;T	E,a2;A$1,H;R	a7;a2:A	32(G),K;A	48a,N;C(K)(N),P;J$96,P,P;D	P,P;C(K)(P),K;u	56(G),(P,U);s	U,K;AA	ad;J	K<<4,P,K;u(K),(E,t);A	Ty0(SB),H;s	H,E;k	ac;A(t),K;A	G,E;C	44a,H;A$206,I
C	l3+20(FP),F
O(K)
A	m+0(FP),G
C	40(G),K;M	K,a5;T	E,a3;A$1,H;R	a7;a3:A	32(G),K;A	48a,N;C(K)(N),P;J$96,P,P;D	P,P;C(K)(P),K;u	56(G),(P,U);s	U,K;AA	ab;J	K<<4,P,K;u(K),(E,t);A	Ty0(SB),H;s	H,E;k	aa;A(t),K;A	G,E;C	44a,H;A$207,I
C	l4+24(FP),F
O(K)
A	m+0(FP),G
C	40(G),K;M	K,a5;T	E,a4;A$1,H;R	a7;a4:A	32(G),K;A	48a,N;C(K)(N),N;J$96,N,N;D	N,N;C(K)(N),K;u	56(G),(N,P);s	P,K;AA	a9;J	K<<4,N,K;u(K),(E,t);A	Ty0(SB),H;s	H,E;k	a8;A(t),K;A	G,E;C	44a,H;A$208,I
C	l5+28(FP),F
O(K)
A	m+0(FP),G
C	40(G),K;T	K,a6;a5:A	c,E
C E,r0+32(FP)
Y(Z)
a6:Q$0,E;AC	NE,H;a7:C	80(G),I;J$32,I,I;C	I,80(G);A	H,E
C E,r0+32(FP)
Y(Z)
a8:A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	Ty1(SB),I;O	Tsig(SB);af:O	Tbnd(SB);ag:A	U,E;A	j,H;A	Ty1(SB),I;O	Tsig(SB);ah:O	Tbnd(SB);ai:AU$0;R	ai

TEXT ·Fn10707(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;C	80(E),N;W$16,N,F;C	F,80(E);D	G,G;C(K)(G),P;D	P,P;J$84,I,U;D	U,U;d(K)(P),P;C(K)(U),U;AI$5,U,a2;AL$6,U,a0;D	H,I;A	P,(K)(I);R	a3;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	N,76a;A	G,80a;J$48,I,G;D	G,G;A(K)(G),G;W$8,N,N;D	N,N;A	P,(K)(N);D	F,N;C	G,(K)(N);A	c,H;A$8442088,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13852(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a1;A	32(G),K
C	l0+8(FP),H
D	H,I;C	E,(K)(I);J$4,E,E;D	E,E;d(K)(E),E;w$64,E,E;Q$0,E;A$6,E;A$262,I;v	NE,E,I,E;C	76a,N;A	E,I;A	G,E;A	80a,G;R	a4;a1:
Y(Z)
a2:D	H,I;r	P,F;A	F,(K)(I);a3:A$4,I;a4:J$8,H,H;D	H,H;C	I,(K)(H);C(K)(G),H;J$1,H,H;C	H,(K)(G);C	N,80(E)
Y(Z)

TEXT ·Fn10765(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	a9;a0:A	32(E),G;W$32,F,F;C	F,80(E);J$32,H,F;D	F,F;C(G)(F),H;A	·_consts+672(SB),K;J$8,H,N;D	N,N;C(G)(N),N;u	56(E),(P,U);C(G)(K),G;s	U,N;AA	a8;J	N<<4,P,K;u(K),(K,t);A	Ty2(SB),N;s	N,K;k	a7
A	E,m+0(FP)
C	I,l1+12(FP)
A	F,88a;Ah$2,G,F;C	F,84a;J$16,F,I;C	I,76a;A(t),F;O(F)
A	m+0(FP),F
A	32(F),G;C	40(F),K;M	K,a2;C	E,80a;C	84a,K;AF$16,K;n	a1;A	G,96a;A	E,H;A	c,I;A	F,E;C	76a,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB);C	80a,E
A	m+0(FP),F
A	96a,G;a1:J$12,E,K;D	K,K
C	l1+12(FP),N
C	N,(G)(K);J$4,E,K;D	K,K;A$27829984,P;C	P,(G)(K);A	88a,K;C(G)(K),H;Ah$7,N,K;J$8,H,P;D	P,P;C(G)(P),G;u	56(F),(P,U);W	N<<4,K,K;s	U,G;AA	a6;J	G<<4,P,G;u(G),(G,t);A	Ty2(SB),N;s	N,G;k	a5;C	K,84a;J$112,K,I;C	I,72a;A(t),G;A	F,E;O(G)
A	m+0(FP),F
C	40(F),G;T	G,a3;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	32(F),G;C	80a,K;D	K,N;C	E,(G)(N);C	84a,G;AF$112,G;n	a4;A	E,H;A	c,I;A	F,E;C	72a,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
A	m+0(FP),F
C	80a,K;a4:C	80(F),H;J$32,H,H;C	H,80(F);A	K,E
C E,r0+16(FP)
Y(Z)
a5:A	G,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:AU$0;R	a9

TEXT ·Fn10885(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn10878(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3;T	E,a0;A	c,E;R	a5;a0:A	F,E
C	l0+8(FP),H
A$8685424,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37934(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3
C	l1+12(FP),H
T	H,a5;T	E,a5;C	E,108a;A	F,E
C	l0+8(FP),H
A	c,I;A	c,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn10877(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;M	P,a3;M	E,a1;C	108a,E;R	a5;a1:C	E,96a;A	E,H;A	N,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,104a;J$28,E,I;w$-8,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),G;J$16,E,K;D	K,K;C	104a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a2;C	E,100a;A	G,112a;J$20,E,H;A	I,E;C	96a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	100a,E
A	m+0(FP),I
C	104a,F;A	112a,G;a2:
C	l1+12(FP),K
D	K,K;C	E,(G)(K);J	F,E,F;J$20,F,F;D	F,F;r	c,(G)(F);A	I,E;C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;T	I,a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:C	108a,E;a5:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn10899(SB),$96-12
L
A m+0(FP),E
A	32(E),H;A	·_consts+680(SB),I;C(H)(I),H;M	H,a3
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn11079(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a0;A	32(H),I;T	E,a5;J$28,E,F;D	F,F;C(I)(F),I;A	H,E;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn14091(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a0;A	32(I),F;T	E,a4;D	E,G;C(F)(G),H;C	H,68a;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,72a;J$28,E,I;w$-8,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;T	F,a1;a0:A	c,E
C E,r0+8(FP)
Y(Z)
a1:A	32(I),G;J$16,E,K;D	K,K;C	72a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a2;C	E,76a;A	G,80a;J$20,E,H;A	I,E;C	68a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	76a,E;C	72a,F;A	80a,G;a2:A	·_consts+680(SB),I;C	E,(G)(I);J	F,E,I;J$20,I,I;D	I,I;r	c,(G)(I);A	E,H;a3:A	H,E
C E,r0+8(FP)
Y(Z)
a4:A	·_consts+120(SB),H;C(F)(H),E
C E,r0+8(FP)
Y(Z)
a5:A	·_consts+120(SB),H;C(I)(H),E
C E,r0+8(FP)
Y(Z)

TEXT ·Fn10931(SB),$64-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),K;T	I,a0;Q$16,N;AC	EQ,P;Q$32,N;AC	EQ,N;AE	N,P,N;M	N,a1;a0:J	F,G,H;M	I,a5;A	c,I;R	a6;a1:J$16,I,N;D	N,N;C(K)(N),N;Q$6,N;k	a2;J$20,I,P;D	P,P;C(K)(P),P;J$24,I,U;D	U,U;AD(K)(U),U;A$1819507059,j;AB	j,P,P;A$26479,j;AB	j,U,U;AE	U,P,P;T	P,a4;a2:T	N,a4;A	·_consts+472(SB),N;C(K)(N),N;T	N,a4
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
J$20,I,H;A E,8a;C H,16a;O ·gcasmFwdFn10881(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a8;T	E,a3;A$-1,E;R	a7;a3:A	32(I),K
C	l1+12(FP),I
C	l2+16(FP),F
C	l3+20(FP),G
a4:J	F,G,H;a5:J$16,I,F;D	F,F;C(K)(F),F;Q$0,F;v	NE,I,c,I;a6:D	H,H;C	I,(K)(H);A	c,E;a7:
C E,r0+32(FP)
Y(Z)
a8:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn10971(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;A	·_consts+688(SB),F;C(I)(F),F;T	F,a3;J$24,F,G;D	G,G;C(I)(G),G;M	G,a0;A	·_consts+120(SB),E;C(I)(E),E;A$6,F;R	a1;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,76a;J$16,F,F;D	F,F;J$28,G,G;w$-8,G,H;C(I)(F),I;C	I,68a;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;C	E,72a;A	32(I),G;A	G,80a;J$16,E,K;D	K,K;C	76a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);J$20,E,H;A	I,E;C	68a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	72a,E;C	76a,G;J	G,E,G;J$20,G,G;D	G,G;A	80a,I;r	c,(I)(G)
C	l0+8(FP),H
A$262,F;a1:D	H,G;C	E,(I)(G);J$8,H,E;D	E,E;C	F,(I)(E)
Y(Z)
a2:
Y(Z)
a3:J$8,H,E;D	E,E;A$1,H;C	H,(I)(E)
Y(Z)

TEXT ·Fn10998(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,76a;W$16,K,F;C	F,80(E);W$1,K,N;D	N,N;A	N,80a;r	c,(G)(N);J$28,H,N;D	N,N;C(G)(N),H;D	F,N;W$1,K,K;C	K,(G)(N);A$9136266,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a2;AF$1,E;n	a4;A	32(G),F;A	·_consts+688(SB),K;C(F)(K),H;T	H,a1;A	80a,K;d(F)(K),F;Q$1,F;k	a0;A	G,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a2;A	32(H),G
C	l1+12(FP),F
J$8,F,K;D	K,K;A$775,N;C	N,(G)(K);D	F,K;C	E,(G)(K);A	H,E;A$1,H;A$8499,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13758(SB)
A	m+0(FP),G
C	40(G),K;M	K,a2;R	a4;a0:A	G,E
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn11000(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;A	F,G;R	a4;a1:A	G,E;A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;T	I,a3;a2:
Y(Z)
a3:A	32(H),I
C	l1+12(FP),F
J$8,F,G;D	G,G;A$775,K;C	K,(I)(G);D	F,F;C	E,(I)(F);A	H,G;a4:C	76a,E;C	E,80(G)
Y(Z)

TEXT ·Fn11023(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;T	F,a0;D	F,N;C	c,(K)(N);a0:
A	E,m+0(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
Q$0,I;A$9455793,N;v	NE,I,N,I;C	I,64a;T	H,a4;D	H,N;d(K)(N),K;T	K,a4;AI$2,G,a2
C	H,l0+8(FP)
A E,8a;C H,16a;O ·gcasmFwdFn10881(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a9;T	E,a1;A$-1,E;R	aa;a1:A	I,E
C	l0+8(FP),H
C	64a,I
C	l2+16(FP),F
a2:A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11024(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a9;AF$1,E;k	aa
C	l3+20(FP),E
AI$1,E,a3;A	G,E;R	a4;a3:A	G,E;A	c,H;A$8,I;A$8400457,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),E
C	40(E),K;M	K,a9;a4:A E,8a;O ·gcasmFwdFn11022(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a9;M	E,a5;A$-1,E;R	aa;a5:A	32(H),G;D	E,K;d(G)(K),G;M	G,a6;A$-1,E;R	aa;a6:
C	l3+20(FP),I
AI$0,I,a8;C	E,68a;A	E,I;A	H,E;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn10881(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a9;T	E,a7;A$-1,E;R	aa;a7:C	68a,E;A	I,H;a8:C	64a,I
C	l2+16(FP),F
A	E,G;A	H,E;A	G,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11024(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;T	G,aa;a9:A	c,E
C E,r0+24(FP)
Y(Z)
aa:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn11156(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;A$1,H;A$40,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11470(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a1;C	E,68a;A	32(F),K;J$24,E,N;D	N,N;C	c,(K)(N);J$8,E,N;D	N,N;C	c,(K)(N);J$4,E,N;D	N,N;A$16384,P;C	P,(K)(N)
C	l0+8(FP),H
T	H,a0;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn11471(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a1;A	32(I),K;C	68a,N;J$32,N,P;D	P,P;C	E,(K)(P);A	N,E;A	I,F;a0:A$23672896,H;A	E,I;A$9140521,G;A	F,E;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11205(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a1;C	E,64a;A	32(K),H;J$100,E,I;D	I,I;C(H)(I),F;AE$2,F,F;C	F,(H)(I);A	K,E;A E,8a;O ·gcasmFwdFn11435(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a1;A	32(H),K;J$8,E,N;D	N,N;C	c,(K)(N);J$4,E,N;D	N,N;C	c,(K)(N);A	·_consts+120(SB),N;C(K)(N),N;D	E,P;C	N,(K)(P);A	E,I;A	c,F;A$9140521,G;A	H,E;A$23672860,H;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11205(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;T	N,a2;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:A	32(K),H;C	68a,I;D	I,I;C	E,(H)(I);J$100,E,I;D	I,I;C(H)(I),F;AE$2,F,G;C	G,(H)(I);J$156,E,G;D	G,G;C	64a,K;C	K,(H)(G);J$80,E,G;D	G,G;AD(H)(G),N;AE$16,N,N;AJ	N,(H)(G);A$130,G;AE	G,F,F;C	F,(H)(I);A	K,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1117(SB),$16-40
L
A m+0(FP),E
A l0+8(FP),H
A l1+16(FP),I
A l2+24(FP),F
AW	H,a0;A	c,H;R	a5;a0:A$2147478848,G;W	G,H,G;A$2147483561,K;CMN	G,K;AA	a1;A	c,H;R	a5;a1:W$13,I,G;CMN$12,G;AA	a2;A	c,H;R	a5;a2:W$32,F,G;CMN$31,G;AA	a3;A	c,H;R	a5;a3:A$4713,G;CMN	H,G;k	a4;s$1,I;k	a4;s$1,F;k	a4;A	c,H;R	a5;a4:s$0,H;A$4801,G;A$4800,K;v	LT,G,K,G;J	H,G,H;s$3,I;AC	LO,G;A$9,K;A$65533,N;v	LO,K,N,K;J	I,K,I;A$153,K;Ak	K,I,I;J$2,I,I;D	G,G;W	G,H,H;A$1461,G;Au	G,H,H;J	H>>2,F,H;w$65535,I,I;A$3435973837,F;Au	F,I,I;J	I>>34,H,H;A$32083,I;W	I,H,H;a5:A	H,E
A E,r0+32(FP)
Y(Z)

TEXT ·Fn11224(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;C	80(E),K;C	K,108a;W$16,K,N;C	N,80(E);W$8,K,N;D	N,N;C	F,(G)(N);W$4,K,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13849(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a5;A	32(G),U;C	108a,j;W$4,j,V;D	V,V;C(U)(V),I;T	I,a7;T	E,a4;A	V,112a
C	l0+8(FP),H
D	H,f;C(U)(f),f;D	f,f;C(U)(f),f;T	f,a3;J$32,H,K;D	K,K;C(U)(K),K;T	K,a0;A	E,F;A	G,E;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11208(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a5;A	32(K),I;R	a1;a0:A	E,F;A	G,E;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11216(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a5;A	32(G),I;A	G,K;a1:M	E,a2;A	K,G;A	112a,V;A	I,U;R	a4;a2:
C	l0+8(FP),F
J$100,F,F;D	F,F;C(I)(F),G;AE$-2147483648,G,G;C	G,(I)(F);A	K,G;A	112a,V;A	I,U;R	a4;a3:A	G,E;A	c,I;A$8,F;A	c,G;A$13,K;A$8950865,N;A	c,P;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;C P,40a;O ·gcasmFwdFn11193(SB)
A	m+0(FP),E
C	40(E),U;M	U,a5;A	32(E),U;A	E,G;A	112a,V;a4:C(U)(V),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),F;T	F,a6;a5:
Y(Z)
a6:A	I,G;C	108a,j;a7:C	j,80(G)
Y(Z)

TEXT ·Fn1124(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;J$28,H,P;D	P,P;C(N)(P),P;Q$1,P;k	a2;J$56,H,P;D	P,P;d(N)(P),P;Q$6,P;k	a1;J$48,H,E;D	E,E;C(N)(E),E;J$16,E,H;D	H,H;C(N)(H),H;T	H,a0;J$20,E,F;R	a5;a0:J$8,I,E;D	E,E;A$2,H;C	H,(N)(E)
Y(Z)
a1:J$48,H,H;A$661,F;A$1,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),N
C	40(N),N;M	N,a3
Y(Z)
a2:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A$1,H;A	c,I;A	c,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;T	N,a4;a3:
Y(Z)
a4:
Y(Z)
a5:D	F,G;d(N)(G),G;W$48,G,K;AE$32,G,G;W$97,G,G;Q$10,K;AC	LO,K;Q$26,G;AC	LO,G;AE	G,K,G;T	G,a6;J$1,F,F;J	H,E,G;J$20,G,G;Q	F,G;AP	a5;J$8,I,E;D	E,E;A$3,H;C	H,(N)(E)
Y(Z)
a6:J$8,I,E;D	E,E;A$2,H;C	H,(N)(E)
Y(Z)

TEXT ·Fn1127(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;J$28,H,P;D	P,P;C(N)(P),P;Q$1,P;k	a2;J$56,H,P;D	P,P;d(N)(P),P;Q$6,P;k	a1;J$48,H,E;D	E,E;C(N)(E),E;J$16,E,H;D	H,H;C(N)(H),H;T	H,a0;J$20,E,F;R	a5;a0:J$8,I,E;D	E,E;A$2,H;C	H,(N)(E)
Y(Z)
a1:J$48,H,H;A$663,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),N
C	40(N),N;M	N,a3
Y(Z)
a2:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A$1,H;A	c,I;A	c,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;T	N,a4;a3:
Y(Z)
a4:
Y(Z)
a5:D	F,G;d(N)(G),G;Q$127,G;AC	EQ,K;Q$32,G;AC	LO,G;AE	G,K,G;T	G,a6;J$1,F,F;J	H,E,G;J$20,G,G;Q	F,G;AP	a5;J$8,I,E;D	E,E;A$3,H;C	H,(N)(E)
Y(Z)
a6:J$8,I,E;D	E,E;A$2,H;C	H,(N)(E)
Y(Z)

TEXT ·Fn1132(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;J$28,H,P;D	P,P;C(N)(P),P;Q$1,P;k	a2;J$56,H,P;D	P,P;d(N)(P),P;Q$6,P;k	a1;J$48,H,F;D	F,F;C(N)(F),F;J$16,F,G;D	G,G;C(N)(G),G;T	G,a0
C	I,l1+12(FP)
C	F,80a;C	G,76a;J$20,F,K;R	a5;a0:J$8,I,E;D	E,E;A$2,H;C	H,(N)(E)
Y(Z)
a1:J$48,H,H;A$668,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),N
C	40(N),N;M	N,a3
Y(Z)
a2:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A$1,H;A	c,I;A	c,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;T	N,a4;a3:
Y(Z)
a4:
Y(Z)
a5:D	K,P;d(N)(P),H;W$33,H,P;Q$93,P;Aa	a6;A	c,H;R	a7;a6:C	K,84a;A E,8a;C H,16a;O ·gcasmFwdFn37826(SB);C 24a,E
A	m+0(FP),I
A	32(I),N;Q$0,E;AC	EQ,F;A	I,E
C	l1+12(FP),I
C	76a,G;C	84a,K;A	F,H;C	80a,F;a7:T	H,a8;J$1,K,K;J	G,F,P;J$20,P,P;Q	K,P;AP	a5;J$8,I,E;D	E,E;A$3,H;C	H,(N)(E)
Y(Z)
a8:J$8,I,E;D	E,E;A$2,H;C	H,(N)(E)
Y(Z)

TEXT ·Fn11322(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;W$16,G,K;C	K,80(E);J$8,I,K;D	K,K;d(F)(K),K;Q$6,K;k	a3
A	E,m+0(FP)
C	G,68a;D	H,K;D	I,N;C(F)(N),I;J$20,I,N;D	N,N;r(F)(N),N;C(F)(K),H;Q$57,N;AZ	a5;J$16,I,K;D	K,K;C(F)(K),K;Q$47,N;AZ	a0;Q$45,N;k	a5;J$21,I,N;D	N,N;d(F)(N),N;W$58,N,N;w$255,N,N;Q$246,N;Aj	a5;a0:J$20,I,N;D	N,N;d(F)(N),P;Q$45,P;AC	EQ,U;J	U,I,j;J$20,j,V;D	V,V;r(F)(V),V;Q$1,K;AC	HI,f;s$48,V;AC	EQ,X;AH	X,f;k	a2;W	U,K,f;Q$19,f;AZ	a1;Q$45,P;A$2,P;A$1,f;v	EQ,P,f,P;W$8,G,f;W$48,V,V;D	f,f;A	V,(F)(f);Q	K,P;n	a9;MVN	U,P;J	K,P,K;J$21,j,P;R	ae;a1:A	c,K;R	a8;a2:A	c,K;R	a8;a3:A$-1,H;a4:C	G,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a5:A E,8a;S(H,I),16a;O ·gcasmFwdFn13309(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;a6:A	F,E;C	68a,G;A	c,H;R	a4;a7:A	c,E
C E,r0+16(FP)
Y(Z)
a8:T	K,a5;W$8,G,G;D	G,G;A(F)(G),I;A E,8a;C H,16a;A I,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;R	a6;a9:d(F)(N),K;Q$45,K;k	ab;s$1,V;BPL	aa;A	c,K;R	a8;aa:A	c,K;W	V,K,K;A	K,(F)(f);R	ac;ab:AI$63,V,ac;A	c,K;R	a8;ac:A$1,K;R	a8;ad:W$1,K,K;J$1,P,P;A	U,V;ae:D	P,U;d(F)(U),U;W$48,U,U;w$255,U,j;Q$9,j;AP	af;J	V,V,j;J	j<<2,j,j;w$255,U,U;J	j,U,U;A	U,(F)(f);Q$1,K;k	ad;A	U,V;R	a9;af:A	c,K;R	a8

TEXT ·Fn1135(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;J$28,H,P;D	P,P;C(N)(P),P;Q$1,P;k	a2;J$56,H,P;D	P,P;d(N)(P),P;Q$6,P;k	a1;J$48,H,E;D	E,E;C(N)(E),E;J$16,E,H;D	H,H;C(N)(H),H;T	H,a0;J$20,E,F;R	a5;a0:J$8,I,E;D	E,E;A$2,H;C	H,(N)(E)
Y(Z)
a1:J$48,H,H;A$671,F;A$1,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn1125(SB)
A	m+0(FP),N
C	40(N),N;M	N,a3
Y(Z)
a2:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A$1,H;A	c,I;A	c,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;T	N,a4;a3:
Y(Z)
a4:
Y(Z)
a5:D	F,G;d(N)(G),G;W$48,G,K;AE$32,G,G;W$97,G,G;Q$10,K;AC	LO,K;Q$6,G;AC	LO,G;AE	G,K,G;T	G,a6;J$1,F,F;J	H,E,G;J$20,G,G;Q	F,G;AP	a5;J$8,I,E;D	E,E;A$3,H;C	H,(N)(E)
Y(Z)
a6:J$8,I,E;D	E,E;A$2,H;C	H,(N)(E)
Y(Z)

TEXT ·Fn11414(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$8,H,F;D	F,F;C(I)(F),G;T	G,a2;J$4,G,K;D	K,K;C(I)(K),K;AL$6,K,a1;D	G,N;C(I)(N),P;W$1,P,U;C	U,(I)(N);Q$1,P;k	a1
C	H,l0+8(FP)
A	F,48a;AI$7,K,a0;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
A	48a,F;R	a1;a0:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I
C	l0+8(FP),H
A	48a,F;a1:C	c,(I)(F);a2:J$12,H,F;D	F,F;C(I)(F),H;T	H,a7;J$4,H,G;D	G,G;C(I)(G),G;AL$6,G,a6;D	H,K;C(I)(K),N;W$1,N,P;C	P,(I)(K);Q$1,N;k	a6;A	F,48a;AI$7,G,a3;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),I;A	48a,F;R	a6;a3:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:
Y(Z)
a5:A	32(I),I;A	48a,F;a6:C	c,(I)(F);a7:
Y(Z)

TEXT ·Fn11554(SB),$112-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;C	80(E),N;C	N,100a;W$32,N,P;C	P,80(E);W$24,N,P;D	P,P;C	G,(K)(P);J$4,G,P;D	P,P;C(K)(P),P;w$64,P,P;W$16,N,U;D	U,U;D	H,j;D	I,V;Q$0,P;A$6,P;A$262,f;v	NE,P,f,P;C	P,(K)(U);r(K)(V),P;C(K)(j),H;Q$57,P;AZ	a3;Q$47,P;AZ	a0;Q$45,P;k	a3;J$1,I,P;D	P,P;d(K)(P),P;W$58,P,P;w$255,P,P;Q$246,P;Aj	a3;a0:d(K)(V),P;Q$45,P;AC	EQ,U;J	U,I,j;D	j,f;r(K)(f),f;Q$1,F;AC	HI,X;s$48,f;AC	EQ,g;AH	g,X;k	a2;W	U,F,X;Q$19,X;AZ	a1;Q$45,P;A$2,P;A$1,X;v	EQ,P,X,P;W$8,N,X;W$48,f,f;D	X,X;A	f,(K)(X);Q	P,F;n	a7;MVN	U,P;J	F,P,P;J$1,j,U;R	ac;a1:A	c,G;R	a6;a2:A	c,G;R	a6;a3:W$24,N,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn13293(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a5;a4:C	100a,E;C	E,80(K)
Y(Z)
a5:
Y(Z)
a6:T	G,a3;W$8,N,G;D	G,G;A(K)(G),I;W$24,N,F;A E,8a;C H,16a;A I,24a;C F,32a;O ·gcasmFwdFn13303(SB);C 40a,E
A	m+0(FP),G
C	40(G),K;M	K,a5;A	G,K;R	a4;a7:d(K)(V),P;Q$45,P;k	a9;s$1,f;BPL	a8;A	c,G;R	a6;a8:A	c,P;W	f,P,P;A	P,(K)(X);R	aa;a9:AI$63,f,aa;A	c,G;R	a6;aa:A$1,G;R	a6;ab:W$1,P,P;J$1,U,U;A	j,f;ac:D	U,j;d(K)(j),j;W$48,j,j;w$255,j,g;Q$9,g;AP	ad;J	f,f,f;J	f<<2,f,f;w$255,j,j;J	f,j,j;A	j,(K)(X);Q$1,P;k	ab;A	j,f;R	a7;ad:A	c,G;R	a6

TEXT ·Fn11584(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;D	H,K;C(G)(K),K;T	K,a3
A	E,m+0(FP)
C	I,l1+12(FP)
A	·_consts+696(SB),N;C(G)(N),G;Q$0,F;v	NE,F,G,F;C	F,68a;A	c,G;R	a1;a0:C	72a,N;J$1,N,G;A	F,H;A	I,K
C	l1+12(FP),I
C	68a,F;a1:AF$1,I;AC	NE,N;Q	G,I;AC	LE,P;AH	P,N;k	a3;C	H,76a;C	G,72a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,80a;J$28,E,I;w$-8,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a4;A	32(I),F;J$16,E,G;D	G,G;C	80a,K;C	K,(F)(G);J$8,E,G;D	G,G;A	c,(F)(G);D	E,G;A$94489280513,N;A	N,(F)(G);C	76a,G;D	G,N;C(F)(N),N;T	K,a2;J$20,E,P;A	N,H;R	a6;a2:C	E,84a;J	K,E,G;J$20,G,G;D	G,G;r	c,(F)(G);C	68a,H;A	E,F;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn13309(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a4;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I;C	76a,F;J$32,F,F;D	F,G;C(I)(G),I;M	I,a0;a3:
Y(Z)
a4:
Y(Z)
a5:J$1,P,P;a6:D	N,U;d(F)(U),U;A	·_consts+704(SB),j;J	U,j,U;D	U,U;d(F)(U),U;D	P,j;r	U,(F)(j);J$1,N,N;J	K,H,U;Q	U,N;Aj	a5;R	a2

TEXT ·Fn11602(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),G;C	G,68a;W$16,G,F;A	32(E),K;C	F,80(E);Q$3,I;k	a0;D	H,N;AD(K)(N),N;J$2,H,P;D	P,P;d(K)(P),P;A$26980,U;AB	N,U,N;A$101,U;AB	U,P,P;AE	P,N,N;T	N,a2;R	a3;a0:Q$4,I;k	a1;D	H,N;C(K)(N),N;A$1953069157,P;Q	P,N;n	a2;R	a3;a1:Q$5,I;k	a3;D	H,N;C(K)(N),N;J$4,H,P;D	P,P;d(K)(P),P;A$1852796003,U;AB	N,U,N;A$101,U;AB	U,P,P;AE	P,N,N;M	N,a3;a2:D	F,G;C	H,(K)(G);A$2,H;A$9553145,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),G
C	40(G),K;M	K,a4;R	a5;a3:A	·_consts+696(SB),G;C(K)(G),G;A	I,F;A	H,I;A	G,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13311(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a5;a4:
Y(Z)
a5:C	68a,E;C	E,80(G)
Y(Z)

TEXT ·Fn11608(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),P;A	·_consts+712(SB),U;C(P)(U),U;M	U,a4;A	c,K;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l2+16(FP)
A	c,I;A	G,N;A	c,G;A	F,P;A	K,F;A	P,K;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn11537(SB);C 40a,E
A	m+0(FP),P
C	40(P),U;M	U,a3;T	E,a1;A	32(P),H
C	l1+12(FP),I
D	I,F;A$48,G;C	G,(H)(F)
C	l2+16(FP),F
J$12,F,F;D	F,F;C(H)(F),F;J$32,I,G;D	G,G;C	F,(H)(G)
C	l0+8(FP),F
D	F,G;A(H)(G),G;J$8,F,F;D	F,F;C(H)(F),F;J$36,I,K;D	K,K;C	c,(H)(K);J$16,I,K;D	K,K;C	F,(H)(K);J$8,I,F;D	F,F;A	G,(H)(F);J$24,I,F;D	F,F;A	c,(H)(F);J$40,I,I;D	I,I;A	c,(H)(I);A	c,E;R	a2;a1:A$-1,E;a2:
C E,r0+24(FP)
Y(Z)
a3:A	c,E
C E,r0+24(FP)
Y(Z)
a4:J$12,U,j;D	j,j;C(P)(j),j;T	j,a5;D	j,j;d(P)(j),j;Q$1,j;k	a6;a5:J$32,U,U;D	U,U;C(P)(U),U;M	U,a4;A	c,K;R	a0;a6:A	U,K;R	a0

TEXT ·Fn11660(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;A	·_consts+720(SB),F;C(I)(F),F;J$4,F,G;D	G,G;C(I)(G),G;D	F,K;C(I)(K),N;W	N,G,P;Q$32,P;Aj	a0;J$32,N,F;C	F,(I)(K);R	a1;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,68a;W	F,G,I;Q$48,I;A$48,F;v	LS,F,I,H;C	H,64a;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;A	32(I),I;J$8,E,H;D	H,H;C	68a,F;C	F,(I)(H);A	·_consts+720(SB),H;C	E,(I)(H);J$4,E,H;D	H,H;C	64a,F;J	F,E,F;C	F,(I)(H);D	E,H;J$48,E,F;C	F,(I)(H);J$16,E,N
C	l0+8(FP),H
a1:J$2,N,F;D	F,F;AJ	c,(I)(F);D	N,F;AJ	H,(I)(F);J$8,N,H;D	H,H;C	c,(I)(H);A	·_consts+728(SB),H;C(I)(H),H;J$4,N,F;D	F,F;C	H,(I)(F);A	N,E
C E,r0+16(FP)
Y(Z)
a2:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn11681(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
r(E),AO;T	K,a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	K,l4+24(FP)
A	32(E),N;J$12,I,P;A	c,I;R	a2;a0:
Y(Z)
a1:A	32(E),U;C	76a,j;J$4,j,P
C	l0+8(FP),H
C	l2+16(FP),F
C	l3+20(FP),G
A	U,N;A	K,I
C	l4+24(FP),K
a2:C	I,72a;C	P,76a;T	I,a6;D	H,U;A	U,80a;C(N)(U),j;M	j,a3;A$2,f;R	a4;a3:J$16,j,V;D	V,V;C(N)(V),V;J$2,V,f;J$4,H,X;D	X,X;C(N)(X),X;Q	f,X;AP	a5;a4:C	f,68a;A	f,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13743(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a7;A	32(E),N;A	80a,K;C(N)(K),j;J$16,j,P;D	P,P;C(N)(P),V
C	l0+8(FP),H
C	72a,I
C	l2+16(FP),F
C	l3+20(FP),G
C	76a,P;A	K,U;C	68a,f
C	l4+24(FP),K
a5:J	V,j,j;J$20,j,j;D	j,j;A$8236,V;AJ	V,(N)(j);C(N)(U),U;J$16,U,U;D	U,U;C	f,(N)(U);a6:D	P,K;C(N)(K),I;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11674(SB)
A	m+0(FP),E
C	40(E),K;M	K,a7;C	72a,K;J$1,K,K
C	l4+24(FP),N
Q	K,N;k	a1;R	a0;a7:
Y(Z)

TEXT ·Fn11923(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;C	80(E),K;W$32,K,N;C	N,80(E);J$8,I,P;D	P,P;C(G)(P),P;Q$1,P;n	a0;A$-1,H;R	a5;a0:
A	E,m+0(FP)
A	·_consts+736(SB),P;C(G)(P),P;Q	N,P;Aj	a1;A E,8a;O ·gcasmFwdFn11863(SB)
A	m+0(FP),H
C	40(H),H;M	H,a3;O Hp24(SB);R	a6;a1:
C	H,l0+8(FP)
C	F,l2+16(FP)
C	K,76a;A	·_consts+744(SB),F;J$12,I,N;D	N,N;C(G)(N),I;C	I,80a;W$24,K,H;C	H,84a;C(G)(F),F;C	F,72a;A E,8a;S(H,I),16a;O ·gcasmFwdFn11891(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;C	72a,H;C	84a,I;C	80a,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11892(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3
C	l2+16(FP),K
Q$18,K;k	a2
C	l0+8(FP),H
A$52,I;C	84a,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11887(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a3;A	K,E;C	76a,K;A	c,H;R	a5;a2:
C	l0+8(FP),H
A$51,I;C	84a,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11887(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;T	N,a4;a3:A	c,E
C E,r0+24(FP)
Y(Z)
a4:A	32(K),H;J$16,E,I;D	I,I
C	l2+16(FP),F
C	F,(H)(I);A	K,E;C	76a,K;A	c,H;a5:C	K,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a6:R	a6

TEXT ·Fn12057(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),K;C	80(E),N;W$16,N,P;C	P,80(E);J$28,H,P;D	P,P;C(K)(P),U;J$8,I,j;D	j,j;d(K)(j),j;D	U,V;C	j,f;w$31,f,f;At	f,V,V;AI$0,V,a0;A$1,H;R	a6;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	N,76a;AH$29360128,U;n	a2;Q$8,j;k	a2
C	F,l2+16(FP)
A	P,80a;J$20,H,G;D	G,G;C(K)(G),G;D	I,P;C(K)(P),P;J$16,P,P;D	P,P;C(K)(P),F;J$24,H,P;D	P,P;A(K)(P),P;W$8,N,U;D	U,U;A	P,(K)(U);W$8,N,I;A	G,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn12058(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a4;T	E,a1;A	G,E;C	76a,N;A$1,H;R	a6;a1:A	32(G),K;A	80a,N;C(K)(N),U;A	G,E
C	l1+12(FP),I
C	l2+16(FP),F
a2:A	U,H;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn12049(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a4;T	E,a3;A	K,E;C	76a,N;A$1,H;R	a6;a3:A	K,E
C	l0+8(FP),H
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn12059(SB)
A	m+0(FP),F
C	40(F),G;T	G,a5;a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:A	F,E;C	76a,N;A	c,H;a6:C	N,80(E);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn12066(SB),$80-8
L
A m+0(FP),E
A	32(E),G;C	80(E),K;W$16,K,F;C	F,80(E);A	·_consts+176(SB),N;C(G)(N),N;M	N,a6;C	K,68a;A	·_consts+712(SB),N;C(G)(N),N;D	N,N;C(G)(N),N;J$24,N,P;D	P,P;d(G)(P),P;Q$92,P;AP	a0;Q$84,P;n	a3;W$85,P,U;Q$1,U;Aa	a1;Q$87,P;n	a3;A$8541905,N;R	a4;a0:Q$93,P;n	a3;W$94,P,U;Q$1,U;AP	a2;a1:O Hp24(SB);R	a7;a2:Q$96,P;n	a3;A$8541857,N;R	a4;a3:J$16,N,N;D	N,N;C(G)(N),N;A	·_consts+752(SB),P;J	N<<2,P,N;D	N,N;C(G)(N),N;a4:
A	E,m+0(FP)
D	F,K;C	N,(G)(K);A	c,H;A$8635152,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;A	G,E;C	68a,K;R	a6;a5:
Y(Z)
a6:C	K,80(E)
Y(Z)
a7:R	a7

TEXT ·Fn1212(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;J$28,H,P;D	P,P;C(N)(P),P;Q$1,P;k	a1;A	·_consts+96(SB),P;J$56,H,U;D	U,U;d(N)(U),U;J$48,H,j;C(N)(P),P;Q$8,U;k	a5;T	P,a4;D	j,U;C(N)(U),U;J$16,U,U;D	U,U;C(N)(U),U;Q	P,U;n	a4;J$16,P,V;D	V,V;d(N)(V),V;AI$0,V,a7;J$312,U,V;D	V,V;C(N)(V),V;T	V,a0;J$328,U,U;D	U,U;C(N)(U),U;W$1,V,V;R	aa;a0:A	c,V;R	a8;a1:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a2;A$1,H;A	c,I;A	c,F;A	c,G;A	c,K;R	a3;a2:
Y(Z)
a3:A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;M	N,a2;a4:
Y(Z)
a5:M	P,a6;A$9,H;A$1,I;A	c,F;A$18,G;A	j,K;R	a3;a6:J$4,P,P;D	P,P;C(N)(P),N;J$20,N,F;A$3,H;A$1,I;A	c,G;A	j,K;R	a3;a7:J$8,U,U;D	U,U;C(N)(U),U;Q	P,U;AC	EQ,V;n	a8;M	U,a7;a8:M	V,a4;R	a5;a9:J$4,U,U;W$1,V,V;aa:D	U,f;C(N)(f),f;Q	P,f;AC	EQ,f;n	ab;M	V,a9;A	f,V;R	a8;ab:A	f,V;R	a8

TEXT ·Fn12134(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;D	H,K;A	K,80a;C	I,(G)(K);J$12,I,K;D	K,K;C(G)(K),K;J$4,I,N;D	N,N;A	N,72a;C(G)(N),N;J$8,I,P;D	P,P;A	P,64a;C(G)(P),G;J	H,K,K;J	H,N,I;J	H,G,F;A	K,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13664(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a1;A	32(E),I;A	72a,F;C(I)(F),F
C	l0+8(FP),G
J	G,F,F;J$9,F,K;D	K,K;d(I)(K),K;T	K,a0;D	F,F;C(I)(F),K;D	K,K;C(I)(K),N;W$1,N,P;C	P,(I)(K);Q$1,N;k	a0;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),I;M	I,a1;A	32(E),I
C	l0+8(FP),G
a0:A	64a,F;C(I)(F),F;J	G,F,F;J$9,F,G;D	G,G;d(I)(G),G;T	G,a3;D	F,F;C(I)(F),G;D	G,G;C(I)(G),K;W$1,K,N;C	N,(I)(G);Q$1,K;k	a3;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:A	32(I),I;a3:A	80a,H;C(I)(H),H;J$28,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12179(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;D	H,K;A	K,80a;C	I,(G)(K);J$12,I,K;D	K,K;C(G)(K),K;J$4,I,N;D	N,N;A	N,72a;C(G)(N),N;J$8,I,P;D	P,P;A	P,64a;C(G)(P),G;J	H,K,K;J	H,N,I;J	H,G,F;A	K,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13662(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a1;A	32(E),I;A	72a,F;C(I)(F),F
C	l0+8(FP),G
J	G,F,F;J$9,F,K;D	K,K;d(I)(K),K;T	K,a0;D	F,F;C(I)(F),K;D	K,K;C(I)(K),N;W$1,N,P;C	P,(I)(K);Q$1,N;k	a0;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),I;M	I,a1;A	32(E),I
C	l0+8(FP),G
a0:A	64a,F;C(I)(F),F;J	G,F,F;J$9,F,G;D	G,G;d(I)(G),G;T	G,a3;D	F,F;C(I)(F),G;D	G,G;C(I)(G),K;W$1,K,N;C	N,(I)(G);Q$1,K;k	a3;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:A	32(I),I;a3:A	80a,H;C(I)(H),H;J$28,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12192(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;D	H,K;A	K,80a;C	I,(G)(K);J$12,I,K;D	K,K;C(G)(K),K;J$4,I,N;D	N,N;A	N,72a;C(G)(N),N;J$8,I,P;D	P,P;A	P,64a;C(G)(P),G;J	H,K,K;J	H,N,I;J	H,G,F;A	K,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13667(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a1;A	32(E),I;A	72a,F;C(I)(F),F
C	l0+8(FP),G
J	G,F,F;J$9,F,K;D	K,K;d(I)(K),K;T	K,a0;D	F,F;C(I)(F),K;D	K,K;C(I)(K),N;W$1,N,P;C	P,(I)(K);Q$1,N;k	a0;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),I;M	I,a1;A	32(E),I
C	l0+8(FP),G
a0:A	64a,F;C(I)(F),F;J	G,F,F;J$9,F,G;D	G,G;d(I)(G),G;T	G,a3;D	F,F;C(I)(F),G;D	G,G;C(I)(G),K;W$1,K,N;C	N,(I)(G);Q$1,K;k	a3;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:A	32(I),I;a3:A	80a,H;C(I)(H),H;J$28,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12376(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$12,I,G;D	G,G;C(F)(G),G;J$4,I,K;D	K,K;C(F)(K),K;J	H,K,K;D	K,N;J$8,K,P;D	P,P;d(F)(P),P;J	H,G,G;C(F)(N),U;Q$10,P;k	a2;J$8,U,K;D	K,K;A(F)(K),K;J$16,U,P;D	P,P;C(F)(P),P;J$8,G,U;D	U,U;C	P,(F)(U);D	G,P;A	K,(F)(P);C(F)(N),K;D	K,K;C(F)(K),U;W$1,U,j;C	j,(F)(K);Q$1,U;n	a0;J$9,G,H;D	H,H;d(F)(H),H;T	H,a3;C(F)(P),H;D	H,H;C(F)(H),G;J$1,G,G;C	G,(F)(H);R	a3;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C(F)(N),H;A E,8a;C H,16a;O ·gcasmFwdFn11458(SB)
A	m+0(FP),I
C	40(I),I;M	I,a1
C	l1+12(FP),I
R	a3;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:J$4,K,H;D	H,H;A(F)(H),H;J$4,G,K;D	K,K;A	H,(F)(K);D	G,H;C	U,(F)(H);a3:J$28,I,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12398(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;D	H,P;A	P,96a;C	I,(N)(P);J$4,I,U;D	U,U;J$8,I,j;D	j,j;C(N)(j),j;J	H,j,V;J$8,V,f;D	f,f;d(N)(f),f;C(N)(U),U;M	f,a0
C	I,l1+12(FP)
C	U,84a;A	H,I;A	j,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn12090(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),N
C	l0+8(FP),H
C	l1+12(FP),I
A	96a,P;C	84a,U;A$28089048,V;a0:J$32,I,j;D	j,j;A	j,88a;C(N)(j),f;J	H,f,f;J$8,f,X;D	X,X;d(N)(X),X;Q$12,X;k	a1;D	f,X;C(N)(X),f;a1:J	H,U,N;A	f,F;A	I,G;A	H,K;A	N,H;A	V,I;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn12382(SB)
A	m+0(FP),E
C	40(E),N;M	N,a3;A	32(E),I;A	88a,F;C(I)(F),F
C	l0+8(FP),G
J	G,F,F;J$9,F,G;D	G,G;d(I)(G),G;T	G,a2;D	F,F;C(I)(F),G;D	G,G;C(I)(G),K;W$1,K,N;C	N,(I)(G);Q$1,K;k	a2;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),I;a2:A	96a,H;C(I)(H),H;J$56,H,E
C E,r0+16(FP)
Y(Z)
a3:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12410(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$4,I,G;D	G,G;C(F)(G),G;J	H,G,G;J$8,G,K;D	K,K;d(F)(K),K;Q$12,K;k	a0;D	G,N;C(F)(N),G;J$8,G,N;D	N,N;d(F)(N),K;a0:w$255,K,K;Q$4,K;k	a3;D	G,K;A(F)(K),N;W$1,N,P;s	P,N;AZ	a1;J$8,G,G;D	G,G;A$5,N;C	N,(F)(G);A$-4332462841530417152,P;R	a2;a1:J$8,G,G;D	G,G;C(F)(G),G;A	G,N;a2:A	P,(F)(K);J$12,I,G;D	G,G;C(F)(G),G;J	H,G,H;J$8,H,G;D	G,G;C	N,(F)(G);At$32,P,G;J$4,H,K;D	K,K;C	G,(F)(K);D	H,H;C	P,(F)(H);J$28,I,E
C E,r0+16(FP)
Y(Z)
a3:
A	E,m+0(FP)
A E,8a;S(H,I),16a;O ·gcasmFwdFn12409(SB);C 24a,E
A	m+0(FP),F
C	40(F),F;T	F,a4;A	c,E
C E,r0+16(FP)
Y(Z)
a4:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12462(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$4,I,G;D	G,G;C(F)(G),G;J$8,I,K;D	K,K;C(F)(K),N;J	H,N,N;J$8,N,P;D	P,P;d(F)(P),P;J	H,G,G;Q$6,P;k	a0;J$16,I,H;D	H,H;C(F)(H),H;D	N,K;C(F)(K),K;J	H<<2,G,H;D	H,H;C	K,(F)(H);R	a4;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	G,68a;A	K,80a;D	H,G;A	G,72a;C	I,(F)(G);A	N,H;A E,8a;C H,16a;O ·gcasmFwdFn13655(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a1;A	32(I),F
C	l1+12(FP),G
J$16,G,G;D	G,G;C(F)(G),G;C	68a,K;J	G<<2,K,G;D	G,G;C	E,(F)(G);A	80a,G;C(F)(G),G
C	l0+8(FP),K
J	K,G,G;J$9,G,K;D	K,K;d(F)(K),K;T	K,a3;D	G,G;C(F)(G),K;D	K,K;C(F)(K),N;W$1,N,P;C	P,(F)(K);Q$1,N;k	a3;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:A	32(I),F;a3:A	72a,H;C(F)(H),I;a4:J$28,I,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12513(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;D	H,G;A	G,80a;C	I,(F)(G);J$12,I,G;D	G,G;A	G,72a;J$16,I,I;D	I,I;A	I,64a;C(F)(I),I;AQ$2,I,$30,H;C(F)(G),I;C	I,56a;A E,8a;C H,16a;O ·gcasmFwdFn13257(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a4;A	32(I),F;C	56a,G
C	l0+8(FP),K
J	K,G,G;J$8,G,N;D	N,N;A$775,P;C	P,(F)(N);D	G,G;C	E,(F)(G);A	64a,G;d(F)(G),G;AI$1,G,a0;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn13265(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),F;A	E,I
C	l0+8(FP),K
a0:A	80a,G
C	l1+12(FP),N
C	N,(F)(G);A	72a,G;C(F)(G),G;J	K,G,G;D	G,G;C(F)(G),H;J$4,N,G;D	G,G;C(F)(G),F;J	K,F,F;C	F,60a;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;T	E,a1;A	32(F),H;R	a6;a1:A	F,E;A E,8a;O ·gcasmFwdFn12079(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A	32(E),I;C	60a,F;J$9,F,G;D	G,G;d(I)(G),G;M	G,a2;A	I,H;R	a6;a2:D	F,F;C(I)(F),G;D	G,G;C(I)(G),K;W$1,K,N;C	N,(I)(G);Q$1,K;n	a3;A	I,H;R	a6;a3:C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:A	32(I),H;a6:A	80a,I;C(H)(I),H;J$28,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12734(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$4,I,G;D	G,G;C(F)(G),G;J	G,H,G;D	G,K;A(F)(K),K;J$4,H,N;D	N,N;C(F)(N),N;J$12,I,P;D	P,P;C(F)(P),P;J	P,N,N;J$8,G,G;J$8,N,P;D	P,P;D	N,N;D	G,G;C(F)(G),U;C	U,(F)(P);A	K,(F)(N);d(F)(G),G;Q$10,G;n	a0
A	E,m+0(FP)
A	P,80a;A	N,72a;D	H,H;A	H,64a;C	I,(F)(H);A E,8a;O ·gcasmFwdFn11437(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a1;A	32(H),G;D	E,K;A$111669149697,N;A	N,(G)(K);A	72a,K;A(G)(K),N;A	80a,P;C(G)(P),U;J$24,E,j;D	j,j;C	c,(G)(j);J$16,E,j;D	j,j;C	U,(G)(j);J$8,E,U;D	U,U;A	N,(G)(U);A$778,N;C	N,(G)(P);C	E,(G)(K);A	H,E;A$8,H;A$8990083,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),G
C	40(G),K;M	K,a1;A	32(G),H;A	64a,F;C(H)(F),I;a0:J$28,I,E
C E,r0+16(FP)
Y(Z)
a1:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12755(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;D	H,K;A	K,80a;C	I,(G)(K);J$8,I,N;D	N,N;A	N,72a;C(G)(N),P;J	H,P,P;J$8,P,U;D	U,U;d(G)(U),U;Q$6,U;n	a0;A	c,H;A$8850268,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),E
C	40(E),G;M	G,a2;A	32(E),I;A	72a,F;C(I)(F),F
C	l0+8(FP),G
J	G,F,F;J$9,F,G;D	G,G;d(I)(G),G;T	G,a4;D	F,G;C(I)(G),G;D	G,G;C(I)(G),K;W$1,K,N;C	N,(I)(G);Q$1,K;n	a1;R	a4;a0:J$4,I,F;D	F,F;C(G)(F),H;A	P,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn12754(SB)
A	m+0(FP),E
C	40(E),F;M	F,a2;A	32(E),I;A	72a,F;C(I)(F),F
C	l0+8(FP),G
J	G,F,F;J$9,F,G;D	G,G;d(I)(G),G;T	G,a4;D	F,G;C(I)(G),G;D	G,G;C(I)(G),K;W$1,K,N;C	N,(I)(G);Q$1,K;k	a4;a1:D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;T	F,a3;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	32(I),I;a4:A	80a,H;C(I)(H),E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12801(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$4,H,G;D	G,G;C(F)(G),G;J$12,I,K;D	K,K;C(F)(K),K;J$4,I,N;D	N,N;C(F)(N),N;J	N,H,N;D	N,P;J$8,N,U;D	U,U;d(F)(U),U;J	K,G,G;C(F)(P),H;Q$10,U;k	a2;J$8,H,K;D	K,K;A(F)(K),K;J$16,H,N;D	N,N;C(F)(N),N;J$8,G,P;D	P,P;C	N,(F)(P);D	G,N;A	K,(F)(N);D	H,K;C(F)(K),P;W$1,P,U;C	U,(F)(K);Q$1,P;n	a0;J$9,G,H;D	H,H;d(F)(H),H;T	H,a3;C(F)(N),H;D	H,H;C(F)(H),G;J$1,G,G;C	G,(F)(H);R	a3;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
A E,8a;C H,16a;O ·gcasmFwdFn11458(SB)
A	m+0(FP),I
C	40(I),I;M	I,a1
C	l1+12(FP),I
R	a3;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:J$4,N,K;D	K,K;A(F)(K),K;J$4,G,N;D	N,N;A	K,(F)(N);D	G,G;C	H,(F)(G);a3:J$28,I,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1282(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	a7;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C	G,68a;A	32(E),K;W$16,G,F;C	F,80(E);J$28,H,N;D	N,N;C(K)(N),H;A	·_consts+104(SB),N;C(K)(N),N;W$12,G,P;D	P,P;C	N,(K)(P);D	F,N;W$4,G,G;C	G,(K)(N);A$9242667,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a3;AF$1,E;n	a4;A	32(G),K;C	68a,N;W$4,N,P;D	P,P;C(K)(P),P;D	P,P;C(K)(P),P;W$8,P,P;D	P,P;C(K)(P),H;T	H,a2;J$44,H,F;D	F,F;C(K)(F),F;J$44,F,F;D	F,F;C(K)(F),F;u	56(G),(K,P);s	P,F;AA	a6;J	F<<4,K,F;u(F),(E,t);A	Ty3(SB),F;s	F,E;k	a5;A(t),I;A	G,E;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),H;M	E,a1
C	l1+12(FP),E
J$8,E,E;D	E,E;A$3,F;C	F,(H)(E);A	I,G;R	a4;a1:
C	l1+12(FP),E
J$8,E,E;D	E,E;A$2,F;C	F,(H)(E);A	I,G;R	a4;a2:A	G,E;A	c,H;A$9049024,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;T	K,a4;a3:
Y(Z)
a4:C	68a,E;C	E,80(G)
Y(Z)
a5:A	F,H;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn12828(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$4,I,G;D	G,G;C(F)(G),G;J	G,H,G;J$8,G,K;D	K,K;d(F)(K),K;Q$7,K;n	a3;D	H,K;C	I,(F)(K);J$12,G,I;D	I,I;C(F)(I),I;AF$1,I;n	a8;A	·_consts+760(SB),K;C(F)(K),K;Ah$2,I,N;J	N<<1,N,N;J	N,K,K;D	K,P;C(F)(P),U;W$1,U,j;AF$3,j;AP	a0;J$10,U,U;D	U,U;d(F)(U),j;Q$255,j;n	a0;W$1,j,j;r	j,(F)(U);a0:C	c,(F)(P);J$8,K,K;D	K,K;C(F)(K),K;Q	I,K;n	a1;C	G,44a;C	N,52a;C	I,48a;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn13277(SB)
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),H
C	48a,I;C	44a,G;C	52a,N;a1:A	·_consts+768(SB),K;C(F)(K),P;W$1,P,P;Q	P,I;k	a8;T	I,a2;A	·_consts+760(SB),P;C(F)(P),P;J	N,P,N;W$12,N,N;R	ac;a2:A	c,I;R	aa;a3:J$9,G,K;D	K,K;d(F)(K),K;T	K,a7;D	G,K;C(F)(K),K;D	K,K;C(F)(K),N;W$1,N,P;C	P,(F)(K);Q$1,N;k	a7;D	H,K;C	I,(F)(K);a4:D	G,I;C(F)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;M	F,a5;A	32(I),H;R	a6;a5:A	c,E
C E,r0+16(FP)
Y(Z)
a6:
C	l0+8(FP),F
D	F,F;C(H)(F),I;a7:J$28,I,E
C E,r0+16(FP)
Y(Z)
a8:J$9,G,I;D	I,I;d(F)(I),I;M	I,a9;A	F,H;R	a6;a9:D	G,I;C(F)(I),I;D	I,I;C(F)(I),K;W$1,K,N;C	N,(F)(I);Q$1,K;n	a4;A	F,H;R	a6;aa:C	I,(F)(K);R	a8;ab:W$1,I,I;W$12,N,N;ac:D	N,P;C(F)(P),P;M	P,aa;Q$1,I;k	ab;A	c,I;R	aa

TEXT ·Fn12881(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$40,H,K;D	K,K;C(G)(K),N;J$16,I,P;D	P,P;C(G)(P),U;J	N,U,N;D	N,N;C(G)(N),N;M	N,a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
A	K,112a;A	P,104a;A	·_consts+776(SB),N;C(G)(N),N;J$4,I,U;D	U,U;C(G)(U),U;D	U,U;C(G)(U),F;J$16,N,U;D	U,U;C(G)(U),U;J$12,N,N;D	N,N;C(G)(N),N;J$8,F,j;D	j,j;A(G)(j),j;AE	j,N,N;J	N<<2,U,N;D	N,N;C(G)(N),N;AF$1,N;n	a0;J	U,N,N;J$24,N,V;D	V,V;C(G)(V),V;Q	F,V;n	a2;C	F,84a;C	U,76a;A	j,88a;R	a8;a0:A	c,N;R	a2;a1:J$12,I,F;D	F,F;C(G)(F),F;J	F,H,H;D	H,H;C	N,(G)(H);J$28,I,E
C E,r0+16(FP)
Y(Z)
a2:D	N,N;C(G)(N),N;J$16,N,U;D	U,U;d(G)(U),U;AL$3,U,a7;D	H,U;A	U,96a;C	I,(G)(U);J$26,I,j;D	j,j;d(G)(j),j;Q$1,j;k	a3;J$8,I,j;D	j,j;C(G)(j),j;D	j,j;C(G)(j),G;R	a4;a3:A	c,G;a4:A	N,H;A	G,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13379(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;A	32(G),H;A	·_consts+176(SB),I;C(H)(I),I;M	I,a5
C	l1+12(FP),I
A	112a,K;A	104a,P;A	H,G;A	E,N
C	l0+8(FP),H
R	a7;a5:A	96a,I;C(H)(I),E
C E,r0+16(FP)
Y(Z)
a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:C(G)(K),F;C(G)(P),K;J	F,K,F;D	F,F;C	N,(G)(F);R	a1;a8:J$16,N,f;D	f,f;A(G)(f),f;s	j,f;k	a9;T	V,a9;J$16,V,f;D	f,f;C(G)(f),f;J$16,F,X;D	X,X;C(G)(X),X;Q	f,X;k	a9;C	N,80a;J$20,V,H;J$20,F,I;A	f,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),K;T	E,ab;A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
C	84a,F;C	80a,N;A	104a,P;C	76a,U;A	88a,j;A	K,G;A	112a,K;a9:J$12,N,N;D	N,N;C(G)(N),N;AF$1,N;n	aa;J	U,N,N;J$24,N,V;D	V,V;C(G)(V),V;Q	F,V;k	a8;R	a2;aa:A	c,N;R	a2;ab:A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
C	84a,F;A	104a,P;A	K,G;C	80a,N;A	112a,K;R	a2

TEXT ·Fn12903(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$4,I,G;D	G,G;C(F)(G),G;J	G,H,G;J$9,G,K;D	K,K;d(F)(K),K;T	K,a4
A	E,m+0(FP)
J$8,G,K;D	K,K;C	c,(F)(K);D	G,G;C(F)(G),G;D	H,K;A	K,48a;C	I,(F)(K);D	G,I;C(F)(I),N;W$1,N,P;C	P,(F)(I);Q$1,N;n	a2;J$4,G,I;D	I,I;C(F)(I),I;Q$26,I;k	a0;J$17,G,I;D	I,I;d(F)(I),I;AI$1,I,a1;J$8,G,N;D	N,N;C(F)(N),G;J$4,G,N;D	N,N;C(F)(N),I;a0:A$-1008,N;AH	N,I;k	a1;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),F;A	48a,K;a1:C(F)(K),I;R	a5;a2:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),H;A	48a,F;C(H)(F),I;R	a5;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:J$8,G,H;D	H,H;C	c,(F)(H);a5:J$28,I,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12915(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$4,I,G;D	G,G;C(F)(G),G;D	H,K;A	K,64a;C	I,(F)(K);J	H,G,I;J$12,I,G;D	G,G;C(F)(G),G;AF$1,G;n	a0;J$12,H,N;D	N,N;C(F)(N),N;J$68,N,N;D	N,N;C(F)(N),N;Ah$5,G,P;W	G<<2,P,G;J	N,G,G;J$26,G,N;D	N,N;d(F)(N),N;AH$6,N;n	a0;C	I,52a;J$8,G,I;D	I,I;C(F)(I),I;J	H,I,H;C	H,48a;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;A	32(E),F;C	48a,I;J$8,I,I;D	I,I;A$1,G;C	G,(F)(I);C	52a,I;A	64a,K;a0:D	I,I;C(F)(I),H;T	H,a5;A	I,56a;D	H,G;C(F)(G),N;W$1,N,P;C	P,(F)(G);Q$1,N;n	a1;J$4,H,G;D	G,G;C(F)(G),G;A$-1008,N;AH	N,G;k	a4;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),I
C	40(I),F;M	F,a2;A	32(I),F;A	56a,I;A	64a,K;R	a4;a1:A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),I
C	40(I),F;T	F,a3;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	32(I),F;A	56a,I;A	64a,K;a4:C	c,(F)(I);a5:C(F)(K),H;J$28,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn12958(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;D	H,K;A	K,80a;C	I,(G)(K);J$12,I,K;D	K,K;C(G)(K),K;J$4,I,N;D	N,N;A	N,72a;C(G)(N),N;J$8,I,P;D	P,P;A	P,64a;C(G)(P),G;J	H,K,K;J	H,N,I;J	H,G,F;A	K,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13684(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a1;A	32(E),I;A	72a,F;C(I)(F),F
C	l0+8(FP),G
J	G,F,F;J$9,F,K;D	K,K;d(I)(K),K;T	K,a0;D	F,F;C(I)(F),K;D	K,K;C(I)(K),N;W$1,N,P;C	P,(I)(K);Q$1,N;k	a0;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),E
C	40(E),I;M	I,a1;A	32(E),I
C	l0+8(FP),G
a0:A	64a,F;C(I)(F),F;J	G,F,F;J$9,F,G;D	G,G;d(I)(G),G;T	G,a3;D	F,F;C(I)(F),G;D	G,G;C(I)(G),K;W$1,K,N;C	N,(I)(G);Q$1,K;k	a3;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:A	32(I),I;a3:A	80a,H;C(I)(H),H;J$28,H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn130(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	F,56a;W$16,F,G;W$1,I,K;A	32(E),N;C	G,80(E);Q$4,K;Aj	a0;M	I,a5;J$16,H,G;D	G,G;C(N)(G),G;J$268,G,G;D	G,G;C(N)(G),G;M	G,a1;a0:
C	H,l0+8(FP)
A E,8a;C H,16a;O ·gcasmFwdFn13540(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a6;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn13279(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a6;A	32(I),F
C	l0+8(FP),G
W$8,G,H;D	H,G;C(F)(G),F;T	F,a8;C	E,60a;A	E,F;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn205(SB)
A	m+0(FP),F
C	40(F),G;M	G,a6;A	F,I;C	60a,E;R	a8;a1:W$4,F,G;D	G,G;A	G,64a;C	c,(N)(G);W$4,F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn13543(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a6;M	E,a2;A	F,I;R	a8;a2:A	32(F),H;A	64a,I;C(H)(I),I;T	I,a3;A	F,I;R	a8;a3:J$4,E,I;D	I,I;d(H)(I),I;AI$6,I,a4;A	F,I;R	a8;a4:D	E,I;C(H)(I),G;J$1,G,G;C	G,(H)(I);A	F,I;R	a8;a5:A E,8a;S(H,I),16a;O ·gcasmFwdFn13591(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;T	G,a7;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A	F,I;a8:C	56a,H;C	H,80(I)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn13208(SB),$80-8
L
A m+0(FP),E
A	32(E),G;A	·_consts+784(SB),K;C(G)(K),K;A$1073741824,N;Q	N,K;Aj	a0;A	·_consts+800(SB),P;d(G)(P),P;AI$0,P,a1;a0:A	·_consts+792(SB),F;C(G)(F),H;J$131072,K,F;J	K,K,G;Q$131072,K;v	LO,G,F,F;Q	N,F;A$1073741824,G;v	HS,G,F,F;C	F,68a;Ah$2,F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11469(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;A	32(F),H;A	·_consts+784(SB),I;C	68a,F;C	F,(H)(I);A	·_consts+792(SB),I;C	E,(H)(I)
Y(Z)
a1:A$2,H;A$9825061,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),G
C	40(G),K;T	K,a3;a2:
Y(Z)
a3:A	32(G),E;A	·_consts+800(SB),H;A$1,I;r	I,(E)(H);A	·_consts+808(SB),H;A$257,I;AJ	I,(E)(H)
Y(Z)

TEXT ·Fn13400(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
W$270,I,K;A	32(E),N;Q$3,K;Aj	a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
J$28,G,I;A	·_consts+816(SB),K;d(N)(K),K;w$-8,I,I;Q$1,K;k	a0;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn11413(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a1;A	32(I),G;A$150,H;R	a3;a0:A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:
Y(Z)
a2:A	32(I),G;A$22,H;a3:J$16,E,K;D	K,K
C	l3+20(FP),F
C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);J$4,E,K;D	K,K;C	H,(G)(K);D	E,K;A$1,N;C	N,(G)(K);T	F,a4;A	G,80a;C	E,76a;J$20,E,H;A	I,E
C	l2+16(FP),I
A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	76a,E
C	l3+20(FP),F
A	80a,G;a4:
C	l0+8(FP),H
D	H,I;C	E,(G)(I);J	E,F,E;J$20,E,E;D	E,E;r	c,(G)(E);J$8,H,E;D	E,E;A$262,H;C	H,(G)(E)
Y(Z)
a5:J$8,H,E;D	E,E;A$273,H;W	I,H,H;C	H,(N)(E)
Y(Z)

TEXT ·Fn13501(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;Ar	a3
A	E,m+0(FP)
C	F,68a;A	32(E),G;W$32,F,K;C	K,80(E);D	H,K;C(G)(K),N;T	N,a2;J$16,H,N;D	N,N;C(G)(N),P;AL$31,P,a6;A(G)(N),P;A$4294967295,U;A	U,(G)(N);W$8,F,N;D	N,N;A	P,(G)(N);J$8,H,N;D	N,N;A(G)(N),N;W$16,F,U;D	U,U;A	N,(G)(U);A(G)(K),K;W$24,F,N;D	N,N;A	K,(G)(N);A	·_consts+824(SB),K;d(G)(K),K;C	P,N;AL$2,K,a0;u	·_consts+832(SB),(K,U);C(G)(K),K;C(G)(U),U;AE	P,U,P;J	P<<2,K,P;D	P,P;C(G)(P),P;AF$1,P;k	ab;A	c,K;R	aa;a0:A	·_consts+848(SB),K;D(G)(K),K;s	N,K;Aa	a1;A	·_consts+832(SB),K;C(G)(K),K;J	P<<4,K,K;J$8,K,N;D	N,N;d(G)(N),N;M	N,aa;a1:A	c,H;R	a7;a2:J$8,H,F;D	F,F;A(G)(F),I;A$28089512,H;A E,8a;C H,16a;A I,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),F
C	40(F),G;M	G,a5;A	F,E;C	68a,F;R	a6;a3:O Hp24(SB);a4:AU$0;R	a4;a5:
Y(Z)
a6:C	F,80(E)
Y(Z)
a7:D	H,K;C(G)(K),K;D	K,K;C(G)(K),G;T	G,a6;u	56(E),(K,N);s	N,G;AA	a9;J	G<<4,K,G;u(G),(G,t);A	Ty4(SB),H;s	H,G;k	a8;A(t),I;W$24,F,H;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a5;A	I,E;C	68a,F;R	a6;a8:A	G,E;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	K,H;R	a7;ab:J	K,P,P;J$16,P,U;D	U,U;A(G)(U),U;s	U,N;k	ac;J$24,P,U;D	U,U;C(G)(U),U;T	U,ad;ac:J$12,P,P;D	P,P;C(G)(P),P;AF$1,P;k	ab;A	c,K;R	aa;ad:A	P,H;R	a7

TEXT ·Fn13502(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,88a;W$16,K,N;C	N,92a;C	N,80(E);A	·_consts+856(SB),P;A(G)(P),G;CBZ	G,a0;A$9223372036854775807,P;s	P,G;k	a1;A$1,H;A$8435400,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13872(SB)
A	m+0(FP),G
C	40(G),G;M	G,a2;O Hp24(SB);R	a4;a0:A$1,G;a1:A	G,96a;A E,8a;O ·gcasmFwdFn11436(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a2;A	32(H),G;J$20,E,K;D	K,K
C	l0+8(FP),N
C	N,(G)(K);J$16,E,K;D	K,K
C	l1+12(FP),N
C	N,(G)(K);J$8,E,K;D	K,K;A	96a,I;A	I,(G)(K);D	E,K;A$107374182401,N;A	N,(G)(K);C	88a,K;W$8,K,K;D	K,K;A$265,N;C	N,(G)(K);C	92a,F;D	F,K;C	E,(G)(K);A	H,E;A$28089512,H;A E,8a;C H,16a;A I,24a;C F,32a;O ·gcasmFwdFn13300(SB);C 40a,E
A	m+0(FP),G
C	40(G),K;T	K,a3;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	32(G),H;D	E,I;C(H)(I),E;C	88a,H;C	H,80(G)
C E,r0+16(FP)
Y(Z)
a4:R	a4

TEXT ·Fn13804(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	aa;a0:A	32(E),G;W$32,F,F;C	F,80(E);J$9,H,F;D	F,F;d(G)(F),F;M	F,a1;A	E,I;R	a7;a1:
A	E,m+0(FP)
D	H,F;C(G)(F),F;D	F,K;C(G)(K),N;W$1,N,P;C	P,(G)(K);Q$1,N;k	a2;J$8,H,K;D	K,K;A$1,N;C	N,(G)(K);J$4,F,K;D	K,K;C(G)(K),K;w$15,K,K;A	·_consts+864(SB),N;J	K<<2,N,K;D	K,K;C(G)(K),G;u	56(E),(K,N);s	N,G;AA	a9;J	G<<4,K,G;u(G),(G,t);A	Ty4(SB),H;s	H,G;k	a8;A(t),I;A	F,H;O(I)
A	m+0(FP),I
C	40(I),F;T	F,a7;R	a6;a2:J$4,F,I;D	I,I;C(G)(I),I;Q$26,I;k	a4;J$17,F,I;D	I,I;d(G)(I),I;AL$1,I,a3;A	E,I;R	a7;a3:J$8,F,K;D	K,K;C(G)(K),F;J$4,F,K;D	K,K;C(G)(K),I;a4:A$-1008,G;AH	G,I;n	a5;A	E,I;R	a7;a5:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),I
C	40(I),F;T	F,a7;a6:
Y(Z)
a7:C	80(I),E;J$32,E,E;C	E,80(I)
Y(Z)
a8:A	G,E;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn13808(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	a8;a0:
A	E,m+0(FP)
A	32(E),G;W$32,F,F;C	F,80(E);J$17,H,F;D	F,F;d(G)(F),F;T	F,a3
C	H,l0+8(FP)
J$8,H,F;D	F,F;C(G)(F),F;D	F,K;C(G)(K),N;W$1,N,P;C	P,(G)(K);J$4,F,K;D	K,K;C(G)(K),K;Q$1,N;k	a1;w$15,K,K;A	·_consts+864(SB),N;J	K<<2,N,K;D	K,K;C(G)(K),G;u	56(E),(K,N);s	N,G;AA	a7;J	G<<4,K,G;u(G),(G,t);A	Ty4(SB),K;s	K,G;k	a6;A(t),I;A	F,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a4
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn11458(SB)
A	m+0(FP),I
C	40(I),F;T	F,a5;R	a4;a1:Q$26,K;k	a2;J$17,F,I;D	I,I;d(G)(I),I;AI$1,I,a3;J$8,F,I;D	I,I;C(G)(I),F;J$4,F,I;D	I,I;C(G)(I),K;a2:A$-1008,I;AH	I,K;k	a3;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4
C	l0+8(FP),H
a3:A E,8a;C H,16a;O ·gcasmFwdFn11458(SB)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:
Y(Z)
a5:C	80(I),E;J$32,E,E;C	E,80(I)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn1381(SB),$160-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;A E,8a;O ·gcasmFwdFn15451(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a3;T	E,a2;C	E,104a;A	H,E
C	l0+8(FP),H
A$9362624,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn15466(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3;C	E,64a;C	104a,H;A	E,I;A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn15462(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),F;A	·_consts+112(SB),G;C(F)(G),F;u	56(E),(G,K);s	K,F;AA	ar;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),H;s	H,F;k	aq;A(t),I;C	64a,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),F;C	104a,G;D	G,K;C(F)(K),K;T	K,a1
C	l0+8(FP),I
D	I,K;A	K,144a;d(F)(K),N;T	N,a0;J$1,I,P;A$9440385,H;A$7,U;R	al;a0:A$9440385,H;R	a7;a1:
C	l0+8(FP),H
R	a4;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:C	H,92a
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn13814(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3;T	E,a5;A	F,E;C	104a,H;A E,8a;C H,16a;O ·gcasmFwdFn15450(SB)
A	m+0(FP),I
C	40(I),I;M	I,a3
C	l1+12(FP),E
C E,r0+16(FP)
Y(Z)
a5:A	F,E;C	92a,H
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn10879(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3;Q$0,E
C	l1+12(FP),I
v	NE,I,c,I;a6:C	I,140a;A	F,E;C	104a,H;A E,8a;C H,16a;O ·gcasmFwdFn15450(SB)
A	m+0(FP),I
C	40(I),I;M	I,a3;C	140a,E
C E,r0+16(FP)
Y(Z)
a7:A	c,F;a8:C	H,100a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,132a
A	m+0(FP),E
A	32(E),I;C	100a,F;D	F,F;d(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	132a,I;Q	I,E;n	aa
A	m+0(FP),E
A	32(E),I;A	144a,F;d(I)(F),F;T	F,a9
C	l0+8(FP),G
J$1,G,K;A$9436976,H;A$16,N;R	af;a9:A$9436976,H;R	ab;aa:
C	l0+8(FP),F
J$7,F,H
A	m+0(FP),E
R	a4;ab:A	c,I;ac:C	H,96a;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,124a
A	m+0(FP),E
A	32(E),I;C	96a,F;D	F,F;d(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	124a,I;Q	I,E;A$16,I;v	EQ,I,c,I
C	l0+8(FP),F
J	F,I,I;n	ad
A	m+0(FP),F
R	a6;ad:
A	m+0(FP),E
A	I,H;R	a4;ae:J$1,K,K;W$1,N,N;A	P,H;af:D	H,P;d(I)(P),P;T	P,aj;T	N,ai;Q	P,F;n	ag;C	H,112a;C	P,68a;C	K,76a;C	F,108a;C	N,72a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,128a
A	m+0(FP),E
C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	128a,I;Q	I,E;k	ah
A	m+0(FP),E
A	32(E),I;C	112a,H
C	l0+8(FP),G
C	76a,K;C	72a,N;ag:D	K,F;d(I)(F),F;J$1,H,P;M	F,ae;A	P,H;R	ab;ah:
A	m+0(FP),E
C	108a,I;C	112a,H;R	ac;ai:A	F,I;R	ac;aj:A	F,I;R	ac;ak:J$1,P,P;W$1,U,U;A	j,H;al:D	H,j;d(F)(j),j;T	j,ap;T	U,ao;Q	j,N;n	am;C	H,120a;C	j,80a;C	P,88a;C	N,116a;C	U,84a;A	N,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,136a
A	m+0(FP),E
C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	136a,I;Q	I,E;k	an
A	m+0(FP),E
A	32(E),F;C	120a,H
C	l0+8(FP),I
C	104a,G;A	144a,K;C	88a,P;C	84a,U;am:D	P,N;d(F)(N),N;J$1,H,j;M	N,ak;A	j,H;R	a7;an:
A	m+0(FP),E
C	116a,F;C	120a,H;R	a8;ao:A	N,F;R	a8;ap:A	N,F;R	a8;aq:A	F,E;A	Ty1(SB),I;O	Tsig(SB);ar:O	Tbnd(SB);AU$0

TEXT ·Fn14070(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;AL$31,H,a0;A	32(E),F;A	·_consts+872(SB),G;C(F)(G),G;Q	G,H;Ar	a1;a0:AI$31,H,a3;A$-1,E
C E,r0+16(FP)
Y(Z)
a1:A	·_consts+880(SB),G;C(F)(G),G;T	G,a3;Ah$2,H,K;J	K<<2,K,K;J	K,G,G;D	G,K;C(F)(K),K;AL$31,K,a2;A	K,H;R	a3;a2:J$8,G,G;D	G,G;d(F)(G),G;Q$1,G;n	a6;a3:
A	E,m+0(FP)
u	104(E),(F,G);A	72(F),F;A	H,I;A	E,H;A	G,E;O(F);w$65535,E,F;T	F,a4
A	m+0(FP),H
A	32(H),H;A	·_consts+280(SB),I;Q$76,F;A$8,G;v	EQ,G,F,F;C	F,(H)(I);A$-1,E;R	a5;a4:A	c,E;a5:
C E,r0+16(FP)
Y(Z)
a6:A	·_consts+280(SB),H;A$8,I;C	I,(F)(H);A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1412(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;M	H,a0;A	c,G;R	a2;a0:D	H,G;C(F)(G),G;M	G,a1;A	c,G;R	a2;a1:D	G,G;C(F)(G),G;a2:
A	E,m+0(FP)
T	G,a5;J$8,G,G;D	G,G;C(F)(G),H;T	H,a4
C	I,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;J$28,E,I;w$-8,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a6;A	32(I),G;J$16,E,K;D	K,K;C	76a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a3;C	E,72a;A	G,80a;J$20,E,H;A	I,E;C	68a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	72a,E;C	76a,F;A	80a,G;a3:
C	l1+12(FP),H
J$8,H,I;D	I,I;A$262,K;C	K,(G)(I);D	H,H;C	E,(G)(H);J	F,E,H;J$20,H,H;D	H,H;r	c,(G)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a4:J$8,I,H;D	H,H;A$6,G;C	G,(F)(H);A	·_consts+120(SB),H;C(F)(H),H;D	I,I;C	H,(F)(I);A	c,E
C E,r0+16(FP)
Y(Z)
a5:A$11,H;A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),F;T	F,a7;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1415(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;M	H,a0;A	c,G;R	a2;a0:D	H,G;C(F)(G),G;M	G,a1;A	c,G;R	a2;a1:D	G,G;C(F)(G),G;a2:
A	E,m+0(FP)
T	G,a5;J$52,G,G;D	G,G;C(F)(G),H;T	H,a4
C	I,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;J$28,E,I;w$-8,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a6;A	32(I),G;J$16,E,K;D	K,K;C	76a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a3;C	E,72a;A	G,80a;J$20,E,H;A	I,E;C	68a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	72a,E;C	76a,F;A	80a,G;a3:
C	l1+12(FP),H
J$8,H,I;D	I,I;A$262,K;C	K,(G)(I);D	H,H;C	E,(G)(H);J	F,E,H;J$20,H,H;D	H,H;r	c,(G)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a4:J$8,I,H;D	H,H;A$6,G;C	G,(F)(H);A	·_consts+120(SB),H;C(F)(H),H;D	I,I;C	H,(F)(I);A	c,E
C E,r0+16(FP)
Y(Z)
a5:A$11,H;A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),F;T	F,a7;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1416(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;M	H,a0;A	c,G;R	a2;a0:D	H,G;C(F)(G),G;M	G,a1;A	c,G;R	a2;a1:D	G,G;C(F)(G),G;a2:
A	E,m+0(FP)
T	G,a5;J$56,G,G;D	G,G;C(F)(G),H;T	H,a4
C	I,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;J$28,E,I;w$-8,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a6;A	32(I),G;J$16,E,K;D	K,K;C	76a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a3;C	E,72a;A	G,80a;J$20,E,H;A	I,E;C	68a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	72a,E;C	76a,F;A	80a,G;a3:
C	l1+12(FP),H
J$8,H,I;D	I,I;A$262,K;C	K,(G)(I);D	H,H;C	E,(G)(H);J	F,E,H;J$20,H,H;D	H,H;r	c,(G)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a4:J$8,I,H;D	H,H;A$6,G;C	G,(F)(H);A	·_consts+120(SB),H;C(F)(H),H;D	I,I;C	H,(F)(I);A	c,E
C E,r0+16(FP)
Y(Z)
a5:A$11,H;A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),F;T	F,a7;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn14229(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$144,H,F;D	F,F;C(I)(F),G;T	G,a0;A	F,80a;J$100,H,K;D	K,K;C(I)(K),N;J$76,H,P;D	P,P;C(I)(P),U;A	c,j;W	U,j,U;Q	U,N;n	a6;A	K,72a;A	P,64a;A	c,G;R	a8;a0:J$140,H,F;D	F,F;C(I)(F),G;AF$1,G;n	a5;A	F,80a;C	G,60a;D	G,K;C(I)(K),K;AF$1,K;n	a1;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37849(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
A	80a,F;C	60a,G;a1:J$4,G,K;D	K,K;C(I)(K),K;AF$1,K;n	a2;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37849(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
A	80a,F;C	60a,G;a2:J$8,G,K;D	K,K;C(I)(K),K;AF$1,K;n	a3;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn37849(SB)
A	m+0(FP),E
A	32(E),I;C	60a,G;a3:J$24,G,F;D	F,F;A	F,72a;J$20,G,F;D	F,F;A	F,64a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	72a,F;C(I)(F),H;A	64a,F;C(I)(F),I;Q	H,I;n	a4;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
a4:C	60a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	80a,F;A$-1,G;C	G,(I)(F)
C	l0+8(FP),H
a5:J$136,H,F;D	F,F;A	F,80a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),I;A	80a,F;C	c,(I)(F)
Y(Z)
a6:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	80a,F;C	c,(I)(F)
C	l0+8(FP),H
R	a0;a7:C	56a,K;J$12,K,j;A	F,G;A	80a,F;a8:C	G,52a;C	j,56a;C(I)(F),F;J	j,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	52a,F;J$1,F,F;A	72a,G;C(I)(G),K;A	64a,N;C(I)(N),P;J	P,K,K;Q	K,F;Aj	a7;A	80a,F;C(I)(F),G;R	a6

TEXT ·Fn14297(SB),$48-12
L
A m+0(FP),E
A	32(E),F;A	·_consts+888(SB),G;C	c,(F)(G);A	·_consts+896(SB),G;C	c,(F)(G);A	·_consts+904(SB),G;C	c,(F)(G);A	·_consts+912(SB),G;C	c,(F)(G);A	·_consts+920(SB),G;C	c,(F)(G);A	·_consts+928(SB),G;C(F)(G),K;J$1,K,K;C	K,(F)(G);A	·_consts+936(SB),G;C	c,(F)(G);A	·_consts+944(SB),G;C	c,(F)(G);A	·_consts+952(SB),G;C	c,(F)(G);A	·_consts+960(SB),G;C	c,(F)(G);A	·_consts+968(SB),G;C	c,(F)(G);A	·_consts+976(SB),G;C	c,(F)(G);A	·_consts+984(SB),G;C	c,(F)(G);A	·_consts+992(SB),G;C	c,(F)(G);u	120(E),(F,G);A	160(F),F;A	E,H;A	c,I;A	G,E;O(F);A	c,E
C E,r0+8(FP)
Y(Z)

TEXT ·Fn14338(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;C	80(E),G;C	G,48a;W$32,G,K;C	K,80(E);W$48,H,N;D	N,N;A(F)(N),I;A	c,(F)(N);CBZ	I,a0;C	K,52a;u	120(E),(F,G);A	272(F),F;A	E,H;A	G,E;O(F)
A	m+0(FP),E
A	32(E),F
C	l0+8(FP),H
C	48a,G;C	52a,K;a0:W$24,H,I;D	I,I;C(F)(I),N;C	c,(F)(I);W$8,H,I;D	I,I;C(F)(I),P;C	c,(F)(I);W$24,G,I;D	I,I;C	N,(F)(I);W$32,H,I;D	I,I;A(F)(I),I;D	K,N;A	I,(F)(N);W$8,G,I;D	I,I;C	P,(F)(I);W$16,H,I;D	I,I;A(F)(I),I;W$16,G,G;D	G,G;A	I,(F)(G);A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),I;M	I,a1;C	48a,I;W$16,I,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),I;M	I,a1
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn13600(SB)
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:
Y(Z)
a2:C	48a,E;C	E,80(I)
Y(Z)

TEXT ·Fn14402(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),N;J$196,H,P;D	P,P;C(N)(P),I;M	I,a2;J$204,H,P;D	P,P;C(N)(P),N;T	N,a5;A	P,96a;A$9359026,I;A$1,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn14393(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;M	P,a3;M	E,a0;A	c,E;R	a6;a0:A	32(N),K;A	96a,P;C(K)(P),I
C	l0+8(FP),H
J$208,H,P;D	P,P;C(K)(P),F;A	N,E;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn14400(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a3;M	E,a1;A	c,E;R	a6;a1:A	K,E
C	l0+8(FP),H
A$9358281,I;A	c,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn14393(SB);C 40a,E
A	m+0(FP),N
C	40(N),N;M	N,a3;M	E,a5;A	c,E;R	a6;a2:J$200,H,G;D	G,G;C(N)(G),F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn14399(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a3;T	E,a7;A	32(G),K
C	l0+8(FP),H
J$204,H,N;D	N,N;C(K)(N),I;T	I,a5;J$208,H,N;D	N,N;C(K)(N),F;A	G,E;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn14400(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;T	K,a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:M	E,a5;A	c,E;R	a6;a5:A$1,E;a6:
C E,r0+16(FP)
Y(Z)
a7:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1444(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;M	H,a0;A	c,N;R	a2;a0:D	H,N;C(K)(N),N;M	N,a1;A	c,N;R	a2;a1:D	N,N;C(K)(N),N;a2:
A	E,m+0(FP)
T	N,a8;J$4,H,P;D	P,P;A	P,64a;C(K)(P),U;T	U,a3;J$8,U,U;D	U,U;C(K)(U),j;AF$1,j;n	a3;J$1,j,j;C	j,(K)(U);a3:D	I,P;C(K)(P),K;J$20,K,G;A	N,H;A	c,I;A$9021539,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn1785(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a9;T	E,a7;A	32(K),H;J$40,E,I;D	I,I;C(H)(I),F;A	64a,G;C(H)(G),G;Q$2,F;n	a4;A$2,F;C	F,(H)(I);R	a5;a4:A$2,F;a5:T	G,a6;J$8,G,I;D	I,I;C(H)(I),K;J$24,G,G;D	G,G;d(H)(G),G;Q$2,G;A$3,G;v	EQ,F,G,F;Q	K,F;v	LO,K,F,F;C	F,(H)(I);a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A$-1,E
C E,r0+16(FP)
Y(Z)
a8:A$11,H;A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),F;T	F,aa;a9:A	c,E
C E,r0+16(FP)
Y(Z)
aa:A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn14445(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;T	H,a0;T	I,a0;A	32(E),G;D	H,K;d(G)(K),K;D	I,N;d(G)(N),N;Q	K,N;k	a1;J$1,H,H;J$1,I,I;R	a5;a0:Q$0,H;A$1,F;A$-1,G;v	NE,F,G,F;Q	H,I;v	NE,F,c,E
C E,r0+24(FP)
Y(Z)
a1:T	F,a2;r	N,H;r	K,I;Q	H,I;A$1,H;A$-1,I;v	GT,H,I,H;R	a3;a2:A	c,E
C E,r0+24(FP)
Y(Z)
a3:A	H,E
C E,r0+24(FP)
Y(Z)
a4:J$1,H,H;J$1,I,I;A	N,K;a5:T	K,a7;T	F,a6;D	I,K;d(G)(K),K;D	H,N;d(G)(N),N;W$1,F,F;Q	K,N;n	a4;A	K,E;A	N,K;A	E,N;R	a1;a6:A	c,H;R	a3;a7:A	c,H;R	a3

TEXT ·Fn1471(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,64a;W$32,K,N;C	N,68a;C	N,80(E);J$28,H,N;D	N,N;C(G)(N),H;W$12,K,N;D	N,N;W$8,K,P;C	P,(G)(N);W$16,K,N;D	N,N;W$4,K,P;C	P,(G)(N);W$16,K,F;A$8635180,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a1;AF$1,E;n	a3;A	32(G),K
C	l0+8(FP),N
J$16,N,N;D	N,N;C(K)(N),N;W$16,N,H;D	H,P;C(K)(P),P;M	P,a0;J$16,N,N;D	N,N;C(K)(N),N;J$4,N,N;D	N,N;C(K)(N),N;C	68a,F;D	F,P;C	N,(K)(P);A	G,E;A	c,H;A$9202913,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a1;R	a3;a0:D	P,N;C(K)(N),I;C	64a,N;W$4,N,P;D	P,P;C(K)(P),F;W$8,N,N;D	N,N;C(K)(N),K;A	G,E;A	K,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn1446(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;T	N,a2;a1:
Y(Z)
a2:A	32(K),H
C	l1+12(FP),I
J$8,I,I;D	I,I;Q$0,E;A$3,E;A$2,F;v	NE,E,F,E;C	E,(H)(I);A	K,G;a3:C	64a,E;C	E,80(G)
Y(Z)

TEXT ·Fn14999(SB),$128-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;J$28,H,K;D	K,K;C(G)(K),K;A	·_consts+1000(SB),N;J	K,N,N;D	N,N;C(G)(N),N;Q$16,N;k	a0;J$20,K,N;J$8,K,P;D	P,P;D	N,N;C(G)(N),U;J$1,U,j;C	j,(G)(N);C(G)(P),j;A	·_consts+1008(SB),V;J	K,V,V;D	V,V;d(G)(V),V;J	U,j,U;D	U,U;r	V,(G)(U);C(G)(N),U;J$1,U,j;C	j,(G)(N);C(G)(P),N;A	·_consts+1016(SB),P;J	K,P,P;D	P,P;d(G)(P),P;J	U,N,N;D	N,N;r	P,(G)(N);A	·_consts+1008(SB),N;J	K,N,N;D	N,N;AJ	c,(G)(N);A	c,N;R	a1;a0:Q$8,N;Ar	a2;J$20,K,N;D	N,N;C(G)(N),P;J$1,P,U;C	U,(G)(N);J$8,K,N;D	N,N;C(G)(N),N;A	·_consts+1008(SB),U;J	K,U,U;D	U,U;d(G)(U),U;J	P,N,N;D	N,N;r	U,(G)(N);u	·_consts+1008(SB),(N,P);J	K,P,P;D	P,P;d(G)(P),P;J	K,N,N;D	N,N;AJ	P,(G)(N);A	·_consts+1000(SB),N;J	K,N,N;D	N,N;C(G)(N),N;W$8,N,N;a1:A	·_consts+1000(SB),P;J	K,P,P;D	P,P;C	N,(G)(P);a2:J$20,K,N;D	N,N;C(G)(N),P;J$16,H,U;D	U,U;C(G)(U),j;Q	P,j;v	HI,P,j,F;T	F,a3;A	G,112a;C	K,68a;A	N,104a;A	U,96a;C	F,64a;J$12,H,N;D	N,N;A	N,88a;J$16,K,K;D	K,K;A	K,80a;J$20,H,P;D	P,P;A	P,72a;C(G)(N),H;C(G)(K),I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);A	88a,G;A	112a,K;C(K)(G),N;C	64a,P;J	P,N,N;C	N,(K)(G);A	80a,G;C(K)(G),N;J	P,N,N;C	N,(K)(G);A	72a,N;C(K)(N),U;J	P,U,U;C	U,(K)(N);A	96a,N;C(K)(N),U;W	P,U,U;C	U,(K)(N);A	104a,N;C(K)(N),U;W	P,U,j;C	j,(K)(N);Q	U,P;k	a3;C	68a,E;J$8,E,E;D	E,E;C(K)(E),E;C	E,(K)(G);a3:
Y(Z)

TEXT ·Fn1506(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;M	H,a0;A	c,G;R	a2;a0:D	H,G;C(F)(G),G;M	G,a1;A	c,G;R	a2;a1:D	G,G;C(F)(G),G;a2:
A	E,m+0(FP)
T	G,a5;J$48,G,K;D	K,K;C(F)(K),K;Q$3,K;k	a4;J$52,G,G;D	G,G;C(F)(G),H;T	H,a4
C	I,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;J$28,E,I;w$-8,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a6;A	32(I),G;J$16,E,K;D	K,K;C	76a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a3;C	E,72a;A	G,80a;J$20,E,H;A	I,E;C	68a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	72a,E;C	76a,F;A	80a,G;a3:
C	l1+12(FP),H
J$8,H,I;D	I,I;A$262,K;C	K,(G)(I);D	H,H;C	E,(G)(H);J	F,E,H;J$20,H,H;D	H,H;r	c,(G)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a4:J$8,I,H;D	H,H;A$1,I;C	I,(F)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a5:A$11,H;A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),F;T	F,a7;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn15070(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;A	32(E),K;Q$65536,G;AV	a0;O Hp24(SB);R	ae;a0:W$32,F,F;C	F,80(E);AF$1,H;k	a1;A	c,H;R	a6;a1:A	·_consts+1024(SB),F;C(K)(F),F;u	56(E),(G,K);s	K,F;AA	ad;J	F<<4,G,F;u(F),(F,t);A	Ty3(SB),G;s	G,F;k	ac
A	E,m+0(FP)
C	H,l0+8(FP)
A(t),I;A$24,H;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a3;M	E,a2;A	I,E;A	c,H;R	a6;a2:A	32(I),F;J$8,E,G;D	G,G;C	c,(F)(G);J$16,E,G;D	G,G;A$4294967294,K;A	K,(F)(G);J$12,E,G;D	G,G
C	l0+8(FP),K
C	K,(F)(G);A	·_consts+1024(SB),G;C(F)(G),F;u	56(I),(G,N);s	N,F;AA	ab;J	F<<4,G,F;u(F),(F,t);A	Ty3(SB),H;s	H,F;k	aa;C	E,36a;A(t),F;J$1,K,H;A	I,E;O(F)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),F;C	36a,H;J$4,H,G;D	G,G;C	E,(F)(G);M	E,a5;A	·_consts+112(SB),G;C(F)(G),F;u	56(I),(G,K);s	K,F;AA	a9;J	F<<4,G,F;u(F),(E,t);A	Ty4(SB),F;s	F,E;k	a8;A(t),F;A	I,E;O(F)
A	m+0(FP),I
C	40(I),F;T	F,a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:A	c,H;R	a7;a5:D	H,G;C	E,(F)(G);D	E,G;r	c,(F)(G);A	I,E;a6:A	E,I;a7:C	80(I),F;J$32,F,F;C	F,80(I);A	H,E
C E,r0+16(FP)
Y(Z)
a8:A	F,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	F,E;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:AU$0;R	ae

TEXT ·Fn15111(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;T	H,a8;A	32(E),I;D	H,F;d(I)(F),F;W$97,F,G;Q$6,G;AZ	a3;Q$97,F;k	a1;A$8691746,F;Q	F,H;k	a0;A$1,E;R	as;a0:A	H,E;A$8691746,F;R	aq;a1:Q$103,F;k	a7;A$8504964,F;Q	F,H;n	a2;A$8504964,E;R	an;a2:A$1,E;R	ak;a3:Q$108,F;k	a5;A$8498095,F;Q	F,H;n	a4;A$8498095,E;R	ai;a4:A$1,E;R	af;a5:Q$113,F;k	a7;A$8475647,F;Q	F,H;n	a6;A$8475647,E;R	ad;a6:A$1,E;R	aa;a7:A	c,E;R	a9;a8:A	c,E;a9:
C E,r0+16(FP)
Y(Z)
aa:M	E,ab;A	c,E;R	a9;ab:A$27898944,E;R	a9;ac:J$1,H,H;J$1,E,E;ad:D	H,F;d(I)(F),F;D	E,G;d(I)(G),G;Q	F,G;k	ae;M	F,ac;A$1,E;R	aa;ae:A	c,E;R	aa;af:M	E,ag;A	c,E;R	a9;ag:A$27898624,E
C E,r0+16(FP)
Y(Z)
ah:J$1,H,H;J$1,E,E;ai:D	H,F;d(I)(F),F;D	E,G;d(I)(G),G;Q	F,G;k	aj;M	F,ah;A$1,E;R	af;aj:A	c,E;R	af;ak:M	E,al;A	c,E;R	a9;al:A$27898704,E
C E,r0+16(FP)
Y(Z)
am:J$1,H,H;J$1,E,E;an:D	H,F;d(I)(F),F;D	E,G;d(I)(G),G;Q	F,G;k	ao;M	F,am;A$1,E;R	ak;ao:A	c,E;R	ak;ap:J$1,H,H;J$1,F,F;aq:D	H,G;d(I)(G),G;D	F,K;d(I)(K),K;Q	G,K;k	ar;M	G,ap;A	E,H;A$1,E;R	as;ar:A	E,H;A	c,E;as:M	E,au;A$8560205,F;Q	F,H;n	at;A$8560205,E;R	ay;at:A$1,E;R	av;au:A$27898784,E
C E,r0+16(FP)
Y(Z)
av:M	E,aw;A	c,E;R	a9;aw:A$27898864,E
C E,r0+16(FP)
Y(Z)
ax:J$1,H,H;J$1,E,E;ay:D	H,F;d(I)(F),F;D	E,G;d(I)(G),G;Q	F,G;k	az;M	F,ax;A$1,E;R	av;az:A	c,E;R	av

TEXT ·Fn15125(SB),$64-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),P;J$4,H,U;D	U,U;J$24,H,j;D	j,j;d(P)(j),j;C(P)(U),U;AI$1,j,a1;T	U,a0;u	56(E),(N,P);s	P,U;AA	a9;J	U<<4,N,N;u(N),(N,t);A	Ty5(SB),H;s	H,N;k	a8;A(t),N;A	I,H;A	F,I;A	G,F;A	K,G;O(N)
A	m+0(FP),K
C	40(K),K;M	K,a2;R	a4;a0:D	F,H;C	c,(P)(H);D	K,H;C	c,(P)(H);A$-1,E
C E,r0+32(FP)
Y(Z)
a1:T	U,a5;D	K,j;J$12,H,V;D	V,V;u	56(E),(f,X);C(P)(j),g;C(P)(V),H;s	X,U;AA	a7;J	U<<4,f,P;u(P),(P,t);A	Ty6(SB),U;s	U,P;k	a6
C	N,l5+28(FP)
A	j,48a;C	g,44a;A(t),P;O(P)
A	m+0(FP),P
C	40(P),U;T	U,a3;a2:A	c,E
C E,r0+32(FP)
Y(Z)
a3:
C	l5+28(FP),H
T	H,a4;M	E,a4;A	32(P),H;A	48a,I;C(H)(I),H;C	44a,I;Q	I,H;A$-2,H;v	NE,H,c,E;a4:C	E,H;w	H->31,E,E
C E,r0+32(FP)
Y(Z)
a5:D	F,H;C	c,(P)(H);D	K,H;C	c,(P)(H);A$-1,E
C E,r0+32(FP)
Y(Z)
a6:A	P,E;A	U,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	N,E;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);AU$0

TEXT ·Fn15137(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),H;T	G,a0;D	F,F;C(H)(F),N;D	K,K;C(H)(K),P;Q	N,P;v	GT,N,P,N;C	N,(H)(F);C	N,(H)(K);A$-3,U;v	GT,U,P,E;Q$0,N;AT	a1;A	c,P;R	a3;a0:D	K,I;C	c,(H)(I);D	F,I;C	c,(H)(I);A	c,E
C E,r0+32(FP)
Y(Z)
a1:
C E,r0+32(FP)
Y(Z)
a2:J$1,P,P;a3:J	G,P,U;D	U,j;r(H)(j),j;A	j,V;AL$31,V,a4;J	I,P,V;D	V,V;r	j,(H)(V);J$1,U,U;J	N,G,j;Q	j,U;Aj	a2;R	a1;a4:C	P,(H)(F);C	P,(H)(K);A$-2,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn15263(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;A E,8a;O ·gcasmFwdFn15305(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a3;T	E,a6;A	32(H),K;J$32,E,N;D	N,N;C(K)(N),N;T	N,a0;J$288,E,N;D	N,N;A$1,G;C	G,(K)(N);J$208,E,N;D	N,N;C	G,(K)(N);J$360,E,N;D	N,N;C(K)(N),P;A$6889572,U;w	P,U,P;C	P,(K)(N);J$364,E,N;D	N,N;C	c,(K)(N);R	a1;a0:J$288,E,N;D	N,N;C	c,(K)(N);J$16,E,N;D	N,N;C	c,(K)(N);J$268,E,N;D	N,N;C	c,(K)(N);J$104,E,N;D	N,N;C	c,(K)(N);J$360,E,N;D	N,N;C(K)(N),P;A$8087648,U;w	P,U,P;C	P,(K)(N);J$276,E,N;D	N,N;C	c,(K)(N);J$364,E,N;D	N,N;A$1,G;C	G,(K)(N);J$208,E,N;D	N,N;C	G,(K)(N);a1:C	E,68a
C	l0+8(FP),I
A	c,F;A	E,K;A	H,E;A	K,H;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn15294(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a3;T	E,a2;C	E,64a;C	68a,H;A	E,I;A	K,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn15192(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3;AI$31,E,a5;A	F,E;C	64a,H;A E,8a;C H,16a;O ·gcasmFwdFn15292(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	E,K;a2:A	K,E;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn15304(SB)
A	m+0(FP),I
C	40(I),I;T	I,a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:C	68a,E
C E,r0+16(FP)
Y(Z)
a6:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn15421(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;Q	H,I;n	a0;A	32(E),G;R	a1;a0:A$1,E
C E,r0+24(FP)
Y(Z)
a1:J$4,H,K;D	K,K;C(G)(K),K;Q$1,K;k	a2;J$48,H,K;D	K,K;C(G)(K),K;T	K,a3;R	a7;a2:Q$5,K;n	a4;Q$17,K;n	a4;a3:J$20,H,H;D	H,H;C(G)(H),H;Q	H,I;v	NE,H,c,K;M	K,a1;R	a6;a4:A$-1,E;a5:
C E,r0+24(FP)
Y(Z)
a6:A$-1,H;A$1,I;v	NE,H,I,E
C E,r0+24(FP)
Y(Z)
a7:J$12,K,N;D	N,N;C(G)(N),N;AE	N,F,P;T	P,ae;T	F,ad;T	N,ad;Q	N,F;k	a8;A$1,E;R	ac;a8:A	F,E;R	aa;a9:J$1,N,N;J$1,F,F;aa:D	N,P;d(G)(P),P;D	F,U;d(G)(U),U;Q	P,U;k	ab;M	P,a9;A	E,F;A$1,E;R	ac;ab:A	E,F;A	c,E;ac:M	E,af;ad:D	K,K;C(G)(K),K;M	K,a7;R	a3;ae:A	c,E;R	a5;af:A	c,E;R	a5

TEXT ·Fn15579(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),I;C	96(E),F;W	F,I,F;Q$65536,F;AV	a0;O Hp24(SB);R	ab;a0:W$32,I,I;C	I,80(E);M	H,a1;A	c,H;R	a6;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;AI$31,E,a2
A	m+0(FP),I
A	c,E;R	a5;a2:
A	m+0(FP),F
A	32(F),G;A	·_consts+1024(SB),K;C(G)(K),G;u	56(F),(K,N);s	N,G;AA	aa;J	G<<4,K,G;u(G),(G,t);A	Ty3(SB),H;s	H,G;k	a9;C	E,68a;A(t),I;J$1,E,H;A	F,E;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a4;T	E,a3;A	32(I),H;C	68a,F;T	F,a7
C	l0+8(FP),G
A	c,K;R	a8;a3:A	c,E;R	a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:A	E,H;A	I,E;a6:C	80(E),I;J$32,I,I;C	I,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a7:J	E,F,F;D	F,F;r	c,(H)(F);R	a5;a8:J	G,K,N;D	N,N;d(H)(N),N;J	E,K,P;D	P,P;r	N,(H)(P);T	N,a5;J$1,K,K;Q	K,F;k	a8;R	a7;a9:A	G,E;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn15693(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;D	H,K;C(G)(K),N;R	a1;a0:J$1,N,N;C	N,(G)(K);a1:D	N,P;d(G)(P),U;W$9,U,U;Q$23,U;AP	a2;C	U,U;w$31,U,U;A$1,j;Ah	U,j,U;A$8388627,V;AH	V,U;k	a0;R	a3;a2:A$1,j;a3:
A	E,m+0(FP)
C	H,l0+8(FP)
A	K,96a;C	N,80a;C	80(E),U;C	U,84a;W$16,U,V;C	V,80(E);r(G)(P),P;AL$31,P,a5;w$255,P,P;M	P,a4;A	N,I;R	a9;a4:W$4,U,F;D	F,F;C	j,(G)(F);R	a6;a5:W$4,U,F;D	F,F;A$4,K;C	K,(G)(F);W$4,U,I;A	N,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AL$31,E,a8;A	E,P
A	m+0(FP),E
a6:A	P,H;A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn15206(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;M	E,a7;A	F,E
C	l0+8(FP),H
C	80a,I;A	96a,K;C	84a,U;A	I,N;R	a9;a7:C	84a,K;W$4,K,N;D	N,N;C(G)(N),P;A$50000,U;Q	U,P;AP	an;A	N,88a;C	80a,H;J	P,H,U;A$50000,j;W	P,j,P;R	ai;a8:
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
C	80a,I;A	96a,K;C	84a,U;A	I,N;a9:C	U,80(E);M	N,aa;A	c,E;R	ag;aa:Q	I,N;k	ab;A	c,E;R	ag;ab:C	N,76a;J$12,H,P;D	P,P;W	I,N,F;C(G)(P),H;T	H,ac;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn15102(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,ad;A	32(G),H;R	af;ac:A	I,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn15577(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;T	G,ae;ad:A	c,E
C E,r0+16(FP)
Y(Z)
ae:A	32(F),H;af:A	96a,I;C	76a,F;C	F,(H)(I);ag:
C E,r0+16(FP)
Y(Z)
ah:C	72a,j;J	j,N,U;W	N,P,P;C	80a,H;C	84a,K;A	88a,N;ai:C	U,72a;C	P,68a;D	U,j;r(G)(j),j;AL$31,j,aj;w$255,j,j;T	j,al;A$1,V;C	V,(G)(N);R	ak;aj:A$4,P;C	P,(G)(N);W$4,K,I;A	F,E;A	U,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn15595(SB);C 24a,E;AL$31,E,ap
A	m+0(FP),F
A	E,j;ak:A	F,E;A	j,H;A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn15205(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,ao;A	88a,K;C(G)(K),N;C	68a,P;Q	N,P;AA	ah;R	am;al:A	F,E;A	H,I;A	K,U;C	72a,N
C	l0+8(FP),H
A	96a,K;R	a9;am:C	84a,K;an:A	F,E
C	l0+8(FP),H
C	80a,I;A	K,U;A	c,N;A	96a,K;R	a9;ao:A	F,E
C	l0+8(FP),H
C	80a,I;A	96a,K;C	84a,U;C	72a,N;R	a9;ap:
A	m+0(FP),E
A	32(E),G
C	l0+8(FP),H
C	80a,I;A	96a,K;C	84a,U;C	72a,N;R	a9

TEXT ·Fn15707(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),N;J$4,F,P;D	P,P;C(N)(P),P;Q$9,P;n	a0;Q$13,P;k	a1;a0:J$32,F,P;D	P,P;C(N)(P),N;A	I,H;A	N,I;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn15683(SB)
A	m+0(FP),N
C	40(N),N;M	N,a6
Y(Z)
a1:W$15,P,G;Q$2,G;Aa	a7
C	H,l0+8(FP)
C	I,l1+12(FP)
J$32,F,G;D	G,G;C(N)(G),I;A	F,H;A$1,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn15415(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;A	32(G),N;M	E,a5
C	l0+8(FP),E
T	E,a4;J$20,E,P;D	P,P;C(N)(P),H;T	H,a2;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn15273(SB)
A	m+0(FP),I
C	40(I),F;M	F,a6;A	32(I),E;R	a3;a2:A	G,E;A	c,H;A	c,I;A	c,F;A$1,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),N
C	40(N),P;M	P,a6;A	32(N),E;a3:
C	l0+8(FP),H
J$16,H,I;D	I,I;A$6,F;C	F,(E)(I);D	H,H;A$2,I;C	I,(E)(H)
Y(Z)
a4:A	G,E;A	c,H;A	c,I;A	c,F;A$1,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn15147(SB)
A	m+0(FP),N
C	40(N),N;M	N,a6
Y(Z)
a5:C	E,84a;J$32,E,P;D	P,P;C(N)(P),I
C	l1+12(FP),H
A	E,F;A	c,K;A	G,E;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn15683(SB)
A	m+0(FP),E
C	40(E),N;M	N,a6;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn15359(SB)
A	m+0(FP),I
C	40(I),I;T	I,a7;a6:
Y(Z)
a7:
Y(Z)

TEXT ·Fn15721(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;T	H,a9;A	32(E),I;J$64,H,F;D	F,F;C(I)(F),F;T	F,a8;J$68,H,G;D	G,G;C(I)(G),G;M	G,a0;A	F,G;a0:J$4,G,G;D	G,G;C(I)(G),G;W$1,G,K;C	K,K;s$19,K;AP	a9;A$·Fn15721_jt100(SB),N;D K,AO;A(N)(AO<<3),AO;R(AO);q$0xD293DCFB;q$0xF2BB223B;q$0xF2DE05DB;R a1;q$0xD29A31FB;q$0xF2BD121B;q$0xF2DBA5DB;R a6;q$0xD282435B;q$0xF2BB241B;q$0xF2DE05DB;R a2;q$0xD28642DB;q$0xF2BD0F9B;q$0xF2DAA5DB;R a3;q$0xD292867B;q$0xF2BD109B;q$0xF2DBA5DB;R a4;q$0xD299C23B;q$0xF2BD115B;q$0xF2DDA5DB;R a5;q$0xD29BE4FB;q$0xF2BD121B;q$0xF2DCA5DB;R a7;a1:J$16,H,H;D	H,H;C(I)(H),H;W$2,H,H;w$-3,H,H;Q$0,H;A$1,H;A$15,I;v	NE,H,I,E
C E,r0+16(FP)
Y(Z)
a2:J$4,F,G;D	G,G;C(I)(G),G;W$3,G,G;Q$1,G;AP	ab;J$40,F,G;D	G,G;C(I)(G),G;M	G,ag;A$1,H;R	ac;a3:A	G,E
C E,r0+16(FP)
Y(Z)
a4:A$9,E
C E,r0+16(FP)
Y(Z)
a5:A$10,E
C E,r0+16(FP)
Y(Z)
a6:A$2,E;R	aa;a7:A	c,E
C E,r0+16(FP)
Y(Z)
a8:A	c,E;R	aa;a9:A$-1,E;aa:
C E,r0+16(FP)
Y(Z)
ab:A	c,H;ac:T	H,ae
A	E,m+0(FP)
A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn15423(SB);C 24a,E
A	m+0(FP),I
C	40(I),I;T	I,ad;A	c,E
C E,r0+16(FP)
Y(Z)
ad:Q$0,E;A$14,H;A$13,I;v	NE,H,I,E
C E,r0+16(FP)
Y(Z)
ae:A$3,E
C E,r0+16(FP)
Y(Z)
af:J$1,G,G;ag:D	G,K;d(I)(K),K;Q$10,K;AZ	ah;T	K,ai;Q$9,K;AV	af;R	ab;ah:Q$13,K;n	af;Q$32,K;n	af;R	ab;ai:A$1,H;R	ac

TEXT ·Fn15764(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;A	32(E),K;Q$65536,G;Ar	a0;W$32,F,F;C	F,80(E);T	I,a2;J$8,I,F;D	F,F;C(K)(F),G;Q$2,G;k	a2;C	c,(K)(F);J$24,I,F;D	F,F;C(K)(F),F;Q$0,F;AT	a2
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
A$4,G;R	a4;a0:O Hp24(SB);a1:AU$0;R	a1;a2:C	80(E),H;J$32,H,H;C	H,80(E)
Y(Z)
a3:W$1,F,F;J$20,G,G;a4:J$28,I,N;D	N,N;C(K)(N),N;J	G,N,N;W$4,N,P;D	P,P;C(K)(P),P;M	P,a9;D	N,N;C(K)(N),N;AL$31,N,a9;J$56,H,P;D	P,P;C(K)(P),U;J	N<<2,U,N;D	N,N;C	80(E),U;C	96(E),j;W	j,U,j;C(K)(N),N;Q$65536,j;Ar	aa;W$32,U,U;C	U,80(E);T	N,a8;J$8,N,U;D	U,U;C(K)(U),j;Q$2,j;k	a8;C	c,(K)(U);J$24,N,U;D	U,U;C(K)(U),U;Q$0,U;AT	a8;C	G,56a;A	P,64a;C	N,60a;C	F,48a;A$4,j;R	a6;a5:W$1,U,U;J$20,j,j;a6:J$28,N,V;D	V,V;C(K)(V),V;J	j,V,V;W$4,V,f;D	f,f;C(K)(f),f;M	f,a7;D	V,V;C(K)(V),V;AL$31,V,a7;C	j,52a;C	U,44a;C(K)(P),F;J	V<<2,F,F;D	F,F;C(K)(F),I;A E,8a;S(H,I),16a;O ·Fn15764(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	l1+12(FP),I
C	48a,F;C	56a,G;C	60a,N;A	64a,P;C	44a,U;C	52a,j;a7:Q$1,U;k	a5;a8:C	80(E),N;J$32,N,N;C	N,80(E);a9:Q$1,F;k	a3;R	a2;aa:O Hp24(SB);ab:AU$0;R	ab

TEXT ·Fn15877(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;T	H,a0
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;J$8,H,G;D	G,G;C(F)(G),G;T	G,a2;D	G,K;A	·_consts+112(SB),N;C(F)(N),N;u	56(E),(P,U);C(F)(K),F;s	U,N;AA	ah;J	N<<4,P,K;u(K),(K,t);A	Ty4(SB),N;s	N,K;k	ag;C	F,44a;A(t),I;A	G,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),F;C	44a,H;M	H,a1
C	l0+8(FP),H
R	a2;a0:
Y(Z)
a1:D	H,G;C(F)(G),G;A	·_consts+112(SB),K;C(F)(K),F;u	56(E),(K,N);s	N,F;AA	af;J	F<<4,K,F;u(F),(F,t);A	Ty4(SB),K;s	K,F;k	ae;C	G,52a;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),F;C	52a,H;M	H,a1
C	l0+8(FP),H
a2:J$32,H,G;D	G,G;C(F)(G),G;M	G,ab;R	a4;a3:
Y(Z)
a4:J$36,H,G;D	G,G;C(F)(G),G;T	G,a5;A	·_consts+112(SB),K;C(F)(K),F;u	56(E),(K,N);s	N,F;AA	a9;J	F<<4,K,F;u(F),(F,t);A	Ty4(SB),K;s	K,F;k	a8;A(t),I;A	G,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),F
C	l0+8(FP),H
a5:A	·_consts+112(SB),G;C(F)(G),F;u	56(E),(G,K);s	K,F;AA	a7;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	a6;A(t),I;O(I)
A	m+0(FP),I
C	40(I),I;T	I,a0;R	a3;a6:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:
C	l0+8(FP),H
C	48a,G;ab:D	G,K;C(F)(K),K;A	·_consts+112(SB),N;C(F)(N),F;u	56(E),(N,P);s	P,F;AA	ad;J	F<<4,N,F;u(F),(F,t);A	Ty4(SB),N;s	N,F;k	ac;C	K,48a;A(t),I;A	G,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),F;C	48a,H;M	H,aa
C	l0+8(FP),H
R	a4;ac:A	F,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);af:O	Tbnd(SB);ag:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);ah:O	Tbnd(SB);AU$0

TEXT ·Fn15938(SB),$160-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;T	I,a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
A	32(E),G;T	F,a6;A$9151943,K;Q	K,F;k	a0;A$1,K;R	a5;a0:A	F,K;A$9151943,N;R	a3;a1:A	c,E
C E,r0+24(FP)
Y(Z)
a2:J$1,F,F;J$1,N,N;a3:D	F,P;d(G)(P),P;D	N,U;d(G)(U),U;Q	P,U;k	a4;M	P,a2;A	K,F;A$1,K;R	a5;a4:A	K,F;A	c,K;a5:M	K,a7;a6:M	H,a8;A	c,E
C E,r0+24(FP)
Y(Z)
a7:A	I,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn16059(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ac
C	l0+8(FP),H
T	H,ad;M	E,ad;A	32(F),G;A	F,E
C	l1+12(FP),I
C	l2+16(FP),F
a8:J$4,H,K;D	K,K;C(G)(K),K;Q	K,F;k	a9;A$1,K;R	ah;a9:M	F,aa;A	c,K;R	ah;aa:M	K,ab;A	c,K;R	ah;ab:A	F,N;R	af;ac:A	c,E
C E,r0+24(FP)
Y(Z)
ad:
C E,r0+24(FP)
Y(Z)
ae:J$1,F,F;J$1,K,K;af:D	F,P;d(G)(P),P;D	K,U;d(G)(U),U;Q	P,U;k	ag;M	P,ae;A	N,F;A$1,K;R	ah;ag:A	N,F;A	c,K;ah:T	K,ak;J$28,H,K;D	K,K;C(G)(K),K;M	K,ai;A	c,K;R	c3;ai:J$4,K,N;D	N,N;C(G)(N),N;M	N,aj;A	c,K;R	c3;aj:J$16,K,P;D	P,P;C(G)(P),P;D	I,U;d(G)(U),U;A$15104,j;AB	P,j,j;Al$17,P,P;T	U,bq;J$1,I,V;R	c5;ak:J$48,H,K;D	K,K;C(G)(K),K;M	K,al;A$-1,N;R	am;al:J$8,K,N;D	N,N;C(G)(N),N;am:Q$2,N;Ar	ar;M	F,an;A$9582942,F;an:M	K,ao;A$81,V;A	c,F;R	b5;ao:M	F,ap;A$81,V;A	c,F;R	b5;ap:J$4,K,N;D	N,N;C(G)(N),N;M	N,aq;A$81,V;A	c,F;R	b5;aq:J$16,K,P;D	P,P;C(G)(P),P;D	F,U;d(G)(U),U;A$15104,j;AB	j,P,j;Al$17,P,P;T	U,as;J$1,F,V;R	bp;ar:A	c,E
C E,r0+24(FP)
Y(Z)
as:D	K,U;C(G)(U),U;A$81,V;Ak	j,V,f;J	j<<3,j,j;J	P,j,P;W$1,N,N;Al$25,P,P;J	P<<2,P,P;J	f,P,P;Al$25,P,P;J	P<<2,P,P;AB	P,f,j;Al$18,P,f;J	f,j,j;AB	P,j,P;Al$6,j,f;J	f,P,P;AB	j,P,j;Al$27,P,f;J	f,j,j;AB	j,P,P;Al$8,j,j;J	j,P,P;w	P,N,j;Ah$2,j,f;J	f<<2,f,f;J	f,U,f;D	f,X;C(G)(X),X;M	X,at;A	c,F;R	b5;at:C	K,120a;C	U,116a;C	P,112a;C	N,140a;C	j,132a;C	F,72a;A	c,H;R	av;au:A	g,X;A	l,H;av:AE$-2147483648,P,g;Q	g,X;k	az;C	f,80a;C	H,136a;J$4,f,X;D	X,X;J$12,K,g;D	g,g;C(G)(X),X;C(G)(g),g;T	g,aw;Q	X,F;k	aw;J$8,f,g;D	g,g;C(G)(g),g;M	g,aw;J$12,f,g;D	g,g;C(G)(g),g;T	g,b4;aw:A	X,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,ax;A	F,E;C	136a,H
C	l1+12(FP),I
C	72a,F;C	120a,K;C	140a,N;C	112a,P;C	116a,U;C	132a,j;A$81,V;C	80a,f;R	az;ax:C	80a,K;J$8,K,N;D	N,N;C(G)(N),N;T	N,ay;A	F,E;C	136a,H
C	l1+12(FP),I
C	72a,F;C	140a,N;C	112a,P;C	116a,U;C	132a,j;A$81,V;A	K,f;C	120a,K;R	az;ay:J$12,K,N;D	N,N;C(G)(N),N;T	N,b3;A	F,E;C	136a,H
C	l1+12(FP),I
C	72a,F;C	140a,N;C	112a,P;C	116a,U;C	132a,j;A$81,V;A	K,f;C	120a,K;az:J	H,j,X;J$1,X,g;AH	N,g;n	b0;J$20,f,f;R	b1;b0:A	U,f;b1:D	f,g;C(G)(g),g;T	g,b2;J$1,H,l;W	g,X,X;J$1,X,X;w	N,X,X;Q	l,X;AA	au;A	c,F;R	b5;b2:A	c,F;R	b5;b3:A	F,E
C	l1+12(FP),I
A$81,V;A	K,f;b4:J$16,f,F;D	F,F;C(G)(F),F;b5:T	F,b8;J$52,F,F;D	F,F;C(G)(F),F;J$28,F,F;D	F,F;C(G)(F),F;T	F,b7;J$4,F,K;D	K,K;C(G)(K),K;T	K,b6;J$16,F,N;D	N,N;C(G)(N),N;D	I,P;d(G)(P),P;A$15104,U;AB	U,N,U;Al$17,N,N;T	P,b9;J$1,I,j;R	bn;b6:A	c,E;R	ad;b7:A	c,E;R	ad;b8:A	c,E;R	ad;b9:D	F,P;C(G)(P),P;Ak	U,V,j;J	U<<3,U,U;J	N,U,N;W$1,K,K;Al$25,N,N;J	N<<2,N,N;J	N,j,N;Al$25,N,N;J	N<<2,N,N;AB	N,j,U;Al$18,N,j;J	j,U,U;AB	N,U,N;Al$6,U,j;J	j,N,N;AB	U,N,U;Al$27,N,j;J	j,U,U;AB	U,N,N;Al$8,U,U;J	U,N,N;w	N,K,U;Ah$2,U,j;J	j<<2,j,j;J	j,P,j;D	j,V;C(G)(V),V;T	V,ba;C	F,64a;C	P,92a;C	N,88a;C	K,108a;C	U,84a;A	c,H;R	bc;ba:A	c,E;R	ad;bb:A	f,V;A	X,H;bc:AE$-2147483648,N,f;Q	f,V;k	bg;C	j,76a;C	H,104a;J$4,j,V;D	V,V;J$12,F,f;D	f,f;C(G)(V),V;C(G)(f),f;T	f,bd;Q	V,I;k	bd;J$8,j,f;D	f,f;C(G)(f),f;M	f,bd;J$12,j,f;D	f,f;C(G)(f),f;T	f,bk;bd:A	V,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,be;A	F,E;C	104a,H
C	l1+12(FP),I
C	64a,F;C	108a,K;C	88a,N;C	92a,P;C	84a,U;C	76a,j;R	bg;be:C	76a,K;J$8,K,N;D	N,N;C(G)(N),N;T	N,bf;A	F,E;C	104a,H
C	l1+12(FP),I
C	64a,F;C	88a,N;C	92a,P;C	84a,U;A	K,j;C	108a,K;R	bg;bf:J$12,K,N;D	N,N;C(G)(N),N;T	N,bl;A	F,E;C	104a,H
C	l1+12(FP),I
C	64a,F;C	88a,N;C	92a,P;C	84a,U;A	K,j;C	108a,K;bg:J	H,U,V;J$1,V,f;AH	K,f;n	bh;J$20,j,j;R	bi;bh:A	P,j;bi:D	j,f;C(G)(f),f;T	f,bj;J$1,H,X;W	f,V,V;J$1,V,V;w	K,V,V;Q	X,V;AA	bb;A	c,E;R	ad;bj:A	c,E;R	ad;bk:A	j,K;bl:J$16,K,H;D	H,H;C(G)(H),E;R	ad;bm:J$1,j,j;A	U,H;A	P,U;A	H,P;bn:w$255,P,P;J	U,P,P;J	P<<3,P,P;J	N,P,N;D	j,U;d(G)(U),U;Al$25,N,N;J	N<<2,N,N;M	U,bm;A	P,U;R	b9;bo:J$1,V,V;A	j,H;A	U,j;A	H,U;bp:w$255,U,U;J	j,U,U;J	U<<3,U,U;J	P,U,P;D	V,j;d(G)(j),j;Al$25,P,P;J	P<<2,P,P;M	j,bo;A	U,j;R	as;bq:D	K,U;C(G)(U),U;A$81,V;Ak	j,V,f;J	j<<3,j,j;J	P,j,P;W$1,N,N;Al$25,P,P;J	P<<2,P,P;J	f,P,P;Al$25,P,P;J	P<<2,P,P;AB	P,f,j;Al$18,P,f;J	f,j,j;AB	P,j,P;Al$6,j,f;J	f,P,P;AB	j,P,j;Al$27,P,f;J	f,j,j;AB	j,P,P;Al$8,j,j;J	j,P,P;w	P,N,j;Ah$2,j,f;J	f<<2,f,f;J	U,f,f;D	f,X;C(G)(X),X;M	X,br;A	c,K;R	c3;br:C	K,68a;C	U,100a;C	P,128a;C	N,148a;C	j,124a;A	c,g;R	bt;bs:A	l,X;bt:AE$-2147483648,P,l;Q	l,X;k	bx;C	f,96a;C	g,144a;J$4,f,X;D	X,X;J$12,K,l;D	l,l;C(G)(X),X;C(G)(l),l;T	l,bu;Q	X,I;k	bu;J$8,f,l;D	l,l;C(G)(l),l;M	l,bu;J$12,f,l;D	l,l;C(G)(l),l;T	l,c2;bu:A	X,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,bv;A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	68a,K;C	148a,N;C	128a,P;C	100a,U;C	124a,j;A$81,V;C	96a,f;C	144a,g;R	bx;bv:C	96a,K;J$8,K,N;D	N,N;C(G)(N),N;T	N,bw;A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	148a,N;C	128a,P;C	100a,U;C	124a,j;A$81,V;A	K,f;C	144a,g;C	68a,K;R	bx;bw:J$12,K,N;D	N,N;C(G)(N),N;T	N,c1;A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	148a,N;C	128a,P;C	100a,U;C	124a,j;A$81,V;A	K,f;C	144a,g;C	68a,K;bx:J	g,j,X;J$1,X,l;AH	N,l;n	by;J$20,f,f;R	bz;by:A	U,f;bz:D	f,l;C(G)(l),l;T	l,c0;J$1,g,g;W	l,X,X;J$1,X,X;w	N,X,X;Q	g,X;AA	bs;A	c,K;R	c3;c0:A	c,K;R	c3;c1:A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
A$81,V;A	K,f;c2:J$16,f,K;D	K,K;C(G)(K),K;c3:T	K,ak;A	K,E;R	ad;c4:J$1,V,V;A	j,f;A	U,j;A	f,U;c5:w$255,U,U;J	j,U,U;J	U<<3,U,U;J	P,U,P;D	V,j;d(G)(j),j;Al$25,P,P;J	P<<2,P,P;M	j,c4;A	U,j;R	bq

TEXT ·Fn15942(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),j;C	96(E),V;W	V,j,V;A	32(E),f;Q$65536,V;Ar	aj;W$32,j,j;C	j,80(E);T	F,ag;D	F,j;C(f)(j),j;Q$1,j;n	af
A	E,m+0(FP)
Q	I,F;k	ab;D	I,j;C(f)(j),j;W$2,j,V;C	V,V;s$24,V;AP	a7;A$·Fn15942_jt112(SB),F;D V,AO;A(F)(AO<<3),AO;R(AO);q$0xD28AB71B;q$0xF2A1A9DB;q$0xF2C1535B;R a5;q$0xD289041B;q$0xF2A1A9DB;q$0xF2C0535B;R a4;q$0xD29C837B;q$0xF2A1AB9B;q$0xF2C3535B;R a1;q$0xD298E59B;q$0xF2A1AB3B;q$0xF2D2535B;R a0;q$0xD2935CDB;q$0xF2A1AA7B;q$0xF2D1535B;R a2;q$0xD297D43B;q$0xF2A1AADB;q$0xF2C2D35B;R a3;q$0xD28CA1FB;q$0xF2A1AA3B;q$0xF2D1535B;R a6;q$0xD299517B;q$0xF2A1035B;q$0xF2DD735B;R a8;a0:A$16,F;R	a9;a1:A$36,F;R	a9;a2:A$52,F;R	a9;a3:A$32,F;R	a9;a4:A	c,j;R	aa;a5:A$12,F;R	a9;a6:A$24,F;R	a9;a7:Q$2000,j;n	a8;A	c,j;R	aa;a8:A$20,F;a9:J	I,F,j;D	j,j;C(f)(j),j;aa:A	I,F;A	j,G;A$8682777,K;A	c,N;A	c,P;A	c,U;A$3009,I;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;O ·gcasmFwdFn15919(SB)
A	m+0(FP),j
C	40(j),V;M	V,ad;A$3009,H;R	ai;ab:J$48,F,G;D	G,G;C(f)(G),K;AI$16,K,ac;A	c,H;R	ah;ac:A	G,96a;AE$65536,K,K;C	K,(f)(G);J$64,F,G;D	G,G;C(f)(G),F;A E,8a;S(H,I),16a;C F,24a;O ·Fn15942(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,ae;ad:A	c,E
C E,r0+24(FP)
Y(Z)
ae:A	32(G),H;A	96a,I;C(H)(I),F;AB$65536,F,F;C	F,(H)(I);A	E,H;A	G,E;R	ah;af:A	c,H;R	ah;ag:A	c,H;ah:A	E,j;ai:C	80(j),I;J$32,I,I;C	I,80(j);A	H,E
C E,r0+24(FP)
Y(Z)
aj:O Hp24(SB);ak:AU$0;R	ak

TEXT ·Fn1609(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;M	H,a0;A	c,G;R	a2;a0:D	H,G;C(F)(G),G;M	G,a1;A	c,G;R	a2;a1:D	G,G;C(F)(G),G;a2:
A	E,m+0(FP)
T	G,a6;J$36,G,G;D	G,G;C(F)(G),G;T	G,a3;J$12,G,G;D	G,G;C(F)(G),H;M	H,a4;a3:J$8,I,H;D	H,H;A$1,I;C	I,(F)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a4:
C	I,l1+12(FP)
C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,76a;J$28,E,I;w$-8,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),G;J$16,E,K;D	K,K;C	76a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a5;C	E,72a;A	G,80a;J$20,E,H;A	I,E;C	68a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	72a,E;C	76a,F;A	80a,G;a5:
C	l1+12(FP),H
J$8,H,I;D	I,I;A$262,K;C	K,(G)(I);D	H,H;C	E,(G)(H);J	F,E,H;J$20,H,H;D	H,H;r	c,(G)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a6:A$11,H;A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn1428(SB)
A	m+0(FP),F
C	40(F),F;T	F,a8;a7:A	c,E
C E,r0+16(FP)
Y(Z)
a8:A$-1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn16164(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	aa;a0:A	32(E),G;W$32,F,F;C	F,80(E);A	·_consts+1024(SB),F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	a9;J	F<<4,G,F;u(F),(F,t);A	Ty3(SB),G;s	G,F;k	a8
A	E,m+0(FP)
C	H,l0+8(FP)
A(t),I;A$48,H;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a3;M	E,a1;A	c,H;R	a5;a1:C	E,76a;A	32(I),F;D	E,G;A	G,80a;A	c,(F)(G);J$40,E,K;D	K,K;A	c,(F)(K);J$32,E,K;D	K,K;A	c,(F)(K);J$24,E,K;D	K,K;A	c,(F)(K);J$16,E,K;D	K,K;A	c,(F)(K);J$8,E,K;D	K,K;A	c,(F)(K);A$1,K;C	K,(F)(G);A	I,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn16156(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),F;C	76a,H;J$4,H,G;D	G,G;C	E,(F)(G);T	E,a2;A	80a,G;A$9,K;C	K,(F)(G);R	a5;a2:A	·_consts+112(SB),G;C(F)(G),F;u	56(I),(G,K);s	K,F;AA	a7;J	F<<4,G,F;u(F),(E,t);A	Ty4(SB),F;s	F,E;k	a6;A(t),F;A	I,E;O(F)
A	m+0(FP),I
C	40(I),F;T	F,a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:A	c,H;a5:C	80(I),F;J$32,F,F;C	F,80(I);A	H,E
C E,r0+16(FP)
Y(Z)
a6:A	F,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:AU$0;R	aa

TEXT ·Fn16359(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;T	H,a0;J$1784,H,K;R	a1;a0:J$216,I,K;a1:A	32(E),N;D	K,K;C(N)(K),K;D	K,K;C(N)(K),K;T	K,a4;M	F,a2;A$-1,P;R	a3;a2:D	F,P;C(N)(P),P;a3:
A	E,m+0(FP)
C	F,l2+16(FP)
Q$0,P;AT	ad
C	H,l0+8(FP)
C	I,l1+12(FP)
C	K,72a;A	c,G;R	a6;a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:A	K,E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	72a,K;A	U,G;a6:C	G,76a;M	F,a7;A	c,N;R	aa;a7:AI$31,G,a8;A	c,N;R	aa;a8:D	F,P;C(N)(P),P;Q	P,G;Ar	a9;A	c,N;R	aa;a9:J$4,F,P;D	P,P;C(N)(P),P;J	G<<2,P,P;D	P,P;C(N)(P),N;aa:A	N,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn16638(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,af;Q$1,E;k	ae;A	32(K),N
C	l2+16(FP),E
M	E,ab;A$-1,P;R	ac;ab:D	E,P;C(N)(P),P;ac:C	76a,U;J$1,U,U;Q	U,P;AZ	a5;A	K,E;C	72a,K;ad:J$8,K,I;D	I,I;A	I,80a;C(N)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn19522(SB)
A	m+0(FP),I
C	40(I),F;M	F,af;A	32(I),H;A	80a,I
C	l2+16(FP),F
C	F,(H)(I);A$1,E
C E,r0+24(FP)
Y(Z)
ae:C	E,68a;A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,af;A$9121103,H;A$311,I;A$8749502,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,af;A$20,H;C	68a,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,af;A	c,E
C E,r0+24(FP)
Y(Z)
af:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn16364(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;T	H,a2;A	32(E),F;Q$1,I;k	a0;J$24,H,I;D	I,I;C(F)(I),I;A	c,E;R	a1;a0:Q$2,I;k	a2
C	H,l0+8(FP)
A	F,32a;D	H,I;C(F)(I),I;J$20,H,G;D	G,G;C(F)(G),F;W	F,I,E;A$20,H;T H,gcasmdivs108;AF$1,H;n gcasmdivs108;Aw H,E,E;B gcasmdivd108;gcasmdivs108:S(E,H),8a;O Hp139(SB);C 16a,E;gcasmdivd108:J$1,E,I
C	l0+8(FP),F
J$24,F,G;D	G,G;A	32a,K;C(K)(G),G;Q	I,G;Aa	a2;A	F,H;A	K,F;A	I,E;A	G,I;a1:Q	I,E;AA	a2;J$20,H,G;D	G,G;C(F)(G),G;Ah$2,E,K;J	K<<2,K,K;J	G,K,G;W	E,I,I;R	a4;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:W$1,I,I;J$20,G,G;a4:D	G,K;C(F)(K),K;T	K,a5;J$4,G,K;D	K,K;C(F)(K),K;M	K,a6;a5:Q$1,I;k	a3;R	a2;a6:D	H,H;C	G,(F)(H);A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn16370(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;C	G,76a;W$16,G,K;C	K,80(E);W$4,G,K;D	K,K;A	K,96a;C	c,(F)(K);W$8,G,K;D	K,K;A	K,88a;C	c,(F)(K);W$4,G,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn19981(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3;C	E,84a;C	76a,G;W$8,G,I;A	F,E
C	l1+12(FP),H
A E,8a;S(H,I),16a;O ·gcasmFwdFn19981(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3;A	32(F),G;C	84a,H;AL$31,H,a2;AL$31,E,a1;Q	H,E;k	a0;A	96a,K;C(G)(K),N;A	88a,P;C(G)(P),U;M	H,a7;A	c,E;R	a5;a0:W	E,H,K;R	a4;a1:A$-2,K;R	a4;a2:A$-2,K;R	a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:C	K,80a;A	96a,K;C(G)(K),H;A	F,E;A$9121103,I;A$754,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),G;A	88a,K;C(G)(K),H;A$9121103,I;A$755,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),K;M	K,a3;C	76a,H;C	H,80(G);C	80a,E
C E,r0+16(FP)
Y(Z)
a5:A	E,K;R	a4;a6:W$1,H,H;J$1,N,N;J$1,U,U;a7:D	N,j;d(G)(j),j;D	U,V;d(G)(V),V;Q	j,V;k	a8;Q$1,H;k	a6;A	c,E;R	a5;a8:W	V,j,E;R	a5

TEXT ·Fn16433(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;W$816,G,K;A	32(E),N;C	K,80(E);M	H,a0;A	c,H;R	a7;a0:Q$32,F;Aa	a1;A	c,H;R	a7;a1:D	H,K;C(N)(K),K;T	K,a2;A	c,K;R	a3;a2:A	H,K;a3:M	K,a4;A	c,H;R	a7;a4:
A	E,m+0(FP)
C	G,72a;W$224,G,P;D	P,P;C	F,(N)(P);J$36,H,P;D	P,P;C(N)(P),P;W$808,G,U;D	U,U;C	P,(N)(U);T	F,a5;A	N,80a;C	K,76a;W$220,G,H;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),E
C	72a,G;C	76a,K;A	80a,N;a5:J$2596,K,F;D	F,F;C(N)(F),F;J$604,F,K;D	K,K;C(N)(K),K;D	K,K;C(N)(K),K;Q$1,K;n	a6;A	c,H;R	a7;a6:J$24,F,F;D	F,F;C(N)(F),H;W$808,G,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18716(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a8;Q$0,E;AC	NE,H;A	F,E;C	72a,G;a7:C	G,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a8:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn16454(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	96(E),N;W	N,K,N;Q$65536,N;AV	a0;O Hp24(SB);R	ag;a0:A	32(E),N;W$32,K,K;C	K,80(E);D	H,K;C(N)(K),K;M	K,a1;A$-1,H;R	a8;a1:D	K,P;C(N)(P),P;T	P,a2;A$-1,H;R	a8;a2:
A	E,m+0(FP)
J$8,H,P;D	P,P;J$4,H,U;D	U,U;J$12,H,j;D	j,j;C(N)(P),F;C(N)(U),I;C(N)(j),P;M	P,a3;J$16,H,P;D	P,P;C(N)(P),N;u	56(E),(P,U);s	U,N;AA	af;J	N<<4,P,N;u(N),(N,t);A	Ty5(SB),H;s	H,N;k	ae;A(t),N;A$4100,P;J	P,K,G;A	K,H;O(N)
A	m+0(FP),K
C	40(K),N;T	N,a9;R	a5;a3:Q$1,P;k	a4;J$16,H,P;D	P,P;C(N)(P),N;u	56(E),(P,U);s	U,N;AA	ad;J	N<<4,P,N;u(N),(N,t);A	Ty5(SB),H;s	H,N;k	ac;A(t),N;A$4100,P;J	P,K,G;A	K,H;O(N)
A	m+0(FP),K
C	40(K),N;M	N,a5;R	a9;a4:Q$2,P;k	a7;J$16,H,F;D	F,F;C(N)(F),F;u	56(E),(G,N);s	N,F;AA	ab;J	F<<4,G,F;u(F),(F,t);A	Ty3(SB),H;s	H,F;k	aa;A(t),I;A	K,H;O(I)
A	m+0(FP),I
C	40(I),F;T	F,a6;a5:A	c,E
C E,r0+16(FP)
Y(Z)
a6:A	E,H;A	I,E;R	a8;a7:A$-1,H;a8:A	E,K;A	H,E;a9:C	80(K),H;J$32,H,H;C	H,80(K)
C E,r0+16(FP)
Y(Z)
aa:A	F,E;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	N,E;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	N,E;A	Ty1(SB),I;O	Tsig(SB);af:O	Tbnd(SB);ag:R	ag

TEXT ·Fn16503(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;D	H,K;A	K,80a;C(G)(K),N;M	N,a1;A E,8a;O ·gcasmFwdFn19435(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a8;A	32(H),F;T	E,a0;J$24,E,G;D	G,G;A$10608,K;C	K,(F)(G);a0:A	80a,G;C	E,(F)(G);T	E,a6;A	H,E
C	l1+12(FP),I
A	G,K;A	F,G
C	l2+16(FP),F
a1:M	I,a2;A	c,N;R	a4;a2:D	I,N;C(G)(N),P;M	P,a3;A	c,N;R	a4;a3:W$1,P,U;C	U,(G)(N);J$8,I,N;D	N,N;C(G)(N),j;J$4,I,V;D	V,V;Q$0,j;AC	NE,j;Q$3,P;AC	LT,P;AE	j,P,P;C	P,(G)(N);C(G)(V),N;J	U<<2,N,N;D	N,N;C(G)(N),N;a4:T	N,a5;A	c,H;R	aa;a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a8;A$9133944,H;A$6627,I;A$8542427,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a8;A$20,H;A$524303,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;M	K,a8;A	c,H;a7:A E,8a;C H,16a;O ·gcasmFwdFn17622(SB)
A	m+0(FP),I
C	40(I),I;M	I,a8;A$-1,E
C E,r0+24(FP)
Y(Z)
a8:A	c,E
C E,r0+24(FP)
Y(Z)
a9:A	F,E
C	l1+12(FP),I
C	l2+16(FP),F
A	N,H;A	K,N;A	80a,K;aa:C	H,72a;J$60,N,P;D	P,P;C	c,(G)(P);J$56,N,P;D	P,P;C	F,(G)(P);W$1,F,P;Q$2,P;AP	ab;A	·_consts+1032(SB),P;J	F,P,P;W$1,P,P;D	P,P;d(G)(P),P;J$52,N,U;D	U,U;C	P,(G)(U);ab:C	N,76a;C(G)(K),H;A	N,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn19448(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a8;T	E,af;A	32(F),G
C	l1+12(FP),E
M	E,ac;A	c,K;R	ae;ac:D	E,K;C(G)(K),N;M	N,ad;A	c,K;R	ae;ad:W$1,N,P;C	P,(G)(K);J$8,E,K;D	K,K;C(G)(K),U;J$4,E,j;D	j,j;Q$0,U;AC	NE,U;Q$3,N;AC	LT,N;AE	U,N,N;C	N,(G)(K);C(G)(j),K;J	P<<2,K,K;D	K,K;C(G)(K),K;ae:C	72a,N;J$1,N,N;M	K,a9;A	N,E
C E,r0+24(FP)
Y(Z)
af:A	F,E;C	76a,H;R	a7

TEXT ·Fn16621(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;A$8,H;A$9134275,I;A$5000,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;T	E,a8;C	E,84a;A	32(G),K
C	l0+8(FP),N
J$368,N,P;D	P,P;C(K)(P),P;M	P,a0;J$364,N,P;D	P,P;C(K)(P),P;M	P,a3;a0:D	N,P;C(K)(P),H;J$672,N,N;D	N,N;C(K)(N),F;A	G,E;A$9324027,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18468(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;M	E,a1;A	32(G),I;A	G,H;C	84a,F;R	a4;a1:C	E,80a;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn18458(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a6;A	32(I),F;C	84a,G;D	G,K;C	E,(F)(K);M	E,a2;A	I,H;A	F,I;C	80a,E;A	G,F;R	a5;a2:A	I,E;C	80a,H;A E,8a;C H,16a;O ·gcasmFwdFn18470(SB)
A	m+0(FP),I
C	40(I),I;M	I,a6;C	84a,E
C E,r0+16(FP)
Y(Z)
a3:A	G,E;A E,8a;O ·gcasmFwdFn18693(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a6;A	32(H),I;C	84a,F;J$4,F,G;D	G,G;C	E,(I)(G);M	E,a7;a4:A	c,E;a5:C	E,76a;D	F,F;C(I)(F),I;A	H,E;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn18459(SB)
A	m+0(FP),E
C	40(E),I;M	I,a6;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn18470(SB)
A	m+0(FP),E
C	40(E),I;M	I,a6;C	84a,H;A$9134275,I;A$5021,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),G;T	G,a8;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A	F,E
C E,r0+16(FP)
Y(Z)
a8:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn16622(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;C	G,76a;W$80,G,K;C	K,80(E);D	H,K;C(F)(K),N;T	N,a0
C	H,l0+8(FP)
A	K,80a;A$9380371,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	76a,I;W$48,I,G
A	m+0(FP),F
A	32(F),K;W$32,I,N;D	N,N;A$-1,P;C	P,(K)(N);W$36,I,N;D	N,N;C	E,(K)(N);W$40,I,N;D	N,N;A$9380371,P;C	P,(K)(N);W$44,I,N;D	N,N;A$4,P;C	P,(K)(N);D	G,N;A$8464842,P;C	P,(K)(N);W$68,I,N;W$52,I,P;D	P,P;C	c,(K)(P);W$60,I,U;D	U,U;A	c,(K)(U);D	N,N;A	c,(K)(N);C(K)(P),N;W$12,I,P;D	P,P;C	N,(K)(P);A(K)(U),N;W$20,I,P;D	P,P;A	N,(K)(P);W$68,I,N;D	N,N;A(K)(N),N;W$28,I,I;D	I,I;A	N,(K)(I);A	80a,I;C(K)(I),H;A	F,E
C	l1+12(FP),I
A$32,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18462(SB);C 32a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;M	E,a3;A	32(I),F;A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
C	76a,G;a0:J$4,H,K;D	K,K;C(F)(K),F;M	F,a1;A	c,H;R	a4;a1:C	F,72a;A$9380371,H;A E,8a;C H,16a;O ·gcasmFwdFn18477(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;C	72a,H;A$32,F;A	E,G;A	I,E
C	l1+12(FP),I
A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18689(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a2;C	76a,G;A	E,H;A	K,E;R	a4;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	I,E;C	76a,G;A$1,H;a4:C	G,80(E);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn16879(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
A	32(E),G;J$12,H,K;D	K,K;C(G)(K),K;J$116,K,N;D	N,N;C(G)(N),N;J$40,N,N;D	N,N;d(G)(N),N;AI$3,N,a0;A$1926,I;R	a7;a0:D	K,K;C(G)(K),G;Q$772,G;AV	a1;A$1926,I;R	a7;a1:Q$65536,G;k	a2;A$1926,I;R	a7;a2:
C	I,l1+12(FP)
A	I,H;A$43,I;A$2,F;A E,8a;C H,16a;A I,24a;C F,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),G
C	40(G),K;M	K,a8;M	E,a3;A	G,E;A$1934,I;R	a7;a3:A	G,E
C	l1+12(FP),H
A$2,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18859(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a8;M	E,a4;A	F,E;A$1934,I;R	a7;a4:A	32(F),G
C	l0+8(FP),K
J$36,K,K;D	K,K;C(G)(K),I;A	F,E
C	l1+12(FP),H
A$2,F;A E,8a;C H,16a;A I,24a;C F,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),G
C	40(G),K;M	K,a8;M	E,a5;A	G,E;A$1934,I;R	a7;a5:A	G,E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn18860(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a8;T	E,a6;A$1,E;R	aa;a6:A	I,E;A$1934,I;a7:C	I,100a;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a8;A$9123752,H;C	100a,I;A$8564312,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a8
C	l0+8(FP),H
A$80,I;A$786691,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·Fn16899(SB)
A	m+0(FP),N
C	40(N),N;T	N,a9;a8:A	c,E
C E,r0+32(FP)
Y(Z)
a9:A	c,E;aa:
C E,r0+32(FP)
Y(Z)

TEXT ·Fn16899(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C	80(E),N;C	96(E),P;W	P,N,P;Q$65536,P;AV	a0;O Hp24(SB);R	a8;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	N,68a;A	32(E),P;W$16,N,U;C	U,80(E);W$4,N,N;D	N,N;C	K,(P)(N);A$20,H;A	F,I;A	G,F;A	K,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17931(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),G
C	l0+8(FP),H
J$128,H,K;D	K,K;C(G)(K),N;T	N,a1;J$96,H,N;D	N,N;C(G)(N),N;Q$1,N;n	a5;a1:A$1,I;C	I,(G)(K);J$2720,H,K;D	K,K;C(G)(K),K;T	K,a2;J$64,K,K;D	K,K;C(G)(K),K;T	K,a2;J$2728,H,F;D	F,F;u	56(E),(N,P);C(G)(F),F;s	P,K;AA	a7;J	K<<4,N,G;u(G),(G,t);A	Ty7(SB),K;s	K,G;k	a6;A(t),G;A	F,H;O(G)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),G
C	l0+8(FP),H
A$1,I;a2:J$96,H,K;D	K,K;C	I,(G)(K)
C	l1+12(FP),F
AF$1,F;n	a5;J$2724,H,K;D	K,K;C(G)(K),G;T	G,a5;A$2,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn16348(SB)
A	m+0(FP),G
C	40(G),K;T	K,a4;a3:
Y(Z)
a4:A	G,E;a5:C	68a,H;C	H,80(E)
Y(Z)
a6:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn16918(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;C	80(E),N;C	N,84a;W$16,N,P;C	P,80(E);W$4,N,N;D	N,N;A	N,96a;C	c,(K)(N);J$2216,H,N;D	N,N;C(K)(N),N;J$2220,H,P;D	P,P;C(K)(P),F;C	F,88a;A	I,H;A	N,I;A$1,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18873(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a1;T	E,a0;C	88a,N;J$2,N,N;w$31,N,N;A$32,P;W	N,P,I;C	I,92a;C	84a,N;W$4,N,F;A	K,E
C	l1+12(FP),H
A$1,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18857(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a1;M	E,a3;a0:A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a1;A$9121391,H;A$4450,I;A$8697273,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a1
C	l0+8(FP),H
A$80,I;A$786691,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·Fn16899(SB)
A	m+0(FP),N
C	40(N),P;T	P,a2;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:A	c,E;R	a4;a3:A	32(K),G;A	96a,N;C(G)(N),H;A	K,E;A	c,I;C	92a,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
A	m+0(FP),N
A$1,E;a4:C	84a,H;C	H,80(N)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn16927(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,72a;W$16,K,K;C	K,80(E);J$4,H,K;D	K,K;C(G)(K),K;D	K,N;C(G)(N),H;J$672,K,K;D	K,K;C(G)(K),F;A$9376541,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18003(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;M	E,a0;A	c,E;R	a8;a0:C	E,76a;A	G,E;A E,8a;O ·gcasmFwdFn17984(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a6;M	E,a1;A	c,I;R	a5;a1:C	E,84a;C	76a,I;A	E,F;A	H,E;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn17990(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a6;Q$0,E;AZ	a2;C	84a,E;A	F,H;A	c,I;R	a5;a2:
C	l0+8(FP),G
J$260,G,I;A	F,E;C	84a,H;A$32,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17992(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;Q$0,E;AZ	a3;C	84a,E;A	G,H;A	c,I;R	a5;a3:
C	l0+8(FP),K
J$228,K,I;A	G,E;C	84a,H;A$32,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17992(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;Q$0,E;AZ	a4;C	84a,E;A	G,H;A	c,I;R	a5;a4:C	72a,K;W$4,K,F;A	G,E;C	84a,H
C	l1+12(FP),I
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17994(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;Q$0,E;AC	GT,I;C	84a,E;A	G,H;a5:C	I,80a;A	E,I;A	H,E;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn17985(SB)
A	m+0(FP),E
C	40(E),I;M	I,a6;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn16473(SB)
A	m+0(FP),I
C	40(I),F;T	F,a7;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A	I,G;C	80a,E;a8:C	72a,H;C	H,80(G)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn17000(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),G;W$16,G,K;A	32(E),N;C	K,80(E);C	I,K;AL$31,I,a0;A$8,I;R	a6;a0:A	c,P;W	K,P,K;A$8,I;R	a2;a1:A	P,I;a2:W$1,I,P;J	G,I,U;W$9,U,U;D	U,U;r	K,(N)(U);At$8,K,K;AW	K,a1;A$258,I;a3:
A	E,m+0(FP)
C	G,68a;J$4,H,K;D	K,K;C	I,(N)(K);J	P,G,G;W$8,G,I;A$8,G;W	P,G,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17049(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a4;A	c,E
C E,r0+16(FP)
Y(Z)
a4:C	68a,H;C	H,80(G)
C E,r0+16(FP)
Y(Z)
a5:A	P,I;a6:W$1,I,P;J	G,I,U;W$9,U,U;D	U,U;r	K,(N)(U);At$8,K,K;AW	K,a5;A$2,I;R	a3

TEXT ·Fn17029(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;C	80(E),P;W$32,P,U;C	U,80(E);W$20,P,U;D	U,U;W$16,P,j;C	j,(N)(U);M	I,a0;A$-1,H;R	a4;a0:J$4,I,U;D	U,U;C(N)(U),U;Q$30,U;Aa	a1;A$-1,H;R	a4;a1:A	U,j;w$31,j,j;A$1,V;Ah	j,V,j;A$706998271,V;AH	V,j;n	a2;A$-1,H;R	a4;a2:
A	E,m+0(FP)
C	H,l0+8(FP)
C	P,100a;W$8,P,j;D	j,j;A	j,112a;A	c,(N)(j);A	·_consts+1040(SB),j;J	U,j,U;D	U,U;r(N)(U),U;W$16,P,j;D	j,j;A	j,104a;C	c,(N)(j);J$8,I,j;D	j,j;C(N)(j),j;D	I,V;C(N)(V),F;W$20,P,H;AE$4096,U,G;A	j,I;A$8192,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn17016(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;M	P,a5;AI$31,E,a3;C	100a,P;A	E,H;A	N,E;R	a4;a3:A	32(N),H;A	112a,I;C(H)(I),I
C	l0+8(FP),F
D	F,F;C	I,(H)(F);A	104a,I;C(H)(I),E;C	100a,P;A	E,H;A	N,E;a4:C	P,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a5:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn17079(SB),$144-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),X;C	80(E),g;C	g,128a;W$32,g,l;C	l,80(E);W$24,g,l;D	l,l;r	c,(X)(l);W$28,g,l;D	l,l;C	c,(X)(l);T	G,a2;M	H,a0;W$28,g,H;a0:
C	G,l3+20(FP)
C	H,132a;W$24,g,U;A	c,P;A	c,j;A	K,V;A	N,f;A$-1,K;A	c,N;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;S(j,V),48a;C f,56a;O ·gcasmFwdFn17078(SB);C 64a,E
A	m+0(FP),X
C	40(X),g;M	g,a4;Q$0,E;AT	a1;A	32(X),H;C	132a,I;D	I,I;C(H)(I),H;R	a3;a1:A	X,E;C	132a,H
C	l3+20(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn17098(SB)
A	m+0(FP),F
C	40(F),G;M	G,a4;A	F,X;A	c,H;R	a3;a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9133343,H;A$140,I;A$8709878,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$13,H;A$786690,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),N;M	N,a4;A	K,X;A	c,H;a3:C	128a,I;C	I,80(X);A	H,E
C E,r0+32(FP)
Y(Z)
a4:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn17327(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;AI$31,I,a0;A	c,K;R	a6;a0:A	32(E),G;J$4,H,K;D	K,K;C(G)(K),N;AQ$5,I,$27,P;Q	P,N;AZ	a5
C	H,l0+8(FP)
C	I,l1+12(FP)
A	K,72a;C	P,68a;J$8,H,U;D	U,U;C(G)(U),U;J$1,P,j;C	j,64a;Q	P,U;AZ	a2
A	E,m+0(FP)
A	j,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17310(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;M	E,a1;A	c,K;R	a6;a1:A	32(F),G;A	72a,K;C(G)(K),N;A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
D	68a,P;C	64a,j;a2:Q	P,N;AZ	a3;W	N,P,U;J$1,U,U;Ah$2,U,F;T	F,a3;A	G,80a;D	H,K;C(G)(K),G;J	N<<2,G,H;A	c,I;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
C	l0+8(FP),H
C	l1+12(FP),I
A	80a,G;A	72a,K;D	68a,P;C	64a,j;a3:C	j,(G)(K);R	a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:D	H,H;C(G)(H),H;J	P<<2,H,H;D	H,H;C(G)(H),F;C	I,I;w$31,I,I;A$1,K;Ah	I,K,I;C	I,I;AE	I,F,I;C	I,(G)(H);a6:A	K,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn17364(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C	80(E),N;C	N,96a;W$16,N,P;C	P,80(E);T	G,a0;A	c,K;R	a1;a0:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
A	c,H;A E,8a;C H,16a;O ·gcasmFwdFn17281(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a4;T	E,a3
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	96a,N;A	E,G;A	G,K
A	m+0(FP),E
a1:C	K,100a;W$4,N,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn17363(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;M	P,a4;C	E,92a;A	32(N),I;C	96a,F;W$4,F,G;D	G,G;C(I)(G),I;T	I,a2;A	N,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9132896,H;A$532,I;A$8902000,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$3,H;A$108,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	E,N;a2:A	N,E;C	100a,H;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),I
C	40(I),F;M	F,a4;A	I,K;C	92a,E;R	a6;a3:A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9132896,H;A$525,I;A$8902000,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$3,H;A$524291,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),N;T	N,a5;a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:A	c,E;a6:C	96a,H;C	H,80(K)
C E,r0+24(FP)
Y(Z)

TEXT ·Fn17460(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C	80(E),K;W$16,K,N;A	32(E),P;C	N,80(E);M	G,a0;A	c,H;R	a6;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	K,72a;D	G,G;C(P)(G),G;C	G,76a;D	G,K;A	K,96a;C(P)(K),H;J$4,G,G;D	G,G;A	G,88a;C(P)(G),F;A	c,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17086(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a3;AI$31,E,a1;A	G,E;C	72a,K;A	c,H;R	a6;a1:A	E,H;A$9130604,I;A$143,F;A	G,E;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a3;A	32(G),K;C	72a,N;W$4,N,P;D	P,P;C	E,(K)(P);M	E,a2;A	G,E;A	N,K;A	c,H;R	a6;a2:C	76a,P;J$20,P,P;D	P,P;C	E,(K)(P)
C	l1+12(FP),P
D	P,P;A	P,80a;C	E,(K)(P);A	96a,P;C(K)(P),H;A	88a,P;C(K)(P),F;W$4,N,I;A	G,E;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17086(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a4;a3:A	c,E
C E,r0+24(FP)
Y(Z)
a4:A	32(G),H;C	76a,I;J$16,I,I;D	I,I;C(H)(I),I;D	I,I;C(H)(I),I;M	I,a5;A	G,E;C	72a,K;A	c,H;R	a6;a5:A	80a,F;C(H)(F),F
C	l2+16(FP),K
D	K,K;W	F,I,I;C	I,(H)(K);A	G,E;C	72a,K;A$1,H;a6:C	K,80(E);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn17538(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;A$24142300,H;A E,8a;C H,16a;O ·gcasmFwdFn17099(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a4;C	E,76a;M	E,a0;A$524301,H;A$752,F;R	a2;a0:A	32(I),F
C	l1+12(FP),G
J$28,G,G;D	G,G;C(F)(G),F;A	E,H;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn19984(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;M	E,a1;A	F,I;A$524299,H;A$756,F;R	a2;a1:A	32(F),G;C	76a,K;J$4,K,K;D	K,K;C(G)(K),H
C	l1+12(FP),G
J$4,G,I;A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn17048(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;M	E,a3;A	F,I;A$524301,H;A$760,F;a2:C	H,72a;C	F,68a;A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9133598,H;C	68a,I;A$8603158,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$46,H;C	72a,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;C	76a,H;A$24142300,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17094(SB)
A	m+0(FP),F
C	40(F),F;M	F,a4;A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	32(F),G
C	l0+8(FP),K
D	K,K;A	K,80a;C(G)(K),H;A	F,E;A$24142300,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17094(SB)
A	m+0(FP),F
C	40(F),G;T	G,a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:A	32(F),H;A	80a,I;C	76a,F;C	F,(H)(I);A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn17548(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
r(E),AO;A	H,I;A$-1,F;A	G,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn19807(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a3;AL$31,E,a0;C	E,68a
C	l3+20(FP),H
A	E,I;A	G,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn19808(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3;M	E,a1;a0:
C	l2+16(FP),H
C	l1+12(FP),I
AH	I,H;n	a7;AI$4,I,a7
C	l4+24(FP),E
T	E,a7;A	c,E;R	a9;a1:A	32(F),I;J$4,E,G;D	G,G;C(I)(G),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
C	l2+16(FP),I
C	l1+12(FP),F
AH	F,I;n	ab;AI$5,F,a6;C	E,64a
A	m+0(FP),E
C	l3+20(FP),H
C	l0+8(FP),I
C	68a,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn19807(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a3;AI$31,E,a2;C	64a,E
C	l1+12(FP),F
R	a6;a2:
C	l3+20(FP),H
A	E,I;A	G,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn19808(SB);C 24a,E
A	m+0(FP),F
C	40(F),F;T	F,a4;a3:A	c,E
C E,r0+32(FP)
Y(Z)
a4:T	E,a5;A	c,E;R	a9;a5:C	64a,E
C	l1+12(FP),F
a6:D	F,H;Q$1,E;AC	NE,I;w	H>>6,I,H;M	H,aa;T	E,a8;a7:A$1,E;R	a9;a8:A	c,E;a9:
C E,r0+32(FP)
Y(Z)
aa:A	c,E
C E,r0+32(FP)
Y(Z)
ab:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn17566(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17527(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;M	E,a0;A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9131675,H;A$947,I;A$8803288,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$46,H;A$104,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,a4;A	c,E
C E,r0+24(FP)
Y(Z)
a0:C	E,68a
C	l1+12(FP),H
A	E,I;A	F,E
C	l2+16(FP),F
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17464(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a4;M	E,a1;A	c,E;R	a3;a1:A	G,E;C	68a,H;A$11,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17205(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a4
C	l0+8(FP),H
C	68a,I
C	l1+12(FP),F
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17528(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a4;T	E,a2;A$1,E;R	a3;a2:A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9131675,H;A$958,I;A$8803288,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$46,H;A$103,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	E,G;A	c,E;a3:C	E,64a;A	G,E;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn17223(SB)
A	m+0(FP),I
C	40(I),I;T	I,a5;a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:C	64a,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn17574(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;J$4,H,K;D	K,K;C(G)(K),K;M	K,a2;J$8,H,K;D	K,K;C(G)(K),K;M	K,a0;A$-1,N;R	a1;a0:D	K,N;C(G)(N),N;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
Q$0,N;AT	a3;C	K,84a;J$1,N,N;R	a6;a2:
Y(Z)
a3:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn19439(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),G
C	l0+8(FP),K
D	K,K;C(G)(K),H;A$9128498,I;A$181,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4
C	l0+8(FP),H
A$9128498,I;A$182,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),G;T	G,a2;a4:
Y(Z)
a5:A	32(E),P
C	l0+8(FP),H
C	84a,K;A	G,N;A	P,G;a6:C	N,76a;M	K,a7;A	c,P;R	aa;a7:W$2,N,P;AI$31,P,a8;A	c,P;R	aa;a8:D	K,U;C(G)(U),U;Q	P,U;AZ	a9;A	c,P;R	aa;a9:J$4,K,U;D	U,U;C(G)(U),U;J	P<<2,U,P;D	P,P;C(G)(P),P;aa:C	P,80a;J$8,P,K;D	K,K;C(G)(K),H;A$9128498,I;A$176,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A	32(E),G;C	80a,K;J$4,K,K;D	K,K;C(G)(K),H;A$9128498,I;A$177,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;C	80a,H;A$9128498,I;A$178,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;C	76a,G;W$1,G,G;Q$1,G;AP	a5;C	84a,K;R	a3

TEXT ·Fn17583(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;D	I,G;r(F)(G),G;AL$31,G,a0;J$4,H,K;D	K,K;C(F)(K),K;R	a1;a0:A	I,E
C E,r0+16(FP)
Y(Z)
a1:w$255,G,G;J	G<<1,K,G;D	G,G;AD(F)(G),G;AI$5,G,a4;J$1,I,G;D	G,G;r(F)(G),G;AI$31,G,a2;J$2,I,I;R	a6;a2:J	G<<1,K,G;D	G,G;AD(F)(G),G;AI$3,G,a3;J$1,I,I;R	a6;a3:J$2,I,I;R	a6;a4:A$775,N;AH	N,G;k	a5;J$12,H,N;D	N,N;C(F)(N),N;T	N,a0;AI$12,G,a0;a5:J$1,I,I;a6:D	I,G;r(F)(G),G;AI$31,G,a1;R	a0

TEXT ·Fn17628(SB),$80-12
L
A m+0(FP),E
r(E),AO;A$40,H;A$9133838,I;A$17,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a5;T	E,a1;C	E,68a;A	G,E;A E,8a;O ·gcasmFwdFn19435(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a5;A	32(H),F;T	E,a0;J$24,E,G;D	G,G;A$11134,K;C	K,(F)(G);a0:C	68a,G;J$4,G,K;D	K,K;C	E,(F)(K);T	E,a4;J$8,G,K;D	K,K;A$1,N;C	N,(F)(K);D	G,K;A$27910612,N;C	N,(F)(K);A	·_consts+1048(SB),K;C(F)(K),F;T	F,a3;u	56(H),(K,N);s	N,F;AA	a8;J	F<<4,K,F;u(F),(E,t);A	Ty3(SB),F;s	F,E;k	a7;A(t),I;A	H,E;A	G,H;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a5;M	E,a2;A	I,E;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn17629(SB)
A	m+0(FP),I
C	40(I),I;M	I,a5;a1:A	c,E
C E,r0+8(FP)
Y(Z)
a2:C	68a,E
C E,r0+8(FP)
Y(Z)
a3:A	G,E
C E,r0+8(FP)
Y(Z)
a4:A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a5;A$9133838,H;A$23,I;A$9000734,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a5;A$37,H;A$524303,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;C	68a,H;A$9133838,I;A$24,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),G;T	G,a6;a5:A	c,E
C E,r0+8(FP)
Y(Z)
a6:A	c,E
C E,r0+8(FP)
Y(Z)
a7:A	F,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);AU$0

TEXT ·Fn17632(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;T	H,an
C	I,l1+12(FP)
T	F,a0;A	c,G;R	a1;a0:
C	H,l0+8(FP)
A	c,H;A E,8a;C H,16a;O ·gcasmFwdFn17281(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,ao;T	E,am
C	l0+8(FP),H
A	E,F;A	F,G;A	I,E;a1:C	G,64a;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17637(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ao
C	l1+12(FP),H
T	H,al;Q$0,E;AT	al;W$713,E,I;C	I,I;s$21,I;AP	ag;A$·Fn17632_jt152(SB),H;D I,AO;A(H)(AO<<3),AO;R(AO);q$0xD283D41B;q$0xF2A8D55B;q$0xF2D17BFB;R a2;q$0xD28ABF1B;q$0xF2A85E3B;q$0xF2DD9BFB;R a9;q$0xD29F24DB;q$0xF2A8D47B;q$0xF2D0FBFB;R a3;q$0xD282C2BB;q$0xF2A8D4FB;q$0xF2C1FBFB;R a4;q$0xD29DA1FB;q$0xF2A85D1B;q$0xF2DC1BFB;R a5;q$0xD29F1D1B;q$0xF2A85CBB;q$0xF2CE1BFB;R a6;q$0xD29B7F3B;q$0xF2A85C5B;q$0xF2DD1BFB;R a7;q$0xD28E5CFB;q$0xF2A85E9B;q$0xF2CE9BFB;R a8;q$0xD287FABB;q$0xF2A85DDB;q$0xF2CD1BFB;R aa;q$0xD285365B;q$0xF2A85D7B;q$0xF2DC9BFB;R ab;q$0xD28CE0FB;q$0xF2A85A3B;q$0xF2CE1BFB;R ac;q$0xD287901B;q$0xF2A859DB;q$0xF2DC1BFB;R ad;q$0xD29A381B;q$0xF2A7B47B;q$0xF2C73BFB;R ae;q$0xD2824D5B;q$0xF2A7B55B;q$0xF2C9BBFB;R af;a2:A$24172312,H;R	ai;a3:A$24172328,H;R	ai;a4:A$24172336,H;R	ai;a5:A$24172264,H;R	ai;a6:A$24172224,H;R	ai;a7:A$24172272,H;R	ai;a8:A$24172232,H;R	ai;a9:A	c,I;R	ak;aa:A$24172280,H;R	ai;ab:A$24172240,H;R	ai;ac:A$24172288,H;R	ai;ad:A$24172248,H;R	ai;ae:A$24172296,H;R	ai;af:A$24172256,H;R	ai;ag:Q$409,E;k	ah;A$24172304,H;R	ai;ah:Q$415,E;k	aj;A$24172320,H;ai:A	32(F),I;D	H,G;C(I)(G),I;R	ak;aj:A	c,I;ak:Q$0,I;v	NE,E,c,E;al:C	E,68a;A	F,E;C	64a,H;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),I
C	40(I),I;M	I,ao;C	68a,E
C E,r0+24(FP)
Y(Z)
am:A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,ao;A$9128174,H;A$33,I;A$8873731,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,ao;A$16,H;A$524291,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,ao;A	c,E
C E,r0+24(FP)
Y(Z)
an:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,ao;A$9128174,H;A$26,I;A$8873731,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,ao;A$16,H;A$786690,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;T	K,ap;ao:A	c,E
C E,r0+24(FP)
Y(Z)
ap:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn17672(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
r(E),AO;Q$0,G;v	NE,F,c,K;M	K,a0;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a2;A$9127586,H;A$294,I;A$8585994,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a2;A$16,H;A$786690,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,a2;A	c,E
C E,r0+32(FP)
Y(Z)
a0:
C	I,l1+12(FP)
C	G,l3+20(FP)
A	32(E),G;J$8,I,K;D	K,K;A	K,64a;C(G)(K),H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17312(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;T	E,a6;A	32(F),G;A	64a,K;C(G)(K),K;J$12,K,K;D	K,K;C	c,(G)(K)
C	l1+12(FP),K
J$12,K,K;D	K,K;A	K,64a;C(G)(K),H;A	F,E
C	l3+20(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn17312(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;M	E,a1;A	c,F;R	a5;a1:A	32(F),G;A	64a,K;C(G)(K),K;J$12,K,K;D	K,K;C	c,(G)(K)
C	l1+12(FP),K
J$16,K,K;D	K,K;A	K,64a;C(G)(K),H;A	F,E;A$24142280,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17312(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;T	G,a3;a2:A	c,E
C E,r0+32(FP)
Y(Z)
a3:M	E,a4;A	c,F;R	a5;a4:A	32(F),H;A	64a,I;C(H)(I),I;J$12,I,I;D	I,I;C	c,(H)(I)
C	l1+12(FP),I
J$20,I,I;D	I,I;A$1,F;C	F,(H)(I);a5:A	F,E
C E,r0+32(FP)
Y(Z)
a6:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn17739(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),I;C	96(E),F;W	F,I,F;A	32(E),G;Q$65536,F;AV	a0;O Hp24(SB);R	aa;a0:
A	E,m+0(FP)
W$32,I,I;C	I,80(E);M	H,a1;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9118823,H;A$596,I;A$8413442,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a7;A$16,H;A$786690,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),N;M	N,a7;A	K,I;A	c,E;R	a9;a1:
C	H,l0+8(FP)
J$44,H,I;D	I,I;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn17281(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;M	E,a2;A	c,E;R	a9;a2:C	E,68a
C	l0+8(FP),H
A	E,F;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17736(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;M	E,a3;A	F,I;A	c,E;R	a6;a3:A	32(F),I
C	l0+8(FP),H
J$16,H,G;D	G,G;C(I)(G),I;T	I,a5;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn17737(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;M	E,a4;A	c,E;R	a6;a4:A	I,E
C	l0+8(FP),H
C	68a,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17738(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;M	E,a5;A	F,I;A	c,E;R	a6;a5:A	F,I;A$1,E;a6:C	E,64a;A	I,E;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),I
C	40(I),F;T	F,a8;a7:A	c,E
C E,r0+16(FP)
Y(Z)
a8:C	64a,E;a9:C	80(I),H;J$32,H,H;C	H,80(I)
C E,r0+16(FP)
Y(Z)
aa:R	aa

TEXT ·Fn17742(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	ab;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
A	32(E),G;W$32,F,F;C	F,80(E);D	H,F;C(G)(F),F;J$20,F,F;D	F,F;C(G)(F),F;T	F,a1;u	56(E),(G,K);s	K,F;AA	aa;J	F<<4,G,F;u(F),(F,t);A	Ty2(SB),G;s	G,F;k	a9;A(t),F;O(F)
A	m+0(FP),F
C	40(F),G;M	G,a2;T	E,a7;A	32(F),G;A	F,E
C	l0+8(FP),H
a1:J$8,H,I;D	I,I;A	I,64a;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn17755(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn17761(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;T	F,a3;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	32(I),H;A	64a,F;C	E,(H)(F);M	E,a4
C	l0+8(FP),G
R	a6;a4:J$16,E,G;D	G,G;C(H)(G),G;Q$1172,G;n	a5
C	l0+8(FP),G
R	a6;a5:
C	l0+8(FP),G
J$32,G,K;D	K,K;C(H)(K),N;AE$4,N,N;C	N,(H)(K);J$52,G,K;D	K,K;C(H)(K),N;J$1,N,N;C	N,(H)(K);a6:J$52,G,G;D	G,G;C(H)(G),K;J$1,K,K;C	K,(H)(G);C(H)(F),H;Q$0,H;AC	NE,H;R	a8;a7:A	F,I;A	c,H;a8:C	80(I),F;J$32,F,F;C	F,80(I);A	H,E
C E,r0+16(FP)
Y(Z)
a9:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn17773(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	a7;a0:
A	E,m+0(FP)
A	32(E),G;W$32,F,F;C	F,80(E);D	H,F;C(G)(F),F;J$60,F,K;D	K,K;C(G)(K),K;T	K,a2;D	I,N;C(G)(N),G;Q	F,G;k	a1;u	56(E),(F,G);s	G,K;AA	a6;J	K<<4,F,F;u(F),(F,t);A	Ty2(SB),G;s	G,F;k	a5;A(t),F;O(F)
A	m+0(FP),F
C	40(F),G;M	G,a4;R	a3;a1:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9134136,H;A$847,I;A$8397038,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$16,H;A$101,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),N;M	N,a4;A	K,F;A	c,E;R	a3;a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9134136,H;A$843,I;A$8397038,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$16,H;A$786689,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),N;M	N,a4;A	K,F;A	c,E;a3:C	80(F),H;J$32,H,H;C	H,80(F)
C E,r0+16(FP)
Y(Z)
a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:R	a7

TEXT ·Fn17780(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;D	H,K;C(G)(K),K;J$92,K,N;D	N,N;C(G)(N),N;T	N,a2;D	I,P;C(G)(P),P;Q	K,P;k	a1;J$16,H,K;D	K,K;C(G)(K),K;T	K,a0;J$4,I,P;D	P,P;C(G)(P),G;T	G,a0;Q	K,G;k	a1;a0:u	56(E),(G,K);s	K,N;AA	a6;J	N<<4,G,G;u(G),(G,t);A	Ty0(SB),K;s	K,G;k	a5;A(t),G;O(G)
A	m+0(FP),G
C	40(G),G;M	G,a3
C E,r0+24(FP)
Y(Z)
a1:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9134136,H;A$1002,I;A$8469859,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A$16,H;A$101,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,a3;A	c,E
C E,r0+24(FP)
Y(Z)
a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9134136,H;A$998,I;A$8469859,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A$16,H;A$786689,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;T	K,a4;a3:A	c,E
C E,r0+24(FP)
Y(Z)
a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);AU$0

TEXT ·Fn17786(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;T	H,a6;A	32(E),K;D	H,N;C(K)(N),N;J$4,N,N;D	N,N;C(K)(N),N;Q$407,N;k	a3;J$44,H,N;D	N,N;C(K)(N),N;T	N,a3;J$48,H,N;D	N,N;C(K)(N),P;T	P,a3;J$52,H,P;D	P,P;C(K)(P),U;T	U,a3;J$56,H,U;D	U,U;C(K)(U),U;T	U,a3;J$60,H,H;D	H,H;C(K)(H),H;M	H,a3;T	I,a0;D	I,H;C	U,(K)(H);a0:T	F,a1;C(K)(P),H;D	F,I;C	H,(K)(I);a1:T	G,a2;C(K)(N),H;D	G,I;C	H,(K)(I);a2:A$1,E
C E,r0+24(FP)
Y(Z)
a3:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9134136,H;A$1403,I;A$8573608,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$16,H;A$786689,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;T	K,a5;a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn1780(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;C	80(E),N;W$80,N,P;C	P,80(E);J$32,H,U;D	U,U;C(K)(U),K;M	K,a0;A	c,H;R	a4;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	N,72a;C	P,80a;W$64,N,H;C	H,84a;A$50,I;A$8497425,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11088(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l0+8(FP),H
C	84a,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn15433(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a5;T	E,a3;A	32(F),K;A$1,E;R	a2;a1:A	32(F),N;J$1,K,E;A	N,K;a2:C	E,76a;C	80a,G;D	G,N;C	E,(K)(N);A	F,E;C	84a,H;A$50,I;A$9091689,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11088(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l0+8(FP),H
C	84a,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn15433(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a5;T	E,a3;C	76a,K;Q$1000,K;k	a1;A	F,E;C	72a,N;A	c,H;R	a4;a3:A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
C	84a,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn15353(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a5;C	72a,N;A	E,H;A	G,E;a4:C	N,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a5:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn18044(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;C	80(E),K;W$64,K,N;C	N,80(E);W$16,K,N;D	N,N;A	c,(G)(N);W$24,K,N;D	N,N;A	c,(G)(N);W$32,K,N;D	N,N;A	c,(G)(N);W$40,K,N;D	N,N;A	c,(G)(N);W$48,K,P;D	P,P;A	c,(G)(P);W$52,K,P;D	P,P;C	c,(G)(P);J$92,H,P;D	P,P;C(G)(P),U;AE$256,U,U;C	U,(G)(P);D	H,P;C(G)(P),U;T	U,a0;J$36,U,U;D	U,U;C(G)(U),U;T	U,a2;a0:
A	E,m+0(FP)
C	K,68a;W$48,K,F;W$36,K,U;D	U,U;A$-4294967292,j;A	j,(G)(U);W$52,K,U;C	U,(G)(N);W$44,K,K;D	K,K;A$2,N;C	N,(G)(K);D	F,K;A$8859218,N;C	N,(G)(K);C(G)(P),K;J$144,H,N;D	N,N;C(G)(N),I;A	K,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18394(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a1;Q$0,E;AC	NE,H;A	G,E;C	68a,K;R	a3;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:A$1,H;a3:C	K,80(E);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn1818(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,80a;W$16,K,N;C	N,80(E);J$28,H,N;D	N,N;C(G)(N),N;Q$1,N;k	a3;J$56,H,N;D	N,N;d(G)(N),N;J$48,H,P;Q$4,N;k	a0;D	P,N;A(G)(N),N;W$8,K,P;D	P,P;A	N,(G)(P);R	a1;a0:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	P,84a;W$8,K,I;A	P,H;A$1,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;T	E,a2;A	32(G),K;C	80a,P;W$8,P,U;D	U,U;A(K)(U),N;A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
A	K,G;a1:J$16,H,K;D	K,K;C(G)(K),G;W$80,G,H;A	N,F;A E,8a;S(H,I),16a;A F,24a;O ·gcasmFwdFn1812(SB)
A	m+0(FP),G
C	40(G),K;M	K,a6;R	a5;a2:A	G,E;A$9,H;A$1,I;C	84a,F;R	a4;a3:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a6;A$1,H;A	c,I;A	c,F;a4:A	c,G;A	F,K;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),P;M	P,a6;A	N,G;a5:C	80a,E;C	E,80(G)
Y(Z)
a6:
Y(Z)

TEXT ·Fn1826(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$28,H,K;D	K,K;C(G)(K),K;Q$1,K;k	a5;J$56,H,K;D	K,K;d(G)(K),K;J$48,H,H;C	H,84a;Q$6,K;k	a0;D	H,K;C(G)(K),K;T	K,a2;R	a1;a0:A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11520(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;T	E,a4;A	32(F),G;A	E,K;A	F,E;a1:J$16,K,I;D	I,I;C(G)(I),I;C	I,80a;J$20,K,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	80a,I;Q	I,E;k	a3
A	m+0(FP),E
A	32(E),G;a2:A	·_consts+128(SB),K;C(G)(K),H;A$8565793,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;M	G,a7
Y(Z)
a3:
A	m+0(FP),F
a4:A	F,E;A$9,H;A$1,I;A$16,F;C	84a,G;R	a6;a5:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a7;A$1,H;A	c,I;A	c,F;A	c,G;a6:A	G,K;A	F,G;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;M	N,a7
Y(Z)
a7:
Y(Z)

TEXT ·Fn18342(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;A$84,H;A$9118763,I;A$23,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a1;T	E,a5;A	32(G),K;D	E,N
C	l0+8(FP),P
C	P,(K)(N);J$8,E,N;D	N,N;d(K)(N),P;w$254,P,P
C	l2+16(FP),U
w$1,U,U;AE	U,P,P;r	P,(K)(N)
C	l1+12(FP),N
Q$3,N;AP	a0;A	·_consts+1056(SB),P;J	N,P,P;D	P,P;d(K)(P),P;J$72,E,U;D	U,U;C	P,(K)(U);a0:J$80,E,P;D	P,P;A$1,U;C	U,(K)(P);J$76,E,P;D	P,P;C	N,(K)(P)
C	l3+20(FP),H
T	H,a4;C	E,68a;A	G,E;A$9118763,I;A$50,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18840(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a1;A	32(G),K;C	68a,N;J$4,N,P;D	P,P;C	E,(K)(P);M	E,a3;A	G,E;A	c,H;A$9118763,I;A$57,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a1;C	68a,H;A$9118763,I;A$60,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),G;T	G,a2;a1:A	c,E
C E,r0+24(FP)
Y(Z)
a2:A	c,E
C E,r0+24(FP)
Y(Z)
a3:A	N,E
C E,r0+24(FP)
Y(Z)
a4:
C E,r0+24(FP)
Y(Z)
a5:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn18417(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;J$4,I,N;D	N,N;A	N,80a;C(K)(N),P;C	P,68a;T	P,a0;A	P,F;R	a1;a0:
C	H,l0+8(FP)
C	I,l1+12(FP)
D	I,F;C(K)(F),H;A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18438(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a5;A	32(F),K;A	80a,N;C	E,(K)(N);T	E,a4
C	l0+8(FP),H
C	l1+12(FP),I
C	68a,F;A	E,P
A	m+0(FP),E
a1:D	H,U;C(K)(U),U;T	U,a3;D	I,N;A	N,72a;C(K)(N),N;J$8,I,U;D	U,U;C(K)(U),F;A	P,I;A	H,G;A	N,H;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18444(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a5;Q$0,E;AC	NE,F;C	68a,H;M	H,a2;M	E,a2;A	32(K),F;A	72a,G;C(F)(G),H;A	80a,G;C(F)(G),I;A	K,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn18439(SB)
A	m+0(FP),F
C	40(F),G;M	G,a5;A	32(F),H;A	80a,I;C	c,(H)(I);A	c,F;a2:A	F,E
C E,r0+16(FP)
Y(Z)
a3:A$1,E
C E,r0+16(FP)
Y(Z)
a4:A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a5;A$9133552,H;A$37,I;A$8467962,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a5;A$6,H;A$524294,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;T	K,a6;a5:A	c,E
C E,r0+16(FP)
Y(Z)
a6:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn18475(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),I;C	I,72a;W$16,I,I;C	I,80(E);A$4,H;STP(E,H),8a;O ·gcasmFwdFn18804(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;M	E,a0;A	I,F;C	72a,G;A	c,E;R	a4;a0:A	I,E
C	l1+12(FP),H
A$2,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn19043(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;A	32(F),I;C	72a,G;W$4,G,K;D	K,K;C	E,(I)(K);M	E,a4;A	K,80a;A	F,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn18764(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;C	E,76a;A	E,H;A	I,E
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn18763(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;M	E,a1;A	F,E;A E,8a;O ·gcasmFwdFn17932(SB);C 16a,E
A	m+0(FP),E
C	40(E),H;M	H,a2
C	l0+8(FP),H
C	l1+12(FP),I
A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18049(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a2;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn18028(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;A E,8a;O ·gcasmFwdFn17933(SB);C 16a,E
A	m+0(FP),E
C	40(E),H;M	H,a2;C	76a,H
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn18763(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;M	E,a1;C	72a,G;A	c,E;R	a4;a1:C	72a,K;W$4,K,G;C	76a,H;A	E,I;A	F,E;A$11525,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18762(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;T	N,a3;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	32(K),H;A	80a,I;C(H)(I),H;Q$0,E;v	NE,H,c,H;A	K,F;C	72a,G;A	H,E;a4:C	G,80(F)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn18478(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),I;C	I,72a;W$16,I,I;C	I,80(E);A$8,H;STP(E,H),8a;O ·gcasmFwdFn18804(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;M	E,a0;A	I,F;C	72a,G;A	c,E;R	a4;a0:A	I,E
C	l1+12(FP),H
A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn19043(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;A	32(F),I;C	72a,G;W$4,G,K;D	K,K;C	E,(I)(K);M	E,a4;A	K,80a;A	F,E
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn18764(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;C	E,76a;A	E,H;A	I,E
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn18763(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;M	E,a1;A	F,E;A E,8a;O ·gcasmFwdFn17932(SB);C 16a,E
A	m+0(FP),E
C	40(E),H;M	H,a2
C	l0+8(FP),H
C	l1+12(FP),I
A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18003(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a2;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn17981(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;A E,8a;O ·gcasmFwdFn17933(SB);C 16a,E
A	m+0(FP),E
C	40(E),H;M	H,a2;C	76a,H
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn18763(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;M	E,a1;C	72a,G;A	c,E;R	a4;a1:C	72a,K;W$4,K,G;C	76a,H;A	E,I;A	F,E;A$11526,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18762(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;T	N,a3;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	32(K),H;A	80a,I;C(H)(I),H;Q$0,E;v	NE,H,c,H;A	K,F;C	72a,G;A	H,E;a4:C	G,80(F)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn18504(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;A E,8a;S(H,I),16a;O ·gcasmFwdFn18496(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a1;Q$0,E;AT	a2;A	32(F),G
C	l2+16(FP),K
J$4,K,N;D	N,N;C(G)(N),N;Q$2,N;k	a0
C	l0+8(FP),H
Q$4,H;k	a3;J$24,K,I;D	I,I;C(G)(I),N;R	a5;a0:A	c,E;R	a2;a1:A	c,E
C E,r0+24(FP)
Y(Z)
a2:
C E,r0+24(FP)
Y(Z)
a3:A	F,E
C	l1+12(FP),I
A	K,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;M	G,a1;R	a2;a4:A	P,N;a5:J$1,N,P;D	N,U;r(G)(U),U;w$255,U,j;Q$32,j;k	a6;A	P,N;R	a5;a6:W$14,U,V;AF$6,V;AP	a4;Q$43,j;k	a7;A$1,E;R	a8;a7:Q$45,j;k	a9;A	c,E;a8:D	P,j;r(G)(j),U;R	aa;a9:A	N,P;A$1,E;aa:W$48,U,N;Q$9,N;AP	ab;J$1,P,P;A	c,U;R	aj;ab:A	c,N;ac:T	E,ad;A	c,P;W	N,P,N;R	ae;ad:A	c,P;ae:Q$3,N;AP	af;A	·_consts+1064(SB),U;J	N<<2,U,N;D	N,N;C(G)(N),N;D	N,N;C(G)(N),N;R	ag;af:A	c,N;ag:C	N,(G)(I);M	N,ah;A	F,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a1;A$9131175,H;A$1081,I;A$8916045,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a1;A$6,H;A$222,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,a1;A	c,E
C E,r0+24(FP)
Y(Z)
ah:A	F,E;A	N,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),F
A	32(F),I
C	l2+16(FP),K
J$20,K,G;D	G,G;C	E,(I)(G)
C	l0+8(FP),H
R	a3;ai:J$1,P,P;A	U,j;A	N,U;A	j,N;aj:J	U,U,U;J	U<<2,U,U;W	N,U,N;D	P,U;r(G)(U),U;W$48,U,U;Q$10,U;Aj	ai;R	ac

TEXT ·Fn18539(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$2,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$44,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn1854(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;D	H,F;C(I)(F),H;C	H,44a;J$12,H,F;D	F,F;C(I)(F),F;T	F,a1;D	F,G;C(I)(G),K;W$1,K,N;C	N,(I)(G);Q$1,K;n	a0;J$4,F,G;D	G,G;C(I)(G),I;A$-1008,G;AH	G,I;k	a1;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;C	44a,H;R	a1;a0:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;C	44a,H;a1:A E,8a;C H,16a;O ·gcasmFwdFn11603(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I;C	44a,H;J$16,H,F;D	F,F;C(I)(F),G;T	G,a3;A	F,48a;D	G,K;C(I)(K),N;W$1,N,P;C	P,(I)(K);Q$1,N;n	a2;J$4,G,K;D	K,K;C(I)(K),K;A$-1008,N;AH	N,K;k	a3;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I;C	44a,H;A	48a,F;R	a3;a2:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I;C	44a,H;A	48a,F;a3:C	c,(I)(F);J$8,H,F;D	F,F;A	c,(I)(F);D	H,F;A	c,(I)(F);A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;M	I,a4
Y(Z)
a4:
Y(Z)

TEXT ·Fn18540(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$3,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$40,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18541(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$4,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$36,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18542(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$5,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$32,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18543(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$6,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$28,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18544(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$7,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$24,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18545(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$8,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$20,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18548(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$2,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$92,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18549(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$3,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$88,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18550(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$4,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$84,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18551(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$5,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$80,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18552(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$6,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$76,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18553(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$7,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$72,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18554(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),I;C	80(E),G;C	G,64a;W$96,G,G;C	G,84a;C	G,80(E);J$24,F,F;D	F,F;A	F,96a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;Q$6,E;n	a1;A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18585(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;Q$912,E;n	a0;C	64a,G;A	c,E;R	aa;a0:A	32(I),F;a1:A	96a,G;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn18491(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F;J$72,E,G;D	G,G;A	G,88a;C(F)(G),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E;Q$0,E;v	GT,E,c,I;Q$8,I;AA	a2
A	m+0(FP),I
R	a9;a2:
A	m+0(FP),E
A	32(E),I;A	88a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19452(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;Q$0,E;AT	a3;C	64a,G;W$48,G,K;C	84a,N;AE	N,K,P;T	P,ab;C	E,68a;A	c,H;R	ad;a3:A	c,E;a4:T	E,a9;C	64a,G;W$68,G,K;D	K,K;C(F)(K),K;M	K,a5;A	c,E;R	aa;a5:
C	l2+16(FP),N
J$32,N,P;D	P,P;C(F)(P),P;J$4,P,P;D	P,P;C(F)(P),P;Q$2,P;n	a6;A	c,E;R	aa;a6:A	96a,G;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18495(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	G,I;C	64a,G;R	aa;a9:C	64a,G;A	c,E;aa:C	G,80(I)
C E,r0+24(FP)
Y(Z)
ab:A$1,E;R	a4;ac:J$4,P,P;J$4,U,U;A	F,I;A	N,H;A	G,F;A	P,K;A	U,N;ad:C	H,80a;C	N,72a;C	K,76a;A	88a,G;C(F)(G),F;A	I,E;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn19453(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;C	64a,K;Q$48,K;n	ae;J$4,E,N;D	N,N;C(G)(N),N;C	76a,P;D	P,U;C	N,(G)(U);R	af;ae:C	76a,P;af:Q$96,K;n	ag;J$8,E,N;D	N,N;C(G)(N),N;C	72a,U;D	U,j;C	N,(G)(j);R	ah;ag:C	72a,U;ah:C	80a,N;J$1,N,N;C	68a,j;Q	N,j;k	ac;A	F,I;A	G,F;A	K,G;R	ab

TEXT ·Fn18566(SB),$96-12
L
A m+0(FP),E
r(E),AO;A$84,H;A$9133819,I;A$1437,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18827(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a2;T	E,a5;C	E,76a;A	32(G),H;J$20,E,I;D	I,I;A$1,F;C	F,(H)(I);D	E,I;A	c,(H)(I);A	G,E;A E,8a;O ·gcasmFwdFn19029(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a2;A	32(H),G;C	76a,I;J$24,I,K;D	K,K;A	K,80a;C	E,(G)(K);M	E,a0;A$1450,E;R	a1;a0:J$32,I,K;D	K,K;A$1,N;C	N,(G)(K);J$40,I,F;A	H,E;A$17,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18786(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a2;M	E,a4;A	G,H;A$1457,E;a1:C	E,72a;A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a2;A$9133819,H;C	72a,I;A$8436509,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a2;A$6,H;A$524303,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;M	K,a2;A	32(E),I;A	80a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19031(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;C	76a,H;A$9133819,I;A$1466,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),G;T	G,a3;a2:A	c,E
C E,r0+8(FP)
Y(Z)
a3:A	c,E
C E,r0+8(FP)
Y(Z)
a4:C	76a,E
C E,r0+8(FP)
Y(Z)
a5:A	c,E
C E,r0+8(FP)
Y(Z)

TEXT ·Fn18619(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),N;C	N,84a;W$16,N,P;A	32(E),U;C	P,80(E);T	H,a2;D	H,P;C(U)(P),P;T	P,a0;J$48,H,P;D	P,P;C(U)(P),P;T	P,a1;a0:A	F,G;A$14762,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18420(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a4;R	a3;a1:W$4,N,P;D	P,P;C	F,(U)(P);W$8,N,P;D	P,P;A$14762,j;C	j,(U)(P);J$8,H,P;D	P,P;C(U)(P),P;J$148,P,P;D	P,P;C(U)(P),P;u	56(E),(U,j);s	j,P;AA	a6;J	P<<4,U,P;u(P),(P,t);A	Ty8(SB),U;s	U,P;k	a5;A(t),P;W$8,N,I;A$11590,F;A	c,G;A	c,K;O(P)
A	m+0(FP),N
C	40(N),P;M	P,a4;A	N,K;R	a3;a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a4;A$9126013,H;A$386,I;A$8466025,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$6,H;A$786690,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),N;M	N,a4;A	c,E;a3:C	84a,H;C	H,80(K)
C E,r0+24(FP)
Y(Z)
a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:A	P,E;A	U,H;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);AU$0

TEXT ·Fn18912(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),N;C	80(E),P;C	P,92a;W$16,P,U;C	U,80(E);W$4,P,U;D	U,U;A	U,96a;C	F,(N)(U);W$4,P,F;A	c,G;A$4,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn18913(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;M	P,a2;T	E,a1;A	32(N),H
C	l0+8(FP),I
J$12,I,F;D	F,F;C(H)(F),F;A	96a,G;C(H)(G),G;Q	F,G;AP	a4;J$8,I,I;D	I,I;C(H)(I),I;T	F,a0;A	I,E;A	F,K;R	a8;a0:A	I,E;R	a6;a1:A	c,E;R	a3;a2:A	c,E
C E,r0+24(FP)
Y(Z)
a3:C	92a,H;C	H,80(N)
C E,r0+24(FP)
Y(Z)
a4:Q	G,F;AA	a5
C	l1+12(FP),I
D	I,I;C(H)(I),I;J	I,F,I;D	I,I;r	c,(H)(I);A$1,E;R	a3;a5:A	N,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a2;A$9123201,H;A$1403,I;A$8847527,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a2;A$15,H;A$128,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),N;M	N,a2;A	K,N;A	c,E;R	a3;a6:W	E,I,F;R	a4;a7:W$1,F,F;J$1,I,I;a8:D	I,P;d(H)(P),P;T	P,a6;Q$1,F;k	a7;J	K,E,I;R	a6

TEXT ·Fn18951(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C	80(E),K;C	96(E),N;W	N,K,N;Q$65536,N;Ar	a0;W$32,K,K;A	32(E),N;C	K,80(E);A	c,K;R	a3;a0:O Hp24(SB);a1:AU$0;R	a1;a2:J$8,I,I;a3:D	I,P;C(N)(P),P;T	P,a4;Q$4,P;k	a2;J$4,I,P;D	P,P;C(N)(P),K;R	a2;a4:M	K,a5;A	c,H;R	a9;a5:u	56(E),(N,P);C	K,K;s	P,K;AA	af;J	K<<4,N,K;u(K),(K,t);A	Ty3(SB),N;s	N,K;k	ae
A	E,m+0(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a7;A	E,H;A	I,E;A$18,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18739(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;M	E,a6;A	F,E;A	c,H;R	a9;a6:A	32(F),G;J$4,E,K;D	K,K;J$28,E,N;D	N,N;C(G)(N),N;u	56(F),(P,U);C(G)(K),H;s	U,N;AA	ad;J	N<<4,P,G;u(G),(G,t);A	Ty3(SB),N;s	N,G;k	ac;C	E,76a;A	K,80a;A(t),I;A	F,E;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),F
C	l3+20(FP),G
D	G,G;C	E,(F)(G);C	76a,G;J$32,G,G;D	G,G;C(F)(G),G;u	56(I),(K,N);A	80a,P;C(F)(P),H;s	N,G;AA	ab;J	G<<4,K,F;u(F),(E,t);A	Ty3(SB),F;s	F,E;k	aa;A(t),F;A	I,E;O(F)
A	m+0(FP),I
C	40(I),F;T	F,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	32(I),H
C	l2+16(FP),F
D	F,F;C	E,(H)(F);A	I,E;A$1,H;a9:C	80(E),I;J$32,I,I;C	I,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
aa:A	F,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	G,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);af:O	Tbnd(SB);AU$0

TEXT ·Fn19127(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C	80(E),U;C	96(E),j;W	j,U,j;Q$65536,j;AV	a0;O Hp24(SB);R	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,l3+20(FP)
C	U,104a;A	32(E),j;W$16,U,V;C	V,80(E);W$8,U,V;D	V,V;A	V,112a;C	c,(j)(V);W$8,U,H;W$12,U,U;A	I,G;A	N,P;A	U,I;A	K,N;A	F,K;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;C P,40a;O ·gcasmFwdFn19115(SB);C 48a,E
A	m+0(FP),U
C	40(U),j;M	j,a3;T	E,a5;A	32(U),G;A	112a,K;C(G)(K),N;C	104a,P;W$4,P,j;D	j,j;C	N,(G)(j);W$12,P,N;D	N,N;u	56(U),(j,V)
C	l0+8(FP),f
C(G)(N),F;s	V,f;AA	a8;J	f<<4,j,G;u(G),(E,t);A	Ty0(SB),H;s	H,E;k	a7;A(t),G;W$4,P,I;A	U,E
C	l3+20(FP),H
O(G)
A	m+0(FP),G
C	40(G),K;M	K,a3;C	E,108a;T	E,a1;A	32(G),K;R	a2;a1:A	G,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9128695,H;A$33,I;A$8700899,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A$9,H;A$524301,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K;A	E,G;a2:A	112a,N;C(K)(N),H;A	G,E;A$9128695,I;A$34,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),K;T	K,a4;a3:A	c,E
C E,r0+32(FP)
Y(Z)
a4:A	G,U;C	108a,E;R	a6;a5:A	c,E;a6:C	104a,H;C	H,80(U)
C E,r0+32(FP)
Y(Z)
a7:A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn19274(SB),$64-12
L
A m+0(FP),E
r(E),AO;A$28164220,H;A$11857,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn19032(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a6;M	E,a0;A	c,F;R	a5;a0:A	32(F),H;A	·_consts+1072(SB),I;C(H)(I),I;M	I,a1;A	c,F;R	a5;a1:A	·_consts+1080(SB),I;C(H)(I),I;M	I,a2;A	c,F;R	a5;a2:D	I,I;C(H)(I),I;Q$1,I;k	a4;A	·_consts+1088(SB),I;C(H)(I),F;M	F,a5;k	a3;A$27910808,F;C	F,(H)(I);R	a5;a3:A	c,F;R	a5;a4:A	c,F;a5:A	F,E
C E,r0+8(FP)
Y(Z)
a6:A	c,E
C E,r0+8(FP)
Y(Z)

TEXT ·Fn19421(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;M	H,a0;A	c,H;R	ab;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A$9420218,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18072(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;T	E,a1;A	32(F),H;A$24343680,E;R	aa;a1:A	F,E
C	l0+8(FP),H
A$9394632,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18072(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;T	E,a2;A	32(F),H;A$24343688,E;R	aa;a2:A	F,E
C	l0+8(FP),H
A$9380767,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18072(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;T	E,a3;A	32(F),H;A$24343696,E;R	aa;a3:A	F,E
C	l0+8(FP),H
A$9392597,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18072(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;T	E,a4;A	32(F),H;A$24343704,E;R	aa;a4:A	F,E
C	l0+8(FP),H
A$9409957,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18072(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;T	E,a5;A	32(F),H;A$24343712,E;R	aa;a5:A	F,E
C	l0+8(FP),H
A$9394448,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18072(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;T	E,a6;A	32(F),H;A$24343720,E;R	aa;a6:A	F,E
C	l0+8(FP),H
A$9380461,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18072(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;T	G,a8;a7:A	c,E
C E,r0+16(FP)
Y(Z)
a8:M	E,a9;A	c,H;R	ab;a9:A	32(F),H;A$24343728,E;aa:D	E,I;C(H)(I),H;ab:A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn19602(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn19601(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a4;M	E,a0;A	c,E;R	ac;a0:A	32(G),H;J$4,E,I;D	I,I;C(H)(I),F;M	F,a1;A	c,E;R	ac;a1:A	I,64a;D	F,K;C(H)(K),K;M	K,a2;J$4,F,F;D	F,F;C(H)(F),H;T	H,a3;A	c,E;R	ac;a2:Q$1,K;k	a3;J$4,F,F;D	F,F;C(H)(F),H;T	H,a3;A	H,E;R	ac;a3:A	G,E;A E,8a;O ·gcasmFwdFn19435(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;T	I,a5;a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:A	32(H),H;T	E,a6;J$24,E,I;D	I,I;A$12035,F;C	F,(H)(I);a6:M	E,a7;A	c,E;R	ac;a7:
C	l1+12(FP),I
Q$1,I;k	a8;A$12036,I;R	a9;a8:Q$2,I;k	ab;A$12037,I;a9:J$16,E,F;D	F,F;C(H)(F),G;Q	G,I;n	aa;D	E,G;C(H)(G),G;Q$2,G;Ar	aa;J$8,E,G;D	G,G;C	c,(H)(G);aa:C	I,(H)(F);ab:A	64a,I;C(H)(I),I;J$4,I,F;D	F,F;C	E,(H)(F);D	I,I;A$1,F;C	F,(H)(I);ac:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn19779(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
M	F,a0;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a2;A$9134697,H;A$51,I;A$9280771,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a2;A$34,H;A$107,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,a2;A	c,E
C E,r0+24(FP)
Y(Z)
a0:
C	F,l2+16(FP)
A$12,H;A E,8a;C H,16a;O ·gcasmFwdFn17054(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;M	E,a1;A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a2;A$9134697,H;A$55,I;A$9280771,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a2;A$34,H;A$524301,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,a2;A	c,E
C E,r0+24(FP)
Y(Z)
a1:C	E,68a;A	I,E
C	l2+16(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	68a,H
C	l2+16(FP),I
A	E,F
A	m+0(FP),E
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17049(SB);C 32a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;M	E,a4;A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a2;A$9134697,H;A$59,I;A$9280771,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a2;A$34,H;A$524301,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;M	K,a2;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn17052(SB)
A	m+0(FP),I
C	40(I),I;T	I,a3;a2:A	c,E
C E,r0+24(FP)
Y(Z)
a3:A	c,E
C E,r0+24(FP)
Y(Z)
a4:C	68a,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn19796(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
A	32(E),N;AI$15,K,a6;Q	I,G;Aj	a0;A	I,E;A	H,K;R	a5;a0:A	H,E;A	I,P;R	a2;a1:J$1,H,H;a2:D	H,U;d(N)(U),U;T	U,a4;AH$16,K;AC	NE,j;Q$46,U;AC	EQ,U;AH	U,j;k	a3;W$1,I,I;Q	I,G;Aj	a1;W	G,P,I;J	I,E,H;A	G,I;R	a8;a3:A	E,K;A	P,E;R	a5;a4:A	E,K;A	P,E;a5:Q	I,G;n	a7;A	K,H;A	E,I;a6:Q	I,G;n	a8;A	c,H;R	aa;a7:A	G,I;a8:M	I,ac;A	c,E;a9:Q$0,E;AC	EQ,H;aa:A	H,E
C E,r0+32(FP)
Y(Z)
ab:W$1,I,I;J$1,H,H;J$1,F,F;ac:D	H,G;d(N)(G),G;D	F,K;d(N)(K),K;Q	G,K;k	ad;Q$1,I;k	ab;A	c,E;R	a9;ad:W	K,G,E;R	a9

TEXT ·Fn19827(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;W$224,G,K;A	32(E),N;C	K,80(E);T	H,a1;W$196,G,K;D	K,K;C	I,(N)(K);J$8,F,P;D	P,P;A(N)(P),P;W$212,G,U;D	U,U;A	P,(N)(U);D	F,F;A(N)(F),F;W$220,G,P;D	P,P;A	F,(N)(P);D	H,F;C(N)(F),P;Q$0,P;AT	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	G,68a;A	K,96a;A	F,88a;W$220,G,I;C	I,72a;A	c,P;R	a3;a0:A	c,H;R	a2;a1:A	c,H;a2:C	G,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a3:AI$31,P,a4;A	c,U;R	a6;a4:C(N)(F),U;Q	U,P;Ar	a5;A	c,U;R	a6;a5:J$4,H,U;D	U,U;C(N)(U),U;J	P<<2,U,U;D	U,U;C(N)(U),U;a6:M	U,a7;A$-1,j;A$1,V;R	aa;a7:C	U,84a;C	P,80a;J$8,U,j;D	j,j;C(N)(j),j;w$256,j,j;W$216,G,V;D	V,V;C(N)(V),V;w$256,V,V;Q	j,V;n	a8;Q$0,j;A$-1,j;A$1,V;v	NE,j,V,f;R	a9;a8:C	j,76a;J$4,U,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn17056(SB);C 24a,E;A	c,F;W	E,F,G
A	m+0(FP),K
A	32(K),N;C	76a,P;Q$0,P;v	NE,G,E,f;A	K,E
C	l0+8(FP),H
C	72a,I;A	88a,F;C	68a,G;A	96a,K;C	80a,P;C	84a,U;A$-1,j;A$1,V;a9:M	f,aa;J$28,U,F;D	F,F;C(N)(F),H;C(N)(K),I;A E,8a;S(H,I),16a;O ·gcasmFwdFn19817(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ac;T	E,ab;A	32(F),N;A	F,E
C	l0+8(FP),H
C	72a,I;A	88a,F;C	68a,G;A	96a,K;C	80a,P;A$-1,j;A$1,V;aa:J$1,P,P;C(N)(F),U;Q	P,U;AZ	a3;A	c,H;R	a2;ab:A	F,E;C	68a,G;C	84a,H;R	a2;ac:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn19856(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;C	G,60a;W$32,G,K;C	K,80(E);J$12,I,K;D	K,K;A	K,64a;C(F)(K),N;T	N,a0;J$4,I,P;D	P,P;C(F)(P),P;T	P,a2;a0:
C	I,l1+12(FP)
A	I,H;A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn19981(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3;AI$31,E,a1;C	60a,I;A	c,H;R	a6;a1:A	32(F),G;A	64a,K;C(G)(K),N;A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
A	G,F;C	60a,G;a2:W$12,G,K;D	K,K;C	N,(F)(K);W$24,G,K;D	K,K;A$34359738376,N;A	N,(F)(K);W$16,G,K;D	K,K;W$12,G,N;C	N,(F)(K);J$16,I,K;D	K,K;C(F)(K),K;W$8,G,N;D	N,N;C	K,(F)(N);J$4,H,K;D	K,K;C(F)(K),H;W$24,G,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn18760(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;T	G,a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:A	32(F),H;C	60a,I;W$4,I,G;D	G,G;C	E,(H)(G);M	E,a5;A	c,H;R	a6;a5:W$4,I,G;D	G,G;C(H)(G),G;D	G,G;C(H)(G),H;a6:C	I,80(F);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn19920(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;T	H,a4
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;J$72,H,G;D	G,G;C(F)(G),K;T	K,a0;u	56(E),(F,N);s	N,K;AA	a6;J	K<<4,F,F;u(F),(F,t);A	Ty3(SB),K;s	K,F;k	a5;A	G,64a;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),F;A	64a,I;C	c,(F)(I)
C	l0+8(FP),H
a0:J$20,H,I;D	I,I;C(F)(I),G;T	G,a2;J$124,H,K;D	K,K;C(F)(K),K;M	K,a1;A	I,64a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn19936(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),F
C	l0+8(FP),H
A	64a,I;a1:C	c,(F)(I);a2:J$88,H,I;D	I,I;A	I,64a;C(F)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn19894(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),I;A	64a,F;C	c,(I)(F)
C	l0+8(FP),F
J$84,F,F;D	F,F;A	F,64a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19522(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),G;A	64a,K;C	c,(G)(K)
C	l0+8(FP),I
J$128,I,F;A$5,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18789(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),G
C	l0+8(FP),K
J$128,K,N;D	N,N;A	c,(G)(N);J$152,K,K;D	K,K;C(G)(K),H;A$9118514,I;A$2944,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3
C	l0+8(FP),H
A$9118514,I;A$2945,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),G;T	G,a4;a3:
Y(Z)
a4:
Y(Z)
a5:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);AU$0

TEXT ·Fn20412(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),E;J$16,I,F;D	F,F;C(E)(F),F;J$192,H,G;D	G,G;C	F,(E)(G);J$20,I,F;D	F,F;C(E)(F),F;J$196,H,G;D	G,G;C	F,(E)(G);J$24,I,F;D	F,F;C(E)(F),F;J$200,H,G;D	G,G;C	F,(E)(G);J$28,I,F;D	F,F;C(E)(F),F;D	H,G;A	c,(E)(G);J$204,H,G;D	G,G;C	F,(E)(G);J$8,H,F;D	F,F;A	c,(E)(F);J$16,H,F;D	F,F;C	c,(E)(F);D	I,F;C(E)(F),F;J$20,H,G;D	G,G;w$268435455,F,F;C	F,(E)(G);J$4,I,F;D	F,F;C(E)(F),F;J$24,H,G;D	G,G;w$268435452,F,F;C	F,(E)(G);J$8,I,F;D	F,F;C(E)(F),F;J$28,H,G;D	G,G;w$268435452,F,F;C	F,(E)(G);J$12,I,I;D	I,I;C(E)(I),I;J$224,H,F;D	F,F;C	c,(E)(F);J$32,H,H;D	H,H;w$268435452,I,I;C	I,(E)(H)
Y(Z)

TEXT ·Fn2062(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;D	I,I;A$1,G;C	G,(F)(I);W$8,H,H;D	H,H;C	80(E),I;C	I,68a;W$16,I,I;C	I,92a;C(F)(H),H;C	H,80a;C	I,80(E);A E,8a;O ·gcasmFwdFn11440(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a0;C	E,84a;A	32(H),K;C	80a,N;D	N,N;A	N,96a;C(K)(N),N;J$12,N,N;D	N,N;C(K)(N),I;A$501,F;A	c,G;A	E,K;A	H,E;A	K,H;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn13253(SB)
A	m+0(FP),E
C	40(E),K;M	K,a0;A	32(E),F;A	96a,G;C(F)(G),G;J$8,G,K;D	K,K;C(F)(K),K;T	K,a1;C	K,76a;D	G,G;C(F)(G),G;C	G,72a;A	G,H;R	a2;a0:A	c,E
C E,r0+16(FP)
Y(Z)
a1:C	68a,H;C	H,80(E);C	84a,E
C E,r0+16(FP)
Y(Z)
a2:J$8,G,N;D	N,N;d(F)(N),N;T	N,a3;C	G,88a;J$16,G,I;A	G,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn2003(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a0;A	32(F),G;C	68a,K;W$8,K,K;D	K,K;A$776,N;C	N,(G)(K);C	92a,I;D	I,K;C	E,(G)(K);A	F,E;C	84a,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn13301(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a0;A	32(E),F;C	72a,H;C	88a,G;C	76a,K;a3:J$32,G,G;J	K<<5,H,N;Q	G,N;AP	a2;R	a1

TEXT ·Fn20713(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$56,H,F;D	F,F;A$5167115440072839076,G;A	G,(I)(F);J$48,H,F;D	F,F;A$-2662702644619276377,G;A	G,(I)(F);J$40,H,F;D	F,F;A$-8163818279084223215,G;A	G,(I)(F);J$32,H,F;D	F,F;A$7436329637833083697,G;A	G,(I)(F);J$24,H,F;D	F,F;A$1526699215303891257,G;A	G,(I)(F);J$16,H,F;D	F,F;A$-7973340178411365097,G;A	G,(I)(F);J$8,H,F;D	F,F;A$7105036623409894663,G;A	G,(I)(F);D	H,F;A$-3766243637369397544,G;A	G,(I)(F);J$64,H,F;D	F,F;A	c,(I)(F);J$72,H,F;D	F,F;A	c,(I)(F);J$208,H,H;D	H,H;A$206158430208,F;A	F,(I)(H);A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn20714(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$56,H,F;D	F,F;A$6620516959819538809,G;A	G,(I)(F);J$48,H,F;D	F,F;A$2270897969802886507,G;A	G,(I)(F);J$40,H,F;D	F,F;A$-7276294671716946913,G;A	G,(I)(F);J$32,H,F;D	F,F;A$5840696475078001361,G;A	G,(I)(F);J$24,H,F;D	F,F;A$-6534734903238641935,G;A	G,(I)(F);J$16,H,F;D	F,F;A$4354685564936845355,G;A	G,(I)(F);J$8,H,F;D	F,F;A$-4942790177534073029,G;A	G,(I)(F);D	H,F;A$7640891576956012808,G;A	G,(I)(F);J$64,H,F;D	F,F;A	c,(I)(F);J$72,H,F;D	F,F;A	c,(I)(F);J$208,H,H;D	H,H;A$274877906944,F;A	F,(I)(H);A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn20769(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),I;J$56,H,F;D	F,F;A$1230299281376055969,G;A	G,(I)(F);J$48,H,F;D	F,F;A$4583966954114332360,G;A	G,(I)(F);J$40,H,F;D	F,F;A$8638871050018654530,G;A	G,(I)(F);J$32,H,F;D	F,F;A$1111592415079452072,G;A	G,(I)(F);J$24,H,F;D	F,F;A$7466358040605728719,G;A	G,(I)(F);J$16,H,F;D	F,F;A$2160240930085379202,G;A	G,(I)(F);J$8,H,F;D	F,F;A$8350123849800275158,G;A	G,(I)(F);D	H,F;A$-8341449602262348382,G;A	G,(I)(F);J$64,H,F;D	F,F;A	c,(I)(F);J$72,H,F;D	F,F;A	c,(I)(F);J$208,H,H;D	H,H;A$120259084288,F;A	F,(I)(H);A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn20775(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),I;J$56,H,F;D	F,F;A$1060366662362279074,G;A	G,(I)(F);J$48,H,F;D	F,F;A$3098927326965381290,G;A	G,(I)(F);J$40,H,F;D	F,F;A$-4729309413028513390,G;A	G,(I)(F);J$32,H,F;D	F,F;A$-7626776825740460061,G;A	G,(I)(F);J$24,H,F;D	F,F;A$-7622211418569250115,G;A	G,(I)(F);J$16,H,F;D	F,F;A$2563595384472711505,G;A	G,(I)(F);J$8,H,F;D	F,F;A$-6965556091613846334,G;A	G,(I)(F);D	H,F;A$2463787394917988140,G;A	G,(I)(F);J$64,H,F;D	F,F;A	c,(I)(F);J$72,H,F;D	F,F;A	c,(I)(F);J$208,H,H;D	H,H;A$137438953472,F;A	F,(I)(H);A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn20790(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	a9;a0:
A	E,m+0(FP)
A	32(E),K;W$32,G,G;C	G,80(E);J$372,H,G;D	G,G;C(K)(G),N;AF$1,N;n	a4;J$396,H,P;D	P,P;C(K)(P),U;w$-2,U,U;Q$2,U;k	a1;A	c,H;R	a3;a1:M	N,a2;A$1,H;R	a3;a2:J$388,H,U;D	U,U;C(K)(U),K;u	56(E),(U,j);s	j,K;AA	a8;J	K<<4,U,K;u(K),(K,t);A	Ty0(SB),U;s	U,K;k	a7
C	F,l2+16(FP)
A	G,80a;A	P,72a;A(t),G;A	N,F;O(G)
A	m+0(FP),G
C	40(G),K;M	K,a6;A	32(G),K;A	72a,H;A$2,I;C	I,(K)(H)
C	l2+16(FP),F
A	E,H;A	G,E;A	80a,G;a3:C(K)(G),I;D	F,F;C	I,(K)(F);R	a5;a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a6;A$9120309,H;A$128,I;A$8803061,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6;A$57,H;A$166,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),N;M	N,a6;A	K,E;A	c,H;a5:C	80(E),I;J$32,I,I;C	I,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a6:A	c,E
C E,r0+24(FP)
Y(Z)
a7:A	K,E;A	U,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn2099(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,76a;W$16,K,F;C	F,80(E);W$8,K,N;D	N,N;A	N,80a;A	c,(G)(N);J$28,H,N;D	N,N;C(G)(N),H;D	F,N;W$8,K,K;C	K,(G)(N);A$8805266,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a0;AF$1,E;n	a4;A	32(G),F
C	l0+8(FP),K
J$16,K,K;D	K,K;C(F)(K),K;W$8,K,K;D	K,K;C(F)(K),H;A	80a,K;A(F)(K),I;A	G,E;A E,8a;C H,16a;A I,24a;O ·gcasmFwdFn1926(SB);C 32a,E
A	m+0(FP),F
C	40(F),G;T	G,a1;a0:
Y(Z)
a1:M	E,a2;A	F,G;R	a4;a2:A	32(F),H;D	E,I;C(H)(I),I;J$4,E,G;D	G,G;C(H)(G),G;J$8,E,E;D	E,E;C(H)(E),E
C	l1+12(FP),K
J$8,K,N;D	N,N;C	E,(H)(N);J$4,K,N;D	N,N;C	G,(H)(N);D	K,G;C	I,(H)(G);AH$65280,E;k	a3;A	F,G;R	a4;a3:D	I,E;C(H)(E),I;J$1,I,I;C	I,(H)(E);A	F,G;a4:C	76a,E;C	E,80(G)
Y(Z)

TEXT ·Fn21017(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),F;C	80(E),G;C	G,76a;W$16,G,K;C	K,80(E);W$4,G,G;D	G,G;A	G,96a;C	c,(F)(G);A E,8a;S(H,I),16a;O ·gcasmFwdFn17069(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a8;M	E,a0;A	c,H;R	a7;a0:C	E,84a;A	32(F),I;C	76a,G;Q$4,G;n	a1;W$4,G,K;J$4,E,N;D	N,N;C(I)(N),N;D	K,K;C	N,(I)(K);a1:A	96a,G;C(I)(G),G;D	G,G;C(I)(G),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn19065(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a8;A	32(I),G
C	l2+16(FP),K
J$260,K,N;D	N,N;C(G)(N),P;J$12,P,P;D	P,P;C(G)(P),P;Q	P,E;n	a4;A	N,88a;A	96a,F;C(G)(F),F;D	F,F;C(G)(F),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19065(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a8;Q$408,E;n	a2;C	84a,E;A	I,F;A	c,H;R	a7;a2:A	32(I),G;A	88a,K;C(G)(K),K;J$12,K,K;D	K,K;C(G)(K),K;Q$1172,K;n	a3;C	84a,E;A	I,F;A	c,H;R	a7;a3:
C	l2+16(FP),K
a4:D	K,N;C(G)(N),N;M	N,a5;A	c,G;R	a6;a5:J$4,N,N;D	N,N;C(G)(N),G;a6:J$4,K,F;A	I,E;C	84a,H;A	G,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17724(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a8;A	G,F;A	E,H;C	84a,E;a7:C	H,80a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn17071(SB)
A	m+0(FP),I
C	40(I),F;T	F,a9;a8:A	c,E
C E,r0+24(FP)
Y(Z)
a9:C	76a,H;C	H,80(I);C	80a,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn21021(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),F;C	80(E),G;C	G,76a;W$16,G,K;C	K,80(E);W$4,G,G;D	G,G;A	G,96a;C	c,(F)(G);A E,8a;S(H,I),16a;O ·gcasmFwdFn17069(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a8;M	E,a0;A	c,H;R	a7;a0:C	E,84a;A	32(F),I;C	76a,G;Q$4,G;n	a1;W$4,G,K;J$4,E,N;D	N,N;C(I)(N),N;D	K,K;C	N,(I)(K);a1:A	96a,G;C(I)(G),G;D	G,G;C(I)(G),H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn19065(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a8;A	32(I),G
C	l2+16(FP),K
J$260,K,N;D	N,N;C(G)(N),P;J$12,P,P;D	P,P;C(G)(P),P;Q	P,E;n	a4;A	N,88a;A	96a,F;C(G)(F),F;D	F,F;C(G)(F),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn19065(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a8;Q$408,E;n	a2;C	84a,E;A	I,F;A	c,H;R	a7;a2:A	32(I),G;A	88a,K;C(G)(K),K;J$12,K,K;D	K,K;C(G)(K),K;Q$1172,K;n	a3;C	84a,E;A	I,F;A	c,H;R	a7;a3:
C	l2+16(FP),K
a4:D	K,N;C(G)(N),N;M	N,a5;A	c,G;R	a6;a5:J$4,N,N;D	N,N;C(G)(N),G;a6:J$4,K,F;A	I,E;C	84a,H;A	G,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18350(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a8;A	G,F;A	E,H;C	84a,E;a7:C	H,80a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn17071(SB)
A	m+0(FP),I
C	40(I),F;T	F,a9;a8:A	c,E
C E,r0+24(FP)
Y(Z)
a9:C	76a,H;C	H,80(I);C	80a,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn21125(SB),$128-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C l6+32(FP),P
C	80(E),U;C	96(E),j;W	j,U,j;Q$65536,j;AV	a0;O Hp24(SB);R	ac;a0:A	32(E),j;W$16,U,V;C	V,80(E);W$4,U,V;D	V,V;C	c,(j)(V);W$8,U,f;D	f,f;A$-1,X;C	X,(j)(f);J$8,P,X;D	X,X;C(j)(X),X;M	X,a1;A	c,H;R	a9;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	U,92a;T	K,a3;J$4,P,X;D	X,X;u	56(E),(g,l);C	K,y;C(j)(X),j;s	l,y;AA	ab;J	y<<4,g,X;u(X),(X,t);A	Ty8(SB),g;s	g,X;k	aa
C	I,l1+12(FP)
C	F,l2+16(FP)
C	N,l5+28(FP)
C	P,l6+32(FP)
A	V,112a;A	f,104a;A(t),N;W$4,U,G;W$8,U,K;A	I,H;A	F,I;A	j,F;O(N)
A	m+0(FP),N
C	40(N),P;M	P,a7;M	E,a2;A	N,E;C	92a,U;A	c,H;R	a9;a2:A	32(N),P;A	112a,U;C(P)(U),U;A	104a,j;C(P)(j),P;A	N,E
C	l1+12(FP),I
C	l2+16(FP),F
C	l5+28(FP),N
A	U,G;A	P,K
C	l6+32(FP),P
R	a4;a3:A	c,G;A$-1,K;a4:A	I,H;A	F,I;A	G,F;A	K,G;A	N,K;A	P,N;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn21386(SB);C 40a,E
A	m+0(FP),P
C	40(P),U;M	U,a7;M	E,a5;A	c,H;R	a6;a5:C	E,100a
C	l0+8(FP),H
A	E,I;A	P,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn19958(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;A	F,P;A	E,H;C	100a,E;a6:C	H,96a;A	E,H;A	P,E;A E,8a;C H,16a;O ·gcasmFwdFn19131(SB)
A	m+0(FP),I
C	40(I),F;T	F,a8;a7:A	c,E
C E,r0+40(FP)
Y(Z)
a8:A	I,E;C	92a,U;C	96a,H;a9:C	U,80(E);A	H,E
C E,r0+40(FP)
Y(Z)
aa:A	X,E;A	g,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn21127(SB),$128-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C l6+32(FP),P
C	80(E),U;C	96(E),j;W	j,U,j;Q$65536,j;AV	a0;O Hp24(SB);R	ac;a0:A	32(E),j;W$16,U,V;C	V,80(E);W$4,U,V;D	V,V;C	c,(j)(V);W$8,U,f;D	f,f;A$-1,X;C	X,(j)(f);J$8,P,X;D	X,X;C(j)(X),X;M	X,a1;A	c,H;R	a9;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	U,92a;T	K,a3;J$4,P,X;D	X,X;u	56(E),(g,l);C	K,y;C(j)(X),j;s	l,y;AA	ab;J	y<<4,g,X;u(X),(X,t);A	Ty8(SB),g;s	g,X;k	aa
C	I,l1+12(FP)
C	F,l2+16(FP)
C	N,l5+28(FP)
C	P,l6+32(FP)
A	V,112a;A	f,104a;A(t),N;W$4,U,G;W$8,U,K;A	I,H;A	F,I;A	j,F;O(N)
A	m+0(FP),N
C	40(N),P;M	P,a7;M	E,a2;A	N,E;C	92a,U;A	c,H;R	a9;a2:A	32(N),P;A	112a,U;C(P)(U),U;A	104a,j;C(P)(j),P;A	N,E
C	l1+12(FP),I
C	l2+16(FP),F
C	l5+28(FP),N
A	U,G;A	P,K
C	l6+32(FP),P
R	a4;a3:A	c,G;A$-1,K;a4:A	I,H;A	F,I;A	G,F;A	K,G;A	N,K;A	P,N;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn21386(SB);C 40a,E
A	m+0(FP),P
C	40(P),U;M	U,a7;M	E,a5;A	c,H;R	a6;a5:C	E,100a
C	l0+8(FP),H
A	E,I;A	P,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn19132(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;A	F,P;A	E,H;C	100a,E;a6:C	H,96a;A	E,H;A	P,E;A E,8a;C H,16a;O ·gcasmFwdFn19131(SB)
A	m+0(FP),I
C	40(I),F;T	F,a8;a7:A	c,E
C E,r0+40(FP)
Y(Z)
a8:A	I,E;C	92a,U;C	96a,H;a9:C	U,80(E);A	H,E
C E,r0+40(FP)
Y(Z)
aa:A	X,E;A	g,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn2119(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,76a;W$16,K,F;C	F,80(E);W$8,K,N;D	N,N;A	N,80a;A	c,(G)(N);J$28,H,N;D	N,N;C(G)(N),H;D	F,N;W$8,K,K;C	K,(G)(N);A$8805266,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a0;AF$1,E;n	a4;A	32(G),F
C	l0+8(FP),K
J$16,K,K;D	K,K;C(F)(K),K;W$8,K,K;D	K,K;C(F)(K),H;A	80a,K;A(F)(K),I;A	G,E;A E,8a;C H,16a;A I,24a;O ·gcasmFwdFn1965(SB);C 32a,E
A	m+0(FP),F
C	40(F),G;T	G,a1;a0:
Y(Z)
a1:M	E,a2;A	F,G;R	a4;a2:A	32(F),H;D	E,I;C(H)(I),I;J$4,E,G;D	G,G;C(H)(G),G;J$8,E,E;D	E,E;C(H)(E),E
C	l1+12(FP),K
J$8,K,N;D	N,N;C	E,(H)(N);J$4,K,N;D	N,N;C	G,(H)(N);D	K,G;C	I,(H)(G);AH$65280,E;k	a3;A	F,G;R	a4;a3:D	I,E;C(H)(E),I;J$1,I,I;C	I,(H)(E);A	F,G;a4:C	76a,E;C	E,80(G)
Y(Z)

TEXT ·Fn2143(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,84a;W$16,K,F;C	F,80(E);W$4,K,N;D	N,N;A	N,96a;C	c,(G)(N);W$8,K,N;D	N,N;A	N,88a;C	c,(G)(N);J$28,H,N;D	N,N;C(G)(N),H;D	F,N;W$4,K,P;C	P,(G)(N);W$12,K,N;D	N,N;W$8,K,K;C	K,(G)(N);A$8391203,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a1;AF$1,E;n	a2;A	32(G),K;A	96a,N;C(K)(N),N;J$8,N,N;D	N,N;d(K)(N),N;Q$1,N;k	a0
C	l0+8(FP),I
J$16,I,I;D	I,I;A	I,96a;C(K)(I),I;W$8,I,I;D	I,I;C(K)(I),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn1973(SB)
A	m+0(FP),E
C	40(E),I;M	I,a1;A	32(E),G;A	96a,K;C(G)(K),K;W$8,K,K;D	K,K;C(G)(K),H;A	88a,K;C(G)(K),F;A$1,I;A E,8a;C H,16a;A I,24a;C F,32a;O ·gcasmFwdFn1962(SB)
A	m+0(FP),G
C	40(G),K;M	K,a1;R	a2;a0:A	·_consts+136(SB),N;C(K)(N),H;A	G,E;A$9029339,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn1920(SB)
A	m+0(FP),G
C	40(G),K;T	K,a2;a1:
Y(Z)
a2:C	84a,E;C	E,80(G)
Y(Z)

TEXT ·Fn2158(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$28,H,K;D	K,K;C(G)(K),K;M	K,a1;J$16,H,K;D	K,K;C(G)(K),K;W$8,K,K;D	K,K;C(G)(K),K;D	K,K;C(G)(K),K;J$12,K,N;D	N,N;C(G)(N),N;T	N,a0;D	K,N;C(G)(N),N;J$8,K,K;D	K,K;C(G)(K),K;J	K<<5,N,K;R	a8;a0:A	c,H;R	a3;a1:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;M	H,a2
Y(Z)
a2:
Y(Z)
a3:
C	I,l1+12(FP)
M	H,a4;A	·_consts+144(SB),K;C(G)(K),H;A$8891695,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn1920(SB)
A	m+0(FP),G
C	40(G),K;M	K,a2;A	32(G),E;A	c,H;R	a5;a4:J$16,H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn2003(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;A	32(F),H;A	E,I;A	H,E;A	I,H;a5:T	H,a6
C	l1+12(FP),I
J$8,I,F;D	F,F;A$776,G;C	G,(E)(F);D	I,I;C	H,(E)(I)
Y(Z)
a6:
C	l1+12(FP),H
J$8,H,H;D	H,H;A$1,I;C	I,(E)(H)
Y(Z)
a7:A	N,K;a8:W$32,K,N;W$24,K,K;D	K,K;d(G)(K),K;T	K,a7;A	N,H;R	a3

TEXT ·Fn21621(SB),$112-12
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;T	H,a0
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),I;D	H,F;A	F,96a;J$4,H,H;C(I)(F),I;C	I,68a;A E,8a;C H,16a;O ·gcasmFwdFn20064(SB)
A	m+0(FP),E
C	40(E),I;M	I,a1;A	32(E),K
C	l0+8(FP),N
J$12,N,P;D	P,P;A	P,88a;C(K)(P),H;J$16,N,N;D	N,N;C(K)(N),I;A$9130689,F;A$134,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),K
C	l0+8(FP),N
J$28,N,P;D	P,P;A	P,80a;C(K)(P),H;J$32,N,N;D	N,N;C(K)(N),I;A$9130689,F;A$135,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),K
C	l0+8(FP),N
J$20,N,P;D	P,P;A	P,72a;C(K)(P),H;J$24,N,N;D	N,N;C(K)(N),I;A$9130689,F;A$136,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),G
C	l0+8(FP),H
J$44,H,K;D	K,K;C	c,(G)(K);J$36,H,K;D	K,K;A	c,(G)(K);A	80a,K;A	c,(G)(K);A	72a,K;A	c,(G)(K);A	88a,K;A	c,(G)(K);J$4,H,K;D	K,K;A	c,(G)(K);A	96a,K;C	68a,N;C	N,(G)(K);A$9130689,I;A$124,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),G;M	G,a1;a0:
Y(Z)
a1:
Y(Z)

TEXT ·Fn21663(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C	80(E),K;C	K,100a;W$16,K,N;C	N,80(E);AL$31,I,ab;Q$30,I;Aa	a0;A	c,H;R	af;a0:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
A E,8a;C H,16a;O ·gcasmFwdFn18869(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,ac;M	E,a1;A	I,E;C	100a,K;A	c,H;R	af;a1:A	I,E
C	l0+8(FP),H
C	l2+16(FP),I
C	l3+20(FP),F
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18872(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,ac;M	E,a2;A	G,E;C	100a,K;A	c,H;R	af;a2:C	100a,I;Q$4,I;k	a3
C	l0+8(FP),H
R	a4;a3:A	32(G),F;W$4,I,K
C	l0+8(FP),H
J$12,H,N;D	N,N;C(F)(N),N;D	K,K;C	N,(F)(K);a4:k	a5;A	G,E;A	I,K;A	c,H;R	af;a5:A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn18860(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,ac;M	E,a6;A	I,E;C	100a,K;A	c,H;R	af;a6:A	32(I),G;C	100a,K;Q$8,K;k	a7
C	l0+8(FP),H
R	a8;a7:W$8,K,N
C	l0+8(FP),H
J$12,H,P;D	P,P;C(G)(P),P;D	N,N;C	P,(G)(N);a8:n	aa;W$4,K,N;D	N,N;C(G)(N),N;W$8,K,P;D	P,P;C(G)(P),G;Q	N,G;k	a9;A	I,E;A$1,H;R	af;a9:
C	l1+12(FP),G
A$160,K;AE	K,G,G;D	G,G;A	I,E;A	G,I;A$1,F;A E,8a;C H,16a;A I,24a;C F,32a;O ·gcasmFwdFn18870(SB);C 40a,E
A	m+0(FP),G
C	40(G),K;M	K,ac;Q$0,E;AC	NE,H;A	G,E;C	100a,K;R	af;aa:A	I,E;A	c,H;R	af;ab:A	F,I;A	G,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18872(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,ad;ac:A	c,E
C E,r0+24(FP)
Y(Z)
ad:M	E,ae;A	G,E;C	100a,K;A	c,H;R	af;ae:A	G,E;C	100a,K;A$1,H;af:C	K,80(E);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn21682(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$16,H,G;D	G,G;J$12,H,K;D	K,K;C(F)(G),G;C(F)(K),K;T	K,a6;T	G,a5;C	G,104a;J$8,H,I;D	I,I;C(F)(I),I;J$8,I,I;D	I,I;J$44,H,G;D	G,G;C(F)(G),H;C(F)(I),I;C	I,100a;A E,8a;C H,16a;O ·gcasmFwdFn17281(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;C	E,108a;A	I,E;A E,8a;O ·gcasmFwdFn17308(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a7;C	100a,I;M	I,a0;A	c,I;R	a4;a0:M	E,a1;A	c,I;R	a4;a1:C	108a,F;M	F,a2;A	c,I;R	a4;a2:C	E,112a;A	I,G;A	F,K;A	E,I;C	104a,F;A	H,E;A	c,H;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn17297(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;M	P,a7;M	E,a3;C	112a,E;A	N,H;A	c,I;R	a4;a3:A	32(N),I;C	112a,H;J$4,H,F;D	F,F;C(I)(F),I;Q$0,I;AC	NE,I;A	H,E;A	N,H;a4:C	I,116a;A	E,I;A	H,E;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn17307(SB)
A	m+0(FP),E
C	40(E),I;M	I,a7;C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn17285(SB)
A	m+0(FP),I
C	40(I),I;M	I,a7;C	116a,E
C E,r0+16(FP)
Y(Z)
a5:AB$1,I,E
C E,r0+16(FP)
Y(Z)
a6:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9126502,H;A$78,I;A$8810120,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a7;A$57,H;A$220,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;T	K,a8;a7:A	c,E
C E,r0+16(FP)
Y(Z)
a8:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn21714(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
A	32(E),N;D	H,P;C(N)(P),P;J$40,P,U;D	U,U;C(N)(U),U;T	U,a4;M	I,a1;T	F,a0;D	F,H;A$32,I;C	I,(N)(H);A$1,E
C E,r0+32(FP)
Y(Z)
a0:A	c,E
C E,r0+32(FP)
Y(Z)
a1:T	F,a3;D	F,U;C(N)(U),j;Q$31,j;Aa	a2;A$32,j;C	j,(N)(U);R	a3;a2:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a5;A$9126436,H;A$276,I;A$8893341,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a5;A$57,H;A$106,I;A$8795320,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,a5;A	c,E
C E,r0+32(FP)
Y(Z)
a3:A	I,H;A	G,I;A	K,F;A	P,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn20925(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;M	K,a5
C E,r0+32(FP)
Y(Z)
a4:A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a5;A$9126436,H;A$261,I;A$8893341,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a5;A$57,H;A$128,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;T	K,a6;a5:A	c,E
C E,r0+32(FP)
Y(Z)
a6:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn22084(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;A	G,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn22085(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a5;M	E,a0;A	c,E;R	a6;a0:A	32(F),K
C	l1+12(FP),E
T	E,a4
C	l0+8(FP),N
J$16,N,P;D	P,P;A	P,72a;C(K)(P),H;T	H,a1;J$20,N,N;D	N,N;C(K)(N),I;A	F,E;A$9119998,F;A$183,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	E,F;a1:
C	l2+16(FP),G
Q$1,G;A$1,K;v	LS,K,G,H;A	F,E;A$9119998,I;A$185,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18826(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a5;A	32(G),K;A	72a,N;C	E,(K)(N);M	E,a2;A	c,E;R	a6;a2:
C	l2+16(FP),H
T	H,a3;A	K,80a
C	l1+12(FP),I
A	H,F;A	E,H;A	G,E;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
C	l2+16(FP),H
A	m+0(FP),G
A	80a,K;a3:
C	l0+8(FP),N
J$20,N,P;D	P,P;C	H,(K)(P);J$4,N,P;D	P,P;C(K)(P),P;J$8,N,N;D	N,N;C(K)(N),K;A	G,E
C	l1+12(FP),I
A	H,F;A	K,G;A	P,H;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18689(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;M	K,a5
C E,r0+24(FP)
Y(Z)
a4:
C	l0+8(FP),N
J$4,N,N;D	N,N;C(K)(N),H;A	F,E;A	c,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18689(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;T	K,a6;a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn22137(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;A	32(E),K;Q$65536,G;AV	a0;O Hp24(SB);R	ac;a0:W$32,F,F;C	F,80(E);M	H,a1;A$1,H;R	a9;a1:D	H,F;C(K)(F),G;T	G,a2;A$1,H;R	a9;a2:
A	E,m+0(FP)
A	F,80a;J$28,H,G;D	G,G;C(K)(G),G;T	G,a3;J$24,H,N;D	N,N;u	56(E),(P,U);C(K)(N),H;s	U,G;AA	ab;J	G<<4,P,G;u(G),(G,t);A	Ty3(SB),K;s	K,G;k	aa;A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a7;T	E,a5;A	I,E;a3:A E,8a;O ·gcasmFwdFn19029(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a7;A	32(H),I;A	80a,F;C	E,(I)(F);T	E,a4;A	H,E;A$1,H;R	a9;a4:A$770,E;A$180,I;R	a6;a5:A	I,H;A$765,E;A$182,I;a6:C	I,72a;C	E,76a;A	H,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a7;A$9130260,H;C	76a,I;A$8854548,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a7;A$57,H;C	72a,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),N;T	N,a8;a7:A	c,E
C E,r0+16(FP)
Y(Z)
a8:A	K,E;A	c,H;a9:C	80(E),I;J$32,I,I;C	I,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
aa:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn22209(SB),$80-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C l6+32(FP),P
C l7+36(FP),U
r(E),AO;A	F,H;A$1,I;A	G,F;A	K,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn19292(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a3;M	E,a0;A	K,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9132964,H;A$187,I;A$9072169,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A$57,H;A$524324,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),K
C	40(K),K;M	K,a3;A	c,E
C E,r0+40(FP)
Y(Z)
a0:C	E,68a;A	E,H;A	K,E;A E,8a;C H,16a;O ·gcasmFwdFn22225(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;T	E,a1;A	I,E;C	68a,H
C	l6+32(FP),I
C	l7+36(FP),F
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn19301(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a3;M	E,a2;A	G,I;a1:A	I,E;A E,8a;O ·gcasmFwdFn17928(SB)
A	m+0(FP),E
C	40(E),H;M	H,a3;A$9132964,H;A$199,I;A$9072169,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn17929(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A$57,H;A$186,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn17930(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn19293(SB)
A	m+0(FP),I
C	40(I),I;M	I,a3;A	c,E
C E,r0+40(FP)
Y(Z)
a2:A	32(G),I;C	68a,H;J$4,H,F;D	F,F;J$28,H,K;D	K,K;D	H,N
C	l1+12(FP),P
D	P,P;C(I)(F),F;C	F,64a;C	c,(I)(K);C(I)(N),F;C	c,(I)(N);C	F,(I)(P);A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn19293(SB)
A	m+0(FP),I
C	40(I),I;T	I,a4;a3:A	c,E
C E,r0+40(FP)
Y(Z)
a4:C	64a,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn2237(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;C	80(E),N;C	N,68a;W$32,N,G;C	G,80(E);J$28,H,P;D	P,P;C(K)(P),P;J$24,H,U;D	U,U;d(K)(U),U;A	·_consts+152(SB),j;C(K)(j),j;W$28,N,V;D	V,V;C	j,(K)(V);D	G,j;W$12,N,V;C	V,(K)(j);W$24,N,j;D	j,j;W$8,N,N;C	N,(K)(j);J$16,H,K;Q$8,U;v	EQ,K,c,I;A	P,H;A$8805101,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a2;AF$1,E;k	a0;C	68a,N;R	a4;a0:A	32(K),G;C	68a,N;W$12,N,P;D	P,P;C(G)(P),P;D	P,P;C(G)(P),P;W$8,P,P;D	P,P;C(G)(P),P;T	P,a1;W$8,N,E;D	E,E;C(G)(E),E;J$40,P,H;D	H,H;C	E,(G)(H)
C	l1+12(FP),E
J$8,E,E;D	E,E;A$3,H;C	H,(G)(E);R	a4;a1:A	K,E;A	c,H;A$8521324,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;T	K,a3;a2:
Y(Z)
a3:A	G,K;C	68a,N;a4:C	N,80(K)
Y(Z)

TEXT ·Fn22452(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;T	H,a2
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),I;J$24,H,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn17985(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),I
C	l0+8(FP),F
J$20,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn17981(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),I
C	l0+8(FP),F
J$88,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn17981(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),G
C	l0+8(FP),K
J$156,K,K;D	K,K;C(G)(K),H;A$9129927,I;A$1355,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),G
C	l0+8(FP),K
J$4,K,K;D	K,K;C(G)(K),H;A$9129927,I;A$1356,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),G
C	l0+8(FP),K
J$164,K,N;D	N,N;A	N,80a;C(G)(N),P;M	P,a0;A	c,G;R	a1;a0:C	P,76a;J$8,K,I;D	I,I;C(G)(I),I;J$16,I,I;D	I,I;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn17304(SB);C 24a,E;J$7,E,E;A$8,H;T H,gcasmdivs316;AF$1,H;n gcasmdivs316;Aw H,E,E;B gcasmdivd316;gcasmdivs316:S(E,H),8a;O Hp139(SB);C 16a,E;gcasmdivd316:C	76a,H;A	E,I
A	m+0(FP),E
A E,8a;S(H,I),16a;O ·gcasmFwdFn18832(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),G;A	80a,K;C(G)(K),G;a1:A	G,H;A$9129927,I;A$639,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),I;A	80a,F;C	c,(I)(F)
C	l0+8(FP),F
J$8,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn19369(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3
C	l0+8(FP),H
A$168,I;A$9129927,F;A$1360,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn18831(SB)
A	m+0(FP),K
C	40(K),K;M	K,a3;a2:
Y(Z)
a3:
Y(Z)

TEXT ·Fn22593(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;J$8,H,K;D	K,K;C(G)(K),N;T	N,a5;Q$1,N;k	a7;A	K,80a;J$12,H,N;D	N,N;C(G)(N),N;T	N,a3;AF$12,H;n	a2;J$12,H,N;D	N,N;C(G)(N),P;T	P,a2;A	N,72a;D	P,I;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn37725(SB);C 24a,E;C	E,68a
A	m+0(FP),E
A	32(E),I;A	72a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	68a,F;AF$1,F;k	a0
C	l0+8(FP),H
A	80a,K;A	I,G;R	a3;a0:M	F,a1
C	l0+8(FP),H
A	80a,K;A	I,G;R	a3;a1:
C	l0+8(FP),H
A	80a,K;A	I,G;a2:A	·_consts+280(SB),N;A$28,P;C	P,(G)(N);a3:J$4,H,K;D	K,K;C(G)(K),H;A$9131400,I;A$118,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6;A	32(E),G;A	80a,K;C(G)(K),K;Q$1,K;n	a4
C	l0+8(FP),I
J$16,I,I;D	I,I;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn17890(SB)
A	m+0(FP),E
C	40(E),I;M	I,a6;A	32(E),G
C	l0+8(FP),K
J$24,K,K;D	K,K;C(G)(K),H;A$9131400,I;A$121,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6;A	32(E),G
C	l0+8(FP),K
J$20,K,K;D	K,K;C(G)(K),H;A$9131400,I;A$122,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6;a4:
C	l0+8(FP),H
A$9131400,I;A$124,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn18829(SB)
A	m+0(FP),G
C	40(G),G;M	G,a6;A$1,E
C E,r0+16(FP)
Y(Z)
a5:J$12,H,I;D	I,I;A	I,80a;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn17198(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;M	I,a6;A	32(E),I;A	80a,F;C	c,(I)(F)
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn22592(SB)
A	m+0(FP),I
C	40(I),I;T	I,a7;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn22673(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),U;J$128,H,K;A$1073741824,j;Q	j,G;Aj	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,104a;R	a3;a0:T	G,a1;J$80,H,j;D	j,j;d(U)(j),U;J$32,H,N;AQ$1,U,$1,P;A	F,H;A$8,F;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;C P,40a;O ·gcasmFwdFn22665(SB);a1:A$1,E
C E,r0+24(FP)
Y(Z)
a2:
C	l0+8(FP),H
C	104a,K;A	g,G;A	j,I;A	f,F;a3:C	G,108a;C	I,116a;C	F,112a;J$80,H,j;D	j,j;d(U)(j),U;J$32,H,N;AQ$1,U,$1,P;A	F,H;A$8,F;A$1073741824,G;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;C P,40a;O ·gcasmFwdFn22665(SB)
A	m+0(FP),E
A	32(E),U;C	116a,j;A$1073741824,V;J	V,j,j;C	112a,f;J	V,f,f;C	108a,X;W	V,X,g;Q	V,X;Ar	a2
C	l0+8(FP),H
C	104a,K;A	g,G;A	j,I;A	f,F;R	a0

TEXT ·Fn22719(SB),$32-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;J$68,H,N;D	N,N;C(K)(N),N;Q	N,G;Aj	a0
A	E,m+0(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	N,20a;J$128,H,P;C	P,16a;A	c,U;R	a2;a0:A$1,E;J$24,RSP,R29
C E,r0+24(FP)
Y(Z)
a1:A	F,E
C	l2+16(FP),F
A	P,G;C	16a,P;A	N,U;C	20a,N;a2:J$80,H,j;D	j,j;d(K)(j),j;C	80(E),V;W$16,V,f;C	f,80(E);J	F,U,f;D	f,f;A(K)(f),f;W$8,V,X;D	X,X;A	f,(K)(X);AQ$1,j,$7,j;AI$0,j,a3;W$8,V,j;W$4,V,f;D	f,f;C(K)(f),g;D	j,j;C(K)(j),l;AQ$16,g,$16,y;AQ$16,l,$16,AG;A	P,AN;A$5,AY;A$3,Af;R	aa;a3:W$8,V,j;W$4,V,f;D	f,f;C(K)(f),g;D	j,j;C(K)(j),l;AQ$16,l,$16,y;J$380,H,AG;AQ$16,g,$16,AN;A$3,AY;A$5,Af;R	a5;a4:w$63,t,AS;J	AS<<2,H,AS;J$128,AS,AS;D	AS,AS;C(K)(AS),AS;w$63,l,t;J	t<<2,H,t;J$128,t,t;D	t,t;C(K)(t),t;w$63,Ag,Ag;J	Ag<<2,H,Ag;J$128,Ag,Ag;D	Ag,Ag;C(K)(Ag),Ag;J	Ac,Ag,Ac;W	Ac,AN,Ac;w$63,Ac,Ag;J	Ag<<2,H,Ag;J$128,Ag,Ag;D	Ag,Ag;C(K)(Ag),Ag;J	Ag,F,Ag;J	Aq,AS,AS;J	AK,t,AK;W	AK,y,AK;W	Ag,N,l;W	AS,g,g;w$65535,AK,y;w$65535,Ac,AN;W$1,AY,AK;Q$3,AY;A$6,Ac;A$5,AS;v	EQ,Ac,AS,Af
A	m+0(FP),E
C	l2+16(FP),F
C	l3+20(FP),G
C	20a,N;C	16a,P;A	AK,AY;a5:w$65535,l,l;w$65535,g,g;R	a7;a6:W$1,Af,Af
C	l2+16(FP),F
C	20a,N;A	AS,l;A	P,y;A	E,g;A	G,AN
C	l3+20(FP),G
C	16a,P;a7:W$8,AG,AK;D	AK,AK;C(K)(AK),AK;D	AG,Ac;C(K)(Ac),Ac;AQ$5,AN,$27,AS;AE	AN<<11,AS,AN;AB	y,l,AS;w	AS,g,AS;AB	AS,l,AS;J	Ac,AS,Ac;W	Ac,AN,AS;W$4,AG,Aq;D	Aq,Aq;C(K)(Aq),Aq;AQ$3,g,$29,Ag;AE	g<<13,Ag,g;AB	l,AS,Ag;w	y,Ag,Ag;AB	AS,Ag,Ag;J	Aq,Ag,Aq;W	Aq,g,Ag;AQ$2,y,$30,t;AE	y<<14,t,y;AB	AS,Ag,t;w	t,l,t;AB	t,Ag,t;J	AK,t,AK;W	AK,y,t;w$65535,t,P;W$12,AG,F;D	F,F;C(K)(F),F;w$65535,AS,G;AQ$1,l,$31,N;AE	l<<15,N,N;BIC	G,t,l;w	AS,Ag,AS;AE	l,AS,l;J	F,l,F;W	F,N,l;w$65535,l,AS;w$65535,Ag,E;W$16,AG,AG;Q$1,Af;k	a6;Q$1,AY;k	a4;AE	G<<16,E,F;C	F,(K)(f);AE	P<<16,AS,F;C	F,(K)(j);a8:A(K)(X),F;J	I,U,G;D	G,G;A	F,(K)(G)
A	m+0(FP),F
C	V,80(F);C	20a,G;J	G,U,N
C	l3+20(FP),P
W	G,P,U;Q	N,U;AA	a1;R	a0;a9:J$16,P,P;A	Ac,Af;aa:J$12,P,AK;D	AK,AK;C(K)(AK),AK;D	P,Ac;C(K)(Ac),Ac;BIC	y,AG,AS;J	l,AS,l;w	g,y,AS;J	l,AS,l;J	l,Ac,l;w$65535,l,l;AQ$15,l,$17,Ac;AE	l<<1,Ac,l;J$8,P,Ac;D	Ac,Ac;C(K)(Ac),Ac;J$4,P,AS;D	AS,AS;C(K)(AS),AS;J	AS,AG,AG;BIC	l,g,AS;J	AG,AS,AG;w	y,l,AS;J	AG,AS,AG;w$65535,AG,AG;AQ$14,AG,$18,AS;AE	AG<<2,AS,AG;J	Ac,g,g;BIC	AG,y,Ac;J	g,Ac,g;w	l,AG,Ac;J	g,Ac,g;w$65535,g,g;AQ$13,g,$19,Ac;AE	g<<3,Ac,g;J	AK,y,y;BIC	g,l,AK;J	y,AK,y;w	AG,g,AK;J	y,AK,y;w$65535,y,y;AQ$11,y,$21,AK;AE	y<<5,AK,y;Q$1,AY;n	ab;W$1,AY,AY;A$6,AK;A$5,AS;A	Af,Ac;R	a9;ab:Q$1,Af;n	ac;w$63,y,AK;J	AK<<2,H,AK;J$128,AK,AK;D	AK,AK;C(K)(AK),AK;J	AK,l,l;w$63,l,AK;J	AK<<2,H,AK;J$128,AK,AK;D	AK,AK;C(K)(AK),AK;J	AK,AG,AG;w$63,AG,AK;J	AK<<2,H,AK;J$128,AK,AK;D	AK,AK;C(K)(AK),AK;J	AK,g,g;w$63,g,AK;J	AK<<2,H,AK;J$128,AK,AK;D	AK,AK;C(K)(AK),AK;W$1,Af,Ac;J	AK,y,y;Q$3,Af;A$6,AK;A$5,AS;v	EQ,AK,AS,AY;R	a9;ac:w$65535,g,P;AE	y<<16,P,P;C	P,(K)(f);w$65535,l,P;AE	AG<<16,P,P;C	P,(K)(j);R	a8

TEXT ·Fn2272(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;C	80(E),K;W$16,K,N;C	N,80(E);W$4,K,P;D	P,P;C	F,(G)(P);J$44,H,P;D	P,P;d(G)(P),U;AL$0,U,a3
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	K,76a;A	P,96a;J$52,H,U;D	U,U;C(G)(U),U;T	U,a0;C	N,84a;C	U,80a;J$16,H,I;D	I,I;A	I,88a;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;A	32(E),G;A	88a,K;A	c,(G)(K);C	84a,F;D	F,K;C	80a,N;C	N,(G)(K)
C	l0+8(FP),H
A$9360585,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn2271(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a2;A	32(E),G
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	76a,K;A	96a,P;a0:J$16,H,N;D	N,N;C(G)(N),N;T	N,a1;D	N,N;d(G)(N),G;T	G,a1;A$9718121,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn2271(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a2
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
a1:A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn2269(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a2;A	32(G),E
C	l0+8(FP),H
J$36,H,H;D	H,H;C	c,(E)(H);A	96a,H;C(E)(H),I;AE$1,I,I;C	I,(E)(H);A	G,E;C	76a,K;R	a3;a2:
Y(Z)
a3:C	K,80(E)
Y(Z)

TEXT ·Fn22843(SB),$144-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C	80(E),U;W$16,U,j;A	32(E),V;C	j,80(E);T	G,a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	U,100a;J$108,H,j;D	j,j;A	j,128a;C(V)(j),f;A$1073741824,X;Q	X,G;A$1073741824,X;v	HS,X,G,X;R	a2;a0:C	U,80(E);A$1,E
C E,r0+24(FP)
Y(Z)
a1:C	112a,l;J	l,X,I;C	108a,l;J	l,X,F
C	l0+8(FP),H
A	U,V;A	f,G;A	j,f;A	g,X;C	100a,U;a2:C	F,108a;C	I,112a;C	G,104a;C	X,116a;W$4,U,U;D	U,U;A	U,120a;C	f,(V)(U);J$116,H,U;D	U,U;C(V)(U),U;J$80,H,j;D	j,j;d(V)(j),j;J$48,H,f;D	f,f;C(V)(f),P;J$32,H,K;AQ$1,j,$1,N;A	F,H;A	G,F;A	U,G;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;C P,40a;O ·gcasmFwdFn22761(SB)
A	m+0(FP),E
C	40(E),U;M	U,a3;A	32(E),U;A	120a,j;C(U)(j),j;A	128a,V;C	j,(U)(V);C	104a,f;C	116a,X;W	X,f,f;Q	f,X;v	HI,f,X,g;M	f,a1;C	100a,U;R	a0;a3:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn22899(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;M	I,a0;A$-1,E;R	a4;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
A$27912912,H;A	c,G;R	a2;a1:J$1,K,K;C	64a,N;J$12,N,H;A	F,E
C	l1+12(FP),I
A	G,F;A	K,G;a2:C	H,64a;C	G,68a;D	H,G;C(F)(G),F;A	I,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,a3;C	68a,K;Q$27,K;k	a1;A$28,E;A	G,F;R	a4;a3:C	68a,E;A	G,F;a4:Q$28,E;n	a5;Ah$2,E,H;J	H<<1,H,H;W$28,E,I;A$27912924,G;J	G,H,H;R	a8;a5:A	c,E;a6:
C E,r0+16(FP)
Y(Z)
a7:J$1,I,I;J$12,H,H;a8:J$4,H,G;D	G,G;C(F)(G),G;M	G,a9;AF$1,I;k	a7;A	c,E;R	a6;a9:D	H,H;C(F)(H),E;R	a6

TEXT ·Fn23003(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;J$87,H,K;D	K,K;d(G)(K),N;M	N,a2;J$88,H,N;D	N,N;d(G)(N),N;M	N,a2;A$1,N;r	N,(G)(K);J$200,H,K;D	K,K;C(G)(K),K;Q$0,K;AT	a0;J$296,H,K;D	K,K;A$1,N;C	N,(G)(K);a0:J$308,H,K;D	K,K;AJ	c,(G)(K);J$304,H,K;D	K,K;C(G)(K),N;J$1,N,N;C	N,(G)(K);J$268,H,K;D	K,K;C(G)(K),H;T	H,a2
A	E,m+0(FP)
A	K,64a;A$8402340,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn22913(SB)
A	m+0(FP),G
C	40(G),K;M	K,a1;A	32(G),E;A	64a,H;C(E)(H),H;J$12,H,I;D	I,I;A$7,F;C	F,(E)(I);J$168,H,H;D	H,H;C(E)(H),H;M	H,a3;R	a2;a1:
Y(Z)
a2:
Y(Z)
a3:J$12,H,I;D	I,I;C	F,(E)(I);J$40,H,I;D	I,I;C(E)(I),G;J$1,G,G;C	G,(E)(I);J$168,H,H;D	H,H;C(E)(H),H;M	H,a3;R	a2

TEXT ·Fn23012(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$8,H,K;D	K,K;C(G)(K),K;C	K,76a;Q$0,I;AZ	a2;J$17,K,I;D	I,I;d(G)(I),I;A$144,F;AH	F,I;k	a0;J$16,K,H;D	H,H;A$1,I;AJ	I,(G)(H);R	a1;a0:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn22918(SB)
A	m+0(FP),I
C	40(I),F;M	F,a4;A	32(I),G;C	76a,K;a1:J$8,K,H;D	H,H;C	c,(G)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a2:J$24,K,N;D	N,N;C(G)(N),N;Q	N,I;AZ	a3;J$32,K,N;D	N,N;C(G)(N),N;J$8,K,P;D	P,P;C	N,(G)(P);R	a6;a3:
C	H,l0+8(FP)
C	I,l1+12(FP)
A	K,H;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn22914(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;T	G,a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:A	32(E),G;C	76a,K;J$8,K,P;D	P,P;C(G)(P),N
C	l0+8(FP),H
C	l1+12(FP),I
a6:J$16,K,P;D	P,P;A$-32768,U;AJ	U,(G)(P);J$4,H,P;D	P,P;C(G)(P),P;D	K,U;C	P,(G)(U);M	N,a7;A	c,E
C E,r0+16(FP)
Y(Z)
a7:A	G,80a;A	N,H;A	I,F;A	c,I;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB);C	76a,G;J$8,G,G;D	G,G;A	80a,K;C(K)(G),E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn23044(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),P;J$108,H,U;D	U,U;C(P)(U),j;J$112,H,V;D	V,V;C(P)(V),V;Q	j,V;AT	a0;J$1,j,V;C	V,(P)(U);J$104,H,U;D	U,U;C(P)(U),U;Ah$2,j,V;J	V<<2,V,V;J	U,V,U;J$16,U,V;D	V,V;C	c,(P)(V);J$12,U,V;D	V,V;C	K,(P)(V);J$8,U,K;D	K,K;C	G,(P)(K);J$4,U,G;D	G,G;C	F,(P)(G);J$2,U,F;D	F,F;AJ	c,(P)(F);D	U,F;r	I,(P)(F);J$1,U,I;D	I,I;r	c,(P)(I);R	a1;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	N,l5+28(FP)
A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn23055(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;M	P,a3;A	32(N),P
C	l0+8(FP),H
C	l5+28(FP),N
A	E,j;a1:D	H,I;C(P)(I),I;J$87,I,I;D	I,I;d(P)(I),I;M	I,a2;J$104,H,H;D	H,H;C(P)(H),H;Ah$2,j,I;J	I<<2,I,I;J	I,H,H;J$16,H,I;D	I,I;C	N,(P)(I);J$1,H,H;D	H,H;A$-3,I;r	I,(P)(H);a2:A	j,E
C E,r0+32(FP)
Y(Z)
a3:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn23058(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),K;D	H,N;C(K)(N),N;J$87,N,P;D	P,P;d(K)(P),P;T	P,a0;AF$12,F;n	a1;A	N,H;A	I,G;A	F,I;A	G,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn23059(SB)
A	m+0(FP),G
C	40(G),G;M	G,a4
Y(Z)
a0:J$104,H,N;D	N,N;C(K)(N),N;J$108,H,P;D	P,P;C(K)(P),P;Ah$2,P,P;J	P<<2,P,P;J	N,P,N;AI$31,F,a3;W$19,N,P;D	P,P;d(K)(P),U;M	U,a3;AF$3,F;n	a2;T	I,a1;r	F,(K)(P);W$4,N,E;D	E,E;C	I,(K)(E);AF$12,F;k	a1;J$12,I,E;D	E,E;C(K)(E),H;J$1,H,H;C	H,(K)(E);a1:
Y(Z)
a2:A$-3,E;r	E,(K)(P);W$4,N,E;D	E,E;C	I,(K)(E)
Y(Z)
a3:W$20,N,K;A	F,G;A	I,F;A	K,I;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn23046(SB)
A	m+0(FP),K
C	40(K),K;T	K,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn23089(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	a9;a0:A	32(E),G;W$32,F,F;C	F,80(E);J$500,H,F;D	F,F;C(G)(F),F;Q$11,I;AZ	a1;u	·_consts+1096(SB),(K,N);J	K,I,K;D	K,K;d(G)(K),K;J	N,I,N;D	N,N;d(G)(N),N;R	a2;a1:A$100,N;Ak	I,N,P;W$872,P,K;a2:J	N,K,P;Q	P,F;AV	a3;W	K,F,F;Q$0,F;AT	a5;A	F,N;a3:D	H,F;C(G)(F),H;J$60,H,F;D	F,F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	a8;J	F<<4,G,F;u(F),(F,t);A	Ty2(SB),G;s	G,F;k	a7
A	E,m+0(FP)
A(t),F;A$1000,G;Ak	G,N,I;O(F)
A	m+0(FP),F
C	40(F),G;M	G,a4;A$1,E;R	a6;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:A	E,F;A	c,E;a6:C	80(F),H;J$32,H,H;C	H,80(F)
C E,r0+16(FP)
Y(Z)
a7:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:AU$0;R	a9

TEXT ·Fn23209(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),I
A	32(E),F;C	80(E),G;C	G,68a;W$16,G,K;C	K,76a;C	K,80(E);A	·_consts+1112(SB),N;C(F)(N),N;T	N,a0;u	56(E),(F,P);s	P,N;AA	af;J	N<<4,F,F;u(F),(F,t);A	Ty9(SB),N;s	N,F;k	ae;A(t),H;O(H)
A	m+0(FP),E
C	40(E),H;M	H,a5;A	32(E),F
C	l0+8(FP),H
A	l1+16(FP),I
C	68a,G;C	76a,K;a0:J$8,H,N;D	N,N;C(F)(N),P;D	P,U;C(F)(U),U;J$24,U,U;D	U,U;C(F)(U),F;u	56(E),(U,j);s	j,F;AA	ad;J	F<<4,U,F;u(F),(F,t);A	Ty2(SB),U;s	U,F;k	ac;A	N,80a;A(t),F;W$8,G,I;A	P,H;O(F)
A	m+0(FP),F
C	40(F),G;M	G,a5;A	32(F),G;T	E,a1;C	68a,K;R	a3;a1:C	68a,K;W$8,K,N;D	N,N;A(G)(N),N
A	l1+16(FP),I
s	N,I;Ar	a2;A	c,E;R	a3;a2:A	80a,N;C(G)(N),H;D	H,N;C(G)(N),N;J$16,N,N;D	N,N;C(G)(N),G;u	56(F),(N,P);s	P,G;AA	ab;J	G<<4,N,G;u(G),(E,t);A	Ty10(SB),G;s	G,E;k	aa;A(t),G;A	F,E;O(G)
A	m+0(FP),F
C	40(F),G;M	G,a5;A	32(F),G;C	68a,K;a3:A	·_consts+1120(SB),N;C(G)(N),N;T	N,a4;u	56(F),(G,P);s	P,N;AA	a9;J	N<<4,G,G;u(G),(G,t);A	Ty9(SB),H;s	H,G;k	a8;C	E,72a;A(t),H;A	F,E;O(H)
A	m+0(FP),E
C	40(E),H;M	H,a5;A	32(E),G;C	72a,E
A	m+0(FP),F
C	68a,K;a4:T	E,a7
C	l0+8(FP),K
J$108,K,K;D	K,K;C(G)(K),K;C	76a,N;D	N,P;C	K,(G)(P);A	E,H;A$8626339,I;A	F,E;A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn22847(SB)
A	m+0(FP),G
C	40(G),K;T	K,a6;a5:
Y(Z)
a6:A	G,F;C	68a,K;a7:C	K,80(F)
Y(Z)
a8:A	G,E;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	G,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	U,H;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:A	F,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);af:O	Tbnd(SB);AU$0

TEXT ·Fn23243(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;C	80(E),N;C	N,72a;W$144,N,P;C	P,76a;C	P,80(E);J$200,H,U;D	U,U;J$208,H,j;D	j,j;C(K)(U),U;C(K)(j),j;M	j,a0;A$9844351,j;R	a2;a0:J$16,G,j;D	j,j;C(K)(j),j;M	j,a1;A$9615004,j;R	a2;a1:
C	H,l0+8(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	U,68a;W$128,N,P;D	P,P;J$3,j,U;C	U,(K)(P);W$112,N,I;W$128,N,G;A$100,H;A$9614994,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn22878(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a3;A	32(K),I
C	l0+8(FP),H
C	l2+16(FP),F
C	l3+20(FP),G
C	72a,N;C	68a,U;A	I,K;A	E,j;a2:A	K,80a;J$124,H,I;D	I,I;C(K)(I),I;W$132,N,P;D	P,P;C	U,(K)(P);W$136,N,P;D	P,P;C	j,(K)(P);W$140,N,N;D	N,N;C	I,(K)(N);W	G,F,E;A$20,H;T H,gcasmdivs284;AF$1,H;n gcasmdivs284;Aw H,E,E;B gcasmdivd284;gcasmdivs284:S(E,H),8a;O Hp139(SB);C 16a,E;gcasmdivd284:C	76a,F;D	F,I;A	80a,G;C	E,(G)(I)
A	m+0(FP),E
C	l1+12(FP),H
A$9158501,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn22847(SB)
A	m+0(FP),I
C	40(I),F;T	F,a4;a3:
Y(Z)
a4:C	72a,E;C	E,80(I)
Y(Z)

TEXT ·Fn23545(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;W$32,F,G;A	32(E),K;C	G,80(E);T	I,a0;D	I,G;C(K)(G),N;Q$0,N;AT	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,68a;A	G,80a;J$8,I,P;A	c,I;R	a2;a0:C	F,80(E)
Y(Z)
a1:J$16,P,P;A	U,I;a2:D	P,U;W$4,F,j;D	j,j;W$12,F,V;D	V,V;W$16,F,f;D	f,f;W$20,F,X;D	X,X;W$24,F,g;D	g,g;W$28,F,l;D	l,l;C(K)(U),U;C	H,(K)(j);C	c,(K)(V);A$15633,j;C	j,(K)(f);A$15632,V;C	V,(K)(X);A$15637,f;C	f,(K)(g);C	c,(K)(l);T	U,a3;C	P,76a;C	I,72a;W$28,F,H;A	U,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn23462(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),K;A	80a,F;C(K)(F),N
C	l0+8(FP),H
C	72a,I;C	68a,F;A	80a,G;C	76a,P;A$15633,j;A$15632,V;A$15637,f;a3:J$1,I,U;Q	U,N;AZ	a1;R	a0;a4:
Y(Z)

TEXT ·Fn23694(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;J$4,I,N;D	N,N;C(K)(N),P;AL$7,P,a0;AE$128,P,P;C	P,(K)(N);J$24,I,N;D	N,N;C(K)(N),N;D	N,P;C(K)(P),U;Q$0,U;AT	a0
A	E,m+0(FP)
A	P,80a;D	H,j;C(K)(j),H;C	H,68a;J$52,N,N;A	c,I;R	a2;a0:
Y(Z)
a1:J$48,N,N;A	j,I;a2:W$36,N,j;D	j,j;C(K)(j),j;J$29,j,V;D	V,V;d(K)(V),V;AI$6,V,a3;W$31,N,V;D	V,V;d(K)(V),V;AI$2,V,a3;C	N,76a;C	I,72a;D	N,N;C(K)(N),N;D	N,N;C(K)(N),F;A	j,I;A$64,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn23678(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),K;A	80a,N;C(K)(N),U;C	68a,H;C	72a,I;C	76a,N;A	80a,P;a3:J$1,I,j;Q	j,U;AZ	a1;R	a0;a4:
Y(Z)

TEXT ·Fn23794(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),N;D	F,P;C(N)(P),P;J$16,P,U;D	U,U;AD(N)(U),U;A$36,j;AH	U,j;n	a0;D	P,P;A(N)(P),P;R	a9;a0:AI$3,U,a6;D	P,P;z(N)(P),F0;z	·gcf64_c3dfffffffffffff(SB),F1;Am	F1,F0;BPL	a1;A	c,P;R	aa;a1:z	·gcf64_43dfffffffffffff(SB),F1;Am	F0,F1;BPL	a2;A	c,N;R	ac;a2:Am	F0,F0;n	a3;A	c,P;R	a9;a3:z	·gcf64_c3e0000000000000(SB),F1;Am	F1,F0;AP	a4;A$-9223372036854775808,P;R	a9;a4:z	·gcf64_43e0000000000000(SB),F1;Am	F0,F1;AP	a5;A$9223372036854775807,P;R	a9;a5:FCVTZSD	F0,P;R	a9;a6:A$18,j;AH	U,j;k	a7;A	c,P;R	aa;a7:J$8,P,U;D	U,U;C(N)(U),j;M	j,a8;A	c,P;R	aa;a8:
C	H,l0+8(FP)
C	80(E),K;C	K,76a;W$16,K,j;C	j,80(E);W$8,K,j;D	j,j;A	j,80a;A	c,(N)(j);C(N)(U),H;J$12,P,U;D	U,U;C(N)(U),F;J$18,P,P;D	P,P;d(N)(P),G;W$8,K,I;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn23037(SB);C 32a,E
A	m+0(FP),E
A	32(E),N;A	80a,K;A(N)(K),P;C	76a,K;C	K,80(E)
C	l0+8(FP),H
a9:Q$43,P;AP	ab;aa:A	·_consts+1128(SB),U;J	P<<2,U,P;D	P,P;C(N)(P),N;R	ac;ab:A	c,N;ac:A	N,I;A$-1,F;A$1,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn22991(SB)
A	m+0(FP),N
C	40(N),N;T	N,ad
Y(Z)
ad:
Y(Z)

TEXT ·Fn23868(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;D	I,G;d(F)(G),G;Q$118,G;k	a0;J$4,I,G;D	G,G;d(F)(G),G;AI$7,G,a0;D	H,G;C(F)(G),G;J$280,G,K;D	K,K;C(F)(K),K;T	K,a0;J$24,H,H;D	H,H;D	K,N;C(F)(N),N;C(F)(H),H;Q	N,I;k	a3;J$280,G,I;R	a1;a0:A	c,E
C E,r0+16(FP)
Y(Z)
a1:T	H,a0;J$12,K,G;D	I,I;J$4,H,N;D	N,N;D	H,H;D	G,G;C(F)(G),P;C	P,(F)(I);C(F)(N),I;J$1,I,I;C	I,(F)(N);C(F)(H),I;C	I,(F)(G);C	K,(F)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a2:A	G,K;a3:J$12,K,G;D	G,G;C(F)(G),G;T	G,a0;D	G,N;C(F)(N),N;Q	N,I;k	a2;J$12,K,I;A	G,K;R	a1

TEXT ·Fn24215(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A l2+16(FP),F
A	32(E),G;C	80(E),K;W$48,K,N;C	N,80(E);J$40,H,P;D	P,P;C(G)(P),U;M	U,a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
A	F,l2+16(FP)
C	K,68a;C	N,76a;A	P,80a;J$4,H,N;D	N,N;A(G)(N),N;W$8,K,P;D	P,P;C	I,(G)(P);W$16,K,P;D	P,P;A	N,(G)(P);W$16,K,F;A$9561762,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn24212(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a3;M	E,a0;A	G,E;C	68a,K;R	a5;a0:C	E,72a;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn22901(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;Q$100,E;k	a2;A	I,E;C	72a,H;A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn22902(SB);A 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a3
A	l2+16(FP),G
s	G,E;k	a1;A	F,I;R	a2;a1:A	32(F),K;C	68a,N;W$32,N,P;D	P,P;A	E,(K)(P);W$40,N,N;D	N,N;A	G,(K)(N);C	76a,G;D	G,N
C	l1+12(FP),P
C	P,(K)(N);A	F,E
C	l0+8(FP),H
A$9012158,I;A	G,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn24213(SB)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	E,I;a2:A	I,E;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn22907(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;T	F,a4;a3:
Y(Z)
a4:A	32(I),H;A	80a,F;C	E,(H)(F);A	I,E;C	68a,K;a5:C	K,80(E)
Y(Z)

TEXT ·Fn24331(SB),$48-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;C	96(E),K;W	K,G,K;A	32(E),N;Q$65536,K;Ar	a1;W$32,G,G;C	G,80(E);T	H,a0
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
R	a5;a0:A	c,H;R	a3;a1:O Hp24(SB);a2:AU$0;R	a2;a3:C	80(E),I;J$32,I,I;C	I,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a4:A	K,H;a5:J$17,H,G;D	G,G;d(N)(G),G;A	G,K;AI$1,K,a6;A	c,G;R	a8;a6:D	H,K;C(N)(K),K;AL$0,G,a7;J$4,K,G;D	G,G;d(N)(G),G;AL$6,G,a7;J$4,H,G;D	G,G;C(N)(G),G;T	G,a7;J$17,G,G;D	G,G;d(N)(G),G;AL$0,G,a7;A	c,G;R	a8;a7:J$24,K,G;D	G,G;C(N)(G),G;u	56(E),(K,N);s	N,G;AA	ab;J	G<<4,K,G;u(G),(G,t);A	Ty0(SB),K;s	K,G;k	aa;C	H,36a;A(t),G;O(G)
A	m+0(FP),G
C	40(G),K;M	K,a9;A	32(G),N;C	36a,H
C	l1+12(FP),I
C	l2+16(FP),F
A	E,G
A	m+0(FP),E
a8:J$4,H,K;D	K,K;C(N)(K),K;Q$0,G;v	EQ,K,c,P;M	P,a4;A	G,H;R	a3;a9:A	c,E
C E,r0+24(FP)
Y(Z)
aa:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);AU$0

TEXT ·Fn24379(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),K;C	96(E),N;W	N,K,N;Q$65536,N;AV	a0;O Hp24(SB);R	a9;a0:
A	E,m+0(FP)
W$32,K,K;A	32(E),N;C	K,80(E);T	I,a3;J$1075,I,K;D	K,K;d(N)(K),K;AI$6,K,a3;J$2064,I,K;D	K,K;C(N)(K),K;T	K,a1;T	H,a3;J$4,K,K;D	K,K;C(N)(K),K;Q$0,K;AZ	a2;R	a3;a1:T	H,a3;a2:D	H,K;C(N)(K),K;J$8,K,K;D	K,K;C(N)(K),K;Q$0,K;AT	a3
C	H,l0+8(FP)
A$8406178,F;A	c,G;A	H,K;A	I,H;A	K,I;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn24491(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4;A	32(E),N
C	l0+8(FP),H
a3:J$8,H,I;D	I,I;C(N)(I),I;T	I,a6;C	I,68a;J$4,I,H;A E,8a;C H,16a;O ·gcasmFwdFn25153(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),F;A	·_consts+1136(SB),G;C(F)(G),F;u	56(E),(G,K);s	K,F;AA	a8;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),H;s	H,F;k	a7;A(t),I;C	68a,H;O(I)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:
Y(Z)
a5:A	I,E;a6:C	80(E),H;J$32,H,H;C	H,80(E)
Y(Z)
a7:A	F,E;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn24434(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;T	H,a4
A	E,m+0(FP)
C	H,l0+8(FP)
C	80(E),G;C	G,68a;W$32,G,K;C	K,80(E);W$4,G,F;A	H,I;A$1,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn25401(SB);C 32a,E;Q$0,E;AT	a0;A$1,G;R	a1;a0:C	68a,G;W$20,G,F
A	m+0(FP),E
A$2,H
C	l0+8(FP),I
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn25401(SB);C 32a,E;Q$0,E;AC	GT,G;a1:C	68a,I
A	m+0(FP),E
C	I,80(E);M	G,a3
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),I;M	E,a2
C	l0+8(FP),H
A	c,F;R	a9;a2:
C	l0+8(FP),H
J	H,E,F;W$1,F,F;R	a7;a3:A	c,E;R	a5;a4:A	c,E;a5:
C E,r0+16(FP)
Y(Z)
a6:W$1,F,F;a7:Q	F,H;AP	a8;D	F,G;d(I)(G),G;Q$46,G;k	a6;R	a9;a8:A	c,F;a9:M	F,aa;A	c,F;R	ah;aa:Q	F,H;k	ab;A	c,F;R	af;ab:W$1,F,F;R	ad;ac:W$1,F,F;ad:Q	F,H;AP	ae;D	F,G;d(I)(G),G;Q$46,G;k	ac;R	af;ae:A	c,F;af:M	F,ag;A	c,F;R	ah;ag:J	H,E,G;W	F,G,G;J$1,F,F;W$1,G,E;ah:T	E,aj;M	F,ai;A	H,F;ai:A	F,H;A$5381,G;R	ak;aj:A$26,E
C E,r0+16(FP)
Y(Z)
ak:D	F,K;d(I)(K),K;A	·_consts+1144(SB),N;J	N,K,K;D	K,K;r(I)(K),K;J	G<<5,G,G;AB	G,K,G;J$1,F,F;J	E,H,K;Q	K,F;Aj	ak;D	G,H;Av$32,G,$32,I;A$68174085,F;Au	F,H,H;W	H,I,I;J	I>>1,H,H;J	H>>37,G,I;At$37,H,H;W	H<<6,I,E;R	a5

TEXT ·Fn24455(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),K;C	96(E),N;W	N,K,N;A	32(E),P;Q$65536,N;AV	a0;O Hp24(SB);R	a8;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
W$32,K,K;C	K,80(E);T	I,a3;J$1075,I,K;D	K,K;d(P)(K),K;AI$6,K,a3;J$2064,I,K;D	K,K;C(P)(K),K;T	K,a1;T	H,a3;J$4,K,K;D	K,K;C(P)(K),K;Q$0,K;AZ	a2;R	a3;a1:T	H,a3;a2:D	H,K;C(P)(K),K;J$8,K,K;D	K,K;C(P)(K),K;Q$0,K;AT	a3
C	I,l1+12(FP)
A$8406178,F;A	c,G;A	H,K;A	I,H;A	K,I;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn24491(SB)
A	m+0(FP),E
C	40(E),K;M	K,a4
C	l0+8(FP),H
C	l1+12(FP),I
a3:A E,8a;S(H,I),16a;O ·gcasmFwdFn24456(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),F
C	l0+8(FP),G
J$8,G,G;D	G,G;A	·_consts+1136(SB),K;C(F)(K),K;u	56(E),(N,P);C(F)(G),H;s	P,K;AA	a7;J	K<<4,N,F;u(F),(F,t);A	Ty4(SB),K;s	K,F;k	a6;A	G,64a;A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:
Y(Z)
a5:A	32(I),E;A	64a,H;C	c,(E)(H);C	80(I),E;J$32,E,E;C	E,80(I)
Y(Z)
a6:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn24586(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;C	G,68a;W$16,G,K;C	K,80(E);W$4,G,N;D	N,N;C	H,(F)(N);D	K,K;A	K,80a;A	c,(F)(K);W$4,G,G;D	G,G;A	G,72a;C(F)(G),H;C	H,64a;A$9362314,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37992(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,a0;A	80a,K;C	64a,N;C	N,(G)(K);J	N,E,N;A	72a,P;C	N,(G)(P);C	68a,N;W$12,N,U;D	U,U;C	E,(G)(U);A	c,E;R	a1;a0:A	80a,K;C	c,(G)(K);C	68a,N;W$12,N,P;D	P,P;C	c,(G)(P);A	72a,P;A$2,E;a1:M	E,a9;C(G)(P),U;D	U,j;d(G)(j),j;Q$58,j;k	a2;J$1,U,U;C	U,(G)(P);A	c,E;R	a3;a2:A$5,E;a3:T	E,a6;C(G)(P),U;D	U,j;d(G)(j),j;Q$59,j;k	a4;J$1,U,U;C	U,(G)(P);A	c,E;R	a5;a4:A$5,E;a5:M	E,a9;a6:C(G)(P),H;C	H,60a;A	F,E;A$9836296,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37992(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,a7;A	80a,K;C	60a,N;C	N,(G)(K);J	N,E,N;A	72a,P;C	N,(G)(P);C	68a,N;W$12,N,P;D	P,P;C	E,(G)(P);R	a8;a7:A	80a,K;C	c,(G)(K);C	68a,N;W$12,N,P;D	P,P;C	c,(G)(P);a8:W$12,N,P;D	P,P;C(G)(P),U;T	U,ab;C(G)(K),j;W$1,U,U;R	ae;a9:
C	l1+12(FP),H
D	H,H;C	c,(G)(H);A$43,E;aa:C	N,80(F)
C E,r0+16(FP)
Y(Z)
ab:C(G)(K),H;C(G)(P),I;A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn25405(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ac;A	32(F),H
C	l1+12(FP),I
D	I,I;C	E,(H)(I);Q$0,E;A$27,H;v	EQ,H,c,E;C	68a,N;R	aa;ac:A	c,E
C E,r0+16(FP)
Y(Z)
ad:W$1,U,U;ae:D	j,V;d(G)(V),V;Q$32,V;AC	NE,f;Q$9,V;AC	NE,V;AH	f,V;k	af;C	U,(G)(P);J$1,j,j;C	j,(G)(K);M	U,ad;R	ab;af:C(G)(K),j;R	ah;ag:W$1,U,U;ah:J	j,U,V;D	V,V;d(G)(V),V;Q$32,V;AC	NE,f;Q$9,V;AC	NE,V;AH	f,V;k	ab;C	U,(G)(P);M	U,ag;R	ab

TEXT ·Fn24638(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	ab;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
W$32,F,F;C	F,80(E);A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn24276(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2
C	l1+12(FP),I
J$32,I,H;A E,8a;C H,16a;O ·gcasmFwdFn24602(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2
C	l1+12(FP),I
J$72,I,H;A E,8a;C H,16a;O ·gcasmFwdFn24504(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;A	32(E),F
C	l1+12(FP),G
J$116,G,K;D	K,K;C(F)(K),N;T	N,a1;A	K,64a;A	c,H;A	c,I;R	a8;a1:J$112,G,K;D	K,K;A	·_consts+1136(SB),N;C(F)(N),N;u	56(E),(P,U);C(F)(K),H;s	U,N;AA	a6;J	N<<4,P,F;u(F),(F,t);A	Ty4(SB),N;s	N,F;k	a5;A	K,64a;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a2;A	32(E),F;A	64a,G;A	c,(F)(G);A	·_consts+1136(SB),G;C(F)(G),F;u	56(E),(G,K);s	K,F;AA	a4;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),H;s	H,F;k	a3;A(t),I
C	l1+12(FP),H
O(I)
A	m+0(FP),I
C	40(I),F;M	F,a2;C	80(I),E;J$32,E,E;C	E,80(I)
Y(Z)
a2:
Y(Z)
a3:A	F,E;A	Ty1(SB),I;O	Tsig(SB);a4:O	Tbnd(SB);a5:A	F,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);a7:C	60a,N;J$4,N,H;A	G,I
C	l1+12(FP),G
a8:J$112,G,N;D	N,N;C(F)(N),N;J	N,H,N;D	N,N;A	·_consts+1136(SB),P;C(F)(P),P;u	56(E),(U,j);C(F)(N),F;s	j,P;AA	aa;J	P<<4,U,N;u(N),(N,t);A	Ty4(SB),P;s	P,N;k	a9;C	H,60a;C	I,56a;A(t),I;A	F,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a2;A	32(E),F;C	56a,G;J$1,G,G;A	64a,K;C(F)(K),N;Q	G,N;AP	a7
C	l1+12(FP),G
R	a1;a9:A	N,E;A	P,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn24912(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	ab;a0:A	32(E),G;W$32,F,F;C	F,80(E);A	·_consts+1152(SB),F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	aa;J	F<<4,G,F;u(F),(F,t);A	Ty2(SB),G;s	G,F;k	a9
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
A(t),F;A$1,H;A$12,I;O(F)
A	m+0(FP),F
C	40(F),G;M	G,a4;M	E,a1;A$27,H;R	a6;a1:
C	l1+12(FP),H
A$8746116,I;A$16340,G;A	E,K;A	F,E;A	K,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn25190(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a4;T	E,a2;A	K,F;A$27,H;R	a6;a2:A	32(K),F;A	·_consts+1152(SB),G;C(F)(G),F;u	56(K),(G,N);s	N,F;AA	a8;J	F<<4,G,F;u(F),(E,t);A	Ty2(SB),H;s	H,E;k	a7;A(t),F;A	K,E;A$1,H;A$72,I;O(F)
A	m+0(FP),F
C	40(F),G;M	G,a4;M	E,a3;A$27,H;R	a6;a3:A	32(F),K;J$16,E,N;J$28,E,P;D	P,P;A$65536,U;C	U,(K)(P);J$24,E,P;D	P,P;C	c,(K)(P);D	N,N;A	c,(K)(N);J$12,E,N;D	N,N;A$268435455,P;C	P,(K)(N);J$8,E,N;D	N,N;C	c,(K)(N);D	E,N;A	c,(K)(N)
C	l0+8(FP),H
A$8398516,I;A$16341,G;A	E,K;A	F,E;A	K,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn24522(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;T	N,a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:Q$0,E;A$27,H;v	NE,H,c,H;A	K,F;a6:C	80(F),I;J$32,I,I;C	I,80(F);A	H,E
C E,r0+16(FP)
Y(Z)
a7:A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:AU$0;R	ab

TEXT ·Fn2497(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;J$28,H,P;D	P,P;C(N)(P),P;Q$1,P;k	a1;A	·_consts+160(SB),P;J$56,H,U;D	U,U;d(N)(U),U;J$48,H,K;C(N)(P),P;Q$8,U;k	a3;T	P,a5;D	K,U;C(N)(U),U;J$16,U,U;D	U,U;C(N)(U),U;Q	P,U;n	a5;J$16,P,j;D	j,j;d(N)(j),j;AI$0,j,a6;J$312,U,j;D	j,j;C(N)(j),j;T	j,a0;J$328,U,U;D	U,U;C(N)(U),U;W$1,j,j;R	a9;a0:A	c,j;R	a7;a1:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a2;A$1,H;A	c,I;A	c,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;M	N,a2
Y(Z)
a2:
Y(Z)
a3:M	P,a4;A$9,H;A$1,I;A	c,F;A$18,G;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;M	N,a2
Y(Z)
a4:J$4,P,P;D	P,P;C(N)(P),N;J$20,N,F;A$3,H;A$1,I;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;M	N,a2
Y(Z)
a5:J$8,I,E;D	E,E;A$3,H;C	H,(N)(E)
Y(Z)
a6:J$8,U,U;D	U,U;C(N)(U),U;Q	P,U;AC	EQ,j;n	a7;M	U,a6;a7:M	j,a5;R	a3;a8:J$4,U,U;W$1,j,j;a9:D	U,V;C(N)(V),V;Q	P,V;AC	EQ,V;n	aa;M	j,a8;A	V,j;R	a7;aa:A	V,j;R	a7

TEXT ·Fn25309(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
A	32(E),G;C	80(E),K;C	K,76a;W$16,K,H;C	H,84a;C	H,80(E);W$4,K,N;D	N,N;A$100000,P;C	P,(G)(N);W$8,K,K;D	K,K;C	c,(G)(K);D	H,K;A	K,96a;A	c,(G)(K);A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn25395(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;T	E,a0;A$27,I;R	a7;a0:A	F,E;C	84a,H;A$9362624,I;A$1,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a4;T	E,a1;A	G,F;A$27,I;R	a7;a1:A	G,E;C	84a,H
C	l3+20(FP),I
C	l4+24(FP),F
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn25394(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a4;T	E,a2;A	G,F;A$27,I;R	a7;a2:A	32(G),F
C	l0+8(FP),K
J$2280,K,K;D	K,K;A	K,88a;C(F)(K),K
C	l1+12(FP),N
J	N<<2,K,K;D	K,K;C(F)(K),H;A	96a,K;C(F)(K),I;A	G,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn25067(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;T	E,a3;A	32(F),H;A	c,I;R	a6;a3:C	E,80a;A	F,E;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn25153(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I;A	88a,F;C(I)(F),F
C	l1+12(FP),G
J	G<<2,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn25070(SB)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:A	c,E
C E,r0+32(FP)
Y(Z)
a5:A	32(I),H;C	80a,E;A	I,F;A$27,I;a6:A	88a,G;C(H)(G),G
C	l1+12(FP),K
J	K<<2,G,G;D	G,G;C	E,(H)(G);a7:C	76a,H;C	H,80(F);A	I,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn25355(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;C	80(E),K;W$16,K,F;C	F,80(E);J$40,H,N;D	N,N;C(G)(N),N;T	N,a0;J$160,N,N;D	N,N;C(G)(N),N;M	N,a2;a0:J$20,H,N;D	N,N;C(G)(N),N;M	N,a1;A	c,H;R	ag;a1:J$188,N,N;D	N,N;C(G)(N),N;M	N,a2;A	c,H;R	ag;a2:
A	E,m+0(FP)
C	K,84a;D	N,P;C(G)(P),P;A$922961,U;Q	U,P;n	a4;D	F,K;C	N,(G)(K);A$9067878,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn24486(SB)
A	m+0(FP),G
C	40(G),K;M	K,a3;A	G,E;C	84a,K;A	c,H;R	ag;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:C	N,76a;J$20,N,H;C	H,72a;A E,8a;C H,16a;O ·gcasmFwdFn37806(SB);C 24a,E
A	m+0(FP),E
A	32(E),I;C	76a,F;J$48,F,G;D	G,G;d(I)(G),G;AI$0,G,a6;J$44,F,H;D	H,H;A	·_consts+1160(SB),G;C(I)(G),G;C(I)(H),H;A$28255056,K;Q	K,G;n	a5;C	H,80a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),I;C	80a,H;C	76a,F;A$28255056,K;a5:Q	K,H;AC	EQ,H;R	a7;a6:A	c,H;a7:C	72a,G;D	G,G;C(I)(G),G;AH$15,G;k	a8;A	c,K;A	c,N;R	ad;a8:A	·_consts+1160(SB),K;C(I)(K),K;A$28255056,N;Q	N,K;n	a9;C	G,68a;C	H,64a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),H
A	32(H),I;A	H,E;C	64a,H;C	76a,F;C	68a,G;a9:A	·_consts+1168(SB),K;C(I)(K),K;J$24,F,N;D	N,N;C(I)(N),N;w$1073741823,N,P;Q	P,K;k	af;w$3,G,K;Q$1,K;k	aa;J$40,F,K;D	K,K;C(I)(K),P;M	P,ae;aa:AI$7,G,ab;A	·_consts+1176(SB),K;J$36,F,P;C	P,(I)(K);ab:J	N,N,K;w	G<<29,K,K;As$31,K,$1,K;J$32,F,N;D	N,N;C(I)(N),N;J$36,F,P;D	P,P;C(I)(P),P;D	N,U;C	P,(I)(U);w$2147483647,K,K;A$28255128,U;Q	U,P;k	ac;AH$15,G;A$28255056,N;R	ad;ac:W$4,P,P;D	P,P;C	N,(I)(P);AH$15,G;A$28255056,N;ad:J$24,F,F;D	F,F;C	K,(I)(F);n	af;AI$7,G,af;J$80,N,F;D	F,F;C	c,(I)(F);R	af;ae:W$1,P,F;C	F,(I)(K);af:C	84a,K;ag:C	K,80(E);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn25458(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;T	I,a0;A	32(E),F;R	a3;a0:A$1,E;a1:
C E,r0+16(FP)
Y(Z)
a2:W$1,I,I;J$8,H,H;a3:D	H,G;C(F)(G),G;W$2,G,K;Q$2,K;AZ	a5;Q$2,G;k	a4;J$4,H,G;D	G,G;C(F)(G),G;Q$2,G;Aj	a8;R	a9;a4:Q$4,G;k	a8;J$4,H,G;D	G,G;C(F)(G),G;AI$31,G,a8;R	aa;a5:Q$5,G;k	a6;J$4,H,G;D	G,G;C(F)(G),G;A$16777216,K;W	K,G,G;AF$16760832,G;AA	a8;R	ab;a6:Q$8,G;k	a7;J$4,H,G;D	G,G;C(F)(G),G;Q$2,G;Aj	a8;R	ac;a7:Q$9,G;k	a8;J$4,H,G;D	G,G;C(F)(G),G;Q$1,G;AP	ad;a8:Q$1,I;k	a2;R	a0;a9:A	c,E
C E,r0+16(FP)
Y(Z)
aa:A	c,E;R	a1;ab:A	c,E
C E,r0+16(FP)
Y(Z)
ac:A	c,E
C E,r0+16(FP)
Y(Z)
ad:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn25488(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$1623,H,F;D	F,F;d(I)(F),F;T	F,a0;A	c,H;R	ap;a0:J$1488,H,F;D	F,F;C(I)(F),F;AI$31,F,a1;A	c,H;R	ap;a1:J$1624,H,F;D	F,F;d(I)(F),F;A	F,G;A$9,K;AH	K,G;n	a2;A	c,H;R	ap;a2:J$492,H,K;D	K,K;C(I)(K),K;Q$15,K;k	a3;A	c,H;R	ap;a3:AL$1,F,a8;J$24,H,K;D	K,K;C(I)(K),K;J$1452,H,N;D	N,N;C(I)(N),N;Q	K,N;n	a4;A$1,H;R	ap;a4:AL$3,G,a5;J$56,H,K;D	K,K;C(I)(K),K;M	K,a6;a5:AH$12,G;k	a8;A$1,H;R	ap;a6:J$1548,H,K;D	K,K;C(I)(K),K;J$1432,H,N;D	N,N;C(I)(N),N;Q	K,N;AA	a7;A$1,H;R	ap;a7:AI$2,G,ao;a8:AI$1,F,a9;A	c,H;R	ap;a9:J$328,H,F;D	F,F;C(I)(F),F;T	F,aa;A$1,H;R	ap;aa:J$32,H,F;D	F,F;C(I)(F),F;T	F,ab;A$1,H;R	ap;ab:J$44,H,F;D	F,F;C(I)(F),I;T	I,ac;A$1,H;R	ap;ac:
A	E,m+0(FP)
C	H,l0+8(FP)
J$72,H,H;A E,8a;C H,16a;O ·gcasmFwdFn25468(SB);C 24a,E;M	E,ad
A	m+0(FP),H
A	32(H),H;R	al;ad:
C	l0+8(FP),I
J$104,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25468(SB);C 24a,E;M	E,ae
A	m+0(FP),I
A	32(I),H;R	al;ae:
C	l0+8(FP),I
J$136,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25468(SB);C 24a,E;M	E,af
A	m+0(FP),I
A	32(I),H;R	al;af:
C	l0+8(FP),I
J$168,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25468(SB);C 24a,E;M	E,ag
A	m+0(FP),I
A	32(I),H;R	al;ag:
C	l0+8(FP),I
J$200,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25468(SB);C 24a,E;M	E,ah
A	m+0(FP),I
A	32(I),H;R	al;ah:
C	l0+8(FP),I
J$232,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25468(SB);C 24a,E;M	E,ai
A	m+0(FP),I
A	32(I),H;R	al;ai:
C	l0+8(FP),I
J$264,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25468(SB);C 24a,E;M	E,aj
A	m+0(FP),I
A	32(I),H;R	al;aj:
C	l0+8(FP),I
J$296,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25468(SB);C 24a,E
A	m+0(FP),I
A	32(I),I;T	E,ak;A	I,H
C	l0+8(FP),I
R	am;ak:A	I,H;al:
C	l0+8(FP),I
J$1516,I,F;D	F,F;C(H)(F),F;Q$0,F;AT	am;A$1,H;R	ap;am:J$56,I,F;D	F,F;C(H)(F),F;M	F,an;A	c,H;R	ap;an:J$1548,I,F;D	F,F;C(H)(F),F;J$1432,I,I;D	I,I;C(H)(I),H;Q	F,H;AC	LO,H;R	ap;ao:A$1,H;ap:A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn25511(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),K;J$96,I,N;D	N,N;d(K)(N),P;A	P,U;Q	U,F;n	a4;J$94,I,U;D	U,U;d(K)(U),j;M	j,a0;r	F,(K)(N);R	a4;a0:
A	E,m+0(FP)
Q$1,j;k	a2;w$127,P,K;Q$8,K;Aj	a1;A$9214071,H;A$9125777,I;A$915,F;A$8874198,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;M	K,a3;O Hp24(SB);R	a6;a1:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
A	N,80a;A	U,72a;J	K<<5,H,F;J$72,F,H;J$4,I,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn25467(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),F;A	80a,G
C	l2+16(FP),K
r	K,(F)(G);A	72a,G;r	c,(F)(G)
C	l0+8(FP),H
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn25483(SB);C 24a,E
A	m+0(FP),F
C	40(F),F;M	F,a3
C E,r0+24(FP)
Y(Z)
a2:A$9426600,H;A$9125777,I;A$911,F;A$8874198,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;M	K,a3;O Hp24(SB);R	a5;a3:A	c,E
C E,r0+24(FP)
Y(Z)
a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:R	a5;a6:R	a6

TEXT ·Fn25554(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;C	80(E),N;W$16,N,P;C	P,80(E);J$80,H,U;D	U,U;C(K)(U),j;D	P,V;C	j,(K)(V);J$84,H,f;D	f,f;C(K)(f),f;W$12,N,X;D	X,X;C	f,(K)(X);J$126,H,X;D	X,X;d(K)(X),X;W$4,N,g;D	g,g;J$8,j,l;D	l,l;J$12,j,y;D	y,y;Q$0,X;AC	NE,X;r	X,(K)(g);C(K)(y),X;W$2,X,X;C	X,X;C(K)(l),g;s$25,X;AP	bn;A$·Fn25554_jt156(SB),F;D X,AO;A(F)(AO<<3),AO;R(AO);q$0xD29EB43B;q$0xF2AE01DB;q$0xF2DF09DB;R a0;q$0xD29E4EDB;q$0xF2AFCD5B;q$0xF2DCA9DB;R a1;q$0xD2810F5B;q$0xF2AF253B;q$0xF2DA49DB;R a3;q$0xD29235BB;q$0xF2AD5C9B;q$0xF2CAA9DB;R a9;q$0xD2933A9B;q$0xF2A9AB5B;q$0xF2DB69DB;R ac;q$0xD286BF7B;q$0xF2ADD43B;q$0xF2D7291B;R ag;q$0xD28FE3DB;q$0xF2AB637B;q$0xF2D1A91B;R an;q$0xD299677B;q$0xF2AD2EDB;q$0xF2C2491B;R ar;q$0xD294965B;q$0xF2B2A6DB;q$0xF2DEA91B;R as;q$0xD291919B;q$0xF2B9FADB;q$0xF2DCCC1B;R ax;q$0xD296EBFB;q$0xF2BBC2BB;q$0xF2DBEC1B;R ay;q$0xD28D277B;q$0xF2B80B5B;q$0xF2CF2C1B;R b0;q$0xD290195B;q$0xF2B4F99B;q$0xF2C5CC1B;R b6;q$0xD28A32BB;q$0xF2BCB43B;q$0xF2C88AFB;R b8;q$0xD2879D9B;q$0xF2BAF17B;q$0xF2C86AFB;R ba;q$0xD28AA05B;q$0xF2BD5C1B;q$0xF2DDEAFB;R bf;q$0xD293805B;q$0xF2B7395B;q$0xF2CAAAFB;R bh;q$0xD29BECFB;q$0xF2B7E57B;q$0xF2D18AFB;R bi;q$0xD29824FB;q$0xF2A800BB;q$0xF2DEC5DB;R bn;q$0xD2906FFB;q$0xF2A4F17B;q$0xF2C465DB;R bl;q$0xD291141B;q$0xF2A472DB;q$0xF2CD05DB;R bm;a0:J$1,g,X;D	X,X;d(K)(X),X;Q$101,X;k	bn;D	g,X;d(K)(X),X;Q$116,X;k	bn;A$61,F;R	bo;a1:J$2,g,X;D	X,X;d(K)(X),X;Q$97,X;k	a2;D	g,X;AD(K)(X),X;A$26998,g;Q	g,X;k	bn;A$59,F;R	bo;a2:Q$101,X;k	bn;D	g,X;AD(K)(X),X;A$26465,g;Q	g,X;k	bn;A$20,F;R	bo;a3:J$3,g,X;D	X,X;d(K)(X),X;W$101,X,l;Q$6,l;AZ	a6;Q$101,X;k	a4;D	g,X;AD(K)(X),X;J$2,g,g;D	g,g;d(K)(g),g;A$24932,l;AB	X,l,X;A$116,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$32,F;R	bo;a4:Q$103,X;k	a5;D	g,X;AD(K)(X),X;J$2,g,g;D	g,g;d(K)(g),g;A$29797,l;AB	X,l,X;A$97,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$33,F;R	bo;a5:Q$107,X;k	bn;D	g,X;AD(K)(X),X;J$2,g,g;D	g,g;d(K)(g),g;A$26988,l;AB	X,l,X;A$110,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$44,F;R	bo;a6:Q$109,X;k	a7;D	g,X;AD(K)(X),X;J$2,g,g;D	g,g;d(K)(g),g;A$29286,l;AB	X,l,X;A$111,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$36,F;R	bo;a7:Q$116,X;k	a8;D	g,X;AD(K)(X),X;J$2,g,g;D	g,g;d(K)(g),g;A$28520,l;AB	X,l,X;A$115,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$37,F;R	bo;a8:Q$121,X;k	bn;D	g,X;AD(K)(X),X;J$2,g,g;D	g,g;d(K)(g),g;A$24950,l;AB	X,l,X;A$114,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$58,F;R	bo;a9:J$4,g,X;D	X,X;d(K)(X),X;Q$101,X;k	aa;D	g,X;C(K)(X),X;A$1735287154,g;Q	g,X;k	bn;A$49,F;R	bo;aa:Q$104,X;k	ab;D	g,X;C(K)(X),X;A$1952542778,g;Q	g,X;k	bn;A$3,F;R	bo;ab:Q$119,X;k	bn;D	g,X;C(K)(X),X;A$1869376609,g;Q	g,X;k	bn;A$21,F;R	bo;ac:J$5,g,X;D	X,X;d(K)(X),X;Q$101,X;k	ad;D	g,X;C(K)(X),X;J$4,g,g;D	g,g;d(K)(g),g;A$1802465123,l;AB	X,l,X;A$105,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$31,F;R	bo;ad:Q$114,X;k	ae;D	g,X;C(K)(X),X;J$4,g,g;D	g,g;d(K)(g),g;A$1987208563,l;AB	X,l,X;A$101,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$53,F;R	bo;ae:Q$116,X;k	bn;D	g,X;C(K)(X),X;J$4,g,g;D	g,g;d(K)(g),g;A$1701012321,l;AB	X,l,l;AB$112,g,y;AE	l,y,l;M	l,af;A$18,F;R	bo;af:A$1701869669,l;AB	X,l,X;A$99,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$34,F;R	bo;ag:J$6,g,X;D	X,X;d(K)(X),X;W$100,X,l;Q$1,l;AZ	aj;Q$100,X;k	ah;D	g,X;C(K)(X),X;J$4,g,g;D	g,g;AD(K)(g),g;A$1952804154,l;AB	X,l,X;A$28520,l;AB	g,l,g;AE	g,X,X;M	X,bn;A$1,F;R	bo;ah:Q$101,X;k	bn;D	g,X;C(K)(X),X;J$4,g,g;D	g,g;AD(K)(g),g;A$1751348026,l;AB	X,l,l;A$28005,y;AB	g,y,y;AE	l,y,l;M	l,ai;A$5,F;R	bo;ai:A$1919381621,l;AB	X,l,X;A$25697,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$65,F;R	bo;aj:Q$104,X;k	ak;D	g,X;C(K)(X),X;J$4,g,g;D	g,g;AD(K)(g),g;A$1919313266,l;AB	X,l,X;A$29541,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$51,F;R	bo;ak:Q$114,X;k	al;D	g,X;C(K)(X),X;J$4,g,g;D	g,g;AD(K)(g),g;A$1701209458,l;AB	X,l,X;A$25970,l;AB	g,l,g;AE	g,X,X;M	X,bn;A$50,F;R	bo;al:Q$115,X;k	bn;D	g,X;C(K)(X),X;J$4,g,g;D	g,g;AD(K)(g),g;A$1635021626,l;AB	X,l,l;A$30068,y;AB	g,y,y;AE	l,y,l;M	l,am;A$7,F;R	bo;am:A$1768978533,l;AB	X,l,X;A$25970,l;AB	g,l,g;AE	g,X,X;M	X,bn;A$35,F;R	bo;an:J$7,g,X;D	X,X;d(K)(X),X;W$101,X,l;Q$3,l;AZ	ap;Q$101,X;k	ao;D	g,X;C(K)(X),X;J$3,g,g;D	g,g;C(K)(g),g;A$1915577961,l;AB	X,l,X;A$1735287154,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$41,F;R	bo;ao:Q$104,X;k	bn;D	g,X;C(K)(X),X;J$3,g,g;D	g,g;C(K)(g),g;A$1831691881,l;AB	X,l,X;A$1668571501,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$38,F;R	bo;ap:Q$110,X;k	aq;D	g,X;C(K)(X),X;J$3,g,g;D	g,g;C(K)(g),g;A$1633906540,l;AB	X,l,X;A$1869182049,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$45,F;R	bo;aq:Q$121,X;k	bn;D	g,X;C(K)(X),X;J$3,g,g;D	g,g;C(K)(g),g;A$1869181552,l;AB	X,l,X;A$1953067631,l;AB	g,l,g;AE	X,g,X;M	X,bn;A$67,F;R	bo;ar:J$8,g,X;D	X,X;d(K)(X),X;Q$108,X;k	bn;D	g,X;A(K)(X),X;A$8026381506781016122,g;s	g,X;k	bn;A$66,F;R	bo;as:J$9,g,X;D	X,X;d(K)(X),X;W$101,X,l;Q$9,l;AZ	av;Q$101,X;k	au;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;d(K)(g),g;A$7596553519254300011,l;AB	X,l,l;A$118,y;AB	g,y,y;AE	l,y,l;AW	l,at;A$63,F;R	bo;at:A$7741528756228220275,l;AB	X,l,X;A$105,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$54,F;R	bo;au:Q$110,X;k	bn;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;d(K)(g),g;A$7598807758576447331,l;AB	X,l,X;A$111,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$62,F;R	bo;av:Q$116,X;k	aw;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;d(K)(g),g;A$7306915768252593013,l;AB	X,l,X;A$110,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$57,F;R	bo;aw:Q$121,X;k	bn;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;d(K)(g),g;A$7598258015748579642,l;AB	X,l,X;A$116,l;AB	g,l,g;AE	g,X,X;AW	X,bn;A	c,F;R	bo;ax:J$10,g,X;D	X,X;d(K)(X),X;Q$114,X;k	bn;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;AD(K)(g),g;A$7377227664244106610,l;AB	X,l,X;A$25972,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$52,F;R	bo;ay:J$11,g,X;D	X,X;d(K)(X),X;Q$101,X;k	az;D	g,X;A(K)(X),X;J$3,g,g;D	g,g;A(K)(g),g;A$3275364211029340003,l;AB	X,l,X;A$8104636743005660532,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$30,F;R	bo;az:Q$115,X;k	bn;D	g,X;A(K)(X),X;J$3,g,g;D	g,g;A(K)(g),g;A$8607064322498650477,l;AB	X,l,X;A$7237954716786714157,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$46,F;R	bo;b0:J$12,g,X;D	X,X;d(K)(X),X;W$100,X,l;Q$4,l;AZ	b3;Q$100,X;k	b1;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;D(K)(g),g;A$7237123168202350956,l;AB	X,l,X;A$1701406313,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$43,F;R	bo;b1:Q$101,X;k	b2;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;D(K)(g),g;A$3275364211029340003,l;AB	X,l,X;A$1735287154,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$29,F;R	bo;b2:Q$104,X;k	bn;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;D(K)(g),g;A$3271142129223427689,l;AB	X,l,X;A$1668571501,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$40,F;R	bo;b3:Q$108,X;k	b4;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;D(K)(g),g;A$8026308874470646115,l;AB	X,l,X;A$1869771886,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$23,F;R	bo;b4:Q$110,X;k	b5;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;D(K)(g),g;A$8820707168001226081,l;AB	X,l,X;A$1869182049,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$22,F;R	bo;b5:Q$115,X;k	bn;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;D(K)(g),g;A$8227360120361935713,l;AB	X,l,X;A$1701277281,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$17,F;R	bo;b6:J$13,g,X;D	X,X;d(K)(X),X;Q$104,X;k	b7;D	g,X;A(K)(X),X;J$5,g,g;D	g,g;A(K)(g),g;A$3275364211029340003,l;AB	X,l,X;A$8387794212886508654,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$27,F;R	bo;b7:Q$116,X;k	bn;D	g,X;A(K)(X),X;J$5,g,g;D	g,g;A(K)(g),g;A$7146496209793016673,l;AB	X,l,X;A$7310312382841171316,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$14,F;R	bo;b8:J$14,g,X;D	X,X;d(K)(X),X;Q$101,X;k	b9;D	g,X;A(K)(X),X;J$6,g,g;D	g,g;A(K)(g),g;A$7795014556134368097,l;AB	X,l,X;A$7449364345741470765,l;AB	g,l,g;AE	g,X,X;AW	X,bn;A$16,F;R	bo;b9:Q$103,X;k	bn;D	g,X;A(K)(X),X;J$6,g,g;D	g,g;A(K)(g),g;A$7290611397868872545,l;AB	X,l,X;A$7956000646299018541,l;AB	g,l,g;AE	g,X,X;AW	X,bn;A$15,F;R	bo;ba:J$15,g,X;D	X,X;d(K)(X),X;Q$101,X;k	bc;D	g,X;A(K)(X),X;J$7,g,g;D	g,g;A(K)(g),g;A$3275364211029340003,l;AB	X,l,l;A$7449364345741470765,y;AB	g,y,y;AE	y,l,l;AW	l,bb;A$26,F;R	bo;bb:A$7526769937478023031,l;AB	X,l,X;A$8386093285716682088,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$60,F;R	bo;bc:Q$103,X;k	bd;D	g,X;A(K)(X),X;J$7,g,g;D	g,g;A(K)(g),g;A$3275364211029340003,l;AB	X,l,X;A$7956000646299018541,l;AB	g,l,g;AE	g,X,X;AW	X,bn;A$25,F;R	bo;bd:Q$110,X;k	bn;D	g,X;A(K)(X),X;J$7,g,g;D	g,g;A(K)(g),g;A$3275364211029340003,l;AB	X,l,l;A$8028075772393516077,y;AB	g,y,y;AE	l,y,l;AW	l,be;A$28,F;R	bo;be:A$8026308960639218288,l;AB	X,l,X;A$8028075781016940143,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$64,F;R	bo;bf:J$16,g,X;D	X,X;d(K)(X),X;Q$101,X;k	bg;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;A(K)(g),g;A$7379539894159107689,l;AB	X,l,X;A$7164780000596747625,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$39,F;R	bo;bg:Q$103,X;k	bn;D	g,X;A(K)(X),X;J$8,g,g;D	g,g;A(K)(g),g;A$8243107338930713204,l;AB	X,l,X;A$7956000646299018541,l;AB	g,l,g;AE	g,X,X;AW	X,bn;A$56,F;R	bo;bh:J$17,g,X;D	X,X;d(K)(X),X;Q$101,X;k	bn;D	g,X;A(K)(X),X;J$8,g,l;D	l,l;A(K)(l),l;J$16,g,g;D	g,g;d(K)(g),g;A$8458091574913364592,y;AB	X,y,X;A$7017568593162627188,y;AB	l,y,l;AE	X,l,X;A$116,l;AB	l,g,g;AE	g,X,X;AW	X,bn;A$47,F;R	bo;bi:J$18,g,X;D	X,X;d(K)(X),X;Q$101,X;k	bj;D	g,X;A(K)(X),X;J$8,g,l;D	l,l;A(K)(l),l;J$16,g,g;D	g,g;AD(K)(g),g;A$7237123447387416169,y;AB	X,y,X;A$7598466905525544553,y;AB	l,y,l;AE	X,l,X;A$25454,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$42,F;R	bo;bj:Q$110,X;k	bn;D	g,X;A(K)(X),X;J$8,g,l;D	l,l;A(K)(l),l;J$16,g,g;D	g,g;AD(K)(g),g;A$3275364211029340003,y;AB	X,y,y;A$8388362703419435364,AG;AB	l,AG,AG;AE	y,AG,y;A$28521,AG;AB	g,AG,g;AE	y,g,y;AW	y,bk;A$24,F;R	bo;bk:A$8458091574913364592,y;AB	X,y,X;A$8386118574450632820,y;AB	l,y,l;AE	X,l,X;AE	g,X,X;AW	X,bn;A$48,F;R	bo;bl:J$24,g,X;D	X,X;d(K)(X),X;Q$121,X;k	bn;D	g,X;A(K)(X),X;J$8,g,l;D	l,l;A(K)(l),l;J$16,g,g;D	g,g;A(K)(g),g;A$8371475252671313011,y;AB	X,y,X;A$8390891584508289394,y;AB	l,y,l;AE	X,l,X;A$8388361629458592557,l;AB	g,l,g;AE	X,g,X;AW	X,bn;A$55,F;R	bo;bm:J$26,g,X;D	X,X;d(K)(X),X;Q$110,X;k	bn;D	g,X;A(K)(X),X;J$8,g,l;D	l,l;A(K)(l),l;J$16,g,y;D	y,y;A(K)(y),y;J$24,g,g;D	g,g;AD(K)(g),g;A$7146495123166290785,AG;AB	X,AG,X;A$7002372221548392047,AG;AB	l,AG,l;AE	X,l,X;A$7598257762395450476,l;AB	y,l,l;A$26983,y;AB	g,y,g;AE	l,g,g;AE	g,X,X;AW	X,bn;A$19,F;R	bo;bn:A$-1,F;bo:W$8,N,X;D	X,X;C	F,(K)(X);J$125,H,g;D	g,g;d(K)(g),g;T	g,bq
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	N,68a;A	U,96a;C	j,76a;A	V,88a;C	f,72a;A	X,80a;A	P,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn25551(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,bs;T	E,bp;C	68a,N;A	E,H;A	K,E;R	br;bp:A	32(K),H;A	K,E
C	l1+12(FP),I
C	68a,N;A	96a,U;C	76a,j;A	88a,V;C	72a,f;A	80a,X;A	H,K
C	l0+8(FP),H
bq:A(K)(X),F;J$8,I,G;D	G,G;A	F,(K)(G);A(K)(V),F;D	I,I;A	F,(K)(I);J$92,H,I;D	I,I;C	f,(K)(I);J$88,H,H;D	H,H;C	j,(K)(H);A	c,(K)(U);A	c,H;br:C	N,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
bs:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn25652(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),I;C	80(E),F;C	F,100a;W$80,F,G;C	G,80(E);D	N,G;W$68,F,H;C	H,116a;C(I)(G),I;C	I,96a;A E,8a;C H,16a;O ·gcasmFwdFn25628(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;M	E,a0;A	I,F;A$-1,H;R	a6;a0:
C	l3+20(FP),G
Q$0,G;AT	a3;A	32(I),N
C	l4+24(FP),E
R	a2;a1:A	32(G),N;W$1,K,K;C	108a,P;J$8,P,E;A	G,I;A	K,G;a2:C	E,108a;C	G,104a;D	E,G;C(N)(G),G;J$4,E,K;D	K,K;C(N)(K),F;A	I,E;C	116a,H;A	G,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn25624(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a7;T	E,a5;C	104a,K;Q$1,K;k	a1;A	G,I;a3:C	100a,F;W$64,F,F;C	F,112a;A	I,E;C	116a,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn25625(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;M	E,a4;A$-1,H;R	a6;a4:A	F,E
C	l0+8(FP),H
C	96a,I;C	112a,F;A$64,G
C	l1+12(FP),K
C	l2+16(FP),N
A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn25621(SB);C 40a,E
A	m+0(FP),P
C	40(P),U;M	U,a7;Q$0,E;CSETM	NE,H;A	P,F;R	a6;a5:A	G,F;A$-1,H;a6:C	100a,I;C	I,80(F);A	H,E
C E,r0+32(FP)
Y(Z)
a7:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn25655(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),I;C	80(E),F;C	F,100a;W$48,F,G;C	G,80(E);D	N,G;W$36,F,H;C	H,116a;C(I)(G),I;C	I,96a;A E,8a;C H,16a;O ·gcasmFwdFn25626(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;M	E,a0;A	I,F;A$-1,H;R	a6;a0:
C	l3+20(FP),G
Q$0,G;AT	a3;A	32(I),N
C	l4+24(FP),E
R	a2;a1:A	32(G),N;W$1,K,K;C	108a,P;J$8,P,E;A	G,I;A	K,G;a2:C	E,108a;C	G,104a;D	E,G;C(N)(G),G;J$4,E,K;D	K,K;C(N)(K),F;A	I,E;C	116a,H;A	G,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn25624(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a7;T	E,a5;C	104a,K;Q$1,K;k	a1;A	G,I;a3:C	100a,F;W$32,F,F;C	F,112a;A	I,E;C	116a,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn25625(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;M	E,a4;A$-1,H;R	a6;a4:A	F,E
C	l0+8(FP),H
C	96a,I;C	112a,F;A$32,G
C	l1+12(FP),K
C	l2+16(FP),N
A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn25621(SB);C 40a,E
A	m+0(FP),P
C	40(P),U;M	U,a7;Q$0,E;CSETM	NE,H;A	P,F;R	a6;a5:A	G,F;A$-1,H;a6:C	100a,I;C	I,80(F);A	H,E
C E,r0+32(FP)
Y(Z)
a7:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn25657(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),I;C	80(E),F;C	F,100a;W$48,F,G;C	G,80(E);D	N,G;W$36,F,H;C	H,116a;C(I)(G),I;C	I,96a;A E,8a;C H,16a;O ·gcasmFwdFn25623(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;M	E,a0;A	I,F;A$-1,H;R	a6;a0:
C	l3+20(FP),G
Q$0,G;AT	a3;A	32(I),N
C	l4+24(FP),E
R	a2;a1:A	32(G),N;W$1,K,K;C	108a,P;J$8,P,E;A	G,I;A	K,G;a2:C	E,108a;C	G,104a;D	E,G;C(N)(G),G;J$4,E,K;D	K,K;C(N)(K),F;A	I,E;C	116a,H;A	G,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn25624(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a7;T	E,a5;C	104a,K;Q$1,K;k	a1;A	G,I;a3:C	100a,F;W$32,F,F;C	F,112a;A	I,E;C	116a,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn25625(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;M	E,a4;A$-1,H;R	a6;a4:A	F,E
C	l0+8(FP),H
C	96a,I;C	112a,F;A$20,G
C	l1+12(FP),K
C	l2+16(FP),N
A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn25621(SB);C 40a,E
A	m+0(FP),P
C	40(P),U;M	U,a7;Q$0,E;CSETM	NE,H;A	P,F;R	a6;a5:A	G,F;A$-1,H;a6:C	100a,I;C	I,80(F);A	H,E
C E,r0+32(FP)
Y(Z)
a7:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn25956(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;T	F,a4;J$4,H,K;D	K,K;C(G)(K),N;Q	N,F;k	a0;D	H,K;C(G)(K),G;R	a2;a0:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
A	K,88a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;T	E,a3;C	E,76a
A	m+0(FP),G
A	32(G),K;A	88a,N;C(K)(N),P;T	P,a1;A	K,96a
C	l0+8(FP),N
D	N,N;C(K)(N),I
C	l2+16(FP),K
Q	P,K;v	HI,P,K,F;A	E,H;A	G,E;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),G
A	96a,K;a1:
C	l0+8(FP),I
D	I,I;A	I,80a;C(K)(I),H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;A	88a,F
C	l2+16(FP),G
C	G,(I)(F);A	80a,F;C	76a,K;C	K,(I)(F)
C	l1+12(FP),I
A	G,F;A	K,G;a2:A	G,H;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);A	c,E
C E,r0+24(FP)
Y(Z)
a3:A$26,E
C E,r0+24(FP)
Y(Z)
a4:D	H,I;A	I,88a;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),I;A	88a,F;A	c,(I)(F);A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn25961(SB),$208-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;D	H,F;C(I)(F),F;T	F,a0;C	F,112a;J$8,F,G;D	G,G;C(I)(G),K;T	K,aw;A	G,192a;A	c,K;R	b5;a0:J$12,H,F;D	F,F;A	F,192a;J$4,H,G;C(I)(F),K;T	K,a1;C	G,92a;A$68,K;A	c,N;R	a7;a1:D	G,G;C(I)(G),K;T	K,a2;A	G,184a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
A	192a,F;A	184a,G;a2:A	c,(I)(F);A	c,(I)(G);A E,8a;C H,16a;O ·gcasmFwdFn25962(SB)
A	m+0(FP),E
C	40(E),I;M	I,a5;A	32(E),I
C	l0+8(FP),H
J$20,H,F;D	F,F;C(I)(F),G;T	G,a3;A	F,192a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
A	192a,F;a3:J$28,H,G;D	G,G;A	c,(I)(G);A	c,(I)(F);J$276,H,F;D	F,F;C(I)(F),G;T	G,a4;A	F,192a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
A	192a,F;a4:J$284,H,G;D	G,G;A	c,(I)(G);A	c,(I)(F);A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
Y(Z)
a5:
Y(Z)
a6:J$72,K,K;a7:C	N,152a;C	K,72a;D	G,P;C(I)(P),P;J	K,P,P;W$4,P,U;D	U,U;C(I)(U),U;T	U,a9;C	P,148a;C	U,104a;A	U,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	104a,F;J$24,F,G;D	G,G;J$16,F,H;C(I)(G),K;T	K,a8;C	H,144a;A	G,184a;A	c,K;R	ar;a8:A E,8a;C H,16a;O ·gcasmFwdFn26031(SB);C	104a,I;J$32,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn26031(SB);C	104a,I;J$48,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn26031(SB);C	104a,I;J$64,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn26031(SB);C	104a,I;J$80,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
C	104a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
A	192a,F;C	92a,G;C	72a,K;C	152a,N;C	148a,P;a9:D	P,P;C(I)(P),P;T	P,aa;C	P,108a;J$8,P,U;D	U,U;C(I)(U),j;T	j,ab;A	U,184a;A	c,j;R	ak;aa:J$1,N,N;C(I)(F),P;Q	N,P;AP	a6;R	a1;ab:A	P,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	108a,F;J$24,F,G;D	G,G;J$16,F,H;C(I)(G),K;T	K,ac;C	H,124a;A	G,184a;A$24,N;A	c,P;R	ah;ac:A E,8a;C H,16a;O ·gcasmFwdFn26031(SB);C	108a,I;J$32,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25955(SB);C	108a,I;J$64,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	108a,F;J$56,F,G;D	G,G;C(I)(G),K;T	K,ad;A	G,184a;A$8,H;A	c,K;R	af;ad:J$48,F,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
C	108a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
A	192a,F;C	92a,G;C	72a,K;C	152a,N;R	aa;ae:C	48a,N;J$24,N,H;A	F,K;C	108a,F;af:C	K,116a;C	H,48a;J$48,F,F;D	F,F;C(I)(F),I;J	H,I,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	116a,F;J$1,F,F;A	184a,G;C(I)(G),K;Q	F,K;AP	ae;C	108a,F;R	ad;ag:J$72,N,N;ah:D	H,U;C(I)(U),U;J	N,U,U;W$20,U,j;D	j,j;C(I)(j),j;T	j,ai;C	P,120a;C	N,52a;A	U,H;A E,8a;C H,16a;O ·gcasmFwdFn25955(SB)
A	m+0(FP),E
A	32(E),I;A	184a,F;C(I)(F),K;C	124a,H;C	108a,F;A	184a,G;C	52a,N;C	120a,P;ai:J$1,P,P;Q	P,K;AP	ag;R	ac;aj:
C	l0+8(FP),H
C	92a,G;C	72a,K;C	152a,N;C	108a,P;A	184a,U;A	F,j;A	192a,F;ak:C	j,60a;D	P,V;C(I)(V),V;J	j<<2,V,V;D	V,V;C(I)(V),V;C	V,96a;J$100,V,f;D	f,f;J$92,V,X;C(I)(f),g;T	g,al;C	X,132a;A	f,176a;A$24,l;A	c,y;R	ao;al:A	X,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB);C	96a,I;J$108,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	96a,H;J$132,H,F;D	F,F;C(I)(F),I;T	I,am;J$124,H,H;A E,8a;C H,16a;O ·gcasmFwdFn25955(SB)
A	m+0(FP),E
C	96a,H;am:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	60a,F;J$1,F,F;A	184a,G;C(I)(G),K;Q	F,K;AP	aj;C	108a,P;R	ab;an:J$72,l,l;ao:D	X,AG;C(I)(AG),AG;J	l,AG,AG;W$20,AG,AN;D	AN,AN;C(I)(AN),AN;T	AN,ap;C	y,128a;C	l,56a;A	AG,H;A E,8a;C H,16a;O ·gcasmFwdFn25955(SB)
A	m+0(FP),E
A	32(E),I;A	176a,F;C(I)(F),g
C	l0+8(FP),H
A	192a,F;C	92a,G;C	72a,K;C	152a,N;C	108a,P;A	184a,U;C	60a,j;C	96a,V;A	176a,f;C	132a,X;C	56a,l;C	128a,y;ap:J$1,y,y;Q	y,g;AP	an;R	al;aq:C	144a,H;A	F,K;C	104a,F;ar:C	K,68a;D	H,N;C(I)(N),N;Ah$2,K,P;J	P<<2,P,P;J	N,P,N;J$12,N,P;D	P,P;J$4,N,N;C(I)(P),U;T	U,as;C	N,140a;A	P,176a;A$24,j;A	c,V;R	au;as:A	N,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	68a,F;J$1,F,F;A	184a,G;C(I)(G),K;Q	F,K;AP	aq;C	144a,H;R	a8;at:J$72,j,j;au:D	N,f;C(I)(f),f;J	j,f,f;W$20,f,X;D	X,X;C(I)(X),X;T	X,av;C	V,136a;C	j,64a;A	f,H;A E,8a;C H,16a;O ·gcasmFwdFn25955(SB)
A	m+0(FP),E
A	32(E),I;A	176a,F;C(I)(F),U;C	144a,H;C	104a,F;A	184a,G;C	68a,K;C	140a,N;A	176a,P;C	64a,j;C	136a,V;av:J$1,V,V;Q	V,U;AP	at;R	as;aw:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	112a,F;J$24,F,G;D	G,G;J$16,F,H;C(I)(G),K;T	K,ax;C	H,164a;A	G,192a;A$24,N;A	c,P;R	b2;ax:A E,8a;C H,16a;O ·gcasmFwdFn26031(SB);C	112a,I;J$32,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn25955(SB);C	112a,I;J$64,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	112a,F;J$56,F,G;D	G,G;C(I)(G),K;T	K,ay;A	G,192a;A$8,H;A	c,K;R	b0;ay:J$48,F,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
C	112a,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
R	a0;az:C	76a,N;J$24,N,H;A	F,K;C	112a,F;b0:C	K,156a;C	H,76a;J$48,F,F;D	F,F;C(I)(F),I;J	H,I,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	156a,F;J$1,F,F;A	192a,G;C(I)(G),K;Q	F,K;AP	az;C	112a,F;R	ay;b1:J$72,N,N;b2:D	H,U;C(I)(U),U;J	N,U,U;W$20,U,j;D	j,j;C(I)(j),j;T	j,b3;C	P,160a;C	N,80a;A	U,H;A E,8a;C H,16a;O ·gcasmFwdFn25955(SB)
A	m+0(FP),E
A	32(E),I;A	192a,F;C(I)(F),K;C	164a,H;C	112a,F;A	192a,G;C	80a,N;C	160a,P;b3:J$1,P,P;Q	P,K;AP	b1;R	ax;b4:
C	l0+8(FP),H
A	F,K;C	112a,F;b5:C	K,88a;D	F,N;C(I)(N),N;J	K<<2,N,N;D	N,N;C(I)(N),N;C	N,100a;J$100,N,P;D	P,P;J$92,N,U;C(I)(P),j;T	j,b6;C	U,172a;A	P,184a;A$24,V;A	c,f;R	b9;b6:A	U,H;A E,8a;C H,16a;O ·gcasmFwdFn26031(SB);C	100a,I;J$108,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn26031(SB)
A	m+0(FP),E
A	32(E),I;C	100a,H;J$132,H,F;D	F,F;C(I)(F),I;T	I,b7;J$124,H,H;A E,8a;C H,16a;O ·gcasmFwdFn25955(SB)
A	m+0(FP),E
C	100a,H;b7:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;C	88a,F;J$1,F,F;A	192a,G;C(I)(G),K;Q	F,K;AP	b4;C	112a,F;R	aw;b8:J$72,V,V;b9:D	U,X;C(I)(X),X;J	V,X,X;W$20,X,g;D	g,g;C(I)(g),g;T	g,ba;C	f,168a;C	V,84a;A	X,H;A E,8a;C H,16a;O ·gcasmFwdFn25955(SB)
A	m+0(FP),E
A	32(E),I;A	184a,F;C(I)(F),j
C	l0+8(FP),H
C	112a,F;A	192a,G;C	88a,K;C	100a,N;A	184a,P;C	172a,U;C	84a,V;C	168a,f;ba:J$1,f,f;Q	f,j;AP	b8;R	b6

TEXT ·Fn26025(SB),$144-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$4,H,K;D	K,K;C(G)(K),N;MVN	N,P;Q	P,I;Aa	a0;A$26,H;R	aa;a0:
C	I,l1+12(FP)
A	K,120a;J	I,N,P;D	H,U;C(G)(U),j;J$4,j,V;D	V,V;C(G)(V),f;Q	P,f;AA	a8;w$1048575,P,N;A$1048576,X;W	N,X,X;Q$0,N;v	NE,X,c,N;MVN	N,X;Q	P,X;AA	a1;A$26,H;R	aa;a1:J	P,N,H;Q	H,f;n	a6
A	E,m+0(FP)
A	U,112a;A	V,104a;M	H,a2;A	c,H;A	c,F;R	a5;a2:C	j,92a;C	H,88a;A E,8a;C H,16a;O ·gcasmFwdFn25953(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;M	E,a3;A	I,E
C	l1+12(FP),I
A	120a,K;A	112a,U;A	F,G;A$26,H;R	a7;a3:A	104a,G;C(F)(G),K;M	K,a4;C	92a,j;A	F,G;C	88a,H;A	E,F;A	I,E;R	a5;a4:C	E,84a;A	F,128a;C	92a,G;D	G,G;C(F)(G),G;C	88a,N;Q	N,K;v	LO,K,N,F;A	E,H;A	I,E;A	G,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),E
C	92a,j;A	128a,G;C	88a,H;C	84a,F;a5:C	H,80a;C	F,76a;D	j,I;A	I,96a;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),G;A	104a,I;C	80a,F;C	F,(G)(I);A	96a,I;C	76a,F;C	F,(G)(I)
C	l1+12(FP),I
A	120a,K;A	112a,U;a6:A	c,H;a7:M	H,aa;C(G)(U),j;C(G)(K),N;a8:T	I,a9;A	G,128a;D	j,K;C(G)(K),G;J	N,G,H;A	I,F;A	c,I;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
C	l1+12(FP),I
A	128a,G;A	120a,K;a9:C(G)(K),H;J	I,H,H;C	H,(G)(K);A	c,H;aa:A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn26051(SB),$144-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
A	32(E),P;C	80(E),U;W$16,U,j;C	j,80(E);J$88,F,j;D	j,j;d(P)(j),j;AI$0,j,ag
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	K,l4+24(FP)
T	K,a0;J$16,K,j;J$20,K,V;D	V,V;A	c,(P)(V);D	j,j;J$28,K,V;C	V,(P)(j);a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	U,104a;W$4,U,N;A$8689029,I;A	c,F;A$-1,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn26018(SB);C 40a,E;M	E,af
A	m+0(FP),E
A	32(E),G
C	l2+16(FP),K
J$92,K,N;D	N,N
C	l0+8(FP),P
J$4,P,U;D	U,U;A	U,128a;C(G)(U),j;C(G)(N),H;AF$5,j;Aa	a1;A$1048576,g;A$26,H;R	a5;a1:J$4,j,N;D	P,V;A	V,120a;C(G)(V),f;J$4,f,X;D	X,X;C(G)(X),X;Q	N,X;AA	a4;w$1048575,N,X;A$1048576,g;W	X,g,l;Q$0,X;v	NE,l,c,X;MVN	X,l;Q	N,l;AA	a2;A$26,H;R	a5;a2:C	H,100a;J	j,X,F;J$4,F,I;A	f,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn25954(SB);C 24a,E;T	E,a3
A	m+0(FP),K
A	32(K),G
C	l2+16(FP),K
C	l0+8(FP),P
A	128a,U;A$1048576,g;A	E,H
A	m+0(FP),E
R	a5;a3:
A	m+0(FP),E
C	100a,H;a4:A E,8a;C H,16a;O ·gcasmFwdFn2322(SB);C 24a,E
A	m+0(FP),I
A	32(I),G;A	120a,F;C(G)(F),F;D	F,F;C(G)(F),F;A	128a,K;C(G)(K),N;J	F,N,F;D	F,F;C	E,(G)(F);C(G)(K),F;J$4,F,F;C	F,(G)(K);A	I,E
C	l2+16(FP),K
C	l0+8(FP),P
A	128a,U;A$1048576,g;A	c,H;a5:M	H,ae;J$96,K,K;D	K,K;C(G)(U),N;C(G)(K),H;AF$5,N;Aa	a6;A$26,H;R	aa;a6:J$4,N,K;D	P,j;A	j,120a;C(G)(j),V;J$4,V,f;D	f,f;C(G)(f),f;Q	K,f;AA	a9;w$1048575,K,f;W	f,g,X;Q$0,f;v	NE,X,c,f;MVN	f,X;Q	K,X;AA	a7;A$26,H;R	aa;a7:C	H,96a;J	f,N,F;J$4,F,I;A	V,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn25954(SB);C 24a,E;T	E,a8
A	m+0(FP),K
A	32(K),G
C	l0+8(FP),P
A	128a,U;A	E,H;A	K,E;R	aa;a8:
A	m+0(FP),E
C	96a,H;a9:A E,8a;C H,16a;O ·gcasmFwdFn2322(SB);C 24a,E
A	m+0(FP),I
A	32(I),G;A	120a,F;C(G)(F),F;D	F,F;C(G)(F),F;A	128a,K;C(G)(K),N;J	F,N,F;D	F,F;C	E,(G)(F);C(G)(K),F;J$4,F,F;C	F,(G)(K);A	I,E
C	l0+8(FP),P
A	K,U;A	c,H;aa:M	H,ad;C	104a,K;W$4,K,N;D	N,N;C(G)(N),N;C(G)(U),U;W	N,U,H;Q$8,H;AA	ab;A$29,H;R	ac;ab:C	N,116a;A E,8a;C H,16a;O ·gcasmFwdFn2322(SB);C 24a,E
A	m+0(FP),I
A	32(I),G
C	l0+8(FP),F
D	F,F;C(G)(F),F;D	F,F;C(G)(F),F;C	116a,K;J	K,F,F;D	F,F;C	E,(G)(F);A	I,E;C	104a,K;A	c,H;ac:
C	l4+24(FP),I
T	I,ai;M	H,ai;J$20,I,N;D	N,N;J$8,I,P;D	P,P;C(G)(N),F;C	F,88a;C(G)(P),N;T	N,ak;D	I,P;C(G)(P),P;R	at;ad:C	104a,U;R	ah;ae:C	104a,U;R	ah;af:C	104a,U;A	E,H
A	m+0(FP),E
R	ah;ag:A	c,H;ah:C	U,80(E);A	H,E
C E,r0+32(FP)
Y(Z)
ai:T	H,aj;A	K,U;R	ah;aj:A	K,U;R	ag;ak:A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn26029(SB);C 24a,E;M	E,al
A	m+0(FP),G
A$26,E;R	ar;al:
A	m+0(FP),G
A	32(G),K
C	l4+24(FP),N
J$36,N,P;D	P,P;d(K)(P),U;Q$126,U;Aa	am;A$24,E;R	ar;am:J$8,E,j;D	j,j;C	88a,F;C	F,(K)(j);J$1,U,U;D	E,j;A	j,128a;r	U,(K)(j);r	U,(K)(P)
C	l1+12(FP),H
J$4,H,P;D	P,P;C(K)(P),P;J$4,E,U;D	U,U;C	P,(K)(U);J$28,N,N;D	N,N;C(K)(N),I;A	G,E;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn26017(SB);C 32a,E;T	E,an
A	m+0(FP),H
R	aq;an:
A	m+0(FP),E
A	32(E),I;A	128a,F;d(I)(F),I;ao:C	I,108a
C	l3+20(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn26029(SB);C 24a,E;M	E,ap
A	m+0(FP),G
A$26,E;R	ar;ap:
A	m+0(FP),H
A	32(H),I;J$4,E,F;D	F,F;C	c,(I)(F);D	E,F;C	108a,G;r	G,(I)(F);A	c,E;aq:A	H,G;ar:C	104a,K;A	E,H;A	G,E;R	ai;as:W$1,N,N;J$12,P,P;at:J$8,P,U;D	U,U;C(G)(U),U;Q	F,U;k	au;C	P,92a;C	N,112a
C	l1+12(FP),K
D	K,K;C(G)(K),K;D	K,K;C(G)(K),K;J$4,P,N;D	N,N;C(G)(N),N;J$28,I,P;D	P,P;C(G)(P),I;J	K,N,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),K;T	E,av;A	G,E
C	l4+24(FP),I
C	88a,F;C	112a,N;C	92a,P;A	K,G;C	104a,K;au:Q$1,N;k	as;R	ak;av:C	92a,I;D	I,I;d(K)(I),I;T	I,aw;A	G,E;R	ao;aw:A$29,E;R	ar

TEXT ·Fn26073(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C	I,N;AB	N->31,I,I;C	H,P;AB	P->31,H,H;W	N->31,I,I;W	P->31,H,H;Q$2,K;n	a0;Q$3,K;k	a3;J	F,F,K;Q	K,H;AT	a0;J	G,G,K;Q	K,I;AZ	a2;a0:Q$1,H;n	a1;J	G<<1,G,N;Q	N,I;A$1,N;A$2,P;v	EQ,N,P,P;Q	I,G;v	EQ,N,P,G;Q$1,I;v	EQ,N,G,K;R	a3;a1:A	c,E
C E,r0+32(FP)
Y(Z)
a2:A$3,E
C E,r0+32(FP)
Y(Z)
a3:Q$1,K;k	a4;J	F<<1,F,I;Q	H,F;AC	NE,F;Q	I,H;AC	NE,I;w	I,F,I;Q$1,H;AC	NE,H;w	I,H,K;a4:A	K,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn26525(SB),$16-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),E;J	G<<1,N,N;W$2,N,N;D	N,N;AD(E)(N),N;A	c,P;R	a1;a0:J	I<<1,H,H;J$1,P,P;a1:Q	P,G;n	a4;J	P,G,U;A$24792236,j;J	U,j,U;D	U,U;d(E)(U),U;A	c,j;R	a3;a2:J	K,j,V;D	V,V;AD(E)(V),V;A	c,f;W	U,f,X;w$255,X,X;Ak	N,X,X;An	U,X,V,V;J$128,V,V;AQ$8,V,$24,V;J	H,j,X;D	X,X;AJ	V,(E)(X);J$2,j,j;a3:J	F,F,V;Q	V,j;k	a2;R	a0;a4:
Y(Z)

TEXT ·Fn26781(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
A	32(E),N;J$96,H,P;D	P,P;C(N)(P),P;Q$8,P;Ar	a7;J$92,H,P;D	P,P;C(N)(P),P;Q$8,P;Ar	a7;A	·_consts+1184(SB),P;J	G,P,P;D	P,P;C(N)(P),P;M	P,a7;J	F,K,P;J$16,P,P;D	P,P;A	·_consts+1192(SB),U;J	G,U,G;D	G,G;J$136,H,U;D	U,U;C(N)(U),U;D	U,j;C(N)(j),j;r(N)(P),P;C(N)(G),G;AF$1,j;k	a0;A	c,U;R	a3;a0:J$4,U,U;D	U,U;C(N)(U),U;AF$1,U;k	a1;A	c,U;R	a3;a1:Q$16384,j;n	a2;A$1,U;R	a3;a2:Q$16384,U;AC	NE,U;a3:M	U,a7
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	K,l4+24(FP)
A	N,80a;r	P,71a;C	G,72a;J$8,H,H;C	H,76a;A$24797592,I;A$36,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
C	l1+12(FP),G
J$4,G,K;D	K,K;A	80a,N;C(N)(K),K;T	K,a4
C	l4+24(FP),K
J$61,K,P;D	P,P;d(N)(P),P;T	P,a5;a4:D	G,G;C(N)(G),G;T	G,a7;r	71a,G;SBFIZ$2,G,$8,G;J	G<<3,G,G;C	72a,K;J	K,G,G;J$33,G,K;D	K,K;d(N)(K),K;M	K,a7;R	a6;a5:J$28,K,G;a6:
A	m+0(FP),E
C	76a,H;A	G,I;A$36,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
C	l0+8(FP),G
D	G,G;A$1,K;A	80a,N;C	K,(N)(G);a7:
Y(Z)

TEXT ·Fn26917(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$24,H,F;D	F,F;C(I)(F),I;M	I,a4
A	E,m+0(FP)
C	H,l0+8(FP)
A	F,72a;A$19576,H;A E,8a;C H,16a;O ·gcasmFwdFn26112(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;M	E,a0;A	c,E;R	a1;a0:C	E,68a;A	F,80a;A	E,H;A$19576,F;A	I,E;A	c,I;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB);A	80a,F;C	68a,E;a1:T	E,a3;J$364,E,H;D	H,H;C	c,(F)(H);J$204,E,H;D	H,H;A$1,I;C	I,(F)(H)
C	l0+8(FP),H
J$16,H,G;D	G,G;C(F)(G),G;J$4,E,K;D	K,K;C	G,(F)(K);A	72a,G;C	E,(F)(G);J$20,H,H;D	H,H;C(F)(H),G;T	G,a2;J$8,G,K;D	K,K;A(F)(K),K;J$200,E,N;D	N,N;A	K,(F)(N);D	G,G;A(F)(G),G;J$192,E,K;D	K,K;A	G,(F)(K);J$192,E,G;C	G,(F)(H);a2:J$404,E,H;D	H,H;C	I,(F)(H);A	·_consts+1200(SB),H;J	E,H,H;D	H,H;C	c,(F)(H);J$396,E,H;D	H,H;C	c,(F)(H);A	·_consts+1208(SB),H;J	E,H,H;D	H,H;C	c,(F)(H);J$388,E,H;D	H,H;A$-1,I;A	I,(F)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a3:A$2,E
C E,r0+16(FP)
Y(Z)
a4:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn26971(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$8,I,K;D	K,K;C(G)(K),K;T	K,a2;A	·_consts+1216(SB),N;J	H,N,N;D	N,N;C(G)(N),N;M	N,a0;A$1,E;R	a5;a0:J$16,N,N;D	N,N;C(G)(N),N;M	N,a1;A$1,E;R	a5;a1:D	I,P;C(G)(P),P;AL$31,P,a2;D	N,N;C(G)(N),N;A	·_consts+1224(SB),U;J	N,U,U;D	U,U;C(G)(U),U;Q	P,U;AT	a2;J$4,I,U;D	U,U;C(G)(U),U;AI$31,U,a3;a2:A$8,E
C E,r0+16(FP)
Y(Z)
a3:A	·_consts+1232(SB),j;J	N,j,j;D	j,j;C(G)(j),j;Q	U,j;AZ	a4;A$8,E;R	a5;a4:u	·_consts+1240(SB),(j,V);J	N,j,j;D	j,j;C(G)(j),j;J	N,V,N;D	N,N;C(G)(N),N;Ak	P,N,N;J	N<<2,j,N;J	U<<2,N,N;D	N,N;C(G)(N),I;A	K,H;A$160,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);A	c,E;a5:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn26992(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;J$216,H,I;D	I,I;C(E)(I),I;J$4,H,F;D	F,F;C(E)(F),F;J$4,I,G;D	G,G;C	F,(E)(G);J$532,H,F;D	F,F;C(E)(F),F;J$12,H,G;D	G,G;C(E)(G),G;J$8,H,K;D	K,K;C(E)(K),K;A	·_consts+1256(SB),N;J	I,N,N;D	N,N;A$-1,P;A	P,(E)(N);J$36,I,N;D	N,N;C	K,(E)(N);J$68,I,K;D	K,K;C	G,(E)(K);J$72,I,G;D	G,G;C	F,(E)(G);J$40,I,I;A$1,F;R	a1;a0:J$1,F,F;J$4,I,I;a1:Q$8,F;n	a5;W$1,F,G;w$255,G,G;Q$7,G;Aa	a2;A	c,G;R	a4;a2:J	F<<2,H,G;J$216,G,G;D	G,G;C(E)(G),G;AF$1,G;k	a3;A	c,G;R	a4;a3:J	G<<2,H,G;J$396,G,G;D	G,G;C(E)(G),G;a4:T	G,a0;J$4,G,K;D	K,K;C(E)(K),K;W$32,I,N;D	N,N;C	K,(E)(N);J$36,G,G;D	G,G;C(E)(G),G;D	I,K;C	G,(E)(K);R	a0;a5:
Y(Z)

TEXT ·Fn27008(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;A	G,80a;J$12,H,K;D	K,K;d(G)(K),K;W$1,F,N;Ak	N,K,K;C	K,N;AE	N->31,K,K;J$92,H,N;J$1,K,K;R	a1;a0:J$1336,N,N;W$1,K,K;a1:T	K,a3;C	N,76a;C	K,72a;W$68,N,P;D	P,P;C(G)(P),P;W$72,N,U;D	U,U;C(G)(U),U;Ah$2,I,j;J	U<<1,j,U;J	P,U,P;A$24791040,U;J	P,U,P;D	P,P;d(G)(P),P;A	·_consts+1264(SB),U;J	P,U,U;D	U,U;d(G)(U),F;T	F,a2;C	P,68a;W$4,N,K;D	K,K;C(G)(K),H;A	c,I;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
A	m+0(FP),E
C	l1+12(FP),I
A	80a,G;C	72a,K;C	76a,N;C	68a,P;a2:A	·_consts+1272(SB),U;J	P,U,P;D	P,P;d(G)(P),F;T	F,a0;D	N,K;C(G)(K),H;A	c,I;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
A	m+0(FP),E
C	l1+12(FP),I
A	80a,G;C	72a,K;C	76a,N;R	a0;a3:
Y(Z)

TEXT ·Fn27036(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;J$22,H,I;D	I,I;AJ(E)(I),F;J$8,H,G;D	G,G;J$12,H,K;D	K,K;J$16,H,N;D	N,N;C(E)(G),G;C(E)(K),P;C(E)(N),U;A$8,j;W	F,j,j;R	a1;a0:D	P,V;d(E)(V),V;C	j,f;w$31,f,f;Ah	f,V,V;C	V,V;C	U,f;AB	f,V,U;J$1,P,P;J$8,F,F;W$8,j,j;a1:AL$31,j,a2;Q	G,P;Aj	a0;a2:Q	G,P;Aj	a3;J$4,H,H;D	H,H;C(E)(H),G;AJ	F,j;W	j,G,G;J$16384,G,G;C	G,(E)(H);A$16384,F;a3:AJ	F,(E)(I);C	U,(E)(N);C	P,(E)(K)
Y(Z)

TEXT ·Fn27096(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;A	·_consts+1280(SB),N;J	H,N,N;D	N,N;C(K)(N),N;T	N,a0;W$4,N,I;D	I,I;C(K)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	l1+12(FP),I
a0:A	·_consts+1288(SB),N;J	H,N,N;D	N,N;C	c,(K)(N);A$21344,N;Ak	N,I,N;D	N,P;A$2147418077,U;s	U,P;Aa	a1;A	c,N;R	a3;a1:J$35,N,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;M	E,a2;A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	F,K;A	c,N;R	a3;a2:J$35,E,N;w$-32,N,N;W$4,N,P;D	P,P;C	E,(F)(P);A	I,E
C	l0+8(FP),H
C	l1+12(FP),I
A	F,K;a3:A	·_consts+1280(SB),P;J	H,P,P;D	P,P;C	N,(K)(P);M	N,a4;A	·_consts+1296(SB),N;J	H,N,N;D	N,N;C(K)(N),H;A$2,I;A$9143650,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn26098(SB)
A	m+0(FP),E
C	40(E),K;M	K,a5;A	32(E),K
C	l0+8(FP),H
C	l1+12(FP),I
a4:A	K,80a;A	·_consts+1288(SB),G;J	H,G,G;D	G,G;C	I,(K)(G);Q$0,I;v	GT,I,c,G;A$21308,I;R	a7;a5:
Y(Z)
a6:C	G,76a;C	I,72a;A	·_consts+1280(SB),G;J	H,G,G;D	G,G;C(K)(G),G;J	I,G,H;A	c,I;A$36,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB);A$21344,G;C	72a,K;J	K,G,I;C	76a,G;W$1,G,G
A	m+0(FP),E
C	l0+8(FP),H
A	80a,K;a7:M	G,a6;A	·_consts+1304(SB),E;J	H,E,E;D	E,E;C	c,(K)(E)
Y(Z)

TEXT ·Fn2710(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),K;A	·_consts+168(SB),N;W$3,H,P;C(K)(N),G;C	G,68a;Q$1,P;AZ	a1;Q$3,H;n	a0;Q$4,H;k	a4;A$9613694,H;A$12,I;A$1,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l1+12(FP),I
C	l2+16(FP),F
C	68a,G;R	a4;a0:A$9612778,H;A$10,I;A$1,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l1+12(FP),I
C	l2+16(FP),F
C	68a,G;R	a4;a1:Q$5,H;n	a3;Q$6,H;n	a2;Q$7,H;k	a4;A$9613661,H;A$10,I;A$1,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l1+12(FP),I
C	l2+16(FP),F
C	68a,G;R	a4;a2:A$9613131,H;A$9,I;A$1,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l1+12(FP),I
C	l2+16(FP),F
C	68a,G;R	a4;a3:A$9614059,H;A$11,I;A$1,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37951(SB);C 32a,E
A	m+0(FP),E
C	40(E),K;M	K,a5
C	l1+12(FP),I
C	l2+16(FP),F
C	68a,G;a4:A	G,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn38011(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a5;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn37926(SB);C 24a,E
A	m+0(FP),I
C	40(I),I;T	I,a6;a5:
Y(Z)
a6:
Y(Z)

TEXT ·Fn27185(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;A	·_consts+1312(SB),N;J	H,N,N;D	N,N;C(K)(N),N;T	N,a0;Q$0,G;v	GT,G,c,G;Q$0,F;v	GT,F,c,F;A	c,E;A$2147483647,P;R	a3;a0:A	c,E;a1:
C E,r0+24(FP)
Y(Z)
a2:J$1,E,E;A	j,F;a3:Q	G,E;n	a6;J	N,I,U;A	F,j;R	a5;a4:J$484,H,V;D	V,V;C(K)(V),V;An	E,U,V,V;D	V,V;d(K)(V),V;J$1,U,U;W$1,F,F;Q	V,P;v	LO,P,V,P;a5:M	F,a4;R	a2;a6:A	P,E;R	a1

TEXT ·Fn27248(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;T	H,a7
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	G,l3+20(FP)
A	32(E),K;D	F,F;A	F,88a;C(K)(F),N;T	N,a0;C	N,84a;A	N,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;T	E,a6
A	m+0(FP),E
A	32(E),K
C	l0+8(FP),H
C	l1+12(FP),I
A	88a,F
C	l3+20(FP),G
C	84a,N;a0:Q	N,I;n	a1;T	N,a1;W$4,N,I;D	I,I;C(K)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),I
A	88a,F
C	l3+20(FP),G
a1:T	I,a2;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;T	E,a5
A	m+0(FP),E
C	l0+8(FP),H
a2:A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,72a;J$1,E,I;C	I,80a
A	m+0(FP),E
A$8,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn26111(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;T	E,a4;C	72a,G;AF$1,G;n	a3;C	E,76a;A	F,96a;A	E,H;C	80a,F;A	I,E
C	l0+8(FP),I
A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	76a,E;A	96a,F;a3:A	88a,H;C	E,(F)(H);R	a6;a4:A	I,E
C	l3+20(FP),H
A$9449089,I;A$50,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);A$2,E
C E,r0+24(FP)
Y(Z)
a5:
A	m+0(FP),H
A	32(H),H;A	88a,I
C	l1+12(FP),F
C	F,(H)(I);a6:A	c,E
C E,r0+24(FP)
Y(Z)
a7:A	G,H;A$9454732,I;A$42,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);A$8,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn273(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$28,H,G;D	G,G;C(F)(G),G;M	G,a4;J$16,H,G;D	G,G;C(F)(G),G;W$32,G,K;D	K,K;C(F)(K),N;M	N,a0;J$16,G,I;D	I,I;C(F)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn195(SB)
A	m+0(FP),I
C	40(I),I;M	I,a5
Y(Z)
a0:
C	I,l1+12(FP)
A	K,88a;W$28,G,G;D	G,G;C(F)(G),F;A	I,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11547(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a5;A	32(E),H
C	l1+12(FP),I
D	I,I;C(H)(I),H;C	H,76a;A E,8a;O ·gcasmFwdFn368(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a5;C	76a,G;W$8,G,G;A	32(H),K;A	K,96a;D	G,G;A	G,80a;C	E,(K)(G);A	88a,G;C(K)(G),I;A$224,F;A	E,G;A	H,E;A	G,H;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);A	88a,G;A	96a,K;C(K)(G),N;J$60,N,P;D	P,P;C(K)(P),H;M	H,a1;A	80a,H;R	a2;a1:
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11471(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a5;A	32(I),K;A	80a,H;C(K)(H),I;J$60,I,I;D	I,I;C	E,(K)(I);A	88a,E;C(K)(E),N;a2:J$64,N,E;D	E,E;C(K)(E),E;T	E,a3;C(K)(H),H;J$64,H,H;D	H,H;C	E,(K)(H);a3:
Y(Z)
a4:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;T	H,a6;a5:
Y(Z)
a6:
Y(Z)

TEXT ·Fn27372(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;A	G,96a;C	80(E),G;C	G,76a;W$592,G,K;C	K,88a;C	K,80(E);W$588,G,G;C	G,92a;J$1076,H,I;A	G,H;A$588,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
C	l1+12(FP),G
D	G,G;A	96a,K;C(K)(G),E;C	E,84a;A$100,H;T H,gcasmdivs112;AF$1,H;n gcasmdivs112;Aw H,E,E;B gcasmdivd112;gcasmdivs112:S(E,H),8a;O Hp139(SB);C 16a,E;gcasmdivd112:C	84a,G;W$3200,G,K;AF$3300,K;AP	a0
C	l0+8(FP),K
J$2824,K,K;D	K,K;A	96a,N;C(N)(K),K;C	88a,G;D	G,P;C	E,(N)(P);A$51776,N;J	K,N,H;C	H,80a
A	m+0(FP),E
A$200,I;A$9104551,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37958(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a1;A	32(K),H
C	l0+8(FP),I
D	I,I;C	80a,F;C	F,(H)(I);A$8,E;R	a3;a0:C	76a,F;J	E,F,F;W$120,F,F;D	F,F;AJ	G,G;A	G,K;A$2748779070,N;Au	N,K,N;ASR$38,N,N;W	K->63,N,K;A$100,N;MSUBW	K,G,N,G;A	96a,K;r	G,(K)(F)
A	m+0(FP),E
C	l0+8(FP),H
C	92a,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn27249(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;T	G,a2;a1:A	c,E
C E,r0+16(FP)
Y(Z)
a2:A	F,K;a3:C	76a,H;C	H,80(K)
C E,r0+16(FP)
Y(Z)

TEXT ·Fn27377(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),I;A	I,80a;J$144,H,F;D	F,F;A(I)(F),F;A	F,72a;J$120,H,G;D	G,G;A(I)(G),I;Au	F,I,E;A$1000,H;CBZ H,gcasmdivs76;CMN$1,H;n gcasmdivs76;SDIV H,E,E;B gcasmdivd76;gcasmdivs76:STP(E,H),8a;O Hp354(SB);A 24a,E;gcasmdivd76:A	·_consts+1320(SB),I
C	l1+12(FP),F
J	F,I,I;D	I,I;A	80a,G;A	E,(G)(I)
C	l0+8(FP),I
J$136,I,K;D	K,K;J$128,I,I;D	I,I;A(G)(K),K;A	K,64a;A(G)(I),I;AW	I,a0;A	72a,E;A$8,H;CBZ H,gcasmdivs152;CMN$1,H;n gcasmdivs152;SDIV H,E,E;B gcasmdivd152;gcasmdivs152:STP(E,H),8a;O Hp354(SB);A 24a,E;gcasmdivd152:R	a1;a0:A	72a,F;Au	F,I,E;A$1000,H;CBZ H,gcasmdivs172;CMN$1,H;n gcasmdivs172;SDIV H,E,E;B gcasmdivd172;gcasmdivs172:STP(E,H),8a;O Hp354(SB);A 24a,E;gcasmdivd172:a1:A	·_consts+1328(SB),I
C	l1+12(FP),F
J	F,I,I;D	I,I;A	80a,G;A	E,(G)(I);A	64a,E;AW	E,a2;A	72a,E;A$8,H;CBZ H,gcasmdivs220;CMN$1,H;n gcasmdivs220;SDIV H,E,E;B gcasmdivd220;gcasmdivs220:STP(E,H),8a;O Hp354(SB);A 24a,E;gcasmdivd220:R	a3;a2:A	72a,I;Au	I,E,E;A$1000,H;CBZ H,gcasmdivs240;CMN$1,H;n gcasmdivs240;SDIV H,E,E;B gcasmdivd240;gcasmdivs240:STP(E,H),8a;O Hp354(SB);A 24a,E;gcasmdivd240:a3:A	·_consts+1336(SB),H
C	l1+12(FP),I
J	I,H,H;D	H,H;A	80a,F;A	E,(F)(H);A	·_consts+1344(SB),H;J	I,H,H;D	H,H;A(F)(H),G;s	G,E;v	GT,G,E,G;A	G,(F)(H);A	·_consts+1352(SB),H;J	I,H,H;D	H,H;A(F)(H),I;s	I,E;v	GT,I,E,E;A	E,(F)(H)
Y(Z)

TEXT ·Fn27419(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;D	I,I;C(F)(I),I;T	I,a0;J$2824,H,H;D	H,H;C(F)(H),H;A	·_consts+1360(SB),G;J	H,G,G;D	G,G;C(F)(G),G;D	I,K;C	G,(F)(K);J$2004,I,I;A$7524,K;J	K,H,K;A	c,E;R	a3;a0:A$8,E;a1:
C E,r0+16(FP)
Y(Z)
a2:W$2000,I,N;D	N,N;C	E,(F)(N);D	K,N;C(F)(N),N;W$1000,I,P;D	P,P;C	N,(F)(P);A$6516,N;W	N,K,N;D	N,N;C(F)(N),N;D	I,P;C	N,(F)(P);A	·_consts+1360(SB),N;J	H,N,N;D	N,N;C(F)(N),G;J$1,E,E;J$4,I,I;J$4,K,K;a3:Q	E,G;AZ	a2;A	c,E;R	a1

TEXT ·Fn27511(SB),$16-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),E;u	·_consts+1368(SB),(F,G);J	H,F,F;D	F,F;C(E)(F),K;J	I,G,G;D	G,G;C(E)(G),G;J	K,G,G;C	G,(E)(F);A	·_consts+1384(SB),F;J	H,F,F;D	F,F;C(E)(F),F;T	F,a0;A	·_consts+1392(SB),F;J	H,F,F;D	F,F;d(E)(F),F;AI$0,F,a0;u	·_consts+1400(SB),(F,G);J	H,F,F;D	F,F;C(E)(F),K;J	I,G,G;D	G,G;C(E)(G),G;Q	K,G;v	LT,K,G,G;C	G,(E)(F);a0:A	·_consts+1416(SB),F;J	H,F,H;D	H,H;C(E)(H),H;A	c,F;R	a2;a1:J	H,F,G;J$1388,G,G;D	G,G;C(E)(G),K;J	I,F,N;A$153168,P;J	N,P,N;D	N,N;C(E)(N),N;J	K,N,K;C	K,(E)(G);J$4,F,F;a2:Q$16,F;k	a1
Y(Z)

TEXT ·Fn27710(SB),$16-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),E;J	H,H,H;A	c,P;R	a1;a0:J	F,F,V;W	U<<1,V,V;J	H,V,V;J	j,V,H;J	U<<1,I,I;J$1,P,P;A	U,K;a1:Q	P,G;n	a4;A	K,U;A	c,j;R	a3;a2:D	N,V;d(E)(V),V;J	j,H,f;D	f,X;AD(E)(X),X;J$1,N,g;D	g,g;d(E)(g),g;J$2,f,f;D	f,f;AD(E)(f),f;Ak	V,X,V;An	f,V,g,V;J$64,V,V;AQ$7,V,$25,V;J	I,j,f;D	f,f;AJ	V,(E)(f);J$2,j,j;W$1,K,K;a3:M	K,a2;R	a0;a4:
Y(Z)

TEXT ·Fn27711(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C l6+32(FP),P
A	32(E),E;A	c,U;R	a1;a0:J	F,F,f;W	j<<1,f,f;J	H,f,f;J	V,f,H;J	j<<1,I,I;J$1,U,U;A	j,N;a1:Q	U,K;n	a4;A	N,j;A	c,V;R	a3;a2:D	P,f;d(E)(f),f;J	V,H,X;D	X,X;AD(E)(X),X;J$1,P,g;D	g,g;d(E)(g),g;J	G<<1,H,l;J	V,l,l;D	l,l;AD(E)(l),l;Ak	X,f,f;An	g,f,l,f;J$64,f,f;AQ$7,f,$25,f;J	I,V,X;D	X,X;AJ	f,(E)(X);J$2,V,V;W$1,N,N;a3:M	N,a2;R	a0;a4:
Y(Z)

TEXT ·Fn2793(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;C	80(E),N;C	N,76a;W$16,N,P;C	P,80(E);J$28,H,U;D	U,U;C(K)(U),K;Q$1,K;n	a0;A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,as;A	c,H;A	c,I;R	al;a0:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	P,84a;J$48,H,H;C	H,80a;W$4,N,I;A$1,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn2785(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,as;A	32(K),N;M	E,am;A	·_consts+176(SB),P;C(N)(P),P;M	P,ak
C	l0+8(FP),G
J$56,G,G;D	G,G;d(N)(G),G;Q$10,G;k	a1;C	80a,P;D	P,U;C(N)(U),U;J$16,U,j;D	j,j;d(N)(j),G;J$8,U,H;R	a2;a1:C	80a,P;A	P,H;a2:w$255,G,G;W$2,G,G;C	G,G;s$17,G;AP	ai;A$·Fn2793_jt260(SB),E;D G,AO;A(E)(AO<<3),AO;R(AO);q$0xD283999B;q$0xF2AFBFBB;q$0xF2CCAF7B;R a3;q$0xD28B0D3B;q$0xF2AFC0DB;q$0xF2DDAF7B;R a4;q$0xD289C1DB;q$0xF2AF20FB;q$0xF2C94F7B;R a5;q$0xD2922FBB;q$0xF2AF213B;q$0xF2CA4F7B;R a6;q$0xD282861B;q$0xF2AF203B;q$0xF2C74F7B;R a7;q$0xD2854A7B;q$0xF2AF209B;q$0xF2D7CF7B;R a8;q$0xD282165B;q$0xF2AF1F7B;q$0xF2C94F7B;R a9;q$0xD295D2BB;q$0xF2AF1E5B;q$0xF2C84F7B;R aa;q$0xD294239B;q$0xF2B10D3B;q$0xF2C76F7B;R af;q$0xD281B07B;q$0xF2B10F1B;q$0xF2C6EF7B;R ab;q$0xD29FC59B;q$0xF2B10E9B;q$0xF2D6EF7B;R ac;q$0xD28140BB;q$0xF2B10E5B;q$0xF2C8EF7B;R ad;q$0xD29C917B;q$0xF2B10D7B;q$0xF2C86F7B;R ae;q$0xD2915F3B;q$0xF2B10CDB;q$0xF2D6EF7B;R ag;q$0xD28E9ADB;q$0xF2B10C7B;q$0xF2C66F7B;R ah;a3:A$8905609,E;R	aj;a4:A$8879606,E;R	aj;a5:A$8482294,E;R	aj;a6:A$8524692,E;R	aj;a7:A$8850815,E;R	aj;a8:A$8423666,E;R	aj;a9:D	H,G;C(N)(G),G;J$16,G,G;D	G,G;C(N)(G),G;J$4,G,G;D	G,G;C(N)(G),G;J$20,G,G;A	G,E;R	aj;aa:A$8987399,E;R	aj;ab:A$8952984,E;R	aj;ac:A$8952703,E;R	aj;ad:A$9017202,E;R	aj;ae:A$9023364,E;R	aj;af:O Hp24(SB);R	at;ag:A$8787396,E;R	aj;ah:A$8524527,E;R	aj;ai:A$8793884,E;aj:C	84a,F;D	F,G;C	E,(N)(G);A	K,E;A$1,H;A$8752155,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11510(SB)
A	m+0(FP),E
C	40(E),G;M	G,as;A$1,H;C	80a,I;R	al;ak:A	K,E;A$1,H;C	80a,I;al:A	c,F;A	c,G;A	I,K;A	H,I;A$1,H;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),P;M	P,as;C	76a,E;A	N,K;R	ar;am:C	76a,E;W$4,E,H;D	H,H;C(N)(H),H;D	H,I;C(N)(I),I;Q$0,I;AZ	an;A	c,G;R	ao;an:J$12,H,F;D	F,F;C(N)(F),F;D	F,G;D(N)(G),G;Q$1,I;n	ao;J$4,F,P;D	P,P;D(N)(P),P;AE	P<<28,G,G;Q$2,I;n	ao;J$8,F,I;D	I,I;D(N)(I),I;AE	I<<56,G,I;A	I,G;ao:J$8,H,H;D	H,H;C(N)(H),H;Q$1,H;k	ap;A	c,H;W	G,H,H;AE$-9223372036854775808,H,H;R	aq;ap:w$9223372036854775807,G,H;aq:
C	l1+12(FP),I
J$8,I,F;D	F,F;A$4,G;C	G,(N)(F);D	I,I;A	H,(N)(I);ar:C	E,80(K)
Y(Z)
as:
Y(Z)
at:R	at

TEXT ·Fn2829(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;C	80(E),N;C	N,76a;W$16,N,P;C	P,80(E);J$28,H,U;D	U,U;C(K)(U),K;Q$1,K;n	a0;A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,aq;A	c,H;A	c,I;R	al;a0:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	P,84a;J$48,H,H;C	H,80a;W$4,N,I;A$1,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn2785(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,aq;A	32(K),N;M	E,am;A	·_consts+176(SB),P;C(N)(P),P;M	P,ak
C	l0+8(FP),G
J$56,G,G;D	G,G;d(N)(G),G;Q$10,G;k	a1;C	80a,P;D	P,U;C(N)(U),U;J$16,U,j;D	j,j;d(N)(j),G;J$8,U,H;R	a2;a1:C	80a,P;A	P,H;a2:w$255,G,G;W$2,G,G;C	G,G;s$17,G;AP	ai;A$·Fn2829_jt260(SB),E;D G,AO;A(E)(AO<<3),AO;R(AO);q$0xD28DB89B;q$0xF2B145BB;q$0xF2C35DBB;R a3;q$0xD284A83B;q$0xF2B1411B;q$0xF2C25DBB;R a4;q$0xD292D8DB;q$0xF2B09B5B;q$0xF2DBFDBB;R a5;q$0xD29676BB;q$0xF2B09BBB;q$0xF2CCFDBB;R a6;q$0xD292691B;q$0xF2B09A9B;q$0xF2DDFDBB;R a7;q$0xD2952D7B;q$0xF2B09AFB;q$0xF2CE7DBB;R a8;q$0xD289C35B;q$0xF2B099FB;q$0xF2CDFDBB;R a9;q$0xD292D3BB;q$0xF2B09E9B;q$0xF2CEFDBB;R aa;q$0xD290829B;q$0xF2B264FB;q$0xF2CE1DBB;R af;q$0xD29E0F7B;q$0xF2B266BB;q$0xF2CD9DBB;R ab;q$0xD29C249B;q$0xF2B2665B;q$0xF2DD9DBB;R ac;q$0xD29569BB;q$0xF2B2661B;q$0xF2DD9DBB;R ad;q$0xD28D547B;q$0xF2B2655B;q$0xF2DB1DBB;R ae;q$0xD28DBE3B;q$0xF2B2649B;q$0xF2DD9DBB;R ag;q$0xD28629DB;q$0xF2B2645B;q$0xF2DD1DBB;R ah;a3:A$8905609,E;R	aj;a4:A$8879606,E;R	aj;a5:A$8482294,E;R	aj;a6:A$8524692,E;R	aj;a7:A$8850815,E;R	aj;a8:A$8423666,E;R	aj;a9:D	H,G;C(N)(G),G;J$16,G,G;D	G,G;C(N)(G),G;J$4,G,G;D	G,G;C(N)(G),G;J$20,G,G;A	G,E;R	aj;aa:A$8987399,E;R	aj;ab:A$8952984,E;R	aj;ac:A$8952703,E;R	aj;ad:A$9017202,E;R	aj;ae:A$9023364,E;R	aj;af:O Hp24(SB);R	ar;ag:A$8787396,E;R	aj;ah:A$8524527,E;R	aj;ai:A$8793884,E;aj:C	84a,F;D	F,G;C	E,(N)(G);A	K,E;A$1,H;A$8752155,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11510(SB)
A	m+0(FP),E
C	40(E),G;M	G,aq;A$1,H;C	80a,I;R	al;ak:A	K,E;A$1,H;C	80a,I;al:A	c,F;A	c,G;A	I,K;A	H,I;A$1,H;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),P;M	P,aq;C	76a,E;A	N,K;R	ap;am:C	76a,E;W$4,E,H;D	H,H;C(N)(H),H;D	H,I;C(N)(I),I;M	I,an;A	c,H;R	ao;an:J$8,H,H;D	H,H;C(N)(H),H;Q$1,H;A$-1,H;A$1,I;v	EQ,H,I,H;ao:
C	l1+12(FP),I
J$8,I,F;D	F,F;A$4,G;C	G,(N)(F);D	I,I;C	H,H;A	H,(N)(I);ap:C	E,80(K)
Y(Z)
aq:
Y(Z)
ar:R	ar

TEXT ·Fn28573(SB),$48-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;J	H,H,H;Q$0,G;v	GT,G,c,N;Q$0,F;v	GT,F,c,P;A	c,E;A	c,U;A	c,j;R	a1;a0:J	I<<1,V,H;J$1,E,E;A	f,P;a1:Q	N,E;n	a4;A	H,V;A	P,f;R	a3;a2:D	H,X;AD(K)(X),X;Ak	X,X,g;D	X,X;D	g,g;J	U,X,U;J	j,g,j;J$2,H,H;W$1,P,P;a3:M	P,a2;R	a0;a4:Ak	F,G,H;C	H,H;AW	H,a5;A	H,16a;A	j,24a;A	U,32a;O Hp9(SB);A	16a,H;A	32a,U;A	24a,j;a5:CBZ	H,a6;Au	U,U,I;UDIV	H,I,H;W	H,j,E
A E,r0+24(FP)
Y(Z)
a6:O	Tdiv(SB);AU$0

TEXT ·Fn29091(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
A	32(E),K;u	·_consts+1440(SB),(N,P);J	H,N,N;D	N,N;C(K)(N),F;J	H,P,N;D	N,N;C(K)(N),G;A$1,I;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn29490(SB)
A	m+0(FP),E
A	32(E),K;A	·_consts+1456(SB),N
C	l0+8(FP),H
J	H,N,N;D	N,N;C(K)(N),I;u	·_consts+1440(SB),(N,P);J	H,N,N;D	N,N;C(K)(N),N;J	H,P,P;D	P,P;C(K)(P),K
C	l3+20(FP),P
C	l2+16(FP),U
Q	U,P;v	LT,U,P,G;C	G,100a
C	l4+24(FP),F
A	K,P;A	N,K;A	P,N;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn29492(SB);C 40a,E
A	m+0(FP),K
A	32(K),N;A	c,H;R	a1;a0:C	H,96a;u	·_consts+1440(SB),(P,U)
C	l0+8(FP),H
J	H,P,P;D	P,P;C(N)(P),F;J	H,U,P;D	P,P;C(N)(P),G;A	K,E;A$1,I;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn29490(SB)
A	m+0(FP),E
A	32(E),K;A	·_consts+1456(SB),N
C	l0+8(FP),H
J	H,N,N;D	N,N;C(K)(N),I;u	·_consts+1440(SB),(N,P);J	H,N,N;D	N,N;C(K)(N),N;J	H,P,P;D	P,P;C(K)(P),K
C	l4+24(FP),F
C	100a,G;A	K,P;A	N,K;A	P,N;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn29492(SB);C 40a,E
A	m+0(FP),K
A	32(K),N;C	96a,P;J$1,P,H;a1:
C	l1+12(FP),P
Q	E,P;AT	a2;Q$9,H;Aa	a0;a2:
C E,r0+32(FP)
Y(Z)

TEXT ·Fn29197(SB),$16-20
L
A m+0(FP),E
z l0+8(FP),F0
C l1+16(FP),H
A	32(E),E;J$24,H,I;D	I,I;J$16,H,F;D	F,F;J$8,H,G;D	G,G;D	H,H;AM	F0,F0,F1;AM	F1,F0,F2;z$(-0.5),F3;AM	F1,F3,F4;z$(0.5),F5;AM	F2,F5,F6;AR	F4,F6,F4;z$(-1.5),F6;AM	F2,F6,F6;AM	F0,F5,F5;AR	F1,F1,F7;AR	F7,F5,F5;AR	F5,F6,F5;z$(1.5),F6;AM	F2,F6,F6;z$(-2.5),F7;AM	F1,F7,F7;z$(1.0),F8;AR	F7,F8,F7;AR	F6,F7,F6;AM	F3,F2,F2;AM	F0,F3,F0;AR	F1,F0,F0;AR	F0,F2,F0;z	F4,(E)(I);z	F5,(E)(F);z	F6,(E)(G);z	F0,(E)(H)
Y(Z)

TEXT ·Fn29278(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),N;C	80(E),P;W$16,P,U;C	U,80(E);J$4,H,U;D	U,U;C(N)(U),U;D	I,j;AJ(N)(j),j;SBFIZ$3,j,$16,V;W$4,P,f;D	f,f;AJ	V,(N)(f);J$2,I,V;D	V,V;AJ(N)(V),V;SBFIZ$3,V,$16,f;W$2,P,X;D	X,X;AJ	f,(N)(X);J$12,H,f;D	f,f;C(N)(f),f;D	f,g;J$16,f,f;D	f,f;J$8,H,l;D	l,l;C(N)(l),l;D	l,y;J$16,l,l;D	l,l;J$12,U,U;D	U,U;C(N)(U),U;u	56(E),(AG,AN);C(N)(g),g;C(N)(f),I;C(N)(y),f;C(N)(l),G;s	AN,U;AA	a7;J	U<<4,AG,N;u(N),(N,t);A	Ty8(SB),U;s	U,N;k	a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,l2+16(FP)
C	P,84a;A	X,96a;A	j,N;A	V,P;A(t),U;An	N,f,G,N;J	P,N,N;J$8,F,K;A	g,H;A	N,F;O(U)
A	m+0(FP),N
C	40(N),P;M	P,a5;A	32(N),G
C	l2+16(FP),K
J$4,K,P;D	P,P;C	E,(G)(P);C	80(N),P;W$16,P,U;C	U,80(N)
C	l0+8(FP),U
J$108,U,j;D	j,j;d(G)(j),j;Q$4,j;k	a0;C	84a,V;A	c,H;R	a4;a0:C	84a,V;W$4,V,f;J$100,U,X;J$124,U,g;D	g,g;J$112,U,l;D	l,l;A	96a,y;AD(G)(y),y;D	X,X;C(G)(X),X;J$2,X,AG;D	AG,AG;AD(G)(AG),AG;W	AG,y,y;W$2,P,AG;D	AG,AG;D	f,f;D	X,X;W$4,P,AN;D	AN,AN;AJ	y,AY;AB	AY->15,y,Af;C(G)(g),g;C(G)(l),I;AJ	y,(G)(AG);AD(G)(f),f;AD(G)(X),X;W	X,f,f;AJ	f,X;AB	X->15,f,l;AJ	f,(G)(AN);W	AY->15,Af,f;W	X->15,l,X;T	j,a3;Q$1,j;k	a1;AJ	f,H;AJ	X,I;J	H,I,H;As$2,H,$30,H;R	a4;a1:Q$3,j;k	a2;AJ	f,I;AJ	X,F;J	I,F,I;As$3,I,$29,H;R	a4;a2:A	c,H;R	a4;a3:C	E,88a;C	g,92a;W$4,P,H;J$116,U,F;A	N,E;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn29264(SB);C 32a,E;C	92a,G;SMULL	G,E,G;J$8192,G,G
A	m+0(FP),K
A	32(K),N;At$14,G,H;C	88a,E;C	84a,V;A	N,G;A	K,N
C	l2+16(FP),K
a4:D	K,I;C	H,(G)(I);C	V,80(N);J	E,H,E
C E,r0+24(FP)
Y(Z)
a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:A	N,E;A	U,H;A	Ty1(SB),I;O	Tsig(SB);a7:A	AN,E;O	Tbnd(SB);AU$0

TEXT ·Fn29416(SB),$48-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A$510,P;W	G<<1,P,G;A	32(E),P;Q$254,G;AT	a0;A$3,E;R	a1;a0:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	K,l4+24(FP)
C	N,l5+28(FP)
A	P,32a;A	G,E;A$255,H;T H,gcasmdivs84;AF$1,H;n gcasmdivs84;Aw H,E,E;B gcasmdivd84;gcasmdivs84:S(E,H),8a;O Hp139(SB);C 16a,E;gcasmdivd84:J	E<<1,E,I
C	l0+8(FP),H
C	l2+16(FP),F
C	l4+24(FP),K
C	l5+28(FP),N
A	32a,P;A	I,E
C	l1+12(FP),I
a1:M	F,a2;D	H,F;d(P)(F),F;Q	F,I;AC	EQ,I;R	a4;a2:Q$1,I;k	a3;D	F,I;C(P)(I),I;R	a4;a3:J$4,F,F;D	F,F;C(P)(F),I;a4:J	K<<2,H,F;J$104,F,F;D	F,F;C(P)(F),F;T	F,a5;D	F,F;d(P)(F),F;Q$0,F;AC	EQ,F;Q$0,I;AC	NE,I;J	F,I,I;R	a6;a5:Q$0,I;A$2,F;A$1,G;v	NE,F,G,I;a6:J	N<<2,H,H;J$104,H,H;D	H,H;C(P)(H),H;T	H,a7;D	H,H;d(P)(H),H;Q$0,H;AC	EQ,H;R	a8;a7:A$1,H;a8:J	H,I,H;Q	H,E;AC	LE,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn29451(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;A	G,96a;C	80(E),K;C	K,72a;W$16,K,N;C	N,80(E);W$4,K,N;D	N,N;A	N,88a;C	c,(G)(N);A	c,F;R	a1;a0:C(G)(N),F;a1:D	I,P;C(G)(P),U;Q	U,F;AV	a9;Q$0,F;AT	a2;Ah$6,F,j;W	F<<3,j,j;J	j,H,j;W$8,j,V;D	V,V;C(G)(V),V;J$48,j,j;D	j,j;C(G)(j),j;Q	V,j;k	a2;Q$2,j;k	a3;a2:Ah$6,F,j;W	F<<3,j,j;J	j,H,j;J$4,j,V;D	V,V;C(G)(V),V;D	j,j;C(G)(j),j;Q	V,j;AZ	a3;J$1,F,F;C	F,(G)(N);R	a1;a3:Q$1,U;k	a4;C	c,(G)(P);R	a0;a4:W$4,K,U;D	U,U;C(G)(U),j;Ah$6,j,V;W	j<<3,V,V;J	H,V,V;M	j,a5;D	V,f;C(G)(f),f;J$56,V,V;D	V,V;C	f,(G)(V);J$1,j,V;R	a6;a5:J$4,V,f;D	f,f;C(G)(f),f;W$52,V,V;D	V,V;C	f,(G)(V);A	j,V;a6:A	P,80a;C	V,(G)(U);C(G)(P),V;W$1,V,V;C	V,(G)(P);C(G)(U),U;Q$0,j;AC	EQ,j;W	j,U,U;Ah$6,U,j;W	U<<3,j,j;J	H,j,j;R	a8;a7:C	U,68a;J$56,j,I;C	I,76a;A	j,H;A$56,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);A	80a,P;A	96a,G;C(G)(P),V;C	68a,K;J$1,K,U
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),I
C	72a,K;A	88a,N;C	76a,j;a8:Q	V,U;Ar	a7;R	a0;a9:C	K,80(E)
Y(Z)

TEXT ·Fn29654(SB),$176-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),AG;J$44,H,AN;D	AN,AN;J$28,H,AY;D	AY,AY;J$52,H,Af;D	Af,Af;C(AG)(Af),Af;J$20,F,AK;D	AK,AK;C(AG)(AK),AK;J$16,F,Ac;D	Ac,Ac;C(AG)(Ac),Ac;J$4048,H,AS;D	AS,AS;C(AG)(AS),AS;D	AS,AS;C(AG)(AS),AS;J$64,H,Aq;D	Aq,Aq;C(AG)(Aq),Aq;J$124,I,Ag;D	Ag,Ag;J$56,H,t;D	t,t;J$116,I,Z;D	Z,Z;J$48,H,G;D	G,G;J$108,I,K;D	K,K;J$84,I,P;J$20,AS,N;J$132,H,U;D	U,U;J$133,H,H;D	H,H;D	N,N;J$22,AS,AS;D	AS,AS;J$88,I,j;D	j,j;D	P,V;As$10,AK,$22,AK;An	Aq,Af,AK,Af;D	I,AK;C(AG)(AN),f;C(AG)(AY),AN;C	Aq,(AG)(Ag);A(AG)(t),AY;A	AY,(AG)(Z);A(AG)(G),AY;A	AY,(AG)(K);d(AG)(U),AY;d(AG)(H),t;d(AG)(N),H;d(AG)(AS),AS;J	Ac->10,Af,Af;Q$4,H;A$25577728,Ac;A	AN,G;A$25579136,AN;v	NE,Ac,AN,K;Q$5,t;v	GE,AN,K,t;J	H<<3,t,t;C	t,(AG)(j);Q$4,AS;v	NE,Ac,AN,Ac;Q$5,AY;v	GE,AN,Ac,AN;J	AS<<3,AN,AN;C	AN,(AG)(V);C(AG)(AK),AN;M	AN,a3;J$96,I,y;D	y,y;J$92,I,AN;D	AN,AN;J$144,I,AY;D	AY,AY;J$44,I,g;C(AG)(y),N;C(AG)(AN),K;C(AG)(AY),y;T	y,a1;J$12,F,y;D	y,y;J$8,F,AN;D	AN,AN;J$4,F,AY;D	AY,AY;C(AG)(AY),AY;J$140,I,AK;D	AK,AK;D	F,Ac;C(AG)(Ac),j;C(AG)(y),V;C(AG)(AN),U;C(AG)(AK),l;Q$1024,j;AC	EQ,y;Q$1024,AY;AC	EQ,AG;AH	AG,y;n	a0;As$6,U,$26,U;As$6,V,$26,V;A	Af,H;A	Aq,I;A	G,F;A	f,G;A$16,j;A	j,f;A	c,X;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;S(j,V),48a;S(f,X),56a;S(g,l),64a;O ·gcasmFwdFn26154(SB);R	a5;a0:A	Af,H;A	Aq,I;A	G,F;A	f,G;A	AY,f;A$1,X;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;S(j,V),48a;S(f,X),56a;S(g,l),64a;O ·gcasmFwdFn26154(SB);R	a5;a1:J$12,F,l;D	l,l;J$8,F,y;D	y,y;J$4,F,AN;D	AN,AN;C(AG)(AN),AN;D	F,AY;C(AG)(AY),j;C(AG)(l),V;C(AG)(y),U;Q$1024,j;AC	EQ,l;Q$1024,AN;AC	EQ,y;AH	y,l;k	a2;A	Af,H;A	Aq,I;A	G,F;A	f,G;A	AN,f;A$1,X;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;S(j,V),48a;S(f,X),56a;C g,64a;O ·gcasmFwdFn26153(SB);R	a5;a2:As$6,U,$26,U;As$6,V,$26,V;A	Af,H;A	Aq,I;A	G,F;A	f,G;A$16,j;A	j,f;A	c,X;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;S(j,V),48a;S(f,X),56a;C g,64a;O ·gcasmFwdFn26153(SB);R	a5;a3:Q$1,AN;k	a5;J$140,I,AN;D	AN,AN;J$112,I,AY;D	AY,AY;J$120,I,Af;D	Af,Af;J$104,I,AK;D	AK,AK;J$100,I,Ac;D	Ac,Ac;J$92,I,AS;D	AS,AS;J$96,I,Aq;D	Aq,Aq;J$128,I,t;D	t,t;J$132,I,H;D	H,H;J$144,I,F;D	F,F;J$8,I,K;C(AG)(AN),l;C(AG)(AY),AN;C(AG)(Z),AY;C(AG)(Af),Af;C(AG)(Ag),Ag;C(AG)(AK),P;C(AG)(Ac),U;C(AG)(AS),j;C(AG)(Aq),V;C(AG)(t),X;C(AG)(H),g;J$44,I,y;C(AG)(F),AG;T	AG,a4;J	AN,AN,I;J	G,G,N;A	K,H;A	AY,F;A	Af,G;A	Ag,K;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;S(j,V),48a;S(f,X),56a;S(g,l),64a;C y,72a;O ·gcasmFwdFn26223(SB);R	a5;a4:A	K,H;A	AN,I;A	AY,F;A	Ag,K;A	G,N;A	y,l;A	Af,G;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;S(j,V),48a;S(f,X),56a;S(g,l),64a;O ·gcasmFwdFn26224(SB);a5:
Y(Z)

TEXT ·Fn29718(SB),$16-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),E;D	N,N;A	c,(E)(N);D	K,K;C	c,(E)(K);Q$0,G;v	GT,G,c,G;Q$0,F;v	GT,F,c,F;A	c,P;A	c,U;A	c,j;R	a1;a0:J	I<<1,V,H;J$1,P,P;A	f,F;a1:Q	G,P;n	a4;A	H,V;A	F,f;R	a3;a2:D	H,X;AJ(E)(X),X;J	U,X,U;C	U,(E)(K);Ak	X,X,X;D	X,X;J	X,j,j;A	j,(E)(N);J$2,H,H;W$1,F,F;a3:M	F,a2;R	a0;a4:
Y(Z)

TEXT ·Fn29899(SB),$16-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),E;J$63,H,I;D	I,I;d(E)(I),I;J$95,H,F;D	F,F;d(E)(F),F;J$96,H,G;D	G,G;J	I,F,K;J	F<<1,K,K;J$2,K,K;AQ$2,K,$30,K;A$16843009,N;Ak	N,K,K;C	K,(E)(G);J$31,H,G;D	G,G;d(E)(G),G;J$64,H,K;D	K,K;J	I<<1,G,P;J	F,P,F;J$2,F,F;AQ$2,F,$30,F;Ak	N,F,F;C	F,(E)(K);W$1,H,F;D	F,F;d(E)(F),F;J$32,H,K;D	K,K;J	I,F,I;J	G<<1,I,I;J$2,I,I;AQ$2,I,$30,I;Ak	N,I,I;C	I,(E)(K);W$33,H,I;D	I,I;d(E)(I),I;D	H,H;J	G,I,I;J	F<<1,I,I;J$2,I,I;AQ$2,I,$30,I;Ak	N,I,I;C	I,(E)(H)
Y(Z)

TEXT ·Fn29950(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;Q$0,F;AT	a1;A	32(E),E;Q$1,F;n	a0;A	H,I;A	G,K;A	c,N;R	a4;a0:A	c,I;R	a2;a1:
Y(Z)
a2:J	I<<2,H,H;D	H,H;C(E)(H),H;J	I<<2,G,I;D	I,I;A$16777216,F;W	F,H,H;C	H,(E)(I);R	a1;a3:J$8,H,H;J$8,G,G;a4:D	H,P;C(E)(P),P;D	G,U;A$16777216,j;W	j,P,P;C	P,(E)(U);J$4,H,P;D	P,P;C(E)(P),P;J$4,G,U;D	U,U;W	j,P,P;C	P,(E)(U);J$2,N,N;w$2147483646,F,P;Q	N,P;k	a3;AI$0,F,a1;A	I,H;A	K,G;A	N,I;R	a2

TEXT ·Fn29999(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
Ay l1+12(FP),F0
r(E),AO;T	H,at;A	32(E),I;J$16,H,F;D	F,F;A	c,(I)(F);J$4,H,G;D	G,G;Ay	F0,(I)(G);J$32,H,K;D	K,K;A$60,N;A	N,(I)(K);J$8,H,N;D	N,N;A$4,P;A	P,(I)(N);J$108,H,P;D	P,P;A$429496729600,U;A	U,(I)(P);J$24,H,j;D	j,j;A$214748364804,V;A	V,(I)(j);J$64,H,V;D	V,V;A	c,(I)(V);J$72,H,f;D	f,f;A	c,(I)(f);J$40,H,X;D	X,X;A$1,g;A	g,(I)(X);J$56,H,g;D	g,g;A$4294967396,l;A	l,(I)(g);J$48,H,l;D	l,l;A$4294967297,y;A	y,(I)(l);D	H,y;C	c,(I)(y);J$96,H,AG;D	AG,AG;C	c,(I)(AG);J$88,H,AN;D	AN,AN;A	U,(I)(AN);J$80,H,U;D	U,U;A	c,(I)(U);J$104,H,AY;D	AY,AY;C	c,(I)(AY);Ay(I)(G),F0;FCMPS$(0.0),F0;BPL	a0;A	c,E;R	au;a0:Ay	·gcf32_42c80000(SB),F1;FCMPS	F0,F1;BPL	a1;A	c,E;R	au;a1:C(I)(F),F;AI$31,F,a2;A	c,E;R	au;a2:J$20,H,F;D	F,F;Ay(I)(F),F0;FCMPS$(0.0),F0;BPL	a3;A	c,E;R	au;a3:C(I)(N),F;Q$6,F;Aa	a4;A	c,E;R	au;a4:C(I)(j),F;W$5,F,F;AF$4,F;AA	a5;A	c,E;R	au;a5:J$28,H,F;D	F,F;C(I)(F),F;Q$100,F;Aa	a6;A	c,E;R	au;a6:C(I)(K),F;Q$100,F;Aa	a7;A	c,E;R	au;a7:J$36,H,F;D	F,F;C(I)(F),F;Q$7,F;Aa	a8;A	c,E;R	au;a8:C(I)(X),F;Q$1,F;Aa	a9;A	c,E;R	au;a9:J$44,H,F;D	F,F;C(I)(F),F;Q$1,F;Aa	aa;A	c,E;R	au;aa:J$60,H,F;D	F,F;C(I)(F),F;W$11,F,F;AF$10,F;AA	ab;A	c,E;R	au;ab:C(I)(P),F;AI$31,F,ac;A	c,E;R	au;ac:J$112,H,G;D	G,G;C(I)(G),G;Q$100,G;AT	ad;A	c,E;R	au;ad:Q	F,G;AV	ae;A	c,E;R	au;ae:C(I)(V),F;Q$1,F;Aa	af;A	c,E;R	au;af:J$68,H,F;D	F,F;C(I)(F),F;Q$7,F;Aa	ag;A	c,E;R	au;ag:C(I)(f),F;Q$3,F;Aa	ah;A	c,E;R	au;ah:J$76,H,F;D	F,F;C(I)(F),F;Q$100,F;Aa	ai;A	c,E;R	au;ai:C(I)(l),F;AI$31,F,aj;A	c,E;R	au;aj:J$52,H,F;D	F,F;C(I)(F),F;AI$31,F,ak;A	c,E;R	au;ak:C(I)(g),F;Q$100,F;Aa	al;A	c,E;R	au;al:C(I)(y),F;Q$1,F;Aa	am;A	c,E;R	au;am:J$92,H,F;D	F,F;C(I)(F),F;Q$100,F;Aa	an;A	c,E;R	au;an:J$12,H,F;D	F,F;C(I)(F),F;Q$3,F;Aa	ao;A	c,E;R	au;ao:C(I)(U),F;Q$1,F;Aa	ap;A	c,E;R	au;ap:J$84,H,H;D	H,H;C(I)(H),H;Q$1,H;Aa	aq;A	c,E;R	au;aq:C(I)(AN),H;Q$1,H;Aa	ar;A	c,E;R	au;ar:C(I)(AG),H;Q$1,H;Aa	as;A	c,E;R	au;as:A$1,E;R	au;at:A	c,E;au:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn30014(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;Q$0,F;AT	a1;A	32(E),G;Q$1,F;n	a0;A	c,E;A	c,K;R	a5;a0:A	c,E;A	c,F;R	a2;a1:A	c,E
C E,r0+24(FP)
Y(Z)
a2:J	E,H,H;D	H,H;d(G)(H),H;J	E,I,I;D	I,I;d(G)(I),I;W	I,H,H;An	H,F,H,H;a3:A	H,E
C E,r0+24(FP)
Y(Z)
a4:A	N,E;a5:J	E,H,N;J$1,N,P;D	P,P;d(G)(P),P;J	E,I,U;J$1,U,j;D	j,j;d(G)(j),j;W	j,P,P;D	N,N;d(G)(N),N;D	U,U;d(G)(U),U;W	U,N,N;An	N,K,N,K;An	P,K,P,K;J$2,E,N;w$2147483646,F,P;Q	N,P;k	a4;AL$0,F,a6;A	K,H;R	a3;a6:A	N,E;A	K,F;R	a2

TEXT ·Fn3007(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,108a;W$48,K,F;C	F,80(E);W$21,K,N;D	N,N;A	N,112a;r	c,(G)(N);J$28,H,N;D	N,N;C(G)(N),H;W$32,K,N;D	N,N;W$20,K,P;C	P,(G)(N);W$28,K,N;D	N,N;W$21,K,P;C	P,(G)(N);D	F,N;W$4,K,P;C	P,(G)(N);W$44,K,N;D	N,N;W$8,K,P;C	P,(G)(N);W$40,K,N;D	N,N;W$16,K,P;C	P,(G)(N);W$36,K,N;D	N,N;W$12,K,K;C	K,(G)(N);A$9136231,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a0;AF$1,E;n	a2;A	32(G),j;C	108a,V;W$4,V,f;D	f,f;C(j)(f),I;W$8,V,f;D	f,f;C(j)(f),F;W$16,V,f;D	f,f;C(j)(f),f;W$12,V,X;D	X,X;C(j)(X),K;W$20,V,V;D	V,V;C(j)(V),N;A	112a,V;d(j)(V),P;A	G,E
C	l1+12(FP),H
A	f,G;A	c,U;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;O ·gcasmFwdFn3008(SB)
A	m+0(FP),j
C	40(j),V;T	V,a1;a0:
Y(Z)
a1:A	j,G;a2:C	108a,E;C	E,80(G)
Y(Z)

TEXT ·Fn30070(SB),$16-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C l6+32(FP),P
r(E),AO;Q$0,G;AT	a0;Q$0,F;AT	a0;A	32(E),E;R	a2;a0:
Y(Z)
a1:J	I<<2,j,H;W$1,G,G;A	U,F;a2:A	F,U;A	H,j;R	a4;a3:W$1,F,F;J$4,H,H;a4:D	H,V;C(E)(V),V;As$8,V,$8,f;As$16,V,$8,X;r	K,g;Ak	g,f,f;AQ$5,f,$27,f;r	N,g;Ak	g,X,X;D	X,X;J	X>>5,f,f;W	f,V,V;w$255,V,V;J	V<<2,P,V;D	V,V;C(E)(V),f;J$1,f,f;C	f,(E)(V);Q$1,F;k	a3;Q$1,G;AZ	a1;R	a0

TEXT ·Fn30083(SB),$16-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;Q$0,F;AT	a1;A	32(E),E;Q$1,F;n	a0;A	H,I;A	G,K;A	c,N;R	a4;a0:A	c,I;R	a2;a1:
Y(Z)
a2:J	I<<2,H,H;D	H,H;C(E)(H),H;J	I<<2,G,I;D	I,I;A$16777216,F;J	F,H,H;C	H,(E)(I);R	a1;a3:J$8,H,H;J$8,G,G;a4:D	H,P;C(E)(P),P;D	G,U;A$16777216,j;J	j,P,P;C	P,(E)(U);J$4,H,P;D	P,P;C(E)(P),P;J$4,G,U;D	U,U;J	j,P,P;C	P,(E)(U);J$2,N,N;w$2147483646,F,P;Q	N,P;k	a3;AI$0,F,a1;A	I,H;A	K,G;A	N,I;R	a2

TEXT ·Fn3009(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,108a;W$48,K,F;C	F,80(E);W$21,K,N;D	N,N;A	N,112a;r	c,(G)(N);J$28,H,N;D	N,N;C(G)(N),H;W$32,K,N;D	N,N;W$20,K,P;C	P,(G)(N);W$28,K,N;D	N,N;W$21,K,P;C	P,(G)(N);D	F,N;W$4,K,P;C	P,(G)(N);W$44,K,N;D	N,N;W$8,K,P;C	P,(G)(N);W$40,K,N;D	N,N;W$16,K,P;C	P,(G)(N);W$36,K,N;D	N,N;W$12,K,K;C	K,(G)(N);A$9136231,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a0;AF$1,E;n	a2;A	32(G),j;C	108a,V;W$4,V,f;D	f,f;C(j)(f),I;W$8,V,f;D	f,f;C(j)(f),F;W$16,V,f;D	f,f;C(j)(f),f;W$12,V,X;D	X,X;C(j)(X),K;W$20,V,V;D	V,V;C(j)(V),N;A	112a,V;d(j)(V),P;A	G,E
C	l1+12(FP),H
A	f,G;A$1,U;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;O ·gcasmFwdFn3008(SB)
A	m+0(FP),j
C	40(j),V;T	V,a1;a0:
Y(Z)
a1:A	j,G;a2:C	108a,E;C	E,80(G)
Y(Z)

TEXT ·Fn30113(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$3236,H,K;D	K,K;C	I,(G)(K);D	H,N;C(G)(N),P;Q$0,I;AZ	a0;A$4432,U;R	a1;a0:C	I,U;w$31,U,U;A$4,j;Ah	U,j,U;C	U,U;A$4432,j;J	j,U,U;a1:T	U,a2
C	H,l0+8(FP)
C	I,l1+12(FP)
A	G,96a;A	K,88a;A	N,80a;C	P,76a;A	c,I;A	U,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
C	l0+8(FP),H
C	l1+12(FP),I
A	96a,G;A	88a,K;A	80a,N;C	76a,P;a2:C	P,(G)(N);C	I,(G)(K);J$3248,H,E;D	E,E;A$-1,I;AJ	I,(G)(E);J$3240,H,E;D	E,E;A$-1,I;A	I,(G)(E);J$3304,H,E;D	E,E;A$16843009,I;C	I,(G)(E);J$3308,H,E;D	E,E;A$1,I;r	I,(G)(E);J$3256,H,E;D	E,E;A	c,(G)(E);J$3264,H,E;D	E,E;A	c,(G)(E);J$3272,H,E;D	E,E;A	c,(G)(E);J$3280,H,E;D	E,E;A	c,(G)(E);J$3288,H,E;D	E,E;A	c,(G)(E);J$3296,H,E;D	E,E;A	c,(G)(E)
Y(Z)

TEXT ·Fn30117(SB),$128-24
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;D	H,N;A	N,112a;J$3236,H,P;D	P,P;C(K)(P),P;C(K)(N),K;Q$0,P;AZ	a0;A$280,P;R	a1;a0:w$31,P,P;A$1,U;Ah	P,U,P;C	P,P;J$280,P,P;a1:
A	E,m+0(FP)
A	K,H;A	P,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn30118(SB);A 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a2;A	E,80a
C	l0+8(FP),N
J$4,N,H;A	K,E;A$256,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn30118(SB);A 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a2;A	E,72a
C	l0+8(FP),N
J$1028,N,H;A	K,E;A$256,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn30118(SB);A 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a2;A	E,104a
C	l0+8(FP),N
J$2052,N,H;A	K,E;A$256,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn30118(SB);A 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a2;A	E,96a
C	l0+8(FP),N
J$3076,N,H;C	H,68a;A	K,E;A$40,I;A	c,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn30118(SB);A 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a2;A	32(K),F;A	·_consts+1464(SB),G;C(F)(G),G;u	56(K),(N,P);A	112a,U;C(F)(U),F;s	P,G;AA	a7;J	G<<4,N,G;u(G),(G,t);A	Ty2(SB),H;s	H,G;k	a6;A	E,88a;A(t),G;J$1024,F,H;A	K,E;A$24,I;O(G)
A	m+0(FP),F
C	40(F),G;M	G,a2;A	32(F),G;A	·_consts+1464(SB),K;C(G)(K),G;u	56(F),(K,N);s	N,G;AA	a5;J	G<<4,K,G;u(G),(G,t);A	Ty2(SB),H;s	H,G;k	a4;C	E,64a;A(t),G;A	F,E;C	68a,H;A$40,I;O(G)
A	m+0(FP),F
C	40(F),F;T	F,a3;a2:A	c,E
A E,r0+16(FP)
Y(Z)
a3:A	72a,H;A	80a,I;J	I,H,H;A	104a,I;J	I,H,H;A	96a,I;J	H,I,H;A	88a,I;J	H,I,H;C	64a,I;J	E,I,I;D	I,I;J	I<<23,H,E
A E,r0+16(FP)
Y(Z)
a4:A	G,E;A	Ty1(SB),I;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	G,E;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);AU$0

TEXT ·Fn3017(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$28,H,H;D	H,H;C(F)(H),H;T	H,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;M	H,a1
Y(Z)
a0:
C	I,l1+12(FP)
A E,8a;O ·gcasmFwdFn13254(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a1;A	32(H),F
C	l1+12(FP),G
J$8,G,K;D	K,K;A$775,N;C	N,(F)(K);D	G,K;C	E,(F)(K);A	·_consts+184(SB),K;C(F)(K),K;T	K,a2;A	·_consts+192(SB),N;C(F)(N),N;Ah$5,K,K;R	a4;a1:
Y(Z)
a2:
Y(Z)
a3:W$32,K,K;J$32,N,N;a4:J$8,N,P;D	P,P;d(F)(P),P;T	P,a6;D	N,P;C(F)(P),P;J$44,P,P;D	P,P;d(F)(P),P;AI$0,P,a6;C	N,52a;C	K,48a;J$24,N,P;D	P,P;C(F)(P),I;J$4,I,P;D	P,P;d(F)(P),P;AL$6,P,a5;D	I,P;C(F)(P),U;J$1,U,U;C	U,(F)(P);a5:A	H,E;A	G,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn11570(SB)
A	m+0(FP),E
C	40(E),F;M	F,a1;A	32(E),F;A	E,H
C	l1+12(FP),G
C	48a,K;C	52a,N;a6:Q$32,K;k	a3;R	a2

TEXT ·Fn30581(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C l6+32(FP),P
C	80(E),U;C	96(E),j;W	j,U,j;Q$65536,j;AV	a0;O Hp24(SB);R	a7;a0:A	32(E),j;W$16,U,V;C	V,80(E);J$432,H,V;D	V,V;C(j)(V),V;W$4,U,f;D	f,f;C	c,(j)(f);J$20,V,X;D	X,X;D	N,g;C(j)(g),l;W	l,P,l;J$24,V,V;D	V,V;C(j)(V),V;J$452,H,y;D	y,y;C(j)(y),y;J$4,y,y;D	y,y;C(j)(y),y;u	56(E),(AG,AN);C(j)(X),j;Q	l,V;v	HI,l,V,P;s	AN,y;AA	a6;J	y<<4,AG,V;u(V),(V,t);A	Ty11(SB),l;s	l,V;k	a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l4+24(FP)
C	U,60a;A	f,80a;A	X,72a;A	g,64a;A(t),V;W$4,U,N;A	j,K;O(V)
A	m+0(FP),E
C	40(E),U;M	U,a1;A	32(E),K
C	l0+8(FP),H
J$460,H,N;D	N,N;C(K)(N),N;J$4,N,N;D	N,N;C(K)(N),N;u	56(E),(P,U);A	72a,j;C(K)(j),I;A	64a,j;C(K)(j),V;A	80a,f;C(K)(f),G;s	U,N;AA	a4;J	N<<4,P,K;u(K),(K,t);A	Ty12(SB),N;s	N,K;k	a3;A(t),K
C	l4+24(FP),N
J	V<<2,N,F;O(K)
A	m+0(FP),K
C	40(K),N;T	N,a2;a1:
Y(Z)
a2:A	32(K),E;A	64a,H;C(E)(H),I;A	80a,F;C(E)(F),F;J	F,I,I;C	I,(E)(H);C	60a,E;C	E,80(K)
Y(Z)
a3:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a4:O	Tbnd(SB);a5:A	V,E;A	l,H;A	Ty1(SB),I;O	Tsig(SB);a6:A	AN,E;O	Tbnd(SB);a7:AU$0;R	a7

TEXT ·Fn30585(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C l6+32(FP),P
C	80(E),U;C	96(E),j;W	j,U,j;Q$65536,j;AV	a0;O Hp24(SB);R	a7;a0:A	32(E),j;W$16,U,V;C	V,80(E);J$432,H,V;D	V,V;C(j)(V),V;W$4,U,f;D	f,f;C	c,(j)(f);J$20,V,X;D	X,X;D	N,g;C(j)(g),l;W	l,P,l;J$24,V,V;D	V,V;C(j)(V),V;J$452,H,y;D	y,y;C(j)(y),y;J$8,y,y;D	y,y;C(j)(y),y;u	56(E),(AG,AN);C(j)(X),j;Q	l,V;v	HI,l,V,P;s	AN,y;AA	a6;J	y<<4,AG,V;u(V),(V,t);A	Ty11(SB),l;s	l,V;k	a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	K,l4+24(FP)
C	U,60a;A	f,80a;A	X,72a;A	g,64a;A(t),V;W$4,U,N;A	j,K;O(V)
A	m+0(FP),E
C	40(E),U;M	U,a1;A	32(E),K
C	l0+8(FP),H
J$460,H,N;D	N,N;C(K)(N),N;J$8,N,N;D	N,N;C(K)(N),N;u	56(E),(P,U);A	72a,j;C(K)(j),I;A	64a,j;C(K)(j),V;A	80a,f;C(K)(f),G;s	U,N;AA	a4;J	N<<4,P,K;u(K),(K,t);A	Ty12(SB),N;s	N,K;k	a3;A(t),K
C	l4+24(FP),N
J	V<<2,N,F;O(K)
A	m+0(FP),K
C	40(K),N;T	N,a2;a1:
Y(Z)
a2:A	32(K),E;A	64a,H;C(E)(H),I;A	80a,F;C(E)(F),F;J	F,I,I;C	I,(E)(H);C	60a,E;C	E,80(K)
Y(Z)
a3:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a4:O	Tbnd(SB);a5:A	V,E;A	l,H;A	Ty1(SB),I;O	Tsig(SB);a6:A	AN,E;O	Tbnd(SB);a7:AU$0;R	a7

TEXT ·Fn307(SB),$112-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),K;C	K,100a;W$16,K,G;A	32(E),N;C	G,80(E);Q$10,H;n	a6;Q$12,H;n	a5;W$14,H,P;Q$3,P;AP	a2;A	·_consts(SB),G;C(N)(G),G;Q$17,H;AP	a0;A	·_consts+8(SB),P;J	H<<2,P,P;D	P,P;C(N)(P),N;R	a1;a0:A$8984268,N;a1:A	G,H;A	N,I;A	c,F;A E,8a;S(H,I),16a;A F,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a8;R	a7;a2:A	·_consts(SB),P;C(N)(P),P;Q$17,H;AP	a3;A	·_consts+8(SB),U;J	H<<2,U,U;D	U,U;C(N)(U),U;R	a4;a3:A$8984268,U;a4:D	G,K;C	U,(N)(K);A	P,H;A	c,I;A$8625046,F;A E,8a;C H,16a;A I,24a;S(F,G),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),K
C	40(K),N;M	N,a8;A	K,G;R	a7;a5:A	·_consts+16(SB),K;C(N)(K),H;A	c,I;A$8698491,F;A	c,G;A E,8a;C H,16a;A I,24a;S(F,G),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),K
C	40(K),N;M	N,a8;A	K,G;R	a7;a6:A	·_consts(SB),G;C(N)(G),H;A$9517320,I;A	c,F;A E,8a;S(H,I),16a;A F,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a8;a7:C	100a,E;C	E,80(G)
Y(Z)
a8:
Y(Z)

TEXT ·Fn30840(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;C	96(E),K;W	K,G,K;A	32(E),N;Q$65536,K;AV	a0;O Hp24(SB);R	a9;a0:W$32,G,G;C	G,80(E);M	I,a1;A	c,H;R	a4;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;A$2147483647,G;Q	G,E;Aj	a2
C	l2+16(FP),H
D	H,H;AF$1,E;A$6,G;v	NE,G,c,G;C	G,(F)(H);A	I,F;A	c,E;R	a5;a2:
C	l0+8(FP),H
J$4,H,G;D	G,G;C(F)(G),F;u	56(I),(G,K);s	K,F;AA	a8;J	F<<4,G,F;u(F),(F,t);A	Ty2(SB),G;s	G,F;k	a7;J$1,E,F;C	F,72a;A(t),G;A	I,E;A	F,I;O(G)
A	m+0(FP),F
C	40(F),G;M	G,a6;A	32(F),G;M	E,a3
C	l2+16(FP),H
D	H,H;A$64,I;C	I,(G)(H);R	a5;a3:C	E,76a;A	G,80a;A	E,H
C	l1+12(FP),I
A	F,E;C	72a,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),E
C	l2+16(FP),F
A	80a,N;C	76a,H;a4:D	F,I;C	c,(N)(I);A	E,F;A	H,E;a5:C	80(F),H;J$32,H,H;C	H,80(F)
C E,r0+24(FP)
Y(Z)
a6:A	c,E
C E,r0+24(FP)
Y(Z)
a7:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn30966(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$60,H,F;D	F,F;A$2333,G;A	G,(I)(F);J$52,H,F;D	F,F;A$1181116008067,G;A	G,(I)(F);J$44,H,F;D	F,F;A$1181116007400,G;A	G,(I)(F);J$36,H,F;D	F,F;A$1717986918900,G;A	G,(I)(F);J$32,H,F;D	F,F;A$1,G;r	G,(I)(F);J$28,H,F;D	F,F;A$1,G;C	G,(I)(F);J$8,H,F;D	F,F;C(I)(F),F;C	80(E),G;W$8,G,K;W$4,G,G;AB	K,G,G;J$68,H,H;D	H,H;AB	G,F,F;AQ$10,F,$22,G;D	F,K;AB	K>>20,G,G;AB	F,G,K;C	K,(I)(H);AI$31,F,a0;A	c,E;W	K,E,F;R	a2;a0:Q	F,G;n	a1;A	c,E;R	a3;a1:A	c,E;A$123456789,F;a2:C	F,(I)(H);a3:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn30975(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	aj;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	F,72a;A	32(E),G;W$16,F,K;C	K,80(E);D	H,K;A	K,96a;C(G)(K),N;J$552,N,P;D	P,P;J$96,N,N;D	N,N;C(G)(N),N;J$4,N,N;D	N,N;C(G)(P),P;C(G)(N),N;M	N,a1;A	c,I;R	a6;a1:J$16,N,U;D	U,U;C(G)(U),U;M	U,a2;A	c,I;R	a6;a2:C	P,84a;C	N,92a;C	U,80a;J$20,N,j;R	a4;a3:A	F,E;A	K,j;a4:C	j,88a;D	j,F;C(G)(F),F;C	F,76a;D	F,F;C(G)(F),F;J$8,F,F;D	F,F;C(G)(F),H;A$8657792,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,a5;C	88a,K;J$4,K,K;C	92a,N;C	80a,P;J	P<<2,N,U;J$20,U,U;Q	K,U;AP	a3;A	F,E
C	l0+8(FP),H
C	72a,F;A	96a,K;C	84a,P;A	c,I;R	a6;a5:A	F,E
C	l0+8(FP),H
C	72a,F;A	96a,K;C	84a,P;C	76a,I;a6:M	I,a7;A	c,H;R	ae;a7:M	P,a8;A	c,H;R	ae;a8:D	P,N;C(G)(N),G;M	G,a9;A	c,H;R	ae;a9:u	56(E),(N,P);s	P,G;AA	ai;J	G<<4,N,G;u(G),(G,t);A	Ty3(SB),N;s	N,G;k	ah;A(t),F;A	I,H;O(F)
A	m+0(FP),I
C	40(I),F;M	F,ab;M	E,aa;A	I,E;C	72a,F;A	c,H;R	ae;aa:A	32(I),G;A	96a,K;C(G)(K),K;J$100,K,N;D	N,N;D	E,P;C(G)(P),P;u	56(I),(U,j);C(G)(N),H;s	j,P;AA	ag;J	P<<4,U,G;u(G),(E,t);A	Ty0(SB),G;s	G,E;k	af;A(t),G;J$168,K,K;C	72a,N;W$4,N,F;A	I,E;A	K,I;O(G)
A	m+0(FP),G
C	40(G),K;T	K,ac;ab:A	c,E
C E,r0+16(FP)
Y(Z)
ac:T	E,ad;C	72a,F;A	E,H;A	G,E;R	ae;ad:A	32(G),H
C	l0+8(FP),I
J$40,I,I;D	I,I;C(H)(I),I;C	72a,F;W$4,F,K;D	K,K;C(H)(K),K;D	I,I;C	K,(H)(I);A	E,H;A	G,E;ae:C	F,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
af:A	G,H;A	Ty1(SB),I;O	Tsig(SB);ag:O	Tbnd(SB);ah:A	G,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);ai:O	Tbnd(SB);aj:R	aj

TEXT ·Fn30984(SB),$160-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),N;C	96(E),P;W	P,N,P;Q$65536,P;AV	a0;O Hp24(SB);R	bc;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
A	32(E),P;W$32,N,N;C	N,80(E);D	H,N;A	N,136a;C(P)(N),U;J$552,U,j;D	j,j;J$96,U,U;D	U,U;C(P)(U),U;J$4,U,U;D	U,U;C(P)(j),j;C(P)(U),U;M	U,a1;A	c,F;R	a6;a1:J$16,U,V;D	V,V;C(P)(V),V;M	V,a2;A	c,F;R	a6;a2:C	j,120a;C	U,128a;C	V,116a;J$20,U,F;R	a4;a3:A	F,E;A	G,P;A	N,F;a4:C	F,124a;D	F,F;C(P)(F),F;C	F,112a;D	F,F;C(P)(F),F;J$8,F,F;D	F,F;C(P)(F),H;A$8657792,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,a5;C	124a,N;J$4,N,N;C	128a,P;C	116a,U;J	U<<2,P,j;J$20,j,j;Q	N,j;AP	a3;A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
A	136a,N;C	120a,j;A	G,P;A	c,F;R	a6;a5:A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
A	136a,N;C	120a,j;A	G,P;C	112a,F;a6:M	F,a7;A	c,F;R	aa;a7:M	j,a8;A	c,F;R	aa;a8:D	j,U;C(P)(U),U;M	U,a9;A	c,F;R	aa;a9:u	56(E),(G,K);A	U,P;s	K,P;AA	bb;J	P<<4,G,G;u(G),(G,t);A	Ty3(SB),K;s	K,G;k	ba;A(t),I;A	F,H;O(I)
A	m+0(FP),I
C	40(I),F;M	F,b5;A	32(I),P
C	l0+8(FP),H
C	l1+12(FP),I
A	136a,N;A	E,F
A	m+0(FP),E
aa:C(P)(N),N;J$88,N,U;D	U,U;J$8,N,j;D	j,j;d(P)(j),j;C(P)(U),U;AI$0,j,b2;D	I,j;C(P)(j),j;Q$1,j;AZ	ac;M	j,ab;J$68,N,V;D	V,V;AD(P)(V),V;A	V,G;R	ah;ab:k	ag;J$70,N,V;D	V,V;AJ(P)(V),V;J$72,N,f;D	f,f;AJ(P)(f),f;W	f,V,V;A	V,G;R	ae;ac:Q$2,j;k	ad;J$60,N,f;D	f,f;C(P)(f),f;J$52,N,X;D	X,X;C(P)(X),X;J$64,N,g;D	g,g;C(P)(g),g;J$56,N,l;D	l,l;C(P)(l),l;W	X,f,V;W	l,g,f;A	V,G;A	f,V;R	ae;ad:Q$3,j;k	af;J$76,N,f;D	f,f;AJ(P)(f),V;J$70,N,f;D	f,f;AJ(P)(f),f;J$72,N,X;D	X,X;AJ(P)(X),X;W	X,f,f;A	V,G;A	f,V;ae:C	V,f;C	G,X;AB	X->31,G,g;AB	f->31,V,V;W	X->31,g,X;W	f->31,V,V;A	V,G;A	X,V;R	ah;af:Q$4,j;k	ag;J$4,I,j;D	j,j;J$16,U,V;D	V,V;J$8,I,f;D	f,f;J$20,U,X;D	X,X;C(P)(j),j;C	j,(P)(V);C(P)(f),V;C	V,(P)(X);T	j,aw;M	V,ay;R	au;ag:A	c,V;A	c,G;ah:A	P,144a;C	N,100a;C	U,104a;C	j,108a;C	G,84a;C	V,96a;C	F,88a;J$4,I,f;D	f,f;J$12,I,X;D	X,X;C(P)(f),f;C	f,80a;C(P)(X),X;M	X,ai;A	f,K;R	aj;ai:Ak	X,f,I;J$36,I,E;A$72,H;T H,gcasmdivs912;AF$1,H;n gcasmdivs912;Aw H,E,E;B gcasmdivd912;gcasmdivs912:S(E,H),8a;O Hp139(SB);C 16a,E;gcasmdivd912:
C	l0+8(FP),H
C	l1+12(FP),I
C	88a,F;C	84a,G;C	80a,K;C	100a,N;A	144a,P;C	104a,U;C	108a,j;C	96a,V;A	E,f
A	m+0(FP),E
aj:J$8,I,X;D	X,X;J$16,I,g;D	g,g;C(P)(X),X;C(P)(g),g;M	g,ak;A	X,I;R	al;ak:C	X,76a;C	f,92a;Ak	X,g,I;J$36,I,E;A$72,H;T H,gcasmdivs1020;AF$1,H;n gcasmdivs1020;Aw H,E,E;B gcasmdivd1020;gcasmdivs1020:S(E,H),8a;O Hp139(SB);C 16a,E;gcasmdivd1020:
C	l0+8(FP),H
C	76a,I;C	88a,F;C	84a,G;C	80a,K;C	100a,N;A	144a,P;C	104a,U;C	108a,j;C	96a,V;C	92a,f;A	E,X
A	m+0(FP),E
al:Q$0,K;A$1,g;v	NE,I,g,g;T	g,an;M	G,am;A$133,I;R	b4;am:AQ$1,G,$31,g;J$20,U,l;D	l,l;C	X,y;A	c,AG;W	y,AG,AN;D	G,AY;Q$0,X;v	LT,AN,y,y;J	y<<16,g,AN;UDIV	AY,AN,AN;A	c,Af;W	AN,Af,AK;v	LT,AK,AN,AN;C	AN,(P)(l);M	K,ao;AC	LT,l;J$16,U,AK;D	AK,AK;C	AN,(P)(AK);D	V,AK;MADD	y,g,AK,g;UDIV	AY,g,g;W	g,Af,y;AH$1,l;v	NE,y,g,f;R	aq;an:A	c,AG;A	c,Af;ao:M	V,ap;A$133,I;R	b4;ap:AQ$1,V,$31,g;J$16,U,l;D	l,l;C	f,y;W	y,AG,AY;D	V,AK;Q$0,f;v	LT,AY,y,y;J	y<<16,g,g;UDIV	AK,g,g;W	g,Af,y;v	LT,y,g,AN;C	AN,(P)(l);aq:M	I,at;J$20,U,X;D	X,X;C	AN,(P)(X);T	V,ar;AQ$1,V,$31,X;C	f,g;W	g,AG,l;D	V,V;D	G,y;Q$0,f;v	LT,l,g,g;MADD	g,X,y,X;UDIV	V,X,V;R	as;ar:A$2147483647,V;as:W	V,Af,g;Q$0,f;v	LT,g,V,X;at:T	j,az;Q$3,j;k	ax;J$20,U,j;D	j,j;C(P)(j),j;Q	j,AN;AV	av;A	AN,j;au:J$20,U,V;D	V,V;C	j,(P)(V);A	j,V;R	ay;av:A	j,V;aw:J$16,U,f;D	f,f;C	V,(P)(f);A	V,j;R	ay;ax:J$20,U,V;D	V,V;C(P)(V),j;A	j,V;A	AN,j;ay:J$68,N,g;D	g,g;AD(P)(g),g;C	V,V;Au	g,V,V;J	V->63,V,V;J$32768,V,V;C	j,l;Au	g,l,g;J	g->63,g,g;J$32768,g,g;At$16,g,f;At$16,V,X;A	c,Af;A	j,AN;az:J$32,f,j;As$6,j,$26,j;A$65535,V;Q	V,j;AT	b0;A$23,I;R	b4;b0:J$32,X,f;As$6,f,$26,f;Q	V,f;AT	b1;A$23,I;R	b4;b1:J$14,U,V;D	V,V;AJ	f,(P)(V);J$12,U,V;D	V,V;AJ	j,(P)(V);J$20,U,j;D	j,j;C(P)(j),j;J$72,N,V;D	V,V;AJ(P)(V),V;Au	j,V,V;J$28,U,f;D	f,f;J	V->63,V,V;J$32768,V,V;At$16,V,V;w$-64,V,V;C	V,(P)(f);J$70,N,V;D	V,V;AJ(P)(V),V;Au	j,V,V;J$24,U,f;D	f,f;J	V->63,V,V;J$32768,V,V;At$16,V,V;J$63,V,V;w$-64,V,V;C	V,(P)(f);J$74,N,V;D	V,V;AJ(P)(V),V;Au	j,V,j;J$32,U,V;D	V,V;J	j->63,j,j;J$32768,j,j;At$16,j,j;J$32,j,j;w$-64,j,j;C	j,(P)(V);J$76,N,N;D	N,N;AJ(P)(N),N;C	AN,j;Au	N,j,N;J	N->63,N,N;J$32768,N,N;At$16,N,N;J$32,N,N;w$-64,N,N;A$36,I;R	b3;b2:J$12,U,j;J$36,U,V;D	V,V;C	c,(P)(V);J$28,U,V;D	V,V;A	c,(P)(V);J$20,U,V;D	V,V;A	c,(P)(V);D	j,j;A	c,(P)(j);J$16,U,j;D	j,j;A$65536,N;C	N,(P)(j);A	c,Af;A$20,I;b3:J	U,I,U;D	U,U;C	N,(P)(U);A	c,I;b4:M	I,b7;T	F,b7;J$40,H,N;D	N,N;C(P)(N),N;D	N,N;J$16,H,U;D	U,U;J$20,H,j;D	j,j;J$4,F,V;D	V,V;C(P)(V),V;u	56(E),(f,X);C(P)(N),H;C(P)(U),N;C(P)(j),F;s	X,V;AA	b9;J	V<<4,f,P;u(P),(P,t);A	Ty13(SB),U;s	U,P;k	b8;C	I,132a;A(t),P;A	N,I;A	c,G;A	c,K;O(P)
A	m+0(FP),N
C	40(N),P;T	P,b6;b5:A	c,E
C E,r0+16(FP)
Y(Z)
b6:A	N,E;C	132a,I;b7:C	80(E),H;J$32,H,H;C	H,80(E);A	I,E
C E,r0+16(FP)
Y(Z)
b8:A	P,E;A	U,H;A	Ty1(SB),I;O	Tsig(SB);b9:O	Tbnd(SB);ba:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);bb:O	Tbnd(SB);bc:R	bc

TEXT ·Fn31155(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;D	H,G;A	G,80a;C(F)(G),F;A	I,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn30803(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a6;T	E,a0;A$2,E;R	a7;a0:
C	l0+8(FP),G
J$4,G,G;C	G,68a;A	F,E
C	l1+12(FP),H
A$25737168,I;A	G,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn30831(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;T	E,a1;A$2,E;R	a7;a1:A	32(G),F;C	68a,K;D	K,K;AD(F)(K),K;AE$256,K,N;Q$768,N;n	a2;A$2,E;R	a7;a2:
C	l0+8(FP),N
J$8,N,P;D	P,P;C(F)(P),U;Q$768,K;A$148,j;A$118,V;v	EQ,j,V,j;Q	U,j;Aa	a3;A$2,E;R	a7;a3:Q$512,K;k	a4;J$140,N,K;D	K,K;C	c,(F)(K);J$132,N,K;D	K,K;A	c,(F)(K);a4:J$72,N,K;D	K,K;d(F)(K),K;AI$0,K,a5;A$2,E;R	a7;a5:A	P,72a;A	80a,K;C(F)(K),I;A	G,E
C	l1+12(FP),H
A E,8a;S(H,I),16a;O ·gcasmFwdFn30803(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a6;M	E,a7;A	32(F),G;A	72a,K;C(G)(K),I
C	l0+8(FP),G
J$160,G,G;A	F,E
C	l1+12(FP),H
A	G,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn30818(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;T	G,a7;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn31195(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;D	H,F;r(I)(F),F;w$248,F,G;A	·_consts+1472(SB),K;J	G>>3,K,G;D	G,G;d(I)(G),G;D	G,G;w$7,F,N;At	N,G,G;AI$0,G,a0;J$1,H,H;A	c,E;R	a3;a0:A	c,E;a1:w$65535,E,E
C E,r0+16(FP)
Y(Z)
a2:J$1,H,H;A	F,E;A	G,F;a3:w$65535,E,G;A$6551,N;Q	N,G;AP	a4;D	H,G;r(I)(G),G;A	·_consts+1480(SB),N;J	N,F,F;D	F,F;d(I)(F),F;J	E,E,N;J	N<<2,N,N;w$248,G,P;J	P>>3,K,P;D	P,P;d(I)(P),P;D	P,P;w$7,G,U;J	F,N,F;At	U,P,N;AL$0,N,a2;A	F,E;R	a1;a4:A$65535,E;R	a1

TEXT ·Fn31332(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;D	I,I;C(G)(I),K;J$5,K,N;Q	N,F;AA	a0;A$6,E;R	a2;a0:J$12,H,N;D	N,N;C(G)(N),N;D	K,P;d(G)(P),P;D	N,U;AJ	P,(G)(U);J$1,K,P;D	P,P;d(G)(P),P;J$2,N,U;D	U,U;AJ	P,(G)(U);J$2,K,P;D	P,P;r(G)(P),P;J$4,N,U;D	U,U;AJ	P,(G)(U);J$3,K,P;D	P,P;r(G)(P),P;J$6,N,U;D	U,U;AJ	P,(G)(U);J$4,K,P;D	P,P;d(G)(P),P;J$8,N,U;D	U,U;AJ	P,(G)(U);J$8,K,P;Q	P,F;AA	a1;A$6,E;R	a2;a1:J$5,K,F;D	F,F;r(G)(F),F;J$10,N,U;D	U,U;AJ	F,(G)(U);J$6,K,F;D	F,F;r(G)(F),F;J$12,N,U;D	U,U;AJ	F,(G)(U);J$7,K,F;D	F,F;d(G)(F),F;J$16,H,H;D	H,H;A$1,K;r	K,(G)(H);J$14,N,H;D	H,H;AJ	F,(G)(H);C	P,(G)(I);A	c,E;a2:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn31551(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;A	32(E),K;Q$65536,G;AV	a0;O Hp24(SB);R	ab;a0:W$32,F,F;C	F,80(E);Q$255,I;Aa	a1;A	c,H;R	a4;a1:J$16,H,F;D	F,F;C(K)(F),F;J	I<<1,F,F;D	F,F;J$20,H,G;D	G,G;C(K)(G),G;u	56(E),(N,P);AD(K)(F),F;s	P,G;AA	aa;J	G<<4,N,G;u(G),(G,t);A	Ty3(SB),K;s	K,G;k	a9
A	E,m+0(FP)
C	H,l0+8(FP)
A(t),I;A	F,H;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),F
C	l0+8(FP),G
J$24,G,K;D	K,K;C(F)(K),K;T	K,a2;C	E,76a;C	K,72a;J$28,G,G;D	G,G;C(F)(G),G;A	c,H;R	a6;a2:A	I,E;A	c,H;R	a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:C	80(E),I;J$32,I,I;C	I,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a5:J$4,G,G;A	N,H;a6:D	G,N;C(F)(N),N;T	N,a7;D	N,P;d(F)(P),P;D	E,U;d(F)(U),U;Q	P,U;k	a7;C	G,84a;C	H,80a;A	N,H;A	E,F;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;T	E,a8
A	m+0(FP),E
A	32(E),F;C	76a,E;C	80a,H
A	m+0(FP),I
C	84a,G;C	72a,K;a7:J$1,H,N;Q	N,K;k	a5;A	I,E;A	c,H;R	a4;a8:
A	m+0(FP),E
C	80a,H;R	a4;a9:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:AU$0;R	ab

TEXT ·Fn31634(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),I;C	I,76a;W$16,I,H;C	H,72a;C	H,80(E);A E,8a;C H,16a;O ·gcasmFwdFn31608(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,aa;M	E,a2;A	32(I),K
C	l1+12(FP),N
D	N,P;A	P,80a;C(K)(P),U;M	U,a0;A	c,K;R	a4;a0:W$1,U,j;Ah$5,U,V;J$12,N,f;D	f,f;C(K)(f),f;J	j<<2,f,j;D	j,j;W	U<<2,V,U;C(K)(j),K;T	K,a1;J$32,U,U;CLZW	K,K;J$32,K,K;W	K,U,K;J$4,K,K;R	a4;a1:W$28,U,K;R	a4;a2:C	76a,H;C	H,80(I)
C E,r0+24(FP)
Y(Z)
a3:A	G,I;C	64a,K;a4:C	K,64a;A	I,E
C	l0+8(FP),H
A	K,I;C	72a,F;A	H,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn31603(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,aa;M	E,a9
C	l2+16(FP),I
Q$1,I;n	a5;A	K,E;C	72a,H;A	H,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn31620(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,aa;M	E,ab;A	G,K;a5:A	K,E
C	l0+8(FP),H
C	72a,I;A	H,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn31625(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,aa;M	E,ab;A	32(G),K
C	l0+8(FP),F
D	F,N;C(K)(N),N;A	80a,P;C(K)(P),U;Q	N,U;Ar	a7;AZ	a6;Q$0,N;AT	ad;J$12,F,U;D	U,U;C(K)(U),U
C	l1+12(FP),I
J$12,I,j;D	j,j;C(K)(j),j;J	N<<2,U,U;J	N<<2,j,j;W$4,U,U;W$4,j,j;R	af;a6:A$-1,E;R	a8;a7:A$1,E;a8:AF$1,E;n	ac;A	G,E;A	F,H
C	l1+12(FP),I
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn31639(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,aa;T	E,a3;R	ab;a9:A	K,G;R	ab;aa:A	c,E
C E,r0+24(FP)
Y(Z)
ab:C	E,68a;A	G,E;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn31597(SB)
A	m+0(FP),I
C	40(I),F;M	F,aa;C	68a,E;R	a2;ac:A	c,E;R	ab;ad:A	c,E;R	a8;ae:W$1,N,N;W$4,U,U;W$4,j,j;af:D	U,V;C(K)(V),V;D	j,f;C(K)(f),f;Q	V,f;Aj	ah;AP	ag;Q$1,N;k	ae;R	ad;ag:A$-1,E;R	a8;ah:A$1,E;R	a8

TEXT ·Fn31694(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;W$16,F,G;A	32(E),K;C	G,80(E);Q$23,I;AP	a4;J$140,H,G;D	G,G;d(K)(G),N;AI$3,N,a1;W$4,F,N;D	N,N;C	c,(K)(N);D	H,N;C(K)(N),N;J$128,N,N;D	N,N;C(K)(N),K;u	56(E),(N,P);s	P,K;AA	a6;J	K<<4,N,K;u(K),(K,t);A	Ty7(SB),N;s	N,K;k	a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,44a;A	G,48a;A(t),G;W$4,F,I;O(G)
A	m+0(FP),F
C	40(F),G
C	l1+12(FP),K
Q$23,K;M	G,a0;A	32(F),E
C	l0+8(FP),H
A	K,I;A	48a,G;A	E,K;A	F,E;C	44a,F;R	a1;a0:
Y(Z)
a1:J	I<<2,H,N;J$4,N,N;D	N,N;C	c,(K)(N);J	H,I,N;J$100,N,N;D	N,N;r	c,(K)(N);n	a2;Q$2,I;k	a3;J$123,H,I;D	I,I;r	c,(K)(I);J$96,H,H;D	H,H;C	c,(K)(H);R	a3;a2:J$102,H,I;D	I,I;r	c,(K)(I);J$12,H,H;D	H,H;C	c,(K)(H);a3:d(K)(G),H;w$240,H,H;r	H,(K)(G);a4:C	F,80(E)
Y(Z)
a5:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a6:O	Tbnd(SB);AU$0

TEXT ·Fn31769(SB),$128-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C	80(E),K;C	96(E),N;W	N,K,N;Q$65536,N;AV	a0;O Hp24(SB);R	a8;a0:A	32(E),N;W$16,K,P;C	P,80(E);J$92,H,P;D	P,P;D	H,U;C(N)(U),U;J$232,U,U;D	U,U;C(N)(U),U;u	56(E),(j,V);C(N)(P),N;s	V,U;AA	a7;J	U<<4,j,P;u(P),(P,t);A	Ty14(SB),U;s	U,P;k	a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	K,100a;C	N,96a;A(t),N;W$12,K,K;A	H,I;A	G,F;A	K,H;O(N)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),N
C	l3+20(FP),K
D	K,P;C(N)(P),N;Q$0,N;AT	a1;A	c,H;R	a5;a1:A	P,112a;C	96a,N;Q$1,N;AC	EQ,G
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn31770(SB);A 40a,E
A	m+0(FP),N
C	40(N),P;M	P,a3;A	32(N),G;A	112a,K;C(G)(K),K;Q$0,K;AT	a2;A	N,E;A	c,H;R	a5;a2:A	E,104a;C	100a,K;W$12,K,K;D	K,K;C(G)(K),H;A$2440562,G;W	G,E,G;Az	G,F0;A	N,E;A$1,I
C	l3+20(FP),F
A E,8a;C H,16a;z F0,24a;S(I,F),32a;O ·gcasmFwdFn31771(SB);C 40a,E
A	m+0(FP),G
C	40(G),K;T	K,a4;a3:A	c,E
C E,r0+24(FP)
Y(Z)
a4:A	104a,H;W	H,E,H;A$2440587,I;J	I,H,H;A	G,E;a5:C	100a,I;C	I,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a6:A	P,E;A	U,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:AU$0;R	a8

TEXT ·Fn31794(SB),$48-12
L
A m+0(FP),E
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	ad;a0:
A	E,m+0(FP)
A	32(E),G;W$32,F,F;C	F,80(E);A	·_consts+1488(SB),F;C(G)(F),H;T	H,a1;D	H,F;C(G)(F),F;J$4,F,F;D	F,F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	ac;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	ab;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),G;A	·_consts+1488(SB),F;C	c,(G)(F);a1:A	·_consts+1496(SB),F;C(G)(F),H;T	H,a2;D	H,F;C(G)(F),F;J$4,F,F;D	F,F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	aa;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	a9;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),G;A	·_consts+1496(SB),F;C	c,(G)(F);a2:A	·_consts+1504(SB),F;C(G)(F),H;T	H,a5;D	H,F;C(G)(F),F;J$4,F,F;D	F,F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	a8;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	a7;A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;T	F,a4;a3:A	c,E
C E,r0+8(FP)
Y(Z)
a4:A	32(I),G;A	·_consts+1504(SB),H;C	c,(G)(H);R	a6;a5:A	E,I;a6:A	·_consts+1512(SB),H;C	c,(G)(H);C	80(I),H;J$32,H,H;C	H,80(I);A$1,E
C E,r0+8(FP)
Y(Z)
a7:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:R	ad

TEXT ·Fn31838(SB),$48-12
L
A m+0(FP),E
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	ad;a0:
A	E,m+0(FP)
A	32(E),G;W$32,F,F;C	F,80(E);A	·_consts+1520(SB),F;C(G)(F),H;T	H,a1;D	H,F;C(G)(F),F;J$4,F,F;D	F,F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	ac;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	ab;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),G;A	·_consts+1520(SB),F;C	c,(G)(F);a1:A	·_consts+1528(SB),F;C(G)(F),H;T	H,a2;D	H,F;C(G)(F),F;J$4,F,F;D	F,F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	aa;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	a9;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),G;A	·_consts+1528(SB),F;C	c,(G)(F);a2:A	·_consts+1536(SB),F;C(G)(F),H;T	H,a5;D	H,F;C(G)(F),F;J$4,F,F;D	F,F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	a8;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	a7;A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;T	F,a4;a3:A	c,E
C E,r0+8(FP)
Y(Z)
a4:A	32(I),G;A	·_consts+1536(SB),H;C	c,(G)(H);R	a6;a5:A	E,I;a6:A	·_consts+1544(SB),H;C	c,(G)(H);C	80(I),H;J$32,H,H;C	H,80(I);A$1,E
C E,r0+8(FP)
Y(Z)
a7:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:R	ad

TEXT ·Fn31941(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	a9;a0:A	32(E),G;W$16,F,K;C	K,80(E);J$112,H,K;D	K,K;C(G)(K),G;T	G,a6
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,76a;A	K,80a;A$2436,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a4;M	E,a2;A	32(I),F;A	80a,G;C(F)(G),H;T	H,a1;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn31909(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a4;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),I
C	40(I),F;M	F,a4;A	32(I),F;A	80a,G;a1:C	c,(F)(G);A	I,E;C	76a,F;R	a6;a2:A	E,H;A	I,E
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn31892(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;A	32(F),G;A	80a,K;C(G)(K),K;J$744,K,K;D	K,K;C(G)(K),H;T	H,a3;D	H,N;C(G)(N),N;J$4,N,N;D	N,N;C(G)(N),G;u	56(F),(N,P);s	P,G;AA	a8;J	G<<4,N,G;u(G),(G,t);A	Ty4(SB),N;s	N,G;k	a7;C	E,72a;A	K,80a;A(t),I;A	F,E;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),G;C	72a,E
A	m+0(FP),F
A	80a,K;a3:C	E,(G)(K);C	76a,K;W$4,K,N;D	N,N;C	c,(G)(N);W$4,K,I;A	F,E
C	l0+8(FP),H
A E,8a;S(H,I),16a;O ·gcasmFwdFn31908(SB)
A	m+0(FP),F
C	40(F),G;T	G,a5;a4:
Y(Z)
a5:A	F,E;C	76a,F;a6:C	F,80(E)
Y(Z)
a7:A	G,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn31973(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	a8;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,72a;A	32(E),G;W$80,F,K;C	K,80(E);J$112,H,K;D	K,K;C(G)(K),K;T	K,a1;W$4,F,K;D	K,K;C	c,(G)(K);W$8,F,K;D	K,K;A$25895776,N;C	N,(G)(K);D	H,K;C(G)(K),N;J$272,N,N;D	N,N;C(G)(N),G;u	56(E),(N,P);s	P,G;AA	a7;J	G<<4,N,G;u(G),(G,t);A	Ty2(SB),N;s	N,G;k	a6
C	H,l0+8(FP)
A	K,80a;A(t),F;O(F)
A	m+0(FP),F
C	40(F),G;M	G,a3
C	l1+12(FP),H
A	E,I;A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn35527(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),F;A	80a,G;C(F)(G),G;J$156,G,G;D	G,G;C(F)(G),F;u	56(E),(G,K);s	K,F;AA	a5;J	F<<4,G,F;u(F),(F,t);A	Ty3(SB),H;s	H,F;k	a4;A(t),I
C	l0+8(FP),H
O(I)
A	m+0(FP),I
C	40(I),F;M	F,a3;C	72a,N;W$72,N,H;C	H,76a;W$4,N,K;A	E,F;A$1,G;A	I,E
C	l1+12(FP),I
A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn32682(SB)
A	m+0(FP),E
C	40(E),N;M	N,a3
C	l1+12(FP),H
C	76a,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn35529(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a3;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;R	a2;a1:A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn35503(SB)
A	m+0(FP),I
C	40(I),F;M	F,a3;a2:C	72a,H;C	H,80(I)
C	l1+12(FP),E
C E,r0+16(FP)
Y(Z)
a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:A	F,E;A	Ty1(SB),I;O	Tsig(SB);a5:O	Tbnd(SB);a6:A	G,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn32311(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;A E,8a;C H,16a;O ·gcasmFwdFn32060(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a8;C	E,76a;A	32(I),F;D	E,G;A	G,80a;A$25852304,K;C	K,(F)(G);J$76,E,H;A	I,E
C	l2+16(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn34402(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a8;C	E,72a;C	76a,G;J$112,G,H;A	F,E
C	l3+20(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn34472(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a8;A	32(E),G;C	76a,H;J$225,H,K;D	K,K;A	c,(G)(K);J$220,H,K;D	K,K;A	c,(G)(K);J$212,H,K;D	K,K;A	c,(G)(K);J$236,H,K;D	K,K;A	c,(G)(K);J$244,H,K;D	K,K;A	c,(G)(K);J$252,H,K;J$264,H,N;D	N,N;C	c,(G)(N);J$260,H,N;D	N,N;C	c,(G)(N);J$256,H,N;D	N,N;C	H,(G)(N);D	K,K;A$25852656,N;C	N,(G)(K);J$268,H,K;J$280,H,P;D	P,P;A$1,U;C	U,(G)(P);J$276,H,P;D	P,P;C	c,(G)(P);J$272,H,P;D	P,P;C	H,(G)(P);D	K,K;C	N,(G)(K);C	72a,K;J$4,K,N;D	N,N;d(G)(N),N;M	N,a0;A$9844351,P;R	a2;a0:Q$1,N;k	a1;J$19,K,P;R	a2;a1:Q$2,N;k	a7;J$28,K,U;D	U,U;C(G)(U),U;J$4,U,U;D	U,U;C(G)(U),U;Q$0,U;A$9844351,j;v	NE,U,j,P;a2:T	N,a5;Q$1,N;n	a4;Q$2,N;n	a3;O Hp24(SB);R	ac;a3:J$28,K,K;D	K,K;C(G)(K),K;J$4,K,K;D	K,K;C(G)(K),G;Q$0,G;A$9844351,K;v	NE,G,K,G;R	a6;a4:J$19,K,G;R	a6;a5:A$9844351,G;a6:A	P,I;A	G,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn32067(SB)
A	m+0(FP),E
C	40(E),G;M	G,a8;A	32(E),G;A	80a,K;C(G)(K),K;J$40,K,K;D	K,K;C(G)(K),G;u	56(E),(K,N);s	N,G;AA	ab;J	G<<4,K,G;u(G),(G,t);A	Ty14(SB),H;s	H,G;k	aa;A(t),G;C	76a,H
C	l1+12(FP),I
C	l3+20(FP),F
O(G)
A	m+0(FP),G
C	40(G),G;M	G,a8;C	76a,E
C E,r0+24(FP)
Y(Z)
a7:O Hp24(SB);R	a9;a8:A	c,E
C E,r0+24(FP)
Y(Z)
a9:R	a9;aa:A	G,E;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:AU$0;R	ac

TEXT ·Fn32411(SB),$48-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;D	F,F;C(G)(F),F;Q$0,F;AZ	a5;D	I,F;C(G)(F),K;J$8,K,K;D	K,K;d(G)(K),K;AQ$7,K,$1,K;T	K,a0;J$16,H,K;D	K,K;d(G)(K),N;AE$1,N,N;r	N,(G)(K);a0:C(G)(F),F;J$8,F,K;D	K,K;d(G)(K),K;A	K,N;AH$48,N;k	a7;w$64,K,N;AQ$6,N,$26,N;M	N,a6;J$9,F,N;D	N,N;d(G)(N),N;T	N,a1;A	c,F;R	a3;a1:D	F,F;C(G)(F),F;Q$1,F;n	a2;A	c,F;R	a3;a2:AH$112,K;AC	EQ,F;a3:M	F,a5
A	E,m+0(FP)
C	H,l0+8(FP)
A E,8a;S(H,I),16a;O ·gcasmFwdFn32428(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn32402(SB)
A	m+0(FP),I
C	40(I),I;T	I,a5;a4:
Y(Z)
a5:
Y(Z)
a6:J$16,H,E;D	E,E;d(G)(E),H;AE$2,H,H;r	H,(G)(E)
Y(Z)
a7:J$16,H,E;D	E,E;d(G)(E),H;AE$4,H,H;r	H,(G)(E)
Y(Z)

TEXT ·Fn325(SB),$16-40
L
A m+0(FP),E
A l0+8(FP),H
A l1+16(FP),I
A l2+24(FP),F
r(E),AO;A$-6640827866535438581,G;SMULH	G,H,G;J	G,H,G;ASR$6,G,K;W	H->63,K,K;ASR$8,G,G;W	H->63,G,G;A$100,N;MSUB	N,H,K,K;A$400,N;MSUB	N,H,G,G;TST$3,H;k	a1;CBZ	K,a0;A$9854368,H;R	a2;a0:AW	G,a1;A$9854368,H;R	a2;a1:A$9854432,H;a2:A	32(E),N;J	I<<2,H,H;D	H,H;C(N)(H),H;ASR$63,K,I;A$100,N;w	I,N,I;J	K,I,I;ASR$63,G,K;A$400,N;w	K,N,K;J	G,K,G;J	I,F,F;J	I>>2,F,I;AQ$1,G,$15,F;A$2748779070,G;Au	G,F,F;At$37,F,F;Av$1,F,$31,F;W	F,I,I;J	H,I,H;J$6,H,I;A$5270498306774157605,F;SMULH	F,I,F;ASR$1,F,F;W	I->63,F,I;J	I,H,H;W	I<<3,H,H;J$6,H,I;ASR$63,I,I;w$7,I,I;J	H,I,H;J$6,H,I;CMN$6,H;A$7,H;v	EQ,H,I,E
A E,r0+32(FP)
Y(Z)

TEXT ·Fn32760(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;Q	H,I;n	a7;A	32(E),F;D	H,G;C(F)(G),G;W$4,G,G;D	G,G;C(F)(G),G;J$4,G,G;D	G,G;C(F)(G),G;D	I,K;C(F)(K),K;W$4,K,K;D	K,K;C(F)(K),K;J$4,K,K;D	K,K;C(F)(K),K;Q	G,K;k	a6;J$80,H,G;D	G,G;C(F)(G),G;J$80,I,K;D	K,K;C(F)(K),K;Q	G,K;k	a5;J$84,H,G;D	G,G;C(F)(G),G;J$84,I,K;D	K,K;C(F)(K),K;Q	G,K;k	a4;J$88,H,G;D	G,G;C(F)(G),G;J$88,I,K;D	K,K;C(F)(K),K;Q	G,K;k	a3;J$92,H,G;D	G,G;C(F)(G),G;J$92,I,K;D	K,K;C(F)(K),K;Q	G,K;k	a2;J$76,H,G;D	G,G;d(F)(G),G;J$76,I,K;D	K,K;d(F)(K),K;Q	G,K;k	a1;J$96,H,G;D	G,G;d(F)(G),G;J$96,I,K;D	K,K;d(F)(K),K;Q	G,K;k	a0;J$98,H,G;J$98,I,K;R	aa;a0:A	c,E;R	a8;a1:A	c,E;R	a8;a2:A	c,E;R	a8;a3:A	c,E;R	a8;a4:A	c,E;R	a8;a5:A	c,E;R	a8;a6:A	c,E;R	a8;a7:A$1,E
C E,r0+16(FP)
Y(Z)
a8:
C E,r0+16(FP)
Y(Z)
a9:J$2,G,G;J$2,K,K;aa:D	K,N;AD(F)(N),N;D	G,P;AD(F)(P),P;T	P,ab;Q	N,P;n	a9;ab:Q	N,P;n	ac;A	c,E;R	a8;ac:J$97,H,G;D	G,G;d(F)(G),G;J$97,I,K;D	K,K;d(F)(K),K;Q	G,K;n	ad;A	c,E;R	a8;ad:J$108,H,H;D	H,H;C(F)(H),H;J$108,I,I;D	I,I;C(F)(I),I;Q	H,I;AC	EQ,E;R	a8

TEXT ·Fn3288(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	aa;a0:A	32(E),G;W$32,F,F;C	F,80(E);J$16,H,F;D	F,F;A	·_consts+200(SB),K;C(G)(K),K;J$292,K,K;D	K,K;C(G)(K),K;u	56(E),(N,P);C(G)(F),F;s	P,K;AA	a9;J	K<<4,N,G;u(G),(G,t);A	Ty3(SB),K;s	K,G;k	a8
A	E,m+0(FP)
C	H,l0+8(FP)
A(t),I;A	F,H;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a3;C	E,68a;A	E,H;A	I,E
C	l0+8(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn13604(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),G
C	l0+8(FP),K
W$8,K,K;D	K,K;C(G)(K),H;T	H,a2;D	H,F;C(G)(F),F;J$48,F,F;D	F,F;C(G)(F),F;u	56(E),(G,K);s	K,F;AA	a7;J	F<<4,G,F;u(F),(F,t);A	Ty3(SB),G;s	G,F;k	a6;A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),G;C	68a,K;W$4,K,N;D	N,N;A$1,P;r	P,(G)(N);T	E,a1;W$8,K,H;D	H,H;C	E,(G)(H);R	a5;a1:A	I,E;A	c,H;A$8927104,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a3;A	G,I;C	68a,K;R	a5;a2:A	c,H;A$8927133,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;T	K,a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:A	G,I;C	68a,K;a5:C	80(I),H;J$32,H,H;C	H,80(I);A	K,E
C E,r0+16(FP)
Y(Z)
a6:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:AU$0;R	aa

TEXT ·Fn32904(SB),$112-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;C	80(E),K;C	K,76a;W$80,K,N;C	N,80(E);J$72,H,N;D	N,N;r	c,(G)(N);J$68,H,N;D	N,N;A$10,P;C	P,(G)(N);J$8,H,N;D	N,N;A$2,P;AJ	P,(G)(N);J$4,H,N;D	N,N;A$26254004,U;C	U,(G)(N);D	H,N;A$25866104,j;C	j,(G)(N);W$68,K,N;D	N,N;A$25866120,j;C	j,(G)(N);W$64,K,I;C	I,84a;W$60,K,j;D	j,j;A$8,V;AJ	V,(G)(j);D	I,V;C	U,(G)(V);W$68,K,U;D	U,U;C(G)(U),U;M	U,a0;AJ	P,(G)(j);R	a3;a0:A	N,96a;A	j,88a;C	U,80a;A	U,H;A E,8a;C H,16a;O ·gcasmFwdFn35766(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;A	88a,G;AD(F)(G),K;Q$1023,E;AZ	a1;w$31,K,K;AE	E<<5,K,K;C	76a,P;R	a2;a1:A	K,N;C	76a,P;W$56,P,U;D	U,U;C	E,(F)(U);AE$-32,N,K;a2:W$48,P,N;D	N,N;C	80a,U;C	U,(F)(N);AJ	K,(F)(G);W$52,P,G;D	G,G;J$1,E,K;C	K,(F)(G);A	I,E
C	l0+8(FP),H
C	84a,I;A	P,K;A	96a,N;A	F,G;a3:C(G)(N),N;W$72,K,K;D	K,K;C	N,(G)(K);J$4,H,H;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn35515(SB);C 32a,E
A	m+0(FP),E
C	40(E),G;M	G,a4;A	32(E),I;A	·_consts+1552(SB),F;d(I)(F),F
C	l0+8(FP),G
J$77,G,K;D	K,K;r	F,(I)(K);A	·_consts+1560(SB),F;C(I)(F),F;J$73,G,G;D	G,G;C	F,(I)(G);C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:
Y(Z)
a5:C	76a,E;C	E,80(I)
Y(Z)

TEXT ·Fn33115(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;T	I,a0;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn33112(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;M	G,a7
C E,r0+24(FP)
Y(Z)
a0:
C	F,l2+16(FP)
A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn33113(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;A	32(F),I
C	l2+16(FP),G
D	G,G;C(I)(G),K;Q$0,K;AT	a1;A	c,E;R	a9;a1:C	E,68a;A	G,80a;J$16,E,G;D	G,G;C(I)(G),I;C	I,64a;A	F,E;A$16,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;M	E,a3;A	32(I),F;A	80a,G;C(F)(G),K;Q$0,K;AT	a2;A	c,H;R	a6;a2:A$7,K;C	K,(F)(G);A	c,H;R	a6;a3:C	E,76a;A	E,H;A	I,E;C	64a,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn33103(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a7;A	32(E),F;A	80a,G;C(F)(G),K;Q$0,K;AT	a4;A	E,I;C	76a,H;R	a6;a4:C	76a,H;J$12,H,K;D	K,K;C(F)(K),K;Q$0,K;AZ	a5;A	E,I;R	a6;a5:C	K,(F)(G);D	H,G;C(F)(G),G;J$4,G,G;D	G,G;C(F)(G),F;u	56(E),(G,K);s	K,F;AA	ab;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	aa;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a7;A	E,I;A	c,H;a6:C	H,72a;A	I,E;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn34825(SB)
A	m+0(FP),I
C	40(I),I;T	I,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:C	72a,E;a9:
C E,r0+24(FP)
Y(Z)
aa:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);AU$0

TEXT ·Fn33200(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$8,H,H;D	H,H;C(F)(H),H;J$8,H,G;D	G,G;C(F)(G),G;J$4,H,K;D	K,K;AJ(F)(K),K;AQ$5,K,$27,N;Q$0,K;v	LT,G,N,G;Q	G,I;AV	a0;J	I,I,N;R	a2;a0:A	I,E
C E,r0+16(FP)
Y(Z)
a1:J$2,N,N;a2:Q	I,G;Aa	a4;J$16,H,P;D	P,P;C(F)(P),P;AI$1,K,a3;J$6,H,P;a3:J	N,P,P;D	P,P;AD(F)(P),P;R	a5;a4:A$65535,P;a5:Q$255,P;AP	a6;A	·_consts+1568(SB),U;J	P,U,P;D	P,P;d(F)(P),P;AQ$2,P,$1,P;R	a8;a6:A$8206,U;W	U,P,U;Q$27,U;Aa	a7;A	c,P;R	a8;a7:A$8232,U;W	U,P,P;AF$24,P;AC	LO,P;a8:T	P,a0;J$1,I,I;Q	I,G;AZ	a1;R	a0

TEXT ·Fn33404(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C	80(E),N;W$32,N,P;A	32(E),U;C	P,80(E);Q$0,I;AC	EQ,P;Q$0,F;AC	NE,j;AH	j,P;n	a0;A	c,H;R	a3;a0:AI$31,K,a1;A	c,H;R	a3;a1:Q$0,K;A$1,P;v	NE,G,P,P;M	P,a2;A	c,H;R	a3;a2:
A	E,m+0(FP)
C	N,84a;W$1,N,P;D	P,P;r	c,(U)(P);W$12,N,P;D	P,P;A	P,96a;A	c,(U)(P);W$16,N,P;D	P,P;W$1,N,j;W$20,N,V;D	V,V;W$24,N,f;D	f,f;W$28,N,X;D	X,X;A	X,88a;W$24,N,g;W$28,N,N;Q$0,G;v	NE,K,c,l;C	l,(U)(P);v	NE,G,j,P;C	P,(U)(V);A$25881720,P;C	P,(U)(f);C	c,(U)(X);A	g,G;A	N,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn33401(SB)
A	m+0(FP),N
C	40(N),P;M	P,a4;A	32(N),H;A	96a,I;C(H)(I),I;A	88a,F;C(H)(F),H;Q$0,H;v	LE,I,c,H;A	N,E;C	84a,N;a3:C	N,80(E);A	H,E
C E,r0+32(FP)
Y(Z)
a4:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn33439(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
A	32(E),N;D	K,P;C(N)(P),N;Q$0,N;AZ	a7
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	K,l4+24(FP)
A	P,48a;A$28248324,H;A E,8a;C H,16a;O ·gcasmFwdFn35368(SB)
A	m+0(FP),E
C	40(E),I;M	I,a0;A	32(E),F
C	l0+8(FP),H
J$116,H,G;D	G,G;d(F)(G),G;M	G,a2
C	l4+24(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn33436(SB)
A	m+0(FP),E
C	40(E),F;T	F,a1;a0:
Y(Z)
a1:A	32(E),F;a2:A	·_consts+1576(SB),I;C(F)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn37808(SB)
A	m+0(FP),I
A	32(I),I;A	48a,F;C(I)(F),F;Q$0,F;AZ	a7
C	l0+8(FP),E
J$120,E,H;D	H,H;C(I)(H),H
C	l1+12(FP),F
D	F,F;C	H,(I)(F);J$128,E,H;D	H,H;C(I)(H),H;M	H,a3
C	l3+20(FP),F
A	c,H;R	a6;a3:
C	l3+20(FP),F
D	F,G;C(I)(G),G;Q$0,G;AZ	a4
C	l2+16(FP),K
R	a5;a4:
C	l2+16(FP),K
D	K,N;C	H,(I)(N);a5:AC	GT,H;Q	G,H;AV	a6;J$132,E,E;D	E,E;C(I)(E),E;J	H<<2,K,G;D	G,G;C	E,(I)(G);J$1,H,E;A	E,H;a6:D	F,E;C	H,(I)(E);a7:
Y(Z)

TEXT ·Fn33502(SB),$96-32
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
C	80(E),P;W$80,P,U;A	32(E),j;C	U,80(E);AL$31,I,a3;Q	I,G;AT	a3
A	E,m+0(FP)
C	P,80a;M	K,a0;J	I<<6,F,I;J$8,I,K;D	K,K;C(j)(K),K;J$4,I,N;D	N,N;AJ(j)(N),N;AQ$5,N,$27,P;Q$0,N;v	LT,K,P,G;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn35560(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a1;A	K,E;C	80a,P;R	a3;a0:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	N,l5+28(FP)
W$60,P,U;D	U,U;A$2,V;AJ	V,(j)(U);W$64,P,U;D	U,U;A$26254004,V;C	V,(j)(U);W$68,P,H;C	H,84a;A	K,I;A$1,F;A	F,G;A	N,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn34828(SB)
A	m+0(FP),E
C	40(E),N;M	N,a1
C	l2+16(FP),K
C	l1+12(FP),N
J	N<<6,K,I;C	84a,H
C	l0+8(FP),F
C	l5+28(FP),G
A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn34829(SB)
A	m+0(FP),E
C	40(E),K;M	K,a1;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn34827(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:
Y(Z)
a2:A	I,E;C	80a,P;a3:C	P,80(E)
Y(Z)

TEXT ·Fn33548(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$4,H,G;D	G,G;C(F)(G),G;D	H,K;C(F)(K),K;J$8,K,N;D	N,N;C(F)(N),N;J$4,K,P;D	P,P;AJ(F)(P),P;AQ$5,P,$27,U;Q$0,P;v	LT,N,U,N;Q	G,N;AP	a0;A$65535,F;R	a9;a0:J$16,K,U;D	U,U;C(F)(U),U;AI$1,P,a1;J$6,K,j;R	a2;a1:A	U,j;a2:J	G<<1,j,j;D	j,j;AD(F)(j),j;w$64512,j,V;A$55296,f;Q	f,V;k	a8;J$8,H,V;D	V,V;C(F)(V),V;J$1,G,X;Q	X,V;AT	a8;Q	G,N;AP	a3;A$65535,P;R	a6;a3:AI$1,P,a4;J$6,K,U;a4:J	G<<1,U,K;D	K,P;AD(F)(P),P;w$63488,P,j;Q	f,j;k	a6;AL$10,P,a5;Q	X,N;n	a6;J	X<<1,U,G;D	G,G;AD(F)(G),F;w$64512,F,G;A$56320,K;Q	K,G;k	a6;J	P<<10,F,F;A$56613888,G;W	G,F,F;R	a7;a5:Q$0,G;AT	a6;W$2,K,G;D	G,G;AD(F)(G),F;w$64512,F,G;Q	f,G;k	a6;J	F<<10,P,F;A$56613888,G;W	G,F,P;a6:A	P,F;a7:AF$1,F;k	a9;A	c,E
C E,r0+16(FP)
Y(Z)
a8:w$63488,j,F;Q	f,F;n	ab;A	j,F;a9:
A	E,m+0(FP)
A	I,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn35425(SB);C 24a,E
A	m+0(FP),F
C	40(F),F;T	F,aa;A	c,E
C E,r0+16(FP)
Y(Z)
aa:Q$0,E;AC	NE,E
C E,r0+16(FP)
Y(Z)
ab:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn33761(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;A$88,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a0;T	E,a4;C	E,60a;A	32(I),F;D	E,G;A	G,64a;A$25887556,K;C	K,(F)(G);J$4,E,H
C	l0+8(FP),F
J$4,F,F;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn35514(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a0;A	32(E),I;A	64a,F;A$25887664,G;C	G,(I)(F)
C	l0+8(FP),F
J$68,F,F;D	F,F;A(I)(F),F;C	60a,G;J$68,G,G;D	G,G;A	F,(I)(G);A$32,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;T	F,a1;a0:A	c,E
C E,r0+16(FP)
Y(Z)
a1:A	32(I),H;T	E,a2
C	l0+8(FP),I
J$76,I,F;D	F,F;C(H)(F),F;D	E,G;A$25866260,K;C	K,(H)(G);J$4,F,G;D	G,G;C(H)(G),G;J$4,E,K;D	K,K;C	G,(H)(K);J$8,F,G;D	G,G;A(H)(G),G;J$8,E,K;D	K,K;A	G,(H)(K);J$16,F,G;D	G,G;A(H)(G),G;J$16,E,K;D	K,K;A	G,(H)(K);J$24,F,F;D	F,F;A(H)(F),F;J$24,E,G;D	G,G;A	F,(H)(G);R	a3;a2:
C	l0+8(FP),I
a3:C	60a,F;J$76,F,G;D	G,G;C	E,(H)(G);J$80,I,I;D	I,I;A(H)(I),I;J$80,F,G;D	G,G;A	I,(H)(G);A	F,E;a4:
C E,r0+16(FP)
Y(Z)

TEXT ·Fn33781(SB),$16-44
L
A m+0(FP),E
C l0+8(FP),H
z l1+16(FP),F0
C l2+24(FP),I
C l3+28(FP),F
C l4+32(FP),G
C l5+36(FP),K
A	32(E),N;J$80,H,P;D	P,P;C(N)(P),P;Q$0,P;AT	a0;J$84,H,U;D	U,U;C(N)(U),U;J$76,H,H;D	H,H;J	P<<3,U,U;C(N)(H),H;J$1,P,P;W$8,U,U;R	a2;a0:A	c,E
C E,r0+40(FP)
Y(Z)
a1:W$8,U,U;a2:D	U,j;z(N)(j),F1;Q$2,H;n	a3;Az	I,F2;Ad	F2,F1,F1;a3:M	H,a4;Az	F,F2;Ad	F2,F1,F1;a4:Am	F0,F1;BMI	a5;Q$0,G;AC	NE,j;Am	F1,F0;AC	EQ,V;AH	V,j;k	a5;W$1,P,P;Q$2,P;AV	a1;A	c,E
C E,r0+40(FP)
Y(Z)
a5:D	K,H;z	F1,(N)(H);A$1,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn33787(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;A	32(E),K;Q$65536,G;AV	a0;O Hp24(SB);R	af;a0:W$32,F,F;C	F,80(E);Q	H,I;n	a5
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
J$8,I,F;D	F,F;z(K)(F),F0;J$8,H,F;D	F,F;z	F0,(K)(F);J$16,I,F;D	F,F;J$16,H,G;D	G,G;A	G,48a;C(K)(F),F;C(K)(G),N;T	N,a1;D	N,P;C(K)(P),P;J$4,P,P;D	P,P;C(K)(P),K;u	56(E),(P,U);s	U,K;AA	ae;J	K<<4,P,K;u(K),(K,t);A	Ty4(SB),P;s	P,K;k	ad;C	F,44a;A(t),I;A	N,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),K
C	l0+8(FP),H
C	l1+12(FP),I
C	44a,F;A	48a,G;a1:D	F,N;C(K)(N),N;J$12,N,N;D	N,N;C(K)(N),K;u	56(E),(N,P);s	P,K;AA	ac;J	K<<4,N,K;u(K),(K,t);A	Ty3(SB),N;s	N,K;k	ab;A(t),I;A	F,H;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),F;A	48a,G;C	E,(F)(G)
C	l1+12(FP),G
J$20,G,G;D	G,G
C	l0+8(FP),K
J$20,K,K;D	K,K;A	K,48a;C(F)(G),H;C(F)(K),G;T	G,a2;D	G,N;C(F)(N),N;J$4,N,N;D	N,N;C(F)(N),F;u	56(I),(N,P);s	P,F;AA	aa;J	F<<4,N,F;u(F),(E,t);A	Ty4(SB),F;s	F,E;k	a9;C	H,40a;A(t),F;A	I,E;A	G,H;O(F)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),F;C	40a,H;A	E,I;A	48a,K;a2:D	H,G;C(F)(G),G;J$12,G,G;D	G,G;C(F)(G),F;u	56(I),(G,N);s	N,F;AA	a8;J	F<<4,G,F;u(F),(E,t);A	Ty3(SB),F;s	F,E;k	a7;A(t),F;A	I,E;O(F)
A	m+0(FP),I
C	40(I),F;T	F,a4;a3:
Y(Z)
a4:A	32(I),H;A	48a,F;C	E,(H)(F);R	a6;a5:A	E,I;a6:C	80(I),E;J$32,E,E;C	E,80(I)
Y(Z)
a7:A	F,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	F,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);ac:O	Tbnd(SB);ad:A	K,E;A	P,H;A	Ty1(SB),I;O	Tsig(SB);ae:O	Tbnd(SB);af:R	af

TEXT ·Fn33794(SB),$48-12
L
A m+0(FP),E
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;Ar	a0
A	E,m+0(FP)
W$32,F,F;A	32(E),G;C	F,80(E);A$-156,H;R	a3;a0:O Hp24(SB);a1:AU$0;R	a1;a2:J$12,H,H;a3:C	H,36a;A	·_consts+1584(SB),F;J	H,F,F;D	F,F;C(G)(F),F;T	F,a4;u	56(E),(G,K);s	K,F;AA	ad;J	F<<4,G,F;u(F),(F,t);A	Ty15(SB),G;s	G,F;k	ac;A(t),H;O(H)
A	m+0(FP),E
C	40(E),H;M	H,a7;A	32(E),G;A	·_consts+1584(SB),F;C	36a,K;J	K,F,F;D	F,F;C	c,(G)(F);A	K,H;a4:A	·_consts+1592(SB),F;J	H,F,F;D	F,F;C(G)(F),F;T	F,a5;u	56(E),(G,K);s	K,F;AA	ab;J	F<<4,G,F;u(F),(F,t);A	Ty15(SB),G;s	G,F;k	aa;A(t),H;O(H)
A	m+0(FP),E
C	40(E),H;M	H,a7;A	32(E),G;A	·_consts+1592(SB),F;C	36a,K;J	K,F,F;D	F,F;C	c,(G)(F);A	K,H;a5:A	·_consts+1600(SB),F;J	H,F,F;D	F,F;C(G)(F),F;T	F,a6;u	56(E),(G,K);s	K,F;AA	a9;J	F<<4,G,F;u(F),(F,t);A	Ty15(SB),G;s	G,F;k	a8;A(t),H;O(H)
A	m+0(FP),E
C	40(E),H;M	H,a7;A	32(E),G;A	·_consts+1600(SB),F;C	36a,K;J	K,F,F;D	F,F;C	c,(G)(F);A	K,H;a6:AF$12,H;k	a2;C	80(E),H;J$32,H,H;C	H,80(E);A$1,E
C E,r0+8(FP)
Y(Z)
a7:A	c,E
C E,r0+8(FP)
Y(Z)
a8:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);AU$0

TEXT ·Fn33800(SB),$16-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;D	F,F;C(G)(F),K;Q$0,K;AZ	a9;D	H,K;C(G)(K),K;A$25880872,N;Q	N,K;k	a8;M	I,a1;J$60,H,I;D	I,I;d(G)(I),I;M	I,a0;J$12,H,H;D	H,H;C(G)(H),H;J$88,H,H;R	a2;a0:J$20,H,H;R	a2;a1:Q$1,I;k	a7;J$20,H,H;a2:J$4,H,I;D	I,I;d(G)(I),I;T	I,a6;Q$1,I;n	a4;Q$2,I;n	a3;O Hp24(SB);R	ab;a3:J$28,H,H;D	H,H;C(G)(H),H;J$4,H,H;D	H,H;C(G)(H),H;M	H,a5;A$9844351,H;R	a5;a4:J$19,H,H;a5:D	H,I;d(G)(I),I;Q$0,I;A$8476035,I;v	NE,H,I,H;R	aa;a6:A	c,H;R	aa;a7:A$1,H;C	H,(G)(F);A	c,H;R	aa;a8:A$16,H;C	H,(G)(F);A	c,E
C E,r0+24(FP)
Y(Z)
a9:A	c,H;aa:A	H,E
C E,r0+24(FP)
Y(Z)
ab:R	ab

TEXT ·Fn33873(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;C	80(E),N;W$80,N,P;C	P,80(E);D	G,G;C(K)(G),P;Q$0,P;AT	a0;A	c,H;R	ah;a0:T	H,ag;M	I,a1;M	F,ag;a1:D	H,P;C(K)(P),P;A$25880872,U;Q	U,P;n	a2;A$16,H;C	H,(K)(G);A	c,H;R	ah;a2:
A	E,m+0(FP)
C	N,60a;A	G,96a;W$68,N,P;D	P,P;C	I,(K)(P);W$64,N,I;C	I,72a;W$60,N,U;D	U,U;A$8,j;AJ	j,(K)(U);D	I,j;A$26254004,V;C	V,(K)(j);W$68,N,j;D	j,j;C(K)(j),j;M	j,a3;A$2,F;AJ	F,(K)(U);R	ac;a3:AF$1,F;Ar	a7;AC	EQ,V;AQ$31,F,$1,f;Q$0,f;AC	EQ,X;AH	V,X;k	a7;AF$1,F;T	f,a4;k	a6;a4:n	a5;A$8,V;R	a9;a5:
C	H,l0+8(FP)
A	P,88a;C	f,76a;A	U,80a;C	j,68a;A	j,H;A E,8a;C H,16a;O ·gcasmFwdFn35766(SB);C 24a,E
A	m+0(FP),I
A	32(I),K;A	80a,F;AD(K)(F),G
C	l0+8(FP),H
C	72a,I;C	60a,N;A	88a,P;A	F,U;C	68a,j;D	76a,f;A	E,F;A	G,V
A	m+0(FP),E
A	96a,G;R	a9;a6:J	F<<1,j,V;D	V,V;AD(K)(V),V;T	V,a8;a7:A$1,F;AJ	F,(K)(U);W$52,N,F;D	F,F;A	c,(K)(F);R	ac;a8:A$8,V;a9:Q$1023,F;AZ	aa;w$31,V,V;AE	F<<5,V,V;Q$0,f;R	ab;aa:W$56,N,X;D	X,X;C	F,(K)(X);AE$-32,V,V;Q$0,f;ab:AC	NE,f;W$48,N,X;D	X,X;C	j,(K)(X);AJ	V,(K)(U);W$52,N,U;D	U,U;J	F,f,F;C	F,(K)(U);ac:C(K)(P),F;W$72,N,G;D	G,G;C	F,(K)(G);A E,8a;S(H,I),16a;O ·gcasmFwdFn33408(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ae;C	E,64a;M	E,ad;A	32(F),I;A	96a,G;A$7,K;C	K,(I)(G);ad:A	F,E;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn35521(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;T	F,af;ae:A	c,E
C E,r0+24(FP)
Y(Z)
af:A	I,E;C	60a,N;C	64a,H;R	ah;ag:A$1,H;C	H,(K)(G);A	c,H;ah:C	N,80(E);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn34228(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
r(E),AO;Q$0,F;AT	a5;A	32(E),G;J$16,H,K;D	K,K;C(G)(K),N;AB$2147483647,N,P;Q	P,F;AP	a4;J	N,F,N;C	N,(G)(K);J$8,H,K;D	K,K;C(G)(K),K;J$12,H,N;D	N,N;C(G)(N),P;W	P,K,K;Q	K,F;AT	a0;J$20,H,U;D	U,U;A$1,j;r	j,(G)(U);Q$0,K;AT	a2;A	K,F;a0:J$4,H,K;D	K,K;C(G)(K),K;J	P,K,H;Q	H,I;n	a3;T	F,a1;A	G,80a;A	N,72a;C	F,68a;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	68a,F;A	80a,G;A	72a,N;a1:C(G)(N),P;R	a3;a2:A	K,F;a3:J	P,F,E;C	E,(G)(N);R	a5;a4:J$20,H,E;D	E,E;A$1,H;r	H,(G)(E);A$2147483647,E;C	E,(G)(K)
Y(Z)
a5:
Y(Z)

TEXT ·Fn34230(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;Q$80,I;AT	a3;A	32(E),F;Q$107,I;Aa	a2;Q$125,I;Aa	a1;J$2,H,G;D	G,G;d(F)(G),G;J$1,H,K;D	K,K;d(F)(K),K;D	H,N;d(F)(N),N;Q$126,I;k	a0;Av$16,N,$8,H;AE	K<<8,H,H;AE	G,H,E
C E,r0+16(FP)
Y(Z)
a0:J$3,H,H;D	H,H;d(F)(H),H;Av$24,N,$8,I;AE	K<<16,I,I;AE	G<<8,I,I;AE	H,I,E
C E,r0+16(FP)
Y(Z)
a1:J$1,H,G;D	G,G;d(F)(G),G;D	H,H;d(F)(H),H;Ah$16,I,I;AE	H<<8,I,H;AE	G,H,H;W$7077888,H,E
C E,r0+16(FP)
Y(Z)
a2:D	H,H;d(F)(H),H;AE	I<<8,H,H;A$20736,I;W	I,H,E
C E,r0+16(FP)
Y(Z)
a3:W$16,I,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn34315(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	ab;a0:A	32(E),K;W$32,G,G;C	G,80(E);D	F,G;C(K)(G),K;Q$0,K;AT	a1;A	c,H;R	a7;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
A	G,80a;A$64,H;A E,8a;C H,16a;O ·gcasmFwdFn34278(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a5;M	E,a2;A	32(I),H;A	80a,F;A$7,G;C	G,(H)(F);A	c,H;R	a8;a2:A	E,H;A	I,E
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn35514(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a5;A	32(F),G;A	80a,K;C(G)(K),N;Q$0,N;AZ	a3;C	E,76a
C	l0+8(FP),G
J$4,G,H;C	H,72a;A	E,I;A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn35887(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a5;AL$31,E,a4;A	32(F),G;C	76a,E;a3:D	E,K;C(G)(K),K;J$4,K,K;D	K,K;C(G)(K),G;u	56(F),(K,N);s	N,G;AA	aa;J	G<<4,K,G;u(G),(G,t);A	Ty4(SB),H;s	H,G;k	a9;A(t),I;A	E,H;A	F,E;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a5;A	c,H;R	a8;a4:A	F,E;C	72a,H;C	76a,I;A$22272,F
C	l2+16(FP),G
A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn35890(SB)
A	m+0(FP),K
C	40(K),N;T	N,a6;a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:A	32(K),H;A	80a,I;C(H)(I),H;Q$0,H;AC	LE,H;A	K,E;a7:A	E,I;a8:C	80(I),F;J$32,F,F;C	F,80(I);A	H,E
C E,r0+24(FP)
Y(Z)
a9:A	G,E;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn34334(SB),$64-12
L
A m+0(FP),E
A	32(E),I;A	·_consts+1608(SB),F;C(I)(F),H;T	H,a0;A E,8a;C H,16a;O ·gcasmFwdFn34493(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),I;a0:A	·_consts+1616(SB),F;C	c,(I)(F);A	·_consts+1608(SB),F;C	c,(I)(F);A	·_consts+1624(SB),F;C(I)(F),H;T	H,a1;A E,8a;C H,16a;O ·gcasmFwdFn34493(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),I;a1:A	·_consts+1632(SB),F;C	c,(I)(F);A	·_consts+1624(SB),F;C	c,(I)(F);A	·_consts+1640(SB),F;C(I)(F),H;T	H,a2;A E,8a;C H,16a;O ·gcasmFwdFn34493(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),I;a2:A	·_consts+1648(SB),F;C	c,(I)(F);A	·_consts+1640(SB),F;C	c,(I)(F);A	·_consts+1656(SB),F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn35245(SB)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),H;A	·_consts+1656(SB),I;C	c,(H)(I);A$1,E
C E,r0+8(FP)
Y(Z)
a3:A	c,E
C E,r0+8(FP)
Y(Z)

TEXT ·Fn3443(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;A	c,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I
C	l0+8(FP),F
J$28,F,G;D	G,G;C(I)(G),G;T	G,a0;A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;M	H,a4
Y(Z)
a0:J$16,F,F;D	F,F;C(I)(F),I;C	I,68a;W$40,I,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),G;C	68a,K;W$32,K,N;D	N,N;C(G)(N),N;T	N,a3;W$16,K,E;D	E,E;d(G)(E),H;T	H,a2;W$24,K,H;D	H,H;C(G)(H),H;W$20,K,I;D	I,I;C(G)(I),I;C(G)(E),E
C	l1+12(FP),F
J$8,F,K;D	K,K;C	E,(G)(K);J$4,F,K;D	K,K;C	I,(G)(K);D	F,I;C	H,(G)(I);AH$65280,E;n	a1;D	H,E;C(G)(E),H;J$1,H,H;C	H,(G)(E);a1:
Y(Z)
a2:
C	l1+12(FP),E
J$8,E,E;D	E,E;A$1,H;C	H,(G)(E)
Y(Z)
a3:A	c,H;A$8641601,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;T	G,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn34466(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;D	H,F;r(I)(F),F;A	F,G;W$48,G,K;w$255,K,K;Q$9,K;AP	a3;J$1,H,G;D	G,G;r(I)(G),G;W$58,G,K;w$255,K,K;Q$246,K;AA	a0;A	c,H;R	a7;a0:J$2,H,K;D	K,K;r(I)(K),K;W$58,K,N;w$255,N,N;Q$246,N;AA	a1;A	c,H;R	a7;a1:J$3,H,H;D	H,H;d(I)(H),H;T	H,a2;A	c,H;R	a7;a2:SBFIZ$1,F,$8,H;J	H<<2,H,H;J	G,H,H;J	H,H,H;J	H<<2,H,H;J	K,H,H;A$5327,I;W	I,H,E
C E,r0+16(FP)
Y(Z)
a3:W$65,G,F;Q$25,F;Aa	a4;A	c,H;R	a7;a4:J$1,H,F;D	F,F;r(I)(F),F;W$65,F,K;Q$25,K;Aa	a5;A	c,H;R	a7;a5:J$2,H,H;D	H,H;d(I)(H),H;T	H,a6;A	c,H;R	a7;a6:A$26,H;An	H,F,G,H;W$754,H,H;a7:A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn34580(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;AI$31,H,a0;A	c,H;R	a2;a0:Q$255,H;Aa	a3;A$8206,I;W	I,H,I;Q$27,I;Aa	a1;A	c,H;R	a2;a1:A$8232,I;W	I,H,H;AF$24,H;AC	LO,H;a2:A	H,E
C E,r0+16(FP)
Y(Z)
a3:A	32(E),I;A	·_consts+1568(SB),F;J	F,H,H;D	H,H;d(I)(H),H;AQ$2,H,$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn34753(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;J$72,H,N;D	N,N;d(K)(N),N;T	N,a3;J$12,H,N;D	N,N;AD(K)(N),N;A	N,P;AI$0,P,a0;J$4,I,F;D	F,F;AD(K)(F),F;AL$0,F,a1;R	a3;a0:J$4,I,P;D	P,P;AD(K)(P),P;AL$0,P,a3;J$16,H,U;D	U,U;C(K)(U),U;J$8,I,j;D	j,j;C(K)(j),j;AJ	N,V;AQ$5,V,$27,f;AJ	P,P;AQ$5,P,$27,X;Q$0,V;v	LT,U,f,U;Q$0,P;v	LT,j,X,j;Q	U,j;k	a3
C	H,l0+8(FP)
J$16,I,G;D	G,G;C(K)(G),G;w$2,P,P;J$24,H,j;D	j,j;C(K)(j),K;w$2,N,N;J	U,U,F;J$6,I,U;J$14,H,j;Q$0,P;v	NE,U,G,I;Q$0,N;v	NE,j,K,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E;M	E,a2
A	m+0(FP),E
C	l0+8(FP),H
C	l3+20(FP),G
a1:J$8,H,I;A	G,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn35527(SB);C 24a,E
A	m+0(FP),F
C	40(F),F;M	F,a4
C	l3+20(FP),E
C E,r0+24(FP)
Y(Z)
a2:
A	m+0(FP),E
C	l3+20(FP),G
a3:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn35503(SB)
A	m+0(FP),I
C	40(I),I;T	I,a5;a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:
C	l3+20(FP),E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn34889(SB),$48-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;M	H,a0;A	c,H;R	a9;a0:
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
A	32(E),K;D	H,N;C(K)(N),N;Q	N,H;n	a2;M	N,a1;A	c,H;R	a9;a1:D	N,P;C(K)(P),K;Q	N,K;n	a2;A	c,H;R	a9;a2:
A	E,m+0(FP)
C	H,l0+8(FP)
A E,8a;C H,16a;O ·gcasmFwdFn34888(SB)
A	m+0(FP),I
C	40(I),F;M	F,aa
C	l1+12(FP),E
AI$31,E,a3;A	c,H;R	a9;a3:A	32(I),H
C	l0+8(FP),I
J$220,I,F;D	F,F;C(H)(F),F;Q	F,E;Ar	a4;A	c,H;R	a9;a4:J$224,I,I;D	I,I;C(H)(I),I;Ah$2,E,F;J	F<<1,F,F;J	I,F,F;D	F,G;C(H)(G),G
C	l2+16(FP),K
T	K,a5;D	K,K;w$2147483647,G,N;C	N,(H)(K);a5:
C	l3+20(FP),K
T	K,a8;T	E,a6;J$4,F,I;D	I,I;C(H)(I),I;W$8,F,F;D	F,F;C(H)(F),F;W	F,I,I;R	a7;a6:J$4,I,F;D	F,F;C(H)(F),I;a7:D	K,F;C	I,(H)(F);a8:AQ$31,G,$1,H;a9:A	H,E
C E,r0+24(FP)
Y(Z)
aa:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn34989(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$16,H,F;D	F,F;C(I)(F),F;J$8,H,G;D	G,G;C	F,(I)(G);J$12,H,K;D	K,K;C(I)(K),K;Q	F,K;Ar	a0;A$65535,U;R	a1;a0:W$1,F,N;C	N,(I)(G);J$20,H,H;D	H,H;C(I)(H),H;J	N<<1,H,P;D	P,P;AD(I)(P),P;A	P,U;Q	N,K;AV	a1;w$64512,P,K;A$56320,N;Q	N,K;k	a1;J	F<<1,H,H;W$4,H,H;D	H,H;AD(I)(H),H;w$64512,H,K;A$55296,N;Q	N,K;k	a1;W$2,F,F;C	F,(I)(G);J	H<<10,U,H;A$56613888,I;W	I,H,U;a1:A	U,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn35342(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;A$45,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;D	E,K;d(G)(K),K;Q$45,K;n	a0;A	c,E;a0:T	E,a1
C	l0+8(FP),H
R	a7;a1:
C	l0+8(FP),E
a2:C	E,60a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;Q$2,E;n	a3;A	c,H;R	a5;a3:
A	m+0(FP),H
A	32(H),H;C	60a,I;D	I,F;r(H)(F),F;A$223,G;w	G,F,F;W$65,F,F;w$255,F,F;Q$26,F;AA	a4;J$1,I,F;D	F,F;d(H)(F),H;W$48,H,H;w$255,H,H;Q$10,H;v	LO,I,c,H;R	a5;a4:A	c,H;a5:A	H,E
C E,r0+16(FP)
Y(Z)
a6:C	68a,H;a7:W	H,E,K;AI$31,K,a8;C	E,56a;C	H,64a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),G;C	64a,H;A	I,F;A	E,K;C	56a,E;a8:Q$2,K;k	a9;D	H,K;r(G)(K),K;A$223,N;w	N,K,K;W$65,K,K;w$255,K,K;Q$26,K;AA	a9;J$1,H,K;D	K,K;d(G)(K),G;W$48,G,G;w$255,G,G;Q$10,G;Aj	a5;a9:J$1,E,H;C	H,68a;A	F,E;A$45,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;D	E,K;d(G)(K),K;Q$45,K;n	aa;A	c,E;aa:M	E,a6;C	68a,E;R	a2

TEXT ·Fn35395(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),I;C	96(E),F;W	F,I,F;Q$65536,F;AV	a0;O Hp24(SB);R	an;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),F;W$32,I,I;C	I,80(E);D	H,I;A$26253436,G;C	G,(F)(I);A	·_consts+1664(SB),I;C(F)(I),H;C	H,76a;A E,8a;C H,16a;O ·gcasmFwdFn35364(SB)
A	m+0(FP),E
C	40(E),I;M	I,ak;R	a2;a1:A	F,E;a2:
C	l0+8(FP),H
A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn35392(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ak;M	E,a1;A	32(F),I;C	76a,G;D	G,K;C(I)(K),K;AH$15,K;k	a3;A	c,N;A	c,E;R	a8;a3:A	·_consts+1160(SB),N;C(I)(N),N;A$28255056,P;Q	P,N;n	a4;C	K,68a;A	F,E;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),I;A	E,F;C	76a,G;C	68a,K;a4:A	·_consts+1168(SB),N;C(I)(N),N;J$4,G,P;D	P,P;C(I)(P),P;w$1073741823,P,U;Q	U,N;k	aa;w$3,K,N;Q$1,N;k	a5;J$20,G,N;D	N,N;C(I)(N),U;M	U,a9;a5:AI$7,K,a6;A	·_consts+1176(SB),N;J$16,G,U;C	U,(I)(N);a6:Ah$29,K,N;w	P<<1,N,N;As$31,N,$1,N;J$12,G,P;D	P,P;C(I)(P),P;J$16,G,U;D	U,U;C(I)(U),U;D	P,j;C	U,(I)(j);w$2147483647,N,N;A$28255128,j;Q	j,U;k	a7;AH$15,K;A$28255056,E;R	a8;a7:W$4,U,U;D	U,U;C	P,(I)(U);AH$15,K;A$28255056,E;a8:J$4,G,G;D	G,G;C	N,(I)(G);n	aa;AI$7,K,aa;J$80,E,G;D	G,G;C	c,(I)(G);R	aa;a9:W$1,U,G;C	G,(I)(N);aa:A	·_consts+1664(SB),G;C(I)(G),H;C	H,72a;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn35364(SB)
A	m+0(FP),E
C	40(E),I;M	I,ak
C	l0+8(FP),H
A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn35392(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,ak;A	32(E),I;C	72a,F;D	F,G;C(I)(G),G;AH$15,G;k	ab;A	c,K;A	c,H;R	ag;ab:A	·_consts+1160(SB),K;C(I)(K),K;A$28255056,N;Q	N,K;n	ac;C	G,64a;A E,8a;O ·gcasmFwdFn37797(SB)
A	m+0(FP),E
A	32(E),I;C	72a,F;C	64a,G;ac:A	·_consts+1168(SB),K;C(I)(K),K;J$4,F,N;D	N,N;C(I)(N),N;w$1073741823,N,P;Q	P,K;k	ai;w$3,G,K;Q$1,K;k	ad;J$20,F,K;D	K,K;C(I)(K),P;M	P,ah;ad:AI$7,G,ae;A	·_consts+1176(SB),K;J$16,F,P;C	P,(I)(K);ae:Ah$29,G,K;w	N<<1,K,K;As$31,K,$1,K;J$12,F,N;D	N,N;C(I)(N),N;J$16,F,P;D	P,P;C(I)(P),P;D	N,U;C	P,(I)(U);w$2147483647,K,K;A$28255128,U;Q	U,P;k	af;AH$15,G;A$28255056,H;R	ag;af:W$4,P,P;D	P,P;C	N,(I)(P);AH$15,G;A$28255056,H;ag:J$4,F,F;D	F,F;C	K,(I)(F);n	ai;AI$7,G,ai;J$80,H,F;D	F,F;C	c,(I)(F);R	ai;ah:W$1,P,F;C	F,(I)(K);ai:
C	l0+8(FP),F
J$4,F,F;D	F,F;A	F,80a;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn35245(SB)
A	m+0(FP),E
C	40(E),I;M	I,ak;A	32(E),F;A	80a,G;C	c,(F)(G)
C	l0+8(FP),G
J$40,G,K;D	K,K;C(F)(K),H;T	H,aj;D	H,N;C(F)(N),N;J$4,N,N;D	N,N;C(F)(N),F;u	56(E),(N,P);s	P,F;AA	am;J	F<<4,N,F;u(F),(F,t);A	Ty4(SB),N;s	N,F;k	al;A	K,80a;A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;M	F,ak;A	32(I),F;A	I,E
C	l0+8(FP),G
A	80a,K;aj:C	c,(F)(K);C	80(E),H;J$32,H,H;C	H,80(E);A	G,E
C E,r0+16(FP)
Y(Z)
ak:A	c,E
C E,r0+16(FP)
Y(Z)
al:A	F,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);am:O	Tbnd(SB);an:R	an

TEXT ·Fn35470(SB),$80-12
L
A m+0(FP),E
A	32(E),I;A$-564,H;R	a1;a0:J$12,H,H;a1:A	·_consts+1672(SB),F;J	H,F,F;D	F,F;C(I)(F),F;T	F,a2;C	H,68a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),I;C	68a,H;a2:A	·_consts+1672(SB),F;J	H,F,F;D	F,F;A	c,(I)(F);AF$12,H;k	a0;A$-304,H;R	a5;a3:A	c,E
C E,r0+8(FP)
Y(Z)
a4:J$4,H,H;a5:A	·_consts+1680(SB),F;J	H,F,F;D	F,F;C(I)(F),F;T	F,a6;C	H,64a;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn35414(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn33742(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),I;C	64a,H;a6:A	·_consts+1680(SB),F;J	H,F,F;D	F,F;C	c,(I)(F);AF$4,H;k	a4;A$-108,H;R	a8;a7:J$4,G,H;a8:C	H,60a;A	·_consts+1688(SB),F;J	H,F,F;D	F,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),I;A	·_consts+1688(SB),F;C	60a,G;J	G,F,F;D	F,F;C	c,(I)(F);AF$4,G;k	a7;A$1,E
C E,r0+8(FP)
Y(Z)

TEXT ·Fn35577(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),j;D	H,V;C(j)(V),V;D	I,f;C(j)(f),f;Q	V,f;n	ac;M	V,a0;A	c,H;R	ab;a0:M	f,a1;A	c,H;R	ab;a1:J$4,V,X;D	X,X;AJ(j)(X),g;J$4,f,l;D	l,l;AD(j)(l),l;A	l,y;AI$0,y,a2;MVN	g,H;w$1,H,H;R	aa;a2:J$8,V,y;D	y,y;C(j)(y),AG;AQ$5,g,$27,AN;J$16,f,AY;D	AY,AY;C(j)(AY),AY;J$8,f,Af;D	Af,Af;C(j)(Af),Af;C	80(E),AK;W$16,AK,Ac;J$6,f,f;AJ	l,l;w$2,l,AS;AQ$5,l,$27,Aq;C	Ac,80(E);AD(j)(X),X;Q$0,g;v	LT,AG,AN,g;Q$0,AS;v	NE,f,AY,f;Q$0,l;v	LT,Af,Aq,l;A	X,AG;AI$0,AG,a3;A$255,H;R	a9;a3:C(j)(y),y;J$16,V,AG;D	AG,AG;C(j)(AG),AG;J$6,V,V;AJ	X,X;AQ$5,X,$27,AN;w$2,X,AY;Q$0,X;v	LT,y,AN,X;Q$0,X;v	LE,X,c,y;W	y,X,X;Q	X,g;v	LT,g,X,X;Q$0,AY;v	NE,V,AG,V;J	y<<1,V,H;T	f,a4;C	l,V;w	V->31,l,V;R	a5;a4:A	c,V;a5:J	V<<1,f,F;Q$0,l;v	GT,l,c,V;Q$0,g;v	GE,X,c,I;Q$0,f;v	NE,V,c,G;Q	H,F;k	a6;Q	I,G;n	a7;W	G,I,H;AQ$24,H,$8,H;AE$1,H,H;R	a9;a6:
A	E,m+0(FP)
C	AK,100a;W$4,AK,V;D	V,V;C	c,(j)(V);W$4,AK,U;A$65536,K;A	c,N;A	c,P;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;O ·gcasmFwdFn35747(SB);C 48a,E;M	E,a8
A	m+0(FP),E
C	100a,AK;a7:A	c,H;R	a9;a8:AQ$24,E,$8,I;AE$1,I,H
A	m+0(FP),E
C	100a,AK;a9:C	AK,80(E);r	H,H;aa:Q$0,H;AC	EQ,H;ab:A	H,E
C E,r0+16(FP)
Y(Z)
ac:A$1,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn35641(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;T	H,a5
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),I;J$4,H,F;D	F,F;C(I)(F),F;T	F,a2;C	F,44a;A$28252868,H;A E,8a;C H,16a;O ·gcasmFwdFn35368(SB)
A	m+0(FP),E
C	40(E),I;M	I,a0;A	32(E),I;C	44a,F;R	a1;a0:
Y(Z)
a1:J$64,F,G;D	G,G;C(I)(G),K;W$1,K,K;C	K,(I)(G);J$8,F,F;D	F,F;C(I)(F),F;M	F,a1;A	·_consts+1696(SB),F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn37808(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
a2:J$8,H,F;D	F,F;C(I)(F),F;T	F,a3;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;M	I,a0;A	32(E),I
C	l0+8(FP),H
a3:J$16,H,F;D	F,F;C(I)(F),G;T	G,a4;J$20,H,K;Q	K,G;n	a4;A	F,48a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),E
C	40(E),I;M	I,a0;A	32(E),I
C	l0+8(FP),H
A	48a,F;a4:J$84,H,G;D	G,G;C	c,(I)(G);C	c,(I)(F);J$96,H,F;D	F,F;C(I)(F),F;A$19700503,G;Q	G,F;k	a5;J$100,H,F;D	F,F;C(I)(F),I;A$19641227,F;Q	F,I;k	a5;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),I;M	I,a0;a5:
Y(Z)

TEXT ·Fn35672(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;W$32,G,K;C	K,80(E);D	H,H;C(F)(H),H;D	H,N;C(F)(N),N;W$4,G,P;D	P,P;C	N,(F)(P);D	I,I;C(F)(I),I;D	I,P;C(F)(P),P;W$8,G,U;D	U,U;C	P,(F)(U);J$4,I,I;D	I,I;J$4,H,H;D	H,H;W$20,G,U;D	U,U;W$24,G,j;D	j,j;W$20,G,V;D	V,V;W$24,G,f;D	f,f;C(F)(I),I;C(F)(H),H;C	N,(F)(U);C	P,(F)(j);C(F)(V),N;C(F)(f),P;Q	N,P;k	a0;A$1,N;R	a7;a0:M	N,a1;A	c,N;R	a7;a1:M	P,a2;A	c,N;R	a7;a2:D	N,U;d(F)(U),U;M	U,a3;A	c,U;R	a6;a3:J$1,N,N;R	a5;a4:J$1,N,N;a5:D	P,j;d(F)(j),j;w$255,U,V;Q	V,j;k	a6;D	N,U;d(F)(U),U;J$1,P,P;M	U,a4;A	c,U;a6:D	P,N;d(F)(N),N;w$255,U,P;Q	P,N;AC	EQ,N;a7:T	N,ac;W$16,G,N;D	N,N;C	I,(F)(N);W$12,G,N;D	N,N;C	H,(F)(N);W$28,G,N;D	N,N;C	H,(F)(N);D	K,H;C	I,(F)(H);W$28,G,H;D	H,H;C(F)(H),H;Q	I,H;n	ab;T	H,aa;T	I,a9;D	H,K;d(F)(K),K;T	K,a8;J$1,H,H;R	ah;a8:A	c,H;R	af;a9:A	c,H;R	ae;aa:A	c,H;R	ae;ab:A$1,H;R	ae;ac:A	c,H;ad:C	G,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
ae:Q$0,H;AC	NE,H;R	ad;af:D	I,I;d(F)(I),I;w$255,H,F;Q	F,I;AC	EQ,H;R	ae;ag:J$1,H,H;ah:D	I,N;d(F)(N),N;w$255,K,P;Q	P,N;k	ai;D	H,K;d(F)(K),K;J$1,I,I;M	K,ag;A	c,H;R	af;ai:A	K,H;R	af

TEXT ·Fn3577(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),I;C	I,80a;W$16,I,I;C	I,80(E);A	c,H;A E,8a;C H,16a;O ·gcasmFwdFn3096(SB)
A	m+0(FP),E
C	40(E),I;M	I,a5;A	32(E),G
C	l0+8(FP),K
J$28,K,N;D	N,N;C(G)(N),N;Q$1,N;k	a3;J$56,K,N;D	N,N;d(G)(N),N;J$48,K,H;Q$4,N;k	a0;D	H,H;A(G)(H),H;C	80a,I;W$8,I,F;D	F,F;A	H,(G)(F);R	a1;a0:C	H,84a;C	80a,G;W$8,G,I;A$1,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a5;T	E,a2;A	32(G),E;C	80a,I;A	E,H;A	G,E;A	H,G;a1:
C	l1+12(FP),H
J$8,H,F;D	F,F;A$4,K;C	K,(G)(F);D	H,H;A	c,(G)(H);R	a7;a2:A	G,E;A$9,H;A$1,I;C	84a,F;R	a4;a3:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5;A$1,H;A	c,I;A	c,F;a4:A	c,G;A	F,K;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),P;T	P,a6;a5:
Y(Z)
a6:A	N,E;C	80a,I;a7:C	I,80(E)
Y(Z)

TEXT ·Fn35796(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
A l1+16(FP),I
A	32(E),F;J$32,H,G;D	G,G;A	G,80a;A(F)(G),K;s	K,I;AV	a0;A$-1,F;R	a2;a0:J$28,H,N;D	N,N;C(F)(N),N;J	N,K,N;s	N,I;Ar	a1;A$-1,F;R	a2;a1:W	K,I,K;J$40,H,N;D	N,N;C	K,(F)(N);J$48,H,N;D	N,N;C(F)(N),N;J	K<<1,N,K;D	K,K;AD(F)(K),F;w$63488,F,K;A$55296,N;Q	N,K;k	a8;a2:
A	E,m+0(FP)
C	H,l0+8(FP)
A	I,l1+16(FP)
C	F,76a;A E,8a;C H,16a;A I,24a;O ·gcasmFwdFn35793(SB)
A	m+0(FP),E
C	40(E),F;M	F,a6;A	32(E),I;A	80a,F;A(I)(F),F
A	l1+16(FP),G
s	F,G;AV	a3;C	76a,F;R	a8;a3:
C	l0+8(FP),H
J$40,H,F;D	F,F;C(I)(F),F;J$44,H,G;D	G,G;C(I)(G),G;Q	F,G;AZ	a4;C	76a,F;R	a8;a4:J$48,H,G;D	G,G;C(I)(G),G;J	F<<1,G,F;D	F,F;AD(I)(F),I;w$63488,I,F;A$55296,G;Q	G,F;n	a5;A	I,F;R	a8;a5:A E,8a;C H,16a;O ·gcasmFwdFn35795(SB);C 24a,E
A	m+0(FP),I
C	40(I),I;T	I,a7;a6:A	c,E
C E,r0+24(FP)
Y(Z)
a7:A	E,F;a8:A	F,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn35874(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;Ar	a0
A	E,m+0(FP)
C	H,l0+8(FP)
A	32(E),G;W$32,F,F;C	F,80(E);D	H,F;A$26276404,K;C	K,(G)(F);J$16,H,F;D	F,F;C(G)(F),K;T	K,a2;J$4,H,K;D	K,K;C(G)(K),N;Q$0,N;AT	a2;A	F,64a;A	K,56a;A	c,I;A	c,P;R	a5;a0:O Hp24(SB);a1:AU$0;R	a1;a2:J$4,H,I;D	I,I;C	c,(G)(I);J$12,H,I;D	I,I;A	I,64a;C(G)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),H;A	64a,F;C	c,(H)(F);C	80(I),H;J$32,H,H;C	H,80(I)
C	l0+8(FP),E
C E,r0+16(FP)
Y(Z)
a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:J$4,I,I;a5:J$12,H,U;D	U,U;C(G)(U),U;J	U,I,U;D	U,U;C(G)(U),U;T	U,a6;C(G)(F),G;u	56(E),(N,j);s	j,G;AA	a8;J	G<<4,N,G;u(G),(G,t);A	Ty4(SB),N;s	N,G;k	a7;C	I,52a;C	P,48a;A(t),I;A	U,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a3;A	32(E),G;A	56a,F;C(G)(F),N
C	l0+8(FP),H
C	52a,I;A	64a,F;A	56a,K;C	48a,P;a6:J$1,P,P;Q	P,N;AZ	a4;R	a2;a7:A	G,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);AU$0

TEXT ·Fn35967(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;D	H,G;C(F)(G),G;J$36,G,G;D	G,G;C(F)(G),G;T	G,a0
A	E,m+0(FP)
C	I,l1+12(FP)
R	a2;a0:A	c,E
C E,r0+16(FP)
Y(Z)
a1:A	F,E;A	G,F;A	K,G;a2:C	G,80a;J$36,G,G;D	G,G;C(F)(G),G;C	G,76a;J$4,G,K;D	K,K;A	K,112a;C(F)(K),H;J$12,G,G;D	G,G;C(F)(G),I;A E,8a;S(H,I),16a;O ·gcasmFwdFn35981(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ac;A	32(F),G
C	l1+12(FP),H
T	H,ab;C	E,60a;R	a4;a3:A	N,H;a4:C	H,92a;J$4,H,K;D	K,K;A	K,104a;C(G)(K),K;J$12,H,N;D	N,N;C(G)(N),I;A	F,E;A	K,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn35981(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ac;A	32(F),G;C	60a,K;Q	K,E;n	a5;C	76a,K;C	92a,P;R	aa;a5:A	112a,K;C(G)(K),H;A	104a,K;C(G)(K),I;A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,a6;C	76a,K;C	92a,P;R	aa;a6:C	76a,K;J$8,K,N;D	N,N;C(G)(N),N;M	N,a7;C	92a,P;R	aa;a7:C	92a,P;J$8,P,U;D	U,U;C(G)(U),U;T	U,aa;D	U,I;d(G)(I),I;T	I,a8;J$1,U,U;R	af;a8:A	c,E;a9:C	N,72a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,96a
A	m+0(FP),E
A	32(E),I;C	72a,F;D	F,F;d(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	96a,I;Q	I,E;n	ad
A	m+0(FP),E
A	32(E),G;A	E,F;C	76a,K;C	92a,P;aa:D	P,N;C(G)(N),N;M	N,a3
C	l1+12(FP),H
ab:C	80a,K;J$44,K,K;D	K,K;C(G)(K),K;M	K,a1;R	a0;ac:A	c,E
C E,r0+16(FP)
Y(Z)
ad:C	80a,E
C E,r0+16(FP)
Y(Z)
ae:J$1,U,U;af:D	N,j;d(G)(j),j;T	j,ai;Q	j,I;n	ag;C	N,88a;C	j,64a;C	U,68a;C	I,84a;A	F,E;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	E,100a
A	m+0(FP),E
C	64a,H;A E,8a;C H,16a;O ·gcasmFwdFn37838(SB);C 24a,E;C	100a,I;Q	I,E;k	ah
A	m+0(FP),E
A	32(E),G;A	E,F;C	76a,K;C	88a,N;C	92a,P;C	68a,U;ag:D	U,I;d(G)(I),I;J$1,N,N;M	I,ae;A	c,E;R	a9;ah:
A	m+0(FP),F
C	84a,E;C	88a,N;R	a9;ai:A	I,E;R	a9

TEXT ·Fn35974(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;T	I,a4;A	32(E),K;D	I,N;C(K)(N),N;T	N,a3;T	F,a2;D	F,H;C(K)(H),I;AF$1,I;Ar	a0;J$1,I,F;J	F<<2,N,F;D	F,F;C(K)(F),F;Q$0,F;A$-1,F;CSINC	EQ,F,I,I;A	c,E;R	a1;a0:A$-1,I;A$-1,E;a1:C	I,(K)(H)
C E,r0+24(FP)
Y(Z)
a2:A$9260493,H;A$9121030,I;A$1083,F;A$8867640,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;M	K,a5;O Hp24(SB);R	a8;a3:A$9260506,H;A$9121030,I;A$1082,F;A$8867640,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;M	K,a5;O Hp24(SB);R	a7;a4:A$9260507,H;A$9121030,I;A$1081,F;A$8867640,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn37790(SB)
A	m+0(FP),K
C	40(K),K;M	K,a5;O Hp24(SB);R	a6;a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:R	a6;a7:R	a7;a8:R	a8

TEXT ·Fn35976(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;D	I,I;A	I,80a;C(G)(I),G;M	G,a0;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;J$11,E,H
A	m+0(FP),E
A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn36085(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a1;A	32(I),F;A	80a,G;C	E,(F)(G);T	E,a3;A	·_consts+1704(SB),K;C(F)(K),K;J$7,E,N;D	N,N;C	K,(F)(N);A	·_consts+1712(SB),K;A(F)(K),K;D	E,N;A	K,(F)(N);R	a5;a0:C	G,72a;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,64a
A	m+0(FP),E
C	l2+16(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	64a,I;J	I,E,I;J$2,I,I
A	m+0(FP),E
C	72a,H;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn36089(SB);C 32a,E
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:A	c,E
C E,r0+24(FP)
Y(Z)
a2:A	32(I),F;A	80a,G;C	E,(F)(G);M	E,a4;a3:
C	l0+8(FP),H
J$4,H,H;D	H,H;A$-10,I;C	I,(F)(H);A$-1,E
C E,r0+24(FP)
Y(Z)
a4:C	E,76a;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;C	76a,G;J	G,E,G;D	G,G;A$10,K;AJ	K,(F)(G);A	80a,G;a5:C(F)(G),H;C	H,68a;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	68a,I;J	E,I,H
A	m+0(FP),E
C	l2+16(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn37991(SB);C 24a,E;A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn36346(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;Q$14,I;Aa	a2;W$15,I,I;Q$1,I;AP	a1;A	·_consts+1728(SB),G;J	I<<2,G,I;D	I,I;C(F)(I),I;D	I,G;C(F)(G),G;T	G,a0;A	G,E;A	c,K;R	ac;a0:A	c,E;R	a9;a1:A$-6,E
C E,r0+16(FP)
Y(Z)
a2:Q$127,H;Aa	a7;A$13,G;w	G,I,G;Q$12,I;AC	NE,I;Q$5,G;AC	NE,G;AH	G,I;n	a3;A	c,E;R	a8;a3:Q$255,H;Aa	a6;A$65535,I;Q	I,H;Aa	a4;A	c,E;R	a8;a4:AQ$6,H,$26,H;w$67108860,H,H;A	·_consts+1736(SB),I;J	I,H,H;D	H,H;C(F)(H),H;Q$2,H;n	a5;A	c,E;R	a8;a5:A$1,E
C E,r0+16(FP)
Y(Z)
a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:A	·_consts+1720(SB),G;J	H<<1,G,H;D	H,H;AD(F)(H),H;D	H,H;C	I,I;w$31,I,I;At	I,H,H;w$1,H,E
C E,r0+16(FP)
Y(Z)
a8:
C E,r0+16(FP)
Y(Z)
a9:Q	G,E;AA	aa;J	E<<3,I,I;J$4,I,I;D	I,I;C(F)(I),I;Q	I,H;AC	HS,H;R	ab;aa:A	c,H;ab:A	H,E;R	a8;ac:J	K,G,N;Ah$2,N,P;AE$4,P,P;J	I,P,P;J$4,P,P;D	P,P;C(F)(P),P;AQ$1,N,$31,N;Q	P,H;Aa	ad;J$1,N,K;ad:AP	ae;A	N,G;ae:Q	K,G;AP	ac;A	E,G;A	K,E;R	a9

TEXT ·Fn36479(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;W$256,G,K;A	32(E),N;C	K,80(E);M	H,a0;A	c,P;R	a1;a0:J$36,H,P;D	P,P;C(N)(P),P;a1:Q$1,P;n	ap
A	E,m+0(FP)
C	G,76a;J$1,H,P;D	P,P;d(N)(P),P;AI$3,P,ao;J$544,H,P;D	P,P;C(N)(P),U;M	U,a2;A	c,j;R	a3;a2:J$4,U,j;D	j,j;C(N)(j),j;a3:J	F,j,j;Q$250,j;AP	an;T	U,a4;J$8,U,V;R	a5;a4:A	c,V;a5:M	U,a6;A	c,U;R	a7;a6:J$4,U,U;D	U,U;C(N)(U),U;a7:AB	K,V,f;AH$3,f;n	a8;A	K,f;R	au;a8:Q$0,U;AC	NE,f;AH$3,V;k	a9;A	K,X;A	U,g;A	f,l;A	V,f;R	al;a9:M	U,aa;A	K,X;A	U,g;A	f,l;A	V,f;R	al;aa:D	V,f;d(N)(f),f;D	K,X;r	f,(N)(X);M	f,ab;A	K,V;R	b0;ab:J$1,V,f;W$255,G,X;W$1,U,g;AH$3,f;n	ac;Q$1,U;k	ad;ac:Q$1,U;AC	NE,l;R	al;ad:D	f,f;d(N)(f),f;D	X,l;r	f,(N)(l);M	f,ae;A	K,V;A	g,U;A	X,K;R	b0;ae:J$2,V,f;W$254,G,X;W$2,U,g;AH$3,f;n	af;Q$2,U;k	ag;af:Q$2,U;AC	NE,l;R	al;ag:D	f,f;d(N)(f),f;D	X,l;r	f,(N)(l);M	f,ah;A	K,V;A	g,U;A	X,K;R	b0;ah:J$3,V,f;W$253,G,X;W$3,U,g;AH$3,f;n	ai;Q$3,U;k	aj;ai:Q$3,U;AC	NE,l;R	al;aj:D	f,f;d(N)(f),f;D	X,l;r	f,(N)(l);M	f,ak;A	K,V;A	g,U;A	X,K;R	b0;ak:W$4,U,X;W$252,G,g;J$4,V,V;Q$4,U;AC	NE,f;A	f,l;A	V,f;A	X,U;A	g,X;A	U,g;al:T	l,ay;D	f,U;d(N)(U),U;M	U,am;A	K,V;A	g,U;A	X,K;R	b0;am:Q$4,g;AA	at;A	g,U;A	f,V;A	K,f;A	X,K;R	au;an:A	c,H;R	aq;ao:J$8,H,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn36567(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,ar;A	E,H;A	G,E;C	76a,G;R	aq;ap:A	c,H;aq:C	G,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
ar:A	c,E
C E,r0+24(FP)
Y(Z)
as:A	U,g;at:D	f,U;C(N)(U),U;A$16843008,V;W	U,V,l;AE	l,U,l;A$-2139062144,y;w	y,l,l;A$2139062144,y;AF	y,l;k	av;D	X,l;C	U,(N)(l);W$4,g,U;J$4,X,X;J$4,f,f;Q$3,U;AP	as;A	f,V;A	K,f;A	X,K;au:M	U,ax;A	K,X;A	f,K;R	ay;av:A	f,V;A	g,U;A	K,f;A	X,K;R	ax;aw:W$1,U,U;J$1,V,V;ax:D	V,X;d(N)(X),X;D	K,g;r	X,(N)(g);T	X,az;J$1,K,K;Q$1,U;k	aw;A	K,X;A	f,K;ay:A	K,V;A	c,U;A	X,K;R	b0;az:A	f,V;b0:
C	H,l0+8(FP)
C	V,84a;C	j,80a;T	U,b1
C	I,l1+12(FP)
C	F,l2+16(FP)
A	N,96a;A	P,88a;A	K,H;A	c,I;A	U,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	76a,G;A	96a,N;A	88a,P;C	80a,j;C	84a,V;b1:C(N)(P),K;M	K,b2;A	c,K;R	b3;b2:J$4,K,K;D	K,K;C(N)(K),K;b3:J	G,K,K;W$256,K,P;AB	I,P,U;AH$3,U;k	bj;Q$0,F;AC	NE,U;AH$3,I;k	b4;A	F,f;A	U,K;A	P,U;A	I,P;R	bc;b4:M	F,b5;A	F,f;A	U,K;A	P,U;A	I,P;R	bc;b5:D	I,U;d(N)(U),U;D	P,f;r	U,(N)(f);T	U,bd;J$1,I,P;W$255,K,U;W$1,F,f;AH$3,P;n	b6;Q$1,F;k	b7;b6:Q$1,F;AC	NE,K;R	bc;b7:D	P,P;d(N)(P),P;D	U,X;r	P,(N)(X);T	P,be;J$2,I,P;W$254,K,U;W$2,F,f;AH$3,P;n	b8;Q$2,F;k	b9;b8:Q$2,F;AC	NE,K;R	bc;b9:D	P,P;d(N)(P),P;D	U,X;r	P,(N)(X);T	P,be;J$3,I,P;W$253,K,U;W$3,F,f;AH$3,P;n	ba;Q$3,F;k	bb;ba:Q$3,F;AC	NE,K;R	bc;bb:D	P,P;d(N)(P),P;D	U,X;r	P,(N)(X);T	P,be;W$4,F,f;W$252,K,P;J$4,I,I;Q$4,F;AC	NE,U;A	U,K;A	P,U;A	I,P;bc:T	K,bg;D	P,K;d(N)(K),K;T	K,be;Q$4,f;AA	bi;A	f,F;A	P,I;A	U,P;R	bj;bd:A	F,f;A	P,U;be:T	f,bf;A	U,H;A	c,I;A	f,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	80a,j;C	84a,V;bf:J$8,H,H;A	V,I;A	j,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn36567(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,ar;A	E,H;A	G,E;C	76a,G;R	aq;bg:A	c,f;R	be;bh:A	K,f;bi:D	P,K;C(N)(K),K;A$16843008,X;W	K,X,g;AE	g,K,g;A$-2139062144,l;w	l,g,g;A$2139062144,l;AF	l,g;k	bk;D	U,g;C	K,(N)(g);W$4,f,K;J$4,U,U;J$4,P,P;Q$3,K;AP	bh;A	K,F;A	P,I;A	U,P;bj:M	F,bm;A	P,U;R	bg;bk:A	P,I;A	f,F;A	U,P;R	bm;bl:W$1,F,F;J$1,I,I;A	K,P;bm:D	I,K;d(N)(K),K;D	P,U;r	K,(N)(U);T	K,bn;J$1,P,K;Q$1,F;k	bl;A	K,U;R	bg;bn:A	F,f;A	P,U;R	be

TEXT ·Fn36486(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C	80(E),N;W$16,N,P;A	32(E),U;C	P,80(E);M	H,a0;A$38,H;R	a7;a0:
A	E,m+0(FP)
C	N,100a;M	I,a1;A	c,K;R	a2;a1:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
A	m+0(FP),I
A	32(I),U
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
C	l3+20(FP),G
C	100a,N;A	E,K
A	m+0(FP),E
a2:W$4,N,P;D	P,P;Q$0,K;A$9,j;v	NE,K,j,j;C	j,(U)(P);M	K,a3;A$8454998,I;a3:W$8,N,P;D	P,P;C	I,(U)(P);Q$255,j;v	LO,I,c,P;M	P,a4;A$38,I;A$9406060,F;A$9074054,G;A$25,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn36456(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;M	P,a5;A	E,H;A	N,E;C	100a,N;R	a7;a4:D	I,P;d(U)(P),P;W$8,N,I;Q$0,F;A$11211,N;v	NE,F,N,F;Q$47,P;A$2,N;v	EQ,N,c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn36485(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;T	P,a6;a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:A	E,H;A	N,E;C	100a,N;a7:C	N,80(E);A	H,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn36519(SB),$96-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),G;J$292,H,K;C	K,68a;J$296,H,N;D	N,N;A	N,80a;C(G)(N),N;D	K,P;A	P,72a;C	N,(G)(P);A	K,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn36557(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a1;T	E,a0;Q$15,E;k	a6;a0:A	G,E;C	68a,H;A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn36556(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;T	G,a2;a1:
Y(Z)
a2:A	32(F),H;Q$15,E;AZ	a3;T	E,a4;n	a4;R	a5;a3:W$21,E,I;Q$4,I;Aa	a4;Q$32,E;n	a4;Q$42,E;k	a5;a4:A	72a,E;C(H)(E),I;D	I,I;r	c,(H)(I);A$1,I;R	a7;a5:A	72a,E;A$1,I;R	a7;a6:A	32(G),H;A	72a,E;A	c,I;a7:T	I,a8;A	80a,I;C(H)(I),F
C	l3+20(FP),G
D	G,K;C	F,(H)(K);C(H)(E),E;C(H)(I),I;J$4,G,F;D	F,F;W	I,E,E;C	E,(H)(F);a8:
Y(Z)

TEXT ·Fn36560(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),G;C	96(E),K;W	K,G,K;A	32(E),N;Q$65536,K;AV	a0;O Hp24(SB);R	ac;a0:W$32,G,G;C	G,80(E);T	H,a6
A	E,m+0(FP)
J$4,H,G;D	G,G;C(N)(G),I;T	I,a2
C	H,l0+8(FP)
J$12,H,G;D	G,G;C(N)(G),G;T	G,a1;J$508,G,K;D	K,K;J$496,G,P;D	P,P;C(N)(P),P;u	56(E),(U,j);C(N)(K),F;s	j,P;AA	ab;J	P<<4,U,K;u(K),(K,t);A	Ty14(SB),N;s	N,K;k	aa;A(t),K;A	G,H;O(K)
A	m+0(FP),E
C	40(E),G;M	G,a3;A	32(E),N
C	l0+8(FP),H
R	a2;a1:A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),N
C	l0+8(FP),H
a2:J$16,H,G;D	G,G;d(N)(G),K;A	K,P;AI$0,P,a5;J$12,H,G;D	G,G;C(N)(G),G;T	G,a4;J$508,G,K;D	K,K;J$496,G,P;D	P,P;C(N)(P),P;u	56(E),(U,j);C(N)(K),F;s	j,P;AA	a9;J	P<<4,U,K;u(K),(K,t);A	Ty14(SB),N;s	N,K;k	a8;A(t),K;A	H,I;A	G,H;O(K)
A	m+0(FP),G
C	40(G),K;T	K,a7;a3:
Y(Z)
a4:A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),G
R	a7;a5:w$252,K,H;r	H,(N)(G);A	E,G;R	a7;a6:A	E,G;a7:C	80(G),E;J$32,E,E;C	E,80(G)
Y(Z)
a8:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);ac:R	ac

TEXT ·Fn36694(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),I;C	I,92a;W$32,I,I;C	I,100a;C	I,80(E);A E,8a;C H,16a;O ·gcasmFwdFn36688(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a4;AI$31,E,a0;C	92a,F;A	c,H;R	a6;a0:A	32(I),P
C	l0+8(FP),H
J$768,H,U;D	U,U;C(P)(U),U;J$12,U,U;D	U,U;C(P)(U),U;M	U,a1;C	100a,F;D	F,G;A$8895262,K;C	K,(P)(G);A	I,E;A$8615297,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn36713(SB)
A	m+0(FP),G
C	40(G),K;M	K,a4;A	G,I;C	92a,F;A	c,H;R	a6;a1:C	92a,j;W$4,j,V;D	V,V
C	l1+12(FP),f
C	f,(P)(V);W$12,j,V;D	V,V;A$4294967300,f;A	f,(P)(V);W$16,j,F;W$20,j,G;W$12,j,K;A	I,E;A	U,I;A$1,N;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn36661(SB);C 40a,E
A	m+0(FP),P
C	40(P),U;M	U,a4;M	E,a2;A$7,I;R	a3;a2:A	32(P),I;J$28,E,F;D	F,F;C(I)(F),I;a3:C	I,96a;A	E,H;A	P,E;A E,8a;C H,16a;O ·gcasmFwdFn36628(SB)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:A	32(I),H;C	92a,F;W$16,F,G;D	G,G;C(H)(G),H;C	96a,G;Q$1,G;v	EQ,H,c,H;a6:C	F,80(I);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn36958(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;D	H,G;d(F)(G),G;W$58,G,K;w$255,K,K;Q$246,K;Aj	a0;A	G,E;A	c,K;A	c,N;R	a3;a0:A	c,E;a1:
C E,r0+16(FP)
Y(Z)
a2:J$1,N,N;A	G,K;A	P,G;a3:A$429496729,P;Q	P,K;AP	a7;w$255,G,G;W$48,G,P;J	K,K,K;J	K<<2,K,K;MVN	K,U;Q	P,U;Aj	a6;J	G,K,G;J	N,H,K;J$1,K,K;D	K,P;d(F)(P),P;W$58,P,U;w$255,U,U;W$48,G,G;Q$245,U;AP	a2;AF$1,N;k	a4;A	c,E;R	a1;a4:Q$48,E;AC	EQ,H;Q$0,N;AC	NE,N;AH	N,H;n	a5;A	c,E;R	a1;a5:D	I,H;C	G,(F)(H);A	K,E;R	a1;a6:A	c,E;R	a1;a7:A	c,E;R	a1

TEXT ·Fn36962(SB),$160-44
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A l2+16(FP),F
A l3+24(FP),G
C l4+32(FP),K
C	80(E),K;C	K,128a;W$16,K,K;C	K,132a;AE	G,F,G;A	G,136a;A	32(E),G;A	G,144a;C	K,80(E);A	c,I;A$128,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
C	l4+32(FP),G
A$2147483647,K;AF	K,G;AC	LO,K;A	136a,N;A$4294967295,P;s	P,N;AC	LS,N;AH	K,N;k	a0;A	·_consts+280(SB),H;A$22,I;A	144a,F;C	I,(F)(H)
A	m+0(FP),g
A$-1,H;R	a4;a0:A$8191,F;Q	F,G;AC	HI,F
A	l3+24(FP),K
s$0,K;AC	NE,N;AH	F,N;k	a1;A	·_consts+280(SB),H;A$28,I;A	144a,F;C	I,(F)(H)
A	m+0(FP),g
A$-1,H;R	a4;a1:
A	m+0(FP),E
C	132a,H;A$16,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37028(SB)
A	m+0(FP),E
C	40(E),F;M	F,a2
C	l4+32(FP),g
AQ$10,g,$22,I
A	l3+24(FP),H
A$1,F
C	l1+12(FP),G
A	l2+16(FP),K
C	132a,N;A$16,P;A	c,U;A$32,j
C	l0+8(FP),V
A$128,f;A$2,X;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;S(j,V),48a;S(f,X),56a;O ·gcasmFwdFn36959(SB);C 64a,E
A	m+0(FP),g
C	40(g),l;T	l,a3;a2:A	c,E
C E,r0+40(FP)
Y(Z)
a3:Q$0,E;CSETM	NE,H;a4:C	128a,I;C	I,80(g);A	H,E
C E,r0+40(FP)
Y(Z)

TEXT ·Fn37309(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	aa;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
W$32,F,F;C	F,80(E);Q$2,I;AA	a4;Q$1,I;n	a1;A	c,H;A E,8a;C H,16a;O ·gcasmFwdFn37336(SB);z 24a,F0
A	m+0(FP),E
C	40(E),I;M	I,a5;R	a3;a1:A E,8a;C H,16a;O ·gcasmFwdFn16150(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a5;A	32(I),F
C	l0+8(FP),H
J$8,H,G;D	G,G;C(F)(G),F;T	F,a2;A	G,80a;A	I,E;A$11,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn16139(SB)
A	m+0(FP),F
C	40(F),G;M	G,a5;A	32(F),E;A	80a,H;A$11,I;C	I,(E)(H);R	a7;a2:C	E,68a;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn37336(SB);z 24a,F0
A	m+0(FP),E
C	40(E),I;M	I,a5;C	68a,H;T	H,a3;A	32(E),F;A	·_consts+112(SB),G;C(F)(G),F;u	56(E),(G,K);s	K,F;AA	a9;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	a8;z	F0,72a;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a5;z	72a,F0;a3:A E,8a;z F0,16a;O ·gcasmFwdFn16173(SB);C 24a,E
A	m+0(FP),H
C	40(H),I;M	I,a5;A	E,I;A	H,E
C	l0+8(FP),H
A E,8a;S(H,I),16a;O ·gcasmFwdFn16145(SB)
A	m+0(FP),F
C	40(F),G;M	G,a5;R	a7;a4:A$12,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn16139(SB)
A	m+0(FP),F
C	40(F),G;T	G,a6;a5:
Y(Z)
a6:
C	l0+8(FP),E
T	E,a7;A	32(F),H;J$8,E,E;D	E,E;A$12,I;C	I,(H)(E);a7:C	80(F),E;J$32,E,E;C	E,80(F)
Y(Z)
a8:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn37322(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	aa;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
W$32,F,F;C	F,80(E);Q$2,I;AV	a4;Q$1,I;n	a1;A	c,H;A E,8a;C H,16a;O ·gcasmFwdFn37338(SB);z 24a,F0
A	m+0(FP),E
C	40(E),I;M	I,a5;R	a3;a1:A E,8a;C H,16a;O ·gcasmFwdFn16150(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a5;A	32(I),F
C	l0+8(FP),H
J$8,H,G;D	G,G;C(F)(G),F;T	F,a2;A	G,80a;A	I,E;A$11,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn16139(SB)
A	m+0(FP),F
C	40(F),G;M	G,a5;A	32(F),E;A	80a,H;A$11,I;C	I,(E)(H);R	a7;a2:C	E,68a;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn37338(SB);z 24a,F0
A	m+0(FP),E
C	40(E),I;M	I,a5;C	68a,H;T	H,a3;A	32(E),F;A	·_consts+112(SB),G;C(F)(G),F;u	56(E),(G,K);s	K,F;AA	a9;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	a8;z	F0,72a;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a5;z	72a,F0;a3:A E,8a;z F0,16a;O ·gcasmFwdFn16173(SB);C 24a,E
A	m+0(FP),H
C	40(H),I;M	I,a5;A	E,I;A	H,E
C	l0+8(FP),H
A E,8a;S(H,I),16a;O ·gcasmFwdFn16145(SB)
A	m+0(FP),F
C	40(F),G;M	G,a5;R	a7;a4:A$12,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn16139(SB)
A	m+0(FP),F
C	40(F),G;T	G,a6;a5:
Y(Z)
a6:
C	l0+8(FP),E
T	E,a7;A	32(F),H;J$8,E,E;D	E,E;A$12,I;C	I,(H)(E);a7:C	80(F),E;J$32,E,E;C	E,80(F)
Y(Z)
a8:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn37487(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),N;C	80(E),P;W$16,P,U;C	U,80(E);J$24,H,U;D	U,U;A(N)(U),U;W$8,P,j;D	j,j;A	U,(N)(j);u	56(E),(N,U);C	I,j;s	U,j;AA	ab;J	j<<4,N,N;u(N),(N,t);A	Ty16(SB),U;s	U,N;k	aa
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
C	P,80a;A	j,96a;A(t),N;W$8,P,P;A	F,I;A	P,F;A$8,G;A$14,K;O(N)
A	m+0(FP),N
C	40(N),P;M	P,a1;AI$63,E,a3
C	l3+20(FP),E
T	E,a0;A	32(N),P;J$4,E,U;D	U,U;C	c,(P)(U);D	E,U;A$18,j;C	j,(P)(U);a0:u	56(N),(P,U);A	96a,j;s	U,j;AA	a9;J	j<<4,P,P;u(P),(P,t);A	Ty16(SB),H;s	H,P;k	a8;A(t),P
C	l0+8(FP),H
C	l2+16(FP),I
A	E,F;A$12,G;A$4,K;A	N,E;O(P)
A	m+0(FP),N
C	40(N),P;T	P,a2;a1:A	c,E
C E,r0+24(FP)
Y(Z)
a2:A	c,F;R	a7;a3:A	E,88a;A	N,E;A$64,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E;C	E,84a;M	E,a4
A	m+0(FP),E
C	l3+20(FP),H
A$14,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37398(SB)
A	m+0(FP),G
A	32(G),K;A	G,I;C	84a,F;R	a5;a4:
A	m+0(FP),I
A	32(I),F;J$8,E,G;D	G,G;C	c,(F)(G);D	E,G;A	c,(F)(G);J$32,E,G;D	G,G;A	c,(F)(G);J$40,E,G;D	G,G;r	c,(F)(G);J$44,E,G;D	G,G;A$4294967296,K;A	K,(F)(G);J$12,E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn1855(SB)
A	m+0(FP),I
A	32(I),K;C	84a,F;J$56,F,G;D	G,G;A	c,(K)(G);J$52,F,G;D	G,G;AJ	c,(K)(G);a5:M	F,a6;A	I,N;A	c,F;R	a7;a6:J$8,F,H;D	H,H
C	l2+16(FP),G
C	G,(K)(H);J$4,F,H;D	H,H
C	l1+12(FP),G
C	G,(K)(H);D	F,H
C	l0+8(FP),G
C	G,(K)(H);J$24,F,H;D	H,H;A	88a,G;A$9223372036854726911,N;w	N,G,G;A	G,(K)(H);A	I,N;a7:C	80a,H;C	H,80(N);A	F,E
C E,r0+24(FP)
Y(Z)
a8:A	P,E;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:A	N,E;A	U,H;A	Ty1(SB),I;O	Tsig(SB);ab:O	Tbnd(SB);AU$0

TEXT ·Fn37673(SB),$64-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;Q$5,G;k	a3
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
A$96,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn37541(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;M	E,a0;A$5,E;R	a4;a0:A	32(F),G
C	l2+16(FP),K
D	K,N;d(G)(N),N;Q$224,N;AP	a1;J$20,E,P;D	P,P;J$16,E,U;D	U,U;J$12,E,j;D	j,j;D	N,V;Av$32,N,$32,f;A$1813430637,X;Au	X,V,V;W	V,f,f;J	f>>1,V,V;At$37,V,V;A$-45,f;An	f,N,V,N;w$255,N,f;w$255,N,N;A$3817748708,X;Au	X,N,N;NEG	N>>35,X;J	X<<3,X,X;J	X,f,f;J	N>>35,f,X;At$35,N,N;C	V,(G)(P);C	N,(G)(U);C	f,(G)(j);Q$4,X;Aa	a5;a1:A	E,H
C	l1+12(FP),I
A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn37542(SB)
A	m+0(FP),F
C	40(F),F;T	F,a3;a2:A	c,E
C E,r0+24(FP)
Y(Z)
a3:A$8,E;a4:
C E,r0+24(FP)
Y(Z)
a5:J$1,K,H;D	H,H;C(G)(H),H;J$4,E,I;D	I,I;A	c,(G)(I);D	E,I;C	H,(G)(I)
C	l0+8(FP),H
D	H,H;C	E,(G)(H);A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn37739(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A l3+24(FP),G
C	80(E),P;W$48,P,U;A	32(E),j;C	U,80(E);AI$63,G,a0;A	·_consts+280(SB),H;A$28,I;C	I,(j)(H);A$-1,I;R	a6;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	P,100a;W$4,P,U;D	U,U;C	F,(j)(U);W$8,P,U;D	U,U;C	I,(j)(U);u	104(E),(U,j);A	112(U),U;W$8,P,F;W$12,P,N;A	H,I;A	G,K;A	E,H;A$1,G;A	j,E;O(U)
A	m+0(FP),P
A	32(P),U;w$65535,E,j;T	j,a4;Q$76,j;n	a1;C	100a,H;A	P,F;A	j,I;A	U,G;R	a3;a1:C	100a,F;W$40,F,I;A	P,E
C	l0+8(FP),H
A E,8a;S(H,I),16a;O ·gcasmFwdFn37746(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,a2;C	100a,H;A$76,I;R	a3;a2:C	100a,H;W$32,H,I;D	I,I;d(G)(I),I;w$2,I,I;Q$0,I;A$70,I;A$8,K;v	NE,I,K,I;a3:A	·_consts+280(SB),K;C	I,(G)(K);A$-1,I;R	a5;a4:C	100a,H;W$12,H,I;D	I,I;C(U)(I),I;A	P,F;a5:A	F,E;A	H,P;a6:C	P,80(E);A	I,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn37740(SB),$112-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A l3+24(FP),G
C	80(E),P;W$48,P,U;A	32(E),j;C	U,80(E);AI$63,G,a0;A	·_consts+280(SB),H;A$28,I;C	I,(j)(H);A$-1,I;R	a6;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	P,100a;W$4,P,U;D	U,U;C	F,(j)(U);W$8,P,U;D	U,U;C	I,(j)(U);u	104(E),(U,j);A	136(U),U;W$8,P,F;W$12,P,N;A	H,I;A	G,K;A	E,H;A$1,G;A	j,E;O(U)
A	m+0(FP),P
A	32(P),U;w$65535,E,j;T	j,a4;Q$76,j;n	a1;C	100a,H;A	P,F;A	j,I;A	U,G;R	a3;a1:C	100a,F;W$40,F,I;A	P,E
C	l0+8(FP),H
A E,8a;S(H,I),16a;O ·gcasmFwdFn37746(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;T	E,a2;C	100a,H;A$76,I;R	a3;a2:C	100a,H;W$32,H,I;D	I,I;d(G)(I),I;w$64,I,I;Q$0,I;A$70,I;A$8,K;v	NE,I,K,I;a3:A	·_consts+280(SB),K;C	I,(G)(K);A$-1,I;R	a5;a4:C	100a,H;W$12,H,I;D	I,I;C(U)(I),I;A	P,F;a5:A	F,E;A	H,P;a6:C	P,80(E);A	I,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn37848(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
r(E),AO;A$28711,I;Q	I,H;n	a0;A	32(E),I;A$6879,E;A$3439,F;A	c,G;A$3439,K;A$28711,N;R	a3;a0:A$17005,E;a1:
C E,r0+16(FP)
Y(Z)
a2:AQ$1,F,$31,P;A	F,E;A	P,F;a3:Q$1,E;n	a6;Q	N,H;Aj	a4;A	K,G;a4:Aj	a5;W	F,E,F;a5:D	F,K;J	K>>1,G,K;u	·_consts+1744(SB),(N,P);J	K<<1,N,N;D	N,N;AD(I)(N),N;A	N,U;AQ$8,U,$24,j;Av$1,N,$8,N;A$188,V;An	j,N,V,N;J	P,N,N;D	N,N;AD(I)(N),N;Q	N,H;k	a2;A$8481,H;J	H,U,E;R	a1;a6:A	c,E;R	a1

TEXT ·Fn37863(SB),$16-32
L
A m+0(FP),E
z l0+8(FP),F0
z l1+16(FP),F1
AM	F0,F0,F2;z$(0.5),F3;AM	F2,F3,F3;z$(1.0),F4;Ad	F3,F4,F5;AM	F2,F2,F6;Ad	F5,F4,F4;Ad	F3,F4,F3;z	·gcf64_3efa01a019cb1590(SB),F4;AM	F2,F4,F4;z	·gcf64_bf56c16c16c15177(SB),F7;AR	F4,F7,F4;AM	F2,F4,F4;z	·gcf64_3fa555555555554c(SB),F7;AR	F4,F7,F4;AM	F2,F4,F4;AM	F6,F6,F6;z	·gcf64_bda8fae9be8838d4(SB),F7;AM	F2,F7,F7;z	·gcf64_3e21ee9ebdb4b1c4(SB),F8;AR	F7,F8,F7;AM	F2,F7,F7;z	·gcf64_be927e4f809c52ad(SB),F8;AR	F7,F8,F7;AM	F6,F7,F6;AR	F6,F4,F4;AM	F2,F4,F2;AM	F0,F1,F1;Ad	F1,F2,F1;AR	F1,F3,F1;AR	F1,F5,F0
z F0,r0+24(FP)
Y(Z)

TEXT ·Fn37893(SB),$96-24
L
A m+0(FP),E
z l0+8(FP),F0
z	F0,H;w$9223372036854775807,H,I;w$-9223372036854775808,H,H;AE$4602678819172646912,H,H;A	I,80a;A	80a,F;z	I,F1;z	H,F2;A$4649454526309335039,H;s	H,F;AP	ao;A	I,72a;A	72a,E;AQ$32,E,$31,H;A$1078159482,G;Q	G,H;Aj	a1;Am	F1,F1;k	al;AI$63,E,a0;z$(1.0),F8;z$(-1.0),F1;R	am;a0:z	·gcf64_40862e42fefa39ef(SB),F3;Am	F1,F3;BPL	a3;z	·gcf64_7fe0000000000000(SB),F3;AM	F1,F3,F1;z$(1.0),F8;R	am;a1:A$1071001155,G;Q	G,H;AA	a2;A$1016070144,E;Q	E,H;Aj	al;A	c,E;z	c,F4;R	ab;a2:A$1072734897,G;Q	G,H;Aa	a8;a3:z	·gcf64_3ff71547652b82fe(SB),F3;AM	F1,F3,F3;A	I,64a;A	64a,E;w$-9223372036854775808,E,E;AE$4602678819172646912,E,E;z	E,F4;AR	F3,F4,F3;Am	F3,F3;n	a4;A	c,E;R	a7;a4:z	·gcf64_c1e0000000000000(SB),F4;Am	F4,F3;AP	a5;A$-2147483648,E;R	a7;a5:z	·gcf64_41e0000000000000(SB),F4;Am	F3,F4;AP	a6;A$2147483647,E;R	a7;a6:FCVTZSDW	F3,E;a7:Az	E,F3;z	·gcf64_3dea39ef35793c76(SB),F4;AM	F3,F4,F4;z	·gcf64_bfe62e42fee00000(SB),F5;AM	F3,F5,F3;AR	F1,F3,F1;R	aa;a8:AL$63,E,a9;z	·gcf64_bfe62e42fee00000(SB),F3;AR	F1,F3,F1;z	·gcf64_3dea39ef35793c76(SB),F4;A$1,E;R	aa;a9:z	·gcf64_3fe62e42fee00000(SB),F3;AR	F1,F3,F1;z	·gcf64_bdea39ef35793c76(SB),F4;A$-1,E;aa:Ad	F4,F1,F3;Ad	F3,F1,F5;Ad	F4,F5,F4;z	F3,F1;ab:z$(0.5),F3;AM	F1,F3,F5;AM	F1,F5,F6;z	·gcf64_be8afdb76e09c32d(SB),F7;AM	F6,F7,F7;z	·gcf64_3ed0cfca86e65239(SB),F8;AR	F7,F8,F7;AM	F6,F7,F7;z	·gcf64_bf14ce199eaadbb7(SB),F8;AR	F7,F8,F7;AM	F6,F7,F7;z	·gcf64_3f5a01a019fe5585(SB),F8;AR	F7,F8,F7;AM	F6,F7,F7;z	·gcf64_bfa11111111110f4(SB),F8;AR	F7,F8,F7;AM	F6,F7,F7;z$(1.0),F8;AR	F7,F8,F7;AM	F7,F5,F5;z$(3.0),F9;Ad	F5,F9,F5;Ad	F5,F7,F7;AM	F1,F5,F5;z$(6.0),F9;Ad	F5,F9,F5;FDIVD	F5,F7,F5;AM	F5,F6,F5;M	E,ac;AM	F1,F5,F3;Ad	F6,F3,F3;Ad	F3,F1,F1;R	am;ac:Ad	F4,F5,F5;AM	F5,F1,F5;Ad	F4,F5,F4;Ad	F6,F4,F4;AF$1,E;k	ad;Ad	F4,F1,F4;AM	F4,F3,F3;z$(-0.5),F4;AR	F3,F4,F1;R	am;ad:Q$1,E;k	af;z$(-0.25),F5;Am	F5,F1;BPL	ae;AR	F1,F3,F3;Ad	F3,F4,F3;z$(-2.0),F4;AM	F3,F4,F1;R	am;ae:Ad	F4,F1,F3;AR	F3,F3,F3;AR	F3,F8,F1;R	am;af:J$1023,E,H;Av$52,H,$12,H;z	H,F3;Q$57,E;Aj	ai;Ad	F4,F1,F1;AR	F1,F8,F1;Q$1024,E;k	ag;AR	F1,F1,F1;z	·gcf64_7fe0000000000000(SB),F3;AM	F1,F3,F1;R	ah;ag:AM	F1,F3,F1;ah:z$(-1.0),F3;AR	F3,F1,F1;R	am;ai:AB$1023,E,H;Av$52,H,$12,H;z	H,F5;Q$19,E;AP	aj;Ad	F5,F8,F5;Ad	F4,F1,F1;AR	F1,F5,F1;R	ak;aj:AR	F4,F5,F4;Ad	F4,F1,F4;AR	F8,F4,F1;ak:AM	F3,F1,F1;al:z$(1.0),F8;am:A$4607182418800017407,E;s	E,F;AP	an;A$4490088828488384512,E;s	E,F;Aj	ap;AR	F1,F1,F3;AM	F1,F1,F4;AR	F8,F1,F1;FDIVD	F1,F4,F1;Ad	F1,F3,F1;AM	F1,F2,F0
z F0,r0+16(FP)
Y(Z)
an:AR	F8,F1,F3;FDIVD	F3,F1,F3;AR	F3,F1,F1;AM	F2,F1,F0
z F0,r0+16(FP)
Y(Z)
ao:z	·gcf64_c0962066151add8b(SB),F3;AR	F1,F3,F0;AR	F2,F2,F1;z	F1,56a;A E,8a;z F0,16a;O ·gcasmFwdFn37872(SB);z 24a,F0;z	·gcf64_7fc0000000000000(SB),F1;AM	F0,F1,F2;AM	F2,F1,F1;z	56a,F2;AM	F2,F1,F0;ap:
z F0,r0+16(FP)
Y(Z)

TEXT ·Fn383(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,68a
A	m+0(FP),E
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
C	l1+12(FP),I
C	l0+8(FP),F
Q	F,I;n	a0;C	68a,H;Q	H,E;v	HI,H,E,G;Q$2,G;A$2,K;v	HI,K,G,G;T	G,a1
A	m+0(FP),N
A	32(N),N;R	a3;a0:A	c,E
C E,r0+16(FP)
Y(Z)
a1:Q$2,H;v	HI,K,H,H;Q$2,E;v	HI,K,E,I;W	I,H,E
C E,r0+16(FP)
Y(Z)
a2:W$1,G,G;J$1,F,F;J$1,I,I;a3:D	F,P;d(N)(P),P;A	·_consts+24(SB),U;J	P,U,P;D	P,P;d(N)(P),P;D	I,j;d(N)(j),j;J	U,j,U;D	U,U;d(N)(U),U;Q	P,U;k	a4;Q$1,G;k	a2;R	a1;a4:W	U,P,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn3922(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;J$64,H,G;D	G,G;J$16,H,K;D	K,K;C(F)(K),K;J$80,K,K;D	K,K;C(F)(K),K;J$4,K,K;D	K,K;C(F)(G),N;C(F)(K),K;T	K,a1;u	56(E),(F,P);s	P,K;AA	a9;J	K<<4,F,F;u(F),(F,t);A	Ty3(SB),K;s	K,F;k	a8
A	E,m+0(FP)
C	H,l0+8(FP)
A	G,48a;C	N,44a;A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a0;A	32(I),F
C	l0+8(FP),H
A	48a,G;C	44a,N;R	a1;a0:
Y(Z)
a1:J$72,N,E;D	E,E;C(F)(E),I;Q	I,H;k	a2;C	c,(F)(E);R	a3;a2:J$76,N,E;D	E,E;C(F)(E),I;Q	I,H;k	a3;C	c,(F)(E);a3:J$68,H,E;D	E,E;J$72,H,H;D	H,H;C(F)(E),E;C(F)(H),I;T	I,a4;J$68,I,K;D	K,K;C	E,(F)(K);R	a5;a4:J$64,N,K;D	K,K;C	E,(F)(K);a5:T	E,a6;J$72,E,E;D	E,E;C	I,(F)(E);R	a7;a6:J$68,N,E;D	E,E;C	I,(F)(E);a7:C	c,(F)(H);A	c,(F)(G)
Y(Z)
a8:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);AU$0

TEXT ·Fn3937(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),K;J$64,H,N;D	N,N;J$16,H,P;D	P,P;C(K)(P),P;J$96,P,P;D	P,P;C(K)(N),N;C(K)(P),H;M	I,a0;A	c,E;R	ab;a0:M	F,a1;A	c,E;R	ab;a1:
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	N,88a;C	H,84a;J	I,F,P;W$1,P,P;D	P,P;d(K)(P),P;u	·_consts+208(SB),(U,j);J	P,U,P;D	P,P;d(K)(P),P;D	I,V;d(K)(V),V;J	U,V,U;D	U,U;d(K)(U),U;Ak	U,U,U;An	U,F,P,P;C(K)(j),U;M	U,a2;A	K,96a;C	U,76a;C	P,80a;O Hp9(SB)
A	m+0(FP),E
C	84a,H
C	l1+12(FP),I
C	l2+16(FP),F
A	96a,K;C	88a,N;C	80a,P;C	76a,U;a2:T	U,aj;A	·_consts+224(SB),j;UDIVW	U,P,V;MSUBW	U,P,V,P;J	P<<4,j,U;D	U,U;C(K)(U),U;T	U,a7;Ah$4,P,P;A$21375824,j;J	P,j,P;R	a4;a3:Ah$4,P,j;A$21375808,V;J	j,V,P;a4:J$8,P,j;D	j,j;C(K)(j),j;Q	j,F;n	a5;AA	a6;R	a7;a5:C	P,92a;A	U,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn3799(SB);C 32a,E
A	m+0(FP),G
A	32(G),K;M	E,a8;A	G,E;C	84a,H
C	l1+12(FP),I
C	l2+16(FP),F
C	88a,N;C	92a,P;a6:J$12,P,P;D	P,P;C(K)(P),P;A	·_consts+232(SB),U;J	P<<4,U,U;D	U,U;C(K)(U),U;M	U,a3;a7:A	c,G;R	a9;a8:A	G,E;C	84a,H
C	l1+12(FP),I
C	l2+16(FP),F
C	88a,N;C	92a,G;a9:T	G,aa;J$4,G,H;D	H,H;C(K)(H),H;R	ac;aa:A	·_consts+240(SB),N;C(K)(N),K;A	F,G;A	I,F;A	K,I;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn3772(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,ad;A	32(K),K;C	88a,N;ab:A	E,H;ac:T	H,ae;T	N,ae;J$28,H,H;D	H,H;C(K)(H),H;R	ag;ad:A	c,E
C E,r0+24(FP)
Y(Z)
ae:A	c,E
C E,r0+24(FP)
Y(Z)
af:A	I,N;ag:J$4,N,I;D	I,I;C(K)(I),I;Q	H,I;n	ai;J$56,N,I;D	I,I;C(K)(I),I;Q	H,I;n	ah;J$68,N,I;D	I,I;C(K)(I),I;M	I,af;R	ae;ah:A	N,E
C E,r0+24(FP)
Y(Z)
ai:A	N,E
C E,r0+24(FP)
Y(Z)
aj:O	Tdiv(SB);AU$0

TEXT ·Fn420(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),K;C	80(E),N;C	N,76a;W$64,N,G;C	G,80(E);A	·_consts+32(SB),P;C(K)(P),P;T	P,a0;W$16,N,I;D	I,I;A	c,(K)(I);W$48,N,F;D	F,F;A	F,80a;A	c,(K)(F);W$56,N,F;D	F,F;A	c,(K)(F);W$8,N,F;D	F,F;C	c,(K)(F);W$24,N,F;D	F,F;A	c,(K)(F);W$32,N,F;D	F,F;A	c,(K)(F);W$40,N,F;D	F,F;A	c,(K)(F);C	c,(K)(I);W$44,N,I;D	I,I;A$2,F;C	F,(K)(I);W$52,N,I;D	I,I;A$1,F;C	F,(K)(I);A E,8a;C H,16a;O ·gcasmFwdFn15578(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a1;A	32(I),F;A	80a,G;C	E,(F)(G);A	·_consts+32(SB),G;C(F)(G),H;C	76a,F;W$56,F,F;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn13516(SB)
A	m+0(FP),F
C	40(F),G;T	G,a3;R	a1;a0:D	G,N;C	H,(K)(N);A	c,H;A$2,I;A$8635152,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),N;T	N,a2;a1:
Y(Z)
a2:A	K,F;a3:C	76a,E;C	E,80(F)
Y(Z)

TEXT ·Fn4237(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;D	I,K;d(G)(K),K;Q$93,K;n	a3;J$72,H,K;D	K,K;C(G)(K),N;J$68,H,P;D	P,P;C(G)(P),U;J$1,U,j;Q	j,N;AA	a0
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
A	K,96a;A	P,88a;C	U,72a;J$64,H,F;D	F,F;A	F,80a;C(G)(F),H;C	H,68a;W	H,N,F;C	F,76a;A$4097,G;J	G,F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn4328(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a2;A	32(F),H;A	80a,I;C	E,(H)(I);T	E,a1;C	76a,I;J	I,E,I;A$4097,F;J	F,I,I;A	96a,F;C	I,(H)(F);C	72a,I;C	68a,F;W	F,I,I;J	E,I,U
C	l1+12(FP),I
A	88a,P;A	H,G
C	l0+8(FP),H
a0:D	U,F;A$93,K;r	K,(G)(F);D	H,H;A$3164,F;C	F,(G)(H);J$1,U,H;C	H,(G)(P);A	I,E
C E,r0+24(FP)
Y(Z)
a1:
C	l0+8(FP),I
J$124,I,I;D	I,I;A$2,F;C	F,(H)(I)
C	l2+16(FP),E
C E,r0+24(FP)
Y(Z)
a2:A	c,E
C E,r0+24(FP)
Y(Z)
a3:D	H,H;A$3166,F;C	F,(G)(H);J$1,I,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn4274(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;C	G,80a;W$16,G,K;A	32(E),N;C	K,80(E);M	F,ae;W$4,G,P;W$32,G,U;C	U,80(E);D	P,P;C	c,(N)(P);J$16,H,U;D	U,U;C(N)(U),j;J$8,j,V;D	V,V;C(N)(V),V;M	V,a0;A	c,j;R	a1;a0:D	j,j;C(N)(j),j;J	V<<2,j,j;W$4,j,j;D	j,j;C(N)(j),j;a1:J$40,H,V;D	V,V;d(N)(V),V;Q$1,V;k	aa;J$12,j,V;D	V,V;C(N)(V),V;Q$2,V;k	ab;J$4,j,V;D	V,V;C(N)(V),V;W$178,V,V;Q$11,V;AP	ab;C	V,V;w$31,V,V;A$1,f;Ah	V,f,V;A$2371,f;AH	f,V;n	ab;C	K,68a;A	P,96a;A	U,88a;W$20,G,F;W$24,G,G;C	G,84a;A$181,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn4325(SB);C 32a,E;C	E,64a
A	m+0(FP),E
C	l0+8(FP),H
A$178,I;C	84a,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn4325(SB);C 32a,E
A	m+0(FP),G
A	32(G),K;C	64a,H;T	H,a4;T	E,a2;C	80a,N;W$20,N,P;D	P,P;C(K)(P),P;W$24,N,U;D	U,U;C(K)(U),U;Q	P,U;AA	a5;R	a3;a2:C	80a,N;a3:J$92,H,P;D	P,P;C(K)(P),P;A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,G;A	P,j;A	K,N;C	68a,K;R	ad;a4:T	E,a8;C	80a,N;a5:J$28,E,P;D	P,P;C(K)(P),P;T	P,a6;A	96a,P;A$1,U;C	U,(K)(P)
C	l0+8(FP),H
C	l1+12(FP),I
A	N,G;A	E,j;A	K,N
A	m+0(FP),E
C	68a,K;R	aa;a6:W$24,N,P;D	P,P;C(K)(P),P;W$1,P,P;A	88a,U;C(K)(U),U;J$8,U,j;D	j,j;C(K)(j),j;Q	P,j;AP	a7;A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,G;A	c,j;A	K,N;C	68a,K;R	aa;a7:D	U,U;C(K)(U),U;J	P<<2,U,P;D	P,P;C(K)(P),j;A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
A	N,G;A	K,N;C	68a,K;R	aa;a8:A	88a,N;C(K)(N),N;J$8,N,P;D	P,P;C(K)(P),P;M	P,a9;A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
C	80a,G;A	c,j;A	K,N;C	68a,K;R	aa;a9:D	N,P;C(K)(P),P;D	P,P;C(K)(P),j;A	G,E
C	l0+8(FP),H
C	l1+12(FP),I
C	80a,G;A	K,N;C	68a,K;aa:T	j,ac;ab:J$4,j,P;D	P,P;C(N)(P),P;Q$181,P;k	ad;J$12,j,P;D	P,P;C(N)(P),P;Q$2,P;k	ad;J$92,j,P;D	P,P;C(N)(P),P;A	P,j;R	ad;ac:A	c,j;ad:C	K,80(E);R	af;ae:W$4,G,K;D	K,K;C	c,(N)(K);A	F,j;af:C	j,72a;J$4,H,G;D	G,G;A	G,96a;C(N)(G),H;J$40,I,G;D	G,G;C(N)(G),I;J$12,j,G;D	G,G;C(N)(G),F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn4115(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,ah;M	E,ag;C	80a,I;A	c,U;R	aq;ag:C	E,76a;A	32(G),K
C	l1+12(FP),H
J$8,H,N;D	N,N;C(K)(N),N;J$48,E,P;D	P,P;C	N,(K)(P);A	96a,N;C(K)(N),N;J$88,N,N;D	N,N;C(K)(N),F;J$52,E,I;A	G,E;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn4152(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;T	K,ai;ah:A	c,E
C E,r0+24(FP)
Y(Z)
ai:A	32(G),H
C	l0+8(FP),I
J$60,I,I;D	I,I;C	E,(H)(I);T	E,aj;C	80a,I;A	c,U;R	aq;aj:C	80a,I;W$4,I,F;D	F,F;C(H)(F),F;Q$1,F;k	an;C	72a,F;J$24,F,K;D	K,K;C(H)(K),N;T	N,ak;J$20,N,P;D	P,P;C	76a,U;C	U,(H)(P);J$28,F,P;D	P,P;C(H)(P),P;R	am;ak:J$28,F,P;D	P,P;C(H)(P),P;M	P,al;C	76a,U;A	c,P;R	am;al:J$32,P,U;D	U,U;C	76a,j;C	j,(H)(U);A	j,U;am:J$24,U,j;D	j,j;C	N,(H)(j);J$20,U,N;D	N,N;C	F,(H)(N);J$28,U,F;D	F,F;C	P,(H)(F);C	U,(H)(K);R	aq;an:C	72a,F;J$36,F,K;D	K,K;C(H)(K),N;T	N,ao;J$20,N,P;D	P,P;C	76a,U;C	U,(H)(P);R	ap;ao:J$32,F,P;D	P,P;C	76a,U;C	U,(H)(P);ap:J$24,U,P;D	P,P;C	N,(H)(P);J$20,U,N;D	N,N;C	c,(H)(N);J$28,U,N;D	N,N;C	F,(H)(N);C	U,(H)(K);aq:C	I,80(G);A	U,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn4486(SB),$128-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),U;C	80(E),j;C	j,96a;W$16,j,V;C	V,80(E);W$4,j,V;D	V,V;C	c,(U)(V);u	·_consts+248(SB),(V,f);C(U)(V),V;C(U)(f),U;W$4,j,P;A	F,H;A	G,I;A	N,F;A	K,G;A	V,K;A	U,N;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;C P,40a;O ·gcasmFwdFn4756(SB);C 48a,E
A	m+0(FP),U
C	40(U),j;M	j,a2;C	E,100a;A	32(U),I;J$16,E,F;D	F,F;A	F,104a;C(I)(F),F
C	l1+12(FP),G
D	G,G;C	F,(I)(G);J$1,F,H;A	U,E;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;A	32(I),G
C	l0+8(FP),K
D	K,K;C	E,(G)(K);A	104a,K;C(G)(K),K;AF$1,K;n	a0;A	G,112a;J$1,K,F;C	100a,G;J$20,G,G;A	E,H;A	I,E;A	G,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),I
A	112a,G;a0:C	100a,H;J$4,H,F;D	F,F;C(G)(F),F;AL$6,F,a3;AI$7,F,a1;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
R	a3;a1:A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),F;T	F,a3;a2:A	c,E
C E,r0+32(FP)
Y(Z)
a3:C	96a,H;C	H,80(I)
C	l3+20(FP),E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn4552(SB),$16-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
r(E),AO;A$10434,F;W	F,H,F;Q$281,F;AP	a1;A$10598,F;W	F,H,F;A	32(E),G;A$10596,K;Q	K,H;AC	NE,K;Q$9,F;AC	HI,F;AH	F,K;n	a0;D	I,I;C	c,(G)(I);A	·_consts+264(SB),I;J	H<<1,I,H;D	H,H;AD(G)(H),H;AE$983040,H,I;AE$65536,H,F;Q$57344,H;v	HI,I,H,I;Q$61440,H;v	HI,F,I,H;R	a2;a0:A	·_consts+264(SB),F;J	H<<1,F,H;D	H,H;AD(G)(H),H;D	I,I;AE$983040,H,F;AE$65536,H,K;Q$57344,H;v	HI,F,H,F;Q$61440,H;v	HI,K,F,H;C	H,(G)(I);A$8419,E
C E,r0+16(FP)
Y(Z)
a1:A	c,H;a2:A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn4786(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
A	32(E),N;J$9,I,P;D	P,P;d(N)(P),P;T	P,a0;D	I,P;C(N)(P),P;D	P,P;C(N)(P),U;J$1,U,U;C	U,(N)(P);a0:J$9,F,P;D	P,P;d(N)(P),P;T	P,a1;D	F,P;C(N)(P),P;D	P,P;C(N)(P),U;J$1,U,U;C	U,(N)(P);a1:
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
J$4,H,P;D	P,P;d(N)(P),P;AL$6,P,a2;D	H,P;C(N)(P),U;J$1,U,U;C	U,(N)(P);a2:
A	E,m+0(FP)
C	K,l4+24(FP)
A$8418371,I;A$3,F;A	H,G;A	K,H;A E,8a;S(H,I),16a;S(F,G),24a;O ·Fn11554(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3
C	l4+24(FP),H
A$8884994,I;A$5,F
C	l1+12(FP),G
A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11557(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3;A	32(E),K
C	l2+16(FP),G
D	G,N;A(K)(N),K;CBZ	K,a4
C	l4+24(FP),H
A$8603347,I;A$3,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11557(SB)
A	m+0(FP),E
C	40(E),K;M	K,a3
C	l3+20(FP),K
AQ$16,K,$16,G
C	l4+24(FP),H
A$8577833,I;A$5,F;A E,8a;S(H,I),16a;C F,24a;A G,32a;O ·gcasmFwdFn11550(SB)
A	m+0(FP),K
C	40(K),K;T	K,a4;a3:
Y(Z)
a4:
Y(Z)

TEXT ·Fn4862(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
r(E),AO;M	I,a0;A	32(E),H;A$2,E;R	a6;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
J$20,I,H;C	H,68a;A$8693501,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;M	E,a1
A	m+0(FP),I
A	32(I),H
C	l1+12(FP),I
C	l2+16(FP),F
C	l3+20(FP),G
A$1,E;R	a6;a1:
A	m+0(FP),E
C	68a,H;A$8405343,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;M	E,a2
A	m+0(FP),I
A	32(I),H
C	l1+12(FP),I
C	l2+16(FP),F
C	l3+20(FP),G
A$2,E;R	a6;a2:
A	m+0(FP),E
C	68a,H;A$8711136,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;M	E,a3
A	m+0(FP),I
A	32(I),H
C	l1+12(FP),I
C	l2+16(FP),F
C	l3+20(FP),G
A$3,E;R	a6;a3:
A	m+0(FP),E
C	68a,H;A$8421897,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;M	E,a4
A	m+0(FP),I
A	32(I),H
C	l1+12(FP),I
C	l2+16(FP),F
C	l3+20(FP),G
A$4,E;R	a6;a4:
A	m+0(FP),E
C	68a,H;A$8811225,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;T	E,a5;A$-1,E;R	a7;a5:
A	m+0(FP),I
A	32(I),H
C	l1+12(FP),I
C	l2+16(FP),F
C	l3+20(FP),G
A$5,E;a6:A	·_consts+272(SB),K;C	E,(H)(K);J	F,G,F;D	F,F;J$20,I,G;Q$0,I;v	NE,G,c,I;C	I,(H)(F);A	c,E;a7:
C E,r0+32(FP)
Y(Z)

TEXT ·Fn5073(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	aa;a0:
A	E,m+0(FP)
C	G,68a;A	32(E),K;W$16,G,N;C	N,80(E);D	H,P;C(K)(P),P;M	P,a2;T	F,a1;A$-1,H;R	a7;a1:J$24,H,G;D	G,G;C(K)(G),G;J$4,G,G;D	G,G;C(K)(G),G;D	N,P;C	G,(K)(P);A	c,H;A$9048228,I;A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;A	G,E;C	68a,G;A$-1,H;R	a7;a2:J$8,P,N;D	N,N;C(K)(N),N;Q$1,N;AP	a4;T	F,a3;A$-1,H;R	a7;a3:A	c,H;A$8505515,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;A	G,E;C	68a,G;A$-1,H;R	a7;a4:D	P,F;C(K)(F),H;J$76,H,F;D	F,F;C(K)(F),F;u	56(E),(K,N);s	N,F;AA	a9;J	F<<4,K,F;u(F),(F,t);A	Ty3(SB),K;s	K,F;k	a8
C	I,l1+12(FP)
A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;T	F,a6;a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:A	32(I),H
C	l1+12(FP),F
J$8,F,G;D	G,G;A$4,K;C	K,(H)(G);D	F,F;D	E,G;A	G,(H)(F);A	I,E;C	68a,G;A	c,H;a7:C	G,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a8:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn5074(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	aa;a0:
A	E,m+0(FP)
C	G,68a;A	32(E),K;W$16,G,N;C	N,80(E);D	H,P;C(K)(P),P;M	P,a2;T	F,a1;A$-1,H;R	a7;a1:J$24,H,G;D	G,G;C(K)(G),G;J$4,G,G;D	G,G;C(K)(G),G;D	N,P;C	G,(K)(P);A	c,H;A$9048228,I;A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;A	G,E;C	68a,G;A$-1,H;R	a7;a2:J$8,P,N;D	N,N;C(K)(N),N;Q$1,N;AP	a4;T	F,a3;A$-1,H;R	a7;a3:A	c,H;A$8505515,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;A	G,E;C	68a,G;A$-1,H;R	a7;a4:D	P,F;C(K)(F),H;J$60,H,F;D	F,F;C(K)(F),F;u	56(E),(K,N);s	N,F;AA	a9;J	F<<4,K,F;u(F),(F,t);A	Ty3(SB),K;s	K,F;k	a8
C	I,l1+12(FP)
A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;T	F,a6;a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:A	32(I),H
C	l1+12(FP),F
J$8,F,G;D	G,G;A$4,K;C	K,(H)(G);D	F,F;D	E,G;A	G,(H)(F);A	I,E;C	68a,G;A	c,H;a7:C	G,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a8:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:R	aa

TEXT ·Fn508(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;J$28,H,P;D	P,P;C(N)(P),P;Q$1,P;k	a1;A	·_consts+40(SB),P;J$56,H,U;D	U,U;d(N)(U),U;J$48,H,j;C(N)(P),P;Q$8,U;k	a5;T	P,a4;D	j,U;C(N)(U),U;J$16,U,U;D	U,U;C(N)(U),U;Q	P,U;n	a4;J$16,P,V;D	V,V;d(N)(V),V;AI$0,V,a7;J$312,U,V;D	V,V;C(N)(V),V;T	V,a0;J$328,U,U;D	U,U;C(N)(U),U;W$1,V,V;R	aa;a0:A	c,V;R	a8;a1:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a2;A$1,H;A	c,I;A	c,F;A	c,G;A	c,K;R	a3;a2:
Y(Z)
a3:A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;M	N,a2;a4:
Y(Z)
a5:M	P,a6;A$9,H;A$1,I;A	c,F;A$18,G;A	j,K;R	a3;a6:J$4,P,P;D	P,P;C(N)(P),N;J$20,N,F;A$3,H;A$1,I;A	c,G;A	j,K;R	a3;a7:J$8,U,U;D	U,U;C(N)(U),U;Q	P,U;AC	EQ,V;n	a8;M	U,a7;a8:M	V,a4;R	a5;a9:J$4,U,U;W$1,V,V;aa:D	U,f;C(N)(f),f;Q	P,f;AC	EQ,f;n	ab;M	V,a9;A	f,V;R	a8;ab:A	f,V;R	a8

TEXT ·Fn5101(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;C	80(E),K;W$16,K,N;C	N,80(E);D	H,P;C(G)(P),P;T	P,a1;D	P,P;C(G)(P),P;T	P,a1;D	P,H;C(G)(H),H;J$4,P,F;D	F,F;C(G)(F),F;J$8,P,N;D	N,N;C(G)(N),N;J$8,I,P;D	P,P;C	N,(G)(P);J$4,I,P;D	P,P;C	F,(G)(P);D	I,I;C	H,(G)(I);AH$65280,N;k	a0;A	c,H;R	a3;a0:D	H,H;C(G)(H),I;J$1,I,I;C	I,(G)(H);A	c,H;R	a3;a1:T	F,a2;A$-1,H;R	a3;a2:
A	E,m+0(FP)
C	K,68a;J$24,H,K;D	K,K;C(G)(K),K;J$4,K,K;D	K,K;C(G)(K),K;D	N,P;C	K,(G)(P);A	c,H;A$9048228,I;A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a4;A	G,E;C	68a,K;A$-1,H;a3:C	K,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a4:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn5102(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),G;C	80(E),K;W$16,K,N;C	N,80(E);D	H,P;C(G)(P),P;T	P,a1;D	P,P;C(G)(P),P;T	P,a1;J$16,P,H;D	H,H;C(G)(H),H;J$20,P,F;D	F,F;C(G)(F),F;J$24,P,N;D	N,N;C(G)(N),N;J$8,I,P;D	P,P;C	N,(G)(P);J$4,I,P;D	P,P;C	F,(G)(P);D	I,I;C	H,(G)(I);AH$65280,N;k	a0;A	c,H;R	a3;a0:D	H,H;C(G)(H),I;J$1,I,I;C	I,(G)(H);A	c,H;R	a3;a1:T	F,a2;A$-1,H;R	a3;a2:
A	E,m+0(FP)
C	K,68a;J$24,H,K;D	K,K;C(G)(K),K;J$4,K,K;D	K,K;C(G)(K),K;D	N,P;C	K,(G)(P);A	c,H;A$9048228,I;A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a4;A	G,E;C	68a,K;A$-1,H;a3:C	K,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a4:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn5118(SB),$96-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	ab;a0:
A	E,m+0(FP)
A	32(E),G;W$32,F,F;C	F,80(E);W$8,H,F;D	F,F;C(G)(F),K;T	K,a6
C	H,l0+8(FP)
D	K,N;C(G)(N),N;T	N,a5;A	F,80a;C	N,76a;D	N,K;C(G)(K),K;T	K,a2;J$4,K,P;D	P,P;C(G)(P),P;J$48,P,P;D	P,P;C(G)(P),G;u	56(E),(P,U);s	U,G;AA	aa;J	G<<4,P,G;u(G),(G,t);A	Ty2(SB),P;s	P,G;k	a9;A(t),F;A	K,H;A$1,I;O(F)
A	m+0(FP),F
C	40(F),G;M	G,a7;M	E,a1;A	32(F),G;A	F,E
C	l0+8(FP),H
A	80a,F;C	76a,N;R	a2;a1:A	F,E;A	c,H;A$2,I;A$8490892,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),E
C	40(E),K;M	K,a7;A	32(E),G
C	l0+8(FP),H
A	80a,F;C	76a,N;a2:J$4,N,I;D	I,I;C(G)(I),I;T	I,a3;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a7;C	76a,N;a3:A	N,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a7;A	32(E),I;A	80a,F;C(I)(F),I;M	I,a4
C	l0+8(FP),H
R	a6;a4:A	I,K;a5:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a7
C	l0+8(FP),H
a6:A E,8a;C H,16a;O ·gcasmFwdFn13600(SB)
A	m+0(FP),I
C	40(I),F;T	F,a8;a7:
Y(Z)
a8:C	80(I),E;J$32,E,E;C	E,80(I)
Y(Z)
a9:A	G,E;A	P,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn5131(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;Q$2097152,H;Aj	a0;AH$2097151,H;k	a0;A	·_consts+280(SB),N;A$28,P;C	P,(K)(N);a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	G,l3+20(FP)
M	H,a1;A	·_consts+280(SB),N;A$28,P;C	P,(K)(N);A$-1,N;R	a5;a1:J$24,H,N;Q	N,H;Aa	a2;A	·_consts+280(SB),N;A$48,P;C	P,(K)(N);A$-1,N;R	a5;a2:
C	F,l2+16(FP)
A	N,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;M	E,a3;A	·_consts+280(SB),G;A$48,K;C	K,(F)(G);A$-1,E;R	a4;a3:A	F,88a;J$16,E,G;D	G,G
C	l0+8(FP),K
C	K,(F)(G);J$8,E,G;D	G,G;A	c,(F)(G);J$4,E,G;D	G,G;A$34,N;C	N,(F)(G);D	E,G;A$3,N;C	N,(F)(G);J$24,E,H;C	H,76a;A	I,E;A	c,I;A	K,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB)
A	m+0(FP),I
A	88a,F;C	76a,E;a4:
C	l0+8(FP),H
C	l1+12(FP),I
C	l3+20(FP),G
A	E,N;A	F,K
A	m+0(FP),E
C	l2+16(FP),F
a5:AF$1,N;n	aa;C	N,80a;D	F,I;A$1,F;C	F,(K)(I);A$20,H;A E,8a;C H,16a;O ·gcasmFwdFn38022(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;T	E,a6;W$4,E,G;D	G,G;d(F)(G),G;AH$3,G;n	a6;C	E,84a;A	F,96a;A	E,H;A$20,F;A	I,E;A	c,I;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB);C	84a,E
A	m+0(FP),I
A	96a,F;a6:
C	l1+12(FP),G
D	G,G;C	E,(F)(G);M	E,a9;C	80a,G;W$8,G,K;D	K,K;C(F)(K),K
C	l0+8(FP),N
Q	K,N;n	a7;A	·_consts+280(SB),H;A$28,I;C	I,(F)(H);R	a8;a7:W$24,G,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),F;a8:
C	l3+20(FP),H
D	H,H;A$9107813,I;C	I,(F)(H);A	c,E
C E,r0+24(FP)
Y(Z)
a9:J$16,E,H;D	H,H;C	80a,I;C	I,(F)(H);J$4,E,H;D	H,H
C	l0+8(FP),I
C	I,(F)(H);D	E,H;J$4,E,I;C	I,(F)(H);A$1,E
C E,r0+24(FP)
Y(Z)
aa:D	G,H;A$8694960,I;C	I,(K)(H);A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn5143(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;C	80(E),F;W$48,F,G;C	G,80(E);J$28,H,G;D	G,G;C(I)(G),G;Q$1,G;n	a0;A	c,H;R	a7;a0:J$56,H,G;D	G,G;d(I)(G),G;Q$6,G;n	a1;A	c,H;R	a7;a1:J$48,H,G;D	G,G;C(I)(G),H;J$16,H,G;D	G,G;C(I)(G),I;M	I,a2;A	c,H;R	a7;a2:
A	E,m+0(FP)
C	F,64a;C	H,80a;A E,8a;C H,16a;O ·gcasmFwdFn5238(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a6;T	E,a5;C	E,76a;A	32(I),G;A	·_consts+288(SB),K;J$8,E,N;D	N,N;C(G)(K),K;A(G)(N),N;AW	N,a3;C	K,92a;A	E,H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn13772(SB);A 24a,E
A	m+0(FP),I
A	32(I),G;C	92a,K;A	E,N;C	76a,E;a3:J$48,K,P;D	P,P;A	·_consts+296(SB),U;A(G)(U),U;J$60,K,K;D	K,K;D(G)(K),K;C(G)(P),P;AB	N,U,N;A	N,96a;AW	K,a4;A	G,112a;C	P,88a;A	K,104a;O Hp9(SB);C	76a,E
A	m+0(FP),I
A	112a,G;A	104a,K;A	96a,N;C	88a,P;a4:CBZ	K,ai;UDIV	K,N,U;MSUB	K,N,U,K;J	K<<2,P,K;D	K,K;C(G)(K),K;M	K,ad;A	c,E;R	a8;a5:A	I,E;C	64a,F;A	c,H;R	a7;a6:A	c,E
C E,r0+16(FP)
Y(Z)
a7:C	F,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a8:M	E,a9;A	I,E;C	64a,F;A	c,H;R	a7;a9:J$296,E,F;D	F,F;d(G)(F),F;T	F,aa;A	I,E;C	64a,F;A	c,H;R	a7;aa:A	·_consts+304(SB),F;d(G)(F),F;Q$1,F;n	ab;A	I,E;C	64a,F;A$1,H;R	a7;ab:C	64a,F;W$40,F,K;W$8,F,N;D	N,N;A	c,(G)(N);W$16,F,N;D	N,N;A	c,(G)(N);W$24,F,N;D	N,N;A	c,(G)(N);W$32,F,N;D	N,N;A	c,(G)(N);D	K,N;A	c,(G)(N);C	80a,N;J$4,N,P;D	P,P;d(G)(P),P;AL$6,P,ac;D	N,P;C(G)(P),U;J$1,U,U;C	U,(G)(P);ac:C	K,68a;W$20,F,F;D	F,F;C	N,(G)(F);A	E,H;A	I,E;A	K,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn5237(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a6;C	E,84a;A	F,E;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn13768(SB)
A	m+0(FP),I
C	40(I),F;M	F,a6;C	84a,G;Q$0,G;AC	EQ,H;A	I,E;C	64a,F;R	a7;ad:D	K,P;A(G)(P),P;s	N,P;k	ae;J$8,K,P;D	P,P;C(G)(P),P;Q	P,E;n	ag;J$16,P,U;D	U,U;C(G)(U),F;J$16,E,U;D	U,U;C(G)(U),U;Q	F,U;k	ae;C	K,72a;J$20,P,H;J$20,E,G;A	I,E;A	G,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37983(SB);C 32a,E
A	m+0(FP),G
A	32(G),K;T	E,af;C	76a,E;A	G,I;A	96a,N;A	K,G;C	72a,K;ae:J$12,K,K;D	K,K;C(G)(K),K;M	K,ad;A	c,E;R	a8;af:A	G,I;A	K,G;C	72a,K;ag:J$16,K,F;D	F,F;J$20,K,K;D	K,K;d(G)(K),K;C(G)(F),F;Q$1,K;n	ah;A	F,E;R	a8;ah:J$16,F,F;D	F,F;C(G)(F),E;R	a8;ai:O	Tdiv(SB);AU$0

TEXT ·Fn5295(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,76a;W$16,K,N;C	N,80(E);J$28,H,N;D	N,N;C(G)(N),N;Q$1,N;k	a3;J$56,H,N;D	N,N;d(G)(N),N;J$48,H,H;Q$4,N;n	a0
C	I,l1+12(FP)
C	H,84a;W$8,K,I;C	I,80a;A$1,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;T	E,a2;A	32(G),E
C	l1+12(FP),I
C	76a,K;C	80a,H;A	E,F;A	G,E;A	F,G;a0:D	H,H;d(G)(H),H;AH$127,H;k	a1;J$8,I,H;D	H,H;A$3,I;C	I,(G)(H);R	a5;a1:J$8,I,H;D	H,H;A$2,I;C	I,(G)(H);R	a5;a2:A	G,E;A$9,H;A$1,I;C	84a,F;R	a4;a3:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a6;A$1,H;A	c,I;A	c,F;a4:A	c,G;A	F,K;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),P;M	P,a6;A	N,E;C	76a,K;a5:C	K,80(E)
Y(Z)
a6:
Y(Z)

TEXT ·Fn5298(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,76a;W$16,K,N;C	N,80(E);J$28,H,N;D	N,N;C(G)(N),N;Q$1,N;k	a3;J$56,H,N;D	N,N;d(G)(N),N;J$48,H,H;Q$4,N;n	a0
C	I,l1+12(FP)
C	H,84a;W$8,K,I;C	I,80a;A$1,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;T	E,a2;A	32(G),E
C	l1+12(FP),I
C	76a,K;C	80a,H;A	E,F;A	G,E;A	F,G;a0:D	H,H;C(G)(H),H;A$65535,F;Q	F,H;k	a1;J$8,I,H;D	H,H;A$3,I;C	I,(G)(H);R	a5;a1:J$8,I,H;D	H,H;A$2,I;C	I,(G)(H);R	a5;a2:A	G,E;A$9,H;A$1,I;C	84a,F;R	a4;a3:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a6;A$1,H;A	c,I;A	c,F;a4:A	c,G;A	F,K;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),P;M	P,a6;A	N,E;C	76a,K;a5:C	K,80(E)
Y(Z)
a6:
Y(Z)

TEXT ·Fn5300(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,76a;W$16,K,N;C	N,80(E);J$28,H,N;D	N,N;C(G)(N),N;Q$1,N;k	a2;J$56,H,N;D	N,N;d(G)(N),N;J$48,H,H;Q$4,N;n	a0
C	I,l1+12(FP)
C	H,84a;W$8,K,I;C	I,80a;A$1,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11526(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a5;T	E,a1;A	32(G),E
C	l1+12(FP),I
C	76a,K;C	80a,H;A	E,F;A	G,E;A	F,G;a0:D	H,H;A(G)(H),H;J$8,I,F;D	F,F;A$4,N;C	N,(G)(F);D	I,I;w$127,H,H;A	H,(G)(I);R	a4;a1:A	G,E;A$9,H;A$1,I;C	84a,F;R	a3;a2:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a5;A$1,H;A	c,I;A	c,F;a3:A	c,G;A	F,K;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),P;M	P,a5;A	N,E;C	76a,K;a4:C	K,80(E)
Y(Z)
a5:
Y(Z)

TEXT ·Fn5557(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A l2+16(FP),F
A	32(E),I;J$4,H,F;D	F,F;C(I)(F),F;J$4,F,G;D	G,G;C(I)(G),K;T	K,a3;J$8,F,F;D	F,F;d(I)(F),N;A	N,P;AL$0,P,a6;AL$1,P,a3
A	E,m+0(FP)
C	H,l0+8(FP)
A	G,80a;A	F,72a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn22901(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a5;Q$100,E;k	a0;A$1,E;R	a4;a0:A	32(I),K;Q$101,E;n	a2;Q$1,E;k	a1;A	80a,F;C(K)(F),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn22903(SB);C 24a,E
A	m+0(FP),E
C	40(E),I;M	I,a5;A	32(E),K;A	E,I;a1:
C	l0+8(FP),N
J$64,N,P;D	P,P;C(K)(P),H;A	I,E;A	N,I;A$9121568,F;A$233,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn5529(SB)
A	m+0(FP),K
C	40(K),K;M	K,a5;R	a3;a2:A	72a,F;d(K)(F),G;AE$2,G,G;r	G,(K)(F);A	80a,F;C(K)(F),H;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn22903(SB);C 24a,E
A	m+0(FP),I
C	40(I),I;M	I,a5;a3:A	c,E;a4:
C E,r0+24(FP)
Y(Z)
a5:A	c,E
C E,r0+24(FP)
Y(Z)
a6:w$254,N,H;r	H,(I)(F);A$1,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn5709(SB),$112-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;W$16,G,K;A	32(E),N;C	K,80(E);A$4097,P;Q	P,F;k	a3;J$4,H,P;D	P,P;C(N)(P),P;J$32,P,U;J$20,P,j;D	j,j;D	U,U;J$8,P,V;D	V,V;C(N)(j),f;C(N)(U),X;C(N)(V),g;AI$2,g,a1;Q	f,X;Aj	a0;A$3,H;R	ac;a0:J$16,P,l;D	l,l;C(N)(l),l;J	X<<4,l,l;J$8,l,l;R	aw;a1:Q	f,X;Aj	a2;A$3,H;R	ac;a2:J$16,P,l;D	l,l;C(N)(l),l;J	X<<5,l,l;J$8,l,l;R	a6;a3:A$-1,H;a4:C	G,80(E);A	H,E
C E,r0+24(FP)
Y(Z)
a5:J$32,l,l;a6:D	l,y;d(N)(y),y;M	y,a7;J$1,X,X;Q	X,f;k	a5;A$3,H;R	ac;a7:Q	f,X;Aj	a8;A$3,H;R	ac;a8:AI$2,g,a9;D	K,K;D	X,f;A	f,(N)(K);R	ab;a9:J$16,P,f;D	f,f;C(N)(f),f;J	X<<5,f,f;J$24,f,X;D	X,X;C(N)(X),X;T	X,aa;W$4,G,K;D	K,K;C	X,(N)(K);A$1,H;R	ac;aa:J$16,f,f;D	f,f;A(N)(f),f;D	K,K;A	f,(N)(K);ab:A$2,H;ac:Q$3,H;n	ae;C(N)(j),K;C(N)(U),j;C(N)(V),V;AI$2,V,ad;Q	K,j;AA	af;J$16,P,f;D	f,f;C(N)(f),f;J	j<<4,f,f;J$8,f,f;R	au;ad:Q	K,j;AA	af;J$16,P,f;D	f,f;C(N)(f),f;J	j<<5,f,f;J$8,f,f;R	aj;ae:A	c,H;R	a4;af:W$4,G,K;D	K,K;C(N)(K),K;J$16,K,P;D	P,P;C(N)(P),U;Q$4095,U;Aa	ag;A	c,H;R	a4;ag:
A	E,m+0(FP)
C	I,l1+12(FP)
A	N,96a;C	G,80a;C	K,84a;A	P,88a;A	I,H;A	c,I;A$4097,F;A E,8a;S(H,I),16a;C F,24a;O Hp26(SB);A	88a,G;A	96a,K;C(K)(G),G;Q$4095,G;A$4095,N;v	HS,N,G,F;T	F,ah;C	F,76a;C	84a,G;J$20,G,I
A	m+0(FP),E
C	l1+12(FP),H
A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	76a,F;A	96a,K;ah:
C	l1+12(FP),I
J	I,F,I;D	I,I;r	c,(K)(I)
A	m+0(FP),E
C	80a,G;A$4097,H;R	a4;ai:J$32,f,f;aj:D	f,X;d(N)(X),X;M	X,ak;J$1,j,j;Q	j,K;k	ai;R	af;ak:Q	K,j;AA	af;W$1,K,f;AI$2,V,al;Q	f,j;n	am;J$16,P,P;D	P,P;C(N)(P),P;J	j<<4,P,P;J$24,P,P;J$1,j,j;R	ar;al:Q	f,j;n	am;J$16,P,P;D	P,P;C(N)(P),P;J	j<<5,P,P;J$40,P,P;J$1,j,j;R	ao;am:C	K,(N)(U);R	af;an:J$32,P,P;ao:D	P,V;d(N)(V),V;M	V,ap;J$1,j,j;Q	j,K;k	an;R	am;ap:A	j,K;R	am;aq:J$16,P,P;ar:D	P,V;d(N)(V),V;M	V,as;J$1,j,j;Q	j,K;k	aq;R	am;as:A	j,K;R	am;at:J$16,f,f;au:D	f,X;d(N)(X),X;M	X,ak;J$1,j,j;Q	j,K;k	at;R	af;av:J$16,l,l;aw:D	l,y;d(N)(y),y;M	y,a7;J$1,X,X;Q	X,f;k	av;A$3,H;R	ac

TEXT ·Fn5744(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,88a;W$48,K,N;C	N,92a;C	N,80(E);W$4,K,N;D	N,N;A	N,96a;C	c,(G)(N);W$16,K,N;D	N,N;A	c,(G)(N);J$28,H,N;D	N,N;C(G)(N),H;W$32,K,N;D	N,N;W$4,K,P;C	P,(G)(N);W$28,K,N;D	N,N;W$16,K,P;C	P,(G)(N);W$32,K,F;A$8805251,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn11538(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a1;AF$1,E;k	a0;A	G,F;C	88a,P;R	a3;a0:A	G,E;A E,8a;O ·gcasmFwdFn5844(SB)
A	m+0(FP),E
C	40(E),H;M	H,a1;A	32(E),F;A	96a,G;C(F)(G),H;C	88a,F;W$8,F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn5852(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a1;A	32(F),K
C	l1+12(FP),N
J$8,N,N;D	N,N;C	88a,P;W$8,P,U;D	U,U;Q$0,E;A$2,j;A$3,V;v	NE,j,V,j;C	j,(K)(N);C(K)(U),N;T	N,a3;A	U,96a;C	92a,G;D	G,P;C	N,(K)(P);A	·_consts+312(SB),N;C(K)(N),H;A	F,E;A	c,I;A$8635152,F;A E,8a;C H,16a;A I,24a;S(F,G),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),E
C	40(E),K;M	K,a1;A	32(E),I;A	96a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),F;T	F,a2;a1:
Y(Z)
a2:A	I,F;C	88a,P;a3:C	P,80(F)
Y(Z)

TEXT ·Fn5807(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;J$28,H,N;D	N,N;C(K)(N),N;M	N,a3;J$16,H,N;D	N,N;C(K)(N),N;J$20,N,P;D	P,P;C(K)(P),P;D	P,P;C(K)(P),P;W	P,N,N;D	N,N;C(K)(N),N;T	N,a2;J$122,N,P;D	P,P;AD(K)(P),P;AL$3,P,a1;AL$0,P,a0;A	·_consts+320(SB),N;C(K)(N),H;A	c,I;A$9067617,F;A	c,G;A E,8a;C H,16a;A I,24a;S(F,G),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),K
C	40(K),K;M	K,a4
Y(Z)
a0:J$12,N,E;D	E,E;D(K)(E),E;J$8,I,H;D	H,H;A$4,F;C	F,(K)(H);D	I,H;A	E,(K)(H)
Y(Z)
a1:A	·_consts+320(SB),N;C(K)(N),H;A	c,I;A$9320978,F;A	c,G;A E,8a;C H,16a;A I,24a;S(F,G),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),K
C	40(K),K;M	K,a4
Y(Z)
a2:A	·_consts+320(SB),N;C(K)(N),H;A	c,I;A$8521345,F;A	c,G;A E,8a;C H,16a;A I,24a;S(F,G),32a;O ·gcasmFwdFn11991(SB);C 40a,E
A	m+0(FP),K
C	40(K),K;M	K,a4
Y(Z)
a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;T	H,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn5831(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;J$24,H,G;D	G,G;C(F)(G),K;T	K,a1;J$123,K,N;D	N,N;d(F)(N),N;AL$0,N,a1;A	G,64a;J$92,K,N;D	N,N;C(F)(N),P;J$4,H,U;D	U,U;Q$1,P;A$1,j;v	LE,j,P,P;W$1,P,P;C	P,(F)(N);C(F)(U),N;T	N,a0;D	H,P;C(F)(P),P;J$220,P,U;D	U,U;C(F)(U),U;Q	N,U;n	a0;J$224,P,P;D	P,P;C(F)(P),P;Q	N,P;n	a0;J$80,K,K;D	K,K;C(F)(K),K;Q	N,K;n	a0;A	N,H;A$3,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11207(SB);C 24a,E
A	m+0(FP),E
C	40(E),F;M	F,a2;A	32(E),F
C	l0+8(FP),H
A	64a,G;a0:C(F)(G),I;J$122,I,K;D	K,K;d(F)(K),K;AI$5,K,a1;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn5829(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;A	32(E),I;A	64a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2;A	32(E),F
C	l0+8(FP),H
a1:D	H,I;C(F)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn5828(SB)
A	m+0(FP),E
C	40(E),I;M	I,a2
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;T	I,a3;a2:
Y(Z)
a3:
Y(Z)

TEXT ·Fn5835(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),N;J$8,H,P;D	P,P;d(N)(P),U;T	F,a0;J$24,F,j;D	j,j;C(N)(j),j;R	a1;a0:A	c,j;a1:Q$0,j;v	EQ,U,c,U;T	U,a3;D	H,F;C(N)(F),F;J$4,H,H;D	H,H;C(N)(H),H;C(N)(P),G;J$8,I,K;D	K,K;C	G,(N)(K);J$4,I,K;D	K,K;C	H,(N)(K);D	I,H;C	F,(N)(H);AH$65280,G;n	a2;D	F,H;C(N)(H),I;J$1,I,I;C	I,(N)(H);a2:A	c,E
C E,r0+24(FP)
Y(Z)
a3:
A	E,m+0(FP)
C	I,l1+12(FP)
J$8,I,P;D	P,P;A	P,80a;A$1,U;C	U,(N)(P);J$16,H,P;D	P,P;C(N)(P),P;J$16,P,U;D	U,U;C(N)(U),N;J$20,P,P;A	I,H;A	P,I;A	G,K;A	F,G;A	N,F;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn9461(SB)
A	m+0(FP),E
C	40(E),N;M	N,a4;A	32(E),I;A	·_consts+176(SB),F;C(I)(F),I;T	I,a6
C	l1+12(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:A	c,E
C E,r0+24(FP)
Y(Z)
a5:A	32(I),H;A	80a,I;C	c,(H)(I);A$-1,E
C E,r0+24(FP)
Y(Z)
a6:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn5838(SB),$112-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$9,H,F;D	F,F;d(I)(F),F;T	F,a0;D	H,F;C(I)(F),F;D	F,F;C(I)(F),G;J$1,G,G;C	G,(I)(F);a0:J$16,H,F;D	F,F;C(I)(F),G;T	G,a4;J$4,G,K;D	K,K;d(I)(K),K;AL$6,K,a2
A	E,m+0(FP)
A	F,88a;C	G,84a;J$16,G,F;D	F,F;C(I)(F),I;C	I,80a;J$28,I,I;w$-8,I,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),G;J$16,E,K;D	K,K;C	80a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a1;C	E,76a;A	G,96a;J$20,E,H;C	84a,G;J$20,G,G;A	I,E;A	G,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	76a,E;C	80a,F;A	96a,G;a1:J	F,E,H;J$20,H,H;D	H,H;r	c,(G)(H);A	88a,F;A	G,I;A	E,G;a2:C	G,(I)(F);R	a4;a3:
Y(Z)
a4:
Y(Z)

TEXT ·Fn6022(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),N;C	96(E),P;W	P,N,P;Q$65536,P;AV	a0;O Hp24(SB);R	a9;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
A	32(E),P;W$32,N,N;C	N,80(E);A	·_consts+328(SB),N;C	c,(P)(N);A	·_consts+336(SB),N;C	c,(P)(N);A$9325814,H;A$8927992,F;A$1,G;A	I,K;A$12,I;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11939(SB);C 40a,E
A	m+0(FP),E
C	40(E),N;M	N,a4;A	32(E),G;A	·_consts+344(SB),K;A	c,(G)(K);A	·_consts+352(SB),K;C	c,(G)(K);A$23316272,H
C	l1+12(FP),I
C	l0+8(FP),F
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13406(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A$8573104,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37990(SB);C 24a,E;T	E,a1;A	c,E;R	a2;a1:A$10087,E;a2:M	E,a3
A	m+0(FP),H
R	a6;a3:
A	m+0(FP),F
u	56(F),(G,K);C	E,N;s	K,N;AA	a8;J	N<<4,G,G;u(G),(E,t);A	Ty15(SB),H;s	H,E;k	a7;A(t),H;A	F,E;O(H)
A	m+0(FP),H
C	40(H),I;T	I,a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:T	E,a6;A	32(H),I;J$8,E,F;D	F,F;A$4566,G;C	G,(I)(F);J$4,E,F;D	F,F;A$4567,G;C	G,(I)(F);D	E,F;A$4568,G;C	G,(I)(F);a6:C	80(H),I;J$32,I,I;C	I,80(H);A	c,E
C E,r0+16(FP)
Y(Z)
a7:A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn6038(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),I;C	96(E),F;W	F,I,F;Q$65536,F;AV	a0;O Hp24(SB);R	ab;a0:
A	E,m+0(FP)
A	32(E),F;W$32,I,I;C	I,80(E);J$28,H,I;D	I,I;C(F)(I),I;M	I,a6;A	·_consts+328(SB),I;d(F)(I),I;T	I,a5;A	·_consts+360(SB),I;C(F)(I),I;M	I,a1;A	E,H;R	a7;a1:A	·_consts+368(SB),I;d(F)(I),I;M	I,a2;A	·_consts+376(SB),I;C(F)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn14247(SB)
A	m+0(FP),E
C	40(E),I;M	I,a8;a2:A E,8a;O ·gcasmFwdFn14248(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a8;T	E,a7;A	32(H),I;A	·_consts+360(SB),F;C(I)(F),I;C	I,52a;A	H,E;A E,8a;O ·gcasmFwdFn14249(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a8;u	56(H),(F,G);C	52a,K;s	G,K;AA	aa;J	K<<4,F,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	a9;A(t),I;A	E,F;A	H,E;A	F,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a8;A	32(E),I;A	·_consts+360(SB),F;C(I)(F),F;M	F,a3;A	E,H;R	a7;a3:A	·_consts+368(SB),F;d(I)(F),F;AI$0,F,a4;A	E,H;R	a7;a4:A	·_consts+376(SB),F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn14247(SB)
A	m+0(FP),I
C	40(I),F;M	F,a8;A	I,H;R	a7;a5:A	E,H;R	a7;a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),I;M	I,a8;a7:C	80(H),E;J$32,E,E;C	E,80(H)
Y(Z)
a8:
Y(Z)
a9:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:R	ab

TEXT ·Fn605(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),F;C	80(E),G;C	G,88a;W$16,G,G;C	G,80(E);u	·_consts+48(SB),(G,K);C(F)(G),H;C(F)(K),I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17524(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ac;A	32(F),N;C	88a,P;W$4,P,U;D	U,U;C	E,(N)(U);M	E,a0;A	c,H;R	ae;a0:W$4,P,j;Q$4,P;n	a1;D	j,V;C(N)(V),V;R	a2;a1:A	c,V;a2:T	V,a3;J$8,V,V;R	a4;a3:A	c,V;a4:M	V,a5;A	c,f;R	a6;a5:D	V,f;C(N)(f),f;a6:A	U,96a;M	V,a7;A	c,N;R	a8;a7:J$4,V,V;D	V,V;C(N)(V),N;a8:A	F,E;A$24145020,H
C	l0+8(FP),I
A	j,F;A	f,G;A	N,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn17447(SB);C 40a,E
A	m+0(FP),N
C	40(N),P;M	P,ac;M	E,a9;A	32(N),I;R	aa;a9:C	E,92a;A	N,E;A E,8a;O ·gcasmFwdFn17932(SB);C 16a,E
A	m+0(FP),E
C	40(E),H;M	H,ac;C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn17522(SB)
A	m+0(FP),E
C	40(E),I;M	I,ac;A E,8a;O ·gcasmFwdFn17933(SB);C 16a,E
A	m+0(FP),E
C	40(E),H;M	H,ac;A	32(E),I;C	92a,E
A	m+0(FP),N
aa:A	96a,F;C(I)(F),H;T	E,ab;A	N,F;C	88a,P;R	ae;ab:A	N,E;A E,8a;C H,16a;O ·gcasmFwdFn17520(SB)
A	m+0(FP),I
C	40(I),F;T	F,ad;ac:A	c,E
C E,r0+16(FP)
Y(Z)
ad:A	I,F;C	88a,P;A	c,H;ae:C	P,80(F);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn6057(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,64a;W$16,K,N;C	N,80(E);J$28,H,N;D	N,N;C(G)(N),N;M	N,a4;J$24,H,N;D	N,N;d(G)(N),N;Q$8,N;k	a3;J$16,H,N;D	N,N;C(G)(N),N;W$8,N,N;D	N,N;C(G)(N),H;T	H,a3;J$148,H,N;D	N,N;AD(G)(N),N;AI$0,N,a5;AL$1,N,a2;D	H,N;C(G)(N),G;T	G,a2;C	H,68a;A$9835890,I;A$17,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn6489(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a6;AI$31,E,a0;A	G,E;C	68a,H;R	a2;a0:C	64a,F;W$4,F,I;A	G,E;C	68a,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn6501(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a6;M	E,a1;A	F,E;C	68a,H;R	a2;a1:A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a6;C	68a,H;a2:A E,8a;C H,16a;O ·gcasmFwdFn6591(SB)
A	m+0(FP),I
C	40(I),F;M	F,a6;A	I,E;C	64a,K;R	a5;a3:J$8,I,H;D	H,H;A$2,I;C	I,(G)(H);R	a5;a4:
C	I,l1+12(FP)
A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),I;M	I,a6;A	32(H),E
C	l1+12(FP),I
J$8,I,I;D	I,I;A$2,F;C	F,(E)(I);A	H,E;C	64a,K;a5:C	K,80(E)
Y(Z)
a6:
Y(Z)

TEXT ·Fn606(SB),$112-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;C	G,88a;W$16,G,G;C	G,80(E);u	·_consts+48(SB),(G,K);C(F)(G),H;C(F)(K),I;A E,8a;S(H,I),16a;O ·gcasmFwdFn17524(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ac;A	32(F),P;C	88a,U;W$4,U,j;D	j,j;C	E,(P)(j);M	E,a0;A	c,H;R	ae;a0:W$4,U,G;Q$4,U;n	a1;D	G,V;C(P)(V),V;R	a2;a1:A	c,V;a2:T	V,a3;J$8,V,V;R	a4;a3:A	c,V;a4:M	V,a5;A	c,f;R	a6;a5:D	V,f;C(P)(f),f;a6:A	j,96a;M	V,a7;A	c,P;R	a8;a7:J$4,V,V;D	V,V;C(P)(V),P;a8:A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
A$24145020,F;A	f,K;A	P,N;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;O ·gcasmFwdFn17467(SB);C 40a,E
A	m+0(FP),P
C	40(P),U;M	U,ac;M	E,a9;A	32(P),I;R	aa;a9:C	E,92a;A	P,E;A E,8a;O ·gcasmFwdFn17932(SB);C 16a,E
A	m+0(FP),E
C	40(E),H;M	H,ac;C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn17522(SB)
A	m+0(FP),E
C	40(E),I;M	I,ac;A E,8a;O ·gcasmFwdFn17933(SB);C 16a,E
A	m+0(FP),E
C	40(E),H;M	H,ac;A	32(E),I;C	92a,E
A	m+0(FP),P
aa:A	96a,F;C(I)(F),H;T	E,ab;A	P,F;C	88a,U;R	ae;ab:A	P,E;A E,8a;C H,16a;O ·gcasmFwdFn17520(SB)
A	m+0(FP),I
C	40(I),F;T	F,ad;ac:A	c,E
C E,r0+16(FP)
Y(Z)
ad:A	I,F;C	88a,U;A	c,H;ae:C	U,80(F);A	H,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn6288(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;C	80(E),N;C	N,68a;W$16,N,G;C	G,80(E);J$28,H,P;D	P,P;C(K)(P),P;J$24,H,U;D	U,U;d(K)(U),U;A	·_consts+384(SB),j;C(K)(j),j;W$12,N,V;D	V,V;C	j,(K)(V);D	G,j;W$4,N,N;C	N,(K)(j);J$16,H,K;Q$8,U;v	EQ,K,c,I;A	P,H;A$9242667,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11539(SB);C 32a,E
A	m+0(FP),K
C	40(K),N;M	N,a4;A	32(K),H;AF$1,E;k	a0;C	68a,E;A$2,I;R	a3;a0:C	68a,E;W$4,E,I;D	I,I;C(H)(I),I;J$8,I,F;D	F,F;d(H)(F),F;Q$8,F;n	a1;A$2,I;R	a3;a1:D	I,I;C(H)(I),I;W$8,I,I;D	I,I;C(H)(I),I;M	I,a2;A$2,I;R	a3;a2:J$88,I,I;D	I,I;C(H)(I),I;Q$0,I;A$3,I;A$2,F;v	GT,I,F,I;a3:
C	l1+12(FP),F
J$8,F,F;D	F,F;C	I,(H)(F);C	E,80(K)
Y(Z)
a4:
Y(Z)

TEXT ·Fn637(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
r(E),AO;A$10245172,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn16405(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ae;M	E,a0;A	c,E;R	ac;a0:
C	l3+20(FP),H
T	H,a4;C	E,72a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn16406(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,ae
C	l3+20(FP),F
Q	F,E;k	a1;A	I,F;C	72a,E;R	a4;a1:A	I,E
C	l0+8(FP),H
A$10245174,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn16405(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,ae;M	E,a2;A	c,E;R	ac;a2:C	E,68a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn16406(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,ae
C	l3+20(FP),H
Q	H,E;n	a3;A	c,E;R	ac;a3:A	I,F;C	68a,E;a4:C	E,64a;A	F,E;A E,8a;O ·gcasmFwdFn16555(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,ae;M	E,a5;A	c,E;R	ac;a5:A	32(H),G
C	l2+16(FP),F
Q$512,F;AP	a7;T	F,a6;C	E,76a;A	G,80a;J$72,E,G;A	H,E;A	G,H
C	l1+12(FP),I
A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	76a,E
A	m+0(FP),H
C	l2+16(FP),F
A	80a,G;a6:J$4,E,I;D	I,I;C	F,(G)(I);A$1,I;R	a8;a7:A	c,I;a8:T	I,ad;J$716,E,H;D	H,H;C	64a,I;C	I,(G)(H);D	E,H;A$772,I;C	I,(G)(H)
C	l0+8(FP),H
M	H,a9;A	c,H;R	ab;a9:D	H,I;C(G)(I),I;T	I,aa;A	c,H;R	ab;aa:A	·_consts+64(SB),I;J	H,I,H;D	H,H;C(G)(H),H;ab:T	H,ac;J$756,E,I;D	I,I;C	H,(G)(I);ac:
C E,r0+24(FP)
Y(Z)
ad:A	E,I;A	H,E;A	I,H;A E,8a;C H,16a;O ·gcasmFwdFn16556(SB)
A	m+0(FP),I
C	40(I),I;T	I,af;ae:A	c,E
C E,r0+24(FP)
Y(Z)
af:A	c,E
C E,r0+24(FP)
Y(Z)

TEXT ·Fn6431(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),K;J$8,H,N;D	N,N;d(K)(N),N;Q$4,N;n	a2;Q$7,N;k	a3;D	H,N;C(K)(N),P;J$8,P,U;D	U,U;d(K)(U),U;AI$2,U,a1;J$20,P,U;D	U,U;D(K)(U),U;CBZ	U,a0;J$16,P,P;D	P,P;C(K)(P),P;J$8,P,U;D	U,U;d(K)(U),U;M	U,a8;a0:A	c,P;R	a8;a1:J$16,P,U;D	U,U;C(K)(U),U;J$12,P,P;D	P,P;C(K)(P),P;J	P<<2,U,P;D	P,P;C(K)(P),P;AF$1,P;k	a6;A	c,P;R	a8;a2:D	H,N;A(K)(N),N;s$0,N;AT	a3;J$16,I,H;D	H,H;A	N,(K)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a3:A	c,H;A$2,I;A$8884884,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),K;M	K,a5;A$-1,E;a4:
C E,r0+16(FP)
Y(Z)
a5:A	c,E
C E,r0+16(FP)
Y(Z)
a6:J	U,P,P;J$16,P,j;D	j,j;A(K)(j),j;AW	j,a7;J$24,P,j;D	j,j;C(K)(j),j;T	j,a8;a7:J$12,P,P;D	P,P;C(K)(P),P;AF$1,P;k	a6;A	c,P;a8:T	P,a9;J$8,P,U;D	U,U;d(K)(U),U;Q$4,U;k	a3;D	P,P;A(K)(P),P;s$0,P;AT	a3;J$16,I,F;D	F,F;A	P,(K)(F);a9:C(K)(N),F;J$8,F,G;D	G,G;d(K)(G),G;AL$2,G,aa;J$16,F,G;D	G,G;C(K)(G),G;J$12,F,F;D	F,F;C(K)(F),F;AE$1,F,F;J	F<<2,G,F;D	F,F;C(K)(F),F;AF$1,F;k	af;A	c,F;R	ae;aa:J$20,F,G;D	G,G;D(K)(G),G;s$1,G;Aa	ab;J$16,F,F;D	F,F;C(K)(F),F;J$24,F,G;D	G,G;d(K)(G),G;T	G,ab;J$16,F,F;R	ae;ab:A	c,H;ac:M	H,ad;A	c,E;R	a4;ad:
C	I,l1+12(FP)
A E,8a;C H,16a;O ·gcasmFwdFn13668(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a5;A	32(I),H
C	l1+12(FP),I
J$24,I,I;D	I,I;r	E,(H)(I);A	c,E
C E,r0+16(FP)
Y(Z)
ae:A	F,H;R	ac;af:J	G,F,F;J$16,F,N;D	N,N;A(K)(N),N;s$1,N;k	ag;J$24,F,N;D	N,N;C(K)(N),N;T	N,ah;ag:J$12,F,F;D	F,F;C(K)(F),F;AF$1,F;k	af;A	c,F;R	ae;ah:A	F,H;R	ac

TEXT ·Fn6464(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$24,I,G;D	G,G;C(F)(G),F;Ah$2,F,I;A$1,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn11470(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a1;C	E,76a;A	32(F),G
C	l1+12(FP),K
J$20,K,N;D	N,N;C(G)(N),N;T	N,a0;J$8,K,P;D	P,P;J$16,K,K;D	K,K;C(G)(P),P;C	P,68a;C(G)(K),K;A	c,H;R	a4;a0:A	c,H;R	a2;a1:
Y(Z)
a2:A	E,I;A	F,E;A	H,F
C	l0+8(FP),H
A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn6484(SB)
A	m+0(FP),E
C	40(E),G;M	G,a1;C	76a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;M	I,a1
Y(Z)
a3:Ah$2,P,U;w$16,U,U;W	U,K,U;J$32,U,K;W$1,N,N;a4:J$8,K,U;D	U,U;d(G)(U),U;T	U,a7;Q$5,U;k	a5;D	K,U;z(G)(U),F0;R	a6;a5:C	K,84a;C	H,80a;C	N,72a;A	F,E;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn13654(SB);z 24a,F0
A	m+0(FP),E
C	40(E),I;M	I,a1;A	32(E),G;C	76a,E;C	80a,H
A	m+0(FP),F
C	84a,K;C	72a,N;C	68a,P;a6:J	H<<2,E,U;D	U,U;FCVTDS	F0,F0;Ay	F0,(G)(U);J$1,H,H;a7:Q$1,N;k	a3;Ah$2,H,H;R	a2

TEXT ·Fn6480(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$16,H,F;D	F,F;C(I)(F),G;T	G,a2;J$4,G,K;D	K,K;C(I)(K),K;AL$6,K,a1;D	G,N;C(I)(N),P;W$1,P,U;C	U,(I)(N);Q$1,P;k	a1
C	H,l0+8(FP)
A	F,48a;AI$7,K,a0;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I
C	l0+8(FP),H
A	48a,F;R	a1;a0:A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I
C	l0+8(FP),H
A	48a,F;a1:C	c,(I)(F);a2:J$20,H,F;D	F,F;C(I)(F),H;T	H,a7;J$4,H,G;D	G,G;C(I)(G),G;AL$6,G,a6;D	H,K;C(I)(K),N;W$1,N,P;C	P,(I)(K);Q$1,N;k	a6;A	F,48a;AI$7,G,a3;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),I;A	48a,F;R	a6;a3:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:
Y(Z)
a5:A	32(I),I;A	48a,F;a6:C	c,(I)(F);a7:
Y(Z)

TEXT ·Fn6507(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C	80(E),G;C	G,76a;W$16,G,K;C	K,80(E);W$4,G,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn6501(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;C	E,84a;A	32(F),G;T	E,a0;D	E,K;d(G)(K),K;Q$58,K;k	a0;J$1,E,K;R	a8;a0:
C	l2+16(FP),K
J$148,K,K;D	K,K;AD(G)(K),K;M	K,a1
C	l1+12(FP),I
J$8,I,I;D	I,I;A$2,K;C	K,(G)(I);R	a2;a1:A	F,E
C	l3+20(FP),H
A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11567(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;C	84a,E
A	m+0(FP),F
a2:T	E,a3;A$-1,H;R	a6;a3:A$-1,E;R	a5;a4:A	c,E
C E,r0+32(FP)
Y(Z)
a5:C	76a,H;C	H,80(F)
C E,r0+32(FP)
Y(Z)
a6:C	H,80a;A	E,H;A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),F;M	F,a4;A	I,F;C	80a,E;R	a5;a7:A	N,K;a8:J$1,K,N;D	K,P;r(G)(P),P;w$255,P,U;Q$32,U;k	a9;A	N,K;R	a8;a9:W$14,P,j;AF$6,j;AP	a7;Q$43,U;k	aa;A$1,H;R	ab;aa:Q$45,U;k	ac;A	c,H;ab:D	N,U;r(G)(U),P;R	ad;ac:A	K,N;A$1,H;ad:W$48,P,K;Q$9,K;AP	ae;J$1,N,N;A	c,I;R	aj;ae:A	c,I;af:
C	l2+16(FP),K
J$148,K,K;D	K,K;AD(G)(K),K;A	c,N;W	I,N,N;Q$0,H;v	NE,N,I,I;M	K,ag
C	l1+12(FP),K
J$8,K,N;D	N,N;A$4,P;C	P,(G)(N);D	K,K;A	I,(G)(K);R	ah;ag:A	F,E
C	l3+20(FP),H
A E,8a;C H,16a;A I,24a;O ·gcasmFwdFn11565(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;C	84a,E
A	m+0(FP),F
ah:A	c,H;R	a6;ai:J$1,N,N;A	K,I;A	U,K;aj:J	I,I,P;J	P<<2,P,P;D	N,U;r(G)(U),U;W$48,U,U;D	K,K;W	K,P,K;Q$10,U;Aj	ai;A	K,I;R	af

TEXT ·Fn6526(SB),$128-24
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;J$16,I,N;D	N,N;J$136,F,P;D	P,P;J$20,I,U;C(K)(N),N;C(K)(P),j;C	j,84a;T	j,a2
C	H,l0+8(FP)
C	G,l3+20(FP)
C	U,100a;C	N,92a;A	P,104a;J$16,j,F;D	F,F;C(K)(F),F;J	N,F,F;C	F,80a;J$1,F,H;A$1,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11470(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a4;C	E,88a;A	32(F),G;A	G,112a;A	104a,K;C(G)(K),K;J$16,K,N;D	N,N;C(G)(N),N;T	N,a0;C	N,76a;J$20,K,I;A	E,H;A	F,E;A	N,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	88a,E
A	m+0(FP),F
A	112a,G;C	76a,N;a0:C	92a,H;M	H,a1;A	F,E
C	l0+8(FP),H
C	l3+20(FP),G
C	84a,j;A	112a,K;C	80a,N;C	88a,U;R	a2;a1:J	N,E,G;A	F,E;C	100a,I;A	H,F;A	G,H;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),E
C	l0+8(FP),H
C	l3+20(FP),G
C	84a,j;A	112a,K;C	80a,N;C	88a,U;a2:T	G,a5;Q$0,N;AZ	a3;A	c,I;R	a9;a3:A	c,I;R	a8;a4:
Y(Z)
a5:C	U,96a;A	U,I;A	N,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn6484(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;C	84a,H;T	H,a6;C	96a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;M	I,a4;a6:
Y(Z)
a7:A	P,I;a8:J	U,I,P;D	P,P;d(K)(P),P;Q$123,P;n	a9;J$1,I,P;Q	P,N;k	a7;Q$0,N;R	aa;a9:Q	N,I;k	ad;Q$0,N;aa:AT	ac;Q$1,N;n	ab;w$2147483646,N,P;A	U,I;A	c,F;R	az;ab:A	U,I;A	c,F;R	ax;ac:A	c,I;R	ao;ad:J$1,I,P;Q	P,N;AZ	ae;Q$0,N;R	al;ae:A	c,F;R	ag;af:A	P,F;ag:J	U,I,P;J	P,F,V;J$1,V,V;D	V,V;d(K)(V),V;Q$125,V;n	ah;J$1,F,P;MVN	I,V;J	V,N,V;Q	V,P;k	af;Q$0,N;R	al;ah:MVN	I,V;J	V,N,V;Q	V,F;k	ai;Q$0,N;R	al;ai:Q$0,N;T	F,al;Q$0,F;AT	ak;Q$1,F;n	aj;w$2147483646,F,V;A	c,I;R	av;aj:A	c,I;R	at;ak:A	c,I;R	ao;al:AT	an;Q$1,N;n	am;w$2147483646,N,P;A	U,I;A	c,F;R	ar;am:A	U,I;A	c,F;R	ap;an:A	c,I;ao:w$16383,I,P;D	G,G;AJ	P,(K)(G);R	a5;ap:D	U,P;d(K)(P),P;w$65280,F,V;AB	V>>8,P,P;A	·_consts+392(SB),V;J	P<<1,V,P;D	P,P;AD(K)(P),P;AB	F<<8,P,P;A	I,U;A	P,I;R	ao;aq:W$2,P,P;A	V,F;ar:J$1,U,V;D	V,V;d(K)(V),V;D	U,f;d(K)(f),f;w$65280,F,X;AB	X>>8,f,f;A	·_consts+392(SB),X;J	f<<1,X,f;D	f,f;AD(K)(f),f;AB	F<<8,f,g;w$65280,g,g;AB	g>>8,V,V;J	V<<1,X,V;D	V,V;AD(K)(V),V;AB	f<<8,V,V;J$2,U,U;Q$2,P;k	aq;AL$0,N,as;A	I,U;A	V,I;R	ao;as:A	V,F;R	ap;at:J$1,P,P;D	P,P;d(K)(P),P;w$65280,I,V;AB	V>>8,P,P;A	·_consts+392(SB),V;J	P<<1,V,P;D	P,P;AD(K)(P),P;AB	I<<8,P,I;R	ao;au:W$2,V,V;A	f,I;av:J$1,P,f;D	f,f;d(K)(f),f;w$65280,I,X;AB	X>>8,f,f;A	·_consts+392(SB),X;J	f<<1,X,f;D	f,f;AD(K)(f),f;J$2,P,P;D	P,g;d(K)(g),g;AB	I<<8,f,l;w$65280,l,l;AB	l>>8,g,g;J	g<<1,X,X;D	X,X;AD(K)(X),X;AB	f<<8,X,f;Q$2,V;k	au;AL$0,F,aw;A	f,I;R	ao;aw:A	f,I;R	at;ax:D	U,P;d(K)(P),P;w$65280,F,V;AB	V>>8,P,P;A	·_consts+392(SB),V;J	P<<1,V,P;D	P,P;AD(K)(P),P;AB	F<<8,P,P;A	I,U;A	P,I;R	ao;ay:W$2,P,P;A	V,F;az:J$1,U,V;D	V,V;d(K)(V),V;D	U,f;d(K)(f),f;w$65280,F,X;AB	X>>8,f,f;A	·_consts+392(SB),X;J	f<<1,X,f;D	f,f;AD(K)(f),f;AB	F<<8,f,g;w$65280,g,g;AB	g>>8,V,V;J	V<<1,X,V;D	V,V;AD(K)(V),V;AB	f<<8,V,V;J$2,U,U;Q$2,P;k	ay;AL$0,N,b0;A	I,U;A	V,I;R	ao;b0:A	V,F;R	ax

TEXT ·Fn6972(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;A	·_consts+400(SB),K;J	H,K,K;D	K,K;C(G)(K),K;T	K,a0
A	E,m+0(FP)
C	H,l0+8(FP)
R	a1;a0:D	H,H;C(G)(H),H;J$148,H,H;D	H,H;AJ	c,(G)(H);A	c,E
C E,r0+16(FP)
Y(Z)
a1:J$4,K,N;D	N,N;AD(G)(N),P;A	P,U;J	U<<2,H,U;J$24,U,U;D	U,U;C(G)(U),U;D	U,U;C(G)(U),U;J$148,U,U;D	U,U;AD(G)(U),U;Q$1,U;k	a2;C	K,76a;A	N,80a;AJ	P,K;J	K<<2,H,K;J$24,K,K;D	K,K;C(G)(K),K;D	K,K;C(G)(K),H;A$9835890,I;A$17,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn6957(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a4;T	E,a3;A	32(G),K;A	80a,N;AD(K)(N),N
C	l0+8(FP),P
J	N<<2,P,N;J$24,N,N;D	N,N;C(K)(N),N;D	N,N;C(K)(N),N;J$148,N,U;D	U,U;AJ	c,(K)(U);J$93,N,N;D	N,N;r	c,(K)(N);A	G,E;A	P,H;A	K,G;C	76a,K;a2:J$12,K,K;D	K,K;C(G)(K),K;M	K,a1;R	a0;a3:A	G,E
C	l0+8(FP),H
A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn6968(SB)
A	m+0(FP),F
C	40(F),F;M	F,a4;A$-1,E
C E,r0+16(FP)
Y(Z)
a4:A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn7005(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
A	32(E),K;A	·_consts+408(SB),N;J	I,N,N;D	N,N;C(K)(N),N;Q$42,N;n	a0;A$-1,E;R	a9;a0:A	·_consts+416(SB),N;J	I,N,N;D	N,N;A(K)(N),K;s$2,K;n	a1;A$-1,E;R	a9;a1:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
C	G,l3+20(FP)
A$83032,F;J	F,I,F;C	F,80a;A	I,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn6959(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;T	E,a2;A$-1,E;R	a9;a2:A	32(F),G;A	·_consts+408(SB),K
C	l1+12(FP),N
J	N,K,K;D	K,K;C(G)(K),K;Q$36,K;n	a3;A$-1,E;R	a9;a3:u	·_consts+416(SB),(K,P);J	N,P,P;D	P,P;C(G)(P),H;J	N,K,K;D	K,K;C(G)(K),I;A	F,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn6495(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;M	E,a4;A$-1,E;R	a9;a4:C	E,84a;A	E,H;A	c,I;A	F,E;A$10,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn37978(SB);A 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a7;A	32(G),I
C	l3+20(FP),F
D	F,F;A	E,(I)(F);A	G,E;C	84a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a7
C	l1+12(FP),H
C	80a,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn6959(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;AI$31,E,a5;A$-1,E;R	a9;a5:
C	l2+16(FP),N
Q$3,N;Aa	a6;A$-1,E;R	a9;a6:A	32(F),P;A	·_consts+432(SB),U;J	N<<2,U,N;D	N,N;C(P)(N),G;A	F,E
C	l0+8(FP),H
C	l1+12(FP),I
A$1,F;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn6982(SB)
A	m+0(FP),N
C	40(N),N;T	N,a8;a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	c,E;a9:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn7007(SB),$96-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A l2+16(FP),F
C l3+24(FP),G
C	80(E),G;W$32,G,K;C	K,80(E);AI$0,F,a0;A$-1,H;R	a2;a0:CBZ	F,a1
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
A	F,l2+16(FP)
C	G,64a;A	c,K;A	c,N;R	a4;a1:A	c,H;a2:C	G,80(E);A	H,E
C E,r0+32(FP)
Y(Z)
a3:
C	l0+8(FP),H
A	E,K;A	G,N;A	F,E;C	64a,G;a4:C	K,72a;A	N,80a;W$4,G,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn6501(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a7;T	E,a6;A	80a,H;AI$0,H,a5;C	E,68a;A	32(F),K;C	64a,N;W$4,N,P;D	P,P;C(K)(P),K;W$24,N,G;C	G,76a
C	l0+8(FP),H
A	E,I;A	F,E;A	K,F;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn6502(SB)
A	m+0(FP),E
C	40(E),K;M	K,a7;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E
C	l1+12(FP),H
C	72a,I;A	E,F;C	76a,G
A	m+0(FP),E
A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn11557(SB)
A	m+0(FP),E
C	40(E),I;M	I,a7;C	68a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a7;C	72a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a7;A	80a,H;A	E,F;C	72a,E;a5:J$1,H,G
A	l2+16(FP),K
s	G,K;k	a3;A	F,E;C	64a,G;R	a1;a6:A	F,E;C	64a,G;A$-1,H;R	a2;a7:A	c,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn7262(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$28,H,K;D	K,K;C(G)(K),K;M	K,a6;J$16,H,K;D	K,K;C(G)(K),K;W$16,K,K;D	K,K;C(G)(K),K;M	K,a1;A	·_consts+176(SB),K;C(G)(K),K;T	K,a0;J$16,K,K;D	K,K;C(G)(K),K;A	·_consts+440(SB),N;C(G)(N),G;Q	K,G;n	a3;a0:A	c,H;A$8521472,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;M	G,a7
Y(Z)
a1:D	K,E;C(G)(E),E;T	E,a2;J$12,E,E;D	E,E;C(G)(E),E;M	E,a4;a2:J$8,I,E;D	E,E;A$2,H;C	H,(G)(E);a3:
Y(Z)
a4:D	I,H;C	E,(G)(H);J$4,E,H;D	H,H;d(G)(H),H;AI$6,H,a5;J$8,I,E;D	E,E;A$6,H;C	H,(G)(E)
Y(Z)
a5:D	E,E;C(G)(E),H;J$1,H,H;C	H,(G)(E);J$8,I,E;D	E,E;A$262,H;C	H,(G)(E)
Y(Z)
a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;T	H,a8;a7:
Y(Z)
a8:
Y(Z)

TEXT ·Fn7264(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;C	80(E),K;C	K,68a;W$16,K,N;C	N,80(E);J$28,H,N;D	N,N;C(G)(N),N;M	N,a3;J$16,H,N;D	N,N;C(G)(N),N;W$16,N,N;D	N,N;C(G)(N),N;M	N,a1;A	·_consts+176(SB),N;C(G)(N),N;T	N,a0;J$16,N,N;D	N,N;C(G)(N),N;A	·_consts+440(SB),P;C(G)(P),G;Q	N,G;n	a4;a0:A	c,H;A$8521472,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;A	G,E;C	68a,K;R	a4;a1:D	N,N;C(G)(N),N;T	N,a2;J$28,N,P;D	P,P;C(G)(P),P;AH$33554431,P;n	a2;J$24,N,N;D	N,N;A(G)(N),N;W$8,K,P;D	P,P;A	N,(G)(P);W$8,K,H;A$1,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn7101(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;A	G,E;C	68a,K;R	a4;a2:J$8,I,H;D	H,H;A$1,I;C	I,(G)(H);R	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),I;M	I,a5;A	H,E;C	68a,K;a4:C	K,80(E)
Y(Z)
a5:
Y(Z)

TEXT ·Fn7413(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),K;Q$16,N;k	a0;A	·_consts+456(SB),P;d(K)(P),P;AL$0,P,a5;a0:A	·_consts+448(SB),P;C(K)(P),P;Q$2,P;n	a4
C	F,l2+16(FP)
C	G,l3+20(FP)
Q$8,N;n	a1;A	·_consts+464(SB),N;d(K)(N),N;AL$0,N,a3;a1:D	H,F;C(K)(F),F;A	I,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn13420(SB);A 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a6;AI$63,E,a2;A	F,E;A$8398105,H;A$2,I;A$9434378,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),K;M	K,a6;A$-1,E
C E,r0+32(FP)
Y(Z)
a2:A	32(F),H
C	l2+16(FP),I
C	l3+20(FP),F
J	F,I,I;D	I,I;A	E,(H)(I);A	c,E
C E,r0+32(FP)
Y(Z)
a3:A$8485191,H;A E,8a;C H,16a;O ·gcasmFwdFn7365(SB)
A	m+0(FP),I
C	40(I),I;M	I,a6;A$-1,E
C E,r0+32(FP)
Y(Z)
a4:A$2,H;A$8875545,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn7367(SB)
A	m+0(FP),F
C	40(F),F;M	F,a6;A$-1,E
C E,r0+32(FP)
Y(Z)
a5:A	c,H;A$8767830,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;T	G,a7;a6:A	c,E
C E,r0+32(FP)
Y(Z)
a7:A$-1,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn7414(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),K;Q$16,N;k	a0;A	·_consts+456(SB),P;d(K)(P),P;AL$0,P,a5;a0:A	·_consts+448(SB),P;C(K)(P),P;Q$2,P;n	a4
C	F,l2+16(FP)
C	G,l3+20(FP)
Q$8,N;n	a1;A	·_consts+464(SB),N;d(K)(N),N;AL$0,N,a3;a1:D	H,F;C(K)(F),F;A	I,H;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn13420(SB);A 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a6;s$0,E;AZ	a2;A	F,E;A$8643908,H;A$2,I;A$9435304,F;A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn10898(SB)
A	m+0(FP),K
C	40(K),K;M	K,a6;A$-1,E
C E,r0+32(FP)
Y(Z)
a2:A	32(F),H
C	l2+16(FP),I
C	l3+20(FP),F
J	F,I,I;D	I,I;A	E,(H)(I);A	c,E
C E,r0+32(FP)
Y(Z)
a3:A$8485191,H;A E,8a;C H,16a;O ·gcasmFwdFn7365(SB)
A	m+0(FP),I
C	40(I),I;M	I,a6;A$-1,E
C E,r0+32(FP)
Y(Z)
a4:A$2,H;A$8875545,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn7367(SB)
A	m+0(FP),F
C	40(F),F;M	F,a6;A$-1,E
C E,r0+32(FP)
Y(Z)
a5:A	c,H;A$8767830,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;T	G,a7;a6:A	c,E
C E,r0+32(FP)
Y(Z)
a7:A$-1,E
C E,r0+32(FP)
Y(Z)

TEXT ·Fn7428(SB),$96-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;D	H,F;A	F,80a;C(I)(F),H;C	H,68a;J$20,H,G;D	G,G;C(I)(G),K;AF$1,K;n	a0;A	G,72a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn14042(SB);C 24a,E
A	m+0(FP),E
A	32(E),I;A	72a,F;A$-1,G;C	G,(I)(F);C	68a,H;A	80a,F;a0:D	H,G;C(I)(G),K;T	K,a2;J$4,K,N;D	N,N;d(I)(N),N;AL$6,N,a1;D	K,N;C(I)(N),P;W$1,P,U;C	U,(I)(N);Q$1,P;k	a1;A	G,72a;A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I;C	68a,H;A	80a,F;A	72a,G;a1:C	c,(I)(G);a2:J$4,H,G;D	G,G;C(I)(G),G;J$4,G,K;D	K,K;d(I)(K),K;AL$6,K,a3;D	G,K;C(I)(K),N;W$1,N,P;C	P,(I)(K);Q$1,N;k	a3;A	G,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;C	68a,H;a3:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),F;T	F,a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:A	32(I),H;A	80a,I;C	c,(H)(I);A	c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn7486(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$28,H,K;D	K,K;C(G)(K),K;M	K,a2;J$16,H,K;D	K,K;C(G)(K),K;W$32,K,N;D	N,N;d(G)(N),N;T	N,a1;W$44,K,N;D	N,N;C(G)(N),N;Q$3,N;n	a1
C	I,l1+12(FP)
W$40,K,K;D	K,K;C(G)(K),K;W$72,K,K;D	K,K;C(G)(K),K;T	K,a0;D	K,K;C(G)(K),K;T	K,a0;J$12,K,E;D	E,E;C(G)(E),E;M	E,a6;R	a5;a0:A	c,H;A$9022258,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a3;A	32(G),E
C	l1+12(FP),H
J$8,H,H;D	H,H;A$2,I;C	I,(E)(H)
Y(Z)
a1:J$8,I,E;D	E,E;A$2,H;C	H,(G)(E)
Y(Z)
a2:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;T	H,a4;a3:
Y(Z)
a4:
Y(Z)
a5:J$8,I,E;D	E,E;A$2,H;C	H,(G)(E)
Y(Z)
a6:J$4,E,H;D	H,H;C(G)(H),H;Q$1,H;n	a7;J$24,E,E;D	E,E;C(G)(E),E;M	E,a6;R	a5;a7:J$8,I,E;D	E,E;A$3,H;C	H,(G)(E)
Y(Z)

TEXT ·Fn7487(SB),$48-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$28,H,G;D	G,G;C(F)(G),G;M	G,a3;J$16,H,E;D	E,E;C(F)(E),E;W$32,E,H;D	H,H;d(F)(H),G;T	G,a2;W$44,E,G;D	G,G;C(F)(G),G;Q$3,G;n	a2;C(F)(H),H;W$40,E,E;AH$65280,H;n	a1;w$255,H,H;Q$10,H;k	a0;D	E,E;C(F)(E),E;J$17,E,H;D	H,H;d(F)(H),H;J$8,E,E;T	H,a1;a0:D	E,H;C(F)(H),H;D	H,H;C(F)(H),G;J$1,G,G;C	G,(F)(H);a1:D	E,H;A(F)(H),H;J$8,E,E;D	E,E;C(F)(E),E;J$8,I,G;D	G,G;C	E,(F)(G);D	I,E;A	H,(F)(E);a2:
Y(Z)
a3:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;M	H,a4
Y(Z)
a4:
Y(Z)

TEXT ·Fn7522(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$80,H,G;D	G,G;C(F)(G),G;J$40,G,K;D	K,K;d(F)(K),K;M	K,a0;A	I,H;A$1,E;A	F,G;R	a6;a0:J$32,G,G;D	G,G;C(F)(G),G;W$72,G,G;D	G,G;C(F)(G),G;M	G,a1;A	I,H;A$1,E;A	F,G;R	a6;a1:D	G,G;C(F)(G),G;M	G,a2;A	I,H;A$1,E;A	F,G;R	a6;a2:
A	E,m+0(FP)
C	I,l1+12(FP)
J$8,G,G;D	G,G;C(F)(G),H;C	H,68a;M	H,a3;A	c,F;R	a4;a3:A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;Q$0,E;v	GT,E,c,I
A	m+0(FP),E
A	I,F;a4:C	F,76a;J$28,F,I;w$-8,I,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a7;A	32(I),G;J$16,E,K;D	K,K;C	76a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a5;C	E,72a;A	G,80a;J$20,E,H;A	I,E;C	68a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	72a,E;C	76a,F;A	80a,G;a5:
C	l1+12(FP),H
D	H,I;C	E,(G)(I);J	E,F,E;J$20,E,E;D	E,E;r	c,(G)(E);A$262,E;a6:J$8,H,H;D	H,H;C	E,(G)(H)
Y(Z)
a7:
Y(Z)

TEXT ·Fn7583(SB),$80-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
A	32(E),K;J$16,I,N;D	N,N;C(K)(N),N;T	N,a4;D	N,P;C(K)(P),P;M	P,a0;J$28,N,G;D	G,G;C(K)(G),G;T	G,a4;Q	G,I;n	a4;A	G,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn7529(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;M	G,a6
C E,r0+24(FP)
Y(Z)
a0:W$1,P,U;Q$1,U;Aa	a5;W$3,P,P;Q$2,P;AP	a3;J$28,N,N;D	N,N;C(K)(N),N;T	N,a1;D	N,N;C(K)(N),K;Q$300,K;AC	NE,N;Q$7,K;AC	NE,K;AH	K,N;n	a2;a1:A	c,G;A E,8a;S(H,I),16a;S(F,G),24a;O ·gcasmFwdFn7550(SB);C 32a,E
A	m+0(FP),K
C	40(K),K;M	K,a6
C E,r0+24(FP)
Y(Z)
a2:A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn7544(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;M	G,a6
C E,r0+24(FP)
Y(Z)
a3:
C	H,l0+8(FP)
C	I,l1+12(FP)
C	F,l2+16(FP)
A$1,H;A$8650160,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13870(SB)
A	m+0(FP),E
C	40(E),G;M	G,a6
C	l0+8(FP),H
C	l1+12(FP),I
C	l2+16(FP),F
a4:A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn7526(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;M	G,a6
C E,r0+24(FP)
Y(Z)
a5:A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn7555(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;T	G,a7;a6:A	c,E
C E,r0+24(FP)
Y(Z)
a7:
C E,r0+24(FP)
Y(Z)

TEXT ·Fn7756(SB),$80-36
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C l3+20(FP),G
C l4+24(FP),K
C l5+28(FP),N
A	32(E),K;Q$16,N;n	a0;Q$32,N;k	ab;a0:
A	E,m+0(FP)
C	I,l1+12(FP)
J$16,I,F;D	F,F;C(K)(F),F;C	F,60a;J$20,I,H;C	H,68a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	60a,I;Q	I,E;n	a1;A$-1,E;R	ac;a1:
A	m+0(FP),E
C	68a,H;A$59,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;D	E,K;d(G)(K),K;Q$59,K;n	a2;A	c,E;a2:M	E,a3;C	68a,H;R	a6;a3:J$1,E,H;C	H,64a;A	F,E;A$59,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37989(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;D	E,K;d(G)(K),K;Q$59,K;n	a4;A	c,E;a4:T	E,a5;J$1,E,H;R	a6;a5:C	64a,H;a6:A	·_consts+472(SB),I;C(G)(I),I;M	I,a7
C	l1+12(FP),I
C	l2+16(FP),F
A	G,K
C	l3+20(FP),G
R	ab;a7:D	H,I;d(G)(I),I;M	I,a8
C	l1+12(FP),I
C	l2+16(FP),F
A	G,K
C	l3+20(FP),G
R	ab;a8:A	F,E;A E,8a;C H,16a;O ·gcasmFwdFn10881(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,aa;T	E,a9;A$-1,E;R	ac;a9:A	32(I),K
C	l1+12(FP),I
C	l2+16(FP),F
C	l3+20(FP),G
R	ab;aa:A	c,E
C E,r0+32(FP)
Y(Z)
ab:J	F,G,H;D	H,H;J$20,I,F;Q$0,I;v	NE,F,c,I;C	I,(K)(H);A	c,E;ac:
C E,r0+32(FP)
Y(Z)

TEXT ·Fn798(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),G;W$4,H,K;D	K,K;C(G)(K),N;T	N,a0;A	K,64a;A	N,H;A E,8a;C H,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I;A	64a,F;C(I)(F),H;A E,8a;C H,16a;O ·gcasmFwdFn11459(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),G;A	64a,K;C	c,(G)(K)
C	l0+8(FP),H
a0:W$8,H,K;D	K,K;d(G)(K),K;Q$1,K;k	a1;W$12,H,K;D	K,K;C(G)(K),G;J$40,G,G;W$16,H,I;A	G,H;A$368,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13517(SB)
A	m+0(FP),E
C	40(E),G;M	G,a4;A	32(E),G
C	l0+8(FP),H
a1:W$12,H,I;D	I,I;C(G)(I),I;T	I,a2;J$72,I,F;D	F,F;C(G)(F),K;W$1,K,N;C	N,(G)(F);J$72,I,F;Q$1,K;n	a3;J$76,I,I;D	I,I;C(G)(I),I;A$-1008,G;AH	G,I;k	a2;A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4
C	l0+8(FP),H
a2:A E,8a;C H,16a;O ·gcasmFwdFn13600(SB)
A	m+0(FP),I
C	40(I),I;M	I,a4
Y(Z)
a3:A	F,H;A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4
C	l0+8(FP),H
A E,8a;C H,16a;O ·gcasmFwdFn13600(SB)
A	m+0(FP),I
C	40(I),I;M	I,a4
Y(Z)
a4:
Y(Z)

TEXT ·Fn8240(SB),$48-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$28,H,G;D	G,G;C(F)(G),G;M	G,a3;J$16,H,E;D	E,E;C(F)(E),E;W$20,E,E;D	E,E;C(F)(E),E;T	E,a2;J$16,E,H;D	H,H;d(F)(H),G;T	G,a2;C(F)(H),H;J$8,E,E;AH$65280,H;n	a1;w$255,H,H;Q$10,H;k	a0;D	E,E;C(F)(E),E;J$17,E,H;D	H,H;d(F)(H),H;J$8,E,E;T	H,a1;a0:D	E,H;C(F)(H),H;D	H,H;C(F)(H),G;J$1,G,G;C	G,(F)(H);a1:D	E,H;A(F)(H),H;J$8,E,E;D	E,E;C(F)(E),E;J$8,I,G;D	G,G;C	E,(F)(G);D	I,E;A	H,(F)(E)
Y(Z)
a2:J$8,I,E;D	E,E;A$1,H;C	H,(F)(E)
Y(Z)
a3:
A	E,m+0(FP)
A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;M	H,a4
Y(Z)
a4:
Y(Z)

TEXT ·Fn8381(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	a8;a0:
A	E,m+0(FP)
A	32(E),K;W$32,G,G;C	G,80(E);J$28,H,G;D	G,G;C(K)(G),G;M	G,a3;J$16,H,G;D	G,N;C(K)(N),N;W$56,N,P;D	P,P;C(K)(P),K;AF$1,K;k	a1;A	c,H;A$9057933,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;R	a4;a1:C	G,80a;C	N,84a;W$128,N,H;C	H,76a;A E,8a;C H,16a;O ·gcasmFwdFn8376(SB)
A	m+0(FP),E
C	40(E),I;M	I,a5;A	32(E),F;C	84a,G;W$64,G,K;D	K,K;A	c,(F)(K);W$104,G,G;D	G,G;C(F)(G),H;T	H,a2;J$64,H,G;D	G,G;C(F)(G),G;J$20,G,G;D	G,G;C(F)(G),F;T	F,a2;u	56(E),(G,K);s	K,F;AA	a7;J	F<<4,G,F;u(F),(F,t);A	Ty4(SB),G;s	G,F;k	a6;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a5;a2:C	80a,H;C	76a,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn8382(SB)
A	m+0(FP),F
C	40(F),G;M	G,a5;A	F,G;R	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),I;M	I,a5;A	H,G;a4:C	80(G),E;J$32,E,E;C	E,80(G)
Y(Z)
a5:
Y(Z)
a6:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn8404(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	a8;a0:
A	E,m+0(FP)
A	32(E),K;W$32,G,G;C	G,80(E);J$28,H,G;D	G,G;C(K)(G),G;M	G,a3;J$16,H,G;D	G,G;C(K)(G),G;W$56,G,N;D	N,N;C(K)(N),K;AF$1,K;k	a1;A	c,H;A$9057933,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;R	a4;a1:C	G,68a;W$128,G,H;C	H,64a;A E,8a;C H,16a;O ·gcasmFwdFn8376(SB)
A	m+0(FP),E
C	40(E),I;M	I,a5;A	32(E),F;C	68a,G;W$64,G,K;D	K,K;A	c,(F)(K);W$104,G,K;D	K,K;C(F)(K),H;T	H,a2;J$64,H,K;D	K,K;C(F)(K),K;J$20,K,K;D	K,K;C(F)(K),K;T	K,a2;u	56(E),(F,N);s	N,K;AA	a7;J	K<<4,F,F;u(F),(F,t);A	Ty4(SB),K;s	K,F;k	a6;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a5;A	32(E),F;C	68a,G;a2:W$48,G,G;D	G,G;A(F)(G),I;C	64a,H;A E,8a;C H,16a;A I,24a;O ·gcasmFwdFn8405(SB)
A	m+0(FP),F
C	40(F),G;M	G,a5;A	F,G;R	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),I;M	I,a5;A	H,G;a4:C	80(G),E;J$32,E,E;C	E,80(G)
Y(Z)
a5:
Y(Z)
a6:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn8411(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	a8;a0:
A	E,m+0(FP)
A	32(E),K;W$32,G,G;C	G,80(E);J$28,H,G;D	G,G;C(K)(G),G;M	G,a3;J$16,H,G;D	G,G;C(K)(G),G;W$56,G,N;D	N,N;C(K)(N),K;AF$1,K;k	a1;A	c,H;A$9057933,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),K;M	K,a5;R	a4;a1:C	G,68a;W$128,G,H;C	H,64a;A E,8a;C H,16a;O ·gcasmFwdFn8376(SB)
A	m+0(FP),E
C	40(E),I;M	I,a5;A	32(E),F;C	68a,G;W$64,G,K;D	K,K;A	c,(F)(K);W$104,G,K;D	K,K;C(F)(K),H;T	H,a2;J$64,H,K;D	K,K;C(F)(K),K;J$20,K,K;D	K,K;C(F)(K),K;T	K,a2;u	56(E),(F,N);s	N,K;AA	a7;J	K<<4,F,F;u(F),(F,t);A	Ty4(SB),K;s	K,F;k	a6;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a5;A	32(E),F;C	68a,G;a2:W$16,G,I;D	I,I;C(F)(I),H;A E,8a;C H,16a;O ·gcasmFwdFn13316(SB)
A	m+0(FP),E
C	40(E),I;M	I,a5;C	64a,H;A E,8a;C H,16a;O ·gcasmFwdFn8412(SB)
A	m+0(FP),I
C	40(I),F;M	F,a5;A	I,G;R	a4;a3:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),I;M	I,a5;A	H,G;a4:C	80(G),E;J$32,E,E;C	E,80(G)
Y(Z)
a5:
Y(Z)
a6:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a7:O	Tbnd(SB);a8:R	a8

TEXT ·Fn8445(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$28,H,K;D	K,K;C(G)(K),K;M	K,a5;J$16,H,K;D	K,K;C(G)(K),K;W$56,K,N;D	N,N;C(G)(N),N;AF$1,N;n	a4;W$40,K,E;D	E,E;C(G)(E),E;W$48,K,H;AH$65280,E;k	a0;A	H,E;R	a3;a0:w$255,E,E;Q$10,E;k	a1;D	H,E;C(G)(E),E;J$17,E,H;D	H,H;d(G)(H),H;J$8,E,E;T	H,a3;R	a2;a1:A	H,E;a2:D	E,F;C(G)(F),F;D	F,F;C(G)(F),K;J$1,K,K;C	K,(G)(F);a3:D	E,H;A(G)(H),H;J$8,E,E;D	E,E;C(G)(E),E;J$8,I,F;D	F,F;C	E,(G)(F);D	I,E;A	H,(G)(E)
Y(Z)
a4:A	c,H;A$9057933,I;A	c,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13876(SB)
A	m+0(FP),G
C	40(G),G;M	G,a6
Y(Z)
a5:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;T	H,a7;a6:
Y(Z)
a7:
Y(Z)

TEXT ·Fn8452(SB),$144-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),j;C	80(E),V;C	V,108a;W$16,V,G;C	G,116a;C	G,80(E);D	I,f;A(j)(f),X;J$1,X,X;A	X,(j)(f);J$8,I,f;D	f,f;J$12,I,X;D	X,X;C(j)(X),g;J$6,g,l;D	l,l;d(j)(l),l;C(j)(f),P;AI$2,l,a1
C	I,l1+12(FP)
C	P,104a;A	X,120a;A E,8a;O ·gcasmFwdFn11446(SB);C 16a,E
A	m+0(FP),H
C	40(H),I;M	I,a2;C	E,112a;A	32(H),G;A	G,128a;A	120a,K;C(G)(K),I;A$156,F;A	E,G;A	H,E;A	G,H;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	112a,G;J$8,G,K;D	K,K;A	128a,N;C(N)(K),K;J$4,K,P;D	P,P;d(N)(P),P;AI$6,P,a0
A	m+0(FP),E
C	l1+12(FP),I
C	116a,G;C	104a,P;A	N,j;C	112a,g;R	a1;a0:D	K,V;C(N)(V),f;J$1,f,f;C	f,(N)(V)
A	m+0(FP),E
C	l1+12(FP),I
C	116a,G;C	104a,P;A	N,j;C	112a,g;a1:J$24,I,V;D	V,V;C(j)(V),V;J$20,I,f;D	f,f;C(j)(f),F;A	g,H;A	V,I;A	c,K;A	c,N;A	c,U;A E,8a;S(H,I),16a;S(F,G),24a;S(K,N),32a;S(P,U),40a;O ·gcasmFwdFn12023(SB)
A	m+0(FP),E
C	40(E),j;M	j,a2;C	116a,H;A E,8a;C H,16a;O ·gcasmFwdFn13668(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a2;C	E,100a;A	I,E;C	116a,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),I
C	40(I),F;T	F,a3;a2:A	c,E
C E,r0+16(FP)
Y(Z)
a3:C	108a,H;C	H,80(I);C	100a,H;Q$0,H;A$2,H;v	EQ,H,c,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn8547(SB),$80-20
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$24,H,G;D	G,G;C(F)(G),G;M	G,a1;J$16,H,G;D	G,G;J$24,I,K;D	K,K;A(F)(G),G;C(F)(K),K;T	K,a0;SCVTFD	G,F0;R	a2;a0:J$16,I,K;D	K,K;A(F)(K),K;s	G,K;A$1,G;A$-1,K;v	LT,G,K,G;R	a6;a1:J$20,G,H;A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn13787(SB);z 24a,F0
A	m+0(FP),E
C	40(E),F;M	F,a3;A	32(E),F
C	l1+12(FP),G
J$24,G,K;D	K,K;C(F)(K),K;M	K,a2;J$16,G,H;D	H,H;A(F)(H),H;SCVTFD	H,F1;R	a5;a2:z	F0,64a;J$20,K,H;A	c,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn13787(SB);z 24a,F0
A	m+0(FP),F
C	40(F),G;T	G,a4;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:A	32(F),F
C	l1+12(FP),G
z	F0,F1;z	64a,F0;a5:Am	F1,F0;A$-1,H;A$1,I;v	MI,H,I,H;v	NE,H,c,H;A	G,I;A	H,G
C	l0+8(FP),H
a6:A	c,K;W	G,K,G;M	G,a7;J$12,H,H;D	H,H;C(F)(H),H;J$12,I,I;D	I,I;C(F)(I),I;Q	H,I;AC	LO,H;AC	HI,I;W	I,H,G;a7:A	G,E
C E,r0+16(FP)
Y(Z)

TEXT ·Fn8781(SB),$112-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;C	80(E),G;C	G,76a;W$4096,G,K;C	K,80(E);J$28,H,N;D	N,N;C(F)(N),N;M	N,a6
C	I,l1+12(FP)
C	K,92a;A	·_consts+480(SB),N;C(F)(N),H;Q$4096,G;k	a0;A E,8a;C H,16a;O ·gcasmFwdFn37993(SB);C 24a,E
A	m+0(FP),I
A	32(I),F;M	E,a2;A	·_consts+280(SB),G;A$48,K;C	K,(F)(G);A	I,E;A	c,H;R	a3;a0:C	H,80a;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;J$1,E,I;Q$4096,I;Aa	a1
A	m+0(FP),E
A	32(E),F;A	·_consts+280(SB),I;A$68,G;C	G,(F)(I);A	c,H;R	a3;a1:
A	m+0(FP),E
C	92a,H;C	80a,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn37991(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	F,I;A	G,F;a2:A	E,H;A	I,E;a3:M	H,a4
C	l1+12(FP),H
J$8,H,H;D	H,H;A$2,I;C	I,(F)(H);R	a7;a4:C	92a,H;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,88a;J$28,E,I;w$-8,I,H
A	m+0(FP),E
A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a8;A	32(I),G;J$16,E,K;D	K,K;C	88a,F;C	F,(G)(K);J$8,E,K;D	K,K;A	c,(G)(K);D	E,K;A$94489280513,N;A	N,(G)(K);T	F,a5;C	E,84a;A	G,96a;J$20,E,H;A	I,E;C	92a,I;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	84a,E
A	m+0(FP),I
C	88a,F;A	96a,G;a5:
C	l1+12(FP),H
J$8,H,K;D	K,K;A$262,N;C	N,(G)(K);D	H,H;C	E,(G)(H);J	F,E,E;J$20,E,E;D	E,E;r	c,(G)(E);A	I,E;R	a7;a6:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),I;M	I,a8;A	H,E;a7:C	76a,H;C	H,80(E)
Y(Z)
a8:
Y(Z)

TEXT ·Fn8805(SB),$80-12
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	a9;a0:A	32(E),G;W$32,F,F;C	F,80(E);J$20,H,F;D	F,F;C(G)(F),H;A	·_consts+488(SB),F;C(G)(F),K;Q	H,K;k	a1;C	c,(G)(F);a1:
A	E,m+0(FP)
C	H,60a;J$16,H,F;D	F,F;A	F,64a;d(G)(F),K;T	K,a2;J$8,H,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),I;M	I,a6;A	32(E),G;A	64a,F;C	c,(G)(F);C	60a,H;a2:d(G)(F),K;T	K,a3;J$8,H,H;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),E
C	40(E),I;M	I,a6;A	32(E),G;A	64a,F;C	c,(G)(F);C	60a,H;a3:D	H,F;C(G)(F),K;T	K,a5;A	F,64a;J$4,K,N;D	N,N;C(G)(N),G;T	G,a4;u	56(E),(N,P);s	P,G;AA	a8;J	G<<4,N,G;u(G),(G,t);A	Ty4(SB),N;s	N,G;k	a7;C	K,56a;A(t),I;A	K,H;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a6;C	56a,K;a4:A	K,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a6;A	32(E),I;A	64a,F;C	c,(I)(F);C	60a,H;a5:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),F;M	F,a6;C	80(I),E;J$32,E,E;C	E,80(I)
Y(Z)
a6:
Y(Z)
a7:A	G,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:R	a9

TEXT ·Fn9028(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;D	H,G;C(F)(G),H;J$44,I,G;D	G,G;C(F)(G),I;C	I,72a;A E,8a;S(H,I),16a;O ·gcasmFwdFn11106(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),F
C	l1+12(FP),G
J$48,G,K;D	K,K;C(F)(K),N;T	N,a3;C	N,76a;C	c,(F)(K);J$164,N,K;D	K,K;A	K,80a;C(F)(K),H;D	G,F;ROR$3,F,I;A E,8a;C H,16a;A I,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),E
C	40(E),F;M	F,a4;A	32(E),F;A	80a,G;C(F)(G),H;J$24,H,K;D	K,K;C(F)(K),K;T	K,a0
C	l1+12(FP),G
R	a3;a0:A E,8a;C H,16a;O ·gcasmFwdFn13313(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I;C	76a,F;J$80,F,F;D	F,F;d(I)(F),F;A	80a,G;C(I)(G),H;AI$0,F,a1;A E,8a;C H,16a;O ·gcasmFwdFn38023(SB)
A	m+0(FP),E
A	32(E),I;R	a2;a1:A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	32(E),I;a2:A	80a,G;C	c,(I)(G)
C	l1+12(FP),G
A	I,F;a3:J$40,G,K;D	K,K;A$-4294967296,N;A	N,(F)(K);J$32,G,G;D	G,G;r	c,(F)(G)
C	l0+8(FP),G
J$4,G,G;D	G,G;C(F)(G),H;C	72a,F;A	F,I;A E,8a;C H,16a;A I,24a;O ·gcasmFwdFn13312(SB);C 32a,E
A	m+0(FP),F
C	40(F),F;T	F,a5;a4:
Y(Z)
a5:
Y(Z)

TEXT ·Fn9046(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),G;J$28,H,K;D	K,K;C(G)(K),K;Q$1,K;k	a2;J$16,H,K;D	K,K;C(G)(K),K;W$24,K,N;D	N,N;d(G)(N),N;M	N,a0;A	·_consts+496(SB),K;C(G)(K),H;A$8667581,I;A	c,F;A E,8a;S(H,I),16a;A F,24a;O ·gcasmFwdFn11970(SB);C 32a,E
A	m+0(FP),G
C	40(G),G;M	G,a3
Y(Z)
a0:
C	H,l0+8(FP)
C	K,84a;W$40,K,H;C	H,80a;A E,8a;C H,16a;O ·gcasmFwdFn13803(SB)
A	m+0(FP),I
C	40(I),F;M	F,a3;A	32(I),E
C	l0+8(FP),H
J$48,H,I;D	I,I;C(E)(I),I;J$52,H,F;D	F,F;C(E)(F),F;J$56,H,H;D	H,H;C(E)(H),H;C	84a,G;W$32,G,K;D	K,K;C	H,(E)(K);W$36,G,G;D	G,G;C	F,(E)(G);C	80a,F;D	F,F;C	I,(E)(F);AH$65280,H;n	a1;D	I,H;C(E)(H),I;J$1,I,I;C	I,(E)(H);a1:
Y(Z)
a2:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a3;A$1,H;A	c,I;A	c,F;A	c,G;A	c,K;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;T	N,a4;a3:
Y(Z)
a4:
Y(Z)

TEXT ·Fn9054(SB),$128-20
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$24,H,F;D	F,F;A	F,104a;C(I)(F),F;J$16,H,G;D	G,G;C(I)(G),I;MVN	I,I;AQ$30,I,$1,I;W	I,F,I;Ah$4,I,I;J$104,I,H;A E,8a;C H,16a;O ·gcasmFwdFn11462(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a3;C	E,68a;A	32(I),F;J$48,E,G;D	G,G;A	c,(F)(G);J$40,E,G;D	G,G;A	G,96a;A	c,(F)(G);J$32,E,G;D	G,G;A	G,88a;A	c,(F)(G);J$24,E,G;D	G,G;A	G,80a;A	c,(F)(G);J$16,E,G;D	G,G;A	c,(F)(G);J$8,E,G;D	G,G;A	G,72a;A	c,(F)(G);D	E,G;A	G,112a;A	c,(F)(G);J$56,E,H;C	H,64a;A	I,E
C	l0+8(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn13598(SB)
A	m+0(FP),F
C	40(F),G;M	G,a3;A	32(F),H;C	68a,I;J$80,I,F;D	F,F;C	c,(H)(F);A	104a,F;C(H)(F),F;T	F,a4
C	l0+8(FP),G
J$19,G,K;D	K,K;d(H)(K),K;AI$1,K,a0;J$216,G,K;D	K,K;C(H)(K),K;M	K,a1;a0:J$32,G,K;R	a2;a1:A	·_consts+504(SB),N;C(H)(N),N;J	K,N,N;D	N,N;C(H)(N),K;a2:D	K,K;C(H)(K),K;D	G,G;d(H)(G),G;J$88,I,N;J	F<<4,K,P;Q$1,G;k	ab;w$3,F,G;M	G,a9;R	a5;a3:A	c,E
C E,r0+16(FP)
Y(Z)
a4:A	88a,F;A	c,(H)(F);A	72a,F;C	c,(H)(F);A	112a,F;A	c,(H)(F);A	96a,F;C	c,(H)(F);J$44,I,I;D	I,I;A$4294967295,F;A	F,(H)(I);A	80a,I;A$1,F;C	F,(H)(I);C	64a,E
C E,r0+16(FP)
Y(Z)
a5:W$1,F,F;w$268435455,F,F;Q$3,F;AA	a7;R	a4;a6:J$64,N,N;A	F,K;a7:J$8,K,F;D	F,F;A(H)(F),F;J$8,N,G;D	G,G;A	F,(H)(G);D	K,F;A(H)(F),F;D	N,G;A	F,(H)(G);J$24,K,F;D	F,F;A(H)(F),F;J$24,N,G;D	G,G;A	F,(H)(G);J$16,K,F;D	F,F;A(H)(F),F;J$16,N,G;D	G,G;A	F,(H)(G);J$40,K,F;D	F,F;A(H)(F),F;J$40,N,G;D	G,G;A	F,(H)(G);J$32,K,F;D	F,F;A(H)(F),F;J$32,N,G;D	G,G;A	F,(H)(G);J$48,K,F;D	F,F;A(H)(F),F;J$48,N,G;D	G,G;A	F,(H)(G);J$56,K,F;D	F,F;A(H)(F),F;J$56,N,G;D	G,G;A	F,(H)(G);J$64,K,F;Q	F,P;k	a6;R	a4;a8:W$1,G,G;a9:J$8,K,U;D	U,U;A(H)(U),U;J$8,N,j;D	j,j;A	U,(H)(j);D	K,U;A(H)(U),U;D	N,j;A	U,(H)(j);J$16,N,N;J$16,K,K;Q$1,G;k	a8;R	a5;aa:J$16,N,N;A	F,K;ab:J$4,K,F;D	F,F;C(H)(F),F;D	K,G;C(H)(G),G;J$8,K,U;D	U,U;C(H)(U),U;J$8,N,j;D	j,j;C	U,(H)(j);J$4,N,j;D	j,j;C	F,(H)(j);D	N,F;C	G,(H)(F);AH$65280,U;n	ac;D	G,F;C(H)(F),G;J$1,G,G;C	G,(H)(F);ac:J$12,K,F;D	F,F;C(H)(F),F;J$12,N,G;D	G,G;C	F,(H)(G);J$16,K,F;Q	F,P;k	aa;R	a4

TEXT ·Fn9184(SB),$96-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),N;J$28,H,P;D	P,P;C(N)(P),P;Q$1,P;k	a2;J$56,H,P;D	P,P;d(N)(P),P;J$48,H,U;Q$9,P;n	a0;A$9,H;A$1,I;A$14,F;R	a3;a0:
C	I,l1+12(FP)
D	U,G;A	G,80a;C(N)(G),H;A	·_consts+512(SB),G;C(N)(G),F;A$8546585,I;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn13504(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,a4;T	E,a1;A	32(G),I;A	·_consts+520(SB),F;A$1,K;C	K,(I)(F);A	80a,F;C(I)(F),H;A	G,E;A E,8a;C H,16a;O ·Fn13501(SB)
A	m+0(FP),I
C	40(I),F;M	F,a4;A	32(I),E;A	·_consts+520(SB),H;C	c,(E)(H)
C	l1+12(FP),H
J$8,H,I;D	I,I;A$4,F;C	F,(E)(I);A	·_consts+528(SB),I;C(E)(I),I;D	H,H;A	I,(E)(H);a1:
Y(Z)
a2:A$1,H;A	H,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn11502(SB)
A	m+0(FP),E
C	40(E),F;M	F,a4;A$1,H;A	c,I;A	c,F;A	c,U;a3:A	F,G;A	U,K;A	c,F;A E,8a;S(H,I),16a;S(F,G),24a;C K,32a;O ·gcasmFwdFn11503(SB)
A	m+0(FP),N
C	40(N),N;M	N,a4
Y(Z)
a4:
Y(Z)

TEXT ·Fn9639(SB),$64-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$28,H,G;D	G,G;C(F)(G),G;M	G,a7
C	I,l1+12(FP)
J$16,H,G;D	G,G;C(F)(G),G;W$4,G,G;D	G,G;C(F)(G),G;J$12,G,G;D	G,G;C(F)(G),G;W$1,G,K;Q$1,K;AZ	a1;Q$1,G;k	a0;A$8749116,H;R	a4;a0:Q$2,G;k	a5;A$8879729,H;R	a4;a1:Q$3,G;k	a2;A$9389509,H;R	a4;a2:Q$4,G;k	a3;A$9374426,H;R	a4;a3:Q$5,G;k	a5;A$8395819,H;a4:A	·_consts+536(SB),G;C(F)(G),F;A	H,I;A	F,H;A E,8a;S(H,I),16a;O ·gcasmFwdFn11959(SB);C 24a,E
A	m+0(FP),F
C	40(F),G;M	G,a8;A	32(F),F;D	E,H;C(F)(H),I;J$1,I,I;C	I,(F)(H)
C	l1+12(FP),H
D	H,I;C	E,(F)(I);A$776,E;R	a6;a5:A	I,H;A$1,E;a6:J$8,H,H;D	H,H;C	E,(F)(H)
Y(Z)
a7:A E,8a;O ·gcasmFwdFn11501(SB)
A	m+0(FP),H
C	40(H),H;T	H,a9;a8:
Y(Z)
a9:
Y(Z)

TEXT ·Fn9664(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	ab;a0:A	32(E),G;W$32,F,F;C	F,80(E);J$16,H,F;D	F,F;C(G)(F),F;J$292,F,K;D	K,K;C(G)(K),G;u	56(E),(K,N);s	N,G;AA	aa;J	G<<4,K,G;u(G),(G,t);A	Ty3(SB),K;s	K,G;k	a9
A	E,m+0(FP)
C	H,l0+8(FP)
A(t),I;A	F,H;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a4;A	32(I),F
C	l0+8(FP),G
W$4,G,K;D	K,K;W$8,G,N;D	N,N;C(F)(N),N;J$8,N,N;D	N,N;C(F)(N),N;u	56(I),(P,U);C(F)(K),H;s	U,N;AA	a8;J	N<<4,P,F;u(F),(F,t);A	Ty3(SB),K;s	K,F;k	a7;C	E,52a;A(t),F;A	I,E;O(F)
A	m+0(FP),I
C	40(I),F;M	F,a4;A	32(I),F;M	E,a3;C	52a,H;D	H,G;C(F)(G),K;W$1,K,N;C	N,(F)(G);Q$1,K;n	a1;J$4,H,G;D	G,G;C(F)(G),F;A$-1008,G;AH	G,F;k	a2;A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn13207(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	E,I;R	a2;a1:A	I,E;A E,8a;C H,16a;O ·gcasmFwdFn13596(SB)
A	m+0(FP),E
C	40(E),I;M	I,a4;A	E,I;a2:A	I,E;A E,8a;O ·gcasmFwdFn11491(SB)
A	m+0(FP),H
C	40(H),I;M	I,a4;A	c,E;R	a6;a3:C	52a,H;W$4,H,G;D	G,G;C	E,(F)(G);A	I,E
C	l0+8(FP),I
A E,8a;S(H,I),16a;O ·gcasmFwdFn13604(SB)
A	m+0(FP),F
C	40(F),G;T	G,a5;a4:A	c,E
C E,r0+16(FP)
Y(Z)
a5:A	F,H;C	52a,E;a6:C	80(H),I;J$32,I,I;C	I,80(H)
C E,r0+16(FP)
Y(Z)
a7:A	F,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);a8:O	Tbnd(SB);a9:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);aa:O	Tbnd(SB);ab:AU$0;R	ab

TEXT ·Fn9741(SB),$96-28
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C l2+16(FP),F
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	aa;a0:A	32(E),K;W$32,G,G;C	G,80(E);D	I,G;C(K)(G),N;M	N,a1;D	H,I;C	c,(K)(I);A	c,F;R	a5;a1:J$4,I,P;D	P,P;C(K)(P),P;Q	N,P;k	a2;D	H,I;A$9176619,F;C	F,(K)(I);R	a5;a2:D	F,U;C(K)(U),K;u	56(E),(U,j);W	N,P,I;s	j,K;AA	a9;J	K<<4,U,K;u(K),(K,t);A	Ty2(SB),N;s	N,K;k	a8
A	E,m+0(FP)
C	H,l0+8(FP)
A	G,72a;C	I,68a;A(t),G;A	F,H;O(G)
A	m+0(FP),F
C	40(F),G;M	G,a7;M	E,a3;A	c,E;R	a6;a3:A	32(F),G;C	68a,H;T	H,a4;C	E,64a;A	G,80a;A	72a,K;C(G)(K),I;A	E,G;A	F,E;A	H,K;A	G,H;A	K,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	64a,E;C	68a,H
A	m+0(FP),F
A	80a,G;a4:
C	l0+8(FP),I
D	I,K;C	E,(G)(K);J	H,E,H;A	F,E;A	H,F;A	G,K;A	I,H;a5:J$4,H,H;D	H,H;C	F,(K)(H);A	E,F;A$1,E;a6:C	80(F),H;J$32,H,H;C	H,80(F)
C E,r0+24(FP)
Y(Z)
a7:A	c,E
C E,r0+24(FP)
Y(Z)
a8:A	K,E;A	N,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:AU$0;R	aa

TEXT ·Fn9896(SB),$64-20
L
A m+0(FP),E
C l0+8(FP),H
C	80(E),F;C	96(E),G;W	G,F,G;Q$65536,G;AV	a0;O Hp24(SB);R	ae;a0:
A	E,m+0(FP)
A	32(E),G;W$32,F,F;C	F,80(E);D	H,F;C(G)(F),F;J$24,F,F;D	F,F;d(G)(F),K;A	·_consts+544(SB),N;J	K<<2,N,N;D	N,N;C(G)(N),N;T	N,a1
C	H,l0+8(FP)
A	F,48a;R	ab;a1:A	·_consts+552(SB),F;C(G)(F),F;D	F,N;C(G)(N),N;Q	N,K;AA	a2;J$4,F,F;D	F,F;C(G)(F),F;D	K,N;J	N>>3,F,F;D	F,F;d(G)(F),F;w$7,K,N;A$1,P;Ah	N,P,N;w	F,N,F;R	a3;a2:A	c,F;a3:M	F,a4;A$2,H;R	a6;a4:A	·_consts+560(SB),F;J	K<<2,F,F;D	F,F;C(G)(F),F;M	F,a5;A$2,H;R	a6;a5:u	56(E),(G,K);s	K,F;AA	a9;J	F<<4,G,F;u(F),(F,t);A	Ty3(SB),G;s	G,F;k	a8;A(t),I;O(I)
A	m+0(FP),I
C	40(I),F;M	F,a7;A	E,H;A	I,E;a6:C	80(E),I;J$32,I,I;C	I,80(E);A	H,E
C E,r0+16(FP)
Y(Z)
a7:A	c,E
C E,r0+16(FP)
Y(Z)
a8:A	F,E;A	G,H;A	Ty1(SB),I;O	Tsig(SB);a9:O	Tbnd(SB);aa:
C	l0+8(FP),H
A	G,N;A	F,G;A	48a,F;ab:D	N,K;C(G)(K),G;u	56(E),(K,P);s	P,G;AA	ad;J	G<<4,K,G;u(G),(G,t);A	Ty3(SB),K;s	K,G;k	ac;C	N,44a;A(t),I;O(I)
A	m+0(FP),E
C	40(E),I;M	I,a7;A	32(E),F;C	44a,G;J$4,G,G;D	G,G;C(F)(G),G;M	G,aa;A	48a,N;d(F)(N),K
C	l0+8(FP),H
A	F,G;R	a1;ac:A	G,E;A	K,H;A	Ty1(SB),I;O	Tsig(SB);ad:O	Tbnd(SB);ae:R	ae

TEXT ·Fn991(SB),$64-12
L
A m+0(FP),E
C l0+8(FP),H
A	32(E),I;J$20,H,F;D	F,F;C	c,(I)(F);J$12,H,F;D	F,F;A	c,(I)(F);A$24,H;A E,8a;C H,16a;O ·gcasmFwdFn11413(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a0;A	32(I),F;J$20,E,G;D	G,G;r	c,(F)(G);D	E,G;A$1,K;A	K,(F)(G);J$12,E,G;D	G,G;A	K,(F)(G);A	·_consts+72(SB),G;C	E,(F)(G);J$8,E,G;D	G,G;J$20,E,K;C	K,(F)(G);A	I,E;A$24,H;A E,8a;C H,16a;O ·gcasmFwdFn11413(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;M	F,a0;A	32(I),F;D	E,G;A$1,K;A	K,(F)(G);J$12,E,G;D	G,G;A	K,(F)(G);A	·_consts+80(SB),G;C	E,(F)(G);J$20,E,G;D	G,G;A$1,K;r	K,(F)(G);J$8,E,G;D	G,G;J$20,E,K;C	K,(F)(G);A	I,E;A$24,H;A E,8a;C H,16a;O ·gcasmFwdFn11413(SB);C 24a,E
A	m+0(FP),I
C	40(I),F;T	F,a1;a0:
Y(Z)
a1:A	32(I),H;D	E,I;A$1,F;A	F,(H)(I);J$12,E,I;D	I,I;A	F,(H)(I);A	·_consts+88(SB),I;C	E,(H)(I);J$20,E,I;D	I,I;A$2,F;r	F,(H)(I);J$8,E,I;D	I,I;J$20,E,E;C	E,(H)(I)
Y(Z)

TEXT ·Fn9945(SB),$80-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
A	32(E),F;J$4,H,G;D	G,G;A	G,64a;C(F)(G),K;T	K,a0;D	H,N;C(F)(N),N;T	N,a0;W$1,K,P;J$1,N,U;Q	U,P;AA	a2;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
J$8,H,G;D	G,G;A	G,56a;C(F)(G),H;J$1025,K,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),F;A	56a,G;C	E,(F)(G);A	64a,G;C(F)(G),K;J$1025,K,K;C	K,(F)(G)
C	l0+8(FP),G
D	G,K;C(F)(K),K;T	K,a1;A	G,H
C	l1+12(FP),I
A	K,N;R	a3;a1:D	E,H;r	c,(F)(H);A	G,H
C	l1+12(FP),I
A	c,N;R	a3;a2:J$8,H,G;D	G,G;C(F)(G),E;a3:J	N,E,E;D	E,E;r	I,(F)(E);J$8,H,E;D	E,E;C(F)(E),E;D	H,H;C(F)(H),I;J	I,E,E;J$1,E,E;D	E,E;r	c,(F)(E);C(F)(H),E;J$1,E,E;C	E,(F)(H)
Y(Z)

TEXT ·Fn9990(SB),$128-16
L
A m+0(FP),E
C l0+8(FP),H
C l1+12(FP),I
C	80(E),G;C	96(E),K;W	K,G,K;Q$65536,K;AV	a0;O Hp24(SB);R	an;a0:
A	E,m+0(FP)
C	H,l0+8(FP)
C	I,l1+12(FP)
C	G,76a;A	32(E),K;W$16,G,N;C	N,80(E);J$4,I,N;D	N,N;A	N,104a;C(K)(N),P;T	P,a1;D	I,U;C(K)(U),U;T	U,a1;W$1,P,j;J$1,U,V;Q	V,j;AA	a3;a1:J$8,I,F;D	F,F;A	F,96a;C(K)(F),H;J$1025,P,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	96a,K;C	E,(G)(K);A	104a,K;C(G)(K),N;J$1025,N,N;C	N,(G)(K)
C	l1+12(FP),N
D	N,P;C(G)(P),P;T	P,a2
C	l0+8(FP),H
A	N,I;A	G,K;A	P,U;C	76a,G;A	E,P;A	F,E;R	a4;a2:D	E,P;r	c,(G)(P)
C	l0+8(FP),H
A	N,I;A	G,K;A	E,P;A	c,U;A	F,E;C	76a,G;R	a4;a3:J$8,I,P;D	P,P;C(K)(P),P;a4:J	U,P,N;D	N,N;A$32,P;r	P,(K)(N);J$8,I,N;D	N,N;A	N,96a;C(K)(N),N;D	I,P;A	P,88a;C(K)(P),U;J	N,U,N;J$1,N,N;D	N,N;r	c,(K)(N);C(K)(P),N;J$1,N,N;C	N,(K)(P);D	H,N;C(K)(N),N;J$4,H,P;D	P,P;C(K)(P),I;W$4,G,F;C	F,84a;A	N,H;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn9972(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,al;C	E,80a;A	32(G),K;C	76a,N;W$4,N,P;D	P,P;C(K)(P),F;C	F,72a;A	104a,P;C(K)(P),U;T	U,a5;A	88a,j;C(K)(j),V;T	V,a5;W$1,U,f;J	F,V,X;Q	X,f;AA	a7;a5:A	96a,N;C(K)(N),H;J	F,U,F;J$1024,F,I;A	G,E;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	96a,K;C	E,(G)(K);A	104a,N;C(G)(N),P;C	72a,U;J	U,P,P;J$1024,P,P;C	P,(G)(N);A	88a,P;C(G)(P),j;T	j,a6;A	U,F;C	76a,N;A	104a,P;A	K,U;A	G,K;A	j,V;A	E,f;C	80a,E
A	m+0(FP),G
A	88a,j;R	a8;a6:D	E,j;r	c,(G)(j);A	U,F;C	76a,N;A	104a,P;A	K,U;A	88a,j;A	G,K;A	c,V;A	E,f;C	80a,E
A	m+0(FP),G
R	a8;a7:A	96a,U;C(K)(U),f;a8:T	F,a9;A	K,112a;J	V,f,H;A	E,I;A	G,E;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);C	80a,E;C	72a,F
A	m+0(FP),G
A	112a,K;A	96a,U;A	88a,j;a9:C(K)(U),I;C(K)(j),N;J	I,N,I;J	F,I,I;D	I,I;r	c,(K)(I);C(K)(j),I;J	F,I,I;C	I,(K)(j);A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,al;A	32(E),G;A	104a,K;C(G)(K),N;T	N,aa;A	88a,P;C(G)(P),U;T	U,aa;W$1,N,j;J$2,U,V;Q	V,j;AA	ab;aa:A	96a,F;C(G)(F),H;J$1026,N,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	96a,K;C	E,(G)(K);A	104a,N;C(G)(N),P;J$1026,P,P;C	P,(G)(N);A	88a,P;C(G)(P),U;M	U,ac;D	E,j;r	c,(G)(j);A	c,U;R	ac;ab:A	96a,N;C(G)(N),j;A	E,F;A	j,E;ac:A	G,112a;J	U,E,H;A	F,E;A$9597001,I;A$2,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB);A	96a,G;A	112a,K;C(K)(G),N;A	88a,P;C(K)(P),U;J	N,U,N;J$2,N,N;D	N,N;r	c,(K)(N);C(K)(P),N;J$2,N,N;C	N,(K)(P)
C	l0+8(FP),N
J$8,N,U;D	U,U;C(K)(U),U;T	U,ah;J$8,U,G;D	G,G;C(K)(G),H;D	U,G;C(K)(G),I
A	m+0(FP),E
C	84a,F;A E,8a;S(H,I),16a;C F,24a;O ·gcasmFwdFn9972(SB);C 32a,E
A	m+0(FP),G
C	40(G),K;M	K,al;C	E,64a;A	E,H;A	G,E;A E,8a;C H,16a;O ·gcasmFwdFn37997(SB);C 24a,E;C	E,68a
A	m+0(FP),I
A	32(I),F;A	104a,G;C(F)(G),K;T	K,ad;A	88a,N;C(F)(N),P;T	P,ad;W$1,K,U;J	E,P,j;Q	j,U;AA	ae;ad:A	96a,G;C(F)(G),H;J	E,K,F;J$1024,F,F;A	I,E;A	F,I;A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	96a,K;C	E,(G)(K);A	104a,N;C(G)(N),P;C	68a,U;J	U,P,P;J$1024,P,P;C	P,(G)(N);A	88a,P;C(G)(P),j;M	j,af;D	E,j;r	c,(G)(j);A	c,j;R	af;ae:A	96a,K;C(F)(K),U;A	G,N;A	F,G;A	P,j;A	U,E;A	I,F;A	88a,P;C	68a,U;af:T	U,ag;A	G,112a;J	j,E,H;A	F,E;C	64a,I;A	U,F;A E,8a;S(H,I),16a;C F,24a;O Hp5(SB)
A	m+0(FP),F
A	112a,G;A	96a,K;A	88a,P;C	68a,U;ag:C(G)(K),I;C(G)(P),K;J	I,K,I;J	U,I,I;D	I,I;r	c,(G)(I);C(G)(P),I;J	U,I,I;C	I,(G)(P);A	F,E;C	64a,H;A E,8a;C H,16a;O ·gcasmFwdFn11415(SB)
A	m+0(FP),E
C	40(E),I;M	I,al;A	32(E),G
C	l0+8(FP),N
A	88a,P;A	G,K;A	96a,G;ah:A	104a,F;C(K)(F),U;T	U,ai;C(K)(P),j;T	j,ai;W$1,U,V;J$1,j,f;Q	f,V;AA	aj;ai:C(K)(G),H;J$1025,U,I
A	m+0(FP),E
A E,8a;S(H,I),16a;O ·gcasmFwdFn38025(SB);C 24a,E
A	m+0(FP),F
A	32(F),G;A	96a,K;C	E,(G)(K);A	104a,N;C(G)(N),P;J$1025,P,P;C	P,(G)(N);A	88a,N;C(G)(N),P;M	P,ak;D	E,P;r	c,(G)(P);A	c,P;R	ak;aj:C(K)(G),E
A	m+0(FP),F
A	P,N;A	j,P;A	K,H;A	G,K;A	H,G;ak:J	P,E,P;D	P,P;A$34,U;r	U,(G)(P);C(G)(K),K;C(G)(N),P;J	K,P,K;J$1,K,K;D	K,K;r	c,(G)(K);C(G)(N),K;J$1,K,K;C	K,(G)(N)
C	l0+8(FP),K
J$12,K,K;D	K,K;C(G)(K),H;T	H,am;A	F,E
C	l1+12(FP),I
A E,8a;S(H,I),16a;O ·Fn9990(SB)
A	m+0(FP),F
C	40(F),G;T	G,am;al:
Y(Z)
am:C	76a,E;C	E,80(F)
Y(Z)
an:R	an

DATA ·gcf64_c3dfffffffffffff+0(SB)/8,$0xc3dfffffffffffff
GLOBL ·gcf64_c3dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_43dfffffffffffff+0(SB)/8,$0x43dfffffffffffff
GLOBL ·gcf64_43dfffffffffffff(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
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
DATA ·gcf64_c0962066151add8b+0(SB)/8,$0xc0962066151add8b
GLOBL ·gcf64_c0962066151add8b(SB),RODATA|NOPTR,$8
DATA ·gcf64_7fc0000000000000+0(SB)/8,$0x7fc0000000000000
GLOBL ·gcf64_7fc0000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn15721_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn15721(SB),E
A E,ret+0(FP)
Y
TEXT ·Fn15942_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn15942(SB),E
A E,ret+0(FP)
Y
TEXT ·Fn17632_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn17632(SB),E
A E,ret+0(FP)
Y
TEXT ·Fn25554_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn25554(SB),E
A E,ret+0(FP)
Y
TEXT ·Fn2793_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn2793(SB),E
A E,ret+0(FP)
Y
TEXT ·Fn2829_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn2829(SB),E
A E,ret+0(FP)
Y
