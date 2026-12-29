//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp1 ·gcasmH1
#define Hp19 ·gcasmH19
#define Hp317 ·gcasmH317
#define Hp5 ·gcasmH5
#define Hp57 ·gcasmH57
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

#define A MOVD
#define C MOVW
#define a (RSP)
#define D MOVWU
#define E NO_LOCAL_POINTERS
#define F R0
#define G R1
#define H R3
#define I R2
#define J R4
#define K ADD
#define L R5
#define M CALL
#define N CBNZW
#define O R6
#define P CMPW
#define Q CBZW
#define R R30
#define S RET
#define T JMP
#define U R7
#define V STPW
#define W SUB
#define X R10
#define Y R8
#define Z ZR
#define c MOVBU
#define d R11
#define f R12
#define g R9
#define j MOVB
#define k BNE
#define l CMP
#define n LDP
#define q R26
#define r R14
#define s R13
#define t BEQ
#define u AND
#define v CSEL
#define w BHS
#define y FMOVD
#define z ORR
#define AA R15
#define AB R27
#define AC MOVHU
#define AD HINT
#define AE CMNW
#define AF UBFX
#define AG BGE
#define AH CSET
#define AI MOVH
#define AJ TBZ
#define AK BHI
#define AL LSR
#define AM R16
#define AN TBNZ
#define AO TSTW
#define AP LSL
#define AQ BGT
#define AR FADDD
#define AS RORW
#define AT FMULD
#define AU BLE
#define AV EOR
#define AW BLO
#define AY R17
#define AZ WORD
#define Aa BLS
#define Ac UBFIZ
#define Ad R20
#define Af R21
#define Ag R19
#define Ah BLT
#define Aj FCMPD
#define Ak FSUBD
#define Al MULW
#define Am SBFX
#define An SDIVW
#define Aq CMN
#define Ar MVN
#define As SCVTFWD
#define At FDIVD
#define Au SBFIZ
TEXT ·Fn10048(SB),$48-8
E
A m+0(FP),F
A	32(F),G;A	·_consts+528(SB),I;c(G)(I),I;A	I,H;AJ$2,H,a3;A	·_consts+536(SB),H;c(G)(H),H;AN$0,H,a3;A	·_consts+544(SB),H;C(G)(H),G;P$1,G;k	a0;A$36,G;AO	G,I;AH	NE,G;T	a2;a0:P$4,G;k	a1;A$1,G;T	a2;a1:A	Z,G;a2:Q	G,a3
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn10045(SB)
A	m+0(FP),G
C	40(G),G;N	G,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn10051(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);A	·_consts+536(SB),H;c(J)(H),H;P$1,H;k	a1;A	·_consts+560(SB),H;C(J)(H),H;K$28,H,H;D	H,H;C(J)(H),H;n	56(F),(J,L);l	L,H;w	a8;K	H<<4,J,H;n(H),(H,q);A	Ty0(SB),J;l	J,H;k	a7
C	G,l0+8(FP)
C	I,l1+12(FP)
A(q),H;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a2;AE$1,F;t	a3;A	32(H),J;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
a1:A	·_consts+552(SB),H;C(J)(H),H;n	56(F),(J,L);l	L,H;w	a6;K	H<<4,J,H;n(H),(H,q);A	Ty0(SB),J;l	J,H;k	a5;A(q),H;M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a4;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	Z,F;a4:C	80(H),G;K$32,G,G;C	G,80(H)
C F,r0+16(FP)
S(R)
a5:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn10100(SB),$128-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
j(F),AB;A	I,G;A	H,I;A$2,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn9983(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a1;Q	F,a0;C	F,72a;A	32(L),H;K$8,F,J;D	J,J;C(H)(J),J;N	J,aj;T	a2;a0:A$-1,F
C F,r0+24(FP)
S(R)
a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:A	Z,G;a3:Q	G,ac;K$4,G,J;D	J,J;A	J,104a;C(H)(J),O;Q	O,a4;D	G,U;C(H)(U),U;Q	U,a4;W$1,O,Y;K$1,U,g;P	g,Y;w	a6;a4:C	G,84a;K$8,G,J;D	J,J;A	J,96a;C(H)(J),G;K$1025,O,I;A	L,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn38025(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;A	96a,L;C	F,(J)(L);A	104a,L;C(J)(L),O;K$1025,O,O;C	O,(J)(L);C	84a,O;D	O,U;C(J)(U),U;Q	U,a5;A	O,G;A	H,L;A	J,H;A	F,I;T	a7;a5:D	F,I;j	Z,(J)(I);A	O,G;A	H,L;A	J,H;A	F,I;A	Z,U;T	a7;a6:K$8,G,I;D	I,I;C(H)(I),I;a7:K	U,I,I;D	I,I;A$32,J;j	J,(H)(I);K$8,G,I;D	I,I;A	I,96a;C(H)(I),I;D	G,J;A	J,88a;C(H)(J),O;K	I,O,I;K$1,I,I;D	I,I;j	Z,(H)(I);C(H)(J),I;K$1,I,I;C	I,(H)(J);A	L,F;A$8494788,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,80a
A	m+0(FP),I
A	32(I),H;A	104a,J;C(H)(J),L;Q	L,a8;A	88a,O;C(H)(O),U;Q	U,a8;W$1,L,Y;K	F,U,g;P	g,Y;AW	a8;A	96a,J;C(H)(J),L;T	aa;a8:A	96a,J;C(H)(J),G;K	F,L,H;K$1024,H,H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn38025(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;A	96a,L;C	F,(J)(L);A	104a,O;C(J)(O),U;C	80a,Y;K	Y,U,U;K$1024,U,U;C	U,(J)(O);A	88a,O;C(J)(O),U;Q	U,a9;A	H,I;A	J,H;A	F,L;A	Y,F;A	96a,J;T	aa;a9:D	F,g;j	Z,(J)(g);A	H,I;A	J,H;A	Z,U;A	F,L;A	Y,F;A	96a,J;aa:Q	F,ab;A	H,112a;K	U,L,G;A	F,H;A	I,F;A$8494788,I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	80a,F;A	112a,H;A	96a,J;A	88a,O;ab:C(H)(J),G;C(H)(O),I;K	G,I,G;K	F,G,G;D	G,G;j	Z,(H)(G);C(H)(O),G;K	F,G,G;C	G,(H)(O);C	72a,J;A	H,I;T	af;ac:A	L,F;A$20,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;C	F,76a
A	m+0(FP),I
A	32(I),H;K$4,F,J;D	J,J;A$5,L;C	L,(H)(J);D	F,J;A$8516106,L;C	L,(H)(J);A	I,F;A$8494788,G;A$8,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn9952(SB);C 24a,F
A	m+0(FP),I
A	32(I),I;C	76a,H;K$16,H,J;D	J,J;C	Z,(I)(J);K$12,H,J;D	J,J;C	Z,(I)(J);K$8,H,J;D	J,J;C	F,(I)(J);C	72a,J;K$8,J,L;T	ae;ad:K$12,L,L;ae:D	L,G;C(I)(G),L;N	L,ad;C	H,(I)(G);af:
C	l0+8(FP),G
K$12,G,G;T	ah;ag:K$16,H,G;ah:D	G,G;C(I)(G),H;N	H,ag;C	J,(I)(G);A	Z,F
C F,r0+24(FP)
S(R)
ai:A	J,H;A	L,J
A	m+0(FP),L
aj:C	J,68a;D	J,J;C(H)(J),G;A	L,F;A$8516106,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,ak;C	68a,L;K$12,L,L;D	L,L;C(J)(L),L;N	L,ai;C	72a,F;A	H,L;A	J,H;T	a2;ak:C	68a,O;K$8,O,O;D	O,O;C(J)(O),G;C	72a,F;A	H,L;A	J,H;T	a3

TEXT ·Fn10115(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;D	G,H;A	H,96a;C(I)(H),H;C	H,76a;n	·_consts+568(SB),(H,J);C(I)(H),H;K	H<<2,J,H;D	H,H;C(I)(H),G;C	G,84a;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,72a
A	m+0(FP),F
A$20,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;C	F,92a
A	m+0(FP),I
A	32(I),H;K$4,F,J;D	J,J;A$6,L;C	L,(H)(J);D	F,J;A$8530283,L;C	L,(H)(J);A	I,F;C	84a,G;C	72a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn9952(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;C	92a,J;K$16,J,L;D	L,L;C	Z,(H)(L);K$12,J,L;D	L,L;C	Z,(H)(L);K$8,J,L;D	L,L;C	F,(H)(L);C	76a,L;K$8,L,L;T	a1;a0:K$12,O,L;a1:D	L,L;C(H)(L),O;N	O,a0;C	J,(H)(L);A	96a,J;C(H)(J),J;C	J,68a;n	·_consts+584(SB),(J,L);C(H)(J),J;K	J<<2,L,J;D	J,J;C(H)(J),G;C	G,80a;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,64a
A	m+0(FP),F
A$20,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;C	F,88a
A	m+0(FP),I
A	32(I),H;K$4,F,J;D	J,J;A$6,L;C	L,(H)(J);D	F,J;A$8711517,L;C	L,(H)(J);A	I,F;C	80a,G;C	64a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn9952(SB);C 24a,F
A	m+0(FP),I
A	32(I),I;C	88a,H;K$16,H,J;D	J,J;C	Z,(I)(J);K$12,H,J;D	J,J;C	Z,(I)(J);K$8,H,J;D	J,J;C	F,(I)(J);C	68a,J;K$8,J,J;T	a3;a2:K$12,G,J;a3:D	J,F;C(I)(F),G;N	G,a2;C	H,(I)(F)
S(R)

TEXT ·Fn10122(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;A	·_consts+568(SB),H;A$3,J;C	J,(I)(H);D	G,H;A	H,96a;C(I)(H),H;C	H,76a;A	·_consts+600(SB),H;C(I)(H),G;C	G,84a;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,72a
A	m+0(FP),F
A$20,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;C	F,92a
A	m+0(FP),I
A	32(I),H;K$4,F,J;D	J,J;A$6,L;C	L,(H)(J);D	F,J;A$8530283,L;C	L,(H)(J);A	I,F;C	84a,G;C	72a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn9952(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;C	92a,J;K$16,J,L;D	L,L;C	Z,(H)(L);K$12,J,L;D	L,L;C	Z,(H)(L);K$8,J,L;D	L,L;C	F,(H)(L);C	76a,L;K$8,L,L;T	a1;a0:K$12,O,L;a1:D	L,L;C(H)(L),O;N	O,a0;C	J,(H)(L);A	96a,J;C(H)(J),J;C	J,68a;n	·_consts+584(SB),(J,L);C(H)(J),J;K	J<<2,L,J;D	J,J;C(H)(J),G;C	G,80a;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,64a
A	m+0(FP),F
A$20,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;C	F,88a
A	m+0(FP),I
A	32(I),H;K$4,F,J;D	J,J;A$6,L;C	L,(H)(J);D	F,J;A$8711517,L;C	L,(H)(J);A	I,F;C	80a,G;C	64a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn9952(SB);C 24a,F
A	m+0(FP),I
A	32(I),I;C	88a,H;K$16,H,J;D	J,J;C	Z,(I)(J);K$12,H,J;D	J,J;C	Z,(I)(J);K$8,H,J;D	J,J;C	F,(I)(J);C	68a,J;K$8,J,J;T	a3;a2:K$12,G,J;a3:D	J,F;C(I)(F),G;N	G,a2;C	H,(I)(F)
S(R)

TEXT ·Fn10133(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	I,I;C(H)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l1+12(FP),G
K$4,G,H;D	H,H;C(I)(H),H;K$4,H,J;D	J,J;C(I)(J),J;AN$6,J,a0;D	H,L;C(I)(L),O;W$1,O,U;C	U,(I)(L);P$1,O;k	a0;AN$7,J,a2;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1
C	l1+12(FP),G
a0:A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
S(R)
a1:
S(R)
a2:A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
C	l1+12(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
S(R)

TEXT ·Fn10142(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,H;C	H,80(F);A	·_consts+528(SB),O;c(J)(O),O;AJ$0,O,a1;A	·_consts+608(SB),O;c(J)(O),O;N	O,a0;A$8,G;A$9033789,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13870(SB)
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),F;C	68a,L;A	F,G;A	J,F;A	G,J;a0:A	·_consts+608(SB),G;j	Z,(J)(G);T	a2;a1:D	H,L;A$8690115,O;C	O,(J)(L);A$2,G;A$9565637,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13870(SB)
A	m+0(FP),J
C	40(J),L;N	L,a3;A	J,F;C	68a,L;a2:C	L,80(F)
S(R)
a3:
S(R)

TEXT ·Fn10202(SB),$96-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),I;C	96(F),H;W	H,I,H;P$65536,H;AG	a0;M Hp1(SB);T	a3;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,68a;W$16,I,G;C	G,76a;C	G,80(F);A F,8a;M ·gcasmFwdFn9959(SB);A 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;A	F,I;A	G,F;A	I,G;STP(F,G),8a;M ·gcasmFwdFn9960(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;C	F,72a;A	32(I),J
C	l0+8(FP),L
D	L,L;A	L,80a;C(J)(L),G;C	76a,H;D	H,L;C	F,(J)(L);A	I,F;A$9774181,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn9881(SB)
A	m+0(FP),F
C	40(F),J;N	J,a1;C	72a,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I;A	80a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn9882(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:
S(R)
a2:C	68a,F;C	F,80(I)
S(R)
a3:T	a3

TEXT ·Fn10427(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;D	G,L;A	L,72a;C(J)(L),O;Q	O,a0;K$8,G,U;D	U,U;C(J)(U),U;K$4,G,Y;D	Y,Y;C(J)(Y),Y;W	Y,U,U;P	U,H;AW	a1;a0:
A	F,m+0(FP)
A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn13748(SB)
A	m+0(FP),F
C	40(F),H;N	H,a3;A	32(F),J
C	l0+8(FP),L
K$4,L,U;D	U,U;A	72a,g;C(J)(g),O;C(J)(U),Y;A	L,G
C	l1+12(FP),I
C	l2+16(FP),H
a1:Q	H,a2;C	Y,68a;A	J,80a;K	O,Y,G;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
C	l0+8(FP),G
C	l2+16(FP),H
A	80a,J;C	68a,Y;a2:K$4,G,G;D	G,G;K	Y,H,I;C	I,(J)(G);A$1,F
C F,r0+24(FP)
S(R)
a3:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn10455(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,76a;W$16,L,H;C	H,80(F);K$28,G,O;D	O,O;C(J)(O),G;D	H,O;W$4,L,L;C	L,(J)(O);A$8685424,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;AE$1,F;t	a2;A	32(J),L;C	76a,O;W$4,O,O;D	O,O;A	O,80a;C(L)(O),O;D	O,O;C(L)(O),G;A	·_consts+616(SB),O;C(L)(O),H;A	J,F;A$8401704,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13504(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;Q	F,a2;A	32(J),I;A	80a,H;C(I)(H),H;D	H,H;C(I)(H),G;A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn13501(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:
S(R)
a1:A	I,J;a2:C	76a,F;C	F,80(J)
S(R)

TEXT ·Fn10622(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a8;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$716,G,H;D	H,H;C(J)(H),L;W$1,L,O;C	O,(J)(H);P$1,L;k	a2;K$864,G,H;D	H,H;C(J)(H),L;K$180,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a7;K	J<<4,L,J;n(J),(J,q);A	Ty2(SB),L;l	L,J;k	a6
A	F,m+0(FP)
C	G,l0+8(FP)
A	H,48a;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),H;A	48a,J;C(H)(J),J;K$156,J,J;D	J,J;C(H)(J),H;n	56(I),(J,L);l	L,H;w	a5;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a4;C	F,44a;A(q),H;A	I,F
C	l0+8(FP),G
M(H)
A	m+0(FP),I
C	40(I),H;N	H,a1;A	I,F;C	44a,G;T	a3;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	Z,G;a3:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a4:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;T	a8

TEXT ·Fn10658(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A$176,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;C	F,68a;N	F,a0
A	m+0(FP),J
T	a1;a0:
A	m+0(FP),J
A	32(J),L;W$4,F,O;D	O,O;c(L)(O),L;AO$3,L;t	a1;A	F,G;A	Z,I;A$176,H;A	J,F;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
A	m+0(FP),J
a1:A	J,F;A F,8a;M ·gcasmFwdFn14000(SB);C 16a,F
A	m+0(FP),G
A	32(G),I;C	68a,H;K$12,H,J;D	J,J;C	F,(I)(J);K$20,H,J;K$32,H,L;D	L,L;C	Z,(I)(L);K$24,H,L;D	L,L;A	Z,(I)(L);D	J,J;A$4,L;C	L,(I)(J);K$36,H,J;K$48,H,L;D	L,L;C	Z,(I)(L);K$40,H,L;D	L,L;A	Z,(I)(L);D	J,J;A$8,L;C	L,(I)(J);K$56,H,I;A	G,F;A	I,G;A	Z,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn13253(SB)
A	m+0(FP),F
C	40(F),G;N	G,a2;C	68a,L;K$112,L,G;A	Z,I;A$8225,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn13253(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	32(L),G;C	68a,F;K$172,F,I;D	I,I
C	l0+8(FP),H
C	H,(G)(I);K$168,F,I;D	I,I;A$27829532,H;C	H,(G)(I)
C F,r0+16(FP)
S(R)

TEXT ·Fn10724(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a9;a0:A	32(F),O;W$32,L,L;C	L,80(F);K$4,G,L;D	L,L;C(O)(L),U;K$4,U,U;D	U,U;C(O)(U),O;n	56(F),(U,Y);l	Y,O;w	a8;K	O<<4,U,O;n(O),(O,q);A	Ty4(SB),U;l	U,O;k	a7
A	F,m+0(FP)
C	G,l0+8(FP)
A	L,32a;A(q),L;A	Z,I;A	Z,H;A	Z,J;M(L)
A	m+0(FP),L
C	40(L),O;N	O,a1;P$1,F;t	a3;A	32(L),H;A	32a,J;C(H)(J),J;K$152,J,J;D	J,J;C(H)(J),H;n	56(L),(J,O);l	O,H;w	a6;K	H<<4,J,H;n(H),(F,q);A	Ty0(SB),G;l	G,F;k	a5;A(q),H;A	L,F
C	l0+8(FP),G
A	Z,I;M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:P$1,F;AH	EQ,G;T	a4;a3:A	L,H;A$1,G;a4:C	80(H),I;K$32,I,I;C	I,80(H);A	G,F
C F,r0+16(FP)
S(R)
a5:A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	O,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:AD$0;T	a9

TEXT ·Fn10728(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a8;a0:W$32,H,H;C	H,80(F);N	G,a1;A	F,I;A	Z,G;T	a4;a1:D	G,H;C(L)(H),H;N	H,a2;A	F,I;A	Z,G;T	a4;a2:D	H,H;C(L)(H),G;N	G,a3;A	F,I;A	Z,G;T	a4;a3:K$864,G,H;D	H,H;C(L)(H),H;K$136,H,H;D	H,H;C(L)(H),H;n	56(F),(J,L);l	L,H;w	a7;K	H<<4,J,H;n(H),(H,q);A	Ty2(SB),J;l	J,H;k	a6
A	F,m+0(FP)
A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a5;u$8,F,G;AF$3,G,$29,G;a4:C	80(I),H;K$32,H,H;C	H,80(I);A	G,F
C F,r0+16(FP)
S(R)
a5:A	Z,F
C F,r0+16(FP)
S(R)
a6:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;T	a8

TEXT ·Fn10774(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a8;a0:A	32(F),O;W$32,L,L;C	L,80(F);K$24,G,L;D	L,L;C(O)(L),L;N	L,a1;K$28,G,L;D	L,L;C(O)(L),L;Q	L,a2;a1:D	L,L;C(O)(L),L;N	L,a3;a2:D	J,G;j	Z,(O)(G);A	Z,G;T	a4;a3:n	56(F),(O,U);l	U,L;w	a7;K	L<<4,O,L;n(L),(L,q);A	Ty4(SB),O;l	O,L;k	a6
A	F,m+0(FP)
A(q),L;M(L)
A	m+0(FP),L
C	40(L),O;N	O,a5;A	F,G;A	L,F;a4:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+24(FP)
S(R)
a5:A	Z,F
C F,r0+24(FP)
S(R)
a6:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;T	a8

TEXT ·Fn10791(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a8;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$104,G,H;D	H,H;C(J)(H),H;n	56(F),(J,L);l	L,H;w	a7;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a6
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),H
C	l0+8(FP),J
D	J,L;C(H)(L),G;Q	G,a1;K$864,G,O;D	O,O;C(H)(O),O;K$168,O,O;D	O,O;C(H)(O),H;n	56(F),(O,U);l	U,H;w	a5;K	H<<4,O,H;n(H),(H,q);A	Ty2(SB),O;l	O,H;k	a4;A	L,48a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),H;A	48a,I;C	Z,(H)(I)
C	l0+8(FP),J
a1:K$32,J,I;D	I,I;C(H)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn10549(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:
S(R)
a3:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a4:A	H,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:AD$0;T	a8

TEXT ·Fn10795(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	aa;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$48,G,H;D	H,H;C(J)(H),G;Q	G,a4
A	F,m+0(FP)
A	H,32a;K$8,G,L;D	L,L;C(J)(L),L;K$8,L,L;D	L,L;C(J)(L),L;Q	L,a1;n	56(F),(J,O);l	O,L;w	a9;K	L<<4,J,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a8;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),J;A	32a,H;C(J)(H),G;a1:A	·_consts+624(SB),L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a7;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a6;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:
S(R)
a3:A	32(I),F;A	32a,G;C	Z,(F)(G);T	a5;a4:A	F,I;a5:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a6:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn10805(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;A	32(F),O;P$65536,L;AG	a0;M Hp1(SB);T	aa;a0:W$32,J,J;C	J,80(F);Q	G,a2;D	G,J;C(O)(J),L;K$124,L,L;D	L,L;C(O)(L),L;n	56(F),(O,U);l	U,L;w	a9;K	L<<4,O,L;n(L),(L,q);A	Ty3(SB),O;l	O,L;k	a8
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A	J,32a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),J;A	32a,L;C(J)(L),L;K$68,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a7;K	J<<4,L,J;n(J),(J,q);A	Ty5(SB),G;l	G,J;k	a6;A(q),J
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
M(J)
A	m+0(FP),F
C	40(F),J;N	J,a1;A	32(F),H
C	l0+8(FP),G
K$4,G,J;D	J,J;A	·_consts+632(SB),L;C(H)(L),L;n	56(F),(O,U);c(H)(J),I;l	U,L;w	a5;K	L<<4,O,H;n(H),(H,q);A	Ty6(SB),J;l	J,H;k	a4;A(q),H;M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a3;a1:
S(R)
a2:A	F,H;a3:C	80(H),F;K$32,F,F;C	F,80(H)
S(R)
a4:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a9:M	Tbnd(SB);aa:AD$0;T	aa

TEXT ·Fn10807(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:W$32,H,H;C	H,80(F);N	G,a1;A	F,I;T	a4;a1:D	G,H;C(L)(H),J;K$80,J,J;D	J,J;C(L)(J),J;n	56(F),(L,O);l	O,J;w	a8;K	J<<4,L,J;n(J),(J,q);A	Ty2(SB),L;l	L,J;k	a7
A	F,m+0(FP)
C	G,l0+8(FP)
A	H,64a;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;Q	F,a4;A	32(I),H
C	l0+8(FP),J
K$4,J,J;D	J,J;c(H)(J),H;P$0,H;A$27,H;A$11,J;v	NE,H,J,H;A	F,G;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11207(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),H;A	64a,J;C(H)(J),J;K$84,J,J;D	J,J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a6;K	H<<4,J,H;n(H),(H,q);A	Ty0(SB),G;l	G,H;k	a5;A(q),H
C	l0+8(FP),G
A	Z,I;M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a3;a2:
S(R)
a3:A	H,I;a4:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a5:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:AD$0;T	a9

TEXT ·Fn10928(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
A	32(F),J;K$20,I,G;C	G,68a;K$16,I,L;D	L,L;C(J)(L),H;A	Z,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37982(SB);C 32a,F;Q	F,a0;A$-1,F;T	a3;a0:
A	m+0(FP),F
C	68a,G;A$9836296,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn37992(SB);C 24a,F
A	m+0(FP),H
A	32(H),J
C	l1+12(FP),L
K	F,L,O;K$20,O,O;D	O,U;c(J)(U),U;P$0,U;v	NE,O,Z,O;Q	O,a1;A$-1,F;T	a3;a1:
C	l3+20(FP),O
C	l2+16(FP),U
K	U,O,O;D	O,O;P$0,L;C	68a,L;v	NE,L,Z,L;C	L,(J)(O);A	·_consts+640(SB),L;C(J)(L),J;N	J,a2;A	Z,F;T	a3;a2:n	56(H),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(F,q);A	Ty7(SB),G;l	G,F;k	a5;A(q),G;A	H,F;M(G)
A	m+0(FP),G
C	40(G),G;N	G,a4;A	Z,F;a3:
C F,r0+32(FP)
S(R)
a4:A	Z,F
C F,r0+32(FP)
S(R)
a5:A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn10962(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);A	·_consts+648(SB),H;C(J)(H),H;AN$20,H,a2;AJ$1,H,a1;A	Z,G;T	a3;a1:A	·_consts+656(SB),H;C(J)(H),H;n	56(F),(J,L);l	L,H;w	a6;K	H<<4,J,H;n(H),(H,q);A	Ty0(SB),J;l	J,H;k	a5;A(q),H;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a4;A	F,G;A	H,F;T	a3;a2:
C	I,l1+12(FP)
A F,8a;V(G,I),16a;M ·gcasmFwdFn10963(SB)
A	m+0(FP),H
C	40(H),J;N	J,a4;A	H,F
C	l1+12(FP),G
a3:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn11001(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,76a;W$16,L,H;C	H,80(F);W$8,L,O;D	O,O;A	O,80a;A$1,U;A	U,(J)(O);K$28,G,O;D	O,O;C(J)(O),G;D	H,O;W$8,L,L;C	L,(J)(O);A$9136266,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;AE$1,F;t	a0;A	32(J),F;A	·_consts+648(SB),G;C(F)(G),I;A	80a,H;C(F)(H),H;u$-2,I,I;P$0,H;AH	NE,H;z	H,I,I;C	I,(F)(G);a0:C	76a,F;C	F,80(J)
S(R)
a1:
S(R)

TEXT ·Fn11007(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$8,G,H;D	H,H;c(I)(H),H;P$6,H;k	a0;D	G,H;C(I)(H),H;K$4,H,J;D	J,J;c(I)(J),J;AN$6,J,a2;D	H,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;k	a2;T	a1;a0:P$7,H;k	a2
A	F,m+0(FP)
D	G,H;A	H,48a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn13313(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;A	48a,J;C(I)(J),H;a1:A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB);a2:
S(R)
a3:
S(R)

TEXT ·Fn11094(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$20,G,H;D	H,H;C(I)(H),J;Q	J,a6
A	F,m+0(FP)
C	G,l0+8(FP)
A	H,64a;C	J,52a;D	J,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn11108(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;C	52a,H;K$4,H,J;D	J,J
C	l0+8(FP),L
K$16,L,L;D	L,L;A	L,56a;c(I)(L),O;C(I)(J),G;AJ$1,O,a0;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I;T	a1;a0:A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;a1:A	56a,H;c(I)(H),I;AJ$1,I,a2;C	52a,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),I;T	a5;a2:C	52a,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a3:
S(R)
a4:A	32(I),I;a5:A	64a,F;C	Z,(I)(F);a6:
S(R)

TEXT ·Fn11104(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a8;a0:W$32,H,H;C	H,80(F);Q	G,a4
A	F,m+0(FP)
D	G,H;C(L)(H),H;Q	H,a1;K$12,H,H;D	H,H;C(L)(H),H;Q	H,a1;n	56(F),(J,L);l	L,H;w	a7;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a6
C	G,l0+8(FP)
A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),L
C	l0+8(FP),G
a1:K$16,G,I;D	I,I;c(L)(I),I;AJ$1,I,a2;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),I
T	a5;a2:A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a5;a3:
S(R)
a4:A	F,I;a5:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a6:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn11124(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;C(I)(H),J;W$1,J,L;C	L,(I)(H);P$1,J;k	a4
A	F,m+0(FP)
K$20,G,H;D	H,H;c(I)(H),H;P$1,H;k	a1
C	G,l0+8(FP)
K$12,G,H;D	H,H;K$21,G,J;D	J,J;c(I)(J),J;C(I)(H),I;P$1,J;k	a0;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),G
T	a1;a0:A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I
C	l0+8(FP),G
a1:K$21,G,H;D	H,H;c(I)(H),I;P$1,I;t	a3;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a4;a2:
S(R)
a3:A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
S(R)
a4:
S(R)

TEXT ·Fn11162(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A F,8a;M ·gcasmFwdFn11447(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a4;C	F,68a;A	32(G),J;A	J,80a;K$16,F,J;A	G,F;A	J,G;A	Z,I;A$152,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);C	68a,I;D	I,J
C	l0+8(FP),G
A	80a,L;C	G,(L)(J);K$8,I,J;D	J,J;A$34359738371,O;A	O,(L)(J);K$68,G,J;D	J,J;C(L)(J),J;AJ$31,J,a0;K$56,G,O;D	O,O;C(L)(O),O;T	a2;a0:K$56,G,I;D	I,I;A	I,72a
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn37920(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;A	72a,J;C(H)(J),J;N	F,a1;C	68a,I;A	H,L;A	J,O;T	a2;a1:C	J,64a;A	I,F
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn37921(SB)
A	m+0(FP),F
A	32(F),H;C	68a,I;A	H,L;C	64a,O;a2:AJ$31,O,a3;A	·_consts+664(SB),U;A$8,Y;C	Y,(L)(U);A$-1,O;a3:K$16,I,U;D	U,U;C	Z,(L)(U);K$4,I,U;D	U,U;C	O,(L)(U)
A	m+0(FP),F
A$27830688,G;A	Z,H
C	l1+12(FP),J
A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn11205(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;Q	O,a5;a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:A	32(L),G;K$100,F,I;D	I,I;C(G)(I),H;z$1,H,H;C	H,(G)(I)
C F,r0+16(FP)
S(R)

TEXT ·Fn11227(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),O;W$16,L,U;C	U,80(F);W$8,L,U;D	U,U;A	I,(O)(U);D	G,U;C(O)(U),U;K$32,U,U;D	U,U;C(O)(U),O;Q	O,a3;n	56(F),(U,Y);l	Y,O;w	a6;K	O<<4,U,O;n(O),(O,q);A	Ty4(SB),U;l	U,O;k	a5
A	F,m+0(FP)
C	L,36a;A(q),O;W$8,L,J;A$10,I;A$1,H;M(O)
A	m+0(FP),L
C	40(L),O;N	O,a2;AE$2,F;t	a1;A	F,G;A	L,F;C	36a,L;T	a4;a1:A	L,F;C	36a,L;T	a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:A$-2,G;a4:C	L,80(F);A	G,F
C F,r0+24(FP)
S(R)
a5:A	O,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn11247(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;N	I,a0;A	Z,L;T	a4;a0:
C	G,l0+8(FP)
A	32(F),H;K$8,I,I;D	I,I;C(H)(I),I;C	I,68a;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	68a,G
C	l0+8(FP),I
A	F,H
A	m+0(FP),F
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13251(SB);C 32a,F;N	F,a1
A	m+0(FP),F
A	Z,L;T	a4;a1:
A	m+0(FP),J
A	32(J),L;D	F,O;C(L)(O),G;A	J,F;A$8547686,I;A$16,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13251(SB);C 32a,F;N	F,a2
A	m+0(FP),F
A	Z,L;T	a4;a2:
A	m+0(FP),J
A	32(J),L;K$8,F,O;D	O,O;c(L)(O),O;P$1,O;k	a3;A	J,F;A	Z,L;T	a4;a3:P$6,O;k	a9;D	F,O;C(L)(O),L;A	J,F;a4:N	L,a6;A$28081088,G;A$8785535,I;A$9,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13251(SB);C 32a,F;Q	F,a5
A	m+0(FP),G
A	32(G),G;T	a7;a5:A	Z,G;T	aa;a6:A$28081088,G;A	L,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn13325(SB);C 24a,F;Q	F,a8
A	m+0(FP),I
A	32(I),G;a7:D	F,I;C(G)(I),G;T	aa;a8:A	Z,G;T	aa;a9:A	Z,G;aa:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn11256(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;A	J,80a;C	80(F),J;C	J,76a;W$80,J,L;C	L,80(F);W$68,J,G;A	Z,I;A$68,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
C	l1+12(FP),J
Ac$3,J,$2,J;C	76a,L;W$68,L,O;D	O,O;A	80a,U;j	J,(U)(O);W$72,L,J;D	J,J;A$9,O;C	O,(U)(J);W$72,L,J
A	m+0(FP),F
C	l0+8(FP),G
A$7,I;A	Z,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn11214(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a0;A	Z,F
C F,r0+16(FP)
S(R)
a0:A	32(J),G;C	76a,I;W$8,I,H;D	H,H;C(G)(H),G;C	I,80(J);P$0,F;A$-1,I;v	NE,I,G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn11615(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,O;C	O,80(F);W$8,L,U;D	U,U;P$0,I;A$3,Y;A$2,g;v	NE,Y,g,Y;C	Y,(J)(U);A	·_consts+672(SB),U;C(J)(U),U;K$32,U,U;D	U,U;C(J)(U),U;N	U,a0;A	Z,J;T	a2;a0:K$12,U,U;D	U,U;C(J)(U),U;N	U,a1;A	Z,J;T	a2;a1:K$4,U,U;D	U,U;C(J)(U),J;AF$31,J,$1,J;a2:
A	F,m+0(FP)
A	O,I;A	J,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11612(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a3
S(R)
a3:C	68a,F;C	F,80(J)
S(R)

TEXT ·Fn11616(SB),$80-24
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,O;C	O,80(F);W$8,L,U;D	U,U;A$4,Y;C	Y,(J)(U);D	O,U;A	I,(J)(U);A	·_consts+672(SB),U;C(J)(U),U;K$32,U,U;D	U,U;C(J)(U),U;N	U,a0;A	Z,J;T	a2;a0:K$12,U,U;D	U,U;C(J)(U),U;N	U,a1;A	Z,J;T	a2;a1:K$4,U,U;D	U,U;C(J)(U),J;AF$31,J,$1,J;a2:
A	F,m+0(FP)
A	O,I;A	J,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11612(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a3
S(R)
a3:C	68a,F;C	F,80(J)
S(R)

TEXT ·Fn11617(SB),$80-24
E
A m+0(FP),F
C l0+8(FP),G
y l1+16(FP),F0
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,I;C	I,80(F);W$8,L,O;D	O,O;A$5,U;C	U,(J)(O);D	I,O;y	F0,(J)(O);A	·_consts+672(SB),O;C(J)(O),O;K$32,O,O;D	O,O;C(J)(O),O;N	O,a0;A	Z,J;T	a2;a0:K$12,O,O;D	O,O;C(J)(O),O;N	O,a1;A	Z,J;T	a2;a1:K$4,O,O;D	O,O;C(J)(O),J;AF$31,J,$1,J;a2:
A	F,m+0(FP)
A	J,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11612(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a3
S(R)
a3:C	68a,F;C	F,80(J)
S(R)

TEXT ·Fn11618(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,I;C	I,80(F);W$8,L,O;D	O,O;A$6,U;C	U,(J)(O);A	·_consts+464(SB),O;C(J)(O),O;D	I,U;C	O,(J)(U);A	·_consts+672(SB),O;C(J)(O),O;K$32,O,O;D	O,O;C(J)(O),O;N	O,a0;A	Z,J;T	a2;a0:K$12,O,O;D	O,O;C(J)(O),O;N	O,a1;A	Z,J;T	a2;a1:K$4,O,O;D	O,O;C(J)(O),J;AF$31,J,$1,J;a2:
A	F,m+0(FP)
A	J,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11612(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a3
S(R)
a3:C	68a,F;C	F,80(J)
S(R)

TEXT ·Fn11622(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,O;C	O,80(F);W$8,L,U;D	U,U;A$775,Y;C	Y,(J)(U);D	O,U;C	I,(J)(U);A	·_consts+672(SB),U;C(J)(U),U;K$32,U,U;D	U,U;C(J)(U),U;N	U,a0;A	Z,J;T	a2;a0:K$12,U,U;D	U,U;C(J)(U),U;N	U,a1;A	Z,J;T	a2;a1:K$4,U,U;D	U,U;C(J)(U),J;AF$31,J,$1,J;a2:
A	F,m+0(FP)
A	O,I;A	J,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11612(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a3;A	Z,F
C F,r0+16(FP)
S(R)
a3:C	68a,G;C	G,80(J)
C F,r0+16(FP)
S(R)

TEXT ·Fn11630(SB),$48-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a4;a0:A	32(F),O;W$32,L,L;C	L,80(F);A	·_consts+680(SB),L;K$20,I,U;D	U,U;C(O)(L),Y;C	G,(O)(L);C(O)(U),L;K$24,L,L;D	L,L;C(O)(L),L;n	56(F),(O,U);l	U,L;w	a3;K	L<<4,O,L;n(L),(L,q);A	Ty4(SB),G;l	G,L;k	a2
A	F,m+0(FP)
C	Y,36a;A(q),L;A	I,G;A	H,I;A	J,H;A	Z,J;M(L)
A	m+0(FP),L
C	40(L),O;Q	O,a1
S(R)
a1:A	32(L),F;A	·_consts+680(SB),G;C	36a,I;C	I,(F)(G);C	80(L),F;K$32,F,F;C	F,80(L)
S(R)
a2:A	L,F;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;T	a4

TEXT ·Fn11699(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,J;D	J,J;C(H)(J),J;N	J,a1;K$16,G,F;D	F,F;C(H)(F),F;K$32,F,G;D	G,G;C(H)(G),G;K$36,F,J;D	J,J;C(H)(J),J;K$40,F,F;D	F,F;C(H)(F),F;K$8,I,L;D	L,L;C	F,(H)(L);K$4,I,L;D	L,L;C	J,(H)(L);D	I,I;C	G,(H)(I);AO$65280,F;t	a0;D	G,F;C(H)(F),G;K$1,G,G;C	G,(H)(F);a0:
S(R)
a1:
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a2
S(R)
a2:
S(R)

TEXT ·Fn11721(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,G;D	G,G;C(H)(G),G;Q	G,a0;A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;N	G,a1
S(R)
a0:
C	I,l1+12(FP)
A F,8a;M ·gcasmFwdFn11437(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;Q	I,a2;a1:
S(R)
a2:A	32(G),G;K$16,F,I;D	I,I;A$5,H;C	H,(G)(I);K$8,F,I;D	I,I;A	Z,(G)(I);D	F,I;A$94489280513,H;A	H,(G)(I);K$25,F,I;D	I,I;j	Z,(G)(I)
C	l1+12(FP),I
K$8,I,H;D	H,H;A$262,J;C	J,(G)(H);D	I,I;C	F,(G)(I);A	·_consts+688(SB),I;C(G)(I),I;K$20,F,H;D	H,H;C	I,(G)(H);A	·_consts+696(SB),I;c(G)(I),I;K$24,F,F;D	F,F;j	I,(G)(F)
S(R)

TEXT ·Fn11742(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a0;N	G,a7;T	a2;a0:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;N	G,a1
S(R)
a1:
S(R)
a2:A	Z,G;a3:Q	G,a5;K$4,G,F;D	F,F;C(J)(F),F;D	I,G;C	F,(J)(G);K$4,F,G;D	G,G;c(J)(G),G;AJ$6,G,a4;K$8,I,F;D	F,F;A$6,G;C	G,(J)(F)
S(R)
a4:D	F,F;C(J)(F),G;K$1,G,G;C	G,(J)(F);K$8,I,F;D	F,F;A$262,G;C	G,(J)(F)
S(R)
a5:A	Z,G;A$8548954,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a1
S(R)
a6:A	L,G;a7:K$16,G,L;D	L,L;K$24,G,O;D	O,O;c(J)(O),O;C(J)(L),L;P$8,O;t	aa;N	L,a9;K$12,G,L;D	L,L;C(J)(L),L;Q	L,a8;D	L,O;c(J)(O),O;P$1,O;k	a2;K$12,L,L;D	L,L;C(J)(L),L;N	L,a2;a8:K$32,G,L;D	L,L;C(J)(L),L;N	L,a6;T	a2;a9:A	L,G;T	a3;aa:K$16,L,L;D	L,L;C(J)(L),G;T	a3

TEXT ·Fn11829(SB),$16-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),F;D	G,I;c(F)(I),I;P$2,I;k	a1;K$84,G,I;D	I,I;C(F)(I),I;Q	I,a0;D	I,I;C(F)(I),H;K$1,H,H;C	H,(F)(I);a0:K$72,G,I;D	I,I;C	Z,(F)(I);K$36,G,I;D	I,I;C	Z,(F)(I);a1:K$8,G,G;D	G,G;C(F)(G),G;Q	G,a2;K$4,G,I;D	I,I;c(F)(I),I;AN$6,I,a2;D	G,G;C(F)(G),I;K$1,I,I;C	I,(F)(G);a2:
S(R)

TEXT ·Fn11840(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;Ah	a2
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),L;W$32,J,J;C	J,80(F);A	·_consts+704(SB),J;K$8,G,O;D	O,O;C(L)(J),J;A(L)(O),U;CBNZ	U,a0;C	J,72a;A	O,96a;A F,8a;C G,16a;M ·gcasmFwdFn13772(SB);A 24a,F
A	m+0(FP),F
A	32(F),L;A	96a,I;A(L)(I),U
C	l0+8(FP),G
C	72a,J;a0:K$16,J,O;D	O,O;C(L)(O),O;K$12,J,J;D	J,J;C(L)(J),J;z	U,J,J;K	J<<2,O,J;D	J,J;C(L)(J),J;AE$1,J;t	a1;K	O,J,J;K$24,J,Y;D	Y,Y;C(L)(Y),Y;P	Y,G;t	a9;C	O,76a;A	U,88a;T	aa;a1:A	Z,G;T	a4;a2:M Hp1(SB);a3:AD$0;T	a3;a4:Q	G,a5;D	G,H;C(L)(H),H;K$9,H,J;D	J,J;c(L)(J),O;P$1,O;k	a5;D	H,O;K$4,H,H;D	H,H;C(L)(H),H;n	56(F),(U,Y);C(L)(O),L;l	Y,H;w	a8;K	H<<4,U,H;n(H),(H,q);A	Ty2(SB),O;l	O,H;k	a7;C	G,84a;A	J,96a;A(q),I;A	L,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a6;A	32(I),G;A	96a,H;j	F,(G)(H);A	I,F;C	84a,G;a5:C	80(F),I;K$32,I,I;C	I,80(F);P$0,G;AH	NE,F
C F,r0+16(FP)
S(R)
a6:A	Z,F
C F,r0+16(FP)
S(R)
a7:A	H,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:A	J,G;T	a4;aa:K$16,J,g;D	g,g;A(L)(g),g;l	g,U;k	ab;Q	Y,ab;K$16,Y,g;D	g,g;C(L)(g),H;K$16,G,g;D	g,g;C(L)(g),g;P	H,g;k	ab;C	J,80a;K$20,Y,J;K$20,G,I;A	J,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37983(SB);C 32a,F
A	m+0(FP),J
A	32(J),L;Q	F,ad;A	J,F
C	l0+8(FP),G
C	80a,J;C	76a,O;A	88a,U;ab:K$12,J,J;D	J,J;C(L)(J),J;AE$1,J;t	ac;K	O,J,J;K$24,J,Y;D	Y,Y;C(L)(Y),Y;P	Y,G;k	aa;T	a9;ac:A	Z,G;T	a4;ad:A	J,F;C	80a,J;T	a9

TEXT ·Fn11957(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;A	·_consts+712(SB),J;C(H)(J),H;n	56(I),(J,L);l	L,H;w	a4;K	H<<4,J,J;n(J),(J,q);A	Ty8(SB),G;l	G,J;k	a3;A(q),J
C	l1+12(FP),G
A$1,H;A	F,L;A	I,F;A	L,I;M(J)
A	m+0(FP),J
C	40(J),L;N	L,a0;C	F,68a
C	l0+8(FP),G
A	F,I
C	l2+16(FP),H
A	J,F;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11956(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),I;C	68a,G;K$4,G,H;D	H,H;C(I)(H),H;AN$6,H,a1;D	G,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;k	a1;AN$7,H,a2;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a1;a0:
S(R)
a1:
S(R)
a2:A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
S(R)
a3:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn12029(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a0;A	32(F),I;T	a2;a0:A	Z,F;a1:
C F,r0+16(FP)
S(R)
a2:K$16,G,H;D	H,H;K$24,G,J;D	J,J;c(I)(J),J;C(I)(H),H;P$8,J;t	a5;N	H,a4;K$12,G,H;D	H,H;C(I)(H),H;Q	H,a3;D	H,J;c(I)(J),J;P$1,J;k	a0;K$12,H,H;D	H,H;C(I)(H),H;N	H,a0;a3:K$32,G,G;D	G,G;C(I)(G),G;N	G,a2;T	a0;a4:A	H,F;T	a1;a5:K$16,H,G;D	G,G;C(I)(G),F
C F,r0+16(FP)
S(R)

TEXT ·Fn12374(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,I,J;D	J,J;C(H)(J),J;D	J,L;C(H)(L),L;K$4,J,O;D	O,O;C(H)(O),O;K$12,I,U;D	U,U;C(H)(U),U;K	U,G,G;K$8,J,J;D	J,J;C(H)(J),J;K$8,G,U;D	U,U;C	J,(H)(U);K$4,G,U;D	U,U;C	O,(H)(U);D	G,G;C	L,(H)(G);AO$65280,J;t	a0;D	L,G;C(H)(G),J;K$1,J,J;C	J,(H)(G);a0:K$28,I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn12393(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),O;D	G,U;A	U,80a;C	I,(O)(U);K$8,I,Y;D	Y,Y;C(O)(Y),Y;K	G,Y,g;K$8,g,X;D	X,X;c(O)(X),X;N	X,a0
C	G,l0+8(FP)
C	I,l1+12(FP)
A	G,I;A	Y,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn12090(SB)
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),O
C	l0+8(FP),G
C	l1+12(FP),I
A	80a,U;A$28089048,g;a0:K$32,I,Y;D	Y,Y;C(O)(Y),Y;K	G,Y,H;K$8,H,Y;D	Y,Y;c(O)(Y),X;N	X,a1;A$1,X;C	X,(O)(Y);a1:K$16,G,O;A	I,J;A	G,L;A	O,G;A	g,I;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn12390(SB)
A	m+0(FP),O
C	40(O),U;N	U,a2;A	32(O),G;A	80a,I;C(G)(I),G;K$56,G,F
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn12484(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,I,J;D	J,J;C(H)(J),J;D	J,L;C(H)(L),L;K$4,J,O;D	O,O;C(H)(O),O;K$4,G,G;D	G,G;C(H)(G),G;K$12,I,U;D	U,U;C(H)(U),U;K	U,G,G;K$8,J,J;D	J,J;C(H)(J),J;K$8,G,U;D	U,U;C	J,(H)(U);K$4,G,U;D	U,U;C	O,(H)(U);D	G,G;C	L,(H)(G);AO$65280,J;t	a0;D	L,G;C(H)(G),J;K$1,J,J;C	J,(H)(G);a0:K$28,I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn12535(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;A	J,64a;C	I,(H)(J);K$12,I,J;D	J,J;C(H)(J),J;K	G,J,J;D	J,J;C(H)(J),J;K$4,I,L;D	L,L;C(H)(L),H;K	G,H,I;C	I,60a;A	J,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn13301(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;Q	F,a0;A	32(H),G;T	a5;a0:A	H,F;A F,8a;M ·gcasmFwdFn12079(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A	32(F),I;C	60a,H;K$9,H,J;D	J,J;c(I)(J),J;N	J,a1;A	I,G;T	a5;a1:D	H,H;C(I)(H),J;D	J,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;t	a2;A	I,G;T	a5;a2:C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	32(I),G;a5:A	64a,I;C(G)(I),G;K$28,G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn12554(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a4;a0:A	32(F),L;W$32,J,J;C	J,80(F);D	G,J;C	I,(L)(J);K$16,G,O;D	O,O;C(L)(O),O;K$8,I,U;D	U,U;C(L)(U),U;D	U,U;K$40,G,Y;D	Y,Y;K$16,I,g;D	g,g;K$20,O,X;D	X,X;C(L)(X),X;K$44,X,X;D	X,X;C(L)(X),X;n	56(F),(d,f);C(L)(U),I;C(L)(Y),U;C(L)(g),L;l	f,X;w	a3;K	X<<4,d,Y;n(Y),(Y,q);A	Ty5(SB),G;l	G,Y;k	a2
A	F,m+0(FP)
A	J,32a;A(q),J;K	L,U,H;A	O,G;M(J)
A	m+0(FP),J
C	40(J),L;Q	L,a1;A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(J),G;A	32a,I;C(G)(I),G;C	80(J),I;K$32,I,I;C	I,80(J);K$28,G,F
C F,r0+16(FP)
S(R)
a2:A	Y,F;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;T	a4

TEXT ·Fn12573(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),O;D	G,U;A	U,80a;C	I,(O)(U);K$4,I,U;D	U,U;C(O)(U),U;K$8,I,Y;D	Y,Y;A	Y,72a;C(O)(Y),O;K	G,O,O;A$2,H;A	I,J;A	G,L;A	U,G;A	O,I;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn12572(SB)
A	m+0(FP),F
C	40(F),O;N	O,a0;A	32(F),I;A	72a,H;C(I)(H),H
C	l0+8(FP),J
K	J,H,H;K$9,H,J;D	J,J;c(I)(J),J;Q	J,a2;D	H,H;C(I)(H),J;D	J,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;k	a2;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(I),I;a2:A	80a,G;C(I)(G),G;K$28,G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn12641(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),O;D	G,U;A	U,80a;C	I,(O)(U);K$4,I,U;D	U,U;C(O)(U),U;K$8,I,Y;D	Y,Y;A	Y,72a;C(O)(Y),O;K	G,O,O;A$2,H;A	I,J;A	G,L;A	U,G;A	O,I;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn12640(SB)
A	m+0(FP),F
C	40(F),O;N	O,a0;A	32(F),I;A	72a,H;C(I)(H),H
C	l0+8(FP),J
K	J,H,H;K$9,H,J;D	J,J;c(I)(J),J;Q	J,a2;D	H,H;C(I)(H),J;D	J,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;k	a2;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(I),I;a2:A	80a,G;C(I)(G),G;K$28,G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn12643(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),O;D	G,U;A	U,80a;C	I,(O)(U);K$4,I,U;D	U,U;A	U,72a;C(O)(U),U;K$8,I,Y;D	Y,Y;C(O)(Y),O;K	G,U,U;A$1,H;A	I,J;A	G,L;A	U,G;A	O,I;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn12640(SB)
A	m+0(FP),F
C	40(F),O;N	O,a0;A	32(F),I;A	72a,H;C(I)(H),H
C	l0+8(FP),J
K	J,H,H;K$9,H,J;D	J,J;c(I)(J),J;Q	J,a2;D	H,H;C(I)(H),J;D	J,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;k	a2;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(I),I;a2:A	80a,G;C(I)(G),G;K$28,G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn12717(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),O;D	G,U;A	U,80a;C	I,(O)(U);K$4,I,U;D	U,U;C(O)(U),U;K$8,I,Y;D	Y,Y;A	Y,72a;C(O)(Y),O;K	G,O,O;A$2,H;A	I,J;A	G,L;A	U,G;A	O,I;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn12716(SB)
A	m+0(FP),F
C	40(F),O;N	O,a0;A	32(F),I;A	72a,H;C(I)(H),H
C	l0+8(FP),J
K	J,H,H;K$9,H,J;D	J,J;c(I)(J),J;Q	J,a2;D	H,H;C(I)(H),J;D	J,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;k	a2;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn13802(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(I),I;a2:A	80a,G;C(I)(G),G;K$28,G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn12739(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;D	G,L;C	I,(J)(L);K$40,G,O;D	O,O;C(J)(O),U;K$16,I,Y;D	Y,Y;C(J)(Y),g;K	U,g,U;D	U,U;C(J)(U),U;N	U,a0
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	L,80a;A	O,72a;A	Y,64a;K$8,I,L;D	L,L;C(J)(L),L;D	L,O;C(J)(O),G;K$16,L,L;D	L,L;C(J)(L),L;K$4,I,O;D	O,O;C(J)(O),H;A	L,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn12039(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;A	32(J),J;A	72a,G;C(J)(G),G;A	64a,I;C(J)(I),I;K	G,I,G;D	G,G;C	F,(J)(G)
C	l0+8(FP),G
C	l1+12(FP),I
A	80a,L;A	F,U;a0:K$12,I,I;D	I,I;C(J)(I),I;K	I,G,G;D	G,G;C	U,(J)(G);C(J)(L),G;K$28,G,F
C F,r0+16(FP)
S(R)
a1:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn12949(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,I,J;D	J,J;C(H)(J),J;K	G,J,J;D	J,L;C(H)(L),L;K$4,J,O;D	O,O;C(H)(O),O;K$12,I,U;D	U,U;C(H)(U),U;K	G,U,G;K$8,J,J;D	J,J;C(H)(J),J;K$8,G,U;D	U,U;C	J,(H)(U);K$4,G,U;D	U,U;C	O,(H)(U);D	G,G;C	L,(H)(G);AO$65280,J;t	a0;D	L,G;C(H)(G),J;K$1,J,J;C	J,(H)(G);a0:K$28,I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn1296(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	I,J;c(H)(J),H;P$91,H;k	a0;A	I,G;A$93,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn37989(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;D	F,L;c(J)(L),J;P$93,J;v	EQ,F,Z,J;N	J,a1;A	H,F;a0:A$9844351,G;A F,8a;C G,16a;M ·gcasmFwdFn11471(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),H
C	l0+8(FP),J
D	J,L;C	F,(H)(L);A	I,H
C	l1+12(FP),I
T	a2;a1:C	J,68a
C	l1+12(FP),L
K$1,L,G;W	L,J,J;W$1,J,I;A	H,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn11472(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),J
C	l0+8(FP),L
D	L,O;C	F,(J)(O);C	68a,J;K$1,J,I;a2:A	H,F;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn11471(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a4;a3:
S(R)
a4:A	32(I),G
C	l0+8(FP),I
K$4,I,I;D	I,I;C	F,(G)(I)
S(R)

TEXT ·Fn13044(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),L;C	80(F),O;C	O,76a;W$16,O,U;C	U,80(F);D	G,U;A	U,80a;C	I,(L)(U);K$8,I,U;D	U,U;C(L)(U),U;D	U,U;C(L)(U),U;K$40,G,Y;D	Y,Y;C(L)(Y),Y;K$12,I,g;D	g,g;C(L)(g),L;K$4,G,G;W$4,O,H;K	L,Y,J;A	U,I;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn12109(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a2;A	32(L),G;N	F,a0;A	80a,I;C(G)(I),G;T	a1;a0:K$8,F,I;D	I,I;A$20,H;C	H,(G)(I)
C	l1+12(FP),I
K$28,I,G;a1:C	76a,I;C	I,80(L);A	G,F
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn13143(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,I,J;D	J,J;C(H)(J),J;K	G,J,J;D	J,L;A(H)(L),O;K$12,I,U;D	U,U;C(H)(U),U;K	G,U,G;K$8,G,U;D	U,U;A$4,Y;C	Y,(H)(U);D	G,G;A	O,(H)(G);A(H)(L),G;K$1,G,O;l	O,G;AU	a0;K$8,J,G;D	G,G;A$5,J;C	J,(H)(G);A$4890909195324358656,O;a0:A	O,(H)(L);K$28,I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn13145(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,I,J;D	J,J;C(H)(J),J;K	G,J,J;D	J,L;A(H)(L),O;K$12,I,U;D	U,U;C(H)(U),U;K	G,U,G;K$8,G,U;D	U,U;A$4,Y;C	Y,(H)(U);D	G,G;A	O,(H)(G);A(H)(L),G;W$1,G,O;l	O,G;AQ	a0;K$8,J,G;D	G,G;A$5,J;C	J,(H)(G);A$-4332462841530417152,O;a0:A	O,(H)(L);K$28,I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn13157(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,G,J;D	J,J;C(H)(J),J;K$12,J,L;D	L,L;C(H)(L),L;D	L,L;C(H)(L),L;K$8,I,O;D	O,O;C(H)(O),O;D	L,L;K	O,O,O;K$6,O,O;C	O,O;u$31,O,O;AL	O,L,L;AO$3,L;t	a1
A	F,m+0(FP)
A F,8a;V(G,I),16a;M ·gcasmFwdFn12494(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;Q	H,a0;A	Z,F
C F,r0+16(FP)
S(R)
a0:
C F,r0+16(FP)
S(R)
a1:K$4,I,L;D	L,L;C(H)(L),L;K	L,G,G;D	G,L;A(H)(L),L;K$12,I,O;D	O,O;C(H)(O),O;K	O,J,J;K$8,G,G;D	G,G;C(H)(G),G;K$8,J,O;D	O,O;C	G,(H)(O);D	J,G;A	L,(H)(G);K$28,I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn13182(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$76,G,H;D	H,H;C(J)(H),H;Q	H,a2;D	I,L;K$8,I,O;D	O,O;n	56(F),(U,Y);C(J)(L),G;C(J)(O),J;l	Y,H;w	a5;K	H<<4,U,H;n(H),(H,q);A	Ty0(SB),L;l	L,H;k	a4
A	F,m+0(FP)
C	I,l1+12(FP)
A	O,32a;A(q),H;A	J,I;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a3;N	F,a1;A	H,F;T	a2;a1:A	32(H),G;A	32a,I;C(G)(I),J;K	F,J,J;C	J,(G)(I)
C	l1+12(FP),I
K$4,I,I;D	I,I;C(G)(I),J;K	F,J,F;C	F,(G)(I);A	H,F;a2:C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a3:
S(R)
a4:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;T	a6

TEXT ·Fn13222(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;D	I,L;C(J)(L),L;K$12,I,O;D	O,O;C(J)(O),O;K$68,O,O;D	O,O;C(J)(O),O;P	L,O;t	a1
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A	J,80a;W	O,L,F;A$28,G;Q G,gcasmdivs96;AE$1,G;t gcasmdivs96;An G,F,F;B gcasmdivd96;gcasmdivs96:V(F,G),8a;M Hp57(SB);C 16a,F;gcasmdivd96:C	F,68a
C	l0+8(FP),G
K$52,G,I;D	I,I;A	80a,H;C(H)(I),I;Q	I,a0;K$48,G,I;D	I,I;A	I,72a;C(H)(I),J;C	J,64a
C	l1+12(FP),J
C	J,(H)(I)
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn13220(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),H;A	72a,J;C	64a,L;C	L,(H)(J);C	68a,F;a0:
C	l1+12(FP),G
A	F,I
A	m+0(FP),F
A F,8a;V(G,I),16a;M ·gcasmFwdFn12105(SB)
A	m+0(FP),F
C	40(F),H;N	H,a2
C	l1+12(FP),G
C	68a,I
C	l2+16(FP),H
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn12106(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2;a1:
S(R)
a2:
S(R)

TEXT ·Fn13229(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a2;K$16,G,L;D	L,L;C(J)(L),G;K$64,G,L;D	L,L;c(J)(L),L;N	L,a0;K$48,G,L;D	L,L;C(J)(L),L;Q	L,a0;K$136,G,L;D	L,L;C(J)(L),L;N	L,a0;C	G,68a;A F,8a;C G,16a;M ·gcasmFwdFn13228(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),J;C	68a,L;K$204,L,O;D	O,O;c(J)(O),U;z$4,U,U;j	U,(J)(O);A	L,G;a0:K$204,G,L;D	L,L;c(J)(L),J;AN$2,J,a1;A	Z,G;A$8708624,I;A	Z,H;A F,8a;V(G,I),16a;A H,24a;M ·gcasmFwdFn11970(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3;a1:
S(R)
a2:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn13255(SB),$64-12
E
A m+0(FP),F
j(F),AB;A$56,G;A F,8a;C G,16a;M ·gcasmFwdFn11474(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;Q	F,a0;A	32(I),G;K$48,F,I;D	I,I;A$501,H;C	H,(G)(I);K$40,F,I;D	I,I;A$-9223372036854775808,H;A	H,(G)(I);K$20,F,I;D	I,I;A	Z,(G)(I);K$16,F,I;D	I,I;A$23707240,H;C	H,(G)(I);K$8,F,I;D	I,I;A$-8589934584,H;A	H,(G)(I);D	F,I;A$30064771073,H;A	H,(G)(I);K$28,F,I;D	I,I;A$8,H;A	H,(G)(I);a0:
C F,r0+8(FP)
S(R)
a1:A	Z,F
C F,r0+8(FP)
S(R)

TEXT ·Fn13508(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;Ah	a2
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);D	G,H;C(J)(H),G;K$16,G,H;D	H,H;C(J)(H),H;AN$31,H,a4;A	·_consts+720(SB),L;c(J)(L),L;D	H,O;AN$2,L,a0;n	·_consts+728(SB),(L,U);C(J)(L),L;C(J)(U),U;z	H,U,H;K	H<<2,L,H;D	H,H;C(J)(H),H;AE$1,H;k	aa;A	Z,H;T	a9;a0:A	·_consts+744(SB),L;D(J)(L),L;l	L,O;w	a1;A	·_consts+728(SB),L;C(J)(L),L;K	H<<4,L,H;K$8,H,L;D	L,L;c(J)(L),L;N	L,a9;a1:A	Z,I;T	a5;a2:M Hp1(SB);a3:AD$0;T	a3;a4:A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),I
C	80(I),H;K$32,H,H;C	H,80(I)
S(R)
a5:D	I,H;C(J)(H),H;K$4,H,H;D	H,H;C(J)(H),H;Q	H,a4;n	56(F),(J,L);l	L,H;w	a8;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a7;C	G,52a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a6;C	52a,G;T	a4;a6:
S(R)
a7:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:A	H,I;T	a5;aa:K	L,H,H;K$16,H,U;D	U,U;A(J)(U),U;l	U,O;k	ab;K$24,H,U;D	U,U;C(J)(U),U;Q	U,ac;ab:K$12,H,H;D	H,H;C(J)(H),H;AE$1,H;k	aa;A	Z,H;T	a9;ac:A	H,I;T	a5

TEXT ·Fn13547(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	I,a1;P	G,I;t	a0;A	32(F),H;A	G,F;T	a3;a0:A$1,F;T	a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:
C F,r0+16(FP)
S(R)
a3:K$8,G,G;D	G,G;C(H)(G),G;Q	G,a4;P	G,I;k	a3;a4:Q	G,a6;A$1,F;T	a2;a5:A	G,I;a6:K$8,I,G;D	G,G;C(H)(G),G;P	G,F;t	a7;N	G,a5;a7:P$0,G;AH	NE,F;T	a2

TEXT ·Fn13598(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;A$34359738369,L;A	L,(H)(J);K$16,G,J;D	J,J;A	J,48a;C	I,(H)(J);K$12,G,J;D	J,J;C	Z,(H)(J);K$24,G,J;D	J,J;C	Z,(H)(J);K$280,I,I;D	I,I;C(H)(I),I;K$20,G,J;D	J,J;C	I,(H)(J);A F,8a;C G,16a;M ·gcasmFwdFn13595(SB)
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),F
C	l1+12(FP),G
K$19,G,G;D	G,G;c(F)(G),G;AJ$6,G,a0;A	48a,G;C(F)(G),G;K$24,G,G;D	G,G;C(F)(G),G
C	l0+8(FP),I
K	G<<4,I,G;K$40,G,G;D	G,G;A	Z,(F)(G);a0:
S(R)
a1:
S(R)

TEXT ·Fn13611(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),J;W$32,H,H;C	H,80(F);A	·_consts+752(SB),H;c(J)(H),H;AN$2,H,a3;A	·_consts+760(SB),H;C(J)(H),H;Q	H,a3
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
T	a2;a1:
C	l0+8(FP),G
C	l1+12(FP),I
A	H,L;A	J,H;A	L,J;a2:K$8,H,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty6(SB),L;l	L,J;k	a5;C	H,36a;A(q),H;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),H;C	36a,J;D	J,J;C(H)(J),J;N	J,a1;a3:C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a4:
S(R)
a5:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn13612(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),J;W$32,H,H;C	H,80(F);A	·_consts+752(SB),H;c(J)(H),H;AN$2,H,a3;A	·_consts+768(SB),H;C(J)(H),H;Q	H,a3
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
T	a2;a1:
C	l0+8(FP),G
C	l1+12(FP),I
A	H,L;A	J,H;A	L,J;a2:K$8,H,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty6(SB),L;l	L,J;k	a5;C	H,36a;A(q),H;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),H;C	36a,J;D	J,J;C(H)(J),J;N	J,a1;a3:C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a4:
S(R)
a5:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn13624(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$72,G,H;D	H,H;C(I)(H),J;Q	J,a2;A	H,48a;AJ$0,J,a0;A	·_consts+40(SB),L;C(I)(L),L;K	J,L,J;D	J,J;C(I)(J),I;Q	I,a2;T	a1;a0:A	J,I;a1:
A	F,m+0(FP)
A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn13315(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),F;A	48a,G;C(F)(G),I;AN$0,I,a3;C	Z,(F)(G);a2:
S(R)
a3:A	·_consts+40(SB),G;C(F)(G),G;K	I,G,G;D	G,G;C	Z,(F)(G)
S(R)
a4:
S(R)

TEXT ·Fn13723(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;P	G,I;Aa	a0
A	F,m+0(FP)
A	32(F),J;K	G<<4,H,H;W	G,I,I;T	a2;a0:
S(R)
a1:W$1,I,I;K$16,H,H;a2:K$9,H,L;D	L,L;c(J)(L),L;Q	L,a3;D	H,L;C(J)(L),O;D	O,O;C(J)(O),U;W$1,U,Y;C	Y,(J)(O);P$1,U;k	a3;C	H,52a;C	I,48a;C(J)(L),G;A F,8a;C G,16a;M ·gcasmFwdFn13802(SB)
A	m+0(FP),F
C	40(F),I;N	I,a4;A	32(F),J;C	48a,I;C	52a,H;a3:P$1,I;k	a1;T	a0;a4:
S(R)

TEXT ·Fn13759(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;Q	I,a2;K$4,G,J;D	J,J;C(H)(J),L;P$0,L;AU	a2
C	I,l1+12(FP)
A	J,64a;A	Z,L;T	a1;a0:
C	l0+8(FP),G
C	l1+12(FP),I
A	J,L;A	64a,J;a1:K$12,G,O;D	O,O;D	G,U;n	56(F),(Y,g);C	I,X;C(H)(O),O;C(H)(U),H;l	g,X;w	a6;K	X<<4,Y,U;n(U),(U,q);A	Ty3(SB),Y;l	Y,U;k	a5;C	L,60a;A(q),I;MADDW	H,O,L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a4;A	32(F),H;C	60a,J;K$1,J,J;A	64a,L;C(H)(L),O;P	J,O;AQ	a0
C	l0+8(FP),G
a2:K$12,G,I;D	I,I;C(H)(I),J;Q	J,a3;A	I,64a;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;A	64a,F;C	Z,(H)(F)
C	l0+8(FP),G
a3:K$4,G,F;D	F,F;A	Z,(H)(F)
S(R)
a4:
S(R)
a5:A	U,F;A	Y,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn13767(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),J;C	J,76a;W$144,J,G;C	G,84a;A	32(F),J;A	J,96a;C	G,80(F);A	Z,I;A$144,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
C	l0+8(FP),F
N	F,a0;C	76a,I
A	m+0(FP),H
A$-1,G;T	a6;a0:K$68,F,H;D	H,H;A	96a,J;C(J)(H),H;AJ$31,H,a1;K$56,F,H;D	H,H;C(J)(H),H
A	m+0(FP),I
A	H,J;A	96a,H;T	a2;a1:K$56,F,I;D	I,I;A	I,88a;A	F,G
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn37920(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;A	88a,J;C(H)(J),J;Q	F,a2;C	J,80a;A	I,F
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn37921(SB)
A	m+0(FP),F
A	32(F),H;A	F,I;C	80a,J;a2:AJ$31,J,a3;A	·_consts+664(SB),L;A$8,O;C	O,(H)(L);A$-1,J;a3:A	I,F;A	J,G;C	84a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn14066(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a7;Q	F,a4;C	76a,I;A$-1,G;T	a6;a4:A	32(H),G;C	76a,I;W$120,I,J;D	J,J;C(G)(J),J;u$61440,J,J;P$32768,J;t	a5;A	Z,G;T	a6;a5:W$96,I,J;D	J,J;C(G)(J),G;a6:C	I,80(H);A	G,F
C F,r0+16(FP)
S(R)
a7:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn1379(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,H;C	H,80(F);K$28,G,O;D	O,O;C(J)(O),O;N	O,a1;K$16,G,O;D	O,O;C(J)(O),O;W$16,O,U;D	U,U;C(J)(U),U;N	U,a0;K$16,O,L;D	L,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),L;D	H,O;C	L,(J)(O);A	Z,G;A$9202913,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),L;N	L,a3;T	a2;a0:D	U,I;C(J)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn1773(SB)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	I,J;T	a2;a1:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),I;N	I,a3;A	G,J;a2:C	68a,F;C	F,80(J)
S(R)
a3:
S(R)

TEXT ·Fn13809(SB),$80-8
E
A m+0(FP),F
A	32(F),I;A	·_consts+776(SB),H;C(I)(H),H;N	H,a0
A	F,m+0(FP)
n	·_consts+784(SB),(H,J);C(I)(H),H;C	H,(I)(J);K$1,H,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),J;A	·_consts+776(SB),L;C	F,(J)(L);A	·_consts+784(SB),L;C(J)(L),L;AE$1,L;t	a0;K$1,L,H;A	·_consts+800(SB),L;C(J)(L),J;A	F,G;A	I,F;A	J,I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);a0:
S(R)
a1:
S(R)

TEXT ·Fn13811(SB),$64-8
E
A m+0(FP),F
A	32(F),I;A	Z,G;T	a1;a0:K$1,G,G;a1:A	·_consts+808(SB),H;K	G<<2,H,H;D	H,H;C(I)(H),H;Q	H,a4;C	G,52a;T	a3;a2:A	G,H;a3:K$16,H,J;D	J,J;C(I)(J),I;C	I,48a;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I;C	48a,G;N	G,a2;C	52a,G;a4:A	·_consts+808(SB),H;K	G<<2,H,H;D	H,H;C	Z,(I)(H);P$1023,G;k	a0;A	·_consts+816(SB),F;A	Z,(I)(F)
S(R)

TEXT ·Fn13832(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$8,I,L;D	L,L;c(J)(L),L;P$10,L;k	a0;D	I,O;C(J)(O),O;K$16,O,U;D	U,U;c(J)(U),L;K$8,O,I;a0:
A	F,m+0(FP)
u$255,L,L;P$8,L;k	a3;D	I,L;C(J)(L),L;D	L,O;W$48,G,U;D	U,U;c(J)(U),U;AF$3,O,$32,Y;AN$2,U,a1;W$40,G,U;D	U,U;C(J)(U),U;W$44,G,g;D	g,g;C(J)(g),g;z	O>>3,g,O;K	O<<2,U,O;D	O,O;C(J)(O),O;AE$1,O;k	a8;A	Z,O;T	a7;a1:W$36,G,O;D	O,O;D(J)(O),O;l	Y,O;Aa	a2;AF$3,L,$29,O;W$40,G,U;D	U,U;C(J)(U),U;K	O<<4,U,O;K$8,O,U;D	U,U;c(J)(U),J;N	J,a7;a2:A	Z,I;T	a5;a3:A$8521776,G;A	Z,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn13878(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4
S(R)
a4:
S(R)
a5:Q	I,a6;W$56,G,J;z$1,J,I;A	L,G;A$1,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13817(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4;a6:
S(R)
a7:A	O,I;T	a5;a8:K	U,O,O;K$16,O,g;D	g,g;A(J)(g),g;l	Y,g;k	a9;K$24,O,g;D	g,g;C(J)(g),g;Q	g,aa;a9:K$12,O,O;D	O,O;C(J)(O),O;AE$1,O;k	a8;A	Z,O;T	a7;aa:A	O,I;T	a5

TEXT ·Fn13874(SB),$80-8
E
A m+0(FP),F
A	32(F),L;A	·_consts+824(SB),O;j	Z,(L)(O);A	·_consts+832(SB),O;C(L)(O),O;Q	O,a0
A	F,m+0(FP)
A	·_consts+840(SB),U;C(L)(U),U;T	a2;a0:
S(R)
a1:A	32(F),Y;W$1,L,O;C	68a,g;K$4,g,U;A	Y,L;a2:C	U,68a;C	O,64a;D	U,O;C(L)(O),O;D	O,U;C(L)(U),G;K$8,O,U;D	U,U;C(L)(U),I;K$4,O,U;D	U,U;C(L)(U),H;K$12,O,O;D	O,O;C(L)(O),J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn13865(SB)
A	m+0(FP),F
C	40(F),L;N	L,a3;C	64a,L;P$1,L;k	a1;T	a0;a3:
S(R)

TEXT ·Fn13899(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),I;C	I,64a;W$16,I,I;C	I,68a;C	I,80(F);A$24,G;A F,8a;C G,16a;M ·gcasmFwdFn11413(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a0;A	32(I),L;K$20,F,O;D	O,O;A$49,U;AI	U,(L)(O);K$16,F,O;D	O,O;A$1,U;C	U,(L)(O);K$8,F,O;D	O,O;A	Z,(L)(O);D	F,O;A$644245094401,U;A	U,(L)(O);C	64a,O;W$8,O,O;D	O,O;A$262,U;C	U,(L)(O);C	68a,J;D	J,O;C	F,(L)(O);A	I,F
C	l0+8(FP),G
A$8550424,I;A$14,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn13293(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;Q	O,a1;a0:
S(R)
a1:C	64a,F;C	F,80(L)
S(R)

TEXT ·Fn13921(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;A	·_consts+848(SB),L;C(J)(L),L;K$224,L,O;D	O,O;C(J)(O),O;Q	O,a1;K$60,L,U;D	U,U;C(J)(U),Y;K	Y,I,g;K$228,L,L;D	L,L;C(J)(L),L;P	g,L;v	HI,g,L,L;W	Y,L,H;Q	H,a0;A	J,80a;A	U,72a;C	H,68a;K	O,Y,I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	68a,H;A	80a,J;A	72a,U;a0:C(J)(U),G;K	G,H,G;C	G,(J)(U);T	a2;a1:A	Z,H;a2:A	H,F
C F,r0+16(FP)
S(R)

TEXT ·Fn13927(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;C	80(F),L;W$16,L,O;C	O,80(F);W$4,L,O;D	O,O;C	Z,(J)(O);A	·_consts+856(SB),U;C(J)(U),U;P	U,G;AQ	a3
A	F,m+0(FP)
C	G,l0+8(FP)
C	L,76a;A	O,80a;W$8,L,O;D	O,O;C	H,(J)(O);W$4,L,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13849(SB);C 32a,F
A	m+0(FP),F
C	40(F),J;N	J,a1;A	32(F),H;A	80a,J;C(H)(J),I;N	I,a0;C	76a,L;T	a3;a0:
C	l0+8(FP),G
A F,8a;V(G,I),16a;M ·gcasmFwdFn13926(SB)
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),I;A	80a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:
S(R)
a2:A	I,F;C	76a,L;a3:C	L,80(F)
S(R)

TEXT ·Fn13987(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	I,a0
A	F,m+0(FP)
C	I,l1+12(FP)
A	32(F),L;A	·_consts+864(SB),O;C(L)(O),J;C	J,76a;T	a2;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:C	80a,U;K	F,U,G;A	L,F;C	76a,J;A	O,I;a2:C	I,84a;C	G,80a;P$16384,I;A$16384,L;v	HS,L,I,H;A$1,I;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37951(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a4;Q	F,a3;C	84a,O;W	F,O,O;N	O,a1
C	l1+12(FP),F
C F,r0+16(FP)
S(R)
a3:A	L,F;A F,8a;M ·gcasmFwdFn10920(SB)
A	m+0(FP),G
C	40(G),G;N	G,a4
C	l1+12(FP),G
C	84a,I;W	I,G,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn13991(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;n	·_consts+872(SB),(L,O);A(J)(L),L;A(J)(O),J;W	J,L,J;P	J,I;v	LO,I,J,J;Q	J,a0
A	F,m+0(FP)
C	G,l0+8(FP)
C	J,64a;A	Z,I;T	a2;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	J,F
C	l0+8(FP),G
A	O,J;A	L,I;a2:C	I,68a;K	G,I,L;W	I,J,H;A	Z,G;A	L,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn14034(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;P$0,F;AU	a3;C	68a,L;K	L,F,L;C	64a,O;P	L,O;AK	a1;T	a4;a3:C	68a,L;a4:A	L,F
C F,r0+16(FP)
S(R)
a5:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn14037(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),Y;AN$31,G,a2;A	·_consts+888(SB),g;C(Y)(g),g;P	g,G;AG	a2;A	·_consts+896(SB),g;C(Y)(g),g;Q	g,a2;AP$2,G,X;K	X<<2,X,X;K	g,X,g;D	g,X;C(Y)(X),X;AJ$31,X,a1;K$8,g,g;D	g,g;c(Y)(g),g;P$1,g;t	a0;A	G,X;T	a1;a0:A	·_consts+664(SB),g;A$8,d;C	d,(Y)(g);A$-1,X;a1:A	X,G;a2:AN$31,G,a8
A	F,m+0(FP)
A	·_consts+904(SB),g;C(Y)(g),g;P	g,G;AG	a3;A	·_consts+912(SB),g;C(Y)(g),g;AP$2,G,X;K	X<<1,X,X;K	g,X,g;D	g,X;c(Y)(X),X;P$1,X;t	a6;a3:C	80(F),L;C	L,100a;W$16,L,O;C	O,80(F);W$4,L,O;D	O,O;C	H,(Y)(O);W$8,L,O;D	O,O;C	I,(Y)(O);W$8,L,I;W$12,L,J;A$1,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37750(SB);C 32a,F
A	m+0(FP),L
A	32(L),O;Q	F,a4;A	·_consts+664(SB),G;P$76,F;A$8,I;v	EQ,I,F,I;C	I,(O)(G);C	100a,G;A$-1,I;T	a5;a4:C	100a,G;W$12,G,I;D	I,I;C(O)(I),I;a5:C	G,80(L);A	I,F
C F,r0+24(FP)
S(R)
a6:A	H,J;A	Z,L;A	Z,O;A	Z,U;A	I,H;A	G,I;A	g,G;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;C U,40a;M ·gcasmFwdFn14036(SB);C 48a,F
A	m+0(FP),Y
C	40(Y),Y;Q	Y,a7;A	Z,F
C F,r0+24(FP)
S(R)
a7:
C F,r0+24(FP)
S(R)
a8:A$-1,F
C F,r0+24(FP)
S(R)

TEXT ·Fn14136(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;A$28151224,I;T	a1;a0:A	L,I;a1:D	I,J;C(H)(J),L;K$16,L,O;P	O,G;v	NE,L,Z,O;N	O,a0;N	L,a2;A$28,F;T	a3;a2:
A	F,m+0(FP)
C	L,52a;D	L,O;C(H)(O),O;C	O,(H)(J);K$4,L,J;D	J,J;C(H)(J),I;n	120(F),(H,J);A	432(H),H;A	F,G;A	J,F;M(H);C	F,48a
A	m+0(FP),F
C	52a,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB);C	48a,F;Q	F,a4
A	m+0(FP),G
A	32(G),H;a3:A	·_consts+664(SB),G;C	F,(H)(G)
S(R)
a4:
S(R)

TEXT ·Fn14143(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	J,76a;W$128,J,G;C	G,84a;C	G,80(F);A	Z,I;A$128,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
A	m+0(FP),F
A	Z,G;C	84a,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn14127(SB);C 32a,F
A	m+0(FP),G
C	40(G),J;N	J,a1;n	120(G),(L,F);A	408(L),L
C	l0+8(FP),I
C	l1+12(FP),H
C	l2+16(FP),J
M(L);Q	F,a4;P$27,F;t	a0
A	m+0(FP),G
A	32(G),I;T	a3;a0:C	F,80a
A	m+0(FP),F
C	84a,G;A	Z,I;A$128,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
A	m+0(FP),F
A	Z,G;C	84a,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn14127(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:A	32(J),I;C	80a,F;A	J,G;a3:A	·_consts+664(SB),H;C	F,(I)(H);A$-1,F;T	a5;a4:
A	m+0(FP),G
a5:C	76a,I;C	I,80(G)
C F,r0+24(FP)
S(R)

TEXT ·Fn14178(SB),$80-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
A	32(F),J;D	I,L;C(J)(L),L;N	L,a0;D	G,L;C	Z,(J)(L);K$8,G,L;D	L,L;C	Z,(J)(L);K$4,G,L;D	L,L;C(J)(L),L;P$0,L;AU	a1;AP$2,L,H;Q	H,a1;K$12,G,L;D	L,L;C(J)(L),G;A	Z,I;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);T	a1;a0:
A	F,m+0(FP)
A	L,J;AL$1,H,L;A$-7905747460161236406,O;UMULH	O,L,L;K	L>>3,J,J;A$76695842,L;W	L,J,J;A$76695844,L;Aq	L,J;Aa	a3;A	G,J;A	I,G;A	H,I;A	J,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31619(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;N	F,a2;a1:
S(R)
a2:AE$2,F;t	a4;A	J,F;a3:A F,8a;M ·gcasmFwdFn14151(SB)
A	m+0(FP),G
C	40(G),G;N	G,a5;M Hp1(SB);T	a7;a4:A	J,F;A$9722699,G;A F,8a;C G,16a;M ·gcasmFwdFn14149(SB)
A	m+0(FP),I
C	40(I),I;N	I,a5;M Hp1(SB);T	a6;a5:
S(R)
a6:T	a6;a7:T	a7

TEXT ·Fn1418(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;A	·_consts+48(SB),O;C(L)(O),L;n	56(F),(O,U);l	U,L;w	a4;K	L<<4,O,L;n(L),(L,q);A	Ty2(SB),O;l	O,L;k	a3
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
A(q),I;A$80,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a0;C	F,76a;A	32(I),J;A	J,80a;A	F,G;A$80,H;A	I,F;A	Z,I;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);C	76a,J;K$4,J,J;D	J,J;A$12,L;A	80a,O;C	L,(O)(J)
A	m+0(FP),F
C	l1+12(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn15578(SB);C 24a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;A	32(J),I;C	76a,H;K$8,H,H;D	H,H;C	F,(I)(H);A	J,F
C	l2+16(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn15578(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a0;A	32(I),H;C	76a,J;K$52,J,J;D	J,J;C	F,(H)(J);A	I,F
C	l3+20(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn15578(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:A	Z,F
C F,r0+24(FP)
S(R)
a1:A	32(I),G;C	76a,I;K$56,I,H;D	H,H;C	F,(G)(H)
C	l0+8(FP),F
Q	F,a2;K$20,I,H;D	H,H;C	F,(G)(H);K$32,F,H;D	H,H;C(G)(H),H;K$32,I,J;D	J,J;C	H,(G)(J);a2:A	I,F
C F,r0+24(FP)
S(R)
a3:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn14217(SB),$144-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A	Z,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn37854(SB);C 24a,F;N	F,a0;A	Z,F;T	a4;a0:
A	m+0(FP),H
A	32(H),J;D	F,L;A	L,128a;c(J)(L),O;P$67,O;k	a1;K$1,F,O;D	O,O;c(J)(O),J;N	J,a1;A	Z,F;T	a4;a1:C	F,108a;A	F,G;A$9174115,I;A	H,F;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;Q	F,a3
A	m+0(FP),F
A	32(F),I;A	128a,H;c(I)(H),J;Q	J,a2;C	108a,L;K$1,L,O;A$9370347,G;T	ag;a2:A	Z,G;A$9370347,I;T	a5;a3:A	Z,F;a4:
C F,r0+16(FP)
S(R)
a5:C	I,88a;A F,8a;C G,16a;M ·gcasmFwdFn37838(SB);C 24a,F;C	F,120a
A	m+0(FP),F
A	32(F),I;C	88a,H;D	H,H;c(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn37838(SB);C 24a,F;C	120a,I;P	I,F;t	a7
A	m+0(FP),F
A	32(F),I;A	128a,H;c(I)(H),H;Q	H,a6;C	108a,J;K$1,J,L;A$9367171,G;T	ab;a6:A	Z,G;A$9367171,I;T	a8;a7:A	Z,F;T	a4;a8:C	I,84a;A F,8a;C G,16a;M ·gcasmFwdFn37838(SB);C 24a,F;C	F,112a
A	m+0(FP),F
A	32(F),I;C	84a,H;D	H,H;c(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn37838(SB);C 24a,F;C	112a,I;P	I,F;k	a9;A	Z,F;T	a4;a9:
A	m+0(FP),F
C	108a,G
C	l1+12(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn14213(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;Q	H,a4;A	Z,F
C F,r0+16(FP)
S(R)
aa:K$1,L,L;A	O,G;ab:D	G,O;c(I)(O),O;Q	O,ae;P	O,H;t	ac;C	G,96a;C	O,68a;C	L,72a;C	H,92a;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn37838(SB);C 24a,F;C	F,116a
A	m+0(FP),F
C	68a,G;A F,8a;C G,16a;M ·gcasmFwdFn37838(SB);C 24a,F;C	116a,I;P	I,F;k	ad
A	m+0(FP),F
A	32(F),I;C	96a,G;C	108a,J;C	72a,L;ac:D	L,H;c(I)(H),H;K$1,G,O;N	H,aa;A	Z,G;A	O,I;T	a8;ad:
A	m+0(FP),F
C	92a,G;C	96a,I;T	a8;ae:A	G,I;A	H,G;T	a8;af:K$1,O,O;A	U,G;ag:D	G,U;c(I)(U),U;Q	U,aj;P	U,J;t	ah;C	G,104a;C	U,76a;C	O,80a;C	J,100a;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn37838(SB);C 24a,F;C	F,124a
A	m+0(FP),F
C	76a,G;A F,8a;C G,16a;M ·gcasmFwdFn37838(SB);C 24a,F;C	124a,I;P	I,F;k	ai
A	m+0(FP),F
A	32(F),I;C	104a,G;A	128a,H;C	108a,L;C	80a,O;ah:D	O,J;c(I)(J),J;K$1,G,U;N	J,af;A	Z,G;A	U,I;T	a5;ai:
A	m+0(FP),F
C	100a,G;C	104a,I;T	a5;aj:A	G,I;A	J,G;T	a5

TEXT ·Fn14280(SB),$80-8
E
A m+0(FP),F
A	32(F),L;A	·_consts+864(SB),O;A	·_consts+920(SB),U;C(L)(O),G;C(L)(U),H;Q	H,a0;C	G,68a;A	·_consts+928(SB),O;C(L)(O),L;A$1,I;A	G,J;A	L,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37951(SB);C 32a,F
A	m+0(FP),F
C	40(F),L;N	L,a1;A	32(F),I;A	·_consts+920(SB),H;C	Z,(I)(H);C	68a,G;a0:A F,8a;C G,16a;M ·gcasmFwdFn37926(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H;A	·_consts+104(SB),J;C(H)(J),I;C	I,64a;A$7,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn37942(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a1;C	64a,G;A F,8a;C G,16a;M ·gcasmFwdFn37926(SB);C 24a,F
A	m+0(FP),I
C	40(I),I;N	I,a1
S(R)
a1:
S(R)

TEXT ·Fn14316(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;D	G,L;A	L,80a;C(J)(L),O;N	O,a0;A$4,Y;T	a1;a0:K$16,O,U;D	U,U;C(J)(U),U;K$4,U,Y;K$4,G,g;D	g,g;C(J)(g),g;P	Y,g;AK	a2;a1:
A	F,m+0(FP)
C	Y,76a;A	Y,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13743(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),J;A	80a,F;C(J)(F),O;K$16,O,G;D	G,G;C(J)(G),U
C	l1+12(FP),I
A	F,L;C	76a,Y;a2:K	U,O,F;K$20,F,F;D	F,F;C	I,(J)(F);C(J)(L),F;K$16,F,F;D	F,F;C	Y,(J)(F)
S(R)
a3:
S(R)

TEXT ·Fn14317(SB),$96-24
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
A	32(F),J;D	G,L;A	L,80a;C(J)(L),O;N	O,a0;A$8,Y;T	a1;a0:K$16,O,U;D	U,U;C(J)(U),U;K$8,U,Y;K$4,G,g;D	g,g;C(J)(g),g;P	Y,g;AK	a2;a1:
A	F,m+0(FP)
C	Y,76a;A	Y,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13743(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),J;A	80a,F;C(J)(F),O;K$16,O,G;D	G,G;C(J)(G),U
A	l1+16(FP),I
A	F,L;C	76a,Y;a2:K	U,O,F;K$20,F,F;D	F,F;A	I,(J)(F);C(J)(L),F;K$16,F,F;D	F,F;C	Y,(J)(F)
S(R)
a3:
S(R)

TEXT ·Fn1436(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;N	G,a0;A	Z,J;T	a2;a0:D	G,J;C(H)(J),J;N	J,a1;A	Z,J;T	a2;a1:D	J,J;C(H)(J),J;a2:
A	F,m+0(FP)
Q	J,ad
C	I,l1+12(FP)
K$4,G,L;D	L,L;C(H)(L),L;N	L,a3;A	Z,G;T	ac;a3:K$24,L,L;D	L,L;c(H)(L),L;P$2,L;t	a4;A	Z,G;T	ac;a4:K$32,J,L;D	L,L;C(H)(L),L;N	L,a5;A	Z,G;T	ac;a5:K$4,L,L;D	L,L;C(H)(L),L;P$13,L;t	a6;A	Z,G;T	ac;a6:K$36,J,L;D	L,L;C(H)(L),L;N	L,a7;A	Z,G;T	ac;a7:K$16,L,O;D	O,O;C(H)(O),U;A	·_consts+56(SB),Y;C(H)(Y),Y;P	U,Y;k	a8;A$1,G;T	ac;a8:u$1,U,g;P$0,g;v	EQ,U,Z,U;Q	U,a9;A	Z,G;T	ac;a9:C	J,60a;A	O,64a;C	Y,56a;K$8,L,J;D	J,J;C(H)(J),G;A	Y,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn15581(SB);C 24a,F;N	F,aa
A	m+0(FP),F
C	l1+12(FP),I
C	60a,J;A	Z,G;T	ac;aa:
A	m+0(FP),F
A	32(F),H;A	64a,J;C(H)(J),L;Q	L,ab
C	l1+12(FP),I
C	60a,J;A$1,G;T	ac;ab:C	56a,L;C	L,(H)(J)
C	l1+12(FP),I
C	60a,J;A$1,G;ac:A	G,I;A	J,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn1589(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,ae;A	32(H),G
C	l1+12(FP),I
D	I,H;C	F,(G)(H);K$4,F,H;D	H,H;C(G)(H),H;u$64,H,H;K$8,I,I;D	I,I;P$0,H;A$6,H;A$262,J;v	NE,H,J,H;C	H,(G)(I);A	Z,F
C F,r0+16(FP)
S(R)
ad:A$11,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;Q	H,af;ae:A	Z,F
C F,r0+16(FP)
S(R)
af:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn1439(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),L;N	G,a0;A	Z,O;T	a2;a0:D	G,O;C(L)(O),O;N	O,a1;A	Z,O;T	a2;a1:D	O,O;C(L)(O),O;a2:
A	F,m+0(FP)
Q	O,a4;K$4,G,U;D	U,U;C(L)(U),U;Q	U,a3;K$8,U,U;D	U,U;C(L)(U),Y;AE$1,Y;t	a3;K$1,Y,Y;C	Y,(L)(U);a3:D	I,U;C(L)(U),L;K$20,L,J;A	O,G;A	Z,I;A$8549002,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn1785(SB);C 32a,F
A	m+0(FP),L
C	40(L),L;N	L,a5;P$0,F;CSETM	EQ,F
C F,r0+16(FP)
S(R)
a4:A$11,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a6;a5:A	Z,F
C F,r0+16(FP)
S(R)
a6:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn14428(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a6;a0:
A	F,m+0(FP)
A	32(F),L;W$16,J,H;C	H,80(F);A	·_consts+936(SB),O;C(L)(O),O;Q	O,a1;n	56(F),(H,L);l	L,O;w	a5;K	O<<4,H,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a4;C	J,68a;A(q),H;A	I,G;M(H)
A	m+0(FP),I
C	40(I),H;N	H,a2;C	68a,F;C	F,80(I)
S(R)
a1:D	H,J;C	I,(L)(J);A	·_consts+104(SB),J;C(L)(J),G;A$9740230,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37939(SB);C 32a,F
A	m+0(FP),F
C	40(F),J;N	J,a2;A$2,G;A F,8a;C G,16a;M ·gcasmFwdFn37793(SB)
A	m+0(FP),I
C	40(I),I;N	I,a2;M Hp1(SB);T	a3;a2:
S(R)
a3:T	a3;a4:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn14434(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a4;a0:A	32(F),J;W$32,H,H;C	H,80(F);D	G,H;C(J)(H),L;K$4,G,O;D	O,O;D	L,U;C(J)(U),U;K$8,U,U;D	U,U;C(J)(U),U;n	56(F),(Y,g);C(J)(O),I;l	g,U;w	a3;K	U<<4,Y,J;n(J),(J,q);A	Ty6(SB),U;l	U,J;k	a2
A	F,m+0(FP)
C	G,l0+8(FP)
A	H,48a;A	O,40a;A(q),H;A	L,G;M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a1
S(R)
a1:A	32(H),F;A	40a,G;A	Z,(F)(G)
C	l0+8(FP),G
K$12,G,G;D	G,G;A	Z,(F)(G);A	48a,G;C(F)(G),I;P$0,I;A$27832196,J;v	NE,I,J,I;C	I,(F)(G);C	80(H),F;K$32,F,F;C	F,80(H)
S(R)
a2:A	J,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;T	a4

TEXT ·Fn14444(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;j(H)(J),J;P$127,J;Aa	a0;A	J,F;T	a2;a0:A	·_consts+944(SB),L;K	J<<2,L,L;D	L,L;C(H)(L),L;AN$6,L,a1;A	J,F;T	a2;a1:K$32,J,L;A	J,F;A	L,J;a2:D	I,L;j(H)(L),L;P$127,L;AK	a3;A	·_consts+944(SB),O;K	L<<2,O,O;D	O,O;C(H)(O),O;AJ$6,O,a3;K$32,L,L;a3:P	J,L;t	a5;a4:D	G,G;j(H)(G),G;D	I,I;j(H)(I),I;P	G,I;A$1,G;A$-1,I;v	LT,G,I,F
C F,r0+16(FP)
S(R)
a5:AO$255,F;t	aa;K$1,G,G;D	G,J;j(H)(J),J;P$127,J;Aa	a6;A	J,F;T	a8;a6:A	·_consts+944(SB),L;K	J<<2,L,L;D	L,L;C(H)(L),L;AN$6,L,a7;A	J,F;T	a8;a7:K$32,J,L;A	J,F;A	L,J;a8:K$1,I,I;D	I,L;j(H)(L),L;P$127,L;AK	a9;A	·_consts+944(SB),O;K	L<<2,O,O;D	O,O;C(H)(O),O;AJ$6,O,a9;K$32,L,L;a9:P	J,L;t	a5;T	a4;aa:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn14475(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$68,G,G;D	G,G;C(H)(G),G;K$112,G,J;D	J,J;C(H)(J),J;P$1,J;BMI	a0;K$104,G,G;D	G,G;C(H)(G),G;K$28,I,I;D	I,I;K	J<<4,G,G;C(H)(I),I;W$12,G,G;T	a3;a0:A	Z,F;a1:
C F,r0+16(FP)
S(R)
a2:W$16,G,G;a3:D	G,L;C(H)(L),L;P	I,L;t	a4;W$1,J,J;P$0,J;AQ	a2;A	Z,F;T	a1;a4:A$1,F;T	a1

TEXT ·Fn145(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A F,8a;C G,16a;M ·gcasmFwdFn13540(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),H
C	l0+8(FP),J
W$8,J,L;D	L,L;c(H)(L),L;P$1,L;k	a4;D	F,L;C(H)(L),O;P$2,O;AW	a1;K$4,F,U;D	U,U;c(H)(U),U;AN$6,U,a0;W$1,O,O;C	O,(H)(L);a0:A	F,G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn13279(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),H
C	l0+8(FP),J
K$24,J,L;D	L,L;C	F,(H)(L);a1:C	F,68a;W$16,J,G;A	F,H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn263(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:C	68a,F;a4:
C F,r0+16(FP)
S(R)

TEXT ·Fn14539(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$120,G,L;D	L,L;C(J)(L),L;Q	L,a1
A	F,m+0(FP)
K$264,G,L;D	L,L;C(J)(L),L;Q	L,a0
C	G,l0+8(FP)
C	I,l1+12(FP)
K$32,I,L;D	L,L;C(J)(L),I;A$8430844,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn14674(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;A	32(J),L
C	l1+12(FP),I
K$20,I,O;D	O,O;C(L)(O),O;N	O,a7;T	a3;a0:A$8430844,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn14676(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2;a1:
S(R)
a2:
S(R)
a3:A	Z,G;a4:Q	G,a5;A	G,I;A	F,H;A	J,F
C	l0+8(FP),G
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn14637(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2;T	a6;a5:
C	l0+8(FP),G
A$8549002,H;A	F,L;A	J,F;A	L,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn14630(SB);C 32a,F
A	m+0(FP),L
C	40(L),L;N	L,a2;a6:
S(R)
a7:K$4,O,U;D	U,U;C(L)(U),U;Q	U,a8;D	U,U;C(L)(U),U;P$26,U;t	a9;a8:D	O,O;C(L)(O),O;N	O,a7;T	a3;a9:A	O,G;T	a4

TEXT ·Fn14697(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;Ah	a0;W$32,H,H;C	H,80(F);Q	I,a2
A	F,m+0(FP)
C	G,l0+8(FP)
T	a4;a0:M Hp1(SB);a1:AD$0;T	a1;a2:C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a3:A	H,I;a4:K$44,I,H;D	H,H;C(L)(H),J;P$8,J;k	a5;A$4,J;C	J,(L)(H);T	a6;a5:A$4,J;a6:K$8,I,H;D	H,H;K$12,I,O;D	O,O;C(L)(H),H;C(L)(O),O;Q	O,a7;C	80(F),U;C	96(F),Y;W	Y,U,Y;P$65536,Y;Ah	a8;C	H,52a;W$32,U,U;C	U,80(F);T	ab;a7:N	H,a3;T	a2;a8:M Hp1(SB);a9:AD$0;T	a9;aa:A	U,O;ab:K$44,O,U;D	U,U;C(L)(U),Y;P$8,Y;k	ac;C	J,(L)(U);ac:K$8,O,U;D	U,U;K$12,O,O;D	O,O;C(L)(U),U;C(L)(O),I;Q	I,ad;C	U,48a;A F,8a;V(G,I),16a;M ·Fn14697(SB)
A	m+0(FP),F
A	32(F),L
C	l0+8(FP),G
C	52a,H;A$4,J;C	48a,U;ad:N	U,aa;C	80(F),O;K$32,O,O;C	O,80(F);T	a7

TEXT ·Fn14721(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$8,I,J;D	J,J;C(H)(J),I;A F,8a;V(G,I),16a;M ·gcasmFwdFn14716(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A	32(F),H
C	l1+12(FP),J
K$12,J,J;D	J,J;C(H)(J),I
C	l0+8(FP),G
A F,8a;V(G,I),16a;M ·gcasmFwdFn14716(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A	32(F),H;A	·_consts+952(SB),J
C	l0+8(FP),L
K	L,J,J;D	J,J;C(H)(J),G
C	l1+12(FP),J
K$20,J,O;D	O,O;D	G,U;C(H)(U),U;K$8,U,U;D	U,U;C(H)(U),U;n	56(F),(Y,g);C(H)(O),I;l	g,U;w	a7;K	U<<4,Y,H;n(H),(H,q);A	Ty6(SB),O;l	O,H;k	a6;A(q),H;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a0;A	32(F),H;A	·_consts+952(SB),J
C	l0+8(FP),L
K	L,J,J;D	J,J;C(H)(J),G
C	l1+12(FP),J
K$24,J,O;D	O,O;D	G,U;C(H)(U),U;K$8,U,U;D	U,U;C(H)(U),U;n	56(F),(Y,g);C(H)(O),I;l	g,U;w	a5;K	U<<4,Y,H;n(H),(H,q);A	Ty6(SB),O;l	O,H;k	a4;A(q),H;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a0;A	32(F),H;A	·_consts+952(SB),J
C	l0+8(FP),L
K	L,J,J;D	J,J;C(H)(J),G;D	G,J;C(H)(J),J;K$8,J,J;D	J,J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a3;K	H<<4,J,H;n(H),(H,q);A	Ty6(SB),J;l	J,H;k	a2;A(q),H
C	l1+12(FP),I
M(H)
A	m+0(FP),H
C	40(H),H;Q	H,a1;a0:
S(R)
a1:
S(R)
a2:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);a4:A	H,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:A	H,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);AD$0

TEXT ·Fn14806(SB),$128-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
j(F),AB;W	I,H,Y;N	O,ai;P$8,Y;AW	ah;A	32(F),O;D	U,g;c(O)(g),g;Al	g,L,X;AF$3,X,$29,X;K$8,X,X;W$4,H,H;P	X,Y;AH	HS,Y;P$12,g;AH	LO,X;AO	X,Y;k	a4;u$-2147483647,L,Y;P$1,Y;t	a0;A	L,F;A	I,Y;A	Z,g;A	Z,d;T	a1;a0:K	J,L,Y;W$1,Y,Y;D	Y,Y;c(O)(Y),Y;K	Y<<2,U,Y;K$4,Y,Y;D	Y,Y;C(O)(Y),Y;u$255,Y,g;D	I,X;u$4294967040,Y,d;A$32,f;W	g,f,g;C	g,g;u$31,g,g;AL	g,d,g;C	g,(O)(X);u$255,Y,g;K	g>>3,I,g;W$1,L,X;u$-256,Y,d;u$7,Y,Y;P	H,g;v	HI,H,g,g;A	L,F;A	X,L;A	Y,s;A	I,Y;A	g,I;A	s,g;a1:AO$3,L;t	a2;K	L,J,X;W$1,X,f;D	f,f;c(O)(f),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;W$2,X,X;D	X,X;c(O)(X),X;K	X<<2,U,X;K$4,X,X;D	X,X;C(O)(X),X;D	d,s;A	f,r;u$31,r,r;AL	r,s,s;z	f,s,s;D	s,s;A	X,r;u$31,r,r;AL	r,s,s;u$-256,X,r;z	s,r,d;K	g,f,f;K	X,f,X;u$255,X,f;D	I,s;D	d,r;A$32,AA;W	f,AA,f;C	f,f;u$31,f,f;AL	f,r,f;C	f,(O)(s);u$255,X,f;K	f>>3,I,f;W$2,L,L;u$7,X,g;P	H,f;v	HI,H,f,I;T	a3;a2:A$32,AA;a3:P$0,L;AU	b1;K$4,L,L;T	bc;a4:W$8,g,Y;P$2,Y;AK	a9;u$-2147483647,L,Y;P$1,Y;t	a5;A	L,F;A	I,Y;A	Z,g;A	Z,d;T	a6;a5:K	J,L,Y;W$1,Y,Y;D	Y,Y;c(O)(Y),Y;K	Y<<2,U,Y;K$4,Y,Y;D	Y,Y;C(O)(Y),Y;u$255,Y,g;D	I,X;u$4294967040,Y,d;A$32,f;W	g,f,g;C	g,g;u$31,g,g;AL	g,d,g;C	g,(O)(X);u$255,Y,g;W$1,L,X;u$-256,Y,d;u$7,Y,Y;K	g>>3,I,g;A	L,F;A	X,L;A	Y,s;A	I,Y;A	g,I;A	s,g;a6:AO$3,L;t	a7;K	L,J,X;W$1,X,f;D	f,f;c(O)(f),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;W$2,X,X;D	X,X;c(O)(X),X;K	X<<2,U,X;K$4,X,X;D	X,X;C(O)(X),X;D	d,s;A	f,r;u$31,r,r;AL	r,s,s;z	f,s,s;D	s,s;A	X,r;u$31,r,r;AL	r,s,s;z	X,s,d;K	g,f,f;K	X,f,X;u$255,X,f;D	I,s;D	d,r;A$32,AA;W	f,AA,f;C	f,f;u$31,f,f;AL	f,r,f;C	f,(O)(s);u$255,X,f;W$2,L,L;K	f>>3,I,I;u$7,X,g;T	a8;a7:A$32,AA;a8:P$0,L;AU	b1;K$4,L,L;T	ba;a9:P$11,g;k	ae;u$-2147483647,L,Y;P$1,Y;t	aa;A	L,F;A	I,Y;A	Z,g;A	Z,d;T	ab;aa:K	J,L,Y;W$1,Y,Y;D	Y,Y;c(O)(Y),Y;K	Y<<2,U,Y;K$4,Y,Y;D	Y,Y;C(O)(Y),Y;u$255,Y,g;D	I,X;u$4294967040,Y,d;A$32,f;W	g,f,g;C	g,g;u$31,g,g;AL	g,d,g;C	g,(O)(X);u$255,Y,g;W$1,L,X;u$-256,Y,d;u$7,Y,Y;K	g>>3,I,g;A	L,F;A	X,L;A	Y,s;A	I,Y;A	g,I;A	s,g;ab:AO$3,L;t	ac;K	L,J,X;W$1,X,f;D	f,f;c(O)(f),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;W$2,X,X;D	X,X;c(O)(X),X;K	X<<2,U,X;K$4,X,X;D	X,X;C(O)(X),X;D	d,s;A	f,r;u$31,r,r;AL	r,s,s;z	f,s,s;D	s,s;A	X,r;u$31,r,r;AL	r,s,s;u$-256,X,r;z	s,r,d;K	g,f,f;K	X,f,X;u$255,X,f;D	I,s;D	d,r;A$32,AA;W	f,AA,f;C	f,f;u$31,f,f;AL	f,r,f;C	f,(O)(s);u$255,X,f;W$2,L,L;K	f>>3,I,I;u$7,X,g;T	ad;ac:A$32,AA;ad:P$0,L;AU	b1;K$4,L,L;T	b8;ae:C	L,Y;A$2863311531,g;MUL	g,Y,X;ASR$33,X,X;W	Y->63,X,Y;K	Y<<1,Y,Y;W	Y,L,X;P$0,X;AQ	af;A	L,F;A	I,Y;A	Z,X;A	Z,d;T	ax;af:P$1,X;t	ag;A	L,F;A$2,X;A	Z,d;A	Z,f;T	b6;ag:K	J,L,X;W$1,X,X;D	X,X;c(O)(X),X;K	X<<2,U,X;K$4,X,X;D	X,X;C(O)(X),X;A	X,d;u$31,d,d;A	Z,f;AL	d,f,d;u$-256,X,f;z	f,d,d;T	aw;ah:A	Z,F;T	at;ai:P$17,Y;w	aj;A	Z,F;T	at;aj:P$12,L;w	ak;A	Z,F;T	at;ak:
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
C	L,l4+24(FP)
C	U,l6+32(FP)
K$6,I,G;W$6,Y,I;K$3,L,O;C	O,108a;AF$2,O,$30,O;C	O,104a;A	J,H;A	O,J;A	U,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn14801(SB);C 40a,F;AE$120,F;Aa	al
C	l0+8(FP),G
C	l1+12(FP),I
C	l4+24(FP),L
T	at;al:W$65536,F,O;A$65535,U;AE	U,O;w	am
C	l0+8(FP),G
C	l1+12(FP),I
C	l4+24(FP),L
A	Z,F;T	at;am:C	F,92a;C	108a,O;D	O,O;A	O,112a
A	m+0(FP),U
A	32(U),Y
C	l1+12(FP),g
D	g,X;AI	F,(Y)(X)
C	l3+20(FP),Y
K	O>>2,Y,H;C	H,100a;K	g,F,O;C	O,108a;K$6,O,G
C	l2+16(FP),Y
W	O,Y,O;W$6,O,I;A	U,F;D	104a,J
C	l6+32(FP),L
A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn14801(SB);C 40a,F;AE$120,F;Aa	an
C	l0+8(FP),G
C	l1+12(FP),I
C	l4+24(FP),L
T	at;an:W$65536,F,O;A$65535,U;AE	U,O;w	ao
C	l0+8(FP),G
C	l1+12(FP),I
C	l4+24(FP),L
A	Z,F;T	at;ao:
A	m+0(FP),O
A	32(O),U
C	l1+12(FP),Y
K$2,Y,g;D	g,g;AI	F,(U)(g);C	108a,U;K	U,F,U;C	U,108a;K$6,U,G;C	100a,U;A	112a,g;K	g>>2,U,H;C	H,96a;C	92a,U;K	U,F,U;K	U,Y,U
C	l2+16(FP),Y
W	U,Y,U;W$6,U,I;A	O,F;D	104a,J
C	l6+32(FP),L
A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn14801(SB);C 40a,F;AE$120,F;Aa	ap
C	l0+8(FP),G
C	l1+12(FP),I
C	l4+24(FP),L
T	at;ap:W$65536,F,O;A$65535,U;AE	U,O;w	aq
C	l0+8(FP),G
C	l1+12(FP),I
C	l4+24(FP),L
A	Z,F;T	at;aq:
A	m+0(FP),O
A	32(O),U
C	l1+12(FP),Y
K$4,Y,Y;D	Y,Y;AI	F,(U)(Y);C	108a,U;K	U,F,U;C	U,108a;K$6,U,G
C	l2+16(FP),Y
W	U,Y,U;W$6,U,I;C	96a,U;A	112a,Y;K	Y>>2,U,H;D	104a,U;W	U<<2,U,U
C	l4+24(FP),Y
K	Y,U,J;A	O,F
C	l6+32(FP),L
A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn14801(SB);C 40a,F;AE$120,F;Aa	ar
C	l0+8(FP),G
C	l1+12(FP),I
C	l4+24(FP),L
T	at;ar:W$65536,F,G;A$65535,I;AE	I,G;w	as
C	l0+8(FP),G
C	l1+12(FP),I
C	l4+24(FP),L
A	Z,F;T	at;as:C	108a,G;K	G,F,G
C	l1+12(FP),I
W	I,G,G;K$6,G,G
C	l4+24(FP),L
A	G,F
C	l0+8(FP),G
at:AE$120,F;AK	av;Q	F,au;K	I,F,I;W	G,I,G;W$1,L,I;P	G,I;v	HI,G,Z,F;T	av;au:A	Z,F
C F,r0+40(FP)
S(R)
av:
C F,r0+40(FP)
S(R)
aw:u$255,X,f;D	I,s;D	d,r;A$32,AA;W	f,AA,f;C	f,f;u$31,f,f;AL	f,r,f;C	f,(O)(s);K	Y,L,Y;u$255,X,f;W	L,Y,Y;u$7,X,X;K	f>>3,I,f;A	L,F;A	Y,L;A	I,Y;A	f,I;ax:C	L,f;MUL	g,f,g;ASR$34,g,g;W	f->63,g,g;K	g,g,g;K	g<<1,g,g;P	g,L;t	ay;K	L,J,g;W$1,g,f;D	f,f;c(O)(f),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;W$2,g,s;D	s,s;c(O)(s),s;K	s<<2,U,s;K$4,s,s;D	s,s;C(O)(s),s;W$3,g,g;D	g,g;c(O)(g),g;K	g<<2,U,g;K$4,g,g;D	g,g;C(O)(g),g;D	d,r;A	f,AA;u$31,AA,AA;AL	AA,r,r;z	f,r,r;D	r,r;A	s,AA;u$31,AA,AA;AL	AA,r,r;z	s,r,r;D	r,r;A	g,AA;u$31,AA,AA;AL	AA,r,r;z	g,r,d;K	X,f,f;K	s,f,f;K	g,f,g;u$255,g,f;D	I,s;D	d,r;A$32,AA;W	f,AA,f;C	f,f;u$31,f,f;AL	f,r,f;C	f,(O)(s);u$255,g,f;W$3,L,L;K	f>>3,I,I;u$7,g,X;T	az;ay:A$32,AA;az:P$0,L;AU	b0;W$6,L,L;T	b4;b0:A	X,g;b1:A$2147483647,J;W	J,g,J;u$15,J,L;D	I,U;AF$1,d,$31,g;z$-2147483648,g,g;D	g,g;W	L,AA,L;C	L,L;u$31,L,L;AL	L,g,L;C	L,(O)(U);u$15,J,L;K	L>>3,I,I;P	H,I;v	HI,H,I,I;P	H,I;AW	b2;A	Y,I;A	F,L;A	Z,F;T	at;b2:AO$7,J;AH	NE,H;W	Y,H,H;K	I,H,H;A	Y,I;A	F,L;A	H,F;T	at;b3:W$6,L,L;A	d,X;A	g,d;b4:K	L,J,g;K$5,g,f;D	f,f;c(O)(f),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;K$4,g,s;D	s,s;c(O)(s),s;K	s<<2,U,s;K$4,s,s;D	s,s;C(O)(s),s;K$3,g,r;D	r,r;c(O)(r),r;K	r<<2,U,r;K$4,r,r;D	r,r;C(O)(r),r;D	d,d;A	f,AM;u$31,AM,AM;AL	AM,d,d;z	f,d,d;D	d,d;A	s,AM;u$31,AM,AM;AL	AM,d,d;z	s,d,d;D	d,d;A	r,AM;u$31,AM,AM;AL	AM,d,d;z	r,d,d;K	X,f,X;K	s,X,X;K	r,X,X;u$255,X,f;D	I,s;D	d,d;W	f,AA,f;C	f,f;u$31,f,f;AL	f,d,f;C	f,(O)(s);u$255,X,f;K	f>>3,I,I;K$2,g,f;D	f,f;c(O)(f),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;K$1,g,s;D	s,s;c(O)(s),s;K	s<<2,U,s;K$4,s,s;D	s,s;C(O)(s),s;D	g,g;c(O)(g),g;K	g<<2,U,g;K$4,g,g;D	g,g;C(O)(g),g;K	f,s,r;K	r,g,r;D	f,f;A	s,AM;u$31,AM,AM;AL	AM,f,f;z	f,s,f;D	f,f;A	g,s;u$31,s,s;AL	s,f,f;C	r,s;u$31,s,s;AL	s,d,d;z	f,d,d;z	g,d,g;u$7,X,X;K	X,r,X;u$255,X,d;D	I,f;D	g,s;W	d,AA,d;C	d,d;u$31,d,d;AL	d,s,d;C	d,(O)(f);u$7,X,d;u$255,X,X;K	X>>3,I,I;K$6,L,X;P$6,X;AK	b3;A	g,J;A	d,g;A	J,d;T	b1;b5:W$2,L,L;W$2,X,X;b6:K	L,J,s;W$2,s,r;D	r,r;c(O)(r),r;K	r<<2,U,r;K$4,r,r;D	r,r;C(O)(r),r;W$1,s,s;D	s,s;c(O)(s),s;K	s<<2,U,s;K$4,s,s;D	s,s;C(O)(s),s;K	d,s,d;K	r,d,d;u$-256,r,AA;u$-256,s,AM;D	f,f;u$31,s,s;AL	s,f,f;z	AM,f,f;D	f,f;A	r,s;u$31,s,s;AL	s,f,f;z	AA,f,f;P$2,X;k	b5;A	F,L;A	d,X;A	f,d;T	aw;b7:A	d,g;A	X,d;b8:K	L,J,X;W$5,X,f;D	f,f;c(O)(f),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;W$6,X,s;D	s,s;c(O)(s),s;K	s<<2,U,s;K$4,s,s;D	s,s;C(O)(s),s;D	d,d;A	f,r;u$31,r,r;AL	r,d,d;z	f,d,d;D	d,d;A	s,r;u$31,r,r;AL	r,d,d;u$-256,s,r;z	d,r,d;K	g,f,g;K	s,g,g;u$255,g,f;D	I,s;W	f,AA,f;C	f,f;u$31,f,f;u$255,g,r;K	r>>3,I,I;W$7,X,r;D	r,r;W$8,X,X;D	X,X;D	d,d;AL	f,d,f;C	f,(O)(s);c(O)(r),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;c(O)(X),X;K	X<<2,U,X;K$4,X,X;D	X,X;C(O)(X),X;K	f,X,s;D	f,f;A	X,r;u$31,r,r;AL	r,f,f;u$-256,X,X;z	f,X,X;C	s,f;u$31,f,f;AL	f,d,d;z	d,X,X;u$7,g,g;K	s,g,g;u$255,g,d;D	I,f;D	X,s;W	d,AA,d;C	d,d;u$31,d,d;AL	d,s,d;C	d,(O)(f);u$7,g,d;u$255,g,g;K	g>>3,I,I;W$4,L,L;P$4,L;AK	b7;A	d,g;A	X,d;T	b1;b9:A	d,g;A	X,d;ba:K	L,J,X;W$5,X,f;D	f,f;c(O)(f),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;W$6,X,s;D	s,s;c(O)(s),s;K	s<<2,U,s;K$4,s,s;D	s,s;C(O)(s),s;D	d,d;A	f,r;u$31,r,r;AL	r,d,d;z	f,d,d;D	d,d;A	s,r;u$31,r,r;AL	r,d,d;z	s,d,d;K	g,f,g;K	s,g,g;u$255,g,f;D	I,s;W	f,AA,f;C	f,f;u$31,f,f;u$255,g,r;K	r>>3,I,I;W$7,X,r;D	r,r;W$8,X,X;D	X,X;D	d,d;AL	f,d,f;C	f,(O)(s);c(O)(r),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;c(O)(X),X;K	X<<2,U,X;K$4,X,X;D	X,X;C(O)(X),X;K	f,X,s;D	f,f;A	X,r;u$31,r,r;AL	r,f,f;C	s,r;u$31,r,r;AL	r,d,d;z	f,d,d;z	X,d,X;u$7,g,g;K	s,g,g;u$255,g,d;D	I,f;D	X,s;W	d,AA,d;C	d,d;u$31,d,d;AL	d,s,d;C	d,(O)(f);u$7,g,d;u$255,g,g;K	g>>3,I,I;W$4,L,L;P$4,L;AK	b9;A	d,g;A	X,d;T	b1;bb:A	X,d;bc:K	L,J,X;W$5,X,f;D	f,f;c(O)(f),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;W$6,X,s;D	s,s;c(O)(s),s;K	s<<2,U,s;K$4,s,s;D	s,s;C(O)(s),s;D	d,d;A	f,r;u$31,r,r;AL	r,d,d;z	f,d,d;D	d,d;A	s,r;u$31,r,r;AL	r,d,d;u$-256,s,r;z	d,r,d;K	g,f,g;K	s,g,g;u$255,g,f;D	I,s;W	f,AA,f;C	f,f;u$31,f,f;u$255,g,r;K	r>>3,I,I;W$7,X,r;D	r,r;W$8,X,X;D	X,X;D	d,d;AL	f,d,f;C	f,(O)(s);c(O)(r),f;K	f<<2,U,f;K$4,f,f;D	f,f;C(O)(f),f;c(O)(X),X;K	X<<2,U,X;K$4,X,X;D	X,X;C(O)(X),X;K	f,X,s;D	f,f;A	X,r;u$31,r,r;AL	r,f,f;u$-256,X,X;z	f,X,X;C	s,f;u$31,f,f;AL	f,d,d;z	d,X,X;u$7,g,g;K	s,g,g;u$255,g,d;D	X,f;W	d,AA,d;C	d,d;u$31,d,d;AL	d,f,d;u$255,g,f;u$7,g,g;W$4,L,L;P	H,I;v	HI,H,I,I;D	I,s;C	d,(O)(s);K	f>>3,I,I;P	H,I;v	HI,H,I,I;P$4,L;AK	bb;A	X,d;T	b1

TEXT ·Fn1501(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;N	G,a0;A	Z,J;T	a2;a0:D	G,J;C(H)(J),J;N	J,a1;A	Z,J;T	a2;a1:D	J,J;C(H)(J),J;a2:
A	F,m+0(FP)
Q	J,a4
C	I,l1+12(FP)
K$4,G,L;D	L,L;C(H)(L),L;Q	L,a3;K$8,L,L;D	L,L;C(H)(L),O;AE$1,O;t	a3;K$1,O,O;C	O,(H)(L);a3:C	J,68a;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn1784(SB)
A	m+0(FP),F
C	40(F),I;N	I,a5;A	32(F),J
C	l1+12(FP),L
D	L,L;C(J)(L),L;K$16,L,O;D	O,O;C(J)(O),H;K$20,L,I;C	68a,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn15428(SB)
A	m+0(FP),J
C	40(J),J;N	J,a5;A	Z,F
C F,r0+16(FP)
S(R)
a4:A$11,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a6;a5:A	Z,F
C F,r0+16(FP)
S(R)
a6:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn15033(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;N	G,a0;A	Z,F;T	a5;a0:A	32(F),J;K$16,G,L;D	L,L;C(J)(L),L;A$31153,O;P	O,L;t	a1;A	Z,F;T	a5;a1:
C	I,l1+12(FP)
C	H,l2+16(FP)
K$104,G,L;D	L,L;C(J)(L),L;Q	L,a2;K$56,G,L;D	L,L;C(J)(L),J;N	J,a2;A	Z,F;T	a5;a2:
A	F,m+0(FP)
C	G,l0+8(FP)
A	Z,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn15027(SB)
A	m+0(FP),F
C	40(F),J;N	J,a4
C	l2+16(FP),G
AJ$31,G,a3
C	l0+8(FP),G
A$-3,I;A$8481895,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn15027(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4;A	Z,F
C F,r0+24(FP)
S(R)
a3:
C	l1+12(FP),I
A	G,H
C	l0+8(FP),G
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn15034(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn15056(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;C	80(F),L;W$16,L,H;C	H,80(F);W$12,L,L;D	L,L;A$9364353,O;C	O,(J)(L);D	H,L;C	G,(J)(L);A	·_consts+104(SB),L;C(J)(L),G;C	G,68a;A$9841369,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37939(SB);C 32a,F
A	m+0(FP),F
C	40(F),J;N	J,a1
C	l0+8(FP),L
P$1007,L;k	a0;A$9839298,G;A$1056,I;A$1,H;C	68a,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37951(SB);C 32a,F
A	m+0(FP),F
C	40(F),L;N	L,a1;a0:A$3,G;A F,8a;C G,16a;M ·gcasmFwdFn37793(SB)
A	m+0(FP),I
C	40(I),I;N	I,a1;M Hp1(SB);T	a2;a1:
S(R)
a2:T	a2

TEXT ·Fn15072(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;N	G,a0;A	Z,U;T	a3;a0:A	32(F),H;K$20,G,J;D	J,J;c(H)(J),J;AO$7,J;t	a1;A	Z,U;T	a3;a1:D	G,J;C(H)(J),L;K$4,G,O;D	O,O;C(H)(O),U;P	L,U;t	a2
A	F,m+0(FP)
C	G,l0+8(FP)
A	J,80a;A	O,72a;K$8,G,J;D	J,J;C(H)(J),I;A	L,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn15577(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a4;A	32(H),J;A	·_consts+960(SB),L;C(J)(L),L;n	56(H),(O,U);A	72a,Y;C(J)(Y),G;l	U,L;w	a6;K	L<<4,O,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a5;C	F,68a;A(q),I;A	H,F;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H
C	l0+8(FP),G
A	80a,J;C	68a,U;a2:K$8,G,G;D	G,G;A	Z,(H)(G);A	Z,(H)(J);a3:A	U,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn15088(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a3;A	32(F),H;D	G,J;K$12,G,L;D	L,L;C(H)(L),L;C(H)(J),O;P$3,L;k	a2;K$16,G,L;D	L,L;C(H)(L),U;P	O,U;t	a2
A	F,m+0(FP)
C	G,l0+8(FP)
A	J,80a;A	L,72a;K$4,G,J;D	J,J;C(H)(J),I;A	O,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn15577(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a0;A	32(H),J;A	·_consts+960(SB),L;C(J)(L),L;n	56(H),(O,U);A	72a,Y;C(J)(Y),G;l	U,L;w	a5;K	L<<4,O,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a4;C	F,68a;A(q),I;A	H,F;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(I),H
C	l0+8(FP),G
A	80a,J;C	68a,O;a2:K$8,G,I;D	I,I;C	Z,(H)(I);K$16,G,G;D	G,G;C	Z,(H)(G);A	Z,(H)(J);A	O,F
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);AD$0

TEXT ·Fn15098(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	I,a0;A	32(F),H;T	a2;a0:A$-1,F;a1:
C F,r0+16(FP)
S(R)
a2:Q	G,a4;K$16,G,J;D	J,J;C(H)(J),J;N	J,a6;a3:K$20,G,G;D	G,G;C(H)(G),G;N	G,a2;T	a5;a4:A$-1,F;T	a1;a5:A	Z,F;T	a1;a6:K$20,J,L;P	L,I;AW	a7;K$4,J,L;D	L,L;C(H)(L),L;P	L,I;Aa	a8;a7:D	J,J;C(H)(J),J;N	J,a6;T	a3;a8:A$1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn15108(SB),$16-12
E
A m+0(FP),F
A	32(F),G;n	·_consts+968(SB),(I,H);C(G)(I),I;C(G)(H),J;AV	I,J,J;A$-957401248,L;Al	I,L,L;A$-1640531525,O;Al	I,O,O;D	O,O;z	O>>27,L,L;K	L<<2,L,F;AS$19,J,L;AS$6,I,I;AV	J<<9,I,I;AV	J,I,I;C	L,(G)(H);A	·_consts+968(SB),H;C	I,(G)(H)
C F,r0+8(FP)
S(R)

TEXT ·Fn1513(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;N	G,a0;A	Z,J;T	a2;a0:D	G,J;C(H)(J),J;N	J,a1;A	Z,J;T	a2;a1:D	J,J;C(H)(J),J;a2:
A	F,m+0(FP)
Q	J,aa
C	G,l0+8(FP)
C	I,l1+12(FP)
C	J,84a;K$32,J,L;D	L,L;K$8,J,O;D	O,O;C(H)(O),O;C(H)(L),L;Q	L,a6;C	O,76a;K$44,L,U;D	U,U;C(H)(U),U;Q	U,a4;K$48,U,U;D	U,U;C(H)(U),U;Q	U,a4;C	L,80a;A	U,G;A	O,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn15177(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,a3;A	H,I;T	a7;a3:A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
C	80a,L;C	76a,O;A	J,H;C	84a,J;a4:K$40,L,U;D	U,U;C(H)(U),U;P$1,U;t	a6;K$48,L,L;D	L,L;C(H)(L),L;Q	L,a6;K$48,L,L;D	L,L;C(H)(L),H;Q	H,a6;A	H,G;A	O,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn15177(SB);C 24a,F;Q	F,a5
A	m+0(FP),L
A	32(L),J;A	L,I;T	a7;a5:
A	m+0(FP),F
C	76a,O;a6:A	O,G;A F,8a;C G,16a;M ·gcasmFwdFn15111(SB);C 24a,F
A	m+0(FP),I
A	32(I),J;a7:C	84a,L;K$16,L,O;D	O,O;C	F,(J)(O);K$12,L,O;D	O,O;C	F,(J)(O);Q	F,a8;K$40,F,O;D	O,O;C(J)(O),O;T	a9;a8:A	Z,O;a9:K$40,L,L;D	L,L;C	O,(J)(L);A	F,G
C	l0+8(FP),H
A	I,F
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn1768(SB)
A	m+0(FP),J
C	40(J),J;N	J,ab;A	Z,F
C F,r0+16(FP)
S(R)
aa:A$11,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;Q	H,ac;ab:A	Z,F
C F,r0+16(FP)
S(R)
ac:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn15178(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C	80(F),L;W$16,L,O;A	32(F),U;C	O,80(F);Q	G,a2;Q	I,a1;K$4,G,O;D	O,O;C(U)(O),O;Q	O,a0;K$16,G,Y;D	Y,Y;C(U)(Y),Y;D	I,g;c(U)(g),g;A$15104,X;AV	Y,X,X;AS$17,Y,Y;Q	g,a6;A	Z,d;T	a5;a0:A	Z,G;T	a3;a1:A	Z,G;T	a3;a2:A	Z,G;a3:C	L,80(F);A	G,F
C F,r0+24(FP)
S(R)
a4:K$1,d,d;A	X,f;A	g,X;A	f,g;a5:K	g,X,g;K	g<<3,g,g;K	Y,g,Y;K	d,I,X;K$1,X,X;D	X,X;c(U)(X),X;AS$25,Y,Y;K	Y<<2,Y,Y;N	X,a4;A	g,X;a6:K	X<<3,X,g;K	Y,g,Y;AS$25,Y,Y;K	Y<<2,Y,Y;Q	H,a9;D	H,X;c(U)(X),X;Q	X,a9;A	Z,d;T	a8;a7:K$1,d,d;a8:K	X,g,g;K	g<<3,g,g;K	Y,g,Y;K	d,H,X;K$1,X,X;D	X,X;c(U)(X),X;AS$25,Y,Y;K	Y<<2,Y,Y;N	X,a7;a9:K	g<<3,g,g;K	Y,g,Y;AS$25,Y,Y;K	Y<<2,Y,Y;Q	J,ac;D	J,X;c(U)(X),X;Q	X,ac;A	Z,d;T	ab;aa:K$1,d,d;ab:K	X,g,g;K	g<<3,g,g;K	Y,g,Y;K	d,J,X;K$1,X,X;D	X,X;c(U)(X),X;AS$25,Y,Y;K	Y<<2,Y,Y;N	X,aa;ac:AV	Y,g,g;D	G,X;C(U)(X),X;W$1,O,O;AS$18,Y,d;K	g,d,g;AV	Y,g,Y;AS$6,g,d;K	Y,d,Y;AV	g,Y,g;AS$27,Y,d;K	g,d,g;AV	Y,g,Y;AS$8,g,g;K	Y,g,Y;u	Y,O,g;AP$2,g,d;K	d<<2,d,d;K	X,d,d;D	d,f;W$4,L,s;C(U)(f),f;Q	f,ad
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
C	L,68a;C	Y,84a;C	s,80a;C	X,76a;C	O,60a;C	g,72a;A	Z,r;T	ah;ad:D	s,G;C	Z,(U)(G);ae:W$4,L,G;D	G,G;C(U)(G),G;N	G,af;A	Z,G;T	a3;af:K$16,d,I;D	I,I;C(U)(I),G;T	a3;ag:A	AA,f;ah:z$-2147483648,Y,AA;P	AA,f;k	aq;C	d,64a;C	r,56a;K$4,d,f;D	f,f;K$12,G,AA;D	AA,AA;C(U)(f),f;C(U)(AA),AA;Q	AA,ai;P	f,I;k	ai;K$8,d,AA;D	AA,AA;C(U)(AA),AA;P	AA,H;k	ai;K$12,d,AA;D	AA,AA;C(U)(AA),AA;P	AA,J;t	ax;ai:A	f,G;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,aj;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	68a,L;C	60a,O;C	84a,Y;C	72a,g;C	76a,X;C	64a,d;C	80a,s;C	56a,r;A	J,U
C	l3+20(FP),J
T	aq;aj:C	64a,L;K$8,L,O;D	O,O;C(J)(O),G
C	l2+16(FP),F
Q	F,ak;N	G,al;ak:z	G,F,O;Q	O,am;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	60a,O;C	84a,Y;C	72a,g;C	76a,X;A	L,d;C	80a,s;C	56a,r;A	J,U
C	l3+20(FP),J
C	68a,L;T	aq;al:A	F,I;A	H,F;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;N	F,ap
C	l2+16(FP),F
C	64a,L;am:K$12,L,O;D	O,O;C(J)(O),G
C	l3+20(FP),I
Q	I,an;N	G,ao;an:z	G,I,O;Q	O,at;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	60a,O;C	84a,Y;C	72a,g;C	76a,X;A	L,d;C	80a,s;C	56a,r;A	J,U
C	l3+20(FP),J
C	68a,L;T	aq;ao:A	H,F;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,au;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	68a,L;C	60a,O;C	84a,Y;C	72a,g;C	76a,X;C	64a,d;C	80a,s;C	56a,r;A	J,U
C	l3+20(FP),J
T	aq;ap:A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	68a,L;C	60a,O;C	84a,Y;C	72a,g;C	76a,X;C	64a,d;C	80a,s;C	56a,r;A	J,U
C	l3+20(FP),J
aq:K	r,g,f;K$1,f,AA;AO	O,AA;t	ar;K$20,d,d;T	as;ar:A	X,d;as:D	d,AA;C(U)(AA),AA;Q	AA,aw;K$1,r,r;W	AA,f,f;K$1,f,f;u	O,f,f;P	r,f;w	ag;T	av;at:A	H,F;C	68a,L;C	64a,d;C	80a,s;A	J,U;T	ax;au:A	H,F;C	68a,L;C	64a,d;C	80a,s;A	J,U;T	ax;av:A	Z,G;T	ay;aw:A	Z,G;T	ay;ax:A$1,G;ay:D	s,I;C	G,(U)(I);T	ae

TEXT ·Fn15332(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	G,a4;A	32(F),J;K$32,G,L;D	L,L;C(J)(L),L;N	L,a0;K$104,G,L;D	L,L;C(J)(L),L;Q	L,a0;K$12,G,L;D	L,L;C(J)(L),L;Q	L,a0;K$8,G,L;D	L,L;C(J)(L),I;Q	I,a0;K$44,I,L;D	L,L;C(J)(L),L;Q	L,a0
A	F,m+0(FP)
C	G,l0+8(FP)
K$52,G,L;D	L,L;C(J)(L),H;K$108,G,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn15528(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),J
C	l0+8(FP),G
K$100,G,I;D	I,I;C(J)(I),H;u	H,F,F;C	F,(J)(I);a0:K$264,G,F;D	F,F;A$-1,I;C	I,(J)(F);K$56,G,F;D	F,F;C(J)(F),I;P$0,I;AU	a4;W$1,I,H;C	H,(J)(F);K$64,G,F;D	F,F;C(J)(F),F;P$1,I;t	a1;K	I<<2,F,I;W$8,I,I;D	I,I;C(J)(I),I;T	a2;a1:A	Z,I;a2:K$52,G,G;D	G,G;C	I,(J)(G);K	H<<2,F,F;D	F,F;C	Z,(J)(F);T	a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn15356(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a0
A	F,m+0(FP)
A	32(F),H;T	a2;a0:
S(R)
a1:A	32(F),H;a2:C	G,32a;D	G,J;C(H)(J),J;C	J,36a;K$8,G,L;D	L,L;C(H)(L),L;Q	L,a3;A	·_consts+960(SB),O;C(H)(O),H;n	56(F),(O,U);l	U,H;w	ab;K	H<<4,O,H;n(H),(H,q);A	Ty3(SB),O;l	O,H;k	aa;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a5;A	32(F),H;C	32a,G;C	36a,J;a3:K$12,G,L;D	L,L;C(H)(L),L;Q	L,a4;A	·_consts+960(SB),O;C(H)(O),H;n	56(F),(O,U);l	U,H;w	a9;K	H<<4,O,H;n(H),(H,q);A	Ty3(SB),O;l	O,H;k	a8;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a5;A	32(F),H;C	32a,G;C	36a,J;a4:A	·_consts+960(SB),L;C(H)(L),H;n	56(F),(L,O);l	O,H;w	a7;K	H<<4,L,H;n(H),(H,q);A	Ty3(SB),L;l	L,H;k	a6;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a5;C	36a,G;N	G,a1;T	a0;a5:
S(R)
a6:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:A	H,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a9:M	Tbnd(SB);aa:A	H,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);ab:M	Tbnd(SB);AD$0

TEXT ·Fn15394(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;N	G,a0;A	Z,F;T	a5;a0:N	I,a1;A	Z,F;T	a5;a1:A	32(F),U;K$4,G,Y;D	Y,Y;C(U)(Y),Y;P$18,Y;k	a2;A	Z,F;T	a5;a2:P	G,I;k	a3;A	Z,F;T	a5;a3:K$4,I,Y;D	Y,Y;C(U)(Y),Y;P$18,Y;k	a4;A	Z,F;T	a5;a4:K$24,G,Y;D	Y,Y;C(U)(Y),L;P	L,I;t	a7
A	F,m+0(FP)
K$32,G,Y;D	Y,Y;C(U)(Y),Y;K$20,G,g;D	g,g;C(U)(g),H;A	G,J;A	Z,O;A	Y,G;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn15395(SB);C 40a,F
A	m+0(FP),U
C	40(U),U;N	U,a6;a5:
C F,r0+16(FP)
S(R)
a6:A	Z,F
C F,r0+16(FP)
S(R)
a7:A	I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn15397(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;N	G,a0;A	Z,F;T	a5;a0:N	I,a1;A	Z,F;T	a5;a1:A	32(F),U;K$4,G,Y;D	Y,Y;C(U)(Y),Y;P$18,Y;k	a2;A	Z,F;T	a5;a2:P	G,I;k	a3;A	Z,F;T	a5;a3:K$4,I,Y;D	Y,Y;C(U)(Y),Y;P$18,Y;k	a4;A	Z,F;T	a5;a4:K$28,G,Y;D	Y,Y;C(U)(Y),J;P	J,I;t	a7
A	F,m+0(FP)
K$32,G,Y;D	Y,Y;C(U)(Y),Y;K$20,G,g;D	g,g;C(U)(g),H;A	G,L;A	Z,O;A	Y,G;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn15395(SB);C 40a,F
A	m+0(FP),U
C	40(U),U;N	U,a6;a5:
C F,r0+16(FP)
S(R)
a6:A	Z,F
C F,r0+16(FP)
S(R)
a7:A	I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn15479(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a2;A	32(F),H;D	G,J;C(H)(J),J;D	J,L;C(H)(L),L;P	J,L;t	a2
A	F,m+0(FP)
K$4,L,J;D	J,J;C(H)(J),J;D	L,O;C(H)(O),O;D	J,U;C	O,(H)(U);K$4,O,O;D	O,O;C	J,(H)(O);K$4,G,J;D	J,J;C(H)(J),J;Q	J,a0;n	56(F),(H,O);l	O,J;w	a6;K	J<<4,H,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a5;C	L,36a;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H;C	36a,L;a0:A	·_consts+960(SB),J;C(H)(J),H;n	56(F),(J,O);l	O,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a3;A(q),I;A	L,G;M(I)
A	m+0(FP),I
C	40(I),I;Q	I,a2;a1:
S(R)
a2:
S(R)
a3:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn15481(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;A	32(F),O;P$65536,L;AG	a0;M Hp1(SB);T	a7;a0:W$32,J,J;C	J,80(F);Q	G,a4;Q	I,a4
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
D	G,J;A	J,48a;C(O)(J),L;T	a2;a1:A	32(H),O;A	H,F
C	l1+12(FP),I
C	l2+16(FP),H
A	48a,J;C	44a,L;a2:D	L,L;C(O)(L),L;C(O)(J),U;P	L,U;t	a4;K$8,L,U;D	U,U;n	56(F),(Y,g);C	I,X;C(O)(U),G;l	g,X;w	a6;K	X<<4,Y,O;n(O),(O,q);A	Ty0(SB),U;l	U,O;k	a5;C	L,44a;A(q),J;A	H,I;M(J)
A	m+0(FP),H
C	40(H),J;N	J,a3;N	F,a1;A	H,F;T	a4;a3:
S(R)
a4:C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a5:A	O,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn15499(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a4
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),H;D	G,J;C(H)(J),J;Q	J,a0;A	·_consts+960(SB),L;C(H)(L),H;n	56(F),(L,O);l	O,H;w	ac;K	H<<4,L,H;n(H),(H,q);A	Ty3(SB),L;l	L,H;k	ab;A(q),I;A	J,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),H
C	l0+8(FP),G
a0:K$4,G,J;D	J,J;C(H)(J),J;Q	J,a1;A	·_consts+960(SB),L;C(H)(L),H;n	56(F),(L,O);l	O,H;w	aa;K	H<<4,L,H;n(H),(H,q);A	Ty3(SB),L;l	L,H;k	a9;A(q),I;A	J,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),H
C	l0+8(FP),G
a1:K$8,G,J;D	J,J;C(H)(J),J;Q	J,a2;A	·_consts+960(SB),L;C(H)(L),H;n	56(F),(L,O);l	O,H;w	a8;K	H<<4,L,H;n(H),(H,q);A	Ty3(SB),L;l	L,H;k	a7;A(q),I;A	J,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),H
C	l0+8(FP),G
a2:A	·_consts+960(SB),J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a6;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a5;A(q),I;M(I)
A	m+0(FP),I
C	40(I),I;Q	I,a4;a3:
S(R)
a4:
S(R)
a5:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);aa:M	Tbnd(SB);ab:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);ac:M	Tbnd(SB);AD$0

TEXT ·Fn15557(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;P$0,H;AU	a0
A	F,m+0(FP)
A	32(F),J;D	G,L;C(J)(L),G;C	G,72a;A	Z,J;T	a2;a0:A	Z,F
C F,r0+24(FP)
S(R)
a1:C	84a,U;K	U,F,I;A	J,F;C	72a,G;A	L,H;A	O,J;a2:C	I,84a;C	H,80a;C	J,76a;A F,8a;V(G,I),16a;C H,24a;M ·Fn14037(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a6;AN$31,F,a3;C	80a,L;W	F,L,L;C	76a,O;K	F,O,O;P$0,L;AQ	a1;A	O,F
C F,r0+24(FP)
S(R)
a3:A	32(J),G;A	·_consts+664(SB),I;C(G)(I),I;W$2,I,I;P$73,I;AK	a4;A	·_consts+984(SB),H;K	I<<1,H,I;D	I,I;AC(G)(I),G;T	a5;a4:A$1500,G;a5:A	Z,I;W	G,I,F
C F,r0+24(FP)
S(R)
a6:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn15584(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;P	G,I;t	a2;Q	G,a1;Q	I,a0;A	32(F),H;T	a5;a0:A$1,F
C F,r0+16(FP)
S(R)
a1:A$-1,F
C F,r0+16(FP)
S(R)
a2:A	Z,F;a3:
C F,r0+16(FP)
S(R)
a4:K$1,G,G;K$1,I,I;a5:D	G,J;c(H)(J),J;A	·_consts+992(SB),L;K	J,L,J;D	J,J;c(H)(J),J;D	I,O;c(H)(O),O;K	L,O,L;D	L,L;c(H)(L),L;W	L,J,J;N	J,a6;N	O,a4;T	a2;a6:A	J,F;T	a3

TEXT ·Fn15678(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;K$12,G,L;D	L,L;C(J)(L),L;AN$9,L,a1;AN$10,L,a0;A	·_consts+1000(SB),L;C(J)(L),L;Q	L,a1;a0:
A	F,m+0(FP)
K$8,G,L;D	L,L;C(J)(L),L;K$92,G,O;D	O,O;C(J)(O),O;K$16,G,U;D	U,U;C(J)(U),U;K$1,U,Y;K$88,G,g;D	g,g;C(J)(g),J;K$24,G,H;P	Y,J;CSINC	LE,J,U,J;Al	J,O,I;A	L,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn15539(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a2;a1:
S(R)
a2:
S(R)

TEXT ·Fn15729(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a4;A	32(F),I;K$64,G,H;D	H,H;C(I)(H),H;Q	H,a3;K$68,G,H;D	H,H;C(I)(H),H;Q	H,a2;K$72,G,G;D	G,G;K$4,H,H;D	H,H;C(I)(H),H;C(I)(G),G;P$2,H;t	a0;P$18,H;k	a1;a0:K$1,G,F
C F,r0+16(FP)
S(R)
a1:K$2,G,F
C F,r0+16(FP)
S(R)
a2:K$72,G,G;D	G,G;C(I)(G),F
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn15777(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
j(F),AB;N	G,a0;A	Z,G;T	a7;a0:N	I,a1;A	Z,G;T	a7;a1:AJ$31,J,a2;A	Z,G;T	a7;a2:
A	F,m+0(FP)
Q	H,a3
C	H,l2+16(FP)
A	J,L;A$-1,O;A	H,J;A	Z,H;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn15753(SB)
A	m+0(FP),U
C	40(U),U;N	U,a4
C	l2+16(FP),F
C F,r0+24(FP)
S(R)
a3:
C	G,l0+8(FP)
C	I,l1+12(FP)
C	J,l3+20(FP)
A F,8a;C G,16a;M ·gcasmFwdFn15747(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),U;Q	F,a6
C	l0+8(FP),G
K$28,G,Y;D	Y,Y;C	F,(U)(Y);A	Z,H;A	F,J
C	l3+20(FP),L
A$-1,O;A	I,F
C	l1+12(FP),I
A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn15753(SB)
A	m+0(FP),U
C	40(U),Y;Q	Y,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:A	32(U),U;a6:
C	l0+8(FP),G
K$28,G,G;D	G,G;C(U)(G),G;a7:A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn15778(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
j(F),AB;N	G,a0;A	Z,G;T	a7;a0:N	I,a1;A	Z,G;T	a7;a1:AJ$31,J,a2;A	Z,G;T	a7;a2:
A	F,m+0(FP)
Q	H,a3
C	H,l2+16(FP)
A$-1,L;A	J,O;A	H,J;A	Z,H;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn15753(SB)
A	m+0(FP),U
C	40(U),U;N	U,a4
C	l2+16(FP),F
C F,r0+24(FP)
S(R)
a3:
C	G,l0+8(FP)
C	I,l1+12(FP)
C	J,l3+20(FP)
A F,8a;C G,16a;M ·gcasmFwdFn15747(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),U;Q	F,a6
C	l0+8(FP),G
K$28,G,Y;D	Y,Y;C	F,(U)(Y);A	Z,H;A	F,J;A$-1,L
C	l3+20(FP),O
A	I,F
C	l1+12(FP),I
A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn15753(SB)
A	m+0(FP),U
C	40(U),Y;Q	Y,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:A	32(U),U;a6:
C	l0+8(FP),G
K$28,G,G;D	G,G;C(U)(G),G;a7:A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn15876(SB),$48-12
E
A m+0(FP),F
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a5;a0:A	32(F),J;W$32,H,H;C	H,80(F);A	·_consts+48(SB),H;C(J)(H),H;n	56(F),(J,L);l	L,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty2(SB),G;l	G,H;k	a3
A	F,m+0(FP)
A(q),I;A$40,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;Q	F,a1;A	32(I),G;K$32,F,H;D	H,H;A	Z,(G)(H);K$24,F,H;D	H,H;A	Z,(G)(H);K$16,F,H;D	H,H;A	Z,(G)(H);K$8,F,H;D	H,H;A	Z,(G)(H);D	F,H;A	Z,(G)(H);a1:C	80(I),G;K$32,G,G;C	G,80(I)
C F,r0+8(FP)
S(R)
a2:A	Z,F
C F,r0+8(FP)
S(R)
a3:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;T	a5

TEXT ·Fn1594(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;N	G,a0;A	Z,L;T	a2;a0:D	G,L;C(J)(L),L;N	L,a1;A	Z,L;T	a2;a1:D	L,L;C(J)(L),L;a2:
A	F,m+0(FP)
Q	L,a8;K$4,L,O;D	O,O;C(J)(O),O;P$18,O;k	a4;W$8,G,L;D	L,L;C(J)(L),L;Q	L,a6;D	L,L;C(J)(L),L;N	L,a3;A	Z,L;T	a5;a3:D	L,L;C(J)(L),L;T	a5;a4:K$20,L,O;D	O,O;C(J)(O),L;a5:N	L,a7;a6:K$8,I,G;D	G,G;A$1,I;C	I,(J)(G);A	Z,F
C F,r0+16(FP)
S(R)
a7:A	G,H;A	L,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn1735(SB)
A	m+0(FP),J
C	40(J),J;N	J,a9;A	Z,F
C F,r0+16(FP)
S(R)
a8:A$11,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;Q	H,aa;a9:A	Z,F
C F,r0+16(FP)
S(R)
aa:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn15975(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
C	80(F),Y;C	96(F),g;W	g,Y,g;A	32(F),X;P$65536,g;AG	a0;M Hp1(SB);T	a8;a0:
A	F,m+0(FP)
W$32,Y,Y;C	Y,80(F);Q	G,a1;K$8,G,Y;D	Y,Y;C(X)(Y),Y;Q	Y,a1;K$32,Y,Y;D	Y,Y;C(X)(Y),Y;N	Y,a2;a1:A	U,G;A F,8a;C G,16a;M ·gcasmFwdFn15494(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a5;T	a3;a2:K$16,G,g;D	g,g;n	56(F),(d,f);C(X)(g),G;l	f,Y;w	a7;K	Y<<4,d,Y;n(Y),(Y,q);A	Ty9(SB),g;l	g,Y;k	a6;A(q),Y;M(Y)
A	m+0(FP),Y
C	40(Y),g;Q	g,a4;a3:
S(R)
a4:A	Y,I;a5:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a6:A	Y,F;A	g,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn15992(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a2;A	32(F),I;D	G,H;C(I)(H),J;A$599541215,L;AE	L,J;k	a2
A	F,m+0(FP)
C	G,l0+8(FP)
C	Z,(I)(H);K$148,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn15961(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H
C	l0+8(FP),G
K$4,G,J;D	J,J;C(H)(J),J;K$8,G,L;D	L,L;D	J,J;C(H)(L),L;C	L,(H)(J);Q	L,a0;K$12,G,J;D	J,J;C(H)(J),J;K$16,G,L;D	L,L;C(H)(L),L;D	J,J;C	L,(H)(J);a0:A	·_consts+960(SB),J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a3;A(q),I;M(I)
A	m+0(FP),I
C	40(I),I;Q	I,a2;a1:
S(R)
a2:
S(R)
a3:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);AD$0

TEXT ·Fn16072(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;N	G,a0;A$-2,F;T	a2;a0:N	I,a1;A$-2,F;T	a2;a1:
A	F,m+0(FP)
A	32(F),g;D	G,X;C(g)(X),X;D	I,d;C(g)(d),L;P$2,X;A$2,g;A$3,d;v	EQ,g,d,f;P$1,X;A$1,s;v	EQ,s,f,J;P$2,L;v	EQ,g,d,g;P$1,L;v	EQ,s,g,Y;A	Z,H;A	I,O;A	Z,U;A	G,I;A	X,G;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;V(U,Y),40a;M ·gcasmFwdFn16073(SB);C 48a,F
A	m+0(FP),g
C	40(g),g;N	g,a3;a2:
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn1614(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;N	G,a0;A	Z,L;T	a2;a0:D	G,L;C(J)(L),L;N	L,a1;A	Z,L;T	a2;a1:D	L,L;C(J)(L),L;a2:
A	F,m+0(FP)
Q	L,a7;K$4,G,O;D	O,O;C(J)(O),O;Q	O,a5;K$24,O,O;D	O,O;c(J)(O),O;P$2,O;k	a5;K$4,L,O;D	O,O;C(J)(O),O;A	O,U;u$31,U,U;A$1,Y;AP	U,Y,U;A$2462,g;AO	g,U;t	a3;P$11,O;AH	LS,O;T	a4;a3:A	Z,O;a4:Q	O,a6;a5:A	L,G;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn1786(SB)
A	m+0(FP),J
C	40(J),J;N	J,a8;A	Z,F
C F,r0+16(FP)
S(R)
a6:K$8,I,G;D	G,G;C	Y,(J)(G);A	Z,F
C F,r0+16(FP)
S(R)
a7:A$11,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a9;a8:A	Z,F
C F,r0+16(FP)
S(R)
a9:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn16179(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;A	·_consts+48(SB),J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a3;K	H<<4,J,H;n(H),(H,q);A	Ty2(SB),J;l	J,H;k	a2
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),I;A$216,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a1;Q	F,a0;C	F,76a;A	32(I),J;A	J,80a;K$8,F,G;A	I,F;A	Z,I;A$208,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);C	76a,F;K$88,F,J;D	J,J;A	80a,L;C	Z,(L)(J);K$48,F,J;D	J,J;C	Z,(L)(J);K$4,F,J;D	J,J;C	Z,(L)(J);D	F,J
C	l0+8(FP),O
C	O,(L)(J);K$16,F,J;D	J,J;A	Z,(L)(J);K$24,F,J;D	J,J;A	Z,(L)(J);K$68,F,J;D	J,J;A$-1,O;A	O,(L)(J);a0:
C F,r0+16(FP)
S(R)
a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);AD$0

TEXT ·Fn16340(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$608,G,H;D	H,H;C(I)(H),H;Q	H,a2;K$52,H,J;D	J,J;K$12,G,G;D	G,G;C(I)(G),G;K$116,G,G;D	G,G;C(I)(G),G;K$40,G,G;D	G,G;c(I)(G),G;C(I)(J),J;AJ$2,G,a0;P$2313,J;k	a1;A$1028,F
C F,r0+16(FP)
S(R)
a0:K$16,H,G;D	G,G;AC(I)(G),G;A$456,I;AO	I,G;t	a1;P$1285,J;k	a1;A$2313,J;a1:A	J,F
C F,r0+16(FP)
S(R)
a2:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn16510(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn18558(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1
C	l0+8(FP),G
A	F,H
C	l1+12(FP),J
A	I,F;A$262151,I;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn16384(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a1;N	F,a0;A	L,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a1;A$9133944,G;A$7800,I;A$8412375,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a1;A$20,G;A$394,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;N	L,a1;A	Z,F
C F,r0+16(FP)
S(R)
a0:A	32(L),I
C	l0+8(FP),H
K$216,H,H;D	H,H;A	H,64a;C(I)(H),H;K$4,H,H;D	H,H;C(I)(H),G;A	L,F;A F,8a;C G,16a;M ·Fn18570(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	32(I),G;A	64a,I;C(G)(I),I;K$4,I,I;D	I,I
C	l1+12(FP),H
C	H,(G)(I);A$1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn16538(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;T	a1;a0:A	J,I;a1:K$1,I,J;D	I,L;j(H)(L),L;u$255,L,O;P$32,O;k	a2;A	J,I;T	a1;a2:W$14,L,U;AE$6,U;AK	a0;P$43,O;k	a3;A$1,F;T	a4;a3:P$45,O;k	a5;A	Z,F;a4:D	J,O;j(H)(O),L;T	a6;a5:A	I,J;A$1,F;a6:W$48,L,I;P$9,I;AK	a7;K$1,J,J;A	Z,L;T	ad;a7:A	Z,I;a8:A	Z,J;W	I,J,L;P$0,F;v	NE,L,I,I;AN$31,I,ab;K$12,G,L;D	L,L;C(H)(L),L;Q	L,a9;K$648,L,O;D	O,O;C	I,(H)(O);a9:K$16,G,G;D	G,G;C(H)(G),G;N	G,aa;P$0,L;AH	NE,G;A	G,J;T	ab;aa:D	G,L;C(H)(L),L;N	L,ab;A	·_consts+1008(SB),J;K	G,J,G;D	G,G;C	I,(H)(G);A$1,J;ab:A	J,F
C F,r0+16(FP)
S(R)
ac:K$1,J,J;A	L,O;A	I,L;A	O,I;ad:K	L,L,L;K	L<<2,L,L;W	I,L,I;D	J,L;j(H)(L),L;W$48,L,L;P$10,L;AW	ac;T	a8

TEXT ·Fn16560(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),L;A	Z,J;T	a1;a0:A	32(J),O;K$1,L,U;A	J,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
A	O,L;A	U,J;a1:C	J,76a;K$4,G,O;D	O,O;C(L)(O),O;D	O,O;C(L)(O),G;D	H,O;A	O,80a;C(L)(O),H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn19282(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a6;P$0,F;AU	a4;A	32(L),J;A	80a,O;C(J)(O),H;A	L,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn16433(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a6;Q	F,a2;C	76a,L;P$9,L;k	a0;A$10,F;T	a3;a2:C	76a,F;a3:P$10,F;AH	LO,G;T	a5;a4:A	Z,G;a5:A	G,F
C F,r0+24(FP)
S(R)
a6:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn16646(SB),$112-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),I;K$4,G,H;D	H,H;C(I)(H),I;C	I,96a;A F,8a;C G,16a;M ·Fn16340(SB);C 24a,F;u$255,F,I;P$14,I;AK	a0
A	m+0(FP),F
A	32(F),H;C	96a,J;K	I<<2,J,I;K$840,I,I;D	I,I;C(H)(I),I;T	a1;a0:
A	m+0(FP),F
A	Z,I;a1:C	I,100a;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn18082(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;P$0,F;AQ	a2;A	I,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9133211,G;A$259,I;A$8510518,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3
C	l0+8(FP),G
A$80,I;A$786691,H;A	Z,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn16899(SB)
A	m+0(FP),O
C	40(O),O;N	O,a3;A	Z,F
C F,r0+32(FP)
S(R)
a2:A	32(I),U
C	l4+24(FP),Y
D	Y,Y;C	F,(U)(Y);A	I,F
C	l0+8(FP),G
C	100a,I
C	l2+16(FP),H
A	Z,J;A	Z,L
C	l1+12(FP),O
A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn16644(SB);C 40a,F
A	m+0(FP),U
C	40(U),U;Q	U,a4;a3:A	Z,F
C F,r0+32(FP)
S(R)
a4:
C F,r0+32(FP)
S(R)

TEXT ·Fn1670(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),H;C	H,72a;W$16,H,G;C	G,76a;C	G,80(F);A F,8a;V(G,I),16a;M ·gcasmFwdFn1668(SB)
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),J;C	72a,L;W$8,L,O;D	O,O;C(J)(O),O;P$1,O;Aa	a1;C	76a,I;D	I,I;A(J)(I),I;AJ$63,I,a0;A	Z,G;T	a4;a0:A	I,80a
C	l0+8(FP),I
W$16,I,G;A F,8a;C G,16a;M ·gcasmFwdFn1671(SB);A 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;A	80a,G;l	G,F;AH	GT,G;A	I,F;C	72a,L;T	a4;a1:
C	l0+8(FP),L
K$16,L,L;D	L,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),G
C	l1+12(FP),I
A$3,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13877(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:A	J,F;C	72a,L;A	Z,G;a4:C	L,80(F);A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn16713(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),L;W$16,L,O;A	32(F),U;C	O,80(F);N	G,a0;A$1,G;T	a3;a0:
A	F,m+0(FP)
C	L,64a;K$1008,G,O;D	O,O;C(U)(O),H;N	H,a1;A$1,I;T	a2;a1:
C	G,l0+8(FP)
K$44,G,O;D	O,O;C(U)(O),O;K$992,G,Y;D	Y,Y;C(U)(Y),Y;K$1004,G,g;D	g,g;C(U)(g),U;K	U,Y,I;W$4,L,J;A	O,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17212(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a4
C	l0+8(FP),G
A	F,I;A	L,F;a2:C	I,68a;A F,8a;C G,16a;M ·gcasmFwdFn16711(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	I,F;C	64a,L;C	68a,G;a3:C	L,80(F);A	G,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn16789(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;N	H,a0;A$1,F;T	a6;a0:A	32(F),I;K$60,G,H;D	H,H;C(I)(H),H;N	H,a1;A$1,F;T	a6;a1:K$2572,G,H;D	H,H;C(I)(H),H;N	H,a2;A$1,F;T	a6;a2:K$620,H,H;D	H,H;C(I)(H),H;K$572,H,H;D	H,H;C(I)(H),I;Q	I,a3;A$1,F;T	a6;a3:
A	F,m+0(FP)
C	G,l0+8(FP)
A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a4;A$9123030,G;A$2052,I;A$8805638,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a4
C	l0+8(FP),G
A$109,I;A$310,H;A	Z,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn16899(SB)
A	m+0(FP),O
C	40(O),O;Q	O,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:A	Z,F;a6:
C F,r0+24(FP)
S(R)

TEXT ·Fn16878(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),J;K$225,G,L;D	L,L;c(J)(L),J;AN$1,J,a0;A$2,F;T	a4;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	I,G;A$23,I;A$2,H;A F,8a;C G,16a;A I,24a;C H,32a;M ·gcasmFwdFn18870(SB);C 40a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;Q	F,a1;A	J,F
C	l1+12(FP),G
A	Z,I;A$2,H;A F,8a;C G,16a;A I,24a;C H,32a;M ·gcasmFwdFn18870(SB);C 40a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;Q	F,a1;A$1,F;T	a4;a1:A	J,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a2;A$9123752,G;A$1914,I;A$8567209,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2
C	l0+8(FP),G
A$80,I;A$786691,H;A	Z,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn16899(SB)
A	m+0(FP),O
C	40(O),O;Q	O,a3;a2:A	Z,F
C F,r0+32(FP)
S(R)
a3:A	Z,F;a4:
C F,r0+32(FP)
S(R)

TEXT ·Fn16897(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a5;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$128,G,H;D	H,H;A$1,I;C	I,(J)(H);K$2720,G,H;D	H,H;C(J)(H),H;Q	H,a1;K$64,H,H;D	H,H;C(J)(H),H;Q	H,a1;K$2728,G,L;D	L,L;n	56(F),(O,U);C(J)(L),J;l	U,H;w	a4;K	H<<4,O,H;n(H),(H,q);A	Ty6(SB),L;l	L,H;k	a3
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),H;A	J,G;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a2;A	32(H),J;A	H,F
C	l0+8(FP),G
a1:K$120,G,G;D	G,G;A$21,I;C	I,(J)(G);C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a2:
S(R)
a3:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;T	a5

TEXT ·Fn16971(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;K$2636,G,J;D	J,J;C(H)(J),I;N	I,a0;A$2844,I;T	a2;a0:K$296,G,J;D	J,J;C(H)(J),G;A F,8a;V(G,I),16a;M ·gcasmFwdFn17999(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;Q	F,a1;A$1,F;T	a5;a1:A	H,F;A$2849,I;a2:C	I,84a;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9133899,G;C	84a,I;A$9153477,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3
C	l0+8(FP),G
A$80,I;A$786691,H;A	Z,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn16899(SB)
A	m+0(FP),O
C	40(O),O;Q	O,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	Z,F;a5:
C F,r0+16(FP)
S(R)

TEXT ·Fn17061(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),L;C	80(F),O;C	O,64a;W$16,O,U;C	U,80(F);K$8,G,U;D	U,U;C(L)(U),U;W$4,O,Y;D	Y,Y;C	U,(L)(Y);D	G,U;C(L)(U),H;W$4,O,L;A	Z,G;A	I,J;A	L,I;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17080(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a0;N	F,a2;C	F,68a;A	L,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a0;A$9128311,G;A$61,I;A$8811133,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A$13,G;A$110,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:C	68a,F;a2:C	64a,G;C	G,80(L)
C F,r0+16(FP)
S(R)

TEXT ·Fn17062(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),U;C	80(F),Y;C	Y,96a;W$16,Y,g;C	g,80(F);K$8,G,g;D	g,g;C(U)(g),g;W$4,Y,X;D	X,X;C	g,(U)(X);D	G,g;C(U)(g),U;W$4,Y,Y;A	Z,G;A	H,L;A	J,O;A	U,H;A	I,J;A	Y,I;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn17079(SB);C 40a,F
A	m+0(FP),U
C	40(U),Y;N	Y,a0;N	F,a2;C	F,100a;A	U,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a0;A$9128311,G;A$75,I;A$8430264,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A$13,G;A$110,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a1;a0:A	Z,F
C F,r0+24(FP)
S(R)
a1:C	100a,F;A	L,U;a2:C	96a,G;C	G,80(U)
C F,r0+24(FP)
S(R)

TEXT ·Fn1711(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;N	G,a0;A	Z,L;T	a2;a0:D	G,L;C(J)(L),L;N	L,a1;A	Z,L;T	a2;a1:D	L,L;C(J)(L),L;a2:
A	F,m+0(FP)
Q	L,a3;K$12,L,L;D	L,L;C(J)(L),L;N	L,a6;T	a5;a3:A$11,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;A$-1,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:A	G,H;A	Z,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn1768(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4;A	Z,F
C F,r0+16(FP)
S(R)
a6:K$4,L,O;D	O,O;C(J)(O),O;P$1,O;t	a7;K$24,L,L;D	L,L;C(J)(L),L;N	L,a6;T	a5;a7:A	G,H;A	L,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn1768(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4;A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn1712(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;N	G,a0;A	Z,L;T	a2;a0:D	G,L;C(J)(L),L;N	L,a1;A	Z,L;T	a2;a1:D	L,L;C(J)(L),L;a2:
A	F,m+0(FP)
Q	L,a3;K$16,L,L;D	L,L;C(J)(L),L;N	L,a6;T	a5;a3:A$11,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn1428(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;A$-1,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:A	G,H;A	Z,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn1768(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4;A	Z,F
C F,r0+16(FP)
S(R)
a6:K$4,L,O;D	O,O;C(J)(O),O;P$1,O;t	a7;K$28,L,L;D	L,L;C(J)(L),L;N	L,a6;T	a5;a7:A	G,H;A	L,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn1768(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4;A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn17175(SB),$96-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A$5,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn19019(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a1;N	F,a0;A	H,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a1;A$9133043,G;A$144,I;A$9138195,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a1;A$51,G;A$786691,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;N	L,a1
S(R)
a0:C	F,76a;A	32(H),J
C	l0+8(FP),L
K$8,L,L;D	L,L;A	L,80a;C(J)(L),G;A	H,F;A$9133043,I;A$147,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a1;A	32(F),H;A	80a,J;C	Z,(H)(J);C	76a,J;D	J,J;C(H)(J),G
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn19448(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;Q	H,a2;a1:
S(R)
a2:
S(R)

TEXT ·Fn17183(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a2
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;K$40,G,L;D	L,L;A	L,80a;C(J)(L),L;C	L,76a;K$8,L,L;D	L,L;C(J)(L),G;A$9130557,I;A$78,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),J;C	76a,L;K$20,L,L;D	L,L;C(J)(L),G;A$9130557,I;A$79,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),J;A	80a,L;C(J)(L),G;A$9130557,I;A$80,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(J),G
C	l0+8(FP),I
K$28,I,H;D	H,H;C	Z,(G)(H);K$20,I,I;D	I,I;C	Z,(G)(I);A	80a,I;C	Z,(G)(I);A$1,F
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn17228(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a4;a0:A	32(F),O;W$32,L,L;C	L,80(F);K$4,G,L;D	L,L;C(O)(L),L;K$12,L,L;D	L,L;C(O)(L),L;n	56(F),(O,U);A$2147483647,Y;P	Y,H;A$2147483647,Y;v	HS,Y,H,H;l	U,L;w	a3;K	L<<4,O,L;n(L),(L,q);A	Ty8(SB),O;l	O,L;k	a2
A	F,m+0(FP)
C	J,l3+20(FP)
A(q),J;M(J)
A	m+0(FP),J
C	40(J),L;Q	L,a1;A	Z,F
C F,r0+24(FP)
S(R)
a1:A	32(J),G
C	l3+20(FP),I
D	I,I;P$0,F;v	GT,F,Z,H;C	H,(G)(I);A$1,G;v	GT,G,F,F;C	80(J),G;K$32,G,G;C	G,80(J)
C F,r0+24(FP)
S(R)
a2:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;T	a4

TEXT ·Fn1725(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a1;A	32(F),I;K$4,G,G;D	G,G;C(I)(G),I;N	I,a0;A	G,32a;A F,8a;M ·gcasmFwdFn11435(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a2;A	32(G),G;A	32a,H;C	F,(G)(H);A	·_consts+64(SB),H;C(G)(H),H;K$8,F,J;D	J,J;C	H,(G)(J);A	·_consts+72(SB),H;A(G)(H),H;D	F,J;A	H,(G)(J);A	F,I;a0:A	I,F
C F,r0+16(FP)
S(R)
a1:A F,8a;M ·gcasmFwdFn11435(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;Q	I,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	32(G),G;A	·_consts+64(SB),I;C(G)(I),I;K$8,F,H;D	H,H;C	I,(G)(H);A	·_consts+72(SB),I;A(G)(I),I;D	F,H;A	I,(G)(H)
C F,r0+16(FP)
S(R)

TEXT ·Fn17303(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
AF$16,G,$16,I;P$0,I;A$16,H;v	NE,H,Z,H;v	NE,I,G,I;AF$8,I,$24,J;P$0,J;A$8,L;v	NE,L,Z,L;v	NE,J,I,I;AF$4,I,$28,J;P$0,J;A$4,O;v	NE,O,Z,O;v	NE,J,I,I;AF$2,I,$30,J;P$0,J;A$2,U;v	NE,U,Z,U;v	NE,J,I,I;P$0,G;AH	NE,G;z	H,G,G;z	G,L,G;z	G,O,G;z	G,U,G;P$1,I;AH	HI,I;K	I,G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn17330(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;AN$31,I,a0;A	32(F),F;AF$5,I,$27,H;K$4,G,J;D	J,J;C(F)(J),L;P	H,L;AU	a0;AO$31,I;t	a1;K$1,H,L;C	L,(F)(J);D	G,G;C(F)(G),G;K	H<<2,G,G;D	G,G;C(F)(G),H;u$31,I,I;A$-1,J;AP	I,J,I;C	I,I;BIC	I,H,I;C	I,(F)(G);a0:
S(R)
a1:C	H,(F)(J)
S(R)

TEXT ·Fn17358(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
j(F),AB;P	G,J;k	a0;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a1;A$9132309,G;A$194,I;A$8809996,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a1;A$3,G;A$524550,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;N	L,a1;A	Z,F
C F,r0+24(FP)
S(R)
a0:
C	G,l0+8(FP)
C	J,l3+20(FP)
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17351(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;Q	F,a4;A	32(J),L
C	l0+8(FP),I
K$12,I,O;D	O,O;C(L)(O),L;Q	L,a3;A	J,F;A	I,G
C	l3+20(FP),H
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17348(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:
C F,r0+24(FP)
S(R)
a3:A$1,F
C F,r0+24(FP)
S(R)
a4:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn17401(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a3
A	F,m+0(FP)
A	32(F),L;K$4,G,O;D	O,O;C(L)(O),O;Q	O,a1
C	G,l0+8(FP)
K$8,G,U;D	U,U;K$12,G,Y;D	Y,Y;c(L)(Y),Y;C(L)(U),I;AJ$0,Y,a0;A	O,G;A$9124351,H;A$47,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn18836(SB)
A	m+0(FP),F
C	40(F),L;N	L,a2
C	l0+8(FP),G
T	a1;a0:A	O,G;A$9124351,H;A$49,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·Fn18831(SB)
A	m+0(FP),F
C	40(F),L;N	L,a2
C	l0+8(FP),G
a1:A$9124351,I;A$51,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn17439(SB),$64-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),H;D	I,I;C(H)(I),I;C	I,52a;P$1,G;t	a1;P$3,G;k	a0;K$36,I,I;D	I,I;C(H)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn18622(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I;C	52a,H;K$40,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18030(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I;C	52a,H;K$24,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17052(SB)
A	m+0(FP),I
C	40(I),I;N	I,a2;a0:A$1,F
C F,r0+24(FP)
S(R)
a1:A F,8a;M ·gcasmFwdFn18029(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a2;A	32(G),I;C	52a,H;K$40,H,J;D	J,J;C	F,(I)(J);Q	F,a4;A	F,I;A	G,F;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn18088(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:A	32(I),G;C	52a,I;K$36,I,I;D	I,I;C	Z,(G)(I);A$1,F
C F,r0+24(FP)
S(R)
a4:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn17463(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
j(F),AB;N	J,a0;A	Z,F;T	a4;a0:A	32(F),L;D	J,J;C(L)(J),O;N	O,a1;A	Z,F;T	a4;a1:
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A	J,80a;K$20,O,J;D	J,J;A	J,72a;C(L)(J),G;A$9130604,I;A$171,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2;A	32(F),J;A	72a,L;C	Z,(J)(L)
C	l2+16(FP),L
D	L,L;C	Z,(J)(L)
C	l1+12(FP),L
D	L,L;C	Z,(J)(L);A	80a,L;C(J)(L),G;A$9130604,I;A$185,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:A	32(J),G;A	80a,I;C	Z,(G)(I);A$1,F;a4:
C F,r0+24(FP)
S(R)

TEXT ·Fn17486(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
C l2+24(FP),H
C l3+28(FP),J
A	32(F),H;C	80(F),J;C	J,80a;W$64,J,L;C	L,80(F);W$8,J,L;D	L,L;A	I,(H)(L);W$56,J,I;C	I,76a;W$8,J,J;D	J,J;A(H)(J),G;STP(F,G),8a;C I,24a;M ·gcasmFwdFn17482(SB);C 32a,F;P$0,F;C	76a,H;v	NE,H,Z,I;N	I,a0
A	m+0(FP),F
A	Z,G;T	a9;a0:
C	l2+24(FP),J
C	l3+28(FP),L
z	L,J,O;Q	O,a8;C	I,84a
A	m+0(FP),F
C	80(F),H;C	H,72a;W$16,H,J;C	J,80(F);W$8,H,H;A	I,G;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn17481(SB);C 24a,F;N	F,a1
A	m+0(FP),F
C	72a,L;A	Z,G;T	a6;a1:
A	m+0(FP),F
A	32(F),J;C	72a,L;W$8,L,O;D	O,O;A(J)(O),J
C	l2+24(FP),O
A$86400,U;MADD	O,J,U,J;l$0,J;AU	a2;AV$9223372036854775807,J,O
C	l3+28(FP),U
l	O,U;AU	a5;A	Z,G;T	a6;a2:
C	l3+28(FP),O
CBNZ	J,a3;A	O,U;T	a5;a3:A$-9223372036854775808,U;W	J,U,U;l	U,O;AG	a4;A	Z,G;T	a6;a4:A	O,U;a5:K	J,U,G;C	84a,I;STP(F,G),8a;C I,24a;M ·gcasmFwdFn17482(SB);C 32a,F;C	72a,L;A	F,G
A	m+0(FP),F
a6:C	L,80(F);N	G,a7;A	Z,G;T	a9;a7:C	84a,I;a8:
A	m+0(FP),F
C	l0+8(FP),G
A$24,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17491(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,aa;A	F,G;A	J,F;a9:C	80a,I;C	I,80(F);A	G,F
C F,r0+32(FP)
S(R)
aa:A	Z,F
C F,r0+32(FP)
S(R)

TEXT ·Fn17499(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$8,G,L;D	L,L;C(J)(L),L;P$5,L;k	a2;Q	I,a0;K$4,G,L;D	L,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),L;D	I,I;K$20,L,L;C	L,(J)(I);a0:Q	H,a1;K$4,G,G;D	G,G;C(J)(G),G;K$4,G,G;D	G,G;C(J)(G),G;K$28,G,G;D	G,G;C(J)(G),G;D	H,I;C	G,(J)(I);a1:A$1,F
C F,r0+24(FP)
S(R)
a2:
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9128453,G;A$30,I;A$8859966,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3;A$46,G;A$197,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a4;a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn17503(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$8,G,L;D	L,L;C(J)(L),L;P$1,L;k	a2;Q	I,a0;K$4,G,L;D	L,L;C(J)(L),L;K$12,L,L;D	L,L;C(J)(L),L;D	I,I;C	L,(J)(I);a0:Q	H,a1;K$4,G,G;D	G,G;C(J)(G),G;K$8,G,G;D	G,G;C(J)(G),G;D	H,I;C	G,(J)(I);a1:A$1,F
C F,r0+24(FP)
S(R)
a2:
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9128476,G;A$27,I;A$8860004,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3;A$46,G;A$181,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a4;a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn17505(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),I;K$4,G,H;D	H,H;C(I)(H),H;C	H,76a;K$20,H,H;D	H,H;A	H,80a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18622(SB)
A	m+0(FP),F
C	40(F),I;N	I,a5;A	32(F),J;A	80a,L;C	Z,(J)(L)
C	l1+12(FP),G
Q	G,a8;C	76a,O;K$28,O,O;D	O,O;C(J)(O),O;N	O,a0;A	Z,U;T	a1;a0:D	O,U;C(J)(U),U;a1:N	O,a2;A	Z,J;T	a3;a2:K$4,O,O;D	O,O;C(J)(O),J;a3:A	G,I;A	J,H;A	U,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18623(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;Q	F,a4;C	F,72a;A	F,G;A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn18398(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a5;P$0,F;AQ	a7;C	72a,F;A	I,J;a4:A	F,G;A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn18622(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a6;a5:
S(R)
a6:
S(R)
a7:A	32(I),F;A	80a,G;C	72a,I;C	I,(F)(G)
S(R)
a8:
S(R)

TEXT ·Fn17521(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;N	G,a0;A	Z,U;A	Z,g;T	a2;a0:A	32(F),U;D	G,Y;C(U)(Y),Y;N	Y,a1;A	Z,U;A	Z,g;T	a2;a1:K$12,Y,g;D	g,g;K$8,Y,Y;D	Y,Y;C(U)(g),g;C(U)(Y),U;a2:
A	F,m+0(FP)
A$24145020,J;A	U,L;A	g,O;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn17079(SB);C 40a,F
A	m+0(FP),U
C	40(U),Y;N	Y,a3;Q	F,a5;C	F,100a;A	U,F;A F,8a;M ·gcasmFwdFn17932(SB);C 16a,F
A	m+0(FP),F
C	40(F),G;N	G,a3;C	100a,G;A F,8a;C G,16a;M ·gcasmFwdFn17522(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A F,8a;M ·gcasmFwdFn17933(SB);C 16a,F
A	m+0(FP),G
C	40(G),G;Q	G,a4;a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:C	100a,F;a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn17524(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A	I,H;A	G,I;A$24145020,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17101(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;Q	F,a2;A	32(J),L;K$12,F,O;D	O,O;C	Z,(L)(O);K$8,F,U;D	U,U
C	l0+8(FP),Y
C	Y,(L)(U)
C	l1+12(FP),G
Q	G,a3;C	F,76a;A	O,80a;A	J,F;A$9133598,I;A$64,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18840(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;A	32(J),H;A	80a,L;C	F,(H)(L);Q	F,a0;C	76a,F;T	a3;a0:A	J,F;C	76a,G;A$24145020,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn17094(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	Z,F;a3:
C F,r0+16(FP)
S(R)

TEXT ·Fn17571(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;C(H)(J),J;D	I,L;C(H)(L),L;P	J,L;t	a0
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	J,G;A	L,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a1
A	m+0(FP),F
A	32(F),H
C	l0+8(FP),G
C	l1+12(FP),I
a0:K$4,I,J;D	J,J;K$4,G,L;D	L,L;C(H)(J),I;C(H)(L),G;Q	G,a3;Q	I,a2;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;a1:
C F,r0+16(FP)
S(R)
a2:A$1,F
C F,r0+16(FP)
S(R)
a3:P$0,I;CSETM	NE,F
C F,r0+16(FP)
S(R)

TEXT ·Fn17572(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a1
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;K$20,G,L;D	L,L;C(J)(L),G;A$9128498,I;A$141,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),L
C	l0+8(FP),O
K$8,O,O;D	O,O;C(L)(O),U;Q	U,a1;A	O,64a;K$48,U,U;D	U,U;C	Z,(L)(U);C(L)(O),J;A	J,G;A$11096,I;A$11097,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn18718(SB)
A	m+0(FP),F
C	40(F),L;N	L,a0;A	32(F),H;A	64a,J;C(H)(J),G;A$11098,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18717(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A	32(F),I;A	64a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18712(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a1;a0:
S(R)
a1:
S(R)

TEXT ·Fn17576(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a7;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
W$32,J,J;C	J,80(F);A$28,G;A$9130627,I;A$115,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18826(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;Q	F,a3;A	32(J),H
C	l0+8(FP),L
K$8,L,L;D	L,L;C(H)(L),H;n	56(J),(L,O);l	O,H;w	a6;K	H<<4,L,H;n(H),(H,q);A	Ty2(SB),G;l	G,H;k	a5;C	F,68a;A(q),I;A	F,G;A	J,F;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;Q	F,a1;A	I,J;C	68a,F;T	a4;a1:A	I,F;C	68a,G;A$9130627,I;A$118,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	Z,F;a4:C	80(J),G;K$32,G,G;C	G,80(J)
C F,r0+16(FP)
S(R)
a5:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn17600(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),L;C	80(F),O;C	O,72a;W$16,O,U;C	U,80(F);W$4,O,U;D	U,U;A	U,80a;C	Z,(L)(U);W$4,O,J;A	Z,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17599(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a0;A	32(L),G;A	80a,I;C(G)(I),G;Q	G,a2;C	F,68a;C	G,76a;A	L,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a0;A$9126126,G;A$95,I;A$9396746,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A$13,G;C	76a,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:C	68a,F;a2:C	72a,G;C	G,80(L)
C F,r0+16(FP)
S(R)

TEXT ·Fn17625(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;C(I)(H),H;AE$1,H;k	a0;A	Z,G;T	a6;a0:N	H,a5;K$12,G,H;D	H,H;C(I)(H),H;N	H,a1;A	Z,G;T	a6;a1:K$40,G,H;D	H,H;c(I)(H),H;P$4,H;t	a2;A	Z,G;T	a6;a2:K$41,G,H;D	H,H;c(I)(H),H;A$253,J;u	J,H,H;P$1,H;t	a3;A	Z,G;T	a6;a3:K$44,G,H;D	H,H;C(I)(H),H;N	H,a4;A	Z,G;T	a6;a4:K$48,G,G;D	G,G;C(I)(G),G;P$0,G;AH	NE,F
C F,r0+16(FP)
S(R)
a5:K$4,G,G;D	G,G;C(I)(G),G;P$0,G;AH	NE,G;a6:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn17659(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A F,8a;M ·gcasmFwdFn17308(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),I
C	l0+8(FP),H
K$40,H,H;D	H,H;A	H,64a;C	F,(I)(H);A	G,F;A F,8a;M ·gcasmFwdFn17308(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),I
C	l0+8(FP),H
K$68,H,H;D	H,H;A	H,56a;C	F,(I)(H);A	G,F;A F,8a;M ·gcasmFwdFn17308(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),I
C	l0+8(FP),H
K$72,H,H;D	H,H;A	H,48a;C	F,(I)(H);A	64a,J;C(I)(J),J;Q	J,a0;A	56a,L;C(I)(L),I;Q	I,a0;Q	F,a0;A$1,F;T	a3;a0:A	G,F;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn17307(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	56a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17307(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	48a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17307(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	Z,F;a3:
C F,r0+16(FP)
S(R)

TEXT ·Fn17667(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A F,8a;M ·gcasmFwdFn17308(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),I
C	l0+8(FP),H
K$8,H,H;D	H,H;A	H,64a;C	F,(I)(H);A	G,F;A F,8a;M ·gcasmFwdFn17308(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),I
C	l0+8(FP),H
K$12,H,H;D	H,H;A	H,56a;C	F,(I)(H);A	G,F;A F,8a;M ·gcasmFwdFn17308(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),I
C	l0+8(FP),H
K$16,H,H;D	H,H;A	H,48a;C	F,(I)(H);A	64a,J;C(I)(J),J;Q	J,a0;A	56a,L;C(I)(L),I;Q	I,a0;Q	F,a0;A$1,F;T	a3;a0:A	G,F;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn17307(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	56a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17307(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	48a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17307(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	Z,F;a3:
C F,r0+16(FP)
S(R)

TEXT ·Fn17710(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;W$16,H,J;A	32(F),L;C	J,80(F);N	G,a0;A	Z,G;T	a3;a0:K$8,G,J;D	J,J;C(L)(J),J;N	J,a1;A	Z,G;T	a3;a1:K$8,J,J;D	J,J;C(L)(J),J;N	J,a2;A	Z,G;T	a3;a2:
A	F,m+0(FP)
C	H,68a;W$8,H,O;D	O,O;C	J,(L)(O);W$4,H,O;D	O,O;C	J,(L)(O);W$8,H,G;A	Z,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn17707(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a4;P$0,F;v	GT,F,Z,G;A	H,F;C	68a,H;a3:C	H,80(F);A	G,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn17872(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$12,G,J;D	J,J;C(H)(J),H;N	H,a1
C	I,l1+12(FP)
A	J,64a;A F,8a;M ·gcasmFwdFn19435(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),H;Q	F,a0;K$24,F,J;D	J,J;A$11250,L;C	L,(H)(J);a0:A	64a,J;C	F,(H)(J);Q	F,a2
C	l1+12(FP),I
A	F,H;A	G,F;a1:A	H,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn19448(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,a3;P$0,F;AH	GT,F
C F,r0+16(FP)
S(R)
a2:A	G,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9133673,G;A$376,I;A$8455936,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3;A$60,G;A$524303,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn17925(SB),$64-12
E
A m+0(FP),F
j(F),AB;A$28160892,G;A$11285,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn19032(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a4;N	F,a0;A	Z,H;T	a3;a0:A	32(H),G;A	·_consts+1016(SB),I;C(G)(I),I;N	I,a1;A	Z,H;T	a3;a1:A	·_consts+1024(SB),I;C(G)(I),I;D	I,I;C(G)(I),I;P$1,I;k	a2;A	·_consts+1032(SB),I;C(G)(I),H;K$1,H,J;C	J,(G)(I);T	a3;a2:A	Z,H;a3:A	H,F
C F,r0+8(FP)
S(R)
a4:A	Z,F
C F,r0+8(FP)
S(R)

TEXT ·Fn17934(SB),$48-12
E
A m+0(FP),F
j(F),AB;A F,8a;M ·gcasmFwdFn17915(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a2;Q	F,a1;A	32(G),G;K$580,F,I;D	I,I;C(G)(I),I;K$576,F,H;D	H,H;C(G)(H),H;P	I,H;t	a0;A	Z,J;T	a4;a0:A	Z,F;T	a3;a1:A	Z,F;T	a3;a2:A	Z,F
C F,r0+8(FP)
S(R)
a3:
C F,r0+8(FP)
S(R)
a4:K	H<<2,F,L;K$64,L,L;D	L,L;C(G)(L),L;N	L,a7;P$0,H;AQ	a5;A$15,H;T	a6;a5:W$1,H,H;a6:K$1,J,J;P	I,H;k	a4;A	J,F;T	a3;a7:A	J,F;T	a3

TEXT ·Fn17963(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;N	G,a0;A	Z,F;T	a4;a0:A	32(F),J;K$40,G,L;D	L,L;C(J)(L),O;N	O,a1;A	Z,F;T	a4;a1:
A	F,m+0(FP)
C	G,l0+8(FP)
A	L,80a;C	O,68a;K$2560,O,L;D	L,L;A	L,72a;C(J)(L),G;A$9135073,I;A$105,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2;A	32(F),I;A	72a,H;A	Z,(I)(H);C	68a,H;K$28,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18019(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;C	68a,G;A$9135073,I;A$109,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	32(J),G;A	80a,I;C	Z,(G)(I)
C	l0+8(FP),I
K$20,I,I;D	I,I;C	Z,(G)(I);A$1,F;a4:
C F,r0+16(FP)
S(R)

TEXT ·Fn17986(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;K$16,G,J;D	J,J;C(H)(J),L;Q	L,a4
A	F,m+0(FP)
K$4,G,O;D	O,O;C(H)(O),O;Q	O,a1;K$68,O,O;D	O,O;C(H)(O),O;Q	O,a0;n	56(F),(H,U);l	U,O;w	a6;K	O<<4,H,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a5;A	J,64a;A(q),I;A	L,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),H;A	64a,J;a0:C	Z,(H)(J);T	a4;a1:A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a2;A$9121063,G;A$123,I;A$8425292,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2;A$6,G;A$134,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A$1,F
C F,r0+16(FP)
S(R)
a5:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn18053(SB),$128-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
C	80(F),g;W$48,g,X;A	32(F),d;C	X,80(F);N	G,a0;A	Z,X;T	a1;a0:K$40,G,X;D	X,X;C(d)(X),X;a1:
A	F,m+0(FP)
C	g,108a;W$20,g,f;D	f,f;A	f,112a;C	Z,(d)(f);W$40,g,f;D	f,f;C	X,(d)(f);W$40,g,g;A	U,Y;A	O,U;A	L,O;A	J,L;A	H,J;A	I,H;A	G,I;A	g,G;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;V(U,Y),40a;M ·gcasmFwdFn18052(SB);C 48a,F
A	m+0(FP),g
C	40(g),X;N	X,a2;A	32(g),I;A	112a,H;C(I)(H),G;Q	G,a4;C	F,104a;A	g,F;A F,8a;C G,16a;M ·gcasmFwdFn19216(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:A	Z,F
C F,r0+40(FP)
S(R)
a3:C	104a,F;A	I,g;a4:C	108a,G;C	G,80(g)
C F,r0+40(FP)
S(R)

TEXT ·Fn18270(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),L;K$12,I,O;D	O,O;C(L)(O),O;K$8,O,U;D	U,U;K$12,G,Y;D	Y,Y;C(L)(Y),Y;K$12,Y,Y;D	Y,Y;K$12,O,O;D	O,O;C(L)(Y),I;C(L)(O),H;C(L)(U),G;N	G,a0;A$-2,G;T	a3;a0:N	I,a1;A$-2,G;T	a3;a1:N	H,a2;A$-2,G;T	a3;a2:
A	F,m+0(FP)
A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17772(SB);C 32a,F
A	m+0(FP),L
C	40(L),L;N	L,a4;P$1,F;A$-2,G;v	NE,G,Z,G;P$0,F;A$1,I;v	NE,G,I,G;a3:A	G,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn18343(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a1;A	32(F),J;K$80,G,L;D	L,L;C(J)(L),O;W$1,O,U;C	U,(J)(L);P$1,O;AQ	a1
A	F,m+0(FP)
C	G,l0+8(FP)
K$4,G,L;D	L,L;C(J)(L),G;A$9118763,I;A$77,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),L
C	l0+8(FP),O
K$68,O,U;D	U,U;C(L)(U),G;K$72,O,O;D	O,O;C(L)(O),I;A$9118763,H;A$81,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn18836(SB)
A	m+0(FP),F
C	40(F),L;N	L,a0
C	l0+8(FP),G
A$9118763,I;A$83,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a1;a0:
S(R)
a1:
S(R)

TEXT ·Fn18391(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;C	80(F),H;W$16,H,J;C	J,80(F);W$4,H,J;D	J,J;C	Z,(I)(J);K$48,G,L;D	L,L;C(I)(L),L;Q	L,a0;K$12,L,G;D	G,G;C(I)(G),G;T	a3;a0:K$8,G,G;D	G,G;C(I)(G),G;N	G,a1;A	Z,G;T	a3;a1:P$4,H;t	a2;W$4,H,L;K$12,G,G;D	G,G;C(I)(G),G;D	L,L;C	G,(I)(L);a2:C(I)(J),G;a3:C	H,80(F);A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn18438(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	ac;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$20,G,H;D	H,H;C(J)(H),H;N	H,a1;A	Z,H;T	a2;a1:K$108,H,H;D	H,H;C(J)(H),H;a2:
A	F,m+0(FP)
K$32,G,L;D	L,L;C(J)(L),L;N	L,a4;K$28,G,L;D	L,L;C(J)(L),J;N	J,a3;A	Z,G;T	a7;a3:n	56(F),(L,O);l	O,J;w	ab;K	J<<4,L,J;n(J),(J,q);A	Ty2(SB),G;l	G,J;k	aa;A(q),I;A	H,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a5;A	F,G;A	I,F;T	a7;a4:n	56(F),(J,O);l	O,L;w	a9;K	L<<4,J,J;n(J),(J,q);A	Ty0(SB),G;l	G,J;k	a8;A(q),J;A	H,G;M(J)
A	m+0(FP),H
C	40(H),J;Q	J,a6;a5:A	Z,F
C F,r0+16(FP)
S(R)
a6:A	F,G;A	H,F;a7:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a8:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a9:M	Tbnd(SB);aa:A	J,F;A	Ty1(SB),I;M	Tsig(SB);ab:M	Tbnd(SB);ac:T	ac

TEXT ·Fn18492(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;C(I)(H),I;P$6,I;t	a0;P$912,I;k	a2;a0:A F,8a;C G,16a;M ·gcasmFwdFn18580(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;N	F,a1;A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(I),G;K$84,F,I;D	I,I;C(G)(I),H;K$1,H,J;C	J,(G)(I);P$0,H;v	GT,F,Z,F
C F,r0+16(FP)
S(R)
a2:A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9119184,G;A$43,I;A$8481675,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3;A$6,G;A$127,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn18523(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;K$24,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;P$6,F;t	a1;A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;P$912,F;t	a0;A	Z,F;T	a5;a0:A	32(I),H;a1:A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18491(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),J;K$16,F,L;D	L,L;C(J)(L),L;N	L,a2;A	Z,F;T	a5;a2:
C	l2+16(FP),H
K$32,H,O;D	O,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),O;P$2,O;t	a3;A	Z,F;T	a5;a3:A	64a,O;C	L,(J)(O);A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18495(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn18524(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;K$24,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;P$6,F;t	a1;A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;P$912,F;t	a0;A	Z,F;T	a5;a0:A	32(I),H;a1:A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18491(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),J;K$20,F,L;D	L,L;C(J)(L),L;N	L,a2;A	Z,F;T	a5;a2:
C	l2+16(FP),H
K$32,H,O;D	O,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),O;P$2,O;t	a3;A	Z,F;T	a5;a3:A	64a,O;C	L,(J)(O);A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18495(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn18525(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;K$24,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;P$6,F;t	a1;A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;P$912,F;t	a0;A	Z,F;T	a5;a0:A	32(I),H;a1:A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18491(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),J;K$24,F,L;D	L,L;C(J)(L),L;N	L,a2;A	Z,F;T	a5;a2:
C	l2+16(FP),H
K$32,H,O;D	O,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),O;P$2,O;t	a3;A	Z,F;T	a5;a3:A	64a,O;C	L,(J)(O);A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18495(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn18526(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;K$24,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;P$6,F;t	a1;A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;P$912,F;t	a0;A	Z,F;T	a5;a0:A	32(I),H;a1:A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18491(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),J;K$28,F,L;D	L,L;C(J)(L),L;N	L,a2;A	Z,F;T	a5;a2:
C	l2+16(FP),H
K$32,H,O;D	O,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),O;P$2,O;t	a3;A	Z,F;T	a5;a3:A	64a,O;C	L,(J)(O);A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18495(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn18527(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;K$24,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;P$6,F;t	a1;A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;P$912,F;t	a0;A	Z,F;T	a5;a0:A	32(I),H;a1:A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18491(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),J;K$32,F,L;D	L,L;C(J)(L),L;N	L,a2;A	Z,F;T	a5;a2:
C	l2+16(FP),H
K$32,H,O;D	O,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),O;P$2,O;t	a3;A	Z,F;T	a5;a3:A	64a,O;C	L,(J)(O);A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18495(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn18536(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;K$24,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;P$6,F;t	a1;A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;P$912,F;t	a0;A	Z,F;T	a5;a0:A	32(I),H;a1:A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18491(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),J;K$36,F,L;D	L,L;C(J)(L),L;N	L,a2;A	Z,F;T	a5;a2:
C	l2+16(FP),H
K$32,H,O;D	O,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),O;P$2,O;t	a3;A	Z,F;T	a5;a3:A	64a,O;C	L,(J)(O);A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18495(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn18537(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;K$24,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;P$6,F;t	a1;A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;P$912,F;t	a0;A	Z,F;T	a5;a0:A	32(I),H;a1:A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18491(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),J;K$40,F,L;D	L,L;C(J)(L),L;N	L,a2;A	Z,F;T	a5;a2:
C	l2+16(FP),H
K$32,H,O;D	O,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),O;P$2,O;t	a3;A	Z,F;T	a5;a3:A	64a,O;C	L,(J)(O);A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18495(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn18546(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),I;K$24,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;P$6,F;t	a1;A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18585(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;P$912,F;t	a0;A	Z,F;T	a5;a0:A	32(I),H;a1:A	64a,J;C(H)(J),G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn18491(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),J;K$44,F,L;D	L,L;C(J)(L),L;N	L,a2;A	Z,F;T	a5;a2:
C	l2+16(FP),H
K$32,H,O;D	O,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),O;P$2,O;t	a3;A	Z,F;T	a5;a3:A	64a,O;C	L,(J)(O);A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18495(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn18570(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a1;A	32(F),I;K$20,G,H;D	H,H;C(I)(H),J;W$1,J,L;C	L,(I)(H);P$1,J;AQ	a1
A	F,m+0(FP)
C	G,l0+8(FP)
A F,8a;C G,16a;M ·gcasmFwdFn18565(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$40,I,H;A$17,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18789(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),I
C	l0+8(FP),H
K$24,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn19031(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),H
C	l0+8(FP),J
K$28,J,J;D	J,J;C(H)(J),G;A$11585,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn19451(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0
C	l0+8(FP),G
A$9133819,I;A$1769,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a1;a0:
S(R)
a1:
S(R)

TEXT ·Fn18584(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;C(I)(H),I;P$28,I;t	a0;P$920,I;k	a2;a0:A F,8a;C G,16a;M ·gcasmFwdFn18580(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;N	F,a1;A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(I),G;K$84,F,I;D	I,I;C(G)(I),H;K$1,H,J;C	J,(G)(I);P$0,H;v	GT,F,Z,F
C F,r0+16(FP)
S(R)
a2:A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9133819,G;A$947,I;A$8481654,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3;A$6,G;A$128,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn18616(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a2;A	32(F),I;K$12,G,H;D	H,H;C(I)(H),H;Q	H,a0
C	G,l0+8(FP)
A F,8a;C G,16a;M ·gcasmFwdFn18624(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),G
C	l0+8(FP),I
K$16,I,H;D	H,H;C(G)(H),H;N	H,a1;A	G,H;A	I,G;A	H,I;a0:D	G,G;C	Z,(I)(G);T	a2;a1:D	I,I;A$8,H;C	H,(G)(I);A$1,F
C F,r0+16(FP)
S(R)
a2:A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9126013,G;A$298,I;A$8499755,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3;A$6,G;A$150,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A$-2,F
C F,r0+16(FP)
S(R)

TEXT ·Fn18687(SB),$96-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
A	32(F),Y;N	L,a0;A$-1,d;A$1,f;A$1,g;T	a7;a0:K$12,L,g;D	g,g;C(Y)(g),g;A	·_consts+1040(SB),X;C(Y)(X),X;P$0,g;A$-1,d;A$1,f;v	NE,d,f,s;P	g,X;t	a1;A	s,g;T	a7;a1:K$4,L,X;D	X,X;C(Y)(X),X;A	·_consts+1048(SB),r;C(Y)(r),r;P	X,r;AG	a2;A	s,g;T	a7;a2:P$0,g;v	NE,f,d,g;P	X,r;AQ	a7;P$0,X;AQ	a3;A	Z,g;T	a7;a3:D	L,r;C(Y)(r),r;A	·_consts+1056(SB),AA;C(Y)(AA),AA;K	X<<2,r,r;K	X<<2,AA,AA;W$4,r,r;W$4,AA,AA;K$1,X,X;T	a5;a4:W$4,r,r;W$4,AA,AA;a5:D	r,AM;C(Y)(AM),AM;D	AA,AY;C(Y)(AY),AY;P	AM,AY;AW	a6;AK	a7;W$1,X,X;P$2,X;AG	a4;A	Z,g;T	a7;a6:A	s,g;a7:P$0,g;AU	ab;P$0,H;v	NE,L,Z,g;Q	g,a9;K$12,L,g;D	g,g;C(Y)(g),g;K$12,H,X;D	X,X;C(Y)(X),X;P$0,g;v	NE,d,f,s;P	g,X;k	an;K$4,L,X;D	X,X;C(Y)(X),X;K$4,H,r;D	r,r;C(Y)(r),r;P	X,r;Ah	an;P$0,g;v	NE,f,d,g;P	X,r;AQ	ao;P$0,X;AU	a8;D	L,d;C(Y)(d),d;D	H,f;C(Y)(f),f;K	X<<2,d,d;K	X<<2,f,f;W$4,d,d;W$4,f,f;K$1,X,X;T	aq;a8:A	Z,g;T	ad;a9:Q	L,aa;A$-1,g;T	ad;aa:AH	NE,g;T	ad;ab:D	U,G;C(Y)(G),I;z$8,I,I;C	I,(Y)(G);ac:A	Z,F
C F,r0+40(FP)
S(R)
ad:AJ$31,g,ab
A	F,m+0(FP)
C	O,l5+28(FP)
C	U,l6+32(FP)
A	G,U;A	O,G;A	I,Y;A	L,I;A	H,g;A	J,H;A	g,J;A	U,L;A	Y,O;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn17299(SB);C 40a,F
A	m+0(FP),U
C	40(U),Y;N	Y,ag;Q	F,ac;A	32(U),G
C	l5+28(FP),F
Q	F,af;K$12,F,I;D	I,I;C(G)(I),I;A	·_consts+1040(SB),H;C(G)(H),H;P$0,I;A$-1,J;A$1,L;v	NE,J,L,O;P	I,H;k	aj;K$4,F,H;D	H,H;C(G)(H),H;A	·_consts+1048(SB),U;C(G)(U),U;P	H,U;Ah	aj;P$0,I;v	NE,L,J,I;P	H,U;AQ	ak;P$0,H;AU	ae;D	F,J;C(G)(J),J;A	·_consts+1056(SB),U;C(G)(U),U;K	H<<2,J,J;K	H<<2,U,U;W$4,J,J;W$4,U,U;K$1,H,H;T	am;ae:A	Z,F;T	ah;af:A$1,L;A$1,F;T	ah;ag:A	Z,F
C F,r0+40(FP)
S(R)
ah:Q	F,ai
C	l6+32(FP),U
A	G,Y;T	ab;ai:A	L,F
C F,r0+40(FP)
S(R)
aj:A	O,F;T	ah;ak:A	I,O;T	aj;al:W$4,J,J;W$4,U,U;am:D	J,Y;C(G)(Y),Y;D	U,g;C(G)(g),g;P	Y,g;AW	aj;AK	ak;W$1,H,H;P$2,H;AG	al;A	Z,F;T	ah;an:A	s,g;T	ad;ao:A	g,s;T	an;ap:W$4,d,d;W$4,f,f;aq:D	d,r;C(Y)(r),r;D	f,AA;C(Y)(AA),AA;P	r,AA;AW	an;AK	ao;W$1,X,X;P$2,X;AG	ap;A	Z,g;T	ad

TEXT ·Fn18694(SB),$96-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a0
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),I;K$8,G,H;D	H,H;A	H,80a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17982(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I
C	l0+8(FP),H
K$12,H,H;D	H,H;A	H,72a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17982(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I
C	l0+8(FP),H
K$4,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17982(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I
C	l0+8(FP),H
D	H,H;C	Z,(I)(H);A	80a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17985(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	72a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17985(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	64a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17985(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1
C	l0+8(FP),G
A$9133430,I;A$199,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;N	J,a1;a0:
S(R)
a1:
S(R)

TEXT ·Fn18781(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A F,8a;C G,16a;M ·gcasmFwdFn18740(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;Q	F,a0;C	F,60a;A	32(I),H;A$4,G;T	a2;a0:
S(R)
a1:K$4,J,G;C	60a,F
A	m+0(FP),I
a2:C	G,56a;K	F,G,J;D	J,J;A	J,64a;C(H)(J),L;Q	L,a3;K$24,L,O;D	O,O;A$11621,U;C	U,(H)(O);a3:A	I,F;A	L,G;A$11622,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn19451(SB)
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),H;A	64a,J;C	Z,(H)(J);C	56a,J;P$72,J;k	a1;C	60a,I;D	I,I;A	I,64a;C(H)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn19031(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),F;A	64a,G;C	Z,(F)(G);T	a0;a4:
S(R)

TEXT ·Fn18803(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;A	·_consts+1064(SB),H;c(I)(H),H;N	H,a4;N	G,a0;A	Z,J;A	Z,G;A$50,H;T	a1;a0:K$8,G,H;D	H,H;K$4,G,J;D	J,J;D	G,G;C(I)(H),H;C(I)(J),J;C(I)(G),G;a1:
A	F,m+0(FP)
C	H,84a;C	J,80a;C	G,76a;A F,8a;M ·gcasmFwdFn18736(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a2;C	76a,I;C	80a,H;C	84a,J;A	F,L;A	G,F;A	L,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17610(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;Q	O,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	32(L),G;A	·_consts+1064(SB),I;A$1,H;j	H,(G)(I);T	a5;a4:A$1,F;a5:
C F,r0+16(FP)
S(R)

TEXT ·Fn18831(SB),$64-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C	80(F),L;C	96(F),O;W	O,L,O;A	32(F),U;P$65536,O;AG	a0;M Hp1(SB);T	a8;a0:W$32,L,L;C	L,80(F);Q	G,a4
A	F,m+0(FP)
Q	I,a1
C	G,l0+8(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
A F,8a;V(G,I),16a;M ·gcasmFwdFn18832(SB)
A	m+0(FP),F
C	40(F),H;N	H,a3;A	32(F),U
C	l0+8(FP),G
C	l2+16(FP),H
C	l3+20(FP),J
a1:A	·_consts+1072(SB),L;C(U)(L),L;A$11645,O;P	O,L;t	a2;n	56(F),(O,U);l	U,L;w	a7;K	L<<4,O,L;n(L),(L,q);A	Ty5(SB),O;l	O,L;k	a6;A(q),L;A	H,I;A	J,H;M(L)
A	m+0(FP),J
C	40(J),L;N	L,a3;T	a5;a2:A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),J
T	a5;a3:
S(R)
a4:A	F,J;a5:C	80(J),F;K$32,F,F;C	F,80(J)
S(R)
a6:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn18863(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;N	I,a0;A	Z,G;T	a2;a0:N	H,a1;A	Z,G;T	a2;a1:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;K$16,G,L;D	L,L;C	H,(J)(L);D	G,L;C	Z,(J)(L);K$4,G,L;D	L,L;C	I,(J)(L);K$8,G,L;D	L,L;A	Z,(J)(L);K$24,G,L;D	L,L;c(J)(L),O;z$1,O,O;j	O,(J)(L);A$20,G;A$9122434,I;A$110,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18827(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),G
C	l0+8(FP),I
K$20,I,I;D	I,I;C	F,(G)(I);P$0,F;AH	NE,G;a2:A	G,F
C F,r0+24(FP)
S(R)
a3:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn18952(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:
C	G,l0+8(FP)
C	I,l1+12(FP)
W$32,H,H;C	H,80(F);N	G,a1;A	Z,H;T	a2;a1:K$40,G,H;D	H,H;C(L)(H),H;a2:
A	F,m+0(FP)
A	H,G;A$18,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18739(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a5;N	F,a3;A	Z,F;T	a6;a3:A	32(H),J
C	l0+8(FP),L
K$100,L,L;D	L,L;C(J)(L),G;D	F,L;C(J)(L),L;P	G,L;k	a4;A$1,F;T	a6;a4:K$36,F,L;D	L,L;C(J)(L),J;n	56(H),(L,O);l	O,J;w	a8;K	J<<4,L,J;n(J),(F,q);A	Ty0(SB),J;l	J,F;k	a7;A(q),J;A	H,F
C	l1+12(FP),I
M(J)
A	m+0(FP),H
C	40(H),J;Q	J,a6;a5:A	Z,F
C F,r0+16(FP)
S(R)
a6:C	80(H),G;K$32,G,G;C	G,80(H)
C F,r0+16(FP)
S(R)
a7:A	J,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn1920(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;C	80(F),L;C	L,64a;W$16,L,O;C	O,80(F);W$4,L,L;D	L,L;C	H,(J)(L);A	Z,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13851(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;C	F,68a;K$20,F,I;A	J,F
C	l0+8(FP),G
A	Z,H;A F,8a;V(G,I),16a;A H,24a;M ·gcasmFwdFn11970(SB);C 32a,F
A	m+0(FP),F
C	40(F),J;N	J,a1;A	32(F),I;C	68a,G;K$4,G,H;D	H,H;C(I)(H),I;AN$6,I,a3;AJ$7,I,a0;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
T	a3;a0:A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:
S(R)
a2:A	I,F;a3:C	64a,G;C	G,80(F)
S(R)

TEXT ·Fn19249(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;W$16,J,L;C	L,80(F);N	G,a0;A	Z,G;T	a5;a0:N	H,a1;A	Z,G;T	a5;a1:
A	F,m+0(FP)
C	G,l0+8(FP)
C	J,100a;A	I,G;A	H,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn19253(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),Y;C	100a,g;W$4,g,X;D	X,X;C	F,(Y)(X);N	F,a2;A	J,F;A	g,J;A	Z,G;T	a5;a2:
C	l0+8(FP),X
D	X,d;C(Y)(d),H;W$4,g,G;K$8,X,I;A	J,F;A$24,J;A$11845,L;A	Z,O;A	Z,U;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;C U,40a;M ·gcasmFwdFn19051(SB);C 48a,F
A	m+0(FP),Y
C	40(Y),g;Q	g,a4;a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:C	100a,J;A	F,G;A	Y,F;a5:C	J,80(F);A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn19293(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a3
A	F,m+0(FP)
A	32(F),L;K$8,G,O;D	O,O;C(L)(O),O;N	O,a1
C	G,l0+8(FP)
K$24,G,O;D	O,O;D	G,U;K$12,G,Y;D	Y,Y;C(L)(O),I;C(L)(U),O;C(L)(Y),L;Q	L,a0;A	O,G;A$9127656,H;A$99,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn18836(SB)
A	m+0(FP),F
C	40(F),L;N	L,a2
C	l0+8(FP),G
T	a1;a0:A	O,G;A$9127656,H;A$101,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·Fn18831(SB)
A	m+0(FP),F
C	40(F),L;N	L,a2
C	l0+8(FP),G
a1:A$9127656,I;A$104,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn19300(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$24,G,L;D	L,L;C(J)(L),L;K$4,G,O;D	O,O;C(J)(O),U;W	U,L,L;P	L,I;AK	a1;Q	I,a0;K	U,I,F;C	F,(J)(O);K$28,G,F;D	F,F;C(J)(F),G;K	G,H,G;C	G,(J)(F);a0:
S(R)
a1:
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a2;A$9127656,G;A$394,I;A$9007075,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2;A$36,G;A$125,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn19311(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$12,G,G;D	G,G;C(H)(G),G;N	G,a0;A	Z,J;T	a1;a0:K$12,G,J;D	J,J;C(H)(J),J;K$36,J,J;D	J,J;C(H)(J),J;a1:AN$0,J,aa;K$12,I,I;D	I,I;C(H)(I),I;N	I,a2;A	Z,J;T	a3;a2:K$12,I,J;D	J,J;C(H)(J),J;K$36,J,J;D	J,J;C(H)(J),J;a3:AN$0,J,a9;K$16,I,J;D	J,J;C(H)(J),J;K$16,G,L;D	L,L;C(H)(L),L;P$0,L;v	NE,J,Z,O;N	O,a5;Q	J,a4;A$-1,J;T	ag;a4:AH	NE,J;T	ag;a5:K$12,J,O;D	O,O;C(H)(O),O;K$12,L,U;D	U,U;C(H)(U),U;P$0,O;A$-1,Y;A$1,g;v	NE,Y,g,X;P	O,U;t	a6;A	X,O;T	af;a6:K$4,J,U;D	U,U;C(H)(U),U;K$4,L,d;D	d,d;C(H)(d),d;P	U,d;AG	a7;A	X,O;T	af;a7:P$0,O;v	NE,g,Y,O;P	U,d;AQ	af;P$0,U;AQ	a8;A	Z,J;T	ag;a8:D	J,J;C(H)(J),J;D	L,L;C(H)(L),L;K	U<<2,J,J;K	U<<2,L,L;W$4,J,J;W$4,L,L;K$1,U,U;T	ad;a9:A$1,F;T	ab;aa:A$1,F;ab:
C F,r0+16(FP)
S(R)
ac:W$4,J,J;W$4,L,L;ad:D	J,d;C(H)(d),d;D	L,f;C(H)(f),f;P	d,f;AW	ae;AK	af;W$1,U,U;P$2,U;AG	ac;A	Z,J;T	ag;ae:A	X,O;af:A	O,J;ag:N	J,ak;K$20,I,I;D	I,I;C(H)(I),I;K$20,G,G;D	G,G;C(H)(G),G;P$0,G;v	NE,I,Z,J;Q	J,ai;K$12,I,J;D	J,J;C(H)(J),J;K$12,G,L;D	L,L;C(H)(L),L;P$0,J;A$-1,O;A$1,U;v	NE,O,U,Y;P	J,L;k	am;K$4,I,L;D	L,L;C(H)(L),L;K$4,G,g;D	g,g;C(H)(g),g;P	L,g;Ah	am;P$0,J;v	NE,U,O,J;P	L,g;AQ	an;P$0,L;AU	ah;D	I,I;C(H)(I),I;D	G,G;C(H)(G),G;K	L<<2,I,I;K	L<<2,G,G;W$4,I,I;W$4,G,G;K$1,L,L;T	ap;ah:A	Z,G;T	al;ai:Q	I,aj;A$-1,G;T	al;aj:AH	NE,G;T	al;ak:A	Z,F;T	ab;al:P$0,G;AH	EQ,F;T	ab;am:A	Y,G;T	al;an:A	J,Y;T	am;ao:W$4,I,I;W$4,G,G;ap:D	I,O;C(H)(O),O;D	G,U;C(H)(U),U;P	O,U;AW	am;AK	an;W$1,L,L;P$2,L;AG	ao;A	Z,G;T	al

TEXT ·Fn1938(SB),$80-12
E
A m+0(FP),F
j(F),AB;A$1,G;A$28,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11470(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a0;C	F,68a;A	H,F;A$8,G;A$32,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11470(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a0;A	32(H),G;C	68a,I;D	I,I;C	F,(G)(I);A	H,F;A F,8a;M ·gcasmFwdFn11437(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;Q	I,a1;a0:A	Z,F
C F,r0+8(FP)
S(R)
a1:A	32(G),G;C	68a,I;K$16,I,H;D	H,H;A$34359738376,J;A	J,(G)(H);K$4,I,H;D	H,H;C	F,(G)(H);K$8,I,H;D	H,H;A	Z,(G)(H);D	F,H;A$-1,J;A	J,(G)(H);K$8,F,H;D	H,H;A	J,(G)(H);K$16,F,H;D	H,H;A	J,(G)(H);K$24,F,H;D	H,H;A	J,(G)(H);A	I,F
C F,r0+8(FP)
S(R)

TEXT ·Fn19409(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$72,G,H;D	H,H;C(I)(H),J;N	J,a0;A$-1,J;T	a1;a0:D	J,J;C(I)(J),J;a1:
A	F,m+0(FP)
C	G,l0+8(FP)
P$0,J;AU	a2;A	H,48a;A	Z,J;T	a5;a2:K$92,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17373(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I
C	l0+8(FP),H
K$96,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17373(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I
C	l0+8(FP),H
K$100,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17373(SB)
A	m+0(FP),I
C	40(I),I;N	I,a3;A$1,F
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:
C	l0+8(FP),G
A	L,J;a5:C	J,44a;C(I)(H),L;N	L,a6;A	Z,L;T	a9;a6:AJ$31,J,a7;A	Z,L;T	a9;a7:D	L,O;C(I)(O),O;P	O,J;Ah	a8;A	Z,L;T	a9;a8:K$4,L,L;D	L,L;C(I)(L),L;K	J<<2,L,L;D	L,L;C(I)(L),L;a9:K$16,L,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17373(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;A	48a,H;C(I)(H),J;N	J,aa;A$-1,J;T	ab;aa:D	J,J;C(I)(J),J;ab:C	44a,L;K$1,L,L;P	L,J;AQ	a4
C	l0+8(FP),G
T	a2

TEXT ·Fn19559(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;N	I,a0;A	Z,F;T	a4;a0:A	32(F),J;D	I,L;C(J)(L),J;P$0,J;AQ	a1;A	Z,F;T	a4;a1:
A	F,m+0(FP)
C	I,l1+12(FP)
A	L,72a;K$1,J,G;A$9134846,I;A$36,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18826(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;N	F,a2;A	Z,F;T	a4;a2:A	32(J),L;A	72a,O;C(L)(O),H;Q	H,a3;C	F,68a;A	L,80a;C	H,64a
C	l1+12(FP),O
K$8,O,O;D	O,O;C(L)(O),I;A	F,G;A	J,F;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	68a,F;C	64a,H;A	80a,L;a3:K	H,F,G;D	G,G;j	Z,(L)(G);a4:
C F,r0+16(FP)
S(R)
a5:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn19668(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;C	80(F),O;C	O,68a;W$16,O,U;C	U,80(F);W$12,O,O;D	O,O;A$9844351,Y;C	Y,(L)(O);D	U,O;C	J,(L)(O);A	H,G;A$8605332,I;A	U,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17237(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;P$0,F;AQ	a0;A	Z,G;T	a4;a0:A	J,F
C	l2+16(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn19745(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;P$0,F;AQ	a1;A	H,J;A	Z,G;T	a4;a1:A	H,F
C	l2+16(FP),G
A$9843598,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn17213(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:P$0,F;AH	GT,G;A	H,J;a4:C	68a,I;C	I,80(J);A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn19718(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;W$32,H,J;W$1,G,L;A	32(F),O;C	J,80(F);P$10,L;AW	a1;A	·_consts+1080(SB),J;C(O)(J),J;N	J,a0;A$-1,L;T	a1;a0:
A	F,m+0(FP)
C	H,68a;W$28,H,L;D	L,L;C	G,(O)(L);W$28,H,I;A	J,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn19446(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;K$10,F,G;P$0,F;A$-1,I;v	LT,I,G,L;A	H,F;C	68a,H;a1:C	H,80(F);A	L,F
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn19722(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A F,8a;V(G,I),16a;M ·gcasmFwdFn19723(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a4;N	F,a2;A	32(H),G
C	l0+8(FP),I
K$132,I,H;D	H,H
C	l1+12(FP),J
K$133,J,J;D	J,J;c(G)(J),J;C(G)(H),H;AJ$2,J,a0;AJ$1,H,a1;K$136,I,I;D	I,I;c(G)(I),G;AN$7,G,a1;A$39,F
C F,r0+16(FP)
S(R)
a0:AJ$1,H,a1;K$136,I,I;D	I,I;c(G)(I),G;AJ$2,G,a3;a1:A	Z,F;a2:
C F,r0+16(FP)
S(R)
a3:A$32,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn1981(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),J;W$16,H,L;C	L,80(F);K$64,G,O;D	O,O;C(J)(O),U;K$8,U,U;D	U,U;C(J)(U),J;n	56(F),(U,Y);l	Y,J;w	a6;K	J<<4,U,J;n(J),(J,q);A	Ty2(SB),U;l	U,J;k	a5
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,72a;C	L,76a;A	O,80a;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),H;A	80a,J;C(H)(J),J;K$12,J,J;D	J,J;C(H)(J),H;n	56(I),(J,L);l	L,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty6(SB),G;l	G,H;k	a3;C	F,68a;A(q),H;A	I,F
C	l0+8(FP),G
C	76a,I;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),J
C	l1+12(FP),L
D	L,L;C(J)(L),G;C	76a,I;C	68a,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn1955(SB)
A	m+0(FP),F
C	40(F),J;N	J,a1;C	76a,G;A F,8a;C G,16a;M ·gcasmFwdFn13803(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:C	72a,G;C	G,80(I);A	Z,F
C F,r0+16(FP)
S(R)
a3:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:A	J,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn19823(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;D	G,L;C(J)(L),J;N	J,a1
C	I,l1+12(FP)
C	H,l2+16(FP)
A	L,64a;A F,8a;M ·gcasmFwdFn19435(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a3;A	32(G),J;Q	F,a0;K$24,F,L;D	L,L;A$12216,O;C	O,(J)(L);a0:A	64a,L;C	F,(J)(L);Q	F,a2
C	l1+12(FP),I
C	l2+16(FP),H
A	F,J;A	G,F;a1:A	J,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn19824(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3
C F,r0+24(FP)
S(R)
a2:A	G,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9124805,G;A$184,I;A$8436195,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3;A$11,G;A$524303,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a4;a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn19825(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,O;C	O,80(F);W$4,L,O;D	O,O;C	G,(J)(O);N	G,a0;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a1;A$9124805,G;A$236,I;A$8533915,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a1;A$11,G;A$786690,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),O;N	O,a1;A	Z,F;T	a3;a0:W$4,L,G;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn19826(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	J,L;a3:C	68a,G;C	G,80(L)
C F,r0+16(FP)
S(R)

TEXT ·Fn19848(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;C(H)(J),J;D	J,L;C(H)(L),L;D	I,O;C(H)(O),O;D	O,U;C(H)(U),U;W	U,L,U;N	U,a1
A	F,m+0(FP)
P$1,L;t	a2;P$2,L;t	a0;A	Z,U;T	a1;a0:K$4,J,J;D	J,J;C(H)(J),G;K$4,O,J;D	J,J;C(H)(J),I;A F,8a;V(G,I),16a;M ·gcasmFwdFn19819(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,a3;A	F,U;a1:A	U,F
C F,r0+16(FP)
S(R)
a2:K$4,J,J;D	J,J;C(H)(J),G;K$4,O,J;D	J,J;C(H)(J),I;A F,8a;V(G,I),16a;M ·gcasmFwdFn19818(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;Q	H,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:
C F,r0+16(FP)
S(R)

TEXT ·Fn19918(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A$156,G;A$9118514,I;A$2914,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18827(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;Q	F,a3;A	32(J),L;K$148,F,O;D	O,O
C	l0+8(FP),U
C	U,(L)(O)
C	l1+12(FP),G
Q	G,a2;C	F,68a;A	J,F;A$9118514,I;A$2921,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18840(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;A	32(J),L;C	68a,G;K$152,G,O;D	O,O;C	F,(L)(O);N	F,a1;A	J,F;A$9118514,I;A$2923,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a3;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	G,F
C F,r0+16(FP)
S(R)
a2:
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn1992(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;A	·_consts+80(SB),H;C(I)(H),H;K$24,H,J;D	J,J;C(I)(J),J;K$16,H,H;D	H,H;C(I)(H),I;Ar	I,I;AF$30,I,$1,I;W	I,J,I;AP$4,I,I;K$56,I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a0;C	F,60a;A	32(I),H;D	F,J;A	J,64a;A	Z,(H)(J);K$8,F,G;C	G,56a;A	·_consts+80(SB),J;C(H)(J),H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(H),G;A	64a,I
C	l0+8(FP),H
C	H,(G)(I);C	60a,I;K$28,I,I;D	I,I;A$27974632,H;C	H,(G)(I);C	56a,F
C F,r0+16(FP)
S(R)

TEXT ·Fn1993(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A F,8a;M ·gcasmFwdFn1921(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a0;C	F,68a;A	32(G),I;A	·_consts+80(SB),H;C(I)(H),H;K$24,H,J;D	J,J;C(I)(J),J;K$16,H,H;D	H,H;C(I)(H),I;Ar	I,I;AF$30,I,$1,I;W	I,J,I;AP$4,I,I;K$56,I,I;A	G,F;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a0;C	F,76a;A	32(I),H;D	F,J;A	J,80a;A	Z,(H)(J);K$8,F,G;C	G,72a;A	·_consts+80(SB),J;C(H)(J),H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(H),G;A	80a,I;C	68a,H;C	H,(G)(I);C	76a,I;K$28,I,I;D	I,I;A$27974632,H;C	H,(G)(I);C	72a,F
C F,r0+16(FP)
S(R)

TEXT ·Fn19940(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;K$4,G,L;D	L,L;D	G,O;C(J)(L),L;C	L,80a;C(J)(O),J;C	J,76a;A$8,G;A$9126223,I;A$38,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18827(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;Q	F,a0;C	F,84a;A	J,F;C	76a,G;C	80a,I;A$9126223,H;A$39,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn18843(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a1;A	32(L),J;C	84a,G;D	G,O;C	F,(J)(O);N	F,a3;A	G,F;A	L,J;a0:A	F,G;A$9126223,I;A$42,H;A	J,F;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:K$4,G,I;D	I,I;C	80a,H;C	H,(J)(I);A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn19959(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),H;C	80(F),J;C	J,88a;W$16,J,L;C	L,80(F);W$4,J,L;D	L,L;A	L,96a;C	Z,(H)(L);W$4,J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn17446(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;A	32(H),O;AJ$31,F,a0;A	Z,F;T	a1;a0:A	96a,U;C(O)(U),U;K$4,U,U;D	U,U;C(O)(U),U;C	88a,Y;W$8,Y,g;D	g,g;C	U,(O)(g);W$8,Y,I;A	Z,G
C	l1+12(FP),J
C	l2+16(FP),L
A	F,O;A	H,F;A	O,H;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn17065(SB);C 40a,F
A	m+0(FP),O
C	40(O),U;N	U,a2;A	32(O),I;A	O,H;A	I,O;a1:C	F,92a;A	96a,I;C(O)(I),G;A	H,F;A F,8a;C G,16a;M ·Fn17401(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:C	88a,G;C	G,80(I);C	92a,F
C F,r0+24(FP)
S(R)

TEXT ·Fn1997(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;A	·_consts+88(SB),H;C(I)(H),H;K$24,H,J;D	J,J;C(I)(J),J;K$16,H,H;D	H,H;C(I)(H),I;Ar	I,I;AF$30,I,$1,I;W	I,J,I;AP$4,I,I;K$56,I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a0;C	F,60a;A	32(I),H;D	F,J;A	J,64a;A	Z,(H)(J);K$8,F,G;C	G,56a;A	·_consts+88(SB),J;C(H)(J),H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(H),G;A	64a,I
C	l0+8(FP),H
C	H,(G)(I);C	60a,I;K$28,I,I;D	I,I;A$27974840,H;C	H,(G)(I);C	56a,F
C F,r0+16(FP)
S(R)

TEXT ·Fn19973(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$44,G,J;C	J,100a;K$4,G,L;D	J,J;C(H)(J),G;D	L,J;C(H)(J),I;A F,8a;V(G,I),16a;M ·gcasmFwdFn19073(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,a0
C	l0+8(FP),g
T	a2;a0:
C	l0+8(FP),g
K$48,g,X;D	X,X;C(J)(X),G;K$8,g,X;D	X,X;C(J)(X),I;z	I,G,X;N	X,a1;A	Z,F;T	a2;a1:A	H,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn17038(SB);C 24a,F
A	m+0(FP),H
A	32(H),J
C	l0+8(FP),g
a2:Q	F,a3;A	H,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a4;A$9127511,G;A$470,I;A$8410732,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a4;A$11,G;A$147,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;N	L,a4;A	Z,F
C F,r0+16(FP)
S(R)
a3:K$136,g,X;D	X,X;C(J)(X),U;K$140,g,X;D	X,X;C(J)(X),Y;K$52,g,X;A	H,F;A$24362348,G;C	100a,I;A	X,H;A	g,J;A	Z,L
C	l1+12(FP),O
A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;V(U,Y),40a;M ·gcasmFwdFn17552(SB);C 48a,F
A	m+0(FP),g
C	40(g),g;Q	g,a5;a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:
C F,r0+16(FP)
S(R)

TEXT ·Fn1998(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A F,8a;M ·gcasmFwdFn1958(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a0;C	F,68a;A	32(G),I;A	·_consts+88(SB),H;C(I)(H),H;K$24,H,J;D	J,J;C(I)(J),J;K$16,H,H;D	H,H;C(I)(H),I;Ar	I,I;AF$30,I,$1,I;W	I,J,I;AP$4,I,I;K$56,I,I;A	G,F;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a0;C	F,76a;A	32(I),H;D	F,J;A	J,80a;A	Z,(H)(J);K$8,F,G;C	G,72a;A	·_consts+88(SB),J;C(H)(J),H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(H),G;A	80a,I;C	68a,H;C	H,(G)(I);C	76a,I;K$28,I,I;D	I,I;A$27974840,H;C	H,(G)(I);C	72a,F
C F,r0+16(FP)
S(R)

TEXT ·Fn20011(SB),$112-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),g;D	I,X;C(g)(X),X;C	80(F),d;W$16,d,f;C	f,80(F);W$4,d,f;D	f,f;C	X,(g)(f);N	L,a0;A$27910552,L;a0:K$1,L,X;D	X,X;c(g)(X),X;AJ$0,X,a1;A	Z,g;T	a2;a1:A	·_consts+1088(SB),X;C(g)(X),g;a2:
A	F,m+0(FP)
C	d,100a;W$4,d,I;A$24363128,J;A	g,O;A	Z,U;A	L,Y;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;V(U,Y),40a;M ·gcasmFwdFn17496(SB);C 48a,F
A	m+0(FP),g
C	40(g),X;Q	X,a3;A	Z,F
C F,r0+32(FP)
S(R)
a3:C	100a,G;C	G,80(g)
C F,r0+32(FP)
S(R)

TEXT ·Fn20026(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;Q	G,a2
A	F,m+0(FP)
C	H,l2+16(FP)
A	32(F),J;K$216,G,L;D	L,L;C	I,(J)(L);K$220,G,L;D	L,L;A	L,64a;C(J)(L),G;A$9134655,I;A$144,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),J;A	64a,L;C	Z,(J)(L)
C	l2+16(FP),G
Q	G,a2;A$9134655,I;A$147,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18840(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a1;a0:A	Z,F
C F,r0+24(FP)
S(R)
a1:A	32(J),G;A	64a,I;C	F,(G)(I);N	F,a2;A	Z,F;T	a3;a2:A$1,F;a3:
C F,r0+24(FP)
S(R)

TEXT ·Fn2014(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;A	·_consts+96(SB),H;C(I)(H),H;K$24,H,J;D	J,J;C(I)(J),J;K$16,H,H;D	H,H;C(I)(H),I;Ar	I,I;AF$30,I,$1,I;W	I,J,I;AP$4,I,I;K$56,I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a0;C	F,60a;A	32(I),H;D	F,J;A	J,64a;A	Z,(H)(J);K$8,F,G;C	G,56a;A	·_consts+96(SB),J;C(H)(J),H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(H),G;A	64a,I
C	l0+8(FP),H
C	H,(G)(I);C	60a,I;K$28,I,I;D	I,I;A$27974736,H;C	H,(G)(I);C	56a,F
C F,r0+16(FP)
S(R)

TEXT ·Fn20141(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;Q	I,a2;D	I,J;C(H)(J),J;Q	J,a2;T	a1;a0:A	H,F;A	O,J;A	L,I;a1:C	I,68a;A$8969189,G;A	J,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,a3;C	68a,L;K$20,L,L;D	L,O;C(J)(O),O;N	O,a0;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
A	J,H;a2:A	Z,J;T	a4;a3:A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
A	J,H;C	68a,J;a4:Q	J,a7;K$76,G,L;D	L,L;C(H)(L),L;P$2,L;AK	a5;A	·_consts+1096(SB),O;K	L<<2,O,L;D	L,L;C(H)(L),L;K$4,L,L;D	L,L;C(H)(L),H;T	a6;a5:A	Z,H;a6:Q	H,a9;A	J,G;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18915(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,aa;Q	F,a8;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
a7:A F,8a;V(G,I),16a;M ·gcasmFwdFn20545(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,aa
C F,r0+16(FP)
S(R)
a8:A	H,F;a9:A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,aa;A$9110134,G;A$59,I;A$8568681,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,aa;A$57,G;A$104,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,ab;aa:A	Z,F
C F,r0+16(FP)
S(R)
ab:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn2015(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A F,8a;M ·gcasmFwdFn1958(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a0;C	F,68a;A	32(G),I;A	·_consts+96(SB),H;C(I)(H),H;K$24,H,J;D	J,J;C(I)(J),J;K$16,H,H;D	H,H;C(I)(H),I;Ar	I,I;AF$30,I,$1,I;W	I,J,I;AP$4,I,I;K$56,I,I;A	G,F;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a0;C	F,76a;A	32(I),H;D	F,J;A	J,80a;A	Z,(H)(J);K$8,F,G;C	G,72a;A	·_consts+96(SB),J;C(H)(J),H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(H),G;A	80a,I;C	68a,H;C	H,(G)(I);C	76a,I;K$28,I,I;D	I,I;A$27974736,H;C	H,(G)(I);C	72a,F
C F,r0+16(FP)
S(R)

TEXT ·Fn20182(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),L;C	96(F),O;W	O,L,O;A	32(F),U;P$65536,O;AG	a0;M Hp1(SB);T	a5;a0:W$32,L,L;C	L,80(F);Q	G,a1
A	F,m+0(FP)
C	G,l0+8(FP)
K$8,G,L;D	L,L;C(U)(L),L;K$20,G,O;D	O,O;C(U)(O),I;A	L,G;A$9120663,H;A$52,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·Fn18831(SB)
A	m+0(FP),F
C	40(F),L;N	L,a2;A	32(F),H
C	l0+8(FP),G
K$4,G,J;D	J,J;C(H)(J),J;K$12,J,J;D	J,J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a3;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
A$416,I;A$9120663,H;A$54,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·Fn18831(SB)
A	m+0(FP),L
C	40(L),O;N	O,a2;A	L,F;a1:C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a2:
S(R)
a3:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:T	a5

TEXT ·Fn20239(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a7;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
W$32,J,J;C	J,80(F);A$88,G;A$9120612,I;A$68,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18826(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;Q	F,a3;A	32(J),H
C	l0+8(FP),G
K$80,G,L;D	L,L;C(H)(L),L;K$20,L,L;D	L,L;C(H)(L),H;n	56(J),(L,O);l	O,H;w	a6;K	H<<4,L,H;n(H),(H,q);A	Ty0(SB),L;l	L,H;k	a5;C	F,68a;A(q),H;A	F,I;A	J,F;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a2;Q	F,a1;A	H,J;C	68a,F;T	a4;a1:A	H,F;C	68a,G;A$9120612,I;A$72,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	Z,F;a4:C	80(J),G;K$32,G,G;C	G,80(J)
C F,r0+16(FP)
S(R)
a5:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn2028(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$88,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn1940(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I
C	l0+8(FP),H
K$92,H,J;D	J,J;C(I)(J),G;D	G,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;t	a0;K$4,G,J;D	J,J;C(I)(J),J;A$-1008,L;AO	L,J;k	a1;A F,8a;C G,16a;M ·gcasmFwdFn13207(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I
C	l0+8(FP),H
T	a1;a0:A F,8a;C G,16a;M ·gcasmFwdFn13596(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I
C	l0+8(FP),H
a1:K$56,H,J;D	J,J;c(I)(J),I;Q	I,a4;A	J,48a;K$48,H,G;A F,8a;C G,16a;M ·gcasmFwdFn13803(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:
S(R)
a3:A	32(I),F;A	48a,G;C	Z,(F)(G);a4:
S(R)

TEXT ·Fn2035(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$84,G,G;D	G,G;C(F)(G),G;K$8,G,H;D	H,H;c(F)(H),J;Q	J,a0;D	G,J;C(F)(J),J;K$4,G,G;D	G,G;C(F)(G),G;C(F)(H),H;K$8,I,L;D	L,L;C	H,(F)(L);K$4,I,L;D	L,L;C	G,(F)(L);D	I,G;C	J,(F)(G);AO$65280,H;t	a0;D	J,G;C(F)(G),I;K$1,I,I;C	I,(F)(G);a0:
S(R)

TEXT ·Fn2037(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$84,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn1985(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I
C	l0+8(FP),H
K$56,H,J;D	J,J;c(I)(J),L;Q	L,a0;A	J,48a;K$48,H,G;A F,8a;C G,16a;M ·gcasmFwdFn13803(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;A	48a,H;C	Z,(I)(H)
C	l0+8(FP),H
a0:K$80,H,H;D	H,H;C(I)(H),G;D	G,H;C(I)(H),J;W$1,J,L;C	L,(I)(H);P$1,J;t	a2;K$4,G,H;D	H,H;C(I)(H),I;A$-1008,H;AO	H,I;k	a1;A F,8a;C G,16a;M ·gcasmFwdFn13207(SB)
A	m+0(FP),I
C	40(I),I;N	I,a3;a1:
S(R)
a2:A F,8a;C G,16a;M ·gcasmFwdFn13596(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn20378(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;Q	I,a2;D	I,J;C(H)(J),J;Q	J,a2;T	a1;a0:A	H,F;A	O,J;A	L,I;a1:C	I,68a;A$8969189,G;A	J,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,a3;C	68a,L;K$20,L,L;D	L,O;C(J)(O),O;N	O,a0;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
A	J,H;a2:A	Z,J;T	a4;a3:A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
A	J,H;C	68a,J;a4:Q	J,a7;K$76,G,L;D	L,L;C(H)(L),L;P$2,L;AK	a5;A	·_consts+1096(SB),O;K	L<<2,O,L;D	L,L;C(H)(L),L;K$4,L,L;D	L,L;C(H)(L),H;T	a6;a5:A	Z,H;a6:Q	H,a9;A	J,G;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18915(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,aa;Q	F,a8;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
a7:A F,8a;V(G,I),16a;M ·gcasmFwdFn20545(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,aa
C F,r0+16(FP)
S(R)
a8:A	H,F;a9:A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,aa;A$9110187,G;A$56,I;A$8568708,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,aa;A$57,G;A$104,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,ab;aa:A	Z,F
C F,r0+16(FP)
S(R)
ab:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn20399(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A$704,G;A$9134896,I;A$47,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18827(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;Q	F,a0;A	32(J),G;K$112,F,I;D	I,I;A$24424232,H;C	H,(G)(I);K$56,F,I;D	I,I;C	Z,(G)(I);K$64,F,I;D	I,I;A$12,H;C	H,(G)(I);K$60,F,I;D	I,I;A$32,H;C	H,(G)(I);K$68,F,I;D	I,I;A$1,J;C	J,(G)(I);K$80,F,I;D	I,I;c(G)(I),L;z$1,L,L;j	L,(G)(I);K$688,F,I;D	I,I;A$-1,L;C	L,(G)(I);K$240,F,I;D	I,I;A$24423836,L;C	L,(G)(I);K$184,F,I;D	I,I;C	Z,(G)(I);K$192,F,I;D	I,I;A$16,L;C	L,(G)(I);K$188,F,I;D	I,I;C	H,(G)(I);K$196,F,I;D	I,I;C	J,(G)(I);K$208,F,I;D	I,I;c(G)(I),H;z$1,H,H;j	H,(G)(I);T	a1;a0:A	Z,F;a1:
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn2041(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;K$84,G,L;D	L,L;C(J)(L),L;K$8,L,O;D	O,O;C(J)(O),O;N	O,a0;K$56,G,F;D	F,F;C	Z,(J)(F);T	a2;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
K$48,G,I;C	I,68a;K$88,G,O;D	O,O;C(J)(O),H;A	L,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn1988(SB)
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),F
C	l0+8(FP),G
K$57,G,I;D	I,I;c(F)(I),I;N	I,a1;A	F,J;T	a2;a1:C	68a,I;D	I,I;C(F)(I),I;D	I,I;C(F)(I),H;W$1,H,H;C	H,(F)(I);A	F,J;a2:K$96,G,F;D	F,F;A(J)(F),G;K$1,G,G;A	G,(J)(F)
S(R)
a3:
S(R)

TEXT ·Fn20482(SB),$112-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
j(F),AB;Q	G,a2;A	32(F),U;D	G,Y;C(U)(Y),U;Q	U,a2;T	a1;a0:A	Y,G;a1:C	G,100a;A$8407762,G;A	U,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;Q	F,a3
A	m+0(FP),F
A	32(F),U;C	100a,Y;K$20,Y,Y;D	Y,g;C(U)(g),U;N	U,a0
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
C	l4+24(FP),L
a2:A	Z,O;T	a4;a3:
A	m+0(FP),F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
C	l4+24(FP),L
C	100a,O;a4:Q	O,a5;A	O,G;A	Z,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18897(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a7;Q	F,a6;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
C	l4+24(FP),L
a5:A	L,O;A	J,L;A	H,J;A$16,H;A F,8a;V(G,I),16a;A H,24a;V(J,L),32a;C O,40a;M ·gcasmFwdFn20527(SB);C 48a,F
A	m+0(FP),U
C	40(U),U;N	U,a7
C F,r0+32(FP)
S(R)
a6:A	H,F;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a7;A$9125554,G;A$194,I;A$8569499,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a7;A$57,G;A$104,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a8;a7:A	Z,F
C F,r0+32(FP)
S(R)
a8:A	Z,F
C F,r0+32(FP)
S(R)

TEXT ·Fn20555(SB),$112-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
P	J,O;Aa	a0;A$274,G;A$106,I;T	a2;a0:A	L,J;A	O,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn20556(SB);C 40a,F
A	m+0(FP),O
C	40(O),U;N	U,a3;Q	F,a1;A$1,F;T	a5;a1:A	O,F;A$279,G;A$102,I;a2:C	I,100a;C	G,96a;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a3;A$9126856,G;C	96a,I;A$8895812,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a3;A$57,G;C	100a,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a4;a3:A	Z,F
C F,r0+32(FP)
S(R)
a4:A	Z,F;a5:
C F,r0+32(FP)
S(R)

TEXT ·Fn20706(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;A	J,64a;K$32,G,G;A	Z,I;A$76,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
C	l0+8(FP),J
K$108,J,L;D	L,L;A$28,O;A	64a,U;C	O,(U)(L);K$24,J,L;D	L,L;A$-4685344894838272089,O;A	O,(U)(L);K$16,J,L;D	L,L;A$7518782744944446257,O;A	O,(U)(L);K$8,J,L;D	L,L;A$-644479594506691305,O;A	O,(U)(L);D	J,J;A$3926247204440088280,L;A	L,(U)(J);A$1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn20707(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;A	J,64a;K$32,G,G;A	Z,I;A$76,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
C	l0+8(FP),J
K$108,J,L;D	L,L;A$32,O;A	64a,U;C	O,(U)(L);K$24,J,L;D	L,L;A$6620516960021240235,O;A	O,(U)(L);K$16,J,L;D	L,L;A$-7276294671082564993,O;A	O,(U)(L);K$8,J,L;D	L,L;A$-6534734903820487822,O;A	O,(U)(L);D	J,J;A$-4942790177982912921,L;A	L,(U)(J);A$1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn20748(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;A	J,64a;K$32,G,G;A	Z,I;A$76,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
C	l0+8(FP),J
K$108,J,L;D	L,L;A$24,O;A	64a,U;C	O,(U)(L);K$24,J,L;D	L,L;A$6620516960021240235,O;A	O,(U)(L);K$16,J,L;D	L,L;A$-7276294671082564993,O;A	O,(U)(L);K$8,J,L;D	L,L;A$-6534734903820487822,O;A	O,(U)(L);D	J,J;A$-4942790177982912921,L;A	L,(U)(J);A$1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn20855(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
A	32(F),F;K$8,G,G;D	G,G;u$65280,I,H;AP$40,H,H;z	I<<56,H,H;u$16711680,I,J;u$4278190080,I,L;AP$8,L,L;z	J<<24,L,J;z	H,J,H;AL$8,I,J;u$4278190080,J,J;AL$24,I,L;u$16711680,L,L;z	J,L,J;AL$40,I,L;u$65280,L,L;z	I>>56,L,I;z	J,I,I;z	I,H,I;A	I,(F)(G)
S(R)

TEXT ·Fn20863(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
A	32(F),F;K$1,G,G;D	G,G;u$65280,I,H;AP$40,H,H;z	I<<56,H,H;u$16711680,I,J;u$4278190080,I,L;AP$8,L,L;z	J<<24,L,J;z	H,J,H;AL$8,I,J;u$4278190080,J,J;AL$24,I,L;u$16711680,L,L;z	J,L,J;AL$40,I,L;u$65280,L,L;z	I>>56,L,I;z	J,I,I;z	I,H,I;A	I,(F)(G)
S(R)

TEXT ·Fn2109(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,H;C	H,80(F);W$4,L,O;D	O,O;A	O,80a;C	Z,(J)(O);K$28,G,O;D	O,O;C(J)(O),G;D	H,O;W$4,L,L;C	L,(J)(O);A$8391991,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;AE$1,F;t	a2;A	32(J),I
C	l0+8(FP),H
K$16,H,H;D	H,H;A	H,72a;C(I)(H),I;W$8,I,G;A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn1922(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),H;A	72a,J;C(H)(J),J;W$8,J,J;D	J,J;C(H)(J),G;A	80a,J;C(H)(J),I;A F,8a;V(G,I),16a;M ·gcasmFwdFn1933(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a1;a0:
S(R)
a1:A	H,J;a2:C	68a,F;C	F,80(J)
S(R)

TEXT ·Fn21190(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;N	G,a0;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a1;A$9118415,G;A$796,I;A$8678930,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a1;A$57,G;A$786690,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;N	L,a1;A	Z,F
C F,r0+24(FP)
S(R)
a0:
C	I,l1+12(FP)
A	32(F),L;K$72,G,O;D	O,O;A	O,64a;C(L)(O),I;K$9,G,G;A$9118415,H;A$800,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn18843(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;Q	O,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:N	F,a3;A	Z,F
C F,r0+24(FP)
S(R)
a3:A	32(L),G
C	l1+12(FP),I
D	I,I;C	F,(G)(I);A	64a,I;C(G)(I),F
C F,r0+24(FP)
S(R)

TEXT ·Fn21290(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;N	G,a0;A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a1;A$9118415,G;A$1038,I;A$8678988,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a1;A$57,G;A$786690,I;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;N	L,a1;A	Z,F
C F,r0+24(FP)
S(R)
a0:
C	I,l1+12(FP)
A	32(F),L;K$144,G,O;D	O,O;C(L)(O),O;K$12,O,O;D	O,O;C(L)(O),O;K	O,O,I;C	I,68a;K$128,G,O;D	O,O;C(L)(O),G;A$9118415,H;A$1042,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn18843(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;Q	O,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:N	F,a3;A	Z,F
C F,r0+24(FP)
S(R)
a3:A	32(L),G
C	l1+12(FP),I
D	I,I;C	F,(G)(I);C	68a,F
C F,r0+24(FP)
S(R)

TEXT ·Fn21465(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;Ah	a0;W$32,H,H;A	32(F),J;C	H,80(F);T	a3;a0:M Hp1(SB);a1:AD$0;T	a1;a2:K$8,G,G;a3:D	G,H;C(J)(H),H;Q	H,a5;P$10,H;k	a2;K$4,G,H;D	H,H;C(J)(H),H;N	H,a4;A	F,I;T	a6;a4:n	56(F),(J,L);l	L,H;w	a8;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a7
A	F,m+0(FP)
A(q),H;A	I,G;M(H)
A	m+0(FP),I
C	40(I),H;Q	H,a6
S(R)
a5:A	F,I;a6:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a7:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);AD$0

TEXT ·Fn21503(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A$12,G;A$9129513,I;A$53,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18827(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;Q	F,a5;C	F,84a;A	32(J),L;D	F,O
C	l1+12(FP),U
C	U,(L)(O);N	U,a0;A	Z,L;T	a1;a0:K$4,U,O;D	O,O;C(L)(O),L;a1:A	J,F;A	L,G
C	l0+8(FP),I
A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18405(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;Q	F,a2;C	F,80a;A	F,G;A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn18401(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,76a;A	32(I),H;C	84a,J;K$4,J,J;D	J,J;C	F,(H)(J);A	I,F;C	80a,G;A F,8a;C G,16a;M ·gcasmFwdFn18407(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;C	76a,G;N	G,a4;A	F,J;a2:A	J,F;C	84a,G;A$9129513,I;A$70,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a5;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:C	84a,F
C F,r0+16(FP)
S(R)
a5:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn21576(SB),$112-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;A	H,96a;K$4,G,G;C(I)(H),I;C	I,76a;A F,8a;C G,16a;M ·gcasmFwdFn20064(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),L
C	l0+8(FP),O
K$12,O,U;D	U,U;A	U,88a;C(L)(U),G;K$16,O,O;D	O,O;C(L)(O),I;A$9130974,H;A$90,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·Fn18831(SB)
A	m+0(FP),F
C	40(F),L;N	L,a0;A	32(F),L
C	l0+8(FP),O
K$20,O,U;D	U,U;A	U,80a;C(L)(U),G;K$24,O,O;D	O,O;C(L)(O),I;A$9130974,H;A$91,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·Fn18831(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a1;a0:
S(R)
a1:A	32(L),F;A	80a,G;A	Z,(F)(G);A	88a,G;A	Z,(F)(G)
C	l0+8(FP),G
K$4,G,G;D	G,G;A	Z,(F)(G);A	96a,G;C	76a,I;C	I,(F)(G)
S(R)

TEXT ·Fn21603(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;K$16,G,L;D	L,L;A	L,64a;C(J)(L),G;A$9121190,I;A$97,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),L;A	64a,O;C	Z,(L)(O)
C	l0+8(FP),O
K$8,O,U;D	U,U;A	U,64a;C(L)(U),G;K$12,O,O;D	O,O;C(L)(O),I;A$9121190,H;A$99,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·Fn18831(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a1;a0:
S(R)
a1:A	32(L),F
C	l0+8(FP),G
K$48,G,I;D	I,I;A$1074790400,H;A	H,(F)(I);K$40,G,I;D	I,I;A$1,H;A	H,(F)(I);K$32,G,I;D	I,I;A$8,H;A	H,(F)(I);K$24,G,G;D	G,G;A$1048576,I;A	I,(F)(G);A	64a,G;C	Z,(F)(G)
S(R)

TEXT ·Fn21613(SB),$112-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;A	H,96a;K$4,G,G;C(I)(H),I;C	I,76a;A F,8a;C G,16a;M ·gcasmFwdFn20067(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),L
C	l0+8(FP),O
K$12,O,U;D	U,U;A	U,88a;C(L)(U),G;K$16,O,O;D	O,O;C(L)(O),I;A$9130730,H;A$113,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·Fn18831(SB)
A	m+0(FP),F
C	40(F),L;N	L,a0;A	32(F),L
C	l0+8(FP),O
K$20,O,U;D	U,U;A	U,80a;C(L)(U),G;K$24,O,O;D	O,O;C(L)(O),I;A$9130730,H;A$114,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·Fn18831(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a1;a0:
S(R)
a1:A	32(L),F;A	80a,G;A	Z,(F)(G);A	88a,G;A	Z,(F)(G)
C	l0+8(FP),G
K$4,G,G;D	G,G;A	Z,(F)(G);A	96a,G;C	76a,I;C	I,(F)(G)
S(R)

TEXT ·Fn21665(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),L;C	80(F),O;W$16,O,U;C	U,80(F);W$4,O,U;D	U,U;C	Z,(L)(U);Q	H,a0;W$4,O,U;z$3,U,U;T	a3;a0:
A	F,m+0(FP)
C	O,68a;W$4,O,H;A$4,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn21664(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;Q	O,a1;A	Z,F
C F,r0+24(FP)
S(R)
a1:C	68a,G;C	G,80(L)
C F,r0+24(FP)
S(R)
a2:W$1,U,U;A	Y,H;a3:D	U,Y;j	H,(L)(Y);AF$8,H,$24,Y;N	Y,a2;T	a0

TEXT ·Fn21789(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;N	G,a0;A	Z,J;T	a1;a0:A	32(F),J;K$4,G,L;D	L,L;C(J)(L),J;a1:A$135,L;AO	L,I;t	a3
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,64a;A$80,G;A$9121902,I;A$996,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18827(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;Q	F,a3;C	F,68a;A	32(J),H;K$64,F,L;D	L,L;C	Z,(H)(L);K$60,F,L;D	L,L
C	l1+12(FP),O
C	O,(H)(L);D	F,L;C	64a,O;C	O,(H)(L);A	F,G
C	l2+16(FP),I
A	J,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn21790(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;N	F,a4;A	H,F;C	68a,G;A F,8a;C G,16a;M ·gcasmFwdFn21791(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:C	68a,F
C F,r0+24(FP)
S(R)

TEXT ·Fn21891(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;N	G,a0;A	Z,J;T	a1;a0:A	32(F),J;K$4,G,L;D	L,L;C(J)(L),J;a1:
A	F,m+0(FP)
A	J,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn20669(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;N	F,a2;A	Z,F;T	a5;a2:C	F,100a;A	J,F
C	l0+8(FP),G
A$9072240,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22822(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;C	F,96a;A	H,F
C	l0+8(FP),G
A$9072202,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22822(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;C	96a,Y;P$0,Y;A$2,Y;v	NE,Y,Z,g;v	EQ,Y,Z,Y;P$0,F;AH	NE,X;AH	EQ,d;z	X,g,I;z	d,Y,Y;A	H,F;C	100a,G;A	Y,H;A	Z,J;A	Z,L;A	Z,O;A	Z,U;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;C U,40a;M ·gcasmFwdFn20668(SB);C 48a,F
A	m+0(FP),Y
C	40(Y),Y;Q	Y,a4;a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:C	100a,F;a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn22058(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a0
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),I;D	G,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18027(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a1
C	l0+8(FP),H
K$68,H,G;A$32,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18832(SB)
A	m+0(FP),F
C	40(F),H;N	H,a1
C	l0+8(FP),H
K$4,H,G;A$32,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18832(SB)
A	m+0(FP),F
C	40(F),H;N	H,a1
C	l0+8(FP),H
K$36,H,G;A$32,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18832(SB)
A	m+0(FP),F
C	40(F),H;N	H,a1
C	l0+8(FP),H
K$100,H,G;A$32,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18832(SB)
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),I
C	l0+8(FP),H
K$132,H,H;D	H,H;A$-1,J;C	J,(I)(H);A	64a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18030(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1
C	l0+8(FP),G
A$9133449,I;A$91,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;N	J,a1;a0:
S(R)
a1:
S(R)

TEXT ·Fn22072(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn22071(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a5;Q	F,a6;C	F,68a;A	32(I),H;K$4,F,J;D	J,J;A	J,80a;C(H)(J),G
C	l0+8(FP),J
K$4,J,J;D	J,J;C(H)(J),H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18048(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a5;A	32(H),I;Q	F,a4
C	l0+8(FP),J
K$12,J,L;D	L,L;C(I)(L),G;N	G,a0;A	Z,F;T	a1;a0:A	L,72a;A	H,F;A F,8a;C G,16a;M ·gcasmFwdFn18033(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;Q	F,a2;A	72a,J;C(H)(J),J;A	H,I;A	J,F
A	m+0(FP),H
C	l0+8(FP),J
a1:C	68a,L;K$8,L,O;K$8,J,J;K$12,L,U;D	U,U;C	F,(I)(U);D	J,J;C(I)(J),J;D	O,O;C	J,(I)(O);A$1,F;T	a3;a2:C	68a,L;A	Z,F;A	H,I
A	m+0(FP),H
a3:N	F,a7;a4:A	80a,J;C(I)(J),G;A	H,F;A F,8a;C G,16a;M ·gcasmFwdFn18030(SB)
A	m+0(FP),F
C	40(F),I;N	I,a5;C	68a,I;K$8,I,G;A F,8a;C G,16a;M ·gcasmFwdFn20064(SB)
A	m+0(FP),F
C	40(F),I;N	I,a5;C	68a,G;A$9120041,I;A$61,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a6;a5:A	Z,F
C F,r0+16(FP)
S(R)
a6:A	Z,F
C F,r0+16(FP)
S(R)
a7:A	L,F
C F,r0+16(FP)
S(R)

TEXT ·Fn22115(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;P$0,I;A$16,H;v	NE,I,H,I;P$8,I;t	a0;P$16,I;k	a2;a0:A	32(F),J;K$44,G,L;D	L,L;C(J)(L),O;P$0,O;v	NE,O,H,H;C	H,(J)(L);P	I,H;t	a1;C	I,(J)(L);K$16,G,G;D	G,G;A(J)(G),I;A$238,H;AV	H,I,I;A	I,(J)(G);a1:A$1,F;T	a3;a2:A	Z,F;a3:
C F,r0+16(FP)
S(R)

TEXT ·Fn22141(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;K$8,I,O;D	O,O;C(L)(O),O;N	O,a0;A	Z,O;T	a1;a0:
C	G,l0+8(FP)
C	I,l1+12(FP)
K$68,G,H;D	H,H;C(L)(H),I;A	O,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn18902(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;Q	F,a6;A	32(H),L;A	H,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
A$1,O;a1:K$36,I,U;D	U,U;C(L)(U),U;Q	U,a4;C	O,68a;K$120,G,H;D	H,H;C(L)(H),I;A	U,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn18902(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:Q	F,a5;A	32(H),L;C	68a,G;K$1,G,O
C	l2+16(FP),H
C	l3+20(FP),J
a4:AP$2,O,G;K	G<<2,G,G;K	H,G,G;D	G,G;C(L)(G),G;D	J,I;P$0,G;AH	EQ,G;C	G,(L)(I);A$1,F
C F,r0+24(FP)
S(R)
a5:A	Z,F
C F,r0+24(FP)
S(R)
a6:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn22146(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a0;A	32(F),I;K$140,G,H;D	H,H;C(I)(H),H;Q	H,a0
C	G,l0+8(FP)
C	H,68a;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18030(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;C	68a,H;K$4,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18030(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;C	68a,H;K$8,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18030(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;C	68a,H;K$12,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18028(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;C	68a,H;K$16,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn18028(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;C	68a,G;A$144,I;A$9123900,H;A$686,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn18836(SB)
A	m+0(FP),F
C	40(F),L;N	L,a1
C	l0+8(FP),G
a0:A F,8a;C G,16a;M ·gcasmFwdFn22139(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a2;a1:
S(R)
a2:
S(R)

TEXT ·Fn22158(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;W$32,H,J;C	J,80(F);N	G,a0;A	Z,G;T	a5;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
C	H,64a;C	J,68a;A	I,G;A	J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22152(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;N	F,a1;A	H,F;C	64a,H;A	Z,G;T	a5;a1:A	32(H),J
C	l0+8(FP),G
D	G,L;C(J)(L),L;Q	L,a2;D	L,L;C(J)(L),J;P$1,J;t	a2;A	H,F;C	64a,H;A	Z,G;T	a5;a2:A	H,F;C	68a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22153(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	F,G;A	H,F;C	64a,H;a5:C	H,80(F);A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn22165(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A$352,G;A$9129296,I;A$437,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18827(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;N	F,a0;A	Z,F
C F,r0+16(FP)
S(R)
a0:A	32(J),G
C	l0+8(FP),I
K$132,I,H;D	H,H;A$111,J;C	J,(G)(H);K$140,I,H;D	H,H;C	F,(G)(H);K$92,I,H;D	H,H;A$2147483647,J;C	J,(G)(H);K$84,I,H;D	H,H;A$9223372034707292159,L;A	L,(G)(H);K$76,I,H;D	H,H;C	J,(G)(H);K$68,I,I;D	I,I;A$65536,H;C	H,(G)(I);A$1,F
C F,r0+16(FP)
S(R)
a1:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn22176(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;W$32,H,J;C	J,80(F);N	G,a0;A	Z,G;T	a5;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
C	H,64a;C	J,68a;A	I,G;A	J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22172(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;N	F,a1;A	H,F;C	64a,H;A	Z,G;T	a5;a1:A	32(H),J
C	l0+8(FP),G
D	G,L;C(J)(L),L;Q	L,a2;D	L,L;C(J)(L),J;P$1,J;t	a2;A	H,F;C	64a,H;A	Z,G;T	a5;a2:A	H,F;C	68a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22173(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	F,G;A	H,F;C	64a,H;a5:C	H,80(F);A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn22195(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;D	G,J;C(H)(J),J;Q	J,a0;D	J,J;C(H)(J),J;P$1,J;k	a3;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
K$140,G,J;D	J,J;C(H)(J),H;C	H,52a;K$16,H,G;A$64,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18832(SB)
A	m+0(FP),F
C	40(F),H;N	H,a1;C	52a,H;K$80,H,G;A$64,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18832(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	32(H),G
C	l0+8(FP),I
K$136,I,I;D	I,I;C	Z,(G)(I);A$1,F
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn22197(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;W$32,H,J;C	J,80(F);N	G,a0;A	Z,G;T	a5;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
C	H,64a;C	J,68a;A	I,G;A	J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22193(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;N	F,a1;A	H,F;C	64a,H;A	Z,G;T	a5;a1:A	32(H),J
C	l0+8(FP),G
D	G,L;C(J)(L),L;Q	L,a2;D	L,L;C(J)(L),J;P$1,J;t	a2;A	H,F;C	64a,H;A	Z,G;T	a5;a2:A	H,F;C	68a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22194(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	F,G;A	H,F;C	64a,H;a5:C	H,80(F);A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn22385(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A F,8a;M ·gcasmFwdFn17984(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a5;C	F,84a;A	G,F
C	l0+8(FP),G
A$9376737,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18003(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;C	F,76a;C	84a,G;N	G,a0;A	Z,I;T	a4;a0:N	F,a1;A	Z,I;T	a4;a1:A	F,I;A	J,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn17991(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a5;N	F,a2;C	84a,G;A	H,J;A	Z,I;T	a4;a2:A	H,F;C	84a,G
C	l1+12(FP),I
C	l2+16(FP),H
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17992(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;N	F,a3;C	84a,G;A	Z,I;T	a4;a3:A	J,F;C	84a,G
C	l3+20(FP),I
A$64,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17995(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;P$0,F;AH	NE,I;C	84a,G;a4:C	I,80a;A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn17985(SB)
A	m+0(FP),F
C	40(F),I;N	I,a5;C	76a,G;A F,8a;C G,16a;M ·gcasmFwdFn17981(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a6;a5:A	Z,F
C F,r0+24(FP)
S(R)
a6:C	80a,F
C F,r0+24(FP)
S(R)

TEXT ·Fn22431(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A F,8a;C G,16a;M ·gcasmFwdFn22226(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a6;N	F,a5
C	l0+8(FP),F
N	F,a0;A	Z,G;T	a4;a0:A	32(I),H;A$24512256,G;A$7,J;T	a2;a1:W$1,L,L;C	68a,O;K$8,O,G
C	l0+8(FP),F
A	H,I;A	J,H;A	L,J;a2:C	G,68a;C	J,64a;K$4,G,J;D	J,J;C(H)(J),H;A	F,G;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn18072(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a6;A	32(H),J;N	F,a3;C	64a,L;P$1,L;k	a1;A	Z,G;T	a4;a3:C	68a,G;D	G,G;C(J)(G),G;a4:A	G,F;a5:
C F,r0+16(FP)
S(R)
a6:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn22544(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;Q	I,a0;D	I,O;c(L)(O),O;N	O,a3;a0:N	H,a1;D	G,O;C(L)(O),L;N	L,a2;a1:A	H,I;A	J,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn22541(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a4
C F,r0+24(FP)
S(R)
a2:A	J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22545(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,a4
C F,r0+24(FP)
S(R)
a3:A F,8a;M ·gcasmFwdFn17928(SB)
A	m+0(FP),F
C	40(F),G;N	G,a4;A$9130118,G;A$208,I;A$8498580,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn17929(SB)
A	m+0(FP),F
C	40(F),J;N	J,a4;A$57,G;A$122,I;A$8563699,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn17930(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a5;a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn22576(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$328,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17985(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I
C	l0+8(FP),H
K$324,H,H;D	H,H;A	H,64a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17981(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I;A	64a,H;A	Z,(I)(H)
C	l0+8(FP),H
K$8,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn17726(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),J
C	l0+8(FP),L
K$4,L,L;D	L,L;C(J)(L),G;A$9130214,I;A$348,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),J
C	l0+8(FP),L
K$336,L,L;D	L,L;C(J)(L),G;A$9130214,I;A$349,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0
C	l0+8(FP),G
A$9130214,I;A$350,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a1;a0:
S(R)
a1:
S(R)

TEXT ·Fn22592(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a1
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;K$4,G,L;D	L,L;C(J)(L),G;A$9131400,I;A$118,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2;A	32(F),J
C	l0+8(FP),G
K$8,G,L;D	L,L;C(J)(L),L;P$1,L;t	a0;K$16,G,I;D	I,I;C(J)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn17890(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),J
C	l0+8(FP),L
K$24,L,L;D	L,L;C(J)(L),G;A$9131400,I;A$121,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2;A	32(F),J
C	l0+8(FP),L
K$20,L,L;D	L,L;C(J)(L),G;A$9131400,I;A$122,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2
C	l0+8(FP),G
a0:A$9131400,I;A$124,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn18829(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2;a1:
S(R)
a2:
S(R)

TEXT ·Fn2276(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),L;Q	I,a0;D	G,O;C(L)(O),O;Q	O,a2;a0:
C	G,l0+8(FP)
K$16,G,I;D	I,I;A	I,64a;C(L)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;A	64a,H;A	Z,(I)(H)
C	l0+8(FP),H
K$24,H,J;D	J,J;C(I)(J),G;Q	G,a1;A	J,64a;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),I;A	64a,G;C	Z,(I)(G)
C	l0+8(FP),H
a1:K$36,H,G;D	G,G;A$-1,J;C	J,(I)(G);K$44,H,G;D	G,G;C(I)(G),H;u$-2,H,H;C	H,(I)(G);A	Z,F
C F,r0+16(FP)
S(R)
a2:A	Z,I;A$9075861,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn2270(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn22982(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;K$16,G,J;D	J,J;AC(H)(J),J;AJ$1,J,a0;K$18,G,L;D	L,L;c(H)(L),L;P$1,L;t	a5;a0:AJ$4,J,a1;K$12,G,I;D	I,I;C(H)(I),I;AJ$10,J,a3;D	G,G;C(H)(G),G;K	I,G,F
C F,r0+16(FP)
S(R)
a1:AJ$0,J,a2;A	Z,I;T	a3;a2:
A	F,m+0(FP)
A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn22983(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,a4;A	F,I;a3:A	I,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:K$12,G,G;D	G,G;C(H)(G),F
C F,r0+16(FP)
S(R)

TEXT ·Fn23008(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;K$50,G,L;D	L,L;AC(J)(L),L;N	L,a0;K$1,G,L;D	L,L;c(J)(L),O;z$2,O,O;j	O,(J)(L);K$116,G,L;D	L,L;C(J)(L),L;K$56,L,O;D	O,O;K$26,L,U;D	U,U;K$64,L,Y;D	Y,Y;C(J)(Y),Y;K$70,G,g;D	g,g;AC(J)(g),g;K	g<<1,Y,Y;D	Y,g;K$1,Y,Y;D	Y,Y;K$80,L,X;D	X,X;C(J)(X),X;n	56(F),(d,f);C(J)(O),O;AC(J)(U),U;c(J)(g),g;c(J)(Y),J;l	f,X;w	a2;K	X<<4,d,Y;n(Y),(Y,q);A	Ty5(SB),X;l	X,Y;k	a1
A	F,m+0(FP)
A(q),Y;z	g<<8,J,J;u	J,U,J;K	O,J,I;K$32,G,H;A	L,G;M(Y)
A	m+0(FP),J
C	40(J),J;Q	J,a0
S(R)
a0:
S(R)
a1:A	Y,F;A	X,G;A	Ty1(SB),I;M	Tsig(SB);a2:M	Tbnd(SB);AD$0

TEXT ·Fn2309(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,64a;W$16,L,H;C	H,80(F);W$12,L,L;D	L,L;C	G,(J)(L);D	H,L;A$128,O;C	O,(J)(L);A	·_consts+104(SB),L;C(J)(L),G;C	G,68a;A$9614441,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37939(SB);C 32a,F
A	m+0(FP),F
C	40(F),J;N	J,a0;C	68a,G
C	l1+12(FP),I
A$128,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn2249(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A$10,G;C	68a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn37942(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a0;A$10,G;C	68a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn37942(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a1;a0:
S(R)
a1:C	64a,F;C	F,80(H)
S(R)

TEXT ·Fn23136(SB),$96-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;C	80(F),O;W$32,O,U;C	U,80(F);A	·_consts+664(SB),Y;A	·_consts+1104(SB),g;C(L)(Y),Y;C(L)(g),X;N	X,a0;A$28255024,X;C	X,(L)(g);a0:
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
C	O,76a;C	U,84a;C	Y,80a;P$76,Y;Aa	a1;A	Z,Y;a1:
A	F,m+0(FP)
A	·_consts+1112(SB),H;K	Y<<1,H,H;D	H,H;AC(L)(H),H;K$20,X,J;D	J,J;C(L)(J),I;A$26781896,J;K	J,H,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn37851(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;C	76a,L;W$16,L,O;D	O,O;C	F,(J)(O);W$20,L,O;D	O,O;W$24,L,U;D	U,U;W$28,L,L;D	L,L;C	84a,Y;D	Y,g
C	l2+16(FP),X
P$0,X;A$9844351,d;v	NE,X,d,X;C	X,(J)(O)
C	l1+12(FP),O
C	O,(J)(U);C	80a,O;C	O,(J)(L)
C	l3+20(FP),L
C	L,(J)(g);A	H,F
C	l0+8(FP),G
A$8633691,I;A	Y,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn22847(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a2
S(R)
a2:C	76a,F;C	F,80(H)
S(R)

TEXT ·Fn2323(SB),$16-24
E
A m+0(FP),F
A l0+8(FP),G
u$65280,G,I;AP$40,I,I;z	G<<56,I,I;u$16711680,G,H;u$4278190080,G,J;AP$8,J,J;z	H<<24,J,H;z	I,H,I;AL$8,G,H;u$4278190080,H,H;AL$24,G,J;u$16711680,J,J;z	H,J,H;AL$40,G,J;u$65280,J,J;z	G>>56,J,G;z	H,G,G;z	G,I,F
A F,r0+16(FP)
S(R)

TEXT ·Fn23394(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;W$16,L,O;C	O,80(F);K$4,G,O;D	O,O;K$8,G,U;D	U,U;C(J)(U),U;C(J)(O),Y;C	U,(J)(O);W$4,L,g;P	U,I;AW	a0;D	g,U;C	Z,(J)(U);T	af;a0:D	G,X;C(J)(X),X;K	X,I,X;D	X,d;c(J)(d),d;AF$4,d,$28,f;P$191,d;AK	a1;A$1,H;T	ad;a1:P$12,f;k	a3;K$1,I,d;P	d,U;AK	a2;D	g,U;C	Z,(J)(U);T	af;a2:K$1,X,X;D	X,X;c(J)(X),f;A$2,H;T	ad;a3:P$13,f;k	a5;K$2,I,d;P	d,U;AK	a4;D	g,U;C	Z,(J)(U);T	af;a4:K$2,X,d;D	d,d;c(J)(d),d;K$1,X,X;D	X,X;c(J)(X),X;z	X<<8,d,f;A$3,H;T	ad;a5:P$14,f;k	a7;K$4,I,d;P	d,U;AK	a6;D	g,U;C	Z,(J)(U);T	af;a6:K$4,X,d;D	d,d;c(J)(d),d;K$2,X,s;D	s,s;c(J)(s),s;K$1,X,r;D	r,r;c(J)(r),r;K$3,X,X;D	X,X;c(J)(X),X;Ac$24,r,$8,r;z	s<<16,r,s;z	X<<8,s,X;z	d,X,f;A$5,H;T	ad;a7:K$8,I,d;P	d,U;AK	a8;D	g,U;C	Z,(J)(U);T	af;a8:K$1,X,d;D	d,d;c(J)(d),d;Q	d,a9;D	g,U;C	Z,(J)(U);T	af;a9:K$2,X,d;D	d,d;c(J)(d),d;Q	d,aa;D	g,U;C	Z,(J)(U);T	af;aa:K$3,X,d;D	d,d;c(J)(d),d;Q	d,ab;D	g,U;C	Z,(J)(U);T	af;ab:K$4,X,d;D	d,d;c(J)(d),d;Q	d,ac;D	g,U;C	Z,(J)(U);T	af;ac:K$8,X,d;D	d,d;c(J)(d),d;K$6,X,s;D	s,s;c(J)(s),s;K$5,X,r;D	r,r;c(J)(r),r;K$7,X,X;D	X,X;c(J)(X),X;Ac$24,r,$8,r;z	s<<16,r,s;z	X<<8,s,X;z	X,d,f;A$9,H;ad:D	H,X;D	f,d;D	I,s;K	s,d,d;K	X,d,X;D	U,d;l	X,d;w	ae;K$40,G,d;D	d,d;C(J)(d),d;W	d,U,U;D	U,U;l	X,U;w	ae;A	Z,f;ae:D	g,U;C	f,(J)(U);af:
A	F,m+0(FP)
C	L,76a;C	Y,(J)(O);W$4,L,L;D	L,L;C(J)(L),L;K$40,G,O;D	O,O;A	O,80a;C(J)(O),J;K	J,L,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn23398(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,ag
S(R)
ag:A	32(J),G;A	80a,I;C(G)(I),H;K	H,F,F;C	F,(G)(I);C	76a,F;C	F,80(J)
S(R)

TEXT ·Fn23455(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;Q	I,a0;K$44,I,L;D	L,L;C	H,(J)(L);K$72,H,L;D	L,L;C	I,(J)(L);K$4,I,L;D	L,L;C(J)(L),O;A$16908288,U;z	U,O,U;C	U,(J)(L);AJ$2,O,a2;K$16,H,L;D	L,L;c(J)(L),J;P$167,J;t	a2;A$8562304,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn22913(SB)
A	m+0(FP),J
C	40(J),J;N	J,a1
S(R)
a0:D	G,L;C(J)(L),G;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn23323(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a2;a1:
S(R)
a2:
S(R)

TEXT ·Fn23485(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$120,G,L;D	L,L;C(J)(L),L;N	L,a0;A	G,L;a0:K$92,L,O;D	O,O;C(J)(O),U;C	H,Y;u$31,Y,Y;A$1,g;AP	Y,g,Y;AO	Y,U;k	a1;C	Y,g;z	g,U,U;C	U,(J)(O);P$1,H;k	a1
A	F,m+0(FP)
C	I,l1+12(FP)
C	L,68a;C	Y,64a;A	L,G;A F,8a;C G,16a;M ·gcasmFwdFn22931(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),J
C	l1+12(FP),I
C	68a,L;C	64a,Y;a1:K$88,L,F;D	F,F;C(J)(F),G;C	Y,H;z	H,G,G;C	G,(J)(F);K$20,L,F;D	F,F;c(J)(F),G;z	I,G,G;j	G,(J)(F)
S(R)
a2:
S(R)

TEXT ·Fn23486(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),O;K$108,G,U;D	U,U;C(O)(U),Y;K$112,G,g;D	g,g;C(O)(g),g;P	Y,g;AQ	a1
A	F,m+0(FP)
A	Z,H;A	Z,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn23055(SB);C 40a,F
A	m+0(FP),O
C	40(O),O;Q	O,a0;A	Z,F
C F,r0+16(FP)
S(R)
a0:
C F,r0+16(FP)
S(R)
a1:K$1,Y,H;C	H,(O)(U);K$104,G,G;D	G,G;C(O)(G),G;AP$2,Y,H;K	H<<2,H,H;K	G,H,G;K$1,G,H;D	H,H;A	Z,(O)(H);D	G,H;j	I,(O)(H);K$9,G,I;D	I,I;A	Z,(O)(I);K$16,G,G;D	G,G;C	Z,(O)(G);A	Y,F
C F,r0+16(FP)
S(R)

TEXT ·Fn23495(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),O;K$108,G,U;D	U,U;C(O)(U),Y;K$112,G,g;D	g,g;C(O)(g),g;P	Y,g;AQ	a1
A	F,m+0(FP)
A	Z,H;A	I,J;A	Z,L;A$9,I;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn23055(SB);C 40a,F
A	m+0(FP),O
C	40(O),O;Q	O,a0
S(R)
a0:
S(R)
a1:K$1,Y,F;C	F,(O)(U);K$104,G,F;D	F,F;C(O)(F),F;AP$2,Y,G;K	G<<2,G,G;K	F,G,F;K$16,F,G;D	G,G;C	Z,(O)(G);K$12,F,G;D	G,G;C	Z,(O)(G);K$8,F,G;D	G,G;C	I,(O)(G);D	F,F;A$9,G;A	G,(O)(F)
S(R)

TEXT ·Fn23561(SB),$112-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;C	80(F),O;W$32,O,U;C	U,80(F);K$24,I,Y;D	Y,Y;C	96(F),g;W	g,O,g;W$32,g,g;C(L)(Y),Y;P$65536,g;Ah	a0
A	F,m+0(FP)
C	O,76a;W$64,O,g;C	g,80(F);D	Y,g;C(L)(g),X;P$0,X;AU	a2
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
C	U,92a;A	g,96a;K$8,Y,Y;A	Z,X;T	a5;a0:M Hp1(SB);a1:AD$0;T	a1;a2:C	80(F),H;K$32,H,H;C	H,80(F);D	U,H;W$16,O,Y;D	Y,Y;W$8,O,g;D	g,g;W$24,O,X;D	X,X;A	Z,(L)(X);A	Z,(L)(H);A	Z,(L)(Y);C	J,(L)(g);A$15626,H;C	H,(L)(X);W$28,O,H;D	H,H;A$15659,J;C	J,(L)(H);A	U,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn23505(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a3
S(R)
a3:C	76a,F;C	F,80(H)
S(R)
a4:K$48,Y,Y;a5:P	X,H;t	aa;K$16,Y,d;D	d,d;K$13,Y,f;D	f,f;AC(L)(f),s;C(L)(d),r;AJ$7,s,a6;K	r<<2,J,AA;K$4,AA,AA;D	AA,AA;C(L)(AA),AA;N	AA,a7;a6:K$44,G,AM;D	AM,AM;C(L)(AM),AY;K$1,AY,Ag;C	Ag,(L)(AM);K	r<<2,J,r;K$4,r,r;D	r,r;C	AY,(L)(r);C(L)(d),r;K	r<<2,J,r;K$4,r,r;D	r,r;AC(L)(f),s;C(L)(r),AA;a7:C	AA,(L)(d);AJ$2,s,aa;K$44,Y,d;D	d,d;C(L)(d),d;D	d,d;C(L)(d),d;Q	d,aa;C	X,84a;C	Y,88a;T	a9;a8:
C	l0+8(FP),G
C	l3+20(FP),J
A	O,d;a9:C	d,80a;K$24,d,O;D	O,O;C(L)(O),H;A	J,I;A$-1,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn23729(SB)
A	m+0(FP),F
A	32(F),L;C	80a,O;K$44,O,O;D	O,O;C(L)(O),O;N	O,a8
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
C	76a,O;C	92a,U;C	88a,Y;A	96a,g;C	84a,X;aa:K$1,X,X;C(L)(g),d;P	X,d;AQ	a4;T	a2

TEXT ·Fn23641(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$4,G,H;D	H,H;C(I)(H),H;A$532480,J;AO	J,H;k	a1;a0:K$8,G,G;D	G,G;C(I)(G),G;K$4,G,G;D	G,G;c(I)(G),G;P$0,G;AH	EQ,F
C F,r0+16(FP)
S(R)
a1:AJ$19,H,a2;K$20,G,G;D	G,G;C(I)(G),G;K$8,G,G;T	a3;a2:D	G,H;c(I)(H),H;P$114,H;k	a0;K$12,G,G;a3:D	G,G;C(I)(G),G;K$4,G,H;D	H,H;C(I)(H),H;AO	J,H;k	a1;T	a0

TEXT ·Fn23648(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;C	80(F),L;W$16,L,O;C	O,80(F);K$7,I,U;D	U,U;c(J)(U),U;AN$6,U,a0;K$22,G,U;D	U,U;c(J)(U),U;AJ$5,U,a2;a0:C	L,68a;K$6,H,U;D	U,U;c(J)(U),U;AN$3,U,a1;D	G,U;C(J)(U),U;K$32,U,U;D	U,U;c(J)(U),U;AN$7,U,a2;a1:
A	F,m+0(FP)
D	O,L;C	I,(J)(L);A$9557081,I;A	O,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn22913(SB)
A	m+0(FP),J
C	40(J),L;N	L,a3;A	J,F;C	68a,L;a2:C	L,80(F)
S(R)
a3:
S(R)

TEXT ·Fn23798(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;K$8,G,J;D	J,J;C(H)(J),J;K$16,J,L;D	L,L;AI(H)(L),L;AJ$31,L,a0;K$8,J,J;D	J,J;C(H)(J),J;T	a1;a0:
C	G,l0+8(FP)
A	Z,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn23012(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a5;A	32(H),L
C	l0+8(FP),G
A	F,J;A	L,H
A	m+0(FP),F
a1:Q	J,a4;K$16,J,L;D	L,L;AC(H)(L),L;Q	L,a2;C	J,68a;A	J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn23002(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;A	32(F),I;C	68a,G;K$17,G,H;D	H,H;c(I)(H),H;A$144,J;AO	J,H;k	a3;A	G,J;A	I,H;a2:K$24,J,I;D	I,I;C(H)(I),I;Q	I,a4;A	J,G;a3:A F,8a;C G,16a;M ·gcasmFwdFn22978(SB)
A	m+0(FP),I
C	40(I),I;N	I,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn23836(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$8,G,L;D	L,L;C(J)(L),L;K$16,L,O;D	O,O;AI(J)(O),O;AJ$31,O,a0;K$8,L,F;D	F,F;C(J)(F),F;T	a1;a0:
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A$8,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn23012(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a4;A	32(H),J
C	l1+12(FP),I
C	l2+16(FP),H
a1:Q	I,a2;D	H,G;C(J)(G),G;K$16,G,G;D	G,G;AC(J)(G),G;A$6148914691236517205,I;AL	G,I,G;AJ$0,G,a3;a2:Q	F,a3;D	F,F;A(J)(F),G;K$1,G,G;A	G,(J)(F);a3:
S(R)
a4:
S(R)

TEXT ·Fn23838(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$8,G,L;D	L,L;C(J)(L),L;K$16,L,O;D	O,O;AI(J)(O),O;AJ$31,O,a0;K$8,L,F;D	F,F;C(J)(F),F;T	a1;a0:
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A$8,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn23012(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a4;A	32(H),J
C	l1+12(FP),I
C	l2+16(FP),H
a1:Q	I,a2;D	H,G;C(J)(G),G;K$16,G,G;D	G,G;AC(J)(G),G;A$6148914691236517205,I;AL	G,I,G;AJ$0,G,a3;a2:Q	F,a3;D	F,F;A(J)(F),G;W$1,G,G;A	G,(J)(F);a3:
S(R)
a4:
S(R)

TEXT ·Fn23889(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$8,G,L;D	L,L;C(J)(L),L;K$16,L,O;D	O,O;AI(J)(O),O;AJ$31,O,a0;K$8,L,I;D	I,I;C(J)(I),I;T	a1;a0:A$8,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn23012(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a4;A	32(H),J
C	l0+8(FP),G
C	l2+16(FP),H
A	F,I
A	m+0(FP),F
a1:Q	I,a2;C	I,60a;D	I,I;A	I,64a;C(J)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn22976(SB)
A	m+0(FP),F
C	40(F),I;N	I,a4;A	32(F),I
C	l2+16(FP),H
D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn22988(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;A	64a,J;C	F,(H)(J);Q	F,a3;C	60a,F;K$4,F,F;D	F,F;C(H)(F),G;K$1,G,G;C	G,(H)(F);a2:
S(R)
a3:A	I,F
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn22993(SB)
A	m+0(FP),I
C	40(I),I;N	I,a4
S(R)
a4:
S(R)

TEXT ·Fn24074(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A l3+24(FP),J
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a9;a0:A	32(F),O;W$32,L,L;C	L,80(F);K$40,I,L;D	L,L;C(O)(L),L;K$16,L,U;D	U,U;C(O)(U),O;n	56(F),(U,Y);l	Y,O;w	a8;K	O<<4,U,O;n(O),(O,q);A	Ty10(SB),U;l	U,O;k	a7
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A(q),O;A	L,I;M(O)
A	m+0(FP),L
C	40(L),O;N	O,a2;Q	F,a1;A	32(L),G;T	a4;a1:A	L,F
C	l0+8(FP),G
C	l1+12(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn24082(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a3;a2:A	Z,F
C F,r0+32(FP)
S(R)
a3:Q	F,a5;A	32(H),G;A	H,L;a4:
C	l1+12(FP),I
K$8,I,I;D	I,I;C	Z,(G)(I);T	a6;a5:A	H,L;A	Z,F;a6:C	80(L),G;K$32,G,G;C	G,80(L)
C F,r0+32(FP)
S(R)
a7:A	O,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:AD$0;T	a9

TEXT ·Fn24162(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C	80(F),L;C	L,64a;W$16,L,O;C	O,80(F);W$4,L,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn24163(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a1;N	F,a0;C	F,68a;A	32(L),O
C	l3+20(FP),H
D	H,U;C	Z,(O)(U)
C	l4+24(FP),J
D	J,U;C	Z,(O)(U)
C	l2+16(FP),I
D	I,U;C(O)(U),U;C	64a,Y;W$4,Y,Y;D	Y,Y;C(O)(Y),Y;K	Y,U,Y;K$4,I,g;D	g,g;P$0,U;v	NE,Y,Z,U;C	U,(O)(g);A	L,F
C	l0+8(FP),G
A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn24164(SB);C	68a,F
A	m+0(FP),L
a0:C	64a,G;C	G,80(L)
C F,r0+32(FP)
S(R)
a1:A	Z,F
C F,r0+32(FP)
S(R)

TEXT ·Fn24195(SB),$64-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
C l7+36(FP),Y
C	80(F),g;C	96(F),X;W	X,g,X;P$65536,X;AG	a0;M Hp1(SB);T	a4;a0:A	32(F),X;W$16,g,d;C	d,80(F);W$12,g,d;D	d,d;C	I,(X)(d);W$8,g,d;D	d,d;C	Y,(X)(d);W$4,g,d;D	d,d;K$20,G,f;C	f,(X)(d);K$16,G,d;D	d,d;K$12,G,f;D	f,f;C(X)(f),f;n	56(F),(s,r);C(X)(d),G;l	r,f;w	a3;K	f<<4,s,X;n(X),(X,q);A	Ty11(SB),d;l	d,X;k	a2
A	F,m+0(FP)
C	g,52a;A(q),X;W$12,g,I;A$15725,Y;M(X)
A	m+0(FP),g
C	40(g),X;Q	X,a1;A	Z,F
C F,r0+40(FP)
S(R)
a1:C	52a,G;C	G,80(g)
C F,r0+40(FP)
S(R)
a2:A	X,F;A	d,G;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;T	a4

TEXT ·Fn24308(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a6;a0:A	32(F),L;W$32,J,J;C	J,80(F);A	·_consts+1120(SB),J;C(L)(J),J;n	56(F),(L,O);l	O,J;w	a5;K	J<<4,L,J;n(J),(J,q);A	Ty0(SB),L;l	L,J;k	a4
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A(q),H;A$1,G;A$20,I;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),G;N	F,a1
C	l0+8(FP),I
D	I,I;C	Z,(G)(I);A$27,F;T	a2;a1:K$8,F,I;D	I,I
C	l2+16(FP),J
C	J,(G)(I);D	F,I
C	l1+12(FP),J
C	J,(G)(I)
C	l0+8(FP),I
D	I,I;C	F,(G)(I);A	Z,F;a2:C	80(H),G;K$32,G,G;C	G,80(H)
C F,r0+24(FP)
S(R)
a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;T	a6

TEXT ·Fn24321(SB),$64-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C	80(F),O;W$16,O,U;A	32(F),Y;C	U,80(F);N	I,a0;A$48,G;T	a2;a0:K$192,I,U;D	U,U;C(Y)(U),U;N	U,a1;A$48,G;T	a2;a1:W$4,O,g;D	g,g;C	Z,(Y)(g);D	U,X;C(Y)(X),X;K$52,X,X;D	X,X;C(Y)(X),Y;n	56(F),(X,d);l	d,Y;w	a5;K	Y<<4,X,Y;n(Y),(Y,q);A	Ty12(SB),X;l	X,Y;k	a4
A	F,m+0(FP)
C	H,l2+16(FP)
C	O,44a;A	g,48a;A(q),Y;W$4,O,O;A	G,I;A$8,H;A	J,L;A	U,G;A	O,J;M(Y)
A	m+0(FP),O
C	40(O),U;N	U,a3;A	32(O),G;A	48a,I;C(G)(I),I
C	l2+16(FP),H
D	H,H;P$0,I;AH	NE,I;j	I,(G)(H);A	F,G;A	O,F;C	44a,O;a2:C	O,80(F);A	G,F
C F,r0+24(FP)
S(R)
a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:A	Y,F;A	X,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);AD$0

TEXT ·Fn24336(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;P$1,I;AK	a0;A	32(F),O;K$16,G,U;D	U,U;C(O)(U),U;K	I<<2,U,U;K$192,U,U;D	U,U;C(O)(U),U;Q	U,a1
A	F,m+0(FP)
C	G,l0+8(FP)
T	a3;a0:A$43,F
C F,r0+16(FP)
S(R)
a1:A	Z,F;a2:
C F,r0+16(FP)
S(R)
a3:D	U,Y;C(O)(Y),Y;K$40,Y,Y;D	Y,Y;C(O)(Y),Y;A$16107,g;P	g,Y;t	a4;n	56(F),(O,g);l	g,Y;w	a7;K	Y<<4,O,O;n(O),(O,q);A	Ty12(SB),Y;l	Y,O;k	a6;C	U,52a;A(q),O;A	G,I;A$258,H;A	Z,J;A	Z,L;A	U,G;M(O)
A	m+0(FP),O
C	40(O),U;N	U,a5;N	F,a2;A	32(O),U;A	O,F
C	l0+8(FP),G
A	U,O;C	52a,U;a4:K$4,U,U;D	U,U;C(O)(U),U;N	U,a3;T	a1;a5:A	Z,F
C F,r0+16(FP)
S(R)
a6:A	O,F;A	Y,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);AD$0

TEXT ·Fn24342(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a2;A	32(F),I;K$20,G,G;D	G,G;C(I)(G),G;Q	G,a1;K$84,G,H;D	H,H;AC(I)(H),H;Q	H,a0;K$86,G,G;W$1,H,H;T	a5;a0:A	Z,F;T	a3;a1:A	Z,F;T	a3;a2:A	Z,F;a3:
C F,r0+16(FP)
S(R)
a4:K$2,G,G;W$1,H,H;a5:D	G,J;AC(I)(J),J;A$16383,L;P	L,J;AH	HI,J;AK	a6;N	H,a4;A	J,F;T	a3;a6:A	J,F;T	a3

TEXT ·Fn2437(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;A	I,G;A$9740302,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,a1
C	l1+12(FP),L
D	L,O;c(J)(O),O;Q	O,a0;K$1,L,U;A$8719849,F;A$43,G;T	a8;a0:A$8719849,F;A	Z,G;T	a6;a1:A$8623523,F;a2:
C	l0+8(FP),L
W$4,L,O;P$3,O;AK	a3;A	·_consts+112(SB),O;K	L,O,L;W$4,L,L;D	L,L;c(J)(L),L;T	a4;a3:A$1,L;a4:A	Z,G;A	L,I
C	l2+16(FP),J
A	F,L;A	H,F;A	L,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn10896(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a5
S(R)
a5:
S(R)
a6:D	F,O;c(J)(O),O;P	O,G;A$8719849,O;v	NE,L,O,F;T	a2;a7:K$1,U,U;W$1,G,G;A	Y,F;a8:D	F,Y;c(J)(Y),Y;P	Y,O;k	ab;Q	Y,aa;Q	G,a9;D	U,O;c(J)(O),O;K$1,F,Y;N	O,a7;A	Z,O;T	ac;a9:A	F,Y;T	ac;aa:A	F,Y;T	ac;ab:A	F,Y;ac:A	Y,F;A	O,G;T	a6

TEXT ·Fn24489(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),U;W$16,U,Y;A	32(F),g;C	Y,80(F);Q	G,a1;K$1075,G,Y;D	Y,Y;c(g)(Y),Y;AJ$6,Y,a1;K$2064,G,Y;D	Y,Y;C(g)(Y),X;Q	X,a0;K$4,X,X;D	X,X;C(g)(X),X;P$0,X;AU	a1;a0:
A	F,m+0(FP)
C	U,84a;W$4,U,U;D	U,U;C	H,(g)(U);C(g)(Y),U;A	Z,J;A	I,L;A	H,O;A	U,I;A	Z,H;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn24490(SB)
A	m+0(FP),U
C	40(U),Y;N	Y,a2;A	U,F;C	84a,U;a1:C	U,80(F)
S(R)
a2:
S(R)

TEXT ·Fn24513(SB),$48-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a5;a0:A	32(F),O;W$32,L,L;C	L,80(F);K$4,G,L;D	L,L;C(O)(L),U;Q	U,a1;D	G,Y;C(O)(Y),Y;Q	Y,a1;n	56(F),(O,g);l	g,Y;w	a4;K	Y<<4,O,O;n(O),(O,q);A	Ty3(SB),Y;l	Y,O;k	a3
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
A	L,32a;A(q),I;A	U,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),O;A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
A	32a,L;a1:K$8,G,U;D	U,U;C	H,(O)(U);C	I,(O)(L);D	G,G;C	J,(O)(G);C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a2:
S(R)
a3:A	O,F;A	Y,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;T	a5

TEXT ·Fn24622(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	aa;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$8,G,H;D	H,H;C(J)(H),H;Q	H,a3;K$8,H,H;D	H,H;C(J)(H),H;N	H,a1;A$1,H;T	a2;a1:K$8,H,L;D	L,L;C(J)(L),L;K$12,H,H;D	H,H;C(J)(H),H;P	L,H;AH	LS,H;a2:Q	H,a6;a3:K$4,G,H;D	H,H;C(J)(H),G;N	G,a4;A	Z,G;T	a7;a4:D	G,H;C(J)(H),H;K$28,H,H;D	H,H;C(J)(H),H;n	56(F),(J,L);l	L,H;w	a9;K	H<<4,J,H;n(H),(H,q);A	Ty0(SB),J;l	J,H;k	a8
A	F,m+0(FP)
A(q),H;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a5;A	F,G;A	H,F;T	a7;a5:A	Z,F
C F,r0+16(FP)
S(R)
a6:A$1,G;a7:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a8:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a9:M	Tbnd(SB);aa:AD$0;T	aa

TEXT ·Fn24647(SB),$80-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;C	80(F),O;W$16,O,U;C	U,80(F);K$8,G,Y;D	Y,Y;C(L)(Y),Y;C	Y,64a;P$101,J;AK	a0;A	·_consts+1128(SB),g;K	J<<2,g,g;D	g,g;C(L)(g),g;T	a1;a0:A$8646096,g;a1:
A	F,m+0(FP)
C	O,68a;W$12,O,O;D	O,O;C	g,(L)(O);D	U,O;C	J,(L)(O);A	I,G;A$9519842,I;A	U,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn24486(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2;A	32(F),J;C	64a,L;D	L,L;C(J)(L),G
C	l2+16(FP),L
K$140,L,L;D	L,L;C(J)(L),I;A$5,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn25526(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a3;a2:
S(R)
a3:A	32(J),F
C	l2+16(FP),G
K$144,G,G;D	G,G;c(F)(G),I;z$6,I,I;j	I,(F)(G);C	68a,F;C	F,80(J)
S(R)

TEXT ·Fn24705(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;C	80(F),L;C	L,72a;W$16,L,O;C	O,80(F);W$4,L,L;D	L,L;C	H,(J)(L);A	I,G;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn24728(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;N	F,a0;A$27,F;T	a4;a0:C	F,76a;A	32(H),J
C	l0+8(FP),L
D	L,L;A	L,80a;C(J)(L),G;A	F,I;A	H,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn25067(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;A	32(H),J;Q	F,a1;A	80a,G;C	F,(J)(G);A	Z,F;T	a4;a1:A	·_consts+1136(SB),L;C(J)(L),J;n	56(H),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(F,q);A	Ty3(SB),G;l	G,F;k	a5;A(q),I;A	H,F;C	76a,G;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:A	I,H;A$27,F;a4:C	72a,G;C	G,80(H)
C F,r0+24(FP)
S(R)
a5:A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn24757(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),L;C	L,64a;W$16,L,O;C	O,80(F);W$8,L,O;C	O,68a;W$12,L,J;A	G,I;A$10,H;A	O,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn24345(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a2;A	32(L),O
C	l0+8(FP),G
N	G,a0;C	64a,G;T	a4;a0:N	F,a1;C	64a,G;T	a4;a1:A	L,F;A$1000,I;A	Z,H;A$1,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn24756(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;Q	O,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	32(L),O;C	64a,G;W$12,G,I;D	I,I;C	F,(O)(I);a4:W$4,G,I;D	I,I;AC(O)(I),I;Q	I,a5;C	68a,H;D	H,H;C(O)(H),H;Q	H,a5;D	H,J;C(O)(J),J;A$764702,U;P	U,J;k	a5;K$84,H,H;D	H,H;AC(O)(H),J;P	I,J;AW	a5;W$1,I,I;AI	I,(O)(H);a5:W$12,G,I;D	I,I;C(O)(I),F;C	G,80(L)
C F,r0+16(FP)
S(R)

TEXT ·Fn24825(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),J;W$32,H,H;C	H,80(F);A	·_consts+1120(SB),H;C(J)(H),H;n	56(F),(J,L);l	L,H;w	a6;K	H<<4,J,H;n(H),(H,q);A	Ty0(SB),J;l	J,H;k	a5
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),H;A$1,G;A$16,I;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a2;N	F,a1;A$27,G;T	a4;a1:A	32(H),L;K$8,F,O;D	O,O;A$-1,U;C	U,(L)(O)
C	l0+8(FP),G
A$8398663,I;A$16298,J;A	F,L;A	H,F;A	L,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn24522(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;Q	O,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:P$0,F;A$27,G;v	NE,G,Z,G;A	L,H;a4:C	80(H),I;K$32,I,I;C	I,80(H);A	G,F
C F,r0+16(FP)
S(R)
a5:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn24878(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;c(H)(J),J;W$48,J,L;u$255,L,L;P$9,L;Aa	a0;A$1,G;T	a2;a0:K$1,G,G;D	G,G;c(H)(G),G;W$48,G,L;u$255,L,L;P$9,L;AK	a1;A	·_consts+1144(SB),L;K	J,L,J;D	J,J;c(H)(J),J;K	G,L,G;D	G,G;c(H)(G),G;D	I,I;Ac$1,J,$4,J;K	J<<2,J,J;u$15,G,G;K	G,J,G;C	G,(H)(I);a1:AH	HI,G;a2:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn24931(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a9;a0:A	32(F),L;W$32,J,J;C	J,80(F);K$4,H,J;D	J,J;A	·_consts+1136(SB),O;C(L)(O),O;n	56(F),(U,Y);C(L)(J),G;l	Y,O;w	a8;K	O<<4,U,L;n(L),(L,q);A	Ty3(SB),O;l	O,L;k	a7
A	F,m+0(FP)
C	H,l2+16(FP)
A	J,32a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H;A	32a,J;C	Z,(H)(J)
C	l2+16(FP),J
K$8,J,L;D	L,L;A	·_consts+1136(SB),O;C(H)(O),O;n	56(F),(U,Y);C(H)(L),G;l	Y,O;w	a6;K	O<<4,U,H;n(H),(H,q);A	Ty3(SB),O;l	O,H;k	a5;A	L,32a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H;A	32a,J;C	Z,(H)(J);A	·_consts+1136(SB),J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a3;A(q),I
C	l2+16(FP),G
M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:
S(R)
a2:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a3:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:A	H,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:AD$0;T	a9

TEXT ·Fn24957(SB),$16-36
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
A l2+24(FP),H
C l3+32(FP),J
A	32(F),F;K$16,G,L;D	L,L;A	I,(F)(L);D	G,L;A	I,(F)(L);K$48,G,L;D	L,L;A	Z,(F)(L);K$32,G,L;D	L,L;A$1000000,O;A	O,(F)(L);K$24,G,L;D	L,L;A	H,(F)(L);K$8,G,L;D	L,L;A	H,(F)(L);K$40,G,H;D	H,H;A	I,(F)(H);D	J,I;A(F)(I),I;K$56,G,H;D	H,H;A	I,(F)(H);K$8,J,I;D	I,I;A(F)(I),I;K$64,G,H;D	H,H;A	I,(F)(H);K$72,G,G;D	G,G;c(F)(G),I;u$254,I,I;j	I,(F)(G)
S(R)

TEXT ·Fn25039(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$208,G,H;D	H,H;C(J)(H),H;N	H,a1;A	Z,G;T	a5;a1:
A	F,m+0(FP)
C	G,l0+8(FP)
T	a3;a2:A	H,F
C	l0+8(FP),G
A	L,H;a3:D	H,L;C(J)(L),L;K$32,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a8;K	J<<4,L,J;n(J),(J,q);A	Ty0(SB),L;l	L,J;k	a7;C	H,36a;A(q),J;A	H,I;M(J)
A	m+0(FP),H
C	40(H),J;N	J,a6;N	F,a4;A	32(H),J;C	36a,L;K$4,L,L;D	L,L;C(J)(L),L;N	L,a2;a4:A	F,G;A	H,F;a5:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a6:A	Z,F
C F,r0+16(FP)
S(R)
a7:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn25070(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:W$32,H,H;C	H,80(F);Q	G,a1
A	F,m+0(FP)
T	a3;a1:C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a2:A	32(F),L;a3:K$4,G,H;D	H,H;C(L)(H),H;D	G,J;A	·_consts+1136(SB),O;C(L)(O),O;n	56(F),(U,Y);C(L)(J),L;l	Y,O;w	a8;K	O<<4,U,O;n(O),(O,q);A	Ty3(SB),U;l	U,O;k	a7;C	G,40a;C	H,44a;A	J,48a;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a4;A	32(F),H;A	48a,J;C	Z,(H)(J);A	·_consts+1136(SB),J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a6;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a5;A(q),I;C	40a,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a4;C	44a,G;N	G,a2;T	a1;a4:
S(R)
a5:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	O,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn25071(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;N	G,a0;A$1,F;T	a2;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;Q	F,a1
A	m+0(FP),I
A	32(I),I;W$1,F,H
C	l0+8(FP),G
T	a4;a1:A$1,F;a2:
C F,r0+16(FP)
S(R)
a3:K$1,G,G;W$1,H,H;a4:D	G,J;j(I)(J),J;P$0,J;AH	GE,L;AN$31,J,a5;N	H,a3;A	L,F;T	a2;a5:A	L,F;T	a2

TEXT ·Fn25094(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),I;C	96(F),H;W	H,I,H;P$65536,H;AG	a0;M Hp1(SB);T	a5;a0:A	32(F),H;W$32,I,I;C	I,80(F);K$8,G,I;D	I,I;C(H)(I),J;Q	J,a1
A	F,m+0(FP)
A	I,64a;C	J,60a;K$36,J,G;A F,8a;C G,16a;M ·gcasmFwdFn24796(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;C	60a,I;K$40,I,G;A F,8a;C G,16a;M ·gcasmFwdFn24664(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;C	60a,I;K$4,I,G;A F,8a;C G,16a;M ·gcasmFwdFn24276(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),H;A	·_consts+1136(SB),J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a3;A(q),I;C	60a,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),H;A	I,F;A	64a,I;a1:C	Z,(H)(I);C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a2:
S(R)
a3:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:T	a5

TEXT ·Fn25108(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	G,a0;Q	I,a0;A	32(F),H;A	Z,F;T	a3;a0:z	G,I,G;P$0,G;AH	NE,G;a1:A	G,F
C F,r0+16(FP)
S(R)
a2:K$1,G,G;K$1,I,I;A	O,F;a3:D	I,J;c(H)(J),J;D	G,L;c(H)(L),L;AV	L,J,O;j	O,O;z	F,O,O;Q	L,a4;N	J,a2;A	O,G;T	a1;a4:A	O,G;T	a1

TEXT ·Fn25162(SB),$16-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),F;K$60,G,I;D	I,I;C	Z,(F)(I);K$52,G,I;D	I,I;A	Z,(F)(I);K$44,G,I;D	I,I;A	Z,(F)(I);K$36,G,I;D	I,I;A	Z,(F)(I);K$28,G,I;D	I,I;A	Z,(F)(I);K$20,G,I;D	I,I;A	Z,(F)(I);K$12,G,I;D	I,I;A	Z,(F)(I);K$62,G,I;D	I,I;A$3,H;j	H,(F)(I);K$8,G,I;D	I,I;K$52,G,H;C	H,(F)(I);K$4,G,I;D	I,I;K$44,G,H;C	H,(F)(I);D	G,I;K$12,G,G;C	G,(F)(I)
S(R)

TEXT ·Fn25170(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;D	G,J;C(H)(J),L;Q	L,a0
A	F,m+0(FP)
C	G,l0+8(FP)
A	J,48a;T	a2;a0:K$40,G,F;D	F,F;A	Z,(H)(F);K$32,G,F;D	F,F;A	Z,(H)(F);K$24,G,F;D	F,F;A	Z,(H)(F);K$16,G,F;D	F,F;A	Z,(H)(F);K$8,G,F;D	F,F;A	Z,(H)(F);A	Z,(H)(J)
S(R)
a1:
C	l0+8(FP),G
A	48a,J;C	44a,L;a2:D	L,O;C(H)(O),O;A	·_consts+1136(SB),U;C(H)(U),H;n	56(F),(U,Y);l	Y,H;w	a5;K	H<<4,U,H;n(H),(H,q);A	Ty3(SB),U;l	U,H;k	a4;C	O,44a;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),H;C	44a,G;N	G,a1
C	l0+8(FP),G
A	48a,J;T	a0;a3:
S(R)
a4:A	H,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);AD$0

TEXT ·Fn25316(SB),$64-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a4;a0:A	32(F),L;W$32,J,J;C	J,80(F);K$8,G,J;D	J,J;C(L)(J),O;K$36,O,U;D	U,U;D	O,O;C(L)(U),Y;C	I,(L)(U);C(L)(O),O;K$48,O,O;D	O,O;C(L)(O),L;n	56(F),(O,U);l	U,L;w	a3;K	L<<4,O,L;n(L),(L,q);A	Ty8(SB),O;l	O,L;k	a2
A	F,m+0(FP)
A	J,48a;C	Y,44a;A(q),J;M(J)
A	m+0(FP),J
C	40(J),L;Q	L,a1;A	Z,F
C F,r0+24(FP)
S(R)
a1:A	32(J),G;A	48a,I;C(G)(I),I;K$36,I,I;D	I,I;C	44a,H;C	H,(G)(I);C	80(J),G;K$32,G,G;C	G,80(J)
C F,r0+24(FP)
S(R)
a2:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;T	a4

TEXT ·Fn25348(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	ab;a0:A	32(F),J;W$32,H,H;C	H,80(F);D	I,H;A	·_consts+1136(SB),L;C(J)(L),L;n	56(F),(O,U);C(J)(H),G;l	U,L;w	aa;K	L<<4,O,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a9
A	F,m+0(FP)
C	I,l1+12(FP)
A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H
C	l1+12(FP),J
K$28,J,L;D	L,L;A	·_consts+1136(SB),O;C(H)(O),O;n	56(F),(U,Y);C(H)(L),G;l	Y,O;w	a8;K	O<<4,U,H;n(H),(H,q);A	Ty3(SB),L;l	L,H;k	a7;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H
C	l1+12(FP),J
K$20,J,L;D	L,L;A	·_consts+1136(SB),O;C(H)(O),O;n	56(F),(U,Y);C(H)(L),G;l	Y,O;w	a6;K	O<<4,U,H;n(H),(H,q);A	Ty3(SB),L;l	L,H;k	a5;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H;A	·_consts+1136(SB),J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a3;A(q),I
C	l1+12(FP),G
M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:
S(R)
a2:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a3:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);aa:M	Tbnd(SB);ab:AD$0;T	ab

TEXT ·Fn25349(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a3
A	F,m+0(FP)
A	32(F),H;K$36,G,J;D	J,L;C(H)(L),L;N	L,a0;D	G,J;A	·_consts+1136(SB),L;C(H)(L),L;n	56(F),(O,U);C(H)(J),H;l	U,L;w	ab;K	L<<4,O,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	aa
C	G,l0+8(FP)
A(q),I;A	H,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H
C	l0+8(FP),J
K$28,J,L;D	L,L;A	·_consts+1136(SB),O;C(H)(O),O;n	56(F),(U,Y);C(H)(L),G;l	Y,O;w	a9;K	O<<4,U,H;n(H),(H,q);A	Ty3(SB),L;l	L,H;k	a8;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H
C	l0+8(FP),J
K$20,J,L;D	L,L;A	·_consts+1136(SB),O;C(H)(O),O;n	56(F),(U,Y);C(H)(L),G;l	Y,O;w	a7;K	O<<4,U,H;n(H),(H,q);A	Ty3(SB),L;l	L,H;k	a6;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H;A	·_consts+1136(SB),J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a5;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a4;A(q),I
C	l0+8(FP),G
M(I)
A	m+0(FP),I
C	40(I),I;N	I,a1;T	a3;a0:A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn24677(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a2;a1:
S(R)
a2:
S(R)
a3:
S(R)
a4:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a9:M	Tbnd(SB);aa:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);ab:M	Tbnd(SB);AD$0

TEXT ·Fn25362(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),L;W$32,J,J;C	J,80(F);D	H,J;A	·_consts+1136(SB),O;C(L)(O),O;n	56(F),(U,Y);C(L)(J),G;l	Y,O;w	a6;K	O<<4,U,L;n(L),(L,q);A	Ty3(SB),O;l	O,L;k	a5
A	F,m+0(FP)
C	H,l2+16(FP)
A	J,48a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	48a,H;C	Z,(I)(H)
C	l2+16(FP),I
K$20,I,G;A F,8a;C G,16a;M ·gcasmFwdFn25153(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1
C	l2+16(FP),I
K$4,I,G;A F,8a;C G,16a;M ·gcasmFwdFn25153(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H;A	·_consts+1136(SB),J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a3;A(q),I
C	l2+16(FP),G
M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:
S(R)
a2:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a3:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn25402(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;C	80(F),L;C	L,64a;W$32,L,O;C	O,68a;C	O,80(F);W$16,L,O;D	O,O;C	Z,(J)(O);W$16,L,H;A$3,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn14043(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;AJ$31,F,a0;A$-1,F;T	a3;a0:AJ$2,F,a1;A	Z,F;T	a3;a1:A	32(J),L;C	68a,H;D	H,O;z$4,F,U;C	U,(L)(O);A	J,F
C	l0+8(FP),G
A$4,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn14043(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:C	64a,G;C	G,80(J)
C F,r0+16(FP)
S(R)

TEXT ·Fn25425(SB),$144-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;C	80(F),L;C	L,96a;W$48,L,O;C	O,100a;C	O,80(F);A	·_consts+1152(SB),O;C(J)(O),G;W$40,L,H;C	H,108a;A$1,I;A F,8a;C G,16a;A I,24a;C H,32a;M ·gcasmFwdFn37745(SB);C 40a,F
A	m+0(FP),J
A	32(J),L;Q	F,a0;A	·_consts+664(SB),O;C	F,(L)(O);C	96a,O;A$-1,F;T	a1;a0:C	96a,O;W$16,O,U;W$4,O,Y;D	Y,Y;C	Z,(L)(Y);W$40,O,Y;D	Y,Y;A(L)(Y),Y;D	U,U;W$8,O,g;D	g,g;AL$1,Y,X;A$-8543223759426509416,d;UMULH	d,X,X;AL$28,X,X;A$1000000000,d;MSUB	X,Y,d,Y;A	X,(L)(U);C	Y,(L)(g);A	Z,F;a1:W$32,O,U;C	U,80(J);Q	F,a3;C	100a,Y;C	Y,80(J);P$32,O;t	a2;C	U,104a;W$40,O,O;D	O,O;A	O,120a;A	Z,(L)(O);A	J,F;A	Z,G;A$1000,I;C	108a,H;A F,8a;C G,16a;A I,24a;C H,32a;M ·gcasmFwdFn37745(SB);C 40a,F
A	m+0(FP),J
A	32(J),L;A	120a,O;A(L)(O),O;C	104a,U;D	U,Y;C	96a,g;W$24,g,X;D	X,X;AL$1,O,d;A$-8543223759426509416,f;UMULH	f,d,d;AL$28,d,d;A$1000000000,f;MSUB	d,O,f,O;D	O,O;A$2199023256,f;MUL	f,O,O;AL$41,O,O;A	d,(L)(Y);A	O,(L)(X);A	g,O;a2:C	U,80(J);D	U,F;W$24,O,G;D	G,G;A(L)(F),F;C(L)(G),G;T	a4;a3:A	L,128a;W$16,O,I;D	I,I;W$8,O,H;D	H,H;C(L)(H),F;A(L)(I),I;A	I,112a;A$1000,G;Q G,gcasmdivs476;AE$1,G;t gcasmdivs476;An G,F,F;B gcasmdivd476;gcasmdivs476:V(F,G),8a;M Hp57(SB);C 16a,F;gcasmdivd476:
A	m+0(FP),J
C	96a,O;A	128a,L;A	F,G;A	112a,F;a4:
C	l0+8(FP),I
K$8,I,H;D	H,H;C	G,(L)(H);D	I,G;A	F,(L)(G);C	O,80(J)
S(R)

TEXT ·Fn25426(SB),$48-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;A(H)(J),J;D	I,L;A(H)(L),L;W	L,J,J;A$9223372036854774,L;l	L,J;AQ	a1;Aq	L,J;AG	a0;A$-9223372036854775808,F
A F,r0+16(FP)
S(R)
a0:A	J,32a;K$8,G,J;D	J,J;C(H)(J),J;K$8,I,I;D	I,I;C(H)(I),I;W	I,J,F;A$1000,G;Q G,gcasmdivs132;AE$1,G;t gcasmdivs132;An G,F,F;B gcasmdivd132;gcasmdivs132:V(F,G),8a;M Hp57(SB);C 16a,F;gcasmdivd132:C	F,I;A	32a,H;A$1000,J;MADD	H,I,J,F
A F,r0+16(FP)
S(R)
a1:A$9223372036854775807,F
A F,r0+16(FP)
S(R)

TEXT ·Fn25427(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;A(H)(J),J;D	I,L;A(H)(L),L;W	L,J,J;A$9223372036853,L;l	L,J;AQ	a1;Aq	L,J;AG	a0;A$-9223372036854775808,F
A F,r0+16(FP)
S(R)
a0:K$8,G,G;D	G,G;C(H)(G),G;K$8,I,I;D	I,I;C(H)(I),I;A$1000000,H;MADD	J,G,H,G;W	I,G,F
A F,r0+16(FP)
S(R)
a1:A$9223372036854775807,F
A F,r0+16(FP)
S(R)

TEXT ·Fn25475(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),U;K$1624,G,Y;D	Y,Y;c(U)(Y),g;AJ$0,g,a0;A	Z,F;T	a3;a0:
A	F,m+0(FP)
A	Y,96a;K$1500,G,g;D	g,g;K$492,G,X;D	X,X;C(U)(g),g;A$15,d;C	d,(U)(X);N	H,a1;A	Z,J;T	a2;a1:
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	g,92a;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	92a,g;A	F,J
A	m+0(FP),F
a2:A	J,L;A$1,O;A	H,J;A	I,H;A	g,I;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn25474(SB);C 40a,F
A	m+0(FP),U
C	40(U),Y;N	Y,a4;N	F,a3;A	32(U),G;A	96a,I;c(G)(I),H;z$1,H,H;j	H,(G)(I);A	Z,F;a3:
C F,r0+24(FP)
S(R)
a4:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn25518(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$1624,G,H;D	H,H;c(I)(H),H;A	H,J;AJ$1,J,a0;A	Z,G;T	a3;a0:K$24,G,J;D	J,J;C(I)(J),J;K$1452,G,L;D	L,L;C(I)(L),L;P	J,L;t	a1;A$1,G;T	a3;a1:K$1623,G,J;D	J,J;c(I)(J),J;u$8,H,L;z	L,J,J;N	J,a2;K$56,G,J;D	J,J;C(I)(J),J;Q	J,a2;K$1548,G,J;D	J,J;C(I)(J),J;K$1432,G,G;D	G,G;C(I)(G),G;P	J,G;w	a2;A$1,G;T	a3;a2:AO$12,H;AH	EQ,G;a3:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn25668(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:W$32,H,H;C	H,80(F);Q	I,a3;D	I,I;C(L)(I),H;Q	H,a3
A	F,m+0(FP)
C	G,l0+8(FP)
A	I,48a;K$8,H,I;D	I,I;C(L)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn18030(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H
C	l0+8(FP),I
K$12,I,J;D	J,J;C(H)(J),J;n	56(F),(L,O);A	48a,U;C(H)(U),G;l	O,J;w	a5;K	J<<4,L,H;n(H),(H,q);A	Ty6(SB),J;l	J,H;k	a4;A(q),H;M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	32(H),G;A	48a,I;C	Z,(G)(I);A	H,F;a3:C	80(F),G;K$32,G,G;C	G,80(F);A	Z,F
C F,r0+16(FP)
S(R)
a4:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn25674(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
A	32(F),U;D	O,O;C(U)(O),G;D	H,H;A	H,80a;C(U)(H),H;C	H,68a;K$16,G,O;D	O,O;A	O,72a;C	H,(U)(O);K$12,G,H;D	H,H;C	I,(U)(H);K$4,G,H;D	H,H;C	L,(U)(H);D	G,H;C	J,(U)(H);A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn14998(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a1;N	F,a0;A	32(H),J;A	72a,L;C(J)(L),L;N	L,a3;a0:A	H,F
C	l0+8(FP),G
A$-29,I;A$8911354,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn25714(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;Q	J,a2;a1:A	Z,F
C F,r0+32(FP)
S(R)
a2:
C F,r0+32(FP)
S(R)
a3:C	68a,G;W	L,G,G;A	80a,I;C	G,(J)(I);A	Z,F
C F,r0+32(FP)
S(R)

TEXT ·Fn25676(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a8;a0:A	32(F),L;W$32,J,J;C	J,80(F);D	H,H;C(L)(H),J;Q	J,a5
A	F,m+0(FP)
C	G,l0+8(FP)
A	H,80a;C	J,76a;Q	I,a1;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn14995(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),H;T	a2;a1:A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn15010(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),H;a2:
C	l0+8(FP),I
K$12,I,J;D	J,J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a7;K	H<<4,J,H;n(H),(H,q);A	Ty6(SB),G;l	G,H;k	a6;A(q),H;C	76a,G;M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a4;a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:A	32(H),L;A	H,F;A	80a,H;a5:C	Z,(L)(H);C	80(F),G;K$32,G,G;C	G,80(F);A	Z,F
C F,r0+24(FP)
S(R)
a6:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn25717(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,G;A(I)(G),G;u$65280,G,I;AP$40,I,I;z	G<<56,I,I;u$16711680,G,H;u$4278190080,G,J;AP$8,J,J;z	H<<24,J,H;z	I,H,I;AL$8,G,H;u$4278190080,H,H;AL$24,G,J;u$16711680,J,J;z	H,J,H;AL$40,G,J;u$65280,J,J;z	G>>56,J,G;z	H,G,G;z	G,I,F
A F,r0+16(FP)
S(R)

TEXT ·Fn25799(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;C	80(F),J;W$16,J,L;C	L,80(F);W$4,J,L;D	L,L;C	Z,(H)(L);W$8,J,O;D	O,O;C	Z,(H)(O);W$4,J,U;W$8,J,Y;D	U,U;D	Y,Y;C(H)(Y),g;C(H)(U),X;P	g,I;Aa	a0;T	a4;a0:C	g,(H)(Y);C	X,(H)(U);AF$3,X,$29,U;AN$0,U,a1;A	Z,G;T	a3;a1:C(H)(O),O;P	O,I;t	a2;K	O,G,G;D	G,G;c(H)(G),G;Q	G,a2;A	Z,G;T	a3;a2:C(H)(L),G;a3:C	J,80(F);A	G,F
C F,r0+16(FP)
S(R)
a4:K	g,G,d;D	d,d;c(H)(d),d;W$43,d,d;u$255,d,f;P$58,f;AK	a0;D	d,d;A$288230376218853357,s;AL	d,s,d;AJ$0,d,a0;A	·_consts+1160(SB),d;K	f<<1,d,d;D	d,d;AC(H)(d),d;u$60,d,f;u$3,X,r;z	f,r,f;W$4,f,f;C	f,f;l$29,f;AK	a0;A$·Fn25799_jt248(SB),r;D f,AB;A(r)(AB<<3),AB;T(AB);AZ$0xD29CB39B;AZ$0xF2ABD1BB;AZ$0xF2C1D21B;T a5;AZ$0xD2928B3B;AZ$0xF2A998FB;AZ$0xF2D5975B;T a0;AZ$0xD28961DB;AZ$0xF2ABD6DB;AZ$0xF2D3D21B;T a6;AZ$0xD290F63B;AZ$0xF2ABD71B;AZ$0xF2D4521B;T a7;AZ$0xD29EBDFB;AZ$0xF2AC7D1B;AZ$0xF2C7321B;T a9;AZ$0xD280391B;AZ$0xF2AC7CDB;AZ$0xF2D9321B;T aa;AZ$0xD285F9BB;AZ$0xF2AC7DFB;AZ$0xF2C9321B;T ab;AZ$0xD281F13B;AZ$0xF2AC799B;AZ$0xF2C7321B;T ad;AZ$0xD280065B;AZ$0xF2AC793B;AZ$0xF2D7321B;T ae;a5:AO$60,X;k	a0;z	d,X,X;T	af;a6:AO$60,X;k	a0;z$4,X,X;T	af;a7:AJ$4,X,a8;u$384,X,f;A$17,r;z	r,f,X;a8:z	d,X,d;z$64,d,X;T	af;a9:z	d,X,d;z$64,d,X;T	af;aa:A$72,d;z	d,X,X;T	af;ab:AN$4,X,a0;AJ$3,X,ac;z	d,X,X;T	af;ac:u$448,X,f;z	f,d,d;z$1,d,X;T	af;ad:AJ$3,X,a0;u$448,X,d;z$2,d,X;T	af;ae:AJ$3,X,a0;u$448,X,d;z$2,d,X;af:K$1,g,g;P	g,I;k	a4;A	I,g;T	a0

TEXT ·Fn25813(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;Ah	ad
A	F,m+0(FP)
C	H,52a;W$224,H,J;C	J,80(F);Q	G,ac;K$388,G,O;D	O,O;C(L)(O),O;AF$24,O,$8,U;W$123,U,Y;W$91,U,g;AE$58,Y;AH	HS,Y;P$5,g;AH	HI,g;AO	g,Y;k	a0;W$221,H,Y;D	Y,Y;A$93,g;j	g,(L)(Y);AF$24,O,$4,Y;A	·_consts+1168(SB),X;K	X,Y,Y;D	Y,Y;c(L)(Y),Y;W$222,H,X;D	X,X;j	Y,(L)(X);D	O,Y;A	·_consts+1168(SB),X;K	Y>>28,X,Y;D	Y,Y;c(L)(Y),Y;W$223,H,X;D	X,X;j	Y,(L)(X);A$91,U;A$4,Y;T	a1;a0:A$93,g;A$1,Y;a1:D	J,X;j	U,(L)(X);AF$16,O,$8,U;W$123,U,X;AE$58,X;AW	a2;W$91,U,U;P$6,U;w	a3;a2:K	H,Y,U;W$224,U,X;D	X,X;A$91,d;j	d,(L)(X);W$221,U,X;D	X,X;j	g,(L)(X);AF$16,O,$4,X;A	·_consts+1168(SB),f;K	f,X,X;D	X,X;c(L)(X),X;W$222,U,f;D	f,f;j	X,(L)(f);AF$20,O,$4,X;A	·_consts+1168(SB),f;K	f,X,X;D	X,X;c(L)(X),X;W$223,U,U;D	U,U;j	X,(L)(U);K$4,Y,U;T	a4;a3:AF$16,O,$16,X;K	H,Y,d;W$224,d,d;D	d,d;j	X,(L)(d);K$1,Y,U;A$91,d;a4:AF$8,O,$8,Y;W$123,Y,X;AE$58,X;AW	a5;W$91,Y,Y;P$6,Y;w	a6;a5:K	H,U,Y;W$224,Y,X;D	X,X;j	d,(L)(X);W$221,Y,X;D	X,X;j	g,(L)(X);AF$8,O,$4,X;A	·_consts+1168(SB),f;K	f,X,X;D	X,X;c(L)(X),X;W$222,Y,f;D	f,f;j	X,(L)(f);AF$12,O,$4,X;A	·_consts+1168(SB),f;K	f,X,X;D	X,X;c(L)(X),X;W$223,Y,Y;D	Y,Y;j	X,(L)(Y);K$4,U,U;T	a7;a6:AF$8,O,$24,Y;K	H,U,X;W$224,X,X;D	X,X;j	Y,(L)(X);K$1,U,U;a7:u$255,O,Y;W$123,Y,X;AE$58,X;AW	a8;W$91,Y,Y;P$6,Y;w	a9;a8:K	H,U,Y;W$224,Y,X;D	X,X;j	d,(L)(X);W$221,Y,X;D	X,X;j	g,(L)(X);u$15,O,g;A	·_consts+1168(SB),X;K	X,g,g;D	g,g;c(L)(g),g;W$222,Y,X;D	X,X;j	g,(L)(X);AF$4,O,$4,O;A	·_consts+1168(SB),g;K	g,O,O;D	O,O;c(L)(O),O;W$223,Y,Y;D	Y,Y;j	O,(L)(Y);K$4,U,O;T	aa;a9:K	H,U,Y;W$224,Y,Y;D	Y,Y;j	O,(L)(Y);K$1,U,O;aa:K	H,O,U;W$224,U,Y;Q	I,ab;D	Y,Y;A$8250,g;AI	g,(L)(Y);A$-195,Y;T	am;ab:D	Y,O;j	Z,(L)(O);T	ah;ac:A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn25809(SB)
A	m+0(FP),I
C	40(I),H;Q	H,ag;T	af;ad:M Hp1(SB);ae:AD$0;T	ae;af:
S(R)
ag:C	52a,F;C	F,80(I)
S(R)
ah:K$180,G,O;D	O,O;C(L)(O),L;Q	L,ai;n	56(F),(O,U);l	U,L;w	ak;K	L<<4,O,L;n(L),(L,q);A	Ty6(SB),O;l	O,L;k	aj;A(q),H;A	J,I;M(H)
A	m+0(FP),H
C	40(H),J;N	J,af;A	H,I;T	ag;ai:A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn25809(SB)
A	m+0(FP),I
C	40(I),H;N	H,af;T	ag;aj:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);ak:M	Tbnd(SB);al:K$3,Y,Y;am:K	I,Y,g;K$195,g,X;D	X,X;c(L)(X),X;A	X,d;Q	d,ap;K	U,Y,d;W$27,d,f;D	f,f;j	X,(L)(f);K$196,g,X;D	X,X;c(L)(X),X;A	X,f;Q	f,ao;W$26,d,f;D	f,f;j	X,(L)(f);K$197,g,g;D	g,g;c(L)(g),g;A	g,X;Q	X,an;W$25,d,X;D	X,X;j	g,(L)(X);AE$3,Y;k	al;K$197,O,O;T	aq;an:K	O,Y,U;K$199,U,O;T	aq;ao:K	O,Y,U;K$198,U,O;T	aq;ap:K	O,Y,U;K$197,U,O;aq:K	H,O,O;W$224,O,O;D	O,O;j	Z,(L)(O);T	ah

TEXT ·Fn25815(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a8;a0:
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);K$222,G,H;D	H,H;c(J)(H),H;AJ$6,H,a3;K$180,G,H;D	H,H;C(J)(H),H;Q	H,a1;n	56(F),(J,L);l	L,H;w	a7;K	H<<4,J,H;n(H),(H,q);A	Ty6(SB),J;l	J,H;k	a6;A(q),H;M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a2;T	a4;a1:A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn25809(SB)
A	m+0(FP),I
C	40(I),H;N	H,a4;A	I,H;a2:C	80(H),F;K$32,F,F;C	F,80(H)
S(R)
a3:A F,8a;V(G,I),16a;M ·gcasmFwdFn25806(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;M Hp1(SB);T	a5;a4:
S(R)
a5:T	a5;a6:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn25948(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$8,G,H;D	H,H;A	H,64a;C(I)(H),J;Q	J,a0;A$4,J;A	Z,L;T	a3;a0:C	Z,(I)(H);D	G,J;C(I)(J),L;Q	L,a1;A	J,56a;A	L,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),G
A	64a,H;A	56a,J;a1:A	Z,(I)(H);A	Z,(I)(J);A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
S(R)
a2:C	52a,O;K$8,O,O
C	l0+8(FP),G
A	O,J;A	H,L;a3:C	L,48a;C	J,52a;D	G,H;C(I)(H),H;K	H,J,H;C	H,44a;W$4,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I;C	44a,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I;C	48a,H;K$1,H,H;A	64a,J;C(I)(J),L;P	H,L;AK	a2
C	l0+8(FP),G
A	J,H;T	a0

TEXT ·Fn25959(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;D	H,H;C	Z,(J)(H);P$5,I;AW	a0;A	Z,F;T	a2;a0:A$17,F
C F,r0+24(FP)
S(R)
a1:A	L,F;a2:K	G,F,L;D	L,L;C(J)(L),L;A$704662861,O;P	O,L;t	a3;A$2771273,O;P	O,L;t	a3;K$1,F,L;C	L,(J)(H);W$4,I,O;P	L,O;k	a1;A$17,F
C F,r0+24(FP)
S(R)
a3:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn26077(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;A	J,32a;D	G,L;c(J)(L),L;D	I,O;j	L,(J)(O);W$1,H,F;P$3,H;Ah	a0;u$-2,F,L;AF$1,L,$31,L;Q	L,a0;K$1,I,O;A	G,U;T	a2;a0:A$2,G;Q G,gcasmdivs100;AE$1,G;t gcasmdivs100;An G,F,F;B gcasmdivd100;gcasmdivs100:V(F,G),8a;M Hp57(SB);C 16a,F;gcasmdivd100:
C	l0+8(FP),I
K	I,F,I;D	I,I;A	32a,H;c(H)(I),I
C	l2+16(FP),J
C	l1+12(FP),L
K	L,J,J;W$1,J,J;D	J,J;j	I,(H)(J)
S(R)
a1:W$1,L,L;K$2,O,O;A	Y,G;a2:K$1,G,Y;D	Y,g;c(J)(g),X;D	G,d;c(J)(d),f;A	f,s;Ac$1,f,$8,f;K	f,s,f;K	X,f,X;K$2,X,X;AF$2,X,$30,X;D	O,f;j	X,(J)(f);c(J)(d),X;c(J)(g),g;A	g,d;Ac$1,g,$8,g;K	g,d,g;K	X,g,g;K$2,g,g;AF$2,g,$30,g;K$1,O,X;D	X,X;j	g,(J)(X);P$1,L;k	a1;A	U,G;T	a0

TEXT ·Fn26107(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a0;A	32(F),I;K$4,G,H;D	H,H;C(I)(H),J;Q	J,a1
A	F,m+0(FP)
C	G,l0+8(FP)
A	H,64a;A	Z,J;A	Z,L;T	a3;a0:
S(R)
a1:A F,8a;C G,16a;M ·gcasmFwdFn38023(SB);T	a0;a2:K$1,J,J;K$4,L,L;a3:D	G,O;C(I)(O),O;C(I)(H),U;P	O,J;w	a4;K	U,L,O;D	O,O;C(I)(O),O;Q	O,a2;C	O,52a;C	L,56a;C	J,60a;K$4,O,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
C	52a,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),G
A	64a,H;C	60a,J;C	56a,L;T	a2;a4:A	U,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
C	l0+8(FP),G
T	a1

TEXT ·Fn26144(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),F;K	H<<2,I,J;n	·_consts+1176(SB),(L,O);K	J,L,L;D	L,L;C(F)(L),L;K	J,O,J;D	J,J;C(F)(J),J;K$16,G,O;D	O,O;C	H,(F)(O);A	·_consts+1192(SB),H;K	I,H,H;D	H,H;C(F)(H),H;K$36,H,H;D	H,H;C(F)(H),H;D	G,O;u$31,H,H;AP	H,J,J;C	J,(F)(O);AP	H,L,H;K$480,I,I;D	I,I;C(F)(I),I;K$4,G,G;D	G,G;P	H,I;v	GT,H,I,I;C	I,(F)(G)
S(R)

TEXT ·Fn26145(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),F;K	H<<2,I,J;n	·_consts+1200(SB),(L,O);K	J,L,L;D	L,L;C(F)(L),L;K	J,O,J;D	J,J;C(F)(J),J;K$20,G,O;D	O,O;C	H,(F)(O);A	·_consts+1192(SB),H;K	I,H,H;D	H,H;C(F)(H),H;K$36,H,H;D	H,H;C(F)(H),H;K$8,G,O;D	O,O;u$31,H,H;AP	H,J,J;C	J,(F)(O);AP	H,L,H;K$484,I,I;D	I,I;C(F)(I),I;K$12,G,G;D	G,G;P	H,I;v	GT,H,I,I;C	I,(F)(G)
S(R)

TEXT ·Fn26168(SB),$32-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
AP$2,H,L;P	L,G;AU	a0;A	Z,G;T	aj;a0:AP$2,J,L;P	L,I;AU	a1;A	Z,G;T	aj;a1:AP$4,G,L;P	L,H;AU	a2;A	Z,G;T	aj;a2:AP$4,I,O;P	O,J;AU	a3;A	Z,G;T	aj;a3:
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
C	L,20a;C	O,16a;N	G,a4
C	G,l0+8(FP)
M Hp317(SB)
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
C	20a,L;C	16a,O;a4:AE$1,G;k	a5;A	Z,G;T	a6;a5:Q	G,an;AP$4,H,U;REMW	G,U,G;a6:Q	G,a7;A	Z,G;T	aj;a7:N	H,a8;M Hp317(SB)
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
C	20a,L;C	16a,O;a8:AE$1,H;k	a9;A	Z,G;T	aa;a9:Q	H,am;REMW	H,L,G;aa:Q	G,ab;A	Z,G;T	aj;ab:N	I,ac;M Hp317(SB)
C	l1+12(FP),I
C	l3+20(FP),J
C	16a,O;ac:AE$1,I;k	ad;A	Z,G;T	ae;ad:Q	I,al;AP$4,J,G;REMW	I,G,G;ae:Q	G,af;A	Z,G;T	aj;af:N	J,ag;M Hp317(SB)
C	l3+20(FP),J
C	16a,O;ag:AE$1,J;k	ah;A	Z,G;T	ai;ah:Q	J,ak;REMW	J,O,G;ai:P$0,G;AH	EQ,G;aj:A	G,F
C F,r0+24(FP)
S(R)
ak:M	Tdiv(SB);al:M	Tdiv(SB);am:M	Tdiv(SB);an:M	Tdiv(SB);AD$0

TEXT ·Fn26186(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),F;K$64,G,L;D	L,L;C(F)(L),L;N	I,a0;A	Z,I;A	Z,O;T	a1;a0:A	·_consts+1192(SB),I;K	G,I,I;D	I,I;C(F)(I),I;K$100,I,O;D	O,O;C(F)(O),O;K$96,I,I;D	I,I;C(F)(I),I;P$0,O;AH	NE,O;P$0,I;AH	NE,I;a1:D	H,H;C	I,I;u$31,I,I;A$1,U;AP	I,U,Y;D	Y,Y;K	Y>>1,L,L;C	L,L;ASR	I,L,I;C	I,(F)(H);K$52,G,G;D	G,G;C(F)(G),G;D	J,I;C	O,H;u$31,H,H;AP	H,U,J;D	J,J;K	J>>1,G,G;C	G,G;ASR	H,G,G;C	G,(F)(I)
S(R)

TEXT ·Fn26226(SB),$16-28
E
A m+0(FP),F
A l0+8(FP),G
C l1+16(FP),I
C l2+20(FP),H
D	H,H;C	I,I;A$1,J;AP	H,J,J;MUL	I,G,G;AJ$63,G,a0;ASR$1,J,I;W	G,I,G;ASR	H,G,G;A	Z,I;W	G,I,G;T	a1;a0:K	J->1,G,I;ASR	H,I,G;a1:A$57345,I;l	I,G;A$57345,I;v	LE,I,G,G;A$73727,I;l	I,G;A$73727,I;v	GE,I,G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn2638(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;N	G,a0;A	Z,F;T	a2;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A$36,G;A F,8a;C G,16a;M ·gcasmFwdFn11474(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;N	F,a1;A	Z,F;T	a2;a1:A	32(I),G;K$8,F,I;D	I,I;A$1785,H;C	H,(G)(I);D	F,I;A$1786,H;C	H,(G)(I);K$32,F,I;D	I,I
C	l0+8(FP),H
C	H,(G)(I);K$20,F,I;D	I,I;A$1787,H;C	H,(G)(I);K$12,F,I;D	I,I;A$1788,H;C	H,(G)(I);K$4,F,I;D	I,I;A$1789,H;C	H,(G)(I);K$24,F,I;D	I,I;A$1790,H;C	H,(G)(I);K$16,F,I;D	I,I;A$1791,H;C	H,(G)(I);a2:
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn26642(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),F;A$32,H;T	a1;a0:K$24,G,J;D	J,J;A$-9187201950435737472,L;A	L,(F)(J);K$16,G,J;D	J,J;A	L,(F)(J);K$8,G,J;D	J,J;A	L,(F)(J);D	G,J;A	L,(F)(J);K	G,I,G;W$1,H,H;a1:N	H,a0
S(R)

TEXT ·Fn26645(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
W$8,L,L;C	L,L;u$31,L,L;A	32(F),F;A$128,O;AP	L,O,L;A	Z,O;T	a1;a0:K	I<<1,G,G;K$1,O,O;a1:P	O,J;t	a4;A	Z,U;T	a3;a2:K	G,U,Y;D	Y,Y;AI	L,(F)(Y);K$2,U,U;a3:K	H,H,Y;P	Y,U;k	a2;T	a0;a4:
S(R)

TEXT ·Fn26655(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),F;A$16,H;T	a1;a0:K$24,G,J;D	J,J;A$-9187201950435737472,L;A	L,(F)(J);K$16,G,J;D	J,J;A	L,(F)(J);K$8,G,J;D	J,J;A	L,(F)(J);D	G,J;A	L,(F)(J);K	G,I,G;W$1,H,H;a1:N	H,a0
S(R)

TEXT ·Fn26661(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),F;A$8,H;T	a1;a0:K$24,G,J;D	J,J;A$-9187201950435737472,L;A	L,(F)(J);K$16,G,J;D	J,J;A	L,(F)(J);K$8,G,J;D	J,J;A	L,(F)(J);D	G,J;A	L,(F)(J);K	G,I,G;W$1,H,H;a1:N	H,a0
S(R)

TEXT ·Fn26719(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),O;A	Z,U;A	Z,Y;T	a1;a0:K	U,L,g;D	g,g;c(O)(g),g;K	Y,g,Y;K$1,U,U;a1:P	U,H;k	a0
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
D	H,L;K	L>>1,Y,L;N	H,a2
C	G,l0+8(FP)
C	J,l3+20(FP)
C	L,72a;M Hp317(SB)
A	m+0(FP),F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
C	72a,L;a2:Q	H,a5;UDIVW	H,L,L;C	L,84a;T	a4;a3:C	G,80a;C	J,76a;A	L,I;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
C	l1+12(FP),I
C	80a,J;K	J,I,G;C	76a,J;W$1,J,J
A	m+0(FP),F
C	l2+16(FP),H
D	84a,L;a4:N	J,a3
S(R)
a5:M	Tdiv(SB);AD$0

TEXT ·Fn26865(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;AP$2,G,G;K	I<<1,G,G;K	H,G,G;A$24791040,I;K	G,I,G;D	G,G;c(J)(G),G;A	·_consts+1216(SB),I;K	I,G,G;D	G,G;c(J)(G),G;W$11,G,I;P$5,I;AQ	a1;P$1,I;AK	a0;A$3,G;T	a3;a0:P$2,I;AG	a3;T	a2;a1:P$17,G;t	a5;P$18,G;t	a4;a2:P$4,G;k	a3;A$3,G;a3:A	G,F
C F,r0+24(FP)
S(R)
a4:A$10,F
C F,r0+24(FP)
S(R)
a5:A$9,F
C F,r0+24(FP)
S(R)

TEXT ·Fn26991(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),F;Q	H,a2;D	G,I;AI(F)(I),H;Am$31,H,$1,J;D	J,J;K	J>>29,H,J;u$-8,J,J;W	J,H,L;Q	L,a0;K	J,H,J;W	H,J,H;AI	H,(F)(I);W$5,L,J;u$65535,J,J;A$65526,O;P	O,J;AK	a0;P$0,L;A$8,J;A$-8,L;v	GT,J,L,O;K	O,H,H;AI	H,(F)(I);a0:K$2,G,G;D	G,G;AI(F)(G),I;Am$31,I,$1,H;D	H,H;K	H>>29,I,H;u$-8,H,H;W	H,I,J;Q	J,a1;K	H,I,H;W	I,H,I;AI	I,(F)(G);W$5,J,H;u$65535,H,H;A$65526,L;P	L,H;AK	a1;P$0,J;A$8,H;A$-8,J;v	GT,H,J,H;K	H,I,I;AI	I,(F)(G);a1:
S(R)
a2:N	I,a5;D	G,I;AC(F)(I),H;AJ$0,H,a3;AI	H,H;P$0,H;A$1,J;A$-1,L;v	LE,J,L,O;K	O,H,H;AI	H,(F)(I);T	a4;a3:A$1,J;A$-1,L;a4:K$2,G,G;D	G,G;AC(F)(G),I;AJ$0,I,a5;AI	I,I;P$0,I;v	LE,J,L,H;K	H,I,I;AI	I,(F)(G);a5:
S(R)

TEXT ·Fn27078(SB),$16-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),F;A	·_consts+1224(SB),I;K	G,I,I;D	I,I;C(F)(I),I;A$332640,H;K	H,G,H;A	Z,J;T	a1;a0:K$4,H,H;K$1,J,J;a1:P$8,J;t	a3;D	I,L;C	J,O;u$31,O,O;AL	O,L,L;AJ$0,L,a2;A	·_consts+1232(SB),L;K	G,L,L;D	L,L;C(F)(L),L;D	H,O;A$1,U;C	U,(F)(O);A$305464,O;W	O,H,O;D	O,O;C	L,(F)(O);T	a0;a2:A$1,U;T	a0;a3:
S(R)

TEXT ·Fn27214(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;W$8,H,L;C	I,O;C	L,L;u$31,L,L;ASR	L,O,O;K	O<<2,G,G;D	G,U;C(J)(U),U;P$8,H;t	a0;P$255,O;t	a0;K$4,G,G;D	G,G;C(J)(G),G;W	U,G,G;A$-1,J;AP	L,J,J;C	J,J;BIC	J,I,I;Al	I,G,G;C	G,G;W$9,H,I;C	I,I;u$31,I,I;A$1,H;AP	I,H,I;C	I,I;K	I,G,G;C	G,G;ASR	L,G,G;K	U,G,U;a0:A	U,F
C F,r0+24(FP)
S(R)

TEXT ·Fn27361(SB),$128-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;A	J,112a;C	80(F),J;C	J,76a;W$592,J,L;C	L,80(F);W$588,J,J;C	J,100a;K$1076,G,I;A	J,G;A$588,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
C	l1+12(FP),J
D	J,J
C	l0+8(FP),L
K$2824,L,O;D	O,O;A	112a,U;C(U)(O),O;A$51776,Y;K	Y,O,G;C(U)(J),J;Q	J,a7;C	J,96a;C	G,80a;C	76a,H;W$504,H,O;D	O,O;A	O,104a;C(U)(O),I;Q	I,a1;C	I,92a
A	m+0(FP),F
A	J,G;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a0
A	m+0(FP),F
T	a5;a0:C	80a,G;C	92a,I;C	76a,H;C	96a,J
C	l0+8(FP),L
A	104a,O;a1:A$8710958,U;P	U,I;t	a2
A	m+0(FP),F
A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn26114(SB);C	96a,J;a2:
A	m+0(FP),F
A	J,G;A$8710958,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a3
A	m+0(FP),F
A	32(F),H;A	104a,J;A$8710958,L;C	L,(H)(J);T	a5;a3:
A	m+0(FP),F
C	96a,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,72a;K$1,F,G;C	G,88a
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn26112(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;Q	F,a6;C	72a,J;AE$1,J;t	a4;C	F,84a;A	H,112a;A	F,G;C	88a,H;A	I,F;C	96a,I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	84a,F
A	m+0(FP),I
A	112a,H;a4:A	104a,J;C	F,(H)(J);A	I,F;a5:A	Z,G;T	a8;a6:A	I,F;C	80a,G;A$9449089,I;A$50,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
A$2,G;T	a8;a7:
A	m+0(FP),F
A$9454732,I;A$42,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
A$8,G;a8:N	G,a9
C	l0+8(FP),G
C	100a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn27249(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,aa;A	F,G;A	H,F;a9:C	76a,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
aa:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn27362(SB),$128-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;A	J,112a;C	80(F),J;C	J,76a;W$592,J,L;C	L,80(F);W$588,J,J;C	J,100a;K$1076,G,I;A	J,G;A$588,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
C	l1+12(FP),J
D	J,J
C	l0+8(FP),L
K$2824,L,O;D	O,O;A	112a,U;C(U)(O),O;A$51776,Y;K	Y,O,G;C(U)(J),J;Q	J,a7;C	J,96a;C	G,80a;C	76a,H;W$500,H,O;D	O,O;A	O,104a;C(U)(O),I;Q	I,a1;C	I,92a
A	m+0(FP),F
A	J,G;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a0
A	m+0(FP),F
T	a5;a0:C	80a,G;C	92a,I;C	76a,H;C	96a,J
C	l0+8(FP),L
A	104a,O;a1:A$9510092,U;P	U,I;t	a2
A	m+0(FP),F
A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn26114(SB);C	96a,J;a2:
A	m+0(FP),F
A	J,G;A$9510092,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a3
A	m+0(FP),F
A	32(F),H;A	104a,J;A$9510092,L;C	L,(H)(J);T	a5;a3:
A	m+0(FP),F
C	96a,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,72a;K$1,F,G;C	G,88a
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn26112(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;Q	F,a6;C	72a,J;AE$1,J;t	a4;C	F,84a;A	H,112a;A	F,G;C	88a,H;A	I,F;C	96a,I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	84a,F
A	m+0(FP),I
A	112a,H;a4:A	104a,J;C	F,(H)(J);A	I,F;a5:A	Z,G;T	a8;a6:A	I,F;C	80a,G;A$9449089,I;A$50,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
A$2,G;T	a8;a7:
A	m+0(FP),F
A$9454732,I;A$42,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
A$8,G;a8:N	G,a9
C	l0+8(FP),G
C	100a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn27249(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,aa;A	F,G;A	H,F;a9:C	76a,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
aa:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn27364(SB),$128-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;A	J,112a;C	80(F),J;C	J,76a;W$592,J,L;C	L,80(F);W$588,J,J;C	J,100a;K$1076,G,I;A	J,G;A$588,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
C	l1+12(FP),J
D	J,J
C	l0+8(FP),L
K$2824,L,O;D	O,O;A	112a,U;C(U)(O),O;A$51776,Y;K	Y,O,G;C(U)(J),J;Q	J,a7;C	J,96a;C	G,80a;C	76a,H;W$492,H,O;D	O,O;A	O,104a;C(U)(O),I;Q	I,a1;C	I,92a
A	m+0(FP),F
A	J,G;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a0
A	m+0(FP),F
T	a5;a0:C	80a,G;C	92a,I;C	76a,H;C	96a,J
C	l0+8(FP),L
A	104a,O;a1:A$8447882,U;P	U,I;t	a2
A	m+0(FP),F
A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn26114(SB);C	96a,J;a2:
A	m+0(FP),F
A	J,G;A$8447882,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a3
A	m+0(FP),F
A	32(F),H;A	104a,J;A$8447882,L;C	L,(H)(J);T	a5;a3:
A	m+0(FP),F
C	96a,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,72a;K$1,F,G;C	G,88a
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn26112(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;Q	F,a6;C	72a,J;AE$1,J;t	a4;C	F,84a;A	H,112a;A	F,G;C	88a,H;A	I,F;C	96a,I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	84a,F
A	m+0(FP),I
A	112a,H;a4:A	104a,J;C	F,(H)(J);A	I,F;a5:A	Z,G;T	a8;a6:A	I,F;C	80a,G;A$9449089,I;A$50,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
A$2,G;T	a8;a7:
A	m+0(FP),F
A$9454732,I;A$42,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
A$8,G;a8:N	G,a9
C	l0+8(FP),G
C	100a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn27249(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,aa;A	F,G;A	H,F;a9:C	76a,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
aa:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn27409(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;W$160,L,O;C	O,80(F);D	I,O;C(J)(O),O;N	O,a0;A$8,G;T	a9;a0:K$2824,G,U;D	U,U;C(J)(U),U;K$228,U,U;D	U,U;C(J)(U),U;A	·_consts+1240(SB),Y;K	U,Y,Y;D	Y,Y;C(J)(Y),Y;N	Y,a1;A$-1,G;T	a3;a1:A	·_consts+1248(SB),g;K	U,g,U;D	U,U;c(J)(U),U;Q	U,a2;A$-1,G;T	a3;a2:
A	F,m+0(FP)
A	J,80a;C	L,72a;C	O,76a;W$148,L,G;K$1228,Y,I;A$148,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
A	80a,J;C	72a,L;C	76a,O;A	Z,G;a3:Q	G,a4;A$1,G;T	a9;a4:W$52,L,G;D	G,G;C(J)(G),G;N	G,a6;W$56,L,I;D	I,I;C(J)(I),I;N	I,a5;D	O,I;A$262,H;C	H,(J)(I);A$24,I;A$2310,H;A	Z,U;T	a7;a5:D	O,H;A$261,U;C	U,(J)(H);A$2309,H;A	I,U;A$16,I;T	a7;a6:D	O,Y;A$258,g;C	g,(J)(Y);W$56,L,Y;D	Y,Y;C(J)(Y),U;A$2306,H;A$12,I;a7:W$148,L,Y;K$36,O,g;D	g,g;A$8,X;C	X,(J)(g);W$44,L,X;D	X,X;C(J)(X),X;K$4,O,d;D	d,d;C	X,(J)(d);W$40,L,X;D	X,X;A(J)(X),X;K$8,O,d;D	d,d;A	X,(J)(d);W$32,L,X;D	X,X;c(J)(X),X;K$16,O,d;D	d,d;C	X,(J)(d);W$28,L,X;D	X,X;A(J)(X),X;K$20,O,d;D	d,d;A	X,(J)(d);D	Y,Y;C(J)(Y),Y;K$28,O,X;D	X,X;C	Y,(J)(X);W$140,L,Y;D	Y,Y;C(J)(Y),Y;K$32,O,X;D	X,X;C	Y,(J)(X);W$132,L,Y;D	Y,Y;C(J)(Y),Y;K$40,O,X;D	X,X;C	Y,(J)(X);W$124,L,Y;D	Y,Y;C(J)(Y),Y;K$44,O,X;D	X,X;C	Y,(J)(X);W$20,L,Y;D	Y,Y;C(J)(Y),Y;K$48,O,X;D	X,X;C	Y,(J)(X);K$60,O,Y;D	Y,Y;C	G,(J)(Y);K$56,O,G;D	G,G;C	U,(J)(G);W$16,L,G;D	G,G;C(J)(G),G;K$52,O,U;D	U,U;C	G,(J)(U);W$108,L,G;D	G,G;C(J)(G),U;K$64,O,Y;D	Y,Y;C	U,(J)(Y);W$104,L,U;D	U,U;C(J)(U),X;K$68,O,d;D	d,d;C	X,(J)(d);W$100,L,X;D	X,X;C(J)(X),f;K$72,O,s;D	s,s;C	f,(J)(s);W$116,L,f;D	f,f;C(J)(f),r;K$76,O,AA;D	AA,AA;C	r,(J)(AA);W$112,L,r;D	r,r;C(J)(r),AM;K$84,O,AY;D	AY,AY;C	AM,(J)(AY);K$80,O,Ag;D	Ag,Ag;C	AM,(J)(Ag);W$8,L,AM;D	AM,AM;c(J)(AM),AM;AJ$3,AM,a8;D	O,AM;C	H,(J)(AM);W$48,L,H;D	H,H;C(J)(H),H;C	H,(J)(g);C(J)(G),G;K	G,G,G;C	G,(J)(Y);C(J)(U),G;K	G,G,G;C	G,(J)(d);C(J)(X),G;K	G,G,G;C	G,(J)(s);C(J)(f),G;K	G,G,G;C	G,(J)(AA);C(J)(r),G;K	G,G,G;C	G,(J)(Ag);C(J)(r),G;K	G,G,G;C	G,(J)(AY);K	I,I,I;a8:K$104,O,G;D	G,G;C	Z,(J)(G);K$92,O,G;D	G,G;C	I,(J)(G);K$112,O,G;D	G,G;A	Z,(J)(G);K$120,O,G;D	G,G;C	Z,(J)(G);W$72,L,G;D	G,G;C(J)(G),G;K$108,O,I;D	I,I;C	G,(J)(I);W$60,L,G;D	G,G;C(J)(G),G;K$88,O,I;D	I,I;C	G,(J)(I);A	Z,G;a9:C	L,80(F);A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn27465(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
P$41,G;AG	a0;A$10,G;T	a5;a0:P$101,G;w	a1;A$9,G;T	a5;a1:P$161,G;w	a2;A$8,G;T	a5;a2:P$201,G;w	a3;A$7,G;T	a5;a3:P$221,G;w	a4;A$6,G;T	a5;a4:P$241,G;A$5,G;A$4,J;v	LO,G,J,G;a5:P	G,H;v	GT,G,H,H;P	G,I;v	GT,I,H,F
C F,r0+24(FP)
S(R)

TEXT ·Fn27492(SB),$16-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
A	32(F),Y;K$32,G,G;D	G,G;C(Y)(G),G;Q	G,a1;P$3,H;t	a0;P$6,H;k	a1;a0:D	I,G;C(Y)(G),I;K$1,I,I;C	I,(Y)(G);a1:u	L,J,G;D	U,I;P$0,G;A$4,J;v	NE,J,Z,J;z	H<<3,J,H;z$2,H,H;j	H,(Y)(I);P$1,G;k	a2;K$1,U,G;D	G,G;j	O,(Y)(G);A$2,F;T	a3;a2:A$1,F;a3:
C F,r0+40(FP)
S(R)

TEXT ·Fn27715(SB),$16-40
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
C l7+36(FP),Y
A	32(F),g;C	80(F),X;W$16,X,d;C	d,80(F);W$8,X,f;D	f,f;A	Z,(g)(f);D	d,d;A	Z,(g)(d);K	G,G,G;K	H,H,H;P$0,O;v	GT,O,Z,O;P$0,L;v	GT,L,Z,L;A	Z,s;A	Z,r;A	Z,AA;T	a1;a0:C	Ag,AY;K	I<<1,G,G;K	J<<1,H,H;K	r,AY,r;K$1,s,s;A	AM,L;a1:P	O,s;t	a4;A	L,AM;A	Z,AY;A	Z,Ag;T	a3;a2:K	AY,G,Ad;D	Ad,Ad;AC(g)(Ad),Ad;K	H,AY,Af;D	Af,Af;AC(g)(Af),Af;W	Af,Ad,Ad;Al	Ad,Ad,Af;D	Af,Af;K	Ag,Ad,Ag;K	Af,AA,AA;W$1,L,L;K$2,AY,AY;a3:N	L,a2;T	a0;a4:A	r,(g)(d);W$8,X,G;D	G,G;A	AA,(g)(G);A(g)(f),G;K$8,G,G;AL$4,G,G;D	U,I;C	G,(g)(I);A(g)(d),G;K$2,G,G;AL$2,G,G;D	Y,I;C	G,(g)(I);C	X,80(F)
S(R)

TEXT ·Fn27717(SB),$16-40
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
C l7+36(FP),Y
A	32(F),g;C	80(F),X;W$16,X,d;C	d,80(F);W$8,X,f;D	f,f;A	Z,(g)(f);D	d,d;A	Z,(g)(d);K	G,G,G;K	H,H,H;P$0,O;v	GT,O,Z,O;P$0,L;v	GT,L,Z,L;A	Z,s;A	Z,r;A	Z,AA;T	a1;a0:C	Ag,AY;K	I<<1,G,G;K	J<<1,H,H;K	r,AY,r;K$1,s,s;A	AM,L;a1:P	O,s;t	a4;A	L,AM;A	Z,AY;A	Z,Ag;T	a3;a2:K	AY,G,Ad;D	Ad,Ad;AC(g)(Ad),Ad;K	H,AY,Af;D	Af,Af;AC(g)(Af),Af;W	Af,Ad,Ad;Al	Ad,Ad,Af;D	Af,Af;K	Ag,Ad,Ag;K	Af,AA,AA;W$1,L,L;K$2,AY,AY;a3:N	L,a2;T	a0;a4:A	r,(g)(d);W$8,X,G;D	G,G;A	AA,(g)(G);A(g)(f),G;K$128,G,G;AL$8,G,G;D	U,I;C	G,(g)(I);A(g)(d),G;K$8,G,G;AL$4,G,G;D	Y,I;C	G,(g)(I);C	X,80(F)
S(R)

TEXT ·Fn2848(SB),$80-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
K	I,H,L;A	32(F),O;P$1600,L;t	a0;A$1,F;T	a3;a0:W$1,I,L;P$1599,L;Aa	a1;A$1,F;T	a3;a1:AO$7,I;k	a2
C	G,l0+8(FP)
C	I,l1+12(FP)
C	J,l3+20(FP)
A	O,64a;A	Z,I;A$200,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
C	l0+8(FP),J
K$204,J,L;D	L,L;A	64a,O;A	Z,(O)(L);K$200,J,L;D	L,L
C	l1+12(FP),U
C	U,(O)(L);AO$7,U;A	J,G
C	l3+20(FP),J
a2:AH	NE,F;a3:N	F,a4;K$216,G,F;D	F,F;A$6,I;j	I,(O)(F);K$212,G,F;D	F,F;C	J,(O)(F);a4:
S(R)

TEXT ·Fn28565(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;A	J,80a;K$12,G,L;D	L,L;C(J)(L),L;AP$3,L,H;C	H,76a;Al	L,H,L;Q	L,a0;D	G,O;C(J)(O),G;D	I,O;C(J)(O),I;A	L,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
C	l0+8(FP),G
C	l1+12(FP),I
C	76a,H;A	80a,J;a0:Q	H,a1;K$8,G,L;D	L,L;C(J)(L),G;K$8,I,L;D	L,L;C(J)(L),I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
C	l0+8(FP),G
C	l1+12(FP),I
C	76a,H;A	80a,J;a1:Q	H,a2;K$4,G,L;D	L,L;C(J)(L),G;K$4,I,L;D	L,L;C(J)(L),I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);a2:
S(R)

TEXT ·Fn28568(SB),$144-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$60,G,H;D	H,H;C(I)(H),H;Q	H,a0;W$4,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),G
a0:A	Z,H;T	a2;a1:K$4,H,H;a2:P$12,H;t	a4;C	H,84a;K	G,H,J;K$48,J,L;D	L,L;C(I)(L),L;Q	L,a3;C	J,76a;W$4,L,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),G
C	84a,H;C	76a,J;a3:K$36,J,J;D	J,J;C(I)(J),J;Q	J,a1;W$4,J,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),G
C	84a,H;T	a1;a4:AE$96,G;t	a5;K$592,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn26114(SB)
A	m+0(FP),F
A	32(F),I;A$-240,G;T	a9;a5:AE$64,G;t	a6;K$64,G,H;C	H,88a;K$68,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn26114(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),H
K$88,H,J;D	J,J;A	J,120a;K$80,H,J;D	J,J;A	J,112a;K$72,H,H;D	H,H;A	H,104a;C	88a,H;D	H,H;A	H,96a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn26114(SB)
A	m+0(FP),F
A	32(F),I;A	120a,H;A	Z,(I)(H);A	112a,H;A	Z,(I)(H);A	104a,H;A	Z,(I)(H);A	96a,H;A	Z,(I)(H)
C	l0+8(FP),G
a6:Q	G,a7;W$4,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB);a7:
S(R)
a8:C	G,80a
C	l0+8(FP),I
K	I,G,I;C	I,92a;K$592,I,G;A F,8a;C G,16a;M ·gcasmFwdFn28551(SB);C	92a,I;K$352,I,G
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn28551(SB);C	92a,I;K$608,I,G
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn28551(SB);C	92a,I;K$368,I,G
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn28551(SB)
A	m+0(FP),F
A	32(F),I;C	80a,H;K$80,H,G;a9:N	G,a8;A	I,128a
C	l0+8(FP),J
K$96,J,G;A	Z,I;A$512,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
A	m+0(FP),F
C	l0+8(FP),G
A	128a,I;T	a5

TEXT ·Fn2874(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1929,H;C	H,(F)(I);K$170,G,I;D	I,I;A$128,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$3,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2878(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1929,H;C	H,(F)(I);K$170,G,I;D	I,I;A$160,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$3,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2880(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1929,H;C	H,(F)(I);K$170,G,I;D	I,I;A$192,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$3,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2882(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1929,H;C	H,(F)(I);K$170,G,I;D	I,I;A$224,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$3,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2884(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1929,H;C	H,(F)(I);K$170,G,I;D	I,I;A$256,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$3,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2886(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1930,H;C	H,(F)(I);K$170,G,I;D	I,I;A$128,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$4,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2888(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1930,H;C	H,(F)(I);K$170,G,I;D	I,I;A$160,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$4,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2889(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1930,H;C	H,(F)(I);K$170,G,I;D	I,I;A$192,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$4,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2890(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1930,H;C	H,(F)(I);K$170,G,I;D	I,I;A$224,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$4,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2891(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1930,H;C	H,(F)(I);K$170,G,I;D	I,I;A$256,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$4,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2892(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1931,H;C	H,(F)(I);K$170,G,I;D	I,I;A$128,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$5,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2894(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1931,H;C	H,(F)(I);K$170,G,I;D	I,I;A$160,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$5,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2895(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1931,H;C	H,(F)(I);K$170,G,I;D	I,I;A$192,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$5,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2896(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1931,H;C	H,(F)(I);K$170,G,I;D	I,I;A$224,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$5,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn2897(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$32,G,I;D	I,I;A	Z,(F)(I);K$172,G,I;D	I,I;A$1931,H;C	H,(F)(I);K$170,G,I;D	I,I;A$256,H;AI	H,(F)(I);K$168,G,I;D	I,I;A$5,H;j	H,(F)(I);A	·_consts+120(SB),I;A(F)(I),I;D	G,H;A	I,(F)(H);A	·_consts+128(SB),I;A(F)(I),I;K$8,G,H;D	H,H;A	I,(F)(H);A	·_consts+136(SB),I;A(F)(I),I;K$16,G,H;D	H,H;A	I,(F)(H);A	·_consts+144(SB),I;A(F)(I),I;K$24,G,G;D	G,G;A	I,(F)(G)
S(R)

TEXT ·Fn29135(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
AP$5,I,H;W	I<<2,H,H;A	32(F),J;W$4,H,H;T	a1;a0:A	32(F),J;C	36a,L;W$1,L,I;C	32a,L;W$28,L,H
C	l0+8(FP),G
a1:P$0,I;AU	a4;K$52,G,L;D	L,L;C(J)(L),L;K	L,H,L;D	L,O;C	Z,(J)(O);P$1,I;k	a2;A$27922984,O;T	a3;a2:A$27922980,O;a3:D	O,O;C(J)(O),J;n	56(F),(O,U);l	U,J;w	a6;K	J<<4,O,J;n(J),(J,q);A	Ty3(SB),O;l	O,J;k	a5;C	I,36a;C	H,32a;A(q),I;W$24,L,G;M(I)
A	m+0(FP),F
C	40(F),I;Q	I,a0
S(R)
a4:
S(R)
a5:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn29207(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;A	Z,F;T	a1;a0:K$4,F,F;a1:P$8,F;t	a3;K	J,F,O;D	O,O;C(L)(O),O;AE$1,O;t	a0;D	G,U;j(L)(U),U;P	O,U;t	a2;K$1,G,U;D	U,U;j(L)(U),U;P	O,U;k	a0;a2:K	O<<2,I,O;W$4,O,O;D	O,O;C(L)(O),O;P	O,H;AU	a0;A$1,F;T	a4;a3:A	Z,F;a4:
C F,r0+24(FP)
S(R)

TEXT ·Fn29211(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),F;K	J<<2,G,L;A	·_consts+1256(SB),O;K	L,O,O;D	O,O;C(F)(O),O;P$0,O;AU	a2;P$1,O;t	a0;D	I,I;C(F)(I),I;T	a1;a0:D	I,O;C	H,(F)(O);A	H,I;a1:K	G,J,G;K$250,G,G;D	G,G;c(F)(G),G;A	·_consts+1264(SB),J;K	L,J,J;D	J,J;K	H,G,G;W	I,G,G;C	G,(F)(J);a2:
S(R)

TEXT ·Fn29221(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),F;A	Z,J;A	Z,L;T	a1;a0:K	G,I,G;K$2,L,L;K$1,J,J;a1:P$2,J;t	a4;A	Z,O;T	a3;a2:K	G,O,U;D	U,U;c(F)(U),U;K	L,H,Y;K	Y,O,Y;D	Y,Y;j	U,(F)(Y);K$1,O,O;a3:P$2,O;k	a2;T	a0;a4:
S(R)

TEXT ·Fn29306(SB),$112-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
A	32(F),Y;D	J,J;C(Y)(J),g;P	g,G;AW	a0;A	Z,F;T	a9;a0:C	80(F),X;W$16,X,d;C	d,80(F);K$28,H,d;D	d,d;K$12,H,f;D	f,f;K$8,H,s;D	s,s;c(Y)(s),s;D	I,r;AC(Y)(r),AA;K$4,H,AM;D	AM,AM;AC(Y)(AM),AM;W	AM,AA,AA;AP$3,AA,AM;W$4,X,AY;D	AY,AY;K$2,I,Ag;D	Ag,Ag;K$6,H,Ad;D	Ad,Ad;W$2,X,Af;D	Af,Af;C(Y)(d),d;C(Y)(f),I;AI	AM,(Y)(AY);AC(Y)(Ag),f;AC(Y)(Ad),AM;W	AM,f,f;AP$3,f,AM;AI	AM,(Y)(Af);P$1,s;AQ	a2;Q	s,a1;Au$3,f,$13,I;C	I,H;AV	H->31,I,I;W	H->31,I,I;Au$3,AA,$13,H;C	H,d;AV	d->31,H,H;W	d->31,H,H;K	H,I,I;AP$2,I,I;T	a5;a1:
A	F,m+0(FP)
C	G,l0+8(FP)
C	L,l4+24(FP)
C	O,l5+28(FP)
C	U,l6+32(FP)
A	J,96a;C	g,76a;C	X,84a;C	d,80a;A	r,88a;W$4,X,G;K$16,H,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn29264(SB);C 32a,F;C	80a,J;Al	J,F,J;K$256,J,J
A	m+0(FP),L
A	32(L),Y;AF$9,J,$23,I;A	L,F
C	l0+8(FP),G
A	96a,J
C	l4+24(FP),L
C	l5+28(FP),O
C	l6+32(FP),U
C	76a,g;C	84a,X;A	88a,r;T	a5;a2:P$2,s;k	a3;Au$3,f,$13,H;C	H,d;AV	d->31,H,H;W	d->31,H,H;Au$3,AA,$13,d;C	d,f;AV	f->31,d,d;W	f->31,d,d;K	d,H,H;AP$4,H,d;W	H,d,H;AF$3,H,$29,I;T	a5;a3:P$3,s;k	a4;Au$3,f,$13,H;C	H,d;AV	d->31,H,H;W	d->31,H,H;Au$3,AA,$13,d;C	d,f;AV	f->31,d,d;W	f->31,d,d;K	d,H,I;T	a5;a4:A	Z,I;a5:C	X,80(F);K	G,I,I;P	I,g;AK	a6;A	Z,F;T	a9;a6:Q	L,a7;D	L,H;C	G,(Y)(H);a7:C	I,(Y)(J);Q	U,a8;D	O,G;C(Y)(G),G;D	U,I;C	G,(Y)(I);a8:C(Y)(r),G;D	O,I;C	G,(Y)(I);A$1,F;a9:
C F,r0+40(FP)
S(R)

TEXT ·Fn2933(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$40,G,I;D	I,I;A	Z,(F)(I);K$32,G,I;D	I,I;A$4336155066020087143,H;A	H,(F)(I);K$24,G,I;D	I,I;A$-8526495038839145832,H;A	H,(F)(I);K$16,G,I;D	I,I;A$8526495042105434608,H;A	H,(F)(I);K$8,G,I;D	I,I;A$1167088121787636990,H;A	H,(F)(I);D	G,G;A$-1167088121787636991,I;A	I,(F)(G)
S(R)

TEXT ·Fn29426(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$88,I,H;D	H,H;y(F)(H),F1;K$96,I,I;D	I,I;y(F)(I),F2;K$16,G,G;D	G,G;C(F)(G),F;y$(0.5),F3;AT	F3,F1,F1;AR	F2,F2,F2;As	F,F4;At	F4,F2,F2;AR	F2,F1,F1;y$(1.0),F2;Ak	F1,F2,F1;Aj	F1,F2;BPL	a0;y$(1.0),F0;T	a1;a0:y	F1,F0;a1:Aj	F3,F1;BPL	a2;y$(0.5),F0;a2:
y F0,r0+16(FP)
S(R)

TEXT ·Fn29432(SB),$16-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),F;D	G,I;C(F)(I),I;K$236,I,H;D	H,H;C(F)(H),H;A	·_consts+1272(SB),J;K	G,J,J;D	J,J;c(F)(J),J;K	J<<4,H,H;K$8,H,J;D	J,J;C(F)(J),J;K$16,H,H;D	H,H;C(F)(H),H;P	J,H;AQ	a0;A	·_consts+1280(SB),H;K	I,H,I;D	I,I;C(F)(I),I;P$0,I;AU	a2;T	a1;a0:A	J,I;a1:A	·_consts+1288(SB),H;K	G,H,G;D	G,G;C(F)(G),H;P	H,I;v	GT,H,I,I;C	I,(F)(G);a2:
S(R)

TEXT ·Fn29435(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	I,ao;A	32(F),F;K$16,I,H;D	H,H;y(F)(H),F0;y	F0,H;A$4601133429810003967,J;l	J,H;AQ	a3;A$4616189618054758400,L;Aq	L,H;AW	a1;y$(-1.0),F1;Aj	F0,F1;k	a0;y	·gcf64_fff0000000000000(SB),F0;T	aa;a0:Ak	F0,F0,F2;y	Z,F3;At	F3,F2,F0;T	ac;a1:AL$31,H,L;A$2034237440,O;P	O,L;w	a2;y$(-1.0),F1;y	Z,F3;T	ac;a2:A$4624424114038243328,L;Aq	L,H;w	a4;y	Z,F2;y	Z,F4;T	a9;a3:A$9218868437227405311,L;l	L,H;AK	ab;a4:y$(1.0),F1;AR	F0,F1,F2;y	F2,H;AL$32,H,L;A$614242,O;K	O,L,L;A$1129316351,O;P	O,L;AK	a7;A$1074790399,O;P	O,L;Aa	a5;Ak	F2,F0,F0;AR	F1,F0,F0;T	a6;a5:y$(-1.0),F3;AR	F2,F3,F4;Ak	F4,F0,F0;a6:At	F2,F0,F0;T	a8;a7:y	Z,F0;a8:AF$20,L,$12,O;W$1023,O,O;u$4294967295,H,H;u$1048575,L,L;A$1072079006,U;K	U,L,L;As	O,F2;D	L,L;z	L<<32,H,H;y	·gcf64_3dea39ef35793c76(SB),F3;AT	F2,F3,F4;AR	F4,F0,F4;y	H,F5;y$(-1.0),F6;AR	F5,F6,F0;a9:y	·gcf64_4000000000000000(SB),F1;AR	F0,F1,F3;At	F3,F0,F3;y$(0.5),F5;AT	F0,F5,F6;AT	F6,F0,F6;AT	F3,F3,F7;AT	F7,F7,F8;y	·gcf64_3fe62e42fee00000(SB),F9;AT	F9,F2,F2;y	·gcf64_3fc39a09d078c69f(SB),F10;AT	F8,F10,F11;y	·gcf64_3fcc71c51d8e78af(SB),F12;AR	F11,F12,F11;AT	F11,F8,F11;y	·gcf64_3fd999999997fa04(SB),F13;AR	F11,F13,F11;AT	F11,F8,F11;y	·gcf64_3fc2f112df3e5244(SB),F14;AT	F8,F14,F15;y	·gcf64_3fc7466496cb03de(SB),F16;AR	F15,F16,F15;AT	F8,F15,F15;y	·gcf64_3fd2492494229359(SB),F17;AR	F15,F17,F15;AT	F15,F8,F8;y	·gcf64_3fe5555555555593(SB),F15;AR	F8,F15,F8;AT	F8,F7,F7;AR	F11,F7,F7;AR	F7,F6,F7;AT	F7,F3,F3;AR	F3,F4,F3;Ak	F6,F3,F3;AR	F3,F0,F0;AR	F2,F0,F0;y$(-1.0),F1;aa:y	Z,F3;T	ac;ab:y$(-1.0),F1;y	Z,F3;ac:A	·_consts+1296(SB),H;K	G,H,H;D	H,H;y	F0,(F)(H);D	G,H;C(F)(H),H;A	·_consts+1304(SB),L;K	H,L,H;D	H,H;C(F)(H),H;K$12,H,H;D	H,H;C(F)(H),H;K$24,H,H;D	H,H;y(F)(H),F0;Aj$(0.0),F0;BMI	an;K$24,I,H;D	H,H;y(F)(H),F0;y	F0,H;l	J,H;AQ	af;A$4616189618054758400,J;Aq	J,H;AW	ae;Aj	F0,F1;k	ad;y	·gcf64_fff0000000000000(SB),F0;T	am;ad:Ak	F0,F0,F1;At	F3,F1,F0;T	am;ae:AL$31,H,J;A$2034237440,L;P	L,J;AW	am;A$4624424114038243328,J;Aq	J,H;w	ag;y	Z,F2;y	Z,F3;T	al;af:A$9218868437227405311,J;l	J,H;AK	am;ag:y$(1.0),F2;AR	F2,F0,F3;y	F3,H;AL$32,H,J;A$614242,L;K	L,J,J;A$1129316351,L;P	L,J;AK	aj;A$1074790399,L;P	L,J;Aa	ah;Ak	F3,F0,F0;AR	F2,F0,F0;T	ai;ah:AR	F1,F3,F2;Ak	F2,F0,F0;ai:At	F3,F0,F0;T	ak;aj:y	Z,F0;ak:AF$20,J,$12,L;W$1023,L,L;u$4294967295,H,H;u$1048575,J,J;A$1072079006,O;K	O,J,J;As	L,F2;D	J,J;z	J<<32,H,H;y	·gcf64_3dea39ef35793c76(SB),F3;AT	F3,F2,F3;AR	F3,F0,F3;y	H,F4;AR	F1,F4,F0;al:y	·gcf64_4000000000000000(SB),F1;AR	F1,F0,F1;At	F1,F0,F1;y$(0.5),F4;AT	F4,F0,F4;AT	F4,F0,F4;AT	F1,F1,F5;AT	F5,F5,F6;y	·gcf64_3fe62e42fee00000(SB),F7;AT	F7,F2,F2;y	·gcf64_3fc39a09d078c69f(SB),F7;AT	F7,F6,F7;y	·gcf64_3fcc71c51d8e78af(SB),F8;AR	F8,F7,F7;AT	F7,F6,F7;y	·gcf64_3fd999999997fa04(SB),F8;AR	F8,F7,F7;AT	F7,F6,F7;y	·gcf64_3fc2f112df3e5244(SB),F8;AT	F8,F6,F8;y	·gcf64_3fc7466496cb03de(SB),F9;AR	F9,F8,F8;AT	F6,F8,F8;y	·gcf64_3fd2492494229359(SB),F9;AR	F9,F8,F8;AT	F8,F6,F6;y	·gcf64_3fe5555555555593(SB),F8;AR	F8,F6,F6;AT	F6,F5,F5;AR	F7,F5,F5;AR	F5,F4,F5;AT	F5,F1,F1;AR	F1,F3,F1;Ak	F4,F1,F1;AR	F1,F0,F0;AR	F2,F0,F0;am:A	·_consts+1320(SB),H;K	G,H,H;D	H,H;y	F0,(F)(H);an:K$88,I,I;D	I,I;y(F)(I),F0;A	·_consts+1312(SB),I;K	G,I,G;D	G,G;y	·gcf64_3fc3333333333333(SB),F1;Aj	F0,F1;AH	LS,I;j	I,(F)(G);ao:
S(R)

TEXT ·Fn29519(SB),$48-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
A	32(F),U;P	I,J;Ah	a1;P	I,H;AU	a0;K	G<<2,O,G;D	G,G;C(U)(G),F
C F,r0+32(FP)
S(R)
a0:K	G<<2,O,O;D	O,O;C(U)(O),O;K	G<<2,L,L;D	L,L;C(U)(L),L;C	L,36a;W	H,J,G;W	L,O,H;W	I,J,I;AF$1,G,$31,J;MADDW	H,J,I,F;Q G,gcasmdivs116;AE$1,G;t gcasmdivs116;An G,F,F;B gcasmdivd116;gcasmdivs116:V(F,G),8a;M Hp57(SB);C 16a,F;gcasmdivd116:C	36a,I;K	I,F,F
C F,r0+32(FP)
S(R)
a1:K	G<<2,L,G;D	G,G;C(U)(G),F
C F,r0+32(FP)
S(R)

TEXT ·Fn29687(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),F;K	H<<2,L,O;A$8,U;W	O,U,O;K	H,J,J;A$-8,U;W	J<<2,U,U;K$8,I,Y;D	Y,Y;K$12,G,G;D	G,G;K$12,I,I;D	I,I;P	O,U;v	LT,O,U,O;C	O,(F)(Y);C(F)(G),G;W	H,G,H;W	J,G,G;K	G<<2,L,G;W$8,G,G;AP$2,H,H;K$8,H,H;P	H,G;v	LT,G,H,G;C	G,(F)(I)
S(R)

TEXT ·Fn29688(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),F;K	H<<2,L,O;A$8,U;W	O,U,O;K	H,J,J;A$-8,U;W	J<<2,U,U;D	I,Y;K$16,G,G;D	G,G;K$4,I,I;D	I,I;P	O,U;v	LT,O,U,O;C	O,(F)(Y);C(F)(G),G;W	H,G,H;W	J,G,G;K	G<<2,L,G;W$8,G,G;AP$2,H,H;K$8,H,H;P	H,G;v	LT,G,H,G;C	G,(F)(I)
S(R)

TEXT ·Fn2977(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
C l2+24(FP),H
j(F),AB;l$2,I;k	a2
A	F,m+0(FP)
A	32(F),J;K$4,G,L;D	L,L;C(J)(L),J;C	J,68a;A	H,I;A$9488901,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn3001(SB);C 32a,F;N	F,a0
A	m+0(FP),G
A	32(G),G;C	68a,I;K$96,I,H;D	H,H;C(G)(H),H;P$63,H;AK	a1;K$100,I,I;D	I,I;C(G)(I),G;AP$3,H,I;K$8,I,H;P	H,G;A$-2000,H;v	GE,H,Z,J;P	I,G;v	LT,H,J,F;a0:
C F,r0+32(FP)
S(R)
a1:A$-2000,F
C F,r0+32(FP)
S(R)
a2:A$-1,F
C F,r0+32(FP)
S(R)

TEXT ·Fn29854(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;N	G,a0;A$2,F;T	a2;a0:N	H,a1;A$2,F;T	a2;a1:A	32(F),g;K$32,H,X;D	X,X;A	Z,(g)(X);K$24,H,X;D	X,X;A	Z,(g)(X);K$16,H,X;D	X,X;A	Z,(g)(X);K$8,H,X;D	X,X;A	Z,(g)(X);D	H,X;A	Z,(g)(X);K$4,H,J;K$8,H,L;K$12,H,O;K$16,H,U;A	Z,Y;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;V(U,Y),40a;M ·gcasmFwdFn29852(SB);C 48a,F;a2:
C F,r0+24(FP)
S(R)

TEXT ·Fn29933(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,I,J;D	J,J;C(H)(J),J;D	I,L;C(H)(L),L;AV	J,L,O;AF$1,O,$31,O;u	J,L,J;W$4,I,I;D	I,I;C(H)(I),I;D	G,G;C(H)(G),G;AV	I,G,H;AF$1,H,$31,H;A$2139062143,L;u	L,O,O;K	O,J,J;u	L,H,H;u	I,G,G;K	H,G,G;AV	G,J,I;AF$1,I,$31,I;u	L,I,I;u	J,G,G;K	I,G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn29943(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;P$0,I;AU	a0;A	32(F),F;A	G,J;T	a2;a0:
S(R)
a1:K$2,H,H;a2:D	G,L;C(F)(L),L;u$240,L,O;D	L,U;z	U>>28,O,O;K$1,H,U;D	U,U;j	O,(F)(U);AF$16,L,$16,O;u$240,O,O;AF$12,L,$4,L;z	O,L,L;D	H,O;j	L,(F)(O);K$4,G,G;K	I<<2,J,L;P	G,L;AK	a1;T	a0

TEXT ·Fn30016(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;K$280,G,L;D	L,L;C(J)(L),G;Q	G,a0;A	J,64a;A	Z,I;A$2048,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);n	·_consts+1328(SB),(J,L);A	64a,O;C(O)(J),J;C(O)(L),L;P	J,L;t	a0;A	·_consts+1344(SB),F;A$18959,G;C	G,(O)(F);A	·_consts+1352(SB),F;A$18960,G;C	G,(O)(F);A	·_consts+1360(SB),F;A$18961,G;C	G,(O)(F);A	·_consts+1336(SB),F;C	J,(O)(F);a0:
S(R)

TEXT ·Fn30165(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$16,G,J;D	J,J;A	J,80a;A	Z,(H)(J);K$8,G,L;D	L,L;A	L,72a;A	Z,(H)(L);D	G,O;A	Z,(H)(O);u$-1024,I,I;C	I,68a;K$1024,I,O;D	O,U;A$2147418112,Y;l	Y,U;Aa	a0;A	Z,O;T	a1;a0:A	O,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H
C	l0+8(FP),G
C	68a,I;A	80a,J;A	72a,L;A	F,O
A	m+0(FP),F
a1:N	O,a2;K$20,G,G;D	G,G;A$1,I;C	I,(H)(G);A	Z,F
C F,r0+16(FP)
S(R)
a2:C	O,64a;C(H)(L),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),I;C	64a,H;C	68a,J;K	J,H,J;K$1024,J,J;A	80a,L;C	J,(I)(L)
C	l0+8(FP),J
K$12,J,J;D	J,J;C	H,(I)(J);A	72a,J;C	H,(I)(J);A$1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn3026(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;A	H,64a;C(I)(H),H;K$16,G,J;D	J,J;C(I)(J),I;Ar	I,I;AF$30,I,$1,I;W	I,H,I;AP$4,I,I;K$72,I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,60a;A	32(I),H;K$16,F,J;D	J,J;A	Z,(H)(J);K$8,F,J;D	J,J;A	Z,(H)(J);D	F,J;A	Z,(H)(J);K$24,F,G;C	G,56a;A	I,F
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),G;C	60a,I;K$48,I,H;D	H,H;C	Z,(G)(H);A	64a,H;C(G)(H),H;Q	H,a4
C	l0+8(FP),J
K$19,J,L;D	L,L;c(G)(L),L;AJ$1,L,a0;K$216,J,L;D	L,L;C(G)(L),L;N	L,a1;a0:K$32,J,L;T	a2;a1:A	·_consts+40(SB),O;C(G)(O),O;K	L,O,O;D	O,O;C(G)(O),L;a2:D	L,L;C(G)(L),L;D	J,J;c(G)(J),J;K$56,I,O;K	H<<4,L,U;P$1,J;k	ab;u$3,H,J;N	J,a9;T	a5;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:K$44,I,I;D	I,I;A$27981124,H;C	H,(G)(I);C	56a,F
C F,r0+16(FP)
S(R)
a5:W$1,H,H;u$268435455,H,H;P$3,H;w	a7;T	a4;a6:K$64,O,O;A	H,L;a7:K$8,L,H;D	H,H;A(G)(H),H;K$8,O,J;D	J,J;A	H,(G)(J);D	L,H;A(G)(H),H;D	O,J;A	H,(G)(J);K$24,L,H;D	H,H;A(G)(H),H;K$24,O,J;D	J,J;A	H,(G)(J);K$16,L,H;D	H,H;A(G)(H),H;K$16,O,J;D	J,J;A	H,(G)(J);K$40,L,H;D	H,H;A(G)(H),H;K$40,O,J;D	J,J;A	H,(G)(J);K$32,L,H;D	H,H;A(G)(H),H;K$32,O,J;D	J,J;A	H,(G)(J);K$48,L,H;D	H,H;A(G)(H),H;K$48,O,J;D	J,J;A	H,(G)(J);K$56,L,H;D	H,H;A(G)(H),H;K$56,O,J;D	J,J;A	H,(G)(J);K$64,L,H;P	H,U;k	a6;T	a4;a8:W$1,J,J;a9:K$8,L,Y;D	Y,Y;A(G)(Y),Y;K$8,O,g;D	g,g;A	Y,(G)(g);D	L,Y;A(G)(Y),Y;D	O,g;A	Y,(G)(g);K$16,O,O;K$16,L,L;P$1,J;k	a8;T	a5;aa:K$16,O,O;A	H,L;ab:K$4,L,H;D	H,H;C(G)(H),H;D	L,J;C(G)(J),J;K$8,L,Y;D	Y,Y;C(G)(Y),Y;K$8,O,g;D	g,g;C	Y,(G)(g);K$4,O,g;D	g,g;C	H,(G)(g);D	O,H;C	J,(G)(H);AO$65280,Y;t	ac;D	J,H;C(G)(H),J;K$1,J,J;C	J,(G)(H);ac:K$12,L,H;D	H,H;C(G)(H),H;K$12,O,J;D	J,J;C	H,(G)(J);K$16,L,H;P	H,U;k	aa;T	a4

TEXT ·Fn303(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a5;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$16,G,H;D	H,H;C(J)(H),H;K$292,H,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a4;K	J<<4,L,J;n(J),(J,q);A	Ty2(SB),L;l	L,J;k	a3
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),I;A	H,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a1;C	F,52a;A	32(I),H;W$16,F,J
C	l0+8(FP),L
W$16,L,O;W$8,L,U;D	U,U;A(H)(U),U;W$8,F,Y;D	Y,Y;A	U,(H)(Y);D	O,O;A(H)(O),O;D	J,J;A	O,(H)(J);A	F,G;A	I,F;A	L,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn13604(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:C	80(H),G;K$32,G,G;C	G,80(H);C	52a,F
C F,r0+16(FP)
S(R)
a3:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;T	a5

TEXT ·Fn30544(SB),$64-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
C	80(F),U;C	96(F),Y;W	Y,U,Y;P$65536,Y;AG	a0;M Hp1(SB);T	a4;a0:A	32(F),Y;W$32,U,U;C	U,80(F);D	H,U;D	O,O;K$452,G,g;D	g,g;C(Y)(g),g;K$36,g,g;D	g,g;C(Y)(g),g;n	56(F),(X,d);C(Y)(U),H;C(Y)(O),Y;l	d,g;w	a3;K	g<<4,X,g;n(g),(g,q);A	Ty13(SB),X;l	X,g;k	a2
A	F,m+0(FP)
A	U,48a;A	O,40a;A(q),O;K	Y<<2,L,J;M(O)
A	m+0(FP),L
C	40(L),O;Q	O,a1
S(R)
a1:A	32(L),F;A	40a,G;C(F)(G),I;K$1,I,I;C	I,(F)(G);A	48a,G;C(F)(G),I;K$1,I,I;C	I,(F)(G);C	80(L),F;K$32,F,F;C	F,80(L)
S(R)
a2:A	g,F;A	X,G;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;T	a4

TEXT ·Fn30765(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:W$32,H,H;C	H,80(F);N	G,a1;A	F,H;A	Z,G;T	a3;a1:K$92,G,H;D	H,H;C(L)(H),H;N	H,a2;A	F,H;A	Z,G;T	a3;a2:K$12,H,J;D	J,J;C(L)(J),J;K$12,J,J;D	J,J;C(L)(J),J;n	56(F),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty0(SB),L;l	L,J;k	a5
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),J;A	H,G;M(J)
A	m+0(FP),H
C	40(H),J;N	J,a4;A	32(H),G
C	l0+8(FP),I
K$16,I,I;D	I,I;C(G)(I),G;P	G,F;v	LO,F,Z,G;a3:C	80(H),I;K$32,I,I;C	I,80(H);A	G,F
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn30778(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;A	H,48a;K$4,G,J;D	J,J;C(H)(J),J;K$12,G,L;D	L,L;C(H)(L),L;W	L,J,O;P	J,L;v	LT,J,L,J;P$0,L;v	LT,J,O,J;N	I,a0;C	J,44a;AP$2,J,I;K	I<<1,I,F;A$10,G;Q G,gcasmdivs100;AE$1,G;t gcasmdivs100;An G,F,F;B gcasmdivd100;gcasmdivs100:V(F,G),8a;M Hp57(SB);C 16a,F;gcasmdivd100:
C	l0+8(FP),G
A	48a,H;C	44a,J;A	F,I;a0:K$28,G,L;D	L,L;C	I,(H)(L);W	J,I,F;A$2,G;Q G,gcasmdivs140;AE$1,G;t gcasmdivs140;An G,F,F;B gcasmdivd140;gcasmdivs140:V(F,G),8a;M Hp57(SB);C 16a,F;gcasmdivd140:
C	l0+8(FP),I
K$24,I,H;D	H,H;A	48a,J;C	F,(J)(H);K$8,I,H;D	H,H;C(J)(H),H;C	H,40a;K$16,I,I;D	I,I;C(J)(I),F;A$-2,G;Q G,gcasmdivs196;AE$1,G;t gcasmdivs196;An G,F,F;B gcasmdivd196;gcasmdivs196:V(F,G),8a;M Hp57(SB);C 16a,F;gcasmdivd196:
C	l0+8(FP),I
K$20,I,I;D	I,I;C	40a,H;K	F,H,H;A	48a,J;C	H,(J)(I)
S(R)

TEXT ·Fn30792(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	G,a2;Q	I,a1;A	32(F),H;K$16,G,J;D	J,J;C(H)(J),J;Q	J,a0
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	J,64a;K$20,G,L;T	a5;a0:A	Z,F;T	a3;a1:A	Z,F;T	a3;a2:A	Z,F;a3:
C F,r0+16(FP)
S(R)
a4:A	H,F
C	l1+12(FP),I
A	J,H;a5:C	L,68a;D	L,J;C(H)(J),J;D	J,J;C(H)(J),J;C	J,60a;K$8,J,J;D	J,J;C(H)(J),G;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,a6;C	68a,L;K$4,L,L
C	l0+8(FP),O
C	64a,U;K	U<<2,O,Y;K$20,Y,Y;P	L,Y;AK	a4;A	Z,F;T	a3;a6:C	60a,G;K$20,G,G;D	G,G;C(J)(G),F;T	a3

TEXT ·Fn30803(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a9;a0:A	32(F),O;W$32,L,L;C	L,80(F);K$20,G,L;D	L,L;C(O)(L),L;Q	L,a3;n	56(F),(O,U);l	U,L;w	a8;K	L<<4,O,L;n(L),(L,q);A	Ty4(SB),O;l	O,L;k	a7
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A(q),L;A	Z,H;A	Z,J;M(L)
A	m+0(FP),L
C	40(L),O;N	O,a2;N	F,a1;A	32(L),O;A	L,F
C	l0+8(FP),G
C	l1+12(FP),I
T	a4;a1:A$85,F;T	a6;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:K$4,G,H;D	H,H;C(O)(H),H;P	H,I;AK	a5;a4:K$8,G,G;D	G,G;C	I,(O)(G);A	F,L;A	Z,F;T	a6;a5:A	F,L;A$85,F;a6:C	80(L),G;K$32,G,G;C	G,80(L)
C F,r0+16(FP)
S(R)
a7:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:AD$0;T	a9

TEXT ·Fn30821(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$20,G,H;D	H,H;C(J)(H),H;Q	H,a3;D	G,H;C(J)(H),I;Q	I,a2;K$28,G,L;D	L,L;C(J)(L),L;K$8,L,O;D	O,O;C(J)(O),J;n	56(F),(O,U);l	U,J;w	a5;K	J<<4,O,J;n(J),(J,q);A	Ty6(SB),O;l	O,J;k	a4
A	F,m+0(FP)
C	G,l0+8(FP)
A	H,32a;A(q),H;A	L,G;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),J;A	H,F
C	l0+8(FP),G
A	32a,H;T	a2;a1:
S(R)
a2:C	Z,(J)(H);a3:K$32,G,G;D	G,G;A	Z,(J)(G);C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a4:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;T	a6

TEXT ·Fn30845(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a8;a0:
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);K$12,G,H;D	H,H;D	G,L;C(J)(H),H;C(J)(L),I;Q	I,a1;K$8,H,O;D	O,O;C(J)(O),J;n	56(F),(O,U);l	U,J;w	a7;K	J<<4,O,J;n(J),(J,q);A	Ty6(SB),O;l	O,J;k	a6
C	G,l0+8(FP)
C	H,44a;A	L,48a;A(q),J;A	H,G;M(J)
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),J
C	l0+8(FP),G
C	44a,H;A	48a,L;a1:K$24,G,O;D	O,O;C	Z,(J)(O);A	Z,(J)(L);K$8,H,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a5;K	J<<4,L,J;n(J),(J,q);A	Ty6(SB),L;l	L,J;k	a4;A(q),J;A	G,I;A	H,G;M(J)
A	m+0(FP),H
C	40(H),J;Q	J,a3;a2:
S(R)
a3:C	80(H),F;K$32,F,F;C	F,80(H)
S(R)
a4:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn30891(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),O;W$32,L,L;C	L,80(F);D	J,J;A	Z,(O)(J);K$580,G,L;D	L,L;C(O)(L),L;N	L,a1;A	F,J;T	a3;a1:K$876,G,U;D	U,U;C(O)(U),U;N	U,a2;A	F,J;T	a3;a2:K$88,L,L;D	L,L;C(O)(L),L;n	56(F),(O,U);l	U,L;w	a6;K	L<<4,O,L;n(L),(L,q);A	Ty8(SB),O;l	O,L;k	a5
A	F,m+0(FP)
A	J,32a;A(q),J;M(J)
A	m+0(FP),J
C	40(J),L;N	L,a4;A	32(J),G;A	32a,I;C	F,(G)(I);a3:C	80(J),G;K$32,G,G;C	G,80(J);A	Z,F
C F,r0+24(FP)
S(R)
a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn30944(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
j(F),AB;A	I,G;A$8740818,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a7
C	l3+20(FP),F
N	F,a0
A	m+0(FP),G
A	32(G),G
C	l2+16(FP),I
D	I,I;C(G)(I),I;T	a1;a0:
A	m+0(FP),F
C	l2+16(FP),G
A	Z,I;A$10,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37981(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a6;A	32(J),G;A	F,I;a1:P$35,I;t	a3;P$38,I;t	a2;P$40,I;k	a4;a2:A$40,I;a3:
C	l0+8(FP),H
K$56,H,H;D	H,H;C	I,(G)(H);A	Z,F;T	a5;a4:A$7,F;a5:
C F,r0+24(FP)
S(R)
a6:A	Z,F
C F,r0+24(FP)
S(R)
a7:A$12,F
C F,r0+24(FP)
S(R)

TEXT ·Fn31090(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),L;K$20,G,O;D	O,O;C(L)(O),O;K$16,G,U;D	U,U;C(L)(U),U;K$12,U,Y;P	Y,O;AW	b3
A	F,m+0(FP)
C	G,l0+8(FP)
C	U,68a;K$32,G,O;D	O,O;D	U,Y;C(L)(Y),Y;D	Y,g;c(L)(g),g;C(L)(O),O;C	O,64a;P$255,g;t	ab;P$30,g;t	aa;K$8,G,X;D	X,X;K$1,Y,d;C(L)(X),X;P$28,g;k	a2;K$3,Y,g;P	g,X;w	a0;P	d,X;w	a1;a0:K$1,Y,Y;D	Y,Y;AC(L)(Y),Y;AF$8,Y,$24,g;z	Y<<8,g,Y;AI	Y,Y;T	ac;a1:A	Z,Y;T	ac;a2:P$29,g;k	a5;K$5,Y,g;P	g,X;w	a3;P	d,X;w	a4;a3:K$1,Y,Y;D	Y,Y;C(L)(Y),Y;AS$16,Y,g;AV	Y,g,g;A$4278255360,X;u	X,g,g;AS$8,Y,Y;AV	g>>8,Y,Y;T	ac;a4:A	Z,Y;T	ac;a5:P$246,g;AK	a6;W$139,g,Y;T	ac;a6:K$2,Y,Y;P	d,X;AH	LO,f;P	Y,X;AH	HS,Y;z	f,Y,Y;P$250,g;AK	a8;Q	Y,a7;D	d,Y;c(L)(Y),Y;z	g<<8,Y,Y;A$63124,g;W	g,Y,Y;T	ac;a7:A	Z,Y;T	ac;a8:N	Y,a9;A	Z,Y;T	ac;a9:D	d,Y;c(L)(Y),Y;z	g<<8,Y,Y;A$64148,g;W	Y,g,Y;T	ac;aa:K$8,G,O;D	O,O;C(L)(O),I;A	Y,G;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn31085(SB);C 32a,F
A	m+0(FP),L
A	32(L),O;Am$16,F,$16,Y;A	L,F
C	l0+8(FP),G
C	68a,U;A	O,L;C	64a,O;T	ac;ab:K$3,Y,g;D	g,g;c(L)(g),g;K$2,Y,X;D	X,X;c(L)(X),X;K$1,Y,d;D	d,d;c(L)(d),d;Ac$16,d,$8,d;z	X<<8,d,X;z	X,g,g;AP$8,g,g;K$32768,g,g;Am$16,g,$16,Y;ac:K$128,O,g;D	g,g;C	Y,(L)(g);K$4,U,Y;D	Y,Y;C(L)(Y),Y;D	Y,g;c(L)(g),g;P$255,g;t	ao;P$30,g;t	an;K$8,G,X;D	X,X;K$1,Y,d;C(L)(X),X;P$28,g;k	af;K$3,Y,g;P	g,X;w	ad;P	d,X;w	ae;ad:K$1,Y,Y;D	Y,Y;AC(L)(Y),Y;AF$8,Y,$24,g;z	Y<<8,g,Y;AI	Y,Y;T	ap;ae:A	Z,Y;T	ap;af:P$29,g;k	ai;K$5,Y,g;P	g,X;w	ag;P	d,X;w	ah;ag:K$1,Y,Y;D	Y,Y;C(L)(Y),Y;AS$16,Y,g;AV	Y,g,g;A$4278255360,X;u	X,g,g;AS$8,Y,Y;AV	g>>8,Y,Y;T	ap;ah:A	Z,Y;T	ap;ai:P$246,g;AK	aj;W$139,g,Y;T	ap;aj:K$2,Y,Y;P	d,X;AH	LO,f;P	Y,X;AH	HS,Y;z	f,Y,Y;P$250,g;AK	al;Q	Y,ak;D	d,Y;c(L)(Y),Y;z	g<<8,Y,Y;A$63124,g;W	g,Y,Y;T	ap;ak:A	Z,Y;T	ap;al:N	Y,am;A	Z,Y;T	ap;am:D	d,Y;c(L)(Y),Y;z	g<<8,Y,Y;A$64148,g;W	Y,g,Y;T	ap;an:K$8,G,O;D	O,O;C(L)(O),I;A	Y,G;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn31085(SB);C 32a,F
A	m+0(FP),L
A	32(L),O;Am$16,F,$16,Y;A	L,F
C	l0+8(FP),G
C	68a,U;A	O,L;C	64a,O;T	ap;ao:K$3,Y,g;D	g,g;c(L)(g),g;K$2,Y,X;D	X,X;c(L)(X),X;K$1,Y,d;D	d,d;c(L)(d),d;Ac$16,d,$8,d;z	X<<8,d,X;z	g,X,g;AP$8,g,g;K$32768,g,g;Am$16,g,$16,Y;ap:K$132,O,g;D	g,g;C	Y,(L)(g);K$8,U,U;D	U,U;C(L)(U),U;D	U,Y;c(L)(Y),Y;P$255,Y;t	b1;P$30,Y;t	b0;K$8,G,G;D	G,G;K$1,U,I;C(L)(G),G;P$28,Y;k	as;K$3,U,H;P	H,G;w	aq;P	I,G;w	ar;aq:K$1,U,G;D	G,G;AC(L)(G),G;AF$8,G,$24,I;z	G<<8,I,G;AI	G,G;T	b2;ar:A	Z,G;T	b2;as:P$29,Y;k	av;K$5,U,H;P	H,G;w	at;P	I,G;w	au;at:K$1,U,G;D	G,G;C(L)(G),G;AS$16,G,I;AV	I,G,I;A$4278255360,H;u	H,I,I;AS$8,G,G;AV	I>>8,G,G;T	b2;au:A	Z,G;T	b2;av:P$246,Y;AK	aw;W$139,Y,G;T	b2;aw:K$2,U,H;P	I,G;AH	LO,J;P	H,G;AH	HS,G;z	J,G,G;P$250,Y;AK	ay;Q	G,ax;D	I,G;c(L)(G),G;z	Y<<8,G,G;A$63124,I;W	I,G,G;T	b2;ax:A	Z,G;T	b2;ay:N	G,az;A	Z,G;T	b2;az:D	I,G;c(L)(G),G;z	Y<<8,G,G;A$64148,I;W	G,I,G;T	b2;b0:K$8,G,O;D	O,O;C(L)(O),I;A	U,G;A	Z,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn31085(SB);C 32a,F
A	m+0(FP),L
A	32(L),L;Am$16,F,$16,G;C	64a,O;T	b2;b1:K$3,U,I;D	I,I;c(L)(I),I;K$2,U,H;D	H,H;c(L)(H),H;K$1,U,J;D	J,J;c(L)(J),J;Ac$16,J,$8,J;z	H<<8,J,H;z	I,H,I;AP$8,I,I;K$32768,I,I;Am$16,I,$16,G;b2:K$136,O,I;D	I,I;C	G,(L)(I);A	Z,F;T	b4;b3:A$161,F;b4:
C F,r0+16(FP)
S(R)

TEXT ·Fn31115(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$96,I,H;D	H,H;C(J)(H),H;K$300,G,L;D	L,L;C(J)(L),L;P	H,L;Aa	a2;K$304,G,L;D	L,L;C(J)(L),L;AP$8,H,O;W	H<<2,O,H;K$40,I,O;D	O,O;C(J)(O),J;n	56(F),(O,U);K	L,H,H;l	U,J;w	a5;K	J<<4,O,J;n(J),(J,q);A	Ty0(SB),G;l	G,J;k	a4
A	F,m+0(FP)
C	H,36a;A(q),H;A	I,G;A	Z,I;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),G;C	36a,I;K$180,I,J;D	J,J;C	F,(G)(J);K$208,I,I;D	I,I;C	F,(G)(I);T	a3;a1:
S(R)
a2:A	F,H;a3:C	80(H),F;K$32,F,F;C	F,80(H)
S(R)
a4:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;T	a6

TEXT ·Fn31117(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),I;D	G,H;C(I)(H),H;K$408,H,J;D	J,J;C(I)(J),J;K$16,G,L;D	L,L;C	J,(I)(L);K$416,H,H;D	H,H;C(I)(H),H;K$20,G,G;D	G,G;C	H,(I)(G);P$2,J;AW	a0;W$1,J,G;T	a3;a0:A	Z,F;a1:
C F,r0+16(FP)
S(R)
a2:W$1,G,G;a3:D	H,J;C(I)(J),J;K$16,H,H;D	H,L;C(I)(L),L;P	J,L;Aa	a4;P$1,G;k	a2;A	Z,F;T	a1;a4:A$8,F;T	a1

TEXT ·Fn31146(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;K$44,G,L;D	L,L;C(H)(J),J;C(H)(L),L;Q	L,a0;D	L,O;C(H)(O),O;Q	O,a0;K$96,O,U;D	U,U;C(H)(U),U;Q	U,a0;K$88,O,O;D	O,O;C	L,(H)(O);a0:
A	F,m+0(FP)
K$504,J,J;D	J,J;A	J,64a;C(H)(J),G;A F,8a;V(G,I),16a;M ·gcasmFwdFn30783(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;N	F,a1;A	32(H),G;A	64a,I;C(G)(I),I;K$88,I,I;D	I,I;C(G)(I),I;K$36,I,H;D	H,H;C(G)(H),H
C	l0+8(FP),J
K$36,J,L;D	L,L;C	H,(G)(L);K$28,I,H;D	H,H;A(G)(H),H;K$28,J,L;D	L,L;A	H,(G)(L);K$20,I,H;D	H,H;A(G)(H),H;K$20,J,L;D	L,L;A	H,(G)(L);K$12,I,I;D	I,I;A(G)(I),I;K$12,J,H;D	H,H;A	I,(G)(H);a1:
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn31147(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;K$44,G,L;D	L,L;C(H)(J),J;C(H)(L),L;Q	L,a0;D	L,O;C(H)(O),O;Q	O,a0;K$96,O,U;D	U,U;C(H)(U),U;Q	U,a0;K$88,O,O;D	O,O;C	L,(H)(O);a0:
A	F,m+0(FP)
K$504,J,J;D	J,J;A	J,64a;C(H)(J),G;A F,8a;V(G,I),16a;M ·gcasmFwdFn30782(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;N	F,a1;A	32(H),G;A	64a,I;C(G)(I),I;K$88,I,I;D	I,I;C(G)(I),I;K$36,I,H;D	H,H;C(G)(H),H
C	l0+8(FP),J
K$36,J,L;D	L,L;C	H,(G)(L);K$28,I,H;D	H,H;A(G)(H),H;K$28,J,L;D	L,L;A	H,(G)(L);K$20,I,H;D	H,H;A(G)(H),H;K$20,J,L;D	L,L;A	H,(G)(L);K$12,I,I;D	I,I;A(G)(I),I;K$12,J,H;D	H,H;A	I,(G)(H);a1:
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn31173(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$280,G,J;D	J,J;C(H)(J),J;P$0,J;AU	a0
A	F,m+0(FP)
C	I,l1+12(FP)
C	J,64a;K$284,G,L;D	L,L;C(H)(L),L;W$12,L,L;A$1,G;T	a3;a0:A	Z,F;a1:
C F,r0+16(FP)
S(R)
a2:
A	m+0(FP),F
A	32(F),O;K$1,H,G
C	l1+12(FP),I
C	60a,L;A	O,H;a3:C	G,68a;K$12,L,J;C	J,60a;D	J,J;C(H)(J),G;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;C	68a,H;C	64a,J;P	J,H;AG	a4;N	F,a2;a4:N	F,a0;C	60a,F;T	a1

TEXT ·Fn31235(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	I,I;C(H)(I),J;AE$1,J;t	a3;A	I,64a;K$32,G,L;D	L,L;c(H)(L),O;Q	O,a0;K$36,G,O;D	O,O;C(H)(O),U;P	J,U;t	a2;a0:K$16,G,O;D	O,O;C(H)(O),O;K$12,O,U;D	U,U;C(H)(U),U;AS$16,U,Y;AV	Y,U,Y;A$4278255360,g;u	g,Y,Y;AS$8,U,U;AV	Y>>8,U,U;Q	U,a1;K$1,J,Y;A	U,X;A	Z,d;T	ag;a1:A	Z,F;T	a4;a2:K$44,G,J;D	J,J;C(H)(J),Y;K$48,G,g;D	g,g;C(H)(g),g;P	Y,g;Aa	a5;K$16,G,X;D	X,X;D	G,d;C(H)(X),X;C(H)(d),d;K$1,U,U;T	a8;a3:A	Z,F;a4:
C F,r0+16(FP)
S(R)
a5:j	Z,(H)(L);a6:c(H)(L),J;N	J,a7;A	Z,F;T	a4;a7:K$40,G,G;D	G,G;C(H)(G),F;C(H)(O),G;C	G,(H)(I)
C F,r0+16(FP)
S(R)
a8:AP$2,Y,f;K	f<<1,f,f;K	X,f,f;K$17,f,s;D	s,s;c(H)(s),s;Ac$16,s,$8,s;K$16,f,r;D	r,r;c(H)(r),r;A	r,AA;K$18,f,AM;D	AM,AM;c(H)(AM),AM;A	AM,AY;K$19,f,Ag;D	Ag,Ag;c(H)(Ag),Ag;z	AA<<24,s,Ad;z	AY<<8,Ad,Ad;z	Ag,Ad,Ad;K$21,f,Af;D	Af,Af;c(H)(Af),Af;K$20,f,R22;D	R22,R22;c(H)(R22),R22;K$22,f,R23;D	R23,R23;c(H)(R23),R23;Ac$24,R22,$8,R22;z	Af<<16,R22,Af;z	R23<<8,Af,Af;K$23,f,R22;D	R22,R22;c(H)(R22),R22;z	Af,R22,R23;P	Ad,U;v	HI,U,Ad,U;P	R23,U;AK	ad;K$27,f,Ad;D	Ad,Ad;c(H)(Ad),Ad;K$26,f,R24;D	R24,R24;c(H)(R24),R24;K$25,f,R25;D	R25,R25;c(H)(R25),R25;K$24,f,f;D	f,f;c(H)(f),f;Ar	U,q;K	AA<<24,s,AA;K	AY<<8,AA,AA;K	Ag,AA,AA;Ac$24,r,$8,r;Ac$8,AM,$8,AM;A	R25,AY;Ac$16,R25,$8,R25;K	q,AA,AA;A	Z,F;T	aa;a9:K$1,F,F;W$1,AA,AA;A	64a,I;aa:z	f<<24,R25,R;z	R24<<8,R,R;z	Ad,R,R;P	R,AA;AW	ac;K	f<<24,U,R;K	AY<<16,R,R;K	R24<<8,R,R;K	R,Ad,R;K	AM,Ag,I;K	I,s,I;K	I,r,I;W	I,R,I;K	I,F,I;N	I,ab;P	q,F;t	ae;K	U,F,I;P	I,R23;AK	a9;K	R22,Af,I;K$1,I,U;A	64a,I;T	ad;ab:K$16,d,f;D	f,f;C(H)(f),f;P	I,f;AK	af;A	64a,I;ac:K	U,F,U;ad:K$1,Y,Y;P	Y,g;k	a8;T	a5;ae:A	64a,I;T	a5;af:C	Y,(H)(J);K	U,F,J;C	J,(H)(O);K$40,G,J;D	J,J;C	I,(H)(J);A	64a,I;T	a6;ag:K	U,d,f;AF$1,f,$31,f;AP$2,f,s;K	s<<1,s,s;K	O,s,s;K$20,s,r;D	r,r;C(H)(r),r;K$16,s,AA;D	AA,AA;C(H)(AA),AA;AS$16,r,AM;AV	AM,r,AM;u	g,AM,AM;AS$8,r,r;AS$16,AA,AY;AV	AY,AA,AY;u	g,AY,AY;AS$8,AA,AA;AV	AY>>8,AA,AA;AV	AM>>8,r,r;P	Y,AA;AK	ah;P	Y,r;w	aj;K$1,f,d;T	ai;ah:A	f,U;ai:P	d,U;AK	ag;T	al;aj:K$24,s,O;D	O,O;C(H)(O),O;W	AA,J,J;K$1,J,U;Ar	U,U;AS$16,O,d;AV	d,O,d;u	g,d,g;AS$8,O,O;AV	g>>8,O,O;P	U,O;AK	ak;K	O,J,J;K$1,J,J;T	am;ak:A	Z,J;T	am;al:A	Z,J;am:D	G,O;C(H)(O),O;P	Y,r;w	an;K$1,f,U;P	U,X;t	ar;A	U,f;an:A	L,56a;K$44,G,U;D	U,U;C	f,(H)(U);K$36,G,U;D	U,U;A	U,48a;C	Y,(H)(U);A$1,Y;j	Y,(H)(L);Q	J,ao;K$16,O,O;D	O,O;C(H)(O),O;P	O,J;w	ao;K$40,G,G;D	G,G;C	J,(H)(G);T	aq;ao:
A	F,m+0(FP)
C	G,l0+8(FP)
A F,8a;C G,16a;M ·gcasmFwdFn31236(SB)
A	m+0(FP),I
A	32(I),I;A	56a,H;c(I)(H),H;N	H,ap;A	48a,U;A	I,H;A	Z,J;A	64a,I;T	aq;ap:
C	l0+8(FP),G
K$40,G,G;D	G,G;C(I)(G),J;A	48a,U;A	I,H;A	64a,I;aq:C(H)(U),G;C	G,(H)(I);A	J,F;T	a4;ar:A	Z,F;T	a4

TEXT ·Fn31241(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	I,I;C(H)(I),J;AE$1,J;t	a3;K$32,G,L;D	L,L;c(H)(L),O;Q	O,a0;K$36,G,O;D	O,O;C(H)(O),U;P	J,U;t	a2;a0:K$16,G,O;D	O,O;C(H)(O),O;K$12,O,U;D	U,U;C(H)(U),U;AS$16,U,Y;AV	Y,U,Y;A$4278255360,g;u	g,Y,Y;AS$8,U,U;AV	Y>>8,U,U;Q	U,a1;K$1,J,J;A	U,Y;A	Z,X;T	ac;a1:A	Z,F;T	a4;a2:K$44,G,J;D	J,J;C(H)(J),Y;K$48,G,g;D	g,g;C(H)(g),g;P	Y,g;Aa	a5;K$16,G,X;D	X,X;C(H)(X),X;D	G,d;AP$2,Y,f;K	f<<1,f,f;C(H)(d),d;K	X,f,X;K$1,U,U;T	a9;a3:A	Z,F;a4:
C F,r0+16(FP)
S(R)
a5:j	Z,(H)(L);a6:c(H)(L),J;N	J,a7;A	Z,F;T	a4;a7:K$40,G,G;D	G,G;C(H)(G),F;C(H)(O),G;C	G,(H)(I)
C F,r0+16(FP)
S(R)
a8:K$12,X,X;a9:K$16,X,f;D	f,f;C(H)(f),f;K$20,X,s;D	s,s;C(H)(s),s;AS$16,f,r;AV	r,f,r;A$4278255360,AA;u	AA,r,r;AS$8,f,f;AV	r>>8,f,f;AS$16,s,r;AV	r,s,r;u	AA,r,r;AS$8,s,s;AV	r>>8,s,s;P	f,U;v	HI,U,f,U;P	s,U;AK	aa;K$24,X,f;D	f,f;C(H)(f),f;AS$16,f,s;AV	s,f,s;u	AA,s,s;AS$8,f,f;AV	s>>8,f,f;Q	f,aa;K$16,d,s;D	s,s;C(H)(s),s;P	f,s;AK	ab;aa:K$1,Y,Y;P	Y,g;k	a8;T	a5;ab:C	Y,(H)(J);K$40,G,J;D	J,J;C	f,(H)(J);C	U,(H)(O);T	a6;ac:K	U,X,d;AF$1,d,$31,d;AP$2,d,f;K	f<<1,f,f;K	O,f,f;K$20,f,s;D	s,s;C(H)(s),s;K$16,f,r;D	r,r;C(H)(r),r;AS$16,s,AA;AV	AA,s,AA;u	g,AA,AA;AS$8,s,s;AS$16,r,AM;AV	AM,r,AM;u	g,AM,AM;AS$8,r,r;AV	AM>>8,r,r;AV	AA>>8,s,s;P	J,r;AK	ad;P	J,s;w	af;K$1,d,X;T	ae;ad:A	d,U;ae:P	X,U;AK	ac;T	ag;af:K$24,f,O;D	O,O;C(H)(O),O;AS$16,O,U;AV	U,O,U;u	g,U,U;AS$8,O,O;AV	U>>8,O,O;T	ah;ag:A	Z,O;ah:D	G,U;C(H)(U),U;P	J,s;w	ai;K$1,d,g;P	g,Y;t	am;A	g,d;ai:A	I,64a;A	L,56a;K$44,G,Y;D	Y,Y;C	d,(H)(Y);K$36,G,Y;D	Y,Y;A	Y,48a;C	J,(H)(Y);A$1,J;j	J,(H)(L);Q	O,aj;K$16,U,J;D	J,J;C(H)(J),J;P	J,O;w	aj;K$40,G,G;D	G,G;C	O,(H)(G);T	al;aj:
A	F,m+0(FP)
C	G,l0+8(FP)
A F,8a;C G,16a;M ·gcasmFwdFn31242(SB)
A	m+0(FP),I
A	32(I),I;A	56a,H;c(I)(H),H;N	H,ak;A	48a,Y;A	I,H;A	Z,O;A	64a,I;T	al;ak:
C	l0+8(FP),G
K$40,G,G;D	G,G;C(I)(G),O;A	48a,Y;A	I,H;A	64a,I;al:C(H)(Y),G;C	G,(H)(I);A	O,F;T	a4;am:A	Z,F;T	a4

TEXT ·Fn31299(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;K$100,G,J;D	J,J;K$686,G,L;D	L,L;AC(H)(L),O;C(H)(J),J;Q	O,a0;C	J,52a;A	L,64a;K$692,G,L;D	L,L;A	L,56a;C(H)(L),I;A	J,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn30730(SB)
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),H;A	64a,J;AI	Z,(H)(J);A	56a,J;C	Z,(H)(J)
C	l0+8(FP),G
C	52a,J;a0:K$688,G,L;D	L,L;AC(H)(L),O;Q	O,a1;A	L,64a;K$696,G,L;D	L,L;A	L,56a;C(H)(L),I;A	J,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn30730(SB)
A	m+0(FP),H
C	40(H),J;N	J,a2;A	32(H),H;A	64a,F;AI	Z,(H)(F);A	56a,F;C	Z,(H)(F)
C	l0+8(FP),G
a1:K$684,G,F;D	F,F;j	Z,(H)(F)
S(R)
a2:
S(R)

TEXT ·Fn31349(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;W$16,L,O;C	O,80(F);K$16,G,O;D	O,O;C(J)(O),J;P$0,J;AU	a0
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	L,76a;C	J,80a;A	Z,H;T	a3;a0:A	Z,G;a1:C	L,80(F);A	G,F
C F,r0+16(FP)
S(R)
a2:A	J,F
C	l0+8(FP),G
A	L,H;C	76a,L;a3:C	H,84a;W$4,L,J;A	H,I;A	J,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31298(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a6;N	F,a4;A	32(J),H;C	76a,L;W$4,L,L;D	L,L;C(H)(L),I;A	J,F
C	l1+12(FP),G
A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;Q	F,a5
A	m+0(FP),J
a4:C	84a,L;K$1,L,L;C	80a,O;P	L,O;k	a2;A	J,F;C	76a,L;T	a0;a5:
A	m+0(FP),F
C	76a,L;C	84a,G;T	a1;a6:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn31428(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a4;a0:A	32(F),L;W$32,J,J;C	J,80(F);K$4,G,J;D	J,J;C(L)(J),J;K$196,J,O;D	O,O;A$21,U;A	U,(L)(O);K$188,J,O;D	O,O;A	Z,(L)(O);K$180,J,J;D	J,J;A$4294967275,O;A	O,(L)(J);K$52,G,J;D	J,J;K$12,G,O;D	O,O;C(L)(O),O;K$56,O,O;D	O,O;C(L)(O),O;K$8,O,O;D	O,O;C(L)(O),O;n	56(F),(U,Y);C(L)(J),G;l	Y,O;w	a3;K	O<<4,U,J;n(J),(J,q);A	Ty5(SB),L;l	L,J;k	a2
A	F,m+0(FP)
A(q),J;A	Z,I;A	Z,H;M(J)
A	m+0(FP),J
C	40(J),L;Q	L,a1;A	Z,F
C F,r0+16(FP)
S(R)
a1:C	80(J),G;K$32,G,G;C	G,80(J);A	Z,F
C F,r0+16(FP)
S(R)
a2:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a3:M	Tbnd(SB);a4:AD$0;T	a4

TEXT ·Fn31543(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),F;K$20,G,L;D	L,L;K$65,G,G;D	G,G;c(F)(G),G;C(F)(L),L;Q	G,a0;K$4,L,G;D	G,G;C(F)(G),G;K$2,L,O;D	O,O;AC(F)(O),O;K	O<<3,G,G;K$4,G,U;D	U,U;Am$10,H,$22,H;C	H,(F)(U);D	G,G;Am$10,I,$22,I;C	I,(F)(G);K$8,L,G;D	G,G;C(F)(G),G;K	O,G,G;D	G,G;P$0,J;A$1,I;A$2,H;v	NE,I,H,I;j	I,(F)(G);a0:K$2,L,G;D	G,G;AC(F)(G),I;K$1,I,I;AI	I,(F)(G)
S(R)

TEXT ·Fn31579(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$12,G,H;D	H,H;C(F)(H),J;K$8,G,L;D	L,L;C(F)(L),L;K$16,G,O;D	O,O;C(F)(O),O;K	O<<3,L,L;P	L,J;k	a0;K$4,G,G;D	G,G;C(F)(G),G;Q	G,a1;D	G,G;C(F)(G),I;N	I,a1;A$130,I;C	I,(F)(G)
S(R)
a0:D	J,G;C	I,(F)(G);C(F)(H),G;K$4,G,I;D	I,I;A$2,J;C	J,(F)(I);K$8,G,G;C	G,(F)(H);a1:
S(R)

TEXT ·Fn31580(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$12,G,H;D	H,H;C(F)(H),J;K$8,G,L;D	L,L;C(F)(L),L;K$16,G,O;D	O,O;C(F)(O),O;K	O<<3,L,L;P	L,J;k	a0;K$4,G,G;D	G,G;C(F)(G),G;Q	G,a1;D	G,G;C(F)(G),I;N	I,a1;A$130,I;C	I,(F)(G)
S(R)
a0:D	J,G;C	I,(F)(G);C(F)(H),G;K$4,G,I;D	I,I;C	Z,(F)(I);K$8,G,G;C	G,(F)(H);a1:
S(R)

TEXT ·Fn31595(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$8,G,L;D	L,L;C(J)(L),L;K$8,I,O;D	O,O;C(J)(O),O;P	L,O;t	a2;D	G,U;C(J)(U),U;D	I,Y;C(J)(Y),Y;P	U,Y;Ah	a1;AQ	a0;P$0,U;AU	a6;K$12,G,Y;D	Y,Y;C(J)(Y),Y;K$12,I,g;D	g,g;C(J)(g),g;K	U<<2,Y,Y;K	U<<2,g,g;W$4,Y,Y;W$4,g,g;T	a8;a0:A$-1,U;T	a4;a1:A$1,U;T	a4;a2:K$8,H,O;D	O,O;C	L,(J)(O);A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31625(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3
C F,r0+24(FP)
S(R)
a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:AE$1,U;k	a5;K$8,H,L;D	L,L;C	O,(J)(L);A	G,J;A	I,G;A	J,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31639(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3
C F,r0+24(FP)
S(R)
a5:K$8,H,O;D	O,O;C	L,(J)(O);A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31639(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3
C F,r0+24(FP)
S(R)
a6:A	Z,U;T	a4;a7:W$1,U,U;W$4,Y,Y;W$4,g,g;a8:D	Y,X;C(J)(X),X;D	g,d;C(J)(d),d;P	X,d;AW	aa;AK	a9;P$1,U;k	a7;T	a6;a9:A$-1,U;T	a4;aa:A$1,U;T	a4

TEXT ·Fn31597(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$12,G,H;D	H,H;C(J)(H),H;Q	H,a2;K$4,G,L;D	L,L;A	·_consts+1368(SB),O;C(J)(O),O;n	56(F),(U,Y);C(J)(L),J;l	Y,O;w	a5;K	O<<4,U,L;n(L),(L,q);A	Ty6(SB),O;l	O,L;k	a4
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),L;AP$2,J,I;A	H,G;M(L)
A	m+0(FP),H
C	40(H),J;N	J,a1
C	l0+8(FP),F
K$8,F,G;D	G,G;D	F,F;A	32(H),I;A	Z,(I)(G);A	Z,(I)(F);T	a3;a1:
S(R)
a2:A	F,H;a3:C	80(H),F;K$32,F,F;C	F,80(H)
S(R)
a4:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;T	a6

TEXT ·Fn31623(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$8,G,L;D	L,L;C(J)(L),L;K$8,I,O;D	O,O;C(J)(O),O;P	L,O;k	a2;D	G,O;C(J)(O),O;D	I,U;C(J)(U),U;P	O,U;Ah	a1;AQ	a0;P$0,O;AU	a6;K$12,G,U;D	U,U;C(J)(U),U;K$12,I,Y;D	Y,Y;C(J)(Y),Y;K	O<<2,U,U;K	O<<2,Y,Y;W$4,U,U;W$4,Y,Y;T	a8;a0:A$-1,O;T	a4;a1:A$1,O;T	a4;a2:K$8,H,O;D	O,O;C	L,(J)(O);A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31625(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3
C F,r0+24(FP)
S(R)
a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:AE$1,O;t	a5;K$8,H,O;D	O,O;C	L,(J)(O);A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31639(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3
C F,r0+24(FP)
S(R)
a5:K$8,H,O;D	O,O;P$0,L;AH	EQ,L;C	L,(J)(O);A	G,J;A	I,G;A	J,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31639(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3
C F,r0+24(FP)
S(R)
a6:A	Z,O;T	a4;a7:W$1,O,O;W$4,U,U;W$4,Y,Y;a8:D	U,g;C(J)(g),g;D	Y,X;C(J)(X),X;P	g,X;AW	aa;AK	a9;P$1,O;k	a7;T	a6;a9:A$-1,O;T	a4;aa:A$1,O;T	a4

TEXT ·Fn31626(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;AN$31,I,a3
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	32(F),J;D	G,L;A	L,80a;C	Z,(J)(L);K$8,G,O;D	O,O;C	Z,(J)(O);K$4,G,O;D	O,O;C(J)(O),O;P$0,O;AU	a0;AP$2,O,H;Q	H,a0;K$12,G,L;D	L,L;C(J)(L),G;A	Z,I;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB)
A	m+0(FP),F
C	l0+8(FP),G
C	l1+12(FP),I
A	80a,L;a0:AF$1,I,$31,H;A$2454267027,J;MUL	J,H,H;AL$35,H,H;A	H,72a;K$1,H,I;C	I,68a;A F,8a;V(G,I),16a;M ·gcasmFwdFn31607(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;N	F,a1;A	32(H),G;A	80a,I;C	68a,H;C	H,(G)(I)
C	l0+8(FP),I
K$12,I,I;D	I,I;C(G)(I),I;A	72a,H;K	H<<2,I,I;D	I,I;AP$5,H,J;W	H<<2,J,H
C	l1+12(FP),J
W	H,J,H;C	H,H;u$31,H,H;A$1,J;AP	H,J,H;C	H,(G)(I);A	Z,F;a1:
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A$-3,F
C F,r0+16(FP)
S(R)

TEXT ·Fn31667(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;W$32,H,H;C	H,80(F);D	G,H;A$25829408,L;C	L,(J)(H);K$136,G,H;D	H,H;C(J)(H),H;Q	H,a1;D	H,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a5;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a4;A(q),I;A	H,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
a1:K$196,G,G;A F,8a;C G,16a;M ·gcasmFwdFn34397(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),I
K$160,I,G;A F,8a;C G,16a;M ·gcasmFwdFn34397(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:C	80(I),G;K$32,G,G;C	G,80(I)
C	l0+8(FP),F
C F,r0+16(FP)
S(R)
a4:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn31742(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),L;C	96(F),O;W	O,L,O;A	32(F),U;P$65536,O;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
W$32,L,L;C	L,80(F);Q	I,a1
C	I,l1+12(FP)
A	I,G;A$26254212,I;A$26254172,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn15043(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a3;A	32(L),H;N	F,a2;A	L,F
C	l1+12(FP),I
A	H,U;a1:D	I,H;C(U)(H),H;K$12,H,H;D	H,H;C(U)(H),H;n	56(F),(J,L);l	L,H;w	a8;K	H<<4,J,H;n(H),(H,q);A	Ty2(SB),G;l	G,H;k	a7;A(q),H;A	I,G;M(H)
A	m+0(FP),I
C	40(I),H;Q	H,a4;T	a3;a2:D	F,J;C(H)(J),J;K$28,J,J;D	J,J;C(H)(J),H;n	56(L),(J,O);l	O,H;w	a6;K	H<<4,J,H;n(H),(H,q);A	Ty2(SB),G;l	G,H;k	a5;A(q),I;A	F,G;A	L,F;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:C	80(I),G;K$32,G,G;C	G,80(I)
C F,r0+16(FP)
S(R)
a5:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn31829(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;A F,8a;V(G,I),16a;M ·gcasmFwdFn32289(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a9;A	32(H),J;D	F,L;A$25837036,O;C	O,(J)(L);K$10,F,L;D	L,L;A	L,64a;j(J)(L),O;AE$1,O;k	a0;A$9844351,J;T	a1;a0:A	·_consts+1376(SB),U;K	O<<2,U,O;D	O,O;C(J)(O),J;a1:C	F,60a;K$12,F,L;C	L,56a;A	H,F;A$8420285,G;A	J,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),H;N	F,a8;A	64a,G;j(H)(G),G;AE$1,G;k	a2;C	60a,F;A$9844351,G;T	a7;a2:C	60a,F;K$4,F,I;D	I,I;C(H)(I),I;Q	I,a3;K$52,I,G;D	G,G;C(H)(G),G;N	G,a7;A$9844351,G;T	a7;a3:AJ$31,G,a4;A$-1,G;T	a6;a4:K$8,F,I;D	I,I;AI(H)(I),I;AJ$31,I,a5;A$-1,G;T	a6;a5:A	·_consts+1384(SB),J;K	G<<2,J,G;D	G,G;C(H)(G),G;K	G,I,G;a6:A	·_consts+1392(SB),I;K	G<<2,I,I;D	I,I;C(H)(I),G;a7:C	56a,L;A$4,I;T	ab;a8:C	56a,G;D	G,G;AI	Z,(H)(G)
C	l2+16(FP),G
D	G,G;A$1,I;C	I,(H)(G);C	60a,F
C F,r0+24(FP)
S(R)
a9:A	Z,F
C F,r0+24(FP)
S(R)
aa:W$1,I,I;K$1,G,G;K$2,L,L;ab:D	G,J;c(H)(J),J;D	L,O;AI	J,(H)(O);P$1,I;k	aa;K$18,F,G;D	G,G;AI	Z,(H)(G)
C F,r0+24(FP)
S(R)

TEXT ·Fn31916(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;C	80(F),J;W$16,J,L;C	L,80(F);K$112,G,L;D	L,L;C(H)(L),O;Q	O,a0;K$68,O,O;D	O,O;c(H)(O),O;u$255,I,U;P	U,O;t	a0
A	F,m+0(FP)
C	J,52a;K$76,G,O;D	O,O;j	I,(H)(O);C(H)(L),L;K$68,L,L;D	L,L;W$4,J,O;D	O,O;W$4,J,J;P$0,I;AH	NE,U;j	U,(H)(L);C	Z,(H)(O);A	J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn31908(SB)
A	m+0(FP),H
C	40(H),J;N	J,a1;A	H,F;C	52a,J;a0:C	J,80(F)
S(R)
a1:
S(R)

TEXT ·Fn31917(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;C	80(F),J;W$16,J,L;C	L,80(F);K$112,G,L;D	L,L;C(H)(L),O;Q	O,a0;K$445,O,O;D	O,O;c(H)(O),O;u$255,I,U;P	U,O;t	a0
A	F,m+0(FP)
C	J,52a;K$96,G,O;D	O,O;j	I,(H)(O);C(H)(L),L;K$445,L,L;D	L,L;W$4,J,O;D	O,O;W$4,J,J;P$0,I;AH	NE,U;j	U,(H)(L);C	Z,(H)(O);A	J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn31908(SB)
A	m+0(FP),H
C	40(H),J;N	J,a1;A	H,F;C	52a,J;a0:C	J,80(F)
S(R)
a1:
S(R)

TEXT ·Fn31922(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),I;C	96(F),H;W	H,I,H;P$65536,H;AG	a0;M Hp1(SB);T	a8;a0:A	32(F),H;W$32,I,I;C	I,80(F);K$112,G,I;D	I,I;C(H)(I),I;Q	I,a4
A	F,m+0(FP)
C	G,l0+8(FP)
A$116,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;N	F,a1;A	I,F;T	a4;a1:C	F,68a;A	F,G;A	I,F
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn31919(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),H;C	68a,G;K$112,G,J;D	J,J;C(H)(J),J;N	J,a5;D	G,J;C(H)(J),J;K$4,J,J;D	J,J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a7;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a6;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	I,F;a4:A	Z,G;a5:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a6:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn31961(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;C	80(F),J;W$16,J,L;C	L,80(F);K$112,G,L;D	L,L;C(H)(L),L;Q	L,a1;K$372,L,O;D	O,O;c(H)(O),U;N	U,a0;K$376,L,U;D	U,U;C(H)(U),U;P	U,I;t	a1;a0:
A	F,m+0(FP)
C	J,52a;j	Z,(H)(O);K$376,L,L;D	L,L;C	I,(H)(L);W$4,J,L;D	L,L;C	Z,(H)(L);W$4,J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn31908(SB)
A	m+0(FP),H
C	40(H),J;N	J,a2;A	H,F;C	52a,J;a1:C	J,80(F)
S(R)
a2:
S(R)

TEXT ·Fn31985(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	I,J;C(H)(J),H;P$0,H;AQ	a2
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	J,80a;A$4580,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;N	F,a0;A	32(I),G;A	80a,I;C(G)(I),H;P$0,H;AQ	a2;A$7,H;C	H,(G)(I);A	Z,F
C F,r0+16(FP)
S(R)
a0:C	F,76a;A	F,G
C	l1+12(FP),H
A	Z,J;A	I,F
C	l0+8(FP),I
A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn31986(SB)
A	m+0(FP),F
C	40(F),L;N	L,a1;A	32(F),H;A	80a,J;C(H)(J),J;P$0,J;AU	a3;C	76a,G;D	G,J;C(H)(J),J;K$4,J,J;D	J,J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a5;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a4;A(q),I;M(I)
A	m+0(FP),I
C	40(I),I;Q	I,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:C	76a,F
C F,r0+16(FP)
S(R)
a4:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);AD$0

TEXT ·Fn32067(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),O;C	O,88a;W$48,O,U;C	U,80(F);W$36,O,G;C	G,100a;A	H,I;A	Z,H;A	Z,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn34401(SB);C 40a,F
A	m+0(FP),O
C	40(O),U;N	U,a0;C	F,96a
C	l0+8(FP),H
K$4,H,G;A	F,I;A	O,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn34405(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a0;C	96a,G;A F,8a;C G,16a;M ·gcasmFwdFn34397(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a0;C	100a,G
C	l1+12(FP),I
A	Z,H;A	Z,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn34401(SB);C 40a,F
A	m+0(FP),O
C	40(O),U;N	U,a0;C	F,92a
C	l0+8(FP),H
K$40,H,G;A	F,I;A	O,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn34405(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a0;C	92a,G;A F,8a;C G,16a;M ·gcasmFwdFn34397(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:
S(R)
a1:C	88a,F;C	F,80(I)
S(R)

TEXT ·Fn32200(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
P$1977,I;Ah	a0;W$1977,I,J;D	J,L;Ac$32,J,$32,J;A$4162814457,O;MUL	O,L,L;W	L,J,J;K	J>>1,L,J;AL$38,J,J;K	J<<6,J,L;W	L,I,L;W$1977,L,L;P$31,L;AH	HI,L;z	J<<1,L,J;T	a1;a0:A$1976,L;W	I,L,O;D	O,U;Ac$32,O,$32,O;A$4162814457,Y;MUL	Y,U,U;W	U,O,O;K	O>>1,U,O;AL$38,O,O;K	O<<6,O,U;K	U,I,U;W	U,L,L;P$33,L;AH	LO,L;W	O<<1,L,L;W$2,L,J;a1:
A	F,m+0(FP)
K	I,J,J;W$579,J,H;A$19,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31688(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a2
S(R)
a2:
S(R)

TEXT ·Fn32219(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
j(F),AB;W$1601,I,G;AE$302,G;AK	a0;K$1,H,G;D	G,G;K	G>>31,H,G;K$1,G,G;u$-2,G,G;W	G,H,G;K$30,G,G;P$11,H;k	a1;A$11,H;Al	I,H,I;K$14,I,H;C	H,H;A$2290649225,J;MUL	J,H,J;ASR$36,J,J;W	H->63,J,H;AP$5,H,J;W	H<<1,J,H;W	H,I,I;K$14,I,I;P$11,I;A$30,I;v	LT,I,G,F
C F,r0+24(FP)
S(R)
a0:A	32(F),J;A	·_consts+1400(SB),L;K	I<<2,L,I;D	I,I;C(J)(I),I;D	I,I;A$11,J;W	H,J,H;C	H,H;u$31,H,H;AL	H,I,I;u$1,I,I;P$0,I;A$30,I;A$29,H;v	NE,I,H,G;a1:A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn32257(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),L;W$32,J,J;C	J,80(F);D	H,J;C(L)(J),O;P$0,O;AQ	a2;K$4,G,O;D	O,O;C(L)(O),O;N	O,a1;K$8,G,G;D	G,G;C(L)(G),G;C	G,(L)(J);T	a4;a1:D	O,J;C(L)(J),J;K$16,J,J;D	J,J;C(L)(J),J;n	56(F),(L,U);l	U,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty8(SB),G;l	G,J;k	a5
A	F,m+0(FP)
A(q),J;A	O,G;M(J)
A	m+0(FP),J
C	40(J),L;Q	L,a3;A	Z,F
C F,r0+24(FP)
S(R)
a2:A	F,J;A	I,F;a3:A	F,I;A	J,F;a4:C	80(F),G;K$32,G,G;C	G,80(F);A	I,F
C F,r0+24(FP)
S(R)
a5:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn32258(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),L;W$32,J,J;C	J,80(F);D	H,J;C(L)(J),O;P$0,O;AQ	a2;K$4,G,O;D	O,O;C(L)(O),O;N	O,a1;K$8,G,G;D	G,G;C(L)(G),G;C	G,(L)(J);A	Z,G;T	a4;a1:D	O,J;C(L)(J),J;K$20,J,J;D	J,J;C(L)(J),J;n	56(F),(L,U);l	U,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty8(SB),G;l	G,J;k	a5
A	F,m+0(FP)
A(q),J;A	O,G;M(J)
A	m+0(FP),J
C	40(J),L;Q	L,a3;A	Z,F
C F,r0+24(FP)
S(R)
a2:A	F,J;A	Z,F;a3:A	F,G;A	J,F;a4:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+24(FP)
S(R)
a5:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn32260(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:W$32,H,H;C	H,80(F);Q	G,a3
A	F,m+0(FP)
C	G,l0+8(FP)
K$140,G,H;D	H,H;C(L)(H),H;Q	H,a1;D	H,J;C(L)(J),J;K$4,J,J;D	J,J;C(L)(J),J;n	56(F),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a5;A(q),I;A	H,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
a1:K$72,G,G;A F,8a;C G,16a;M ·gcasmFwdFn34827(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),I
K$4,I,G;A F,8a;C G,16a;M ·gcasmFwdFn34827(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn33742(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a2:
S(R)
a3:A	F,I;a4:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a5:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn32301(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$4,G,H;D	H,H;C(I)(H),H;N	H,a3;K$10,G,H;D	H,H;j(I)(H),H;AJ$31,H,a0;A$-1,G;T	a2;a0:K$8,G,G;D	G,G;AI(I)(G),G;AJ$31,G,a1;A$-1,G;T	a2;a1:A	·_consts+1384(SB),J;K	H<<2,J,H;D	H,H;C(I)(H),H;K	G,H,G;a2:A	·_consts+1392(SB),H;K	G<<2,H,G;D	G,G;C(I)(G),F
C F,r0+16(FP)
S(R)
a3:K$52,H,G;D	G,G;C(I)(G),G;P$0,G;A$9844351,I;v	NE,G,I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn32322(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C	80(F),O;C	96(F),U;W	U,O,U;P$65536,U;AG	a0;M Hp1(SB);T	a5;a0:A	32(F),U;W$80,O,Y;C	Y,80(F);K$116,G,Y;D	Y,Y;C(U)(Y),g;P	g,H;t	a1;K$204,G,g;D	g,g;C	Z,(U)(g);K$192,G,g;D	g,g;C	Z,(U)(g);K$207,G,g;D	g,g;C	Z,(U)(g);K$124,G,g;D	g,g;AC(U)(g),X;u$1,X,d;u$30,X,X;P$0,d;A$2,d;v	NE,d,X,X;AI	X,(U)(g);C	H,(U)(Y);a1:W$72,O,Y;D	G,g;C(U)(g),g;K$44,g,g;D	g,g;C(U)(g),U;n	56(F),(g,X);P$0,J;v	NE,J,Y,H;l	X,U;w	a4;K	U<<4,g,U;n(U),(U,q);A	Ty13(SB),Y;l	Y,U;k	a3
A	F,m+0(FP)
C	O,36a;A(q),O;A	L,J;M(O)
A	m+0(FP),L
C	40(L),O;Q	O,a2
S(R)
a2:C	36a,F;C	F,80(L)
S(R)
a3:A	U,F;A	Y,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;T	a5

TEXT ·Fn3237(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;W$32,H,H;C	H,80(F);W$8,G,H;D	H,H;C(J)(H),L;Q	L,a1;D	L,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),J;n	56(F),(O,U);l	U,J;w	a5;K	J<<4,O,J;n(J),(J,q);A	Ty3(SB),O;l	O,J;k	a4;A	H,48a;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I;A	48a,H;C	Z,(I)(H)
C	l0+8(FP),G
a1:W$16,G,G;A F,8a;C G,16a;M ·gcasmFwdFn3096(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn13600(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:
S(R)
a3:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a4:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn32423(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$8,G,J;D	J,J;C(H)(J),J;K$56,G,L;D	L,L;c(H)(L),L;W	J,I,I;P$1,L;k	a2;AJ$31,I,a0;A	Z,G;T	a4;a0:K$12,G,J;D	J,J;C(H)(J),J;P	I,J;AQ	a1;A	Z,G;T	a4;a1:K$48,G,G;D	G,G;C(H)(G),G;K	I,G,G;D	G,G;c(H)(G),G;j	G,F
C F,r0+16(FP)
S(R)
a2:P$15,I;Aa	a3;A	Z,G;T	a4;a3:K$48,G,G;D	G,G;A(H)(G),G;Ac$2,I,$30,I;AL	I,G,G;u$15,G,G;a4:j	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn3244(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),I;C	96(F),H;W	H,I,H;P$65536,H;AG	a0;M Hp1(SB);T	a7;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
W$32,I,I;C	I,80(F);A F,8a;C G,16a;M ·gcasmFwdFn13600(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),H
P$16,H;t	a3;A	32(F),J;W$8,H,L;D	L,L;C(J)(L),G;Q	G,a1;D	G,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),J;n	56(F),(O,U);l	U,J;w	a6;K	J<<4,O,J;n(J),(J,q);A	Ty3(SB),O;l	O,J;k	a5;A	L,48a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),J
C	l0+8(FP),H
A	48a,L;a1:C	Z,(J)(L);W$16,H,G;A F,8a;C G,16a;M ·gcasmFwdFn3096(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a2:
S(R)
a3:A	F,I;a4:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a5:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn32554(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),L;C	80(F),O;C	O,84a;W$16,O,U;C	U,80(F);W$4,O,U;D	U,U;C	Z,(L)(U);W$8,O,U;D	U,U;A$25895776,Y;C	Y,(L)(U);C	80(F),U;C	U,80a;W$48,U,I;C	I,76a;C	I,80(F);K$140,G,Y;D	Y,Y;C(L)(Y),g;K$136,G,X;D	X,X;AI(L)(X),d;AF$5,d,$27,f;W$4,O,J;C	J,64a;P$0,d;v	LT,g,f,g;N	g,a0;A	Z,H;T	ad;a0:A	Y,96a;A	X,88a;K$132,G,H;C	H,72a;A	Z,g;A	Z,d;A	Z,f;A	Z,s;T	a2;a1:
C	l0+8(FP),G
C	76a,I;C	72a,H;C	84a,O;A	U,d;A	X,f;A	Y,s;C	80a,U;A	96a,Y;A	88a,X;a2:AN$31,g,ac;Q	g,a5;N	d,a3;C(L)(Y),r;AI(L)(X),AA;AF$5,AA,$27,AM;P$0,AA;v	LT,r,AM,r;P	r,g;Ah	a6;T	a7;a3:P$2,d;k	a6;C(L)(Y),r;AI(L)(X),AA;AF$5,AA,$27,AM;P$0,AA;v	LT,r,AM,r;P	r,g;w	a6;W$1,r,r;P	r,g;k	a6;K$148,G,r;D	r,r;C(L)(r),r;AJ$1,AA,a4;K$138,G,r;a4:K	g<<1,r,r;D	r,r;AC(L)(r),r;P$39,r;k	a6;T	a8;a5:C(L)(Y),r;AI(L)(X),AA;AF$5,AA,$27,AM;P$0,AA;v	LT,r,AM,r;P$0,r;AU	ab;a6:W$28,U,O;D	O,O;C	s,(L)(O);W$20,U,O;D	O,O;W$32,U,Y;D	Y,Y;C	g,(L)(Y);C	f,(L)(O);D	I,O;W$24,U,g;D	g,g;C	d,(L)(g);A(L)(Y),Y;A	Y,(L)(O);A(L)(g),O;W$40,U,Y;D	Y,Y;A	O,(L)(Y);W$16,U,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn32357(SB)
A	m+0(FP),F
A	32(F),L;C	64a,J;D	J,O;C(L)(O),O;P$0,O;AQ	aa;C	80a,O;W$8,O,U;D	U,U;W$12,O,Y;D	Y,Y;W$16,O,g;D	g,g;W$4,O,X;D	X,X;C(L)(X),X;C(L)(U),U;C(L)(Y),Y;C(L)(g),g;AE$1,X;k	a1;T	a9;a7:A	Z,H;T	ad;a8:A	Z,H;T	ad;a9:
C	l0+8(FP),G
C	76a,I;C	84a,O;C	80a,U;A$1,H;T	ad;aa:
C	l0+8(FP),G
C	76a,I;C	84a,O;C	80a,U;A	Z,H;T	ad;ab:A	Z,H;T	ad;ac:A	Z,H;ad:C	U,80(F);N	H,af;C	I,80(F);K$204,G,Y;D	Y,Y;C(L)(Y),g;K$200,G,X;D	X,X;AI(L)(X),d;AF$5,d,$27,f;P$0,d;v	LT,g,f,g;N	g,ae;A	Z,G;T	at;ae:A	Y,96a;A	X,88a;K$196,G,H;C	H,68a;A	Z,g;A	Z,d;A	Z,f;A	Z,s;T	ai;af:A$1,G;ag:C	O,80(F);A	G,F
C F,r0+16(FP)
S(R)
ah:
C	l0+8(FP),G
C	76a,I;C	68a,H;C	84a,O;A	U,d;A	X,f;A	Y,s;C	80a,U;A	96a,Y;A	88a,X;ai:AN$31,g,as;Q	g,al;N	d,aj;C(L)(Y),r;AI(L)(X),AA;AF$5,AA,$27,AM;P$0,AA;v	LT,r,AM,r;P	r,g;Ah	am;T	an;aj:P$2,d;k	am;C(L)(Y),r;AI(L)(X),AA;AF$5,AA,$27,AM;P$0,AA;v	LT,r,AM,r;P	r,g;w	am;W$1,r,r;P	r,g;k	am;K$212,G,r;D	r,r;C(L)(r),r;AJ$1,AA,ak;K$202,G,r;ak:K	g<<1,r,r;D	r,r;AC(L)(r),r;P$39,r;k	am;T	ao;al:C(L)(Y),r;AI(L)(X),AA;AF$5,AA,$27,AM;P$0,AA;v	LT,r,AM,r;P$0,r;AU	ar;am:W$28,U,O;D	O,O;C	s,(L)(O);W$20,U,O;D	O,O;W$32,U,Y;D	Y,Y;C	g,(L)(Y);C	f,(L)(O);D	I,O;W$24,U,g;D	g,g;C	d,(L)(g);A(L)(Y),Y;A	Y,(L)(O);A(L)(g),O;W$40,U,Y;D	Y,Y;A	O,(L)(Y);W$16,U,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn32357(SB)
A	m+0(FP),F
A	32(F),L;C	64a,J;D	J,O;C(L)(O),O;P$0,O;AQ	aq;C	80a,O;W$8,O,U;D	U,U;W$12,O,Y;D	Y,Y;W$16,O,g;D	g,g;W$4,O,X;D	X,X;C(L)(X),X;C(L)(U),U;C(L)(Y),Y;C(L)(g),g;AE$1,X;k	ah;T	ap;an:A	Z,G;T	at;ao:A	Z,G;T	at;ap:A	O,U;A$1,G;C	84a,O;T	at;aq:C	84a,O;C	80a,U;A	Z,G;T	at;ar:A	Z,G;T	at;as:A	Z,G;at:C	U,80(F);T	ag

TEXT ·Fn32600(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;A	H,64a;A$25857568,J;C	J,(I)(H);K$652,G,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$500,I,G;A F,8a;C G,16a;M ·gcasmFwdFn35414(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$436,I,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$284,I,G;A F,8a;C G,16a;M ·gcasmFwdFn35414(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I;A	64a,H;A$25857664,J;C	J,(I)(H)
C	l0+8(FP),I
K$136,I,G;A F,8a;C G,16a;M ·gcasmFwdFn32069(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$4,I,G;A F,8a;C G,16a;M ·gcasmFwdFn32069(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:
C	l0+8(FP),F
C F,r0+16(FP)
S(R)

TEXT ·Fn32601(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;A	H,64a;A$25857568,J;C	J,(I)(H);K$652,G,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$500,I,G;A F,8a;C G,16a;M ·gcasmFwdFn35414(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$436,I,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$284,I,G;A F,8a;C G,16a;M ·gcasmFwdFn35414(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I;A	64a,H;A$25857664,J;C	J,(I)(H)
C	l0+8(FP),I
K$136,I,G;A F,8a;C G,16a;M ·gcasmFwdFn32069(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$4,I,G;A F,8a;C G,16a;M ·gcasmFwdFn32069(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn33742(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a1;a0:
S(R)
a1:
S(R)

TEXT ·Fn32668(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;u$1536,I,H;P$1536,H;k	a0;A$384,H;T	a5;a0:AJ$10,I,a1;A$224,H;T	a5;a1:u$768,I,H;P$768,H;k	a2;A$368,H;T	a5;a2:AJ$9,I,a3;A$376,H;T	a4;a3:A$216,H;a4:AJ$8,I,a5;A$208,H;a5:A	32(F),I;K	G,H,G;K$4,G,H;D	H,H;C(I)(H),H;D	G,G;C(I)(G),G;W	G,H,F
C F,r0+16(FP)
S(R)

TEXT ·Fn3274(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;A	H,80a;C(I)(H),H;K$16,G,J;D	J,J;C(I)(J),I;Ar	I,I;AF$30,I,$1,I;W	I,H,I;AP$4,I,I;K$64,I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,68a;A	32(I),H;K$8,F,J;D	J,J;A	J,72a;A	Z,(H)(J);D	F,J;A	Z,(H)(J);K$16,F,G;C	G,64a;A	I,F
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),G;C	68a,I;K$40,I,H;D	H,H;C	Z,(G)(H);A	80a,H;C(G)(H),H;Q	H,a4
C	l0+8(FP),J
K$19,J,L;D	L,L;c(G)(L),L;AJ$1,L,a0;K$216,J,L;D	L,L;C(G)(L),L;N	L,a1;a0:K$32,J,L;T	a2;a1:A	·_consts+40(SB),O;C(G)(O),O;K	L,O,O;D	O,O;C(G)(O),L;a2:D	L,L;C(G)(L),L;D	J,J;c(G)(J),J;K$48,I,O;K	H<<4,L,U;P$1,J;k	ab;u$3,H,J;N	J,a9;T	a5;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:K$36,I,H;D	H,H;P$0,I;A$27981276,J;v	NE,I,J,I;D	I,I;A	Z,(G)(I);A$27981956,I;C	I,(G)(H);A	72a,I;C	Z,(G)(I);C	64a,F
C F,r0+16(FP)
S(R)
a5:W$1,H,H;u$268435455,H,H;P$3,H;w	a7;T	a4;a6:K$64,O,O;A	H,L;a7:K$8,L,H;D	H,H;A(G)(H),H;K$8,O,J;D	J,J;A	H,(G)(J);D	L,H;A(G)(H),H;D	O,J;A	H,(G)(J);K$24,L,H;D	H,H;A(G)(H),H;K$24,O,J;D	J,J;A	H,(G)(J);K$16,L,H;D	H,H;A(G)(H),H;K$16,O,J;D	J,J;A	H,(G)(J);K$40,L,H;D	H,H;A(G)(H),H;K$40,O,J;D	J,J;A	H,(G)(J);K$32,L,H;D	H,H;A(G)(H),H;K$32,O,J;D	J,J;A	H,(G)(J);K$48,L,H;D	H,H;A(G)(H),H;K$48,O,J;D	J,J;A	H,(G)(J);K$56,L,H;D	H,H;A(G)(H),H;K$56,O,J;D	J,J;A	H,(G)(J);K$64,L,H;P	H,U;k	a6;T	a4;a8:W$1,J,J;a9:K$8,L,Y;D	Y,Y;A(G)(Y),Y;K$8,O,g;D	g,g;A	Y,(G)(g);D	L,Y;A(G)(Y),Y;D	O,g;A	Y,(G)(g);K$16,O,O;K$16,L,L;P$1,J;k	a8;T	a5;aa:K$16,O,O;A	H,L;ab:K$4,L,H;D	H,H;C(G)(H),H;D	L,J;C(G)(J),J;K$8,L,Y;D	Y,Y;C(G)(Y),Y;K$8,O,g;D	g,g;C	Y,(G)(g);K$4,O,g;D	g,g;C	H,(G)(g);D	O,H;C	J,(G)(H);AO$65280,Y;t	ac;D	J,H;C(G)(H),J;K$1,J,J;C	J,(G)(H);ac:K$12,L,H;D	H,H;C(G)(H),H;K$12,O,J;D	J,J;C	H,(G)(J);K$16,L,H;P	H,U;k	aa;T	a4

TEXT ·Fn32749(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$8,G,H;D	H,H;j	Z,(I)(H);K$4,G,H;D	H,H;A$34,J;C	J,(I)(H);D	G,H;K$12,G,J;C	J,(I)(H);K$60,G,H;K$84,G,J;D	J,J;j	Z,(I)(J);K$76,G,J;D	J,J;A$8927,L;A	L,(I)(J);K$68,G,L;D	L,L;A$11884901889,O;A	O,(I)(L);D	H,H;A$4294967291705032713,L;A	L,(I)(H);K$72,G,H;D	H,H;A$3,L;C	L,(I)(H);C	Z,(I)(J);A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn32811(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	ab;a0:A	32(F),J;W$32,H,H;C	H,80(F);D	G,H;C(J)(H),L;K$28,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	aa;K	J<<4,L,J;n(J),(J,q);A	Ty2(SB),L;l	L,J;k	a9
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	H,48a;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),H;A	48a,J;C(H)(J),J;K$32,J,J;D	J,J;C(H)(J),H;n	56(I),(J,L);l	L,H;w	a8;K	H<<4,J,H;n(H),(H,q);A	Ty2(SB),G;l	G,H;k	a7;C	F,44a;A(q),H;A	I,F
C	l0+8(FP),G
M(H)
A	m+0(FP),I
C	40(I),H;N	H,a2;C	44a,H;P	H,F;k	a1;A	Z,F;T	a4;a1:A	32(I),J;D	H,H;C(J)(H),G;D	G,H;C(J)(H),H;K$16,H,H;D	H,H;C(J)(H),H;n	56(I),(J,L);l	L,H;w	a6;K	H<<4,J,H;n(H),(F,q);A	Ty0(SB),H;l	H,F;k	a5;A(q),H;A	I,F
C	l1+12(FP),I
M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	H,I;a4:C	80(I),G;K$32,G,G;C	G,80(I)
C F,r0+16(FP)
S(R)
a5:A	H,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);aa:M	Tbnd(SB);ab:AD$0;T	ab

TEXT ·Fn32853(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$8,G,H;D	H,H;A	Z,(I)(H);K$16,G,H;D	H,H;AI	Z,(I)(H);K$24,G,H;D	H,H;A	Z,(I)(H);K$32,G,H;D	H,H;A	Z,(I)(H);K$40,G,H;D	H,H;A	Z,(I)(H);K$48,G,H;D	H,H;A	Z,(I)(H);K$56,G,H;D	H,H;AI	Z,(I)(H);D	G,H;A$25855028,J;C	J,(I)(H);K$140,G,H;D	H,H;A$2,J;AI	J,(I)(H);K$136,G,H;D	H,H;A$26254004,L;C	L,(I)(H);K$76,G,H;D	H,H;AI	J,(I)(H);K$72,G,H;D	H,H;C	L,(I)(H);K$64,G,H;D	H,H;A	Z,(I)(H);K$4,G,H;D	H,H;A$1,J;j	J,(I)(H);K$72,G,G;A F,8a;C G,16a;M ·gcasmFwdFn35503(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0
C	l0+8(FP),I
K$136,I,G;A F,8a;C G,16a;M ·gcasmFwdFn35503(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	32(I),G
C	l0+8(FP),F
K$200,F,I;D	I,I;AI	Z,(G)(I)
C F,r0+16(FP)
S(R)

TEXT ·Fn3286(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;A	H,80a;C(I)(H),H;K$16,G,J;D	J,J;C(I)(J),I;Ar	I,I;AF$30,I,$1,I;W	I,H,I;AP$4,I,I;K$64,I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,68a;A	32(I),H;K$8,F,J;D	J,J;A	J,72a;A	Z,(H)(J);D	F,J;A	Z,(H)(J);K$16,F,G;C	G,64a;A	I,F
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),G;C	68a,I;K$40,I,H;D	H,H;C	Z,(G)(H);A	80a,H;C(G)(H),H;Q	H,a4
C	l0+8(FP),J
K$19,J,L;D	L,L;c(G)(L),L;AJ$1,L,a0;K$216,J,L;D	L,L;C(G)(L),L;N	L,a1;a0:K$32,J,L;T	a2;a1:A	·_consts+40(SB),O;C(G)(O),O;K	L,O,O;D	O,O;C(G)(O),L;a2:D	L,L;C(G)(L),L;D	J,J;c(G)(J),J;K$48,I,O;K	H<<4,L,U;P$1,J;k	ab;u$3,H,J;N	J,a9;T	a5;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:K$12,I,H;D	H,H;P$0,I;A$27981276,J;v	NE,I,J,I;D	I,I;A	Z,(G)(I);j	Z,(G)(H);A	72a,I;C	Z,(G)(I);C	64a,F
C F,r0+16(FP)
S(R)
a5:W$1,H,H;u$268435455,H,H;P$3,H;w	a7;T	a4;a6:K$64,O,O;A	H,L;a7:K$8,L,H;D	H,H;A(G)(H),H;K$8,O,J;D	J,J;A	H,(G)(J);D	L,H;A(G)(H),H;D	O,J;A	H,(G)(J);K$24,L,H;D	H,H;A(G)(H),H;K$24,O,J;D	J,J;A	H,(G)(J);K$16,L,H;D	H,H;A(G)(H),H;K$16,O,J;D	J,J;A	H,(G)(J);K$40,L,H;D	H,H;A(G)(H),H;K$40,O,J;D	J,J;A	H,(G)(J);K$32,L,H;D	H,H;A(G)(H),H;K$32,O,J;D	J,J;A	H,(G)(J);K$48,L,H;D	H,H;A(G)(H),H;K$48,O,J;D	J,J;A	H,(G)(J);K$56,L,H;D	H,H;A(G)(H),H;K$56,O,J;D	J,J;A	H,(G)(J);K$64,L,H;P	H,U;k	a6;T	a4;a8:W$1,J,J;a9:K$8,L,Y;D	Y,Y;A(G)(Y),Y;K$8,O,g;D	g,g;A	Y,(G)(g);D	L,Y;A(G)(Y),Y;D	O,g;A	Y,(G)(g);K$16,O,O;K$16,L,L;P$1,J;k	a8;T	a5;aa:K$16,O,O;A	H,L;ab:K$4,L,H;D	H,H;C(G)(H),H;D	L,J;C(G)(J),J;K$8,L,Y;D	Y,Y;C(G)(Y),Y;K$8,O,g;D	g,g;C	Y,(G)(g);K$4,O,g;D	g,g;C	H,(G)(g);D	O,H;C	J,(G)(H);AO$65280,Y;t	ac;D	J,H;C(G)(H),J;K$1,J,J;C	J,(G)(H);ac:K$12,L,H;D	H,H;C(G)(H),H;K$12,O,J;D	J,J;C	H,(G)(J);K$16,L,H;P	H,U;k	aa;T	a4

TEXT ·Fn32961(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$48,G,L;D	L,L;C(J)(L),L;P$0,L;AU	a0;D	G,G;C(J)(G),G;T	a3;a0:A$5,F;a1:
C F,r0+24(FP)
S(R)
a2:W$1,L,L;K$12,G,G;a3:D	G,O;C(J)(O),O;P	O,I;k	a4;K$4,G,O;D	O,O;C(J)(O),O;P	O,H;t	a5;a4:P$1,L;k	a2;T	a6;a5:K$8,G,G;D	G,G;C(J)(G),F;T	a1;a6:A$5,F;T	a1

TEXT ·Fn33044(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$4,G,L;D	L,L;A	L,64a;C(J)(L),O;AE$1,O;Ah	a0;K$8,G,U;D	U,U;C(J)(U),U;P	O,U;AQ	a1;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
K$1,O,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn35902(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;Q	F,a2;A	32(J),J;A	64a,F;C(J)(F),O
C	l0+8(FP),G
C	l1+12(FP),I
A	F,L;a1:K$16,G,F;D	F,F;C(J)(F),F;K	O<<2,F,F;D	F,F;C	I,(J)(F);C(J)(L),F;K$1,F,F;C	F,(J)(L);a2:
S(R)
a3:
S(R)

TEXT ·Fn33058(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;W$32,H,H;C	H,80(F);K$4,G,H;D	H,H;C(J)(H),H;Q	H,a1;D	H,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a8;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a7;A(q),I;A	H,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),J
C	l0+8(FP),G
a1:K$20,G,H;D	H,H;C(J)(H),H;Q	H,a2;D	H,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a5;A(q),I;A	H,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a3
C	l0+8(FP),G
a2:K$24,G,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:C	80(I),G;K$32,G,G;C	G,80(I)
C	l0+8(FP),F
C F,r0+16(FP)
S(R)
a5:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn331(SB),$16-36
E
A m+0(FP),F
A l0+8(FP),G
A l1+16(FP),I
A l2+24(FP),H
j(F),AB;W$13,I,J;Aq$12,J;w	a0;A	Z,G;T	a5;a0:l$0,H;AQ	a1;A	Z,G;T	a5;a1:TST$3,G;k	a3;A$-6640827866535438581,J;SMULH	J,G,J;K	J,G,J;ASR$6,J,L;W	G->63,L,L;A$100,O;MUL	L,O,L;l	L,G;t	a2;A$9854240,G;T	a4;a2:ASR$8,J,J;W	G->63,J,J;A$400,L;MUL	J,L,J;l	J,G;k	a3;A$9854240,G;T	a4;a3:A$9854304,G;a4:A	32(F),J;K	I<<2,G,G;D	G,G;C(J)(G),G;l	G,H;AH	LE,G;a5:A	G,F
C F,r0+32(FP)
S(R)

TEXT ·Fn33217(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),I;K$736,G,H;D	H,H;C(I)(H),J;K$732,G,G;D	G,G;C(I)(G),G;K$8,G,L;D	L,L;C(I)(L),L;K$4,G,O;D	O,O;AI(I)(O),O;AF$5,O,$27,U;P$0,O;v	LT,L,U,L;P	J,L;t	a5;AK	a0;A$65535,O;T	a3;a0:K$16,G,U;D	U,U;C(I)(U),U;AJ$1,O,a1;K$6,G,U;a1:K	J<<1,U,G;D	G,O;AC(I)(O),O;u$63488,O,Y;A$55296,g;P	g,Y;k	a3;AN$10,O,a2;K$1,J,G;P	G,L;t	a3;K	G<<1,U,G;D	G,G;AC(I)(G),G;u$64512,G,L;A$56320,U;P	U,L;k	a3;K	O<<10,G,G;A$56613888,L;W	L,G,G;T	a4;a2:P$0,J;AU	a3;W$2,G,G;D	G,G;AC(I)(G),G;u$64512,G,L;P	g,L;k	a3;K	G<<10,O,G;A$56613888,L;W	L,G,O;a3:A	O,G;a4:P$65536,G;A$1,L;A$2,O;v	LO,L,O,L;K	J,L,J;C	J,(I)(H);T	a6;a5:A$-1,G;a6:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn33240(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),I;AE$1,J;t	a0;P$192,J;k	a3;A$256,F;T	a1;a0:A	Z,F;a1:D	G,H;C(I)(H),H;AJ$31,H,a2;A$1,H;T	a4;a2:P	H,F;k	a3;A$1,H;T	a5;a3:A$512,F;A	Z,H;a4:D	G,G;C	F,(I)(G);a5:A	H,F
C F,r0+24(FP)
S(R)

TEXT ·Fn33374(SB),$64-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;D	J,J;C(L)(J),O;P$0,O;AQ	a2;Q	H,a1;P$1,H;t	a0;A$1,I;C	I,(L)(J);T	a2;a0:K$20,I,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn34402(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,a3
S(R)
a1:K$12,I,H;D	H,H;C(L)(H),H;K$60,I,J;D	J,J;c(L)(J),J;K$88,H,H;K$20,I,L;P$0,J;v	NE,L,H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn34402(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,a3
S(R)
a2:A F,8a;M ·gcasmFwdFn34415(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a3;A	F,I;A	G,F
C	l0+8(FP),G
A F,8a;V(G,I),16a;M ·gcasmFwdFn34402(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;Q	H,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn33392(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),U;D	J,Y;C(U)(Y),g;P$0,g;AQ	a2;K$4,I,g;D	g,g;C(U)(g),g;D	H,X;D	I,d;C(U)(d),I;C(U)(X),X;P$0,g;A$1,d;v	NE,I,d,f;Q	f,a1;K$4,H,f;D	f,f;C(U)(f),L;N	X,a0;N	L,a1;a0:
A	F,m+0(FP)
A	g,H;A	J,O;A	X,J;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn33393(SB);C 40a,F
A	m+0(FP),U
C	40(U),U;Q	U,a3;A	Z,F
C F,r0+24(FP)
S(R)
a1:C	d,(U)(Y);A	Z,F
C F,r0+24(FP)
S(R)
a2:A	Z,F;a3:
C F,r0+24(FP)
S(R)

TEXT ·Fn33425(SB),$64-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
C l7+36(FP),Y
A	32(F),X;P$12,J;w	a5;AO$3,H;t	a0;A	Z,g;T	a3;a0:C	H,d;A$2748779070,f;MUL	d,f,f;ASR$38,f,s;W	d->63,s,s;A$100,r;Al	s,r,s;P	s,H;t	a1;A$12,g;T	a3;a1:ASR$40,f,f;W	d->63,f,d;A$400,f;Al	d,f,d;P	d,H;t	a2;A	Z,g;T	a3;a2:A$12,g;a3:K	J,g,d;A$25843488,f;K	d,f,d;D	d,d;D	G,f;C(X)(f),f;K$20,f,f;D	f,f;C(X)(f),f;n	56(F),(s,r);j(X)(d),X;l	r,f;w	a7;K	f<<4,s,d;n(d),(d,q);A	Ty14(SB),f;l	f,d;k	a6
A	F,m+0(FP)
A(q),d;A	Y,g;A	X,Y;M(d)
A	m+0(FP),X
C	40(X),X;Q	X,a4;A	Z,F
C F,r0+40(FP)
S(R)
a4:
C F,r0+40(FP)
S(R)
a5:D	Y,G;A$1,I;C	I,(X)(G);A	Z,F
C F,r0+40(FP)
S(R)
a6:A	d,F;A	f,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);AD$0

TEXT ·Fn33433(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
y l1+16(FP),F0
C l2+24(FP),I
A	32(F),H;D	I,J;C(H)(J),H;P$0,H;AU	a0;A	Z,F;T	a8;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
y	F0,l1+16(FP)
C	I,l2+24(FP)
A	J,72a;A$256,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a9;Q	F,aa;A	F,G
C	l2+24(FP),H
A	I,F
C	l0+8(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn32111(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a9;C	F,68a;A	32(J),L;A	72a,O;C(L)(O),U;P$0,U;AQ	a7;y	·gcf64_43846a3eddf8cd80(SB),F1
y	l1+16(FP),F0
Aj	F0,F1;BPL	a2;K$140,F,U;D	U,U;c(L)(U),U;AJ$4,U,a1;A	U,O;y	·gcf64_43846a3eddf8cd80(SB),F0;T	a6;a1:A$1,H;C	H,(L)(O);T	a7;a2:y	·gcf64_c384763b62073280(SB),F1;Aj	F1,F0;BPL	a4;K$140,F,U;D	U,U;c(L)(U),U;AJ$4,U,a3;A	U,O;y	·gcf64_c384763b62073280(SB),F0;T	a6;a3:A$1,H;C	H,(L)(O);T	a7;a4:A	J,F;A F,8a;y F0,16a;M ·gcasmFwdFn34592(SB);C 24a,F
A	m+0(FP),G
A	32(G),I;Q	F,a5;A	72a,H;A$1,J;C	J,(I)(H);C	68a,F;A	G,J;A	I,L;T	a7;a5:C	68a,J;K$140,J,L;D	L,L;c(I)(L),O;A	J,F;A	G,J;A	I,L
y	l1+16(FP),F0
a6:A	L,80a;K$128,F,U;D	U,U;y	F0,(L)(U);u$240,O,O;A$9,U;z	U,O,O;K$140,F,U;D	U,U;j	O,(L)(U);K$4,F,G;A	J,F;A	Z,I;A$120,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);C	68a,G;K$124,G,J;D	J,J;A$2,L;A	80a,O;j	L,(O)(J);A	G,F
A	m+0(FP),J
A	O,L;a7:D	F,H;C(L)(H),O;K$48,O,O;D	O,O;C(L)(O),L;n	56(J),(O,U);l	U,L;w	ae;K	L<<4,O,L;n(L),(L,q);A	Ty0(SB),G;l	G,L;k	ad;A	H,72a;A(q),H;A	F,G
C	l2+24(FP),I
A	J,F;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a9;A	32(H),J;A	72a,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(H),(L,O);l	O,J;w	ac;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),G;l	G,J;k	ab;C	F,64a;A(q),I;A	H,F;C	68a,G;M(I)
A	m+0(FP),I
C	40(I),I;N	I,a9;C	64a,F;a8:
C F,r0+32(FP)
S(R)
a9:A	Z,F
C F,r0+32(FP)
S(R)
aa:A	32(I),G;A	72a,I;A$7,H;C	H,(G)(I);A	Z,F
C F,r0+32(FP)
S(R)
ab:A	J,F;A	Ty1(SB),I;M	Tsig(SB);ac:M	Tbnd(SB);ad:A	L,F;A	Ty1(SB),I;M	Tsig(SB);ae:M	Tbnd(SB);AD$0

TEXT ·Fn33477(SB),$96-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;K$4,G,J;D	J,J;A	J,80a;C(H)(J),L;Q	L,a0;D	L,O;C(H)(O),O;K$4,O,O;D	O,O;C(H)(O),H;n	56(F),(O,U);l	U,H;w	a8;K	H<<4,O,H;n(H),(H,q);A	Ty3(SB),O;l	O,H;k	a7;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),H
C	l0+8(FP),G
A	80a,J;a0:K$8,G,L;D	L,L;C(H)(L),L;Q	L,a1;C	L,68a;K$24,L,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a2;C	68a,G;A F,8a;C G,16a;M ·gcasmFwdFn33742(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),H
C	l0+8(FP),G
A	80a,J;a1:K$12,G,L;D	L,L;C(H)(L),G;Q	G,a4;D	G,O;C(H)(O),O;K$4,O,O;D	O,O;C(H)(O),H;n	56(F),(O,U);l	U,H;w	a6;K	H<<4,O,H;n(H),(H,q);A	Ty3(SB),O;l	O,H;k	a5;A	L,72a;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:
S(R)
a3:A	32(I),H;A	80a,J;A	72a,L;a4:C	Z,(H)(L);A	Z,(H)(J)
S(R)
a5:A	H,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	H,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);AD$0

TEXT ·Fn33515(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
y l1+16(FP),F0
C l2+24(FP),I
A	32(F),J;D	I,L;C(J)(L),O;P$0,O;AQ	a7;K$76,G,O;D	O,O;C(J)(O),U;Q	U,a9
A	F,m+0(FP)
C	G,l0+8(FP)
y	F0,l1+16(FP)
C	I,l2+24(FP)
A	L,88a;A	O,80a;C	U,76a;y	·gcf64_43846a3eddf8cd80(SB),F1;Aj	F0,F1;BPL	a1;K$140,U,Y;D	Y,Y;c(J)(Y),Y;AJ$4,Y,a0;y	·gcf64_43846a3eddf8cd80(SB),F1;T	a5;a0:A$1,U;C	U,(J)(L);T	a6;a1:y	·gcf64_c384763b62073280(SB),F1;Aj	F1,F0;BPL	a3;K$140,U,Y;D	Y,Y;c(J)(Y),Y;AJ$4,Y,a2;y	·gcf64_c384763b62073280(SB),F1;T	a5;a2:A$1,U;C	U,(J)(L);T	a6;a3:A F,8a;y F0,16a;M ·gcasmFwdFn34592(SB);C 24a,F
A	m+0(FP),G
A	32(G),I;Q	F,a4;A	88a,L;A$1,O;C	O,(I)(L);A	G,F
C	l0+8(FP),G
A	80a,O;A$1,U
y	l1+16(FP),F0
A	I,J
C	l2+24(FP),I
T	a6;a4:C	76a,J;K$140,J,L;D	L,L;c(I)(L),Y;A	G,F;A	J,U;A	I,J
y	l1+16(FP),F1
a5:A	J,96a;K$128,U,L;D	L,L;y	F1,(J)(L);u$240,Y,L;A$9,O;z	O,L,L;K$140,U,O;D	O,O;j	L,(J)(O);K$4,U,G;A	Z,I;A$120,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);C	76a,J;K$124,J,J;D	J,J;A$2,L;A	96a,O;j	L,(O)(J)
A	m+0(FP),F
C	l0+8(FP),G
C	l2+24(FP),I
A	88a,L;A	80a,O;A$1,U
y	l1+16(FP),F0
A	96a,J;a6:C(J)(L),L;P$0,L;AQ	a7;K$328,G,L;D	L,L;y	F0,(J)(L);K$352,G,L;D	L,L;A$1,Y;j	Y,(J)(L);C(J)(O),G;A	I,H;A	U,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn31686(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a8;A	32(J),G
C	l0+8(FP),I
K$340,I,I;D	I,I;C	F,(G)(I);a7:
S(R)
a8:
S(R)
a9:A$1,F;C	F,(J)(L)
S(R)

TEXT ·Fn33527(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a8;a0:
A	F,m+0(FP)
C	I,l1+12(FP)
A	32(F),J;W$32,H,H;C	H,80(F);K$324,G,H;D	H,H;A	H,80a;C(J)(H),G;Q	G,a1;D	G,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a7;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a6;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a3;a1:A$840,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;N	F,a2;A	32(I),G;T	a5;a2:C	F,76a;A	F,G;A	I,F
C	l1+12(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn33603(SB)
A	m+0(FP),H
C	40(H),J;Q	J,a4;a3:
S(R)
a4:A	32(H),G;C	76a,F;A	H,I;a5:A	80a,H;C	F,(G)(H);C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a6:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn33622(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	I,I;C(H)(I),H;P$0,H;AU	a0;A	Z,I;T	a5;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	I,64a;A$28248920,G;A F,8a;C G,16a;M ·gcasmFwdFn35368(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I
C	l0+8(FP),H
K$836,H,J;D	J,J;A	J,56a;C(I)(J),L;N	L,a4;A$44,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;N	F,a1;A	32(I),H;A	64a,J;A$7,L;C	L,(H)(J);A	I,F;A	H,I;T	a4;a1:
C	l0+8(FP),H
K$76,H,H;A	F,G;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn33732(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	32(H),I;A	56a,J;C	F,(I)(J);A	H,F;a4:A	·_consts+1408(SB),H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn37808(SB)
A	m+0(FP),I
A	32(I),I;A	56a,H;C(I)(H),I;a5:A	I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn33656(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$4,G,H;D	H,H;C(J)(H),L;P$1,L;AQ	a3
A	F,m+0(FP)
D	G,H;C(J)(H),H;Q	H,a1;D	H,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a5
C	G,l0+8(FP)
A(q),I;A	H,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
a1:A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a2:
S(R)
a3:W$1,L,G;C	G,(J)(H);A	F,I;a4:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a5:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn33759(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;W$32,H,H;C	H,80(F);D	G,H;A$25887664,L;C	L,(J)(H);K$76,G,L;D	L,L;C(J)(L),L;Q	L,a1;D	L,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),J;n	56(F),(O,U);l	U,J;w	a5;K	J<<4,O,J;n(J),(J,q);A	Ty3(SB),O;l	O,J;k	a4;A	H,64a;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),J
C	l0+8(FP),G
A	64a,H;a1:A$25887556,I;C	I,(J)(H);K$4,G,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:C	80(I),G;K$32,G,G;C	G,80(I)
C	l0+8(FP),F
C F,r0+16(FP)
S(R)
a4:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn33762(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;P	G,I;t	ad;A	32(F),H;D	G,J;C(H)(J),J;W$4,J,J;D	J,J;C(H)(J),J;K$4,J,J;D	J,J;C(H)(J),J;D	I,L;C(H)(L),L;W$4,L,L;D	L,L;C(H)(L),L;K$4,L,L;D	L,L;C(H)(L),L;P	J,L;t	a0;A	Z,G;T	ac;a0:K$76,G,J;D	J,J;C(H)(J),J;K$76,I,L;D	L,L;C(H)(L),L;P	J,L;k	a1;A$1,J;T	a9;a1:D	J,O;C(H)(O),O;W$4,O,O;D	O,O;C(H)(O),O;K$4,O,O;D	O,O;C(H)(O),O;D	L,U;C(H)(U),U;W$4,U,U;D	U,U;C(H)(U),U;K$4,U,U;D	U,U;C(H)(U),U;P	O,U;t	a2;A	Z,J;T	a9;a2:K$4,J,O;D	O,O;C(H)(O),O;K$4,L,U;D	U,U;C(H)(U),U;P	O,U;t	a3;A	Z,J;T	a9;a3:K$8,J,O;D	O,O;C(H)(O),O;K$8,L,U;D	U,U;C(H)(U),U;P	O,U;t	a4;A	Z,J;T	a9;a4:K$12,J,O;D	O,O;C(H)(O),O;K$12,L,U;D	U,U;C(H)(U),U;P	O,U;t	a5;A	Z,J;T	a9;a5:K$16,J,O;D	O,O;C(H)(O),O;K$16,L,U;D	U,U;C(H)(U),U;P	O,U;t	a6;A	Z,J;T	a9;a6:K$20,J,O;D	O,O;C(H)(O),O;K$20,L,U;D	U,U;C(H)(U),U;P	O,U;t	a7;A	Z,J;T	a9;a7:K$24,J,O;D	O,O;C(H)(O),O;K$24,L,U;D	U,U;C(H)(U),U;P	O,U;t	a8;A	Z,J;T	a9;a8:K$28,J,J;D	J,J;C(H)(J),J;K$28,L,L;D	L,L;C(H)(L),L;P	J,L;AH	EQ,J;a9:N	J,aa;A	Z,G;T	ac;aa:K$80,G,J;D	J,J;C(H)(J),J;K$80,I,L;D	L,L;C(H)(L),L;P	J,L;t	ab;A	Z,G;T	ac;ab:K$84,G,G;D	G,G;C(H)(G),G;K$84,I,I;D	I,I;C(H)(I),I;P	G,I;AH	EQ,G;ac:A	G,F
C F,r0+16(FP)
S(R)
ad:A$1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn33779(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;K$80,G,O;D	O,O;C(L)(O),O;P$0,O;AQ	a0;A	Z,F;T	a4;a0:K$84,G,U;D	U,U;C(L)(U),U;N	U,a1;A	Z,F;T	a4;a1:K	O<<3,U,O;W$8,O,O;D	O,O;K$76,G,G;D	G,G;C(L)(G),G;y(L)(O),F0;P$2,G;t	a2;As	I,F1;Ak	F1,F0,F0;a2:N	G,a3;As	H,F1;Ak	F1,F0,F0;a3:D	J,G;y	F0,(L)(G);A$1,F;a4:
C F,r0+24(FP)
S(R)

TEXT ·Fn33785(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;W$32,H,H;C	H,80(F);D	G,H;A$25887940,L;C	L,(J)(H);K$16,G,H;D	H,H;C(J)(H),H;Q	H,a1;D	H,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a8;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a7;A(q),I;A	H,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),J
C	l0+8(FP),G
a1:K$20,G,H;D	H,H;C(J)(H),H;Q	H,a4;D	H,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a5;A(q),I;A	H,G;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	I,F
C	l0+8(FP),G
a4:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a5:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn33898(SB),$64-12
E
A m+0(FP),F
A	32(F),I;A	·_consts+1416(SB),H;C(I)(H),G;Q	G,a0;A F,8a;C G,16a;M ·gcasmFwdFn35414(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;A	F,G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn33742(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I;a0:A	·_consts+1416(SB),H;C	Z,(I)(H);A	·_consts+1424(SB),H;C(I)(H),G;Q	G,a1;A F,8a;C G,16a;M ·gcasmFwdFn35414(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;A	F,G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn33742(SB)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),I;a1:A	·_consts+1432(SB),G;C	Z,(I)(G);A	·_consts+1424(SB),G;C	Z,(I)(G);A	·_consts+1440(SB),G;C	Z,(I)(G);A$1,F
C F,r0+8(FP)
S(R)
a2:A	Z,F
C F,r0+8(FP)
S(R)

TEXT ·Fn34012(SB),$48-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
A	32(F),U;K$8,G,Y;D	Y,Y;A$25890616,g;C	g,(U)(Y);K$4,G,Y;D	Y,Y;A$25890584,g;C	g,(U)(Y);D	G,Y;A$25890520,g;C	g,(U)(Y);K$12,G,Y;D	Y,Y;A$26254004,g;C	g,(U)(Y);K$84,G,Y;D	Y,Y;A$-1,g;A	g,(U)(Y);K$80,G,Y;D	Y,Y;C	L,(U)(Y);K$76,G,L;D	L,L;C	O,(U)(L);K$16,G,L;D	L,L;A$2,O;AI	O,(U)(L);D	I,L;C(U)(L),L;K$12,L,L;D	L,L;C(U)(L),L;n	56(F),(O,U);l	U,L;w	a2;K	L<<4,O,L;n(L),(L,q);A	Ty13(SB),O;l	O,L;k	a1
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),L;K$12,G,O;A	I,G;A	H,I;A	J,H;A	O,J;M(L)
A	m+0(FP),L
C	40(L),L;Q	L,a0;A	Z,F
C F,r0+32(FP)
S(R)
a0:
C	l0+8(FP),F
C F,r0+32(FP)
S(R)
a1:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a2:M	Tbnd(SB);AD$0

TEXT ·Fn3403(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;A	H,64a;C(I)(H),H;K$16,G,J;D	J,J;C(I)(J),I;Ar	I,I;AF$30,I,$1,I;W	I,H,I;AP$4,I,I;K$80,I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,60a;A	32(I),H;K$24,F,J;D	J,J;A	Z,(H)(J);K$16,F,J;D	J,J;A	Z,(H)(J);K$8,F,J;D	J,J;A	Z,(H)(J);D	F,J;A	Z,(H)(J);A	F,G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn3405(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;C	60a,H;K$32,H,G;C	G,56a
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),G;C	60a,I;K$56,I,H;D	H,H;C	Z,(G)(H);A	64a,H;C(G)(H),H;Q	H,a4
C	l0+8(FP),J
K$19,J,L;D	L,L;c(G)(L),L;AJ$1,L,a0;K$216,J,L;D	L,L;C(G)(L),L;N	L,a1;a0:K$32,J,L;T	a2;a1:A	·_consts+40(SB),O;C(G)(O),O;K	L,O,O;D	O,O;C(G)(O),L;a2:D	L,L;C(G)(L),L;D	J,J;c(G)(J),J;K$64,I,I;K	H<<4,L,O;P$1,J;k	ab;u$3,H,J;N	J,a9;T	a5;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:C	56a,F
C F,r0+16(FP)
S(R)
a5:W$1,H,H;u$268435455,H,H;P$3,H;w	a7;T	a4;a6:K$64,I,I;A	H,L;a7:K$8,L,H;D	H,H;A(G)(H),H;K$8,I,J;D	J,J;A	H,(G)(J);D	L,H;A(G)(H),H;D	I,J;A	H,(G)(J);K$24,L,H;D	H,H;A(G)(H),H;K$24,I,J;D	J,J;A	H,(G)(J);K$16,L,H;D	H,H;A(G)(H),H;K$16,I,J;D	J,J;A	H,(G)(J);K$40,L,H;D	H,H;A(G)(H),H;K$40,I,J;D	J,J;A	H,(G)(J);K$32,L,H;D	H,H;A(G)(H),H;K$32,I,J;D	J,J;A	H,(G)(J);K$48,L,H;D	H,H;A(G)(H),H;K$48,I,J;D	J,J;A	H,(G)(J);K$56,L,H;D	H,H;A(G)(H),H;K$56,I,J;D	J,J;A	H,(G)(J);K$64,L,H;P	H,O;k	a6;T	a4;a8:W$1,J,J;a9:K$8,L,U;D	U,U;A(G)(U),U;K$8,I,Y;D	Y,Y;A	U,(G)(Y);D	L,U;A(G)(U),U;D	I,Y;A	U,(G)(Y);K$16,I,I;K$16,L,L;P$1,J;k	a8;T	a5;aa:K$16,I,I;A	H,L;ab:K$4,L,H;D	H,H;C(G)(H),H;D	L,J;C(G)(J),J;K$8,L,U;D	U,U;C(G)(U),U;K$8,I,Y;D	Y,Y;C	U,(G)(Y);K$4,I,Y;D	Y,Y;C	H,(G)(Y);D	I,H;C	J,(G)(H);AO$65280,U;t	ac;D	J,H;C(G)(H),J;K$1,J,J;C	J,(G)(H);ac:K$12,L,H;D	H,H;C(G)(H),H;K$12,I,J;D	J,J;C	H,(G)(J);K$16,L,H;P	H,O;k	aa;T	a4

TEXT ·Fn34037(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);D	G,H;A$25890764,L;C	L,(J)(H);W$4,G,H;D	H,L;A$25890712,O;C	O,(J)(L);K$4,G,L;D	L,L;C(J)(L),G;Q	G,a1;D	G,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a5;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a4;C	H,52a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;C	52a,H;a1:A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn33742(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:
S(R)
a3:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a4:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn3406(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a4
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),I;K$8,G,H;D	H,H;A	H,48a;C(I)(H),J;Q	J,a0;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn32794(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I
C	l0+8(FP),G
A	48a,H;a0:K$12,G,J;D	J,J;C(I)(J),L;Q	L,a1;A	J,40a;A	L,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;A	40a,H;C	Z,(I)(H)
C	l0+8(FP),G
A	48a,H;a1:K$24,G,J;D	J,J;C(I)(J),L;Q	L,a2;A	J,40a;A	L,G;A F,8a;C G,16a;M ·gcasmFwdFn13313(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;A	40a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;A	40a,H;C	Z,(I)(H)
C	l0+8(FP),G
A	48a,H;a2:C	Z,(I)(H);A F,8a;C G,16a;M ·gcasmFwdFn3096(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn34097(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;C	80(F),L;C	L,72a;W$80,L,O;C	O,80(F);W$68,L,O;D	O,O;A	O,96a;A$25891660,U;C	U,(J)(O);W$64,L,I;C	I,84a;W$60,L,U;D	U,U;A$8,Y;AI	Y,(J)(U);D	I,Y;A$26254004,g;C	g,(J)(Y);W$68,L,Y;D	Y,Y;C(J)(Y),Y;N	Y,a0;A$2,Y;AI	Y,(J)(U);T	a3;a0:
C	G,l0+8(FP)
A	U,88a;C	Y,80a;A	Y,G;A F,8a;C G,16a;M ·gcasmFwdFn35766(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;A	88a,J;AC(H)(J),L;P$1023,F;AQ	a1;u$31,L,L;z	F<<5,L,L;C	72a,U;T	a2;a1:A	L,O;C	72a,U;W$56,U,Y;D	Y,Y;C	F,(H)(Y);z$-32,O,L;a2:W$48,U,O;D	O,O;C	80a,Y;C	Y,(H)(O);AI	L,(H)(J);W$52,U,J;D	J,J;K$1,F,L;C	L,(H)(J);A	I,F
C	l0+8(FP),G
C	84a,I;a3:A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn34166(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a4;C	F,76a;A	J,F;C	84a,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a5;a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:A	32(I),G;A	96a,H;C(G)(H),H;C	72a,J;W$72,J,L;D	L,L;C	H,(G)(L);C	76a,F;D	F,H;A$25891688,L;C	L,(G)(H);C	J,80(I)
C F,r0+16(FP)
S(R)

TEXT ·Fn34196(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	J,76a;W$16,J,J;C	J,80(F);A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn34194(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a1;Q	F,a0;A	32(H),L
C	l2+16(FP),O
D	O,O;C(L)(O),O;P$0,O;AQ	a0;C	76a,O;W$4,O,U;D	U,U;A	U,80a;C	F,(L)(U);W$4,O,L;A	H,F
C	l1+12(FP),G
A$1,I;A	L,H;A$-1,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn35513(SB)
A	m+0(FP),L
C	40(L),O;N	O,a1;A	32(L),F;A	80a,G;C(F)(G),G;C	76a,I;W$8,I,H;D	H,H;C	G,(F)(H);T	a3;a0:A	H,F
C	l1+12(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn35503(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:
S(R)
a2:A	I,L;C	76a,I;a3:C	I,80(L)
S(R)

TEXT ·Fn3422(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;D	I,L;C(J)(L),L;K$8,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a7;K	J<<4,L,J;n(J),(J,q);A	Ty2(SB),L;l	L,J;k	a6
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A(q),H;A	I,G;M(H)
A	m+0(FP),I
C	40(I),H;N	H,a4;A$28250344,H;P	H,F;k	a0;A$27982396,F;T	a2;a0:A$27982512,H;P	H,F;k	a1;A$27982400,F;T	a2;a1:A$27982392,F;a2:A	32(I),H
C	l2+16(FP),G
Q	G,a3;D	F,J;C(H)(J),H;A	I,F
C	l0+8(FP),G
A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11547(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),H;A	F,I;a3:
C	l0+8(FP),J
D	J,J;C(H)(J),H;C	H,68a;W$40,H,G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn3096(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a5;a4:
S(R)
a5:A	32(I),F;C	68a,G;W$32,G,G;D	G,G
C	l1+12(FP),I
C	I,(F)(G)
S(R)
a6:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);AD$0

TEXT ·Fn3430(SB),$144-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A	Z,G;A F,8a;C G,16a;M ·gcasmFwdFn3096(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I
C	l0+8(FP),H
K$28,H,J;D	J,J;C(I)(J),J;Q	J,a0;A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;N	G,a2
S(R)
a0:K$16,H,H;D	H,H;C(I)(H),I;C	I,132a;W$16,I,G;A F,8a;C G,16a;M ·gcasmFwdFn3096(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),X;C	132a,d;W$8,d,d;D	d,d;C(X)(d),d;N	d,a1;A	Z,G;A$8641336,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2
S(R)
a1:K$48,d,d;D	d,d;C(X)(d),G;K$16,G,d;D	d,d;C(X)(d),I;A	Z,H;A$8529778,J;A$13,L
C	l1+12(FP),O
A	Z,U;A	Z,Y;A	Z,g;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;V(U,Y),40a;C g,48a;M ·gcasmFwdFn13433(SB);C 56a,F
A	m+0(FP),X
C	40(X),X;Q	X,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn34331(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),G;D	J,I;AC(G)(I),I;P$20,I;AW	a0;K$4,J,I;D	I,I;c(G)(I),I;N	I,a0;K$5,J,I;D	I,I;c(G)(I),I;N	I,a0;K$8,J,I;D	I,I;c(G)(I),I;P$78,I;k	a0;K$9,J,I;D	I,I;c(G)(I),I;P$114,I;k	a0;K$10,J,I;D	I,I;c(G)(I),I;P$109,I;k	a0;K$11,J,I;D	I,I;c(G)(I),I;P$50,I;k	a0;K$12,J,I;D	I,I;c(G)(I),G;P$5,G;k	a0;A$1,F;T	a1;a0:A	Z,F;a1:
C F,r0+24(FP)
S(R)

TEXT ·Fn34420(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),O;K$4,G,U;D	U,U;c(O)(U),U;Q	U,a2;P$1,U;t	a1;P$2,U;t	a0;M Hp1(SB);T	a6;a0:K$28,G,U;D	U,U;C(O)(U),U;K$4,U,U;D	U,U;C(O)(U),O;P$0,O;A$9844351,U;v	NE,O,U,G;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn35298(SB);C 40a,F
A	m+0(FP),O
C	40(O),O;N	O,a4
C F,r0+32(FP)
S(R)
a1:K$19,G,O;T	a3;a2:A$9844351,O;a3:A	O,G;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn35298(SB);C 40a,F
A	m+0(FP),O
C	40(O),O;Q	O,a5;a4:A	Z,F
C F,r0+32(FP)
S(R)
a5:
C F,r0+32(FP)
S(R)
a6:T	a6

TEXT ·Fn34427(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$4,G,H;D	H,H;c(I)(H),H;Q	H,a3;P$1,H;t	a2;P$2,H;t	a0;M Hp1(SB);T	a5;a0:K$28,G,G;D	G,G;C(I)(G),G;K$8,G,H;D	H,H;C(I)(H),H;N	H,a4;K$4,G,G;D	G,G;C(I)(G),G;N	G,a1;A$9844351,G;a1:D	G,H;c(I)(H),I;P$64,I;A$9844351,I;v	EQ,I,G,F
C F,r0+16(FP)
S(R)
a2:K$19,G,H;T	a4;a3:A$9844351,H;a4:A	H,F
C F,r0+16(FP)
S(R)
a5:T	a5

TEXT ·Fn34470(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;C(H)(J),G;D	I,J;C(H)(J),I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;Q	F,a0;A	Z,H;T	a4;a0:
A	m+0(FP),F
A	32(F),H
C	l0+8(FP),J
K$4,J,J;D	J,J;C(H)(J),G
C	l1+12(FP),J
K$4,J,J;D	J,J;C(H)(J),I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;Q	F,a1;A	Z,H;T	a4;a1:
A	m+0(FP),F
A	32(F),H
C	l0+8(FP),J
K$16,J,L;D	L,L;C(H)(L),L
C	l1+12(FP),O
K$16,O,U;D	U,U;C(H)(U),U;P	L,U;t	a2;A	Z,H;T	a4;a2:P$0,L;AU	a3;A$1,H;T	a4;a3:K$8,J,J;D	J,J;C(H)(J),G;K$8,O,J;D	J,J;C(H)(J),I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;P$0,F;AH	EQ,H;a4:A	H,F
C F,r0+16(FP)
S(R)

TEXT ·Fn34476(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;A$25898480,J;C	J,(I)(H);K$72,G,H;D	H,H;C(I)(H),H;Q	H,a1;K$8,H,J;D	J,J;c(I)(J),J;Q	J,a0;C	H,68a;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),F
C	40(F),I;N	I,a4;C	68a,H;a0:A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn33742(SB)
A	m+0(FP),F
C	40(F),I;N	I,a4;A	32(F),I
C	l0+8(FP),G
a1:K$84,G,H;D	H,H;C(I)(H),H;Q	H,a3;K$8,H,J;D	J,J;c(I)(J),J;Q	J,a2;C	H,64a;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),F
C	40(F),I;N	I,a4;C	64a,H;a2:A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn33742(SB)
A	m+0(FP),F
C	40(F),I;N	I,a4
C	l0+8(FP),G
a3:K$8,G,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),I
C	40(I),I;Q	I,a5;a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:
C	l0+8(FP),F
C F,r0+16(FP)
S(R)

TEXT ·Fn34534(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,G,J;D	J,J;C(H)(J),J;K$4,J,L;D	L,L;AC(H)(L),L;P	L,I;AG	a0;A$1,G;T	am;a0:A$65535,L;P	L,I;AK	a2;K$40,J,O;D	O,O;C(H)(O),O;D	I,U;K	U>>8,O,O;D	O,O;c(H)(O),O;N	O,a1;A$1,G;T	am;a1:AF$5,I,$3,U;A$1,Y;AP	U,Y,U;AO	O,U;k	a2;A$1,G;T	am;a2:
A	F,m+0(FP)
C	J,60a;u$-1024,I,O;A$55296,U;P	U,O;t	a7;K$32,J,O;D	O,O;C(H)(O),G;K$4,G,O;D	O,O;C(H)(O),O;P	L,I;AK	a3;D	G,U;C(H)(U),U;AF$5,I,$27,Y;u$134217726,Y,Y;K	Y,U,U;D	U,U;AC(H)(U),U;u$63,I,Y;K	U,Y,U;T	a6;a3:A$1114111,U;P	U,I;AK	a5;K$16,G,U;D	U,U;C(H)(U),U;P	U,I;Ah	a4;K$12,G,Y;D	Y,Y;C(H)(Y),Y;W$2,Y,U;T	a6;a4:
C	I,l1+12(FP)
C	O,68a;A F,8a;V(G,I),16a;M ·gcasmFwdFn35190(SB);C 24a,F
A	m+0(FP),H
A	32(H),J
C	l1+12(FP),I
A$65535,L;C	68a,O;A	J,H;A	F,U
A	m+0(FP),F
C	60a,J;T	a6;a5:K$12,G,Y;D	Y,Y;C(H)(Y),Y;W$1,Y,U;a6:K	U<<1,O,O;D	O,O;AC(H)(O),O;K$22,J,U;D	U,U;AC(H)(U),U;P	O,U;AK	af;A$64512,U;P	U,O;AW	a9;AF$1,O,$8,G;K	G<<8,G,G;T	al;a7:K$22,J,O;D	O,O;AC(H)(O),O;P$1,O;Aa	a8;A$1,O;T	af;a8:A$1,O;a9:K$30,J,U;D	U,U;AC(H)(U),U;P	U,O;AW	aa;A	Z,J;T	aj;aa:K$26,J,U;D	U,U;AC(H)(U),U;P	U,O;w	af;u$6,O,U;P$3,U;AW	ak;K$32,J,U;D	U,U;C(H)(U),G;K$4,G,U;D	U,U;K$24,J,Y;D	Y,Y;AC(H)(Y),Y;D	O,O;K	O>>3,I,O;W	Y,O,I;C(H)(U),O;P	L,I;AK	ab;D	G,G;C(H)(G),G;AF$5,I,$27,L;u$134217726,L,L;K	L,G,G;D	G,G;AC(H)(G),G;u$63,I,I;K	G,I,G;T	ae;ab:A$1114111,L;P	L,I;AK	ad;K$16,G,L;D	L,L;C(H)(L),L;P	I,L;AQ	ac;K$12,G,I;D	I,I;C(H)(I),I;W$2,I,G;T	ae;ac:C	O,64a;A F,8a;V(G,I),16a;M ·gcasmFwdFn35190(SB);C 24a,F
A	m+0(FP),H
A	32(H),H;C	60a,J;C	64a,O;A	F,G;T	ae;ad:K$12,G,I;D	I,I;C(H)(I),I;W$1,I,G;ae:K	G<<1,O,G;D	G,G;AC(H)(G),O;af:u$65535,O,G;K$10,J,I;D	I,I;AC(H)(I),I;P	G,I;AW	ag;A	Z,J;T	aj;ag:K$12,J,I;D	I,I;AC(H)(I),I;z$1,I,I;P	G,I;k	ah;A	Z,J;T	aj;ah:K$36,J,I;D	I,I;K$22,J,L;D	L,L;K$26,J,J;D	J,J;AC(H)(J),J;C(H)(I),I;AC(H)(L),L;P	G,J;AK	ai;W	J,O,G;K	L,G,O;ai:u$65534,O,G;K	I,G,G;D	G,I;AC(H)(I),I;AF$8,I,$24,J;AJ$7,I,aj;W$1,G,G;D	G,G;c(H)(G),G;z	G<<8,J,G;A	G,J;aj:A	J,G;T	al;ak:AF$1,U,$31,J;A	J,G;al:P$2,G;AH	LO,G;am:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn34597(SB),$16-24
E
A m+0(FP),F
y l0+8(FP),F0
y	F0,F;u$9223372036854775807,F,G;A$9218868437227405312,I;l	I,G;Aa	a0;A$9221120237041090560,F;y	F,F1;T	a2;a0:u$9223372036854775807,F,G;y	G,F1;y	·gcf64_7ff0000000000000(SB),F2;Aj	F2,F1;k	a1;y	·gcf64_7ff0000000000000(SB),F1;T	a2;a1:AN$63,F,a3;FRINTMD	F0,F1;a2:y	F1,F0
y F0,r0+16(FP)
S(R)
a3:FRINTPD	F0,F0
y F0,r0+16(FP)
S(R)

TEXT ·Fn34643(SB),$80-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
A	32(F),L;D	U,O;C(L)(O),L;P$0,L;AQ	a2
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	J,l3+20(FP)
C	H,H;A	I,G;A	H,I;A F,8a;C G,16a;A I,24a;M ·gcasmFwdFn35793(SB)
A	m+0(FP),F
C	40(F),H;N	H,a3
C	l1+12(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn35795(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,64a;A	I,F
C	l1+12(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn35792(SB);A 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3
C	l3+20(FP),H
P	H,F;AG	a2;A	32(I),J;C	64a,F;T	a1;a0:A	32(I),J;C	68a,F;a1:
C	l0+8(FP),H
K$4,H,H;D	H,H;C(J)(H),G;A	F,H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn35425(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;Q	F,a2;A	H,F
C	l1+12(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn35789(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a3
C	l1+12(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn35795(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,68a;A	I,F
C	l1+12(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn35792(SB);A 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3
C	l3+20(FP),H
P	H,F;Ah	a0;a2:A	Z,F
C F,r0+40(FP)
S(R)
a3:A	Z,F
C F,r0+40(FP)
S(R)

TEXT ·Fn34668(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;D	H,L;C(J)(L),O;P$0,O;AQ	a5;Q	I,a4
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A	L,80a;K$112,G,G;C	G,68a;A F,8a;C G,16a;M ·gcasmFwdFn35792(SB);A 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;A	F,72a;A	I,F;C	68a,G
C	l1+12(FP),I
C	l2+16(FP),H
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn35799(SB);C 32a,F
A	m+0(FP),F
C	40(F),J;N	J,a1;A	32(F),H;A	80a,J;C(H)(J),H;P$0,H;AU	a0
C	l0+8(FP),G
T	a5;a0:C	68a,G;A	72a,I;A F,8a;C G,16a;A I,24a;M ·gcasmFwdFn35793(SB)
A	m+0(FP),F
C	40(F),H;N	H,a1;C	68a,G;A F,8a;C G,16a;M ·gcasmFwdFn35792(SB);A 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:A	72a,G;l	G,F;k	a3
C	l0+8(FP),G
T	a5;a3:A	32(I),J
C	l0+8(FP),G
A	80a,L;a4:A$1,I;C	I,(J)(L);a5:A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn3468(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;C	80(F),H;W$16,H,J;C	J,80(F);K$120,G,J;D	J,J;C(I)(J),I;N	I,a0
A	F,m+0(FP)
C	H,60a;A	J,64a;A$24,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),G;C	60a,H;W$4,H,J;K$16,F,L;D	L,L;K$8,F,O;D	O,O;K$4,F,U;D	U,U;D	F,Y;W$4,H,g;D	g,g;K$20,F,X;D	X,X;D	J,J;A$21352164,d;C	d,(G)(J);C	Z,(G)(L);A	Z,(G)(O);C	Z,(G)(U);A$26224548,L;C	L,(G)(Y);C(G)(g),L;C	L,(G)(X);A	64a,L;C	F,(G)(L);C(G)(J),J;W$8,H,O;D	O,O;C	J,(G)(O);C(G)(L),G;A	I,F;A	G,I;a0:C	H,80(F);A	I,F
C F,r0+16(FP)
S(R)
a1:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn34737(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;W$32,H,H;C	H,80(F);D	G,H;A$25987336,L;C	L,(J)(H);K$4,G,H;D	H,H;C(J)(H),H;Q	H,a1;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn35641(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),J
C	l0+8(FP),G
a1:K$8,G,H;D	H,H;C(J)(H),H;Q	H,a2;D	H,L;C(J)(L),L;K$4,L,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a5;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a4;A(q),I;A	H,G;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	I,F
C	l0+8(FP),G
a2:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn34745(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),J;W$16,H,L;C	L,80(F);D	G,L;C(J)(L),O;K$36,O,O;D	O,O;C(J)(O),J;n	56(F),(O,U);l	U,J;w	a6;K	J<<4,O,J;n(J),(J,q);A	Ty0(SB),O;l	O,J;k	a5
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,76a;A	L,80a;A(q),H;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),L;C	76a,O;W$2,O,U;D	U,U;A$47,Y;AI	Y,(L)(U);W$2,O,I
C	l1+12(FP),G
A	Z,H;A$1,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn35502(SB);C 32a,F
A	m+0(FP),F
C	40(F),L;N	L,a1;A	32(F),H;A	80a,J;C(H)(J),J;K$20,J,J;D	J,J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a4;K	H<<4,J,H;n(H),(H,q);A	Ty0(SB),G;l	G,H;k	a3;A(q),H
C	l0+8(FP),G
C	l1+12(FP),I
M(H)
A	m+0(FP),H
C	40(H),J;Q	J,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:C	76a,G;C	G,80(H)
C F,r0+16(FP)
S(R)
a3:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn34761(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),O;D	L,L;C(O)(L),U;P$0,U;AQ	a2;Q	I,a0;K$4,H,U;D	U,U;c(O)(U),U;AJ$0,U,a1;a0:A$1,G;C	G,(O)(L);T	a2;a1:
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
A$76,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;N	F,a3;a2:A	Z,F
C F,r0+32(FP)
S(R)
a3:C	F,68a;A	32(I),H;K$4,F,J;D	J,J
C	l1+12(FP),L
C	L,(H)(J);D	F,J;A$25987524,L;C	L,(H)(J);K$8,F,G;A	I,F
C	l2+16(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn35514(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a5;a4:A	Z,F
C F,r0+32(FP)
S(R)
a5:A	32(H),G;C	68a,F;K$72,F,I;D	I,I
C	l3+20(FP),H
j	H,(G)(I)
C F,r0+32(FP)
S(R)

TEXT ·Fn34764(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),I;C	96(F),H;W	H,I,H;P$65536,H;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
W$32,I,I;C	I,80(F);A$28250416,G;A F,8a;C G,16a;M ·gcasmFwdFn35368(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H
C	l0+8(FP),G
D	G,J;C(H)(J),L;K$64,L,L;D	L,L;C(H)(L),H;n	56(F),(L,O);l	O,H;w	a8;K	H<<4,L,H;n(H),(H,q);A	Ty3(SB),L;l	L,H;k	a7;A	J,48a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H;A	48a,J;C(H)(J),L;K$72,L,L;D	L,L;C(H)(L),H;n	56(F),(L,O);l	O,H;w	a6;K	H<<4,L,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a5;A(q),I
C	l0+8(FP),G
M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	·_consts+1448(SB),H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn37808(SB)
A	m+0(FP),F
A	32(F),I;A	48a,H;C(I)(H),H;K$16,H,H;D	H,H;C(I)(H),I;n	56(F),(H,J);l	J,I;w	a4;K	I<<4,H,H;n(H),(H,q);A	Ty3(SB),G;l	G,H;k	a3;A(q),I
C	l0+8(FP),G
M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:
S(R)
a2:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a3:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	H,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn34794(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C	80(F),O;C	96(F),U;W	U,O,U;P$65536,U;AG	a0;M Hp1(SB);T	a5;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
C	L,l4+24(FP)
C	O,80a;W$48,O,I;C	I,80(F);W$36,O,G;A F,8a;C G,16a;M ·gcasmFwdFn34399(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;C	F,84a
C	l2+16(FP),G
A	F,H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn34462(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),U
C	l0+8(FP),G
D	G,Y;C(U)(Y),Y;K$84,Y,Y;D	Y,Y;C(U)(Y),U;n	56(F),(Y,g);l	g,U;w	a4;K	U<<4,Y,U;n(U),(U,q);A	Ty15(SB),Y;l	Y,U;k	a3;A(q),U
C	l3+20(FP),Y
P$0,Y;AH	EQ,L
C	l1+12(FP),I
C	84a,H;A$-1,J
C	l4+24(FP),O
M(U)
A	m+0(FP),U
C	40(U),Y;N	Y,a1;C	F,76a;A	U,F;C	84a,G;A F,8a;C G,16a;M ·gcasmFwdFn34397(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+32(FP)
S(R)
a2:C	80a,G;C	G,80(I);C	76a,F
C F,r0+32(FP)
S(R)
a3:A	U,F;A	Y,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:T	a5

TEXT ·Fn34807(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	I,I;C(H)(I),J;P$0,J;AU	a0;A	Z,G;T	a4;a0:K$108,G,J;D	J,J;C(H)(J),J;K$72,J,J;D	J,J;C(H)(J),J;K$112,G,L;D	L,L;C(H)(L),L;P	J,L;k	a5;K$140,G,I;D	I,I;C(H)(I),J;K$120,G,L;D	L,L;C(H)(L),O;P	J,O;AQ	a1;A	Z,G;T	a4;a1:K$1,J,O;C	O,(H)(I);AJ$31,J,a2;A	Z,G;T	a4;a2:C(H)(L),I;P	J,I;AQ	a3;A	Z,G;T	a4;a3:K$128,G,G;D	G,G;C(H)(G),G;K	J<<2,G,G;D	G,G;C(H)(G),G;a4:A	G,F
C F,r0+16(FP)
S(R)
a5:A$25,G;C	G,(H)(I);A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn34817(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),O;C	80(F),U;W$32,U,Y;C	Y,80(F);D	L,g;C(O)(g),g;P$0,g;AU	a0;A	Z,G;T	a8;a0:
A	F,m+0(FP)
C	I,l1+12(FP)
C	L,l4+24(FP)
C	U,76a;C	Y,84a;W$48,U,g;C	g,80(F);P$32,U;k	a1;A	Z,G;T	a3;a1:K$80,G,g;D	g,g;C(O)(g),g;K$76,G,X;D	X,X;AI(O)(X),X;AF$5,X,$27,d;P$0,X;v	LT,g,d,g;P$0,g;v	LE,g,Z,d;W	d,g,H;P$20,H;AQ	a2;C	H,80a;K$88,G,J;D	J,J;C(O)(J),J;u$2,X,L;K$78,G,O;P$0,L;v	NE,O,J,J;K	d<<1,J,G;A	Y,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn35272(SB)
A	m+0(FP),F
A	32(F),O;C	80a,H;C	76a,U;C	84a,Y;a2:W$36,U,L;D	L,L;C	Z,(O)(L);W$36,U,J;A	Y,G;A$20,I;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn35781(SB);C 32a,F
C	l1+12(FP),I
C	l4+24(FP),L
C	76a,U;C	84a,Y;A	F,G
A	m+0(FP),F
a3:C	Y,80(F);P$19,G;AU	a4;A	Z,G;T	a8;a4:A$12,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a6;N	F,a5;A	I,F;C	76a,U;A	Z,G;T	a8;a5:A	F,G
C	l1+12(FP),H
C	l4+24(FP),J
A	I,F;C	84a,I;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn34736(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;Q	O,a7;a6:A	Z,F
C F,r0+32(FP)
S(R)
a7:C	76a,U;A	F,G;A	L,F;a8:C	U,80(F);A	G,F
C F,r0+32(FP)
S(R)

TEXT ·Fn34819(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;W$32,H,H;C	H,80(F);D	G,H;A$25988460,L;C	L,(J)(H);K$72,G,H;D	H,H;C(J)(H),L;Q	L,a1;D	L,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),J;n	56(F),(O,U);l	U,J;w	a5;K	J<<4,O,J;n(J),(J,q);A	Ty3(SB),O;l	O,J;k	a4;A	H,64a;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),J
C	l0+8(FP),G
A	64a,H;a1:C	Z,(J)(H);K$76,G,G;A F,8a;C G,16a;M ·gcasmFwdFn35521(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn34784(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:C	80(I),G;K$32,G,G;C	G,80(I)
C F,r0+16(FP)
S(R)
a4:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn34822(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;D	H,L;C(J)(L),L;P$0,L;AQ	a3
A	F,m+0(FP)
K$68,G,L;D	L,L;c(J)(L),L;AJ$0,L,a0;D	I,H;C(J)(H),H;K$76,G,I;A	H,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn35259(SB)
A	m+0(FP),H
C	40(H),H;N	H,a2
S(R)
a0:
C	G,l0+8(FP)
C	H,l2+16(FP)
D	I,I;C(J)(I),I;C	I,64a;A$64,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;Q	F,a1;C	F,68a
C	l0+8(FP),H
K$76,H,H;A	F,G;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn35514(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a2;C	68a,F
A	m+0(FP),I
a1:C	64a,G
C	l0+8(FP),H
C	l2+16(FP),J
A	F,L;A	I,F;A	L,I;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn35252(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn34825(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$8,G,H;D	H,H;C(J)(H),L;W$1,L,O;C	O,(J)(H);P$1,L;k	a5;K$12,G,H;D	H,H;C(J)(H),H;Q	H,a1;A	H,G;T	a2;a1:A	G,I;A	H,G;A	I,H;a2:D	H,L;C(J)(L),L;Q	G,a3;A$12,G;T	a4;a3:A$4,G;a4:K	L,G,L;D	L,L;C(J)(L),J;n	56(F),(L,O);l	O,J;w	a8;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),G;l	G,J;k	a7
A	F,m+0(FP)
A(q),I;A	H,G;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a6
S(R)
a5:A	F,I;a6:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a7:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:AD$0;T	a9

TEXT ·Fn3483(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;D	H,L;C(J)(L),O;P$0,O;AQ	a5;Q	I,a4
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A	L,80a;K$112,G,I;D	I,I;A	I,72a;C(J)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn35792(SB);A 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;A	F,64a;A	32(I),J;A	72a,L;C(J)(L),G;A	I,F
C	l1+12(FP),I
C	l2+16(FP),H
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn35799(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;A	32(J),H;A	72a,L;C	F,(H)(L);A	80a,O;C(H)(O),H;P$0,H;AU	a0
C	l0+8(FP),G
T	a5;a0:A	F,G;A	64a,I;A	J,F;A F,8a;C G,16a;A I,24a;M ·gcasmFwdFn35793(SB)
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),I;A	72a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn35792(SB);A 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:A	64a,G;l	G,F;k	a3
C	l0+8(FP),G
T	a5;a3:A	32(I),J
C	l0+8(FP),G
A	80a,L;a4:A$1,I;C	I,(J)(L);a5:A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn34837(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A$152,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a0;Q	F,a2;C	F,68a;A	32(I),H;K$24,F,J;D	J,J;A	Z,(H)(J);K$20,F,J;D	J,J;j	Z,(H)(J);K$12,F,J;D	J,J;A$4294967321,L;A	L,(H)(J);K$32,F,J;D	J,J;A	Z,(H)(J);K$40,F,J;D	J,J;A	Z,(H)(J);K$48,F,J;D	J,J;A$4785074604081152,L;A	L,(H)(J);K$8,F,J;D	J,J;K$52,F,L;C	L,(H)(J);K$4,F,J;D	J,J;A$26253776,L;C	L,(H)(J);D	F,J;A$26253720,L;C	L,(H)(J);A	·_consts+1456(SB),J;C(H)(J),H;P$0,H;A$28250520,J;v	NE,H,J,H;A	F,G;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn35434(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A	32(F),H;A	·_consts+1464(SB),J
C	l0+8(FP),L
K	L<<2,J,J;D	J,J;C(H)(J),H;P$0,H;A$28250520,J;v	NE,H,J,I;C	68a,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn35434(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;C	68a,G;A F,8a;C G,16a;M ·gcasmFwdFn35455(SB);C 24a,F
A	m+0(FP),I
C	40(I),I;Q	I,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:C	68a,F;a2:
C F,r0+16(FP)
S(R)

TEXT ·Fn3487(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;A	H,64a;C(I)(H),H;K$16,G,J;D	J,J;C(I)(J),I;Ar	I,I;AF$30,I,$1,I;W	I,H,I;AP$4,I,I;K$64,I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,60a;A	32(I),H;K$8,F,J;D	J,J;A	Z,(H)(J);D	F,J;A	Z,(H)(J);A	F,G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn3096(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;C	60a,H;K$16,H,G;C	G,56a
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),G;C	60a,I;K$40,I,H;D	H,H;C	Z,(G)(H);A	64a,H;C(G)(H),H;Q	H,a4
C	l0+8(FP),J
K$19,J,L;D	L,L;c(G)(L),L;AJ$1,L,a0;K$216,J,L;D	L,L;C(G)(L),L;N	L,a1;a0:K$32,J,L;T	a2;a1:A	·_consts+40(SB),O;C(G)(O),O;K	L,O,O;D	O,O;C(G)(O),L;a2:D	L,L;C(G)(L),L;D	J,J;c(G)(J),J;K$48,I,O;K	H<<4,L,U;P$1,J;k	ab;u$3,H,J;N	J,a9;T	a5;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:K$36,I,I;D	I,I;A$27982516,H;C	H,(G)(I);C	56a,F
C F,r0+16(FP)
S(R)
a5:W$1,H,H;u$268435455,H,H;P$3,H;w	a7;T	a4;a6:K$64,O,O;A	H,L;a7:K$8,L,H;D	H,H;A(G)(H),H;K$8,O,J;D	J,J;A	H,(G)(J);D	L,H;A(G)(H),H;D	O,J;A	H,(G)(J);K$24,L,H;D	H,H;A(G)(H),H;K$24,O,J;D	J,J;A	H,(G)(J);K$16,L,H;D	H,H;A(G)(H),H;K$16,O,J;D	J,J;A	H,(G)(J);K$40,L,H;D	H,H;A(G)(H),H;K$40,O,J;D	J,J;A	H,(G)(J);K$32,L,H;D	H,H;A(G)(H),H;K$32,O,J;D	J,J;A	H,(G)(J);K$48,L,H;D	H,H;A(G)(H),H;K$48,O,J;D	J,J;A	H,(G)(J);K$56,L,H;D	H,H;A(G)(H),H;K$56,O,J;D	J,J;A	H,(G)(J);K$64,L,H;P	H,U;k	a6;T	a4;a8:W$1,J,J;a9:K$8,L,Y;D	Y,Y;A(G)(Y),Y;K$8,O,g;D	g,g;A	Y,(G)(g);D	L,Y;A(G)(Y),Y;D	O,g;A	Y,(G)(g);K$16,O,O;K$16,L,L;P$1,J;k	a8;T	a5;aa:K$16,O,O;A	H,L;ab:K$4,L,H;D	H,H;C(G)(H),H;D	L,J;C(G)(J),J;K$8,L,Y;D	Y,Y;C(G)(Y),Y;K$8,O,g;D	g,g;C	Y,(G)(g);K$4,O,g;D	g,g;C	H,(G)(g);D	O,H;C	J,(G)(H);AO$65280,Y;t	ac;D	J,H;C(G)(H),J;K$1,J,J;C	J,(G)(H);ac:K$12,L,H;D	H,H;C(G)(H),H;K$12,O,J;D	J,J;C	H,(G)(J);K$16,L,H;P	H,U;k	aa;T	a4

TEXT ·Fn3488(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),J;W$32,H,H;C	H,80(F);W$8,G,H;D	H,H;C(J)(H),L;Q	L,a1;D	L,O;C(J)(O),O;K$4,O,O;D	O,O;C(J)(O),J;n	56(F),(O,U);l	U,J;w	a5;K	J<<4,O,J;n(J),(J,q);A	Ty3(SB),O;l	O,J;k	a4;A	H,48a;A(q),I;A	L,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),J
C	l0+8(FP),G
A	48a,H;a1:C	Z,(J)(H);W$16,G,G;A F,8a;C G,16a;M ·gcasmFwdFn3096(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn13600(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a3;a2:
S(R)
a3:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a4:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn34973(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$16,G,J;D	J,J;C	Z,(H)(J);K$8,G,J;D	J,J;A	Z,(H)(J);K$4,G,J;D	J,J;C	Z,(H)(J);D	G,J;A$26224548,L;C	L,(H)(J);D	I,I;C(H)(I),I;K$20,G,J;D	J,J;C	I,(H)(J);A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn34999(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;P$28,G;t	a2;AK	a0
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	Z,G;A F,8a;C G,16a;M ·gcasmFwdFn35368(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	·_consts+1480(SB),H
C	l0+8(FP),J
K	J<<2,H,H;D	H,H
C	l1+12(FP),J
C	J,(I)(H);A	·_consts+1488(SB),H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn37808(SB);a0:
S(R)
a1:
S(R)
a2:A	32(F),F;A	·_consts+1472(SB),G;C	I,(F)(G)
S(R)

TEXT ·Fn35004(SB),$80-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;D	J,J;C(L)(J),O;P$0,O;AQ	a2;K$24,G,O;D	O,O;C(L)(O),O;K$12,O,O;D	O,O;C(L)(O),O;K$71,O,U;D	U,U;j(L)(U),U;P	U,H;AQ	a1;K$70,O,O;D	O,O;j(L)(O),O;P	O,H;Ah	a1;Q	H,a0
C	G,l0+8(FP)
C	H,l2+16(FP)
A	L,64a;K$20,G,J;D	J,J;C(L)(J),G;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
C	l0+8(FP),G
C	l2+16(FP),H
A	64a,L;a0:K$66,G,F;D	F,F;j	Z,(L)(F);K$61,G,F;D	F,F;j	H,(L)(F);T	a2;a1:A$1,F;C	F,(L)(J)
S(R)
a2:
S(R)

TEXT ·Fn35063(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),G;D	J,I;AC(G)(I),I;P$20,I;w	a0;A	Z,G;T	a7;a0:K$4,J,I;D	I,I;c(G)(I),I;Q	I,a1;A	Z,G;T	a7;a1:K$5,J,I;D	I,I;c(G)(I),I;Q	I,a2;A	Z,G;T	a7;a2:K$8,J,I;D	I,I;c(G)(I),I;P$67,I;t	a3;A	Z,G;T	a7;a3:K$9,J,I;D	I,I;c(G)(I),I;P$118,I;t	a4;A	Z,G;T	a7;a4:K$10,J,I;D	I,I;c(G)(I),I;P$65,I;t	a5;A	Z,G;T	a7;a5:K$11,J,I;D	I,I;c(G)(I),I;P$108,I;t	a6;A	Z,G;T	a7;a6:K$12,J,I;D	I,I;c(G)(I),G;P$3,G;AH	EQ,G;a7:A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn35230(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a4
A	F,m+0(FP)
A	32(F),I;K$20,G,H;D	H,H;C(I)(H),H;Q	H,a0
C	G,l0+8(FP)
A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I
C	l0+8(FP),G
K$16,G,H;D	H,H;A	Z,(I)(H);K$4,G,H;D	H,H;C	Z,(I)(H);a0:K$12,G,H;D	H,H;c(I)(H),H;N	H,a1;K$16,G,F;D	F,F;A	Z,(I)(F);K$8,G,F;D	F,F;A	Z,(I)(F);D	G,F;A	Z,(I)(F);K$24,G,F;D	F,F;A$-1,G;C	G,(I)(F);T	a4;a1:A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a3;a2:
S(R)
a3:
S(R)
a4:
S(R)

TEXT ·Fn35233(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a8;a0:W$32,H,H;C	H,80(F);Q	G,a4
A	F,m+0(FP)
K$8,G,H;D	H,H;C(L)(H),J;Q	J,a2;D	G,O;C(L)(O),L;Q	L,a1
C	G,l0+8(FP)
A	H,48a;A	L,G;A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),H;A	48a,L;C(H)(L),J
C	l0+8(FP),G
a1:n	56(F),(H,L);C	J,J;l	L,J;w	a7;K	J<<4,H,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a6;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a3;T	a5;a2:A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a5;a3:
S(R)
a4:A	F,I;a5:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a6:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:T	a8

TEXT ·Fn35237(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;A	32(F),O;P$65536,L;AG	a0;M Hp1(SB);T	a7;a0:W$32,J,J;C	J,80(F);N	G,a1;A	F,J;A	Z,F;T	a4;a1:D	H,J;C(O)(J),L;P$0,L;AQ	a3;K$16,G,L;D	L,L;C(O)(L),L;N	L,a2;A$16,G;C	G,(O)(J);T	a3;a2:n	56(F),(J,O);l	O,L;w	a6;K	L<<4,J,J;n(J),(J,q);A	Ty8(SB),L;l	L,J;k	a5
A	F,m+0(FP)
A(q),J;M(J)
A	m+0(FP),J
C	40(J),L;Q	L,a4;A	Z,F
C F,r0+24(FP)
S(R)
a3:A	F,J;A	Z,F;a4:C	80(J),G;K$32,G,G;C	G,80(J)
C F,r0+24(FP)
S(R)
a5:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn35377(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),G;D	J,I;AC(G)(I),I;P$20,I;w	a0;A	Z,G;T	a7;a0:K$4,J,I;D	I,I;c(G)(I),I;Q	I,a1;A	Z,G;T	a7;a1:K$5,J,I;D	I,I;c(G)(I),I;Q	I,a2;A	Z,G;T	a7;a2:K$8,J,I;D	I,I;c(G)(I),I;P$117,I;t	a3;A	Z,G;T	a7;a3:K$9,J,I;D	I,I;c(G)(I),I;P$110,I;t	a4;A	Z,G;T	a7;a4:K$10,J,I;D	I,I;c(G)(I),I;P$97,I;t	a5;A	Z,G;T	a7;a5:K$11,J,I;D	I,I;c(G)(I),I;P$109,I;t	a6;A	Z,G;T	a7;a6:K$12,J,I;D	I,I;c(G)(I),G;P$1,G;AH	EQ,G;a7:A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn35402(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;A	Z,(I)(H);K$20,G,H;D	H,H;j	Z,(I)(H);K$12,G,H;D	H,H;A$4294967321,J;A	J,(I)(H);K$32,G,H;D	H,H;A	Z,(I)(H);K$40,G,H;D	H,H;A	Z,(I)(H);K$48,G,H;D	H,H;A$4785074604081152,J;A	J,(I)(H);K$8,G,H;D	H,H;K$52,G,J;C	J,(I)(H);K$4,G,H;D	H,H;A$26253776,J;C	J,(I)(H);D	G,H;A$26253720,J;C	J,(I)(H);A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn35412(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;C(I)(H),H;K$48,G,J;D	J,J;C(I)(J),J;z	J,H,H;N	H,a1
A	F,m+0(FP)
C	G,l0+8(FP)
K$8,G,H;D	H,H;C(I)(H),H;D	H,H;A$1114112,J;C	J,(I)(H);K$16,G,H;D	H,H;A$1,J;C	J,(I)(H);K$36,G,H;D	H,H;C(I)(H),J;Q	J,a0;A	H,48a;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I;A	48a,H;A	Z,(I)(H)
C	l0+8(FP),G
a0:K$44,G,H;D	H,H;C(I)(H),H;Q	H,a1;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn35875(SB)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),I
C	l0+8(FP),G
a1:K$20,G,F;D	F,F;A$1,G;j	G,(I)(F)
S(R)
a2:
S(R)

TEXT ·Fn35413(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$36,G,L;D	L,L;A	L,88a;C(J)(L),J;Q	J,a0;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;A	88a,H;A	Z,(I)(H)
C	l2+16(FP),H
a0:K	H,H,I;C	I,76a;K$2,I,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),J;A	88a,L;C	F,(J)(L);Q	F,a2
C	l0+8(FP),O
K$40,O,O;D	O,O
C	l2+16(FP),U
C	U,(J)(O);P$0,U;AU	a1;C	76a,G;Q	G,a1;A	J,96a;A	O,80a;A	G,H;A	F,G;A	I,F
C	l1+12(FP),I
A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);A	96a,J;A	88a,L;A	80a,O;a1:C(J)(L),F;C(J)(O),G;K	G<<1,F,F;D	F,F;AI	Z,(J)(F);a2:
S(R)
a3:
S(R)

TEXT ·Fn35438(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;C(I)(H),H;K$48,G,J;D	J,J;C(I)(J),J;z	J,H,H;N	H,a3
A	F,m+0(FP)
C	G,l0+8(FP)
K$8,G,H;D	H,H;C(I)(H),H;D	H,H;A$1114112,J;C	J,(I)(H);K$16,G,H;D	H,H;A$1,J;C	J,(I)(H);K$36,G,H;D	H,H;C(I)(H),J;Q	J,a0;A	H,48a;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn34280(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I;A	48a,H;A	Z,(I)(H)
C	l0+8(FP),G
a0:K$44,G,H;D	H,H;C(I)(H),H;Q	H,a1;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn35875(SB)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),I
C	l0+8(FP),G
a1:K$20,G,H;D	H,H;j	Z,(I)(H);T	a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn35447(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),L;C	80(F),O;C	O,68a;W$16,O,U;C	U,80(F);W$4,O,U;D	U,U;A$1114112,Y;C	Y,(L)(U);W$12,O,U;D	U,U;W$8,O,Y;D	Y,Y;W$12,O,O;P$0,I;v	GT,I,Z,g;A$1114111,X;P	X,g;A$1114111,X;v	GE,X,g,g;C	g,(L)(U);K$1,g,U;C	U,(L)(Y);A	O,I;A$2,H;A	H,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn35442(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a0
S(R)
a0:C	68a,F;C	F,80(L)
S(R)

TEXT ·Fn35476(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),U;K$24,G,Y;D	Y,Y;A	Z,(U)(Y);K$20,G,Y;D	Y,Y;j	Z,(U)(Y);K$12,G,Y;D	Y,Y;A$4294967321,g;A	g,(U)(Y);K$32,G,Y;D	Y,Y;A	Z,(U)(Y);K$40,G,Y;D	Y,Y;A	Z,(U)(Y);K$48,G,Y;D	Y,Y;C	Z,(U)(Y);K$8,G,Y;D	Y,Y;K$52,G,g;C	g,(U)(Y);K$4,G,Y;D	Y,Y;A$26253776,g;C	g,(U)(Y);D	G,Y;A$26253720,g;C	g,(U)(Y);A	L,O;A	J,L;A$1,J;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn35475(SB);C 40a,F
A	m+0(FP),U
C	40(U),U;Q	U,a0;A	Z,F
C F,r0+32(FP)
S(R)
a0:
C F,r0+32(FP)
S(R)

TEXT ·Fn35520(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),I;C	96(F),H;W	H,I,H;P$65536,H;AG	a0;M Hp1(SB);T	a6;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
W$32,I,I;C	I,80(F);A$64,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;Q	F,a2;C	F,68a;A	F,G;A	I,F
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn35514(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),H;C	68a,G;K$4,G,J;D	J,J;c(H)(J),J;AJ$0,J,a3;D	G,J;C(H)(J),J;K$4,J,J;D	J,J;C(H)(J),H;n	56(F),(J,L);l	L,H;w	a5;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a4;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	I,F;A	Z,G;a3:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a4:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn35590(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),G;D	J,I;AC(G)(I),I;P$20,I;w	a0;A	Z,G;T	a7;a0:K$4,J,I;D	I,I;c(G)(I),I;Q	I,a1;A	Z,G;T	a7;a1:K$5,J,I;D	I,I;c(G)(I),I;Q	I,a2;A	Z,G;T	a7;a2:K$8,J,I;D	I,I;c(G)(I),I;P$76,I;t	a3;A	Z,G;T	a7;a3:K$9,J,I;D	I,I;c(G)(I),I;P$97,I;t	a4;A	Z,G;T	a7;a4:K$10,J,I;D	I,I;c(G)(I),I;P$121,I;t	a5;A	Z,G;T	a7;a5:K$11,J,I;D	I,I;c(G)(I),I;P$111,I;t	a6;A	Z,G;T	a7;a6:K$12,J,I;D	I,I;c(G)(I),G;P$1,G;AH	EQ,G;a7:A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn35600(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;P$65536,L;AG	a0;M Hp1(SB);T	a7;a0:
A	F,m+0(FP)
C	I,l1+12(FP)
C	J,76a;A	32(F),L;W$16,J,O;C	O,80(F);W$4,J,O;D	O,O;A	O,80a;C	Z,(L)(O);W$35,H,G;W$4,J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn34339(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),J;A	80a,L;C(J)(L),L;P$0,L;AQ	a3;D	F,L;C(J)(L),L;K$68,L,L;D	L,L;C(J)(L),J;n	56(H),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty0(SB),G;l	G,J;k	a5;A(q),J;A	F,G
C	l1+12(FP),I
A	H,F;M(J)
A	m+0(FP),H
C	40(H),J;Q	J,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:P$0,F;AH	NE,G;T	a4;a3:A	Z,G;a4:C	76a,I;C	I,80(H);A	G,F
C F,r0+24(FP)
S(R)
a5:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn35647(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;N	I,a0;A$-1,G;T	a2;a0:A	32(F),H;D	I,I;C(H)(I),J;P$0,J;AU	a1;A$-1,G;T	a2;a1:Q	G,a4;K$88,G,G;D	G,G;C(H)(G),G;u$-268435456,G,J;A$1879048192,L;P	L,J;k	a3;Am$0,G,$28,G;a2:A	G,F
C F,r0+16(FP)
S(R)
a3:A$17,G;C	G,(H)(I);A$-1,F
C F,r0+16(FP)
S(R)
a4:A$1,G;C	G,(H)(I);A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn35671(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;C	80(F),H;C	H,68a;W$16,H,J;C	J,80(F);D	G,L;C(I)(L),L;D	L,O;C(I)(O),O;W$4,H,U;D	U,U;C	O,(I)(U);K$4,L,L;D	L,L;W$12,H,U;D	U,U;W$12,H,Y;D	Y,Y;C(I)(L),G;C	G,80a;C	O,(I)(U);C(I)(Y),L;N	L,a0;A	Z,L;T	a1;a0:C	J,84a;C	L,76a;A	L,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	76a,G;A	F,I
A	m+0(FP),F
A F,8a;V(G,I),16a;M ·gcasmFwdFn35783(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;C	80a,G;C	84a,J;A	H,I;A	F,L
A	m+0(FP),F
C	68a,H;a1:D	J,J;C	G,(I)(J);W$8,H,J;D	J,J;C	G,(I)(J);N	G,a2;A	Z,G;T	a3;a2:C	L,72a;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	80a,G;A	F,I
A	m+0(FP),F
A F,8a;V(G,I),16a;M ·gcasmFwdFn35783(SB);C 24a,F;C	68a,H;C	72a,L;A	F,G
A	m+0(FP),F
a3:C	H,80(F);A$37,I;MADDW	G,L,I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn35690(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$4,G,L;D	L,L;C(J)(L),G;Q	G,a1;K$104,G,L;D	L,L;C(J)(L),L;K$108,G,O;D	O,O;C(J)(O),O;W$1,O,O;P	O,L;Ah	a0;A	Z,F;A	Z,G;T	a3;a0:
A	F,m+0(FP)
C	I,l1+12(FP)
K$112,G,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn35654(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;A	32(J),I;N	F,a2;A	I,J
C	l1+12(FP),I
a1:A	Z,F;A	Z,G;T	a3;a2:D	F,H;C(I)(H),G;C	G,68a;A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F
A	m+0(FP),I
A	32(I),J
C	l1+12(FP),I
A	F,G;C	68a,F;a3:Q	I,a4;D	I,I;C	G,(J)(I);a4:
C F,r0+24(FP)
S(R)
a5:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn35780(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
j(F),AB;Q	J,a2;AN$31,H,a2;A	32(F),L;D	J,J;C(L)(J),O;P$0,O;AQ	a2;P	I,H;AG	a0;K	H<<1,G,G;D	G,G;AI	Z,(L)(G);AE$124,O;k	a2;A	Z,G;T	a1;a0:A$-124,G;A$15,I;v	EQ,G,I,G;a1:C	G,(L)(J);a2:A	H,F
C F,r0+24(FP)
S(R)

TEXT ·Fn35873(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;K$20,G,O;D	O,O;C	H,(L)(O);K$16,G,H;D	H,H;C	I,(L)(H);K$12,G,I;D	I,I;C	Z,(L)(I);K$4,G,H;D	H,H;A	Z,(L)(H);D	G,H;A$26276404,O;C	O,(L)(H);D	J,H;C(L)(H),J;P$0,J;AQ	a0
A	F,m+0(FP)
C	G,l0+8(FP)
A	I,64a;A	H,56a;A$32,G;A F,8a;C G,16a;M ·gcasmFwdFn34278(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),G;A	64a,I;C	F,(G)(I);Q	F,a1
C	l0+8(FP),F
K$8,F,I;D	I,I;A$8,H;C	H,(G)(I);A	F,G;a0:A	G,F
C F,r0+24(FP)
S(R)
a1:A	56a,I;A$7,H;C	H,(G)(I)
C	l0+8(FP),F
C F,r0+24(FP)
S(R)
a2:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn35901(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;AN$31,I,a0;A	32(F),F;K$4,G,H;D	H,H;C(F)(H),J;W$1,J,J;P	J,I;AG	a1;K$16,G,G;D	G,G;C(F)(G),G;K	I<<2,G,G;T	a3;a0:
S(R)
a1:C	J,(F)(H);T	a0;a2:A	G,I;A	J,G;a3:K$4,G,J;D	J,L;C(F)(L),L;D	G,G;C	L,(F)(G);K$1,I,G;C(F)(H),I;W$1,I,I;P	G,I;AQ	a2;A	I,J;T	a1

TEXT ·Fn36113(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a2;A	32(F),L;K$4,G,O;D	O,O;C(L)(O),O;D	O,U;AC(L)(U),U;P$3,U;k	a1;K$12,O,I;D	I,I;C(L)(I),G;AE$1,G;t	a0;A F,8a;C G,16a;M ·gcasmFwdFn14042(SB);C 24a,F;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A$9560280,G;A$9130324,I;A$756,H;A$8902922,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37790(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3;M Hp1(SB);T	a5;a2:A$9260818,G;A$9130324,I;A$755,H;A$8902922,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37790(SB)
A	m+0(FP),L
C	40(L),L;N	L,a3;M Hp1(SB);T	a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:T	a4;a5:T	a5

TEXT ·Fn36119(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,G,J;D	J,J;C(H)(J),J;D	G,G;C(H)(G),G;K$4,I,L;D	L,L;C(H)(L),L;D	I,I;C(H)(I),I;W	G,J,O;W	I,L,L;P	O,L;k	a0;P	J,G;AW	a4;T	a2;a0:A$1,F;a1:
C F,r0+16(FP)
S(R)
a2:A	Z,F;T	a1;a3:K$1,I,I;a4:D	G,L;c(H)(L),L;D	I,O;c(H)(O),O;W	O,L,L;N	L,a5;K$1,G,G;P	G,J;k	a3;T	a2;a5:A	L,F;T	a1

TEXT ·Fn36124(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;W$32,L,O;C	O,80(F);W$8,L,O;D	O,O;C	Z,(J)(O);K$84,G,O;D	O,O;C(J)(O),O;Q	O,a0
A	F,m+0(FP)
C	L,68a;W$12,L,U;D	U,U;C	I,(J)(U);W$20,L,U;D	U,U;A$3322,Y;C	Y,(J)(U);W$16,L,U;D	U,U;C	G,(J)(U);K$68,G,U;D	U,U;C(J)(U),U;W$4,L,Y;D	Y,Y;C	U,(J)(Y);W$20,L,H;A	O,G;A$23155,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn36273(SB)
A	m+0(FP),J
C	40(J),L;N	L,a1;A	J,F;C	68a,L;a0:C	L,80(F)
S(R)
a1:
S(R)

TEXT ·Fn36225(SB),$16-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),F;K$12,G,I;D	I,I;C	Z,(F)(I);K$32,G,I;D	I,I;C	Z,(F)(I);K$24,G,I;D	I,I;A	Z,(F)(I);A	·_consts+1496(SB),I;C(F)(I),I;D	G,H;C	I,(F)(H);A	·_consts+1504(SB),I;C(F)(I),I;K$4,G,H;D	H,H;C	I,(F)(H);A	·_consts+1512(SB),I;C(F)(I),I;K$8,G,H;D	H,H;C	I,(F)(H);A	·_consts+1520(SB),I;C(F)(I),I;K$16,G,H;D	H,H;C	I,(F)(H);A	·_consts+1528(SB),I;C(F)(I),I;K$20,G,G;D	G,G;C	I,(F)(G)
S(R)

TEXT ·Fn36233(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),I;K$12,G,H;D	H,H;K$8,G,G;D	G,G;C(I)(G),G;C(I)(H),H;P$0,G;AQ	a0;A	Z,G;T	a3;a0:K$388,H,H;D	H,H;C(I)(H),H;N	H,a1;A	Z,G;T	a3;a1:K$12,H,J;D	J,J;C(I)(J),J;P	G,J;AG	a2;A	Z,G;T	a3;a2:K$20,H,H;D	H,H;C(I)(H),H;A$92,J;MADDW	G,H,J,G;W$92,G,G;a3:N	G,a4;A$-30,G;T	a9;a4:K$4,G,H;D	H,H;C(I)(H),H;P$1,H;t	a5;A$-30,G;T	a9;a5:K$60,G,G;D	G,G;C(I)(G),G;AN$31,G,a6;A$-230,G;T	a9;a6:K$223,G,H;P$8,H;AK	a7;A	·_consts+1536(SB),H;K	G,H,H;D	H,H;c(I)(H),I;T	a8;a7:A	Z,I;a8:P$0,I;A$-230,I;v	NE,I,G,G;a9:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn36268(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;A	·_consts+1544(SB),H;C(I)(H),I;P$0,I;AU	a2
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,72a;A$16,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;Q	F,a2;C	F,76a
A	m+0(FP),I
A	32(I),H;K$8,F,J;D	J,J;C	Z,(H)(J);D	F,J
C	l0+8(FP),L
C	L,(H)(J);K$4,F,J;D	J,J;C	72a,L;C	L,(H)(J);z$4,L,H;Ac$2,L,$32,J;P$65536,H;AW	a0;AF$30,L,$2,H;P$0,H;A$-1,H;v	NE,H,J,J;a0:C	J,68a;A	I,F;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;Q	F,a1;W$4,F,J;D	J,J;c(H)(J),J;AO$3,J;t	a1;C	68a,G;Q	G,a1;C	F,64a;A	H,80a;A	G,H;A	F,G;A	I,F;A	Z,I;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);C	64a,F
A	m+0(FP),I
A	80a,H;a1:C	76a,G;K$12,G,J;D	J,J;C	F,(H)(J);N	F,a3;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB);a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn36310(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),O;D	I,U;C(O)(U),Y;D	Y,g;j(O)(g),g;AN$31,g,a0;K$1,Y,Y;D	Y,Y;c(O)(Y),Y;Q	Y,a2;a0:
A	F,m+0(FP)
A	J,L;A	H,J;A	I,H;A	G,I;A$27952936,G;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn36274(SB);C 40a,F
A	m+0(FP),O
C	40(O),O;N	O,a1
C F,r0+24(FP)
S(R)
a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:K$1,J,G;D	G,G;j	Z,(O)(G);u$255,g,G;A	·_consts+1552(SB),I;K	G,I,G;D	G,G;c(O)(G),G;D	J,I;j	G,(O)(I);C(O)(U),G;K$2,G,G;C	G,(O)(U);A$2,F
C F,r0+24(FP)
S(R)

TEXT ·Fn3637(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;AJ$7,I,a4
C	H,l2+16(FP)
A	32(F),J;D	G,L;A	L,80a;C(J)(L),O;N	O,a0;A$1,U;T	a1;a0:K$16,O,U;D	U,U;C(J)(U),U;K$1,U,U;K$4,G,Y;D	Y,Y;C(J)(Y),Y;P	U,Y;AK	a2;a1:
A	F,m+0(FP)
C	U,76a;A	U,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13743(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),J;A	80a,F;C(J)(F),O
C	l2+16(FP),H
A	F,L;C	76a,U;a2:K	O,U,F;K$19,F,F;D	F,F;j	H,(J)(F);C(J)(L),F;K$16,F,F;D	F,F;C	U,(J)(F);T	a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn36444(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	G,a4
A	F,m+0(FP)
P$6,I;AK	a1;C	I,H;u$31,H,H;A$1,J;AP	H,J,H;A	32(F),J;A$89,L;AO	L,H;k	a0;K$456,G,L;D	L,L;AO$6,H;AH	EQ,H;j	H,(J)(L);a0:K$4,G,H;D	H,H;C	I,(J)(H);A F,8a;C G,16a;M ·gcasmFwdFn36481(SB);C 24a,F
A	m+0(FP),I
C	40(I),I;N	I,a2
C F,r0+16(FP)
S(R)
a1:A$38,I;A$9401321,H;A$8527193,J;A$39,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn36456(SB);C 40a,F
A	m+0(FP),O
C	40(O),O;Q	O,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:
C F,r0+16(FP)
S(R)
a4:A$38,F
C F,r0+16(FP)
S(R)

TEXT ·Fn36459(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),I;C	96(F),H;W	H,I,H;A	32(F),J;P$65536,H;AG	a0;M Hp1(SB);T	a7;a0:W$32,I,I;C	I,80(F);Q	G,a4
A	F,m+0(FP)
C	G,l0+8(FP)
K$16,G,I;D	I,I;C(J)(I),G;A F,8a;C G,16a;M ·Fn36459(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),J
C	l0+8(FP),G
D	G,L;C(J)(L),L;Q	L,a3;K$508,L,O;D	O,O;K$496,L,U;D	U,U;C(J)(U),U;n	56(F),(Y,g);C(J)(O),H;l	g,U;w	a6;K	U<<4,Y,J;n(J),(J,q);A	Ty5(SB),O;l	O,J;k	a5;A(q),J;A	G,I;A	L,G;M(J)
A	m+0(FP),J
C	40(J),L;Q	L,a2;a1:
S(R)
a2:A	J,F;T	a4;a3:A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
a4:C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a5:A	J,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn36460(SB),$96-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;C	80(F),O;C	O,80a;W$1040,O,G;C	G,84a;C	G,80(F);W$16,O,O;D	O,O;C	J,(L)(O);A$1024,I;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37964(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a0;A	32(L),O;C	80a,U;W$8,U,Y;D	Y,Y;C	F,(O)(Y);W$12,U,Y;D	Y,Y;C	84a,g;C	g,(O)(Y);W$4,U,Y;D	Y,Y;A$43,g;C	g,(O)(Y);W$12,U,I;W$4,U,H;A	L,F
C	l0+8(FP),G
C	l1+12(FP),J
A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn36457(SB)
A	m+0(FP),O
C	40(O),U;Q	U,a1;a0:
S(R)
a1:C	80a,F;C	F,80(O)
S(R)

TEXT ·Fn36478(SB),$176-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	J,96a;W$16,J,J;C	J,116a;C	J,80(F);A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn36479(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,ag;C	F,120a;A	32(J),L
C	l0+8(FP),G
K$1,G,O;D	O,O;AC(L)(O),O;AN$0,O,a0;C	96a,Y;T	a3;a0:K$472,G,O;D	O,O;A(L)(O),U;CBNZ	U,a1;C	96a,Y;T	a3;a1:C	80(J),U;W$16,U,Y;C	Y,80(J);C	96a,Y;P$16,Y;t	a2;A	O,152a;C	U,140a;W$8,U,H;W$8,U,O;D	O,O;A	O,144a;A	Z,(L)(O);A	J,F;A	Z,G;A$1000,I;A F,8a;C G,16a;A I,24a;C H,32a;M ·gcasmFwdFn37745(SB);C 40a,F
A	m+0(FP),F
A	32(F),L;A	144a,J;A(L)(J),J;C	116a,O;D	O,U;C	96a,Y;W$8,Y,g;D	g,g;AL$1,J,X;A$-8543223759426509416,d;UMULH	d,X,X;AL$28,X,X;A$1000000000,d;MSUB	X,J,d,J;D	J,J;A$2199023256,d;MUL	d,J,J;AL$41,J,J;A	X,(L)(U);A	J,(L)(g);C	120a,F
C	l0+8(FP),G
A	m+0(FP),J
A	152a,O;C	140a,U;a2:C	U,80(J);C	116a,I;D	I,I;A(L)(I),I;A(L)(O),H;l	I,H;AG	a3;A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn36481(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;N	I,ag;A	32(F),L;C	120a,F
C	l0+8(FP),G
A	m+0(FP),J
C	96a,Y;a3:K$4,G,I;D	I,I;C(L)(I),I;P$2,I;AQ	a6;Q	I,a4;P$0,I;AQ	a7;T	ac;a4:A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn18126(SB);C 24a,F;AD$0;N	F,a5;C	F,136a;M Hp317(SB);C	136a,F;a5:Q	F,aq;C	120a,G;UDIVW	F,G,I;MSUBW	F,G,I,G
A	m+0(FP),J
C	96a,Y;T	ah;a6:P$3,I;t	ae;P$5,I;AQ	a9;a7:K$480,G,I;D	I,I;C(L)(I),I;K$464,G,H;D	H,H;C(L)(H),H;K	H<<3,I,O;Q	H,a8;A	L,160a;C	I,108a;C	O,104a;T	an;a8:A	O,F;T	ak;a9:P$6,I;k	ac;N	G,aa;A	Z,G;T	ah;aa:K$488,G,I;D	I,I;C(L)(I),I;Q	I,ab;K$4,I,G;D	G,G;C(L)(G),G;W$1,G,G;u	F,G,G;K	G<<3,I,G;K$12,G,G;D	G,G;C(L)(G),G;T	ah;ab:K$36,G,G;D	G,G;C(L)(G),G;W$1,G,G;u	F,G,G;T	ah;ac:A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn18126(SB);C 24a,F;AD$0;N	F,ad;C	F,124a;M Hp317(SB);C	124a,F;ad:Q	F,aj;C	120a,I;UDIVW	F,I,H;MSUBW	F,I,H,G
A	m+0(FP),J
C	96a,Y;T	ah;ae:A	J,F;A F,8a;M ·gcasmFwdFn37906(SB);C 16a,F;C	F,132a
A	m+0(FP),F
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn18126(SB);C 24a,F;AD$0;N	F,af;C	F,128a;M Hp317(SB);C	128a,F;af:Q	F,ai;C	132a,I;UDIVW	F,I,H;MSUBW	F,I,H,G
A	m+0(FP),J
C	96a,Y;T	ah;ag:A	Z,F
C F,r0+24(FP)
S(R)
ah:C	Y,80(J);A	G,F
C F,r0+24(FP)
S(R)
ai:M	Tdiv(SB);aj:M	Tdiv(SB);ak:P	F,O;t	al;A	O,I;al:D	I,I;C(L)(I),G;T	ah;am:A	H,O;an:C	O,100a;C	I,112a;W	I,O,I;Am$3,I,$29,F;A$2,G;Q G,gcasmdivs896;AE$1,G;t gcasmdivs896;An G,F,F;B gcasmdivd896;gcasmdivs896:V(F,G),8a;M Hp57(SB);C 16a,F;gcasmdivd896:C	112a,I;K	F<<3,I,H;K$4,H,J;D	J,J;A	160a,L;C(L)(J),J;C	120a,O;P	J,O;Aa	ao;K$8,H,I;ao:Aa	ap;C	100a,H;ap:P	I,H;AK	am;C	104a,F;C	108a,I
A	m+0(FP),J
C	96a,Y;A	H,O;T	ak;aq:M	Tdiv(SB);AD$0

TEXT ·Fn36581(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A$12,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;C	F,68a;N	F,a0
A	m+0(FP),J
T	a1;a0:
A	m+0(FP),J
A	32(J),L;W$4,F,O;D	O,O;c(L)(O),L;AO$3,L;t	a1;A	F,G;A	Z,I;A$12,H;A	J,F;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);C	68a,F
A	m+0(FP),J
a1:Q	F,a5
C	l0+8(FP),G
Q	G,a4;u$-1024,G,I;K$1024,I,I;P	I,G;AK	a2;C	I,64a;A	J,F;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;N	F,a3;C	68a,F
A	m+0(FP),J
a2:A	F,G;A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB);T	a5;a3:
A	m+0(FP),G
A	32(G),G;C	68a,I;K$4,I,H;D	H,H;C	64a,J;C	J,(G)(H);D	I,H;C	F,(G)(H);K$8,I,H;D	H,H;C	F,(G)(H);A	I,F
C F,r0+16(FP)
S(R)
a4:
C F,r0+16(FP)
S(R)
a5:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn36593(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$8,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),H
K$12,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),H
K$56,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),H
K$60,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),H
K$64,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),H
K$68,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),H
K$72,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),H
K$84,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),H
K$88,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
S(R)

TEXT ·Fn36645(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;N	G,a0;A	Z,G;T	a7;a0:P$0,I;AQ	a1;A	Z,G;T	a7;a1:A	32(F),H;K$260,G,J;D	J,J;C(H)(J),J;P$1,J;t	a2;A	Z,G;T	a7;a2:K$320,G,J;D	J,J;C(H)(J),J;N	J,a3;A	Z,G;T	a7;a3:D	J,J;C(H)(J),J;P$1,J;Aa	a4;A	Z,G;T	a7;a4:K$840,G,J;D	J,J;C(H)(J),J;Q	J,a5;A	Z,G;T	a7;a5:K$844,G,J;D	J,J;c(H)(J),J;N	J,a6;K$284,G,L;D	L,L;C	I,(H)(L);K$280,G,G;D	G,G;A$1,I;AI	I,(H)(G);a6:P$0,J;AH	EQ,G;a7:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn36676(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;N	G,a0;A$-1,F;T	aa;a0:A	32(F),H;K$256,G,J;D	J,J;C(H)(J),J;P$1,J;k	a1;A$-1,F;T	aa;a1:K$275,G,J;D	J,J;c(H)(J),L;P$0,I;AH	NE,I;P	I,L;t	a9
A	F,m+0(FP)
j	I,71a;A	J,80a;K$320,G,L;D	L,L;C(H)(L),L;N	L,a6;AE$884,G;t	a5;K$884,G,L;D	L,L;C(H)(L),O;A$26626304,U;P	U,O;t	a2;K$888,G,L;D	L,L;C	Z,(H)(L);D	O,L;j	Z,(H)(L);T	a5;a2:
C	G,l0+8(FP)
A	L,72a;A$256,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;A	72a,J;C	F,(H)(J);N	F,a3;A$26626304,L;C	L,(H)(J);A	Z,F;T	a4;a3:D	F,J;j	Z,(H)(J);A$256,F;a4:
C	l0+8(FP),G
K$888,G,J;D	J,J;C	Z,(H)(J);K$892,G,J;D	J,J;C	F,(H)(J);A	I,F;c	71a,I;A	80a,J;a5:K$896,G,L;D	L,L;C	Z,(H)(L);a6:A F,8a;C G,16a;M ·gcasmFwdFn36714(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a8;Q	F,a7;A$-1,F;T	aa;a7:A	32(I),G;A	80a,I;c	71a,H;j	H,(G)(I);T	a9;a8:A	Z,F
C F,r0+16(FP)
S(R)
a9:A	Z,F;aa:
C F,r0+16(FP)
S(R)

TEXT ·Fn36679(SB),$112-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),Y;N	G,a1;D	I,G;j	Z,(Y)(G);N	L,a0;A	Z,F;T	a7;a0:D	L,G;A$1,I;C	I,(Y)(G);A	Z,F
C F,r0+32(FP)
S(R)
a1:
A	F,m+0(FP)
K$320,G,g;D	g,g;C(Y)(g),g;N	g,a6;AE$884,G;t	a5;K$884,G,g;D	g,g;C(Y)(g),X;A$26626304,d;P	d,X;t	a2;K$888,G,g;D	g,g;C	Z,(Y)(g);D	X,g;j	Z,(Y)(g);T	a5;a2:
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
C	L,l4+24(FP)
A	g,96a;A$256,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;A	96a,J;C	F,(H)(J);N	F,a3;A$26626304,Y;C	Y,(H)(J);A	Z,F;T	a4;a3:D	F,Y;j	Z,(H)(Y);A$256,F;a4:
C	l0+8(FP),G
K$888,G,g;D	g,g;C	Z,(H)(g);K$892,G,g;D	g,g;C	F,(H)(g);A	I,F
C	l1+12(FP),I
C	l3+20(FP),J
C	l4+24(FP),L
A	H,Y
C	l2+16(FP),H
a5:K$896,G,g;D	g,g;C	Z,(Y)(g);a6:K$744,G,g;D	g,g;C(Y)(g),O;K$748,G,g;D	g,g;c(Y)(g),U;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;C U,40a;M ·gcasmFwdFn36680(SB);C 48a,F
A	m+0(FP),Y
C	40(Y),Y;N	Y,a8;a7:
C F,r0+32(FP)
S(R)
a8:A	Z,F
C F,r0+32(FP)
S(R)

TEXT ·Fn36713(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;C	80(F),L;W$16,L,O;C	O,80(F);K$892,G,O;D	O,O;C(J)(O),O;Q	O,a0
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	L,80a;A	·_consts+664(SB),O;K$884,G,U;C	U,84a;C(J)(O),O;C	O,76a;T	a2;a0:C	L,80(F)
S(R)
a1:A	32(J),Y;A	J,F
C	l1+12(FP),I
C	l2+16(FP),H
C	80a,L;C	76a,O;C	84a,U;A	Y,J;a2:A	·_consts+664(SB),Y;C	O,(J)(Y);W$4,L,L;D	L,L;C	H,(J)(L);A	U,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn36744(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;Q	F,a1;A	J,F;C	84a,G;A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn36743(SB);C 24a,F;Q	F,a3
A	m+0(FP),F
A	32(F),G;C	84a,I;D	I,I;C(G)(I),H
C	l0+8(FP),J
K$888,J,J;D	J,J;C(G)(J),L;K	H,L,H;D	H,H;A$10,L;j	L,(G)(H);C(G)(J),H;K$1,H,L;C	L,(G)(J);C(G)(I),I;K	H,I,I;K$1,I,I;D	I,I;j	Z,(G)(I);T	a4;a3:
A	m+0(FP),F
a4:C	80a,L;T	a0;a5:
S(R)

TEXT ·Fn36718(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;W$16,J,L;A	32(F),O;C	L,80(F);Q	G,a3;K$8,G,L;D	L,L;C(O)(L),L;Q	L,a3
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,68a;A	·_consts+664(SB),L;C(O)(L),L;C	L,64a;T	a1;a0:A	32(J),O;A	J,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	68a,J;C	64a,L;a1:A	·_consts+664(SB),U;C	L,(O)(U);W$4,J,J;D	J,J;C	H,(O)(J);A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn36744(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a4;Q	F,a0;A	J,F
C	l0+8(FP),G
A$1,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn36743(SB);C 24a,F;Q	F,a2
A	m+0(FP),F
A	32(F),G
C	l0+8(FP),I
D	I,H;C(G)(H),J;K$4,I,I;D	I,I;C(G)(I),L;K	J,L,J;D	J,J;A$10,L;j	L,(G)(J);C(G)(I),J;K$1,J,L;C	L,(G)(I);C(G)(H),I;K	J,I,I;K$1,I,I;D	I,I;j	Z,(G)(I);C	68a,J;T	a3;a2:
A	m+0(FP),F
C	68a,J;a3:C	J,80(F)
S(R)
a4:
S(R)

TEXT ·Fn36738(SB),$80-12
E
A m+0(FP),F
j(F),AB;A$12,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;Q	F,a2;C	F,60a;D	F,I;A	I,64a
A	m+0(FP),F
A$256,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),I;A	64a,H;C	F,(I)(H);N	F,a0;A$26626304,G;C	G,(I)(H);A	Z,F;T	a1;a0:D	F,G;j	Z,(I)(G);A$256,F;a1:C	60a,G;K$4,G,H;D	H,H;C	Z,(I)(H);K$8,G,H;D	H,H;C	F,(I)(H);A	G,F;a2:
C F,r0+8(FP)
S(R)

TEXT ·Fn36745(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;W$16,J,L;A	32(F),O;C	L,80(F);Q	G,a2;K$8,G,L;D	L,L;C(O)(L),L;Q	L,a2
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,68a;A	·_consts+664(SB),L;C(O)(L),L;C	L,64a;T	a1;a0:A	32(J),O;A	J,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	68a,J;C	64a,L;a1:A	·_consts+664(SB),U;C	L,(O)(U);W$4,J,J;D	J,J;C	H,(O)(J);A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn36744(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;Q	F,a0;A	J,F;C	68a,J;a2:C	J,80(F)
S(R)
a3:
S(R)

TEXT ·Fn36763(SB),$64-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),H;K$16,G,J;D	J,J;C(H)(J),H;P$1,H;k	a3
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	I,G;A$8530283,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a0
A	m+0(FP),G
A	32(G),G;A$8530283,F;A$28,I;T	a2;a0:
A	m+0(FP),F
C	l1+12(FP),G
A$8925368,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a1
A	m+0(FP),I
A	32(I),G;A$8925368,F;A$32,I;T	a2;a1:
A	m+0(FP),F
C	l1+12(FP),G
A$8729665,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a3
A	m+0(FP),I
A	32(I),G;A$8729665,F;A$36,I;a2:
C	l0+8(FP),H
K$20,H,J;D	J,J;C	F,(G)(J);K$24,H,J;D	J,J;K	I,H,I;C	I,(G)(J);a3:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn36769(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a5;a0:
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);K$856,G,H;D	H,H;C(J)(H),H;K$8,H,H;D	H,H;A	H,64a;C(J)(H),I;K$12,I,L;D	L,L;C(J)(L),L;Q	L,a2;n	56(F),(J,O);l	O,L;w	a4;K	L<<4,J,J;n(J),(J,q);A	Ty6(SB),L;l	L,J;k	a3
C	G,l0+8(FP)
C	I,60a;A(q),H;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a1;A	32(F),J
C	l0+8(FP),G
C	60a,I;T	a2;a1:
S(R)
a2:K$672,G,H;D	H,H;A$-1,L;C	L,(J)(H);A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),H;A	64a,J;C	Z,(H)(J);C	80(I),H;K$32,H,H;C	H,80(I)
S(R)
a3:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:T	a5

TEXT ·Fn36790(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),O;C	80(F),U;W$16,U,Y;C	Y,80(F);W$4,U,Y;D	Y,Y;C	G,(O)(Y);A	·_consts+1560(SB),Y;C(O)(Y),Y;P	Y,G;w	a0;A	Z,G;T	a2;a0:A	·_consts+1568(SB),Y;C(O)(Y),O;P	O,G;Aa	a1;A	Z,G;T	a2;a1:
A	F,m+0(FP)
C	U,100a;W$4,U,G;A$26630096,I;A$34,H;A$8,J;A$23388,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn37970(SB);C 40a,F
A	m+0(FP),O
C	40(O),U;N	U,a3;P$0,F;AH	NE,G;A	O,F;C	100a,U;a2:C	U,80(F);A	G,F
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn36826(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,G;c(I)(G),G;A	G,I;K$127,I,H;u$255,H,H;P$13,H;w	a0;A$1,G;T	a3;a0:u$254,G,G;P$154,G;k	a1;A$1,G;T	a3;a1:K$112,I,I;u$255,I,I;P$10,I;w	a2;A$2,G;T	a3;a2:P$156,G;A$2,G;A$1,I;v	EQ,G,I,G;a3:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn36834(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;j(H)(J),J;P$0,J;A$2,L;A$1,O;v	LT,L,O,L;P	L,I;AG	a0;A$-1,G;T	a3;a0:AE$115,J;k	a1;K$1,G,I;D	I,I;c(H)(I),I;P$32,I;k	a2;A$-1,G;T	a3;a1:AN$31,J,a2;A$1,G;T	a3;a2:K$1,G,G;D	G,G;c(H)(G),G;P$0,G;A$-1,G;v	NE,L,G,G;a3:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn36890(SB),$112-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
C l3+24(FP),J
C l4+28(FP),L
C l5+32(FP),O
C	80(F),U;W$32,U,Y;C	Y,80(F);A$4294967280,g;l	g,H;w	a1
C	G,l0+8(FP)
C	I,l1+12(FP)
A	H,l2+16(FP)
C	J,l3+24(FP)
C	U,96a;C	Y,100a;A	Y,G;A	L,I;A	O,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn36889(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;Q	F,a0;A$-1,F;T	a6;a0:
C	l0+8(FP),I
K$16,I,G;A	J,F
C	l1+12(FP),H
A	l2+16(FP),J
C	l3+24(FP),L
C	100a,O;A F,8a;V(G,I),16a;C H,24a;A J,32a;V(L,O),40a;M ·gcasmFwdFn36998(SB);C 48a,F
A	m+0(FP),U
C	40(U),Y;N	Y,a2;A	32(U),G;C	80(U),I;W$4,I,I;D	I,I;C	100a,H;C	H,(G)(I);A	Z,H;T	a5;a1:A F,8a;M ·gcasmFwdFn37036(SB)
A	m+0(FP),G
C	40(G),G;N	G,a2;M Hp1(SB);T	a3;a2:A	Z,F
C F,r0+40(FP)
S(R)
a3:T	a3;a4:K$4,H,H;a5:C(G)(I),J;K	J,H,J;D	J,J;j	Z,(G)(J);C(G)(I),J;K	H,J,J;K$1,J,J;D	J,J;j	Z,(G)(J);C(G)(I),J;K	H,J,J;K$2,J,J;D	J,J;j	Z,(G)(J);C(G)(I),J;K	H,J,J;K$3,J,J;D	J,J;j	Z,(G)(J);P$28,H;k	a4;A	U,J;a6:C	96a,G;C	G,80(J)
C F,r0+40(FP)
S(R)

TEXT ·Fn37027(SB),$64-8
E
A m+0(FP),F
C	80(F),G;C	96(F),I;W	I,G,I;P$65536,I;AG	a0;M Hp1(SB);T	a6;a0:A	32(F),I;W$32,G,G;C	G,80(F);A	·_consts+1576(SB),G;C(I)(G),H;N	H,a3
A	F,m+0(FP)
A$27962444,H;C	H,(I)(G);A F,8a;M ·Fn37027(SB)
A	m+0(FP),F
C	40(F),G;N	G,a1;A	32(F),H;A	·_consts+1576(SB),J;C(H)(J),J;K$8,J,J;D	J,J;C(H)(J),H;Q	H,a3;n	56(F),(J,L);l	L,H;w	a5;K	H<<4,J,H;n(H),(H,q);A	Ty7(SB),G;l	G,H;k	a4;A(q),G;M(G)
A	m+0(FP),G
C	40(G),I;Q	I,a2;a1:
S(R)
a2:A	G,F;a3:C	80(F),G;K$32,G,G;C	G,80(F)
S(R)
a4:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:T	a6

TEXT ·Fn37111(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$4,G,H;D	H,H;C(I)(H),H;P$13,H;Aa	a0;A	Z,G;T	a4;a0:A	H,J;u$31,J,J;A$1,L;AP	J,L,J;A$410,L;AO	J,L;k	a3;A$8704,L;AO	J,L;k	a2;P$2,H;t	a1;A	Z,G;T	a4;a1:K$40,G,G;D	G,G;C(I)(G),G;AF$27,G,$5,F
C F,r0+16(FP)
S(R)
a2:K$92,G,G;D	G,G;C(I)(G),G;Am$27,G,$5,F
C F,r0+16(FP)
S(R)
a3:K$58,G,G;D	G,G;AC(I)(G),G;AF$12,G,$4,G;a4:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn37116(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;Q	G,a1;A	32(F),J;K$208,G,L;D	L,L;C(J)(L),L;K$220,L,L;D	L,L;C(J)(L),L;Q	L,a0;K$196,L,O;D	O,O;C	H,(J)(O);K$184,G,H;D	H,H;C(J)(H),H;K$192,L,O;D	O,O;C	H,(J)(O);A	L,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn16239(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,a3
C F,r0+24(FP)
S(R)
a0:A	Z,F
C F,r0+24(FP)
S(R)
a1:
C	I,l1+12(FP)
C	H,l2+16(FP)
A	Z,G;A F,8a;C G,16a;M ·Fn16179(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;N	F,a2;A	Z,F;T	a5;a2:C	F,68a;A	32(I),H;K$196,F,J;D	J,J
C	l2+16(FP),L
C	L,(H)(J);A	F,G;A	I,F
C	l1+12(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn16239(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;C	F,64a;A	H,F;C	68a,G;A F,8a;C G,16a;M ·gcasmFwdFn16180(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a4;a3:A	Z,F
C F,r0+24(FP)
S(R)
a4:C	64a,F;a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn37117(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	G,a1;A	32(F),H;K$208,G,J;D	J,J;C(H)(J),J;K$220,J,J;D	J,J;C(H)(J),J;Q	J,a0;K$196,J,L;D	L,L;C	Z,(H)(L);K$184,G,L;D	L,L;C(H)(L),L;K$192,J,O;D	O,O;C	L,(H)(O);A	J,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn16239(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,a3
C F,r0+16(FP)
S(R)
a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:
C	I,l1+12(FP)
A	Z,G;A F,8a;C G,16a;M ·Fn16179(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;N	F,a2;A	Z,F;T	a5;a2:C	F,68a;A	32(I),H;K$196,F,J;D	J,J;C	Z,(H)(J);A	F,G;A	I,F
C	l1+12(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn16239(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a3;C	F,64a;A	H,F;C	68a,G;A F,8a;C G,16a;M ·gcasmFwdFn16180(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:C	64a,F;a5:
C F,r0+16(FP)
S(R)

TEXT ·Fn37164(SB),$80-24
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
j(F),AB;Q	G,a2;Q	I,a2;Q	H,a2;Q	J,a2
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
A	32(F),L;K$88,G,O;D	O,O;C(L)(O),O;Q	O,a0
C	G,l0+8(FP)
A	O,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn16167(SB)
A	m+0(FP),F
C	40(F),L;N	L,a3;A	32(F),L
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
a0:K$44,G,O;D	O,O;C(L)(O),L;N	L,a1;A	O,64a;A$10,G;A F,8a;C G,16a;M ·gcasmFwdFn15163(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),L;A	64a,O;C	F,(L)(O);Q	F,a2
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
A	F,L
A	m+0(FP),F
a1:A	L,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn15173(SB);C 32a,F
A	m+0(FP),L
C	40(L),L;N	L,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn37169(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;A	32(F),O;P$65536,L;AG	a0;M Hp1(SB);T	aa;a0:W$32,J,J;C	J,80(F);N	G,a1;A	F,J;T	a6;a1:N	I,a2;A	F,J;T	a6;a2:N	H,a3;A	F,J;T	a6;a3:D	G,J;C(O)(J),J;N	J,a4;A	F,J;T	a6;a4:K$4,J,J;D	J,J;C(O)(J),J;N	J,a5;A	F,J;T	a6;a5:K$4,G,L;D	L,L;n	56(F),(U,Y);C(O)(L),L;l	Y,J;w	a9;K	J<<4,U,J;n(J),(J,q);A	Ty5(SB),G;l	G,J;k	a8
A	F,m+0(FP)
A(q),J;A	I,G;A	H,I;A	L,H;M(J)
A	m+0(FP),J
C	40(J),L;N	L,a7;a6:C	80(J),F;K$32,F,F;C	F,80(J)
S(R)
a7:
S(R)
a8:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a9:M	Tbnd(SB);aa:AD$0;T	aa

TEXT ·Fn37171(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	96(F),L;W	L,J,L;A	32(F),O;P$65536,L;AG	a0;M Hp1(SB);T	aa;a0:W$32,J,J;C	J,80(F);N	G,a1;A	F,J;T	a6;a1:N	I,a2;A	F,J;T	a6;a2:N	H,a3;A	F,J;T	a6;a3:D	G,J;C(O)(J),J;N	J,a4;A	F,J;T	a6;a4:K$12,J,J;D	J,J;C(O)(J),J;N	J,a5;A	F,J;T	a6;a5:K$4,G,L;D	L,L;n	56(F),(U,Y);C(O)(L),L;l	Y,J;w	a9;K	J<<4,U,J;n(J),(J,q);A	Ty5(SB),G;l	G,J;k	a8
A	F,m+0(FP)
A(q),J;A	I,G;A	H,I;A	L,H;M(J)
A	m+0(FP),J
C	40(J),L;N	L,a7;a6:C	80(J),F;K$32,F,F;C	F,80(J)
S(R)
a7:
S(R)
a8:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a9:M	Tbnd(SB);aa:AD$0;T	aa

TEXT ·Fn37175(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;Q	G,a2;Q	I,a2;Q	H,a2
A	F,m+0(FP)
A	32(F),O;A	·_consts+1584(SB),U;C(O)(U),U;N	U,a0
C	G,l0+8(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A$10,G;A F,8a;C G,16a;M ·gcasmFwdFn15163(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),O;A	·_consts+1584(SB),U;C	F,(O)(U);Q	F,a2;A	I,F
C	l0+8(FP),G
C	l1+12(FP),I
C	l2+16(FP),H
a0:A	·_consts+1584(SB),U;C(O)(U),O;A	H,J;A	Z,L;A	I,H;A	G,I;A	O,G;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn15176(SB);C 40a,F
A	m+0(FP),O
C	40(O),O;Q	O,a2;a1:
S(R)
a2:
S(R)

TEXT ·Fn37187(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a1;A	32(F),I;D	G,G;C(I)(G),G;Q	G,a0;K$20,G,H;D	H,H;C(I)(H),H;Q	H,a5;T	a3;a0:A	Z,F;T	a2;a1:A	Z,F;a2:
C F,r0+16(FP)
S(R)
a3:A$1,F;T	a2;a4:A	H,G;a5:K$8,G,H;D	H,H;C(I)(H),H;N	H,a7;a6:K$4,G,H;D	H,H;C(I)(H),H;N	H,a7;D	G,G;C(I)(G),G;N	G,a6;T	a8;a7:K$20,H,G;D	G,G;C(I)(G),G;Q	G,a4;T	a3;a8:A	Z,F;T	a2

TEXT ·Fn37194(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
j(F),AB;A F,8a;M ·gcasmFwdFn15305(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a6;Q	F,a8;C	F,76a;A	32(G),L
C	l1+12(FP),I
Q	I,a1;K$296,F,O;D	O,O;C(L)(O),U;Q	U,a0;A	O,80a;A	G,F;A	U,G;A F,8a;C G,16a;M ·gcasmFwdFn15097(SB)
A	m+0(FP),F
C	40(F),I;N	I,a6;A	32(F),L;C	76a,F
A	m+0(FP),G
C	l1+12(FP),I
A	80a,O;a0:C	I,(L)(O);D	I,O;C(L)(O),U;K$1,U,U;C	U,(L)(O);a1:K$32,F,O;D	O,O;C(L)(O),O;N	O,a2;K$288,F,O;D	O,O
C	l2+16(FP),U
u$1,U,Y;C	Y,(L)(O);AF$1,U,$31,O;K$16,F,Y;D	Y,Y;AF$1,U,$1,g;C	g,(L)(Y);K$268,F,Y;D	Y,Y;AF$7,U,$1,g;C	g,(L)(Y);K$104,F,Y;D	Y,Y;AF$4,U,$1,g;C	g,(L)(Y);K$360,F,Y;D	Y,Y;C(L)(Y),g;A$8087648,X;u	g,X,g;A$133921791,X;u	U,X,X;z	g,X,g;C	g,(L)(Y);K$276,F,Y;D	Y,Y;u$6,O,O;AF$24,U,$8,g;u$8,g,g;z	O,g,O;C	O,(L)(Y);Ar	U,O;K$364,F,U;D	U,U;AF$12,O,$1,Y;C	Y,(L)(U);K$208,F,U;D	U,U;AF$8,O,$1,O;C	O,(L)(U);T	a3;a2:
C	l2+16(FP),I
A	F,H;A	G,F;A	H,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn15649(SB);C	76a,F
A	m+0(FP),G
a3:
C	l0+8(FP),I
A	Z,H;A	Z,J;A	F,L;A	G,F;A	L,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn15294(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a6;N	F,a4;A	Z,F;T	a5;a4:C	76a,G;A	F,I;A	L,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn15264(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a6;A	H,L;a5:C	F,72a;A	L,F;C	76a,G;A F,8a;C G,16a;M ·gcasmFwdFn15304(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a7;a6:A	Z,F
C F,r0+32(FP)
S(R)
a7:C	72a,F
C F,r0+32(FP)
S(R)
a8:A	Z,F
C F,r0+32(FP)
S(R)

TEXT ·Fn37218(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),O;N	G,a0;A	Z,U;T	a2;a0:K$12,G,U;D	U,U;C(O)(U),U;N	U,a1;A	Z,U;T	a2;a1:K$100,U,U;D	U,U;C(O)(U),U;a2:
A	F,m+0(FP)
C	G,l0+8(FP)
N	I,a7;N	U,a6;N	G,a3;A	Z,O;T	a5;a3:K$12,G,U;D	U,U;C(O)(U),U;N	U,a4;A	Z,O;T	a5;a4:K$100,U,U;D	U,U;C(O)(U),O;a5:A	O,G;A	Z,I;A	Z,H;A$9775766,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn37099(SB)
A	m+0(FP),F
C	40(F),O;N	O,a8;A	Z,G;A F,8a;C G,16a;M ·gcasmFwdFn16163(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a8
C	l0+8(FP),G
A	F,H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn16145(SB)
A	m+0(FP),H
C	40(H),H;N	H,a8
S(R)
a6:K$72,U,I;D	I,I;C(O)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn16163(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a8
C	l0+8(FP),G
A	F,H;A	I,F;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn16145(SB)
A	m+0(FP),H
C	40(H),H;N	H,a8
S(R)
a7:A	U,G;A	Z,I;A	Z,H;A$9726256,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn37099(SB)
A	m+0(FP),O
C	40(O),U;Q	U,a9;a8:
S(R)
a9:A	32(O),F
C	l0+8(FP),G
K$8,G,G;D	G,G;A$12,I;C	I,(F)(G)
S(R)

TEXT ·Fn37292(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	aa;a0:W$32,H,H;C	H,80(F);Q	G,a4
A	F,m+0(FP)
C	G,l0+8(FP)
K$20,G,H;D	H,H;C(L)(H),H;Q	H,a1;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn16141(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),L
C	l0+8(FP),G
a1:K$24,G,H;D	H,H;C(L)(H),H;Q	H,a2;A	·_consts+960(SB),J;C(L)(J),J;n	56(F),(L,O);l	O,J;w	a9;K	J<<4,L,J;n(J),(J,q);A	Ty3(SB),L;l	L,J;k	a8;A(q),I;A	H,G;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),L
C	l0+8(FP),G
a2:A	·_consts+960(SB),H;C(L)(H),H;n	56(F),(J,L);l	L,H;w	a7;K	H<<4,J,H;n(H),(H,q);A	Ty3(SB),J;l	J,H;k	a6;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a5;a3:
S(R)
a4:A	F,I;a5:C	80(I),F;K$32,F,F;C	F,80(I)
S(R)
a6:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a7:M	Tbnd(SB);a8:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a9:M	Tbnd(SB);aa:T	aa

TEXT ·Fn37355(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
A	32(F),H;D	G,J;c(H)(J),L;P$1,L;k	a1;K$16,G,L;D	L,L;A(H)(L),O;K	I,O,I;l	I,O;AK	a1;K$8,G,U;D	U,U;A(H)(U),U;l	I,U;AW	a1;K$4,G,G;D	G,G;C(H)(G),G;Q	G,a0;A	I,(H)(L);K	O,G,F
C F,r0+24(FP)
S(R)
a0:A	Z,F
C F,r0+24(FP)
S(R)
a1:j	Z,(H)(J);A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn37357(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;c(I)(H),J;P$1,J;k	a1;K$16,G,J;D	J,J;A(I)(J),L;Aq$5,L;AK	a1;K$4,L,O;K$8,G,U;D	U,U;A(I)(U),U;l	O,U;AW	a1;K$4,G,G;D	G,G;C(I)(G),G;Q	G,a0;A	O,(I)(J);K	L,G,G;D	G,G;C(I)(G),F
C F,r0+16(FP)
S(R)
a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:j	Z,(I)(H);A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn37358(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;c(I)(H),J;P$1,J;k	a1;K$16,G,J;D	J,J;A(I)(J),L;Aq$9,L;AK	a1;K$8,L,O;K$8,G,U;D	U,U;A(I)(U),U;l	O,U;AW	a1;K$4,G,G;D	G,G;C(I)(G),G;Q	G,a0;A	O,(I)(J);K	L,G,G;D	G,G;A(I)(G),F
A F,r0+16(FP)
S(R)
a0:A	Z,F
A F,r0+16(FP)
S(R)
a1:j	Z,(I)(H);A	Z,F
A F,r0+16(FP)
S(R)

TEXT ·Fn37367(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;D	G,H;c(F)(H),J;P$1,J;k	a1;K$16,G,J;D	J,J;A(F)(J),L;Aq$5,L;AK	a1;K$4,L,O;K$8,G,U;D	U,U;A(F)(U),U;l	O,U;AW	a1;K$4,G,G;D	G,G;C(F)(G),G;Q	G,a0;A	O,(F)(J);K	L,G,G;D	G,G;C	I,(F)(G)
S(R)
a0:
S(R)
a1:j	Z,(F)(H)
S(R)

TEXT ·Fn37368(SB),$16-24
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
A	32(F),F;D	G,H;c(F)(H),J;P$1,J;k	a1;K$16,G,J;D	J,J;A(F)(J),L;Aq$9,L;AK	a1;K$8,L,O;K$8,G,U;D	U,U;A(F)(U),U;l	O,U;AW	a1;K$4,G,G;D	G,G;C(F)(G),G;Q	G,a0;A	O,(F)(J);K	L,G,G;D	G,G;A	I,(F)(G)
S(R)
a0:
S(R)
a1:j	Z,(F)(H)
S(R)

TEXT ·Fn37369(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;D	G,H;c(F)(H),J;P$1,J;k	a1;K$16,G,J;D	J,J;A(F)(J),L;Aq$1,L;t	a1;K$1,L,O;K$8,G,U;D	U,U;A(F)(U),U;l	O,U;AW	a1;K$4,G,G;D	G,G;C(F)(G),G;Q	G,a0;A	O,(F)(J);K	L,G,G;D	G,G;j	I,(F)(G)
S(R)
a0:
S(R)
a1:j	Z,(F)(H)
S(R)

TEXT ·Fn37403(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;A$16,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;Q	F,a5
A	m+0(FP),I
A	32(I),H;K$10,F,J;D	J,J
C	l1+12(FP),G
AI	G,(H)(J);K$8,F,J;D	J,J
C	l0+8(FP),L
AI	L,(H)(J);K$4,F,J;D	J,J;A$768,L;C	L,(H)(J);D	F,J;C	Z,(H)(J);N	G,a0;K$12,F,G;D	G,G;C	Z,(H)(G);T	a3;a0:C	F,76a;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;N	F,a1
A	m+0(FP),F
A	Z,G;A$14,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37398(SB)
A	m+0(FP),F
A	32(F),J;A	Z,G;T	a2;a1:C	F,72a
A	m+0(FP),J
A	32(J),L;A	L,80a;A	F,G
C	l2+16(FP),I
C	l1+12(FP),H
A	J,F;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB)
A	m+0(FP),F
C	72a,G;A	80a,J;a2:C	76a,I;K$12,I,H;D	H,H;C	G,(J)(H);Q	G,a4;A	I,F;a3:
C F,r0+24(FP)
S(R)
a4:A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB);A	Z,F
C F,r0+24(FP)
S(R)
a5:A	Z,F
C F,r0+24(FP)
S(R)

TEXT ·Fn37414(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
A l1+16(FP),I
C l2+24(FP),H
C l3+28(FP),J
A	32(F),L;C	80(F),O;C	O,68a;W$16,O,U;C	U,80(F);K$48,G,U;D	U,U;A(L)(U),U;l	U,I;AW	a0;A$18,I;T	a3;a0:K$64,G,U;D	U,U;C(L)(U),U;AN$3,J,a1;K	I<<4,U,Y;K$4,Y,Y;D	Y,Y;C(L)(Y),Y;N	Y,a4;a1:K	I<<4,U,U;D	U,Y;C(L)(Y),Y;N	Y,a2;A$18,I;T	a3;a2:AN$3,J,a4;K$12,U,U;D	U,U;c(L)(U),U;AJ$0,U,a4;A$23,I;a3:
C	G,l0+8(FP)
K$8,G,G;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37398(SB)
A	m+0(FP),F
A	32(F),L
C	l0+8(FP),G
C	l2+24(FP),H
C	l3+28(FP),J
C	68a,O;A	Z,Y;a4:N	Y,a5;A	Z,G;T	a9;a5:K$56,Y,U;D	U,U;C(L)(U),L;W$4,O,I;K$8,G,O;A	L,G;A	J,H;A	O,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37517(SB);C 32a,F;N	F,a6
A	m+0(FP),F
C	68a,O;A	Z,G;T	a9;a6:
C	l2+24(FP),G
Q	G,a7
A	m+0(FP),I
A	32(I),H;C	68a,J;W$4,J,L;D	L,L;C(H)(L),L;D	G,G;C	L,(H)(G);T	a8;a7:
A	m+0(FP),I
C	68a,J;a8:A	J,O;A	F,G;A	I,F;a9:C	O,80(F);A	G,F
C F,r0+32(FP)
S(R)

TEXT ·Fn37425(SB),$96-32
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
j(F),AB;N	G,a0;A$-1,F;T	a4;a0:A	32(F),J;D	G,L;C(J)(L),O;Q	O,a1;A$-1,F;T	a4;a1:AN$63,H,a7;CBZ	H,a6
A	F,m+0(FP)
C	G,l0+8(FP)
A	L,80a;K$12,G,L;D	L,L;A	L,72a;C(J)(L),G;A F,8a;V(G,I),16a;A H,24a;M ·gcasmFwdFn37497(SB);A 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a5;AJ$63,F,a4;A	32(J),I;A	72a,H;C(I)(H),G;N	G,a2;A	80a,G;A$18,H;C	H,(I)(G);A	Z,H;T	a3;a2:A	J,F;A F,8a;C G,16a;M ·gcasmFwdFn37471(SB);C 24a,F
A	m+0(FP),I
A	32(I),I;D	F,H;C(I)(H),H;A	80a,J;C	H,(I)(J);K$4,F,H;D	H,H;C(I)(H),H;a3:
C	l0+8(FP),G
K$4,G,G;D	G,G;C	H,(I)(G);A$-1,F;a4:
A F,r0+24(FP)
S(R)
a5:A	Z,F
A F,r0+24(FP)
S(R)
a6:A	Z,F
A F,r0+24(FP)
S(R)
a7:K$4,G,G;D	G,G;C	Z,(J)(G);A$18,G;C	G,(J)(L);A$-1,F
A F,r0+24(FP)
S(R)

TEXT ·Fn37460(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),U;K$20,G,Y;D	Y,Y;A	Z,(U)(Y);K$32,G,Y;D	Y,Y;A	Z,(U)(Y);K$4,G,Y;D	Y,Y;c(U)(Y),Y;K$20,G,g;P$1,Y;k	a0;K$8,G,Y;D	Y,Y;C(U)(Y),I;K$12,G,Y;D	Y,Y;C(U)(Y),L;A	g,G;A$8,H;A$-15,J;A	Z,O;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn14994(SB);C 40a,F
A	m+0(FP),U
C	40(U),Y;N	Y,a1;A	32(U),G;T	a3;a0:A	g,G;A$-15,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn15006(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:A	32(H),G;a3:Q	F,a4
C	l0+8(FP),I
D	I,I;C(G)(I),I;Q	I,a4;K$4,I,H;D	H,H;C	F,(G)(H);D	I,I;A$13,H;C	H,(G)(I);a4:P$0,F;AH	EQ,F
C F,r0+24(FP)
S(R)

TEXT ·Fn37481(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A$64,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),I;N	F,a1
C	l0+8(FP),F
Q	F,a0;K$4,F,G;D	G,G;C	Z,(I)(G);D	F,G;A$14,H;C	H,(I)(G);a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:K$8,F,G;D	G,G;C	Z,(I)(G);D	F,G;A	Z,(I)(G);K$32,F,G;D	G,G;A	Z,(I)(G);K$40,F,G;D	G,G;j	Z,(I)(G);K$44,F,G;D	G,G;A$4294967296,H;A	H,(I)(G);K$12,F,G;K$20,F,H;D	H,H;C	Z,(I)(H);D	G,G;A	Z,(I)(G);K$56,F,G;D	G,G;A	Z,(I)(G);K$52,F,G;D	G,G;AI	Z,(I)(G)
C F,r0+16(FP)
S(R)

TEXT ·Fn375(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,60a
A	m+0(FP),I
A	32(I),H
C	l0+8(FP),J
K$60,J,J;D	J,J;A	J,64a;C(H)(J),G;Q	G,a0;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;A	64a,H;C	Z,(I)(H);A	F,I;a0:A	I,F
C	l1+12(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn11471(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),G;A	64a,I;C	F,(G)(I);C	60a,F;Q	F,a2
C	l1+12(FP),H
A	Z,J;T	a3;a1:
S(R)
a2:
S(R)
a3:C(G)(I),L;K	H,J,O;D	O,O;c(G)(O),O;A	O,U;W$97,U,Y;K	L,J,L;D	L,L;K$1,J,J;A$95,g;u	g,O,O;P$26,Y;v	LO,O,U,O;j	O,(G)(L);P	J,F;k	a3;T	a2

TEXT ·Fn3752(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$8,G,L;D	L,L;C(J)(L),O;P	O,I;w	a2;K$1,I,U;P	U,O;Aa	a1;W	I,O,O;W$1,O,O;AP$2,O,H;Q	H,a0;A	J,80a;A	L,72a;D	G,L;C(J)(L),J;K	I<<2,J,G;K	U<<2,J,I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);A	80a,J;A	72a,L;a0:C(J)(L),F;W$1,F,I;a1:C	I,(J)(L);a2:
S(R)

TEXT ·Fn37536(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$4,G,H;D	H,H;c(I)(H),I;K$16,G,H;P$1,I;k	a0;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn15061(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),G;T	a3;a0:A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn15065(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	32(I),G;a3:Q	F,a6
C	l0+8(FP),I
D	I,I;K$7,F,H;C(G)(I),I;P$11,H;AK	a4;A	·_consts+1592(SB),H;K	F,H,H;D	H,H;c(G)(H),H;T	a5;a4:A$20,H;a5:Q	I,a6;K$4,I,J;D	J,J;C	Z,(G)(J);D	I,I;C	H,(G)(I);a6:P$0,F;AH	EQ,F
C F,r0+16(FP)
S(R)

TEXT ·Fn37541(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),J;C	96(F),L;W	L,J,L;A	32(F),O;P$65536,L;AG	a0;M Hp1(SB);T	a7;a0:
A	F,m+0(FP)
W$32,J,J;C	J,80(F);P$1,G;A$1,J;v	LS,J,G,H;Q	I,a1;D	I,L;C(O)(L),L;N	L,a2;a1:A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),J
T	a3;a2:K$8,I,U;D	U,U;n	56(F),(Y,g);C(O)(U),G;l	g,L;w	a6;K	L<<4,Y,L;n(L),(L,q);A	Ty8(SB),O;l	O,L;k	a5;A(q),L;A	J,I;M(L)
A	m+0(FP),J
C	40(J),L;N	L,a4;a3:C	80(J),G;K$32,G,G;C	G,80(J)
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn37543(SB),$112-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
A	32(F),U;D	I,Y;C(U)(Y),g;W	g,H,X;D	L,L;C(U)(L),d;W	d,O,O;P	X,O;v	HI,X,O,H;Q	H,a0;A	U,96a;A	Y,88a;C	g,72a;A	L,80a;C	d,68a;C	H,76a;K	d,J,J;K	g,G,I;A	J,G;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	76a,H;A	80a,L;A	96a,U;A	88a,Y;C	72a,g;C	68a,d;a0:K	d,H,G;C	G,(U)(L);K	g,H,G;C	G,(U)(Y);A	H,F
C F,r0+32(FP)
S(R)

TEXT ·Fn37546(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),O;W$32,L,L;C	L,80(F);D	H,L;A(O)(L),L;K$8,G,U;D	U,U;A(O)(U),U;l	L,U;t	a1;A$11,G;T	a3;a1:Aq$1,L;k	a2;A	Z,G;T	a3;a2:D	G,L;K$40,G,U;D	U,U;C(O)(U),U;n	56(F),(Y,g);C(O)(L),G;l	g,U;w	a6;K	U<<4,Y,L;n(L),(L,q);A	Ty4(SB),O;l	O,L;k	a5
A	F,m+0(FP)
A(q),L;A	H,J;A	Z,H;M(L)
A	m+0(FP),L
C	40(L),O;N	O,a4;A	F,G;A	L,F;a3:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+24(FP)
S(R)
a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn37582(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$12,G,J;D	J,J;C(H)(J),J;P$4,J;Aa	a0;A$1,G;T	a4;a0:K$16,G,L;D	L,L;C(H)(L),L;P$4,L;Aa	a1;A$1,G;T	a4;a1:K	L,J,O;P$4,O;Aa	a2;A$1,G;T	a4;a2:K$20,G,G;D	G,G;C(H)(G),G;P$4,G;AK	a3;K	G<<2,G,G;K	L,G,G;K	G<<3,G,G;K	J,G,G;D	I,I;j	G,(H)(I);a3:AH	HI,G;a4:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn37595(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;Q	G,a2;A	32(F),H;D	G,J;A(H)(J),J;Aq$1,J;t	a2
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A	Z,J;T	a1;a0:K$16,L,J
C	l0+8(FP),G
C	l1+12(FP),I
a1:C	J,44a;K	G,J,J;C	J,40a;K$8,J,J;D	J,J;A	J,48a;C(H)(J),G;A F,8a;V(G,I),16a;M ·gcasmFwdFn37542(SB)
A	m+0(FP),F
C	40(F),H;N	H,a3;A	32(F),H;C	40a,J;D	J,L;A$-1,O;A	O,(H)(L);A	48a,L;C	Z,(H)(L);C	44a,L;P$48,L;t	a2;K$16,J,J;D	J,J;A(H)(J),J;Aq$1,J;k	a0;a2:
S(R)
a3:
S(R)

TEXT ·Fn37707(SB),$64-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;A$48,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;Q	F,a1
A	m+0(FP),G
A	32(G),G;K$8,F,I;D	I,I
C	l1+12(FP),H
C	H,(G)(I);P$22,H;AH	LE,J;AE$131072,H;AH	GE,H;AO	H,J;k	a0;C	Z,(G)(I);a0:K$16,F,I;D	I,I;A	Z,(G)(I);K$12,F,I;D	I,I;j	Z,(G)(I);K$4,F,I;D	I,I;A$1,H;j	H,(G)(I);D	F,I
C	l2+16(FP),H
C	H,(G)(I);K$24,F,I;D	I,I;A	Z,(G)(I);K$32,F,I;D	I,I;A	Z,(G)(I);K$40,F,I;D	I,I;A	Z,(G)(I);a1:
C F,r0+24(FP)
S(R)

TEXT ·Fn37714(SB),$64-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;A$48,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;Q	F,a1
A	m+0(FP),G
A	32(G),G;K$8,F,I;D	I,I
C	l1+12(FP),H
C	H,(G)(I);P$22,H;AH	LE,J;AE$131072,H;AH	GE,H;AO	H,J;k	a0;C	Z,(G)(I);a0:K$16,F,I;D	I,I;A	Z,(G)(I);K$12,F,I;D	I,I;j	Z,(G)(I);K$4,F,I;D	I,I;j	Z,(G)(I);D	F,I
C	l2+16(FP),H
C	H,(G)(I);K$24,F,I;D	I,I;A	Z,(G)(I);K$32,F,I;D	I,I;A	Z,(G)(I);K$40,F,I;D	I,I;A	Z,(G)(I);a1:
C F,r0+24(FP)
S(R)

TEXT ·Fn37728(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	J,68a;W$16,J,L;A	32(F),O;C	L,80(F);AJ$31,H,a0;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37779(SB);C 32a,F;T	a1;a0:D	L,U;W$8,J,J;D	J,J;D	H,Y;A$2199023256,g;MUL	g,Y,Y;AL$41,Y,Y;A$1000,g;MSUBW	Y,H,g,g;A$1000000,X;Al	g,X,g;A	Y,(O)(U);C	g,(O)(J);A	L,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37779(SB);C 32a,F;a1:C	68a,G
A	m+0(FP),I
C	G,80(I)
C F,r0+24(FP)
S(R)

TEXT ·Fn3774(SB),$96-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;Q	G,a0
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),I;D	G,H;A	H,80a;C(I)(H),J;T	a2;a0:
S(R)
a1:A	32(F),I
C	l0+8(FP),G
A	80a,H;C	68a,J;a2:K$16,J,L;D	L,L;C(I)(L),L;Q	L,a4;C	J,64a;C	L,68a;D	J,H;A	H,72a;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn4330(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),H;A	72a,J;C	F,(H)(J);A	I,F;C	64a,G;A F,8a;C G,16a;M ·gcasmFwdFn4330(SB);C 24a,F
A	m+0(FP),F
C	40(F),I;Q	I,a1;a3:
S(R)
a4:K$4,J,F;D	F,F;C	Z,(I)(F);K$12,J,F;D	F,F;C	Z,(I)(F);K$12,G,F;D	F,F;A$1,J;C	J,(I)(F);K$4,G,F;D	F,F;C(I)(F),F;C	F,(I)(H);T	a0

TEXT ·Fn37741(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),L;C	80(F),O;C	O,68a;W$16,O,U;C	U,80(F);W$4,O,U;D	U,U;C	H,(L)(U);W$8,O,U;D	U,U;C	I,(L)(U);W$8,O,I;W$12,O,J;A$1,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37748(SB);C 32a,F
A	m+0(FP),L
A	32(L),O;Q	F,a0;A	·_consts+664(SB),G;P$76,F;A$8,I;v	EQ,I,F,I;C	I,(O)(G);C	68a,G;A$-1,I;T	a1;a0:C	68a,G;W$12,G,I;D	I,I;C(O)(I),I;a1:C	G,80(L);A	I,F
C F,r0+24(FP)
S(R)

TEXT ·Fn37743(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),L;C	80(F),O;C	O,68a;W$16,O,U;C	U,80(F);W$4,O,U;D	U,U;C	H,(L)(U);W$8,O,U;D	U,U;C	I,(L)(U);W$8,O,I;W$12,O,J;A$1,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn37750(SB);C 32a,F
A	m+0(FP),L
A	32(L),O;Q	F,a0;A	·_consts+664(SB),G;P$76,F;A$8,I;v	EQ,I,F,I;C	I,(O)(G);C	68a,G;A$-1,I;T	a1;a0:C	68a,G;W$12,G,I;D	I,I;C(O)(I),I;a1:C	G,80(L);A	I,F
C F,r0+24(FP)
S(R)

TEXT ·Fn37765(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;A	·_consts+1600(SB),J;C(H)(J),H;C	H,76a;N	G,a1;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,64a;K$1,F,G;C	G,68a
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;Q	F,a0;C	64a,J;AE$1,J;t	a0;C	F,72a;A	H,80a;A	F,G;C	68a,H;A	I,F;C	76a,I;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	72a,F;A	80a,H;a0:N	F,a2;A	·_consts+664(SB),G;A$48,I;C	I,(H)(G);A	Z,F
C F,r0+16(FP)
S(R)
a1:
C	G,l0+8(FP)
C	I,l1+12(FP)
A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;K$1,F,I
C	l1+12(FP),H
P	I,H;AW	a3
A	m+0(FP),F
C	l0+8(FP),G
C	76a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn37985(SB);C 24a,F
C	l0+8(FP),F
a2:
C F,r0+16(FP)
S(R)
a3:
A	m+0(FP),G
A	32(G),G;A	·_consts+664(SB),I;A$68,H;C	H,(G)(I);A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn37767(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	H,68a;W$32,H,J;C	J,80(F);W$24,H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn37746(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,a0;C	68a,G;T	a2;a0:C	68a,G;W$24,G,I;D	I,I;c(J)(I),I;P$2,I;t	a1;A$59,F;T	a2;a1:W$16,G,I;D	I,I;c(J)(I),I;A$36,L;AO	L,I;t	a3;A$59,F;a2:A	·_consts+664(SB),I;C	F,(J)(I);A	Z,F;T	a4;a3:A$1,F;a4:C	G,80(H)
C F,r0+16(FP)
S(R)

TEXT ·Fn37770(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),O;C	O,100a;W$16,O,U;C	U,80(F);W$4,O,I;A$28254700,H;A$28254704,J;A$1,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn14097(SB);C 40a,F
A	m+0(FP),O
A	32(O),U;AE$1,F;k	a0;A	·_consts+664(SB),G;A$44,I;C	I,(U)(G);A$-1,F;T	a1;a0:A	·_consts+1608(SB),J;C(U)(J),I;A	F,G
C	l1+12(FP),H
A	O,F;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37757(SB);C 32a,F
A	m+0(FP),O
a1:C	100a,G;C	G,80(O)
C F,r0+16(FP)
S(R)

TEXT ·Fn37773(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),O;C	O,100a;W$16,O,U;C	U,80(F);W$4,O,I;A$28254700,H;A$28254704,J;A$1,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn14097(SB);C 40a,F
A	m+0(FP),O
A	32(O),U;AE$1,F;k	a0;A	·_consts+664(SB),G;A$44,I;C	I,(U)(G);A$-1,F;T	a1;a0:A	·_consts+1608(SB),H;C(U)(H),I;A	F,G;A	O,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn37760(SB);C 24a,F
A	m+0(FP),O
a1:C	100a,G;C	G,80(O)
C F,r0+16(FP)
S(R)

TEXT ·Fn37774(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),O;C	O,100a;W$16,O,U;C	U,80(F);W$4,O,I;A$28254700,H;A$28254704,J;A$1,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn14097(SB);C 40a,F
A	m+0(FP),O
A	32(O),U;AE$1,F;k	a0;A	·_consts+664(SB),G;A$44,I;C	I,(U)(G);A$-1,F;T	a1;a0:A	·_consts+1608(SB),H;C(U)(H),I;A	F,G;A	O,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn37761(SB);C 24a,F
A	m+0(FP),O
a1:C	100a,G;C	G,80(O)
C F,r0+16(FP)
S(R)

TEXT ·Fn37957(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$72,G,J;D	J,J;A$-1,L;C	L,(H)(J);P$2,I;k	a0;K$44,G,I;D	I,I;C	Z,(H)(I);T	a2;a0:P$1,I;Aa	a1;A$-1,F;T	a3;a1:k	a2;K$44,G,I;D	I,I;C(H)(I),I;Q	I,a2;A$10,I;C	I,(H)(J);a2:D	G,G;C(H)(G),I;z$64,I,I;C	I,(H)(G);A	Z,F;a3:
C F,r0+16(FP)
S(R)

TEXT ·Fn37960(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;A	J,80a;C	80(F),L;C	L,72a;W$16,L,O;C	O,80(F);W$4,L,L;D	L,L;C	H,(J)(L);C	80(F),J;C	J,68a;W$128,J,G;C	G,76a;C	G,80(F);A	Z,I;A$128,H;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);C	68a,J;W$52,J,L;D	L,L
C	l0+8(FP),O
A	80a,U;C	O,(U)(L);W$88,J,L;D	L,L;C	O,(U)(L);W$100,J,J;D	J,J;A$23810,L;C	L,(U)(J)
A	m+0(FP),F
C	76a,G
C	l1+12(FP),I
C	l2+16(FP),H
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn38018(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a0;A	Z,F
C F,r0+24(FP)
S(R)
a0:C	72a,G;C	G,80(J)
C F,r0+24(FP)
S(R)

TEXT ·Fn37966(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$76,G,L;D	L,L;A	L,88a;C(J)(L),G;C	G,84a;K$256,H,H;C	H,72a;A	Z,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn37982(SB);C 32a,F;C	84a,I;W	I,F,J
A	m+0(FP),L
A	32(L),O;P$0,F;C	72a,U;v	NE,J,U,J
C	l2+16(FP),U
P	J,U;v	HI,J,U,F;Q	F,a0;A	O,96a;C	J,76a;C	F,80a
C	l1+12(FP),G
A	F,H;A	L,F;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	80a,F;C	84a,I;C	76a,J;A	96a,O;a0:K	I,J,G;A	88a,H;C	G,(O)(H)
C	l0+8(FP),H
K$8,H,J;D	J,J;C	G,(O)(J);K$4,H,G;D	G,G;K	I,F,I;C	I,(O)(G)
C F,r0+24(FP)
S(R)

TEXT ·Fn3799(SB),$16-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;Q	H,a0;A	32(F),J;W$1,H,H;T	a2;a0:A$1,F
C F,r0+24(FP)
S(R)
a1:K$1,G,G;K$1,I,I;W$1,H,H;a2:D	G,L;c(J)(L),L;D	I,O;c(J)(O),O;A	·_consts+152(SB),U;K	U,O,O;D	O,O;c(J)(O),O;P	L,O;k	a3;N	H,a1;a3:AH	EQ,F
C F,r0+24(FP)
S(R)

TEXT ·Fn37990(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	I,J;c(H)(J),J;D	G,L;c(H)(L),L;Q	L,a0;P	J,L;k	a0;K$1,G,G;K$1,I,I;T	a2;a0:W	J,L,F
C F,r0+16(FP)
S(R)
a1:K$1,G,G;K$1,I,I;a2:D	I,J;c(H)(J),J;D	G,L;c(H)(L),L;Q	L,a0;P	J,L;t	a1;T	a0

TEXT ·Fn37994(SB),$96-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;A	·_consts+1104(SB),L;C(J)(L),O;N	O,a0;A$28255024,O;C	O,(J)(L);a0:
C	I,l1+12(FP)
C	H,l2+16(FP)
P$76,G;Aa	a1;A	Z,G;a1:
A	F,m+0(FP)
A	·_consts+1112(SB),H;K	G<<1,H,H;D	H,H;AC(J)(H),H;K$20,O,L;D	L,L;C(J)(L),I;A$26781896,J;K	H,J,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn37851(SB);C 24a,F;C	F,76a;A	F,G
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F
A	m+0(FP),H
A	32(H),J
C	l2+16(FP),L
P	L,F;AW	a4;N	L,a2;A$68,F;T	a5;a2:P$1,L;t	a3;A	J,80a;W$1,L,J;A	H,F
C	l1+12(FP),G
C	76a,I;A	J,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);A	80a,J
C	l2+16(FP),L
a3:
C	l1+12(FP),G
K	G,L,G;W$1,G,G;D	G,G;j	Z,(J)(G);A$68,F
C F,r0+24(FP)
S(R)
a4:K$1,F,J;A	H,F
C	l1+12(FP),G
C	76a,I;A	J,H;A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);A	Z,F;a5:
C F,r0+24(FP)
S(R)

TEXT ·Fn3828(SB),$16-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),F;K$44,G,I;D	I,I;K$40,G,H;D	H,H;C(F)(I),I;C(F)(H),J;Q	J,a0;K$44,J,L;D	L,L;C	I,(F)(L);a0:Q	I,a1;K$40,I,L;D	L,L;C	J,(F)(L);a1:K$48,G,J;D	J,J;C(F)(J),J;D	J,L;C(F)(L),O;P	O,G;k	a2;C(F)(H),H;C	H,(F)(L);a2:K$4,J,H;D	H,H;C(F)(H),J;P	J,G;k	a3;C	I,(F)(H);a3:
S(R)

TEXT ·Fn3864(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),I;C	96(F),H;W	H,I,H;P$65536,H;AG	a0;M Hp1(SB);T	a7;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A	32(F),H;W$32,I,I;C	I,80(F);K$20,G,I;D	I,I;D	G,J;A	J,80a;C(H)(J),G;C(H)(I),I;C	I,76a;A F,8a;C G,16a;M ·gcasmFwdFn3907(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),J;N	F,a1;A	80a,G;C(J)(G),G;K$52,G,G;D	G,G;C(J)(G),G
C	l0+8(FP),H
K$164,H,H;D	H,H;C	G,(J)(H);A	Z,F;T	a4;a1:C	76a,H;D	H,L;C(J)(L),J;n	56(I),(L,O);l	O,J;w	a6;K	J<<4,L,J;n(J),(J,q);A	Ty8(SB),G;l	G,J;k	a5;A(q),J
C	l0+8(FP),G
A	F,L;A	I,F;A	L,I;M(J)
A	m+0(FP),J
C	40(J),L;Q	L,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	J,I;a4:C	80(I),G;K$32,G,G;C	G,80(I)
C F,r0+16(FP)
S(R)
a5:A	J,F;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:T	a7

TEXT ·Fn3908(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;K$12,G,J;D	J,J;C(H)(J),I;Q	I,a5;K$68,I,L;D	L,L;C(H)(L),L;C	L,(H)(J);K$16,G,J;D	J,J;C(H)(J),L;P	I,L;k	a0;C	Z,(H)(J);a0:
A	F,m+0(FP)
K$64,I,J;D	J,J;c(H)(J),J;P$1,J;k	a3
C	G,l0+8(FP)
K$8,G,J;D	J,J;K$56,I,L;D	L,L;C(H)(L),L;C(H)(J),J;P$11,L;k	a1;A$44,L;T	a2;a1:A$12,L;a2:C	I,68a;K	L,I,L;D	L,L;C(H)(L),I;A	J,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn3782(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),H
C	l0+8(FP),G
C	68a,I;a3:D	G,J;C(H)(J),G;A F,8a;V(G,I),16a;M ·gcasmFwdFn3762(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn393(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$176,G,J;D	J,J;A(H)(J),G;STP(F,G),8a;C I,24a;M ·gcasmFwdFn359(SB);C 32a,F
A	m+0(FP),H
C	40(H),J;N	J,a1;C	F,76a;A	32(H),I
C	l0+8(FP),J
K$64,J,L;D	L,L
C	l1+12(FP),O
C	O,(I)(L);D	F,L;C(I)(L),L;K$56,J,O;D	O,O;C	L,(I)(O);K$8,F,L;D	L,L;C(I)(L),L;K$68,J,O;D	O,O;C	L,(I)(O);K$60,J,L;D	L,L;A	L,80a;C(I)(L),G;Q	G,a0;A	H,F;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),I;C	76a,F
A	m+0(FP),H
a0:K$12,F,J;D	J,J;C(I)(J),G;A	H,F;A F,8a;C G,16a;M ·gcasmFwdFn11471(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a1;A	32(I),H;A	80a,J;C	F,(H)(J);A	I,F;C	76a,G;A F,8a;C G,16a;M ·gcasmFwdFn377(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:
S(R)
a2:A	32(I),F
C	l0+8(FP),G
K$216,G,I;D	I,I;A$3,H;C	H,(F)(I);K$192,G,G;D	G,G;A$1,I;C	I,(F)(G)
S(R)

TEXT ·Fn3943(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;K$24,G,H;D	H,H;C(F)(H),J;Q	J,a0;K$20,J,L;D	L,L;C	I,(F)(L);K$28,G,L;D	L,L;C(F)(L),L;T	a2;a0:K$28,G,L;D	L,L;C(F)(L),L;N	L,a1;A	Z,L;T	a2;a1:K$32,L,O;D	O,O;C	I,(F)(O);a2:K$24,I,O;D	O,O;C	J,(F)(O);K$20,I,J;D	J,J;C	G,(F)(J);K$28,I,G;D	G,G;C	L,(F)(G);C	I,(F)(H)
S(R)

TEXT ·Fn4140(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),H;K$108,G,J;D	J,J;C(H)(J),J;K$20,J,L;D	L,L;C(H)(L),O;P$1,O;k	a3
A	F,m+0(FP)
C	J,76a;A	L,80a;K$4,J,O;D	O,O;C(H)(O),O;K$4,O,U;D	U,U;C(H)(U),G;K$140,G,U;D	U,U;C(H)(U),U;Q	U,a0;n	56(F),(H,Y);l	Y,U;w	a6;K	U<<4,H,H;n(H),(H,q);A	Ty2(SB),U;l	U,H;k	a5;C	O,72a;A(q),I;M(I)
A	m+0(FP),F
C	40(F),I;N	I,a1;A	32(F),H;C	72a,O;a0:D	O,I;C(H)(I),G;A F,8a;C G,16a;M ·gcasmFwdFn4161(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:A	32(I),G;C	76a,I;K$24,I,H;D	H,H;C	F,(G)(H);A	80a,H;A$2,J;C	J,(G)(H);D	I,H;C(G)(H),H;K$8,I,I;D	I,I;C(G)(I),I;K$48,H,H;D	H,H;C	I,(G)(H);T	a4;a3:A$10,F;a4:
C F,r0+16(FP)
S(R)
a5:A	H,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);AD$0

TEXT ·Fn4151(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$24,G,L;D	L,L;C(J)(L),O;P	O,I;k	a0;K$28,I,O;D	O,O;C(J)(O),O;C	O,(J)(L);a0:K$32,I,L;D	L,L;K$28,G,O;D	O,O;C(J)(O),U;C(J)(L),L;P	U,I;k	a1;C	L,(J)(O);a1:K$28,I,O;D	O,O;C(J)(O),U;Q	U,a2;K$32,U,Y;D	Y,Y;C	L,(J)(Y);a2:Q	L,a3;K$28,L,L;D	L,L;C	U,(J)(L);a3:
A	F,m+0(FP)
A	Z,(J)(O);A	I,G;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn4149(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a4
S(R)
a4:
S(R)

TEXT ·Fn4158(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$128,G,H;D	H,H;j	Z,(I)(H);K$4,G,H;D	H,H;C	Z,(I)(H);D	G,H;A$3087,J;C	J,(I)(H);K$48,G,H;D	H,H;C	Z,(I)(H);K$136,G,H;D	H,H;C	Z,(I)(H);K$124,G,H;D	H,H;C	Z,(I)(H);K$64,G,H;D	H,H;C(I)(H),H;K$68,G,J;D	J,J;C	H,(I)(J);K$28,G,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn3777(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I
C	l0+8(FP),H
K$36,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn3759(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I
C	l0+8(FP),H
K$40,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn3759(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:
S(R)
a1:A	32(I),F
C	l0+8(FP),G
K$44,G,G;D	G,G;C(F)(G),G;Q	G,a2;K$8,G,G;D	G,G;C	Z,(F)(G);a2:
S(R)

TEXT ·Fn4162(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$48,G,G;D	G,G;C(I)(G),G;N	G,a0;A	Z,G;T	a3;a0:K$16,G,H;D	H,H;C(I)(H),H;K$8,H,J;D	J,J;C(I)(J),J;K$8,G,G;D	G,G;C(I)(G),G;P$1,J;v	EQ,G,Z,L;N	L,a2;N	J,a1;A	Z,G;T	a3;a1:D	H,G;C(I)(G),G;K	J<<2,G,G;W$4,G,G;D	G,G;C(I)(G),G;N	G,a2;A	Z,G;T	a3;a2:K$12,G,G;D	G,G;C(I)(G),G;a3:A	G,F
C F,r0+16(FP)
S(R)

TEXT ·Fn422(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
A	32(F),U;C	80(F),Y;C	Y,76a;W$16,Y,g;C	g,80(F);W$4,Y,Y;D	Y,Y;C	L,(U)(Y);A$1,G;A	H,O;A	J,H;A	L,J;A	I,L;A	Z,I;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn421(SB)
A	m+0(FP),F
C	40(F),U;N	U,a4;A	32(F),I;A	·_consts(SB),H;C(I)(H),H;Q	H,a3;K$4,H,J;D	J,J;K$24,H,H;D	H,H;C(I)(J),J;C	J,(I)(H);Q	J,a0;K$8,J,H;T	a1;a0:A	Z,H;a1:Q	H,a3;K$16,H,H;D	H,H;C(I)(H),I;N	I,a3;A	H,88a
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	F,72a;K$1,F,G;C	G,84a
A	m+0(FP),F
A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;Q	F,a2;C	72a,J;AE$1,J;t	a2;C	F,80a;A	H,96a;A	F,G;C	84a,H;A	I,F
C	l0+8(FP),I
A F,8a;V(G,I),16a;C H,24a;M Hp5(SB);C	80a,F
A	m+0(FP),I
A	96a,H;a2:A	88a,G;C	F,(H)(G);A	I,F;a3:C	76a,G;C	G,80(F)
S(R)
a4:
S(R)

TEXT ·Fn4284(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;K$16,I,L;D	L,L;C(J)(L),L;K$96,L,L;D	L,L;K$4,I,O;D	O,O;C(J)(O),O;C(J)(L),G;P$37,O;t	a0;A	O,H;T	a1;a0:A	O,H;A	Z,O;a1:P$36,H;AK	a2;AP$3,H,L;K	L<<2,L,L;A$21376448,U;K	U,L,O;a2:
A	F,m+0(FP)
K$20,O,L;D	L,L;C(J)(L),L;P$13,L;k	a3;D	O,L;c(J)(L),L;A	·_consts+160(SB),U;c(J)(U),U;P	L,U;AH	EQ,U;Q	L,a5;k	a5;K$1,O,L;A$8785268,H;T	a8;a3:A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn4271(SB);C 24a,F
A	m+0(FP),I
C	40(I),I;N	I,a4
C F,r0+24(FP)
S(R)
a4:A	Z,F
C F,r0+24(FP)
S(R)
a5:Q	U,a3
C	I,l1+12(FP)
A$9256590,I;A$13,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn3919(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a4;Q	F,a6;A	32(J),H;K$28,F,L;D	L,L;C(H)(L),L
C	l1+12(FP),I
K$56,I,O;D	O,O;C	L,(H)(O);A	J,F;T	a3;a6:A$1,F
C F,r0+24(FP)
S(R)
a7:K$1,H,H;K$1,L,L;a8:D	L,O;c(J)(O),O;D	H,U;c(J)(U),U;P	O,U;AH	EQ,U;Q	O,a5;t	a7;T	a5

TEXT ·Fn4286(SB),$16-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),F;K$20,G,G;D	G,G;C(F)(G),G;K$8,G,I;D	I,I;C(F)(I),H;Q	H,a0;D	G,G;C(F)(G),G;K	H<<2,G,G;W$4,G,G;T	a2;a0:
S(R)
a1:W$4,G,G;A	J,H;a2:D	G,J;C(F)(J),J;A$27983344,L;P	L,J;t	a3;W$1,H,J;P$1,H;k	a1;C	J,(F)(I);T	a0;a3:W$1,H,G;C	G,(F)(I)
S(R)

TEXT ·Fn4324(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$16,G,G;D	G,G;C(I)(G),G;K$8,G,H;D	H,H;C(I)(H),H;Q	H,a0;D	G,G;C(I)(G),G;A	Z,F;T	a3;a0:A	Z,F;a1:
C F,r0+16(FP)
S(R)
a2:K$4,G,G;A	J,F;a3:D	G,J;C(I)(J),J;K$4,J,L;D	L,L;C(I)(L),L;P$181,L;k	a4;K$12,J,L;D	L,L;C(I)(L),L;P$2,L;t	a5;a4:K$1,F,J;P	J,H;k	a2;T	a0;a5:A	J,F;T	a1

TEXT ·Fn4349(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;P	G,I;Aa	a0;A	32(F),F;A	I,H;T	a2;a0:
S(R)
a1:A	O,I;a2:W$4,I,J;D	J,J;c(F)(J),J;K$4,I,L;D	L,L;c(F)(L),L;W$8,I,O;P	J,L;w	a3;D	I,J;A(F)(J),L;D	O,U;A(F)(U),Y;A	Y,(F)(J);A	L,(F)(U);P	I,H;Aa	a3;K$8,I,O;a3:P	O,G;AW	a1;T	a0

TEXT ·Fn4392(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F
A	m+0(FP),I
A	32(I),I;AE$1,F;k	a1
C	l1+12(FP),G
D	G,H;c(I)(H),H;N	H,a0
C	l0+8(FP),H
A	G,J;A	F,L;A	Z,O;T	az;a0:
C	l0+8(FP),J
A	G,L;A	Z,O;A	Z,U;T	b1;a1:N	F,a2
C	l0+8(FP),H
C	l1+12(FP),J
A	F,L;A	Z,O;T	az;a2:
C	l1+12(FP),G
C	l0+8(FP),H
A	G,J;A	F,L;A	Z,O;T	a4;a3:K	G,Y,G;A	U,F;a4:D	G,U;c(I)(U),U;Q	H,a7;K$16,H,Y;D	Y,Y;C(I)(Y),Y;Q	Y,a5;K	Y,U,Y;D	Y,Y;c(I)(Y),Y;T	a8;a5:K$20,H,Y;D	Y,Y;C(I)(Y),Y;AJ$1,Y,a6;A$2,Y;T	a8;a6:AJ$2,Y,a7;A$4,Y;T	a8;a7:A$1,Y;a8:P	F,Y;AK	a9;P$92,U;v	EQ,G,O,O;W	Y,F,U;AE$1,L;N	U,a3;T	az;a9:AE$1,L;A	Z,F;aa:k	ac;D	J,G;c(I)(G),G;Q	G,ab;A	J,L;A	Z,O;A	Z,U;T	ar;ab:A	Z,G;T	ae;ac:Q	L,ad;A	J,G;A	Z,O;T	ak;ad:A	Z,G;ae:Q	F,af;N	G,ah;af:Q	F,ag;K$1,F,F
C F,r0+16(FP)
S(R)
ag:P$0,G;CSINC	EQ,J,G,F
C F,r0+16(FP)
S(R)
ah:P	F,G;w	ai;K$1,F,F
C F,r0+16(FP)
S(R)
ai:K$1,G,F
C F,r0+16(FP)
S(R)
aj:K	J,Y,J;ak:D	J,U;c(I)(U),U;Q	H,an;K$16,H,Y;D	Y,Y;C(I)(Y),Y;Q	Y,al;K	Y,U,Y;D	Y,Y;c(I)(Y),Y;T	ao;al:K$20,H,Y;D	Y,Y;C(I)(Y),Y;AJ$1,Y,am;A$2,Y;T	ao;am:AJ$2,Y,an;A$4,Y;T	ao;an:A$1,Y;ao:P	L,Y;AK	ap;P$47,U;v	EQ,J,O,O;W	Y,L,L;N	L,aj;A	G,J;A	O,G;T	ae;ap:A	G,J;A	Z,G;T	ae;aq:W$1,G,Y;A	U,G;A	O,U;A	Y,O;ar:Q	O,as;A	O,G;A	U,O;T	aw;as:u$255,G,G;P$47,G;v	EQ,J,U,O;Q	H,av;K$16,H,U;D	U,U;C(I)(U),U;Q	U,at;K	U,G,G;D	G,G;c(I)(G),G;N	G,aw;T	ax;at:K$20,H,G;D	G,G;C(I)(G),G;AJ$1,G,au;A$2,G;T	aw;au:AJ$2,G,av;A$4,G;T	aw;av:A$1,G;aw:K$1,J,J;D	J,U;c(I)(U),U;N	U,aq;T	ay;ax:A	L,J;A	Z,G;T	ae;ay:A	L,J;A	O,G;T	ae;az:A	O,F;T	aa;b0:W$1,H,Y;A	U,H;A	O,U;A	Y,O;b1:Q	O,b2;A	O,H;A	U,O;T	b6;b2:u$255,H,H;P$92,H;v	EQ,G,U,O;AE$1,F;Q	J,b5;K$16,J,U;D	U,U;C(I)(U),U;Q	U,b3;K	U,H,H;D	H,H;c(I)(H),H;N	H,b6;T	b7;b3:K$20,J,H;D	H,H;C(I)(H),H;AJ$1,H,b4;A$2,H;T	b6;b4:AJ$2,H,b5;A$4,H;T	b6;b5:A$1,H;b6:K$1,G,G;D	G,U;c(I)(U),U;N	U,b0;T	b8;b7:A	J,H;A	L,J;A	F,L;A	Z,F;T	aa;b8:A	J,H;A	L,J;A	F,L;T	az

TEXT ·Fn444(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;N	G,a0;A	Z,L;T	a4;a0:A	32(F),I;D	G,H;C(I)(H),G;N	G,a1;A	Z,L;T	a4;a1:K$4,G,H;D	H,H;C(I)(H),J;W$1,J,L;C	L,(I)(H);P$1,J;k	a4;D	G,H;C(I)(H),H;Q	H,a2;D	H,H;C	Z,(I)(H);a2:K$8,G,H;D	H,H;C(I)(H),H;Q	H,a3;D	H,H;C	Z,(I)(H);a3:
A	F,m+0(FP)
A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;N	I,a5;A	Z,L;a4:A	L,F
C F,r0+16(FP)
S(R)
a5:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn445(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,G,G;D	G,G;C(H)(G),J;N	J,a2;Q	I,a1
A	F,m+0(FP)
C	I,l1+12(FP)
A	G,32a;A F,8a;M ·gcasmFwdFn11437(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;Q	I,a0
S(R)
a0:A	32(G),G;K$20,F,I;D	I,I;A$1,H;C	H,(G)(I);D	F,I
C	l1+12(FP),H
C	H,(G)(I);A	32a,I;C	F,(G)(I);K$24,F,I;D	I,I;AI	Z,(G)(I);K$16,F,I;D	I,I;A$10237680,H;C	H,(G)(I);K$12,F,I;D	I,I;C	Z,(G)(I);K$4,F,F;D	F,F;A$4294967296,I;A	I,(G)(F)
S(R)
a1:
S(R)
a2:K$20,J,F;D	F,F;C(H)(F),G;K$1,G,G;C	G,(H)(F)
S(R)

TEXT ·Fn4477(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
j(F),AB;N	I,a0;A	32(F),I;T	a1;a0:
C	I,l1+12(FP)
A$8846738,G;A$8192,I;A$9041418,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn10898(SB)
A	m+0(FP),F
C	40(F),L;N	L,a6;A	32(F),H
C	l1+12(FP),J
K$16,J,L;D	L,L;C(H)(L),I;N	I,a5;A	H,I;a1:A	·_consts+176(SB),H;C(I)(H),H;Q	H,a2;D	H,J;c(I)(J),J;N	J,a4;a2:A	·_consts+184(SB),H;C(I)(H),H;Q	H,a3;D	H,J;c(I)(J),J;N	J,a4;a3:A$9370927,H;a4:C	H,68a;A	·_consts+168(SB),J;j	Z,(I)(J);A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F;C	68a,G;A	F,I
A	m+0(FP),F
A F,8a;V(G,I),16a;M ·gcasmFwdFn4400(SB);C 24a,F
A	m+0(FP),I
C	40(I),I;N	I,a6;A	Z,F
C F,r0+32(FP)
S(R)
a5:A	·_consts+168(SB),L;A$1,O;j	O,(H)(L);K$20,J,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn4400(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;Q	H,a7;a6:A	Z,F
C F,r0+32(FP)
S(R)
a7:
C F,r0+32(FP)
S(R)

TEXT ·Fn449(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	I,I;j	Z,(H)(I);K$12,G,J;D	J,J;C(H)(J),J;N	J,a0;A$9844351,F;T	a3;a0:A	I,64a;K$4,J,L;D	L,L;C(H)(L),L;P$3,L;k	a1;K$24,J,L;D	L,L;C(H)(L),L;Q	L,a5;a1:
A	F,m+0(FP)
A F,8a;C G,16a;M ·gcasmFwdFn15408(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;N	F,a2;A$9844351,F;T	a3;a2:A	32(I),G;A	64a,I;A$1,H;j	H,(G)(I);a3:
C F,r0+16(FP)
S(R)
a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:K$40,J,G;D	G,G;C(H)(G),G;P$0,G;A$9844351,I;v	NE,G,I,F
C F,r0+16(FP)
S(R)

TEXT ·Fn4522(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
W$32,H,H;C	H,80(F);P$127,G;AK	a1;K$24,I,H;D	H,H;K$16,I,J;D	J,J;C(L)(J),J;n	56(F),(O,U);C(L)(H),I;l	U,J;w	a8;K	J<<4,O,H;n(H),(H,q);A	Ty0(SB),J;l	J,H;k	a7;A(q),H;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a2;AJ$31,F,a4;A$-1,F;T	a6;a1:A F,8a;V(G,I),16a;M ·gcasmFwdFn4752(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:AN$31,F,a5;a4:A	Z,F;T	a6;a5:A$-1,F;a6:C	80(H),G;K$32,G,G;C	G,80(H)
C F,r0+16(FP)
S(R)
a7:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4605(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);K$28,G,H;D	H,H;c(J)(H),L;AO$15,L;t	a1;K$24,G,L;D	L,L;K$16,G,O;D	O,O;C(J)(O),O;n	56(F),(U,Y);C(J)(L),I;l	Y,O;w	a8;K	O<<4,U,J;n(J),(J,q);A	Ty0(SB),L;l	L,J;k	a7
C	G,l0+8(FP)
A	H,32a;A(q),H;A$-1,G;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),J
C	l0+8(FP),G
A	32a,H;a1:C	Z,(J)(H);K$20,G,H;D	H,H;C(J)(H),H;Q	H,a3;K$24,G,L;D	L,L;n	56(F),(O,U);C(J)(L),G;l	U,H;w	a6;K	H<<4,O,H;n(H),(H,q);A	Ty2(SB),J;l	J,H;k	a5;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	F,I;a4:C	80(I),G;K$32,G,G;C	G,80(I);A	Z,F
C F,r0+16(FP)
S(R)
a5:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4719(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);K$32,G,H;D	H,H;C(J)(H),L;Q	L,a1;C	Z,(J)(H);K$24,G,H;D	H,H;K$16,G,L;D	L,L;C(J)(L),L;n	56(F),(O,U);C(J)(H),I;l	U,L;w	a8;K	L<<4,O,H;n(H),(H,q);A	Ty0(SB),J;l	J,H;k	a7
C	G,l0+8(FP)
A(q),H;A$-1,G;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),J
C	l0+8(FP),G
a1:K$20,G,H;D	H,H;C(J)(H),H;Q	H,a3;K$24,G,L;D	L,L;n	56(F),(O,U);C(J)(L),G;l	U,H;w	a6;K	H<<4,O,H;n(H),(H,q);A	Ty2(SB),J;l	J,H;k	a5;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	F,I;a4:C	80(I),G;K$32,G,G;C	G,80(I);A	Z,F
C F,r0+16(FP)
S(R)
a5:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4727(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
A	32(F),J;W$32,H,H;C	H,80(F);K$28,G,H;D	H,H;C(J)(H),L;Q	L,a1;K$24,G,L;D	L,L;K$16,G,O;D	O,O;C(J)(O),O;n	56(F),(U,Y);C(J)(L),I;l	Y,O;w	a8;K	O<<4,U,J;n(J),(J,q);A	Ty0(SB),L;l	L,J;k	a7
C	G,l0+8(FP)
A	H,32a;A(q),H;A$-1,G;M(H)
A	m+0(FP),F
C	40(F),H;N	H,a2;A	32(F),J;A	32a,H;C	Z,(J)(H)
C	l0+8(FP),G
a1:K$20,G,H;D	H,H;C(J)(H),H;Q	H,a3;K$24,G,L;D	L,L;n	56(F),(O,U);C(J)(L),G;l	U,H;w	a6;K	H<<4,O,H;n(H),(H,q);A	Ty2(SB),J;l	J,H;k	a5;A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	F,I;a4:C	80(I),G;K$32,G,G;C	G,80(I);A	Z,F
C F,r0+16(FP)
S(R)
a5:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:A	J,F;A	L,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4748(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;A	32(F),L;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:
A	F,m+0(FP)
W$32,H,H;C	H,80(F);P$255,G;AK	a1;K$24,I,H;D	H,H;K$16,I,J;D	J,J;C(L)(J),J;n	56(F),(O,U);C(L)(H),I;l	U,J;w	a8;K	J<<4,O,H;n(H),(H,q);A	Ty0(SB),J;l	J,H;k	a7;A(q),H;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a2;AJ$31,F,a4;A$-1,F;T	a6;a1:A F,8a;V(G,I),16a;M ·gcasmFwdFn4752(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;Q	J,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:AN$31,F,a5;a4:A	Z,F;T	a6;a5:A$-1,F;a6:C	80(H),G;K$32,G,G;C	G,80(H)
C F,r0+16(FP)
S(R)
a7:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:T	a9

TEXT ·Fn4861(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
j(F),AB;N	I,a0;A	32(F),G;A$2,F;T	a3;a0:
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
C	J,l3+20(FP)
K$20,I,G;C	G,68a;A$8391696,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;N	F,a1
A	m+0(FP),I
A	32(I),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
A$2,F;T	a3;a1:
A	m+0(FP),F
C	68a,G;A$9138593,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;Q	F,a2;A$-1,F;T	a4;a2:
A	m+0(FP),I
A	32(I),G
C	l1+12(FP),I
C	l2+16(FP),H
C	l3+20(FP),J
A$1,F;a3:A	·_consts+192(SB),L;C	F,(G)(L);K	H,J,H;D	H,H;K$20,I,J;P$0,I;v	NE,J,Z,I;C	I,(G)(H);A	Z,F;a4:
C F,r0+32(FP)
S(R)

TEXT ·Fn4877(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$20,G,H;D	H,H;C(I)(H),G;Q	G,a6
A	F,m+0(FP)
A	H,64a;C	G,52a;K$104,G,H;D	H,H;C(I)(H),I;C	I,48a;A F,8a;C G,16a;M ·gcasmFwdFn36509(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;C	48a,H;D	H,J;A	J,56a;c(I)(J),I;P$1,I;k	a0;C	52a,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I;T	a1;a0:C	52a,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a3;A	32(F),I;a1:A	56a,H;c(I)(H),I;P$1,I;k	a2;C	48a,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),I
A	32(I),I;T	a5;a2:C	48a,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a4;a3:
S(R)
a4:A	32(I),I;a5:A	64a,F;C	Z,(I)(F);a6:
S(R)

TEXT ·Fn488(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A$8559508,G;A F,8a;C G,16a;M ·gcasmFwdFn11233(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A$8559527,G;A F,8a;C G,16a;M ·gcasmFwdFn11233(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A$8785150,G;A F,8a;C G,16a;M ·gcasmFwdFn11252(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A$8570539,G;A F,8a;C G,16a;M ·gcasmFwdFn11252(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A$9433088,G;A F,8a;C G,16a;M ·gcasmFwdFn11252(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A$9425250,G;A F,8a;C G,16a;M ·gcasmFwdFn11252(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A$9412251,G;A F,8a;C G,16a;M ·gcasmFwdFn11252(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A$9402249,G;A F,8a;C G,16a;M ·gcasmFwdFn11252(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A$8694144,G;A$218,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11251(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0
C	l1+12(FP),G
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·gcasmFwdFn13408(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a1;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn4889(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;A	·_consts+200(SB),H;C(I)(H),H;Q	H,a0;A	·_consts+208(SB),F;C(I)(F),F;D	G,G;C	F,(I)(G);T	a3;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
A F,8a;M ·gcasmFwdFn11440(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),L
C	l0+8(FP),O
D	O,O;A	O,64a;C	F,(L)(O);A$10,I;A	Z,H;A	Z,J;A	F,L;A	G,F;A	L,G;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn13253(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a2;a1:
S(R)
a2:A	32(L),I;A	64a,F;C(I)(F),F;A	·_consts+208(SB),G;C	F,(I)(G);A	·_consts+200(SB),F;C(I)(F),H;a3:A	·_consts+200(SB),F;K$1,H,G;C	G,(I)(F)
S(R)

TEXT ·Fn4895(SB),$96-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;D	G,L;A	L,80a;C(J)(L),O;N	O,a0;A$1,Y;T	a1;a0:K$16,O,U;D	U,U;C(J)(U),U;K$1,U,Y;K$4,G,g;D	g,g;C(J)(g),g;P	Y,g;AK	a2;a1:
A	F,m+0(FP)
C	Y,76a;A	Y,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13743(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),J;A	80a,F;C(J)(F),O;K$16,O,G;D	G,G;C(J)(G),U;A	F,L;C	76a,Y;a2:K	U,O,F;K$20,F,F;D	F,F;A$-64,G;j	G,(J)(F);C(J)(L),F;K$16,F,F;D	F,F;C	Y,(J)(F)
S(R)
a3:
S(R)

TEXT ·Fn4972(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$16,G,J;D	J,J;C(H)(J),L;W$8,L,L;D	L,L;C(H)(L),H;N	H,a1
A	F,m+0(FP)
C	I,l1+12(FP)
A	J,64a;A$1,G;A$20,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11470(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;C	F,60a;A	H,F;A$1,G;A F,8a;C G,16a;M ·gcasmFwdFn10649(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),H;C	60a,G;D	G,J;C	F,(H)(J);N	F,a0;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),F
C	l1+12(FP),G
K$8,G,G;D	G,G;A$2,I;C	I,(F)(G)
S(R)
a0:A	I,F;A$1,G;A$12,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11470(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a2;A	32(H),G;K$8,F,I;D	I,I;A$1,H;C	H,(G)(I);D	F,I;C	60a,H;C	H,(G)(I);A	64a,I;C(G)(I),I;W$8,I,I;D	I,I;C	F,(G)(I);a1:
S(R)
a2:
S(R)

TEXT ·Fn5055(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,G;D	G,G;C(H)(G),G;Q	G,a0;A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;N	G,a1
S(R)
a0:
C	I,l1+12(FP)
A F,8a;M ·gcasmFwdFn13254(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;A	32(G),L
C	l1+12(FP),O
K$8,O,U;D	U,U;A$775,Y;C	Y,(L)(U);D	O,U;C	F,(L)(U);A	·_consts+216(SB),U;A(L)(U),J;A	G,F;A	O,G;A$8801347,I;A$5,H;A F,8a;V(G,I),16a;C H,24a;A J,32a;M ·gcasmFwdFn11550(SB)
A	m+0(FP),F
C	40(F),L;N	L,a1;A	32(F),L;A	·_consts+224(SB),O;A(L)(O),J
C	l1+12(FP),G
A$8572601,I;A$13,H;A F,8a;V(G,I),16a;C H,24a;A J,32a;M ·gcasmFwdFn11550(SB)
A	m+0(FP),F
C	40(F),L;N	L,a1;A	32(F),L;A	·_consts+232(SB),O;A(L)(O),J
C	l1+12(FP),G
A$8572615,I;A$13,H;A F,8a;V(G,I),16a;C H,24a;A J,32a;M ·gcasmFwdFn11550(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a2;a1:
S(R)
a2:
S(R)

TEXT ·Fn5260(SB),$48-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C	80(F),U;C	96(F),Y;W	Y,U,Y;P$65536,Y;AG	a0;M Hp1(SB);T	a5;a0:A	32(F),Y;W$32,U,U;C	U,80(F);A	·_consts+240(SB),U;C(Y)(U),U;n	56(F),(Y,g);l	g,U;w	a4;K	U<<4,Y,U;n(U),(U,q);A	Ty15(SB),Y;l	Y,U;k	a3
A	F,m+0(FP)
C	I,l1+12(FP)
A(q),U;M(U)
A	m+0(FP),U
C	40(U),Y;N	Y,a2;N	F,a1;A	32(U),G;A	·_consts+248(SB),I;A$1,H;j	H,(G)(I);A	·_consts+256(SB),I
C	l1+12(FP),H
C	H,(G)(I);A	·_consts+264(SB),I;C	Z,(G)(I);a1:C	80(U),G;K$32,G,G;C	G,80(U)
C F,r0+32(FP)
S(R)
a2:A	Z,F
C F,r0+32(FP)
S(R)
a3:A	U,F;A	Y,G;A	Ty1(SB),I;M	Tsig(SB);a4:M	Tbnd(SB);a5:AD$0;T	a5

TEXT ·Fn5411(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),L;K$16,I,O;D	O,O;C(L)(O),O;P$11,O;k	a0;K$20,I,O;D	O,O;A(L)(O),O;K$23,I,U;D	U,U;A(L)(U),U;A$8247308598697620849,Y;AV	O,Y,O;A$7453010373643565426,Y;AV	U,Y,U;z	U,O,O;CBNZ	O,a0;K$40,G,O;D	O,O;c(L)(O),L;N	L,a1;a0:A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn13558(SB);C 32a,F
A	m+0(FP),L
C	40(L),L;N	L,a2
C F,r0+24(FP)
S(R)
a1:
C	H,l2+16(FP)
A	Z,G;A$8408560,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:
C	l2+16(FP),F
C F,r0+24(FP)
S(R)

TEXT ·Fn5414(SB),$48-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;W$8,G,H;D	H,H;C(I)(H),H;Q	H,a0
C	G,l0+8(FP)
K$60,H,J;D	J,J;C	Z,(I)(J);K$96,H,J;D	J,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);K$96,H,J;P$1,L;t	a1;K$100,H,H;D	H,H;C(I)(H),I;A$-1008,H;AO	H,I;k	a0;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn13207(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
a0:A F,8a;C G,16a;M ·gcasmFwdFn13600(SB)
A	m+0(FP),I
C	40(I),I;N	I,a2
S(R)
a1:A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn13596(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn13600(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn5437(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),G;C	G,48a;W$32,G,G;C	G,52a;C	G,80(F);A F,8a;M ·gcasmFwdFn9005(SB)
A	m+0(FP),F
C	40(F),G;N	G,a0;A	32(F),H;C	48a,J;W$12,J,L;D	L,L;A$9066992,O;C	O,(H)(L);W$16,J,L;D	L,L;A$9257282,O;C	O,(H)(L);W$16,J,I;A$2,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn9007(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A	32(F),H;C	48a,J;W$28,J,J;D	J,J;A$9432956,L;C	L,(H)(J);C	52a,I;D	I,J;A$8742534,L;C	L,(H)(J);A$2,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn9007(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A F,8a;M ·gcasmFwdFn9008(SB)
A	m+0(FP),F
C	40(F),G;N	G,a0
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn11006(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:
S(R)
a1:C	48a,F;C	F,80(I)
S(R)

TEXT ·Fn5447(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a6;a0:A	32(F),O;W$32,L,L;C	L,80(F);K$4,G,L;D	L,L;C(O)(L),L;D	L,L;C(O)(L),L;D	L,L;C(O)(L),L;K$864,L,U;D	U,U;C(O)(U),U;K$208,U,U;D	U,U;C(O)(U),O;n	56(F),(U,Y);l	Y,O;w	a5;K	O<<4,U,O;n(O),(O,q);A	Ty4(SB),U;l	U,O;k	a4
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),O;A	L,G;A$1,I;A	Z,H;A	Z,J;M(O)
A	m+0(FP),L
C	40(L),O;N	O,a1;Q	F,a3;C	F,68a;A	L,F
C	l0+8(FP),G
A	Z,I;A$9124145,H;A$383,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn5440(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:C	68a,F;a3:C	80(L),G;K$32,G,G;C	G,80(L);P$0,F;AH	EQ,F
C F,r0+16(FP)
S(R)
a4:A	O,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;T	a6

TEXT ·Fn5448(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),L;C	96(F),O;W	O,L,O;P$65536,O;AG	a0;M Hp1(SB);T	a6;a0:A	32(F),O;W$32,L,L;C	L,80(F);K$4,G,L;D	L,L;C(O)(L),L;D	L,L;C(O)(L),L;D	L,L;C(O)(L),L;K$864,L,U;D	U,U;C(O)(U),U;K$208,U,U;D	U,U;C(O)(U),O;n	56(F),(U,Y);l	Y,O;w	a5;K	O<<4,U,O;n(O),(O,q);A	Ty4(SB),U;l	U,O;k	a4
A	F,m+0(FP)
C	G,l0+8(FP)
A(q),O;A	L,G;A	Z,I;A	Z,H;A	Z,J;M(O)
A	m+0(FP),L
C	40(L),O;N	O,a1;Q	F,a3;C	F,68a;A	L,F
C	l0+8(FP),G
A	Z,I;A$9124145,H;A$396,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn5440(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a2;a1:A	Z,F
C F,r0+16(FP)
S(R)
a2:C	68a,F;a3:C	80(L),G;K$32,G,G;C	G,80(L);P$0,F;AH	EQ,F
C F,r0+16(FP)
S(R)
a4:A	O,F;A	U,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;T	a6

TEXT ·Fn5544(SB),$112-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),O;K$4,G,U;D	U,U;C(O)(U),U;K$48,U,Y;D	Y,Y;C(O)(Y),Y;P$2,Y;AK	a0;A	·_consts+272(SB),g;K	Y<<2,g,Y;D	Y,Y;C(O)(Y),Y;T	a1;a0:A$9249486,Y;a1:
A	F,m+0(FP)
D	U,U;C(O)(U),G;A	Y,I;A	Z,H;A	Z,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn22904(SB);C 40a,F
A	m+0(FP),O
C	40(O),U;N	U,a2;Q	F,a4;C	F,100a;A	O,F
C	l0+8(FP),G
A	Z,I;A$9124219,H;A$266,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn5529(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:C	100a,F;a4:P$0,F;AH	EQ,F
C F,r0+16(FP)
S(R)

TEXT ·Fn5567(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$20,G,H;D	H,H;A	H,64a;C(I)(H),G;C	G,60a;T	a1;a0:C	60a,G;a1:A F,8a;C G,16a;M ·gcasmFwdFn36648(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;Q	F,a2;A	F,G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn36628(SB)
A	m+0(FP),F
C	40(F),I;Q	I,a0;T	a3;a2:A	I,F;C	60a,G;A F,8a;C G,16a;M ·gcasmFwdFn36601(SB)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),F;A	64a,G;C	Z,(F)(G);A	·_consts+280(SB),G;A(F)(G),I;W$1,I,I;A	I,(F)(G);A	·_consts+288(SB),G;A(F)(G),I;W$1,I,I;A	I,(F)(G)
S(R)
a3:
S(R)

TEXT ·Fn5573(SB),$64-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A	G,H;A	I,G;A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn13408(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A$27991944,G;A F,8a;C G,16a;M ·gcasmFwdFn13313(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I;A$44,G;T	a2;a0:A	Z,F
C F,r0+16(FP)
S(R)
a1:K$4,G,G;a2:A	·_consts+288(SB),H;K	G,H,H;D	H,H;C(I)(H),H;K$4,H,J;D	J,J;c(I)(J),J;AN$6,J,a3;D	H,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;k	a3;C	G,52a;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn38023(SB)
A	m+0(FP),F
A	32(F),I;C	52a,G;a3:P$84,G;k	a1;A	Z,F
C F,r0+16(FP)
S(R)

TEXT ·Fn563(SB),$16-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;A	Z,F;a0:D	G,J;c(H)(J),J;A	J,L;Q	L,a3;P$10,L;t	a1;P$13,L;k	a2;a1:K$1,G,G;K$1,F,F;T	a0;a2:D	I,L;j	J,(H)(L);K$1,G,G;K$1,I,I;T	a0;a3:D	I,G;j	Z,(H)(G)
C F,r0+16(FP)
S(R)

TEXT ·Fn5746(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,G;D	G,G;C(H)(G),G;Q	G,a0;A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;N	G,a1
S(R)
a0:
C	I,l1+12(FP)
A F,8a;M ·gcasmFwdFn11437(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;Q	I,a2;a1:
S(R)
a2:A	32(G),G;K$16,F,I;D	I,I;A$5,H;C	H,(G)(I);K$8,F,I;D	I,I;A	Z,(G)(I);D	F,I;A$94489280513,H;A	H,(G)(I);K$25,F,I;D	I,I;j	Z,(G)(I)
C	l1+12(FP),I
K$8,I,H;D	H,H;A$262,J;C	J,(G)(H);D	I,I;C	F,(G)(I);A	·_consts+296(SB),I;C(G)(I),I;K$20,F,H;D	H,H;C	I,(G)(H);A	·_consts+304(SB),I;c(G)(I),I;K$24,F,F;D	F,F;j	I,(G)(F)
S(R)

TEXT ·Fn5752(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,G;D	G,G;C(H)(G),G;Q	G,a0;A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;N	G,a2
S(R)
a0:
C	I,l1+12(FP)
A F,8a;M ·gcasmFwdFn13254(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a2;A	32(G),I
C	l1+12(FP),H
K$8,H,J;D	J,J;A$775,L;C	L,(I)(J);D	H,H;C	F,(I)(H);A	G,F;A F,8a;M ·gcasmFwdFn5844(SB)
A	m+0(FP),F
C	40(F),G;N	G,a2;A	32(F),J;A	·_consts+312(SB),L;c(J)(L),L;P$1,L;k	a1
C	l1+12(FP),G
A$9166347,I;A$2,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11572(SB)
A	m+0(FP),F
C	40(F),J;N	J,a2;A	32(F),J;a1:A	·_consts+320(SB),L;c(J)(L),J;P$1,J;k	a3
C	l1+12(FP),G
A$9405182,I;A$5,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11572(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn5809(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),L;K$28,G,O;D	O,O;C(L)(O),O;N	O,a1;K$16,G,O;D	O,O;C(L)(O),O;K$20,O,U;D	U,U;C(L)(U),U;D	U,U;C(L)(U),U;W	U,O,O;D	O,O;C(L)(O),O;N	O,a0;A	·_consts+328(SB),O;C(L)(O),G;A	Z,I;A$8521345,H;A	Z,J;A F,8a;C G,16a;A I,24a;V(H,J),32a;M ·gcasmFwdFn11991(SB);C 40a,F
A	m+0(FP),L
C	40(L),L;N	L,a2
S(R)
a0:K$16,O,F;D	F,F;D(L)(F),F;K$8,I,G;D	G,G;A$4,H;C	H,(L)(G);D	I,G;A$4294905344,I;u	I,F,F;A	F,(L)(G)
S(R)
a1:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn5834(SB),$112-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;C	80(F),H;W$16,H,J;C	J,80(F);D	J,L;A	Z,(I)(L);K$16,G,O;D	O,O;C(I)(O),U;N	U,a3;K$8,G,U;D	U,U;c(I)(U),I;Q	I,a3
A	F,m+0(FP)
C	G,l0+8(FP)
C	H,72a;C	J,76a;A	L,96a;A	O,88a;A F,8a;M ·gcasmFwdFn9457(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a0;A	32(G),J;C	72a,L;W$4,L,O;D	O,O;A	O,80a;C	F,(J)(O);W$4,L,H;A	G,F;C	76a,G
C	l0+8(FP),I
A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn9452(SB)
A	m+0(FP),F
C	40(F),J;N	J,a0;A	32(F),I;A	80a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn9459(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:
S(R)
a1:A	32(I),F;A	96a,G;C(F)(G),G;N	G,a2;A	I,F;C	72a,H;T	a3;a2:A	88a,H;C	G,(F)(H);A	I,F;C	72a,H;a3:C	H,80(F)
S(R)

TEXT ·Fn5951(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),H;C	H,64a;W$128,H,H;C	H,68a;C	H,80(F);A F,8a;V(G,I),16a;M ·gcasmFwdFn37754(SB);C 24a,F;N	F,a0
A	m+0(FP),F
A	Z,G;T	a4;a0:
A	m+0(FP),F
C	68a,G;A$128,I;A$9516204,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn11088(SB);C 32a,F
A	m+0(FP),F
C	40(F),L;N	L,a2
C	l2+16(FP),G
N	G,a1;A$-1,G;T	a4;a1:A	32(F),J;A	·_consts+336(SB),L;C(J)(L),G;C	68a,I;A	Z,H;A F,8a;V(G,I),16a;A H,24a;M ·gcasmFwdFn11970(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;Q	L,a3;a2:A	Z,F
C F,r0+24(FP)
S(R)
a3:A	J,F;A$-1,G;a4:C	64a,I;C	I,80(F);A	G,F
C F,r0+24(FP)
S(R)

TEXT ·Fn6461(SB),$112-44
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C l4+24(FP),L
C l5+28(FP),O
C l6+32(FP),U
C l7+36(FP),Y
A	32(F),I;C	80(F),Y;C	Y,96a;W$16,Y,g;C	g,80(F);K$28,G,X;D	X,X;C(I)(X),I;Q	I,a0;A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),I;N	I,a1;A$-1,F;T	a3;a0:
C	H,l2+16(FP)
C	J,l3+20(FP)
C	L,l4+24(FP)
C	O,l5+28(FP)
C	U,l6+32(FP)
C	g,100a;A	J,G;A F,8a;C G,16a;M ·gcasmFwdFn37997(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;C	96a,J;W$12,J,J;D	J,J;C	F,(H)(J);C	100a,O;D	O,J
C	l3+20(FP),L
C	L,(H)(J);A	I,F
C	l2+16(FP),G
C	l6+32(FP),I
C	l4+24(FP),H
A$9263237,J;A$8635180,L;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;M ·gcasmFwdFn6514(SB);C 40a,F
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+40(FP)
S(R)
a2:A	32(I),G
C	l5+28(FP),H
D	H,H;C	F,(G)(H);A	I,G;A	Z,F;a3:C	96a,I;C	I,80(G)
C F,r0+40(FP)
S(R)

TEXT ·Fn6478(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,H;C	H,80(F);K$28,G,O;D	O,O;C(J)(O),G;D	H,O;W$4,L,L;C	L,(J)(O);A$9223099,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;A	32(J),L;AE$1,F;k	a0
C	l1+12(FP),F
K$8,F,F;D	F,F;A$2,G;C	G,(L)(F);T	a3;a0:C	68a,O;W$4,O,O;D	O,O;C(L)(O),O;K$16,O,U;D	U,U;C(L)(U),H;K$20,O,I;A	J,F
C	l2+16(FP),G
C	l1+12(FP),J
A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn6502(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a2;a1:
S(R)
a2:A	L,J;a3:C	68a,F;C	F,80(J)
S(R)

TEXT ·Fn6479(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;A F,8a;C G,16a;M ·gcasmFwdFn6480(SB)
A	m+0(FP),I
C	40(I),H;N	H,a2;A	32(I),F
C	l1+12(FP),G
Q	G,a0;K$4,G,I;D	I,I;c(F)(I),I;AN$6,I,a0;D	G,I;C(F)(I),H;K$1,H,H;C	H,(F)(I);a0:
C	l0+8(FP),I
K$16,I,H;D	H,H;C	G,(F)(H)
C	l2+16(FP),G
Q	G,a1;K$4,G,H;D	H,H;c(F)(H),H;AN$6,H,a1;D	G,H;C(F)(H),J;K$1,J,J;C	J,(F)(H);a1:K$20,I,I;D	I,I;C	G,(F)(I)
S(R)
a2:
S(R)

TEXT ·Fn6519(SB),$96-24
E
A m+0(FP),F
C l0+8(FP),G
y l1+16(FP),F0
A	32(F),L;C	80(F),O;C	O,80a;W$80,O,J;C	J,80(F);D	J,U;y	F0,(L)(U);W$64,O,G;C	G,84a;A$64,I;A$8863009,H;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn11088(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a1;C	F,76a;A	L,F;C	84a,G;A$44,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn37989(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;D	F,L;c(J)(L),L;P$44,L;v	EQ,F,Z,L;Q	L,a0;D	L,L;A$46,O;j	O,(J)(L);a0:A	H,F
C	l0+8(FP),G
C	84a,I;C	76a,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn6484(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a2;a1:
S(R)
a2:C	80a,F;C	F,80(J)
S(R)

TEXT ·Fn667(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a6;a0:W$32,H,H;C	H,80(F);N	G,a1;A$333,G;a1:n	56(F),(H,J);C	G,L;l	J,L;w	a5;K	L<<4,H,H;n(H),(H,q);A	Ty0(SB),J;l	J,H;k	a4
A	F,m+0(FP)
C	I,l1+12(FP)
C	G,36a;A(q),H;A$12,G;A	Z,I;M(H)
A	m+0(FP),H
C	40(H),J;N	J,a3;Q	F,a2;A	32(H),G;K$8,F,I;D	I,I;C	Z,(G)(I);D	F,I;C	36a,J;C	J,(G)(I);K$4,F,I;D	I,I
C	l1+12(FP),J
P$0,J;A$332,L;v	NE,J,L,J;C	J,(G)(I);a2:C	80(H),G;K$32,G,G;C	G,80(H)
C F,r0+16(FP)
S(R)
a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;T	a6

TEXT ·Fn6981(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
C l3+24(FP),J
C	80(F),J;W$16,J,L;C	L,80(F);CBNZ	H,a0;A	Z,G;T	a4;a0:
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	J,72a;T	a2;a1:W$1,H,H
C	l0+8(FP),G
C	72a,J;a2:A	H,80a;W$4,J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn6501(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a5;Q	F,a3;C	F,76a;A	32(H),J;C	72a,L;W$4,L,L;D	L,L;C(J)(L),J
C	l1+12(FP),G
A	F,I;A	H,F;A	J,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11572(SB)
A	m+0(FP),F
C	40(F),J;N	J,a5;C	76a,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a5;A	80a,H;l$1,H;k	a1;C	72a,J;A	Z,G;T	a4;a3:A	H,F;C	72a,J;A$-1,G;a4:C	J,80(F);A	G,F
C F,r0+32(FP)
S(R)
a5:A	Z,F
C F,r0+32(FP)
S(R)

TEXT ·Fn7026(SB),$96-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
C l3+24(FP),J
C	80(F),J;W$16,J,L;C	L,80(F);CBZ	H,a0
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
C	J,72a;T	a2;a0:C	J,80(F);A	Z,F
C F,r0+32(FP)
S(R)
a1:W$1,H,H
C	l0+8(FP),G
C	72a,J;a2:A	H,80a;W$4,J,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn6501(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a5;Q	F,a3;C	F,76a;A	F,G;A	H,F;A F,8a;C G,16a;M ·gcasmFwdFn37967(SB);y 24a,F0
A	m+0(FP),F
C	40(F),I;N	I,a5
C	l1+12(FP),G
A F,8a;C G,16a;y F0,24a;M ·gcasmFwdFn11569(SB)
A	m+0(FP),F
C	40(F),I;N	I,a5;C	76a,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;Q	I,a4;T	a5;a3:A	H,F
C	l1+12(FP),G
A	Z,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11567(SB)
A	m+0(FP),F
C	40(F),H;N	H,a5;a4:A	80a,H;l$1,H;k	a1;C	72a,J;T	a0;a5:A	Z,F
C F,r0+32(FP)
S(R)

TEXT ·Fn7064(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:D	L,F;c(J)(F),F;K$8,I,G;D	G,G;P$1,F;A$3,F;A$2,I;v	EQ,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7065(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:D	L,F;c(J)(F),F;K$8,I,G;D	G,G;P$2,F;A$3,F;A$2,I;v	EQ,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7109(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$4,L,F;D	F,F;c(J)(F),F;K$8,I,G;D	G,G;P$0,F;A$2,F;A$3,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7116(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$4,L,F;D	F,F;C(J)(F),F;u$2,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7130(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$4,L,F;D	F,F;C(J)(F),F;u$32,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7132(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$4,L,F;D	F,F;C(J)(F),F;K$8,I,G;D	G,G;u$1,F,F;z$2,F,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7133(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$4,L,F;D	F,F;C(J)(F),F;u$4,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7137(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$4,L,F;D	F,F;C(J)(F),F;u$16,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7149(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$16,L,F;D	F,F;C(J)(F),F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7158(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$12,L,F;D	F,F;C(J)(F),F;K$8,I,G;D	G,G;u$1,F,F;z$2,F,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7159(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$12,L,F;D	F,F;C(J)(F),F;u$4,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7160(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$12,L,F;D	F,F;C(J)(F),F;u$2,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7161(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$12,L,F;D	F,F;C(J)(F),F;u$32,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7180(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$16,L,F;D	F,F;C(J)(F),F;u$4,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7201(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$16,L,F;D	F,F;C(J)(F),F;K$8,I,G;D	G,G;u$1,F,F;z$2,F,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7202(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$16,L,F;D	F,F;C(J)(F),F;u$2,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7204(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$16,L,F;D	F,F;C(J)(F),F;u$32,F,F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7248(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:D	L,F;C(J)(F),F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7249(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:D	L,F;C(J)(F),F;K$8,I,G;D	G,G;P$0,F;A$2,F;A$3,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7288(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$76,L,F;D	F,F;c(J)(F),F;K$8,I,G;D	G,G;P$1,F;A$3,F;A$2,I;v	EQ,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7289(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$76,L,F;D	F,F;c(J)(F),F;K$8,I,G;D	G,G;P$2,F;A$3,F;A$2,I;v	EQ,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7314(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;N	L,a1;A	·_consts+344(SB),L;C(J)(L),L;Q	L,a0;K$16,L,L;D	L,L;C(J)(L),L;A	·_consts+352(SB),O;C(J)(O),J;P	L,J;t	a2;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a1:K$348,L,F;D	F,F;C(J)(F),F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G);a2:
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn7335(SB),$112-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),Y;K$16,G,g;D	g,g;C(Y)(g),g;W$16,g,g;D	g,g;C(Y)(g),g;N	g,a1;A	·_consts+344(SB),J;C(Y)(J),J;Q	J,a0;K$16,J,J;D	J,J;C(Y)(J),J;A	·_consts+352(SB),L;C(Y)(L),L;P	J,L;t	a3;a0:A	Z,G;A$8521472,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a2
S(R)
a1:K$24,g,X;D	X,X;C(Y)(X),H;K$20,g,g;D	g,g;C(Y)(g),U;A	Z,J;A	Z,L;A$64,O;A F,8a;V(G,I),16a;V(H,J),24a;V(L,O),32a;C U,40a;M ·gcasmFwdFn7073(SB)
A	m+0(FP),Y
C	40(Y),Y;Q	Y,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn7493(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;Q	H,a0;A	Z,G;A$8989971,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a1;A	Z,F
C F,r0+24(FP)
S(R)
a0:
C	I,l1+12(FP)
A F,8a;M ·gcasmFwdFn11443(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;C	F,68a;A	F,I;A	G,F;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn13459(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:A	32(I),G
C	l1+12(FP),I
D	I,I;C(G)(I),H;D	H,J;C(G)(J),L;K$1,L,L;C	L,(G)(J);C	68a,F;K$64,F,J;D	J,J;A$23378320,L;C	L,(G)(J);K$56,F,J;D	J,J;A$776,L;C	L,(G)(J);K$48,F,J;D	J,J;C	H,(G)(J);C(G)(I),I;K$80,F,H;D	H,H;W$72,I,I;C	I,(G)(H)
C F,r0+24(FP)
S(R)

TEXT ·Fn7585(SB),$80-8
E
A m+0(FP),F
A	32(F),I;A	·_consts+360(SB),H;C	Z,(I)(H);A	·_consts+368(SB),H;C	Z,(I)(H);A	·_consts+376(SB),H;C	Z,(I)(H);A	·_consts+384(SB),H;C(I)(H),G;Q	G,a0;A F,8a;C G,16a;M ·gcasmFwdFn13313(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),L;A	·_consts+384(SB),O;C(L)(O),L;T	a1;a0:A F,8a;M ·gcasmFwdFn11440(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a2;A	32(G),L;A	·_consts+384(SB),O;C	F,(L)(O);A	F,L;A	G,F;a1:A	L,G;A	Z,I;A$501,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn13253(SB)
A	m+0(FP),L
C	40(L),L;Q	L,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn7686(SB),$64-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;Q	I,a2;K$8,G,L;D	L,L;C(J)(L),J;N	J,a0;A	Z,H;T	a5;a0:
C	G,l0+8(FP)
A	J,G;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;Q	F,a1;A	Z,H;T	a5;a1:
A	m+0(FP),F
A	32(F),J
C	l0+8(FP),G
C	l2+16(FP),H
a2:Q	H,a7;K$36,G,L;D	L,L;C(J)(L),L;N	L,a4;A	Z,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn15433(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a6;N	F,a3;A	Z,H;T	a5;a3:A	32(H),J;A	F,L;A	H,F
C	l2+16(FP),H
a4:K$8,L,L;D	L,L;C(J)(L),G;A	H,I;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;P$0,F;AH	EQ,H;a5:A	H,F
C F,r0+24(FP)
S(R)
a6:A	Z,F
C F,r0+24(FP)
S(R)
a7:A$1,F
C F,r0+24(FP)
S(R)

TEXT ·Fn7688(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;Q	G,a0
A	F,m+0(FP)
C	I,l1+12(FP)
C	H,l2+16(FP)
A	32(F),J;T	a2;a0:A	Z,F
C F,r0+24(FP)
S(R)
a1:A	L,G;a2:K$8,G,L;D	L,L;C(J)(L),L;Q	L,a6;C	G,68a;A	L,G;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F
A	m+0(FP),H
A	32(H),J;Q	F,a3;A	H,F;C	68a,G
C	l1+12(FP),I
C	l2+16(FP),H
T	a6;a3:C	68a,F;K$36,F,L;D	L,L;C(J)(L),L
C	l2+16(FP),G
Q	G,a4;N	L,a5;a4:z	L,G,L;Q	L,a7;A	F,G
C	l1+12(FP),I
C	l2+16(FP),H
A	m+0(FP),F
T	a6;a5:K$8,L,L;D	L,L;C(J)(L),J;A	H,F;A	G,I;A	J,G;A F,8a;V(G,I),16a;M ·Fn37990(SB);C 24a,F;Q	F,a8
A	m+0(FP),F
A	32(F),J;C	68a,G
C	l1+12(FP),I
C	l2+16(FP),H
a6:K$24,G,L;D	L,L;C(J)(L),L;N	L,a1;T	a0;a7:
C F,r0+24(FP)
S(R)
a8:C	68a,F
C F,r0+24(FP)
S(R)

TEXT ·Fn7703(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),G;C	G,48a;W$32,G,G;C	G,52a;C	G,80(F);A F,8a;M ·gcasmFwdFn9005(SB)
A	m+0(FP),F
C	40(F),G;N	G,a0;A	32(F),H;C	48a,J;W$12,J,L;D	L,L;A$9066992,O;C	O,(H)(L);W$16,J,L;D	L,L;A$8493721,O;C	O,(H)(L);W$16,J,I;A$2,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn9007(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A	32(F),H;C	48a,J;W$28,J,J;D	J,J;A$9066992,L;C	L,(H)(J);C	52a,I;D	I,J;A$8654724,L;C	L,(H)(J);A$2,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn9007(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A F,8a;M ·gcasmFwdFn9008(SB)
A	m+0(FP),F
C	40(F),G;N	G,a0
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn11006(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:
S(R)
a1:C	48a,F;C	F,80(I)
S(R)

TEXT ·Fn7735(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,76a;W$16,L,H;C	H,80(F);A	·_consts+392(SB),O;c(J)(O),O;K$8,I,U;D	U,U;W$1,L,Y;D	Y,Y;A	Y,80a;K$28,G,g;D	g,g;D	H,X;W$1,L,L;P$0,O;A$3,O;A$2,d;v	NE,O,d,O;C	O,(J)(U);A$1,O;j	O,(J)(Y);C(J)(g),G;C	L,(J)(X);A$9136266,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;N	F,a0;A	32(J),F;A	80a,G;c(F)(G),G;A	·_consts+392(SB),I;j	G,(F)(I);a0:C	76a,F;C	F,80(J)
S(R)
a1:
S(R)

TEXT ·Fn7746(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,J;D	J,J;C(H)(J),J;N	J,a1;K$16,G,F;D	F,F;C(H)(F),F;K$528,F,G;D	G,G;C(H)(G),G;K$532,F,J;D	J,J;C(H)(J),J;K$536,F,F;D	F,F;C(H)(F),F;K$8,I,L;D	L,L;C	F,(H)(L);K$4,I,L;D	L,L;C	J,(H)(L);D	I,I;C	G,(H)(I);AO$65280,F;t	a0;D	G,F;C(H)(F),G;K$1,G,G;C	G,(H)(F);a0:
S(R)
a1:
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a2
S(R)
a2:
S(R)

TEXT ·Fn7747(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,J;D	J,J;C(H)(J),J;N	J,a1;K$16,G,F;D	F,F;C(H)(F),F;K$544,F,G;D	G,G;C(H)(G),G;K$548,F,J;D	J,J;C(H)(J),J;K$552,F,F;D	F,F;C(H)(F),F;K$8,I,L;D	L,L;C	F,(H)(L);K$4,I,L;D	L,L;C	J,(H)(L);D	I,I;C	G,(H)(I);AO$65280,F;t	a0;D	G,F;C(H)(F),G;K$1,G,G;C	G,(H)(F);a0:
S(R)
a1:
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a2
S(R)
a2:
S(R)

TEXT ·Fn7748(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,J;D	J,J;C(H)(J),J;N	J,a1;K$16,G,F;D	F,F;C(H)(F),F;K$560,F,G;D	G,G;C(H)(G),G;K$564,F,J;D	J,J;C(H)(J),J;K$568,F,F;D	F,F;C(H)(F),F;K$8,I,L;D	L,L;C	F,(H)(L);K$4,I,L;D	L,L;C	J,(H)(L);D	I,I;C	G,(H)(I);AO$65280,F;t	a0;D	G,F;C(H)(F),G;K$1,G,G;C	G,(H)(F);a0:
S(R)
a1:
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a2
S(R)
a2:
S(R)

TEXT ·Fn7749(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,J;D	J,J;C(H)(J),J;N	J,a1;K$16,G,F;D	F,F;C(H)(F),F;K$576,F,G;D	G,G;C(H)(G),G;K$580,F,J;D	J,J;C(H)(J),J;K$584,F,F;D	F,F;C(H)(F),F;K$8,I,L;D	L,L;C	F,(H)(L);K$4,I,L;D	L,L;C	J,(H)(L);D	I,I;C	G,(H)(I);AO$65280,F;t	a0;D	G,F;C(H)(F),G;K$1,G,G;C	G,(H)(F);a0:
S(R)
a1:
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a2
S(R)
a2:
S(R)

TEXT ·Fn7752(SB),$48-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,J;D	J,J;C(H)(J),J;N	J,a1;K$16,G,F;D	F,F;C(H)(F),F;K$480,F,G;D	G,G;C(H)(G),G;K$484,F,J;D	J,J;C(H)(J),J;K$488,F,F;D	F,F;C(H)(F),F;K$8,I,L;D	L,L;C	F,(H)(L);K$4,I,L;D	L,L;C	J,(H)(L);D	I,I;C	G,(H)(I);AO$65280,F;t	a0;D	G,F;C(H)(F),G;K$1,G,G;C	G,(H)(F);a0:
S(R)
a1:
A	F,m+0(FP)
A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a2
S(R)
a2:
S(R)

TEXT ·Fn7816(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	J,64a;W$16,J,J;C	J,68a;C	J,80(F);A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn7817(SB);A 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),J
C	l2+16(FP),G
K$56,G,L;D	L,L;C(J)(L),L;N	L,a3;A$2147483648,L;W	L,F,L;A$4294967297,O;Aq	O,L;Aa	a0
C	l1+12(FP),G
D	G,G;C	F,(J)(G);T	a3;a0:C	68a,L;D	L,O;A$8482089,U;C	U,(J)(O);A	H,F;A$8635152,I;A	L,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn7818(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a2;a1:
S(R)
a2:A	J,H;a3:C	64a,F;C	F,80(H)
S(R)

TEXT ·Fn783(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;D	G,H;C(I)(H),G;C	G,44a;K$8,G,H;D	H,H;C(I)(H),H;Q	H,a0;K$4,H,J;D	J,J;c(I)(J),J;AN$6,J,a0;D	H,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;k	a0;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I;C	44a,G;a0:K$32,G,H;D	H,H;c(I)(H),I;P$1,I;t	a1;A	H,48a;K$24,G,G;A F,8a;C G,16a;M ·gcasmFwdFn13803(SB)
A	m+0(FP),F
C	40(F),I;N	I,a2;A	32(F),I;A	48a,H;C	Z,(I)(H);C	44a,G;a1:A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a3;a2:
S(R)
a3:
S(R)

TEXT ·Fn7851(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C	80(F),J;C	J,64a;W$16,J,J;C	J,68a;C	J,80(F);A	H,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn7817(SB);A 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),J
C	l2+16(FP),G
K$56,G,L;D	L,L;C(J)(L),L;N	L,a3;l$65536,F;w	a0;AF$8,F,$24,G;z	F<<8,G,F
C	l1+12(FP),G
D	G,G;AI	F,(J)(G);T	a3;a0:C	68a,L;D	L,O;A$8668030,U;C	U,(J)(O);A	H,F;A$8635152,I;A	L,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn7818(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a2;a1:
S(R)
a2:A	J,H;a3:C	64a,F;C	F,80(H)
S(R)

TEXT ·Fn786(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$24,L,O;D	O,O;C(J)(O),O;Q	O,a2;W$20,L,L;D	L,L;C(J)(L),L;K$8,L,O;D	O,O;c(J)(O),O;Q	O,a2;D	L,F;C(J)(F),F;N	F,a0;A	Z,F;T	a1;a0:K$144,F,F;D	F,F;AC(J)(F),F;a1:K$8,I,G;D	G,G;A$4,H;C	H,(J)(G);D	I,G;C	F,F;A	F,(J)(G)
S(R)
a2:A	Z,G;A$9048336,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn802(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
C	80(F),G;C	G,48a;W$32,G,G;C	G,52a;C	G,80(F);A F,8a;M ·gcasmFwdFn9005(SB)
A	m+0(FP),F
C	40(F),G;N	G,a0;A	32(F),H;C	48a,J;W$12,J,L;D	L,L;A$9066992,O;C	O,(H)(L);W$16,J,L;D	L,L;A$8467095,O;C	O,(H)(L);W$16,J,I;A$2,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn9007(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A	32(F),H;C	48a,J;W$28,J,J;D	J,J;A$24559936,L;C	L,(H)(J);C	52a,I;D	I,J;A$8405158,L;C	L,(H)(J);A$2,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn9007(SB)
A	m+0(FP),F
C	40(F),H;N	H,a0;A F,8a;M ·gcasmFwdFn9008(SB)
A	m+0(FP),F
C	40(F),G;N	G,a0
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn11006(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a1;a0:
S(R)
a1:C	48a,F;C	F,80(I)
S(R)

TEXT ·Fn8043(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,H;C	H,80(F);K$28,G,O;D	O,O;C(J)(O),G;W$12,L,O;D	O,O;W$8,L,U;C	U,(J)(O);D	H,O;W$4,L,L;C	L,(J)(O);A$8391203,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;AE$1,F;t	a2;A	32(J),L
C	l0+8(FP),O
K$16,O,O;D	O,O;C(L)(O),I;C	68a,O;W$4,O,U;D	U,U;C(L)(U),H;W$8,O,O;D	O,O;C(L)(O),L;A	J,F;A	Z,G;A	L,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn8044(SB)
A	m+0(FP),L
C	40(L),O;Q	O,a1;a0:
S(R)
a1:A	L,J;a2:C	68a,F;C	F,80(J)
S(R)

TEXT ·Fn8067(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,76a;W$16,L,H;C	H,80(F);W$4,L,O;D	O,O;A	O,80a;C	Z,(J)(O);K$28,G,O;D	O,O;C(J)(O),G;D	H,O;W$4,L,L;C	L,(J)(O);A$8391991,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;AE$1,F;t	a2;A	32(J),O
C	l0+8(FP),U
K$16,U,U;D	U,U;C(O)(U),U;A	80a,Y;C(O)(Y),L;W$56,U,I;A	J,F
C	l1+12(FP),G
A$8465830,H;A$6,J;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn8065(SB)
A	m+0(FP),O
C	40(O),U;Q	U,a1;a0:
S(R)
a1:A	O,J;a2:C	76a,F;C	F,80(J)
S(R)

TEXT ·Fn8068(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,76a;W$16,L,H;C	H,80(F);W$4,L,O;D	O,O;A	O,80a;C	Z,(J)(O);K$28,G,O;D	O,O;C(J)(O),G;D	H,O;W$4,L,L;C	L,(J)(O);A$8391991,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;AE$1,F;t	a2;A	32(J),O
C	l0+8(FP),U
K$16,U,U;D	U,U;C(O)(U),U;A	80a,Y;C(O)(Y),L;W$56,U,I;A	J,F
C	l1+12(FP),G
A$8465795,H;A$6,J;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn8065(SB)
A	m+0(FP),O
C	40(O),U;Q	U,a1;a0:
S(R)
a1:A	O,J;a2:C	76a,F;C	F,80(J)
S(R)

TEXT ·Fn8077(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),I;K$28,G,H;D	H,H;C(I)(H),H;Q	H,a0;A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;N	G,a5
S(R)
a0:K$16,G,H;D	H,H;C(I)(H),I;C	I,64a;W$56,I,G;C	G,68a;A F,8a;C G,16a;M ·gcasmFwdFn8039(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a5;A	32(I),H;D	F,J;C	64a,L;W$36,L,L;D	L,L;C(H)(L),L;C(H)(J),G;AE$1,L;t	a4;A	·_consts+400(SB),J;C(H)(J),J;AP$2,L,L;K	L<<1,L,L;K	J,L,J;K$20,G,L;D	L,L;K$8,G,O;D	O,O;c(H)(O),O;K$4,J,J;C(H)(L),L;AJ$2,O,a2;Q	L,a1;K$16,G,O;D	O,O;C(H)(O),O;K$8,O,O;A	Z,F;T	ac;a1:D	J,J;C	Z,(H)(J);T	a6;a2:Q	L,a3;K$16,G,O;D	O,O;C(H)(O),O;K$8,O,O;A	Z,F;T	a8;a3:D	J,J;C	Z,(H)(J);T	a6;a4:A	I,F;C	68a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn8050(SB)
A	m+0(FP),H
C	40(H),H;N	H,a5
S(R)
a5:
S(R)
a6:A	I,F;A	G,I;C	68a,G;A F,8a;V(G,I),16a;M ·gcasmFwdFn8051(SB);C 24a,F
A	m+0(FP),H
C	40(H),H;N	H,a5
S(R)
a7:K$32,O,O;A	U,F;a8:D	O,U;c(H)(U),U;N	U,a9;K$1,F,U;P	U,L;k	a7;T	aa;a9:D	J,J;C	F,(H)(J);T	a6;aa:A	L,F;T	a9;ab:K$16,O,O;A	U,F;ac:D	O,U;c(H)(U),U;N	U,a9;K$1,F,U;P	U,L;k	ab;T	aa

TEXT ·Fn8100(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;W$36,G,H;D	H,H;C(I)(H),H;AE$1,H;t	a3;A	·_consts+400(SB),J;C(I)(J),J;AP$2,H,L;K	L<<1,L,L;K	L,J,J;D	J,O;C(I)(O),U;W$1,U,Y;AE$3,Y;AK	a0;K$10,U,U;D	U,U;c(I)(U),Y;P$255,Y;t	a0;W$1,Y,Y;j	Y,(I)(U);a0:C	Z,(I)(O);K$8,J,J;D	J,J;C(I)(J),J;P	H,J;t	a1;C	H,48a;C	L,52a;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn13277(SB)
A	m+0(FP),F
A	32(F),I
C	l0+8(FP),G
C	48a,H;C	52a,L;a1:A	·_consts+408(SB),J;C(I)(J),O;W$1,O,O;P	O,H;k	a3;Q	H,a2;A	·_consts+400(SB),O;C(I)(O),O;K	L,O,L;W$12,L,L;T	a9;a2:A	Z,H;T	a7;a3:W$40,G,H;D	H,H;C(I)(H),H;Q	H,a4;K$4,H,J;D	J,J;c(I)(J),J;AN$6,J,a4;D	H,J;C(I)(J),L;W$1,L,O;C	O,(I)(J);P$1,L;k	a4;A	H,G;A F,8a;C G,16a;M ·gcasmFwdFn13315(SB)
A	m+0(FP),F
C	40(F),I;N	I,a5
C	l0+8(FP),G
a4:A F,8a;C G,16a;M ·gcasmFwdFn13600(SB)
A	m+0(FP),F
C	40(F),I;N	I,a5
C	l0+8(FP),I
W$56,I,G;A F,8a;C G,16a;M ·gcasmFwdFn13803(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a6;a5:
S(R)
a6:
S(R)
a7:C	H,(I)(J);T	a3;a8:W$1,H,H;W$12,L,L;a9:D	L,O;C(I)(O),O;N	O,a7;P$1,H;k	a8;A	Z,H;T	a7

TEXT ·Fn8102(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$48,G,H;D	H,H;C(I)(H),I;C	I,72a;W$56,I,G;C	G,68a;A F,8a;C G,16a;M ·gcasmFwdFn8039(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),H;D	F,J;C	72a,L;W$36,L,L;D	L,L;C(H)(L),O;C(H)(J),G;AE$1,O;k	a0;C	G,76a;A	L,80a;A	I,F;C	68a,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn8050(SB)
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),H;A	80a,G;C(H)(G),O;C	76a,G;a0:A	·_consts+400(SB),I;C(H)(I),I;K$20,G,J;D	J,J;AP$2,O,L;K	L<<1,L,L;K	I,L,I;K$4,I,I;D	I,I;K$8,G,L;D	L,L;C(H)(J),J;C(H)(I),I;C(H)(L),L;AN$2,L,a1;P	J,I;w	a7;K$16,G,O;D	O,O;C(H)(O),O;K	I<<5,O,O;K$8,O,O;T	ab;a1:P	J,I;w	a2;K$16,G,O;D	O,O;C(H)(O),O;K	I<<4,O,O;K$8,O,O;T	a6;a2:A$3,F;T	a4;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:P$3,F;CSETM	EQ,F
C F,r0+16(FP)
S(R)
a5:K$16,O,O;a6:D	O,U;c(H)(U),U;N	U,a7;K$1,I,I;P	I,J;k	a5;A$3,F;T	a4;a7:P	J,I;A$3,J;A$2,O;v	HS,J,O,J;AJ$2,L,a8;A	J,F;T	a4;a8:AW	a9;A	J,F;T	a4;a9:K$16,G,G;D	G,G;C(H)(G),G;K	I<<5,G,G;K$24,G,G;D	G,G;C(H)(G),G;P$0,G;A$1,G;v	NE,G,O,F;T	a4;aa:K$32,O,O;ab:D	O,U;c(H)(U),U;N	U,a7;K$1,I,I;P	I,J;k	aa;A$3,F;T	a4

TEXT ·Fn8151(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,76a;W$16,L,H;C	H,80(F);K$16,G,O;D	O,O;A	·_consts+416(SB),U;C(J)(U),U;W$4,L,Y;D	Y,Y;A	Y,80a;K$28,G,g;D	g,g;D	H,X;W$4,L,L;C(J)(O),O;C	O,72a;C	U,(J)(Y);C(J)(g),G;C	L,(J)(X);A$9320220,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;AE$1,F;t	a0;A	32(J),F;A	80a,G;C(F)(G),G;C	72a,I;A$4136,H;W	H,I,I;D	I,I;C	G,(F)(I);a0:C	76a,F;C	F,80(J)
S(R)
a1:
S(R)

TEXT ·Fn8152(SB),$96-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,76a;W$16,L,H;C	H,80(F);K$16,G,O;D	O,O;A	·_consts+424(SB),U;C(J)(U),U;W$4,L,Y;D	Y,Y;A	Y,80a;K$28,G,g;D	g,g;D	H,X;W$4,L,L;C(J)(O),O;C	O,72a;C	U,(J)(Y);C(J)(g),G;C	L,(J)(X);A$9320220,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a1;AE$1,F;t	a0;A	32(J),F;A	80a,G;C(F)(G),G;C	72a,I;A$4132,H;W	H,I,I;D	I,I;C	G,(F)(I);a0:C	76a,F;C	F,80(J)
S(R)
a1:
S(R)

TEXT ·Fn8160(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,H;C	H,80(F);K$16,G,O;D	O,O;K$28,G,U;D	U,U;C(J)(U),G;D	H,U;W$8,L,L;C(J)(O),O;C	O,64a;C	L,(J)(U);A$8805266,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;AE$1,F;t	a0;A	32(J),F;C	64a,G;A$4144,I;W	I,G,G;C	68a,I;W$8,I,H;D	H,H;A(F)(H),H;D	G,G;A(F)(G),L;u$32752,H,H;u$-32753,L,L;z	L,H,H;A	H,(F)(G);T	a1;a0:C	68a,I;a1:C	I,80(J)
S(R)
a2:
S(R)

TEXT ·Fn8204(SB),$96-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;A	H,72a;C(I)(H),H;K$16,G,J;D	J,J;C(I)(J),I;Ar	I,I;AF$30,I,$1,I;W	I,H,I;AP$4,I,I;A$4216,H;K	I,H,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,68a;A	32(I),J;A	J,80a;A	F,G;A$116,H;A	I,F;A	Z,I;A F,8a;V(G,I),16a;C H,24a;M Hp19(SB);A	·_consts+416(SB),J;A	80a,L;C(L)(J),J;C	68a,O;K$32,O,U;D	U,U;C	J,(L)(U);A	·_consts+424(SB),J;C(L)(J),J;K$36,O,U;D	U,U;C	J,(L)(U);A$4168,J;K	O,J,G;C	G,64a
A	m+0(FP),F
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),J
C	40(J),L;N	L,a3;A	32(J),G;A	·_consts+432(SB),I;C	68a,H;K	H,I,I;D	I,I;C	Z,(G)(I);A	72a,I;C(G)(I),I;Q	I,a4
C	l0+8(FP),J
K$19,J,L;D	L,L;c(G)(L),L;A$4200,O;K	H,O,H;AJ$1,L,a0;K$216,J,L;D	L,L;C(G)(L),L;N	L,a1;a0:K$32,J,L;T	a2;a1:A	·_consts+40(SB),O;C(G)(O),O;K	L,O,O;D	O,O;C(G)(O),L;a2:D	L,L;C(G)(L),L;D	J,J;c(G)(J),J;K	I<<4,L,O;P$1,J;k	ab;u$3,I,J;N	J,a9;T	a5;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:C	64a,F
C F,r0+16(FP)
S(R)
a5:W$1,I,I;u$268435455,I,I;P$3,I;w	a7;T	a4;a6:K$64,H,H;A	I,L;a7:K$8,L,I;D	I,I;A(G)(I),I;K$8,H,J;D	J,J;A	I,(G)(J);D	L,I;A(G)(I),I;D	H,J;A	I,(G)(J);K$24,L,I;D	I,I;A(G)(I),I;K$24,H,J;D	J,J;A	I,(G)(J);K$16,L,I;D	I,I;A(G)(I),I;K$16,H,J;D	J,J;A	I,(G)(J);K$40,L,I;D	I,I;A(G)(I),I;K$40,H,J;D	J,J;A	I,(G)(J);K$32,L,I;D	I,I;A(G)(I),I;K$32,H,J;D	J,J;A	I,(G)(J);K$48,L,I;D	I,I;A(G)(I),I;K$48,H,J;D	J,J;A	I,(G)(J);K$56,L,I;D	I,I;A(G)(I),I;K$56,H,J;D	J,J;A	I,(G)(J);K$64,L,I;P	I,O;k	a6;T	a4;a8:W$1,J,J;a9:K$8,L,U;D	U,U;A(G)(U),U;K$8,H,Y;D	Y,Y;A	U,(G)(Y);D	L,U;A(G)(U),U;D	H,Y;A	U,(G)(Y);K$16,H,H;K$16,L,L;P$1,J;k	a8;T	a5;aa:K$16,H,H;A	I,L;ab:K$4,L,I;D	I,I;C(G)(I),I;D	L,J;C(G)(J),J;K$8,L,U;D	U,U;C(G)(U),U;K$8,H,Y;D	Y,Y;C	U,(G)(Y);K$4,H,Y;D	Y,Y;C	I,(G)(Y);D	H,I;C	J,(G)(I);AO$65280,U;t	ac;D	J,I;C(G)(I),J;K$1,J,J;C	J,(G)(I);ac:K$12,L,I;D	I,I;C(G)(I),I;K$12,H,J;D	J,J;C	I,(G)(J);K$16,L,I;P	I,O;k	aa;T	a4

TEXT ·Fn8270(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;C	80(F),L;C	L,68a;W$16,L,H;C	H,80(F);K$28,G,O;D	O,O;C(J)(O),G;W$12,L,O;D	O,O;W$8,L,U;C	U,(J)(O);D	H,O;W$4,L,L;C	L,(J)(O);A$8391203,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn11538(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a0;AE$1,F;t	a1;A	32(J),L
C	l0+8(FP),O
K$16,O,O;D	O,O;C(L)(O),O;C	68a,U;W$4,U,Y;D	Y,Y;C(L)(Y),I;W$8,U,U;D	U,U;C(L)(U),H;W$32,O,G;A	J,F;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn8271(SB)
A	m+0(FP),J
C	40(J),L;Q	L,a1;a0:
S(R)
a1:C	68a,F;C	F,80(J)
S(R)

TEXT ·Fn8329(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;Q	H,a0;A	Z,G;A$8989971,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a1;A	Z,F
C F,r0+24(FP)
S(R)
a0:
C	G,l0+8(FP)
C	I,l1+12(FP)
A F,8a;M ·gcasmFwdFn11444(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;C	F,68a;A	F,I;A	G,F;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn13459(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:A	32(I),G
C	l1+12(FP),I
D	I,I;C(G)(I),I;D	I,H;C(G)(H),J;K$1,J,J;C	J,(G)(H);C	68a,F;K$80,F,H;D	H,H
C	l0+8(FP),J
C	J,(G)(H);K$64,F,H;D	H,H;A$23407904,J;C	J,(G)(H);K$96,F,H;D	H,H;C	Z,(G)(H);K$56,F,H;D	H,H;A$776,J;C	J,(G)(H);K$48,F,H;D	H,H;C	I,(G)(H)
C F,r0+24(FP)
S(R)

TEXT ·Fn8334(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;Q	H,a0;A	Z,G;A$8989971,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a1;A	Z,F
C F,r0+24(FP)
S(R)
a0:
C	G,l0+8(FP)
C	I,l1+12(FP)
A F,8a;M ·gcasmFwdFn11444(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;N	I,a1;C	F,68a;A	F,I;A	G,F;A	I,G;A F,8a;C G,16a;M ·gcasmFwdFn13459(SB)
A	m+0(FP),I
C	40(I),H;Q	H,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:A	32(I),G
C	l1+12(FP),I
D	I,I;C(G)(I),I;D	I,H;C(G)(H),J;K$1,J,J;C	J,(G)(H);C	68a,F;K$80,F,H;D	H,H
C	l0+8(FP),J
C	J,(G)(H);K$64,F,H;D	H,H;A$23408800,J;C	J,(G)(H);K$96,F,H;D	H,H;C	Z,(G)(H);K$56,F,H;D	H,H;A$776,J;C	J,(G)(H);K$48,F,H;D	H,H;C	I,(G)(H)
C F,r0+24(FP)
S(R)

TEXT ·Fn8343(SB),$80-12
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;K$48,G,L;D	L,L;C(J)(L),L;W$16,L,L;D	L,L;C(J)(L),L;K$20,L,O;D	O,O;C(J)(O),O;AJ$0,O,a0;A$9477748,G;T	a1;a0:AJ$1,O,a2;A$9478948,G;a1:A	·_consts+440(SB),L;C(J)(L),J;A	G,I;A	Z,H;A	J,G;A F,8a;V(G,I),16a;A H,24a;M ·gcasmFwdFn11970(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3
S(R)
a2:
C	G,l0+8(FP)
K$48,G,H;A	L,G;A	Z,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn8297(SB);C 32a,F
A	m+0(FP),F
C	40(F),J;N	J,a3
C	l0+8(FP),G
A F,8a;C G,16a;M ·gcasmFwdFn13434(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn839(SB),$112-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
A	32(F),O;A	·_consts+8(SB),U;A(O)(U),Y;CBNZ	Y,a0;P$0,H;A$16384,Y;v	NE,H,Y,Y;D	Y,Y;A	Y,(O)(U);a0:
A	F,m+0(FP)
A	·_consts+16(SB),U;A$1,Y;j	Y,(O)(U);A	J,L;A	H,J;A$445,H;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn10974(SB);C 40a,F
A	m+0(FP),O
C	40(O),U;N	U,a1;Q	F,a3;C	F,100a;A	O,F;A$1,G;A$136,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11470(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),J;K$36,F,L;D	L,L;A$435,O;C	O,(J)(L);K$32,F,L;D	L,L;A$436,O;C	O,(J)(L);C	100a,G;A	F,I;A	H,F;A F,8a;V(G,I),16a;M ·gcasmFwdFn10979(SB)
A	m+0(FP),H
C	40(H),H;Q	H,a2;a1:A	Z,F
C F,r0+24(FP)
S(R)
a2:C	100a,F;a3:
C F,r0+24(FP)
S(R)

TEXT ·Fn840(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),L;A	·_consts+24(SB),O;C(L)(O),O;N	O,a0;A	Z,L;T	a1;a0:A	·_consts+32(SB),O;C(L)(O),L;a1:P$0,L;AU	a7
A	F,m+0(FP)
C	G,l0+8(FP)
C	I,l1+12(FP)
A$8738873,H;A$23,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn10981(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a5;Q	F,a2;A$-1,F;T	a8;a2:A	L,F
C	l0+8(FP),G
C	l1+12(FP),I
A$8663255,H;A$12,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn10981(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a5;Q	F,a3;A$-1,F;T	a8;a3:A	L,F
C	l0+8(FP),G
C	l1+12(FP),I
A$8663328,H;A$17,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn10981(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a5;Q	F,a4;A$-1,F;T	a8;a4:A	L,F
C	l0+8(FP),G
C	l1+12(FP),I
A$8658363,H;A$12,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn10981(SB);C 32a,F
A	m+0(FP),L
C	40(L),L;Q	L,a6;a5:A	Z,F
C F,r0+16(FP)
S(R)
a6:Q	F,a7;A$-1,F;T	a8;a7:A	Z,F;a8:
C F,r0+16(FP)
S(R)

TEXT ·Fn8514(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
A	32(F),J;A	·_consts+448(SB),L;C(J)(L),L;N	L,a2;Q	I,a0;K$8,I,L;D	L,L;c(J)(L),L;P$8,L;k	a0;W$16,G,L;D	L,L;c(J)(L),L;AJ$1,L,a1;a0:A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13566(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3
S(R)
a1:D	I,L;C(J)(L),I;W$88,G,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn8470(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a3
S(R)
a2:A	Z,G;A$9035678,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;Q	J,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn859(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$4,G,J;D	J,J;C(H)(J),G;Q	I,a3;C	G,60a;D	G,J;C(H)(J),L;N	L,a0;A$-1,I;T	a1;a0:A	J,64a;A	L,G;A F,8a;C G,16a;M ·gcasmFwdFn15025(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a4;A	32(I),H;A	64a,J;C	Z,(H)(J);C	60a,G;A	F,I
A	m+0(FP),F
a1:C	I,56a;K$4,G,J;D	J,J;C(H)(J),H;Q	H,a2;A	J,64a;A	H,G;A$3,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11207(SB);C 24a,F
A	m+0(FP),F
C	40(F),H;N	H,a4;A	32(F),I;A	64a,H;C	Z,(I)(H);C	60a,G;a2:A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;N	I,a4;C	56a,F
C F,r0+16(FP)
S(R)
a3:A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a5;a4:A	Z,F
C F,r0+16(FP)
S(R)
a5:A$-1,F
C F,r0+16(FP)
S(R)

TEXT ·Fn862(SB),$48-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
C l3+20(FP),J
C	80(F),L;C	96(F),O;W	O,L,O;A	32(F),U;P$65536,O;AG	a0;M Hp1(SB);T	a6;a0:W$32,L,L;C	L,80(F);P$6,I;t	a1;P$11,I;k	a2;a1:K$4,G,L;D	L,L;C(U)(L),L;K$4,L,L;D	L,L;C(U)(L),G;D	G,L;C(U)(L),L;K$32,L,L;D	L,L;C(U)(L),L;n	56(F),(O,U);l	U,L;w	a5;K	L<<4,O,L;n(L),(L,q);A	Ty4(SB),O;l	O,L;k	a4
A	F,m+0(FP)
A(q),L;M(L)
A	m+0(FP),L
C	40(L),O;Q	O,a3;A	Z,F
C F,r0+24(FP)
S(R)
a2:A	F,L;A$-2,F;a3:C	80(L),G;K$32,G,G;C	G,80(L)
C F,r0+24(FP)
S(R)
a4:A	L,F;A	O,G;A	Ty1(SB),I;M	Tsig(SB);a5:M	Tbnd(SB);a6:AD$0;T	a6

TEXT ·Fn871(SB),$80-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
C l3+24(FP),J
j(F),AB;N	I,a0;A$-1,F;T	a2;a0:A	32(F),H;K$8,I,I;D	I,I;C(H)(I),G;N	G,a1;A$-1,F;T	a2;a1:
A	F,m+0(FP)
C	G,68a;A F,8a;C G,16a;M ·gcasmFwdFn14996(SB);C 24a,F;N	F,a3
A	m+0(FP),G
A	32(G),G;C	68a,I;K$4,I,H;D	H,H;C	Z,(G)(H);K$77,I,H;D	H,H;A$1,J;j	J,(G)(H);K$56,I,H;D	H,H;C(G)(H),H;D	I,J;C	H,(G)(J);K$64,I,H;D	H,H;A(G)(H),H;K$12,I,I;D	I,I;A	H,(G)(I);A	Z,F;a2:
C F,r0+32(FP)
S(R)
a3:
A	m+0(FP),F
A	Z,G;A$2,I;A$8892041,H;A	Z,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn10898(SB)
A	m+0(FP),L
C	40(L),L;N	L,a4;A$-1,F
C F,r0+32(FP)
S(R)
a4:A	Z,F
C F,r0+32(FP)
S(R)

TEXT ·Fn8735(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;Q	L,a1;A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a0
S(R)
a0:
S(R)
a1:
C	I,l1+12(FP)
A	·_consts+456(SB),L;C(J)(L),G;A$8827380,I;A$12,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13251(SB);C 32a,F
A	m+0(FP),J
A	32(J),J;N	F,a2;A	Z,F;T	a3;a2:D	F,F;C(J)(F),F;K$20,F,F;D	F,F;A	·_consts+464(SB),G;C(J)(G),G;C(J)(F),F;N	F,a3;A	G,F;a3:Q	F,a5
C	l1+12(FP),G
D	G,I;C	F,(J)(I);K$4,F,I;D	I,I;c(J)(I),I;AJ$6,I,a4;K$8,G,F;D	F,F;A$6,G;C	G,(J)(F)
S(R)
a4:D	F,F;C(J)(F),I;K$1,I,I;C	I,(J)(F);K$8,G,F;D	F,F;A$262,G;C	G,(J)(F)
S(R)
a5:
C	l1+12(FP),F
K$8,F,F;D	F,F;A$2,G;C	G,(J)(F)
S(R)

TEXT ·Fn8893(SB),$48-36
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A l2+16(FP),H
C l3+24(FP),J
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a7;a0:A	32(F),J;W$32,H,H;C	H,80(F);K$8,I,H;D	H,H;C(J)(H),H;K$140,H,L;D	L,L;C	Z,(J)(L);D	H,H;C(J)(H),G;Q	G,a2;K$8,G,H;D	H,H;C(J)(H),H;Q	H,a2;n	56(F),(J,L);l	L,H;w	a6;K	H<<4,J,H;n(H),(H,q);A	Ty2(SB),J;l	J,H;k	a5
A	F,m+0(FP)
A(q),I;M(I)
A	m+0(FP),I
C	40(I),H;N	H,a4;Q	F,a1;A	I,F;A$-1,G;T	a3;a1:A	I,F;a2:A	Z,G;a3:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+32(FP)
S(R)
a4:A	Z,F
C F,r0+32(FP)
S(R)
a5:A	H,F;A	J,G;A	Ty1(SB),I;M	Tsig(SB);a6:M	Tbnd(SB);a7:AD$0;T	a7

TEXT ·Fn9047(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$24,L,O;D	O,O;c(J)(O),O;P$1,O;k	a0;W$16,L,O;D	O,O;C(J)(O),G;Q	G,a0;W$56,L,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn9028(SB)
A	m+0(FP),H
C	40(H),H;N	H,a4;T	a1;a0:W$23,L,L;D	L,L;c(J)(L),L;Q	L,a2;a1:
S(R)
a2:A	·_consts+472(SB),L;C(J)(L),G;A$8667612,I;A	Z,H;A F,8a;V(G,I),16a;A H,24a;M ·gcasmFwdFn11970(SB);C 32a,F
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn9214(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),J;A	·_consts+480(SB),L;C(J)(L),H;A	Z,I;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13505(SB);C 32a,F
A	m+0(FP),J
C	40(J),L;N	L,a2;N	F,a4;A	32(J),L;n	·_consts+488(SB),(O,U);C(L)(O),H;C(L)(U),L;A	J,F
C	l0+8(FP),G
A	Z,I;A	L,J;A F,8a;V(G,I),16a;V(H,J),24a;M ·gcasmFwdFn13506(SB);C 32a,F
A	m+0(FP),L
C	40(L),O;N	O,a2;N	F,a0;A	Z,F;T	a4;a0:A	32(L),G;K$116,F,I;D	I,I;A	I,64a;C(G)(I),H;Q	H,a1;K$20,H,H;D	H,H;C(G)(H),G;Q	G,a1;A	G,F;T	a4;a1:A	L,F;A F,8a;M ·gcasmFwdFn11243(SB);C 16a,F
A	m+0(FP),G
C	40(G),I;Q	I,a3;a2:A	Z,F
C F,r0+16(FP)
S(R)
a3:A	32(G),G;K$24,F,I;D	I,I;C(G)(I),I;A	64a,H;C	I,(G)(H);a4:
C F,r0+16(FP)
S(R)

TEXT ·Fn928(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;D	G,J;K$8,G,L;D	L,L;C(H)(L),O;K$4,G,U;D	U,U;C(H)(U),Y;C(H)(J),G;P	O,Y;k	a0
A	F,m+0(FP)
C	I,l1+12(FP)
A	J,64a;A	L,56a;K	O,O,J;C	J,(H)(U);AP$3,O,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11463(SB);C 24a,F
A	m+0(FP),H
C	40(H),J;N	J,a1;A	32(H),H;A	64a,I;C	F,(H)(I);A	56a,I;C(H)(I),O;A	I,L;A	F,G
C	l1+12(FP),I
a0:K$1,O,F;C	F,(H)(L);K	O<<2,G,F;D	F,F;C	I,(H)(F)
S(R)
a1:
S(R)

TEXT ·Fn935(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
A	32(F),I;K$24,G,H;D	H,H;A	H,64a;C(I)(H),H;K$16,G,J;D	J,J;C(I)(J),I;Ar	I,I;AF$30,I,$1,I;W	I,H,I;AP$4,I,I;K$144,I,G;A F,8a;C G,16a;M ·gcasmFwdFn11462(SB);C 24a,F
A	m+0(FP),I
C	40(I),H;N	H,a3;C	F,60a;K$96,F,G;C	G,56a;A	I,F
C	l0+8(FP),I
A F,8a;V(G,I),16a;M ·Fn13598(SB)
A	m+0(FP),H
C	40(H),J;N	J,a3;A	32(H),G;C	60a,I;K$120,I,H;D	H,H;C	Z,(G)(H);A	64a,H;C(G)(H),H;Q	H,a4
C	l0+8(FP),J
K$19,J,L;D	L,L;c(G)(L),L;AJ$1,L,a0;K$216,J,L;D	L,L;C(G)(L),L;N	L,a1;a0:K$32,J,L;T	a2;a1:A	·_consts+40(SB),O;C(G)(O),O;K	L,O,O;D	O,O;C(G)(O),L;a2:D	L,L;C(G)(L),L;D	J,J;c(G)(J),J;K$128,I,O;K	H<<4,L,U;P$1,J;k	ab;u$3,H,J;N	J,a9;T	a5;a3:A	Z,F
C F,r0+16(FP)
S(R)
a4:K$116,I,H;D	H,H;A$27970192,J;C	J,(G)(H);K$48,I,H;D	H,H;A	Z,(G)(H);K$28,I,H;D	H,H;A	Z,(G)(H);D	I,I;AI	Z,(G)(I);C	56a,F
C F,r0+16(FP)
S(R)
a5:W$1,H,H;u$268435455,H,H;P$3,H;w	a7;T	a4;a6:K$64,O,O;A	H,L;a7:K$8,L,H;D	H,H;A(G)(H),H;K$8,O,J;D	J,J;A	H,(G)(J);D	L,H;A(G)(H),H;D	O,J;A	H,(G)(J);K$24,L,H;D	H,H;A(G)(H),H;K$24,O,J;D	J,J;A	H,(G)(J);K$16,L,H;D	H,H;A(G)(H),H;K$16,O,J;D	J,J;A	H,(G)(J);K$40,L,H;D	H,H;A(G)(H),H;K$40,O,J;D	J,J;A	H,(G)(J);K$32,L,H;D	H,H;A(G)(H),H;K$32,O,J;D	J,J;A	H,(G)(J);K$48,L,H;D	H,H;A(G)(H),H;K$48,O,J;D	J,J;A	H,(G)(J);K$56,L,H;D	H,H;A(G)(H),H;K$56,O,J;D	J,J;A	H,(G)(J);K$64,L,H;P	H,U;k	a6;T	a4;a8:W$1,J,J;a9:K$8,L,Y;D	Y,Y;A(G)(Y),Y;K$8,O,g;D	g,g;A	Y,(G)(g);D	L,Y;A(G)(Y),Y;D	O,g;A	Y,(G)(g);K$16,O,O;K$16,L,L;P$1,J;k	a8;T	a5;aa:K$16,O,O;A	H,L;ab:K$4,L,H;D	H,H;C(G)(H),H;D	L,J;C(G)(J),J;K$8,L,Y;D	Y,Y;C(G)(Y),Y;K$8,O,g;D	g,g;C	Y,(G)(g);K$4,O,g;D	g,g;C	H,(G)(g);D	O,H;C	J,(G)(H);AO$65280,Y;t	ac;D	J,H;C(G)(H),J;K$1,J,J;C	J,(G)(H);ac:K$12,L,H;D	H,H;C(G)(H),H;K$12,O,J;D	J,J;C	H,(G)(J);K$16,L,H;P	H,U;k	aa;T	a4

TEXT ·Fn9368(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),H;K$28,G,J;D	J,J;C(H)(J),J;P$1,J;k	a2;K$56,G,J;D	J,J;c(H)(J),J;K$48,G,G;P$5,J;k	a0;D	G,F;y(H)(F),F0;T	a1;a0:
C	I,l1+12(FP)
A F,8a;C G,16a;M ·gcasmFwdFn13654(SB);y 24a,F0
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),H
C	l1+12(FP),I
a1:K$8,I,F;D	F,F;A$5,G;C	G,(H)(F);D	I,F;y	F0,(H)(F)
S(R)
a2:A$1,G;A	G,I;A F,8a;V(G,I),16a;M ·gcasmFwdFn11502(SB)
A	m+0(FP),F
C	40(F),H;N	H,a3;A$1,G;A	Z,I;A	Z,H;A	Z,J;A	Z,L;A F,8a;V(G,I),16a;V(H,J),24a;C L,32a;M ·gcasmFwdFn11503(SB)
A	m+0(FP),O
C	40(O),O;Q	O,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn945(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a2;K$16,G,L;D	L,L;C(J)(L),L;W$96,L,G;D	G,O;AC(J)(O),O;Q	O,a1;W$32,L,H;D	H,H;AC(J)(H),H;N	H,a0
C	I,l1+12(FP)
C	L,68a;A F,8a;C G,16a;M ·gcasmFwdFn946(SB)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),J
C	l1+12(FP),I
C	68a,L;a0:W$24,L,F;D	F,F;A(J)(F),F;K$8,I,G;D	G,G;A$4,H;C	H,(J)(G);D	I,G;A	F,(J)(G)
S(R)
a1:A	Z,G;A$8641966,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3
S(R)
a2:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn947(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a2;K$16,G,L;D	L,L;C(J)(L),L;W$96,L,G;D	G,O;AC(J)(O),O;Q	O,a1;W$32,L,H;D	H,H;AC(J)(H),H;N	H,a0
C	I,l1+12(FP)
C	L,68a;A F,8a;C G,16a;M ·gcasmFwdFn946(SB)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),J
C	l1+12(FP),I
C	68a,L;a0:W$16,L,F;D	F,F;D(J)(F),F;K$8,I,G;D	G,G;A$4,H;C	H,(J)(G);D	I,G;A	F,(J)(G)
S(R)
a1:A	Z,G;A$8641966,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3
S(R)
a2:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn948(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a2;K$16,G,L;D	L,L;C(J)(L),L;W$96,L,G;D	G,O;AC(J)(O),O;Q	O,a1;W$32,L,H;D	H,H;AC(J)(H),H;N	H,a0
C	I,l1+12(FP)
C	L,68a;A F,8a;C G,16a;M ·gcasmFwdFn946(SB)
A	m+0(FP),I
C	40(I),H;N	H,a3;A	32(I),J
C	l1+12(FP),I
C	68a,L;a0:W$8,L,F;D	F,F;A(J)(F),F;K$8,I,G;D	G,G;A$4,H;C	H,(J)(G);D	I,G;A	F,(J)(G)
S(R)
a1:A	Z,G;A$8641966,I;A	Z,H;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a3
S(R)
a2:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a4;a3:
S(R)
a4:
S(R)

TEXT ·Fn9520(SB),$64-12
E
A m+0(FP),F
C l0+8(FP),G
j(F),AB;A F,8a;C G,16a;M ·gcasmFwdFn13600(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I
C	l0+8(FP),H
W$4,H,H;D	H,H;C(I)(H),J;Q	J,a1;K$8,J,L;D	L,L;C(I)(L),O;W$1,O,U;C	U,(I)(L);P$1,O;k	a1;A	H,48a;K$4,J,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·Fn14434(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I;A	48a,H;C(I)(H),H;K$4,H,H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I;A	48a,H;C(I)(H),H;D	H,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn14746(SB)
A	m+0(FP),F
C	40(F),I;N	I,a0;A	32(F),I;A	48a,H;C(I)(H),G;A F,8a;C G,16a;M ·gcasmFwdFn11415(SB)
A	m+0(FP),I
C	40(I),I;Q	I,a1;a0:
S(R)
a1:
S(R)

TEXT ·Fn9559(SB),$80-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),J;K$28,G,L;D	L,L;C(J)(L),L;N	L,a3;K$16,G,L;D	L,L;C(J)(L),L;W$4,L,O;D	O,O;C(J)(O),O;Q	O,a1;W$8,L,U;D	U,U;C(J)(U),U;K$12,O,O;D	O,O;C(J)(O),O;P	U,O;t	a0;A$9047372,G;T	a2;a0:W$16,L,F;D	F,F;C(J)(F),F;K$12,F,F;D	F,F;C(J)(F),F;K$8,I,G;D	G,G;P$0,F;A$3,F;A$2,I;v	NE,F,I,F;C	F,(J)(G)
S(R)
a1:A$9022647,G;a2:A	G,I;A	Z,H;A	Z,G;A F,8a;V(G,I),16a;C H,24a;M ·gcasmFwdFn13876(SB)
A	m+0(FP),J
C	40(J),J;N	J,a4
S(R)
a3:A F,8a;M ·gcasmFwdFn11501(SB)
A	m+0(FP),G
C	40(G),G;Q	G,a5;a4:
S(R)
a5:
S(R)

TEXT ·Fn9756(SB),$16-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
A	32(F),F;D	G,H;c(F)(H),J;P$1,J;k	a0;K$1,G,G;D	G,G;c(F)(G),G;T	a2;a0:P$2,J;k	a1;K$2,G,J;D	J,J;c(F)(J),J;K$1,G,L;D	L,L;c(F)(L),L;Ac$1,L,$8,L;K	L<<2,L,L;K	J,L,G;T	a2;a1:P$3,J;k	a3;K$3,G,J;D	J,J;c(F)(J),J;K$2,G,L;D	L,L;c(F)(L),L;K$1,G,O;D	O,O;c(F)(O),O;Ac$1,L,$8,L;K	L<<2,L,L;A$100,U;MADDW	U,L,O,L;K	J,L,G;a2:D	I,I;j	G,(F)(I);a3:j	Z,(F)(H)
S(R)

TEXT ·Fn9884(SB),$80-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A$20,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;C	F,68a
A	m+0(FP),I
A	32(I),H;K$16,F,J;D	J,J;C	Z,(H)(J);K$8,F,J;D	J,J;C	Z,(H)(J);K$4,F,J;D	J,J
C	l1+12(FP),L
C	L,(H)(J);K$12,F,J;D	J,J
C	l0+8(FP),L
C	L,(H)(J);AP$2,L,G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;C	68a,J;D	J,L;C	F,(H)(L)
C	l0+8(FP),H
P$0,H;AU	a0;T	a2;a0:A	J,F
C F,r0+16(FP)
S(R)
a1:W$1,H,H;K$4,J,F;a2:C	H,60a;C	F,64a;A	I,F;A$16,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;K$8,F,J;D	J,J;A$7674,L;C	L,(H)(J);K$12,F,J;D	J,J;C	Z,(H)(J);D	F,J;A	Z,(H)(J);C	64a,J;D	J,L;C	F,(H)(L);C	60a,H;P$1,H;k	a1;C	68a,J;T	a0

TEXT ·Fn9886(SB),$80-28
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C l2+16(FP),H
j(F),AB;A$20,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F;C	F,68a
A	m+0(FP),I
A	32(I),H;K$16,F,J;D	J,J;C	Z,(H)(J);K$4,F,J;D	J,J
C	l1+12(FP),L
C	L,(H)(J);K$12,F,J;D	J,J
C	l0+8(FP),L
C	L,(H)(J);AP$2,L,G;A	I,F;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;C	68a,J;D	J,L;C	F,(H)(L)
C	l0+8(FP),L
P$0,L;AU	a0;T	a2;a0:K$8,J,G;D	G,G
C	l2+16(FP),I
C	I,(H)(G);A	J,F
C F,r0+24(FP)
S(R)
a1:W$1,L,L;K$4,J,F;a2:C	L,60a;C	F,64a;A	I,F;A$16,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),H;K$8,F,J;D	J,J;A$7674,L;C	L,(H)(J);K$12,F,J;D	J,J;C	Z,(H)(J);D	F,J;A	Z,(H)(J);C	64a,J;D	J,L;C	F,(H)(L);C	60a,L;P$1,L;k	a1;C	68a,J;T	a0

TEXT ·Fn9915(SB),$64-16
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
j(F),AB;A$8,G;A F,8a;C G,16a;M ·gcasmFwdFn38022(SB);C 24a,F
A	m+0(FP),I
A	32(I),I;K$4,F,H;D	H,H;C	Z,(I)(H);D	F,H
C	l1+12(FP),J
C	J,(I)(H);A	·_consts+504(SB),H;C(I)(H),H;D	H,J;C(I)(J),J
C	l0+8(FP),L
P	J,L;w	a0;K$4,H,G;D	G,G;C(I)(G),G;D	L,H;K	H>>3,G,G;D	G,G;c(I)(G),G;u$7,L,H;A$1,J;AP	H,J,H;u	G,H,G;T	a1;a0:A	Z,G;a1:Q	G,a2;A	·_consts+512(SB),G;K	L<<2,G,G;D	G,G;C(I)(G),H;N	H,a4;C	F,(I)(G)
S(R)
a2:M Hp1(SB);a3:AD$0;T	a3;a4:K$4,H,G;D	G,G;C(I)(G),H;N	H,a4;C	F,(I)(G)
S(R)

TEXT ·Fn9916(SB),$48-20
E
A m+0(FP),F
C l0+8(FP),G
C l1+12(FP),I
C	80(F),H;C	96(F),J;W	J,H,J;P$65536,J;AG	a0;M Hp1(SB);T	a9;a0:A	32(F),J;W$32,H,H;C	H,80(F);A	·_consts+504(SB),H;C(J)(H),H;D	H,L;C(J)(L),L;P	L,G;w	a1;K$4,H,H;D	H,H;C(J)(H),H;D	G,L;K	L>>3,H,H;D	H,H;c(J)(H),H;u$7,G,L;A$1,O;AP	L,O,L;u	H,L,H;T	a2;a1:A	Z,H;a2:N	H,a3;A$2,G;T	a6;a3:A	·_consts+520(SB),H;K	G<<2,H,H;D	H,H;C(J)(H),H;Q	H,a4;n	56(F),(J,L);l	L,H;w	a8;K	H<<4,J,H;n(H),(H,q);A	Ty2(SB),G;l	G,H;k	a7
A	F,m+0(FP)
A(q),H;A	I,G;M(H)
A	m+0(FP),I
C	40(I),H;Q	H,a5;A	Z,F
C F,r0+16(FP)
S(R)
a4:A	F,I;A$2,F;a5:A	F,G;A	I,F;a6:C	80(F),I;K$32,I,I;C	I,80(F);A	G,F
C F,r0+16(FP)
S(R)
a7:A	H,F;A	Ty1(SB),I;M	Tsig(SB);a8:M	Tbnd(SB);a9:AD$0;T	a9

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
TEXT ·Fn25799_jtpc(SB),NOSPLIT|NOFRAME,$0-8
A$·Fn25799(SB),F
A F,ret+0(FP)
S
