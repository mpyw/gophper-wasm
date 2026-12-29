//go:build arm64

#include "textflag.h"
#include "funcdata.h"

#define Hp100 ·gcasmH100
#define Hp12 ·gcasmH12
#define Hp2 ·gcasmH2
#define Hp283 ·gcasmH283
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
#define Ty18 ·gcasmType18
#define Ty19 ·gcasmType19
#define Ty2 ·gcasmType2
#define Ty20 ·gcasmType20
#define Ty21 ·gcasmType21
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
#define J R2
#define K ADD
#define L R5
#define M CALL
#define N CBNZW
#define O R6
#define P R11
#define Q STPW
#define R R10
#define S CMPW
#define T R12
#define U R30
#define V SUB
#define W RET
#define X JMP
#define Y CBZW
#define Z R7
#define c R9
#define d R8
#define f MOVBU
#define g ZR
#define j FMOVD
#define k R13
#define l MOVB
#define n BNE
#define q R26
#define r CMP
#define s LDP
#define t R14
#define u CSEL
#define v AND
#define w BEQ
#define y FADDD
#define z FMULD
#define AA BHS
#define AB LSR
#define AC TBZ
#define AD R27
#define AE HINT
#define AF WORD
#define AG CSET
#define AH ORR
#define AI UBFX
#define AJ BGE
#define AK TBNZ
#define AL MUL
#define AM CMNW
#define AN EOR
#define AO R16
#define AP MOVH
#define AQ MOVHU
#define AR R23
#define AS BHI
#define AT R15
#define AU FCMPD
#define AV FSTPD
#define AW BGT
#define AY LSL
#define AZ FSUBD
#define Aa TSTW
#define Ac BLE
#define Ad R17
#define Af R20
#define Ag BLO
#define Ah FDIVD
#define Aj R22
#define Ak BLS
#define Al UBFIZ
#define Am R19
#define An MADDW
#define Aq R25
#define Ar SCVTFD
#define As MVN
#define At SDIVW
#define Au MULW
#define Av BLT
#define Aw SBFX
#define Ay SCVTFWD
#define Az CBNZ
TEXT ·Fn10022(SB),$144-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C$16,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,112a
C	m+0(FP),F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,84a;K$1,F,H;A	H,104a
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;Y	F,a0;A	84a,I;AM$1,I;w	a0;A	F,100a;C	G,128a;C	F,H;A	104a,G;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	100a,F
C	m+0(FP),J
C	128a,G;a0:A	112a,I;K$4,I,L;D	L,L
A	l1+12(FP),O
A	O,(G)(L);D	I,I;A	F,(G)(I);C	J,F;C$20,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,116a
C	m+0(FP),J
C	32(J),G;K$16,F,I;D	I,I;A	g,(G)(I);K$8,F,I;D	I,I;A	g,(G)(I);K$4,F,I;D	I,I;A	g,(G)(I);K$12,F,I;D	I,I;C$128,L;A	L,(G)(I);C	J,F;C$512,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	116a,I;D	I,L;A	F,(G)(L);C$128,H;X	a2;a1:V$1,L,H;K$4,I,F;a2:A	H,88a;A	F,96a;C	J,F;C$7674,H;C F,8a;A H,16a;M ·gcasmFwdFn9921(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	96a,I;D	I,L;A	F,(G)(L);A	88a,L;S$1,L;n	a1;A	112a,I;K$8,I,I;D	I,I;A	116a,L;A	L,(G)(I)
A	l1+12(FP),I
K$4,I,I;D	I,I;A(G)(I),I;K$20,I,L;D	L,L;A(G)(L),L;A	L,80a;K$8,I,I;D	I,I;A(G)(I),I;D	I,I;A(G)(I),G;A	G,76a;C	J,F;C$1,H;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn38024(SB);A 24a,F;A	80a,G;K$1,G,G
C	m+0(FP),I
C	32(I),L;A	76a,O;Au	O,G,G;Y	G,a3;A	G,108a;A	F,92a;D	G,L;K$4,F,O;D	O,O;C	O,120a;Aa$7,G;AG	NE,G;K	L>>3,G,J;C	I,F;C$1,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn38024(SB);A 24a,F
C	m+0(FP),G
C	32(G),L;C	120a,G;A	F,(L)(G);A	92a,F;A	108a,G;a3:D	F,H;A	G,(L)(H);A	112a,H;K$12,H,J;D	J,J;A	F,(L)(J);C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn10058(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),I;Y	I,a0;C	G,64a;C	g,I;C	g,L;X	a2;a0:K$8,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
W(U)
a1:A	60a,O;K$4,O,O
A	l0+8(FP),H
C	O,I;C	G,L;a2:A	L,56a;A	I,60a;K$8,H,G;D	G,G;A(J)(G),G;K	G,I,G;D	G,G;A(J)(G),G;A	G,52a;K$12,G,G;D	G,G;A(J)(G),G;A	G,48a;K$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	48a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;A	56a,G;K$1,G,G;C	64a,I;A(J)(I),L;S	G,L;AS	a1
A	l0+8(FP),H
X	a0

TEXT ·Fn10145(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;C	·_consts+464(SB),L;f(I)(L),I;AK$0,I,a0;C$2,H;C$9572076,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13870(SB)
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),F;j	g,F0;X	a3;a0:C F,8a;M ·gcasmFwdFn9959(SB);C 16a,F
C	m+0(FP),H
A	40(H),J;Y	J,a2;a1:
W(U)
a2:C	32(H),H;C	·_consts+472(SB),J;C(H)(J),J;V	J,F,J;UCVTFD	J,F0;j	·gcf64_41cdcd6500000000(SB),F1;Ah	F1,F0,F0;C	H,F;a3:
A	l1+12(FP),H
K$8,H,J;D	J,J;C$5,G;A	G,(F)(J);D	H,H;j	F0,(F)(H)
W(U)

TEXT ·Fn10286(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13579(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;Y	F,a1;C	32(I),H;K$4,F,J;D	J,J;f(H)(J),J;AC$4,J,a1;D	F,J;f(H)(J),J;S$1,J;n	a1
A	l1+12(FP),J
K$16,J,J;D	J,J;A(H)(J),H;S$3,H;n	a0;C$28085304,F;X	a1;a0:S$4,H;w	a2;a1:
A F,r0+24(FP)
W(U)
a2:C$28085212,F
A F,r0+24(FP)
W(U)
a3:C	g,F
A F,r0+24(FP)
W(U)

TEXT ·Fn10305(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$28,H,L;D	L,L;A(I)(L),L;N	L,a2;K$16,H,L;D	L,L;A(I)(L),L;V$16,L,L;D	L,L;A(I)(L),H;N	H,a0;C	g,H;C$8859449,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a3
W(U)
a0:
A	J,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn15694(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),H;AM$1,F;n	a1
A	l1+12(FP),F
K$8,F,F;D	F,F;C$2,J;A	J,(H)(F)
W(U)
a1:
A	l1+12(FP),J
K$8,J,J;D	J,J;S$0,F;C$3,F;C$2,G;u	NE,F,G,F;A	F,(H)(J)
W(U)
a2:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a4;a3:
W(U)
a4:
W(U)

TEXT ·Fn10436(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;V	G,J,G;S$65536,G;AJ	a0;M Hp12(SB);X	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
V$32,J,J;A	J,80(F);C F,8a;A H,16a;M ·gcasmFwdFn13601(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C	32(F),J
A	l0+8(FP),G
V$32,G,G;D	G,G;A(J)(G),H;Y	H,a1;C	G,64a;C F,8a;A H,16a;M ·gcasmFwdFn10433(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),H;C	64a,G;A	g,(H)(G);N	F,a2;C	J,F;a1:A	80(F),H;K$32,H,H;A	H,80(F)
W(U)
a2:C	J,F;C F,8a;M ·gcasmFwdFn13860(SB)
C	m+0(FP),H
A	40(H),H;N	H,a3;M Hp12(SB);X	a4;a3:
W(U)
a4:X	a4;a5:X	a5

TEXT ·Fn10471(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$28,H,I;D	I,I;A(G)(I),I;N	I,a1;K$16,H,I;D	I,I;A(G)(I),I;V$32,I,I;D	I,I;A(G)(I),I;Y	I,a0;D	I,I;A(G)(I),I;Y	I,a0;K$48,I,F;D	F,F;C(G)(F),F;K$8,J,H;D	H,H;C$4,I;A	I,(G)(H);D	J,H;C	F,(G)(H)
W(U)
a0:C$8521288,H;C	g,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13880(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn1056(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;K$8,H,J;D	J,J;A(F)(J),G;D	G,I;f(F)(I),I;N	I,a0;D	H,H;A(F)(H),I;S$2,I;Ag	a0;K$1,G,G;X	a2;a0:
W(U)
a1:K$1,G,G;a2:A	G,(F)(J);V$1,I,I;A	I,(F)(H);D	G,L;f(F)(L),L;N	L,a0;S$2,I;AA	a1;X	a0

TEXT ·Fn1057(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;K$4,H,J;D	J,J;A(F)(J),G;Y	G,a0;K$8,H,I;D	I,I;A(F)(I),I;D	H,H;A(F)(H),H;K	H,I,H;K	G,H,I;V$1,I,I;D	I,I;f(F)(I),I;N	I,a0;V$1,G,G;X	a2;a0:
W(U)
a1:V$1,G,G;a2:A	G,(F)(J);K	H,G,I;V$1,I,I;D	I,I;f(F)(I),I;N	I,a0;N	G,a1;X	a0

TEXT ·Fn10588(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a4;a0:C	32(F),L;V$16,I,O;A	O,80(F);V$4,I,Z;D	Z,Z;A	G,(L)(Z);V$8,I,G;D	G,G;A	J,(L)(G);K$860,H,Z;D	Z,Z;A(L)(Z),Z;K$32,Z,Z;D	Z,Z;A(L)(Z),Z;C(L)(G),G;D	O,d;C	G,(L)(d);s	56(F),(G,L);r	L,Z;AA	a3;K	Z<<4,G,G;s(G),(G,q);C	Ty0(SB),L;r	L,G;n	a2
C	F,m+0(FP)
A	I,36a;C(q),G;C	O,J;M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a1;C	g,F
A F,r0+32(FP)
W(U)
a1:A	36a,H;A	H,80(G)
A F,r0+32(FP)
W(U)
a2:C	G,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AE$0;X	a4

TEXT ·Fn10597(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a4;a0:C	32(F),L;V$16,I,O;A	O,80(F);V$4,I,Z;D	Z,Z;A	G,(L)(Z);V$8,I,G;D	G,G;A	J,(L)(G);K$860,H,Z;D	Z,Z;A(L)(Z),Z;K$8,Z,Z;D	Z,Z;A(L)(Z),Z;C(L)(G),G;D	O,d;C	G,(L)(d);s	56(F),(G,L);r	L,Z;AA	a3;K	Z<<4,G,G;s(G),(G,q);C	Ty0(SB),L;r	L,G;n	a2
C	F,m+0(FP)
A	I,36a;C(q),G;C	O,J;M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a1;C	g,F
A F,r0+24(FP)
W(U)
a1:A	36a,H;A	H,80(G)
A F,r0+24(FP)
W(U)
a2:C	G,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AE$0;X	a4

TEXT ·Fn10657(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$16,H,G;D	G,G;A(J)(G),J;Y	J,a0;C$8993572,I;S	I,J;w	a0;C	G,48a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J;C	48a,G;A	g,(J)(G)
A	l0+8(FP),H
a0:K$20,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13757(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l0+8(FP),J
K$36,J,H;C F,8a;A H,16a;M ·gcasmFwdFn13757(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l0+8(FP),J
K$56,J,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l0+8(FP),J
K$112,J,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;Y	J,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn10689(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:V$32,G,G;A	G,80(F);Y	H,a3
C	F,m+0(FP)
D	H,G;A(L)(G),I;Y	I,a1
A	H,l0+8(FP)
C	G,64a;C	I,H;C$3,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn11207(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),L;C	64a,G;A	g,(L)(G)
A	l0+8(FP),H
a1:C	·_consts+480(SB),G;A(L)(G),G;s	56(F),(I,L);r	L,G;AA	a6;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),I;r	I,G;n	a5;C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;Y	G,a4;a2:
W(U)
a3:C	F,J;a4:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a5:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:X	a7

TEXT ·Fn10717(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),O;D	I,Z;A(O)(Z),d;N	G,a0;C$-2,c;X	a8;a0:D	d,c;f(O)(c),R;S$250,R;AS	a1;K$1,d,R;A	R,(O)(Z);f(O)(c),c;X	a8;a1:S$251,R;n	a2;K$1,d,R;A	R,(O)(Z);C$-1,c;X	a8;a2:S$252,R;n	a4;S$3,G;AA	a3;C$-2,c;X	a8;a3:K$3,d,R;A	R,(O)(Z);K$1,d,R;D	R,R;AQ(O)(R),c;X	a8;a4:S$253,R;n	a6;S$4,G;AA	a5;C$-2,c;X	a8;a5:K$4,d,R;A	R,(O)(Z);K$1,d,R;D	R,R;AQ(O)(R),R;K$3,d,P;D	P,P;f(O)(P),P;AH	P<<16,R,c;X	a8;a6:S$9,G;AA	a7;C$-2,c;X	a8;a7:K$9,d,c;A	c,(O)(Z);K$1,d,c;D	c,c;D(O)(c),c;a8:
C	F,m+0(FP)
Y	G,a9;A(O)(Z),O;V	O,d,O;K	G,O,O;S	O,c;AS	aa;a9:C	c,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn10705(SB)
C	m+0(FP),O
A	40(O),O;N	O,ab
W(U)
aa:C	Z,80a;C	g,H;C$2,J;C$8513877,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),O;Y	O,ac;ab:
W(U)
ac:C	32(L),F;C	80a,H;A	g,(F)(H)
W(U)

TEXT ·Fn10731(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:V$32,G,G;A	G,80(F);N	H,a1;C	F,G;C$1,F;X	a4;a1:D	H,G;A(L)(G),G;N	G,a2;C	F,G;C$1,F;X	a4;a2:K$28,G,G;D	G,G;A(L)(G),H;N	H,a3;C	F,G;C$1,F;X	a4;a3:K$68,H,G;D	G,G;A(L)(G),G;s	56(F),(I,L);r	L,G;AA	a7;K	G<<4,I,G;s(G),(G,q);C	Ty3(SB),I;r	I,G;n	a6
C	F,m+0(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a5;a4:A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+24(FP)
W(U)
a5:C	g,F
A F,r0+24(FP)
W(U)
a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn10745(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:V$32,G,G;A	G,80(F);N	H,a1;C	F,J;C	g,F;X	a4;a1:D	H,G;A(L)(G),G;N	G,a2;C	F,J;C	g,F;X	a4;a2:K$28,G,G;D	G,G;A(L)(G),H;N	H,a3;C	F,J;C	g,F;X	a4;a3:K$56,H,G;D	G,G;A(L)(G),G;s	56(F),(I,L);r	L,G;AA	a7;K	G<<4,I,G;s(G),(G,q);C	Ty4(SB),I;r	I,G;n	a6
C	F,m+0(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a5;a4:A	80(J),H;K$32,H,H;A	H,80(J)
C F,r0+16(FP)
W(U)
a5:C	g,F
C F,r0+16(FP)
W(U)
a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn10762(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;A(I)(G),L;Y	L,a2;D	L,L;C	·_consts+480(SB),O;A(I)(O),O;s	56(F),(Z,d);A(I)(L),H;r	d,O;AA	a7;K	O<<4,Z,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a6
C	F,m+0(FP)
C	G,32a;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),G;C	·_consts+480(SB),I;A(G)(I),I;s	56(F),(L,O);C	32a,Z;A(G)(Z),H;r	O,I;AA	a5;K	I<<4,L,G;s(G),(G,q);C	Ty2(SB),I;r	I,G;n	a4;C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),F;C	32a,H;A	g,(F)(H);X	a3;a1:
W(U)
a2:C	F,J;a3:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a4:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn10799(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a9;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$608,H,G;D	G,G;A(I)(G),G;D	G,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a8;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),I;r	I,G;n	a7
C	F,m+0(FP)
A	H,l0+8(FP)
K$52,H,H;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),G
A	l0+8(FP),I
K$24,I,I;D	I,I;A(G)(I),H;Y	H,a3;C	·_consts+480(SB),L;A(G)(L),G;s	56(F),(L,O);r	O,G;AA	a6;K	G<<4,L,G;s(G),(G,q);C	Ty2(SB),L;r	L,G;n	a5;C	I,32a;C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:
W(U)
a2:C	32(J),F;C	32a,H;A	g,(F)(H);X	a4;a3:C	F,J;a4:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a5:C	G,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);a9:AE$0;X	a9

TEXT ·Fn10847(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$16,H,G;D	G,G;A(J)(G),I;Y	I,a0;C	G,48a;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C	32(F),J;C	48a,G;A	g,(J)(G)
A	l0+8(FP),H
a0:K$44,H,G;D	G,G;A(J)(G),I;Y	I,a1;K$24,H,L;S	L,I;w	a1;C	G,48a;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C	32(F),J;C	48a,G;A	g,(J)(G)
A	l0+8(FP),H
a1:K$584,H,G;D	G,G;A(J)(G),H;Y	H,a2;C	G,48a;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),F;C	48a,H;A	g,(F)(H);a2:
W(U)
a3:
W(U)

TEXT ·Fn1085(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),G
A l3+24(FP),I
C	32(F),G;K$8,J,J;D	J,J;A(G)(J),H;Y	H,a2;K$66,H,J;D	J,J;f(G)(J),I;S$1,I;n	a0
C	F,m+0(FP)
A	H,60a;C	J,64a;C F,8a;A H,16a;M ·gcasmFwdFn15065(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),G;A	60a,H;C	64a,J;a0:K$4,H,I;D	I,I;A	g,(G)(I);l	g,(G)(J);K$48,H,J;D	J,J;A(G)(J),J;D	H,I;A	J,(G)(I);K$52,H,J;D	J,J;A(G)(J),J;K$16,H,I;D	I,I;A	J,(G)(I);K$60,H,J;D	J,J;A(G)(J),J;K$20,H,H;D	H,H;A	J,(G)(H);C	g,F
A F,r0+32(FP)
W(U)
a1:C	g,F
A F,r0+32(FP)
W(U)
a2:C$-1,F
A F,r0+32(FP)
W(U)

TEXT ·Fn10873(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+488(SB),I;f(G)(I),G;Y	G,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
C$28085920,H;C$8269,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13318(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C$28085920,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),G;C	·_consts+496(SB),I;A(G)(I),H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn10803(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),J;C	·_consts+488(SB),G;l	g,(J)(G);C	·_consts+496(SB),G;A	g,(J)(G);C$28085984,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l0+8(FP),H
A	l1+12(FP),J
a0:C	H,G;C	J,H;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13408(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;C	g,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn10973(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),H;K$4,J,G;D	G,G;A(H)(G),I;K$20,J,L;D	L,L;A	I,(H)(L);K$8,J,I;D	I,I;C(H)(I),I;K$12,J,L;D	L,L;A	g,(H)(L);K$24,J,L;D	L,L;C	I,(H)(L);C	g,(H)(G);K$16,J,G;D	G,G;A(H)(G),I;v$-2,I,L;A	L,(H)(G);K$32,J,J;D	J,J;A(H)(J),G;v$-2,G,G;v$1,I,I;AH	I,G,G;A	G,(H)(J);C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn10979(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$36,H,G;D	G,G;A(I)(G),L;Y	L,a1;K$32,H,O;D	O,O;A(I)(O),O;Y	O,a1;s	56(F),(I,Z);r	Z,L;AA	a4;K	L<<4,I,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	G,32a;C(q),J;C	O,H;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),I;C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
C	32a,G;a1:K$32,H,H;D	H,H;A	J,(I)(H);C$446,H;A	H,(I)(G);A	80(F),H;K$32,H,H;A	H,80(F)
W(U)
a2:
W(U)
a3:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn11049(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	·_consts+504(SB),L;f(I)(L),I;N	I,a0
A	H,l0+8(FP)
C F,8a;M ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),I;C	·_consts+504(SB),L;C$775,O;A	O,(I)(L);C	·_consts+512(SB),L;A	F,(I)(L);C	H,F
A	l0+8(FP),H
a0:C	H,J;C$28086440,G;C$28089216,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13286(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	·_consts+512(SB),J;A(H)(J),J;D	J,J;A(H)(J),G;K$1,G,G;A	G,(H)(J);C	g,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn11112(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:V$32,G,G;A	G,80(F);N	H,a1;C	F,J;C	g,H;X	a4;a1:D	H,G;A(L)(G),G;N	G,a2;C	F,J;C	g,H;X	a4;a2:D	G,G;A(L)(G),G;N	G,a3;C	F,J;C	g,H;X	a4;a3:s	56(F),(I,L);r	L,G;AA	a7;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a6
C	F,m+0(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a5;AM$1,F;AG	NE,H;a4:A	80(J),G;K$32,G,G;A	G,80(J);C	H,F
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn11113(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);V$8,H,G;D	G,L;A(I)(L),L;Y	L,a1;K$8,L,L;D	L,L;A(I)(L),I;Y	I,a1;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4
A	H,l0+8(FP)
C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:
W(U)
a3:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn11129(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;A(I)(G),G;K$8,G,G;D	G,G;A(I)(G),G;Y	G,a1;s	56(F),(I,L);r	L,G;AA	a6;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),I;r	I,G;n	a5
A	H,l0+8(FP)
C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a3;C	32(F),I
A	l0+8(FP),H
a1:K$40,H,J;D	J,J;f(I)(J),J;S$1,J;n	a2;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
X	a4;a2:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a4;a3:
W(U)
a4:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a5:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:X	a7

TEXT ·Fn11137(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;K$4,H,G;D	G,G;A(J)(G),I;Y	I,a0;C	G,80a;A	I,60a;K$48,I,L;D	L,L;A	g,(J)(L);K$16,I,L;D	L,L;A(J)(L),O;Y	O,a2;C	L,72a;D	I,Z;A(J)(Z),Z;Y	Z,a9;K$8,I,d;D	d,d;A(J)(d),d;K	d<<2,O,O;X	ab;a0:A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;C	g,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)
a2:K$20,I,L;D	L,L;A(J)(L),O;Y	O,a3;C	L,72a;D	I,Z;A(J)(Z),d;Y	d,a6;C	Z,64a;C	g,H;C	g,O;X	a8;a3:K$56,I,L;D	L,L;A(J)(L),H;Y	H,a4;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J;C	80a,G;A	60a,I;a4:K$64,I,L;D	L,L;A(J)(L),H;Y	H,a5;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J;C	80a,G;A	60a,I;a5:K$72,I,I;D	I,I;A(J)(I),H;Y	H,a0;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J;C	80a,G;X	a0;a6:C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;C	72a,G;A	g,(J)(G);C	80a,G;A	60a,I;X	a3;a7:A	52a,Z;K$4,Z,H;C	72a,L;C	G,O;a8:A	H,52a;A	O,44a;A(J)(L),G;K	G,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;A	44a,G;K$1,G,G;C	64a,I;A(J)(I),L;S	G,L;AS	a7;C	72a,G;A(J)(G),O;X	a6;a9:C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;C	72a,G;A	g,(J)(G);C	80a,G;A	60a,I;X	a2;aa:V$1,G,Z;A	56a,G;K$4,G,O;ab:A	O,56a;A	Z,48a;D	O,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;A	48a,G;S$1,G;n	aa;C	72a,G;A(J)(G),O;X	a9

TEXT ·Fn11142(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;K$4,H,G;D	G,G;A(J)(G),H;D	H,G;A(J)(G),G;K$4,G,I;D	I,I;A(J)(I),I;AK$6,I,a1;D	G,L;A(J)(L),O;V$1,O,Z;A	Z,(J)(L);S$1,O;n	a1;A	H,52a;AC$7,I,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,H;X	a1;a0:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	52a,H;a1:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn11152(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
A l3+28(FP),I
C	32(F),L;K$4,H,O;D	O,O;A(L)(O),O;D	O,O;A(L)(O),Z;Y	Z,a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	I,l3+28(FP)
C	O,96a;C	Z,H;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn11225(SB);A 40a,F
C	m+0(FP),I
A	40(I),L;Y	L,a0;C	g,F
A F,r0+32(FP)
W(U)
a0:C	32(I),H;C	96a,J;A(H)(J),G;K$120,G,G;D	G,G;C(H)(G),G
A	l3+28(FP),I
D	I,I;C	G,(H)(I)
A	l0+8(FP),G
K$80,G,G;D	G,G;AQ(H)(G),I;A(H)(J),J;K$80,J,J;D	J,J;AQ(H)(J),J;C$65527,L;v	L,I,I;v$8,J,J;AH	J,I,J;AP	J,(H)(G)
A F,r0+32(FP)
W(U)
a1:D	I,H;C$-1,J;C	J,(L)(H);C$-1,F
A F,r0+32(FP)
W(U)

TEXT ·Fn11173(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
l(F),AD;AK$2,G,a1
A	J,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
C	32(F),L;D	J,O;f(L)(O),O;Y	O,a0;K$1,J,Z;C$9439286,H;C$6,d;X	a9;a0:C$9439286,H;X	a5;a1:AC$0,G,a2;C	J,H;C	I,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn14105(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a4
A F,r0+32(FP)
W(U)
a2:C	J,H;C	I,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn14104(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a4;a3:
A F,r0+32(FP)
W(U)
a4:C	g,F
A F,r0+32(FP)
W(U)
a5:C	g,L;a6:A	H,92a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C	32(F),J;A	92a,G;D	G,G;f(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F
A	l2+16(FP),J
As	J,J;AI$1,J,$1,J;A	68a,G;S	G,F;C$7,G;u	EQ,G,g,G
A	l1+12(FP),I
K	I,G,H;A	H,76a
C	m+0(FP),F
C F,8a;Q(H,J),16a;M ·gcasmFwdFn10878(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a4;Y	F,a7;C$-1,F;X	a3;a7:C	J,F
A	l2+16(FP),G
A	l3+20(FP),I
A	76a,J;X	a1;a8:K$1,Z,Z;V$1,d,d;C	c,H;a9:D	H,c;f(L)(c),c;Y	c,ad;Y	d,ac;S	c,O;w	aa;A	H,100a;A	c,80a;A	Z,88a;A	O,96a;A	d,84a;C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,72a
C	m+0(FP),F
A	80a,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	72a,J;S	J,F;n	ab
C	m+0(FP),F
C	32(F),L;A	100a,H
A	l1+12(FP),J
A	l2+16(FP),G
A	l3+20(FP),I
A	88a,Z;A	84a,d;aa:D	Z,O;f(L)(O),O;K$1,H,c;N	O,a8;C	c,H;X	a5;ab:
C	m+0(FP),F
A	96a,L;A	100a,H;X	a6;ac:C	O,L;X	a6;ad:C	O,L;X	a6

TEXT ·Fn11192(SB),$112-40
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
A l7+36(FP),d
A	80(F),c;V$16,c,R;C	32(F),P;A	R,80(F);AC$3,G,a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	I,l3+20(FP)
A	L,l4+24(FP)
A	O,l5+28(FP)
A	c,100a;V$4,c,I;D	I,I;A	d,(P)(I);C	g,H;C	Z,J;C	d,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13851(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3
A	l0+8(FP),H
Y	H,a0;C	32(I),d;D	H,c;A(d)(c),c;K$20,c,c;D	c,c;A(d)(c),d;X	a1;a0:C$9151078,d;a1:C	d,H
A	l1+12(FP),J
C	g,G
A	l4+24(FP),L
A	l5+28(FP),O
C	F,Z;C	I,F
A	l3+20(FP),I
C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn11190(SB)
C	m+0(FP),d
A	40(d),c;N	c,a3;C	d,F;A	100a,c;a2:A	c,80(F)
W(U)
a3:
W(U)

TEXT ·Fn11235(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+520(SB),I;A(G)(I),G;N	G,a0
A	H,l0+8(FP)
C F,8a;M ·gcasmFwdFn11440(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),L;C	·_consts+520(SB),O;A	F,(L)(O);C	·_consts+528(SB),O;A(L)(O),J;C	g,G;C	g,I;C	F,L;C	H,F;C	L,H;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn13253(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),I;C	·_consts+520(SB),L;A(I)(L),H;C$28087856,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13322(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	·_consts+520(SB),L;A(I)(L),G
A	l0+8(FP),H
a0:C	H,J;C	G,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13309(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Y	G,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:
A F,r0+16(FP)
W(U)

TEXT ·Fn11316(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$8,H,L;D	L,L;f(I)(L),I;V$1,I,O;S$1,O;Ak	a1;V$3,I,L;S$3,L;AS	a0;C$-1,F;X	a3;a0:S$7,I;w	a2;S$253,I;w	a2;C$-1,F;X	a3;a1:
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	L,64a;C F,8a;M ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a4;C	32(H),I;C	64a,L;C$775,O;A	O,(I)(L)
A	l0+8(FP),L
D	L,O;A	F,(I)(O);C	H,F;C	L,H
A	l1+12(FP),J
A	l2+16(FP),G
a2:C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11319(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a4;a3:
A F,r0+24(FP)
W(U)
a4:C	g,F
A F,r0+24(FP)
W(U)

TEXT ·Fn11324(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$8,J,I;D	I,I;f(G)(I),I;S$5,I;w	a1;S$253,I;n	a2;D	J,J;A(G)(J),J;K$24,J,J;D	J,J;A(G)(J),J;Y	J,a0;C$3,F;X	a3;a0:C$-1,F
A F,r0+16(FP)
W(U)
a1:D	J,I;j(G)(I),F0;AU	F0,F0;n	a5;a2:
C	F,m+0(FP)
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn13668(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a4;C	32(J),G;S$0,F;C$3,H;C$2,J;u	NE,H,J,H;C	H,F
A	l0+8(FP),H
a3:K$8,H,H;D	H,H;A	F,(G)(H);C	g,F
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)
a5:C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn11333(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;C	·_consts+536(SB),G;A(F)(G),G;D	J,I;A(F)(I),L;K$1,L,O;A	O,(F)(I);K$4,J,I;D	I,I;A(F)(I),I;K	L<<2,I,I;D	I,I;A	H,(F)(I);K$8,J,J;D	J,J;A(F)(J),J;AY$7,L,I;V	L<<4,I,I;K	J,I,J;D	J,I;A	L,(F)(I);K	G<<2,H,H;K$132,H,H;D	H,H;A	J,(F)(H)
W(U)

TEXT ·Fn11420(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;A	80(F),I;V$16,I,L;A	L,80(F);C	·_consts+544(SB),O;C$1,Z;l	Z,(G)(O);C	·_consts+552(SB),O;A(G)(O),O;N	O,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	I,52a;K$148,H,O;D	O,O;A(G)(O),O;V$12,I,I;D	I,I;A	J,(G)(I);D	L,J;A	O,(G)(J);C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn11419(SB)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),G;C	J,F
A	l0+8(FP),H
A	52a,I;a0:K$172,H,H;D	H,H;f(G)(H),H;A	I,80(F);C	g,J;V	H,J,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn11486(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a2
A	H,l0+8(FP)
C	32(F),G;C	·_consts+560(SB),I;A(G)(I),I;K$236,I,L;D	L,L;A(G)(L),O;D	H,Z;K$8,O,d;D	d,d;f(G)(d),d;AI$3,Z,$32,c;AK$2,d,a0;K$16,O,d;D	d,d;A(G)(d),d;K$12,O,O;D	O,O;A(G)(O),O;AH	Z>>3,O,O;K	O<<2,d,O;D	O,O;A(G)(O),O;AM$1,O;n	a6;C	g,O;X	a5;a0:K$20,O,Z;D	Z,Z;D(G)(Z),Z;r	c,Z;Ak	a1;AI$3,H,$29,Z;K$16,O,O;D	O,O;A(G)(O),O;K	Z<<4,O,O;K$8,O,Z;D	Z,Z;f(G)(Z),Z;N	Z,a5;a1:C	g,J;X	a3;a2:
W(U)
a3:
C	F,m+0(FP)
K$8,I,O;D	O,O;A(G)(O),Z;D	J,d;A(G)(d),d;V	d,Z,Z;K$140,I,I;D	I,I;A	Z,(G)(I);A	Z,(G)(O);A(G)(L),H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13308(SB)
C	m+0(FP),F
A	40(F),G;N	G,a4
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);X	a2;a4:
W(U)
a5:C	O,J;X	a3;a6:K	d,O,O;K$16,O,Z;D	Z,Z;C(G)(Z),Z;r	c,Z;n	a7;K$24,O,Z;D	Z,Z;A(G)(Z),Z;Y	Z,a8;a7:K$12,O,O;D	O,O;A(G)(O),O;AM$1,O;n	a6;C	g,O;X	a5;a8:C	O,J;X	a3

TEXT ·Fn11510(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),O;A	80(F),Z;V$16,Z,d;A	d,80(F);C	·_consts+568(SB),d;A(O)(d),d;K$12,d,c;D	c,c;A(O)(c),c;D	c,R;f(O)(R),R;S$1,R;w	a0;D	d,d;A(O)(d),d;K$24,d,R;D	R,R;f(O)(R),R;v$252,R,R;S$204,R;n	a0;C	·_consts+576(SB),R;A(O)(R),R;K$16,d,d;D	d,d;A(O)(d),d;K	d<<2,R,d;D	d,d;A(O)(d),c;a0:
C	F,m+0(FP)
A	Z,84a;V$4,Z,Z;D	Z,Z;A	G,(O)(Z);C	·_consts+584(SB),Z;A(O)(Z),O;C	J,I;C	G,L;C	c,J;C	H,G;C	O,H;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn11512(SB)
C	m+0(FP),O
A	40(O),Z;Y	Z,a1
W(U)
a1:A	84a,F;A	F,80(O)
W(U)

TEXT ·Fn11511(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),O;A	80(F),Z;V$16,Z,d;A	d,80(F);C	·_consts+568(SB),d;A(O)(d),d;K$12,d,c;D	c,c;A(O)(c),c;D	c,R;f(O)(R),R;S$1,R;w	a0;D	d,d;A(O)(d),d;K$24,d,R;D	R,R;f(O)(R),R;v$252,R,R;S$204,R;n	a0;C	·_consts+576(SB),R;A(O)(R),R;K$16,d,d;D	d,d;A(O)(d),d;K	d<<2,R,d;D	d,d;A(O)(d),c;a0:
C	F,m+0(FP)
A	Z,84a;V$4,Z,Z;D	Z,Z;A	G,(O)(Z);C	·_consts+592(SB),Z;A(O)(Z),O;C	J,I;C	G,L;C	c,J;C	H,G;C	O,H;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn11512(SB)
C	m+0(FP),O
A	40(O),Z;Y	Z,a1
W(U)
a1:A	84a,F;A	F,80(O)
W(U)

TEXT ·Fn11529(SB),$64-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$8,H,I;D	I,I;f(G)(I),I;S$4,I;w	a3;C	·_consts+568(SB),I;A(G)(I),I;K$32,I,I;D	I,I;A(G)(I),I;Y	I,a0;K$12,I,I;D	I,I;A(G)(I),I;Y	I,a0;K$4,I,I;D	I,I;A(G)(I),G;AK$31,G,a2;a0:
C	F,m+0(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn11528(SB);j 24a,F0
C	m+0(FP),G
A	40(G),G;N	G,a1
j F0,r0+16(FP)
W(U)
a1:j	g,F0
j F0,r0+16(FP)
W(U)
a2:C$9221120237041090560,F;j	F,F0
j F0,r0+16(FP)
W(U)
a3:D	H,F;C(G)(F),F;Ar	F,F0
j F0,r0+16(FP)
W(U)

TEXT ·Fn1153(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),H;D	H,G;A(J)(G),G;K$4,G,I;D	I,I;A(J)(I),I;AK$6,I,a1;D	G,L;A(J)(L),O;V$1,O,Z;A	Z,(J)(L);S$1,O;n	a1;A	H,52a;AC$7,I,a0;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;N	J,a2
W(U)
a0:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	52a,H;a1:C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn11614(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,J;A	J,80(F);V$8,L,O;D	O,O;C$1,Z;A	Z,(I)(O);C	·_consts+568(SB),O;A(I)(O),O;K$32,O,O;D	O,O;A(I)(O),O;N	O,a0;C	g,I;X	a2;a0:K$12,O,O;D	O,O;A(I)(O),O;N	O,a1;C	g,I;X	a2;a1:K$4,O,O;D	O,O;A(I)(O),I;AI$31,I,$1,I;a2:
C	F,m+0(FP)
C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11612(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a3
W(U)
a3:A	68a,F;A	F,80(I)
W(U)

TEXT ·Fn11753(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,G;A	G,80(F);K$28,H,O;D	O,O;A(I)(O),H;V$12,L,O;D	O,O;V$8,L,Z;A	Z,(I)(O);D	G,O;V$4,L,L;A	L,(I)(O);C$9198473,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;AM$1,F;w	a1;C	32(I),L;A	68a,O;V$4,O,Z;D	Z,Z;A(L)(Z),J;V$8,O,O;D	O,O;A(L)(O),G;C	I,F
A	l1+12(FP),H
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11754(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a1;a0:
W(U)
a1:A	68a,F;A	F,80(I)
W(U)

TEXT ·Fn11788(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,G;A	G,80(F);K$28,H,O;D	O,O;A(I)(O),H;D	G,O;V$4,L,L;A	L,(I)(O);C$9223099,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;AM$1,F;w	a2;C	32(I),G;A	68a,L;V$4,L,L;D	L,L;A(G)(L),J;C	I,F;C$28088176,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13252(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a1;a0:
W(U)
a1:C	32(G),H
A	l1+12(FP),J
K$8,J,J;D	J,J;S$0,F;C$3,F;C$2,I;u	NE,F,I,F;A	F,(H)(J);C	G,I;a2:A	68a,F;A	F,80(I)
W(U)

TEXT ·Fn11795(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a4;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$12,H,G;D	G,G;A(I)(G),G;K$164,G,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a3;K	I<<4,L,I;s(I),(I,q);C	Ty6(SB),L;r	L,I;n	a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,36a;C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a1
W(U)
a1:C	32(G),F
A	l0+8(FP),H
K$16,H,J;D	J,J;A	36a,I;V$48,I,I;A	I,(F)(J);K$24,H,H;D	H,H;A(F)(H),J;AH$2097152,J,J;A	J,(F)(H);A	80(G),F;K$32,F,F;A	F,80(G)
W(U)
a2:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AE$0;X	a4

TEXT ·Fn11811(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),d;A	80(F),c;A	c,96a;V$16,c,c;A	c,100a;A	c,80(F);K$60,H,R;D	R,R;A(d)(R),G;K$208,H,R;D	R,R;A(d)(R),I;K$204,H,R;D	R,R;A(d)(R),L;K$52,H,R;D	R,R;A(d)(R),R;K$12,H,P;D	P,P;A(d)(P),d;K$48,H,J;v$8388608,R,R;AI$23,R,$9,O;v$805306368,d,Z;C	c,H;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn11794(SB)
C	m+0(FP),d
A	40(d),c;Y	c,a0;C	g,F
A F,r0+16(FP)
W(U)
a0:C	32(d),H;A	100a,J;D	J,J;A(H)(J),F;A	96a,H;A	H,80(d)
A F,r0+16(FP)
W(U)

TEXT ·Fn11935(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;A	80(F),Z;V$32,Z,d;A	d,80(F);V$24,Z,c;D	c,c;V$20,Z,R;D	R,R;v$255,I,P;AH	L<<8,P,L;S$0,G;C$3,P;C$2,T;u	NE,P,T,P;A	P,(O)(c);A	L,(O)(R);C	·_consts+456(SB),L;A(O)(L),L;s	56(F),(O,c);r	c,L;AA	a3;K	L<<4,O,L;s(L),(L,q);C	Ty7(SB),O;r	O,L;n	a2
C	F,m+0(FP)
A	Z,64a;A	d,68a;C(q),L;v$1,I,G;M(L)
C	m+0(FP),I
A	40(I),L;N	L,a0;C	32(I),J;A	64a,G;V$16,G,G;D	G,G;A	F,(J)(G);C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn11933(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a1;a0:C	g,F
A F,r0+32(FP)
W(U)
a1:A	64a,H;A	H,80(J)
A F,r0+32(FP)
W(U)
a2:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AE$0

TEXT ·Fn11943(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	·_consts+600(SB),L;K$8,H,O;D	O,O;A(I)(L),L;C(I)(O),Z;Az	Z,a0;A	L,72a;C	O,96a;C F,8a;A H,16a;M ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),I;C	96a,J;C(I)(J),Z
A	l0+8(FP),H
A	72a,L;a0:K$16,L,O;D	O,O;A(I)(O),O;K$12,L,L;D	L,L;A(I)(L),L;AH	L,Z,L;K	L<<2,O,L;D	L,L;A(I)(L),L;AM$1,L;w	a1;K	O,L,L;K$24,L,d;D	d,d;A(I)(d),d;S	d,H;w	ao;A	O,76a;C	Z,88a;X	ap;a1:C	g,J;a2:N	J,an;K$20,H,G;A	G,84a;K$16,H,L;D	L,L;C	L,96a;A(I)(L),J;C	G,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn11942(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,am;Y	F,a3;C	F,H;X	al;a3:C	32(G),H;C	96a,J;A(H)(J),J;v$-2,J,G;S$4,G;w	a4;C	g,H;X	al;a4:A	84a,G;D	G,G;f(H)(G),G;S$4,J;n	af;V$78,G,J;S$6,J;AW	a5;S$78,G;w	a6;S$84,G;w	a9;X	ae;a5:S$110,G;n	a8;a6:
A	l0+8(FP),J
K$21,J,I;D	I,I;f(H)(I),I;AH$32,I,I;S$117,I;n	a7;K$22,J,I;D	I,I;f(H)(I),I;AH$32,I,I;S$108,I;n	a7;K$23,J,I;D	I,I;f(H)(I),I;AH$32,I,I;S$108,I;n	a7;C	·_consts+624(SB),J;A(H)(J),H;X	al;a7:S$84,G;w	aa;C	g,H;X	al;a8:S$116,G;n	ae;a9:
A	l0+8(FP),J
aa:K$21,J,G;D	G,G;f(H)(G),G;AH$32,G,G;S$114,G;w	ab;C	g,H;X	al;ab:K$22,J,G;D	G,G;f(H)(G),G;AH$32,G,G;S$117,G;w	ac;C	g,H;X	al;ac:K$23,J,J;D	J,J;f(H)(J),J;AH$32,J,J;S$101,J;w	ad;C	g,H;X	al;ad:C	·_consts+616(SB),J;A(H)(J),H;X	al;ae:C	g,H;X	al;af:AH$32,G,J;S$102,J;w	ag;C	g,H;X	al;ag:
A	l0+8(FP),J
K$21,J,G;D	G,G;f(H)(G),G;AH$32,G,G;S$97,G;w	ah;C	g,H;X	al;ah:K$22,J,G;D	G,G;f(H)(G),G;AH$32,G,G;S$108,G;w	ai;C	g,H;X	al;ai:K$23,J,G;D	G,G;f(H)(G),G;AH$32,G,G;S$115,G;w	aj;C	g,H;X	al;aj:K$24,J,J;D	J,J;f(H)(J),J;AH$32,J,J;S$101,J;w	ak;C	g,H;X	al;ak:C	·_consts+608(SB),J;A(H)(J),H;al:C	H,F
A F,r0+16(FP)
W(U)
am:C	g,F
A F,r0+16(FP)
W(U)
an:D	J,H;A(I)(H),F
A F,r0+16(FP)
W(U)
ao:C	L,J;X	a2;ap:K$16,L,c;D	c,c;C(I)(c),c;r	c,Z;n	aq;Y	d,aq;K$16,d,c;D	c,c;A(I)(c),G;K$16,H,c;D	c,c;A(I)(c),c;S	G,c;n	aq;A	L,80a;K$20,d,I;K$20,H,J;C	I,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;Y	F,as;C	I,F
A	l0+8(FP),H
A	76a,O;C	88a,Z;C	L,I;A	80a,L;aq:K$12,L,L;D	L,L;A(I)(L),L;AM$1,L;w	ar;K	O,L,L;K$24,L,d;D	d,d;A(I)(d),d;S	d,H;n	ap;X	ao;ar:C	g,J;X	a2;as:C	I,F
A	l0+8(FP),H
C	L,I;A	80a,L;X	ao

TEXT ·Fn11973(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;K$16,H,O;D	O,O;A(L)(O),O;K$320,O,Z;D	Z,Z;A(L)(Z),L;Y	L,a0;C	H,J;C	O,H;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn11630(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1
A	l3+20(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1
W(U)
a0:K	J<<4,H,J;A	J,68a;K$32,J,H;C F,8a;A H,16a;M ·gcasmFwdFn13804(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:
W(U)
a2:C	32(J),F
A	l3+20(FP),H
D	H,J;C(F)(J),J;K$8,H,H;D	H,H;A(F)(H),H;A	68a,G;K$40,G,I;D	I,I;A	H,(F)(I);K$32,G,H;D	H,H;C	J,(F)(H)
W(U)

TEXT ·Fn12054(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;A	80(F),O;A	O,80a;V$16,O,Z;A	Z,84a;A	Z,80(F);K$20,H,Z;D	Z,Z;A(L)(Z),Z;K$4,Z,Z;D	Z,Z;K$8,H,d;D	d,d;A(L)(d),H;V$4,O,J;V$8,O,G;A(L)(Z),L;A	L,76a;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn11837(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a0;C	32(F),I;A	84a,G;D	G,L;A	76a,O;A	O,(I)(L);A	80a,L;V$8,L,O;D	O,O;A(I)(O),O;V$12,L,L;D	L,L;A	O,(I)(L);C	g,H;C$8610719,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a1;a0:
W(U)
a1:A	80a,F;A	F,80(I)
W(U)

TEXT ·Fn12132(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;D	H,L;C	L,80a;A	J,(I)(L);K$4,J,O;D	O,O;K$8,J,Z;D	Z,Z;A(I)(Z),Z;K	H,Z,d;K$8,d,c;D	c,c;f(I)(c),c;A(I)(O),O;N	c,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
A	O,76a;C	H,J;C	Z,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn12090(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),J
A	76a,O;C$28089048,d;a0:K$12,J,L;D	L,L;A(I)(L),I;K	H,I,H;C	O,J;C	d,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13664(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	80a,J;A(H)(J),H;K$28,H,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn12177(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;D	H,L;C	L,80a;A	J,(I)(L);K$4,J,O;D	O,O;K$8,J,Z;D	Z,Z;A(I)(Z),Z;K	H,Z,d;K$8,d,c;D	c,c;f(I)(c),c;A(I)(O),O;N	c,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
A	O,76a;C	H,J;C	Z,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn12090(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),J
A	76a,O;C$28089048,d;a0:K$12,J,L;D	L,L;A(I)(L),I;K	H,I,H;C	O,J;C	d,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13662(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	80a,J;A(H)(J),H;K$28,H,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn12395(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),O;D	H,Z;C	Z,80a;A	J,(O)(Z);K$8,J,d;D	d,d;K$4,J,c;D	c,c;K$32,J,R;D	R,R;A(O)(R),R;K	H,R,G;K$8,G,R;D	R,R;f(O)(R),P;A(O)(d),d;A(O)(c),c;N	P,a0;C$1,P;A	P,(O)(R);a0:
C	F,m+0(FP)
K	H,c,O;C	J,I;C	H,L;C	O,H;C	d,J;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn12379(SB)
C	m+0(FP),O
A	40(O),Z;Y	Z,a1;C	g,F
A F,r0+16(FP)
W(U)
a1:C	32(O),H;C	80a,J;A(H)(J),H;K$56,H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn12405(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$4,J,I;D	I,I;A(G)(I),I;K	I,H,I;K$8,I,L;D	L,L;f(G)(L),O;S$4,O;n	a1;D	I,H;C(G)(H),I;K$1,I,O;r	O,I;Ac	a0;C$5,I;A	I,(G)(L);C$4890909195324358656,O;a0:C	O,(G)(H);K$28,J,F
A F,r0+16(FP)
W(U)
a1:
C	F,m+0(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn12406(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Y	G,a2;C	g,F
A F,r0+16(FP)
W(U)
a2:
A F,r0+16(FP)
W(U)

TEXT ·Fn12411(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$4,J,I;D	I,I;A(G)(I),I;K	I,H,I;K$8,I,L;D	L,L;f(G)(L),O;S$4,O;n	a1;D	I,H;C(G)(H),I;V$1,I,O;r	O,I;AW	a0;C$5,I;A	I,(G)(L);C$-4332462841530417152,O;a0:C	O,(G)(H);K$28,J,F
A F,r0+16(FP)
W(U)
a1:
C	F,m+0(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn12412(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Y	G,a2;C	g,F
A F,r0+16(FP)
W(U)
a2:
A F,r0+16(FP)
W(U)

TEXT ·Fn12650(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,I;A	J,(G)(I);K$12,J,L;D	L,L;A(G)(L),L;K	H,L,L;K$8,L,L;D	L,L;C$1,O;A	O,(G)(L);K$8,J,J;D	J,J;A(G)(J),J;K	H,J,J;K$9,J,L;D	L,L;f(G)(L),L;Y	L,a0;D	J,J;A(G)(J),L;D	L,L;A(G)(L),O;V$1,O,Z;A	Z,(G)(L);S$1,O;n	a0
C	F,m+0(FP)
C	I,48a;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn13802(SB)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),G;C	48a,I;a0:A(G)(I),H;K$28,H,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn12743(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;A	80(F),I;V$16,I,L;A	L,80(F);D	H,O;A	J,(G)(O);K$4,J,Z;D	Z,Z;A(G)(Z),Z;K$12,J,d;D	d,d;A(G)(d),d;K	d,H,d;K$8,d,d;D	d,d;A	g,(G)(d);K$8,Z,d;D	d,d;f(G)(d),d;S$10,d;n	a0;D	Z,c;A(G)(c),c;K$16,c,R;D	R,R;f(G)(R),d;K$8,c,Z;a0:A	I,44a;C	O,48a;v$255,d,d;V$2,d,d;A	d,d;r$17,d;AS	ag;C$·Fn12743_jt160(SB),H;D d,AD;C(H)(AD<<3),AD;X(AD);AF$0xD295EA1B;AF$0xF2B5A65B;AF$0xF2CDD41B;X a1;AF$0xD29CD7BB;AF$0xF2B5AA3B;AF$0xF2CFD41B;X a2;AF$0xD285FF9B;AF$0xF2B3B95B;AF$0xF2CEB41B;X a3;AF$0xD288C3FB;AF$0xF2B3B9BB;AF$0xF2DF341B;X a4;AF$0xD28D3B5B;AF$0xF2B3BA1B;AF$0xF2D0B41B;X a5;AF$0xD293F63B;AF$0xF2B3BA5B;AF$0xF2D0B41B;X a6;AF$0xD299841B;AF$0xF2B3B7DB;AF$0xF2DEB41B;X a7;AF$0xD29802FB;AF$0xF2B3B6BB;AF$0xF2D1341B;X a8;AF$0xD284129B;AF$0xF2B4601B;AF$0xF2D6141B;X ad;AF$0xD2919F7B;AF$0xF2B461DB;AF$0xF2D5941B;X a9;AF$0xD28FB49B;AF$0xF2B4617B;AF$0xF2C5941B;X aa;AF$0xD288F9BB;AF$0xF2B4613B;AF$0xF2C5941B;X ab;AF$0xD280E47B;AF$0xF2B4607B;AF$0xF2C3141B;X ac;AF$0xD2814E3B;AF$0xF2B45FBB;AF$0xF2C5941B;X ae;AF$0xD299B9DB;AF$0xF2B45F5B;AF$0xF2C5141B;X af;a1:C$8905609,H;X	ah;a2:C$8879606,H;X	ah;a3:C$8482294,H;X	ah;a4:C$8524692,H;X	ah;a5:C$8850815,H;X	ah;a6:C$8423666,H;X	ah;a7:D	Z,Z;A(G)(Z),Z;K$16,Z,Z;D	Z,Z;A(G)(Z),Z;K$4,Z,Z;D	Z,Z;A(G)(Z),Z;K$20,Z,Z;C	Z,H;X	ah;a8:C$8987399,H;X	ah;a9:C$8952984,H;X	ah;aa:C$8952703,H;X	ah;ab:C$9017202,H;X	ah;ac:C$9023364,H;X	ah;ad:M Hp12(SB);X	aj;ae:C$8787396,H;X	ah;af:C$8524527,H;X	ah;ag:C$8793884,H;ah:
C	F,m+0(FP)
D	L,I;A	H,(G)(I);C$8753888,H;C	L,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13878(SB)
C	m+0(FP),G
A	40(G),I;Y	I,ai;C	g,F
A F,r0+16(FP)
W(U)
ai:C	32(G),H;C	48a,J;A(H)(J),F;A	44a,H;A	H,80(G)
A F,r0+16(FP)
W(U)
aj:X	aj

TEXT ·Fn128(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;D	J,L;f(I)(L),L;S$2,L;n	a2;C	·_consts(SB),L;A(I)(L),L;S	L,J;w	a2;K$16,L,O;D	O,O;f(I)(O),O;AC$0,O,a1;K$312,J,O;D	O,O;A(I)(O),O;N	O,a0;C	g,Z;X	a6;a0:K$328,J,Z;D	Z,Z;A(I)(Z),Z;V$1,O,O;X	ah;a1:C	J,H;X	a4;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	O,J;a4:K$8,J,O;D	O,O;A(I)(O),O;S	L,O;AG	EQ,Z;w	a5;N	O,a3;a5:C	H,J;a6:N	Z,a2;C	·_consts+8(SB),L;A(I)(L),L;S	L,J;w	a2;K$16,L,O;D	O,O;f(I)(O),O;AC$0,O,a9;K$312,J,O;D	O,O;A(I)(O),O;Y	O,a7;K$328,J,Z;D	Z,Z;A(I)(Z),Z;V$1,O,O;X	ae;a7:C	g,Z;X	aa;a8:C	O,J;a9:K$8,J,O;D	O,O;A(I)(O),O;S	L,O;AG	EQ,Z;w	aa;N	O,a8;aa:N	Z,a2
C	F,m+0(FP)
C$1,H;C$8587038,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13872(SB)
C	m+0(FP),I
A	40(I),I;N	I,ab;M Hp12(SB);X	ac;ab:C	g,F
A F,r0+16(FP)
W(U)
ac:X	ac;ad:K$4,Z,Z;V$1,O,O;ae:D	Z,d;A(I)(d),d;S	L,d;AG	EQ,d;w	af;N	O,ad;C	d,Z;X	aa;af:C	d,Z;X	aa;ag:K$4,Z,Z;V$1,O,O;ah:D	Z,d;A(I)(d),d;S	L,d;AG	EQ,d;w	ai;N	O,ag;C	J,H;C	d,Z;X	a5;ai:C	J,H;C	d,Z;X	a5

TEXT ·Fn12956(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;D	H,L;C	L,80a;A	J,(I)(L);K$4,J,O;D	O,O;K$8,J,Z;D	Z,Z;A(I)(Z),Z;K	H,Z,d;K$8,d,c;D	c,c;f(I)(c),c;A(I)(O),O;N	c,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
A	O,76a;C	H,J;C	Z,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn12090(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),J
A	76a,O;C$28089048,d;a0:K$12,J,L;D	L,L;A(I)(L),I;K	H,I,H;C	O,J;C	d,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13684(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	80a,J;A(H)(J),H;K$28,H,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn13006(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;A	80(F),L;A	L,40a;V$16,L,O;A	O,44a;A	O,80(F);K$8,J,Z;D	Z,Z;f(I)(Z),Z;N	Z,a0
A	G,l2+16(FP)
C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn12084(SB)
C	m+0(FP),F
A	40(F),J;N	J,al;C	32(F),I
A	l0+8(FP),H
A	l2+16(FP),G
A	40a,L;A	44a,O;a0:K$8,H,Z;D	Z,Z;f(I)(Z),d;N	d,a1;C	Z,48a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn12086(SB)
C	m+0(FP),F
A	40(F),J;N	J,al;C	32(F),I
A	l0+8(FP),H
A	40a,L;A	44a,O;C	48a,Z;a1:C	·_consts+368(SB),G;A(I)(G),G;N	G,ak;f(I)(Z),G;S$10,G;n	a2;D	H,Z;A(I)(Z),Z;K$16,Z,d;D	d,d;f(I)(d),G;K$8,Z,H;a2:v$255,G,G;V$2,G,G;A	G,G;r$17,G;AS	ai;C$·Fn13006_jt248(SB),J;D G,AD;C(J)(AD<<3),AD;X(AD);AF$0xD280015B;AF$0xF2B8A69B;AF$0xF2C473FB;X a3;AF$0xD281EC3B;AF$0xF2B8A6FB;AF$0xF2D473FB;X a4;AF$0xD293531B;AF$0xF2B8A17B;AF$0xF2D273FB;X a5;AF$0xD28EDA7B;AF$0xF2B94CFB;AF$0xF2C6D3FB;X a6;AF$0xD292089B;AF$0xF2B94C9B;AF$0xF2D9D3FB;X a7;AF$0xD2901DBB;AF$0xF2B94C3B;AF$0xF2C9D3FB;X a8;AF$0xD28D595B;AF$0xF2B94BDB;AF$0xF2D953FB;X a9;AF$0xD29E197B;AF$0xF2B949FB;AF$0xF2D8D3FB;X aa;AF$0xD298CDDB;AF$0xF2BC5F5B;AF$0xF2C2B3FB;X af;AF$0xD295AB9B;AF$0xF2B949BB;AF$0xF2D7D3FB;X ab;AF$0xD28D2BDB;AF$0xF2BC5DFB;AF$0xF2D333FB;X ac;AF$0xD28BB0BB;AF$0xF2BC5E5B;AF$0xF2C133FB;X ad;AF$0xD285F01B;AF$0xF2BC5D3B;AF$0xF2D133FB;X ae;AF$0xD2971ADB;AF$0xF2BC5F5B;AF$0xF2C1B3FB;X ag;AF$0xD28D9B9B;AF$0xF2BC5EBB;AF$0xF2D133FB;X ah;a3:C$8905609,H;X	aj;a4:C$8879606,H;X	aj;a5:C$8482294,H;X	aj;a6:C$8524692,H;X	aj;a7:C$8850815,H;X	aj;a8:C$8423666,H;X	aj;a9:D	H,G;A(I)(G),G;K$16,G,G;D	G,G;A(I)(G),G;K$4,G,G;D	G,G;A(I)(G),G;K$20,G,G;C	G,H;X	aj;aa:C$8987399,H;X	aj;ab:C$8952984,H;X	aj;ac:C$8952703,H;X	aj;ad:C$9017202,H;X	aj;ae:C$9023364,H;X	aj;af:M Hp12(SB);X	am;ag:C$8787396,H;X	aj;ah:C$8524527,H;X	aj;ai:C$8793884,H;aj:D	O,G;A	H,(I)(G);C$8751861,H;C	O,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13878(SB)
C	m+0(FP),G
A	40(G),I;N	I,al;C	G,F;A	40a,L;ak:A	L,80(F)
W(U)
al:
W(U)
am:X	am

TEXT ·Fn13249(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;K$48,H,L;D	L,L;A(I)(L),H;K$64,H,L;D	L,L;f(I)(L),L;N	L,a0;K$48,H,L;D	L,L;A(I)(L),L;Y	L,a0;K$136,H,L;D	L,L;A(I)(L),L;N	L,a0;A	H,68a;C F,8a;A H,16a;M ·gcasmFwdFn13228(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),I;A	68a,L;K$204,L,O;D	O,O;f(I)(O),Z;AH$4,Z,Z;l	Z,(I)(O);C	L,H;a0:K$204,H,L;D	L,L;f(I)(L),I;AK$2,I,a2;C	g,H;C$8708624,J;C	g,G;C F,8a;Q(H,J),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a2;a1:
W(U)
a2:
W(U)

TEXT ·Fn13256(SB),$48-12
E
C m+0(FP),F
l(F),AD;C F,8a;M ·gcasmFwdFn11440(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;Y	J,a0;C	g,F
A F,r0+8(FP)
W(U)
a0:C	32(H),H;K$48,F,J;D	J,J;C$501,G;A	G,(H)(J);K$40,F,J;D	J,J;C$-9223372036854775808,G;C	G,(H)(J);K$20,F,J;D	J,J;C	g,(H)(J);K$16,F,J;D	J,J;C$23707240,G;A	G,(H)(J);K$8,F,J;D	J,J;C$-8589934584,G;C	G,(H)(J);D	F,J;C$30064771073,G;C	G,(H)(J);K$28,F,J;D	J,J;C$1,G;C	G,(H)(J)
A F,r0+8(FP)
W(U)

TEXT ·Fn13272(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$8,H,G;D	G,G;A(J)(G),I;AC$5,I,a6;K$24,H,L;D	L,L;K$20,H,O;D	O,O;A(J)(L),L;A(J)(O),O;Y	O,a5;K$16,H,H;D	H,H;AY$5,O,Z;A(J)(H),H;V$32,Z,d;AC$5,d,a0;C	L,F;C	H,d;X	a4;a0:K$8,H,d;D	d,d;f(J)(d),d;S$12,d;w	a1;C	L,F;X	a3;a1:D	H,d;A(J)(d),d;K$8,d,d;D	d,d;f(J)(d),d;Y	d,a2;C	L,F;X	a3;a2:V$1,L,d;C	L,F;C	d,L;a3:K$32,H,d;C	d,c;C	H,d;C	c,H;a4:S$32,Z;n	ai;X	ag;a5:C	L,F;X	ag;a6:C$28089216,G;S	G,H;n	aa;s	·_consts+632(SB),(H,G);A(J)(H),H;A(J)(G),G;Y	G,ac;C	·_consts+648(SB),I;AY$5,G,L;A(J)(I),I;V$32,L,O;AC$5,O,a7;C	I,F;X	a9;a7:K$8,I,O;D	O,O;f(J)(O),O;S$12,O;n	a8;D	I,O;A(J)(O),O;K$8,O,O;D	O,O;f(J)(O),O;N	O,a8;V$1,H,H;a8:K$32,I,O;C	I,F;C	O,I;a9:S$32,L;n	ad;X	ac;aa:K$24,H,H;D	H,H;A(J)(H),H;ab:C	H,F
A F,r0+16(FP)
W(U)
ac:C	H,F
A F,r0+16(FP)
W(U)
ad:K$8,I,L;D	L,L;f(J)(L),L;S$12,L;n	ae;D	I,L;A(J)(L),L;K$8,L,L;D	L,L;f(J)(L),L;N	L,ae;V$1,H,H;ae:K$40,I,L;D	L,L;f(J)(L),L;S$12,L;n	af;K$32,I,L;D	L,L;A(J)(L),L;K$8,L,L;D	L,L;f(J)(L),L;N	L,af;V$1,H,H;af:K$64,I,I;K	G<<5,F,L;S	I,L;n	ad;X	ac;ag:S	F,L;w	ah;C	L,H;X	ab;ah:v$-33,I,H;A	H,(J)(G);C	L,F
A F,r0+16(FP)
W(U)
ai:K$8,H,Z;D	Z,Z;f(J)(Z),Z;S$12,Z;n	aj;D	H,Z;A(J)(Z),Z;K$8,Z,Z;D	Z,Z;f(J)(Z),Z;N	Z,aj;V$1,L,L;aj:K$40,H,Z;D	Z,Z;f(J)(Z),Z;S$12,Z;n	ak;K$32,H,Z;D	Z,Z;A(J)(Z),Z;K$8,Z,Z;D	Z,Z;f(J)(Z),Z;N	Z,ak;V$1,L,L;ak:K$64,H,H;K	O<<5,d,Z;S	H,Z;n	ai;X	ag

TEXT ·Fn13328(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C	32(F),G;K$16,H,I;D	I,I;A(G)(I),I;K$12,H,H;D	H,H;A(G)(H),H;AH	J,H,H;K	H<<2,I,H;D	H,H;A(G)(H),H;AM$1,H;n	a1;a0:C	g,F
A F,r0+24(FP)
W(U)
a1:K	I,H,F;K$16,F,H;D	H,H;C(G)(H),H;r	H,J;n	a2;K$24,F,H;D	H,H;A(G)(H),H;Y	H,a3;a2:K$12,F,H;D	H,H;A(G)(H),H;AM$1,H;n	a1;X	a0;a3:
A F,r0+24(FP)
W(U)

TEXT ·Fn13339(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;D	H,G;C(F)(G),I;D	J,L;C(F)(L),O;C	O,(F)(G);K$8,H,G;D	G,G;C(F)(G),O;K$8,J,Z;D	Z,Z;C(F)(Z),d;C	d,(F)(G);K$16,H,H;D	H,H;C(F)(H),G;K$16,J,J;D	J,J;C(F)(J),d;C	d,(F)(H);C	G,(F)(J);C	O,(F)(Z);C	I,(F)(L)
W(U)

TEXT ·Fn13399(SB),$48-8
E
C m+0(FP),F
l(F),AD;C$28093456,H;C F,8a;A H,16a;M ·gcasmFwdFn13757(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J;C	·_consts+656(SB),G;A(J)(G),H;Y	H,a1;K$4,H,G;D	G,G;A(J)(G),G;AK$6,G,a1;D	H,I;A(J)(I),L;V$1,L,O;A	O,(J)(I);S$1,L;n	a1;AK$7,G,a2;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a1;a0:
W(U)
a1:
W(U)
a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
W(U)

TEXT ·Fn13463(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),L;V$32,I,I;A	I,80(F);K$64,H,I;D	I,I;A(L)(I),I;K$28,I,I;D	I,I;A(L)(I),I;Y	I,a1;s	56(F),(L,O);r	O,I;AA	a4;K	I<<4,L,I;s(I),(I,q);C	Ty7(SB),L;r	L,I;n	a3
C	F,m+0(FP)
C(q),I;M(I)
C	m+0(FP),I
A	40(I),L;Y	L,a2;C	g,F
A F,r0+24(FP)
W(U)
a1:D	G,H;A	g,(L)(H);D	J,H;A	g,(L)(H);C	F,I;C	g,F;a2:A	80(I),H;K$32,H,H;A	H,80(I)
A F,r0+24(FP)
W(U)
a3:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn13497(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;X	a1;a0:C	F,H;C	J,F;a1:A	H,60a;C F,8a;A H,16a;M ·gcasmFwdFn13494(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a5;C	32(J),G;Y	F,a2;K$12,F,I;D	I,I;A(G)(I),I;C$1073741823,L;S	L,I;AS	a0;K$24,F,I;D	I,I;A(G)(I),G;N	G,a3;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn13538(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;N	J,a5;C	F,G;X	a3;a2:A	60a,H;K$24,H,H;D	H,H;A(G)(H),G;Y	G,a4;a3:C	G,F
A F,r0+16(FP)
W(U)
a4:C	H,64a;C	J,F;C F,8a;M ·gcasmFwdFn13254(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a5;C	32(H),H;C	64a,J;A	F,(H)(J)
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn13630(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;D	H,G;A(F)(G),I;D	J,L;A(F)(L),O;A	O,(F)(G);K$4,H,G;D	G,G;A(F)(G),O;K$4,J,Z;D	Z,Z;A(F)(Z),d;A	d,(F)(G);K$8,H,H;D	H,H;A(F)(H),G;K$8,J,J;D	J,J;A(F)(J),d;A	d,(F)(H);A	I,(F)(L);A	O,(F)(Z);A	G,(F)(J)
W(U)

TEXT ·Fn13699(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$312,H,I;D	I,I;A(G)(I),I;Y	I,a0;K$328,H,H;D	H,H;A(G)(H),H;V$1,I,I;X	a2;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:K$4,H,H;V$1,I,I;a2:D	H,L;A(G)(L),L;S	L,J;w	a3;N	I,a1;a3:AG	EQ,F
A F,r0+16(FP)
W(U)

TEXT ·Fn13708(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;K$1,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0;C	32(J),H
A	l1+12(FP),J
Y	J,a1
A	l0+8(FP),G
C	F,I;C	G,L;X	a3;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:K	J,F,J;D	J,J;l	g,(H)(J)
A F,r0+16(FP)
W(U)
a2:K$1,F,F;a3:D	G,O;f(H)(O),O;C	·_consts+664(SB),Z;K	Z,O,O;D	O,O;f(H)(O),O;D	F,Z;l	O,(H)(Z);K$1,G,G;K	L,J,O;S	O,G;Ag	a2;C	I,F;X	a1

TEXT ·Fn13714(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
l(F),AD;S	H,G;w	a1;S	J,I;u	HI,J,I,O;S	O,L;u	LO,L,O,O;Y	O,a0;C	32(F),Z;X	a5;a0:C	g,F;X	a2;a1:C	g,F
A F,r0+32(FP)
W(U)
a2:N	F,a3;S	I,L;u	LO,L,I,H;S	H,J;C$-1,G;C$1,I;u	LO,G,I,G;S	J,L;u	LO,L,J,J;S	H,J;u	NE,G,g,F;a3:
A F,r0+32(FP)
W(U)
a4:V$1,O,O;K$1,H,H;K$1,G,G;a5:D	H,d;f(Z)(d),d;D	G,c;f(Z)(c),c;S	d,c;n	a6;S$1,O;n	a4;C	g,F;X	a2;a6:V	c,d,F;X	a2

TEXT ·Fn13732(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;K$48,H,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4
A	l0+8(FP),J
K$88,J,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4;C	32(F),J
A	l0+8(FP),G
K$129,G,I;D	I,I;f(J)(I),I;Y	I,a0;K$120,G,I;D	I,I;A(J)(I),L;D	L,L;A(J)(L),O;V$1,O,Z;A	Z,(J)(L);S$1,O;n	a0;A(J)(I),H;C F,8a;A H,16a;M ·gcasmFwdFn13802(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4
A	l0+8(FP),G
a0:K$136,G,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4;C	32(F),J
A	l0+8(FP),G
K$112,G,G;D	G,G;A(J)(G),H;C	·_consts+408(SB),G;A(J)(G),G;AY$2,H,I;K	I<<1,I,I;K	I,G,G;D	G,L;A(J)(L),O;V$1,O,Z;AM$3,Z;AS	a1;K$10,O,O;D	O,O;f(J)(O),Z;S$255,Z;w	a1;V$1,Z,Z;l	Z,(J)(O);a1:A	g,(J)(L);K$8,G,G;D	G,G;A(J)(G),G;S	H,G;w	a2;A	I,52a;A	H,48a;C F,8a;A H,16a;M ·gcasmFwdFn13277(SB)
C	m+0(FP),J
C	32(J),J;A	48a,H;A	52a,I;a2:C	·_consts+672(SB),F;A(J)(F),G;V$1,G,G;S	G,H;n	a5;Y	H,a3;C	·_consts+408(SB),G;A(J)(G),G;K	I,G,G;V$12,G,G;X	a8;a3:C	g,H;X	a6;a4:
W(U)
a5:
W(U)
a6:A	H,(J)(F);X	a5;a7:V$1,H,H;V$12,G,G;a8:D	G,I;A(J)(I),I;N	I,a6;S$1,H;n	a7;C	g,H;X	a6

TEXT ·Fn13774(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	G,a0;C	32(F),F;X	a2;a0:
W(U)
a1:V$1,G,G;K$2,H,H;K$1,J,J;a2:D	J,I;f(F)(I),L;D	L,L;C	·_consts+680(SB),O;K	L>>4,O,L;D	L,L;f(F)(L),L;D	H,O;l	L,(F)(O);f(F)(I),I;v$15,I,I;C	·_consts+680(SB),L;K	L,I,I;D	I,I;f(F)(I),I;K$1,H,L;D	L,L;l	I,(F)(L);S$1,G;n	a1;X	a0

TEXT ·Fn13827(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,G;A	G,80(F);K$28,H,O;D	O,O;A(I)(O),H;V$12,L,O;D	O,O;V$8,L,Z;A	Z,(I)(O);D	G,O;V$4,L,L;A	L,(I)(O);C$8391203,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;AM$1,F;w	a1;C	32(I),L
A	l0+8(FP),O
K$16,O,O;D	O,O;A(L)(O),H;A	68a,O;V$4,O,Z;D	Z,Z;A(L)(Z),J;V$8,O,O;D	O,O;A(L)(O),G;C	I,F;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13828(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a1;a0:
W(U)
a1:A	68a,F;A	F,80(I)
W(U)

TEXT ·Fn13869(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
l(F),AD;C	g,H;C	I,J;C	L,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13851(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;A	F,68a
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
C	F,L;C	I,F;C	L,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn13865(SB)
C	m+0(FP),F
A	40(F),L;N	L,a0;C	32(F),J;A	68a,H;K$4,H,G;D	G,G;A(J)(G),G;AK$6,G,a1;D	H,I;A(J)(I),L;V$1,L,O;A	O,(J)(I);S$1,L;n	a1;AK$7,G,a2;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a1;a0:
W(U)
a1:
W(U)
a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
W(U)

TEXT ·Fn13888(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),G;D	H,I;A(G)(I),G;C	J,H;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13420(SB);C 24a,F
A	l3+20(FP),G
A	l2+16(FP),I
K	I,G,G
C	m+0(FP),I
A	40(I),L;N	L,a2
A	l5+28(FP),L
V$3,L,L;C	32(I),O;AM$3,L;AS	a0;D	G,L;C(O)(L),L;r	L,F;w	a0;AH	F,L,L;AK$63,L,a1;a0:D	G,H;C	F,(O)(H);C	g,F
A F,r0+32(FP)
W(U)
a1:C	I,F;C$2,H;C$8815141,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13870(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:C	g,F
A F,r0+32(FP)
W(U)
a3:C$-1,F
A F,r0+32(FP)
W(U)

TEXT ·Fn13890(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);s	·_consts+688(SB),(G,L);f(I)(L),L;A(I)(G),G;Y	L,a1;s	56(F),(I,L);r	L,G;AA	a7;K	G<<4,I,G;s(G),(G,q);C	Ty0(SB),H;r	H,G;n	a6;C(q),G;C$8768012,H;C$2,J;M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a3;X	a2;a1:s	56(F),(I,L);r	L,G;AA	a5;K	G<<4,I,G;s(G),(G,q);C	Ty0(SB),H;r	H,G;n	a4;C(q),G;C$8867569,H;C$3,J;M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a3;a2:
W(U)
a3:A	80(G),F;K$32,F,F;A	F,80(G)
W(U)
a4:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:X	a8

TEXT ·Fn13959(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+704(SB),G;K	H,G,G;D	G,G;A(J)(G),G;N	G,a5;a0:C	·_consts+712(SB),G;K	H,G,G;D	G,G;A(J)(G),G;N	G,a3;a1:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
W(U)
a2:
C	m+0(FP),I
C	32(I),J;C	I,F;A	48a,G;a3:K$8,G,I;D	I,I;A(J)(I),J;A	J,48a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);A	48a,F;N	F,a2
C	m+0(FP),F
A	l0+8(FP),H
X	a1;a4:C	H,G;a5:K$4,G,I;D	I,I;A(J)(I),J;A	J,52a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;A	52a,H;N	H,a4
A	l0+8(FP),H
X	a0

TEXT ·Fn13966(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;v$127,I,O;K	O<<2,H,H;C	·_consts+720(SB),O;K	H,O,H;D	H,H;A(L)(H),H;N	H,a1;a0:C	g,F
A F,r0+24(FP)
W(U)
a1:D	H,O;A(L)(O),O;S	O,I;n	a7;K$4,H,O;D	O,O;A(L)(O),O;S	O,G;n	a7;K$8,H,O;D	O,O;A(L)(O),O;N	G,a2;C	g,F;X	a6;a2:C	J,F;C	G,Z;X	a4;a3:V$1,G,G;K$1,O,O;K$1,J,J;a4:D	O,d;f(L)(d),d;D	J,c;f(L)(c),c;S	d,c;n	a5;S$1,G;n	a3;C	F,J;C	Z,G;C	g,F;X	a6;a5:V	c,d,J;C	Z,G;C	J,O;C	F,J;C	O,F;a6:Y	F,a8;a7:K$20,H,H;D	H,H;A(L)(H),H;N	H,a1;X	a0;a8:K$16,H,H;D	H,H;A(L)(H),F
A F,r0+24(FP)
W(U)

TEXT ·Fn13981(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$15,H;C$28117620,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn14121(SB);A 32a,F
C	m+0(FP),F
C	32(F),I;C	·_consts+728(SB),L;A(I)(L),I;C	g,L;V	I,L,H;C$15,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn14081(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),J;C	·_consts+736(SB),G;f(J)(G),G;N	G,a0;C	·_consts+744(SB),G;f(J)(G),G;AK$0,G,a1;a0:C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn37753(SB);M Hp12(SB);X	a3;a1:C	·_consts+752(SB),F;C$1,H;A	H,(J)(F)
W(U)
a2:
W(U)
a3:X	a3

TEXT ·Fn13986(SB),$64-12
E
C m+0(FP),F
C	32(F),H;C	·_consts+760(SB),J;f(H)(J),H;S$1,H;n	a3
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn13957(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C	32(H),G;Y	F,a0;C	·_consts+736(SB),I;f(G)(I),I;Y	I,a3;C	·_consts+776(SB),I;A(G)(I),G;C	H,F;C	G,H;C	g,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13965(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;Y	F,a1;X	a3;a0:C	·_consts+768(SB),J;A(G)(J),J;C	H,F;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37926(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;AM$1,F;n	a3;C	J,G;a1:C	G,F;C F,8a;M ·gcasmFwdFn10920(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:C	g,F
A F,r0+8(FP)
W(U)
a3:C	g,F
A F,r0+8(FP)
W(U)

TEXT ·Fn14074(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C	G,64a;A(J)(G),I;S$0,I;Ac	a0
A	H,l0+8(FP)
C$12,I;C	g,L;X	a2;a0:K$8,H,G;D	G,G;C	G,56a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J;C	56a,G;A	g,(J)(G);C	64a,G;C	g,(J)(G)
W(U)
a1:A	52a,O;K$24,O,O
A	l0+8(FP),H
C	O,I;C	G,L;a2:A	L,48a;A	I,52a;K$8,H,G;D	G,G;A(J)(G),G;K	G,I,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;A	48a,G;K$1,G,G;C	64a,I;A(J)(I),L;S	G,L;AW	a1
A	l0+8(FP),H
X	a0

TEXT ·Fn14108(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;A	80(F),I;V$16,I,L;A	L,80(F);C	·_consts+784(SB),L;A(G)(L),L;AK$31,H,a0;S	L,H;Av	a1;a0:AC$31,H,a3;C	g,O;X	a8;a1:C	·_consts+792(SB),O;A(G)(O),O;Y	O,a3;AY$2,H,Z;K	Z<<2,Z,Z;K	O,Z,O;D	O,Z;A(G)(Z),Z;AK$31,Z,a2;C	Z,H;X	a3;a2:K$8,O,O;D	O,O;f(G)(O),O;S$1,O;w	a7;a3:S	L,H;Av	a4;C	g,O;X	a8;a4:C	·_consts+792(SB),L;A(G)(L),L;N	L,a5;C	g,O;X	a8;a5:AY$2,H,O;K	O<<2,O,O;K	L,O,L;K$12,L,O;D	O,O;A(G)(O),O;N	O,a6;C	g,O;X	a8;a6:K$16,L,L;D	L,L;A(G)(L),L;V$4,I,Z;D	Z,Z;A	L,(G)(Z);X	a8;a7:C	·_consts+800(SB),L;C$8,O;A	O,(G)(L);C	g,O;a8:N	O,a9;C$8,H;X	aa;a9:
C	F,m+0(FP)
A	J,l1+12(FP)
A	I,80a;A	O,84a;C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),H
s	120(H),(J,G);C	288(J),J
A	l1+12(FP),I
C	F,L;C	G,F;C	J,O;A	84a,J;C	L,G;M(O);Y	F,ab
C	m+0(FP),H
C	32(H),G;A	80a,I;C	F,J;C	H,F;C	J,H;aa:C	·_consts+800(SB),J;A	H,(G)(J);C$-1,H;X	ac;ab:
C	m+0(FP),F
A	80a,I;C	g,H;ac:A	I,80(F);C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn14162(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),G;S$0,G;Ac	a1;K$12,H,H;D	H,H;A(J)(H),H;D	H,I;D(J)(I),I;S$1,G;w	a0;K$4,H,L;D	L,L;D(J)(L),L;AH	L<<28,I,I;S$2,G;w	a0;K$8,H,H;D	H,H;D(J)(H),H;AH	H<<56,I,I;a0:C	I,F
C F,r0+16(FP)
W(U)
a1:C	g,F
C F,r0+16(FP)
W(U)

TEXT ·Fn14177(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	G,L;A(I)(L),L;D	J,O;A(I)(O),I;K	I,L,I;C$76695843,L;r	L,I;Av	a0;C	F,G;X	a3;a0:S	J,G;n	a1;C	H,G;C	J,H;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn31622(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a2;X	a5;a1:C	H,I;C	J,H;C	G,J;C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn31618(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a5;C	I,G;a2:Y	F,a6;AM$2,F;w	a4;a3:C	G,F;C F,8a;M ·gcasmFwdFn14151(SB)
C	m+0(FP),H
A	40(H),H;N	H,a5;M Hp12(SB);X	a8;a4:C	G,F;C$9722699,H;C F,8a;A H,16a;M ·gcasmFwdFn14149(SB)
C	m+0(FP),J
A	40(J),J;N	J,a5;M Hp12(SB);X	a7;a5:
W(U)
a6:
W(U)
a7:X	a7;a8:X	a8

TEXT ·Fn14289(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;C$28158944,G;X	a1;a0:C	I,G;a1:D	G,G;A(J)(G),I;Y	I,a2;K$20,I,L;D	L,L;A(J)(L),L;S	L,H;n	a0
C	F,m+0(FP)
A	I,52a;D	I,I;A(J)(I),I;A	I,(J)(G);C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);C	g,F
A F,r0+16(FP)
W(U)
a2:C	·_consts+800(SB),H;C$28,G;A	G,(J)(H);C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn14322(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn14323(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),J
A	l0+8(FP),G
K$8,G,G;D	G,G;f(J)(G),G;C	·_consts+368(SB),I;A(J)(I),J;S$0,J;AG	NE,J;AH	J,G,J;AC$0,J,a3;A	J,68a
A	l1+12(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),I
A	l1+12(FP),L
K$8,L,L;D	L,L;C$1,O;A	O,(I)(L);C	·_consts+368(SB),L;A(I)(L),I;Y	I,a0;A	68a,J;X	a3;a0:C	g,H;C$8721088,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:A	68a,J;a3:As	J,H;v$1,H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn14326(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+808(SB),I;A(G)(I),I;Y	I,a2;K$8,H,L;D	L,L;D(G)(L),L;K$8,I,O;D	O,O;f(G)(O),O;C	L,J;AK$2,O,a0;K$16,I,O;D	O,O;A(G)(O),O;K$12,I,Z;D	Z,Z;A(G)(Z),Z;AH	L,Z,L;K	L<<2,O,L;D	L,L;A(G)(L),L;AM$1,L;n	a5;C	g,L;X	a4;a0:K$20,I,O;D	O,O;D(G)(O),O;r	J,O;Ak	a1;K$16,I,O;D	O,O;A(G)(O),O;K	L<<4,O,L;K$8,L,O;D	O,O;f(G)(O),O;N	O,a4;a1:C	g,L;X	a4;a2:C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3
W(U)
a3:
W(U)
a4:Y	L,a2
A	H,l0+8(FP)
D	L,L;C(G)(L),G;C	G,64a;C	I,H;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),G;C	·_consts+816(SB),I;A(G)(I),H;C	64a,J;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),H
A	40(H),G;N	G,a3;s	120(H),(G,F);C	272(G),G;C	64a,J;M(G)
C	m+0(FP),F
A	l0+8(FP),H
X	a2;a5:K	O,L,L;K$16,L,Z;D	Z,Z;C(G)(Z),Z;r	Z,J;n	a6;K$24,L,Z;D	Z,Z;A(G)(Z),Z;Y	Z,a4;a6:K$12,L,L;D	L,L;A(G)(L),L;AM$1,L;n	a5;C	g,L;X	a4

TEXT ·Fn14376(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;K$60,H,O;D	O,O;A(L)(O),Z;K$56,H,d;D	d,d;A(L)(d),d;S	Z,d;n	a0;C	g,G;X	a2;a0:V	Z,d,d;S	d,G;u	LO,G,d,G;Y	G,a1
A	I,l3+20(FP)
C	L,80a;C	O,72a;A	G,68a;C	J,H;C	Z,J;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	68a,G
A	l3+20(FP),I
C	80a,L;C	72a,O;a1:A(L)(O),H;K	G,H,H;A	H,(L)(O);a2:D	I,H;A	G,(L)(H);C$1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn14442(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
C	32(J),J
A	l0+8(FP),G
K	G,F,G
A	l1+12(FP),I
D	I,L;f(J)(L),L;D	G,O;l	L,(J)(O);Y	L,a0;C	g,F;X	a2;a0:
W(U)
a1:K$1,F,F;a2:K	I,F,H;K$1,H,H;D	H,H;f(J)(H),H;K	G,F,L;K$1,L,L;D	L,L;l	H,(J)(L);N	H,a1
W(U)

TEXT ·Fn14453(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),O;A	80(F),Z;A	Z,92a;V$16,Z,d;A	d,80(F);V$8,Z,d;D	d,d;C	d,96a;A	g,(O)(d);D	H,d;l(O)(d),J;V$4,Z,O;K$1,H,G;V$8,Z,L;C	O,H;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn14451(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;Y	Z,a0;C	g,F
A F,r0+16(FP)
W(U)
a0:C	32(O),H;A	92a,J;V$4,J,G;D	G,G;A(H)(G),G
A	l1+12(FP),I
D	I,I;S$0,F;C$65533,L;u	NE,L,G,G;A	G,(H)(I);C	96a,G;A(H)(G),H;A	J,80(O);V$1,H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn14454(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;A	80(F),O;A	O,76a;V$16,O,Z;A	Z,80(F);V$4,O,Z;D	Z,Z;C	Z,80a;A	g,(L)(Z);V$4,O,I;C	g,G;C	H,L;C	J,H;C	L,J;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn14452(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a2;C	32(L),H;N	F,a0;C	80a,J;A(H)(J),H
A	l0+8(FP),J
X	a1;a0:
A	l0+8(FP),J
K$2,J,G;D	G,G;C$-67,I;l	I,(H)(G);D	J,G;C$-16401,I;AP	I,(H)(G);C$3,H;a1:A	76a,G;A	G,80(L);K	J,H,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn14465(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$8,H,G;D	G,G;A(I)(G),L;K$12,H,O;D	O,O;D	L,Z;A(I)(Z),Z;K$8,Z,Z;D	Z,Z;A(I)(Z),Z;s	56(F),(d,c);A(I)(O),J;r	c,Z;AA	a6;K	Z<<4,d,I;s(I),(I,q);C	Ty6(SB),O;r	O,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(q),G;C	L,H;M(G)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),G;C	32a,I;A(G)(I),H;D	H,I;A(G)(I),I;K$8,I,I;D	I,I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a4;K	G<<4,I,G;s(G),(G,q);C	Ty6(SB),I;r	I,G;n	a3;C(q),G
A	l0+8(FP),J
M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a2;a1:
W(U)
a2:A	80(G),F;K$32,F,F;A	F,80(G)
W(U)
a3:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	I,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn14480(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C$23818008,F;C$8860603,I;X	a1;a0:K$12,F,F;a1:D	F,L;A(G)(L),L;S	L,H;n	a2;V$4,F,L;D	L,L;A(G)(L),L;Aa	J,L;n	a3;a2:K$4,F,I;D	I,I;A(G)(I),I;N	I,a0;C	g,I;a3:C	I,F
A F,r0+16(FP)
W(U)

TEXT ·Fn14533(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;K$4,H,G;D	G,G;A(F)(G),I;K$4,J,L;D	L,L;A	I,(F)(L);A	J,(F)(G);K$8,J,G;D	G,G;A	H,(F)(G);D	H,G;A(F)(G),G;D	J,I;A	G,(F)(I);A(F)(L),I;Y	I,a0;K$8,I,I;D	I,I;A	J,(F)(I);a0:K$12,G,G;D	G,G;A(F)(G),I;S	I,H;n	a1;A	J,(F)(G);a1:
W(U)

TEXT ·Fn14630(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
l(F),AD;C F,8a;A H,16a;M ·gcasmFwdFn14741(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;A	F,68a;C	32(J),G;K$16,F,I;D	I,I;C$34,L;A	L,(G)(I);C	·_consts+824(SB),I
A	l0+8(FP),L
K	L,I,I;D	I,I;A(G)(I),H;C	J,F
A	l2+16(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn14437(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),I;A	68a,L;K$20,L,O;D	O,O;A	F,(I)(O)
A	l3+20(FP),F
N	F,a0;C	g,F;X	a1;a0:C	·_consts+824(SB),L
A	l0+8(FP),O
K	O,L,L;D	L,L;A(I)(L),H;C	F,J;C	G,F;C F,8a;Q(H,J),16a;M ·gcasmFwdFn14437(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),I;A	68a,L;a1:K$24,L,L;D	L,L;A	F,(I)(L)
A	l0+8(FP),H
K$1644,H,J;C	G,F
A	l2+16(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn14628(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;C	32(I),H;A	68a,J;K$4,J,G;D	G,G;A	F,(H)(G)
A	l1+12(FP),G
K$20,G,I;D	I,I;A(H)(I),I;N	I,a4;K$20,G,G;D	G,G;A	J,(H)(G);X	a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	J,F
A F,r0+24(FP)
W(U)
a4:D	I,G;A(H)(G),I;N	I,a4;A	J,(H)(G);X	a3

TEXT ·Fn14679(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);K$12,J,G;D	G,G;A(I)(G),G;Y	G,a4
A	H,l0+8(FP)
A	J,l1+12(FP)
X	a2;a1:C	G,F
A	l0+8(FP),H
C	I,G;a2:C	G,J;C F,8a;Q(H,J),16a;M ·Fn14679(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a5;Y	F,a3;C	32(G),I;K$8,F,L;D	L,L;A(I)(L),I;N	I,a1;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
X	a4;a3:C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
a4:C F,8a;Q(H,J),16a;M ·gcasmFwdFn14681(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a5;A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:X	a6

TEXT ·Fn14718(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;A(I)(G),G;D	G,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a5;K	G<<4,I,G;s(G),(G,q);C	Ty0(SB),I;r	I,G;n	a4
C	F,m+0(FP)
A	J,l1+12(FP)
C(q),G;C$68,J;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a3;A	F,76a;C	32(G),I;C	I,80a;C	F,H;C	g,J;C	G,F;C$68,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l1+12(FP),F
Y	F,a1;D	F,H;C	80a,J;C(J)(H),H;A	76a,F;K$48,F,G;D	G,G;C	H,(J)(G);X	a2;a1:A	76a,F;C	80a,J;a2:K$44,F,H;D	H,H;C$4,G;A	G,(J)(H)
C	m+0(FP),H
A	80(H),J;K$32,J,J;A	J,80(H)
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)
a4:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn14724(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;K$124,H,I;D	I,I;A(G)(I),I;D	I,L;A(G)(L),L;D	L,L;A(G)(L),G;s	56(F),(L,O);r	O,G;AA	a3;K	G<<4,L,G;s(G),(G,q);C	Ty0(SB),L;r	L,G;n	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C(q),G;C	I,H;C$68,J;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a0;A	F,68a;C	32(G),I;C	I,80a;C	F,H;C	g,J;C	G,F;C$68,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);A	68a,I;K$44,I,L;D	L,L;C$4,O;C	80a,Z;A	O,(Z)(L)
A	l0+8(FP),H
D	H,L;C(Z)(L),L;K$48,I,O;D	O,O;C	L,(Z)(O);K$92,H,L;D	L,L;C	L,72a;A(Z)(L),L;K$36,I,I;D	I,I;A	L,(Z)(I)
C	m+0(FP),F
C$10,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn14717(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:C	32(I),H;C	72a,J;A(H)(J),J;A	68a,F;K$40,F,G;D	G,G;A	J,(H)(G)
A F,r0+16(FP)
W(U)
a2:C	G,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AE$0

TEXT ·Fn14781(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),d;A	80(F),c;V$16,c,R;A	R,80(F);K$68,H,R;D	R,R;A(d)(R),R;Y	R,a0;K$4,R,P;D	P,P;D	R,R;A(d)(P),P;A(d)(R),R;X	a1;a0:C	g,R;C	g,P;a1:
C	F,m+0(FP)
A	c,100a;V$4,c,c;D	c,c;A	I,(d)(c);C	P,L;C	G,O;C	I,Z;C	J,G;C	R,I;C	g,J;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn14779(SB);A 48a,F
C	m+0(FP),d
A	40(d),c;Y	c,a2;C	g,F
A F,r0+24(FP)
W(U)
a2:A	100a,H;A	H,80(d)
A F,r0+24(FP)
W(U)

TEXT ·Fn14790(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
V$1,J,I;CLZW	J,J;K$32,J,J;C$64,L;V	J,L,J;CLZW	G,G;K$32,G,G;C$65,L;V	G,L,G;CLZW	I,I;K$32,I,I;C$61,L;V	I,L,I;S	J,G;u	HI,J,G,J;S$0,H;C$11,G;u	NE,H,G,H;S	I,H;u	HI,I,H,H;S	J,H;u	LO,J,H,H;S$5,H;C$5,J;u	LS,J,H,H;S$12,H;C$12,J;u	HS,J,H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn150(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,64a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$80,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,60a;C	32(J),G;K$24,F,I;D	I,I;C	g,(G)(I);K$16,F,I;D	I,I;C	g,(G)(I);K$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C	g,(G)(I);K$32,F,H;A	H,56a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,J;K$56,J,G;D	G,G;A	g,(H)(G);C	64a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$64,J,J;K	G<<4,L,O;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:A	56a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,J,J;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,J,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	J,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,J,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,J,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,J,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,J,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,J,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,J,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,O;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,Z;D	Z,Z;C(H)(Z),Z;K$8,J,d;D	d,d;C	Z,(H)(d);D	L,Z;C(H)(Z),Z;D	J,d;C	Z,(H)(d);K$16,J,J;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,J,J;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,Z;D	Z,Z;A(H)(Z),Z;K$8,J,d;D	d,d;A	Z,(H)(d);K$4,J,d;D	d,d;A	G,(H)(d);D	J,G;A	I,(H)(G);Aa$65280,Z;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,J,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,O;n	aa;X	a4

TEXT ·Fn15073(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a9;a0:V$32,G,G;A	G,80(F);Y	H,a3
C	F,m+0(FP)
K$20,H,G;D	G,G;f(L)(G),G;AK$2,G,a1;K$4,H,G;D	G,G;C	·_consts+832(SB),I;A(L)(I),I;s	56(F),(O,Z);A(L)(G),G;r	Z,I;AA	a8;K	I<<4,O,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a7
A	H,l0+8(FP)
C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),L
A	l0+8(FP),H
a1:C	·_consts+832(SB),G;A(L)(G),G;s	56(F),(I,L);r	L,G;AA	a6;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),I;r	I,G;n	a5;C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;Y	G,a4;a2:
W(U)
a3:C	F,J;a4:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a5:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);a9:X	a9

TEXT ·Fn15074(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;N	H,a0;C	g,J;X	a4;a0:N	J,a1;C	g,J;X	a4;a1:C	32(F),G;K$20,H,I;D	I,I;A(G)(I),I;Aa$3,I;w	a2;C	g,J;X	a4;a2:K$8,H,I;D	I,I;A(G)(I),L;S	L,J;Ak	a3;C	g,J;X	a4;a3:V	J,L,L;A	L,(G)(I);D	H,I;A(G)(I),L;K	J,L,L;A	L,(G)(I);K$12,H,H;D	H,H;A(G)(H),I;V	J,I,I;A	I,(G)(H);a4:C	J,F
A F,r0+16(FP)
W(U)

TEXT ·Fn15079(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;N	H,a0;C$-1,F;X	a3;a0:C	32(F),G;K$20,H,I;D	I,I;f(G)(I),I;Aa$7,I;w	a1;C$-1,F;X	a3;a1:K$12,H,I;D	I,I;A(G)(I),I;K$8,H,L;D	L,L;A(G)(L),O;V	O,I,I;S	I,J;Ak	a2;C$-1,F;X	a3;a2:K	O,J,J;A	J,(G)(L);D	H,H;A(G)(H),H;K	H,J,H;D	H,H;l	g,(G)(H);C	g,F;a3:
A F,r0+16(FP)
W(U)

TEXT ·Fn15092(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	aa;a0:V$32,G,G;A	G,80(F);Y	H,a4;K$12,H,G;D	G,G;A(L)(G),G;S$3,G;n	a1;C$16,J;X	a2;a1:C	g,J;a2:K	H,J,G;D	G,G;C	·_consts+832(SB),I;A(L)(I),I;s	56(F),(O,Z);A(L)(G),G;r	Z,I;AA	a9;K	I<<4,O,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a8
C	F,m+0(FP)
A	H,l0+8(FP)
C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a3;C	32(F),G;C	·_consts+832(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a7;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),H;r	H,G;n	a6;C(q),J
A	l0+8(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;Y	G,a5;a3:
W(U)
a4:C	F,J;a5:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a6:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a9:M	Tbnd(SB);aa:AE$0;X	aa

TEXT ·Fn15124(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),O;V$16,O,Z;C	32(F),d;A	Z,80(F);C$9370927,Z;S	Z,H;w	a1;N	H,a0;C$-1,J;X	a2;a0:C	H,J;C$9370927,G;X	ae;a1:C	g,J;a2:Y	J,a4;C$9367206,Z;S	Z,H;w	a6;Y	H,a3;C	H,J;C$9367206,G;X	ab;a3:C$-1,J;X	a7;a4:C$24050604,H;a5:A	O,80(F);C	H,F
A F,r0+16(FP)
W(U)
a6:C	g,J;a7:N	J,a8;C$24050604,H;X	a5;a8:
C	F,m+0(FP)
A	O,100a;V$4,O,L;C$3,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn15122(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;N	Z,a9;C	32(O),J;A	100a,G;V$4,G,I;D	I,I;A(J)(I),H;C	O,F;C	G,O;X	a5;a9:C	g,F
A F,r0+16(FP)
W(U)
aa:K$1,H,H;K$1,G,G;ab:D	H,Z;f(d)(Z),Z;C	·_consts+840(SB),c;K	c,Z,Z;D	Z,Z;f(d)(Z),Z;D	G,R;f(d)(R),R;K	c,R,c;D	c,c;f(d)(c),c;V	c,Z,Z;N	Z,ac;N	R,aa;C	J,H;X	a6;ac:C	J,H;C	Z,J;X	a7;ad:K$1,H,H;K$1,G,G;ae:D	H,Z;f(d)(Z),Z;C	·_consts+840(SB),c;K	c,Z,Z;D	Z,Z;f(d)(Z),Z;D	G,R;f(d)(R),R;K	c,R,c;D	c,c;f(d)(c),c;V	c,Z,Z;N	Z,af;N	R,ad;C	J,H;X	a1;af:C	J,H;C	Z,J;X	a2

TEXT ·Fn15132(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),O;Y	I,a1;D	G,Z;A(O)(Z),d;D	L,L;A(O)(L),c;S	d,c;u	GT,d,c,G;Y	G,a0;C	O,96a;C	Z,88a;A	d,68a;C	L,80a;A	c,76a;A	G,72a;C	J,H;C	I,J;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	76a,I;A	68a,L;S	L,I;A	72a,G;C	80a,L;C	96a,O;C	88a,Z;C	I,c;a0:A	G,(O)(Z);A	G,(O)(L);C$-3,H;u	GT,H,c,F
A F,r0+32(FP)
W(U)
a1:D	L,H;A	g,(O)(H);D	G,H;A	g,(O)(H);C	g,F
A F,r0+32(FP)
W(U)

TEXT ·Fn15138(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),H;Y	I,a4;Y	J,a3;Y	G,a2;Y	L,a1;D	L,L;A(H)(L),O;S$0,O;Ac	a0;D	G,Z;A(H)(Z),Z;v$-2,Z,Z;K	O,I,O;K	J,Z,Z;C	I,F;C	J,d;X	a9;a0:C	J,F;C	I,O;X	a7;a1:C$-1,F;X	a6;a2:C$-1,F;X	a6;a3:C$-1,F;X	a6;a4:D	G,G;A(H)(G),I;S$2,I;Av	a5;D	J,J;C$-257,I;AP	I,(H)(J);C$2,F;A	F,(H)(G);D	L,J;A	g,(H)(J)
A F,r0+32(FP)
W(U)
a5:A	g,(H)(G);D	L,J;A	g,(H)(J);C	g,F
A F,r0+32(FP)
W(U)
a6:
A F,r0+32(FP)
W(U)
a7:V	F,J,Z;a8:D	G,G;V	F,J,J;A	J,(H)(G);V	O,I,J;A	J,(H)(L);C	Z,F;X	a6;a9:D	I,c;l(H)(c),c;C	c,R;AK$31,R,aa;S	Z,J;AA	ak;K$1,J,R;D	R,R;l	g,(H)(R);D	J,R;l	c,(H)(R);K$1,I,I;K$2,J,J;X	aj;aa:AM$33,R;AS	ab;AM$62,R;Ag	al;v$31,R,c;C$2,k;C$128,T;X	ae;ab:AM$16,R;C$2048,c;C$65536,P;u	LO,c,P,T;AA	ac;C$3,k;X	ad;ac:C$4,k;ad:v$15,R,R;C	R,c;ae:V	I,O,R;S	R,k;AW	am;C$1,R;X	ag;af:C	P,c;ag:K	R,I,P;D	P,P;f(H)(P),P;v$192,P,t;S$128,t;n	at;v$63,P,P;K$1,R,R;AH	c<<6,P,P;S	R,k;n	af;S	P,T;AS	as;AY$6,c,R;C$1114111,T;S	T,R;AS	ar;v$67108832,c,T;S$864,T;w	aq;C$65535,T;S	T,R;AS	ah;S	Z,J;AA	an;D	J,R;l	P,(H)(R);AI$2,c,$24,c;C$1,R;C$2,P;X	ai;ah:V	J,Z,R;S$4,R;Av	ap;K$2,J,R;D	R,R;l	P,(H)(R);V$65536,P,R;AI$10,R,$22,P;D	J,T;l	P,(H)(T);AI$18,R,$14,R;C$216,P;AH	R,P,R;K$1,J,P;D	P,P;l	R,(H)(P);AI$2,c,$2,R;C$-36,P;AH	R,P,c;C$3,R;C$4,P;ai:K	R,J,R;D	R,R;l	c,(H)(R);K	k,I,I;K	P,J,J;aj:S	O,I;Ag	a9;X	ao;ak:C	F,O;C$-3,Z;C	d,F;X	a8;al:C	F,O;C$-2,Z;C	d,F;X	a8;am:C	F,O;C	d,F;X	a7;an:C	F,O;C$-3,Z;C	d,F;X	a8;ao:C	F,O;C	d,F;X	a7;ap:C	F,O;C$-3,Z;C	d,F;X	a8;aq:C	F,O;C$-2,Z;C	d,F;X	a8;ar:C	F,O;C$-2,Z;C	d,F;X	a8;as:C	F,O;C$-2,Z;C	d,F;X	a8;at:C	F,O;C$-2,Z;C	d,F;X	a8

TEXT ·Fn1514(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;N	H,a0;C	g,I;X	a2;a0:D	H,I;A(G)(I),I;N	I,a1;C	g,I;X	a2;a1:D	I,I;A(G)(I),I;a2:
C	F,m+0(FP)
Y	I,aa
A	H,l0+8(FP)
A	J,l1+12(FP)
A	I,68a;K$32,I,L;D	L,L;K$8,I,O;D	O,O;A(G)(O),O;A(G)(L),L;Y	L,a6;A	O,60a;K$44,L,Z;D	Z,Z;A(G)(Z),Z;Y	Z,a4;K$48,Z,Z;D	Z,Z;A(G)(Z),Z;Y	Z,a4;A	L,64a;C	Z,H;C	O,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn15177(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;Y	F,a3;C	G,J;X	a7;a3:C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	64a,L;A	60a,O;C	I,G;A	68a,I;a4:K$40,L,Z;D	Z,Z;A(G)(Z),Z;S$1,Z;w	a6;K$48,L,L;D	L,L;A(G)(L),L;Y	L,a6;K$48,L,L;D	L,L;A(G)(L),G;Y	G,a6;C	G,H;C	O,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn15177(SB);A 24a,F;Y	F,a5
C	m+0(FP),G
C	32(G),I;C	G,J;X	a7;a5:
C	m+0(FP),F
A	60a,O;a6:C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn15111(SB);A 24a,F
C	m+0(FP),J
C	32(J),I;a7:A	68a,G;K$16,G,L;D	L,L;A	F,(I)(L);K$12,G,L;D	L,L;A	F,(I)(L);Y	F,a8;K$40,F,L;D	L,L;A(I)(L),L;X	a9;a8:C	g,L;a9:K$40,G,G;D	G,G;A	L,(I)(G);C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn1614(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,ab
A F,r0+16(FP)
W(U)
aa:C$11,H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;Y	G,ac;ab:C	g,F
A F,r0+16(FP)
W(U)
ac:C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn1515(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;N	H,a0;C	g,I;X	a2;a0:D	H,I;A(G)(I),I;N	I,a1;C	g,I;X	a2;a1:D	I,I;A(G)(I),I;a2:
C	F,m+0(FP)
Y	I,aa
A	H,l0+8(FP)
A	J,l1+12(FP)
A	I,68a;K$32,I,L;D	L,L;K$8,I,O;D	O,O;A(G)(O),O;A(G)(L),L;Y	L,a6;A	O,60a;K$44,L,Z;D	Z,Z;A(G)(Z),Z;Y	Z,a4;K$48,Z,Z;D	Z,Z;A(G)(Z),Z;Y	Z,a4;A	L,64a;C	Z,H;C	O,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn15177(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;Y	F,a3;C	G,J;X	a7;a3:C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	64a,L;A	60a,O;C	I,G;A	68a,I;a4:K$40,L,Z;D	Z,Z;A(G)(Z),Z;S$1,Z;w	a6;K$48,L,L;D	L,L;A(G)(L),L;Y	L,a6;K$48,L,L;D	L,L;A(G)(L),G;Y	G,a6;C	G,H;C	O,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn15177(SB);A 24a,F;Y	F,a5
C	m+0(FP),G
C	32(G),I;C	G,J;X	a7;a5:
C	m+0(FP),F
A	60a,O;a6:C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn15111(SB);A 24a,F
C	m+0(FP),J
C	32(J),I;a7:A	68a,G;K$16,G,L;D	L,L;A	F,(I)(L);K$12,G,L;D	L,L;A	F,(I)(L);Y	F,a8;K$40,F,L;D	L,L;A(I)(L),L;X	a9;a8:C	g,L;a9:K$40,G,G;D	G,G;A	L,(I)(G);C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn1596(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,ab
A F,r0+16(FP)
W(U)
aa:C$11,H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;Y	G,ac;ab:C	g,F
A F,r0+16(FP)
W(U)
ac:C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn1516(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;N	H,a0;C	g,I;X	a2;a0:D	H,I;A(G)(I),I;N	I,a1;C	g,I;X	a2;a1:D	I,I;A(G)(I),I;a2:
C	F,m+0(FP)
Y	I,aa
A	H,l0+8(FP)
A	J,l1+12(FP)
A	I,68a;K$32,I,L;D	L,L;K$8,I,O;D	O,O;A(G)(O),O;A(G)(L),L;Y	L,a6;A	O,60a;K$44,L,Z;D	Z,Z;A(G)(Z),Z;Y	Z,a4;K$48,Z,Z;D	Z,Z;A(G)(Z),Z;Y	Z,a4;A	L,64a;C	Z,H;C	O,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn15177(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;Y	F,a3;C	G,J;X	a7;a3:C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
A	64a,L;A	60a,O;C	I,G;A	68a,I;a4:K$40,L,Z;D	Z,Z;A(G)(Z),Z;S$1,Z;w	a6;K$48,L,L;D	L,L;A(G)(L),L;Y	L,a6;K$48,L,L;D	L,L;A(G)(L),G;Y	G,a6;C	G,H;C	O,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn15177(SB);A 24a,F;Y	F,a5
C	m+0(FP),G
C	32(G),I;C	G,J;X	a7;a5:
C	m+0(FP),F
A	60a,O;a6:C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn15111(SB);A 24a,F
C	m+0(FP),J
C	32(J),I;a7:A	68a,G;K$16,G,L;D	L,L;A	F,(I)(L);K$12,G,L;D	L,L;A	F,(I)(L);Y	F,a8;K$40,F,L;D	L,L;A(I)(L),L;X	a9;a8:C	g,L;a9:K$40,G,G;D	G,G;A	L,(I)(G);C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn1597(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,ab
A F,r0+16(FP)
W(U)
aa:C$11,H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;Y	G,ac;ab:C	g,F
A F,r0+16(FP)
W(U)
ac:C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn15336(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
l(F),AD;Y	H,a4;C	32(F),I;K$264,H,L;D	L,L;C$-1,O;A	O,(I)(L);K$104,H,L;D	L,L;A(I)(L),L;Y	L,a0;K$12,H,L;D	L,L;A(I)(L),L;Y	L,a0;K$8,H,L;D	L,L;A(I)(L),J;Y	J,a0;K$44,J,L;D	L,L;A(I)(L),L;Y	L,a0
C	F,m+0(FP)
A	H,l0+8(FP)
K$52,H,L;D	L,L;A(I)(L),G;K$108,H,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn15528(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;C	32(I),I
A	l0+8(FP),H
K$100,H,J;D	J,J;A(I)(J),G;v	G,F,F;A	F,(I)(J);a0:K$56,H,F;D	F,F;A(I)(F),J;S$0,J;Ac	a4;V$1,J,G;A	G,(I)(F);K$64,H,F;D	F,F;A(I)(F),F;S$1,J;w	a1;K	J<<2,F,J;V$8,J,J;D	J,J;A(I)(J),J;X	a2;a1:C	g,J;a2:K$52,H,H;D	H,H;A	J,(I)(H);K	G<<2,F,F;D	F,F;A	g,(I)(F);X	a4;a3:
W(U)
a4:
W(U)

TEXT ·Fn15545(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;V	G,J,G;S$65536,G;AJ	a0;M Hp12(SB);X	a7;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;V$32,J,J;A	J,80(F);D	H,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn14042(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;C	·_consts+832(SB),I;A(G)(I),G;s	56(J),(I,L);r	L,G;AA	a6;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),H;r	H,G;n	a5;A	F,68a;C(q),G;C	J,F
A	l0+8(FP),H
M(G)
C	m+0(FP),J
A	40(J),G;N	G,a4;A	68a,F;AC$31,F,a2;C	32(J),H;C	·_consts+800(SB),G;A(H)(G),G;V$2,G,G;S$73,G;AS	a1;C	·_consts+848(SB),I;K	G<<1,I,G;D	G,G;AQ(H)(G),H;X	a3;a1:C$1500,H;X	a3;a2:C	g,H;a3:A	80(J),G;K$32,G,G;A	G,80(J);C	H,F
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)
a5:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:X	a7

TEXT ·Fn15580(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S	H,J;w	a2;Y	H,a1;Y	J,a0;C	32(F),G;X	a5;a0:C$1,F
A F,r0+16(FP)
W(U)
a1:C$-1,F
A F,r0+16(FP)
W(U)
a2:C	g,F;a3:
A F,r0+16(FP)
W(U)
a4:K$1,H,H;K$1,J,J;a5:D	H,I;f(G)(I),I;D	J,L;f(G)(L),L;V	L,I,I;N	I,a6;N	L,a4;X	a2;a6:C	I,F;X	a3

TEXT ·Fn15615(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	J,a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,l2+16(FP)
C	32(F),I;X	a1;a0:C	I,F
A	l0+8(FP),H
A	l2+16(FP),G
C	L,I;C	O,J;a1:K$4,H,L;D	L,L;A(I)(L),L;Y	L,a3;K$8,H,O;D	O,O;K$20,J,Z;D	Z,Z;s	56(F),(d,c);A(I)(O),O;A(I)(Z),I;r	c,L;AA	a6;K	L<<4,d,L;s(L),(L,q);C	Ty7(SB),d;r	d,L;n	a5;C	Z,80a;A	J,76a;C(q),L;C	O,H;C	I,G;M(L)
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a3;C	I,F;A	76a,H
A	l2+16(FP),J
C$8994066,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn15437(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a4;C	32(I),L;C	80a,O;A(L)(O),O;N	O,a0;X	a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	g,F;a4:
A F,r0+24(FP)
W(U)
a5:C	L,F;C	d,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);AE$0

TEXT ·Fn1566(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,G;A	G,80(F);K$28,H,O;D	O,O;A(I)(O),H;D	G,O;V$4,L,L;A	L,(I)(O);C$9223099,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;AM$1,F;w	a2;C	32(I),L
A	l0+8(FP),O
K$16,O,O;D	O,O;A(L)(O),O;V$16,O,O;D	O,O;A(L)(O),H;A	68a,O;V$4,O,O;D	O,O;A(L)(O),J;C	I,F;C	g,G
A	l1+12(FP),I
C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn1674(SB)
C	m+0(FP),L
A	40(L),O;Y	O,a1;a0:
W(U)
a1:C	L,I;a2:A	68a,F;A	F,80(I)
W(U)

TEXT ·Fn15715(SB),$208-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),AO;A	80(F),Ad;A	Ad,196a;V$16,Ad,Am;A	Am,80(F);V$4,Ad,Ad;D	Ad,Ad;A	G,(AO)(Ad);Q(J,G),104a;C	g,J;C	g,G;C	g,I;C	g,L;C$1,O;C	H,Z;C$3,d;C	g,c;C	g,R;C	g,P;C	g,T;C	g,k;C	g,t;C	g,AT;C	g,H;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;Q(c,R),48a;Q(P,T),56a;Q(k,t),64a;A AT,72a;A 104a,AD;A AD,76a;A 108a,AD;A AD,80a;M ·gcasmFwdFn15150(SB);A 88a,F
C	m+0(FP),AO
A	40(AO),Ad;N	Ad,a0;AC$31,F,a2;C	AO,F;C	g,H;C	g,J;C	g,G;C$1,I;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),O
A	40(O),Z;Y	Z,a1;a0:
W(U)
a1:C	O,AO;a2:A	196a,F;A	F,80(AO)
W(U)

TEXT ·Fn15725(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;N	G,a0;C	g,F;X	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;K$88,H,L;D	L,L;A(I)(L),H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn15106(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a5;C	32(I),O
A	l0+8(FP),Z
K$20,Z,d;D	d,d;A(O)(d),H;Y	H,a1;C	I,F;C F,8a;A H,16a;M ·gcasmFwdFn15273(SB)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),H;X	a4;a1:C	I,F;C	g,H;C	g,J;C	g,G;C$1,I;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),O
A	40(O),Z;Y	Z,a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	32(O),H;a4:
A	l0+8(FP),J
K$16,J,G;D	G,G;C$6,I;A	I,(H)(G);D	J,J;C$2,G;A	G,(H)(J);C	g,F;a5:
A F,r0+24(FP)
W(U)

TEXT ·Fn15775(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;N	H,a0;C	g,H;X	a6;a0:N	J,a1;C	g,H;X	a6;a1:
C	F,m+0(FP)
Y	G,a2
A	G,l2+16(FP)
C	G,I;C$-1,L;C	L,O;C	g,G;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn15753(SB)
C	m+0(FP),Z
A	40(Z),Z;N	Z,a3
A	l2+16(FP),F
A F,r0+24(FP)
W(U)
a2:
A	H,l0+8(FP)
A	J,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn15747(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),Z;Y	F,a5
A	l0+8(FP),H
K$28,H,d;D	d,d;A	F,(Z)(d);C	g,G;C	F,I;C$-1,L;C	L,O;C	J,F
A	l1+12(FP),J
C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn15753(SB)
C	m+0(FP),Z
A	40(Z),d;Y	d,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C	32(Z),Z;a5:
A	l0+8(FP),H
K$28,H,H;D	H,H;A(Z)(H),H;a6:C	H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn1580(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$36,H,H;D	H,H;A(G)(H),H;Y	H,a5;K$16,H,I;D	I,I;A(G)(I),L;S	L,J;w	a4;v$1,L,O;S$0,O;u	EQ,L,g,O;N	O,a3;K$8,H,H;D	H,H;A(G)(H),H;S	H,J;w	a2;Y	H,a1;Y	J,a0;C	J,F;X	ab;a0:C	g,F;X	a7;a1:C	g,F;X	a7;a2:C$1,F;X	a7;a3:C	g,F;X	a6;a4:C$1,F
A F,r0+16(FP)
W(U)
a5:C	g,F;a6:
A F,r0+16(FP)
W(U)
a7:N	F,a8;C	g,F;X	a6;a8:Y	L,a9;C$1,F;X	a6;a9:A	J,(G)(I);C$1,F;X	a6;aa:K$1,H,H;K$1,J,J;ab:D	H,O;f(G)(O),O;D	J,Z;f(G)(Z),Z;S	O,Z;n	ac;N	O,aa;C	F,J;C$1,F;X	a7;ac:C	F,J;C	g,F;X	a7

TEXT ·Fn15806(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;N	H,a0;C	g,I;X	a5;a0:S$0,J;AW	a1;C	g,I;X	a5;a1:C	32(F),G;C	·_consts+856(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a7;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a6
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),J;C$160,H;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a2;N	F,a4;C	J,F;C	g,H;C	g,J;C	g,G;C$18,I;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn15147(SB)
C	m+0(FP),O
A	40(O),O;Y	O,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)
a4:A	F,76a;C	32(J),I;C	I,80a;C	F,H;C$160,G;C	J,F;C	g,J;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);A	76a,I;K$92,I,L;D	L,L
A	l1+12(FP),O
C	80a,Z;A	O,(Z)(L);K$88,I,L;D	L,L
A	l0+8(FP),O
A	O,(Z)(L);a5:C	I,F
A F,r0+16(FP)
W(U)
a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);AE$0

TEXT ·Fn159(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;A	80(F),L;V$16,L,O;A	O,80(F);K$16,J,Z;D	Z,Z;A(I)(Z),Z;V$3,Z,d;S$4,d;AW	a5;S$3,Z;n	a1;K$20,J,Z;D	Z,Z;AQ(I)(Z),Z;K$22,J,d;D	d,d;f(I)(d),d;C$28261,c;AN	Z,c,Z;C$100,c;AN	d,c,d;AH	Z,d,Z;Y	Z,a0;C	g,Z;X	ac;a0:C$1,Z;X	ac;a1:S$5,Z;n	a3;K$20,J,Z;D	Z,Z;A(I)(Z),Z;K$24,J,d;D	d,d;f(I)(d),d;C$1918989427,c;AN	Z,c,Z;C$116,c;AN	d,c,d;AH	Z,d,Z;Y	Z,a2;C	g,Z;X	ac;a2:C$1,Z;X	ac;a3:S$7,Z;n	ab;K$20,J,Z;D	Z,Z;A(I)(Z),Z;K$23,J,d;D	d,d;A(I)(d),d;C$1920103779,c;AN	Z,c,Z;C$1953391986,c;AN	d,c,d;AH	Z,d,Z;Y	Z,a4;C	g,Z;X	ac;a4:C$1,Z;X	ac;a5:S$8,d;AW	a9;S$8,Z;n	a7;K$20,J,Z;D	Z,Z;C(I)(Z),Z;C$7809653462537629289,d;r	d,Z;w	a6;C	g,Z;X	ac;a6:C$1,Z;X	ac;a7:S$11,Z;n	ab;K$20,J,Z;D	Z,Z;C(I)(Z),Z;K$23,J,d;D	d,d;C(I)(d),d;C$7954890152741135730,c;AN	Z,c,Z;C$8315161612809040501,c;AN	d,c,d;AH	Z,d,Z;CBZ	Z,a8;C	g,Z;X	ac;a8:C$1,Z;X	ac;a9:S$16,Z;n	aa;K$20,J,Z;D	Z,Z;C(I)(Z),Z;K$28,J,d;D	d,d;C(I)(d),d;C$6874010861743337065,c;AN	Z,c,Z;C$7310575178854198885,c;AN	d,c,d;AH	Z,d,Z;r$0,Z;AG	EQ,Z;X	ac;aa:S$18,Z;n	ab;K$20,J,Z;D	Z,Z;C(I)(Z),Z;K$28,J,d;D	d,d;C(I)(d),d;K$36,J,c;D	c,c;AQ(I)(c),c;C$6874010861743337065,R;AN	Z,R,Z;C$7017839073089909875,R;AN	d,R,d;AH	Z,d,Z;C$25972,d;AN	c,d,d;AH	d,Z,Z;r$0,Z;AG	EQ,Z;X	ac;ab:C	g,Z;ac:
C	F,m+0(FP)
A	L,68a;Y	Z,ad;K$16,H,Z;D	Z,Z;A(I)(Z),Z;K$4,Z,Z;D	Z,Z;A(I)(Z),Z;V$12,L,L;D	L,L;A	J,(I)(L);D	O,L;A	Z,(I)(L);C	g,H;C$9200381,J;C	O,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),L;Y	L,af;X	ae;ad:C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13569(SB)
C	m+0(FP),I
A	40(I),L;Y	L,af;ae:
W(U)
af:A	68a,F;A	F,80(I)
W(U)

TEXT ·Fn15967(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;V	O,L,O;C	32(F),Z;S$65536,O;AJ	a0;M Hp12(SB);X	a8;a0:V$32,L,L;A	L,80(F);N	H,a1;C	F,L;X	a4;a1:K$8,H,L;D	L,L;A(Z)(L),L;N	L,a2;C	F,L;X	a4;a2:D	L,L;A(Z)(L),L;N	L,a3;C	F,L;X	a4;a3:K$16,H,O;D	O,O;s	56(F),(d,c);A(Z)(O),H;r	c,L;AA	a7;K	L<<4,d,L;s(L),(L,q);C	Ty8(SB),O;r	O,L;n	a6
C	F,m+0(FP)
C(q),L;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a5;a4:A	80(L),F;K$32,F,F;A	F,80(L)
W(U)
a5:
W(U)
a6:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15968(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:V$32,G,G;A	G,80(F);N	H,a1;C	F,J;C	g,F;X	a4;a1:K$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,J;C	g,F;X	a4;a2:K$4,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,J;C	g,F;X	a4;a3:K$16,H,I;D	I,I;s	56(F),(O,Z);A(L)(I),H;r	Z,G;AA	a7;K	G<<4,O,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a6
C	F,m+0(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a5;a4:A	80(J),H;K$32,H,H;A	H,80(J)
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15969(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:V$32,G,G;A	G,80(F);N	H,a1;C	F,J;C	g,F;X	a4;a1:K$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,J;C	g,F;X	a4;a2:K$8,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,J;C	g,F;X	a4;a3:K$16,H,I;D	I,I;s	56(F),(O,Z);A(L)(I),H;r	Z,G;AA	a7;K	G<<4,O,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a6
C	F,m+0(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a5;a4:A	80(J),H;K$32,H,H;A	H,80(J)
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15970(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:V$32,G,G;A	G,80(F);N	H,a1;C	F,J;C	g,F;X	a4;a1:K$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,J;C	g,F;X	a4;a2:K$12,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,J;C	g,F;X	a4;a3:K$16,H,I;D	I,I;s	56(F),(O,Z);A(L)(I),H;r	Z,G;AA	a7;K	G<<4,O,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a6
C	F,m+0(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a5;a4:A	80(J),H;K$32,H,H;A	H,80(J)
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15971(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	96(F),L;V	L,I,L;C	32(F),O;S$65536,L;AJ	a0;M Hp12(SB);X	a8;a0:V$32,I,I;A	I,80(F);N	H,a1;C	F,I;C	g,F;X	a4;a1:K$8,H,I;D	I,I;A(O)(I),I;N	I,a2;C	F,I;C	g,F;X	a4;a2:K$16,I,I;D	I,I;A(O)(I),I;N	I,a3;C	F,I;C	g,F;X	a4;a3:K$16,H,L;D	L,L;s	56(F),(Z,d);A(O)(L),H;r	d,I;AA	a7;K	I<<4,Z,I;s(I),(I,q);C	Ty7(SB),L;r	L,I;n	a6
C	F,m+0(FP)
C(q),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a5;a4:A	80(I),H;K$32,H,H;A	H,80(I)
A F,r0+24(FP)
W(U)
a5:C	g,F
A F,r0+24(FP)
W(U)
a6:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15972(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:V$32,G,G;A	G,80(F);N	H,a1;C	F,G;C	g,F;X	a4;a1:K$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,G;C	g,F;X	a4;a2:K$20,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,G;C	g,F;X	a4;a3:K$16,H,I;D	I,I;s	56(F),(O,Z);A(L)(I),H;r	Z,G;AA	a7;K	G<<4,O,G;s(G),(G,q);C	Ty0(SB),I;r	I,G;n	a6
C	F,m+0(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a5;a4:A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15973(SB),$48-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A	80(F),Z;A	96(F),d;V	d,Z,d;C	32(F),c;S$65536,d;AJ	a0;M Hp12(SB);X	a8;a0:V$32,Z,Z;A	Z,80(F);N	H,a1;C	F,Z;X	a4;a1:K$8,H,Z;D	Z,Z;A(c)(Z),Z;N	Z,a2;C	F,Z;X	a4;a2:K$24,Z,Z;D	Z,Z;A(c)(Z),Z;N	Z,a3;C	F,Z;X	a4;a3:K$16,H,d;D	d,d;s	56(F),(R,P);A(c)(d),H;r	P,Z;AA	a7;K	Z<<4,R,Z;s(Z),(Z,q);C	Ty9(SB),d;r	d,Z;n	a6
C	F,m+0(FP)
C(q),Z;M(Z)
C	m+0(FP),Z
A	40(Z),d;N	d,a5;a4:A	80(Z),F;K$32,F,F;A	F,80(Z)
W(U)
a5:
W(U)
a6:C	Z,F;C	d,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15974(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;V	O,L,O;C	32(F),Z;S$65536,O;AJ	a0;M Hp12(SB);X	a8;a0:V$32,L,L;A	L,80(F);N	H,a1;C	F,L;X	a4;a1:K$8,H,L;D	L,L;A(Z)(L),L;N	L,a2;C	F,L;X	a4;a2:K$28,L,L;D	L,L;A(Z)(L),L;N	L,a3;C	F,L;X	a4;a3:K$16,H,O;D	O,O;s	56(F),(d,c);A(Z)(O),H;r	c,L;AA	a7;K	L<<4,d,L;s(L),(L,q);C	Ty8(SB),O;r	O,L;n	a6
C	F,m+0(FP)
C(q),L;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a5;a4:A	80(L),F;K$32,F,F;A	F,80(L)
W(U)
a5:
W(U)
a6:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15976(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;V	O,L,O;C	32(F),Z;S$65536,O;AJ	a0;M Hp12(SB);X	a8;a0:V$32,L,L;A	L,80(F);N	H,a1;C	F,L;X	a4;a1:K$8,H,L;D	L,L;A(Z)(L),L;N	L,a2;C	F,L;X	a4;a2:K$36,L,L;D	L,L;A(Z)(L),L;N	L,a3;C	F,L;X	a4;a3:K$16,H,O;D	O,O;s	56(F),(d,c);A(Z)(O),H;r	c,L;AA	a7;K	L<<4,d,L;s(L),(L,q);C	Ty8(SB),O;r	O,L;n	a6
C	F,m+0(FP)
C(q),L;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a5;a4:A	80(L),F;K$32,F,F;A	F,80(L)
W(U)
a5:
W(U)
a6:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15977(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;A	96(F),Z;V	Z,O,Z;C	32(F),d;S$65536,Z;AJ	a0;M Hp12(SB);X	a8;a0:V$32,O,O;A	O,80(F);N	H,a1;C	F,O;X	a4;a1:K$8,H,O;D	O,O;A(d)(O),O;N	O,a2;C	F,O;X	a4;a2:K$40,O,O;D	O,O;A(d)(O),O;N	O,a3;C	F,O;X	a4;a3:K$16,H,Z;D	Z,Z;s	56(F),(c,R);A(d)(Z),H;r	R,O;AA	a7;K	O<<4,c,O;s(O),(O,q);C	Ty10(SB),Z;r	Z,O;n	a6
C	F,m+0(FP)
C(q),O;M(O)
C	m+0(FP),O
A	40(O),Z;N	Z,a5;a4:A	80(O),F;K$32,F,F;A	F,80(O)
W(U)
a5:
W(U)
a6:C	O,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15983(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a8;a0:V$32,G,G;A	G,80(F);N	H,a1;C	F,G;C	g,F;X	a4;a1:K$8,H,G;D	G,G;A(L)(G),G;N	G,a2;C	F,G;C	g,F;X	a4;a2:K$96,G,G;D	G,G;A(L)(G),G;N	G,a3;C	F,G;C	g,F;X	a4;a3:K$16,H,I;D	I,I;s	56(F),(O,Z);A(L)(I),H;r	Z,G;AA	a7;K	G<<4,O,G;s(G),(G,q);C	Ty0(SB),I;r	I,G;n	a6
C	F,m+0(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a5;a4:A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn15984(SB),$48-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;V	O,L,O;C	32(F),Z;S$65536,O;AJ	a0;M Hp12(SB);X	a8;a0:V$32,L,L;A	L,80(F);N	H,a1;C	F,L;X	a4;a1:K$8,H,L;D	L,L;A(Z)(L),L;N	L,a2;C	F,L;X	a4;a2:K$104,L,L;D	L,L;A(Z)(L),L;N	L,a3;C	F,L;X	a4;a3:K$16,H,O;D	O,O;s	56(F),(d,c);A(Z)(O),H;r	c,L;AA	a7;K	L<<4,d,L;s(L),(L,q);C	Ty8(SB),O;r	O,L;n	a6
C	F,m+0(FP)
C(q),L;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a5;a4:A	80(L),F;K$32,F,F;A	F,80(L)
W(U)
a5:
W(U)
a6:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn16055(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;N	H,a0;C	g,H;X	a5;a0:C	32(F),J;D	H,G;A(J)(G),G;V$1,G,I;S$19,I;AW	a1;S$1,I;Ak	a3;V$16,G,I;S$2,I;Ak	a3;S$20,G;w	a3;X	a4;a1:S$25,I;AW	a2;V$22,G,I;S$2,I;Ak	a3;S$26,G;w	a3;X	a4;a2:S$29,G;w	a3;S$46,G;n	a4;a3:K$8,H,H;D	H,H;A(J)(H),H;X	a5;a4:C	g,H;a5:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn16056(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+856(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a3;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a2
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),J;C$32,H;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;Y	F,a0;C	32(J),H;K$8,F,J;D	J,J;C	g,(H)(J);D	F,G;C	g,(H)(G);K$24,F,I;D	I,I;C	g,(H)(I);K$16,F,I;D	I,I;C	g,(H)(I)
A	l0+8(FP),I
A	I,(H)(J);C$28,J;A	J,(H)(G)
A	l1+12(FP),J
Y	J,a0;K$12,F,G;D	G,G;A	J,(H)(G);a0:
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AE$0

TEXT ·Fn1606(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;N	H,a0;C	g,L;X	a2;a0:D	H,L;A(I)(L),L;N	L,a1;C	g,L;X	a2;a1:D	L,L;A(I)(L),L;a2:
C	F,m+0(FP)
Y	L,a6;K$4,L,O;D	O,O;A(I)(O),O;S$9,O;w	a3;S$13,O;n	a4;a3:K$8,J,H;D	H,H;C$1,J;A	J,(I)(H);C	g,F
A F,r0+16(FP)
W(U)
a4:K$32,L,L;D	L,L;A(I)(L),I;Y	I,a5;C	H,G;C	I,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn1735(SB)
C	m+0(FP),I
A	40(I),I;N	I,a7;C	g,F
A F,r0+16(FP)
W(U)
a5:C$-1,F
A F,r0+16(FP)
W(U)
a6:C$11,H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a8;a7:C	g,F
A F,r0+16(FP)
W(U)
a8:C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn16082(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	ab;a0:V$32,G,G;C	32(F),I;A	G,80(F);N	H,a1;C	g,G;X	a2;a1:K$8,H,G;D	G,G;A(I)(G),G;a2:Y	G,a5
C	F,m+0(FP)
D	G,L;A(I)(L),H;Y	H,a3;C	·_consts+832(SB),L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	aa;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a9;A	G,36a;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a4;C	32(F),I;A	36a,G;a3:C	·_consts+832(SB),L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a8;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),H;r	H,I;n	a7;C(q),J;C	G,H;M(J)
C	m+0(FP),J
A	40(J),G;Y	G,a6;a4:
W(U)
a5:C	F,J;a6:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a7:C	I,F;C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);a9:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);aa:M	Tbnd(SB);ab:X	ab

TEXT ·Fn16086(SB),$176-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),AO;A	AO,164a;V$16,AO,AT;C	32(F),Ad;A	AT,80(F);Y	H,a0;K$32,H,Am;D	Am,Am;A(Ad)(Am),Am;X	a1;a0:C	g,Am;a1:
C	F,m+0(FP)
D	AT,AO;A	G,(Ad)(AO);C	g,H;C	g,G;C	Am,I;C	g,L;C$25,O;C	J,Z;C$3,d;C	g,c;C	g,R;C	g,P;C	g,T;C	g,k;C$8635152,t;C	g,J;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;Q(c,R),48a;Q(P,T),56a;Q(k,t),64a;A AT,72a;M ·gcasmFwdFn15158(SB);A 80a,F
C	m+0(FP),AO
A	40(AO),Ad;Y	Ad,a2
W(U)
a2:A	164a,F;A	F,80(AO)
W(U)

TEXT ·Fn16102(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;N	H,a0;C$-1,H;X	a6;a0:C	32(F),I;K$4,H,L;D	L,L;A(I)(L),L;N	L,a1;C	g,L;X	a2;a1:D	L,L;A(I)(L),L;D	L,L;A(I)(L),L;a2:N	L,a3;C$-1,H;X	a6;a3:K$8,L,L;D	L,L;A(I)(L),L;N	L,a4;C$-1,H;X	a6;a4:K$4,L,L;D	L,L;A(I)(L),O;S$2,O;w	a5;C$-1,H;X	a6;a5:
C	F,m+0(FP)
C$1,J;A	J,(I)(L);D	H,L;A(I)(L),I;K$28,H,G;C	I,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn15539(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a7;A	F,H;AH	H->31,F,H;a6:C	H,F
A F,r0+16(FP)
W(U)
a7:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn16174(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;C	·_consts+856(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a3;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a2
C	F,m+0(FP)
A	H,l0+8(FP)
C(q),J;C$48,H;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;Y	F,a0;C	32(J),H;K$8,F,J;D	J,J;C	g,(H)(J);D	F,G;C	g,(H)(G);K$40,F,I;D	I,I;C	g,(H)(I);K$32,F,I;D	I,I;C	g,(H)(I);K$24,F,I;D	I,I;C	g,(H)(I);K$16,F,I;D	I,I;C	g,(H)(I)
A	l0+8(FP),I
S$0,I;AG	NE,I;A	I,(H)(J);C$2,J;A	J,(H)(G);a0:
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AE$0

TEXT ·Fn16447(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;N	H,a0;C	g,F;X	a3;a0:C	32(F),J;D	H,G;A(J)(G),G;Y	G,a1;C	g,F;X	a3;a1:
C	F,m+0(FP)
K$56,H,G;D	G,G;A(J)(G),I;N	I,a2
A	H,l0+8(FP)
C	G,64a;K$72,H,G;D	G,G;A	g,(J)(G);K$60,H,G;D	G,G;C$1,I;A	I,(J)(G);C F,8a;A H,16a;M ·gcasmFwdFn16895(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4;C	32(F),J
A	l0+8(FP),G
K$12,G,I;D	I,I;A(J)(I),I;K$40,I,I;D	I,I;A(J)(I),I;C	64a,L;A	I,(J)(L);K$2708,G,H;C F,8a;A H,16a;M ·gcasmFwdFn16667(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a4
A	l0+8(FP),H
a2:C F,8a;A H,16a;M ·gcasmFwdFn16448(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;N	J,a4;a3:
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn16451(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;N	H,a0;C	g,F;X	a3;a0:C	32(F),J;D	H,G;A(J)(G),G;Y	G,a1;C	g,F;X	a3;a1:
C	F,m+0(FP)
K$56,H,G;D	G,G;A(J)(G),I;N	I,a2
A	H,l0+8(FP)
C	G,64a;K$72,H,G;D	G,G;A	g,(J)(G);K$60,H,G;D	G,G;A	g,(J)(G);C F,8a;A H,16a;M ·gcasmFwdFn16895(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4;C	32(F),J
A	l0+8(FP),G
K$12,G,I;D	I,I;A(J)(I),I;K$44,I,I;D	I,I;A(J)(I),I;C	64a,L;A	I,(J)(L);K$2708,G,H;C F,8a;A H,16a;M ·gcasmFwdFn16667(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a4
A	l0+8(FP),H
a2:C F,8a;A H,16a;M ·gcasmFwdFn16448(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;N	J,a4;a3:
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn16763(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$60,H,L;D	L,L;A(I)(L),L;N	L,a3
C	F,m+0(FP)
A	H,l0+8(FP)
K$2120,H,L;D	L,L;C	L,64a;A(I)(L),H;C$9123030,J;C$1411,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),G;C	64a,I;C	g,(G)(I)
A	l0+8(FP),I
K$2128,I,I;D	I,I;C	I,64a;A(G)(I),H;Y	H,a0;K$24,H,L;D	L,L;C$10734,O;A	O,(G)(L);a0:C$10557,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),G
A	40(G),I;Y	I,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	32(G),H;C	64a,J;A	g,(H)(J);C$1,F
A F,r0+16(FP)
W(U)
a3:K$2096,H,H;D	H,H;C$-1,J;A	J,(I)(H);C$1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn16788(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),J;K$60,H,G;D	G,G;A(J)(G),G;Y	G,a5;K$2424,H,G;D	G,G;A(J)(G),G;S$1,G;w	a0;C$1,F;X	a4;a0:K$2432,H,G;D	G,G;A(J)(G),J;S$1,J;n	a1;C$1,F;X	a4;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9123030,H;C$1246,J;C$8835046,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2
A	l0+8(FP),H
C$47,J;C$424,G;C	g,I;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),O
A	40(O),O;Y	O,a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	g,F;a4:
A F,r0+24(FP)
W(U)
a5:C$1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn16826(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),J;K$2010,H,G;D	G,G;f(J)(G),G;AC$3,G,a0;C$1,F;X	a3;a0:K$608,H,G;D	G,G;A(J)(G),G;K$28,G,I;D	I,I;A(J)(I),I;S$64,I;n	a1;C$1,F;X	a3;a1:K$24,G,G;D	G,G;A(J)(G),G;D	G,I;j	I,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;j	F0,I;S$1,I;n	a2;RBITW	G,G;CLZW	G,G;S$23,G;AS	a2;A	G,G;v$31,G,G;C$1,F;AY	G,F,G;C$12846084,I;Aa	I,G;n	a3;a2:K$2228,H,H;D	H,H;C$1,F;A	F,(J)(H);a3:
A F,r0+32(FP)
W(U)

TEXT ·Fn16863(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),G;K$8,J,J;D	J,J;A(G)(J),J;N	J,a1;K$2008,H,J;D	J,J;f(G)(J),J;AK$0,J,a0;K$224,H,H;D	H,H;A(G)(H),J;AH$512,J,J;A	J,(G)(H);a0:C$1,F
A F,r0+32(FP)
W(U)
a1:
C	F,m+0(FP)
A	H,l0+8(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9123752,H;C$1252,J;C$8567173,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2
A	l0+8(FP),H
C$50,J;C$110,G;C	g,I;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),O
A	40(O),O;Y	O,a3;a2:C	g,F
A F,r0+32(FP)
W(U)
a3:C	g,F
A F,r0+32(FP)
W(U)

TEXT ·Fn16864(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),G;K$8,J,J;D	J,J;A(G)(J),J;Y	J,a0;C$1268,J;C$50,G;X	a1;a0:K$1856,H,J;D	J,J;A(G)(J),J;Y	J,a4;C$1273,J;C$47,G;a1:
C	F,m+0(FP)
A	G,80a;A	J,84a;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9123752,H;A	84a,J;C$9142927,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2
A	l0+8(FP),H
A	80a,J;C$110,G;C	g,I;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn16899(SB)
C	m+0(FP),O
A	40(O),O;Y	O,a3;a2:C	g,F
A F,r0+32(FP)
W(U)
a3:C	g,F
A F,r0+32(FP)
W(U)
a4:C$1,F
A F,r0+32(FP)
W(U)

TEXT ·Fn16896(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$128,H,G;D	G,G;A	J,(I)(G);K$2720,H,G;D	G,G;A(I)(G),G;N	G,a1;C	F,G;X	a3;a1:K$64,G,G;D	G,G;A(I)(G),G;N	G,a2;C	F,G;X	a3;a2:K$2728,H,L;D	L,L;s	56(F),(O,Z);A(I)(L),H;r	Z,G;AA	a6;K	G<<4,O,G;s(G),(G,q);C	Ty6(SB),I;r	I,G;n	a5
C	F,m+0(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a4;a3:A	80(G),F;K$32,F,F;A	F,80(G)
W(U)
a4:
W(U)
a5:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn1696(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
C	32(F),I;K$16,H,L;D	L,L;A(I)(L),L;Y	L,a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,l2+24(FP)
C	L,H;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn1419(SB);A 32a,F
C	m+0(FP),G
A	40(G),I;N	I,a6;C	32(G),L;N	F,a0
A	l2+24(FP),G
C	L,I;X	a4;a0:
A	l0+8(FP),O
D	O,O;C	O,64a;A(L)(O),Z;N	Z,a1;C	g,Z;X	a3;a1:D	Z,Z;A(L)(Z),Z;N	Z,a2;C	g,Z;X	a3;a2:D	Z,Z;A(L)(Z),Z;a3:D	F,O;A(L)(O),J;K$4,F,O;D	O,O;A(L)(O),O;K$8,F,d;D	d,d;A(L)(d),I;C	G,F;C	Z,H;C	O,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn1418(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a6;C	32(L),I;N	F,a5
A	l2+24(FP),G
a4:K$8,G,F;D	F,F;C$1,H;A	H,(I)(F)
W(U)
a5:C	64a,O;A(I)(O),G;C	F,H
A	l2+24(FP),J
C	L,F;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn1735(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a7;a6:
W(U)
a7:
W(U)

TEXT ·Fn1700(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;K$16,J,H;D	H,H;A(F)(H),G;Y	G,a0;K$24,G,J;X	a1;a0:K$20,J,G;D	G,G;A(F)(G),G;K$12,G,J;a1:D	J,J;A(F)(J),J;A	J,(F)(H);N	J,a3;a2:
W(U)
a3:K$4,J,G;D	G,G;A(F)(G),G;S$1,G;w	a2;K$24,J,J;D	J,J;A(F)(J),J;A	J,(F)(H);N	J,a3;X	a2

TEXT ·Fn17001(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;V$16,I,L;A	L,80(F);N	H,a0;C	g,H;X	a3;a0:
C	F,m+0(FP)
A	I,68a;V$8,I,I;C	H,J;C$2,G;C	I,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn16998(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a4;N	F,a1;C	I,F;A	68a,I;C$-1,H;X	a3;a1:C	32(I),H;A	68a,J;V$8,J,G;D	G,G;C(H)(G),H;C$2147483648,G;V	G,H,G;C$4294967296,L;CMN	L,G;AA	a2;C$-1,H;a2:C	I,F;C	J,I;a3:A	I,80(F);C	H,F
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn17048(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;N	J,a0;C	g,F;X	a2;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	32(F),I;K$4,J,L;D	L,L;A(I)(L),L;K$4,H,O;D	O,O;A	L,(I)(O);K$8,J,L;D	L,L;A(I)(L),L;D	J,O;A(I)(O),G;C	L,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17049(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a1;C	g,F;X	a2;a1:C	32(I),H
A	l0+8(FP),J
K$12,J,J;D	J,J;A(H)(J),G;v$128,G,G;A	G,(H)(J)
A	l1+12(FP),I
K$12,I,I;D	I,I;A(H)(I),I;v$-129,I,I;AH	G,I,G;A	G,(H)(J);C$1,F;a2:
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn1713(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;N	H,a0;C	g,I;X	a2;a0:D	H,I;A(G)(I),I;N	I,a1;C	g,I;X	a2;a1:D	I,I;A(G)(I),I;a2:Y	I,a4;K$12,I,H;D	H,H;A(G)(H),H;Y	H,a3;C	g,F;X	a8;a3:C	g,F;X	a6;a4:
C	F,m+0(FP)
C$11,H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn1428(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a5;C	g,F
A F,r0+16(FP)
W(U)
a5:C$-1,F
A F,r0+16(FP)
W(U)
a6:K$8,J,H;D	H,H;C$4,I;A	I,(G)(H);D	J,H;C	F,(G)(H);C	g,F
A F,r0+16(FP)
W(U)
a7:C	I,F;a8:K$4,H,I;D	I,I;A(G)(I),I;K$24,H,H;D	H,H;S$1,I;AG	EQ,I;D	I,I;K	I,F,I;A(G)(H),H;N	H,a7;C	I,F;X	a6

TEXT ·Fn17148(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a3
C	F,m+0(FP)
C	32(F),J;D	H,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19065(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn19057(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn18477(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0;N	F,a2;C	J,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9124074,H;C$168,J;C$9008892,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C$13,H;C$229,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Y	L,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:C	g,F;a2:
A F,r0+16(FP)
W(U)
a3:C$24236220,F
A F,r0+16(FP)
W(U)

TEXT ·Fn17221(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),L;K$44,H,O;D	O,O;C	O,80a;A(L)(O),L;A	L,76a;C$7,J;C	g,G;C	H,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17205(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a2;C	32(L),H
A	l0+8(FP),J
K$48,J,J;D	J,J;C	80a,G;A(H)(G),I;A(H)(J),J;Y	J,a0;K$44,J,L;D	L,L;A	I,(H)(L);a0:Y	I,a1;K$48,I,I;D	I,I;A	J,(H)(I);a1:C	g,(H)(G);A	76a,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn17437(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),G;D	J,J;A(G)(J),J;A	J,52a;S$1,H;w	a1;S$3,H;n	a0;K$20,J,J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn18622(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J;A	52a,G;K$24,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18030(SB)
C	m+0(FP),J
A	40(J),J;N	J,a2;a0:C$1,F
A F,r0+24(FP)
W(U)
a1:C F,8a;M ·gcasmFwdFn18029(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C	32(H),J;A	52a,G;K$24,G,I;D	I,I;A	F,(J)(I);Y	F,a4;C	F,J;C	H,F;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn18088(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	32(J),H;A	52a,J;K$20,J,J;D	J,J;A	g,(H)(J);C$1,F
A F,r0+24(FP)
W(U)
a4:C	g,F
A F,r0+24(FP)
W(U)

TEXT ·Fn17469(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;D	H,L;A(I)(L),H;C$9131723,J;C$1000,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I
A	l0+8(FP),L
K$4,L,L;D	L,L;A(I)(L),H;C$9131723,J;C$1001,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I
A	l0+8(FP),H
K$8,H,L;D	L,L;A(I)(L),L;Y	L,a0;K$24,L,G;D	G,G;C$11076,O;A	O,(I)(G);C	L,H;C$11077,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2
A	l0+8(FP),H
a0:C$9131723,J;C$1004,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2;a1:
W(U)
a2:
W(U)

TEXT ·Fn1750(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;A	80(F),I;V$16,I,L;A	L,80(F);K$8,J,L;D	L,L;f(G)(L),L;S$10,L;n	a0;D	J,L;A(G)(L),G;K$8,G,J;a0:
C	F,m+0(FP)
A	I,60a;V$8,I,G;C	J,H;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn1766(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;Y	F,a1;A	60a,I;C	g,H;X	a5;a1:C	32(G),J;A	60a,I;V$8,I,L;D	L,L;C(J)(L),J;AC$63,J,a2;C	g,H;X	a5;a2:C	J,64a
A	l0+8(FP),J
V$16,J,H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn1671(SB);C 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C	64a,H;r	H,F;AG	GT,H;C	J,G;A	60a,I;a5:A	I,80(G);C	H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn1755(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;V$24,H,G;D	G,G;A(J)(G),G;Y	G,a0
A	H,l0+8(FP)
K$16,G,I;D	I,I;A(J)(I),L;V$1,L,O;A	O,(J)(I);K$16,G,I;S$1,L;w	a1;K$20,G,G;D	G,G;A(J)(G),J;C$-1008,G;Aa	G,J;n	a0;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn13207(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a0:C F,8a;A H,16a;M ·gcasmFwdFn1741(SB)
C	m+0(FP),J
A	40(J),J;N	J,a2
W(U)
a1:C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn13596(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn1741(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn17622(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;K$12,H,L;D	L,L;A(I)(L),H;C$9122450,J;C$39,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),L
K$32,L,L;D	L,L;A(I)(L),H;C$9122450,J;C$40,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),L
K$44,L,L;D	L,L;A(I)(L),H;C$9122450,J;C$41,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),L
K$4,L,L;D	L,L;A(I)(L),H;C$9122450,J;C$42,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),H
C$9122450,J;C$43,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn17670(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$8,H,I;D	I,I;A(G)(I),H;K$8,J,I;D	I,I;A(G)(I),J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a0;C	g,F;X	a5;a0:C	32(G),I
A	l0+8(FP),L
K$12,L,L;D	L,L;A(I)(L),H
A	l1+12(FP),L
K$12,L,L;D	L,L;A(I)(L),J;C	G,F;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a1;C	g,F;X	a5;a1:C	32(G),I
A	l0+8(FP),L
K$16,L,L;D	L,L;A(I)(L),H
A	l1+12(FP),L
K$16,L,L;D	L,L;A(I)(L),J;C	G,F;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17312(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:N	F,a4;C	g,F;X	a5;a4:C	32(G),H
A	l1+12(FP),J
K$20,J,G;D	G,G;A(H)(G),G
A	l0+8(FP),I
K$20,I,L;D	L,L;A	G,(H)(L);K$4,J,J;D	J,J;A(H)(J),J;K$4,I,G;D	G,G;A	J,(H)(G);C$1,F;a5:
A F,r0+16(FP)
W(U)

TEXT ·Fn17716(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;C$9046385,G;X	a2;a0:C$4,F
A F,r0+16(FP)
W(U)
a1:A	92a,I;K$1,I,H;A	80a,I;K$1,I,I;C	J,F;C	G,J;C	I,G;a2:A	H,92a;A	G,80a;D	H,G;C	G,96a;l(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F;A	F,76a
C	m+0(FP),F
C	32(F),J;A	80a,G;D	G,G;l(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	76a,I;S	I,F;n	a3;C	96a,L;f(G)(L),L;N	L,a1;C	I,F;X	a4;a3:C	F,H;C	I,F;C	H,I;a4:S	I,F;w	a5
A	l0+8(FP),F
C$9046869,H;X	a7;a5:C	·_consts+872(SB),H;A(G)(H),F
A F,r0+16(FP)
W(U)
a6:A	88a,I;K$1,I,F;A	72a,I;K$1,I,H;a7:A	F,88a;A	H,72a;D	F,I;C	I,96a;l(G)(I),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C	32(F),J;A	72a,G;D	G,G;l(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	68a,I;S	I,F;n	a8;C	96a,L;f(G)(L),L;N	L,a6;C	I,F;X	a9;a8:C	F,H;C	I,F;C	H,I;a9:S	I,F;w	aa
A	l0+8(FP),F
C$9017062,H;X	ac;aa:C	·_consts+880(SB),H;A(G)(H),F
A F,r0+16(FP)
W(U)
ab:A	84a,I;K$1,I,F;A	64a,I;K$1,I,H;ac:A	F,84a;A	H,64a;D	F,I;C	I,96a;l(G)(I),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F;A	F,60a
C	m+0(FP),F
C	32(F),J;A	64a,G;D	G,G;l(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	60a,I;S	I,F;n	ad;C	96a,L;f(G)(L),L;N	L,ab;C	I,F;X	ae;ad:C	F,H;C	I,F;C	H,I;ae:S	I,F;w	af;C$-1,F
A F,r0+16(FP)
W(U)
af:C	·_consts+864(SB),H;A(G)(H),F
A F,r0+16(FP)
W(U)

TEXT ·Fn17732(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$44,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17281(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0;Y	F,a3;A	F,100a;C	32(J),Z
A	l0+8(FP),d
K$8,d,c;D	c,c;A(Z)(c),H;K$12,d,c;D	c,c;A(Z)(c),c;K$16,d,d;D	d,d;A(Z)(d),G;C	g,I;C	g,L;C	F,O;C	J,F;C	c,J;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn17781(SB);A 40a,F
C	m+0(FP),Z
A	40(Z),d;N	d,a0;A	F,96a;C	Z,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn17285(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:A	96a,H;S$1,H;n	a2;C	32(J),H
A	l0+8(FP),J
K$52,J,J;D	J,J;A(H)(J),G;K$1,G,G;A	G,(H)(J);C$1,H;a2:C	H,F
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn17881(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),I;K$20,H,L;D	L,L;A(I)(L),O;V$1,O,Z;A	Z,(I)(L);S$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
K$8,H,L;D	L,L;A(I)(L),H;C$9128999,J;C$70,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),G
K$16,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19245(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C$9128999,J;C$74,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn17896(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a1;C	32(F),I;K$20,H,L;D	L,L;A(I)(L),O;V$1,O,Z;A	Z,(I)(L);S$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
K$8,H,L;D	L,L;A(I)(L),H;C$9128999,J;C$70,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),G
K$16,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19245(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C$9128999,J;C$74,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn17981(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),I;K$16,H,L;D	L,L;A(I)(L),L;N	L,a1;K$40,H,L;D	L,L;A(I)(L),O;V$1,O,Z;A	Z,(I)(L);S$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
K$28,H,L;D	L,L;A(I)(L),H;C$9121063,J;C$1011,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),G
K$36,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C$9121063,J;C$1014,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn18025(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	G,G;A	g,(I)(G);D	H,L;A(I)(L),O;Y	O,a2;Y	H,a0;K$88,H,Z;D	Z,Z;f(I)(Z),Z;AC$1,Z,a0;C$24173376,F;X	a1;a0:C$24173504,F;a1:K$4,H,Z;S$0,O;Ac	aa;C	O,d;X	a5;a2:C$1,F;a3:
A F,r0+24(FP)
W(U)
a4:V$1,O,O;K$1,Z,Z;a5:D	Z,c;l(I)(c),c;AK$31,c,a6;K	c,F,c;D	c,c;f(I)(c),c;S$224,c;n	a6;S$1,O;AW	a4;C	g,F;X	ae;a6:S$4,O;Ag	aa;C	g,c;X	a8;a7:V$1,c,c;a8:K	H,d,R;K	R,c,R;K$3,R,R;D	R,R;l(I)(R),R;AK$31,R,a9;K	R,F,R;D	R,R;f(I)(R),R;C$236,P;v	P,R,R;S$224,R;n	a9;K	c,O,R;S$4,R;AW	a7;C$-1,F;X	ae;a9:K	c,O,O;aa:Aa$3,O;n	ad;Y	O,ac;S$5,O;Av	ab;C	g,H;C	g,d;X	au;ab:C$3,H;X	ag;ac:C	g,F;X	ae;ad:C$-1,F;ae:AC$31,F,af;C$-1,F;X	a3;af:A	g,(I)(L);A	F,(I)(G);C$1,F;X	a3;ag:D	Z,O;l(I)(O),O;AK$31,O,ah;K	O,F,O;D	O,O;f(I)(O),O;X	ai;ah:C$255,O;ai:K$1,Z,d;D	d,d;l(I)(d),d;AK$31,d,aj;K	d,F,d;D	d,d;f(I)(d),d;X	ak;aj:C$255,d;ak:K$2,Z,c;D	c,c;l(I)(c),c;AK$31,c,al;K	c,F,c;D	c,c;f(I)(c),c;X	am;al:C$255,c;am:K$3,Z,Z;D	Z,Z;l(I)(Z),Z;AK$31,Z,an;K	Z,F,Z;D	Z,Z;f(I)(Z),Z;X	ao;an:C$255,Z;ao:AH	d,O,R;AH	R,c,R;AH	R,Z,R;l	R,R;AC$31,R,ap;C$-1,F;X	ae;ap:Al$12,d,$8,d;v$255,O,O;AH	O<<18,d,O;Al$6,c,$8,d;v$255,Z,R;v$255,c,c;AH	O,d,P;AI$16,O,$16,O;S$61,R;AG	EQ,R;S$61,c;AG	EQ,c;K	c,R,c;S$1,c;n	aq;D	J,Z;l	O,(I)(Z);AI$8,P,$24,O;K$1,J,J;D	J,J;l	O,(I)(J);X	as;aq:S$2,c;n	ar;D	J,J;l	O,(I)(J);X	as;ar:D	J,R;l	O,(I)(R);AH	Z,d,O;K$2,J,Z;D	Z,Z;l	O,(I)(Z);AI$8,P,$24,O;K$1,J,J;D	J,J;l	O,(I)(J);as:V	c,H,F;X	ae;at:K$3,d,d;au:K	Z,H,c;D	c,R;l(I)(R),R;AK$31,R,av;K	R,F,R;D	R,R;f(I)(R),R;X	aw;av:C$255,R;aw:K$1,c,P;D	P,P;l(I)(P),P;AK$31,P,ax;K	P,F,P;D	P,P;f(I)(P),P;X	ay;ax:C$255,P;ay:K$2,c,T;D	T,T;l(I)(T),T;AK$31,T,az;K	T,F,T;D	T,T;f(I)(T),T;X	b0;az:C$255,T;b0:K$3,c,k;D	k,k;l(I)(k),k;AK$31,k,b1;K	k,F,k;D	k,k;f(I)(k),k;X	b2;b1:C$255,k;b2:AH	P,R,t;AH	t,T,t;AH	t,k,t;l	t,t;AK$31,t,b3;K	d,J,t;AY$6,T,AT;AH	T<<6,k,T;K$2,t,k;D	k,k;l	T,(I)(k);AY$12,P,T;v$16128,AT,k;AH	P<<12,k,P;AI$8,P,$24,P;K$1,t,k;D	k,k;l	P,(I)(k);v$983040,T,P;AH	R<<18,P,R;AI$16,R,$16,R;D	t,P;l	R,(I)(P);K$4,H,H;V$4,O,R;S	H,R;AW	at;K$3,t,J;K$4,c,Z;K$6,d,H;X	ag;b3:C$-1,F;X	ae

TEXT ·Fn18028(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),I;K$20,H,L;D	L,L;A(I)(L),L;N	L,a1;K$40,H,L;D	L,L;A(I)(L),O;V$1,O,Z;A	Z,(I)(L);S$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
K$28,H,L;D	L,L;A(I)(L),H;C$9133085,J;C$1569,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),G
K$36,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C$9133085,J;C$1572,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn18046(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;A(I)(G),G;N	G,a1;C	F,G;C	g,F;X	a3;a1:K$96,G,G;D	G,G;A(I)(G),G;N	G,a2;C	F,G;C	g,F;X	a3;a2:K$144,H,L;D	L,L;s	56(F),(O,Z);A(I)(L),H;r	Z,G;AA	a6;K	G<<4,O,G;s(G),(G,q);C	Ty0(SB),I;r	I,G;n	a5
C	F,m+0(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a4;a3:A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)
a5:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn18051(SB),$128-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
C	32(F),c;A	80(F),R;A	R,108a;V$48,R,P;A	P,80(F);V$20,R,P;D	P,P;C	P,112a;A	g,(c)(P);V$40,R,P;D	P,P;A	H,(c)(P);V$40,R,H;C	Z,d;C	O,Z;C	L,O;C	I,L;C	G,I;C	J,G;C	g,J;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn18052(SB);A 48a,F
C	m+0(FP),c
A	40(c),R;N	R,a0;C	32(c),J;C	112a,G;A(J)(G),H;Y	H,a2;A	F,104a;C	c,F;C F,8a;A H,16a;M ·gcasmFwdFn19216(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a1;a0:C	g,F
A F,r0+40(FP)
W(U)
a1:A	104a,F;C	J,c;a2:A	108a,H;A	H,80(c)
A F,r0+40(FP)
W(U)

TEXT ·Fn18106(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),I;K$20,H,L;D	L,L;A(I)(L),O;V$1,O,Z;A	Z,(I)(L);S$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
K$8,H,L;D	L,L;A(I)(L),H;C$9128963,J;C$71,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),G
K$16,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19245(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C$9128963,J;C$75,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn18115(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a1;C	32(F),I;K$20,H,L;D	L,L;A(I)(L),O;V$1,O,Z;A	Z,(I)(L);S$1,O;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
K$8,H,L;D	L,L;A(I)(L),H;C$9128963,J;C$71,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),G
K$16,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19245(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18963(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C$9128963,J;C$75,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn18123(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a8;a0:C	32(F),L;V$32,I,I;A	I,80(F);K$8,J,I;D	I,I;A(L)(I),I;N	I,a1;C	g,O;X	a2;a1:D	I,O;A(L)(O),O;a2:N	I,a3;C	g,I;X	a4;a3:K$4,I,I;D	I,I;A(L)(I),I;a4:K$4,J,Z;D	Z,Z;K$56,O,O;D	O,O;A(L)(O),O;s	56(F),(d,c);A(L)(Z),L;r	c,O;AA	a7;K	O<<4,d,O;s(O),(O,q);C	Ty7(SB),Z;r	Z,O;n	a6
C	F,m+0(FP)
A	J,l1+12(FP)
C(q),O;C	L,J;C	H,G;C	I,H;M(O)
C	m+0(FP),I
A	40(I),L;Y	L,a5;C	g,F
A F,r0+16(FP)
W(U)
a5:C	32(I),H
A	l1+12(FP),J
K$16,J,J;D	J,J;A	F,(H)(J);A	80(I),H;K$32,H,H;A	H,80(I);S$0,F;AG	NE,F
A F,r0+16(FP)
W(U)
a6:C	O,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn18197(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$8,H,L;D	L,L;C	L,64a;A(I)(L),I;C$24179644,O;S	O,I;n	a0;C	g,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18176(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;C	32(I),L;X	a1;a0:C	g,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18174(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;C	32(I),L;a1:Y	F,a4;K$108,F,O;D	O,O;A(L)(O),Z;K$1,Z,Z;A	Z,(L)(O);C	64a,O;A(L)(O),O;D	O,O;A(L)(O),J
A	l0+8(FP),H
C	F,G;C	I,F;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C$1,F
A F,r0+24(FP)
W(U)
a4:C	g,F
A F,r0+24(FP)
W(U)

TEXT ·Fn18254(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$12,H,I;D	I,I;C	I,64a;A(G)(I),L;N	L,a0
A	J,l1+12(FP)
C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn18225(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),G;C	64a,I;A	F,(G)(I);Y	F,a4
A	l1+12(FP),J
C	F,L
C	m+0(FP),F
a0:K$12,J,I;D	I,I;A(G)(I),G;K$8,L,H;K$8,G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18677(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:N	F,a3;C	g,F
A F,r0+16(FP)
W(U)
a3:C	32(G),H;C	64a,J;A(H)(J),J;K$104,J,J;D	J,J;A(H)(J),G;K$1,G,G;A	G,(H)(J);C$1,F
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn18260(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;C	g,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18232(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;N	F,a0;C	I,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9128802,H;C$361,J;C$8983318,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$10,H;C$524298,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+24(FP)
W(U)
a0:C	32(I),L;K$104,F,O;D	O,O;A(L)(O),Z;K$1,Z,Z;A	Z,(L)(O)
A	l0+8(FP),H
C$116,J;C	F,G;C	I,F;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:C$1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn18281(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$12,J,J;D	J,J;A(G)(J),J;K$8,J,J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn17761(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a4;Y	F,a6;A	F,60a;C	32(J),G
A	l0+8(FP),I
K$12,I,I;D	I,I;A(G)(I),G;N	G,a0;C	I,64a;C	J,F;C F,8a;M ·gcasmFwdFn17725(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a4;C	32(H),G;C	64a,I;A	F,(G)(I);Y	F,a2;C	H,J;C	F,G;A	60a,F;a0:C	G,H;C	F,G;C	J,F;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17742(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;Y	F,a1;C	G,H;C$1,F;X	a3;a1:C	G,H;a2:C	g,F;a3:A	F,56a;C	H,F;A	60a,H;C F,8a;A H,16a;M ·gcasmFwdFn17755(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a5;a4:C	g,F
A F,r0+16(FP)
W(U)
a5:A	56a,F
A F,r0+16(FP)
W(U)
a6:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn18363(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),d;K$48,H,c;D	c,c;A(d)(c),c;Y	c,a1;K$20,c,c;D	c,c;A(d)(c),c;N	c,a0;C	g,c;X	a2;a0:K$40,c,c;D	c,c;A(d)(c),c;X	a2;a1:C	g,c;a2:
C	F,m+0(FP)
A	H,l0+8(FP)
K$8,H,R;D	R,R;C	R,96a;A(d)(R),R;D	R,R;A(d)(R),I;C	g,H;C$1,L;C	c,O;C	g,Z;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn18349(SB);A 48a,F
C	m+0(FP),d
A	40(d),c;N	c,a4;N	F,a3;C	g,F;X	a6;a3:C	32(d),I;C	96a,L;A(I)(L),L;D	L,L;A(I)(L),J
A	l0+8(FP),H
C	F,G;C	d,F;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a5;a4:C	g,F
A F,r0+24(FP)
W(U)
a5:C$1,F;a6:
A F,r0+24(FP)
W(U)

TEXT ·Fn18364(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),d;K$48,H,c;D	c,c;A(d)(c),c;Y	c,a1;K$20,c,c;D	c,c;A(d)(c),c;N	c,a0;C	g,c;X	a2;a0:K$40,c,c;D	c,c;A(d)(c),c;X	a2;a1:C	g,c;a2:
C	F,m+0(FP)
A	H,l0+8(FP)
K$8,H,R;D	R,R;C	R,96a;A(d)(R),R;D	R,R;A(d)(R),I;C	g,H;C	g,L;C	c,O;C	g,Z;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn18349(SB);A 48a,F
C	m+0(FP),d
A	40(d),c;N	c,a4;N	F,a3;C	g,F;X	a6;a3:C	32(d),I;C	96a,L;A(I)(L),L;D	L,L;A(I)(L),J
A	l0+8(FP),H
C	F,G;C	d,F;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18579(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a5;a4:C	g,F
A F,r0+24(FP)
W(U)
a5:C$1,F;a6:
A F,r0+24(FP)
W(U)

TEXT ·Fn184(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,88a;V$16,L,O;A	O,80(F);K$28,H,Z;D	Z,Z;A(I)(Z),Z;N	Z,a1;V$32,L,Z;A	Z,80(F);S$16,L;w	a0
A	J,l1+12(FP)
A	O,92a;V$24,L,O;D	O,O;C	O,96a;C	g,(I)(O);V$24,L,G;C	g,H;C$1000,J;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),I
C	32(I),L;C	96a,O;C(L)(O),O;A	92a,Z;D	Z,d;A	88a,c;V$8,c,R;D	R,R;AB$1,O,P;C$-8543223759426509416,T;UMULH	T,P,P;AB$28,P,P;C$1000000000,T;MSUB	P,O,T,O;D	O,O;C$2199023256,T;AL	T,O,O;AB$41,O,O;C	P,(L)(d);C	O,(L)(R);C	I,F
A	l1+12(FP),J
C	Z,O;C	L,I;C	c,L;a0:A	O,80(F);D	O,H;C(I)(H),H;K$8,J,G;D	G,G;C$4,O;A	O,(I)(G);D	J,J;C	H,(I)(J);X	a2;a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a3;C	H,F;A	88a,L;a2:A	L,80(F)
W(U)
a3:
W(U)

TEXT ·Fn18402(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:V$32,G,G;A	G,80(F);Y	H,a2;K$4,H,G;D	G,G;D	H,I;A(L)(I),O;K$28,O,O;D	O,O;A(L)(O),O;s	56(F),(Z,d);A(L)(G),L;r	d,O;AA	a5;K	O<<4,Z,O;s(O),(O,q);C	Ty2(SB),Z;r	Z,O;n	a4
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,80a;C	I,72a;C(q),J;C	L,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J;C	80a,G;A	g,(J)(G);C	72a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18407(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l0+8(FP),H
C$9134067,J;C$53,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a3;a1:
W(U)
a2:C	F,I;a3:A	80(I),F;K$32,F,F;A	F,80(I)
W(U)
a4:C	O,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn18459(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:V$32,G,G;A	G,80(F);Y	H,a2;K$4,H,G;D	G,G;D	H,I;A(L)(I),O;K$28,O,O;D	O,O;A(L)(O),O;s	56(F),(Z,d);A(L)(G),L;r	d,O;AA	a5;K	O<<4,Z,O;s(O),(O,q);C	Ty2(SB),Z;r	Z,O;n	a4
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,80a;C	I,72a;C(q),J;C	L,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J;C	80a,G;A	g,(J)(G);C	72a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18470(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l0+8(FP),H
C$9134155,J;C$47,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a3;a1:
W(U)
a2:C	F,I;a3:A	80(I),F;K$32,F,F;A	F,80(I)
W(U)
a4:C	O,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn18643(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),G;D	H,I;A(G)(I),L;V$1,L,O;A	O,(G)(I);S$1,L;AW	a1
C	F,m+0(FP)
A	H,l0+8(FP)
K$12,H,I;D	I,I;C	I,64a;A(G)(I),I;K$8,H,L;D	L,L;A(G)(L),J;C	I,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18655(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),J;C	64a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18657(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
K$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19031(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C$9133619,J;C$225,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn18666(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	G,G;A	g,(I)(G);Y	H,a4;Y	J,a3;K$12,J,L;D	L,L;A(I)(L),L;C	·_consts+888(SB),O;A(I)(O),O;S$0,L;C$-1,Z;C$1,F;u	NE,Z,F,d;S	L,O;w	a0;C	d,R;X	a9;a0:K$4,J,O;D	O,O;A(I)(O),O;C	·_consts+896(SB),c;A(I)(c),c;S	O,c;AJ	a1;C	d,R;X	a9;a1:S$0,L;u	NE,F,Z,R;S	O,c;AW	a9;S$0,O;AW	a2;C	g,R;X	a9;a2:D	J,c;A(I)(c),c;C	·_consts+904(SB),P;A(I)(P),P;K	O<<2,c,c;K	O<<2,P,P;V$4,c,c;V$4,P,P;K$1,O,O;X	a7;a3:C$64,F;X	a5;a4:C$64,F;a5:A	F,(I)(G);C	g,F
A F,r0+24(FP)
W(U)
a6:V$4,c,c;V$4,P,P;a7:D	c,T;A(I)(T),T;D	P,k;A(I)(k),k;S	T,k;Ag	a8;AS	a9;V$1,O,O;S$2,O;AJ	a6;C	g,R;X	a9;a8:C	d,R;a9:AK$31,R,ac;Y	J,ab;K$12,H,O;D	O,O;A(I)(O),O;S	L,O;n	af;K$4,J,O;D	O,O;A(I)(O),O;K$4,H,c;D	c,c;A(I)(c),c;S	O,c;Av	af;S$0,L;u	NE,F,Z,L;S	O,c;AW	ag;S$0,O;Ac	aa;D	J,J;A(I)(J),J;D	H,H;A(I)(H),H;K	O<<2,J,J;K	O<<2,H,H;V$4,J,J;V$4,H,H;K$1,O,O;X	ai;aa:C	g,H;X	ad;ab:C$-1,H;X	ad;ac:C$16,F;X	a5;ad:AK$31,H,ae;C$32,F;X	a5;ae:
A F,r0+24(FP)
W(U)
af:C	d,H;X	ad;ag:C	L,d;X	af;ah:V$4,J,J;V$4,H,H;ai:D	J,Z;A(I)(Z),Z;D	H,c;A(I)(c),c;S	Z,c;Ag	af;AS	ag;V$1,O,O;S$2,O;AJ	ah;C	g,H;X	ad

TEXT ·Fn18704(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;K$1,H,H;v$65535,H,J;A	H,H;v$31,H,H;C$29,G;AB	H,G,H;S$4,J;AG	LS,G;v	H,G,H;AK$0,H,a2
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C$9127827,H;C$232,J;C$9020994,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C$57,H;C$231,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Y	L,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	32(F),H;C	·_consts+912(SB),G;K	J<<2,G,J;D	J,J;A(H)(J),F
A F,r0+16(FP)
W(U)

TEXT ·Fn18720(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
UMULL	J,H,H;AB$32,H,L;CBZ	L,a1
A	G,l2+16(FP)
A	I,l3+20(FP)
N	G,a0;N	I,a0;C	g,F;X	a3;a0:C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2
A	l2+16(FP),H
A	l3+20(FP),J
C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C$15,H;C$127,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C	g,F
A F,r0+24(FP)
W(U)
a1:C	G,J;C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18826(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:
A F,r0+24(FP)
W(U)

TEXT ·Fn18774(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;A	80(F),L;V$16,L,O;A	O,80(F);V$8,L,Z;D	Z,Z;A	H,(I)(Z);V$12,L,L;D	L,L;A	G,(I)(L);D	O,L;A	J,(I)(L);A	80(F),L;A	L,68a;V$16,L,Z;A	Z,80(F);V$4,L,L;D	L,L;A	O,(I)(L);C	·_consts+920(SB),L;A(I)(L),H;C$9740247,J;C	O,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn38011(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;A	68a,F;A	F,80(I);M Hp12(SB);X	a1;a0:
W(U)
a1:X	a1

TEXT ·Fn18853(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	G,a0;C	32(F),I;C	g,F;X	a2;a0:C	g,F
A F,r0+24(FP)
W(U)
a1:C	L,F;a2:K	H,F,L;D	L,L;l(I)(L),O;V$65,O,Z;K	J,F,d;D	d,d;l(I)(d),d;V$65,d,c;AN$32,O,R;AN$32,d,P;S$26,Z;u	LO,R,O,O;S$26,c;u	LO,P,d,Z;V	Z,O,O;N	O,a4;f(I)(L),L;Y	L,a3;K$1,F,L;S	L,G;AS	a1;C	g,O;X	a4;a3:C	g,O;a4:C	O,F
A F,r0+24(FP)
W(U)

TEXT ·Fn18861(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$4,H,G;D	G,G;A(J)(G),G;N	G,a1;D	H,G;A(J)(G),G;N	G,a0;C	g,H;X	a2;a0:K$4,G,G;D	G,G;A(J)(G),G;N	G,a1;C	g,H;X	a2;a1:K$24,H,I;D	I,I;f(J)(I),I;AK$0,I,a3;K$8,H,H;D	H,H;A(J)(H),H;K	H,G,H;a2:C	H,F
A F,r0+16(FP)
W(U)
a3:K$16,H,I;D	I,I;A(J)(I),I;K$8,H,H;D	H,H;A(J)(H),H;K	I,G,J;V	H,J,F
A F,r0+16(FP)
W(U)

TEXT ·Fn18878(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a2;C	32(F),I;K$8,H,L;D	L,L;A(I)(L),O;N	O,a0;C$-1,O;X	a1;a0:D	O,O;A(I)(O),O;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
S$0,O;Ac	a3;C	L,80a;X	a6;a2:
W(U)
a3:A(I)(L),H;C F,8a;A H,16a;M ·gcasmFwdFn19439(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4
A	l0+8(FP),H
C$9132556,J;C$119,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a2;a4:
W(U)
a5:V$1,L,O
A	l0+8(FP),H
C	80a,L;a6:A	O,76a;A(I)(L),Z;N	Z,a7;C	g,I;X	a9;a7:D	Z,d;A(I)(d),c;N	c,a8;C	g,I;X	a9;a8:V$1,c,R;A	R,(I)(d);K$8,Z,d;D	d,d;A(I)(d),P;K$4,Z,Z;D	Z,Z;S$0,P;AG	NE,P;S$3,c;AG	LT,c;AH	c,P,c;A	c,(I)(d);A(I)(Z),Z;K	R<<2,Z,Z;D	Z,Z;A(I)(Z),I;a9:C	I,H;C$9132556,J;C$110,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a4;C	32(F),I;A	76a,L;S$1,L;n	a5;C	80a,L;X	a3

TEXT ·Fn18937(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a2
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),L;D	H,O;C	O,80a;A(L)(O),Z;S$1,Z;n	a0;K$4,H,O;D	O,O;A(L)(O),O;K$8,H,Z;D	Z,Z;A(L)(Z),J;C	O,H;C$9131314,G;C$21,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),L
A	l0+8(FP),H
a0:K$16,H,O;D	O,O;C	O,72a;A(L)(O),O;K$20,H,Z;D	Z,Z;A(L)(Z),J;C	O,H;C$9131314,G;C$29,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),L
A	40(L),O;N	O,a1;C	32(L),F;C	72a,H;C	g,(F)(H)
A	l0+8(FP),H
K$8,H,H;D	H,H;C	g,(F)(H);C	80a,H;C	g,(F)(H);X	a2;a1:
W(U)
a2:
W(U)

TEXT ·Fn19106(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;D	H,L;A(I)(L),L;D	J,O;A(I)(O),O;K$12,L,Z;D	Z,Z;A(I)(Z),G;K$12,O,Z;D	Z,Z;A(I)(Z),Z;V	Z,G,Z;N	Z,a1;N	G,a0;C	g,Z;X	a1;a0:K$16,L,L;D	L,L;A(I)(L),H;K$16,O,L;D	L,L;A(I)(L),J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),I
C	32(I),L
A	l0+8(FP),H
A	l1+12(FP),J
C	L,I;C	F,Z
C	m+0(FP),F
a1:Y	Z,a2;C	Z,H;X	ac;a2:K$8,H,L;K$8,J,O;D	L,L;A(I)(L),G;D	O,L;A(I)(L),L;V	L,G,L;N	L,a5;Y	G,a4;K$16,H,L;D	L,L;A(I)(L),H;K$16,J,L;D	L,L;A(I)(L),J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;Y	F,a3
A	l0+8(FP),H
A	l1+12(FP),J
C	L,I;C	F,L
C	m+0(FP),F
X	a5;a3:C	I,F
A	l0+8(FP),H
A	l1+12(FP),J
C	L,I;a4:K$12,H,O;D	O,O;A(I)(O),O;K$12,J,Z;D	Z,Z;A(I)(Z),Z;V	Z,O,L;a5:Y	L,a6;C	L,H;X	ac;a6:K$24,H,L;K$24,J,O;D	L,L;A(I)(L),G;D	O,L;A(I)(L),L;V	L,G,L;N	L,a9;Y	G,a8;K$32,H,L;D	L,L;A(I)(L),H;K$32,J,L;D	L,L;A(I)(L),J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;Y	F,a7
A	l0+8(FP),H
A	l1+12(FP),J
C	F,G;C	I,F;C	L,I;C	G,L;X	a9;a7:C	I,F
A	l0+8(FP),H
A	l1+12(FP),J
C	L,I;a8:K$28,H,G;D	G,G;A(I)(G),G;K$28,J,O;D	O,O;A(I)(O),O;V	O,G,L;a9:Y	L,aa;C	L,H;X	ac;aa:K$44,H,G;D	G,G;A(I)(G),G;v$256,G,G;K$44,J,L;D	L,L;A(I)(L),I;v$256,I,I;S	G,I;w	ab;S$0,G;C$-1,H;C$1,J;u	NE,H,J,H;X	ac;ab:A	G,68a;K$40,H,H;K$40,J,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17056(SB);A 24a,F;C	g,G;V	F,G,G;A	68a,I;S$0,I;u	NE,G,F,H;ac:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn19111(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C	J,H;C$134,J;C$9254522,G;C$8705029,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn18118(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a4;A	F,100a;N	F,a0;C	g,H;X	a2;a0:C	32(L),G;K$12,F,I;D	I,I;A(G)(I),H;N	H,a1;C	g,H;X	a2;a1:C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn19452(SB);A 24a,F
C	m+0(FP),L
C	F,H;A	100a,F;a2:N	H,a3;C	F,H;C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn18110(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4;C$11775,H;C$9172482,J
A	l0+8(FP),G
A	l1+12(FP),I
C	g,L;C	g,O;C	g,Z;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn19121(SB);A 48a,F
C	m+0(FP),d
A	40(d),d;N	d,a4
A F,r0+16(FP)
W(U)
a3:C	F,H
A	l0+8(FP),J
C	L,F;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18098(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;A	F,96a;C	G,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn18110(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a5;a4:C	g,F
A F,r0+16(FP)
W(U)
a5:A	96a,F
A F,r0+16(FP)
W(U)

TEXT ·Fn19170(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;N	J,a0;C	g,d;C	g,O;X	a5;a0:C	32(F),O;D	J,Z;A(O)(Z),Z;Y	Z,a2;K$8,Z,Z;D	Z,Z;A(O)(Z),Z;Y	Z,a1;K$24,Z,Z;X	a3;a1:C	g,Z;X	a3;a2:C	g,Z;a3:N	Z,a4;C	g,O;C	g,d;X	a5;a4:D	Z,d;K$4,Z,Z;D	Z,Z;A(O)(d),d;A(O)(Z),O;a5:
C	F,m+0(FP)
C	J,G;C	d,I;C	O,L;C	H,J;C$24338312,H;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn17447(SB);A 40a,F
C	m+0(FP),O
A	40(O),O;Y	O,a6;C	g,F
A F,r0+16(FP)
W(U)
a6:
A F,r0+16(FP)
W(U)

TEXT ·Fn19201(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;K$16,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn19065(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;S$22,F;w	a0;S$24,F;n	a1;a0:C	32(J),I
A	l0+8(FP),L
K$20,L,L;D	L,L;A(I)(L),I;K$8,I,H;C	J,F
A	l1+12(FP),J
C$1,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn19823(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
A F,r0+16(FP)
W(U)
a1:C	J,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a2;C$9134218,H;C$271,J;C$8897633,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C$33,H;C$113,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Y	L,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn19217(SB),$112-24
E
C m+0(FP),F
C l0+8(FP),H
A l1+16(FP),J
A l2+20(FP),G
C	32(F),I;Y	J,a1
C	H,l0+8(FP)
A	J,l1+16(FP)
A	G,l2+20(FP)
K$4,J,L;D	L,L;A(I)(L),L;Y	L,a0;K$24,L,O;D	O,O;C$11823,Z;A	Z,(I)(O);a0:C	L,H;C$11824,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),G
A	l1+16(FP),I
K$8,I,I;D	I,I;C	I,96a;A(G)(I),H;C$11825,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18717(SB)
C	m+0(FP),F
A	40(F),G;N	G,a2;C	32(F),J;C	96a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18712(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l1+16(FP),H
C$9118368,J;C$250,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I
C	l0+8(FP),H
A	l2+20(FP),G
a1:Y	G,a3;D	G,L;A(I)(L),I;C	H,J;C	g,G;C	I,H;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn19018(SB);A 40a,F
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn19427(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
l(F),AD;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17351(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a6;N	F,a0;C$-1,F;X	a7;a0:C	32(I),G
A	l0+8(FP),H
K$12,H,L;D	L,L;A	g,(G)(L);K$4,H,L;D	L,L;A(G)(L),G;N	G,a1;C	g,F;X	a7;a1:C	L,64a;C	I,F;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17398(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a6;Y	F,a5;C	32(G),H;C	64a,J;A(H)(J),J
A	l0+8(FP),G
K$16,G,I;D	I,I;f(H)(I),I;V$1,J,L;AC$2,I,a3;K$8,G,I;D	I,I;A(H)(I),I;S$0,I;Ac	a2;D	G,G;A(H)(G),G;C	g,F;C	g,O;X	ab;a2:C	g,F;X	a9;a3:N	J,a4;C	g,H;X	a8;a4:D	G,J;A(H)(J),J;K	L<<2,J,J;D	J,J;A(H)(J),H;AI$16,H,$16,J;S$0,J;C$16,G;u	NE,G,g,G;u	NE,J,H,J;AI$8,J,$24,I;S$0,I;C$8,O;u	NE,O,g,O;u	NE,I,J,J;AI$4,J,$28,I;S$0,I;C$4,Z;u	NE,Z,g,Z;u	NE,I,J,J;AI$2,J,$30,I;S$0,I;C$2,d;u	NE,d,g,d;u	NE,I,J,J;S$0,H;AG	NE,H;AH	L<<5,H,H;AH	G,H,H;AH	O,H,H;AH	Z,H,H;AH	d,H,H;S$1,J;AG	HI,J;K	J,H,H;X	a8;a5:C$-1,F;X	a7;a6:C	g,F
A F,r0+24(FP)
W(U)
a7:
A F,r0+24(FP)
W(U)
a8:
A	l3+20(FP),J
Aw$1,J,$31,J;V$100,J,J;S	J,H;AG	GT,F;X	a7;a9:S$0,J;u	NE,F,g,H;X	a8;aa:V$1,I,I;K$4,G,G;V$1,L,L;C	R,F;ab:D	G,Z;A(H)(Z),Z;AI$16,Z,$16,d;S$0,L;C$-1,c;u	NE,F,c,R;S$0,d;u	NE,d,Z,P;AI$8,P,$24,T;S$0,T;u	NE,T,P,P;AI$4,P,$28,k;S$0,k;u	NE,k,P,P;AI$2,P,$30,t;S$0,t;u	NE,t,P,P;S$0,d;Y	L,ac;C	g,Z;X	ad;ac:C$16,d;u	NE,d,g,AT;S$0,T;C$8,T;u	NE,T,g,AO;S$0,k;C$4,k;u	NE,k,g,Ad;S$0,t;C$2,t;u	NE,t,g,Am;S$0,Z;AG	NE,Z;AH	Z,AT,Z;AH	AO,Z,Z;AH	Ad,Z,Z;AH	Am,Z,Z;S$1,P;AG	HI,P;K	P,Z,Z;ad:As	R,d;v$32,d,d;K	O,d,O;K	O,Z,O;S$1,I;n	aa;C	O,F;X	a9

TEXT ·Fn19431(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;N	H,a0;C	g,F;X	a8;a0:N	J,a1;C	g,F;X	a8;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C F,8a;M ·gcasmFwdFn17282(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a6;N	F,a2;C	g,F;X	a8;a2:A	F,80a;C	H,F;C F,8a;M ·gcasmFwdFn17308(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a6;A	F,84a;N	F,a3;C	g,J;X	a5;a3:
A	l0+8(FP),J
A	l1+12(FP),G
A	80a,I;C	F,L;C	H,F;C	L,H;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17352(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a6;N	F,a4;C	L,H;C	g,J;X	a5;a4:C	32(L),J;A	84a,G;K$4,G,I;D	I,I;A(J)(I),J;S$0,J;AG	NE,J;C	L,H;a5:A	J,76a;C	H,F;A	80a,H;C F,8a;A H,16a;M ·gcasmFwdFn17285(SB)
C	m+0(FP),F
A	40(F),J;N	J,a6;A	84a,H;C F,8a;A H,16a;M ·gcasmFwdFn17307(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a7;a6:C	g,F
A F,r0+16(FP)
W(U)
a7:A	76a,F;a8:
A F,r0+16(FP)
W(U)

TEXT ·Fn19478(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),J;D	O,G;C	G,112a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18764(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a4;N	F,a0;C	g,F;X	a5;a0:C	F,H;C	J,F
A	l3+20(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn18763(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;N	F,a1;C	g,F;X	a5;a1:
A	l0+8(FP),H
N	H,a3;A	F,108a;C	32(G),I;C	112a,L;A(I)(L),H;C	G,F;C$15,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18739(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;N	F,a2;C	g,F;X	a5;a2:C	F,H;A	108a,F;a3:
A	l2+16(FP),J
A	l4+24(FP),I
A	l1+12(FP),L
C$11920,O;C$11921,Z;C	F,d;C	G,F;C	d,G;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn19219(SB);A 48a,F
C	m+0(FP),d
A	40(d),d;Y	d,a5;a4:C	g,F
A F,r0+32(FP)
W(U)
a5:
A F,r0+32(FP)
W(U)

TEXT ·Fn19845(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),d;K$8,H,c;D	c,c;A(d)(c),c;Y	c,a4
C	F,m+0(FP)
K$44,c,R;D	R,R;A(d)(R),R;Y	R,a0;s	56(F),(d,c);r	c,R;AA	a8;K	R<<4,d,d;s(d),(d,q);C	Ty11(SB),c;r	c,d;n	a7;C(q),d;C	O,Z;C	L,O;C	g,L;M(d)
C	m+0(FP),d
A	40(d),d;N	d,a1
A F,r0+32(FP)
W(U)
a0:K$20,c,O;D	O,O;A(d)(O),O;Y	O,a3;s	56(F),(Z,d);r	d,O;AA	a6;K	O<<4,Z,O;s(O),(O,q);C	Ty12(SB),Z;r	Z,O;n	a5;C(q),O;C	g,L;M(O)
C	m+0(FP),O
A	40(O),O;Y	O,a2;a1:C	g,F
A F,r0+32(FP)
W(U)
a2:
A F,r0+32(FP)
W(U)
a3:C$1,F
A F,r0+32(FP)
W(U)
a4:C$-1,F
A F,r0+32(FP)
W(U)
a5:C	O,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	d,F;C	c,H;C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);AE$0

TEXT ·Fn19846(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),d;K$8,H,c;D	c,c;A(d)(c),c;Y	c,a4
C	F,m+0(FP)
K$44,c,R;D	R,R;A(d)(R),R;Y	R,a0;s	56(F),(d,c);r	c,R;AA	a8;K	R<<4,d,d;s(d),(d,q);C	Ty11(SB),c;r	c,d;n	a7;C(q),d;C	g,L;C	g,O;C	g,Z;M(d)
C	m+0(FP),d
A	40(d),d;N	d,a1
A F,r0+24(FP)
W(U)
a0:K$20,c,O;D	O,O;A(d)(O),O;Y	O,a3;s	56(F),(Z,d);r	d,O;AA	a6;K	O<<4,Z,O;s(O),(O,q);C	Ty12(SB),Z;r	Z,O;n	a5;C(q),O;C	g,L;M(O)
C	m+0(FP),O
A	40(O),O;Y	O,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:
A F,r0+24(FP)
W(U)
a3:C$1,F
A F,r0+24(FP)
W(U)
a4:C$-1,F
A F,r0+24(FP)
W(U)
a5:C	O,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	d,F;C	c,H;C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);AE$0

TEXT ·Fn19867(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
l(F),AD;N	H,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9124577,H;C$281,J;C$9313422,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$11,H;C$786690,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+32(FP)
W(U)
a0:
A	H,l0+8(FP)
K$24,H,H;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn19813(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;Y	Z,a2;a1:C	g,F
A F,r0+32(FP)
W(U)
a2:N	F,a3;C	g,F
A F,r0+32(FP)
W(U)
a3:C	32(O),H
A	l0+8(FP),J
K$8,J,J;D	J,J;C$1,F;A	F,(H)(J)
A F,r0+32(FP)
W(U)

TEXT ·Fn19873(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
l(F),AD;C$-1,J;C	J,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn19714(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a5;C	32(I),H
A	l1+12(FP),F
Y	F,a0
A	l0+8(FP),J
K$96,J,G;D	G,G;A(H)(G),G;D	F,I;A	G,(H)(I);X	a1;a0:
A	l0+8(FP),J
a1:
A	l2+16(FP),F
Y	F,a2;K$100,J,G;D	G,G;A(H)(G),G;D	F,I;A	G,(H)(I);a2:
A	l3+20(FP),F
Y	F,a3;K$104,J,G;D	G,G;A(H)(G),G;D	F,I;A	G,(H)(I);a3:K$108,J,J;D	J,J;A(H)(J),J
A	l4+24(FP),F
Y	F,a4;D	F,G;A	J,(H)(G);a4:v$1,J,F
A F,r0+32(FP)
W(U)
a5:C	g,F
A F,r0+32(FP)
W(U)

TEXT ·Fn19899(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C F,8a;A H,16a;M ·gcasmFwdFn19828(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;N	F,a0;C	J,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9118514,H;C$107,J;C$9056806,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$11,H;C$108,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C$-1,F
A F,r0+16(FP)
W(U)
a0:C	J,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn19715(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:Y	F,a4;C	32(J),H
A	l0+8(FP),J
K$133,J,J;D	J,J;f(H)(J),H;AK$5,H,a3;C	g,F
A F,r0+16(FP)
W(U)
a3:C$1,F
A F,r0+16(FP)
W(U)
a4:C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn19987(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a2;C	32(F),J;D	H,G;A(J)(G),I;Y	I,a2
C	F,m+0(FP)
C	G,80a;A	I,76a;K$8,I,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17401(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),G;A	76a,I;D	I,I;A(G)(I),H;C$12010,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn19451(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),I;A	76a,L;K$12,L,L;D	L,L;A(I)(L),H;C$9131762,J;C$126,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;A	76a,H;C$9131762,J;C$127,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a1;a0:
W(U)
a1:C	32(I),F;C	80a,H;A	g,(F)(H);a2:
W(U)

TEXT ·Fn19999(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a2;C	32(F),J;D	H,G;A(J)(G),I;Y	I,a2
C	F,m+0(FP)
C	G,80a;A	I,76a;D	I,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17140(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J;A	76a,G;K$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17052(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J;A	76a,G;K$8,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18570(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),I;A	76a,L;K$16,L,L;D	L,L;A(I)(L),H;C$9118740,J;C$91,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;A	76a,H;C$9118740,J;C$92,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a1;a0:
W(U)
a1:C	32(I),F;C	80a,H;A	g,(F)(H);a2:
W(U)

TEXT ·Fn20188(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;V	O,L,O;S$65536,O;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),O;V$32,L,L;A	L,80(F);K$4,H,L;D	L,L;A(O)(L),L;K$4,L,L;D	L,L;A(O)(L),L;s	56(F),(O,Z);r	Z,L;AA	a4;K	L<<4,O,L;s(L),(L,q);C	Ty13(SB),O;r	O,L;n	a3
C	F,m+0(FP)
A	G,l2+16(FP)
C(q),L;C	g,G;C	g,I;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a2
A	l2+16(FP),H
Y	H,a1;Y	F,a1;C	32(L),J;D	H,H;A	g,(J)(H);a1:A	80(L),H;K$32,H,H;A	H,80(L);S$0,F;AG	NE,F
A F,r0+24(FP)
W(U)
a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn20202(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,H;A	g,(G)(H);D	J,J;A(G)(J),G;N	G,a0;C$1,F;X	a6;a0:
C	F,m+0(FP)
C	H,64a;C	J,56a;C F,8a;M ·gcasmFwdFn18029(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a4;C	32(H),G;C	64a,I;A	F,(G)(I);N	F,a1;C	g,J;X	a3;a1:C	56a,I;A(G)(I),J;C	F,G;C	H,F;C	G,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18048(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;Y	F,a2;C$1,F;X	a6;a2:C	32(G),J;C	64a,I;A(J)(I),J;C	G,H;a3:C	H,F;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn18030(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a5;a4:C	g,F
A F,r0+16(FP)
W(U)
a5:C	32(J),H;C	64a,J;A	g,(H)(J);C	g,F;a6:
A F,r0+16(FP)
W(U)

TEXT ·Fn20244(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;V	O,L,O;S$65536,O;AJ	a0;M Hp12(SB);X	a7;a0:C	32(F),O;V$32,L,L;A	L,80(F);K$80,H,L;D	L,L;A(O)(L),L;K$4,L,L;D	L,L;A(O)(L),L;s	56(F),(O,Z);r	Z,L;AA	a6;K	L<<4,O,L;s(L),(L,q);C	Ty13(SB),O;r	O,L;n	a5
C	F,m+0(FP)
A	G,l2+16(FP)
C(q),L;C	g,G;C	g,I;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a4;N	F,a1;C	g,F;X	a3;a1:
A	l2+16(FP),F
Y	F,a2;C	32(L),H;D	F,J;A	g,(H)(J);a2:C$1,F;a3:A	80(L),H;K$32,H,H;A	H,80(L)
A F,r0+24(FP)
W(U)
a4:C	g,F
A F,r0+24(FP)
W(U)
a5:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn2032(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;K$80,H,J;D	J,J;A(F)(J),G;K$1,G,G;A	G,(F)(J);K$88,H,J;D	J,J;A(F)(J),J;K$12,J,J;D	J,J;A(F)(J),J;S	G,J;Ak	a0;K$84,H,H;D	H,H;A(F)(H),J;K$32,J,J;X	a2;a0:
W(U)
a1:K$32,J,J;a2:A	J,(F)(H);K$8,J,G;D	G,G;f(F)(G),G;Y	G,a1;X	a0

TEXT ·Fn2042(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;K$84,H,L;D	L,L;A(I)(L),L;K$8,L,O;D	O,O;A(I)(O),O;N	O,a0;K$56,H,F;D	F,F;A	g,(I)(F);X	a2;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
K$48,H,J;A	J,68a;K$88,H,O;D	O,O;A(I)(O),G;C	L,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn1988(SB)
C	m+0(FP),I
A	40(I),L;N	L,a3;C	32(I),F
A	l0+8(FP),H
K$57,H,J;D	J,J;f(F)(J),J;N	J,a1;C	F,I;X	a2;a1:A	68a,J;D	J,J;A(F)(J),J;D	J,J;A(F)(J),G;V$1,G,G;A	G,(F)(J);C	F,I;a2:K$96,H,F;D	F,F;C	g,(I)(F)
W(U)
a3:
W(U)

TEXT ·Fn20420(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;S$12,G;n	a0;C	32(F),G;D	J,I;A(G)(I),I;K$616,H,L;D	L,L;A	I,(G)(L);K$292,H,L;D	L,L;A	I,(G)(L);K$4,J,I;D	I,I;A(G)(I),I;K$620,H,L;D	L,L;A	I,(G)(L);K$296,H,L;D	L,L;A	I,(G)(L);K$8,J,J;D	J,J;A(G)(J),J;K$624,H,I;D	I,I;A	J,(G)(I);K$300,H,H;D	H,H;A	J,(G)(H);a0:AG	EQ,F
A F,r0+24(FP)
W(U)

TEXT ·Fn20422(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C$9419552,G;X	a1;a0:A	92a,I;K$1,I,H;A	80a,I;K$1,I,I;C	J,F;C	G,J;C	I,G;a1:A	H,92a;A	G,80a;D	H,G;C	G,96a;l(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F;A	F,76a
C	m+0(FP),F
C	32(F),J;A	80a,G;D	G,G;l(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	76a,I;S	I,F;n	a2;C	96a,L;f(G)(L),L;N	L,a0;C	I,F;X	a3;a2:C	F,H;C	I,F;C	H,I;a3:S	I,F;n	a4;C$24424400,F;X	af;a4:
A	l0+8(FP),F
C$9405134,H;X	a6;a5:A	88a,I;K$1,I,F;A	72a,I;K$1,I,H;a6:A	F,88a;A	H,72a;D	F,I;C	I,96a;l(G)(I),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F;A	F,68a
C	m+0(FP),F
C	32(F),J;A	72a,G;D	G,G;l(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	68a,I;S	I,F;n	a7;C	96a,L;f(G)(L),L;N	L,a5;C	I,F;X	a8;a7:C	F,H;C	I,F;C	H,I;a8:S	I,F;n	a9;C$24424408,F;X	af;a9:
A	l0+8(FP),F
C$9399443,H;X	ab;aa:A	84a,I;K$1,I,F;A	64a,I;K$1,I,H;ab:A	F,84a;A	H,64a;D	F,I;C	I,96a;l(G)(I),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F;A	F,60a
C	m+0(FP),F
C	32(F),J;A	64a,G;D	G,G;l(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18778(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	60a,I;S	I,F;n	ac;C	96a,L;f(G)(L),L;N	L,aa;C	I,F;X	ad;ac:C	F,H;C	I,F;C	H,I;ad:S	I,F;w	ae;C$-1,H;X	ag;ae:C$24424416,F;af:D	F,H;A(G)(H),H;ag:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn20521(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;C	I,80a;A	80(F),I;A	I,68a;V$96,I,L;A	L,76a;A	L,80(F);V$76,I,H;C	g,J;C$76,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);A	68a,I;V$80,I,L;D	L,L;C$-1009589776,O;C	80a,Z;A	O,(Z)(L);V$88,I,I;D	I,I;C$1167088121787636990,L;C	L,(Z)(I);A	76a,H;D	H,I;C$-1167088121787636991,L;C	L,(Z)(I)
C	m+0(FP),F
A	l0+8(FP),J
A	l1+12(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20515(SB);A 32a,F
A	l2+16(FP),I
S$0,I;C$28166624,L;u	NE,I,L,H;A	H,72a
C	m+0(FP),F
A	76a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn20518(SB);A 24a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	76a,H;C$96,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),I;Y	I,a1;a0:C	g,F
A F,r0+24(FP)
W(U)
a1:A	68a,H;A	H,80(G);A	72a,F
A F,r0+24(FP)
W(U)

TEXT ·Fn20571(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
l(F),AD;S	I,O;Ak	a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9126649,H;C$397,J;C$8667069,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$106,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+32(FP)
W(U)
a0:
A	G,l2+16(FP)
A	O,l5+28(FP)
C	L,I;C	O,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn20569(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;Y	Z,a2;a1:C	g,F
A F,r0+32(FP)
W(U)
a2:Y	F,a3;C	32(O),H
A	l2+16(FP),J
D	J,J
A	l5+28(FP),G
A	G,(H)(J);a3:S$0,F;AG	NE,F
A F,r0+32(FP)
W(U)

TEXT ·Fn20603(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$556,H;C$9119859,J;C$208,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a5;N	F,a0;C	g,L;X	a3;a0:A	F,68a;C	I,F;C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a5;C	32(H),I;A	68a,L;K$8,L,O;D	O,O;A	F,(I)(O);Y	F,a4;K$544,L,H;D	H,H;C$128,J;A	J,(I)(H)
A	l0+8(FP),F
N	F,a1;C	g,H;X	a2;a1:K$4,F,H;D	H,H;A(I)(H),H;a2:D	L,J;A	H,(I)(J);a3:C	L,F
A F,r0+16(FP)
W(U)
a4:C	H,F;C	L,H;C$9119859,J;C$212,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a6;a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn20604(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$552,H,I;D	I,I;A	g,(G)(I);K$536,H,I;D	I,I;A	g,(G)(I);K$16,H,I;D	I,I;A	g,(G)(I);K$544,H,I;D	I,I;A(G)(I),I;K$548,H,L;D	L,L;K$540,H,O;D	O,O;S$128,I;C$32,I;C$64,Z;u	EQ,I,Z,I;A	I,(G)(L);A(G)(O),I;Y	I,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
C	O,64a;K$20,H,H;C$516,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),G
A	l0+8(FP),H
A	l1+12(FP),J
C	64a,O;a0:A	g,(G)(O);C F,8a;Q(H,J),16a;M ·gcasmFwdFn20605(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a1
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn20616(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$556,H;C$9119859,J;C$208,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a5;N	F,a0;C	g,L;X	a3;a0:A	F,68a;C	I,F;C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a5;C	32(H),I;A	68a,L;K$8,L,O;D	O,O;A	F,(I)(O);Y	F,a4;K$544,L,H;D	H,H;C$256,J;A	J,(I)(H)
A	l0+8(FP),F
N	F,a1;C	g,H;X	a2;a1:K$4,F,H;D	H,H;A(I)(H),H;a2:D	L,J;A	H,(I)(J);a3:C	L,F
A F,r0+16(FP)
W(U)
a4:C	H,F;C	L,H;C$9119859,J;C$212,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a6;a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn20643(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a2;N	J,a0;C$1,F;X	a9;a0:C	32(F),G;D	J,I;A(G)(I),G;N	G,a1;C$1,F;X	a9;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
X	a4;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	G,F;C	O,G;C	L,J;a4:A	J,68a;C$8570374,H;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;Y	F,a5;A	68a,L;K$20,L,L;D	L,O;A(I)(O),O;N	O,a3;C	g,F;X	a6;a5:A	68a,F;a6:N	F,a7;C$1,F;X	a9;a7:K$4,F,L;D	L,L;A(I)(L),L;S$5,L;w	a8;C$1,F;X	a9;a8:K$12,F,L;D	L,L;A(I)(L),J;K$8,F,L;D	L,L;A(I)(L),I;C	G,F
A	l0+8(FP),H
C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20634(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,aa;a9:
A F,r0+16(FP)
W(U)
aa:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn20781(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;C$1600,I;V	G<<1,I,I;S$1351,I;AS	a0
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
A	I,76a;C	32(F),I;C	I,80a;C	g,J;C$200,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l0+8(FP),I
K$396,I,L;D	L,L;C	80a,O;A	g,(O)(L);K$376,I,L;D	L,L;A	g,(O)(L);K$380,I,L;D	L,L
A	l1+12(FP),Z
l	Z,(O)(L);K$372,I,L;D	L,L
A	l2+16(FP),Z
AI$3,Z,$29,Z;A	Z,(O)(L);K$368,I,I;D	I,I;A	76a,L;AI$3,L,$29,L;A	L,(O)(I);a0:
W(U)

TEXT ·Fn20782(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
l(F),AD;C$1600,L;V	G<<1,L,L;S$1351,L;AS	a0
A	H,l0+8(FP)
A	J,l1+12(FP)
A	I,l3+20(FP)
A	L,76a;C	32(F),I;C	I,80a;C	g,J;C$200,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l0+8(FP),I
K$396,I,L;D	L,L;C	80a,O;A	g,(O)(L);K$376,I,L;D	L,L;A	g,(O)(L);K$380,I,L;D	L,L
A	l1+12(FP),Z
l	Z,(O)(L);K$368,I,L;D	L,L;A	76a,Z;AI$3,Z,$29,Z;A	Z,(O)(L);K$372,I,I;D	I,I
A	l3+20(FP),L
AI$3,L,$29,L;A	L,(O)(I);a0:
W(U)

TEXT ·Fn20824(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$400,H;C$9120309,J;C$767,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a0;C	g,F;X	a1;a0:A	F,76a;C	32(I),L;C	L,80a;C	F,H;C	g,J;C$200,G;C	I,F;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);A	76a,F;K$396,F,I;D	I,I;C	80a,L;A	g,(L)(I);K$376,F,I;D	I,I;A	g,(L)(I);K$380,F,I;D	I,I;C$31,O;l	O,(L)(I);K$368,F,I;D	I,I;C$168,O;A	O,(L)(I);K$372,F,I;D	I,I;C$-1,O;A	O,(L)(I);C	·_consts+928(SB),I;C(L)(I),I;K$384,F,O;D	O,O;C	I,(L)(O);C	·_consts+936(SB),I;A(L)(I),I;K$392,F,O;D	O,O;A	I,(L)(O);a1:
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn20834(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$400,H;C$9120309,J;C$769,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a0;C	g,F;X	a1;a0:A	F,76a;C	32(I),L;C	L,80a;C	F,H;C	g,J;C$200,G;C	I,F;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);A	76a,F;K$396,F,I;D	I,I;C	80a,L;A	g,(L)(I);K$376,F,I;D	I,I;A	g,(L)(I);K$380,F,I;D	I,I;C$31,O;l	O,(L)(I);K$368,F,I;D	I,I;C$136,O;A	O,(L)(I);K$372,F,I;D	I,I;C$-1,O;A	O,(L)(I);C	·_consts+928(SB),I;C(L)(I),I;K$384,F,O;D	O,O;C	I,(L)(O);C	·_consts+936(SB),I;A(L)(I),I;K$392,F,O;D	O,O;A	I,(L)(O);a1:
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn20853(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;C	I,64a;K$32,H,H;C	g,J;C$76,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l0+8(FP),I
K$24,I,L;D	L,L;C$-5693941571891892659,O;C	64a,Z;C	O,(Z)(L);K$16,I,L;D	L,L;C$1599121648331468988,O;C	O,(Z)(L);K$8,I,L;D	L,L;C$-2699338429197172009,O;C	O,(Z)(L);D	I,I;C$5266030373879420527,L;C	L,(Z)(I);C$1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn20877(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
C	32(F),I;D	H,L;A(I)(L),L;K$144,L,L;D	L,L;A(I)(L),L;K$12,L,L;D	L,L;K$16,H,O;D	O,O;A(I)(O),O;A	O,68a;K$8,H,Z;D	Z,Z;A(I)(Z),J;A(I)(L),I;A	I,64a;C	O,H;C$400,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB)
C	m+0(FP),F
A	68a,H
A	l2+16(FP),J
C$32,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,H
A	l3+20(FP),J
A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,H
A	l4+24(FP),J
A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20783(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;A	68a,H
A	l5+28(FP),J
A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20784(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:C	g,F
A F,r0+40(FP)
W(U)
a1:C$1,F
A F,r0+40(FP)
W(U)

TEXT ·Fn20885(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
C	32(F),I;D	H,L;A(I)(L),L;K$144,L,L;D	L,L;A(I)(L),L;K$12,L,L;D	L,L;A(I)(L),L;A	L,64a;K$16,H,L;D	L,L;A(I)(L),L;A	L,68a;K$8,H,O;D	O,O;A(I)(O),J;C	L,H;C$112,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB)
C	m+0(FP),F
A	68a,H
A	l2+16(FP),J
C$22,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20708(SB);A 32a,F
C	m+0(FP),F
A	68a,H
A	l3+20(FP),J
A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20708(SB);A 32a,F
C	m+0(FP),F
A	68a,H
A	l4+24(FP),J
A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20708(SB);A 32a,F
C	m+0(FP),F
C	32(F),I;A	68a,J;K$108,J,L;D	L,L;A	64a,O;A	O,(I)(L)
A	l5+28(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20710(SB);A 24a,F
C	m+0(FP),I
A	40(I),I;Y	I,a0;C	g,F
A F,r0+40(FP)
W(U)
a0:C$1,F
A F,r0+40(FP)
W(U)

TEXT ·Fn20896(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;K$136,H,L;D	L,L;A(I)(L),H;C$9118904,J;C$25,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),J
A	l0+8(FP),G
K$160,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·Fn17981(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J
A	l0+8(FP),G
K$156,G,G;D	G,G;C	G,64a;A(J)(G),H;C F,8a;A H,16a;M ·Fn17981(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J
A	l0+8(FP),G
K$164,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18470(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),G;C	64a,I;C	g,(G)(I)
A	l0+8(FP),H
C$64,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1
A	l0+8(FP),H
C$9118904,J;C$130,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn20924(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;V$32,L,O;C	32(F),Z;A	O,80(F);N	I,a0;C	g,H;X	a4;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	L,96a;A	O,100a;K$4,I,L;D	L,L;A(Z)(L),H;D	I,L;A(Z)(L),L;K$52,L,L;D	L,L;A(Z)(L),I;C	O,J;C$32,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn19282(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a2;S$0,F;AW	a1;C	L,F;A	96a,L;C	g,H;X	a4;a1:C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	100a,I
A	l3+20(FP),L
C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn20921(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;N	Z,a2;A	F,92a;C	O,F;A	100a,H;C$32,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18832(SB)
C	m+0(FP),G
A	40(G),I;Y	I,a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	G,F;A	96a,L;A	92a,H;a4:A	L,80(F);C	H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn2110(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$28,H,I;D	I,I;A(G)(I),I;N	I,a1;K$16,H,F;D	F,F;A(G)(F),F;K$20,H,I;D	I,I;A(G)(I),I;K$24,H,H;D	H,H;A(G)(H),H;K$8,J,L;D	L,L;A	H,(G)(L);K$4,J,L;D	L,L;A	I,(G)(L);D	J,J;A	F,(G)(J);Aa$65280,H;w	a0;D	F,F;A(G)(F),H;K$1,H,H;A	H,(G)(F);a0:
W(U)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a2
W(U)
a2:
W(U)

TEXT ·Fn21406(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$709,J;C$8973334,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21407(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21409(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$710,J;C$8973116,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21407(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21411(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$716,J;C$8973532,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21412(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21413(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$718,J;C$8973766,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21412(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21415(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$721,J;C$8973598,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21416(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21418(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$722,J;C$8973658,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21416(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21420(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$723,J;C$8973579,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21416(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21422(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$724,J;C$8973641,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21416(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21424(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$728,J;C$8973782,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21470(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21426(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$729,J;C$8973618,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21470(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21428(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$730,J;C$8973742,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21470(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21429(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$732,J;C$8973547,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21430(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21432(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$733,J;C$8973132,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21430(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21434(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$736,J;C$8973720,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21469(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21436(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$737,J;C$8973698,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21469(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21438(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$738,J;C$8973676,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn21469(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21440(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$742,J;C$8973182,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21442(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$743,J;C$8973380,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21444(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$744,J;C$8973304,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21446(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$745,J;C$8973502,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21448(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$746,J;C$8973243,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21450(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$747,J;C$8973441,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21452(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$748,J;C$8973151,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21454(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$749,J;C$8973349,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21456(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$750,J;C$8973273,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21458(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$751,J;C$8973471,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21460(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$752,J;C$8973212,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21462(SB),$80-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
Y	I,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9120825,H;C$753,J;C$8973410,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$524550,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+40(FP)
W(U)
a0:
A	G,l2+16(FP)
A	L,l4+24(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn20062(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a3;A	F,68a;C	F,H
A	l2+16(FP),J
C	G,F
A	l4+24(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20903(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17198(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+40(FP)
W(U)
a2:A	64a,F
A F,r0+40(FP)
W(U)
a3:C	g,F
A F,r0+40(FP)
W(U)

TEXT ·Fn21477(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;K$36,H,L;D	L,L;A(I)(L),H;C$9129468,J;C$289,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),G
K$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18147(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
K$8,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18147(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
K$20,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·Fn17981(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),L
A	l0+8(FP),O
K$24,O,Z;D	Z,Z;A(L)(Z),H;K$28,O,O;D	O,O;A(L)(O),J;C$9129468,G;C$293,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn18831(SB)
C	m+0(FP),F
A	40(F),L;N	L,a0
A	l0+8(FP),H
C$9129468,J;C$295,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn2157(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$28,H,I;D	I,I;A(G)(I),I;Y	I,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
W(U)
a0:
A	J,l1+12(FP)
K$16,H,J;D	J,J;A(G)(J),J;V$8,J,J;D	J,J;A(G)(J),J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn1939(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;A	F,68a;C	J,F;C$1,H;C$4,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),J;D	F,I;A	68a,L;A	L,(J)(I);Y	F,a3;C	F,H;C	G,F;C F,8a;A H,16a;M ·gcasmFwdFn2014(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:
W(U)
a2:C	32(J),H
A	l1+12(FP),J
K$8,J,G;D	G,G;C$776,I;A	I,(H)(G);D	J,J;A	F,(H)(J)
W(U)
a3:
A	l1+12(FP),F
K$8,F,F;D	F,F;C$1,H;A	H,(J)(F)
W(U)

TEXT ·Fn21600(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;N	H,a0;C	g,I;X	a1;a0:C	32(F),I;K$4,H,L;D	L,L;A(I)(L),I;a1:
C	F,m+0(FP)
A	I,68a;C$64,H;C$9121190,J;C$68,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a4;Y	F,a2;C	32(I),H;K$48,F,J;D	J,J;C$1074790400,G;C	G,(H)(J);K$40,F,J;D	J,J;C$1,G;C	G,(H)(J);K$32,F,J;D	J,J;C$8,G;C	G,(H)(J);K$24,F,J;D	J,J;C$1048576,G;C	G,(H)(J);D	F,J;A	68a,G;A	G,(H)(J);X	a3;a2:C	g,F;a3:
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn21731(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$12,H;C$9126541,J;C$126,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;Y	F,a3;C	32(I),L
A	l0+8(FP),O
D	O,Z;C(L)(Z),Z;D	F,d;C	Z,(L)(d);K$8,O,O;D	O,O;A(L)(O),O;K$8,F,Z;D	Z,Z;A	O,(L)(Z);K$4,F,O;D	O,O;A(L)(O),O;Y	O,a2;K$84,O,O;D	O,O;A(L)(O),Z;K$1,Z,d;A	d,(L)(O);S$0,Z;AW	a1;C	F,H;C$9126541,J;C$132,G;C	I,F;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a3;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:
A F,r0+16(FP)
W(U)
a2:
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn21757(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
Aa$7,J;n	a0;C	g,I;X	a4;a0:N	H,a1;C	g,I;X	a4;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18180(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;S$0,F;AG	NE,I
A	l1+12(FP),L
Aa$3,L;AG	EQ,O;v	I,O,I;w	a4;Y	F,a4;v$1,L,I;C	G,F
A	l0+8(FP),H
A	l2+16(FP),J
C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18181(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:S$0,F;AG	NE,H;C	H,I;a4:C	I,F
A F,r0+24(FP)
W(U)

TEXT ·Fn21783(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
Aa$7,J;n	a0;C	g,I;X	a4;a0:N	H,a1;C	g,I;X	a4;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn18231(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;S$0,F;AG	NE,I
A	l1+12(FP),L
Aa$3,L;AG	EQ,O;v	I,O,I;w	a4;Y	F,a4;v$1,L,I;C	G,F
A	l0+8(FP),H
A	l2+16(FP),J
C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18238(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:S$0,F;AG	NE,H;C	H,I;a4:C	I,F
A F,r0+24(FP)
W(U)

TEXT ·Fn21833(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;N	H,a0;C	g,H;X	a4;a0:C	32(F),G;AC$1,J,a2;K$8,H,I;D	I,I;f(G)(I),I;AK$0,J,a1;v$1,I,H;X	a4;a1:AK$0,I,a3;C	g,H;X	a4;a2:AK$0,J,a3;C$1,H;X	a4;a3:K$68,H,H;D	H,H;A(G)(H),H;S$0,H;AG	NE,H;a4:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn21923(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;N	H,a0;C	g,F;X	a4;a0:v$3,J,G;N	G,a1;C$1,F;X	a4;a1:C	32(F),I;S$2,G;w	a6;K$40,H,L;D	L,L;A(I)(L),I;N	I,a2;C	g,F;X	a4;a2:S$3,G;w	a3;C$1,F;X	a4;a3:
C	F,m+0(FP)
C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn21924(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a5;a4:
A F,r0+24(FP)
W(U)
a5:C	g,F
A F,r0+24(FP)
W(U)
a6:K$32,H,H;D	H,H;A(I)(H),H;S$0,H;AG	NE,F
A F,r0+24(FP)
W(U)

TEXT ·Fn2202(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;V$32,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),G;A	48a,I;V$12,I,L;D	L,L;C$9066992,O;A	O,(G)(L);V$16,I,L;D	L,L;C$8466341,O;A	O,(G)(L);V$16,I,J;C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,I;V$28,I,I;D	I,I;C$9433440,L;A	L,(G)(I);A	52a,J;D	J,I;C$8741170,L;A	L,(G)(I);C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),H
A	40(H),J;Y	J,a1;a0:
W(U)
a1:A	48a,F;A	F,80(H)
W(U)

TEXT ·Fn22071(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$16,H;C$9120041,J;C$72,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a0;C	g,G;X	a1;a0:A	F,68a;C	I,F;C F,8a;M ·gcasmFwdFn18029(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;C	32(H),J;A	68a,G;K$4,G,I;D	I,I;A	F,(J)(I);Y	F,a2;D	G,H
A	l0+8(FP),I
A	I,(J)(H);a1:C	G,F
A F,r0+16(FP)
W(U)
a2:C	H,F;C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn18030(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;A	68a,J;K$8,J,H;C F,8a;A H,16a;M ·gcasmFwdFn20064(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;A	68a,H;C$9120041,J;C$61,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a4;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn22186(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$144,H;C$9133386,J;C$329,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;N	F,a0;C	g,F
A F,r0+16(FP)
W(U)
a0:C	32(I),H
A	l0+8(FP),J
K$92,J,G;D	G,G;C$2147483647,I;A	I,(H)(G);K$84,J,G;D	G,G;C$9223372034707292159,L;C	L,(H)(G);K$76,J,G;D	G,G;A	I,(H)(G);K$140,J,G;D	G,G;A	F,(H)(G);K$68,J,J;D	J,J;C$65536,G;A	G,(H)(J);C$1,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn22201(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	J,a0;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C$9132964,H;C$53,J;C$8436475,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C$57,H;C$229,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1;C	g,F
A F,r0+24(FP)
W(U)
a0:
A	H,l0+8(FP)
C$8,H;C$9132964,J;C$57,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18827(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:N	F,a3;C	g,F
A F,r0+24(FP)
W(U)
a3:C	32(I),H;K$4,F,J;D	J,J;A	g,(H)(J);D	F,J
A	l0+8(FP),G
A	G,(H)(J)
A F,r0+24(FP)
W(U)

TEXT ·Fn22218(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;N	H,a0;C$1,F;X	a5;a0:C	32(F),J;K$40,H,H;D	H,H;A(J)(H),J;Y	J,a1;C$1,F;X	a5;a1:
C	F,m+0(FP)
C	H,64a;C F,8a;M ·gcasmFwdFn19029(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;C	32(H),J;C	64a,G;A	F,(J)(G);Y	F,a2;C$1,F;X	a5;a2:C	H,F;C F,8a;M ·gcasmFwdFn17928(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3;C$9129765,H;C$289,J;C$8854524,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17929(SB)
C	m+0(FP),F
A	40(F),I;N	I,a3;C$57,H;C$180,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn17930(SB)
C	m+0(FP),L
A	40(L),L;Y	L,a4;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:C	g,F;a5:
A F,r0+16(FP)
W(U)

TEXT ·Fn22243(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$340,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
K$336,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·Fn17981(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),I
A	l0+8(FP),L
K$344,L,L;D	L,L;A(I)(L),H;C$9130168,J;C$630,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),L
K$4,L,L;D	L,L;A(I)(L),H;C$9130168,J;C$631,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),J
A	l0+8(FP),G
K$8,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn18226(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C$9130168,J;C$633,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18829(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn2250(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;A	80(F),O;V$16,O,I;A	I,80(F);K$28,J,Z;D	Z,Z;A(L)(Z),Z;v$3968,Z,d;j	d,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;j	F0,d;v$3968,Z,Z;S$1,d;n	a0;C	·_consts+144(SB),H;RBITW	Z,J;CLZW	J,J;K	J,H,H;D	H,H;f(L)(H),H;X	a1;a0:
C	F,m+0(FP)
A	O,68a;D	I,O;A	Z,(L)(O);C	g,J;C$9538119,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn2270(SB)
C	m+0(FP),L
A	40(L),O;N	O,a2;C	L,F;A	68a,O;C$-1,H;a1:A	O,80(F);C	H,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn22785(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C$268435456,I;S	I,G;Ag	a0
C	F,m+0(FP)
A	H,l0+8(FP)
X	a3;a0:Y	G,a1;AY$3,G,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn22786(SB);a1:C$1,F
A F,r0+24(FP)
W(U)
a2:
C	m+0(FP),F
A	l0+8(FP),H
C	I,J;C	L,G;a3:A	G,64a;A	J,68a;C$-2147483648,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn22786(SB);A	68a,I;C$268435456,L;K	L,I,I;A	64a,O;V	L,O,L;C$268435455,O;S	O,L;AS	a2
C	m+0(FP),F
A	l0+8(FP),H
C	L,G;C	I,J;X	a0

TEXT ·Fn22833(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$52,H,L;D	L,L;f(I)(L),L;K$208,H,O;AC$0,L,a0
A	H,l0+8(FP)
A	J,l1+12(FP)
C	O,H;C	g,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20178(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I;C	I,64a
A	l0+8(FP),I
K$272,I,J
A	l1+12(FP),H
C$16,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB)
A	l0+8(FP),I
K$12,I,I;D	I,I;C$16,L;C	64a,O;A	L,(O)(I);X	a3;a0:K$12,H,L;D	L,L;A(I)(L),G;C	O,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn20178(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:Y	F,a3;C	g,F;X	a4;a3:C$1,F;a4:
A F,r0+16(FP)
W(U)

TEXT ·Fn22838(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),c;A	80(F),R;A	R,100a;V$16,R,P;A	P,80(F);K$108,H,P;D	P,P;C	P,112a;A(c)(P),P;V$4,R,T;D	T,T;C	T,104a;A	P,(c)(T);K$116,H,P;D	P,P;A(c)(P),P;K$80,H,T;D	T,T;f(c)(T),T;K$48,H,k;D	k,k;A(c)(k),d;K$32,H,L;V$4,R,O;AI$1,T,$1,Z;C	G,H;C	I,G;C	P,I;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn22759(SB)
C	m+0(FP),c
A	40(c),R;Y	R,a0;C	g,F
A F,r0+24(FP)
W(U)
a0:C	32(c),H;C	104a,J;A(H)(J),J;C	112a,G;A	J,(H)(G);A	100a,H;A	H,80(c);C$1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn22839(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),d;A	80(F),c;A	c,100a;V$16,c,R;A	R,80(F);K$108,H,R;D	R,R;C	R,112a;A(d)(R),R;V$4,c,c;D	c,c;C	c,104a;A	R,(d)(c);K$116,H,c;D	c,c;A(d)(c),c;K$80,H,R;D	R,R;f(d)(R),R;K$48,H,P;D	P,P;A(d)(P),Z;K$32,H,L;AI$1,R,$1,O;C	G,H;C	I,G;C	c,I;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn22761(SB)
C	m+0(FP),d
A	40(d),c;Y	c,a0;C	g,F
A F,r0+24(FP)
W(U)
a0:C	32(d),H;C	104a,J;A(H)(J),J;C	112a,G;A	J,(H)(G);A	100a,H;A	H,80(d);C$1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn23004(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
N	J,a0;C	g,F;X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;K$1,F,J;A	J,80a;D	J,H
A	l0+8(FP),G
Y	G,a1
C	m+0(FP),F
C	H,J;C	G,H;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn22872(SB);A 32a,F
C	m+0(FP),G
A	40(G),I;Y	I,a4;X	a2;a1:
C	m+0(FP),F
STP(F,H),8a;M ·gcasmFwdFn22859(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	J,G;a4:N	F,a5;C	g,F;X	a6;a5:A	76a,I;AM$1,I;w	a6;A	F,84a;C	F,H
A	l1+12(FP),J
C	G,F;A	80a,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	84a,F;a6:
A F,r0+16(FP)
W(U)

TEXT ·Fn23180(SB),$64-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
C	32(F),L;A	80(F),O;V$16,O,Z;A	Z,80(F);D	H,Z;A(L)(Z),Z;K$8,Z,Z;D	Z,Z;A(L)(Z),L;s	56(F),(Z,d);r	d,L;AA	a4;K	L<<4,Z,L;s(L),(L,q);C	Ty14(SB),Z;r	Z,L;n	a3
C	F,m+0(FP)
A	G,l2+24(FP)
A	O,52a;C(q),L;V$4,O,O;C$4,G;C	J,I;C	O,J;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a2;N	F,a0;C	32(L),H;A	52a,J;V$4,J,G;D	G,G;A(H)(G),G
A	l2+24(FP),I
D	I,I;RORW$16,G,O;AN	G,O,O;C$4278255360,Z;v	Z,O,O;RORW$8,G,G;AN	O>>8,G,G;A	G,(H)(I);X	a1;a0:A	52a,J;a1:A	J,80(L)
A F,r0+32(FP)
W(U)
a2:C	g,F
A F,r0+32(FP)
W(U)
a3:C	L,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AE$0

TEXT ·Fn23181(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),L;X	a1;a0:C	O,H;a1:K$32,H,O;D	O,O;A(L)(O),Z;S$6,Z;Ak	a2;C$1,I;X	a4;a2:v$31,Z,Z;C$1,I;AY	Z,I,Z;C$97,d;Aa	d,Z;w	a4;K$20,H,Z;D	Z,Z;A(L)(Z),Z;S	Z,J;AA	a4;A	H,76a;C	O,80a;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn22937(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a5;C	32(L),O;N	F,a3;C	L,F;A	76a,H
A	l1+12(FP),J
A	l2+16(FP),G
C$1,I;C	O,L;X	a4;a3:C	80a,Z;A	F,(O)(Z);C	L,F;A	76a,H
A	l1+12(FP),J
A	l2+16(FP),G
C$1,I;C	O,L;a4:K$48,H,O;D	O,O;A(L)(O),O;N	O,a0
W(U)
a5:
W(U)

TEXT ·Fn23212(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),J;K$72,H,G;D	G,G;A(J)(G),H;K$28,H,G;D	G,G;f(J)(G),G;AK$5,G,a0
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn22906(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a1
W(U)
a0:K$20,H,F;D	F,F;A(J)(F),F;K$144,F,G;D	G,G;A(J)(G),I;A	H,(J)(G);K$16,H,H;D	H,H;A	I,(J)(H);K$128,F,F;D	F,F;A(J)(F),H;V$1,H,H;A	H,(J)(F)
W(U)
a1:
W(U)

TEXT ·Fn23245(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;a0:C F,8a;A H,16a;M ·gcasmFwdFn22918(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J
A	l0+8(FP),H
K$17,H,G;D	G,G;f(J)(G),G;C$144,I;Aa	I,G;n	a0
A	l1+12(FP),F
K$16,F,G;D	G,G;A(J)(G),G;K$16,H,I;D	I,I;A	G,(J)(I);K$8,F,G;D	G,G;C(J)(G),G;K$8,H,L;D	L,L;C	G,(J)(L);D	F,G;C(J)(G),G;D	H,H;C	G,(J)(H);K$17,F,F;D	F,F;f(J)(F),F;AK$5,F,a1;AQ(J)(I),F;C$36863,H;v	H,F,F
A	l2+16(FP),H
AH	H,F,F;AP	F,(J)(I);a1:
W(U)
a2:
W(U)

TEXT ·Fn23250(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$36,H,G;D	G,G;A(J)(G),G;D	G,I;f(J)(I),L;S$3,L;Ag	a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	I,64a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn23068(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a5;C	32(J),H;Y	F,a0
A	l0+8(FP),J
K$24,J,G;D	G,G;A	g,(H)(G);X	a3;a0:C	64a,G;f(H)(G),L;C	H,J
A	l0+8(FP),H
a1:K$24,H,G;D	G,G;A	g,(J)(G);N	L,a2;C	g,F;X	a4;a2:C	g,F;C	J,G;C	H,J;C	G,H;a3:K$2,J,J;D	J,J;C$1,G;l	G,(H)(J);a4:
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn2368(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,64a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$56,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,60a;C	32(J),G;D	F,I;C	g,(G)(I);A	g,(G)(I);K$8,F,H;A	H,56a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,J;K$32,J,G;D	G,G;A	g,(H)(G);C	64a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$40,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:K$28,J,J;D	J,J;C$27976012,G;A	G,(H)(J);A	56a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn2371(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;V$32,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),G;A	48a,I;V$12,I,L;D	L,L;C$9066992,O;A	O,(G)(L);V$16,I,L;D	L,L;C$8466894,O;A	O,(G)(L);V$16,I,J;C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,I;V$28,I,I;D	I,I;C$9066992,L;A	L,(G)(I);A	52a,J;D	J,I;C$8466881,L;A	L,(G)(I);C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),H
A	40(H),J;Y	J,a1;a0:
W(U)
a1:A	48a,F;A	F,80(H)
W(U)

TEXT ·Fn23880(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;K$8,H,I;D	I,I;A(G)(I),I;K$16,I,L;D	L,L;AP(G)(L),L;AC$31,L,a0;K$8,I,F;D	F,F;A(G)(F),F;X	a1;a0:
C	F,m+0(FP)
C$24,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),G;a1:Y	F,a2;K$8,F,H;D	H,H;C(G)(H),J;K$1,J,J;C	J,(G)(H);D	F,F;C(G)(F),H;Az	H,a2;C	J,(G)(F);a2:
W(U)
a3:
W(U)

TEXT ·Fn23890(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;K$8,H,I;D	I,I;A(G)(I),I;K$16,I,L;D	L,L;AP(G)(L),L;AC$31,L,a0;K$8,I,I;D	I,I;A(G)(I),I;X	a1;a0:
A	H,l0+8(FP)
C$8,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),L
A	l0+8(FP),H
C	F,I;C	L,G
C	m+0(FP),F
a1:Y	I,a2;D	I,I;A(G)(I),J;Y	J,a2;C	I,64a;C F,8a;Q(H,J),16a;M ·gcasmFwdFn23002(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),J;C	64a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn22976(SB)
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),F;C	64a,H;A	g,(F)(H);a2:
W(U)
a3:
W(U)

TEXT ·Fn23892(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;K$8,H,I;D	I,I;A(G)(I),I;K$16,I,L;D	L,L;AP(G)(L),L;AC$31,L,a0;K$8,I,J;D	J,J;A(G)(J),J;X	a1;a0:C$8,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),I;C	F,J;C	I,G
C	m+0(FP),F
a1:Y	J,a2;K$4,J,I;D	I,I;A(G)(I),L;V$1,L,O;A	O,(G)(I);S$1,L;n	a2;D	J,J;C	J,64a;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn22976(SB)
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),F;C	64a,H;A	g,(F)(H);a2:
W(U)
a3:
W(U)

TEXT ·Fn23894(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;K$8,H,I;D	I,I;A(G)(I),I;K$16,I,L;D	L,L;AP(G)(L),L;AC$31,L,a0;K$8,I,I;D	I,I;A(G)(I),I;X	a1;a0:
A	H,l0+8(FP)
C	g,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),L
A	l0+8(FP),H
C	F,I;C	L,G
C	m+0(FP),F
a1:Y	I,a2;K$8,I,I;D	I,I;A(G)(I),J;Y	J,a2;C	I,64a;C F,8a;Q(H,J),16a;M ·gcasmFwdFn23002(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),J;C	64a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn22976(SB)
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),F;C	64a,H;A	g,(F)(H);a2:
W(U)
a3:
W(U)

TEXT ·Fn23896(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;K$8,H,I;D	I,I;A(G)(I),I;K$16,I,L;D	L,L;AP(G)(L),L;AC$31,L,a0;K$8,I,I;D	I,I;A(G)(I),I;X	a1;a0:
A	H,l0+8(FP)
C$16,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn23012(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),L
A	l0+8(FP),H
C	F,I;C	L,G
C	m+0(FP),F
a1:Y	I,a2;K$8,I,I;D	I,I;A(G)(I),J;Y	J,a2;C	I,64a;C F,8a;Q(H,J),16a;M ·gcasmFwdFn23002(SB)
C	m+0(FP),F
A	40(F),G;N	G,a3;C	32(F),J;C	64a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn22976(SB)
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),F;C	64a,H;A	g,(F)(H);a2:
W(U)
a3:
W(U)

TEXT ·Fn23942(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	J,64a;V$16,J,J;A	J,68a;A	J,80(F);K$8,H,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;Y	F,a0;D	F,H
A	l0+8(FP),I
C	I,(G)(H);K$8,F,H;X	a1;a0:A	68a,I;D	I,L
A	l0+8(FP),O
A	O,(G)(L);C	J,F;C$7,H;C$8402368,J;C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn22847(SB)
C	m+0(FP),I
A	40(I),L;N	L,a2;C	I,J;C	g,H;a1:A	64a,G;A	G,80(J);C	H,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn23969(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	G,G;A(I)(G),G;K$16,G,L;D	L,L;AQ(I)(L),L;C$4031,O;v	O,L,L;S$2561,L;n	a0;K$19,G,L;D	L,L;f(I)(L),L;S$112,L;n	a0
C	F,m+0(FP)
A	G,68a;K$4,H,L;D	L,L;A(I)(L),L;K$8,L,L;D	L,L;D	G,G;A(I)(G),H;A(I)(L),G;A	G,64a;C$8636349,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F;N	F,a0
C	m+0(FP),F
C	32(F),F;A	68a,H;K$8,H,H;D	H,H;A(F)(H),H;Y	H,a0;D	H,H;A	64a,J;A	J,(F)(H);a0:
W(U)

TEXT ·Fn24009(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$24,H,I;D	I,I;A(G)(I),I;S$3,I;n	a0;C	g,H;X	a3;a0:K$56,H,L;D	L,L;A(G)(L),L;Y	L,a1;K$8,L,H;D	H,H;C(G)(H),H;X	a3;a1:S$5,I;AJ	a2;K$52,H,H;D	H,H;A(G)(H),H;K$8,H,H;D	H,H;A(G)(H),H;K$24,H,H;D	H,H;C(G)(H),H;X	a3;a2:
C	F,m+0(FP)
A	J,l1+12(FP)
K$48,H,I;D	I,I;A(G)(I),H;C	g,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn22902(SB);C 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;C	32(G),G
A	l1+12(FP),J
C	F,H;a3:D	J,J;C	H,(G)(J);C	g,F
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn24073(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C l3+24(FP),I
A	80(F),L;A	96(F),O;V	O,L,O;S$65536,O;AJ	a0;M Hp12(SB);X	a7;a0:C	32(F),O;V$32,L,L;A	L,80(F);K$40,J,L;D	L,L;A(O)(L),L;K$16,L,Z;D	Z,Z;A(O)(Z),O;s	56(F),(Z,d);r	d,O;AA	a6;K	O<<4,Z,O;s(O),(O,q);C	Ty14(SB),Z;r	Z,O;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),O;C	L,J;M(O)
C	m+0(FP),L
A	40(L),O;N	O,a2;Y	F,a1;C	32(L),H
A	l1+12(FP),J
K$8,J,J;D	J,J;A	g,(H)(J);X	a4;a1:C	L,F
A	l0+8(FP),H
A	l1+12(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn24081(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a3;a2:C	g,F
A F,r0+32(FP)
W(U)
a3:C	G,L;a4:A	80(L),H;K$32,H,H;A	H,80(L)
A F,r0+32(FP)
W(U)
a5:C	O,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn24304(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),O;V$16,O,Z;C	32(F),d;A	Z,80(F);S$0,J;u	NE,H,g,Z;N	Z,a0;D	L,H;A	g,(d)(H);C$43,H;X	a1;a0:
C	F,m+0(FP)
A	O,100a;V$4,O,Z;D	Z,Z;A	H,(d)(Z);V$8,O,Z;D	Z,Z;A	J,(d)(Z);V$8,O,O;C	G,H;C	I,J;C$16105,G;C	O,I;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn24289(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;N	Z,a2;C	F,H;C	O,F;A	100a,O;a1:A	O,80(F);C	H,F
A F,r0+32(FP)
W(U)
a2:C	g,F
A F,r0+32(FP)
W(U)

TEXT ·Fn24305(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),O;A	96(F),Z;V	Z,O,Z;S$65536,Z;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),Z;V$32,O,O;A	O,80(F);K$4,H,O;D	O,O;A(Z)(O),O;Y	O,a1;D	H,d;D	O,c;A(Z)(c),c;K$36,c,c;D	c,c;A(Z)(c),c;s	56(F),(R,P);A(Z)(d),Z;r	P,c;AA	a4;K	c<<4,R,d;s(d),(d,q);C	Ty12(SB),H;r	H,d;n	a3
C	F,m+0(FP)
C(q),d;C	O,H;C	I,L;C	G,I;C	J,G;C	Z,J;M(d)
C	m+0(FP),O
A	40(O),Z;Y	Z,a2;C	g,F
A F,r0+24(FP)
W(U)
a1:D	I,H;A	g,(Z)(H);C	F,O;C$56,F;a2:A	80(O),H;K$32,H,H;A	H,80(O)
A F,r0+24(FP)
W(U)
a3:C	d,F;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn24307(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),Z;A	96(F),d;V	d,Z,d;S$65536,d;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),d;V$32,Z,Z;A	Z,80(F);K$4,H,Z;D	Z,Z;A(d)(Z),Z;Y	Z,a1;D	H,c;D	Z,R;A(d)(R),R;K$32,R,R;D	R,R;A(d)(R),R;s	56(F),(P,T);A(d)(c),d;r	T,R;AA	a4;K	R<<4,P,c;s(c),(c,q);C	Ty15(SB),H;r	H,c;n	a3
C	F,m+0(FP)
C(q),c;C	Z,H;C	g,L;C	I,O;C	G,I;C	J,G;C	d,J;M(c)
C	m+0(FP),Z
A	40(Z),d;Y	d,a2;C	g,F
A F,r0+24(FP)
W(U)
a1:D	I,H;A	g,(d)(H);C	F,Z;C$55,F;a2:A	80(Z),H;K$32,H,H;A	H,80(Z)
A F,r0+24(FP)
W(U)
a3:C	c,F;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn24320(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a1;S$1,J;AS	a0;C	32(F),G;K	J<<2,H,H;K$192,H,H;D	H,H;A(G)(H),H;N	H,a3;C	g,F;X	a2;a0:C	g,F;X	a2;a1:C	g,F;a2:
A F,r0+16(FP)
W(U)
a3:D	H,J;A(G)(J),J;K$4,J,J;D	J,J;A(G)(J),J;C$10,I;v	I,J,I;S$2,I;AG	EQ,I;w	a5;AK$0,J,a4;K$4,H,H;D	H,H;A(G)(H),H;N	H,a3;C	I,F;X	a2;a4:C	I,F;X	a2;a5:C	I,F;X	a2

TEXT ·Fn24322(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),O;V$16,O,Z;C	32(F),d;A	Z,80(F);N	H,a0;C$48,H;X	a1;a0:V$4,O,Z;D	Z,Z;A	g,(d)(Z);D	H,c;A(d)(c),c;K$52,c,c;D	c,c;A(d)(c),d;s	56(F),(c,R);r	R,d;AA	a4;K	d<<4,c,d;s(d),(d,q);C	Ty12(SB),c;r	c,d;n	a3
C	F,m+0(FP)
A	G,l2+16(FP)
A	O,44a;C	Z,48a;C(q),Z;V$4,O,O;C$8,G;C	I,L;C	O,I;M(Z)
C	m+0(FP),O
A	40(O),Z;N	Z,a2;C	32(O),H;C	48a,J;A(H)(J),J
A	l2+16(FP),G
D	G,G;S$0,J;AG	NE,J;l	J,(H)(G);C	F,H;C	O,F;A	44a,O;a1:A	O,80(F);C	H,F
A F,r0+24(FP)
W(U)
a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	d,F;C	c,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AE$0

TEXT ·Fn24334(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),O;A	96(F),Z;V	Z,O,Z;C	32(F),d;S$65536,Z;AJ	a0;M Hp12(SB);X	a6;a0:V$16,O,Z;A	Z,80(F);Y	H,a2;D	H,Z;A(d)(Z),Z;K$52,Z,Z;D	Z,Z;A(d)(Z),Z;s	56(F),(d,c);r	c,Z;AA	a5;K	Z<<4,d,Z;s(Z),(Z,q);C	Ty12(SB),d;r	d,Z;n	a4
C	F,m+0(FP)
A	O,52a;C(q),Z;V$4,O,L;C$3,G;C	g,I;M(Z)
C	m+0(FP),O
A	40(O),Z;N	Z,a1;C	32(O),H;A	52a,J;V$4,J,G;D	G,G;A(H)(G),H;S$0,F;C$-1,G;u	NE,G,H,H;X	a3;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	O,J;C	F,O;C$-1,H;a3:A	J,80(O);C	H,F
A F,r0+16(FP)
W(U)
a4:C	Z,F;C	d,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn2434(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,64a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$56,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,60a;C	32(J),G;D	F,I;C	g,(G)(I);A	g,(G)(I);K$8,F,H;A	H,56a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,J;K$32,J,G;D	G,G;A	g,(H)(G);C	64a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$40,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:K$28,J,J;D	J,J;C$27976228,G;A	G,(H)(J);A	56a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn24341(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
l(F),AD;S$1,J;AS	a3;C	32(F),Z;Y	H,a0;K$16,H,d;D	d,d;A(Z)(d),d;Y	d,a0;K	J<<2,d,d;K$208,d,d;D	d,d;A(Z)(d),d;N	d,a1;a0:D	O,H;A	g,(Z)(H);C$2,F;X	a4;a1:s	56(F),(Z,c);r	c,d;AA	a6;K	d<<4,Z,Z;s(Z),(Z,q);C	Ty15(SB),d;r	d,Z;n	a5
C	F,m+0(FP)
C(q),Z;M(Z)
C	m+0(FP),Z
A	40(Z),Z;Y	Z,a2;C	g,F
A F,r0+32(FP)
W(U)
a2:
A F,r0+32(FP)
W(U)
a3:C$43,F;a4:
A F,r0+32(FP)
W(U)
a5:C	Z,F;C	d,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);AE$0

TEXT ·Fn24401(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a2;C	32(F),F;Y	J,a1;S$1,J;w	a0;S$2,J;n	a2;K$192,H,J;D	J,J;A(F)(J),J;N	J,a4;C	g,J;X	a3;a0:K$440,H,H;D	H,H;A(F)(H),J;AH$4,J,J;A	J,(F)(H)
W(U)
a1:K$440,H,H;D	H,H;A(F)(H),J;v$-5,J,J;A	J,(F)(H)
W(U)
a2:
W(U)
a3:N	J,a2;K$440,H,H;D	H,H;A(F)(H),J;AH$4,J,J;A	J,(F)(H);X	a2;a4:D	J,G;A(F)(G),G;K$4,G,G;D	G,G;A(F)(G),G;Aa$7,G;n	a5;K$4,J,J;D	J,J;A(F)(J),J;N	J,a4;a5:v$4,G,G;AI$2,G,$30,J;X	a3

TEXT ·Fn24453(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a9;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$8,H,G;D	G,G;A(I)(G),G;D	G,G;A(I)(G),G;N	G,a1;C$1,G;X	a2;a1:K$8,G,L;D	L,L;A(I)(L),L;K$12,G,G;D	G,G;A(I)(G),G;S	L,G;AG	LS,G;a2:N	G,a3;C$1,H;X	a5;a3:K$4,H,G;D	G,G;A(I)(G),H;N	H,a4;C	g,H;X	a5;a4:D	H,G;A(I)(G),G;K$28,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a8;K	G<<4,I,G;s(G),(G,q);C	Ty0(SB),I;r	I,G;n	a7
C	F,m+0(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a6;C	F,H;C	G,F;a5:A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
W(U)
a6:C	g,F
A F,r0+16(FP)
W(U)
a7:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);a9:AE$0;X	a9

TEXT ·Fn24469(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),Z;A	80(F),d;V$16,d,c;A	c,80(F);K$8,O,O;D	O,O;A(Z)(O),O;K$148,O,c;D	c,c;A(Z)(c),Z;S	Z,G;w	a0;C$-902,H;X	a1;a0:
C	F,m+0(FP)
A	d,68a;K$80,O,H;V$4,d,O;C	I,J;C	L,G;C	O,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn24281(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a2;S$0,F;C$-902,H;u	NE,H,g,H;S$81,F;u	NE,H,g,H;C	L,F;A	68a,d;a1:A	d,80(F);C	H,F
A F,r0+32(FP)
W(U)
a2:C	g,F
A F,r0+32(FP)
W(U)

TEXT ·Fn24590(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),Z;A	80(F),d;A	d,96a;V$16,d,c;A	c,80(F);V$5,d,c;D	c,c;l	g,(Z)(c);V$5,d,I;A	I,100a;V$4,d,O;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn24591(SB);A 40a,F
C	m+0(FP),Z
A	40(Z),d;N	d,a0
A	l3+20(FP),H
Y	H,a2;N	F,a2;C	Z,F
A	l0+8(FP),H
C$129,J;A	100a,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn25019(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;Y	O,a1;a0:C	g,F
A F,r0+24(FP)
W(U)
a1:C	L,Z;a2:A	96a,H;A	H,80(Z)
A F,r0+24(FP)
W(U)

TEXT ·Fn24597(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),G;K$56,H,I;D	I,I;C	·_consts+944(SB),L;A(G)(L),L;s	56(F),(O,Z);A(G)(I),G;r	Z,L;AA	a9;K	L<<4,O,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a8
C	F,m+0(FP)
A	H,l0+8(FP)
C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),G
A	l0+8(FP),I
K$60,I,L;D	L,L;C	·_consts+944(SB),O;A(G)(O),O;s	56(F),(Z,d);A(G)(L),H;r	d,O;AA	a7;K	O<<4,Z,G;s(G),(G,q);C	Ty2(SB),L;r	L,G;n	a6;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),G
A	l0+8(FP),I
K$64,I,L;D	L,L;C	·_consts+944(SB),O;A(G)(O),O;s	56(F),(Z,d);A(G)(L),H;r	d,O;AA	a5;K	O<<4,Z,G;s(G),(G,q);C	Ty2(SB),L;r	L,G;n	a4;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn24504(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),J
K$28,J,H;C F,8a;A H,16a;M ·gcasmFwdFn24504(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),G;C	·_consts+944(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a3;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),H;r	H,G;n	a2;C(q),J
A	l0+8(FP),H
M(J)
C	m+0(FP),J
A	40(J),J;Y	J,a1;a0:
W(U)
a1:
W(U)
a2:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:C	G,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	G,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a9:M	Tbnd(SB);AE$0

TEXT ·Fn24646(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;K$116,H,I;D	I,I;A(G)(I),L;Y	L,a0
A	H,l0+8(FP)
C	I,48a;C	g,J;C	g,L;X	a5;a0:K$112,H,I;D	I,I;C	·_consts+944(SB),L;A(G)(L),L;s	56(F),(O,Z);A(G)(I),H;r	Z,L;AA	a3;K	L<<4,O,G;s(G),(G,q);C	Ty2(SB),L;r	L,G;n	a2;C	I,48a;C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),F;C	48a,H;C	g,(F)(H)
W(U)
a1:
W(U)
a2:C	G,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:A	44a,O;K$4,O,J
A	l0+8(FP),H
C	I,L;C	48a,I;a5:K$112,H,O;D	O,O;A(G)(O),O;K	O,J,O;D	O,O;C	·_consts+944(SB),Z;A(G)(Z),Z;s	56(F),(d,c);A(G)(O),G;r	c,Z;AA	a7;K	Z<<4,d,O;s(O),(O,q);C	Ty2(SB),Z;r	Z,O;n	a6;A	J,44a;A	L,40a;C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),G;A	40a,I;K$1,I,I;C	48a,L;A(G)(L),O;S	I,O;AS	a4
A	l0+8(FP),H
X	a0;a6:C	O,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);AE$0

TEXT ·Fn24664(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;D	H,I;A(G)(I),H;Y	H,a2;A	g,(G)(I);K$20,H,I;D	I,I;A(G)(I),L;Y	L,a0;V$1,L,O;A	O,(G)(I);S$1,L;n	a2;a0:
C	F,m+0(FP)
A	H,52a;K$28,H,I;D	I,I;A(G)(I),G;K$36,G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn25406(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),G;C	·_consts+944(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a4;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),H;r	H,G;n	a3;C(q),J;A	52a,H;M(J)
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:
W(U)
a2:
W(U)
a3:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);AE$0

TEXT ·Fn24688(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
C	32(F),I;S$1,G;n	a0;C$80,F;X	a1;a0:S$2,G;n	a2;C$64,F;a1:K	F,H,G;D	G,G;C(I)(G),G;K	J,G,J;a2:AC$63,J,a3;C$1,F;X	a5;a3:K$64,H,G;D	G,G;C(I)(G),G;r	G,J;Ac	a4;C$1,F;X	a5;a4:K$80,H,H;D	H,H;C	J,(I)(H);C	g,F;a5:
A F,r0+32(FP)
W(U)

TEXT ·Fn24689(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;K$64,I,O;D	O,O;C(L)(O),O;K$80,I,Z;D	Z,Z;C(L)(Z),Z;V	Z,O,O;Y	G,a1;N	O,a0;C	g,F
A F,r0+24(FP)
W(U)
a0:K$16,I,I;D	I,I;A(L)(I),I;K	Z,I,J;S	O,G;u	HI,O,G,G;A	G,68a;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	68a,F
A F,r0+24(FP)
W(U)
a1:C$-2,F
A F,r0+24(FP)
W(U)

TEXT ·Fn24690(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
C	32(F),I;K$36,H,L;D	L,L;A(I)(L),O;Az	J,a0;Y	G,a2;a0:N	O,a3
C	J,l1+16(FP)
A	G,l2+24(FP)
C	L,96a;K$16,H,G;D	G,G;A(I)(G),H;C$9137603,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn37934(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;C	32(G),I;C	96a,L;A	F,(I)(L);Y	F,a1
C	l1+16(FP),J
A	l2+24(FP),G
C	F,O
C	m+0(FP),F
X	a3;a1:C$1,F
A F,r0+32(FP)
W(U)
a2:Y	O,a6;a3:C	O,H;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn37947(SB);A 40a,F
C	m+0(FP),I
A	40(I),I;Y	I,a5;a4:C	g,F
A F,r0+32(FP)
W(U)
a5:S$0,F;C$2,H;u	NE,H,g,F
A F,r0+32(FP)
W(U)
a6:C	g,F
A F,r0+32(FP)
W(U)

TEXT ·Fn24691(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);K$36,H,G;D	G,G;A(I)(G),L;Y	L,a1
A	H,l0+8(FP)
C	G,64a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn37923(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),I;C	64a,G;A	g,(I)(G)
A	l0+8(FP),H
a1:K$16,H,G;D	G,G;C	·_consts+944(SB),L;A(I)(L),L;s	56(F),(O,Z);A(I)(G),H;r	Z,L;AA	a4;K	L<<4,O,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a3;C	G,64a;C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),F;C	64a,H;A	g,(F)(H);A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a2:
W(U)
a3:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:X	a5

TEXT ·Fn24697(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a3;C	32(F),G;K$12,H,I;D	I,I;A(G)(I),L;AC$0,L,a2;K$44,H,O;D	O,O;A(G)(O),O;S	O,J;w	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	I,48a;C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn25070(SB)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),G;C	48a,H;A(G)(H),L
A	l1+12(FP),J
C	H,I
A	l0+8(FP),H
a0:v$-2,L,L;A	L,(G)(I);X	a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:K$44,H,H;D	H,H;A	J,(G)(H);C	g,F
A F,r0+16(FP)
W(U)
a3:C$43,F
A F,r0+16(FP)
W(U)

TEXT ·Fn24726(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),L;A	80(F),O;A	O,68a;V$16,O,Z;A	Z,80(F);V$4,O,Z;D	Z,Z;C	Z,80a;l	g,(L)(Z);V$8,O,Z;D	Z,Z;C	Z,72a;A	H,(L)(Z);V$8,O,H;C	G,I;C	J,G;C$16282,J;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn24723(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),J;C	80a,G;f(J)(G),I;N	I,a0;C	g,H;X	a3;a0:C	72a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn25153(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:C	32(J),H;C	80a,G;l(H)(G),H;C	J,F;a3:A	68a,J;A	J,80(F);C	H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn24727(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,O;A	O,80(F);V$1,L,O;D	O,O;l	H,(I)(O);D	J,O;A(I)(O),H;V$1,L,J;C$1,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn25394(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;N	F,a0;C	g,F;X	a1;a0:C	32(I),H
A	l1+12(FP),J
K$4,J,J;D	J,J;S$100,F;C$2,G;C$1,L;u	EQ,G,L,G;l	G,(H)(J);C$1,F;a1:A	68a,H;A	H,80(I)
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn24806(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;K$1128,H,J;D	J,J;C	g,(F)(J);K$1240,H,J;D	J,J;C	g,(F)(J);K$1136,H,J;D	J,J;C	g,(F)(J);K$1232,H,J;D	J,J;C	g,(F)(J);K$1560,H,J;D	J,J;A	g,(F)(J);K$1584,H,J;D	J,J;C	g,(F)(J);K$1336,H,J;D	J,J;C	g,(F)(J);K$1592,H,J;D	J,J;C	g,(F)(J);K$1564,H,H;D	H,H;f(F)(H),J;C$249,G;v	G,J,J;l	J,(F)(H)
W(U)

TEXT ·Fn24820(SB),$96-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	J,a0;C	32(F),I;X	a3;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,l2+16(FP)
A	80(F),G;A	G,64a;V$32,G,I;A	I,68a;A	I,80(F);V$16,G,J;C$26781864,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn37733(SB);A 24a,F;N	F,a1
C	m+0(FP),J
C	32(J),J;C	J,80a;A	64a,G;V$16,G,I;D	I,I;V$8,G,G;D	G,G;A(J)(G),F;C(J)(I),J;C	J,72a;C$1000,H;Y H,gcasmdivs140;AM$1,H;w gcasmdivs140;At H,F,F;B gcasmdivd140;gcasmdivs140:Q(F,H),8a;M Hp283(SB);A 16a,F;gcasmdivd140:
C	m+0(FP),J
A	64a,L;C	80a,G;C	72a,I;X	a2;a1:
C	m+0(FP),F
A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn37732(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	68a,I;D	I,I;A	64a,L;V$24,L,O;D	O,O;C(G)(I),I;A(G)(O),F;a2:
A	l0+8(FP),O
K$1096,O,Z;K$1104,O,d;D	d,d;A	F,(G)(d);D	Z,d;C	I,(G)(d);A	L,80(J);C	O,H;C	G,I;C	Z,J
A	l2+16(FP),G
a3:S$1,G;n	a4;C$1360,F;X	a5;a4:S$2,G;n	a9;C$1368,F;a5:K$1112,H,G;D	J,L;C(I)(L),L;D	G,G;C(I)(G),G;V	G,L,G;C$9223372036853,L;r	L,G;Ac	a6;C$9223372036854775807,J;X	a8;a6:CMN	L,G;AJ	a7;C$-9223372036854775808,J;X	a8;a7:K$8,J,J;D	J,J;A(I)(J),J;K$1120,H,L;D	L,L;A(I)(L),L;C$1000000,O;MADD	G,J,O,J;V	L,J,J;a8:K	H,F,G;D	G,G;C(I)(G),G;V	G,J,F;C$1000,H;CBZ H,gcasmdivs416;CMN$1,H;w gcasmdivs416;SDIV H,F,F;B gcasmdivd416;gcasmdivs416:STP(F,H),8a;M ·gcasmH285(SB);C 24a,F;gcasmdivd416:X	aa;a9:C	g,F;aa:
C F,r0+24(FP)
W(U)

TEXT ·Fn24831(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;D	H,G;A	g,(F)(G);D	J,G;C(F)(G),G;K$16,H,I;D	I,I;C	G,(F)(I);K$8,J,J;D	J,J;C(F)(J),J;K$24,H,G;D	G,G;C	J,(F)(G);K$80,H,J;D	J,J;f(F)(J),G;AH$2,G,G;l	G,(F)(J);K$32,H,G;K$44,H,I;D	I,I;C$65536,L;A	L,(F)(I);K$40,H,I;D	I,I;A	g,(F)(I);D	G,G;C	g,(F)(G);K$48,H,G;K$60,H,I;D	I,I;A	L,(F)(I);K$56,H,H;D	H,H;A	g,(F)(H);D	G,H;C	g,(F)(H);f(F)(J),H;AH$1,H,H;l	H,(F)(J)
W(U)

TEXT ·Fn24893(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),J;A	96(F),I;V	I,J,I;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:
C	F,m+0(FP)
A	G,l2+16(FP)
V$32,J,J;A	J,80(F);C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn24838(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1
A	l2+16(FP),J
K$108,J,H;C F,8a;A H,16a;M ·gcasmFwdFn25153(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),G
A	l2+16(FP),I
K$124,I,L;D	L,L;C	·_consts+944(SB),O;A(G)(O),O;s	56(F),(Z,d);A(G)(L),H;r	d,O;AA	a6;K	O<<4,Z,G;s(G),(G,q);C	Ty2(SB),O;r	O,G;n	a5;C	L,48a;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),G;C	48a,I;A	g,(G)(I);C	·_consts+944(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a4;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),H;r	H,G;n	a3;C(q),J
A	l2+16(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:
W(U)
a2:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a3:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	G,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:X	a7

TEXT ·Fn24929(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a9;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$4,H,G;D	G,G;D	H,L;A(I)(L),L;K$8,L,L;D	L,L;A(I)(L),L;s	56(F),(O,Z);A(I)(G),I;r	Z,L;AA	a8;K	L<<4,O,L;s(L),(L,q);C	Ty6(SB),O;r	O,L;n	a7
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(q),G;C	J,H;C	I,J;M(G)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),G;C	·_consts+944(SB),I;A(G)(I),I;s	56(F),(L,O);C	32a,Z;A(G)(Z),H;r	O,I;AA	a6;K	I<<4,L,G;s(G),(G,q);C	Ty2(SB),I;r	I,G;n	a5;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),G;C	·_consts+944(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a4;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),H;r	H,G;n	a3;C(q),J
A	l0+8(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:
W(U)
a2:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a3:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);a9:AE$0;X	a9

TEXT ·Fn24964(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$72,H,I;D	I,I;f(G)(I),I;AC$0,I,a0;C	g,H;X	a6;a0:K$16,H,I;D	I,I;C(G)(I),I;Az	I,a1;C	g,H;X	a6;a1:K$56,H,I;D	J,L;C(G)(L),L;D	I,I;C(G)(I),I;V	I,L,I;C$9223372036853,L;r	L,I;Ac	a2;C$9223372036854775807,J;X	a4;a2:CMN	L,I;AJ	a3;C$-9223372036854775808,J;X	a4;a3:K$8,J,J;D	J,J;A(G)(J),J;K$64,H,L;D	L,L;A(G)(L),L;C$1000000,O;MADD	I,J,O,J;V	L,J,J;a4:K$32,H,I;D	I,I;C(G)(I),I;K$48,H,H;D	H,H;C(G)(H),H;K	H,J,H;r	H,I;AW	a5;C	g,H;X	a6;a5:V	H,I,H;K$999,H,H;AB$1,H,H;C$-9002011107970261188,J;UMULH	J,H,H;AB$8,H,H;a6:C	H,F
C F,r0+16(FP)
W(U)

TEXT ·Fn24974(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$277,H,G;D	G,G;f(J)(G),G;AC$1,G,a0;C	g,F;X	a6;a0:K$1224,H,G;D	G,G;f(J)(G),G;AC$0,G,a1;C	g,F;X	a6;a1:K$199,H,G;D	G,G;f(J)(G),G;AC$1,G,a2;C$1,F;X	a6;a2:K$279,H,G;D	G,G;f(J)(G),G;AC$2,G,a5;K$212,H,G;D	G,G;A(J)(G),G;N	G,a3;C$1,J;X	a4;a3:K$8,G,I;D	I,I;A(J)(I),I;K$12,G,G;D	G,G;A(J)(G),J;S	I,J;AG	LS,J;a4:N	J,a5;C$1,F;X	a6;a5:
C	F,m+0(FP)
C F,8a;A H,16a;M ·gcasmFwdFn25144(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;N	J,a7;a6:
A F,r0+16(FP)
W(U)
a7:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn24981(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$16,H,I;D	I,I;A(G)(I),H;C$8746218,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a4;Y	F,a3;C	32(G),H
A	l0+8(FP),J
K$2144,J,G;D	G,G;A(H)(G),I;N	I,a0;C$1,I;A	I,(H)(G);X	a1;a0:C$1,I;a1:K$2148,J,J;D	J,J;A(H)(J),G;N	G,a2;A	I,(H)(J);a2:
A	l1+12(FP),J
D	J,J;C$1,G;l	G,(H)(J);K$16,F,J;D	J,J;C$-1,G;A	G,(H)(J);C	g,F
A F,r0+16(FP)
W(U)
a3:C$2,F
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn24992(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;K$8,H,L;D	L,L;A	g,(I)(L);K$12,H,L;D	L,L;A(I)(L),O;Y	O,a0;D	H,O;A(I)(O),O;C	g,J;X	a4;a0:C	g,J;a1:Y	J,a2;K$4,H,L;D	L,L;A(I)(L),H;C	J,G;C	g,J;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);a2:
W(U)
a3:K$4,O,O;C	Z,J;a4:D	O,Z;C$-1,d;A	d,(I)(Z);K$1,J,Z;A(I)(L),c;S	Z,c;AS	a3;C	c,J;X	a1

TEXT ·Fn24999(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$8,H,I;D	I,I;A(G)(I),I;Y	I,a0;D	H,L;A(G)(L),L;C	g,F;X	a3;a0:C	g,F;a1:
A F,r0+16(FP)
W(U)
a2:K$4,L,L;C	O,F;a3:D	L,O;A(G)(O),O;S	O,J;n	a4;K$4,H,O;D	O,O;A(G)(O),O;K	O,F,O;D	O,O;f(G)(O),O;AK$0,O,a5;a4:K$1,F,O;S	O,I;n	a2;X	a0;a5:C$1,F;X	a1

TEXT ·Fn25000(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$8,H,I;D	I,I;A(G)(I),I;Y	I,a0;D	H,L;A(G)(L),L;C	g,F;X	a2;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:K$4,L,L;C	O,F;a2:D	L,O;A(G)(O),O;S	O,J;n	a3;K$4,H,O;D	O,O;A(G)(O),O;K	O,F,O;D	O,O;f(G)(O),O;AK$1,O,a4;a3:K$1,F,O;S	O,I;n	a1;X	a0;a4:C$1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn25027(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A	80(F),Z;A	96(F),d;V	d,Z,d;S$65536,d;AJ	a0;M Hp12(SB);X	a6;a0:C	32(F),d;V$32,Z,Z;A	Z,80(F);D	O,Z;l	g,(d)(Z);D	L,Z;A	g,(d)(Z);N	J,a1;C$26,H;X	a2;a1:D	J,Z;A(d)(Z),Z;K$8,Z,Z;D	Z,Z;A(d)(Z),Z;s	56(F),(d,c);r	c,Z;AA	a5;K	Z<<4,d,Z;s(Z),(Z,q);C	Ty15(SB),d;r	d,Z;n	a4
C	F,m+0(FP)
C(q),Z;M(Z)
C	m+0(FP),Z
A	40(Z),d;N	d,a3;C	F,H;C	Z,F;a2:A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+32(FP)
W(U)
a3:C	g,F
A F,r0+32(FP)
W(U)
a4:C	Z,F;C	d,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn25056(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),G
C	32(F),H;K$8,J,J;D	J,J;A(H)(J),J;K$24,J,I;D	I,I;A(H)(I),I;Y	I,a0;C$26,F;X	a6;a0:AK$63,G,a2;C$4294967295,I;r	I,G;Ak	a1;C$-1,G;X	a3;a1:AM$1,G;C$-1,I;u	LO,G,I,G;X	a3;a2:C	g,G;a3:Y	G,a5;K$20,J,I;D	I,I;A(H)(I),L;S	L,G;Ak	a4;C$26,F;X	a6;a4:V	G,L,L;A	L,(H)(I);K$16,J,J;D	J,J;A(H)(J),I;K	G,I,G;A	G,(H)(J);a5:C	g,F;a6:
A F,r0+24(FP)
W(U)

TEXT ·Fn25067(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+952(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a7;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a6
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),J;C$8,H;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a2;Y	F,a1;C	32(J),H;D	F,J
A	l1+12(FP),G
A	G,(H)(J);K$4,F,J;D	J,J;A	g,(H)(J)
A	l0+8(FP),J
Y	J,a0;C	J,G;X	a5;a0:
A F,r0+16(FP)
W(U)
a1:C	g,F;X	a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:
A F,r0+16(FP)
W(U)
a4:C	I,J;a5:K$4,J,J;D	J,J;A(H)(J),I;N	I,a4;A	F,(H)(J);C	G,F;X	a3;a6:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);AE$0

TEXT ·Fn25145(SB),$96-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),Z;K$16,H,d;D	d,d;A(Z)(d),d;K$457,d,d;D	d,d;l(Z)(d),Z;C	L,O;C	I,L;C	G,I;C	J,G;C	Z,J;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·Fn24341(SB);A 40a,F
C	m+0(FP),Z
A	40(Z),d;N	d,a3;C	32(Z),H;Y	F,a0;S$81,F;n	a2
A	l4+24(FP),J
D	J,J;A	g,(H)(J);C	g,F
A F,r0+32(FP)
W(U)
a0:
A	l4+24(FP),J
D	J,J;A(H)(J),J;N	J,a1;C	g,F;X	a2;a1:
A	l0+8(FP),G
K$2296,G,G;D	G,G;C(H)(G),I;D	J,J;K	J,I,J;C	J,(H)(G);C	g,F;a2:
A F,r0+32(FP)
W(U)
a3:C	g,F
A F,r0+32(FP)
W(U)

TEXT ·Fn25172(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a0;C	32(F),G;v$-256,J,I;X	a2;a0:C	g,F;a1:
A F,r0+16(FP)
W(U)
a2:K$40,H,L;D	L,L;A(G)(L),L;S	I,L;w	a4;AS	a3;D	H,H;A(G)(H),H;N	H,a2;C	g,F;X	a1;a3:C	g,F;X	a1;a4:AI$3,J,$29,I;v$24,I,I;K	I,H,H;K$8,H,H;D	H,H;C(G)(H),H;D	J,J;AB	J,H,H;v$1,H,F;X	a1

TEXT ·Fn25223(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;Y	F,a3;A	F,84a;C$24236668,J;C	F,G;C	H,F;C	G,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17991(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;N	F,a0;C	G,F;A	84a,H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),J
A	40(J),J;N	J,a1;C$2,F
A F,r0+24(FP)
W(U)
a0:C	G,F;A	84a,H
A	l1+12(FP),J
A	l2+16(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17992(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,80a;C	I,F;A	84a,H
A	l0+8(FP),J
C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17994(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,76a;C	I,F;A	84a,H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:A	76a,H;S$0,H;C$43,H;u	EQ,H,g,J;A	80a,G;S$0,G;u	NE,J,H,F
A F,r0+24(FP)
W(U)
a3:C$27,F
A F,r0+24(FP)
W(U)

TEXT ·Fn25243(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$8,J,I;D	I,I;C(G)(I),I;Az	I,a0;K$16,J,I;D	I,I;A(G)(I),I;Y	I,a6;a0:K$8,J,I;D	H,L;C(G)(L),L;D	I,I;C(G)(I),I;V	I,L,I;C$9223372036854774,L;r	L,I;Ac	a1;C$9223372036854775807,F;X	a3;a1:CMN	L,I;AJ	a2;C$-9223372036854775808,F;X	a3;a2:
A	H,l0+8(FP)
A	J,l1+12(FP)
C	G,48a;C	I,40a;K$8,H,I;D	I,I;A(G)(I),I;K$16,J,J;D	J,J;A(G)(J),J;V	J,I,F;C$1000,H;Y H,gcasmdivs180;AM$1,H;w gcasmdivs180;At H,F,F;B gcasmdivd180;gcasmdivs180:Q(F,H),8a;M Hp283(SB);A 16a,F;gcasmdivd180:A	F,J;C	40a,G;C$1000,I;MADD	G,J,I,J
A	l0+8(FP),H
C	48a,G;C	J,F
A	l1+12(FP),J
a3:D	J,J;A(G)(J),J;K$24,H,I;D	I,I;C(G)(I),I;S$0,J;AG	EQ,J;D	J,J;AY	J,F,J;r	J,I;Ac	a5;K$16,H,H;D	H,H;C(G)(H),I;r	J,I;AJ	a4;C	J,(G)(H);a4:C	g,F
A F,r0+16(FP)
W(U)
a5:C$1,F
A F,r0+16(FP)
W(U)
a6:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn25251(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;V	G,J,G;S$65536,G;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),G;V$32,J,J;A	J,80(F);K$28,H,J;D	J,J;A(G)(J),I;V$1,I,L;A	L,(G)(J);S$1,I;n	a1
C	F,m+0(FP)
A	H,l0+8(FP)
D	H,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn24373(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),G;C	·_consts+944(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a4;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),H;r	H,G;n	a3;C(q),J
A	l0+8(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	J,F;a1:A	80(F),H;K$32,H,H;A	H,80(F)
W(U)
a2:
W(U)
a3:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:X	a5

TEXT ·Fn25274(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a7;a0:
C	F,m+0(FP)
A	G,l2+16(FP)
C	32(F),L;V$32,I,I;A	I,80(F);K$4,G,I;D	I,I;A(L)(I),H;Y	H,a1;C F,8a;A H,16a;M ·gcasmFwdFn19852(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),L
A	l2+16(FP),G
a1:D	G,I;C	·_consts+944(SB),O;A(L)(O),O;s	56(F),(Z,d);A(L)(I),H;r	d,O;AA	a6;K	O<<4,Z,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a5;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),G;C	·_consts+944(SB),I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a4;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),H;r	H,G;n	a3;C(q),J
A	l2+16(FP),H
M(J)
C	m+0(FP),J
A	40(J),G;N	G,a2;A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a2:
W(U)
a3:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:X	a7

TEXT ·Fn25294(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),I;K$40,H,L;D	L,L;V$2,J,O;A(I)(L),L;S$6,O;AW	a1;S$2,J;w	a0;S$8,J;n	a2;K$24,H,H;D	H,H;A(I)(H),F
A F,r0+24(FP)
W(U)
a0:K$8,L,H;D	H,H;A(I)(H),H;K$124,H,H;D	H,H;f(I)(H),H;v$1,H,F
A F,r0+24(FP)
W(U)
a1:S$9,J;w	a4;V$11,J,H;S$1,H;AS	a2;C$1,F;X	a3;a2:C	g,F;a3:
A F,r0+24(FP)
W(U)
a4:K$24,H,H;D	H,H;A	G,(I)(H);C$1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn25300(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C F,8a;M ·gcasmFwdFn17984(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;Y	F,a5;A	F,68a;C$24236444,J;C	F,G;C	H,F;C	G,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17991(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;N	F,a0;C	G,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3;C$2,F
A F,r0+24(FP)
W(U)
a0:C	G,F;A	68a,H
A	l0+8(FP),J
A	l1+12(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17992(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;Y	F,a1;C	I,F;A	68a,H
A	l2+16(FP),J
C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17994(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;Y	F,a1;C	g,F;X	a2;a1:C$43,F;a2:A	F,64a;C	I,F;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn17985(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:A	64a,F
A F,r0+24(FP)
W(U)
a5:C$27,F
A F,r0+24(FP)
W(U)

TEXT ·Fn25377(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;C	J,H;C$8746260,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn25192(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;A	F,68a;C	G,F
A	l0+8(FP),H
C$8398643,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn24524(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;A	68a,H;Y	H,a3;C	32(G),I;K$52,H,L;D	L,L;A(I)(L),I;Y	I,a0;A	F,64a;C	G,F;C	H,J;C$57,G
A	l0+8(FP),H
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn25384(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1
A	l0+8(FP),H
A	68a,J;A	64a,G;C$1,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn25366(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a1;A	68a,H;C	F,G;a0:C	G,F
A	l0+8(FP),J
C$1,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn25378(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:
A F,r0+24(FP)
W(U)
a3:C	g,F
A F,r0+24(FP)
W(U)

TEXT ·Fn25532(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	J,I;C$3,L;X	a1;a0:V$1,L,L;K$8,J,J;a1:D	J,O;A(G)(O),O;V$2,O,Z;S$2,Z;AW	a3;S$2,O;n	a2;K$4,J,O;D	O,O;A(G)(O),O;S$2,O;Ag	a6;X	a7;a2:S$4,O;n	a6;K$4,J,O;D	O,O;A(G)(O),O;AC$31,O,a6;X	a8;a3:S$5,O;n	a4;K$4,J,O;D	O,O;A(G)(O),O;C$16777216,Z;V	Z,O,O;AM$16760832,O;AA	a6;X	a9;a4:S$8,O;n	a5;K$4,J,O;D	O,O;A(G)(O),O;S$2,O;Ag	a6;X	aa;a5:S$9,O;n	a6;K$4,J,O;D	O,O;A(G)(O),O;S$1,O;AS	ab;a6:S$1,L;n	a0;X	ac;a7:C	g,J;X	ad;a8:C	g,J;X	ad;a9:C	g,J;X	ad;aa:C	g,J;X	ad;ab:C	g,J;X	ad;ac:C$1,J;ad:Y	J,ae
C	F,m+0(FP)
C$3,J;X	ag;ae:C$-501,F
A F,r0+16(FP)
W(U)
af:V$1,L,L;K$6,I,H;A	64a,O;K$8,O,I;C	J,F;C	L,J;ag:A	I,64a;A	H,68a;A	J,60a;D	I,J;AQ(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn2321(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	68a,I;D	I,I;AP	F,(G)(I);A	64a,I;K$4,I,I;D	I,I;A(G)(I),H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn2322(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	68a,I;K$2,I,L;D	L,L;A	F,(G)(L);A	60a,L;S$1,L;n	af;C$18,F
A F,r0+16(FP)
W(U)

TEXT ·Fn25574(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;K$24,J,J;C	G,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn25565(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;N	F,a0;C$-901,F
A F,r0+24(FP)
W(U)
a0:C	32(G),H
A	l0+8(FP),J
D	J,J;A	F,(H)(J);K$16,F,J;D	J,J;C$1,G;C	G,(H)(J);K$12,F,J;D	J,J
A	l1+12(FP),G
A	G,(H)(J);K$8,F,J;D	J,J;K$24,F,G;A	G,(H)(J)
A	l2+16(FP),J
D	J,G;A(H)(G),G;K$8,J,J;D	J,J;A(H)(J),J;K$4,F,I;D	I,I;A	J,(H)(I);D	F,J;A	G,(H)(J);C	g,F
A F,r0+24(FP)
W(U)
a1:C	g,F
A F,r0+24(FP)
W(U)

TEXT ·Fn25635(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;S$1,J;w	a3;S$2,J;w	a2;S$3,J;n	a0;K$196,H,J;D	J,J;A(G)(J),J;K$164,H,H;S$0,J;u	NE,H,g,H;X	a1;a0:C	g,H;a1:C	H,F
A F,r0+16(FP)
W(U)
a2:K$160,H,J;D	J,J;A(G)(J),J;K$140,H,H;S$0,J;u	NE,H,g,F
A F,r0+16(FP)
W(U)
a3:K$136,H,J;D	J,J;A(G)(J),J;K$120,H,H;S$0,J;u	NE,H,g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn25715(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
l(F),AD;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn14031(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a4;AC$31,F,a3;C	32(L),H;C	·_consts+800(SB),J;A(H)(J),H;S$27,H;w	a0;V$28,H,J;S$15,J;Ak	a2;S$44,H;n	a1;a0:C$-6,F;X	a3;a1:S$6,H;n	a2;C$-6,F;X	a3;a2:C	g,J;V	H,J,F;a3:
A F,r0+32(FP)
W(U)
a4:C	g,F
A F,r0+32(FP)
W(U)

TEXT ·Fn25720(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	H,L;A(I)(L),O;D	O,O;RORW$16,G,Z;AN	Z,G,Z;C$4278255360,d;v	d,Z,Z;RORW$8,G,d;AN	Z>>8,d,Z;A	Z,(I)(O);A(I)(L),O;K$4,O,H;A	H,(I)(L);Y	G,a0
A	G,l2+16(FP)
C	I,80a;C	L,72a;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);C	72a,I;C	80a,L;A(L)(I),O
A	l2+16(FP),Z
K	O,Z,O;A	O,(L)(I);a0:
W(U)

TEXT ·Fn25780(SB),$48-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;K$36,H,Z;D	Z,Z;K$28,H,d;D	d,d;A(O)(d),d;s	56(F),(c,R);A(O)(Z),H;r	R,d;AA	a2;K	d<<4,c,O;s(O),(O,q);C	Ty0(SB),Z;r	Z,O;n	a1
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	L,l4+24(FP)
AY$2,L,G;C(q),L;K$377,I,I;Au	I,G,J;M(L)
C	m+0(FP),G
A	40(G),I;Y	I,a0;C	g,F
A F,r0+32(FP)
W(U)
a0:C	32(G),H
A	l1+12(FP),J
K$12,J,G;D	G,G
A	l4+24(FP),I
AP	I,(H)(G);K$10,J,G;D	G,G
A	l3+20(FP),L
AP	L,(H)(G);K$8,J,G;D	G,G
A	l2+16(FP),L
AP	L,(H)(G);D	J,G;A	F,(H)(G);K	I<<2,F,G;K$4,J,J;D	J,J;S$0,F;AG	NE,F;u	NE,G,g,G;A	G,(H)(J)
A F,r0+32(FP)
W(U)
a1:C	O,F;C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a2:M	Tbnd(SB);AE$0

TEXT ·Fn2580(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;A	80(F),L;A	L,96a;V$32,L,O;A	O,80(F);V$12,L,O;D	O,O;A	g,(I)(O);V$16,L,O;D	O,O;A	G,(I)(O);V$20,L,L;D	L,L;A	J,(I)(L);A	80(F),L;A	L,92a;V$16,L,O;A	O,80(F);V$8,L,O;D	O,O;C	O,112a;C	g,(I)(O);V$8,L,G;C	g,H;C$1000000000,J;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn37745(SB);A 40a,F
C	m+0(FP),F
C	32(F),I;C	112a,L;C(I)(L),I;A	96a,L;V$4,L,O;D	O,O;C	O,112a;V$20,L,L;A	L,100a;AB$1,I,I;C$-8543223759426509416,L;UMULH	L,I,I;AB$28,I,I;C	I,104a;A	92a,I;A	I,80(F);C F,8a;M ·gcasmFwdFn14000(SB);A 16a,F
C	m+0(FP),I
C	32(I),L;C	104a,O;Au	O,F,O;C	112a,Z;A	O,(L)(Z);C	I,F
A	l0+8(FP),H
A	100a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn2581(SB);A 24a,F;A	96a,I
C	m+0(FP),L
A	I,80(L)
A F,r0+24(FP)
W(U)

TEXT ·Fn25801(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
Y	H,a4;Y	J,a4;Ay	H,F0;j	·gcf64_430c6bf526340000(SB),F1;Ah	F0,F1,F0;Ay	J,F1;Ah	F1,F0,F0;j$(0.5),F1;y	F1,F0,F0;FRINTMD	F0,F0;j	·gcf64_41dfffffffc00000(SB),F1;AU	F1,F0;AS	a4;j	·gcf64_c1e0000000000000(SB),F1;AU	F0,F1;AS	a4;AU	F0,F0;w	a0;C	g,H;X	a3;a0:AU	F1,F0;AS	a1;C$-2147483648,H;X	a3;a1:j	·gcf64_41e0000000000000(SB),F1;AU	F0,F1;AS	a2;C$2147483647,H;X	a3;a2:FCVTZSDW	F0,H;a3:C	H,F
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn25928(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;Y	J,a5;S$2,J;AS	a3;K$12,H,J;D	J,J;A(G)(J),J;V$2,J,I;S$1,I;AS	a0;C$1,F;X	a2;a0:S$4,J;n	a1;C	g,H;X	a6;a1:C	g,F;a2:D	H,H;A(G)(H),H;K	H,F,H;D	H,H;A	F,J;v$31,J,J;AB	J,H,F
A F,r0+16(FP)
W(U)
a3:S$3,J;w	a4;C	g,H;X	a6;a4:K$52,H,J;D	J,J;A(G)(J),J;N	J,a5;C	g,H;X	a6;a5:D	H,H;A(G)(H),H;a6:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn25929(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;Y	J,a5;S$2,J;AS	a3;K$12,H,J;D	J,J;A(G)(J),J;S$3,J;n	a0;C$1,F;X	a2;a0:S$4,J;n	a1;C	g,H;X	a6;a1:C	g,F;a2:K$4,H,H;D	H,H;A(G)(H),H;K	H,F,H;D	H,H;A	F,J;v$31,J,J;AB	J,H,F
A F,r0+16(FP)
W(U)
a3:S$3,J;w	a4;C	g,H;X	a6;a4:K$52,H,J;D	J,J;A(G)(J),J;N	J,a5;C	g,H;X	a6;a5:K$4,H,H;D	H,H;A(G)(H),H;a6:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn26089(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	I,64a;V$16,I,L;C	32(F),O;A	L,80(F);N	G,a0;C$8659884,Z;X	a1;a0:
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
A	L,68a;K$8,G,J;D	J,J;A(O)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn26091(SB);A 24a,F
C	m+0(FP),J
C	32(J),O
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	64a,I;A	68a,L;C	F,Z
C	m+0(FP),F
a1:N	G,a2;C	g,d;X	a5;a2:K$8,G,d;D	d,d;A(O)(d),d;N	d,a3;C	g,d;X	a5;a3:K$24,G,d;D	d,d;A(O)(d),d;N	d,a4;K$12,G,d;a4:D	d,d;A(O)(d),d;a5:V$12,I,c;D	c,c;A	Z,(O)(c);D	L,Z;A	J,(O)(Z);V$8,I,I;D	I,I;S$0,d;C$8797191,Z;u	NE,d,Z,Z;A	Z,(O)(I);C$8623177,J;C	L,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn25952(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a6
W(U)
a6:A	64a,F;A	F,80(I)
W(U)

TEXT ·Fn26099(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;A	80(F),O;A	O,68a;V$16,O,I;A	I,80(F);D	J,Z;K$4,J,d;D	d,d;A(L)(Z),Z;A(L)(d),d;N	d,a0;C	Z,J;C	g,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn26098(SB)
C	m+0(FP),L
A	40(L),O;Y	O,a2;X	a1;a0:D	I,O;K$8,J,d;A	d,(L)(O);C	Z,J;C$8635152,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn26098(SB)
C	m+0(FP),L
A	40(L),O;Y	O,a2;a1:
W(U)
a2:A	68a,F;A	F,80(L)
W(U)

TEXT ·Fn26128(SB),$96-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
K	L,L,L;A	L,72a;S$0,O;u	GT,O,g,O;X	a1;a0:K	J<<1,H,H;K	I<<1,G,G;V$1,O,O;a1:Y	O,a2;Y	L,a0;A	H,84a;A	G,80a;A	O,76a;C	H,J;C	G,H;C	L,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB)
C	m+0(FP),F
A	84a,H
A	l1+12(FP),J
A	80a,G
A	l3+20(FP),I
A	72a,L;A	76a,O;X	a0;a2:
W(U)

TEXT ·Fn2613(SB),$16-32
E
C m+0(FP),F
j l0+8(FP),F0
j l1+16(FP),F1
AU$(0.0),F0;BPL	a0;j	F0,F;AN$-9223372036854775808,F,F;j	F,F0;a0:j$(1.0),F1;AU	F1,F0;BPL	a1;y	F0,F0,F2;j$(-3.0),F3;y	F2,F3,F2;z	F0,F2,F2;z	F2,F0,F2;y	F2,F1,F1;X	a2;a1:j	g,F1;a2:j	F1,F0
j F0,r0+24(FP)
W(U)

TEXT ·Fn26195(SB),$176-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),AO;D	G,Ad;A(AO)(Ad),Ad;K$20,Ad,Am;D	Am,Am;A(AO)(Am),Am;K$16,G,Af;D	Af,Af;A(AO)(Af),Af;K$4,G,R21;D	R21,R21;A(AO)(R21),R21;K$8,G,Aj;D	Aj,Aj;A(AO)(Aj),Z;K$20,G,Aj;D	Aj,Aj;A(AO)(Aj),d;K$24,G,Aj;D	Aj,Aj;A(AO)(Aj),c;K$28,G,Aj;D	Aj,Aj;A(AO)(Aj),R;K$36,G,Aj;D	Aj,Aj;A(AO)(Aj),P;K$32,G,Aj;D	Aj,Aj;A(AO)(Aj),T;K$40,G,Aj;D	Aj,Aj;A(AO)(Aj),k;K$40,Ad,Aj;D	Aj,Aj;A(AO)(Aj),AT;A	O,88a;K	J<<6,Am,J;K$24,Ad,G;C	R21,O;C	I,t;C	L,I;C	Af,L;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;Q(c,R),48a;Q(P,T),56a;Q(k,t),64a;A AT,72a;A 88a,AD;A AD,76a;M ·gcasmFwdFn26193(SB)
W(U)

TEXT ·Fn26227(SB),$16-28
E
C m+0(FP),F
C l0+8(FP),H
A l1+16(FP),J
A l2+20(FP),G
D	G,G;A	J,J;C$1,I;AY	G,I,I;AL	J,H,H;AC$63,H,a0;ASR$1,I,J;V	H,J,H;ASR	G,H,H;C	g,J;V	H,J,H;X	a1;a0:K	I->1,H,J;ASR	G,J,H;a1:C$8191,J;CMN	J,H;C$-8191,G;u	LE,G,H,H;r	J,H;C$8191,J;u	GE,J,H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn2623(SB),$128-32
E
C m+0(FP),F
j l0+8(FP),F0
j l1+16(FP),F1
A	80(F),J;A	J,92a;V$16,J,H;A	H,88a;Ah	F1,F0,F2;j	F2,96a;j	·gcf64_401921fb54442d18(SB),F3;z	F2,F3,F3;j	F3,G;AI$32,G,$31,G;A	H,80(F);C$1072243195,I;S	I,G;AS	a1;C$1044816030,L;S	L,G;AA	a0;j$(1.0),F1;X	a8;a0:j	F3,F0;j	g,F1;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0
C	m+0(FP),F
A	88a,H;A	92a,J;C$1072243195,I;j	96a,F2;j	F0,F1
j	l0+8(FP),F0
X	a8;a1:C$2146435072,L;S	L,G;Ag	a2;AZ	F3,F3,F3;X	a7;a2:j	F3,F0;C F,8a;j F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),J
C	32(J),G;A	92a,I;V$8,I,L;D	L,L;A	88a,O;D	O,Z;v$3,F,d;j(G)(L),F1;j(G)(Z),F0;S$1,d;w	a5;S$2,d;w	a4;S$3,d;n	a3;C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0;X	a6;a3:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0;X	a6;a4:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0;j	F0,H;AN$-9223372036854775808,H,H;j	H,F0;X	a6;a5:C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0;j	F0,J;AN$-9223372036854775808,J,J;j	J,F0;a6:
C	m+0(FP),F
A	88a,H;A	92a,J;C$1072243195,I;j	96a,F2;j	F0,F3
j	l0+8(FP),F0
a7:j	F3,F1;a8:j	F1,112a;j	·gcf64_400921fb54442d18(SB),F3;z	F2,F3,F2;j	F2,G;AI$32,G,$31,G;A	H,80(F);S	I,G;AS	aa;C$1044816030,H;S	H,G;AA	a9;j$(1.0),F2;X	ag;a9:j	F2,F0;j	g,F1;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0
C	m+0(FP),F
A	92a,J;j	112a,F1;j	F0,F2
j	l0+8(FP),F0
X	ag;aa:C$2146435072,I;S	I,G;Ag	ab;AZ	F2,F2,F2;X	ag;ab:j	F2,F0;C F,8a;j F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),J
C	32(J),G;A	92a,I;V$8,I,L;D	L,L;A	88a,O;D	O,O;v$3,F,Z;j(G)(L),F1;j(G)(O),F0;S$1,Z;w	ae;S$2,Z;w	ad;S$3,Z;n	ac;C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0;X	af;ac:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0;X	af;ad:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0;j	F0,H;AN$-9223372036854775808,H,H;j	H,F0;X	af;ae:C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0;j	F0,J;AN$-9223372036854775808,J,J;j	J,F0;af:
C	m+0(FP),F
A	92a,J;j	112a,F1;j	F0,F2
j	l0+8(FP),F0
ag:j	F2,104a;A	J,80(F);j	F0,F1;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn2606(SB);j 32a,F0;j	112a,F2;j	·gcf64_3fb47ae140000000(SB),F3;z	F3,F2,F2;j	104a,F3;j$(0.5),F4;z	F4,F3,F3;j	·gcf64_3fdae147a0000000(SB),F4;y	F3,F4,F3;y	F3,F2,F2;z	F2,F0,F0
j F0,r0+24(FP)
W(U)

TEXT ·Fn26437(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C$64,I;X	a1;a0:K$24,G,L;D	L,L;C(F)(L),L;K$24,H,O;D	O,O;C	L,(F)(O);K$16,G,L;D	L,L;C(F)(L),L;K$16,H,O;D	O,O;C	L,(F)(O);K$8,G,L;D	L,L;C(F)(L),L;K$8,H,O;D	O,O;C	L,(F)(O);D	G,L;C(F)(L),L;D	H,O;C	L,(F)(O);K	J<<1,H,H;V$1,I,I;a1:N	I,a0
W(U)

TEXT ·Fn26442(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;C	g,G;X	a1;a0:K	G,I,L;D	L,L;f(F)(L),L;C$72340172838076673,O;AL	O,L,L;K$24,H,Z;D	Z,Z;C	L,(F)(Z);K$16,H,Z;D	Z,Z;C	L,(F)(Z);K$8,H,Z;D	Z,Z;C	L,(F)(Z);D	H,Z;C	L,(F)(Z);K	H,J,H;K$1,G,G;a1:S$32,G;n	a0
W(U)

TEXT ·Fn26455(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;C	g,G;X	a1;a0:K	G,I,L;D	L,L;f(F)(L),L;C$72340172838076673,O;AL	O,L,L;K$24,H,Z;D	Z,Z;C	L,(F)(Z);K$16,H,Z;D	Z,Z;C	L,(F)(Z);K$8,H,Z;D	Z,Z;C	L,(F)(Z);D	H,Z;C	L,(F)(Z);K	H,J,H;K$1,G,G;a1:S$16,G;n	a0
W(U)

TEXT ·Fn26456(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;C	g,G;X	a1;a0:K	G,I,L;D	L,L;f(F)(L),L;C$72340172838076673,O;AL	O,L,L;K$24,H,Z;D	Z,Z;C	L,(F)(Z);K$16,H,Z;D	Z,Z;C	L,(F)(Z);K$8,H,Z;D	Z,Z;C	L,(F)(Z);D	H,Z;C	L,(F)(Z);K	H,J,H;K$1,G,G;a1:S$64,G;n	a0
W(U)

TEXT ·Fn26461(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;C	g,G;X	a1;a0:K	G,I,L;D	L,L;f(F)(L),L;C$72340172838076673,O;AL	O,L,L;K$24,H,Z;D	Z,Z;C	L,(F)(Z);K$16,H,Z;D	Z,Z;C	L,(F)(Z);K$8,H,Z;D	Z,Z;C	L,(F)(Z);D	H,Z;C	L,(F)(Z);K	H,J,H;K$1,G,G;a1:S$8,G;n	a0
W(U)

TEXT ·Fn2663(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a4;a0:C	32(F),L;V$32,I,I;A	I,80(F);K$24,H,I;D	I,I;K$4,H,O;D	O,O;A(L)(O),O;D	O,O;A(L)(O),O;s	56(F),(Z,d);A(L)(I),I;r	d,O;AA	a3;K	O<<4,Z,L;s(L),(L,q);C	Ty7(SB),O;r	O,L;n	a2
C	F,m+0(FP)
A	I,36a;C(q),I;C$1,J;C$4096,G;M(I)
C	m+0(FP),I
A	40(I),L;Y	L,a1
W(U)
a1:C	32(I),H;A	36a,J;K$4,J,G;D	G,G;C$4096,L;A	L,(H)(G);D	J,G;A	F,(H)(G);K$24,J,J;D	J,J;A	F,(H)(J);A	80(I),F;K$32,F,F;A	F,80(I)
W(U)
a2:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AE$0;X	a4

TEXT ·Fn2672(SB),$144-28
E
C m+0(FP),F
A l0+8(FP),H
j l1+16(FP),F0
C	32(F),J;K$32,H,G;D	G,G;C	g,(J)(G);K$40,H,G;D	G,G;C	g,(J)(G);A	80(F),G;A	G,100a;V$16,G,I;j	·gcf64_400921fb54442d18(SB),F2;z	F2,F0,F2;j	·gcf64_4066800000000000(SB),F3;Ah	F3,F2,F0;j	F0,128a;j	F0,L;AI$32,L,$31,L;A	L,104a;A	I,80(F);C$1072243195,O;S	O,L;AS	a1;C$1044816030,I;S	I,L;AA	a0;S	O,L;j$(1.0),F1;X	a8;a0:j	g,F1;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0
C	m+0(FP),F
C	32(F),J;A	104a,H;C$1072243195,G;S	G,H;A	100a,G;C	H,L;j	F0,F1
A	l0+8(FP),H
j	128a,F0;X	a8;a1:C$2146435072,Z;S	Z,L;Ag	a2;AZ	F0,F0,F2;S	O,L;X	a7;a2:A	I,112a;C	I,H;C F,8a;j F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),J
C	32(J),G;A	100a,I;V$8,I,L;D	L,L;A	112a,O;D	O,O;v$3,F,Z;j(G)(L),F1;j(G)(O),F0;S$1,Z;w	a5;S$2,Z;w	a4;S$3,Z;n	a3;C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0
C	m+0(FP),F
C	32(F),J;A	104a,G;C$1072243195,I;S	I,G;X	a6;a3:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0
C	m+0(FP),F
C	32(F),J;A	104a,H;C$1072243195,G;S	G,H;C	H,G;X	a6;a4:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0;j	F0,H;AN$-9223372036854775808,H,H
C	m+0(FP),F
C	32(F),J;j	H,F0;A	104a,H;C$1072243195,G;S	G,H;C	H,G;X	a6;a5:C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0;j	F0,J;AN$-9223372036854775808,J,J
C	m+0(FP),F
C	32(F),G;j	J,F0;A	104a,J;C$1072243195,I;S	I,J;C	G,H;C	J,G;C	H,J;a6:
A	l0+8(FP),H
C	G,L;j	F0,F2;A	100a,G;j	128a,F0;a7:j	F2,F1;a8:j	F1,120a;A	G,80(F);K$24,H,G;D	G,G;j	F1,(J)(G);A	80(F),G;A	G,116a;V$16,G,I;A	I,80(F);AS	a9;C$1045430272,I;S	I,L;Ag	af;j	g,F1;C	g,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0
C	m+0(FP),J
C	32(J),G;C	J,F
A	l0+8(FP),H
j	120a,F1;C	G,J;A	116a,G;X	af;a9:C$2146435072,O;S	O,L;Ag	aa;AZ	F0,F0,F0;X	af;aa:A	I,108a;C	I,H;C F,8a;j F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),J
C	32(J),G;A	116a,I;V$8,I,L;D	L,L;A	108a,O;D	O,O;v$3,F,Z;j(G)(L),F1;j(G)(O),F0;S$1,Z;w	ad;S$2,Z;w	ac;S$3,Z;n	ab;C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0;j	F0,H;AN$-9223372036854775808,H,H
C	m+0(FP),J
C	32(J),G;j	H,F2;X	ae;ab:C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0
C	m+0(FP),J
C	32(J),G;j	F0,F2;X	ae;ac:C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0;j	F0,J;AN$-9223372036854775808,J,J
C	m+0(FP),G
C	32(G),I;j	J,F2;C	G,J;C	I,G;X	ae;ad:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0
C	m+0(FP),H
C	32(H),I;C	H,J;j	F0,F2;C	I,G;ae:C	J,F
A	l0+8(FP),H
j	120a,F1;j	F2,F0;C	G,J;A	116a,G;af:A	G,80(F);K$8,H,G;D	G,G;j	F0,(J)(G);D	H,G;j	F1,(J)(G);K$16,H,H;D	H,H;j	F0,G;AN$-9223372036854775808,G,G;j	G,F0;j	F0,(J)(H);C$1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn26872(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
N	J,a0;C	g,F
A F,r0+24(FP)
W(U)
a0:A	H,I;AN	I->31,H,L;V	I->31,L,I;D	I,L;CLZW	J,O;AN$31,O,O;V	O,G,G;S$0,G;u	GT,G,g,G;A	G,G;v$31,G,G;AB	G,L,G;V	G,J,J;S	J,I;u	GT,J,I,G;S$0,J;u	GE,G,g,J;C	g,G;V	J,G,G;S$0,H;u	LT,G,J,F
A F,r0+24(FP)
W(U)

TEXT ·Fn26903(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	g,G;C	g,I;X	a1;a0:A(J)(L),L;K	L,I,L;D	L,L;A	g,(J)(L);K$12,I,I;K$1,G,G;a1:K$4,H,L;D	L,L;D	H,O;A(J)(O),Z;A(J)(L),d;S	Z,G;AJ	a2;K	d,I,O;D	O,O;A(J)(O),O;Y	O,a0;C	L,48a;A	I,44a;A	G,40a;V$4,O,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
A	40a,G;A	44a,I;C	48a,L;X	a0;a2:Y	d,a3;C	O,48a;V$4,d,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J;C	48a,O;a3:C	g,(J)(O)
W(U)

TEXT ·Fn26916(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;A	80(F),O;V$16,O,Z;A	Z,80(F);V$8,O,Z;D	Z,Z;C	g,(L)(Z);Y	H,a1;S$8,O;w	a0;V$8,O,d;D	d,d;C	g,(L)(d);S$8,J;C$8,c;u	HS,c,J,J;C	g,c;C	g,R;C	g,P;X	a7;a0:C$-1,H;X	a2;a1:C$-1,H;a2:Y	H,a3;C$7,H;X	a5;a3:C(L)(Z),H;C$4294967295,J;r	J,H;Ak	a4;C$7,H;X	a5;a4:D	G,J;A	H,(L)(J);C	g,H;a5:A	O,80(F);C	H,F
A F,r0+24(FP)
W(U)
a6:K$7,c,c;a7:Al$3,J,$32,T;D	J,k;V	k,T,T;r	T,c;w	a9;K	H,R,T;D	T,T;f(L)(T),k;v$127,k,k;AY	c,k,k;AH	P,k,P;C	P,(L)(d);l(L)(T),T;K$1,R,R;AK$31,T,a6;Y	I,a8;D	I,H;A	R,(L)(H);a8:C$4294967295,J;r	J,P;CSETM	HI,H;X	a2;a9:C$-1,H;X	a2

TEXT ·Fn26932(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	J,J;A(G)(J),J;Y	J,a1;V$32,J,I;S$992,I;Ak	a0;C$8,F;X	a3;a0:D	J,I;j	I,F0;VCNT	V0.B8,V0.B8;VUADDLV	V0.B8,V0;j	F0,I;S$1,I;Ak	a1;C$8,F;X	a3;a1:K$376,H,I;D	I,I;A	J,(G)(I);C	·_consts+960(SB),I;K	H,I,H;D	H,H;A(G)(H),H;N	H,a2;C	g,F;X	a3;a2:K$16,H,H;D	H,H;A(G)(H),H;D	H,H;A(G)(H),H;C	·_consts+968(SB),I;K	H,I,H;D	H,H;A	J,(G)(H);C	g,F;a3:
A F,r0+16(FP)
W(U)

TEXT ·Fn26972(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,O;A	O,80(F);K$4,H,O;D	O,O;A(I)(O),O;V$4,L,Z;D	Z,Z;C	Z,80a;A	O,(I)(Z);D	H,O;C	O,72a;A(I)(O),O;K$12,H,Z;D	Z,Z;A(I)(Z),J;V$4,L,G;C	O,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn27200(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;C	32(I),H;C	80a,J;A(H)(J),J
A	l0+8(FP),G
K$8,G,G;D	G,G;A	J,(H)(G);Y	F,a0;C	72a,J;A(H)(J),J;C	·_consts+976(SB),G;K	J,G,J;D	J,J;C$1,G;A	G,(H)(J);a0:A	68a,H;A	H,80(I);S$0,F;AG	EQ,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn27030(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	H,L;f(I)(L),L;Y	L,a0;v$255,J,L;K	L<<2,H,L;K$132,L,L;D	L,L;f(I)(L),L;AC$0,L,a0;K	J<<4,H,H;K$4,H,H;D	H,H;AP(I)(H),H;K	G,H,H;S$0,H;u	GT,H,g,H;S$255,H;C$255,J;u	GE,J,H,G;a0:C	G,F
A F,r0+24(FP)
W(U)

TEXT ·Fn27056(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
K	H,J,H;S$0,H;u	GT,H,g,H;S$10,G;w	a1;S$12,G;n	a0;S$4095,H;C$4095,J;u	HS,J,H,F
A F,r0+32(FP)
W(U)
a0:S$255,H;C$255,J;u	HS,J,H,F
A F,r0+32(FP)
W(U)
a1:S$1023,H;C$1023,J;u	HS,J,H,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27082(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;D	G,G;A(L)(G),O;K$64,H,Z;D	Z,Z;A	O,(L)(Z);D	I,I;A(L)(I),I;K$68,H,O;D	O,O;A	I,(L)(O);C	·_consts+984(SB),I;K	H,I,I;D	I,I;A(L)(I),I;K$66,I,I;D	I,I;f(L)(I),I;Y	I,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	G,72a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn26909(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;N	F,a1;C	32(J),F
A	l0+8(FP),H
K$72,H,H;D	H,H;C$8,J;l	J,(F)(H);a0:
W(U)
a1:C	J,F
A	l1+12(FP),H
C$3,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn26910(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a3;a2:
W(U)
a3:C	32(G),J;K$9,F,G
A	l0+8(FP),I
K$72,I,I;D	I,I;l	G,(J)(I);v$255,G,F;S$8,F;w	a4;C	J,80a;A	F,68a;C$2,H;Y H,gcasmdivs268;AM$1,H;w gcasmdivs268;At H,F,F;B gcasmdivd268;gcasmdivs268:Q(F,H),8a;M Hp283(SB);A 16a,F;gcasmdivd268:C	72a,J;C	80a,G;A(G)(J),J;A	J,64a;K	J<<3,F,F;A	68a,H;Y H,gcasmdivs296;AM$1,H;w gcasmdivs296;At H,F,F;B gcasmdivd296;gcasmdivs296:Q(F,H),8a;M Hp283(SB);A 16a,F;gcasmdivd296:A	64a,J;S$16,J;C$16,G;u	GE,G,J,J;S	J,F;u	GT,F,J,J;C	72a,G;C	80a,I;A	J,(I)(G);a4:
W(U)

TEXT ·Fn27109(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
V$1,J,G;C	32(F),I;S$1,G;AW	a1;S$1,J;w	a0;S$2,J;n	a2;D	H,H;AQ(I)(H),F
A F,r0+16(FP)
W(U)
a0:D	H,H;f(I)(H),F
A F,r0+16(FP)
W(U)
a1:S$3,J;w	a4;S$4,J;n	a2;D	H,H;A(I)(H),H;X	a3;a2:C$-1,H;a3:C	H,F
A F,r0+16(FP)
W(U)
a4:D	H,J;f(I)(J),J;K$1,H,G;D	G,G;f(I)(G),G;K$2,H,H;D	H,H;f(I)(H),H;Al$8,G,$8,G;AH	H<<16,G,H;AH	J,H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn27115(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
C	32(F),d;K$449,H,c;D	c,c;f(d)(c),c;K$4048,J,R;D	R,R;A(d)(R),R;D	R,R;A(d)(R),R;K$155,R,P;D	P,P;AQ(d)(P),P;v$7,P,T;K	T<<2,J,T;C	·_consts+992(SB),k;K	T,k,T;D	T,T;A(d)(T),T;Y	T,a0;C	g,R;X	ab;a0:A	Z,T;v$31,T,T;C$1,k;AY	T,k,k;C$399376,t;Aa	k,t;w	a1;C	g,R;X	ab;a1:Y	I,aa;AK$7,P,a2;K$16,R,t;D	t,t;l(d)(t),t;S$0,t;Ac	a4;a2:K$4072,J,t;D	t,t;A(d)(t),t;K$4076,J,AT;D	AT,AT;A(d)(AT),AT;K$1360,J,AO;D	AO,AO;A(d)(AO),AO;K$1356,J,Ad;D	Ad,Ad;A(d)(Ad),Ad;v$31,AO,AO;AY	AO,L,AO;An	AO,t,AT,t;A	t,t;v$31,Ad,AT;AY	AT,O,AT;A	AT,AT;K	AT,t,t;D	t,t;f(d)(t),t;AC$7,P,a3;C$1,R;X	a5;a3:K$16,R,R;D	R,R;l(d)(R),R;S$0,R;AG	GT,R;X	a5;a4:K$3,R,R;D	R,R;f(d)(R),R;s	·_consts+1000(SB),(P,AT);K	R,P,R;D	R,R;f(d)(R),R;K	R,AT,R;D	R,R;f(d)(R),t;C	g,R;a5:C$99848,P;Aa	k,P;w	a6;C	R,H;X	a9;a6:Y	c,a8;Y	R,a7;C$1,H;X	a9;a7:C$2,H;X	a9;a8:C$394756,P;AB	T,P,P;v$1,P,P;AH	R<<1,P,P;C	·_consts+1016(SB),T;K	P,T,P;D	P,P;f(d)(P),R;C	R,H;a9:Al$6,H,$8,R;v$255,t,P;K	P<<2,R,R;C	·_consts+1024(SB),P;K	R,P,R;D	R,R;A(d)(R),R;S$0,R;u	NE,t,g,R;X	ab;aa:K$4072,J,R;D	R,R;A(d)(R),R;K$4076,J,P;D	P,P;A(d)(P),P;An	L,R,P,R;K	R,O,R;D	R,R;f(d)(R),R;ab:
C	F,m+0(FP)
C$1336,P;An	P,J,I,P;K$28,P,T;D	T,T;A(d)(T),T;K$44,P,P;D	P,P;A(d)(P),d;v$255,R,G;An	d,O,L,R;K	R<<2,T,L;C	J,H;C	I,J;C	Z,I;C	d,O;C	c,Z;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn27118(SB)
C	m+0(FP),d
A	40(d),d;Y	d,ac
W(U)
ac:
W(U)

TEXT ·Fn27128(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;C	·_consts+1032(SB),Z;K	L,Z,Z;D	Z,Z;f(O)(Z),Z;Y	Z,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	I,l3+20(FP)
A	L,l4+24(FP)
C	O,64a;s	·_consts+1040(SB),(L,d);K	H,L,L;D	L,L;A(O)(L),L;K	I<<1,d,I;D	I,I;f(O)(I),J;K	G,L,H;C	Z,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	l3+20(FP),I
A	l4+24(FP),L
C	64a,O;a0:C	·_consts+1056(SB),Z;K	L,Z,L;D	L,L;f(O)(L),G;Y	G,a1;C	·_consts+1064(SB),L;K	I<<1,L,I;D	I,I;f(O)(I),I;v$31,J,L;K	H,L,L;C$4220,O;K	L,O,H;C	I,J;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);a1:
W(U)

TEXT ·Fn27220(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C	J,H;C$5,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn26910(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),H
A	l0+8(FP),J
D	J,J;l	F,(H)(J);v$255,F,H;S$31,H;w	a0;C$250,J;v	F,J,J;v$254,F,G;V$28,F,I;v$255,I,I;S$2,J;AG	NE,J;S$10,G;AG	NE,G;v	G,J,J;S$28,H;AG	LO,H;v	H,J,H;S$248,I;AG	LO,J;v	H,J,H;X	a1;a0:C$1,H;a1:C	H,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn27237(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+1072(SB),G;K	H,G,G;D	G,G;A(J)(G),G;Y	G,a0;C	g,H;X	a4;a0:D	H,G;A(J)(G),G;C	·_consts+1080(SB),I;K	G,I,G;D	G,G;A(J)(G),G;Y	G,a1;C	·_consts+1088(SB),G;K	G,H,G;D	G,G;f(J)(G),G;S$1,G;w	a1;C	g,H;X	a4;a1:C	·_consts+1096(SB),G;K	H,G,G;D	G,G;A(J)(G),G;Y	G,a2;C	g,H;X	a4;a2:C	·_consts+1088(SB),G;K	G,H,G;D	G,G;f(J)(G),G;S$1,G;n	a3;C$1,H;X	a4;a3:C	·_consts+1104(SB),G;K	H,G,H;D	H,H;A(J)(H),H;S$1,H;AG	GT,H;a4:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn27263(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;V$592,L,O;A	O,80(F);D	J,O;A(I)(O),O;K$1104,H,Z;D	Z,Z;A(I)(Z),Z;S	O,Z;n	a0;C	g,H;X	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	I,80a;A	L,68a;A	O,76a;V$588,L,I;A	I,72a;K$1076,H,J;C	I,H;C$588,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	68a,I;V$560,I,I;D	I,I;A	76a,L;C	80a,O;A	L,(O)(I)
C	m+0(FP),F
A	l0+8(FP),H
A	72a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;A	68a,L;C	F,H;C	I,F;a1:A	L,80(F);C	H,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn27333(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;C	I,80a;A	80(F),I;A	I,72a;V$592,I,L;A	L,80(F);V$588,I,I;A	I,76a;K$1076,H,J;C	I,H;C$588,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB)
A	l1+12(FP),I
D	I,I;C	80a,L;f(L)(I),I
A	l0+8(FP),H
K$2824,H,O;D	O,O;A(L)(O),O;K$228,O,O;D	O,O;A(L)(O),O;C	·_consts+1112(SB),Z;K	O,Z,O;D	O,O;A(L)(O),O;A	72a,Z;V$396,Z,Z;D	Z,Z;S$0,O;u	EQ,I,g,I;l	I,(L)(Z)
C	m+0(FP),F
A	76a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),I
A	40(I),L;Y	L,a0;C	g,F
A F,r0+16(FP)
W(U)
a0:A	72a,H;A	H,80(I)
A F,r0+16(FP)
W(U)

TEXT ·Fn27358(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;C	I,80a;A	80(F),I;A	I,72a;V$592,I,L;A	L,80(F);V$588,I,I;A	I,76a;K$1076,H,J;C	I,H;C$588,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB)
A	l1+12(FP),I
D	I,I;C	80a,L;A(L)(I),I;D	I,O;A(L)(O),O;A	72a,Z;V$356,Z,d;D	d,d;A	O,(L)(d);K$4,I,I;D	I,I;A(L)(I),I;V$352,Z,O;D	O,O;A	I,(L)(O)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),I
A	40(I),L;Y	L,a0;C	g,F
A F,r0+16(FP)
W(U)
a0:A	72a,H;A	H,80(I)
A F,r0+16(FP)
W(U)

TEXT ·Fn27388(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;V$592,L,O;A	O,80(F);K$192,H,O;D	O,O;A(I)(O),O;S$2,O;w	a0;C$4,H;X	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	I,80a;A	L,72a;V$588,L,I;A	I,76a;K$1076,H,J;C	I,H;C$588,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB)
A	l1+12(FP),I
D	I,I;C	80a,L;A(L)(I),I;A	72a,O;V$44,O,O;D	O,O;A	I,(L)(O)
C	m+0(FP),F
A	l0+8(FP),H
A	76a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;A	72a,L;C	F,H;C	I,F;a1:A	L,80(F);C	H,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn27396(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;V$592,L,O;A	O,80(F);D	J,O;A(I)(O),O;K$1120,H,Z;D	Z,Z;A(I)(Z),Z;S	O,Z;n	a0;C	g,H;X	a1;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	I,80a;A	L,68a;A	O,76a;V$588,L,I;A	I,72a;K$1076,H,J;C	I,H;C$588,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	68a,I;V$544,I,I;D	I,I;A	76a,L;C	80a,O;A	L,(O)(I)
C	m+0(FP),F
A	l0+8(FP),H
A	72a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn27249(SB);A 24a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;A	68a,L;C	F,H;C	I,F;a1:A	L,80(F);C	H,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn27420(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	g,F;C	g,I;X	a1;a0:K	H,J,H;K$1,F,F;a1:S$4,F;w	a4;C	g,L;X	a3;a2:K	L,H,O;D	O,O;f(G)(O),O;K	I,O,I;K$1,L,L;a3:S$4,L;n	a2;X	a0;a4:K$8,I,H;Aw$4,H,$28,F
A F,r0+16(FP)
W(U)

TEXT ·Fn27421(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	g,F;C	g,I;X	a1;a0:K	H,J,H;K$1,F,F;a1:S$8,F;w	a4;C	g,L;X	a3;a2:K	L,H,O;D	O,O;f(G)(O),O;K	I,O,I;K$1,L,L;a3:S$8,L;n	a2;X	a0;a4:K$32,I,H;Aw$6,H,$26,F
A F,r0+16(FP)
W(U)

TEXT ·Fn27422(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),F;C	g,O;C	g,Z;X	a1;a0:K	O,L,d;D	d,d;K$32,R,c;Aw$6,c,$26,c;A	c,(F)(d);K$8,Z,Z;K$4,O,O;a1:S$16,O;w	a6;K	H,G,d;v$8,O,c;K	c,I,c;An	c,d,J,d;v$8,Z,c;K	c,d,d;C	g,c;C	g,R;X	a3;a2:K	d,J,d;K$1,c,c;a3:S$8,c;w	a0;C	g,P;X	a5;a4:K	P,d,T;D	T,T;f(F)(T),T;K	R,T,R;K$1,P,P;a5:S$8,P;n	a4;X	a2;a6:
W(U)

TEXT ·Fn27503(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
Y	J,a1
C	F,m+0(FP)
A	H,l0+8(FP)
CLZW	J,I;AN$31,I,I;A	I,L;v$31,L,L;C$2,O;AY	L,O,L;V	J,L,O;S	O,G;AJ	a0
A	G,l2+16(FP)
X	a7;a0:A	O,52a;K	J,G,G;V	L,G,G;A	G,40a;X	a3;a1:
W(U)
a2:D	G,G;K	G>>1,O,G;D	G,G;V$1,I,I;A	I,44a;A	I,I;v$31,I,I;AB	I,G,G;v$1,G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn27475(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	40a,G;A	52a,O;A	44a,I;a3:S$0,I;AW	a2;C$1,J;X	a5;a4:v$1,G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn27475(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	40a,G;C	g,J;a5:S$0,J;AW	a4;X	a1;a6:D	G,G;V$1,I,I;A	I,48a;A	I,I;v$31,I,I;AB	I,G,G;v$1,G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn27475(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l2+16(FP),G
A	48a,I;a7:S$0,I;AW	a6
W(U)

TEXT ·Fn27519(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;C	·_consts+1120(SB),Z;K	L,Z,Z;D	Z,Z;f(O)(Z),Z;Y	Z,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	I,l3+20(FP)
A	L,l4+24(FP)
C	O,64a;C	·_consts+1040(SB),L;K	H,L,L;D	L,L;A(O)(L),L;C	·_consts+1128(SB),d;K	I<<1,d,I;D	I,I;f(O)(I),J;K	G,L,H;C	Z,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	l3+20(FP),I
A	l4+24(FP),L
C	64a,O;a0:C	·_consts+1136(SB),Z;K	L,Z,L;D	L,L;f(O)(L),G;Y	G,a1;C	·_consts+1144(SB),L;K	I<<1,L,I;D	I,I;f(O)(I),I;v$31,J,L;K	H,L,L;C$4220,O;K	L,O,H;C	I,J;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);a1:
W(U)

TEXT ·Fn27541(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
V$1,J,I;C	32(F),F;S$1,I;AW	a1;S$1,J;w	a0;S$2,J;n	a2;D	H,H;AP	G,(F)(H)
W(U)
a0:D	H,H;l	G,(F)(H)
W(U)
a1:S$3,J;w	a3;S$4,J;n	a2;D	H,H;A	G,(F)(H);a2:
W(U)
a3:D	H,J;l	G,(F)(J);AI$16,G,$16,J;K$2,H,I;D	I,I;l	J,(F)(I);AI$8,G,$24,J;K$1,H,H;D	H,H;l	J,(F)(H)
W(U)

TEXT ·Fn27714(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$128,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>14,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27716(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$128,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>14,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27726(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$128,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>13,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27727(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$128,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>13,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27735(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$64,L;C$128,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>13,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27736(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$64,L;C$128,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>13,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27744(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$64,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>12,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27745(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$64,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>12,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27753(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$64,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>11,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27754(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$64,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>11,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27762(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$32,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>11,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27763(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$32,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>11,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27771(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$32,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27772(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$32,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27780(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$32,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>9,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27781(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$32,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>9,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27789(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>9,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27790(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>9,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27798(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27799(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27807(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>7,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27808(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>7,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27816(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$8,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>7,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27817(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$8,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>7,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn2782(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;V$32,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),G;A	48a,I;V$12,I,L;D	L,L;C$9066992,O;A	O,(G)(L);V$16,I,L;D	L,L;C$8466471,O;A	O,(G)(L);V$16,I,J;C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;C	·_consts+152(SB),I;A(G)(I),I;A	48a,L;V$28,L,L;D	L,L;A	I,(G)(L);A	52a,J;D	J,I;C$8742443,L;A	L,(G)(I);C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),H
A	40(H),J;Y	J,a1;a0:
W(U)
a1:A	48a,F;A	F,80(H)
W(U)

TEXT ·Fn27825(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$8,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27826(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$8,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27834(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$8,L;C$4,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>5,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27835(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$8,L;C$4,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>5,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27843(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$4,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>5,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27844(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$4,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>5,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27852(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$4,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>4,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27853(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$4,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>4,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27861(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$4,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27862(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$4,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27870(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C$4,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27871(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C$4,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27879(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$8,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27880(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$8,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27888(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$32,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27889(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$32,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27897(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27898(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$16,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27906(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$64,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$8,P,P;AB$4,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$2,P,P;AB$2,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn27907(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),c;A	80(F),R;A	R,96a;V$16,R,P;A	P,100a;V$32,R,d;A	d,80(F);V$24,R,P;D	P,P;C	P,112a;C	g,(c)(P);D	d,P;C	P,104a;C	g,(c)(P);V$24,R,Z;C$64,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn27709(SB)
C	m+0(FP),c
C	32(c),R;C	112a,P;C(R)(P),P;K$128,P,P;AB$8,P,P
A	l4+24(FP),T
D	T,T;A	P,(R)(T);C	104a,P;C(R)(P),P;K$8,P,P;AB$4,P,P;A	96a,k;V$4,k,t;D	t,t;A	P,(R)(t);A	100a,P;A	P,80(c);V$4,k,P;D	P,P;A(R)(P),P;D(R)(T),R;A	k,80(c);AL	P,P,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28064(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$4,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>4,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28066(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$4,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>4,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28072(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$4,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>5,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28073(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$4,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>5,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28078(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$8,L;C$4,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>5,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28079(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$8,L;C$4,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>5,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28084(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$8,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28085(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$8,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28090(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$8,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>7,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28091(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$8,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>7,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28096(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>7,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28097(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>7,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28102(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28103(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28108(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>9,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28109(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>9,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28114(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$32,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>9,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28115(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$32,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>9,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28120(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$32,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28121(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$32,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28126(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$32,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>11,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28127(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$32,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>11,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28132(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$64,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>11,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28133(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$64,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>11,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28138(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$64,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>12,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28139(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$64,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>12,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28144(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$64,L;C$128,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>13,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28145(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$64,L;C$128,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>13,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28150(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$128,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>13,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28151(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$128,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>13,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28156(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$128,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>14,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28157(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$128,L;C	L,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>14,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28162(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$4,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28163(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$4,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28168(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C$4,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28169(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C$4,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>6,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28174(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$8,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28175(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$8,L;C$32,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28180(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$32,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28181(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$32,L;C$8,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>8,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28186(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28187(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$16,L;C$64,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28192(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$64,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$2,T,T;AB$2,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn28193(SB),$128-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),c;A	c,108a;V$16,c,R;A	R,112a;V$32,c,Z;A	Z,116a;A	Z,80(F);V$24,c,d;C$64,L;C$16,O;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn28063(SB)
C	m+0(FP),c
C	32(c),R;A	108a,P;V$24,P,T;D	T,T;C(R)(T),T;K$8,T,T;AB$4,T,T;V$4,P,k;D	k,k;A	T,(R)(k);A	116a,T;D	T,T;C(R)(T),T;K$128,T,T;AB$8,T,T
A	l4+24(FP),k
D	k,k;A	T,(R)(k);A	112a,T;A	T,80(c);V$4,P,T;D	T,T;A(R)(T),T;D(R)(k),R;A	P,80(c);AL	T,T,c;V	c>>10,R,c;AC$63,c,a0;C	g,c;a0:C	c,F
A F,r0+32(FP)
W(U)

TEXT ·Fn2866(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;K$7,J,G;D	G,G;f(F)(G),G;D	H,I;l	G,(F)(I);K$6,J,G;D	G,G;f(F)(G),G;K$1,H,I;D	I,I;l	G,(F)(I);K$5,J,G;D	G,G;f(F)(G),G;K$2,H,I;D	I,I;l	G,(F)(I);K$4,J,G;D	G,G;f(F)(G),G;K$3,H,I;D	I,I;l	G,(F)(I);K$3,J,G;D	G,G;f(F)(G),G;K$4,H,I;D	I,I;l	G,(F)(I);K$2,J,G;D	G,G;f(F)(G),G;K$5,H,I;D	I,I;l	G,(F)(I);K$1,J,G;D	G,G;f(F)(G),G;K$6,H,I;D	I,I;l	G,(F)(I);D	J,J;f(F)(J),J;K$7,H,H;D	H,H;l	J,(F)(H)
W(U)

TEXT ·Fn29055(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;Y	J,a0;K$28,H,J;D	J,J;A(G)(J),I;K	I,I,I;A	I,(G)(J);a0:
C	F,m+0(FP)
A	H,l0+8(FP)
K$16,H,J;D	J,J;A(G)(J),I;Y	I,a1;C	J,48a;V$4,I,J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
C	48a,J;a1:A	g,(G)(J);K$20,H,J;D	J,J;A(G)(J),I;Y	I,a2;C	J,48a;V$4,I,J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
C	48a,J;a2:A	g,(G)(J);K$24,H,J;D	J,J;A(G)(J),I;Y	I,a3;C	J,48a;V$4,I,J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
C	48a,J;a3:A	g,(G)(J);K$28,H,J;D	J,J;A(G)(J),I;Y	I,a4;C	J,48a;V$4,I,J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),G;C	48a,J;a4:A	g,(G)(J)
W(U)

TEXT ·Fn29056(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),I;Y	I,a0;C	G,48a;V$4,I,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	48a,G;a0:A	g,(J)(G);K$4,H,G;D	G,G;A(J)(G),I;Y	I,a1;C	G,48a;V$4,I,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	48a,G;a1:A	g,(J)(G);K$8,H,G;D	G,G;A(J)(G),I;Y	I,a2;C	G,48a;V$4,I,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	48a,G;a2:A	g,(J)(G);K$12,H,G;D	G,G;A(J)(G),I;Y	I,a3;C	G,48a;V$4,I,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	48a,G;a3:A	g,(J)(G);K$16,H,G;D	G,G;A(J)(G),I;Y	I,a4;C	G,48a;V$4,I,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J;C	48a,G;a4:A	g,(J)(G)
W(U)

TEXT ·Fn2908(SB),$336-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$80,J,L;D	L,L;f(I)(L),L;C$16,O;V	L,O,G;Y	G,a0
A	J,l1+12(FP)
C	I,320a;K	L,J,I;K$64,I,H;C	G,J;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l0+8(FP),H
A	l1+12(FP),J
C	320a,I;a0:K$64,J,F;D	F,F;f(I)(F),F;C	F,G;K$16,J,L;D	L,L;l	F,(I)(L);D	J,F;f(I)(F),O;AN	G,O,G;K$32,J,O;D	O,O;l	G,(I)(O);K$65,J,G;D	G,G;f(I)(G),G;C	G,Z;K$17,J,d;D	d,d;l	G,(I)(d);K$1,J,G;D	G,G;f(I)(G),c;AN	Z,c,Z;K$33,J,c;D	c,c;l	Z,(I)(c);K$66,J,Z;D	Z,Z;f(I)(Z),Z;C	Z,R;K$18,J,P;D	P,P;l	Z,(I)(P);K$2,J,Z;D	Z,Z;f(I)(Z),T;AN	R,T,R;K$34,J,T;D	T,T;l	R,(I)(T);K$67,J,R;D	R,R;f(I)(R),R;C	R,k;K$19,J,t;D	t,t;l	R,(I)(t);K$3,J,R;D	R,R;f(I)(R),AT;AN	k,AT,k;K$35,J,AT;D	AT,AT;l	k,(I)(AT);K$68,J,k;D	k,k;f(I)(k),k;C	k,AO;K$20,J,Ad;D	Ad,Ad;l	k,(I)(Ad);K$4,J,k;D	k,k;f(I)(k),Am;AN	AO,Am,AO;K$36,J,Am;D	Am,Am;l	AO,(I)(Am);K$69,J,AO;D	AO,AO;f(I)(AO),AO;C	AO,Af;K$21,J,R21;D	R21,R21;l	AO,(I)(R21);K$5,J,AO;D	AO,AO;f(I)(AO),Aj;AN	Af,Aj,Af;K$37,J,Aj;D	Aj,Aj;l	Af,(I)(Aj);K$70,J,Af;D	Af,Af;f(I)(Af),Af;C	Af,AR;K$22,J,R24;D	R24,R24;l	Af,(I)(R24);K$6,J,Af;D	Af,Af;f(I)(Af),Aq;AN	AR,Aq,AR;K$38,J,Aq;D	Aq,Aq;C	Aq,312a;l	AR,(I)(Aq);K$71,J,AR;D	AR,AR;f(I)(AR),AR;C	AR,q;K$23,J,U;D	U,U;C	U,304a;l	AR,(I)(U);K$7,J,AR;D	AR,AR;C	AR,296a;f(I)(AR),H;AN	q,H,H;K$39,J,q;D	q,q;C	q,288a;l	H,(I)(q);K$72,J,H;D	H,H;f(I)(H),H;C	H,q;K$24,J,AR;D	AR,AR;C	AR,280a;l	H,(I)(AR);K$8,J,H;D	H,H;C	H,272a;f(I)(H),H;AN	q,H,H;K$40,J,q;D	q,q;C	q,264a;l	H,(I)(q);K$73,J,H;D	H,H;f(I)(H),H;C	H,q;K$25,J,AR;D	AR,AR;C	AR,256a;l	H,(I)(AR);K$9,J,H;D	H,H;C	H,248a;f(I)(H),H;AN	q,H,H;K$41,J,q;D	q,q;C	q,240a;l	H,(I)(q);K$74,J,H;D	H,H;f(I)(H),H;C	H,q;K$26,J,AR;D	AR,AR;C	AR,232a;l	H,(I)(AR);K$10,J,H;D	H,H;C	H,224a;f(I)(H),H;AN	q,H,H;K$42,J,q;D	q,q;C	q,216a;l	H,(I)(q);K$75,J,H;D	H,H;f(I)(H),H;C	H,q;K$27,J,AR;D	AR,AR;C	AR,208a;l	H,(I)(AR);K$11,J,H;D	H,H;C	H,200a;f(I)(H),H;AN	q,H,H;K$43,J,q;D	q,q;C	q,192a;l	H,(I)(q);K$76,J,H;D	H,H;f(I)(H),H;C	H,q;K$28,J,AR;D	AR,AR;C	AR,184a;l	H,(I)(AR);K$12,J,H;D	H,H;C	H,176a;f(I)(H),H;AN	q,H,H;K$44,J,q;D	q,q;C	q,168a;l	H,(I)(q);K$77,J,H;D	H,H;f(I)(H),H;C	H,q;K$29,J,AR;D	AR,AR;C	AR,160a;l	H,(I)(AR);K$13,J,H;D	H,H;C	H,152a;f(I)(H),H;AN	q,H,H;K$45,J,q;D	q,q;C	q,144a;l	H,(I)(q);K$78,J,H;D	H,H;f(I)(H),H;C	H,q;K$30,J,AR;D	AR,AR;C	AR,136a;l	H,(I)(AR);K$14,J,H;D	H,H;C	H,128a;f(I)(H),H;AN	q,H,H;K$46,J,q;D	q,q;C	q,120a;l	H,(I)(q);K$79,J,H;D	H,H;f(I)(H),H;C	H,q;K$31,J,AR;D	AR,AR;C	AR,112a;l	H,(I)(AR);K$15,J,H;D	H,H;C	H,104a;f(I)(H),H;AN	q,H,H;K$47,J,q;D	q,q;C	q,96a;l	H,(I)(q);C	g,H;A	g,76a;X	a2;a1:K	AR,H,H;K$1,AR,AR;C	312a,Aq;C	96a,q;C	304a,U;A	AR,76a;C	112a,AR;a2:v$255,H,H;A	g,72a;X	a4;a3:K$3,q,AR;C	312a,Aq;C	96a,q;C	304a,U;A	AR,72a;C	112a,AR;a4:A	72a,q;K	q,J,AR;C	·_consts+160(SB),U;K	U,H,H;D	H,H;f(I)(H),H;D	AR,U;f(I)(U),Aq;AN	H,Aq,H;l	H,(I)(U);K$1,AR,Aq;v$255,H,H;C	·_consts+160(SB),U;K	H,U,H;D	H,H;f(I)(H),H;D	Aq,Aq;f(I)(Aq),U;AN	H,U,H;l	H,(I)(Aq);K$2,AR,AR;v$255,H,H;C	·_consts+160(SB),Aq;K	H,Aq,H;D	H,H;f(I)(H),H;D	AR,AR;f(I)(AR),Aq;AN	H,Aq,H;l	H,(I)(AR);v$255,H,H;S$45,q;n	a3;A	76a,AR;S$17,AR;n	a1;C	Af,88a;K$63,J,H;D	H,H;C	H,80a;f(I)(H),AR;C	g,Aq;X	a6;a5:K$2,Aq,Aq;C	88a,Af;C	H,AR;C	80a,H;a6:K	Aq,J,q;K$48,q,U;D	U,U;f(I)(U),H;K$64,q,Af;D	Af,Af;f(I)(Af),Af;v$255,AR,AR;AN	Af,AR,Af;C	·_consts+160(SB),AR;K	Af,AR,Af;D	Af,Af;f(I)(Af),Af;AN	H,Af,H;l	H,(I)(U);K$49,q,Af;D	Af,Af;f(I)(Af),AR;K$65,q,q;D	q,q;f(I)(q),q;AN	H,q,H;v$255,H,H;C	·_consts+160(SB),q;K	H,q,H;D	H,H;f(I)(H),H;AN	AR,H,H;l	H,(I)(Af);S$14,Aq;n	a5;K$48,J,H;D	H,H;f(I)(H),H;l	H,(I)(L);f(I)(F),L;AN	H,L,H;l	H,(I)(O);K$49,J,H;D	H,H;f(I)(H),H;l	H,(I)(d);f(I)(G),G;AN	H,G,H;l	H,(I)(c);K$50,J,H;D	H,H;f(I)(H),H;l	H,(I)(P);f(I)(Z),G;AN	H,G,H;l	H,(I)(T);K$51,J,H;D	H,H;f(I)(H),H;l	H,(I)(t);f(I)(R),G;AN	H,G,H;l	H,(I)(AT);K$52,J,H;D	H,H;f(I)(H),H;l	H,(I)(Ad);f(I)(k),G;AN	H,G,H;l	H,(I)(Am);K$53,J,H;D	H,H;f(I)(H),H;l	H,(I)(R21);f(I)(AO),G;AN	H,G,H;l	H,(I)(Aj);K$54,J,H;D	H,H;f(I)(H),H;l	H,(I)(R24);C	88a,G;f(I)(G),G;AN	H,G,H;C	312a,G;l	H,(I)(G);K$55,J,H;D	H,H;f(I)(H),H;C	304a,G;l	H,(I)(G);C	296a,G;f(I)(G),G;AN	H,G,H;C	288a,G;l	H,(I)(G);K$56,J,H;D	H,H;f(I)(H),H;C	280a,G;l	H,(I)(G);C	272a,G;f(I)(G),L;AN	H,L,H;C	264a,L;l	H,(I)(L);K$57,J,H;D	H,H;f(I)(H),H;C	256a,L;l	H,(I)(L);C	248a,L;f(I)(L),L;AN	H,L,H;C	240a,L;l	H,(I)(L);K$58,J,H;D	H,H;f(I)(H),H;C	232a,L;l	H,(I)(L);C	224a,L;f(I)(L),L;AN	H,L,H;C	216a,L;l	H,(I)(L);K$59,J,H;D	H,H;f(I)(H),H;C	208a,L;l	H,(I)(L);C	200a,L;f(I)(L),L;AN	H,L,H;C	192a,L;l	H,(I)(L);K$60,J,H;D	H,H;f(I)(H),H;C	184a,L;l	H,(I)(L);C	176a,L;f(I)(L),L;AN	H,L,H;C	168a,L;l	H,(I)(L);K$61,J,H;D	H,H;f(I)(H),H;C	160a,L;l	H,(I)(L);C	152a,L;f(I)(L),L;AN	H,L,H;C	144a,L;l	H,(I)(L);K$62,J,H;D	H,H;f(I)(H),H;C	136a,L;l	H,(I)(L);C	128a,L;f(I)(L),L;AN	H,L,H;C	120a,L;l	H,(I)(L);C	80a,H;f(I)(H),L;C	112a,O;l	L,(I)(O);C	104a,O;f(I)(O),O;AN	L,O,L;C	96a,O;l	L,(I)(O);C	g,L;C	g,O;X	a8;a7:K	O,L,L;K$1,O,O;a8:v$255,L,L;C	g,Z;X	aa;a9:K$3,Z,Z;aa:K	Z,J,d;C	·_consts+160(SB),c;K	c,L,L;D	L,L;f(I)(L),L;D	d,c;f(I)(c),R;AN	L,R,L;l	L,(I)(c);K$1,d,c;v$255,L,L;C	·_consts+160(SB),R;K	L,R,L;D	L,L;f(I)(L),L;D	c,c;f(I)(c),R;AN	L,R,L;l	L,(I)(c);K$2,d,d;v$255,L,L;C	·_consts+160(SB),c;K	L,c,L;D	L,L;f(I)(L),L;D	d,d;f(I)(d),c;AN	L,c,L;l	L,(I)(d);v$255,L,L;S$45,Z;n	a9;S$17,O;n	a7;f(I)(H),H;C	g,L;X	ac;ab:K$2,L,L;ac:K	L,J,O;K$48,O,Z;D	Z,Z;f(I)(Z),d;v$255,H,H;AN	d,H,H;C	·_consts+160(SB),c;K	H,c,H;D	H,H;f(I)(H),H;AN	d,H,H;l	H,(I)(Z);K$49,O,O;C	·_consts+160(SB),Z;D	O,O;f(I)(O),d;AN	H,d,H;v$255,H,H;K	H,Z,H;D	H,H;f(I)(H),H;AN	d,H,H;l	H,(I)(O);S$14,L;n	ab;C(I)(G),H
A	l0+8(FP),J
K$8,J,G;D	G,G;C	H,(I)(G);C(I)(F),F;D	J,H;C	F,(I)(H)
W(U)

TEXT ·Fn29096(SB),$16-36
E
C m+0(FP),F
j l0+8(FP),F0
A l1+16(FP),H
A l2+20(FP),J
A l3+24(FP),G
Ay	G,F1;FSQRTD	F1,F1;j$(12.0),F2;AU	F2,F1;BMI	a0;j$(12.0),F1;a0:AU	F1,F0;BMI	a1;j	F0,F1;a1:AZ	F0,F1,F1;AZ	F0,F2,F0;Ay	H,F2;z	F1,F2,F2;AZ	F1,F0,F1;Ay	J,F3;z	F1,F3,F1;y	F1,F2,F1;Ah	F0,F1,F0;AU	F0,F0;w	a2;C	g,H;X	a5;a2:j	·gcf64_c1e0000000000000(SB),F1;AU	F1,F0;AS	a3;C$-2147483648,H;X	a5;a3:j	·gcf64_41e0000000000000(SB),F1;AU	F0,F1;AS	a4;C$2147483647,H;X	a5;a4:FCVTZSDW	F0,H;a5:C	H,F
A F,r0+32(FP)
W(U)

TEXT ·Fn29103(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+1152(SB),G;K	H,G,G;D	G,G;A(J)(G),G;Y	G,a0;V$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
a0:C	·_consts+1152(SB),G;K	H,G,G;D	G,G;A	g,(J)(G);C	·_consts+1160(SB),G;K	H,G,G;D	G,G;A(J)(G),G;Y	G,a1;V$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
a1:C	·_consts+1160(SB),G;K	H,G,G;D	G,G;A	g,(J)(G);C	·_consts+1168(SB),G;K	H,G,G;D	G,G;A(J)(G),G;Y	G,a2;V$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
a2:C	·_consts+1168(SB),G;K	H,G,G;D	G,G;A	g,(J)(G);C	·_consts+1176(SB),G;K	H,G,G;D	G,G;A(J)(G),G;Y	G,a3;V$4,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J
A	l0+8(FP),H
a3:C	·_consts+1176(SB),F;K	H,F,F;D	F,F;A	g,(J)(F)
W(U)

TEXT ·Fn29121(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;C	·_consts+1152(SB),L;K	H,L,L;D	L,L;s	·_consts+1184(SB),(O,Z);K	H,O,O;D	O,O;K	H,Z,Z;D	Z,Z;A(I)(L),L;A(I)(Z),Z;A(I)(O),O;Y	O,a0;K$7,O,O;Aw$2,O,$30,O;v$-2,O,Z;a0:C	·_consts+1200(SB),O;K	H,O,H;D	H,H;A(I)(H),H;K$36,H,H;D	H,H;A(I)(H),H;v$31,H,H;C$-1,I;AY	H,I,I;A	I,I;As	I,I;K	Z,I,I;A	I,I;ASR	H,I,I;A	J,J;ASR	H,J,J;Au	J,I,J;AY$2,J,J;K	J<<3,J,J;K	L,J,J;A	G,G;ASR	H,G,H;AY$2,H,H;K	H<<3,H,H;K	H,J,F
A F,r0+24(FP)
W(U)

TEXT ·Fn29160(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	I,64a;K$184,H,L;D	L,L;C	g,(I)(L);C	g,J;C$176,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l0+8(FP),I
K$232,I,L;D	L,L;C	64a,O;C	g,(O)(L);K$224,I,L;D	L,L;C	g,(O)(L);K$200,I,L;D	L,L;C	g,(O)(L);K$176,I,L;D	L,L;C$4607182418800017408,Z;C	Z,(O)(L);K$208,I,L;D	L,L;C	g,(O)(L);K$216,I,I;D	I,I;C	Z,(O)(I)
W(U)

TEXT ·Fn29203(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;N	J,a0;D	H,G;C	g,(F)(G);X	a1;a0:S$1,J;n	a2;a1:K$8,H,G;D	G,G;C$65536,I;C	I,(F)(G);C$65536,I;C	g,G;X	a3;a2:S$2,J;n	a4;K$12,H,G;D	G,G;K$8,H,I;D	I,I;A(F)(G),G;A(F)(I),I;a3:K$20,H,L;D	L,L;A	I,(F)(L);K$16,H,I;D	I,I;C	g,L;V	G,L,G;A	G,(F)(I);a4:K$32,H,H;D	H,H;l	J,(F)(H)
W(U)

TEXT ·Fn29205(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;C	·_consts+1208(SB),L;S$5,H;C$65536,O;u	EQ,O,g,Z;S$2,H;u	EQ,O,Z,O;V	O,J,J;A	J,J;A	O,O;S$1,H;AG	GT,H;K	H<<2,L,H;D	H,H;A(I)(H),H;v$31,H,H;ASR	H,J,J;K	J,G,J;AM$4096,J;C$-4096,G;u	LE,G,J,J;S$4096,J;C$4096,G;u	GE,G,J,J;AY	H,J,H;A	H,H;K	O,H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn29244(SB),$16-40
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C l3+24(FP),I
l(F),AD;Y	G,a0;j	·gcf64_3fe999999999999a(SB),F1;X	a4;a0:C	32(F),F;D	H,G;f(F)(G),G;S$8,G;AA	a1;C$64,G;X	a2;a1:C$72,G;a2:N	J,a3;C$64,G;a3:K	G,H,J;D	J,J;j(F)(J),F1;K$32,H,H;D	H,H;C(F)(H),F;Ar	I,F2;Ar	F,F3;Ah	F3,F2,F2;z	F2,F1,F1;j	·gcf64_3fe999999999999a(SB),F2;AU	F1,F2;BMI	a4;j	·gcf64_3fe999999999999a(SB),F1;a4:j	F1,F0
j F0,r0+32(FP)
W(U)

TEXT ·Fn29250(SB),$112-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0;C	32(F),J;K$40,H,G;D	G,G;A(J)(G),I;Y	I,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,88a;C	g,I;C	g,L;X	a3;a0:
W(U)
a1:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);X	a0;a2:K$1,I,I;K$176,L,L;a3:D	H,O;A(J)(O),O;A(J)(G),Z;S	O,I;AJ	a7;K	Z,L,O;Y	O,a2;A	O,84a;A	L,76a;A	I,80a;K$80,O,Z;D	Z,Z;A(J)(Z),Z;Y	Z,a4;K$76,O,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn26114(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	88a,G;A	80a,I;A	76a,L;A	84a,O;a4:K$68,O,Z;D	Z,Z;A(J)(Z),Z;Y	Z,a5;C	Z,H;C F,8a;A H,16a;M ·gcasmFwdFn26177(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	88a,G;A	80a,I;A	76a,L;A	84a,O;a5:K$72,O,Z;D	Z,Z;A(J)(Z),J;Y	J,a6;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn26180(SB)
C	m+0(FP),F
A	84a,O;a6:C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn26182(SB)
C	m+0(FP),F
C	32(F),J;C	J,96a;A	84a,H;C	g,J;C$148,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
C	m+0(FP),F
A	l0+8(FP),H
C	88a,G;A	80a,I;A	76a,L;C	96a,J;X	a2;a7:C	Z,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),H
X	a1

TEXT ·Fn29252(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	H,a1;C	32(F),F;K	G<<4,H,G;K$8,G,I;D	I,I;A(F)(I),I;Y	I,a1;N	J,a0;K$16,G,J;D	J,J;A(F)(J),J;S	I,J;n	a1;a0:K$8,G,J;K$12,G,G;D	G,G;A(F)(G),I;K$1,I,L;D	H,H;A(F)(H),H;D	J,J;S	L,H;u	LE,H,g,H;V	H,I,H;K$1,H,H;A	H,(F)(G);A(F)(J),H;V$1,H,H;A	H,(F)(J);a1:
W(U)

TEXT ·Fn29259(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;D	J,G;A(F)(G),G;K$2,H,I;D	I,I;AP(F)(I),L;K$4,J,O;D	O,O;A(F)(O),O;K$8,J,Z;D	Z,Z;D	H,H;K$12,J,J;D	J,J;S	O,L;u	LT,L,O,O;S	G,L;u	LT,G,O,G;AP	G,(F)(I);A(F)(Z),G;AP(F)(H),I;A(F)(J),J;S	J,I;u	LT,I,J,J;S	G,I;u	LT,G,J,J;AP	J,(F)(H)
W(U)

TEXT ·Fn29263(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;A	80(F),Z;V$16,Z,d;A	d,80(F);D	H,d;AQ(O)(d),d;D	J,c;AQ(O)(c),c;V	c,d,d;V$4,Z,c;D	c,c;AP	d,(O)(c);K$2,H,H;D	H,H;AQ(O)(H),H;K$2,J,J;D	J,J;AQ(O)(J),J;V	J,H,H;V$2,Z,J;D	J,J;AP	H,(O)(J);V$4,Z,H;D	I,d;A(O)(d),d;D	H,H;AP(O)(H),H;K	H<<2,d,d;D	d,d;A(O)(d),d;Y	H,a0;C$8,H;X	a1;a0:C	g,H;a1:AP(O)(J),J;K	G,H,H;K$4,I,G;D	G,G;A(O)(G),G;K	J<<2,G,G;D	G,G;A(O)(G),G;S$0,J;AG	NE,J;K	J<<2,H,H;D	H,H;A(O)(H),H;A	Z,80(F);K	H,d,H;K	G,H,H;Au	L,H,H;K$64,H,H;Aw$7,H,$25,F
A F,r0+32(FP)
W(U)

TEXT ·Fn29360(SB),$48-40
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
A l6+32(FP),Z
A l7+36(FP),d
C	32(F),c;C	·_consts+1216(SB),R;K	I,R,I;D	I,I;f(c)(I),I;V$1,I,P;Aa	Z,P;n	a0;K	O,R,O;D	O,O;f(c)(O),O;v	d,P,R;K	O,R,O;S	O,I;AW	a0;D	G,I;A(c)(I),I;K$8,G,O;D	O,O;A(c)(O),O;K$284,H,R;D	R,R;A(c)(R),c;s	56(F),(R,P);V	I,Z,I;A	I,I;A	L,L;v$31,L,L;V	O,d,O;A	O,O;ASR	L,I,I;ASR	L,O,G;r	P,c;AA	a3;K	c<<4,R,L;s(L),(L,q);C	Ty16(SB),H;r	H,L;n	a2
C	F,m+0(FP)
C(q),L;C	J,H;C	I,J;M(L)
C	m+0(FP),I
A	40(I),I;N	I,a1;a0:
W(U)
a1:
W(U)
a2:C	L,F;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AE$0

TEXT ·Fn29394(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
C	32(F),O;C	·_consts+1216(SB),Z;K	L,Z,Z;D	Z,Z;f(O)(Z),Z;Y	Z,a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	I,l3+20(FP)
A	L,l4+24(FP)
C	O,64a;C	·_consts+1040(SB),L;K	H,L,L;D	L,L;A(O)(L),L;C	·_consts+1224(SB),d;K	I<<1,d,I;D	I,I;f(O)(I),J;K	G,L,H;C	Z,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	l3+20(FP),I
A	l4+24(FP),L
C	64a,O;a0:C	·_consts+1232(SB),Z;K	L,Z,L;D	L,L;f(O)(L),G;Y	G,a1;C	·_consts+1240(SB),L;K	I<<1,L,I;D	I,I;f(O)(I),I;v$31,J,L;K	H,L,L;C$4220,O;K	L,O,H;C	I,J;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);a1:
W(U)

TEXT ·Fn29420(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	J,J;A(I)(J),J;AY$8,G,L;V	G<<4,L,L;K$204,H,H;D	H,H;K	L,J,J;A(I)(H),H;AK$31,G,a0;K$4,H,H;D	H,H;A(I)(H),H;S	J,H;AS	a1;C	g,J;X	a1;a0:D	H,H;A(I)(H),H;S	J,H;Ak	a1;C	g,J;a1:C	J,F
A F,r0+24(FP)
W(U)

TEXT ·Fn29446(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;S$0,J;u	GT,J,g,J;C	g,F;X	a1;a0:K$56,H,H;K$1,F,F;a1:S	J,F;w	a2;D	H,L;A(I)(L),L;S	L,G;Av	a0;K$4,H,L;D	L,L;A(I)(L),L;S	L,G;AW	a0;X	a3;a2:C$-1,F;a3:
A F,r0+24(FP)
W(U)

TEXT ·Fn29525(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	H,F;C$4,H;Y H,gcasmdivs44;AM$1,H;w gcasmdivs44;At H,F,F;B gcasmdivd44;gcasmdivs44:Q(F,H),8a;M Hp283(SB);A 16a,F;gcasmdivd44:C$256,J
A	l0+8(FP),G
V	G,J,J;C	g,I;V	G,I,L
A	l2+16(FP),O
S	J,O;u	LT,O,J,J;S	G,O;u	LT,G,J,J
A	l1+12(FP),G
V	G,J,J;A	J,O;AN	O->31,J,Z;V	O->31,Z,O;K	F,O,O;v	L,O,L;V	L,I,I;S$0,J;u	LT,I,L,J;K	J,G,J;S$1,J;C$1,G;u	LE,G,J,F
A F,r0+24(FP)
W(U)

TEXT ·Fn29548(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;s	·_consts+1248(SB),(I,L);K	J,I,I;D	I,I;f(G)(I),I;K	J,L,L;D	L,L;f(G)(L),L;S	I,L;u	HI,I,L,I;v$255,I,I;S$7,I;AG	HI,L;S$2,H;AG	NE,H;v	H,L,H;n	a0;S$8,I;Ag	a0;C	·_consts+1264(SB),I;K	J<<4,I,J;D	J,J;A(G)(J),J;S$0,J;AG	GT,H;a0:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn29604(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;C	I,64a;K$320,J,L;D	L,L;A	G,(I)(L);C	·_consts+1272(SB),L;K	H,L,L;D	L,L;f(I)(L),L;K$360,J,O;D	O,O;l	L,(I)(O);C	·_consts+1280(SB),L;K	H,L,L;D	L,L;A(I)(L),L;D	L,L;A(I)(L),I;C	J,H;C	I,J;C$160,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);C	·_consts+1280(SB),I
A	l0+8(FP),L
K	L,I,I;D	I,I;C	64a,O;A(O)(I),I;D	I,I;A(O)(I),I;K$16,I,Z;D	Z,Z;l(O)(Z),Z;K$17,I,I;D	I,I;l(O)(I),I;S$0,I;Ac	a0;S$5,Z;AG	LT,F;S$5,I;AG	HS,H;Aa	H,F;n	a1;C	g,F;X	a3;a0:
A	l1+12(FP),F
K$160,F,H;K$184,F,J;D	J,J;K$176,F,G;D	G,G;K$168,F,I;D	I,I;D	H,H;K$192,F,d;D	d,d;K$236,F,c;D	c,c;K$200,F,R;D	R,R;K$204,F,P;D	P,P;K$212,F,T;D	T,T;K$220,F,k;D	k,k;K$228,F,F;D	F,F;l	Z,Z;v$255,Z,Z;K	Z<<5,L,t;C$11376,AT;K	t,AT,AT;C$11400,AO;K	t,AO,AO;D	AO,AO;C(O)(AO),AO;C$11392,Ad;K	t,Ad,Ad;D	Ad,Ad;C$11384,Am;K	Am,t,t;D	t,t;D	AT,AT;K	Z<<3,L,Am;C$12304,Af;K	Am,Af,Am;D	Am,Am;K	Z<<1,L,Af;C$12600,R21;K	R21,Af,Af;D	Af,Af;K	Z,L,Z;C$12536,R21;K	Z,R21,Z;D	Z,Z;C	AO,(O)(J);C(O)(Ad),J;C	J,(O)(G);C(O)(t),J;C	J,(O)(I);C(O)(AT),J;C	J,(O)(H);C(O)(Am),H;C	H,(O)(d);AQ(O)(Af),H;AP	H,(O)(c);f(O)(Z),H;l	H,(O)(R);C	·_consts+1296(SB),H;K	L,H,H;D	H,H;C(O)(H),H;C	H,(O)(P);C	·_consts+1304(SB),H;K	L,H,H;D	H,H;C(O)(H),H;C	H,(O)(T);C	·_consts+1312(SB),H;K	L,H,H;D	H,H;C(O)(H),H;C	H,(O)(k);C	·_consts+1320(SB),H;K	L,H,H;D	H,H;C(O)(H),H;C	H,(O)(F)
W(U)
a1:K	I<<2,Z,F;V$13,F,Z;X	a0;a2:K$1,F,F;a3:S$9,F;w	a1;C	·_consts+1288(SB),H;K	F,H,H;D	H,H;f(O)(H),H;v$255,Z,J;S	J,H;n	a2;C	·_consts+1328(SB),H;K	F,H,H;D	H,H;f(O)(H),H;v$255,I,J;S	J,H;n	a2;K$20,F,Z;X	a0

TEXT ·Fn29645(SB),$160-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
l(F),AD;Y	G,aj;C	32(F),G;D	I,I;A(G)(I),Z;N	Z,ai;K$24,J,Z;D	Z,Z;s	·_consts+1336(SB),(d,c);K	L,d,d;D	d,d;K	L,c,c;D	c,c;A	80(F),R;V$16,R,P;C(G)(Z),Z;f(G)(d),d;f(G)(c),c;A	P,80(F);C	·_consts+1352(SB),T;K	H,T,T;D	T,T;A(G)(T),T;K$140,T,T;D	T,T;f(G)(T),T;AC$3,T,a0;C	·_consts+1360(SB),T;K	H,T,T;D	T,T;A(G)(T),T;V$5,T,T;X	a1;a0:C$3,T;a1:K$8,J,k;Az	Z,a2;D	k,H;C	g,(G)(H);D	J,H;A	g,(G)(H);X	ah;a2:
A	H,l0+8(FP)
A	J,l1+12(FP)
A	L,l4+24(FP)
A	O,l5+28(FP)
C	I,144a;C	Z,128a;A	k,100a;A	R,108a;Au	c,d,d;K$68,H,c;D	c,c;A(G)(c),c;K$2,c,c;D	c,c;AP(G)(c),G;A	G,G;A	T,c;v$31,c,c;ASR	c,G,G;D	d,d;Ar	d,F1;j	F1,120a;Ar	Z,F2;Ah	F1,F2,F2;S$1,G;Ac	a3;D	G,G;Ar	G,F3;z	F3,F3,F3;X	a4;a3:j$(1.0),F3;a4:
C	F,m+0(FP)
A	P,104a;D	P,H;C	H,136a;j	F2,112a;Ah	F3,F2,F0;C F,8a;j F0,16a;M ·gcasmFwdFn37884(SB);j 24a,F0
C	m+0(FP),F
A	l4+24(FP),H
j	F0,F1;A	104a,J;j	112a,F0;C F,8a;A H,16a;AV(F0,F1),24a;A J,40a;M ·gcasmFwdFn29535(SB)
C	m+0(FP),H
C	32(H),J;C	136a,G;j(J)(G),F1;j	120a,F2;z	F2,F1,F1;AU$(0.0),F1;BPL	a5;j	g,F1;a5:j$(0.5),F0;y	F1,F0,F1;AU	F1,F1;w	a6;C	g,F;X	a9;a6:j	·gcf64_c1e0000000000000(SB),F3;AU	F3,F1;AS	a7;C$-2147483648,F;X	a9;a7:j	·gcf64_41e0000000000000(SB),F3;AU	F1,F3;AS	a8;C$2147483647,F;X	a9;a8:FCVTZSDW	F1,F;a9:N	F,aa;C	128a,F;AY$4,F,F;A	108a,G;C	F,I;C	g,L;X	ag;aa:A	108a,G;V$8,G,I;D	I,I;j(J)(I),F1;j	112a,F3;z	F1,F3,F1;z	F2,F1,F1;AU$(0.0),F1;BPL	ab;j	g,F1;ab:y	F0,F1,F0;AU	F0,F0;w	ac;C	g,I;X	af;ac:j	·gcf64_c3e0000000000000(SB),F1;AU	F1,F0;AS	ad;C$-9223372036854775808,I;X	af;ad:j	·gcf64_43e0000000000000(SB),F1;AU	F0,F1;AS	ae;C$9223372036854775807,I;X	af;ae:FCVTZSD	F0,I;af:C	·_consts+1368(SB),L
A	l0+8(FP),O
K	O,L,L;D	L,L;A(J)(L),L;SMULL	F,L,L;K$256,L,L;ASR$9,L,L;K	I<<7,L,L;C	128a,O;AY$4,O,Z;r	O<<11,L;u	LT,I,Z,I;u	LT,F,g,L;ag:A	100a,F;D	F,F;C	I,(J)(F)
A	l1+12(FP),F
D	F,I;A	L,(J)(I);C	144a,I
A	l5+28(FP),O
C	G,R;C	J,G;C	F,J;C	H,F;ah:A	R,80(F);A(G)(I),F;Y	F,aj;ai:D	J,F;A	g,(G)(F);K$8,J,F;D	F,F;Al$4,O,$28,H;C	H,(G)(F);aj:
W(U)

TEXT ·Fn29681(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,I;A(G)(I),I;K	J<<2,I,J;s	·_consts+1376(SB),(L,O);K	L,J,J;D	J,J;A(G)(J),J;K	J<<2,I,L;K	O,L,L;D	L,L;A(G)(L),L;C	·_consts+1392(SB),O;K	H,O,O;D	O,O;A(G)(O),O;S	L,O;n	a0;s	·_consts+1400(SB),(L,O);K	L,H,H;D	H,H;A(G)(H),H;K	I,J,J;K	O,J,J;D	J,J;f(G)(J),J;S	H,J;AG	LT,H;X	a1;a0:C	g,H;a1:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn29862(SB),$16-32
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
l(F),AD;S$0,I;Ac	a0;C	32(F),F;C	g,Z;X	a2;a0:
W(U)
a1:K	Z,L,Z;V$1,I,I;K$4,O,O;a2:K	Z,G,d;D	d,d;f(F)(d),d;K	Z,H,c;D	c,c;f(F)(c),c;K	Z,J,R;D	R,R;f(F)(R),R;D	O,P;Al$16,c,$8,c;AH	R<<8,c,c;AH	d,c,d;AH$-16777216,d,d;A	d,(F)(P);S$1,I;n	a1;X	a0

TEXT ·Fn29941(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;S$0,J;Ac	a0;C	32(F),F;C	H,I;X	a2;a0:
W(U)
a1:K$3,G,G;a2:D	H,L;A(F)(L),L;K$2,G,O;D	O,O;l	L,(F)(O);AI$8,L,$24,O;K$1,G,Z;D	Z,Z;l	O,(F)(Z);AI$16,L,$16,L;D	G,O;l	L,(F)(O);K$4,H,H;K	J<<2,I,L;S	H,L;AS	a1;X	a0

TEXT ·Fn29945(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;S$0,J;Ac	a0;C	32(F),F;C	H,I;X	a2;a0:
W(U)
a1:K$3,G,G;a2:D	H,L;A(F)(L),L;D	G,O;l	L,(F)(O);AI$16,L,$16,O;K$2,G,Z;D	Z,Z;l	O,(F)(Z);AI$8,L,$24,L;K$1,G,O;D	O,O;l	L,(F)(O);K$4,H,H;K	J<<2,I,L;S	H,L;AS	a1;X	a0

TEXT ·Fn30127(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;K$2216,H,G;D	G,G;C	G,64a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;C	64a,G;C	g,(J)(G)
A	l0+8(FP),G
K$2132,G,I;D	I,I;A(J)(I),L;Y	L,a0;K$2136,G,O;D	O,O;A(J)(O),O;D	L,L;A	O,(J)(L);a0:K$2140,G,L;D	L,L;A	g,(J)(L);K$2136,G,L;D	L,L;K$2128,G,O;K$2128,G,Z;D	Z,Z;A(J)(Z),d;A	d,(J)(L);A	O,(J)(I);A	g,(J)(Z);Y	d,a2;C	L,64a;X	ag;a1:
W(U)
a2:K$2156,G,I;D	I,I;A(J)(I),L;Y	L,a3;K$2160,G,O;D	O,O;A(J)(O),O;D	L,L;A	O,(J)(L);a3:K$2164,G,L;D	L,L;A	g,(J)(L);K$2160,G,L;D	L,L;K$2152,G,O;K$2152,G,Z;D	Z,Z;A(J)(Z),d;A	d,(J)(L);A	O,(J)(I);A	g,(J)(Z);Y	d,a4;C	L,64a;X	ae;a4:K$2180,G,I;D	I,I;A(J)(I),L;Y	L,a5;K$2184,G,O;D	O,O;A(J)(O),O;D	L,L;A	O,(J)(L);a5:K$2188,G,L;D	L,L;A	g,(J)(L);K$2184,G,L;D	L,L;K$2176,G,O;K$2176,G,Z;D	Z,Z;A(J)(Z),d;A	d,(J)(L);A	O,(J)(I);A	g,(J)(Z);Y	d,a6;C	L,64a;X	ac;a6:K$2204,G,I;D	I,I;A(J)(I),L;Y	L,a7;K$2208,G,O;D	O,O;A(J)(O),O;D	L,L;A	O,(J)(L);a7:K$2212,G,L;D	L,L;A	g,(J)(L);K$2208,G,L;D	L,L;K$2200,G,O;K$2200,G,Z;D	Z,Z;A(J)(Z),d;A	d,(J)(L);A	O,(J)(I);A	g,(J)(Z);Y	d,a8;C	L,64a;X	aa;a8:K$24,G,G;D	G,G;C	G,64a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;C	64a,G;C	g,(J)(G)
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);X	a1;a9:C	I,d;aa:D	d,G;A(J)(G),J;A	J,48a;C	d,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;C	64a,G;A	48a,I;A	I,(J)(G);N	I,a9
A	l0+8(FP),G
X	a8;ab:C	I,d;ac:D	d,G;A(J)(G),J;A	J,52a;C	d,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;C	64a,G;A	52a,I;A	I,(J)(G);N	I,ab
A	l0+8(FP),G
X	a6;ad:C	I,d;ae:D	d,G;A(J)(G),J;A	J,56a;C	d,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;C	64a,G;A	56a,I;A	I,(J)(G);N	I,ad
A	l0+8(FP),G
X	a4;af:C	I,d;ag:D	d,G;A(J)(G),J;A	J,60a;C	d,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;C	64a,G;A	60a,I;A	I,(J)(G);N	I,af
A	l0+8(FP),G
X	a2

TEXT ·Fn30169(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;K$16,H,G;D	G,G;C(F)(G),I;K$16,J,L;D	L,L;C(F)(L),O;C	O,(F)(G);K$8,H,G;D	G,G;C(F)(G),O;K$8,J,Z;D	Z,Z;C(F)(Z),d;C	d,(F)(G);D	H,H;C(F)(H),G;D	J,J;C(F)(J),d;C	d,(F)(H);C	G,(F)(J);C	I,(F)(L);C	O,(F)(Z)
W(U)

TEXT ·Fn30181(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0
C	F,m+0(FP)
C	32(F),J;K$8,H,G;D	G,G;C	G,64a;D	H,I;C	I,56a;A(J)(I),H;A(J)(G),J;A	J,44a;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;C	64a,G;A	g,(J)(G);C	56a,G;A	g,(J)(G);A	44a,H;N	H,a2;a0:
W(U)
a1:
C	m+0(FP),G
C	32(G),J;C	G,F;A	52a,H;a2:A	H,48a;K$8,H,G;D	G,G;D	H,I;A(J)(I),H;A(J)(G),J;A	J,52a;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	48a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);A	52a,F;N	F,a1;X	a0

TEXT ·Fn302(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$8,H,I;D	I,I;f(G)(I),I;S$8,I;n	aa;K$8,J,I;D	I,I;f(G)(I),I;S$8,I;n	aa;D	H,I;A(G)(I),I;K$20,I,L;D	L,L;A(G)(L),L;K$96,L,L;D	L,L;A(G)(L),L;D	J,O;A(G)(O),O;K$20,O,Z;D	Z,Z;A(G)(Z),Z;K$96,Z,Z;D	Z,Z;A(G)(Z),Z;S	L,Z;n	aa;V$4,O,H;D	H,H;V$4,I,J;D	J,J;f(G)(J),J;V$16,I,L;V$16,O,Z;f(G)(H),H;S$1,J;n	a4;AK$0,H,a0;C$-1,H;X	a9;a0:D	Z,H;C(G)(H),H;D	L,J;C(G)(J),J;r	H,J;Ak	a1;C$-1,H;X	a9;a1:AA	a2;C$1,H;X	a9;a2:V$8,O,H;D	H,H;A(G)(H),H;V$8,I,J;D	J,J;A(G)(J),J;S	H,J;Ak	a3;C$-1,H;X	a9;a3:AG	LO,H;X	a9;a4:AC$0,H,a5;C$1,H;X	a9;a5:D	L,H;C(G)(H),H;D	Z,J;C(G)(J),J;r	H,J;Ak	a6;C$-1,H;X	a9;a6:AA	a7;C$1,H;X	a9;a7:V$8,I,H;D	H,H;A(G)(H),H;V$8,O,J;D	J,J;A(G)(J),J;S	H,J;Ak	a8;C$-1,H;X	a9;a8:AG	LO,H;a9:C	H,F
A F,r0+16(FP)
W(U)
aa:
C	F,m+0(FP)
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13586(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Y	G,ab;C	g,F
A F,r0+16(FP)
W(U)
ab:
A F,r0+16(FP)
W(U)

TEXT ·Fn30209(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;K$52,H,G;D	G,G;A(J)(G),G;N	G,a6;X	a1;a0:
W(U)
a1:K$60,H,G;D	G,G;A(J)(G),G;N	G,a4;a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);X	a0;a3:
C	m+0(FP),I
C	32(I),J;C	I,F;A	48a,G;a4:K$8,G,I;D	I,I;A(J)(I),J;A	J,48a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);A	48a,F;N	F,a3
C	m+0(FP),F
A	l0+8(FP),H
X	a2;a5:C	H,G;a6:K$56,G,I;D	I,I;A(J)(I),J;A	J,52a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;A	52a,H;N	H,a5
A	l0+8(FP),H
X	a1

TEXT ·Fn30212(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$20,H,G;D	G,G;A(J)(G),G;Y	G,a5;K$32,H,I;D	I,I;A(J)(I),I;S$0,I;AW	a0;C	g,H;X	a4;a0:K$36,H,I;D	I,I;A(J)(I),I;S$0,I;AW	a1;C	g,H;X	a4;a1:K$52,H,H;D	H,H;A(J)(H),H;S$0,H;AG	EQ,I;S$2,G;AG	EQ,G;Aa	G,I;w	a2;C	g,H;X	a4;a2:K$8,H,G;D	G,G;A(J)(G),G;S$0,G;AW	a3;C	g,H;X	a4;a3:K$12,H,H;D	H,H;A(J)(H),H;S$0,H;AG	GT,H;a4:C	H,F
A F,r0+16(FP)
W(U)
a5:C$1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn304(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,80a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$64,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,60a;C	32(J),G;K$8,F,I;D	I,I;C	I,72a;C	g,(G)(I);D	F,I;C	I,64a;C	g,(G)(I);K$16,F,H;A	H,56a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,J;K$40,J,G;D	G,G;A	g,(H)(G);C	80a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$48,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:C	72a,G;A	g,(H)(G);C	64a,G;C	g,(H)(G);K$12,J,J;D	J,J;l	g,(H)(J);A	56a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn30537(SB),$48-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$420,H,G;D	G,G;K$84,H,L;D	L,L;A(I)(G),G;A(I)(L),L;Y	L,a2;K$460,H,L;D	L,L;A(I)(L),L;K$12,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a4;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a3
C	F,m+0(FP)
A	G,36a;C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),I;C	J,F;A	36a,G;X	a2;a1:
W(U)
a2:K$128,G,H;D	H,H;A(I)(H),J;K$1,J,J;A	J,(I)(H);A	80(F),H;K$32,H,H;A	H,80(F)
W(U)
a3:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn30610(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	I,64a;K$20,H,H;C	g,J;C$112,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l0+8(FP),F
K$116,F,I;D	I,I;C$129,L;C	64a,O;A	L,(O)(I);K$112,F,I;D	I,I;C$25655264,L;A	L,(O)(I);K$16,F,I;D	I,I;C$19565,L;A	L,(O)(I);K$12,F,I;D	I,I;C$19566,L;A	L,(O)(I);K$8,F,I;D	I,I;C$19567,L;A	L,(O)(I);K$4,F,I;D	I,I;C$19568,L;A	L,(O)(I);D	F,I;C$19569,L;A	L,(O)(I)
A F,r0+16(FP)
W(U)

TEXT ·Fn30613(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),I;V$224,G,L;A	L,80(F);D	H,O;A(I)(O),O;K$12,O,O;D	O,O;A(I)(O),I;s	56(F),(O,Z);r	Z,I;AA	a4;K	I<<4,O,I;s(I),(I,q);C	Ty6(SB),O;r	O,I;n	a3
C	F,m+0(FP)
A	G,76a;A	L,80a;C(q),I;V$208,G,J;A	J,84a;M(I)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I;A	80a,G;D	G,L;A	84a,O;A	O,(I)(L);C	·_consts+920(SB),L;A(I)(L),H;C$9742251,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37939(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:
W(U)
a2:A	76a,F;A	F,80(I)
W(U)
a3:C	I,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn30745(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a2;Y	J,a2;C	32(F),G;D	H,I;A(G)(I),G;Y	G,a2
C	F,m+0(FP)
A	J,l1+12(FP)
K$4,H,I;X	a1;a0:K$8,L,L;C	G,F
A	l1+12(FP),J
C	I,G;C	L,I;a1:A	I,68a;C	G,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;Y	F,a3;A	68a,L;K$4,L,O;D	O,O;A(I)(O),I;N	I,a0;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:A	68a,H;D	H,H;A(I)(H),F
A F,r0+16(FP)
W(U)

TEXT ·Fn30775(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a6;a0:V$32,I,I;C	32(F),L;A	I,80(F);S$0,J;Ac	a2;K$4,H,I;D	I,I;A(L)(I),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty0(SB),L;r	L,I;n	a4
C	F,m+0(FP)
A	G,l2+16(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),H
A	l2+16(FP),J
D	J,J;S$0,F;C$64,I;u	EQ,I,g,I;A	I,(H)(J);X	a3;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:C$6,H;u	NE,H,g,H;D	G,J;A	H,(L)(J);C	F,G;C	g,F;a3:A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+24(FP)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn3078(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$4,H,I;D	I,I;K$8,H,L;D	L,L;A(G)(I),I;A(G)(L),O;a0:K	O,O,O;K	I,J,Z;S	Z,O;Ak	a0
C	F,m+0(FP)
A	O,(G)(L);D	H,I;C	I,64a;A(G)(I),H;A	H,60a;C	O,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn11463(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),J;C	64a,I;A	F,(J)(I);Y	F,a1;C	g,F;X	a4;a1:C	G,F;A	60a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C$1,F;a4:
A F,r0+16(FP)
W(U)

TEXT ·Fn30780(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	J,G;C	g,I;V	G,I,L;S$0,J;u	LT,L,G,G;Az	G,a0;C$2147483647,G;X	a1;a0:AB$1,G,L;A	H,O;V	O,I,I;S$0,H;u	LT,I,O,I;K	I<<16,L,I;UDIV	G,I,G;S$0,J;a1:AG	LT,J;C	g,I;V	G,I,I;S$0,H;AG	LT,H;AN	J,H,H;S$0,H;u	NE,I,G,F
A F,r0+16(FP)
W(U)

TEXT ·Fn30820(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:V$32,G,G;C	32(F),I;A	G,80(F);Y	H,a1;K$20,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	J,G;A(I)(G),G;Y	G,a1;K$28,H,L;D	L,L;A(I)(L),H;K$8,H,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a4;K	I<<4,L,I;s(I),(I,q);C	Ty6(SB),L;r	L,I;n	a3
C	F,m+0(FP)
A	J,l1+12(FP)
C(q),I;C	G,J;M(I)
C	m+0(FP),G
A	40(G),I;N	I,a2;C	32(G),I;C	G,F
A	l1+12(FP),J
a1:D	J,H;A	g,(I)(H);A	80(F),H;K$32,H,H;A	H,80(F)
W(U)
a2:
W(U)
a3:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn3096(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;N	H,a0;C$27981276,H;a0:C	32(F),J;K$4,H,G;D	G,G;A	g,(J)(G);D	H,G;A(J)(G),H;Y	H,a3;K$4,H,I;D	I,I;f(J)(I),I;AK$6,I,a1;D	H,I;A(J)(I),L;V$1,L,O;A	O,(J)(I);S$1,L;n	a1
C	F,m+0(FP)
C	G,48a;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),J;C	48a,G;a1:A	g,(J)(G);X	a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn31027(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C$65535,G;S	G,J;n	a0;C	g,F;X	a4;a0:C	32(F),G;S$391,J;Ag	a2;V$391,J,J;K$1356,H,I;D	I,I;A(G)(I),I;S	J,I;AS	a1;C	g,F;X	a4;a1:K$1360,H,H;D	H,H;A(G)(H),H;K	J<<2,H,H;D	H,H;A(G)(H),F
A F,r0+16(FP)
W(U)
a2:K$3080,H,I;D	I,I;A(G)(I),I;N	I,a3;C	g,F;X	a4;a3:K$20,I,I;D	I,I;A(G)(I),G;s	56(F),(I,L);r	L,G;AA	a7;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),H;r	H,G;n	a6
C	F,m+0(FP)
C(q),G;C	J,H;M(G)
C	m+0(FP),J
A	40(J),J;N	J,a5;a4:
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);AE$0

TEXT ·Fn31062(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$600,H,G;D	G,G;A(I)(G),G;N	G,a1;C	F,G;C$11,F;X	a3;a1:D	G,G;A(I)(G),G;N	G,a2;C	F,G;C$11,F;X	a3;a2:s	56(F),(I,L);r	L,G;AA	a6;K	G<<4,I,G;s(G),(G,q);C	Ty0(SB),I;r	I,G;n	a5
C	F,m+0(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a4;a3:A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)
a5:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn31076(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$760,H,H;D	H,H;A(I)(H),H;Y	H,a2;K$1500,H,L;D	L,L;A(I)(L),L;C$65535,O;S	O,L;n	a0;C$6,F;X	a3;a0:K$20,H,L;D	L,L;A(I)(L),L;S	L,J;Ag	a1;C$6,F;X	a3;a1:Y	G,a2;K$1188,H,H;D	H,H;A(I)(H),H;K	J<<1,H,H;D	H,H;AQ(I)(H),H;D	G,J;A	H,(I)(J);a2:C	g,F;a3:
A F,r0+24(FP)
W(U)

TEXT ·Fn3108(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;A	80(F),O;A	O,72a;V$176,O,Z;A	Z,80(F);V$164,O,Z;D	Z,Z;C	Z,80a;A	g,(L)(Z);V$160,O,J;A	J,76a;V$164,O,I;C$157,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn35318(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a2;C	32(L),J;C	80a,G;A(J)(G),J;S$0,J;Ac	a0;C	g,F;X	a4;a0:S$0,F;AW	a1;C	g,F;X	a4;a1:C	L,F;A	76a,H;C F,8a;A H,16a;M ·gcasmFwdFn11471(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	J,L;a4:A	72a,H;A	H,80(L)
A F,r0+16(FP)
W(U)

TEXT ·Fn31213(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;V$16,L,O;A	O,80(F);V$4,L,O;D	O,O;A	J,(I)(O);C$65535,O;S	O,J;AS	a2;K$20,H,Z;D	Z,Z;f(I)(Z),Z;AC$0,Z,a1;K$16,H,J;D	J,J;A(I)(J),J;K$6,J,G;D	G,G;f(I)(G),G;K$7,J,Z;D	Z,Z;f(I)(Z),Z;AH	G<<8,Z,G;AI$1,G,$31,Z;Y	Z,a0;D	H,H;A(I)(H),H;K$524,H,d;D	d,d;A(I)(d),d;K$528,H,c;D	c,c;A(I)(c),c;V$4,L,R;D	R,R;v$65534,G,G;K	J,G,P;K	c,d,d;A(I)(R),c;K$14,J,J;K$16,P,R;C	g,P;X	a5;a0:C	g,H;X	a3;a1:
C	F,m+0(FP)
A	L,68a;V$4,L,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn31215(SB);A 32a,F;A	68a,L;C	F,H
C	m+0(FP),F
X	a3;a2:C	g,H;a3:A	L,80(F);C	H,F
A F,r0+16(FP)
W(U)
a4:K$2,J,J;K$2,R,R;a5:D	J,T;K$1,J,k;D	k,k;D	R,t;f(I)(t),t;K$1,R,AT;D	AT,AT;f(I)(AT),AT;AH	t<<8,AT,t;f(I)(T),T;f(I)(k),k;S	t,c;Ag	ae;AH	T<<8,k,T;AS	a6;C	t,c;a6:K	R,G,k;K	k,G,AT;S	T,c;AS	aa;D	k,k;K$1,AT,AO;D	AO,AO;f(I)(AO),AO;D	AT,Ad;f(I)(Ad),Ad;AH	Ad<<8,AO,AO;V$1,Z,Ad;K	AO,AT,Am;K$2,Am,Am;AQ(I)(k),k;S	O,t;AG	EQ,Af;S	O,T;AG	EQ,T;v	T,Af,T;S	Ad,P;AG	HS,Ad;v	T,Ad,T;S$0,AO;AG	NE,Ad;v	T,Ad,T;S	d,Am;AG	HI,Ad;Aa	Ad,T;w	a7;C$1,T;X	a8;a7:AI$8,k,$24,T;AH	k<<8,T,T;AP	T,T;a8:w	a9;C	g,AO;a9:Y	AO,ad;S	O,AO;n	ab;aa:K$1,P,P;S	P,Z;n	a4;C	g,H;X	a3;ab:K	AT,AO,J;V	t,c,G;K	G<<1,J,J;K$1,J,G;D	G,G;f(I)(G),G;D	J,J;f(I)(J),J;AH	J<<8,G,J;N	J,ac;C	g,H;X	a3;ac:K	J,T,J;v$65535,J,J;K$16,H,H;D	H,H;A(I)(H),H;S	J,H;u	HI,J,g,H;X	a3;ad:K	c,T,J;v$65535,J,H;X	a3;ae:C	g,H;X	a3

TEXT ·Fn31258(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),Z;A	96(F),d;V	d,Z,d;S$65536,d;AJ	a0;M Hp12(SB);X	a6;a0:C	32(F),d;V$32,Z,Z;A	Z,80(F);D	H,Z;A(d)(Z),O;K$584,O,Z;D	Z,Z;A(d)(Z),Z;K$4,Z,Z;D	Z,Z;A(d)(Z),Z;N	Z,a1;C$7,H;X	a2;a1:K$100,O,c;D	c,c;K$16,O,R;D	R,R;s	56(F),(P,T);A(d)(c),c;A(d)(R),G;r	T,Z;AA	a5;K	Z<<4,P,Z;s(Z),(Z,q);C	Ty15(SB),d;r	d,Z;n	a4
C	F,m+0(FP)
C(q),Z;C	H,J;C$19963,I;C	g,L;C	c,H;M(Z)
C	m+0(FP),Z
A	40(Z),d;N	d,a3;C	F,H;C	Z,F;a2:A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)
a4:C	Z,F;C	d,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn31263(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$28,H,G;D	G,G;A(I)(G),G;K$12,G,L;D	L,L;A(I)(L),L;K$12,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a6;K	I<<4,L,I;s(I),(I,q);C	Ty0(SB),L;r	L,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),I;C	G,H;M(I)
C	m+0(FP),G
A	40(G),I;N	I,a1;N	F,a2;C	32(G),I
A	l0+8(FP),H
K$24,H,L;D	L,L;A(I)(L),L;K$12,L,L;D	L,L;A(I)(L),I;s	56(G),(L,O);r	O,I;AA	a4;K	I<<4,L,I;s(I),(F,q);C	Ty0(SB),I;r	I,F;n	a3;C(q),I;C	G,F
A	l1+12(FP),J
M(I)
C	m+0(FP),G
A	40(G),I;Y	I,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+16(FP)
W(U)
a3:C	I,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn31282(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),L;A	96(F),O;V	O,L,O;S$65536,O;AJ	a0;M Hp12(SB);X	a6;a0:C	32(F),O;V$32,L,L;A	L,80(F);K$556,H,L;D	L,L;A(O)(L),L;s	56(F),(O,Z);r	Z,L;AA	a5;K	L<<4,O,L;s(L),(L,q);C	Ty13(SB),O;r	O,L;n	a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),L;C	J,G;C	g,I;C$1751474532,J;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a1;N	F,a3
A	l0+8(FP),I
K$160,I,G;C	L,F
A	l1+12(FP),H
C$25741088,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn30831(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	I,L;a3:A	80(L),H;K$32,H,H;A	H,80(L)
A F,r0+16(FP)
W(U)
a4:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn31292(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),L;A	96(F),O;V	O,L,O;S$65536,O;AJ	a0;M Hp12(SB);X	a6;a0:C	32(F),O;V$32,L,L;A	L,80(F);K$556,H,L;D	L,L;A(O)(L),L;s	56(F),(O,Z);r	Z,L;AA	a5;K	L<<4,O,L;s(L),(L,q);C	Ty13(SB),O;r	O,L;n	a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),L;C	J,G;C	g,I;C$1346587732,J;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a1;N	F,a3
A	l0+8(FP),I
K$620,I,G;C	L,F
A	l1+12(FP),H
C$25741712,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn30831(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	I,L;a3:A	80(L),H;K$32,H,H;A	H,80(L)
A F,r0+16(FP)
W(U)
a4:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn31293(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),L;A	96(F),O;V	O,L,O;S$65536,O;AJ	a0;M Hp12(SB);X	a6;a0:C	32(F),O;V$32,L,L;A	L,80(F);K$556,H,L;D	L,L;A(O)(L),L;s	56(F),(O,Z);r	Z,L;AA	a5;K	L<<4,O,L;s(L),(L,q);C	Ty13(SB),O;r	O,L;n	a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),L;C	J,G;C	g,I;C$1651008868,J;M(L)
C	m+0(FP),L
A	40(L),O;N	O,a1;N	F,a3
A	l0+8(FP),I
K$160,I,G;C	L,F
A	l1+12(FP),H
C$25741088,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn30831(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	I,L;a3:A	80(L),H;K$32,H,H;A	H,80(L)
A F,r0+16(FP)
W(U)
a4:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn31339(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;K$4,J,H;D	H,H;A(F)(H),J;Y	J,a0;C	g,J;X	a1;a0:
W(U)
a1:K	G,J,I;K$3,I,L;D	L,L;C$-1,O;l	O,(F)(L);K$2,I,L;D	L,L;f(F)(L),Z;D	I,I;f(F)(I),d;l	d,(F)(L);l	Z,(F)(I);K$4,J,J;A(F)(H),I;S	J,I;AS	a1;X	a0

TEXT ·Fn31406(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),O;D	G,Z;K$4,G,d;D	d,d;K$4,H,c;D	c,c;A(O)(Z),Z;A(O)(d),d;A(O)(c),R;N	R,a0
C	F,m+0(FP)
C	c,96a;D	H,c;A(O)(c),I;C	Z,O;K	O->31,Z,O;K$32768,O,O;v$-65536,O,O;Aw$16,O,$16,O;C	d,Z;K	Z->31,d,Z;K$32768,Z,Z;v$-65536,Z,Z;Aw$16,Z,$16,G;S$0,J;C$36,Z;u	NE,Z,g,Z;K	H,Z,Z;K$16,Z,H;C	O,J;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn31422(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;N	Z,a1;Y	F,a0;C	32(O),H;C	96a,J;A	F,(H)(J);a0:
W(U)
a1:
W(U)

TEXT ·Fn31497(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;K$12,H,I;D	I,I;A(G)(I),L;C$559038737,O;AM	O,L;n	a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	I,64a;K$28,H,I;D	I,I;A(G)(I),I;A	I,52a;D	H,L;C	L,56a;A(G)(L),J;C	I,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn30730(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),G;C	56a,I;A	g,(G)(I)
A	l0+8(FP),I
K$20,I,I;D	I,I;C	I,56a;A(G)(I),J;A	52a,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn30730(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),G;C	56a,I;A	g,(G)(I)
A	l0+8(FP),I
K$24,I,I;D	I,I;C	I,56a;A(G)(I),J;A	52a,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn30730(SB)
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),F;C	64a,H;A	g,(F)(H);C	56a,H;A	g,(F)(H);a0:
W(U)
a1:
W(U)

TEXT ·Fn31558(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),Z;A	96(F),d;V	d,Z,d;S$65536,d;AJ	a0;M Hp12(SB);X	a6;a0:C	32(F),d;V$32,Z,Z;A	Z,80(F);D	H,Z;A(d)(Z),O;K$488,O,Z;D	Z,Z;A(d)(Z),Z;K$4,Z,Z;D	Z,Z;A(d)(Z),Z;N	Z,a1;C$7,H;X	a2;a1:K$100,O,c;D	c,c;K$420,O,R;D	R,R;s	56(F),(P,T);A(d)(c),c;A(d)(R),G;r	T,Z;AA	a5;K	Z<<4,P,Z;s(Z),(Z,q);C	Ty15(SB),d;r	d,Z;n	a4
C	F,m+0(FP)
C(q),Z;C	H,J;C$20220,I;C	g,L;C	c,H;M(Z)
C	m+0(FP),Z
A	40(Z),d;N	d,a3;C	F,H;C	Z,F;a2:A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)
a4:C	Z,F;C	d,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn3157(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,80a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$64,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,68a;C	32(J),G;K$8,F,I;D	I,I;C	I,72a;C	g,(G)(I);D	F,I;C	g,(G)(I);K$16,F,H;A	H,64a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	68a,J;K$40,J,G;D	G,G;A	g,(H)(G);C	80a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$48,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:S$0,J;C$27981276,G;u	NE,J,G,J;D	J,J;C	g,(H)(J);C	72a,J;A	g,(H)(J);A	64a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn31590(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,H;A(G)(H),H;v$2147483647,H,I;D	J,J;A(G)(J),J;v$2147483647,J,G;S	I,G;n	a1;S	H,J;AA	a0;C$1,F
A F,r0+16(FP)
W(U)
a0:CSETM	HI,F
A F,r0+16(FP)
W(U)
a1:AA	a2;C$1,F
A F,r0+16(FP)
W(U)
a2:C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn31627(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;K$12,H,L;D	L,L;A(I)(L),L;D	L,O;C$1,Z;A	Z,(I)(O);K$8,H,Z;D	Z,Z;A	g,(I)(Z);A(I)(O),O;D	H,Z;K$4,H,d;D	d,d;S$0,O;AG	NE,O;A	O,(I)(Z);A(I)(d),I;V	O,I,I;S$0,I;Ac	a0;AY$2,I,G;Y	G,a0;K	O<<2,L,H;C	g,J;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);a0:
W(U)

TEXT ·Fn31664(SB),$48-12
E
C m+0(FP),F
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:C	32(F),I;V$32,G,G;A	G,80(F);C	·_consts+1416(SB),G;A(I)(G),H;Y	H,a2;D	H,G;A(I)(G),G;K$4,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a5;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),I;r	I,G;n	a4
C	F,m+0(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),I;C	·_consts+1416(SB),H;A	g,(I)(H);X	a3;a1:C	g,F
A F,r0+8(FP)
W(U)
a2:C	F,J;a3:C	·_consts+1424(SB),H;A	g,(I)(H);A	80(J),H;K$32,H,H;A	H,80(J);C$1,F
A F,r0+8(FP)
W(U)
a4:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn31672(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	G,G;A(I)(G),L;S$0,L;AW	a1;D	H,L;A(I)(L),H;Y	H,a0;D	H,O;A(I)(O),O;K$4,O,O;D	O,O;A(I)(O),I;s	56(F),(O,Z);r	Z,I;AA	a7;K	I<<4,O,I;s(I),(I,q);C	Ty2(SB),O;r	O,I;n	a6
A	J,l1+12(FP)
C	G,48a;C	L,40a;C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),I
A	l1+12(FP),J
C	48a,G;C	40a,L;a0:A	J,(I)(L);N	J,a3;C$7,F;A	F,(I)(G)
W(U)
a1:Y	J,a3;D	J,G;A(I)(G),G;K$4,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a5;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),H;r	H,G;n	a4;C(q),G;C	J,H;M(G)
C	m+0(FP),J
A	40(J),J;Y	J,a3;a2:
W(U)
a3:
W(U)
a4:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:C	I,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);AE$0

TEXT ·Fn31737(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	G,G;A(I)(G),G;S$0,G;Ac	a0;C	g,J;X	a4;a0:K$123,H,G;D	G,G;l(I)(G),G;Y	G,a1;K$102,H,L;D	L,L;l(I)(L),L;S$0,L;u	GT,L,g,L;S	G,L;Av	a2;a1:K$102,H,G;D	G,G;l(I)(G),G;S$0,G;Ac	a4;C$12,F;X	a3;a2:C$96,F;a3:K	H,F,H;D	H,H;A(I)(H),H;C	H,J;a4:C	J,F
A F,r0+24(FP)
W(U)

TEXT ·Fn31789(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C	J,G;C$22,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn31686(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;C	32(I),L
A	l1+12(FP),J
D	J,O;A(L)(O),L;S$0,L;Ac	a0;C	g,F;X	a4;a0:Y	F,a2;C	O,64a;C	I,F
A	l0+8(FP),H
C	J,G;C$2,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn31686(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;C	32(I),H;C	64a,J;A(H)(J),J;S$0,J;Ac	a1;C	g,F;X	a4;a1:C	·_consts+1432(SB),J;K	F<<2,J,J;D	J,J;A(H)(J),F
A F,r0+16(FP)
W(U)
a2:C	I,F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn31720(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Y	G,a4;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:
A F,r0+16(FP)
W(U)

TEXT ·Fn31878(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$112,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0;Y	F,a2;A	F,60a;C	32(J),G;K$8,F,I;D	I,I;l	g,(G)(I);D	F,I;C	I,64a;C$25837944,L;A	L,(G)(I)
A	l0+8(FP),I
K$4,I,L;D	L,L;A(G)(L),L;K$4,F,O;D	O,O;A	L,(G)(O);K$12,F,H;K$12,I,G;C	J,F;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn34402(SB);A 24a,F
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;C	64a,I;C$25837528,L;A	L,(G)(I);A	60a,G;K$48,G,H
A	l0+8(FP),G
K$48,G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Y	G,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:A	60a,F;a2:
A F,r0+16(FP)
W(U)

TEXT ·Fn31947(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),O;A	80(F),Z;A	Z,76a;V$16,Z,d;A	d,80(F);K$112,H,d;D	d,d;A(O)(d),d;Y	d,a0;V$4,Z,c;D	c,c;C	c,80a;A	g,(O)(c);K$752,d,H;V$4,Z,L;C	g,G;C	J,I;C	g,J;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn32451(SB)
C	m+0(FP),F
A	40(F),O;N	O,a1;C	32(F),J;C	80a,G;A(J)(G),J;S$0,J;Ac	a3
A	l1+12(FP),J
a0:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn35503(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	J,F;a3:A	76a,H;A	H,80(F)
A	l1+12(FP),F
A F,r0+16(FP)
W(U)

TEXT ·Fn31949(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),O;A	80(F),Z;A	Z,76a;V$16,Z,d;A	d,80(F);K$112,H,d;D	d,d;A(O)(d),d;Y	d,a0;V$4,Z,c;D	c,c;C	c,80a;A	g,(O)(c);K$752,d,H;V$4,Z,L;C$1,G;C	J,I;C	g,J;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn32451(SB)
C	m+0(FP),F
A	40(F),O;N	O,a1;C	32(F),J;C	80a,G;A(J)(G),J;S$0,J;Ac	a3
A	l1+12(FP),J
a0:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn35503(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	J,F;a3:A	76a,H;A	H,80(F)
A	l1+12(FP),F
A F,r0+16(FP)
W(U)

TEXT ·Fn32083(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;A	80(F),I;V$16,I,L;A	L,80(F);K$124,J,L;D	L,L;A(G)(L),L;K$4,J,O;D	O,O;A(G)(O),O;D	J,Z;f(G)(Z),Z;K$4,J,d;V$4,I,c;D	c,c;K$128,J,J;D	J,J;K$4,H,R;D	R,R;D	H,P;V$4,I,T;D	T,T;S$0,Z;u	NE,O,d,O;K	L<<1,O,L;A	L,(G)(c);A(G)(J),J;C$8,L;AP	L,(G)(R);C$26254004,L;A	L,(G)(P);A(G)(T),L;N	L,a0;C$2,H;AP	H,(G)(R);X	a7;a0:AM$1,J;Av	a1;AG	EQ,O;AC$0,O,a2;a1:C$1,J;AP	J,(G)(R);K$12,H,H;D	H,H;C	g,(G)(H);X	a7;a2:w	a3;C$8,O;X	a4;a3:
C	F,m+0(FP)
A	H,l0+8(FP)
A	I,64a;C	c,80a;C	R,72a;A	L,68a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn35766(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;C	72a,I;AQ(G)(I),L
A	l0+8(FP),H
C	80a,c;C	I,R;C	L,O;A	64a,I;A	68a,L;C	F,Z;C	J,F;C	Z,J;a4:S$1023,J;AW	a5;v$31,O,O;AH	J<<5,O,O;X	a6;a5:K$8,H,Z;D	Z,Z;A	J,(G)(Z);AH$-32,O,O;a6:K$16,H,Z;D	Z,Z;A	L,(G)(Z);AP	O,(G)(R);K$12,H,H;D	H,H;A	J,(G)(H);a7:A(G)(c),H;V$8,I,J;D	J,J;A	H,(G)(J);A	I,80(F)
W(U)

TEXT ·Fn32091(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a4;a0:C	32(F),L;V$32,I,I;A	I,80(F);K$4,H,I;K$128,H,O;D	O,O;K$8,H,Z;D	Z,Z;A(L)(Z),Z;D	I,I;f(L)(I),I;K$8,H,d;K$132,H,c;D	c,c;D	J,R;A(L)(R),R;K$20,R,R;D	R,R;A(L)(R),R;s	56(F),(P,T);A(L)(O),O;A(L)(c),G;S$0,I;u	NE,Z,d,I;r	T,R;AA	a3;K	R<<4,P,L;s(L),(L,q);C	Ty7(SB),H;r	H,L;n	a2
C	F,m+0(FP)
A	J,l1+12(FP)
C(q),L;K	O<<1,I,I;C	J,H;C	I,J;M(L)
C	m+0(FP),I
A	40(I),L;Y	L,a1;C	g,F
A F,r0+24(FP)
W(U)
a1:A	80(I),H;K$32,H,H;A	H,80(I)
A	l1+12(FP),F
A F,r0+24(FP)
W(U)
a2:C	L,F;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:AE$0;X	a4

TEXT ·Fn32112(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn33573(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0
A	l0+8(FP),H
A	l1+12(FP),G
A	l2+16(FP),I
C	F,L;C	J,F;C	L,J;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn31666(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;Y	O,a1;a0:C	g,F
A F,r0+24(FP)
W(U)
a1:A	F,84a;C	32(L),J;K$248,F,G;D	G,G;C$1,I;AP	I,(J)(G);K$240,F,G;D	G,G;C$6794640561433,I;C	I,(J)(G);K$232,F,G;D	G,G;C$-4420782155791597568,I;C	I,(J)(G);D	F,G;C$25842684,I;A	I,(J)(G);A	80(L),J;A	J,76a;V$16,J,H;A	H,80a;A	H,80(L);C	L,F;C F,8a;A H,16a;M ·gcasmFwdFn37732(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;C	G,112a;A	80a,I;D	I,I;C(G)(I),I;C	I,88a;A	76a,I;V$8,I,L;D	L,L;C(G)(L),F;A	I,80(J);C$1000,H;CBZ H,gcasmdivs288;CMN$1,H;w gcasmdivs288;SDIV H,F,F;B gcasmdivd288;gcasmdivs288:STP(F,H),8a;M ·gcasmH285(SB);C 24a,F;gcasmdivd288:
A	l2+16(FP),J
D	J,J;C	112a,G;A(G)(J),I;C	88a,L;C$1000,O;MADD	L,F,O,L;S$0,I;AW	a8;Ar	L,F0;j	·gcf64_43846a3eddf8cd80(SB),F1;AU	F0,F1;BPL	a3;A	84a,F;K$140,F,I;D	I,I;f(G)(I),I;AC$4,I,a2;j	·gcf64_43846a3eddf8cd80(SB),F0;X	a7;a2:C$1,H;A	H,(G)(J);X	a9;a3:j	·gcf64_c384763b62073280(SB),F1;AU	F1,F0;BPL	a5;A	84a,F;K$140,F,I;D	I,I;f(G)(I),I;AC$4,I,a4;j	·gcf64_c384763b62073280(SB),F0;X	a7;a4:C$1,H;A	H,(G)(J);X	a9;a5:j	F0,96a;C	J,104a
C	m+0(FP),F
C F,8a;j F0,16a;M ·gcasmFwdFn34592(SB);A 24a,F
C	m+0(FP),H
C	32(H),J;Y	F,a6;C	104a,H;C$1,G;A	G,(J)(H);A	84a,F;X	a9;a6:A	84a,L;K$140,L,O;D	O,O;f(J)(O),I;C	L,F;C	J,G;j	96a,F0;a7:C	G,112a;K$128,F,L;D	L,L;j	F0,(G)(L);v$240,I,I;C$9,L;AH	L,I,I;K$140,F,L;D	L,L;l	I,(G)(L);K$4,F,H
C	m+0(FP),F
C	g,J;C$120,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);A	84a,F;K$124,F,I;D	I,I;C$2,L;C	112a,O;l	L,(O)(I);X	a9;a8:A	84a,F;a9:
A F,r0+24(FP)
W(U)

TEXT ·Fn32253(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25849108,L;A	L,(I)(G);K$4,H,G;D	G,G;A(I)(G),L;Y	L,a2;D	L,O;A(I)(O),O;K$4,O,O;D	O,O;A(I)(O),I;s	56(F),(O,Z);r	Z,I;AA	a4;K	I<<4,O,I;s(I),(I,q);C	Ty2(SB),O;r	O,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(q),J;C	L,H;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),I;C	J,F
A	l0+8(FP),H
C	32a,G;X	a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:A	g,(I)(G);A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
W(U)
a3:C	I,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn32308(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25852212,L;A	L,(I)(G);K$104,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4;C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a1:K$8,H,H;C F,8a;A H,16a;M ·gcasmFwdFn32044(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:A	80(J),H;K$32,H,H;A	H,80(J)
A	l0+8(FP),F
A F,r0+16(FP)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn32323(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;K$248,H,O;D	O,O;A(L)(O),O;Y	O,a0;K$24,O,O;D	O,O;A(L)(O),O;N	O,a1;a0:K$192,H,O;D	O,O;A(L)(O),O;N	O,a2;a1:
A	J,l1+12(FP)
C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn35503(SB)
C	m+0(FP),J
A	40(J),J;N	J,a3
A	l1+12(FP),F
A F,r0+16(FP)
W(U)
a2:K$128,H,O;D	O,O;A(L)(O),O;K$124,H,Z;D	Z,Z;AP(L)(Z),L;AI$5,L,$27,Z;K$120,H,d;S$0,L;u	LT,O,Z,I;C	J,H;C	d,J;C	g,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn35560(SB);A 32a,F
C	m+0(FP),L
A	40(L),L;Y	L,a4;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:
A F,r0+16(FP)
W(U)

TEXT ·Fn32348(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25852604,L;A	L,(I)(G);K$112,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4
A	H,l0+8(FP)
C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn35751(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:
W(U)
a3:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn32371(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C	32(F),F;D	H,G;A	g,(F)(G);CBZ	J,a0;K$4,H,H;C	g,I;X	a2;a0:
W(U)
a1:K$4,H,H;a2:D	H,L;v$268435455,J,O;A	O,(F)(L);K$1,I,I;AB$28,J,J;Az	J,a1;AP	I,(F)(G);X	a0

TEXT ·Fn32397(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$16,H,G;D	G,G;l	g,(J)(G);K$36,H,G;D	G,G;C	g,(J)(G);K$56,H,G;D	G,G;f(J)(G),I;S$1,I;n	a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,48a;K$48,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),J;C	48a,F;l	g,(J)(F)
A	l0+8(FP),H
a0:K$44,H,F;D	F,F;A	g,(J)(F);K$32,H,F;D	F,F;A	g,(J)(F);K$24,H,F;D	F,F;C	g,(J)(F);K$17,H,F;D	F,F;l	g,(J)(F);K$8,H,F;D	F,F;C	g,(J)(F);K$48,H,F;D	F,F;C	g,(J)(F)
W(U)
a1:
W(U)

TEXT ·Fn32552(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;A	80(F),O;A	O,84a;V$16,O,Z;A	Z,80(F);V$4,O,Z;D	Z,Z;A	g,(L)(Z);V$8,O,Z;D	Z,Z;C$25895776,d;A	d,(L)(Z);A	80(F),Z;A	Z,80a;V$48,Z,J;A	J,76a;A	J,80(F);K$12,H,d;D	d,d;A(L)(d),c;K$8,H,R;D	R,R;AP(L)(R),P;AI$5,P,$27,T;V$4,O,I;A	I,64a;S$0,P;u	LT,c,T,c;N	c,a0;C	g,G;X	ad;a0:C	d,96a;C	R,88a;K$4,H,G;A	G,72a;C	g,c;C	g,P;C	g,T;C	g,k;X	a2;a1:
A	l0+8(FP),H
A	76a,J;A	72a,G;A	84a,O;C	Z,P;C	R,T;C	d,k;A	80a,Z;C	96a,d;C	88a,R;a2:AK$31,c,ac;Y	c,a5;N	P,a3;A(L)(d),t;AP(L)(R),AT;AI$5,AT,$27,AO;S$0,AT;u	LT,t,AO,t;S	t,c;Av	a6;X	a7;a3:S$2,P;n	a6;A(L)(d),t;AP(L)(R),AT;AI$5,AT,$27,AO;S$0,AT;u	LT,t,AO,t;S	t,c;AA	a6;V$1,t,t;S	t,c;n	a6;K$20,H,t;D	t,t;A(L)(t),t;AC$1,AT,a4;K$10,H,t;a4:K	c<<1,t,t;D	t,t;AQ(L)(t),t;S$39,t;n	a6;X	a8;a5:A(L)(d),t;AP(L)(R),AT;AI$5,AT,$27,AO;S$0,AT;u	LT,t,AO,t;S$0,t;Ac	ab;a6:V$28,Z,O;D	O,O;A	k,(L)(O);V$20,Z,O;D	O,O;V$32,Z,d;D	d,d;A	c,(L)(d);A	T,(L)(O);D	J,O;V$24,Z,c;D	c,c;A	P,(L)(c);C(L)(d),d;C	d,(L)(O);C(L)(c),O;V$40,Z,d;D	d,d;C	O,(L)(d);V$16,Z,H;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn32357(SB)
C	m+0(FP),F
C	32(F),L;A	64a,I;D	I,O;A(L)(O),O;S$0,O;AW	aa;A	80a,O;V$8,O,Z;D	Z,Z;V$12,O,d;D	d,d;V$16,O,c;D	c,c;V$4,O,R;D	R,R;A(L)(R),R;A(L)(Z),Z;A(L)(d),d;A(L)(c),c;AM$2,R;n	a1;X	a9;a7:C	g,G;X	ad;a8:C	g,G;X	ad;a9:
A	l0+8(FP),H
A	76a,J;A	84a,O;A	80a,Z;C$1,G;X	ad;aa:
A	l0+8(FP),H
A	76a,J;A	84a,O;A	80a,Z;C	g,G;X	ad;ab:C	g,G;X	ad;ac:C	g,G;ad:A	Z,80(F);N	G,af;A	J,80(F);K$76,H,d;D	d,d;A(L)(d),c;K$72,H,R;D	R,R;AP(L)(R),P;AI$5,P,$27,T;S$0,P;u	LT,c,T,c;N	c,ae;C	g,H;X	at;ae:C	d,96a;C	R,88a;K$68,H,G;A	G,68a;C	g,c;C	g,P;C	g,T;C	g,k;X	ai;af:C$1,H;ag:A	O,80(F);C	H,F
A F,r0+16(FP)
W(U)
ah:
A	l0+8(FP),H
A	76a,J;A	68a,G;A	84a,O;C	Z,P;C	R,T;C	d,k;A	80a,Z;C	96a,d;C	88a,R;ai:AK$31,c,as;Y	c,al;N	P,aj;A(L)(d),t;AP(L)(R),AT;AI$5,AT,$27,AO;S$0,AT;u	LT,t,AO,t;S	t,c;Av	am;X	an;aj:S$2,P;n	am;A(L)(d),t;AP(L)(R),AT;AI$5,AT,$27,AO;S$0,AT;u	LT,t,AO,t;S	t,c;AA	am;V$1,t,t;S	t,c;n	am;K$84,H,t;D	t,t;A(L)(t),t;AC$1,AT,ak;K$74,H,t;ak:K	c<<1,t,t;D	t,t;AQ(L)(t),t;S$39,t;n	am;X	ao;al:A(L)(d),t;AP(L)(R),AT;AI$5,AT,$27,AO;S$0,AT;u	LT,t,AO,t;S$0,t;Ac	ar;am:V$28,Z,O;D	O,O;A	k,(L)(O);V$20,Z,O;D	O,O;V$32,Z,d;D	d,d;A	c,(L)(d);A	T,(L)(O);D	J,O;V$24,Z,c;D	c,c;A	P,(L)(c);C(L)(d),d;C	d,(L)(O);C(L)(c),O;V$40,Z,d;D	d,d;C	O,(L)(d);V$16,Z,H;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn32357(SB)
C	m+0(FP),F
C	32(F),L;A	64a,I;D	I,O;A(L)(O),O;S$0,O;AW	aq;A	80a,O;V$8,O,Z;D	Z,Z;V$12,O,d;D	d,d;V$16,O,c;D	c,c;V$4,O,R;D	R,R;A(L)(R),R;A(L)(Z),Z;A(L)(d),d;A(L)(c),c;AM$2,R;n	ah;X	ap;an:C	g,H;X	at;ao:C	g,H;X	at;ap:C	O,Z;C$1,H;A	84a,O;X	at;aq:A	84a,O;A	80a,Z;C	g,H;X	at;ar:C	g,H;X	at;as:C	g,H;at:A	Z,80(F);X	ag

TEXT ·Fn32593(SB),$64-12
E
C m+0(FP),F
C	32(F),J;C	·_consts+1440(SB),G;A(J)(G),H;Y	H,a0;C F,8a;A H,16a;M ·gcasmFwdFn35414(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J;a0:C	·_consts+1440(SB),G;A	g,(J)(G);C	·_consts+1448(SB),G;A(J)(G),H;Y	H,a1;C F,8a;A H,16a;M ·gcasmFwdFn35414(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),J;a1:C	·_consts+1456(SB),H;A	g,(J)(H);C	·_consts+1448(SB),H;A	g,(J)(H);C$1,F
A F,r0+8(FP)
W(U)
a2:C	g,F
A F,r0+8(FP)
W(U)

TEXT ·Fn32625(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25858052,L;A	L,(I)(G);K$4,H,G;D	G,G;A(I)(G),L;Y	L,a2;D	L,O;A(I)(O),O;K$4,O,O;D	O,O;A(I)(O),I;s	56(F),(O,Z);r	Z,I;AA	a4;K	I<<4,O,I;s(I),(I,q);C	Ty2(SB),O;r	O,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,32a;C(q),J;C	L,H;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),I;C	J,F
A	l0+8(FP),H
C	32a,G;X	a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:A	g,(I)(G);A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
W(U)
a3:C	I,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn3267(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	J,a0;C	32(F),G;C	J,F;X	a3;a0:A	J,H;a1:C	H,F
C F,r0+16(FP)
W(U)
a2:V$1,J,J;a3:D	H,I;l(G)(I),I;AK$31,I,a7;K$1,H,H;S$13,I;n	a4;D	H,I;f(G)(I),I;S$10,I;w	a5;a4:S$1,J;n	a2;X	a6;a5:C$-1,H;X	a1;a6:C	F,J;X	a0;a7:C$-1,H;X	a1

TEXT ·Fn32861(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25864048,I;A	I,(J)(G);K$376,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),J
K$312,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
K$240,G,I;D	I,I;C$25864188,L;A	L,(J)(I);K$244,G,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),J
K$68,J,H;C F,8a;A H,16a;M ·gcasmFwdFn32844(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),J
K$4,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:
A	l0+8(FP),F
A F,r0+16(FP)
W(U)

TEXT ·Fn32862(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25864048,I;A	I,(J)(G);K$376,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),J
K$312,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J
A	l0+8(FP),G
K$240,G,I;D	I,I;C$25864188,L;A	L,(J)(I);K$244,G,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),J
K$68,J,H;C F,8a;A H,16a;M ·gcasmFwdFn32844(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),J
K$4,J,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a0
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a1;a0:
W(U)
a1:
W(U)

TEXT ·Fn32894(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$4,J,L;D	L,L;f(I)(L),L;N	L,a4
C	F,m+0(FP)
A	80(F),L;A	L,76a;V$16,L,O;A	O,80(F);K$4,H,Z;D	Z,Z;A(I)(Z),Z;V$32,L,d;A	d,80(F);K$12,J,d;D	d,d;C	g,c;V	Z,c,Z;A(I)(d),R;Y	R,a1
A	H,l0+8(FP)
A	J,l1+12(FP)
A	O,84a;A	Z,80a;C	d,96a;K$8,J,L;D	L,L;C	L,88a;A(I)(L),H;K$8,J,G;C	Z,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn34595(SB);A 32a,F;A	F,72a
C	m+0(FP),F
C	32(F),I
A	l1+12(FP),L
K$32,L,O;D	O,O;A(I)(O),H;K$32,L,G;A	80a,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn34595(SB);A 32a,F;A	72a,I;AH	F,I,I
C	m+0(FP),F
C	32(F),L;Aa$255,I;w	a0
A	l0+8(FP),H
A	l1+12(FP),J
A	84a,O;C	g,c;C	L,I;A	76a,L;X	a1;a0:C	88a,I;A(L)(I),H;C	96a,I;A(L)(I),J;A	76a,I;V$20,I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn34595(SB);A 32a,F
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),J
A	76a,L;A	84a,O;C	g,c;a1:A	O,80(F);K$8,H,O;D	O,O;A(I)(O),O;Y	O,a2;V$4,L,Z;D	Z,Z;A	c,(I)(Z);V$4,L,G;C	J,H;C	O,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn32406(SB)
C	m+0(FP),I
A	40(I),L;N	L,a3;C	I,F;A	76a,L;a2:A	L,80(F);X	a4;a3:
W(U)
a4:
W(U)

TEXT ·Fn32924(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;V	G,J,G;S$65536,G;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;V$32,J,J;A	J,80(F);D	H,J;C$25866456,I;A	I,(G)(J);C F,8a;A H,16a;M ·gcasmFwdFn32925(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),G
A	l0+8(FP),H
K$100,H,I;D	I,I;A(G)(I),I;Y	I,a1;D	I,L;A(G)(L),L;K$4,L,L;D	L,L;A(G)(L),G;s	56(F),(L,O);r	O,G;AA	a5;K	G<<4,L,G;s(G),(G,q);C	Ty2(SB),L;r	L,G;n	a4;C(q),J;C	I,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn33564(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:A	80(J),H;K$32,H,H;A	H,80(J)
A F,r0+16(FP)
W(U)
a4:C	G,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn32934(SB),$128-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;V	G,J,G;S$65536,G;AJ	a0;M Hp12(SB);X	a4;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,96a;C	32(F),G;V$16,J,I;A	I,80(F);V$4,J,J;D	J,J;A	g,(G)(J);A	80(F),J;A	J,92a;V$16,J,H;A	H,100a;A	H,80(F);C F,8a;A H,16a;M ·gcasmFwdFn37732(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;C	G,112a;A	100a,I;D	I,I;C(G)(I),I;C	I,104a;A	92a,I;V$8,I,L;D	L,L;C(G)(L),F;A	I,80(J);C$1000,H;CBZ H,gcasmdivs164;CMN$1,H;w gcasmdivs164;SDIV H,F,F;B gcasmdivd164;gcasmdivs164:STP(F,H),8a;M ·gcasmH285(SB);C 24a,F;gcasmdivd164:
A	l0+8(FP),H
D	H,J;C	112a,G;A(G)(J),J;K$24,J,J;D	J,J;A(G)(J),J
C	m+0(FP),G
s	56(G),(I,L);C	104a,O;C$1000,Z;MADD	O,F,Z,O;r	L,J;AA	a3;K	J<<4,I,Z;s(Z),(F,q);C	Ty17(SB),Z;r	Z,F;n	a2;C(q),Z;A	96a,d;V$8,d,c;V$12,d,I;V$4,d,L;Ar	O,F0;C	G,F;C	g,J;C	c,G;M(Z)
C	m+0(FP),O
A	40(O),Z;Y	Z,a1;C	g,F
A F,r0+16(FP)
W(U)
a1:C	32(O),H;A	96a,J;V$8,J,G;D	G,G;A(H)(G),F;A	J,80(O)
A F,r0+16(FP)
W(U)
a2:C	Z,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);a4:X	a4

TEXT ·Fn32973(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
Y	H,a0;v$1,J,G;D	H,H;S$0,G;C$1,G;u	NE,H,G,I;AI$1,J,$31,J;N	J,a2;X	a1;a0:C	g,F
C F,r0+16(FP)
W(U)
a1:C	I,F
C F,r0+16(FP)
W(U)
a2:AL	H,H,H;v$1,J,L;S$0,L;u	NE,H,G,L;AL	I,L,I;AI$1,J,$15,J;N	J,a2;X	a1

TEXT ·Fn32976(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25867676,L;A	L,(I)(G);K$12,H,G;D	G,G;A(I)(G),L;Y	L,a1;D	L,O;A(I)(O),O;K$4,O,O;D	O,O;A(I)(O),I;s	56(F),(O,Z);r	Z,I;AA	a5;K	I<<4,O,I;s(I),(I,q);C	Ty2(SB),O;r	O,I;n	a4
A	H,l0+8(FP)
C	G,48a;C(q),J;C	L,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),I
A	l0+8(FP),H
C	48a,G;a1:A	g,(I)(G);C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:
W(U)
a3:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a4:C	I,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn32990(SB),$112-40
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
A l3+28(FP),I
A l4+32(FP),L
A l5+36(FP),O
C	32(F),Z;D	O,d;A(Z)(d),d;S$0,d;AW	a3
C	F,m+0(FP)
K$24,H,d;D	d,d;A(Z)(d),c;Y	c,a0;D	H,c;A(Z)(c),c;K$32,c,c;D	c,c;A(Z)(c),Z;s	56(F),(c,R);r	R,Z;AA	a5;K	Z<<4,c,Z;s(Z),(Z,q);C	Ty18(SB),c;r	c,Z;n	a4
A	H,l0+8(FP)
A	G,l2+24(FP)
A	I,l3+28(FP)
A	L,l4+32(FP)
A	O,l5+36(FP)
C	d,96a;C(q),G;M(G)
C	m+0(FP),G
C	32(G),I;C	96a,L;A(I)(L),H
A	l0+8(FP),L
K$4,L,L;D	L,L;A(I)(L),I
A	l3+28(FP),L
K	L,I,I;C	F,J
A	l4+32(FP),L
A	l5+36(FP),O
C	G,F
A	l2+24(FP),G
C F,8a;A H,16a;C J,24a;Q(G,I),32a;Q(L,O),40a;M ·gcasmFwdFn33079(SB)
C	m+0(FP),G
A	40(G),G;N	G,a1;X	a3;a0:C F,8a;A H,16a;C J,24a;Q(G,I),32a;Q(L,O),40a;M ·gcasmFwdFn32982(SB)
C	m+0(FP),Z
A	40(Z),Z;Y	Z,a2;a1:
W(U)
a2:
W(U)
a3:
W(U)
a4:C	Z,F;C	c,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AE$0

TEXT ·Fn32991(SB),$112-40
E
C m+0(FP),F
A l0+8(FP),H
j l1+16(FP),F0
A l2+24(FP),J
A l3+28(FP),G
A l4+32(FP),I
A l5+36(FP),L
C	32(F),O;D	L,Z;A(O)(Z),Z;S$0,Z;AW	a3
C	F,m+0(FP)
K$24,H,Z;D	Z,Z;A(O)(Z),d;Y	d,a0;D	H,d;A(O)(d),d;K$36,d,d;D	d,d;A(O)(d),O;s	56(F),(d,c);r	c,O;AA	a5;K	O<<4,d,O;s(O),(O,q);C	Ty19(SB),d;r	d,O;n	a4
A	H,l0+8(FP)
A	J,l2+24(FP)
A	G,l3+28(FP)
A	I,l4+32(FP)
A	L,l5+36(FP)
C	Z,96a;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),O;C	96a,Z;A(O)(Z),H
A	l0+8(FP),Z
K$4,Z,Z;D	Z,Z;A(O)(Z),O
A	l3+28(FP),Z
K	Z,O,G
A	l2+24(FP),J
A	l4+32(FP),I
A	l5+36(FP),L
C F,8a;A H,16a;j F0,24a;Q(J,G),32a;Q(I,L),40a;M ·gcasmFwdFn33080(SB)
C	m+0(FP),O
A	40(O),O;N	O,a1;X	a3;a0:C F,8a;A H,16a;j F0,24a;Q(J,G),32a;Q(I,L),40a;M ·gcasmFwdFn32983(SB)
C	m+0(FP),O
A	40(O),O;Y	O,a2;a1:
W(U)
a2:
W(U)
a3:
W(U)
a4:C	O,F;C	d,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AE$0

TEXT ·Fn33045(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;v$192,J,G;S$192,G;n	a0;v$15,J,G;C	32(F),I;S$10,G;w	a2;S$11,G;w	a1;S$13,G;n	a0;C$-1,J;a0:C	J,F
A F,r0+16(FP)
W(U)
a1:K$4,H,H;D	H,H;A(I)(H),H;D	H,H;A(I)(H),F
A F,r0+16(FP)
W(U)
a2:K$4,H,H;D	H,H;A(I)(H),H;AI$11,J,$21,J;v$2097148,J,J;K	J,H,H;D	H,H;A(I)(H),F
A F,r0+16(FP)
W(U)

TEXT ·Fn33117(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;A	80(F),L;A	L,64a;V$16,L,O;A	O,80(F);K$4,J,O;D	O,O;A(I)(O),J;N	J,a4;V$4,L,J;D	J,J;C$25874288,G;A	G,(I)(J);K$4,H,G;D	G,G;C$8,O;AP	O,(I)(G);D	H,O;C$26254004,Z;A	Z,(I)(O);V$4,L,O;D	O,O;A(I)(O),O;N	O,a0;C$2,H;AP	H,(I)(G);X	a3;a0:
A	H,l0+8(FP)
C	J,80a;C	G,72a;A	O,68a;C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn35766(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;C	72a,I;AQ(G)(I),L;S$1023,F;AW	a1;v$31,L,H;AH	F<<5,H,H
A	l0+8(FP),O
X	a2;a1:
A	l0+8(FP),O
K$8,O,Z;D	Z,Z;A	F,(G)(Z);AH$-32,L,H;a2:K$16,O,L;D	L,L;A	68a,Z;A	Z,(G)(L);AP	H,(G)(I);K$12,O,H;D	H,H;K$1,F,F;A	F,(G)(H);C	J,F;C	80a,J;A	64a,L;C	G,I;a3:A(I)(J),H;V$8,L,J;D	J,J;A	H,(I)(J);X	a5;a4:C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn33116(SB)
C	m+0(FP),I
A	40(I),L;N	L,a6;C	I,F;A	64a,L;a5:A	L,80(F)
W(U)
a6:
W(U)

TEXT ·Fn33154(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),F;D	I,I;A(F)(I),L;S$0,L;AW	a2;K$16,H,H;D	H,H;A(F)(H),L;v$-113,L,L;S$4,J;Ag	a1;AM$1,J;w	a0;C$1,H;A	H,(F)(I);X	a2;a0:v$112,G,J;AH	L,J,J;A	J,(F)(H)
W(U)
a1:AH	J<<4,L,J;A	J,(F)(H)
W(U)
a2:
W(U)

TEXT ·Fn33211(SB),$16-24
E
C m+0(FP),F
A l0+8(FP),H
v$255,H,J;S$191,J;Ak	a1;v$15,H,J;v$4294967040,H,H;S$1,J;n	a0;AY$32,H,J;C$83887360,G;AH	G,J,H;a0:C	H,F
C F,r0+16(FP)
W(U)
a1:AY$16,H,G;Al$8,J,$24,J;v$4278190080,G,G;v$4294901760,H,H;AH	H<<32,G,H;AH	J,H,F
C F,r0+16(FP)
W(U)

TEXT ·Fn33340(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25880268,L;A	L,(I)(G);K$112,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4
A	H,l0+8(FP)
C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn35751(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:
W(U)
a3:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn33461(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;S$1,G;n	a0;C$152,G;C$148,I;X	a2;a0:S$2,G;n	a1;C$160,G;C$156,I;X	a2;a1:C$144,G;C$140,I;a2:C	32(F),L;K	H,G,G;D	G,G;A(L)(G),G;D	J,J;A	G,(L)(J);K	H,I,H;D	H,H;A(L)(H),F
A F,r0+24(FP)
W(U)

TEXT ·Fn33480(SB),$48-12
E
C m+0(FP),F
C	32(F),J;C	·_consts+1464(SB),G;A(J)(G),G;K$4,G,I;D	I,I;A(J)(I),H;Y	H,a0;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J;C	·_consts+1464(SB),I;A(J)(I),G;a0:D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn35245(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J;C	·_consts+1464(SB),G;A(J)(G),H;Y	H,a1;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),J;a1:C	·_consts+1464(SB),H;A	g,(J)(H);C$1,F
A F,r0+8(FP)
W(U)
a2:C	g,F
A F,r0+8(FP)
W(U)

TEXT ·Fn33525(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;A	80(F),G;A	G,56a;V$16,G,I;A	I,80(F);V$4,G,G;D	G,G;A	g,(J)(G);C$28248444,H;C F,8a;A H,16a;M ·gcasmFwdFn35368(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),G
A	l0+8(FP),I
K$324,I,L;D	L,L;A(G)(L),O;N	O,a2;C	L,64a;K$284,I,H;A	56a,G;V$4,G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn33608(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:C	32(G),J;C	64a,I;A	F,(J)(I);C	J,G;C	F,O
C	m+0(FP),F
a2:A	O,60a;C	·_consts+1472(SB),J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn37808(SB);A	56a,J
C	m+0(FP),G
A	J,80(G);A	60a,F
A F,r0+16(FP)
W(U)

TEXT ·Fn33544(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$4,H,I;D	I,I;A(G)(I),I;K	I,J,J;D	H,H;A(G)(H),H;K$8,H,I;D	I,I;A(G)(I),I;K$4,H,L;D	L,L;AP(G)(L),L;AI$5,L,$27,O;S$0,L;u	LT,I,O,I;S	J,I;Ak	a1;K$16,H,I;D	I,I;A(G)(I),I;AC$1,L,a0;K$6,H,I;a0:K	J<<1,I,H;D	H,H;AQ(G)(H),H;X	a2;a1:C$65535,H;a2:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn33567(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;A	80(F),I;A	I,68a;V$16,I,L;A	L,80(F);V$4,I,L;D	L,L;A	g,(G)(L);V$4,I,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn33568(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;N	F,a3;C	G,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn33569(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;Y	F,a0;C	J,G;X	a3;a0:C	J,F;C F,8a;M ·gcasmFwdFn33561(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a1;C	32(H),G;D	F,I;A(G)(I),I;K$48,I,I;D	I,I;A(G)(I),G;s	56(H),(I,L);r	L,G;AA	a5;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a4;C(q),J;C	F,G;C	H,F;C	G,H;M(J)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	J,G;a3:A	68a,H;A	H,80(G)
A F,r0+16(FP)
W(U)
a4:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);AE$0

TEXT ·Fn33631(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;D	I,I;A(L)(I),I;S$0,I;Ac	a0;C	g,F;X	a7;a0:D	G,I;A(L)(I),I;N	I,a1;C$1,F;X	a7;a1:K$10,G,G;D	G,G;f(L)(G),G;Y	G,a4;K$4,I,G;D	G,G;A(L)(G),G;S$0,G;AW	a2;C	g,G;X	a3;a2:K$12,I,G;D	G,G;A(L)(G),G;D	G,G;A(L)(G),G;a3:N	G,a5;C$1,F;X	a7;a4:C	I,G;a5:K$4,H,I;D	I,I;A(L)(I),O;S	O,J;AW	a6;C$1,F;X	a7;a6:A	J,(L)(I);K$8,H,H;D	H,H;A	G,(L)(H);C$1,F;a7:
A F,r0+24(FP)
W(U)

TEXT ·Fn33636(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,H;A(G)(H),H;D	J,J;A(G)(J),J;S	H,J;w	a5;N	H,a0;C	g,H;X	a4;a0:N	J,a1;C	g,H;X	a4;a1:D	H,I;A(G)(I),I;D	J,L;A(G)(L),L;S	I,L;w	a2;C	g,H;X	a4;a2:K$4,H,I;D	I,I;A(G)(I),I;K$4,J,L;D	L,L;A(G)(L),L;S	I,L;w	a3;C	g,H;X	a4;a3:K$8,H,H;D	H,H;f(G)(H),H;K$8,J,J;D	J,J;f(G)(J),J;S	H,J;AG	EQ,H;a4:C	H,F
A F,r0+16(FP)
W(U)
a5:C$1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn33682(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$4,G,L;D	L,L;AQ(I)(L),O;v$1,O,Z;v$30,O,O;K$4,H,d;D	d,d;S$0,Z;C$2,Z;u	NE,Z,O,O;AP	O,(I)(L);A(I)(d),L;AC$31,J,a0;C	g,L;X	a2;a0:K$4,L,O;D	O,O;A(I)(O),O;S	O,J;Av	a1;C	g,L;X	a2;a1:K$12,L,L;D	L,L;A(I)(L),L;K	J<<2,L,L;D	L,L;A(I)(L),L;a2:N	L,a3;C	g,F;X	a5;a3:K$72,L,O;D	O,O;f(I)(O),I;N	I,a4;C	g,F;X	a5;a4:
C	F,m+0(FP)
K$4,L,J;C	G,H;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn35515(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a6;C$1,F;a5:
A F,r0+24(FP)
W(U)
a6:C	g,F
A F,r0+24(FP)
W(U)

TEXT ·Fn33697(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25886576,L;A	L,(I)(G);K$120,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4
A	H,l0+8(FP)
C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn35751(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:
W(U)
a3:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn33833(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),L;V$32,I,I;A	I,80(F);K$360,H,I;D	I,I;A	g,(L)(I);K$16,H,I;D	I,I;A	g,(L)(I);K$364,H,I;D	I,I;A(L)(I),I;Y	I,a1;K$132,I,O;D	O,O;A	g,(L)(O);K$8,I,I;D	I,I;AQ(L)(I),O;v$1,O,Z;v$30,O,O;S$0,Z;C$2,Z;u	NE,Z,O,O;AP	O,(L)(I);a1:K$376,H,I;D	I,I;A(L)(I),I;K$28,I,O;D	O,O;A(L)(O),L;s	56(F),(O,Z);r	Z,L;AA	a4;K	L<<4,O,L;s(L),(L,q);C	Ty7(SB),O;r	O,L;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),L;C	I,H;C	g,G;M(L)
C	m+0(FP),I
A	40(I),L;Y	L,a2
W(U)
a2:C	32(I),F
A	l0+8(FP),H
K$380,H,J;D	J,J;A	g,(F)(J);K$384,H,H;D	H,H
A	l1+12(FP),J
A	J,(F)(H);A	80(I),F;K$32,F,F;A	F,80(I)
W(U)
a3:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn33844(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),I;A	I,64a;V$16,I,I;A	I,80(F);C	g,H;C	J,G;C$8540669,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn35679(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;A	F,68a;C	32(I),L;A	64a,O;V$4,O,Z;D	Z,Z
A	l0+8(FP),d
A	d,(L)(Z);V$8,O,Z;D	Z,Z;C$25888536,d;A	d,(L)(Z);V$8,O,G;C	F,H;C$8540675,J;C	I,F
A	l1+12(FP),I
C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn35664(SB)
C	m+0(FP),F
A	40(F),L;N	L,a0;A	68a,H;Y	H,a2;C F,8a;A H,16a;M ·gcasmFwdFn35641(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a1;a0:
W(U)
a1:C	J,F;a2:A	64a,H;A	H,80(F)
W(U)

TEXT ·Fn33933(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$472,H,G;D	G,G;f(J)(G),G;Y	G,a0;C$380,F;X	a2;a0:K$376,H,G;D	G,G;A(J)(G),G;K$392,H,I;D	I,I;A(J)(I),I;S	G,I;n	a1;C$380,F;X	a2;a1:K$380,H,L;D	L,L;A(J)(L),L;S	G,L;w	a3;C$396,F;a2:K	F,H,G;D	G,G;A(J)(G),I;a3:K$388,H,H;D	H,H;A(J)(H),H;V	H,I,H;Aw$1,H,$31,F
A F,r0+16(FP)
W(U)

TEXT ·Fn33946(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;K$380,H,G;D	G,G;A(J)(G),I;Y	I,aa;V$1,I,L;A	L,(J)(G);K$376,H,G;D	G,G;A(J)(G),G;K	I,G,I;V$1,I,I;D	I,I;l(J)(I),I;v$255,I,L;AC$31,I,a8;v$192,I,O;S$128,O;n	a6;K$380,H,H;D	H,H;A(J)(H),O;S$0,O;Ac	a6;K	G,O,G;V$1,G,Z;D	Z,Z;f(J)(Z),Z;C	Z,d;K$62,d,c;v$255,c,c;V$1,O,R;S$50,c;AS	a3;S$223,d;AS	a0;A	R,(J)(H);v$63,I,H;AH	d<<6,H,H;V$12288,H,H;X	a9;a0:S$239,d;AS	a1;AI$5,L,$27,G;v$15,Z,I;C$5,L;v	G,L,G;C$9432376,L;K	I,L,I;X	a2;a1:AI$4,L,$28,L;C$11,O;v	L,O,L;v$7,Z,G;C$26275337,O;K	L,O,I;a2:D	I,I;f(J)(I),I;D	I,I;A	G,G;v$31,G,G;AB	G,I,G;AC$0,G,a6;A	R,(J)(H);C$65533,H;X	a9;a3:S$0,R;Ac	a6;l	Z,L;AM$65,L;AW	a6;V$2,G,L;D	L,L;f(J)(L),L;C	L,c;K$32,c,R;v$255,R,R;v$63,I,I;V$2,O,P;S$20,R;AS	a5;S$239,c;AS	a4;v$15,L,G;C	·_consts+1488(SB),L;K	L,G,L;D	L,L;f(J)(L),L;D	L,L;AI$5,d,$27,O;A	O,O;v$31,O,O;AB	O,L,L;AC$0,L,a6;A	P,(J)(H);Al$6,Z,$8,H;v$4032,H,H;AH	G<<12,H,H;AH	I,H,H;X	a9;a4:D	d,G;C	·_consts+1480(SB),I;K	G>>4,I,G;D	G,G;f(J)(G),G;D	G,G;v$7,L,I;AB	I,G,G;AC$0,G,a6;A	P,(J)(H);C$65533,H;X	a9;a5:S$0,P;Ac	a6;l	L,d;AM$65,d;AW	a6;V$3,G,G;D	G,G;f(J)(G),G;C	G,d;K$16,d,d;v$255,d,d;S$4,d;AS	a6;D	c,d;C	·_consts+1480(SB),c;K	d>>4,c,d;D	d,d;f(J)(d),d;D	d,d;v$7,G,c;AB	c,d,d;AK$0,d,a7;a6:C$65533,H;X	a9;a7:V$3,O,O;A	O,(J)(H);v$7,G,J;Al$12,L,$8,G;v$258048,G,G;AH	J<<18,G,J;Al$6,Z,$8,G;v$4032,G,G;AH	G,I,G;AH	G,J,H;X	a9;a8:C	L,H;a9:C	H,F
A F,r0+16(FP)
W(U)
aa:C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn33987(SB),$64-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25890268,L;A	L,(I)(G);K$4,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4;C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),I
A	l0+8(FP),H
a1:K$8,H,J;D	J,J;A(I)(J),H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:A	80(J),H;K$32,H,H;A	H,80(J)
A	l0+8(FP),F
A F,r0+16(FP)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn33988(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25890268,L;A	L,(I)(G);K$4,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4;C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),I
A	l0+8(FP),H
a1:K$8,H,J;D	J,J;A(I)(J),H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:
W(U)
a3:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn34019(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;C$92,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0;Y	F,a2;A	F,68a;C	32(J),G;K$8,F,I;D	I,I;C$25890616,L;A	L,(G)(I);K$4,F,I;D	I,I;C$25890584,L;A	L,(G)(I);D	F,I;C$25890520,L;A	L,(G)(I);K$12,F,H
A	l0+8(FP),G
K$12,G,G;C	J,F;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:C	32(G),H
A	l0+8(FP),J
K$76,J,G;D	G,G;C(H)(G),G;A	68a,F;K$76,F,I;D	I,I;C	G,(H)(I);K$84,J,J;D	J,J;C(H)(J),J;K$84,F,G;D	G,G;C	J,(H)(G);a2:
A F,r0+16(FP)
W(U)

TEXT ·Fn34034(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$4,H,G;D	G,G;C$25890764,L;A	L,(I)(G);D	H,G;C$25890712,L;A	L,(I)(G);K$8,H,G;D	G,G;A(I)(G),G;Y	G,a2;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a4;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a3
C	F,m+0(FP)
A	H,l0+8(FP)
C(q),J;C	G,H;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	J,F
A	l0+8(FP),H
X	a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
W(U)
a3:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn34035(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25890764,L;A	L,(I)(G);V$4,H,G;D	G,L;C$25890712,O;A	O,(I)(L);K$4,H,L;D	L,L;A(I)(L),H;Y	H,a2;D	H,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a4;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a3
C	F,m+0(FP)
A	G,36a;C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	J,F;A	36a,G;X	a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:A	80(F),H;K$32,H,H;A	H,80(F);C	G,F
A F,r0+16(FP)
W(U)
a3:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn34036(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);K$4,H,G;D	G,G;C$25890764,L;A	L,(I)(G);D	H,G;C$25890712,L;A	L,(I)(G);K$8,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4
A	H,l0+8(FP)
C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:
W(U)
a3:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn34043(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a9;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$12,H,G;D	G,G;A(I)(G),G;N	G,a1;C$1,H;X	a4;a1:K$8,H,G;D	G,G;A(I)(G),H;D	H,G;A(I)(G),G;K$16,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a8;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a7
C	F,m+0(FP)
A	J,l1+12(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),G;D	F,I;A(G)(I),I;K$16,I,I;D	I,I;A(G)(I),G;s	56(J),(I,L);r	L,G;AA	a6;K	G<<4,I,G;s(G),(G,q);C	Ty0(SB),H;r	H,G;n	a5;C(q),G;C	F,H;C	J,F
A	l1+12(FP),J
M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:S$0,F;AG	NE,H;C	G,F;a4:A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
W(U)
a5:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);a9:AE$0;X	a9

TEXT ·Fn34044(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a9;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$8,H,G;D	G,G;A(I)(G),G;N	G,a1;C$1,H;X	a4;a1:K$4,H,G;D	G,G;A(I)(G),H;D	H,G;A(I)(G),G;K$16,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a8;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a7
C	F,m+0(FP)
A	J,l1+12(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),G;D	F,I;A(G)(I),I;K$16,I,I;D	I,I;A(G)(I),G;s	56(J),(I,L);r	L,G;AA	a6;K	G<<4,I,G;s(G),(G,q);C	Ty0(SB),H;r	H,G;n	a5;C(q),G;C	F,H;C	J,F
A	l1+12(FP),J
M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:S$0,F;AG	NE,H;C	G,F;a4:A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+16(FP)
W(U)
a5:C	G,F;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);a9:AE$0;X	a9

TEXT ·Fn34058(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),I;V$160,G,L;A	L,80(F);V$152,G,L;V$128,G,O;D	O,O;C	g,(I)(O);V$132,G,O;D	O,O;l	g,(I)(O);V$140,G,O;D	O,O;C$4294967321,Z;C	Z,(I)(O);V$120,G,O;D	O,O;C	g,(I)(O);V$112,G,O;D	O,O;C	g,(I)(O);V$104,G,O;D	O,O;C$4785074604081152,Z;C	Z,(I)(O);V$144,G,O;D	O,O;V$100,G,Z;A	Z,(I)(O);V$148,G,O;D	O,O;C$26253776,Z;A	Z,(I)(O);D	L,O;C$26253720,Z;A	Z,(I)(O);K$8,H,O;D	O,O;A(I)(O),H;D	H,O;A(I)(O),O;K$64,O,O;D	O,O;A(I)(O),I;s	56(F),(O,Z);r	Z,I;AA	a4;K	I<<4,O,I;s(I),(I,q);C	Ty0(SB),O;r	O,I;n	a3
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,64a;A	L,68a;C(q),G;C	L,J;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1
A	l1+12(FP),H
C	F,J;C	G,F;C F,8a;Q(H,J),16a;M ·gcasmFwdFn35434(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn35414(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:
W(U)
a2:A	64a,F;A	F,80(J)
W(U)
a3:C	I,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn34059(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),I;V$160,G,L;A	L,80(F);V$152,G,L;V$128,G,O;D	O,O;C	g,(I)(O);V$132,G,O;D	O,O;l	g,(I)(O);V$140,G,O;D	O,O;C$4294967321,Z;C	Z,(I)(O);V$120,G,O;D	O,O;C	g,(I)(O);V$112,G,O;D	O,O;C	g,(I)(O);V$104,G,O;D	O,O;C$4785074604081152,Z;C	Z,(I)(O);V$144,G,O;D	O,O;V$100,G,Z;A	Z,(I)(O);V$148,G,O;D	O,O;C$26253776,Z;A	Z,(I)(O);D	L,O;C$26253720,Z;A	Z,(I)(O);K$4,H,O;D	O,O;A(I)(O),H;D	H,O;A(I)(O),O;K$64,O,O;D	O,O;A(I)(O),I;s	56(F),(O,Z);r	Z,I;AA	a4;K	I<<4,O,I;s(I),(I,q);C	Ty0(SB),O;r	O,I;n	a3
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,64a;A	L,68a;C(q),G;C	L,J;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a1
A	l1+12(FP),H
C	F,J;C	G,F;C F,8a;Q(H,J),16a;M ·gcasmFwdFn35434(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn35414(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:
W(U)
a2:A	64a,F;A	F,80(J)
W(U)
a3:C	I,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn34146(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C$80,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0;Y	F,a3;A	F,68a;C	F,H;C	g,G;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn34166(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;A	F,64a;C	32(I),J;D	F,G;C$25893512,L;A	L,(J)(G);C	I,F;C$16,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:C	32(J),H;Y	F,a2;C	·_consts+1496(SB),J;C(H)(J),J;K$8,F,G;D	G,G;C	J,(H)(G);C	·_consts+1504(SB),J;C(H)(J),J;D	F,G;C	J,(H)(G);a2:A	64a,J;K$76,J,J;D	J,J;A	F,(H)(J);A	68a,F;a3:
A F,r0+16(FP)
W(U)

TEXT ·Fn34147(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C$80,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a0;Y	F,a3;A	F,68a;C	F,H;C	g,G;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn34166(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;A	F,64a;C	32(I),J;D	F,G;C$25893512,L;A	L,(J)(G);C	I,F;C$16,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:C	32(J),H;Y	F,a2;C	·_consts+1512(SB),J;C(H)(J),J;K$8,F,G;D	G,G;C	J,(H)(G);C	·_consts+1520(SB),J;C(H)(J),J;D	F,G;C	J,(H)(G);a2:A	64a,J;K$76,J,J;D	J,J;A	F,(H)(J);A	68a,F;a3:
A F,r0+16(FP)
W(U)

TEXT ·Fn34167(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25894384,L;A	L,(I)(G);K$68,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4;C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a1:K$4,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:A	80(J),H;K$32,H,H;A	H,80(J)
A	l0+8(FP),F
A F,r0+16(FP)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn34209(SB),$48-12
E
C m+0(FP),F
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:C	32(F),I;V$32,G,G;A	G,80(F);C	·_consts+1528(SB),G;A(I)(G),H;Y	H,a2;D	H,G;A(I)(G),G;K$4,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a5;K	G<<4,I,G;s(G),(G,q);C	Ty2(SB),I;r	I,G;n	a4
C	F,m+0(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),I;C	·_consts+1528(SB),H;A	g,(I)(H);X	a3;a1:C	g,F
A F,r0+8(FP)
W(U)
a2:C	F,J;a3:C	·_consts+1536(SB),H;A	g,(I)(H);A	80(J),H;K$32,H,H;A	H,80(J);C$1,F
A F,r0+8(FP)
W(U)
a4:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn34235(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;C$25895464,I;A	I,(J)(G);K$8,H,G;D	G,G;A(J)(G),G;Y	G,a1;K$8,G,I;D	I,I;f(J)(I),I;Y	I,a0;A	G,68a;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;A	68a,G;a0:C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C	32(F),J
A	l0+8(FP),H
a1:K$12,H,G;D	G,G;A(J)(G),G;Y	G,a2;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn33742(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3;C	32(F),J
A	l0+8(FP),H
a2:K$24,H,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),F
A	40(F),J;N	J,a3
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn34847(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;Y	J,a4;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:
A F,r0+16(FP)
W(U)

TEXT ·Fn34268(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;S	H,J;w	a0;C	32(F),L;D	G,O;A(L)(O),O;S$0,O;AW	a0
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
K$52,J,O;D	O,O;C	O,64a;A(L)(O),L;K$1,L,J;C	G,I;C	g,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn34269(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a1;Y	F,a0;C	32(L),I;C	64a,O;A(I)(O),O
A	l0+8(FP),Z
K$52,Z,d;D	d,d;A	O,(I)(d);AM$1,O;w	a0;K$1,O,G;D	Z,O;A(I)(O),H
A	l1+12(FP),O
D	O,O;A(I)(O),J;C	L,F;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);a0:
W(U)
a1:
W(U)

TEXT ·Fn34280(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:V$32,G,G;A	G,80(F);C$25895744,G;S	G,H;w	a2
C	F,m+0(FP)
C	·_consts+1544(SB),G;A(L)(G),G;Y	G,a1;C	·_consts+1552(SB),I;s	56(F),(O,Z);A(L)(I),I;r	Z,G;AA	a5;K	G<<4,O,G;s(G),(G,q);C	Ty6(SB),L;r	L,G;n	a4;C(q),G;C	H,J;C	I,H;M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a3
W(U)
a1:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),G
X	a3;a2:C	F,G;a3:A	80(G),F;K$32,F,F;A	F,80(G)
W(U)
a4:C	G,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn34357(SB),$48-12
E
C m+0(FP),F
C	32(F),J;C	·_consts+1560(SB),G;A(J)(G),H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),J;C	·_consts+1568(SB),G;A	g,(J)(G);C	·_consts+1560(SB),G;A	g,(J)(G);C	·_consts+1576(SB),G;A(J)(G),H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a1;a0:C	g,F
A F,r0+8(FP)
W(U)
a1:C	32(J),H;C	·_consts+1584(SB),J;A	g,(H)(J);C	·_consts+1576(SB),J;A	g,(H)(J);C	·_consts+1592(SB),J;A	g,(H)(J);C$1,F
A F,r0+8(FP)
W(U)

TEXT ·Fn34377(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),O;A	96(F),Z;V	Z,O,Z;S$65536,Z;AJ	a0;M Hp12(SB);X	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	G,l2+16(FP)
A	O,96a;V$48,O,Z;A	Z,80(F);V$36,O,H;C	g,G;C	g,I;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn34401(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;N	Z,a1;C	32(O),I
A	l0+8(FP),H
D	H,L;A(I)(L),L;K$24,L,L;D	L,L;A(I)(L),I;s	56(O),(L,Z);r	Z,I;AA	a4;K	I<<4,L,I;s(I),(I,q);C	Ty7(SB),L;r	L,I;n	a3;A	F,100a;C(q),I;C	F,J
A	l2+16(FP),G
C	O,F;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a1;A	F,92a;C	I,F;A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn34397(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:A	96a,H;A	H,80(J);A	92a,F
A F,r0+24(FP)
W(U)
a3:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:X	a5

TEXT ·Fn34431(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	G,G;A(I)(G),G;S$0,G;AW	a0;K$116,H,G;D	G,G;A(I)(G),H;D	H,L;f(I)(L),L;N	L,a2;a0:N	J,a1;C	g,G;X	a4;a1:C	g,F;C	g,G;X	a3;a2:
C	F,m+0(FP)
A	J,l1+12(FP)
C	G,64a;A	H,60a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	60a,G;K	G,F,I;K$1,I,I;C	64a,L;A	I,(J)(L)
A	l1+12(FP),H
Y	H,a4;C	J,I;C	H,J;a3:D	J,J;A	F,(I)(J);a4:C	G,F
A F,r0+24(FP)
W(U)

TEXT ·Fn34471(SB),$112-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;A(J)(G),I;N	I,a6
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,88a;D	H,G;A(J)(G),H;A	H,84a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	84a,H;Y	H,a1;S$0,F;Ac	a0;A	F,76a;C	G,96a;V$32,F,F;C$32,H;Y H,gcasmdivs112;AM$1,H;w gcasmdivs112;At H,F,F;B gcasmdivd112;gcasmdivs112:Q(F,H),8a;M Hp283(SB);A 16a,F;gcasmdivd112:A	84a,J;C	96a,G;A	76a,I;C	J,H;C	g,L;X	a8;a0:C	g,F;X	a2;a1:C	g,F;a2:A	F,72a
A	l0+8(FP),I
K$4,I,I;D	I,I;A(G)(I),H;A	H,80a;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
C	32(J),J;A	80a,H;Y	H,a4;S$0,F;Ac	a3;A	F,68a;C	J,96a;V$32,F,F;C$32,H;Y H,gcasmdivs224;AM$1,H;w gcasmdivs224;At H,F,F;B gcasmdivd224;gcasmdivs224:Q(F,H),8a;M Hp283(SB);A 16a,F;gcasmdivd224:A	80a,J;C	96a,G;A	68a,I;C	J,H;C	g,L;X	a7;a3:C	g,F;X	a5;a4:C	g,F;a5:
A	l0+8(FP),H
K$16,H,G;D	G,G;A(J)(G),G;K$20,H,H;D	H,H;A(J)(H),H;A	72a,I;C$37,L;An	I,F,L,F;An	F,G,L,F;An	L,H,F,F;C	88a,H;A	F,(J)(H);a6:
W(U)
a7:D	J,O;f(G)(O),O;C$37,Z;An	Z,O,L,L;K	F,J,J;K$1,J,J;K	H,I,O;S	O,J;Ag	a7;C	G,J;C	L,F;X	a5;a8:D	J,O;f(G)(O),O;C$37,Z;An	Z,O,L,L;K	F,J,J;K$1,J,J;K	H,I,O;S	O,J;Ag	a8
C	m+0(FP),J
C	L,F;X	a2

TEXT ·Fn34481(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$12,H,I;D	I,I;AQ(G)(I),I;C	I,L;AP	I,I;C$17,O;Aa	O,L;w	a0;C	g,L;X	a2;a0:AC$1,I,a1;K$14,H,L;X	a2;a1:K$24,H,L;D	L,L;A(G)(L),L;a2:K$16,H,H;D	H,H;A(G)(H),H;AI$5,I,$27,O;K	J<<1,L,Z;S$0,I;u	LT,H,O,H;V	J,H,H;S$0,H;Ac	a3;K$1,H,J;C	Z,F;X	a5;a3:V	L,Z,H;Aw$1,H,$31,F
A F,r0+16(FP)
W(U)
a4:K$2,Z,Z;a5:D	Z,I;AQ(G)(I),I;S$256,I;Ag	a6;C$8234,O;V	O,I,O;v$65535,O,O;C$65508,d;S	d,O;Ag	a3;C$8208,O;V	O,I,I;v$65535,I,I;S$24,I;AA	a7;X	a3;a6:C	·_consts+1600(SB),O;K	I,O,I;D	I,I;f(G)(I),I;AC$2,I,a3;a7:V$1,J,J;S$1,J;AW	a4;K	H<<1,F,Z;X	a3

TEXT ·Fn34749(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;V$32,G,G;A	G,80(F);D	H,G;C$25987524,L;A	L,(I)(G);K$4,H,G;D	G,G;A(I)(G),G;Y	G,a1;D	G,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a5;K	I<<4,L,I;s(I),(I,q);C	Ty2(SB),L;r	L,I;n	a4;C(q),J;C	G,H;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
a1:K$8,H,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:A	80(J),H;K$32,H,H;A	H,80(J)
A	l0+8(FP),F
A F,r0+16(FP)
W(U)
a4:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn34808(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;D	J,L;A(I)(L),O;S$25,O;n	a0;A	g,(I)(L);X	a1;a0:S$0,O;AW	a2;a1:
C	F,m+0(FP)
K$108,H,L;D	L,L;A(I)(L),L;K$72,L,O;D	O,O;A(I)(O),O;K$140,H,Z;D	Z,Z;A	g,(I)(Z);K$112,H,Z;D	Z,Z;A	O,(I)(Z);K$116,H,I;C	L,H;C	J,G;C	I,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn34759(SB)
C	m+0(FP),I
A	40(I),I;N	I,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn34838(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),G;A	G,60a;V$64,G,G;A	G,68a;A	G,80(F);C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn34834(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;C	F,H;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn35426(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a0;C	G,J
A	l1+12(FP),H
X	a3;a0:C	G,F;A	68a,H
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;A	F,64a;C	G,F
A	l2+16(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn34834(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;C	F,H;C	J,F;A	64a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn35426(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;A	F,56a;C	G,F;A	64a,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:A	56a,H;S$0,H
A	l2+16(FP),H
C$-1,G;u	NE,H,G,H;a3:A	60a,G;A	G,80(J);C	H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn3484(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C	g,H;C F,8a;A H,16a;M ·Fn3096(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),J
A	l0+8(FP),G
K$28,G,I;D	I,I;A(J)(I),I;Y	I,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
W(U)
a0:K$16,G,G;D	G,G;A(J)(G),J;A	J,68a;V$40,J,H;C F,8a;A H,16a;M ·Fn3096(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),I;A	68a,L;V$32,L,L;D	L,L;A(I)(L),L;N	L,a3;C	g,H;C$8641601,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a2;a1:
W(U)
a2:
W(U)
a3:K$116,L,F;D	F,F;A(I)(F),F
A	l1+12(FP),H
K$8,H,J;D	J,J;C$4,G;A	G,(I)(J);D	H,H;C	F,(I)(H)
W(U)

TEXT ·Fn34845(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$4,H,I;D	I,I;A(G)(I),I;K$4,J,L;D	L,L;A(G)(L),L;S	I,L;n	a3;Y	I,a2;D	H,H;A(G)(H),H;K	I,H,L;V$1,L,L;D	L,L;f(G)(L),L;D	J,J;A(G)(J),J;K	I,J,O;V$1,O,O;D	O,O;f(G)(O),O;S	L,O;n	a1;S$1,I;w	a0;V$1,I,I;X	a7;a0:C	g,F;X	a5;a1:C	g,F;X	a4;a2:C$1,F
A F,r0+16(FP)
W(U)
a3:C	g,F;a4:
A F,r0+16(FP)
W(U)
a5:S$0,F;AG	EQ,F;X	a4;a6:V$1,I,I;K$1,H,H;K$1,J,J;a7:D	H,L;f(G)(L),L;D	J,O;f(G)(O),O;S	L,O;n	a8;S$1,I;n	a6;C	g,F;X	a5;a8:V	O,L,F;X	a5

TEXT ·Fn34858(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:C	32(F),I;V$32,G,G;A	G,80(F);K$20,H,G;D	G,G;A(I)(G),G;D	G,L;A(I)(L),L;K$20,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a6;K	I<<4,L,I;s(I),(I,q);C	Ty6(SB),L;r	L,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C(q),I;C	G,H;M(I)
C	m+0(FP),F
A	40(F),G;N	G,a1;C	32(F),I
A	l0+8(FP),L
K$16,L,O;D	O,O
A	l1+12(FP),H
D	H,Z;A(I)(Z),Z;K$68,Z,Z;D	Z,Z;A(I)(Z),Z;s	56(F),(d,c);A(I)(O),J;r	c,Z;AA	a4;K	Z<<4,d,I;s(I),(I,q);C	Ty7(SB),O;r	O,I;n	a3;C(q),I;C	g,G;M(I)
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:
W(U)
a2:C	32(I),H
A	l0+8(FP),J
K$8,J,J;D	J,J;A	F,(H)(J);A	80(I),F;K$32,F,F;A	F,80(I)
W(U)
a3:C	I,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn34894(SB),$112-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),I;C	I,96a;A	80(F),I;A	I,88a;V$112,I,H;A	H,92a;A	H,80(F);C	g,J;C$112,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);A	88a,I;V$100,I,I;D	I,I;C$112,L;C	96a,O;A	L,(O)(I);A	92a,H;D	H,I;C$878368812,L;A	L,(O)(I)
A	l2+16(FP),I
C	I,G
C	m+0(FP),F
A	l1+12(FP),J
A	l3+20(FP),I
C F,8a;Q(H,J),16a;C G,24a;A I,32a;M ·gcasmFwdFn35804(SB);A 40a,F
C	m+0(FP),F
A	40(F),I;N	I,a0;C	32(F),I
A	l0+8(FP),H
D	H,L;A(I)(L),L;K$32,L,L;D	L,L;A(I)(L),I;s	56(F),(L,O);r	O,I;AA	a3;K	I<<4,L,I;s(I),(I,q);C	Ty16(SB),L;r	L,I;n	a2;C(q),I;A	92a,J
A	l3+20(FP),G
M(I)
C	m+0(FP),I
A	40(I),L;Y	L,a1;a0:
W(U)
a1:A	88a,F;A	F,80(I)
W(U)
a2:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AE$0

TEXT ·Fn34949(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$72,H,I;D	I,I;A(G)(I),I;K	J<<3,I,J;D	J,J;A(G)(J),J;K$16,H,I;D	I,I;A(G)(I),I;K$12,H,L;D	L,L;AP(G)(L),L;AI$5,L,$27,O;S$0,L;u	LT,I,O,I;S	J,I;Ak	a1;K$24,H,I;D	I,I;A(G)(I),I;AC$1,L,a0;K$14,H,I;a0:K	J<<1,I,H;D	H,H;AQ(G)(H),H;X	a2;a1:C$65535,H;a2:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn34950(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$72,H,L;D	L,L;A(I)(L),L;K	J<<3,L,J;D	J,J;A(I)(J),J;K	J,G,J;K$1,J,J;K$16,H,G;D	G,G;A(I)(G),G;K$12,H,L;D	L,L;AP(I)(L),L;AI$5,L,$27,O;S$0,L;u	LT,G,O,G;S	J,G;Ak	a1;K$24,H,G;D	G,G;A(I)(G),G;AC$1,L,a0;K$14,H,G;a0:K	J<<1,G,H;D	H,H;AQ(I)(H),H;X	a2;a1:C$65535,H;a2:C	H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn35003(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;D	I,I;A(L)(I),O;S$0,O;AW	a2;K$61,H,O;D	O,O;l(L)(O),Z;S$0,Z;Ac	a1;D	G,d;l(L)(d),c;S	Z,c;Av	a0;C	L,80a;C	O,72a;C	d,64a;K$20,H,I;D	I,I;A(L)(I),I;C	J,H;C	I,J;C	Z,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);C	72a,I;C	80a,L;f(L)(I),I;C	64a,O;l	I,(L)(O);X	a2;a0:C$8,F;A	F,(L)(I)
W(U)
a1:D	G,F;l	g,(L)(F)
W(U)
a2:
W(U)

TEXT ·Fn35070(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$8,H,G;D	G,G;A(J)(G),I;Y	I,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,48a;A	I,40a;C	g,L;X	a2;a0:
W(U)
a1:K$4,L,L;a2:K	I,L,O;D	O,O;A(J)(O),O;Y	O,a3;A	L,44a;C	O,H;C F,8a;A H,16a;M ·gcasmFwdFn35031(SB)
C	m+0(FP),F
A	40(F),J;N	J,a4;C	32(F),J
A	l0+8(FP),H
C	48a,G;A	40a,I;A	44a,L;a3:S$76,L;n	a1;K$34,H,I;D	I,I;f(J)(I),I;N	I,a0;A(J)(G),H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),J
A	40(J),G;N	G,a4;C	32(J),F;C	48a,H;A	g,(F)(H);X	a0;a4:
W(U)

TEXT ·Fn35098(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),F;K$28,H,I;D	I,I;A(F)(I),I;v$15,I,I;S$2,I;AS	a1;n	a0;K$8,J,J;D	J,J;f(F)(J),J;N	J,a0;K$24,H,J;D	J,J;C$26235996,G;A	G,(F)(J);K$20,H,J;D	J,J;A(F)(J),J;D	J,J;C$65023,G;A	G,(F)(J);a0:K$48,H,H;D	H,H;C$4294967296,J;C	J,(F)(H)
W(U)
a1:D	G,H;C$1,J;A	J,(F)(H)
W(U)

TEXT ·Fn35234(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:V$32,G,G;A	G,80(F);Y	H,a2;D	J,G;A(L)(G),I;S$0,I;AW	a2;K$12,H,I;D	I,I;A(L)(I),I;Y	I,a1;s	56(F),(G,L);r	L,I;AA	a5;K	I<<4,G,G;s(G),(G,q);C	Ty0(SB),I;r	I,G;n	a4
C	F,m+0(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a3;C	g,F
A F,r0+16(FP)
W(U)
a1:C$16,H;A	H,(L)(G);a2:C	F,G;C$-1,F;a3:A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+16(FP)
W(U)
a4:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:AE$0;X	a6

TEXT ·Fn35239(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;C	32(F),L;S$65536,I;AJ	a0;M Hp12(SB);X	a7;a0:V$32,G,G;A	G,80(F);N	H,a1;C	F,G;X	a4;a1:D	J,G;A(L)(G),I;S$0,I;Ac	a2;C	F,G;X	a4;a2:K$24,H,I;D	I,I;A(L)(I),I;Y	I,a3;s	56(F),(G,L);r	L,I;AA	a6;K	I<<4,G,G;s(G),(G,q);C	Ty6(SB),I;r	I,G;n	a5
C	F,m+0(FP)
C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;Y	I,a4
W(U)
a3:C$16,H;A	H,(L)(G);C	F,G;a4:A	80(G),F;K$32,F,F;A	F,80(G)
W(U)
a5:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn35255(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),Z;A	80(F),d;A	d,84a;V$32,d,c;A	c,80(F);V$8,d,c;D	c,c;A	J,(Z)(c);V$12,d,c;D	c,c;A	G,(Z)(c);V$16,d,c;D	c,c;A	J,(Z)(c);V$20,d,c;D	c,c;A	G,(Z)(c);V$4,d,Z;V$16,d,G;V$20,d,d;C	H,J;C$2,L;C	I,O;C	Z,H;C	d,I;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn35253(SB)
C	m+0(FP),Z
A	40(Z),d;Y	d,a0
W(U)
a0:A	84a,F;A	F,80(Z)
W(U)

TEXT ·Fn35256(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),Z;A	80(F),d;A	d,84a;V$32,d,c;A	c,80(F);V$8,d,c;D	c,c;A	J,(Z)(c);V$12,d,c;D	c,c;A	G,(Z)(c);V$16,d,c;D	c,c;A	J,(Z)(c);V$20,d,c;D	c,c;A	G,(Z)(c);V$4,d,Z;V$16,d,G;V$20,d,d;C	H,J;C$1,L;C	I,O;C	Z,H;C	d,I;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn35253(SB)
C	m+0(FP),Z
A	40(Z),d;Y	d,a0
W(U)
a0:A	84a,F;A	F,80(Z)
W(U)

TEXT ·Fn35257(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),Z;A	80(F),d;A	d,84a;V$32,d,c;A	c,80(F);V$8,d,c;D	c,c;A	J,(Z)(c);V$12,d,c;D	c,c;A	G,(Z)(c);V$16,d,c;D	c,c;A	J,(Z)(c);V$20,d,c;D	c,c;A	G,(Z)(c);V$4,d,Z;V$16,d,G;V$20,d,d;C	H,J;C	g,L;C	I,O;C	Z,H;C	d,I;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn35253(SB)
C	m+0(FP),Z
A	40(Z),d;Y	d,a0
W(U)
a0:A	84a,F;A	F,80(Z)
W(U)

TEXT ·Fn35258(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),Z;A	80(F),d;A	d,84a;V$32,d,c;A	c,80(F);V$8,d,c;D	c,c;A	J,(Z)(c);V$12,d,c;D	c,c;A	G,(Z)(c);V$16,d,c;D	c,c;A	J,(Z)(c);V$20,d,c;D	c,c;A	G,(Z)(c);V$4,d,Z;V$16,d,G;V$20,d,d;C	H,J;C$5,L;C	I,O;C	Z,H;C	d,I;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn35253(SB)
C	m+0(FP),Z
A	40(Z),d;Y	d,a0
W(U)
a0:A	84a,F;A	F,80(Z)
W(U)

TEXT ·Fn35290(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0
C	F,m+0(FP)
C	32(F),J;K$4,H,G;D	G,G;A(J)(G),G;Y	G,a1
A	H,l0+8(FP)
K$4,G,I;D	I,I;A(J)(I),I;Y	I,a3;A	G,44a;X	a5;a0:
W(U)
a1:C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a0;a2:
W(U)
a3:C	G,H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
X	a1;a4:C	32(F),J
A	l0+8(FP),H
A	44a,G;A	48a,I;a5:K$4,I,L;D	L,L;A(J)(L),L;A	L,48a;K$12,I,O;D	O,O;f(J)(O),O;Y	O,a6;A	I,52a;D	I,G;A(J)(G),H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	52a,I;a6:C	I,H;C F,8a;A H,16a;M ·Fn34280(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	48a,H;N	H,a4;A	44a,G;X	a3

TEXT ·Fn3547(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,80a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$64,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,68a;C	32(J),G;K$8,F,I;D	I,I;C	I,72a;C	g,(G)(I);D	F,I;C	g,(G)(I);K$16,F,H;A	H,64a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	68a,J;K$40,J,G;D	G,G;A	g,(H)(G);C	80a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$48,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:S$0,J;C$27981276,G;u	NE,J,G,J;D	J,J;C	g,(H)(J);C	72a,J;C	g,(H)(J);A	64a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn35576(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),G;A	80(F),I;V$64,I,L;A	L,80(F);D	H,O;A(G)(O),J;N	J,a0;C	g,G;X	a3;a0:
C	F,m+0(FP)
A	I,92a;C	L,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	F,H;C$1,J;C	g,I;C$22932,L;C	G,F;C	g,G;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn35574(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;N	Z,a1;A	F,100a;C	32(O),G;K$16,F,I;D	I,I;A(G)(I),I;K$4,F,L;D	L,L;AP(G)(L),L;v$2,L,Z;K$8,F,d;D	d,d;A(G)(d),G;AI$5,L,$27,d;K$6,F,c;S$0,Z;u	NE,c,I,H;S$0,L;u	LT,G,d,J;C	O,F;C F,8a;Q(H,J),16a;M ·Fn35782(SB);A 24a,F;A	F,96a
C	m+0(FP),F
A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn35521(SB);A 24a,F;A	96a,G;S$1,G;C$1,I;u	LS,I,G,G
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:C	g,F
A F,r0+16(FP)
W(U)
a2:C	I,F;A	92a,I;a3:A	I,80(F);C	G,F
A F,r0+16(FP)
W(U)

TEXT ·Fn35601(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),J;A	80(F),G;A	G,68a;V$16,G,I;A	I,80(F);V$4,G,I;D	I,I;C	I,80a;A	g,(J)(I);V$4,G,H;A	H,76a;C F,8a;A H,16a;M ·gcasmFwdFn34499(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;C	32(J),G;C	80a,I;A(G)(I),G;S$0,G;Ac	a0;C	g,G;X	a4;a0:A	F,72a;C	F,H;C	J,F;A	76a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn34558(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:N	F,a3;C	G,J;C	g,G;X	a4;a3:C	32(G),I;A	72a,L;K$52,L,L;D	L,L;A(I)(L),L;K$4,L,L;D	L,L;A(I)(L),H;C	G,F
A	l1+12(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn35193(SB);A 24a,F;As	F,G;AI$31,G,$1,G;S$0,G;AG	NE,G
C	m+0(FP),J
a4:A	68a,H;A	H,80(J);C	G,F
A F,r0+24(FP)
W(U)

TEXT ·Fn35640(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	g,J;C$112,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l0+8(FP),F
A F,r0+16(FP)
W(U)

TEXT ·Fn35706(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;V	O,L,O;S$65536,O;AJ	a0;M Hp12(SB);X	a5;a0:C	32(F),O;V$16,L,Z;A	Z,80(F);K$4,H,d;D	d,d;D	H,c;A(O)(c),c;K$40,c,c;D	c,c;A(O)(c),c;s	56(F),(R,P);A(O)(d),O;r	P,c;AA	a4;K	c<<4,R,d;s(d),(d,q);C	Ty16(SB),c;r	c,d;n	a3
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
A	L,96a;A	Z,100a;A	O,92a;C(q),L;C	H,J;C	I,G;C	Z,H;M(L)
C	m+0(FP),F
A	40(F),I;N	I,a1;A	92a,H;A	100a,J
A	l1+12(FP),G
A	l2+16(FP),I
A	l3+20(FP),L
C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn35707(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;Y	Z,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:A	96a,H;A	H,80(O)
A F,r0+24(FP)
W(U)
a3:C	d,F;C	c,H;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:AE$0;X	a5

TEXT ·Fn35781(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
l(F),AD;Y	I,a2;AK$31,G,a2;C	32(F),L;D	I,I;A(L)(I),O;S$0,O;AW	a2;S	J,G;AJ	a0;K	G,H,H;D	H,H;l	g,(L)(H);A(L)(I),H;AM$124,H;n	a2;C	g,H;X	a1;a0:C$-124,H;C$15,J;u	EQ,H,J,H;a1:A	H,(L)(I);a2:C	G,F
A F,r0+24(FP)
W(U)

TEXT ·Fn35782(SB),$48-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;N	H,a0;C	g,F;X	a2;a0:
A	H,l0+8(FP)
A	J,l1+12(FP)
C	G,32a;V$32,J,F;C$32,H;Y H,gcasmdivs60;AM$1,H;w gcasmdivs60;At H,F,F;B gcasmdivd60;gcasmdivs60:Q(F,H),8a;M Hp283(SB);A 16a,F;gcasmdivd60:
A	l1+12(FP),J
S$0,J;Ac	a1
A	l0+8(FP),H
C	32a,G;C	H,I;C	g,L;X	a3;a1:C	g,F;a2:
A F,r0+16(FP)
W(U)
a3:D	H,O;AQ(G)(O),O;C$37,Z;An	L,O,Z,L;K	F<<1,H,H;K$2,H,H;K	J<<1,I,O;S	H,O;AS	a3;C	L,F;X	a2

TEXT ·Fn35814(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
l(F),AD;C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn35807(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1
A	l2+16(FP),H
Y	H,a4;C	32(I),J
A	l3+20(FP),G
D	G,G;A(J)(G),G;S$0,G;AW	a4;A	F,84a
A	l1+12(FP),G
K$60,G,G;D	G,G;A(J)(G),J;A	J,76a;C	I,F;C$64,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;N	F,a0;C	32(J),H;X	a3;a0:A	F,80a;C	F,H;C	J,F;A	76a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn35514(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:C	32(G),H;A	80a,F;a3:A	84a,J;K$60,J,G;D	G,G;A	F,(H)(G);K$8,J,G;D	G,G;A(H)(G),I;C$40,L;AH	L,I,I;A	I,(H)(G);C	J,F;a4:
A F,r0+24(FP)
W(U)

TEXT ·Fn35870(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$4,H,I;D	I,I;C	g,(G)(I);K$12,H,I;D	I,I;C	g,(G)(I);K$20,H,L;D	L,L;A	g,(G)(L);D	H,L;C$26276404,O;A	O,(G)(L);D	J,J;A(G)(J),G;S$0,G;AW	a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	I,64a;C	J,56a;C$32,H;C F,8a;A H,16a;M ·gcasmFwdFn34278(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),H;C	64a,J;A	F,(H)(J);Y	F,a1
A	l0+8(FP),F
K$8,F,J;D	J,J;C$8,G;A	G,(H)(J);C	F,H;a0:C	H,F
A F,r0+16(FP)
W(U)
a1:C	56a,J;C$7,G;A	G,(H)(J)
A	l0+8(FP),F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn35911(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	·_consts+1608(SB),L;f(I)(L),L;AC$0,L,a0
A	H,l0+8(FP)
C$1,H;C$9762353,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn36001(SB)
C	m+0(FP),F
A	40(F),I;N	I,a1;C	32(F),I
A	l0+8(FP),H
a0:N	H,a3
W(U)
a1:
W(U)
a2:C	32(F),I;a3:A	H,64a;K$12,H,G;D	G,G;A(I)(G),G;A	G,68a;K$8,H,G;D	G,G;A(I)(G),H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn36070(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	64a,H;C	g,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn36083(SB)
C	m+0(FP),F
A	40(F),G;N	G,a1;A	68a,H;N	H,a2
W(U)

TEXT ·Fn36033(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$1,G,G;Y	J,af;S$0,G;Ac	a0;C	g,L;X	ag;a0:D	J,G;A(I)(G),L;Y	L,a1;C$1,L;X	ag;a1:K$124,J,L;D	L,L;A(I)(L),L;S$1,L;w	ag;S$2,L;w	ad
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	G,80a;K$52,J,L;D	L,L;C	L,72a;A(I)(L),O;S$3,O;n	a6;K$40,J,G;D	G,G;A(I)(G),H;A	H,68a;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17203(SB);A 24a,F;Y	F,a2
C	m+0(FP),H
C	32(H),I
A	l0+8(FP),H
C$2,L;X	ag;a2:
C	m+0(FP),F
A	68a,H;C$2,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17203(SB);A 24a,F;Y	F,a3
C	m+0(FP),H
C	32(H),I
A	l0+8(FP),H
C$3,L;X	ag;a3:
C	m+0(FP),F
A	68a,H;C$4,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17203(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;Y	F,a4;A	68a,H;K$32,H,H;D	H,H;A(I)(H),H;S$3,H;C$8,J;C$5,G;u	EQ,J,G,J;S$2,H;C$7,H;u	EQ,H,J,H;C	H,L
A	l0+8(FP),H
X	ag;a4:C	80a,L;A(I)(L),O;Y	O,a5
A	l0+8(FP),H
A	l1+12(FP),J
X	ac;a5:C	72a,Z;A(I)(Z),O;C	G,F
A	l0+8(FP),H
A	l1+12(FP),J
C	L,G;C	Z,L;a6:S$2,O;n	ab;K$44,J,G;D	G,G;A(I)(G),H;A	H,64a;C$2,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17203(SB);A 24a,F;Y	F,a7
C	m+0(FP),J
C	32(J),I
A	l0+8(FP),H
C$3,L;X	ag;a7:
C	m+0(FP),F
A	64a,H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17203(SB);A 24a,F;Y	F,a8
C	m+0(FP),J
C	32(J),I
A	l0+8(FP),H
C$2,L;X	ag;a8:
C	m+0(FP),F
A	64a,H;C$4,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn17203(SB);A 24a,F
C	m+0(FP),G
C	32(G),G;Y	F,a9;A	64a,J;K$32,J,J;D	J,J;A(G)(J),J;S$3,J;C$8,L;C$5,O;u	EQ,L,O,L;S$2,J;C$7,J;u	EQ,J,L,H;C	H,L;C	G,I
A	l0+8(FP),H
X	ag;a9:C	80a,H;A(G)(H),H;Y	H,aa
A	l0+8(FP),H
A	l1+12(FP),J
C	G,I;X	ac;aa:
A	l0+8(FP),H
A	l1+12(FP),J
C	72a,L;C	G,I;ab:A(I)(L),G;V$4,G,L;S$5,L;AA	ac;C	·_consts+1616(SB),J;K	G,J,J;V$4,J,J;D	J,J;f(I)(J),J;C	J,L;X	ag;ac:K$72,J,G;D	G,G;f(I)(G),G;AC$1,G,ad;K$304,J,J;D	J,J;A(I)(J),J;Y	J,ae;ad:C$5,L;X	ag;ae:C$6,L;X	ag;af:S$0,G;AG	LE,L;ag:S$2,L;w	ai;S$3,L;n	ah;K$20,H,H;D	H,H;f(I)(H),J;AH$2,J,J;l	J,(I)(H);C$1,F
A F,r0+24(FP)
W(U)
ah:S$7,L;AG	EQ,F
A F,r0+24(FP)
W(U)
ai:K$20,H,H;D	H,H;f(I)(H),J;AH$1,J,J;l	J,(I)(H);C$1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn36050(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),L;K$12,H,O;D	O,O;A(L)(O),O;N	O,a0;C$9260281,H;C$9125277,J;C$1586,G;C$8902962,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a4;a0:D	O,J;A(L)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn16462(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;N	J,a2;C	g,F
A F,r0+16(FP)
W(U)
a1:C$9260818,H;C$9125277,J;C$1585,G;C$8902962,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:X	a3;a4:X	a4

TEXT ·Fn36054(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a0;C	32(F),G;X	a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:D	H,I;A(G)(I),I;D	J,L;A(G)(L),L;D	I,O;A(G)(O),O;V	O,L,L;Y	L,a3;S$0,L;AG	GT,I;K	H,I,L;K$12,L,L;D	L,L;f(G)(L),L;N	L,a2;K	I<<2,H,H;K$4,H,H;D	H,H;A(G)(H),H;N	H,a1;C	g,I;X	a3;a2:C	g,I;a3:C	I,F
A F,r0+16(FP)
W(U)

TEXT ·Fn36075(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),L;D	H,O;AQ(L)(O),O;S$2,O;w	a0;C$9560245,H;C$9125207,J;C$459,G;C$8507574,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a4;a0:K$20,H,F;D	F,F;C(L)(F),F;K$24,H,J;D	J,J;C	F,(L)(J);K$36,H,F;D	F,F;A	g,(L)(F)
W(U)
a1:C$9260470,H;C$9125207,J;C$458,G;C$8507574,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a3;a2:
W(U)
a3:X	a3;a4:X	a4

TEXT ·Fn36095(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;N	H,a0;C F,8a;M ·gcasmFwdFn36077(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C	32(H),H;D	F,J;C$1,G;A	G,(H)(J);C	g,F
A F,r0+16(FP)
W(U)
a0:
A	H,l0+8(FP)
C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;AM$1,F;n	a1;C	g,F;X	a5;a1:K$1,F,H;A	H,68a
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;N	F,a4
C	m+0(FP),F
C F,8a;M ·gcasmFwdFn36077(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;Y	J,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	32(H),H;D	F,J;C$2,G;A	G,(H)(J);C	g,F
A F,r0+16(FP)
W(U)
a4:A	F,64a;C	F,H
A	l0+8(FP),J
A	68a,G
C	m+0(FP),F
C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	64a,F;a5:
A F,r0+16(FP)
W(U)

TEXT ·Fn36107(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	H,a1;C	32(F),L;K$4,H,O;D	O,O;A(L)(O),O;D	O,Z;AQ(L)(Z),Z;S$3,Z;w	a0;C$9560280,H;C$9130324,J;C$464,G;C$9089629,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a4;a0:K$12,O,I;D	I,I;A(L)(I),H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn14034(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
A F,r0+24(FP)
W(U)
a1:C$9260818,H;C$9130324,J;C$463,G;C$9089629,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:X	a3;a4:X	a4

TEXT ·Fn36108(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	H,a1;C	32(F),L;K$4,H,O;D	O,O;A(L)(O),O;D	O,Z;AQ(L)(Z),Z;S$3,Z;w	a0;C$9560280,H;C$9130324,J;C$501,G;C$8889801,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a4;a0:K$12,O,I;D	I,I;A(L)(I),H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn14037(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
A F,r0+24(FP)
W(U)
a1:C$9260818,H;C$9130324,J;C$500,G;C$8889801,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:X	a3;a4:X	a4

TEXT ·Fn36111(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	H,a1;C	32(F),L;K$4,H,O;D	O,O;A(L)(O),O;D	O,Z;AQ(L)(Z),Z;S$3,Z;w	a0;C$9560280,H;C$9130324,J;C$720,G;C$9089654,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a4;a0:K$12,O,I;D	I,I;A(L)(I),H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn14034(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
A F,r0+24(FP)
W(U)
a1:C$9260818,H;C$9130324,J;C$719,G;C$9089654,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:X	a3;a4:X	a4

TEXT ·Fn36112(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	H,a1;C	32(F),L;K$4,H,O;D	O,O;A(L)(O),O;D	O,Z;AQ(L)(Z),Z;S$3,Z;w	a0;C$9560280,H;C$9130324,J;C$747,G;C$8889817,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a4;a0:K$12,O,I;D	I,I;A(L)(I),H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn14037(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
A F,r0+24(FP)
W(U)
a1:C$9260818,H;C$9130324,J;C$746,G;C$8889817,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:X	a3;a4:X	a4

TEXT ·Fn36114(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a1
A	H,l0+8(FP)
S$0,J;C$9155365,G;u	NE,J,G,H;A	H,68a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;K$1,F,H
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn36086(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),G
A	l0+8(FP),I
K$12,I,I;D	I,I;A	F,(G)(I);N	F,a0;C$-1,F
A F,r0+16(FP)
W(U)
a0:C	F,H;C	J,F;A	68a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn37985(SB);A 24a,F;C	g,F
A F,r0+16(FP)
W(U)
a1:C$9260818,H;C$9130324,J;C$795,G;C$8687136,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:X	a3

TEXT ·Fn36115(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),L;K$12,H,O;D	O,O;A(L)(O),H;N	H,a0;C$9260281,H;C$9130324,J;C$810,G;C$8874154,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a4;a0:C	O,64a;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
C	32(J),J;C	64a,G;A	g,(J)(G);C	g,F
A F,r0+16(FP)
W(U)
a1:C$9260818,H;C$9130324,J;C$809,G;C$8874154,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37790(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;M Hp12(SB);X	a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:X	a3;a4:X	a4

TEXT ·Fn36243(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
l(F),AD;Y	G,a3;S$0,I;Ac	a4
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	32(F),L;K$1,I,I;X	a1;a0:C	32(G),L
A	l0+8(FP),H
A	l1+12(FP),J
C	F,G
C	m+0(FP),F
a1:S	G,J;AA	a3;K$56,H,O;D	O,O;A(L)(O),L;s	56(F),(O,Z);r	Z,L;AA	a6;K	L<<4,O,L;s(L),(L,q);C	Ty0(SB),O;r	O,L;n	a5;A	I,36a;C(q),I;V$1,G,G;C	J,H;C	G,J;M(I)
C	m+0(FP),G
A	40(G),I;N	I,a2;Y	F,a3;A	36a,I;V$1,I,I;S$2,I;AJ	a0;C	F,G;X	a4;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	g,G;a4:C	G,F
A F,r0+24(FP)
W(U)
a5:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);AE$0

TEXT ·Fn36281(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	J,J;A	g,(I)(J);S$629,H;Ag	a1;V$629,H,H;C	·_consts+1624(SB),J;A(I)(J),J;S	H,J;AW	a0;C$-6,F;X	a3;a0:AY$3,H,H;C$28253252,J;K	J,H,H;X	a2;a1:AY$2,H,J;C$26283520,L;K	J,L,H;a2:D	H,H;A(I)(H),H;D	G,J;A	H,(I)(J);C	g,F;a3:
A F,r0+24(FP)
W(U)

TEXT ·Fn36293(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	J,J;C$128,L;A	L,(I)(J);S$629,H;Ag	a1;V$629,H,H;C	·_consts+1624(SB),J;A(I)(J),J;S	H,J;AW	a0;C$-6,F;X	a3;a0:AY$3,H,H;C$28253252,J;K	J,H,H;X	a2;a1:AY$2,H,J;C$26283520,L;K	J,L,H;a2:D	H,H;A(I)(H),H;D	G,J;A	H,(I)(J);C	g,F;a3:
A F,r0+24(FP)
W(U)

TEXT ·Fn36298(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;D	H,G;f(J)(G),G;v$252,G,I;S$216,I;n	a0;K$3,H,I;D	I,I;f(J)(I),I;K$1,H,L;D	L,L;f(J)(L),L;K$2,H,H;D	H,H;f(J)(H),H;Al$10,L,$8,J;v$196608,J,J;AH	G<<18,J,J;AH	I,J,J;Al$2,L,$8,G;v$252,G,G;K	H,G,H;K	H<<8,J,H;C$56613888,J;V	J,H,F
A F,r0+16(FP)
W(U)
a0:K$1,H,H;D	H,H;f(J)(H),H;AH	G<<8,H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn36301(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),O;D	J,Z;A(O)(Z),d;K$1,d,c;D	c,c;l(O)(c),R;AK$31,R,a0;D	d,d;f(O)(d),d;Y	d,a2;a0:
C	F,m+0(FP)
C	I,L;C	G,I;C	J,G;C	H,J;C$27952848,H;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn36274(SB);A 40a,F
C	m+0(FP),O
A	40(O),O;N	O,a1
A F,r0+24(FP)
W(U)
a1:C	g,F
A F,r0+24(FP)
W(U)
a2:D	I,H;l	g,(O)(H);f(O)(c),H;C	·_consts+1632(SB),J;K	H,J,H;D	H,H;f(O)(H),H;K$1,I,J;D	J,J;l	H,(O)(J);A(O)(Z),H;K$2,H,H;A	H,(O)(Z);C$2,F
A F,r0+24(FP)
W(U)

TEXT ·Fn36303(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S	H,J;Ak	a0;C	32(F),G;V	H,J,I;v$-2147483647,I,I;S$1,I;AG	EQ,I;V	I,J,J;D	J,I;f(G)(I),I;v$252,I,I;S$220,I;n	a0;K$1,H,H;S	H,J;Ak	a0;V$2,J,H;D	H,I;f(G)(I),G;v$252,G,G;S$216,G;u	EQ,H,J,J;a0:C	J,F
A F,r0+16(FP)
W(U)

TEXT ·Fn36308(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;D	H,G;K$1,H,I;D	I,I;f(J)(I),I;v$252,I,L;f(J)(G),G;S$216,L;n	a0;K$2,H,L;D	L,L;f(J)(L),L;K$3,H,H;D	H,H;f(J)(H),H;Al$10,G,$8,J;v$196608,J,J;AH	I<<18,J,J;AH	L,J,J;Al$2,G,$8,G;v$252,G,G;K	H,G,H;K	H<<8,J,H;C$56613888,J;V	J,H,F
A F,r0+16(FP)
W(U)
a0:C	G,H;AH	I<<8,H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn36342(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;S$255,H;AS	a0;C	·_consts+1640(SB),G;K	H<<2,G,H;D	H,H;A(J)(H),H;S$1,H;n	a1;C$1,F;X	a2;a0:C$65535,G;S	G,H;AS	a1;AI$6,H,$26,H;v$67108860,H,H;C	·_consts+1640(SB),G;K	G,H,H;D	H,H;A(J)(H),H;S$2,H;n	a1;C$2,F;X	a2;a1:C$-400,F;a2:
A F,r0+16(FP)
W(U)

TEXT ·Fn36436(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),I;A	96(F),L;V	L,I,L;C	32(F),O;S$65536,L;AJ	a0;M Hp12(SB);X	a6;a0:V$32,I,I;A	I,80(F);Y	H,a2
C	F,m+0(FP)
D	H,I;A(O)(I),I;Y	I,a1;K$508,I,L;D	L,L;K$496,I,Z;D	Z,Z;A(O)(Z),Z;s	56(F),(d,c);A(O)(L),G;r	c,Z;AA	a5;K	Z<<4,d,L;s(L),(L,q);C	Ty16(SB),O;r	O,L;n	a4;C(q),L;C	H,J;C	I,H;M(L)
C	m+0(FP),I
A	40(I),L;Y	L,a3
W(U)
a1:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),I
X	a3;a2:C	F,I;a3:A	80(I),F;K$32,F,F;A	F,80(I)
W(U)
a4:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn36487(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a3
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;K$112,H,L;D	L,L;C(I)(L),O;K$1,O,O;C	O,(I)(L);D	H,L;f(I)(L),L;AC$2,L,a0;C F,8a;A H,16a;M ·gcasmFwdFn36511(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),I
A	l0+8(FP),H
a0:K$36,H,L;D	L,L;A(I)(L),I;N	I,a1;C$20,J;C$9407825,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn36462(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
A F,r0+16(FP)
W(U)
a1:C F,8a;A H,16a;M ·gcasmFwdFn36466(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J
A	l0+8(FP),G
K$128,G,I;A	I,68a;K$144,G,I;D	I,I;A	g,(J)(I);K$164,G,H;C F,8a;A H,16a;M ·gcasmFwdFn36559(SB)
C	m+0(FP),J
C	32(J),J
A	l0+8(FP),G
K$152,G,I;D	I,I;C	g,(J)(I);A	68a,I;D	I,I;A	g,(J)(I);K$184,G,I;D	I,I;C$-1,L;C	L,(J)(I);K$136,G,G;D	G,G;C	g,(J)(G);C	g,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C$38,F
A F,r0+16(FP)
W(U)

TEXT ·Fn36518(SB),$96-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
C	32(F),L;K$34,H,O;S$255,G;C$255,Z;u	HS,Z,G,Z;Y	Z,a0
A	H,l0+8(FP)
A	G,l2+16(FP)
A	I,l3+20(FP)
C	L,80a;A	O,72a;A	Z,76a;C	O,H;C	Z,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB)
A	l0+8(FP),H
A	l2+16(FP),G
A	l3+20(FP),I
C	80a,L;A	72a,O;A	76a,Z;a0:K	H,Z,F;K$34,F,F;D	F,F;l	g,(L)(F);K$12,I,F;D	F,F;C$1,H;A	H,(L)(F);K$8,I,F;D	F,F;C$11211,H;AP	H,(L)(F);K$4,I,F;D	F,F;A	G,(L)(F);D	I,F;A	O,(L)(F)
W(U)

TEXT ·Fn36608(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a1;C	32(F),J;D	H,G;f(J)(G),G;Y	G,a0;C	H,F;C$9413518,G;X	a4;a0:C$1,F;X	a2;a1:C$1,F;a2:
A F,r0+16(FP)
W(U)
a3:K$1,H,H;K$1,G,G;a4:D	H,I;f(J)(I),I;D	G,L;f(J)(L),L;S	I,L;w	a5;V$65,I,O;v$255,O,O;V$65,L,Z;v$255,Z,Z;AH$32,I,d;AH$32,L,c;S$26,O;u	LO,d,I,I;S$26,Z;u	LO,c,L,L;S	I,L;n	a6;a5:N	I,a3;C	g,H;X	a7;a6:V	L,I,H;a7:Y	H,a8;C	F,H;C$9425258,G;X	aa;a8:C$1,F;X	a2;a9:K$1,F,F;K$1,G,G;aa:D	F,I;f(J)(I),I;D	G,L;f(J)(L),L;S	I,L;w	ab;V$65,I,O;v$255,O,O;V$65,L,Z;v$255,Z,Z;AH$32,I,d;AH$32,L,c;S$26,O;u	LO,d,I,I;S$26,Z;u	LO,c,L,L;S	I,L;n	ac;ab:N	I,a9;C	g,G;X	ad;ac:V	L,I,G;ad:Y	G,ae;C	H,F;C$9412260,G;X	ag;ae:C$1,F;X	a2;af:K$1,H,H;K$1,G,G;ag:D	H,I;f(J)(I),I;D	G,L;f(J)(L),L;S	I,L;w	ah;V$65,I,O;v$255,O,O;V$65,L,Z;v$255,Z,Z;AH$32,I,d;AH$32,L,c;S$26,O;u	LO,d,I,I;S$26,Z;u	LO,c,L,L;S	I,L;n	ai;ah:N	I,af;C	g,H;X	aj;ai:V	L,I,H;aj:Y	H,ak;C$9402257,H;X	am;ak:C$1,F;X	a2;al:K$1,F,F;K$1,H,H;am:D	F,G;f(J)(G),G;D	H,I;f(J)(I),I;S	G,I;w	an;V$65,G,L;v$255,L,L;V$65,I,O;v$255,O,O;AH$32,G,Z;AH$32,I,d;S$26,L;u	LO,Z,G,G;S$26,O;u	LO,d,I,I;S	G,I;n	ao;an:N	G,al;C	g,H;X	ap;ao:V	I,G,H;ap:S$0,H;AG	EQ,F;X	a2

TEXT ·Fn36701(SB),$128-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$828,J,J;D	J,J;C	J,104a;A(G)(J),J;A	J,72a;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,68a
C	m+0(FP),J
C	32(J),G;A	72a,I;K	I,F,I;K$1,I,I
A	l1+12(FP),L
K$816,L,O;D	O,O;A(G)(O),Z;S	I,Z;AA	a0;C	Z,H;X	a5;a0:C	g,H;a1:Y	H,a2;C$-1,F;X	a4;a2:AM$1,F;w	a3;C	G,112a;K$1,F,I;K$812,L,L;D	L,L;A(G)(L),L;C	104a,O;A(G)(O),O;K	O,L,H;C	J,F
A	l0+8(FP),J
C	I,G;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	68a,F;C	112a,G;a3:C	104a,H;A(G)(H),J;K	F,J,J;K$1,J,J;A	J,(G)(H);C	g,F;a4:
A F,r0+16(FP)
W(U)
a5:K	Z,Z,Z;S$0,Z;Ac	a6;S	I,Z;Ag	a5;a6:C	O,96a;S	I,Z;Ag	a9;S$0,Z;Ac	a9;A	I,84a;A	Z,80a;K$812,L,I;D	I,I;C	I,88a;A(G)(I),H;C	J,F;C	Z,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn38025(SB);A 24a,F
C	m+0(FP),G
C	32(G),I;N	F,a7;C	96a,L;A(I)(L),Z;A	68a,F;C	G,J
A	l1+12(FP),L
C	96a,O;C	I,G;C	Z,H;A	84a,I;X	a9;a7:C	96a,O;A	80a,Z;A	Z,(I)(O);C	88a,O;A	F,(I)(O);A	68a,F;C	G,J
A	l1+12(FP),L
C	I,G;C	g,H;X	a1;a8:C	Z,H;a9:K$8192,H,Z;S$0,Z;Ac	aa;S	I,Z;Ag	a8;aa:S	I,Z;Ag	ab;S$0,Z;Ac	ab;A	Z,76a;K$812,L,I;D	I,I;C	I,88a;A(G)(I),H;C	J,F;C	Z,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn38025(SB);A 24a,F;N	F,ac
C	m+0(FP),J
A	l1+12(FP),L
ab:K$884,L,H;C	J,F;C$9742989,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn36746(SB)
C	m+0(FP),J
C	32(J),G;A	68a,F
A	l1+12(FP),L
C$-1,H;X	a1;ac:
C	m+0(FP),J
C	32(J),G;C	96a,I;A	76a,O;A	O,(G)(I);C	88a,I;A	F,(G)(I);A	68a,F
A	l1+12(FP),L
C	g,H;X	a1

TEXT ·Fn36720(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,O;A	O,80(F);V$12,L,L;D	L,L;A	G,(I)(L);D	O,L;A	J,(I)(L);C$9099983,J;C	O,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn36713(SB)
C	m+0(FP),F
A	40(F),I;N	I,a0
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn36633(SB)
C	m+0(FP),F
A	40(F),J;N	J,a0;C	32(F),G
A	l0+8(FP),H
K$260,H,I;D	I,I;C$2,L;A	L,(G)(I);C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn36594(SB)
C	m+0(FP),G
A	40(G),I;Y	I,a1;a0:
W(U)
a1:C	32(G),F
A	l0+8(FP),H
K$256,H,H;D	H,H;C$1,J;A	J,(F)(H);A	68a,F;A	F,80(G)
W(U)

TEXT ·Fn36800(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;S$0,G;Ac	a0;C	g,F;X	a2;a0:D	J,H;A	g,(I)(H);C	g,F
A F,r0+24(FP)
W(U)
a1:C	L,F;a2:K	F,H,L;D	L,L;f(I)(L),L;Y	L,a3;D	J,O;A	L,(I)(O);K$1,F,L;K$4,J,J;S	L,G;n	a1;X	a4;a3:C	F,G;a4:D	J,H;A	g,(I)(H);C	G,F
A F,r0+24(FP)
W(U)

TEXT ·Fn36844(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	96(F),L;V	L,I,L;C	32(F),O;S$65536,L;AJ	a0;M Hp12(SB);X	a5;a0:
C	F,m+0(FP)
V$32,I,I;A	I,80(F);S$41,H;AS	a1;AY$5,H,I;V	H<<2,I,I;C	·_consts+1648(SB),L;K	L,I,I;D	I,I;A(O)(I),I;s	56(F),(L,O);r	O,I;AA	a4;K	I<<4,L,I;s(I),(I,q);C	Ty0(SB),H;r	H,I;n	a3;C(q),I;C	J,H;C	G,J;M(I)
C	m+0(FP),G
A	40(G),I;Y	I,a2;C	g,F
A F,r0+24(FP)
W(U)
a1:
A	J,l1+12(FP)
A	G,l2+16(FP)
C	J,H;C	g,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37982(SB);A 32a,F
A	l1+12(FP),I
V	I,F,I;S$0,F
A	l2+16(FP),L
u	NE,I,L,F
C	m+0(FP),G
a2:A	80(G),H;K$32,H,H;A	H,80(G)
A F,r0+24(FP)
W(U)
a3:C	I,F;C	Ty1(SB),J;M	Tsig(SB);a4:M	Tbnd(SB);a5:X	a5

TEXT ·Fn36847(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;N	H,a0;C$-1,F;X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;K$12,H,L;D	L,L;A(I)(L),H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn17992(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;S$0,F;Ac	a1;C	g,F;X	a6;a1:C	I,F;C F,8a;M ·gcasmFwdFn17917(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;N	F,a2;C	32(H),H;C	g,F;X	a5;a2:C	F,J;C	H,F;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn17923(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C	32(J),H;a5:
A	l0+8(FP),J
K$4,J,G;D	G,G;C$2,I;A	I,(H)(G);K$8,J,J;D	J,J;A	F,(H)(J);C$-1,F;a6:
A F,r0+24(FP)
W(U)

TEXT ·Fn36853(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;N	H,a0;C$-1,F;X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;D	H,L;A(I)(L),H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18690(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;S$0,F;Ac	a1;C	g,F;X	a6;a1:C	I,F;C F,8a;M ·gcasmFwdFn17917(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;N	J,a3;N	F,a2;C	32(H),H;C	g,F;X	a5;a2:C	F,J;C	H,F;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn17923(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C	32(J),H;a5:
A	l0+8(FP),J
K$8,J,G;D	G,G;C$2,I;A	I,(H)(G);K$12,J,J;D	J,J;A	F,(H)(J);C$-1,F;a6:
A F,r0+24(FP)
W(U)

TEXT ·Fn36891(SB),$112-44
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),G
A l3+24(FP),I
A l4+28(FP),L
A l5+32(FP),O
A	80(F),Z;V$32,Z,d;A	d,80(F);r$16,G;AA	a0;C$-1,H;X	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	G,l2+16(FP)
A	I,l3+24(FP)
A	Z,96a;A	d,100a;C	d,H;C	L,J;C	O,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn36889(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a2;Y	F,a1;C	I,F;A	96a,Z;C$-1,H;X	a5;a1:
A	l1+12(FP),G
K$16,G,J
C	l2+16(FP),Z
V$16,Z,Z;C	I,F
A	l0+8(FP),H
C	Z,I
A	l3+24(FP),L
A	100a,O;C F,8a;Q(H,J),16a;A G,24a;C I,32a;Q(L,O),40a;M ·gcasmFwdFn36999(SB);A 48a,F
C	m+0(FP),Z
A	40(Z),d;N	d,a2;C	32(Z),H;A	80(Z),J;V$4,J,J;D	J,J;A	100a,G;A	G,(H)(J);C	g,G;X	a4;a2:C	g,F
A F,r0+40(FP)
W(U)
a3:K$4,G,G;a4:A(H)(J),I;K	I,G,I;D	I,I;l	g,(H)(I);A(H)(J),I;K	G,I,I;K$1,I,I;D	I,I;l	g,(H)(I);A(H)(J),I;K	G,I,I;K$2,I,I;D	I,I;l	g,(H)(I);A(H)(J),I;K	G,I,I;K$3,I,I;D	I,I;l	g,(H)(I);S$28,G;n	a3;C	F,H;C	Z,F;A	96a,Z;a5:A	Z,80(F);C	H,F
A F,r0+40(FP)
W(U)

TEXT ·Fn37114(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$4,H,G;D	G,G;A(J)(G),J;S$13,J;Ak	a0;C	g,H;X	a4;a0:C	J,G;v$31,G,G;C$1,I;AY	G,I,G;C$410,I;Aa	G,I;n	a3;C$8704,I;Aa	G,I;n	a2;S$2,J;w	a1;C	g,H;X	a4;a1:K$44,H,F
A F,r0+16(FP)
W(U)
a2:K$84,H,F
A F,r0+16(FP)
W(U)
a3:K$52,H,H;a4:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn37268(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S$1,J;w	a0;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,a2
A	l0+8(FP),F
Y	F,a3;C	32(G),H;K$8,F,F;D	F,F;C$12,J;A	J,(H)(F)
W(U)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);j 24a,F0
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),H
A	l0+8(FP),J
K$8,J,G;D	G,G;A(H)(G),H;N	H,a3;j	F0,64a;C F,8a;j F0,16a;M ·gcasmFwdFn37880(SB);j 24a,F0;j	64a,F1;AU	F1,F1;w	a1;C$9221120237041090560,H;j	H,F0;a1:
C	m+0(FP),F
C F,8a;j F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a2;C	F,J;C	H,F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn37269(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S$1,J;w	a0;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,a9
A	l0+8(FP),F
Y	F,aa;C	32(G),H;K$8,F,F;D	F,F;C$12,J;A	J,(H)(F)
W(U)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);j 24a,F0
C	m+0(FP),F
A	40(F),J;N	J,a9;C	32(F),J
A	l0+8(FP),G
K$8,G,I;D	I,I;A(J)(I),J;N	J,aa;j	F0,96a;A	80(F),J;A	J,88a;V$16,J,H;A	H,80(F);j	F0,I;AI$32,I,$31,I;C$1072243195,L;S	L,I;AS	a2;C$1045430272,L;S	L,I;AA	a1;j	F0,F1;X	a7;a1:j	g,F1;C	g,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	96a,F1;X	a7;a2:C$2146435072,L;S	L,I;Ag	a3;AZ	F0,F0,F1;j	F1,F2;j	F0,F1;j	F2,F0;X	a7;a3:A	H,92a;C F,8a;j F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),J
C	32(J),G;A	88a,I;V$8,I,L;D	L,L;A	92a,O;D	O,O;v$3,F,Z;j(G)(L),F1;j(G)(O),F0;S$1,Z;w	a6;S$2,Z;w	a5;S$3,Z;n	a4;C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0;j	F0,H;AN$-9223372036854775808,H,H;j	H,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	96a,F1;X	a7;a4:C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	96a,F1;X	a7;a5:C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0;j	F0,J;AN$-9223372036854775808,J,J;j	J,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	96a,F1;X	a7;a6:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	96a,F1;a7:A	J,80(F);AU	F1,F1;w	a8;C$9221120237041090560,H;j	H,F0;a8:C F,8a;j F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a9;C	F,J;C	H,F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Y	G,aa;a9:
W(U)
aa:
W(U)

TEXT ·Fn37270(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S$1,J;w	a0;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,a9
A	l0+8(FP),F
Y	F,aa;C	32(G),H;K$8,F,F;D	F,F;C$12,J;A	J,(H)(F)
W(U)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);j 24a,F0
C	m+0(FP),F
A	40(F),J;N	J,a9;C	32(F),J
A	l0+8(FP),G
K$8,G,I;D	I,I;A(J)(I),J;N	J,aa;j	F0,96a;A	80(F),J;A	J,88a;V$16,J,H;A	H,80(F);j	F0,I;AI$32,I,$31,I;C$1072243195,L;S	L,I;AS	a2;C$1044816030,H;S	H,I;AA	a1;j$(1.0),F1;X	a7;a1:j	g,F1;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	F0,F1;j	96a,F0;X	a7;a2:C$2146435072,L;S	L,I;Ag	a3;AZ	F0,F0,F1;X	a7;a3:A	H,92a;C F,8a;j F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),J
C	32(J),G;A	88a,I;V$8,I,L;D	L,L;A	92a,O;D	O,O;v$3,F,Z;j(G)(L),F1;j(G)(O),F0;S$1,Z;w	a6;S$2,Z;w	a5;S$3,Z;n	a4;C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	F0,F1;j	96a,F0;X	a7;a4:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	F0,F1;j	96a,F0;X	a7;a5:C	J,F;C F,8a;AV(F0,F1),16a;M ·gcasmFwdFn37863(SB);j 32a,F0;j	F0,H;AN$-9223372036854775808,H,H;j	H,F1
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	96a,F0;X	a7;a6:C	J,F;C$1,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37865(SB);j 40a,F0;j	F0,J;AN$-9223372036854775808,J,J;j	J,F1
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	96a,F0;a7:A	J,80(F);AU	F0,F0;w	a8;C$9221120237041090560,H;j	H,F1;a8:j	F1,F0;C F,8a;j F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a9;C	F,J;C	H,F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Y	G,aa;a9:
W(U)
aa:
W(U)

TEXT ·Fn37271(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S$1,J;w	a0;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,a6
A	l0+8(FP),F
Y	F,a7;C	32(G),H;K$8,F,F;D	F,F;C$12,J;A	J,(H)(F)
W(U)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);j 24a,F0
C	m+0(FP),F
A	40(F),J;N	J,a6;C	32(F),J
A	l0+8(FP),G
K$8,G,I;D	I,I;A(J)(I),J;N	J,a7;j	F0,96a;A	80(F),J;A	J,88a;V$16,J,H;A	H,80(F);j	F0,I;AI$32,I,$31,I;C$1072243195,L;S	L,I;AS	a2;C$1044381696,L;S	L,I;AA	a1;j	F0,F1;X	a4;a1:j	g,F1;C	g,H;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37894(SB);j 40a,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	96a,F1;X	a4;a2:C$2146435072,L;S	L,I;Ag	a3;AZ	F0,F0,F1;j	F1,F2;j	F0,F1;j	F2,F0;X	a4;a3:A	H,92a;C F,8a;j F0,16a;A H,24a;M ·gcasmFwdFn37864(SB);A 32a,F
C	m+0(FP),J
C	32(J),G;A	92a,I;D	I,I;j(G)(I),F0;A	88a,I;V$8,I,I;D	I,I;j(G)(I),F1;v$1,F,H;C	J,F;C F,8a;AV(F0,F1),16a;A H,32a;M ·gcasmFwdFn37894(SB);j 40a,F0
C	m+0(FP),F
A	88a,J
A	l0+8(FP),G
j	96a,F1;a4:A	J,80(F);AU	F1,F1;w	a5;C$9221120237041090560,H;j	H,F0;a5:C F,8a;j F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a6;C	F,J;C	H,F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a7;a6:
W(U)
a7:
W(U)

TEXT ·Fn37272(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S$1,J;w	a0;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,ab
A	l0+8(FP),F
Y	F,ac;C	32(G),H;K$8,F,F;D	F,F;C$12,J;A	J,(H)(F)
W(U)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);j 24a,F0
C	m+0(FP),F
A	40(F),J;N	J,ab;C	32(F),H
A	l0+8(FP),J
K$8,J,G;D	G,G;A(H)(G),H;N	H,ac;j	F0,H;AI$32,H,$31,G;C$1072693248,I;S	I,G;Ag	a2;V	I,G,G;AH	G,H,H;Y	H,a1;AZ	F0,F0,F1;j	g,F2;Ah	F1,F2,F1;X	a9;a1:j	·gcf64_3ff921fb54442d18(SB),F2;z	F0,F2,F2;j	·gcf64_3870000000000000(SB),F3;y	F2,F3,F1;X	a9;a2:C$1071644671,I;S	I,G;AS	a4;V$1048576,G,H;C$1044381696,G;S	G,H;AA	a3;j	F0,F1;X	a8;a3:z	F0,F0,F2;j	·gcf64_3f023de10dfdf709(SB),F3;z	F3,F2,F3;j	·gcf64_3f49efe07501b288(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_bfa48228b5688f3b(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_3fc9c1550e884455(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_bfd4d61203eb6f7d(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_3fc5555555555555(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_3fb3b8c5b12e9282(SB),F4;z	F4,F2,F4;j	·gcf64_bfe6066c1b8d0159(SB),F5;y	F5,F4,F4;z	F4,F2,F4;j	·gcf64_40002ae59c598ac8(SB),F5;y	F5,F4,F4;z	F4,F2,F4;j	·gcf64_c0033a271c8a2d4b(SB),F5;y	F5,F4,F4;z	F4,F2,F2;j$(1.0),F4;y	F4,F2,F2;Ah	F2,F3,F2;z	F2,F0,F2;y	F0,F2,F1;X	a9;a4:v$9223372036854775807,H,I;j	I,F1;j$(1.0),F2;AZ	F1,F2,F1;j$(0.5),F3;z	F1,F3,F1;j	·gcf64_3f023de10dfdf709(SB),F3;z	F1,F3,F3;j	·gcf64_3f49efe07501b288(SB),F4;y	F3,F4,F3;z	F3,F1,F3;j	·gcf64_bfa48228b5688f3b(SB),F4;y	F3,F4,F3;z	F3,F1,F3;j	·gcf64_3fc9c1550e884455(SB),F4;y	F3,F4,F3;z	F3,F1,F3;j	·gcf64_bfd4d61203eb6f7d(SB),F4;y	F3,F4,F3;z	F3,F1,F3;j	·gcf64_3fc5555555555555(SB),F4;y	F3,F4,F3;z	F3,F1,F3;j	·gcf64_3fb3b8c5b12e9282(SB),F4;z	F1,F4,F4;j	·gcf64_bfe6066c1b8d0159(SB),F5;y	F4,F5,F4;z	F4,F1,F4;j	·gcf64_40002ae59c598ac8(SB),F5;y	F4,F5,F4;z	F4,F1,F4;j	·gcf64_c0033a271c8a2d4b(SB),F5;y	F4,F5,F4;z	F4,F1,F4;y	F2,F4,F2;Ah	F2,F3,F2;FSQRTD	F1,F3;C$1072640819,I;S	I,G;Ag	a5;z	F2,F3,F1;y	F1,F3,F1;y	F1,F1,F1;j	·gcf64_bc91a62633145c07(SB),F2;y	F1,F2,F1;j	·gcf64_3ff921fb54442d18(SB),F2;AZ	F1,F2,F1;X	a6;a5:y	F3,F3,F4;z	F2,F4,F2;j	F3,G;v$-4294967296,G,G;j	G,F4;z	F4,F4,F5;AZ	F5,F1,F5;y	F4,F3,F3;Ah	F3,F5,F3;y	F4,F4,F4;j	·gcf64_3fe921fb54442d18(SB),F5;AZ	F4,F5,F4;y	F3,F3,F3;j	·gcf64_3c91a62633145c07(SB),F6;AZ	F3,F6,F3;AZ	F3,F2,F2;AZ	F2,F4,F2;y	F2,F5,F1;a6:AC$63,H,a7;j	F1,H;AN$-9223372036854775808,H,H;j	H,F1;a7:j	F1,F2;j	F0,F1;j	F2,F0;a8:j	F0,F2;j	F1,F0;j	F2,F1;a9:AU	F0,F0;w	aa;C$9221120237041090560,H;j	H,F1;aa:j	F1,F0;C F,8a;j F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,ab;C	F,J;C	H,F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Y	G,ac;ab:
W(U)
ac:
W(U)

TEXT ·Fn37273(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S$1,J;w	a0;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,a9
A	l0+8(FP),F
Y	F,aa;C	32(G),H;K$8,F,F;D	F,F;C$12,J;A	J,(H)(F)
W(U)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);j 24a,F0
C	m+0(FP),F
A	40(F),J;N	J,a9;C	32(F),H
A	l0+8(FP),J
K$8,J,G;D	G,G;A(H)(G),H;N	H,aa;j	F0,H;AI$32,H,$31,G;C$1072693248,I;S	I,G;Ag	a3;V	I,G,G;AH	G,H,G;Y	G,a1;AZ	F0,F0,F1;j	g,F2;Ah	F1,F2,F1;X	a7;a1:AK$63,H,a2;j	g,F1;X	a7;a2:j	·gcf64_400921fb54442d18(SB),F1;X	a7;a3:C$1071644671,I;S	I,G;AS	a5;C$1012924417,H;S	H,G;AA	a4;j	·gcf64_3ff921fb54442d18(SB),F1;X	a7;a4:z	F0,F0,F2;j	·gcf64_3f023de10dfdf709(SB),F3;z	F3,F2,F3;j	·gcf64_3f49efe07501b288(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_bfa48228b5688f3b(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_3fc9c1550e884455(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_bfd4d61203eb6f7d(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_3fc5555555555555(SB),F4;y	F4,F3,F3;z	F3,F2,F3;j	·gcf64_3fb3b8c5b12e9282(SB),F4;z	F4,F2,F4;j	·gcf64_bfe6066c1b8d0159(SB),F5;y	F5,F4,F4;z	F4,F2,F4;j	·gcf64_40002ae59c598ac8(SB),F5;y	F5,F4,F4;z	F4,F2,F4;j	·gcf64_c0033a271c8a2d4b(SB),F5;y	F5,F4,F4;z	F4,F2,F2;j$(1.0),F4;y	F4,F2,F2;Ah	F2,F3,F2;z	F2,F0,F2;j	·gcf64_3c91a62633145c07(SB),F3;AZ	F2,F3,F2;AZ	F0,F2,F2;j	·gcf64_3ff921fb54442d18(SB),F3;y	F2,F3,F1;X	a7;a5:AC$63,H,a6;j$(1.0),F2;y	F0,F2,F3;j$(0.5),F4;z	F4,F3,F3;j	·gcf64_3f023de10dfdf709(SB),F4;z	F4,F3,F4;j	·gcf64_3f49efe07501b288(SB),F5;y	F5,F4,F4;z	F4,F3,F4;j	·gcf64_bfa48228b5688f3b(SB),F5;y	F5,F4,F4;z	F4,F3,F4;j	·gcf64_3fc9c1550e884455(SB),F5;y	F5,F4,F4;z	F4,F3,F4;j	·gcf64_bfd4d61203eb6f7d(SB),F5;y	F5,F4,F4;z	F4,F3,F4;j	·gcf64_3fc5555555555555(SB),F5;y	F5,F4,F4;z	F4,F3,F4;j	·gcf64_3fb3b8c5b12e9282(SB),F5;z	F5,F3,F5;j	·gcf64_bfe6066c1b8d0159(SB),F6;y	F6,F5,F5;z	F5,F3,F5;j	·gcf64_40002ae59c598ac8(SB),F6;y	F6,F5,F5;z	F5,F3,F5;j	·gcf64_c0033a271c8a2d4b(SB),F6;y	F6,F5,F5;z	F5,F3,F5;y	F2,F5,F2;Ah	F2,F4,F2;FSQRTD	F3,F3;z	F2,F3,F2;j	·gcf64_bc91a62633145c07(SB),F4;y	F2,F4,F2;y	F2,F3,F2;j	·gcf64_3ff921fb54442d18(SB),F3;AZ	F2,F3,F2;y	F2,F2,F1;X	a7;a6:j$(1.0),F1;AZ	F0,F1,F2;j$(0.5),F3;z	F2,F3,F2;j	·gcf64_3f023de10dfdf709(SB),F3;z	F2,F3,F3;j	·gcf64_3f49efe07501b288(SB),F4;y	F3,F4,F3;z	F3,F2,F3;j	·gcf64_bfa48228b5688f3b(SB),F4;y	F3,F4,F3;z	F3,F2,F3;j	·gcf64_3fc9c1550e884455(SB),F4;y	F3,F4,F3;z	F3,F2,F3;j	·gcf64_bfd4d61203eb6f7d(SB),F4;y	F3,F4,F3;z	F3,F2,F3;j	·gcf64_3fc5555555555555(SB),F4;y	F3,F4,F3;z	F3,F2,F3;j	·gcf64_3fb3b8c5b12e9282(SB),F4;z	F2,F4,F4;j	·gcf64_bfe6066c1b8d0159(SB),F5;y	F4,F5,F4;z	F4,F2,F4;j	·gcf64_40002ae59c598ac8(SB),F5;y	F4,F5,F4;z	F4,F2,F4;j	·gcf64_c0033a271c8a2d4b(SB),F5;y	F4,F5,F4;z	F4,F2,F4;y	F1,F4,F1;Ah	F1,F3,F1;FSQRTD	F2,F3;z	F1,F3,F1;j	F3,H;v$-4294967296,H,H;j	H,F4;z	F4,F4,F5;AZ	F5,F2,F2;y	F4,F3,F3;Ah	F3,F2,F2;y	F1,F2,F1;y	F4,F1,F1;y	F1,F1,F1;a7:AU	F0,F0;w	a8;C$9221120237041090560,H;j	H,F1;a8:j	F1,F0;C F,8a;j F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,a9;C	F,J;C	H,F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Y	G,aa;a9:
W(U)
aa:
W(U)

TEXT ·Fn37274(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S$1,J;w	a0;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,ae
A	l0+8(FP),F
Y	F,af;C	32(G),H;K$8,F,F;D	F,F;C$12,J;A	J,(H)(F)
W(U)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);j 24a,F0
C	m+0(FP),F
A	40(F),J;N	J,ae;C	32(F),H
A	l0+8(FP),J
K$8,J,G;D	G,G;A(H)(G),G;N	G,af;j	F0,G;AI$32,G,$31,I;C$1141899264,L;S	L,I;Ag	a2;AU	F0,F0;w	a1;j	F0,F1;X	ab;a1:v$-9223372036854775808,G,H;C$4609753056924675352,G;AH	G,H,H;j	H,F1;X	ac;a2:C$1071382527,L;S	L,I;AS	a4;C$1044381696,O;S	O,I;Ag	a3;S	L,I;j	F0,F1;C$-1,I;X	a8;a3:j	F0,F1;X	ab;a4:v$9223372036854775807,G,O;j	O,F1;C$1072889855,O;S	O,I;AS	a6;C$1072037887,O;S	O,I;AS	a5;y	F1,F1,F2;j$(-1.0),F3;y	F2,F3,F2;j	·gcf64_4000000000000000(SB),F3;y	F1,F3,F1;Ah	F1,F2,F1;S	L,I;C	g,I;j	F1,F2;j	F0,F1;j	F2,F0;X	a8;a5:j$(-1.0),F2;y	F1,F2,F2;j$(1.0),F3;y	F1,F3,F1;Ah	F1,F2,F1;S	L,I;C$1,I;j	F1,F2;j	F0,F1;j	F2,F0;X	a8;a6:C$1073971199,O;S	O,I;AS	a7;j$(-1.5),F2;y	F1,F2,F2;j$(1.5),F3;z	F1,F3,F1;j$(1.0),F3;y	F1,F3,F1;Ah	F1,F2,F1;S	L,I;C$2,I;j	F1,F2;j	F0,F1;j	F2,F0;X	a8;a7:j$(-1.0),F2;Ah	F1,F2,F1;S	L,I;C$3,I;j	F1,F2;j	F0,F1;j	F2,F0;a8:z	F0,F0,F2;z	F2,F2,F3;j	·gcf64_bfa2b4442c6a6c2f(SB),F4;z	F3,F4,F4;j	·gcf64_bfadde2d52defd9a(SB),F5;y	F4,F5,F4;z	F3,F4,F4;j	·gcf64_bfb3b0f2af749a6d(SB),F5;y	F4,F5,F4;z	F3,F4,F4;j	·gcf64_bfbc71c6fe231671(SB),F5;y	F4,F5,F4;z	F3,F4,F4;j	·gcf64_bfc999999998ebc4(SB),F5;y	F4,F5,F4;z	F3,F4,F4;j	·gcf64_3f90ad3ae322da11(SB),F5;z	F3,F5,F5;j	·gcf64_3fa97b4b24760deb(SB),F6;y	F5,F6,F5;z	F3,F5,F5;j	·gcf64_3fb10d66a0d03d51(SB),F6;y	F5,F6,F5;z	F3,F5,F5;j	·gcf64_3fb745cdc54c206e(SB),F6;y	F5,F6,F5;z	F3,F5,F5;j	·gcf64_3fc24924920083ff(SB),F6;y	F5,F6,F5;z	F3,F5,F3;j	·gcf64_3fd555555555550d(SB),F5;y	F3,F5,F3;z	F2,F3,F2;AS	a9;y	F4,F2,F2;z	F2,F0,F2;AZ	F2,F0,F2;j	F1,F0;j	F2,F1;X	ac;a9:s	·_consts+1656(SB),(L,O);K	I<<3,L,L;D	L,L;j(H)(L),F3;K	I<<3,O,I;D	I,I;j(H)(I),F5;y	F4,F2,F2;z	F2,F0,F2;AZ	F5,F2,F2;AZ	F0,F2,F2;AZ	F2,F3,F2;AC$63,G,aa;j	F2,H;AN$-9223372036854775808,H,H;j	H,F2;aa:j	F2,F0;ab:j	F0,F2;j	F1,F0;j	F2,F1;ac:AU	F0,F0;w	ad;C$9221120237041090560,H;j	H,F1;ad:j	F1,F0;C F,8a;j F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,ae;C	F,J;C	H,F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Y	G,af;ae:
W(U)
af:
W(U)

TEXT ·Fn37276(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S$1,J;w	a0;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;N	I,ac
A	l0+8(FP),F
Y	F,ad;C	32(G),H;K$8,F,F;D	F,F;C$12,J;A	J,(H)(F)
W(U)
a0:C F,8a;A H,16a;M ·gcasmFwdFn16147(SB);j 24a,F0
C	m+0(FP),F
A	40(F),J;N	J,ac;C	32(F),J
A	l0+8(FP),G
K$8,G,I;D	I,I;A(J)(I),I;N	I,ad;j	F0,I;AI$52,I,$11,L;V$969,L,O;S$63,O;Ag	a2;S$969,L;AA	a1;j$(1.0),F1;X	aa;a1:S$1033,L;AA	a6;C	g,L;a2:s	·_consts+1672(SB),(H,I);j(J)(H),F1;j(J)(I),F2;s	·_consts+1688(SB),(H,I);j(J)(H),F3;j(J)(I),F4;s	·_consts+1704(SB),(H,I);j(J)(H),F5;j(J)(I),F6;s	·_consts+1720(SB),(H,I);j(J)(H),F7;j(J)(I),F8;s	·_consts+1736(SB),(H,I);z	F1,F0,F1;y	F2,F1,F1;AZ	F2,F1,F2;z	F2,F3,F3;z	F2,F4,F2;y	F2,F0,F2;y	F3,F2,F2;z	F2,F2,F3;z	F3,F3,F4;z	F2,F5,F5;y	F6,F5,F5;z	F4,F5,F4;z	F2,F7,F5;y	F8,F5,F5;z	F3,F5,F3;j	F1,O;Al$4,O,$7,Z;K	H,Z,H;D	H,H;j(J)(H),F1;K	I,Z,H;D	H,H;C(J)(H),H;y	F2,F1,F1;y	F3,F1,F1;y	F4,F1,F1;K	O<<45,H,H;N	L,a5;AK$31,O,a3;C$4544132024016830464,J;V	J,H,H;j	H,F2;z	F1,F2,F1;y	F1,F2,F1;j	·gcf64_7f00000000000000(SB),F2;z	F1,F2,F1;X	aa;a3:C$4602678819172646912,J;K	J,H,H;j	H,F2;z	F1,F2,F1;y	F1,F2,F3;j$(1.0),F4;AU	F4,F3;BPL	a4;y	F3,F4,F5;AZ	F3,F2,F2;y	F1,F2,F1;AZ	F5,F4,F2;y	F3,F2,F2;y	F2,F1,F1;y	F1,F5,F1;j$(-1.0),F2;y	F1,F2,F3;a4:j	·gcf64_0010000000000000(SB),F2;z	F3,F2,F1;X	aa;a5:j	H,F2;z	F1,F2,F3;y	F3,F2,F1;X	aa;a6:C$4503599627370496,J;CMN	J,I;n	a7;j	g,F1;X	aa;a7:S$2047,L;n	a8;j$(1.0),F2;y	F0,F2,F1;X	aa;a8:j	F0,64a;AC$63,I,a9;C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn37870(SB);j 24a,F0
C	m+0(FP),F
A	l0+8(FP),G
j	F0,F1;j	64a,F0;X	aa;a9:C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn37871(SB);j 24a,F0
C	m+0(FP),F
A	l0+8(FP),G
j	F0,F1;j	64a,F0;aa:AU	F0,F0;w	ab;C$9221120237041090560,H;j	H,F1;ab:j	F1,F0;C F,8a;j F0,16a;M ·gcasmFwdFn16173(SB);A 24a,F
C	m+0(FP),H
A	40(H),J;N	J,ac;C	F,J;C	H,F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;Y	G,ad;ac:
W(U)
ad:
W(U)

TEXT ·Fn37349(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a5
C	F,m+0(FP)
A	H,l0+8(FP)
N	J,a2;C	32(F),J;K$12,H,G;D	G,G;A(J)(G),G;Y	G,a0;D	G,G;A(J)(G),G;Y	G,a0;K$72,G,G;D	G,G;A(J)(G),J;N	J,a1;a0:C$9844351,H;C F,8a;A H,16a;M ·gcasmFwdFn16175(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3
A	l0+8(FP),H
C	F,G;C	J,F;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;N	G,a3;X	a5;a1:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn16175(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3
A	l0+8(FP),H
C	F,G;C	J,F;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16145(SB)
C	m+0(FP),G
A	40(G),G;N	G,a3
W(U)
a2:C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn16139(SB)
C	m+0(FP),G
A	40(G),I;Y	I,a4;a3:
W(U)
a4:C	32(G),F
A	l0+8(FP),H
K$8,H,H;D	H,H;C$12,J;A	J,(F)(H)
W(U)
a5:
W(U)

TEXT ·Fn37377(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),J;K$8,H,G;D	G,G;C(J)(G),I;CBZ	I,a1;C	G,64a;C	g,I;C	g,L;X	a4;a0:
W(U)
a1:D	H,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
K$72,H,G;D	G,G;A(J)(G),G;Y	G,a2;A	G,52a;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;A	52a,G;K$12,G,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),H
a2:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB);X	a0;a3:A	48a,O;K$16,O,O
A	l0+8(FP),H
C	O,I;C	G,L;a4:A	I,48a;C	L,56a;D	H,G;A(J)(G),J;K	J,I,H;C F,8a;A H,16a;M ·gcasmFwdFn37392(SB)
C	m+0(FP),F
A	40(F),J;N	J,a5;C	32(F),J;C	56a,G;K$1,G,G;C	64a,I;C(J)(I),L;r	G,L;AS	a3
A	l0+8(FP),H
X	a1;a5:
W(U)

TEXT ·Fn3739(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;V$32,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),G;A	48a,I;V$12,I,L;D	L,L;C$8876453,O;A	O,(G)(L);V$16,I,L;D	L,L;C$8466352,O;A	O,(G)(L);V$16,I,J;C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,I;V$28,I,I;D	I,I;C$9432926,L;A	L,(G)(I);A	52a,J;D	J,I;C$8741275,L;A	L,(G)(I);C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),H
A	40(H),J;Y	J,a1;a0:
W(U)
a1:A	48a,F;A	F,80(H)
W(U)

TEXT ·Fn3741(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	H,a4;N	J,a0;C$7,H;X	a2;a0:N	G,a1;C$7,H;X	a2;a1:
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),I;K$12,H,L;D	L,L;A	G,(I)(L);K$4,H,L;D	L,L;A	J,(I)(L);K$8,H,L;D	L,L;A	g,(I)(L);Au	G,J,J;AY$2,J,H;C F,8a;A H,16a;M ·gcasmFwdFn4327(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),H
A	l0+8(FP),J
D	J,J;A	F,(H)(J);S$0,F;C$2,H;u	EQ,H,g,H;a2:C	H,F
A F,r0+24(FP)
W(U)
a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C$3,F
A F,r0+24(FP)
W(U)

TEXT ·Fn37434(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),G
A l3+24(FP),I
l(F),AD;AC$63,G,a0;Y	I,a5;C	32(F),H;K$4,I,J;D	J,J;A	g,(H)(J);D	I,J;C$20,G;A	G,(H)(J);X	a5;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
C	G,l2+16(FP)
A	I,l3+24(FP)
C F,8a;Q(H,J),16a;C G,24a;M ·gcasmFwdFn37497(SB);C 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a7;C	32(I),J;AC$63,F,a3
A	l0+8(FP),F
N	F,a1
A	l3+24(FP),F
Y	F,a5;D	F,H;C$18,G;A	G,(J)(H);C	g,G;X	a2;a1:C	F,H;C	I,F;C F,8a;A H,16a;M ·gcasmFwdFn37471(SB);A 24a,F
A	l3+24(FP),H
Y	H,a5
C	m+0(FP),G
C	32(G),J;D	F,G;A(J)(G),G;D	H,I;A	G,(J)(I);K$4,F,G;D	G,G;A(J)(G),G;C	H,F;a2:K$4,F,H;D	H,H;A	G,(J)(H);X	a5;a3:
C	l2+16(FP),H
r	H,F;Ag	a4;C	g,F;X	a6;a4:
A	l3+24(FP),F
Y	F,a5;K$4,F,H;D	H,H;A	g,(J)(H);D	F,H;C$17,G;A	G,(J)(H);a5:C$-1,F;a6:
A F,r0+32(FP)
W(U)
a7:C	g,F
A F,r0+32(FP)
W(U)

TEXT ·Fn37448(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;N	H,a0;C$-1,F;X	a4;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
C	32(F),J;K$28,H,G;D	G,G;C	G,88a;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l1+12(FP),H
Y	H,a1;D	H,G;f(J)(G),G;N	G,a2;a1:C	88a,H;A	g,(J)(H);C	g,F;X	a4;a2:C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	F,76a;K$1,F,H;A	H,80a
C	m+0(FP),F
C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;Y	F,a3;A	76a,I;AM$1,I;w	a3;A	F,84a;C	G,96a;C	F,H;A	80a,G;C	J,F
A	l1+12(FP),J
C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	84a,F;C	96a,G;a3:C	88a,H;A	F,(G)(H);Y	F,a5;C	g,F;a4:
A F,r0+16(FP)
W(U)
a5:
A	l0+8(FP),H
AM$8,H;w	a6;K$8,H,J;K$12,H,H;D	H,H;A	g,(G)(H);D	J,H;C$14,J;A	J,(G)(H);a6:C$-1,F
A F,r0+16(FP)
W(U)

TEXT ·Fn37566(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C l2+16(FP),G
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a7;a0:C	32(F),L;V$32,I,I;A	I,80(F);K$132,H,I;D	I,I;A(L)(I),I;Y	I,a1;C	F,I;C$8,F;X	a3;a1:K$16,H,I;D	I,I;A(L)(I),I;N	I,a2;C	F,I;C$8,F;X	a3;a2:D	H,O;s	56(F),(Z,d);A(L)(O),H;r	d,I;AA	a6;K	I<<4,Z,I;s(I),(I,q);C	Ty20(SB),L;r	L,I;n	a5
C	F,m+0(FP)
C(q),I;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a4;a3:A	80(I),H;K$32,H,H;A	H,80(I)
A F,r0+24(FP)
W(U)
a4:C	g,F
A F,r0+24(FP)
W(U)
a5:C	I,F;C	L,H;C	Ty1(SB),J;M	Tsig(SB);a6:M	Tbnd(SB);a7:AE$0;X	a7

TEXT ·Fn37567(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),G;A	96(F),L;V	L,G,L;S$65536,L;AJ	a0;M Hp12(SB);X	a8;a0:C	32(F),L;V$32,G,G;A	G,80(F);K$12,H,G;D	G,G;A(L)(G),G;N	G,a1;C$11,H;X	a5;a1:D	H,O;s	56(F),(Z,d);A(L)(O),L;r	d,G;AA	a7;K	G<<4,Z,G;s(G),(G,q);C	Ty0(SB),O;r	O,G;n	a6
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	I,l3+20(FP)
C(q),G;C	L,H;C	I,J;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a4
A	l0+8(FP),I
K$112,I,H
A	l3+20(FP),I
K$16,I,I;C	G,F
A	l1+12(FP),J
C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37546(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a3;a2:C	g,F
A F,r0+24(FP)
W(U)
a3:C	I,G;a4:C	F,H;C	G,F;a5:A	80(F),J;K$32,J,J;A	J,80(F);C	H,F
A F,r0+24(FP)
W(U)
a6:C	G,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:AE$0;X	a8

TEXT ·Fn37590(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	96(F),L;V	L,I,L;S$65536,L;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	32(F),L;V$32,I,I;A	I,80(F);K$20,H,I;D	I,I;A(L)(I),I;Y	I,a1;C	I,H;C F,8a;Q(H,J),16a;A G,24a;M ·Fn37590(SB)
C	m+0(FP),F
A	40(F),I;N	I,a3;C	32(F),L
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
a1:K$24,H,I;D	I,I;A(L)(I),I;Y	I,a2;C	I,H;C F,8a;Q(H,J),16a;A G,24a;M ·Fn37590(SB)
C	m+0(FP),F
A	40(F),I;N	I,a3
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
a2:s	56(F),(I,L);A	G,G;r	L,G;AA	a5;K	G<<4,I,G;s(G),(G,q);C	Ty6(SB),I;r	I,G;n	a4;C(q),G;M(G)
C	m+0(FP),G
A	40(G),I;N	I,a3;A	80(G),F;K$32,F,F;A	F,80(G)
W(U)
a3:
W(U)
a4:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn37670(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;S$224,J;AS	a0;C	32(F),G;K$20,H,I;D	I,I;K$16,H,L;D	L,L;K$12,H,H;D	H,H;D	J,O;Al$32,J,$32,Z;C$1813430637,d;AL	O,d,O;V	O,Z,Z;K	Z>>1,O,O;AB$37,O,O;C$-45,Z;An	Z,J,O,J;v$255,J,Z;v$255,J,J;C$3817748708,d;AL	d,J,J;NEG	J>>35,d;K	d<<3,d,d;K	d,Z,Z;K	J>>35,Z,d;AB$35,J,J;A	O,(G)(I);A	J,(G)(L);A	Z,(G)(H);S$4,d;AG	HI,H;X	a1;a0:C$1,H;a1:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn37685(SB),$64-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
l(F),AD;Y	I,a3;S$4,I;n	a5
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C$4,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn37541(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;Y	F,a4;C	32(G),I
A	l2+16(FP),L
D	L,L;D	F,O;A(I)(L),L;A	L,(I)(O);Y	L,a0
A	l0+8(FP),H
D	H,H;A	F,(I)(H);X	a2;a0:C	F,H
A	l1+12(FP),J
C	G,F;C F,8a;Q(H,J),16a;M ·gcasmFwdFn37542(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a2;a1:C	g,F
A F,r0+24(FP)
W(U)
a2:C	g,I;a3:C	I,F
A F,r0+24(FP)
W(U)
a4:C$5,F
A F,r0+24(FP)
W(U)
a5:C$8,F
A F,r0+24(FP)
W(U)

TEXT ·Fn37738(SB),$64-40
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
A l2+24(FP),G
A	80(F),O;A	O,52a;V$16,O,Z;A	Z,80(F);s	104(F),(Z,d);C	168(Z),Z;v$255,G,I;V$8,O,L;C	J,G;C	H,J;C	F,H;C	d,F;M(Z)
C	m+0(FP),O
C	32(O),Z;v$65535,F,d;Y	d,a0;C	·_consts+800(SB),H;S$76,d;C$70,J;u	EQ,J,d,J;A	J,(Z)(H);A	52a,H;C$-1,J;X	a1;a0:A	52a,H;V$8,H,J;D	J,J;C(Z)(J),J;a1:A	H,80(O);C	J,F
C F,r0+32(FP)
W(U)

TEXT ·Fn37742(SB),$112-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;A	80(F),O;V$16,O,Z;A	Z,80(F);V$4,O,d;D	d,d;A	g,(L)(d);D	Z,Z;V$8,O,d;D	d,d;D	H,c;C$2251799814,R;AL	R,c,c;AB$51,c,c;C$1000000,R;MSUBW	c,H,R,R;C$1000,P;Au	R,P,R;C	c,(L)(Z);A	R,(L)(d);A	80(F),c;V$112,c,H;A	H,80(F);V$16,c,R;D	R,R;V$24,c,P;D	P,P;V$40,c,T;D	T,T;V$48,c,k;D	k,k;V$8,c,t;D	t,t;C	g,(L)(t);V$32,c,AT;D	AT,AT;C	g,(L)(AT);C	g,(L)(R);C	g,(L)(P);C	g,(L)(T);C	g,(L)(k);AP	g,(L)(t);C	·_consts+1752(SB),R;A(L)(R),R;A	R,(L)(AT);A(L)(d),d;C$999999999,R;S	R,d;Ak	a0;C$28,d;X	a6;a0:
C	F,m+0(FP)
A	O,72a;A	c,84a;C(L)(Z),J;AC$63,J,a1;C	g,H;X	a5;a1:A	H,80a;C	P,96a;A	d,76a;V$92,c,G;V$92,c,I;D	I,I;C	I,88a;A	g,(L)(I);C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn37734(SB)
C	m+0(FP),F
C	32(F),I;C	88a,L;A(I)(L),L;A	84a,O;V$104,O,Z;D	Z,Z;C(I)(Z),Z;v$1,Z,d;C	g,c;V	d,c,R;AN	R,Z,Z;r$0,Z;AG	NE,Z;AH	L,Z,L;Y	L,a2;C$-1,L;X	a4;a2:AC$63,R,a3;C$-1,L;X	a4;a3:A	80a,L;D	L,L;C(I)(L),L;A	76a,Z;D	Z,Z;K	Z,L,Z;r	Z,L;AG	HI,L;D	L,L;V	d,L,L;v$1,L,d;V	d,c,d;AN	d,L,L;r$0,d;C$-1,d;u	LT,d,Z,Z;r$0,L;u	NE,d,Z,L;a4:C	O,c;C	96a,P;C	L,H;C	I,L;a5:C	H,(L)(P);V$48,c,H;V$88,c,J;V$52,c,I;C$1,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn37752(SB);A 32a,F
C	m+0(FP),L
C	32(L),O;A	84a,Z;V$80,Z,d;D	d,d;AQ(O)(d),d;AH	F,d,d;v$65535,d,d;S$0,d;C$58,d;u	NE,d,g,d;C	L,F;C	Z,c;C	O,L;A	72a,O;a6:A	c,80(F);Y	d,a7;C	·_consts+800(SB),H;A	d,(L)(H);a7:A	O,80(F)
W(U)

TEXT ·Fn3775(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0
C	F,m+0(FP)
C	32(F),J;D	H,G;A(J)(G),I;Y	I,a1
A	H,l0+8(FP)
C	G,80a;X	a4;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;N	J,a2
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)
a3:
A	l0+8(FP),H
C	80a,G;A	64a,I;a4:K$16,I,L;D	L,L;A(J)(L),L;A	L,64a;D	I,O;A(J)(O),J;Y	J,a5;A	I,68a;C	O,72a;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),G;C	72a,I;A	F,(G)(I);C	J,F;A	68a,I;a5:C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J;A	64a,H;N	H,a3;C	80a,G;A	g,(J)(G)
A	l0+8(FP),H
X	a1

TEXT ·Fn37888(SB),$16-20
E
C m+0(FP),F
C l0+8(FP),H
AI$52,H,$11,J;S$1023,J;AA	a0;C	g,H;X	a3;a0:S$1075,J;Ak	a1;C$2,H;X	a3;a1:C$1075,G;V	J,G,J;D	J,J;C$1,G;AY	J,G,J;V$1,J,G;TST	H,G;w	a2;C	g,H;X	a3;a2:v	H,J,H;r$0,H;C$2,H;C$1,J;u	EQ,H,J,H;a3:C	H,F
A F,r0+16(FP)
W(U)

TEXT ·Fn37907(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a0;C	32(F),J;C$26953884,F;X	a2;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:C	G,F;a2:K$4,F,G;D	G,I;A(J)(I),I;S	I,H;u	NE,I,g,L;N	L,a1;S$0,I;u	NE,G,g,H;S$0,H;AG	NE,F
A F,r0+16(FP)
W(U)

TEXT ·Fn3792(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$4,H,L;D	L,L;A(I)(L),L;As	G,O;S	O,L;Ak	a0;C	g,F;X	a2;a0:K	L,G,G;D	H,L;A(I)(L),O;V$4,O,Z;D	Z,Z;A(I)(Z),I;S	G,I;AA	a4
C	F,m+0(FP)
C	L,64a;C	J,H;C	O,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn3781(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a1;C	g,F;X	a2;a1:C	32(I),H;C	64a,J;A	F,(H)(J);a2:
A F,r0+24(FP)
W(U)
a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C	O,F
A F,r0+24(FP)
W(U)

TEXT ·Fn37929(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;V	G,J,G;S$65536,G;AJ	a0;M Hp12(SB);X	a8;a0:
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,68a;V$16,J,J;A	J,80(F);C F,8a;A H,16a;M ·gcasmFwdFn37928(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;Y	F,a1;C	J,I;C$-1,H;A	68a,J;X	a5;a1:C	32(J),I
A	l0+8(FP),H
K$28,H,L;D	L,L;A(I)(L),I;s	56(J),(L,O);r	O,I;AA	a7;K	I<<4,L,I;s(I),(F,q);C	Ty7(SB),I;r	I,F;n	a6;C(q),I;A	68a,L;V$1,L,L;C	J,F;C	L,J;C$1,G;M(I)
C	m+0(FP),I
A	40(I),L;Y	L,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:S$1,F;w	a4;A	68a,J;C$-1,H;X	a5;a4:C	32(I),H;A	68a,J;V$1,J,G;D	G,G;f(H)(G),H;a5:A	J,80(I);C	H,F
A F,r0+16(FP)
W(U)
a6:C	I,H;C	Ty1(SB),J;M	Tsig(SB);a7:M	Tbnd(SB);a8:X	a8

TEXT ·Fn37932(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;K$68,H,L;D	L,L;A(I)(L),L;AK$31,L,a4
C	F,m+0(FP)
A	H,l0+8(FP)
C	·_consts+1768(SB),O;A(I)(O),O;C$28255056,Z;S	Z,O;w	a0;A	L,92a;C F,8a;M ·gcasmFwdFn37797(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
A	92a,L;a0:C	·_consts+1776(SB),O;A(I)(O),O;v$-1073741825,L,L;S	L,O;w	a3;K$68,H,L;D	L,Z;A(I)(Z),d;S$0,d;u	NE,d,O,c;A	c,(I)(Z);Y	d,a2;AH$1073741824,O,O;S$0,c;u	NE,c,O,d;A	d,(I)(Z);Y	c,a1;A	L,84a;C	Z,96a;A	O,76a;X	aa;a1:C$1,F;X	a7;a2:C$1,F;X	a7;a3:C	g,F;X	a7;a4:K$56,H,H;D	H,H;A(I)(H),H;a5:AC$31,H,a6;C	·_consts+800(SB),J;C$8,G;A	G,(I)(J);C$-1,H;a6:C	H,F
A F,r0+16(FP)
W(U)
a7:K$56,H,J;D	J,J;A(I)(J),J;N	F,a8;C	J,H;X	a5;a8:K$68,H,G;D	G,G;A	g,(I)(G);C	J,H;X	a5;a9:C	d,c;aa:AK$30,c,ab;AH$1073741824,c,d;A(I)(Z),R;S	R,c;u	EQ,d,R,c;A	c,(I)(Z);n	ag;X	ac;ab:C	c,d;ac:A	80(F),c;V$16,c,R;A	R,80(F);C$-100,J;X	ae;ad:K$4,J,J;ae:A(I)(Z),R;S	R,d;n	af;V$4,c,R;D	R,R;A	g,(I)(R);A(I)(Z),P;S	P,d;n	af;A	g,(I)(R);A(I)(Z),P;S	P,d;n	af;A	g,(I)(R);A(I)(Z),P;S	P,d;n	af;A	g,(I)(R);AM$4,J;n	ad;A(I)(Z),R;S	R,d;n	af;A	c,88a;A	d,80a;X	ai;af:A	c,80(F);ag:A(I)(Z),d;S$0,d;u	NE,d,O,c;A	c,(I)(Z);N	d,a9;C$1,F;X	a7;ah:A	84a,L;C	J,d;ai:C	L,H;C	d,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn38010(SB);A 32a,F
C	m+0(FP),F
C	32(F),I;C	96a,L;A(I)(L),O;A	80a,J;S	O,J;w	ah
A	l0+8(FP),H
A	84a,L;A	76a,O;C	96a,Z;A	88a,c;X	af

TEXT ·Fn38031(SB),$16-36
E
C m+0(FP),F
A l0+8(FP),H
C l1+16(FP),J
C l2+24(FP),G
A l3+32(FP),I
l(F),AD;AC$6,I,a0;V$64,I,G;D	G,G;AY	G,J,J;C	J,G;C	g,J;X	a1;a0:Y	I,a1;C$64,L;V	I,L,L;D	I,I;AY	I,G,O;D	L,L;AB	L,J,L;AY	I,J,J;AH	L,O,G;a1:C	32(F),F;D	H,I;C	J,(F)(I);K$8,H,H;D	H,H;C	G,(F)(H)
W(U)

TEXT ·Fn3804(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
l(F),AD;Y	H,a4
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;D	H,I;A(G)(I),L;Y	L,a0;C	I,64a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn3760(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),G;C	64a,I;A	F,(G)(I);C	J,F
A	l0+8(FP),H
a0:K$4,H,I;D	I,I;A(G)(I),L;Y	L,a1;C	I,64a;C	L,H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn3778(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),I;C	64a,L;A	F,(I)(L);C	G,F
A	l0+8(FP),H
C	I,G;a1:K$8,H,I;D	I,I;A(G)(I),G;Y	G,a2;C	I,64a;C	G,H;C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn3778(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),J;C	64a,I;A	F,(J)(I);C	G,F
A	l0+8(FP),H
a2:C F,8a;A H,16a;M ·gcasmFwdFn4330(SB);A 24a,F
C	m+0(FP),J
A	40(J),J;N	J,a3
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)
a4:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn3829(SB),$16-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),F;K$16,J,G;D	G,G;K$12,J,I;D	I,I;A(F)(G),L;A(F)(I),O;Y	O,a0;K$16,O,Z;D	Z,Z;A	L,(F)(Z);a0:Y	L,a1;K$12,L,L;D	L,L;A	O,(F)(L);a1:D	H,L;A(F)(L),O;S	O,J;n	a2;A(F)(I),I;A	I,(F)(L);a2:K$4,H,H;D	H,H;A(F)(H),I;S	I,J;n	a3;A(F)(G),J;A	J,(F)(H);a3:
W(U)

TEXT ·Fn3893(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
K$4,G,H;C	32(F),L;S	H,I;Ag	a0;K$1,G,I;D	I,I;f(L)(I),I;S$33,I;n	a0;K$2,G,I;D	I,I;f(L)(I),I;S$45,I;n	a0;K$3,G,I;D	I,I;f(L)(I),I;S$45,I;w	a1;a0:K$12,J,H;D	H,H;C$60,I;A	I,(L)(H);K$56,J,H;D	H,H;C$12,I;A	I,(L)(H);K$4,J,H;D	H,H;C$1,J;A	J,(L)(H);K$1,G,F
A F,r0+24(FP)
W(U)
a1:K$56,J,J;D	J,J;C$16,G;A	G,(L)(J);C	H,F
A F,r0+24(FP)
W(U)

TEXT ·Fn3906(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$12,H,G;D	G,G;C	G,80a;A(J)(G),G;A	G,64a;K$20,H,I;D	I,I;C	I,72a;A(J)(I),J;V	G,J,F;A	F,60a;C$52,H;Y H,gcasmdivs84;AM$1,H;w gcasmdivs84;At H,F,F;B gcasmdivd84;gcasmdivs84:Q(F,H),8a;M Hp283(SB);A 16a,F;gcasmdivd84:C$52,J;Au	F,J,J;A	J,68a;C$53300,G;K	G,J,J
C	m+0(FP),F
A	64a,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn4328(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;N	F,a0;C$2,F
A F,r0+16(FP)
W(U)
a0:C	32(J),H;C	80a,J;A	F,(H)(J);A	60a,J;K	F,J,J;C	72a,G;A	J,(H)(G)
A	l0+8(FP),J
K$16,J,J;D	J,J;A	68a,G;K	F,G,G;C$53300,I;K	I,G,G;A	G,(H)(J);C	g,F
A F,r0+16(FP)
W(U)
a1:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn3921(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	J,a2;Y	G,a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	32(F),L;K	J,G,O;V$1,O,O;D	O,O;f(L)(O),O;s	·_consts+168(SB),(Z,d);K	O,Z,O;D	O,O;f(L)(O),O;D	J,c;f(L)(c),c;K	Z,c,Z;D	Z,Z;f(L)(Z),Z;Au	Z,Z,Z;An	Z,G,O,O;A(L)(d),Z;N	Z,a0;C	L,80a;A	Z,72a;A	O,68a;M ·gcasmH445(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
C	80a,L;A	68a,O;A	72a,Z;a0:Y	Z,ae;C	·_consts+184(SB),d;UDIVW	Z,O,c;MSUBW	Z,O,c,O;K	O<<4,d,Z;D	Z,Z;A(L)(Z),Z;Y	Z,a4;AY$4,O,O;C$21375824,d;K	O,d,O;X	aa;a1:C	g,F;X	a3;a2:C	g,F;a3:
A F,r0+24(FP)
W(U)
a4:C	g,I;a5:N	I,a8;C	·_consts+200(SB),O;A(L)(O),L;C	G,I;C	J,G;C	L,J;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn3771(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a7;N	F,a6;C	g,F;X	a3;a6:C	32(L),H;K$28,F,J;D	J,J;A	F,(H)(J);X	a3;a7:C	g,F
A F,r0+24(FP)
W(U)
a8:K$4,I,H;D	H,H;A(L)(H),F
A F,r0+24(FP)
W(U)
a9:AY$4,O,d;C$21375808,c;K	d,c,O;aa:K$8,O,d;D	d,d;A(L)(d),d;S	d,G;w	ab;AA	ac;X	a4;ab:A	O,76a;C	Z,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn3799(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;N	F,ad;C	I,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	76a,O;ac:K$12,O,O;D	O,O;A(L)(O),O;C	·_consts+192(SB),Z;K	O<<4,Z,Z;D	Z,Z;A(L)(Z),Z;N	Z,a9;X	a4;ad:C	I,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	76a,I;X	a5;ae:M	Tdiv(SB);AE$0

TEXT ·Fn4038(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;K$24,H,J;D	J,J;A(F)(J),J;Y	J,a1;K$8,H,J;D	J,J;A(F)(J),J;K$12,H,G;D	G,G;A(F)(G),I;K$3,I,L;S	L,J;AA	a0
W(U)
a0:K$4,H,H;D	H,H;A(F)(H),H;K	I,H,H;C	·_consts+208(SB),J;f(F)(J),J;K$2,H,I;D	I,I;l	J,(F)(I);C	·_consts+216(SB),J;AQ(F)(J),J;D	H,H;AP	J,(F)(H);A(F)(G),H;K$3,H,H;A	H,(F)(G)
W(U)
a1:
W(U)

TEXT ·Fn408(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;C	·_consts+24(SB),I;f(G)(I),I;Y	I,a0;C	·_consts+32(SB),I;A	g,(G)(I);C	·_consts+40(SB),I;C$10313,L;A	L,(G)(I);C	·_consts+48(SB),I;A	g,(G)(I);C	·_consts+56(SB),I;A	g,(G)(I);a0:
C	F,m+0(FP)
C	·_consts+64(SB),I;f(G)(I),I;Y	I,a1;C$27964192,H;C F,8a;A H,16a;M ·gcasmFwdFn13313(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),G;s	·_consts+72(SB),(I,L);A(G)(I),I;A	I,(G)(L);C	·_consts+64(SB),I;l	g,(G)(I);a1:C	·_consts+88(SB),I;D(G)(I),J;C$28010096,H;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;N	G,a2
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn4152(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$20,H,L;D	L,L;A(I)(L),L;K$16,H,O;D	O,O;C	O,88a;A(I)(O),I;V	I,L,I;A	I,76a;C	J,H;C	G,J;C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn3788(SB);A 32a,F
C	m+0(FP),F
A	40(F),I;N	I,a2;C	32(F),I
A	l1+12(FP),L
D	L,O;A(I)(O),H;Y	H,a1;A	76a,J;Y	J,a0;C	I,96a;C	O,80a;C	88a,L;A(I)(L),I;C	J,G;C	I,J;C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	76a,J;C	96a,I
A	l1+12(FP),L
C	80a,O;a0:A(I)(O),H;K	J,H,H;D	H,H;l	g,(I)(H);K$4,L,H;D	H,H;A	J,(I)(H);C	g,F
A F,r0+24(FP)
W(U)
a1:C$2,F
A F,r0+24(FP)
W(U)
a2:C	g,F
A F,r0+24(FP)
W(U)

TEXT ·Fn4211(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;D	J,I;f(G)(I),I;S$47,I;w	a1;C	·_consts+224(SB),L;K	I<<2,L,I;D	I,I;A(G)(I),I;S$255,I;w	a0;D	H,I;C$3140,L;A	L,(G)(I);K$68,H,I;D	I,I;A(G)(I),I;K$64,H,L;D	L,L;A(G)(L),L;K$100,H,H;D	H,H;V	L,I,I;A	I,(G)(H);C	J,F
A F,r0+24(FP)
W(U)
a0:D	H,H;C$3138,I;A	I,(G)(H);C	J,F
A F,r0+24(FP)
W(U)
a1:D	H,H;C$3139,I;A	I,(G)(H);K$1,J,F
A F,r0+24(FP)
W(U)

TEXT ·Fn423(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),Z;A	80(F),d;A	d,84a;V$16,d,c;A	c,80(F);V$4,d,c;D	c,c;A	G,(Z)(c);N	H,a0;C	g,Z;C	g,R;X	a2;a0:K$36,H,c;D	c,c;A(Z)(c),c;N	c,a1;C	g,R;C	g,Z;X	a2;a1:K$32,c,R;D	R,R;K$28,c,c;D	c,c;A(Z)(R),R;A(Z)(c),Z;a2:
C	F,m+0(FP)
C	G,I;C	Z,L;C	R,O;C	J,G;C	H,J;C$1,H;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn421(SB)
C	m+0(FP),Z
A	40(Z),d;Y	d,a3
W(U)
a3:A	84a,F;A	F,80(Z)
W(U)

TEXT ·Fn4235(SB),$16-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),G;K$64,H,I;D	I,I;K$128,H,L;D	L,L;f(G)(L),L;A(G)(I),I;Y	L,a0;K$80,H,L;D	L,L;A(G)(L),L;X	a1;a0:C	J,L;a1:K$68,H,O;D	O,O;A	I,(G)(O);D	H,I;C$3164,O;A	O,(G)(I);K$32,H,I;D	I,I;A(G)(I),I;D	I,O;A	L,(G)(O);K$84,H,H;D	H,H;C(G)(H),H;K$8,I,L;D	L,L;C	H,(G)(L);K$40,I,H;D	H,H;C$2,I;A	I,(G)(H);C	J,F
A F,r0+24(FP)
W(U)

TEXT ·Fn424(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),Z;A	80(F),d;A	d,84a;V$16,d,c;A	c,80(F);V$4,d,c;D	c,c;A	G,(Z)(c);N	H,a0;C	g,Z;C	g,R;X	a2;a0:K$36,H,c;D	c,c;A(Z)(c),c;N	c,a1;C	g,R;C	g,Z;X	a2;a1:K$32,c,R;D	R,R;K$28,c,c;D	c,c;A(Z)(R),R;A(Z)(c),Z;a2:
C	F,m+0(FP)
C	G,I;C	Z,L;C	R,O;C	J,G;C	H,J;C$2,H;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;M ·gcasmFwdFn421(SB)
C	m+0(FP),Z
A	40(Z),d;Y	d,a3
W(U)
a3:A	84a,F;A	F,80(Z)
W(U)

TEXT ·Fn4262(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;K$16,H,J;D	J,J;A(F)(J),J;Y	J,a0;K$8,J,J;D	J,J;A	g,(F)(J);a0:K$20,H,J;D	J,J;A(F)(J),J;Y	J,a1;K$8,J,J;D	J,J;A	g,(F)(J);a1:K$24,H,J;D	J,J;A(F)(J),J;Y	J,a2;K$8,J,J;D	J,J;A	g,(F)(J);a2:K$28,H,J;D	J,J;A(F)(J),J;Y	J,a3;K$8,J,J;D	J,J;A	g,(F)(J);a3:K$36,H,J;D	J,J;A(F)(J),J;Y	J,a4;K$8,J,J;D	J,J;A	g,(F)(J);a4:K$56,H,J;D	J,J;C	g,(F)(J);K$48,H,J;D	J,J;C$3181,G;A	G,(F)(J);K$40,H,J;D	J,J;C$256,G;AP	G,(F)(J);K$12,H,J;D	J,J;A	g,(F)(J);K$4,H,H;D	H,H;C	g,(F)(H)
W(U)

TEXT ·Fn4326(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;Y	J,a2;Y	G,a1
C	F,m+0(FP)
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	32(F),L;K	J,G,O;V$1,O,O;D	O,O;f(L)(O),O;C	·_consts+168(SB),Z;K	O,Z,O;D	O,O;f(L)(O),O;D	J,d;f(L)(d),d;K	Z,d,Z;D	Z,Z;f(L)(Z),Z;C	·_consts+232(SB),d;Au	Z,Z,Z;An	Z,G,O,O;A(L)(d),Z;N	Z,a0;C	L,80a;A	Z,72a;A	O,68a;M ·gcasmH445(SB)
C	m+0(FP),F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
C	80a,L;A	68a,O;A	72a,Z;a0:Y	Z,ae;C	·_consts+240(SB),d;UDIVW	Z,O,c;MSUBW	Z,O,c,O;K	O<<4,d,Z;D	Z,Z;A(L)(Z),Z;Y	Z,a4;AY$4,O,O;C$21699216,d;K	O,d,O;X	aa;a1:C	g,F;X	a3;a2:C	g,F;a3:
A F,r0+24(FP)
W(U)
a4:C	g,I;a5:N	I,a8;C	·_consts+200(SB),O;A(L)(O),L;C	G,I;C	J,G;C	L,J;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn3771(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;N	O,a7;S$9,F;AA	a6;C	g,F;X	a3;a6:C	32(L),H;K$28,F,J;D	J,J;A	F,(H)(J);X	a3;a7:C	g,F
A F,r0+24(FP)
W(U)
a8:K$4,I,H;D	H,H;A(L)(H),F
A F,r0+24(FP)
W(U)
a9:AY$4,O,d;C$21699200,c;K	d,c,O;aa:K$8,O,d;D	d,d;A(L)(d),d;S	d,G;w	ab;AA	ac;X	a4;ab:A	O,76a;C	Z,H;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn3799(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;N	F,ad;C	I,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	76a,O;ac:K$12,O,O;D	O,O;A(L)(O),O;C	·_consts+248(SB),Z;K	O<<4,Z,Z;D	Z,Z;A(L)(Z),Z;N	Z,a9;X	a4;ad:C	I,F
A	l0+8(FP),H
A	l1+12(FP),J
A	l2+16(FP),G
A	76a,I;X	a5;ae:M	Tdiv(SB);AE$0

TEXT ·Fn4344(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),L;A	96(F),O;V	O,L,O;S$65536,O;Av	a7
C	F,m+0(FP)
C	32(F),O;V$32,L,Z;A	Z,80(F);K$4,G,d;D	d,d;A(O)(d),c;C	·_consts+256(SB),R;K	c,R,c;D	c,c;V$48,L,R;V$36,L,L;D	L,L;A(O)(c),c;A	R,80(F);A	H,(O)(L);AC$2,c,a4;S$5,J;Ag	a1;K$12,H,R;D	R,R;A(O)(R),R;S$45,R;w	a0;K$16,H,R;D	R,R;A(O)(R),R;S$45,R;n	a2;C	g,I;X	a9;a0:C	g,I;X	a9;a1:Y	J,ae;a2:D	H,R;A(O)(R),R;S$45,R;w	a3;K	J<<2,H,R;V$4,R,R;D	R,R;A(O)(R),R;S$45,R;n	a5;C	g,I;X	a9;a3:C	g,I;X	a9;a4:S$4,J;Ag	a5;D	H,R;A(O)(R),R;AH$32,R,R;S$120,R;n	a5;K$4,H,R;D	R,R;A(O)(R),R;AH$32,R,R;S$110,R;n	a5;K$8,H,R;D	R,R;A(O)(R),R;S$45,R;n	a5;K$12,H,R;D	R,R;A(O)(R),R;S$45,R;w	a6;a5:AY$2,J,R;Y	R,ae
A	H,l0+8(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
A	Z,68a;C	d,80a;A	c,64a;C	L,72a;C	H,I;X	ag;a6:C	g,I;X	a9;a7:M Hp12(SB);a8:AE$0;X	a8;a9:A	Z,80(F);Y	I,aa;D	G,L;A(O)(L),L;s	56(F),(Z,c);A(O)(d),G;r	c,L;AA	ad;K	L<<4,Z,L;s(L),(L,q);C	Ty13(SB),O;r	O,L;n	ac;C(q),L;C	g,I;M(L)
C	m+0(FP),L
A	40(L),O;Y	O,ab;C	g,F
A F,r0+24(FP)
W(U)
aa:C	F,L;C$11,F;ab:A	80(L),H;K$32,H,H;A	H,80(L)
A F,r0+24(FP)
W(U)
ac:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);ad:M	Tbnd(SB);ae:C$1,I;X	a9;af:C	J,F;C	Z,J;C	H,I;A	68a,Z;C	80a,d;A	64a,c;C	O,H;C	G,O
A	l2+16(FP),G
ag:K$4,H,R;A	R,(O)(L);D	H,R;A(O)(R),H;S$46,H;w	am;C F,8a;A H,16a;M ·gcasmFwdFn4351(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;S$1,F;n	ah;A	64a,F;AC$5,F,ai;X	aj;ah:S$5,F;n	al;A	64a,F;ai:C	72a,L;A(G)(L),O
A	l0+8(FP),H
A	l1+12(FP),Z
K	Z<<2,H,d;S	d,O;Ag	af;X	ak;aj:C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,Z;C	80a,d;C	G,O;C	g,I
A	l2+16(FP),G
X	a9;ak:C	J,F;C	Z,J;A	68a,Z;C	80a,d;C	G,O
A	l2+16(FP),G
X	ae;al:C	J,F
A	l0+8(FP),H
A	l1+12(FP),J
A	68a,Z;C	80a,d;C	G,O;C	g,I
A	l2+16(FP),G
X	a9;am:C	I,H;C	g,I;X	a9

TEXT ·Fn4357(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
l(F),AD;C	L,O;C$27,Z;C	I,L;C	G,I;C	J,G;C	H,J;C$28081424,H;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn4355(SB);A 48a,F
C	m+0(FP),d
A	40(d),c;N	c,a1;Y	F,a4;C	32(d),J;C	·_consts+264(SB),G;A(J)(G),H
A	l0+8(FP),G
S	H,G;w	a4;N	H,a0;C	g,H;X	a3;a0:A	F,96a;A	H,100a;C	d,F;C F,8a;A H,16a;M ·gcasmFwdFn4356(SB)
C	m+0(FP),F
A	40(F),J;N	J,a1;C	32(F),G;A	100a,J;K$84,J,I;D	I,I;A(G)(I),H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn3782(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;Y	I,a2;a1:C	g,F
A F,r0+32(FP)
W(U)
a2:C	32(G),J;C	F,H;A	96a,F;a3:C	·_consts+264(SB),G;A	H,(J)(G);a4:
A F,r0+32(FP)
W(U)

TEXT ·Fn442(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;K$8,H,L;D	L,L;f(I)(L),L;S$8,L;n	a0;D	H,L;A(I)(L),L;K$16,L,L;D	L,L;A(I)(L),L;X	a3;a0:C	g,F;a1:
A F,r0+16(FP)
W(U)
a2:C	O,L;a3:K$8,L,O;D	O,O;A(I)(O),O;N	O,a2
C	F,m+0(FP)
A	H,l0+8(FP)
K$4,L,L;D	L,L;A(I)(L),L;A	L,84a;K$8,L,O;D	O,O;C(I)(O),Z;Az	Z,a4;C	O,96a;C	L,H;C F,8a;A H,16a;M ·gcasmFwdFn13772(SB);C 24a,F
C	m+0(FP),F
C	32(F),I;C	96a,J;C(I)(J),Z
A	l0+8(FP),H
A	84a,L;a4:s	·_consts+96(SB),(O,d);A(I)(O),O;A(I)(d),d;AH	Z,d,d;K	d<<2,O,d;D	d,d;A(I)(d),d;AM$1,d;w	a5;K	O,d,d;K$24,d,c;D	c,c;A(I)(c),c;S	L,c;w	aa;A	O,76a;C	Z,88a;X	ab;a5:C	g,J;a6:N	J,a7;C	g,F;X	a1;a7:D	J,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a9;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a8;C(q),J;M(J)
C	m+0(FP),J
A	40(J),J;Y	J,a1;C	g,F
A F,r0+16(FP)
W(U)
a8:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a9:M	Tbnd(SB);aa:C	d,J;X	a6;ab:K$16,d,R;D	R,R;C(I)(R),R;r	R,Z;n	ac;Y	c,ac;K$16,c,R;D	R,R;A(I)(R),G;K$16,L,R;D	R,R;A(I)(R),R;S	G,R;n	ac;A	d,80a;K$20,c,H;K$20,L,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37983(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;Y	F,ae;C	I,F
A	l0+8(FP),H
A	76a,O;C	88a,Z;A	80a,d;C	L,I;A	84a,L;ac:K$12,d,d;D	d,d;A(I)(d),d;AM$1,d;w	ad;K	O,d,d;K$24,d,c;D	c,c;A(I)(c),c;S	L,c;n	ab;X	aa;ad:C	g,J;X	a6;ae:C	I,F
A	l0+8(FP),H
C	L,I;A	80a,d;X	aa

TEXT ·Fn4762(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;C	·_consts+272(SB),G;A(J)(G),G;Y	G,a0;C$27819700,F;X	a3;a0:C$9844351,F;a1:
A F,r0+16(FP)
W(U)
a2:K$4,F,F;a3:D	G,I;A(J)(I),I;S	I,H;w	a4;D	F,G;A(J)(G),G;N	G,a2;C$9844351,F;X	a1;a4:K$4,G,H;D	H,H;A(J)(H),F;X	a1

TEXT ·Fn4829(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$28,H,L;D	L,L;A(I)(L),L;N	L,a3;K$16,H,L;D	L,L;A(I)(L),L;V$16,L,L;D	L,L;A(I)(L),L;Y	L,a2;K$540,L,F;D	F,F;A(I)(F),F;N	F,a0;C	g,F;X	a1;a0:K$20,F,F;D	F,F;A(I)(F),F;a1:K$8,J,H;D	H,H;C$4,G;A	G,(I)(H);D	J,H;D	F,F;C	F,(I)(H)
W(U)
a2:C	g,H;C$9058008,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a4
W(U)
a3:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a5;a4:
W(U)
a5:
W(U)

TEXT ·Fn4830(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$28,H,L;D	L,L;A(I)(L),L;N	L,a3;K$16,H,L;D	L,L;A(I)(L),L;V$16,L,L;D	L,L;A(I)(L),L;Y	L,a2;K$540,L,F;D	F,F;A(I)(F),F;N	F,a0;C	g,F;X	a1;a0:K$24,F,F;D	F,F;A(I)(F),F;a1:K$8,J,H;D	H,H;C$4,G;A	G,(I)(H);D	J,H;A	F,F;C	F,(I)(H)
W(U)
a2:C	g,H;C$9058008,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a4
W(U)
a3:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a5;a4:
W(U)
a5:
W(U)

TEXT ·Fn4843(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;V$16,H,G;D	G,G;A(J)(G),I;Y	I,a1;K$104,I,L;D	L,L;A(J)(L),L;D	L,O;f(J)(O),Z;N	Z,a1
A	H,l0+8(FP)
C	G,64a;A	L,52a;C	O,56a;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn36509(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J;C	56a,G;f(J)(G),J;S$1,J;n	a0;A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J
A	l0+8(FP),H
C	64a,G;X	a1;a0:A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;C	32(F),J
A	l0+8(FP),H
C	64a,G;a1:A	g,(J)(G);C F,8a;A H,16a;M ·gcasmFwdFn13600(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn4848(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$28,H,L;D	L,L;A(I)(L),L;N	L,a1;K$16,H,L;D	L,L;A(I)(L),L;V$16,L,O;D	O,O;A(I)(O),O;N	O,a0;C	g,H;C$9058008,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
W(U)
a0:V$8,L,F;D	F,F;A(I)(F),F;K$8,J,H;D	H,H;C$4,G;A	G,(I)(H);D	J,H;C	F,(I)(H)
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn4947(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,G;A	G,80(F);K$28,H,O;D	O,O;A(I)(O),H;V$12,L,O;D	O,O;V$8,L,Z;A	Z,(I)(O);D	G,O;V$4,L,L;A	L,(I)(O);C$8635180,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;AM$1,F;w	a0;C	32(I),F
A	l1+12(FP),H
K$8,H,H;D	H,H;C$3,J;A	J,(F)(H);a0:A	68a,F;A	F,80(I)
W(U)
a1:
W(U)

TEXT ·Fn5057(SB),$48-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
l(F),AD;C F,8a;M ·gcasmFwdFn11438(SB);A 16a,F
C	m+0(FP),H
A	40(H),J;Y	J,a0;C	g,F
A F,r0+24(FP)
W(U)
a0:C	32(H),H;K$16,F,J;D	J,J;C$13,G;A	G,(H)(J);K$8,F,J;D	J,J;C	g,(H)(J);D	F,J;C$94489280513,G;C	G,(H)(J);K$33,F,J;D	J,J;l	g,(H)(J)
A	l1+12(FP),J
K$8,J,G;D	G,G;C$262,I;A	I,(H)(G);D	J,J;A	F,(H)(J);C	·_consts+280(SB),J;C(H)(J),J;K$20,F,G;D	G,G;C	J,(H)(G);C	·_consts+288(SB),J;C(H)(J),J;K$25,F,G;D	G,G;C	J,(H)(G);C	g,F
A F,r0+24(FP)
W(U)

TEXT ·Fn5077(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	H,L;A(I)(L),L;Y	L,a0;K$8,L,O;D	O,O;A(I)(O),O;S$1,O;Ak	a0;D	L,H;A(I)(H),H;K$28,H,H;D	H,H;A(I)(H),H;K$8,J,G;D	G,G;C$4,L;A	L,(I)(G);D	J,J;S$0,H;AG	NE,H;D	H,H;C	H,(I)(J);C	g,F;X	a1;a0:Y	G,a2;C$-1,F;a1:
A F,r0+24(FP)
W(U)
a2:
C	F,m+0(FP)
C	g,H;C$8505515,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a3;C	g,F
A F,r0+24(FP)
W(U)
a3:C$-1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn5087(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	H,L;A(I)(L),L;Y	L,a0;K$8,L,O;D	O,O;A(I)(O),O;S$1,O;Ak	a0;D	L,H;A(I)(H),H;D	H,H;A(I)(H),H;D	H,H;A(I)(H),H;K$8,H,H;D	H,H;C(I)(H),H;K$8,J,G;D	G,G;C$4,L;A	L,(I)(G);D	J,J;C	H,(I)(J);C	g,F;X	a1;a0:Y	G,a2;C$-1,F;a1:
A F,r0+24(FP)
W(U)
a2:
C	F,m+0(FP)
C	g,H;C$8505515,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a3;C	g,F
A F,r0+24(FP)
W(U)
a3:C$-1,F
A F,r0+24(FP)
W(U)

TEXT ·Fn5090(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),L;V$16,L,I;C	32(F),O;A	I,80(F);AC$4,J,a0;C$8428794,J;X	a1;a0:AC$5,J,a2;C$8428666,J;a1:
C	F,m+0(FP)
A	L,68a;V$12,L,L;D	L,L;A	H,(O)(L);D	I,L;A	J,(O)(L);C$9432357,H;C	g,J;C$8611427,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn5024(SB)
C	m+0(FP),L
A	40(L),O;N	O,a3;C	L,F;A	68a,L;a2:A	L,80(F)
W(U)
a3:
W(U)

TEXT ·Fn5124(SB),$16-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),F;K$48,H,J;D	J,J;C	g,(F)(J);K$40,H,J;D	J,J;C$-1,G;C	G,(F)(J);K$32,H,J;D	J,J;C	g,(F)(J);K$56,H,J;D	J,J;C	g,(F)(J);K$64,H,J;D	J,J;C	G,(F)(J);K$4,H,J;D	J,J;C	g,(F)(J);K$12,H,J;D	J,J;C	g,(F)(J);K$80,H,J;D	J,J;C$3,G;C	G,(F)(J);K$88,H,J;D	J,J;l	g,(F)(J);K$20,H,J;D	J,J;A	g,(F)(J);D	H,H;C$65536,J;A	J,(F)(H)
W(U)

TEXT ·Fn5218(SB),$112-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;V$16,L,G;A	G,80(F);C	·_consts+296(SB),O;f(I)(O),O;D	H,Z;ROR$3,Z,d;AK$2,O,a0;s	·_consts+304(SB),(O,c);A(I)(O),O;A(I)(c),c;AH	Z@>3,c,Z;K	Z<<2,O,Z;D	Z,Z;A(I)(Z),Z;AM$1,Z;n	a6;C	g,O;X	a2;a0:C	·_consts+320(SB),O;D(I)(O),O;r	d,O;Ak	a1;C	·_consts+304(SB),O;A(I)(O),O;K	d<<4,O,O;K$8,O,Z;D	Z,Z;f(I)(Z),Z;N	Z,a2;a1:C	g,O;a2:Y	O,a3;C	g,H;X	a4;a3:
C	F,m+0(FP)
A	J,l1+12(FP)
A	L,100a;V$8,L,L;D	L,L;C$13,O;A	O,(I)(L);D	G,L;A	H,(I)(L);C$27990280,H;C	d,J;C F,8a;A H,16a;C J,24a;A G,32a;M ·gcasmFwdFn13300(SB);A 40a,F
C	m+0(FP),I
A	40(I),L;N	L,a5
A	l1+12(FP),H
K$7,H,H;v$-8,H,H;C	I,F;A	100a,L;a4:A	L,80(F);C	H,F
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:K	O,Z,Z;K$16,Z,c;D	c,c;C(I)(c),c;r	d,c;n	a7;K$24,Z,c;D	c,c;A(I)(c),c;Y	c,a8;a7:K$12,Z,Z;D	Z,Z;A(I)(Z),Z;AM$1,Z;n	a6;C	g,O;X	a2;a8:C	Z,O;X	a2

TEXT ·Fn5313(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;C	I,80a;A	80(F),L;A	L,64a;V$272,L,O;A	O,68a;A	O,80(F);V$136,L,O;D	O,O;A	J,(I)(O);V$132,L,H;C	g,J;C$128,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);A	64a,I;V$4,I,L;D	L,L;V$136,I,J;A	68a,G;D	G,I;C	I,72a
A	l2+16(FP),I
S$0,I;C$402653188,I;C$134217732,O;u	NE,I,O,I;C	80a,O;A	I,(O)(L)
C	m+0(FP),F
A	l0+8(FP),H
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn14121(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;C	72a,O;A(L)(O),F;A	64a,L;A	L,80(I)
A F,r0+24(FP)
W(U)

TEXT ·Fn5368(SB),$96-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	H,L;A(I)(L),I;A	I,76a;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13579(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a4;C	32(I),G;A	76a,L;V$8,L,H;D	H,L;A(G)(L),O;K$52,O,O;D	O,O;A(G)(O),G;N	G,a2;C	L,80a;C	I,F;C	g,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn5364(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a3;N	F,a0;C	g,F;X	a4;a0:C	32(G),I;C	80a,L;A(I)(L),L;K$52,L,L;D	L,L;A(I)(L),I;N	I,a1;C	g,F;X	a4;a1:C	I,G
C	m+0(FP),I
a2:C	I,F;C	G,H
A	l1+12(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13252(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:
A F,r0+24(FP)
W(U)

TEXT ·Fn5410(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$16,J,L;D	L,L;A(I)(L),L;S$11,L;n	a0;K$20,J,L;D	L,L;C(I)(L),L;K$23,J,O;D	O,O;C(I)(O),I;C$8247308598697620849,O;AN	L,O,L;C$7453010373643565426,O;AN	I,O,I;AH	I,L,I;CBZ	I,a1;a0:C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13569(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
W(U)
a1:C	g,H;C$8408560,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn5520(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;V$32,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),G;A	48a,I;V$12,I,L;D	L,L;C$9066992,O;A	O,(G)(L);V$16,I,L;D	L,L;C$8432689,O;A	O,(G)(L);V$16,I,J;C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,I;V$28,I,I;D	I,I;C$24559936,L;A	L,(G)(I);A	52a,J;D	J,I;C$8405158,L;A	L,(G)(I);C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),H
A	40(H),J;Y	J,a1;a0:
W(U)
a1:A	48a,F;A	F,80(H)
W(U)

TEXT ·Fn5686(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C$1,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn36676(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a1;C	G,F
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn36648(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;Y	F,a0;C	g,H;X	a5;a0:C	g,F;X	a3;a1:C	G,F;C	g,H;C$8,J;C$8971395,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C$-1,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)
a3:A	F,64a;C	J,F
A	l0+8(FP),H
C	g,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn36676(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a2;A	64a,F
A F,r0+16(FP)
W(U)
a4:C	G,H;a5:A	H,68a;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn36628(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l0+8(FP),H
C F,8a;A H,16a;M ·gcasmFwdFn36648(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;A	68a,G;K$1,G,G;N	F,a4;C	G,F;X	a3

TEXT ·Fn5771(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;K$28,H,O;D	O,O;A(L)(O),O;N	O,a1;K$16,H,O;D	O,O;A(L)(O),O;K$20,O,Z;D	Z,Z;A(L)(Z),Z;D	Z,Z;A(L)(Z),Z;V	Z,O,O;D	O,O;A(L)(O),O;N	O,a0;C	·_consts+328(SB),O;A(L)(O),H;C	g,J;C$8520894,G;C	g,I;C F,8a;A H,16a;C J,24a;Q(G,I),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;N	L,a2
W(U)
a0:K$268,O,F;D	F,F;AQ(L)(F),F;v$16,F,F;K$8,J,H;D	H,H;S$0,F;C$3,F;C$2,J;u	NE,F,J,F;A	F,(L)(H)
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn5777(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;K$28,H,O;D	O,O;A(L)(O),O;N	O,a1;K$16,H,O;D	O,O;A(L)(O),O;K$20,O,Z;D	Z,Z;A(L)(Z),Z;D	Z,Z;A(L)(Z),Z;V	Z,O,O;D	O,O;A(L)(O),O;N	O,a0;C	·_consts+328(SB),O;A(L)(O),H;C	g,J;C$8520894,G;C	g,I;C F,8a;A H,16a;C J,24a;Q(G,I),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;N	L,a2
W(U)
a0:K$268,O,F;D	F,F;AQ(L)(F),F;v$2,F,F;K$8,J,H;D	H,H;S$0,F;C$3,F;C$2,J;u	NE,F,J,F;A	F,(L)(H)
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn5781(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,H;A(G)(H),H;K$122,H,I;D	I,I;f(G)(I),I;AC$2,I,a0;C	g,F;X	a4;a0:C	·_consts+336(SB),I;f(G)(I),I;N	I,a1;K$17,H,I;D	I,I;f(G)(I),I;AK$5,I,a3;a1:C	·_consts+344(SB),I;f(G)(I),I;Y	I,a2;C	g,F;X	a4;a2:K$17,H,H;D	H,H;f(G)(H),H;AK$4,H,a3;C	g,F;X	a4;a3:D	J,H;A	g,(G)(H);C$2,F;a4:
A F,r0+16(FP)
W(U)

TEXT ·Fn5782(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;D	H,L;A(I)(L),H;K$122,H,L;D	L,L;AQ(I)(L),L;AC$2,L,a0;C	g,H;X	a4;a0:AC$3,L,a1;C	g,H;X	a4;a1:K$16,H,L;D	L,L;A(I)(L),L;v$61440,L,L;N	L,a2;C	g,H;X	a4;a2:D	J,O;A(I)(O),I;S	L,I;n	a3;C	g,H;X	a4;a3:
C	F,m+0(FP)
K$4,J,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn5897(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a5;AM$1,F;C$2,H;u	EQ,H,g,H;a4:C	H,F
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn5783(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,H;A(G)(H),H;K$122,H,I;D	I,I;AQ(G)(I),L;AK$2,L,a0;D	J,J;A(G)(J),J;K$16,H,O;D	O,O;A(G)(O),Z;v$61440,Z,d;S	d,J;w	a0;K$20,H,H;D	H,H;A	Z,(G)(H);AH$2,L,H;AP	H,(G)(I);v$-61441,Z,H;AH	J,H,H;A	H,(G)(O);a0:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn5805(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;K$28,H,O;D	O,O;A(L)(O),O;N	O,a1;K$16,H,O;D	O,O;A(L)(O),O;K$20,O,Z;D	Z,Z;A(L)(Z),Z;D	Z,Z;A(L)(Z),Z;V	Z,O,O;D	O,O;A(L)(O),O;N	O,a0;C	·_consts+328(SB),O;A(L)(O),H;C	g,J;C$8521345,G;C	g,I;C F,8a;A H,16a;C J,24a;Q(G,I),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;N	L,a2
W(U)
a0:K$8,O,F;D	F,F;D(L)(F),F;K$8,J,H;D	H,H;C$4,G;A	G,(L)(H);D	J,H;C	F,(L)(H)
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn5808(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;K$28,H,O;D	O,O;A(L)(O),O;N	O,a1;K$16,H,O;D	O,O;A(L)(O),O;K$20,O,Z;D	Z,Z;A(L)(Z),Z;D	Z,Z;A(L)(Z),Z;V	Z,O,O;D	O,O;A(L)(O),O;N	O,a0;C	·_consts+328(SB),O;A(L)(O),H;C	g,J;C$8521345,G;C	g,I;C F,8a;A H,16a;C J,24a;Q(G,I),32a;M ·gcasmFwdFn11991(SB);A 40a,F
C	m+0(FP),L
A	40(L),L;N	L,a2
W(U)
a0:K$122,O,F;D	F,F;AQ(L)(F),F;v$1,F,F;K$8,J,H;D	H,H;S$0,F;C$3,F;C$2,J;u	NE,F,J,F;A	F,(L)(H)
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn5848(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	J,G;C$47,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37982(SB);A 32a,F;Y	F,a0;C	g,I;X	a5;a0:
C	m+0(FP),F
A	l0+8(FP),H
C$92,J
A	l1+12(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37982(SB);A 32a,F;Y	F,a1;C	g,I;X	a5;a1:
C	m+0(FP),F
A	l0+8(FP),H
C$58,J
A	l1+12(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37982(SB);A 32a,F;Y	F,a2;C	g,I;X	a5;a2:
C	m+0(FP),F
A	l0+8(FP),H
C$59,J
A	l1+12(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37982(SB);A 32a,F;Y	F,a3;C	g,I;X	a5;a3:
C	m+0(FP),F
A	l0+8(FP),H
C$10,J
A	l1+12(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37982(SB);A 32a,F;Y	F,a4;C	g,I;X	a5;a4:
C	m+0(FP),F
A	l0+8(FP),H
C$13,J
A	l1+12(FP),G
C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn37982(SB);A 32a,F;S$0,F;AG	EQ,I;a5:C	I,F
A F,r0+16(FP)
W(U)

TEXT ·Fn5884(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$108,H,G;D	G,G;A(J)(G),J;Y	J,a0
C	F,m+0(FP)
C	H,J;X	a2;a0:C	H,F
A F,r0+16(FP)
W(U)
a1:C	G,H;C	F,J
C	m+0(FP),F
a2:A	J,64a;C F,8a;A H,16a;M ·gcasmFwdFn5885(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a6;Y	F,a5;C	32(J),G;K$108,F,I;D	I,I;A(G)(I),G;Y	G,a4;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn5885(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a6;Y	F,a5;C	32(J),G;K$108,F,I;D	I,I;A(G)(I),G;Y	G,a3;A	F,68a;C	J,F;A	64a,H;C F,8a;A H,16a;M ·gcasmFwdFn5885(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a6;A	68a,G;S	G,F;n	a1;X	a5;a3:
A F,r0+16(FP)
W(U)
a4:
A F,r0+16(FP)
W(U)
a5:C	g,F
A F,r0+16(FP)
W(U)
a6:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn591(SB),$80-20
E
C m+0(FP),F
C l0+8(FP),H
l(F),AD;r$10,H;Ak	a0;C	g,F;X	a3;a0:A	H,G;v$31,G,G;C$1,J;AY	G,J,G;C$49,I;Aa	I,G;w	a1;C	g,F;X	a3;a1:
C	F,m+0(FP)
C	32(F),G;C	·_consts+112(SB),I;K	H<<2,I,I;D	I,I;A(G)(I),H;A	H,68a;C F,8a;Q(H,J),16a;M ·gcasmFwdFn19043(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;N	F,a3;C	32(G),I;s	·_consts+120(SB),(L,O);A(I)(L),H;A(I)(O),I;C	G,F;A	68a,J;C	I,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn18003(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:
A F,r0+16(FP)
W(U)

TEXT ·Fn6023(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a9;a0:
C	F,m+0(FP)
V$32,G,G;A	G,80(F);C	H,G;C	J,H;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13408(SB)
C	m+0(FP),F
A	40(F),G;N	G,a4;C$8573104,H;C	H,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn37990(SB);A 24a,F;Y	F,a1;C	g,F;X	a2;a1:C$10087,F;a2:N	F,a3
C	m+0(FP),H
X	a6;a3:
C	m+0(FP),G
s	56(G),(I,L);A	F,O;r	L,O;AA	a8;K	O<<4,I,I;s(I),(F,q);C	Ty21(SB),H;r	H,F;n	a7;C(q),H;C	G,F;M(H)
C	m+0(FP),H
A	40(H),J;Y	J,a5;a4:C	g,F
A F,r0+16(FP)
W(U)
a5:Y	F,a6;C	32(H),J;K$8,F,G;D	G,G;A	g,(J)(G);D	F,G;C	g,(J)(G);a6:A	80(H),J;K$32,J,J;A	J,80(H);C	g,F
A F,r0+16(FP)
W(U)
a7:C	Ty1(SB),J;M	Tsig(SB);a8:M	Tbnd(SB);a9:X	a9

TEXT ·Fn6028(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,G;A	G,80(F);K$28,H,O;D	O,O;A(I)(O),H;V$12,L,O;D	O,O;V$8,L,Z;A	Z,(I)(O);D	G,O;V$4,L,L;A	L,(I)(O);C$8635180,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;AM$1,F;w	a2;C	32(I),J;A	68a,G;V$4,G,G;D	G,G;A(J)(G),H;C	I,F;C F,8a;A H,16a;M ·gcasmFwdFn14232(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a1;a0:
W(U)
a1:C	32(J),F
A	l1+12(FP),H
K$8,H,H;D	H,H;C$3,G;A	G,(F)(H);C	J,I;a2:A	68a,F;A	F,80(I)
W(U)

TEXT ·Fn6278(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;K$24,H,O;D	O,O;f(L)(O),O;S$8,O;n	a0;K$16,H,O;D	O,O;A(L)(O),O;V$8,O,O;D	O,O;A(L)(O),G;Y	G,a0;C	·_consts+352(SB),O;A(L)(O),I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn6474(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1
W(U)
a0:C	·_consts+352(SB),I;A(L)(I),H;C$8421528,J;C	g,G;C F,8a;Q(H,J),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:
W(U)
a2:C	32(I),F
A	l1+12(FP),H
K$8,H,H;D	H,H;C$2,J;A	J,(F)(H)
W(U)

TEXT ·Fn6280(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),L;K$24,H,O;D	O,O;f(L)(O),O;S$8,O;n	a0;K$16,H,O;D	O,O;A(L)(O),O;V$8,O,O;D	O,O;A(L)(O),G;Y	G,a0;C	·_consts+352(SB),O;A(L)(O),I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn6476(SB)
C	m+0(FP),L
A	40(L),L;N	L,a1
W(U)
a0:C	·_consts+352(SB),I;A(L)(I),H;C$8421528,J;C	g,G;C F,8a;Q(H,J),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:
W(U)
a2:C	32(I),F
A	l1+12(FP),H
K$8,H,H;D	H,H;C$2,J;A	J,(F)(H)
W(U)

TEXT ·Fn7085(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$28,H,L;D	L,L;A(I)(L),L;N	L,a1;K$16,H,L;D	L,L;A(I)(L),L;V$32,L,L;D	L,L;A(I)(L),L;K$48,L,L;D	L,L;A(I)(L),L;N	L,a0;C	·_consts+360(SB),L;A(I)(L),H;C$8643020,J;C	g,G;C F,8a;Q(H,J),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
W(U)
a0:D	L,F;A(I)(F),F;K$20,F,F;D	F,F;D(I)(F),F;K$8,J,H;D	H,H;C$4,G;A	G,(I)(H);D	J,H;C	F,(I)(H)
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn7287(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$28,H,L;D	L,L;A(I)(L),L;N	L,a3;K$16,H,L;D	L,L;A(I)(L),L;V$16,L,L;D	L,L;A(I)(L),H;N	H,a1;C	·_consts+368(SB),L;A(I)(L),L;Y	L,a0;K$16,L,L;D	L,L;A(I)(L),L;C	·_consts+360(SB),O;A(I)(O),I;S	L,I;w	a2;a0:C	g,H;C$8521472,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a4
W(U)
a1:C F,8a;A H,16a;M ·gcasmFwdFn9003(SB)
C	m+0(FP),J
A	40(J),J;N	J,a4;a2:
W(U)
a3:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a5;a4:
W(U)
a5:
W(U)

TEXT ·Fn7407(SB),$80-8
E
C m+0(FP),F
C	32(F),L;A	80(F),O;A	O,64a;V$544,O,I;A	I,80(F);C	·_consts+376(SB),Z;C(L)(Z),Z;D	I,d;AY$6,Z,c;V	Z<<2,c,Z;C	Z,(L)(d);V$528,O,H;A	H,68a;C$513,J;C$9010685,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn11088(SB);A 32a,F
C	m+0(FP),F
A	40(F),L;N	L,a0;A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F;A	68a,H;C	F,J;C$1,G;C	G,I
C	m+0(FP),F
C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn11072(SB);A 32a,F
C	m+0(FP),F
A	40(F),J;N	J,a0;C F,8a;M ·gcasmFwdFn7405(SB)
C	m+0(FP),H
A	40(H),J;Y	J,a1;a0:
W(U)
a1:A	64a,F;A	F,80(H)
W(U)

TEXT ·Fn7463(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;D	H,L;A(I)(L),L;Y	L,a1;D	L,L;A(I)(L),L;Y	L,a1;K$28,H,O;D	O,O;A(I)(O),O;S$3,O;AS	a0;C	·_consts+384(SB),Z;K	O,Z,O;D	O,O;f(I)(O),O;K	O,L,O;D	O,O;A(I)(O),L;a0:C	L,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn7461(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2
A F,r0+16(FP)
W(U)
a1:C	g,H;C$9022258,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:C	g,F
A F,r0+16(FP)
W(U)
a3:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn7514(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;V$32,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),G;A	48a,I;V$12,I,L;D	L,L;C$9066992,O;A	O,(G)(L);V$16,I,L;D	L,L;C$8467021,O;A	O,(G)(L);V$16,I,J;C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,I;V$28,I,I;D	I,I;C$9066992,L;A	L,(G)(I);A	52a,J;D	J,I;C$8466839,L;A	L,(G)(I);C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),H
A	40(H),J;Y	J,a1;a0:
W(U)
a1:A	48a,F;A	F,80(H)
W(U)

TEXT ·Fn7700(SB),$80-24
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A	80(F),L;A	96(F),O;V	O,L,O;S$65536,O;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
C	32(F),O;V$32,L,L;A	L,80(F);C	·_consts+392(SB),L;f(O)(L),L;N	L,a1;C	·_consts+400(SB),L;A(O)(L),L;s	56(F),(O,Z);r	Z,L;AA	a5;K	L<<4,O,L;s(L),(L,q);C	Ty8(SB),O;r	O,L;n	a4;C(q),L;M(L)
C	m+0(FP),L
A	40(L),O;Y	O,a3;X	a2;a1:C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn7706(SB)
C	m+0(FP),L
A	40(L),O;Y	O,a3;a2:
W(U)
a3:A	80(L),F;K$32,F,F;A	F,80(L)
W(U)
a4:C	L,F;C	O,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn772(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$28,H,L;D	L,L;A(I)(L),L;N	L,a1;K$16,H,L;D	L,L;A(I)(L),L;V$12,L,O;D	O,O;A(I)(O),O;Y	O,a0;V$8,L,Z;D	Z,Z;f(I)(Z),I;Y	I,a0
A	J,l1+12(FP)
K$40,O,H;V$16,L,J;C$368,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13517(SB)
C	m+0(FP),I
A	40(I),L;N	L,a2;C	32(I),F
A	l1+12(FP),H
K$8,H,H;D	H,H;C$3,J;A	J,(F)(H)
W(U)
a0:C	g,H;C$9048417,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn7808(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),I;A	I,88a;V$144,I,H;A	H,92a;C	32(F),I;C	I,96a;A	H,80(F);C	g,J;C$144,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l3+20(FP),F
Y	F,a0;A	88a,I;V$128,I,H
A	l2+16(FP),J
C	F,G
C	m+0(FP),F
C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);a0:A	92a,I;D	I,O
A	l4+24(FP),Z
C	96a,d;A	Z,(d)(O)
A	l0+8(FP),O
D	O,O;A(d)(O),H
C	m+0(FP),F
A	l1+12(FP),J
C$42,G;C$144,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn14030(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;Y	Z,a1;C	g,F
A F,r0+32(FP)
W(U)
a1:A	88a,H;A	H,80(O)
A F,r0+32(FP)
W(U)

TEXT ·Fn7809(SB),$112-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A	80(F),I;A	I,88a;V$144,I,H;A	H,92a;C	32(F),I;C	I,96a;A	H,80(F);C	g,J;C$144,G;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB)
A	l3+20(FP),F
Y	F,a0;A	88a,I;V$128,I,H
A	l2+16(FP),J
C	F,G
C	m+0(FP),F
C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);a0:A	92a,I;D	I,O
A	l4+24(FP),Z
C	96a,d;A	Z,(d)(O)
A	l0+8(FP),O
D	O,O;A(d)(O),H
C	m+0(FP),F
A	l1+12(FP),J
C$45,G;C$144,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn14030(SB);A 40a,F
C	m+0(FP),O
A	40(O),Z;Y	Z,a1;C	g,F
A F,r0+32(FP)
W(U)
a1:A	88a,H;A	H,80(O)
A F,r0+32(FP)
W(U)

TEXT ·Fn7814(SB),$96-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),L;A	80(F),O;V$16,O,I;A	I,80(F);K$4,H,Z;D	Z,Z;A(L)(Z),d;Y	d,a3
C	F,m+0(FP)
A	H,l0+8(FP)
A	O,76a;C	Z,80a;K$8,H,O;D	O,O;A(L)(O),J;D	I,O;A	d,(L)(O);C	g,H;C$8635152,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),F
A	40(F),L;N	L,a1;C	32(F),J
A	l0+8(FP),G
K$12,G,G;D	G,G;A(J)(G),G;N	G,a0;A	76a,O;X	a3;a0:C	80a,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:
W(U)
a2:C	J,F;A	76a,O;a3:A	O,80(F)
W(U)

TEXT ·Fn7842(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),L;A	80(F),O;A	O,68a;V$16,O,Z;A	Z,80(F);V$4,O,d;D	d,d;A	J,(L)(d);K$8,H,d;D	d,d;f(L)(d),d;S$7,d;w	a0;D	Z,I;C$8913584,O;A	O,(L)(I);C	G,H;C$8635152,J;C	Z,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn7818(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a3;X	a1;a0:V$4,O,L;C$5912,J;C	G,I;C	L,G;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn7826(SB)
C	m+0(FP),L
A	40(L),O;Y	O,a2;a1:
W(U)
a2:C	L,I;a3:A	68a,F;A	F,80(I)
W(U)

TEXT ·Fn7847(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	I,64a;V$16,I,I;A	I,68a;A	I,80(F);C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn7817(SB);C 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),I
A	l2+16(FP),H
K$56,H,L;D	L,L;A(I)(L),L;N	L,a3;r$65536,F;AA	a0
A	l1+12(FP),H
D	H,H;AP	F,(I)(H);X	a3;a0:A	68a,L;D	L,O;C$8881618,Z;A	Z,(I)(O);C	G,F;C$8635152,J;C	L,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn7818(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:
W(U)
a2:C	I,G;a3:A	64a,F;A	F,80(G)
W(U)

TEXT ·Fn7855(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	I,64a;V$16,I,I;A	I,68a;A	I,80(F);C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn7817(SB);C 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),I
A	l2+16(FP),H
K$56,H,L;D	L,L;A(I)(L),L;N	L,a3;C$4294967296,L;r	L,F;AA	a0
A	l1+12(FP),H
D	H,H;A	F,(I)(H);X	a3;a0:A	68a,L;D	L,O;C$8668155,Z;A	Z,(I)(O);C	G,F;C$8635152,J;C	L,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn7818(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:
W(U)
a2:C	I,G;a3:A	64a,F;A	F,80(G)
W(U)

TEXT ·Fn7861(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	I,64a;V$16,I,I;A	I,68a;A	I,80(F);C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn7817(SB);C 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),I
A	l2+16(FP),H
K$56,H,L;D	L,L;A(I)(L),L;N	L,a3;C$2147483648,L;r	L,F;AA	a0
A	l1+12(FP),H
D	H,H;A	F,(I)(H);X	a3;a0:A	68a,L;D	L,O;C$8881730,Z;A	Z,(I)(O);C	G,F;C$8635152,J;C	L,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn7818(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:
W(U)
a2:C	I,G;a3:A	64a,F;A	F,80(G)
W(U)

TEXT ·Fn7862(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A	80(F),I;A	I,64a;V$16,I,I;A	I,68a;A	I,80(F);C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn7817(SB);C 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a1;C	32(G),I
A	l2+16(FP),H
K$56,H,L;D	L,L;A(I)(L),L;N	L,a3;C$4294967296,L;r	L,F;AA	a0
A	l1+12(FP),H
D	H,H;A	F,(I)(H);X	a3;a0:A	68a,L;D	L,O;C$8881677,Z;A	Z,(I)(O);C	G,F;C$8635152,J;C	L,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn7818(SB)
C	m+0(FP),I
A	40(I),L;Y	L,a2;a1:
W(U)
a2:C	I,G;a3:A	64a,F;A	F,80(G)
W(U)

TEXT ·Fn797(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,72a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$120,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,68a;C	32(J),I;C	I,80a;C	F,H;C$72,G;C	J,F;C	g,J;C F,8a;Q(H,J),16a;A G,24a;M Hp100(SB);A	68a,I;K$40,I,L;K$60,I,O;D	O,O;C	80a,Z;l	g,(Z)(O);K$56,I,O;D	O,O;C$377,d;A	d,(Z)(O);K$52,I,O;D	O,O;C$4,d;A	d,(Z)(O);K$48,I,O;D	O,O;A	g,(Z)(O);D	L,L;C	g,(Z)(L);K$72,I,H;A	H,64a
C	m+0(FP),F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),I
A	40(I),L;N	L,a3;C	32(I),H;A	68a,J;K$96,J,G;D	G,G;A	g,(H)(G);C	72a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$104,J,J;K	G<<4,L,O;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:A	64a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,J,J;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,J,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	J,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,J,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,J,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,J,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,J,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,J,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,J,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,O;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,Z;D	Z,Z;C(H)(Z),Z;K$8,J,d;D	d,d;C	Z,(H)(d);D	L,Z;C(H)(Z),Z;D	J,d;C	Z,(H)(d);K$16,J,J;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,J,J;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,Z;D	Z,Z;A(H)(Z),Z;K$8,J,d;D	d,d;A	Z,(H)(d);K$4,J,d;D	d,d;A	G,(H)(d);D	J,G;A	I,(H)(G);Aa$65280,Z;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,J,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,O;n	aa;X	a4

TEXT ·Fn8037(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$16,L,G;A	G,80(F);K$28,H,O;D	O,O;A(I)(O),H;D	G,O;V$4,L,L;A	L,(I)(O);C$8391991,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a0;AM$1,F;w	a2;C	32(I),L
A	l0+8(FP),O
K$16,O,O;D	O,O;A(L)(O),J;A	68a,O;V$4,O,O;D	O,O;A(L)(O),G;C	I,F;C	g,H;C$2,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn8038(SB);A 32a,F
C	m+0(FP),L
A	40(L),O;Y	O,a1;a0:
W(U)
a1:C	32(L),H
A	l1+12(FP),J
K$8,J,J;D	J,J;S$0,F;C$3,F;C$2,G;u	NE,F,G,F;A	F,(H)(J);C	L,I;a2:A	68a,F;A	F,80(I)
W(U)

TEXT ·Fn8056(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$28,H,I;D	I,I;A(G)(I),I;N	I,a1;K$16,H,F;D	F,F;A(G)(F),F;V$4,F,F;D	F,F;A(G)(F),F;K$4,F,F;D	F,F;A(G)(F),F;K$4,F,H;D	H,H;f(G)(H),I;AK$6,I,a0;D	F,I;A(G)(I),L;K$1,L,L;A	L,(G)(I);a0:D	J,I;A	F,(G)(I);A(G)(H),F;v$64,F,F;K$8,J,H;D	H,H;S$0,F;C$6,F;C$262,J;u	NE,F,J,F;A	F,(G)(H)
W(U)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a2
W(U)
a2:
W(U)

TEXT ·Fn8058(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,76a;V$16,L,G;A	G,80(F);K$16,H,O;D	O,O;V$8,L,Z;D	Z,Z;C	Z,80a;K$28,H,d;D	d,d;D	G,c;V$8,L,L;A(I)(O),O;A	O,72a;C	g,(I)(Z);A(I)(d),H;A	L,(I)(c);C$8805266,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;AM$1,F;w	a0;C	32(I),F;C	80a,H;C(F)(H),H;A	72a,J;V$32,J,J;D	J,J;AP	H,(F)(J);a0:A	76a,F;A	F,80(I)
W(U)
a1:
W(U)

TEXT ·Fn8104(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),J;K$48,H,G;D	G,G;A(J)(G),J;A	J,72a;V$56,J,H;A	H,68a;C F,8a;A H,16a;M ·gcasmFwdFn8039(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a4;C	32(J),G;D	F,I;A	72a,L;V$36,L,L;D	L,L;A(G)(L),O;A(G)(I),H;AM$1,O;n	a0;A	H,76a;C	L,80a;C	J,F;A	68a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn8050(SB)
C	m+0(FP),G
A	40(G),I;N	I,a4;C	32(G),G;C	80a,F;A(G)(F),O;A	76a,H;a0:C	·_consts+408(SB),F;A(G)(F),F;K$20,H,J;D	J,J;AY$2,O,I;K	I<<1,I,I;K	F,I,F;K$4,F,F;D	F,F;K$8,H,I;D	I,I;A(G)(J),J;A(G)(F),F;A(G)(I),I;AC$2,I,a2;S	J,F;AA	a1;K$16,H,L;D	L,L;A(G)(L),L;K	F<<4,L,L;K$8,L,L;X	ag;a1:
A	l1+12(FP),F
K$8,F,F;D	F,F;C$1,H;A	H,(G)(F);X	a5;a2:S	J,F;AA	a3;K$16,H,L;D	L,L;A(G)(L),L;K	F<<5,L,L;K$8,L,L;X	a7;a3:
A	l1+12(FP),F
K$8,F,F;D	F,F;C$1,H;A	H,(G)(F);X	a5;a4:
W(U)
a5:
W(U)
a6:K$32,L,L;a7:D	L,O;f(G)(O),O;N	O,a8;K$1,F,F;S	F,J;n	a6
A	l1+12(FP),H
C$1,F;X	ae;a8:S	J,F;Ag	a9
A	l1+12(FP),F
K$8,F,F;D	F,F;C$1,H;A	H,(G)(F);X	a5;a9:AC$2,I,aa
A	l1+12(FP),H
D	H,J;D	F,F;C	F,(G)(J);X	ad;aa:K$16,H,H;D	H,H;A(G)(H),H;K	F<<5,H,F;K$24,F,H;D	H,H;A(G)(H),H;Y	H,ac
A	l1+12(FP),F
D	F,J;A	H,(G)(J);K$4,H,J;D	J,J;f(G)(J),J;AK$6,J,ab;D	H,H;A(G)(H),J;K$1,J,J;A	J,(G)(H);K$8,F,F;D	F,F;C$262,H;A	H,(G)(F);X	a5;ab:K$8,F,F;D	F,F;C$6,H;A	H,(G)(F);X	a5;ac:K$16,F,F;D	F,F;C(G)(F),F
A	l1+12(FP),H
D	H,J;C	F,(G)(J);ad:C$4,F;ae:K$8,H,H;D	H,H;A	F,(G)(H);X	a5;af:K$16,L,L;ag:D	L,O;f(G)(O),O;N	O,a8;K$1,F,F;S	F,J;n	af
A	l1+12(FP),H
C$1,F;X	ae

TEXT ·Fn8106(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$48,H,G;D	G,G;A(J)(G),J;A	J,64a;V$56,J,H;A	H,68a;C F,8a;A H,16a;M ·gcasmFwdFn8039(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a4;C	32(J),G;D	F,I;A	64a,L;V$36,L,L;D	L,L;A(G)(L),L;A(G)(I),H;AM$1,L;w	a3;C	·_consts+408(SB),I;A(G)(I),I;AY$2,L,L;K	L<<1,L,L;K	I,L,I;K$20,H,L;D	L,L;K$8,H,O;D	O,O;f(G)(O),O;K$4,I,I;A(G)(L),L;AC$2,O,a1;Y	L,a0;K$16,H,O;D	O,O;A(G)(O),O;K$8,O,O;C	g,F;X	ab;a0:D	I,I;A	g,(G)(I);X	a5;a1:Y	L,a2;K$16,H,O;D	O,O;A(G)(O),O;K$8,O,O;C	g,F;X	a7;a2:D	I,I;A	g,(G)(I);X	a5;a3:C	J,F;A	68a,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn8050(SB)
C	m+0(FP),G
A	40(G),G;N	G,a4
W(U)
a4:
W(U)
a5:C	J,F;C	H,J;A	68a,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn8051(SB);A 24a,F
C	m+0(FP),G
A	40(G),G;N	G,a4
W(U)
a6:K$32,O,O;C	Z,F;a7:D	O,Z;f(G)(Z),Z;N	Z,a8;K$1,F,Z;S	Z,L;n	a6;X	a9;a8:D	I,I;A	F,(G)(I);X	a5;a9:C	L,F;X	a8;aa:K$16,O,O;C	Z,F;ab:D	O,Z;f(G)(Z),Z;N	Z,a8;K$1,F,Z;S	Z,L;n	aa;X	a9

TEXT ·Fn8193(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$28,H,L;D	L,L;A(I)(L),L;N	L,a2;K$16,H,L;D	L,L;A(I)(L),L;C$4128,O;V	O,L,L;D	L,L;A(I)(L),L;Y	L,a1;K$120,L,F;D	F,F;C(I)(F),F;CMN$1,F;n	a0;K$8,J,F;D	F,F;C$2,H;A	H,(I)(F)
W(U)
a0:K$8,J,H;D	H,H;C$4,G;A	G,(I)(H);D	J,H;C	F,(I)(H)
W(U)
a1:C	g,H;C$9022530,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a3
W(U)
a2:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a4;a3:
W(U)
a4:
W(U)

TEXT ·Fn8276(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),c;K$16,H,R;D	R,R;A(c)(R),G;C	·_consts+416(SB),R;A(c)(R),R;S	G,R;w	a0;K$288,G,P;D	P,P;A(c)(P),P;K$12,P,P;D	P,P;A(c)(P),P;K$12,P,T;D	T,T;A(c)(T),c;S	R,c;n	a1;a0:V$32,H,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn8273(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2
W(U)
a1:C	g,I;C$1,L;C	J,O;C	g,Z;C	g,d;C	H,J;C	P,H;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;M ·gcasmFwdFn12023(SB)
C	m+0(FP),c
A	40(c),c;Y	c,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn8287(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;K$80,H,L;D	L,L;C(I)(L),L;K$48,H,O;D	O,O;A(I)(O),O;V$32,O,Z;D	Z,Z;C(I)(Z),Z;r	L,Z;Ak	a0;V$24,O,H;D	H,H;A(I)(H),H;K	L<<4,H,H;X	a1;a0:
C	F,m+0(FP)
C	·_consts+424(SB),L;A(I)(L),H;C$8961318,J;C	g,G;C F,8a;Q(H,J),16a;C G,24a;M ·gcasmFwdFn11970(SB);A 32a,F
C	m+0(FP),I
A	40(I),I;N	I,a2;C	g,H;a1:S$0,H;C$28089048,J;u	NE,H,J,F
A F,r0+16(FP)
W(U)
a2:C	g,F
A F,r0+16(FP)
W(U)

TEXT ·Fn8364(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;K$28,H,L;D	L,L;A(I)(L),L;N	L,a1;K$16,H,L;D	L,L;A(I)(L),L;V$88,L,H;D	H,L;A(I)(L),I;N	I,a0;C	g,H;C$9057933,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
W(U)
a0:
A	J,l1+12(FP)
C F,8a;A H,16a;M ·gcasmFwdFn8365(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a2;C	32(J),H
A	l1+12(FP),J
D	J,G;A	F,(H)(G);K$4,F,F;D	F,F;A(H)(F),F;v$64,F,F;K$8,J,J;D	J,J;S$0,F;C$6,F;C$262,G;u	NE,F,G,F;A	F,(H)(J)
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn8386(SB),$128-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),R;K$28,H,P;D	P,P;A(R)(P),P;N	P,a1;K$16,H,P;D	P,P;A(R)(P),P;V$56,P,T;D	T,T;A(R)(T),T;AM$1,T;n	a0;C	g,H;C$9057933,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;N	I,a2
W(U)
a0:V$128,P,T;D	T,T;A(R)(T),H;V$112,P,P;D	P,P;A(R)(P),R;C	g,G;C$8761134,I;C$11,L;C	J,O;C	g,Z;C	g,d;C	g,c;C	R,J;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;Q(Z,d),40a;A c,48a;M ·gcasmFwdFn13433(SB);A 56a,F
C	m+0(FP),R
A	40(R),R;N	R,a2
W(U)
a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;Y	H,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn8495(SB),$96-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,76a;V$16,L,G;A	G,80(F);V$8,L,O;D	O,O;C	O,80a;C$1,Z;C	Z,(I)(O);K$28,H,O;D	O,O;A(I)(O),H;D	G,O;V$8,L,L;A	L,(I)(O);C$8784403,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;AM$1,F;w	a0;C	32(I),F
A	l0+8(FP),H
K$16,H,H;D	H,H;A(F)(H),H;C	80a,J;C(F)(J),J;V$16,H,H;D	H,H;C	J,(F)(H);a0:A	76a,F;A	F,80(I)
W(U)
a1:
W(U)

TEXT ·Fn8512(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;C	·_consts+432(SB),L;A(I)(L),L;N	L,a1;K$8,J,G;D	G,G;f(I)(G),G;S$8,G;n	a0;V$16,H,G;D	G,G;f(I)(G),G;AK$2,G,a0;D	J,G;A(I)(G),G;K$8,G,G;D	G,G;D(I)(G),J;V$88,H,H;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn13312(SB);A 32a,F
C	m+0(FP),G
A	40(G),G;N	G,a2
W(U)
a0:C F,8a;Q(H,J),16a;M ·gcasmFwdFn13570(SB)
C	m+0(FP),G
A	40(G),G;N	G,a2
W(U)
a1:C	g,H;C$9035678,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13876(SB)
C	m+0(FP),I
A	40(I),I;Y	I,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn8520(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),G;Y	G,a3
C	F,m+0(FP)
A	G,52a;D	G,I;A(J)(I),H;D	H,I;A(J)(I),L;V$1,L,O;A	O,(J)(I);S$1,L;w	a0;K$4,H,I;D	I,I;A(J)(I),J;C$-1008,I;Aa	I,J;n	a1;C F,8a;A H,16a;M ·gcasmFwdFn13207(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	52a,G;X	a1;a0:C F,8a;A H,16a;M ·gcasmFwdFn13596(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	52a,G;a1:K$8,G,H;C F,8a;A H,16a;M ·gcasmFwdFn13803(SB)
C	m+0(FP),F
A	40(F),J;N	J,a2;A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn11415(SB)
C	m+0(FP),J
A	40(J),J;Y	J,a3;a2:
W(U)
a3:
W(U)

TEXT ·Fn8725(SB),$80-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),I;C	·_consts+440(SB),L;A(I)(L),H;C$8489132,J;C$17,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;Y	F,a0;D	F,O;A(L)(O),O;K$20,O,O;D	O,O;A(L)(O),O;C	·_consts+448(SB),Z;A(L)(Z),Z;S$0,O;u	NE,O,Z,O;X	a1;a0:C	g,O;a1:K$20,O,Z
A	l0+8(FP),d
K$4,d,d;D	d,d;S$0,O;u	NE,Z,g,O;A	O,(L)(d);C	·_consts+440(SB),O;A(L)(O),H;C	I,F;C$8497028,J;C$17,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;Y	F,a2;D	F,O;A(L)(O),O;K$20,O,O;D	O,O;A(L)(O),O;C	·_consts+448(SB),Z;A(L)(Z),Z;S$0,O;u	NE,O,Z,O;X	a3;a2:C	g,O;a3:K$20,O,Z
A	l0+8(FP),d
K$8,d,d;D	d,d;S$0,O;u	NE,Z,g,O;A	O,(L)(d);C	·_consts+440(SB),O;A(L)(O),H;C	I,F;C$8792260,J;C$14,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;Y	F,a4;D	F,O;A(L)(O),O;K$20,O,O;D	O,O;A(L)(O),O;C	·_consts+448(SB),Z;A(L)(Z),Z;S$0,O;u	NE,O,Z,O;X	a5;a4:C	g,O;a5:K$20,O,Z
A	l0+8(FP),d
D	d,d;S$0,O;u	NE,Z,g,O;A	O,(L)(d);C	·_consts+440(SB),O;A(L)(O),H;C	I,F;C$8997949,J;C$17,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F
C	m+0(FP),I
C	32(I),L;Y	F,a6;D	F,O;A(L)(O),O;K$20,O,O;D	O,O;A(L)(O),O;C	·_consts+448(SB),Z;A(L)(Z),Z;S$0,O;u	NE,O,Z,O;X	a7;a6:C	g,O;a7:K$20,O,Z
A	l0+8(FP),d
K$16,d,d;D	d,d;S$0,O;u	NE,Z,g,O;A	O,(L)(d);C	·_consts+440(SB),O;A(L)(O),H;C	I,F;C$8847650,J;C$16,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13251(SB);A 32a,F
C	m+0(FP),I
C	32(I),I;Y	F,a8;D	F,F;A(I)(F),F;K$20,F,F;D	F,F;A(I)(F),F;C	·_consts+448(SB),H;A(I)(H),H;S$0,F;u	NE,F,H,F;X	a9;a8:C	g,F;a9:K$20,F,H
A	l0+8(FP),J
K$12,J,J;D	J,J;S$0,F;u	NE,H,g,F;A	F,(I)(J)
W(U)

TEXT ·Fn8813(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$28,H,H;D	H,H;A(G)(H),H;Y	H,a0;C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a1
W(U)
a0:
A	J,l1+12(FP)
C F,8a;M ·gcasmFwdFn11185(SB)
C	m+0(FP),F
A	40(F),H;N	H,a1;C	g,H;C F,8a;A H,16a;M ·gcasmFwdFn11160(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a1;A	F,68a;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn11188(SB)
C	m+0(FP),J
A	40(J),G;Y	G,a2;a1:
W(U)
a2:C	32(J),F;A	68a,H;Y	H,a3;K$104,H,J;D	J,J;A(F)(J),J
A	l1+12(FP),G
K$8,G,I;D	I,I;C$265,L;A	L,(F)(I);D	G,G;A	J,(F)(G);K$80,H,H;D	H,H;AQ(F)(H),J;AH$16,J,J;AP	J,(F)(H)
W(U)
a3:
A	l1+12(FP),H
K$8,H,H;D	H,H;C$2,J;A	J,(F)(H)
W(U)

TEXT ·Fn8842(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;Y	H,a2;C	32(F),I;K$16,H,L;D	L,L;A(I)(L),L;S$2,L;AA	a1;N	L,a0;C$-1,F
A F,r0+16(FP)
W(U)
a0:K$20,H,H;D	H,H;f(I)(H),F
A F,r0+16(FP)
W(U)
a1:C	J,H;C$8660899,J;C	g,G;C F,8a;Q(H,J),16a;A G,24a;M ·Fn11511(SB)
C	m+0(FP),I
A	40(I),I;N	I,a3;C$-500,F
A F,r0+16(FP)
W(U)
a2:C	g,H;C$8192,J;C$8962842,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),O;Y	O,a4;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:C	32(L),H;C	·_consts+368(SB),J;A(H)(J),H;S$0,H;C$-500,H;C$92,J;u	NE,H,J,F
A F,r0+16(FP)
W(U)

TEXT ·Fn8909(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),J;D	H,I;f(J)(I),I;Y	I,a0;K$1,H,L;C$9057044,H;X	a8;a0:C	g,H;C$9057044,J;a1:A	J,108a;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,92a
C	m+0(FP),F
C	32(F),J;A	108a,G;D	G,G;f(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	92a,J;S	J,F;w	a2;C	g,F;X	a6;a2:
A	l2+16(FP),F
Y	F,a3
C	m+0(FP),F
C$1,H;C$24,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn11492(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a5;C	32(G),O;X	a4;a3:
C	m+0(FP),F
C$1,H;C$24,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a5;C	32(G),O;a4:K$8,F,Z;D	Z,Z;C$-1,d;C	d,(O)(Z);D	F,Z;A	g,(O)(Z);K$16,F,Z;D	Z,Z
A	l2+16(FP),d
l	d,(O)(Z);C$23453432,H;C	F,J;C$1,I;C$3,L;C	G,F;C	d,G;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn11127(SB);A 40a,F
C	m+0(FP),O
A	40(O),O;Y	O,a6;a5:C	g,F
A F,r0+24(FP)
W(U)
a6:
A F,r0+24(FP)
W(U)
a7:K$1,L,L;C	O,H;a8:D	H,O;f(J)(O),O;Y	O,ab;S	O,I;w	a9;A	H,116a;A	O,100a;A	L,104a;A	I,112a;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,96a
C	m+0(FP),F
A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	96a,J;S	J,F;n	aa
C	m+0(FP),F
C	32(F),J;A	116a,H
A	l2+16(FP),G
A	104a,L;a9:D	L,I;f(J)(I),I;K$1,H,O;N	I,a7;C	g,H;C	O,J;X	a1;aa:
C	m+0(FP),F
A	112a,H;A	116a,J;X	a1;ab:C	H,J;C	I,H;X	a1

TEXT ·Fn8913(SB),$128-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),J;D	H,I;f(J)(I),I;Y	I,a0;K$1,H,L;C$8807162,H;X	a8;a0:C	g,H;C$8807162,J;a1:A	J,108a;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,92a
C	m+0(FP),F
C	32(F),J;A	108a,G;D	G,G;f(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	92a,J;S	J,F;w	a2;C	g,F;X	a6;a2:
A	l2+16(FP),F
Y	F,a3
C	m+0(FP),F
C$1,H;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn11492(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a5;C	32(G),O;X	a4;a3:
C	m+0(FP),F
C$1,H;C$12,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn11470(SB);A 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a5;C	32(G),O;a4:K$8,F,Z;D	Z,Z
A	l2+16(FP),d
l	d,(O)(Z);D	F,Z;C	g,(O)(Z);C$23453452,H;C	F,J;C$1,I;C$3,L;C	G,F;C	d,G;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn11127(SB);A 40a,F
C	m+0(FP),O
A	40(O),O;Y	O,a6;a5:C	g,F
A F,r0+24(FP)
W(U)
a6:
A F,r0+24(FP)
W(U)
a7:K$1,L,L;C	O,H;a8:D	H,O;f(J)(O),O;Y	O,ab;S	O,I;w	a9;A	H,116a;A	O,100a;A	L,104a;A	I,112a;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,96a
C	m+0(FP),F
A	100a,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	96a,J;S	J,F;n	aa
C	m+0(FP),F
C	32(F),J;A	116a,H
A	l2+16(FP),G
A	104a,L;a9:D	L,I;f(J)(I),I;K$1,H,O;N	I,a7;C	g,H;C	O,J;X	a1;aa:
C	m+0(FP),F
A	112a,H;A	116a,J;X	a1;ab:C	H,J;C	I,H;X	a1

TEXT ·Fn901(SB),$80-36
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
A l3+20(FP),I
A l4+24(FP),L
A l5+28(FP),O
C	32(F),G;D	H,I;A(G)(I),G;C	J,H;C	G,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn13420(SB);C 24a,F
C	m+0(FP),G
A	40(G),I;N	I,a2;AK$63,F,a1;V$1,F,L;TST	L,F;w	a0;C	G,F;C	g,H;C$16,J;C$9412950,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;N	L,a2;C$-1,F
A F,r0+32(FP)
W(U)
a0:C	32(G),H;C	·_consts+136(SB),J;C	F,(H)(J);C	g,F
A F,r0+32(FP)
W(U)
a1:C	G,F;C	g,H;C$16,J;C$8668620,G;C	g,I;C F,8a;Q(H,J),16a;Q(G,I),24a;M ·gcasmFwdFn10898(SB)
C	m+0(FP),L
A	40(L),L;Y	L,a3;a2:C	g,F
A F,r0+32(FP)
W(U)
a3:C$-1,F
A F,r0+32(FP)
W(U)

TEXT ·Fn9033(SB),$48-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$28,H,I;D	I,I;A(G)(I),I;N	I,a1;K$16,H,F;D	F,F;A(G)(F),F;V$4,F,F;D	F,F;A(G)(F),F;Y	F,a0;D	F,F;A(G)(F),F;Y	F,a0;D	F,H;A(G)(H),I;K$1,I,I;A	I,(G)(H);K$8,J,H;D	H,H;C$265,I;A	I,(G)(H);D	J,H;A	F,(G)(H)
W(U)
a0:K$8,J,F;D	F,F;C$1,H;A	H,(G)(F)
W(U)
a1:
C	F,m+0(FP)
C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),H;N	H,a2
W(U)
a2:
W(U)

TEXT ·Fn9034(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
C	32(F),I;V$32,G,G;A	G,80(F);K$28,H,G;D	G,G;A(I)(G),G;N	G,a1;K$16,H,G;D	G,G;A(I)(G),G;V$8,G,H;D	H,G;A(I)(G),G;K$4,G,G;D	G,G;A(I)(G),G;s	56(F),(I,L);r	L,G;AA	a5;K	G<<4,I,G;s(G),(G,q);C	Ty5(SB),I;r	I,G;n	a4
A	J,l1+12(FP)
C(q),J;M(J)
C	m+0(FP),J
A	40(J),G;N	G,a3;C	32(J),H
A	l1+12(FP),G
K$8,G,G;D	G,G;S$0,F;C$3,F;C$2,I;u	NE,F,I,F;A	F,(H)(G);X	a2;a1:C F,8a;M ·gcasmFwdFn11501(SB)
C	m+0(FP),H
A	40(H),J;N	J,a3;C	H,J;a2:A	80(J),F;K$32,F,F;A	F,80(J)
W(U)
a3:
W(U)
a4:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn9053(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,80a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$56,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,68a;C	32(J),G;D	F,I;C	I,72a;C	g,(G)(I);K$8,F,H;A	H,64a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	68a,J;K$32,J,G;D	G,G;A	g,(H)(G);C	80a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$40,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:K$4,J,J;D	J,J;A	g,(H)(J);C	72a,J;C$27826164,G;A	G,(H)(J);A	64a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn9057(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,80a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$64,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,60a;C	32(J),G;K$8,F,I;D	I,I;C	I,72a;C	g,(G)(I);D	F,I;C	I,64a;C	g,(G)(I);K$16,F,H;A	H,56a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,J;K$40,J,G;D	G,G;A	g,(H)(G);C	80a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$48,J,J;K	G<<4,L,O;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:C	72a,J;l	g,(H)(J);C	64a,J;C	g,(H)(J);A	56a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,J,J;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,J,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	J,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,J,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,J,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,J,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,J,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,J,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,J,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,O;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,Z;D	Z,Z;C(H)(Z),Z;K$8,J,d;D	d,d;C	Z,(H)(d);D	L,Z;C(H)(Z),Z;D	J,d;C	Z,(H)(d);K$16,J,J;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,J,J;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,Z;D	Z,Z;A(H)(Z),Z;K$8,J,d;D	d,d;A	Z,(H)(d);K$4,J,d;D	d,d;A	G,(H)(d);D	J,G;A	I,(H)(G);Aa$65280,Z;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,J,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,O;n	aa;X	a4

TEXT ·Fn9155(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),J;A	J,64a;V$16,J,J;A	J,68a;A	J,80(F);C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;C	·_consts+456(SB),I;A(G)(I),G;s	56(J),(I,L);r	L,G;AA	a3;K	G<<4,I,I;s(I),(I,q);C	Ty7(SB),H;r	H,I;n	a2;C(q),I
A	l0+8(FP),H
C$1,G;C	F,L;C	J,F;C	L,J;M(I)
C	m+0(FP),I
A	40(I),L;N	L,a0;C	32(I),L;A	64a,O;V$8,O,O;D	O,O;C$13,Z;A	Z,(L)(O);A	68a,G;D	G,O
A	l1+12(FP),Z
A	Z,(L)(O);C$28010648,H;C	F,J;C	I,F;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn13284(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;Y	L,a1;a0:C	g,F
A F,r0+16(FP)
W(U)
a1:A	64a,H;A	H,80(I);S$0,F;CSETM	EQ,F
A F,r0+16(FP)
W(U)
a2:C	I,F;C	Ty1(SB),J;M	Tsig(SB);a3:M	Tbnd(SB);AE$0

TEXT ·Fn9372(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;K$28,H,I;D	I,I;A(G)(I),I;S$1,I;n	a4;K$56,H,I;D	I,I;f(G)(I),I;S$9,I;n	a3
A	J,l1+12(FP)
K$48,H,I;D	I,I;A(G)(I),I;K$16,I,I;D	I,I;A(G)(I),J;C$28094152,H;C F,8a;A H,16a;C J,24a;M ·gcasmFwdFn13327(SB);A 32a,F
C	m+0(FP),G
C	32(G),G;N	F,a0;C	g,F;X	a1;a0:D	F,F;A(G)(F),F;K$8,F,F;D	F,F;A(G)(F),F;a1:N	F,a2
A	l1+12(FP),F
K$8,F,F;D	F,F;C$2,H;A	H,(G)(F)
W(U)
a2:
A	l1+12(FP),F
K$8,F,F;D	F,F;C$3,H;A	H,(G)(F)
W(U)
a3:K$8,J,F;D	F,F;C$2,H;A	H,(G)(F)
W(U)
a4:C$1,H;C	H,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn11502(SB)
C	m+0(FP),F
A	40(F),G;N	G,a5;C$1,H;C	g,J;C	g,G;C	g,I;C	g,L;C F,8a;Q(H,J),16a;Q(G,I),24a;A L,32a;M ·gcasmFwdFn11503(SB)
C	m+0(FP),O
A	40(O),O;Y	O,a6;a5:
W(U)
a6:
W(U)

TEXT ·Fn9381(SB),$112-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),d;K$8,J,c;D	c,c;f(d)(c),c;V$4,c,R;S$1,R;AS	a0;C$3,F;X	a4;a0:S$6,c;n	a3;D	J,c;A(d)(c),c;K$20,c,R;D	R,R;l(d)(R),R;S$57,R;AW	a3
C	F,m+0(FP)
A	H,l0+8(FP)
K$16,c,R;D	R,R;A(d)(R),J;K$20,c,H;C	g,G;C	g,I;C	g,L;C	g,O;C	g,Z;C F,8a;Q(H,J),16a;Q(G,I),24a;Q(L,O),32a;A Z,40a;M ·gcasmFwdFn13637(SB);A 48a,F
C	m+0(FP),d
A	40(d),c;N	c,a2;C	32(d),H;Y	F,a1;C$3,F;C	H,d
A	l0+8(FP),H
X	a4;a1:C	H,d
A	l0+8(FP),H
X	a3;a2:
W(U)
a3:C$2,F;a4:K$8,H,H;D	H,H;A	F,(d)(H)
W(U)

TEXT ·Fn9416(SB),$80-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),I;A	80(F),L;A	L,68a;V$48,L,G;A	G,80(F);K$28,H,O;D	O,O;A(I)(O),H;V$40,L,O;D	O,O;V$24,L,Z;A	Z,(I)(O);V$44,L,O;D	O,O;V$16,L,Z;A	Z,(I)(O);D	G,O;V$8,L,L;A	L,(I)(O);C$8794555,J;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn11538(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a1;AM$1,F;w	a0;C	32(I),F
A	l1+12(FP),H
K$8,H,H;D	H,H;C$3,J;A	J,(F)(H);a0:A	68a,F;A	F,80(I)
W(U)
a1:
W(U)

TEXT ·Fn9517(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,64a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$64,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,60a;C	32(J),G;K$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C	g,(G)(I);K$16,F,H;A	H,56a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,J;K$40,J,G;D	G,G;A	g,(H)(G);C	64a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$48,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:K$36,J,J;D	J,J;C$28080976,G;A	G,(H)(J);A	56a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn9668(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,80a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$56,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,68a;C	32(J),G;D	F,I;C	I,72a;C	g,(G)(I);K$8,F,H;A	H,64a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	68a,J;K$32,J,G;D	G,G;A	g,(H)(G);C	80a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$40,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:K$4,J,J;D	J,J;A	g,(H)(J);C	72a,J;C$23633200,G;A	G,(H)(J);A	64a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn9669(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,80a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$56,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,68a;C	32(J),G;D	F,I;C	I,72a;C	g,(G)(I);K$8,F,H;A	H,64a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	68a,J;K$32,J,G;D	G,G;A	g,(H)(G);C	80a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$40,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:K$4,J,J;D	J,J;A	g,(H)(J);C	72a,J;C$23633284,G;A	G,(H)(J);A	64a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn9671(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),H;A	H,48a;V$32,H,H;A	H,52a;A	H,80(F);C F,8a;M ·gcasmFwdFn9005(SB)
C	m+0(FP),F
A	40(F),H;N	H,a0;C	32(F),G;A	48a,I;V$12,I,L;D	L,L;C$8876453,O;A	O,(G)(L);V$16,I,L;D	L,L;C$8467054,O;A	O,(G)(L);V$16,I,J;C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C	32(F),G;A	48a,I;V$28,I,I;D	I,I;C$9402508,L;A	L,(G)(I);A	52a,J;D	J,I;C$8742104,L;A	L,(G)(I);C$2,H;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9007(SB)
C	m+0(FP),F
A	40(F),G;N	G,a0;C F,8a;M ·gcasmFwdFn9008(SB)
C	m+0(FP),H
A	40(H),J;Y	J,a1;a0:
W(U)
a1:A	48a,F;A	F,80(H)
W(U)

TEXT ·Fn9710(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$8,J,L;D	L,L;f(I)(L),L;S$6,L;n	a0;D	J,J;A(I)(J),J;K$16,J,L;D	L,L;A(I)(L),I;K$20,J,J;S$0,I;C$9844351,L;u	NE,J,L,J;X	a1;a0:C$9844351,J;C	g,I;a1:
C	F,m+0(FP)
A	I,64a;A	J,68a;C F,8a;M ·gcasmFwdFn4352(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3
A	l0+8(FP),H
A	68a,J;A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn4376(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a2;C	g,F;X	a5;a2:C	I,F
A	l2+16(FP),H
C$8847860,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9705(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C$-1,F;a5:
A F,r0+24(FP)
W(U)

TEXT ·Fn9711(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$8,J,L;D	L,L;f(I)(L),L;S$6,L;n	a0;D	J,J;A(I)(J),J;K$16,J,L;D	L,L;A(I)(L),I;K$20,J,J;S$0,I;C$9844351,L;u	NE,J,L,J;X	a1;a0:C$9844351,J;C	g,I;a1:
C	F,m+0(FP)
A	I,64a;A	J,68a;C F,8a;M ·gcasmFwdFn4352(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3
A	l0+8(FP),H
A	68a,J;A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn4377(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a2;C	g,F;X	a5;a2:C	I,F
A	l2+16(FP),H
C$8490075,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9705(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C$-1,F;a5:
A F,r0+24(FP)
W(U)

TEXT ·Fn9712(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$8,J,L;D	L,L;f(I)(L),L;S$6,L;n	a0;D	J,J;A(I)(J),J;K$16,J,L;D	L,L;A(I)(L),I;K$20,J,J;S$0,I;C$9844351,L;u	NE,J,L,J;X	a1;a0:C$9844351,J;C	g,I;a1:
C	F,m+0(FP)
A	I,64a;A	J,68a;C F,8a;M ·gcasmFwdFn4352(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3
A	l0+8(FP),H
A	68a,J;A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn4371(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a2;C	g,F;X	a5;a2:C	I,F
A	l2+16(FP),H
C$8932470,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9705(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C$-1,F;a5:
A F,r0+24(FP)
W(U)

TEXT ·Fn9713(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$8,J,L;D	L,L;f(I)(L),L;S$6,L;n	a0;D	J,J;A(I)(J),J;K$16,J,L;D	L,L;A(I)(L),I;K$20,J,J;S$0,I;C$9844351,L;u	NE,J,L,J;X	a1;a0:C$9844351,J;C	g,I;a1:
C	F,m+0(FP)
A	I,64a;A	J,68a;C F,8a;M ·gcasmFwdFn4352(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3
A	l0+8(FP),H
A	68a,J;A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn4374(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a2;C	g,F;X	a5;a2:C	I,F
A	l2+16(FP),H
C$8455570,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9705(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C$-1,F;a5:
A F,r0+24(FP)
W(U)

TEXT ·Fn9714(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$8,J,L;D	L,L;f(I)(L),L;S$6,L;n	a0;D	J,J;A(I)(J),J;K$16,J,L;D	L,L;A(I)(L),I;K$20,J,J;S$0,I;C$9844351,L;u	NE,J,L,J;X	a1;a0:C$9844351,J;C	g,I;a1:
C	F,m+0(FP)
A	I,64a;A	J,68a;C F,8a;M ·gcasmFwdFn4352(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3
A	l0+8(FP),H
A	68a,J;A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn4372(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a2;C	g,F;X	a5;a2:C	I,F
A	l2+16(FP),H
C$8934007,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9705(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C$-1,F;a5:
A F,r0+24(FP)
W(U)

TEXT ·Fn9715(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$8,J,L;D	L,L;f(I)(L),L;S$6,L;n	a0;D	J,J;A(I)(J),J;K$16,J,L;D	L,L;A(I)(L),I;K$20,J,J;S$0,I;C$9844351,L;u	NE,J,L,J;X	a1;a0:C$9844351,J;C	g,I;a1:
C	F,m+0(FP)
A	I,64a;A	J,68a;C F,8a;M ·gcasmFwdFn4352(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3
A	l0+8(FP),H
A	68a,J;A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn4373(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a2;C	g,F;X	a5;a2:C	I,F
A	l2+16(FP),H
C$8998892,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9705(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C$-1,F;a5:
A F,r0+24(FP)
W(U)

TEXT ·Fn9725(SB),$80-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;K$8,J,L;D	L,L;f(I)(L),L;S$6,L;n	a0;D	J,J;A(I)(J),J;K$16,J,L;D	L,L;A(I)(L),I;K$20,J,J;S$0,I;C$9844351,L;u	NE,J,L,J;X	a1;a0:C$9844351,J;C	g,I;a1:
C	F,m+0(FP)
A	I,64a;A	J,68a;C F,8a;M ·gcasmFwdFn4352(SB)
C	m+0(FP),F
A	40(F),H;N	H,a3
A	l0+8(FP),H
A	68a,J;A	64a,G;C F,8a;Q(H,J),16a;A G,24a;M ·gcasmFwdFn4375(SB);A 32a,F
C	m+0(FP),I
A	40(I),L;N	L,a3;N	F,a2;C	g,F;X	a5;a2:C	I,F
A	l2+16(FP),H
C$8827907,J;C F,8a;Q(H,J),16a;M ·gcasmFwdFn9705(SB)
C	m+0(FP),G
A	40(G),G;Y	G,a4;a3:C	g,F
A F,r0+24(FP)
W(U)
a4:C$-1,F;a5:
A F,r0+24(FP)
W(U)

TEXT ·Fn978(SB),$80-20
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;K$24,H,G;D	G,G;C	G,64a;A(J)(G),G;K$16,H,I;D	I,I;A(J)(I),J;As	J,J;AI$30,J,$1,J;V	J,G,J;AY$4,J,J;K$64,J,H;C F,8a;A H,16a;M ·gcasmFwdFn11462(SB);A 24a,F
C	m+0(FP),J
A	40(J),G;N	G,a3;A	F,60a;C	32(J),G;K$8,F,I;D	I,I;C	g,(G)(I);D	F,I;C	g,(G)(I);K$16,F,H;A	H,56a;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;M ·gcasmFwdFn13598(SB)
C	m+0(FP),G
A	40(G),I;N	I,a3;C	32(G),H;A	60a,J;K$40,J,G;D	G,G;A	g,(H)(G);C	64a,G;A(H)(G),G;Y	G,a4
A	l0+8(FP),I
K$19,I,L;D	L,L;f(H)(L),L;AC$1,L,a0;K$216,I,L;D	L,L;A(H)(L),L;N	L,a1;a0:K$32,I,L;X	a2;a1:C	·_consts+16(SB),O;A(H)(O),O;K	L,O,O;D	O,O;A(H)(O),L;a2:D	L,L;A(H)(L),L;D	I,I;f(H)(I),I;K$48,J,O;K	G<<4,L,Z;S$1,I;n	ab;v$3,G,I;N	I,a9;X	a5;a3:C	g,F
A F,r0+16(FP)
W(U)
a4:K$4,J,J;D	J,J;C$1,G;A	G,(H)(J);A	56a,F
A F,r0+16(FP)
W(U)
a5:V$1,G,G;v$268435455,G,G;S$3,G;AA	a7;X	a4;a6:K$64,O,O;C	G,L;a7:K$8,L,G;D	G,G;C(H)(G),G;K$8,O,I;D	I,I;C	G,(H)(I);D	L,G;C(H)(G),G;D	O,I;C	G,(H)(I);K$24,L,G;D	G,G;C(H)(G),G;K$24,O,I;D	I,I;C	G,(H)(I);K$16,L,G;D	G,G;C(H)(G),G;K$16,O,I;D	I,I;C	G,(H)(I);K$40,L,G;D	G,G;C(H)(G),G;K$40,O,I;D	I,I;C	G,(H)(I);K$32,L,G;D	G,G;C(H)(G),G;K$32,O,I;D	I,I;C	G,(H)(I);K$48,L,G;D	G,G;C(H)(G),G;K$48,O,I;D	I,I;C	G,(H)(I);K$56,L,G;D	G,G;C(H)(G),G;K$56,O,I;D	I,I;C	G,(H)(I);K$64,L,G;S	G,Z;n	a6;X	a4;a8:V$1,I,I;a9:K$8,L,d;D	d,d;C(H)(d),d;K$8,O,c;D	c,c;C	d,(H)(c);D	L,d;C(H)(d),d;D	O,c;C	d,(H)(c);K$16,O,O;K$16,L,L;S$1,I;n	a8;X	a5;aa:K$16,O,O;C	G,L;ab:K$4,L,G;D	G,G;A(H)(G),G;D	L,I;A(H)(I),I;K$8,L,d;D	d,d;A(H)(d),d;K$8,O,c;D	c,c;A	d,(H)(c);K$4,O,c;D	c,c;A	G,(H)(c);D	O,G;A	I,(H)(G);Aa$65280,d;w	ac;D	I,G;A(H)(G),I;K$1,I,I;A	I,(H)(G);ac:K$12,L,G;D	G,G;A(H)(G),G;K$12,O,I;D	I,I;A	G,(H)(I);K$16,L,G;S	G,Z;n	aa;X	a4

TEXT ·Fn9789(SB),$16-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
C	32(F),G;D	H,I;f(G)(I),I;C	I,L;S$1,J;w	a2;S$2,J;n	a0;Al$1,I,$8,J;K	J<<2,J,J;C$1,F;X	a1;a0:K$1,H,I;D	I,I;f(G)(I),I;Al$1,I,$8,I;K	I<<2,I,I;C$100,O;An	O,I,L,J;C$2,F;a1:K	F,H,H;D	H,H;f(G)(H),H;K	J,H,L;a2:v$255,L,F
A F,r0+16(FP)
W(U)

TEXT ·Fn9857(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	G,L;f(I)(L),O;D	H,Z;A(I)(Z),Z;N	Z,a0;Y	O,a5;C	g,F;X	a6;a0:N	O,a1;C	g,F;X	a6;a1:
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	L,96a;A	Z,68a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;Y	F,a2;C	96a,I;f(G)(I),I;A	68a,L;K$20,L,L;Y	I,a7
A	l2+16(FP),O
K$1,O,O;V$1,F,Z;X	aa;a2:C	g,F;a3:Y	F,a4;C	g,F;X	a6;a4:
A	l1+12(FP),J
C	G,I;a5:D	J,H;l	g,(I)(H);C$1,F;a6:
A F,r0+24(FP)
W(U)
a7:C	g,F;a8:A	L,84a;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,60a
C	m+0(FP),F
C	32(F),J;A	84a,G;D	G,G;f(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	60a,J;V	F,J,F;X	a3;a9:K$1,O,O;V$1,Z,Z;aa:D	L,d;f(G)(d),d;Y	d,ae;Y	Z,ad;S	d,I;w	ab;A	L,92a;A	d,72a;A	O,80a;A	I,88a;A	Z,76a;C	J,F;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,64a
C	m+0(FP),F
A	72a,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	64a,J;S	J,F;n	ac
C	m+0(FP),F
C	32(F),G;C	F,J;A	92a,L;A	80a,O;A	76a,Z;ab:D	O,I;f(G)(I),I;K$1,L,L;N	I,a9;X	a7;ac:
C	m+0(FP),J
A	88a,F;A	92a,L;X	a8;ad:C	I,F;X	a8;ae:C	I,F;X	a8

TEXT ·Fn9858(SB),$112-28
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A l2+16(FP),G
C	32(F),I;D	G,L;f(I)(L),O;D	H,Z;A(I)(Z),Z;N	Z,a0;Y	O,a5;C	g,F;X	a6;a0:N	O,a1;C	g,F;X	a6;a1:
C	F,m+0(FP)
A	J,l1+12(FP)
A	G,l2+16(FP)
C	L,96a;A	Z,64a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn37997(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;Y	F,a2;C	96a,I;f(G)(I),I;A	64a,L;K$20,L,L;Y	I,a7
A	l2+16(FP),O
K$1,O,O;V$1,F,Z;X	aa;a2:C	g,F;a3:Y	F,a4;C	g,F;X	a6;a4:
A	l1+12(FP),J
C	G,I;a5:D	J,H;C$1,J;l	J,(I)(H);C$1,F;a6:
A F,r0+24(FP)
W(U)
a7:C	g,F;a8:A	L,80a;C	F,H;C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,92a
C	m+0(FP),F
C	32(F),J;A	80a,G;D	G,G;f(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	92a,J;V	F,J,F;X	a3;a9:K$1,O,O;V$1,Z,Z;aa:D	L,d;f(G)(d),d;Y	d,ae;Y	Z,ad;S	d,I;w	ab;A	L,88a;A	d,68a;A	O,76a;A	I,84a;A	Z,72a;C	J,F;C	I,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	F,60a
C	m+0(FP),F
A	68a,H;C F,8a;A H,16a;M ·gcasmFwdFn37838(SB);A 24a,F;A	60a,J;S	J,F;n	ac
C	m+0(FP),F
C	32(F),G;C	F,J;A	88a,L;A	76a,O;A	72a,Z;ab:D	O,I;f(G)(I),I;K$1,L,L;N	I,a9;X	a7;ac:
C	m+0(FP),J
A	84a,F;A	88a,L;X	a8;ad:C	I,F;X	a8;ae:C	I,F;X	a8

TEXT ·Fn9868(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
C	32(F),J;D	H,G;A(J)(G),I;S$0,I;Ac	a0;C	G,48a;C	g,I;C	g,L;X	a3;a0:K$4,H,G;D	G,G;A(J)(G),J;Y	J,a1;C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),H
a1:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
W(U)
a2:A	44a,O;K$4,O,O
A	l0+8(FP),H
C	O,I;C	G,L;a3:A	L,40a;A	I,44a;K$4,H,G;D	G,G;A(J)(G),G;K	G,I,G;D	G,G;A(J)(G),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),J;A	40a,G;K$1,G,G;C	48a,I;A(J)(I),L;S	G,L;AW	a2
A	l0+8(FP),H
X	a0

TEXT ·Fn9885(SB),$64-16
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
A	80(F),G;A	96(F),I;V	I,G,I;S$65536,I;AJ	a0;M Hp12(SB);X	a6;a0:
C	F,m+0(FP)
A	J,l1+12(FP)
C	32(F),I;V$32,G,G;A	G,80(F);K$12,J,G;D	G,G;A(I)(G),G;N	G,a1
A	H,l0+8(FP)
K$4,J,J;D	J,J;A(I)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),I
A	l0+8(FP),H
A	l1+12(FP),J
a1:K$4,H,G;D	G,G;A(I)(G),G;Y	G,a3;D	J,L;s	56(F),(O,Z);A(I)(L),H;r	Z,G;AA	a5;K	G<<4,O,G;s(G),(G,q);C	Ty2(SB),I;r	I,G;n	a4;C(q),J;M(J)
C	m+0(FP),F
A	40(F),J;N	J,a2
A	l1+12(FP),J
X	a3;a2:
W(U)
a3:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
A	80(J),G;K$32,G,G;A	G,80(J)
W(U)
a4:C	G,F;C	I,H;C	Ty1(SB),J;M	Tsig(SB);a5:M	Tbnd(SB);a6:X	a6

TEXT ·Fn9952(SB),$96-20
E
C m+0(FP),F
A l0+8(FP),H
A l1+12(FP),J
l(F),AD;C$20,H;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F;A	F,76a
C	m+0(FP),J
C	32(J),G;K$16,F,I;D	I,I;l	g,(G)(I);K$12,F,I;D	I,I;C$1,L;A	L,(G)(I)
A	l1+12(FP),I
K$1,I,H;K$4,F,L;D	L,L;A	H,(G)(L);D	F,L;A	I,(G)(L);C	J,F;C F,8a;A H,16a;M ·gcasmFwdFn38022(SB);A 24a,F
C	m+0(FP),J
C	32(J),G;A	76a,I;K$8,I,L;D	L,L;A	F,(G)(L)
A	l1+12(FP),H
Y	H,a0;A	F,72a;C	G,80a;C	H,G;C	F,H;C	J,F
A	l0+8(FP),J
C F,8a;Q(H,J),16a;A G,24a;M Hp2(SB);A	72a,F
A	l1+12(FP),H
C	80a,G;A	76a,I;a0:K	F,H,H;D	H,H;l	g,(G)(H);C	I,F
A F,r0+16(FP)
W(U)

TEXT ·Fn9998(SB),$64-12
E
C m+0(FP),F
A l0+8(FP),H
A	80(F),J;A	96(F),G;V	G,J,G;S$65536,G;Av	a7
C	F,m+0(FP)
A	H,l0+8(FP)
C	32(F),G;V$32,J,I;A	I,80(F);K$12,H,I;D	I,I;A(G)(I),I;Y	I,a3;A	96(F),L;V	L,J,L;V$32,L,L;S$65536,L;AJ	a0;M Hp12(SB);X	a9;a0:A	I,52a;V$64,J,J;A	J,80(F);K$12,I,J;D	J,J;A(G)(J),J;Y	J,a1;C	J,H;C F,8a;A H,16a;M ·Fn9998(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
A	52a,I;a1:K$16,I,J;D	J,J;A(G)(J),J;Y	J,a2;D	I,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G;A	52a,I;a2:K$8,I,J;D	J,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn9957(SB)
C	m+0(FP),F
A	52a,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	80(F),J;K$32,J,J;C	32(F),G;A	J,80(F)
A	l0+8(FP),H
a3:K$16,H,J;D	J,J;A(G)(J),J;Y	J,a4;D	H,J;A(G)(J),H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
C	32(F),G
A	l0+8(FP),H
a4:K$8,H,J;D	J,J;A(G)(J),J;K$12,J,I;D	I,I;A(G)(I),L;V$1,L,O;A	O,(G)(I);S$1,L;n	a6;K$8,J,I;D	I,I;A(G)(I),G;Y	G,a5;A	J,48a;C	G,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	48a,J;a5:C	J,H;C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),F
A	l0+8(FP),H
a6:C F,8a;A H,16a;M ·gcasmFwdFn38023(SB)
C	m+0(FP),J
A	80(J),G;K$32,G,G;A	G,80(J)
W(U)
a7:M Hp12(SB);a8:AE$0;X	a8;a9:X	a9

DATA ·gcf64_41cdcd6500000000+0(SB)/8,$0x41cdcd6500000000
GLOBL ·gcf64_41cdcd6500000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_430c6bf526340000+0(SB)/8,$0x430c6bf526340000
GLOBL ·gcf64_430c6bf526340000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41dfffffffc00000+0(SB)/8,$0x41dfffffffc00000
GLOBL ·gcf64_41dfffffffc00000(SB),RODATA|NOPTR,$8
DATA ·gcf64_c1e0000000000000+0(SB)/8,$0xc1e0000000000000
GLOBL ·gcf64_c1e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_41e0000000000000+0(SB)/8,$0x41e0000000000000
GLOBL ·gcf64_41e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_401921fb54442d18+0(SB)/8,$0x401921fb54442d18
GLOBL ·gcf64_401921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_400921fb54442d18+0(SB)/8,$0x400921fb54442d18
GLOBL ·gcf64_400921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb47ae140000000+0(SB)/8,$0x3fb47ae140000000
GLOBL ·gcf64_3fb47ae140000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fdae147a0000000+0(SB)/8,$0x3fdae147a0000000
GLOBL ·gcf64_3fdae147a0000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_4066800000000000+0(SB)/8,$0x4066800000000000
GLOBL ·gcf64_4066800000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe999999999999a+0(SB)/8,$0x3fe999999999999a
GLOBL ·gcf64_3fe999999999999a(SB),RODATA|NOPTR,$8
DATA ·gcf64_c3e0000000000000+0(SB)/8,$0xc3e0000000000000
GLOBL ·gcf64_c3e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43e0000000000000+0(SB)/8,$0x43e0000000000000
GLOBL ·gcf64_43e0000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_43846a3eddf8cd80+0(SB)/8,$0x43846a3eddf8cd80
GLOBL ·gcf64_43846a3eddf8cd80(SB),RODATA|NOPTR,$8
DATA ·gcf64_c384763b62073280+0(SB)/8,$0xc384763b62073280
GLOBL ·gcf64_c384763b62073280(SB),RODATA|NOPTR,$8
DATA ·gcf64_3ff921fb54442d18+0(SB)/8,$0x3ff921fb54442d18
GLOBL ·gcf64_3ff921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3870000000000000+0(SB)/8,$0x3870000000000000
GLOBL ·gcf64_3870000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f023de10dfdf709+0(SB)/8,$0x3f023de10dfdf709
GLOBL ·gcf64_3f023de10dfdf709(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f49efe07501b288+0(SB)/8,$0x3f49efe07501b288
GLOBL ·gcf64_3f49efe07501b288(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfa48228b5688f3b+0(SB)/8,$0xbfa48228b5688f3b
GLOBL ·gcf64_bfa48228b5688f3b(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc9c1550e884455+0(SB)/8,$0x3fc9c1550e884455
GLOBL ·gcf64_3fc9c1550e884455(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfd4d61203eb6f7d+0(SB)/8,$0xbfd4d61203eb6f7d
GLOBL ·gcf64_bfd4d61203eb6f7d(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc5555555555555+0(SB)/8,$0x3fc5555555555555
GLOBL ·gcf64_3fc5555555555555(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb3b8c5b12e9282+0(SB)/8,$0x3fb3b8c5b12e9282
GLOBL ·gcf64_3fb3b8c5b12e9282(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfe6066c1b8d0159+0(SB)/8,$0xbfe6066c1b8d0159
GLOBL ·gcf64_bfe6066c1b8d0159(SB),RODATA|NOPTR,$8
DATA ·gcf64_40002ae59c598ac8+0(SB)/8,$0x40002ae59c598ac8
GLOBL ·gcf64_40002ae59c598ac8(SB),RODATA|NOPTR,$8
DATA ·gcf64_c0033a271c8a2d4b+0(SB)/8,$0xc0033a271c8a2d4b
GLOBL ·gcf64_c0033a271c8a2d4b(SB),RODATA|NOPTR,$8
DATA ·gcf64_bc91a62633145c07+0(SB)/8,$0xbc91a62633145c07
GLOBL ·gcf64_bc91a62633145c07(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fe921fb54442d18+0(SB)/8,$0x3fe921fb54442d18
GLOBL ·gcf64_3fe921fb54442d18(SB),RODATA|NOPTR,$8
DATA ·gcf64_3c91a62633145c07+0(SB)/8,$0x3c91a62633145c07
GLOBL ·gcf64_3c91a62633145c07(SB),RODATA|NOPTR,$8
DATA ·gcf64_4000000000000000+0(SB)/8,$0x4000000000000000
GLOBL ·gcf64_4000000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfa2b4442c6a6c2f+0(SB)/8,$0xbfa2b4442c6a6c2f
GLOBL ·gcf64_bfa2b4442c6a6c2f(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfadde2d52defd9a+0(SB)/8,$0xbfadde2d52defd9a
GLOBL ·gcf64_bfadde2d52defd9a(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfb3b0f2af749a6d+0(SB)/8,$0xbfb3b0f2af749a6d
GLOBL ·gcf64_bfb3b0f2af749a6d(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfbc71c6fe231671+0(SB)/8,$0xbfbc71c6fe231671
GLOBL ·gcf64_bfbc71c6fe231671(SB),RODATA|NOPTR,$8
DATA ·gcf64_bfc999999998ebc4+0(SB)/8,$0xbfc999999998ebc4
GLOBL ·gcf64_bfc999999998ebc4(SB),RODATA|NOPTR,$8
DATA ·gcf64_3f90ad3ae322da11+0(SB)/8,$0x3f90ad3ae322da11
GLOBL ·gcf64_3f90ad3ae322da11(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fa97b4b24760deb+0(SB)/8,$0x3fa97b4b24760deb
GLOBL ·gcf64_3fa97b4b24760deb(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb10d66a0d03d51+0(SB)/8,$0x3fb10d66a0d03d51
GLOBL ·gcf64_3fb10d66a0d03d51(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fb745cdc54c206e+0(SB)/8,$0x3fb745cdc54c206e
GLOBL ·gcf64_3fb745cdc54c206e(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fc24924920083ff+0(SB)/8,$0x3fc24924920083ff
GLOBL ·gcf64_3fc24924920083ff(SB),RODATA|NOPTR,$8
DATA ·gcf64_3fd555555555550d+0(SB)/8,$0x3fd555555555550d
GLOBL ·gcf64_3fd555555555550d(SB),RODATA|NOPTR,$8
DATA ·gcf64_7f00000000000000+0(SB)/8,$0x7f00000000000000
GLOBL ·gcf64_7f00000000000000(SB),RODATA|NOPTR,$8
DATA ·gcf64_0010000000000000+0(SB)/8,$0x0010000000000000
GLOBL ·gcf64_0010000000000000(SB),RODATA|NOPTR,$8
TEXT ·Fn12743_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn12743(SB),F
C F,ret+0(FP)
W
TEXT ·Fn13006_jtpc(SB),NOSPLIT|NOFRAME,$0-8
C$·Fn13006(SB),F
C F,ret+0(FP)
W
