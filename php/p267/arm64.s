//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp1 ·gcasmH1
#define Hp11 ·gcasmH11
#define Hp140 ·gcasmH140
#define Hp6 ·gcasmH6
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

#define A MOVW
#define C MOVD
#define a (RSP)
#define D MOVWU
#define E NO_LOCAL_POINTERS
#define F R0
#define G R3
#define H R1
#define I R4
#define J ADD
#define K R2
#define L R5
#define M CALL
#define N CBNZW
#define O R6
#define P CMPW
#define Q JMP
#define R RET
#define S R11
#define T R30
#define U R10
#define V R12
#define W SUB
#define X STPW
#define Y R7
#define Z CBZW
#define c R13
#define d MOVBU
#define f R8
#define g ZR
#define j R9
#define k MOVB
#define l R14
#define n BNE
#define q CMP
#define r BEQ
#define s LDP
#define t CSEL
#define u R26
#define v R15
#define w MOVHU
#define y UBFX
#define z AND
#define AA BHS
#define AB CSET
#define AC R27
#define AD HINT
#define AE ORR
#define AF MOVH
#define AG FMOVD
#define AH BGE
#define AI MUL
#define AJ R16
#define AK WORD
#define AL TBZ
#define AM MADDW
#define AN R17
#define AO R21
#define AP R22
#define AQ CMNW
#define AR EOR
#define AS LSR
#define AT R23
#define AU TSTW
#define AV R19
#define AW BGT
#define AY LSL
#define AZ TBNZ
#define Aa BLE
#define Ac R20
#define Ad MSUBW
#define Af BLO
#define Ag BHI
#define Ah BLS
#define Aj UMULH
#define Ak RORW
#define Al UBFIZ
#define Am FCMPD
#define An SCVTFWD
#define Aq BLT
#define Ar FMULD
#define As SDIVW
#define At MVN
#define Au R25
#define Av FADDD
#define Aw FMOVS
#define Ay CBNZ
#define Az CSETM
TEXT ·Fn10007(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$16,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,76a
C	m+0(FP),K
C	32(K),G;Z	F,a0;W$4,F,I;D	I,I;d(G)(I),I;AU$3,I;r	a0;C	G,80a;C	F,H;C$16,G;C	K,F;C	g,K;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	76a,F
C	m+0(FP),K
C	80a,G;a0:J$4,F,I;D	I,I;C$1,L;A	L,(G)(I);D	F,I
A	l0+8(FP),L
A	L,(G)(I);z$15,L,I;P$3,I;r	a1;C	g,H;Q	a2;a1:C	K,F;C$20,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;J$16,F,K;D	K,K;C$7684,I;A	I,(G)(K);D	F,K;C	g,(G)(K);J$8,F,K;D	K,K;C$24,I;C	I,(G)(K);C	F,H;A	76a,F;a2:J$12,F,K;D	K,K;A	H,(G)(K)
A F,r0+16(FP)
R(T)

TEXT ·Fn10112(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;A	80(F),I;A	I,76a;W$16,I,K;A	K,80(F);C	·_consts+304(SB),I;A(G)(I),I;J$4,I,I;D	I,I;A(G)(I),I;D	K,L;A	I,(G)(L);C$8442666,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn9949(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,80a;C	32(G),K
A	l0+8(FP),I
D	I,I;A(K)(I),K;A	K,72a;C	F,H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C$20,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,84a
C	m+0(FP),K
C	32(K),G;J$4,F,I;D	I,I;C$5,L;A	L,(G)(I);D	F,I;C$8822719,L;A	L,(G)(I);C	K,F;A	80a,H;A	68a,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn9952(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;A	84a,I;J$16,I,L;D	L,L;A	g,(G)(L);J$12,I,L;D	L,L;A	g,(G)(L);J$8,I,I;D	I,I;A	F,(G)(I);C	K,F;A	80a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),K
C	32(K),G;A	72a,I;J$8,I,I;Q	a2;a0:
R(T)
a1:J$12,H,I;a2:D	I,F;A(G)(F),H;N	H,a1;A	84a,H;A	H,(G)(F);A	76a,F;A	F,80(K)
R(T)

TEXT ·Fn10274(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),L;W$32,I,I;A	I,80(F);J$24,H,I;D	I,I;A(L)(I),I;N	I,a1;J$36,H,I;D	I,I;A(L)(I),I;Z	I,a2;a1:J$8,H,O;D	O,O;s	56(F),(Y,f);A	I,I;A(L)(O),H;q	f,I;AA	a5;J	I<<4,Y,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a4
C	F,m+0(FP)
C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a3;C	I,F;a2:A	80(F),H;J$32,H,H;A	H,80(F)
R(T)
a3:
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn10371(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),I;Z	I,a1;J$4,I,L;D	L,L;d(K)(L),L;AZ$6,L,a0;D	I,L;A(K)(L),O;W$1,O,Y;A	Y,(K)(L);P$1,O;n	a0
A	H,l0+8(FP)
C	G,48a;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K
A	l0+8(FP),H
C	48a,G;a0:A	g,(K)(G);a1:J$4,H,G;D	G,G;A	g,(K)(G);C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn10450(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$20,H,G;D	G,G;A(K)(G),I;Z	I,a5
C	F,m+0(FP)
C	G,80a;D	I,L;A(K)(L),H;Z	H,a2;C	L,72a;C F,8a;A H,16a;M ·gcasmFwdFn37372(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;N	F,a0;C	32(K),G;Q	a1;a0:C	K,F;C	g,H;C$2,K;C$8448944,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),F
A	40(F),L;N	L,a3;C	32(F),G;C	F,K;a1:C	72a,L;A	g,(G)(L);C	80a,L;A(G)(L),I;C	K,F;a2:C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a3:
R(T)
a4:C	32(K),F;C	80a,H;A	g,(F)(H);a5:
R(T)

TEXT ·Fn10646(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;A(I)(G),G;J$864,G,L;D	L,L;A(I)(L),L;J$168,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a6;J	I<<4,L,I;s(I),(I,u);C	Ty2(SB),L;q	L,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G
A	l0+8(FP),H
J$4,H,I;D	I,I;C	·_consts+312(SB),L;A(G)(L),L;s	56(F),(O,Y);d(G)(I),K;q	Y,L;AA	a4;J	L<<4,O,G;s(G),(G,u);C	Ty3(SB),I;q	I,G;n	a3;C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:
R(T)
a2:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a3:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn10650(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),O;J$16,H,Y;D	Y,Y;A(O)(Y),Y;Z	Y,a3
A	H,l0+8(FP)
Z	K,a0;C$9140360,O;Q	a1;a0:J$4,H,f;D	f,f;d(O)(f),O;z$64,O,O;P$0,O;C$9140360,O;C$9136329,f;t	NE,O,f,O;a1:
C	F,m+0(FP)
C	Y,H;C	O,K;C$8,G;C	g,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn11241(SB);A 40a,F
C	m+0(FP),O
A	40(O),Y;Z	Y,a2;C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(O),H
A	l0+8(FP),K
D	K,K;A	F,(H)(K);P$0,F;AB	EQ,F
A F,r0+16(FP)
R(T)
a3:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn10690(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;Z	H,a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
J$8,H,H;A	H,76a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;AQ$1,F;r	a0;C	G,80a;J$1,F,G;C	K,F
A	l1+12(FP),H
A	76a,K;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);C	80a,G;a0:
A	l0+8(FP),H
J$4,H,H;D	H,H;A(G)(H),F
A F,r0+24(FP)
R(T)
a1:C	32(F),H;C	·_consts+320(SB),G;C(H)(G),G;J$6,K,I;D	I,I;C	G,(H)(I);C	·_consts+328(SB),G;C(H)(G),G;D	K,K;C	G,(H)(K);C$2000,F
A F,r0+24(FP)
R(T)

TEXT ·Fn10691(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;D	H,L;A(I)(L),H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn11211(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;AL$31,F,a0;C	32(I),H
A	l0+8(FP),K
J$4,K,G;D	G,G;C$2000,I;A	I,(H)(G);C	·_consts+336(SB),G;A(H)(G),G;J$23,K,I;D	I,I;A	G,(H)(I);C	·_consts+344(SB),G;C(H)(G),G;J$16,K,I;D	I,I;C	G,(H)(I);C	·_consts+352(SB),G;C(H)(G),G;J$8,K,K;D	K,K;C	G,(H)(K);a0:
A F,r0+24(FP)
R(T)
a1:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn10711(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
k(F),AC;W$1,G,L;P$6,L;Ag	a1
C	F,m+0(FP)
A	I,l3+20(FP)
C	g,H;C$2,K;C$8513877,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),O;Z	O,a0
R(T)
a0:C	32(L),F
A	l3+20(FP),H
D	H,H;A	g,(F)(H)
R(T)
a1:C	32(F),F;D	I,K;A(F)(K),G;D	G,G;AG(F)(G),F0;J$8,H,G;D	G,G;C$5,I;A	I,(F)(G);D	H,H;AG	F0,(F)(H);A(F)(K),H;J$8,H,H;A	H,(F)(K)
R(T)

TEXT ·Fn10752(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;N	H,a0;C$1,F;Q	a5;a0:C	32(F),I;D	H,H;A(I)(H),H;N	H,a1;C$1,F;Q	a5;a1:N	K,a2;J$652,H,H;D	H,H;d(I)(H),H;D	G,K;k	H,(I)(K);Q	a3;a2:P$1,K;n	a4;J$16,H,H;D	H,H;C(I)(H),H;D	G,K;A	H,(I)(K);a3:C	g,F;Q	a5;a4:C$1,F;a5:
A F,r0+24(FP)
R(T)

TEXT ·Fn10754(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,G;C	g,F;Q	a3;a1:D	H,G;A(L)(G),G;N	G,a2;C	F,G;C	g,F;Q	a3;a2:J$36,G,G;D	G,G;C	·_consts+360(SB),I;A(L)(I),I;s	56(F),(O,Y);A(L)(G),H;q	Y,I;AA	a6;J	I<<4,O,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a5
C	F,m+0(FP)
C(u),G;C$24,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a4;a3:A	80(G),H;J$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn10755(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,G;C	g,F;Q	a3;a1:D	H,G;A(L)(G),G;N	G,a2;C	F,G;C	g,F;Q	a3;a2:J$32,G,G;D	G,G;C	·_consts+360(SB),I;A(L)(I),I;s	56(F),(O,Y);A(L)(G),H;q	Y,I;AA	a6;J	I<<4,O,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a5
C	F,m+0(FP)
C(u),G;C$24,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a4;a3:A	80(G),H;J$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn10779(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$24,H,G;D	G,G;A(I)(G),G;N	G,a1;J$28,H,G;D	G,G;A(I)(G),G;Z	G,a2;a1:J$8,G,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty5(SB),H;q	H,I;n	a4
C	F,m+0(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a3;C	g,F
C F,r0+16(FP)
R(T)
a2:C	F,K;C	g,F;a3:A	80(K),H;J$32,H,H;A	H,80(K)
C F,r0+16(FP)
R(T)
a4:C	I,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn10801(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;A	80(F),G;A	G,76a;W$16,G,G;A	G,84a;A	G,80(F);D	H,G;A(K)(G),G;J$20,G,G;D	G,G;A(K)(G),H;A	H,80a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;A	76a,I;W$8,I,I;D	I,I;C$13,L;A	L,(G)(I);A	84a,I;D	I,L
A	l0+8(FP),O
A	O,(G)(L);C$28085984,H;C	F,G;C	K,F;A	80a,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13291(SB);A 32a,F
C	m+0(FP),K
A	40(K),G;Z	G,a0
R(T)
a0:A	76a,F;A	F,80(K)
R(T)

TEXT ·Fn10867(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$12,H,G;D	G,G;A(I)(G),L;Z	L,a2;C	·_consts+368(SB),O;A(I)(O),I;s	56(F),(O,Y);q	Y,I;AA	a4;J	I<<4,O,I;s(I),(I,u);C	Ty6(SB),O;q	O,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(u),K;C	L,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),I;C	32a,F;A	g,(I)(F);C	K,F
A	l0+8(FP),H
Q	a2;a1:
R(T)
a2:J$16,H,H;D	H,H;A	g,(I)(H);A	80(F),H;J$32,H,H;A	H,80(F)
R(T)
a3:C	I,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn10874(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;D	H,K;C	g,(F)(K);J$60,H,K;D	K,K;C$1,G;AF	G,(F)(K);J$8,H,K;D	K,K;C	g,(F)(K);J$40,H,K;D	K,K;C$31536000,G;C	G,(F)(K);J$24,H,K;D	K,K;C$32768,G;C	G,(F)(K);J$16,H,K;D	K,K;C$4096,G;C	G,(F)(K);J$56,H,K;D	K,K;A	g,(F)(K);J$48,H,K;D	K,K;C$16000,G;C	G,(F)(K);J$32,H,H;D	H,H;C	g,(F)(H)
R(T)

TEXT ·Fn11015(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;C$28086840,H
A	l0+8(FP),K
C	F,G
C	m+0(FP),F
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F
C	m+0(FP),K
C	32(K),G;Z	F,a2;J$8,F,I;D	I,I;d(G)(I),I;P$4,I;r	a1;C	F,H;C	K,F;C	g,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn13641(SB);C 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0;C	g,F
A F,r0+16(FP)
R(T)
a0:C	32(G),H
A	l1+12(FP),K
D	K,K;C	F,(H)(K);C	g,F
A F,r0+16(FP)
R(T)
a1:D	F,H;C(G)(H),H
A	l1+12(FP),K
D	K,K;C	H,(G)(K);C	g,F
A F,r0+16(FP)
R(T)
a2:
A	l1+12(FP),H
D	H,H;C	g,(G)(H);C$-1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn11037(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;D	I,I;C	·_consts+376(SB),O;A(L)(O),O;s	56(F),(Y,f);A(L)(I),I;q	f,O;AA	a3;J	O<<4,Y,L;s(L),(L,u);C	Ty7(SB),O;q	O,L;n	a2
C	F,m+0(FP)
A	G,l2+16(FP)
A	I,64a;C(u),I;C	g,G;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a0;A	F,68a;A	64a,H;C	F,K
A	l2+16(FP),G
C	I,F;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13287(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K;A	68a,H;J$4,H,G;D	G,G;d(K)(G),G;AZ$6,G,a1;D	H,G;A(K)(G),I;W$1,I,L;A	L,(K)(G);P$1,I;n	a1;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a1;a0:
R(T)
a1:
R(T)
a2:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);AD$0

TEXT ·Fn11056(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;J$1,F,G
C	m+0(FP),F
A	l1+12(FP),H
C$92,K;C F,8a;X(H,K),16a;A G,24a;M ·Fn37984(SB);A 32a,F;A	F,68a
C	m+0(FP),F
A	l1+12(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;J$1,F,G
C	m+0(FP),F
A	l1+12(FP),H
C$47,K;C F,8a;X(H,K),16a;A G,24a;M ·Fn37984(SB);A 32a,F;A	68a,H;Z	H,a0;N	F,a2;a0:Z	H,a1;J$1,H,F
A F,r0+16(FP)
R(T)
a1:P$0,F
A	l1+12(FP),H
CSINC	EQ,H,F,F
A F,r0+16(FP)
R(T)
a2:P	H,F;t	LO,H,F,H;J$1,H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn11099(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$4,G,L;D	L,L;A(I)(L),O;J$1,O,Y;A	Y,(I)(L);D	G,G;A(I)(G),G;J	O<<3,G,G;D	G,L;A	H,(I)(L);J$6,G,H;D	H,H;AF	g,(I)(H);J$4,K,H;D	H,H;A(I)(H),H;AY$10,H,K;z$12288,K,K;z$3,H,H;AE	H,K,H;J$4,G,K;D	K,K;AF	H,(I)(K);C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn11130(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$28,K,G;D	G,G;A	g,(F)(G);D	H,G;J$24,K,I;D	I,I;A(F)(G),L;A	L,(F)(I);Z	L,a0;J$28,L,I;D	I,I;A	K,(F)(I);Q	a1;a0:J$4,H,I;D	I,I;A	K,(F)(I);a1:A	K,(F)(G);J$44,K,K;D	K,K;A	H,(F)(K);J$8,H,H;D	H,H;C(F)(H),K;J$1,K,K;C	K,(F)(H)
R(T)

TEXT ·Fn11132(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn11131(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;Z	F,a2;C	32(G),F
A	l0+8(FP),H
D	H,K;A(F)(K),G
A	l1+12(FP),I
P	G,I;n	a0;A	g,(F)(K);C	g,K;Q	a1;a0:J$28,I,K;D	K,K;A(F)(K),K;J$24,K,G;D	G,G;A	g,(F)(G);a1:J$4,H,G;D	G,G;A	K,(F)(G);J$8,H,H;D	H,H;C(F)(H),K;W$1,K,K;C	K,(F)(H);a2:
R(T)
a3:
R(T)

TEXT ·Fn11135(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$4,H,H;D	H,H;A(G)(H),H;Z	H,a0;J$56,H,I;D	I,I;A(G)(I),I;N	I,a2;a0:N	K,a1;C	g,I;Q	a4;a1:C	g,H;C	g,I;Q	a3;a2:Z	K,a4;J$60,H,H;D	H,H;A(G)(H),H;a3:D	K,K;A	H,(G)(K);a4:C	I,F
A F,r0+16(FP)
R(T)

TEXT ·Fn11155(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;J$4,H,O;D	O,O;A(L)(O),O;P$11,K;n	a1;J$24,O,Y;D	Y,Y;d(L)(Y),Y;N	Y,a0;C	g,F;Q	a3;a0:D	I,I;A(L)(I),H;J$16,O,I;D	I,I;A(L)(I),K;C$1836,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13322(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2;C	g,F
A F,r0+24(FP)
R(T)
a1:D	O,O;A(L)(O),H;Z	H,a4;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn11214(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)
a4:C$-2,F
A F,r0+24(FP)
R(T)

TEXT ·Fn11285(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$4,H,I;D	I,I;A(G)(I),I;Z	I,a2
C	F,m+0(FP)
Z	K,a0;D	I,K;A(G)(K),L;AQ$1,L;r	a0
A	H,l0+8(FP)
A	I,60a;C	K,64a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn14042(SB);A 24a,F
C	m+0(FP),F
C	32(F),G;C	64a,K;C$-1,I;A	I,(G)(K)
A	l0+8(FP),H
A	60a,I;a0:J$80,H,K;D	K,K;d(G)(K),K;AZ$0,K,a1;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a2;C	g,F
A F,r0+16(FP)
R(T)
a1:C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);C	g,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn11410(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;A	80(F),O;W$1040,O,Y;A	Y,80(F);W$4,O,f;D	f,f;A	G,(L)(f);Z	H,a0;A	O,64a;C	K,H;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn11411(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;A	64a,F;A	F,80(G)
R(T)
a0:A	Y,68a;C	Y,H;C	G,I;C	K,G;C$1024,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn37964(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn11412(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1;M Hp6(SB);Q	a2;a1:
R(T)
a2:Q	a2

TEXT ·Fn11495(SB),$64-8
E
C m+0(FP),F
C	32(F),G;A	80(F),I;W$16,I,K;A	K,80(F);C	·_consts+264(SB),L;W$4,I,O;A(G)(L),L;N	L,a0;P$4,I;n	a2;C$9844351,L;Q	a7;a0:J$12,L,Y;D	Y,Y;A(G)(Y),Y;D	Y,f;d(G)(f),f;P$1,f;r	a4;D	L,L;A(G)(L),L;J$24,L,j;D	j,j;d(G)(j),j;z$252,j,j;P$204,j;n	a1;C	·_consts+280(SB),j;A(G)(j),j;J$16,L,L;D	L,L;A(G)(L),L;J	L<<2,j,L;D	L,L;A(G)(L),Y;D	Y,L;d(G)(L),f;a1:W$1,f,L;z$255,L,L;P$1,L;Ah	a4;P$4,I;r	a3;a2:D	O,L;C$9844351,O;A	O,(G)(L);C$9844351,L;Q	a7;a3:C$9844351,L;Q	a7;a4:J$12,Y,L;D	L,L;A(G)(L),L;P$4,I;r	a5;D	O,O;P$0,L;C$9362338,Y;C$9844351,f;t	NE,Y,f,Y;A	Y,(G)(O);a5:N	L,a6;C$9844351,L;Q	a7;a6:J$4,L,L;D	L,L;A(G)(L),L;J$20,L,L;a7:W$4,I,O;D	O,O;C	·_consts+264(SB),Y;A(G)(O),O;A(G)(Y),Y;N	Y,a8;C	g,Y;Q	ad;a8:J$12,Y,f;D	f,f;A(G)(f),f;D	f,j;d(G)(j),j;P$1,j;r	aa;D	Y,Y;A(G)(Y),Y;J$24,Y,U;D	U,U;d(G)(U),U;z$252,U,U;P$204,U;n	a9;C	·_consts+280(SB),U;A(G)(U),U;J$16,Y,Y;D	Y,Y;A(G)(Y),Y;J	Y<<2,U,Y;D	Y,Y;A(G)(Y),f;D	f,Y;d(G)(Y),j;a9:P$1,j;n	ab;aa:J$8,f,Y;D	Y,Y;A(G)(Y),Y;J$20,Y,Y;Q	ad;ab:P$2,j;n	ac;J$8,f,Y;D	Y,Y;A(G)(Y),Y;J$20,Y,f;P$0,Y;C$8749315,Y;t	NE,f,Y,Y;Q	ad;ac:C	g,Y;ad:
C	F,m+0(FP)
A	I,52a;W$8,I,f;D	f,f;A	Y,(G)(f);W$12,I,I;D	I,I;A	O,(G)(I);D	K,I;A	L,(G)(I);C$9552875,H;C F,8a;X(H,K),16a;M ·Fn13879(SB)
C	m+0(FP),G
A	40(G),I;Z	I,ae
R(T)
ae:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn11509(SB),$64-8
E
C m+0(FP),F
C	32(F),G;A	80(F),I;W$16,I,K;A	K,80(F);C	·_consts+264(SB),L;W$4,I,O;A(G)(L),L;N	L,a0;P$4,I;n	a2;C$9844351,L;Q	a7;a0:J$12,L,Y;D	Y,Y;A(G)(Y),Y;D	Y,f;d(G)(f),f;P$1,f;r	a4;D	L,L;A(G)(L),L;J$24,L,j;D	j,j;d(G)(j),j;z$252,j,j;P$204,j;n	a1;C	·_consts+280(SB),j;A(G)(j),j;J$16,L,L;D	L,L;A(G)(L),L;J	L<<2,j,L;D	L,L;A(G)(L),Y;D	Y,L;d(G)(L),f;a1:W$1,f,L;z$255,L,L;P$1,L;Ah	a4;P$4,I;r	a3;a2:D	O,L;C$9844351,O;A	O,(G)(L);C$9844351,L;Q	a7;a3:C$9844351,L;Q	a7;a4:J$12,Y,L;D	L,L;A(G)(L),L;P$4,I;r	a5;D	O,O;P$0,L;C$9362338,Y;C$9844351,f;t	NE,Y,f,Y;A	Y,(G)(O);a5:N	L,a6;C$9844351,L;Q	a7;a6:J$4,L,L;D	L,L;A(G)(L),L;J$20,L,L;a7:W$4,I,O;D	O,O;C	·_consts+264(SB),Y;A(G)(O),O;A(G)(Y),Y;N	Y,a8;C	g,Y;Q	ad;a8:J$12,Y,f;D	f,f;A(G)(f),f;D	f,j;d(G)(j),j;P$1,j;r	aa;D	Y,Y;A(G)(Y),Y;J$24,Y,U;D	U,U;d(G)(U),U;z$252,U,U;P$204,U;n	a9;C	·_consts+280(SB),U;A(G)(U),U;J$16,Y,Y;D	Y,Y;A(G)(Y),Y;J	Y<<2,U,Y;D	Y,Y;A(G)(Y),f;D	f,Y;d(G)(Y),j;a9:P$1,j;n	ab;aa:J$8,f,Y;D	Y,Y;A(G)(Y),Y;J$20,Y,Y;Q	ad;ab:P$2,j;n	ac;J$8,f,Y;D	Y,Y;A(G)(Y),Y;J$20,Y,f;P$0,Y;C$8749315,Y;t	NE,f,Y,Y;Q	ad;ac:C	g,Y;ad:
C	F,m+0(FP)
A	I,52a;W$8,I,f;D	f,f;A	Y,(G)(f);W$12,I,I;D	I,I;A	O,(G)(I);D	K,I;A	L,(G)(I);C$8537137,H;C F,8a;X(H,K),16a;M ·Fn13879(SB)
C	m+0(FP),G
A	40(G),I;Z	I,ae
R(T)
ae:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn11514(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),O;A	80(F),Y;W$16,Y,f;A	f,80(F);C	·_consts+264(SB),f;A(O)(f),f;J$12,f,j;D	j,j;A(O)(j),j;D	j,U;d(O)(U),U;P$1,U;r	a0;D	f,f;A(O)(f),f;J$24,f,U;D	U,U;d(O)(U),U;z$252,U,U;P$204,U;n	a0;C	·_consts+280(SB),U;A(O)(U),U;J$16,f,f;D	f,f;A(O)(f),f;J	f<<2,U,f;D	f,f;A(O)(f),j;a0:
C	F,m+0(FP)
A	Y,84a;W$4,Y,Y;D	Y,Y;A	I,(O)(Y);C	I,L;C	G,I;C	K,G;C	j,K;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn11512(SB)
C	m+0(FP),O
A	40(O),Y;Z	Y,a1
R(T)
a1:A	84a,F;A	F,80(O)
R(T)

TEXT ·Fn11815(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;D	H,L;A(I)(L),L;J$120,L,L;D	L,L;A(I)(L),L;AL$0,L,a0;C	·_consts(SB),O;A(I)(O),O;J	L,O,O;D	O,O;A(I)(O),L;a0:
C	F,m+0(FP)
J$16,L,G;D	G,G;A(I)(G),G;J	G,K,H;A	H,52a;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a1
R(T)
a1:C	32(K),F
A	l2+16(FP),H
D	H,K;C(F)(K),K;J$8,H,H;D	H,H;A(F)(H),H;A	52a,G;J$8,G,I;D	I,I;A	H,(F)(I);D	G,H;C	K,(F)(H)
R(T)

TEXT ·Fn11817(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	I,64a;C$28088728,K;C$88,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);C	·_consts+384(SB),I;C	64a,L;A	g,(L)(I);C	·_consts+392(SB),I;C	g,(L)(I);C	·_consts+400(SB),I;C	g,(L)(I);C	·_consts+408(SB),I;C	g,(L)(I)
C	m+0(FP),F
C$28088760,H;C$8,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13253(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a0
R(T)
a0:
R(T)

TEXT ·Fn11890(SB),$16-12
E
C m+0(FP),F
C	32(F),H;C	·_consts+416(SB),K;A(H)(K),K;N	K,a0;C	g,H;Q	a2;a0:J$6,K,G;D	G,G;d(H)(G),G;AL$6,G,a1;C	g,H;Q	a2;a1:C	·_consts+424(SB),G;A(H)(G),G;Z	G,a3;J$16,G,K;D	K,K;d(H)(K),H;AU$2,H;AB	EQ,H;a2:C	H,F
A F,r0+8(FP)
R(T)
a3:J$8,K,K;D	K,K;A(H)(K),H;P$0,H;AB	NE,F
A F,r0+8(FP)
R(T)

TEXT ·Fn11937(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
AG l2+16(FP),F0
A l3+24(FP),G
C	32(F),I;A	80(F),L;W$32,L,O;A	O,80(F);W$24,L,Y;D	Y,Y;C$5,f;A	f,(I)(Y);D	O,Y;AG	F0,(I)(Y);W$20,L,Y;D	Y,Y;AY$8,G,f;AE$1,f,f;A	f,(I)(Y);C	·_consts+376(SB),Y;A(I)(Y),I;s	56(F),(Y,f);q	f,I;AA	a3;J	I<<4,Y,I;s(I),(I,u);C	Ty7(SB),Y;q	Y,I;n	a2
C	F,m+0(FP)
A	L,64a;A	O,68a;C(u),I;C$1,G;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a0;C	32(I),K;A	64a,G;W$16,G,G;D	G,G;A	F,(K)(G);C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn11933(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a1;a0:
R(T)
a1:A	64a,F;A	F,80(K)
R(T)
a2:C	I,F;C	Y,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);AD$0

TEXT ·Fn11941(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;C	·_consts+432(SB),L;A(I)(L),I;C	K,G;C	H,K;C	I,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F;N	F,aj
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn11942(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,ai;Z	F,a0;C	F,H;Q	ah;a0:
A	l1+12(FP),H
z$-2,H,K;P$4,K;r	a1;C	g,H;Q	ah;a1:C	32(G),K
A	l0+8(FP),G
D	G,I;d(K)(I),I;P$4,H;n	ab;W$78,I,H;P$6,H;AW	a2;P$78,I;r	a3;P$84,I;r	a6;Q	aa;a2:P$110,I;n	a5;a3:J$1,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$117,H;n	a4;J$2,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$108,H;n	a4;J$3,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$108,H;n	a4;C	·_consts+456(SB),H;A(K)(H),H;Q	ah;a4:P$84,I;r	a6;C	g,H;Q	ah;a5:P$116,I;n	aa;a6:J$1,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$114,H;r	a7;C	g,H;Q	ah;a7:J$2,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$117,H;r	a8;C	g,H;Q	ah;a8:J$3,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$101,H;r	a9;C	g,H;Q	ah;a9:C	·_consts+448(SB),G;A(K)(G),H;Q	ah;aa:C	g,H;Q	ah;ab:AE$32,I,H;P$102,H;r	ac;C	g,H;Q	ah;ac:J$1,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$97,H;r	ad;C	g,H;Q	ah;ad:J$2,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$108,H;r	ae;C	g,H;Q	ah;ae:J$3,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$115,H;r	af;C	g,H;Q	ah;af:J$4,G,H;D	H,H;d(K)(H),H;AE$32,H,H;P$101,H;r	ag;C	g,H;Q	ah;ag:C	·_consts+440(SB),H;A(K)(H),H;ah:C	H,F
A F,r0+16(FP)
R(T)
ai:C	g,F
A F,r0+16(FP)
R(T)
aj:
C	m+0(FP),H
C	32(H),H;D	F,K;A(H)(K),F
A F,r0+16(FP)
R(T)

TEXT ·Fn11946(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;W$16,L,G;A	G,80(F);J$19,K,O;D	O,O;d(I)(O),O;AZ$4,O,a1
C	F,m+0(FP)
J$4,K,O;D	O,O;A(I)(O),O;J$4,H,Y;D	Y,Y;A(I)(Y),Y;W$12,L,L;D	L,L;A	Y,(I)(L);D	G,L;A	O,(I)(L);C$1,H;C$9204321,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13872(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;M Hp6(SB);Q	a2;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:A	L,80(F);C	g,F
A F,r0+16(FP)
R(T)
a2:Q	a2

TEXT ·Fn12017(SB),$16-12
E
C m+0(FP),F
C	32(F),H;C	·_consts+264(SB),K;A(H)(K),K;N	K,a2;a0:C	g,F;a1:
A F,r0+8(FP)
R(T)
a2:J$12,K,G;D	G,G;A(H)(G),G;Z	G,a3;J$12,G,I;D	I,I;D	G,G;d(H)(G),G;A(H)(I),I;P$1,G;n	a5;N	I,a4;a3:J$32,K,K;D	K,K;A(H)(K),K;N	K,a2;Q	a0;a4:C	I,F;Q	a1;a5:C	I,F;Q	a1

TEXT ·Fn12022(SB),$80-8
E
C m+0(FP),F
C	32(F),I;A	80(F),L;W$16,L,G;A	G,80(F);C	·_consts+464(SB),O;k	g,(I)(O);C	·_consts+472(SB),O;C(I)(O),O;D	G,Y;C	O,(I)(Y);W$8,L,L;D	L,L;q$1,O;C$9844351,O;C$8635180,Y;t	EQ,O,Y,O;A	O,(I)(L);C$1,H;C$9074983,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13872(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;M Hp6(SB);Q	a1;a0:
R(T)
a1:Q	a1

TEXT ·Fn12030(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a0;C	32(F),K;Q	a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:J$24,H,G;D	G,G;d(K)(G),G;P$8,G;r	a3;J$12,H,G;D	G,G;A(K)(G),G;Z	G,a2;D	G,I;d(K)(I),I;P$1,I;n	a0;J$12,G,G;D	G,G;A(K)(G),G;N	G,a0;a2:J$32,H,H;D	H,H;A(K)(H),H;N	H,a1;Q	a0;a3:J$16,H,H;D	H,H;A(K)(H),F
A F,r0+16(FP)
R(T)

TEXT ·Fn12049(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;Z	G,a1;AZ$5,H,a0;C	g,H;Q	a5;a0:J$8,K,G;D	G,G;d(L)(G),G;P$4,G;r	a2;C	g,H;Q	a5;a1:J$8,K,G;D	G,G;d(L)(G),G;P$1,G;r	a4;a2:
C	F,m+0(FP)
C F,8a;X(H,K),16a;M ·gcasmFwdFn12050(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)
a4:AU$124,H;AB	NE,H;z	I,H,H;a5:C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn12081(SB),$80-8
E
C m+0(FP),F
C	32(F),I;A	80(F),L;A	L,68a;W$16,L,G;A	G,80(F);s	·_consts+480(SB),(L,O);A(I)(L),L;A(I)(O),O;W	O,L,Y;D	G,f;P	L,O;t	LO,Y,g,L;A	L,(I)(f);C	g,H;C$9333705,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a0
R(T)
a0:A	68a,F;A	F,80(I)
R(T)

TEXT ·Fn12090(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;W$16,L,G;A	G,80(F);C	·_consts+496(SB),O;A(I)(O),O;N	O,a0
C	F,m+0(FP)
A	L,68a;J$12,K,L;D	L,L;A(I)(L),L;J$80,L,L;D	L,L;A(I)(L),L;y$2,H,$30,O;z$1073741820,O,O;J	L,O,L;W$12,L,L;D	L,L;A(I)(L),L;D	G,O;A	L,(I)(O);C$2,H;C$9200701,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13870(SB)
C	m+0(FP),I
A	40(I),L;N	L,a1;C	I,F;A	68a,L;a0:A	L,80(F)
R(T)
a1:
R(T)

TEXT ·Fn12118(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;W$16,L,G;A	G,80(F);D	H,O;A	K,(I)(O);J$24,K,O;D	O,O;d(I)(O),O;J$25,K,Y;D	Y,Y;d(I)(Y),Y;J$26,K,f;D	f,f;d(I)(f),f;W$8,L,j;D	j,j;A	f,(I)(j);W$12,L,L;D	L,L;A	Y,(I)(L);D	G,L;A	O,(I)(L);C$1,H;C$9479435,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13872(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;M Hp6(SB);Q	a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:Q	a1

TEXT ·Fn12136(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;D	H,L;C	L,64a;A	K,(I)(L);J$4,K,O;D	O,O;A(I)(O),O;J	H,O,Y;J$8,Y,f;D	f,f;d(I)(f),f;N	f,a0
A	H,l0+8(FP)
A	K,l1+12(FP)
C	H,K;C	O,H;C F,8a;X(H,K),16a;M ·Fn12090(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),K
C$28089048,Y;a0:J$12,K,L;D	L,L;A(I)(L),L;J$8,K,O;D	O,O;A(I)(O),G;J	H,L,H;C	Y,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13664(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	64a,K;A(H)(K),H;J$28,H,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12181(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;D	H,L;C	L,64a;A	K,(I)(L);J$4,K,O;D	O,O;A(I)(O),O;J	H,O,Y;J$8,Y,f;D	f,f;d(I)(f),f;N	f,a0
A	H,l0+8(FP)
A	K,l1+12(FP)
C	H,K;C	O,H;C F,8a;X(H,K),16a;M ·Fn12090(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),K
C$28089048,Y;a0:J$12,K,L;D	L,L;A(I)(L),L;J$8,K,O;D	O,O;A(I)(O),G;J	H,L,H;C	Y,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13662(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	64a,K;A(H)(K),H;J$28,H,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12186(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$4,K,L;D	L,L;A(I)(L),L;J	H,L,G;J$8,G,L;D	L,L;A(I)(L),L;P$4,L;r	a1
C	F,m+0(FP)
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn12185(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Z	I,a0;C	g,F
A F,r0+16(FP)
R(T)
a0:
A F,r0+16(FP)
R(T)
a1:D	G,G;C(I)(G),G;J$12,K,L;D	L,L;A(I)(L),L;J	H,L,H;J$8,H,L;D	L,L;C$4,O;A	O,(I)(L);D	H,H;At	G,G;C	G,(I)(H);J$28,K,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12193(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;D	H,L;C	L,64a;A	K,(I)(L);J$4,K,O;D	O,O;A(I)(O),O;J	H,O,Y;J$8,Y,f;D	f,f;d(I)(f),f;N	f,a0
A	H,l0+8(FP)
A	K,l1+12(FP)
C	H,K;C	O,H;C F,8a;X(H,K),16a;M ·Fn12090(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),K
C$28089048,Y;a0:J$12,K,L;D	L,L;A(I)(L),L;J$8,K,O;D	O,O;A(I)(O),G;J	H,L,H;C	Y,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13667(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	64a,K;A(H)(K),H;J$28,H,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12422(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+504(SB),I;A(G)(I),L;W$1,L,O;A	O,(G)(I);J$4,K,I;D	I,I;A(G)(I),K;P$1,L;n	a0
A	H,l0+8(FP)
A	K,68a;C	·_consts+504(SB),K;C$65536,I;A	I,(G)(K);s	120(F),(K,G);C	712(K),K;C	F,H;C	G,F;M(K)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
A	68a,K;a0:C	·_consts+512(SB),I;d(G)(I),G;P$1,G;n	a1;C F,8a;X(H,K),16a;M ·gcasmFwdFn12112(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2;C	F,K;a1:C	K,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn1244(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,68a;W$16,I,L;A	L,80(F);D	H,O;A(G)(O),H;W$8,I,O;D	O,O;J$20,K,Y;A	Y,(G)(O);J$16,K,Y;D	Y,Y;A(G)(Y),Y;W$4,I,I;D	I,I;A	Y,(G)(I);C(G)(O),I;D	L,O;C	I,(G)(O);C	L,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn1291(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0;C	g,F
A F,r0+16(FP)
R(T)
a0:A	68a,H;A	H,80(G);AQ$1,F;Az	EQ,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12501(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$4,K,L;D	L,L;A(G)(L),L;J	L,H,L;J$9,L,O;D	O,O;d(G)(O),O;Z	O,a0;D	L,L;A(G)(L),O;D	O,O;A(G)(O),Y;W$1,Y,f;A	f,(G)(O);P$1,Y;n	a0
C	F,m+0(FP)
C	I,48a;A(G)(L),H;C F,8a;A H,16a;M ·gcasmFwdFn13802(SB)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),H;C	48a,G;A(H)(G),K;a0:J$28,K,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12502(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12503(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12504(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12505(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12507(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12508(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12509(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12510(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12511(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12512(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12514(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12515(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12516(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12517(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12518(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12519(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12520(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12521(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12522(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12523(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12525(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12526(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12527(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12528(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12529(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12530(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12531(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$12,K,I;D	I,I;J$16,K,K;D	K,K;C	K,64a;A(G)(K),K;y$2,K,$30,H;A(G)(I),K;A	K,60a;C F,8a;A H,16a;M ·gcasmFwdFn13257(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l0+8(FP),H
A	60a,I;J	I,H,I;J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,I;A	F,(G)(I);C	64a,I;d(G)(I),G;AL$1,G,a0;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13265(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C	F,K;a0:C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn12532(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn12541(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;C	I,48a;A	K,(G)(I);J$4,K,L;D	L,L;A(G)(L),L;D	L,L;J$16,K,O;D	O,O;d(G)(O),O;A(G)(L),K;C$10,L;AU	L,O;r	a0;C$28089216,G;Q	a2;a0:J$26,H,L;D	L,L;d(G)(L),L;AZ$4,L,a1
A	H,l0+8(FP)
A	K,44a;C F,8a;M ·gcasmFwdFn12041(SB);A 16a,F
C	m+0(FP),F
A	40(F),H;N	H,a3;C	32(F),G
A	l0+8(FP),H
A	44a,K;C	48a,I;a1:J$36,H,L;D	L,L;A(G)(L),G;a2:C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn13310(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;C	48a,K;A(H)(K),H;J$28,H,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12584(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;C	I,48a;A	K,(G)(I);J$4,K,L;D	L,L;J$8,K,O;D	O,O;A(G)(O),O;J	H,O,Y;J$8,Y,f;D	f,f;d(G)(f),f;A(G)(L),G;N	f,a0;A	G,44a;C	H,K;C	O,H;C F,8a;X(H,K),16a;M ·Fn12090(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	44a,G;C$28089048,Y;a0:C	G,H;C	Y,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn11496(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(G),H
A	l1+12(FP),K
J$12,K,K;D	K,K;A(H)(K),K
A	l0+8(FP),G
J	G,K,K;J$8,K,K;D	K,K;C$1,G;A	G,(H)(K);C	48a,K;A(H)(K),H;J$28,H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12909(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$4,K,I;D	I,I;A(G)(I),I;J	I,H,I;J$8,I,L;D	L,L;d(G)(L),O;P$10,O;n	a0;D	I,I;A(G)(I),H;D	H,O;A(G)(O),O;P$1,O;n	a0
C	F,m+0(FP)
A	K,l1+12(FP)
J$8,H,K;D	K,K;C(G)(K),K;J$16,H,O;D	O,O;A(G)(O),O;A	O,(G)(L);C	K,(G)(I);C F,8a;A H,16a;M ·gcasmFwdFn11458(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1
A	l1+12(FP),K
a0:J$28,K,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12939(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A	K,(G)(I);J$4,K,I;D	I,I;A(G)(I),I;J	I,H,I;D	I,L;C(G)(L),L;J$8,H,O;D	O,O;A(G)(O),O;J$8,I,I;D	I,I;A(G)(I),I;J$96,O,Y;D	Y,Y;A	I,(G)(Y);J$88,O,I;D	I,I;C	L,(G)(I);J$32,H,I;D	I,I;A(G)(I),I;C	·_consts+264(SB),L;A	I,(G)(L);C	O,H;C$1,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn13221(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a0;C	g,F
A F,r0+16(FP)
R(T)
a0:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn12960(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;D	H,L;C	L,64a;A	K,(I)(L);J$4,K,O;D	O,O;A(I)(O),O;J	H,O,Y;J$8,Y,f;D	f,f;d(I)(f),f;N	f,a0
A	H,l0+8(FP)
A	K,l1+12(FP)
C	H,K;C	O,H;C F,8a;X(H,K),16a;M ·Fn12090(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),K
C$28089048,Y;a0:J$12,K,L;D	L,L;A(I)(L),L;J$8,K,O;D	O,O;A(I)(O),G;J	H,L,H;C	Y,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13684(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	64a,K;A(H)(K),H;J$28,H,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn1305(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$40,K,I;D	I,I;A(G)(I),L;P$2,L;n	a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	I,48a;J$32,K,I;D	I,I;A(G)(I),H;C F,8a;X(H,K),16a;M ·gcasmFwdFn15509(SB)
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),G;C	48a,F;C$2,H;A	H,(G)(F)
A	l0+8(FP),H
a0:J$4,H,F;D	F,F;A(G)(F),F;Z	F,a1;J$8,F,H;D	H,H;A(G)(H),K;J$24,F,F;D	F,F;d(G)(F),F;P$2,F;C$2,F;C$3,I;t	EQ,F,I,F;P	K,F;t	LO,K,F,F;A	F,(G)(H);a1:
R(T)
a2:
R(T)

TEXT ·Fn13218(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$8,H,I;D	I,I;C	I,80a;A(G)(I),I;J$4,H,L;D	L,L;C	L,72a;A(G)(L),G;W	I,G,L;A	L,68a;y$3,L,$29,L;P	I,G;C$64,G;t	EQ,G,L,G;A	G,64a;AY$4,G,K;C	I,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn11463(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:C	32(G),H;C	80a,K;A	F,(H)(K);A	64a,K;J	K<<4,F,K;C	72a,G;A	K,(H)(G)
A	l0+8(FP),K
D	K,K;A	68a,G;J	G,F,F;A	F,(H)(K)
R(T)

TEXT ·Fn13226(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$136,H,G;D	G,G;A(K)(G),G;Q	a1;a0:C	I,G;a1:J$136,G,I;D	I,I;A(K)(I),I;N	I,a0;J$148,G,I;D	I,I;A(K)(I),L;Z	L,a2;J$148,L,L;D	L,L;A	g,(K)(L);A	g,(K)(I);a2:A	H,(K)(I);J$148,H,H;D	H,H;A	G,(K)(H);C	G,F
A F,r0+16(FP)
R(T)

TEXT ·Fn13233(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;J$28,H,G;D	G,G;A(K)(G),G;N	G,a1;J$16,H,G;D	G,G;A(K)(G),H;J$64,H,G;D	G,G;d(K)(G),G;N	G,a0;J$48,H,G;D	G,G;A(K)(G),G;Z	G,a0;J$136,H,G;D	G,G;A(K)(G),K;N	K,a0;A	H,52a;C F,8a;A H,16a;M ·gcasmFwdFn13228(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;A	52a,H;J$204,H,G;D	G,G;d(K)(G),I;AE$4,I,I;k	I,(K)(G);a0:C F,8a;A H,16a;M ·gcasmFwdFn13228(SB)
C	m+0(FP),K
A	40(K),K;N	K,a2
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn13352(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),L;A	L,64a;W$32,L,O;A	O,68a;A	O,80(F);W$4,L,K;W$8,L,L;C	G,H;C	L,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn11837(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a0;C	32(F),I;A	68a,G;D	G,L
A	l0+8(FP),O
A	O,(I)(L);A	64a,L;W$28,L,O;D	O,O
A	l1+12(FP),Y
A	Y,(I)(O);W$8,L,O;D	O,O;A(I)(O),O;W$24,L,L;D	L,L;A	O,(I)(L);C$64,H;C$8916801,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13872(SB)
C	m+0(FP),I
A	40(I),I;N	I,a0;M Hp6(SB);Q	a1;a0:
R(T)
a1:Q	a1

TEXT ·Fn13376(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
k(F),AC;P	H,L;n	a0;Z	G,a0
C	F,m+0(FP)
A	I,l3+20(FP)
A	L,l4+24(FP)
C	32(F),O;Q	a2;a0:C	L,F
A F,r0+32(FP)
R(T)
a1:W$1,G,G;J$4,K,K;a2:D	K,Y;A(O)(Y),f;Z	f,a5;A	K,92a;C	Y,112a;A	G,80a;J$8,I,j;D	j,j;C(O)(j),U;Ay	U,a3;A	f,76a;C	j,104a;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),O;C	104a,K;C(O)(K),U;A	92a,K;A	80a,G
A	l3+20(FP),I
A	l4+24(FP),L
C	112a,Y;A	76a,f;a3:J$120,f,j;D	j,j;A(O)(j),j;J$116,f,f;D	f,f;A(O)(f),f;AE	U,f,f;J	f<<2,j,f;D	f,f;A(O)(f),f;AQ$1,f;n	a4;C	g,f;Q	aa;a4:J	j,f,f;J$24,f,S;D	S,S;A(O)(S),S;P	S,I;r	aa;A	j,84a;C	U,96a;Q	a6;a5:P$1,G;n	a1;Q	a0;a6:J$16,f,V;D	V,V;C(O)(V),V;q	V,U;n	a7;Z	S,a7;J$16,S,V;D	V,V;A(O)(V),V;J$16,I,c;D	c,c;A(O)(c),c;P	V,c;n	a7;A	f,88a;J$20,S,H;J$20,I,K;C	V,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn37983(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;Z	F,a9;C	I,F;A	92a,K;A	80a,G
A	l3+20(FP),I
C	112a,Y;A	88a,f;A	84a,j;C	96a,U;C	L,O
A	l4+24(FP),L
a7:J$12,f,f;D	f,f;A(O)(f),f;AQ$1,f;r	a8;J	j,f,f;J$24,f,S;D	S,S;A(O)(S),S;P	S,I;n	a6;Q	aa;a8:C	g,f;Q	aa;a9:C	I,F;A	92a,K;A	80a,G
A	l3+20(FP),I
C	112a,Y;C	L,O;A	88a,f
A	l4+24(FP),L
aa:Z	f,a5;A(O)(Y),L;Q	a0

TEXT ·Fn13408(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;W$16,L,O;A	O,80(F);W$4,L,O;D	O,O;A	H,(I)(O);P$2,K;n	a0;C$28089736,H;Q	a1;a0:C$28093484,H;a1:
C	F,m+0(FP)
A	L,68a;D	H,O;A(I)(O),H;C	·_consts+520(SB),O;A	H,(I)(O);W$4,L,G;C$9845,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13319(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a2
R(T)
a2:A	68a,F;A	F,80(I)
R(T)

TEXT ·Fn13415(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;C	·_consts+528(SB),L;A(I)(L),I;C	K,G;C	H,K;C	I,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F;Z	F,a2
C	m+0(FP),H
C	32(H),H;D	F,K;A(H)(K),K
A	l2+16(FP),F
Z	F,a0;J$38,K,G;D	G,G;d(H)(G),G;Z	G,a0;C$24,F;Q	a1;a0:C$20,F;a1:J	K,F,K;D	K,K;A(H)(K),K;C	·_consts+272(SB),G;A(H)(G),H;P$0,K;t	NE,K,H,F
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn135(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$24,H,G;D	G,G;C	G,64a;A(K)(G),G;J$16,H,I;D	I,I;A(K)(I),K;At	K,K;y$30,K,$1,K;W	K,G,K;AY$4,K,K;J$72,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,60a;C	32(K),G;J$16,F,I;D	I,I;C	g,(G)(I);J$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C	g,(G)(I);J$24,F,H;A	H,56a;C	K,F
A	l0+8(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,K;J$48,K,G;D	G,G;A	g,(H)(G);C	64a,G;A(H)(G),G;Z	G,a4
A	l0+8(FP),I
J$19,I,L;D	L,L;d(H)(L),L;AL$1,L,a0;J$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:J$32,I,L;Q	a2;a1:C	·_consts(SB),O;A(H)(O),O;J	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;d(H)(I),I;J$56,K,K;J	G<<4,L,O;P$1,I;n	ab;z$3,G,I;N	I,a9;Q	a5;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:A	56a,F
A F,r0+16(FP)
R(T)
a5:W$1,G,G;z$268435455,G,G;P$3,G;AA	a7;Q	a4;a6:J$64,K,K;C	G,L;a7:J$8,L,G;D	G,G;C(H)(G),G;J$8,K,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	K,I;C	G,(H)(I);J$24,L,G;D	G,G;C(H)(G),G;J$24,K,I;D	I,I;C	G,(H)(I);J$16,L,G;D	G,G;C(H)(G),G;J$16,K,I;D	I,I;C	G,(H)(I);J$40,L,G;D	G,G;C(H)(G),G;J$40,K,I;D	I,I;C	G,(H)(I);J$32,L,G;D	G,G;C(H)(G),G;J$32,K,I;D	I,I;C	G,(H)(I);J$48,L,G;D	G,G;C(H)(G),G;J$48,K,I;D	I,I;C	G,(H)(I);J$56,L,G;D	G,G;C(H)(G),G;J$56,K,I;D	I,I;C	G,(H)(I);J$64,L,G;P	G,O;n	a6;Q	a4;a8:W$1,I,I;a9:J$8,L,Y;D	Y,Y;C(H)(Y),Y;J$8,K,f;D	f,f;C	Y,(H)(f);D	L,Y;C(H)(Y),Y;D	K,f;C	Y,(H)(f);J$16,K,K;J$16,L,L;P$1,I;n	a8;Q	a5;aa:J$16,K,K;C	G,L;ab:J$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;J$8,L,Y;D	Y,Y;A(H)(Y),Y;J$8,K,f;D	f,f;A	Y,(H)(f);J$4,K,f;D	f,f;A	G,(H)(f);D	K,G;A	I,(H)(G);AU$65280,Y;r	ac;D	I,G;A(H)(G),I;J$1,I,I;A	I,(H)(G);ac:J$12,L,G;D	G,G;A(H)(G),G;J$12,K,I;D	I,I;A	G,(H)(I);J$16,L,G;P	G,O;n	aa;Q	a4

TEXT ·Fn13548(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;A	80(F),L;A	L,68a;W$16,L,O;A	O,80(F);J$4,H,Y;D	Y,Y;A(I)(Y),Y;z$4,Y,f;z$1,Y,Y;J$4,K,j;D	j,j;A(I)(j),j;W$8,L,U;D	U,U;A	G,(I)(U);W$12,L,L;D	L,L;A	j,(I)(L);D	O,L;P$0,f;C$8891405,f;C$9037322,j;t	NE,f,j,f;P$0,Y;C$9114399,Y;t	NE,Y,f,Y;A	Y,(I)(L);C	g,H;C$9199660,K;C	O,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a0
R(T)
a0:A	68a,F;A	F,80(I)
R(T)

TEXT ·Fn13556(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),j;A	80(F),U;A	U,100a;W$16,U,O;A	O,80(F);D	O,S;A	K,(j)(S);J$4,K,S;D	S,S;A(j)(S),S;z$64,S,S;W$8,U,U;D	U,U;J$16,H,V;D	V,V;P$0,S;C$6,S;C$262,c;t	NE,S,c,S;A	S,(j)(U);A(j)(V),U;J$240,U,S;D	S,S;A(j)(S),j;C	H,K;C	G,I;C$1,L;C	g,Y;C	g,f;C	j,H;C	U,G;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn12023(SB)
C	m+0(FP),j
A	40(j),U;Z	U,a0
R(T)
a0:A	100a,F;A	F,80(j)
R(T)

TEXT ·Fn13571(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;Z	H,a0;C	H,F;Q	a3;a0:N	K,a1;C	g,F
A F,r0+16(FP)
R(T)
a1:P	K,H;r	a2;J$8,K,K;D	K,K;A(G)(K),K;N	K,a1;a2:AB	EQ,F
A F,r0+16(FP)
R(T)
a3:P	H,K;r	a4;J$8,H,H;D	H,H;A(G)(H),H;N	H,a3;C	F,H;Q	a0;a4:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn13592(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;A(I)(G),H;J$20,H,G;D	G,G;A(I)(G),G;J$100,G,G;D	G,G;A(I)(G),G;Z	G,a1;s	56(F),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a4;C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a3;Q	a2;a1:C F,8a;X(H,K),16a;M ·gcasmFwdFn13591(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	80(G),H;J$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(T)
a4:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn13613(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;W	O,L,O;P$65536,O;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),O;W$32,L,L;A	L,80(F);C	·_consts+536(SB),L;A(O)(L),L;Z	L,a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
Q	a3;a1:A	80(F),H;J$32,H,H;A	H,80(F)
R(T)
a2:
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	L,Y;C	O,L;C	Y,O;a3:J$8,L,Y;D	Y,Y;A(O)(Y),O;s	56(F),(Y,f);q	f,O;AA	a6;J	O<<4,Y,O;s(O),(O,u);C	Ty8(SB),Y;q	Y,O;n	a5;A	L,36a;C(u),L;M(L)
C	m+0(FP),F
A	40(F),L;N	L,a4;C	32(F),L;A	36a,O;D	O,O;A(L)(O),O;N	O,a2;Q	a1;a4:
R(T)
a5:C	O,F;C	Y,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn13659(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;A	80(F),L;W$16,L,O;A	O,80(F);C	·_consts+496(SB),Y;A(I)(Y),Y;N	Y,ax;J$8,K,Y;D	Y,Y;d(I)(Y),Y;P$10,Y;n	a0;D	K,f;A(I)(f),f;J$16,f,j;D	j,j;d(I)(j),Y;J$8,f,K;a0:z$255,Y,Y;W$2,Y,Y;A	Y,Y;q$17,Y;Ag	ae;C$·Fn13659_jt120(SB),f;D Y,AC;C(f)(AC<<3),AC;Q(AC);AK$0xD291C55B;AK$0xF2B8CD9B;AK$0xF2D8269B;Q ac;AK$0xD299F8BB;AK$0xF2B70C3B;AK$0xF2C7069B;Q a1;AK$0xD29D969B;AK$0xF2B70C9B;AK$0xF2D8069B;Q a2;AK$0xD28715DB;AK$0xF2B70D5B;AK$0xF2C8869B;Q a3;AK$0xD28AB3BB;AK$0xF2B70DBB;AK$0xF2D9869B;Q a4;AK$0xD29A679B;AK$0xF2B7083B;AK$0xF2D6869B;Q a5;AK$0xD280D27B;AK$0xF2B8CBDB;AK$0xF2D6A69B;Q a6;AK$0xD291FD3B;AK$0xF2B8CDFB;AK$0xF2C7269B;Q ab;AK$0xD28DB7BB;AK$0xF2B8CC7B;AK$0xF2C9269B;Q a7;AK$0xD286235B;AK$0xF2B8CC3B;AK$0xF2C8A69B;Q a8;AK$0xD28C747B;AK$0xF2B8CD3B;AK$0xF2C6269B;Q a9;AK$0xD28A899B;AK$0xF2B8CCDB;AK$0xF2D6269B;Q aa;AK$0xD28EFEDB;AK$0xF2B82E1B;AK$0xF2D1C69B;Q ad;a1:C$8482294,K;Q	af;a2:C$8524692,K;Q	af;a3:C$8850815,K;Q	af;a4:C$8423666,K;Q	af;a5:D	K,Y;A(I)(Y),Y;J$16,Y,Y;D	Y,Y;A(I)(Y),Y;J$4,Y,Y;D	Y,Y;A(I)(Y),Y;J$20,Y,Y;C	Y,K;Q	af;a6:C$8987399,K;Q	af;a7:C$8952984,K;Q	af;a8:C$8952703,K;Q	af;a9:C$9017202,K;Q	af;aa:C$9023364,K;Q	af;ab:M Hp6(SB);Q	az;ac:C$8787396,K;Q	af;ad:C$8524527,K;Q	af;ae:C$8793884,K;af:J$8,G,Y;D	Y,Y;d(I)(Y),Y;P$10,Y;n	ag;D	G,f;A(I)(f),f;J$16,f,j;D	j,j;d(I)(j),Y;J$8,f,G;ag:z$255,Y,Y;W$2,Y,Y;A	Y,Y;q$17,Y;Ag	au;C$·Fn13659_jt392(SB),f;D Y,AC;C(f)(AC<<3),AC;Q(AC);AK$0xD295173B;AK$0xF2BDBA5B;AK$0xF2D75DFB;Q as;AK$0xD29ABE1B;AK$0xF2BD3F3B;AK$0xF2D1FDFB;Q ah;AK$0xD282D35B;AK$0xF2BD401B;AK$0xF2D47DFB;Q ai;AK$0xD29FA53B;AK$0xF2BD405B;AK$0xF2C17DFB;Q aj;AK$0xD286601B;AK$0xF2BD40BB;AK$0xF2C17DFB;Q ak;AK$0xD289247B;AK$0xF2BD411B;AK$0xF2D1FDFB;Q al;AK$0xD283B1FB;AK$0xF2BD3CDB;AK$0xF2C1FDFB;Q am;AK$0xD2998E9B;AK$0xF2BDBABB;AK$0xF2C8DDFB;Q ar;AK$0xD291417B;AK$0xF2BDB99B;AK$0xF2D75DFB;Q an;AK$0xD28B283B;AK$0xF2BDB8FB;AK$0xF2C8DDFB;Q ao;AK$0xD28863DB;AK$0xF2BDB89B;AK$0xF2D85DFB;Q ap;AK$0xD280497B;AK$0xF2BDBB1B;AK$0xF2C8DDFB;Q aq;AK$0xD29252DB;AK$0xF2BDB9FB;AK$0xF2C6DDFB;Q at;ah:C$8482294,G;Q	av;ai:C$8524692,G;Q	av;aj:C$8850815,G;Q	av;ak:C$8423666,G;Q	av;al:D	G,G;A(I)(G),G;J$16,G,G;D	G,G;A(I)(G),G;J$4,G,G;D	G,G;A(I)(G),G;J$20,G,G;Q	av;am:C$8987399,G;Q	av;an:C$8952984,G;Q	av;ao:C$8952703,G;Q	av;ap:C$9017202,G;Q	av;aq:C$9023364,G;Q	av;ar:M Hp6(SB);Q	ay;as:C$8787396,G;Q	av;at:C$8524527,G;Q	av;au:C$8793884,G;av:
C	F,m+0(FP)
A	L,52a;W$8,L,Y;D	Y,Y;A	G,(I)(Y);W$12,L,G;D	G,G;A	H,(I)(G);D	O,G;A	K,(I)(G);C$8612428,H;C	O,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn13878(SB)
C	m+0(FP),G
A	40(G),I;N	I,aw;C	G,F;A	52a,L;Q	ax;aw:
R(T)
ax:A	L,80(F)
R(T)
ay:Q	ay;az:Q	az

TEXT ·Fn13683(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$8,H,I;D	I,I;d(G)(I),I;P$5,I;n	a0;D	H,I;AG(G)(I),F0;Q	a1;a0:
A	K,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn13654(SB);AG 24a,F0
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),G
A	l1+12(FP),K
a1:J$8,K,I;D	I,I;d(G)(I),I;P$5,I;n	a2;D	K,H;AG(G)(H),F1;Q	a5;a2:AG	F0,64a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn13654(SB);AG 24a,F0
C	m+0(FP),K
A	40(K),K;Z	K,a4;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:AG	F0,F1;AG	64a,F0;a5:Am	F1,F0;C$-1,H;C$1,K;t	MI,H,K,H;t	NE,H,g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn13707(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;Z	G,a0;C	H,F;C	K,L;Q	a2;a0:J	H,G,K;D	K,K;k	g,(I)(K);C	H,F
A F,r0+24(FP)
R(T)
a1:J$1,H,H;a2:D	K,O;d(I)(O),O;C	·_consts+48(SB),Y;J	Y,O,O;D	O,O;d(I)(O),O;D	H,Y;k	O,(I)(Y);J$1,K,K;J	L,G,O;P	O,K;Af	a1;C	F,H;Q	a0

TEXT ·Fn13736(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;A H,16a;M ·gcasmFwdFn13734(SB)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),F
A	l0+8(FP),H
J$120,H,K;D	K,K;A(F)(K),K;J$124,H,G;D	G,G;A(F)(G),G;J$128,H,H;D	H,H;A(F)(H),H
A	l1+12(FP),I
J$8,I,L;D	L,L;A	H,(F)(L);J$4,I,L;D	L,L;A	G,(F)(L);D	I,G;A	K,(F)(G);AU$65280,H;r	a0;D	K,H;A(F)(H),K;J$1,K,K;A	K,(F)(H);a0:
R(T)
a1:
R(T)

TEXT ·Fn13762(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$32,H,G;D	G,G;C	g,(F)(G);J$24,H,G;D	G,G;C	g,(F)(G);J$16,H,G;D	G,G;C	g,(F)(G);J$8,H,G;D	G,G;C	g,(F)(G);D	H,G;C	g,(F)(G);J$4,K,G;D	G,G;d(F)(G),G;AZ$6,G,a0;D	K,G;A(F)(G),I;J$1,I,I;A	I,(F)(G);a0:J$20,H,H;D	H,H;A	K,(F)(H)
R(T)

TEXT ·Fn13784(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;s	·_consts+544(SB),(K,G);A(F)(K),K;P$0,H;C$9945,H;t	NE,K,H,H;A	H,(F)(G);C	·_consts+560(SB),H;A(F)(H),H;C$9944,K;t	NE,H,K,H;C	·_consts+376(SB),K;A	H,(F)(K);s	·_consts+568(SB),(H,K);A(F)(H),H;C$9946,G;t	NE,H,G,H;A	H,(F)(K)
R(T)

TEXT ·Fn13853(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;A	80(F),L;A	L,76a;W$16,L,O;A	O,80(F);W$8,L,O;D	O,O;C	O,80a;C	g,(I)(O);W$8,L,I;C	H,K;C	g,G;C	I,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13854(SB)
C	m+0(FP),I
A	40(I),L;N	L,a2;C	32(I),H;C	80a,K;A(H)(K),G;Z	G,a0;J$16,G,L;D	L,L;A(H)(L),L;J	L,G,G;J$20,G,G;D	G,G;k	g,(H)(G);A(H)(K),H;Q	a1;a0:C	g,H;a1:A	76a,K;A	K,80(I);C	H,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn13879(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;A	L,72a;W$16,L,O;A	O,80(F);W$4,L,O;D	O,O;A	K,(I)(O);W$8,L,O;D	O,O;C	O,80a;A	g,(I)(O);W$8,L,I;C	K,G;C	H,K;C	I,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13849(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I;C	·_consts+584(SB),L;A(I)(L),H;C	80a,L;A(I)(L),K;A	K,76a;C	g,G;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a1;a0:
R(T)
a1:A	72a,F;A	F,80(K)
R(T)

TEXT ·Fn14085(SB),$48-12
E
C m+0(FP),F
C	32(F),I;C	·_consts+592(SB),L;d(I)(L),L;N	L,a0
C	F,m+0(FP)
s	120(F),(I,L);C	704(I),I;C	F,H;C$28120000,K;C$64,G;C	L,F;M(I)
C	m+0(FP),I
C	32(I),I;C	·_consts+592(SB),L;C$1,O;k	O,(I)(L);C	·_consts+600(SB),L;P$0,F;t	GT,F,g,O;P$64,O;C$64,Y;t	GE,Y,O,O;A	O,(I)(L);a0:C	·_consts+608(SB),H;A(I)(H),F
A F,r0+8(FP)
R(T)

TEXT ·Fn14086(SB),$48-12
E
C m+0(FP),F
C	32(F),I;C	·_consts+592(SB),L;d(I)(L),L;N	L,a0
C	F,m+0(FP)
s	120(F),(I,L);C	704(I),I;C	F,H;C$28120000,K;C$64,G;C	L,F;M(I)
C	m+0(FP),I
C	32(I),I;C	·_consts+592(SB),L;C$1,O;k	O,(I)(L);C	·_consts+600(SB),L;P$0,F;t	GT,F,g,O;P$64,O;C$64,Y;t	GE,Y,O,O;A	O,(I)(L);a0:C	·_consts+616(SB),H;A(I)(H),F
A F,r0+8(FP)
R(T)

TEXT ·Fn14122(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;C	I,80a;A	80(F),I;A	I,72a;W$272,I,L;A	L,76a;A	L,80(F);W$132,I,H;C	g,K;C$128,G;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	72a,I;W$4,I,L;D	L,L;C$268435456,O;C	80a,Y;A	O,(Y)(L);W$136,I,L;D	L,L
A	l1+12(FP),O
A	O,(Y)(L);W$136,I,K
C	m+0(FP),F
A	l0+8(FP),H
A	76a,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn14121(SB);A 32a,F;A	72a,I
C	m+0(FP),L
A	I,80(L)
R(T)

TEXT ·Fn14152(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),G;A	G,76a;W$32,G,K;A	K,80a;A	K,80(F);W$16,G,H;A	H,84a;C F,8a;X(H,K),16a;M ·Fn14153(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;A	84a,H;A	80a,K
A	l1+12(FP),G
A	l2+16(FP),I
C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn14154(SB)
C	m+0(FP),F
A	40(F),L;N	L,a2
A	l0+8(FP),H
Z	H,a0;C	32(F),K;J$8,H,G;D	G,G;C(K)(G),I;A	76a,L;W$8,L,O;D	O,O;C(K)(O),Y;C	Y,(K)(G);D	H,G;C(K)(G),Y;A	84a,H;D	H,f;C(K)(f),j;C	j,(K)(G);C	Y,(K)(f);C	I,(K)(O);Q	a1;a0:A	84a,H;a1:C F,8a;A H,16a;M ·gcasmFwdFn31597(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;A	80a,H;C F,8a;A H,16a;M ·gcasmFwdFn31597(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:A	76a,F;A	F,80(K)
R(T)

TEXT ·Fn14153(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C$8,K;C F,8a;X(H,K),16a;M ·Fn31610(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;Z	F,a0;AQ$2,F;n	a1;C	G,F;C$9722699,H;C F,8a;A H,16a;M ·gcasmFwdFn14149(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3;M Hp6(SB);Q	a7;a0:C	G,F
A	l1+12(FP),H
C$8,K;C F,8a;X(H,K),16a;M ·Fn31610(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;Z	F,a4;AQ$2,F;r	a2;a1:C	G,F;C F,8a;M ·gcasmFwdFn14151(SB)
C	m+0(FP),H
A	40(H),H;N	H,a3;M Hp6(SB);Q	a6;a2:C	G,F;C$9722699,H;C F,8a;A H,16a;M ·gcasmFwdFn14149(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3;M Hp6(SB);Q	a5;a3:
R(T)
a4:
R(T)
a5:Q	a5;a6:Q	a6;a7:Q	a7

TEXT ·Fn14168(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A(G)(I),I;N	I,a0;C	g,H;Q	a2;a0:W$1,I,L;AY$5,I,O;J$12,H,H;D	H,H;A(G)(H),H;J	L<<2,H,H;D	H,H;W	I<<2,O,I;A(G)(H),H;Z	H,a1;J$32,I,G;CLZW	H,H;J$32,H,H;W	H,G,H;J$4,H,H;Q	a2;a1:W$28,I,H;a2:Z	H,a8;W$1,K,G;AU	G,K;n	a4;RBITW	K,K;CLZW	K,K;J	K,H,H;N	K,a3;C	K,80a;A	H,68a;M ·gcasmH84(SB);A	68a,H;C	80a,K;a3:Z	K,a9;W$1,H,H;UDIVW	K,H,F
A F,r0+16(FP)
R(T)
a4:An	K,F0;An	H,F1;AG	F1,72a;C F,8a;AG F0,16a;M ·gcasmFwdFn37884(SB);AG 24a,F0;AG	72a,F1;FDIVD	F0,F1,F1;AG	·gcf64_3eb0c6f7a0b5ed8d(SB),F2;Av	F2,F1,F1;Am$(0.0),F1;Aa	a6;AG	·gcf64_41f0000000000000(SB),F0;Am	F1,F0;Ag	a5;C$-1,H;Q	a7;a5:FCVTZSD	F1,H;Q	a7;a6:C	g,H;a7:J$1,H,F
A F,r0+16(FP)
R(T)
a8:C$1,F
A F,r0+16(FP)
R(T)
a9:M	Tdiv(SB);AD$0

TEXT ·Fn14292(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+624(SB),G;A(K)(G),G;Z	G,a0;C	·_consts+632(SB),I;A(K)(I),I;Q	a3;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:W$1,G,G;J$176,I,I;a3:J$68,I,L;D	L,L;A(K)(L),L;P	L,H;r	a4;P$1,G;n	a2;C	g,F;Q	a1;a4:C	I,F;Q	a1

TEXT ·Fn14298(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;A	80(F),O;A	O,68a;W$16,O,G;A	G,80(F);D	G,O;J$20,I,I;A	I,(L)(O);C	·_consts+640(SB),I;A(L)(I),H;C$8635152,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn14294(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2
A	l0+8(FP),K
C$81,G;AU	G,K;r	a0;C	32(F),K;C	·_consts+648(SB),G;d(K)(G),K;N	K,a1;a0:A	68a,H;A	H,80(F)
R(T)
a1:C$1,H;C F,8a;A H,16a;M ·gcasmFwdFn37793(SB)
C	m+0(FP),K
A	40(K),K;N	K,a2;M Hp6(SB);Q	a3;a2:
R(T)
a3:Q	a3

TEXT ·Fn14343(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;J$28,H,G;D	G,G;A(K)(G),G;N	G,a2;J$16,H,G;D	G,G;A(K)(G),G;W$40,G,I;D	I,I;d(K)(I),I;W$48,G,H;N	I,a0;A	G,52a;A	H,48a;C F,8a;A H,16a;M ·gcasmFwdFn14341(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K;A	48a,H;A	52a,G;a0:C	·_consts+496(SB),I;A(K)(I),I;N	I,a1;W$39,G,G;D	G,G;C$1,I;k	I,(K)(G);C F,8a;A H,16a;M ·gcasmFwdFn14341(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3;a1:
R(T)
a2:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a4;a3:
R(T)
a4:
R(T)

TEXT ·Fn14441(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;D	K,G;d(F)(G),G;D	H,I;k	G,(F)(I);Z	G,a0;C	g,G;Q	a2;a0:
R(T)
a1:J$1,G,G;a2:J	K,G,I;J$1,I,I;D	I,I;d(F)(I),I;J	H,G,L;J$1,L,L;D	L,L;k	I,(F)(L);N	I,a1
R(T)

TEXT ·Fn14495(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+656(SB),I;J	H,I,I;D	I,I;A(G)(I),I;Z	I,a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn14482(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G
A	l0+8(FP),I
J$420,I,L;D	L,L;A(G)(L),L;P$2,L;n	a0;C	I,H
A	l1+12(FP),K
Q	a3;a0:C	·_consts+672(SB),L;J	I,L,I;D	I,I;A(G)(I),K;C$10,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn14471(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:
R(T)
a2:C	32(G),G;C	·_consts+680(SB),F
A	l0+8(FP),H
J	H,F,F;D	F,F;A(G)(F),K;J$1,K,K;A	K,(G)(F)
A	l1+12(FP),K
a3:C	·_consts+664(SB),F;J	H,F,F;D	F,F;A(G)(F),H;P	H,K;r	a4;A	K,(G)(F);a4:
R(T)

TEXT ·Fn14496(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+656(SB),I;J	H,I,I;D	I,I;A(G)(I),I;Z	I,a0;C F,8a;A H,16a;M ·gcasmFwdFn14482(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),G
A	l0+8(FP),H
A	l1+12(FP),K
a0:J$420,H,I;D	I,I;A(G)(I),I;P$2,I;r	a1;C	·_consts+672(SB),I;J	H,I,I;D	I,I;A(G)(I),K;C$10,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn14471(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),G;C	·_consts+680(SB),F
A	l0+8(FP),H
J	H,F,F;D	F,F;A(G)(F),K;J$1,K,K;A	K,(G)(F)
A	l1+12(FP),K
a1:C	·_consts+664(SB),F;J	H,F,F;D	F,F;A(G)(F),H;P	H,K;r	a2;A	K,(G)(F);a2:
R(T)
a3:
R(T)

TEXT ·Fn14590(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$20,K,L;D	L,L;A(I)(L),L;Z	L,a0;C	L,G;Q	af;a0:C	g,G;a1:Z	L,a2;C	L,O;Q	ac;a2:C	g,O;a3:N	L,a9;a4:C	g,I;a5:
C	F,m+0(FP)
N	G,a6
A	H,l0+8(FP)
A	K,l1+12(FP)
A	I,64a;A	O,68a;C$8867711,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn14615(SB)
C	m+0(FP),F
A	40(F),I;N	I,a8
A	l0+8(FP),H
A	l1+12(FP),K
A	64a,I;A	68a,O;a6:AE	I,O,I;N	I,a7;C$8798766,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn14615(SB)
C	m+0(FP),I
A	40(I),I;N	I,a8;a7:
R(T)
a8:
R(T)
a9:J$4,L,Y;D	Y,Y;A(I)(Y),Y;Z	Y,aa;D	Y,Y;A(I)(Y),Y;P$68,Y;r	ab;aa:D	L,L;A(I)(L),L;N	L,a9;Q	a4;ab:C	L,I;Q	a5;ac:J$4,L,Y;D	Y,Y;A(I)(Y),Y;Z	Y,ad;D	Y,Y;A(I)(Y),Y;P$124,Y;r	ae;ad:D	L,L;A(I)(L),L;N	L,ac;C	O,L;Q	a2;ae:C	L,Y;C	O,L;C	Y,O;Q	a3;af:J$4,L,O;D	O,O;A(I)(O),O;Z	O,ag;D	O,O;A(I)(O),O;P$60,O;r	ah;ag:D	L,L;A(I)(L),L;N	L,af;C	G,L;Q	a0;ah:C	L,O;C	G,L;C	O,G;Q	a1

TEXT ·Fn14667(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,I;A(G)(I),I;Z	I,a0
C	F,m+0(FP)
A	H,l0+8(FP)
J$4,K,K;Q	a2;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:J$4,K,K;a2:J$24,H,L;D	L,L;A(G)(L),L;Z	L,a6;A	L,96a;A	K,92a;A	I,100a;D	L,K;k(G)(K),H;A	H,88a;C F,8a;A H,16a;M ·gcasmFwdFn14713(SB);A 24a,F;A	F,72a
C	m+0(FP),F
C	32(F),K;A	100a,G;D	G,G;k(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn14713(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;A	72a,I;P	I,F;n	a3;A	88a,F;A	100a,H;A	96a,I;Q	a9;a3:A	96a,F;A	100a,H;a4:D	F,I;k(G)(I),I;D	H,L;k(G)(L),L;P	I,L;C$1,F;C$-1,I;t	LT,F,I,I;a5:Z	I,a7;C	K,F
A	l0+8(FP),H
A	92a,K;a6:D	K,I;A(G)(I),I;N	I,a1;Q	a0;a7:
A F,r0+16(FP)
R(T)
a8:A	76a,F;A	80a,H;A	84a,I;a9:AU$255,F;r	aa;A	H,80a;J$1,I,I;A	I,84a;D	I,I;k(G)(I),H;A	H,76a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn14713(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C	32(F),K;A	80a,G;J$1,G,G;A	G,80a;D	G,G;k(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn14713(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;A	68a,I;P	I,F;r	a8;A	84a,F;A	80a,H;Q	a4;aa:C$1,F;C	g,I;Q	a5

TEXT ·Fn148(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$8,H,L;D	L,L;d(I)(L),L;P$8,L;n	a0;J$8,K,L;D	L,L;d(I)(L),L;P$8,L;n	a0;D	H,L;A(I)(L),L;J$20,L,L;D	L,L;A(I)(L),L;J$96,L,L;D	L,L;A(I)(L),L;D	K,O;A(I)(O),O;J$20,O,O;D	O,O;A(I)(O),O;J$96,O,O;D	O,O;A(I)(O),I;P	L,I;r	a1;a0:C F,8a;X(H,K),16a;M ·gcasmFwdFn13586(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2
A F,r0+16(FP)
R(T)
a1:C$2,H;C$8542614,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13870(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn15121(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	aa;a0:W$32,G,G;A	G,80(F);Z	H,a6
C	F,m+0(FP)
D	H,G;A(L)(G),G;AQ$1,G;r	a5
A	H,l0+8(FP)
A	G,60a;D	G,K;A(L)(K),K;AQ$1,K;r	a1;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn37849(SB)
C	m+0(FP),F
C	32(F),L
A	l0+8(FP),H
A	60a,G;a1:J$4,G,K;D	K,K;A(L)(K),K;AQ$1,K;r	a2;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn37849(SB)
C	m+0(FP),F
C	32(F),L
A	l0+8(FP),H
A	60a,G;a2:J$8,G,K;D	K,K;A(L)(K),K;AQ$1,K;r	a3;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn37849(SB)
C	m+0(FP),F
C	32(F),L;A	60a,G;a3:J$20,G,K;D	K,K;C	K,64a;A(L)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	60a,H;J$24,H,G;D	G,G;A(K)(G),G;C	64a,I;A(K)(I),K;P	G,K;r	a4;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	60a,H;a4:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),L
A	l0+8(FP),H
a5:C	·_consts+688(SB),G;A(L)(G),G;s	56(F),(I,L);q	L,G;AA	a9;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a8;C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a7
R(T)
a6:C	F,K;a7:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a8:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a9:M	Tbnd(SB);aa:Q	aa

TEXT ·Fn15143(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;A	80(F),L;W$16,L,O;A	O,80(F);C	·_consts+696(SB),O;A(I)(O),Y;N	Y,a0;C	·_consts+704(SB),Y;A(I)(Y),Y;A	Y,(I)(O);a0:
C	F,m+0(FP)
A	L,68a;W$4,L,L;D	L,L;A	G,(I)(L);C	·_consts+696(SB),L;A(I)(L),H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn38011(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a1
R(T)
a1:A	68a,F;A	F,80(I)
R(T)

TEXT ·Fn153(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;W$32,H,G;D	G,G;A(K)(G),G;Z	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn369(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K
A	l0+8(FP),H
a0:W$24,H,G;D	G,G;A(K)(G),G;Z	G,a1;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn369(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K
A	l0+8(FP),H
a1:W$20,H,G;D	G,G;A(K)(G),G;Z	G,a2;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn369(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K
A	l0+8(FP),H
a2:W$16,H,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn373(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3
R(T)
a3:
R(T)

TEXT ·Fn15438(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn15436(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;N	F,a0;C	g,F;Q	a2;a0:C	32(G),K;J$4,F,I;D	I,I;A(K)(I),I;P$2,I;r	a3;P$16,I;r	a1;C	g,F;Q	a2;a1:J$48,F,I;D	I,I;A(K)(I),H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn15578(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;N	K,a4;a2:
A F,r0+16(FP)
R(T)
a3:C	F,H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn15408(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a5;a4:C	g,F
A F,r0+16(FP)
R(T)
a5:
A F,r0+16(FP)
R(T)

TEXT ·Fn15439(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C	g,G;C$1,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn15396(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a4;N	F,a0;C	g,F;Q	a2;a0:C	32(L),K;J$4,F,G;D	G,G;A(K)(G),G;P$2,G;r	a3;P$16,G;r	a1;C	g,F;Q	a2;a1:J$48,F,G;D	G,G;A(K)(G),H;C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn15578(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;N	K,a4;a2:
A F,r0+16(FP)
R(T)
a3:C	F,H;C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn15408(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a5;a4:C	g,F
A F,r0+16(FP)
R(T)
a5:
A F,r0+16(FP)
R(T)

TEXT ·Fn15440(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C$1,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn15396(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a4;N	F,a0;C	g,F;Q	a2;a0:C	32(L),K;J$4,F,G;D	G,G;A(K)(G),G;P$2,G;r	a3;P$16,G;r	a1;C	g,F;Q	a2;a1:J$48,F,G;D	G,G;A(K)(G),H;C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn15578(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;N	K,a4;a2:
A F,r0+24(FP)
R(T)
a3:C	F,H;C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn15408(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a5;a4:C	g,F
A F,r0+24(FP)
R(T)
a5:
A F,r0+24(FP)
R(T)

TEXT ·Fn15493(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+712(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a7;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a6
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C$8,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a3;C	32(K),G;D	F,I;C	g,(G)(I)
A	l0+8(FP),H
Z	H,a2;A	F,68a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn15578(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;C	32(K),G;A	68a,H;J$4,H,I;D	I,I;A	F,(G)(I);N	F,a1;C	·_consts+688(SB),I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(F,u);C	Ty6(SB),G;q	G,F;n	a4;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	H,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)
a4:C	G,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);AD$0

TEXT ·Fn15558(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),L;W$32,I,I;A	I,80(F);C	·_consts+720(SB),I;A(L)(I),I;Z	I,a1;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty7(SB),L;q	L,I;n	a4;C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;Z	L,a3;Q	a2;a1:C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn15555(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:A	80(I),H;J$32,H,H;A	H,80(I)
A F,r0+24(FP)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn15559(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;N	H,a0;C$-1,H;Q	a4;a0:N	K,a1;C$-1,H;Q	a4;a1:
C	F,m+0(FP)
A	G,l2+16(FP)
C	32(F),L;C	·_consts+728(SB),O;A	g,(L)(O);C	H,I;C	K,H;C$1,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn37951(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a5
A	l2+16(FP),H
P	H,F;AA	a4;C	32(L),H;C	·_consts+728(SB),K;A(H)(K),K;W$2,K,K;P$73,K;Ag	a2;C	·_consts+736(SB),G;J	K<<1,G,K;D	K,K;w(H)(K),H;Q	a3;a2:C$1500,H;a3:C	g,K;W	H,K,G;C	G,H;a4:C	H,F
A F,r0+24(FP)
R(T)
a5:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn1556(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;N	H,a0;C	g,G;Q	a2;a0:C	32(F),G;D	H,I;A(G)(I),I;N	I,a1;C	g,G;Q	a2;a1:D	I,I;A(G)(I),G;a2:
C	F,m+0(FP)
N	G,a3;C$11,H;C$1,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;N	G,a4;C$-1,F
A F,r0+16(FP)
R(T)
a3:
A	K,l1+12(FP)
C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn1557(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a5;a4:C	g,F
A F,r0+16(FP)
R(T)
a5:N	F,a6;C$-1,F
A F,r0+16(FP)
R(T)
a6:C	32(G),H
A	l1+12(FP),K
D	K,G;A	F,(H)(G);J$4,F,G;D	G,G;A(H)(G),G;z$64,G,G;J$8,K,K;D	K,K;P$0,G;C$6,G;C$262,I;t	NE,G,I,G;A	G,(H)(K);C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn15562(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;N	H,a0;C	g,H;Q	a7;a0:C	32(F),K;J$16,H,G;D	G,G;A(K)(G),G;N	G,a1;C	g,H;Q	a7;a1:J$12,H,I;D	I,I;A(K)(I),I;Z	I,a3;J$20,H,G;D	G,G;A(K)(G),G;N	G,a2;C	g,H;Q	a7;a2:J$28,H,H;D	H,H;A(K)(H),H;Z	H,a4;C	g,H;Q	a7;a3:J$28,H,H;D	H,H;A(K)(H),H;Z	H,a4;C	g,H;Q	a7;a4:N	G,a5;C	g,H;Q	a7;a5:J$20,G,H;D	H,H;d(K)(H),H;AU$3,H;r	a6;C	g,H;Q	a7;a6:D	G,H;A(K)(H),H;a7:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn15563(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;N	H,a0;C	g,H;Q	a7;a0:C	32(F),K;J$16,H,G;D	G,G;A(K)(G),G;N	G,a1;C	g,H;Q	a7;a1:J$12,H,I;D	I,I;A(K)(I),I;Z	I,a3;J$20,H,G;D	G,G;A(K)(G),G;N	G,a2;C	g,H;Q	a7;a2:J$28,H,H;D	H,H;A(K)(H),H;Z	H,a4;C	g,H;Q	a7;a3:J$28,H,H;D	H,H;A(K)(H),H;Z	H,a4;C	g,H;Q	a7;a4:N	G,a5;C	g,H;Q	a7;a5:J$20,G,H;D	H,H;d(K)(H),H;AU$3,H;r	a6;C	g,H;Q	a7;a6:J$8,G,H;D	H,H;A(K)(H),H;a7:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn15581(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;P	H,K;r	a2;Z	H,a1;Z	K,a0;C	32(F),G;Q	a4;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C$1,F
A F,r0+16(FP)
R(T)
a3:J$1,H,H;J$1,K,K;a4:D	H,I;d(G)(I),I;D	K,L;d(G)(L),L;P	I,L;n	a5;N	I,a3;C$1,F
A F,r0+16(FP)
R(T)
a5:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn15627(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	H,a0
C	F,m+0(FP)
C	32(F),G;J$8,H,I;D	I,I;A(G)(I),I;Z	I,a1
A	H,l0+8(FP)
Q	a4;a0:
R(T)
a1:J$32,H,L;D	L,L;A	g,(G)(L);C	I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn15617(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a0;a2:
R(T)
a3:C	H,I;a4:J$32,I,L;D	L,L;A	g,(G)(L);J$8,I,L;D	L,L;A	g,(G)(L);D	I,L;A(G)(L),G;A	G,52a;C	I,H;C	H,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn15617(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),G;A	52a,H;N	H,a3
A	l0+8(FP),H
A	52a,I;Q	a1

TEXT ·Fn15697(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a2
A	H,l0+8(FP)
C	32(F),O;J$20,H,Y;D	Y,Y;A(O)(Y),O;Z	O,a0;C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn15273(SB)
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),F;Q	a1;a0:C	g,H;C	g,K;C	g,G;C$1,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),O
A	40(O),Y;N	Y,a3;C	32(O),F;a1:
A	l0+8(FP),H
J$16,H,K;D	K,K;C$6,G;A	G,(F)(K);D	H,H;C$2,K;A	K,(F)(H)
R(T)
a2:C	g,H;C	g,K;C	g,G;C$1,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),O
A	40(O),O;Z	O,a4;a3:
R(T)
a4:
R(T)

TEXT ·Fn15712(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;W	O,L,O;P$65536,O;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),O;W$32,L,L;A	L,80(F);J$272,H,L;D	L,L;A(O)(L),L;N	L,a1;C	F,L;Q	a3;a1:J$44,L,L;D	L,L;A(O)(L),L;N	L,a2;C	F,L;Q	a3;a2:s	56(F),(O,Y);q	Y,L;AA	a6;J	L<<4,O,L;s(L),(L,u);C	Ty8(SB),O;q	O,L;n	a5
C	F,m+0(FP)
C(u),L;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a4;a3:A	80(L),F;J$32,F,F;A	F,80(L)
R(T)
a4:
R(T)
a5:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn15713(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),L;W$32,I,I;A	I,80(F);J$272,H,I;D	I,I;A(L)(I),I;N	I,a1;C	F,I;Q	a3;a1:J$48,I,I;D	I,I;A(L)(I),I;N	I,a2;C	F,I;Q	a3;a2:s	56(F),(L,O);q	O,I;AA	a6;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a5
C	F,m+0(FP)
C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a4;a3:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a4:
R(T)
a5:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn15714(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),L;W$32,I,I;A	I,80(F);J$272,H,I;D	I,I;A(L)(I),I;N	I,a1;C	F,I;Q	a3;a1:J$52,I,I;D	I,I;A(L)(I),I;N	I,a2;C	F,I;Q	a3;a2:s	56(F),(L,O);q	O,I;AA	a6;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a5
C	F,m+0(FP)
C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a4;a3:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a4:
R(T)
a5:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn15717(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;N	K,a0;C	g,F;Q	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn15578(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a5;C	32(K),O
A	l0+8(FP),Y
J$20,Y,f;D	f,f;A(O)(f),H;Z	H,a1;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn15273(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),H;Q	a4;a1:C	K,F;C	g,H;C	g,K;C	g,G;C$1,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),O
A	40(O),Y;Z	Y,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	32(O),H;a4:
A	l0+8(FP),K
J$16,K,G;D	G,G;C$6,I;A	I,(H)(G);D	K,K;C$2,G;A	G,(H)(K);C	g,F;a5:
A F,r0+16(FP)
R(T)

TEXT ·Fn15730(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a5;C	32(F),K;J$64,H,G;D	G,G;A(K)(G),G;N	G,a0;C	g,F;Q	a4;a0:J$68,H,H;D	H,H;A(K)(H),H;N	H,a1;C	G,H;a1:J$4,H,G;D	G,G;A(K)(G),G;P$1,G;n	a3;J$44,H,G;D	G,G;A(K)(G),G;Z	G,a2;C$1,F;Q	a4;a2:J$48,H,H;D	H,H;A(K)(H),H;Z	H,a3;C$1,F;Q	a4;a3:C	g,F;a4:
A F,r0+16(FP)
R(T)
a5:C$-1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn1579(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$16,H,I;D	I,I;A(G)(I),L;P	L,K;r	a4;z$1,L,O;P$0,O;t	EQ,L,g,O;N	O,a3;J$8,H,H;D	H,H;A(G)(H),H;P	H,K;r	a2;Z	H,a1;Z	K,a0;C	K,F;Q	aa;a0:C	g,F;Q	a6;a1:C	g,F;Q	a6;a2:C$1,F;Q	a6;a3:C	g,F;Q	a5;a4:C$1,F
A F,r0+16(FP)
R(T)
a5:
A F,r0+16(FP)
R(T)
a6:N	F,a7;C	g,F;Q	a5;a7:Z	L,a8;C$1,F;Q	a5;a8:A	K,(G)(I);C$1,F;Q	a5;a9:J$1,H,H;J$1,K,K;aa:D	H,O;d(G)(O),O;D	K,Y;d(G)(Y),Y;P	O,Y;n	ab;N	O,a9;C	F,K;C$1,F;Q	a6;ab:C	F,K;C	g,F;Q	a6

TEXT ·Fn15795(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
N	K,a0;C$-1,F;Q	a5;a0:N	G,a1;C$-1,F;Q	a5;a1:
C	F,m+0(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	L,l4+24(FP)
C	K,H;C$9151943,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn16059(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;N	F,a2;C$-1,F;Q	a5;a2:C	F,H
A	l2+16(FP),K
A	l4+24(FP),I
C	G,F
A	l3+20(FP),G
C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn16062(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a4;a3:C	g,F
A F,r0+32(FP)
R(T)
a4:Z	F,a6;P$2,F;r	a5;P$0,F;Az	LE,F;a5:
A F,r0+32(FP)
R(T)
a6:C$1,F
A F,r0+32(FP)
R(T)

TEXT ·Fn15804(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a9;a0:W$32,G,G;A	G,80(F);Z	H,a3
C	F,m+0(FP)
D	H,G;A(L)(G),G;Z	G,a1;C	·_consts+688(SB),I;A(L)(I),I;s	56(F),(L,O);q	O,I;AA	a8;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a7
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),L
A	l0+8(FP),H
a1:C	·_consts+688(SB),G;A(L)(G),G;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a4;a2:
R(T)
a3:C	F,K;a4:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a8:M	Tbnd(SB);a9:Q	a9

TEXT ·Fn15805(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a3;C	32(F),G;C	·_consts+712(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a4
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C$160,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;N	F,a0;C	K,F;C	g,H;C	g,K;C	g,G;C$18,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),O
A	40(O),O;N	O,a1;C	g,F
A F,r0+16(FP)
R(T)
a0:A	F,84a;C	F,H;C$160,G;C	K,F;C	g,K;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB)
C	m+0(FP),F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn15578(SB);A 24a,F
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;A	84a,K;J$68,K,G;D	G,G;A	F,(H)(G);C	K,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)
a4:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AD$0

TEXT ·Fn1593(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;N	H,a0;C	g,I;Q	a2;a0:D	H,I;A(G)(I),I;N	I,a1;C	g,I;Q	a2;a1:D	I,I;A(G)(I),I;a2:Z	I,a4;J$4,I,H;D	H,H;A(G)(H),H;P$14,H;n	a3;J$8,K,H;D	H,H;C$4,I;A	I,(G)(H);D	K,H;C$10,K;C	K,(G)(H);C	g,F
A F,r0+16(FP)
R(T)
a3:J$8,K,I;D	I,I;C$4,L;A	L,(G)(I);D	K,K;D	H,H;C	H,(G)(K);C	g,F
A F,r0+16(FP)
R(T)
a4:
C	F,m+0(FP)
C$11,H;C$1,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a5;C	g,F
A F,r0+16(FP)
R(T)
a5:C$-1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn15978(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,G;Q	a4;a1:J$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,G;Q	a4;a2:J$44,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,G;Q	a4;a3:J$16,H,I;D	I,I;s	56(F),(O,Y);A(L)(I),H;q	Y,G;AA	a7;J	G<<4,O,G;s(G),(G,u);C	Ty3(SB),I;q	I,G;n	a6
C	F,m+0(FP)
C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a5;a4:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a5:
R(T)
a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn15979(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,K;Q	a4;a1:J$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,K;Q	a4;a2:J$48,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,K;Q	a4;a3:J$16,H,I;D	I,I;s	56(F),(O,Y);A(L)(I),H;q	Y,G;AA	a7;J	G<<4,O,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a6
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a5;a4:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a5:
R(T)
a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn15980(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,K;Q	a4;a1:J$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,K;Q	a4;a2:J$52,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,K;Q	a4;a3:J$16,H,I;D	I,I;s	56(F),(O,Y);A(L)(I),H;q	Y,G;AA	a7;J	G<<4,O,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a6
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a5;a4:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a5:
R(T)
a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn15981(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;C	32(F),O;P$65536,L;AH	a0;M Hp6(SB);Q	a8;a0:W$32,I,I;A	I,80(F);N	H,a1;C	F,I;Q	a4;a1:J$8,H,I;D	I,I;A(O)(I),I;N	I,a2;C	F,I;Q	a4;a2:J$76,I,I;D	I,I;A(O)(I),I;N	I,a3;C	F,I;Q	a4;a3:J$16,H,L;D	L,L;s	56(F),(Y,f);A(O)(L),H;q	f,I;AA	a7;J	I<<4,Y,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a6
C	F,m+0(FP)
C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a5;a4:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a5:
R(T)
a6:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn15982(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,G;Q	a4;a1:J$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,G;Q	a4;a2:J$80,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,G;Q	a4;a3:J$16,H,I;D	I,I;s	56(F),(O,Y);A(L)(I),H;q	Y,G;AA	a7;J	G<<4,O,G;s(G),(G,u);C	Ty3(SB),I;q	I,G;n	a6
C	F,m+0(FP)
C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a5;a4:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a5:
R(T)
a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn15990(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,G;Q	a4;a1:J$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,G;Q	a4;a2:J$64,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,G;Q	a4;a3:J$16,H,I;D	I,I;s	56(F),(O,Y);A(L)(I),H;q	Y,G;AA	a7;J	G<<4,O,G;s(G),(G,u);C	Ty3(SB),I;q	I,G;n	a6
C	F,m+0(FP)
C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a5;a4:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a5:
R(T)
a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn16057(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+712(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a3;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C(u),K;C$32,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;Z	F,a0;C	32(K),H;J$8,F,K;D	K,K;C	g,(H)(K);D	F,G;C	g,(H)(G);J$24,F,I;D	I,I;C	g,(H)(I);J$16,F,I;D	I,I;C	g,(H)(I);J$12,F,I;D	I,I
A	l0+8(FP),L
A	L,(H)(I)
A	l1+12(FP),I
A	I,(H)(K);C$21,K;A	K,(H)(G);a0:
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);AD$0

TEXT ·Fn16205(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;N	H,a0;C	g,H;Q	a6;a0:C	32(F),G;J$12,H,H;D	H,H;A(G)(H),H;N	H,a1;C	g,H;Q	a6;a1:J$4,H,I;D	I,I;A(G)(I),I;N	I,a2;C	g,H;Q	a6;a2:J$4,I,L;D	L,L;A(G)(L),L;P$1,L;r	a3;C	g,H;Q	a6;a3:N	K,a5;D	H,H;A(G)(H),H;P	I,H;n	a4;C	g,H;Q	a6;a4:J$44,I,H;D	H,H;A(G)(H),F
A F,r0+16(FP)
R(T)
a5:J$24,K,H;D	H,H;A(G)(H),H;a6:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn16238(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),K;C$8969035,G;P	G,H;n	a0;C$1,F;Q	a5;a0:C	H,F;C$8969035,G;Q	a3;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:J$1,H,H;J$1,G,G;a3:D	H,I;d(K)(I),I;D	G,L;d(K)(L),L;P	I,L;n	a4;N	I,a2;C	F,H;C$1,F;Q	a5;a4:C	F,H;C	g,F;a5:N	F,a7;C$8451051,G;P	G,H;n	a6;C$1,F;Q	ac;a6:C	H,F;C$8451051,G;Q	aa;a7:C$1,F;a8:
A F,r0+16(FP)
R(T)
a9:J$1,H,H;J$1,G,G;aa:D	H,I;d(K)(I),I;D	G,L;d(K)(L),L;P	I,L;n	ab;N	I,a9;C	F,H;C$1,F;Q	ac;ab:C	F,H;C	g,F;ac:N	F,ae;C$8489593,G;P	G,H;n	ad;C$1,F;Q	ai;ad:C	H,F;C$8489593,G;Q	ag;ae:C$1,F;Q	a8;af:J$1,H,H;J$1,G,G;ag:D	H,I;d(K)(I),I;D	G,L;d(K)(L),L;P	I,L;n	ah;N	I,af;C	F,H;C$1,F;Q	ai;ah:C	F,H;C	g,F;ai:N	F,ak;C$8719974,G;P	G,H;r	aj;C$8719974,F;Q	an;aj:C$1,F;Q	al;ak:C$1,F;Q	a8;al:P$0,F;AB	NE,F;Q	a8;am:J$1,H,H;J$1,F,F;an:D	H,G;d(K)(G),G;D	F,I;d(K)(I),I;P	G,I;n	ao;N	G,am;C$1,F;Q	al;ao:C	g,F;Q	al

TEXT ·Fn16310(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,H;A(G)(H),H;N	H,a1;C	g,F
A F,r0+16(FP)
R(T)
a0:C	I,H;a1:J$12,H,I;D	I,I;A(G)(I),I;Z	I,a2;D	H,L;C(G)(L),L;D	K,O;C(G)(O),O;q	L,O;n	a0;C	H,F;Q	a3;a2:C	H,F;C	g,H;a3:D	F,I;C(G)(I),I;D	K,K;C(G)(K),K;q	I,K;t	EQ,F,H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn16353(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;D	H,L;C	L,64a;A(I)(L),H;C$9135520,K;C$233,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),L;C	64a,O;A	g,(L)(O)
A	l1+12(FP),H
Z	H,a2;J$8,H,O;D	O,O;A(L)(O),O;D	H,Y;A(L)(Y),K;C	O,H;C$9135520,G;C$237,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18841(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;Z	O,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	32(L),H;C	64a,K;A	F,(H)(K);P$0,F;AB	NE,F
A F,r0+16(FP)
R(T)
a2:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn16410(SB),$80-8
E
C m+0(FP),F
k(F),AC;C F,8a;M ·gcasmFwdFn16390(SB);A 16a,F
C	m+0(FP),F
A	40(F),H;N	H,a0;C$27899088,H;C$9,K;C$64,G;C$10554,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn37972(SB)
C	m+0(FP),F
A	40(F),L;N	L,a0;C$27899664,H;C$167,K;C$64,G;C$10554,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn37972(SB)
C	m+0(FP),F
A	40(F),L;N	L,a0;C$27910352,H;C$2,K;C$64,G;C$10554,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn37972(SB)
C	m+0(FP),L
A	40(L),O;Z	O,a1;a0:
R(T)
a1:C	32(L),F;C	·_consts+744(SB),H;C$1,K;k	K,(F)(H)
R(T)

TEXT ·Fn16432(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;P$33,G;AA	a1;C	32(F),I;J$240,H,L;D	L,L;A	G,(I)(L);Z	G,a0;J$244,H,H;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);a0:
R(T)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9133944,H;C$1039,K;C$8448168,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C$20,H;C$273,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn16449(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;A(I)(G),H;N	H,a1;C	F,K;C$-1,F;Q	a3;a1:D	H,G;A(I)(G),G;Z	G,a2;C	F,K;C$-1,F;Q	a3;a2:J$56,H,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a5
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a4;a3:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn16456(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,G;C	g,F;Q	a3;a1:D	H,G;A(L)(G),G;Z	G,a2;C	F,G;C	g,F;Q	a3;a2:s	·_consts+752(SB),(G,I);J	G,H,G;D	G,G;J	I,H,I;D	I,I;A(L)(I),I;s	56(F),(O,Y);A(L)(G),K;q	Y,I;AA	a6;J	I<<4,O,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a5
C	F,m+0(FP)
C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a4;a3:A	80(G),H;J$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn16469(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),F;Z	H,a1;D	H,I;A(F)(I),I;N	I,a1;J$908,H,I;D	I,I;D	K,K;A(F)(I),I;A	I,(F)(K);N	I,a0;D	G,H;A	g,(F)(H)
R(T)
a0:J$912,H,H;D	H,H;A(F)(H),H;D	G,K;A	H,(F)(K)
R(T)
a1:D	K,H;A	g,(F)(H);D	G,H;A	g,(F)(H)
R(T)

TEXT ·Fn16489(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;AE	G,K,L;N	L,a0;C	g,F;Q	a6;a0:
C	F,m+0(FP)
C	32(F),L;Z	K,a2
A	H,l0+8(FP)
A	G,l2+16(FP)
J$20,H,O;D	O,O;A(L)(O),O;D	H,Y;A(L)(Y),G;J$672,H,Y;D	Y,Y;A(L)(Y),I;C	O,H;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn19834(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a3;N	F,a1;C	g,F;Q	a6;a1:C	32(L),G;C	L,F
A	l0+8(FP),H
C	G,L
A	l2+16(FP),G
a2:Z	G,a5;J$20,H,I;D	I,I;A(L)(I),H;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn19835(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a4;a3:C	g,F
A F,r0+24(FP)
R(T)
a4:N	F,a5;C	g,F;Q	a6;a5:C$1,F;a6:
A F,r0+24(FP)
R(T)

TEXT ·Fn165(SB),$48-12
E
C m+0(FP),F
C	32(F),K;C	·_consts+8(SB),G;A(K)(G),H;Z	H,a0;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;C	·_consts+8(SB),G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11459(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K;C	·_consts+8(SB),G;A	g,(K)(G);a0:C	·_consts+16(SB),G;A(K)(G),H;Z	H,a1;C F,8a;A H,16a;M ·gcasmFwdFn378(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),H;C	·_consts+16(SB),K;A	g,(H)(K);a1:C	g,F
A F,r0+8(FP)
R(T)
a2:C	g,F
A F,r0+8(FP)
R(T)

TEXT ·Fn16511(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;D	H,L;d(I)(L),L;AL$5,L,a4
C	F,m+0(FP)
J$12,H,L;D	L,L;A(I)(L),L;N	L,a0;C$1,G;Q	a1;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	L,H;C$1,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn16545(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;C	32(I),L
A	l0+8(FP),H
A	l1+12(FP),K
C	L,I;C	F,G
C	m+0(FP),F
a1:J$16,H,L;D	L,L;A(I)(L),H;Z	H,a2;C$1,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn16542(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a3;C	F,G;a2:P$0,G;AB	GT,H;Q	a5;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:C$-2,H;a5:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn16535(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$56,H,L;D	L,L;A(I)(L),O;N	O,a1
A	K,l1+12(FP)
C	L,80a;C F,8a;M ·gcasmFwdFn19435(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a3;C	32(H),I;Z	F,a0;J$24,F,L;D	L,L;C$10610,O;A	O,(I)(L);a0:C	80a,L;A	F,(I)(L);Z	F,a6
A	l1+12(FP),K
C	F,O;C	H,F;a1:J$16,O,L;D	L,L;A(I)(L),Y;A	Y,72a;C$10580,f;P	f,Y;r	a2;D	O,f;A(I)(f),f;P$2,f;Aq	a2;J$8,O,f;D	f,f;A	g,(I)(f);a2:A	O,76a;C	L,80a;C$10580,Y;A	Y,(I)(L);C	O,H;C$1,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn16379(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a4;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:C	32(I),H;C	80a,K;A(H)(K),G;A	72a,I;P	I,G;r	a5;A	76a,G;D	G,L;A(H)(L),L;P$2,L;Aq	a5;J$8,G,G;D	G,G;A	g,(H)(G);a5:A	I,(H)(K)
A F,r0+16(FP)
R(T)
a6:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn16597(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),K;D	K,I;A(G)(I),I;J$16,I,I;D	I,I;w(G)(I),I;D	H,H;A(G)(H),H;D	H,L;A(G)(L),L;J$16,L,L;D	L,L;w(G)(L),L;P	I,L;r	a0;AB	HI,H;AB	LO,K;W	K,H,F
A F,r0+16(FP)
R(T)
a0:J$4,H,H;D	H,H;A(G)(H),H;J$4,K,K;D	K,K;A(G)(K),K;P	H,K;AB	LO,H;AB	HI,K;W	K,H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn16606(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;Z	K,a5;C	32(F),I;J$12,K,L;D	L,L;A(I)(L),L;N	L,a0;C	g,H;Q	a3;a0:J$16,K,K;D	K,K;A(I)(K),K;z$255,K,K;P$14,K;Ag	a1;J	K<<2,H,H;J$840,H,H;D	H,H;A(I)(H),H;Q	a2;a1:C	g,H;a2:Z	H,a5;a3:N	G,a4;C$1,F;Q	a6;a4:D	G,K;A	H,(I)(K);C$1,F
A F,r0+24(FP)
R(T)
a5:C	g,F;a6:
A F,r0+24(FP)
R(T)

TEXT ·Fn16607(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;A	L,68a;W$16,L,O;A	O,80(F);J$4,H,O;D	O,O;A(I)(O),G;W$4,L,I;C	K,H;C	I,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn16385(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;N	F,a0;C	g,F;Q	a4;a0:C	32(I),G;A	68a,L;W$4,L,L;D	L,L;A(G)(L),K;C	I,F
A	l0+8(FP),H
C F,8a;X(H,K),16a;M ·gcasmFwdFn16608(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:N	F,a3;C	G,I;C	g,F;Q	a4;a3:C	32(G),H
A	l0+8(FP),K
J$740,K,K;D	K,K;A	F,(H)(K);C	G,I;C$1,F;a4:A	68a,H;A	H,80(I)
A F,r0+16(FP)
R(T)

TEXT ·Fn1664(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$4,H,I;D	I,I;A(G)(I),I;P$5,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
J$32,H,I;D	I,I;J$8,H,L;D	L,L;A(G)(L),K;A(G)(I),I;Z	I,a2;A	K,64a;J$44,I,L;D	L,L;A(G)(L),L;Z	L,a0;J$48,L,L;D	L,L;A(G)(L),L;Z	L,a0;A	I,68a;C	L,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn15177(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;N	F,a3;C	G,F
A	l0+8(FP),H
A	64a,K;C	I,G;A	68a,I;a0:J$40,I,L;D	L,L;A(G)(L),L;P$1,L;r	a2;J$48,I,I;D	I,I;A(G)(I),I;Z	I,a2;J$48,I,I;D	I,I;A(G)(I),G;Z	G,a2;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn15177(SB);A 24a,F;Z	F,a1
C	m+0(FP),H
C	32(H),I;Q	a3;a1:
C	m+0(FP),F
A	64a,K;a2:C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn15111(SB);A 24a,F
C	m+0(FP),K
C	32(K),I;a3:
A	l0+8(FP),H
J$16,H,K;D	K,K;A	F,(I)(K);J$12,H,K;D	K,K;A	F,(I)(K);N	F,a4;J$40,H,K;D	K,K;A	g,(I)(K);Q	a6;a4:J$40,F,K;D	K,K;A(I)(K),K;J$40,H,G;D	G,G;A	K,(I)(G);Q	a6;a5:C	G,I;a6:J$12,H,H;D	H,H;A(I)(H),F
A F,r0+16(FP)
R(T)

TEXT ·Fn16661(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
k(F),AC;C$16385,O;P	O,I;Af	a0
A	H,l0+8(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9135660,H;C$617,K;C$8581059,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),H
C$80,K;C$786691,G;C	g,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),O
A	40(O),O;N	O,a1;C$-1,F
A F,r0+32(FP)
R(T)
a0:C	32(F),O;J$52,H,Y;D	Y,Y;C$1,f;A	f,(O)(Y);C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn16662(SB);A 40a,F
C	m+0(FP),O
A	40(O),O;Z	O,a2;a1:C	g,F
A F,r0+32(FP)
R(T)
a2:
A F,r0+32(FP)
R(T)

TEXT ·Fn16677(SB),$64-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A	80(F),f;A	96(F),j;W	j,f,j;P$65536,j;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),j;W$32,f,f;A	f,80(F);J$944,O,f;D	f,f;A(j)(f),f;Z	f,a1;J$32,O,U;D	U,U;J$948,O,S;D	S,S;s	56(F),(V,c);A(j)(U),O;A(j)(S),Y;q	c,f;AA	a4;J	f<<4,V,f;s(f),(f,u);C	Ty9(SB),j;q	j,f;n	a3
C	F,m+0(FP)
C(u),f;M(f)
C	m+0(FP),f
A	40(f),j;Z	j,a2
R(T)
a1:C	F,f;a2:A	80(f),F;J$32,F,F;A	F,80(f)
R(T)
a3:C	f,F;C	j,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn1674(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;W	O,L,O;P$65536,O;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),O;W$32,L,L;A	L,80(F);J$52,H,L;D	L,L;A(O)(L),L;J$8,L,L;D	L,L;A(O)(L),L;s	56(F),(O,Y);q	Y,L;AA	a5;J	L<<4,O,L;s(L),(L,u);C	Ty7(SB),O;q	O,L;n	a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	I,l3+20(FP)
C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a2;C	32(I),L;N	F,a1
A	l3+20(FP),F
J$8,F,F;D	F,F;C$1,H;A	H,(L)(F);Q	a3;a1:
A	l0+8(FP),O
D	O,O;A(L)(O),G;C	F,H
A	l3+20(FP),K
C	I,F;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn1735(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a3;a2:
R(T)
a3:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a4:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn1684(SB),$128-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),f;J$20,K,j;D	j,j;J$16,K,U;D	U,U;C	U,112a;A(f)(j),j;A(f)(U),S;N	S,a0;J$12,j,V;D	V,V;A(f)(V),S;a0:
C	F,m+0(FP)
A	K,l1+12(FP)
J$24,H,U;D	U,U;A(f)(U),G;J$16,H,U;D	U,U;A(f)(U),I;J$20,H,U;D	U,U;A(f)(U),L;J$8,K,U;D	U,U;C	U,104a;C(f)(U),Y;C	j,H;C	K,O;C	S,K;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;C Y,40a;M ·gcasmFwdFn1772(SB);A 48a,F
C	m+0(FP),f
A	40(f),j;Z	j,a1
R(T)
a1:C	32(f),H;C	112a,K;A	F,(H)(K)
A	l1+12(FP),F
D	F,F;C(H)(F),F;J$1,F,F;C	104a,K;C	F,(H)(K)
R(T)

TEXT ·Fn16915(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;J$168,H,G;D	G,G;A(K)(G),I;P$3,I;r	a0;P$7,I;n	a1;a0:C$7,H;A	H,(K)(G);C$1,F
A F,r0+16(FP)
R(T)
a1:
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9121391,H;C$4533,K;C$9142970,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2
A	l0+8(FP),H
C$80,K;C$786689,G;C	g,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),O
A	40(O),O;Z	O,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn16941(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;P	K,G;r	a1;C	32(F),I;J$12,H,H;D	H,H;A(I)(H),H;J$116,H,H;D	H,H;A(I)(H),H;J$40,H,H;D	H,H;d(I)(H),H;AL$3,H,a0;P$256,K;C$65280,H;t	EQ,H,K,K;P$256,G;t	EQ,H,G,H;P	K,H;C$-1,H;C$1,K;t	LT,H,K,H;Q	a2;a0:C$-1,H;C$1,K;t	GT,H,K,F
A F,r0+24(FP)
R(T)
a1:C	g,H;a2:C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn16947(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$2612,H,L;D	L,L;C	L,96a;A(I)(L),I;C	K,H;C	I,K;C$1,G;C F,8a;A H,16a;C K,24a;A G,32a;M ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;N	F,a2;C	I,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9133899,H;C$690,K;C$8895609,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),H
C$80,K;C$786691,G;C	g,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),O
A	40(O),O;Z	O,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;C	96a,K;C$-1,G;A	G,(H)(K);C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn170(SB),$144-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C l2+16(FP),G
A l3+24(FP),I
k(F),AC;C F,8a;M ·gcasmFwdFn368(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a2;A	F,64a
A	l3+24(FP),K
Z	K,a0;C	H,F;C F,8a;M ·gcasmFwdFn166(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a2;C	32(H),G;A	64a,I;J$216,I,L;D	L,L;C$3,O;A	O,(G)(L);J$64,I,L;D	L,L;A	F,(G)(L);C	H,F;C	I,H
C	l2+16(FP),K
C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn391(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;Q	a1;a0:C	32(H),K;C	K,128a;J$212,F,G;D	G,G;A	g,(K)(G);J$204,F,G;D	G,G;C$4294967297,I;C	I,(K)(G);J$176,F,G;D	G,G
C	l2+16(FP),I
C	I,(K)(G);J$68,F,G;D	G,G;A	g,(K)(G);J$56,F,G;D	G,G;A	g,(K)(G);C	I,F;C$86400,H;CBZ H,gcasmdivs252;CMN$1,H;r gcasmdivs252;SDIV H,F,F;B gcasmdivd252;gcasmdivs252:STP(F,H),8a;M ·gcasmH139(SB);C 24a,F;gcasmdivd252:
C	l2+16(FP),K
C$86400,G;MSUB	F,K,G,K;ASR$63,K,G;C$86400,I;z	I,G,G;J	K,G,G;A	64a,I;J$40,I,L;D	L,L;J$24,I,O;D	O,O;J$32,I,Y;D	Y,Y;C	Y,120a;J	K->63,F,K;C	K,88a;C$719468,Y;J	Y,K,Y;C	Y,80a;J$8,I,Y;D	Y,Y;C	Y,112a;J$16,I,Y;D	Y,Y;C	Y,104a;D	I,I;C	I,96a;C$573372,I;J	K,I,K;C	K,72a;D	G,K;C$2290649225,I;AI	K,I,I;AS$37,I,I;AY$6,I,Y;W	I<<2,Y,I;W	I,G,I;D	I,I;C$2443359173,Y;AI	K,Y,K;AS$43,K,K;C$4294963696,Y;MADD	Y,G,K,F;C	128a,G;C	I,(G)(L);C	K,(G)(O);C$60,H;Z H,gcasmdivs492;AQ$1,H;r gcasmdivs492;As H,F,F;B gcasmdivd492;gcasmdivs492:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd492:A	F,K;C	120a,G;C	128a,I;C	K,(I)(G);C	88a,K;C$719468,G;CMN	G,K;C	72a,K;C	80a,G;t	LT,K,G,F;C$146097,H;CBZ H,gcasmdivs548;CMN$1,H;r gcasmdivs548;SDIV H,F,F;B gcasmdivd548;gcasmdivs548:STP(F,H),8a;M ·gcasmH139(SB);C 24a,F;gcasmdivd548:C	88a,K;C$-146097,G;MADD	G,K,F,K;C$719468,G;J	G,K,I;AS$1,I,I;C$-1896998432287073591,L;Aj	I,L,L;J	L>>14,K,O;AS$16,L,L;C$-5508753709683126372,Y;Aj	I,Y,I;J	I>>9,L,I;W	I,O,I;J	G,I,G;AS$1,G,I;Aj	I,Y,L;W	L>>9,K,K;C$-1886116407755727304,L;Aj	I,L,I;J	I>>14,K,K;C$7429236654343298871,I;Aj	G,I,I;W	I,G,G;J	G>>1,I,G;AS$8,G,G;C$-365,I;MADD	I,K,G,K;J	K<<2,K,I;C$3597342,L;J	I,L,I;C$400,L;MADD	L,G,F,G;C$-3014173868253194708,L;Aj	L,I,L;AS$7,L,O;C$153,Y;AI	O,Y,O;J$2,O,O;C$-3689348814741910323,Y;Aj	O,Y,O;W	O>>2,K,K;C$719469,O;J	O,K,K;q$1530,I;C$3,I;C$-9,O;t	LO,I,O,I;J	L>>7,I,I;C	112a,L;C	128a,O;C	I,(O)(L);C	104a,L;C	K,(O)(L);q$3,I;AB	LT,K;D	K,K;J	K,G,K;C	96a,G;C	K,(O)(G)
C	m+0(FP),F
a1:
A	l0+8(FP),H
A	l1+12(FP),K
A	64a,G
A	l3+24(FP),I
C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn169(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a2;A	F,68a;C	L,F;A	64a,H;C F,8a;A H,16a;M ·gcasmFwdFn369(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	g,F
A F,r0+32(FP)
R(T)
a3:A	68a,F
A F,r0+32(FP)
R(T)

TEXT ·Fn17052(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1
C	F,m+0(FP)
C	32(F),I;J$12,H,L;D	L,L;A(I)(L),L;AZ$4,L,a0
A	H,l0+8(FP)
A	L,68a;J$8,H,L;D	L,L;A(I)(L),H;C$9134288,K;C$367,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2
A	l0+8(FP),H
A	68a,L;a0:AZ$7,L,a1;C$9134288,K;C$369,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2;a1:
R(T)
a2:
R(T)

TEXT ·Fn17076(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;AL$31,K,a0;C	g,H;Q	a4;a0:N	H,a1;C	g,H;Q	a4;a1:C	32(F),G;y$3,K,$29,I;D	H,L;A(G)(L),L;P	I,L;AW	a2;C	g,H;Q	a4;a2:J$8,H,H;D	H,H;A(G)(H),H;N	H,a3;C	g,H;Q	a4;a3:D	K,I;J	I>>3,H,H;D	H,H;d(G)(H),H;z$7,K,K;C$128,G;AS	K,G,K;AU	H,K;AB	NE,H;a4:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17143(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;Z	H,a0;D	I,L;A(F)(L),L;D	H,H;A	L,(F)(H);a0:Z	K,a1;J$4,I,H;D	H,H;A(F)(H),H;Z	H,a2;D	H,I;A(F)(I),I;D	K,K;A	I,(F)(K);Z	G,a1;J$4,H,H;D	H,H;A(F)(H),H;D	G,K;A	H,(F)(K);a1:
R(T)
a2:D	K,H;C$-1,K;A	K,(F)(H)
R(T)

TEXT ·Fn17226(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C$56,H;C$9129035,K;C$39,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;Z	F,a0;A	F,68a;C	I,F
A	l1+12(FP),H
C$9129035,K;C$42,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18840(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),L;A	68a,H;J$4,H,O;D	O,O;A	F,(L)(O);N	F,a3;C	H,F;a0:C	F,H;C$9129035,K;C$43,G;C	I,F;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)
a3:D	H,K
A	l0+8(FP),G
A	G,(L)(K);C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17257(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a3;C	32(F),K;J$24,H,G;D	G,G;A(K)(G),G;Z	G,a2;J$20,H,G;D	G,G;A(K)(G),I;Z	I,a0;J$40,H,I;D	I,I;A(K)(I),L;Z	L,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,64a;C	I,56a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn37923(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),K
A	l0+8(FP),H
J$28,H,H;D	H,H;A	g,(K)(H);C	56a,H;A	g,(K)(H);C	64a,G;a0:A	g,(K)(G);Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C$1,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17276(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a3
C	F,m+0(FP)
C	32(F),I;J$24,H,L;D	L,L;A(I)(L),L;Z	L,a1;J$20,H,L;D	L,L;A(I)(L),O;Z	O,a0;J$36,H,O;D	O,O;A(I)(O),O;AZ$31,O,a0
A	H,l0+8(FP)
C	L,64a;C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn14042(SB);A 24a,F
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
C	64a,L;a0:J$28,H,O;D	O,O;A	g,(I)(O);A	g,(I)(L);a1:J$40,H,L;D	L,L;C	L,64a;A(I)(L),H;C$9128018,K;C$101,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a2;C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;C	64a,K;A	g,(H)(K);C$1,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17514(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$8,H,I;D	I,I;A(G)(I),I;N	I,a1;J$4,H,H;D	H,H;A(G)(H),H;Z	K,a0;J$8,H,H;D	H,H;A(G)(H),H;D	K,K;A	H,(G)(K);a0:C$1,F
A F,r0+16(FP)
R(T)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9120591,H;C$477,K;C$8576975,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C$46,H;C$124,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17567(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),O;D	H,Y;A(O)(Y),Y;J$20,Y,Y;D	Y,Y;A(O)(Y),O;Z	O,a2;s	56(F),(Y,f);q	f,O;AA	a4;J	O<<4,Y,O;s(O),(O,u);C	Ty10(SB),Y;q	Y,O;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	I,l3+20(FP)
C(u),O;C	I,L;C	G,I;C$16384,G;M(O)
C	m+0(FP),O
A	40(O),Y;N	Y,a1;P$0,F;Aa	a0;C	32(O),H
A	l0+8(FP),K
J$12,K,G;D	G,G;A(H)(G),I
A	l3+20(FP),L
J	I,L,I;A	I,(H)(G);J$16,K,K;D	K,K;A(H)(K),G;J	G,F,G;A	G,(H)(K);a0:
A F,r0+24(FP)
R(T)
a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C$-1,F
A F,r0+24(FP)
R(T)
a3:C	O,F;C	Y,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn17568(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;W$16,G,I;C	32(F),L;A	I,80(F);N	H,a0;C	g,H;Q	a3;a0:N	K,a1;C	g,H;Q	a3;a1:W$12,G,I;D	I,I;A	K,(L)(I);W$8,G,I;D	I,I;A	g,(L)(I);J$8,H,I;D	I,I;A(L)(I),H;N	H,a2;C	g,H;Q	a3;a2:
C	F,m+0(FP)
A	G,68a;W$12,G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn18716(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;C	F,H;C	G,F;A	68a,G;a3:A	G,80(F);C	H,F
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17595(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+768(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a4;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C$27910572,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a0;N	F,a2;C	K,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9134044,H;C$191,K;C$8429306,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C$14,H;C$524302,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(K),H;J$24,F,K;D	K,K
A	l0+8(FP),G
A	G,(H)(K)
A F,r0+16(FP)
R(T)
a3:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn1760(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$24,H,G;D	G,G;C	G,72a;A(K)(G),G;J$16,H,I;D	I,I;A(K)(I),K;At	K,K;y$30,K,$1,K;W	K,G,K;AY$4,K,K;J$128,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,68a;C	32(K),I;C	I,80a;C	F,H;C$80,G;C	K,F;C	g,K;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	68a,I;J$72,I,L;D	L,L;C$27974576,O;C	80a,Y;A	O,(Y)(L);J$80,I,H;A	H,64a
C	m+0(FP),F
A	l0+8(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),I
A	40(I),L;N	L,a3;C	32(I),H;A	68a,K;J$104,K,G;D	G,G;A	g,(H)(G);C	72a,G;A(H)(G),G;Z	G,a4
A	l0+8(FP),I
J$19,I,L;D	L,L;d(H)(L),L;AL$1,L,a0;J$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:J$32,I,L;Q	a2;a1:C	·_consts(SB),O;A(H)(O),O;J	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;d(H)(I),I;J$112,K,K;J	G<<4,L,O;P$1,I;n	ab;z$3,G,I;N	I,a9;Q	a5;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:A	64a,F
A F,r0+16(FP)
R(T)
a5:W$1,G,G;z$268435455,G,G;P$3,G;AA	a7;Q	a4;a6:J$64,K,K;C	G,L;a7:J$8,L,G;D	G,G;C(H)(G),G;J$8,K,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	K,I;C	G,(H)(I);J$24,L,G;D	G,G;C(H)(G),G;J$24,K,I;D	I,I;C	G,(H)(I);J$16,L,G;D	G,G;C(H)(G),G;J$16,K,I;D	I,I;C	G,(H)(I);J$40,L,G;D	G,G;C(H)(G),G;J$40,K,I;D	I,I;C	G,(H)(I);J$32,L,G;D	G,G;C(H)(G),G;J$32,K,I;D	I,I;C	G,(H)(I);J$48,L,G;D	G,G;C(H)(G),G;J$48,K,I;D	I,I;C	G,(H)(I);J$56,L,G;D	G,G;C(H)(G),G;J$56,K,I;D	I,I;C	G,(H)(I);J$64,L,G;P	G,O;n	a6;Q	a4;a8:W$1,I,I;a9:J$8,L,Y;D	Y,Y;C(H)(Y),Y;J$8,K,f;D	f,f;C	Y,(H)(f);D	L,Y;C(H)(Y),Y;D	K,f;C	Y,(H)(f);J$16,K,K;J$16,L,L;P$1,I;n	a8;Q	a5;aa:J$16,K,K;C	G,L;ab:J$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;J$8,L,Y;D	Y,Y;A(H)(Y),Y;J$8,K,f;D	f,f;A	Y,(H)(f);J$4,K,f;D	f,f;A	G,(H)(f);D	K,G;A	I,(H)(G);AU$65280,Y;r	ac;D	I,G;A(H)(G),I;J$1,I,I;A	I,(H)(G);ac:J$12,L,G;D	G,G;A(H)(G),G;J$12,K,I;D	I,I;A	G,(H)(I);J$16,L,G;P	G,O;n	aa;Q	a4

TEXT ·Fn17608(SB),$80-8
E
C m+0(FP),F
k(F),AC;C F,8a;M ·gcasmFwdFn19023(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;C	32(H),K;C	·_consts+776(SB),G;A	F,(K)(G);Z	F,a0;C$1,F;Q	a3;a0:C	H,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9132328,H;C$68,K;C$8809563,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$14,H;C$524303,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),O;Z	O,a2;a1:
R(T)
a2:C	32(L),K;C	g,F;a3:C	·_consts+784(SB),H;A	F,(K)(H)
R(T)

TEXT ·Fn17664(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),L;Z	K,a0
A	G,l2+16(FP)
J$40,H,G;D	G,G;A(L)(G),G;C	K,H;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;Z	F,a7;C	32(G),L;C	G,F
A	l0+8(FP),H
A	l2+16(FP),G
A	l3+20(FP),I
a0:Z	G,a1;J$68,H,I;D	I,I;A(L)(I),K;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;Z	F,a6;C	32(G),L;C	G,F
A	l0+8(FP),H
A	l3+20(FP),I
a1:Z	I,a4;J$72,H,G;D	G,G;A(L)(G),K;C	I,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+32(FP)
R(T)
a3:Z	F,a5;a4:C$1,F
A F,r0+32(FP)
R(T)
a5:C	g,F
A F,r0+32(FP)
R(T)
a6:C	g,F
A F,r0+32(FP)
R(T)
a7:C	g,F
A F,r0+32(FP)
R(T)

TEXT ·Fn17684(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),K;J$40,H,G;D	G,G;A(K)(G),K;A	K,96a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn17286(SB)
C	m+0(FP),F
A	40(F),K;N	K,a6
A	l4+24(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn17288(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a6;N	F,a0;C	32(K),H;C	g,K;Q	a2;a0:A	F,100a;C	F,H;A	96a,G
A	l4+24(FP),I
C	K,F
A	l3+20(FP),K
C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17658(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a6;N	F,a1;C	32(L),H;C	g,K;Q	a2;a1:C	L,F
A	l1+12(FP),H
A	l2+16(FP),K
A	100a,G;A	96a,I
A	l4+24(FP),L
C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn17657(SB);A 40a,F
C	m+0(FP),O
A	40(O),Y;N	Y,a6;C	32(O),H;P$0,F;AB	NE,K;a2:
A	l4+24(FP),F
Z	F,a7;J$36,F,G;D	G,G;A(H)(G),I;N	I,a5;J$24,F,G;D	G,G;A(H)(G),I;W$1,I,I;A	I,(H)(G);J$32,F,G;D	G,G;A(H)(G),L;J$20,F,O;D	O,O;A(H)(O),O;J	I<<2,O,I;D	I,I;A(H)(I),I;P	L,I;AA	a8;J$12,F,O;D	O,O;A(H)(O),Y;J	I,Y,f;W	L,f,f;A	f,(H)(O);W$1,Y,O;z$15,O,O;W	I,L,Y;AL$0,Y,a4;W$1,Y,Y;Z	O,a3;W$1,O,O;Q	a4;a3:J$4,F,f;D	f,f;A(H)(f),j;J$320,j,j;D	j,j;A(H)(j),j;A	j,(H)(f);C$15,O;a4:J$1,I,f;P	f,L;n	aa;Q	a8;a5:W$1,I,I;A	I,(H)(G);Q	a7;a6:C	g,F
A F,r0+32(FP)
R(T)
a7:C	K,F
A F,r0+32(FP)
R(T)
a8:J$40,F,L;D	L,L;A	g,(H)(L);A	I,(H)(G);Q	a7;a9:W$2,Y,Y;C	L,O;aa:N	O,ab;J$4,F,L;D	L,L;A(H)(L),O;J$320,O,O;D	O,O;A(H)(O),O;A	O,(H)(L);C$15,L;Q	ac;ab:W$1,O,L;ac:Z	L,ad;W$1,L,L;Q	ae;ad:J$4,F,O;D	O,O;A(H)(O),f;J$320,f,f;D	f,f;A(H)(f),f;A	f,(H)(O);C$15,L;ae:P$2,Y;n	a9;Q	a8

TEXT ·Fn17730(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$8,H,G;D	G,G;A(I)(G),G;D	G,G;A(I)(G),G;J$168,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a4;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a2;P$1,F;n	a1;C	32(K),H
A	l0+8(FP),G
J$52,G,G;D	G,G;A(H)(G),I;J$1,I,I;A	I,(H)(G);a1:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn17756(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;A	96(F),L;W	L,I,L;C	32(F),O;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:W$32,I,I;A	I,80(F);Z	H,a3
C	F,m+0(FP)
D	H,I;A(O)(I),I;J$48,I,I;D	I,I;A(O)(I),I;Z	I,a1;s	56(F),(G,L);q	L,I;AA	a6;J	I<<4,G,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5
A	H,l0+8(FP)
C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C$9134136,K;C$780,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a4;a2:
R(T)
a3:C	F,I;a4:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn17784(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),G;J$4,G,G;D	G,G;A(K)(G),G;P$407,G;r	a0;C	g,H;Q	a4;a0:J$44,H,G;D	G,G;A(K)(G),G;N	G,a1;C	g,H;Q	a4;a1:J$48,H,G;D	G,G;A(K)(G),G;N	G,a2;C	g,H;Q	a4;a2:J$52,H,G;D	G,G;A(K)(G),G;Z	G,a5;J$56,H,G;D	G,G;A(K)(G),G;N	G,a3;C	g,H;Q	a4;a3:J$60,H,H;D	H,H;A(K)(H),H;P$0,H;C$683,H;t	EQ,H,g,H;a4:C	H,F
A F,r0+16(FP)
R(T)
a5:C$682,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17808(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),Y;D	L,f;A(Y)(f),f;J$52,f,f;D	f,f;A(Y)(f),Y;Z	Y,a0;s	56(F),(f,j);q	j,Y;AA	a4;J	Y<<4,f,Y;s(Y),(Y,u);C	Ty11(SB),f;q	f,Y;n	a3;C(u),Y;C	L,O;C	I,L;C	G,I;C	K,G;C	H,K;C	g,H;M(Y)
C	m+0(FP),Y
A	40(Y),Y;N	Y,a1
A F,r0+32(FP)
R(T)
a0:C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9130372,H;C$47,K;C$8410925,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$16,H;C$152,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a2;a1:C	g,F
A F,r0+32(FP)
R(T)
a2:C$-1,F
A F,r0+32(FP)
R(T)
a3:C	Y,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn17827(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$40,H,I;D	I,I;A(G)(I),H;J$40,K,I;D	I,I;A(G)(I),K;C F,8a;X(H,K),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a5;a0:C	32(G),I
A	l0+8(FP),L
J$68,L,L;D	L,L;A(I)(L),H
A	l1+12(FP),L
J$68,L,L;D	L,L;A(I)(L),K;C	G,F;C F,8a;X(H,K),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a1;C	g,F;Q	a5;a1:C	32(G),I
A	l0+8(FP),L
J$72,L,L;D	L,L;A(I)(L),H
A	l1+12(FP),L
J$72,L,L;D	L,L;A(I)(L),K;C	G,F;C F,8a;X(H,K),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:N	F,a4;C	g,F;Q	a5;a4:C	32(G),H
A	l1+12(FP),K
J$76,K,K;D	K,K;A(H)(K),K
A	l0+8(FP),G
J$76,G,G;D	G,G;A	K,(H)(G);C$1,F;a5:
A F,r0+16(FP)
R(T)

TEXT ·Fn17851(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;J$40,H,L;D	L,L;C	L,64a;A(I)(L),L;J$8,L,L;D	L,L;A(I)(L),H;C$9130532,K;C$79,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I;C	64a,L;A(I)(L),H;C$9130532,K;C$80,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	32(I),H
A	l0+8(FP),K
J$28,K,G;D	G,G;A	g,(H)(G);J$20,K,K;D	K,K;A	g,(H)(K);C	64a,K;A	g,(H)(K);C$1,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17855(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn17250(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;Z	F,a3;A	F,68a;C	G,F;C$8,H;C$9125165,K;C$25,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;N	F,a2;C	I,F;C	g,H;C$9125165,K;C$28,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;J$4,F,K;D	K,K;A	68a,G;A	G,(H)(K);D	F,K;C$1,G;A	G,(H)(K)
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17856(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn17258(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;Z	F,a3;A	F,68a;C	G,F;C$8,H;C$9125165,K;C$25,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;N	F,a2;C	I,F;C	g,H;C$9125165,K;C$28,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;J$4,F,K;D	K,K;A	68a,G;A	G,(H)(K);D	F,K;C$1,G;A	G,(H)(K)
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn17907(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a2
A	H,l0+8(FP)
C	32(F),G;J$12,H,I;D	I,I;A(G)(I),I;Z	I,a0;J$24,I,L;D	L,L;C$11276,O;A	O,(G)(L);a0:
C	F,m+0(FP)
C	I,H;C$11281,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I
A	l0+8(FP),L
J$4,L,L;D	L,L;A(I)(L),H;C$9118660,K;C$210,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),L
J$16,L,L;D	L,L;A(I)(L),H;C$9118660,K;C$211,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),H
C$9118660,K;C$212,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a2;a1:
R(T)
a2:
R(T)

TEXT ·Fn17913(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C F,8a;M ·gcasmFwdFn17910(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a4;Z	F,a0;C	32(H),G;C	·_consts+792(SB),I;A(G)(I),I;D	I,I;A(G)(I),I;P$1,I;n	a1
A	l0+8(FP),I
D	I,L;A(G)(L),L;N	L,a3;Q	a1;a0:
R(T)
a1:
R(T)
a2:C	F,H;a3:A	I,68a;C	·_consts+800(SB),L;A(G)(L),G;C	H,F;C	G,H;C	I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn18714(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a4;C	32(F),G;A	68a,I;J$8,I,I;D	I,L;A(G)(L),L;N	L,a2;Q	a1;a4:
R(T)

TEXT ·Fn17952(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),I;J$16,H,L;D	L,L;A(I)(L),O;W$1,O,Y;A	Y,(I)(L);P$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$4,H,L;D	L,L;A(I)(L),H;C$9124327,K;C$454,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K
A	l0+8(FP),G
J$12,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C$9124327,K;C$457,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn17968(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;N	H,a0;C	g,F;Q	a4;a0:C	32(F),K;J$40,H,G;D	G,G;A(K)(G),I;N	I,a1;C	g,F;Q	a4;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,80a;A	I,76a;J$20,I,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18030(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;A	76a,H;C$8512,K;C$9133106,G;C$102,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),L
A	40(L),O;Z	O,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	32(L),H;C	80a,K;A	g,(H)(K)
A	l0+8(FP),K
J$20,K,K;D	K,K;A	g,(H)(K);C$1,F;a4:
A F,r0+16(FP)
R(T)

TEXT ·Fn17971(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;A	80(F),G;A	G,64a;W$16,G,G;A	G,80(F);J$40,H,G;D	G,G;A(K)(G),H;A	H,68a;C F,8a;A H,16a;M ·gcasmFwdFn18084(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1
A	l2+16(FP),I
P	I,F;Aa	a0;C	K,I;C	g,H;A	64a,K;Q	a3;a0:A	64a,I;W$4,I,G;C	K,F;A	68a,H
A	l1+12(FP),K
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17994(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	32(I),H;A	64a,K;W$4,K,G;D	G,G;A(H)(G),H;P$0,F;C$-1,G;t	LE,G,H,H;a3:A	K,80(I);C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn18004(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a9;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,G;C	g,F;Q	a5;a1:J$96,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,G;C	g,F;Q	a5;a2:J$36,H,I;D	I,I;A(L)(I),I;N	I,a3;C	g,I;Q	a4;a3:J$108,I,I;D	I,I;A(L)(I),I;a4:s	56(F),(L,O);q	O,G;AA	a8;J	G<<4,L,G;s(G),(G,u);C	Ty4(SB),H;q	H,G;n	a7
C	F,m+0(FP)
C(u),G;C	g,H;C	I,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a6;a5:A	80(G),H;J$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(T)
a6:C	g,F
A F,r0+16(FP)
R(T)
a7:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a8:M	Tbnd(SB);a9:AD$0;Q	a9

TEXT ·Fn18006(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a9;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,G;C	g,F;Q	a5;a1:J$100,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,G;C	g,F;Q	a5;a2:J$36,H,I;D	I,I;A(L)(I),I;N	I,a3;C	g,I;Q	a4;a3:J$108,I,I;D	I,I;A(L)(I),I;a4:s	56(F),(L,O);q	O,G;AA	a8;J	G<<4,L,G;s(G),(G,u);C	Ty4(SB),H;q	H,G;n	a7
C	F,m+0(FP)
C(u),G;C	g,H;C	I,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a6;a5:A	80(G),H;J$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(T)
a6:C	g,F
A F,r0+16(FP)
R(T)
a7:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a8:M	Tbnd(SB);a9:AD$0;Q	a9

TEXT ·Fn18047(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;D	H,O;A(L)(O),O;J$17,O,Y;D	Y,Y;d(L)(Y),Y;AZ$1,Y,a3
A	K,l1+12(FP)
J$36,O,G;D	G,G;A(L)(G),G;N	G,a0;C	g,G;Q	a1;a0:J$40,G,G;D	G,G;A(L)(G),G;a1:A	G,68a;C F,8a;A H,16a;M ·gcasmFwdFn18078(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a4;P$0,F;Aa	a2;A	68a,H;C	F,G;C	g,I;C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn19278(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a4;P$0,F;AB	GT,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,G;C	K,I;C$6,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18045(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a5;a4:C	g,F
A F,r0+16(FP)
R(T)
a5:
A F,r0+16(FP)
R(T)

TEXT ·Fn18072(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	H,a4
C	F,m+0(FP)
C	32(F),L;J$36,H,O;D	O,O;A(L)(O),O;N	O,a1;J$28,H,O;D	O,O;A(L)(O),O;N	O,a0
A	K,l1+12(FP)
D	H,K;A(L)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn19057(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2
A	l1+12(FP),K
C	F,O
C	m+0(FP),F
a0:C	g,H;C	O,G;C	K,I;C	g,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18058(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a2
A F,r0+16(FP)
R(T)
a1:J$24,H,Y;D	Y,Y;A(L)(Y),L;C	O,H;C	g,G;C	K,I;C	L,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18058(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn18170(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),G;D	H,I;A(G)(I),H;Z	H,a3;J$4,H,I;D	I,I;A(G)(I),L;J$16,H,O;D	O,O;d(G)(O),Y;W$1,L,f;AL$2,Y,a1;J$8,H,Y;D	Y,Y;A(G)(Y),Y;P$0,Y;Aa	a0;D	H,j;A(G)(j),j;C	g,U;C	g,S;Q	ap;a0:C	g,Y;Q	an;a1:N	L,a2;C	g,L;Q	a4;a2:D	H,L;A(G)(L),L;J	f<<2,L,L;D	L,L;A(G)(L),L;y$16,L,$16,Y;P$0,Y;C$16,j;t	NE,j,g,U;t	NE,Y,L,Y;y$8,Y,$24,S;P$0,S;C$8,V;t	NE,V,g,c;t	NE,S,Y,Y;y$4,Y,$28,S;P$0,S;C$4,l;t	NE,l,g,v;t	NE,S,Y,Y;y$2,Y,$30,S;P$0,S;C$2,AJ;t	NE,AJ,g,AN;t	NE,S,Y,Y;P$0,L;AB	NE,L;AE	f<<5,L,L;AE	U,L,L;AE	c,L,L;AE	v,L,L;AE	AN,L,L;P$1,Y;AB	HI,Y;J	Y,L,L;Q	a4;a3:C$-1,F
A F,r0+24(FP)
R(T)
a4:z$7,L,L;A	L,68a;Z	K,ad;C	I,88a;C	O,80a;N	L,a5;D	K,Y;k	g,(G)(Y);J$1,K,K;a5:
C	F,m+0(FP)
A	H,64a;A	K,76a;C F,8a;A H,16a;M ·gcasmFwdFn17304(SB);A 24a,F;A	F,72a
C	m+0(FP),K
C	32(K),K;C	K,96a;J$7,F,F;C$8,H;Z H,gcasmdivs368;AQ$1,H;r gcasmdivs368;As H,F,F;B gcasmdivd368;gcasmdivs368:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd368:A	64a,K;J$8,K,G;D	G,G;C	96a,I;A(I)(G),G;N	G,a8;A	72a,L;J$14,L,L;P$15,L;AA	a6;C	88a,L;Q	ac;a6:N	F,a7;C	88a,L;Q	ac;a7:A	76a,H;C	g,K;C	F,G
C	m+0(FP),F
C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	64a,K;C	96a,I;C	88a,L;Q	ac;a8:A	72a,L;J$14,L,L;P$15,L;AA	a9;C	88a,L;Q	ac;a9:C	88a,L;A(I)(L),O;C	g,Y;W	O<<2,Y,O;A	76a,f;C	g,H;Q	ab;aa:W	G<<2,Y,S;J$1,S,S;D	S,S;z$255,U,U;J	S>>31,Y,Y;W$1,F,F;J$1,O,O;P	j,U;AB	LO,H;ab:D	K,j;A(I)(j),j;z$-4,Y,U;J	j,U,j;D	j,j;A(I)(j),j;A	O,U;D	j,j;SBFIZ$3,Y,$29,S;z$31,S,S;AS	S,j,j;z	U->31,j,j;z$255,j,j;J	H,j,U;J	F,f,S;W$1,S,S;D	S,S;k	U,(I)(S);P$1,F;n	aa;ac:C	K,H;C	L,I;A	68a,L;C	80a,O;C	96a,G;ad:A(G)(I),K;d(G)(O),I;W$1,K,O;AL$2,I,af;J$8,H,I;D	I,I;A(G)(I),I;P$0,I;Aa	ae;D	H,Y;A(G)(Y),Y;C	g,F;C	g,H;Q	ak;ae:C	g,F;Q	ai;af:N	K,ag;C	g,K;Q	ah;ag:D	H,K;A(G)(K),K;J	O<<2,K,K;D	K,K;A(G)(K),K;y$16,K,$16,G;P$0,G;C$16,I;t	NE,I,g,I;t	NE,G,K,G;y$8,G,$24,Y;P$0,Y;C$8,H;t	NE,H,g,f;t	NE,Y,G,G;y$4,G,$28,Y;P$0,Y;C$4,j;t	NE,j,g,j;t	NE,Y,G,G;y$2,G,$30,Y;P$0,Y;C$2,U;t	NE,U,g,U;t	NE,Y,G,G;P$0,K;AB	NE,K;AE	O<<5,K,K;AE	K,I,K;AE	f,K,K;AE	j,K,K;AE	U,K,K;P$1,G;AB	HI,G;J	G,K,K;ah:J$7,K,F;C$8,H;Z H,gcasmdivs880;AQ$1,H;r gcasmdivs880;As H,F,F;B gcasmdivd880;gcasmdivs880:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd880:A	68a,K;P$0,K;AB	EQ,K;J	F,K,F
A F,r0+24(FP)
R(T)
ai:P$0,K;t	NE,F,g,K;Q	ah;aj:W$1,I,I;J$4,Y,Y;W$1,O,O;C	S,F;C	f,H;ak:D	Y,f;A(G)(f),f;y$16,f,$16,j;P$0,O;C$-1,U;t	NE,F,U,S;P$0,j;t	NE,j,f,V;y$8,V,$24,c;P$0,c;t	NE,c,V,V;y$4,V,$28,l;P$0,l;t	NE,l,V,V;y$2,V,$30,v;P$0,v;t	NE,v,V,V;P$0,j;Z	O,al;C	g,f;Q	am;al:C$16,j;t	NE,j,g,AJ;P$0,c;C$8,c;t	NE,c,g,AN;P$0,l;C$4,l;t	NE,l,g,AV;P$0,v;C$2,v;t	NE,v,g,Ac;P$0,f;AB	NE,f;AE	f,AJ,f;AE	AN,f,f;AE	AV,f,f;AE	Ac,f,f;P$1,V;AB	HI,V;J	V,f,f;am:At	S,j;z$32,j,j;J	H,j,j;J	j,f,f;P$1,I;n	aj;C	f,F;Q	ai;an:P$0,L;t	NE,Y,g,L;Q	a4;ao:W$1,Y,Y;J$4,j,j;W$1,f,f;ap:D	j,V;A(G)(V),V;y$16,V,$16,c;P$0,f;C$-1,l;t	NE,U,l,U;P$0,c;t	NE,c,V,v;y$8,v,$24,AJ;P$0,AJ;t	NE,AJ,v,v;y$4,v,$28,AN;P$0,AN;t	NE,AN,v,v;y$2,v,$30,AV;P$0,AV;t	NE,AV,v,v;P$0,c;Z	f,aq;C	g,V;Q	ar;aq:C$16,c;t	NE,c,g,Ac;P$0,AJ;C$8,AJ;t	NE,AJ,g,AO;P$0,AN;C$4,AN;t	NE,AN,g,AP;P$0,AV;C$2,AV;t	NE,AV,g,AT;P$0,V;AB	NE,V;AE	V,Ac,V;AE	AO,V,V;AE	AP,V,V;AE	AT,V,V;P$1,v;AB	HI,v;J	v,V,V;ar:At	U,c;z$32,c,c;J	S,c,S;J	S,V,S;P$1,Y;n	ao;C	S,Y;Q	an

TEXT ·Fn18211(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$12,K,L;D	L,L;A(I)(L),L;N	L,a0;C	g,G;Q	a1;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	L,H;C$135,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn18184(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;Z	F,a3;C	32(G),I
A	l0+8(FP),H
A	l1+12(FP),K
C	F,G
C	m+0(FP),F
a1:A	G,68a;D	K,L;A(I)(L),K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a4;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn18147(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F;a4:
A F,r0+16(FP)
R(T)

TEXT ·Fn18216(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$12,H,L;D	L,L;A(G)(L),L;N	L,a0;C$-1,H;Q	a1;a0:
C	F,m+0(FP)
A	I,68a;W$8,I,O;D	O,O;A	L,(G)(O);W$4,I,O;D	O,O;A	L,(G)(O);W$8,I,H;C	g,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn17707(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;P$0,F;t	GT,F,g,H;C	G,F;A	68a,I;a1:A	I,80(F);C	H,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn18294(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$12,K,I;D	I,I;A(G)(I),I;Z	I,a2
A	H,l0+8(FP)
C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn17727(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;N	F,a0;C	g,F;Q	a1;a0:A	F,68a
A	l0+8(FP),H
C	F,G;C	K,F;C$408,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a1;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17726(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3;C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:D	K,I;A(G)(I),K;C F,8a;X(H,K),16a;M ·gcasmFwdFn18567(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a4;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:
A F,r0+16(FP)
R(T)

TEXT ·Fn18370(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$12,K,L;D	L,L;A(I)(L),L;N	L,a0;C	g,G;Q	a1;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	L,H;C$135,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn18348(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;Z	F,a3;C	32(G),I
A	l0+8(FP),H
A	l1+12(FP),K
C	F,G
C	m+0(FP),F
a1:A	G,68a;D	K,L;A(I)(L),K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a4;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn18343(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F;a4:
A F,r0+16(FP)
R(T)

TEXT ·Fn18385(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
k(F),AC;Z	L,a4;C	32(F),F;Z	H,a0;D	L,O;A(F)(O),O;D	H,H;A	O,(F)(H);a0:Z	K,a1;J$4,L,H;D	H,H;A(F)(H),H;D	K,K;A	H,(F)(K);a1:Z	G,a2;J$8,L,H;D	H,H;A(F)(H),H;D	G,K;A	H,(F)(K);a2:Z	I,a3;J$12,L,H;D	H,H;A(F)(H),H;D	I,K;A	H,(F)(K);a3:
R(T)
a4:
R(T)

TEXT ·Fn18395(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),I;J$16,H,L;D	L,L;A(I)(L),O;W$1,O,Y;A	Y,(I)(L);P$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$4,H,L;D	L,L;A(I)(L),H;C$9132003,K;C$170,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K
A	l0+8(FP),G
J$12,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C$9132003,K;C$173,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn18407(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),I;J$16,H,L;D	L,L;A(I)(L),O;W$1,O,Y;A	Y,(I)(L);P$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$8,H,L;D	L,L;A(I)(L),H;C$9129057,K;C$40,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K
A	l0+8(FP),G
D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C$9129057,K;C$43,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn18412(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),I;J$16,H,L;D	L,L;A(I)(L),O;W$1,O,Y;A	Y,(I)(L);P$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$4,H,L;D	L,L;A(I)(L),H;C$9126581,K;C$443,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K
A	l0+8(FP),G
J$12,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C$9126581,K;C$446,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn18433(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),I;J$24,H,L;D	L,L;A(I)(L),O;W$1,O,Y;A	Y,(I)(L);P$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$12,H,L;D	L,L;A(I)(L),H;C$9128906,K;C$312,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K
A	l0+8(FP),G
J$20,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C$9128906,K;C$315,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn18440(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a8;a0:C	32(F),L;W$32,I,I;A	I,80(F);J$20,H,I;D	I,I;A(L)(I),I;N	I,a1;C	g,I;Q	a2;a1:J$108,I,I;D	I,I;A(L)(I),I;a2:J$56,H,O;D	O,O;A(L)(O),L;N	L,a3;C	g,H;Q	a4;a3:s	56(F),(O,Y);q	Y,L;AA	a7;J	L<<4,O,L;s(L),(L,u);C	Ty7(SB),H;q	H,L;n	a6
C	F,m+0(FP)
C(u),L;C	I,H;C	g,G;M(L)
C	m+0(FP),I
A	40(I),L;N	L,a5;C	F,H;C	I,F;a4:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a5:C	g,F
A F,r0+16(FP)
R(T)
a6:C	L,F;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn18470(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),I;J$16,H,L;D	L,L;A(I)(L),O;W$1,O,Y;A	Y,(I)(L);P$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$8,H,L;D	L,L;A(I)(L),H;C$9129105,K;C$39,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K
A	l0+8(FP),G
D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C$9129105,K;C$42,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn18499(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18495(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a5;P$0,F;AW	a0;C	F,H;Q	a4;a0:
A	l0+8(FP),H
P$2,H;r	a1;P$5,H;n	a3;a1:C	32(I),H
A	l2+16(FP),K
J$4,K,G;D	G,G;A(H)(G),G;P$1,G;n	a2;J$24,K,G;D	G,G;A(H)(G),G;J$28,K,K;D	K,K;A(H)(K),K;D	G,G;A	K,(H)(G);a2:AB	EQ,H;Q	a4;a3:C	g,H;a4:C	H,F
A F,r0+24(FP)
R(T)
a5:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn18583(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),K;P$28,K;r	a0;P$920,K;n	a1;a0:C F,8a;A H,16a;M ·gcasmFwdFn18580(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;N	K,a2
A F,r0+16(FP)
R(T)
a1:C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9133819,H;C$947,K;C$8481654,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C$6,H;C$128,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn18644(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),I;J$16,H,L;D	L,L;A(I)(L),O;W$1,O,Y;A	Y,(I)(L);P$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$4,H,L;D	L,L;A(I)(L),H;C$9131334,K;C$464,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K
A	l0+8(FP),G
J$12,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C$9131334,K;C$467,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn18657(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),I;J$16,H,L;D	L,L;A(I)(L),O;W$1,O,Y;A	Y,(I)(L);P$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$4,H,L;D	L,L;A(I)(L),H;C$9128879,K;C$169,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K
A	l0+8(FP),G
J$12,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C$9128879,K;C$172,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn18667(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;J$40,H,K;D	K,K;C	g,(F)(K);J$32,H,G;D	G,G;C	g,(F)(G);J$24,H,I;D	I,I;C	g,(F)(I);J$48,H,L;D	L,L;C	g,(F)(L);J$16,H,L;D	L,L;C	g,(F)(L);J$8,H,L;D	L,L;C	g,(F)(L);D	H,H;C	g,(F)(H);C$3,H;A	H,(F)(K);C$-1,H;A	H,(F)(G);A	H,(F)(I)
R(T)

TEXT ·Fn18736(SB),$64-12
E
C m+0(FP),F
k(F),AC;C$28161076,H;C$11602,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn19032(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,H;Q	a4;a0:C	32(G),I;C	·_consts+808(SB),L;A(I)(L),I;N	I,a1;C	g,H;Q	a4;a1:C	G,F;C$28161084,H;C$11603,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn19032(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a3;a2:C	g,F
A F,r0+8(FP)
R(T)
a3:C	32(G),H;C	·_consts+816(SB),K;A(H)(K),H;P$0,H;C$28160908,H;t	NE,H,g,H;P$0,F;t	NE,H,g,H;a4:C	H,F
A F,r0+8(FP)
R(T)

TEXT ·Fn18770(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;N	H,a0;C	g,H;Q	a8;a0:P$0,K;AW	a1;C	g,H;Q	a8;a1:C	32(F),G;J$8,H,I;D	I,I;A(G)(I),I;D	I,I;A(G)(I),I;P$1,I;n	a7;J$12,H,H;D	H,H;A(G)(H),H;N	H,a2;C	g,H;Q	a4;a2:W$1,K,K;D	H,I;A(G)(I),I;P	K,I;AW	a3;C	g,H;Q	a4;a3:J$4,H,H;D	H,H;A(G)(H),H;J	K<<2,H,H;D	H,H;A(G)(H),H;a4:Z	H,a6;D	H,K;A(G)(K),K;P$0,K;AW	a5;C	g,H;Q	a8;a5:J$4,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;Q	a8;a6:C	g,H;Q	a8;a7:C	g,H;a8:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn18790(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,H;A(G)(H),H;D	K,K;A(G)(K),K;P	H,K;n	a0;C	g,H;Q	a2;a0:Z	H,a4;Z	K,a3;J$8,H,H;D	H,H;A(G)(H),H;J$8,K,K;D	K,K;A(G)(K),K;P	H,K;n	a1;C	g,H;Q	a2;a1:C$-1,H;C$1,K;t	LT,H,K,H;a2:C	H,F
A F,r0+16(FP)
R(T)
a3:C$-1,F
A F,r0+16(FP)
R(T)
a4:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn18829(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a5;a0:
C	F,m+0(FP)
C	32(F),L;W$32,I,I;A	I,80(F);C	·_consts+824(SB),I;A(L)(I),I;C$11645,L;P	L,I;r	a1;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a3;C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;Z	L,a2
R(T)
a1:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),I
a2:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:Q	a5

TEXT ·Fn18852(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;Q	a1;a0:J$1,H,H;J$1,K,K;a1:D	H,I;k(G)(I),L;W$65,L,O;D	K,Y;k(G)(Y),Y;W$65,Y,f;AR$32,L,j;AR$32,Y,U;P$26,O;t	LO,j,L,L;P$26,f;t	LO,U,Y,O;P	L,O;n	a2;d(G)(I),I;N	I,a0;C	L,F;Q	a3;a2:C	L,F;C	O,L;a3:W	L,F,F
A F,r0+16(FP)
R(T)

TEXT ·Fn18864(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	K,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;D	H,L;A	K,(I)(L);J$4,H,L;D	L,L;C	g,(I)(L);J$12,H,L;D	L,L;C$-4294967296,O;C	O,(I)(L);J$24,H,L;D	L,L;d(I)(L),O;z$254,O,O;k	O,(I)(L);C$20,H;C$9122434,K;C$110,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a0;C	g,F
A F,r0+16(FP)
R(T)
a0:C	32(I),H
A	l0+8(FP),K
J$20,K,K;D	K,K;A	F,(H)(K);P$0,F;AB	NE,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn18865(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;D	H,L;A	g,(I)(L);J$4,H,L;D	L,L;C	g,(I)(L);J$12,H,L;D	L,L;A	g,(I)(L);J$24,H,L;D	L,L;d(I)(L),O;z$254,O,O;k	O,(I)(L);J$16,H,L;D	L,L;C$-1,O;A	O,(I)(L);C$20,H;C$9122434,K;C$110,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a0;C	g,F
A F,r0+16(FP)
R(T)
a0:C	32(I),H
A	l0+8(FP),K
J$20,K,K;D	K,K;A	F,(H)(K);P$0,F;AB	NE,F
A F,r0+16(FP)
R(T)

TEXT ·Fn18869(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;J$20,H,L;D	L,L;A(I)(L),I;N	I,a0;C	g,F;Q	a2;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	L,64a;C$20,H;C$9122434,K;C$380,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a1;C	g,F;Q	a2;a1:C	32(I),H;J$4,F,K;D	K,K;C	g,(H)(K);C	64a,K;A(H)(K),G;D	F,I;A	G,(H)(I);A	F,(H)(K)
A	l0+8(FP),K
J$12,K,K;D	K,K;A(H)(K),K;J$12,F,G;D	G,G;A	K,(H)(G);C$1,F;a2:
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn18915(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;P$0,K;t	NE,H,g,G;N	G,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9123201,H;C$1443,K;C$8847500,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$15,H;C$786690,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+16(FP)
R(T)
a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	32(F),G;J$16,H,I;D	I,I;A	g,(G)(I);C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
A	l0+8(FP),H
A	l1+12(FP),K
C	F,G;C$4,I
C	m+0(FP),F
C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18916(SB);A 32a,F
C	m+0(FP),K
A	40(K),K;Z	K,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn18917(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;P$0,K;t	NE,H,g,L;N	L,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9123201,H;C$1454,K;C$8846928,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$15,H;C$786690,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+24(FP)
R(T)
a0:C	32(F),L;J$16,H,O;D	O,O;A	g,(L)(O);C$5,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18916(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:
A F,r0+24(FP)
R(T)

TEXT ·Fn19069(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,H;A(G)(H),H;J$12,H,I;D	I,I;A(G)(I),I;D	K,K;A(G)(K),K;AY$3,K,K;J	K<<1,K,K;C	·_consts+832(SB),L;J	K,L,L;D	L,L;A(G)(L),L;W	L,I,L;N	L,a1;Z	I,a0;J$16,H,H;D	H,H;C	·_consts+840(SB),L;J	K,L,K;D	K,K;A(G)(H),H;A(G)(K),K;Q	a3;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	L,F
A F,r0+16(FP)
R(T)
a2:W$1,I,I;J$1,H,H;J$1,K,K;a3:D	H,L;d(G)(L),L;D	K,O;d(G)(O),O;P	L,O;n	a4;P$1,I;n	a2;C	g,H;Q	a5;a4:W	O,L,H;a5:C	H,L;Q	a1

TEXT ·Fn19172(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;N	H,a0;C	g,j;C	g,Y;Q	a2;a0:C	32(F),Y;D	H,f;A(Y)(f),f;N	f,a1;C	g,j;C	g,Y;Q	a2;a1:J$24,f,j;D	j,j;J$28,f,f;D	f,f;A(Y)(j),j;A(Y)(f),Y;a2:
C	F,m+0(FP)
C$24339304,I;C	j,L;C	Y,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn17079(SB);A 40a,F
C	m+0(FP),Y
A	40(Y),f;N	f,a3;Z	F,a5;A	F,100a;C	F,H;C	Y,F;C F,8a;A H,16a;M ·gcasmFwdFn19203(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a4;a3:C	g,F
A F,r0+24(FP)
R(T)
a4:A	100a,F;a5:
A F,r0+24(FP)
R(T)

TEXT ·Fn19223(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$4,H,I;D	I,I;A(G)(I),H;J$4,K,I;D	I,I;A(G)(I),K;C F,8a;X(H,K),16a;M ·gcasmFwdFn37990(SB);A 24a,F;Z	F,a0;C	F,H;Q	a3;a0:
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),K
D	K,K;A(H)(K),K;N	K,a1;C	g,H;Q	a3;a1:
A	l1+12(FP),G
D	G,G;A(H)(G),H;N	H,a2;C	g,H;Q	a3;a2:P	K,H;Az	LO,H;C$1,K;t	HI,K,H,H;a3:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn19262(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a1;C	32(F),I;J$16,H,L;D	L,L;A(I)(L),O;W$1,O,Y;A	Y,(I)(L);P$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$8,H,L;D	L,L;A(I)(L),H;C$9132492,K;C$73,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K
A	l0+8(FP),G
D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C$9132492,K;C$76,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn19326(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),K;D	I,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19065(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;P$912,F;r	a0;C	K,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9128779,H;C$639,K;C$8410701,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$4,H;C$155,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C$-1,F
A F,r0+32(FP)
R(T)
a0:C	K,F
A	l0+8(FP),H
C	g,K
A	l3+20(FP),G
A	l5+28(FP),I
C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn19308(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a2;a1:C	g,F
A F,r0+32(FP)
R(T)
a2:P$0,F;C$2,H;C$-1,K;t	GT,H,K,F
A F,r0+32(FP)
R(T)

TEXT ·Fn19334(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$12,K,L;D	L,L;A(I)(L),L;N	L,a0;C	g,G;Q	a1;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
C	L,H;C$135,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn19351(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;Z	F,a3;C	32(G),I
A	l0+8(FP),H
A	l1+12(FP),K
C	F,G
C	m+0(FP),F
a1:A	G,68a;D	K,L;A(I)(L),K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a4;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn19369(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F;a4:
A F,r0+16(FP)
R(T)

TEXT ·Fn19371(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$16,H,G;D	G,G;A(K)(G),G;J$4,G,I;D	I,I;A(K)(I),I;J$16,G,L;D	L,L;d(K)(L),L;W$1,I,O;AL$2,L,a1;J$8,G,L;D	L,L;A(K)(L),L;P$0,L;Aa	a0;D	G,G;A(K)(G),G;C	g,F;C	g,Y;Q	az;a0:C	g,F;Q	aw;a1:N	I,a2;C	g,G;Q	ab;a2:D	G,G;A(K)(G),G;J	O<<2,G,G;D	G,G;A(K)(G),G;y$16,G,$16,I;Z	I,a3;C$16,F;Q	a4;a3:C	g,F;a4:P$0,I;t	NE,I,G,I;y$8,I,$24,L;Z	L,a5;C$8,Y;Q	a6;a5:C	g,Y;a6:P$0,L;t	NE,L,I,I;y$4,I,$28,L;Z	L,a7;C$4,f;Q	a8;a7:C	g,f;a8:P$0,L;t	NE,L,I,I;y$2,I,$30,L;Z	L,a9;C$2,j;Q	aa;a9:C	g,j;aa:P$0,L;t	NE,L,I,I;P$0,G;AB	NE,G;AE	O<<5,G,G;AE	G,F,G;AE	G,Y,G;AE	G,f,G;AE	G,j,G;P$1,I;AB	HI,I;J	I,G,G;ab:J$8,H,I;D	I,I;A(K)(I),I;P$1,I;n	ai;J$72,H,H;D	H,H;A(K)(H),H;N	H,ac;C$-1,H;Q	ad;ac:D	H,H;A(K)(H),H;ad:P$0,H;Aa	ah;P$1024,G;AH	ae;C$2,L;Q	ag;ae:P$4096,G;AA	af;C$3,L;Q	ag;af:P$8192,G;C$4,I;C$5,L;t	LO,I,L,L;ag:J$2,H,H;P	H,L;AH	ai;C	g,H;Q	an;ah:C	g,H;Q	an;ai:W$2048,G,H;Ak$9,H,H;A	H,I;z$31,I,I;C$67115285,L;AS	I,L,I;P$26,H;AB	LS,L;z	I,L,I;AZ$0,I,al;C$687736,H;P	H,G;AW	ak;P$8,G;Aq	aj;D	G,H;C$181704,K;AI	H,K,I;C	g,F;Q	ap;aj:C	g,H;Q	am;ak:C$1200,H;Q	am;al:C	·_consts+848(SB),G;J	H<<1,G,H;D	H,H;w(K)(H),H;am:z$65535,H,H;an:C	H,F
A F,r0+16(FP)
R(T)
ao:C	O,I;C	L,F;ap:J$262144,F,L;AS$1,I,O;C$1048575,Y;q	Y,I;Ag	ao;AI	O,O,O;C$741455,Y;q	Y,I;C$131072,I;t	HI,I,g,I;C$19,Y;C$18,f;t	HI,Y,f,j;AS	j,O,O;AI	O,O,j;C$370727,U;q	U,O;C$65536,O;t	HI,O,g,O;t	HI,Y,f,S;AS	S,j,j;AI	j,j,S;AE	O,I,I;q	U,j;C$32768,O;t	HI,O,g,O;t	HI,Y,f,j;AS	j,S,j;AI	j,j,j;AE	I,O,I;C$137438953471,O;q	O,j;C$16384,U;t	HI,U,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;AE	I,U,I;q	O,j;C$8192,U;t	HI,U,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;AE	I,U,I;q	O,j;C$4096,U;t	HI,U,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;AE	I,U,I;AE	I,L,I;q	O,j;C$2048,L;t	HI,L,g,L;t	HI,Y,f,U;AS	U,j,j;AI	j,j,j;J	L,I,I;q	O,j;C$1024,L;t	HI,L,g,L;t	HI,Y,f,U;AS	U,j,j;AI	j,j,j;J	L,I,I;q	O,j;C$512,L;t	HI,L,g,L;t	HI,Y,f,U;AS	U,j,j;AI	j,j,j;J	L,I,I;q	O,j;C$256,L;t	HI,L,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;J	U,I,I;q	O,j;C$128,U;t	HI,U,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;J	U,I,I;q	O,j;C$64,U;t	HI,U,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;J	U,I,I;q	O,j;C$32,U;t	HI,U,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;J	U,I,I;q	O,j;C$16,U;t	HI,U,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;J	I,U,I;q	O,j;C$8,U;t	HI,U,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;J	I,U,I;q	O,j;C$4,U;t	HI,U,g,U;t	HI,Y,f,S;AS	S,j,j;AI	j,j,j;J	I,U,I;q	O,j;C$2,U;t	HI,U,g,U;t	HI,Y,f,Y;AS	Y,j,Y;J	I,U,I;AI	Y,Y,Y;q	O,Y;AB	HI,O;J	O,I,I;Al$18,I,$32,I;C$-5660406731509889806,O;Aj	O,I,I;AS$18,I,I;AI	I,H,H;AI	H,K,H;AS$18,H,H;AI	H,I,H;AS$18,H,H;C$63,F;C	g,K;Q	ar;aq:J	H,K,H;W$6,F,F;C	I,K;ar:J	K,K,I;AE$1,I,O;AI	O,K,K;J	K,K,K;J	K<<1,K,K;AS	F,H,Y;q	Y,K;t	LO,O,I,I;J	I,I,O;AE$1,O,Y;AI	Y,I,I;AA	as;At	K,K;AY	F,K,K;Q	at;as:C	g,K;at:J	I,I,I;J	I<<1,I,I;W$3,F,f;J	H,K,H;AS	f,H,K;q	K,I;AA	au;At	I,K;AY	f,K,K;Q	av;au:C	g,K;av:t	LO,Y,O,I;q$5,F;AW	aq;C$2064801792,K;AI	K,I,K;AS$18,K,K;C$1229455,I;W	I,K,K;C$-5140203550500055130,I;Aj	I,K,K;AS$17,K,K;J$4,K,K;z$65528,K,K;C$15361,I;P	I,G;C$1200,I;t	LO,L,I,I;C$7681,L;P	L,G;C$192,G;t	LO,G,I,G;P	K,G;t	HI,K,G,H;Q	am;aw:N	I,ax;C	g,F;ax:C	F,G;Q	ab;ay:W$1,L,L;J$4,G,G;W$1,O,O;C	f,F;az:N	O,b0;C$-1,Y;b0:D	G,f;A(K)(f),f;y$16,f,$16,j;Z	j,b1;C$16,U;Q	b2;b1:C	g,U;b2:P$0,j;t	NE,j,f,j;y$8,j,$24,S;Z	S,b3;C$8,V;Q	b4;b3:C	g,V;b4:P$0,S;t	NE,S,j,j;y$4,j,$28,S;Z	S,b5;C$4,c;Q	b6;b5:C	g,c;b6:P$0,S;t	NE,S,j,j;y$2,j,$30,S;Z	S,b7;C$2,l;Q	b8;b7:C	g,l;b8:P$0,S;t	NE,S,j,j;Z	O,b9;C	g,f;Q	ba;b9:P$0,f;AB	NE,f;AE	f,U,f;AE	f,V,f;AE	f,c,f;AE	f,l,f;P$1,j;AB	HI,j;J	j,f,f;ba:At	Y,j;z$32,j,j;J	F,j,j;J	j,f,f;P$1,L;n	ay;C	f,F;Q	aw

TEXT ·Fn19450(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;N	H,a0;C	g,H;Q	a2;a0:C	32(F),K;D	H,G;A(K)(G),I;N	I,a1;C	g,H;Q	a2;a1:W$1,I,L;A	L,(K)(G);J$8,H,G;D	G,G;A(K)(G),O;J$4,H,H;D	H,H;P$0,O;AB	NE,O;P$3,I;AB	LT,I;AE	I,O,I;A	I,(K)(G);A(K)(H),H;J	L<<2,H,H;D	H,H;A(K)(H),H;a2:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn19465(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$12,H;C$9134088,K;C$616,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;N	F,a2;C	I,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9134088,H;C$657,K;C$9212852,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C$44,H;C$524332,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;J$4,F,K;D	K,K
A	l0+8(FP),G
A	G,(H)(K);D	F,K;C$2,G;A	G,(H)(K)
A F,r0+16(FP)
R(T)

TEXT ·Fn19466(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$12,H;C$9134088,K;C$616,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;N	F,a2;C	I,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9134088,H;C$666,K;C$9170817,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C$44,H;C$524332,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;J$4,F,K;D	K,K
A	l0+8(FP),G
A	G,(H)(K);D	F,K;C$3,G;A	G,(H)(K)
A F,r0+16(FP)
R(T)

TEXT ·Fn19467(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$12,H;C$9134088,K;C$616,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;N	F,a2;C	I,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9134088,H;C$675,K;C$9170565,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C$44,H;C$524332,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;J$4,F,K;D	K,K
A	l0+8(FP),G
A	G,(H)(K);D	F,K;C$4,G;A	G,(H)(K)
A F,r0+16(FP)
R(T)

TEXT ·Fn19468(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$12,H;C$9134088,K;C$616,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;N	F,a2;C	I,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9134088,H;C$684,K;C$9185228,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C$44,H;C$524332,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;J$4,F,K;D	K,K
A	l0+8(FP),G
A	G,(H)(K);D	F,K;C$5,G;A	G,(H)(K)
A F,r0+16(FP)
R(T)

TEXT ·Fn1949(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),I;A	I,64a;W$16,I,I;A	I,68a;A	I,80(F);J$16,H,L;J$16,K,G;C	I,H;C	L,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13684(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;N	F,a3;C	32(I),G;A	64a,L;W$8,L,O;D	O,O;d(G)(O),O;P$4,O;n	a0;A	68a,H;D	H,H;C(G)(H),H;Q	a4;a0:C	I,F;A	68a,H;C	g,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn13641(SB);C 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	G,I;A	64a,L;C	F,H;Q	a4;a3:A	64a,L;C	g,H;a4:A	L,80(I);C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn19562(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;A	80(F),L;A	L,72a;W$16,L,O;A	O,80(F);W$4,L,O;D	O,O;C	O,80a;A	G,(I)(O);D	K,O;A(I)(O),K;W$4,L,G;A	G,76a;C$9332305,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn19783(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l1+12(FP),L
J$4,L,L;D	L,L;A(I)(L),K;C$8762867,H;A	76a,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn19787(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a1;a0:C	g,F
A F,r0+24(FP)
R(T)
a1:C	32(I),H;C	80a,K;A(H)(K),F;A	72a,H;A	H,80(I)
A F,r0+24(FP)
R(T)

TEXT ·Fn19585(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;A	80(F),O;A	O,68a;W$16,O,Y;A	Y,80(F);W$12,O,O;D	O,O;C$9844351,f;A	f,(L)(O);D	Y,O;A	I,(L)(O);C	G,H;C$8605332,K;C	Y,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17237(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;P$0,F;AW	a0;C	g,H;Q	a3;a0:C	I,F
A	l2+16(FP),H
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn17487(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:P$0,F;AB	NE,H;C	G,I;a3:A	68a,K;A	K,80(I);C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn19586(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;A	80(F),O;A	O,68a;W$16,O,Y;A	Y,80(F);W$12,O,O;D	O,O;C$9844351,f;A	f,(L)(O);D	Y,O;A	I,(L)(O);C	G,H;C$8605332,K;C	Y,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17237(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;P$0,F;AW	a0;C	g,H;Q	a3;a0:C	I,F
A	l2+16(FP),H
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn17011(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:P$0,F;AB	GT,H;C	G,I;a3:A	68a,K;A	K,80(I);C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn19633(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;A	80(F),O;A	O,68a;W$16,O,Y;A	Y,80(F);W$12,O,O;D	O,O;C$9844351,f;A	f,(L)(O);D	Y,O;A	I,(L)(O);C	G,H;C$8605332,K;C	Y,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17237(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;P$0,F;AW	a0;C	g,H;Q	a3;a0:C	I,F
A	l2+16(FP),H
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn19628(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:P$0,F;AB	GT,H;C	G,I;a3:A	68a,K;A	K,80(I);C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn19659(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;A	80(F),L;A	L,72a;W$16,L,O;A	O,80(F);W$4,L,O;D	O,O;C	O,80a;A	G,(I)(O);D	K,O;A(I)(O),K;W$4,L,G;A	G,76a;C$8396815,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn19783(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l1+12(FP),L
J$4,L,L;D	L,L;A(I)(L),K;C$8762867,H;A	76a,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn19787(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a1;a0:C	g,F
A F,r0+24(FP)
R(T)
a1:C	32(I),H;C	80a,K;A(H)(K),F;A	72a,H;A	H,80(I)
A F,r0+24(FP)
R(T)

TEXT ·Fn19687(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;D	K,O;C	O,64a;A(L)(O),H;C	G,K;C	I,G;C$9027620,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn19688(SB)
C	m+0(FP),F
A	40(F),L;N	L,a2;C	32(F),L;C	64a,O;A(L)(O),O;N	O,a0
A	l1+12(FP),O
Q	a1;a0:
A	l1+12(FP),O
J$4,O,Y;D	Y,Y;A(L)(Y),Y;Z	Y,a1
A	l2+16(FP),H
C$9843598,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn17213(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),L
A	l1+12(FP),O
a1:J$4,O,O;D	O,O;A(L)(O),H
A	l2+16(FP),K
A	l3+20(FP),G
C$9072690,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn19688(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn19703(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;A	80(F),L;A	L,72a;W$16,L,O;A	O,80(F);W$4,L,O;D	O,O;C	O,80a;A	G,(I)(O);D	K,O;A(I)(O),K;W$4,L,G;A	G,76a;C$8420677,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn19787(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l1+12(FP),L
J$4,L,L;D	L,L;A(I)(L),K;C$8852042,H;A	76a,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn19787(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a1;a0:C	g,F
A F,r0+24(FP)
R(T)
a1:C	32(I),H;C	80a,K;A(H)(K),F;A	72a,H;A	H,80(I)
A F,r0+24(FP)
R(T)

TEXT ·Fn19782(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;J$4,H,L;D	L,L;A(I)(L),H;C$9127126,K;C$108,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),L
J$8,L,L;D	L,L;A(I)(L),H;C$9127126,K;C$109,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),L
D	L,L;A(I)(L),H;C$9127126,K;C$110,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),H
C$9127126,K;C$111,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn19875(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	H,a1;C	32(F),I;D	H,L;A(I)(L),O;P$0,O;Aa	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	L,80a;A	O,72a;C	g,G;Q	a4;a0:C$-1,F;Q	a2;a1:C$-1,F;a2:
A F,r0+16(FP)
R(T)
a3:C	Y,G;a4:AL$31,G,a5;C	g,Y;Q	a7;a5:A(I)(L),Y;P	Y,G;Aq	a6;C	g,Y;Q	a7;a6:J$4,H,Y;D	Y,Y;A(I)(Y),Y;J	G<<2,Y,Y;D	Y,Y;A(I)(Y),Y;a7:D	Y,Y;A(I)(Y),Y;J$12,Y,f;D	f,f;A(I)(f),f;J$12,K,j;D	j,j;A(I)(j),j;W	j,f,j;N	j,a9;N	f,a8;C	g,j;Q	a9;a8:A	G,76a;J$16,Y,L;D	L,L;A(I)(L),H;J$16,K,L;D	L,L;A(I)(L),K;C	f,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn37983(SB);A 32a,F
C	m+0(FP),I
C	32(I),L
A	l0+8(FP),H
A	l1+12(FP),K
A	76a,G;A	72a,O;C	L,I;C	F,j
C	m+0(FP),F
C	80a,L;a9:Z	j,aa;J$1,G,Y;P	Y,O;AW	a3;C$-1,F;Q	a2;aa:C	G,F;Q	a2

TEXT ·Fn19911(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;AL$31,K,a0;J$96,H,L;D	L,L;A(I)(L),K;Q	a1;a0:J$96,H,L;D	L,L;A	K,(I)(L);a1:J$84,H,L;D	L,L;A(I)(L),L;N	L,a2;C	g,L;Q	a5;a2:AL$31,K,a3;C	g,L;Q	a5;a3:D	L,O;A(I)(O),O;P	O,K;Aq	a4;C	g,L;Q	a5;a4:J$4,L,L;D	L,L;A(I)(L),L;J	K<<2,L,L;D	L,L;A(I)(L),L;a5:J$104,H,O;D	O,O;A	L,(I)(O);Z	G,a6;J$100,H,L;D	L,L;A	G,(I)(L);a6:J$32,H,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a9;J	G<<4,I,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a8
C	F,m+0(FP)
C(u),G;C	H,K;C	g,H;M(G)
C	m+0(FP),G
A	40(G),G;Z	G,a7;C	g,F
A F,r0+24(FP)
R(T)
a7:
A F,r0+24(FP)
R(T)
a8:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a9:M	Tbnd(SB);AD$0

TEXT ·Fn20055(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;W	O,L,O;P$65536,O;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),O;W$32,L,L;A	L,80(F);J$40,H,L;D	L,L;C	·_consts+856(SB),Y;A(O)(L),H;A(O)(Y),L;Z	L,a1;s	56(F),(O,Y);q	Y,L;AA	a4;J	L<<4,O,L;s(L),(L,u);C	Ty12(SB),O;q	O,L;n	a3
C	F,m+0(FP)
C(u),L;M(L)
C	m+0(FP),L
A	40(L),O;Z	O,a2;C	g,F
A F,r0+24(FP)
R(T)
a1:C	F,L;C	g,F;a2:A	80(L),H;J$32,H,H;A	H,80(L)
A F,r0+24(FP)
R(T)
a3:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn20056(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;W	O,L,O;P$65536,O;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),O;W$32,L,L;A	L,80(F);J$40,H,L;D	L,L;C	·_consts+864(SB),Y;A(O)(L),H;A(O)(Y),L;Z	L,a1;s	56(F),(O,Y);q	Y,L;AA	a4;J	L<<4,O,L;s(L),(L,u);C	Ty12(SB),O;q	O,L;n	a3
C	F,m+0(FP)
C(u),L;M(L)
C	m+0(FP),L
A	40(L),O;Z	O,a2;C	g,F
A F,r0+24(FP)
R(T)
a1:C	F,L;C	g,F;a2:A	80(L),H;J$32,H,H;A	H,80(L)
A F,r0+24(FP)
R(T)
a3:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn20058(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),L;W$32,I,I;A	I,80(F);J$40,H,I;D	I,I;C	·_consts+872(SB),O;A(L)(I),H;A(L)(O),I;N	I,a1;C$-1,H;Q	a2;a1:s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty7(SB),L;q	L,I;n	a4
C	F,m+0(FP)
C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a3;C	F,H;C	I,F;a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+24(FP)
R(T)
a3:C	g,F
A F,r0+24(FP)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn20059(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;W	O,L,O;P$65536,O;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),O;W$32,L,L;A	L,80(F);J$40,H,L;D	L,L;C	·_consts+880(SB),Y;A(O)(L),H;A(O)(Y),L;N	L,a1;C$-1,H;Q	a2;a1:s	56(F),(O,Y);q	Y,L;AA	a5;J	L<<4,O,L;s(L),(L,u);C	Ty12(SB),O;q	O,L;n	a4
C	F,m+0(FP)
C(u),L;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a3;C	F,H;C	L,F;a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+24(FP)
R(T)
a3:C	g,F
A F,r0+24(FP)
R(T)
a4:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn20061(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$20,H,G;D	G,G;A	g,(I)(G);J$40,H,G;D	G,G;C	·_consts+888(SB),L;A(I)(G),H;A(I)(L),G;Z	G,a1;s	56(F),(I,L);q	L,G;AA	a4;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a3
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a2;C	g,F
A F,r0+16(FP)
R(T)
a1:C	F,K;a2:A	80(K),H;J$32,H,H;A	H,80(K);C$1,F
A F,r0+16(FP)
R(T)
a3:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn20101(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
W$32,I,I;A	I,80(F);C$384,H;C$9123506,K;C$43,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;Z	F,a3;C	32(I),G
A	l0+8(FP),K
J$112,K,L;D	L,L;A(G)(L),L;J$8,L,L;D	L,L;A(G)(L),G;s	56(I),(L,O);q	O,G;AA	a6;J	G<<4,L,G;s(G),(G,u);C	Ty3(SB),H;q	H,G;n	a5;A	F,68a;C(u),G;C	F,H;C	I,F;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	G,I;A	68a,F;Q	a4;a3:C	g,F;a4:A	80(I),H;J$32,H,H;A	H,80(I)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn20237(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$88,H;C$9120612,K;C$39,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a4;Z	F,a2;C	32(I),H;D	F,K;C$65540,G;A	G,(H)(K);J$8,F,K;D	K,K;C$68719476768,G;C	G,(H)(K);J$80,F,K;D	K,K;C$24405856,G;A	G,(H)(K)
A	l0+8(FP),K
N	K,a0;C	g,K;Q	a1;a0:J$4,K,K;D	K,K;A(H)(K),K;a1:J$84,F,G;D	G,G;A	K,(H)(G);Q	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20249(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$88,H;C$9120612,K;C$39,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a4;Z	F,a2;C	32(I),H;D	F,K;C$65540,G;A	G,(H)(K);J$8,F,K;D	K,K;C$68719476784,G;C	G,(H)(K);J$80,F,K;D	K,K;C$24405856,G;A	G,(H)(K)
A	l0+8(FP),K
N	K,a0;C	g,K;Q	a1;a0:J$4,K,K;D	K,K;A(H)(K),K;a1:J$84,F,G;D	G,G;A	K,(H)(G);Q	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20251(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$88,H;C$9120612,K;C$39,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a4;Z	F,a2;C	32(I),H;D	F,K;C$65540,G;A	G,(H)(K);J$8,F,K;D	K,K;C$68719476800,G;C	G,(H)(K);J$80,F,K;D	K,K;C$24405856,G;A	G,(H)(K)
A	l0+8(FP),K
N	K,a0;C	g,K;Q	a1;a0:J$4,K,K;D	K,K;A(H)(K),K;a1:J$84,F,G;D	G,G;A	K,(H)(G);Q	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20264(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$112,F,K;D	K,K;A	g,(H)(K);J$56,F,K;D	K,K;C$65538,G;A	G,(H)(K);J$64,F,K;D	K,K;C$8,G;A	G,(H)(K);J$60,F,I;D	I,I;C$32,L;A	L,(H)(I);J$68,F,I;D	I,I;A	G,(H)(I);J$80,F,G;D	G,G;d(H)(G),I;AE$1,I,I;k	I,(H)(G);A(H)(K),K;z$254,I,I;P$4,K;AB	EQ,K;AE	I,K,K;k	K,(H)(G);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20275(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$112,F,K;D	K,K;A	g,(H)(K);J$56,F,K;D	K,K;C$65538,G;A	G,(H)(K);J$64,F,K;D	K,K;C$8,G;A	G,(H)(K);J$60,F,I;D	I,I;C$24,L;A	L,(H)(I);J$68,F,I;D	I,I;A	G,(H)(I);J$80,F,G;D	G,G;d(H)(G),I;AE$1,I,I;k	I,(H)(G);A(H)(K),K;z$254,I,I;P$4,K;AB	EQ,K;AE	I,K,K;k	K,(H)(G);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20277(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$112,F,K;D	K,K;A	g,(H)(K);J$56,F,K;D	K,K;C$65538,G;A	G,(H)(K);J$64,F,K;D	K,K;C$8,G;A	G,(H)(K);J$60,F,I;D	I,I;C$16,L;A	L,(H)(I);J$68,F,I;D	I,I;A	G,(H)(I);J$80,F,G;D	G,G;d(H)(G),I;AE$1,I,I;k	I,(H)(G);A(H)(K),K;z$254,I,I;P$4,K;AB	EQ,K;AE	I,K,K;k	K,(H)(G);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20279(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$112,F,K;D	K,K;A	g,(H)(K);J$56,F,K;D	K,K;C$65538,G;A	G,(H)(K);J$64,F,K;D	K,K;C$4,G;A	G,(H)(K);J$60,F,G;D	G,G;C$32,I;A	I,(H)(G);J$68,F,G;D	G,G;C$8,I;A	I,(H)(G);J$80,F,G;D	G,G;d(H)(G),I;AE$1,I,I;k	I,(H)(G);A(H)(K),K;z$254,I,I;P$4,K;AB	EQ,K;AE	I,K,K;k	K,(H)(G);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20281(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$112,F,K;D	K,K;A	g,(H)(K);J$56,F,K;D	K,K;C$65538,G;A	G,(H)(K);J$64,F,K;D	K,K;C$4,G;A	G,(H)(K);J$60,F,G;D	G,G;C$24,I;A	I,(H)(G);J$68,F,G;D	G,G;C$8,I;A	I,(H)(G);J$80,F,G;D	G,G;d(H)(G),I;AE$1,I,I;k	I,(H)(G);A(H)(K),K;z$254,I,I;P$4,K;AB	EQ,K;AE	I,K,K;k	K,(H)(G);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20283(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$112,F,K;D	K,K;A	g,(H)(K);J$56,F,K;D	K,K;C$65538,G;A	G,(H)(K);J$64,F,K;D	K,K;C$4,G;A	G,(H)(K);J$60,F,G;D	G,G;C$16,I;A	I,(H)(G);J$68,F,G;D	G,G;C$8,I;A	I,(H)(G);J$80,F,G;D	G,G;d(H)(G),I;AE$1,I,I;k	I,(H)(G);A(H)(K),K;z$254,I,I;P$4,K;AB	EQ,K;AE	I,K,K;k	K,(H)(G);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20285(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$80,F,K;D	K,K;d(H)(K),G;AE$64,G,G;k	G,(H)(K);J$112,F,G;D	G,G;A	g,(H)(G);J$56,F,G;D	G,G;C$65538,I;A	I,(H)(G);J$64,F,G;D	G,G;C$8,I;A	I,(H)(G);J$60,F,L;D	L,L;C$32,O;A	O,(H)(L);J$68,F,L;D	L,L;A	I,(H)(L);d(H)(K),I;AE$1,I,I;k	I,(H)(K);A(H)(G),G;z$254,I,I;P$4,G;AB	EQ,G;AE	I,G,G;k	G,(H)(K);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20287(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$80,F,K;D	K,K;d(H)(K),G;AE$64,G,G;k	G,(H)(K);J$112,F,G;D	G,G;A	g,(H)(G);J$56,F,G;D	G,G;C$65538,I;A	I,(H)(G);J$64,F,G;D	G,G;C$8,I;A	I,(H)(G);J$60,F,L;D	L,L;C$24,O;A	O,(H)(L);J$68,F,L;D	L,L;A	I,(H)(L);d(H)(K),I;AE$1,I,I;k	I,(H)(K);A(H)(G),G;z$254,I,I;P$4,G;AB	EQ,G;AE	I,G,G;k	G,(H)(K);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20289(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$80,F,K;D	K,K;d(H)(K),G;AE$64,G,G;k	G,(H)(K);J$112,F,G;D	G,G;A	g,(H)(G);J$56,F,G;D	G,G;C$65538,I;A	I,(H)(G);J$64,F,G;D	G,G;C$8,I;A	I,(H)(G);J$60,F,L;D	L,L;C$16,O;A	O,(H)(L);J$68,F,L;D	L,L;A	I,(H)(L);d(H)(K),I;AE$1,I,I;k	I,(H)(K);A(H)(G),G;z$254,I,I;P$4,G;AB	EQ,G;AE	I,G,G;k	G,(H)(K);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20291(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$80,F,K;D	K,K;d(H)(K),G;AE$64,G,G;k	G,(H)(K);J$112,F,G;D	G,G;A	g,(H)(G);J$56,F,G;D	G,G;C$65538,I;A	I,(H)(G);J$64,F,G;D	G,G;C$4,I;A	I,(H)(G);J$60,F,I;D	I,I;C$32,L;A	L,(H)(I);J$68,F,I;D	I,I;C$8,L;A	L,(H)(I);d(H)(K),I;AE$1,I,I;k	I,(H)(K);A(H)(G),G;z$254,I,I;P$4,G;AB	EQ,G;AE	I,G,G;k	G,(H)(K);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20293(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$80,F,K;D	K,K;d(H)(K),G;AE$64,G,G;k	G,(H)(K);J$112,F,G;D	G,G;A	g,(H)(G);J$56,F,G;D	G,G;C$65538,I;A	I,(H)(G);J$64,F,G;D	G,G;C$4,I;A	I,(H)(G);J$60,F,I;D	I,I;C$24,L;A	L,(H)(I);J$68,F,I;D	I,I;C$8,L;A	L,(H)(I);d(H)(K),I;AE$1,I,I;k	I,(H)(K);A(H)(G),G;z$254,I,I;P$4,G;AB	EQ,G;AE	I,G,G;k	G,(H)(K);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20295(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$384,H;C$9124718,K;C$58,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a0;C	32(I),H;J$80,F,K;D	K,K;d(H)(K),G;AE$64,G,G;k	G,(H)(K);J$112,F,G;D	G,G;A	g,(H)(G);J$56,F,G;D	G,G;C$65538,I;A	I,(H)(G);J$64,F,G;D	G,G;C$4,I;A	I,(H)(G);J$60,F,I;D	I,I;C$16,L;A	L,(H)(I);J$68,F,I;D	I,I;C$8,L;A	L,(H)(I);d(H)(K),I;AE$1,I,I;k	I,(H)(K);A(H)(G),G;z$254,I,I;P$4,G;AB	EQ,G;AE	I,G,G;k	G,(H)(K);Q	a1;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20315(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
W$32,I,I;A	I,80(F);C$408,H;C$9134475,K;C$35,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;Z	F,a3;C	32(I),G
A	l0+8(FP),K
J$112,K,L;D	L,L;A(G)(L),L;J$8,L,L;D	L,L;A(G)(L),G;s	56(I),(L,O);q	O,G;AA	a6;J	G<<4,L,G;s(G),(G,u);C	Ty3(SB),H;q	H,G;n	a5;A	F,68a;C(u),G;C	F,H;C	I,F;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	G,I;A	68a,F;Q	a4;a3:C	g,F;a4:A	80(I),H;J$32,H,H;A	H,80(I)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn20354(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
W$32,I,I;A	I,80(F);C$408,H;C$9134523,K;C$41,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;Z	F,a3;C	32(I),G
A	l0+8(FP),K
J$112,K,L;D	L,L;A(G)(L),L;J$8,L,L;D	L,L;A(G)(L),G;s	56(I),(L,O);q	O,G;AA	a6;J	G<<4,L,G;s(G),(G,u);C	Ty3(SB),H;q	H,G;n	a5;A	F,68a;C(u),G;C	F,H;C	I,F;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	G,I;A	68a,F;Q	a4;a3:C	g,F;a4:A	80(I),H;J$32,H,H;A	H,80(I)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn20436(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
W$32,I,I;A	I,80(F);C$256,H;C$9134957,K;C$35,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;Z	F,a3;C	32(I),G
A	l0+8(FP),K
J$112,K,L;D	L,L;A(G)(L),L;J$8,L,L;D	L,L;A(G)(L),G;s	56(I),(L,O);q	O,G;AA	a6;J	G<<4,L,G;s(G),(G,u);C	Ty3(SB),H;q	H,G;n	a5;A	F,68a;C(u),G;C	F,H;C	I,F;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	G,I;A	68a,F;Q	a4;a3:C	g,F;a4:A	80(I),H;J$32,H,H;A	H,80(I)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn20452(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;J$128,H,I;J$116,H,L;D	L,L;A	I,(G)(L);J$80,H,I;D	I,I;d(G)(I),I;AZ$1,I,a0;J$56,H,I;D	I,I;A(G)(I),I;W$1,I,I;P$2,I;C$12791,I;C$12783,L;t	LO,I,L,I;Q	a1;a0:C$12783,I;a1:J$12,K,L;D	L,L;A(G)(L),L;J$8,K,O;D	O,O;A(G)(O),O;J$4,K,Y;D	Y,Y;A(G)(Y),Y;D	K,K;A(G)(K),K;Ak$16,L,f;AR	f,L,f;C$4278255360,j;z	j,f,f;Ak$8,L,L;AR	f>>8,L,L;Ak$16,O,f;AR	f,O,f;z	j,f,f;Ak$8,O,O;AR	f>>8,O,O;Ak$16,Y,f;AR	f,Y,f;z	j,f,f;Ak$8,Y,Y;AR	f>>8,Y,Y;Ak$16,K,f;AR	f,K,f;z	j,f,f;Ak$8,K,K;AR	f>>8,K,K;C$-1301273892,f;AR	L,f,L;C$1736282519,f;AR	O,f,O;C$1453994832,f;AR	Y,f,Y;C$-1548633402,f;AR	K,f,K;C	g,F;C$-4,f;Q	a3;a2:J$16,F,F;a3:J	F,H,j;J$128,j,U;s	·_consts+896(SB),(S,V);J	S,F,S;D	S,S;A(G)(S),S;AR	S,L,S;AR	S,O,S;AR	S,Y,S;y$16,S,$8,c;J	V,c,c;D	c,c;d(G)(c),c;D	S,l;J	l>>24,V,l;D	l,l;d(G)(l),l;y$8,S,$8,v;J	V,v,v;D	v,v;d(G)(v),v;z$255,S,S;J	V,S,S;D	S,S;d(G)(S),S;Al$24,l,$8,V;AE	c<<16,V,V;AE	v<<8,V,V;AE	V,S,S;D	U,U;J$132,j,V;D	V,V;J$136,j,c;D	c,c;J$140,j,j;D	j,j;J$4,f,f;Ak$19,S,l;AR	K,l,K;Ak$9,S,l;AR	l,K,K;AR	S,K,K;A	K,(G)(U);s	·_consts+904(SB),(U,S);J	S,F,S;D	S,S;A(G)(S),S;AR	S,L,S;AR	S,O,S;AR	S,K,S;y$16,S,$8,l;J	U,l,l;D	l,l;d(G)(l),l;D	S,v;J	v>>24,U,v;D	v,v;d(G)(v),v;y$8,S,$8,AJ;J	U,AJ,AJ;D	AJ,AJ;d(G)(AJ),AJ;z$255,S,S;J	U,S,U;D	U,U;d(G)(U),U;Al$24,v,$8,S;AE	l<<16,S,S;AE	AJ<<8,S,S;AE	U,S,U;Ak$19,U,S;Ak$9,U,l;AR	S,l,S;AR	S,Y,Y;AR	U,Y,Y;A	Y,(G)(V);C	·_consts+920(SB),U;J	F,U,U;D	U,U;A(G)(U),U;AR	U,L,U;AR	U,K,U;AR	Y,U,U;y$16,U,$8,S;D	U,V;y$8,U,$8,l;z$255,U,U;C	·_consts+904(SB),v;J	S,v,S;D	S,S;d(G)(S),S;J	V>>24,v,V;D	V,V;d(G)(V),V;J	l,v,l;D	l,l;d(G)(l),l;J	U,v,U;D	U,U;d(G)(U),U;Al$24,V,$8,V;AE	S<<16,V,S;AE	l<<8,S,S;AE	U,S,U;Ak$19,U,S;Ak$9,U,V;AR	S,V,S;AR	S,O,O;AR	U,O,O;A	O,(G)(c);C	·_consts+928(SB),U;J	F,U,U;D	U,U;A(G)(U),U;AR	U,K,U;AR	Y,U,U;AR	O,U,U;y$16,U,$8,S;D	U,V;y$8,U,$8,c;z$255,U,U;C	·_consts+904(SB),l;J	S,l,S;D	S,S;d(G)(S),S;J	V>>24,l,V;D	V,V;d(G)(V),V;J	c,l,c;D	c,c;d(G)(c),c;J	U,l,U;D	U,U;d(G)(U),U;Al$24,V,$8,V;AE	S<<16,V,S;AE	c<<8,S,S;AE	U,S,U;Ak$19,U,S;Ak$9,U,V;AR	S,V,S;AR	S,L,L;AR	U,L,L;A	L,(G)(j);P$28,f;Af	a2;J$48,H,H;D	H,H;A	I,(G)(H);C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn20473(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
W$32,I,I;A	I,80(F);C$520,H;C$9125554,K;C$47,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;Z	F,a3;C	32(I),G
A	l0+8(FP),K
J$112,K,L;D	L,L;A(G)(L),L;J$8,L,L;D	L,L;A(G)(L),G;s	56(I),(L,O);q	O,G;AA	a6;J	G<<4,L,G;s(G),(G,u);C	Ty3(SB),H;q	H,G;n	a5;A	F,68a;C(u),G;C	F,H;C	I,F;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	G,I;A	68a,F;Q	a4;a3:C	g,F;a4:A	80(I),H;J$32,H,H;A	H,80(I)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn20575(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;J$116,H,O;D	O,O;A(L)(O),O;D	G,G;A	O,(L)(G);Z	I,a3
C	F,m+0(FP)
P	O,I;AA	a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120355,H;C$192,K;C$8802977,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$218,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+24(FP)
R(T)
a0:C	H,G;C	K,H;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn20600(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:
A F,r0+24(FP)
R(T)
a3:C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn20586(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;J$228,H,O;D	O,O;A(L)(O),O;D	G,G;A	O,(L)(G);Z	I,a3
C	F,m+0(FP)
P	O,I;AA	a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120355,H;C$193,K;C$8803003,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$218,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+24(FP)
R(T)
a0:C	H,G;C	K,H;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn20596(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:
A F,r0+24(FP)
R(T)
a3:C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn2066(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;N	K,a0;C	·_consts+72(SB),L;A(I)(L),H;C$9029376,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn1920(SB)
C	m+0(FP),I
A	40(I),I;N	I,a3
R(T)
a0:
A	K,l1+12(FP)
A	G,l2+16(FP)
W$8,H,K;D	K,K;C	K,64a;A(I)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn1973(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),I;C	64a,L;A(I)(L),L;D	L,L
A	l1+12(FP),O
J$8,O,Y;D	Y,Y;d(I)(Y),Y;A(I)(L),H;P$10,Y;n	a1;D	O,L;A(I)(L),I;J$8,I,K;Q	a2;a1:C	O,K;a2:
A	l2+16(FP),G
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn1955(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a4;a3:
R(T)
a4:
R(T)

TEXT ·Fn20685(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;N	K,a0;N	G,a4;C	g,F;Q	a5;a0:Z	I,a4;P$64,I;AA	a1;C	g,F;Q	a5;a1:J$356,H,I;D	I,I;A(L)(I),I;Z	I,a2;C	g,F;Q	a5;a2:
C	F,m+0(FP)
A	G,l2+16(FP)
J$8,H,G;D	G,G;A(L)(G),H;C F,8a;X(H,K),16a;M ·gcasmFwdFn20678(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a6;N	F,a3;C	g,F;Q	a5;a3:C	32(G),L
A	l2+16(FP),G
a4:D	G,H;C$64,K;A	K,(L)(H);C$1,F;a5:
A F,r0+24(FP)
R(T)
a6:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn20784(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),L;W$32,I,I;A	I,80(F);J$396,H,I;D	I,I;A(L)(I),O;P$2,O;r	a2;J$392,H,O;D	O,O;A(L)(O),L;s	56(F),(O,Y);q	Y,L;AA	a5;J	L<<4,O,L;s(L),(L,u);C	Ty7(SB),O;q	O,L;n	a4
C	F,m+0(FP)
C	I,32a;C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	32a,K;C$3,G;A	G,(H)(K);Q	a3;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	F,I;C	g,F;a3:A	80(I),H;J$32,H,H;A	H,80(I)
A F,r0+24(FP)
R(T)
a4:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn20838(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$400,H;C$9120309,K;C$771,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a0;C	g,F;Q	a1;a0:A	F,76a;C	32(I),L;C	L,80a;C	F,H;C	g,K;C$200,G;C	I,F;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	76a,F;J$396,F,I;D	I,I;C	80a,L;A	g,(L)(I);J$376,F,I;D	I,I;A	g,(L)(I);J$380,F,I;D	I,I;C$4,O;k	O,(L)(I);J$368,F,I;D	I,I;C$168,O;A	O,(L)(I);J$372,F,I;D	I,I;C$32,O;A	O,(L)(I);C	·_consts+936(SB),I;A(L)(I),I;J$392,F,O;D	O,O;A	I,(L)(O);C	·_consts+944(SB),I;C(L)(I),I;J$384,F,O;D	O,O;C	I,(L)(O);a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20842(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$400,H;C$9120309,K;C$773,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a0;C	g,F;Q	a1;a0:A	F,76a;C	32(I),L;C	L,80a;C	F,H;C	g,K;C$200,G;C	I,F;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	76a,F;J$396,F,I;D	I,I;C	80a,L;A	g,(L)(I);J$376,F,I;D	I,I;A	g,(L)(I);J$380,F,I;D	I,I;C$4,O;k	O,(L)(I);J$368,F,I;D	I,I;C$136,O;A	O,(L)(I);J$372,F,I;D	I,I;C$64,O;A	O,(L)(I);C	·_consts+936(SB),I;A(L)(I),I;J$392,F,O;D	O,O;A	I,(L)(O);C	·_consts+944(SB),I;C(L)(I),I;J$384,F,O;D	O,O;C	I,(L)(O);a1:
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn20874(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),I;D	H,L;A(I)(L),L;J$144,L,L;D	L,L;A(I)(L),L;J$12,L,L;D	L,L;J$16,H,O;D	O,O;A(I)(O),O;A	O,68a;J$8,H,Y;D	Y,Y;A(I)(Y),K;A(I)(L),I;A	I,64a;C	O,H;C$400,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
C	m+0(FP),F
A	68a,H
A	l3+20(FP),K
C$32,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,H
A	l2+16(FP),K
A	64a,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,H
A	l4+24(FP),K
A	64a,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn20784(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:C	g,F
A F,r0+32(FP)
R(T)
a1:C$1,F
A F,r0+32(FP)
R(T)

TEXT ·Fn20876(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Y
C	32(F),I;D	H,L;A(I)(L),L;J$144,L,L;D	L,L;A(I)(L),L;J$12,L,L;D	L,L;J$16,H,O;D	O,O;A(I)(O),O;A	O,68a;J$8,H,Y;D	Y,Y;A(I)(Y),K;A(I)(L),I;A	I,64a;C	O,H;C$400,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
C	m+0(FP),F
A	68a,H
A	l2+16(FP),K
C$32,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,H
A	l3+20(FP),K
A	l4+24(FP),G
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,H
A	l5+28(FP),K
A	64a,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn20784(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:C	g,F
A F,r0+40(FP)
R(T)
a1:C$1,F
A F,r0+40(FP)
R(T)

TEXT ·Fn20882(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),I;D	H,L;A(I)(L),L;J$144,L,L;D	L,L;A(I)(L),L;J$12,L,L;D	L,L;A(I)(L),L;A	L,64a;J$16,H,L;D	L,L;A(I)(L),L;A	L,68a;J$8,H,O;D	O,O;A(I)(O),K;C	L,H;C$112,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
C	m+0(FP),F
A	68a,H
A	l3+20(FP),K
C$22,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn20708(SB);A 32a,F
C	m+0(FP),F
A	68a,H
A	l2+16(FP),K
A	64a,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn20708(SB);A 32a,F
C	m+0(FP),F
C	32(F),I;A	68a,K;J$108,K,L;D	L,L;A	64a,O;A	O,(I)(L)
A	l4+24(FP),H
C F,8a;X(H,K),16a;M ·gcasmFwdFn20710(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;Z	I,a0;C	g,F
A F,r0+32(FP)
R(T)
a0:C$1,F
A F,r0+32(FP)
R(T)

TEXT ·Fn21033(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$88,H,I;D	I,I;A(G)(I),I;z$61440,I,I;Z	I,a1;P$4096,I;r	a0;C	g,H;Q	a3;a0:J$260,K,K;D	K,K;A(G)(K),K;J$12,K,K;D	K,K;A(G)(K),K;P$912,K;r	a2;C	g,H;Q	a3;a1:J$260,K,K;D	K,K;A(G)(K),K;J$12,K,K;D	K,K;A(G)(K),K;P$6,K;r	a2;C	g,H;Q	a3;a2:
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn19385(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;N	K,a4;P$0,F;AB	NE,H;a3:C	H,F
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn21045(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
J$7,H,I;y$3,I,$29,I;Z	K,a1;Z	G,a0;J	I<<1,I,H;J$44,H,F
A F,r0+24(FP)
R(T)
a0:J	I,I,H;J$64,H,F
A F,r0+24(FP)
R(T)
a1:Z	G,a2;J$4,I,F
A F,r0+24(FP)
R(T)
a2:J$15,H,H;y$4,H,$28,H;J	H<<2,H,H;J	I<<1,H,H;J$4,H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn21483(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;N	K,a0;C	g,F;Q	a5;a0:N	H,a1;C	g,F;Q	a5;a1:C	32(F),I;J$8,K,L;D	L,L;A(I)(L),L;N	L,a2;C	g,F;Q	a5;a2:J$28,K,L;D	L,L;A(I)(L),O;J$1,O,Y;A	Y,(I)(L);P$0,O;AW	a3;C	g,F;Q	a5;a3:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
J$4,H,K;D	K,K;C	K,64a;A(I)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn17726(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),G
A	l0+8(FP),H
J$12,H,I;D	I,I;C$4294967295,L;C	L,(G)(I);C	64a,I
A	l1+12(FP),L
A	L,(G)(I)
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn21484(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a5;a4:C	g,F
A F,r0+24(FP)
R(T)
a5:
A F,r0+24(FP)
R(T)

TEXT ·Fn21555(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$168,H;C$9130928,K;C$56,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;N	F,a2;C	I,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9130928,H;C$58,K;C$8436317,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C$57,H;C$786688,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(I),H;J$144,F,K;D	K,K
A	l0+8(FP),G
A	G,(H)(K)
A F,r0+16(FP)
R(T)

TEXT ·Fn21667(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;D	K,L;A(I)(L),O;Z	O,a0;C	g,K;Q	a3;a0:C	g,K;C$1,G;C F,8a;A H,16a;C K,24a;A G,32a;M ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),I
A	40(I),I;N	I,a1
A F,r0+24(FP)
R(T)
a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	f,O;C	Y,K;a3:J$1,K,Y;y$8,O,$24,f;N	f,a2;D	G,f;A	O,(I)(f);D(I)(L),K;C	Y,G;C F,8a;A H,16a;C K,24a;A G,32a;M ·gcasmFwdFn18870(SB);A 40a,F
C	m+0(FP),I
A	40(I),I;N	I,a1
A F,r0+24(FP)
R(T)

TEXT ·Fn21689(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;J$24,H,O;D	O,O;A(L)(O),O;J$28,H,Y;D	Y,Y;A(L)(Y),K;C	O,H;C$9126502,G;C$211,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a0;C	32(F),K
A	l0+8(FP),G
D	G,G;C	G,64a;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17726(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),K;C	64a,G;A	g,(K)(G)
A	l0+8(FP),G
J$4,G,G;D	G,G;C	G,64a;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17726(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),I;C	64a,L;A	g,(I)(L)
A	l0+8(FP),H
C$9126502,K;C$214,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn21703(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;J$24,H,O;D	O,O;A(L)(O),O;J$28,H,Y;D	Y,Y;A(L)(Y),K;C	O,H;C$9126375,G;C$175,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a0;C	32(F),K
A	l0+8(FP),G
D	G,G;C	G,64a;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18343(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),K;C	64a,G;A	g,(K)(G)
A	l0+8(FP),G
J$4,G,G;D	G,G;C	G,64a;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18343(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),I;C	64a,L;A	g,(I)(L)
A	l0+8(FP),H
C$9126375,K;C$178,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn21747(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;J$56,H,L;D	L,L;A(I)(L),H;C$9121857,K;C$872,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),L
J$60,L,L;D	L,L;A(I)(L),H;C$9121857,K;C$873,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),L
A	l0+8(FP),O
J$24,O,Y;D	Y,Y;A(L)(Y),H;J$28,O,O;D	O,O;A(L)(O),K;C$9121857,G;C$874,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1
A	l0+8(FP),H
C$9121857,K;C$875,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn21776(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;J$44,H,L;D	L,L;A(I)(L),H;C$9122092,K;C$713,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),L
J$48,L,L;D	L,L;A(I)(L),H;C$9122092,K;C$714,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),L
A	l0+8(FP),O
J$20,O,Y;D	Y,Y;A(L)(Y),H;J$24,O,O;D	O,O;A(L)(O),K;C$9122092,G;C$715,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1
A	l0+8(FP),H
C$9122092,K;C$716,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn22057(SB),$80-12
E
C m+0(FP),F
k(F),AC;C$136,H;C$9133449,K;C$59,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a0;C	g,L;Q	a1;a0:A	F,68a;C	I,F;C F,8a;M ·gcasmFwdFn18029(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a3;C	32(H),I;A	68a,L;D	L,O;A	F,(I)(O);Z	F,a2;J$132,L,H;D	H,H;C$-1,K;A	K,(I)(H);a1:C	L,F
A F,r0+8(FP)
R(T)
a2:C	H,F;C	L,H;C$9133449,K;C$63,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a4;a3:C	g,F
A F,r0+8(FP)
R(T)
a4:C	g,F
A F,r0+8(FP)
R(T)

TEXT ·Fn22064(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
k(F),AC;C	I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn22065(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Z	F,a2;C	32(G),L
A	l0+8(FP),O
J$4,O,Y;D	Y,Y;A(L)(Y),H
A	l1+12(FP),F
Z	F,a0;J$8,O,O;A	O,68a;D	O,O;A(L)(O),I;C	F,K;C	G,F
A	l2+16(FP),G
C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn22059(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a1;A	F,64a;C	L,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn20064(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1;A	64a,F
A F,r0+24(FP)
R(T)
a0:C	G,F;C	g,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn22059(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a3;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	g,F;a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22081(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$116,H;C$9119998,K;C$85,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;Z	F,a0;A	F,68a;C	I,F;C F,8a;M ·gcasmFwdFn18693(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;C	32(H),I;A	68a,L;J$4,L,O;D	O,O;A	F,(I)(O);N	F,a3;C	L,F;C	H,I;a0:C	F,H;C$9119998,K;C$87,G;C	I,F;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)
a3:D	L,H
A	l0+8(FP),K
A	K,(I)(H);C	L,F
A F,r0+16(FP)
R(T)

TEXT ·Fn22110(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;J$8,H,O;D	O,O;A(L)(O),O;Z	O,a6;J$4,H,O;D	O,O;C$1,I;A	I,(L)(O);Z	G,a5
A	H,l0+8(FP)
J$240,H,O;D	O,O;C	O,88a;J$16,H,Y;A(L)(O),f;Z	f,a2
A	G,l2+16(FP)
A	f,80a;J	f,H,j;C$16,U;W	f,U,S;J$224,j,j;P	S,G;Af	a1
A	K,l1+12(FP)
A	Y,84a;Z	S,a0;C	j,H;C	S,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
C	m+0(FP),F
A	l0+8(FP),H
C$1,I;A	84a,Y;C$16,U;a0:J$224,H,K;C	Y,H;C	U,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn20414(SB)
A	l1+12(FP),L
A	80a,O;W	O,L,L
A	l2+16(FP),Y
J	Y,O,O
C	m+0(FP),F
C	32(F),Y;J$16,L,K;W$16,O,G
A	l0+8(FP),H
C$1,I;C	88a,O;C	Y,L;A	84a,Y;Q	a2;a1:C	L,96a;C	j,H;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	80a,I
A	l2+16(FP),L
J	L,I,I;C	88a,L;C	96a,O;A	I,(O)(L);Q	a5;a2:P$16,G;Af	a3;A	G,72a;A	K,76a;z$-16,G,G;A	G,64a;C	Y,H;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn20414(SB)
C	m+0(FP),F
C	32(F),L;A	64a,O;A	76a,Y;J	Y,O,K
A	l0+8(FP),H
A	72a,G;C$1,I;C	88a,O;a3:z$15,G,G;N	G,a4;A	g,(L)(O);Q	a5;a4:A	G,68a;C	L,96a;J$224,H,H;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);C	88a,I;A	68a,L;C	96a,O;A	L,(O)(I);a5:C$1,F
A F,r0+24(FP)
R(T)
a6:C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a7;C$9120172,H;C$119,K;C$8896200,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a7;C$57,H;C$114,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a8;a7:C	g,F
A F,r0+24(FP)
R(T)
a8:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn22111(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),I;J$8,H,L;D	L,L;A(I)(L),L;N	L,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120172,H;C$139,K;C$8803319,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$114,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+24(FP)
R(T)
a0:
A	G,l2+16(FP)
J$4,H,G;D	G,G;C$1,L;A	L,(I)(G);J$16,H,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn20415(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	32(G),H
A	l2+16(FP),K
D	K,K;C$16,G;A	G,(H)(K);C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn2219(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
Z	G,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	g,I;Q	a2;a0:C	g,F
A F,r0+24(FP)
R(T)
a1:C	I,F
A	l0+8(FP),H
A	l1+12(FP),K
C	O,G;C	L,I;a2:A	I,68a;J	K,I,K;W	I,G,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn11211(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a6;AQ$1,F;r	a4;Z	F,a3;A	68a,L;J	L,F,L
A	l2+16(FP),O
P	L,O;Ag	a1;Q	a5;a3:A	68a,L;Q	a5;a4:C	F,L;a5:C	L,F
A F,r0+24(FP)
R(T)
a6:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn2236(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;A	L,68a;W$16,L,G;A	G,80(F);J$28,H,O;D	O,O;A(I)(O),H;C	·_consts+80(SB),O;A(I)(O),O;W$12,L,Y;D	Y,Y;A	O,(I)(Y);D	G,O;W$4,L,L;A	L,(I)(O);C$9242667,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;AQ$1,F;r	a0;C	32(I),F
A	l1+12(FP),H
J$8,H,H;D	H,H;C$3,K;A	K,(F)(H);a0:A	68a,F;A	F,80(I)
R(T)
a1:
R(T)

TEXT ·Fn22362(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn22363(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a3;a0:C	32(G),I
A	l0+8(FP),H
J$4,H,L;D	L,L;A(I)(L),L;J$76,L,L;D	L,L;A(I)(L),L;P$2,L;r	a1;C	g,F;Q	a3;a1:J$268,H,L;D	L,L;C$1,O;A	O,(I)(L);J$272,H,L;D	L,L;d(I)(L),O;z$224,O,O;AE$1,O,O;k	O,(I)(L);C	G,F
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn22364(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22370(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn22363(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a3;a0:C	32(G),I
A	l0+8(FP),H
J$4,H,L;D	L,L;A(I)(L),L;J$76,L,L;D	L,L;A(I)(L),L;P$2,L;r	a1;C	g,F;Q	a3;a1:J$268,H,L;D	L,L;C$1,O;A	O,(I)(L);J$272,H,L;D	L,L;d(I)(L),O;z$224,O,O;AE$2,O,O;k	O,(I)(L);C	G,F
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn22364(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22378(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn22363(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a3;a0:C	32(G),I
A	l0+8(FP),H
J$4,H,L;D	L,L;A(I)(L),L;J$76,L,L;D	L,L;A(I)(L),L;P$2,L;r	a1;C	g,F;Q	a3;a1:J$268,H,L;D	L,L;C$3,O;A	O,(I)(L);J$272,H,L;D	L,L;d(I)(L),O;z$224,O,O;C$13,Y;AE	Y,O,O;k	O,(I)(L);C	G,F
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn22364(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22379(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn22363(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a3;a0:C	32(G),I
A	l0+8(FP),H
J$4,H,L;D	L,L;A(I)(L),L;J$76,L,L;D	L,L;A(I)(L),L;P$2,L;r	a1;C	g,F;Q	a3;a1:J$268,H,L;D	L,L;C$3,O;A	O,(I)(L);J$272,H,L;D	L,L;d(I)(L),O;z$224,O,O;AE$15,O,O;k	O,(I)(L);C	G,F
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn22364(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22382(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn22363(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a3;a0:C	32(G),I
A	l0+8(FP),H
J$4,H,L;D	L,L;A(I)(L),L;J$76,L,L;D	L,L;A(I)(L),L;P$2,L;r	a1;C	g,F;Q	a3;a1:J$268,H,L;D	L,L;C$2,O;A	O,(I)(L);J$272,H,L;D	L,L;d(I)(L),O;z$224,O,O;C$21,Y;AE	Y,O,O;k	O,(I)(L);C	G,F
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn22364(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22383(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn22363(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a3;a0:C	32(G),I
A	l0+8(FP),H
J$4,H,L;D	L,L;A(I)(L),L;J$76,L,L;D	L,L;A(I)(L),L;P$3,L;r	a1;C	g,F;Q	a3;a1:J$268,H,L;D	L,L;C$4,O;A	O,(I)(L);J$272,H,L;D	L,L;d(I)(L),O;C$228,Y;z	Y,O,O;AE$1,O,O;k	O,(I)(L);C	G,F
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn22364(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22388(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn22363(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a3;a0:C	32(G),I
A	l0+8(FP),H
J$4,H,L;D	L,L;A(I)(L),L;J$76,L,L;D	L,L;A(I)(L),L;P$3,L;r	a1;C	g,F;Q	a3;a1:J$268,H,L;D	L,L;C$4,O;A	O,(I)(L);J$272,H,L;D	L,L;d(I)(L),O;C$228,Y;z	Y,O,O;AE$2,O,O;k	O,(I)(L);C	G,F
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn22364(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22392(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn22363(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a3;a0:C	32(G),I
A	l0+8(FP),H
J$4,H,L;D	L,L;A(I)(L),L;J$76,L,L;D	L,L;A(I)(L),L;P$3,L;r	a1;C	g,F;Q	a3;a1:J$268,H,L;D	L,L;C$5,O;A	O,(I)(L);J$272,H,L;D	L,L;d(I)(L),O;C$228,Y;z	Y,O,O;C$9,Y;AE	Y,O,O;k	O,(I)(L);C	G,F
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn22364(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22393(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn22363(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;Q	a3;a0:C	32(G),I
A	l0+8(FP),H
J$4,H,L;D	L,L;A(I)(L),L;J$76,L,L;D	L,L;A(I)(L),L;P$3,L;r	a1;C	g,F;Q	a3;a1:J$268,H,L;D	L,L;C$5,O;A	O,(I)(L);J$272,H,L;D	L,L;d(I)(L),O;C$228,Y;z	Y,O,O;C$11,Y;AE	Y,O,O;k	O,(I)(L);C	G,F
A	l2+16(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn22364(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn22585(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn22588(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;Z	F,a5;C	32(I),K;J$12,F,G;D	G,G;A(K)(G),G;W$16,G,G;A	G,L;z$31,L,L;C$1,O;AY	L,O,L;C$65793,O;AU	O,L;r	a0;P$16,G;AB	LS,G;Q	a1;a0:C	g,G;a1:Z	G,a2;J$4,F,H;D	H,H;C$2,G;A	G,(K)(H);Q	a6;a2:C	F,H;C	I,F;C F,8a;A H,16a;M ·gcasmFwdFn22587(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a4;a3:C	g,F
A F,r0+24(FP)
R(T)
a4:C	g,F
A F,r0+24(FP)
R(T)
a5:C	g,F;a6:
A F,r0+24(FP)
R(T)

TEXT ·Fn22599(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;J$44,H,O;D	O,O;A(L)(O),O;Z	O,a0;C$1,H;Q	a6;a0:J$8,H,O;D	O,O;A(L)(O),O;Z	O,a2;P$1,O;r	a1;C$1,H;Q	a6;a1:J$16,H,H;D	H,H;A(L)(H),F
A F,r0+16(FP)
R(T)
a2:
C	F,m+0(FP)
J$12,H,O;D	O,O;C	O,64a;A(L)(O),H;C$10,K;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn17205(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a4;Z	F,a3;C	g,H;Q	a6;a3:C	32(L),K;C	64a,G;A(K)(G),H;C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn17216(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a5;a4:C	g,F
A F,r0+16(FP)
R(T)
a5:P$0,F;AB	NE,H;a6:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn22651(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
W$32,I,I;A	I,80(F);C$264,H;C$9123446,K;C$55,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;Z	F,a3;C	32(I),G
A	l0+8(FP),K
J$112,K,L;D	L,L;A(G)(L),L;J$8,L,L;D	L,L;A(G)(L),G;s	56(I),(L,O);q	O,G;AA	a6;J	G<<4,L,G;s(G),(G,u);C	Ty3(SB),H;q	H,G;n	a5;A	F,68a;C(u),G;C	F,H;C	I,F;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	G,I;A	68a,F;Q	a4;a3:C	g,F;a4:A	80(I),H;J$32,H,H;A	H,80(I)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn22742(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$128,H,L;D	L,L;AF	g,(I)(L);C$4,L;Q	a1;a0:J$8,L,L;a1:J	H,L,O;J$128,O,Y;J$3,L,f;J$133,O,j;D	j,j;k	f,(I)(j);J$2,L,f;J$132,O,j;D	j,j;k	f,(I)(j);J$1,L,f;J$131,O,j;D	j,j;k	f,(I)(j);J$130,O,f;D	f,f;k	L,(I)(f);W$4,L,f;W$1,L,j;J$129,O,U;D	U,U;k	j,(I)(U);W$2,L,j;D	Y,Y;k	j,(I)(Y);W$3,L,Y;J$127,O,j;D	j,j;k	Y,(I)(j);J$126,O,O;D	O,O;k	f,(I)(O);P$252,L;n	a0;C$5,L;C	g,O;C	g,Y;Q	a3;a2:J$4,L,L;a3:J	L,H,f;J$125,f,j;J	O,K,U;D	U,U;d(I)(U),U;D	j,j;d(I)(j),S;C	S,V;J	Y,V,Y;J	U,Y,Y;z$255,Y,U;J	H,U,U;J$130,U,U;D	U,U;d(I)(U),V;k	V,(I)(j);k	S,(I)(U);J$1,O,O;P	O,G;n	a4;C	g,O;a4:J$126,f,j;J	K,O,U;D	U,U;d(I)(U),U;D	j,j;d(I)(j),S;C	S,V;J	V,Y,Y;J	U,Y,Y;z$255,Y,U;J	H,U,U;J$130,U,U;D	U,U;d(I)(U),V;k	V,(I)(j);k	S,(I)(U);J$1,O,O;P	O,G;n	a5;C	g,O;a5:J$127,f,j;J	K,O,U;D	U,U;d(I)(U),U;D	j,j;d(I)(j),S;C	S,V;J	V,Y,Y;J	U,Y,Y;z$255,Y,U;J	H,U,U;J$130,U,U;D	U,U;d(I)(U),V;k	V,(I)(j);k	S,(I)(U);J$1,O,O;P	O,G;n	a6;C	g,O;a6:J$128,f,f;J	K,O,j;D	j,j;d(I)(j),j;D	f,f;d(I)(f),U;C	U,S;J	Y,S,Y;J	j,Y,Y;z$255,Y,Y;J	H,Y,j;J$130,j,j;D	j,j;d(I)(j),S;k	S,(I)(f);k	U,(I)(j);J$1,O,O;P	O,G;n	a7;C	g,O;a7:W$5,L,f;P$252,f;Af	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	I,80a;J$392,H,I;A	I,76a;J$408,H,H;C	g,K;C$76,G;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB)
A	l0+8(FP),I
J$400,I,L;D	L,L;C$1167088121787636990,O;C	80a,Y;C	O,(Y)(L);A	76a,K;D	K,L;C$-1167088121787636991,O;C	O,(Y)(L);J$484,I,H
C	m+0(FP),F
C$92,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
A	l0+8(FP),I
J$576,I,H
C	m+0(FP),F
A	76a,K;C$92,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
A	l0+8(FP),I
J$104,I,L;D	L,L;C$16,O;C	80a,Y;A	O,(Y)(L);J$668,I,I;D	I,I;C$-1,L;A	L,(Y)(I);C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn22807(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
J$20,H,H;C F,8a;A H,16a;M ·gcasmFwdFn20067(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),I
A	l0+8(FP),L
J$12,L,L;D	L,L;A(I)(L),H;C$9130771,K;C$62,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),L
A	l0+8(FP),O
J$4,O,Y;D	Y,Y;A(L)(Y),H;J$8,O,O;D	O,O;A(L)(O),K;C$9130771,G;C$63,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1
A	l0+8(FP),H
C$28,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1
A	l0+8(FP),H
C$9130771,K;C$73,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn18829(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn22837(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),f;A	80(F),j;A	j,100a;W$16,j,U;A	U,80(F);J$108,H,U;D	U,U;C	U,112a;A(f)(U),U;W$4,j,S;D	S,S;C	S,104a;A	U,(f)(S);J$116,H,U;D	U,U;A(f)(U),U;J$48,H,S;D	S,S;A(f)(S),Y;J$32,H,L;W$4,j,O;C	G,H;C	I,G;C	U,I;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;A Y,40a;M ·gcasmFwdFn22757(SB)
C	m+0(FP),f
A	40(f),j;Z	j,a0;C	g,F
A F,r0+24(FP)
R(T)
a0:C	32(f),H;C	104a,K;A(H)(K),K;C	112a,G;A	K,(H)(G);A	100a,H;A	H,80(f);C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn22894(SB),$128-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),I;A	I,88a;W$32,I,L;C	32(F),O;A	L,80(F);W$16,I,L;P$16,I;r	a0;A	L,92a;W$24,I,L;D	L,L;C	L,104a;C	g,(O)(L);W$24,I,G;C	g,H;C$1000,K;C F,8a;A H,16a;C K,24a;A G,32a;M ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),I
C	32(I),O;C	104a,L;C(O)(L),L;A	92a,Y;D	Y,f;A	88a,j;W$8,j,U;D	U,U;AS$1,L,S;C$-8543223759426509416,V;Aj	V,S,S;AS$28,S,S;C$1000000000,V;MSUB	S,L,V,L;D	L,L;C$2199023256,V;AI	V,L,L;AS$41,L,L;C	S,(O)(f);C	L,(O)(U);C	I,F;C	j,I;C	Y,L;a0:C	O,112a;A	L,80(F);D	L,K;C(O)(K),K;C	K,96a;W$8,I,K;D	K,K;C(O)(K),F;C$1000,H;CBZ H,gcasmdivs264;CMN$1,H;r gcasmdivs264;SDIV H,F,F;B gcasmdivd264;gcasmdivs264:STP(F,H),8a;M ·gcasmH139(SB);C 24a,F;gcasmdivd264:
A	l1+12(FP),K
D	K,K;C$1000,G;C	96a,I;MADD	G,F,I,G;C$210866760000000,I;J	I,G,G;SCVTFD	G,F0;AG	·gcf64_4194997000000000(SB),F1;FDIVD	F1,F0,F0;C	112a,G;AG	F0,(G)(K);A	88a,K
C	m+0(FP),G
A	K,80(G);C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn22981(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;N	H,a0;C	g,F;Q	a3;a0:C	32(F),G;J$16,H,I;D	I,I;w(G)(I),I;C$514,L;z	L,I,L;P$514,L;n	a1;J$18,H,L;D	L,L;d(G)(L),L;P$1,L;r	a5;a1:AL$0,I,a2;C	g,F;Q	a3;a2:
C	F,m+0(FP)
C$1,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn22866(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a4;a3:
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:J$8,H,H;D	H,H;A(G)(H),F
A F,r0+16(FP)
R(T)

TEXT ·Fn23023(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C l2+16(FP),G
k(F),AC;W$1,K,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn23021(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;N	F,a3;C	32(G),I
A	l0+8(FP),L
J$100,L,L;D	L,L;A(I)(L),L
A	l1+12(FP),O
AY$3,O,O;J	O<<2,O,O;J	L,O,L;W$23,L,O;D	O,O;d(I)(O),O;W$40,L,H;C$144,Y;AU	Y,O;n	a0;W$24,L,K;D	K,K;C$4,G;AF	G,(I)(K);D	H,H
C	l2+16(FP),K
C	K,(I)(H);Q	a3;a0:C	G,F
C	l2+16(FP),K
C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn22916(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn23063(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),O;D	H,Y;d(O)(Y),O;Z	O,a2;P$1,O;n	a0;C$4,F;Q	a1;a0:
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
C F,8a;A H,16a;M ·gcasmFwdFn23068(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;N	F,a1;C	K,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn23065(SB);A 40a,F
C	m+0(FP),O
A	40(O),O;N	O,a3;a1:
A F,r0+24(FP)
R(T)
a2:C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn23065(SB);A 40a,F
C	m+0(FP),O
A	40(O),O;Z	O,a4;a3:C	g,F
A F,r0+24(FP)
R(T)
a4:
A F,r0+24(FP)
R(T)

TEXT ·Fn23110(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$10,H,G;D	G,G;w(K)(G),G;AZ$9,G,a0;C	g,H;Q	a3;a0:
C	F,m+0(FP)
A	G,60a;D	H,G;A(K)(G),H;A	H,64a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	60a,H;AZ$2,H,a1;A	64a,H;J	H,F,H;Q	a2;a1:A	64a,K;J	K,F,K;A	K,68a;J$1,K,H
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	68a,K;J	F,K,K;J$1,K,H;a2:J$1,H,H;a3:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn23152(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$16,H,G;D	G,G;d(I)(G),G;Z	G,a1;C	g,H;Q	a2;a1:J$24,H,G;D	G,G;C	·_consts+952(SB),L;A(I)(L),L;s	56(F),(O,Y);A(I)(G),H;q	Y,L;AA	a5;J	L<<4,O,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a4
C	F,m+0(FP)
A	K,l1+12(FP)
C(u),G;C	g,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),I;P$0,F;AB	EQ,H;C	G,F
A	l1+12(FP),K
a2:D	K,K;A	H,(I)(K);A	80(F),H;J$32,H,H;A	H,80(F);C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)
a4:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn23171(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$64,H,I;D	I,I;A(G)(I),I;D	I,L;A(G)(L),L;Z	L,a2;J$13,H,O;D	O,O;d(G)(O),O;N	O,a1;J$32,L,L;D	L,L;A(G)(L),G;s	56(F),(L,O);q	O,G;AA	a4;J	G<<4,L,G;s(G),(G,u);C	Ty4(SB),L;q	L,G;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),G;C	I,H;C$1,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a0;C	32(G),G
A	l0+8(FP),H
Q	a1;a0:
R(T)
a1:J$18,H,F;D	F,F;d(G)(F),K;P$5,K;r	a2;C$1,K;k	K,(G)(F);a2:J$12,H,F;D	F,F;d(G)(F),F;J$19,H,H;D	H,H;k	F,(G)(H)
R(T)
a3:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn23204(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),F;J$16,H,I;D	I,I;w(F)(I),I;J$12,G,L;D	L,L;A(F)(L),L;J$52,H,O;D	O,O;A(F)(O),O;J$40,O,O;D	O,O;A(F)(O),O;W	I,L,L;W$4,O,O;N	O,a0
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	F,32a;A	I,28a;A	L,24a;A	O,20a;M ·gcasmH84(SB);C	32a,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	28a,I;A	24a,L;A	20a,O;a0:Z	O,a1;J$14,H,H;D	H,H;w(F)(H),H;J$16,G,Y;D	Y,Y;J$8,G,f;D	f,f;J$18,G,G;D	G,G;UDIVW	O,L,j;Ad	O,L,j,L;J	I,L,L;P	L,H;t	LT,I,L,H;AF	H,(F)(Y);A(F)(f),I;J	I,H,H;W	K,H,H;J$4,H,H;AF	H,(F)(G)
R(T)
a1:M	Tdiv(SB);AD$0

TEXT ·Fn23287(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
C	32(F),G;q$127,K;Ah	a2;C$16383,I;q	I,K;Ah	a1;C$72057594037927935,I;q	I,K;Ag	a0;A	80(F),I;W$13,I,L;C	g,F;C$1,O;Q	a5;a0:J$8,H,I;D	I,I;k	K,(G)(I);y$8,K,$24,I;AE$128,I,I;J$7,H,L;D	L,L;k	I,(G)(L);y$15,K,$17,I;AE$128,I,I;J$6,H,L;D	L,L;k	I,(G)(L);y$22,K,$10,I;AE$128,I,I;J$5,H,L;D	L,L;k	I,(G)(L);AS$29,K,I;AE$128,I,I;J$4,H,L;D	L,L;k	I,(G)(L);AS$36,K,I;AE$128,I,I;J$3,H,L;D	L,L;k	I,(G)(L);AS$43,K,I;AE$128,I,I;J$2,H,L;D	L,L;k	I,(G)(L);AS$50,K,I;AE$128,I,I;J$1,H,L;D	L,L;k	I,(G)(L);AS$57,K,K;AE$128,K,K;D	H,H;k	K,(G)(H);C$9,F;Q	a3;a1:z$127,K,I;J$1,H,L;D	L,L;k	I,(G)(L);y$7,K,$25,K;AE$128,K,K;D	H,H;k	K,(G)(H);C$2,F
A F,r0+24(FP)
R(T)
a2:D	H,H;k	K,(G)(H);C$1,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)
a4:J$1,O,O;J$1,L,L;C	Y,F;a5:AE$128,K,Y;J	F,I,f;W$10,f,f;D	f,f;k	Y,(G)(f);J$1,F,Y;AS$7,K,K;Ay	K,a4;W$10,I,K;D	K,K;d(G)(K),f;z$127,f,f;k	f,(G)(K);z$3,O,K;P$4,O;Af	a6;C	g,f;Q	ac;a6:C	g,L;a7:J	F,I,I;J	L,H,H;W$10,I,I;Q	a9;a8:W$1,K,K;J$1,H,H;W$1,I,I;a9:D	I,L;d(G)(L),L;D	H,O;k	L,(G)(O);P$1,K;n	a8;aa:C	Y,F;Q	a3;ab:W$4,L,L;ac:J	f,H,j;J$3,L,U;D	U,U;d(G)(U),U;D	j,S;k	U,(G)(S);J$2,L,U;D	U,U;d(G)(U),U;J$1,j,S;D	S,S;k	U,(G)(S);J$1,L,U;D	U,U;d(G)(U),U;J$2,j,S;D	S,S;k	U,(G)(S);D	L,U;d(G)(U),U;J$3,j,j;D	j,j;k	U,(G)(j);J$4,f,f;z$-4,O,j;P	f,j;n	ab;Z	K,aa;At	f,O;J	F,O,O;J$1,O,F;C	f,L;Q	a7

TEXT ·Fn23319(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$4,H,I;D	I,I;A(G)(I),I;D	H,H;A(G)(H),H;J$4,I,L;D	L,L;A	H,(G)(L);J$24,I,H;D	H,H;d(G)(H),H;AL$1,H,a0;J$17,I,H;D	H,H;d(G)(H),H;P$0,K;AB	NE,L;P	H,L;r	a0;C$8,F;Q	a1;a0:J$18,I,H;D	H,H;J$17,I,I;D	I,I;P$2,K;AB	EQ,L;k	L,(G)(H);P$0,K;AB	NE,H;k	H,(G)(I);C	g,F;a1:
A F,r0+16(FP)
R(T)

TEXT ·Fn23406(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$8,H,L;D	L,L;C(I)(L),L;J$16,H,O;D	O,O;C(I)(O),Y;D	G,f;J	Y,f,j;q	j,L;Ah	a1;Z	G,a0;C	I,80a;C	O,72a;C	f,64a;J$4,H,L;D	L,L;A(I)(L),I;J	Y,I,H;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);C	80a,I;C	72a,O;C	64a,f;a0:C(I)(O),F;J	f,F,F;C	F,(I)(O)
R(T)
a1:
C	F,m+0(FP)
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn23379(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a2
R(T)
a2:
R(T)

TEXT ·Fn23443(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C$72,K;C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn22872(SB);A 32a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;N	F,a2
A	l1+12(FP),H
Z	H,a3;C	G,F;C	H,K
A	l0+8(FP),H
C F,8a;X(H,K),16a;M ·gcasmFwdFn22853(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(G),H;J$12,F,K;D	K,K;C	g,(H)(K);D	F,K;C$17179869185,G;C	G,(H)(K);J$20,F,K;D	K,K;A	g,(H)(K);J$8,F,K;D	K,K
A	l1+12(FP),G
A	G,(H)(K);a3:
A F,r0+16(FP)
R(T)

TEXT ·Fn2347(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),G
A l3+28(FP),I
C	32(F),f;D	H,j;C	j,112a;A(f)(j),j;J$16,j,U;D	U,U;A(f)(U),f;z$128,K,U;J$20,j,H;q$0,U;C$3,j;t	EQ,j,g,I;C	f,K;C$1,G;C	g,L;C	g,O;C	g,Y;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;A Y,40a;M ·gcasmFwdFn8957(SB);A 48a,F
C	m+0(FP),f
A	40(f),j;N	j,a0;A	F,108a;C	f,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a1;a0:C	g,F
A F,r0+32(FP)
R(T)
a1:C	32(K),H;C	112a,K;A	108a,G;A	G,(H)(K);J$4,G,K;D	K,K;A(H)(K),K;z$64,K,K
A	l0+8(FP),G
J$8,G,G;D	G,G;P$0,K;C$6,K;C$262,I;t	NE,K,I,K;A	K,(H)(G);C	g,F
A F,r0+32(FP)
R(T)

TEXT ·Fn23521(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;W$16,L,G;A	G,80(F);D	K,O;d(I)(O),O;P$169,O;n	a0;J$40,K,O;D	O,O;A(I)(O),O;N	O,a0
C	F,m+0(FP)
A	L,68a;D	H,L;A(I)(L),H;J$8,K,L;D	L,L;A(I)(L),L;D	G,O;A	L,(I)(O);C$9553300,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn22913(SB)
C	m+0(FP),I
A	40(I),L;N	L,a1;C	I,F;A	68a,L;a0:A	L,80(F);C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn23895(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$8,H,L;D	L,L;A(I)(L),L;J$16,L,O;D	O,O;AF(I)(O),O;AL$31,O,a0;J$8,L,K;D	K,K;A(I)(K),K;Q	a1;a0:
A	G,l2+16(FP)
C$16,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),I
A	l0+8(FP),H
A	l2+16(FP),G
C	F,K
C	m+0(FP),F
a1:Z	K,a2;J$8,K,K;D	K,K;A(I)(K),L;N	L,a2;C	K,64a;D	G,K;A(I)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn22988(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),G;C	64a,I;A	F,(G)(I);N	F,a2;C	K,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn22993(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn23946(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	I,64a;C$28167216,H;C	g,K;C$100,G;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);C	·_consts+960(SB),I;C$1,L;C	64a,O;A	L,(O)(I);C	·_consts+968(SB),I;C$10,L;A	L,(O)(I);s	·_consts+976(SB),(I,L);A(O)(I),I;P$0,I;AB	EQ,I;A	I,(O)(L);s	·_consts+992(SB),(I,L);A(O)(I),I;t	EQ,I,g,I;A	I,(O)(L);C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn24161(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$100,H,I;D	I,I;A(G)(I),I;Z	I,a0;J$96,H,H;D	H,H;A(G)(H),H;Q	a2;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:D	I,L;A(G)(L),L;P	H,L;r	a3;J$12,I,I;D	I,I;A(G)(I),I;N	I,a2;C	g,F;Q	a1;a3:J$4,I,H;D	H,H;A(G)(H),I;N	K,a4;C	I,F;Q	a1;a4:C	g,(G)(H);C	I,F;Q	a1

TEXT ·Fn24277(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;D	H,K;A(F)(K),G;Z	G,a0;J$8,H,I;D	I,I;A(F)(I),L;Q	a2;a0:J$4,H,H;D	H,H;A	g,(F)(H)
R(T)
a1:C	G,L;C	Y,G;a2:D	G,O;A(F)(O),Y;A	L,(F)(O);N	Y,a1;A	G,(F)(I);A	g,(F)(K);Q	a0

TEXT ·Fn24280(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$4,H,G;D	G,G;A(K)(G),G;N	G,a0;C	g,H;Q	a4;a0:J$8,H,I;D	I,I;A(K)(I),I;Z	I,a1;C	g,H;Q	a4;a1:J$16,H,I;D	I,I;A(K)(I),I;J$20,H,H;D	H,H;A(K)(H),H;P	I,H;Ah	a2;C	g,H;Q	a4;a2:AA	a3;C$1,H;Q	a4;a3:J$12,G,H;D	H,H;A(K)(H),H;J$4,G,G;D	G,G;A(K)(G),K;P	H,K;AB	LS,H;a4:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn24293(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A	80(F),Y;A	96(F),f;W	f,Y,f;P$65536,f;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),f;W$32,Y,Y;A	Y,80(F);J$4,H,Y;D	Y,Y;A(f)(Y),H;Z	H,a1;D	H,Y;A(f)(Y),Y;J$32,Y,Y;D	Y,Y;A(f)(Y),Y;s	56(F),(f,j);q	j,Y;AA	a4;J	Y<<4,f,Y;s(Y),(Y,u);C	Ty11(SB),f;q	f,Y;n	a3
C	F,m+0(FP)
C(u),Y;M(Y)
C	m+0(FP),Y
A	40(Y),f;Z	f,a2;C	g,F
A F,r0+32(FP)
R(T)
a1:D	O,H;A	g,(f)(H);C	F,Y;C$56,F;a2:A	80(Y),H;J$32,H,H;A	H,80(Y)
A F,r0+32(FP)
R(T)
a3:C	Y,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn24294(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;A	96(F),Y;W	Y,O,Y;P$65536,Y;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),Y;W$32,O,O;A	O,80(F);J$4,H,O;D	O,O;A(Y)(O),H;Z	H,a1;D	H,O;A(Y)(O),O;J$36,O,O;D	O,O;A(Y)(O),O;s	56(F),(Y,f);q	f,O;AA	a4;J	O<<4,Y,O;s(O),(O,u);C	Ty10(SB),Y;q	Y,O;n	a3
C	F,m+0(FP)
C(u),O;M(O)
C	m+0(FP),O
A	40(O),Y;Z	Y,a2;C	g,F
A F,r0+32(FP)
R(T)
a1:D	L,H;A	g,(Y)(H);C	F,O;C$55,F;a2:A	80(O),H;J$32,H,H;A	H,80(O)
A F,r0+32(FP)
R(T)
a3:C	O,F;C	Y,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn24310(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$4,H,G;D	G,G;J$16,H,I;D	I,I;J$12,H,H;D	H,H;A(F)(G),L;A	K,(F)(G);d(F)(I),G;A(F)(H),H;Q	a1;a0:C	I,K;a1:J$16,K,I;D	I,I;k	G,(F)(I);J$12,K,I;D	I,I;A	H,(F)(I);J$4,K,K;D	K,K;A(F)(K),I;N	I,a0;A	L,(F)(K)
R(T)

TEXT ·Fn24316(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
k(F),AC;Z	H,a0
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	L,l4+24(FP)
A	O,l5+28(FP)
C	32(F),Y;C	g,f;Q	a2;a0:C	g,F
A F,r0+32(FP)
R(T)
a1:C	j,H;a2:D	H,j;A(Y)(j),j;J$40,j,j;D	j,j;A(Y)(j),j;C$16107,U;P	U,j;r	a4;s	56(F),(Y,f);q	f,j;AA	a9;J	j<<4,Y,Y;s(Y),(Y,u);C	Ty10(SB),f;q	f,Y;n	a8;A	H,52a;C(u),Y;C	I,G;C	L,I;C	O,L;M(Y)
C	m+0(FP),O
A	40(O),Y;N	Y,a7;C	32(O),Y
A	l2+16(FP),H
Z	H,a3;A	52a,H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
A	l5+28(FP),O
C	F,f
C	m+0(FP),F
Q	a4;a3:N	F,a5;A	52a,H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
A	l5+28(FP),O
C	F,f
C	m+0(FP),F
a4:J$4,H,j;D	j,j;A(Y)(j),j;N	j,a1;Q	a6;a5:C	F,f;a6:C	f,F
A F,r0+32(FP)
R(T)
a7:C	g,F
A F,r0+32(FP)
R(T)
a8:C	Y,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a9:M	Tbnd(SB);AD$0

TEXT ·Fn24398(SB),$80-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J	G<<4,K,G;J$224,G,L;D	L,L;C(I)(L),O;Ay	O,a0;C	g,H;Q	a5;a0:J$256,K,K;D	K,K;C(I)(K),K;q$0,K;AW	a1;C	g,H;Q	a5;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,44a;C	L,64a;C	K,56a;J$1096,H,H;A	H,40a;C F,8a;A H,16a;M ·gcasmFwdFn25425(SB)
C	m+0(FP),K
C	32(K),K;A	40a,G;D	G,G;C(K)(G),G;C	64a,I;C(K)(I),I;W	I,G,G;C$9223372036854774,I;q	I,G;Aa	a2;C$9223372036854775807,K;Q	a4;a2:CMN	I,G;AH	a3;C$-9223372036854775808,K;Q	a4;a3:C	G,48a
A	l0+8(FP),G
J$1104,G,G;D	G,G;A(K)(G),G;A	44a,I;J$232,I,I;D	I,I;A(K)(I),K;W	K,G,F;C$1000,H;Z H,gcasmdivs240;AQ$1,H;r gcasmdivs240;As H,F,F;B gcasmdivd240;gcasmdivs240:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd240:A	F,K;C	48a,G;C$1000,I;MADD	G,K,I,K;a4:C	56a,H;W	K,H,G;q	H,K;C$-1,H;t	EQ,H,G,H;a5:C	H,F
C F,r0+24(FP)
R(T)

TEXT ·Fn24403(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$168,H,I;D	I,I;A(G)(I),I;Z	I,a0;C	I,K;Q	a4;a0:J$180,H,I;D	I,I;A(G)(I),I;Z	I,a1;C	I,K;Q	a4;a1:P$1,K;n	a2;J$24,H,K;D	K,K;A(G)(K),K;N	K,a4;C$20,F;Q	a3;a2:J$16,H,K;D	K,K;A(G)(K),K;N	K,a4;C$12,F;a3:J	H,F,H;D	H,H;A(G)(H),I;C	I,K;a4:C	K,F
A F,r0+16(FP)
R(T)

TEXT ·Fn24425(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;J$444,G,O;D	O,O;A(L)(O),O;Z	O,a0;C	g,F;Q	a5;a0:
C	F,m+0(FP)
J$440,G,O;D	O,O;A(L)(O),O;C$1048580,Y;AU	Y,O;n	a2
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
J$8,I,I;C	G,H;C	I,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn24427(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;Z	F,a1;C	g,F;Q	a5;a1:C	32(I),L;C	I,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
a2:D	I,O;A(L)(O),Y;J$1,Y,Y;A	Y,(L)(O);C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn24422(SB)
C	m+0(FP),L
A	40(L),L;Z	L,a4;a3:C	g,F
A F,r0+24(FP)
R(T)
a4:C$1,F;a5:
A F,r0+24(FP)
R(T)

TEXT ·Fn24429(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;Z	G,a0;J	H,G,G;C	32(F),I;W$1,G,G;Q	a3;a0:C	g,F;a1:
A F,r0+24(FP)
R(T)
a2:W$1,G,G;a3:P	G,H;Ag	a4;D	G,L;d(I)(L),L;z$255,K,O;P	O,L;n	a2;C	G,F;Q	a1;a4:C	g,F;Q	a1

TEXT ·Fn24435(SB),$48-12
E
C m+0(FP),F
C	32(F),G;C	·_consts+1008(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(G,u);C	Ty4(SB),H;q	H,G;n	a4
C	F,m+0(FP)
C(u),G;C$1,H;C$1032,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a0;Z	F,a1;C	32(G),H;C	g,K;Q	a3;a0:C	g,F
A F,r0+8(FP)
R(T)
a1:
A F,r0+8(FP)
R(T)
a2:J$16,K,K;a3:J	F,K,G;J$8,G,I;D	I,I;A	g,(H)(I);J$12,G,I;D	I,I;A	g,(H)(I);D	G,G;C	g,(H)(G);P$992,K;n	a2;J$1008,F,K;D	K,K;C$9223372036854775807,G;C	G,(H)(K);Q	a1;a4:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AD$0

TEXT ·Fn24698(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	H,a5;C	32(F),G;J$48,H,I;D	I,I;C	·_consts+1016(SB),L;A(G)(L),L;s	56(F),(O,Y);A(G)(I),H;q	Y,L;AA	a9;J	L<<4,O,G;s(G),(G,u);C	Ty6(SB),L;q	L,G;n	a8
C	F,m+0(FP)
A	K,l1+12(FP)
C	I,32a;C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G;C	32a,I;A	g,(G)(I)
A	l1+12(FP),H
N	H,a0;C	g,F;Q	a4;a0:C	·_consts+1024(SB),L;A(G)(L),G;s	56(F),(L,O);q	O,G;AA	a7;J	G<<4,L,G;s(G),(G,u);C	Ty2(SB),L;q	L,G;n	a6;C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(K),H;C	32a,K;A	F,(H)(K);Z	F,a3;C	g,F;Q	a4;a3:C$27,F;a4:
A F,r0+16(FP)
R(T)
a5:C$43,F
A F,r0+16(FP)
R(T)
a6:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a9:M	Tbnd(SB);AD$0

TEXT ·Fn24699(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	H,a5;C	32(F),G;J$56,H,I;D	I,I;C	·_consts+1016(SB),L;A(G)(L),L;s	56(F),(O,Y);A(G)(I),H;q	Y,L;AA	a9;J	L<<4,O,G;s(G),(G,u);C	Ty6(SB),L;q	L,G;n	a8
C	F,m+0(FP)
A	K,l1+12(FP)
C	I,32a;C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G;C	32a,I;A	g,(G)(I)
A	l1+12(FP),H
N	H,a0;C	g,F;Q	a4;a0:C	·_consts+1024(SB),L;A(G)(L),G;s	56(F),(L,O);q	O,G;AA	a7;J	G<<4,L,G;s(G),(G,u);C	Ty2(SB),L;q	L,G;n	a6;C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(K),H;C	32a,K;A	F,(H)(K);Z	F,a3;C	g,F;Q	a4;a3:C$27,F;a4:
A F,r0+16(FP)
R(T)
a5:C$43,F
A F,r0+16(FP)
R(T)
a6:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a9:M	Tbnd(SB);AD$0

TEXT ·Fn24700(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	H,a5;C	32(F),G;J$52,H,I;D	I,I;C	·_consts+1016(SB),L;A(G)(L),L;s	56(F),(O,Y);A(G)(I),H;q	Y,L;AA	a9;J	L<<4,O,G;s(G),(G,u);C	Ty6(SB),L;q	L,G;n	a8
C	F,m+0(FP)
A	K,l1+12(FP)
C	I,32a;C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G;C	32a,I;A	g,(G)(I)
A	l1+12(FP),H
N	H,a0;C	g,F;Q	a4;a0:C	·_consts+1024(SB),L;A(G)(L),G;s	56(F),(L,O);q	O,G;AA	a7;J	G<<4,L,G;s(G),(G,u);C	Ty2(SB),L;q	L,G;n	a6;C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(K),H;C	32a,K;A	F,(H)(K);Z	F,a3;C	g,F;Q	a4;a3:C$27,F;a4:
A F,r0+16(FP)
R(T)
a5:C$43,F
A F,r0+16(FP)
R(T)
a6:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a9:M	Tbnd(SB);AD$0

TEXT ·Fn24784(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$300,H,I;D	I,I;A(G)(I),L;Z	L,a0
A	H,l0+8(FP)
C	I,48a;Q	a3;a0:J$304,H,K;D	K,K;A	g,(G)(K);J$288,H,H;C F,8a;A H,16a;M ·gcasmFwdFn25153(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1
R(T)
a1:
R(T)
a2:
A	l0+8(FP),H
a3:D	L,O;A(G)(O),O;A	O,(G)(I);C	·_consts+1016(SB),O;A(G)(O),G;s	56(F),(O,Y);q	Y,G;AA	a5;J	G<<4,O,G;s(G),(G,u);C	Ty6(SB),O;q	O,G;n	a4;C(u),K;C	L,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G;C	48a,I;A(G)(I),L;N	L,a2
A	l0+8(FP),H
Q	a0;a4:C	G,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AD$0

TEXT ·Fn2479(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),O;Z	O,a1
A	H,l0+8(FP)
C	L,80a;J$32,H,Y;D	Y,Y;A(I)(Y),G;Z	G,a0;C	Y,72a;J$36,H,K;C	O,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn11217(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),G;C	72a,I;A	g,(G)(I);C	80a,I;A(G)(I),O;a0:C	O,H;C$3,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn11207(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),K;C	80a,G;A	g,(K)(G)
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn24803(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$1392,H,I;D	I,I;C$-1,L;C	L,(G)(I);A	80(F),G;A	G,76a;W$32,G,I;A	I,84a;A	I,80(F);W$16,G,K;C$26781864,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn37733(SB);A 24a,F;N	F,a0
C	m+0(FP),K
C	32(K),K;C	K,96a;A	76a,G;W$16,G,I;D	I,I;W$8,G,G;D	G,G;A(K)(G),F;C(K)(I),K;C	K,88a;C$1000,H;Z H,gcasmdivs140;AQ$1,H;r gcasmdivs140;As H,F,F;B gcasmdivd140;gcasmdivs140:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd140:A	76a,I;C	96a,K;C	F,L;C	88a,G
C	m+0(FP),F
Q	a1;a0:
C	m+0(FP),F
A	84a,H;C F,8a;A H,16a;M ·gcasmFwdFn37732(SB);A 24a,F
C	m+0(FP),F
C	32(F),K;A	84a,G;D	G,G;A	76a,I;W$24,I,L;D	L,L;C(K)(G),G;A(K)(L),L;a1:
A	l0+8(FP),H
J$1096,H,O;J$1104,H,Y;D	Y,Y;A	L,(K)(Y);D	O,L;C	G,(K)(L);A	I,80(F);C	O,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn24804(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a4;C	32(G),I
A	l0+8(FP),L
J$1564,L,O;D	O,O;d(I)(O),O;C$17,Y;AU	Y,O;n	a4;A	F,80a;J$280,L,L;D	L,L;A(I)(L),H;C	G,F;C$9843598,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn24731(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	80a,F;a4:
A F,r0+16(FP)
R(T)

TEXT ·Fn24909(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;A	80(F),I;A	I,64a;W$16,I,I;A	I,68a;A	I,80(F);J$16,H,I;D	I,I;A(G)(I),H;C$8746239,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;N	F,a0;C$2,F;Q	a3;a0:C	32(G),L
A	l2+16(FP),O
J$4,O,O;D	O,O;A(L)(O),O;A	68a,I;D	I,Y;A	O,(L)(Y)
A	l0+8(FP),H
C	F,K;C	G,F;C$8635152,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn24833(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;Z	O,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	L,G;a3:A	64a,H;A	H,80(G)
A F,r0+24(FP)
R(T)

TEXT ·Fn24932(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),K;A	96(F),I;W	I,K,I;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
A	G,l2+16(FP)
W$32,K,K;A	K,80(F);C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn24838(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G
A	l2+16(FP),I
J$120,I,L;D	L,L;C	·_consts+1016(SB),O;A(G)(O),O;s	56(F),(Y,f);A(G)(L),H;q	f,O;AA	a6;J	O<<4,Y,G;s(G),(G,u);C	Ty6(SB),O;q	O,G;n	a5;C	L,48a;C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G;C	48a,I;A	g,(G)(I);C	·_consts+1016(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a4;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),H;q	H,G;n	a3;C(u),K
A	l2+16(FP),H
M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
R(T)
a2:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a3:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	G,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn24945(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;A	80(F),I;A	I,64a;W$16,I,I;A	I,68a;A	I,80(F);J$16,H,I;D	I,I;A(G)(I),H;C$8746280,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;N	F,a0;C$2,F;Q	a3;a0:C	32(G),L
A	l2+16(FP),O
J$4,O,O;D	O,O;A(L)(O),O;A	68a,I;D	I,Y;A	O,(L)(Y)
A	l0+8(FP),H
C	F,K;C	G,F;C$8635152,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn24833(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;Z	O,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	L,G;a3:A	64a,H;A	H,80(G)
A F,r0+24(FP)
R(T)

TEXT ·Fn24973(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),O;A	O,100a;W$16,O,Y;A	Y,80(F);W$1,O,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn25035(SB);A 40a,F
C	m+0(FP),O
A	40(O),Y;N	Y,a2;Z	F,a0;A	100a,K;Q	a1;a0:C	32(O),H;A	100a,K;W$1,K,G;D	G,G;d(H)(G),G;AL$0,G,a1
A	l0+8(FP),G
J$277,G,G;D	G,G;w(H)(G),I;AE$32,I,I;AF	I,(H)(G);a1:A	K,80(O)
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn24994(SB),$48-12
E
C m+0(FP),F
C	32(F),G;C	·_consts+1008(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a3;J	G<<4,I,G;s(G),(G,u);C	Ty4(SB),H;q	H,G;n	a2
C	F,m+0(FP)
C(u),G;C$1,H;C$28,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1;Z	F,a0;C	32(G),H;J$24,F,K;D	K,K;AF	g,(H)(K);J$16,F,K;D	K,K;C$-1,G;C	G,(H)(K);J$8,F,K;D	K,K;C$8589934592,G;C	G,(H)(K);J$4,F,K;D	K,K;J$24,F,G;A	G,(H)(K);D	F,K;J$16,F,G;A	G,(H)(K);a0:
A F,r0+8(FP)
R(T)
a1:C	g,F
A F,r0+8(FP)
R(T)
a2:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);AD$0

TEXT ·Fn25063(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;Z	F,a3;A	F,68a;C$24236444,K;C	F,G;C	H,F;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn17991(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;N	F,a0;C	G,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1;C$2,F
A F,r0+24(FP)
R(T)
a0:C	G,F;A	68a,H
A	l1+12(FP),K
A	l2+16(FP),G
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17992(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a1;A	68a,H
A	l0+8(FP),K
C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn17994(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)
a3:C$27,F
A F,r0+24(FP)
R(T)

TEXT ·Fn25073(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),K;A	96(F),I;W	I,K,I;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
A	G,l2+16(FP)
W$32,K,K;A	K,80(F);C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn24838(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G
A	l2+16(FP),I
J$112,I,L;D	L,L;C	·_consts+1016(SB),O;A(G)(O),O;s	56(F),(Y,f);A(G)(L),H;q	f,O;AA	a6;J	O<<4,Y,G;s(G),(G,u);C	Ty6(SB),O;q	O,G;n	a5;C	L,48a;C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G;C	48a,I;A	g,(G)(I);C	·_consts+1016(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a4;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),H;q	H,G;n	a3;C(u),K
A	l2+16(FP),H
M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
R(T)
a2:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a3:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	G,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn25090(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;A	80(F),I;A	I,64a;W$16,I,I;A	I,68a;A	I,80(F);J$16,H,I;D	I,I;A(G)(I),H;C$8746156,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;N	F,a0;C$2,F;Q	a3;a0:C	32(G),L
A	l2+16(FP),O
J$4,O,O;D	O,O;A(L)(O),O;A	68a,I;D	I,Y;A	O,(L)(Y)
A	l0+8(FP),H
C	F,K;C	G,F;C$8635152,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn24833(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;Z	O,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	L,G;a3:A	64a,H;A	H,80(G)
A F,r0+24(FP)
R(T)

TEXT ·Fn25105(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;Z	G,a0;C	32(F),F;W$1,G,G;Q	a2;a0:
R(T)
a1:J$1,H,H;J$1,K,K;W$1,G,G;a2:D	K,I;d(F)(I),L;C	·_consts+1032(SB),O;J	O,L,L;D	L,L;d(F)(L),L;D	H,O;k	L,(F)(O);d(F)(I),I;Z	I,a0;N	G,a1;Q	a0

TEXT ·Fn25106(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;Z	G,a0;C	32(F),F;W$1,G,G;Q	a2;a0:
R(T)
a1:J$1,H,H;J$1,K,K;W$1,G,G;a2:D	K,I;d(F)(I),L;C	·_consts+1040(SB),O;J	O,L,L;D	L,L;d(F)(L),L;D	H,O;k	L,(F)(O);d(F)(I),I;Z	I,a0;N	G,a1;Q	a0

TEXT ·Fn25133(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$488,H,H;D	H,H;A(I)(H),H;Z	H,a0;Q	a2;a0:C	g,F;a1:
A F,r0+24(FP)
R(T)
a2:D	H,L;A(I)(L),L;Z	L,a3;N	K,a4;a3:AE	K,L,O;P$0,O;AB	EQ,O;P$0,G;AB	NE,Y;z	Y,O,O;Q	ad;a4:D	L,O;d(I)(O),O;N	G,a5;C	G,F;C	K,Y;Q	aa;a5:N	O,a6;C	G,F;C	K,Y;Q	aa;a6:J$1,L,Y;C	K,F;C	G,f;Q	a8;a7:J$1,Y,Y;C	j,G;a8:C	·_consts+1032(SB),j;J	O,j,O;D	O,O;d(I)(O),O;D	K,U;d(I)(U),U;J	j,U,j;D	j,j;d(I)(j),j;P	O,j;n	ac;D	Y,O;d(I)(O),O;J$1,K,K;W$1,G,j;Z	O,a9;P$1,G;n	a7;C	F,Y;C	j,G;C	f,F;Q	aa;a9:C	F,Y;C	j,G;C	f,F;aa:N	G,ab;C	Y,K;C	F,G;C$1,O;Q	ad;ab:C	·_consts+1032(SB),G;J	O,G,f;D	f,f;d(I)(f),f;D	K,K;d(I)(K),K;J	G,K,K;D	K,K;d(I)(K),K;P	f,K;AB	EQ,O;C	Y,K;C	F,G;Q	ad;ac:C	F,K;C	f,G;C	g,O;ad:Z	O,ae;J	L,G,O;D	O,O;d(I)(O),O;z$254,O,O;P$58,O;r	af;ae:J$4,H,H;D	H,H;A(I)(H),H;N	H,a2;Q	a0;af:C	L,F;Q	a1

TEXT ·Fn25155(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;y$6,K,$26,G;J$4,H,I;D	I,I;A(F)(I),I;P	G,I;Ah	a0;D	H,I;A(F)(I),I;J	G<<3,I,I;D	I,I;C(F)(I),L;J$8,H,H;D	H,H;D	K,K;C$1,O;AY	K,O,K;AE	K,L,K;C	K,(F)(I);A(F)(H),K;P	G,K;Ah	a0;A	G,(F)(H);a0:
R(T)

TEXT ·Fn25229(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),L;A	L,72a;W$16,L,I;A	I,84a;C	32(F),O;A	I,80(F);C	g,G;Q	a1;a0:C	32(F),O;J$1,L,G;A	80a,L;J$2,L,K
A	l0+8(FP),H
A	84a,I;a1:A	G,76a;A	K,80a;J	G,H,L;D	L,L;d(O)(L),L;D	I,Y;A	L,(O)(Y);C	K,H;C$3,K;C$8432604,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn24725(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a2;A	76a,L;P$31,L;n	a0;A	72a,H;A	H,80(F)
R(T)
a2:
R(T)

TEXT ·Fn25257(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),K;A	96(F),I;W	I,K,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:W$32,K,K;A	K,80(F);Z	G,a1
C	F,m+0(FP)
A	G,l2+16(FP)
J$272,G,K;D	K,K;A(L)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn25070(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l2+16(FP),K
J$276,K,H;C F,8a;A H,16a;M ·gcasmFwdFn25153(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),G;C	·_consts+1016(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a4;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),H;q	H,G;n	a3;C(u),K
A	l2+16(FP),H
M(K)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	K,F;a1:A	80(F),H;J$32,H,H;A	H,80(F)
R(T)
a2:
R(T)
a3:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:Q	a5

TEXT ·Fn25343(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;AE	K,H,G;Z	G,a3;Z	H,a2;Z	K,a1;C	32(F),G;J$4,H,I;D	I,I;A(G)(I),I;J$4,K,L;D	L,L;A(G)(L),L;P	I,L;n	a0;D	H,H;D	K,K;A(G)(H),H;A(G)(K),K;N	I,a7;C	g,F;Q	a5;a0:C	g,F;Q	a4;a1:C	g,F;Q	a4;a2:C	g,F;Q	a4;a3:C$1,F;a4:
A F,r0+16(FP)
R(T)
a5:P$0,F;AB	EQ,F;Q	a4;a6:W$1,I,I;J$1,H,H;J$1,K,K;a7:D	H,L;d(G)(L),L;D	K,O;d(G)(O),O;P	L,O;n	a8;P$1,I;n	a6;C	g,F;Q	a5;a8:W	O,L,F;Q	a5

TEXT ·Fn25405(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;AQ$1,K;r	a4;C	32(F),G;C	·_consts+1048(SB),I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C(u),G;J$1,K,H;M(G)
C	m+0(FP),K
C	32(K),G;A	40(K),I;N	I,a3;Z	F,a1
A	l1+12(FP),H
Z	H,a0;A	F,76a;C	G,80a;C	H,G;C	F,H;C	K,F
A	l0+8(FP),K
C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	76a,F
A	l1+12(FP),H
C	80a,G;a0:J	H,F,H;D	H,H;k	g,(G)(H);Q	a2;a1:C	g,F;a2:
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn25446(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn2322(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C	32(F),K
A	l1+12(FP),G
J$5,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn2322(SB);A 24a,F
C	m+0(FP),K
C	32(K),K
A	l1+12(FP),G
J$3,G,G;D	G,G;w(K)(G),G
A	l0+8(FP),I
J$4,I,L;D	L,L;z$2147483647,F,O;A	O,(K)(L);J$10,I,L;D	L,L;AF	g,(K)(L);J$8,I,L;D	L,L;AF	G,(K)(L);D	I,G;A	68a,I;y$8,I,$24,I;A	I,(K)(G)
R(T)

TEXT ·Fn25481(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$48,H,I;D	I,I;J$1332,K,L;A(G)(I),I;Z	I,a0;J$92,I,O;D	O,O;d(G)(O),O;N	O,a0;J$328,K,O;D	O,O;A(G)(O),G;P	I,G;r	a0
A	H,l0+8(FP)
A	L,48a;A	I,52a;C	I,H;C	L,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn25462(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	48a,H;A	52a,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn25566(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1
A	l0+8(FP),H
A	48a,L;a0:C	H,K;C	L,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn25566(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn25512(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;J$1332,H,H;A	H,64a;C$96,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn25565(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;Z	F,a3;A	F,68a;C	32(G),I;J$85,F,L;D	L,L;C	g,(I)(L);J$80,F,L;D	L,L;C	g,(I)(L);J$72,F,L;D	L,L;C	g,(I)(L);J$64,F,L;D	L,L;C	g,(I)(L);J$56,F,L;D	L,L;C	g,(I)(L);J$16,F,L;D	L,L;k	g,(I)(L);J$12,F,L;D	L,L
A	l2+16(FP),O
A	O,(I)(L);J$10,F,L;D	L,L;AF	g,(I)(L);J$9,F,L;D	L,L;k	g,(I)(L);J$8,F,L;D	L,L;C$8,O;k	O,(I)(L);J$4,F,L;D	L,L
A	l1+12(FP),O
A	O,(I)(L);D	F,L;C$4,O;A	O,(I)(L)
A	l0+8(FP),H
C	F,K;C	G,F;C F,8a;X(H,K),16a;M ·gcasmFwdFn25482(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;Z	F,a2;A	F,60a;C	G,F;A	64a,H;A	68a,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn25566(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a1;a0:C	g,F
A F,r0+24(FP)
R(T)
a1:A	60a,F
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)
a3:C$-901,F
A F,r0+24(FP)
R(T)

TEXT ·Fn25593(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$340,H,G;D	G,G;J$336,H,H;D	H,H;A(K)(G),I;A(K)(H),H;N	H,a1;a0:J$1,I,H;A	H,(K)(G);C	I,F
A F,r0+16(FP)
R(T)
a1:J$28,H,L;D	L,L;A(K)(L),L;D	H,H;P	L,I;t	LO,L,I,I;A(K)(H),H;N	H,a1;Q	a0

TEXT ·Fn25603(SB),$128-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;A	80(F),L;A	L,100a;W$16,L,O;A	O,80(F);W$8,L,O;D	O,O;C	O,112a;C	g,(I)(O);W$8,L,G;C	g,H;C$1000000000,K;C F,8a;A H,16a;C K,24a;A G,32a;M ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),F
C	32(F),I;C	112a,L;C(I)(L),I;AS$1,I,I;C$-8543223759426509416,L;Aj	L,I,I;A	100a,L;A	L,80(F);AS$28,I,I;C	I,104a;Q	a2;a0:C$-39,F
A F,r0+16(FP)
R(T)
a1:C	G,F;a2:
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn25596(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a5;AQ$37,F;n	a4;C	32(K),G
A	l0+8(FP),I
J$76,I,L;D	L,L;A(G)(L),H;J$96,H,L;D	L,L;A(G)(L),G;Z	G,a3;C	K,F;C	104a,K;C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn25744(SB);A 32a,F
C	m+0(FP),G
A	40(G),I;N	I,a5;Z	F,a1;Q	a4;a3:C$-37,F
A F,r0+16(FP)
R(T)
a4:
A F,r0+16(FP)
R(T)
a5:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn25665(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:W$32,G,G;A	G,80(F);N	K,a1;C	F,G;Q	a3;a1:D	K,G;A(L)(G),I;N	I,a2;C	F,G;Q	a3;a2:J$12,H,O;D	O,O;A(L)(O),L;s	56(F),(O,Y);q	Y,L;AA	a6;J	L<<4,O,L;s(L),(L,u);C	Ty3(SB),O;q	O,L;n	a5
C	F,m+0(FP)
C	G,32a;C(u),G;C	H,K;C	I,H;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a4;C	32(G),H;C	32a,K;A	g,(H)(K);a3:A	80(G),H;J$32,H,H;A	H,80(G);C	g,F
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn2570(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2571(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;J$24,H,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;A	F,64a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn25709(SB),$112-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Y
A l7+36(FP),f
A	80(F),j;A	j,96a;W$32,j,K;A	K,100a;A	K,80(F);C	K,H;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn25708(SB);A 48a,F
C	m+0(FP),j
A	40(j),U;N	U,a2;N	F,a0;C	32(j),H;A	96a,K;W$24,K,G;D	G,G;A(H)(G),G
A	l1+12(FP),I
J$8,I,L;D	L,L;A	G,(H)(L);A	100a,G;D	G,G;C(H)(G),G;D	I,I;C	G,(H)(I);Q	a1;a0:A	96a,K;a1:A	K,80(j);P$0,F;AB	NE,F
A F,r0+40(FP)
R(T)
a2:C	g,F
A F,r0+40(FP)
R(T)

TEXT ·Fn25711(SB),$112-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Y
A l7+36(FP),f
A	80(F),j;A	j,96a;W$16,j,K;A	K,100a;A	K,80(F);C	K,H;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn25710(SB);A 48a,F
C	m+0(FP),j
A	40(j),U;N	U,a2;N	F,a0;C	32(j),H;A	96a,K;W$8,K,G;D	G,G;A(H)(G),G
A	l1+12(FP),I
J$8,I,L;D	L,L;A	G,(H)(L);A	100a,G;D	G,G;C(H)(G),G;D	I,I;C	G,(H)(I);Q	a1;a0:A	96a,K;a1:A	K,80(j);P$0,F;AB	NE,F
A F,r0+40(FP)
R(T)
a2:C	g,F
A F,r0+40(FP)
R(T)

TEXT ·Fn25726(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a9;a0:W$32,G,G;A	G,80(F);Z	K,a3
C	F,m+0(FP)
D	K,G;A(L)(G),G;Z	G,a1;J$12,H,I;D	I,I;A(L)(I),I;s	56(F),(L,O);q	O,I;AA	a8;J	I<<4,L,I;s(I),(I,u);C	Ty3(SB),L;q	L,I;n	a7
A	H,l0+8(FP)
A	K,l1+12(FP)
C(u),I;C	H,K;C	G,H;M(I)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),L
A	l0+8(FP),H
A	l1+12(FP),K
a1:J$12,H,G;D	G,G;A(L)(G),G;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty3(SB),I;q	I,G;n	a5;C(u),G;C	H,I;C	K,H;C	I,K;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a4;a2:
R(T)
a3:C	F,G;a4:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a8:M	Tbnd(SB);a9:Q	a9

TEXT ·Fn2576(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2577(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;J$24,H,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;A	F,64a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn25769(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;C	32(F),I;P$65536,G;AH	a0;M Hp6(SB);Q	a5;a0:W$32,K,K;A	K,80(F);Z	H,a1
C	F,m+0(FP)
A	H,l0+8(FP)
J$36,H,K;D	K,K;J$32,H,G;D	G,G;A(I)(K),K;A	K,52a;A(I)(G),K;A	K,48a;C F,8a;A H,16a;M ·gcasmFwdFn25779(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;s	56(F),(G,I);A	48a,L;q	I,L;AA	a4;J	L<<4,G,G;s(G),(G,u);C	Ty3(SB),H;q	H,G;n	a3;C(u),G;A	52a,H
A	l0+8(FP),K
M(G)
C	m+0(FP),G
A	40(G),I;N	I,a2;C	G,F;a1:A	80(F),H;J$32,H,H;A	H,80(F)
R(T)
a2:
R(T)
a3:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:Q	a5

TEXT ·Fn25783(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;P$8,G;Ah	a0;C$8,G;Q	a1;a0:Z	G,a4;a1:P$7,K;Ag	a3;J	K,G,I;C$8,L;W	K,L,L;P$8,I;t	HI,L,G,G;Z	G,a2;C	32(F),I;J	H,K,H;C$24778200,L;J	K,L,K;Q	a7;a2:C	g,F;Q	a5;a3:C$-1,F
A F,r0+24(FP)
R(T)
a4:C$-1,F
A F,r0+24(FP)
R(T)
a5:
A F,r0+24(FP)
R(T)
a6:W$1,G,G;J$1,H,H;J$1,K,K;a7:D	H,L;d(I)(L),L;D	K,O;d(I)(O),O;P	L,O;n	a8;P$1,G;n	a6;C	g,F;Q	a5;a8:W	O,L,F;Q	a5

TEXT ·Fn25802(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
W$1,H,G;P$253,G;Ag	a2;D	H,H;SCVTFD	H,F2;AG	·gcf64_406fe00000000000(SB),F3;FDIVD	F3,F2,F0;An	K,F2;AG	·gcf64_3ee4f8b588e368f1(SB),F3;Ar	F2,F3,F1;C F,8a;FSTPD(F0,F1),16a;M ·gcasmFwdFn37887(SB);AG 32a,F0;AG	·gcf64_406fe00000000000(SB),F2;Ar	F2,F0,F2;AG$(0.5),F3;Av	F3,F2,F2;FRINTMD	F2,F2;Am$(0.0),F2;Aa	a1;AG	·gcf64_41f0000000000000(SB),F0;Am	F2,F0;Ag	a0;C$-1,H;Q	a2;a0:FCVTZSD	F2,H;Q	a2;a1:C	g,H;a2:z$255,H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn25808(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:
C	F,m+0(FP)
W$32,G,G;A	G,80(F);Z	H,a1;J$180,H,G;D	G,G;A(L)(G),G;N	G,a2;a1:C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn25809(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a5;Q	a3;a2:s	56(F),(I,L);q	L,G;AA	a7;J	G<<4,I,G;s(G),(G,u);C	Ty3(SB),I;q	I,G;n	a6;C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a4;a3:
R(T)
a4:C	G,K;a5:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:Q	a8

TEXT ·Fn25824(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:W$32,G,G;A	G,80(F);N	H,a1;C	F,G;Q	a4;a1:N	K,a2;C	F,G;Q	a4;a2:
C	F,m+0(FP)
J$760,H,G;D	G,G;A(L)(G),G;Z	G,a3;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty3(SB),I;q	I,G;n	a5;C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a4
R(T)
a3:C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),G
a4:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn25827(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,G,G;A	G,80(F);Z	H,a1;J$756,H,G;D	G,G;A(L)(G),G;N	G,a2;a1:C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),G
Q	a3;a2:s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a5;C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a4;a3:A	80(G),H;J$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn25836(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),L;W$32,I,I;A	I,80(F);J$192,H,I;D	I,I;A(L)(I),I;Z	I,a1;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a4;C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a2;A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a1:C$8721713,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn25806(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2;M Hp6(SB);Q	a3;a2:
R(T)
a3:Q	a3;a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn2584(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2585(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;J$24,H,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;A	F,64a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn2588(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2589(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;J$24,H,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;A	F,64a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn25905(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
k(F),AC;Z	H,a0;C	32(F),L;J$196,H,O;D	O,O;A	K,(L)(O);J$480,H,O;D	O,O;J$188,H,Y;D	Y,Y;J$192,H,f;D	f,f;P$0,I;C$16688,j;t	NE,I,j,I;A	I,(L)(O);P$0,G;C$16689,I;t	NE,G,I,G;A	G,(L)(Y);A(L)(f),G;Z	G,a0
C	F,m+0(FP)
A	g,(L)(f);C$8908608,K;C F,8a;X(H,K),16a;M ·Fn25808(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn25921(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$8,K,G;D	G,G;A	g,(F)(G);D	K,G;C	g,(F)(G);P$2,H;n	a0;C$1,G;C$4,H;Q	a2;a0:P$3,H;r	a1;P$4,H;n	a3;C$1,H;A	H,(F)(G);a1:J$4,K,H;D	H,H;C$1,G;A	G,(F)(H);C$8,H;a2:J	H,K,H;D	H,H;A	G,(F)(H);a3:
R(T)

TEXT ·Fn25944(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$48,H,G;D	G,G;A	g,(F)(G);J$12,H,G;D	G,G;C$1,I;A	I,(F)(G);J$40,H,G;D	G,G;C$1,I;C	I,(F)(G);D	K,G;A(F)(G),G;D	H,I;A	G,(F)(I);J$4,K,K;D	K,K;C(F)(K),K;J$16,H,G;D	G,G;C	g,(F)(G);J$24,H,G;D	G,G;C	g,(F)(G);J$32,H,G;D	G,G;C	g,(F)(G);J$4,H,H;D	H,H;C	K,(F)(H)
R(T)

TEXT ·Fn2595(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2596(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;J$24,H,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;A	F,64a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn25965(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$12,H,G;D	G,G;A(K)(G),G;N	G,a0;C$1,H;Q	a3;a0:J$168,H,G;D	G,G;A(K)(G),G;Z	G,a1;C$1,H;Q	a3;a1:J$8,H,G;D	G,G;A(K)(G),G;C$825259617,I;P	I,G;r	a2;C$1684632167,I;P	I,G;r	a2;C$1,H;Q	a3;a2:J$140,H,H;D	H,H;A(K)(H),H;P$0,H;AB	NE,H;a3:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn25967(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$8,H,I;D	I,I;A(G)(I),I;Z	I,a0;D	H,H;D	K,K;A(G)(H),H;A(G)(K),K;Q	a3;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:W$1,I,I;J$72,H,H;a3:D	H,L;A(G)(L),L;P	K,L;r	a4;P$1,I;n	a2;C	g,F;Q	a1;a4:C	H,F;Q	a1

TEXT ·Fn26111(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;J$3,H,G;D	G,G;C$2147418112,I;W	G,I,G;D	K,I;q	G,I;Ah	a0;C	g,K;Q	a2;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
J	H,K,K;J$3,K,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;N	F,a1;C	g,K;Q	a2;a1:
C	m+0(FP),H
C	32(H),H
A	l0+8(FP),K
J	K,F,G;J$3,G,G;C	g,I;W	K,I,K;z	K,G,K;W$4,K,G;D	G,G;A	F,(H)(G);a2:C	K,F
A F,r0+16(FP)
R(T)

TEXT ·Fn26118(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$12,H,G;D	G,G;A(I)(G),G;Z	G,a2;J$16,H,L;D	L,L;J$20,H,O;D	O,O;s	56(F),(Y,f);A(I)(L),L;A(I)(O),K;q	f,G;AA	a5;J	G<<4,Y,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a4
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),G;C	L,H;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),H
A	l0+8(FP),K
J$24,K,K;D	K,K;A(H)(K),I;P$0,F;AB	EQ,F;AE	F,I,F;A	F,(H)(K);Q	a3;a1:
R(T)
a2:C	F,G;a3:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a4:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn26126(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
P$0,H;t	GT,H,g,H;P$10,K;r	a1;P$12,K;n	a0;P$4095,H;C$4095,K;t	HS,K,H,F
A F,r0+16(FP)
R(T)
a0:P$255,H;C$255,K;t	HS,K,H,F
A F,r0+16(FP)
R(T)
a1:P$1023,H;C$1023,K;t	HS,K,H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn26172(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
P	H,K;AH	a2;AY$4,K,K;C$13,G;MULW	H,G,G;P	G,K;AH	a1;C$11,G;MULW	H,G,G;P	G,K;Aq	a0;C$24782624,F
A F,r0+16(FP)
R(T)
a0:J	H<<3,H,H;P	K,H;C$24784672,H;C$24783648,K;t	GT,H,K,F
A F,r0+16(FP)
R(T)
a1:C$24781600,F
A F,r0+16(FP)
R(T)
a2:C$24780560,F
A F,r0+16(FP)
R(T)

TEXT ·Fn26181(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a4
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;J$80,H,L;D	L,L;A(I)(L),L;Z	L,a0;J$76,H,L;D	L,L;A(I)(L),L;Z	L,a0;W$4,L,K;D	K,K;A(I)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
a0:J$68,H,L;D	L,L;A(I)(L),L;Z	L,a1;A	L,76a;J$8,L,K;D	K,K;A(I)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
C	32(F),K;A	76a,G;J$12,G,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
a1:J$72,H,L;D	L,L;A(I)(L),L;Z	L,a2;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
a2:J$144,H,L;D	L,L;A(I)(L),I;Z	I,a3;C	L,80a;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn26107(SB)
C	m+0(FP),F
C	32(F),K;C	80a,G;A	g,(K)(G)
A	l0+8(FP),H
a3:C	g,K;C$148,G;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB)
R(T)
a4:
R(T)

TEXT ·Fn26189(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),F;D	G,I;A(F)(I),I;N	I,a0;D	K,G;A	g,(F)(G);J$4,H,H;D	H,H;A(F)(H),H;C$128,G;W	H,G,H;Q	a2;a0:J$4,G,G;D	G,G;D	H,I;A(F)(I),I;D	K,L;A(F)(G),G;A	I,(F)(L);N	G,a1;C	g,H;Q	a2;a1:J$4,H,H;D	H,H;A(F)(H),H;J	H,I,H;C$128,G;W	H,G,H;a2:J$4,K,K;D	K,K;A	H,(F)(K)
R(T)

TEXT ·Fn2631(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$32,H,H;D	H,H;A(K)(H),H;J$16,H,G;D	G,G;A(K)(G),I;AL$31,I,a0;C$-1,H;Q	a3;a0:J$8,H,L;D	L,L;A(K)(L),L;P	I,L;AW	a1;C$-1,H;Q	a3;a1:J$4,H,L;D	L,L;A(K)(L),L;P	I,L;AW	a2;C$-1,H;Q	a3;a2:D	H,H;A(K)(H),H;J	I,H,H;D	H,H;d(K)(H),H;J$1,I,I;A	I,(K)(G);a3:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn26404(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;C$32,I;Q	a1;a0:J$24,G,L;D	L,L;C(F)(L),L;J$24,H,O;D	O,O;C	L,(F)(O);J$16,G,L;D	L,L;C(F)(L),L;J$16,H,O;D	O,O;C	L,(F)(O);J$8,G,L;D	L,L;C(F)(L),L;J$8,H,O;D	O,O;C	L,(F)(O);D	G,L;C(F)(L),L;D	H,O;C	L,(F)(O);J	H,K,H;W$1,I,I;a1:N	I,a0
R(T)

TEXT ·Fn26408(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C$16,I;Q	a1;a0:J$24,G,L;D	L,L;C(F)(L),L;J$24,H,O;D	O,O;C	L,(F)(O);J$16,G,L;D	L,L;C(F)(L),L;J$16,H,O;D	O,O;C	L,(F)(O);J$8,G,L;D	L,L;C(F)(L),L;J$8,H,O;D	O,O;C	L,(F)(O);D	G,L;C(F)(L),L;D	H,O;C	L,(F)(O);J	K<<1,H,H;W$1,I,I;a1:N	I,a0
R(T)

TEXT ·Fn26416(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;C$16,I;Q	a1;a0:J$24,G,L;D	L,L;C(F)(L),L;J$24,H,O;D	O,O;C	L,(F)(O);J$16,G,L;D	L,L;C(F)(L),L;J$16,H,O;D	O,O;C	L,(F)(O);J$8,G,L;D	L,L;C(F)(L),L;J$8,H,O;D	O,O;C	L,(F)(O);D	G,L;C(F)(L),L;D	H,O;C	L,(F)(O);J	H,K,H;W$1,I,I;a1:N	I,a0
R(T)

TEXT ·Fn26417(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;C$64,I;Q	a1;a0:J$24,G,L;D	L,L;C(F)(L),L;J$24,H,O;D	O,O;C	L,(F)(O);J$16,G,L;D	L,L;C(F)(L),L;J$16,H,O;D	O,O;C	L,(F)(O);J$8,G,L;D	L,L;C(F)(L),L;J$8,H,O;D	O,O;C	L,(F)(O);D	G,L;C(F)(L),L;D	H,O;C	L,(F)(O);J	H,K,H;W$1,I,I;a1:N	I,a0
R(T)

TEXT ·Fn26422(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;C$8,I;Q	a1;a0:J$24,G,L;D	L,L;C(F)(L),L;J$24,H,O;D	O,O;C	L,(F)(O);J$16,G,L;D	L,L;C(F)(L),L;J$16,H,O;D	O,O;C	L,(F)(O);J$8,G,L;D	L,L;C(F)(L),L;J$8,H,O;D	O,O;C	L,(F)(O);D	G,L;C(F)(L),L;D	H,O;C	L,(F)(O);J	H,K,H;W$1,I,I;a1:N	I,a0
R(T)

TEXT ·Fn26428(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C$8,I;Q	a1;a0:J$24,G,L;D	L,L;C(F)(L),L;J$24,H,O;D	O,O;C	L,(F)(O);J$16,G,L;D	L,L;C(F)(L),L;J$16,H,O;D	O,O;C	L,(F)(O);J$8,G,L;D	L,L;C(F)(L),L;J$8,H,O;D	O,O;C	L,(F)(O);D	G,L;C(F)(L),L;D	H,O;C	L,(F)(O);J	K<<1,H,H;W$1,I,I;a1:N	I,a0
R(T)

TEXT ·Fn26429(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C$32,I;Q	a1;a0:J$24,G,L;D	L,L;C(F)(L),L;J$24,H,O;D	O,O;C	L,(F)(O);J$16,G,L;D	L,L;C(F)(L),L;J$16,H,O;D	O,O;C	L,(F)(O);J$8,G,L;D	L,L;C(F)(L),L;J$8,H,O;D	O,O;C	L,(F)(O);D	G,L;C(F)(L),L;D	H,O;C	L,(F)(O);J	K<<1,H,H;W$1,I,I;a1:N	I,a0
R(T)

TEXT ·Fn26434(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C$4,I;Q	a1;a0:J$24,G,L;D	L,L;C(F)(L),L;J$24,H,O;D	O,O;C	L,(F)(O);J$16,G,L;D	L,L;C(F)(L),L;J$16,H,O;D	O,O;C	L,(F)(O);J$8,G,L;D	L,L;C(F)(L),L;J$8,H,O;D	O,O;C	L,(F)(O);D	G,L;C(F)(L),L;D	H,O;C	L,(F)(O);J	K<<1,H,H;W$1,I,I;a1:N	I,a0
R(T)

TEXT ·Fn26462(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;C	g,G;Q	a1;a0:J	G,I,L;D	L,L;d(F)(L),L;C$72340172838076673,O;AI	O,L,L;J$8,H,Y;D	Y,Y;C	L,(F)(Y);D	H,Y;C	L,(F)(Y);J	H,K,H;J$1,G,G;a1:P$64,G;n	a0
R(T)

TEXT ·Fn265(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);J$28,H,G;D	G,G;A(I)(G),G;N	G,a1;J$16,H,G;D	G,G;A(I)(G),H;J$20,H,G;D	G,G;A(I)(G),G;J$56,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a4;A	H,52a;C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a3;A	52a,G;W$16,G,H;C	F,G;C	K,F;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn261(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;Q	a2;a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),K;N	K,a3;C	H,G;a2:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a3:
R(T)
a4:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn2650(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,I;A(G)(I),G;s	56(F),(L,O);q	O,G;AA	a8;J	G<<4,L,G;s(G),(G,u);C	Ty2(SB),L;q	L,G;n	a7
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	I,32a;C(u),G;C	K,H;M(G)
C	m+0(FP),K
A	40(K),G;N	G,a1;AQ$1,F;n	a0;C	g,F;Q	a4;a0:C	32(K),G
A	l0+8(FP),I
D	I,I;AY$8,F,L;A	L,(G)(I);C	32a,L;A(G)(L),G;s	56(K),(L,O);q	O,G;AA	a6;J	G<<4,L,G;s(G),(F,u);C	Ty2(SB),H;q	H,F;n	a5;C	I,32a;C(u),G;C	K,F
A	l1+12(FP),H
M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:AQ$1,F;n	a3;C	g,F;Q	a4;a3:C	32(K),H;C	32a,K;A(H)(K),G;J	F,G,G;A	G,(H)(K);C$1,F;a4:
A F,r0+16(FP)
R(T)
a5:C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a8:M	Tbnd(SB);AD$0

TEXT ·Fn2664(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C$1,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn2665(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),I;A	68a,H;J$24,H,L;D	L,L;A(I)(L),I;s	56(G),(L,O);q	O,I;AA	a6;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a5;A	F,64a;C(u),K;C	G,F;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn2670(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$32,G,L;D	L,L;AG(I)(L),F0;D	K,L;AG(I)(L),F1;D	G,L;AG(I)(L),F2;J$8,K,K;D	K,K;AG(I)(K),F3;J$16,G,K;D	K,K;AG(I)(K),F4;D	H,K;J$40,G,L;D	L,L;J$8,G,O;D	O,O;J$24,G,G;D	G,G;J$8,H,H;D	H,H;Ar	F1,F2,F2;Ar	F3,F4,F4;Av	F2,F4,F2;Av	F2,F0,F0;AG	F0,(I)(K);AG(I)(L),F0;AG(I)(O),F2;AG(I)(G),F4;Ar	F1,F2,F1;Ar	F3,F4,F2;Av	F1,F2,F1;Av	F1,F0,F0;AG	F0,(I)(H);C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn2677(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2678(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;J$24,H,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;A	F,64a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn26775(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;Z	K,a3;J$155,H,K;D	K,K;d(G)(K),K;AL$7,K,a0;C	g,H;Q	a2;a0:J$16,H,K;D	K,K;k(G)(K),K;P$0,K;Aa	a1;C	g,H;Q	a2;a1:J$3,H,H;D	H,H;d(G)(H),H;W$9,H,H;z$255,H,H;P$3,H;AB	LO,H;a2:C	H,F
A F,r0+16(FP)
R(T)
a3:J$2,H,H;D	H,H;d(G)(H),H;W$9,H,H;z$255,H,H;P$3,H;AB	LO,F
A F,r0+16(FP)
R(T)

TEXT ·Fn2679(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;W$16,L,G;A	G,80(F);D	G,L;A	K,(I)(L);C$4,H;C$9740302,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn2709(SB)
C	m+0(FP),F
A	40(F),I;N	I,a3
A	l0+8(FP),H
N	H,a0;C	g,I;Q	a1;a0:C	32(F),I;J$184,H,L;D	L,L;A(I)(L),I;a1:N	I,a2;C$3,H;C$9808257,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn2709(SB)
C	m+0(FP),F
A	40(F),I;N	I,a3;C$99,H;C F,8a;A H,16a;M ·gcasmFwdFn37793(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3;M Hp6(SB);Q	a5;a2:C	I,H;C$1,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn14365(SB)
C	m+0(FP),G
A	40(G),G;N	G,a3;M Hp6(SB);Q	a4;a3:
R(T)
a4:Q	a4;a5:Q	a5

TEXT ·Fn26816(SB),$176-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),Y;J$1,H,f;C$4,O;Q	a1;a0:A	f,164a;A	O,148a;D	I,j;d(Y)(j),H;D	G,j;d(Y)(j),K;W$3,f,j;A	j,132a;D	j,j;d(Y)(j),G;W$2,f,j;A	j,128a;D	j,j;d(Y)(j),I;W$1,f,j;A	j,124a;D	j,j;d(Y)(j),L;D	f,f;d(Y)(f),O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26810(SB);A 40a,F
C	m+0(FP),Y
C	32(Y),f
A	l4+24(FP),j
D	j,j;d(f)(j),K;C	F,H;A	132a,G;A	128a,I;A	124a,L;A	164a,O;C	Y,F;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26811(SB)
C	m+0(FP),F
C	32(F),Y
A	l1+12(FP),K
A	164a,f;J	f,K,f;A	148a,j;W$1,j,O
A	l0+8(FP),H
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
a1:N	O,a0;J	K<<2,H,f;J$1,f,f;C$4,O;Q	a3;a2:A	f,160a;A	O,144a;D	I,j;d(Y)(j),H;D	G,j;d(Y)(j),K;W$3,f,j;A	j,120a;D	j,j;d(Y)(j),G;W$2,f,j;A	j,116a;D	j,j;d(Y)(j),I;W$1,f,j;A	j,112a;D	j,j;d(Y)(j),L;D	f,f;d(Y)(f),O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26810(SB);A 40a,F
C	m+0(FP),Y
C	32(Y),f
A	l4+24(FP),j
D	j,j;d(f)(j),K;C	F,H;A	120a,G;A	116a,I;A	112a,L;A	160a,O;C	Y,F;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26811(SB)
C	m+0(FP),F
C	32(F),Y
A	l1+12(FP),K
A	160a,f;J	f,K,f;A	144a,j;W$1,j,O
A	l0+8(FP),H
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
a3:N	O,a2;J	K<<3,H,f;J$1,f,f;C$4,O;Q	a5;a4:A	f,156a;A	O,140a;D	I,j;d(Y)(j),H;D	G,j;d(Y)(j),K;W$3,f,j;A	j,108a;D	j,j;d(Y)(j),G;W$2,f,j;A	j,104a;D	j,j;d(Y)(j),I;W$1,f,j;A	j,100a;D	j,j;d(Y)(j),L;D	f,f;d(Y)(f),O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26810(SB);A 40a,F
C	m+0(FP),Y
C	32(Y),f
A	l4+24(FP),j
D	j,j;d(f)(j),K;C	F,H;A	108a,G;A	104a,I;A	100a,L;A	156a,O;C	Y,F;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26811(SB)
C	m+0(FP),F
C	32(F),Y
A	l1+12(FP),K
A	156a,f;J	f,K,f;A	140a,j;W$1,j,O
A	l0+8(FP),H
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
a5:N	O,a4;AY$2,K,f;J	f<<1,f,f;J	H,f,f;J$1,f,f;C$4,H;Q	a7;a6:A	f,152a;A	H,136a;D	I,j;d(Y)(j),H;D	G,j;d(Y)(j),K;W$3,f,j;A	j,96a;D	j,j;d(Y)(j),G;W$2,f,j;A	j,92a;D	j,j;d(Y)(j),I;W$1,f,j;A	j,88a;D	j,j;d(Y)(j),L;D	f,f;d(Y)(f),O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26810(SB);A 40a,F
C	m+0(FP),Y
C	32(Y),f
A	l4+24(FP),j
D	j,j;d(f)(j),K;C	F,H;A	96a,G;A	92a,I;A	88a,L;A	152a,O;C	Y,F;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26811(SB)
C	m+0(FP),F
C	32(F),Y
A	l1+12(FP),K
A	152a,f;J	f,K,f;A	136a,j;W$1,j,H
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
a7:N	H,a6
R(T)

TEXT ·Fn26825(SB),$16-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Y
A l7+36(FP),f
W	I,G,G;J$1,G,G;W	L,O,O;J$1,O,O;W	I,K,K;J$1,K,K;W	L,Y,Y;J$1,Y,Y;W	I,H,H;J$1,H,H;W	L,f,I;J$1,I,I;P$3,G;AB	LO,G;P$3,O;AB	LO,L;z	L,G,G;P$3,K;AB	LO,K;z	K,G,K;P$3,Y;AB	LO,G;z	G,K,K;P$3,H;AB	LO,H;z	H,K,H;P$3,I;AB	LO,K;z	H,K,H;C	g,K;W	H,K,F
A F,r0+40(FP)
R(T)

TEXT ·Fn26829(SB),$352-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;W$3,H,U;C$4,O;Q	a1;a0:A	U,204a;A	O,188a;D	I,S;d(j)(S),H;D	G,S;d(j)(S),K;D	U,S;d(j)(S),G;A	G,172a;J$1,U,S;A	S,168a;D	S,S;d(j)(S),I;A	I,164a;J$2,U,S;A	S,160a;D	S,S;d(j)(S),L;A	L,156a;J$3,U,S;A	S,152a;D	S,S;d(j)(S),O;A	O,148a;J$4,U,S;A	S,144a;D	S,S;d(j)(S),Y;A	Y,140a;J$5,U,U;A	U,136a;D	U,U;d(j)(U),f;A	f,132a;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn26818(SB);A 48a,F;A	F,220a
C	m+0(FP),F
C	32(F),j
A	l4+24(FP),U
D	U,U;d(j)(U),j;k	j,119a;A	172a,H;A	164a,K;A	156a,G;A	148a,I;A	140a,L;A	132a,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26819(SB);A 40a,F;d	119a,K;A	220a,H;C	F,G;A	204a,I;A	168a,L;A	160a,O;A	152a,Y;A	144a,f;A	136a,j
C	m+0(FP),F
C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;A j,48a;M ·gcasmFwdFn26820(SB)
C	m+0(FP),F
C	32(F),j
A	l1+12(FP),K
A	204a,U;J	U,K,U;A	188a,S;W$1,S,O
A	l0+8(FP),H
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
a1:N	O,a0;J	K<<2,H,U;W$3,U,U;C$4,O;Q	a3;a2:A	U,200a;A	O,184a;D	I,S;d(j)(S),H;D	G,S;d(j)(S),K;D	U,S;d(j)(S),G;A	G,128a;J$1,U,S;A	S,124a;D	S,S;d(j)(S),I;A	I,120a;J$2,U,S;A	S,340a;D	S,S;d(j)(S),L;A	L,336a;J$3,U,S;A	S,332a;D	S,S;d(j)(S),O;A	O,328a;J$4,U,S;A	S,324a;D	S,S;d(j)(S),Y;A	Y,320a;J$5,U,U;A	U,316a;D	U,U;d(j)(U),f;A	f,312a;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn26818(SB);A 48a,F;A	F,216a
C	m+0(FP),F
C	32(F),j
A	l4+24(FP),U
D	U,U;d(j)(U),j;k	j,119a;A	128a,H;A	120a,K;A	336a,G;A	328a,I;A	320a,L;A	312a,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26819(SB);A 40a,F;d	119a,K;A	216a,H;C	F,G;A	200a,I;A	124a,L;A	340a,O;A	332a,Y;A	324a,f;A	316a,j
C	m+0(FP),F
C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;A j,48a;M ·gcasmFwdFn26820(SB)
C	m+0(FP),F
C	32(F),j
A	l1+12(FP),K
A	200a,U;J	U,K,U;A	184a,S;W$1,S,O
A	l0+8(FP),H
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
a3:N	O,a2;J	K<<3,H,U;W$3,U,U;C$4,O;Q	a5;a4:A	U,196a;A	O,180a;D	I,S;d(j)(S),H;D	G,S;d(j)(S),K;D	U,S;d(j)(S),G;A	G,308a;J$1,U,S;A	S,304a;D	S,S;d(j)(S),I;A	I,300a;J$2,U,S;A	S,296a;D	S,S;d(j)(S),L;A	L,292a;J$3,U,S;A	S,288a;D	S,S;d(j)(S),O;A	O,284a;J$4,U,S;A	S,280a;D	S,S;d(j)(S),Y;A	Y,276a;J$5,U,U;A	U,272a;D	U,U;d(j)(U),f;A	f,268a;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn26818(SB);A 48a,F;A	F,212a
C	m+0(FP),F
C	32(F),j
A	l4+24(FP),U
D	U,U;d(j)(U),j;k	j,119a;A	308a,H;A	300a,K;A	292a,G;A	284a,I;A	276a,L;A	268a,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26819(SB);A 40a,F;d	119a,K;A	212a,H;C	F,G;A	196a,I;A	304a,L;A	296a,O;A	288a,Y;A	280a,f;A	272a,j
C	m+0(FP),F
C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;A j,48a;M ·gcasmFwdFn26820(SB)
C	m+0(FP),F
C	32(F),j
A	l1+12(FP),K
A	196a,U;J	U,K,U;A	180a,S;W$1,S,O
A	l0+8(FP),H
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
a5:N	O,a4;AY$2,K,U;J	U<<1,U,U;J	H,U,U;W$3,U,U;C$4,H;Q	a7;a6:A	U,192a;A	H,176a;D	I,S;d(j)(S),H;D	G,S;d(j)(S),K;D	U,S;d(j)(S),G;A	G,264a;J$1,U,S;A	S,260a;D	S,S;d(j)(S),I;A	I,256a;J$2,U,S;A	S,252a;D	S,S;d(j)(S),L;A	L,248a;J$3,U,S;A	S,244a;D	S,S;d(j)(S),O;A	O,240a;J$4,U,S;A	S,236a;D	S,S;d(j)(S),Y;A	Y,232a;J$5,U,U;A	U,228a;D	U,U;d(j)(U),f;A	f,224a;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn26818(SB);A 48a,F;A	F,208a
C	m+0(FP),F
C	32(F),j
A	l4+24(FP),U
D	U,U;d(j)(U),j;k	j,119a;A	264a,H;A	256a,K;A	248a,G;A	240a,I;A	232a,L;A	224a,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn26819(SB);A 40a,F;d	119a,K;A	208a,H;C	F,G;A	192a,I;A	260a,L;A	252a,O;A	244a,Y;A	236a,f;A	228a,j
C	m+0(FP),F
C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;A j,48a;M ·gcasmFwdFn26820(SB)
C	m+0(FP),F
C	32(F),j
A	l1+12(FP),K
A	192a,U;J	U,K,U;A	176a,S;W$1,S,H
A	l2+16(FP),G
A	l3+20(FP),I
A	l4+24(FP),L
a7:N	H,a6
R(T)

TEXT ·Fn2687(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
AE	H,K,I;AE	I,G,I;AZ$31,I,a5;N	H,a0;C	g,H;Q	a4;a0:N	K,a1;C	g,H;Q	a4;a1:N	G,a2;C	g,H;Q	a4;a2:C$2147483647,I;UDIVW	K,I,K;P	K,H;Aa	a3;C$1,H;Q	a4;a3:UDIVW	G,K,K;P	K,H;AB	GT,H;a4:C	H,F
A F,r0+24(FP)
R(T)
a5:C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn2688(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2689(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;J$24,H,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;A	F,64a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn26964(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),K;Z	K,a1;C	·_consts+1056(SB),I;J	H,I,H;D	H,H;A(G)(H),H;N	H,a0;C$1,F
A F,r0+16(FP)
R(T)
a0:J$16,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;C	·_consts+1064(SB),I;J	H,I,I;D	I,I;d(G)(I),I;D	K,L;A	I,(G)(L);C	·_consts+1072(SB),I;J	H,I,I;D	I,I;d(G)(I),I;J$4,K,L;D	L,L;A	I,(G)(L);C	·_consts+1080(SB),I;J	H,I,H;D	H,H;d(G)(H),H;J$8,K,K;D	K,K;A	H,(G)(K);C	g,F
A F,r0+16(FP)
R(T)
a1:C$8,F
A F,r0+16(FP)
R(T)

TEXT ·Fn26988(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
Z	H,a1;AL$31,K,a0;C$4096,H;W	K,H,H;D	H,H;C	g,K;W	H>>13,K,F
A F,r0+16(FP)
R(T)
a0:J$4096,K,H;y$13,H,$19,F
A F,r0+16(FP)
R(T)
a1:AL$31,K,a2;C$8192,H;W	K,H,H;D	H,H;C	g,K;W	H>>14,K,H;Q	a3;a2:J$8192,K,K;y$14,K,$18,H;a3:J	H,H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn2702(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2700(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;J$24,H,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;A	F,64a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn2703(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),K;A	96(F),G;W	G,K,G;P$65536,G;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,K,K;A	K,80(F);C F,8a;A H,16a;M ·gcasmFwdFn2638(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;N	F,a1;C	g,F;Q	a4;a1:A	F,68a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn2704(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;A	68a,H;J$24,H,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;A	F,64a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	64a,F;a4:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn27032(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;P$8,L;Ag	a0;J$4048,K,H;D	H,H;A(O)(H),H;D	H,H;A(O)(H),H;J$155,H,H;D	H,H;w(O)(H),H;C$1336,L;AM	L,K,G,K;z$7,H,H;C$76,G;AM	G,K,H,H;J$136,H,H;Q	a1;a0:J$3544,H,H;a1:W$11,I,K;P$5,K;AW	a3;P$1,K;Ag	a2;C$3,I;Q	a6;a2:P$2,K;AH	a6;Q	a5;a3:P$17,I;n	a4;C$9,I;Q	a6;a4:P$18,I;n	a5;C$10,I;Q	a6;a5:P$4,I;n	a6;C$3,I;a6:J	I<<2,H,H;D	H,H;A(O)(H),F
A F,r0+32(FP)
R(T)

TEXT ·Fn27034(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;P$8,L;Ag	a0;J$4048,K,H;D	H,H;A(O)(H),H;D	H,H;A(O)(H),H;J$155,H,H;D	H,H;w(O)(H),H;C$1336,L;AM	L,K,G,K;z$7,H,H;C$76,G;AM	G,K,H,H;J$744,H,H;Q	a1;a0:C$7192,K;J	K,H,H;a1:W$11,I,K;P$5,K;AW	a3;P$1,K;Ag	a2;C$3,I;Q	a6;a2:P$2,K;AH	a6;Q	a5;a3:P$17,I;n	a4;C$9,I;Q	a6;a4:P$18,I;n	a5;C$10,I;Q	a6;a5:P$4,I;n	a6;C$3,I;a6:J	I<<2,H,H;D	H,H;A(O)(H),F
A F,r0+32(FP)
R(T)

TEXT ·Fn27074(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$456,H,G;D	G,G;A(K)(G),G;P$7,G;n	a0;C	g,H;Q	a3;a0:AU$248,G;r	a1;C	g,H;Q	a3;a1:J$1,G,G;z$15,G,G;J	G<<2,H,G;J$216,G,G;D	G,G;A(K)(G),G;AQ$1,G;n	a2;C	g,H;Q	a3;a2:J	G<<2,H,H;J$396,H,H;D	H,H;A(K)(H),H;a3:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn27077(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+1088(SB),I;J	I,H,I;D	I,I;A(G)(I),K;A	K,40a;C	g,I;Q	a1;a0:C	32(F),G;C	48a,L;A	g,(G)(L);A	44a,L;J$4,L,I
A	l0+8(FP),H
A	40a,K;a1:P$32,I;r	a2;A	I,44a;J	H,I,I;J$396,I,I;D	I,I;C	I,48a;A(G)(I),H;C F,8a;X(H,K),16a;M ·gcasmFwdFn27079(SB)
C	m+0(FP),F
A	40(F),G;Z	G,a0
R(T)
a2:
R(T)

TEXT ·Fn27119(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+1096(SB),I;J	H,I,H;D	H,H;A(G)(H),H;J$77,H,H;D	H,H;d(G)(H),H;Z	H,a0;C	g,H;Q	a4;a0:J$12,K,H;D	H,H;d(G)(H),H;P$1,H;r	a1;C$1,H;Q	a4;a1:J$4048,K,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;J$155,H,K;D	K,K;d(G)(K),K;AL$7,K,a2;C	g,H;Q	a4;a2:J$16,H,K;D	K,K;k(G)(K),K;P$0,K;Aa	a3;C	g,H;Q	a4;a3:J$3,H,H;D	H,H;d(G)(H),H;P$13,H;AB	EQ,H;a4:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn27141(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),F;J	G<<1,H,H;s	·_consts+1104(SB),(G,I);J	H,G,G;D	G,G;w(F)(G),L;J	K<<2,I,I;D	I,I;A(F)(I),I;C	·_consts+1120(SB),O;J	K<<2,O,K;D	K,K;A(F)(K),K;AM	I,L,K,K;AF	K,(F)(G);z$65520,K,K;y$4,K,$28,K;C	·_consts+1128(SB),G;J	H,G,H;D	H,H;AF	K,(F)(H)
R(T)

TEXT ·Fn27238(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+1136(SB),G;J	H,G,G;D	G,G;A(K)(G),G;P$1,G;Ah	a0;C$1,H;Q	a4;a0:Z	G,a1;C	g,H;Q	a4;a1:C	·_consts+1144(SB),G;J	H,G,G;D	G,G;d(K)(G),G;Z	G,a2;C	g,H;Q	a4;a2:D	H,G;A(K)(G),G;C	·_consts+1152(SB),I;J	G,I,G;D	G,G;A(K)(G),G;N	G,a3;C	g,H;Q	a4;a3:C	·_consts+1160(SB),G;J	H,G,H;D	H,H;d(K)(H),H;P$1,H;AB	NE,H;a4:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn27242(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;C	K,40a;A(G)(K),I;N	I,a0;J$2984,H,I;A	I,(G)(K);a0:C	G,48a;A	I,36a;J$2976,H,K;D	K,K;A(G)(K),K;A	K,32a;W	H,I,K;W$2984,K,F;C$168,H;Z H,gcasmdivs88;AQ$1,H;r gcasmdivs88;As H,F,F;B gcasmdivd88;gcasmdivs88:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd88:A	32a,K;P	K,F;AA	a1;A	36a,I;J$168,I,H;C	40a,K;C	48a,G;A	H,(G)(K);Q	a2;a1:C	g,I;a2:C	I,F
A F,r0+16(FP)
R(T)

TEXT ·Fn27367(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;C	I,80a;A	80(F),I;A	I,72a;W$592,I,L;A	L,80(F);W$588,I,I;A	I,76a;J$1076,H,K;C	I,H;C$588,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
A	l1+12(FP),I
D	I,I;C	80a,L;A(L)(I),I;A	72a,O;W$172,O,O;D	O,O;SCVTFWS	I,F0;Aw$(10.0),F1;FDIVS	F1,F0,F0;Aw	F0,(L)(O)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),I
A	40(I),L;Z	L,a0;C	g,F
A F,r0+16(FP)
R(T)
a0:A	72a,H;A	H,80(I)
A F,r0+16(FP)
R(T)

TEXT ·Fn27513(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
D	K,L;C	g,O;Q	a1;a0:C	Y,O;a1:J$1,O,Y;AS$7,L,L;Ay	L,a0;P	K,I;AA	a2;C	g,Y;Q	a5;a2:W	K,I,I;P	I,H;Ah	a3;C	g,Y;Q	a5;a3:J	H,O,L;J$1,L,O;P	O,I;AA	a4;C	g,Y;Q	a5;a4:Z	K,a5;A	Y,68a;J	L,G,I;J$1,I,I;J	H,G,L;C	I,H;C	K,G;C	L,K;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	68a,Y;a5:C	Y,F
A F,r0+24(FP)
R(T)

TEXT ·Fn27529(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;s	·_consts+1168(SB),(O,Y);J	L,O,O;D	O,O;J	H<<2,Y,Y;D	Y,Y;d(F)(Y),Y;AY$2,K,f;A(F)(O),O;P$0,I;t	NE,f,Y,I;Q	a1;a0:D	O,Y;k	I,(F)(Y);J$1,O,O;W$1,K,K;a1:N	K,a0;s	·_consts+1184(SB),(K,I);J	L,K,K;D	K,K;J	H<<2,I,H;D	H,H;d(F)(H),H;AY$2,G,I;t	NE,I,H,H;A(F)(K),K;Q	a3;a2:D	K,I;k	H,(F)(I);J$1,K,K;W$1,G,G;a3:N	G,a2
R(T)

TEXT ·Fn276(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$28,H,I;D	I,I;A(G)(I),I;N	I,a1;J$16,H,F;D	F,F;A(G)(F),F;W$12,F,H;D	H,H;A(G)(H),H;W$6,F,I;D	I,I;d(G)(I),I;W$7,F,F;D	F,F;d(G)(F),F;J	F,I,F;z$3,F,F;P	F,H;r	a0;J$8,K,I;D	I,I;C$4,L;A	L,(G)(I);D	K,K;W	F,H,F;A	F,F;C	F,(G)(K);a0:
R(T)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a2
R(T)
a2:
R(T)

TEXT ·Fn27607(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;A	H,H;z$31,H,H;C$1,I;AY	H,I,L;C$399376,O;AU	L,O;r	a0;C	g,I;Q	a2;a0:C$99848,O;AU	L,O;r	a1;C	K,I;Q	a2;a1:P$0,K;C$2,L;t	NE,I,L,I;N	G,a2;C	32(F),G;C$394756,L;AS	H,L,H;z$1,H,H;AE	K<<1,H,H;C	·_consts+1200(SB),K;J	K,H,H;D	H,H;d(G)(H),I;a2:z$255,I,F
A F,r0+24(FP)
R(T)

TEXT ·Fn27632(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;N	K,a2;C	32(F),F;D	H,K;w(F)(K),G;AL$0,G,a0;AF	G,G;P$0,G;C$1,I;C$-1,L;t	LE,I,L,O;J	O,G,G;AF	G,(F)(K);Q	a1;a0:C$1,I;C$-1,L;a1:J$2,H,H;D	H,H;w(F)(H),K;C	K,G;AL$0,G,a2;AF	K,K;P$0,K;t	LE,I,L,G;J	G,K,K;AF	K,(F)(H);a2:
R(T)

TEXT ·Fn27635(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$128,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$128,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>14,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27641(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$64,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$128,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>13,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27644(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$128,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$64,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>13,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27647(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$64,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$64,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>12,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27650(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$32,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$64,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>11,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27653(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$64,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$32,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>11,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27656(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$32,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$32,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>10,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27659(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$16,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$32,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>9,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27662(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$32,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$16,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>9,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27665(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$16,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$16,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>8,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27668(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$8,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$16,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>7,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27671(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$16,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$8,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>7,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27674(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$8,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$8,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>6,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27677(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$4,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$8,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>5,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27680(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$8,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$4,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>5,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27683(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$4,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$4,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>4,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27686(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$16,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$4,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>6,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27689(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$4,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$16,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>6,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27692(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$32,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$8,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>8,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27695(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$8,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$32,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>8,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27698(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$64,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$16,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>10,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27701(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	H,K,H;J	G,I,G;J$1,Y,Y;a1:P$16,Y;r	a4;C	g,S;Q	a3;a2:J	H,S,V;D	V,V;d(f)(V),V;J	G,S,c;D	c,c;d(f)(c),c;W	c,V,V;J	U,V,U;AM	V,j,V,j;J$1,S,S;a3:P$64,S;n	a2;Q	a0;a4:W$4,O,H;D	H,H;A	U,(f)(H);D	L,H;A	j,(f)(H);W$4,O,H;D	H,H;A(f)(H),H;A	O,80(F);AI	H,H,H;W	H>>10,j,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27712(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$128,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>14,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27713(SB),$16-40
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Y
A l7+36(FP),f
C	32(F),j;A	80(F),U;W$16,U,S;A	S,80(F);W$8,U,V;D	V,V;C	g,(j)(V);D	S,S;C	g,(j)(S);J	H,H,H;J	G,G,G;P$0,O;t	GT,O,g,O;P$0,L;t	GT,L,g,L;C	g,c;C	g,l;C	g,v;Q	a1;a0:A	AV,AN;J	K<<1,H,H;J	I<<1,G,G;J	l,AN,l;J$1,c,c;C	AJ,L;a1:P	O,c;r	a4;C	L,AJ;C	g,AN;C	g,AV;Q	a3;a2:J	AN,H,Ac;D	Ac,Ac;w(j)(Ac),Ac;J	G,AN,AO;D	AO,AO;w(j)(AO),AO;W	AO,Ac,Ac;MULW	Ac,Ac,AO;D	AO,AO;J	AV,Ac,AV;J	AO,v,v;W$1,L,L;J$2,AN,AN;a3:N	L,a2;Q	a0;a4:C	l,(j)(S);W$8,U,H;D	H,H;C	v,(j)(H);C(j)(V),H;D	Y,K;A	H,(j)(K);C(j)(S),H;D	f,K;A	H,(j)(K);A	U,80(F)
R(T)

TEXT ·Fn2772(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$24,H,G;D	G,G;C	G,64a;A(K)(G),G;J$16,H,I;D	I,I;A(K)(I),K;At	K,K;y$30,K,$1,K;W	K,G,K;AY$4,K,K;J$64,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,60a;C	32(K),G;J$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C	g,(G)(I);J$16,F,H;A	H,56a;C	K,F
A	l0+8(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),K;A	60a,H;J$40,H,G;D	G,G;A	g,(K)(G);C	64a,G;A(K)(G),G;Z	G,a4
A	l0+8(FP),I
J$19,I,L;D	L,L;d(K)(L),L;AL$1,L,a0;J$216,I,L;D	L,L;A(K)(L),L;N	L,a1;a0:J$32,I,L;Q	a2;a1:C	·_consts(SB),O;A(K)(O),O;J	L,O,O;D	O,O;A(K)(O),L;a2:D	L,L;A(K)(L),L;D	I,I;d(K)(I),I;J$48,H,O;J	G<<4,L,Y;P$1,I;n	ab;z$3,G,I;N	I,a9;Q	a5;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:C F,8a;A H,16a;M ·gcasmFwdFn14160(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3;A	56a,F
A F,r0+16(FP)
R(T)
a5:W$1,G,G;z$268435455,G,G;P$3,G;AA	a7;Q	a4;a6:J$64,O,O;C	G,L;a7:J$8,L,G;D	G,G;C(K)(G),G;J$8,O,I;D	I,I;C	G,(K)(I);D	L,G;C(K)(G),G;D	O,I;C	G,(K)(I);J$24,L,G;D	G,G;C(K)(G),G;J$24,O,I;D	I,I;C	G,(K)(I);J$16,L,G;D	G,G;C(K)(G),G;J$16,O,I;D	I,I;C	G,(K)(I);J$40,L,G;D	G,G;C(K)(G),G;J$40,O,I;D	I,I;C	G,(K)(I);J$32,L,G;D	G,G;C(K)(G),G;J$32,O,I;D	I,I;C	G,(K)(I);J$48,L,G;D	G,G;C(K)(G),G;J$48,O,I;D	I,I;C	G,(K)(I);J$56,L,G;D	G,G;C(K)(G),G;J$56,O,I;D	I,I;C	G,(K)(I);J$64,L,G;P	G,Y;n	a6;Q	a4;a8:W$1,I,I;a9:J$8,L,f;D	f,f;C(K)(f),f;J$8,O,j;D	j,j;C	f,(K)(j);D	L,f;C(K)(f),f;D	O,j;C	f,(K)(j);J$16,O,O;J$16,L,L;P$1,I;n	a8;Q	a5;aa:J$16,O,O;C	G,L;ab:J$4,L,G;D	G,G;A(K)(G),G;D	L,I;A(K)(I),I;J$8,L,f;D	f,f;A(K)(f),f;J$8,O,j;D	j,j;A	f,(K)(j);J$4,O,j;D	j,j;A	G,(K)(j);D	O,G;A	I,(K)(G);AU$65280,f;r	ac;D	I,G;A(K)(G),I;J$1,I,I;A	I,(K)(G);ac:J$12,L,G;D	G,G;A(K)(G),G;J$12,O,I;D	I,I;A	G,(K)(I);J$16,L,G;P	G,Y;n	aa;Q	a4

TEXT ·Fn27725(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$128,L;C$64,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>13,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27734(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$64,L;C$128,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>13,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27743(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$64,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>12,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27752(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$64,L;C$32,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>11,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27761(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$32,L;C$64,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>11,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27770(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$32,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>10,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27779(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$32,L;C$16,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>9,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27788(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$16,L;C$32,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>9,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27797(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$16,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>8,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27806(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$16,L;C$8,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>7,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27815(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$8,L;C$16,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>7,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27824(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$8,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>6,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27833(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$8,L;C$4,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>5,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27842(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$4,L;C$8,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>5,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27851(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$4,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>4,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27860(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$4,L;C$16,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>6,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27869(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$16,L;C$4,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>6,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27878(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$8,L;C$32,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>8,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27887(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$32,L;C$8,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>8,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27896(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$16,L;C$64,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>10,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn27905(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),j;A	80(F),U;A	U,96a;W$16,U,S;A	S,100a;W$32,U,f;A	f,80(F);W$24,U,S;D	S,S;C	S,112a;C	g,(j)(S);D	f,S;C	S,104a;C	g,(j)(S);W$24,U,Y;C$64,L;C$16,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),j
C	32(j),U;C	112a,S;C(U)(S),S
A	l4+24(FP),V
D	V,V;A	S,(U)(V);C	104a,S;C(U)(S),S;A	96a,c;W$4,c,l;D	l,l;A	S,(U)(l);A	100a,S;A	S,80(j);W$4,c,S;D	S,S;A(U)(S),S;A(U)(V),U;A	c,80(j);AI	S,S,j;W	j>>10,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28016(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$16,G,G;J$16,I,I;J$1,Y,Y;a1:P$4,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$16,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>4,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28019(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$16,G,G;J$16,I,I;J$1,Y,Y;a1:P$8,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$16,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>5,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28021(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$32,G,G;J$32,I,I;J$1,Y,Y;a1:P$4,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$32,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>5,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28023(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$32,G,G;J$32,I,I;J$1,Y,Y;a1:P$8,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$32,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>6,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28025(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$32,G,G;J$32,I,I;J$1,Y,Y;a1:P$16,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$32,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>7,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28027(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$64,G,G;J$64,I,I;J$1,Y,Y;a1:P$8,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$64,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>7,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28029(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$64,G,G;J$64,I,I;J$1,Y,Y;a1:P$16,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$64,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>8,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28031(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$64,G,G;J$64,I,I;J$1,Y,Y;a1:P$32,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$64,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>9,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28033(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$128,G,G;J$128,I,I;J$1,Y,Y;a1:P$16,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$128,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>9,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28035(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$128,G,G;J$128,I,I;J$1,Y,Y;a1:P$32,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$128,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>10,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28037(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$128,G,G;J$128,I,I;J$1,Y,Y;a1:P$64,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$128,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>11,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28039(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$256,G,G;J$256,I,I;J$1,Y,Y;a1:P$32,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$256,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>11,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28041(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$256,G,G;J$256,I,I;J$1,Y,Y;a1:P$64,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$256,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>12,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28043(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$256,G,G;J$256,I,I;J$1,Y,Y;a1:P$128,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$256,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>13,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28045(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$512,G,G;J$512,I,I;J$1,Y,Y;a1:P$64,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$512,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>13,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28047(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$512,G,G;J$512,I,I;J$1,Y,Y;a1:P$128,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$512,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>14,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28049(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$16,G,G;J$16,I,I;J$1,Y,Y;a1:P$16,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$16,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>6,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28051(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$64,G,G;J$64,I,I;J$1,Y,Y;a1:P$4,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$64,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>6,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28053(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$32,G,G;J$32,I,I;J$1,Y,Y;a1:P$32,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$32,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>8,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28055(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$128,G,G;J$128,I,I;J$1,Y,Y;a1:P$8,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$128,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>8,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28057(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$64,G,G;J$64,I,I;J$1,Y,Y;a1:P$64,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$64,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>10,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28059(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16,O,Y;C	32(F),f;A	Y,80(F);C	g,Y;C	g,j;C	g,U;Q	a1;a0:J	S,K,H;J$256,G,G;J$256,I,I;J$1,Y,Y;a1:P$16,Y;r	a5;C	H,S;C	g,V;Q	a3;a2:AM	c,U,c,U;J	j,c,j;J$4,V,V;J$1,H,H;a3:P$256,V;r	a0;J	G,V,c;D	c,c;A(f)(c),c;J	I,V,l;D	l,l;A(f)(l),l;D	H,v;d(f)(v),v;Ad	v,c,l,c;AL$31,c,a4;C$2048,l;W	c,l,c;D	c,c;C	g,v;W	c>>12,v,c;Q	a2;a4:J$2048,c,l;y$12,l,$20,c;C$2048,l;C	g,v;Q	a2;a5:D	L,H;A	U,(f)(H);W$4,O,K;D	K,K;A	j,(f)(K);W$4,O,K;D	K,K;A(f)(K),K;A(f)(H),H;A	O,80(F);AI	K,K,K;W	K>>10,H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28061(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$4,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>4,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28065(SB),$16-40
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Y
A l7+36(FP),f
A	80(F),j;W$16,j,U;C	32(F),S;A	U,80(F);AY$2,L,V;J	H,H,H;C	g,c;C	g,l;C	g,v;Q	a1;a0:J	L<<2,G,G;J	L<<2,I,I;J	K<<1,AJ,H;J$1,c,c;a1:P	c,O;r	a5;C	H,AJ;C	g,AN;Q	a3;a2:MULW	AV,AV,AP;D	AP,AP;A	AV,AV;J	v,AP,v;J	l,AV,l;J$2,H,H;J$4,AN,AN;a3:P	V,AN;r	a0;J	G,AN,AV;D	AV,AV;A(S)(AV),AV;J	I,AN,Ac;D	Ac,Ac;A(S)(Ac),Ac;D	H,AO;w(S)(AO),AO;Ad	AO,AV,Ac,AV;AL$31,AV,a4;C$2048,Ac;W	AV,Ac,AV;D	AV,AV;C	g,AO;W	AV>>12,AO,AV;Q	a2;a4:J$2048,AV,Ac;y$12,Ac,$20,AV;C$2048,Ac;C	g,AO;Q	a2;a5:D	U,H;C	v,(S)(H);W$8,j,K;D	K,K;C	l,(S)(K);W$8,j,K;D	K,K;C(S)(K),K;J$2,K,K;AS$2,K,K;D	f,G;A	K,(S)(G);C(S)(H),H;J$8,H,H;AS$4,H,H;D	Y,K;A	H,(S)(K);A	j,80(F)
R(T)

TEXT ·Fn28067(SB),$16-40
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Y
A l7+36(FP),f
A	80(F),j;W$16,j,U;C	32(F),S;A	U,80(F);AY$2,L,V;J	H,H,H;C	g,c;C	g,l;C	g,v;Q	a1;a0:J	L<<2,G,G;J	L<<2,I,I;J	K<<1,AJ,H;J$1,c,c;a1:P	c,O;r	a5;C	H,AJ;C	g,AN;Q	a3;a2:MULW	AV,AV,AP;D	AP,AP;A	AV,AV;J	v,AP,v;J	l,AV,l;J$2,H,H;J$4,AN,AN;a3:P	V,AN;r	a0;J	G,AN,AV;D	AV,AV;A(S)(AV),AV;J	I,AN,Ac;D	Ac,Ac;A(S)(Ac),Ac;D	H,AO;w(S)(AO),AO;Ad	AO,AV,Ac,AV;AL$31,AV,a4;C$2048,Ac;W	AV,Ac,AV;D	AV,AV;C	g,AO;W	AV>>12,AO,AV;Q	a2;a4:J$2048,AV,Ac;y$12,Ac,$20,AV;C$2048,Ac;C	g,AO;Q	a2;a5:D	U,H;C	v,(S)(H);W$8,j,K;D	K,K;C	l,(S)(K);W$8,j,K;D	K,K;C(S)(K),K;J$8,K,K;AS$4,K,K;D	f,G;A	K,(S)(G);C(S)(H),H;J$128,H,H;AS$8,H,H;D	Y,K;A	H,(S)(K);A	j,80(F)
R(T)

TEXT ·Fn28071(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$4,L;C$8,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>5,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28077(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$8,L;C$4,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>5,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28083(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$8,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>6,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28089(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$8,L;C$16,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>7,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28095(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$16,L;C$8,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>7,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28101(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$16,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>8,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28107(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$16,L;C$32,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>9,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28113(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$32,L;C$16,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>9,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28119(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$32,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>10,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28125(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$32,L;C$64,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>11,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28131(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$64,L;C$32,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>11,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28137(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$64,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>12,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28143(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$64,L;C$128,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>13,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28149(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$128,L;C$64,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>13,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28155(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$128,L;C	L,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>14,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28161(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$4,L;C$16,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>6,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28167(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$16,L;C$4,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>6,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28173(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$8,L;C$32,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>8,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28179(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$32,L;C$8,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>8,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28185(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$16,L;C$64,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>10,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28191(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),j;A	j,108a;W$16,j,U;A	U,112a;W$32,j,Y;A	Y,116a;A	Y,80(F);W$24,j,f;C$64,L;C$16,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),j
C	32(j),U;A	108a,S;W$24,S,V;D	V,V;C(U)(V),V;W$4,S,c;D	c,c;A	V,(U)(c);A	116a,V;D	V,V;C(U)(V),V
A	l4+24(FP),c
D	c,c;A	V,(U)(c);A	112a,V;A	V,80(j);W$4,S,V;D	V,V;A(U)(V),V;A(U)(c),U;A	S,80(j);AI	V,V,j;W	j>>10,U,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28205(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$64,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$128,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28211(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$32,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$128,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28217(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$64,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$64,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28223(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$32,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$64,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28229(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$16,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$64,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28235(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$32,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$32,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28241(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$16,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$32,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28247(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$32,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28253(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$16,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$16,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28259(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$16,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28269(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$8,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28287(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$4,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28294(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$16,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$8,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28302(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$32,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$16,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28307(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,j;A	j,(F)(Y);J$4,O,O;C	f,H;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;C	H,f;C	g,j;C	g,U;Q	a3;a2:J	K<<1,H,H;J	I<<1,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	H,S,V;D	V,V;d(F)(V),V;J	Y,S,c;D	c,c;d(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$1,S,S;a5:P$64,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28316(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$32768,O,Y;C	32(F),f;A	Y,80(F);J	G,G,G;J	L,L,L;z$-2,Y,Y;C	Y,j;C	g,U;Q	a1;a0:J	I<<1,G,G;J$256,L,L;J$256,Y,Y;J$1,U,U;a1:P$128,U;r	a4;C	g,S;C$128,V;Q	a3;a2:J	L,S,c;D	c,c;w(f)(c),c;J	G,S,l;D	l,l;w(f)(l),l;J	l,c,c;J$1,c,c;y$1,c,$31,c;J	Y,S,l;D	l,l;AF	c,(f)(l);J$2,S,S;W$1,V,V;a3:N	V,a2;Q	a0;a4:J	H,H,H;C	g,G;C	g,I;Q	a6;a5:J	K<<1,H,H;J$256,j,j;J$1,G,G;a6:P$128,G;r	a9;C	g,L;Q	a8;a7:J	H,L,Y;D	Y,Y;w(f)(Y),Y;J	j,L,U;D	U,U;w(f)(U),U;W	U,Y,Y;A	Y,U;AR	U->31,Y,Y;W	U->31,Y,Y;J	I,Y,I;J$2,L,L;a8:P$256,L;n	a7;Q	a5;a9:A	O,80(F);C	I,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28319(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$64,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$256,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28322(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16384,O,Y;C	32(F),f;A	Y,80(F);J	G,G,G;J	L,L,L;z$-2,Y,Y;C	Y,j;C	g,U;Q	a1;a0:J	I<<1,G,G;J$256,L,L;J$256,Y,Y;J$1,U,U;a1:P$64,U;r	a4;C	g,S;C$128,V;Q	a3;a2:J	L,S,c;D	c,c;w(f)(c),c;J	G,S,l;D	l,l;w(f)(l),l;J	l,c,c;J$1,c,c;y$1,c,$31,c;J	Y,S,l;D	l,l;AF	c,(f)(l);J$2,S,S;W$1,V,V;a3:N	V,a2;Q	a0;a4:J	H,H,H;C	g,G;C	g,I;Q	a6;a5:J	K<<1,H,H;J$256,j,j;J$1,G,G;a6:P$64,G;r	a9;C	g,L;Q	a8;a7:J	H,L,Y;D	Y,Y;w(f)(Y),Y;J	j,L,U;D	U,U;w(f)(U),U;W	U,Y,Y;A	Y,U;AR	U->31,Y,Y;W	U->31,Y,Y;J	I,Y,I;J$2,L,L;a8:P$256,L;n	a7;Q	a5;a9:A	O,80(F);C	I,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28325(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$32,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$256,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28328(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$16384,O,Y;C	32(F),f;A	Y,80(F);J	G,G,G;J	L,L,L;z$-2,Y,Y;C	Y,j;C	g,U;Q	a1;a0:J	I<<1,G,G;J$128,L,L;J$128,Y,Y;J$1,U,U;a1:P$128,U;r	a4;C	g,S;C$64,V;Q	a3;a2:J	L,S,c;D	c,c;w(f)(c),c;J	G,S,l;D	l,l;w(f)(l),l;J	l,c,c;J$1,c,c;y$1,c,$31,c;J	Y,S,l;D	l,l;AF	c,(f)(l);J$2,S,S;W$1,V,V;a3:N	V,a2;Q	a0;a4:J	H,H,H;C	g,G;C	g,I;Q	a6;a5:J	K<<1,H,H;J$128,j,j;J$1,G,G;a6:P$128,G;r	a9;C	g,L;Q	a8;a7:J	H,L,Y;D	Y,Y;w(f)(Y),Y;J	j,L,U;D	U,U;w(f)(U),U;W	U,Y,Y;A	Y,U;AR	U->31,Y,Y;W	U->31,Y,Y;J	I,Y,I;J$2,L,L;a8:P$128,L;n	a7;Q	a5;a9:A	O,80(F);C	I,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28331(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$64,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$128,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28334(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;W$8192,O,Y;C	32(F),f;A	Y,80(F);J	G,G,G;J	L,L,L;z$-2,Y,Y;C	Y,j;C	g,U;Q	a1;a0:J	I<<1,G,G;J$128,L,L;J$128,Y,Y;J$1,U,U;a1:P$64,U;r	a4;C	g,S;C$64,V;Q	a3;a2:J	L,S,c;D	c,c;w(f)(c),c;J	G,S,l;D	l,l;w(f)(l),l;J	l,c,c;J$1,c,c;y$1,c,$31,c;J	Y,S,l;D	l,l;AF	c,(f)(l);J$2,S,S;W$1,V,V;a3:N	V,a2;Q	a0;a4:J	H,H,H;C	g,G;C	g,I;Q	a6;a5:J	K<<1,H,H;J$128,j,j;J$1,G,G;a6:P$64,G;r	a9;C	g,L;Q	a8;a7:J	H,L,Y;D	Y,Y;w(f)(Y),Y;J	j,L,U;D	U,U;w(f)(U),U;W	U,Y,Y;A	Y,U;AR	U->31,Y,Y;W	U->31,Y,Y;J	I,Y,I;J$2,L,L;a8:P$128,L;n	a7;Q	a5;a9:A	O,80(F);C	I,F
A F,r0+32(FP)
R(T)

TEXT ·Fn28337(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$32,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$128,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28343(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$16,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$128,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28349(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$32,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$64,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28355(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$16,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$64,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28361(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$64,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28367(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$16,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$32,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28373(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$32,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28383(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$16,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28401(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$8,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28408(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$16,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$16,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28416(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$32,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$32,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28421(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;Q	a1;a0:J	L,O,Y;D	Y,Y;J	U,U,f;A	f,(F)(Y);J$4,O,O;a1:P$16,O;r	a6;J	G,O,Y;D	Y,Y;A(F)(Y),Y;J	H,H,f;J	Y,Y,Y;C	g,j;C	g,U;Q	a3;a2:J	K<<2,f,f;J	I<<2,Y,Y;J$1,j,j;a3:P$8,j;r	a0;C	g,S;Q	a5;a4:J	f,S,V;D	V,V;w(F)(V),V;J	Y,S,c;D	c,c;w(F)(c),c;W	c,V,V;A	V,c;AR	c->31,V,V;W	c->31,V,V;J	U,V,U;J$2,S,S;a5:P$128,S;n	a4;Q	a2;a6:
R(T)

TEXT ·Fn28550(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	I,80a;J$12,H,L;D	L,L;A(I)(L),L;AY$3,L,G;A	G,76a;MULW	L,G,L;Z	L,a0;D	H,O;A(I)(O),H;C	g,K;C	L,G;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,G;C	80a,I;a0:Z	G,a1;J$8,H,L;D	L,L;A(I)(L),H;C	g,K;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,G;C	80a,I;a1:Z	G,a2;J$4,H,L;D	L,L;A(I)(L),H;C	g,K;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);a2:
R(T)

TEXT ·Fn2858(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;D	K,G;A(F)(G),I;At	I,I;A	I,(F)(G);y$24,I,$8,I;J$3,H,L;D	L,L;k	I,(F)(L);J$2,K,K;D	K,K;w(F)(K),K;J$2,H,I;D	I,I;k	K,(F)(I);A(F)(G),K;y$8,K,$24,K;J$1,H,I;D	I,I;k	K,(F)(I);A(F)(G),K;D	H,H;k	K,(F)(H);A	g,(F)(G)
R(T)

TEXT ·Fn2859(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;D	K,G;A(F)(G),I;At	I,I;A	I,(F)(G);y$24,I,$8,I;D	H,L;k	I,(F)(L);J$2,K,K;D	K,K;w(F)(K),K;J$1,H,I;D	I,I;k	K,(F)(I);A(F)(G),K;y$8,K,$24,K;J$2,H,I;D	I,I;k	K,(F)(I);A(F)(G),K;J$3,H,H;D	H,H;k	K,(F)(H);A	g,(F)(G)
R(T)

TEXT ·Fn28604(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$88,H,I;D	I,I;A(G)(I),I;N	I,a6;J$5,K,H;D	H,H;d(G)(H),H;P$1,H;r	a0;C	g,H;Q	a5;a0:J$4,K,H;D	H,H;d(G)(H),H;Z	H,a1;C	g,H;Q	a5;a1:J$3,K,H;D	H,H;d(G)(H),H;Z	H,a2;C	g,H;Q	a5;a2:J$2,K,H;D	H,H;d(G)(H),H;Z	H,a3;C	g,H;Q	a5;a3:J$1,K,H;D	H,H;d(G)(H),H;Z	H,a4;C	g,H;Q	a5;a4:D	K,H;d(G)(H),H;AR$1,H,H;a5:C	H,F
A F,r0+16(FP)
R(T)
a6:J$92,H,H;D	H,H;A(G)(H),F
A F,r0+16(FP)
R(T)

TEXT ·Fn28610(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+1208(SB),G;J	H,G,G;D	G,G;d(K)(G),G;C$253,I;AU	I,G;n	a0;C$1,H;Q	a4;a0:C	·_consts+1216(SB),G;J	H,G,G;D	G,G;d(K)(G),G;Z	G,a1;C$1,H;Q	a4;a1:C	·_consts+1224(SB),G;J	H,G,G;D	G,G;d(K)(G),G;Z	G,a2;C$1,H;Q	a4;a2:C	·_consts+1232(SB),G;J	H,G,G;D	G,G;d(K)(G),G;P$1,G;r	a3;C	g,H;Q	a4;a3:C	·_consts+1240(SB),G;J	H,G,H;D	H,H;A(K)(H),H;P$0,H;AB	EQ,H;a4:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn29084(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C F,8a;A H,16a;M ·gcasmFwdFn27568(SB);A 24a,F
C	m+0(FP),K
C	32(K),K;N	F,a0
A	l0+8(FP),G
C	g,H;Q	a3;a0:C	·_consts+1248(SB),H
A	l0+8(FP),G
J	G,H,H;D	H,H;A(K)(H),H;Z	H,a1;C	g,H;Q	a3;a1:C	·_consts+1160(SB),H;J	G,H,H;D	H,H;d(K)(H),H;P$1,H;n	a2;C$1,H;Q	a3;a2:C	·_consts+1256(SB),H;J	G,H,H;D	H,H;A(K)(H),H;P$1,H;AB	GT,H;a3:N	H,a4;C	g,H;Q	a9;a4:C	·_consts+1264(SB),H;J	G,H,H;D	H,H;A(K)(H),H;P$1,H;r	a5;C	g,H;Q	a9;a5:C	·_consts+1272(SB),H;J	G,H,H;D	H,H;A(K)(H),H;P$0,H;AW	a6;C	g,H;Q	a9;a6:C	·_consts+1280(SB),H;J	G,H,H;D	H,H;A(K)(H),H;Z	H,a7;C	g,H;Q	a9;a7:C	·_consts+1208(SB),H;J	G,H,H;D	H,H;d(K)(H),H;C$253,I;AU	I,H;n	a8;C	g,H;Q	a9;a8:C	·_consts+1288(SB),H;J	G,H,H;D	H,H;A(K)(H),H;P$0,H;AB	EQ,H;a9:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn29104(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;P$32,H;AW	a0;C$25379968,G;J	H,G,G;Q	a2;a0:W$1,H,G;y$5,G,$27,G;P$16,G;Af	a1;C$16,G;a1:C$25380016,I;J	G,I,G;a2:C	32(F),I;D	G,G;k(I)(G),F;C	·_consts+1296(SB),G;J	F<<1,G,G;D	G,G;AF(I)(G),G;D	K,K;W	G,H,H;A	H,(I)(K)
A F,r0+16(FP)
R(T)

TEXT ·Fn29115(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;A	H,H;z$31,H,H;C$1,I;AY	H,I,L;C$399376,O;AU	L,O;r	a0;C	g,I;Q	a2;a0:C$99848,O;AU	L,O;r	a1;C	K,I;Q	a2;a1:P$0,K;C$2,L;t	NE,I,L,I;N	G,a2;C	32(F),G;C$394756,L;AS	H,L,H;z$1,H,H;AE	K<<1,H,H;C	·_consts+1304(SB),K;J	K,H,H;D	H,H;d(G)(H),I;a2:z$255,I,F
A F,r0+24(FP)
R(T)

TEXT ·Fn29143(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;C	·_consts+1312(SB),L;J	H,L,L;D	L,L;A(I)(L),L;J$4,H,O;D	O,O;A(I)(O),O;P	L,O;Aa	a0;D	K,K;A	L,(I)(K);C	·_consts+1320(SB),K;J	H,K,K;D	K,K;A(I)(K),L;J$1,L,L;A	L,(I)(K);C	·_consts+1312(SB),K;J	H,K,H;D	H,H;A(I)(H),K;J	K,G,K;A	K,(I)(H);a0:AB	GT,F
A F,r0+24(FP)
R(T)

TEXT ·Fn29181(SB),$32-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+1328(SB),G;J	H,G,G;D	G,G;A(K)(G),I;P$2,I;Aq	a3;W$1,I,I;A	I,(K)(G);C	·_consts+1336(SB),G;J	H,G,G;D	G,G;A(K)(G),I;J$1,I,I;A	I,(K)(G);s	·_consts+1344(SB),(G,I);J	H,G,G;D	G,G;J	H,I,I;D	I,I;A(K)(G),G;A(K)(I),I;N	I,a0
A	H,l0+8(FP)
C	K,16a;A	G,12a;A	I,8a;M ·gcasmH84(SB)
A	l0+8(FP),H
C	16a,K;A	12a,G;A	8a,I;a0:AQ$1,I;n	a1;C	g,G;Q	a2;a1:Z	I,a5;J$1,G,G;REMW	I,G,G;a2:C	·_consts+1344(SB),I;J	H,I,H;D	H,H;A	G,(K)(H);C	g,F;Q	a4;a3:C$1,F;a4:
A F,r0+16(FP)
R(T)
a5:M	Tdiv(SB);AD$0

TEXT ·Fn29220(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
z$255,I,L;Al$8,G,$8,O;Al$16,K,$8,Y;AE	H<<24,Y,Y;AE	O,Y,O;AE	O,L,L;z$65280,G,G;AY$8,K,K;z$16711680,K,K;AY$16,H,H;z$-16777216,H,H;AE	K,H,H;AE	H,G,H;D	I,K;AE	K>>8,H,H;AR	H,L,F
A F,r0+24(FP)
R(T)

TEXT ·Fn29241(SB),$16-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;P$1,G;n	a0;AG	·gcf64_4000000000000000(SB),F0;Q	a1;a0:AG$(3.0),F0;a1:N	G,a2;AG$(1.0),F0;a2:C	32(F),F;D	H,G;d(F)(G),G;P$8,G;AA	a3;C$48,G;Q	a4;a3:C$56,G;a4:N	K,a5;C$48,G;a5:J	G,H,H;D	H,H;AG(F)(H),F1;AG	·gcf64_412e848000000000(SB),F2;Ar	F1,F2,F1;Ar	F1,F0,F0
AG F0,r0+24(FP)
R(T)

TEXT ·Fn29247(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$1,H,G;D	G,G;d(F)(G),G;P$1,G;n	a0;AG$(-1.0),F1;Q	a2;a0:J$48,H,G;D	G,G;AG(F)(G),F1;Am$(0.0),F1;BPL	a1;AG$(-1.0),F1;Q	a2;a1:J$12,H,G;D	G,G;A(F)(G),G;J$32,H,H;D	H,H;AG(F)(H),F2;MULW	K,G,F;An	F,F3;Ar	F2,F3,F2;Av	F1,F2,F1;a2:AG	F1,F0
AG F0,r0+16(FP)
R(T)

TEXT ·Fn2929(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$32,H,K;D	K,K;C	g,(F)(K);J$24,H,K;D	K,K;C$81985529216486895,G;C	G,(F)(K);J$16,H,K;D	K,K;C$-81985529216486896,G;C	G,(F)(K);J$8,H,K;D	K,K;C$1167088121787636990,G;C	G,(F)(K);D	H,H;C$-1167088121787636991,K;C	K,(F)(H)
R(T)

TEXT ·Fn29358(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
P$3,H;AW	a0;Z	H,a4;W$1,H,K;P$1,K;Ah	a3;P$3,H;n	a2;C$1,F
A F,r0+16(FP)
R(T)
a0:P$6,H;AW	a1;P$5,H;Aa	a3;P$6,H;n	a2;C$2,F
A F,r0+16(FP)
R(T)
a1:P$8,H;Aa	a3;P$9,H;r	a7;a2:P$12,H;r	a6;P$15,H;r	a5;a3:C$6,H;a4:C	H,F
A F,r0+16(FP)
R(T)
a5:C$5,F
A F,r0+16(FP)
R(T)
a6:C$4,F
A F,r0+16(FP)
R(T)
a7:C$3,F
A F,r0+16(FP)
R(T)

TEXT ·Fn29369(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	·_consts+1168(SB),O;J	L,O,O;D	O,O;C	·_consts+1360(SB),Y;J	H<<2,Y,Y;D	Y,Y;d(F)(Y),Y;AY$2,K,f;A(F)(O),O;P$0,I;t	NE,f,Y,I;Q	a1;a0:D	O,Y;k	I,(F)(Y);J$1,O,O;W$1,K,K;a1:N	K,a0;C	·_consts+1184(SB),K;J	L,K,K;D	K,K;C	·_consts+1368(SB),I;J	H<<2,I,H;D	H,H;d(F)(H),H;AY$2,G,I;t	NE,I,H,H;A(F)(K),K;Q	a3;a2:D	K,I;k	H,(F)(I);J$1,K,K;W$1,G,G;a3:N	G,a2
R(T)

TEXT ·Fn2937(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$32,H,K;D	K,K;C	g,(F)(K);J$24,H,K;D	K,K;C$6620516960021240235,G;C	G,(F)(K);J$16,H,K;D	K,K;C$-7276294671082564993,G;C	G,(F)(K);J$8,H,K;D	K,K;C$-6534734903820487822,G;C	G,(F)(K);D	H,H;C$-4942790177982912921,K;C	K,(F)(H)
R(T)

TEXT ·Fn2941(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$32,H,K;D	K,K;C	g,(F)(K);J$24,H,K;D	K,K;C$-4685344894838272089,G;C	G,(F)(K);J$16,H,K;D	K,K;C$7518782744944446257,G;C	G,(F)(K);J$8,H,K;D	K,K;C$-644479594506691305,G;C	G,(F)(K);D	H,H;C$3926247204440088280,K;C	K,(F)(H)
R(T)

TEXT ·Fn29474(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;C	L,64a;Q	a1;a0:A	I,40a;A	G,44a;A	K,52a;A	H,48a;D	K,K;C	K,56a;A(L)(K),F;C$65536,H;Z H,gcasmdivs68;AQ$1,H;r gcasmdivs68;As H,F,F;B gcasmdivd68;gcasmdivs68:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd68:A	44a,K;D	K,G;C	64a,L;A	F,(L)(G);C	56a,G;A(L)(G),G;A	40a,I;D	I,O;W	F<<16,G,G;A	G,(L)(O);A	48a,G;W$1,G,H;A	52a,G;J$4,G,G;J$4,K,K;J$4,I,I;C	G,F;C	K,G;C	F,K;a1:N	H,a0
R(T)

TEXT ·Fn29526(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),F;C	·_consts+1376(SB),I;J	H,I,H;D	H,H;A(F)(H),H;J$72,H,H;D	H,H;A(F)(H),H;P$8,H;n	a0;C$28235152,H;Q	a2;a0:P$10,H;n	a1;C$28236176,H;Q	a2;a1:P$12,H;n	a3;C$28237200,H;a2:J	G<<2,H,H;D	H,H;A(F)(H),H;D	K,K;A	H,(F)(K);a3:
R(T)

TEXT ·Fn29551(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$75,K,I;D	I,I;d(G)(I),I;P$2,I;n	a1;D	K,I;d(G)(I),I;C	·_consts+1384(SB),L;J	I<<4,L,L;D	L,L;A(G)(L),L;P$0,L;AW	a0;C	g,F
A F,r0+16(FP)
R(T)
a0:J$72,K,K;D	K,K;k(G)(K),K;J	I<<6,H,H;J	K<<2,H,H;C	·_consts+1392(SB),K;J	K,H,H;D	H,H;A(G)(H),H;J$512,H,F
A F,r0+16(FP)
R(T)
a1:C$512,F
A F,r0+16(FP)
R(T)

TEXT ·Fn29559(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;D	G,O;A(L)(O),O;D	K,Y;d(L)(Y),Y;AY$2,O,O;J	O<<1,O,O;J	H,O,O;J	Y<<2,O,O;C$31608,Y;J	Y,O,O;D	O,O;A(L)(O),O;Z	I,a0;J$4,G,G;D	G,G;A(L)(G),G;J$2,K,K;D	K,K;d(L)(K),K;AY$2,G,G;J	G<<1,G,G;J	H,G,H;J	K<<2,H,H;J	Y,H,H;D	H,H;A(L)(H),H;J	O,H,O;a0:C	O,F
A F,r0+24(FP)
R(T)

TEXT ·Fn29568(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	I,80a;C	g,K;Q	a1;a0:A	K,76a;J	H,K,L;C	·_consts+1400(SB),O;J	L,O,O;D	O,O;A	g,(I)(O);C	·_consts+1408(SB),O;J	L,O,O;D	O,O;A	g,(I)(O);C$21368,I;J	L,I,H;C	g,K;C$40,G;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	76a,I;J$112,I,K
C	m+0(FP),F
A	l0+8(FP),H
C	80a,I;a1:P$2464,K;n	a0
R(T)

TEXT ·Fn2957(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),G
k(F),AC;q$101,K;r	a0;C$-1,F;Q	a1;a0:
C	F,m+0(FP)
C	32(F),I;J$4,H,L;D	L,L;A(I)(L),I;A	I,68a;C	G,K;C$9325861,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn3001(SB);A 32a,F;N	F,a1
C	m+0(FP),H
C	32(H),H;A	68a,K;J$204,K,G;D	G,G;A(H)(G),G;J$200,K,K;D	K,K;A(H)(K),H;y$3,H,$29,H;P	H,G;C$-2000,H;t	HS,H,g,F;a1:
A F,r0+32(FP)
R(T)

TEXT ·Fn29570(SB),$16-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;P$0,G;t	GT,G,g,G;C	g,F;Q	a1;a0:D	H,L;AF(I)(L),L;D	K,O;AF(I)(O),O;W	O,L,L;MULW	L,L,L;D	L,L;J	L,F,F;J$2,H,H;J$2,K,K;W$1,G,G;a1:N	G,a0
C F,r0+24(FP)
R(T)

TEXT ·Fn29605(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,I;k(G)(I),I;J$1,K,K;D	K,K;k(G)(K),K;P$0,K;Aa	a1;P$5,I;AB	LT,L;P$5,K;AB	HS,O;AU	O,L;n	a0;C	g,F;Q	a6;a0:P$0,K;Q	a4;a1:k	I,K;J	K<<1,H,H;Aa	a3;D	H,H;w(G)(H),H;z$7,H,K;P$4,K;Af	a2;C$4,K;a2:y$5,H,$3,I;J	I,I,I;J	I<<2,I,I;J	K<<1,I,K;C$25567824,I;J	K,I,H;a3:D	H,H;AF(G)(H),F
A F,r0+16(FP)
R(T)
a4:J	K<<2,I,K;W$13,K,I;Q	a1;a5:J$1,F,F;a6:P$9,F;r	a7;C	·_consts+1416(SB),L;J	F,L,L;D	L,L;d(G)(L),L;z$255,I,O;P	O,L;n	a5;C	·_consts+1424(SB),L;J	F,L,L;D	L,L;d(G)(L),L;z$255,K,O;P	O,L;n	a5;J$20,F,I;P$0,K;Q	a1;a7:P$0,K;Q	a4

TEXT ·Fn29631(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,I;k(G)(I),I;J$1,K,K;D	K,K;k(G)(K),K;P$0,K;Aa	a1;P$5,I;AB	LT,L;P$5,K;AB	HS,O;AU	O,L;n	a0;C	g,F;Q	a6;a0:P$0,K;Q	a4;a1:k	I,K;J	K<<1,H,H;Aa	a3;D	H,H;w(G)(H),H;z$7,H,K;P$4,K;Af	a2;C$4,K;a2:y$5,H,$3,I;J	I,I,I;J	I<<2,I,I;J	K<<1,I,K;C$25571840,I;J	K,I,H;a3:D	H,H;AF(G)(H),F
A F,r0+16(FP)
R(T)
a4:J	K<<2,I,K;W$13,K,I;Q	a1;a5:J$1,F,F;a6:P$9,F;r	a7;C	·_consts+1432(SB),L;J	F,L,L;D	L,L;d(G)(L),L;z$255,I,O;P	O,L;n	a5;C	·_consts+1440(SB),L;J	F,L,L;D	L,L;d(G)(L),L;z$255,K,O;P	O,L;n	a5;J$20,F,I;P$0,K;Q	a1;a7:P$0,K;Q	a4

TEXT ·Fn29632(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;W$1,K,G;z$255,G,G;P$7,G;Ah	a0;C	g,H;Q	a2;a0:C	32(F),G;J	K<<2,H,K;J$216,K,K;D	K,K;A(G)(K),K;AQ$1,K;n	a1;C	g,H;Q	a2;a1:J	K<<2,H,H;J$396,H,H;D	H,H;A(G)(H),H;a2:J$1228,H,K;P$0,H;t	NE,K,g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn29689(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	·_consts+1264(SB),L;J	H,L,L;D	L,L;A(I)(L),L;P$3,L;n	a0;C$259968,L;J	H,L,L;Q	a1;a0:D	H,O;A(I)(O),O;s	·_consts+1448(SB),(Y,f);J	H,Y,Y;D	Y,Y;d(I)(Y),Y;J	Y,O,Y;J	Y,f,Y;D	Y,Y;d(I)(Y),Y;J	Y<<2,O,O;C$45132,Y;J	O,Y,L;a1:D	L,L;C	·_consts+1376(SB),O;J	H,O,O;D	O,O;A(I)(O),O;J$72,O,O;D	O,O;A(I)(O),G;A(I)(L),H;P$8,G;n	a2;AG$(0.25),F0;Q	a4;a2:P$10,G;n	a3;AG	·gcf64_3fb0000000000000(SB),F0;Q	a4;a3:P$12,G;n	a5;AG	·gcf64_3f90000000000000(SB),F0;a4:AG	F0,64a;C	g,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn27029(SB);A 32a,F;An	F,F0;AG	64a,F1;Ar	F0,F1,F0;Q	a6;a5:AG$(-1.0),F0;a6:Am	F0,F0;r	a7;C	g,H;Q	aa;a7:AG	·gcf64_c1e0000000000000(SB),F1;Am	F1,F0;Ag	a8;C$-2147483648,H;Q	aa;a8:AG	·gcf64_41e0000000000000(SB),F1;Am	F0,F1;Ag	a9;C$2147483647,H;Q	aa;a9:FCVTZSDW	F0,H;aa:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn29734(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
k(F),AC;P$2,L;n	a0;C$2,H;Q	a8;a0:C	32(F),L;J$856,I,O;D	O,O;A(L)(O),O;Z	O,a2;P$16,H;Ah	a1;C$2,H;Q	a8;a1:P$16,K;Ah	a2;C$2,H;Q	a8;a2:P	H,K;n	a3;C$840,F;Q	a4;a3:C$844,F;a4:n	a5;C$848,H;Q	a6;a5:C$852,H;a6:N	G,a7;C	H,F;a7:J	F,I,H;D	H,H;A(L)(H),H;a8:C	H,F
A F,r0+32(FP)
R(T)

TEXT ·Fn29738(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;A	H,H;z$31,H,H;C$1,I;AY	H,I,L;C$399376,O;AU	L,O;r	a0;C	g,I;Q	a2;a0:C$99848,O;AU	L,O;r	a1;C	K,I;Q	a2;a1:P$0,K;C$2,L;t	NE,I,L,I;N	G,a2;C	32(F),G;C$394756,L;AS	H,L,H;z$1,H,H;AE	K<<1,H,H;C	·_consts+1464(SB),K;J	K,H,H;D	H,H;d(G)(H),I;a2:z$255,I,F
A F,r0+24(FP)
R(T)

TEXT ·Fn29876(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),L;W$32,I,I;A	I,80(F);C	·_consts+1472(SB),I;A(L)(I),I;s	56(F),(L,O);q	O,I;AA	a6;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C(u),I;C$1,G;M(I)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	·_consts+1472(SB),L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),H;q	H,I;n	a3;C(u),I
A	l0+8(FP),L
J$64,L,H
A	l1+12(FP),L
J$128,L,K;C$1,G;M(I)
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:
R(T)
a2:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a3:C	I,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn29879(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;s	·_consts+1480(SB),(O,Y);s	·_consts+1496(SB),(f,j);J	K<<2,H,H;A(F)(O),O;A(F)(Y),Y;A(F)(f),f;A(F)(j),j;C	H,U;C$17,S;Q	a1;a0:J$1,H,H;a1:W	K<<1,H,V;D	V,V;d(F)(V),c;J	H,K,l;D	l,l;d(F)(l),v;W	v,c,AJ;J	j,AJ,AN;D	AN,AN;d(F)(AN),AN;W	K,H,AV;D	AV,AV;d(F)(AV),Ac;D	H,AO;d(F)(AO),AP;W	AP,Ac,AT;J	j,AT,AT;D	AT,AT;d(F)(AT),AT;J	G,G,R24;AE$1,R24,R24;J	AT<<2,AN,AN;P	R24,AN;AW	a3;W	K<<2,H,AN;D	AN,AN;d(F)(AN),AN;W	K<<2,K,AT;J	H,AT,AT;D	AT,AT;d(F)(AT),AT;W	AT,AN,AN;J	j,AN,AN;D	AN,AN;d(F)(AN),AN;P	AN,I;Aq	a3;W	c,AT,AN;J	j,AN,AN;D	AN,AN;d(F)(AN),AN;P	AN,I;Af	a3;W	Ac,c,AN;J	j,AN,AN;D	AN,AN;d(F)(AN),AN;P	AN,I;Af	a3;J	K<<1,K,AT;J	H,AT,AT;D	AT,AT;d(F)(AT),AT;J	K<<1,H,Au;D	Au,Au;d(F)(Au),Au;W	Au,AT,AT;J	j,AT,AT;D	AT,AT;d(F)(AT),AT;P	AT,I;Af	a3;W	v,Au,AT;J	j,AT,AT;D	AT,AT;d(F)(AT),AT;P	AT,I;Af	a3;W	AP,v,AT;J	j,AT,AT;D	AT,AT;d(F)(AT),AT;P	AT,I;Af	a3;W	Ac,AP,Au;J	Au<<1,Au,Au;P	AN,L;AB	GE,AN;P	AT,L;AB	HS,AT;AU	AN,AT;n	a2;J	O,AJ,V;D	V,V;k(F)(V),V;J	V,Au,V;J$4,V,c;A	c,c;J	c->3,f,c;D	c,c;k(F)(c),c;J$3,V,V;A	V,V;J	V->3,f,V;D	V,V;k(F)(V),V;J	Y,Ac,l;J	l,V,V;D	V,V;d(F)(V),V;k	V,(F)(AV);W	c,AP,V;J	Y,V,V;D	V,V;d(F)(V),V;k	V,(F)(AO);Q	a3;a2:J$3,Au,AJ;A	AJ,AJ;J	AJ->3,f,AJ;D	AJ,AJ;k(F)(AJ),AJ;J$4,Au,AN;A	AN,AN;J	AN->3,f,AN;D	AN,AN;k(F)(AN),AN;J$1,AN,AT;A	AT,AT;J	AT->1,Y,Au;J	c,Au,c;D	c,c;d(F)(c),c;k	c,(F)(V);J	Y,Ac,V;J	V,AJ,V;D	V,V;d(F)(V),V;k	V,(F)(AV);W	AN,AP,V;J	Y,V,V;D	V,V;d(F)(V),V;k	V,(F)(AO);W	AT->1,v,V;J	V,Y,V;D	V,V;d(F)(V),V;k	V,(F)(l);a3:W$1,S,S;P$1,S;Ag	a0;s	·_consts+1480(SB),(H,G);s	·_consts+1496(SB),(O,Y);J	K<<2,U,f;A(F)(H),H;A(F)(G),G;A(F)(O),O;A(F)(Y),Y;C	f,j;C$17,U;Q	a5;a4:J$1,f,f;a5:W	K<<1,f,S;D	S,S;d(F)(S),V;J	f,K,c;D	c,c;d(F)(c),l;W	l,V,v;J	Y,v,AJ;D	AJ,AJ;d(F)(AJ),AJ;W	K,f,AN;D	AN,AN;d(F)(AN),AV;D	f,Ac;d(F)(Ac),AO;W	AO,AV,AP;J	Y,AP,AP;D	AP,AP;d(F)(AP),AP;J	AP<<2,AJ,AJ;P	R24,AJ;AW	a7;W	K<<2,f,AJ;D	AJ,AJ;d(F)(AJ),AJ;W	K<<2,K,AP;J	f,AP,AP;D	AP,AP;d(F)(AP),AP;W	AP,AJ,AJ;J	Y,AJ,AJ;D	AJ,AJ;d(F)(AJ),AJ;P	AJ,I;Aq	a7;W	V,AP,AJ;J	Y,AJ,AJ;D	AJ,AJ;d(F)(AJ),AJ;P	AJ,I;Af	a7;W	AV,V,AJ;J	Y,AJ,AJ;D	AJ,AJ;d(F)(AJ),AJ;P	AJ,I;Af	a7;J	K<<1,K,AP;J	f,AP,AP;D	AP,AP;d(F)(AP),AP;J	K<<1,f,AT;D	AT,AT;d(F)(AT),AT;W	AT,AP,AP;J	Y,AP,AP;D	AP,AP;d(F)(AP),AP;P	AP,I;Af	a7;W	l,AT,AP;J	Y,AP,AP;D	AP,AP;d(F)(AP),AP;P	AP,I;Af	a7;W	AO,l,AP;J	Y,AP,AP;D	AP,AP;d(F)(AP),AP;P	AP,I;Af	a7;W	AV,AO,AT;J	AT<<1,AT,AT;P	AJ,L;AB	GE,AJ;P	AP,L;AB	HS,AP;AU	AJ,AP;n	a6;J	H,v,S;D	S,S;k(F)(S),S;J	S,AT,S;J$4,S,V;A	V,V;J	V->3,O,V;D	V,V;k(F)(V),V;J$3,S,S;A	S,S;J	S->3,O,S;D	S,S;k(F)(S),S;J	G,AV,c;J	c,S,S;D	S,S;d(F)(S),S;k	S,(F)(AN);W	V,AO,S;J	G,S,S;D	S,S;d(F)(S),S;k	S,(F)(Ac);Q	a7;a6:J$3,AT,v;A	v,v;J	v->3,O,v;D	v,v;k(F)(v),v;J$4,AT,AJ;A	AJ,AJ;J	AJ->3,O,AJ;D	AJ,AJ;k(F)(AJ),AJ;J$1,AJ,AP;A	AP,AP;J	AP->1,G,AT;J	V,AT,V;D	V,V;d(F)(V),V;k	V,(F)(S);J	G,AV,S;J	S,v,S;D	S,S;d(F)(S),S;k	S,(F)(AN);W	AJ,AO,S;J	G,S,S;D	S,S;d(F)(S),S;k	S,(F)(Ac);W	AP->1,l,S;J	S,G,S;D	S,S;d(F)(S),S;k	S,(F)(c);a7:W$1,U,U;P$1,U;Ag	a4;s	·_consts+1480(SB),(H,G);s	·_consts+1496(SB),(O,Y);A(F)(H),H;A(F)(G),G;A(F)(O),O;A(F)(Y),Y;J	K<<2,j,f;C$17,j;Q	a9;a8:J$1,f,f;a9:W	K<<1,f,U;D	U,U;d(F)(U),S;J	f,K,V;D	V,V;d(F)(V),c;W	c,S,l;J	Y,l,v;D	v,v;d(F)(v),v;W	K,f,AJ;D	AJ,AJ;d(F)(AJ),AN;D	f,AV;d(F)(AV),Ac;W	Ac,AN,AO;J	Y,AO,AO;D	AO,AO;d(F)(AO),AO;J	AO<<2,v,v;P	R24,v;AW	ab;W	K<<2,f,v;D	v,v;d(F)(v),v;W	K<<2,K,AO;J	f,AO,AO;D	AO,AO;d(F)(AO),AO;W	AO,v,v;J	Y,v,v;D	v,v;d(F)(v),v;P	v,I;Aq	ab;W	S,AO,v;J	Y,v,v;D	v,v;d(F)(v),v;P	v,I;Af	ab;W	AN,S,v;J	Y,v,v;D	v,v;d(F)(v),v;P	v,I;Af	ab;J	K<<1,K,AO;J	f,AO,AO;D	AO,AO;d(F)(AO),AO;J	K<<1,f,AP;D	AP,AP;d(F)(AP),AP;W	AP,AO,AO;J	Y,AO,AO;D	AO,AO;d(F)(AO),AO;P	AO,I;Af	ab;W	c,AP,AO;J	Y,AO,AO;D	AO,AO;d(F)(AO),AO;P	AO,I;Af	ab;W	Ac,c,AO;J	Y,AO,AO;D	AO,AO;d(F)(AO),AO;P	AO,I;Af	ab;W	AN,Ac,AP;J	AP<<1,AP,AP;P	v,L;AB	GE,v;P	AO,L;AB	HS,AO;AU	v,AO;n	aa;J	H,l,U;D	U,U;k(F)(U),U;J	U,AP,U;J$4,U,S;A	S,S;J	S->3,O,S;D	S,S;k(F)(S),S;J$3,U,U;A	U,U;J	U->3,O,U;D	U,U;k(F)(U),U;J	G,AN,V;J	V,U,U;D	U,U;d(F)(U),U;k	U,(F)(AJ);W	S,Ac,U;J	G,U,U;D	U,U;d(F)(U),U;k	U,(F)(AV);Q	ab;aa:J$3,AP,l;A	l,l;J	l->3,O,l;D	l,l;k(F)(l),l;J$4,AP,v;A	v,v;J	v->3,O,v;D	v,v;k(F)(v),v;J$1,v,AO;A	AO,AO;J	AO->1,G,AP;J	S,AP,S;D	S,S;d(F)(S),S;k	S,(F)(U);J	G,AN,U;J	U,l,U;D	U,U;d(F)(U),U;k	U,(F)(AJ);W	v,Ac,U;J	G,U,U;D	U,U;d(F)(U),U;k	U,(F)(AV);W	AO->1,c,U;J	U,G,U;D	U,U;d(F)(U),U;k	U,(F)(V);ab:W$1,j,j;P$1,j;Ag	a8
R(T)

TEXT ·Fn29909(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;W$32,H,K;D	K,K;C(F)(K),K;J$224,H,G;D	G,G;C	K,(F)(G);J$192,H,G;D	G,G;C	K,(F)(G);J$160,H,G;D	G,G;C	K,(F)(G);J$128,H,G;D	G,G;C	K,(F)(G);J$96,H,G;D	G,G;C	K,(F)(G);J$64,H,G;D	G,G;C	K,(F)(G);J$32,H,G;D	G,G;C	K,(F)(G);D	H,H;C	K,(F)(H)
R(T)

TEXT ·Fn30030(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),L;W$32,I,I;A	I,80(F);C	·_consts+1512(SB),I;A(L)(I),I;s	56(F),(L,O);q	O,I;AA	a6;J	I<<4,L,I;s(I),(I,u);C	Ty7(SB),L;q	L,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),L;C	·_consts+1512(SB),O;A(L)(O),L;s	56(I),(O,Y);q	Y,L;AA	a4;J	L<<4,O,L;s(L),(L,u);C	Ty7(SB),H;q	H,L;n	a3;A	F,36a;C(u),L
A	l0+8(FP),O
J$32,O,H
A	l1+12(FP),O
J$32,O,K;C	I,F
A	l2+16(FP),G
M(L)
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:A	80(I),H;J$32,H,H;A	H,80(I);A	36a,H;AE	F<<1,H,F
A F,r0+24(FP)
R(T)
a3:C	L,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn30033(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),L;W$32,I,I;A	I,80(F);C	·_consts+1520(SB),I;A(L)(I),I;s	56(F),(L,O);q	O,I;AA	a6;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C(u),I;M(I)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	·_consts+1520(SB),L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),H;q	H,I;n	a3;C(u),I
A	l0+8(FP),L
J$4,L,H
A	l1+12(FP),L
J$4,L,K
A	l2+16(FP),L
J$32,L,G;M(I)
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:
R(T)
a2:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a3:C	I,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn30043(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;J$12,I,L;D	L,L;A	K,(F)(L);D	I,L;A	H,(F)(L);J$24,I,H;D	H,H;AY$6,K,L;J	L<<1,L,L;J	G,L,L;C$21756,O;J	L,O,L;A	L,(F)(H);J$20,I,H;D	H,H;AY$5,K,L;J	L<<5,L,L;J	G,L,L;C$4476,O;J	L,O,L;A	L,(F)(H);J$16,I,H;D	H,H;AY$8,K,I;J	K<<3,I,K;J	G,K,K;J$3420,K,K;A	K,(F)(H)
R(T)

TEXT ·Fn30145(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;N	G,a0;C$1,F;Q	a5;a0:C	32(F),I;D	G,G;A(I)(G),L;P	L,K;n	a1;C$1,F;Q	a5;a1:A	K,(I)(G);J$96,H,G;D	G,G;A(I)(G),G;N	G,a2;C$1,F;Q	a5;a2:s	56(F),(I,L);q	L,G;AA	a8;J	G<<4,I,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a7
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),G;C	H,I;C	K,H;C	I,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a6;Z	F,a3;C$1,F;Q	a5;a3:C	32(G),H
A	l0+8(FP),K
J$92,K,K;D	K,K;A(H)(K),G;Z	G,a4;C	g,F;Q	a5;a4:C$10,G;A	G,(H)(K);C	g,F;a5:
A F,r0+24(FP)
R(T)
a6:C	g,F
A F,r0+24(FP)
R(T)
a7:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a8:M	Tbnd(SB);AD$0

TEXT ·Fn30183(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
Aw l1+12(FP),F0
C	32(F),I;C	I,64a;J$8,H,H;C$25651312,K;C$220,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
A	l0+8(FP),I
D	I,L;C$133143986176,O;C	64a,Y;C	O,(Y)(L);Aw$(1.0),F0
Aw	l1+12(FP),F1
FCMPS	F1,F0;BPL	a0;C$256,F;Q	a3;a0:Aw	·gcf32_43800000(SB),F0;FMULS	F0,F1,F0;FCMPS$(0.0),F0;Aa	a2;Aw	·gcf32_4f800000(SB),F2;FCMPS	F0,F2;Ag	a1;C$-1,F;Q	a3;a1:FCVTZSS	F0,F;Q	a3;a2:C	g,F;a3:J$228,I,H;D	H,H;FCMPS$(0.0),F1;t	PL,F,g,F;A	F,(Y)(H)
R(T)

TEXT ·Fn30192(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$8,H,G;D	G,G;A(I)(G),G;Z	G,a2;J$12,H,L;D	L,L;J$16,H,O;D	O,O;s	56(F),(Y,f);A(I)(L),L;A(I)(O),K;q	f,G;AA	a5;J	G<<4,Y,G;s(G),(G,u);C	Ty4(SB),I;q	I,G;n	a4
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),G;C	L,H;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),H
A	l0+8(FP),K
J$20,K,K;D	K,K;A(H)(K),I;P$0,F;AB	EQ,F;AE	F,I,F;A	F,(H)(K);Q	a3;a1:
R(T)
a2:C	F,G;a3:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a4:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn30347(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$332,H,G;D	G,G;A(I)(G),G;J$12,G,G;D	G,G;A	g,(I)(G);J$348,H,G;D	G,G;A(I)(G),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a6;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G;C	32a,I;A(G)(I),I;J$8,I,I;D	I,I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a4;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),H;q	H,G;n	a3;C(u),K
A	l0+8(FP),H
M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
R(T)
a2:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a3:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn30351(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$4,H,I;D	I,I;A(G)(I),I;Z	I,a2;J$36,I,I;D	I,I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a4;J	G<<4,I,G;s(G),(G,u);C	Ty3(SB),I;q	I,G;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),G;C$1,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),F
A	l0+8(FP),H
J$16,H,K;D	K,K;A(F)(K),K;N	K,a0;J$20,H,H;D	H,H;C$100,K;A	K,(F)(H);Q	a2;a0:J$304,H,K;D	K,K;A	g,(F)(K);J$20,H,K;D	K,K;C$200,G;A	G,(F)(K);J$420,H,H;D	H,H;A(F)(H),H;J$112,H,H;D	H,H;A	g,(F)(H)
R(T)
a1:
R(T)
a2:
R(T)
a3:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn30724(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;N	I,a0;J$4,H,O;D	O,O;A(L)(O),O;P	O,K;Ag	a4;a0:
C	F,m+0(FP)
J$12,H,O;D	O,O;J$8,H,Y;D	Y,Y;A(L)(Y),Y;A(L)(O),H;P	Y,K;r	a1
A	G,l2+16(FP)
A	I,l3+20(FP)
A	H,68a;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn37948(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a3;A	68a,H
A	l2+16(FP),G
A	l3+20(FP),I
a1:Z	I,a2;C$1,K;C	H,L;C	G,H;C	I,G;C	L,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn37944(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;N	L,a3
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)
a3:C	g,F
A F,r0+24(FP)
R(T)
a4:C$1,F
A F,r0+24(FP)
R(T)

TEXT ·Fn30729(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;J$48,H,K;D	K,K;J$28,H,G;D	G,G;J$64,H,I;D	I,I;J$52,H,L;D	L,L;J$88,H,O;D	O,O;J$20,H,Y;D	Y,Y;A	g,(F)(Y);J$56,H,f;D	f,f;J$36,H,j;D	j,j;A	g,(F)(j);A	g,(F)(K);C(F)(G),K;C	K,(F)(I);A(F)(L),K;A	K,(F)(O);C(F)(Y),K;C	K,(F)(f);C(F)(j),K;J$72,H,G;D	G,G;C	K,(F)(G);J$44,H,K;D	K,K;C(F)(K),K;J$80,H,H;D	H,H;C	K,(F)(H)
R(T)

TEXT ·Fn30837(SB),$32-20
E
C m+0(FP),F
A l0+8(FP),H
Z	H,a0
A	H,l0+8(FP)
CLZW	H,K;J$32,K,K;C$80,G;W	K,G,K;y$1,K,$31,K;A	K,K;z$31,K,K;C$1,G;AY	K,G,K;Q	a2;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	G,K;a2:D	K,G;Ay	G,a3;C	G,16a;A	K,12a;M ·gcasmH84(SB)
A	l0+8(FP),H
A	12a,K;C	16a,G;a3:CBZ	G,a4;Al$16,H,$32,I;W$1,I,I;UDIV	G,I,G;J	G,K,G;J$1,G,G;y$1,G,$31,G;P	G,K;n	a1;C	K,F
A F,r0+16(FP)
R(T)
a4:M	Tdiv(SB);AD$0

TEXT ·Fn30841(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),F;P$2,G;AA	a2;a0:D	H,H;k	g,(F)(H)
R(T)
a1:J$1,K,K;a2:D	K,I;d(F)(I),I;C	I,L;Z	L,a0;D	H,L;k	I,(F)(L);W$1,G,G;J$1,H,H;P$1,G;Ag	a1;Q	a0

TEXT ·Fn30855(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;J$72,K,O;D	O,O;A(L)(O),O;C$1869968492,Y;P	Y,O;r	a0;C$18,F;Q	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
D	H,O;A(L)(O),O;J$110,K,Y;D	Y,Y;C	Y,88a;w(L)(Y),Y;J$108,K,f;D	f,f;w(L)(f),G;J$20,H,I;A	I,76a;C	O,H;C	Y,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn30795(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a6;N	F,a5
A	l1+12(FP),I
AQ$108,I;r	a4
A	l0+8(FP),O
AQ$20,O;r	a4;C	32(L),Y;C	88a,f;w(Y)(f),j;C	j,U;J$22,O,S;D	S,S;w(Y)(S),S;P	U,S;n	a4;J$108,I,S;D	S,V;w(Y)(V),c;A	76a,l;D	l,v;w(Y)(v),v;P	c,v;n	a4;P	l,S;r	a4;C	Y,96a;Z	U,a2;C	V,80a;Al$3,j,$16,G;J$24,O,O;D	O,O;A(Y)(O),H;J$112,I,I;D	I,I;A(Y)(I),K;C	L,F;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);C	88a,I;C	96a,L;w(L)(I),G;Z	G,a1
A	l0+8(FP),I
J$28,I,I;D	I,I;A(L)(I),H
A	l1+12(FP),I
J$116,I,I;D	I,I;A(L)(I),K
C	m+0(FP),F
C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);C	96a,L;a1:C	80a,I;w(L)(I),c
A	l1+12(FP),I
C	m+0(FP),L
A	l0+8(FP),O
C	96a,Y;a2:Z	c,a3;J	c,c,G;J$32,O,O;D	O,O;A(Y)(O),H;J$120,I,I;D	I,I;A(Y)(I),K;C	L,F;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
A	l1+12(FP),I
A	l0+8(FP),O
C	96a,Y;a3:J$124,I,H;D	H,H;A(Y)(H),H;J$36,O,K;D	K,K;A(Y)(K),G;z$-2,H,H;z$1,G,G;AE	G,H,H;A	H,(Y)(K);a4:C	g,F;a5:
A F,r0+16(FP)
R(T)
a6:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn30987(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$420,H,I;D	I,I;A(G)(I),I;P$0,I;Aa	a0
C	F,m+0(FP)
A	K,l1+12(FP)
A	I,60a;J$424,H,L;D	L,L;A(G)(L),L;C	g,H;Q	a3;a0:C	g,F;a1:
A F,r0+16(FP)
R(T)
a2:
C	m+0(FP),F
C	32(F),O;A	68a,Y;J$4,Y,L
A	l1+12(FP),K
C	G,H;C	O,G;a3:A	L,68a;A	H,64a;D	L,I;A(G)(I),G;C	K,H;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn37990(SB);A 24a,F;Z	F,a4;A	64a,G;J$1,G,G;A	60a,I;P	G,I;n	a2;Q	a0;a4:A	64a,F;Q	a1

TEXT ·Fn31092(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;J$32,H,O;D	O,O;A(L)(O),O;N	O,a0;C$3,F;Q	ag;a0:J$364,O,Y;D	Y,Y;A(L)(Y),Y;N	Y,a1;C$3,F;Q	ag;a1:J$553,Y,Y;D	Y,Y;d(L)(Y),Y;Z	Y,a2;C$160,F;Q	ag;a2:J$16,H,Y;D	Y,Y;A(L)(Y),Y;D	Y,Y;A(L)(Y),Y;D	Y,f;d(L)(f),f;P$255,f;r	ae;P$30,f;r	ad;J$8,H,H;D	H,H;J$1,Y,K;A(L)(H),H;P$28,f;n	a5;J$3,Y,G;P	G,H;AA	a3;P	K,H;AA	a4;a3:J$1,Y,H;D	H,H;w(L)(H),H;y$8,H,$24,K;AE	H<<8,K,H;AF	H,H;Q	af;a4:C	g,H;Q	af;a5:P$29,f;n	a8;J$5,Y,G;P	G,H;AA	a6;P	K,H;AA	a7;a6:J$1,Y,H;D	H,H;A(L)(H),H;Ak$16,H,K;AR	H,K,K;C$4278255360,G;z	G,K,K;Ak$8,H,H;AR	K>>8,H,H;Q	af;a7:C	g,H;Q	af;a8:P$246,f;Ag	a9;W$139,f,H;Q	af;a9:J$2,Y,G;P	K,H;AB	LO,I;P	G,H;AB	HS,H;AE	I,H,H;P$250,f;Ag	ab;Z	H,aa;D	K,H;d(L)(H),H;AE	f<<8,H,H;C$63124,K;W	K,H,H;Q	af;aa:C	g,H;Q	af;ab:N	H,ac;C	g,H;Q	af;ac:D	K,H;d(L)(H),H;AE	f<<8,H,H;C$64148,K;W	H,K,H;Q	af;ad:
C	F,m+0(FP)
A	O,68a;J$8,H,O;D	O,O;A(L)(O),K;C	Y,H;C	g,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn31085(SB);A 32a,F
C	m+0(FP),L
C	32(L),L;SBFX$16,F,$16,H;A	68a,O;Q	af;ae:J$3,Y,K;D	K,K;d(L)(K),K;J$2,Y,G;D	G,G;d(L)(G),G;J$1,Y,I;D	I,I;d(L)(I),I;Al$8,G,$8,G;AE	I<<16,G,G;AE	K,G,K;AY$8,K,K;J$32768,K,K;SBFX$16,K,$16,H;af:J$360,O,K;D	K,K;A	H,(L)(K);C	g,F;ag:
A F,r0+16(FP)
R(T)

TEXT ·Fn31125(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$156,H,G;D	G,G;A(K)(G),G;D	G,G;A(K)(G),G;J$184,H,I;D	I,I;C	g,(K)(I);J$160,H,I;D	I,I;C	g,(K)(I);J$168,H,I;D	I,I;C	g,(K)(I);J$176,H,I;D	I,I;C	g,(K)(I);J$192,H,I;D	I,I;A	g,(K)(I);J$188,H,H;D	H,H;A	G,(K)(H);J$20,G,H;D	H,H;A	g,(K)(H);J$36,G,I;D	I,I;A	g,(K)(I);J$48,G,L;D	L,L;A	g,(K)(L);J$28,G,L;D	L,L;C(K)(L),L;J$64,G,O;D	O,O;C	L,(K)(O);J$52,G,L;D	L,L;A(K)(L),L;J$88,G,O;D	O,O;A	L,(K)(O);C(K)(H),H;J$56,G,L;D	L,L;C	H,(K)(L);C(K)(I),H;J$72,G,I;D	I,I;C	H,(K)(I);J$44,G,H;D	H,H;C(K)(H),H;J$80,G,G;D	G,G;C	H,(K)(G);C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn31126(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$188,H,I;D	I,I;A(G)(I),I;D	I,I;A(G)(I),I;A	I,44a;J$168,H,L;D	L,L;A(G)(L),K;C	I,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn30730(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G
A	l0+8(FP),I
J$172,I,L;D	L,L;A	g,(G)(L);J$164,I,L;D	L,L;C	g,(G)(L);J$184,I,I;D	I,I;C	I,48a;A(G)(I),K;A	44a,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn30730(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a1;a0:
R(T)
a1:C	32(G),F
A	l0+8(FP),H
J$192,H,K;D	K,K;k	g,(F)(K);C	48a,K;C	g,(F)(K);J$176,H,H;D	H,H;C	g,(F)(H)
R(T)

TEXT ·Fn31132(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;D	G,G;A	g,(I)(G);N	K,a0;C$6,F;Q	a3;a0:N	H,a1;C$6,F;Q	a3;a1:W$1,K,K;J$408,H,L;D	L,L;A(I)(L),L;P	K,L;Ag	a2;C$6,F;Q	a3;a2:J$416,H,H;D	H,H;A(I)(H),H;J	K<<4,H,H;J$4,H,H;D	H,H;A(I)(H),H;A	H,(I)(G);C	g,F;a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn31159(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;D	H,G;A(K)(G),G;J$132,G,I;D	I,I;J$88,G,L;D	L,L;A(K)(L),L;J$32,G,O;D	O,O;A(K)(O),O;J$8,O,Y;D	Y,Y;A(K)(Y),Y;J$32,Y,f;y$6,f,$26,f;J$12,L,j;D	j,j;J$12,O,U;D	U,U;J$14,L,S;D	S,S;J$8,G,V;D	V,V;A(K)(I),I;AF	f,(K)(j);A(K)(U),f;J$32,f,j;y$6,j,$26,j;AF	j,(K)(S);d(K)(V),j;AL$0,j,a2;J$68,G,O;D	O,O;w(K)(O),O;C	O,j;Ay	j,a0;y$31,f,$1,O;P$0,Y;C$-2147483647,Y;C$2147483647,f;t	LT,Y,f,Y;Q	a1;a0:y$1,O,$15,U;C	Y,S;C	g,V;W	S,V,c;C	f,l;W	l,V,V;y$31,f,$1,O;P$0,Y;t	LT,c,S,S;AE	S<<16,U,S;UDIV	j,S,S;C	g,F;W	S,F,c;t	LT,c,S,Y;P$0,f;t	LT,V,l,f;AE	f<<16,U,f;UDIV	j,f,f;a1:J$16,L,j;D	j,j;A	Y,(K)(j);C	g,F;W	f,F,j;J$20,L,U;D	U,U;J$72,G,S;D	S,S;J$28,L,V;D	V,V;J$70,G,c;D	c,c;J$24,L,l;D	l,l;J$74,G,v;D	v,v;J$32,L,AJ;D	AJ,AJ;J$76,G,G;D	G,G;J$36,L,L;D	L,L;A	Y,Y;P$0,O;t	NE,j,f,O;A	O,(K)(U);AF(K)(S),f;A	O,O;AI	O,f,f;J	f->63,f,f;J$32768,f,f;AS$16,f,f;z$-64,f,f;A	f,(K)(V);AF(K)(c),f;AI	O,f,f;J	f->63,f,f;J$32768,f,f;AS$16,f,f;J$63,f,f;z$-64,f,f;A	f,(K)(l);AF(K)(v),f;AI	O,f,O;J	O->63,O,O;J$32768,O,O;AS$16,O,O;J$32,O,O;z$-64,O,O;A	O,(K)(AJ);AF(K)(G),G;AI	G,Y,G;J	G->63,G,G;J$32768,G,G;AS$16,G,G;J$32,G,G;z$-64,G,G;A	G,(K)(L);Q	a3;a2:J$28,L,G;D	G,G;A	g,(K)(G);J$24,L,G;D	G,G;A	f,(K)(G);J$16,L,G;D	G,G;C$281474976776192,f;C	f,(K)(G);D	O,G;AF(K)(G),G;J$32,L,O;D	O,O;SBFIZ$6,G,$16,G;A	G,(K)(O);J$36,L,G;D	G,G;A	Y,(K)(G);C	g,F;a3:J$80,I,G;D	G,G;w(K)(G),G;C	G,L;J$24,H,O;D	O,O;Al$6,G,$16,G;A	G,(K)(O);J$102,I,G;D	G,G;w(K)(G),G;J$36,H,O;D	O,O;Al$6,G,$16,G;A	G,(K)(O);J$96,I,G;D	G,G;w(K)(G),G;J$28,H,H;D	H,H;W	G,L,G;AY$6,G,G;A	G,(K)(H)
A F,r0+16(FP)
R(T)

TEXT ·Fn31163(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),I;J$1,I,L;J$16,H,O;D	O,O;A(G)(O),O;P	L,O;AA	a0;W	O,I,I;J$1,I,Y;J$20,H,H;D	H,H;A(G)(H),H;J$2,I,I;P	Y,H;t	HI,I,g,H;t	HI,L,g,O;Q	a1;a0:C$1,H;a1:A	O,(G)(K);C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn31189(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;A(G)(I),I;J$140,I,L;D	L,L;J$88,I,O;D	O,O;A(G)(O),O;J$32,I,Y;D	Y,Y;A(G)(Y),Y;J	K<<4,Y,K;J$8,K,Y;D	Y,Y;A(G)(Y),Y;J$32,Y,f;y$6,f,$26,f;J$12,O,j;D	j,j;J$12,K,U;D	U,U;J$14,O,S;D	S,S;J$8,I,V;D	V,V;A(G)(L),L;AF	f,(G)(j);A(G)(U),f;J$32,f,j;y$6,j,$26,j;AF	j,(G)(S);d(G)(V),j;AL$0,j,a2;J$68,I,K;D	K,K;w(G)(K),K;C	K,j;Ay	j,a0;y$31,f,$1,K;P$0,Y;C$-2147483647,Y;C$2147483647,f;t	LT,Y,f,Y;Q	a1;a0:y$1,K,$15,U;C	Y,S;C	g,V;W	S,V,c;C	f,l;W	l,V,V;y$31,f,$1,K;P$0,Y;t	LT,c,S,S;AE	S<<16,U,S;UDIV	j,S,S;C	g,F;W	S,F,c;t	LT,c,S,Y;P$0,f;t	LT,V,l,f;AE	f<<16,U,f;UDIV	j,f,f;a1:J$16,O,j;D	j,j;A	Y,(G)(j);C	g,F;W	f,F,j;J$20,O,U;D	U,U;J$72,I,S;D	S,S;J$28,O,V;D	V,V;J$70,I,c;D	c,c;J$24,O,l;D	l,l;J$74,I,v;D	v,v;J$32,O,AJ;D	AJ,AJ;J$76,I,I;D	I,I;J$36,O,O;D	O,O;A	Y,Y;P$0,K;t	NE,j,f,K;A	K,(G)(U);AF(G)(S),f;A	K,K;AI	K,f,f;J	f->63,f,f;J$32768,f,f;AS$16,f,f;z$-64,f,f;A	f,(G)(V);AF(G)(c),f;AI	K,f,f;J	f->63,f,f;J$32768,f,f;AS$16,f,f;J$63,f,f;z$-64,f,f;A	f,(G)(l);AF(G)(v),f;AI	K,f,K;J	K->63,K,K;J$32768,K,K;AS$16,K,K;J$32,K,K;z$-64,K,K;A	K,(G)(AJ);AF(G)(I),K;AI	K,Y,K;J	K->63,K,K;J$32768,K,K;AS$16,K,K;J$32,K,K;z$-64,K,K;A	K,(G)(O);Q	a3;a2:J$28,O,I;D	I,I;A	g,(G)(I);J$24,O,I;D	I,I;A	f,(G)(I);J$16,O,I;D	I,I;C$281474976776192,f;C	f,(G)(I);D	K,K;AF(G)(K),K;J$32,O,I;D	I,I;SBFIZ$6,K,$16,K;A	K,(G)(I);J$36,O,K;D	K,K;A	Y,(G)(K);C	g,F;a3:J$36,L,K;D	K,K;A(G)(K),K;J$24,H,I;D	I,I;AY$6,K,K;A	K,(G)(I);J$4,L,K;D	K,K;w(G)(K),K;J$36,H,I;D	I,I;Al$6,K,$16,K;A	K,(G)(I);J$40,L,K;D	K,K;A(G)(K),K;J$28,H,H;D	H,H;W	K<<6,F,K;A	K,(G)(H)
A F,r0+16(FP)
R(T)

TEXT ·Fn3122(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$24,H,G;D	G,G;C	G,64a;A(K)(G),G;J$16,H,I;D	I,I;A(K)(I),K;At	K,K;y$30,K,$1,K;W	K,G,K;AY$4,K,K;J$64,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,60a;C	32(K),G;J$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C	g,(G)(I);J$16,F,H;A	H,56a;P$0,F;C$27981276,I;t	NE,F,I,I;D	I,I;C	g,(G)(I);C	K,F
A	l0+8(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,K;J$40,K,G;D	G,G;A	g,(H)(G);C	64a,G;A(H)(G),G;Z	G,a4
A	l0+8(FP),I
J$19,I,L;D	L,L;d(H)(L),L;AL$1,L,a0;J$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:J$32,I,L;Q	a2;a1:C	·_consts(SB),O;A(H)(O),O;J	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;d(H)(I),I;J$48,K,K;J	G<<4,L,O;P$1,I;n	ab;z$3,G,I;N	I,a9;Q	a5;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:A	56a,F
A F,r0+16(FP)
R(T)
a5:W$1,G,G;z$268435455,G,G;P$3,G;AA	a7;Q	a4;a6:J$64,K,K;C	G,L;a7:J$8,L,G;D	G,G;C(H)(G),G;J$8,K,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	K,I;C	G,(H)(I);J$24,L,G;D	G,G;C(H)(G),G;J$24,K,I;D	I,I;C	G,(H)(I);J$16,L,G;D	G,G;C(H)(G),G;J$16,K,I;D	I,I;C	G,(H)(I);J$40,L,G;D	G,G;C(H)(G),G;J$40,K,I;D	I,I;C	G,(H)(I);J$32,L,G;D	G,G;C(H)(G),G;J$32,K,I;D	I,I;C	G,(H)(I);J$48,L,G;D	G,G;C(H)(G),G;J$48,K,I;D	I,I;C	G,(H)(I);J$56,L,G;D	G,G;C(H)(G),G;J$56,K,I;D	I,I;C	G,(H)(I);J$64,L,G;P	G,O;n	a6;Q	a4;a8:W$1,I,I;a9:J$8,L,Y;D	Y,Y;C(H)(Y),Y;J$8,K,f;D	f,f;C	Y,(H)(f);D	L,Y;C(H)(Y),Y;D	K,f;C	Y,(H)(f);J$16,K,K;J$16,L,L;P$1,I;n	a8;Q	a5;aa:J$16,K,K;C	G,L;ab:J$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;J$8,L,Y;D	Y,Y;A(H)(Y),Y;J$8,K,f;D	f,f;A	Y,(H)(f);J$4,K,f;D	f,f;A	G,(H)(f);D	K,G;A	I,(H)(G);AU$65280,Y;r	ac;D	I,G;A(H)(G),I;J$1,I,I;A	I,(H)(G);ac:J$12,L,G;D	G,G;A(H)(G),G;J$12,K,I;D	I,I;A	G,(H)(I);J$16,L,G;P	G,O;n	aa;Q	a4

TEXT ·Fn31220(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$16,H,H;D	H,H;A(G)(H),H;J$6,H,I;D	I,I;d(G)(I),I;J$7,H,L;D	L,L;d(G)(L),L;AE	I<<8,L,I;W	I,K,K;J$9,H,I;D	I,I;d(G)(I),I;J$8,H,L;D	L,L;d(G)(L),L;AE	L<<8,I,I;P	K,I;Ah	a0;J	K<<1,H,H;J$10,H,K;D	K,K;d(G)(K),K;J$11,H,H;D	H,H;d(G)(H),H;AE	K<<8,H,H;Q	a1;a0:C	g,H;a1:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn3131(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+88(SB),I;J$16,H,K;d(G)(I),L;k	L,63a;C$1,L;k	L,(G)(I);C	·_consts+96(SB),I;C(G)(I),L;C	L,64a;C	g,(G)(I);C F,8a;X(H,K),16a;M ·gcasmFwdFn3130(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:C	32(G),F;C	·_consts+96(SB),H;C	64a,K;C	K,(F)(H);C	·_consts+88(SB),H;d	63a,K;k	K,(F)(H)
R(T)

TEXT ·Fn31430(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;J$72,K,O;D	O,O;A(L)(O),O;J$16,H,H;D	H,H;A(L)(H),H;P	O,H;n	a0;Z	G,a2;AQ$108,K;r	a2;J$112,K,H;D	H,H;A(L)(H),H;Z	H,a2;J$110,K,O;D	O,O;w(L)(O),O;Z	O,a2;J$12,G,Y;D	Y,Y;A(L)(Y),Y;J$8,G,f;D	f,f;A(L)(f),f;J$4,G,j;D	j,j;A(L)(j),j;D	G,G;A(L)(G),G;C	H,F;Q	aa;a0:C$6,F;a1:
A F,r0+24(FP)
R(T)
a2:Z	I,a3;D	I,H;J$4,I,G;D	G,G;A(L)(H),H;A(L)(G),G;AQ$108,K;r	a4;J$110,K,I;D	I,I;w(L)(I),I;C	I,O;Z	O,a4;J$112,K,K;D	K,K;z$3,I,Y;A(L)(K),K;P$4,O;Af	a5;C	g,F;Q	a9;a3:C	g,F;Q	a1;a4:C	g,F;Q	a1;a5:C	g,F;Q	a7;a6:J$8,K,K;C	I,F;a7:D	K,I;A(L)(I),O;J	H,O,O;A	O,(L)(I);J$4,K,I;D	I,I;A(L)(I),O;J	G,O,O;A	O,(L)(I);J$1,F,I;z$65535,I,O;P	Y,O;n	a6;Q	a4;a8:C	O,F;a9:D	K,O;A(L)(O),f;J	H,f,f;A	f,(L)(O);J$4,K,O;D	O,O;A(L)(O),f;J	G,f,f;A	f,(L)(O);J$8,K,O;D	O,O;A(L)(O),f;J	H,f,f;A	f,(L)(O);J$12,K,O;D	O,O;A(L)(O),f;J	G,f,f;A	f,(L)(O);J$16,K,O;D	O,O;A(L)(O),f;J	H,f,f;A	f,(L)(O);J$20,K,O;D	O,O;A(L)(O),f;J	G,f,f;A	f,(L)(O);J$24,K,O;D	O,O;A(L)(O),f;J	H,f,f;A	f,(L)(O);J$28,K,O;D	O,O;A(L)(O),f;J	G,f,f;A	f,(L)(O);J$32,K,K;J$4,F,O;z$65535,O,f;z$65532,I,j;P	f,j;n	a8;N	Y,a5;Q	a4;aa:J$4,H,U;D	H,S;A(L)(S),V;AI	f,V,c;D	U,U;A(L)(U),l;AI	Y,l,v;J	v->63,v,v;J$32768,v,v;J	c->63,c,c;J$32768,c,c;AS$16,c,c;J	v>>16,c,c;A	c,(L)(U);AI	j,l,U;AI	G,V,V;J	U->63,U,U;J$32768,U,U;J	V->63,V,V;J$32768,V,V;AS$16,V,V;J	U>>16,V,U;A	U,(L)(S);J$8,H,H;J	O<<3,F,U;P	H,U;Ag	aa;Q	a2

TEXT ·Fn3146(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$64,H,G;D	G,G;A(I)(G),G;J$24,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G
A	l0+8(FP),H
J$112,H,I;D	I,I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a4;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a3;C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),K
J$96,K,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:
R(T)
a2:C	32(K),F
A	l0+8(FP),H
J$104,H,H;D	H,H;A	g,(F)(H);A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a3:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn31460(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$64,H,G;D	G,G;d(I)(G),L;P$1,L;n	a1;J$65,H,L;D	L,L;d(I)(L),L;P$1,L;n	a1;J$72,H,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
C	G,32a;C(u),K;J$84,H,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),I;C	K,F;C	32a,G;a1:k	g,(I)(G);A	80(F),H;J$32,H,H;A	H,80(F)
R(T)
a2:
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn3158(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;N	G,a1;C	32(F),I;D	K,L;A(I)(L),L;W$8,L,L;D	L,L;A(I)(L),L;N	L,a0;C	g,H;C$9036580,K;C	g,G;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2;C	g,F
A F,r0+24(FP)
R(T)
a0:D	L,H;A(I)(H),K;J$1,K,K;A	K,(I)(H);C	L,F
A F,r0+24(FP)
R(T)
a1:C	g,H;C$9029974,K;C	g,G;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Z	I,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn3159(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;W$8,H,G;D	G,G;A(K)(G),H;Z	H,a3
C	F,m+0(FP)
C	G,48a;D	H,I;A(K)(I),L;W$1,L,O;A	O,(K)(I);P$1,L;r	a0;J$4,H,I;D	I,I;A(K)(I),I;C$-1008,L;AU	L,I;n	a1;C F,8a;A H,16a;M ·gcasmFwdFn13207(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),K;C	48a,G;Q	a1;a0:C F,8a;A H,16a;M ·gcasmFwdFn13596(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),K;C	48a,G;a1:A	g,(K)(G);Q	a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn31610(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;AZ$31,K,a2
C	F,m+0(FP)
A	H,l0+8(FP)
P$3,K;C$3,G;t	LS,G,K,H;A	H,68a;C F,8a;A H,16a;M ·gcasmFwdFn14150(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),H
A	l0+8(FP),K
J$12,K,G;D	G,G;A	F,(H)(G);N	F,a0;C$-2,F
A F,r0+16(FP)
R(T)
a0:J$8,K,G;D	G,G;A	g,(H)(G);J$4,K,G;D	G,G;A	68a,I;A	I,(H)(G);D	K,K;A	g,(H)(K);C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C$-3,F
A F,r0+16(FP)
R(T)

TEXT ·Fn31651(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25829388,L;A	L,(I)(G);J$16,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn31674(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;W$1,K,G;P$6,G;Ag	a0;C	32(F),F;J$141,H,G;D	G,G;w(F)(G),I;y$3,I,$4,L;P	L,K;r	a0;C$65415,L;z	I,L,I;AE	K<<3,I,K;AF	K,(F)(G);J$140,H,H;D	H,H;d(F)(H),K;C$253,G;z	K,G,K;k	K,(F)(H);a0:
R(T)

TEXT ·Fn31678(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,I;A(G)(I),I;J$48,I,I;D	I,I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a7;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a6
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),G;C	K,H;M(G)
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a3;C	32(K),G
A	l0+8(FP),I
J$136,I,L;D	L,L;A(G)(L),H;Z	H,a2;D	H,O;A(G)(O),O;J$4,O,O;D	O,O;A(G)(O),G;s	56(K),(O,Y);q	Y,G;AA	a5;J	G<<4,O,G;s(G),(G,u);C	Ty6(SB),O;q	O,G;n	a4;A	F,44a;C	L,48a;C(u),G;C	K,F;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a1;a0:
R(T)
a1:C	32(K),G;A	44a,F
A	l0+8(FP),I
C	48a,L;a2:A	F,(G)(L);J$140,I,F;D	F,F;d(G)(F),H;C$253,K;z	K,H,H;k	H,(G)(F);a3:
R(T)
a4:C	G,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);AD$0

TEXT ·Fn31709(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;D	G,G;A(I)(G),L;P$0,L;AW	a2;J$141,H,L;D	L,L;w(I)(L),L;y$7,L,$4,O;P	O,K;r	a1;y$11,L,$4,L;P	L,K;r	a0;C$1,H;A	H,(I)(G);Q	a2;a0:J$148,H,H;D	H,H;A(I)(H),F
A F,r0+24(FP)
R(T)
a1:J$144,H,H;D	H,H;A(I)(H),F
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn31850(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;D	L,L;A(O)(L),Y;P$0,Y;AW	a4;J$24,K,Y;D	Y,Y;A(O)(Y),Y;P$1,Y;Ag	a0;J$8,K,L;D	L,L;AG(O)(L),F1;Q	a1;a0:P$2,Y;n	a3;J$8,K,L;D	L,L;A(O)(L),L;An	L,F1;a1:
C	F,m+0(FP)
A	G,l2+16(FP)
AG	F1,F0;C	G,K;C	I,G;C F,8a;A H,16a;AG F0,24a;X(K,G),32a;M ·gcasmFwdFn31851(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
A	l2+16(FP),G
Q	a4;a2:C	g,F
A F,r0+32(FP)
R(T)
a3:C$1,H;A	H,(O)(L);C	G,F
A F,r0+32(FP)
R(T)
a4:C	G,F
A F,r0+32(FP)
R(T)

TEXT ·Fn31905(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),Y;J$8,H,f;D	f,f;A(Y)(f),f;J$4,H,j;D	j,j;AF(Y)(j),j;y$5,j,$27,U;J$8,K,S;D	S,S;A(Y)(S),S;J$4,K,V;D	V,V;AF(Y)(V),V;y$5,V,$27,c;J$8,G,l;D	l,l;A(Y)(l),l;J$4,G,v;D	v,v;AF(Y)(v),Y;y$5,Y,$27,v;P$0,j;t	LT,f,U,f;P$0,V;t	LT,S,c,I;P$0,Y;t	LT,l,v,O;C	G,L;C	K,G;C	f,K;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn35552(SB)
C	m+0(FP),Y
A	40(Y),Y;Z	Y,a0
R(T)
a0:
R(T)

TEXT ·Fn31953(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
AG l1+16(FP),F0
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$112,H,L;D	L,L;A(G)(L),L;Z	L,a0;J$720,L,L;D	L,L;AG(G)(L),F1;Am	F1,F0;r	a0
C	F,m+0(FP)
A	I,52a;AG	F0,(G)(L);W$4,I,L;D	L,L;A	g,(G)(L);W$4,I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	G,F;A	52a,I;a0:A	I,80(F)
R(T)
a1:
R(T)

TEXT ·Fn31957(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$112,H,L;D	L,L;A(G)(L),L;Z	L,a0;J$60,L,L;D	L,L;A(G)(L),O;P	O,K;r	a0
C	F,m+0(FP)
A	I,52a;A	K,(G)(L);W$4,I,L;D	L,L;A	g,(G)(L);W$4,I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	G,F;A	52a,I;a0:A	I,80(F)
R(T)
a1:
R(T)

TEXT ·Fn31963(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$112,H,L;D	L,L;A(G)(L),L;Z	L,a0;J$88,L,L;D	L,L;A(G)(L),O;P$0,K;C$1,Y;C$-1,f;t	NE,Y,f,Y;P	O,Y;r	a0
C	F,m+0(FP)
A	I,52a;A	Y,(G)(L);W$4,I,L;D	L,L;A	g,(G)(L);W$4,I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	G,F;A	52a,I;a0:A	I,80(F)
R(T)
a1:
R(T)

TEXT ·Fn31965(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$112,H,L;D	L,L;A(G)(L),L;Z	L,a0;J$88,L,L;D	L,L;A(G)(L),O;P	O,K;r	a0
C	F,m+0(FP)
A	I,52a;A	K,(G)(L);W$4,I,L;D	L,L;A	g,(G)(L);W$4,I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	G,F;A	52a,I;a0:A	I,80(F)
R(T)
a1:
R(T)

TEXT ·Fn31967(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$112,H,L;D	L,L;A(G)(L),L;Z	L,a0;J$54,L,L;D	L,L;d(G)(L),O;z$255,K,Y;P	Y,O;r	a0
C	F,m+0(FP)
A	I,52a;W$4,I,O;D	O,O;W$4,I,I;P$0,K;AB	NE,Y;k	Y,(G)(L);A	g,(G)(O);C	I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	G,F;A	52a,I;a0:A	I,80(F)
R(T)
a1:
R(T)

TEXT ·Fn31968(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$112,H,L;D	L,L;A(G)(L),L;Z	L,a0;J$64,L,L;D	L,L;A(G)(L),O;P	O,K;r	a0
C	F,m+0(FP)
A	I,52a;A	K,(G)(L);W$4,I,L;D	L,L;A	g,(G)(L);W$4,I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	G,F;A	52a,I;a0:A	I,80(F)
R(T)
a1:
R(T)

TEXT ·Fn31969(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$112,H,L;D	L,L;A(G)(L),L;Z	L,a0;J$736,L,L;D	L,L;A(G)(L),O;P	O,K;r	a0
C	F,m+0(FP)
A	I,52a;A	K,(G)(L);W$4,I,L;D	L,L;A	g,(G)(L);W$4,I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	G,F;A	52a,I;a0:A	I,80(F)
R(T)
a1:
R(T)

TEXT ·Fn31970(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$112,H,L;D	L,L;A(G)(L),L;Z	L,a0;J$53,L,L;D	L,L;d(G)(L),O;z$255,K,Y;P	Y,O;r	a0
C	F,m+0(FP)
A	I,52a;W$4,I,O;D	O,O;W$4,I,I;P$0,K;AB	NE,Y;k	Y,(G)(L);A	g,(G)(O);C	I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	G,F;A	52a,I;a0:A	I,80(F)
R(T)
a1:
R(T)

TEXT ·Fn31971(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;W$16,I,L;A	L,80(F);J$112,H,L;D	L,L;A(G)(L),L;Z	L,a0;J$52,L,L;D	L,L;d(G)(L),O;z$255,K,Y;P	Y,O;r	a0
C	F,m+0(FP)
A	I,52a;W$4,I,O;D	O,O;W$4,I,I;P$0,K;AB	NE,Y;k	Y,(G)(L);A	g,(G)(O);C	I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn31908(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	G,F;A	52a,I;a0:A	I,80(F)
R(T)
a1:
R(T)

TEXT ·Fn31983(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a4;a0:C	32(F),L;W$16,I,O;A	O,80(F);W$4,I,O;D	O,O;A	g,(L)(O);W$8,I,O;D	O,O;C$25895776,Y;A	Y,(L)(O);D	H,O;A(L)(O),O;J$124,O,O;D	O,O;A(L)(O),L;s	56(F),(O,Y);q	Y,L;AA	a3;J	L<<4,O,L;s(L),(L,u);C	Ty0(SB),O;q	O,L;n	a2
C	F,m+0(FP)
A	I,36a;C(u),L;W$4,I,G;M(L)
C	m+0(FP),I
A	40(I),L;Z	L,a1
R(T)
a1:A	36a,F;A	F,80(I)
R(T)
a2:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;Q	a4

TEXT ·Fn32032(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),K;P$0,K;Aa	a0;C	g,H;Q	a5;a0:J$101,H,K;D	K,K;k(G)(K),K;J$119,H,I;D	I,I;k(G)(I),I;P	K,I;C$1,K;C$19,I;t	LT,K,I,K;P$19,K;n	a2;J$119,H,K;D	K,K;k(G)(K),K;P$0,K;AW	a1;C$1,H;Q	a5;a1:C$80,F;Q	a4;a2:J$101,H,K;D	K,K;k(G)(K),K;P$0,K;AW	a3;C$1,H;Q	a5;a3:C$8,F;a4:J	H,F,H;D	H,H;A(G)(H),H;a5:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn32038(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
AG l1+16(FP),F0
C	32(F),K;J$32,H,G;D	G,G;C$2,I;AF	I,(K)(G);J$24,H,G;D	G,G;C	G,48a;C$2,I;A	I,(K)(G);J$8,H,G;D	G,G;C	G,40a;C	g,(K)(G);J$16,H,G;D	G,G;C	g,(K)(G);J$28,H,G;D	G,G;C$26254004,I;A	I,(K)(G);D	H,G;C$25842148,I;A	I,(K)(G);J$28,H,H;C F,8a;A H,16a;M ·Fn35503(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a0;C	g,F
A F,r0+24(FP)
R(T)
a0:C	32(K),H;C	40a,K
AG	l1+16(FP),F0
AG	F0,(H)(K);C	48a,K;C$1,G;A	G,(H)(K)
A	l0+8(FP),F
A F,r0+24(FP)
R(T)

TEXT ·Fn32039(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
C	32(F),K;J$32,H,G;D	G,G;C$2,I;AF	I,(K)(G);J$24,H,G;D	G,G;C	G,48a;C$2,I;A	I,(K)(G);J$8,H,G;D	G,G;C	G,40a;C	g,(K)(G);J$16,H,G;D	G,G;C	g,(K)(G);J$28,H,G;D	G,G;C$26254004,I;A	I,(K)(G);D	H,G;C$25842148,I;A	I,(K)(G);J$28,H,H;C F,8a;A H,16a;M ·Fn35503(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a0;C	g,F
A F,r0+24(FP)
R(T)
a0:C	32(K),H;C	40a,K
C	l1+16(FP),G
C	G,(H)(K);C	48a,K;C$5,G;A	G,(H)(K)
A	l0+8(FP),F
A F,r0+24(FP)
R(T)

TEXT ·Fn32056(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$24,H,I;D	I,I;A(G)(I),I;P$3,I;r	a1;D	K,K;A(G)(K),I;P$0,I;AW	a0;C$3,I;A	I,(G)(K);a0:J$28,H,F
A F,r0+16(FP)
R(T)
a1:J$8,H,I;D	I,I;A(G)(I),I;N	I,a3;D	K,K;A(G)(K),I;P$0,I;AW	a2;C$7,I;A	I,(G)(K);a2:J$28,H,I;a3:C	I,F
A F,r0+16(FP)
R(T)

TEXT ·Fn32062(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;D	H,G;C$25842204,I;A	I,(K)(G);J$4,H,H;C F,8a;A H,16a;M ·gcasmFwdFn34399(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;A	F,68a
A	l0+8(FP),G
J$40,G,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn34399(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0
A	l1+12(FP),G
A	l0+8(FP),I
P	I,G;r	a2;A	F,64a;J$4,G,G;C	K,F;A	68a,H;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn34404(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0
A	l1+12(FP),G
J$40,G,K;A	64a,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn34404(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:
A	l0+8(FP),I
a2:C	I,F
A F,r0+16(FP)
R(T)

TEXT ·Fn32161(SB),$48-12
E
C m+0(FP),F
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);C	·_consts+1528(SB),G;A(I)(G),H;Z	H,a2;D	H,G;A(I)(G),G;J$4,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a4
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),I;Q	a3;a1:C	g,F
A F,r0+8(FP)
R(T)
a2:C	F,K;a3:C	·_consts+1528(SB),H;A	g,(I)(H);A	80(K),H;J$32,H,H;A	H,80(K);C$1,F
A F,r0+8(FP)
R(T)
a4:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn32166(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;D	K,L;A(I)(L),I;P$0,I;Aa	a0;C	g,H;Q	a2;a0:
C	F,m+0(FP)
C	L,64a;C	K,G;C$19,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn31686(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;C	32(I),H;C	64a,K;A(H)(K),H;P$0,H;Aa	a1;C	g,H;Q	a2;a1:SBFIZ$2,F,$32,H;J	H<<1,H,H;J$17,H,K;C$-2912643801112034465,G;SMULH	G,K,G;J	G,H,G;J$17,G,G;ASR$4,G,G;W	K->63,G,K;C$19,G;MSUB	K,H,G,H;J$17,H,H;q$0,H;C$-7,K;C$12,G;t	LT,K,G,K;q	H,K;AB	LE,H;a2:C	H,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn32191(SB),$48-12
E
C m+0(FP),F
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);C	·_consts+1536(SB),G;A(I)(G),H;Z	H,a2;D	H,G;A(I)(G),G;J$4,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a4
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),H;C	·_consts+1536(SB),G;A	g,(H)(G);Q	a3;a1:C	g,F
A F,r0+8(FP)
R(T)
a2:C	F,K;a3:A	80(K),H;J$32,H,H;A	H,80(K);C$1,F
A F,r0+8(FP)
R(T)
a4:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn3225(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+88(SB),I;J$16,H,K;d(G)(I),L;k	L,63a;C$1,L;k	L,(G)(I);C	·_consts+96(SB),I;C(G)(I),L;C	L,64a;C	g,(G)(I);C F,8a;X(H,K),16a;M ·gcasmFwdFn3224(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:C	32(G),F;C	·_consts+96(SB),H;C	64a,K;C	K,(F)(H);C	·_consts+88(SB),H;d	63a,K;k	K,(F)(H)
R(T)

TEXT ·Fn32276(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;C	G,64a;C$25849456,I;A	I,(K)(G);J$212,H,H;C F,8a;A H,16a;M ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),K
J$144,K,H;C F,8a;A H,16a;M ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a0;C	32(F),K;C	64a,G;C$25849596,I;A	I,(K)(G)
A	l0+8(FP),K
J$72,K,H;C F,8a;A H,16a;M ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),K
J$4,K,H;C F,8a;A H,16a;M ·gcasmFwdFn34827(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a0
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn32347(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25852604,L;A	L,(I)(G);J$112,H,G;D	G,G;A(I)(G),G;Z	G,a1;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn35751(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn32350(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25852656,L;A	L,(I)(G);J$8,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn32366(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$360,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a2;A	F,68a;C	F,H;C	K,F
A	l0+8(FP),K
C F,8a;X(H,K),16a;M ·Fn32062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,64a;C	32(G),I;D	F,L;C$25853212,O;A	O,(I)(L);J$80,F,H
A	l0+8(FP),I
J$80,I,K;C	G,F;C F,8a;X(H,K),16a;M ·gcasmFwdFn32445(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;A	64a,G;J$320,G,H
A	l0+8(FP),G
J$320,G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:A	68a,F;a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn32392(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$8,H,G;D	G,G;C	g,(K)(G);J$4,H,G;D	G,G;k	g,(K)(G);J$16,H,G;D	G,G;AF	g,(K)(G);J$24,H,G;D	G,G;C	g,(K)(G);J$32,H,G;D	G,G;C	g,(K)(G);J$40,H,G;D	G,G;C	g,(K)(G);J$48,H,G;D	G,G;C	g,(K)(G);J$56,H,G;D	G,G;AF	g,(K)(G);D	H,G;C$25855028,I;A	I,(K)(G);C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn3240(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+88(SB),I;J$16,H,K;d(G)(I),L;k	L,63a;C$1,L;k	L,(G)(I);C	·_consts+96(SB),I;C(G)(I),L;C	L,64a;C	g,(G)(I);C F,8a;X(H,K),16a;M ·gcasmFwdFn3239(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:C	32(G),F;C	·_consts+96(SB),H;C	64a,K;C	K,(F)(H);C	·_consts+88(SB),H;d	63a,K;k	K,(F)(H)
R(T)

TEXT ·Fn3245(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$24,H,G;D	G,G;C	G,64a;A(K)(G),G;J$16,H,I;D	I,I;A(K)(I),K;At	K,K;y$30,K,$1,K;W	K,G,K;AY$4,K,K;J$64,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,60a;C	32(K),G;J$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C	g,(G)(I);C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn3226(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;A	60a,G;J$16,G,H;A	H,56a
A	l0+8(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,K;J$40,K,G;D	G,G;A	g,(H)(G);C	64a,G;A(H)(G),G;Z	G,a4
A	l0+8(FP),I
J$19,I,L;D	L,L;d(H)(L),L;AL$1,L,a0;J$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:J$32,I,L;Q	a2;a1:C	·_consts(SB),O;A(H)(O),O;J	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;d(H)(I),I;J$48,K,K;J	G<<4,L,O;P$1,I;n	ab;z$3,G,I;N	I,a9;Q	a5;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:A	56a,F
A F,r0+16(FP)
R(T)
a5:W$1,G,G;z$268435455,G,G;P$3,G;AA	a7;Q	a4;a6:J$64,K,K;C	G,L;a7:J$8,L,G;D	G,G;C(H)(G),G;J$8,K,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	K,I;C	G,(H)(I);J$24,L,G;D	G,G;C(H)(G),G;J$24,K,I;D	I,I;C	G,(H)(I);J$16,L,G;D	G,G;C(H)(G),G;J$16,K,I;D	I,I;C	G,(H)(I);J$40,L,G;D	G,G;C(H)(G),G;J$40,K,I;D	I,I;C	G,(H)(I);J$32,L,G;D	G,G;C(H)(G),G;J$32,K,I;D	I,I;C	G,(H)(I);J$48,L,G;D	G,G;C(H)(G),G;J$48,K,I;D	I,I;C	G,(H)(I);J$56,L,G;D	G,G;C(H)(G),G;J$56,K,I;D	I,I;C	G,(H)(I);J$64,L,G;P	G,O;n	a6;Q	a4;a8:W$1,I,I;a9:J$8,L,Y;D	Y,Y;C(H)(Y),Y;J$8,K,f;D	f,f;C	Y,(H)(f);D	L,Y;C(H)(Y),Y;D	K,f;C	Y,(H)(f);J$16,K,K;J$16,L,L;P$1,I;n	a8;Q	a5;aa:J$16,K,K;C	G,L;ab:J$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;J$8,L,Y;D	Y,Y;A(H)(Y),Y;J$8,K,f;D	f,f;A	Y,(H)(f);J$4,K,f;D	f,f;A	G,(H)(f);D	K,G;A	I,(H)(G);AU$65280,Y;r	ac;D	I,G;A(H)(G),I;J$1,I,I;A	I,(H)(G);ac:J$12,L,G;D	G,G;A(H)(G),G;J$12,K,I;D	I,I;A	G,(H)(I);J$16,L,G;P	G,O;n	aa;Q	a4

TEXT ·Fn32556(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;A	80(F),O;A	O,84a;W$48,O,Y;A	Y,80a;A	Y,80(F);J$12,H,f;D	f,f;A(L)(f),j;J$8,H,U;D	U,U;AF(L)(U),S;y$5,S,$27,V;P$0,S;t	LT,j,V,j;N	j,a0;C	g,I;Q	ad;a0:C	f,96a;C	U,88a;J$4,H,j;A	j,76a;C	g,I;C	g,S;C	g,V;C	g,c;Q	a2;a1:
A	l0+8(FP),H
C	S,K;C	I,G;C	j,I;C	Y,S;C	U,V;C	f,c;A	80a,Y;C	96a,f;A	76a,j;C	88a,U;a2:AZ$31,I,ac;Z	I,a5;N	S,a3;A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P	l,I;Aq	a6;Q	a7;a3:P$2,S;n	a6;A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P	l,I;AA	a6;W$1,l,l;P	l,I;n	a6;J$20,H,l;D	l,l;A(L)(l),l;AL$1,v,a4;J$10,H,l;a4:J	I<<1,l,l;D	l,l;w(L)(l),l;P$39,l;n	a6;Q	a8;a5:A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P$0,l;Aa	ab;a6:W$28,O,f;D	f,f;A	c,(L)(f);W$32,O,f;D	f,f;A	I,(L)(f);W$20,O,U;D	U,U;A	V,(L)(U);D	Y,U;W$24,O,V;D	V,V;A	S,(L)(V);C(L)(f),f;C	f,(L)(U);C(L)(V),f;W$40,O,U;D	U,U;C	f,(L)(U);W$16,O,H;C	Y,K;C	G,I;C	j,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn32357(SB)
C	m+0(FP),F
C	32(F),L
A	l2+16(FP),I
D	I,O;A(L)(O),O;P$0,O;AW	aa;A	84a,O;W$8,O,Y;D	Y,Y;W$12,O,f;D	f,f;W$16,O,j;D	j,j;W$4,O,U;D	U,U;A(L)(U),U;A(L)(Y),Y;A(L)(f),f;A(L)(j),j
A	l1+12(FP),S
P	U,S;n	a1;Q	a9;a7:C	g,I;Q	ad;a8:C	g,I;Q	ad;a9:
A	l0+8(FP),H
C	S,K;C	I,G;A	80a,Y;C$1,I;Q	ad;aa:
A	l0+8(FP),H
A	l1+12(FP),K
C	I,G;A	84a,O;A	80a,Y;C	g,I;Q	ad;ab:C	g,I;Q	ad;ac:C	g,I;ad:A	O,80(F);Z	I,ae;C$1,H;Q	bn;ae:A	Y,80(F);J$76,H,f;D	f,f;A(L)(f),j;J$72,H,U;D	U,U;AF(L)(U),S;y$5,S,$27,V;P$0,S;t	LT,j,V,j;N	j,af;C	g,I;Q	as;af:C	f,96a;C	U,88a;J$68,H,j;A	j,72a;C	g,I;C	g,S;C	g,V;C	g,c;Q	ah;ag:
A	l0+8(FP),H
C	S,K;C	I,G;C	j,I;C	Y,S;C	U,V;C	f,c;A	80a,Y;C	96a,f;A	72a,j;C	88a,U;ah:AZ$31,I,ar;Z	I,ak;N	S,ai;A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P	l,I;Aq	al;Q	am;ai:P$2,S;n	al;A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P	l,I;AA	al;W$1,l,l;P	l,I;n	al;J$84,H,l;D	l,l;A(L)(l),l;AL$1,v,aj;J$74,H,l;aj:J	I<<1,l,l;D	l,l;w(L)(l),l;P$39,l;n	al;Q	an;ak:A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P$0,l;Aa	aq;al:W$28,O,f;D	f,f;A	c,(L)(f);W$32,O,f;D	f,f;A	I,(L)(f);W$20,O,U;D	U,U;A	V,(L)(U);W$24,O,U;D	Y,V;D	U,U;A	S,(L)(U);C(L)(f),f;C	f,(L)(V);C(L)(U),f;W$40,O,U;D	U,U;C	f,(L)(U);W$16,O,H;C	Y,K;C	G,I;C	j,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn32357(SB)
C	m+0(FP),F
C	32(F),L
A	l2+16(FP),I
D	I,O;A(L)(O),O;P$0,O;AW	ap;A	84a,O;W$8,O,Y;D	Y,Y;W$12,O,f;D	f,f;W$16,O,j;D	j,j;W$4,O,U;D	U,U;A(L)(U),U;A(L)(Y),Y;A(L)(f),f;A(L)(j),j
A	l1+12(FP),S
P	U,S;n	ag;Q	ao;am:C	g,I;Q	as;an:C	g,I;Q	as;ao:
A	l0+8(FP),H
C	S,K;C	I,G;A	80a,Y;C$1,I;Q	as;ap:
A	l0+8(FP),H
A	l1+12(FP),K
C	I,G;A	84a,O;A	80a,Y;C	g,I;Q	as;aq:C	g,I;Q	as;ar:C	g,I;as:A	O,80(F);Z	I,at;C$1,H;Q	bn;at:A	Y,80(F);J$140,H,f;D	f,f;A(L)(f),j;J$136,H,U;D	U,U;AF(L)(U),S;y$5,S,$27,V;P$0,S;t	LT,j,V,j;N	j,au;C	g,I;Q	b7;au:C	f,96a;C	U,88a;J$132,H,j;A	j,68a;C	g,I;C	g,S;C	g,V;C	g,c;Q	aw;av:
A	l0+8(FP),H
C	S,K;C	I,G;C	j,I;C	Y,S;C	U,V;C	f,c;A	80a,Y;C	96a,f;A	68a,j;C	88a,U;aw:AZ$31,I,b6;Z	I,az;N	S,ax;A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P	l,I;Aq	b0;Q	b1;ax:P$2,S;n	b0;A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P	l,I;AA	b0;W$1,l,l;P	l,I;n	b0;J$148,H,l;D	l,l;A(L)(l),l;AL$1,v,ay;J$138,H,l;ay:J	I<<1,l,l;D	l,l;w(L)(l),l;P$39,l;n	b0;Q	b2;az:A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P$0,l;Aa	b5;b0:W$28,O,f;D	f,f;A	c,(L)(f);W$20,O,f;D	f,f;W$32,O,U;D	U,U;A	I,(L)(U);A	V,(L)(f);D	Y,f;W$24,O,V;D	V,V;A	S,(L)(V);C(L)(U),U;C	U,(L)(f);C(L)(V),f;W$40,O,U;D	U,U;C	f,(L)(U);W$16,O,H;C	Y,K;C	G,I;C	j,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn32357(SB)
C	m+0(FP),F
C	32(F),L
A	l2+16(FP),I
D	I,O;A(L)(O),O;P$0,O;AW	b4;A	84a,O;W$8,O,Y;D	Y,Y;W$12,O,f;D	f,f;W$16,O,j;D	j,j;W$4,O,U;D	U,U;A(L)(U),U;A(L)(Y),Y;A(L)(f),f;A(L)(j),j
A	l1+12(FP),S
P	U,S;n	av;Q	b3;b1:C	g,I;Q	b7;b2:C	g,I;Q	b7;b3:
A	l0+8(FP),H
C	S,K;C	I,G;A	80a,Y;C$1,I;Q	b7;b4:
A	l0+8(FP),H
A	l1+12(FP),K
C	I,G;A	84a,O;A	80a,Y;C	g,I;Q	b7;b5:C	g,I;Q	b7;b6:C	g,I;b7:A	O,80(F);Z	I,b8;C$1,H;Q	bn;b8:A	Y,80(F);J$204,H,f;D	f,f;A(L)(f),j;J$200,H,U;D	U,U;AF(L)(U),S;y$5,S,$27,V;P$0,S;t	LT,j,V,j;N	j,b9;C	g,H;Q	bm;b9:C	f,96a;C	U,88a;J$196,H,j;A	j,64a;C	g,I;C	g,S;C	g,V;C	g,c;Q	bb;ba:
A	l0+8(FP),H
C	S,K;C	I,G;C	j,I;C	Y,S;C	U,V;C	f,c;A	80a,Y;C	96a,f;A	64a,j;C	88a,U;bb:AZ$31,I,bl;Z	I,be;N	S,bc;A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P	l,I;Aq	bf;Q	bg;bc:P$2,S;n	bf;A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P	l,I;AA	bf;W$1,l,l;P	l,I;n	bf;J$212,H,l;D	l,l;A(L)(l),l;AL$1,v,bd;J$202,H,l;bd:J	I<<1,l,l;D	l,l;w(L)(l),l;P$39,l;n	bf;Q	bh;be:A(L)(f),l;AF(L)(U),v;y$5,v,$27,AJ;P$0,v;t	LT,l,AJ,l;P$0,l;Aa	bk;bf:W$28,O,f;D	f,f;A	c,(L)(f);W$20,O,f;D	f,f;W$24,O,U;D	U,U;W$32,O,c;D	c,c;A	I,(L)(c);A	V,(L)(f);A	S,(L)(U);C(L)(c),f;D	Y,S;C	f,(L)(S);C(L)(U),f;W$40,O,U;D	U,U;C	f,(L)(U);W$16,O,H;C	Y,K;C	G,I;C	j,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn32357(SB)
C	m+0(FP),F
C	32(F),L
A	l2+16(FP),I
D	I,O;A(L)(O),O;P$0,O;AW	bj;A	84a,O;W$8,O,Y;D	Y,Y;W$12,O,f;D	f,f;W$16,O,j;D	j,j;W$4,O,U;D	U,U;A(L)(U),U;A(L)(Y),Y;A(L)(f),f;A(L)(j),j
A	l1+12(FP),S
P	U,S;n	ba;Q	bi;bg:C	g,H;Q	bm;bh:C	g,H;Q	bm;bi:C$1,H;Q	bm;bj:A	84a,O;C	g,H;Q	bm;bk:C	g,H;Q	bm;bl:C	g,H;bm:A	O,80(F);bn:C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn32576(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$4,K,G;D	G,G;A(F)(G),I;J$4,H,L;D	L,L;A	I,(F)(L);A	g,(F)(G);J$8,K,G;D	G,G;A(F)(G),I;J$8,H,L;D	L,L;A	I,(F)(L);A	g,(F)(G);J$12,K,G;D	G,G;A(F)(G),I;J$12,H,L;D	L,L;A	I,(F)(L);A	g,(F)(G);J$16,K,K;D	K,K;A(F)(K),G;J$16,H,H;D	H,H;A	G,(F)(H);A	g,(F)(K)
R(T)

TEXT ·Fn32580(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$72,H,I;D	I,I;A(G)(I),I;P$0,I;AW	a0;C	g,K;Q	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
J$20,H,L;D	L,L;A(G)(L),L;J$8,H,O;D	O,O;w(G)(O),O;z$2,O,Y;J$10,H,f;J$12,H,j;D	j,j;A(G)(j),G;AF	O,O;y$5,O,$27,j;P$0,Y;t	NE,f,L,L;P$0,O;t	LT,G,j,G;P$2,G;C$2,O;t	GT,O,G,O;W	O,G,G;J	O<<1,L,H;P	G,I;t	LT,I,G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn35775(SB);A 24a,F
C	m+0(FP),G
C	32(G),I
A	l0+8(FP),H
C	F,K;C	G,F;C	I,G;a1:J$80,H,I;D	I,I;A(G)(I),I;P$0,I;Aa	a2;A	K,68a;J$76,H,L;D	L,L;A(G)(L),L;J$1,L,O;J$20,H,Y;D	Y,Y;A(G)(Y),Y;J$8,H,f;D	f,f;w(G)(f),f;z$2,f,j;J$10,H,U;J$12,H,S;D	S,S;A(G)(S),G;AF	f,f;y$5,f,$27,S;P$0,j;t	NE,U,Y,Y;P$0,f;t	LT,G,S,G;P	O,G;CSINC	LE,G,L,L;P$0,O;t	GE,L,g,L;W	L,G,G;J	L<<1,Y,H;P	G,I;t	LT,I,G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn35775(SB);A 24a,F;A	68a,G;J	F,G,K;a2:C	K,F
A F,r0+16(FP)
R(T)

TEXT ·Fn32606(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,I;A(G)(I),I;D	H,L;A	I,(G)(L);J$4,H,I;D	I,I;A(G)(I),H;Z	H,a2
C	F,m+0(FP)
A	K,l1+12(FP)
C	I,48a;J$8,H,L;D	L,L;d(G)(L),L;Z	L,a0;A	H,44a;D	H,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;A	44a,H;a0:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G
A	l1+12(FP),K
C	48a,I;Q	a2;a1:
R(T)
a2:J$4,K,F;D	F,F;C(G)(F),H;C	H,(G)(I);A	g,(G)(F)
R(T)

TEXT ·Fn32621(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25857988,L;A	L,(I)(G);J$4,H,G;D	G,G;A(I)(G),L;Z	L,a2;D	L,O;A(I)(O),O;J$4,O,O;D	O,O;A(I)(O),I;s	56(F),(O,Y);q	Y,I;AA	a4;J	I<<4,O,I;s(I),(I,u);C	Ty6(SB),O;q	O,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(u),K;C	L,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),I;C	K,F
A	l0+8(FP),H
C	32a,G;Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	g,(I)(G);A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn3265(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;A	80(F),O;A	O,64a;W$16,O,Y;A	Y,80(F);W$4,O,Y;D	Y,Y;A	g,(L)(Y);W$4,O,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn34894(SB)
C	m+0(FP),F
A	40(F),L;N	L,a2;C$-1,H;Q	a1;a0:C	K,F;C	G,H;a1:A	H,68a
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn34897(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;A	68a,G;J$1,G,G;AQ$1,F;n	a0;A	64a,H;A	H,80(K);C	G,F
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn32658(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25858528,L;A	L,(I)(G);J$4,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn32659(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25858528,L;A	L,(I)(G);J$4,H,G;D	G,G;A(I)(G),G;Z	G,a1;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn32717(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;A(I)(G),G;W$1,G,G;P$1,G;Ag	a2;J$4,H,G;D	G,G;A(I)(G),H;N	H,a1;C	F,K;Q	a3;a1:D	H,G;A(I)(G),G;J$4,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a4
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a3
R(T)
a2:C	F,K;a3:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn32757(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25862108,L;A	L,(I)(G);J$16,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn32777(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C F,8a;M ·Fn34393(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1
A	l0+8(FP),K
C	F,G;C	H,F;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn32778(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),I
A	l0+8(FP),L
D	L,L;A(I)(L),O;P$0,O;Aa	a0;C	g,F;Q	a3;a0:J$16,F,O;D	O,O;A(I)(O),H;D	H,O;A(I)(O),O;J$16,O,O;D	O,O;A(I)(O),I;s	56(G),(O,Y);q	Y,I;AA	a5;J	I<<4,O,I;s(I),(I,u);C	Ty2(SB),O;q	O,I;n	a4;A	F,76a;C	L,80a;C(u),K;C	G,F;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;A	F,72a;C	K,F;A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn34825(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	72a,F;N	F,a3;C	32(K),H;C	80a,K;C$7,G;A	G,(H)(K);C	g,F;a3:
A F,r0+16(FP)
R(T)
a4:C	I,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AD$0

TEXT ·Fn32781(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;X(H,K),16a;M ·gcasmFwdFn32778(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),I
A	l1+12(FP),L
D	L,L;A(I)(L),O;P$0,O;Aa	a0;C	g,F;Q	a3;a0:J$16,F,O;D	O,O;A(I)(O),H;D	H,O;A(I)(O),O;J$16,O,O;D	O,O;A(I)(O),I;s	56(G),(O,Y);q	Y,I;AA	a5;J	I<<4,O,I;s(I),(I,u);C	Ty2(SB),O;q	O,I;n	a4;A	F,76a;C	L,80a;C(u),K;C	G,F;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;A	F,72a;C	K,F;A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn34825(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	72a,F;N	F,a3;C	32(K),H;C	80a,K;C$7,G;A	G,(H)(K);C	g,F;a3:
A F,r0+16(FP)
R(T)
a4:C	I,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);AD$0

TEXT ·Fn32808(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$25,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25862788,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32815(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$13,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25862972,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32823(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$11,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25863244,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32839(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$9,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25863632,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32860(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$12,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25864076,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32865(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);W$4,I,L;D	L,L;C$8,O;A	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25864224,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32867(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$12,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25864288,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32887(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$10,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25865234,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32889(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$13,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25865256,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32891(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$12,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25865320,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32893(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$11,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25865346,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32895(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;A	I,52a;W$16,I,K;A	K,80(F);J$4,H,L;D	L,L;C$2,O;AF	O,(G)(L);D	H,L;C$26254004,O;A	O,(G)(L);W$4,I,L;D	L,L;C$7,O;A	O,(G)(L);W$8,I,I;D	I,I;C$25865408,L;A	L,(G)(I);C(G)(I),I;D	K,L;C	I,(G)(L);C F,8a;X(H,K),16a;M ·gcasmFwdFn35561(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:A	52a,F;A	F,80(G)
R(T)

TEXT ·Fn32975(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25867676,L;A	L,(I)(G);J$12,H,G;D	G,G;A(I)(G),L;Z	L,a2;D	L,O;A(I)(O),O;J$4,O,O;D	O,O;A(I)(O),I;s	56(F),(O,Y);q	Y,I;AA	a4;J	I<<4,O,I;s(I),(I,u);C	Ty6(SB),O;q	O,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(u),K;C	L,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),I;C	K,F
A	l0+8(FP),H
C	32a,G;Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	g,(I)(G);A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn33034(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;C$25873524,I;A	I,(K)(G);J$364,H,G;D	G,G;A(K)(G),G;Z	G,a0;A	G,68a;J$68,G,H;C F,8a;A H,16a;M ·Fn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a2;A	68a,K;J$4,K,H;C F,8a;A H,16a;M ·Fn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a2;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),K
A	l0+8(FP),H
a0:J$32,H,G;D	G,G;d(K)(G),G;Z	G,a1;J$24,H,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),K;N	K,a2
A	l0+8(FP),H
a1:C	H,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn33066(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),I;J$8,H,L;D	L,L;C$10,O;C	O,(I)(L);D	H,L;C	g,(I)(L);J$16,H,H;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;C	32(G),I
A	l0+8(FP),H
J$92,H,L;D	L,L;A	g,(I)(L);J$88,H,L;D	L,L
A	l1+12(FP),O
A	O,(I)(L);J$80,H,L;D	L,L;C	g,(I)(L);J$20,H,L;D	L,L;w(I)(L),I;P$32,I;Af	a2;C	F,K;C	G,F
A	l3+20(FP),G
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn33067(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a1;a0:C	g,F
A F,r0+24(FP)
R(T)
a1:
A	l0+8(FP),H
a2:C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn33098(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25874084,L;A	L,(I)(G);J$4,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn33107(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25874276,L;A	L,(I)(G);J$16,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn33168(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),I;J$8,I,L;D	L,L;A(K)(L),K;P$2,K;Aq	a3
C	F,m+0(FP)
C	G,64a;A	I,60a;C$824,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a2;C	F,H;C	K,F;A	60a,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn33144(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,56a;C	G,F;A	60a,H;C F,8a;A H,16a;M ·gcasmFwdFn34825(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	32(K),H;C	64a,K;A	56a,F;A	F,(H)(K);J$8,F,K;D	K,K;A(H)(K),G;J$1,G,G;A	G,(H)(K)
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	I,F
A F,r0+16(FP)
R(T)

TEXT ·Fn33179(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),Y;A	96(F),f;W	f,Y,f;P$65536,f;AH	a0;M Hp6(SB);Q	a4;a0:C	32(F),f;W$16,Y,j;A	j,80(F);W$4,Y,j;D	j,j;A	g,(f)(j);D	H,j;A(f)(j),j;J$44,j,j;D	j,j;A(f)(j),f;s	56(F),(j,U);q	U,f;AA	a3;J	f<<4,j,f;s(f),(f,u);C	Ty11(SB),j;q	j,f;n	a2
C	F,m+0(FP)
A	Y,52a;C(u),f;W$4,Y,O;M(f)
C	m+0(FP),Y
A	40(Y),f;Z	f,a1;C	g,F
A F,r0+32(FP)
R(T)
a1:A	52a,H;A	H,80(Y)
A F,r0+32(FP)
R(T)
a2:C	f,F;C	j,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;Q	a4

TEXT ·Fn33203(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),Y;A	80(F),f;W$16,f,j;A	j,80(F);W$2,f,j;D	j,j;AF	K,(Y)(j);J$4,H,j;D	j,j;d(Y)(j),U;AL$0,U,a0;C$2,U;AF	U,(Y)(j);a0:
C	F,m+0(FP)
A	f,100a;J$8,H,U;D	U,U;A(Y)(U),U;AF(Y)(j),Y;y$5,Y,$27,j;W$2,f,I;P$0,Y;t	LT,U,j,G;C	g,K;C	g,L;C$1,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn35518(SB);A 40a,F
C	m+0(FP),Y
A	40(Y),f;Z	f,a1;C	g,F
A F,r0+16(FP)
R(T)
a1:A	100a,H;A	H,80(Y)
A F,r0+16(FP)
R(T)

TEXT ·Fn33304(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
W$32,G,K;A	K,80(F);C$2436,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;N	F,a1;C	32(K),G;Q	a2;a1:A	F,68a;C	F,H;C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn31892(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;A	68a,F
C	m+0(FP),K
a2:
A	l0+8(FP),H
D	H,I;A(G)(I),I;J$196,I,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty3(SB),I;q	I,G;n	a5;C(u),G;C	F,I;C	K,F;C	I,K;M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a4;a3:
R(T)
a4:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn33325(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
AG l1+16(FP),F0
A l2+24(FP),K
C	32(F),O;A	80(F),Y;W$16,Y,f;A	f,80(F);D	K,f;A(O)(f),f;P$0,f;AW	a1;D	H,f;A(O)(f),f;J$24,f,f;D	f,f;A(O)(f),O;s	56(F),(f,j);q	j,O;AA	a4;J	O<<4,f,O;s(O),(O,u);C	Ty13(SB),f;q	f,O;n	a3
C	F,m+0(FP)
A	Y,52a;C(u),O;W$4,Y,G;W$8,Y,I;C	K,L;C	g,K;M(O)
C	m+0(FP),O
A	40(O),Y;N	Y,a0;C	32(O),H;A	52a,K;W$8,K,G;D	G,G;A(H)(G),H;P$0,H;AB	NE,H;Q	a2;a0:C	g,F
A F,r0+32(FP)
R(T)
a1:C	Y,K;C	F,O;C	g,H;a2:A	K,80(O);C	H,F
A F,r0+32(FP)
R(T)
a3:C	O,F;C	f,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn33339(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25880268,L;A	L,(I)(G);J$112,H,G;D	G,G;A(I)(G),G;Z	G,a1;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn35751(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn33363(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;W	O,L,O;P$65536,O;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),O;W$32,L,L;A	L,80(F);D	H,L;A(O)(L),L;J$24,L,L;D	L,L;A(O)(L),L;s	56(F),(O,Y);q	Y,L;AA	a4;J	L<<4,O,L;s(L),(L,u);C	Ty7(SB),O;q	O,L;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
C(u),L;C	G,K;C	I,G;M(L)
C	m+0(FP),I
A	40(I),L;N	L,a2;Z	F,a1
A	l2+16(FP),F
Z	F,a1;C	32(I),L
A	l0+8(FP),O
J$4,O,O;D	O,O;A(L)(O),L
A	l3+20(FP),O
J	L,O,H
A	l1+12(FP),K
C	F,G;C	I,F;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
C	m+0(FP),I
a1:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a2:
R(T)
a3:C	L,F;C	O,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn33383(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;J$4,K,O;D	O,O;w(L)(O),O;C	O,Y;AF	O,O;C$17,f;AU	f,Y;r	a0;C	g,Y;Q	a2;a0:AL$1,O,a1;J$6,K,Y;Q	a2;a1:J$16,K,f;D	f,f;A(L)(f),Y;a2:
C	F,m+0(FP)
J$8,K,f;D	f,f;A(L)(f),L;y$5,O,$27,f;P$0,O;t	LT,L,f,L;C	Y,K;C	G,I;C	L,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn33381(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Z	L,a3;C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn33399(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),O;J$4,K,Y;D	Y,Y;w(O)(Y),Y;C	Y,f;AF	Y,Y;C$17,j;AU	j,f;r	a0;C	g,f;Q	a2;a0:AL$1,Y,a1;J$6,K,f;Q	a2;a1:J$16,K,j;D	j,j;A(O)(j),f;a2:
C	F,m+0(FP)
J$8,K,j;D	j,j;A(O)(j),O;y$5,Y,$27,j;P$0,Y;t	LT,O,j,O;C	f,K;C	I,L;C	G,I;C	O,G;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn33400(SB);A 40a,F
C	m+0(FP),O
A	40(O),O;Z	O,a3;C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn33466(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a0
C	F,m+0(FP)
C	32(F),K;W$4,H,G;D	G,I;A(K)(I),K;Z	K,a1
A	H,l0+8(FP)
A	G,64a;J	K<<6,H,K;W$64,K,K;Q	a4;a0:
R(T)
a1:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a0;a2:
R(T)
a3:A	68a,I;W$64,I,I;C	K,F;C	I,K;a4:A	K,68a;C	K,H;C F,8a;A H,16a;M ·Fn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2
A	l0+8(FP),G
P	G,F;n	a3;C	K,F;A	64a,G;Q	a1

TEXT ·Fn33503(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C$28248444,H;C F,8a;A H,16a;M ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),G
A	l0+8(FP),I
J$324,I,L;D	L,L;A(G)(L),O;N	O,a3
A	l1+12(FP),K
D	K,O;A(G)(O),O;P$0,O;Aa	a0;C	g,O;Q	a3;a0:C	L,64a;J$284,I,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn33608(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(G),K;C	64a,I;A	F,(K)(I);C	F,O;C	G,F;C	K,G;a3:A	O,60a;C	·_consts+1544(SB),K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn37808(SB);A	60a,F
A F,r0+16(FP)
R(T)

TEXT ·Fn33632(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25886052,L;A	L,(I)(G);J$8,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn33633(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25886052,L;A	L,(I)(G);J$8,H,G;D	G,G;A(I)(G),G;Z	G,a1;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn33661(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C$8,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a2;A	F,60a;C	32(K),G;J$4,F,I;D	I,I;C	I,64a;A	g,(G)(I);D	F,I;C$25886316,L;A	L,(G)(I);C	K,F;C$28249056,H;C F,8a;A H,16a;M ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),K;Z	K,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	32(F),K
A	l0+8(FP),G
J$4,G,G;D	G,G;A(K)(G),G;C	64a,I;A	G,(K)(I);J$4,G,G;D	G,G;A(K)(G),I;J$1,I,I;A	I,(K)(G);C	·_consts+1552(SB),G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn37808(SB);A	60a,F;a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn33676(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25886480,L;A	L,(I)(G);J$4,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn33683(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$4,G,L;D	L,L;w(I)(L),O;z$1,O,Y;z$30,O,O;J$4,H,f;D	f,f;P$0,Y;C$2,Y;t	NE,Y,O,O;AF	O,(I)(L);A(I)(f),L;AL$31,K,a0;C	g,L;Q	a2;a0:J$4,L,O;D	O,O;A(I)(O),O;P	O,K;Aq	a1;C	g,L;Q	a2;a1:J$12,L,L;D	L,L;A(I)(L),L;J	K<<2,L,L;D	L,L;A(I)(L),L;a2:N	L,a3;C	g,F;Q	a5;a3:J$72,L,O;D	O,O;d(I)(O),I;Z	I,a4;C	g,F;Q	a5;a4:
C	F,m+0(FP)
J$4,L,K;C	G,H;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn35515(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a6;C$1,F;a5:
A F,r0+24(FP)
R(T)
a6:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn33696(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25886576,L;A	L,(I)(G);J$120,H,G;D	G,G;A(I)(G),G;Z	G,a1;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn35751(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn33698(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25886628,L;A	L,(I)(G);J$12,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn33699(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25886628,L;A	L,(I)(G);J$12,H,G;D	G,G;A(I)(G),G;Z	G,a1;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn33729(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25886824,L;A	L,(I)(G);J$12,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn33730(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25886824,L;A	L,(I)(G);J$12,H,G;D	G,G;A(I)(G),G;Z	G,a1;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn33749(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;P	H,K;r	a3;C	32(F),G;D	H,I;A(G)(I),I;W$4,I,I;D	I,I;A(G)(I),I;J$4,I,I;D	I,I;A(G)(I),I;D	K,L;A(G)(L),L;W$4,L,L;D	L,L;A(G)(L),L;J$4,L,L;D	L,L;A(G)(L),L;P	I,L;r	a0;C	g,H;Q	a2;a0:J$68,H,I;D	I,I;A(G)(I),I;J$68,K,L;D	L,L;A(G)(L),L;P	I,L;r	a1;C	g,H;Q	a2;a1:J$72,H,H;D	H,H;A(G)(H),H;J$72,K,K;D	K,K;A(G)(K),K;P	H,K;AB	EQ,H;a2:C	H,F
A F,r0+16(FP)
R(T)
a3:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn3375(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;C	·_consts+88(SB),L;J$16,H,K;d(I)(L),O;k	O,79a;C$1,O;k	O,(I)(L);C	·_consts+96(SB),L;C(I)(L),O;C	O,80a;C	g,(I)(L);C$1,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn3373(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a0
R(T)
a0:C	32(I),F;C	·_consts+96(SB),H;C	80a,K;C	K,(F)(H);C	·_consts+88(SB),H;d	79a,K;k	K,(F)(H)
R(T)

TEXT ·Fn33755(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;P	H,K;r	a1;C	32(F),G;D	H,I;A(G)(I),I;W$4,I,I;D	I,I;A(G)(I),I;J$4,I,I;D	I,I;A(G)(I),I;D	K,L;A(G)(L),L;W$4,L,L;D	L,L;A(G)(L),L;J$4,L,L;D	L,L;A(G)(L),L;P	I,L;r	a0;C	g,F
A F,r0+16(FP)
R(T)
a0:J$68,H,I;D	I,I;A(G)(I),I;J$68,K,L;D	L,L;A(G)(L),L;J$72,H,H;D	H,H;A(G)(H),H;J$72,K,K;D	K,K;A(G)(K),K;P	I,L;AB	EQ,G;P	H,K;AB	EQ,H;z	H,G,F
A F,r0+16(FP)
R(T)
a1:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn33758(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Y
C	32(F),G;D	H,I;C	I,64a;C$25887556,L;A	L,(G)(I);J$4,H,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0;C	g,F
A F,r0+40(FP)
R(T)
a0:C	32(G),H
A	l0+8(FP),F
J$72,F,K;D	K,K
A	l3+20(FP),G
A	G,(H)(K);J$68,F,K;D	K,K
A	l2+16(FP),G
A	G,(H)(K);J$84,F,K;D	K,K
A	l6+32(FP),G
A	G,(H)(K);J$80,F,K;D	K,K
A	l5+28(FP),G
A	G,(H)(K);J$76,F,K;D	K,K
A	l4+24(FP),G
A	G,(H)(K);C	64a,K;C$25887664,G;A	G,(H)(K)
A F,r0+40(FP)
R(T)

TEXT ·Fn33778(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;J$80,H,O;D	O,O;A(L)(O),O;P$0,O;AW	a0;C	g,F;Q	a4;a0:J$84,H,O;D	O,O;A(L)(O),O;N	O,a1;C	g,F;Q	a4;a1:D	O,O;J$76,H,H;D	H,H;A(L)(H),H;AG(L)(O),F0;P$2,H;r	a2;An	K,F1;FSUBD	F1,F0,F0;a2:N	H,a3;An	G,F1;FSUBD	F1,F0,F0;a3:D	I,H;AG	F0,(L)(H);C$1,F;a4:
A F,r0+24(FP)
R(T)

TEXT ·Fn33788(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);J$16,H,G;D	G,G;C	G,32a;A(I)(G),H;Z	H,a1;D	H,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a7;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a6
A	K,l1+12(FP)
C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),I
A	l1+12(FP),K
C	32a,G;a1:D	K,L;A(I)(L),L;J$12,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty2(SB),H;q	H,I;n	a4;C(u),G;C	K,H;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:C	32(K),H;C	32a,G;A	F,(H)(G);A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:C	I,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:Q	a8

TEXT ·Fn33789(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);J$20,H,G;D	G,G;C	G,32a;A(I)(G),H;Z	H,a1;D	H,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a7;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a6
A	K,l1+12(FP)
C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),I
A	l1+12(FP),K
C	32a,G;a1:D	K,L;A(I)(L),L;J$12,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty2(SB),H;q	H,I;n	a4;C(u),G;C	K,H;M(G)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:C	32(K),H;C	32a,G;A	F,(H)(G);A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:C	I,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:Q	a8

TEXT ·Fn33809(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),O;A	O,96a;W$48,O,Y;A	Y,80(F);W$36,O,O;C	H,K;C	g,G;C	g,I;C	g,L;C	O,H;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn34401(SB);A 40a,F
C	m+0(FP),O
A	40(O),Y;N	Y,a0;A	F,100a;C	F,H
A	l1+12(FP),K
C	O,F;C F,8a;X(H,K),16a;M ·gcasmFwdFn33173(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,92a;C	G,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:C	32(K),H
A	l1+12(FP),G
D	G,G;A(H)(G),H;A	96a,G;A	G,80(K);P$0,H;A	92a,H;t	LE,H,g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn3394(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+88(SB),I;J$16,H,K;d(G)(I),L;k	L,63a;C$1,L;k	L,(G)(I);C	·_consts+96(SB),I;C(G)(I),L;C	L,64a;C	g,(G)(I);C F,8a;X(H,K),16a;M ·gcasmFwdFn3393(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:C	32(G),F;C	·_consts+96(SB),H;C	64a,K;C	K,(F)(H);C	·_consts+88(SB),H;d	63a,K;k	K,(F)(H)
R(T)

TEXT ·Fn33996(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$1110,H,I;D	I,I;w(G)(I),I;W	I,K,I;AL$31,I,a0;C	g,F;Q	a3;a0:J$1112,H,L;D	L,L;A(G)(L),L;P	I,L;AW	a1;C	g,F;Q	a3;a1:J$1104,H,L;D	L,L;A(G)(L),L;J	I<<2,L,I;D	I,I;A(G)(I),H;N	H,a2;C	g,F;Q	a3;a2:D	H,I;A(G)(I),I;J$16,I,I;D	I,I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a5
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),K;N	K,a4;a3:
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn33997(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$1110,H,I;D	I,I;w(G)(I),I;W	I,K,I;AL$31,I,a0;C	g,F;Q	a3;a0:J$1112,H,L;D	L,L;A(G)(L),L;P	I,L;AW	a1;C	g,F;Q	a3;a1:J$1104,H,L;D	L,L;A(G)(L),L;J	I<<2,L,I;D	I,I;A(G)(I),H;N	H,a2;C	g,F;Q	a3;a2:D	H,I;A(G)(I),I;J$20,I,I;D	I,I;A(G)(I),G;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a5
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),K;N	K,a4;a3:
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn34045(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$16,H,G;D	G,G;A(I)(G),G;Z	G,a2;J$8,H,G;D	G,G;A(I)(G),H;D	H,G;A(I)(G),G;J$16,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a7;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a6
C	F,m+0(FP)
A	K,l1+12(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G;D	F,I;A(G)(I),I;J$20,I,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(G,u);C	Ty3(SB),H;q	H,G;n	a4;C(u),G;C	F,H;C	K,F
A	l1+12(FP),K
M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a3;a1:
R(T)
a2:C	F,G;a3:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a4:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn34046(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a8;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$12,H,G;D	G,G;A(I)(G),G;Z	G,a2;J$4,H,G;D	G,G;A(I)(G),H;D	H,G;A(I)(G),G;J$16,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a7;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a6
C	F,m+0(FP)
A	K,l1+12(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),G;D	F,I;A(G)(I),I;J$20,I,I;D	I,I;A(G)(I),G;s	56(K),(I,L);q	L,G;AA	a5;J	G<<4,I,G;s(G),(G,u);C	Ty3(SB),H;q	H,G;n	a4;C(u),G;C	F,H;C	K,F
A	l1+12(FP),K
M(G)
C	m+0(FP),G
A	40(G),I;Z	I,a3;a1:
R(T)
a2:C	F,G;a3:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a4:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn3415(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+88(SB),I;J$16,H,K;d(G)(I),L;k	L,63a;C$1,L;k	L,(G)(I);C	·_consts+96(SB),I;C(G)(I),L;C	L,64a;C	g,(G)(I);C F,8a;X(H,K),16a;M ·gcasmFwdFn3414(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:C	32(G),F;C	·_consts+96(SB),H;C	64a,K;C	K,(F)(H);C	·_consts+88(SB),H;d	63a,K;k	K,(F)(H)
R(T)

TEXT ·Fn34152(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C$80,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;Z	F,a3;A	F,76a;C	F,H;C	g,G;C	K,F
A	l0+8(FP),K
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn34166(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;A	F,68a;C	32(I),K;D	F,G;C$25893512,L;A	L,(K)(G);C	I,F;C$96,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;A	40(K),I;Z	I,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:Z	F,a2;A	F,72a;C	G,80a;C	F,H;C$96,G;C	K,F;C$25893792,K;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	72a,F;C	80a,G;a2:A	68a,H;J$76,H,H;D	H,H;A	F,(G)(H);A	76a,F;a3:
A F,r0+16(FP)
R(T)

TEXT ·Fn34203(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+1560(SB),I;A(G)(I),I;P$2,I;r	a1
A	H,l0+8(FP)
C$28249700,H;C F,8a;A H,16a;M ·gcasmFwdFn35370(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;N	F,a0;C	32(K),G;C	K,F
A	l0+8(FP),H
Q	a1;a0:C	K,F;C F,8a;M ·gcasmFwdFn34202(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3;C$28249700,H;C F,8a;A H,16a;M ·gcasmFwdFn35371(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),G
A	l0+8(FP),H
a1:C	·_consts+1568(SB),I;A(G)(I),G;N	G,a2;C	g,F;Q	a4;a2:C	H,K;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn35250(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a4;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:
A F,r0+16(FP)
R(T)

TEXT ·Fn34216(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;D	I,O;A(L)(O),L;P$0,L;AW	a1;P$2,G;n	a0;J$76,K,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2
R(T)
a0:J$40,K,H;J$4,K,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn34359(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a2
A	l0+8(FP),H
C	F,K;C	L,F;C F,8a;X(H,K),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2
R(T)
a1:C F,8a;M ·gcasmFwdFn34415(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a2;C	F,K;C	H,F
A	l0+8(FP),H
C F,8a;X(H,K),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn34222(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),Y;D	O,O;A(Y)(O),O;P$0,O;Aa	a0;C	g,F;Q	a4;a0:W	H,K,K;P$0,K;AW	a1;C$1,F;Q	a4;a1:
C	F,m+0(FP)
Z	L,a2
A	H,l0+8(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	K,52a;C	L,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn34292(SB)
C	m+0(FP),F
A	40(F),G;N	G,a5;C	32(F),Y
A	l0+8(FP),H
A	52a,K
A	l2+16(FP),G
A	l3+20(FP),I
a2:AL$14,I,a3;C$1,F;Q	a4;a3:D	G,I;A(Y)(I),I;J$8,I,I;D	I,I;A(Y)(I),I;s	56(F),(L,O);q	O,I;AA	a7;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a6;C(u),I;C	H,L;C	G,H;C	K,O;C	L,K;C	O,G;M(I)
C	m+0(FP),I
A	40(I),I;N	I,a5;C$1,F;a4:
A F,r0+32(FP)
R(T)
a5:C	g,F
A F,r0+32(FP)
R(T)
a6:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);AD$0

TEXT ·Fn34229(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),G;P	K,L;AB	GE,Y;P$0,K;AB	GT,f;AU	f,Y;r	a1;J$8,H,Y;D	Y,Y;A(G)(Y),Y;J$12,H,f;D	f,f;A(G)(f),j;W	j,Y,Y;P	Y,K;AW	a0;D	O,K;A	Y,(G)(K);J$4,H,H;D	H,H;A(G)(H),H;A(G)(f),K;J	K,H,F
A F,r0+32(FP)
R(T)
a0:D	O,H;A	L,(G)(H);C	I,F
A F,r0+32(FP)
R(T)
a1:D	O,H;A	g,(G)(H);C	g,F
A F,r0+32(FP)
R(T)

TEXT ·Fn34240(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$8,H,I;D	I,I;J$12,H,H;D	H,H;A(G)(H),H;J	K<<3,H,H;D	H,H;A(G)(I),K;A(G)(H),H;AZ$31,H,a0;D	K,K;A(G)(K),K;J	H,K,H;D	H,H;d(G)(H),F
A F,r0+16(FP)
R(T)
a0:D	K,K;A(G)(K),K;At	H,I;J	K,I,I;D	I,I;d(G)(I),I;W	H,K,H;D	H,H;d(G)(H),H;AE	I<<8,H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn34253(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;W	O,L,O;P$65536,O;AH	a0;M Hp6(SB);Q	a8;a0:C	32(F),O;W$32,L,L;A	L,80(F);D	H,L;A(O)(L),Y;J$60,Y,Y;D	Y,Y;A(O)(Y),O;s	56(F),(Y,f);q	f,O;AA	a7;J	O<<4,Y,O;s(O),(O,u);C	Ty4(SB),Y;q	Y,O;n	a6
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
C	L,32a;C(u),G;C	I,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1
A	l1+12(FP),H
Z	H,a2;C	32(G),I;C	32a,L;A(I)(L),L;J$68,L,L;D	L,L;A(I)(L),I;s	56(G),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(F,u);C	Ty7(SB),H;q	H,F;n	a4;C(u),I;C	G,F
A	l0+8(FP),H
A	l2+16(FP),K
C	g,G;M(I)
C	m+0(FP),I
A	40(I),L;Z	L,a3;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	G,I;a3:A	80(I),H;J$32,H,H;A	H,80(I)
A F,r0+24(FP)
R(T)
a4:C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	O,F;C	Y,H;C	Ty1(SB),K;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;Q	a8

TEXT ·Fn34266(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),I;P$0,I;Aa	a0;C	g,F;Q	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	K,80a;J$52,H,K;D	K,K;C	K,72a;A(G)(K),K;J$1,K,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),I;Z	F,a2;C	72a,L;A(I)(L),L;AQ$1,L;r	a1;A	F,68a;J$1,L,G
A	l0+8(FP),L
D	L,L;A(I)(L),I;C	F,H;C	K,F;C	I,K;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	68a,F;a1:
A F,r0+16(FP)
R(T)
a2:C	80a,H;C$7,K;A	K,(I)(H);C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn34273(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),L;J$52,H,O;D	O,O;C	O,64a;A(L)(O),L;J$2,L,K;C	G,I;C	g,G;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn34269(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a2;Z	F,a0;C	32(L),H;C	64a,K;A(H)(K),G;J$1,G,I;A	I,(H)(K)
A	l0+8(FP),F
D	F,I;A(H)(I),L;J	G,L,G;D	G,G
A	l1+12(FP),L
k	L,(H)(G);A(H)(I),G;A(H)(K),K;J	G,K,K;D	K,K;k	g,(H)(K);Q	a1;a0:
A	l0+8(FP),F
a1:
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn34382(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),O;J$596,H,Y;D	Y,Y;A(O)(Y),O;J$44,H,Y;P$768,O;n	a0;C	Y,H;C	K,I;C	G,L;C$8540363,K;C	g,G;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn34368(SB)
C	m+0(FP),F
A	40(F),O;Z	O,a1;Q	a2;a0:C	Y,H;C	K,I;C	G,L;C$8540363,K;C	g,G;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn34369(SB)
C	m+0(FP),F
A	40(F),O;N	O,a2;a1:
A	l0+8(FP),H
C$3,K
A	l2+16(FP),G
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn34373(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Z	I,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn34383(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),O;J$596,H,Y;D	Y,Y;A(O)(Y),O;J$44,H,Y;P$768,O;n	a0;C	Y,H;C	K,I;C	G,L;C$8528911,K;C	g,G;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn34368(SB)
C	m+0(FP),F
A	40(F),O;Z	O,a1;Q	a2;a0:C	Y,H;C	K,I;C	G,L;C$8528911,K;C	g,G;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn34369(SB)
C	m+0(FP),F
A	40(F),O;N	O,a2;a1:
A	l0+8(FP),H
C$4,K
A	l2+16(FP),G
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn34373(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Z	I,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn34393(SB),$80-12
E
C m+0(FP),F
A	80(F),K;A	K,64a;W$16,K,K;A	K,80(F);C$28249880,H;C F,8a;A H,16a;M ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K;s	·_consts+1576(SB),(G,I);A(K)(I),H;A(K)(G),K;A	K,68a;C F,8a;A H,16a;M ·gcasmFwdFn37808(SB);A	68a,F;Z	F,a0
C	m+0(FP),K
Q	a2;a0:
C	m+0(FP),F
C	32(F),K;A	64a,G;W$4,G,I;D	I,I;A	g,(K)(I);W$4,G,H;C F,8a;A H,16a;M ·gcasmFwdFn34386(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	g,F
A F,r0+8(FP)
R(T)
a2:A	64a,H;A	H,80(K)
A F,r0+8(FP)
R(T)

TEXT ·Fn34410(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$4,H,G;D	G,G;d(K)(G),G;Z	G,a2;P$1,G;r	a1;P$2,G;r	a0;M Hp6(SB);Q	a8;a0:J$28,H,G;D	G,G;A(K)(G),G;J$4,G,G;D	G,G;A(K)(G),K;N	K,a3;C$9844351,K;Q	a3;a1:J$19,H,K;Q	a3;a2:C$9844351,K;a3:
C	F,m+0(FP)
A	K,60a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	60a,H;Z	H,a5;P$0,F;Aa	a4;A	F,56a;W$32,F,F
C	m+0(FP),K
C	32(K),K;C	K,64a;C$32,H;Z H,gcasmdivs180;AQ$1,H;r gcasmdivs180;As H,F,F;B gcasmdivd180;gcasmdivs180:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd180:A	56a,K;A	60a,G;C	64a,I;C	G,H;C	g,L;Q	a7;a4:C	g,F;Q	a6;a5:C	g,F;a6:
A F,r0+16(FP)
R(T)
a7:D	G,O;d(I)(O),O;C$37,Y;AM	L,O,Y,L;J	F,G,G;J$1,G,G;J	K,H,O;P	O,G;Af	a7;C	L,F;Q	a6;a8:Q	a8

TEXT ·Fn34414(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$4,H,G;D	G,G;d(K)(G),G;Z	G,a2;P$1,G;r	a1;P$2,G;r	a0;M Hp6(SB);Q	a6;a0:J$28,H,G;D	G,G;A(K)(G),G;J$4,G,G;D	G,G;A(K)(G),K;P$0,K;C$9844351,G;t	NE,K,G,H;C F,8a;A H,16a;M ·gcasmFwdFn35321(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;N	K,a4
A F,r0+16(FP)
R(T)
a1:J$19,H,K;Q	a3;a2:C$9844351,K;a3:C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn35321(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a5;a4:C	g,F
A F,r0+16(FP)
R(T)
a5:
A F,r0+16(FP)
R(T)
a6:Q	a6

TEXT ·Fn34430(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,K;A(G)(K),K;P$0,K;AW	a2;J$108,H,K;D	K,K;A(G)(K),K;N	K,a0;C$9844351,K;a0:D	K,I;d(G)(I),G;Z	G,a1
C	F,m+0(FP)
C	g,H;Q	a5;a1:C	g,F;Q	a3;a2:C	g,F;a3:
A F,r0+16(FP)
R(T)
a4:C	G,F;C	K,H;C	L,K;a5:A	K,68a;A	H,64a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	64a,K;J$1,K,K
C	m+0(FP),G
C	32(G),I;A	68a,L;J	L,F,L;J$1,L,L;D	L,O;d(I)(O),I;N	I,a4;C	K,F;Q	a3

TEXT ·Fn34645(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25985356,L;A	L,(I)(G);J$4,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn34646(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25985356,L;A	L,(I)(G);J$4,H,G;D	G,G;A(I)(G),G;Z	G,a1;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn34651(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25985388,L;A	L,(I)(G);J$4,H,G;D	G,G;A(I)(G),G;Z	G,a2;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a4;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	K,F
A	l0+8(FP),H
Q	a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:A	80(F),K;J$32,K,K;A	K,80(F);C	H,F
A F,r0+16(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn34652(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);D	H,G;C$25985388,L;A	L,(I)(G);J$4,H,G;D	G,G;A(I)(G),G;Z	G,a1;D	G,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
C(u),K;C	G,H;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn34669(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;A	80(F),L;A	L,84a;W$16,L,O;A	O,80(F);W$4,L,O;D	O,O;A	g,(I)(O);J$240,H,O;D	O,O;C	O,88a;A(I)(O),Y;J$8,Y,f;D	f,f;A(I)(f),f;J	f<<2,Y,j;J$24,j,j;D	j,U;A(I)(U),U;P$0,U;AW	a3;J$12,Y,S;D	S,S;A(I)(S),S;J	S<<2,Y,V;J$24,V,V;D	V,c;A(I)(c),c;AZ$31,c,a2;Z	U,a1;Z	c,a0;P	f,S;r	a8;C	I,96a;A	Y,80a;Q	aa;a0:J$20,Y,f;D	f,f;A	S,(I)(f);Q	a7;a1:J$20,Y,U;D	U,U;A	f,(I)(U);C	j,V;Q	a7;a2:C	g,H;Q	a4;a3:C	g,H;a4:N	H,a5;A(I)(O),H;W$4,L,G;C	g,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn34693(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a6;C	32(I),H;C	I,F;A	84a,L;C	88a,O;C	H,I;a5:A(I)(O),H;J$4,H,K;D	K,K;A(I)(K),K;J$16,H,G;D	G,G;A(I)(G),G;J$232,K,O;D	O,O;A	G,(I)(O);J$288,K,G;D	G,G;k	g,(I)(G);J$20,H,G;D	G,G;A(I)(G),G;J	G<<1,H,H;J$536,H,H;D	H,H;w(I)(H),H;J$236,K,K;D	K,K;A	H,(I)(K);A	L,80(F);C	g,F
A F,r0+16(FP)
R(T)
a6:C	g,F
A F,r0+16(FP)
R(T)
a7:D	V,f;A(I)(f),f;J$16,Y,Y;D	Y,Y;A	f,(I)(Y);C$1,H;Q	a4;a8:W$1,f,f;z$127,f,f;J$20,Y,j;D	j,j;A	f,(I)(j);J	f<<2,Y,f;J$24,f,V;Q	a7;a9:C	I,S;aa:A	S,72a;A	f,76a;J	S,f,K;P	S,f;C$128,G;t	GT,G,g,G;J	K,G,F;C$2,H;Z H,gcasmdivs496;AQ$1,H;r gcasmdivs496;As H,F,F;B gcasmdivd496;gcasmdivs496:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd496:z$127,F,K;A	80a,G;J	K<<2,G,I;J$24,I,I;D	I,I;C	96a,L;A(L)(I),I;P$0,I;Aa	ab;A	76a,f;Q	ac;ab:J$1,F,I;z$127,I,f;ac:A	72a,I;t	GT,K,I,I;P	I,f;n	a9
C	m+0(FP),F
C	L,I;A	84a,L;C	88a,O;C	G,Y;Q	a8

TEXT ·Fn34718(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;J$68,H,G;D	G,G;A(K)(G),I;J$8,I,L;D	L,L;A(K)(L),L;Z	L,a0;C	G,64a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn34700(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K;C	64a,G;A(K)(G),I;a0:J$8,I,G;D	G,G;A	g,(K)(G);C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn34700(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a1;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),K
J$4,K,H;C F,8a;A H,16a;M ·Fn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a2;a1:
R(T)
a2:
R(T)

TEXT ·Fn34721(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$8,H,I;D	I,I;A(G)(I),H;C F,8a;X(H,K),16a;M ·gcasmFwdFn35250(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;Z	F,a1;C	32(G),H;J$68,F,K;D	K,K;A(H)(K),K;J$8,K,K;D	K,K;A(H)(K),K;D	K,G;A(H)(G),G;N	G,a0;J$8,K,K;D	K,K;A(H)(K),K;J$16,K,K;D	K,K;A(H)(K),K
A	l0+8(FP),G
J$80,G,I;D	I,I;A	K,(H)(I);J$16,G,F
A F,r0+16(FP)
R(T)
a0:
A	l0+8(FP),G
J$80,G,G;D	G,G;A	g,(H)(G);J$24,K,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn34752(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$72,H,L;D	L,L;d(I)(L),L;Z	L,a1
A	H,l0+8(FP)
A	G,l2+16(FP)
D	K,K;A(I)(K),K;A	K,64a;C$64,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;Z	F,a0;A	F,68a
A	l0+8(FP),G
J$8,G,G;C	F,H;C	K,F;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a2;A	68a,F
C	m+0(FP),K
a0:A	64a,H
A	l0+8(FP),G
A	l2+16(FP),I
C	F,L;C	K,F;C	L,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn35252(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2
R(T)
a1:D	K,G;A(I)(G),G;J$8,H,K;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn35259(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn34854(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;P	H,K;r	a3;C	32(F),G;D	H,I;A(G)(I),I;W$4,I,I;D	I,I;A(G)(I),I;J$4,I,I;D	I,I;A(G)(I),I;D	K,L;A(G)(L),L;W$4,L,L;D	L,L;A(G)(L),L;J$4,L,L;D	L,L;A(G)(L),L;P	I,L;r	a0;C	g,H;Q	a2;a0:J$4,H,I;D	I,I;A(G)(I),I;J$4,K,L;D	L,L;A(G)(L),L;P	I,L;r	a1;C	g,H;Q	a2;a1:J$12,H,H;D	H,H;A(G)(H),H;J$12,K,K;D	K,K;A(G)(K),K;P	H,K;AB	EQ,H;a2:C	H,F
A F,r0+16(FP)
R(T)
a3:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn34857(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$8,H,G;D	G,G;A(I)(G),L;N	L,a2;J$20,H,L;D	L,L;A(I)(L),H;D	H,L;A(I)(L),L;J$16,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty4(SB),L;q	L,I;n	a4
C	F,m+0(FP)
C	G,32a;C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),H;C	32a,I;A	F,(H)(I);Q	a3;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	F,G;C	K,F;a3:A	80(G),H;J$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn34860(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$8,H,G;D	G,G;A(I)(G),L;N	L,a2;J$24,H,L;D	L,L;A(I)(L),H;D	H,L;A(I)(L),L;J$16,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty4(SB),L;q	L,I;n	a4
C	F,m+0(FP)
C	G,32a;C(u),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),H;C	32a,I;A	F,(H)(I);Q	a3;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	F,G;C	K,F;a3:A	80(G),H;J$32,H,H;A	H,80(G)
A F,r0+16(FP)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn3490(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$24,H,G;D	G,G;C	G,64a;A(K)(G),G;J$16,H,I;D	I,I;A(K)(I),K;At	K,K;y$30,K,$1,K;W	K,G,K;AY$4,K,K;J$64,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,60a;C	32(K),G;J$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C	g,(G)(I);J$16,F,H;A	H,56a;C	K,F
A	l0+8(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,K;J$40,K,G;D	G,G;A	g,(H)(G);C	64a,G;A(H)(G),G;Z	G,a4
A	l0+8(FP),I
J$19,I,L;D	L,L;d(H)(L),L;AL$1,L,a0;J$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:J$32,I,L;Q	a2;a1:C	·_consts(SB),O;A(H)(O),O;J	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;d(H)(I),I;J$48,K,O;J	G<<4,L,Y;P$1,I;n	ab;z$3,G,I;N	I,a9;Q	a5;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:P$0,K;C$27981276,G;t	NE,K,G,K;D	K,K;C	g,(H)(K);A	56a,F
A F,r0+16(FP)
R(T)
a5:W$1,G,G;z$268435455,G,G;P$3,G;AA	a7;Q	a4;a6:J$64,O,O;C	G,L;a7:J$8,L,G;D	G,G;C(H)(G),G;J$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);J$24,L,G;D	G,G;C(H)(G),G;J$24,O,I;D	I,I;C	G,(H)(I);J$16,L,G;D	G,G;C(H)(G),G;J$16,O,I;D	I,I;C	G,(H)(I);J$40,L,G;D	G,G;C(H)(G),G;J$40,O,I;D	I,I;C	G,(H)(I);J$32,L,G;D	G,G;C(H)(G),G;J$32,O,I;D	I,I;C	G,(H)(I);J$48,L,G;D	G,G;C(H)(G),G;J$48,O,I;D	I,I;C	G,(H)(I);J$56,L,G;D	G,G;C(H)(G),G;J$56,O,I;D	I,I;C	G,(H)(I);J$64,L,G;P	G,Y;n	a6;Q	a4;a8:W$1,I,I;a9:J$8,L,f;D	f,f;C(H)(f),f;J$8,O,j;D	j,j;C	f,(H)(j);D	L,f;C(H)(f),f;D	O,j;C	f,(H)(j);J$16,O,O;J$16,L,L;P$1,I;n	a8;Q	a5;aa:J$16,O,O;C	G,L;ab:J$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;J$8,L,f;D	f,f;A(H)(f),f;J$8,O,j;D	j,j;A	f,(H)(j);J$4,O,j;D	j,j;A	G,(H)(j);D	O,G;A	I,(H)(G);AU$65280,f;r	ac;D	I,G;A(H)(G),I;J$1,I,I;A	I,(H)(G);ac:J$12,L,G;D	G,G;A(H)(G),G;J$12,O,I;D	I,I;A	G,(H)(I);J$16,L,G;P	G,Y;n	aa;Q	a4

TEXT ·Fn35041(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),L;W$32,I,I;A	I,80(F);D	K,I;J$8,K,O;D	O,O;A(L)(O),Y;s	56(F),(f,j);A(L)(I),H;q	j,Y;AA	a6;J	Y<<4,f,L;s(L),(L,u);C	Ty0(SB),Y;q	Y,L;n	a5
C	F,m+0(FP)
C	I,48a;C	O,40a;C(u),I;C	g,K;C$55295,G;M(I)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	40a,L;A(I)(L),L;s	56(F),(O,Y);C	48a,f;A(I)(f),H;q	Y,L;AA	a4;J	L<<4,O,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a3;C(u),I;C$57344,K;C$1114111,G;M(I)
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:
R(T)
a2:A	80(I),F;J$32,F,F;A	F,80(I)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	L,F;C	Y,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn35088(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),F;J$28,H,G;D	G,G;A(F)(G),G;z$15,G,G;P$1,K;AW	a0;J$48,H,I;D	I,I;P$0,G;C$8,L;t	EQ,L,g,L;A	L,(F)(I);P$1,K;r	a2;P$1,G;r	a1;Q	a2;a0:P$1,G;n	a2;a1:J$52,H,H;D	H,H;C$1,K;A	K,(F)(H);a2:
R(T)

TEXT ·Fn35140(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;W	O,L,O;P$65536,O;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),O;W$32,L,L;A	L,80(F);D	K,L;J$8,K,Y;D	Y,Y;A(O)(Y),Y;s	56(F),(f,j);A(O)(L),L;q	j,Y;AA	a4;J	Y<<4,f,O;s(O),(O,u);C	Ty0(SB),Y;q	Y,O;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
C(u),I;C	L,H;C	g,K;C$127,G;M(I)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),O
A	l0+8(FP),Y
J$8,Y,Y;D	Y,Y;A(O)(Y),Y;D	Y,Y;A(O)(Y),Y;J$24,Y,Y;D	Y,Y;A(O)(Y),H
A	l1+12(FP),K
A	l2+16(FP),G
C$5,I
A	l3+20(FP),L
C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn35158(SB)
C	m+0(FP),O
A	40(O),Y;Z	Y,a2;a1:
R(T)
a2:A	80(O),F;J$32,F,F;A	F,80(O)
R(T)
a3:C	O,F;C	Y,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn35169(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$40,H,G;D	G,G;A(K)(G),G;Z	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K
A	l0+8(FP),H
a0:J$30,H,G;D	G,G;d(K)(G),G;Z	G,a1;J$36,H,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K
A	l0+8(FP),H
a1:J$220,H,G;D	G,G;A(K)(G),G;Z	G,a2;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn35030(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K
A	l0+8(FP),H
a2:J$212,H,G;D	G,G;A(K)(G),H;Z	H,a3;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),K;N	K,a4;a3:
R(T)
a4:
R(T)

TEXT ·Fn35188(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;D	I,I;A(L)(I),I;P$0,I;AW	a1;D	G,I;A(L)(I),O;Z	O,a0
A	K,l1+12(FP)
C	L,80a;J$260,K,I;A	I,76a;J$8,H,O;D	O,O;A(L)(O),K;C	I,H;C$84,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
A	l1+12(FP),I
J$34,I,L;D	L,L;C$1,O;C	80a,Y;k	O,(Y)(L);J$8,I,L;D	L,L;A	76a,O;A	O,(Y)(L);Q	a2;a0:C$344,H;A	H,(L)(I);C	g,F
A F,r0+24(FP)
R(T)
a1:C	g,I;a2:C	I,F
A F,r0+24(FP)
R(T)

TEXT ·Fn35220(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;Z	G,a3;C	32(F),Y;D	G,f;A(Y)(f),j;P$0,j;AW	a1;Z	K,a0;D	K,j;d(Y)(j),j;Z	j,a0
C	F,m+0(FP)
C	g,I;C	g,L;C	G,O;C	K,G;C	H,K;C$8636404,H;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn35221(SB);A 40a,F
C	m+0(FP),Y
A	40(Y),Y;Z	Y,a2;C	g,F
A F,r0+24(FP)
R(T)
a0:C$1,H;A	H,(Y)(f);C	g,F
A F,r0+24(FP)
R(T)
a1:C	g,F;a2:
A F,r0+24(FP)
R(T)
a3:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn35224(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
k(F),AC;Z	O,a4;C	32(F),Y;D	O,f;A(Y)(f),j;P$0,j;AW	a2;Z	G,a0;Z	I,a0;D	G,j;d(Y)(j),j;N	j,a1;a0:C$1,H;A	H,(Y)(f);C	g,F
A F,r0+32(FP)
R(T)
a1:
C	F,m+0(FP)
C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn35221(SB);A 40a,F
C	m+0(FP),Y
A	40(Y),Y;Z	Y,a3;C	g,F
A F,r0+32(FP)
R(T)
a2:C	g,F;a3:
A F,r0+32(FP)
R(T)
a4:C	g,F
A F,r0+32(FP)
R(T)

TEXT ·Fn35229(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),K;P$0,K;Aa	a0;C	g,F;Q	a1;a0:
C	F,m+0(FP)
C	G,64a;C$28,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;C	32(K),H;Z	F,a2;J$8,F,K;D	K,K;C	g,(H)(K);J$16,F,K;D	K,K;C	g,(H)(K);D	F,K;C	g,(H)(K);J$24,F,K;D	K,K;C$-1,G;A	G,(H)(K);J$12,F,K;D	K,K;C$1,G;k	G,(H)(K);a1:
A F,r0+16(FP)
R(T)
a2:C	64a,K;C$7,G;A	G,(H)(K);C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn35292(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;D	G,G;A(I)(G),G;P$0,G;Aa	a0;C	g,H;Q	a3;a0:J$4,H,G;D	G,G;A(I)(G),G;N	G,a1;C	g,H;Q	a3;a1:D	G,G;A(I)(G),L;N	L,a2;C	g,H;Q	a3;a2:J$4,L,O;D	O,O;A(I)(O),O;A	O,(I)(G);D	L,G;A(I)(G),H;Z	K,a3;Z	H,a3
C	F,m+0(FP)
A	K,l1+12(FP)
A	H,68a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),K
C	32(K),K
A	l1+12(FP),G
D	G,G;A	F,(K)(G);A	68a,H;a3:C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn3536(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;C	·_consts+88(SB),I;J$16,H,K;d(G)(I),L;k	L,63a;C$1,L;k	L,(G)(I);C	·_consts+96(SB),I;C(G)(I),L;C	L,64a;C	g,(G)(I);C F,8a;X(H,K),16a;M ·gcasmFwdFn3537(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a0
R(T)
a0:C	32(G),F;C	·_consts+96(SB),H;C	64a,K;C	K,(F)(H);C	·_consts+88(SB),H;d	63a,K;k	K,(F)(H)
R(T)

TEXT ·Fn35378(SB),$48-12
E
C m+0(FP),F
C	32(F),K;C	·_consts+1592(SB),G;A(K)(G),H;Z	H,a0
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn35230(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),K;C	·_consts+1592(SB),H;A	g,(K)(H);a0:C	·_consts+1600(SB),H;A(K)(H),G;Z	G,a1;A	g,(K)(H);a1:C	·_consts+1608(SB),H;A	g,(K)(H);C	·_consts+1616(SB),H;A	g,(K)(H);C$1,F
A F,r0+8(FP)
R(T)
a2:C	g,F
A F,r0+8(FP)
R(T)

TEXT ·Fn35453(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$4,K,L;D	L,L;w(I)(L),O;C	O,Y;AL$0,Y,a1;d(I)(L),O;AL$0,O,a0;C$2,O;AF	O,(I)(L);a0:C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn35451(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a3
A F,r0+24(FP)
R(T)
a1:J$8,K,Y;D	Y,Y;A(I)(Y),Y;AF	O,O;y$5,O,$27,f;P$0,O;t	LT,Y,f,Y;Z	Y,a2;z$30,O,O;AF	O,(I)(L);a2:C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn35451(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Z	I,a4;a3:C	g,F
A F,r0+24(FP)
R(T)
a4:
A F,r0+24(FP)
R(T)

TEXT ·Fn35454(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$4,K,L;D	L,L;w(I)(L),O;C	O,Y;AL$0,Y,a0;d(I)(L),O;AL$0,O,a1;C$2,O;AF	O,(I)(L);Q	a1;a0:J$8,K,Y;D	Y,Y;A(I)(Y),Y;AF	O,O;y$5,O,$27,f;P$0,O;t	LT,Y,f,Y;Z	Y,a1;z$30,O,O;AF	O,(I)(L);a1:
C	F,m+0(FP)
W$4,H,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn35451(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Z	I,a2;C	g,F
A F,r0+24(FP)
R(T)
a2:
A F,r0+24(FP)
R(T)

TEXT ·Fn35467(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),H;J$4,I,K;D	K,K;d(H)(K),K;J$5,I,G;D	G,G;d(H)(G),G;J$8,I,L;D	L,L;d(H)(L),L;D	I,O;w(H)(O),O;J$9,I,Y;D	Y,Y;d(H)(Y),Y;J$10,I,f;D	f,f;d(H)(f),f;J$11,I,j;D	j,j;d(H)(j),j;J$12,I,I;D	I,I;d(H)(I),H;AE	G,K,K;P$0,K;AB	EQ,K;P$69,L;AB	EQ,G;z	G,K,K;P$19,O;AB	HI,G;z	K,G,K;P$109,Y;AB	EQ,G;z	G,K,K;P$111,f;AB	EQ,G;z	K,G,K;P$106,j;AB	EQ,G;z	K,G,K;P$1,H;AB	EQ,H;z	K,H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn35471(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;A	80(F),L;A	L,56a;W$80,L,O;A	O,80(F);W$68,L,O;D	O,O;C	O,80a;A	K,(I)(O);W$64,L,K;A	K,64a;W$60,L,Y;D	Y,Y;C$8,f;AF	f,(I)(Y);D	K,f;C$26254004,j;A	j,(I)(f);W$68,L,f;D	f,f;A(I)(f),f;N	f,a0;C$2,G;AF	G,(I)(Y);Q	a9;a0:AQ$1,G;Aq	a4;AB	EQ,j;y$31,G,$1,U;P$0,U;AB	EQ,S;AU	j,S;n	a4;AQ$1,G;Z	U,a1;n	a3;a1:r	a2;C$8,j;Q	a6;a2:
A	H,l0+8(FP)
A	U,68a;C	Y,72a;A	f,60a;C	f,H;C F,8a;A H,16a;M ·gcasmFwdFn35766(SB);A 24a,F
C	m+0(FP),K
C	32(K),I;C	72a,G;w(I)(G),L
A	l0+8(FP),H
A	64a,K;C	80a,O;C	G,Y;A	60a,f;D	68a,U;C	F,G;C	L,j
C	m+0(FP),F
A	56a,L;Q	a6;a3:J	G<<1,f,j;D	j,j;w(I)(j),j;Z	j,a5;a4:C$1,G;AF	G,(I)(Y);W$52,L,G;D	G,G;C	g,(I)(G);Q	a9;a5:C$8,j;a6:P$1023,G;AW	a7;z$31,j,j;AE	G<<5,j,j;P$0,U;Q	a8;a7:W$56,L,S;D	S,S;A	G,(I)(S);AE$-32,j,j;P$0,U;a8:AB	NE,U;W$48,L,S;D	S,S;A	f,(I)(S);AF	j,(I)(Y);W$52,L,Y;D	Y,Y;J	G,U,G;A	G,(I)(Y);a9:C F,8a;X(H,K),16a;M ·gcasmFwdFn35440(SB)
C	m+0(FP),F
A	40(F),G;N	G,aa;A	64a,H;C F,8a;A H,16a;M ·Fn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,ab;aa:
R(T)
ab:C	32(K),F;C	80a,H;A(F)(H),H;A	56a,G;W$72,G,I;D	I,I;A	H,(F)(I);A	G,80(K)
R(T)

TEXT ·Fn35478(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$4,K,L;D	L,L;w(I)(L),L;C	L,O;AF	L,L;C$17,Y;AU	Y,O;r	a0;C	g,O;Q	a2;a0:AL$1,L,a1;J$6,K,O;Q	a2;a1:J$16,K,Y;D	Y,Y;A(I)(Y),O;a2:
C	F,m+0(FP)
J$8,K,Y;D	Y,Y;A(I)(Y),I;y$5,L,$27,Y;P$0,L;t	LT,I,Y,G;C	O,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn35413(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a3
R(T)
a3:
R(T)

TEXT ·Fn35503(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$4,H,G;D	G,G;d(K)(G),I;AL$2,I,a0;J$16,H,I;D	I,I;A(K)(I),L;W$4,L,L;D	L,L;A(K)(L),O;W$1,O,Y;A	Y,(K)(L);P$1,O;n	a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,48a;A(K)(I),K;W$4,K,H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),K
A	l0+8(FP),H
C	48a,G;a0:C$1,F;AF	F,(K)(G);J$12,H,F;D	F,F;C	g,(K)(F)
R(T)
a1:
R(T)

TEXT ·Fn35521(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;C$26254004,I;A	I,(K)(G);J$4,H,G;D	G,G;d(K)(G),G;AL$2,G,a0;J$16,H,G;D	G,G;A(K)(G),I;W$4,I,I;D	I,I;A(K)(I),L;W$1,L,O;A	O,(K)(I);P$1,L;n	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A(K)(G),K;W$4,K,H;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1
A	l0+8(FP),H
a0:C	H,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn35525(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;AQ$1,K;AH	a0;C	g,H;Q	a2;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C$-1,G;C$1,I;C	g,L;C	g,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn35509(SB);A 40a,F
C	m+0(FP),Y
A	40(Y),f;N	f,a3;N	F,a1;C	g,H;Q	a2;a1:C	32(Y),H
A	l0+8(FP),K
J$4,K,G;D	G,G;w(H)(G),I;z$15,I,L;AE$16,L,L;AF	L,(H)(G);J$16,K,G;D	G,G;A(H)(G),H;z$2,I,G;J$6,K,K;P$0,G;t	NE,K,H,H;a2:C	H,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn35562(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),Y;J$16,I,f;D	f,f;A(Y)(f),f;J$4,I,j;D	j,j;w(Y)(j),j;z$2,j,U;J$6,I,S;J$8,I,V;D	V,V;A(Y)(V),Y;W	K,G,G;AF	j,j;y$5,j,$27,V;P$0,U;t	NE,S,f,I;P$0,j;t	LT,Y,V,Y;A	Y,f;z	f->31,Y,L;P$0,Y;t	GT,Y,g,O;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn35518(SB);A 40a,F
C	m+0(FP),Y
A	40(Y),Y;Z	Y,a0
R(T)
a0:
R(T)

TEXT ·Fn35634(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;A	80(F),G;A	G,68a;W$16,G,I;A	I,80(F);W$4,G,I;D	I,I;A	g,(K)(I);W$4,G,H;C F,8a;A H,16a;M ·gcasmFwdFn35589(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,ae;N	F,a0;C	g,H;Q	ad;a0:C	32(K),H;C	·_consts+1624(SB),G;A(H)(G),G;N	G,a1;C	g,H;Q	ad;a1:
A	l1+12(FP),I
P$128,I;Af	a9;J$22,G,L;D	L,L;d(H)(L),L;P$0,L;C$4095,O;C$65535,Y;t	NE,O,Y,O;P	O,I;Ag	a2;D	G,L;A(H)(L),L;y$5,I,$27,O;z$134217726,O,O;J	L,O,L;D	L,L;w(H)(L),L;z$63,I,I;J	L,I,I;Q	a9;a2:C$1114111,O;P	O,I;Ag	a8;J$16,G,O;D	O,O;A(H)(O),O;P	O,I;Aq	a3;J$12,G,I;D	I,I;A(H)(I),I;W$2,I,I;Q	a9;a3:D	G,O;A(H)(O),O;Z	L,a4;C$128,F;Q	a5;a4:C$2040,F;a5:y$13,I,$19,L;z$524286,L,L;J	O,L,L;J	L,F,L;D	L,L;w(H)(L),L;y$8,I,$24,Y;z$62,Y,Y;J	O,Y,Y;J	L<<1,Y,L;D	L,L;AF(H)(L),L;AZ$31,L,a6;z$65535,L,L;y$3,I,$29,Y;z$62,Y,Y;J	O,Y,O;J	L<<1,O,L;D	L,L;w(H)(L),L;Q	a7;a6:y$4,I,$5,Y;z$32767,L,f;J	f<<1,O,O;y$2,Y,$30,Y;z$6,Y,Y;y$3,I,$29,f;z$48,f,j;J	O,j,O;J	O,Y,O;D	O,Y;w(H)(Y),Y;z$14,f,f;J	O,f,O;J$2,O,O;D	O,O;w(H)(O),O;J$2,f,f;A	f,f;z$31,f,f;AY	f,Y,Y;z$196608,Y,Y;AE	O,Y,L;a7:z$15,I,I;J	L,I,I;Q	a9;a8:J$12,G,I;D	I,I;A(H)(I),I;W$1,I,I;a9:J$4,G,L;D	L,L;J$23,G,G;D	G,G;d(H)(G),G;A(H)(L),L;N	G,aa;J	I<<1,L,G;D	G,G;w(H)(G),H;Q	ad;aa:P$1,G;n	ab;J	I<<2,L,G;D	G,G;A(H)(G),H;Q	ad;ab:P$2,G;n	ac;J	L,I,G;D	G,G;d(H)(G),H;Q	ad;ac:C$-1,H;ad:A	68a,G;A	G,80(K);C	H,F
A F,r0+24(FP)
R(T)
ae:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn35636(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;A	80(F),G;A	G,68a;W$16,G,I;A	I,80(F);W$4,G,I;D	I,I;A	g,(K)(I);W$4,G,H;C F,8a;A H,16a;M ·gcasmFwdFn35589(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,ae;N	F,a0;C	g,H;Q	ad;a0:C	32(K),H;C	·_consts+1632(SB),G;A(H)(G),G;N	G,a1;C	g,H;Q	ad;a1:
A	l1+12(FP),I
P$128,I;Af	a9;J$22,G,L;D	L,L;d(H)(L),L;P$0,L;C$4095,O;C$65535,Y;t	NE,O,Y,O;P	O,I;Ag	a2;D	G,L;A(H)(L),L;y$5,I,$27,O;z$134217726,O,O;J	L,O,L;D	L,L;w(H)(L),L;z$63,I,I;J	L,I,I;Q	a9;a2:C$1114111,O;P	O,I;Ag	a8;J$16,G,O;D	O,O;A(H)(O),O;P	O,I;Aq	a3;J$12,G,I;D	I,I;A(H)(I),I;W$2,I,I;Q	a9;a3:D	G,O;A(H)(O),O;Z	L,a4;C$128,F;Q	a5;a4:C$2040,F;a5:y$13,I,$19,L;z$524286,L,L;J	O,L,L;J	L,F,L;D	L,L;w(H)(L),L;y$8,I,$24,Y;z$62,Y,Y;J	O,Y,Y;J	L<<1,Y,L;D	L,L;AF(H)(L),L;AZ$31,L,a6;z$65535,L,L;y$3,I,$29,Y;z$62,Y,Y;J	O,Y,O;J	L<<1,O,L;D	L,L;w(H)(L),L;Q	a7;a6:y$4,I,$5,Y;z$32767,L,f;J	f<<1,O,O;y$2,Y,$30,Y;z$6,Y,Y;y$3,I,$29,f;z$48,f,j;J	O,j,O;J	O,Y,O;D	O,Y;w(H)(Y),Y;z$14,f,f;J	O,f,O;J$2,O,O;D	O,O;w(H)(O),O;J$2,f,f;A	f,f;z$31,f,f;AY	f,Y,Y;z$196608,Y,Y;AE	O,Y,L;a7:z$15,I,I;J	L,I,I;Q	a9;a8:J$12,G,I;D	I,I;A(H)(I),I;W$1,I,I;a9:J$4,G,L;D	L,L;J$23,G,G;D	G,G;d(H)(G),G;A(H)(L),L;N	G,aa;J	I<<1,L,G;D	G,G;w(H)(G),H;Q	ad;aa:P$1,G;n	ab;J	I<<2,L,G;D	G,G;A(H)(G),H;Q	ad;ab:P$2,G;n	ac;J	L,I,G;D	G,G;d(H)(G),H;Q	ad;ac:C$-1,H;ad:A	68a,G;A	G,80(K);C	H,F
A F,r0+24(FP)
R(T)
ae:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn35637(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),K;A	80(F),G;A	G,68a;W$16,G,I;A	I,80(F);W$4,G,I;D	I,I;A	g,(K)(I);W$4,G,H;C F,8a;A H,16a;M ·gcasmFwdFn35589(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,ae;N	F,a0;C	g,H;Q	ad;a0:C	32(K),H;C	·_consts+1640(SB),G;A(H)(G),G;N	G,a1;C	g,H;Q	ad;a1:
A	l1+12(FP),I
P$128,I;Af	a9;J$22,G,L;D	L,L;d(H)(L),L;P$0,L;C$4095,O;C$65535,Y;t	NE,O,Y,O;P	O,I;Ag	a2;D	G,L;A(H)(L),L;y$5,I,$27,O;z$134217726,O,O;J	L,O,L;D	L,L;w(H)(L),L;z$63,I,I;J	L,I,I;Q	a9;a2:C$1114111,O;P	O,I;Ag	a8;J$16,G,O;D	O,O;A(H)(O),O;P	O,I;Aq	a3;J$12,G,I;D	I,I;A(H)(I),I;W$2,I,I;Q	a9;a3:D	G,O;A(H)(O),O;Z	L,a4;C$128,F;Q	a5;a4:C$2040,F;a5:y$13,I,$19,L;z$524286,L,L;J	O,L,L;J	L,F,L;D	L,L;w(H)(L),L;y$8,I,$24,Y;z$62,Y,Y;J	O,Y,Y;J	L<<1,Y,L;D	L,L;AF(H)(L),L;AZ$31,L,a6;z$65535,L,L;y$3,I,$29,Y;z$62,Y,Y;J	O,Y,O;J	L<<1,O,L;D	L,L;w(H)(L),L;Q	a7;a6:y$4,I,$5,Y;z$32767,L,f;J	f<<1,O,O;y$2,Y,$30,Y;z$6,Y,Y;y$3,I,$29,f;z$48,f,j;J	O,j,O;J	O,Y,O;D	O,Y;w(H)(Y),Y;z$14,f,f;J	O,f,O;J$2,O,O;D	O,O;w(H)(O),O;J$2,f,f;A	f,f;z$31,f,f;AY	f,Y,Y;z$196608,Y,Y;AE	O,Y,L;a7:z$15,I,I;J	L,I,I;Q	a9;a8:J$12,G,I;D	I,I;A(H)(I),I;W$1,I,I;a9:J$4,G,L;D	L,L;J$23,G,G;D	G,G;d(H)(G),G;A(H)(L),L;N	G,aa;J	I<<1,L,G;D	G,G;w(H)(G),H;Q	ad;aa:P$1,G;n	ab;J	I<<2,L,G;D	G,G;A(H)(G),H;Q	ad;ab:P$2,G;n	ac;J	L,I,G;D	G,G;d(H)(G),H;Q	ad;ac:C$-1,H;ad:A	68a,G;A	G,80(K);C	H,F
A F,r0+24(FP)
R(T)
ae:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn35756(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;C	G,64a;C$26274772,I;A	I,(K)(G);J$108,H,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn35233(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K;C	64a,G;C$26274720,I;A	I,(K)(G)
A	l0+8(FP),G
J$100,G,I;D	I,I;A(K)(I),H;Z	H,a0;J$68,G,K;P	K,H;r	a0;C F,8a;A H,16a;M ·gcasmFwdFn34280(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1
A	l0+8(FP),G
a0:J$4,G,H;C F,8a;A H,16a;M ·Fn35521(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:
A	l0+8(FP),F
A F,r0+16(FP)
R(T)

TEXT ·Fn35783(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	H,a1;P$0,K;Aa	a0
A	H,l0+8(FP)
A	K,l1+12(FP)
W$32,K,K;C	32(F),G;C	G,32a;C	K,F;C$32,H;Z H,gcasmdivs68;AQ$1,H;r gcasmdivs68;As H,F,F;B gcasmdivd68;gcasmdivs68:X(F,H),8a;M Hp140(SB);A 16a,F;gcasmdivd68:
A	l0+8(FP),K
C	32a,G
A	l1+12(FP),I
C	K,H;C	g,L;Q	a3;a0:C	g,F;Q	a2;a1:C	g,F;a2:
A F,r0+16(FP)
R(T)
a3:D	K,O;d(G)(O),O;C$37,Y;AM	L,O,Y,L;J	K,F,K;J$1,K,K;J	H,I,O;P	O,K;Af	a3;C	L,F;Q	a2

TEXT ·Fn35820(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$8,H,G;D	G,G;d(I)(G),G;AL$5,G,a3;J$60,H,G;D	G,G;A(I)(G),H;Z	H,a2;D	H,L;A(I)(L),L;J$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty6(SB),L;q	L,I;n	a4
C	F,m+0(FP)
C	G,32a;C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),I;C	K,F;C	32a,G;Q	a2;a1:
R(T)
a2:A	g,(I)(G);a3:A	80(F),H;J$32,H,H;A	H,80(F)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn361(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),G;Z	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K
A	l0+8(FP),H
a0:J$16,H,G;D	G,G;A(K)(G),G;Z	G,a1;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K
A	l0+8(FP),H
a1:J$32,H,G;D	G,G;A(K)(G),G;Z	G,a2;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K
A	l0+8(FP),H
a2:J$36,H,G;D	G,G;A(K)(G),K;Z	K,a3;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4
A	l0+8(FP),H
a3:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;N	K,a4
R(T)
a4:
R(T)

TEXT ·Fn36129(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$72,H,G;D	G,G;A(K)(G),G;AL$7,G,a0;C	g,F;Q	a2;a0:J$84,H,I;D	I,I;A(K)(I),I;Z	I,a1;J$8,I,I;D	I,I;A(K)(I),I;P$0,I;Aa	a1;AZ$8,G,a1;J$76,H,H;D	H,H;A(K)(H),H;J$8,H,H;D	H,H;A(K)(H),H;AL$7,H,a1;C	g,F;Q	a2;a1:C$1,F;a2:
A F,r0+16(FP)
R(T)

TEXT ·Fn36141(SB),$192-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C$56,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,124a
C	m+0(FP),K
C	32(K),G;C	G,168a;Z	F,a0;W$4,F,I;D	I,I;d(G)(I),I;AU$3,I;r	a0;C	F,H;C$56,G;C	K,F;C	g,K;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	124a,F
C	m+0(FP),K
C	168a,G;a0:Z	F,al;J$24,F,I;J$16,F,L;D	L,L;C	L,160a;A	I,(G)(L);J$12,F,O;D	O,O;A	I,(G)(O)
A	l1+12(FP),Y
A	l0+8(FP),f
W	f,Y,Y;P$0,Y;Aa	a6;A	I,72a;C	O,152a;A	Y,120a;A(G)(L),H;A	H,128a;W	F,H,j;A	j,140a;J	Y,j,U;W$24,U,S;J$48,F,V;D	V,V;A(G)(V),c;P$24,S;AB	LT,S;P$0,c;AB	LE,l;AU	l,S;n	a4;W$8,U,S;P	S,c;Aq	a1;C	K,F;C	f,K;C	Y,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	128a,I;A	120a,L;J	L,I,I;D	I,I;C	168a,G;k	g,(G)(I);C	L,I;C	152a,L;Q	a5;a1:C	V,144a;A	S,132a;W$7,U,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;N	F,a2;A	124a,F;A	72a,I;C	160a,L;C	152a,O;C$-5,H;Q	a7;a2:A	F,116a;C	G,176a;A	140a,I;W$24,I,L;P$0,L;Aa	a3;C	F,H;C	L,G;C	K,F;A	72a,K;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	140a,I;A	116a,L;J	L,I,O;W$24,O,O;D	O,O;C	176a,Y;k	g,(Y)(O);C	L,F
C	m+0(FP),K
a3:J	F,I,I;A	I,136a;W$24,I,H;C	K,F
A	l0+8(FP),K
A	120a,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	120a,I;A	136a,L;J	L,I,L;W$24,L,L;D	L,L;C	176a,G;k	g,(G)(L);C	144a,L;A	132a,O;A	O,(G)(L);C	152a,L;A	116a,O;A	O,(G)(L);Q	a5;a4:C	K,F;C	f,K;C	Y,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	128a,I;A	120a,L;J	L,I,I;D	I,I;C	168a,G;k	g,(G)(I);C	L,I;C	152a,L;a5:A(G)(L),K;A	140a,O;J	K,O,K;J	K,I,K;W$24,K,K;C	160a,I;A	K,(G)(I);A	124a,F
C	m+0(FP),K
A	72a,I;C	L,O;C	160a,L;a6:C	g,H;a7:Z	H,ak;A	80(K),Y;A	96(K),f;W	f,Y,f;P$65536,f;Aq	aj;W$32,Y,Y;A	Y,80(K);D	F,Y;A(G)(Y),Y;P$3,Y;Aa	af;P$5,Y;Aa	ab;P$6,Y;r	a9;P$8,Y;AW	an;A(G)(O),H;Z	H,a8;A	H,104a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn36136(SB)
C	m+0(FP),F
A	104a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;A	124a,F
C	m+0(FP),K
C	160a,L;a8:A(G)(L),I;N	I,ap;Q	an;a9:A(G)(O),H;Z	H,aa;A	H,80a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn36136(SB)
C	m+0(FP),F
A	80a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;A	124a,F
C	m+0(FP),K
aa:J$32,F,I;D	I,I;A(G)(I),H;Z	H,an;A	H,76a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn36136(SB)
C	m+0(FP),K
A	76a,I;Q	ai;ab:P$4,Y;n	ac;A(G)(O),H;Z	H,an;A	H,84a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn36136(SB)
C	m+0(FP),K
A	84a,I;Q	ai;ac:A(G)(O),H;Z	H,ad;A	H,96a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn36136(SB)
C	m+0(FP),F
A	96a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;A	124a,F
C	m+0(FP),K
C	160a,L;ad:A(G)(L),I;P$3,I;n	an;J$20,F,I;D	I,I;A(G)(I),H;Z	H,ae;A	H,92a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn36136(SB)
C	m+0(FP),F
A	92a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;A	124a,F
C	m+0(FP),K
ae:J$24,F,I;D	I,I;A(G)(I),H;Z	H,an;A	H,88a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn36136(SB)
C	m+0(FP),K
A	88a,I;Q	ai;af:N	Y,ag;J$48,F,L;D	L,L;A(G)(L),L;Z	L,an;A(G)(O),G;Z	G,an;P	I,G;r	an;C	G,I;Q	ai;ag:P$1,Y;n	ah;J$48,F,I;D	I,I;A(G)(I),I;Z	I,an;D	I,L;A(G)(L),H;Z	H,ai;A	I,108a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),K
A	108a,I;Q	ai;ah:P$3,Y;n	an;J$40,F,I;D	I,I;A(G)(I),G;Z	G,an;C	G,I;ai:C	K,F;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);A	124a,F
C	m+0(FP),K
Q	an;aj:M Hp6(SB);Q	am;ak:
A F,r0+16(FP)
R(T)
al:C	g,F
A F,r0+16(FP)
R(T)
am:Q	am;an:A	80(K),G;J$32,G,G;A	G,80(K);C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);Q	al;ao:
C	m+0(FP),K
C	32(K),G;A	124a,F;A	112a,I;ap:J$16,I,L;D	L,L;A(G)(L),L;A	L,112a;J$12,I,O;D	O,O;A(G)(O),H;Z	H,aq;A	I,140a;A	H,100a;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn36136(SB)
C	m+0(FP),F
A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),K
A	140a,I;aq:C	K,F;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);A	112a,F;N	F,ao;A	124a,F
C	m+0(FP),K
Q	an

TEXT ·Fn3616(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),K;A	K,68a;W$16,K,K;A	K,80(F);C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn3096(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;A	68a,G;W$4,G,K
A	l0+8(FP),H
C F,8a;X(H,K),16a;M ·gcasmFwdFn3572(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a1;a0:
R(T)
a1:C	32(G),H;AQ$1,F;n	a2;A	68a,F;C$1,K;Q	a3;a2:A	68a,F;W$4,F,K;D	K,K;A(H)(K),K;W$127,K,I;P$160,K;AB	LO,K;AQ$95,I;AB	LO,I;z	I,K,K;P$0,K;C$3,K;C$2,I;t	NE,K,I,K;a3:
A	l1+12(FP),I
J$8,I,I;D	I,I;A	K,(H)(I);A	F,80(G)
R(T)

TEXT ·Fn36240(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$12,H,L;D	L,L;A(I)(L),I;A	I,84a;W	K,G,K;A	K,80a;J	I,K,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;Z	F,a1;A	F,76a;A	80a,H;Z	H,a0
A	l1+12(FP),K
C	H,G;C	F,H
C	m+0(FP),F
C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	76a,F;A	80a,H;a0:A	84a,G;P$0,G;Aa	a1;J	H,F,H
C	m+0(FP),F
C	g,K;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	76a,F;a1:
A F,r0+24(FP)
R(T)

TEXT ·Fn36246(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),H;D	K,K;d(H)(K),G;W$65,G,L;z$255,L,L;P$26,L;AA	a0;C$32,F;Q	a2;a0:W$97,G,G;z$255,G,G;P$25,G;Ah	a1;C	g,F;Q	a3;a1:C$-32,F;a2:D	I,G;C$4294967297,L;C	L,(H)(G);d(H)(K),K;J$8,I,G;D	G,G;J	K,F,K;A	K,(H)(G);C$1,F;a3:
A F,r0+24(FP)
R(T)

TEXT ·Fn36262(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;P$127,K;Ah	a4;P$12,G;Ah	a0;C	g,H;Q	a2;a0:A	G,G;z$31,G,G;C$1,L;AY	G,L,G;C$4256,L;AU	L,G;n	a1;C	g,H;Q	a2;a1:J$24,H,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),H;q	H,G;n	a5
C	F,m+0(FP)
C(u),G;C	K,H;M(G)
C	m+0(FP),K
A	40(K),K;N	K,a3;P$1,F;AB	GT,H;a2:C	H,F
A F,r0+24(FP)
R(T)
a3:C	g,F
A F,r0+24(FP)
R(T)
a4:C	·_consts+1648(SB),H;J	K<<1,H,H;D	H,H;w(I)(H),H;D	H,H;A	G,K;z$31,K,K;AS	K,H,H;z$1,H,F
A F,r0+24(FP)
R(T)
a5:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn36312(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;P	H,K;Ah	a0;C	32(F),G;W	H,K,I;z$1,I,I;W	I,K,K;J$1,K,I;D	I,I;d(G)(I),I;z$252,I,I;P$220,I;n	a0;J$1,H,H;P	H,K;Ah	a0;W$1,K,H;D	H,H;d(G)(H),H;z$252,H,H;P$216,H;C$-2,H;t	EQ,H,g,H;J	K,H,K;a0:C	K,F
A F,r0+16(FP)
R(T)

TEXT ·Fn36469(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;Z	H,a5;J$540,H,H;D	H,H;A(K)(H),H;Z	H,a4;J$28,H,G;D	G,G;A(K)(G),G;Z	G,a0;J$32,H,G;D	G,G;d(K)(G),G;N	G,a3;a0:J$20,H,H;D	H,H;A(K)(H),H;P$48,H;Ah	a1;C$8527166,H;Q	a2;a1:C	·_consts+1656(SB),G;J	H<<2,G,H;D	H,H;A(K)(H),H;a2:C	H,F
A F,r0+16(FP)
R(T)
a3:J$32,H,F
A F,r0+16(FP)
R(T)
a4:C	·_consts+1656(SB),H;A(K)(H),F
A F,r0+16(FP)
R(T)
a5:C	·_consts+1664(SB),H;A(K)(H),F
A F,r0+16(FP)
R(T)

TEXT ·Fn36470(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$540,H,G;D	G,G;A(K)(G),G;N	G,a0;C	g,H;Q	a3;a0:J$8,G,I;D	I,I;C(K)(I),I;J$112,H,H;D	H,H;C(K)(H),H;q	I,H;r	a1;C	g,H;Q	a3;a1:J$20,G,H;D	H,H;A(K)(H),H;P$42,H;Ah	a2;C$1,H;Q	a3;a2:D	H,H;C$4393686499326,K;AS	H,K,H;a3:z$1,H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn36658(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;N	H,a0;C	g,I;Q	a3;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;A H,16a;M ·gcasmFwdFn36719(SB)
C	m+0(FP),K
A	40(K),G;N	G,a4;C	32(K),H
A	l0+8(FP),K
J$296,K,G;D	G,G;A(H)(G),I;N	I,a1;C	g,I;Q	a3;a1:J$12,I,L;D	L,L;A(H)(L),O;A	O,(H)(G);N	O,a2;J$300,K,K;D	K,K;A	g,(H)(K);a2:A	g,(H)(L);a3:C	I,F
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn36702(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$808,G,L;D	L,L;A(I)(L),L;J$804,G,O;D	O,O;A(I)(O),Y;W	Y,L,L;P	L,K;Ag	a1;Z	K,a0
A	K,l1+12(FP)
C	I,80a;C	O,72a;J$792,G,L;D	L,L;A(I)(L),I;J	Y,I,I;C	K,G;C	I,K;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
A	l1+12(FP),K
C	80a,I;C	72a,O;a0:A(I)(O),H;J	H,K,H;A	H,(I)(O);C	g,F;Q	a2;a1:C$-1,F;a2:
A F,r0+24(FP)
R(T)

TEXT ·Fn36703(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$828,G,L;D	L,L;C	L,104a;A(I)(L),O;J	K,O,O;J$816,G,Y;D	Y,Y;A(I)(Y),f;P	O,f;AA	a0;C	f,j;Q	a5;a0:C	g,O;a1:Z	O,a2;C$-1,F;Q	a4;a2:Z	K,a3;C	I,112a;J$812,G,O;D	O,O;A(I)(O),O;A(I)(L),I;J	I,O,I;C	K,G;C	H,K;C	I,H;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB)
A	l1+12(FP),K
C	112a,I;C	104a,L;a3:A(I)(L),H;J	K,H,H;A	H,(I)(L);C	g,F;a4:
A F,r0+24(FP)
R(T)
a5:J	f,f,f;P$0,f;Aa	a6;P	O,f;Af	a5;a6:
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,l2+16(FP)
C	Y,96a;P	O,f;Af	a9;P$0,f;Aa	a9;A	O,84a;A	f,80a;J$812,G,G;D	G,G;C	G,88a;A(I)(G),H;C	f,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn38025(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;N	F,a7;C	96a,L;A(I)(L),f;C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
C	104a,L;A	84a,O;C	96a,Y;C	f,j;Q	a9;a7:C	96a,Y;A	80a,f;A	f,(I)(Y);C	88a,Y;A	F,(I)(Y);C	G,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
C	104a,L;C	g,O;Q	a1;a8:C	f,j;a9:J$8192,j,f;P$0,f;Aa	aa;P	O,f;Af	a8;aa:P	O,f;Af	ab;P$0,f;Aa	ab;A	f,76a;J$812,G,G;D	G,G;C	G,88a;A(I)(G),H;C	f,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn38025(SB);A 24a,F;N	F,ac
C	m+0(FP),F
A	l2+16(FP),G
ab:J$884,G,H;C$9742989,K;C F,8a;X(H,K),16a;M ·Fn36746(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
C	104a,L;C$-1,O;Q	a1;ac:
C	m+0(FP),Y
C	32(Y),I;C	96a,f;A	76a,j;A	j,(I)(f);C	88a,f;A	F,(I)(f);C	Y,F
A	l0+8(FP),H
A	l1+12(FP),K
A	l2+16(FP),G
C	104a,L;C	g,O;Q	a1

TEXT ·Fn36730(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$867,H,G;D	G,G;d(K)(G),G;P$1,G;r	a0;C	g,F;Q	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
J$872,H,G;D	G,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn16442(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;AL$31,F,a1;C$8858701,F;Q	a2;a1:C$2147483647,I;P	I,F;n	a5;C$8858740,F;a2:
A	l0+8(FP),H
C	g,G;C	F,I;C	K,F;C	I,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn36713(SB)
C	m+0(FP),I
A	40(I),I;Z	I,a4;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:C$-1,F;a5:
A F,r0+16(FP)
R(T)

TEXT ·Fn36739(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;D	H,K;C	K,64a;C$256,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),K
C	32(K),K;C	64a,G;A	F,(K)(G);N	F,a0;C$26626304,F;A	F,(K)(G);C	g,F;Q	a1;a0:D	F,F;k	g,(K)(F);C$256,F;a1:
A	l0+8(FP),H
J$4,H,G;D	G,G;A	g,(K)(G);J$8,H,H;D	H,H;A	F,(K)(H)
R(T)

TEXT ·Fn36746(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,68a
C	m+0(FP),K
C	32(K),G
A	l0+8(FP),H
Z	H,a3;J$8,H,I;D	I,I;A(G)(I),L;Z	L,a2;C	I,88a;J$4,H,O;D	O,O;C	O,80a;A(G)(O),Y;AR$2147483647,Y,f;P	f,F;AA	a0;J	F,Y,Y;J$1,Y,Y;P	Y,L;Af	a9;C$1,I;Q	a4;a0:D	H,L;A(G)(L),Y;C$26626304,f;P	f,Y;r	a1;C	L,72a;C	K,F;C	Y,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
C	F,K;C	88a,I;C	72a,L;C	80a,O;A	68a,F;a1:A	g,(G)(O);C$26626304,O;A	O,(G)(L);Q	a7;a2:C	g,I;Q	a4;a3:C	g,I;a4:Z	I,a6;Z	F,a5;C	G,96a;D	H,I;A(G)(I),I;J$4,H,L;D	L,L;A(G)(L),L;J	L,I,H;C	F,G;C	K,F
A	l1+12(FP),K
C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	68a,F
A	l0+8(FP),H
C	96a,G;a5:J$4,H,K;D	K,K;A(G)(K),I;J	F,I,F;A	F,(G)(K);D	H,H;A(G)(H),H;J	H,F,F;D	F,F;k	g,(G)(F);a6:
R(T)
a7:C	g,L;C	g,O;a8:A	L,(G)(I);C	O,I;Q	a4;a9:J	L,L,L;P	Y,L;Af	a9;D	H,I;C	I,72a;A(G)(I),H;C$2147483647,G;P	G,L;C$2147483647,G;t	HS,G,L,G;A	G,64a;C	K,F;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn38025(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;Z	F,aa;C	72a,Y;A	F,(I)(Y);A	68a,F
A	l0+8(FP),H
C	G,K;C	I,G;A	64a,L;C$1,O;C	88a,I;Q	a8;aa:C	72a,L;A(I)(L),H;C$26626304,O;P	O,H;r	ab;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I;C	F,G;C	72a,L;ab:C	80a,O;A	g,(I)(O);C$26626304,O;A	O,(I)(L);A	68a,F
A	l0+8(FP),H
C	G,K;C	I,G;C	88a,I;Q	a7

TEXT ·Fn36797(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,H;k(K)(H),H;AL$31,H,a2;z$224,H,K;P$192,K;r	a1;z$240,H,K;P$224,K;n	a0;C$3,F
A F,r0+16(FP)
R(T)
a0:z$248,H,H;P$240,H;C$4,H;C$1,K;t	EQ,H,K,F
A F,r0+16(FP)
R(T)
a1:C$2,F
A F,r0+16(FP)
R(T)
a2:C$1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn36807(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,H;d(K)(H),H;C	H,K;P$142,K;n	a0;C$1,H;Q	a1;a0:P$143,K;r	a3;k	H,H;AZ$31,H,a2;P$127,K;C$-1,H;C$1,G;t	EQ,H,G,G;P$32,K;t	LO,H,G,H;P$0,K;t	NE,H,g,H;a1:C	H,F
A F,r0+16(FP)
R(T)
a2:C$2,F
A F,r0+16(FP)
R(T)
a3:C$2,F
A F,r0+16(FP)
R(T)

TEXT ·Fn36813(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	H,I;k(G)(I),I;AZ$31,I,a0;C$1,H;Q	a2;a0:P$2,K;Aq	a3;J$95,I,K;z$255,K,K;P$93,K;Ah	a1;C$-1,H;Q	a2;a1:J$1,H,H;D	H,H;d(G)(H),H;J$95,H,H;z$255,H,H;P$94,H;C$2,H;C$-1,K;t	LO,H,K,H;a2:C	H,F
A F,r0+16(FP)
R(T)
a3:C$-1,F
A F,r0+16(FP)
R(T)

TEXT ·Fn36965(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
A l2+24(FP),G
C	32(F),L;D	H,O;d(L)(O),O;N	O,a0;C$9582552,f;C	g,I;Q	a4;a0:J$1,H,Y;C	O,I;C$9582552,f;C$9,j;Q	a2;a1:J$1,Y,Y;W$1,j,j;a2:D	f,U;d(L)(U),U;P	U,O;n	a3;Z	U,a3;Z	j,a3;D	Y,O;d(L)(O),O;J$1,f,f;N	O,a1;C	g,O;a3:C	O,Y;C	I,O;C	Y,I;a4:
C	F,m+0(FP)
D	f,Y;d(L)(Y),Y;P	Y,I;r	a6;Z	O,a5;J$1,H,Y;C$9582512,I;C$8,f;Q	ab;a5:C$9582512,I;C	g,O;Q	a8;a6:C$2,I;C F,8a;A H,16a;C K,24a;X(G,I),32a;M ·gcasmFwdFn36963(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;N	L,a7
A F,r0+32(FP)
R(T)
a7:C	g,F
A F,r0+32(FP)
R(T)
a8:D	I,Y;d(L)(Y),Y;P	Y,O;n	a9;C$1,I;C F,8a;A H,16a;C K,24a;X(G,I),32a;M ·gcasmFwdFn36963(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;N	L,a7
A F,r0+32(FP)
R(T)
a9:C	·_consts+728(SB),H;C$28,K;A	K,(L)(H);C$-1,F
A F,r0+32(FP)
R(T)
aa:J$1,Y,Y;W$1,f,f;C	j,I;ab:D	I,j;d(L)(j),j;P	j,O;n	ae;Z	j,ad;Z	f,ac;D	Y,O;d(L)(O),O;J$1,I,j;N	O,aa;C	g,O;Q	af;ac:C	I,j;Q	af;ad:C	I,j;Q	af;ae:C	I,j;af:C	j,I;Q	a8

TEXT ·Fn36974(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
J$120,K,G;A	G,84a;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn36970(SB)
A	l1+12(FP),I
J$40,I,K;A	K,80a;J$80,I,G;A	G,76a
A	l0+8(FP),I
J$40,I,H
C	m+0(FP),F
C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn36970(SB)
A	l0+8(FP),I
J$80,I,H
C	m+0(FP),F
A	76a,K;A	84a,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn36970(SB)
A	l0+8(FP),I
J$120,I,H
C	m+0(FP),F
A	l1+12(FP),K
A	80a,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn36970(SB)
R(T)

TEXT ·Fn370(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$176,H,I;D	I,I;C(G)(I),I;J$176,K,L;D	L,L;C(G)(L),L;q	I,L;n	a1;J$48,H,H;D	H,H;C(G)(H),H;J$48,K,K;D	K,K;C(G)(K),K;q	H,K;n	a0;C	g,H;Q	a2;a0:C$-1,H;C$1,K;t	GT,H,K,F
A F,r0+16(FP)
R(T)
a1:C$-1,H;C$1,K;t	GT,H,K,H;a2:C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn37082(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a0;C	32(F),K;Q	a2;a0:C$1,F
A F,r0+16(FP)
R(T)
a1:J$1,H,H;a2:D	H,G;d(K)(G),G;P$10,G;AW	a3;Z	G,a0;P$9,G;AH	a1;Q	a4;a3:P$13,G;r	a1;P$32,G;r	a1;a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn37101(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;A	80(F),L;W$16,L,O;A	O,80(F);C	·_consts+1672(SB),O;A(I)(O),Y;N	Y,a0;C	·_consts+704(SB),Y;A(I)(Y),Y;A	Y,(I)(O);a0:
C	F,m+0(FP)
A	L,68a;W$4,L,L;D	L,L;A	G,(I)(L);C	·_consts+1672(SB),L;A(I)(L),H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn38011(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a1
R(T)
a1:A	68a,F;A	F,80(I)
R(T)

TEXT ·Fn37108(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A	80(F),I;A	96(F),L;W	L,I,L;P$65536,L;AH	a0;M Hp6(SB);Q	a6;a0:C	32(F),L;W$32,I,I;A	I,80(F);J$164,H,I;D	I,I;A(L)(I),I;N	I,a1;C	·_consts+1680(SB),I;A(L)(I),I;Z	I,a2;a1:s	56(F),(L,O);A	I,I;q	O,I;AA	a5;J	I<<4,L,I;s(I),(I,u);C	Ty0(SB),L;q	L,I;n	a4
C	F,m+0(FP)
C(u),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a3;C	I,F;a2:A	80(F),H;J$32,H,H;A	H,80(F)
R(T)
a3:
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;Q	a6

TEXT ·Fn37265(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;P$1,K;r	a0;C$12,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3
A	l0+8(FP),F
Z	F,a4;C	32(G),H;J$8,F,F;D	F,F;C$12,K;A	K,(H)(F)
R(T)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);AG 24a,F0
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),H
A	l0+8(FP),K
J$8,K,G;D	G,G;A(H)(G),H;N	H,a4;Am	F0,F0;r	a1;C$9221120237041090560,H;AG	H,F1;Q	a2;a1:AG	F0,H;z$9223372036854775807,H,H;AG	H,F1;a2:AG	F1,F0;C F,8a;AG F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),K;N	K,a3;C	F,K;C	H,F
A	l0+8(FP),H
C F,8a;X(H,K),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a4;a3:
R(T)
a4:
R(T)

TEXT ·Fn37266(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;P$1,K;r	a0;C$12,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3
A	l0+8(FP),F
Z	F,a4;C	32(G),H;J$8,F,F;D	F,F;C$12,K;A	K,(H)(F)
R(T)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);AG 24a,F0
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),H
A	l0+8(FP),K
J$8,K,G;D	G,G;A(H)(G),H;N	H,a4;Am	F0,F0;r	a1;C$9221120237041090560,H;AG	H,F1;Q	a2;a1:FSQRTD	F0,F1;a2:AG	F1,F0;C F,8a;AG F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),K;N	K,a3;C	F,K;C	H,F
A	l0+8(FP),H
C F,8a;X(H,K),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Z	G,a4;a3:
R(T)
a4:
R(T)

TEXT ·Fn37409(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	H,a0;C	32(F),G;C	g,F;Q	a2;a0:C	g,F;a1:z$65535,F,F
A F,r0+16(FP)
R(T)
a2:J$4,H,I;D	I,I;A(G)(I),I;z	I,K,I;AU$768,I;r	a3;J$10,H,I;D	I,I;w(G)(I),I;J	F,I,I;J$4,I,F;a3:D	H,H;A(G)(H),H;N	H,a2;Q	a1

TEXT ·Fn37475(SB),$96-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C l2+16(FP),G
C	32(F),L;J$28,H,O;D	O,O;C	O,80a;A(L)(O),I;C$4294967295,L;q	L,G;C$4294967295,L;t	HS,L,G,G;C	K,H;C$1,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn37944(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a6;N	F,a3;C	32(L),K;C	80a,G;A(K)(G),H;J$68,H,G;D	G,G;A(K)(G),G;AL$31,G,a0;D	H,H;A(K)(H),H;Q	a2;a0:A	F,72a;A	H,76a;D	H,K;C	K,80a;C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn37920(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;C	80a,I;A(G)(I),I;N	F,a1;A	72a,F;C	I,H;C	G,K;Q	a2;a1:A	I,68a;C	K,F;A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn37921(SB)
C	m+0(FP),K
C	32(K),G;A	72a,F;A	68a,H;C	G,K;a2:y$5,H,$27,H;AZ$0,H,a4;a3:D	F,F
C F,r0+24(FP)
R(T)
a4:C	·_consts+728(SB),H;A(K)(H),H
A	l0+8(FP),F
Z	F,a5;J$4,F,G;D	G,G;A	H,(K)(G);D	F,H;C$5,G;A	G,(K)(H);a5:C$-1,F
C F,r0+24(FP)
R(T)
a6:C	g,F
C F,r0+24(FP)
R(T)

TEXT ·Fn37503(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),I;W$4,I,I;D	I,I;A	K,(G)(I);D	H,H;C$1,L;AY	H,L,H;Q	a1;a0:AY	K,L,Y;AE	Y,H,H;C	O,K;a1:J$4,K,O;A	O,(G)(I);D	K,K;A(G)(K),K;AL$63,K,a0;C	H,F
C F,r0+16(FP)
R(T)

TEXT ·Fn37532(SB),$112-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C l2+16(FP),G
C	32(F),L;J$164,H,O;D	O,O;C	O,96a;A(L)(O),Y;J$68,Y,f;D	f,f;A(L)(f),f;AL$31,f,a0;D	Y,Y;A(L)(Y),f;z$-49,f,f;A	f,(L)(Y);Q	a2;a0:
A	K,l1+12(FP)
A	Y,84a;D	Y,K;C	K,88a;C	Y,H;C F,8a;A H,16a;M ·gcasmFwdFn37920(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;C	88a,I;A(G)(I),L;z$-49,L,L;A	L,(G)(I);N	F,a1;C	K,F
A	l1+12(FP),K
C	96a,O;C	G,L
C	l2+16(FP),G
Q	a2;a1:C	K,F;A	84a,H;C F,8a;A H,16a;M ·gcasmFwdFn37921(SB)
C	m+0(FP),F
C	32(F),L
A	l1+12(FP),K
C	l2+16(FP),G
C	96a,O;a2:A(L)(O),I;C	K,H;C$1,K;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn37951(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a9;D	F,K;C	32(L),G
C	l2+16(FP),I
q	K,I;n	a6;C	96a,K;A(G)(K),H;J$68,H,K;D	K,K;A(G)(K),K;AL$31,K,a3;D	H,H;A(G)(H),H;Q	a5;a3:A	H,80a;D	H,K;C	K,96a;C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn37920(SB);A 24a,F
C	m+0(FP),K
C	32(K),G;C	96a,I;A(G)(I),I;N	F,a4;C	I,H
C	l2+16(FP),I
Q	a5;a4:A	I,76a;C	K,F;A	80a,H;C F,8a;A H,16a;M ·gcasmFwdFn37921(SB)
C	m+0(FP),K
C	32(K),G
C	l2+16(FP),I
A	76a,H;a5:y$5,H,$27,H;AL$0,H,a8;a6:C	·_consts+728(SB),H;A(G)(H),H
A	l0+8(FP),F
Z	F,a7;J$4,F,K;D	K,K;A	H,(G)(K);D	F,H;C$6,K;A	K,(G)(H);a7:C$-1,I;a8:C	I,F
C F,r0+24(FP)
R(T)
a9:C	g,F
C F,r0+24(FP)
R(T)

TEXT ·Fn37542(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;C	32(F),L;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
W$32,G,G;A	G,80(F);Z	K,a1;J$4,K,G;D	G,G;A(L)(G),G;N	G,a2;a1:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),G
Q	a3;a2:J$8,K,I;D	I,I;s	56(F),(O,Y);A(L)(I),I;q	Y,G;AA	a6;J	G<<4,O,G;s(G),(G,u);C	Ty3(SB),L;q	L,G;n	a5;C(u),G;C	H,K;C	I,H;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a4;a3:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a4:
R(T)
a5:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn3764(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;P$17,I;Af	a0
C	F,m+0(FP)
A	K,l1+12(FP)
A	G,l2+16(FP)
J$4,H,G;D	G,G;A(L)(G),H;J$1,I,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn3779(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),I
A	l1+12(FP),L
D	L,L;A	F,(I)(L);Z	F,a2;C	F,K;C	I,L;C	G,F
A	l2+16(FP),G
A	l3+20(FP),I
a0:Z	I,a1;A	K,76a;C	L,80a;C	K,H;C	G,K;C	I,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	76a,K
A	l3+20(FP),I
C	80a,L;a1:J	I,K,H;D	H,H;k	g,(L)(H);C	g,F
A F,r0+24(FP)
R(T)
a2:C$2,F
A F,r0+24(FP)
R(T)
a3:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn37644(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,I;C(G)(I),G;C$4611686018427387903,L;q	L,G;Ah	a0;C$11,F;Q	a3;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	I,64a;C F,8a;X(H,K),16a;M ·gcasmFwdFn37643(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a3;C	32(G),H
A	l0+8(FP),K
D	K,K;A(H)(K),G;C	64a,I;C(H)(I),I;AZ$63,I,a1;C	g,F;Q	a7;a1:C	g,F;Q	a4;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:
A F,r0+16(FP)
R(T)
a4:D	G,I;C	g,L;a5:J$1,L,L;AS$7,I,I;Ay	I,a5;J	G,F,G;J	L,G,G;A	G,(H)(K);C	g,F;Q	a3;a6:C	L,F;a7:J$1,F,L;AS$7,I,I;Ay	I,a6;C	L,F;Q	a4

TEXT ·Fn37672(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$12,H,G;D	G,G;A(K)(G),G;P$4,G;Ah	a0;C$-1,H;Q	a4;a0:J$16,H,I;D	I,I;A(K)(I),I;P$4,I;Ah	a1;C$-1,H;Q	a4;a1:J	I,G,G;P$4,G;Ah	a2;C$-1,H;Q	a4;a2:J$20,H,G;D	G,G;A(K)(G),G;P$4,G;Ah	a3;C$-1,H;Q	a4;a3:D	H,H;A(K)(H),H;D	H,H;C$33136,K;J	K,H,H;a4:C	H,F
C F,r0+16(FP)
R(T)

TEXT ·Fn3770(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a4
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;D	H,G;C	G,64a;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn3760(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;C	64a,I;A	F,(G)(I)
A	l0+8(FP),I
J$4,I,I;D	I,I;C	I,64a;A(G)(I),H;C	K,F;C$1,K;C F,8a;X(H,K),16a;M ·Fn3778(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),K;C	64a,I;A	F,(K)(I)
A	l0+8(FP),H
J$8,H,I;D	I,I;A(K)(I),L;N	L,a0;C	g,F;Q	a1;a0:C	I,64a;C	G,F;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G
A	l0+8(FP),H
C	64a,I;C	G,K
C	m+0(FP),G
a1:A	F,(K)(I);C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn37719(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;J$4,H,O;D	O,O;A(L)(O),O;A	80(F),Y;A	Y,76a;W$16,Y,f;A	f,80(F);W$4,Y,f;D	f,f;C	f,80a;A	g,(L)(f);J$4,O,O;D	O,O;A(L)(O),H;W$4,Y,G;C$20,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn18464(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;Z	O,a0;C	g,F
A F,r0+16(FP)
R(T)
a0:C	32(L),H;C	80a,K;A(H)(K),H;A	76a,K;A	K,80(L);P$1,F;AB	EQ,K;P$20,H;AB	EQ,H;z	H,K,F
A F,r0+16(FP)
R(T)

TEXT ·Fn37720(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a5
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),K;D	H,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn37715(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K
A	l0+8(FP),H
J$4,H,G;D	G,G;A(K)(G),G;Z	G,a4;A	G,52a;J$4,G,I;D	I,I;A(K)(I),I;Z	I,a0;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn18459(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K
A	l0+8(FP),H
A	52a,G;a0:D	G,I;A(K)(I),K;Z	K,a3;C	K,H;C F,8a;A H,16a;M ·Fn18470(SB)
C	m+0(FP),F
A	40(F),K;Z	K,a2;a1:
R(T)
a2:A	52a,G;a3:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),H
a4:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);a5:
R(T)

TEXT ·Fn37737(SB),$112-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;A	80(F),L;A	L,92a;W$16,L,O;A	O,80(F);W$8,L,O;D	O,O;C	O,96a;C	g,(I)(O);W$8,L,G;C	g,H;C$1000000000,K;C F,8a;A H,16a;C K,24a;A G,32a;M ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),I
C	32(I),L;C	96a,O;C(L)(O),O;AS$1,O,O;C$-8543223759426509416,Y;Aj	Y,O,O;AS$28,O,F
A	l0+8(FP),H
Z	H,a0;D	H,H;C	F,(L)(H);a0:A	92a,H;A	H,80(I)
C F,r0+16(FP)
R(T)

TEXT ·Fn3778(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	H,a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	K,l1+12(FP)
C	32(F),K;D	H,G;C	G,80a;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn3775(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;C	80a,I;A	F,(G)(I)
A	l0+8(FP),H
J$4,H,I;D	I,I;A(G)(I),L;N	L,a0;C	g,F;Q	a1;a0:C	I,80a;A	L,68a;D	L,I;C	I,72a;A(G)(I),H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn3760(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;C	72a,I;A	F,(G)(I);C	K,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G
A	l0+8(FP),H
C	80a,I;a1:A	F,(G)(I)
A	l1+12(FP),F
Z	F,a4;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	F,H;a4:C	H,F
A F,r0+16(FP)
R(T)
a5:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn37789(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+1688(SB),I;A(G)(I),L;N	L,a0;C$28255024,L;A	L,(G)(I);a0:P$76,H;Ah	a1;C	g,H;a1:C	·_consts+1696(SB),I;J	H<<1,I,I;D	I,I;w(G)(I),I;J$20,L,L;D	L,L;A(G)(L),K;C$26781896,G;J	G,I,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn37851(SB);A 24a,F
A F,r0+16(FP)
R(T)

TEXT ·Fn37799(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;A	80(F),F;W$24,F,I;D	I,I;C	g,(G)(I);D	H,I;C	g,(G)(I);W$16,F,L;D	L,L;C	g,(G)(L);J$8,H,L;D	L,L;C	g,(G)(L);W$8,F,F;D	F,F;C	g,(G)(F);J$16,H,F;D	F,F;C	g,(G)(F);Z	K,a0;D	K,F;A(G)(F),F;A	F,(G)(I);a0:
R(T)

TEXT ·Fn3789(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
k(F),AC;N	H,a0;C	g,F;Q	a3;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
J$1,I,G;C	K,H;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn3779(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;A	40(G),L;N	L,a4;N	F,a1;C	g,F;Q	a3;a1:
A	l3+20(FP),H
Z	H,a2;A	F,76a;C	I,80a
A	l2+16(FP),K
C	F,I;C	G,F;C	H,L;C	I,H;C	L,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	76a,F
A	l3+20(FP),H
C	80a,I;a2:J	H,F,K;D	K,K;k	g,(I)(K)
A	l0+8(FP),K
J$4,K,G;D	G,G;A	H,(I)(G);D	K,H;A	F,(I)(H);a3:
A F,r0+24(FP)
R(T)
a4:C	g,F
A F,r0+24(FP)
R(T)

TEXT ·Fn37956(SB),$112-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;J$68,H,L;D	L,L;A(I)(L),L;AZ$31,L,a4;C	·_consts+1704(SB),O;A(I)(O),O;C$28255056,Y;P	Y,O;r	a0;A	L,72a;C F,8a;M ·gcasmFwdFn37797(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
A	72a,L;a0:C	·_consts+1712(SB),O;A(I)(O),O;z$-1073741825,L,L;P	L,O;r	a3;J$68,H,L;D	L,Y;A(I)(Y),f;P$0,f;t	NE,f,O,j;A	j,(I)(Y);Z	f,a2;AE$1073741824,O,O;P$0,j;t	NE,j,O,f;A	f,(I)(Y);Z	j,a1;A	L,88a;C	Y,96a;A	O,76a;Q	a9;a1:C$1,K;Q	a7;a2:C$1,K;Q	a7;a3:C	g,K;Q	a7;a4:C F,8a;A H,16a;M ·gcasmFwdFn37946(SB)
C	m+0(FP),K
A	40(K),G;N	G,a6;C	32(K),F
A	l0+8(FP),H
D	H,H;A(F)(H),K;z$-33,K,K;A	K,(F)(H);a5:
R(T)
a6:
R(T)
a7:A	K,80a;C F,8a;A H,16a;M ·gcasmFwdFn37946(SB)
C	m+0(FP),K
A	40(K),G;N	G,a6;C	32(K),F
A	l0+8(FP),H
D	H,K;A(F)(K),G;z$-33,G,G;A	G,(F)(K);A	80a,K;Z	K,a5;J$68,H,H;D	H,H;A	g,(F)(H)
R(T)
a8:C	f,j;a9:AZ$30,j,aa;AE$1073741824,j,f;A(I)(Y),U;P	U,j;t	EQ,f,U,j;A	j,(I)(Y);n	af;Q	ab;aa:C	j,f;ab:A	80(F),j;W$16,j,U;A	U,80(F);C$-100,K;Q	ad;ac:J$4,K,K;ad:A(I)(Y),U;P	U,f;n	ae;W$4,j,U;D	U,U;A	g,(I)(U);A(I)(Y),S;P	S,f;n	ae;A	g,(I)(U);A(I)(Y),S;P	S,f;n	ae;A	g,(I)(U);A(I)(Y),S;P	S,f;n	ae;A	g,(I)(U);AQ$4,K;n	ac;A(I)(Y),U;P	U,f;n	ae;A	j,92a;A	f,84a;Q	ah;ae:A	j,80(F);af:A(I)(Y),f;P$0,f;t	NE,f,O,j;A	j,(I)(Y);N	f,a8;C$1,K;Q	a7;ag:A	88a,L;C	K,f;ah:C	L,H;C	f,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn38010(SB);A 32a,F
C	m+0(FP),F
C	32(F),I;C	96a,L;A(I)(L),O;A	84a,K;P	O,K;r	ag
A	l0+8(FP),H
A	88a,L;A	76a,O;C	96a,Y;A	92a,j;Q	ae

TEXT ·Fn37975(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),K
C	32(F),F;J$96,H,G;D	G,G;C	K,(F)(G);J$40,H,G;D	G,G;A(F)(G),G;J$4,H,I;D	I,I;A(F)(I),I;J$104,H,L;D	L,L;W	I,G,G;J$8,H,O;D	O,O;A	G,G;C	G,(F)(L);A(F)(O),G;CBZ	K,a0;W	I,G,L;A	L,L;q	L,K;AH	a0;J	K,I,G;a0:J$92,H,H;D	H,H;A	G,(F)(H)
R(T)

TEXT ·Fn37983(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;Z	G,a0;C	32(F),I;Q	a3;a0:C	g,F;a1:
A F,r0+24(FP)
R(T)
a2:W$1,G,G;J$1,H,H;J$1,K,K;a3:D	H,L;d(I)(L),L;D	K,O;d(I)(O),O;P	L,O;n	a4;P$1,G;n	a2;C	g,F;Q	a1;a4:W	O,L,F;Q	a1

TEXT ·Fn37984(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;Z	G,a0;C	32(F),I;Q	a3;a0:C	g,F;a1:
A F,r0+24(FP)
R(T)
a2:W$1,G,G;a3:J	H,G,L;W$1,L,L;D	L,O;d(I)(O),O;z$255,K,Y;P	Y,O;r	a4;P$1,G;n	a2;C	g,F;Q	a1;a4:C	L,F;Q	a1

TEXT ·Fn38020(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a3;y$16,H,$16,K;AY$16,K,G;P	G,H;n	a0;AL$31,H,a1;a0:M Hp6(SB);Q	a4;a1:
C	F,m+0(FP)
C	K,H;C F,8a;A H,16a;M ·gcasmH408(SB);A 24a,F;AQ$1,F;n	a2
C	m+0(FP),H
C	32(H),H;C	·_consts+728(SB),K;C$48,G;A	G,(H)(K);C$-1,F
A F,r0+16(FP)
R(T)
a2:AY$16,F,F
A F,r0+16(FP)
R(T)
a3:C	144(F),H;LDAR(H),H;z$-65536,H,F
A F,r0+16(FP)
R(T)
a4:Q	a4

TEXT ·Fn3930(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;A	80(F),G;A	G,44a;W$16,G,I;A	I,52a;A	I,80(F);J$56,H,L;D	L,L;C(K)(L),L;W$8,G,G;D	G,G;C	L,(K)(G);J$64,H,G;D	G,G;C(K)(G),G;D	I,I;C	G,(K)(I);J$16,H,G;D	G,G;A(K)(G),G;J$88,G,G;D	G,G;A(K)(G),K;A	K,48a;C F,8a;A H,16a;M ·Fn3941(SB)
C	m+0(FP),F
A	40(F),K;N	K,a0;A	44a,G;W$8,G,H;A	48a,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn3790(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;A	52a,H;A	48a,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn3790(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a1;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:A	44a,H;A	H,80(G);C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn3941(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a6;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);J$16,H,G;D	G,G;A(I)(G),G;J$80,G,L;D	L,L;A(I)(L),L;J$8,L,L;D	L,L;A(I)(L),L;Z	L,a1;s	56(F),(I,O);q	O,L;AA	a5;J	L<<4,I,I;s(I),(I,u);C	Ty2(SB),L;q	L,I;n	a4
A	H,l0+8(FP)
A	G,68a;C(u),K;M(K)
C	m+0(FP),F
A	40(F),K;N	K,a2;C	32(F),I
A	l0+8(FP),H
A	68a,G;a1:J$84,G,G;D	G,G;A(I)(G),G;C	H,K;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn3782(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a3;a2:
R(T)
a3:A	80(G),F;J$32,F,F;A	F,80(G)
R(T)
a4:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a5:M	Tbnd(SB);a6:Q	a6

TEXT ·Fn4135(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;Z	H,a0;C	32(F),G;J$84,H,I;D	I,I;A(G)(I),H;C$152,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn3780(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Z	I,a1;Q	a2;a0:C$1,H;C$152,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn4329(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;a1:Z	F,a3;A	F,100a;C	F,H
A	l0+8(FP),K
C$3082,I;C$3083,L;C$1,O;C$2,Y;C	G,F;C$3081,G;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;A Y,40a;M ·gcasmFwdFn3931(SB);A 48a,F
C	m+0(FP),f
A	40(f),j;N	j,a2;Z	F,a4;C	f,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn3933(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a3;a2:C	g,F
A F,r0+16(FP)
R(T)
a3:C	g,F
A F,r0+16(FP)
R(T)
a4:A	100a,F
A F,r0+16(FP)
R(T)

TEXT ·Fn4164(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;J$32,H,L;D	L,L;A(I)(L),O;J$28,O,Y;D	Y,Y;A(I)(Y),Y;Z	Y,a0
A	H,l0+8(FP)
C	L,64a;J$44,H,L;D	L,L;A(I)(L),H;D	Y,L;A(I)(L),K;C$8,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn3912(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I;C	64a,L;A(I)(L),O
A	l0+8(FP),H
a0:J$44,O,L;D	L,L;d(I)(L),L;AL$1,L,a1;J$44,H,L;D	L,L;A(I)(L),H;J$4,O,L;D	L,L;A(I)(L),K;C$10,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn3912(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2;a1:
R(T)
a2:
R(T)

TEXT ·Fn4205(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;D	K,I;d(G)(I),I;P$33,I;r	a1;P$47,I;n	a0;D	H,H;C$3132,I;A	I,(G)(H);J$1,K,F
A F,r0+24(FP)
R(T)
a0:D	H,H;C$3130,I;A	I,(G)(H);C	K,F
A F,r0+24(FP)
R(T)
a1:D	H,H;C$3133,I;A	I,(G)(H);J$1,K,F
A F,r0+24(FP)
R(T)

TEXT ·Fn4228(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),G;J$128,H,I;D	I,I;d(G)(I),I;Z	I,a0;J$32,H,I;D	I,I;A(G)(I),I;Q	a1;a0:J$64,H,L;D	L,L;A(G)(L),L;J$68,H,O;D	O,O;A	L,(G)(O);J$32,H,L;D	L,L;A(G)(L),I;D	I,L;A	K,(G)(L);J$84,H,L;D	L,L;C(G)(L),L;J$8,I,O;D	O,O;C	L,(G)(O);a1:D	H,H;C$3157,L;A	L,(G)(H);J$40,I,H;D	H,H;C$2,I;A	I,(G)(H);C	K,F
A F,r0+24(FP)
R(T)

TEXT ·Fn4353(SB),$64-8
E
C m+0(FP),F
C	32(F),K;C	·_consts+104(SB),G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn3784(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;C	32(K),G;C	·_consts+104(SB),I;A	F,(G)(I);C	·_consts+112(SB),I;A(G)(I),H;C	K,F;C$1,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn4337(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a0;C	32(G),K;C	·_consts+112(SB),I;A	F,(K)(I);C	·_consts+120(SB),I;A(K)(I),H;Z	H,a2;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a1;a0:
R(T)
a1:C	32(K),H;C	·_consts+120(SB),K;A	F,(H)(K);a2:
R(T)

TEXT ·Fn4472(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;Z	K,a2;C	32(F),G;J$16,K,I;D	I,I;A(G)(I),I;Z	I,a0;Z	H,a2;D	H,H;d(G)(H),H;J	H,I,H;D	H,H;d(G)(H),F
A F,r0+16(FP)
R(T)
a0:J$20,K,H;D	H,H;A(G)(H),H;AL$1,H,a1;C$2,F;Q	a3;a1:AL$2,H,a2;C$4,F;Q	a3;a2:C$1,F;a3:
A F,r0+16(FP)
R(T)

TEXT ·Fn456(SB),$80-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
k(F),AC;Z	K,a3
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
C	32(F),L;J$36,K,O;D	O,O;A(L)(O),Y;AL$31,Y,a0;C	·_consts+24(SB),f;A(L)(f),Y;A	Y,(L)(O);a0:
C	F,m+0(FP)
C	g,K;C	Y,G;C F,8a;X(H,K),16a;A G,24a;M ·Fn15558(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a1;C$-1,F;Q	a4;a1:A	F,68a;C	F,H
A	l1+12(FP),K
A	l3+20(FP),G
C	I,F
A	l2+16(FP),I
C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn15685(SB)
C	m+0(FP),F
A	40(F),L;N	L,a2;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn15550(SB);A 24a,F
C	m+0(FP),K
A	40(K),K;Z	K,a4;a2:C	g,F
C F,r0+24(FP)
R(T)
a3:C$-1,F;a4:A	F,F
C F,r0+24(FP)
R(T)

TEXT ·Fn4631(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a5;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$56,H,G;D	G,G;A	g,(I)(G);J$28,H,G;D	G,G;A	g,(I)(G);J$20,H,G;D	G,G;A(I)(G),G;Z	G,a1;J$24,H,L;D	L,L;s	56(F),(O,Y);A(I)(L),H;q	Y,G;AA	a4;J	G<<4,O,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a3
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a2;C	g,F
A F,r0+16(FP)
R(T)
a1:C	F,K;a2:A	80(K),H;J$32,H,H;A	H,80(K);C	g,F
A F,r0+16(FP)
R(T)
a3:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;Q	a5

TEXT ·Fn464(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),Y;A	80(F),f;A	f,100a;W$16,f,O;A	O,80(F);C	·_consts+32(SB),f;A(Y)(f),f;D	H,j;A(Y)(j),K;C	f,H;C$8805745,G;C$3,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn11640(SB);A 40a,F
C	m+0(FP),Y
A	40(Y),f;N	f,a2;C	32(Y),H;J$8,F,K;D	K,K;d(H)(K),K;P$6,K;n	a0;D	F,K;A(H)(K),H;Q	a1;a0:C	g,H;a1:A	100a,K;A	K,80(Y);C	H,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn465(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),Y;A	80(F),f;A	f,100a;W$16,f,O;A	O,80(F);C	·_consts+32(SB),f;A(Y)(f),f;D	H,j;A(Y)(j),K;C	f,H;C$8396244,G;C$8,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;M ·gcasmFwdFn11640(SB);A 40a,F
C	m+0(FP),Y
A	40(Y),f;N	f,a2;C	32(Y),H;J$8,F,K;D	K,K;d(H)(K),K;P$6,K;n	a0;D	F,K;A(H)(K),H;Q	a1;a0:C	g,H;a1:A	100a,K;A	K,80(Y);C	H,F
A F,r0+16(FP)
R(T)
a2:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn471(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$8,L,L;D	L,L;A(I)(L),L;N	L,a0;C	·_consts+40(SB),L;A(I)(L),H;C$9019099,K;C	g,G;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:J$688,L,F;D	F,F;C(I)(F),F;J$8,K,H;D	H,H;D	K,K;AS$1,F,F;C$-8543223759426509416,G;Aj	G,F,F;AS$28,F,F;A	F,F;C$4,G;A	G,(I)(H);C	F,(I)(K)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn472(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$8,L,L;D	L,L;A(I)(L),L;N	L,a0;C	·_consts+40(SB),L;A(I)(L),H;C$9019099,K;C	g,G;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:J$696,L,F;D	F,F;C(I)(F),F;J$8,K,H;D	H,H;D	K,K;AS$1,F,F;C$-8543223759426509416,G;Aj	G,F,F;AS$28,F,F;C$4,G;A	G,(I)(H);C	F,(I)(K)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn4761(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;C	·_consts+128(SB),G;A(K)(G),G;Z	G,a0;C$27819700,F;Q	a2;a0:C	g,F
A F,r0+16(FP)
R(T)
a1:J$4,F,F;a2:D	G,I;A(K)(I),I;P	I,H;r	a3;D	F,G;A(K)(G),G;N	G,a1;C	g,F
A F,r0+16(FP)
R(T)
a3:C	G,F
A F,r0+16(FP)
R(T)

TEXT ·Fn4826(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$16,L,L;D	L,L;A(I)(L),H;N	H,a0;C	g,H;C$9058008,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:
A	K,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn36532(SB)
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),F
A	l1+12(FP),H
J$8,H,H;D	H,H;C$3,K;A	K,(F)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn4827(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$16,L,L;D	L,L;A(I)(L),H;N	H,a0;C	g,H;C$9058008,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:
A	K,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn36476(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),H
A	l1+12(FP),K
J$8,K,K;D	K,K;P$0,F;C$2,F;C$3,G;t	NE,F,G,F;A	F,(H)(K)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn4857(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$16,L,O;D	O,O;A(I)(O),O;N	O,a0;C	g,H;C$9058008,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:W$12,L,F;D	F,F;d(I)(F),F;J$8,K,H;D	H,H;P$0,F;C$3,F;C$2,K;t	NE,F,K,F;A	F,(I)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn4876(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C l3+24(FP),I
C	32(F),L;D	H,O;A(L)(O),H;q$0,I;AW	a0;C	g,I;Q	a1;a0:C$2592001,O;q	O,I;Af	a1
A	K,l1+12(FP)
C	I,l3+24(FP)
A	H,92a;A	80(F),I;A	I,88a;W$16,I,O;A	O,80(F);W$8,I,O;D	O,O;C	O,96a;C	g,(L)(O);W$8,I,G;C	g,H;C$1000000000,K;C F,8a;A H,16a;C K,24a;A G,32a;M ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),F
C	32(F),L;C	96a,I;C(L)(I),I;AS$1,I,I;C$-8543223759426509416,O;Aj	O,I,I
C	l3+24(FP),O
J	I>>28,O,I;A	88a,O;A	O,80(F);A	92a,H
A	l1+12(FP),K
a1:J$16,K,O;D	O,O;A(L)(O),G;J$20,K,K;C F,8a;X(H,K),16a;A G,24a;C I,32a;M ·gcasmFwdFn36563(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;Z	L,a2;C	g,F
A F,r0+32(FP)
R(T)
a2:P$1,F;Az	EQ,F
A F,r0+32(FP)
R(T)

TEXT ·Fn491(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),G;Z	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
a0:J$4,H,G;D	G,G;A(K)(G),G;Z	G,a1;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K
A	l0+8(FP),H
a1:J$16,H,G;D	G,G;A(K)(G),G;Z	G,a2;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn18735(SB)
C	m+0(FP),F
A	40(F),K;N	K,a4;C	32(F),K
A	l0+8(FP),H
a2:J$20,H,G;D	G,G;A(K)(G),H;Z	H,a3;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);a3:
R(T)
a4:
R(T)

TEXT ·Fn4919(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$24,H,I;D	I,I;C	I,64a;A(G)(I),I;J$16,H,L;D	L,L;A(G)(L),G;At	G,G;y$30,G,$1,G;W	G,I,G;AY$4,G,G;C$24736,I;J	G,I,K;C$1,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;A	F,60a;C$24688,I;J	F,I,H;A	H,56a;C	G,F
A	l0+8(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;C	·_consts+136(SB),K;A	60a,G;J	G,K,K;D	K,K;A	g,(H)(K);C	64a,K;A(H)(K),K;Z	K,a4
A	l0+8(FP),I
J$19,I,L;D	L,L;d(H)(L),L;C$24720,O;J	G,O,O;AL$1,L,a0;J$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:J$32,I,L;Q	a2;a1:C	·_consts(SB),Y;A(H)(Y),Y;J	L,Y,Y;D	Y,Y;A(H)(Y),L;a2:D	L,L;A(H)(L),L;D	I,I;d(H)(I),I;J	K<<4,L,Y;P$1,I;n	ab;z$3,K,I;N	I,a9;Q	a5;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:C	·_consts+144(SB),K;J	G,K,K;D	K,K;C$27984288,G;A	G,(H)(K);A	56a,F
A F,r0+16(FP)
R(T)
a5:W$1,K,K;z$268435455,K,K;P$3,K;AA	a7;Q	a4;a6:J$64,O,O;C	K,L;a7:J$8,L,K;D	K,K;C(H)(K),K;J$8,O,I;D	I,I;C	K,(H)(I);D	L,K;C(H)(K),K;D	O,I;C	K,(H)(I);J$24,L,K;D	K,K;C(H)(K),K;J$24,O,I;D	I,I;C	K,(H)(I);J$16,L,K;D	K,K;C(H)(K),K;J$16,O,I;D	I,I;C	K,(H)(I);J$40,L,K;D	K,K;C(H)(K),K;J$40,O,I;D	I,I;C	K,(H)(I);J$32,L,K;D	K,K;C(H)(K),K;J$32,O,I;D	I,I;C	K,(H)(I);J$48,L,K;D	K,K;C(H)(K),K;J$48,O,I;D	I,I;C	K,(H)(I);J$56,L,K;D	K,K;C(H)(K),K;J$56,O,I;D	I,I;C	K,(H)(I);J$64,L,K;P	K,Y;n	a6;Q	a4;a8:W$1,I,I;a9:J$8,L,f;D	f,f;C(H)(f),f;J$8,O,j;D	j,j;C	f,(H)(j);D	L,f;C(H)(f),f;D	O,j;C	f,(H)(j);J$16,O,O;J$16,L,L;P$1,I;n	a8;Q	a5;aa:J$16,O,O;C	K,L;ab:J$4,L,K;D	K,K;A(H)(K),K;D	L,I;A(H)(I),I;J$8,L,f;D	f,f;A(H)(f),f;J$8,O,j;D	j,j;A	f,(H)(j);J$4,O,j;D	j,j;A	K,(H)(j);D	O,K;A	I,(H)(K);AU$65280,f;r	ac;D	I,K;A(H)(K),I;J$1,I,I;A	I,(H)(K);ac:J$12,L,K;D	K,K;A(H)(K),K;J$12,O,I;D	I,I;A	K,(H)(I);J$16,L,K;P	K,Y;n	aa;Q	a4

TEXT ·Fn5088(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;A	L,68a;W$16,L,G;A	G,80(F);J$28,H,O;D	O,O;A(I)(O),H;D	G,O;W$8,L,L;A	L,(I)(O);C$8805266,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;AQ$1,F;r	a0;C	32(I),F;A	68a,H;W$8,H,K;D	K,K;C(F)(K),K;C	·_consts+152(SB),G;C	K,(F)(G)
A	l1+12(FP),K
J$8,K,K;D	K,K;C$3,G;A	G,(F)(K);Q	a1;a0:A	68a,H;a1:A	H,80(I)
R(T)
a2:
R(T)

TEXT ·Fn5106(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;D	H,I;A(G)(I),I;Z	I,a1;J$4,I,L;D	L,L;A(G)(L),L;J$48,L,L;D	L,L;A(G)(L),G;s	56(F),(L,O);q	O,G;AA	a6;J	G<<4,L,G;s(G),(G,u);C	Ty4(SB),L;q	L,G;n	a5;C(u),G;C	I,H;C$1,K;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a3;N	F,a0;C	32(G),K;C	G,F
A	l0+8(FP),H
C	K,G;Q	a1;a0:C	G,F;C	g,H;C$2,K;C$8490892,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),F
A	40(F),L;N	L,a3;C	32(F),G
A	l0+8(FP),H
a1:J$4,H,K;D	K,K;A(G)(K),K;Z	K,a2;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3
A	l0+8(FP),H
a2:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a4;a3:
R(T)
a4:
R(T)
a5:C	G,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn5282(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:
C	F,m+0(FP)
C	32(F),I;W$32,G,G;A	G,80(F);C	·_consts+160(SB),G;d(I)(G),G;P$1,G;n	a1
A	H,l0+8(FP)
C F,8a;M ·gcasmFwdFn5288(SB)
C	m+0(FP),F
A	40(F),H;N	H,a4;C	32(F),I
A	l0+8(FP),H
a1:C	·_consts+168(SB),G;A(I)(G),G;Z	G,a2;s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty6(SB),I;q	I,G;n	a5;C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;N	G,a4;Q	a3;a2:C	F,K;a3:A	80(K),F;J$32,F,F;A	F,80(K)
R(T)
a4:
R(T)
a5:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:Q	a7

TEXT ·Fn5486(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$4,H,I;D	I,I;A(G)(I),I;A	I,68a;D	I,L;A(G)(L),L;W$8,L,L;D	L,L;A(G)(L),L;J$4,L,L;D	L,L;A(G)(L),L;Z	K,a0
A	H,l0+8(FP)
A	L,64a;J$16,I,L;D	L,L;A(G)(L),H;J$20,I,I;D	I,I;A(G)(I),K;C F,8a;X(H,K),16a;M ·gcasmFwdFn36689(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),G
A	l0+8(FP),H
A	64a,L;a0:J$36,L,I;D	I,I;A(G)(I),I;J$104,H,L;D	L,L;A(G)(L),L;J$8,L,L;D	L,L;C(G)(L),K;C	I,H;C F,8a;A H,16a;C K,24a;M ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),F
A	40(F),G;N	G,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;N	K,a1;C	g,F
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn5497(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$4,K,I;D	I,I;A(G)(I),I;D	I,I;A(G)(I),G;C	H,K;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn36649(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a5;C	32(G),f;N	F,a0;C$7,j;Q	a1;a0:J$28,F,j;D	j,j;A(f)(j),j;a1:A	j,96a;P$1,j;r	a6;N	F,a2;C$7,U;Q	a3;a2:J$28,F,U;D	U,U;A(f)(U),U;a3:A	F,100a;Z	F,a4;J$132,F,S;Q	a8;a4:C	g,H;Q	a7;a5:C	g,F
A F,r0+16(FP)
R(T)
a6:C	F,H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn36628(SB)
C	m+0(FP),K
A	40(K),K;A	96a,G;P$1,G;N	K,a5;AB	EQ,F
A F,r0+16(FP)
R(T)
a7:C	G,F;C	g,K;C	U,G;C	H,I;C	g,L;C$9124182,O;C$646,Y
A	l1+12(FP),H
C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;A Y,40a;M ·gcasmFwdFn5482(SB)
C	m+0(FP),F
A	40(F),f;N	f,a5;A	100a,F
C	m+0(FP),G
Q	a6;a8:D	S,S;A(f)(S),S;Z	S,a9;J$4,S,V;D	V,V;k(f)(V),V;P$67,V;n	a8;J$5,S,H;Q	a7;a9:C	g,H;Q	a7

TEXT ·Fn5702(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;P$5,K;Ah	a0;C$-1,H;Q	a5;a0:A	K,K;z$31,K,K;C$1,I;AY	K,I,K;C$46,I;AU	I,K;n	a1;C$-1,H;Q	a5;a1:C	32(F),K;J$4,H,H;D	H,H;A(K)(H),H;N	H,a2;C$-1,I;Q	a3;a2:J$672,H,I;D	I,I;A(K)(I),I;AQ$1,I;n	a3;J$332,H,H;D	H,H;A(K)(H),I;a3:Z	G,a4;AQ$1,I;r	a4;D	G,H;A	I,(K)(H);a4:AQ$1,I;Az	EQ,H;a5:C	H,F
A F,r0+24(FP)
R(T)

TEXT ·Fn5770(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;J$28,H,O;D	O,O;A(L)(O),O;N	O,a1;J$16,H,O;D	O,O;A(L)(O),O;J$20,O,Y;D	Y,Y;A(L)(Y),Y;D	Y,Y;A(L)(Y),Y;W	Y,O,O;D	O,O;A(L)(O),O;N	O,a0;C	·_consts+176(SB),O;A(L)(O),H;C	g,K;C$8520894,G;C	g,I;C F,8a;A H,16a;C K,24a;X(G,I),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;N	L,a2
R(T)
a0:J$268,O,F;D	F,F;w(L)(F),H;AE$16,H,H;AF	H,(L)(F)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn582(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A	80(F),j;A	j,96a;W$4096,j,j;A	j,100a;A	j,80(F);C	G,I;C	g,L;C	g,O;C	g,Y;C	g,f;C	j,G;C F,8a;X(H,K),16a;X(G,I),24a;X(L,O),32a;X(Y,f),40a;M ·gcasmFwdFn493(SB);A 48a,F
C	m+0(FP),j
A	40(j),U;N	U,a2;N	F,a0;C	g,F;Q	a4;a0:C	j,F;A	100a,H
A	l3+20(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn17250(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;Z	F,a1;C	G,j;Q	a4;a1:C	G,F;C F,8a;M ·gcasmFwdFn492(SB)
C	m+0(FP),H
A	40(H),K;Z	K,a3;a2:C	g,F
A F,r0+24(FP)
R(T)
a3:C	H,j;C	g,F;a4:A	96a,H;A	H,80(j)
A F,r0+24(FP)
R(T)

TEXT ·Fn5905(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$216,H,I;D	I,I;A(G)(I),I;Z	I,a0;C$-1,F;Q	a3;a0:J$269,H,I;D	I,I;d(G)(I),I;AL$0,I,a1;C$-1,F;Q	a3;a1:
C	F,m+0(FP)
D	H,I;A(G)(I),K;C$27992512,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn13309(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;Z	F,a2;C$-1,F;Q	a3;a2:C	32(G),H;C	·_consts+184(SB),K;C	g,(H)(K);C	·_consts+192(SB),K;A	g,(H)(K);C	g,F;a3:
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn597(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;A H,16a;M ·gcasmFwdFn18079(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;A	F,64a;C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,68a;J$28,F,K;z$-8,K,H
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;C	32(K),G;J$16,F,I;D	I,I;A	68a,L;A	L,(G)(I);J$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C$94489280513,O;C	O,(G)(I);Z	L,a1;J$20,F,I;A	64a,O;C	O,H;Q	a3;a0:
R(T)
a1:J	L,F,I;J$20,I,I;D	I,I;k	g,(G)(I)
A	l1+12(FP),H
C	F,G;C	K,F;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn11570(SB)
C	m+0(FP),G
A	40(G),G;N	G,a0
R(T)
a2:J$1,I,I;a3:D	O,Y;d(G)(Y),Y;C	·_consts+48(SB),f;J	Y,f,Y;D	Y,Y;d(G)(Y),Y;D	I,f;k	Y,(G)(f);J$1,O,O;J	H,L,Y;P	Y,O;Af	a2;Q	a1

TEXT ·Fn599(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,68a;J$28,F,K;z$-8,K,H
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a0;C	32(K),G;J$16,F,I;D	I,I;A	68a,L;A	L,(G)(I);J$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C$94489280513,O;C	O,(G)(I);Z	L,a1;J$20,F,I
A	l0+8(FP),H
C	H,O;Q	a3;a0:
R(T)
a1:J	L,F,I;J$20,I,I;D	I,I;k	g,(G)(I)
A	l1+12(FP),H
C	F,G;C	K,F;C	G,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn11570(SB)
C	m+0(FP),G
A	40(G),G;N	G,a0
R(T)
a2:J$1,I,I;C	Y,H;a3:D	H,Y;d(G)(Y),Y;C	·_consts+48(SB),f;J	Y,f,Y;D	Y,Y;d(G)(Y),Y;D	I,f;k	Y,(G)(f);J$1,H,Y;J	L,O,f;P	f,Y;Af	a2;Q	a1

TEXT ·Fn6259(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;J$24,H,O;D	O,O;d(L)(O),O;P$8,O;n	a0;J$16,H,O;D	O,O;A(L)(O),O;W$8,O,O;D	O,O;A(L)(O),G;Z	G,a0;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn6470(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1
R(T)
a0:C	·_consts+200(SB),I;A(L)(I),H;C$8421528,K;C	g,G;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:
R(T)
a2:C	32(I),F
A	l1+12(FP),H
J$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
R(T)

TEXT ·Fn6260(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),L;J$24,H,O;D	O,O;d(L)(O),O;P$8,O;n	a0;J$16,H,O;D	O,O;A(L)(O),O;W$8,O,O;D	O,O;A(L)(O),G;Z	G,a0;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn6471(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1
R(T)
a0:C	·_consts+200(SB),I;A(L)(I),H;C$8421528,K;C	g,G;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:
R(T)
a2:C	32(I),F
A	l1+12(FP),H
J$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
R(T)

TEXT ·Fn6276(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$24,H,L;D	L,L;d(I)(L),L;P$8,L;n	a0;J$16,H,L;D	L,L;A(I)(L),L;W$8,L,L;D	L,L;A(I)(L),G;Z	G,a0;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn6472(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1
R(T)
a0:C	·_consts+200(SB),L;A(I)(L),H;C$8421528,K;C	g,G;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:
R(T)
a2:C	32(I),F
A	l1+12(FP),H
J$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
R(T)

TEXT ·Fn6277(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$24,H,L;D	L,L;d(I)(L),L;P$8,L;n	a0;J$16,H,L;D	L,L;A(I)(L),L;W$8,L,L;D	L,L;A(I)(L),G;Z	G,a0;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn6473(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1
R(T)
a0:C	·_consts+200(SB),L;A(I)(L),H;C$8421528,K;C	g,G;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:
R(T)
a2:C	32(I),F
A	l1+12(FP),H
J$8,H,H;D	H,H;C$2,K;A	K,(F)(H)
R(T)

TEXT ·Fn6605(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
k(F),AC;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F;Z	F,a3
C	m+0(FP),K
C	32(K),G;J$8,F,I;D	I,I;d(G)(I),I;P$6,I;n	a0;D	F,F;A(G)(F),F;J$4,F,H;D	H,H;d(G)(H),H;AZ$6,H,a1;D	F,H;A(G)(H),K;J$1,K,K;A	K,(G)(H);Q	a1;a0:C	F,H;C	K,F;C F,8a;A H,16a;M ·gcasmFwdFn13655(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;a1:
A	l3+20(FP),H
D	H,H;A	F,(G)(H);Q	a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn672(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$104,H,I;D	I,I;w(G)(I),G;J$1,G,I;C$65535,L;P	L,I;C$65535,I;CSINC	HS,I,G,G;A	G,68a;AY$3,G,G;J$56,G,G;P$0,K;t	NE,K,H,K;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn664(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Z	F,a0;C	32(G),H;J$49,F,K;D	K,K;k	g,(H)(K);J$50,F,K;D	K,K;A	68a,G;AF	G,(H)(K);J$24,F,K;D	K,K;C	g,(H)(K);a0:
A F,r0+16(FP)
R(T)
a1:C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn685(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;D	K,I;d(G)(I),I;Z	I,a0;J$1,K,K;C	H,F;Q	a3;a0:C	H,F;a1:D	H,K;k	g,(G)(K);W	F,H,F
A F,r0+16(FP)
R(T)
a2:J$1,K,K;a3:D	H,L;k	I,(G)(L);J$1,H,H;D	K,I;d(G)(I),I;N	I,a2;Q	a1

TEXT ·Fn747(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$72,L,O;D	O,O;d(I)(O),O;N	O,a0;C	g,H;C$9048417,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:W$68,L,F;D	F,F;A(I)(F),F;J$40,F,F;D	F,F;C(I)(F),F;J$8,K,H;D	H,H;C$4,G;A	G,(I)(H);D	K,H;C	F,(I)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn7506(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
C	32(F),O;A	80(F),Y;A	Y,100a;W$16,Y,f;A	f,80(F);D	f,j;A	K,(O)(j);J$4,K,j;D	j,j;A(O)(j),j;z$64,j,j;W$8,Y,Y;D	Y,Y;P$0,j;C$6,j;C$262,U;t	NE,j,U,j;A	j,(O)(Y);C	f,K;C	g,I;C	g,L;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn7516(SB);A 40a,F
C	m+0(FP),O
A	40(O),Y;Z	Y,a0;C	g,F
A F,r0+24(FP)
R(T)
a0:A	100a,H;A	H,80(O);C$28089064,H;P	H,F;C$28089048,H;t	EQ,H,F,F
A F,r0+24(FP)
R(T)

TEXT ·Fn753(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$72,L,O;D	O,O;d(I)(O),O;N	O,a0;C	g,H;C$9048417,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:W$68,L,F;D	F,F;A(I)(F),F;J$104,F,F;D	F,F;A(I)(F),F;J$8,K,H;D	H,H;C$4,G;A	G,(I)(H);D	K,H;C	F,(I)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn7586(SB),$48-8
E
C m+0(FP),F
C	32(F),K;C	·_consts+208(SB),G;A	g,(K)(G);C	·_consts+216(SB),G;A	g,(K)(G);C	·_consts+224(SB),G;A	g,(K)(G);C	·_consts+232(SB),G;A(K)(G),H;Z	H,a0
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K;C	·_consts+232(SB),G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;N	G,a1;C	32(K),F;C	·_consts+232(SB),H;A	g,(F)(H);a0:
R(T)
a1:
R(T)

TEXT ·Fn7624(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C F,8a;M ·gcasmFwdFn11434(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a2;A	F,60a;C	32(H),K
A	l0+8(FP),G
D	G,G;A(K)(G),I;D	I,I;D	F,L;C(K)(I),I;C	I,(K)(L);A	F,(K)(G);N	I,a0;AS$32,I,K;Q	a1;a0:C	L,64a;C	H,F;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn11471(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a2;C	32(K),G;C	64a,I;A	F,(G)(I);A	60a,I;J$4,I,L;D	L,L;A(G)(L),G;C	I,F;C	K,H;C	G,K;a1:Z	K,a4;C	H,F;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn11471(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;Z	G,a3;a2:
R(T)
a3:C	32(K),H;A	60a,K;J$4,K,K;D	K,K;A	F,(H)(K);a4:
R(T)

TEXT ·Fn7641(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),H;A	H,52a;J$4,H,G;D	G,G;A(K)(G),G;Z	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K;A	52a,H;a0:D	H,G;A(K)(G),G;Z	G,a1;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K;A	52a,H;a1:J$8,H,G;D	G,G;A(K)(G),G;P$1,G;n	a2;J$12,H,G;D	G,G;A(K)(G),K;Z	K,a2;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;A	52a,H;a2:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;N	K,a3
R(T)
a3:
R(T)

TEXT ·Fn7655(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),H;A	H,52a;J$4,H,G;D	G,G;A(K)(G),G;Z	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	52a,H;a0:D	H,G;A(K)(G),G;Z	G,a1;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	52a,H;a1:J$8,H,G;D	G,G;A(K)(G),G;P$1,G;n	a2;J$12,H,G;D	G,G;A(K)(G),K;Z	K,a2;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,H;a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
R(T)

TEXT ·Fn7680(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;D	H,G;A(K)(G),H;A	H,44a;D	H,G;A(K)(G),G;Z	G,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	44a,H;a0:J$4,H,G;D	G,G;A(K)(G),G;Z	G,a1;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),K;A	44a,H;a1:J$24,H,G;D	G,G;A(K)(G),K;Z	K,a2;C	G,48a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),K;N	K,a3;C	32(F),K;C	48a,G;A(K)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	44a,H;a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
R(T)
a3:
R(T)

TEXT ·Fn7878(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a7;a0:C	32(F),I;W$32,G,G;A	G,80(F);C	·_consts+240(SB),G;A(I)(G),G;N	G,a1;C	F,H;Q	a3;a1:J$20,G,G;D	G,G;A(I)(G),G;N	G,a2;C	F,H;Q	a3;a2:s	56(F),(I,L);q	L,G;AA	a6;J	G<<4,I,G;s(G),(G,u);C	Ty14(SB),H;q	H,G;n	a5
C	F,m+0(FP)
C(u),H;M(H)
C	m+0(FP),H
A	40(H),K;N	K,a4;a3:A	80(H),K;J$32,K,K;A	K,80(H);C	g,F
A F,r0+16(FP)
R(T)
a4:C	g,F
A F,r0+16(FP)
R(T)
a5:C	G,F;C	Ty1(SB),K;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;Q	a7

TEXT ·Fn8016(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A	80(F),I;A	I,100a;W$16,I,L;A	L,80(F);W$8,I,L;W$4,I,G;C	K,H;C	L,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn8017(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;AQ$1,F;n	a0;C$1,H;Q	a3;a0:C	32(I),L;A	100a,O;W$4,O,Y;D	Y,Y;D(L)(Y),K;W$8,O,O;D	O,O;A(L)(O),G
A	l0+8(FP),L
J$20,L,H;C	I,F;C F,8a;A H,16a;C K,24a;A G,32a;M ·Fn36965(SB);A 40a,F
C	m+0(FP),I
A	40(I),L;Z	L,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:P$0,F;AB	NE,H;a3:A	100a,K;A	K,80(I);C	H,F
A F,r0+16(FP)
R(T)

TEXT ·Fn8048(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;A	L,68a;W$16,L,G;A	G,80(F);J$28,H,O;D	O,O;A(I)(O),H;D	G,O;W$4,L,L;A	L,(I)(O);C$8391991,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;AQ$1,F;r	a1;C	32(I),L
A	l0+8(FP),O
J$16,O,O;D	O,O;A(L)(O),K;A	68a,O;W$4,O,O;D	O,O;A(L)(O),G;C	I,F;C	g,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn8049(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a1;a0:
R(T)
a1:A	68a,F;A	F,80(I)
R(T)

TEXT ·Fn8112(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;C$4128,O;W	O,L,O;D	O,O;A(I)(O),O;N	O,a0;C	g,H;C$9022530,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:C$4120,F;W	F,L,F;D	F,F;C(I)(F),F;J$8,K,H;D	H,H;C$4,G;A	G,(I)(H);D	K,H;C	F,(I)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn8113(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;C$4128,O;W	O,L,O;D	O,O;A(I)(O),O;N	O,a0;C	g,H;C$9022530,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:D	L,F;A(I)(F),H;J$1,H,H;A	H,(I)(F);J$8,K,F;D	F,F;C$776,H;A	H,(I)(F);D	K,F;A	L,(I)(F)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn8131(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;A	L,68a;W$16,L,G;A	G,80(F);J$28,H,O;D	O,O;A(I)(O),H;D	G,O;W$4,L,L;A	L,(I)(O);C$9240643,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;AQ$1,F;r	a2;C	32(I),G
A	l0+8(FP),L
J$16,L,L;D	L,L;A(G)(L),L;A	68a,O;W$4,O,O;D	O,O;A(G)(O),K;C$4168,G;W	G,L,H;C	I,F;C F,8a;X(H,K),16a;M ·gcasmFwdFn8132(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a1;a0:
R(T)
a1:C	G,I;a2:A	68a,F;A	F,80(I)
R(T)

TEXT ·Fn8272(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;A	L,68a;W$16,L,G;A	G,80(F);J$28,H,O;D	O,O;A(I)(O),H;D	G,O;W$4,L,L;A	L,(I)(O);C$8391991,K;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;AQ$1,F;r	a2;C	32(I),G
A	l0+8(FP),L
J$16,L,L;D	L,L;A(G)(L),L;A	68a,O;W$4,O,O;D	O,O;A(G)(O),K;W$32,L,H;C	I,F;C F,8a;X(H,K),16a;M ·gcasmFwdFn8273(SB)
C	m+0(FP),G
A	40(G),I;Z	I,a1;a0:
R(T)
a1:C	G,I;a2:A	68a,F;A	F,80(I)
R(T)

TEXT ·Fn8275(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
k(F),AC;Z	G,a0;C	g,H;C$8989971,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;C	g,F
A F,r0+24(FP)
R(T)
a0:
A	K,l1+12(FP)
C F,8a;M ·gcasmFwdFn11443(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a1;A	F,68a;C	F,K;C	H,F;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn13459(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	32(K),H
A	l1+12(FP),K
D	K,K;A(H)(K),K;D	K,G;A(H)(G),I;J$1,I,I;A	I,(H)(G);A	68a,F;J$64,F,G;D	G,G;C$23407120,I;A	I,(H)(G);J$56,F,G;D	G,G;C$776,I;A	I,(H)(G);J$48,F,G;D	G,G;A	K,(H)(G)
A F,r0+24(FP)
R(T)

TEXT ·Fn8291(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;J$4,H,Y;D	Y,Y;A(O)(Y),Y;J$16,Y,f;D	f,f;A(O)(f),O;J$20,Y,H;C	G,I;C	g,L;C	K,G;C	O,K;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn11836(SB);A 40a,F
C	m+0(FP),O
A	40(O),Y;N	Y,a0;A	F,100a
A	l3+20(FP),H
C	F,K
A	l4+24(FP),G
C	O,F;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13286(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),K;A	100a,H;J$4,H,G;D	G,G;d(K)(G),G;AZ$6,G,a1;D	H,G;A(K)(G),I;W$1,I,L;A	L,(K)(G);P$1,I;n	a1;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),K;Z	K,a1;a0:
R(T)
a1:
R(T)

TEXT ·Fn8394(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$56,L,O;D	O,O;A(I)(O),O;AQ$1,O;n	a0;C	g,H;C$9057933,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:W$24,L,F;D	F,F;D(I)(F),F;J$8,K,H;D	H,H;C$4,G;A	G,(I)(H);D	K,H;C	F,(I)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn8396(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$56,L,O;D	O,O;A(I)(O),O;AQ$1,O;n	a0;C	g,H;C$9057933,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:W$48,L,F;D	F,F;C(I)(F),F;J$8,K,H;D	H,H;C$4,G;A	G,(I)(H);D	K,H;C	F,(I)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn8398(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$56,L,O;D	O,O;A(I)(O),O;AQ$1,O;n	a0;C	g,H;C$9057933,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:W$40,L,F;D	F,F;C(I)(F),F;J$8,K,H;D	H,H;C$4,G;A	G,(I)(H);D	K,H;C	F,(I)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn8409(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$56,L,O;D	O,O;A(I)(O),O;AQ$1,O;n	a0;C	g,H;C$9057933,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:W$64,L,F;D	F,F;C(I)(F),F;J$8,K,H;D	H,H;C$4,G;A	G,(I)(H);D	K,H;C	F,(I)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn8413(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;J$28,H,L;D	L,L;A(I)(L),L;N	L,a1;J$16,H,L;D	L,L;A(I)(L),L;W$56,L,O;D	O,O;A(I)(O),O;AQ$1,O;n	a0;C	g,H;C$9057933,K;C	g,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
R(T)
a0:W$48,L,F;D	F,F;C(I)(F),F;z$65536,F,F;J$8,K,H;D	H,H;q$0,F;C$2,F;C$3,K;t	EQ,F,K,F;A	F,(I)(H)
R(T)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn8460(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),K;J$24,H,G;D	G,G;C	G,72a;A(K)(G),G;J$16,H,I;D	I,I;A(K)(I),K;At	K,K;y$30,K,$1,K;W	K,G,K;AY$4,K,K;J$176,K,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),K
A	40(K),G;N	G,a3;A	F,68a;C	32(K),I;C	I,80a;C	F,H;C$128,G;C	K,F;C	g,K;C F,8a;X(H,K),16a;A G,24a;M Hp1(SB);A	68a,I;J$72,I,L;D	L,L;C$-1,O;C	80a,Y;A	O,(Y)(L);J$128,I,H;A	H,64a
C	m+0(FP),F
A	l0+8(FP),K
C F,8a;X(H,K),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),I
A	40(I),L;N	L,a3;C	32(I),H;A	68a,K;J$152,K,G;D	G,G;A	g,(H)(G);C	72a,G;A(H)(G),G;Z	G,a4
A	l0+8(FP),I
J$19,I,L;D	L,L;d(H)(L),L;AL$1,L,a0;J$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:J$32,I,L;Q	a2;a1:C	·_consts(SB),O;A(H)(O),O;J	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;d(H)(I),I;J$160,K,K;J	G<<4,L,O;P$1,I;n	ab;z$3,G,I;N	I,a9;Q	a5;a3:C	g,F
A F,r0+16(FP)
R(T)
a4:A	64a,F
A F,r0+16(FP)
R(T)
a5:W$1,G,G;z$268435455,G,G;P$3,G;AA	a7;Q	a4;a6:J$64,K,K;C	G,L;a7:J$8,L,G;D	G,G;C(H)(G),G;J$8,K,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	K,I;C	G,(H)(I);J$24,L,G;D	G,G;C(H)(G),G;J$24,K,I;D	I,I;C	G,(H)(I);J$16,L,G;D	G,G;C(H)(G),G;J$16,K,I;D	I,I;C	G,(H)(I);J$40,L,G;D	G,G;C(H)(G),G;J$40,K,I;D	I,I;C	G,(H)(I);J$32,L,G;D	G,G;C(H)(G),G;J$32,K,I;D	I,I;C	G,(H)(I);J$48,L,G;D	G,G;C(H)(G),G;J$48,K,I;D	I,I;C	G,(H)(I);J$56,L,G;D	G,G;C(H)(G),G;J$56,K,I;D	I,I;C	G,(H)(I);J$64,L,G;P	G,O;n	a6;Q	a4;a8:W$1,I,I;a9:J$8,L,Y;D	Y,Y;C(H)(Y),Y;J$8,K,f;D	f,f;C	Y,(H)(f);D	L,Y;C(H)(Y),Y;D	K,f;C	Y,(H)(f);J$16,K,K;J$16,L,L;P$1,I;n	a8;Q	a5;aa:J$16,K,K;C	G,L;ab:J$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;J$8,L,Y;D	Y,Y;A(H)(Y),Y;J$8,K,f;D	f,f;A	Y,(H)(f);J$4,K,f;D	f,f;A	G,(H)(f);D	K,G;A	I,(H)(G);AU$65280,Y;r	ac;D	I,G;A(H)(G),I;J$1,I,I;A	I,(H)(G);ac:J$12,L,G;D	G,G;A(H)(G),G;J$12,K,I;D	I,I;A	G,(H)(I);J$16,L,G;P	G,O;n	aa;Q	a4

TEXT ·Fn8464(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;W	I,G,I;P$65536,I;AH	a0;M Hp6(SB);Q	a4;a0:C	32(F),I;W$32,G,G;A	G,80(F);J$48,H,G;D	G,G;A(I)(G),G;W$88,G,L;D	L,L;A(I)(L),L;W$84,G,G;D	G,G;A(I)(G),G;AY$3,G,G;J	G<<2,G,G;J	L,G,G;D	G,G;A(I)(G),H;J$64,H,G;D	G,G;A(I)(G),G;J$8,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);q	L,G;AA	a3;J	G<<4,I,G;s(G),(G,u);C	Ty2(SB),I;q	I,G;n	a2
C	F,m+0(FP)
C(u),K;M(K)
C	m+0(FP),K
A	40(K),G;Z	G,a1;C	g,F
A F,r0+16(FP)
R(T)
a1:A	80(K),H;J$32,H,H;A	H,80(K)
A F,r0+16(FP)
R(T)
a2:C	G,F;C	I,H;C	Ty1(SB),K;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;Q	a4

TEXT ·Fn849(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),K;C	·_consts+56(SB),G;A(K)(G),H;Z	H,a4
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn14995(SB);A 24a,F
C	m+0(FP),F
A	40(F),K;N	K,a1;C	32(F),K;C	·_consts+56(SB),G;A(K)(G),H;Z	H,a3;J$68,H,G;D	G,G;A(K)(G),K;Z	K,a0;A	H,68a;C	K,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),K;N	K,a1;A	68a,H;a0:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),K
A	40(K),G;Z	G,a2;a1:C	g,F
A F,r0+16(FP)
R(T)
a2:C	32(K),K;a3:C	·_consts+56(SB),H;A	g,(K)(H);a4:C	·_consts+64(SB),H;k	g,(K)(H);C	g,F
A F,r0+16(FP)
R(T)

TEXT ·Fn8680(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),L;N	K,a0;C	g,H;Q	a7;a0:
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	O,l5+28(FP)
J$16,K,Y;D	Y,Y;C	Y,64a;A(L)(Y),L;P$4,L;n	a1;J$20,K,H;C$4,K;C$8879606,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),L
C	32(L),O;Z	F,a6;C	64a,Y;A(O)(Y),O;C	L,F
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	O,L
A	l5+28(FP),O
a1:P$3,L;n	a2;J$20,K,H;C$3,K;C$8578816,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),L
C	32(L),O;Z	F,a5;C	64a,Y;A(O)(Y),O;C	L,F
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	O,L
A	l5+28(FP),O
a2:P$2,L;n	a3;J$20,K,H;C$2,K;C$8746113,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F;Z	F,a4
C	m+0(FP),F
A	l1+12(FP),K
a3:J$20,K,H;C F,8a;A H,16a;M ·gcasmFwdFn37968(SB);A 24a,F
C	m+0(FP),K
C	32(K),L;P$0,F;AB	NE,G;C	K,F
A	l3+20(FP),I
A	l5+28(FP),O
C	G,H
A	l2+16(FP),G
Q	a7;a4:
C	m+0(FP),F
C	32(F),L
A	l2+16(FP),G
A	l3+20(FP),I
A	l5+28(FP),O
C$1,H;Q	a7;a5:C	L,F
A	l2+16(FP),G
A	l3+20(FP),I
C$1,H;C	O,L
A	l5+28(FP),O
Q	a7;a6:C	L,F
A	l2+16(FP),G
A	l3+20(FP),I
C$1,H;C	O,L
A	l5+28(FP),O
a7:J	G,I,Y;D	Y,Y;k	H,(L)(Y);P$2,O;r	a9;W$3,O,L;P$4,L;Ah	a8;P$8,O;r	a9;P$64,O;r	a9;a8:N	H,a9;C	g,H;C$8192,K;C$9043727,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;N	L,aa;a9:C	g,F
A F,r0+32(FP)
R(T)
aa:C	g,F
A F,r0+32(FP)
R(T)

TEXT ·Fn8681(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),L;N	K,a0;C	g,H;Q	a7;a0:
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	O,l5+28(FP)
J$16,K,Y;D	Y,Y;C	Y,64a;A(L)(Y),L;P$4,L;n	a1;J$20,K,H;C$4,K;C$8879606,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),L
C	32(L),O;Z	F,a6;C	64a,Y;A(O)(Y),O;C	L,F
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	O,L
A	l5+28(FP),O
a1:P$3,L;n	a2;J$20,K,H;C$3,K;C$8578816,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),L
C	32(L),O;Z	F,a5;C	64a,Y;A(O)(Y),O;C	L,F
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	O,L
A	l5+28(FP),O
a2:P$2,L;n	a3;J$20,K,H;C$2,K;C$8746113,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F;Z	F,a4
C	m+0(FP),F
A	l1+12(FP),K
a3:J$20,K,H;C F,8a;A H,16a;M ·gcasmFwdFn37968(SB);A 24a,F
C	m+0(FP),K
C	32(K),L;P$0,F;AB	NE,G;C	K,F
A	l3+20(FP),I
A	l5+28(FP),O
C	G,H
A	l2+16(FP),G
Q	a7;a4:
C	m+0(FP),F
C	32(F),L
A	l2+16(FP),G
A	l3+20(FP),I
A	l5+28(FP),O
C$1,H;Q	a7;a5:C	L,F
A	l2+16(FP),G
A	l3+20(FP),I
C$1,H;C	O,L
A	l5+28(FP),O
Q	a7;a6:C	L,F
A	l2+16(FP),G
A	l3+20(FP),I
C$1,H;C	O,L
A	l5+28(FP),O
a7:J	G,I,Y;D	Y,Y;k	H,(L)(Y);P$2,O;r	a9;W$3,O,L;P$4,L;Ah	a8;P$8,O;r	a9;P$64,O;r	a9;a8:Z	H,a9;C	g,H;C$8192,K;C$9043504,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;N	L,aa;a9:C	g,F
A F,r0+32(FP)
R(T)
aa:C	g,F
A F,r0+32(FP)
R(T)

TEXT ·Fn8682(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),L;N	K,a0;C	g,H;Q	a7;a0:
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	O,l5+28(FP)
J$16,K,Y;D	Y,Y;C	Y,64a;A(L)(Y),L;P$4,L;n	a1;J$20,K,H;C$4,K;C$8879606,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),L
C	32(L),O;Z	F,a6;C	64a,Y;A(O)(Y),O;C	L,F
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	O,L
A	l5+28(FP),O
a1:P$3,L;n	a2;J$20,K,H;C$3,K;C$8578816,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),L
C	32(L),O;Z	F,a5;C	64a,Y;A(O)(Y),O;C	L,F
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	O,L
A	l5+28(FP),O
a2:P$2,L;n	a3;J$20,K,H;C$2,K;C$8746113,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F;Z	F,a4
C	m+0(FP),F
A	l1+12(FP),K
a3:J$20,K,H;C F,8a;A H,16a;M ·gcasmFwdFn37968(SB);A 24a,F
C	m+0(FP),K
C	32(K),L;P$0,F;AB	NE,G;C	K,F
A	l3+20(FP),I
A	l5+28(FP),O
C	G,H
A	l2+16(FP),G
Q	a7;a4:
C	m+0(FP),F
C	32(F),L
A	l2+16(FP),G
A	l3+20(FP),I
A	l5+28(FP),O
C$1,H;Q	a7;a5:C	L,F
A	l2+16(FP),G
A	l3+20(FP),I
C$1,H;C	O,L
A	l5+28(FP),O
Q	a7;a6:C	L,F
A	l2+16(FP),G
A	l3+20(FP),I
C$1,H;C	O,L
A	l5+28(FP),O
a7:J	G,I,Y;D	Y,Y;k	H,(L)(Y);P$2,O;r	a9;W$3,O,L;P$4,L;Ah	a8;P$8,O;r	a9;P$64,O;r	a9;a8:N	H,a9;C	g,H;C$8192,K;C$9043686,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;N	L,aa;a9:C	g,F
A F,r0+32(FP)
R(T)
aa:C	g,F
A F,r0+32(FP)
R(T)

TEXT ·Fn8684(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),L;N	K,a0;C	g,H;Q	a7;a0:
A	K,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	O,l5+28(FP)
J$16,K,Y;D	Y,Y;C	Y,64a;A(L)(Y),L;P$4,L;n	a1;J$20,K,H;C$4,K;C$8879606,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),L
C	32(L),O;Z	F,a6;C	64a,Y;A(O)(Y),O;C	L,F
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	O,L
A	l5+28(FP),O
a1:P$3,L;n	a2;J$20,K,H;C$3,K;C$8578816,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F
C	m+0(FP),L
C	32(L),O;Z	F,a5;C	64a,Y;A(O)(Y),O;C	L,F
A	l1+12(FP),K
A	l2+16(FP),G
A	l3+20(FP),I
C	O,L
A	l5+28(FP),O
a2:P$2,L;n	a3;J$20,K,H;C$2,K;C$8746113,G;C	K,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn13678(SB);A 32a,F;Z	F,a4
C	m+0(FP),F
A	l1+12(FP),K
a3:J$20,K,H;C F,8a;A H,16a;M ·gcasmFwdFn37968(SB);A 24a,F
C	m+0(FP),K
C	32(K),L;P$0,F;AB	NE,G;C	K,F
A	l3+20(FP),I
A	l5+28(FP),O
C	G,H
A	l2+16(FP),G
Q	a7;a4:
C	m+0(FP),F
C	32(F),L
A	l2+16(FP),G
A	l3+20(FP),I
A	l5+28(FP),O
C$1,H;Q	a7;a5:C	L,F
A	l2+16(FP),G
A	l3+20(FP),I
C$1,H;C	O,L
A	l5+28(FP),O
Q	a7;a6:C	L,F
A	l2+16(FP),G
A	l3+20(FP),I
C$1,H;C	O,L
A	l5+28(FP),O
a7:J	G,I,Y;D	Y,Y;k	H,(L)(Y);P$2,O;r	a9;W$3,O,L;P$4,L;Ah	a8;P$8,O;r	a9;P$64,O;r	a9;a8:N	H,a9;C	g,H;C$8192,K;C$9043461,G;C	g,I;C F,8a;X(H,K),16a;X(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;N	L,aa;a9:C	g,F
A F,r0+32(FP)
R(T)
aa:C	g,F
A F,r0+32(FP)
R(T)

TEXT ·Fn8757(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
k(F),AC;P$1,O;n	a0;C	g,F;Q	a4;a0:P$4,O;n	a3
C	F,m+0(FP)
C	32(F),G;C	·_consts+248(SB),I;d(G)(I),G;Z	G,a1
A	K,l1+12(FP)
C$28001568,H;C	g,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn8758(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2
A	l1+12(FP),K
a1:J$20,K,H;C$28001584,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn13814(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2;P$0,F;Az	EQ,F
A F,r0+32(FP)
R(T)
a2:C	g,F
A F,r0+32(FP)
R(T)
a3:C$-1,F;a4:
A F,r0+32(FP)
R(T)

TEXT ·Fn9001(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;J$24,H,L;D	L,L;A(I)(L),H;N	H,a0;C	g,K;Q	a3;a0:
C	F,m+0(FP)
C$8940735,K;C$27,G;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F;N	F,a1;C	g,K;Q	a3;a1:
C	m+0(FP),H
C	32(H),H;J$8,F,K;D	K,K;d(H)(K),K;P$6,K;r	a2;C	g,K;Q	a3;a2:D	F,K;A(H)(K),K;J$4,K,G;D	G,G;d(H)(G),G;AZ$6,G,a3;D	K,G;A(H)(G),I;J$1,I,I;A	I,(H)(G);a3:C	K,F
A F,r0+16(FP)
R(T)

TEXT ·Fn9012(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C	32(F),G;C	·_consts+256(SB),I;A(G)(I),G
A	l0+8(FP),H
Z	H,a0;N	G,a3;C$9783828,H;C$19,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn10962(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2
R(T)
a0:N	G,a1;C$9783808,H;C$19,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn10962(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2
R(T)
a1:C$9843598,H;C$1,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn10962(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Z	G,a3;a2:
R(T)
a3:
R(T)

TEXT ·Fn9036(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),G;J$28,H,I;D	I,I;A(G)(I),I;N	I,a1;J$16,H,F;D	F,F;A(G)(F),F;W$56,F,F;D	F,F;A(G)(F),F;N	F,a0;J$8,K,F;D	F,F;C$1,H;A	H,(G)(F)
R(T)
a0:J$8,F,H;D	H,H;A(G)(H),I;J$1,I,I;A	I,(G)(H);J$8,K,H;D	H,H;C$776,I;A	I,(G)(H);D	K,H;J$8,F,F;A	F,(G)(H)
R(T)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Z	H,a2
R(T)
a2:
R(T)

TEXT ·Fn9265(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
C	32(F),I;A	80(F),L;A	L,68a;W$16,L,O;A	O,80(F);J$8,K,Y;D	Y,Y;d(I)(Y),Y;P$7,Y;r	a6;C	·_consts+264(SB),G;A(I)(G),G;N	G,a0;C	g,G;Q	a5;a0:J$12,G,Y;D	Y,Y;A(I)(Y),Y;D	Y,f;d(I)(f),f;P$1,f;r	a2;D	G,G;A(I)(G),G;J$24,G,j;D	j,j;d(I)(j),j;z$252,j,j;P$204,j;n	a1;C	·_consts+280(SB),j;A(I)(j),j;J$16,G,G;D	G,G;A(I)(G),G;J	G<<2,j,G;D	G,G;A(I)(G),Y;D	Y,G;d(I)(G),f;a1:P$1,f;n	a3;a2:J$8,Y,G;D	G,G;A(I)(G),G;J$20,G,G;Q	a5;a3:P$2,f;n	a4;J$8,Y,G;D	G,G;A(I)(G),G;J$20,G,Y;P$0,G;C$8749315,G;t	NE,Y,G,G;Q	a5;a4:C	g,G;a5:D	O,L;A	G,(I)(L);C$8757823,H;C	O,K;C F,8a;X(H,K),16a;M ·gcasmFwdFn13878(SB)
C	m+0(FP),G
A	40(G),I;N	I,a7;Q	a9;a6:C	·_consts+272(SB),L;A(I)(L),L;D	K,O;A(I)(O),K;C	H,G;C	L,H;C F,8a;X(H,K),16a;A G,24a;M ·gcasmFwdFn9263(SB)
C	m+0(FP),I
A	40(I),L;Z	L,a8;a7:
R(T)
a8:C	I,G;a9:A	68a,F;A	F,80(G)
R(T)

TEXT ·Fn9704(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;A	80(F),L;A	L,80a;W$16,L,L;A	L,84a;A	L,80(F);C	·_consts+288(SB),L;A(I)(L),I;C	H,K;C	g,G;C	I,H;C F,8a;X(H,K),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;C	32(I),O;A	80a,Y;W$8,Y,Y;D	Y,Y;C$7,f;A	f,(O)(Y);A	84a,L;D	L,Y;C$23707240,f;A	f,(O)(Y);J$16,F,Y;D	Y,Y;A(O)(Y),H;C	F,K;C$8551057,G;C	I,F;C$6,I;C F,8a;X(H,K),16a;X(G,I),24a;A L,32a;M ·gcasmFwdFn11631(SB)
C	m+0(FP),O
A	40(O),Y;Z	Y,a1;a0:
R(T)
a1:A	80a,F;A	F,80(O)
R(T)

TEXT ·Fn9740(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
A l2+16(FP),G
C	32(F),I;J$4,K,L;D	L,L;A(I)(L),L;D	K,O;A(I)(O),Y;D	G,f;A(I)(f),I;s	56(F),(f,j);W	Y,L,K;q	j,I;AA	a4;J	I<<4,f,I;s(I),(I,u);C	Ty4(SB),L;q	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	O,72a;A	K,68a;C(u),I;C	G,H;M(I)
C	m+0(FP),G
A	40(G),I;N	I,a2;Z	F,a1;C	32(G),I;A	68a,H;Z	H,a0;A	F,64a;C	I,80a;C	72a,L;A(I)(L),K;C	F,I;C	G,F;C	H,L;C	I,H;C	L,G;C F,8a;X(H,K),16a;A G,24a;M Hp11(SB);A	64a,F;A	68a,H;C	80a,I;a0:
A	l0+8(FP),K
J$4,K,G;D	G,G;J	H,F,H;A	H,(I)(G);D	K,H;A	F,(I)(H);C$1,F
A F,r0+24(FP)
R(T)
a1:C	g,F
A F,r0+24(FP)
R(T)
a2:C	g,F
A F,r0+24(FP)
R(T)
a3:C	I,F;C	L,H;C	Ty1(SB),K;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn9893(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;J$12,H,I;D	I,I;A(G)(I),L;P$0,L;Aa	a0;C	I,48a;C	g,K;C	g,L;Q	a2;a0:D	H,K;A(G)(K),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
R(T)
a1:A	44a,O;J$4,O,K
A	l0+8(FP),H
C	I,L;a2:A	K,44a;A	L,40a;D	H,I;A(G)(I),I;J	I,K,I;D	I,I;A(G)(I),G;C	H,K;C	G,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn9926(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;A	40a,I;J$1,I,I;C	48a,L;A(G)(L),O;P	I,O;AW	a1
A	l0+8(FP),H
Q	a0;a3:
R(T)

TEXT ·Fn9895(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),K
k(F),AC;C F,8a;M ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),K;N	K,a3;C	32(H),G
A	l1+12(FP),I
J$8,I,L;D	L,L;C$775,O;A	O,(G)(L);D	I,L;A	F,(G)(L);C	·_consts+296(SB),L;A(G)(L),L;Z	L,a2;D	L,L;A(G)(L),L;Z	L,a2;Q	a1;a0:C	F,H;C	I,L
A	l1+12(FP),I
a1:A	L,52a;D	L,L;A(G)(L),K;C	H,F;C	I,H;C F,8a;X(H,K),16a;M ·gcasmFwdFn11571(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;A	52a,I;J$8,I,I;D	I,I;A(G)(I),I;N	I,a0;a2:
R(T)
a3:
R(T)

TEXT ·Fn9907(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
k(F),AC;AL$31,H,a0;C	g,H;Q	a4;a0:C	32(F),K;C	·_consts+304(SB),G;A(K)(G),G;N	G,a1;C	g,H;Q	a4;a1:J$4,G,I;D	I,I;A(K)(I),I;P	I,H;Af	a2;C	g,H;Q	a4;a2:At	H,H;J	I,H,H;P	H,I;Ag	a3;C	g,H;Q	a4;a3:J$12,G,I;D	I,I;A(K)(I),I;J$8,G,G;D	G,G;A(K)(G),K;AM	K,I,H,H;a4:C	H,F
A F,r0+16(FP)
R(T)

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
DATA ·gcf64_4000000000000000+0(SB)/8,$0x4000000000000000
GLOBL ·gcf64_4000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_412e848000000000+0(SB)/8,$0x412e848000000000
GLOBL ·gcf64_412e848000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb0000000000000+0(SB)/8,$0x3fb0000000000000
GLOBL ·gcf64_3fb0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f90000000000000+0(SB)/8,$0x3f90000000000000
GLOBL ·gcf64_3f90000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf32_43800000+0(SB)/4,$0x43800000
GLOBL ·gcf32_43800000(SB),RODATA|NOPTR,$4
DATA ·gcf32_4f800000+0(SB)/4,$0x4f800000
GLOBL ·gcf32_4f800000(SB),RODATA|NOPTR,$4
TEXT ·Fn13659_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn13659(SB),F
C F,ret+0(FP)
R
